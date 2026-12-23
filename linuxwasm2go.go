package linuxwasm2go

import (
	base "github.com/goccy/linuxwasm2go/base"
	"sync"
	"sync/atomic"
	"unsafe"
	_ "github.com/goccy/linuxwasm2go/p115"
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
	if __memcap < 12124160 {
		__memcap = 12124160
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
	if __memlimit < 12124160 {
		__memlimit = 12124160
	}
	if uint64(__memcap) > __memlimit {
		__memcap = int(__memlimit)
	}
	m.MaxMem = __memlimit
	m.Memory = base.InitLinearMemory(m, uint64(__memcap), uint64(__memcap))
	m.MemSize.Store(12124160)
	m.MemShared = true
	m.M = unsafe.Pointer(unsafe.SliceData(m.Memory))
	m.T0 = make([]any, 9381)
	m.G0 = int64(0)
	m.G1 = int64(0)
	m.G2 = int32(0)
	m.G3 = int64(0)
	m.G4 = int64(1015632)
	m.G5 = int64(2276096)
	m.G6 = int64(1136384)
	m.G7 = int64(12075786)
	m.G8 = int64(12075788)
	InitElemSeg_1_0(m)
	InitElemSeg_3_0(m)
	InitElemSeg_4_0(m)
	InitElemSeg_5_0(m)
	InitElemSeg_6_0(m)
	InitElemSeg_7_0(m)
	InitElemSeg_8_0(m)
	InitElemSeg_9_0(m)
	InitElemSeg_10_0(m)
	InitElemSeg_11_0(m)
	InitElemSeg_12_0(m)
	InitElemSeg_13_0(m)
	InitElemSeg_14_0(m)
	InitElemSeg_15_0(m)
	InitElemSeg_16_0(m)
	InitElemSeg_17_0(m)
	InitElemSeg_18_0(m)
	InitElemSeg_19_0(m)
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
	InitElemSeg_109_1(m)
	InitElemSeg_110_0(m)
	InitElemSeg_110_1(m)
	InitElemSeg_111_0(m)
	InitElemSeg_111_1(m)
	InitElemSeg_112_0(m)
	InitElemSeg_112_1(m)
	InitElemSeg_113_0(m)
	InitElemSeg_113_1(m)
	InitElemSeg_113_2(m)
	InitElemSeg_113_3(m)
	InitElemSeg_114_0(m)
	InitElemSeg_114_1(m)
	InitElemSeg_114_2(m)
	InitElemSeg_114_3(m)
	InitElemSeg_114_4(m)
	InitElemSeg_114_5(m)
	InitElemSeg_114_6(m)
	InitElemSeg_114_7(m)
	InitElemSeg_114_8(m)
	InitElemSeg_114_9(m)
	InitElemSeg_115_0(m)
	InitElemSeg_115_1(m)
	InitElemSeg_115_2(m)
	m.DataSegs = [][]byte{wasm2goData_data_bin[0:13076], wasm2goData_data_bin[13076:18016], wasm2goData_data_bin[18016:18240], wasm2goData_data_bin[18240:21120], wasm2goData_data_bin[21120:21280], wasm2goData_data_bin[21280:21336], wasm2goData_data_bin[21336:21504], wasm2goData_data_bin[21504:21568], wasm2goData_data_bin[21568:21600], wasm2goData_data_bin[21600:22024], wasm2goData_data_bin[22024:22360], wasm2goData_data_bin[22360:22368], wasm2goData_data_bin[22368:23488], wasm2goData_data_bin[23488:23768], wasm2goData_data_bin[23768:23784], wasm2goData_data_bin[23784:23800], wasm2goData_data_bin[23800:24312], wasm2goData_data_bin[24312:24320], wasm2goData_data_bin[24320:49760], wasm2goData_data_bin[49760:58488], wasm2goData_data_bin[58488:958840], wasm2goData_data_bin[958840:959072], wasm2goData_data_bin[959072:959304], wasm2goData_data_bin[959304:959536], wasm2goData_data_bin[959536:959768], wasm2goData_data_bin[959768:960000], wasm2goData_data_bin[960000:996717], wasm2goData_data_bin[996717:1003197], wasm2goData_data_bin[1003197:1003629], wasm2goData_data_bin[1003629:1003677], wasm2goData_data_bin[1003677:1034593], wasm2goData_data_bin[1034593:2175521], wasm2goData_data_bin[2175521:2179681], wasm2goData_data_bin[2179681:2181782], wasm2goData_data_bin[2181782:2181801], wasm2goData_data_bin[2181801:2181857], wasm2goData_data_bin[2181857:2181997], wasm2goData_data_bin[2181997:2181997]}
	Fn88(m)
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

const InitialMemoryBytes = 12124160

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
	m.T0 = make([]any, 9381)
	m.G0 = int64(0)
	m.G1 = int64(0)
	m.G2 = int32(0)
	m.G3 = int64(0)
	m.G4 = int64(1015632)
	m.G5 = int64(2276096)
	m.G6 = int64(1136384)
	m.G7 = int64(12075786)
	m.G8 = int64(12075788)
	InitElemSeg_1_0(m)
	InitElemSeg_3_0(m)
	InitElemSeg_4_0(m)
	InitElemSeg_5_0(m)
	InitElemSeg_6_0(m)
	InitElemSeg_7_0(m)
	InitElemSeg_8_0(m)
	InitElemSeg_9_0(m)
	InitElemSeg_10_0(m)
	InitElemSeg_11_0(m)
	InitElemSeg_12_0(m)
	InitElemSeg_13_0(m)
	InitElemSeg_14_0(m)
	InitElemSeg_15_0(m)
	InitElemSeg_16_0(m)
	InitElemSeg_17_0(m)
	InitElemSeg_18_0(m)
	InitElemSeg_19_0(m)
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
	InitElemSeg_109_1(m)
	InitElemSeg_110_0(m)
	InitElemSeg_110_1(m)
	InitElemSeg_111_0(m)
	InitElemSeg_111_1(m)
	InitElemSeg_112_0(m)
	InitElemSeg_112_1(m)
	InitElemSeg_113_0(m)
	InitElemSeg_113_1(m)
	InitElemSeg_113_2(m)
	InitElemSeg_113_3(m)
	InitElemSeg_114_0(m)
	InitElemSeg_114_1(m)
	InitElemSeg_114_2(m)
	InitElemSeg_114_3(m)
	InitElemSeg_114_4(m)
	InitElemSeg_114_5(m)
	InitElemSeg_114_6(m)
	InitElemSeg_114_7(m)
	InitElemSeg_114_8(m)
	InitElemSeg_114_9(m)
	InitElemSeg_115_0(m)
	InitElemSeg_115_1(m)
	InitElemSeg_115_2(m)
	m.DataSegs = [][]byte{wasm2goData_data_bin[0:13076], wasm2goData_data_bin[13076:18016], wasm2goData_data_bin[18016:18240], wasm2goData_data_bin[18240:21120], wasm2goData_data_bin[21120:21280], wasm2goData_data_bin[21280:21336], wasm2goData_data_bin[21336:21504], wasm2goData_data_bin[21504:21568], wasm2goData_data_bin[21568:21600], wasm2goData_data_bin[21600:22024], wasm2goData_data_bin[22024:22360], wasm2goData_data_bin[22360:22368], wasm2goData_data_bin[22368:23488], wasm2goData_data_bin[23488:23768], wasm2goData_data_bin[23768:23784], wasm2goData_data_bin[23784:23800], wasm2goData_data_bin[23800:24312], wasm2goData_data_bin[24312:24320], wasm2goData_data_bin[24320:49760], wasm2goData_data_bin[49760:58488], wasm2goData_data_bin[58488:958840], wasm2goData_data_bin[958840:959072], wasm2goData_data_bin[959072:959304], wasm2goData_data_bin[959304:959536], wasm2goData_data_bin[959536:959768], wasm2goData_data_bin[959768:960000], wasm2goData_data_bin[960000:996717], wasm2goData_data_bin[996717:1003197], wasm2goData_data_bin[1003197:1003629], wasm2goData_data_bin[1003629:1003677], wasm2goData_data_bin[1003677:1034593], wasm2goData_data_bin[1034593:2175521], wasm2goData_data_bin[2175521:2179681], wasm2goData_data_bin[2179681:2181782], wasm2goData_data_bin[2181782:2181801], wasm2goData_data_bin[2181801:2181857], wasm2goData_data_bin[2181857:2181997], wasm2goData_data_bin[2181997:2181997]}
	Fn88(m)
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
	m.T0 = make([]any, 9381)
	m.G0 = int64(0)
	m.G1 = int64(0)
	m.G2 = int32(0)
	m.G3 = int64(0)
	m.G4 = int64(1015632)
	m.G5 = int64(2276096)
	m.G6 = int64(1136384)
	m.G7 = int64(12075786)
	m.G8 = int64(12075788)
	InitElemSeg_1_0(m)
	InitElemSeg_3_0(m)
	InitElemSeg_4_0(m)
	InitElemSeg_5_0(m)
	InitElemSeg_6_0(m)
	InitElemSeg_7_0(m)
	InitElemSeg_8_0(m)
	InitElemSeg_9_0(m)
	InitElemSeg_10_0(m)
	InitElemSeg_11_0(m)
	InitElemSeg_12_0(m)
	InitElemSeg_13_0(m)
	InitElemSeg_14_0(m)
	InitElemSeg_15_0(m)
	InitElemSeg_16_0(m)
	InitElemSeg_17_0(m)
	InitElemSeg_18_0(m)
	InitElemSeg_19_0(m)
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
	InitElemSeg_109_1(m)
	InitElemSeg_110_0(m)
	InitElemSeg_110_1(m)
	InitElemSeg_111_0(m)
	InitElemSeg_111_1(m)
	InitElemSeg_112_0(m)
	InitElemSeg_112_1(m)
	InitElemSeg_113_0(m)
	InitElemSeg_113_1(m)
	InitElemSeg_113_2(m)
	InitElemSeg_113_3(m)
	InitElemSeg_114_0(m)
	InitElemSeg_114_1(m)
	InitElemSeg_114_2(m)
	InitElemSeg_114_3(m)
	InitElemSeg_114_4(m)
	InitElemSeg_114_5(m)
	InitElemSeg_114_6(m)
	InitElemSeg_114_7(m)
	InitElemSeg_114_8(m)
	InitElemSeg_114_9(m)
	InitElemSeg_115_0(m)
	InitElemSeg_115_1(m)
	InitElemSeg_115_2(m)
	m.DataSegs = [][]byte{wasm2goData_data_bin[0:13076], wasm2goData_data_bin[13076:18016], wasm2goData_data_bin[18016:18240], wasm2goData_data_bin[18240:21120], wasm2goData_data_bin[21120:21280], wasm2goData_data_bin[21280:21336], wasm2goData_data_bin[21336:21504], wasm2goData_data_bin[21504:21568], wasm2goData_data_bin[21568:21600], wasm2goData_data_bin[21600:22024], wasm2goData_data_bin[22024:22360], wasm2goData_data_bin[22360:22368], wasm2goData_data_bin[22368:23488], wasm2goData_data_bin[23488:23768], wasm2goData_data_bin[23768:23784], wasm2goData_data_bin[23784:23800], wasm2goData_data_bin[23800:24312], wasm2goData_data_bin[24312:24320], wasm2goData_data_bin[24320:49760], wasm2goData_data_bin[49760:58488], wasm2goData_data_bin[58488:958840], wasm2goData_data_bin[958840:959072], wasm2goData_data_bin[959072:959304], wasm2goData_data_bin[959304:959536], wasm2goData_data_bin[959536:959768], wasm2goData_data_bin[959768:960000], wasm2goData_data_bin[960000:996717], wasm2goData_data_bin[996717:1003197], wasm2goData_data_bin[1003197:1003629], wasm2goData_data_bin[1003629:1003677], wasm2goData_data_bin[1003677:1034593], wasm2goData_data_bin[1034593:2175521], wasm2goData_data_bin[2175521:2179681], wasm2goData_data_bin[2179681:2181782], wasm2goData_data_bin[2181782:2181801], wasm2goData_data_bin[2181801:2181857], wasm2goData_data_bin[2181857:2181997], wasm2goData_data_bin[2181997:2181997]}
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
	Fn151(m)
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
	Fn152(m, l0)
}
func KwSecondaryResume(m *base.Module, l0 int64) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn153(m, l0)
}
func RetFromFork(m *base.Module, l0 int64, l1 int64) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn154(m, l0, l1)
}
func Start(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn155(m)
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
