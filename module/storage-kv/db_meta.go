package main

import (
	"github.com/pantopic/ext-mdb/sdk-go"
)

var (
	// Logical clock representing seconds of uptime since shard creation
	metaKeyEpoch = []byte(`epoch`)

	// Index of last applied raft log entry
	metaKeyIndex = []byte(`index`)

	// Autoincrement cursor for generating lease ids
	metaKeyLeaseID = []byte(`lease_id`)

	// Last applied data revision
	metaKeyRevision = []byte(`rev`)

	// Compaction cursor - Keys up to this revision have been compacted (always <= rev_min)
	metaKeyRevisionCompacted = []byte(`rev_compacted`)

	// Compaction target - Keys up to this revision are no longer visible
	metaKeyRevisionMin = []byte(`rev_min`)

	// KV shard raft term - Fence token to prevent duplicate controller work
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
		metaKeyLeaseID,
		metaKeyRevisionCompacted,
		metaKeyTerm,
	} {
		if _, err = db.db.getUint64(txn, k); mdb.IsNotFound(err) {
			err = db.putUint64(txn, k, 0)
		}
		if err != nil {
			panic(err)
		}
	}
	for _, k := range [][]byte{
		metaKeyRevision,
		metaKeyRevisionMin,
	} {
		if _, err = db.db.getUint64(txn, k); mdb.IsNotFound(err) {
			err = db.putUint64(txn, k, 1)
		}
		if err != nil {
			return
		}
	}
	if index, err = db.getIndex(txn); err != nil {
		panic(err)
	}
	return
}

func (db dbMetaImpl) getEpoch(txn mdb.Txn) (val uint64, err error) {
	return db.getUint64(txn, metaKeyEpoch)
}

func (db dbMetaImpl) setEpoch(txn mdb.Txn, val uint64) (err error) {
	return db.putUint64(txn, metaKeyEpoch, val)
}

func (db dbMetaImpl) getIndex(txn mdb.Txn) (val uint64, err error) {
	return db.getUint64(txn, metaKeyIndex)
}

func (db dbMetaImpl) setIndex(txn mdb.Txn, val uint64) (err error) {
	return db.putUint64(txn, metaKeyIndex, val)
}

func (db dbMetaImpl) getLeaseID(txn mdb.Txn) (val uint64, err error) {
	return db.getUint64(txn, metaKeyLeaseID)
}

func (db dbMetaImpl) setLeaseID(txn mdb.Txn, val uint64) (err error) {
	return db.putUint64(txn, metaKeyLeaseID, val)
}

func (db dbMetaImpl) getRevision(txn mdb.Txn) (val uint64, err error) {
	return db.getUint64(txn, metaKeyRevision)
}

func (db dbMetaImpl) setRevision(txn mdb.Txn, val uint64) (err error) {
	return db.putUint64(txn, metaKeyRevision, val)
}

func (db dbMetaImpl) getRevisionCompacted(txn mdb.Txn) (val uint64, err error) {
	return db.getUint64(txn, metaKeyRevisionCompacted)
}

func (db dbMetaImpl) setRevisionCompacted(txn mdb.Txn, val uint64) (err error) {
	return db.putUint64(txn, metaKeyRevisionCompacted, val)
}

func (db dbMetaImpl) getRevisionMin(txn mdb.Txn) (val uint64, err error) {
	return db.getUint64(txn, metaKeyRevisionMin)
}

func (db dbMetaImpl) setRevisionMin(txn mdb.Txn, val uint64) (err error) {
	return db.putUint64(txn, metaKeyRevisionMin, val)
}

func (db dbMetaImpl) getTerm(txn mdb.Txn) (val uint64, err error) {
	return db.getUint64(txn, metaKeyTerm)
}

func (db dbMetaImpl) setTerm(txn mdb.Txn, val uint64) (err error) {
	return db.putUint64(txn, metaKeyTerm, val)
}
