package main

import (
	"github.com/pantopic/ext-buffer/sdk-go"
	"github.com/pantopic/ext-cluster/sdk-go"
	"github.com/pantopic/ext-grpc-server/sdk-go"
	"github.com/pantopic/ext-grpc-server/sdk-go/codes"
	"github.com/pantopic/ext-shard-client/sdk-go"

	"github.com/pantopic/turbokube/module/pkg/query"
	"github.com/pantopic/turbokube/module/pkg/stream"
)

const (
	BUFFER_POOL_WATCH_EVENT = iota
)

var (
	bufferPoolWatchEvent buffer.MultiValueSet
)

func init() {
	shard_client.RegisterStreamRecv(shardRecv)
	shard_client.RegisterAsyncRecv(asyncRecv)
	bufferPoolWatchEvent = buffer.NewMultiValueSet(BUFFER_POOL_WATCH_EVENT)
	cluster.Init()
	grpc_server.Init(
		grpc_server.WithBufferCap(256, 1.5*1024*1024),
		grpc_server.WithHttpHandler(httpHandler),
	)
	grpc_server.NewService(`etcdserverpb.Cluster`).
		Unary(`MemberAdd`, clusterMemberAdd).
		Unary(`MemberRemove`, clusterMemberRemove).
		Unary(`MemberUpdate`, clusterMemberUpdate).
		Unary(`MemberList`, clusterMemberList).
		Unary(`MemberPromote`, clusterMemberPromote)
	grpc_server.NewService(`etcdserverpb.KV`).
		Unary(`Range`, kvRange).
		Unary(`Put`, kvPut).
		Unary(`DeleteRange`, kvDeleteRange).
		Unary(`Txn`, kvTxn).
		Unary(`Compact`, kvCompact)
	grpc_server.NewService(`etcdserverpb.Lease`).
		Unary(`LeaseGrant`, leaseGrant).
		Unary(`LeaseRevoke`, leaseRevoke).
		BidirectionalStream(`LeaseKeepAlive`, leaseKeepaliveOpen, leaseKeepaliveRecv, leaseKeepaliveClose).
		Unary(`LeaseLeases`, leaseLeases).
		Unary(`LeaseTimeToLive`, leaseTimeToLive)
	grpc_server.NewService(`etcdserverpb.Maintenance`).
		Unary(`Alarm`, maintenanceAlarm).
		Unary(`Status`, maintenanceStatus).
		Unary(`Defragment`, maintenanceDefragment).
		Unary(`Hash`, maintenanceHash).
		Unary(`HashKV`, maintenanceHashKV).
		ServerStream(`Snapshot`, maintenanceSnapshotOpen, maintenanceSnapshotClose).
		Unary(`MoveLeader`, maintenanceMoveLeader).
		Unary(`Downgrade`, maintenanceDowngrade)
	grpc_server.NewService(`etcdserverpb.Watch`).
		BidirectionalStream(`Watch`, watchOpen, watchRecv, watchClose)
}

func main() {}

func asyncRecv(name, data []byte, val uint64, err error) {
	switch string(name) {
	case `leaseKeepaliveRecvAsync`:
		if val == stream.UNSEEN {
			shardLease().ReadAsync([]byte(`leaseKeepaliveRetryAsync`), append(data, query.LEASE_KEEP_ALIVE_WAIT), false)
		} else {
			autoSend(grpcError(val, data, err))
		}
	case `leaseRevokeAsync`:
		if val == stream.UNSEEN {
			shardLease().ReadAsync([]byte(`leaseRevokeRetryAsync`), append(data, query.LEASE_REVOKE_WAIT), false)
		} else {
			autoSend(grpcError(val, data, err))
		}
	case `maintenanceStatus`:
		out, err := grpcError(val, data, err)
		if err != nil {
			return
		}
		err = statusResp.Header.UnmarshalVT(out)
		if err != nil {
			grpc_server.SendErr(codes.Unknown, []byte(err.Error()))
			return
		}
		statusResp.Leader = statusResp.Header.MemberId
		statusResp.RaftIndex = uint64(statusResp.Header.Revision)
		statusResp.RaftTerm = 1
		statusResp.RaftAppliedIndex = uint64(statusResp.Header.Revision)
		out, err = statusResp.MarshalVT()
		if err != nil {
			return
		}
		grpc_server.Send(out)
	default:
		autoSend(grpcError(val, data, err))
	}
}

func httpHandler(method, path, body []byte) (code int, res []byte) {
	switch string(path) {
	case "/metrics":
		res = append(res, []byte(`pantopic_power_level 9001`)...)
	case "/health":
		res = append(res, []byte(`{"health":"true","reason":""}`)...)
	case "/version":
		res = append(res, []byte(`{"etcdserver":"3.5.25","etcdcluster":"3.5.0"}`)...)
	default:
		code = 405
	}
	return
}
