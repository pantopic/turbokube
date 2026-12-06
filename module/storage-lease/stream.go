package main

import (
	"github.com/pantopic/ext-raft/sdk-go"
	"github.com/pantopic/ext-range-watch/sdk-go"

	"github.com/pantopic/turbokube/module/pkg/pb"
	"github.com/pantopic/turbokube/module/pkg/stream"
)

var (
	leaseSync = &pb.LeaseSync{}
)

func streamOpen() {
	range_watch.GroupStart()
}

func streamClosed() {
	// TODO: Clean up watchCache: range_watch.Each(func(w *range_watch.Watch) { watchCache.Del(w.id) })
	range_watch.GroupStop()
}

func streamRecv(data []byte) {
	if len(data) == 0 {
		panic(`invalid lease sync data`)
	}
	switch data[len(data)-1] {
	case stream.LEASE_SYNC:
		leaseSync.Reset()
		if err := leaseSync.UnmarshalVT(data); err != nil {
			panic(`Invalid lease sync init: `)
		}
		// Check guard created/term
		// Stream unseen leases
		// Send init resp
		leaseSync.Epoch = epoch
		raft.StreamSend(1, []byte{stream.LEASE_SYNC})
		return
	}
}
