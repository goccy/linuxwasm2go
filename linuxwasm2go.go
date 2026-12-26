package linuxwasm2go

import (
	base "github.com/goccy/linuxwasm2go/base"
	"sync"
	"sync/atomic"
	"unsafe"
	_ "github.com/goccy/linuxwasm2go/p138"
	_ "embed"
)

func NewWithWASIReserve(wasi_snapshot_preview1 base.Wasi_snapshot_preview1Imports, env base.EnvImports, unkernel base.UnkernelImports, reserveBytes int) *base.Module {
	m := &base.Module{Wasi_snapshot_preview1: wasi_snapshot_preview1, Env: env, Unkernel: unkernel, StepsShared: &base.StepBudget{}}
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	__memcap := reserveBytes
	if __memcap < 12255232 {
		__memcap = 12255232
	}
	if uint64(__memcap) < 68719476736 {
		__memcap = int(min(68719476736, uint64(^uint(0)>>1)))
	}
	m.MemMu = &sync.Mutex{}
	m.MemSize = &atomic.Uint64{}
	m.Threads = &base.ThreadPool{}
	__memlimit := uint64(reserveBytes)
	if reserveBytes <= 0 || __memlimit > 68719476736 {
		__memlimit = 68719476736
	}
	if __memlimit < 12255232 {
		__memlimit = 12255232
	}
	if uint64(__memcap) > __memlimit {
		__memcap = int(__memlimit)
	}
	m.MaxMem = __memlimit
	m.Memory = base.InitLinearMemory(m, uint64(__memcap), uint64(__memcap))
	m.MemSize.Store(12255232)
	m.MemShared = true
	m.M = unsafe.Pointer(unsafe.SliceData(m.Memory))
	m.T0 = make([]any, 9679)
	m.G0 = int64(0)
	m.G1 = int64(0)
	m.G2 = int32(0)
	m.G3 = int64(0)
	m.G4 = int64(1032496)
	m.G5 = int64(2325632)
	m.G6 = int64(1185536)
	m.G7 = int64(12207488)
	m.G8 = int64(12207488)
	InitElemSeg_2_0(m)
	InitElemSeg_7_0(m)
	InitElemSeg_13_0(m)
	InitElemSeg_14_0(m)
	InitElemSeg_15_0(m)
	InitElemSeg_17_0(m)
	InitElemSeg_18_0(m)
	InitElemSeg_20_0(m)
	InitElemSeg_21_0(m)
	InitElemSeg_22_0(m)
	InitElemSeg_23_0(m)
	InitElemSeg_24_0(m)
	InitElemSeg_25_0(m)
	InitElemSeg_26_0(m)
	InitElemSeg_27_0(m)
	InitElemSeg_28_0(m)
	InitElemSeg_29_0(m)
	InitElemSeg_30_0(m)
	InitElemSeg_31_0(m)
	InitElemSeg_32_0(m)
	InitElemSeg_33_0(m)
	InitElemSeg_34_0(m)
	InitElemSeg_35_0(m)
	InitElemSeg_36_0(m)
	InitElemSeg_37_0(m)
	InitElemSeg_38_0(m)
	InitElemSeg_39_0(m)
	InitElemSeg_40_0(m)
	InitElemSeg_41_0(m)
	InitElemSeg_42_0(m)
	InitElemSeg_43_0(m)
	InitElemSeg_44_0(m)
	InitElemSeg_45_0(m)
	InitElemSeg_46_0(m)
	InitElemSeg_47_0(m)
	InitElemSeg_48_0(m)
	InitElemSeg_49_0(m)
	InitElemSeg_50_0(m)
	InitElemSeg_51_0(m)
	InitElemSeg_52_0(m)
	InitElemSeg_53_0(m)
	InitElemSeg_54_0(m)
	InitElemSeg_55_0(m)
	InitElemSeg_56_0(m)
	InitElemSeg_57_0(m)
	InitElemSeg_58_0(m)
	InitElemSeg_59_0(m)
	InitElemSeg_60_0(m)
	InitElemSeg_61_0(m)
	InitElemSeg_62_0(m)
	InitElemSeg_63_0(m)
	InitElemSeg_64_0(m)
	InitElemSeg_65_0(m)
	InitElemSeg_66_0(m)
	InitElemSeg_67_0(m)
	InitElemSeg_68_0(m)
	InitElemSeg_69_0(m)
	InitElemSeg_70_0(m)
	InitElemSeg_71_0(m)
	InitElemSeg_72_0(m)
	InitElemSeg_73_0(m)
	InitElemSeg_74_0(m)
	InitElemSeg_75_0(m)
	InitElemSeg_76_0(m)
	InitElemSeg_77_0(m)
	InitElemSeg_78_0(m)
	InitElemSeg_79_0(m)
	InitElemSeg_80_0(m)
	InitElemSeg_81_0(m)
	InitElemSeg_82_0(m)
	InitElemSeg_83_0(m)
	InitElemSeg_84_0(m)
	InitElemSeg_85_0(m)
	InitElemSeg_86_0(m)
	InitElemSeg_87_0(m)
	InitElemSeg_88_0(m)
	InitElemSeg_89_0(m)
	InitElemSeg_90_0(m)
	InitElemSeg_91_0(m)
	InitElemSeg_92_0(m)
	InitElemSeg_93_0(m)
	InitElemSeg_94_0(m)
	InitElemSeg_95_0(m)
	InitElemSeg_96_0(m)
	InitElemSeg_97_0(m)
	InitElemSeg_98_0(m)
	InitElemSeg_99_0(m)
	InitElemSeg_100_0(m)
	InitElemSeg_101_0(m)
	InitElemSeg_102_0(m)
	InitElemSeg_103_0(m)
	InitElemSeg_104_0(m)
	InitElemSeg_105_0(m)
	InitElemSeg_106_0(m)
	InitElemSeg_107_0(m)
	InitElemSeg_108_0(m)
	InitElemSeg_109_0(m)
	InitElemSeg_110_0(m)
	InitElemSeg_111_0(m)
	InitElemSeg_112_0(m)
	InitElemSeg_113_0(m)
	InitElemSeg_114_0(m)
	InitElemSeg_115_0(m)
	InitElemSeg_116_0(m)
	InitElemSeg_117_0(m)
	InitElemSeg_118_0(m)
	InitElemSeg_119_0(m)
	InitElemSeg_120_0(m)
	InitElemSeg_121_0(m)
	InitElemSeg_122_0(m)
	InitElemSeg_123_0(m)
	InitElemSeg_124_0(m)
	InitElemSeg_125_0(m)
	InitElemSeg_126_0(m)
	InitElemSeg_127_0(m)
	InitElemSeg_128_0(m)
	InitElemSeg_129_0(m)
	InitElemSeg_130_0(m)
	InitElemSeg_131_0(m)
	InitElemSeg_131_1(m)
	InitElemSeg_132_0(m)
	InitElemSeg_132_1(m)
	InitElemSeg_133_0(m)
	InitElemSeg_133_1(m)
	InitElemSeg_134_0(m)
	InitElemSeg_134_1(m)
	InitElemSeg_135_0(m)
	InitElemSeg_135_1(m)
	InitElemSeg_136_0(m)
	InitElemSeg_136_1(m)
	InitElemSeg_136_2(m)
	InitElemSeg_136_3(m)
	InitElemSeg_137_0(m)
	InitElemSeg_137_1(m)
	InitElemSeg_137_2(m)
	InitElemSeg_137_3(m)
	InitElemSeg_137_4(m)
	InitElemSeg_137_5(m)
	InitElemSeg_137_6(m)
	InitElemSeg_137_7(m)
	InitElemSeg_137_8(m)
	InitElemSeg_138_0(m)
	InitElemSeg_138_1(m)
	InitElemSeg_138_2(m)
	InitElemSeg_138_3(m)
	InitElemSeg_138_4(m)
	m.DataSegs = [][]byte{wasm2goData_data_bin[0:13092], wasm2goData_data_bin[13092:18048], wasm2goData_data_bin[18048:18272], wasm2goData_data_bin[18272:21176], wasm2goData_data_bin[21176:21344], wasm2goData_data_bin[21344:21400], wasm2goData_data_bin[21400:21584], wasm2goData_data_bin[21584:21648], wasm2goData_data_bin[21648:21688], wasm2goData_data_bin[21688:22112], wasm2goData_data_bin[22112:22448], wasm2goData_data_bin[22448:22456], wasm2goData_data_bin[22456:23576], wasm2goData_data_bin[23576:23856], wasm2goData_data_bin[23856:23872], wasm2goData_data_bin[23872:23888], wasm2goData_data_bin[23888:24400], wasm2goData_data_bin[24400:24408], wasm2goData_data_bin[24408:24416], wasm2goData_data_bin[24416:49856], wasm2goData_data_bin[49856:58584], wasm2goData_data_bin[58584:1010268], wasm2goData_data_bin[1010268:1010500], wasm2goData_data_bin[1010500:1010732], wasm2goData_data_bin[1010732:1010964], wasm2goData_data_bin[1010964:1011196], wasm2goData_data_bin[1011196:1011428], wasm2goData_data_bin[1011428:1048721], wasm2goData_data_bin[1048721:1055201], wasm2goData_data_bin[1055201:1055633], wasm2goData_data_bin[1055633:1055681], wasm2goData_data_bin[1055681:1086597], wasm2goData_data_bin[1086597:2227853], wasm2goData_data_bin[2227853:2232013], wasm2goData_data_bin[2232013:2234123], wasm2goData_data_bin[2234123:2234142], wasm2goData_data_bin[2234142:2234198], wasm2goData_data_bin[2234198:2234338], wasm2goData_data_bin[2234338:2234338]}
	Fn90(m)
	return m
}
// NewWithWASI constructs a *Module with a custom
// wasi_snapshot_preview1 implementation and a default initial
// linear-memory reservation. Use NewWithWASIReserve to pre-size
// the reservation (e.g. to cover an interpreter's whole boot and
// avoid reallocating/copying linear memory on the first grow).
func NewWithWASI(wasi_snapshot_preview1 base.Wasi_snapshot_preview1Imports, env base.EnvImports, unkernel base.UnkernelImports) *base.Module {
	return NewWithWASIReserve(wasi_snapshot_preview1, env, unkernel, 0)
}
// New constructs a *Module using NewWASI(WASIConfig{}) for the
// wasi_snapshot_preview1 import, which gives the guest nothing it
// is not configured with. Use NewWithWASI to plug in another
// configuration (NewWASI(HostWASIConfig()), ...) or implementation.
func New(env base.EnvImports, unkernel base.UnkernelImports) *base.Module {
	return NewWithWASI(base.NewWASI(base.WASIConfig{}), env, unkernel)
}

const InitialMemoryBytes = 12255232

func NewWithMemory(wasi_snapshot_preview1 base.Wasi_snapshot_preview1Imports, env base.EnvImports, unkernel base.UnkernelImports, memory []byte, memSize uint64) *base.Module {
	m := &base.Module{Wasi_snapshot_preview1: wasi_snapshot_preview1, Env: env, Unkernel: unkernel, StepsShared: &base.StepBudget{}}
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	m.MemMu = &sync.Mutex{}
	m.MemSize = &atomic.Uint64{}
	m.Threads = &base.ThreadPool{}
	m.MaxMem = min(uint64(len(memory)), 68719476736)
	m.Memory = memory
	if memSize > 281474976710656 {
		panic("wasm2go: memory size exceeds the implementation limit (281474976710656 bytes)")
	}
	if memSize > uint64(len(memory)) {
		panic("wasm2go: memory size exceeds the memory handed in")
	}
	m.Memory = base.AdoptCallerMemory(m, memory, memSize, true)
	m.MemSize.Store(memSize)
	m.MemShared = true
	m.M = unsafe.Pointer(unsafe.SliceData(m.Memory))
	m.T0 = make([]any, 9679)
	m.G0 = int64(0)
	m.G1 = int64(0)
	m.G2 = int32(0)
	m.G3 = int64(0)
	m.G4 = int64(1032496)
	m.G5 = int64(2325632)
	m.G6 = int64(1185536)
	m.G7 = int64(12207488)
	m.G8 = int64(12207488)
	InitElemSeg_2_0(m)
	InitElemSeg_7_0(m)
	InitElemSeg_13_0(m)
	InitElemSeg_14_0(m)
	InitElemSeg_15_0(m)
	InitElemSeg_17_0(m)
	InitElemSeg_18_0(m)
	InitElemSeg_20_0(m)
	InitElemSeg_21_0(m)
	InitElemSeg_22_0(m)
	InitElemSeg_23_0(m)
	InitElemSeg_24_0(m)
	InitElemSeg_25_0(m)
	InitElemSeg_26_0(m)
	InitElemSeg_27_0(m)
	InitElemSeg_28_0(m)
	InitElemSeg_29_0(m)
	InitElemSeg_30_0(m)
	InitElemSeg_31_0(m)
	InitElemSeg_32_0(m)
	InitElemSeg_33_0(m)
	InitElemSeg_34_0(m)
	InitElemSeg_35_0(m)
	InitElemSeg_36_0(m)
	InitElemSeg_37_0(m)
	InitElemSeg_38_0(m)
	InitElemSeg_39_0(m)
	InitElemSeg_40_0(m)
	InitElemSeg_41_0(m)
	InitElemSeg_42_0(m)
	InitElemSeg_43_0(m)
	InitElemSeg_44_0(m)
	InitElemSeg_45_0(m)
	InitElemSeg_46_0(m)
	InitElemSeg_47_0(m)
	InitElemSeg_48_0(m)
	InitElemSeg_49_0(m)
	InitElemSeg_50_0(m)
	InitElemSeg_51_0(m)
	InitElemSeg_52_0(m)
	InitElemSeg_53_0(m)
	InitElemSeg_54_0(m)
	InitElemSeg_55_0(m)
	InitElemSeg_56_0(m)
	InitElemSeg_57_0(m)
	InitElemSeg_58_0(m)
	InitElemSeg_59_0(m)
	InitElemSeg_60_0(m)
	InitElemSeg_61_0(m)
	InitElemSeg_62_0(m)
	InitElemSeg_63_0(m)
	InitElemSeg_64_0(m)
	InitElemSeg_65_0(m)
	InitElemSeg_66_0(m)
	InitElemSeg_67_0(m)
	InitElemSeg_68_0(m)
	InitElemSeg_69_0(m)
	InitElemSeg_70_0(m)
	InitElemSeg_71_0(m)
	InitElemSeg_72_0(m)
	InitElemSeg_73_0(m)
	InitElemSeg_74_0(m)
	InitElemSeg_75_0(m)
	InitElemSeg_76_0(m)
	InitElemSeg_77_0(m)
	InitElemSeg_78_0(m)
	InitElemSeg_79_0(m)
	InitElemSeg_80_0(m)
	InitElemSeg_81_0(m)
	InitElemSeg_82_0(m)
	InitElemSeg_83_0(m)
	InitElemSeg_84_0(m)
	InitElemSeg_85_0(m)
	InitElemSeg_86_0(m)
	InitElemSeg_87_0(m)
	InitElemSeg_88_0(m)
	InitElemSeg_89_0(m)
	InitElemSeg_90_0(m)
	InitElemSeg_91_0(m)
	InitElemSeg_92_0(m)
	InitElemSeg_93_0(m)
	InitElemSeg_94_0(m)
	InitElemSeg_95_0(m)
	InitElemSeg_96_0(m)
	InitElemSeg_97_0(m)
	InitElemSeg_98_0(m)
	InitElemSeg_99_0(m)
	InitElemSeg_100_0(m)
	InitElemSeg_101_0(m)
	InitElemSeg_102_0(m)
	InitElemSeg_103_0(m)
	InitElemSeg_104_0(m)
	InitElemSeg_105_0(m)
	InitElemSeg_106_0(m)
	InitElemSeg_107_0(m)
	InitElemSeg_108_0(m)
	InitElemSeg_109_0(m)
	InitElemSeg_110_0(m)
	InitElemSeg_111_0(m)
	InitElemSeg_112_0(m)
	InitElemSeg_113_0(m)
	InitElemSeg_114_0(m)
	InitElemSeg_115_0(m)
	InitElemSeg_116_0(m)
	InitElemSeg_117_0(m)
	InitElemSeg_118_0(m)
	InitElemSeg_119_0(m)
	InitElemSeg_120_0(m)
	InitElemSeg_121_0(m)
	InitElemSeg_122_0(m)
	InitElemSeg_123_0(m)
	InitElemSeg_124_0(m)
	InitElemSeg_125_0(m)
	InitElemSeg_126_0(m)
	InitElemSeg_127_0(m)
	InitElemSeg_128_0(m)
	InitElemSeg_129_0(m)
	InitElemSeg_130_0(m)
	InitElemSeg_131_0(m)
	InitElemSeg_131_1(m)
	InitElemSeg_132_0(m)
	InitElemSeg_132_1(m)
	InitElemSeg_133_0(m)
	InitElemSeg_133_1(m)
	InitElemSeg_134_0(m)
	InitElemSeg_134_1(m)
	InitElemSeg_135_0(m)
	InitElemSeg_135_1(m)
	InitElemSeg_136_0(m)
	InitElemSeg_136_1(m)
	InitElemSeg_136_2(m)
	InitElemSeg_136_3(m)
	InitElemSeg_137_0(m)
	InitElemSeg_137_1(m)
	InitElemSeg_137_2(m)
	InitElemSeg_137_3(m)
	InitElemSeg_137_4(m)
	InitElemSeg_137_5(m)
	InitElemSeg_137_6(m)
	InitElemSeg_137_7(m)
	InitElemSeg_137_8(m)
	InitElemSeg_138_0(m)
	InitElemSeg_138_1(m)
	InitElemSeg_138_2(m)
	InitElemSeg_138_3(m)
	InitElemSeg_138_4(m)
	m.DataSegs = [][]byte{wasm2goData_data_bin[0:13092], wasm2goData_data_bin[13092:18048], wasm2goData_data_bin[18048:18272], wasm2goData_data_bin[18272:21176], wasm2goData_data_bin[21176:21344], wasm2goData_data_bin[21344:21400], wasm2goData_data_bin[21400:21584], wasm2goData_data_bin[21584:21648], wasm2goData_data_bin[21648:21688], wasm2goData_data_bin[21688:22112], wasm2goData_data_bin[22112:22448], wasm2goData_data_bin[22448:22456], wasm2goData_data_bin[22456:23576], wasm2goData_data_bin[23576:23856], wasm2goData_data_bin[23856:23872], wasm2goData_data_bin[23872:23888], wasm2goData_data_bin[23888:24400], wasm2goData_data_bin[24400:24408], wasm2goData_data_bin[24408:24416], wasm2goData_data_bin[24416:49856], wasm2goData_data_bin[49856:58584], wasm2goData_data_bin[58584:1010268], wasm2goData_data_bin[1010268:1010500], wasm2goData_data_bin[1010500:1010732], wasm2goData_data_bin[1010732:1010964], wasm2goData_data_bin[1010964:1011196], wasm2goData_data_bin[1011196:1011428], wasm2goData_data_bin[1011428:1048721], wasm2goData_data_bin[1048721:1055201], wasm2goData_data_bin[1055201:1055633], wasm2goData_data_bin[1055633:1055681], wasm2goData_data_bin[1055681:1086597], wasm2goData_data_bin[1086597:2227853], wasm2goData_data_bin[2227853:2232013], wasm2goData_data_bin[2232013:2234123], wasm2goData_data_bin[2234123:2234142], wasm2goData_data_bin[2234142:2234198], wasm2goData_data_bin[2234198:2234338], wasm2goData_data_bin[2234338:2234338]}
	Fn90(m)
	return m
}
func newFromSnapshotLimit(wasi_snapshot_preview1 base.Wasi_snapshot_preview1Imports, env base.EnvImports, unkernel base.UnkernelImports, memory []byte, memSize uint64, globals []uint64, limit uint64) *base.Module {
	m := &base.Module{Wasi_snapshot_preview1: wasi_snapshot_preview1, Env: env, Unkernel: unkernel, StepsShared: &base.StepBudget{}}
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	m.MemMu = &sync.Mutex{}
	m.MemSize = &atomic.Uint64{}
	m.Threads = &base.ThreadPool{}
	m.MaxMem = min(limit, 68719476736)
	m.Memory = memory
	if memSize > 281474976710656 {
		panic("wasm2go: memory size exceeds the implementation limit (281474976710656 bytes)")
	}
	if memSize > uint64(len(memory)) {
		panic("wasm2go: memory size exceeds the memory handed in")
	}
	m.Memory = base.AdoptCallerMemory(m, memory, memSize, true)
	m.MemSize.Store(memSize)
	m.MemShared = true
	m.M = unsafe.Pointer(unsafe.SliceData(m.Memory))
	m.T0 = make([]any, 9679)
	m.G0 = int64(0)
	m.G1 = int64(0)
	m.G2 = int32(0)
	m.G3 = int64(0)
	m.G4 = int64(1032496)
	m.G5 = int64(2325632)
	m.G6 = int64(1185536)
	m.G7 = int64(12207488)
	m.G8 = int64(12207488)
	InitElemSeg_2_0(m)
	InitElemSeg_7_0(m)
	InitElemSeg_13_0(m)
	InitElemSeg_14_0(m)
	InitElemSeg_15_0(m)
	InitElemSeg_17_0(m)
	InitElemSeg_18_0(m)
	InitElemSeg_20_0(m)
	InitElemSeg_21_0(m)
	InitElemSeg_22_0(m)
	InitElemSeg_23_0(m)
	InitElemSeg_24_0(m)
	InitElemSeg_25_0(m)
	InitElemSeg_26_0(m)
	InitElemSeg_27_0(m)
	InitElemSeg_28_0(m)
	InitElemSeg_29_0(m)
	InitElemSeg_30_0(m)
	InitElemSeg_31_0(m)
	InitElemSeg_32_0(m)
	InitElemSeg_33_0(m)
	InitElemSeg_34_0(m)
	InitElemSeg_35_0(m)
	InitElemSeg_36_0(m)
	InitElemSeg_37_0(m)
	InitElemSeg_38_0(m)
	InitElemSeg_39_0(m)
	InitElemSeg_40_0(m)
	InitElemSeg_41_0(m)
	InitElemSeg_42_0(m)
	InitElemSeg_43_0(m)
	InitElemSeg_44_0(m)
	InitElemSeg_45_0(m)
	InitElemSeg_46_0(m)
	InitElemSeg_47_0(m)
	InitElemSeg_48_0(m)
	InitElemSeg_49_0(m)
	InitElemSeg_50_0(m)
	InitElemSeg_51_0(m)
	InitElemSeg_52_0(m)
	InitElemSeg_53_0(m)
	InitElemSeg_54_0(m)
	InitElemSeg_55_0(m)
	InitElemSeg_56_0(m)
	InitElemSeg_57_0(m)
	InitElemSeg_58_0(m)
	InitElemSeg_59_0(m)
	InitElemSeg_60_0(m)
	InitElemSeg_61_0(m)
	InitElemSeg_62_0(m)
	InitElemSeg_63_0(m)
	InitElemSeg_64_0(m)
	InitElemSeg_65_0(m)
	InitElemSeg_66_0(m)
	InitElemSeg_67_0(m)
	InitElemSeg_68_0(m)
	InitElemSeg_69_0(m)
	InitElemSeg_70_0(m)
	InitElemSeg_71_0(m)
	InitElemSeg_72_0(m)
	InitElemSeg_73_0(m)
	InitElemSeg_74_0(m)
	InitElemSeg_75_0(m)
	InitElemSeg_76_0(m)
	InitElemSeg_77_0(m)
	InitElemSeg_78_0(m)
	InitElemSeg_79_0(m)
	InitElemSeg_80_0(m)
	InitElemSeg_81_0(m)
	InitElemSeg_82_0(m)
	InitElemSeg_83_0(m)
	InitElemSeg_84_0(m)
	InitElemSeg_85_0(m)
	InitElemSeg_86_0(m)
	InitElemSeg_87_0(m)
	InitElemSeg_88_0(m)
	InitElemSeg_89_0(m)
	InitElemSeg_90_0(m)
	InitElemSeg_91_0(m)
	InitElemSeg_92_0(m)
	InitElemSeg_93_0(m)
	InitElemSeg_94_0(m)
	InitElemSeg_95_0(m)
	InitElemSeg_96_0(m)
	InitElemSeg_97_0(m)
	InitElemSeg_98_0(m)
	InitElemSeg_99_0(m)
	InitElemSeg_100_0(m)
	InitElemSeg_101_0(m)
	InitElemSeg_102_0(m)
	InitElemSeg_103_0(m)
	InitElemSeg_104_0(m)
	InitElemSeg_105_0(m)
	InitElemSeg_106_0(m)
	InitElemSeg_107_0(m)
	InitElemSeg_108_0(m)
	InitElemSeg_109_0(m)
	InitElemSeg_110_0(m)
	InitElemSeg_111_0(m)
	InitElemSeg_112_0(m)
	InitElemSeg_113_0(m)
	InitElemSeg_114_0(m)
	InitElemSeg_115_0(m)
	InitElemSeg_116_0(m)
	InitElemSeg_117_0(m)
	InitElemSeg_118_0(m)
	InitElemSeg_119_0(m)
	InitElemSeg_120_0(m)
	InitElemSeg_121_0(m)
	InitElemSeg_122_0(m)
	InitElemSeg_123_0(m)
	InitElemSeg_124_0(m)
	InitElemSeg_125_0(m)
	InitElemSeg_126_0(m)
	InitElemSeg_127_0(m)
	InitElemSeg_128_0(m)
	InitElemSeg_129_0(m)
	InitElemSeg_130_0(m)
	InitElemSeg_131_0(m)
	InitElemSeg_131_1(m)
	InitElemSeg_132_0(m)
	InitElemSeg_132_1(m)
	InitElemSeg_133_0(m)
	InitElemSeg_133_1(m)
	InitElemSeg_134_0(m)
	InitElemSeg_134_1(m)
	InitElemSeg_135_0(m)
	InitElemSeg_135_1(m)
	InitElemSeg_136_0(m)
	InitElemSeg_136_1(m)
	InitElemSeg_136_2(m)
	InitElemSeg_136_3(m)
	InitElemSeg_137_0(m)
	InitElemSeg_137_1(m)
	InitElemSeg_137_2(m)
	InitElemSeg_137_3(m)
	InitElemSeg_137_4(m)
	InitElemSeg_137_5(m)
	InitElemSeg_137_6(m)
	InitElemSeg_137_7(m)
	InitElemSeg_137_8(m)
	InitElemSeg_138_0(m)
	InitElemSeg_138_1(m)
	InitElemSeg_138_2(m)
	InitElemSeg_138_3(m)
	InitElemSeg_138_4(m)
	m.DataSegs = [][]byte{wasm2goData_data_bin[0:13092], wasm2goData_data_bin[13092:18048], wasm2goData_data_bin[18048:18272], wasm2goData_data_bin[18272:21176], wasm2goData_data_bin[21176:21344], wasm2goData_data_bin[21344:21400], wasm2goData_data_bin[21400:21584], wasm2goData_data_bin[21584:21648], wasm2goData_data_bin[21648:21688], wasm2goData_data_bin[21688:22112], wasm2goData_data_bin[22112:22448], wasm2goData_data_bin[22448:22456], wasm2goData_data_bin[22456:23576], wasm2goData_data_bin[23576:23856], wasm2goData_data_bin[23856:23872], wasm2goData_data_bin[23872:23888], wasm2goData_data_bin[23888:24400], wasm2goData_data_bin[24400:24408], wasm2goData_data_bin[24408:24416], wasm2goData_data_bin[24416:49856], wasm2goData_data_bin[49856:58584], wasm2goData_data_bin[58584:1010268], wasm2goData_data_bin[1010268:1010500], wasm2goData_data_bin[1010500:1010732], wasm2goData_data_bin[1010732:1010964], wasm2goData_data_bin[1010964:1011196], wasm2goData_data_bin[1011196:1011428], wasm2goData_data_bin[1011428:1048721], wasm2goData_data_bin[1048721:1055201], wasm2goData_data_bin[1055201:1055633], wasm2goData_data_bin[1055633:1055681], wasm2goData_data_bin[1055681:1086597], wasm2goData_data_bin[1086597:2227853], wasm2goData_data_bin[2227853:2232013], wasm2goData_data_bin[2232013:2234123], wasm2goData_data_bin[2234123:2234142], wasm2goData_data_bin[2234142:2234198], wasm2goData_data_bin[2234198:2234338], wasm2goData_data_bin[2234338:2234338]}
	base.RestoreGlobals(m, globals)
	return m
}
func NewFromSnapshot(wasi_snapshot_preview1 base.Wasi_snapshot_preview1Imports, env base.EnvImports, unkernel base.UnkernelImports, memory []byte, memSize uint64, globals []uint64) *base.Module {
	return newFromSnapshotLimit(wasi_snapshot_preview1, env, unkernel, memory, memSize, globals, uint64(len(memory)))
}
// InstallDataSegments copies the module's active data segments into
// memory, as New does into the memory it allocates. NewWithMemory takes
// its memory as it is: a fresh memory (all zeros, InitialMemoryBytes
// long or more) gets the segments from here first.
func InstallDataSegments(memory []byte) {
	m := &base.Module{}
	m.Memory = memory
	_ = m
}
func KwResume(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn153(m)
}
func WasmHostIrqs(m *base.Module) int64 {
	return m.G5
}
func KwSecondaryEntry(m *base.Module, l0 int64) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn154(m, l0)
}
func KwSecondaryResume(m *base.Module, l0 int64) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn155(m, l0)
}
func RetFromFork(m *base.Module, l0 int64, l1 int64) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn156(m, l0, l1)
}
func Start(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn157(m)
}
func WasmInitMemoryFlag(m *base.Module) int64 {
	return m.G8
}
// Memory returns the linear memory. A memory in a guarded reservation
// (on 64-bit linux and darwin) lives outside the Go heap, so
// the slice is valid only while m is reachable and its memory has
// not been released.
func Memory(m *base.Module) []byte {
	return m.Memory
}
// GrowMemory grows the module's linear memory by pages wasm pages (64 KiB
// each), as memory.grow does when the guest executes it, and returns the
// previous size in pages, or -1 when the memory cannot grow that far. It is
// the embedder's side of memory.grow: a module that imports its memory is
// given its size this way before it runs. It must not be called while
// guest code runs on another goroutine, unless the memory is shared.
func GrowMemory(m *base.Module, pages int64) int64 {
	return base.MemoryGrow64(m, pages)
}
// ReleaseMemory gives back now the address space the runtime reserved for
// the module's linear memory (on 64-bit linux and darwin), instead of when
// the garbage collector finds the module unreachable: a process that makes
// modules faster than it collects them runs out of address space. Nothing
// may run the module's code or touch its memory any more; the module is left
// without a memory. A memory the constructor was handed stays its caller's
// to release (UnmapMemory), and a heap memory the collector's.
func ReleaseMemory(m *base.Module) {
	base.ReleaseMemory(m)
}
//go:embed data.bin
var wasm2goData_data_bin []byte
