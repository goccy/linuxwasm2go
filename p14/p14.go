package p14

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "github.com/goccy/linuxwasm2go/p13"
)

var _consts = [18]uint64{4656, 4652, 4661, 4660, 4648, 4645, 4643, 7873, 7872, 7860, 7868, 7856, 7870, 7869, 7864, 12129602, 12129601, 18446744073709551592}

const guarded = base.GuardedLinearMemory

type oob = base.MemoryOutOfBounds

func InitElemSeg_14_0(m *base.Module) {
	m.T0[6293] = Fn12705
}
