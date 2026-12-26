package p12

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "github.com/goccy/linuxwasm2go/p11"
)

var _consts = [33]uint64{1065620, 1065616, 1033488, 1033480, 1033496, 1033504, 1033506, 1063992, 1063984, 1063960, 1063952, 4656, 4652, 4665, 4664, 4660, 4661, 4648, 4662, 4646, 4643, 4642, 4663, 1042963, 1042962, 1042961, 1042960, 1042950, 1042949, 1042948, 1042951, 1064104, 1064096}

const guarded = base.GuardedLinearMemory

type oob = base.MemoryOutOfBounds
