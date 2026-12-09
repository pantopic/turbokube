package stream

const (
	MASK = 0xc0

	LEASE = 0x00
	WATCH = 0x80
)

const (
	LEASE_SYNC byte = LEASE + iota
	LEASE_TICK
)

const (
	SUCCESS uint64 = iota
	UNSEEN
	NOT_FOUND
	TERM_CHECK_FAILED
)
