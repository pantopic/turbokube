package main

import (
	"github.com/pantopic/ext-mdb/sdk-go"
	"github.com/pantopic/ext-raft/sdk-go"

	"github.com/pantopic/turbokube/module/pkg/cmd"
	"github.com/pantopic/turbokube/module/pkg/pb"
	"github.com/pantopic/turbokube/module/pkg/query"
	"github.com/pantopic/turbokube/module/pkg/stream"
)

var (
	deleted  uint64
	epoch    uint64
	term     uint64
	newIndex uint64
	txn      mdb.Txn

	syncToken          = &pb.LeaseSync{}
	reqLeaseKeepAlive  = &pb.LeaseKeepAliveRequest{}
	resLeaseKeepAlive  = &pb.LeaseKeepAliveResponse{}
	reqLeaseTimeToLive = &pb.LeaseTimeToLiveRequest{}
	resLeaseTimeToLive = &pb.LeaseTimeToLiveResponse{}
)

func init() {
	raft.Persistent(open, read, update, commit, abort)
	raft.Streaming(streamOpen, streamRecv, streamClosed)
}

func main() {}

func open() (index uint64) {
	if err := mdb.Open(
		mdb.WithMaxDBs(256),
		mdb.WithMaxReaders(256),
		mdb.WithMapSize(256<<30),
	); err != nil {
		panic(`Unable to open env ` + err.Error())
	}
	if err := mdb.Update(func(txn mdb.Txn) (err error) {
		dbLease.init(txn)
		dbLeaseExp.init(txn)
		dbLeaseDel.init(txn)
		index = dbMeta.init(txn)
		return nil
	}); err != nil {
		panic(`Unable to open env ` + err.Error())
	}
	return
}

func update(index uint64, b []byte) (value uint64, data []byte) {
	newIndex = index
	var err error
	if txn == 0 {
		txn, err = mdb.Begin(0)
		if err != nil {
			panic(`Unable to open txn: ` + err.Error())
		}
		epoch = dbMeta.getEpoch(txn)
	}
	switch b[len(b)-1] {
	case cmd.LEASE_KEEP_ALIVE:
		var reqLeaseKeepAlive = &pb.LeaseKeepAliveRequest{}
		if err = reqLeaseKeepAlive.UnmarshalVT(b[:len(b)-1]); err != nil {
			data = []byte(`Invalid command: ` + string(b))
			return
		}
		res, val, err := cmdLeaseKeepAlive(txn, epoch, reqLeaseKeepAlive)
		if err != nil {
			panic(`Unable to keep lease alive: ` + err.Error())
		}
		data, err = res.MarshalVT()
		if err != nil {
			panic(`Unable to marshal response: ` + err.Error())
		}
		value = val
	case cmd.LEASE_SYNC:
		syncToken.Reset()
		if err = syncToken.UnmarshalVT(b[:len(b)-1]); err != nil {
			data = []byte(`Invalid command: ` + string(b))
			return
		}
		term = getTerm(txn)
		if term > syncToken.Term {
			data = []byte(ErrTermExpired.Error())
			return
		}
		if term < syncToken.Term {
			dbMeta.setTerm(txn, syncToken.Term)
			term = syncToken.Term
			return
		}
		if syncToken.Deleted > 0 {
			for id := range dbLeaseDel.clear(txn, syncToken.Deleted) {
				if err = dbLease.del(txn, id); err != nil {
					panic(`Unable to delete lease: ` + err.Error())
				}
			}
		}
		var item lease
		for i := range syncToken.Id {
			item = lease{
				syncToken.Id[i],
				syncToken.Expires[i],
				syncToken.Renewed[i],
			}
			if err = dbLease.put(txn, item); err != nil {
				panic(`Unable to insert lease: ` + err.Error())
			}
			if err = dbLeaseExp.put(txn, item); err != nil {
				panic(`Unable to insert lease expiration: ` + err.Error())
			}
		}
		if len(syncToken.Id) > 0 {
			syncToken.Created = syncToken.Id[len(syncToken.Id)-1]
			dbMeta.setCreated(txn, syncToken.Created)
		} else {
			syncToken.Created = dbMeta.getCreated(txn)
		}
		syncToken.Id = syncToken.Id[:0]
		syncToken.Expires = syncToken.Expires[:0]
		syncToken.Renewed = syncToken.Renewed[:0]
		syncToken.Deleted = getDeleted(txn)
		if syncToken.Epoch > epoch {
			epoch = syncToken.Epoch
			dbMeta.setEpoch(txn, epoch)
			// delete expired expirations
			for id := range dbLeaseExp.clear(txn, epoch) {
				syncToken.Id = append(syncToken.Id, id)
			}
			// insert tombstones
			if len(syncToken.Id) > 0 {
				syncToken.Deleted++
				dbLeaseDel.put(txn, syncToken.Deleted, syncToken.Id)
				dbMeta.setDeleted(txn, syncToken.Deleted)
			}
		} else {
			syncToken.Epoch = epoch
		}
		data, err = syncToken.MarshalVT()
		if err != nil {
			panic(`Unable to marshal response: ` + err.Error())
		}
		value = index
	}
	return
}

func commit() {
	if txn == 0 {
		return
	}
	dbMeta.setIndex(txn, newIndex)
	if err := txn.Commit(); err != nil {
		panic(`Unable to commit transaction: ` + err.Error())
	}
	cleanup()
}

func abort() {
	if txn == 0 {
		return
	}
	txn.Abort()
	cleanup()
}

func cleanup() {
	txn = 0
	term = 0
	epoch = 0
	deleted = 0
}

func getTerm(txn mdb.Txn) uint64 {
	if term == 0 {
		term = dbMeta.getTerm(txn)
	}
	return term
}

func getDeleted(txn mdb.Txn) uint64 {
	if deleted == 0 {
		deleted = dbMeta.getDeleted(txn)
	}
	return deleted
}

func read(b []byte) (value uint64, data []byte) {
	var rev uint64
	switch b[len(b)-1] {
	case query.LEASE_TIME_TO_LIVE:
		reqLeaseTimeToLive.Reset()
		if err := reqLeaseTimeToLive.UnmarshalVT(b[:len(b)-1]); err != nil {
			data = []byte("Invalid query: " + string(b))
			return
		}
		var resp *pb.LeaseTimeToLiveResponse
		err := mdb.View(func(txn mdb.Txn) (err error) {
			resp, value, err = queryLeaseTimeToLive(txn, reqLeaseTimeToLive)
			return
		})
		if err != nil {
			data = []byte(err.Error())
			return
		}
		resp.Header = responseHeader(rev)
		data, err = resp.MarshalVT()
		if err != nil {
			data = []byte(err.Error())
			return
		}
		value = 1
	}
	return
}

func cmdLeaseKeepAlive(
	txn mdb.Txn, epoch uint64,
	req *pb.LeaseKeepAliveRequest,
) (res *pb.LeaseKeepAliveResponse, val uint64, err error) {
	res = resLeaseKeepAlive
	res.Reset()
	res.ID = req.ID
	item, err := dbLease.get(txn, uint64(req.ID))
	if err != nil {
		if mdb.IsNotFound(err) {
			err = nil
			item.id = dbMeta.getCreated(txn)
			if req.ID > int64(item.id) {
				val = stream.UNSEEN
				return
			}
		}
		val = stream.NOT_FOUND
		return
	}
	if err = dbLeaseExp.del(txn, item); err != nil {
		return
	}
	res.TTL = int64(item.expires - item.renewed)
	item.expires = epoch + uint64(res.TTL)
	item.renewed = epoch
	if err = dbLease.put(txn, item); err != nil {
		return
	}
	if err = dbLeaseExp.put(txn, item); err != nil {
		return
	}
	val = stream.SUCCESS
	return
}

func queryLeaseTimeToLive(
	txn mdb.Txn,
	req *pb.LeaseTimeToLiveRequest,
) (res *pb.LeaseTimeToLiveResponse, val uint64, err error) {
	res = resLeaseTimeToLive
	res.Reset()
	epoch := dbMeta.getEpoch(txn)
	item, err := dbLease.get(txn, uint64(req.ID))
	if err != nil {
		if mdb.IsNotFound(err) {
			err = nil
			item.id = dbMeta.getCreated(txn)
			if req.ID > int64(item.id) {
				val = stream.UNSEEN
				return
			}
		}
		val = stream.NOT_FOUND
		return
	}
	if item.expires > 0 {
		res.TTL = int64(item.expires - epoch)
	} else {
		res.TTL = -1
	}
	val = stream.SUCCESS
	return
}

func responseHeader(revision uint64) *pb.ResponseHeader {
	return &pb.ResponseHeader{
		Revision:  int64(revision),
		ClusterId: raft.ShardID,
		MemberId:  raft.ReplicaID,
	}
}
