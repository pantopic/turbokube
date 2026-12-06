package main

import (
	"github.com/pantopic/ext-mdb/sdk-go"
)

var (
	// Logical clock representing seconds of uptime since shard creation
	metaKeyEpoch = []byte(`epoch`)

	// Index of last applied raft log entry
	metaKeyIndex = []byte(`index`)

	// Cursor tracking last seen lease id
	metaKeyCreated = []byte(`created`)

	// Cursor tracking lease deletion tombstone batches
	metaKeyDeleted = []byte(`deleted`)

	// Shard raft term - Prevents duplicate controllers
	metaKeyTerm = []byte(`term`)
)

type dbMetaImpl struct {
	db
}

func (db dbMetaImpl) init(txn mdb.Txn) (index uint64) {
	var err error
	db.open(txn)
	for _, k := range [][]byte{
		metaKeyEpoch,
		metaKeyIndex,
		metaKeyCreated,
		metaKeyDeleted,
		metaKeyTerm,
	} {
		if _, err = db.db.getUint64(txn, k); mdb.IsNotFound(err) {
			err = db.putUint64(txn, k, 0)
		}
		if err != nil {
			panic(err)
		}
	}
	return db.getIndex(txn)
}

func (db dbMetaImpl) getEpoch(txn mdb.Txn) (val uint64) {
	return db.mustGetUint64(txn, metaKeyEpoch)
}

func (db dbMetaImpl) setEpoch(txn mdb.Txn, val uint64) {
	db.mustPutUint64(txn, metaKeyEpoch, val)
}

func (db dbMetaImpl) getIndex(txn mdb.Txn) (val uint64) {
	return db.mustGetUint64(txn, metaKeyIndex)
}

func (db dbMetaImpl) setIndex(txn mdb.Txn, val uint64) {
	db.mustPutUint64(txn, metaKeyIndex, val)
}

func (db dbMetaImpl) getCreated(txn mdb.Txn) (val uint64) {
	return db.mustGetUint64(txn, metaKeyCreated)
}

func (db dbMetaImpl) setCreated(txn mdb.Txn, val uint64) {
	db.mustPutUint64(txn, metaKeyCreated, val)
}

func (db dbMetaImpl) getTerm(txn mdb.Txn) (val uint64) {
	return db.mustGetUint64(txn, metaKeyTerm)
}

func (db dbMetaImpl) setTerm(txn mdb.Txn, val uint64) {
	db.mustPutUint64(txn, metaKeyTerm, val)
}

func (db dbMetaImpl) getDeleted(txn mdb.Txn) (val uint64) {
	return db.mustGetUint64(txn, metaKeyDeleted)
}

func (db dbMetaImpl) setDeleted(txn mdb.Txn, val uint64) {
	db.mustPutUint64(txn, metaKeyDeleted, val)
}
