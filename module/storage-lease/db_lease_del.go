package main

import (
	"encoding/binary"
	"iter"
	"strconv"

	"github.com/pantopic/ext-mdb/sdk-go"
)

type dbLeaseDelImpl struct {
	db
}

func (db dbLeaseDelImpl) init(txn mdb.Txn) {
	db.open(txn)
}

func (db dbLeaseDelImpl) put(txn mdb.Txn, id uint64, leaseIDs []uint64) error {
	k := binary.BigEndian.AppendUint64(nil, id)
	for _, leaseID := range leaseIDs {
		v := binary.AppendUvarint(nil, leaseID)
		if err := txn.Put(db.i, k, db.addChecksum(k, v), 0); err != nil {
			return err
		}
	}
	return nil
}

func (db dbLeaseDelImpl) clear(txn mdb.Txn, until uint64) iter.Seq[uint64] {
	cur, err := txn.OpenCursor(db.i)
	if err != nil {
		panic(err)
	}
	var k, v []byte
	k, v, err = cur.Get(k, v, mdb.Next)
	return func(yield func(uint64) bool) {
		defer cur.Close()
		for !mdb.IsNotFound(err) {
			if err != nil {
				panic(err)
			}
			_, err = db.trimChecksum(k, v)
			if err != nil {
				panic(err)
			}
			if len(k) != 8 {
				panic(`invalid key size ` + strconv.Itoa(len(k)))
			}
			if binary.BigEndian.Uint64(k) > until {
				break
			}
			id, _ := binary.Uvarint(v)
			if !yield(id) {
				break
			}
			cur.Del(mdb.Current)
			k, v, err = cur.Get(k[:0], v[:0], mdb.NextDup)
			if err == mdb.NotFound {
				k, v, err = cur.Get(k[:0], v[:0], mdb.NextNoDup)
			}
		}
	}
}
