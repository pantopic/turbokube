package main

import (
	"github.com/pantopic/ext-grpc-server/sdk-go"
	"github.com/pantopic/ext-grpc-server/sdk-go/codes"

	"github.com/pantopic/turbokube/module/pkg/cmd"
	"github.com/pantopic/turbokube/module/pkg/pb"
	"github.com/pantopic/turbokube/module/pkg/query"
)

var (
	rangeRequest = &pb.RangeRequest{}
)

func kvRange(in []byte) (err error) {
	err = rangeRequest.UnmarshalVT(in)
	if err != nil {
		grpc_server.SendErr(codes.InvalidArgument, []byte(err.Error()))
		return
	}
	shardKv().ReadAsync([]byte("kvRange"), append(in, query.KV_RANGE), rangeRequest.Serializable)
	return
}

func kvPut(in []byte) (err error) {
	shardKv().ApplyAsync([]byte("kvPut"), append(in, cmd.KV_PUT))
	return
}

func kvDeleteRange(in []byte) (err error) {
	shardKv().ApplyAsync([]byte("kvDeleteRange"), append(in, cmd.KV_DELETE_RANGE))
	return
}

func kvTxn(in []byte) (err error) {
	shardKv().ApplyAsync([]byte("kvTxn"), append(in, cmd.KV_TXN))
	return
}

func kvCompact(in []byte) (err error) {
	shardKv().ApplyAsync([]byte("kvCompact"), append(in, cmd.KV_COMPACT))
	return
}
