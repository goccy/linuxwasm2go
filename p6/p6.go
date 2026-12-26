package p6

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "github.com/goccy/linuxwasm2go/p5"
)

var _consts = [26]uint64{18446744073709551600, 9419457, 9419456, 1042752, 1042748, 9419419, 9419418, 9419417, 1042751, 1042750, 263952, 263944, 1065785, 1065784, 1051158, 1051157, 1065640, 1065632, 1065696, 1065688, 1065752, 1065744, 1065808, 1065800, 1065832, 1065824}

const guarded = base.GuardedLinearMemory

type oob = base.MemoryOutOfBounds
