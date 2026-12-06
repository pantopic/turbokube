package main

import (
	"encoding/binary"
	"iter"
	"strconv"

	"github.com/pantopic/ext-mdb/sdk-go"
)

type dbLeaseExpImpl struct {
	db
}

func (db dbLeaseExpImpl) init(txn mdb.Txn) {
	db.open(txn)
}

func (db dbLeaseExpImpl) put(txn mdb.Txn, item lease) error {
	k := binary.BigEndian.AppendUint64(nil, item.expires)
	k = binary.AppendUvarint(k, item.id)
	return txn.Put(db.i, k, db.addChecksum(k, nil), 0)
}

func (db dbLeaseExpImpl) del(txn mdb.Txn, item lease) (err error) {
	key := binary.BigEndian.AppendUint64(nil, item.expires)
	key = binary.AppendUvarint(key, item.id)
	return txn.Del(db.i, key, nil)
}

func (db dbLeaseExpImpl) clear(txn mdb.Txn, until uint64) iter.Seq[uint64] {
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
			if len(k) < 9 {
				panic(`invalid key size ` + strconv.Itoa(len(k)))
			}
			if binary.BigEndian.Uint64(k[:8]) > until {
				break
			}
			id, _ := binary.Uvarint(k[8:])
			if !yield(id) {
				break
			}
			cur.Del(mdb.Current)
			k, v, err = cur.Get(k[:0], v[:0], mdb.Next)
		}
	}
}
