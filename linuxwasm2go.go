package linuxwasm2go

import (
	base "github.com/goccy/linuxwasm2go/base"
	"sync"
	"sync/atomic"
	"unsafe"
	_ "github.com/goccy/linuxwasm2go/p6"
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
	if __memcap < 11468800 {
		__memcap = 11468800
	}
	m.MemMu = &sync.Mutex{}
	m.MemSize = &atomic.Uint64{}
	m.Threads = &base.ThreadPool{}
	__memlimit := uint64(reserveBytes)
	if reserveBytes <= 0 || __memlimit > 68719476736 {
		__memlimit = 68719476736
	}
	if __memlimit < 11468800 {
		__memlimit = 11468800
	}
	if uint64(__memcap) > __memlimit {
		__memcap = int(__memlimit)
	}
	m.MaxMem = __memlimit
	m.Memory = base.InitLinearMemory(m, uint64(11468800), uint64(__memcap))
	m.MemSize.Store(11468800)
	m.M = unsafe.Pointer(unsafe.SliceData(m.Memory))
	m.T0 = make([]any, 8833)
	m.G0 = int64(0)
	m.G1 = int64(0)
	m.G2 = int64(938192)
	m.G3 = int64(1685248)
	m.G4 = int64(1031552)
	m.G5 = int64(11454964)
	InitElemSeg_0_0(m)
	InitElemSeg_1_0(m)
	InitElemSeg_2_0(m)
	InitElemSeg_3_0(m)
	InitElemSeg_3_1(m)
	InitElemSeg_4_0(m)
	InitElemSeg_4_1(m)
	InitElemSeg_4_2(m)
	InitElemSeg_5_0(m)
	InitElemSeg_5_1(m)
	InitElemSeg_5_2(m)
	InitElemSeg_5_3(m)
	InitElemSeg_5_4(m)
	InitElemSeg_6_0(m)
	InitElemSeg_6_1(m)
	InitElemSeg_6_2(m)
	InitElemSeg_6_3(m)
	InitElemSeg_6_4(m)
	InitElemSeg_6_5(m)
	InitElemSeg_6_6(m)
	InitElemSeg_6_7(m)
	InitElemSeg_6_8(m)
	InitElemSeg_6_9(m)
	InitElemSeg_6_10(m)
	InitElemSeg_6_11(m)
	InitElemSeg_6_12(m)
	InitElemSeg_6_13(m)
	InitElemSeg_6_14(m)
	InitElemSeg_6_15(m)
	InitElemSeg_6_16(m)
	InitElemSeg_6_17(m)
	InitElemSeg_6_18(m)
	InitElemSeg_6_19(m)
	InitElemSeg_6_20(m)
	InitElemSeg_6_21(m)
	InitElemSeg_6_22(m)
	InitElemSeg_6_23(m)
	InitElemSeg_6_24(m)
	m.DataEnd = 1685388
	initData_0(m)
	Fn83(m)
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

const InitialMemoryBytes = 11468800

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
	m.Memory = base.AdoptCallerMemory(m, memory, memSize, false)
	m.MemSize.Store(memSize)
	m.M = unsafe.Pointer(unsafe.SliceData(m.Memory))
	m.T0 = make([]any, 8833)
	m.G0 = int64(0)
	m.G1 = int64(0)
	m.G2 = int64(938192)
	m.G3 = int64(1685248)
	m.G4 = int64(1031552)
	m.G5 = int64(11454964)
	InitElemSeg_0_0(m)
	InitElemSeg_1_0(m)
	InitElemSeg_2_0(m)
	InitElemSeg_3_0(m)
	InitElemSeg_3_1(m)
	InitElemSeg_4_0(m)
	InitElemSeg_4_1(m)
	InitElemSeg_4_2(m)
	InitElemSeg_5_0(m)
	InitElemSeg_5_1(m)
	InitElemSeg_5_2(m)
	InitElemSeg_5_3(m)
	InitElemSeg_5_4(m)
	InitElemSeg_6_0(m)
	InitElemSeg_6_1(m)
	InitElemSeg_6_2(m)
	InitElemSeg_6_3(m)
	InitElemSeg_6_4(m)
	InitElemSeg_6_5(m)
	InitElemSeg_6_6(m)
	InitElemSeg_6_7(m)
	InitElemSeg_6_8(m)
	InitElemSeg_6_9(m)
	InitElemSeg_6_10(m)
	InitElemSeg_6_11(m)
	InitElemSeg_6_12(m)
	InitElemSeg_6_13(m)
	InitElemSeg_6_14(m)
	InitElemSeg_6_15(m)
	InitElemSeg_6_16(m)
	InitElemSeg_6_17(m)
	InitElemSeg_6_18(m)
	InitElemSeg_6_19(m)
	InitElemSeg_6_20(m)
	InitElemSeg_6_21(m)
	InitElemSeg_6_22(m)
	InitElemSeg_6_23(m)
	InitElemSeg_6_24(m)
	m.DataEnd = 1685388
	Fn83(m)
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
	m.Memory = base.AdoptCallerMemory(m, memory, memSize, false)
	m.MemSize.Store(memSize)
	m.M = unsafe.Pointer(unsafe.SliceData(m.Memory))
	m.T0 = make([]any, 8833)
	m.G0 = int64(0)
	m.G1 = int64(0)
	m.G2 = int64(938192)
	m.G3 = int64(1685248)
	m.G4 = int64(1031552)
	m.G5 = int64(11454964)
	InitElemSeg_0_0(m)
	InitElemSeg_1_0(m)
	InitElemSeg_2_0(m)
	InitElemSeg_3_0(m)
	InitElemSeg_3_1(m)
	InitElemSeg_4_0(m)
	InitElemSeg_4_1(m)
	InitElemSeg_4_2(m)
	InitElemSeg_5_0(m)
	InitElemSeg_5_1(m)
	InitElemSeg_5_2(m)
	InitElemSeg_5_3(m)
	InitElemSeg_5_4(m)
	InitElemSeg_6_0(m)
	InitElemSeg_6_1(m)
	InitElemSeg_6_2(m)
	InitElemSeg_6_3(m)
	InitElemSeg_6_4(m)
	InitElemSeg_6_5(m)
	InitElemSeg_6_6(m)
	InitElemSeg_6_7(m)
	InitElemSeg_6_8(m)
	InitElemSeg_6_9(m)
	InitElemSeg_6_10(m)
	InitElemSeg_6_11(m)
	InitElemSeg_6_12(m)
	InitElemSeg_6_13(m)
	InitElemSeg_6_14(m)
	InitElemSeg_6_15(m)
	InitElemSeg_6_16(m)
	InitElemSeg_6_17(m)
	InitElemSeg_6_18(m)
	InitElemSeg_6_19(m)
	InitElemSeg_6_20(m)
	InitElemSeg_6_21(m)
	InitElemSeg_6_22(m)
	InitElemSeg_6_23(m)
	InitElemSeg_6_24(m)
	m.DataEnd = 1685388
	base.RestoreGlobals(m, globals)
	return m
}
func NewFromSnapshot(wasi_snapshot_preview1 base.Wasi_snapshot_preview1Imports, env base.EnvImports, unkernel base.UnkernelImports, memory []byte, memSize uint64, globals []uint64) *base.Module {
	return newFromSnapshotLimit(wasi_snapshot_preview1, env, unkernel, memory, memSize, globals, uint64(len(memory)))
}
func initData_0(m *base.Module) {
	copy(m.Memory[65536:], wasm2goData_data_bin[0:23080])
	copy(m.Memory[90112:], wasm2goData_data_bin[23080:924920])
	copy(m.Memory[1015808:], wasm2goData_data_bin[924920:1594500])
}
// InstallDataSegments copies the module's active data segments into
// memory, as New does into the memory it allocates. NewWithMemory takes
// its memory as it is: a fresh memory (all zeros, InitialMemoryBytes
// long or more) gets the segments from here first.
func InstallDataSegments(memory []byte) {
	m := &base.Module{}
	m.Memory = memory
	initData_0(m)
}
func KwResume(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn146(m)
}
func RetFromFork(m *base.Module, l0 int64, l1 int64) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn147(m, l0, l1)
}
func Start(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn148(m)
}
func WasmHostIrqs(m *base.Module) int64 {
	return m.G3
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
