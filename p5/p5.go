package p5

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "github.com/goccy/linuxwasm2go/p4"
)

var _consts = [14]uint64{4656, 4652, 4661, 4660, 4648, 1043020, 1043016, 4643, 4646, 4662, 4645, 4647, 18446744073709551568, 18446744073709551600}

const guarded = base.GuardedLinearMemory

type oob = base.MemoryOutOfBounds
