package main

import (
	"encoding/binary"
	"iter"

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

func (db dbLeaseExpImpl) scan(txn mdb.Txn, expires uint64) iter.Seq[uint64] {
	cur, err := txn.OpenCursor(db.i)
	assert(err, nil)
	var k, v []byte
	k, v, err = cur.Get(k, v, mdb.Next)
	return func(yield func(uint64) bool) {
		defer cur.Close()
		for !mdb.IsNotFound(err) {
			assert(err, nil)
			_, err = db.trimChecksum(k, v)
			assert(err, nil)
			if binary.BigEndian.Uint64(k[:8]) > expires {
				break
			}
			id, _ := binary.Uvarint(k[8:])
			if !yield(id) {
				break
			}
			k, v, err = cur.Get(k[:0], v[:0], mdb.Next)
		}
	}
}
func (db dbLeaseExpImpl) min(txn mdb.Txn) (item lease, err error) {
	cur, err := txn.OpenCursor(db.i)
	if err != nil {
		return item, err
	}
	defer cur.Close()
	var k, v []byte
	k, v, err = cur.Get(k, v, mdb.First)
	if mdb.IsNotFound(err) {
		err = nil
		return
	}
	if err != nil {
		return
	}
	_, err = db.trimChecksum(k, v)
	if err != nil {
		return
	}
	item.expires = binary.BigEndian.Uint64(k[:8])
	item.id, _ = binary.Uvarint(k[8:])
	return
}
