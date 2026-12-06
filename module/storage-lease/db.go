package main

import (
	"encoding/binary"
	"strconv"

	"github.com/pantopic/ext-mdb/sdk-go"
)

var (
	dbMeta     = dbMetaImpl{db{`meta`, 2, mdb.Create}}
	dbLease    = dbLeaseImpl{db{`lease`, 3, mdb.Create}}
	dbLeaseExp = dbLeaseExpImpl{db{`lease_exp`, 4, mdb.Create}}
	dbLeaseDel = dbLeaseDelImpl{db{`lease_del`, 5, mdb.Create | mdb.DupSort}}
)

type db struct {
	name  string
	i     mdb.DBI
	flags uint32
}

func (db db) open(txn mdb.Txn) {
	dbi, err := txn.OpenDBI(db.name, db.flags)
	if err != nil {
		panic(err)
	}
	if dbi != db.i {
		panic("Incorrect DBI: " + db.name + "(" + strconv.Itoa(int(dbi)) + ")")
	}
}

func (db db) trimChecksum(key, val []byte) ([]byte, error) {
	if len(val) < 4 {
		return nil, ErrChecksumInvalid
	}
	chk := binary.BigEndian.Uint32(val[len(val)-4:])
	val = val[:len(val)-4]
	if chk != crc(key, val) {
		return nil, ErrChecksumInvalid
	}
	return val, nil
}

func (db db) addChecksum(key, val []byte) []byte {
	return binary.BigEndian.AppendUint32(val, crc(key, val))
}

func (db db) getUint64(txn mdb.Txn, key []byte) (i uint64, err error) {
	var val []byte
	val, err = txn.Get(db.i, key, val)
	if err != nil {
		return
	}
	val, err = db.trimChecksum(key, val)
	if err != nil {
		return
	}
	if len(val) < 8 {
		err = ErrValueInvalid
	}
	i = binary.BigEndian.Uint64(val[:8])
	return
}

func (db db) putUint64(txn mdb.Txn, key []byte, val uint64) (err error) {
	return txn.Put(db.i, key, db.addChecksum(key, binary.BigEndian.AppendUint64(nil, val)), 0)
}

func (db db) mustGetUint64(txn mdb.Txn, key []byte) (i uint64) {
	i, err := db.getUint64(txn, key)
	if err != nil {
		panic(err)
	}
	return
}

func (db db) mustPutUint64(txn mdb.Txn, key []byte, val uint64) {
	if err := db.putUint64(txn, key, val); err != nil {
		panic(`Unable to retrieve meta key: ` + string(key) + `: ` + err.Error())
	}
	return
}
