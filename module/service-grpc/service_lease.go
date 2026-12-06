package main

import (
	"github.com/pantopic/turbokube/module/pkg/cmd"
	"github.com/pantopic/turbokube/module/pkg/query"
)

func leaseGrant(in []byte) (err error) {
	shardKv().ApplyAsync([]byte("leaseGrant"), append(in, cmd.LEASE_GRANT))
	return
}

func leaseRevoke(in []byte) (err error) {
	if leaseAsync() {
		// TODO - deserialize request and check cursor, routing unreplicated to primary and replicated to secondary
		shardLease().ApplyAsync([]byte("leaseRevokeAsync"), append(in, cmd.LEASE_REVOKE))
	} else {
		shardKv().ApplyAsync([]byte("leaseRevoke"), append(in, cmd.LEASE_REVOKE))
	}
	return
}

func leaseKeepaliveOpen() (err error) {
	return
}

func leaseKeepaliveRecv(item []byte) (err error) {
	if leaseAsync() {
		// TODO - deserialize request and check cursor, routing unreplicated to primary and replicated to secondary
		shardLease().ApplyAsync([]byte("leaseKeepaliveRecvAsync"), append(item, cmd.LEASE_KEEP_ALIVE))
	} else {
		shardKv().ApplyAsync([]byte(`leaseKeepaliveRecv`), append(item, cmd.LEASE_KEEP_ALIVE))
	}
	return
}

func leaseKeepaliveClose() (err error) {
	return
}

func leaseLeases(in []byte) (err error) {
	shardKv().ReadAsync([]byte(`leaseLeases`), append(in, query.LEASE_LEASES), false)
	return
}

func leaseTimeToLive(in []byte) (err error) {
	if leaseAsync() {
		// TODO - deserialize request and check cursor, routing unreplicated to primary and replicated to secondary
		shardLease().ReadAsync([]byte("leaseTimeToLiveAsync"), append(in, query.LEASE_TIME_TO_LIVE), false)
	} else {
		shardKv().ReadAsync([]byte(`leaseTimeToLive`), append(in, query.LEASE_TIME_TO_LIVE), false)
	}
	return
}
