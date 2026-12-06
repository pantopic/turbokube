package main

import (
	"github.com/pantopic/ext-global/sdk-go"
)

var (
	// PCB_WATCH_ID_ZERO_INDEX determines whether to start watch IDs at 0 rather than 1. Starting at 0 is bad API design
	// because it confuses the zero value with the empty state. Sending an explicit watchID in a create request will
	// fail if a watch with that ID already exists for all values of watchID except 0 which will generate a new ID.
	// Disabled by default. !!! VIOLATES PARITY !!!
	PCB_WATCH_ID_ZERO_INDEX = false

	// PCB_RESPONSE_SIZE_MAX sets the maximum request and response size.
	// Matches etcd by default.
	PCB_RESPONSE_SIZE_MAX = global.NewUint64(`PCB_RESPONSE_SIZE_MAX`, 10<<20) // 10 MiB
)

const (
	WatchMessageType__UNKNOWN byte = iota
	WatchMessageType_CANCELED
	WatchMessageType_ERR_COMPACTED
	WatchMessageType_ERR_EXISTS
	WatchMessageType_EVENT_BATCH
	WatchMessageType_EVENT_SYNC
	WatchMessageType_INIT
	WatchMessageType_NOTIFY
)

const (
	WATCH_ID_ERROR uint64 = 1 << 63 // 0x8000000000000000
)
