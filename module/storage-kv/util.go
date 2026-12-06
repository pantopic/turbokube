package main

import (
	"github.com/pantopic/turbokube/module/pkg/pb"
)

func txnIntCompare(cond pb.Compare_CompareResult, a, b int64) bool {
	switch cond {
	case pb.Compare_EQUAL:
		return a == b
	case pb.Compare_GREATER:
		return a > b
	case pb.Compare_LESS:
		return a < b
	case pb.Compare_NOT_EQUAL:
		return a != b
	}
	return false
}

func assert(a, b any) {
	if a != b {
		panic(a)
	}
}
