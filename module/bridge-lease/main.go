package main

import (
	"strconv"

	"github.com/pantopic/ext-bridge/sdk-go"
	cluster "github.com/pantopic/ext-cluster/sdk-go/pb"
	"github.com/pantopic/ext-shard-client/sdk-go"

	"github.com/pantopic/turbokube/module/pkg/cmd"
	"github.com/pantopic/turbokube/module/pkg/pb"
	"github.com/pantopic/turbokube/module/pkg/stream"
)

var (
	streamNameKv    = []byte(`kv`)
	streamNameLease = []byte(`lease`)
	leaseSync       = &pb.LeaseSync{}
)

func init() {
	bridge.Init(start, reload, stop)
	shard_client.RegisterStreamRecv(streamRecv)
	shard_client.RegisterAsyncRecv(asyncRecv)
}

func main() {}

func start(term uint64, shard *cluster.Shard) {
	leaseSync.Reset()
	leaseSync.Term = term
	b, err := leaseSync.MarshalVT()
	if err != nil {
		panic(err)
	}
	if err := shardLease().ApplyAsync(streamNameLease, append(b, cmd.LEASE_SYNC)); err != nil {
		panic(err)
	}
	println("bridge-lease start")
}

func reload(term uint64, shard *cluster.Shard) {
	println("bridge-lease reload")
}

func stop(term uint64, shard *cluster.Shard) {
	shardKv().StreamClose(streamNameKv)
	shardLease().StreamClose(streamNameLease)
	println("bridge-lease stop")
}

// streamRecv
func streamRecv(name, data []byte, val uint64) {
	switch string(name) {
	case `kv`:
		streamRecvKv(data[len(data)-1], val, data[:len(data)-1])
	case `lease`:
		streamRecvLease(data[len(data)-1], val, data[:len(data)-1])
	default:
		panic("unknown stream: " + string(name))
	}
}

func streamRecvKv(code byte, val uint64, b []byte) {
	switch code {
	case stream.LEASE_TICK:
		if err := shardLease().ApplyAsync(streamNameLease, append(b, cmd.LEASE_TICK)); err != nil {
			panic(err)
		}
	default:
		panic("unknown kv stream code: " + strconv.Itoa(int(code)))
	}
}

func streamRecvLease(code byte, val uint64, data []byte) {
	switch code {
	default:
		panic("unknown lease stream code: " + strconv.Itoa(int(code)))
	}
}

// asyncRecv
func asyncRecv(name, data []byte, val uint64, err error) {
	switch string(name) {
	case `kv`:
		asyncRecvKv(data[len(data)-1], val, data[:len(data)-1], err)
	case `lease`:
		asyncRecvLease(data[len(data)-1], val, data[:len(data)-1], err)
	default:
		panic("unknown async code: " + string(name))
	}
}

func asyncRecvKv(code byte, val uint64, data []byte, err error) {
	switch code {
	case cmd.LEASE_SYNC:
		if val == stream.TERM_CHECK_FAILED {
			return
		}
		if err := shardKv().StreamOpen(streamNameKv); err != nil {
			panic(err)
		}
		if err := shardLease().ApplyAsync(streamNameLease, append(data, cmd.LEASE_SYNC)); err != nil {
			panic(err)
		}
	default:
		panic("unknown kv async code: " + strconv.Itoa(int(code)))
	}
}

func asyncRecvLease(code byte, val uint64, data []byte, err error) {
	switch code {
	case cmd.LEASE_SYNC:
		if val == stream.TERM_CHECK_FAILED {
			return
		}
		if err := shardLease().StreamOpen(streamNameLease); err != nil {
			panic(err)
		}
		if err := shardKv().ApplyAsync(streamNameKv, append(data, cmd.LEASE_SYNC)); err != nil {
			panic(err)
		}
	case cmd.LEASE_TICK:
		if err := shardLease().ApplyAsync(streamNameLease, append(data, cmd.LEASE_TICK)); err != nil {
			panic(err)
		}
	default:
		panic("unknown lease async code: " + strconv.Itoa(int(code)))
	}
}
