//go:build !(linux || darwin) || !arm64 && !amd64

package p138

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "github.com/goccy/linuxwasm2go/p137"
	"sync/atomic"
	"unsafe"
)

func Fn91(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	a = 1
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, _consts[1])) = a
	return a
}
func Fn92(m *base.Module, l0 int64) int32 {
	a := m.M
	if !guarded && m.MemSize.Load() < uint64(_consts[2]) {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 10
	return 0
}
func Fn93(m *base.Module, l0 int64) int32 {
	a := m.M
	if !guarded && m.MemSize.Load() < uint64(_consts[2]) {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 4
	return 0
}
func Fn95(m *base.Module, l0 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e := m.M
	var c, f, d, a int64
	c = 0
	f = m.G0
	d = 16
	a = f - d
	m.G0 = a
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(e, uint64(a)+8)) = c
	m.StepsLeft = b - 1
	Fn1592(m, 127375, c)
	e = m.M
	b = m.StepsLeft
	m.G0 = a + d
	m.StepsLeft = b
	return 0
}
func Fn104(m *base.Module, l0 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e := m.M
	var c, f, d, a int64
	c = 0
	f = m.G0
	d = 16
	a = f - d
	m.G0 = a
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(e, uint64(a)+8)) = c
	m.StepsLeft = b - 1
	Fn1592(m, 128743, c)
	e = m.M
	b = m.StepsLeft
	m.G0 = a + d
	m.StepsLeft = b
	return 0
}
func Fn116(m *base.Module, l0 int64) int32 {
	a := m.M
	if !guarded && m.MemSize.Load() < uint64(_consts[4]) {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, _consts[5])) = l0
	return 1
}
func Fn117(m *base.Module, l0 int64) int32 {
	a := m.M
	if !guarded && m.MemSize.Load() < uint64(_consts[5]) {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, _consts[6])) = l0
	return 1
}
func Fn118(m *base.Module, l0 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var e, f, d int32
	var h, a, g int64
	e = 0
	h = m.G0
	a = h - 16
	m.G0 = a
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(c, uint64(a)+8)) = 0
	m.StepsLeft = b - 1
	f = Fn8793(m, l0, e, a+8)
	c = m.M
	b = m.StepsLeft
	if f < e {
		d = f
	} else {
		g = *(*int64)(unsafe.Add(c, uint64(a)+8))
		if 4294967295 < uint64(g) {
			d = -34
		} else {
			if !guarded && m.MemSize.Load() < uint64(_consts[7]) {
				panic(oob{})
			}
			*(*uint32)(unsafe.Add(c, _consts[4])) = uint32(g)
			d = 0
		}
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return base.B2i32(d == 0)
}
func Fn126(m *base.Module, l0 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var e, a, f, d, g int64
	var h int32
	e = m.G0
	a = e - 16
	m.G0 = a
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(c, uint64(a)+8)) = 0
	m.StepsLeft = b - 1
	f = Fn16246(m, l0, a+8)
	c = m.M
	b = m.StepsLeft
	d = *(*int64)(unsafe.Add(c, uint64(a)+8))
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+1)) >= 1<<48 {
		panic(oob{})
	}
	h = int32(*(*uint8)(unsafe.Add(c, uint64(d))))
	if h == 44 {
		m.StepsLeft = b - 1
		g = Fn16246(m, d+1, 0)
		c = m.M
		b = m.StepsLeft
		if !guarded && m.MemSize.Load() < uint64(_consts[8]) {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(c, _consts[9])) = g
		*(*int64)(unsafe.Add(c, _consts[10])) = f
	} else {
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return 0
}
func Fn131(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn3141(m, 0, 0, 1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn133(m *base.Module, l0 int64) int32 {
	e := m.M
	var b, f, g, c, d, a int32
	b = -22
	if l0 == 0 {
		a = b
		goto a
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	f = int32(*(*uint8)(unsafe.Add(e, uint64(l0))))
	switch f - 48 {
	case 0, 20, 22, 30, 52, 54, 62:
		goto c
	case 1, 21, 36, 41, 53, 68, 73:
		d = 1
		goto b
	default:
		a = b
	case 31, 63:
		goto d
	}
a:
	return base.B2i32(a == 0)
b:
	if !guarded && m.MemSize.Load() < uint64(_consts[11]) {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(e, _consts[12])) = uint8(d)
	a = 0
	goto a
d:
	if !guarded && uint64(l0+1)|(m.MemSize.Load()-uint64(l0+1+1)) >= 1<<48 {
		panic(oob{})
	}
	g = int32(*(*uint8)(unsafe.Add(e, uint64(l0+1))))
	c = base.I32_rotl(g-70, int32(29))
	if 5 < uint32(c) {
		a = b
		goto a
	}
	if int32(base.Ui32(int32(51))>>(uint(c)%32))&1 == 0 {
		a = b
		goto a
	}
	d = base.I32_wrap_i64(int64(base.Ui64(int64(1099511628032)) >> (uint(base.I64_extend_i32_u(c<<3)) % 64)))
	goto b
c:
	d = 0
	goto b
}
func Fn169(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	_ = b
	m.StepsLeft = a - 1
	b = Fn965(m, 2333920, l0, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn177(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, c, o, u, p, q, e, f, k, r, v, l, s int64
	var n, t, j int64
	var w, x, y, z, A, B, C int32
	g = m.G3
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+4)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int32)(unsafe.Add(a, uint64(g)))
	if w != 0 {
		m.StepsLeft = b - 1
		Fn166(m)
		a = m.M
		b = m.StepsLeft
	} else {
		m.G2 = 1
	}
	h = m.G1
	if guarded && uint64(h+12) >= m.MaxMem || !guarded && uint64(h+12)|(m.MemSize.Load()-uint64(h+12+4)) >= 1<<48 {
		panic(oob{})
	}
	i = int64(*(*uint32)(unsafe.Add(a, uint64(h+12))))
	if guarded && uint64(i<<3+12018992) >= m.MaxMem || !guarded && uint64(i<<3+12018992)|(m.MemSize.Load()-uint64(i<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(a, uint64(i<<3+12018992)))
	m.G2 = 0
	c = d + 106328
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+1)) >= 1<<48 {
		panic(oob{})
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint64(c))))
	if x&1 != 0 {
	} else {
		if !guarded && m.MemSize.Load() < uint64(_consts[13]) {
			panic(oob{})
		}
		y = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
		if y != 0 {
		} else {
			z = 1
			*(*uint8)(unsafe.Add(a, _consts[14])) = uint8(z)
			o = 0
			m.StepsLeft = b - 1
			Fn427(m, 199718, 1410, o, o)
			a = m.M
			b = m.StepsLeft
		}
	}
	if !guarded && uint64(d+106480)|(m.MemSize.Load()-uint64(d+106480+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(a, uint64(d+106480)))
	if u == 0 {
	} else {
		if !guarded && m.MemSize.Load() < uint64(_consts[15]) {
			panic(oob{})
		}
		A = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
		if A != 0 {
		} else {
			B = 1
			*(*uint8)(unsafe.Add(a, _consts[13])) = uint8(B)
			p = 0
			m.StepsLeft = b - 1
			Fn427(m, 199718, 1411, p, p)
			a = m.M
			b = m.StepsLeft
		}
	}
	q = *(*int64)(unsafe.Add(a, uint64(c)))
	*(*int64)(unsafe.Add(a, uint64(c))) = q & -6
	if q&2 != 0 {
		m.StepsLeft = b - 1
		e = Fn1964(m)
		a = m.M
		b = m.StepsLeft
		f = *(*int64)(unsafe.Add(a, uint64(d+106432)))
		if f <= e {
			k = e - f
			if k <= 9999999 {
				n = f + 10000000
			} else {
				r = 10000000
				v = base.I64_rem_u_s(k, r)
				l = k - v + f
				if e < l {
					s = l
				} else {
					s = l + r
				}
				n = s
			}
			*(*int64)(unsafe.Add(a, uint64(d+106432))) = n
			t = n
		} else {
			t = f
		}
		m.StepsLeft = b - 1
		Fn1287(m, e, t-10000000)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn2187(m, c, e)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	j = m.G3
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+4)) >= 1<<48 {
		panic(oob{})
	}
	C = *(*int32)(unsafe.Add(a, uint64(j)))
	if C != 0 {
		m.StepsLeft = b - 1
		Fn166(m)
		a = m.M
		b = m.StepsLeft
	} else {
		m.G2 = 1
	}
	m.StepsLeft = b - 1
	Fn1236(m, 235)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn180(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.M
	var a int32
	a = 1
	if !guarded && m.MemSize.Load() < uint64(_consts[16]) {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, _consts[17])) = a
	return a
}
func Fn184(m *base.Module, l0 int64, l1 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, l, b, e, n, i, o, d, j, f, g int64
	var p, k int32
	h = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[18]) {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = c - 1
	b = Fn3508(m, l, 4197568, 32)
	a = m.M
	c = m.StepsLeft
	if b != h {
		goto a
	}
b:
	k = -12
c:
	m.StepsLeft = c
	return k
a:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b))) = 2126
	if !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+16))) = 2127
	e = 24
	if !guarded && uint64(b+e)|(m.MemSize.Load()-uint64(b+e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+e))) = 58
	*(*int64)(unsafe.Add(a, uint64(b+8))) = 2128
	if guarded && uint64(l1+e) >= m.MaxMem || !guarded && uint64(l1+e)|(m.MemSize.Load()-uint64(l1+e+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, uint64(l1+e)))
	if n != 0 {
		goto d
	}
e:
	if !guarded && m.MemSize.Load() < uint64(_consts[20]) {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = c - 1
	d = Fn3490(m, o, 3520)
	a = m.M
	c = m.StepsLeft
	if d != 0 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn3483(m, b)
	a = m.M
	c = m.StepsLeft
	goto b
d:
	i = 0
	m.StepsLeft = c - 1
	Fn427(m, 281288, 62, i, i)
	a = m.M
	c = m.StepsLeft
	goto e
f:
	j = l1 + 24
	*(*int64)(unsafe.Add(a, uint64(j))) = d
	m.StepsLeft = c - 1
	Fn1487(m, d+56)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(d+96) >= m.MaxMem || !guarded && uint64(d+96)|(m.MemSize.Load()-uint64(d+96+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+96))) = l1
	if guarded && uint64(d+80) >= m.MaxMem || !guarded && uint64(d+80)|(m.MemSize.Load()-uint64(d+80+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+80))) = b
	f = l1 + 4
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+4)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int32)(unsafe.Add(a, uint64(f)))
	*(*int32)(unsafe.Add(a, uint64(f))) = p & -17
	g = *(*int64)(unsafe.Add(a, uint64(j)))
	if guarded && uint64(g+104) >= m.MaxMem || !guarded && uint64(g+104)|(m.MemSize.Load()-uint64(g+104+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+104))) = h
	k = 0
	goto c
}
func Fn218(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn258(m, 0)
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn220(m *base.Module, l0 int32) {
	var a, b int64
	var c, d int32
	_, _ = c, d
	if l0 != 0 {
		a = base.I64_extend_i32_s(l0)<<7 + 2330752
	} else {
		a = 2325632
	}
	b = 0
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+4)) >= 1<<48 {
		panic(oob{})
	}
	c = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(m.M, uint64(a))), base.Ui32(int32(16777216))))
	d = base.AtomicNotify_m64(m, a, b, int32(-1))
	return
}
func Fn221(m *base.Module, l0 int32) {
	var a, b int64
	var c, d int32
	_, _ = c, d
	if l0 != 0 {
		a = base.I64_extend_i32_s(l0)<<7 + 2330752
	} else {
		a = 2325632
	}
	b = 0
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+4)) >= 1<<48 {
		panic(oob{})
	}
	c = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(m.M, uint64(a))), base.Ui32(int32(33554432))))
	d = base.AtomicNotify_m64(m, a, b, int32(-1))
	return
}
func Fn235(m *base.Module) int32 {
	a := m.M
	if !guarded && m.MemSize.Load() < uint64(_consts[22]) {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, _consts[23])) = 4720
	return 0
}
func Fn241(m *base.Module, l0 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	m.Unkernel.Wasm_sync_end(m)
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn250(m *base.Module, l0 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn256(m)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn251(m *base.Module, l0 int64) int64 {
	return -38
}
func Fn258(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	m.Wasi_snapshot_preview1.Proc_exit(m, l0)
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn327(m *base.Module, l0 int64) int64 {
	return -22
}
func Fn332(m *base.Module, l0 int64) int64 {
	return -1
}
func Fn376(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn374(m, l0-1072)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn383(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn381(m, l0-1072)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn395(m *base.Module, l0 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, f, e, l, g, h, n, i, j, d, o, p, q int64
	var r, s, t, u, v, w, x int32
	c = l0 - 2184
	if guarded && uint64(c+1712) >= m.MaxMem || !guarded && uint64(c+1712)|(m.MemSize.Load()-uint64(c+1712+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, uint64(c+1712)))
	if k == 0 {
	} else {
		if !guarded && m.MemSize.Load() < uint64(_consts[24]) {
			panic(oob{})
		}
		r = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
		if r != 0 {
		} else {
			s = 1
			*(*uint8)(unsafe.Add(a, _consts[25])) = uint8(s)
			f = 0
			m.StepsLeft = b - 1
			Fn427(m, 149232, 536, f, f)
			a = m.M
			b = m.StepsLeft
		}
	}
	e = c + 864
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, uint64(e)))
	*(*int64)(unsafe.Add(a, uint64(e))) = 0
	m.StepsLeft = b - 1
	Fn3483(m, l)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(c+2256)|(m.MemSize.Load()-uint64(c+2256+4)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int32)(unsafe.Add(a, uint64(c+2256)))
	if t == 0 {
	} else {
		if !guarded && m.MemSize.Load() < uint64(_consts[26]) {
			panic(oob{})
		}
		u = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
		if u != 0 {
		} else {
			v = 1
			*(*uint8)(unsafe.Add(a, _consts[24])) = uint8(v)
			g = 0
			m.StepsLeft = b - 1
			Fn427(m, 149232, 553, g, g)
			a = m.M
			b = m.StepsLeft
		}
	}
	if !guarded && uint64(c+2296)|(m.MemSize.Load()-uint64(c+2296+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(c+2296)))
	if h != 0 {
		if !guarded && m.MemSize.Load() < uint64(_consts[27]) {
			panic(oob{})
		}
		n = *(*int64)(unsafe.Add(a, _consts[28]))
		m.StepsLeft = b - 1
		Fn3513(m, n, h)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	if guarded && uint64(c+46) >= m.MaxMem || !guarded && uint64(c+46)|(m.MemSize.Load()-uint64(c+46+1)) >= 1<<48 {
		panic(oob{})
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint64(c+46))))
	if w&32 != 0 {
		x = int32(*(*uint8)(unsafe.Add(a, uint64(c+46))))
		if x&32 == 0 {
			i = 0
			m.StepsLeft = b - 1
			Fn427(m, 162689, 85, i, i)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		j = c + 1312
		d = *(*int64)(unsafe.Add(a, uint64(j)))
		if d != 0 {
			*(*int64)(unsafe.Add(a, uint64(j))) = 0
			if guarded && uint64(d+104) >= m.MaxMem || !guarded && uint64(d+104)|(m.MemSize.Load()-uint64(d+104+8)) >= 1<<48 {
				panic(oob{})
			}
			o = *(*int64)(unsafe.Add(a, uint64(d+104)))
			m.StepsLeft = b - 1
			Fn3483(m, o)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn3483(m, d)
			a = m.M
			b = m.StepsLeft
		} else {
		}
	} else {
	}
	p = *(*int64)(unsafe.Add(a, uint64(c+992)))
	m.StepsLeft = b - 1
	Fn413(m, p)
	a = m.M
	b = m.StepsLeft
	if !guarded && m.MemSize.Load() < uint64(_consts[29]) {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	Fn3513(m, q, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn396(m *base.Module, l0 int64) int32 {
	return 0
}
func Fn404(m *base.Module, l0 int64) {
	b := m.M
	var c int32
	var a int64
	c = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(l0))) = c
	if !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(l0+8))) = c
	a = l0 + 16
	if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(a))) = a
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(l0+24))) = a
	return
}
func Fn406(m *base.Module, l0 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	var d int32
	if guarded && uint64(l0+800) >= m.MaxMem || !guarded && uint64(l0+800)|(m.MemSize.Load()-uint64(l0+800+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l0+800)))
	m.StepsLeft = a - 1
	d = Fn405(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return base.I64_extend_i32_s(d)
}
func Fn417(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int64
	var c int32
	if guarded && uint64(l0+992) >= m.MaxMem || !guarded && uint64(l0+992)|(m.MemSize.Load()-uint64(l0+992+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+992)))
	if guarded && uint64(a+4) >= m.MaxMem || !guarded && uint64(a+4)|(m.MemSize.Load()-uint64(a+4+4)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int32)(unsafe.Add(b, uint64(a+4)))
	return c
}
func Fn421(m *base.Module) int32 {
	b := m.M
	var a int32
	if !guarded && m.MemSize.Load() < uint64(_consts[31]) {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, _consts[32]))
	return base.B2i32(a != -1)
}
func Fn436(m *base.Module, l0 int64, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d := m.M
	var f, e, a, c, g int64
	var h int32
	f = m.G0
	e = 16
	a = f - e
	m.G0 = a
	if guarded && uint64(l1+32) >= m.MaxMem || !guarded && uint64(l1+32)|(m.MemSize.Load()-uint64(l1+32+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(d, uint64(l1+32)))
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(d, uint64(c)))
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(d, uint64(a))) = g
	m.StepsLeft = b - 1
	h = Fn16434(m, l0, 4096, 161800, a)
	d = m.M
	b = m.StepsLeft
	m.G0 = a + e
	m.StepsLeft = b
	return h
}
func Fn493(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	b := m.M
	var a int64
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l1)))
	return base.B2i32(a == l2)
}
func Fn501(m *base.Module, l0 int64, l1 int64) {
	var a int32
	_ = a
	if !guarded && m.MemSize.Load() < uint64(_consts[33]) {
		panic(oob{})
	}
	a = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(m.M, _consts[34])), base.Ui32(int32(512))))
	return
}
func Fn506(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.M
	var b int64
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+4)) >= 1<<48 {
		panic(oob{})
	}
	b = int64(*(*uint32)(unsafe.Add(a, uint64(l1))))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0))) = b
	return 0
}
func Fn527(m *base.Module, l0 int64) int32 {
	a := m.M
	if !guarded && m.MemSize.Load() < uint64(_consts[35]) {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = 0
	return 1
}
func Fn576(m *base.Module, l0 int64) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, e, p, q, r, g, d, s, h, i, t, u, j, v, f, w int64
	var x, y int64
	var k, l, n, o, z, A, B, C int32
	_, _ = x, B
	b = m.G1
	k = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int32)(unsafe.Add(a, uint64(l0)))
	e = b + 1616
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, uint64(e)))
	m.StepsLeft = c - 1
	q = Fn1533(m, p)
	a = m.M
	c = m.StepsLeft
	r = *(*int64)(unsafe.Add(a, uint64(e)))
	n = 1
	g = base.I64_extend_i32_s(l - n)
	d = r + g<<5 + 32
	if !guarded && uint64(b+1624)|(m.MemSize.Load()-uint64(b+1624+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(a, uint64(b+1624)))
	o = base.I32_wrap_i64(int64(uint64(s)>>(uint(g)%64))) & n
	if o|k == k {
		goto d
	}
a:
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d))) = 0
	if o == 0 {
		goto e
	}
	i = b + 1624
	t = *(*int64)(unsafe.Add(a, uint64(i)))
	*(*int64)(unsafe.Add(a, uint64(i))) = t & base.I64_rotl(int64(-2), g)
	u = *(*int64)(unsafe.Add(a, uint64(d)))
	j = u
f:
	if j != 0 {
		goto b
	}
e:
	if guarded && uint64(b+48) >= m.MaxMem || !guarded && uint64(b+48)|(m.MemSize.Load()-uint64(b+48+4)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int32)(unsafe.Add(a, uint64(b+48)))
	if z != 0 {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint64(b+1608)))
	f = v + 116
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+4)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int32)(unsafe.Add(a, uint64(f)))
	*(*int32)(unsafe.Add(a, uint64(f))) = A & -65
b:
	m.StepsLeft = c - 1
	B = Fn568(m, l, l0, b, 0)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, uint64(b)))
	if w&2 != 0 {
		goto c
	}
	x = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(b))), base.Ui64(int64(2))))
	m.StepsLeft = c - 1
	C = Fn1094(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if C != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn1087(m, b)
	a = m.M
	c = m.StepsLeft
c:
	y = *(*int64)(unsafe.Add(a, uint64(b+1616)))
	m.StepsLeft = c - 1
	Fn1536(m, y, q)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c
	return
d:
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(d)))
	if h != 1 {
		j = h
		goto f
	}
	goto a
	goto a
}
func Fn606(m *base.Module, l0 int64) int64 {
	return -4
}
func Fn653(m *base.Module, l0 int64) int64 {
	return 0
}
func Fn662(m *base.Module, l0 int64) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var k, e, l, n, o, i, p, j int32
	var f, g, q, a, d, r, h int64
	if guarded && uint64(l0+800) >= m.MaxMem || !guarded && uint64(l0+800)|(m.MemSize.Load()-uint64(l0+800+4)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int32)(unsafe.Add(b, uint64(l0+800)))
	f = m.G1
	if guarded && uint64(f+1512) >= m.MaxMem || !guarded && uint64(f+1512)|(m.MemSize.Load()-uint64(f+1512+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(b, uint64(f+1512)))
	if guarded && uint64(g+144) >= m.MaxMem || !guarded && uint64(g+144)|(m.MemSize.Load()-uint64(g+144+8)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(b, uint64(g+144)))
	m.StepsLeft = c - 1
	e = Fn2556(m, q, k)
	b = m.M
	c = m.StepsLeft
	if e == -1 {
		goto d
	}
	m.StepsLeft = c - 1
	a = Fn985(m)
	b = m.M
	c = m.StepsLeft
	if a == 0 {
		goto e
	}
	d = *(*int64)(unsafe.Add(b, uint64(f+1512)))
	if guarded && uint64(d+144) >= m.MaxMem || !guarded && uint64(d+144)|(m.MemSize.Load()-uint64(d+144+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(b, uint64(d+144)))
	m.StepsLeft = c - 1
	l = Fn534(m, r, 6)
	b = m.M
	c = m.StepsLeft
	if l != 0 {
		goto f
	}
	if guarded && uint64(d+12) >= m.MaxMem || !guarded && uint64(d+12)|(m.MemSize.Load()-uint64(d+12+4)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int32)(unsafe.Add(b, uint64(d+12)))
	if n != e {
		goto g
	}
b:
	if guarded && uint64(a+28) >= m.MaxMem || !guarded && uint64(a+28)|(m.MemSize.Load()-uint64(a+28+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(a+28))) = e
	if !guarded && uint64(a+36)|(m.MemSize.Load()-uint64(a+36+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(a+36))) = e
h:
	m.StepsLeft = c - 1
	i = Fn8004(m, a, d, 1)
	b = m.M
	c = m.StepsLeft
	if i < 0 {
		j = i
		goto c
	}
	m.StepsLeft = c - 1
	p = Fn987(m, a)
	b = m.M
	c = m.StepsLeft
	h = base.I64_extend_i32_s(p)
a:
	m.StepsLeft = c
	return h
d:
	h = -22
	goto a
e:
	h = -12
	goto a
c:
	m.StepsLeft = c - 1
	Fn984(m, a)
	b = m.M
	c = m.StepsLeft
	h = base.I64_extend_i32_s(j)
	goto a
f:
	if guarded && uint64(a+28) >= m.MaxMem || !guarded && uint64(a+28)|(m.MemSize.Load()-uint64(a+28+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(a+28))) = e
	if guarded && uint64(a+20) >= m.MaxMem || !guarded && uint64(a+20)|(m.MemSize.Load()-uint64(a+20+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(a+20))) = e
	if !guarded && uint64(a+36)|(m.MemSize.Load()-uint64(a+36+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(a+36))) = e
	if guarded && uint64(a+12) >= m.MaxMem || !guarded && uint64(a+12)|(m.MemSize.Load()-uint64(a+12+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(a+12))) = e
	goto h
g:
	o = *(*int32)(unsafe.Add(b, uint64(d+20)))
	if e != o {
		j = -1
		goto c
	}
	goto b
	goto b
}
func Fn666(m *base.Module, l0 int64) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, f, w, x, y, z, r, s, A, B, C, D, k int32
	var e, l, E, b, d, F, g, t, n, G, h, u, o, H, p, I int64
	var J, i, j, q int64
	if guarded && uint64(l0+800) >= m.MaxMem || !guarded && uint64(l0+800)|(m.MemSize.Load()-uint64(l0+800+4)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int32)(unsafe.Add(a, uint64(l0+800)))
	e = m.G1
	if guarded && uint64(e+1512) >= m.MaxMem || !guarded && uint64(e+1512)|(m.MemSize.Load()-uint64(e+1512+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, uint64(e+1512)))
	if guarded && uint64(l+144) >= m.MaxMem || !guarded && uint64(l+144)|(m.MemSize.Load()-uint64(l+144+8)) >= 1<<48 {
		panic(oob{})
	}
	E = *(*int64)(unsafe.Add(a, uint64(l+144)))
	m.StepsLeft = c - 1
	f = Fn2553(m, E, v)
	a = m.M
	c = m.StepsLeft
	if f == -1 {
		goto f
	}
	m.StepsLeft = c - 1
	b = Fn985(m)
	a = m.M
	c = m.StepsLeft
	if b == 0 {
		goto g
	}
	d = *(*int64)(unsafe.Add(a, uint64(e+1512)))
	if guarded && uint64(d+144) >= m.MaxMem || !guarded && uint64(d+144)|(m.MemSize.Load()-uint64(d+144+8)) >= 1<<48 {
		panic(oob{})
	}
	F = *(*int64)(unsafe.Add(a, uint64(d+144)))
	m.StepsLeft = c - 1
	w = Fn534(m, F, 7)
	a = m.M
	c = m.StepsLeft
	if w != 0 {
		goto h
	}
	if guarded && uint64(d+8) >= m.MaxMem || !guarded && uint64(d+8)|(m.MemSize.Load()-uint64(d+8+4)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int32)(unsafe.Add(a, uint64(d+8)))
	if f == y {
		goto a
	}
	if guarded && uint64(b+16) >= m.MaxMem || !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+4)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int32)(unsafe.Add(a, uint64(b+16)))
	if f == z {
		goto a
	}
	k = -1
b:
	m.StepsLeft = c - 1
	Fn984(m, b)
	a = m.M
	c = m.StepsLeft
	q = base.I64_extend_i32_s(k)
c:
	m.StepsLeft = c
	return q
f:
	q = -22
	goto c
g:
	q = -12
	goto c
a:
	if guarded && uint64(b+32) >= m.MaxMem || !guarded && uint64(b+32)|(m.MemSize.Load()-uint64(b+32+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+32))) = f
	if guarded && uint64(b+24) >= m.MaxMem || !guarded && uint64(b+24)|(m.MemSize.Load()-uint64(b+24+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+24))) = f
	m.StepsLeft = c - 1
	r = Fn8003(m, b, d, 1)
	a = m.M
	c = m.StepsLeft
	if r < 0 {
		k = r
		goto b
	}
	m.StepsLeft = c - 1
	s = Fn986(m, b)
	a = m.M
	c = m.StepsLeft
	if s < 0 {
		k = s
		goto b
	}
	h = 152
	if !guarded && uint64(b+h)|(m.MemSize.Load()-uint64(b+h+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(a, uint64(b+h)))
	o = *(*int64)(unsafe.Add(a, uint64(e+1512)))
	if guarded && uint64(o+h) >= m.MaxMem || !guarded && uint64(o+h)|(m.MemSize.Load()-uint64(o+h+8)) >= 1<<48 {
		panic(oob{})
	}
	H = *(*int64)(unsafe.Add(a, uint64(o+h)))
	if u == H {
		goto d
	}
	if !guarded && uint64(e+1608)|(m.MemSize.Load()-uint64(e+1608+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, uint64(e+1608)))
	if guarded && uint64(p+784) >= m.MaxMem || !guarded && uint64(p+784)|(m.MemSize.Load()-uint64(p+784+8)) >= 1<<48 {
		panic(oob{})
	}
	I = *(*int64)(unsafe.Add(a, uint64(p+784)))
	m.StepsLeft = c - 1
	A = Fn1035(m, u, I)
	a = m.M
	c = m.StepsLeft
	if A == 0 {
		goto e
	}
	J = *(*int64)(unsafe.Add(a, uint64(b+136)))
	if J == 1722560 {
		goto e
	}
	i = e + 44
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+4)) >= 1<<48 {
		panic(oob{})
	}
	B = *(*int32)(unsafe.Add(a, uint64(i)))
	*(*int32)(unsafe.Add(a, uint64(i))) = B | 4096
d:
	m.StepsLeft = c - 1
	D = Fn987(m, b)
	a = m.M
	c = m.StepsLeft
	q = base.I64_extend_i32_s(D)
	goto c
i:
	n = b + 136
	if !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+8)) >= 1<<48 {
		panic(oob{})
	}
	G = *(*int64)(unsafe.Add(a, uint64(n)))
	m.StepsLeft = c - 1
	Fn555(m, G)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(n))) = t
	goto a
h:
	if guarded && uint64(b+16) >= m.MaxMem || !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+16))) = f
	g = 8
	if guarded && uint64(b+g) >= m.MaxMem || !guarded && uint64(b+g)|(m.MemSize.Load()-uint64(b+g+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+g))) = f
	if guarded && uint64(d+g) >= m.MaxMem || !guarded && uint64(d+g)|(m.MemSize.Load()-uint64(d+g+4)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int32)(unsafe.Add(a, uint64(d+g)))
	if f == x {
		goto a
	}
	m.StepsLeft = c - 1
	t = Fn556(m, f)
	a = m.M
	c = m.StepsLeft
	if t != 0 {
		goto i
	}
	k = -11
	goto b
e:
	j = e + 44
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+4)) >= 1<<48 {
		panic(oob{})
	}
	C = *(*int32)(unsafe.Add(a, uint64(j)))
	*(*int32)(unsafe.Add(a, uint64(j))) = C & -4097
	goto d
}
func Fn674(m *base.Module, l0 int64) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, h, e, l, n, o, p, q, r, s, t int32
	var g, c, f, u, v, d, w, i int64
	_ = t
	if guarded && uint64(l0+800) >= m.MaxMem || !guarded && uint64(l0+800)|(m.MemSize.Load()-uint64(l0+800+4)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int32)(unsafe.Add(a, uint64(l0+800)))
	g = m.G1
	if guarded && uint64(g+1512) >= m.MaxMem || !guarded && uint64(g+1512)|(m.MemSize.Load()-uint64(g+1512+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, uint64(g+1512)))
	f = c + 144
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(a, uint64(f)))
	if guarded && uint64(c+32) >= m.MaxMem || !guarded && uint64(c+32)|(m.MemSize.Load()-uint64(c+32+4)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int32)(unsafe.Add(a, uint64(c+32)))
	m.StepsLeft = b - 1
	h = Fn2555(m, u, k)
	a = m.M
	b = m.StepsLeft
	v = *(*int64)(unsafe.Add(a, uint64(f)))
	m.StepsLeft = b - 1
	e = Fn2553(m, v, j)
	a = m.M
	b = m.StepsLeft
	if e == -1 {
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn985(m)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto b
	}
	if guarded && uint64(c+8) >= m.MaxMem || !guarded && uint64(c+8)|(m.MemSize.Load()-uint64(c+8+4)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int32)(unsafe.Add(a, uint64(c+8)))
	if e == l {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint64(c+24)))
	if e == n {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint64(c+16)))
	if e == o {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint64(c+32)))
	if e == p {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint64(c+144)))
	m.StepsLeft = b - 1
	q = Fn534(m, w, 7)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto c
	}
a:
	r = *(*int32)(unsafe.Add(a, uint64(c+32)))
	if e == r {
		goto c
	}
	if guarded && uint64(d+32) >= m.MaxMem || !guarded && uint64(d+32)|(m.MemSize.Load()-uint64(d+32+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+32))) = e
	m.StepsLeft = b - 1
	s = Fn8003(m, d, c, 8)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto d
	}
c:
	m.StepsLeft = b - 1
	Fn984(m, d)
	a = m.M
	b = m.StepsLeft
	i = base.I64_extend_i32_u(h)
e:
	m.StepsLeft = b
	return i
b:
	i = base.I64_extend_i32_u(h)
	goto e
d:
	m.StepsLeft = b - 1
	t = Fn987(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn676(m *base.Module, l0 int64) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, h, e, l, n, o, p, q, r, s, t int32
	var g, c, f, u, v, d, w, i int64
	_ = t
	if guarded && uint64(l0+800) >= m.MaxMem || !guarded && uint64(l0+800)|(m.MemSize.Load()-uint64(l0+800+4)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int32)(unsafe.Add(a, uint64(l0+800)))
	g = m.G1
	if guarded && uint64(g+1512) >= m.MaxMem || !guarded && uint64(g+1512)|(m.MemSize.Load()-uint64(g+1512+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, uint64(g+1512)))
	f = c + 144
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(a, uint64(f)))
	if guarded && uint64(c+36) >= m.MaxMem || !guarded && uint64(c+36)|(m.MemSize.Load()-uint64(c+36+4)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int32)(unsafe.Add(a, uint64(c+36)))
	m.StepsLeft = b - 1
	h = Fn2558(m, u, k)
	a = m.M
	b = m.StepsLeft
	v = *(*int64)(unsafe.Add(a, uint64(f)))
	m.StepsLeft = b - 1
	e = Fn2556(m, v, j)
	a = m.M
	b = m.StepsLeft
	if e == -1 {
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn985(m)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto b
	}
	if guarded && uint64(c+12) >= m.MaxMem || !guarded && uint64(c+12)|(m.MemSize.Load()-uint64(c+12+4)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int32)(unsafe.Add(a, uint64(c+12)))
	if e == l {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint64(c+28)))
	if e == n {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint64(c+20)))
	if e == o {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint64(c+36)))
	if e == p {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint64(c+144)))
	m.StepsLeft = b - 1
	q = Fn534(m, w, 6)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto c
	}
a:
	r = *(*int32)(unsafe.Add(a, uint64(c+36)))
	if e == r {
		goto c
	}
	if guarded && uint64(d+36) >= m.MaxMem || !guarded && uint64(d+36)|(m.MemSize.Load()-uint64(d+36+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+36))) = e
	m.StepsLeft = b - 1
	s = Fn8004(m, d, c, 8)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto d
	}
c:
	m.StepsLeft = b - 1
	Fn984(m, d)
	a = m.M
	b = m.StepsLeft
	i = base.I64_extend_i32_u(h)
e:
	m.StepsLeft = b
	return i
b:
	i = base.I64_extend_i32_u(h)
	goto e
d:
	m.StepsLeft = b - 1
	t = Fn987(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn677(m *base.Module, l0 int64) int64 {
	b := m.M
	var h, n, i, a, c, j, p, e, k, f, d, q int64
	var l, o, r, s, g int32
	h = m.G1
	n = 0
	i = m.G1
	if guarded && uint64(i+1200) >= m.MaxMem || !guarded && uint64(i+1200)|(m.MemSize.Load()-uint64(i+1200+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(i+1200)))
	if a == n {
		e = n
	} else {
		c = 4
		if guarded && uint64(a+c) >= m.MaxMem || !guarded && uint64(a+c)|(m.MemSize.Load()-uint64(a+c+4)) >= 1<<48 {
			panic(oob{})
		}
		j = int64(*(*uint32)(unsafe.Add(b, uint64(a+c))))
		if guarded && uint64(a+j<<(uint(c)%64)+136) >= m.MaxMem || !guarded && uint64(a+j<<(uint(c)%64)+136)|(m.MemSize.Load()-uint64(a+j<<(uint(c)%64)+136+8)) >= 1<<48 {
			panic(oob{})
		}
		p = *(*int64)(unsafe.Add(b, uint64(a+j<<(uint(c)%64)+136)))
		e = p
	}
	if guarded && uint64(h+1608) >= m.MaxMem || !guarded && uint64(h+1608)|(m.MemSize.Load()-uint64(h+1608+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(b, uint64(h+1608)))
	if guarded && uint64(k+base.I64_extend_i32_u(int32(1))<<3+376) >= m.MaxMem || !guarded && uint64(k+base.I64_extend_i32_u(int32(1))<<3+376)|(m.MemSize.Load()-uint64(k+base.I64_extend_i32_u(int32(1))<<3+376+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(b, uint64(k+base.I64_extend_i32_u(int32(1))<<3+376)))
	l = 0
	if e == 0 {
		g = l
	} else {
		if f == 0 {
			g = l
		} else {
			if guarded && uint64(e+176) >= m.MaxMem || !guarded && uint64(e+176)|(m.MemSize.Load()-uint64(e+176+4)) >= 1<<48 {
				panic(oob{})
			}
			o = *(*int32)(unsafe.Add(b, uint64(e+176)))
			if guarded && uint64(f+4) >= m.MaxMem || !guarded && uint64(f+4)|(m.MemSize.Load()-uint64(f+4+4)) >= 1<<48 {
				panic(oob{})
			}
			r = *(*int32)(unsafe.Add(b, uint64(f+4)))
			if uint32(r) < uint32(o) {
				g = l
			} else {
				d = f + base.I64_extend_i32_u(o)<<4
				if guarded && uint64(d+136) >= m.MaxMem || !guarded && uint64(d+136)|(m.MemSize.Load()-uint64(d+136+8)) >= 1<<48 {
					panic(oob{})
				}
				q = *(*int64)(unsafe.Add(b, uint64(d+136)))
				if q != e {
					g = l
				} else {
					if guarded && uint64(d+128) >= m.MaxMem || !guarded && uint64(d+128)|(m.MemSize.Load()-uint64(d+128+4)) >= 1<<48 {
						panic(oob{})
					}
					s = *(*int32)(unsafe.Add(b, uint64(d+128)))
					g = s
				}
			}
		}
	}
	return base.I64_extend_i32_s(g)
}
func Fn678(m *base.Module, l0 int64) int64 {
	d := m.M
	var h, l, i, a, b, j, o, e, f, c, p int64
	var k, n, q, r, g int32
	h = m.G1
	l = 0
	i = m.G1
	if guarded && uint64(i+1200) >= m.MaxMem || !guarded && uint64(i+1200)|(m.MemSize.Load()-uint64(i+1200+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(d, uint64(i+1200)))
	if a == l {
		e = l
	} else {
		b = 4
		if guarded && uint64(a+b) >= m.MaxMem || !guarded && uint64(a+b)|(m.MemSize.Load()-uint64(a+b+4)) >= 1<<48 {
			panic(oob{})
		}
		j = int64(*(*uint32)(unsafe.Add(d, uint64(a+b))))
		if guarded && uint64(a+j<<(uint(b)%64)+136) >= m.MaxMem || !guarded && uint64(a+j<<(uint(b)%64)+136)|(m.MemSize.Load()-uint64(a+j<<(uint(b)%64)+136+8)) >= 1<<48 {
			panic(oob{})
		}
		o = *(*int64)(unsafe.Add(d, uint64(a+j<<(uint(b)%64)+136)))
		e = o
	}
	if guarded && uint64(h+1200) >= m.MaxMem || !guarded && uint64(h+1200)|(m.MemSize.Load()-uint64(h+1200+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(d, uint64(h+1200)))
	k = 0
	if e == 0 {
		g = k
	} else {
		if f == 0 {
			g = k
		} else {
			if guarded && uint64(e+176) >= m.MaxMem || !guarded && uint64(e+176)|(m.MemSize.Load()-uint64(e+176+4)) >= 1<<48 {
				panic(oob{})
			}
			n = *(*int32)(unsafe.Add(d, uint64(e+176)))
			if guarded && uint64(f+4) >= m.MaxMem || !guarded && uint64(f+4)|(m.MemSize.Load()-uint64(f+4+4)) >= 1<<48 {
				panic(oob{})
			}
			q = *(*int32)(unsafe.Add(d, uint64(f+4)))
			if uint32(q) < uint32(n) {
				g = k
			} else {
				c = f + base.I64_extend_i32_u(n)<<4
				if guarded && uint64(c+136) >= m.MaxMem || !guarded && uint64(c+136)|(m.MemSize.Load()-uint64(c+136+8)) >= 1<<48 {
					panic(oob{})
				}
				p = *(*int64)(unsafe.Add(d, uint64(c+136)))
				if p != e {
					g = k
				} else {
					if guarded && uint64(c+128) >= m.MaxMem || !guarded && uint64(c+128)|(m.MemSize.Load()-uint64(c+128+4)) >= 1<<48 {
						panic(oob{})
					}
					r = *(*int32)(unsafe.Add(d, uint64(c+128)))
					g = r
				}
			}
		}
	}
	return base.I64_extend_i32_s(g)
}
func Fn705(m *base.Module, l0 int64, l1 int64) int32 {
	return -22
}
func Fn706(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	return -22
}
func Fn748(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn749(m, l0, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn750(m *base.Module, l0 int64) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var e, j, l, h, a, d, n, f, i, g int64
	var k, o int32
	_ = o
	e = l0 + 32
	j = l0 + 40
	m.StepsLeft = c - 1
	l = Fn1533(m, j)
	b = m.M
	c = m.StepsLeft
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+4)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int32)(unsafe.Add(b, uint64(e)))
	if k != -1 {
		*(*int32)(unsafe.Add(b, uint64(e))) = k + 1
	} else {
	}
	h = l0 + 48
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(h)))
	if a != h {
		d = 8
		if guarded && uint64(a-d) >= m.MaxMem || !guarded && uint64(a-d)|(m.MemSize.Load()-uint64(a-d+8)) >= 1<<48 {
			panic(oob{})
		}
		n = *(*int64)(unsafe.Add(b, uint64(a-d)))
		m.StepsLeft = c - 1
		o = Fn1058(m, n, 3, 0)
		b = m.M
		c = m.StepsLeft
		if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
			panic(oob{})
		}
		f = *(*int64)(unsafe.Add(b, uint64(a)))
		i = a + d
		if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
			panic(oob{})
		}
		g = *(*int64)(unsafe.Add(b, uint64(i)))
		if guarded && uint64(f+d) >= m.MaxMem || !guarded && uint64(f+d)|(m.MemSize.Load()-uint64(f+d+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(b, uint64(f+d))) = g
		if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(b, uint64(g))) = f
		*(*int64)(unsafe.Add(b, uint64(a))) = a
		*(*int64)(unsafe.Add(b, uint64(i))) = a
	} else {
	}
	m.StepsLeft = c - 1
	Fn1536(m, j, l)
	b = m.M
	c = m.StepsLeft
	m.StepsLeft = c
	return
}
func Fn756(m *base.Module, l0 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, e, f, j, g, h, d int64
	var k, l, n, o, p, q int32
	i = m.G0
	c = i - 16
	m.G0 = c
	m.StepsLeft = b - 1
	k = Fn734(m, l0, 1, c+8)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, uint64(l0)))
	if e&4 == 0 {
		goto a
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[37]) {
		panic(oob{})
	}
	l = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if l != 0 {
		goto a
	}
	n = 1
	*(*uint8)(unsafe.Add(a, _consts[38])) = uint8(n)
	f = 0
	m.StepsLeft = b - 1
	Fn427(m, 157709, 924, f, f)
	a = m.M
	b = m.StepsLeft
a:
	j = *(*int64)(unsafe.Add(a, uint64(l0)))
	if base.I32_wrap_i64(j)&1 != 0 {
		goto b
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[39]) {
		panic(oob{})
	}
	o = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if o != 0 {
		goto b
	}
	p = 1
	*(*uint8)(unsafe.Add(a, _consts[40])) = uint8(p)
	g = 0
	m.StepsLeft = b - 1
	Fn427(m, 157709, 809, g, g)
	a = m.M
	b = m.StepsLeft
b:
	*(*int64)(unsafe.Add(a, uint64(l0))) = base.I64_extend_i32_u(int32(uint32(base.I32_wrap_i64(e))>>5)&65535)<<5 | e&4503599625273360
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+16)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(c)+8))
	if h != 1 {
		goto c
	}
	d = m.G3
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+4)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int32)(unsafe.Add(a, uint64(d)))
	if q == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return k
c:
	m.G2 = base.I32_wrap_i64(h)
	goto d
}
func Fn759(m *base.Module, l0 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, e, g, n, h, i, d int64
	var o, p, q, j, k, r, s, f, t, u, v int32
	_ = o
	l = m.G0
	c = l - 16
	m.G0 = c
	m.StepsLeft = b - 1
	o = Fn734(m, l0, 3, c+8)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, uint64(l0)))
	if e&4 == 0 {
		goto a
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[37]) {
		panic(oob{})
	}
	p = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if p != 0 {
		goto a
	}
	q = 1
	*(*uint8)(unsafe.Add(a, _consts[38])) = uint8(q)
	g = 0
	m.StepsLeft = b - 1
	Fn427(m, 157709, 924, g, g)
	a = m.M
	b = m.StepsLeft
a:
	j = int32(uint32(base.I32_wrap_i64(e))>>5) & 65535
	if j != 65535 {
		goto e
	}
	k = 65535
	if !guarded && m.MemSize.Load() < uint64(_consts[41]) {
		panic(oob{})
	}
	r = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if r != 0 {
		f = k
		goto b
	}
	s = 1
	*(*uint8)(unsafe.Add(a, _consts[42])) = uint8(s)
	m.StepsLeft = b - 1
	Fn427(m, 157709, 4550, 159080, 0)
	a = m.M
	b = m.StepsLeft
	f = k
b:
	n = *(*int64)(unsafe.Add(a, uint64(l0)))
	if base.I32_wrap_i64(n)&1 != 0 {
		goto c
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[39]) {
		panic(oob{})
	}
	t = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if t != 0 {
		goto c
	}
	u = 1
	*(*uint8)(unsafe.Add(a, _consts[40])) = uint8(u)
	h = 0
	m.StepsLeft = b - 1
	Fn427(m, 157709, 809, h, h)
	a = m.M
	b = m.StepsLeft
c:
	*(*int64)(unsafe.Add(a, uint64(l0))) = base.I64_extend_i32_u(f)<<5 | e&4503599625273360
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+16)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(a, uint64(c)+8))
	if i != 1 {
		goto d
	}
	d = m.G3
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+4)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int32)(unsafe.Add(a, uint64(d)))
	if v == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	f = j + 1
	goto b
d:
	m.G2 = base.I32_wrap_i64(i)
	goto f
}
func Fn771(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn770(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn797(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn3483(m, l0-8)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn800(m *base.Module, l0 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, l, n, o int32
	var c, d, f, p, e, g, h, k, i int64
	j = m.G2
	m.G2 = 0
	c = m.G1
	d = c + 12
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+4)) >= 1<<48 {
		panic(oob{})
	}
	f = int64(*(*uint32)(unsafe.Add(a, uint64(d))))
	if guarded && uint64(f<<3+12018992) >= m.MaxMem || !guarded && uint64(f<<3+12018992)|(m.MemSize.Load()-uint64(f<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, uint64(f<<3+12018992)))
	e = p + 115648
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+4)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int32)(unsafe.Add(a, uint64(e)))
	*(*int32)(unsafe.Add(a, uint64(e))) = l | base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(int32(6)))%64))
	if guarded && uint64(c+8) >= m.MaxMem || !guarded && uint64(c+8)|(m.MemSize.Load()-uint64(c+8+4)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int32)(unsafe.Add(a, uint64(c+8)))
	if n&520158976 != 0 {
		goto a
	}
	g = int64(*(*uint32)(unsafe.Add(a, uint64(d))))
	if guarded && uint64(g<<3+12018992) >= m.MaxMem || !guarded && uint64(g<<3+12018992)|(m.MemSize.Load()-uint64(g<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(g<<3+12018992)))
	if guarded && uint64(h+91136) >= m.MaxMem || !guarded && uint64(h+91136)|(m.MemSize.Load()-uint64(h+91136+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, uint64(h+91136)))
	if k == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1059(m, k)
	a = m.M
	b = m.StepsLeft
a:
	if j != 1 {
		goto b
	}
	i = m.G3
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+4)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int32)(unsafe.Add(a, uint64(i)))
	if o == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b
	return
b:
	m.G2 = j
	goto c
}
func Fn801(m *base.Module, l0 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, n, o, p int32
	var c, d, f, q, e, g, h, l, i int64
	j = 0
	k = m.G2
	m.G2 = j
	c = m.G1
	d = c + 12
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+4)) >= 1<<48 {
		panic(oob{})
	}
	f = int64(*(*uint32)(unsafe.Add(a, uint64(d))))
	if guarded && uint64(f<<3+12018992) >= m.MaxMem || !guarded && uint64(f<<3+12018992)|(m.MemSize.Load()-uint64(f<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(a, uint64(f<<3+12018992)))
	e = q + 115648
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+4)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int32)(unsafe.Add(a, uint64(e)))
	*(*int32)(unsafe.Add(a, uint64(e))) = n | base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(j))%64))
	if guarded && uint64(c+8) >= m.MaxMem || !guarded && uint64(c+8)|(m.MemSize.Load()-uint64(c+8+4)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int32)(unsafe.Add(a, uint64(c+8)))
	if o&520158976 != 0 {
		goto a
	}
	g = int64(*(*uint32)(unsafe.Add(a, uint64(d))))
	if guarded && uint64(g<<3+12018992) >= m.MaxMem || !guarded && uint64(g<<3+12018992)|(m.MemSize.Load()-uint64(g<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(g<<3+12018992)))
	if guarded && uint64(h+91136) >= m.MaxMem || !guarded && uint64(h+91136)|(m.MemSize.Load()-uint64(h+91136+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, uint64(h+91136)))
	if l == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1059(m, l)
	a = m.M
	b = m.StepsLeft
a:
	if k != 1 {
		goto b
	}
	i = m.G3
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+4)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int32)(unsafe.Add(a, uint64(i)))
	if p == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b
	return
b:
	m.G2 = k
	goto c
}
func Fn804(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn808(m *base.Module, l0 int32, l1 int32) int32 {
	return 1
}
func Fn841(m *base.Module, l0 int32, l1 int64) int64 {
	a := m.StepsLeft
	f := m.M
	var r, c, g, i, d, s, l, b, h, e, j, n, o, p, k, q int64
	if guarded && uint64(l1+16) >= m.MaxMem || !guarded && uint64(l1+16)|(m.MemSize.Load()-uint64(l1+16+4)) >= 1<<48 {
		panic(oob{})
	}
	r = int64(*(*uint32)(unsafe.Add(f, uint64(l1+16))))
	c = base.I64_extend_i32_s(l0) - r
	g = l1 + 8
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(f, uint64(g)))
	if i&3 == 2 {
		goto b
	}
	n = i
c:
	o = 0
	if c == o {
		goto d
	}
	p = o
e:
	k = p
a:
	q = k
f:
	m.StepsLeft = a
	return q
b:
	d = i
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if guarded && uint64(d&-4) >= m.MaxMem || !guarded && uint64(d&-4)|(m.MemSize.Load()-uint64(d&-4+1)) >= 1<<48 {
		panic(oob{})
	}
	s = int64(*(*uint8)(unsafe.Add(f, uint64(d&-4))))
	if uint64(int64(64)<<(uint(s)%64)-1) < uint64(c) {
		q = 0
		goto f
	}
	l = d
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b = l & -4
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	h = int64(*(*uint8)(unsafe.Add(f, uint64(b))))
	if guarded && uint64(b+int64(uint64(c)>>(uint(h)%64))&63<<3+40) >= m.MaxMem || !guarded && uint64(b+int64(uint64(c)>>(uint(h)%64))&63<<3+40)|(m.MemSize.Load()-uint64(b+int64(uint64(c)>>(uint(h)%64))&63<<3+40+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(f, uint64(b+int64(uint64(c)>>(uint(h)%64))&63<<3+40)))
	if base.B2i32(h == 0)&base.B2i32(e != 1026) != 0 {
		k = e
		goto a
	}
	if e != 1026 {
		goto i
	}
	j = *(*int64)(unsafe.Add(f, uint64(g)))
	if j&3 == 2 {
		d = j
		goto g
	}
	n = j
	goto c
i:
	if e&3 != 2 {
		k = e
		goto a
	}
	l = e
	goto h
d:
	p = n
	goto e
}
func Fn872(m *base.Module, l0 int64, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var f, g, e int32
	var d, i, a, h int64
	f = 0
	if guarded && uint64(l1+32) >= m.MaxMem || !guarded && uint64(l1+32)|(m.MemSize.Load()-uint64(l1+32+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(l1+32)))
	i = m.G0
	a = i - 16
	m.G0 = a
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(c, uint64(a)+8)) = 0
	m.StepsLeft = b - 1
	g = Fn8793(m, l0, f, a+8)
	c = m.M
	b = m.StepsLeft
	if g < f {
		e = g
	} else {
		h = *(*int64)(unsafe.Add(c, uint64(a)+8))
		if 255 < uint64(h) {
			e = -34
		} else {
			if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+1)) >= 1<<48 {
				panic(oob{})
			}
			*(*uint8)(unsafe.Add(c, uint64(d))) = uint8(h)
			e = 0
		}
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return e
}
func Fn876(m *base.Module, l0 int64, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var f, g, e int32
	var d, i, a, h int64
	f = 0
	if guarded && uint64(l1+32) >= m.MaxMem || !guarded && uint64(l1+32)|(m.MemSize.Load()-uint64(l1+32+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(l1+32)))
	i = m.G0
	a = i - 16
	m.G0 = a
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(c, uint64(a)+8)) = 0
	m.StepsLeft = b - 1
	g = Fn8793(m, l0, f, a+8)
	c = m.M
	b = m.StepsLeft
	if g < f {
		e = g
	} else {
		h = *(*int64)(unsafe.Add(c, uint64(a)+8))
		if 65535 < uint64(h) {
			e = -34
		} else {
			if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+2)) >= 1<<48 {
				panic(oob{})
			}
			*(*uint16)(unsafe.Add(c, uint64(d))) = uint16(h)
			e = 0
		}
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return e
}
func Fn878(m *base.Module, l0 int64, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var f, g, e int32
	var d, i, a, h int64
	f = 0
	if guarded && uint64(l1+32) >= m.MaxMem || !guarded && uint64(l1+32)|(m.MemSize.Load()-uint64(l1+32+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(l1+32)))
	i = m.G0
	a = i - 16
	m.G0 = a
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(c, uint64(a)+8)) = 0
	m.StepsLeft = b - 1
	g = Fn8794(m, l0, f, a+8)
	c = m.M
	b = m.StepsLeft
	if g < f {
		e = g
	} else {
		h = *(*int64)(unsafe.Add(c, uint64(a)+8))
		if 4294967295 < uint64(h+2147483648) {
			e = -34
		} else {
			if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+4)) >= 1<<48 {
				panic(oob{})
			}
			*(*uint32)(unsafe.Add(c, uint64(d))) = uint32(h)
			e = 0
		}
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return e
}
func Fn880(m *base.Module, l0 int64, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var f, g, e int32
	var d, i, a, h int64
	f = 0
	if guarded && uint64(l1+32) >= m.MaxMem || !guarded && uint64(l1+32)|(m.MemSize.Load()-uint64(l1+32+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(l1+32)))
	i = m.G0
	a = i - 16
	m.G0 = a
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(c, uint64(a)+8)) = 0
	m.StepsLeft = b - 1
	g = Fn8793(m, l0, f, a+8)
	c = m.M
	b = m.StepsLeft
	if g < f {
		e = g
	} else {
		h = *(*int64)(unsafe.Add(c, uint64(a)+8))
		if 4294967295 < uint64(h) {
			e = -34
		} else {
			if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+4)) >= 1<<48 {
				panic(oob{})
			}
			*(*uint32)(unsafe.Add(c, uint64(d))) = uint32(h)
			e = 0
		}
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return e
}
func Fn882(m *base.Module, l0 int64, l1 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var j, s, t, i, k, g, u, l, e int32
	var f, h, v, a, n, d, o, w, p, q, r int64
	j = 0
	f = 32
	if guarded && uint64(l1+f) >= m.MaxMem || !guarded && uint64(l1+f)|(m.MemSize.Load()-uint64(l1+f+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(b, uint64(l1+f)))
	v = m.G0
	a = v - f
	m.G0 = a
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(a)+8)) = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint64(l0))))
	if s == 45 {
		goto c
	}
	m.StepsLeft = c - 1
	l = Fn8793(m, l0, j, a+8)
	b = m.M
	c = m.StepsLeft
	if l < 0 {
		e = l
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint64(a)+8))
	if 0 <= q {
		r = q
		goto b
	}
	e = -34
a:
	m.G0 = a + 32
	m.StepsLeft = c
	return e
b:
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(h))) = r
	e = 0
	goto a
c:
	if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(a)+28)) = j
	*(*int64)(unsafe.Add(b, uint64(a)+16)) = 0
	m.StepsLeft = c - 1
	n = Fn8791(m, l0+1, a+28)
	b = m.M
	c = m.StepsLeft
	t = *(*int32)(unsafe.Add(b, uint64(a)+28))
	m.StepsLeft = c - 1
	i = Fn8792(m, n, t, a+16, 2147483647)
	b = m.M
	c = m.StepsLeft
	if i < 0 {
		goto d
	}
	k = -22
	if i == 0 {
		e = k
		goto a
	}
	d = n + base.I64_extend_i32_u(i)
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+1)) >= 1<<48 {
		panic(oob{})
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint64(d))))
	if guarded && uint64(d+base.I64_extend_i32_u(base.B2i32(g == 10))) >= m.MaxMem || !guarded && uint64(d+base.I64_extend_i32_u(base.B2i32(g == 10)))|(m.MemSize.Load()-uint64(d+base.I64_extend_i32_u(base.B2i32(g == 10))+1)) >= 1<<48 {
		panic(oob{})
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint64(d+base.I64_extend_i32_u(base.B2i32(g == 10))))))
	if u != 0 {
		e = k
		goto a
	}
	o = 0
	w = *(*int64)(unsafe.Add(b, uint64(a)+16))
	p = o - w
	if p <= o {
		r = p
		goto b
	}
	e = -34
	goto a
d:
	e = -34
	goto a
}
func Fn884(m *base.Module, l0 int64, l1 int64) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	b := m.M
	var i, l, n, h, j, e, o, f int32
	var g, p, a, k, c, q int64
	i = 0
	if guarded && uint64(l1+32) >= m.MaxMem || !guarded && uint64(l1+32)|(m.MemSize.Load()-uint64(l1+32+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(b, uint64(l1+32)))
	p = m.G0
	a = p - 16
	m.G0 = a
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint64(l0))))
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(a)+12)) = i
	*(*int64)(unsafe.Add(b, uint64(a))) = 0
	m.StepsLeft = d - 1
	k = Fn8791(m, l0+base.I64_extend_i32_u(base.B2i32(l == 43)), a+12)
	b = m.M
	d = m.StepsLeft
	n = *(*int32)(unsafe.Add(b, uint64(a)+12))
	m.StepsLeft = d - 1
	h = Fn8792(m, k, n, a, 2147483647)
	b = m.M
	d = m.StepsLeft
	if h < i {
		f = -34
	} else {
		j = -22
		if h == 0 {
			f = j
		} else {
			c = k + base.I64_extend_i32_u(h)
			if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+1)) >= 1<<48 {
				panic(oob{})
			}
			e = int32(*(*uint8)(unsafe.Add(b, uint64(c))))
			if guarded && uint64(c+base.I64_extend_i32_u(base.B2i32(e == 10))) >= m.MaxMem || !guarded && uint64(c+base.I64_extend_i32_u(base.B2i32(e == 10)))|(m.MemSize.Load()-uint64(c+base.I64_extend_i32_u(base.B2i32(e == 10))+1)) >= 1<<48 {
				panic(oob{})
			}
			o = int32(*(*uint8)(unsafe.Add(b, uint64(c+base.I64_extend_i32_u(base.B2i32(e == 10))))))
			if o != 0 {
				f = j
			} else {
				q = *(*int64)(unsafe.Add(b, uint64(a)))
				if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
					panic(oob{})
				}
				*(*int64)(unsafe.Add(b, uint64(g))) = q
				f = 0
			}
		}
	}
	m.G0 = a + 16
	m.StepsLeft = d
	return f
}
func Fn909(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int64
	if guarded && uint64(l0+40) >= m.MaxMem || !guarded && uint64(l0+40)|(m.MemSize.Load()-uint64(l0+40+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+40)))
	return base.B2i32(a == 162232)
}
func Fn933(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, l, o, p, w, x, y, z, A, g, q int32
	var B, d, C, r, c, h, e, i, D, s, E, t, F, f, j, G int64
	var H, u, I, k, J, K, v int64
	_ = A
	n = 0
	B = m.G0
	d = B - 16
	m.G0 = d
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = 0
	m.StepsLeft = b - 1
	Fn1488(m, 11866864)
	a = m.M
	b = m.StepsLeft
	C = 1724248
	if !guarded && m.MemSize.Load() < uint64(_consts[43]) {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(a, _consts[44]))
	if r == C {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = 0
	c = r
	l = n
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = c - 8
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, uint64(h)))
	if guarded && uint64(e+44) >= m.MaxMem || !guarded && uint64(e+44)|(m.MemSize.Load()-uint64(e+44+4)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int32)(unsafe.Add(a, uint64(e+44)))
	if o&67108864 == 0 {
		goto f
	}
g:
	p = -22
	if !guarded && m.MemSize.Load() < uint64(_consts[47]) {
		panic(oob{})
	}
	w = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if w != 0 {
		g = p
		goto a
	}
	x = 1
	*(*uint8)(unsafe.Add(a, _consts[48])) = uint8(x)
	s = 0
	m.StepsLeft = b - 1
	Fn427(m, 162689, 946, s, s)
	a = m.M
	b = m.StepsLeft
	g = p
a:
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, uint64(c)))
	if v != 1724248 {
		c = v
		l = g
		goto e
	}
	q = g
h:
	m.StepsLeft = b - 1
	Fn1491(m, 11866864)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + 16
	m.StepsLeft = b
	return q
d:
	q = n
	goto h
b:
	if guarded && uint64(c+16) >= m.MaxMem || !guarded && uint64(c+16)|(m.MemSize.Load()-uint64(c+16+8)) >= 1<<48 {
		panic(oob{})
	}
	E = *(*int64)(unsafe.Add(a, uint64(c+16)))
	if E != 0 {
		goto i
	}
	if guarded && uint64(c-108) >= m.MaxMem || !guarded && uint64(c-108)|(m.MemSize.Load()-uint64(c-108+4)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int32)(unsafe.Add(a, uint64(c-108)))
	if y == -1 {
		g = l
		goto a
	}
i:
	t = *(*int64)(unsafe.Add(a, uint64(c+16)))
	if t != 0 {
		f = t
		goto c
	}
	if guarded && uint64(c-108) >= m.MaxMem || !guarded && uint64(c-108)|(m.MemSize.Load()-uint64(c-108+4)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int32)(unsafe.Add(a, uint64(c-108)))
	if z != -1 {
		f = 11864280
		goto c
	}
	m.StepsLeft = b - 1
	F = Fn1437(m, 1)
	a = m.M
	b = m.StepsLeft
	f = F
c:
	m.StepsLeft = b - 1
	j = Fn1437(m, 1)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+2)) >= 1<<48 {
		panic(oob{})
	}
	G = int64(*(*uint16)(unsafe.Add(a, uint64(f))))
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+2)) >= 1<<48 {
		panic(oob{})
	}
	H = int64(*(*uint16)(unsafe.Add(a, uint64(j))))
	u = G & H
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = u
	if !guarded && m.MemSize.Load() < uint64(_consts[45]) {
		panic(oob{})
	}
	I = *(*int64)(unsafe.Add(a, _consts[46]))
	if I&u == 0 {
		goto j
	}
k:
	K = *(*int64)(unsafe.Add(a, uint64(h)))
	m.StepsLeft = b - 1
	A = Fn1086(m, K, d+8)
	a = m.M
	b = m.StepsLeft
	g = l
	goto a
f:
	if o&2097152 == 0 {
		goto b
	}
	if !guarded && uint64(e+1312)|(m.MemSize.Load()-uint64(e+1312+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(a, uint64(e+1312)))
	if i == 0 {
		goto b
	}
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
		panic(oob{})
	}
	D = *(*int64)(unsafe.Add(a, uint64(i)))
	if D&1 == 0 {
		goto b
	}
	goto g
j:
	m.StepsLeft = b - 1
	k = Fn1437(m, 1)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+8)) >= 1<<48 {
		panic(oob{})
	}
	J = *(*int64)(unsafe.Add(a, uint64(k)))
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = J
	goto k
}
func Fn938(m *base.Module, l0 int64) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var e, j, l, h, a, d, n, f, i, g int64
	var k, o int32
	_ = o
	e = l0 + 40
	j = l0 + 48
	m.StepsLeft = c - 1
	l = Fn1533(m, j)
	b = m.M
	c = m.StepsLeft
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+4)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int32)(unsafe.Add(b, uint64(e)))
	if k != -1 {
		*(*int32)(unsafe.Add(b, uint64(e))) = k + 1
	} else {
	}
	h = l0 + 56
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(h)))
	if a != h {
		d = 8
		if guarded && uint64(a-d) >= m.MaxMem || !guarded && uint64(a-d)|(m.MemSize.Load()-uint64(a-d+8)) >= 1<<48 {
			panic(oob{})
		}
		n = *(*int64)(unsafe.Add(b, uint64(a-d)))
		m.StepsLeft = c - 1
		o = Fn1058(m, n, 3, 0)
		b = m.M
		c = m.StepsLeft
		if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
			panic(oob{})
		}
		f = *(*int64)(unsafe.Add(b, uint64(a)))
		i = a + d
		if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
			panic(oob{})
		}
		g = *(*int64)(unsafe.Add(b, uint64(i)))
		if guarded && uint64(f+d) >= m.MaxMem || !guarded && uint64(f+d)|(m.MemSize.Load()-uint64(f+d+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(b, uint64(f+d))) = g
		if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(b, uint64(g))) = f
		*(*int64)(unsafe.Add(b, uint64(a))) = a
		*(*int64)(unsafe.Add(b, uint64(i))) = a
	} else {
	}
	m.StepsLeft = c - 1
	Fn1536(m, j, l)
	b = m.M
	c = m.StepsLeft
	m.StepsLeft = c
	return
}
func Fn964(m *base.Module, l0 int64, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, B, g, C, h, i, s, c, t, D, d, j, u, q, k, l int64
	var v, e, w, E, f, n, x, r, o int64
	var F, G, H, y, I, J, z, A int32
	p = 0
	B = m.G0
	g = B - 16
	m.G0 = g
	if !guarded && m.MemSize.Load() < uint64(_consts[49]) {
		panic(oob{})
	}
	F = *(*int32)(unsafe.Add(a, _consts[50]))
	if F == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1513(m, l0)
	a = m.M
	b = m.StepsLeft
	l = l0 + 32
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, uint64(l)))
	if v == 0 {
		r = p
		o = l
		goto a
	}
	e = v
	w = l
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l1 == e {
		goto e
	}
	f = 16
	if guarded && uint64(l1+f) >= m.MaxMem || !guarded && uint64(l1+f)|(m.MemSize.Load()-uint64(l1+f+4)) >= 1<<48 {
		panic(oob{})
	}
	I = *(*int32)(unsafe.Add(a, uint64(l1+f)))
	if guarded && uint64(e+f) >= m.MaxMem || !guarded && uint64(e+f)|(m.MemSize.Load()-uint64(e+f+4)) >= 1<<48 {
		panic(oob{})
	}
	J = *(*int32)(unsafe.Add(a, uint64(e+f)))
	if J < I {
		goto f
	}
	n = e + 8
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, uint64(n)))
	if x != 0 {
		e = x
		w = n
		goto d
	}
	r = p
	o = n
a:
	if guarded && uint64(l1+8) >= m.MaxMem || !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l1+8))) = r
	if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(o))) = l1
	z = 0
g:
	m.StepsLeft = b - 1
	Fn1519(m, l0)
	a = m.M
	b = m.StepsLeft
	A = z
h:
	m.G0 = g + 16
	m.StepsLeft = b
	return A
c:
	C = m.G0
	h = C - 16
	m.G0 = h
	i = l0 + 32
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(a, uint64(i)))
	if s == 0 {
		q = p
		k = i
		goto b
	}
	c = s
	t = i
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == l1 {
		goto j
	}
	d = 16
	if guarded && uint64(l1+d) >= m.MaxMem || !guarded && uint64(l1+d)|(m.MemSize.Load()-uint64(l1+d+4)) >= 1<<48 {
		panic(oob{})
	}
	G = *(*int32)(unsafe.Add(a, uint64(l1+d)))
	if guarded && uint64(c+d) >= m.MaxMem || !guarded && uint64(c+d)|(m.MemSize.Load()-uint64(c+d+4)) >= 1<<48 {
		panic(oob{})
	}
	H = *(*int32)(unsafe.Add(a, uint64(c+d)))
	if H < G {
		goto k
	}
	j = c + 8
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(a, uint64(j)))
	if u != 0 {
		c = u
		t = j
		goto i
	}
	q = p
	k = j
b:
	if guarded && uint64(l1+8) >= m.MaxMem || !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l1+8))) = q
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(k))) = l1
	y = 0
l:
	m.G0 = h + 16
	A = y
	goto h
j:
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	D = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h))) = D
	m.StepsLeft = b - 1
	Fn427(m, 162805, 24, 162852, h)
	a = m.M
	b = m.StepsLeft
	y = -17
	goto l
k:
	q = c
	k = t
	goto b
e:
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	E = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g))) = E
	m.StepsLeft = b - 1
	Fn427(m, 162805, 24, 162852, g)
	a = m.M
	b = m.StepsLeft
	z = -17
	goto g
f:
	r = e
	o = w
	goto a
}
func Fn994(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	if guarded && uint64(l0+8) >= m.MaxMem || !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l0+8)))
	m.StepsLeft = a - 1
	m.T0[c].(func(*base.Module))(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn998(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, d int64
	var f, g int32
	_, _ = f, g
	c = 0
	e = m.G0
	d = e - 16
	m.G0 = d
	m.StepsLeft = a - 1
	f = Fn968(m, 11867024, 1, c)
	b = m.M
	a = m.StepsLeft
	if !guarded && m.MemSize.Load() < uint64(_consts[49]) {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, _consts[50])) = 6
	m.StepsLeft = a - 1
	Fn715(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn10073(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	g = Fn968(m, 11867200, c, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn990(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn10164(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1568(m, 163308, 0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1615(m, 4, 0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn216(m, c)
	b = m.M
	a = m.StepsLeft
	m.G0 = d + 16
	m.StepsLeft = a
	return
}
func Fn1015(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, q, c, r, l, s, n, d, t, e, u, j, v, o, f, w int64
	var k, x, p, g, y, h int64
	_, _ = r, u
	i = -1
	q = m.G0
	c = q - 48
	m.G0 = c
	m.StepsLeft = a - 1
	r = Fn1964(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	l = Fn1533(m, 11867248)
	b = m.M
	a = m.StepsLeft
	s = 1725464
	if !guarded && m.MemSize.Load() < uint64(_consts[51]) {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(b, _consts[52]))
	if n == s {
		goto d
	}
	d = n - 16
	if d != 0 {
		goto e
	}
d:
	m.StepsLeft = a - 1
	Fn1536(m, 11867248, l)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = c + 48
	m.StepsLeft = a
	return
e:
	if guarded && uint64(d - -64) >= m.MaxMem || !guarded && uint64(d - -64)|(m.MemSize.Load()-uint64(d - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(b, uint64(d - -64)))
	m.StepsLeft = a - 1
	Fn1536(m, 11867248, l)
	b = m.M
	a = m.StepsLeft
	if uint64(i) <= uint64(t) {
		goto b
	}
	e = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(c)+40)) = e
	*(*int64)(unsafe.Add(b, uint64(c)+32)) = e
	*(*int64)(unsafe.Add(b, uint64(c)+24)) = e
	*(*int64)(unsafe.Add(b, uint64(c)+16)) = e
	*(*int64)(unsafe.Add(b, uint64(c)+8)) = e
	m.StepsLeft = a - 1
	Fn1409(m, c+8, 0)
	b = m.M
	a = m.StepsLeft
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	u = Fn1410(m, 1725504, c+8, 2)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	j = Fn1533(m, 11867248)
	b = m.M
	a = m.StepsLeft
	v = 1725464
	o = *(*int64)(unsafe.Add(b, _consts[52]))
	if o == v {
		h = j
		goto a
	}
	f = o - 16
	if f == 0 {
		h = j
		goto a
	}
	if guarded && uint64(f - -64) >= m.MaxMem || !guarded && uint64(f - -64)|(m.MemSize.Load()-uint64(f - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(b, uint64(f - -64)))
	m.StepsLeft = a - 1
	Fn1536(m, 11867248, j)
	b = m.M
	a = m.StepsLeft
	if uint64(i) <= uint64(w) {
		goto c
	}
	m.StepsLeft = a - 1
	Fn1085(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	k = Fn1533(m, 11867248)
	b = m.M
	a = m.StepsLeft
	x = 1725464
	p = *(*int64)(unsafe.Add(b, _consts[52]))
	if p == x {
		h = k
		goto a
	}
	g = p - 16
	if g == 0 {
		h = k
		goto a
	}
	if guarded && uint64(g - -64) >= m.MaxMem || !guarded && uint64(g - -64)|(m.MemSize.Load()-uint64(g - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(b, uint64(g - -64)))
	m.StepsLeft = a - 1
	Fn1536(m, 11867248, k)
	b = m.M
	a = m.StepsLeft
	if uint64(y) < uint64(i) {
		goto f
	}
c:
	m.StepsLeft = a - 1
	Fn1390(m, 1725504, c+8)
	b = m.M
	a = m.StepsLeft
	goto b
g:
	m.StepsLeft = a - 1
	Fn1536(m, 11867248, h)
	b = m.M
	a = m.StepsLeft
	goto c
a:
	goto g
}
func Fn1048(m *base.Module, l0 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e := m.M
	var c, f, d, a int64
	c = 0
	f = m.G0
	d = 16
	a = f - d
	m.G0 = a
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(e, uint64(a)+8)) = c
	m.StepsLeft = b - 1
	Fn1592(m, 166433, c)
	e = m.M
	b = m.StepsLeft
	m.G0 = a + d
	m.StepsLeft = b
	return 0
}
func Fn1050(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn1532(m, l0+72)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn1051(m *base.Module, l0 int64) int32 {
	d := m.M
	var a int64
	var b, e, c int32
	a = l0 + 72
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+4)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int32)(unsafe.Add(d, uint64(a)))
	if int32(uint32(b)>>16) == b&65535 {
		goto b
	}
a:
	c = 0
c:
	return base.B2i32(c != 0)
b:
	e = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(d, uint64(a))), base.Ui32(b), base.Ui32(b+65536)))
	if e == b {
		c = 1
		goto c
	}
	goto a
	goto a
}
func Fn1059(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	_ = b
	m.StepsLeft = a - 1
	b = Fn1058(m, l0, 3, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn1063(m *base.Module, l0 int64, l1 int64) int32 {
	return 0
}
func Fn1094(m *base.Module, l0 int64, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn1058(m, l0, l1, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn1135(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+248) >= m.MaxMem || !guarded && uint64(l0+248)|(m.MemSize.Load()-uint64(l0+248+4)) >= 1<<48 {
		panic(oob{})
	}
	a = int64(*(*int32)(unsafe.Add(b, uint64(l0+248))))
	return a
}
func Fn1140(m *base.Module, l0 int64, l1 int64) int64 {
	c := m.M
	var a, b int64
	if guarded && uint64(l0+440) >= m.MaxMem || !guarded && uint64(l0+440)|(m.MemSize.Load()-uint64(l0+440+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(c, uint64(l0+440)))
	b = base.I64_div_u_s(a, int64(1000))
	return b
}
func Fn1144(m *base.Module, l0 int64, l1 int64) int64 {
	c := m.M
	var a, b int64
	if guarded && uint64(l0+416) >= m.MaxMem || !guarded && uint64(l0+416)|(m.MemSize.Load()-uint64(l0+416+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(c, uint64(l0+416)))
	b = base.I64_div_u_s(a, int64(1000))
	return b
}
func Fn1150(m *base.Module, l0 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e := m.M
	var c, f, d, a int64
	c = 0
	f = m.G0
	d = 16
	a = f - d
	m.G0 = a
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(e, uint64(a)+8)) = c
	m.StepsLeft = b - 1
	Fn1592(m, 167256, c)
	e = m.M
	b = m.StepsLeft
	m.G0 = a + d
	m.StepsLeft = b
	return 1
}
func Fn1180(m *base.Module, l0 int64, l1 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int64
	if guarded && uint64(l0+248) >= m.MaxMem || !guarded && uint64(l0+248)|(m.MemSize.Load()-uint64(l0+248+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l0+248)))
	m.StepsLeft = a - 1
	d = Fn1176(m, c, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return d
}
func Fn1187(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	if guarded && uint64(l0+256) >= m.MaxMem || !guarded && uint64(l0+256)|(m.MemSize.Load()-uint64(l0+256+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l0+256)))
	m.StepsLeft = a - 1
	Fn3084(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn1220(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn1202(m, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn1232(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn1234(m, l0, 64)
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn1233(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	b = 0
	m.StepsLeft = a - 1
	Fn1234(m, l0, b)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn1237(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+24) >= m.MaxMem || !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+24)))
	return a
}
func Fn1239(m *base.Module, l0 int64, l1 int64, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var a, d, f int64
	var g, h, e int32
	_ = f
	if guarded && uint64(l0+16) >= m.MaxMem || !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(c, uint64(l0+16)))
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+1)) >= 1<<48 {
		panic(oob{})
	}
	g = int32(*(*uint8)(unsafe.Add(c, uint64(a))))
	if g&16 != 0 {
	} else {
		d = m.G1
		if guarded && uint64(d+12) >= m.MaxMem || !guarded && uint64(d+12)|(m.MemSize.Load()-uint64(d+12+4)) >= 1<<48 {
			panic(oob{})
		}
		h = *(*int32)(unsafe.Add(c, uint64(d+12)))
		if !guarded && uint64(l0+2984)|(m.MemSize.Load()-uint64(l0+2984+4)) >= 1<<48 {
			panic(oob{})
		}
		e = *(*int32)(unsafe.Add(c, uint64(l0+2984)))
		if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
			panic(oob{})
		}
		f = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(c, uint64(a))), base.Ui64(int64(16))))
		if e == h {
		} else {
			m.StepsLeft = b - 1
			Fn220(m, e)
			c = m.M
			b = m.StepsLeft
		}
	}
	m.StepsLeft = b
	return
}
func Fn1244(m *base.Module, l0 int64, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+12) >= m.MaxMem || !guarded && uint64(l0+12)|(m.MemSize.Load()-uint64(l0+12+4)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, uint64(l0+12)))
	return a
}
func Fn1250(m *base.Module, l0 int64, l1 int64) int32 {
	return 1
}
func Fn1268(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		m.StepsLeft = a - 1
		b = Fn1252(m, l0, 0)
		a = m.StepsLeft
		if b != 0 {
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return
}
func Fn1283(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	if guarded && uint64(l0+16) >= m.MaxMem || !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l0+16)))
	m.StepsLeft = a - 1
	Fn3483(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn1313(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, d, g, z, A, p, f, e, i, j, B int64
	var C, D, E, l, q, r, s, t, u, v, F, w, G, H, h, x int32
	var y, n, k int32
	_, _ = B, G
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	o = Fn1323(m, l0)
	b = m.M
	a = m.StepsLeft
	if o == 0 {
		goto g
	}
	if guarded {
		if uint64(l0)+16 >= m.MaxMem {
			panic(oob{})
		}
	}
	c = o
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(b, uint64(l0+16)))
	if guarded && uint64(d+108) >= m.MaxMem || !guarded && uint64(d+108)|(m.MemSize.Load()-uint64(d+108+4)) >= 1<<48 {
		panic(oob{})
	}
	C = *(*int32)(unsafe.Add(b, uint64(d+108)))
	if 0 <= C {
		goto d
	}
	g = 568
	if guarded && uint64(c+g) >= m.MaxMem || !guarded && uint64(c+g)|(m.MemSize.Load()-uint64(c+g+8)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int64)(unsafe.Add(b, uint64(c+g)))
	if !guarded && uint64(d+g)|(m.MemSize.Load()-uint64(d+g+8)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int64)(unsafe.Add(b, uint64(d+g)))
	if 0 <= z-A {
		goto d
	}
	if !guarded && uint64(d+848)|(m.MemSize.Load()-uint64(d+848+4)) >= 1<<48 {
		panic(oob{})
	}
	D = *(*int32)(unsafe.Add(b, uint64(d+848)))
	if D < 2 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn1061(m, l0)
	b = m.M
	a = m.StepsLeft
	k = 0
a:
	if k != 0 {
		goto f
	}
	m.StepsLeft = a
	return
g:
	k = 0
	goto a
e:
	k = n
	goto a
b:
	x = 1
	y = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint64(f))), base.Ui32(x)))
	if y != x {
		goto h
	}
	m.StepsLeft = a - 1
	Fn1759(m, c+2184, 666)
	b = m.M
	a = m.StepsLeft
	n = h
	goto e
i:
	v = 0
	m.StepsLeft = a - 1
	Fn1067(m, l0, c, v)
	b = m.M
	a = m.StepsLeft
	if guarded && uint64(e+2984) >= m.MaxMem || !guarded && uint64(e+2984)|(m.MemSize.Load()-uint64(e+2984+4)) >= 1<<48 {
		panic(oob{})
	}
	F = *(*int32)(unsafe.Add(b, uint64(e+2984)))
	m.StepsLeft = a - 1
	Fn1076(m, c, F)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1066(m, e, c, v)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1069(m, e, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1061(m, e)
	b = m.M
	a = m.StepsLeft
	if l0 == e {
		goto j
	}
	w = 1
	j = e + 72
	B = 0
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+2)) >= 1<<48 {
		panic(oob{})
	}
	G = int32(base.AtomicRmwAddLane(unsafe.Add(b, uint64(j)), 65535, base.Ui32(w)))
	if !guarded && m.MemSize.Load() < uint64(_consts[53]) {
		panic(oob{})
	}
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[54]))))
	if H != 0 {
		goto k
	}
l:
	h = w
	goto b
d:
	if guarded && uint64(c+888) >= m.MaxMem || !guarded && uint64(c+888)|(m.MemSize.Load()-uint64(c+888+2)) >= 1<<48 {
		panic(oob{})
	}
	E = int32(*(*uint16)(unsafe.Add(b, uint64(c+888))))
	if E != 0 {
		n = 0
		goto e
	}
	if d == c {
		goto m
	}
	f = c + 40
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+4)) >= 1<<48 {
		panic(oob{})
	}
	l = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(b, uint64(f))), base.Ui32(int32(1))))
	if l == 0 {
		goto n
	}
	q = 1
	if 0 <= l+q|l {
		goto o
	}
	r = q
p:
	m.StepsLeft = a - 1
	Fn8760(m, f, r)
	b = m.M
	a = m.StepsLeft
o:
	m.StepsLeft = a - 1
	e = Fn1322(m, c, l0)
	b = m.M
	a = m.StepsLeft
	if e == 0 {
		goto q
	}
	goto i
m:
	p = 0
	m.StepsLeft = a - 1
	Fn427(m, 167894, 3167, p, p)
	b = m.M
	a = m.StepsLeft
	k = 0
	goto a
n:
	r = 2
	goto p
q:
	s = 0
	m.StepsLeft = a - 1
	i = Fn1323(m, l0)
	b = m.M
	a = m.StepsLeft
	if i == c {
		h = s
		goto b
	}
	if i == 0 {
		h = s
		goto b
	}
	t = 1
	u = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint64(f))), base.Ui32(t)))
	if u == t {
		m.StepsLeft = a - 1
		Fn1759(m, c+2184, 666)
		b = m.M
		a = m.StepsLeft
		c = i
		goto c
	}
	if 0 < u {
		c = i
		goto c
	}
	m.StepsLeft = a - 1
	Fn8760(m, f, 3)
	b = m.M
	a = m.StepsLeft
	c = i
	goto c
j:
	h = 1
	goto b
k:
	m.StepsLeft = a - 1
	Fn227(m, j)
	b = m.M
	a = m.StepsLeft
	goto l
h:
	if 0 < y {
		n = h
		goto e
	}
	m.StepsLeft = a - 1
	Fn8760(m, f, 3)
	b = m.M
	a = m.StepsLeft
	k = h
	goto a
}
func Fn1334(m *base.Module, l0 int32, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	_ = b
	m.StepsLeft = a - 1
	b = Fn1333(m, 2, l0, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn1352(m *base.Module, l0 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn1353(m)
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn1361(m *base.Module, l0 int64, l1 int32) int32 {
	return 1
}
func Fn1374(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, d, q, e, j, f, r, y, h, z, k, l, g, i, o int64
	var s, t, u, A, n int64
	var v, B, C, D, E, w, p, F, G, H int32
	_, _, _, _ = z, A, B, F
	x = m.G0
	c = x - 32
	m.G0 = c
	d = l0 + 8
	m.StepsLeft = b - 1
	Fn1534(m, d)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int32)(unsafe.Add(a, uint64(l0)))
	if v != 0 {
		goto a
	}
	q = 16
	e = c + q
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = e
	j = l0 + 24
	f = m.G1
	r = l1
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = f
	y = *(*int64)(unsafe.Add(a, uint64(c)+16))
	if e == y {
		goto c
	}
d:
	if guarded && uint64(f+24) >= m.MaxMem || !guarded && uint64(f+24)|(m.MemSize.Load()-uint64(f+24+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(f+24))) = 2
	z = 0
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+2)) >= 1<<48 {
		panic(oob{})
	}
	B = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(d)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[53]) {
		panic(oob{})
	}
	C = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[54]))))
	if C != 0 {
		goto e
	}
f:
	k = m.G3
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+4)) >= 1<<48 {
		panic(oob{})
	}
	D = *(*int32)(unsafe.Add(a, uint64(k)))
	if D != 0 {
		goto g
	}
	m.G2 = 1
h:
	m.StepsLeft = b - 1
	l = Fn1949(m, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1534(m, d)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint64(l0)))
	if E != 0 {
		goto i
	}
	if l != 0 {
		r = l
		goto b
	}
i:
	*(*int32)(unsafe.Add(a, uint64(f+24))) = 0
	g = *(*int64)(unsafe.Add(a, uint64(c)+16))
	if e != g {
		goto j
	}
k:
	w = *(*int32)(unsafe.Add(a, uint64(l0)))
	if w == 0 {
		u = l
		goto l
	}
	o = l
	p = w
m:
	if p != -1 {
		goto n
	}
o:
	s = 1
	if uint64(o) <= uint64(s) {
		goto p
	}
	t = o
q:
	u = t
l:
	A = 0
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+2)) >= 1<<48 {
		panic(oob{})
	}
	F = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(d)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[53]) {
		panic(oob{})
	}
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[54]))))
	if G != 0 {
		goto r
	}
s:
	n = m.G3
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+4)) >= 1<<48 {
		panic(oob{})
	}
	H = *(*int32)(unsafe.Add(a, uint64(n)))
	if H != 0 {
		goto t
	}
	m.G2 = 1
u:
	m.G0 = c + 32
	m.StepsLeft = b
	return u
a:
	o = l1
	p = v
	goto m
c:
	if !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(j)))
	*(*int64)(unsafe.Add(a, uint64(j))) = e
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = l0 + q
	*(*int64)(unsafe.Add(a, uint64(c)+24)) = h
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h))) = e
	goto d
e:
	m.StepsLeft = b - 1
	Fn227(m, d)
	a = m.M
	b = m.StepsLeft
	goto f
g:
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
	goto h
j:
	i = *(*int64)(unsafe.Add(a, uint64(c)+24))
	if guarded && uint64(g+8) >= m.MaxMem || !guarded && uint64(g+8)|(m.MemSize.Load()-uint64(g+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+8))) = i
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(i))) = g
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = c + 16
	*(*int64)(unsafe.Add(a, uint64(c)+24)) = e
	goto k
n:
	*(*int32)(unsafe.Add(a, uint64(l0))) = p - 1
	goto o
p:
	t = s
	goto q
r:
	m.StepsLeft = b - 1
	Fn227(m, d)
	a = m.M
	b = m.StepsLeft
	goto s
t:
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
	goto u
}
func Fn1377(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, e, r, f, j, d, s, z, A, B, h, C, k, l, n int64
	var g, i, p, t, u, v, D, o int64
	var w, E, F, G, H, I, x, q, J, K, L int32
	_, _, _, _ = C, D, F, J
	y = m.G0
	c = y - 32
	m.G0 = c
	e = l0 + 8
	m.StepsLeft = b - 1
	Fn1534(m, e)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int32)(unsafe.Add(a, uint64(l0)))
	if w != 0 {
		goto b
	}
	r = 16
	f = c + r
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = f
	j = l0 + 24
	d = m.G1
	if guarded {
		if uint64(d) >= m.MaxMem {
			panic(oob{})
		}
	}
	s = l1
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int64)(unsafe.Add(a, uint64(d)))
	if z&4 != 0 {
		goto d
	}
e:
	A = *(*int64)(unsafe.Add(a, uint64(d)))
	if A&2 == 0 {
		goto f
	}
g:
	n = -512
a:
	if !guarded && uint64(d+24)|(m.MemSize.Load()-uint64(d+24+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+24))) = 0
	g = *(*int64)(unsafe.Add(a, uint64(c)+16))
	if f != g {
		goto h
	}
i:
	x = *(*int32)(unsafe.Add(a, uint64(l0)))
	if x == 0 {
		v = n
		goto j
	}
	p = n
	q = x
k:
	if q != -1 {
		goto l
	}
m:
	t = 1
	if uint64(p) <= uint64(t) {
		goto n
	}
	u = p
o:
	v = u
j:
	D = 0
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	J = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(e)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[53]) {
		panic(oob{})
	}
	K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[54]))))
	if K != 0 {
		goto p
	}
q:
	o = m.G3
	if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+4)) >= 1<<48 {
		panic(oob{})
	}
	L = *(*int32)(unsafe.Add(a, uint64(o)))
	if L != 0 {
		goto r
	}
	m.G2 = 1
s:
	m.G0 = c + 32
	m.StepsLeft = b
	return v
b:
	p = l1
	q = w
	goto k
f:
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = d
	B = *(*int64)(unsafe.Add(a, uint64(c)+16))
	if f == B {
		goto t
	}
u:
	if !guarded && uint64(d+24)|(m.MemSize.Load()-uint64(d+24+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+24))) = 1
	C = 0
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	F = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(e)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[53]) {
		panic(oob{})
	}
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[54]))))
	if G != 0 {
		goto v
	}
w:
	k = m.G3
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+4)) >= 1<<48 {
		panic(oob{})
	}
	H = *(*int32)(unsafe.Add(a, uint64(k)))
	if H != 0 {
		goto x
	}
	m.G2 = 1
y:
	m.StepsLeft = b - 1
	l = Fn1949(m, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1534(m, e)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint64(l0)))
	if I != 0 {
		goto z
	}
	if l != 0 {
		s = l
		goto c
	}
	n = l
	goto a
d:
	if !guarded && uint64(d+44)|(m.MemSize.Load()-uint64(d+44+4)) >= 1<<48 {
		panic(oob{})
	}
	E = *(*int32)(unsafe.Add(a, uint64(d+44)))
	if E&8388608 == 0 {
		goto g
	}
	goto e
t:
	if !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(j)))
	*(*int64)(unsafe.Add(a, uint64(j))) = f
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = l0 + r
	*(*int64)(unsafe.Add(a, uint64(c)+24)) = h
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h))) = f
	goto u
v:
	m.StepsLeft = b - 1
	Fn227(m, e)
	a = m.M
	b = m.StepsLeft
	goto w
x:
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
	goto y
z:
	n = l
	goto a
h:
	i = *(*int64)(unsafe.Add(a, uint64(c)+24))
	if guarded && uint64(g+8) >= m.MaxMem || !guarded && uint64(g+8)|(m.MemSize.Load()-uint64(g+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+8))) = i
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(i))) = g
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = c + 16
	*(*int64)(unsafe.Add(a, uint64(c)+24)) = f
	goto i
l:
	*(*int32)(unsafe.Add(a, uint64(l0))) = q - 1
	goto m
n:
	u = t
	goto o
p:
	m.StepsLeft = b - 1
	Fn227(m, e)
	a = m.M
	b = m.StepsLeft
	goto q
r:
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
	goto s
}
func Fn1380(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, e, r, f, j, c, s, z, A, B, h, C, k, l, n int64
	var g, i, p, t, u, v, D, o int64
	var w, E, F, G, H, I, J, x, q, K, L, N int32
	_, _, _, _ = C, D, G, K
	y = m.G0
	d = y - 32
	m.G0 = d
	e = l0 + 8
	m.StepsLeft = b - 1
	Fn1534(m, e)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int32)(unsafe.Add(a, uint64(l0)))
	if w != 0 {
		goto b
	}
	r = 16
	f = d + r
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+24)) = f
	*(*int64)(unsafe.Add(a, uint64(d)+16)) = f
	j = l0 + 24
	c = m.G1
	if guarded {
		if uint64(c) >= m.MaxMem {
			panic(oob{})
		}
	}
	s = l1
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int64)(unsafe.Add(a, uint64(c)))
	if z&4 != 0 {
		goto d
	}
e:
	A = *(*int64)(unsafe.Add(a, uint64(c)))
	if A&2 == 0 {
		goto f
	}
g:
	if !guarded && uint64(c+1665)|(m.MemSize.Load()-uint64(c+1665+1)) >= 1<<48 {
		panic(oob{})
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint64(c+1665))))
	if F&1 != 0 {
		n = -512
		goto a
	}
f:
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = c
	B = *(*int64)(unsafe.Add(a, uint64(d)+16))
	if f == B {
		goto h
	}
i:
	if !guarded && uint64(c+24)|(m.MemSize.Load()-uint64(c+24+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c+24))) = 258
	C = 0
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	G = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(e)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[53]) {
		panic(oob{})
	}
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[54]))))
	if H != 0 {
		goto j
	}
k:
	k = m.G3
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+4)) >= 1<<48 {
		panic(oob{})
	}
	I = *(*int32)(unsafe.Add(a, uint64(k)))
	if I != 0 {
		goto l
	}
	m.G2 = 1
m:
	m.StepsLeft = b - 1
	l = Fn1949(m, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1534(m, e)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint64(l0)))
	if J != 0 {
		goto n
	}
	if l != 0 {
		s = l
		goto c
	}
	n = l
a:
	if !guarded && uint64(c+24)|(m.MemSize.Load()-uint64(c+24+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c+24))) = 0
	g = *(*int64)(unsafe.Add(a, uint64(d)+16))
	if f != g {
		goto o
	}
p:
	x = *(*int32)(unsafe.Add(a, uint64(l0)))
	if x == 0 {
		v = n
		goto q
	}
	p = n
	q = x
r:
	if q != -1 {
		goto s
	}
t:
	t = 1
	if uint64(p) <= uint64(t) {
		goto u
	}
	u = p
v:
	v = u
q:
	D = 0
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	K = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(e)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[53]) {
		panic(oob{})
	}
	L = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[54]))))
	if L != 0 {
		goto w
	}
x:
	o = m.G3
	if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+4)) >= 1<<48 {
		panic(oob{})
	}
	N = *(*int32)(unsafe.Add(a, uint64(o)))
	if N != 0 {
		goto y
	}
	m.G2 = 1
z:
	m.G0 = d + 32
	m.StepsLeft = b
	return v
b:
	p = l1
	q = w
	goto r
d:
	if !guarded && uint64(c+44)|(m.MemSize.Load()-uint64(c+44+4)) >= 1<<48 {
		panic(oob{})
	}
	E = *(*int32)(unsafe.Add(a, uint64(c+44)))
	if E&8388608 == 0 {
		goto g
	}
	goto e
h:
	if !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(j)))
	*(*int64)(unsafe.Add(a, uint64(j))) = f
	*(*int64)(unsafe.Add(a, uint64(d)+16)) = l0 + r
	*(*int64)(unsafe.Add(a, uint64(d)+24)) = h
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h))) = f
	goto i
j:
	m.StepsLeft = b - 1
	Fn227(m, e)
	a = m.M
	b = m.StepsLeft
	goto k
l:
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
	goto m
n:
	n = l
	goto a
o:
	i = *(*int64)(unsafe.Add(a, uint64(d)+24))
	if guarded && uint64(g+8) >= m.MaxMem || !guarded && uint64(g+8)|(m.MemSize.Load()-uint64(g+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+8))) = i
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(i))) = g
	*(*int64)(unsafe.Add(a, uint64(d)+16)) = d + 16
	*(*int64)(unsafe.Add(a, uint64(d)+24)) = f
	goto p
s:
	*(*int32)(unsafe.Add(a, uint64(l0))) = q - 1
	goto t
u:
	u = t
	goto v
w:
	m.StepsLeft = b - 1
	Fn227(m, e)
	a = m.M
	b = m.StepsLeft
	goto x
y:
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
	goto z
}
func Fn1419(m *base.Module, l0 int64, l1 int64, l2 int32) int32 {
	b := m.M
	var c, a int32
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int32)(unsafe.Add(b, uint64(l0)))
	a = 1
	*(*int32)(unsafe.Add(b, uint64(l0))) = c - a
	return a
}
func Fn1424(m *base.Module, l0 int64, l1 int64, l2 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int64
	_ = d
	if guarded && uint64(l0+16) >= m.MaxMem || !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l0+16)))
	m.StepsLeft = a - 1
	d = Fn1158(m, l0, c+128)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn1428(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	a = 1
	if !guarded && m.MemSize.Load() < uint64(_consts[55]) {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, _consts[56])) = uint8(a)
	return 0
}
func Fn1433(m *base.Module, l0 int64, l1 int32) int64 {
	return 11864280
}
func Fn1436(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn3483(m, l0-16)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn1441(m *base.Module, l0 int64) int32 {
	e := m.M
	var b, f, g, c, d, a int32
	b = -22
	if l0 == 0 {
		a = b
		goto a
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	f = int32(*(*uint8)(unsafe.Add(e, uint64(l0))))
	switch f - 48 {
	case 0, 20, 22, 30, 52, 54, 62:
		goto c
	case 1, 21, 36, 41, 53, 68, 73:
		d = 1
		goto b
	default:
		a = b
	case 31, 63:
		goto d
	}
a:
	return base.B2i32(a == 0)
b:
	if !guarded && m.MemSize.Load() < uint64(_consts[57]) {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(e, _consts[58])) = uint8(d)
	a = 0
	goto a
d:
	if !guarded && uint64(l0+1)|(m.MemSize.Load()-uint64(l0+1+1)) >= 1<<48 {
		panic(oob{})
	}
	g = int32(*(*uint8)(unsafe.Add(e, uint64(l0+1))))
	c = base.I32_rotl(g-70, int32(29))
	if 5 < uint32(c) {
		a = b
		goto a
	}
	if int32(base.Ui32(int32(51))>>(uint(c)%32))&1 == 0 {
		a = b
		goto a
	}
	d = base.I32_wrap_i64(int64(base.Ui64(int64(1099511628032)) >> (uint(base.I64_extend_i32_u(c<<3)) % 64)))
	goto b
c:
	d = 0
	goto b
}
func Fn1468(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn1469(m, l0, 8)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn1473(m *base.Module, l0 int64, l1 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, l, b, e, n, i, o, d, j, f, g int64
	var p, k int32
	h = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[18]) {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = c - 1
	b = Fn3508(m, l, 4197568, 32)
	a = m.M
	c = m.StepsLeft
	if b != h {
		goto a
	}
b:
	k = -12
c:
	m.StepsLeft = c
	return k
a:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b))) = 2126
	if !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+16))) = 2127
	e = 24
	if !guarded && uint64(b+e)|(m.MemSize.Load()-uint64(b+e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+e))) = 1054
	*(*int64)(unsafe.Add(a, uint64(b+8))) = 2128
	if guarded && uint64(l1+e) >= m.MaxMem || !guarded && uint64(l1+e)|(m.MemSize.Load()-uint64(l1+e+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, uint64(l1+e)))
	if n != 0 {
		goto d
	}
e:
	if !guarded && m.MemSize.Load() < uint64(_consts[20]) {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = c - 1
	d = Fn3490(m, o, 3520)
	a = m.M
	c = m.StepsLeft
	if d != 0 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn3483(m, b)
	a = m.M
	c = m.StepsLeft
	goto b
d:
	i = 0
	m.StepsLeft = c - 1
	Fn427(m, 281288, 62, i, i)
	a = m.M
	c = m.StepsLeft
	goto e
f:
	j = l1 + 24
	*(*int64)(unsafe.Add(a, uint64(j))) = d
	m.StepsLeft = c - 1
	Fn1487(m, d+56)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(d+96) >= m.MaxMem || !guarded && uint64(d+96)|(m.MemSize.Load()-uint64(d+96+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+96))) = l1
	if guarded && uint64(d+80) >= m.MaxMem || !guarded && uint64(d+80)|(m.MemSize.Load()-uint64(d+80+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+80))) = b
	f = l1 + 4
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+4)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int32)(unsafe.Add(a, uint64(f)))
	*(*int32)(unsafe.Add(a, uint64(f))) = p & -17
	g = *(*int64)(unsafe.Add(a, uint64(j)))
	if guarded && uint64(g+104) >= m.MaxMem || !guarded && uint64(g+104)|(m.MemSize.Load()-uint64(g+104+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+104))) = h
	k = 0
	goto c
}
func Fn1474(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn1454(m, l0, 1737680, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn1475(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, n, o, p, k int32
	var q, c, h, l, e, r, f, g, s, i, d int64
	j = 0
	q = m.G0
	c = q - 48
	m.G0 = c
	if !guarded && m.MemSize.Load() < uint64(_consts[59]) {
		panic(oob{})
	}
	n = *(*int32)(unsafe.Add(b, _consts[60]))
	if j < n {
		goto c
	}
	if l2 == 0 {
		goto d
	}
	h = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(c)+40)) = h
	*(*int64)(unsafe.Add(b, uint64(c)+32)) = h
	*(*int64)(unsafe.Add(b, uint64(c)+24)) = h
	*(*int64)(unsafe.Add(b, uint64(c)+16)) = h
	l = 32
	if uint64(l) <= uint64(l2) {
		goto e
	}
	e = l2
f:
	m.StepsLeft = a - 1
	r = Fn8766(m, c+16, l1, e)
	b = m.M
	a = m.StepsLeft
	if r != 0 {
		goto g
	}
	o = 0
	if guarded && uint64(c+e+15) >= m.MaxMem || !guarded && uint64(c+e+15)|(m.MemSize.Load()-uint64(c+e+15+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(c+e+15))) = uint8(o)
	if guarded && uint64(l0+24) >= m.MaxMem || !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(b, uint64(l0+24)))
	g = f + 56
	m.StepsLeft = a - 1
	Fn1488(m, g)
	b = m.M
	a = m.StepsLeft
	if guarded && uint64(f+104) >= m.MaxMem || !guarded && uint64(f+104)|(m.MemSize.Load()-uint64(f+104+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(b, uint64(f+104)))
	if s != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	i = Fn1458(m, 1737680, c+16, j, l0, 0, c+15)
	b = m.M
	a = m.StepsLeft
	if 18446744073709547521 <= uint64(i) {
		goto i
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint64(c)+15)))
	if p != 1 {
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn1455(m, 1737680)
	b = m.M
	a = m.StepsLeft
	if k == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn1459(m, i)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1491(m, g)
	b = m.M
	a = m.StepsLeft
	d = base.I64_extend_i32_s(k)
a:
	m.G0 = c + 48
	m.StepsLeft = a
	return d
c:
	d = -95
	goto a
d:
	d = -22
	goto a
e:
	e = l
	goto f
g:
	d = -14
	goto a
h:
	m.StepsLeft = a - 1
	Fn1491(m, g)
	b = m.M
	a = m.StepsLeft
	d = -16
	goto a
i:
	m.StepsLeft = a - 1
	Fn1491(m, g)
	b = m.M
	a = m.StepsLeft
	d = i
	goto a
b:
	*(*int64)(unsafe.Add(b, uint64(f+104))) = i
	m.StepsLeft = a - 1
	Fn1491(m, g)
	b = m.M
	a = m.StepsLeft
	d = l2
	goto a
}
func Fn1479(m *base.Module, l0 int64, l1 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, l, b, e, n, i, o, d, j, f, g int64
	var p, k int32
	h = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[18]) {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = c - 1
	b = Fn3508(m, l, 4197568, 32)
	a = m.M
	c = m.StepsLeft
	if b != h {
		goto a
	}
b:
	k = -12
c:
	m.StepsLeft = c
	return k
a:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b))) = 2126
	if !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+16))) = 2127
	e = 24
	if !guarded && uint64(b+e)|(m.MemSize.Load()-uint64(b+e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+e))) = 1055
	*(*int64)(unsafe.Add(a, uint64(b+8))) = 2128
	if guarded && uint64(l1+e) >= m.MaxMem || !guarded && uint64(l1+e)|(m.MemSize.Load()-uint64(l1+e+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, uint64(l1+e)))
	if n != 0 {
		goto d
	}
e:
	if !guarded && m.MemSize.Load() < uint64(_consts[20]) {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = c - 1
	d = Fn3490(m, o, 3520)
	a = m.M
	c = m.StepsLeft
	if d != 0 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn3483(m, b)
	a = m.M
	c = m.StepsLeft
	goto b
d:
	i = 0
	m.StepsLeft = c - 1
	Fn427(m, 281288, 62, i, i)
	a = m.M
	c = m.StepsLeft
	goto e
f:
	j = l1 + 24
	*(*int64)(unsafe.Add(a, uint64(j))) = d
	m.StepsLeft = c - 1
	Fn1487(m, d+56)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(d+96) >= m.MaxMem || !guarded && uint64(d+96)|(m.MemSize.Load()-uint64(d+96+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+96))) = l1
	if guarded && uint64(d+80) >= m.MaxMem || !guarded && uint64(d+80)|(m.MemSize.Load()-uint64(d+80+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+80))) = b
	f = l1 + 4
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+4)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int32)(unsafe.Add(a, uint64(f)))
	*(*int32)(unsafe.Add(a, uint64(f))) = p & -17
	g = *(*int64)(unsafe.Add(a, uint64(j)))
	if guarded && uint64(g+104) >= m.MaxMem || !guarded && uint64(g+104)|(m.MemSize.Load()-uint64(g+104+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+104))) = h
	k = 0
	goto c
}
func Fn1480(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn1454(m, l0, 1737680, 1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn1481(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, h, j, e, n, f, g, o, i, d int64
	var p, q, r, k int32
	l = m.G0
	c = l - 48
	m.G0 = c
	if !guarded && m.MemSize.Load() < uint64(_consts[59]) {
		panic(oob{})
	}
	p = *(*int32)(unsafe.Add(b, _consts[60]))
	if 0 < p {
		goto c
	}
	if l2 == 0 {
		goto d
	}
	h = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(c)+40)) = h
	*(*int64)(unsafe.Add(b, uint64(c)+32)) = h
	*(*int64)(unsafe.Add(b, uint64(c)+24)) = h
	*(*int64)(unsafe.Add(b, uint64(c)+16)) = h
	j = 32
	if uint64(j) <= uint64(l2) {
		goto e
	}
	e = l2
f:
	m.StepsLeft = a - 1
	n = Fn8766(m, c+16, l1, e)
	b = m.M
	a = m.StepsLeft
	if n != 0 {
		goto g
	}
	q = 0
	if guarded && uint64(c+e+15) >= m.MaxMem || !guarded && uint64(c+e+15)|(m.MemSize.Load()-uint64(c+e+15+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(c+e+15))) = uint8(q)
	if guarded && uint64(l0+24) >= m.MaxMem || !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(b, uint64(l0+24)))
	g = f + 56
	m.StepsLeft = a - 1
	Fn1488(m, g)
	b = m.M
	a = m.StepsLeft
	if guarded && uint64(f+104) >= m.MaxMem || !guarded && uint64(f+104)|(m.MemSize.Load()-uint64(f+104+8)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(b, uint64(f+104)))
	if o != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	i = Fn1458(m, 1737680, c+16, 1, l0, 0, c+15)
	b = m.M
	a = m.StepsLeft
	if 18446744073709547521 <= uint64(i) {
		goto i
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint64(c)+15)))
	if r != 1 {
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn1455(m, 1737680)
	b = m.M
	a = m.StepsLeft
	if k == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn1459(m, i)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1491(m, g)
	b = m.M
	a = m.StepsLeft
	d = base.I64_extend_i32_s(k)
a:
	m.G0 = c + 48
	m.StepsLeft = a
	return d
c:
	d = -95
	goto a
d:
	d = -22
	goto a
e:
	e = j
	goto f
g:
	d = -14
	goto a
h:
	m.StepsLeft = a - 1
	Fn1491(m, g)
	b = m.M
	a = m.StepsLeft
	d = -16
	goto a
i:
	m.StepsLeft = a - 1
	Fn1491(m, g)
	b = m.M
	a = m.StepsLeft
	d = i
	goto a
b:
	*(*int64)(unsafe.Add(b, uint64(f+104))) = i
	m.StepsLeft = a - 1
	Fn1491(m, g)
	b = m.M
	a = m.StepsLeft
	d = l2
	goto a
}
func Fn1482(m *base.Module, l0 int64, l1 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, l, b, e, n, i, o, d, j, f, g int64
	var p, k int32
	h = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[18]) {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = c - 1
	b = Fn3508(m, l, 4197568, 32)
	a = m.M
	c = m.StepsLeft
	if b != h {
		goto a
	}
b:
	k = -12
c:
	m.StepsLeft = c
	return k
a:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b))) = 2126
	if !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+16))) = 2127
	e = 24
	if !guarded && uint64(b+e)|(m.MemSize.Load()-uint64(b+e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+e))) = 1056
	*(*int64)(unsafe.Add(a, uint64(b+8))) = 2128
	if guarded && uint64(l1+e) >= m.MaxMem || !guarded && uint64(l1+e)|(m.MemSize.Load()-uint64(l1+e+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, uint64(l1+e)))
	if n != 0 {
		goto d
	}
e:
	if !guarded && m.MemSize.Load() < uint64(_consts[20]) {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = c - 1
	d = Fn3490(m, o, 3520)
	a = m.M
	c = m.StepsLeft
	if d != 0 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn3483(m, b)
	a = m.M
	c = m.StepsLeft
	goto b
d:
	i = 0
	m.StepsLeft = c - 1
	Fn427(m, 281288, 62, i, i)
	a = m.M
	c = m.StepsLeft
	goto e
f:
	j = l1 + 24
	*(*int64)(unsafe.Add(a, uint64(j))) = d
	m.StepsLeft = c - 1
	Fn1487(m, d+56)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(d+96) >= m.MaxMem || !guarded && uint64(d+96)|(m.MemSize.Load()-uint64(d+96+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+96))) = l1
	if guarded && uint64(d+80) >= m.MaxMem || !guarded && uint64(d+80)|(m.MemSize.Load()-uint64(d+80+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+80))) = b
	f = l1 + 4
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+4)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int32)(unsafe.Add(a, uint64(f)))
	*(*int32)(unsafe.Add(a, uint64(f))) = p & -17
	g = *(*int64)(unsafe.Add(a, uint64(j)))
	if guarded && uint64(g+104) >= m.MaxMem || !guarded && uint64(g+104)|(m.MemSize.Load()-uint64(g+104+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+104))) = h
	k = 0
	goto c
}
func Fn1483(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn1454(m, l0, 1737680, 2)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn1484(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, h, j, e, n, f, g, o, i, d int64
	var p, q, r, k int32
	l = m.G0
	c = l - 48
	m.G0 = c
	if !guarded && m.MemSize.Load() < uint64(_consts[59]) {
		panic(oob{})
	}
	p = *(*int32)(unsafe.Add(b, _consts[60]))
	if 0 < p {
		goto c
	}
	if l2 == 0 {
		goto d
	}
	h = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(c)+40)) = h
	*(*int64)(unsafe.Add(b, uint64(c)+32)) = h
	*(*int64)(unsafe.Add(b, uint64(c)+24)) = h
	*(*int64)(unsafe.Add(b, uint64(c)+16)) = h
	j = 32
	if uint64(j) <= uint64(l2) {
		goto e
	}
	e = l2
f:
	m.StepsLeft = a - 1
	n = Fn8766(m, c+16, l1, e)
	b = m.M
	a = m.StepsLeft
	if n != 0 {
		goto g
	}
	q = 0
	if guarded && uint64(c+e+15) >= m.MaxMem || !guarded && uint64(c+e+15)|(m.MemSize.Load()-uint64(c+e+15+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(c+e+15))) = uint8(q)
	if guarded && uint64(l0+24) >= m.MaxMem || !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(b, uint64(l0+24)))
	g = f + 56
	m.StepsLeft = a - 1
	Fn1488(m, g)
	b = m.M
	a = m.StepsLeft
	if guarded && uint64(f+104) >= m.MaxMem || !guarded && uint64(f+104)|(m.MemSize.Load()-uint64(f+104+8)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(b, uint64(f+104)))
	if o != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	i = Fn1458(m, 1737680, c+16, 2, l0, 0, c+15)
	b = m.M
	a = m.StepsLeft
	if 18446744073709547521 <= uint64(i) {
		goto i
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint64(c)+15)))
	if r != 1 {
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn1455(m, 1737680)
	b = m.M
	a = m.StepsLeft
	if k == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn1459(m, i)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1491(m, g)
	b = m.M
	a = m.StepsLeft
	d = base.I64_extend_i32_s(k)
a:
	m.G0 = c + 48
	m.StepsLeft = a
	return d
c:
	d = -95
	goto a
d:
	d = -22
	goto a
e:
	e = j
	goto f
g:
	d = -14
	goto a
h:
	m.StepsLeft = a - 1
	Fn1491(m, g)
	b = m.M
	a = m.StepsLeft
	d = -16
	goto a
i:
	m.StepsLeft = a - 1
	Fn1491(m, g)
	b = m.M
	a = m.StepsLeft
	d = i
	goto a
b:
	*(*int64)(unsafe.Add(b, uint64(f+104))) = i
	m.StepsLeft = a - 1
	Fn1491(m, g)
	b = m.M
	a = m.StepsLeft
	d = l2
	goto a
}
func Fn1489(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	_ = b
	m.StepsLeft = a - 1
	b = Fn1490(m, l0, 2)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn1543(m *base.Module, l0 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, o, p, q int32
	var d, c, g, e, f, h int64
	_ = i
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	i = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(l0))), base.Ui32(int32(512))))
	d = m.G1
	c = d + 8
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+4)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int32)(unsafe.Add(a, uint64(c)))
	if j&251658240 == 0 {
	} else {
		if !guarded && m.MemSize.Load() < uint64(_consts[61]) {
			panic(oob{})
		}
		k = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
		if k != 0 {
		} else {
			l = 1
			*(*uint8)(unsafe.Add(a, _consts[62])) = uint8(l)
			g = 0
			m.StepsLeft = b - 1
			Fn427(m, 154400, 452, g, g)
			a = m.M
			b = m.StepsLeft
		}
	}
	n = *(*int32)(unsafe.Add(a, uint64(c)))
	*(*int32)(unsafe.Add(a, uint64(c))) = n - 511
	o = *(*int32)(unsafe.Add(a, uint64(c)))
	if o&520158976 != 0 {
	} else {
		if !guarded && uint64(d+12)|(m.MemSize.Load()-uint64(d+12+4)) >= 1<<48 {
			panic(oob{})
		}
		e = int64(*(*uint32)(unsafe.Add(a, uint64(d+12))))
		if guarded && uint64(e<<3+12018992) >= m.MaxMem || !guarded && uint64(e<<3+12018992)|(m.MemSize.Load()-uint64(e<<3+12018992+8)) >= 1<<48 {
			panic(oob{})
		}
		f = *(*int64)(unsafe.Add(a, uint64(e<<3+12018992)))
		if guarded && uint64(f+115648) >= m.MaxMem || !guarded && uint64(f+115648)|(m.MemSize.Load()-uint64(f+115648+4)) >= 1<<48 {
			panic(oob{})
		}
		p = *(*int32)(unsafe.Add(a, uint64(f+115648)))
		if p == 0 {
		} else {
			m.StepsLeft = b - 1
			Fn478(m)
			a = m.M
			b = m.StepsLeft
		}
	}
	h = d + 8
	q = *(*int32)(unsafe.Add(a, uint64(h)))
	*(*int32)(unsafe.Add(a, uint64(h))) = q - 1
	m.StepsLeft = b
	return
}
func Fn1549(m *base.Module, l0 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, j, k, l, n, o, p, q int32
	var d, c, h, e, f, i int64
	g = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(g)
	d = m.G1
	c = d + 8
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+4)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int32)(unsafe.Add(a, uint64(c)))
	if j&251658240 == g {
	} else {
		if !guarded && m.MemSize.Load() < uint64(_consts[61]) {
			panic(oob{})
		}
		k = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
		if k != 0 {
		} else {
			l = 1
			*(*uint8)(unsafe.Add(a, _consts[62])) = uint8(l)
			h = 0
			m.StepsLeft = b - 1
			Fn427(m, 154400, 452, h, h)
			a = m.M
			b = m.StepsLeft
		}
	}
	n = *(*int32)(unsafe.Add(a, uint64(c)))
	*(*int32)(unsafe.Add(a, uint64(c))) = n - 511
	o = *(*int32)(unsafe.Add(a, uint64(c)))
	if o&520158976 != 0 {
	} else {
		if !guarded && uint64(d+12)|(m.MemSize.Load()-uint64(d+12+4)) >= 1<<48 {
			panic(oob{})
		}
		e = int64(*(*uint32)(unsafe.Add(a, uint64(d+12))))
		if guarded && uint64(e<<3+12018992) >= m.MaxMem || !guarded && uint64(e<<3+12018992)|(m.MemSize.Load()-uint64(e<<3+12018992+8)) >= 1<<48 {
			panic(oob{})
		}
		f = *(*int64)(unsafe.Add(a, uint64(e<<3+12018992)))
		if guarded && uint64(f+115648) >= m.MaxMem || !guarded && uint64(f+115648)|(m.MemSize.Load()-uint64(f+115648+4)) >= 1<<48 {
			panic(oob{})
		}
		p = *(*int32)(unsafe.Add(a, uint64(f+115648)))
		if p == 0 {
		} else {
			m.StepsLeft = b - 1
			Fn478(m)
			a = m.M
			b = m.StepsLeft
		}
	}
	i = d + 8
	q = *(*int32)(unsafe.Add(a, uint64(i)))
	*(*int32)(unsafe.Add(a, uint64(i))) = q - 1
	m.StepsLeft = b
	return
}
func Fn1563(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f int32
	var c, g, h int64
	_, _ = e, h
	m.StepsLeft = a - 1
	Fn1532(m, 12069864)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn9215(m, 111)
	b = m.M
	a = m.StepsLeft
	if d != -1 {
		goto b
	}
a:
	h = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[63]) {
		panic(oob{})
	}
	e = int32(base.AtomicRmwAddLane(unsafe.Add(b, _consts[64]), 65535, base.Ui32(int32(1))))
	f = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[54]))))
	if f != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn1762(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
b:
	c = base.I64_extend_i32_u(d)<<3 + 2254544
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(b, uint64(c)))
	if g != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint64(c))) = 176056
	goto a
c:
	m.StepsLeft = a - 1
	Fn227(m, 12069864)
	b = m.M
	a = m.StepsLeft
	goto d
}
func Fn1565(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, o, p, c, d, g, i, j, f int64
	var q, r, s, k, l, t, u, v, h, w, x, y, z, n int32
	_, _, _ = q, r, w
	e = 0
	m.StepsLeft = a - 1
	q = Fn968(m, 11867024, 3, e)
	b = m.M
	a = m.StepsLeft
	if !guarded && m.MemSize.Load() < uint64(_consts[49]) {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, _consts[50])) = 5
	m.StepsLeft = a - 1
	Fn715(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn10073(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	r = Fn968(m, 11867144, e, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn990(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn10164(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1568(m, 163515, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1598(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1615(m, 4, e)
	b = m.M
	a = m.StepsLeft
	m.G2 = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[65]) {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(b, _consts[66]))
	if o == e {
		d = e
	} else {
		p = *(*int64)(unsafe.Add(b, _consts[67]))
		s = *(*int32)(unsafe.Add(b, _consts[50]))
		if 3 < uint32(s) {
			k = 2336
		} else {
			k = 3520
		}
		m.StepsLeft = a - 1
		c = Fn3508(m, p, k, 64)
		b = m.M
		a = m.StepsLeft
		if c == 0 {
			d = -12
		} else {
			if 18446744073709547520 < uint64(c) {
				d = c
			} else {
				if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
					panic(oob{})
				}
				*(*int64)(unsafe.Add(b, uint64(c))) = 864
				l = 1
				if !guarded && uint64(c+40)|(m.MemSize.Load()-uint64(c+40+4)) >= 1<<48 {
					panic(oob{})
				}
				*(*int32)(unsafe.Add(b, uint64(c+40))) = l
				*(*int64)(unsafe.Add(b, uint64(c+32))) = 0
				*(*int64)(unsafe.Add(b, uint64(c+24))) = 867
				*(*int32)(unsafe.Add(b, uint64(c+16))) = 0
				if !guarded && uint64(c+48)|(m.MemSize.Load()-uint64(c+48+8)) >= 1<<48 {
					panic(oob{})
				}
				*(*int64)(unsafe.Add(b, uint64(c+48))) = 11867184
				t = int32(*(*uint8)(unsafe.Add(b, uint64(c+44))))
				if t == l {
					m.StepsLeft = a - 1
					u = Fn964(m, 11867184, c)
					b = m.M
					a = m.StepsLeft
					h = u
				} else {
					m.StepsLeft = a - 1
					v = Fn961(m, 11867184, c)
					b = m.M
					a = m.StepsLeft
					h = v
				}
				if h == 0 {
					d = c
				} else {
					m.StepsLeft = a - 1
					Fn3483(m, c)
					b = m.M
					a = m.StepsLeft
					d = base.I64_extend_i32_s(h)
				}
			}
		}
	}
	g = 0
	m.StepsLeft = a - 1
	w = Fn963(m, 11867184, g, g)
	b = m.M
	a = m.StepsLeft
	if d == g {
	} else {
		if 18446744073709547520 < uint64(d) {
		} else {
			if guarded && uint64(d+48) >= m.MaxMem || !guarded && uint64(d+48)|(m.MemSize.Load()-uint64(d+48+8)) >= 1<<48 {
				panic(oob{})
			}
			i = *(*int64)(unsafe.Add(b, uint64(d+48)))
			if guarded && uint64(d+44) >= m.MaxMem || !guarded && uint64(d+44)|(m.MemSize.Load()-uint64(d+44+1)) >= 1<<48 {
				panic(oob{})
			}
			x = int32(*(*uint8)(unsafe.Add(b, uint64(d+44))))
			if x == 1 {
				m.StepsLeft = a - 1
				y = Fn966(m, i, d)
				b = m.M
				a = m.StepsLeft
				n = y
			} else {
				m.StepsLeft = a - 1
				z = Fn962(m, i, d)
				b = m.M
				a = m.StepsLeft
				n = z
			}
			if n != 0 {
				j = 0
				m.StepsLeft = a - 1
				Fn427(m, 163467, 513, j, j)
				b = m.M
				a = m.StepsLeft
			} else {
			}
			if d == 11867080 {
				f = 0
				if !guarded && m.MemSize.Load() < uint64(_consts[68]) {
					panic(oob{})
				}
				*(*int64)(unsafe.Add(b, _consts[69])) = f
				*(*int64)(unsafe.Add(b, _consts[70])) = f
				*(*int64)(unsafe.Add(b, _consts[71])) = f
				*(*int64)(unsafe.Add(b, _consts[72])) = f
				*(*int64)(unsafe.Add(b, _consts[73])) = f
				*(*int64)(unsafe.Add(b, _consts[74])) = f
				*(*int64)(unsafe.Add(b, _consts[75])) = f
				*(*int64)(unsafe.Add(b, _consts[76])) = f
			} else {
				m.StepsLeft = a - 1
				Fn3483(m, d)
				b = m.M
				a = m.StepsLeft
			}
		}
	}
	m.StepsLeft = a - 1
	Fn258(m, 0)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1592(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn1590(m, 0, -1, 0, l0, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn1596(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	a = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[77]) {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, _consts[78])) = uint8(a)
	return 1
}
func Fn1614(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn16370(m, 1738672, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn1619(m *base.Module) {
	var a int32
	_ = a
	if !guarded && m.MemSize.Load() < uint64(_consts[79]) {
		panic(oob{})
	}
	a = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(m.M, _consts[80])), base.Ui32(int32(1))))
	return
}
func Fn1623(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+168) >= m.MaxMem || !guarded && uint64(l0+168)|(m.MemSize.Load()-uint64(l0+168+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+168)))
	return a
}
func Fn1633(m *base.Module) int32 {
	b := m.M
	var c, d, e int32
	var a int64
	if !guarded && m.MemSize.Load() < uint64(_consts[31]) {
		panic(oob{})
	}
	c = *(*int32)(unsafe.Add(b, _consts[32]))
	a = m.G1
	if guarded && uint64(a+12) >= m.MaxMem || !guarded && uint64(a+12)|(m.MemSize.Load()-uint64(a+12+4)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int32)(unsafe.Add(b, uint64(a+12)))
	if !guarded && m.MemSize.Load() < uint64(_consts[81]) {
		panic(oob{})
	}
	e = int32(*(*uint8)(unsafe.Add(b, _consts[79])))
	return base.B2i32(c == d) & e
}
func Fn1640(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b int64
	if guarded && uint64(l0-8) >= m.MaxMem || !guarded && uint64(l0-8)|(m.MemSize.Load()-uint64(l0-8+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(c, uint64(l0-8)))
	if b == 0 {
	} else {
		m.StepsLeft = a - 1
		Fn1059(m, b)
		c = m.M
		a = m.StepsLeft
	}
	m.StepsLeft = a
	return
}
func Fn1654(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+24) >= m.MaxMem || !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+4)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, uint64(l0+24)))
	return a
}
func Fn1677(m *base.Module, l0 int32, l1 int64) int32 {
	return 2
}
func Fn1707(m *base.Module, l0 int64, l1 int32) int32 {
	return 0
}
func Fn1723(m *base.Module) int32 {
	return 1
}
func Fn1726(m *base.Module, l0 int64) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var e, j, l, h, a, d, n, f, i, g int64
	var k, o int32
	_ = o
	e = l0 + 16
	j = l0 + 24
	m.StepsLeft = c - 1
	l = Fn1533(m, j)
	b = m.M
	c = m.StepsLeft
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+4)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int32)(unsafe.Add(b, uint64(e)))
	if k != -1 {
		*(*int32)(unsafe.Add(b, uint64(e))) = k + 1
	} else {
	}
	h = l0 + 32
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(h)))
	if a != h {
		d = 8
		if guarded && uint64(a-d) >= m.MaxMem || !guarded && uint64(a-d)|(m.MemSize.Load()-uint64(a-d+8)) >= 1<<48 {
			panic(oob{})
		}
		n = *(*int64)(unsafe.Add(b, uint64(a-d)))
		m.StepsLeft = c - 1
		o = Fn1058(m, n, 3, 0)
		b = m.M
		c = m.StepsLeft
		if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
			panic(oob{})
		}
		f = *(*int64)(unsafe.Add(b, uint64(a)))
		i = a + d
		if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
			panic(oob{})
		}
		g = *(*int64)(unsafe.Add(b, uint64(i)))
		if guarded && uint64(f+d) >= m.MaxMem || !guarded && uint64(f+d)|(m.MemSize.Load()-uint64(f+d+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(b, uint64(f+d))) = g
		if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(b, uint64(g))) = f
		*(*int64)(unsafe.Add(b, uint64(a))) = a
		*(*int64)(unsafe.Add(b, uint64(i))) = a
	} else {
	}
	m.StepsLeft = c - 1
	Fn1536(m, j, l)
	b = m.M
	c = m.StepsLeft
	m.StepsLeft = c
	return
}
func Fn1767(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	if guarded && uint64(l0-8) >= m.MaxMem || !guarded && uint64(l0-8)|(m.MemSize.Load()-uint64(l0-8+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l0-8)))
	m.StepsLeft = a - 1
	Fn1766(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn1768(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn1759(m, l0, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn1770(m *base.Module) int64 {
	b := m.M
	var a int64
	if !guarded && m.MemSize.Load() < uint64(_consts[82]) {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, _consts[83]))
	return (a + 7) & -4
}
func Fn1786(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	_ = b
	m.StepsLeft = a - 1
	b = Fn1809(m, 0)
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1788(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn1790(m)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn1817(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.M
	if !guarded && m.MemSize.Load() < uint64(_consts[84]) {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = 1
	return 0
}
func Fn1849(m *base.Module, l0 int64) int32 {
	return 1
}
func Fn1878(m *base.Module, l0 int64) int64 {
	return l0
}
func Fn1879(m *base.Module, l0 int64) int64 {
	var a int64
	a = base.I64_div_u_s(l0, int64(10000000))
	return a
}
func Fn1880(m *base.Module, l0 int64) int64 {
	return l0 * 10
}
func Fn1895(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn1896(m, l0, l1, 1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn1899(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn1896(m, l0, l1, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn1900(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	_ = b
	m.StepsLeft = a - 1
	b = Fn1896(m, l0, l1, 2)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn1919(m *base.Module, l0 int64) int32 {
	e := m.M
	var b, f, g, c, d, a int32
	b = -22
	if l0 == 0 {
		a = b
		goto a
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	f = int32(*(*uint8)(unsafe.Add(e, uint64(l0))))
	switch f - 48 {
	case 0, 20, 22, 30, 52, 54, 62:
		goto c
	case 1, 21, 36, 41, 53, 68, 73:
		d = 1
		goto b
	default:
		a = b
	case 31, 63:
		goto d
	}
a:
	return base.B2i32(a == 0)
b:
	if !guarded && m.MemSize.Load() < uint64(_consts[86]) {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(e, _consts[87])) = uint8(d)
	a = 0
	goto a
d:
	if !guarded && uint64(l0+1)|(m.MemSize.Load()-uint64(l0+1+1)) >= 1<<48 {
		panic(oob{})
	}
	g = int32(*(*uint8)(unsafe.Add(e, uint64(l0+1))))
	c = base.I32_rotl(g-70, int32(29))
	if 5 < uint32(c) {
		a = b
		goto a
	}
	if int32(base.Ui32(int32(51))>>(uint(c)%32))&1 == 0 {
		a = b
		goto a
	}
	d = base.I32_wrap_i64(int64(base.Ui64(int64(1099511628032)) >> (uint(base.I64_extend_i32_u(c<<3)) % 64)))
	goto b
c:
	d = 0
	goto b
}
func Fn1947(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn1920(m)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn1950(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	var d int32
	_ = d
	if guarded && uint64(l0+40) >= m.MaxMem || !guarded && uint64(l0+40)|(m.MemSize.Load()-uint64(l0+40+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l0+40)))
	m.StepsLeft = a - 1
	d = Fn1058(m, c, 3, 0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn1951(m *base.Module, l0 int64) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, c, j, d, f, p, q, r, g, k, s, l, n, o, h int64
	var t int32
	_, _ = p, t
	e = m.G1
	if guarded && uint64(e+24) >= m.MaxMem || !guarded && uint64(e+24)|(m.MemSize.Load()-uint64(e+24+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e+24))) = 1
	i = m.G0
	c = i + -64
	m.G0 = c
	j = 9223372036854775807
	if l0 == j {
		m.StepsLeft = b - 1
		Fn1085(m)
		a = m.M
		b = m.StepsLeft
		h = j
	} else {
		d = 0
		if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+56)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(c)+48)) = d
		*(*int64)(unsafe.Add(a, uint64(c)+40)) = d
		*(*int64)(unsafe.Add(a, uint64(c)+32)) = d
		*(*int64)(unsafe.Add(a, uint64(c)+24)) = d
		*(*int64)(unsafe.Add(a, uint64(c)+16)) = d
		if l0 < d {
			*(*int64)(unsafe.Add(a, uint64(c)+8)) = l0
			*(*int64)(unsafe.Add(a, uint64(c))) = 194156
			m.StepsLeft = b - 1
			Fn1568(m, 194125, c)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn16254(m, 1026780)
			a = m.M
			b = m.StepsLeft
			f = m.G1
			if guarded && uint64(f+24) >= m.MaxMem || !guarded && uint64(f+24)|(m.MemSize.Load()-uint64(f+24+4)) >= 1<<48 {
				panic(oob{})
			}
			*(*int32)(unsafe.Add(a, uint64(f+24))) = 0
			h = d
		} else {
			p = 1165696
			if !guarded && m.MemSize.Load() < uint64(_consts[88]) {
				panic(oob{})
			}
			q = *(*int64)(unsafe.Add(a, _consts[89]))
			r = m.G1
			if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+64)) >= 1<<48 {
				panic(oob{})
			}
			*(*int64)(unsafe.Add(a, uint64(c)+56)) = r
			g = i + -48
			m.StepsLeft = b - 1
			Fn1894(m, g, 1213, 0)
			a = m.M
			b = m.StepsLeft
			k = l0 + q
			*(*int64)(unsafe.Add(a, uint64(c)+32)) = k
			m.StepsLeft = b - 1
			Fn1901(m, g)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn1085(m)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			t = Fn1905(m, g)
			a = m.M
			b = m.StepsLeft
			s = *(*int64)(unsafe.Add(a, _consts[89]))
			l = k - s
			n = 0
			if n < l {
				o = l
			} else {
				o = n
			}
			h = o
		}
	}
	m.G0 = c - -64
	m.StepsLeft = b
	return h
}
func Fn1956(m *base.Module, l0 int64, l1 int64, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var k, b, l, d, g, h, n, o, e, p int64
	var i, j, f int32
	k = m.G0
	b = k - 96
	m.G0 = b
	if l0 != 0 {
		base.MemoryFill64(m, b+8, int32(0), int64(88))
		if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
			panic(oob{})
		}
		l = *(*int64)(unsafe.Add(c, uint64(l0)))
		if l != 0 {
			g = b + 8
			m.StepsLeft = a - 1
			Fn1937(m, g, 1, l2)
			c = m.M
			a = m.StepsLeft
			h = *(*int64)(unsafe.Add(c, uint64(l0)))
			if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+80)) >= 1<<48 {
				panic(oob{})
			}
			*(*int64)(unsafe.Add(c, uint64(b)+72)) = h
			m.StepsLeft = a - 1
			n = Fn1918(m, h, l1)
			c = m.M
			a = m.StepsLeft
			*(*int64)(unsafe.Add(c, uint64(b)+48)) = n
			m.StepsLeft = a - 1
			Fn1936(m, g, l2)
			c = m.M
			a = m.StepsLeft
			if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+96)) >= 1<<48 {
				panic(oob{})
			}
			o = *(*int64)(unsafe.Add(c, uint64(b)+88))
			if o != 0 {
				m.StepsLeft = a - 1
				Fn1085(m)
				c = m.M
				a = m.StepsLeft
			} else {
			}
			m.StepsLeft = a - 1
			Fn1930(m, b+8)
			c = m.M
			a = m.StepsLeft
			e = m.G1
			i = 0
			if guarded && uint64(e+24) >= m.MaxMem || !guarded && uint64(e+24)|(m.MemSize.Load()-uint64(e+24+4)) >= 1<<48 {
				panic(oob{})
			}
			*(*int32)(unsafe.Add(c, uint64(e+24))) = i
			p = *(*int64)(unsafe.Add(c, uint64(b)+88))
			if p == 0 {
				j = i
			} else {
				j = -4
			}
			f = j
		} else {
			d = m.G1
			if guarded && uint64(d+24) >= m.MaxMem || !guarded && uint64(d+24)|(m.MemSize.Load()-uint64(d+24+4)) >= 1<<48 {
				panic(oob{})
			}
			*(*int32)(unsafe.Add(c, uint64(d+24))) = 0
			f = 0
		}
	} else {
		m.StepsLeft = a - 1
		Fn1085(m)
		c = m.M
		a = m.StepsLeft
		f = -4
	}
	m.G0 = b + 96
	m.StepsLeft = a
	return f
}
func Fn1957(m *base.Module, l0 int64, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, i, b, j, d, g, h, k, l, e int64
	f = 0
	i = m.G0
	b = i - 96
	m.G0 = b
	if l0 != f {
		base.MemoryFill64(m, b+8, int32(0), int64(88))
		if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
			panic(oob{})
		}
		j = *(*int64)(unsafe.Add(c, uint64(l0)))
		if j != 0 {
			g = b + 8
			m.StepsLeft = a - 1
			Fn1937(m, g, 1, l1)
			c = m.M
			a = m.StepsLeft
			h = *(*int64)(unsafe.Add(c, uint64(l0)))
			if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+80)) >= 1<<48 {
				panic(oob{})
			}
			*(*int64)(unsafe.Add(c, uint64(b)+72)) = h
			m.StepsLeft = a - 1
			k = Fn1918(m, h, f)
			c = m.M
			a = m.StepsLeft
			*(*int64)(unsafe.Add(c, uint64(b)+48)) = k
			m.StepsLeft = a - 1
			Fn1936(m, g, l1)
			c = m.M
			a = m.StepsLeft
			if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+96)) >= 1<<48 {
				panic(oob{})
			}
			l = *(*int64)(unsafe.Add(c, uint64(b)+88))
			if l != 0 {
				m.StepsLeft = a - 1
				Fn1085(m)
				c = m.M
				a = m.StepsLeft
			} else {
			}
			m.StepsLeft = a - 1
			Fn1930(m, b+8)
			c = m.M
			a = m.StepsLeft
			e = m.G1
			if guarded && uint64(e+24) >= m.MaxMem || !guarded && uint64(e+24)|(m.MemSize.Load()-uint64(e+24+4)) >= 1<<48 {
				panic(oob{})
			}
			*(*int32)(unsafe.Add(c, uint64(e+24))) = 0
		} else {
			d = m.G1
			if guarded && uint64(d+24) >= m.MaxMem || !guarded && uint64(d+24)|(m.MemSize.Load()-uint64(d+24+4)) >= 1<<48 {
				panic(oob{})
			}
			*(*int32)(unsafe.Add(c, uint64(d+24))) = 0
		}
	} else {
		m.StepsLeft = a - 1
		Fn1085(m)
		c = m.M
		a = m.StepsLeft
	}
	m.G0 = b + 96
	m.StepsLeft = a
	return
}
func Fn1981(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c int64
	_ = f
	d = 2201912
	e = 12071384
	m.StepsLeft = a - 1
	Fn1488(m, e)
	b = m.M
	a = m.StepsLeft
	f = 2265272
	if !guarded && m.MemSize.Load() < uint64(_consts[90]) {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, _consts[91]))
	*(*int64)(unsafe.Add(b, _consts[91])) = d
	*(*int64)(unsafe.Add(b, _consts[92])) = c
	*(*int64)(unsafe.Add(b, _consts[93])) = 2265264
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(c))) = d
	m.StepsLeft = a - 1
	Fn1491(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn2014(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn508(m, l1, l2, l0, 1232)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn2015(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn507(m, l1, l2, l0, 1233)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn2018(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn508(m, l1, l2, l0, 1237)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn2019(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn507(m, l1, l2, l0, 1238)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn2022(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn508(m, l1, l2, l0, 1242)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn2023(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn507(m, l1, l2, l0, 1243)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn2029(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if !guarded && m.MemSize.Load() < uint64(_consts[88]) {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, _consts[89]))
	return a
}
func Fn2031(m *base.Module, l0 int64) int64 {
	var a int64
	a = base.I64_div_u_s(l0, int64(100))
	return a
}
func Fn2033(m *base.Module, l0 int64) int64 {
	return l0 * 10 & 4294967294
}
func Fn2048(m *base.Module, l0 int32, l1 int64) int32 {
	return -22
}
func Fn2051(m *base.Module, l0 int64) int32 {
	return -95
}
func Fn2055(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+248) >= m.MaxMem || !guarded && uint64(l0+248)|(m.MemSize.Load()-uint64(l0+248+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+248)))
	return a - l1
}
func Fn2058(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b int64
	var d, e int32
	b = m.G3
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+4)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int32)(unsafe.Add(c, uint64(b)))
	if d == 0 {
		goto a
	}
	e = m.G2
	if e == 1 {
		goto b
	}
	if d&67108864 == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn222(m, 67108864)
	c = m.M
	a = m.StepsLeft
a:
	m.StepsLeft = a
	return
b:
	m.G2 = 0
	m.StepsLeft = a - 1
	Fn166(m)
	c = m.M
	a = m.StepsLeft
	goto a
}
func Fn2060(m *base.Module) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn1965(m, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn2062(m *base.Module) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn1965(m, 1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn2096(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn1963(m, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn2097(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn1965(m, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn2098(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn1989(m, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn2104(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+264) >= m.MaxMem || !guarded && uint64(l0+264)|(m.MemSize.Load()-uint64(l0+264+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+264)))
	return a - l1
}
func Fn2105(m *base.Module, l0 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, h, f, B, C, s, c, D, t, i, E, F, u, o, p int64
	var G, d, H, q, j, k, I, v, J, r, K int64
	var w, x, y, L, N, O, z, P, Q, R, g, S, T, U, e, A int32
	l = l0 + 224
	n = l0 + 272
	if guarded {
		if uint64(l0)+272 >= m.MaxMem {
			panic(oob{})
		}
	}
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(n)))
	f = h + 16
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+4)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int32)(unsafe.Add(a, uint64(f)))
	if w&1 != 0 {
		goto d
	}
	y = w
e:
	if !guarded && uint64(l0+280)|(m.MemSize.Load()-uint64(l0+280+1)) >= 1<<48 {
		panic(oob{})
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint64(l0+280))))
	if L != 0 {
		goto b
	}
	if !guarded && uint64(h+32)|(m.MemSize.Load()-uint64(h+32+8)) >= 1<<48 {
		panic(oob{})
	}
	B = *(*int64)(unsafe.Add(a, uint64(h+32)))
	if B == l {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint64(f)))
	if N != y {
		goto c
	}
	C = *(*int64)(unsafe.Add(a, uint64(n)))
	if h != C {
		goto c
	}
	A = 0
f:
	m.StepsLeft = b
	return A
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = l0 + 272
	c = *(*int64)(unsafe.Add(a, uint64(s)))
	if c != 2200832 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn167(m)
	a = m.M
	b = m.StepsLeft
	goto b
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn167(m)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint64(f)))
	if x&1 != 0 {
		goto d
	}
	y = x
	goto e
i:
	if guarded && uint64(i+32) >= m.MaxMem || !guarded && uint64(i+32)|(m.MemSize.Load()-uint64(i+32+8)) >= 1<<48 {
		panic(oob{})
	}
	F = *(*int64)(unsafe.Add(a, uint64(i+32)))
	if l == F {
		goto j
	}
	u = l0 + 280
	O = int32(*(*uint8)(unsafe.Add(a, uint64(u))))
	if O != 1 {
		goto k
	}
	o = m.G1
	if guarded && uint64(o+12) >= m.MaxMem || !guarded && uint64(o+12)|(m.MemSize.Load()-uint64(o+12+4)) >= 1<<48 {
		panic(oob{})
	}
	p = int64(*(*uint32)(unsafe.Add(a, uint64(o+12))))
	if guarded && uint64(p<<3+12018992) >= m.MaxMem || !guarded && uint64(p<<3+12018992)|(m.MemSize.Load()-uint64(p<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	G = *(*int64)(unsafe.Add(a, uint64(p<<3+12018992)))
	d = *(*int64)(unsafe.Add(a, uint64(c)))
	z = 0
	*(*uint8)(unsafe.Add(a, uint64(u))) = uint8(z)
	if guarded && uint64(l0+248) >= m.MaxMem || !guarded && uint64(l0+248)|(m.MemSize.Load()-uint64(l0+248+8)) >= 1<<48 {
		panic(oob{})
	}
	H = *(*int64)(unsafe.Add(a, uint64(l0+248)))
	m.StepsLeft = b - 1
	P = Fn16374(m, l, c+40)
	a = m.M
	b = m.StepsLeft
	if P == z {
		goto l
	}
m:
	g = 1
	if H != 0 {
		e = g
		goto a
	}
	if !guarded && uint64(c+48)|(m.MemSize.Load()-uint64(c+48+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, uint64(c+48)))
	if k == 0 {
		goto n
	}
	if guarded && uint64(k+40) >= m.MaxMem || !guarded && uint64(k+40)|(m.MemSize.Load()-uint64(k+40+8)) >= 1<<48 {
		panic(oob{})
	}
	I = *(*int64)(unsafe.Add(a, uint64(k+40)))
	v = I
o:
	*(*int64)(unsafe.Add(a, uint64(c+24))) = v
	if G+105152 != d {
		e = g
		goto a
	}
	if guarded && uint64(d+48) >= m.MaxMem || !guarded && uint64(d+48)|(m.MemSize.Load()-uint64(d+48+8)) >= 1<<48 {
		panic(oob{})
	}
	J = *(*int64)(unsafe.Add(a, uint64(d+48)))
	if l != J {
		e = g
		goto a
	}
	if !guarded && uint64(l0+284)|(m.MemSize.Load()-uint64(l0+284+1)) >= 1<<48 {
		panic(oob{})
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint64(l0+284))))
	if S != 0 {
		e = g
		goto a
	}
	if guarded && uint64(d+17) >= m.MaxMem || !guarded && uint64(d+17)|(m.MemSize.Load()-uint64(d+17+1)) >= 1<<48 {
		panic(oob{})
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint64(d+17))))
	if T == 1 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1926(m, d)
	a = m.M
	b = m.StepsLeft
	e = g
a:
	r = *(*int64)(unsafe.Add(a, uint64(l0+272)))
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+8)) >= 1<<48 {
		panic(oob{})
	}
	K = *(*int64)(unsafe.Add(a, uint64(r)))
	m.StepsLeft = b - 1
	Fn1536(m, K, t)
	a = m.M
	b = m.StepsLeft
	A = e
	goto f
g:
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	D = *(*int64)(unsafe.Add(a, uint64(c)))
	m.StepsLeft = b - 1
	t = Fn1533(m, D)
	a = m.M
	b = m.StepsLeft
	i = *(*int64)(unsafe.Add(a, uint64(s)))
	if c == i {
		goto i
	}
	E = *(*int64)(unsafe.Add(a, uint64(c)))
	m.StepsLeft = b - 1
	Fn1536(m, E, t)
	a = m.M
	b = m.StepsLeft
	goto h
j:
	e = -1
	goto a
k:
	e = 0
	goto a
l:
	q = 8
	j = d + q
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+4)) >= 1<<48 {
		panic(oob{})
	}
	Q = *(*int32)(unsafe.Add(a, uint64(j)))
	if !guarded && uint64(c+q)|(m.MemSize.Load()-uint64(c+q+4)) >= 1<<48 {
		panic(oob{})
	}
	R = *(*int32)(unsafe.Add(a, uint64(c+q)))
	*(*int32)(unsafe.Add(a, uint64(j))) = Q & base.I32_rotl(int32(-2), R)
	goto m
n:
	v = 9223372036854775807
	goto o
p:
	U = 1
	*(*uint8)(unsafe.Add(a, uint64(d+18))) = uint8(U)
	e = g
	goto a
}
func Fn2108(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn1964(m)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn2112(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	var g, h int64
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if !guarded && m.MemSize.Load() < uint64(_consts[94]) {
			panic(oob{})
		}
		c = *(*int32)(unsafe.Add(b, _consts[95]))
		if c&1 != 0 {
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				m.StepsLeft = a - 1
				Fn167(m)
				b = m.M
				a = m.StepsLeft
				d = *(*int32)(unsafe.Add(b, _consts[95]))
				if d&1 != 0 {
					continue
				}
				break
				break
			}
			e = d
		} else {
			e = c
		}
		if !guarded && m.MemSize.Load() < uint64(_consts[96]) {
			panic(oob{})
		}
		g = *(*int64)(unsafe.Add(b, _consts[97]))
		if !guarded && m.MemSize.Load() < uint64(_consts[98]) {
			panic(oob{})
		}
		h = int64(*(*uint32)(unsafe.Add(b, _consts[99])))
		if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+16)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(b, uint64(l1)+8)) = h
		*(*int64)(unsafe.Add(b, uint64(l1))) = g
		f = *(*int32)(unsafe.Add(b, _consts[95]))
		if f != e {
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return 0
}
func Fn2115(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn1965(m, 1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn2117(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn1965(m, 2)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn2133(m *base.Module, l0 int32, l1 int64) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	b := m.M
	var p, a, f, g, q, e, c, h, i, r, s, j, t, u, k, l int64
	var n, v, w, x int64
	var y, o int32
	p = m.G0
	a = p - 32
	m.G0 = a
	f = m.G1
	if guarded && uint64(f+1608) >= m.MaxMem || !guarded && uint64(f+1608)|(m.MemSize.Load()-uint64(f+1608+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(b, uint64(f+1608)))
	if guarded && uint64(g+384) >= m.MaxMem || !guarded && uint64(g+384)|(m.MemSize.Load()-uint64(g+384+8)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(b, uint64(g+384)))
	m.StepsLeft = d - 1
	e = Fn848(m, q, 1)
	b = m.M
	d = m.StepsLeft
	if e == 0 {
		o = -22
	} else {
		if guarded && uint64(e+1608) >= m.MaxMem || !guarded && uint64(e+1608)|(m.MemSize.Load()-uint64(e+1608+8)) >= 1<<48 {
			panic(oob{})
		}
		c = *(*int64)(unsafe.Add(b, uint64(e+1608)))
		if guarded && uint64(c+368) >= m.MaxMem || !guarded && uint64(c+368)|(m.MemSize.Load()-uint64(c+368+4)) >= 1<<48 {
			panic(oob{})
		}
		y = *(*int32)(unsafe.Add(b, uint64(c+368)))
		if y == 0 {
			h = 0
			if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+24)) >= 1<<48 {
				panic(oob{})
			}
			*(*int64)(unsafe.Add(b, uint64(a)+16)) = h
			*(*int64)(unsafe.Add(b, uint64(a)+8)) = h
			*(*int64)(unsafe.Add(b, uint64(a))) = h
			m.StepsLeft = d - 1
			Fn1286(m, e, a)
			b = m.M
			d = m.StepsLeft
			i = *(*int64)(unsafe.Add(b, uint64(a)+8))
			r = *(*int64)(unsafe.Add(b, uint64(a)))
			s = *(*int64)(unsafe.Add(b, uint64(a)+16))
			k = i
			l = i + r
			n = s
		} else {
			if guarded && uint64(c+272) >= m.MaxMem || !guarded && uint64(c+272)|(m.MemSize.Load()-uint64(c+272+8)) >= 1<<48 {
				panic(oob{})
			}
			j = *(*int64)(unsafe.Add(b, uint64(c+272)))
			t = *(*int64)(unsafe.Add(b, uint64(c+280)))
			u = *(*int64)(unsafe.Add(b, uint64(c+288)))
			k = j
			l = j + t
			n = u
		}
		if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+24)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(b, uint64(a)+16)) = n
		*(*int64)(unsafe.Add(b, uint64(a)+8)) = k
		*(*int64)(unsafe.Add(b, uint64(a))) = l
		if guarded && uint64(a+base.I64_extend_i32_u(int32(2))<<3) >= m.MaxMem || !guarded && uint64(a+base.I64_extend_i32_u(int32(2))<<3)|(m.MemSize.Load()-uint64(a+base.I64_extend_i32_u(int32(2))<<3+8)) >= 1<<48 {
			panic(oob{})
		}
		v = *(*int64)(unsafe.Add(b, uint64(a+base.I64_extend_i32_u(int32(2))<<3)))
		m.StepsLeft = d - 1
		Fn1873(m, a, v)
		b = m.M
		d = m.StepsLeft
		w = *(*int64)(unsafe.Add(b, uint64(a)+8))
		if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+16)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(b, uint64(l1)+8)) = w
		x = *(*int64)(unsafe.Add(b, uint64(a)))
		*(*int64)(unsafe.Add(b, uint64(l1))) = x
		o = 0
	}
	m.G0 = a + 32
	m.StepsLeft = d
	return o
}
func Fn2134(m *base.Module, l0 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, h, d, w, k, x, y, i, o, z, e, j, p int64
	var l, q, r, s, t, n, u, v int32
	f = l0 + 36
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(f))) = -6
	l = *(*int32)(unsafe.Add(a, uint64(f)))
	q = 3
	if l&q == q {
		goto a
	}
	r = l & 4
	s = l >> 3
	if s == -1 {
		goto d
	}
	m.StepsLeft = b - 1
	c = Fn842(m, s^-1)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto a
	}
	if r == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	h = Fn848(m, c, 0)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto a
	}
	d = 1608
	if guarded && uint64(h+d) >= m.MaxMem || !guarded && uint64(h+d)|(m.MemSize.Load()-uint64(h+d+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, uint64(h+d)))
	k = m.G1
	if guarded && uint64(k+d) >= m.MaxMem || !guarded && uint64(k+d)|(m.MemSize.Load()-uint64(k+d+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, uint64(k+d)))
	if w != x {
		goto a
	}
	e = c
b:
	if !guarded && uint64(l0+56)|(m.MemSize.Load()-uint64(l0+56+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+56))) = 198160
	j = l0 + 272
	if !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(j))) = j
	if !guarded && uint64(l0+280)|(m.MemSize.Load()-uint64(l0+280+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+280))) = j
	p = l0 + 224
	*(*int64)(unsafe.Add(a, uint64(p))) = p
	t = 1
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+4)) >= 1<<48 {
		panic(oob{})
	}
	n = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(e))), base.Ui32(t)))
	if n == 0 {
		goto f
	}
	if 0 <= n+1|n {
		goto g
	}
	u = t
h:
	m.StepsLeft = b - 1
	Fn8760(m, e, u)
	a = m.M
	b = m.StepsLeft
g:
	*(*int64)(unsafe.Add(a, uint64(l0+264))) = e
	v = 0
i:
	m.StepsLeft = b
	return v
a:
	v = -22
	goto i
e:
	if guarded && uint64(c+56) >= m.MaxMem || !guarded && uint64(c+56)|(m.MemSize.Load()-uint64(c+56+8)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int64)(unsafe.Add(a, uint64(c+56)))
	if z == 0 {
		goto a
	}
	e = c
	goto b
c:
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(a, uint64(i)))
	if o != 0 {
		e = o
		goto b
	}
	goto a
j:
	if guarded && uint64(g+1608) >= m.MaxMem || !guarded && uint64(g+1608)|(m.MemSize.Load()-uint64(g+1608+8)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(a, uint64(g+1608)))
	i = y + 384
	goto c
d:
	g = m.G1
	if r == 0 {
		goto j
	}
	i = g + 1200
	goto c
f:
	u = 2
	goto h
}
func Fn2138(m *base.Module, l0 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, h, d, w, k, x, y, i, o, z, e, j, p int64
	var l, q, r, s, t, n, u, v int32
	f = l0 + 36
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(f))) = -2
	l = *(*int32)(unsafe.Add(a, uint64(f)))
	q = 3
	if l&q == q {
		goto a
	}
	r = l & 4
	s = l >> 3
	if s == -1 {
		goto d
	}
	m.StepsLeft = b - 1
	c = Fn842(m, s^-1)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto a
	}
	if r == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	h = Fn848(m, c, 0)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto a
	}
	d = 1608
	if guarded && uint64(h+d) >= m.MaxMem || !guarded && uint64(h+d)|(m.MemSize.Load()-uint64(h+d+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, uint64(h+d)))
	k = m.G1
	if guarded && uint64(k+d) >= m.MaxMem || !guarded && uint64(k+d)|(m.MemSize.Load()-uint64(k+d+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, uint64(k+d)))
	if w != x {
		goto a
	}
	e = c
b:
	if !guarded && uint64(l0+56)|(m.MemSize.Load()-uint64(l0+56+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+56))) = 198160
	j = l0 + 272
	if !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(j))) = j
	if !guarded && uint64(l0+280)|(m.MemSize.Load()-uint64(l0+280+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+280))) = j
	p = l0 + 224
	*(*int64)(unsafe.Add(a, uint64(p))) = p
	t = 1
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+4)) >= 1<<48 {
		panic(oob{})
	}
	n = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(e))), base.Ui32(t)))
	if n == 0 {
		goto f
	}
	if 0 <= n+1|n {
		goto g
	}
	u = t
h:
	m.StepsLeft = b - 1
	Fn8760(m, e, u)
	a = m.M
	b = m.StepsLeft
g:
	*(*int64)(unsafe.Add(a, uint64(l0+264))) = e
	v = 0
i:
	m.StepsLeft = b
	return v
a:
	v = -22
	goto i
e:
	if guarded && uint64(c+56) >= m.MaxMem || !guarded && uint64(c+56)|(m.MemSize.Load()-uint64(c+56+8)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int64)(unsafe.Add(a, uint64(c+56)))
	if z == 0 {
		goto a
	}
	e = c
	goto b
c:
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(a, uint64(i)))
	if o != 0 {
		e = o
		goto b
	}
	goto a
j:
	if guarded && uint64(g+1608) >= m.MaxMem || !guarded && uint64(g+1608)|(m.MemSize.Load()-uint64(g+1608+8)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(a, uint64(g+1608)))
	i = y + 384
	goto c
d:
	g = m.G1
	if r == 0 {
		goto j
	}
	i = g + 1200
	goto c
f:
	u = 2
	goto h
}
func Fn2174(m *base.Module) int64 {
	b := m.M
	var a int64
	if !guarded && m.MemSize.Load() < uint64(_consts[88]) {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, _consts[89]))
	return a - 4294937296
}
func Fn2177(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c int64
	_ = f
	d = 2203312
	e = 12071384
	m.StepsLeft = a - 1
	Fn1488(m, e)
	b = m.M
	a = m.StepsLeft
	f = 2265272
	if !guarded && m.MemSize.Load() < uint64(_consts[90]) {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, _consts[91]))
	*(*int64)(unsafe.Add(b, _consts[91])) = d
	*(*int64)(unsafe.Add(b, _consts[100])) = c
	*(*int64)(unsafe.Add(b, _consts[101])) = 2265264
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(c))) = d
	m.StepsLeft = a - 1
	Fn1491(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn2183(m *base.Module, l0 int64) int32 {
	e := m.M
	var b, f, g, c, d, a int32
	b = -22
	if l0 == 0 {
		a = b
		goto a
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	f = int32(*(*uint8)(unsafe.Add(e, uint64(l0))))
	switch f - 48 {
	case 0, 20, 22, 30, 52, 54, 62:
		goto c
	case 1, 21, 36, 41, 53, 68, 73:
		d = 1
		goto b
	default:
		a = b
	case 31, 63:
		goto d
	}
a:
	return base.B2i32(a == 0)
b:
	if !guarded && m.MemSize.Load() < uint64(_consts[102]) {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(e, _consts[103])) = uint8(d)
	a = 0
	goto a
d:
	if !guarded && uint64(l0+1)|(m.MemSize.Load()-uint64(l0+1+1)) >= 1<<48 {
		panic(oob{})
	}
	g = int32(*(*uint8)(unsafe.Add(e, uint64(l0+1))))
	c = base.I32_rotl(g-70, int32(29))
	if 5 < uint32(c) {
		a = b
		goto a
	}
	if int32(base.Ui32(int32(51))>>(uint(c)%32))&1 == 0 {
		a = b
		goto a
	}
	d = base.I32_wrap_i64(int64(base.Ui64(int64(1099511628032)) >> (uint(base.I64_extend_i32_u(c<<3)) % 64)))
	goto b
c:
	d = 0
	goto b
}
func Fn2184(m *base.Module) int32 {
	b := m.M
	var a int64
	if !guarded && m.MemSize.Load() < uint64(_consts[104]) {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, _consts[105]))
	return base.B2i32(a != 0)
}
func Fn2200(m *base.Module, l0 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, h, i, d, s, p, t, c, j, k, l, u, n, v, o int64
	var f, w, x, y, q, r, z, A, B, C, D, E int32
	_, _, _, _, _ = t, u, v, z, C
	g = m.G1
	e = 12
	if guarded && uint64(g+e) >= m.MaxMem || !guarded && uint64(g+e)|(m.MemSize.Load()-uint64(g+e+4)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int32)(unsafe.Add(a, uint64(g+e)))
	h = m.G1
	if guarded && uint64(h+e) >= m.MaxMem || !guarded && uint64(h+e)|(m.MemSize.Load()-uint64(h+e+4)) >= 1<<48 {
		panic(oob{})
	}
	i = int64(*(*uint32)(unsafe.Add(a, uint64(h+e))))
	if guarded && uint64(i<<3+12018992) >= m.MaxMem || !guarded && uint64(i<<3+12018992)|(m.MemSize.Load()-uint64(i<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(a, uint64(i<<3+12018992)))
	if guarded && uint64(d+106552) >= m.MaxMem || !guarded && uint64(d+106552)|(m.MemSize.Load()-uint64(d+106552+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(a, uint64(d+106552)))
	if s == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1488(m, 12014504)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(base.I64_extend_i32_u(int32(uint32(f)>>6))<<3+12014488) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(int32(uint32(f)>>6))<<3+12014488)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(int32(uint32(f)>>6))<<3+12014488+8)) >= 1<<48 {
		panic(oob{})
	}
	t = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(int32(uint32(f)>>6))<<3+12014488))), base.Ui64(int64(1)<<(uint(base.I64_extend_i32_u(f))%64))))
	c = d + 106544
	m.StepsLeft = b - 1
	Fn1534(m, c)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(d+106548) >= m.MaxMem || !guarded && uint64(d+106548)|(m.MemSize.Load()-uint64(d+106548+1)) >= 1<<48 {
		panic(oob{})
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint64(d+106548))))
	if y == 0 {
		goto d
	}
	v = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+2)) >= 1<<48 {
		panic(oob{})
	}
	C = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(c)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[53]) {
		panic(oob{})
	}
	D = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[54]))))
	if D != 0 {
		goto e
	}
f:
	o = m.G3
	if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+4)) >= 1<<48 {
		panic(oob{})
	}
	E = *(*int32)(unsafe.Add(a, uint64(o)))
	if E != 0 {
		goto g
	}
	m.G2 = 1
a:
	m.StepsLeft = b - 1
	Fn1491(m, 12014504)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b
	return
c:
	if !guarded && m.MemSize.Load() < uint64(_consts[106]) {
		panic(oob{})
	}
	w = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if w != 0 {
		goto b
	}
	x = 1
	*(*uint8)(unsafe.Add(a, _consts[107])) = uint8(x)
	p = 0
	m.StepsLeft = b - 1
	Fn427(m, 199913, 1548, p, p)
	a = m.M
	b = m.StepsLeft
	goto b
d:
	j = m.G1
	if guarded && uint64(j+12) >= m.MaxMem || !guarded && uint64(j+12)|(m.MemSize.Load()-uint64(j+12+4)) >= 1<<48 {
		panic(oob{})
	}
	k = int64(*(*uint32)(unsafe.Add(a, uint64(j+12))))
	if guarded && uint64(k<<3+12018992) >= m.MaxMem || !guarded && uint64(k<<3+12018992)|(m.MemSize.Load()-uint64(k<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, uint64(k<<3+12018992)))
	if guarded && uint64(l+92517) >= m.MaxMem || !guarded && uint64(l+92517)|(m.MemSize.Load()-uint64(l+92517+1)) >= 1<<48 {
		panic(oob{})
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint64(l+92517))))
	*(*uint8)(unsafe.Add(a, uint64(d+106549))) = uint8(q)
	if q == 0 {
		goto h
	}
i:
	r = 1
	*(*uint8)(unsafe.Add(a, uint64(d+106548))) = uint8(r)
	u = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+2)) >= 1<<48 {
		panic(oob{})
	}
	z = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(c)), 65535, base.Ui32(r)))
	if !guarded && m.MemSize.Load() < uint64(_consts[53]) {
		panic(oob{})
	}
	A = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[54]))))
	if A != 0 {
		goto j
	}
k:
	n = m.G3
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+4)) >= 1<<48 {
		panic(oob{})
	}
	B = *(*int32)(unsafe.Add(a, uint64(n)))
	if B != 0 {
		goto l
	}
	m.G2 = 1
	goto a
h:
	m.StepsLeft = b - 1
	Fn2196(m, c)
	a = m.M
	b = m.StepsLeft
	goto i
j:
	m.StepsLeft = b - 1
	Fn227(m, c)
	a = m.M
	b = m.StepsLeft
	goto k
l:
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
	goto a
e:
	m.StepsLeft = b - 1
	Fn227(m, c)
	a = m.M
	b = m.StepsLeft
	goto f
g:
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn2201(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b int64
	var d, e int32
	_ = e
	b = m.G1
	if guarded && uint64(b+12) >= m.MaxMem || !guarded && uint64(b+12)|(m.MemSize.Load()-uint64(b+12+4)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int32)(unsafe.Add(c, uint64(b+12)))
	m.StepsLeft = a - 1
	e = Fn2203(m, d)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn2218(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+-64) >= m.MaxMem || !guarded && uint64(l0+-64)|(m.MemSize.Load()-uint64(l0+-64+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+-64)))
	return a
}
func Fn2270(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn2278(m *base.Module, l0 int64, l1 int64, l2 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn2279(m, l0, l1, l2, 1, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn2280(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	a = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[108]) {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, _consts[109])) = a
	return a
}
func Fn2283(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn2279(m, l3, l1, l2, 3, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn2311(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, d, e, b, f int64
	var g int32
	c = 8
	if 281474976710648 < uint64(l1) {
		b = c
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	e = Fn355(m, l0, l1, c)
	a = m.StepsLeft
	if e == d {
		f = d
		goto b
	}
	b = e
a:
	if b != 0 {
		goto c
	}
d:
	f = b
b:
	if f == 0 {
		goto e
	}
	g = -14
f:
	m.StepsLeft = a
	return g
c:
	base.MemoryFill64(m, l0+(c-b), int32(0), b)
	goto d
e:
	g = 0
	goto f
}
func Fn2336(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+24) >= m.MaxMem || !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+24)))
	return a + 136
}
func Fn2381(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	a = 1
	if !guarded && m.MemSize.Load() < uint64(_consts[110]) {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, _consts[111])) = uint8(a)
	return a
}
func Fn2382(m *base.Module, l0 int64) int32 {
	e := m.M
	var b, f, g, c, d, a int32
	b = -22
	if l0 == 0 {
		a = b
		goto a
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	f = int32(*(*uint8)(unsafe.Add(e, uint64(l0))))
	switch f - 48 {
	case 0, 20, 22, 30, 52, 54, 62:
		goto c
	case 1, 21, 36, 41, 53, 68, 73:
		d = 1
		goto b
	default:
		a = b
	case 31, 63:
		goto d
	}
a:
	return base.B2i32(a == 0)
b:
	if !guarded && m.MemSize.Load() < uint64(_consts[112]) {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(e, _consts[113])) = uint8(d)
	a = 0
	goto a
d:
	if !guarded && uint64(l0+1)|(m.MemSize.Load()-uint64(l0+1+1)) >= 1<<48 {
		panic(oob{})
	}
	g = int32(*(*uint8)(unsafe.Add(e, uint64(l0+1))))
	c = base.I32_rotl(g-70, int32(29))
	if 5 < uint32(c) {
		a = b
		goto a
	}
	if int32(base.Ui32(int32(51))>>(uint(c)%32))&1 == 0 {
		a = b
		goto a
	}
	d = base.I32_wrap_i64(int64(base.Ui64(int64(1099511628032)) >> (uint(base.I64_extend_i32_u(c<<3)) % 64)))
	goto b
c:
	d = 0
	goto b
}
func Fn2384(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	var d int32
	if !guarded && m.MemSize.Load() < uint64(_consts[114]) {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, _consts[115]))
	m.StepsLeft = a - 1
	d = Fn5873(m, c, 0, 203488)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return d
}
func Fn2385(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, k, e, f, d, l, g, h, i, n, o int64
	c = l0 - 16
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(b, uint64(c)))
	if j == 0 {
		goto a
	}
	if !guarded && uint64(c+24)|(m.MemSize.Load()-uint64(c+24+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(b, uint64(c+24)))
	if k != 0 {
		goto a
	}
	e = c + 56
	m.StepsLeft = a - 1
	f = Fn1533(m, e)
	b = m.M
	a = m.StepsLeft
	d = *(*int64)(unsafe.Add(b, uint64(c)))
	if d != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn1536(m, e, f)
	b = m.M
	a = m.StepsLeft
e:
	m.StepsLeft = a
	return
a:
	goto e
b:
	m.StepsLeft = a - 1
	Fn5788(m, d)
	b = m.M
	a = m.StepsLeft
	o = *(*int64)(unsafe.Add(b, _consts[89]))
	*(*int64)(unsafe.Add(b, uint64(g))) = o
	m.StepsLeft = a - 1
	Fn1536(m, e, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5821(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5791(m, d)
	b = m.M
	a = m.StepsLeft
	goto a
c:
	if !guarded && m.MemSize.Load() < uint64(_consts[88]) {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(b, _consts[89]))
	g = c + 8
	h = *(*int64)(unsafe.Add(b, uint64(g)))
	if l-h < 0 {
		goto b
	}
	i = h + 1
	n = *(*int64)(unsafe.Add(b, _consts[89]))
	if i-n < 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn1900(m, c+16, i)
	b = m.M
	a = m.StepsLeft
	goto d
}
func Fn2410(m *base.Module, l0 int64, l1 int64) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, H, I, J, K int32
	var d, f, g, p, h, q, i, r, L, j, s, b, k, A, e, B int64
	var N, l, C, D, t, O, w, P, n, E, F, u, Q, x, v, o int64
	var R, S, G, T, y int64
	z = 0
	d = 104
	if guarded && uint64(l0+d) >= m.MaxMem || !guarded && uint64(l0+d)|(m.MemSize.Load()-uint64(l0+d+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(a, uint64(l0+d)))
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(a, uint64(f)))
	if guarded && uint64(g+8) >= m.MaxMem || !guarded && uint64(g+8)|(m.MemSize.Load()-uint64(g+8+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, uint64(g+8)))
	if guarded && uint64(p+d) >= m.MaxMem || !guarded && uint64(p+d)|(m.MemSize.Load()-uint64(p+d+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(p+d)))
	if !guarded && uint64(g+d)|(m.MemSize.Load()-uint64(g+d+8)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(a, uint64(g+d)))
	if guarded && uint64(q+88) >= m.MaxMem || !guarded && uint64(q+88)|(m.MemSize.Load()-uint64(q+88+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(a, uint64(q+88)))
	if i != 0 {
		goto b
	}
	j = h
c:
	s = 24
	if !guarded && uint64(f+s)|(m.MemSize.Load()-uint64(f+s+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(f+s)))
	k = b + s
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, uint64(j)))
	if guarded && uint64(b+16) >= m.MaxMem || !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+1)) >= 1<<48 {
		panic(oob{})
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint64(b+16))))
	if H == 0 {
		goto d
	}
	if A != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn2366(m, k)
	a = m.M
	c = m.StepsLeft
	base.MemoryFill64(m, k, int32(0), int64(104))
	m.StepsLeft = c - 1
	P = Fn1533(m, 12014624)
	a = m.M
	c = m.StepsLeft
	n = e + 8
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+8)) >= 1<<48 {
		panic(oob{})
	}
	E = *(*int64)(unsafe.Add(a, uint64(n)))
	if !guarded && uint64(b+32)|(m.MemSize.Load()-uint64(b+32+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+32))) = z
	*(*int64)(unsafe.Add(a, uint64(b+24))) = E
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	F = *(*int64)(unsafe.Add(a, uint64(e)))
	if E != 0 {
		goto f
	}
	x = F + 696
g:
	if !guarded && uint64(b+48)|(m.MemSize.Load()-uint64(b+48+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+48))) = x
	*(*int64)(unsafe.Add(a, uint64(b+40))) = x
	m.StepsLeft = c - 1
	Fn2364(m, k)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1536(m, 12014624, P)
	a = m.M
	c = m.StepsLeft
h:
	v = *(*int64)(unsafe.Add(a, uint64(l0+104)))
	o = 24
	if guarded && uint64(v+o) >= m.MaxMem || !guarded && uint64(v+o)|(m.MemSize.Load()-uint64(v+o+8)) >= 1<<48 {
		panic(oob{})
	}
	R = *(*int64)(unsafe.Add(a, uint64(v+o)))
	m.StepsLeft = c - 1
	S = Fn2365(m, R+o)
	a = m.M
	c = m.StepsLeft
	G = S
i:
	y = G
a:
	m.StepsLeft = c
	return y
b:
	if guarded && uint64(i+156) >= m.MaxMem || !guarded && uint64(i+156)|(m.MemSize.Load()-uint64(i+156+4)) >= 1<<48 {
		panic(oob{})
	}
	r = int64(*(*int32)(unsafe.Add(a, uint64(i+156))))
	if guarded && uint64(h+r<<3+640) >= m.MaxMem || !guarded && uint64(h+r<<3+640)|(m.MemSize.Load()-uint64(h+r<<3+640+8)) >= 1<<48 {
		panic(oob{})
	}
	L = *(*int64)(unsafe.Add(a, uint64(h+r<<3+640)))
	j = L
	goto c
e:
	if !guarded && uint64(b+104)|(m.MemSize.Load()-uint64(b+104+8)) >= 1<<48 {
		panic(oob{})
	}
	T = *(*int64)(unsafe.Add(a, uint64(b+104)))
	y = T
	goto a
d:
	if A != 0 {
		goto j
	}
	base.MemoryFill64(m, k, int32(0), int64(104))
	m.StepsLeft = c - 1
	N = Fn1533(m, 12014624)
	a = m.M
	c = m.StepsLeft
	l = e + 8
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+8)) >= 1<<48 {
		panic(oob{})
	}
	C = *(*int64)(unsafe.Add(a, uint64(l)))
	if !guarded && uint64(b+32)|(m.MemSize.Load()-uint64(b+32+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+32))) = z
	*(*int64)(unsafe.Add(a, uint64(b+24))) = C
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	D = *(*int64)(unsafe.Add(a, uint64(e)))
	if C != 0 {
		goto k
	}
	w = D + 696
l:
	if !guarded && uint64(b+48)|(m.MemSize.Load()-uint64(b+48+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+48))) = w
	*(*int64)(unsafe.Add(a, uint64(b+40))) = w
	m.StepsLeft = c - 1
	Fn2364(m, k)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1536(m, 12014624, N)
	a = m.M
	c = m.StepsLeft
	K = 1
	*(*uint8)(unsafe.Add(a, uint64(b+16))) = uint8(K)
	goto h
j:
	if !guarded && m.MemSize.Load() < uint64(_consts[116]) {
		panic(oob{})
	}
	I = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if I != 0 {
		G = -22
		goto i
	}
	J = 1
	*(*uint8)(unsafe.Add(a, _consts[117])) = uint8(J)
	B = 0
	m.StepsLeft = c - 1
	Fn427(m, 201552, 5397, B, B)
	a = m.M
	c = m.StepsLeft
	y = -22
	goto a
k:
	t = *(*int64)(unsafe.Add(a, uint64(l)))
	if guarded && uint64(t+156) >= m.MaxMem || !guarded && uint64(t+156)|(m.MemSize.Load()-uint64(t+156+4)) >= 1<<48 {
		panic(oob{})
	}
	O = int64(*(*int32)(unsafe.Add(a, uint64(t+156))))
	w = D + O<<4 + 712
	goto l
f:
	u = *(*int64)(unsafe.Add(a, uint64(n)))
	if guarded && uint64(u+156) >= m.MaxMem || !guarded && uint64(u+156)|(m.MemSize.Load()-uint64(u+156+4)) >= 1<<48 {
		panic(oob{})
	}
	Q = int64(*(*int32)(unsafe.Add(a, uint64(u+156))))
	x = F + Q<<4 + 712
	goto g
}
func Fn2431(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, p, q, l int32
	var r, d, s, c, e, t, f, u, v, i, w, g, n, x, o, j int64
	var y, z, A, h int64
	k = 0
	r = m.G0
	d = r - 16
	m.G0 = d
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(a, uint64(l0)))
	m.StepsLeft = b - 1
	c = Fn2319(m, s, k)
	a = m.M
	b = m.StepsLeft
	if 18446744073709547521 <= uint64(c) {
		goto d
	}
	p = 0
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d)+15)) = uint8(p)
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, uint64(l0+24)))
	if e == 0 {
		goto e
	}
	if guarded && uint64(e+8) >= m.MaxMem || !guarded && uint64(e+8)|(m.MemSize.Load()-uint64(e+8+8)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(a, uint64(e+8)))
	if t != 0 {
		goto f
	}
	if guarded && uint64(c+296) >= m.MaxMem || !guarded && uint64(c+296)|(m.MemSize.Load()-uint64(c+296+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(a, uint64(c+296)))
	if guarded && uint64(f+96) >= m.MaxMem || !guarded && uint64(f+96)|(m.MemSize.Load()-uint64(f+96+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(a, uint64(f+96)))
	if u != 1 {
		goto g
	}
	i = 1737680
h:
	w = *(*int64)(unsafe.Add(a, uint64(l0+8)))
	m.StepsLeft = b - 1
	g = Fn1458(m, i, l1, k, w, l0, d+15)
	a = m.M
	b = m.StepsLeft
	if 18446744073709547520 < uint64(g) {
		goto i
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint64(d)+15)))
	if q != 1 {
		goto b
	}
	n = 12014600
	m.StepsLeft = b - 1
	Fn1491(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	l = Fn1455(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1488(m, n)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto j
	}
	o = base.I64_extend_i32_s(l)
k:
	m.StepsLeft = b - 1
	Fn1459(m, g)
	a = m.M
	b = m.StepsLeft
	j = o
c:
	y = *(*int64)(unsafe.Add(a, uint64(l0)))
	m.StepsLeft = b - 1
	Fn2318(m, y)
	a = m.M
	b = m.StepsLeft
	h = j
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return h
d:
	h = c
	goto a
b:
	*(*int64)(unsafe.Add(a, uint64(e+8))) = g
	A = *(*int64)(unsafe.Add(a, uint64(l0)))
	m.StepsLeft = b - 1
	Fn2318(m, A)
	a = m.M
	b = m.StepsLeft
	h = l2
	goto a
i:
	z = *(*int64)(unsafe.Add(a, uint64(l0)))
	m.StepsLeft = b - 1
	Fn2318(m, z)
	a = m.M
	b = m.StepsLeft
	h = g
	goto a
e:
	j = -19
	goto c
f:
	j = -16
	goto c
g:
	if !guarded && uint64(c+1016)|(m.MemSize.Load()-uint64(c+1016+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, uint64(c+1016)))
	i = v
	goto h
j:
	x = *(*int64)(unsafe.Add(a, uint64(l0+24)))
	if x != 0 {
		goto b
	}
	o = -19
	goto k
}
func Fn2435(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, p, c, e, q, f, r, s, i, t, g, k, u, l, j int64
	var v, w, x, h int64
	var y, z, n int32
	o = m.G0
	d = o - 16
	m.G0 = d
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, uint64(l0)))
	m.StepsLeft = b - 1
	c = Fn2319(m, p, 0)
	a = m.M
	b = m.StepsLeft
	if 18446744073709547521 <= uint64(c) {
		goto d
	}
	y = 0
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d)+15)) = uint8(y)
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, uint64(l0+24)))
	if e == 0 {
		goto e
	}
	if guarded && uint64(e+8) >= m.MaxMem || !guarded && uint64(e+8)|(m.MemSize.Load()-uint64(e+8+8)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(a, uint64(e+8)))
	if q != 0 {
		goto f
	}
	if guarded && uint64(c+296) >= m.MaxMem || !guarded && uint64(c+296)|(m.MemSize.Load()-uint64(c+296+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(a, uint64(c+296)))
	if guarded && uint64(f+96) >= m.MaxMem || !guarded && uint64(f+96)|(m.MemSize.Load()-uint64(f+96+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(a, uint64(f+96)))
	if r != 1 {
		goto g
	}
	i = 1737680
h:
	t = *(*int64)(unsafe.Add(a, uint64(l0+8)))
	m.StepsLeft = b - 1
	g = Fn1458(m, i, l1, 1, t, l0, d+15)
	a = m.M
	b = m.StepsLeft
	if 18446744073709547520 < uint64(g) {
		goto i
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint64(d)+15)))
	if z != 1 {
		goto b
	}
	k = 12014600
	m.StepsLeft = b - 1
	Fn1491(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	n = Fn1455(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1488(m, k)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto j
	}
	l = base.I64_extend_i32_s(n)
k:
	m.StepsLeft = b - 1
	Fn1459(m, g)
	a = m.M
	b = m.StepsLeft
	j = l
c:
	v = *(*int64)(unsafe.Add(a, uint64(l0)))
	m.StepsLeft = b - 1
	Fn2318(m, v)
	a = m.M
	b = m.StepsLeft
	h = j
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return h
d:
	h = c
	goto a
b:
	*(*int64)(unsafe.Add(a, uint64(e+8))) = g
	x = *(*int64)(unsafe.Add(a, uint64(l0)))
	m.StepsLeft = b - 1
	Fn2318(m, x)
	a = m.M
	b = m.StepsLeft
	h = l2
	goto a
i:
	w = *(*int64)(unsafe.Add(a, uint64(l0)))
	m.StepsLeft = b - 1
	Fn2318(m, w)
	a = m.M
	b = m.StepsLeft
	h = g
	goto a
e:
	j = -19
	goto c
f:
	j = -16
	goto c
g:
	if !guarded && uint64(c+1016)|(m.MemSize.Load()-uint64(c+1016+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(a, uint64(c+1016)))
	i = s
	goto h
j:
	u = *(*int64)(unsafe.Add(a, uint64(l0+24)))
	if u != 0 {
		goto b
	}
	l = -19
	goto k
}
func Fn2437(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, p, c, e, q, f, r, s, i, t, g, k, u, l, j int64
	var v, w, x, h int64
	var y, z, n int32
	o = m.G0
	d = o - 16
	m.G0 = d
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, uint64(l0)))
	m.StepsLeft = b - 1
	c = Fn2319(m, p, 0)
	a = m.M
	b = m.StepsLeft
	if 18446744073709547521 <= uint64(c) {
		goto d
	}
	y = 0
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d)+15)) = uint8(y)
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, uint64(l0+24)))
	if e == 0 {
		goto e
	}
	if guarded && uint64(e+8) >= m.MaxMem || !guarded && uint64(e+8)|(m.MemSize.Load()-uint64(e+8+8)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(a, uint64(e+8)))
	if q != 0 {
		goto f
	}
	if guarded && uint64(c+296) >= m.MaxMem || !guarded && uint64(c+296)|(m.MemSize.Load()-uint64(c+296+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(a, uint64(c+296)))
	if guarded && uint64(f+96) >= m.MaxMem || !guarded && uint64(f+96)|(m.MemSize.Load()-uint64(f+96+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(a, uint64(f+96)))
	if r != 1 {
		goto g
	}
	i = 1737680
h:
	t = *(*int64)(unsafe.Add(a, uint64(l0+8)))
	m.StepsLeft = b - 1
	g = Fn1458(m, i, l1, 2, t, l0, d+15)
	a = m.M
	b = m.StepsLeft
	if 18446744073709547520 < uint64(g) {
		goto i
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint64(d)+15)))
	if z != 1 {
		goto b
	}
	k = 12014600
	m.StepsLeft = b - 1
	Fn1491(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	n = Fn1455(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1488(m, k)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto j
	}
	l = base.I64_extend_i32_s(n)
k:
	m.StepsLeft = b - 1
	Fn1459(m, g)
	a = m.M
	b = m.StepsLeft
	j = l
c:
	v = *(*int64)(unsafe.Add(a, uint64(l0)))
	m.StepsLeft = b - 1
	Fn2318(m, v)
	a = m.M
	b = m.StepsLeft
	h = j
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return h
d:
	h = c
	goto a
b:
	*(*int64)(unsafe.Add(a, uint64(e+8))) = g
	x = *(*int64)(unsafe.Add(a, uint64(l0)))
	m.StepsLeft = b - 1
	Fn2318(m, x)
	a = m.M
	b = m.StepsLeft
	h = l2
	goto a
i:
	w = *(*int64)(unsafe.Add(a, uint64(l0)))
	m.StepsLeft = b - 1
	Fn2318(m, w)
	a = m.M
	b = m.StepsLeft
	h = g
	goto a
e:
	j = -19
	goto c
f:
	j = -16
	goto c
g:
	if !guarded && uint64(c+1016)|(m.MemSize.Load()-uint64(c+1016+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(a, uint64(c+1016)))
	i = s
	goto h
j:
	u = *(*int64)(unsafe.Add(a, uint64(l0+24)))
	if u != 0 {
		goto b
	}
	l = -19
	goto k
}
func Fn2450(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+320) >= m.MaxMem || !guarded && uint64(l0+320)|(m.MemSize.Load()-uint64(l0+320+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+320)))
	return a
}
func Fn2453(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.M
	var b, c int32
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int32)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+4)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int32)(unsafe.Add(a, uint64(l1)))
	return b - c
}
func Fn2457(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, o, f, w, p, x, i, y, z int32
	var q, A, d, B, j, e, g, h, c, r, k, s, C, t, l, D int64
	var u, v int64
	n = 1
	q = 0
	A = m.G0
	d = A - 16
	m.G0 = d
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	B = *(*int64)(unsafe.Add(b, uint64(l0)))
	m.StepsLeft = a - 1
	j = Fn2319(m, B, 0)
	b = m.M
	a = m.StepsLeft
	if uint64(j) < 18446744073709547521 {
		goto d
	}
	v = j
e:
	m.G0 = d + 16
	m.StepsLeft = a
	return v
d:
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(d)+12)) = 0
	m.StepsLeft = a - 1
	e = Fn2354(m, l1, n, d+12)
	b = m.M
	a = m.StepsLeft
	if uint64(e) < 18446744073709547521 {
		goto a
	}
	if e&4294967295 == 0 {
		goto a
	}
	l = base.I64_extend32_s(e)
f:
	D = *(*int64)(unsafe.Add(b, uint64(l0)))
	m.StepsLeft = a - 1
	Fn2318(m, D)
	b = m.M
	a = m.StepsLeft
	if l == 0 {
		goto g
	}
	u = l
h:
	v = u
	goto e
a:
	if !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(b, uint64(l0+8)))
	if guarded && uint64(g+48) >= m.MaxMem || !guarded && uint64(g+48)|(m.MemSize.Load()-uint64(g+48+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(b, uint64(g+48)))
	m.StepsLeft = a - 1
	c = Fn983(m, e)
	b = m.M
	a = m.StepsLeft
	o = 1
	if guarded && uint64(h+24) >= m.MaxMem || !guarded && uint64(h+24)|(m.MemSize.Load()-uint64(h+24+4)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int32)(unsafe.Add(b, uint64(h+24)))
	if f == 0 {
		k = q
		i = o
		goto b
	}
	if guarded && uint64(c+8) >= m.MaxMem || !guarded && uint64(c+8)|(m.MemSize.Load()-uint64(c+8+4)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int32)(unsafe.Add(b, uint64(c+8)))
	if f == w {
		k = q
		i = o
		goto b
	}
	if !guarded && uint64(c+16)|(m.MemSize.Load()-uint64(c+16+4)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int32)(unsafe.Add(b, uint64(c+16)))
	x = base.B2i32(f == p)
	if f == p {
		goto i
	}
	r = -13
j:
	k = r
	i = x
b:
	if c == 0 {
		goto c
	}
	s = 1
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	C = int64(base.AtomicRmwSubU64((*uint64)(unsafe.Add(b, uint64(c))), base.Ui64(s)))
	if C != s {
		goto c
	}
	m.StepsLeft = a - 1
	Fn980(m, c)
	b = m.M
	a = m.StepsLeft
c:
	if i != 0 {
		goto k
	}
	t = k
l:
	z = *(*int32)(unsafe.Add(b, uint64(d)+12))
	m.StepsLeft = a - 1
	Fn2355(m, e, z)
	b = m.M
	a = m.StepsLeft
	l = t
	goto f
i:
	r = 0
	goto j
k:
	m.StepsLeft = a - 1
	y = Fn2353(m, j, e, n)
	b = m.M
	a = m.StepsLeft
	t = base.I64_extend_i32_s(y)
	goto l
g:
	u = l2
	goto h
}
func Fn2462(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, o, f, w, p, x, j, y, z int32
	var q, A, d, B, k, e, g, h, c, r, l, s, C, t, n, D int64
	var u, v int64
	i = 0
	q = 0
	A = m.G0
	d = A - 16
	m.G0 = d
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	B = *(*int64)(unsafe.Add(b, uint64(l0)))
	m.StepsLeft = a - 1
	k = Fn2319(m, B, i)
	b = m.M
	a = m.StepsLeft
	if uint64(k) < 18446744073709547521 {
		goto d
	}
	v = k
e:
	m.G0 = d + 16
	m.StepsLeft = a
	return v
d:
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(d)+12)) = 0
	m.StepsLeft = a - 1
	e = Fn2354(m, l1, i, d+12)
	b = m.M
	a = m.StepsLeft
	if uint64(e) < 18446744073709547521 {
		goto a
	}
	if e&4294967295 == 0 {
		goto a
	}
	n = base.I64_extend32_s(e)
f:
	D = *(*int64)(unsafe.Add(b, uint64(l0)))
	m.StepsLeft = a - 1
	Fn2318(m, D)
	b = m.M
	a = m.StepsLeft
	if n == 0 {
		goto g
	}
	u = n
h:
	v = u
	goto e
a:
	if !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(b, uint64(l0+8)))
	if guarded && uint64(g+48) >= m.MaxMem || !guarded && uint64(g+48)|(m.MemSize.Load()-uint64(g+48+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(b, uint64(g+48)))
	m.StepsLeft = a - 1
	c = Fn983(m, e)
	b = m.M
	a = m.StepsLeft
	o = 1
	if guarded && uint64(h+24) >= m.MaxMem || !guarded && uint64(h+24)|(m.MemSize.Load()-uint64(h+24+4)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int32)(unsafe.Add(b, uint64(h+24)))
	if f == 0 {
		l = q
		j = o
		goto b
	}
	if guarded && uint64(c+8) >= m.MaxMem || !guarded && uint64(c+8)|(m.MemSize.Load()-uint64(c+8+4)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int32)(unsafe.Add(b, uint64(c+8)))
	if f == w {
		l = q
		j = o
		goto b
	}
	if !guarded && uint64(c+16)|(m.MemSize.Load()-uint64(c+16+4)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int32)(unsafe.Add(b, uint64(c+16)))
	x = base.B2i32(f == p)
	if f == p {
		goto i
	}
	r = -13
j:
	l = r
	j = x
b:
	if c == 0 {
		goto c
	}
	s = 1
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	C = int64(base.AtomicRmwSubU64((*uint64)(unsafe.Add(b, uint64(c))), base.Ui64(s)))
	if C != s {
		goto c
	}
	m.StepsLeft = a - 1
	Fn980(m, c)
	b = m.M
	a = m.StepsLeft
c:
	if j != 0 {
		goto k
	}
	t = l
l:
	z = *(*int32)(unsafe.Add(b, uint64(d)+12))
	m.StepsLeft = a - 1
	Fn2355(m, e, z)
	b = m.M
	a = m.StepsLeft
	n = t
	goto f
i:
	r = 0
	goto j
k:
	m.StepsLeft = a - 1
	y = Fn2353(m, k, e, i)
	b = m.M
	a = m.StepsLeft
	t = base.I64_extend_i32_s(y)
	goto l
g:
	u = l2
	goto h
}
func Fn2463(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.M
	var a, c int64
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0)))
	if guarded && uint64(a+248) >= m.MaxMem || !guarded && uint64(a+248)|(m.MemSize.Load()-uint64(a+248+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(a+248)))
	return c & 1
}
func Fn2478(m *base.Module, l0 int64) int32 {
	e := m.M
	var b, f, g, c, d, a int32
	b = -22
	if l0 == 0 {
		a = b
		goto a
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	f = int32(*(*uint8)(unsafe.Add(e, uint64(l0))))
	switch f - 48 {
	case 0, 20, 22, 30, 52, 54, 62:
		goto c
	case 1, 21, 36, 41, 53, 68, 73:
		d = 1
		goto b
	default:
		a = b
	case 31, 63:
		goto d
	}
a:
	return base.B2i32(a == 0)
b:
	if !guarded && m.MemSize.Load() < uint64(_consts[118]) {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(e, _consts[119])) = uint8(d)
	a = 0
	goto a
d:
	if !guarded && uint64(l0+1)|(m.MemSize.Load()-uint64(l0+1+1)) >= 1<<48 {
		panic(oob{})
	}
	g = int32(*(*uint8)(unsafe.Add(e, uint64(l0+1))))
	c = base.I32_rotl(g-70, int32(29))
	if 5 < uint32(c) {
		a = b
		goto a
	}
	if int32(base.Ui32(int32(51))>>(uint(c)%32))&1 == 0 {
		a = b
		goto a
	}
	d = base.I32_wrap_i64(int64(base.Ui64(int64(1099511628032)) >> (uint(base.I64_extend_i32_u(c<<3)) % 64)))
	goto b
c:
	d = 0
	goto b
}
func Fn2483(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn3483(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn2491(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+248) >= m.MaxMem || !guarded && uint64(l0+248)|(m.MemSize.Load()-uint64(l0+248+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+248)))
	return a
}
func Fn2492(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+264) >= m.MaxMem || !guarded && uint64(l0+264)|(m.MemSize.Load()-uint64(l0+264+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+264)))
	return a
}
func Fn2548(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0-56) >= m.MaxMem || !guarded && uint64(l0-56)|(m.MemSize.Load()-uint64(l0-56+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0-56)))
	return a
}
func Fn2633(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64 {
	return 0
}
func Fn2640(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64 {
	c := m.M
	var a, b int64
	a = m.G1
	if guarded && uint64(a+12) >= m.MaxMem || !guarded && uint64(a+12)|(m.MemSize.Load()-uint64(a+12+4)) >= 1<<48 {
		panic(oob{})
	}
	b = int64(*(*uint32)(unsafe.Add(c, uint64(a+12))))
	return b
}
func Fn2676(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn965(m, 12014632, 2222448, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn2702(m *base.Module, l0 int64, l1 int32) {
	var i uint32
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var d, j, b int64
	var k, h, c, f, g int32
	d = l0 + 112
	j = m.G0
	b = j - 16
	m.G0 = b
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+4)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int32)(unsafe.Add(e, uint64(d)))
	if l1 == 0 {
		goto b
	}
	h = 0 - l1
	if 4095 < uint32(h) {
		goto b
	}
	c = k
c:
	i++
	if i&16383 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = c<<1&8192 + (c&-8192 | h)
	if c == f {
		goto a
	}
	g = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(e, uint64(d))), base.Ui32(c), base.Ui32(f)))
	if c == g {
		goto a
	}
	if f != g {
		c = g
		goto c
	}
a:
	m.G0 = b + 16
	m.StepsLeft = a
	return
b:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(e, uint64(b))) = l1
	m.StepsLeft = a - 1
	Fn427(m, 514129, 76, 514142, b)
	e = m.M
	a = m.StepsLeft
	goto a
}
func Fn2706(m *base.Module, l0 int64, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	_ = b
	m.StepsLeft = a - 1
	b = Fn2707(m, l0, l1, 2, 1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn2713(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	_ = c
	b = 0
	m.StepsLeft = a - 1
	c = Fn2707(m, l0, b, 2, b)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn2718(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	var v uint32
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, k, c, f, w, b, l, e, x, n, y, g, z, o, p, A int64
	var B, q, C, r int64
	var D, h, s, t, E, i, u, F int32
	j = 0
	k = m.G0
	c = k + -64
	m.G0 = c
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+64)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+56)) = j
	*(*int64)(unsafe.Add(a, uint64(c)+48)) = j
	*(*int64)(unsafe.Add(a, uint64(c)+40)) = j
	*(*int64)(unsafe.Add(a, uint64(c)+32)) = 3
	*(*int64)(unsafe.Add(a, uint64(c)+24)) = j
	f = 8
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = l0 + f
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, uint64(l1)))
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = w
a:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	m.StepsLeft = d - 1
	b = Fn16456(m, k+-56, l2)
	a = m.M
	d = m.StepsLeft
	l = b - 1026
	if 4 < uint64(l) {
		goto f
	}
	switch base.I32_wrap_i64(l) - 1 {
	case 0, 1, 2:
		goto d
	case 3:
		goto a
	default:
	}
b:
	*(*int64)(unsafe.Add(a, uint64(c)+32)) = 3
	goto a
g:
	m.StepsLeft = d
	return F
e:
	*(*int64)(unsafe.Add(a, uint64(l1))) = r
	if guarded && uint64(l3) >= m.MaxMem || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+1)) >= 1<<48 {
		panic(oob{})
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint64(l3))))
	m.G0 = c - -64
	goto g
h:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int64)(unsafe.Add(a, uint64(b)))
	if A&64 != 0 {
		goto i
	}
	q = 1
j:
	C = *(*int64)(unsafe.Add(a, uint64(b+32)))
	r = q + C
	goto e
k:
	if guarded && uint64(l3) >= m.MaxMem || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+1)) >= 1<<48 {
		panic(oob{})
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint64(l3))))
	u = i + 1
	*(*uint8)(unsafe.Add(a, uint64(l3))) = uint8(u)
	if guarded && uint64(l3+f+base.I64_extend_i32_u(i)&255<<3) >= m.MaxMem || !guarded && uint64(l3+f+base.I64_extend_i32_u(i)&255<<3)|(m.MemSize.Load()-uint64(l3+f+base.I64_extend_i32_u(i)&255<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3+f+base.I64_extend_i32_u(i)&255<<3))) = b
	if u&255 != 31 {
		goto a
	}
	goto h
c:
	o = l2 + 1
	if o == 0 {
		goto l
	}
	p = o
m:
	r = p
	goto e
n:
	if b != 0 {
		goto k
	}
	goto c
o:
	if b != 0 {
		goto a
	}
	goto c
d:
	if base.I32_wrap_i64(b)&1 != 0 {
		goto o
	}
	e = b + 52
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+4)) >= 1<<48 {
		panic(oob{})
	}
	D = *(*int32)(unsafe.Add(a, uint64(e)))
	h = D
p:
	v++
	if v&16383 == 0 {
		base.SpinRelax()
	}
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if h == 0 {
		goto b
	}
	s = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint64(e))), base.Ui32(h), base.Ui32(h+1)))
	if s != h {
		h = s
		goto p
	}
	x = *(*int64)(unsafe.Add(a, uint64(c)+8))
	n = *(*int64)(unsafe.Add(a, uint64(c)+32))
	y = int64(*(*uint8)(unsafe.Add(a, uint64(c)+26)))
	if n == 0 {
		goto q
	}
	g = n + y<<3 + 40
r:
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int64)(unsafe.Add(a, uint64(g)))
	if b == z {
		goto n
	}
	t = 1
	E = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(e))), base.Ui32(t)))
	if E != t {
		goto b
	}
	m.StepsLeft = d - 1
	Fn2824(m, b)
	a = m.M
	d = m.StepsLeft
	goto b
f:
	if b == 0 {
		goto c
	}
	goto d
q:
	g = x + 8
	goto r
l:
	p = -1
	goto m
i:
	if !guarded && uint64(b+120)|(m.MemSize.Load()-uint64(b+120+4)) >= 1<<48 {
		panic(oob{})
	}
	B = int64(*(*uint32)(unsafe.Add(a, uint64(b+120))))
	q = B
	goto j
}
func Fn2745(m *base.Module) int32 {
	return -19
}
func Fn2747(m *base.Module, l0 int32, l1 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn3490(m, l1, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn2755(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn3513(m, l1, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn2756(m *base.Module, l0 int32, l1 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn3506(m, l1, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn2757(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn3483(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn2758(m *base.Module, l0 int32, l1 int64) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d := m.M
	var f, a, e, b int64
	f = m.G0
	a = f - 32
	m.G0 = a
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(d, uint64(a)+28)) = l0
	e = 0
	m.StepsLeft = c - 1
	b = Fn3415(m, l0, base.I32_wrap_i64(l1), e, 0)
	d = m.M
	c = m.StepsLeft
	if b != e {
		if guarded && uint64(b+52) >= m.MaxMem || !guarded && uint64(b+52)|(m.MemSize.Load()-uint64(b+52+4)) >= 1<<48 {
			panic(oob{})
		}
		*(*int32)(unsafe.Add(d, uint64(b+52))) = 1
	} else {
	}
	m.G0 = a + 32
	m.StepsLeft = c
	return b
}
func Fn2759(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, h, b, f, g int32
	var i int64
	d = base.I32_wrap_i64(l1)
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(c, uint64(l0)))
	e = 1
	if !guarded && uint64(l0+52)|(m.MemSize.Load()-uint64(l0+52+4)) >= 1<<48 {
		panic(oob{})
	}
	h = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(c, uint64(l0+52))), base.Ui32(e)))
	if h == e {
		m.StepsLeft = a - 1
		Fn3405(m, l0, d, 0)
		c = m.M
		a = m.StepsLeft
	} else {
		if d == 0 {
		} else {
			if i&64 != 0 {
			} else {
				b = d - 1
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					f = 1
					m.StepsLeft = a - 1
					Fn3405(m, l0+base.I64_extend_i32_s(f<<(uint(b)%32))<<6, b, 0)
					c = m.M
					a = m.StepsLeft
					g = b - f
					if g != -1 {
						b = g
						continue
					}
					break
					break
				}
			}
		}
	}
	m.StepsLeft = a
	return
}
func Fn2787(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	_ = b
	m.StepsLeft = a - 1
	b = Fn2785(m, l0, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn2839(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, d, e, i, j, n, o, p, r, f, k, l, s, g int64
	var t, u, v, q, w, x, y, z, A, B int32
	h = m.G1
	if guarded && uint64(h+12) >= m.MaxMem || !guarded && uint64(h+12)|(m.MemSize.Load()-uint64(h+12+4)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int32)(unsafe.Add(a, uint64(h+12)))
	c = base.I64_extend_i32_s(t)<<3 + 12018992
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(a, uint64(c)))
	e = d + 107016
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+1)) >= 1<<48 {
		panic(oob{})
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint64(e))))
	if u != 0 {
		goto c
	}
d:
	i = d + 108296
	if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+1)) >= 1<<48 {
		panic(oob{})
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint64(i))))
	if v == 0 {
		goto a
	}
	q = m.G2
	m.G2 = 0
	m.StepsLeft = b - 1
	Fn2828(m, i, 1621)
	a = m.M
	b = m.StepsLeft
	if q != 1 {
		goto b
	}
	j = m.G3
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+4)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int32)(unsafe.Add(a, uint64(j)))
	if w == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
a:
	n = d + 107272
	x = int32(*(*uint8)(unsafe.Add(a, uint64(n))))
	if x != 0 {
		goto e
	}
f:
	o = d + 107528
	y = int32(*(*uint8)(unsafe.Add(a, uint64(o))))
	if y != 0 {
		goto g
	}
h:
	p = d + 107784
	z = int32(*(*uint8)(unsafe.Add(a, uint64(p))))
	if z != 0 {
		goto i
	}
j:
	r = *(*int64)(unsafe.Add(a, uint64(c)))
	f = r + 108040
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+1)) >= 1<<48 {
		panic(oob{})
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint64(f))))
	if A != 0 {
		goto k
	}
l:
	k = m.G1
	if guarded && uint64(k+12) >= m.MaxMem || !guarded && uint64(k+12)|(m.MemSize.Load()-uint64(k+12+4)) >= 1<<48 {
		panic(oob{})
	}
	l = int64(*(*uint32)(unsafe.Add(a, uint64(k+12))))
	if guarded && uint64(l<<3+12018992) >= m.MaxMem || !guarded && uint64(l<<3+12018992)|(m.MemSize.Load()-uint64(l<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(a, uint64(l<<3+12018992)))
	g = s + 109816
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+1)) >= 1<<48 {
		panic(oob{})
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint64(g))))
	if B != 0 {
		goto m
	}
n:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn2828(m, e, 1622)
	a = m.M
	b = m.StepsLeft
	goto d
b:
	m.G2 = q
	goto a
e:
	m.StepsLeft = b - 1
	Fn2828(m, n, 1624)
	a = m.M
	b = m.StepsLeft
	goto f
g:
	m.StepsLeft = b - 1
	Fn2828(m, o, 1625)
	a = m.M
	b = m.StepsLeft
	goto h
i:
	m.StepsLeft = b - 1
	Fn2828(m, p, 1626)
	a = m.M
	b = m.StepsLeft
	goto j
k:
	m.StepsLeft = b - 1
	Fn2828(m, f, 1623)
	a = m.M
	b = m.StepsLeft
	goto l
m:
	m.StepsLeft = b - 1
	Fn3241(m, g)
	a = m.M
	b = m.StepsLeft
	goto n
}
func Fn2851(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn2849(m, l0, l1, -1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn2855(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn2853(m, l0, l1, l2, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn2858(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	_ = b
	m.StepsLeft = a - 1
	b = Fn2857(m, l0, 0, -1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn2880(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+3088) >= m.MaxMem || !guarded && uint64(l0+3088)|(m.MemSize.Load()-uint64(l0+3088+4)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, uint64(l0+3088)))
	return base.B2i32(15 < a)
}
func Fn2909(m *base.Module, l0 int64) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, b, c, f, g, h int64
	var i int32
	e = 0
	i = 0
	base.MemoryFill64(m, l0+112, i, int64(544))
	b = l0 + 608
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b))) = b
	if !guarded && uint64(l0+616)|(m.MemSize.Load()-uint64(l0+616+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+616))) = b
	c = l0 + 328
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c))) = c
	*(*int64)(unsafe.Add(a, uint64(l0+336))) = c
	f = l0 + 376
	*(*int64)(unsafe.Add(a, uint64(f))) = f
	*(*int64)(unsafe.Add(a, uint64(l0+384))) = f
	g = l0 + 344
	*(*int64)(unsafe.Add(a, uint64(g))) = g
	*(*int64)(unsafe.Add(a, uint64(l0+352))) = g
	*(*int64)(unsafe.Add(a, uint64(l0+472))) = e
	*(*int64)(unsafe.Add(a, uint64(l0+464))) = 141733920768
	h = l0 + 360
	*(*int64)(unsafe.Add(a, uint64(h))) = h
	*(*int64)(unsafe.Add(a, uint64(l0+368))) = h
	m.StepsLeft = d - 1
	Fn1507(m, l0+576)
	a = m.M
	d = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(l0+528))) = e
	*(*int64)(unsafe.Add(a, uint64(l0+520))) = e
	*(*int32)(unsafe.Add(a, uint64(l0+572))) = i
	m.StepsLeft = d
	return
}
func Fn2932(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn4885(m, l0, l1, 1636)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn2934(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn4036(m, l0, 1637)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn2941(m *base.Module, l0 int64) int64 {
	return -116
}
func Fn2948(m *base.Module, l0 int64) int64 {
	return l0 - 80
}
func Fn2976(m *base.Module) int32 {
	a := m.M
	if !guarded && m.MemSize.Load() < uint64(_consts[120]) {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, _consts[121])) = 16
	return 0
}
func Fn3019(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var x, K, d, e, f, y, j, n, o, a, L, p, z, N, g, h int64
	var i, A, B, k, q, r, O, P, l, Q, C, R, S, T, D int64
	var U, V, W, t, u, E, F, X, s, Y, Z, aa, v, w, G, H int32
	var I, J, ab, ac int32
	_, _, _, _, _, _ = U, V, W, Y, Z, aa
	x = 0
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[122]) {
		panic(oob{})
	}
	K = int64(*(*uint16)(unsafe.Add(b, _consts[46])))
	d = K & (int64(-1) << (uint(x) % 64))
	if d != 0 {
		goto c
	}
d:
	a = 2319296
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if guarded && uint64(a+144) >= m.MaxMem || !guarded && uint64(a+144)|(m.MemSize.Load()-uint64(a+144+8)) >= 1<<48 {
		panic(oob{})
	}
	L = *(*int64)(unsafe.Add(b, uint64(a+144)))
	if L == 0 {
		goto a
	}
	if guarded && uint64(a+72) >= m.MaxMem || !guarded && uint64(a+72)|(m.MemSize.Load()-uint64(a+72+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(b, uint64(a+72)))
	m.StepsLeft = c - 1
	s = Fn3005(m, a)
	b = m.M
	c = m.StepsLeft
	z = 0
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	N = int64(*(*uint16)(unsafe.Add(b, _consts[46])))
	g = N & (int64(-1) << (uint(z) % 64))
	if g != 0 {
		goto g
	}
h:
	if guarded && uint64(a+32) >= m.MaxMem || !guarded && uint64(a+32)|(m.MemSize.Load()-uint64(a+32+8)) >= 1<<48 {
		panic(oob{})
	}
	Q = *(*int64)(unsafe.Add(b, uint64(a+32)))
	if !guarded && m.MemSize.Load() < uint64(_consts[123]) {
		panic(oob{})
	}
	ab = *(*int32)(unsafe.Add(b, _consts[45]))
	C = base.I64_extend_i32_u(ab * s)
	if guarded && uint64(a+8) >= m.MaxMem || !guarded && uint64(a+8)|(m.MemSize.Load()-uint64(a+8+8)) >= 1<<48 {
		panic(oob{})
	}
	R = *(*int64)(unsafe.Add(b, uint64(a+8)))
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
		panic(oob{})
	}
	S = *(*int64)(unsafe.Add(b, uint64(a)))
	if uint64(C) <= uint64(R-S) {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint64(a+16)))
	if !guarded && uint64(a+1216)|(m.MemSize.Load()-uint64(a+1216+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(a+1216))) = T + (Q + C)
a:
	m.StepsLeft = c - 1
	D = Fn3001(m, a)
	b = m.M
	c = m.StepsLeft
	if D != 0 {
		a = D
		goto e
	}
	ac = 1
	if !guarded && m.MemSize.Load() < uint64(_consts[124]) {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, _consts[125])) = uint8(ac)
	m.StepsLeft = c
	return 0
c:
	U = base.B2i32(d&255 == 0)
	if d&255 == 0 {
		goto i
	}
	e = d
j:
	V = base.B2i32(e&15 == 0)
	if e&15 == 0 {
		goto k
	}
	f = e
l:
	W = base.B2i32(f&3 == 0)
	if f&3 == 0 {
		goto m
	}
	y = f
n:
	if d&255 == 0 {
		goto o
	}
	t = 0
p:
	if e&15 == 0 {
		goto q
	}
	u = t
r:
	if f&3 == 0 {
		goto s
	}
	E = u
t:
	F = base.I32_wrap_i64(y)&1 | E ^ 1
	j = base.I64_extend_i32_u(F)
	if guarded && uint64(j<<3+12018992) >= m.MaxMem || !guarded && uint64(j<<3+12018992)|(m.MemSize.Load()-uint64(j<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(b, uint64(j<<3+12018992)))
	o = *(*int64)(unsafe.Add(b, _consts[126]))
	X = 0
	if guarded && uint64(n+o) >= m.MaxMem || !guarded && uint64(n+o)|(m.MemSize.Load()-uint64(n+o+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(n+o))) = uint8(X)
	if uint32(F) < 15 {
		x = j + 1
		goto b
	}
	goto d
i:
	e = int64(uint64(d) >> 8)
	goto j
k:
	f = int64(uint64(e) >> 4)
	goto l
m:
	y = int64(uint64(f) >> 2)
	goto n
o:
	t = 8
	goto p
q:
	u = t | 4
	goto r
s:
	E = u | 2
	goto t
g:
	Y = base.B2i32(g&255 == 0)
	if g&255 == 0 {
		goto u
	}
	h = g
v:
	Z = base.B2i32(h&15 == 0)
	if h&15 == 0 {
		goto w
	}
	i = h
x:
	aa = base.B2i32(i&3 == 0)
	if i&3 == 0 {
		goto y
	}
	A = i
z:
	if g&255 == 0 {
		goto A
	}
	v = 0
B:
	if h&15 == 0 {
		goto C
	}
	w = v
D:
	if i&3 == 0 {
		goto E
	}
	G = w
F:
	H = base.I32_wrap_i64(A)&1 | G ^ 1
	B = base.I64_extend_i32_u(H)
	k = B<<3 + 12018992
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+8)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(b, uint64(k)))
	r = *(*int64)(unsafe.Add(b, uint64(a+88)))
	if guarded && uint64(q+r+11) >= m.MaxMem || !guarded && uint64(q+r+11)|(m.MemSize.Load()-uint64(q+r+11+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(q+r+11))) = uint8(s)
	O = *(*int64)(unsafe.Add(b, uint64(k)))
	if guarded && uint64(p+3456) >= m.MaxMem || !guarded && uint64(p+3456)|(m.MemSize.Load()-uint64(p+3456+8)) >= 1<<48 {
		panic(oob{})
	}
	P = *(*int64)(unsafe.Add(b, uint64(p+3456)))
	l = O + P
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+1)) >= 1<<48 {
		panic(oob{})
	}
	I = int32(*(*int8)(unsafe.Add(b, uint64(l))))
	if I < s {
		goto G
	}
	J = I
H:
	*(*uint8)(unsafe.Add(b, uint64(l))) = uint8(J)
	if uint32(H) < 15 {
		z = B + 1
		goto f
	}
	goto h
u:
	h = int64(uint64(g) >> 8)
	goto v
w:
	i = int64(uint64(h) >> 4)
	goto x
y:
	A = int64(uint64(i) >> 2)
	goto z
A:
	v = 8
	goto B
C:
	w = v | 4
	goto D
E:
	G = w | 2
	goto F
G:
	J = s
	goto H
}
func Fn3020(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var x, K, d, e, f, y, j, n, o, a, L, p, z, N, g, h int64
	var i, A, B, k, q, r, O, P, l, Q, C, R, S, T, D int64
	var U, V, W, t, u, E, F, X, s, Y, Z, aa, v, w, G, H int32
	var I, J, ab int32
	_, _, _, _, _, _ = U, V, W, Y, Z, aa
	x = 0
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[122]) {
		panic(oob{})
	}
	K = int64(*(*uint16)(unsafe.Add(b, _consts[46])))
	d = K & (int64(-1) << (uint(x) % 64))
	if d != 0 {
		goto c
	}
d:
	a = 2319296
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if guarded && uint64(a+144) >= m.MaxMem || !guarded && uint64(a+144)|(m.MemSize.Load()-uint64(a+144+8)) >= 1<<48 {
		panic(oob{})
	}
	L = *(*int64)(unsafe.Add(b, uint64(a+144)))
	if L == 0 {
		goto a
	}
	if guarded && uint64(a+72) >= m.MaxMem || !guarded && uint64(a+72)|(m.MemSize.Load()-uint64(a+72+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(b, uint64(a+72)))
	m.StepsLeft = c - 1
	s = Fn3005(m, a)
	b = m.M
	c = m.StepsLeft
	z = 0
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	N = int64(*(*uint16)(unsafe.Add(b, _consts[46])))
	g = N & (int64(-1) << (uint(z) % 64))
	if g != 0 {
		goto g
	}
h:
	if guarded && uint64(a+32) >= m.MaxMem || !guarded && uint64(a+32)|(m.MemSize.Load()-uint64(a+32+8)) >= 1<<48 {
		panic(oob{})
	}
	Q = *(*int64)(unsafe.Add(b, uint64(a+32)))
	if !guarded && m.MemSize.Load() < uint64(_consts[123]) {
		panic(oob{})
	}
	ab = *(*int32)(unsafe.Add(b, _consts[45]))
	C = base.I64_extend_i32_u(ab * s)
	if guarded && uint64(a+8) >= m.MaxMem || !guarded && uint64(a+8)|(m.MemSize.Load()-uint64(a+8+8)) >= 1<<48 {
		panic(oob{})
	}
	R = *(*int64)(unsafe.Add(b, uint64(a+8)))
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
		panic(oob{})
	}
	S = *(*int64)(unsafe.Add(b, uint64(a)))
	if uint64(C) <= uint64(R-S) {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint64(a+16)))
	if !guarded && uint64(a+1216)|(m.MemSize.Load()-uint64(a+1216+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(a+1216))) = T + (Q + C)
a:
	m.StepsLeft = c - 1
	D = Fn3001(m, a)
	b = m.M
	c = m.StepsLeft
	if D != 0 {
		a = D
		goto e
	}
	m.StepsLeft = c
	return 0
c:
	U = base.B2i32(d&255 == 0)
	if d&255 == 0 {
		goto i
	}
	e = d
j:
	V = base.B2i32(e&15 == 0)
	if e&15 == 0 {
		goto k
	}
	f = e
l:
	W = base.B2i32(f&3 == 0)
	if f&3 == 0 {
		goto m
	}
	y = f
n:
	if d&255 == 0 {
		goto o
	}
	t = 0
p:
	if e&15 == 0 {
		goto q
	}
	u = t
r:
	if f&3 == 0 {
		goto s
	}
	E = u
t:
	F = base.I32_wrap_i64(y)&1 | E ^ 1
	j = base.I64_extend_i32_u(F)
	if guarded && uint64(j<<3+12018992) >= m.MaxMem || !guarded && uint64(j<<3+12018992)|(m.MemSize.Load()-uint64(j<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(b, uint64(j<<3+12018992)))
	o = *(*int64)(unsafe.Add(b, _consts[126]))
	X = 0
	if guarded && uint64(n+o) >= m.MaxMem || !guarded && uint64(n+o)|(m.MemSize.Load()-uint64(n+o+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(n+o))) = uint8(X)
	if uint32(F) < 15 {
		x = j + 1
		goto b
	}
	goto d
i:
	e = int64(uint64(d) >> 8)
	goto j
k:
	f = int64(uint64(e) >> 4)
	goto l
m:
	y = int64(uint64(f) >> 2)
	goto n
o:
	t = 8
	goto p
q:
	u = t | 4
	goto r
s:
	E = u | 2
	goto t
g:
	Y = base.B2i32(g&255 == 0)
	if g&255 == 0 {
		goto u
	}
	h = g
v:
	Z = base.B2i32(h&15 == 0)
	if h&15 == 0 {
		goto w
	}
	i = h
x:
	aa = base.B2i32(i&3 == 0)
	if i&3 == 0 {
		goto y
	}
	A = i
z:
	if g&255 == 0 {
		goto A
	}
	v = 0
B:
	if h&15 == 0 {
		goto C
	}
	w = v
D:
	if i&3 == 0 {
		goto E
	}
	G = w
F:
	H = base.I32_wrap_i64(A)&1 | G ^ 1
	B = base.I64_extend_i32_u(H)
	k = B<<3 + 12018992
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+8)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(b, uint64(k)))
	r = *(*int64)(unsafe.Add(b, uint64(a+88)))
	if guarded && uint64(q+r+11) >= m.MaxMem || !guarded && uint64(q+r+11)|(m.MemSize.Load()-uint64(q+r+11+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(q+r+11))) = uint8(s)
	O = *(*int64)(unsafe.Add(b, uint64(k)))
	if guarded && uint64(p+3456) >= m.MaxMem || !guarded && uint64(p+3456)|(m.MemSize.Load()-uint64(p+3456+8)) >= 1<<48 {
		panic(oob{})
	}
	P = *(*int64)(unsafe.Add(b, uint64(p+3456)))
	l = O + P
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+1)) >= 1<<48 {
		panic(oob{})
	}
	I = int32(*(*int8)(unsafe.Add(b, uint64(l))))
	if I < s {
		goto G
	}
	J = I
H:
	*(*uint8)(unsafe.Add(b, uint64(l))) = uint8(J)
	if uint32(H) < 15 {
		z = B + 1
		goto f
	}
	goto h
u:
	h = int64(uint64(g) >> 8)
	goto v
w:
	i = int64(uint64(h) >> 4)
	goto x
y:
	A = int64(uint64(i) >> 2)
	goto z
A:
	v = 8
	goto B
C:
	w = v | 4
	goto D
E:
	G = w | 2
	goto F
G:
	J = s
	goto H
}
func Fn3026(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	a := m.M
	var b int64
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l2)))
	*(*int64)(unsafe.Add(a, uint64(l2))) = b + 1
	return 0
}
func Fn3039(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	_ = b
	m.StepsLeft = a - 1
	b = Fn3018(m, 1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn3040(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, s, d, l, t, u, v, w, b, f, h, j, i, x, e, y int64
	var z, A int64
	var n, B, C, o, p, q, k, g int32
	r = 233024
	s = m.G0
	d = s - 48
	m.G0 = d
	if !guarded && m.MemSize.Load() < uint64(_consts[127]) {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, _consts[128]))
	t = *(*int64)(unsafe.Add(a, _consts[129]))
	if t != 0 {
		goto d
	}
	if l == 0 {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, _consts[132]))
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+24)) = v
	*(*int64)(unsafe.Add(a, uint64(d)+16)) = 656321
	m.StepsLeft = c - 1
	Fn1568(m, 656336, d+16)
	a = m.M
	c = m.StepsLeft
	g = -22
a:
	m.G0 = d + 48
	m.StepsLeft = c
	return g
b:
	if !guarded && m.MemSize.Load() < uint64(_consts[130]) {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, _consts[131]))
	m.StepsLeft = c - 1
	b = Fn3508(m, w, 3520, 400)
	a = m.M
	c = m.StepsLeft
	if b == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn16273(m, b+152, 4876, 4877)
	a = m.M
	c = m.StepsLeft
	f = b + 104
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f))) = f
	if !guarded && uint64(b+112)|(m.MemSize.Load()-uint64(b+112+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+112))) = f
	h = b + 296
	if h != -24 {
		goto f
	}
g:
	if !guarded && uint64(b+312)|(m.MemSize.Load()-uint64(b+312+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+312))) = 0
	*(*int64)(unsafe.Add(a, uint64(h))) = h
	*(*int64)(unsafe.Add(a, uint64(b+304))) = h
	m.StepsLeft = c - 1
	Fn1487(m, b+120)
	a = m.M
	c = m.StepsLeft
	x = *(*int64)(unsafe.Add(a, _consts[132]))
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d))) = x
	e = b + 24
	m.StepsLeft = c - 1
	o = Fn10030(m, e, 656376, d)
	a = m.M
	c = m.StepsLeft
	if o != 0 {
		k = o
		goto c
	}
	if !guarded && uint64(b+392)|(m.MemSize.Load()-uint64(b+392+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+392))) = r
	if guarded && uint64(b - -64) >= m.MaxMem || !guarded && uint64(b - -64)|(m.MemSize.Load()-uint64(b - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b - -64))) = 656384
	if !guarded && m.MemSize.Load() < uint64(_consts[133]) {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(a, _consts[134]))
	if guarded && uint64(b+56) >= m.MaxMem || !guarded && uint64(b+56)|(m.MemSize.Load()-uint64(b+56+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+56))) = y
	m.StepsLeft = c - 1
	p = Fn16297(m, b)
	a = m.M
	c = m.StepsLeft
	if p != 0 {
		k = p
		goto c
	}
	z = *(*int64)(unsafe.Add(a, _consts[135]))
	m.StepsLeft = c - 1
	q = Fn5875(m, e, z)
	a = m.M
	c = m.StepsLeft
	if q == 0 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn16293(m, e)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int64)(unsafe.Add(a, uint64(e)))
	m.StepsLeft = c - 1
	Fn2969(m, A)
	a = m.M
	c = m.StepsLeft
	k = q
c:
	m.StepsLeft = c - 1
	Fn3483(m, b)
	a = m.M
	c = m.StepsLeft
	g = k
	goto a
d:
	if l != 0 {
		goto b
	}
	u = *(*int64)(unsafe.Add(a, _consts[132]))
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+40)) = u
	*(*int64)(unsafe.Add(a, uint64(d)+32)) = 656321
	m.StepsLeft = c - 1
	Fn1568(m, 656279, d+32)
	a = m.M
	c = m.StepsLeft
	g = -22
	goto a
e:
	g = -12
	goto a
f:
	n = 1
	if !guarded && uint64(b+376)|(m.MemSize.Load()-uint64(b+376+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+376))) = n
	j = b + 328
	*(*int64)(unsafe.Add(a, uint64(j))) = j
	*(*int64)(unsafe.Add(a, uint64(b+336))) = j
	i = b + 380
	if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+1)) >= 1<<48 {
		panic(oob{})
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint64(i))))
	C = B&240 | n
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(C)
	goto g
h:
	g = 0
	goto a
}
func Fn3070(m *base.Module, l0 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var i, a, e, d, g, j, f int64
	var k, h int32
	i = m.G0
	a = i - 16
	m.G0 = a
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(c, uint64(a)+8)) = l0
	if l0 == 0 {
		h = -22
	} else {
		*(*int64)(unsafe.Add(c, uint64(a))) = 0
		m.StepsLeft = b - 1
		e = Fn16415(m, l0, a, 0)
		c = m.M
		b = m.StepsLeft
		d = *(*int64)(unsafe.Add(c, uint64(a)))
		if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+1)) >= 1<<48 {
			panic(oob{})
		}
		k = int32(*(*uint8)(unsafe.Add(c, uint64(d))))
		if k == 37 {
			if uint64(e) < 101 {
				f = e
			} else {
				g = 0
				m.StepsLeft = b - 1
				Fn427(m, 233447, 280, g, g)
				c = m.M
				b = m.StepsLeft
				f = e
			}
		} else {
			m.StepsLeft = b - 1
			j = Fn16246(m, l0, a+8)
			c = m.M
			b = m.StepsLeft
			if !guarded && m.MemSize.Load() < uint64(_consts[136]) {
				panic(oob{})
			}
			*(*int64)(unsafe.Add(c, _consts[137])) = int64(uint64(j) >> 12)
			f = 0
		}
		if !guarded && m.MemSize.Load() < uint64(_consts[138]) {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(c, _consts[136])) = f
		h = 0
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return h
}
func Fn3073(m *base.Module, l0 int64) int32 {
	e := m.M
	var b, f, g, c, d, a int32
	b = -22
	if l0 == 0 {
		a = b
		goto a
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	f = int32(*(*uint8)(unsafe.Add(e, uint64(l0))))
	switch f - 48 {
	case 0, 20, 22, 30, 52, 54, 62:
		goto c
	case 1, 21, 36, 41, 53, 68, 73:
		d = 1
		goto b
	default:
		a = b
	case 31, 63:
		goto d
	}
a:
	return a
b:
	if !guarded && m.MemSize.Load() < uint64(_consts[139]) {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(e, _consts[140])) = uint8(d)
	a = 0
	goto a
d:
	if !guarded && uint64(l0+1)|(m.MemSize.Load()-uint64(l0+1+1)) >= 1<<48 {
		panic(oob{})
	}
	g = int32(*(*uint8)(unsafe.Add(e, uint64(l0+1))))
	c = base.I32_rotl(g-70, int32(29))
	if 5 < uint32(c) {
		a = b
		goto a
	}
	if int32(base.Ui32(int32(51))>>(uint(c)%32))&1 == 0 {
		a = b
		goto a
	}
	d = base.I32_wrap_i64(int64(base.Ui64(int64(1099511628032)) >> (uint(base.I64_extend_i32_u(c<<3)) % 64)))
	goto b
c:
	d = 0
	goto b
}
func Fn3074(m *base.Module, l0 int64) int32 {
	e := m.M
	var b, f, g, c, d, a int32
	b = -22
	if l0 == 0 {
		a = b
		goto a
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	f = int32(*(*uint8)(unsafe.Add(e, uint64(l0))))
	switch f - 48 {
	case 0, 20, 22, 30, 52, 54, 62:
		goto c
	case 1, 21, 36, 41, 53, 68, 73:
		d = 1
		goto b
	default:
		a = b
	case 31, 63:
		goto d
	}
a:
	return a
b:
	if !guarded && m.MemSize.Load() < uint64(_consts[141]) {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(e, _consts[139])) = uint8(d)
	a = 0
	goto a
d:
	if !guarded && uint64(l0+1)|(m.MemSize.Load()-uint64(l0+1+1)) >= 1<<48 {
		panic(oob{})
	}
	g = int32(*(*uint8)(unsafe.Add(e, uint64(l0+1))))
	c = base.I32_rotl(g-70, int32(29))
	if 5 < uint32(c) {
		a = b
		goto a
	}
	if int32(base.Ui32(int32(51))>>(uint(c)%32))&1 == 0 {
		a = b
		goto a
	}
	d = base.I32_wrap_i64(int64(base.Ui64(int64(1099511628032)) >> (uint(base.I64_extend_i32_u(c<<3)) % 64)))
	goto b
c:
	d = 0
	goto b
}
func Fn3075(m *base.Module, l0 int64) int32 {
	e := m.M
	var b, f, g, c, d, a int32
	b = -22
	if l0 == 0 {
		a = b
		goto a
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	f = int32(*(*uint8)(unsafe.Add(e, uint64(l0))))
	switch f - 48 {
	case 0, 20, 22, 30, 52, 54, 62:
		goto c
	case 1, 21, 36, 41, 53, 68, 73:
		d = 1
		goto b
	default:
		a = b
	case 31, 63:
		goto d
	}
a:
	return a
b:
	if !guarded && m.MemSize.Load() < uint64(_consts[142]) {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(e, _consts[138])) = uint8(d)
	a = 0
	goto a
d:
	if !guarded && uint64(l0+1)|(m.MemSize.Load()-uint64(l0+1+1)) >= 1<<48 {
		panic(oob{})
	}
	g = int32(*(*uint8)(unsafe.Add(e, uint64(l0+1))))
	c = base.I32_rotl(g-70, int32(29))
	if 5 < uint32(c) {
		a = b
		goto a
	}
	if int32(base.Ui32(int32(51))>>(uint(c)%32))&1 == 0 {
		a = b
		goto a
	}
	d = base.I32_wrap_i64(int64(base.Ui64(int64(1099511628032)) >> (uint(base.I64_extend_i32_u(c<<3)) % 64)))
	goto b
c:
	d = 0
	goto b
}
func Fn3094(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	a = 1
	if !guarded && m.MemSize.Load() < uint64(_consts[143]) {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, _consts[144])) = uint8(a)
	return a
}
func Fn3095(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	a = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[143]) {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, _consts[144])) = uint8(a)
	return 1
}
func Fn3099(m *base.Module) int32 {
	b := m.M
	var a int32
	if !guarded && m.MemSize.Load() < uint64(_consts[145]) {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, _consts[146]))
	return base.B2i32(1 < uint32(a))
}
func Fn3118(m *base.Module, l0 int64, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var g, e, h, a, d int64
	var i, f int32
	if guarded && uint64(l1+24) >= m.MaxMem || !guarded && uint64(l1+24)|(m.MemSize.Load()-uint64(l1+24+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(c, uint64(l1+24)))
	if g != 0 {
		e = 0
		m.StepsLeft = b - 1
		Fn427(m, 281288, 62, e, e)
		c = m.M
		b = m.StepsLeft
	} else {
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[20]) {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(c, _consts[21]))
	m.StepsLeft = b - 1
	a = Fn3490(m, h, 3520)
	c = m.M
	b = m.StepsLeft
	if a == 0 {
		f = -12
	} else {
		*(*int64)(unsafe.Add(c, uint64(l1+24))) = a
		m.StepsLeft = b - 1
		Fn1487(m, a+56)
		c = m.M
		b = m.StepsLeft
		if guarded && uint64(a+96) >= m.MaxMem || !guarded && uint64(a+96)|(m.MemSize.Load()-uint64(a+96+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(c, uint64(a+96))) = l1
		if guarded && uint64(a+80) >= m.MaxMem || !guarded && uint64(a+80)|(m.MemSize.Load()-uint64(a+80+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(c, uint64(a+80))) = 246544
		d = l1 + 4
		if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+4)) >= 1<<48 {
			panic(oob{})
		}
		i = *(*int32)(unsafe.Add(c, uint64(d)))
		*(*int32)(unsafe.Add(c, uint64(d))) = i & -17
		f = 0
	}
	m.StepsLeft = b
	return f
}
func Fn3120(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, d, b, e int64
	c = 12019160
	d = 0
	b = m.G1
	if !guarded && m.MemSize.Load() < uint64(_consts[147]) {
		panic(oob{})
	}
	e = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(m.M, _consts[148])), base.Ui64(b), base.Ui64(d)))
	if e != b {
		m.StepsLeft = a - 1
		Fn1492(m, c)
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn3121(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	a := m.M
	var b, d, c int64
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(a, uint64(l2)))
	*(*int64)(unsafe.Add(a, uint64(l2))) = d + 1
	if b != 2223464 {
		c = b
	} else {
		c = 0
	}
	return c
}
func Fn3139(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var f, d, a, e int64
	var g int32
	f = m.G0
	d = 16
	a = f - d
	m.G0 = a
	e = 742
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(c, uint64(a))) = e
	if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(c, uint64(a)+8)) = e
	m.StepsLeft = b - 1
	g = Fn511(m, l0, l1, l2, l3, l4, 0, a)
	c = m.M
	b = m.StepsLeft
	m.G0 = a + d
	m.StepsLeft = b
	return g
}
func Fn3194(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	if !guarded && m.MemSize.Load() < uint64(_consts[149]) {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, _consts[150]))
	m.StepsLeft = a - 1
	Fn3513(m, c, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn3196(m *base.Module, l0 int64) int32 {
	a := m.M
	if !guarded && m.MemSize.Load() < uint64(_consts[151]) {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, _consts[152])) = 0
	return 1
}
func Fn3235(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	b := m.M
	var a, c int64
	a = m.G0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l0)))
	if guarded && uint64(a-16) >= m.MaxMem || !guarded && uint64(a-16)|(m.MemSize.Load()-uint64(a-16+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(a-16)+8)) = c
	return 0
}
func Fn3271(m *base.Module, l0 int64, l1 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var e, k, l, h int32
	var n, a, f, g, i, d, o, j int64
	e = 0
	n = m.G0
	a = n - 112
	m.G0 = a
	f = m.G1
	if guarded && uint64(f+976) >= m.MaxMem || !guarded && uint64(f+976)|(m.MemSize.Load()-uint64(f+976+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(c, uint64(f+976)))
	i = a + 96
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+112)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(c, uint64(a)+104)) = i
	*(*int64)(unsafe.Add(c, uint64(a)+96)) = i
	base.MemoryFill64(m, a+24, e, int64(72))
	*(*int32)(unsafe.Add(c, uint64(a)+80)) = 1
	*(*int64)(unsafe.Add(c, uint64(a)+16)) = l0
	*(*int64)(unsafe.Add(c, uint64(a)+8)) = g - -64
	d = g + 144
	m.StepsLeft = b - 1
	k = Fn1515(m, d)
	c = m.M
	b = m.StepsLeft
	if k == e {
		m.StepsLeft = b - 1
		l = Fn3354(m, a+8, g, l0, l1, a+96, e)
		c = m.M
		b = m.StepsLeft
		if l != 0 {
			h = 0
		} else {
			h = e
		}
		if h == 0 {
			if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
				panic(oob{})
			}
			o = *(*int64)(unsafe.Add(c, uint64(d)))
			if base.I32_wrap_i64(o)&1 == 0 {
				j = 0
				m.StepsLeft = b - 1
				Fn427(m, 254706, 87, j, j)
				c = m.M
				b = m.StepsLeft
			} else {
			}
			m.StepsLeft = b - 1
			Fn1519(m, d)
			c = m.M
			b = m.StepsLeft
		} else {
		}
		m.StepsLeft = b - 1
		Fn3857(m, a+96)
		c = m.M
		b = m.StepsLeft
	} else {
	}
	m.G0 = a + 112
	m.StepsLeft = b
	return
}
func Fn3284(m *base.Module, l0 int64) int64 {
	b := m.M
	var a, c int64
	if guarded && uint64(l0+96) >= m.MaxMem || !guarded && uint64(l0+96)|(m.MemSize.Load()-uint64(l0+96+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+96)))
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(a)))
	return c
}
func Fn3327(m *base.Module, l0 int64, l1 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+32) >= m.MaxMem || !guarded && uint64(l0+32)|(m.MemSize.Load()-uint64(l0+32+1)) >= 1<<48 {
		panic(oob{})
	}
	a = int32(*(*uint8)(unsafe.Add(b, uint64(l0+32))))
	return base.B2i32(a&8 == 0)
}
func Fn3372(m *base.Module, l0 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn3506(m, l0, 265664)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn3374(m *base.Module, l0 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn3506(m, l0, 265408)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn3404(m *base.Module, l0 int64, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn3405(m, l0, l1, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn3443(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn3415(m, 0, l0, 0, 1024)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn3453(m *base.Module, l0 int64, l1 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, c, F, G, d, H, I, J, n, o, e, K, L, p, N, O int64
	var q, P, r, Q, f, s, g, h, t, u, j, i, v, w, k, x int64
	var R, y, z, A int64
	var S, T, U, V, B, C, l, D, W int32
	_, _, _ = H, N, Q
	if l0 != 0 {
		E = m.G0
		c = E - 48
		m.G0 = c
		if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+48)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(c)+40)) = l0
		*(*int64)(unsafe.Add(a, uint64(c)+32)) = l0 + l1 - 1
		if !guarded && m.MemSize.Load() < uint64(_consts[153]) {
			panic(oob{})
		}
		S = int32(*(*uint8)(unsafe.Add(a, _consts[154])))
		if S != 0 {
			*(*int64)(unsafe.Add(a, uint64(c+24))) = 0
			*(*int64)(unsafe.Add(a, uint64(c))) = 256988
			*(*int64)(unsafe.Add(a, uint64(c+16))) = c + 32
			*(*int64)(unsafe.Add(a, uint64(c)+8)) = c + 40
			m.StepsLeft = b - 1
			Fn1568(m, 256911, c)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		m.StepsLeft = b - 1
		T = Fn3099(m)
		a = m.M
		b = m.StepsLeft
		if T == 0 {
			F = *(*int64)(unsafe.Add(a, uint64(c)+40))
			G = m.G0
			d = G - 16
			m.G0 = d
			m.StepsLeft = b - 1
			U = Fn3459(m, 77992, F, l1, d+12, d+8)
			a = m.M
			b = m.StepsLeft
			if U != 0 {
			} else {
				if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+12)) >= 1<<48 {
					panic(oob{})
				}
				V = *(*int32)(unsafe.Add(a, uint64(d)+8))
				B = V - 1
				if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+16)) >= 1<<48 {
					panic(oob{})
				}
				C = *(*int32)(unsafe.Add(a, uint64(d)+12))
				if B < C {
				} else {
					l = B
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						H = 78008
						I = *(*int64)(unsafe.Add(a, _consts[155]))
						J = *(*int64)(unsafe.Add(a, _consts[156]))
						n = base.I64_extend_i32_s(l)
						o = 24
						e = J + n*o
						if guarded && uint64(e+8) >= m.MaxMem || !guarded && uint64(e+8)|(m.MemSize.Load()-uint64(e+8+8)) >= 1<<48 {
							panic(oob{})
						}
						K = *(*int64)(unsafe.Add(a, uint64(e+8)))
						*(*int64)(unsafe.Add(a, _consts[155])) = I - K
						L = *(*int64)(unsafe.Add(a, _consts[157]))
						p = (L + (n ^ -1)) * o
						if p != 0 {
							base.MemoryCopy64(m, e, e+24, p)
						} else {
						}
						N = 77992
						O = *(*int64)(unsafe.Add(a, _consts[157]))
						q = O - 1
						*(*int64)(unsafe.Add(a, _consts[157])) = q
						if q == 0 {
							P = *(*int64)(unsafe.Add(a, _consts[155]))
							if P != 0 {
								r = 0
								m.StepsLeft = b - 1
								Fn427(m, 257026, 373, r, r)
								a = m.M
								b = m.StepsLeft
							} else {
							}
							Q = 78016
							f = *(*int64)(unsafe.Add(a, _consts[156]))
							s = 0
							if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
								panic(oob{})
							}
							*(*int64)(unsafe.Add(a, uint64(f))) = s
							g = *(*int64)(unsafe.Add(a, _consts[156]))
							if guarded && uint64(g+8) >= m.MaxMem || !guarded && uint64(g+8)|(m.MemSize.Load()-uint64(g+8+8)) >= 1<<48 {
								panic(oob{})
							}
							*(*int64)(unsafe.Add(a, uint64(g+8))) = s
							h = *(*int64)(unsafe.Add(a, _consts[156]))
							if guarded && uint64(h+16) >= m.MaxMem || !guarded && uint64(h+16)|(m.MemSize.Load()-uint64(h+16+4)) >= 1<<48 {
								panic(oob{})
							}
							*(*int32)(unsafe.Add(a, uint64(h+16))) = 0
						} else {
						}
						D = l - 1
						if C <= D {
							l = D
							continue
						}
						break
						break
					}
				}
			}
			m.G0 = d + 16
		} else {
		}
		m.StepsLeft = b - 1
		W = Fn3099(m)
		a = m.M
		b = m.StepsLeft
		if W != 0 {
			t = *(*int64)(unsafe.Add(a, uint64(c)+40))
			u = 12
			j = int64(uint64(t+4095) >> (uint(u) % 64))
			i = int64(uint64(t+l1) >> (uint(u) % 64))
			if !guarded && m.MemSize.Load() < uint64(_consts[158]) {
				panic(oob{})
			}
			v = *(*int64)(unsafe.Add(a, _consts[159]))
			if uint64(i) < uint64(v) {
				w = i
			} else {
				w = v
			}
			if uint64(j) < uint64(w) {
				k = j << 6
				x = j
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					R = *(*int64)(unsafe.Add(a, _consts[160]))
					m.StepsLeft = b - 1
					Fn3436(m, R+k)
					a = m.M
					b = m.StepsLeft
					y = x + 1
					z = *(*int64)(unsafe.Add(a, _consts[159]))
					if uint64(i) < uint64(z) {
						A = i
					} else {
						A = z
					}
					if uint64(y) < uint64(A) {
						k = k - -64
						x = y
						continue
					}
					break
					break
				}
			} else {
			}
		} else {
		}
		m.G0 = c + 48
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn3464(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32 {
	return 0
}
func Fn3572(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d := m.M
	var c, f, a int64
	var g, e int32
	c = 0
	f = m.G0
	a = f - 16
	m.G0 = a
	if base.B2i32(l1&4095 == c)&base.B2i32(l1 != c) == 0 {
		if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(d, uint64(a))) = l1
		m.StepsLeft = b - 1
		Fn427(m, 343872, 757, 343942, a)
		d = m.M
		b = m.StepsLeft
		e = 0
	} else {
		if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(d, uint64(a)+8)) = c
		m.StepsLeft = b - 1
		g = Fn16432(m, l1, 4096, 261632, c)
		d = m.M
		b = m.StepsLeft
		e = g
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return base.I64_extend_i32_s(e)
}
func Fn3574(m *base.Module, l0 int64, l1 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, E, f, F, g, e, G, H, n, h, o, p, c, q, r, s int64
	var t, j, I, u, i, v, d, w, J, x, y, z, A, B, K, l int64
	var C int64
	var D, L int32
	k = 0
	E = m.G0
	f = E - 16
	m.G0 = f
	if !guarded && m.MemSize.Load() < uint64(_consts[161]) {
		panic(oob{})
	}
	F = *(*int64)(unsafe.Add(b, _consts[162]))
	m.StepsLeft = a - 1
	g = Fn3508(m, F, 3520, 8)
	b = m.M
	a = m.StepsLeft
	if g == k {
		goto b
	}
	if base.I32_wrap_i64(int64(0)) != 0 {
		goto c
	}
	if guarded && uint64(l0+184) >= m.MaxMem || !guarded && uint64(l0+184)|(m.MemSize.Load()-uint64(l0+184+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(b, uint64(l0+184)))
	if j == 0 {
		l = k
		goto a
	}
	m.StepsLeft = a - 1
	I = Fn1533(m, j)
	b = m.M
	a = m.StepsLeft
	u = 0
	i = j + 16
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(b, uint64(i)))
	if v != i {
		goto d
	}
	z = u
e:
	m.StepsLeft = a - 1
	Fn1536(m, j, I)
	b = m.M
	a = m.StepsLeft
	A = z
f:
	B = base.I64_extend32_s(A)
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	K = *(*int64)(unsafe.Add(b, uint64(g)))
	*(*int64)(unsafe.Add(b, uint64(g))) = B + K
	l = B
a:
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(f))) = l
	m.StepsLeft = a - 1
	D = Fn5853(m, l1, 0, 261688, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	L = Fn5853(m, l1, D, 261692, 0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn3483(m, g)
	b = m.M
	a = m.StepsLeft
	C = base.I64_extend_i32_s(D + L)
g:
	m.G0 = f + 16
	m.StepsLeft = a
	return C
b:
	C = -12
	goto g
c:
	if guarded && uint64(l0+184) >= m.MaxMem || !guarded && uint64(l0+184)|(m.MemSize.Load()-uint64(l0+184+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(b, uint64(l0+184)))
	if e == 0 {
		goto h
	}
	if guarded && uint64(e+40) >= m.MaxMem || !guarded && uint64(e+40)|(m.MemSize.Load()-uint64(e+40+8)) >= 1<<48 {
		panic(oob{})
	}
	G = *(*int64)(unsafe.Add(b, uint64(e+40)))
	m.StepsLeft = a - 1
	H = Fn1533(m, e)
	b = m.M
	a = m.StepsLeft
	n = 0
	h = e + 16
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(b, uint64(h)))
	if o != h {
		goto i
	}
	t = n
j:
	m.StepsLeft = a - 1
	Fn1536(m, e, H)
	b = m.M
	a = m.StepsLeft
	A = G - t
	goto f
h:
	l = k
	goto a
i:
	p = n
	c = o
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if guarded && uint64(c+24) >= m.MaxMem || !guarded && uint64(c+24)|(m.MemSize.Load()-uint64(c+24+8)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(b, uint64(c+24)))
	r = p + (int64(uint64(q)>>16)&32767-q&65535)&4294967295
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(b, uint64(c)))
	if s != h {
		p = r
		c = s
		goto k
	}
	t = r
	goto j
d:
	d = v
	w = u
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if guarded && uint64(d+24) >= m.MaxMem || !guarded && uint64(d+24)|(m.MemSize.Load()-uint64(d+24+2)) >= 1<<48 {
		panic(oob{})
	}
	J = int64(*(*uint16)(unsafe.Add(b, uint64(d+24))))
	x = J + w
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(b, uint64(d)))
	if y != i {
		d = y
		w = x
		goto l
	}
	z = x
	goto e
}
func Fn3583(m *base.Module, l0 int64, l1 int64) int64 {
	return 0
}
func Fn3585(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d := m.M
	var c, f, a int64
	var g, e int32
	c = 0
	f = m.G0
	a = f - 16
	m.G0 = a
	if base.B2i32(l1&4095 == c)&base.B2i32(l1 != c) == 0 {
		if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(d, uint64(a))) = l1
		m.StepsLeft = b - 1
		Fn427(m, 343872, 757, 343942, a)
		d = m.M
		b = m.StepsLeft
		e = 0
	} else {
		if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(d, uint64(a)+8)) = c
		m.StepsLeft = b - 1
		g = Fn16432(m, l1, 4096, 262160, c)
		d = m.M
		b = m.StepsLeft
		e = g
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return base.I64_extend_i32_s(e)
}
func Fn3587(m *base.Module, l0 int64, l1 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, u, e, v, f, d, w, x, j, g, k, l, c, n, o, p int64
	var q, r, y, i, s int64
	var t, z int32
	h = 0
	u = m.G0
	e = u - 16
	m.G0 = e
	if !guarded && m.MemSize.Load() < uint64(_consts[161]) {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(b, _consts[162]))
	m.StepsLeft = a - 1
	f = Fn3508(m, v, 3520, 8)
	b = m.M
	a = m.StepsLeft
	if f == h {
		s = -12
	} else {
		if base.I32_wrap_i64(int64(1)) != 0 {
			if guarded && uint64(l0+184) >= m.MaxMem || !guarded && uint64(l0+184)|(m.MemSize.Load()-uint64(l0+184+8)) >= 1<<48 {
				panic(oob{})
			}
			d = *(*int64)(unsafe.Add(b, uint64(l0+184)))
			if d == 0 {
				i = h
			} else {
				if guarded && uint64(d+40) >= m.MaxMem || !guarded && uint64(d+40)|(m.MemSize.Load()-uint64(d+40+8)) >= 1<<48 {
					panic(oob{})
				}
				w = *(*int64)(unsafe.Add(b, uint64(d+40)))
				m.StepsLeft = a - 1
				x = Fn1533(m, d)
				b = m.M
				a = m.StepsLeft
				j = 0
				g = d + 16
				if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
					panic(oob{})
				}
				k = *(*int64)(unsafe.Add(b, uint64(g)))
				if k != g {
					l = j
					c = k
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						if guarded && uint64(c+24) >= m.MaxMem || !guarded && uint64(c+24)|(m.MemSize.Load()-uint64(c+24+8)) >= 1<<48 {
							panic(oob{})
						}
						n = *(*int64)(unsafe.Add(b, uint64(c+24)))
						o = l + (int64(uint64(n)>>16)&32767-n&65535)&4294967295
						if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
							panic(oob{})
						}
						p = *(*int64)(unsafe.Add(b, uint64(c)))
						if p != g {
							l = o
							c = p
							continue
						}
						break
						break
					}
					q = o
				} else {
					q = j
				}
				m.StepsLeft = a - 1
				Fn1536(m, d, x)
				b = m.M
				a = m.StepsLeft
				r = base.I64_extend32_s(w - q)
				if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
					panic(oob{})
				}
				y = *(*int64)(unsafe.Add(b, uint64(f)))
				*(*int64)(unsafe.Add(b, uint64(f))) = r + y
				i = r
			}
		} else {
			i = h
		}
		if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(b, uint64(e))) = i
		m.StepsLeft = a - 1
		t = Fn5853(m, l1, 0, 261688, e)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		z = Fn5853(m, l1, t, 261692, 0)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn3483(m, f)
		b = m.M
		a = m.StepsLeft
		s = base.I64_extend_i32_s(t + z)
	}
	m.G0 = e + 16
	m.StepsLeft = a
	return s
}
func Fn3658(m *base.Module, l0 int64) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var e, j, l, h, a, d, n, f, i, g int64
	var k, o int32
	_ = o
	e = l0 + 208
	j = l0 + 216
	m.StepsLeft = c - 1
	l = Fn1533(m, j)
	b = m.M
	c = m.StepsLeft
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+4)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int32)(unsafe.Add(b, uint64(e)))
	if k != -1 {
		*(*int32)(unsafe.Add(b, uint64(e))) = k + 1
	} else {
	}
	h = l0 + 224
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(h)))
	if a != h {
		d = 8
		if guarded && uint64(a-d) >= m.MaxMem || !guarded && uint64(a-d)|(m.MemSize.Load()-uint64(a-d+8)) >= 1<<48 {
			panic(oob{})
		}
		n = *(*int64)(unsafe.Add(b, uint64(a-d)))
		m.StepsLeft = c - 1
		o = Fn1058(m, n, 3, 0)
		b = m.M
		c = m.StepsLeft
		if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
			panic(oob{})
		}
		f = *(*int64)(unsafe.Add(b, uint64(a)))
		i = a + d
		if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
			panic(oob{})
		}
		g = *(*int64)(unsafe.Add(b, uint64(i)))
		if guarded && uint64(f+d) >= m.MaxMem || !guarded && uint64(f+d)|(m.MemSize.Load()-uint64(f+d+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(b, uint64(f+d))) = g
		if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(b, uint64(g))) = f
		*(*int64)(unsafe.Add(b, uint64(a))) = a
		*(*int64)(unsafe.Add(b, uint64(i))) = a
	} else {
	}
	m.StepsLeft = c - 1
	Fn1536(m, j, l)
	b = m.M
	c = m.StepsLeft
	m.StepsLeft = c
	return
}
func Fn3659(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, C, d, h, j, u, e, k, l, p, n, D, E, i, F, v int64
	var s, c, w, G, o, x, f, t, q, H, I, y, J, K, z, r int64
	var L, A, N, B, O int64
	var P, Q, R, S, T, U, V, W int32
	_, _, _, _, _, _ = E, N, O, P, T, V
	g = l0 - 248
	C = m.G0
	d = C - 32
	m.G0 = d
	h = g + 240
	m.StepsLeft = a - 1
	Fn1532(m, h)
	b = m.M
	a = m.StepsLeft
	j = g + 312
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(b, uint64(j)))
	if u != j {
		goto a
	}
b:
	O = 0
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+2)) >= 1<<48 {
		panic(oob{})
	}
	V = int32(base.AtomicRmwAddLane(unsafe.Add(b, uint64(h)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[53]) {
		panic(oob{})
	}
	W = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[54]))))
	if W != 0 {
		goto c
	}
d:
	m.G0 = d + 32
	m.StepsLeft = a
	return
a:
	e = u
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(b, uint64(e)))
	l = 8
	p = e + l
	if !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(b, uint64(p)))
	if guarded && uint64(k+l) >= m.MaxMem || !guarded && uint64(k+l)|(m.MemSize.Load()-uint64(k+l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(k+l))) = n
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(n))) = k
	*(*int64)(unsafe.Add(b, uint64(p))) = 290
	*(*int64)(unsafe.Add(b, uint64(e))) = 256
	if guarded && uint64(g+80) >= m.MaxMem || !guarded && uint64(g+80)|(m.MemSize.Load()-uint64(g+80+8)) >= 1<<48 {
		panic(oob{})
	}
	D = *(*int64)(unsafe.Add(b, uint64(g+80)))
	E = 0
	P = int32(base.AtomicRmwAddLane(unsafe.Add(b, uint64(h)), 65535, base.Ui32(int32(1))))
	i = e - 32
	F = base.I64_div_s(i-D, int64(48))
	if !guarded && m.MemSize.Load() < uint64(_consts[53]) {
		panic(oob{})
	}
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[54]))))
	if Q != 0 {
		goto f
	}
g:
	v = *(*int64)(unsafe.Add(b, uint64(g+184)))
	if v != 0 {
		goto h
	}
i:
	if guarded && uint64(d+16) >= m.MaxMem || !guarded && uint64(d+16)|(m.MemSize.Load()-uint64(d+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(d+16))) = 264280
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(d)+8)) = 328
	*(*int64)(unsafe.Add(b, uint64(d))) = 264183
	m.StepsLeft = a - 1
	Fn1568(m, 264197, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn424(m, 264242, 0)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto b
f:
	m.StepsLeft = a - 1
	Fn227(m, h)
	b = m.M
	a = m.StepsLeft
	goto g
k:
	f = c
	t = s
	q = 256
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = *(*int64)(unsafe.Add(b, uint64(g+192)))
	if guarded && uint64(f+24) >= m.MaxMem || !guarded && uint64(f+24)|(m.MemSize.Load()-uint64(f+24+8)) >= 1<<48 {
		panic(oob{})
	}
	I = *(*int64)(unsafe.Add(b, uint64(f+24)))
	y = t - I
	if !guarded && uint64(f+40)|(m.MemSize.Load()-uint64(f+40+8)) >= 1<<48 {
		panic(oob{})
	}
	J = *(*int64)(unsafe.Add(b, uint64(f+40)))
	K = *(*int64)(unsafe.Add(b, uint64(f+32)))
	z = K - y
	if uint64(z) < uint64(q) {
		goto m
	}
	r = q
n:
	m.StepsLeft = a - 1
	R = Fn8427(m, H, (y+J)<<3, r<<3, 3072)
	b = m.M
	a = m.StepsLeft
	if R == 0 {
		goto o
	}
p:
	m.StepsLeft = a - 1
	Fn1532(m, i)
	b = m.M
	a = m.StepsLeft
	S = 0
	if guarded && uint64(e-26) >= m.MaxMem || !guarded && uint64(e-26)|(m.MemSize.Load()-uint64(e-26+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(e-26))) = uint8(S)
	m.StepsLeft = a - 1
	Fn3649(m, g, i)
	b = m.M
	a = m.StepsLeft
	N = 0
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+2)) >= 1<<48 {
		panic(oob{})
	}
	T = int32(base.AtomicRmwAddLane(unsafe.Add(b, uint64(i)), 65535, base.Ui32(int32(1))))
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[54]))))
	if U != 0 {
		goto q
	}
r:
	m.StepsLeft = a - 1
	Fn1532(m, h)
	b = m.M
	a = m.StepsLeft
	B = *(*int64)(unsafe.Add(b, uint64(j)))
	if B != j {
		e = B
		goto e
	}
	goto j
h:
	s = F << 8 & 4294967040
	c = v
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if guarded && uint64(c+24) >= m.MaxMem || !guarded && uint64(c+24)|(m.MemSize.Load()-uint64(c+24+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(b, uint64(c+24)))
	if uint64(s) < uint64(w) {
		goto t
	}
	if !guarded && uint64(c+32)|(m.MemSize.Load()-uint64(c+32+8)) >= 1<<48 {
		panic(oob{})
	}
	G = *(*int64)(unsafe.Add(b, uint64(c+32)))
	if uint64(s) < uint64(G+w) {
		goto k
	}
	o = 8
u:
	if guarded && uint64(o+c) >= m.MaxMem || !guarded && uint64(o+c)|(m.MemSize.Load()-uint64(o+c+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(b, uint64(o+c)))
	if x != 0 {
		c = x
		goto s
	}
	goto i
t:
	o = 16
	goto u
m:
	r = z
	goto n
o:
	m.StepsLeft = a - 1
	L = Fn16376(m, f)
	b = m.M
	a = m.StepsLeft
	A = q - r
	if A != 0 {
		f = L
		t = t + r
		q = A
		goto l
	}
	goto p
q:
	m.StepsLeft = a - 1
	Fn227(m, i)
	b = m.M
	a = m.StepsLeft
	goto r
c:
	m.StepsLeft = a - 1
	Fn227(m, h)
	b = m.M
	a = m.StepsLeft
	goto d
}
func Fn3660(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, u, v, l, n, b, h, w, x, i, j, o, p, e, f, y int64
	var z, q, g, r, A, s int64
	var B, C, k, t, D, E, F, G int32
	_, _, _, _, _ = z, A, B, E, G
	d = l0 - 280
	if guarded && uint64(d+160) >= m.MaxMem || !guarded && uint64(d+160)|(m.MemSize.Load()-uint64(d+160+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(c, uint64(d+160)))
	v = base.I64_div_s(u&-4611686018427387905, int64(256))
	l = d + 104
	m.StepsLeft = a - 1
	n = Fn3639(m, d, l)
	c = m.M
	a = m.StepsLeft
	if n == 0 {
		goto b
	}
	if guarded {
		if uint64(l0)+uint64(_consts[163]) >= m.MaxMem {
			panic(oob{})
		}
	}
	b = n
	h = v
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !guarded && uint64(d+80)|(m.MemSize.Load()-uint64(d+80+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(c, uint64(d+80)))
	x = base.I64_div_s(b-w, int64(48))
	i = x << 8 & 4294967040
	if guarded && uint64(d+76) >= m.MaxMem || !guarded && uint64(d+76)|(m.MemSize.Load()-uint64(d+76+4)) >= 1<<48 {
		panic(oob{})
	}
	j = int64(*(*uint32)(unsafe.Add(c, uint64(d+76))))
	if uint64(i) < uint64(j) {
		goto d
	}
e:
	if guarded && uint64(b+6) >= m.MaxMem || !guarded && uint64(b+6)|(m.MemSize.Load()-uint64(b+6+1)) >= 1<<48 {
		panic(oob{})
	}
	D = int32(*(*uint8)(unsafe.Add(c, uint64(b+6))))
	if D == 0 {
		goto f
	}
g:
	A = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+2)) >= 1<<48 {
		panic(oob{})
	}
	E = int32(base.AtomicRmwAddLane(unsafe.Add(c, uint64(b)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[53]) {
		panic(oob{})
	}
	F = int32(atomic.LoadUint32((*uint32)(unsafe.Add(c, _consts[54]))))
	if F != 0 {
		goto h
	}
i:
	if h < 2 {
		goto b
	}
	m.StepsLeft = a - 1
	G = Fn1109(m)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	s = Fn3639(m, d, l)
	c = m.M
	a = m.StepsLeft
	if s != 0 {
		b = s
		h = h - 1
		goto c
	}
b:
	m.StepsLeft = a
	return
d:
	o = i + 256
	if uint64(o) < uint64(j) {
		goto j
	}
	p = j
k:
	if guarded {
		if uint64(b)+8 >= m.MaxMem {
			panic(oob{})
		}
	}
	e = i
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !guarded && uint64(b+8)|(m.MemSize.Load()-uint64(b+8+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(c, uint64(b+8)))
	if f == 0 {
		g = 1
		goto a
	}
	if guarded && uint64(f+e&255<<3) >= m.MaxMem || !guarded && uint64(f+e&255<<3)|(m.MemSize.Load()-uint64(f+e&255<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(c, uint64(f+e&255<<3)))
	if y&-1152921504606846973 != 2 {
		g = 1
		goto a
	}
	z = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+2)) >= 1<<48 {
		panic(oob{})
	}
	B = int32(base.AtomicRmwAddLane(unsafe.Add(c, uint64(b)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[53]) {
		panic(oob{})
	}
	C = int32(atomic.LoadUint32((*uint32)(unsafe.Add(c, _consts[54]))))
	if C != 0 {
		goto m
	}
n:
	q = 1
	m.StepsLeft = a - 1
	k = Fn3647(m, d, e, q)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1532(m, b)
	c = m.M
	a = m.StepsLeft
	if k == 0 {
		g = q
		goto a
	}
	t = k >> 31
	g = base.I64_extend_i32_s(k ^ t - t)
a:
	r = g + e
	if uint64(r) < uint64(p) {
		e = r
		goto l
	}
	goto e
j:
	p = o
	goto k
m:
	m.StepsLeft = a - 1
	Fn227(m, b)
	c = m.M
	a = m.StepsLeft
	goto n
f:
	m.StepsLeft = a - 1
	Fn3663(m, d, b)
	c = m.M
	a = m.StepsLeft
	goto g
h:
	m.StepsLeft = a - 1
	Fn227(m, b)
	c = m.M
	a = m.StepsLeft
	goto i
}
func Fn3669(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, d, b, e int64
	c = 12024432
	d = 0
	b = m.G1
	if !guarded && m.MemSize.Load() < uint64(_consts[164]) {
		panic(oob{})
	}
	e = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(m.M, _consts[165])), base.Ui64(b), base.Ui64(d)))
	if e != b {
		m.StepsLeft = a - 1
		Fn1492(m, c)
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn3673(m *base.Module, l0 int64) {
	a := m.M
	if guarded && uint64(l0+184) >= m.MaxMem || !guarded && uint64(l0+184)|(m.MemSize.Load()-uint64(l0+184+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+184))) = 0
	return
}
func Fn3691(m *base.Module, l0 int64, l1 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, u, e, r, g, h, o, i, j, v, k, w, x, s, y, t int64
	var d, q, z, A, B, C, D, f, l, p, n int64
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, uint64(l1)))
	u = m.G0
	e = u - 16
	m.G0 = e
	if c != 0 {
		m.StepsLeft = b - 1
		Fn1488(m, 12025056)
		a = m.M
		b = m.StepsLeft
		r = 12025080
		m.StepsLeft = b - 1
		Fn1488(m, r)
		a = m.M
		b = m.StepsLeft
		g = c + 112
		if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
			panic(oob{})
		}
		h = *(*int64)(unsafe.Add(a, uint64(g)))
		o = c + 120
		if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+8)) >= 1<<48 {
			panic(oob{})
		}
		i = *(*int64)(unsafe.Add(a, uint64(o)))
		if guarded && uint64(h+8) >= m.MaxMem || !guarded && uint64(h+8)|(m.MemSize.Load()-uint64(h+8+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(h+8))) = i
		if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(i))) = h
		*(*int64)(unsafe.Add(a, uint64(o))) = 290
		*(*int64)(unsafe.Add(a, uint64(g))) = 256
		j = c + 56
		if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
			panic(oob{})
		}
		v = *(*int64)(unsafe.Add(a, uint64(j)))
		k = v + 328
		if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+8)) >= 1<<48 {
			panic(oob{})
		}
		w = *(*int64)(unsafe.Add(a, uint64(k)))
		m.StepsLeft = b - 1
		Fn1491(m, r)
		a = m.M
		b = m.StepsLeft
		if k == w {
			x = *(*int64)(unsafe.Add(a, uint64(j)))
			m.StepsLeft = b - 1
			Fn10041(m, x, 2225704)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		m.StepsLeft = b - 1
		Fn1491(m, 12025056)
		a = m.M
		b = m.StepsLeft
		if guarded && uint64(c+40) >= m.MaxMem || !guarded && uint64(c+40)|(m.MemSize.Load()-uint64(c+40+8)) >= 1<<48 {
			panic(oob{})
		}
		s = *(*int64)(unsafe.Add(a, uint64(c+40)))
		if s != 0 {
			y = *(*int64)(unsafe.Add(a, uint64(c+56)))
			if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+16)) >= 1<<48 {
				panic(oob{})
			}
			*(*int64)(unsafe.Add(a, uint64(e)+8)) = c + 80
			*(*int64)(unsafe.Add(a, uint64(e))) = 266372
			m.StepsLeft = b - 1
			Fn10037(m, y, 266360, e)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
			panic(oob{})
		}
		t = *(*int64)(unsafe.Add(a, uint64(c)))
		if c != t {
			d = t
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
					panic(oob{})
				}
				q = *(*int64)(unsafe.Add(a, uint64(d)))
				if base.B2i32(s != 0) == 0 {
					z = *(*int64)(unsafe.Add(a, uint64(c+56)))
					A = int64(*(*uint32)(unsafe.Add(a, uint64(c+68))))
					if !guarded && uint64(d+16)|(m.MemSize.Load()-uint64(d+16+8)) >= 1<<48 {
						panic(oob{})
					}
					B = *(*int64)(unsafe.Add(a, uint64(d+16)))
					if !guarded && uint64(d+24)|(m.MemSize.Load()-uint64(d+24+8)) >= 1<<48 {
						panic(oob{})
					}
					C = *(*int64)(unsafe.Add(a, uint64(d+24)))
					m.StepsLeft = b - 1
					Fn1843(m, z, A, B, C, 0)
					a = m.M
					b = m.StepsLeft
					D = *(*int64)(unsafe.Add(a, uint64(d)))
					f = D
				} else {
					f = q
				}
				l = 8
				p = d + l
				if !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+8)) >= 1<<48 {
					panic(oob{})
				}
				n = *(*int64)(unsafe.Add(a, uint64(p)))
				if guarded && uint64(f+l) >= m.MaxMem || !guarded && uint64(f+l)|(m.MemSize.Load()-uint64(f+l+8)) >= 1<<48 {
					panic(oob{})
				}
				*(*int64)(unsafe.Add(a, uint64(f+l))) = n
				if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+8)) >= 1<<48 {
					panic(oob{})
				}
				*(*int64)(unsafe.Add(a, uint64(n))) = f
				*(*int64)(unsafe.Add(a, uint64(p))) = 290
				*(*int64)(unsafe.Add(a, uint64(d))) = 256
				m.StepsLeft = b - 1
				Fn3483(m, d)
				a = m.M
				b = m.StepsLeft
				if q != c {
					d = q
					continue
				}
				break
				break
			}
		} else {
		}
		m.StepsLeft = b - 1
		Fn3483(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.G0 = e + 16
	m.StepsLeft = b
	return
}
func Fn3700(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn3701(m, l0, l1, l2, l3, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn3702(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn3701(m, l0, l1, l2, l3, 1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn3762(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	l := m.M
	var o, x, c, r, j, y, d, s, z, p, h, t, b, u, k, n int64
	var e, i, q, v int64
	var w, f, g int32
	o = base.I64_extend_i32_u(l0)
	x = 2225744
	w = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = 3
	f = w
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = c & 3
	if r == 0 {
		goto h
	}
	if c&17179869180 == 0 {
		goto b
	}
	if uint64(c) < 18446744073709535238 {
		goto b
	}
	if r != 2 {
		goto b
	}
	e = 0
	i = c
	g = f
a:
	if e != 1030 {
		goto i
	}
	q = 0
j:
	v = q - 1026
	if 4 < uint64(v) {
		goto c
	}
	switch base.I32_wrap_i64(v) - 1 {
	case 0, 1, 2:
		goto c
	case 3:
		c = i
		f = g
		goto g
	default:
		w = g
		goto f
	}
k:
	m.StepsLeft = a
	return q
d:
	if uint64(h) < 4097 {
		e = h
		i = p
		g = f
		goto a
	}
	if h&3 != 2 {
		e = h
		i = p
		g = f
		goto a
	}
	t = h
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b = t - 2
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	u = int64(*(*uint8)(unsafe.Add(l, uint64(b))))
	k = int64(uint64(o) >> (uint(u) % 64))
	if guarded && uint64(b+k&63<<3+40) >= m.MaxMem || !guarded && uint64(b+k&63<<3+40)|(m.MemSize.Load()-uint64(b+k&63<<3+40+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(l, uint64(b+k&63<<3+40)))
	if u == 0 {
		goto e
	}
	if uint64(n) < 4097 {
		goto e
	}
	if n&3 == 2 {
		t = n
		goto l
	}
e:
	e = n
	i = b
	g = base.I32_wrap_i64(k) & 63
	goto a
h:
	if c == 0 {
		goto m
	}
	j = c + base.I64_extend_i32_u(f)&255<<3 + 40
n:
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(l, uint64(j)))
	p = c
	h = y
	goto d
m:
	j = x
	goto n
b:
	if !guarded && m.MemSize.Load() < uint64(_consts[166]) {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(l, _consts[167]))
	if base.B2i32(4097 <= uint64(d))&base.B2i32(d&3 == 2) == 0 {
		goto o
	}
	if guarded && uint64(d-2) >= m.MaxMem || !guarded && uint64(d-2)|(m.MemSize.Load()-uint64(d-2+1)) >= 1<<48 {
		panic(oob{})
	}
	z = int64(*(*uint8)(unsafe.Add(l, uint64(d-2))))
	if !(uint64(int64(uint64(o)>>(uint(z)%64))) <= 63) {
		e = 0
		i = 1
		g = f
		goto a
	}
p:
	p = 0
	h = d
	goto d
o:
	s = 0
	if o == s {
		goto p
	}
	e = s
	i = 1
	g = f
	goto a
c:
	goto k
i:
	q = e
	goto j
}
func Fn3776(m *base.Module, l0 int64) {
	a := m.M
	if guarded && uint64(l0+2176) >= m.MaxMem || !guarded && uint64(l0+2176)|(m.MemSize.Load()-uint64(l0+2176+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+2176))) = 1
	return
}
func Fn3798(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+256) >= m.MaxMem || !guarded && uint64(l0+256)|(m.MemSize.Load()-uint64(l0+256+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+256)))
	return a << 12
}
func Fn3799(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int64
	if guarded && uint64(l0+24) >= m.MaxMem || !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+24)))
	if guarded && uint64(a+136) >= m.MaxMem || !guarded && uint64(a+136)|(m.MemSize.Load()-uint64(a+136+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(a+136))) = -1
	return 0
}
func Fn3816(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+448) >= m.MaxMem || !guarded && uint64(l0+448)|(m.MemSize.Load()-uint64(l0+448+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+448)))
	return a << 12
}
func Fn3842(m *base.Module, l0 int64, l1 int32) int32 {
	b := m.M
	var a int64
	if guarded && uint64(l0+40) >= m.MaxMem || !guarded && uint64(l0+40)|(m.MemSize.Load()-uint64(l0+40+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+40)))
	return base.B2i32(a != 0)
}
func Fn3919(m *base.Module, l0 int64, l1 int64, l2 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn4838(m, l0 - -64, l1, l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn3942(m *base.Module, l0 int64, l1 int64, l2 int32) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+104) >= m.MaxMem || !guarded && uint64(l0+104)|(m.MemSize.Load()-uint64(l0+104+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+104)))
	return a
}
func Fn3987(m *base.Module, l0 int64, l1 int64) {
	a := m.M
	if guarded && uint64(l0+192) >= m.MaxMem || !guarded && uint64(l0+192)|(m.MemSize.Load()-uint64(l0+192+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+192))) = l1
	return
}
func Fn4000(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn3997(m, l0-136)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn4018(m *base.Module, l0 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, s, i, f, g, j, h, c, k, d, l, t, u, n, v, o int64
	var w, p int64
	var q, r, x, y int32
	_, _ = t, x
	e = l0 + 152
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	s = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(e))), base.Ui64(int64(-256))))
	if s&-253 == 258 {
		goto b
	}
c:
	i = l0 + 184
	q = 1
	if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+4)) >= 1<<48 {
		panic(oob{})
	}
	r = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(i))), base.Ui32(q)))
	if r != q {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1532(m, 12029504)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(a, uint64(l0)))
	g = 8
	j = l0 + g
	h = *(*int64)(unsafe.Add(a, uint64(j)))
	if guarded && uint64(f+g) >= m.MaxMem || !guarded && uint64(f+g)|(m.MemSize.Load()-uint64(f+g+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f+g))) = h
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h))) = f
	*(*int64)(unsafe.Add(a, uint64(l0))) = l0
	*(*int64)(unsafe.Add(a, uint64(j))) = l0
	if !guarded && uint64(l0+280)|(m.MemSize.Load()-uint64(l0+280+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, uint64(l0+280)))
	if c != 0 {
		goto e
	}
f:
	t = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[168]) {
		panic(oob{})
	}
	x = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[169]), 65535, base.Ui32(int32(1))))
	y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[54]))))
	if y != 0 {
		goto g
	}
h:
	if !guarded && uint64(l0+1144)|(m.MemSize.Load()-uint64(l0+1144+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(a, uint64(l0+1144)))
	if u != 0 {
		goto i
	}
j:
	if !guarded && uint64(l0+1192)|(m.MemSize.Load()-uint64(l0+1192+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, uint64(l0+1192)))
	if v != 0 {
		goto k
	}
l:
	w = *(*int64)(unsafe.Add(a, uint64(l0+232)))
	if w != 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn1759(m, l0+1240, 2003)
	a = m.M
	b = m.StepsLeft
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn1518(m, e)
	a = m.M
	b = m.StepsLeft
	goto c
d:
	if 0 < r {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8760(m, i, 3)
	a = m.M
	b = m.StepsLeft
	goto a
e:
	k = l0 + 272
	d = *(*int64)(unsafe.Add(a, uint64(k)))
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c))) = d
	if d != 0 {
		goto o
	}
p:
	l = 0
	*(*int64)(unsafe.Add(a, uint64(l0+280))) = l
	*(*int64)(unsafe.Add(a, uint64(k))) = l
	goto f
o:
	if guarded && uint64(d+8) >= m.MaxMem || !guarded && uint64(d+8)|(m.MemSize.Load()-uint64(d+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+8))) = c
	goto p
g:
	m.StepsLeft = b - 1
	Fn227(m, 12029504)
	a = m.M
	b = m.StepsLeft
	goto h
i:
	n = 0
	m.StepsLeft = b - 1
	Fn427(m, 272237, 422, n, n)
	a = m.M
	b = m.StepsLeft
	goto j
k:
	o = 0
	m.StepsLeft = b - 1
	Fn427(m, 272237, 423, o, o)
	a = m.M
	b = m.StepsLeft
	goto l
m:
	p = 0
	m.StepsLeft = b - 1
	Fn427(m, 272237, 424, p, p)
	a = m.M
	b = m.StepsLeft
	goto n
}
func Fn4019(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn4020(m, l0, l1, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn4045(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn4044(m, l0, l1, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn4058(m *base.Module, l0 int32, l1 int64, l2 int64) int64 {
	return l2
}
func Fn4059(m *base.Module, l0 int32, l1 int64) int32 {
	var k uint32
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f := m.M
	var b, g, h int64
	var i, c, e, d, j int32
	if l1 == 0 {
		goto a
	}
	b = l1 + 56
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+4)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int32)(unsafe.Add(f, uint64(b)))
	if i != 0 {
		goto b
	}
c:
	d = 0
d:
	if d+1|d < 0 {
		goto e
	}
f:
	if d != 0 {
		goto g
	}
	g = 0
h:
	h = g
i:
	if h == 0 {
		goto j
	}
	j = 0
k:
	m.StepsLeft = a
	return j
a:
	h = 0
	goto i
b:
	c = i
l:
	k++
	if k&16383 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(f, uint64(b))), base.Ui32(c), base.Ui32(c+1)))
	if e == c {
		d = c
		goto d
	}
	if e != 0 {
		c = e
		goto l
	}
	goto c
e:
	m.StepsLeft = a - 1
	Fn8760(m, b, 0)
	f = m.M
	a = m.StepsLeft
	goto f
g:
	g = l1
	goto h
j:
	j = -1
	goto k
}
func Fn4065(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l0 != 0 {
		m.StepsLeft = a - 1
		Fn16290(m, l0)
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn4068(m *base.Module, l0 int32, l1 int64, l2 int64) int64 {
	return 0
}
func Fn4138(m *base.Module, l0 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, e, q, c, j, r, s, k, t, u, v, w, x int64
	var f, l, d, g, n, o, h, y, z, A, B, i int32
	if guarded && uint64(l0+800) >= m.MaxMem || !guarded && uint64(l0+800)|(m.MemSize.Load()-uint64(l0+800+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(b, uint64(l0+800)))
	f = 0
	e = 0
	q = m.G0
	c = q - 32
	m.G0 = c
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(c)+24)) = e
	*(*int64)(unsafe.Add(b, uint64(c)+16)) = e
	*(*int64)(unsafe.Add(b, uint64(c)+8)) = e
	j = c + 16
	m.StepsLeft = a - 1
	l = Fn4135(m, j, f)
	b = m.M
	a = m.StepsLeft
	if l != 0 {
		o = l
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn4488(m, f)
	b = m.M
	a = m.StepsLeft
	if d < 0 {
		goto c
	}
	m.StepsLeft = a - 1
	g = Fn4488(m, f)
	b = m.M
	a = m.StepsLeft
	if 0 <= g {
		goto d
	}
	m.StepsLeft = a - 1
	Fn4489(m, d)
	b = m.M
	a = m.StepsLeft
	n = g
e:
	r = *(*int64)(unsafe.Add(b, uint64(j)))
	m.StepsLeft = a - 1
	Fn3992(m, r)
	b = m.M
	a = m.StepsLeft
	s = *(*int64)(unsafe.Add(b, uint64(c+24)))
	m.StepsLeft = a - 1
	Fn3992(m, s)
	b = m.M
	a = m.StepsLeft
	o = n
b:
	h = o
f:
	if h != 0 {
		i = h
		goto a
	}
	k = 8
	m.StepsLeft = a - 1
	t = Fn8767(m, p, c+k, k)
	b = m.M
	a = m.StepsLeft
	if t != 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(b, uint64(c)+8))
	w = *(*int64)(unsafe.Add(b, uint64(c)+16))
	m.StepsLeft = a - 1
	Fn4490(m, A, w)
	b = m.M
	a = m.StepsLeft
	B = *(*int32)(unsafe.Add(b, uint64(c)+12))
	x = *(*int64)(unsafe.Add(b, uint64(c)+24))
	m.StepsLeft = a - 1
	Fn4490(m, B, x)
	b = m.M
	a = m.StepsLeft
	i = 0
a:
	m.G0 = c + 32
	m.StepsLeft = a
	return base.I64_extend_i32_s(i)
c:
	n = d
	goto e
d:
	*(*int32)(unsafe.Add(b, uint64(c+8))) = d
	*(*int32)(unsafe.Add(b, uint64(c+12))) = g
	h = 0
	goto f
g:
	u = *(*int64)(unsafe.Add(b, uint64(c)+16))
	m.StepsLeft = a - 1
	Fn3992(m, u)
	b = m.M
	a = m.StepsLeft
	v = *(*int64)(unsafe.Add(b, uint64(c)+24))
	m.StepsLeft = a - 1
	Fn3992(m, v)
	b = m.M
	a = m.StepsLeft
	y = *(*int32)(unsafe.Add(b, uint64(c)+8))
	m.StepsLeft = a - 1
	Fn4489(m, y)
	b = m.M
	a = m.StepsLeft
	z = *(*int32)(unsafe.Add(b, uint64(c)+12))
	m.StepsLeft = a - 1
	Fn4489(m, z)
	b = m.M
	a = m.StepsLeft
	i = -14
	goto a
}
func Fn4352(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, g, e, l, n, i, d, f, o, j, k int64
	var p, q, r, s, t int32
	_, _, _ = o, p, s
	h = m.G0
	c = h - 80
	m.G0 = c
	g = c + 24
	if guarded {
		if uint64(h)+uint64(_consts[170]) >= m.MaxMem {
			panic(oob{})
		}
	}
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = 0
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+80)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(c)+72)) = e
	*(*int64)(unsafe.Add(b, uint64(c)+64)) = e
	*(*int64)(unsafe.Add(b, uint64(c)+56)) = e
	*(*int64)(unsafe.Add(b, uint64(c)+48)) = e
	*(*int64)(unsafe.Add(b, uint64(c)+40)) = e
	*(*int64)(unsafe.Add(b, uint64(c)+24)) = g
	*(*int64)(unsafe.Add(b, uint64(c)+8)) = l0
	*(*int64)(unsafe.Add(b, uint64(c)+16)) = e
	*(*int64)(unsafe.Add(b, uint64(c)+32)) = g
	m.StepsLeft = a - 1
	Fn4350(m, l0, c+8, 2070)
	b = m.M
	a = m.StepsLeft
	l = *(*int64)(unsafe.Add(b, uint64(c)+24))
	if l != g {
		goto b
	}
	m.StepsLeft = a - 1
	p = Fn1109(m)
	b = m.M
	a = m.StepsLeft
	n = *(*int64)(unsafe.Add(b, uint64(c)+16))
	if n == 0 {
		goto c
	}
	i = 0
	*(*int64)(unsafe.Add(b, uint64(c)+16)) = i
	m.StepsLeft = a - 1
	Fn4350(m, l0, c+8, 2071)
	b = m.M
	a = m.StepsLeft
	d = *(*int64)(unsafe.Add(b, uint64(c)+16))
	if d == i {
		goto b
	}
	f = d + 128
	m.StepsLeft = a - 1
	Fn1532(m, f)
	b = m.M
	a = m.StepsLeft
	if guarded && uint64(d+132) >= m.MaxMem || !guarded && uint64(d+132)|(m.MemSize.Load()-uint64(d+132+4)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int32)(unsafe.Add(b, uint64(d+132)))
	if q == -128 {
		goto d
	}
	j = d
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	k = Fn4331(m, j)
	b = m.M
	a = m.StepsLeft
	if k != 0 {
		j = k
		goto e
	}
b:
	m.StepsLeft = a - 1
	Fn4340(m, g)
	b = m.M
	a = m.StepsLeft
	goto a
f:
	m.StepsLeft = a
	return
c:
	m.G0 = c + 80
	goto f
d:
	m.StepsLeft = a - 1
	r = Fn4357(m, d, c+40)
	b = m.M
	a = m.StepsLeft
	o = 0
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+2)) >= 1<<48 {
		panic(oob{})
	}
	s = int32(base.AtomicRmwAddLane(unsafe.Add(b, uint64(f)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[53]) {
		panic(oob{})
	}
	t = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[54]))))
	if t != 0 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	Fn4340(m, g)
	b = m.M
	a = m.StepsLeft
	if r == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1372(m, c+48)
	b = m.M
	a = m.StepsLeft
	goto a
g:
	m.StepsLeft = a - 1
	Fn227(m, f)
	b = m.M
	a = m.StepsLeft
	goto h
}
func Fn4365(m *base.Module, l0 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn4364(m, l0, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn4379(m *base.Module, l0 int64, l1 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn4375(m, l0, l1, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn4391(m *base.Module, l0 int64) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	b := m.M
	var h, k, l, g, i, e, n, f int32
	var o, a, j, c, p int64
	h = 0
	o = m.G0
	a = o - 16
	m.G0 = a
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint64(l0))))
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(a)+12)) = h
	*(*int64)(unsafe.Add(b, uint64(a))) = 0
	m.StepsLeft = d - 1
	j = Fn8791(m, l0+base.I64_extend_i32_u(base.B2i32(k == 43)), a+12)
	b = m.M
	d = m.StepsLeft
	l = *(*int32)(unsafe.Add(b, uint64(a)+12))
	m.StepsLeft = d - 1
	g = Fn8792(m, j, l, a, 2147483647)
	b = m.M
	d = m.StepsLeft
	if g < h {
		f = -34
	} else {
		i = -22
		if g == 0 {
			f = i
		} else {
			c = j + base.I64_extend_i32_u(g)
			if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+1)) >= 1<<48 {
				panic(oob{})
			}
			e = int32(*(*uint8)(unsafe.Add(b, uint64(c))))
			if guarded && uint64(c+base.I64_extend_i32_u(base.B2i32(e == 10))) >= m.MaxMem || !guarded && uint64(c+base.I64_extend_i32_u(base.B2i32(e == 10)))|(m.MemSize.Load()-uint64(c+base.I64_extend_i32_u(base.B2i32(e == 10))+1)) >= 1<<48 {
				panic(oob{})
			}
			n = int32(*(*uint8)(unsafe.Add(b, uint64(c+base.I64_extend_i32_u(base.B2i32(e == 10))))))
			if n != 0 {
				f = i
			} else {
				p = *(*int64)(unsafe.Add(b, uint64(a)))
				if !guarded && m.MemSize.Load() < uint64(_consts[171]) {
					panic(oob{})
				}
				*(*int64)(unsafe.Add(b, _consts[172])) = p
				f = 0
			}
		}
	}
	m.G0 = a + 16
	m.StepsLeft = d
	return base.B2i32(f == 0)
}
func Fn4395(m *base.Module, l0 int64, l1 int64) int32 {
	return -6
}
func Fn4396(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	if !guarded && m.MemSize.Load() < uint64(_consts[173]) {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, _consts[174]))
	m.StepsLeft = a - 1
	Fn3513(m, c, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn4407(m *base.Module, l0 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, i, o int32
	var c, e, f, g, p, d, q, h int64
	if guarded && uint64(l0+144) >= m.MaxMem || !guarded && uint64(l0+144)|(m.MemSize.Load()-uint64(l0+144+2)) >= 1<<48 {
		panic(oob{})
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint64(l0+144))))
	if j&4594 != 0 {
		goto a
	}
	if !guarded && uint64(l0+312)|(m.MemSize.Load()-uint64(l0+312+4)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int32)(unsafe.Add(a, uint64(l0+312)))
	if k != 0 {
		goto a
	}
	if guarded && uint64(l0+40) >= m.MaxMem || !guarded && uint64(l0+40)|(m.MemSize.Load()-uint64(l0+40+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, uint64(l0+40)))
	if guarded && uint64(c+123) >= m.MaxMem || !guarded && uint64(c+123)|(m.MemSize.Load()-uint64(c+123+1)) >= 1<<48 {
		panic(oob{})
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint64(c+123))))
	if l&64 == 0 {
		goto a
	}
	if !guarded && uint64(l0+360)|(m.MemSize.Load()-uint64(l0+360+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, uint64(l0+360)))
	if e != 0 {
		goto b
	}
c:
	m.StepsLeft = b - 1
	n = Fn3151(m, c+1192, l0+232)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
b:
	if e&1 == 0 {
		goto a
	}
	if base.B2i32(e&3 != 2)|base.B2i32(uint64(e) < 4097) == 0 {
		goto a
	}
	goto c
d:
	i = m.G2
	m.G2 = 0
	f = m.G1
	if guarded && uint64(f+12) >= m.MaxMem || !guarded && uint64(f+12)|(m.MemSize.Load()-uint64(f+12+4)) >= 1<<48 {
		panic(oob{})
	}
	g = int64(*(*uint32)(unsafe.Add(a, uint64(f+12))))
	if guarded && uint64(g<<3+12018992) >= m.MaxMem || !guarded && uint64(g<<3+12018992)|(m.MemSize.Load()-uint64(g<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, uint64(g<<3+12018992)))
	d = p + 110520
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(a, uint64(d)))
	*(*int64)(unsafe.Add(a, uint64(d))) = q + 1
	if i != 1 {
		goto e
	}
	h = m.G3
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+4)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int32)(unsafe.Add(a, uint64(h)))
	if o != 0 {
		m.StepsLeft = b - 1
		Fn166(m)
		a = m.M
		b = m.StepsLeft
		goto a
	}
e:
	m.G2 = i
	goto a
}
func Fn4438(m *base.Module, l0 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, d, l, e, t, o, u, b, h, v, f, i, w, j, p int64
	var x, y, z, A, B, q, n, g, r, C, D, E, k int32
	s = m.G0
	d = s - 80
	m.G0 = d
	if guarded && uint64(l0+32) >= m.MaxMem || !guarded && uint64(l0+32)|(m.MemSize.Load()-uint64(l0+32+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, uint64(l0+32)))
	if !guarded && uint64(l0+72)|(m.MemSize.Load()-uint64(l0+72+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, uint64(l0+72)))
	if guarded && uint64(e+48) >= m.MaxMem || !guarded && uint64(e+48)|(m.MemSize.Load()-uint64(e+48+8)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(a, uint64(e+48)))
	if l == t {
		b = l
		goto c
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[175]) {
		panic(oob{})
	}
	x = int32(*(*uint8)(unsafe.Add(a, _consts[176])))
	if x != 0 {
		b = l
		goto c
	}
	y = 1
	*(*uint8)(unsafe.Add(a, _consts[176])) = uint8(y)
	o = 0
	m.StepsLeft = c - 1
	Fn427(m, 279147, 1365, o, o)
	a = m.M
	c = m.StepsLeft
	u = *(*int64)(unsafe.Add(a, uint64(l0+32)))
	b = u
c:
	if guarded && uint64(b+5) >= m.MaxMem || !guarded && uint64(b+5)|(m.MemSize.Load()-uint64(b+5+1)) >= 1<<48 {
		panic(oob{})
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint64(b+5))))
	if z&16 != 0 {
		goto a
	}
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+2)) >= 1<<48 {
		panic(oob{})
	}
	A = int32(*(*int16)(unsafe.Add(a, uint64(b))))
	if -28673 < A {
		goto a
	}
	if guarded && uint64(l0 - -64) >= m.MaxMem || !guarded && uint64(l0 - -64)|(m.MemSize.Load()-uint64(l0 - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(l0 - -64)))
	if guarded && uint64(h+24) >= m.MaxMem || !guarded && uint64(h+24)|(m.MemSize.Load()-uint64(h+24+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, uint64(h+24)))
	f = *(*int64)(unsafe.Add(a, uint64(e+48)))
	if guarded && uint64(f+5) >= m.MaxMem || !guarded && uint64(f+5)|(m.MemSize.Load()-uint64(f+5+1)) >= 1<<48 {
		panic(oob{})
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint64(f+5))))
	if B&16 != 0 {
		goto d
	}
	m.StepsLeft = c - 1
	q = Fn4460(m, v, f)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	n = Fn7984(m, e)
	a = m.M
	c = m.StepsLeft
	if n < 0 {
		k = n
		goto b
	}
	if n != 0 {
		goto e
	}
	g = q
f:
	if g < 0 {
		goto g
	}
	if g == 0 {
		goto d
	}
	if guarded && uint64(l0 - -64) >= m.MaxMem || !guarded && uint64(l0 - -64)|(m.MemSize.Load()-uint64(l0 - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(a, uint64(l0 - -64)))
	if guarded && uint64(i+24) >= m.MaxMem || !guarded && uint64(i+24)|(m.MemSize.Load()-uint64(i+24+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, uint64(i+24)))
	base.MemoryFill64(m, d, int32(0), int64(80))
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d))) = g | 512
	m.StepsLeft = c - 1
	r = Fn4464(m, w, e, d, 0)
	a = m.M
	c = m.StepsLeft
	if r != 0 {
		k = r
		goto b
	}
d:
	C = int32(*(*uint8)(unsafe.Add(a, uint64(b)+1)))
	if C&12 != 0 {
		goto a
	}
	if !guarded && uint64(b+40)|(m.MemSize.Load()-uint64(b+40+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(a, uint64(b+40)))
	if guarded && uint64(j+123) >= m.MaxMem || !guarded && uint64(j+123)|(m.MemSize.Load()-uint64(j+123+1)) >= 1<<48 {
		panic(oob{})
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint64(j+123))))
	if D&16 == 0 {
		goto a
	}
	p = b + 4
	E = *(*int32)(unsafe.Add(a, uint64(p)))
	*(*int32)(unsafe.Add(a, uint64(p))) = E | 4096
a:
	k = 0
b:
	m.G0 = d + 80
	m.StepsLeft = c
	return k
e:
	g = q | 16384
	goto f
g:
	k = g
	goto b
}
func Fn4441(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn4442(m, l0, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn4446(m *base.Module, l0 int64) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	b := m.M
	var h, k, l, g, i, e, n, f int32
	var o, a, j, c, p int64
	h = 0
	o = m.G0
	a = o - 16
	m.G0 = a
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint64(l0))))
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(a)+12)) = h
	*(*int64)(unsafe.Add(b, uint64(a))) = 0
	m.StepsLeft = d - 1
	j = Fn8791(m, l0+base.I64_extend_i32_u(base.B2i32(k == 43)), a+12)
	b = m.M
	d = m.StepsLeft
	l = *(*int32)(unsafe.Add(b, uint64(a)+12))
	m.StepsLeft = d - 1
	g = Fn8792(m, j, l, a, 2147483647)
	b = m.M
	d = m.StepsLeft
	if g < h {
		f = -34
	} else {
		i = -22
		if g == 0 {
			f = i
		} else {
			c = j + base.I64_extend_i32_u(g)
			if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+1)) >= 1<<48 {
				panic(oob{})
			}
			e = int32(*(*uint8)(unsafe.Add(b, uint64(c))))
			if guarded && uint64(c+base.I64_extend_i32_u(base.B2i32(e == 10))) >= m.MaxMem || !guarded && uint64(c+base.I64_extend_i32_u(base.B2i32(e == 10)))|(m.MemSize.Load()-uint64(c+base.I64_extend_i32_u(base.B2i32(e == 10))+1)) >= 1<<48 {
				panic(oob{})
			}
			n = int32(*(*uint8)(unsafe.Add(b, uint64(c+base.I64_extend_i32_u(base.B2i32(e == 10))))))
			if n != 0 {
				f = i
			} else {
				p = *(*int64)(unsafe.Add(b, uint64(a)))
				if !guarded && m.MemSize.Load() < uint64(_consts[177]) {
					panic(oob{})
				}
				*(*int64)(unsafe.Add(b, _consts[171])) = p
				f = 0
			}
		}
	}
	m.G0 = a + 16
	m.StepsLeft = d
	return base.B2i32(f == 0)
}
func Fn4450(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+316) >= m.MaxMem || !guarded && uint64(l0+316)|(m.MemSize.Load()-uint64(l0+316+4)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, uint64(l0+316)))
	return base.B2i32(a == 0)
}
func Fn4467(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int64
	if guarded && uint64(l0+32) >= m.MaxMem || !guarded && uint64(l0+32)|(m.MemSize.Load()-uint64(l0+32+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+32)))
	return base.B2i32(a == 279232)
}
func Fn4469(m *base.Module, l0 int64, l1 int64, l2 int32) int64 {
	return -5
}
func Fn4470(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	return -5
}
func Fn4471(m *base.Module, l0 int64, l1 int64, l2 int32) int32 {
	return -5
}
func Fn4472(m *base.Module, l0 int64, l1 int32, l2 int32) int64 {
	return -5
}
func Fn4473(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32 {
	return -5
}
func Fn4474(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	return -5
}
func Fn4475(m *base.Module, l0 int64, l1 int64) int32 {
	return -5
}
func Fn4476(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	return -5
}
func Fn4477(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64 {
	return -5
}
func Fn4478(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32 {
	return -5
}
func Fn4479(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int32 {
	return -5
}
func Fn4480(m *base.Module, l0 int64, l1 int32, l2 int32) int32 {
	return -5
}
func Fn4503(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, d, c, e int64
	b = l0 + 80
	d = 0
	c = m.G1
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	e = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(m.M, uint64(b))), base.Ui64(c), base.Ui64(d)))
	if e != c {
		m.StepsLeft = a - 1
		Fn1492(m, b)
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn4521(m *base.Module, l0 int64) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	b := m.M
	var h, k, l, g, i, e, n, f int32
	var o, a, j, c, p int64
	h = 0
	o = m.G0
	a = o - 16
	m.G0 = a
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint64(l0))))
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(a)+12)) = h
	*(*int64)(unsafe.Add(b, uint64(a))) = 0
	m.StepsLeft = d - 1
	j = Fn8791(m, l0+base.I64_extend_i32_u(base.B2i32(k == 43)), a+12)
	b = m.M
	d = m.StepsLeft
	l = *(*int32)(unsafe.Add(b, uint64(a)+12))
	m.StepsLeft = d - 1
	g = Fn8792(m, j, l, a, 2147483647)
	b = m.M
	d = m.StepsLeft
	if g < h {
		f = -34
	} else {
		i = -22
		if g == 0 {
			f = i
		} else {
			c = j + base.I64_extend_i32_u(g)
			if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+1)) >= 1<<48 {
				panic(oob{})
			}
			e = int32(*(*uint8)(unsafe.Add(b, uint64(c))))
			if guarded && uint64(c+base.I64_extend_i32_u(base.B2i32(e == 10))) >= m.MaxMem || !guarded && uint64(c+base.I64_extend_i32_u(base.B2i32(e == 10)))|(m.MemSize.Load()-uint64(c+base.I64_extend_i32_u(base.B2i32(e == 10))+1)) >= 1<<48 {
				panic(oob{})
			}
			n = int32(*(*uint8)(unsafe.Add(b, uint64(c+base.I64_extend_i32_u(base.B2i32(e == 10))))))
			if n != 0 {
				f = i
			} else {
				p = *(*int64)(unsafe.Add(b, uint64(a)))
				if !guarded && m.MemSize.Load() < uint64(_consts[178]) {
					panic(oob{})
				}
				*(*int64)(unsafe.Add(b, _consts[177])) = p
				f = 0
			}
		}
	}
	m.G0 = a + 16
	m.StepsLeft = d
	return base.B2i32(f == 0)
}
func Fn4522(m *base.Module, l0 int64) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	b := m.M
	var h, k, l, g, i, e, n, f int32
	var o, a, j, c, p int64
	h = 0
	o = m.G0
	a = o - 16
	m.G0 = a
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint64(l0))))
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(a)+12)) = h
	*(*int64)(unsafe.Add(b, uint64(a))) = 0
	m.StepsLeft = d - 1
	j = Fn8791(m, l0+base.I64_extend_i32_u(base.B2i32(k == 43)), a+12)
	b = m.M
	d = m.StepsLeft
	l = *(*int32)(unsafe.Add(b, uint64(a)+12))
	m.StepsLeft = d - 1
	g = Fn8792(m, j, l, a, 2147483647)
	b = m.M
	d = m.StepsLeft
	if g < h {
		f = -34
	} else {
		i = -22
		if g == 0 {
			f = i
		} else {
			c = j + base.I64_extend_i32_u(g)
			if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+1)) >= 1<<48 {
				panic(oob{})
			}
			e = int32(*(*uint8)(unsafe.Add(b, uint64(c))))
			if guarded && uint64(c+base.I64_extend_i32_u(base.B2i32(e == 10))) >= m.MaxMem || !guarded && uint64(c+base.I64_extend_i32_u(base.B2i32(e == 10)))|(m.MemSize.Load()-uint64(c+base.I64_extend_i32_u(base.B2i32(e == 10))+1)) >= 1<<48 {
				panic(oob{})
			}
			n = int32(*(*uint8)(unsafe.Add(b, uint64(c+base.I64_extend_i32_u(base.B2i32(e == 10))))))
			if n != 0 {
				f = i
			} else {
				p = *(*int64)(unsafe.Add(b, uint64(a)))
				if !guarded && m.MemSize.Load() < uint64(_consts[179]) {
					panic(oob{})
				}
				*(*int64)(unsafe.Add(b, _consts[178])) = p
				f = 0
			}
		}
	}
	m.G0 = a + 16
	m.StepsLeft = d
	return base.B2i32(f == 0)
}
func Fn4523(m *base.Module, l0 int64) int32 {
	a := m.M
	if !guarded && m.MemSize.Load() < uint64(_consts[180]) {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, _consts[179])) = l0
	return 1
}
func Fn4549(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int64
	b = 12042000
	if !guarded && m.MemSize.Load() < uint64(_consts[181]) {
		panic(oob{})
	}
	c = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(m.M, _consts[182])), base.Ui64(int64(-256))))
	if c&-253 == 258 {
		m.StepsLeft = a - 1
		Fn1518(m, b)
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn4611(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, j int64
	var d, e, k, c, l, n, o int32
	_, _, _ = h, j, n
	if l0 == 0 {
		goto a
	}
	if guarded && uint64(l0+96) >= m.MaxMem || !guarded && uint64(l0+96)|(m.MemSize.Load()-uint64(l0+96+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(b, uint64(l0+96)))
	if uint64(f) < 9 {
		goto a
	}
	d = 1
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	e = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint64(l0))), base.Ui32(d)))
	if e != d {
		goto b
	}
	m.StepsLeft = a - 1
	Fn1513(m, 12042000)
	b = m.M
	a = m.StepsLeft
	if !guarded && m.MemSize.Load() < uint64(_consts[183]) {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, _consts[184])) = l0
	g = 1173124
	m.StepsLeft = a - 1
	Fn1532(m, g)
	b = m.M
	a = m.StepsLeft
	h = 1173120
	k = *(*int32)(unsafe.Add(b, _consts[185]))
	c = 1
	*(*int32)(unsafe.Add(b, _consts[185])) = k + c
	if !guarded && uint64(l0+320)|(m.MemSize.Load()-uint64(l0+320+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(b, uint64(l0+320)))
	m.StepsLeft = a - 1
	Fn4555(m, i, 0)
	b = m.M
	a = m.StepsLeft
	l = *(*int32)(unsafe.Add(b, _consts[185]))
	*(*int32)(unsafe.Add(b, _consts[185])) = l + c
	j = 0
	n = int32(base.AtomicRmwAddLane(unsafe.Add(b, _consts[186]), 65535, base.Ui32(c)))
	o = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[54]))))
	if o != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn4558(m)
	b = m.M
	a = m.StepsLeft
a:
	m.StepsLeft = a
	return
b:
	if 0 < e {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8760(m, l0, 3)
	b = m.M
	a = m.StepsLeft
	goto a
c:
	m.StepsLeft = a - 1
	Fn227(m, 1173124)
	b = m.M
	a = m.StepsLeft
	goto d
}
func Fn4613(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+352) >= m.MaxMem || !guarded && uint64(l0+352)|(m.MemSize.Load()-uint64(l0+352+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+352)))
	return a
}
func Fn4615(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, l, c, d, e, n, f, g, h, o, y, p, q, r, s, z int64
	var A, B, C int64
	var i, D, E, F, j, k, t, u, G, v, w int32
	_, _, _, _ = C, D, E, F
	if !guarded && m.MemSize.Load() < uint64(_consts[187]) {
		panic(oob{})
	}
	x = int64(*(*uint16)(unsafe.Add(b, _consts[27])))
	l = 0
	i = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = x & (int64(-1) << (uint(l) % 64))
	if c != 0 {
		goto c
	}
	w = i
d:
	if w != 0 {
		goto e
	}
f:
	if guarded && uint64(l0+264) >= m.MaxMem || !guarded && uint64(l0+264)|(m.MemSize.Load()-uint64(l0+264+8)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(b, uint64(l0+264)))
	if y != 0 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	Fn5090(m, l0+200)
	b = m.M
	a = m.StepsLeft
	if guarded && uint64(l0+-32) >= m.MaxMem || !guarded && uint64(l0+-32)|(m.MemSize.Load()-uint64(l0+-32+8)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int64)(unsafe.Add(b, uint64(l0+-32)))
	m.StepsLeft = a - 1
	Fn4327(m, z)
	b = m.M
	a = m.StepsLeft
	if guarded && uint64(l0+-24) >= m.MaxMem || !guarded && uint64(l0+-24)|(m.MemSize.Load()-uint64(l0+-24+8)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int64)(unsafe.Add(b, uint64(l0+-24)))
	m.StepsLeft = a - 1
	Fn4010(m, A)
	b = m.M
	a = m.StepsLeft
	if guarded && uint64(l0+244) >= m.MaxMem || !guarded && uint64(l0+244)|(m.MemSize.Load()-uint64(l0+244+4)) >= 1<<48 {
		panic(oob{})
	}
	B = int64(*(*int32)(unsafe.Add(b, uint64(l0+244))))
	m.StepsLeft = a - 1
	C = Fn16461(m, 2232768, B)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1759(m, l0+-64 - -64, 2112)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
c:
	D = base.B2i32(c&255 == 0)
	if c&255 == 0 {
		goto i
	}
	d = c
j:
	E = base.B2i32(d&15 == 0)
	if d&15 == 0 {
		goto k
	}
	e = d
l:
	F = base.B2i32(e&3 == 0)
	if e&3 == 0 {
		goto m
	}
	n = e
n:
	if c&255 == 0 {
		goto o
	}
	j = 0
p:
	if d&15 == 0 {
		goto q
	}
	k = j
r:
	if e&3 == 0 {
		goto s
	}
	t = k
t:
	u = base.I32_wrap_i64(n)&1 | t ^ 1
	f = base.I64_extend_i32_u(u)
	if guarded && uint64(f<<3+12018992) >= m.MaxMem || !guarded && uint64(f<<3+12018992)|(m.MemSize.Load()-uint64(f<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(b, uint64(f<<3+12018992)))
	if guarded && uint64(l0+24) >= m.MaxMem || !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(b, uint64(l0+24)))
	if guarded && uint64(g+h+8) >= m.MaxMem || !guarded && uint64(g+h+8)|(m.MemSize.Load()-uint64(g+h+8+4)) >= 1<<48 {
		panic(oob{})
	}
	G = *(*int32)(unsafe.Add(b, uint64(g+h+8)))
	v = G + i
	if uint32(u) < 15 {
		l = f + 1
		i = v
		goto b
	}
	w = v
	goto d
i:
	d = int64(uint64(c) >> 8)
	goto j
k:
	e = int64(uint64(d) >> 4)
	goto l
m:
	n = int64(uint64(e) >> 2)
	goto n
o:
	j = 8
	goto p
q:
	k = j | 4
	goto r
s:
	t = k | 2
	goto t
e:
	o = 0
	m.StepsLeft = a - 1
	Fn427(m, 280189, 1391, o, o)
	b = m.M
	a = m.StepsLeft
	goto f
g:
	p = l0 + 264
	q = *(*int64)(unsafe.Add(b, uint64(p)))
	if q != 0 {
		goto u
	}
a:
	goto h
u:
	r = q
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn4861(m, r-48)
	b = m.M
	a = m.StepsLeft
	s = *(*int64)(unsafe.Add(b, uint64(p)))
	if s != 0 {
		r = s
		goto v
	}
	goto a
	goto a
}
func Fn4619(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, d, k, f int64
	var g, h, i, j int32
	c = l0 - 256
	if c == 0 {
		goto b
	}
	e = c + 440
	g = 1
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+4)) >= 1<<48 {
		panic(oob{})
	}
	h = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint64(e))), base.Ui32(g)))
	if h != g {
		goto c
	}
	if guarded && uint64(c+352) >= m.MaxMem || !guarded && uint64(c+352)|(m.MemSize.Load()-uint64(c+352+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(b, uint64(c+352)))
	if d == 0 {
		goto a
	}
	if guarded && uint64(d+352) >= m.MaxMem || !guarded && uint64(d+352)|(m.MemSize.Load()-uint64(d+352+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(b, uint64(d+352)))
	if uint64(k) < 9 {
		goto a
	}
	f = d + 256
	i = 1
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+4)) >= 1<<48 {
		panic(oob{})
	}
	j = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint64(f))), base.Ui32(i)))
	if j != i {
		goto d
	}
	m.StepsLeft = a - 1
	Fn2552(m, d)
	b = m.M
	a = m.StepsLeft
a:
	m.StepsLeft = a - 1
	Fn3483(m, c)
	b = m.M
	a = m.StepsLeft
b:
	m.StepsLeft = a
	return
c:
	if 0 < h {
		goto b
	}
	m.StepsLeft = a - 1
	Fn8760(m, e, 3)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	if 0 < j {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8760(m, f, 3)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn4631(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l1)))
	return base.I64_extend_i32_u(base.B2i32(a == 0))
}
func Fn4636(m *base.Module, l0 int64, l1 int64, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, k, g, l, c, h, d, f, i int64
	var n, j int32
	m.StepsLeft = a - 1
	e = Fn3506(m, base.I64_extend_i32_s(l2), 4197824)
	b = m.M
	a = m.StepsLeft
	if e != 0 {
		goto a
	}
b:
	i = 0
c:
	if i == 0 {
		goto d
	}
	j = 0
e:
	m.StepsLeft = a
	return j
a:
	if guarded && uint64(l0+24) >= m.MaxMem || !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(b, uint64(l0+24)))
	if k != 0 {
		goto f
	}
g:
	if !guarded && m.MemSize.Load() < uint64(_consts[20]) {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(b, _consts[21]))
	m.StepsLeft = a - 1
	c = Fn3490(m, l, 3520)
	b = m.M
	a = m.StepsLeft
	if c != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn3483(m, e)
	b = m.M
	a = m.StepsLeft
	goto b
f:
	g = 0
	m.StepsLeft = a - 1
	Fn427(m, 281288, 62, g, g)
	b = m.M
	a = m.StepsLeft
	goto g
h:
	h = l0 + 24
	*(*int64)(unsafe.Add(b, uint64(h))) = c
	m.StepsLeft = a - 1
	Fn1487(m, c+56)
	b = m.M
	a = m.StepsLeft
	if guarded && uint64(c+96) >= m.MaxMem || !guarded && uint64(c+96)|(m.MemSize.Load()-uint64(c+96+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(c+96))) = l0
	if guarded && uint64(c+80) >= m.MaxMem || !guarded && uint64(c+80)|(m.MemSize.Load()-uint64(c+80+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(c+80))) = l1
	d = l0 + 4
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+4)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int32)(unsafe.Add(b, uint64(d)))
	*(*int32)(unsafe.Add(b, uint64(d))) = n & -17
	f = *(*int64)(unsafe.Add(b, uint64(h)))
	if guarded && uint64(f+104) >= m.MaxMem || !guarded && uint64(f+104)|(m.MemSize.Load()-uint64(f+104+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(f+104))) = e
	i = e
	goto c
d:
	j = -12
	goto e
}
func Fn4641(m *base.Module, l0 int64, l1 int64, l2 int64) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, e, b, l, f, t, g, n, o, p, u, v, i, d, j, w int64
	var x, y, k int64
	var q, z, r, s int32
	if guarded && uint64(l0+8) >= m.MaxMem || !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(l0+8)))
	e = l0 + 24
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(e)))
	if uint64(h) <= uint64(b+2) {
		k = h
		goto b
	}
	if l1 == 0 {
		d = b
		goto a
	}
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
		panic(oob{})
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if q == 0 {
		d = b
		goto a
	}
	if !guarded && uint64(l1+1)|(m.MemSize.Load()-uint64(l1+1+1)) >= 1<<48 {
		panic(oob{})
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint64(l1+1))))
	if z == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	g = Fn16396(m, l1)
	a = m.M
	c = m.StepsLeft
	n = l0 + 24
	o = *(*int64)(unsafe.Add(a, uint64(n)))
	p = *(*int64)(unsafe.Add(a, uint64(l0+8)))
	if uint64(g+o) < uint64(p) {
		goto d
	}
	i = p
e:
	*(*int64)(unsafe.Add(a, uint64(n))) = i
	d = i
a:
	j = *(*int64)(unsafe.Add(a, uint64(l0+8)))
	r = 1
	if uint64(j) <= uint64(d+base.I64_extend_i32_u(r)) {
		k = j
		goto b
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, uint64(l0)))
	m.StepsLeft = c - 1
	s = Fn16418(m, w+d, base.I32_wrap_i64(j-d), l2, r)
	a = m.M
	c = m.StepsLeft
	if s == 0 {
		goto f
	}
	y = *(*int64)(unsafe.Add(a, uint64(l0+24)))
	k = y + base.I64_extend_i32_s(s)
b:
	*(*int64)(unsafe.Add(a, uint64(e))) = k
g:
	m.StepsLeft = c
	return
c:
	if uint64(h) <= uint64(b) {
		d = b
		goto a
	}
	l = l0 + 24
	*(*int64)(unsafe.Add(a, uint64(l))) = b + 1
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(f+b) >= m.MaxMem || !guarded && uint64(f+b)|(m.MemSize.Load()-uint64(f+b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(f+b))) = uint8(q)
	t = *(*int64)(unsafe.Add(a, uint64(l)))
	d = t
	goto a
d:
	if g != 0 {
		goto h
	}
i:
	v = *(*int64)(unsafe.Add(a, uint64(l0+24)))
	i = v + g
	goto e
h:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(a, uint64(l0)))
	base.MemoryCopy64(m, u+o, l1, g)
	goto i
f:
	x = *(*int64)(unsafe.Add(a, uint64(l0+8)))
	*(*int64)(unsafe.Add(a, uint64(e))) = x
	goto g
}
func Fn4684(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.StepsLeft
	e := m.M
	var a, c int64
	var d int32
	if guarded {
		if uint64(l0) >= m.MaxMem {
			panic(oob{})
		}
	}
	a = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		c = a + 1
		if !guarded && uint64(l0+a)|(m.MemSize.Load()-uint64(l0+a+1)) >= 1<<48 {
			panic(oob{})
		}
		d = int32(*(*uint8)(unsafe.Add(e, uint64(l0+a))))
		if d != 0 {
			a = c
			continue
		}
		break
		break
	}
	m.StepsLeft = b
	return c - 1 + l1 + 40
}
func Fn4700(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b int64
	var d int32
	if guarded && uint64(l1+24) >= m.MaxMem || !guarded && uint64(l1+24)|(m.MemSize.Load()-uint64(l1+24+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(c, uint64(l1+24)))
	if b == 0 {
	} else {
		m.StepsLeft = a - 1
		d = Fn4328(m, b)
		c = m.M
		a = m.StepsLeft
		if d != 0 {
		} else {
			m.StepsLeft = a - 1
			Fn4329(m, b)
			c = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return 0
}
func Fn4704(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	return -21
}
func Fn4713(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn4711(m, l0, 0, 1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn4731(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	if guarded && uint64(l1+24) >= m.MaxMem || !guarded && uint64(l1+24)|(m.MemSize.Load()-uint64(l1+24+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l1+24)))
	m.StepsLeft = a - 1
	Fn3483(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn4736(m *base.Module, l0 int64, l1 int64) int64 {
	return -22
}
func Fn4738(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l1+512) >= m.MaxMem || !guarded && uint64(l1+512)|(m.MemSize.Load()-uint64(l1+512+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l1+512)))
	return a
}
func Fn4746(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	if guarded && uint64(l0+40) >= m.MaxMem || !guarded && uint64(l0+40)|(m.MemSize.Load()-uint64(l0+40+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l0+40)))
	m.StepsLeft = a - 1
	Fn3483(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn4747(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn4036(m, l0, 2133)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn4749(m *base.Module, l0 int64, l1 int64, l2 int32) int64 {
	return -2
}
func Fn4750(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	return -1
}
func Fn4751(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	return -95
}
func Fn4752(m *base.Module, l0 int64, l1 int64, l2 int32) int64 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var b, l, t, r, u, g, s, h, n, o, v, w, i, j, p, c int64
	var d, q, k, x, y, f int64
	var z, A, B, C, D, E int32
	_, _ = v, B
	b = 2
	switch l2 - 1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	default:
		c = l1
	}
c:
	if c < 0 {
		goto k
	}
	if c <= b {
		goto e
	}
b:
	f = -22
a:
	m.StepsLeft = e
	return f
l:
	if guarded && uint64(l0+104) >= m.MaxMem || !guarded && uint64(l0+104)|(m.MemSize.Load()-uint64(l0+104+8)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(a, uint64(l0+104)))
	f = y
	goto a
f:
	*(*int64)(unsafe.Add(a, uint64(l0+104))) = i
	f = i
	goto a
e:
	k = l0 + 104
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, uint64(k)))
	if x != c {
		goto m
	}
n:
	f = c
	goto a
h:
	c = l1 + b
	goto c
g:
	if l1 == 0 {
		goto l
	}
	if guarded && uint64(l0+5) >= m.MaxMem || !guarded && uint64(l0+5)|(m.MemSize.Load()-uint64(l0+5+1)) >= 1<<48 {
		panic(oob{})
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint64(l0+5))))
	if z&128 != 0 {
		goto o
	}
	if !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, uint64(l0+8)))
	if guarded && uint64(l - -64) >= m.MaxMem || !guarded && uint64(l - -64)|(m.MemSize.Load()-uint64(l - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(a, uint64(l - -64)))
	r = t
p:
	if r == 0 {
		goto q
	}
	if !guarded && uint64(l0+104)|(m.MemSize.Load()-uint64(l0+104+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, uint64(l0+104)))
	i = w + l1
	if i < 0 {
		goto r
	}
	if i <= b {
		goto f
	}
	goto b
j:
	if uint64(l1) < uint64(b) {
		c = b
		goto c
	}
	f = -6
	goto a
i:
	if uint64(l1) < uint64(b) {
		c = l1
		goto c
	}
	f = -6
	goto a
o:
	r = 1
	goto p
q:
	m.StepsLeft = e - 1
	Fn1532(m, l0)
	a = m.M
	e = m.StepsLeft
	if !guarded && uint64(l0+104)|(m.MemSize.Load()-uint64(l0+104+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(a, uint64(l0+104)))
	g = u + l1
	if g < 0 {
		goto s
	}
	if b < g {
		o = -22
		goto d
	}
t:
	*(*int64)(unsafe.Add(a, uint64(l0+104))) = g
	o = g
d:
	v = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	B = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(l0)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[53]) {
		panic(oob{})
	}
	C = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[54]))))
	if C != 0 {
		goto u
	}
v:
	f = o
	goto a
s:
	s = -22
	if b < g {
		o = s
		goto d
	}
	h = 8
	n = *(*int64)(unsafe.Add(a, uint64(l0+h)))
	if guarded && uint64(n+h) >= m.MaxMem || !guarded && uint64(n+h)|(m.MemSize.Load()-uint64(n+h+4)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int32)(unsafe.Add(a, uint64(n+h)))
	if A&32 != 0 {
		goto t
	}
	o = s
	goto d
u:
	m.StepsLeft = e - 1
	Fn227(m, l0)
	a = m.M
	e = m.StepsLeft
	goto v
r:
	if b < i {
		goto b
	}
	j = 8
	p = *(*int64)(unsafe.Add(a, uint64(l0+j)))
	if guarded && uint64(p+j) >= m.MaxMem || !guarded && uint64(p+j)|(m.MemSize.Load()-uint64(p+j+4)) >= 1<<48 {
		panic(oob{})
	}
	D = *(*int32)(unsafe.Add(a, uint64(p+j)))
	if D&32 == 0 {
		goto b
	}
	goto f
k:
	if b < c {
		goto b
	}
	d = 8
	if guarded && uint64(l0+d) >= m.MaxMem || !guarded && uint64(l0+d)|(m.MemSize.Load()-uint64(l0+d+8)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(a, uint64(l0+d)))
	if guarded && uint64(q+d) >= m.MaxMem || !guarded && uint64(q+d)|(m.MemSize.Load()-uint64(q+d+4)) >= 1<<48 {
		panic(oob{})
	}
	E = *(*int32)(unsafe.Add(a, uint64(q+d)))
	if E&32 == 0 {
		goto b
	}
	goto e
m:
	*(*int64)(unsafe.Add(a, uint64(k))) = c
	goto n
}
func Fn4866(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int64
	if guarded && uint64(l0+8) >= m.MaxMem || !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+8)))
	return base.B2i32(a == 284968)
}
func Fn4877(m *base.Module, l0 int64, l1 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn3927(m, l0, 285544, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn4886(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn4885(m, l0, l1, 2180)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn4887(m *base.Module, l0 int64) int64 {
	a := m.StepsLeft
	d := m.M
	var h, c, b, i, e, j, f, k, g int64
	var l, n, o, p, q, r, s, t int32
	h = 286000
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(d, uint64(l0)))
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return c
b:
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+1)) >= 1<<48 {
		panic(oob{})
	}
	l = int32(*(*uint8)(unsafe.Add(d, uint64(c))))
	if l == 0 {
		g = 0
		goto a
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[188]) {
		panic(oob{})
	}
	n = int32(*(*uint8)(unsafe.Add(d, _consts[189])))
	o = l
	b = c
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = o & 255
	if p != n {
		goto e
	}
	j = h
f:
	if j != 0 {
		goto g
	}
h:
	f = b + 1
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+1)) >= 1<<48 {
		panic(oob{})
	}
	s = int32(*(*uint8)(unsafe.Add(d, uint64(f))))
	if s != 0 {
		o = s
		b = f
		goto d
	}
	g = 0
a:
	*(*int64)(unsafe.Add(d, uint64(l0))) = g
	goto c
g:
	k = 0
	if b == k {
		g = k
		goto a
	}
	t = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(d, uint64(b))) = uint8(t)
	g = b + 1
	goto a
e:
	i = h
	q = n
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if q&255 == 0 {
		goto h
	}
	e = i + 1
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+1)) >= 1<<48 {
		panic(oob{})
	}
	r = int32(*(*uint8)(unsafe.Add(d, uint64(e))))
	if r != p {
		i = e
		q = r
		goto i
	}
	j = e
	goto f
}
func Fn4888(m *base.Module, l0 int64, l1 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	var c int64
	b = 0
	m.StepsLeft = a - 1
	c = Fn4889(m, l0, 0, l1, b, b)
	a = m.StepsLeft
	m.StepsLeft = a
	return c
}
func Fn4934(m *base.Module, l0 int64, l1 int64, l2 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i := m.M
	var f, j, a, g, e, h, c int64
	var k, d int32
	f = 0
	j = m.G0
	a = j - 16
	m.G0 = a
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(i, uint64(a)+8)) = f
	g = -36
	m.StepsLeft = b - 1
	k = Fn16426(m, l1, base.I64_extend_i32_s(l2), 287308, f)
	i = m.M
	b = m.StepsLeft
	d = k + 1
	if 255 < d {
		c = g
	} else {
		if l2 < d {
			c = g
		} else {
			e = l1 + base.I64_extend_i32_s(l2-d)
			h = base.I64_extend_i32_s(d)
			if h == 0 {
				c = e
			} else {
				base.MemoryCopy64(m, e, l1, h)
				c = e
			}
		}
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return c
}
func Fn4947(m *base.Module, l0 int64, l1 int32) int32 {
	var a int32
	if l1&-657540 != 0 {
		a = -22
	} else {
		a = 0
	}
	return a
}
func Fn4952(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, e, d, h int64
	var f, g int32
	if l0 == 0 {
		goto a
	}
	b = 4
	if guarded && uint64(l0+b) >= m.MaxMem || !guarded && uint64(l0+b)|(m.MemSize.Load()-uint64(l0+b+4)) >= 1<<48 {
		panic(oob{})
	}
	e = int64(*(*uint32)(unsafe.Add(c, uint64(l0+b))))
	if guarded && uint64(l0+e<<(uint(b)%64)+136) >= m.MaxMem || !guarded && uint64(l0+e<<(uint(b)%64)+136)|(m.MemSize.Load()-uint64(l0+e<<(uint(b)%64)+136+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(l0+e<<(uint(b)%64)+136)))
	f = 1
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	g = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(c, uint64(l0))), base.Ui32(f)))
	if g != f {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4931(m, l0)
	c = m.M
	a = m.StepsLeft
	if guarded && uint64(d+168) >= m.MaxMem || !guarded && uint64(d+168)|(m.MemSize.Load()-uint64(d+168+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(c, uint64(d+168)))
	m.StepsLeft = a - 1
	Fn3513(m, h, l0)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn2584(m, d)
	c = m.M
	a = m.StepsLeft
a:
	m.StepsLeft = a
	return
b:
	if 0 < g {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8760(m, l0, 3)
	c = m.M
	a = m.StepsLeft
	goto a
}
func Fn4954(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	return -95
}
func Fn4955(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, b int64
	var f, g int32
	if guarded && uint64(l1+8) >= m.MaxMem || !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(l1+8)))
	if guarded && uint64(d+48) >= m.MaxMem || !guarded && uint64(d+48)|(m.MemSize.Load()-uint64(d+48+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(c, uint64(d+48)))
	m.StepsLeft = a - 1
	Fn4071(m, 2233136, l3, e, l2)
	c = m.M
	a = m.StepsLeft
	b = l2 + 4
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+2)) >= 1<<48 {
		panic(oob{})
	}
	f = int32(*(*uint16)(unsafe.Add(c, uint64(b))))
	g = f & 4095
	*(*uint16)(unsafe.Add(c, uint64(b))) = uint16(g)
	m.StepsLeft = a
	return 0
}
func Fn4967(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	c := m.M
	var b, a int32
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+1)) >= 1<<48 {
		panic(oob{})
	}
	b = int32(*(*uint8)(unsafe.Add(c, uint64(l2))))
	if b&7 != 0 {
		a = -1
	} else {
		a = 0
	}
	return a
}
func Fn4969(m *base.Module, l0 int64, l1 int32, l2 int64) int32 {
	return -37
}
func Fn4971(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l2+8) >= m.MaxMem || !guarded && uint64(l2+8)|(m.MemSize.Load()-uint64(l2+8+4)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, uint64(l2+8)))
	return a
}
func Fn4972(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64 {
	return 0
}
func Fn4973(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn4036(m, l0, 2208)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn4977(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn4037(m, l0, 2219)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn4979(m *base.Module, l0 int64, l1 int64) int32 {
	return -95
}
func Fn4980(m *base.Module, l0 int64, l1 int64, l2 int32) int64 {
	return -95
}
func Fn4981(m *base.Module, l0 int64, l1 int64, l2 int32) int32 {
	return -95
}
func Fn4982(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32 {
	return -95
}
func Fn4983(m *base.Module, l0 int64, l1 int32) int32 {
	return -95
}
func Fn4984(m *base.Module, l0 int64, l1 int64, l2 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i := m.M
	var f, j, a, g, e, h, c int64
	var k, d int32
	f = 0
	j = m.G0
	a = j - 16
	m.G0 = a
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(i, uint64(a)+8)) = f
	g = -36
	m.StepsLeft = b - 1
	k = Fn16426(m, l1, base.I64_extend_i32_s(l2), 290320, f)
	i = m.M
	b = m.StepsLeft
	d = k + 1
	if 255 < d {
		c = g
	} else {
		if l2 < d {
			c = g
		} else {
			e = l1 + base.I64_extend_i32_s(l2-d)
			h = base.I64_extend_i32_s(d)
			if h == 0 {
				c = e
			} else {
				base.MemoryCopy64(m, e, l1, h)
				c = e
			}
		}
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return c
}
func Fn4999(m *base.Module, l0 int64, l1 int64, l2 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn4998(m, l0, l1, l2, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5010(m *base.Module, l0 int64, l1 int32, l2 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn4996(m, l0, l1, 0, l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn5011(m *base.Module, l0 int64, l1 int64, l2 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn4998(m, l0, l1, l2, 1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5036(m *base.Module, l0 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, d, l, e, f int32
	var g, n, h, o, p, i, q, r, s, t, u, v, w, x, y, z int64
	_, _, _, _ = k, l, v, z
	if guarded && uint64(l0+88) >= m.MaxMem || !guarded && uint64(l0+88)|(m.MemSize.Load()-uint64(l0+88+4)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int32)(unsafe.Add(a, uint64(l0+88)))
	if j <= 0 {
		goto c
	}
d:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, uint64(l0)))
	if n&4 == 0 {
		goto e
	}
f:
	i = 4
	q = 0
	r = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(l0))), base.Ui64(i)))
	if r&i == q {
		goto a
	}
	c = 2
	m.StepsLeft = b - 1
	k = Fn1393(m, l0, c, 2228, c)
	a = m.M
	b = m.StepsLeft
a:
	s = 0
	t = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(l0))), base.Ui64(int64(-3))))
	if t&2 != s {
		goto g
	}
	z = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(l0))), base.Ui64(int64(-5))))
	m.StepsLeft = b - 1
	Fn1395(m, l0, 2)
	a = m.M
	b = m.StepsLeft
h:
	e = 0
i:
	f = e
j:
	m.StepsLeft = b
	return f
c:
	g = 0
	m.StepsLeft = b - 1
	Fn427(m, 290358, 2719, g, g)
	a = m.M
	b = m.StepsLeft
	goto d
e:
	h = 4
	o = 0
	p = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(l0))), base.Ui64(h)))
	if p&h == o {
		goto a
	}
	goto f
g:
	u = *(*int64)(unsafe.Add(a, uint64(l0)))
	if u&16 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4996(m, l0, 2049, 0, 2229)
	a = m.M
	b = m.StepsLeft
	w = *(*int64)(unsafe.Add(a, uint64(l0)))
	if w&4 == 0 {
		goto b
	}
	x = *(*int64)(unsafe.Add(a, uint64(l0)))
	if x&4 == 0 {
		goto b
	}
	d = 2
	m.StepsLeft = b - 1
	l = Fn1391(m, l0, d, 2228, d)
	a = m.M
	b = m.StepsLeft
b:
	y = *(*int64)(unsafe.Add(a, uint64(l0)))
	if base.I32_wrap_i64(y&1) != 0 {
		goto h
	}
	e = -5
	goto i
k:
	v = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(l0))), base.Ui64(int64(-5))))
	m.StepsLeft = b - 1
	Fn1395(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	f = -5
	goto j
}
func Fn5046(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn5048(m, l0, l1, 2239)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5050(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn5048(m, l0, l1, 2240)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5052(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn5048(m, l0, l1, 2241)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5062(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	_ = b
	m.StepsLeft = a - 1
	b = Fn5057(m, l0-120, 0, 3)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn5063(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, e, c, h, l, r, s, n, o, d, p, f, t, B, C, u int64
	var v, i, g, D, w, k, E, j, x, F int64
	var G, H, I, J, K, q, y, z, L, N, O, P, Q, R, S int32
	_, _, _, _ = B, D, L, O
	A = m.G0
	e = A - 16
	m.G0 = e
	m.StepsLeft = a - 1
	c = Fn5092(m, l0+528)
	b = m.M
	a = m.StepsLeft
	if c == 0 {
		goto a
	}
	h = c + 6
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+2)) >= 1<<48 {
		panic(oob{})
	}
	G = int32(*(*uint16)(unsafe.Add(b, uint64(h))))
	H = G | 4
	*(*uint16)(unsafe.Add(b, uint64(h))) = uint16(H)
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(e)+12)) = 0
	l = 0
	if !guarded && uint64(c+16)|(m.MemSize.Load()-uint64(c+16+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(b, uint64(c+16)))
	if r == l {
		i = l
		goto b
	}
	s = r - 40
	if s == 0 {
		i = l
		goto b
	}
	o = 0
	p = s
	n = o
	d = p
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = d + 4
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+4)) >= 1<<48 {
		panic(oob{})
	}
	I = *(*int32)(unsafe.Add(b, uint64(f)))
	if I != 0 {
		goto c
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[190]) {
		panic(oob{})
	}
	J = int32(*(*uint8)(unsafe.Add(b, _consts[191])))
	if J != 0 {
		goto c
	}
	K = 1
	*(*uint8)(unsafe.Add(b, _consts[191])) = uint8(K)
	t = 0
	m.StepsLeft = a - 1
	Fn427(m, 292854, 97, t, t)
	b = m.M
	a = m.StepsLeft
c:
	q = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(b, uint64(f))), base.Ui32(int32(1))))
	if q == 0 {
		goto e
	}
	y = 1
	if 0 <= q+y|q {
		goto f
	}
	z = y
g:
	m.StepsLeft = a - 1
	Fn8760(m, f, z)
	b = m.M
	a = m.StepsLeft
f:
	B = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+2)) >= 1<<48 {
		panic(oob{})
	}
	L = int32(base.AtomicRmwAddLane(unsafe.Add(b, uint64(c)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[53]) {
		panic(oob{})
	}
	N = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[54]))))
	if N != 0 {
		goto h
	}
i:
	if n != 0 {
		goto j
	}
k:
	if !guarded && uint64(d+8)|(m.MemSize.Load()-uint64(d+8+8)) >= 1<<48 {
		panic(oob{})
	}
	C = *(*int64)(unsafe.Add(b, uint64(d+8)))
	m.StepsLeft = a - 1
	Fn5088(m, d, C)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1532(m, c)
	b = m.M
	a = m.StepsLeft
	if !guarded && uint64(d+40)|(m.MemSize.Load()-uint64(d+40+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(b, uint64(d+40)))
	if u == 0 {
		i = d
		goto b
	}
	v = u - 40
	if v != 0 {
		o = d
		p = v
		n = o
		d = p
		goto d
	}
	i = d
b:
	m.StepsLeft = a - 1
	g = Fn5084(m, c, e+12)
	b = m.M
	a = m.StepsLeft
	D = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+2)) >= 1<<48 {
		panic(oob{})
	}
	O = int32(base.AtomicRmwAddLane(unsafe.Add(b, uint64(c)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[53]) {
		panic(oob{})
	}
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[54]))))
	if P != 0 {
		goto l
	}
m:
	if i != 0 {
		goto n
	}
o:
	if g == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(b, uint64(e)+12))
	if Q != 0 {
		goto p
	}
	if guarded && uint64(g+40) >= m.MaxMem || !guarded && uint64(g+40)|(m.MemSize.Load()-uint64(g+40+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(b, uint64(g+40)))
	m.StepsLeft = a - 1
	Fn4418(m, g)
	b = m.M
	a = m.StepsLeft
	if guarded && uint64(k+952) >= m.MaxMem || !guarded && uint64(k+952)|(m.MemSize.Load()-uint64(k+952+8)) >= 1<<48 {
		panic(oob{})
	}
	E = *(*int64)(unsafe.Add(b, uint64(k+952)))
	j = E + 32
	x = 1
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	F = int64(base.AtomicRmwSubU64((*uint64)(unsafe.Add(b, uint64(j))), base.Ui64(x)))
	if F != x {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1399(m, j)
	b = m.M
	a = m.StepsLeft
a:
	m.G0 = e + 16
	m.StepsLeft = a
	return
e:
	z = 2
	goto g
h:
	m.StepsLeft = a - 1
	Fn227(m, c)
	b = m.M
	a = m.StepsLeft
	goto i
j:
	m.StepsLeft = a - 1
	Fn5083(m, n)
	b = m.M
	a = m.StepsLeft
	goto k
l:
	m.StepsLeft = a - 1
	Fn227(m, c)
	b = m.M
	a = m.StepsLeft
	goto m
n:
	m.StepsLeft = a - 1
	Fn5083(m, i)
	b = m.M
	a = m.StepsLeft
	goto o
p:
	R = int32(*(*uint8)(unsafe.Add(b, _consts[192])))
	if R != 0 {
		goto a
	}
	S = 1
	*(*uint8)(unsafe.Add(b, _consts[192])) = uint8(S)
	w = 0
	m.StepsLeft = a - 1
	Fn427(m, 292854, 448, w, w)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn5064(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, e, c, h, l, r, s, n, o, d, p, f, t, B, C, u int64
	var v, i, g, D, w, k, E, j, x, F int64
	var G, H, I, J, K, q, y, z, L, N, O, P, Q, R, S int32
	_, _, _, _ = B, D, L, O
	A = m.G0
	e = A - 16
	m.G0 = e
	m.StepsLeft = a - 1
	c = Fn5092(m, l0+416)
	b = m.M
	a = m.StepsLeft
	if c == 0 {
		goto a
	}
	h = c + 6
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+2)) >= 1<<48 {
		panic(oob{})
	}
	G = int32(*(*uint16)(unsafe.Add(b, uint64(h))))
	H = G | 4
	*(*uint16)(unsafe.Add(b, uint64(h))) = uint16(H)
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(e)+12)) = 0
	l = 0
	if !guarded && uint64(c+16)|(m.MemSize.Load()-uint64(c+16+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(b, uint64(c+16)))
	if r == l {
		i = l
		goto b
	}
	s = r - 40
	if s == 0 {
		i = l
		goto b
	}
	o = 0
	p = s
	n = o
	d = p
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = d + 4
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+4)) >= 1<<48 {
		panic(oob{})
	}
	I = *(*int32)(unsafe.Add(b, uint64(f)))
	if I != 0 {
		goto c
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[190]) {
		panic(oob{})
	}
	J = int32(*(*uint8)(unsafe.Add(b, _consts[191])))
	if J != 0 {
		goto c
	}
	K = 1
	*(*uint8)(unsafe.Add(b, _consts[191])) = uint8(K)
	t = 0
	m.StepsLeft = a - 1
	Fn427(m, 292854, 97, t, t)
	b = m.M
	a = m.StepsLeft
c:
	q = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(b, uint64(f))), base.Ui32(int32(1))))
	if q == 0 {
		goto e
	}
	y = 1
	if 0 <= q+y|q {
		goto f
	}
	z = y
g:
	m.StepsLeft = a - 1
	Fn8760(m, f, z)
	b = m.M
	a = m.StepsLeft
f:
	B = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+2)) >= 1<<48 {
		panic(oob{})
	}
	L = int32(base.AtomicRmwAddLane(unsafe.Add(b, uint64(c)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[53]) {
		panic(oob{})
	}
	N = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[54]))))
	if N != 0 {
		goto h
	}
i:
	if n != 0 {
		goto j
	}
k:
	if !guarded && uint64(d+8)|(m.MemSize.Load()-uint64(d+8+8)) >= 1<<48 {
		panic(oob{})
	}
	C = *(*int64)(unsafe.Add(b, uint64(d+8)))
	m.StepsLeft = a - 1
	Fn5088(m, d, C)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1532(m, c)
	b = m.M
	a = m.StepsLeft
	if !guarded && uint64(d+40)|(m.MemSize.Load()-uint64(d+40+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(b, uint64(d+40)))
	if u == 0 {
		i = d
		goto b
	}
	v = u - 40
	if v != 0 {
		o = d
		p = v
		n = o
		d = p
		goto d
	}
	i = d
b:
	m.StepsLeft = a - 1
	g = Fn5084(m, c, e+12)
	b = m.M
	a = m.StepsLeft
	D = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+2)) >= 1<<48 {
		panic(oob{})
	}
	O = int32(base.AtomicRmwAddLane(unsafe.Add(b, uint64(c)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[53]) {
		panic(oob{})
	}
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[54]))))
	if P != 0 {
		goto l
	}
m:
	if i != 0 {
		goto n
	}
o:
	if g == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(b, uint64(e)+12))
	if Q != 0 {
		goto p
	}
	if guarded && uint64(g+40) >= m.MaxMem || !guarded && uint64(g+40)|(m.MemSize.Load()-uint64(g+40+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(b, uint64(g+40)))
	m.StepsLeft = a - 1
	Fn4418(m, g)
	b = m.M
	a = m.StepsLeft
	if guarded && uint64(k+952) >= m.MaxMem || !guarded && uint64(k+952)|(m.MemSize.Load()-uint64(k+952+8)) >= 1<<48 {
		panic(oob{})
	}
	E = *(*int64)(unsafe.Add(b, uint64(k+952)))
	j = E + 32
	x = 1
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	F = int64(base.AtomicRmwSubU64((*uint64)(unsafe.Add(b, uint64(j))), base.Ui64(x)))
	if F != x {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1399(m, j)
	b = m.M
	a = m.StepsLeft
a:
	m.G0 = e + 16
	m.StepsLeft = a
	return
e:
	z = 2
	goto g
h:
	m.StepsLeft = a - 1
	Fn227(m, c)
	b = m.M
	a = m.StepsLeft
	goto i
j:
	m.StepsLeft = a - 1
	Fn5083(m, n)
	b = m.M
	a = m.StepsLeft
	goto k
l:
	m.StepsLeft = a - 1
	Fn227(m, c)
	b = m.M
	a = m.StepsLeft
	goto m
n:
	m.StepsLeft = a - 1
	Fn5083(m, i)
	b = m.M
	a = m.StepsLeft
	goto o
p:
	R = int32(*(*uint8)(unsafe.Add(b, _consts[192])))
	if R != 0 {
		goto a
	}
	S = 1
	*(*uint8)(unsafe.Add(b, _consts[192])) = uint8(S)
	w = 0
	m.StepsLeft = a - 1
	Fn427(m, 292854, 448, w, w)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn5110(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn3483(m, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn5111(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	if !guarded && m.MemSize.Load() < uint64(_consts[193]) {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, _consts[194]))
	m.StepsLeft = a - 1
	Fn3513(m, c, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn5114(m *base.Module, l0 int64) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, q, r, j, k, l int32
	var b, s, d, e, i, g, t, u, h, f, v, o, p int64
	if guarded && uint64(l0+800) >= m.MaxMem || !guarded && uint64(l0+800)|(m.MemSize.Load()-uint64(l0+800+4)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int32)(unsafe.Add(a, uint64(l0+800)))
	if n&-526337 != 0 {
		k = -22
		goto a
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[195]) {
		panic(oob{})
	}
	q = *(*int32)(unsafe.Add(a, _consts[196]))
	m.StepsLeft = c - 1
	b = Fn5078(m, 293784, 1)
	a = m.M
	c = m.StepsLeft
	if 18446744073709547520 < uint64(b) {
		goto c
	}
	s = *(*int64)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = c - 1
	d = Fn3508(m, s, 4197568, 32)
	a = m.M
	c = m.StepsLeft
	if d == 0 {
		goto d
	}
	if guarded && uint64(b+136) >= m.MaxMem || !guarded && uint64(b+136)|(m.MemSize.Load()-uint64(b+136+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+136))) = d
	e = 24
	i = 0
	if guarded && uint64(d+e) >= m.MaxMem || !guarded && uint64(d+e)|(m.MemSize.Load()-uint64(d+e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+e))) = i
	if guarded && uint64(d+16) >= m.MaxMem || !guarded && uint64(d+16)|(m.MemSize.Load()-uint64(d+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+16))) = -4294950912
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d))) = d
	*(*int64)(unsafe.Add(a, uint64(d+8))) = d
	if guarded && uint64(b+60) >= m.MaxMem || !guarded && uint64(b+60)|(m.MemSize.Load()-uint64(b+60+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+60))) = q
	g = m.G1
	if guarded && uint64(g+976) >= m.MaxMem || !guarded && uint64(g+976)|(m.MemSize.Load()-uint64(g+976+8)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(a, uint64(g+976)))
	m.StepsLeft = c - 1
	u = Fn3730(m, t)
	a = m.M
	c = m.StepsLeft
	if !guarded && uint64(b+184)|(m.MemSize.Load()-uint64(b+184+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+184))) = i
	*(*int64)(unsafe.Add(a, uint64(b+176))) = i
	*(*int64)(unsafe.Add(a, uint64(b+168))) = 72057611217797120
	*(*int32)(unsafe.Add(a, uint64(b+160))) = 0
	h = 144
	*(*int64)(unsafe.Add(a, uint64(b+h))) = u
	if !guarded && uint64(g+1512)|(m.MemSize.Load()-uint64(g+1512+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(a, uint64(g+1512)))
	if guarded && uint64(f+h) >= m.MaxMem || !guarded && uint64(f+h)|(m.MemSize.Load()-uint64(f+h+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, uint64(f+h)))
	if guarded && uint64(f+e) >= m.MaxMem || !guarded && uint64(f+e)|(m.MemSize.Load()-uint64(f+e+4)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int32)(unsafe.Add(a, uint64(f+e)))
	m.StepsLeft = c - 1
	o = Fn1029(m, v, r, 8)
	a = m.M
	c = m.StepsLeft
	if !guarded && uint64(b+192)|(m.MemSize.Load()-uint64(b+192+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+192))) = o
	if o != i {
		goto e
	}
	p = -24
f:
	m.StepsLeft = c - 1
	Fn5075(m, b)
	a = m.M
	c = m.StepsLeft
	l = base.I32_wrap_i64(p)
b:
	m.StepsLeft = c
	return base.I64_extend_i32_s(l)
a:
	l = k
	goto b
c:
	l = base.I32_wrap_i64(b)
	goto b
e:
	m.StepsLeft = c - 1
	j = Fn5178(m, 294305, 294320, b, n)
	a = m.M
	c = m.StepsLeft
	if 0 <= j {
		k = j
		goto a
	}
	m.StepsLeft = c - 1
	Fn5075(m, b)
	a = m.M
	c = m.StepsLeft
	k = j
	goto a
d:
	p = -12
	goto f
}
func Fn5116(m *base.Module, l0 int64) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, p, k, j int32
	var b, q, d, e, i, g, r, s, h, f, t, l, n int64
	if !guarded && m.MemSize.Load() < uint64(_consts[195]) {
		panic(oob{})
	}
	o = *(*int32)(unsafe.Add(a, _consts[196]))
	m.StepsLeft = c - 1
	b = Fn5078(m, 293784, 1)
	a = m.M
	c = m.StepsLeft
	if 18446744073709547520 < uint64(b) {
		goto c
	}
	q = *(*int64)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = c - 1
	d = Fn3508(m, q, 4197568, 32)
	a = m.M
	c = m.StepsLeft
	if d == 0 {
		goto d
	}
	if guarded && uint64(b+136) >= m.MaxMem || !guarded && uint64(b+136)|(m.MemSize.Load()-uint64(b+136+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+136))) = d
	e = 24
	i = 0
	if guarded && uint64(d+e) >= m.MaxMem || !guarded && uint64(d+e)|(m.MemSize.Load()-uint64(d+e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+e))) = i
	if guarded && uint64(d+16) >= m.MaxMem || !guarded && uint64(d+16)|(m.MemSize.Load()-uint64(d+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+16))) = -4294950912
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d))) = d
	*(*int64)(unsafe.Add(a, uint64(d+8))) = d
	if guarded && uint64(b+60) >= m.MaxMem || !guarded && uint64(b+60)|(m.MemSize.Load()-uint64(b+60+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+60))) = o
	g = m.G1
	if guarded && uint64(g+976) >= m.MaxMem || !guarded && uint64(g+976)|(m.MemSize.Load()-uint64(g+976+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(a, uint64(g+976)))
	m.StepsLeft = c - 1
	s = Fn3730(m, r)
	a = m.M
	c = m.StepsLeft
	if !guarded && uint64(b+184)|(m.MemSize.Load()-uint64(b+184+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+184))) = i
	*(*int64)(unsafe.Add(a, uint64(b+176))) = i
	*(*int64)(unsafe.Add(a, uint64(b+168))) = 72057611217797120
	*(*int32)(unsafe.Add(a, uint64(b+160))) = 0
	h = 144
	*(*int64)(unsafe.Add(a, uint64(b+h))) = s
	if !guarded && uint64(g+1512)|(m.MemSize.Load()-uint64(g+1512+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(a, uint64(g+1512)))
	if guarded && uint64(f+h) >= m.MaxMem || !guarded && uint64(f+h)|(m.MemSize.Load()-uint64(f+h+8)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(a, uint64(f+h)))
	if guarded && uint64(f+e) >= m.MaxMem || !guarded && uint64(f+e)|(m.MemSize.Load()-uint64(f+e+4)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int32)(unsafe.Add(a, uint64(f+e)))
	m.StepsLeft = c - 1
	l = Fn1029(m, t, p, 8)
	a = m.M
	c = m.StepsLeft
	if !guarded && uint64(b+192)|(m.MemSize.Load()-uint64(b+192+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+192))) = l
	if l != i {
		goto e
	}
	n = -24
f:
	m.StepsLeft = c - 1
	Fn5075(m, b)
	a = m.M
	c = m.StepsLeft
	j = base.I32_wrap_i64(n)
a:
	m.StepsLeft = c
	return base.I64_extend_i32_s(j)
b:
	j = k
	goto a
c:
	j = base.I32_wrap_i64(b)
	goto a
e:
	m.StepsLeft = c - 1
	k = Fn5178(m, 294305, 294320, b, 0)
	a = m.M
	c = m.StepsLeft
	if 0 <= k {
		goto b
	}
	m.StepsLeft = c - 1
	Fn5075(m, b)
	a = m.M
	c = m.StepsLeft
	goto b
d:
	n = -12
	goto f
}
func Fn5123(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	if guarded && uint64(l1+24) >= m.MaxMem || !guarded && uint64(l1+24)|(m.MemSize.Load()-uint64(l1+24+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l1+24)))
	m.StepsLeft = a - 1
	Fn5075(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn5131(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	if !guarded && m.MemSize.Load() < uint64(_consts[197]) {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, _consts[193]))
	m.StepsLeft = a - 1
	Fn3513(m, c, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn5141(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	return -22
}
func Fn5148(m *base.Module, l0 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, o, k, p, q, f, r, s, g int32
	var t, c, l, d, i, j, e, h int64
	if guarded && uint64(l0+800) >= m.MaxMem || !guarded && uint64(l0+800)|(m.MemSize.Load()-uint64(l0+800+4)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int32)(unsafe.Add(b, uint64(l0+800)))
	if n&-524289 != 0 {
		goto c
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[131]) {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(b, _consts[198]))
	m.StepsLeft = a - 1
	c = Fn3508(m, t, 3520, 200)
	b = m.M
	a = m.StepsLeft
	if c == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn1487(m, c)
	b = m.M
	a = m.StepsLeft
	l = 0
	if guarded && uint64(c+88) >= m.MaxMem || !guarded && uint64(c+88)|(m.MemSize.Load()-uint64(c+88+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(c+88))) = l
	m.StepsLeft = a - 1
	Fn1382(m, c+24)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1382(m, c+48)
	b = m.M
	a = m.StepsLeft
	if !guarded && uint64(c+112)|(m.MemSize.Load()-uint64(c+112+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(c+112))) = -1
	*(*int64)(unsafe.Add(b, uint64(c+104))) = l
	*(*int64)(unsafe.Add(b, uint64(c+96))) = l
	d = c + 72
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(d))) = d
	*(*int64)(unsafe.Add(b, uint64(c+80))) = d
	o = 1
	i = m.G1
	if guarded && uint64(i+1512) >= m.MaxMem || !guarded && uint64(i+1512)|(m.MemSize.Load()-uint64(i+1512+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(b, uint64(i+1512)))
	if guarded && uint64(j+136) >= m.MaxMem || !guarded && uint64(j+136)|(m.MemSize.Load()-uint64(j+136+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(b, uint64(j+136)))
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+4)) >= 1<<48 {
		panic(oob{})
	}
	k = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(b, uint64(e))), base.Ui32(o)))
	if k == 0 {
		goto e
	}
	if 0 <= k+1|k {
		goto f
	}
	p = o
g:
	m.StepsLeft = a - 1
	Fn8760(m, e, p)
	b = m.M
	a = m.StepsLeft
f:
	if !guarded && uint64(c+164)|(m.MemSize.Load()-uint64(c+164+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(c+164))) = 1
	*(*int64)(unsafe.Add(b, uint64(c+128))) = e
	q = n | 2
	m.StepsLeft = a - 1
	f = Fn4488(m, q)
	b = m.M
	a = m.StepsLeft
	if 0 <= f {
		goto h
	}
	m.StepsLeft = a - 1
	Fn5170(m, c)
	b = m.M
	a = m.StepsLeft
	g = f
a:
	m.StepsLeft = a
	return base.I64_extend_i32_s(g)
c:
	g = -22
	goto a
d:
	g = -12
	goto a
e:
	p = 2
	goto g
b:
	m.StepsLeft = a - 1
	Fn5170(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn4489(m, f)
	b = m.M
	a = m.StepsLeft
	g = s
	goto a
h:
	m.StepsLeft = a - 1
	h = Fn5175(m, 296557, 296208, c, q)
	b = m.M
	a = m.StepsLeft
	if uint64(h) <= 18446744073709547520 {
		goto i
	}
	r = base.I32_wrap_i64(h)
	if r != 0 {
		s = r
		goto b
	}
j:
	*(*int64)(unsafe.Add(b, uint64(c+136))) = h
	m.StepsLeft = a - 1
	Fn4490(m, f, h)
	b = m.M
	a = m.StepsLeft
	g = f
	goto a
i:
	if h != 0 {
		goto j
	}
	s = -12
	goto b
}
func Fn5167(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn5157(m, l0, l1, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5211(m *base.Module, l0 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var k, g, d, h, l, i, j, f int32
	var n, b, e int64
	if guarded && uint64(l0+800) >= m.MaxMem || !guarded && uint64(l0+800)|(m.MemSize.Load()-uint64(l0+800+4)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int32)(unsafe.Add(c, uint64(l0+800)))
	if !guarded && m.MemSize.Load() < uint64(_consts[199]) {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(c, _consts[67]))
	m.StepsLeft = a - 1
	b = Fn3508(m, n, 3264, 48)
	c = m.M
	a = m.StepsLeft
	if b == 0 {
		goto d
	}
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(c, uint64(b))) = 1
	m.StepsLeft = a - 1
	Fn1382(m, b+8)
	c = m.M
	a = m.StepsLeft
	if !guarded && uint64(b+40)|(m.MemSize.Load()-uint64(b+40+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(c, uint64(b+40))) = 0
	*(*int64)(unsafe.Add(c, uint64(b+32))) = base.I64_extend_i32_u(k)
	g = 2
	m.StepsLeft = a - 1
	d = Fn4488(m, g)
	c = m.M
	a = m.StepsLeft
	if d < 0 {
		goto e
	}
	m.StepsLeft = a - 1
	e = Fn5177(m, 298342, 298000, b, g, 134217728)
	c = m.M
	a = m.StepsLeft
	if uint64(e) <= 18446744073709547520 {
		goto f
	}
	h = base.I32_wrap_i64(e)
	if h != 0 {
		i = h
		goto a
	}
g:
	m.StepsLeft = a - 1
	l = Fn16268(m, 2234400, 0, -1, 3264)
	c = m.M
	a = m.StepsLeft
	if !guarded && uint64(b+44)|(m.MemSize.Load()-uint64(b+44+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(c, uint64(b+44))) = l
	m.StepsLeft = a - 1
	Fn4490(m, d, e)
	c = m.M
	a = m.StepsLeft
	f = d
b:
	m.StepsLeft = a
	return base.I64_extend_i32_s(f)
d:
	f = -12
	goto b
c:
	if uint64(b) <= 18446744073709547520 {
		goto h
	}
i:
	f = j
	goto b
e:
	j = d
	goto c
a:
	m.StepsLeft = a - 1
	Fn4489(m, d)
	c = m.M
	a = m.StepsLeft
	j = i
	goto c
f:
	if e != 0 {
		goto g
	}
	i = -12
	goto a
h:
	m.StepsLeft = a - 1
	Fn3483(m, b)
	c = m.M
	a = m.StepsLeft
	goto i
}
func Fn5237(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	if !guarded && m.MemSize.Load() < uint64(_consts[200]) {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, _consts[201]))
	m.StepsLeft = a - 1
	Fn3513(m, c, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn5243(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, h, b, i, f, e, j, d, k, l int64
	var n int32
	_ = l
	g = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	i = int64(base.AtomicRmwXorU64((*uint64)(unsafe.Add(c, uint64(l1))), base.Ui64(int64(1))))
	if i&128 != g {
		goto b
	}
c:
	m.G0 = b + 16
	m.StepsLeft = a
	return -5
b:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(c, uint64(b)+8)) = 0
	*(*int64)(unsafe.Add(c, uint64(b))) = l1
	f = int64(uint64(l1*7046029254386353131)>>56) * 24
	e = f + 1165952
	m.StepsLeft = a - 1
	j = Fn1533(m, e)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1406(m, e, b)
	c = m.M
	a = m.StepsLeft
	d = f + 1165960
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(c, uint64(d)))
	if k != d {
		goto d
	}
a:
	l = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(c, uint64(l1))), base.Ui64(int64(-129))))
e:
	m.StepsLeft = a - 1
	Fn1536(m, e, j)
	c = m.M
	a = m.StepsLeft
	goto c
d:
	n = *(*int32)(unsafe.Add(c, uint64(b)+12))
	if n != 0 {
		goto e
	}
	goto a
	goto a
}
func Fn5257(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn5250(m, l0+-64)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn5303(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, i, f, b, j, e, g, h int64
	var k, l int32
	d = l0 + 128
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(c, uint64(d)))
	if i != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return 0
c:
	f = *(*int64)(unsafe.Add(c, uint64(d)))
	if f == 0 {
		goto a
	}
	b = f
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if guarded && uint64(b+8) >= m.MaxMem || !guarded && uint64(b+8)|(m.MemSize.Load()-uint64(b+8+4)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int32)(unsafe.Add(c, uint64(b+8)))
	if k != 17921 {
		goto f
	}
	m.StepsLeft = a - 1
	j = Fn1539(m, b)
	c = m.M
	a = m.StepsLeft
	if !guarded && uint64(b+24)|(m.MemSize.Load()-uint64(b+24+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(c, uint64(b+24)))
	if e == 0 {
		goto b
	}
	if guarded && uint64(e+56) >= m.MaxMem || !guarded && uint64(e+56)|(m.MemSize.Load()-uint64(e+56+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(c, uint64(e+56)))
	if g == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(c, uint64(b+12)))
	m.StepsLeft = a - 1
	Fn4277(m, g, l, 3)
	c = m.M
	a = m.StepsLeft
b:
	m.StepsLeft = a - 1
	Fn1542(m, b, j)
	c = m.M
	a = m.StepsLeft
	h = *(*int64)(unsafe.Add(c, uint64(b+16)))
	if h != 0 {
		b = h
		goto e
	}
a:
	goto d
f:
	m.StepsLeft = a - 1
	Fn1568(m, 276680, 0)
	c = m.M
	a = m.StepsLeft
	goto a
}
func Fn5314(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn3483(m, l0-112)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn5315(m *base.Module, l0 int64) int32 {
	a := m.M
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0))) = 302240
	return 0
}
func Fn5329(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, c int64
	var f int32
	_ = e
	d = 2235160
	m.StepsLeft = b - 1
	Fn1544(m, 12033636)
	a = m.M
	b = m.StepsLeft
	e = 2231264
	if !guarded && m.MemSize.Load() < uint64(_consts[202]) {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, _consts[203]))
	*(*int64)(unsafe.Add(a, _consts[203])) = d
	if !guarded && m.MemSize.Load() < uint64(_consts[204]) {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, _consts[205])) = 2231256
	if !guarded && m.MemSize.Load() < uint64(_consts[206]) {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, _consts[204])) = c
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c))) = d
	f = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[207]) {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, _consts[208])) = uint8(f)
	m.StepsLeft = b
	return 0
}
func Fn5331(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, c int64
	var f int32
	_ = e
	d = 2235208
	m.StepsLeft = b - 1
	Fn1544(m, 12033636)
	a = m.M
	b = m.StepsLeft
	e = 2231264
	if !guarded && m.MemSize.Load() < uint64(_consts[202]) {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, _consts[203]))
	*(*int64)(unsafe.Add(a, _consts[203])) = d
	if !guarded && m.MemSize.Load() < uint64(_consts[209]) {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, _consts[210])) = 2231256
	if !guarded && m.MemSize.Load() < uint64(_consts[211]) {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, _consts[209])) = c
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c))) = d
	f = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[207]) {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, _consts[208])) = uint8(f)
	m.StepsLeft = b
	return 0
}
func Fn5336(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, c int64
	var f int32
	_ = e
	d = 2235256
	m.StepsLeft = b - 1
	Fn1544(m, 12033636)
	a = m.M
	b = m.StepsLeft
	e = 2231264
	if !guarded && m.MemSize.Load() < uint64(_consts[202]) {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, _consts[203]))
	*(*int64)(unsafe.Add(a, _consts[203])) = d
	if !guarded && m.MemSize.Load() < uint64(_consts[212]) {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, _consts[213])) = 2231256
	if !guarded && m.MemSize.Load() < uint64(_consts[214]) {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, _consts[212])) = c
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c))) = d
	f = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[207]) {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, _consts[208])) = uint8(f)
	m.StepsLeft = b
	return 0
}
func Fn5354(m *base.Module, l0 int64, l1 int32) int64 {
	var g uint32
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var i, j, d, q, k, r, s, t, u, l, b, v, e, n, h, w int64
	var o, x, y, f, p int32
	i = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(c, uint64(l0)))
	if !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+4)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int32)(unsafe.Add(c, uint64(l0+8)))
	d = j + base.I64_extend_i32_u(int32(uint32(l1*1640531527)>>(uint(32-o)%32)))<<3
	if guarded {
		if uint64(j)+uint64(base.I64_extend_i32_u(int32(uint32(l1*1640531527)>>(uint(32-o)%32))))*8 >= m.MaxMem {
			panic(oob{})
		}
	}
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(c, uint64(d)))
	if base.I32_wrap_i64(q)&1 == 0 {
		goto f
	}
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn167(m)
	c = m.M
	a = m.StepsLeft
	t = *(*int64)(unsafe.Add(c, uint64(d)))
	if base.I32_wrap_i64(t)&1 != 0 {
		goto b
	}
	goto e
g:
	m.StepsLeft = a
	return h
h:
	u = *(*int64)(unsafe.Add(c, uint64(d)))
	l = u & -2
	if l == 0 {
		h = i
		goto c
	}
	b = l
i:
	g++
	if g&8191 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if guarded && uint64(b+20) >= m.MaxMem || !guarded && uint64(b+20)|(m.MemSize.Load()-uint64(b+20+4)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int32)(unsafe.Add(c, uint64(b+20)))
	if x != l1 {
		goto a
	}
	if !guarded && uint64(b+24)|(m.MemSize.Load()-uint64(b+24+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(c, uint64(b+24)))
	if v&2 == 0 {
		goto a
	}
	e = b + 16
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+4)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int32)(unsafe.Add(c, uint64(e)))
	f = y
j:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto a
	}
	p = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(c, uint64(e))), base.Ui32(f), base.Ui32(f+1)))
	if f != p {
		f = p
		goto j
	}
	h = b - 16
c:
	w = *(*int64)(unsafe.Add(c, uint64(d)))
	*(*int64)(unsafe.Add(c, uint64(d))) = w & -2
	goto g
f:
	k = 1
	r = 0
	s = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(c, uint64(d))), base.Ui64(k)))
	if s&k == r {
		goto h
	}
	goto b
d:
	h = i
	goto c
a:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(c, uint64(b)))
	if n != 0 {
		b = n
		goto i
	}
	goto d
	goto d
}
func Fn5356(m *base.Module, l0 int64, l1 int64) int64 {
	var h uint32
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, l, u, v, w, e, n, o, x, p int32
	var q, r, d, y, s, z, A, B, C, D, E, j, c, F, f, t int64
	var k, G, g int64
	_ = u
	if guarded && uint64(l1+36) >= m.MaxMem || !guarded && uint64(l1+36)|(m.MemSize.Load()-uint64(l1+36+4)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int32)(unsafe.Add(b, uint64(l1+36)))
	q = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(b, uint64(l0)))
	if !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+4)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int32)(unsafe.Add(b, uint64(l0+8)))
	d = r + base.I64_extend_i32_u(int32(uint32(i*1640531527)>>(uint(32-l)%32)))<<3
	if guarded {
		if uint64(r)+uint64(base.I64_extend_i32_u(int32(uint32(i*1640531527)>>(uint(32-l)%32))))*8 >= m.MaxMem {
			panic(oob{})
		}
	}
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(b, uint64(d)))
	if base.I32_wrap_i64(y)&1 == 0 {
		goto h
	}
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn167(m)
	b = m.M
	a = m.StepsLeft
	B = *(*int64)(unsafe.Add(b, uint64(d)))
	if base.I32_wrap_i64(B)&1 != 0 {
		goto b
	}
	goto g
c:
	m.StepsLeft = a
	return k
i:
	u = base.B2i32(l1 == 0)
	if l1 == 0 {
		goto d
	}
	if guarded && uint64(l1+24) >= m.MaxMem || !guarded && uint64(l1+24)|(m.MemSize.Load()-uint64(l1+24+8)) >= 1<<48 {
		panic(oob{})
	}
	C = *(*int64)(unsafe.Add(b, uint64(l1+24)))
	if C == 0 {
		goto d
	}
	if guarded && uint64(l1+16) >= m.MaxMem || !guarded && uint64(l1+16)|(m.MemSize.Load()-uint64(l1+16+8)) >= 1<<48 {
		panic(oob{})
	}
	D = *(*int64)(unsafe.Add(b, uint64(l1+16)))
	j = D
j:
	if j == 0 {
		k = q
		goto e
	}
	c = j
k:
	h++
	if h&8191 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if guarded && uint64(c+20) >= m.MaxMem || !guarded && uint64(c+20)|(m.MemSize.Load()-uint64(c+20+4)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int32)(unsafe.Add(b, uint64(c+20)))
	if v != i {
		goto a
	}
	if !guarded && uint64(c+24)|(m.MemSize.Load()-uint64(c+24+8)) >= 1<<48 {
		panic(oob{})
	}
	F = *(*int64)(unsafe.Add(b, uint64(c+24)))
	if F&2 == 0 {
		goto a
	}
	f = c + 16
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+4)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int32)(unsafe.Add(b, uint64(f)))
	e = w
l:
	h++
	if h&16383 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto a
	}
	n = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint64(f))), base.Ui32(e), base.Ui32(e+1)))
	if e != n {
		e = n
		goto l
	}
	k = c - 16
e:
	G = *(*int64)(unsafe.Add(b, uint64(d)))
	*(*int64)(unsafe.Add(b, uint64(d))) = G & -2
	if l1 == 0 {
		goto f
	}
	g = l1 + 32
	o = 1
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+4)) >= 1<<48 {
		panic(oob{})
	}
	x = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint64(g))), base.Ui32(o)))
	p = x - o
	if p != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn5352(m, l0, l1)
	b = m.M
	a = m.StepsLeft
f:
	goto c
h:
	s = 1
	z = 0
	A = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(b, uint64(d))), base.Ui64(s)))
	if A&s == z {
		goto i
	}
	goto b
d:
	E = *(*int64)(unsafe.Add(b, uint64(d)))
	j = E & -2
	goto j
n:
	k = q
	goto e
a:
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(b, uint64(c)))
	if t != 0 {
		c = t
		goto k
	}
	goto n
m:
	if 2 < uint32(p) {
		goto f
	}
	m.StepsLeft = a - 1
	Fn1399(m, g)
	b = m.M
	a = m.StepsLeft
	goto c
}
func Fn5359(m *base.Module, l0 int64) {
	var a int64
	_ = a
	if guarded && uint64(l0+40) >= m.MaxMem || !guarded && uint64(l0+40)|(m.MemSize.Load()-uint64(l0+40+8)) >= 1<<48 {
		panic(oob{})
	}
	a = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(m.M, uint64(l0+40))), base.Ui64(int64(1))))
	return
}
func Fn5361(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.M
	var a, c int64
	if guarded && uint64(l0+88) >= m.MaxMem || !guarded && uint64(l0+88)|(m.MemSize.Load()-uint64(l0+88+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+88)))
	if guarded && uint64(a+48) >= m.MaxMem || !guarded && uint64(a+48)|(m.MemSize.Load()-uint64(a+48+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(a+48)))
	return c
}
func Fn5369(m *base.Module, l0 int64, l1 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn5370(m, 2233136, 0, l0, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5440(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn8272(m, 12048360, 4, 64, 5)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5473(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn5474(m, l0, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn5487(m *base.Module, l0 int64) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, b, c, f, g, h int64
	var i int32
	e = 0
	i = 0
	base.MemoryFill64(m, l0+72, i, int64(544))
	b = l0 + 568
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b))) = b
	if !guarded && uint64(l0+576)|(m.MemSize.Load()-uint64(l0+576+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+576))) = b
	c = l0 + 288
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c))) = c
	*(*int64)(unsafe.Add(a, uint64(l0+296))) = c
	f = l0 + 336
	*(*int64)(unsafe.Add(a, uint64(f))) = f
	*(*int64)(unsafe.Add(a, uint64(l0+344))) = f
	g = l0 + 304
	*(*int64)(unsafe.Add(a, uint64(g))) = g
	*(*int64)(unsafe.Add(a, uint64(l0+312))) = g
	*(*int64)(unsafe.Add(a, uint64(l0+432))) = e
	*(*int64)(unsafe.Add(a, uint64(l0+424))) = 141733920768
	h = l0 + 320
	*(*int64)(unsafe.Add(a, uint64(h))) = h
	*(*int64)(unsafe.Add(a, uint64(l0+328))) = h
	m.StepsLeft = d - 1
	Fn1507(m, l0+536)
	a = m.M
	d = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(l0+488))) = e
	*(*int64)(unsafe.Add(a, uint64(l0+480))) = e
	*(*int32)(unsafe.Add(a, uint64(l0+532))) = i
	m.StepsLeft = d
	return
}
func Fn5513(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn4036(m, l0, 2456)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5535(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn5536(m, l0, l1, 324288, 43)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5538(m *base.Module, l0 int64, l1 int64, l2 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, e, i, c, r, s, t, d, j, k, u, v, l, g, f, h int64
	var n, w, x, y, z, o, p int32
	if guarded && uint64(l0-72) >= m.MaxMem || !guarded && uint64(l0-72)|(m.MemSize.Load()-uint64(l0-72+8)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(b, uint64(l0-72)))
	m.StepsLeft = a - 1
	e = Fn853(m, q)
	b = m.M
	a = m.StepsLeft
	if e == 0 {
		goto d
	}
	i = -2
	if guarded {
		if uint64(_consts[215]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(l1)+36 >= m.MaxMem {
			panic(oob{})
		}
	}
	c = 324288
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !guarded && uint64(c+8)|(m.MemSize.Load()-uint64(c+8+4)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int32)(unsafe.Add(b, uint64(c+8)))
	if !guarded && uint64(l1+36)|(m.MemSize.Load()-uint64(l1+36+4)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int32)(unsafe.Add(b, uint64(l1+36)))
	if n != w {
		goto a
	}
	if !guarded && uint64(l1+40)|(m.MemSize.Load()-uint64(l1+40+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(b, uint64(l1+40)))
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(b, uint64(c)))
	m.StepsLeft = a - 1
	x = Fn16406(m, r, s, base.I64_extend_i32_u(n))
	b = m.M
	a = m.StepsLeft
	if x != 0 {
		goto a
	}
	if !guarded && uint64(l1+104)|(m.MemSize.Load()-uint64(l1+104+8)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(b, uint64(l1+104)))
	if !guarded && uint64(c+12)|(m.MemSize.Load()-uint64(c+12+2)) >= 1<<48 {
		panic(oob{})
	}
	y = int32(*(*uint16)(unsafe.Add(b, uint64(c+12))))
	m.StepsLeft = a - 1
	d = Fn5528(m, t, e, y)
	b = m.M
	a = m.StepsLeft
	if d == 0 {
		g = i
		goto b
	}
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+2)) >= 1<<48 {
		panic(oob{})
	}
	z = int32(*(*uint16)(unsafe.Add(b, uint64(d))))
	if z&61440 == 16384 {
		goto f
	}
g:
	if !guarded && uint64(c+16)|(m.MemSize.Load()-uint64(c+16+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(b, uint64(c+16)))
	if j != 0 {
		goto h
	}
i:
	if !guarded && uint64(c+24)|(m.MemSize.Load()-uint64(c+24+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(b, uint64(c+24)))
	if k != 0 {
		goto j
	}
k:
	if !guarded && uint64(c+32)|(m.MemSize.Load()-uint64(c+32+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(b, uint64(c+32)))
	if guarded && uint64(d-56) >= m.MaxMem || !guarded && uint64(d-56)|(m.MemSize.Load()-uint64(d-56+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(d-56))) = u
	m.StepsLeft = a - 1
	Fn5530(m, e, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	v = Fn4375(m, d, l1, 315008)
	b = m.M
	a = m.StepsLeft
	g = v
b:
	f = e + 40
	o = 1
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+4)) >= 1<<48 {
		panic(oob{})
	}
	p = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint64(f))), base.Ui32(o)))
	if p != o {
		goto l
	}
	m.StepsLeft = a - 1
	Fn1759(m, e+2184, 666)
	b = m.M
	a = m.StepsLeft
m:
	h = g
c:
	m.StepsLeft = a
	return h
d:
	h = -2
	goto c
n:
	g = i
	goto b
a:
	l = c + 40
	if uint64(l) < 326008 {
		c = l
		goto e
	}
	goto n
f:
	m.StepsLeft = a - 1
	Fn4402(m, d, 2)
	b = m.M
	a = m.StepsLeft
	goto g
h:
	if !guarded && uint64(d+32)|(m.MemSize.Load()-uint64(d+32+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(d+32))) = j
	goto i
j:
	if !guarded && uint64(d+328)|(m.MemSize.Load()-uint64(d+328+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(d+328))) = k
	goto k
l:
	if 0 < p {
		goto m
	}
	m.StepsLeft = a - 1
	Fn8760(m, f, 3)
	b = m.M
	a = m.StepsLeft
	h = g
	goto c
}
func Fn5552(m *base.Module, l0 int64, l1 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, e, l, h, n, d, i, f, g int64
	var o, j int32
	if !guarded && m.MemSize.Load() < uint64(_consts[18]) {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = c - 1
	b = Fn3508(m, k, 4197568, 32)
	a = m.M
	c = m.StepsLeft
	if b != 0 {
		goto a
	}
b:
	j = -12
c:
	m.StepsLeft = c
	return j
a:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b))) = 2126
	if !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+16))) = 2127
	e = 24
	if !guarded && uint64(b+e)|(m.MemSize.Load()-uint64(b+e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+e))) = 2469
	*(*int64)(unsafe.Add(a, uint64(b+8))) = 2128
	if guarded && uint64(l1+e) >= m.MaxMem || !guarded && uint64(l1+e)|(m.MemSize.Load()-uint64(l1+e+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, uint64(l1+e)))
	if l != 0 {
		goto d
	}
e:
	if !guarded && m.MemSize.Load() < uint64(_consts[20]) {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = c - 1
	d = Fn3490(m, n, 3520)
	a = m.M
	c = m.StepsLeft
	if d != 0 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn3483(m, b)
	a = m.M
	c = m.StepsLeft
	goto b
d:
	h = 0
	m.StepsLeft = c - 1
	Fn427(m, 281288, 62, h, h)
	a = m.M
	c = m.StepsLeft
	goto e
f:
	i = l1 + 24
	*(*int64)(unsafe.Add(a, uint64(i))) = d
	m.StepsLeft = c - 1
	Fn1487(m, d+56)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(d+96) >= m.MaxMem || !guarded && uint64(d+96)|(m.MemSize.Load()-uint64(d+96+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+96))) = l1
	if guarded && uint64(d+80) >= m.MaxMem || !guarded && uint64(d+80)|(m.MemSize.Load()-uint64(d+80+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+80))) = b
	f = l1 + 4
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+4)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int32)(unsafe.Add(a, uint64(f)))
	*(*int32)(unsafe.Add(a, uint64(f))) = o & -17
	g = *(*int64)(unsafe.Add(a, uint64(i)))
	if guarded && uint64(g+104) >= m.MaxMem || !guarded && uint64(g+104)|(m.MemSize.Load()-uint64(g+104+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+104))) = l0
	j = 0
	goto c
}
func Fn5555(m *base.Module, l0 int64, l1 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, e, l, h, n, d, i, f, g int64
	var o, j int32
	if !guarded && m.MemSize.Load() < uint64(_consts[18]) {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = c - 1
	b = Fn3508(m, k, 4197568, 32)
	a = m.M
	c = m.StepsLeft
	if b != 0 {
		goto a
	}
b:
	j = -12
c:
	m.StepsLeft = c
	return j
a:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b))) = 2126
	if !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+16))) = 2127
	e = 24
	if !guarded && uint64(b+e)|(m.MemSize.Load()-uint64(b+e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+e))) = 2470
	*(*int64)(unsafe.Add(a, uint64(b+8))) = 2128
	if guarded && uint64(l1+e) >= m.MaxMem || !guarded && uint64(l1+e)|(m.MemSize.Load()-uint64(l1+e+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, uint64(l1+e)))
	if l != 0 {
		goto d
	}
e:
	if !guarded && m.MemSize.Load() < uint64(_consts[20]) {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = c - 1
	d = Fn3490(m, n, 3520)
	a = m.M
	c = m.StepsLeft
	if d != 0 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn3483(m, b)
	a = m.M
	c = m.StepsLeft
	goto b
d:
	h = 0
	m.StepsLeft = c - 1
	Fn427(m, 281288, 62, h, h)
	a = m.M
	c = m.StepsLeft
	goto e
f:
	i = l1 + 24
	*(*int64)(unsafe.Add(a, uint64(i))) = d
	m.StepsLeft = c - 1
	Fn1487(m, d+56)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(d+96) >= m.MaxMem || !guarded && uint64(d+96)|(m.MemSize.Load()-uint64(d+96+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+96))) = l1
	if guarded && uint64(d+80) >= m.MaxMem || !guarded && uint64(d+80)|(m.MemSize.Load()-uint64(d+80+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+80))) = b
	f = l1 + 4
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+4)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int32)(unsafe.Add(a, uint64(f)))
	*(*int32)(unsafe.Add(a, uint64(f))) = o & -17
	g = *(*int64)(unsafe.Add(a, uint64(i)))
	if guarded && uint64(g+104) >= m.MaxMem || !guarded && uint64(g+104)|(m.MemSize.Load()-uint64(g+104+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+104))) = l0
	j = 0
	goto c
}
func Fn5559(m *base.Module, l0 int64, l1 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, e, l, h, n, d, i, f, g int64
	var o, j int32
	if !guarded && m.MemSize.Load() < uint64(_consts[18]) {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = c - 1
	b = Fn3508(m, k, 4197568, 32)
	a = m.M
	c = m.StepsLeft
	if b != 0 {
		goto a
	}
b:
	j = -12
c:
	m.StepsLeft = c
	return j
a:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b))) = 2126
	if !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+16))) = 2127
	e = 24
	if !guarded && uint64(b+e)|(m.MemSize.Load()-uint64(b+e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+e))) = 2471
	*(*int64)(unsafe.Add(a, uint64(b+8))) = 2128
	if guarded && uint64(l1+e) >= m.MaxMem || !guarded && uint64(l1+e)|(m.MemSize.Load()-uint64(l1+e+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, uint64(l1+e)))
	if l != 0 {
		goto d
	}
e:
	if !guarded && m.MemSize.Load() < uint64(_consts[20]) {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = c - 1
	d = Fn3490(m, n, 3520)
	a = m.M
	c = m.StepsLeft
	if d != 0 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn3483(m, b)
	a = m.M
	c = m.StepsLeft
	goto b
d:
	h = 0
	m.StepsLeft = c - 1
	Fn427(m, 281288, 62, h, h)
	a = m.M
	c = m.StepsLeft
	goto e
f:
	i = l1 + 24
	*(*int64)(unsafe.Add(a, uint64(i))) = d
	m.StepsLeft = c - 1
	Fn1487(m, d+56)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(d+96) >= m.MaxMem || !guarded && uint64(d+96)|(m.MemSize.Load()-uint64(d+96+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+96))) = l1
	if guarded && uint64(d+80) >= m.MaxMem || !guarded && uint64(d+80)|(m.MemSize.Load()-uint64(d+80+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+80))) = b
	f = l1 + 4
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+4)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int32)(unsafe.Add(a, uint64(f)))
	*(*int32)(unsafe.Add(a, uint64(f))) = o & -17
	g = *(*int64)(unsafe.Add(a, uint64(i)))
	if guarded && uint64(g+104) >= m.MaxMem || !guarded && uint64(g+104)|(m.MemSize.Load()-uint64(g+104+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+104))) = l0
	j = 0
	goto c
}
func Fn5562(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	var I uint32
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, J, e, w, K, x, L, t, y, z, k, u int32
	var f, A, N, g, h, B, l, O, c, P, Q, R, i, v, n, o int64
	var j, C, D, E, d, S, F, G, H, p, q, r int64
	s = 0
	if guarded && uint64(l0+24) >= m.MaxMem || !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(b, uint64(l0+24)))
	if f == 0 {
		goto g
	}
	if guarded && uint64(l3) >= m.MaxMem || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int64)(unsafe.Add(b, uint64(l3)))
	if !guarded && m.MemSize.Load() < uint64(_consts[216]) {
		panic(oob{})
	}
	N = *(*int64)(unsafe.Add(b, _consts[217]))
	m.StepsLeft = a - 1
	g = Fn3508(m, N, 3264, 4096)
	b = m.M
	a = m.StepsLeft
	if g == 0 {
		goto h
	}
	h = f + 116
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+4)) >= 1<<48 {
		panic(oob{})
	}
	J = *(*int32)(unsafe.Add(b, uint64(h)))
	e = J
i:
	I++
	if I&16383 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto j
	}
	w = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint64(h))), base.Ui32(e), base.Ui32(e+1)))
	if w != e {
		e = w
		goto i
	}
	B = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[218]) {
		panic(oob{})
	}
	K = *(*int32)(unsafe.Add(b, _consts[219]))
	switch K - 1 {
	case 0:
		goto k
	case 1:
		k = s
		goto a
	default:
	}
l:
	k = 8
a:
	if l2 == 0 {
		p = B
		q = A
		goto b
	}
	v = l1
	n = l2
	o = B
	j = A
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = 4096
	if uint64(C) <= uint64(n) {
		goto n
	}
	D = n
o:
	m.StepsLeft = a - 1
	u = Fn3231(m, f, j, g, base.I32_wrap_i64(D), k)
	b = m.M
	a = m.StepsLeft
	if u != 0 {
		goto p
	}
	if o == 0 {
		goto q
	}
	E = o
r:
	p = E
	q = j
b:
	*(*int64)(unsafe.Add(b, uint64(l3))) = q
	m.StepsLeft = a - 1
	Fn380(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn3483(m, g)
	b = m.M
	a = m.StepsLeft
	r = p
c:
	m.StepsLeft = a
	return r
g:
	r = 0
	goto c
h:
	r = -12
	goto c
j:
	m.StepsLeft = a - 1
	Fn3483(m, g)
	b = m.M
	a = m.StepsLeft
	r = 0
	goto c
k:
	x = 0
	if !guarded && uint64(l0+32)|(m.MemSize.Load()-uint64(l0+32+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(b, uint64(l0+32)))
	if guarded && uint64(l-72) >= m.MaxMem || !guarded && uint64(l-72)|(m.MemSize.Load()-uint64(l-72+8)) >= 1<<48 {
		panic(oob{})
	}
	O = *(*int64)(unsafe.Add(b, uint64(l-72)))
	m.StepsLeft = a - 1
	c = Fn853(m, O)
	b = m.M
	a = m.StepsLeft
	if c == 0 {
		k = s
		goto a
	}
	if guarded && uint64(c+48) >= m.MaxMem || !guarded && uint64(c+48)|(m.MemSize.Load()-uint64(c+48+4)) >= 1<<48 {
		panic(oob{})
	}
	L = *(*int32)(unsafe.Add(b, uint64(c+48)))
	if L == 0 {
		t = x
		goto d
	}
	if !guarded && uint64(c+976)|(m.MemSize.Load()-uint64(c+976+8)) >= 1<<48 {
		panic(oob{})
	}
	P = *(*int64)(unsafe.Add(b, uint64(c+976)))
	if P != f {
		t = x
		goto d
	}
	Q = m.G1
	if !guarded && uint64(c+1120)|(m.MemSize.Load()-uint64(c+1120+8)) >= 1<<48 {
		panic(oob{})
	}
	R = *(*int64)(unsafe.Add(b, uint64(c+1120)))
	t = base.B2i32(Q == R)
d:
	i = c + 40
	y = 1
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+4)) >= 1<<48 {
		panic(oob{})
	}
	z = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint64(i))), base.Ui32(y)))
	if z != y {
		goto s
	}
	m.StepsLeft = a - 1
	Fn1759(m, c+2184, 666)
	b = m.M
	a = m.StepsLeft
e:
	if t == 0 {
		k = s
		goto a
	}
	goto l
s:
	if 0 < z {
		goto e
	}
	m.StepsLeft = a - 1
	Fn8760(m, i, 3)
	b = m.M
	a = m.StepsLeft
	goto e
t:
	p = F
	q = G
	goto b
n:
	D = C
	goto o
u:
	F = d + o
	G = d + j
	H = n - d
	if H != 0 {
		v = d + v
		n = H
		o = F
		j = G
		goto m
	}
	goto t
f:
	p = -14
	q = j
	goto b
p:
	d = base.I64_extend_i32_s(u)
	if 4097 <= uint32(u) {
		goto v
	}
	m.StepsLeft = a - 1
	S = Fn8767(m, v, g, d)
	b = m.M
	a = m.StepsLeft
	if S == 0 {
		goto u
	}
	goto f
q:
	E = -5
	goto r
v:
	m.StepsLeft = a - 1
	Fn2780(m, 4096, d)
	b = m.M
	a = m.StepsLeft
	goto f
}
func Fn5564(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	var I uint32
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, J, d, w, K, x, L, t, y, z, j, A int32
	var e, B, N, f, g, C, k, O, c, P, Q, R, h, u, l, n int64
	var i, D, v, S, o, E, F, G, H, p, q, r int64
	s = 1
	if guarded && uint64(l0+24) >= m.MaxMem || !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(b, uint64(l0+24)))
	if e == 0 {
		goto f
	}
	if guarded && uint64(l3) >= m.MaxMem || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	B = *(*int64)(unsafe.Add(b, uint64(l3)))
	if !guarded && m.MemSize.Load() < uint64(_consts[216]) {
		panic(oob{})
	}
	N = *(*int64)(unsafe.Add(b, _consts[217]))
	m.StepsLeft = a - 1
	f = Fn3508(m, N, 3264, 4096)
	b = m.M
	a = m.StepsLeft
	if f == 0 {
		goto g
	}
	g = e + 116
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+4)) >= 1<<48 {
		panic(oob{})
	}
	J = *(*int32)(unsafe.Add(b, uint64(g)))
	d = J
h:
	I++
	if I&16383 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto i
	}
	w = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint64(g))), base.Ui32(d), base.Ui32(d+1)))
	if w != d {
		d = w
		goto h
	}
	C = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[218]) {
		panic(oob{})
	}
	K = *(*int32)(unsafe.Add(b, _consts[219]))
	switch K - 1 {
	case 0:
		goto j
	case 1:
		j = s
		goto a
	default:
	}
k:
	j = 9
a:
	if l2 == 0 {
		p = C
		q = B
		goto b
	}
	u = l1
	l = l2
	n = C
	i = B
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = 4096
	if uint64(D) <= uint64(l) {
		goto m
	}
	v = l
n:
	m.StepsLeft = a - 1
	S = Fn8766(m, f, u, v)
	b = m.M
	a = m.StepsLeft
	if S != 0 {
		goto o
	}
	m.StepsLeft = a - 1
	A = Fn3231(m, e, i, f, base.I32_wrap_i64(v), j)
	b = m.M
	a = m.StepsLeft
	if A == 0 {
		goto p
	}
	o = base.I64_extend_i32_s(A)
	F = o + n
	G = o + i
	H = l - o
	if H != 0 {
		u = o + u
		l = H
		n = F
		i = G
		goto l
	}
	p = F
	q = G
b:
	*(*int64)(unsafe.Add(b, uint64(l3))) = q
	m.StepsLeft = a - 1
	Fn380(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn3483(m, f)
	b = m.M
	a = m.StepsLeft
	r = p
c:
	m.StepsLeft = a
	return r
f:
	r = 0
	goto c
g:
	r = -12
	goto c
i:
	m.StepsLeft = a - 1
	Fn3483(m, f)
	b = m.M
	a = m.StepsLeft
	r = 0
	goto c
j:
	x = 0
	if !guarded && uint64(l0+32)|(m.MemSize.Load()-uint64(l0+32+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(b, uint64(l0+32)))
	if guarded && uint64(k-72) >= m.MaxMem || !guarded && uint64(k-72)|(m.MemSize.Load()-uint64(k-72+8)) >= 1<<48 {
		panic(oob{})
	}
	O = *(*int64)(unsafe.Add(b, uint64(k-72)))
	m.StepsLeft = a - 1
	c = Fn853(m, O)
	b = m.M
	a = m.StepsLeft
	if c == 0 {
		j = s
		goto a
	}
	if guarded && uint64(c+48) >= m.MaxMem || !guarded && uint64(c+48)|(m.MemSize.Load()-uint64(c+48+4)) >= 1<<48 {
		panic(oob{})
	}
	L = *(*int32)(unsafe.Add(b, uint64(c+48)))
	if L == 0 {
		t = x
		goto d
	}
	if !guarded && uint64(c+976)|(m.MemSize.Load()-uint64(c+976+8)) >= 1<<48 {
		panic(oob{})
	}
	P = *(*int64)(unsafe.Add(b, uint64(c+976)))
	if P != e {
		t = x
		goto d
	}
	Q = m.G1
	if !guarded && uint64(c+1120)|(m.MemSize.Load()-uint64(c+1120+8)) >= 1<<48 {
		panic(oob{})
	}
	R = *(*int64)(unsafe.Add(b, uint64(c+1120)))
	t = base.B2i32(Q == R)
d:
	h = c + 40
	y = 1
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+4)) >= 1<<48 {
		panic(oob{})
	}
	z = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint64(h))), base.Ui32(y)))
	if z != y {
		goto q
	}
	m.StepsLeft = a - 1
	Fn1759(m, c+2184, 666)
	b = m.M
	a = m.StepsLeft
e:
	if t == 0 {
		j = s
		goto a
	}
	goto k
q:
	if 0 < z {
		goto e
	}
	m.StepsLeft = a - 1
	Fn8760(m, h, 3)
	b = m.M
	a = m.StepsLeft
	goto e
m:
	v = D
	goto n
o:
	p = -14
	q = i
	goto b
p:
	if n == 0 {
		goto r
	}
	E = n
s:
	p = E
	q = i
	goto b
r:
	E = -5
	goto s
}
func Fn5566(m *base.Module, l0 int64, l1 int64, l2 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, e, i, c, r, s, t, d, j, k, u, v, l, g, f, h int64
	var n, w, x, y, z, o, p int32
	if guarded && uint64(l0-72) >= m.MaxMem || !guarded && uint64(l0-72)|(m.MemSize.Load()-uint64(l0-72+8)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(b, uint64(l0-72)))
	m.StepsLeft = a - 1
	e = Fn853(m, q)
	b = m.M
	a = m.StepsLeft
	if e == 0 {
		goto d
	}
	i = -2
	if guarded {
		if uint64(_consts[220]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(l1)+36 >= m.MaxMem {
			panic(oob{})
		}
	}
	c = 320960
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !guarded && uint64(c+8)|(m.MemSize.Load()-uint64(c+8+4)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int32)(unsafe.Add(b, uint64(c+8)))
	if !guarded && uint64(l1+36)|(m.MemSize.Load()-uint64(l1+36+4)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int32)(unsafe.Add(b, uint64(l1+36)))
	if n != w {
		goto a
	}
	if !guarded && uint64(l1+40)|(m.MemSize.Load()-uint64(l1+40+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(b, uint64(l1+40)))
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(b, uint64(c)))
	m.StepsLeft = a - 1
	x = Fn16406(m, r, s, base.I64_extend_i32_u(n))
	b = m.M
	a = m.StepsLeft
	if x != 0 {
		goto a
	}
	if !guarded && uint64(l1+104)|(m.MemSize.Load()-uint64(l1+104+8)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(b, uint64(l1+104)))
	if !guarded && uint64(c+12)|(m.MemSize.Load()-uint64(c+12+2)) >= 1<<48 {
		panic(oob{})
	}
	y = int32(*(*uint16)(unsafe.Add(b, uint64(c+12))))
	m.StepsLeft = a - 1
	d = Fn5528(m, t, e, y)
	b = m.M
	a = m.StepsLeft
	if d == 0 {
		g = i
		goto b
	}
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+2)) >= 1<<48 {
		panic(oob{})
	}
	z = int32(*(*uint16)(unsafe.Add(b, uint64(d))))
	if z&61440 == 16384 {
		goto f
	}
g:
	if !guarded && uint64(c+16)|(m.MemSize.Load()-uint64(c+16+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(b, uint64(c+16)))
	if j != 0 {
		goto h
	}
i:
	if !guarded && uint64(c+24)|(m.MemSize.Load()-uint64(c+24+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(b, uint64(c+24)))
	if k != 0 {
		goto j
	}
k:
	if !guarded && uint64(c+32)|(m.MemSize.Load()-uint64(c+32+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(b, uint64(c+32)))
	if guarded && uint64(d-56) >= m.MaxMem || !guarded && uint64(d-56)|(m.MemSize.Load()-uint64(d-56+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(d-56))) = u
	m.StepsLeft = a - 1
	Fn5530(m, e, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	v = Fn4375(m, d, l1, 315008)
	b = m.M
	a = m.StepsLeft
	g = v
b:
	f = e + 40
	o = 1
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+4)) >= 1<<48 {
		panic(oob{})
	}
	p = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint64(f))), base.Ui32(o)))
	if p != o {
		goto l
	}
	m.StepsLeft = a - 1
	Fn1759(m, e+2184, 666)
	b = m.M
	a = m.StepsLeft
m:
	h = g
c:
	m.StepsLeft = a
	return h
d:
	h = -2
	goto c
n:
	g = i
	goto b
a:
	l = c + 40
	if uint64(l) < 321200 {
		c = l
		goto e
	}
	goto n
f:
	m.StepsLeft = a - 1
	Fn4402(m, d, 2)
	b = m.M
	a = m.StepsLeft
	goto g
h:
	if !guarded && uint64(d+32)|(m.MemSize.Load()-uint64(d+32+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(d+32))) = j
	goto i
j:
	if !guarded && uint64(d+328)|(m.MemSize.Load()-uint64(d+328+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(d+328))) = k
	goto k
l:
	if 0 < p {
		goto m
	}
	m.StepsLeft = a - 1
	Fn8760(m, f, 3)
	b = m.M
	a = m.StepsLeft
	h = g
	goto c
}
func Fn5570(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn5536(m, l0, l1, 320960, 6)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5576(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, v, p, l, q, r, s, e, t, u, f, n int32
	var w, d, j, c, x, g, h, k, y, i int64
	_ = v
	o = -22
	if guarded && uint64(l0-72) >= m.MaxMem || !guarded && uint64(l0-72)|(m.MemSize.Load()-uint64(l0-72+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(b, uint64(l0-72)))
	m.StepsLeft = a - 1
	d = Fn853(m, w)
	b = m.M
	a = m.StepsLeft
	if d == 0 {
		f = o
		goto a
	}
	if guarded && uint64(d+1504) >= m.MaxMem || !guarded && uint64(d+1504)|(m.MemSize.Load()-uint64(d+1504+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(b, uint64(d+1504)))
	if guarded && uint64(j+144) >= m.MaxMem || !guarded && uint64(j+144)|(m.MemSize.Load()-uint64(j+144+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(j+144)))
	v = base.B2i32(c == 0)
	if c == 0 {
		goto b
	}
	if guarded && uint64(c+352) >= m.MaxMem || !guarded && uint64(c+352)|(m.MemSize.Load()-uint64(c+352+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(b, uint64(c+352)))
	if uint64(x) < 9 {
		goto b
	}
	p = 1
	g = c + 256
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+4)) >= 1<<48 {
		panic(oob{})
	}
	l = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(b, uint64(g))), base.Ui32(p)))
	if l == 0 {
		goto e
	}
	if 0 <= l+1|l {
		goto b
	}
	q = p
f:
	m.StepsLeft = a - 1
	Fn8760(m, g, q)
	b = m.M
	a = m.StepsLeft
b:
	h = d + 40
	r = 1
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+4)) >= 1<<48 {
		panic(oob{})
	}
	s = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint64(h))), base.Ui32(r)))
	if s != r {
		goto g
	}
	m.StepsLeft = a - 1
	Fn1759(m, d+2184, 666)
	b = m.M
	a = m.StepsLeft
c:
	if c == 0 {
		f = o
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn4620(m, l1, 206760)
	b = m.M
	a = m.StepsLeft
	if e == 0 {
		goto h
	}
	if guarded && uint64(c+352) >= m.MaxMem || !guarded && uint64(c+352)|(m.MemSize.Load()-uint64(c+352+8)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(b, uint64(c+352)))
	if uint64(y) < 9 {
		f = e
		goto a
	}
	i = c + 256
	t = 1
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+4)) >= 1<<48 {
		panic(oob{})
	}
	u = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint64(i))), base.Ui32(t)))
	if u != t {
		goto i
	}
	m.StepsLeft = a - 1
	Fn2552(m, c)
	b = m.M
	a = m.StepsLeft
	f = e
a:
	n = f
d:
	m.StepsLeft = a
	return n
e:
	q = 2
	goto f
g:
	if 0 < s {
		goto c
	}
	m.StepsLeft = a - 1
	Fn8760(m, h, 3)
	b = m.M
	a = m.StepsLeft
	goto c
h:
	if guarded && uint64(l1+24) >= m.MaxMem || !guarded && uint64(l1+24)|(m.MemSize.Load()-uint64(l1+24+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(b, uint64(l1+24)))
	if guarded && uint64(k+104) >= m.MaxMem || !guarded && uint64(k+104)|(m.MemSize.Load()-uint64(k+104+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(k+104))) = c
	n = 0
	goto d
i:
	if 0 < u {
		f = e
		goto a
	}
	m.StepsLeft = a - 1
	Fn8760(m, i, 3)
	b = m.M
	a = m.StepsLeft
	n = e
	goto d
}
func Fn5579(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, v, p, l, q, r, s, e, t, u, f, n int32
	var w, d, j, c, x, g, h, k, y, i int64
	_ = v
	o = -22
	if guarded && uint64(l0-72) >= m.MaxMem || !guarded && uint64(l0-72)|(m.MemSize.Load()-uint64(l0-72+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(b, uint64(l0-72)))
	m.StepsLeft = a - 1
	d = Fn853(m, w)
	b = m.M
	a = m.StepsLeft
	if d == 0 {
		f = o
		goto a
	}
	if guarded && uint64(d+1504) >= m.MaxMem || !guarded && uint64(d+1504)|(m.MemSize.Load()-uint64(d+1504+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(b, uint64(d+1504)))
	if guarded && uint64(j+144) >= m.MaxMem || !guarded && uint64(j+144)|(m.MemSize.Load()-uint64(j+144+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(j+144)))
	v = base.B2i32(c == 0)
	if c == 0 {
		goto b
	}
	if guarded && uint64(c+352) >= m.MaxMem || !guarded && uint64(c+352)|(m.MemSize.Load()-uint64(c+352+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(b, uint64(c+352)))
	if uint64(x) < 9 {
		goto b
	}
	p = 1
	g = c + 256
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+4)) >= 1<<48 {
		panic(oob{})
	}
	l = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(b, uint64(g))), base.Ui32(p)))
	if l == 0 {
		goto e
	}
	if 0 <= l+1|l {
		goto b
	}
	q = p
f:
	m.StepsLeft = a - 1
	Fn8760(m, g, q)
	b = m.M
	a = m.StepsLeft
b:
	h = d + 40
	r = 1
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+4)) >= 1<<48 {
		panic(oob{})
	}
	s = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint64(h))), base.Ui32(r)))
	if s != r {
		goto g
	}
	m.StepsLeft = a - 1
	Fn1759(m, d+2184, 666)
	b = m.M
	a = m.StepsLeft
c:
	if c == 0 {
		f = o
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn4620(m, l1, 206792)
	b = m.M
	a = m.StepsLeft
	if e == 0 {
		goto h
	}
	if guarded && uint64(c+352) >= m.MaxMem || !guarded && uint64(c+352)|(m.MemSize.Load()-uint64(c+352+8)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(b, uint64(c+352)))
	if uint64(y) < 9 {
		f = e
		goto a
	}
	i = c + 256
	t = 1
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+4)) >= 1<<48 {
		panic(oob{})
	}
	u = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint64(i))), base.Ui32(t)))
	if u != t {
		goto i
	}
	m.StepsLeft = a - 1
	Fn2552(m, c)
	b = m.M
	a = m.StepsLeft
	f = e
a:
	n = f
d:
	m.StepsLeft = a
	return n
e:
	q = 2
	goto f
g:
	if 0 < s {
		goto c
	}
	m.StepsLeft = a - 1
	Fn8760(m, h, 3)
	b = m.M
	a = m.StepsLeft
	goto c
h:
	if guarded && uint64(l1+24) >= m.MaxMem || !guarded && uint64(l1+24)|(m.MemSize.Load()-uint64(l1+24+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(b, uint64(l1+24)))
	if guarded && uint64(k+104) >= m.MaxMem || !guarded && uint64(k+104)|(m.MemSize.Load()-uint64(k+104+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(k+104))) = c
	n = 0
	goto d
i:
	if 0 < u {
		f = e
		goto a
	}
	m.StepsLeft = a - 1
	Fn8760(m, i, 3)
	b = m.M
	a = m.StepsLeft
	n = e
	goto d
}
func Fn5580(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, v, p, l, q, r, s, e, t, u, f, n int32
	var w, d, j, c, x, g, h, k, y, i int64
	_ = v
	o = -22
	if guarded && uint64(l0-72) >= m.MaxMem || !guarded && uint64(l0-72)|(m.MemSize.Load()-uint64(l0-72+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(b, uint64(l0-72)))
	m.StepsLeft = a - 1
	d = Fn853(m, w)
	b = m.M
	a = m.StepsLeft
	if d == 0 {
		f = o
		goto a
	}
	if guarded && uint64(d+1504) >= m.MaxMem || !guarded && uint64(d+1504)|(m.MemSize.Load()-uint64(d+1504+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(b, uint64(d+1504)))
	if guarded && uint64(j+144) >= m.MaxMem || !guarded && uint64(j+144)|(m.MemSize.Load()-uint64(j+144+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(j+144)))
	v = base.B2i32(c == 0)
	if c == 0 {
		goto b
	}
	if guarded && uint64(c+352) >= m.MaxMem || !guarded && uint64(c+352)|(m.MemSize.Load()-uint64(c+352+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(b, uint64(c+352)))
	if uint64(x) < 9 {
		goto b
	}
	p = 1
	g = c + 256
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+4)) >= 1<<48 {
		panic(oob{})
	}
	l = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(b, uint64(g))), base.Ui32(p)))
	if l == 0 {
		goto e
	}
	if 0 <= l+1|l {
		goto b
	}
	q = p
f:
	m.StepsLeft = a - 1
	Fn8760(m, g, q)
	b = m.M
	a = m.StepsLeft
b:
	h = d + 40
	r = 1
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+4)) >= 1<<48 {
		panic(oob{})
	}
	s = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint64(h))), base.Ui32(r)))
	if s != r {
		goto g
	}
	m.StepsLeft = a - 1
	Fn1759(m, d+2184, 666)
	b = m.M
	a = m.StepsLeft
c:
	if c == 0 {
		f = o
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn4620(m, l1, 206824)
	b = m.M
	a = m.StepsLeft
	if e == 0 {
		goto h
	}
	if guarded && uint64(c+352) >= m.MaxMem || !guarded && uint64(c+352)|(m.MemSize.Load()-uint64(c+352+8)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(b, uint64(c+352)))
	if uint64(y) < 9 {
		f = e
		goto a
	}
	i = c + 256
	t = 1
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+4)) >= 1<<48 {
		panic(oob{})
	}
	u = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint64(i))), base.Ui32(t)))
	if u != t {
		goto i
	}
	m.StepsLeft = a - 1
	Fn2552(m, c)
	b = m.M
	a = m.StepsLeft
	f = e
a:
	n = f
d:
	m.StepsLeft = a
	return n
e:
	q = 2
	goto f
g:
	if 0 < s {
		goto c
	}
	m.StepsLeft = a - 1
	Fn8760(m, h, 3)
	b = m.M
	a = m.StepsLeft
	goto c
h:
	if guarded && uint64(l1+24) >= m.MaxMem || !guarded && uint64(l1+24)|(m.MemSize.Load()-uint64(l1+24+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(b, uint64(l1+24)))
	if guarded && uint64(k+104) >= m.MaxMem || !guarded && uint64(k+104)|(m.MemSize.Load()-uint64(k+104+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(k+104))) = c
	n = 0
	goto d
i:
	if 0 < u {
		f = e
		goto a
	}
	m.StepsLeft = a - 1
	Fn8760(m, i, 3)
	b = m.M
	a = m.StepsLeft
	n = e
	goto d
}
func Fn5587(m *base.Module, l0 int64, l1 int64, l2 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, e, i, c, r, s, t, d, j, k, u, v, l, g, f, h int64
	var n, w, x, y, z, o, p int32
	if guarded && uint64(l0-72) >= m.MaxMem || !guarded && uint64(l0-72)|(m.MemSize.Load()-uint64(l0-72+8)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(b, uint64(l0-72)))
	m.StepsLeft = a - 1
	e = Fn853(m, q)
	b = m.M
	a = m.StepsLeft
	if e == 0 {
		goto d
	}
	i = -2
	if guarded {
		if uint64(_consts[221]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(l1)+36 >= m.MaxMem {
			panic(oob{})
		}
	}
	c = 316688
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !guarded && uint64(c+8)|(m.MemSize.Load()-uint64(c+8+4)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int32)(unsafe.Add(b, uint64(c+8)))
	if !guarded && uint64(l1+36)|(m.MemSize.Load()-uint64(l1+36+4)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int32)(unsafe.Add(b, uint64(l1+36)))
	if n != w {
		goto a
	}
	if !guarded && uint64(l1+40)|(m.MemSize.Load()-uint64(l1+40+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(b, uint64(l1+40)))
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(b, uint64(c)))
	m.StepsLeft = a - 1
	x = Fn16406(m, r, s, base.I64_extend_i32_u(n))
	b = m.M
	a = m.StepsLeft
	if x != 0 {
		goto a
	}
	if !guarded && uint64(l1+104)|(m.MemSize.Load()-uint64(l1+104+8)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(b, uint64(l1+104)))
	if !guarded && uint64(c+12)|(m.MemSize.Load()-uint64(c+12+2)) >= 1<<48 {
		panic(oob{})
	}
	y = int32(*(*uint16)(unsafe.Add(b, uint64(c+12))))
	m.StepsLeft = a - 1
	d = Fn5528(m, t, e, y)
	b = m.M
	a = m.StepsLeft
	if d == 0 {
		g = i
		goto b
	}
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+2)) >= 1<<48 {
		panic(oob{})
	}
	z = int32(*(*uint16)(unsafe.Add(b, uint64(d))))
	if z&61440 == 16384 {
		goto f
	}
g:
	if !guarded && uint64(c+16)|(m.MemSize.Load()-uint64(c+16+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(b, uint64(c+16)))
	if j != 0 {
		goto h
	}
i:
	if !guarded && uint64(c+24)|(m.MemSize.Load()-uint64(c+24+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(b, uint64(c+24)))
	if k != 0 {
		goto j
	}
k:
	if !guarded && uint64(c+32)|(m.MemSize.Load()-uint64(c+32+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(b, uint64(c+32)))
	if guarded && uint64(d-56) >= m.MaxMem || !guarded && uint64(d-56)|(m.MemSize.Load()-uint64(d-56+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(d-56))) = u
	m.StepsLeft = a - 1
	Fn5530(m, e, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	v = Fn4375(m, d, l1, 315008)
	b = m.M
	a = m.StepsLeft
	g = v
b:
	f = e + 40
	o = 1
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+4)) >= 1<<48 {
		panic(oob{})
	}
	p = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint64(f))), base.Ui32(o)))
	if p != o {
		goto l
	}
	m.StepsLeft = a - 1
	Fn1759(m, e+2184, 666)
	b = m.M
	a = m.StepsLeft
m:
	h = g
c:
	m.StepsLeft = a
	return h
d:
	h = -2
	goto c
n:
	g = i
	goto b
a:
	l = c + 40
	if uint64(l) < 318168 {
		c = l
		goto e
	}
	goto n
f:
	m.StepsLeft = a - 1
	Fn4402(m, d, 2)
	b = m.M
	a = m.StepsLeft
	goto g
h:
	if !guarded && uint64(d+32)|(m.MemSize.Load()-uint64(d+32+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(d+32))) = j
	goto i
j:
	if !guarded && uint64(d+328)|(m.MemSize.Load()-uint64(d+328+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(d+328))) = k
	goto k
l:
	if 0 < p {
		goto m
	}
	m.StepsLeft = a - 1
	Fn8760(m, f, 3)
	b = m.M
	a = m.StepsLeft
	h = g
	goto c
}
func Fn5588(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn5536(m, l0, l1, 316688, 37)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5599(m *base.Module, l0 int64, l1 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, e, l, h, n, d, i, f, g int64
	var o, j int32
	if !guarded && m.MemSize.Load() < uint64(_consts[18]) {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = c - 1
	b = Fn3508(m, k, 4197568, 32)
	a = m.M
	c = m.StepsLeft
	if b != 0 {
		goto a
	}
b:
	j = -12
c:
	m.StepsLeft = c
	return j
a:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b))) = 2126
	if !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+16))) = 2127
	e = 24
	if !guarded && uint64(b+e)|(m.MemSize.Load()-uint64(b+e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+e))) = 2476
	*(*int64)(unsafe.Add(a, uint64(b+8))) = 2128
	if guarded && uint64(l1+e) >= m.MaxMem || !guarded && uint64(l1+e)|(m.MemSize.Load()-uint64(l1+e+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, uint64(l1+e)))
	if l != 0 {
		goto d
	}
e:
	if !guarded && m.MemSize.Load() < uint64(_consts[20]) {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = c - 1
	d = Fn3490(m, n, 3520)
	a = m.M
	c = m.StepsLeft
	if d != 0 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn3483(m, b)
	a = m.M
	c = m.StepsLeft
	goto b
d:
	h = 0
	m.StepsLeft = c - 1
	Fn427(m, 281288, 62, h, h)
	a = m.M
	c = m.StepsLeft
	goto e
f:
	i = l1 + 24
	*(*int64)(unsafe.Add(a, uint64(i))) = d
	m.StepsLeft = c - 1
	Fn1487(m, d+56)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(d+96) >= m.MaxMem || !guarded && uint64(d+96)|(m.MemSize.Load()-uint64(d+96+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+96))) = l1
	if guarded && uint64(d+80) >= m.MaxMem || !guarded && uint64(d+80)|(m.MemSize.Load()-uint64(d+80+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+80))) = b
	f = l1 + 4
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+4)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int32)(unsafe.Add(a, uint64(f)))
	*(*int32)(unsafe.Add(a, uint64(f))) = o & -17
	g = *(*int64)(unsafe.Add(a, uint64(i)))
	if guarded && uint64(g+104) >= m.MaxMem || !guarded && uint64(g+104)|(m.MemSize.Load()-uint64(g+104+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+104))) = l0
	j = 0
	goto c
}
func Fn5609(m *base.Module, l0 int64, l1 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, e, l, h, n, d, i, f, g int64
	var o, j int32
	if !guarded && m.MemSize.Load() < uint64(_consts[18]) {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = c - 1
	b = Fn3508(m, k, 4197568, 32)
	a = m.M
	c = m.StepsLeft
	if b != 0 {
		goto a
	}
b:
	j = -12
c:
	m.StepsLeft = c
	return j
a:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b))) = 2126
	if !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+16))) = 2127
	e = 24
	if !guarded && uint64(b+e)|(m.MemSize.Load()-uint64(b+e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+e))) = 2477
	*(*int64)(unsafe.Add(a, uint64(b+8))) = 2128
	if guarded && uint64(l1+e) >= m.MaxMem || !guarded && uint64(l1+e)|(m.MemSize.Load()-uint64(l1+e+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, uint64(l1+e)))
	if l != 0 {
		goto d
	}
e:
	if !guarded && m.MemSize.Load() < uint64(_consts[20]) {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = c - 1
	d = Fn3490(m, n, 3520)
	a = m.M
	c = m.StepsLeft
	if d != 0 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn3483(m, b)
	a = m.M
	c = m.StepsLeft
	goto b
d:
	h = 0
	m.StepsLeft = c - 1
	Fn427(m, 281288, 62, h, h)
	a = m.M
	c = m.StepsLeft
	goto e
f:
	i = l1 + 24
	*(*int64)(unsafe.Add(a, uint64(i))) = d
	m.StepsLeft = c - 1
	Fn1487(m, d+56)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(d+96) >= m.MaxMem || !guarded && uint64(d+96)|(m.MemSize.Load()-uint64(d+96+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+96))) = l1
	if guarded && uint64(d+80) >= m.MaxMem || !guarded && uint64(d+80)|(m.MemSize.Load()-uint64(d+80+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+80))) = b
	f = l1 + 4
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+4)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int32)(unsafe.Add(a, uint64(f)))
	*(*int32)(unsafe.Add(a, uint64(f))) = o & -17
	g = *(*int64)(unsafe.Add(a, uint64(i)))
	if guarded && uint64(g+104) >= m.MaxMem || !guarded && uint64(g+104)|(m.MemSize.Load()-uint64(g+104+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+104))) = l0
	j = 0
	goto c
}
func Fn5643(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn5644(m, l0, l1, l2, l3, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5645(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn5644(m, l0, l1, l2, l3, 1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5647(m *base.Module, l0 int64, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var g, e, h, a, d int64
	var i, f int32
	if guarded && uint64(l1+24) >= m.MaxMem || !guarded && uint64(l1+24)|(m.MemSize.Load()-uint64(l1+24+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(c, uint64(l1+24)))
	if g != 0 {
		e = 0
		m.StepsLeft = b - 1
		Fn427(m, 281288, 62, e, e)
		c = m.M
		b = m.StepsLeft
	} else {
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[20]) {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(c, _consts[21]))
	m.StepsLeft = b - 1
	a = Fn3490(m, h, 3520)
	c = m.M
	b = m.StepsLeft
	if a == 0 {
		f = -12
	} else {
		*(*int64)(unsafe.Add(c, uint64(l1+24))) = a
		m.StepsLeft = b - 1
		Fn1487(m, a+56)
		c = m.M
		b = m.StepsLeft
		if guarded && uint64(a+96) >= m.MaxMem || !guarded && uint64(a+96)|(m.MemSize.Load()-uint64(a+96+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(c, uint64(a+96))) = l1
		if guarded && uint64(a+80) >= m.MaxMem || !guarded && uint64(a+80)|(m.MemSize.Load()-uint64(a+80+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(c, uint64(a+80))) = 331704
		d = l1 + 4
		if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+4)) >= 1<<48 {
			panic(oob{})
		}
		i = *(*int32)(unsafe.Add(c, uint64(d)))
		*(*int32)(unsafe.Add(c, uint64(d))) = i & -17
		f = 0
	}
	m.StepsLeft = b
	return f
}
func Fn5649(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, e, d, h int64
	var f, g int32
	if l1 == 0 {
		goto a
	}
	b = 4
	if guarded && uint64(l1+b) >= m.MaxMem || !guarded && uint64(l1+b)|(m.MemSize.Load()-uint64(l1+b+4)) >= 1<<48 {
		panic(oob{})
	}
	e = int64(*(*uint32)(unsafe.Add(c, uint64(l1+b))))
	if guarded && uint64(l1+e<<(uint(b)%64)+136) >= m.MaxMem || !guarded && uint64(l1+e<<(uint(b)%64)+136)|(m.MemSize.Load()-uint64(l1+e<<(uint(b)%64)+136+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(l1+e<<(uint(b)%64)+136)))
	f = 1
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+4)) >= 1<<48 {
		panic(oob{})
	}
	g = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(c, uint64(l1))), base.Ui32(f)))
	if g != f {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4931(m, l1)
	c = m.M
	a = m.StepsLeft
	if guarded && uint64(d+168) >= m.MaxMem || !guarded && uint64(d+168)|(m.MemSize.Load()-uint64(d+168+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(c, uint64(d+168)))
	m.StepsLeft = a - 1
	Fn3513(m, h, l1)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn2584(m, d)
	c = m.M
	a = m.StepsLeft
a:
	m.StepsLeft = a
	return
b:
	if 0 < g {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8760(m, l1, 3)
	c = m.M
	a = m.StepsLeft
	goto a
}
func Fn5652(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn5654(m, l0, l1, 2575)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5656(m *base.Module, l0 int64, l1 int64, l2 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn5657(m, l0, l1, 2575)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5659(m *base.Module, l0 int64, l1 int64, l2 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn5657(m, l0, l1, 2577)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5662(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn5654(m, l0, l1, 2577)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5665(m *base.Module, l0 int64, l1 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, e, l, h, n, d, i, f, g int64
	var o, j int32
	if !guarded && m.MemSize.Load() < uint64(_consts[18]) {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = c - 1
	b = Fn3508(m, k, 4197568, 32)
	a = m.M
	c = m.StepsLeft
	if b != 0 {
		goto a
	}
b:
	j = -12
c:
	m.StepsLeft = c
	return j
a:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b))) = 2126
	if !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+16))) = 2127
	e = 24
	if !guarded && uint64(b+e)|(m.MemSize.Load()-uint64(b+e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+e))) = 2578
	*(*int64)(unsafe.Add(a, uint64(b+8))) = 2128
	if guarded && uint64(l1+e) >= m.MaxMem || !guarded && uint64(l1+e)|(m.MemSize.Load()-uint64(l1+e+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, uint64(l1+e)))
	if l != 0 {
		goto d
	}
e:
	if !guarded && m.MemSize.Load() < uint64(_consts[20]) {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = c - 1
	d = Fn3490(m, n, 3520)
	a = m.M
	c = m.StepsLeft
	if d != 0 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn3483(m, b)
	a = m.M
	c = m.StepsLeft
	goto b
d:
	h = 0
	m.StepsLeft = c - 1
	Fn427(m, 281288, 62, h, h)
	a = m.M
	c = m.StepsLeft
	goto e
f:
	i = l1 + 24
	*(*int64)(unsafe.Add(a, uint64(i))) = d
	m.StepsLeft = c - 1
	Fn1487(m, d+56)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(d+96) >= m.MaxMem || !guarded && uint64(d+96)|(m.MemSize.Load()-uint64(d+96+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+96))) = l1
	if guarded && uint64(d+80) >= m.MaxMem || !guarded && uint64(d+80)|(m.MemSize.Load()-uint64(d+80+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+80))) = b
	f = l1 + 4
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+4)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int32)(unsafe.Add(a, uint64(f)))
	*(*int32)(unsafe.Add(a, uint64(f))) = o & -17
	g = *(*int64)(unsafe.Add(a, uint64(i)))
	if guarded && uint64(g+104) >= m.MaxMem || !guarded && uint64(g+104)|(m.MemSize.Load()-uint64(g+104+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+104))) = l0
	j = 0
	goto c
}
func Fn5668(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, d, b, e int64
	c = 12069144
	d = 0
	b = m.G1
	if !guarded && m.MemSize.Load() < uint64(_consts[222]) {
		panic(oob{})
	}
	e = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(m.M, _consts[223])), base.Ui64(b), base.Ui64(d)))
	if e != b {
		m.StepsLeft = a - 1
		Fn1492(m, c)
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn5669(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	a := m.M
	var b, d, c int64
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(a, uint64(l2)))
	*(*int64)(unsafe.Add(a, uint64(l2))) = d + 1
	if b != 2253960 {
		c = b
	} else {
		c = 0
	}
	return c
}
func Fn5676(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, d, b, e int64
	c = 12009400
	d = 0
	b = m.G1
	if !guarded && m.MemSize.Load() < uint64(_consts[224]) {
		panic(oob{})
	}
	e = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(m.M, _consts[225])), base.Ui64(b), base.Ui64(d)))
	if e != b {
		m.StepsLeft = a - 1
		Fn1492(m, c)
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn5680(m *base.Module, l0 int64, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var g, e, h, a, d int64
	var i, f int32
	if guarded && uint64(l1+24) >= m.MaxMem || !guarded && uint64(l1+24)|(m.MemSize.Load()-uint64(l1+24+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(c, uint64(l1+24)))
	if g != 0 {
		e = 0
		m.StepsLeft = b - 1
		Fn427(m, 281288, 62, e, e)
		c = m.M
		b = m.StepsLeft
	} else {
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[20]) {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(c, _consts[21]))
	m.StepsLeft = b - 1
	a = Fn3490(m, h, 3520)
	c = m.M
	b = m.StepsLeft
	if a == 0 {
		f = -12
	} else {
		*(*int64)(unsafe.Add(c, uint64(l1+24))) = a
		m.StepsLeft = b - 1
		Fn1487(m, a+56)
		c = m.M
		b = m.StepsLeft
		if guarded && uint64(a+96) >= m.MaxMem || !guarded && uint64(a+96)|(m.MemSize.Load()-uint64(a+96+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(c, uint64(a+96))) = l1
		if guarded && uint64(a+80) >= m.MaxMem || !guarded && uint64(a+80)|(m.MemSize.Load()-uint64(a+80+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(c, uint64(a+80))) = 131768
		d = l1 + 4
		if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+4)) >= 1<<48 {
			panic(oob{})
		}
		i = *(*int32)(unsafe.Add(c, uint64(d)))
		*(*int32)(unsafe.Add(c, uint64(d))) = i & -17
		f = 0
	}
	m.StepsLeft = b
	return f
}
func Fn5682(m *base.Module, l0 int64, l1 int64) int64 {
	c := m.M
	var b, a int64
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(c, uint64(l1)))
	if b < 1024 {
		a = l1
	} else {
		a = 0
	}
	return a
}
func Fn5707(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn5706(m, 2236424, l0, l1, l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5727(m *base.Module, l0 int64, l1 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn5728(m, l0, l1, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5729(m *base.Module, l0 int64, l1 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn5728(m, l0, l1, 1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5750(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	b = 1
	m.StepsLeft = a - 1
	c = Fn1583(m, b, 0, 0, b)
	a = m.StepsLeft
	m.StepsLeft = a
	return c
}
func Fn5752(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	_ = c
	b = 0
	m.StepsLeft = a - 1
	c = Fn1583(m, b, 0, b, 1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5755(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn5756(m, l1, l2, l3, 1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5757(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn5756(m, l1, l2, l3, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5758(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn5756(m, l1, l2, l3, 2)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5769(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	var n uint32
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var i, o, j, d, p, g, q, b, r, f, h, s, t, k int64
	var u, v, e, l int32
	i = 0
	if l2 < 2 {
		h = i
		goto b
	}
	if guarded && uint64(l0+912) >= m.MaxMem || !guarded && uint64(l0+912)|(m.MemSize.Load()-uint64(l0+912+8)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(c, uint64(l0+912)))
	if base.B2i32(l3 != 254)&base.B2i32(2 <= uint32(l3-1)) != 0 {
		h = i
		goto b
	}
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(c, uint64(l1)))
	d = o + 8
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(c, uint64(d)))
	g = p + 104
	m.StepsLeft = a - 1
	Fn1508(m, g)
	c = m.M
	a = m.StepsLeft
	q = *(*int64)(unsafe.Add(c, uint64(d)))
	m.StepsLeft = a - 1
	b = Fn16263(m, q+16, j&4294967295)
	c = m.M
	a = m.StepsLeft
	if b == 0 {
		goto a
	}
	if guarded && uint64(b+96) >= m.MaxMem || !guarded && uint64(b+96)|(m.MemSize.Load()-uint64(b+96+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(c, uint64(b+96)))
	if r != j {
		goto a
	}
	if guarded && uint64(b+4) >= m.MaxMem || !guarded && uint64(b+4)|(m.MemSize.Load()-uint64(b+4+4)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int32)(unsafe.Add(c, uint64(b+4)))
	if u < 0 {
		goto a
	}
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+4)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int32)(unsafe.Add(c, uint64(b)))
	e = v
d:
	n++
	if n&16383 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto a
	}
	l = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(c, uint64(b))), base.Ui32(e), base.Ui32(e+1)))
	if e != l {
		e = l
		goto d
	}
	f = b
e:
	if f != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn1517(m, g)
	c = m.M
	a = m.StepsLeft
	h = -116
b:
	k = h
f:
	m.StepsLeft = a
	return k
c:
	m.StepsLeft = a - 1
	s = Fn5778(m, l0, f)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5791(m, f)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1517(m, g)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	t = Fn4373(m, s)
	c = m.M
	a = m.StepsLeft
	k = t
	goto f
a:
	f = 0
	goto e
	goto c
}
func Fn5771(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	var o uint32
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, p, k, d, q, g, r, c, s, f, h, i, t, u, l int64
	var v, w, e, n int32
	j = 0
	if l2 < 2 {
		i = j
		goto b
	}
	if guarded && uint64(l0+912) >= m.MaxMem || !guarded && uint64(l0+912)|(m.MemSize.Load()-uint64(l0+912+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(b, uint64(l0+912)))
	if base.B2i32(l3 != 254)&base.B2i32(2 <= uint32(l3-1)) != 0 {
		i = j
		goto b
	}
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(b, uint64(l1)))
	d = p + 8
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(b, uint64(d)))
	g = q + 104
	m.StepsLeft = a - 1
	Fn1508(m, g)
	b = m.M
	a = m.StepsLeft
	r = *(*int64)(unsafe.Add(b, uint64(d)))
	m.StepsLeft = a - 1
	c = Fn16263(m, r+16, k&4294967295)
	b = m.M
	a = m.StepsLeft
	if c == 0 {
		goto a
	}
	if guarded && uint64(c+96) >= m.MaxMem || !guarded && uint64(c+96)|(m.MemSize.Load()-uint64(c+96+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(b, uint64(c+96)))
	if s != k {
		goto a
	}
	if guarded && uint64(c+4) >= m.MaxMem || !guarded && uint64(c+4)|(m.MemSize.Load()-uint64(c+4+4)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int32)(unsafe.Add(b, uint64(c+4)))
	if v < 0 {
		goto a
	}
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+4)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int32)(unsafe.Add(b, uint64(c)))
	e = w
d:
	o++
	if o&16383 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto a
	}
	n = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint64(c))), base.Ui32(e), base.Ui32(e+1)))
	if e != n {
		e = n
		goto d
	}
	f = c
e:
	if f != 0 {
		goto f
	}
c:
	m.StepsLeft = a - 1
	Fn1517(m, g)
	b = m.M
	a = m.StepsLeft
	i = -116
b:
	l = i
g:
	m.StepsLeft = a
	return l
h:
	m.StepsLeft = a - 1
	t = Fn5778(m, l0, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5791(m, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1517(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	u = Fn4373(m, t)
	b = m.M
	a = m.StepsLeft
	l = u
	goto g
a:
	f = 0
	goto e
f:
	m.StepsLeft = a - 1
	h = Fn5787(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5791(m, f)
	b = m.M
	a = m.StepsLeft
	if h != 0 {
		goto h
	}
	goto c
	goto c
}
func Fn5813(m *base.Module, l0 int64) {
	var a int32
	_ = a
	if guarded && uint64(l0+4) >= m.MaxMem || !guarded && uint64(l0+4)|(m.MemSize.Load()-uint64(l0+4+4)) >= 1<<48 {
		panic(oob{})
	}
	a = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(m.M, uint64(l0+4))), base.Ui32(int32(1))))
	return
}
func Fn5818(m *base.Module, l0 int64, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, t, d, l, j, h, n, i, o, c, e, k, u, p, g, v int64
	var w, q, x, y, z int64
	var r, A, B, C, D, E, F, G, H, s, I int32
	_, _, _ = y, z, G
	if guarded && uint64(l1+24) >= m.MaxMem || !guarded && uint64(l1+24)|(m.MemSize.Load()-uint64(l1+24+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(a, uint64(l1+24)))
	t = m.G0
	d = t - 32
	m.G0 = d
	if f == 0 {
		goto a
	}
	r = 1
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+4)) >= 1<<48 {
		panic(oob{})
	}
	A = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(f))), base.Ui32(r)))
	if A != r {
		goto a
	}
	if !guarded && uint64(f+8)|(m.MemSize.Load()-uint64(f+8+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, uint64(f+8)))
	if l == 0 {
		goto b
	}
	j = l
c:
	if guarded && uint64(j+80) >= m.MaxMem || !guarded && uint64(j+80)|(m.MemSize.Load()-uint64(j+80+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(j+80)))
	n = h + 16
	i = h + 40
	o = h + 224
	c = f
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(c+8) >= m.MaxMem || !guarded && uint64(c+8)|(m.MemSize.Load()-uint64(c+8+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, uint64(c+8)))
	k = c + 4
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+4)) >= 1<<48 {
		panic(oob{})
	}
	B = *(*int32)(unsafe.Add(a, uint64(k)))
	if B != -2147483647 {
		goto e
	}
f:
	if !guarded && uint64(c+60)|(m.MemSize.Load()-uint64(c+60+2)) >= 1<<48 {
		panic(oob{})
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint64(c+60))))
	if F&15 == 4 {
		goto g
	}
h:
	if !guarded && uint64(c+112)|(m.MemSize.Load()-uint64(c+112+8)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(a, uint64(c+112)))
	if q != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	Fn1532(m, i)
	a = m.M
	b = m.StepsLeft
	x = int64(*(*uint32)(unsafe.Add(a, uint64(c+96))))
	m.StepsLeft = b - 1
	y = Fn16262(m, n, x)
	a = m.M
	b = m.StepsLeft
	z = 0
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+2)) >= 1<<48 {
		panic(oob{})
	}
	G = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(i)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[53]) {
		panic(oob{})
	}
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[54]))))
	if H != 0 {
		goto k
	}
l:
	m.StepsLeft = b - 1
	Fn1759(m, c+120, 2680)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn16367(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4692(m, o)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3108(m, h+208, h)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return 0
b:
	j = f
	goto c
e:
	if !guarded && m.MemSize.Load() < uint64(_consts[226]) {
		panic(oob{})
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[227])))
	if C == 0 {
		goto n
	}
o:
	goto f
n:
	D = 1
	*(*uint8)(unsafe.Add(a, _consts[227])) = uint8(D)
	if e == 0 {
		goto p
	}
	if guarded && uint64(e+16) >= m.MaxMem || !guarded && uint64(e+16)|(m.MemSize.Load()-uint64(e+16+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(a, uint64(e+16)))
	p = u
q:
	g = 16
	if !guarded && uint64(c+g)|(m.MemSize.Load()-uint64(c+g+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, uint64(c+g)))
	E = *(*int32)(unsafe.Add(a, uint64(k)))
	if guarded && uint64(d+g) >= m.MaxMem || !guarded && uint64(d+g)|(m.MemSize.Load()-uint64(d+g+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+g))) = E
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = v
	*(*int64)(unsafe.Add(a, uint64(d))) = p
	m.StepsLeft = b - 1
	Fn427(m, 342114, 605, 342130, d)
	a = m.M
	b = m.StepsLeft
	goto o
p:
	p = 342188
	goto q
g:
	if guarded && uint64(c - -64) >= m.MaxMem || !guarded && uint64(c - -64)|(m.MemSize.Load()-uint64(c - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, uint64(c - -64)))
	m.StepsLeft = b - 1
	Fn5791(m, w)
	a = m.M
	b = m.StepsLeft
	goto h
i:
	m.StepsLeft = b - 1
	Fn4691(m, o, q+56, 0)
	a = m.M
	b = m.StepsLeft
	goto j
k:
	m.StepsLeft = b - 1
	Fn227(m, i)
	a = m.M
	b = m.StepsLeft
	goto l
m:
	s = 1
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+4)) >= 1<<48 {
		panic(oob{})
	}
	I = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(e))), base.Ui32(s)))
	if I == s {
		c = e
		goto d
	}
	goto a
	goto a
}
func Fn5872(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn5873(m, l0, 0, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5879(m *base.Module, l0 int64) {
	var g uint32
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var e, b int64
	var h, c, f int32
	if guarded && uint64(l0+48) >= m.MaxMem || !guarded && uint64(l0+48)|(m.MemSize.Load()-uint64(l0+48+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(d, uint64(l0+48)))
	b = e + 188
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+4)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int32)(unsafe.Add(d, uint64(b)))
	c = h
b:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != 1 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn1513(m, e+152)
	d = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn4008(m, e)
	d = m.M
	a = m.StepsLeft
a:
	m.StepsLeft = a
	return
c:
	f = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(d, uint64(b))), base.Ui32(c), base.Ui32(c-1)))
	if c != f {
		c = f
		goto b
	}
	goto a
	goto a
}
func Fn5884(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	if guarded && uint64(l0+120) >= m.MaxMem || !guarded && uint64(l0+120)|(m.MemSize.Load()-uint64(l0+120+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l0+120)))
	m.StepsLeft = a - 1
	Fn3483(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn5886(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn4036(m, l0, 2717)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5901(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int64
	b = l0 + 152
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	c = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(m.M, uint64(b))), base.Ui64(int64(-256))))
	if c&-253 == 258 {
		m.StepsLeft = a - 1
		Fn1518(m, b)
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn5906(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.StepsLeft
	e := m.M
	var c, f, g, h, a, i, j, k, d int64
	c = 2236824
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(e, uint64(l1)))
	if f != 0 {
		goto b
	}
	k = c
c:
	d = k
a:
	m.StepsLeft = b
	return d
b:
	if !guarded && m.MemSize.Load() < uint64(_consts[228]) {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(e, _consts[229]))
	if c == g {
		goto d
	}
	h = f
	a = g
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = h - 1
	if i == 0 {
		goto f
	}
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(e, uint64(a)))
	if j != c {
		h = i
		a = j
		goto e
	}
	d = 0
	goto a
d:
	d = 0
	goto a
f:
	k = a
	goto c
}
func Fn5907(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	a := m.M
	var b, d, c int64
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(a, uint64(l2)))
	*(*int64)(unsafe.Add(a, uint64(l2))) = d + 1
	if b != 2236824 {
		c = b
	} else {
		c = 0
	}
	return c
}
func Fn5910(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, d, i, e, f int64
	g = 0
	c = 16
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	h = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(b, uint64(l1))), base.Ui64(c)))
	d = h & c
	if d != g {
	} else {
		i = *(*int64)(unsafe.Add(b, uint64(l1)))
		e = 0
		m.StepsLeft = a - 1
		Fn2796(m, l1, l0, base.B2i32(i&16384 == e))
		b = m.M
		a = m.StepsLeft
		if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
			panic(oob{})
		}
		f = *(*int64)(unsafe.Add(b, uint64(l0)))
		if f == e {
		} else {
			m.StepsLeft = a - 1
			Fn4759(m, f, 64)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return base.B2i32(d == 0)
}
func Fn5916(m *base.Module, l0 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, f, o, g, d, p, q, r, h, i, s, t, j, e int64
	var u, v, k, l int32
	_ = v
	n = m.G0
	c = n - 48
	m.G0 = c
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(c)+24)) = 751
	*(*int64)(unsafe.Add(b, uint64(c)+8)) = 0
	f = c + 32
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(c)+40)) = f
	*(*int64)(unsafe.Add(b, uint64(c)+32)) = f
	o = m.G1
	*(*int64)(unsafe.Add(b, uint64(c)+16)) = o
	g = l0 + 408
	d = l0 + 592
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn1389(m, g, c+8, 2)
	b = m.M
	a = m.StepsLeft
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(b, uint64(d)))
	if p&256 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	u = Fn5918(m, l0, 2734)
	b = m.M
	a = m.StepsLeft
	switch u - 1 {
	case 0:
		goto c
	case 1:
		goto e
	default:
	}
b:
	r = *(*int64)(unsafe.Add(b, uint64(d)))
	if r&1 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn1085(m)
	b = m.M
	a = m.StepsLeft
	goto a
f:
	m.StepsLeft = a
	return e
g:
	m.StepsLeft = a - 1
	Fn1390(m, g, c+8)
	b = m.M
	a = m.StepsLeft
	if guarded && uint64(l0+488) >= m.MaxMem || !guarded && uint64(l0+488)|(m.MemSize.Load()-uint64(l0+488+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(b, uint64(l0+488)))
	if h != 0 {
		e = h
		goto d
	}
	if guarded && uint64(l0+472) >= m.MaxMem || !guarded && uint64(l0+472)|(m.MemSize.Load()-uint64(l0+472+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(b, uint64(l0+472)))
	k = int32(*(*uint8)(unsafe.Add(b, uint64(l0+584))))
	if int32(1)<<(uint(k)%32)&3176 != 0 {
		goto h
	}
	l = 0
i:
	if l != 0 {
		e = i
		goto d
	}
	if guarded && uint64(l0+456) >= m.MaxMem || !guarded && uint64(l0+456)|(m.MemSize.Load()-uint64(l0+456+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(b, uint64(l0+456)))
	t = *(*int64)(unsafe.Add(b, uint64(l0+464)))
	if uint64(s) < uint64(t) {
		goto j
	}
	j = i
k:
	e = j
d:
	m.G0 = c + 48
	goto f
c:
	goto g
e:
	q = *(*int64)(unsafe.Add(b, uint64(d)))
	if q&1 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	v = Fn1109(m)
	b = m.M
	a = m.StepsLeft
	goto a
h:
	l = base.B2i32(uint32(k) <= 11)
	goto i
j:
	j = -5
	goto k
}
func Fn6020(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int64
	if guarded && uint64(l0+32) >= m.MaxMem || !guarded && uint64(l0+32)|(m.MemSize.Load()-uint64(l0+32+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+32)))
	return base.I32_wrap_i64(int64(uint64(a)>>61)) & 1
}
func Fn6049(m *base.Module, l0 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, r, d, e, h, f, i, g, j, s int64
	var t, k, l, n, u, o, p, q int32
	_ = s
	if guarded && uint64(l0+1192) >= m.MaxMem || !guarded && uint64(l0+1192)|(m.MemSize.Load()-uint64(l0+1192+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, uint64(l0+1192)))
	r = m.G0
	d = r - 32
	m.G0 = d
	if c != 0 {
		goto b
	}
c:
	m.G0 = d + 32
	m.StepsLeft = b
	return
d:
	if guarded && uint64(d+16) >= m.MaxMem || !guarded && uint64(d+16)|(m.MemSize.Load()-uint64(d+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+16))) = 222874
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d)+8)) = 256
	*(*int64)(unsafe.Add(a, uint64(d))) = 222752
	m.StepsLeft = b - 1
	Fn1568(m, 222831, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn424(m, 222860, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = c + 28
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+1)) >= 1<<48 {
		panic(oob{})
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint64(e))))
	if t&1 != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn1488(m, 12017928)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+4)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int32)(unsafe.Add(a, uint64(e)))
	if n&1 != 0 {
		goto g
	}
	p = n
h:
	if p&8 != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	Fn1491(m, 12017928)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1759(m, c+72, 1633)
	a = m.M
	b = m.StepsLeft
	goto c
e:
	h = c + 32
	k = 1
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+4)) >= 1<<48 {
		panic(oob{})
	}
	l = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(h))), base.Ui32(k)))
	if l != k {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1370(m, c+40)
	a = m.M
	b = m.StepsLeft
a:
	m.StepsLeft = b - 1
	Fn1372(m, c+40)
	a = m.M
	b = m.StepsLeft
	goto f
k:
	if 0 < l {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8760(m, h, 3)
	a = m.M
	b = m.StepsLeft
	goto a
g:
	if !guarded && uint64(c+96)|(m.MemSize.Load()-uint64(c+96+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(a, uint64(c+96)))
	i = c + 104
	if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(a, uint64(i)))
	if guarded && uint64(f+8) >= m.MaxMem || !guarded && uint64(f+8)|(m.MemSize.Load()-uint64(f+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f+8))) = g
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g))) = f
	*(*int64)(unsafe.Add(a, uint64(i))) = 290
	j = c + 28
	u = *(*int32)(unsafe.Add(a, uint64(j)))
	o = u & -2
	*(*int32)(unsafe.Add(a, uint64(j))) = o
	p = o
	goto h
i:
	if !guarded && uint64(c+112)|(m.MemSize.Load()-uint64(c+112+4)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int32)(unsafe.Add(a, uint64(c+112)))
	if q < 0 {
		goto d
	}
	m.StepsLeft = b - 1
	s = Fn16262(m, 2222712, base.I64_extend_i32_u(q))
	a = m.M
	b = m.StepsLeft
	goto j
}
func Fn6116(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32 {
	var p uint32
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, r, b, s, g, t, u, v, h, w, e, d, x, y, z, A int64
	var B, C, n, D, E, F, i, o, f, j, G, H int64
	var I, k, l int32
	_ = z
	q = l1
	r = m.G0
	b = r - 32
	m.G0 = b
	if guarded && uint64(l0-152) >= m.MaxMem || !guarded && uint64(l0-152)|(m.MemSize.Load()-uint64(l0-152+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(a, uint64(l0-152)))
	if s&268435456 != 0 {
		goto c
	}
d:
	g = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = g
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint64(b))) = g
	*(*uint32)(unsafe.Add(a, uint64(b)+8)) = uint32(q)
	if guarded && uint64(l2+32) >= m.MaxMem || !guarded && uint64(l2+32)|(m.MemSize.Load()-uint64(l2+32+8)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(a, uint64(l2+32)))
	if guarded && uint64(l0+134) >= m.MaxMem || !guarded && uint64(l0+134)|(m.MemSize.Load()-uint64(l0+134+1)) >= 1<<48 {
		panic(oob{})
	}
	u = int64(*(*uint8)(unsafe.Add(a, uint64(l0+134))))
	v = int64(uint64(t) >> (uint(u) % 64))
	*(*uint32)(unsafe.Add(a, uint64(b)+12)) = uint32(v)
	h = m.G1
	if guarded && uint64(h+1808) >= m.MaxMem || !guarded && uint64(h+1808)|(m.MemSize.Load()-uint64(h+1808+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, uint64(h+1808)))
	m.StepsLeft = c - 1
	k = Fn6115(m, w, l0, b, base.B2i32(l3 != 0))
	a = m.M
	c = m.StepsLeft
	if 0 < k {
		goto e
	}
	if k != 0 {
		l = k
		goto a
	}
	f = l0 + 40
b:
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(a, uint64(f)))
	if guarded && uint64(j - -64) >= m.MaxMem || !guarded && uint64(j - -64)|(m.MemSize.Load()-uint64(j - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	G = *(*int64)(unsafe.Add(a, uint64(j - -64)))
	H = int64(*(*uint32)(unsafe.Add(a, uint64(b)+12)))
	*(*int64)(unsafe.Add(a, uint64(l2+32))) = G * H
	l = 0
a:
	m.G0 = b + 32
	m.StepsLeft = c
	return l
c:
	if guarded && uint64(l0+682) >= m.MaxMem || !guarded && uint64(l0+682)|(m.MemSize.Load()-uint64(l0+682+2)) >= 1<<48 {
		panic(oob{})
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint64(l0+682))))
	if I != 0 {
		l = -34
		goto a
	}
	goto d
e:
	e = l0 + 40
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(a, uint64(e)))
	x = *(*int64)(unsafe.Add(a, uint64(b)))
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+8)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(a, uint64(l2)))
	if y&16 == 0 {
		goto f
	}
g:
	if guarded && uint64(d+240) >= m.MaxMem || !guarded && uint64(d+240)|(m.MemSize.Load()-uint64(d+240+8)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int64)(unsafe.Add(a, uint64(d+240)))
	*(*int64)(unsafe.Add(a, uint64(l2+24))) = x
	if !guarded && uint64(l2+48)|(m.MemSize.Load()-uint64(l2+48+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l2+48))) = A
	if guarded && uint64(d - -64) >= m.MaxMem || !guarded && uint64(d - -64)|(m.MemSize.Load()-uint64(d - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	B = *(*int64)(unsafe.Add(a, uint64(d - -64)))
	*(*int64)(unsafe.Add(a, uint64(l2+32))) = B
	C = int64(*(*uint32)(unsafe.Add(a, uint64(b)+16)))
	n = C & 134220592
	D = *(*int64)(unsafe.Add(a, uint64(l2+16)))
	if D == 0 {
		goto h
	}
	F = *(*int64)(unsafe.Add(a, uint64(l2)))
	i = F
i:
	p++
	if p&16383 == 0 {
		base.SpinRelax()
	}
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	o = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(l2))), base.Ui64(i), base.Ui64(i&-134220593|n)))
	if base.B2i32(o == i) == 0 {
		i = o
		goto i
	}
	f = e
	goto b
f:
	z = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(l2))), base.Ui64(int64(16))))
	goto g
h:
	E = *(*int64)(unsafe.Add(a, uint64(l2)))
	*(*int64)(unsafe.Add(a, uint64(l2))) = E&-134220593 | n
	f = e
	goto b
}
func Fn6171(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn5457(m, l0, l1, l2, 359344)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn6190(m *base.Module, l0 int64, l1 int64, l2 int64) {
	a := m.M
	var b int64
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l2)))
	if guarded && uint64(l1+584) >= m.MaxMem || !guarded && uint64(l1+584)|(m.MemSize.Load()-uint64(l1+584+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint32)(unsafe.Add(a, uint64(l1+584))) = uint32(b)
	return
}
func Fn6316(m *base.Module, l0 int64) int32 {
	f := m.StepsLeft
	c := m.M
	var A, L, B, N, d, i, b, O, P, j, Q, k, R, e, S, T int32
	var U, V, y, p, t, W, C, q, u, v, l, X, D, r, Y, E int32
	var z int32
	var F, h, G, a, H, w, x, s, I, n, J, g, o, K int64
	A = -1
	F = 1020
	if !guarded && m.MemSize.Load() < uint64(_consts[230]) {
		panic(oob{})
	}
	L = int32(*(*uint8)(unsafe.Add(c, _consts[231])))
	if L&1 == 0 {
		if guarded {
			if uint64(l0)+1 >= m.MaxMem {
				panic(oob{})
			}
			if uint64(l0) >= m.MaxMem {
				panic(oob{})
			}
		}
		q = A
		n = l0
		J = F
		for {
			f--
			if f < 0 {
				f = base.StepsOut(m, f)
			}
			if !guarded && uint64(n+1)|(m.MemSize.Load()-uint64(n+1+1)) >= 1<<48 {
				panic(oob{})
			}
			u = int32(*(*uint8)(unsafe.Add(c, uint64(n+1))))
			if !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+1)) >= 1<<48 {
				panic(oob{})
			}
			v = int32(*(*uint8)(unsafe.Add(c, uint64(n))))
			l = 255
			g = 2
			o = 516864
			if guarded && uint64(base.I64_extend_i32_u(v^q&l)<<(uint(g)%64)+o) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(v^q&l)<<(uint(g)%64)+o)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(v^q&l)<<(uint(g)%64)+o+4)) >= 1<<48 {
				panic(oob{})
			}
			X = *(*int32)(unsafe.Add(c, uint64(base.I64_extend_i32_u(v^q&l)<<(uint(g)%64)+o)))
			D = 8
			r = X ^ int32(uint32(q)>>(uint(D)%32))
			if guarded && uint64(base.I64_extend_i32_u(u^r&l)<<(uint(g)%64)+o) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(u^r&l)<<(uint(g)%64)+o)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(u^r&l)<<(uint(g)%64)+o+4)) >= 1<<48 {
				panic(oob{})
			}
			Y = *(*int32)(unsafe.Add(c, uint64(base.I64_extend_i32_u(u^r&l)<<(uint(g)%64)+o)))
			E = Y ^ int32(uint32(r)>>(uint(D)%32))
			K = J - g
			if K != 0 {
				q = E
				n = n + g
				J = K
				continue
			}
			break
			break
		}
		z = E
	} else {
		if guarded {
			if uint64(l0) >= m.MaxMem {
				panic(oob{})
			}
		}
		B = A
		h = l0
		G = F
		for {
			f--
			if f < 0 {
				f = base.StepsOut(m, f)
			}
			if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+4)) >= 1<<48 {
				panic(oob{})
			}
			N = *(*int32)(unsafe.Add(c, uint64(h)))
			d = N ^ B
			i = 8
			b = 255
			a = 2
			if guarded && uint64(base.I64_extend_i32_u(int32(uint32(d)>>(uint(i)%32))&b)<<(uint(a)%64)+1113104) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(int32(uint32(d)>>(uint(i)%32))&b)<<(uint(a)%64)+1113104)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(int32(uint32(d)>>(uint(i)%32))&b)<<(uint(a)%64)+1113104+4)) >= 1<<48 {
				panic(oob{})
			}
			O = *(*int32)(unsafe.Add(c, uint64(base.I64_extend_i32_u(int32(uint32(d)>>(uint(i)%32))&b)<<(uint(a)%64)+1113104)))
			if guarded && uint64(base.I64_extend_i32_u(d&b)<<(uint(a)%64)+1114128) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(d&b)<<(uint(a)%64)+1114128)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(d&b)<<(uint(a)%64)+1114128+4)) >= 1<<48 {
				panic(oob{})
			}
			P = *(*int32)(unsafe.Add(c, uint64(base.I64_extend_i32_u(d&b)<<(uint(a)%64)+1114128)))
			j = 16
			if guarded && uint64(base.I64_extend_i32_u(int32(uint32(d)>>(uint(j)%32))&b)<<(uint(a)%64)+1112080) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(int32(uint32(d)>>(uint(j)%32))&b)<<(uint(a)%64)+1112080)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(int32(uint32(d)>>(uint(j)%32))&b)<<(uint(a)%64)+1112080+4)) >= 1<<48 {
				panic(oob{})
			}
			Q = *(*int32)(unsafe.Add(c, uint64(base.I64_extend_i32_u(int32(uint32(d)>>(uint(j)%32))&b)<<(uint(a)%64)+1112080)))
			k = 24
			if guarded && uint64(base.I64_extend_i32_u(int32(uint32(d)>>(uint(k)%32)))<<(uint(a)%64)+1111056) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(int32(uint32(d)>>(uint(k)%32)))<<(uint(a)%64)+1111056)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(int32(uint32(d)>>(uint(k)%32)))<<(uint(a)%64)+1111056+4)) >= 1<<48 {
				panic(oob{})
			}
			R = *(*int32)(unsafe.Add(c, uint64(base.I64_extend_i32_u(int32(uint32(d)>>(uint(k)%32)))<<(uint(a)%64)+1111056)))
			if !guarded && uint64(h+4)|(m.MemSize.Load()-uint64(h+4+4)) >= 1<<48 {
				panic(oob{})
			}
			e = *(*int32)(unsafe.Add(c, uint64(h+4)))
			if guarded && uint64(base.I64_extend_i32_u(e&b)<<(uint(a)%64)+1110032) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(e&b)<<(uint(a)%64)+1110032)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(e&b)<<(uint(a)%64)+1110032+4)) >= 1<<48 {
				panic(oob{})
			}
			S = *(*int32)(unsafe.Add(c, uint64(base.I64_extend_i32_u(e&b)<<(uint(a)%64)+1110032)))
			if guarded && uint64(base.I64_extend_i32_u(int32(uint32(e)>>(uint(i)%32))&b)<<(uint(a)%64)+1109008) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(int32(uint32(e)>>(uint(i)%32))&b)<<(uint(a)%64)+1109008)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(int32(uint32(e)>>(uint(i)%32))&b)<<(uint(a)%64)+1109008+4)) >= 1<<48 {
				panic(oob{})
			}
			T = *(*int32)(unsafe.Add(c, uint64(base.I64_extend_i32_u(int32(uint32(e)>>(uint(i)%32))&b)<<(uint(a)%64)+1109008)))
			if guarded && uint64(base.I64_extend_i32_u(int32(uint32(e)>>(uint(j)%32))&b)<<(uint(a)%64)+1107984) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(int32(uint32(e)>>(uint(j)%32))&b)<<(uint(a)%64)+1107984)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(int32(uint32(e)>>(uint(j)%32))&b)<<(uint(a)%64)+1107984+4)) >= 1<<48 {
				panic(oob{})
			}
			U = *(*int32)(unsafe.Add(c, uint64(base.I64_extend_i32_u(int32(uint32(e)>>(uint(j)%32))&b)<<(uint(a)%64)+1107984)))
			if guarded && uint64(base.I64_extend_i32_u(int32(uint32(e)>>(uint(k)%32)))<<(uint(a)%64)+1106960) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(int32(uint32(e)>>(uint(k)%32)))<<(uint(a)%64)+1106960)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(int32(uint32(e)>>(uint(k)%32)))<<(uint(a)%64)+1106960+4)) >= 1<<48 {
				panic(oob{})
			}
			V = *(*int32)(unsafe.Add(c, uint64(base.I64_extend_i32_u(int32(uint32(e)>>(uint(k)%32)))<<(uint(a)%64)+1106960)))
			y = O ^ P ^ Q ^ R ^ S ^ T ^ U ^ V
			H = 8
			w = h + H
			x = G - H
			if 7 < uint64(x) {
				B = y
				h = w
				G = x
				continue
			}
			break
			break
		}
		if x == 0 {
			z = y
		} else {
			if guarded {
				if uint64(h)+8 >= m.MaxMem {
					panic(oob{})
				}
			}
			p = y
			s = 0
			for {
				f--
				if f < 0 {
					f = base.StepsOut(m, f)
				}
				if !guarded && uint64(w+s)|(m.MemSize.Load()-uint64(w+s+1)) >= 1<<48 {
					panic(oob{})
				}
				t = int32(*(*uint8)(unsafe.Add(c, uint64(w+s))))
				if guarded && uint64(base.I64_extend_i32_u(t^p&255)<<2+1106960) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(t^p&255)<<2+1106960)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(t^p&255)<<2+1106960+4)) >= 1<<48 {
					panic(oob{})
				}
				W = *(*int32)(unsafe.Add(c, uint64(base.I64_extend_i32_u(t^p&255)<<2+1106960)))
				C = W ^ int32(uint32(p)>>8)
				I = s + 1
				if x != I {
					p = C
					s = I
					continue
				}
				break
				break
			}
			z = C
		}
	}
	m.StepsLeft = f
	return z
}
func Fn6362(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn4044(m, l0, 2838, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn6387(m *base.Module, l0 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, c, k, g, l, n, o, p, q, e, r, s, f, t, h int64
	var i int64
	var u, v, w, x, y, z int32
	_, _, _, _, _ = n, q, s, v, w
	j = m.G0
	d = j - 16
	m.G0 = d
	if guarded && uint64(l0+912) >= m.MaxMem || !guarded && uint64(l0+912)|(m.MemSize.Load()-uint64(l0+912+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, uint64(l0+912)))
	if guarded && uint64(c+504) >= m.MaxMem || !guarded && uint64(c+504)|(m.MemSize.Load()-uint64(c+504+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, uint64(c+504)))
	if k&2 != 0 {
		goto b
	}
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d))) = 2
	m.StepsLeft = b - 1
	Fn6332(m, l0, 362255, 362258, d)
	a = m.M
	b = m.StepsLeft
	switch int32(1) {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	g = l0 + 240
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, uint64(g)))
	m.StepsLeft = b - 1
	u = Fn8200(m, l)
	a = m.M
	b = m.StepsLeft
	if u != 0 {
		goto b
	}
	n = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(c+504))), base.Ui64(int64(2))))
	o = *(*int64)(unsafe.Add(a, uint64(g)))
	m.StepsLeft = b - 1
	v = Fn8201(m, o)
	a = m.M
	b = m.StepsLeft
a:
	t = *(*int64)(unsafe.Add(a, uint64(l0+912)))
	h = t + 120
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+4)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int32)(unsafe.Add(a, uint64(h)))
	*(*int32)(unsafe.Add(a, uint64(h))) = z & -1073741825
	i = 0
	m.StepsLeft = b - 1
	Fn4963(m, l0, i, 5, i, i, -108, 3264)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	r = 0
	s = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(c+504))), base.Ui64(int64(2))))
	if guarded && uint64(c+496) >= m.MaxMem || !guarded && uint64(c+496)|(m.MemSize.Load()-uint64(c+496+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(a, uint64(c+496)))
	if f == r {
		goto a
	}
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+1)) >= 1<<48 {
		panic(oob{})
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint64(f))))
	if y&2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6516(m, f, -108)
	a = m.M
	b = m.StepsLeft
	goto a
c:
	m.StepsLeft = b - 1
	w = Fn6354(m, l0)
	a = m.M
	b = m.StepsLeft
	p = 0
	q = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(c+504))), base.Ui64(int64(2))))
	if guarded && uint64(c+496) >= m.MaxMem || !guarded && uint64(c+496)|(m.MemSize.Load()-uint64(c+496+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, uint64(c+496)))
	if e == p {
		goto a
	}
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+1)) >= 1<<48 {
		panic(oob{})
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint64(e))))
	if x&2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6516(m, e, -108)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn6388(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn4733(m, l0, l1, l2, l3, 2848)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn6390(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn4734(m, l0, l1, l2, l3, 2848)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn6396(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b int64
	var d, e int32
	_ = e
	if l0 != 0 {
		b = l0 + 88
		if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+4)) >= 1<<48 {
			panic(oob{})
		}
		d = *(*int32)(unsafe.Add(c, uint64(b)))
		if d != 0 {
			e = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(c, uint64(b))), base.Ui32(int32(1))))
		} else {
			m.StepsLeft = a - 1
			Fn427(m, 290358, 1071, 290470, 0)
			c = m.M
			a = m.StepsLeft
		}
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn6397(m *base.Module, l0 int64) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var e, j, l, h, a, d, n, f, i, g int64
	var k, o int32
	_ = o
	e = l0 - -64
	j = e + 8
	m.StepsLeft = c - 1
	l = Fn1533(m, j)
	b = m.M
	c = m.StepsLeft
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+4)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int32)(unsafe.Add(b, uint64(e)))
	if k != -1 {
		*(*int32)(unsafe.Add(b, uint64(e))) = k + 1
	} else {
	}
	h = e + 16
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(h)))
	if a != h {
		d = 8
		if guarded && uint64(a-d) >= m.MaxMem || !guarded && uint64(a-d)|(m.MemSize.Load()-uint64(a-d+8)) >= 1<<48 {
			panic(oob{})
		}
		n = *(*int64)(unsafe.Add(b, uint64(a-d)))
		m.StepsLeft = c - 1
		o = Fn1058(m, n, 3, 0)
		b = m.M
		c = m.StepsLeft
		if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
			panic(oob{})
		}
		f = *(*int64)(unsafe.Add(b, uint64(a)))
		i = a + d
		if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
			panic(oob{})
		}
		g = *(*int64)(unsafe.Add(b, uint64(i)))
		if guarded && uint64(f+d) >= m.MaxMem || !guarded && uint64(f+d)|(m.MemSize.Load()-uint64(f+d+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(b, uint64(f+d))) = g
		if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(b, uint64(g))) = f
		*(*int64)(unsafe.Add(b, uint64(a))) = a
		*(*int64)(unsafe.Add(b, uint64(i))) = a
	} else {
	}
	m.StepsLeft = c - 1
	Fn1536(m, j, l)
	b = m.M
	c = m.StepsLeft
	m.StepsLeft = c
	return
}
func Fn6430(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var h, e, b, i, c int64
	var f, g, j int32
	h = m.G0
	e = h - 48
	m.G0 = e
	b = m.G1
	if guarded && uint64(b+1512) >= m.MaxMem || !guarded && uint64(b+1512)|(m.MemSize.Load()-uint64(b+1512+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(d, uint64(b+1512)))
	f = 0
	m.StepsLeft = a - 1
	g = Fn7961(m, i, 1721600, 21, f)
	d = m.M
	a = m.StepsLeft
	if g == f {
		c = b + 44
		if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+4)) >= 1<<48 {
			panic(oob{})
		}
		j = *(*int32)(unsafe.Add(d, uint64(c)))
		*(*int32)(unsafe.Add(d, uint64(c))) = j | 256
	} else {
	}
	m.G0 = e + 48
	m.StepsLeft = a
	return base.B2i32(g == 0)
}
func Fn6431(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn6405(m, l2, 4, l3, l4, l5)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn6432(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64, l7 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, d, l, e, h, f, n int64
	var j, o, p, i, q, r, g int32
	k = m.G0
	c = k - 16
	m.G0 = c
	d = l3 + 40
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(b, uint64(d)))
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(c)+12)) = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	j = Fn6422(m, l3, l6, l7&1, c+8)
	b = m.M
	a = m.StepsLeft
	if j != 0 {
		g = j
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint64(d)))
	o = *(*int32)(unsafe.Add(b, uint64(c)+8))
	if guarded && uint64(e+912) >= m.MaxMem || !guarded && uint64(e+912)|(m.MemSize.Load()-uint64(e+912+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(b, uint64(e+912)))
	if guarded && uint64(h+80) >= m.MaxMem || !guarded && uint64(h+80)|(m.MemSize.Load()-uint64(h+80+4)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int32)(unsafe.Add(b, uint64(h+80)))
	m.StepsLeft = a - 1
	f = Fn5989(m, e, 2569, 10, o, 0, p<<3)
	b = m.M
	a = m.StepsLeft
	if 18446744073709547521 <= uint64(f) {
		goto c
	}
	m.StepsLeft = a - 1
	i = Fn6415(m, f, l3, 4, l4, l5, l6, l7)
	b = m.M
	a = m.StepsLeft
	n = *(*int64)(unsafe.Add(b, uint64(d)))
	m.StepsLeft = a - 1
	Fn6437(m, n, 0, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	q = Fn5991(m, 392003, 2579, f)
	b = m.M
	a = m.StepsLeft
	if i != -28 {
		goto d
	}
	m.StepsLeft = a - 1
	r = Fn5967(m, l, c+12)
	b = m.M
	a = m.StepsLeft
	if r != 0 {
		goto b
	}
	g = -28
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
c:
	g = base.I32_wrap_i64(f)
	goto a
d:
	if i == 0 {
		g = q
		goto a
	}
	g = i
	goto a
}
func Fn6462(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn6405(m, l2, 6, l3, l4, l5)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn6463(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64, l7 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, d, l, e, h, f, n int64
	var j, o, p, i, q, r, g int32
	k = m.G0
	c = k - 16
	m.G0 = c
	d = l3 + 40
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(b, uint64(d)))
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(c)+12)) = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	j = Fn6422(m, l3, l6, l7&1, c+8)
	b = m.M
	a = m.StepsLeft
	if j != 0 {
		g = j
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint64(d)))
	o = *(*int32)(unsafe.Add(b, uint64(c)+8))
	if guarded && uint64(e+912) >= m.MaxMem || !guarded && uint64(e+912)|(m.MemSize.Load()-uint64(e+912+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(b, uint64(e+912)))
	if guarded && uint64(h+80) >= m.MaxMem || !guarded && uint64(h+80)|(m.MemSize.Load()-uint64(h+80+4)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int32)(unsafe.Add(b, uint64(h+80)))
	m.StepsLeft = a - 1
	f = Fn5989(m, e, 2569, 10, o, 0, p<<3)
	b = m.M
	a = m.StepsLeft
	if 18446744073709547521 <= uint64(f) {
		goto c
	}
	m.StepsLeft = a - 1
	i = Fn6415(m, f, l3, 6, l4, l5, l6, l7)
	b = m.M
	a = m.StepsLeft
	n = *(*int64)(unsafe.Add(b, uint64(d)))
	m.StepsLeft = a - 1
	Fn6437(m, n, 0, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	q = Fn5991(m, 392003, 2579, f)
	b = m.M
	a = m.StepsLeft
	if i != -28 {
		goto d
	}
	m.StepsLeft = a - 1
	r = Fn5967(m, l, c+12)
	b = m.M
	a = m.StepsLeft
	if r != 0 {
		goto b
	}
	g = -28
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
c:
	g = base.I32_wrap_i64(f)
	goto a
d:
	if i == 0 {
		g = q
		goto a
	}
	g = i
	goto a
}
func Fn6545(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	var d int32
	_ = d
	if guarded && uint64(l0-32) >= m.MaxMem || !guarded && uint64(l0-32)|(m.MemSize.Load()-uint64(l0-32+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l0-32)))
	m.StepsLeft = a - 1
	d = Fn1058(m, c, 3, 0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn6576(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn4044(m, l0, 2935, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn6584(m *base.Module, l0 int64) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	b := m.M
	var a, f, c, d, g, h, i int64
	var j int32
	a = l0 - -64
	f = 0
	j = 0
	base.MemoryFill64(m, a, j, int64(544))
	c = a + 496
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(c))) = c
	if !guarded && uint64(a+504)|(m.MemSize.Load()-uint64(a+504+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(a+504))) = c
	d = a + 216
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(d))) = d
	*(*int64)(unsafe.Add(b, uint64(a+224))) = d
	g = a + 264
	*(*int64)(unsafe.Add(b, uint64(g))) = g
	*(*int64)(unsafe.Add(b, uint64(a+272))) = g
	h = a + 232
	*(*int64)(unsafe.Add(b, uint64(h))) = h
	*(*int64)(unsafe.Add(b, uint64(a+240))) = h
	*(*int64)(unsafe.Add(b, uint64(a+360))) = f
	*(*int64)(unsafe.Add(b, uint64(a+352))) = 141733920768
	i = a + 248
	*(*int64)(unsafe.Add(b, uint64(i))) = i
	*(*int64)(unsafe.Add(b, uint64(a+256))) = i
	m.StepsLeft = e - 1
	Fn1507(m, a+464)
	b = m.M
	e = m.StepsLeft
	*(*int64)(unsafe.Add(b, uint64(a+416))) = f
	*(*int64)(unsafe.Add(b, uint64(a+408))) = f
	*(*int32)(unsafe.Add(b, uint64(a+460))) = j
	m.StepsLeft = e
	return
}
func Fn6616(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, c, z, A, B, o, C, p, q, g, d, D, i, r, s int64
	var j, e, h, k, E, F, f, G, H, I, l, t, J int64
	var u, K, L, v, n, N, O, w int32
	_, _, _, _, _ = x, G, I, J, N
	x = 2239520
	y = m.G0
	c = y - 32
	m.G0 = c
	if !guarded && m.MemSize.Load() < uint64(_consts[232]) {
		panic(oob{})
	}
	z = *(*int64)(unsafe.Add(a, _consts[233]))
	m.StepsLeft = b - 1
	A = Fn16399(m, z, 46)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		goto e
	}
	if guarded && uint64(c+16) >= m.MaxMem || !guarded && uint64(c+16)|(m.MemSize.Load()-uint64(c+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+16))) = 280005
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+8)) = 105
	*(*int64)(unsafe.Add(a, uint64(c))) = 279988
	m.StepsLeft = b - 1
	Fn1568(m, 279959, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn424(m, 280025, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b
	return w
e:
	u = -16
	if !guarded && m.MemSize.Load() < uint64(_consts[234]) {
		panic(oob{})
	}
	B = *(*int64)(unsafe.Add(a, _consts[235]))
	if B == 0 {
		goto g
	}
	w = u
h:
	m.G0 = c + 32
	goto f
g:
	m.StepsLeft = b - 1
	Fn1532(m, 12041944)
	a = m.M
	b = m.StepsLeft
	o = *(*int64)(unsafe.Add(a, _consts[233]))
	m.StepsLeft = b - 1
	C = Fn16396(m, o)
	a = m.M
	b = m.StepsLeft
	if !guarded && m.MemSize.Load() < uint64(_consts[236]) {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, _consts[237]))
	if p == 0 {
		goto a
	}
	q = p - 48
	if q == 0 {
		goto a
	}
	g = C & 4294967295
	d = q
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	D = *(*int64)(unsafe.Add(a, uint64(d)))
	m.StepsLeft = b - 1
	K = Fn16398(m, D, o, g)
	a = m.M
	b = m.StepsLeft
	if K != 0 {
		goto b
	}
	i = *(*int64)(unsafe.Add(a, uint64(d)))
	if guarded && uint64(i+g) >= m.MaxMem || !guarded && uint64(i+g)|(m.MemSize.Load()-uint64(i+g+1)) >= 1<<48 {
		panic(oob{})
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint64(i+g))))
	if L != 0 {
		goto b
	}
	n = u
c:
	J = 0
	N = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[238]), 65535, base.Ui32(int32(1))))
	O = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[54]))))
	if O != 0 {
		goto j
	}
k:
	w = n
	goto h
a:
	j = 2239568
	e = 0
	h = 12041952
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, uint64(h)))
	if k != 0 {
		e = k
		h = k
		goto l
	}
	if e != 0 {
		goto m
	}
	F = 12041952
	f = *(*int64)(unsafe.Add(a, _consts[237]))
	*(*int64)(unsafe.Add(a, _consts[235])) = F
	*(*int64)(unsafe.Add(a, _consts[239])) = f
	*(*int64)(unsafe.Add(a, _consts[237])) = j
	if f == 0 {
		goto d
	}
	if guarded && uint64(f+8) >= m.MaxMem || !guarded && uint64(f+8)|(m.MemSize.Load()-uint64(f+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f+8))) = j
d:
	G = 12041960
	if !guarded && m.MemSize.Load() < uint64(_consts[240]) {
		panic(oob{})
	}
	H = *(*int64)(unsafe.Add(a, _consts[236]))
	*(*int64)(unsafe.Add(a, _consts[236])) = H + 1
	I = 12041968
	if !guarded && m.MemSize.Load() < uint64(_consts[241]) {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, _consts[240]))
	t = 0
	*(*int64)(unsafe.Add(a, _consts[240])) = t
	v = 0
	if l == t {
		n = v
		goto c
	}
	m.StepsLeft = b - 1
	Fn3108(m, l, l)
	a = m.M
	b = m.StepsLeft
	n = v
	goto c
b:
	if !guarded && uint64(d+48)|(m.MemSize.Load()-uint64(d+48+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(a, uint64(d+48)))
	if r == 0 {
		goto a
	}
	s = r - 48
	if s != 0 {
		d = s
		goto i
	}
	goto a
m:
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	E = *(*int64)(unsafe.Add(a, uint64(e)))
	*(*int64)(unsafe.Add(a, _consts[235])) = e
	*(*int64)(unsafe.Add(a, _consts[239])) = E
	*(*int64)(unsafe.Add(a, uint64(e))) = j
	goto d
j:
	m.StepsLeft = b - 1
	Fn227(m, 12041944)
	a = m.M
	b = m.StepsLeft
	goto k
}
func Fn6623(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn4036(m, l0, 2978)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn6626(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var b, c, f, g, h, e int64
	b = m.G1
	if guarded && uint64(b+976) >= m.MaxMem || !guarded && uint64(b+976)|(m.MemSize.Load()-uint64(b+976+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(d, uint64(b+976)))
	if guarded && uint64(c+1024) >= m.MaxMem || !guarded && uint64(c+1024)|(m.MemSize.Load()-uint64(c+1024+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(d, uint64(c+1024)))
	if f&2147483648 != 0 {
		m.StepsLeft = a - 1
		g = Fn320(m, l1, l2, l3, l4)
		d = m.M
		a = m.StepsLeft
		e = g
	} else {
		m.StepsLeft = a - 1
		h = Fn319(m, l1, l2, l3, l4)
		d = m.M
		a = m.StepsLeft
		e = h
	}
	m.StepsLeft = a
	return e
}
func Fn6698(m *base.Module, l0 int64, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var f, a, g, d int64
	var h, e int32
	f = m.G0
	a = f - 144
	m.G0 = a
	base.MemoryFill64(m, a, int32(0), int64(136))
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(c, uint64(a)+8)) = l1
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(c, uint64(l1)))
	if g&64 != 0 {
		if !guarded && uint64(l1+120)|(m.MemSize.Load()-uint64(l1+120+4)) >= 1<<48 {
			panic(oob{})
		}
		h = *(*int32)(unsafe.Add(c, uint64(l1+120)))
		e = h
	} else {
		e = 1
	}
	if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+144)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(c, uint64(a)+136)) = 3030
	*(*int32)(unsafe.Add(c, uint64(a)+16)) = e
	m.StepsLeft = b - 1
	Fn5041(m, a)
	c = m.M
	b = m.StepsLeft
	d = *(*int64)(unsafe.Add(c, uint64(a)))
	if d != 0 {
		if guarded && uint64(d - -64) >= m.MaxMem || !guarded && uint64(d - -64)|(m.MemSize.Load()-uint64(d - -64 + 8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(c, uint64(d - -64))) = 2237
		m.StepsLeft = b - 1
		Fn8250(m, d)
		c = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn8313(m, d)
		c = m.M
		b = m.StepsLeft
	} else {
	}
	m.G0 = a + 144
	m.StepsLeft = b
	return 0
}
func Fn6700(m *base.Module, l0 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, l, g, e, h, v, n, i, w, d, x, y, z, f int64
	var A, o, p, j, k, B, q, r, C, D, s, t int32
	u = m.G0
	c = u - 176
	m.G0 = c
	l = 32
	base.MemoryFill64(m, c+l, int32(0), int64(136))
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+176)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+168)) = 3030
	A = 1
	*(*uint8)(unsafe.Add(a, uint64(c)+52)) = uint8(A)
	g = l0 + 36
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+4)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int32)(unsafe.Add(a, uint64(g)))
	e = l0 + l
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+4)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int32)(unsafe.Add(a, uint64(e)))
	if uint32(o) <= uint32(p) {
		goto b
	}
c:
	*(*int64)(unsafe.Add(a, uint64(c+16))) = 291261
	*(*int32)(unsafe.Add(a, uint64(c)+8)) = 1487
	*(*int64)(unsafe.Add(a, uint64(c))) = 291237
	m.StepsLeft = b - 1
	Fn1568(m, 291208, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn424(m, 291279, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b
	return
a:
	f = *(*int64)(unsafe.Add(a, uint64(c)+32))
	if f != 0 {
		goto e
	}
f:
	m.G0 = c + 176
	goto d
b:
	h = l0 + 24
	j = o
	k = p
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint64(e))) = k - j
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, uint64(h)))
	n = v + base.I64_extend_i32_u(j)
	*(*int64)(unsafe.Add(a, uint64(h))) = n
	if j == k {
		goto h
	}
	i = 8
	if guarded && uint64(l0+i) >= m.MaxMem || !guarded && uint64(l0+i)|(m.MemSize.Load()-uint64(l0+i+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, uint64(l0+i)))
	m.StepsLeft = b - 1
	d = Fn16459(m, w+i, n)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, uint64(d)))
	if x&64 != 0 {
		goto i
	}
	q = 1
j:
	*(*int32)(unsafe.Add(a, uint64(g))) = q
	if d == 0 {
		goto a
	}
	r = 1
	if !guarded && uint64(d+52)|(m.MemSize.Load()-uint64(d+52+4)) >= 1<<48 {
		panic(oob{})
	}
	C = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(d+52))), base.Ui32(r)))
	if C == r {
		goto k
	}
l:
	D = *(*int32)(unsafe.Add(a, uint64(e)))
	*(*int32)(unsafe.Add(a, uint64(c)+48)) = D
	*(*int64)(unsafe.Add(a, uint64(c)+40)) = d
	m.StepsLeft = b - 1
	Fn5041(m, c+32)
	a = m.M
	b = m.StepsLeft
	y = *(*int64)(unsafe.Add(a, uint64(d)))
	if base.I32_wrap_i64(y)&1 == 0 {
		goto m
	}
n:
	s = *(*int32)(unsafe.Add(a, uint64(g)))
	t = *(*int32)(unsafe.Add(a, uint64(e)))
	if uint32(s) <= uint32(t) {
		j = s
		k = t
		goto g
	}
	goto c
h:
	*(*int32)(unsafe.Add(a, uint64(l0+36))) = 0
	goto a
i:
	if !guarded && uint64(d+120)|(m.MemSize.Load()-uint64(d+120+4)) >= 1<<48 {
		panic(oob{})
	}
	B = *(*int32)(unsafe.Add(a, uint64(d+120)))
	q = B
	goto j
k:
	m.StepsLeft = b - 1
	Fn2824(m, d)
	a = m.M
	b = m.StepsLeft
	goto l
m:
	z = *(*int64)(unsafe.Add(a, uint64(d)))
	if z&8 == 0 {
		goto a
	}
	goto n
e:
	if guarded && uint64(f - -64) >= m.MaxMem || !guarded && uint64(f - -64)|(m.MemSize.Load()-uint64(f - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f - -64))) = 2237
	m.StepsLeft = b - 1
	Fn8250(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8313(m, f)
	a = m.M
	b = m.StepsLeft
	goto f
}
func Fn6724(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn4733(m, l0, l1, l2, l3, 3053)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn6725(m *base.Module, l0 int64, l1 int64, l2 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, p, e, j, q, r, c, k, d, s, t, n, f, u, g, v int64
	var l, h int64
	var w, x, y, z, A, o int32
	i = 0
	p = m.G0
	e = p - 16
	m.G0 = e
	if guarded && uint64(l0+912) >= m.MaxMem || !guarded && uint64(l0+912)|(m.MemSize.Load()-uint64(l0+912+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(a, uint64(l0+912)))
	if guarded && uint64(j+196) >= m.MaxMem || !guarded && uint64(j+196)|(m.MemSize.Load()-uint64(j+196+1)) >= 1<<48 {
		panic(oob{})
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint64(j+196))))
	if w == 2 {
		goto e
	}
	if l1&-3 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	r = Fn4431(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = r
f:
	if l2 == 0 {
		goto c
	}
	if c == 0 {
		goto c
	}
	if guarded && uint64(c+124) >= m.MaxMem || !guarded && uint64(c+124)|(m.MemSize.Load()-uint64(c+124+4)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int32)(unsafe.Add(a, uint64(c+124)))
	if x == l2 {
		h = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn4418(m, c)
	a = m.M
	b = m.StepsLeft
b:
	k = 0
	d = *(*int64)(unsafe.Add(a, uint64(l0+912)))
	if guarded && uint64(d+196) >= m.MaxMem || !guarded && uint64(d+196)|(m.MemSize.Load()-uint64(d+196+1)) >= 1<<48 {
		panic(oob{})
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint64(d+196))))
	if y != 2 {
		h = k
		goto a
	}
	if !guarded && uint64(d+232)|(m.MemSize.Load()-uint64(d+232+4)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int32)(unsafe.Add(a, uint64(d+232)))
	if guarded && uint64(l0+240) >= m.MaxMem || !guarded && uint64(l0+240)|(m.MemSize.Load()-uint64(l0+240+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(a, uint64(l0+240)))
	if !guarded && uint64(d+236)|(m.MemSize.Load()-uint64(d+236+4)) >= 1<<48 {
		panic(oob{})
	}
	t = int64(*(*uint32)(unsafe.Add(a, uint64(d+236))))
	n = int64(uint64(i) >> (uint(t) % 64))
	if guarded && uint64(l0 - -64) >= m.MaxMem || !guarded && uint64(l0 - -64)|(m.MemSize.Load()-uint64(l0 - -64 + 4)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int32)(unsafe.Add(a, uint64(l0 - -64)))
	m.StepsLeft = b - 1
	f = Fn5016(m, s, n, A)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto g
	}
	if guarded && uint64(f+40) >= m.MaxMem || !guarded && uint64(f+40)|(m.MemSize.Load()-uint64(f+40+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(a, uint64(f+40)))
	g = u + base.I64_extend_i32_s(base.I32_wrap_i64(i)&(z-1))<<5
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+1)) >= 1<<48 {
		panic(oob{})
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint64(g))))
	if o == 0 {
		l = k
		goto d
	}
	if o == 229 {
		l = k
		goto d
	}
	m.StepsLeft = b - 1
	v = Fn6689(m, l0, g, i)
	a = m.M
	b = m.StepsLeft
	l = v
d:
	m.StepsLeft = b - 1
	Fn5007(m, f)
	a = m.M
	b = m.StepsLeft
	h = l
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return h
e:
	m.StepsLeft = b - 1
	q = Fn6687(m, l0, i)
	a = m.M
	b = m.StepsLeft
	c = q
	goto f
c:
	if c != 0 {
		h = c
		goto a
	}
	goto b
g:
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e))) = n
	m.StepsLeft = b - 1
	Fn6717(m, l0, 416304, 416307, e)
	a = m.M
	b = m.StepsLeft
	h = k
	goto a
}
func Fn6726(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn4734(m, l0, l1, l2, l3, 3053)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn6733(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, c, z, A, B, o, C, p, q, g, d, D, i, r, s int64
	var j, e, h, k, E, F, f, G, H, I, l, t, J int64
	var u, K, L, v, n, N, O, w int32
	_, _, _, _, _ = x, G, I, J, N
	x = 2239608
	y = m.G0
	c = y - 32
	m.G0 = c
	if !guarded && m.MemSize.Load() < uint64(_consts[242]) {
		panic(oob{})
	}
	z = *(*int64)(unsafe.Add(a, _consts[243]))
	m.StepsLeft = b - 1
	A = Fn16399(m, z, 46)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		goto e
	}
	if guarded && uint64(c+16) >= m.MaxMem || !guarded && uint64(c+16)|(m.MemSize.Load()-uint64(c+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+16))) = 280005
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+8)) = 105
	*(*int64)(unsafe.Add(a, uint64(c))) = 279988
	m.StepsLeft = b - 1
	Fn1568(m, 279959, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn424(m, 280025, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b
	return w
e:
	u = -16
	if !guarded && m.MemSize.Load() < uint64(_consts[244]) {
		panic(oob{})
	}
	B = *(*int64)(unsafe.Add(a, _consts[245]))
	if B == 0 {
		goto g
	}
	w = u
h:
	m.G0 = c + 32
	goto f
g:
	m.StepsLeft = b - 1
	Fn1532(m, 12041944)
	a = m.M
	b = m.StepsLeft
	o = *(*int64)(unsafe.Add(a, _consts[243]))
	m.StepsLeft = b - 1
	C = Fn16396(m, o)
	a = m.M
	b = m.StepsLeft
	if !guarded && m.MemSize.Load() < uint64(_consts[236]) {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, _consts[237]))
	if p == 0 {
		goto a
	}
	q = p - 48
	if q == 0 {
		goto a
	}
	g = C & 4294967295
	d = q
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	D = *(*int64)(unsafe.Add(a, uint64(d)))
	m.StepsLeft = b - 1
	K = Fn16398(m, D, o, g)
	a = m.M
	b = m.StepsLeft
	if K != 0 {
		goto b
	}
	i = *(*int64)(unsafe.Add(a, uint64(d)))
	if guarded && uint64(i+g) >= m.MaxMem || !guarded && uint64(i+g)|(m.MemSize.Load()-uint64(i+g+1)) >= 1<<48 {
		panic(oob{})
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint64(i+g))))
	if L != 0 {
		goto b
	}
	n = u
c:
	J = 0
	N = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[238]), 65535, base.Ui32(int32(1))))
	O = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[54]))))
	if O != 0 {
		goto j
	}
k:
	w = n
	goto h
a:
	j = 2239656
	e = 0
	h = 12041952
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, uint64(h)))
	if k != 0 {
		e = k
		h = k
		goto l
	}
	if e != 0 {
		goto m
	}
	F = 12041952
	f = *(*int64)(unsafe.Add(a, _consts[237]))
	*(*int64)(unsafe.Add(a, _consts[245])) = F
	*(*int64)(unsafe.Add(a, _consts[246])) = f
	*(*int64)(unsafe.Add(a, _consts[237])) = j
	if f == 0 {
		goto d
	}
	if guarded && uint64(f+8) >= m.MaxMem || !guarded && uint64(f+8)|(m.MemSize.Load()-uint64(f+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f+8))) = j
d:
	G = 12041960
	if !guarded && m.MemSize.Load() < uint64(_consts[240]) {
		panic(oob{})
	}
	H = *(*int64)(unsafe.Add(a, _consts[236]))
	*(*int64)(unsafe.Add(a, _consts[236])) = H + 1
	I = 12041968
	if !guarded && m.MemSize.Load() < uint64(_consts[241]) {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, _consts[240]))
	t = 0
	*(*int64)(unsafe.Add(a, _consts[240])) = t
	v = 0
	if l == t {
		n = v
		goto c
	}
	m.StepsLeft = b - 1
	Fn3108(m, l, l)
	a = m.M
	b = m.StepsLeft
	n = v
	goto c
b:
	if !guarded && uint64(d+48)|(m.MemSize.Load()-uint64(d+48+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(a, uint64(d+48)))
	if r == 0 {
		goto a
	}
	s = r - 48
	if s != 0 {
		d = s
		goto i
	}
	goto a
m:
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	E = *(*int64)(unsafe.Add(a, uint64(e)))
	*(*int64)(unsafe.Add(a, _consts[245])) = e
	*(*int64)(unsafe.Add(a, _consts[246])) = E
	*(*int64)(unsafe.Add(a, uint64(e))) = j
	goto d
j:
	m.StepsLeft = b - 1
	Fn227(m, 12041944)
	a = m.M
	b = m.StepsLeft
	goto k
}
func Fn6735(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn6692(m, l0, l1, 1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn6736(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn4044(m, l0, 3060, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn6737(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn6693(m, l0, l1, 3061)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn6753(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, c, z, A, B, o, C, p, q, g, d, D, i, r, s int64
	var j, e, h, k, E, F, f, G, H, I, l, t, J int64
	var u, K, L, v, n, N, O, w int32
	_, _, _, _, _ = x, G, I, J, N
	x = 2239680
	y = m.G0
	c = y - 32
	m.G0 = c
	if !guarded && m.MemSize.Load() < uint64(_consts[247]) {
		panic(oob{})
	}
	z = *(*int64)(unsafe.Add(a, _consts[248]))
	m.StepsLeft = b - 1
	A = Fn16399(m, z, 46)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		goto e
	}
	if guarded && uint64(c+16) >= m.MaxMem || !guarded && uint64(c+16)|(m.MemSize.Load()-uint64(c+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+16))) = 280005
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+8)) = 105
	*(*int64)(unsafe.Add(a, uint64(c))) = 279988
	m.StepsLeft = b - 1
	Fn1568(m, 279959, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn424(m, 280025, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b
	return w
e:
	u = -16
	if !guarded && m.MemSize.Load() < uint64(_consts[249]) {
		panic(oob{})
	}
	B = *(*int64)(unsafe.Add(a, _consts[250]))
	if B == 0 {
		goto g
	}
	w = u
h:
	m.G0 = c + 32
	goto f
g:
	m.StepsLeft = b - 1
	Fn1532(m, 12041944)
	a = m.M
	b = m.StepsLeft
	o = *(*int64)(unsafe.Add(a, _consts[248]))
	m.StepsLeft = b - 1
	C = Fn16396(m, o)
	a = m.M
	b = m.StepsLeft
	if !guarded && m.MemSize.Load() < uint64(_consts[236]) {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, _consts[237]))
	if p == 0 {
		goto a
	}
	q = p - 48
	if q == 0 {
		goto a
	}
	g = C & 4294967295
	d = q
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	D = *(*int64)(unsafe.Add(a, uint64(d)))
	m.StepsLeft = b - 1
	K = Fn16398(m, D, o, g)
	a = m.M
	b = m.StepsLeft
	if K != 0 {
		goto b
	}
	i = *(*int64)(unsafe.Add(a, uint64(d)))
	if guarded && uint64(i+g) >= m.MaxMem || !guarded && uint64(i+g)|(m.MemSize.Load()-uint64(i+g+1)) >= 1<<48 {
		panic(oob{})
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint64(i+g))))
	if L != 0 {
		goto b
	}
	n = u
c:
	J = 0
	N = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[238]), 65535, base.Ui32(int32(1))))
	O = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[54]))))
	if O != 0 {
		goto j
	}
k:
	w = n
	goto h
a:
	j = 2239728
	e = 0
	h = 12041952
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, uint64(h)))
	if k != 0 {
		e = k
		h = k
		goto l
	}
	if e != 0 {
		goto m
	}
	F = 12041952
	f = *(*int64)(unsafe.Add(a, _consts[237]))
	*(*int64)(unsafe.Add(a, _consts[250])) = F
	*(*int64)(unsafe.Add(a, _consts[251])) = f
	*(*int64)(unsafe.Add(a, _consts[237])) = j
	if f == 0 {
		goto d
	}
	if guarded && uint64(f+8) >= m.MaxMem || !guarded && uint64(f+8)|(m.MemSize.Load()-uint64(f+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f+8))) = j
d:
	G = 12041960
	if !guarded && m.MemSize.Load() < uint64(_consts[240]) {
		panic(oob{})
	}
	H = *(*int64)(unsafe.Add(a, _consts[236]))
	*(*int64)(unsafe.Add(a, _consts[236])) = H + 1
	I = 12041968
	if !guarded && m.MemSize.Load() < uint64(_consts[241]) {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, _consts[240]))
	t = 0
	*(*int64)(unsafe.Add(a, _consts[240])) = t
	v = 0
	if l == t {
		n = v
		goto c
	}
	m.StepsLeft = b - 1
	Fn3108(m, l, l)
	a = m.M
	b = m.StepsLeft
	n = v
	goto c
b:
	if !guarded && uint64(d+48)|(m.MemSize.Load()-uint64(d+48+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(a, uint64(d+48)))
	if r == 0 {
		goto a
	}
	s = r - 48
	if s != 0 {
		d = s
		goto i
	}
	goto a
m:
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	E = *(*int64)(unsafe.Add(a, uint64(e)))
	*(*int64)(unsafe.Add(a, _consts[250])) = e
	*(*int64)(unsafe.Add(a, _consts[251])) = E
	*(*int64)(unsafe.Add(a, uint64(e))) = j
	goto d
j:
	m.StepsLeft = b - 1
	Fn227(m, 12041944)
	a = m.M
	b = m.StepsLeft
	goto k
}
func Fn6755(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn6692(m, l0, l1, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn6756(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn4044(m, l0, 3080, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn6757(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn6693(m, l0, l1, 3081)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn6771(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	_ = b
	m.StepsLeft = a - 1
	b = Fn6769(m, l0, 1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn6796(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn4289(m, l0, l1, 3118)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn6819(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn4044(m, l0, 3125, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn6883(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn5457(m, l0, l1, l2, 430808)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn6893(m *base.Module, l0 int64, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var f, a, g, d int64
	var h, e int32
	f = m.G0
	a = f - 144
	m.G0 = a
	base.MemoryFill64(m, a, int32(0), int64(136))
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(c, uint64(a)+8)) = l1
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(c, uint64(l1)))
	if g&64 != 0 {
		if !guarded && uint64(l1+120)|(m.MemSize.Load()-uint64(l1+120+4)) >= 1<<48 {
			panic(oob{})
		}
		h = *(*int32)(unsafe.Add(c, uint64(l1+120)))
		e = h
	} else {
		e = 1
	}
	if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+144)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(c, uint64(a)+136)) = 3160
	*(*int32)(unsafe.Add(c, uint64(a)+16)) = e
	m.StepsLeft = b - 1
	Fn5041(m, a)
	c = m.M
	b = m.StepsLeft
	d = *(*int64)(unsafe.Add(c, uint64(a)))
	if d != 0 {
		if guarded && uint64(d - -64) >= m.MaxMem || !guarded && uint64(d - -64)|(m.MemSize.Load()-uint64(d - -64 + 8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(c, uint64(d - -64))) = 2237
		m.StepsLeft = b - 1
		Fn8250(m, d)
		c = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn8313(m, d)
		c = m.M
		b = m.StepsLeft
	} else {
	}
	m.G0 = a + 144
	m.StepsLeft = b
	return 0
}
func Fn6894(m *base.Module, l0 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, l, g, e, h, v, n, i, w, d, x, y, z, f int64
	var A, o, p, j, k, B, q, r, C, D, s, t int32
	u = m.G0
	c = u - 176
	m.G0 = c
	l = 32
	base.MemoryFill64(m, c+l, int32(0), int64(136))
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+176)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+168)) = 3160
	A = 1
	*(*uint8)(unsafe.Add(a, uint64(c)+52)) = uint8(A)
	g = l0 + 36
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+4)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int32)(unsafe.Add(a, uint64(g)))
	e = l0 + l
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+4)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int32)(unsafe.Add(a, uint64(e)))
	if uint32(o) <= uint32(p) {
		goto b
	}
c:
	*(*int64)(unsafe.Add(a, uint64(c+16))) = 291261
	*(*int32)(unsafe.Add(a, uint64(c)+8)) = 1487
	*(*int64)(unsafe.Add(a, uint64(c))) = 291237
	m.StepsLeft = b - 1
	Fn1568(m, 291208, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn424(m, 291279, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b
	return
a:
	f = *(*int64)(unsafe.Add(a, uint64(c)+32))
	if f != 0 {
		goto e
	}
f:
	m.G0 = c + 176
	goto d
b:
	h = l0 + 24
	j = o
	k = p
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint64(e))) = k - j
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, uint64(h)))
	n = v + base.I64_extend_i32_u(j)
	*(*int64)(unsafe.Add(a, uint64(h))) = n
	if j == k {
		goto h
	}
	i = 8
	if guarded && uint64(l0+i) >= m.MaxMem || !guarded && uint64(l0+i)|(m.MemSize.Load()-uint64(l0+i+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, uint64(l0+i)))
	m.StepsLeft = b - 1
	d = Fn16459(m, w+i, n)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, uint64(d)))
	if x&64 != 0 {
		goto i
	}
	q = 1
j:
	*(*int32)(unsafe.Add(a, uint64(g))) = q
	if d == 0 {
		goto a
	}
	r = 1
	if !guarded && uint64(d+52)|(m.MemSize.Load()-uint64(d+52+4)) >= 1<<48 {
		panic(oob{})
	}
	C = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(d+52))), base.Ui32(r)))
	if C == r {
		goto k
	}
l:
	D = *(*int32)(unsafe.Add(a, uint64(e)))
	*(*int32)(unsafe.Add(a, uint64(c)+48)) = D
	*(*int64)(unsafe.Add(a, uint64(c)+40)) = d
	m.StepsLeft = b - 1
	Fn5041(m, c+32)
	a = m.M
	b = m.StepsLeft
	y = *(*int64)(unsafe.Add(a, uint64(d)))
	if base.I32_wrap_i64(y)&1 == 0 {
		goto m
	}
n:
	s = *(*int32)(unsafe.Add(a, uint64(g)))
	t = *(*int32)(unsafe.Add(a, uint64(e)))
	if uint32(s) <= uint32(t) {
		j = s
		k = t
		goto g
	}
	goto c
h:
	*(*int32)(unsafe.Add(a, uint64(l0+36))) = 0
	goto a
i:
	if !guarded && uint64(d+120)|(m.MemSize.Load()-uint64(d+120+4)) >= 1<<48 {
		panic(oob{})
	}
	B = *(*int32)(unsafe.Add(a, uint64(d+120)))
	q = B
	goto j
k:
	m.StepsLeft = b - 1
	Fn2824(m, d)
	a = m.M
	b = m.StepsLeft
	goto l
m:
	z = *(*int64)(unsafe.Add(a, uint64(d)))
	if z&8 == 0 {
		goto a
	}
	goto n
e:
	if guarded && uint64(f - -64) >= m.MaxMem || !guarded && uint64(f - -64)|(m.MemSize.Load()-uint64(f - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f - -64))) = 2237
	m.StepsLeft = b - 1
	Fn8250(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8313(m, f)
	a = m.M
	b = m.StepsLeft
	goto f
}
func Fn6895(m *base.Module, l0 int64, l1 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn5034(m, l0, l1, 3160)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn6899(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn4044(m, l0, 3161, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn6913(m *base.Module, l0 int64) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, i, b, c, f, g, h int64
	var j int32
	e = 0
	j = 0
	i = 544
	base.MemoryFill64(m, l0+48, j, i)
	b = l0 + i
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b))) = b
	if !guarded && uint64(l0+552)|(m.MemSize.Load()-uint64(l0+552+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+552))) = b
	c = l0 + 264
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c))) = c
	*(*int64)(unsafe.Add(a, uint64(l0+272))) = c
	f = l0 + 312
	*(*int64)(unsafe.Add(a, uint64(f))) = f
	*(*int64)(unsafe.Add(a, uint64(l0+320))) = f
	g = l0 + 280
	*(*int64)(unsafe.Add(a, uint64(g))) = g
	*(*int64)(unsafe.Add(a, uint64(l0+288))) = g
	*(*int64)(unsafe.Add(a, uint64(l0+408))) = e
	*(*int64)(unsafe.Add(a, uint64(l0+400))) = 141733920768
	h = l0 + 296
	*(*int64)(unsafe.Add(a, uint64(h))) = h
	*(*int64)(unsafe.Add(a, uint64(l0+304))) = h
	m.StepsLeft = d - 1
	Fn1507(m, l0+512)
	a = m.M
	d = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(l0+464))) = e
	*(*int64)(unsafe.Add(a, uint64(l0+456))) = e
	*(*int32)(unsafe.Add(a, uint64(l0+508))) = j
	m.StepsLeft = d
	return
}
func Fn6942(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, j, f, d, c, g, k, l int64
	var n, o, p, q, h, i int32
	_, _, _, _ = k, l, n, p
	e = 2239992
	if !guarded && m.MemSize.Load() < uint64(_consts[252]) {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(b, _consts[253]))
	if j == 0 {
		goto b
	}
	h = -16
c:
	i = h
d:
	m.StepsLeft = a
	return i
b:
	f = 0
	*(*int64)(unsafe.Add(b, _consts[254])) = f
	m.StepsLeft = a - 1
	Fn1532(m, 12058136)
	b = m.M
	a = m.StepsLeft
	d = *(*int64)(unsafe.Add(b, _consts[255]))
	if d == f {
		goto a
	}
	c = d
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e != c {
		goto f
	}
	k = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[256]) {
		panic(oob{})
	}
	n = int32(base.AtomicRmwAddLane(unsafe.Add(b, _consts[257]), 65535, base.Ui32(int32(1))))
	o = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[54]))))
	if o != 0 {
		goto g
	}
h:
	i = -16
	goto d
a:
	*(*int64)(unsafe.Add(b, _consts[253])) = d
	*(*int64)(unsafe.Add(b, _consts[255])) = e
	l = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[256]) {
		panic(oob{})
	}
	p = int32(base.AtomicRmwAddLane(unsafe.Add(b, _consts[257]), 65535, base.Ui32(int32(1))))
	q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[54]))))
	if q != 0 {
		goto i
	}
j:
	h = 0
	goto c
f:
	if guarded && uint64(c+56) >= m.MaxMem || !guarded && uint64(c+56)|(m.MemSize.Load()-uint64(c+56+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(b, uint64(c+56)))
	if g != 0 {
		c = g
		goto e
	}
	goto a
g:
	m.StepsLeft = a - 1
	Fn227(m, 12058136)
	b = m.M
	a = m.StepsLeft
	goto h
i:
	m.StepsLeft = a - 1
	Fn227(m, 12058136)
	b = m.M
	a = m.StepsLeft
	goto j
}
func Fn6945(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, j, f, d, c, g, k, l int64
	var n, o, p, q, h, i int32
	_, _, _, _ = k, l, n, p
	e = 2240056
	if !guarded && m.MemSize.Load() < uint64(_consts[258]) {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(b, _consts[259]))
	if j == 0 {
		goto b
	}
	h = -16
c:
	i = h
d:
	m.StepsLeft = a
	return i
b:
	f = 0
	*(*int64)(unsafe.Add(b, _consts[260])) = f
	m.StepsLeft = a - 1
	Fn1532(m, 12058136)
	b = m.M
	a = m.StepsLeft
	d = *(*int64)(unsafe.Add(b, _consts[255]))
	if d == f {
		goto a
	}
	c = d
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e != c {
		goto f
	}
	k = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[256]) {
		panic(oob{})
	}
	n = int32(base.AtomicRmwAddLane(unsafe.Add(b, _consts[257]), 65535, base.Ui32(int32(1))))
	o = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[54]))))
	if o != 0 {
		goto g
	}
h:
	i = -16
	goto d
a:
	*(*int64)(unsafe.Add(b, _consts[259])) = d
	*(*int64)(unsafe.Add(b, _consts[255])) = e
	l = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[256]) {
		panic(oob{})
	}
	p = int32(base.AtomicRmwAddLane(unsafe.Add(b, _consts[257]), 65535, base.Ui32(int32(1))))
	q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[54]))))
	if q != 0 {
		goto i
	}
j:
	h = 0
	goto c
f:
	if guarded && uint64(c+56) >= m.MaxMem || !guarded && uint64(c+56)|(m.MemSize.Load()-uint64(c+56+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(b, uint64(c+56)))
	if g != 0 {
		c = g
		goto e
	}
	goto a
g:
	m.StepsLeft = a - 1
	Fn227(m, 12058136)
	b = m.M
	a = m.StepsLeft
	goto h
i:
	m.StepsLeft = a - 1
	Fn227(m, 12058136)
	b = m.M
	a = m.StepsLeft
	goto j
}
func Fn6991(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.M
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l2))) = 4294967297
	return 0
}
func Fn6995(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, t, h, C, D, E, F, u int32
	var n, c, i, f, v, G, w, s, j, x, y, o, g, H, k, l int64
	var I, d, z, e, A, B, p, q, J int64
	_, _ = D, J
	if guarded && uint64(l2+12) >= m.MaxMem || !guarded && uint64(l2+12)|(m.MemSize.Load()-uint64(l2+12+4)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int32)(unsafe.Add(a, uint64(l2+12)))
	n = m.G1
	if guarded && uint64(n+1592) >= m.MaxMem || !guarded && uint64(n+1592)|(m.MemSize.Load()-uint64(n+1592+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, uint64(n+1592)))
	i = c + 128
	m.StepsLeft = b - 1
	Fn1532(m, i)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(c+32) >= m.MaxMem || !guarded && uint64(c+32)|(m.MemSize.Load()-uint64(c+32+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(a, uint64(c+32)))
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+4)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int32)(unsafe.Add(a, uint64(f)))
	if uint32(t) <= uint32(r) {
		q = 0
	} else {
		v = 0
		if !guarded && uint64(f+8)|(m.MemSize.Load()-uint64(f+8+8)) >= 1<<48 {
			panic(oob{})
		}
		G = *(*int64)(unsafe.Add(a, uint64(f+8)))
		w = base.I64_extend_i32_u(r)
		if v <= w|(base.I64_extend_i32_u(t)+(w^-1)) {
			h = r
		} else {
			h = 0
		}
		s = base.I64_extend_i32_u(h)
		j = G + s<<3
		if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
			panic(oob{})
		}
		x = *(*int64)(unsafe.Add(a, uint64(j)))
		if x == 0 {
			q = v
		} else {
			y = 0
			*(*int64)(unsafe.Add(a, uint64(j))) = y
			o = 32
			g = *(*int64)(unsafe.Add(a, uint64(c+o)))
			if guarded && uint64(g+24) >= m.MaxMem || !guarded && uint64(g+24)|(m.MemSize.Load()-uint64(g+24+8)) >= 1<<48 {
				panic(oob{})
			}
			H = *(*int64)(unsafe.Add(a, uint64(g+24)))
			k = 3
			l = H + int64(uint64(s)>>(uint(k)%64))&536870904
			if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+8)) >= 1<<48 {
				panic(oob{})
			}
			I = *(*int64)(unsafe.Add(a, uint64(l)))
			*(*int64)(unsafe.Add(a, uint64(l))) = I & base.I64_rotl(int64(-2), s)
			if !guarded && uint64(g+o)|(m.MemSize.Load()-uint64(g+o+8)) >= 1<<48 {
				panic(oob{})
			}
			d = *(*int64)(unsafe.Add(a, uint64(g+o)))
			z = base.I64_extend_i32_u(int32(uint32(h) >> 6))
			e = int64(uint64(z) >> 6)
			if guarded && uint64(d+e<<(uint(k)%64)) >= m.MaxMem || !guarded && uint64(d+e<<(uint(k)%64))|(m.MemSize.Load()-uint64(d+e<<(uint(k)%64)+8)) >= 1<<48 {
				panic(oob{})
			}
			A = *(*int64)(unsafe.Add(a, uint64(d+e<<(uint(k)%64))))
			B = int64(1) << (uint(z) % 64)
			if A&B != y {
				if guarded && uint64(d+e<<3) >= m.MaxMem || !guarded && uint64(d+e<<3)|(m.MemSize.Load()-uint64(d+e<<3+8)) >= 1<<48 {
					panic(oob{})
				}
				*(*int64)(unsafe.Add(a, uint64(d+e<<3))) = A & (B ^ -1)
			} else {
			}
			p = c + 132
			if !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+4)) >= 1<<48 {
				panic(oob{})
			}
			C = *(*int32)(unsafe.Add(a, uint64(p)))
			if uint32(h) < uint32(C) {
				*(*int32)(unsafe.Add(a, uint64(p))) = h
			} else {
			}
			q = x
		}
	}
	J = 0
	if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+2)) >= 1<<48 {
		panic(oob{})
	}
	D = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(i)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[53]) {
		panic(oob{})
	}
	E = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[54]))))
	if E != 0 {
		m.StepsLeft = b - 1
		Fn227(m, i)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	if q == 0 {
		u = -9
	} else {
		m.StepsLeft = b - 1
		F = Fn3932(m, q, c)
		a = m.M
		b = m.StepsLeft
		u = F
	}
	m.StepsLeft = b
	return u
}
func Fn6996(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, t, u, o, v, w, p, q, i int32
	var r, g, d, f, e, c, h, x, j, y, z, s, k int64
	_ = v
	if guarded && uint64(l2+16) >= m.MaxMem || !guarded && uint64(l2+16)|(m.MemSize.Load()-uint64(l2+16+4)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int32)(unsafe.Add(b, uint64(l2+16)))
	r = l1 + 80
	m.StepsLeft = a - 1
	Fn1488(m, r)
	b = m.M
	a = m.StepsLeft
	n = -22
	g = l1 + 136
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(b, uint64(g)))
	if d == 0 {
		i = n
		goto a
	}
	if guarded && uint64(d+32) >= m.MaxMem || !guarded && uint64(d+32)|(m.MemSize.Load()-uint64(d+32+4)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int32)(unsafe.Add(b, uint64(d+32)))
	if l != t {
		goto b
	}
	c = d
	h = g
c:
	if guarded && uint64(c+24) >= m.MaxMem || !guarded && uint64(c+24)|(m.MemSize.Load()-uint64(c+24+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(b, uint64(c+24)))
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(h))) = x
	j = c + 48
	if !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(b, uint64(j)))
	if !guarded && uint64(c+56)|(m.MemSize.Load()-uint64(c+56+4)) >= 1<<48 {
		panic(oob{})
	}
	z = int64(*(*uint32)(unsafe.Add(b, uint64(c+56))))
	m.StepsLeft = a - 1
	Fn3483(m, y-z)
	b = m.M
	a = m.StepsLeft
	if !guarded && uint64(c+88)|(m.MemSize.Load()-uint64(c+88+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(c+88))) = 0
	s = 0
	*(*int64)(unsafe.Add(b, uint64(j))) = s
	o = 1
	m.StepsLeft = a - 1
	v = Fn1394(m, c, 3, o, s)
	b = m.M
	a = m.StepsLeft
	k = c + 92
	if !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+4)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int32)(unsafe.Add(b, uint64(k)))
	p = w - o
	*(*int32)(unsafe.Add(b, uint64(k))) = p
	q = 0
	if p != 0 {
		i = q
		goto a
	}
	m.StepsLeft = a - 1
	Fn3483(m, c)
	b = m.M
	a = m.StepsLeft
	i = q
a:
	m.StepsLeft = a - 1
	Fn1491(m, r)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return i
b:
	f = d
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if guarded && uint64(f+24) >= m.MaxMem || !guarded && uint64(f+24)|(m.MemSize.Load()-uint64(f+24+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(b, uint64(f+24)))
	if e == 0 {
		i = n
		goto a
	}
	if guarded && uint64(e+32) >= m.MaxMem || !guarded && uint64(e+32)|(m.MemSize.Load()-uint64(e+32+4)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int32)(unsafe.Add(b, uint64(e+32)))
	if u != l {
		f = e
		goto d
	}
	c = e
	h = f + 24
	goto c
}
func Fn6999(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	b = l1 + 80
	m.StepsLeft = a - 1
	Fn1488(m, b)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn6978(m, l1)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1491(m, b)
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn7010(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+172) >= m.MaxMem || !guarded && uint64(l0+172)|(m.MemSize.Load()-uint64(l0+172+4)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, uint64(l0+172)))
	return a
}
func Fn7011(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+168) >= m.MaxMem || !guarded && uint64(l0+168)|(m.MemSize.Load()-uint64(l0+168+4)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, uint64(l0+168)))
	return a
}
func Fn7013(m *base.Module, l0 int64, l1 int64) {
	a := m.M
	if guarded && uint64(l0+8) >= m.MaxMem || !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+8))) = l1
	return
}
func Fn7050(m *base.Module, l0 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, q, r, s, B, o, p, c, g, t, e, d, C, u int64
	var v, D, f, h, E, w, i, x, y, j, z int64
	var F, G, H, I, J, A, K, L, N, O, P int32
	_, _, _ = B, K, O
	if guarded && uint64(l0+104) >= m.MaxMem || !guarded && uint64(l0+104)|(m.MemSize.Load()-uint64(l0+104+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, uint64(l0+104)))
	if guarded && uint64(k+912) >= m.MaxMem || !guarded && uint64(k+912)|(m.MemSize.Load()-uint64(k+912+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, uint64(k+912)))
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, uint64(l)))
	if guarded && uint64(n+137) >= m.MaxMem || !guarded && uint64(n+137)|(m.MemSize.Load()-uint64(n+137+1)) >= 1<<48 {
		panic(oob{})
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint64(n+137))))
	if F&16 != 0 {
		goto b
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint64(l0))))
	if G&8 == 0 {
		goto a
	}
	q = l0 + 128
	m.StepsLeft = b - 1
	Fn1532(m, q)
	a = m.M
	b = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint64(l0)))
	s = q
	A = H & -9
c:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0))) = A
	B = 0
	if !guarded && uint64(l0+128)|(m.MemSize.Load()-uint64(l0+128+2)) >= 1<<48 {
		panic(oob{})
	}
	K = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(l0+128)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[53]) {
		panic(oob{})
	}
	L = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[54]))))
	if L != 0 {
		goto d
	}
a:
	o = l0 + 120
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, uint64(o)))
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(p))) = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[261]) {
		panic(oob{})
	}
	N = *(*int32)(unsafe.Add(a, _consts[262]))
	if N != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
b:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint64(l0))))
	if I&8 != 0 {
		goto a
	}
	r = l0 + 128
	m.StepsLeft = b - 1
	Fn1532(m, r)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint64(l0)))
	s = r
	A = J | 8
	goto c
d:
	m.StepsLeft = b - 1
	Fn227(m, s)
	a = m.M
	b = m.StepsLeft
	goto a
e:
	c = *(*int64)(unsafe.Add(a, uint64(o)))
	g = int64(uint64(l0*7046029254386353131)>>55) & 496
	t = g + 12058424
	m.StepsLeft = b - 1
	Fn1532(m, t)
	a = m.M
	b = m.StepsLeft
	e = g + 12058416
	d = c + 16
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	C = *(*int64)(unsafe.Add(a, uint64(d)))
	if C != d {
		goto g
	}
h:
	u = 0
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, uint64(e)))
	if v != u {
		goto i
	}
	y = u
	j = e
j:
	z = 0
	if !guarded && uint64(c+32)|(m.MemSize.Load()-uint64(c+32+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+32))) = z
	*(*int64)(unsafe.Add(a, uint64(c+24))) = z
	*(*int64)(unsafe.Add(a, uint64(c+16))) = y
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(j))) = d
	m.StepsLeft = b - 1
	Fn16372(m, d, e)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(g+12058424)|(m.MemSize.Load()-uint64(g+12058424+2)) >= 1<<48 {
		panic(oob{})
	}
	O = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(g+12058424)), 65535, base.Ui32(int32(1))))
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[54]))))
	if P != 0 {
		goto k
	}
l:
	goto f
g:
	m.StepsLeft = b - 1
	Fn16373(m, d, e)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(d))) = d
	goto h
i:
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	D = *(*int64)(unsafe.Add(a, uint64(c)))
	f = v
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = 16
	if guarded && uint64(f-h) >= m.MaxMem || !guarded && uint64(f-h)|(m.MemSize.Load()-uint64(f-h+8)) >= 1<<48 {
		panic(oob{})
	}
	E = *(*int64)(unsafe.Add(a, uint64(f-h)))
	if uint64(D) < uint64(E) {
		goto n
	}
	w = 8
o:
	i = f + w
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, uint64(i)))
	if x != 0 {
		f = x
		goto m
	}
	y = f
	j = i
	goto j
n:
	w = h
	goto o
k:
	m.StepsLeft = b - 1
	Fn227(m, t)
	a = m.M
	b = m.StepsLeft
	goto l
}
func Fn7069(m *base.Module, l0 int64) {
	a := m.M
	if guarded && uint64(l0+32) >= m.MaxMem || !guarded && uint64(l0+32)|(m.MemSize.Load()-uint64(l0+32+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+32))) = 449152
	return
}
func Fn7075(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, p, q, e, n, r, s, t, u, v int32
	var w, b, f, d, g, h, i, j, k, x, o, y int64
	l = 0
	w = m.G0
	b = w - 160
	m.G0 = b
	if guarded && uint64(l1+40) >= m.MaxMem || !guarded && uint64(l1+40)|(m.MemSize.Load()-uint64(l1+40+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(a, uint64(l1+40)))
	if guarded && uint64(f+912) >= m.MaxMem || !guarded && uint64(f+912)|(m.MemSize.Load()-uint64(f+912+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(a, uint64(f+912)))
	base.MemoryFill64(m, b, l, int64(144))
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(a, uint64(d)))
	if guarded && uint64(g+135) >= m.MaxMem || !guarded && uint64(g+135)|(m.MemSize.Load()-uint64(g+135+1)) >= 1<<48 {
		panic(oob{})
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint64(g+135))))
	if p&16 == l {
		h = m.G1
		if guarded && uint64(h+1584) >= m.MaxMem || !guarded && uint64(h+1584)|(m.MemSize.Load()-uint64(h+1584+8)) >= 1<<48 {
			panic(oob{})
		}
		i = *(*int64)(unsafe.Add(a, uint64(h+1584)))
		if guarded && uint64(i+12) >= m.MaxMem || !guarded && uint64(i+12)|(m.MemSize.Load()-uint64(i+12+2)) >= 1<<48 {
			panic(oob{})
		}
		q = int32(*(*uint16)(unsafe.Add(a, uint64(i+12))))
		e = l3 & (q ^ -1)
	} else {
		e = l3
	}
	n = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+160)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b)+156)) = n
	*(*int32)(unsafe.Add(a, uint64(b)+148)) = n
	*(*int32)(unsafe.Add(a, uint64(b)+144)) = e
	j = m.G1
	if guarded && uint64(j+1584) >= m.MaxMem || !guarded && uint64(j+1584)|(m.MemSize.Load()-uint64(j+1584+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, uint64(j+1584)))
	if guarded && uint64(k+12) >= m.MaxMem || !guarded && uint64(k+12)|(m.MemSize.Load()-uint64(k+12+4)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int32)(unsafe.Add(a, uint64(k+12)))
	*(*int32)(unsafe.Add(a, uint64(b)+32)) = 16
	s = 2
	*(*uint8)(unsafe.Add(a, uint64(b)+24)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint64(b)+8)) = 8
	*(*int32)(unsafe.Add(a, uint64(b)+152)) = r
	if guarded && uint64(l2+36) >= m.MaxMem || !guarded && uint64(l2+36)|(m.MemSize.Load()-uint64(l2+36+4)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int32)(unsafe.Add(a, uint64(l2+36)))
	*(*int32)(unsafe.Add(a, uint64(b)+48)) = t + 1
	if !guarded && uint64(l2+40)|(m.MemSize.Load()-uint64(l2+40+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, uint64(l2+40)))
	*(*int64)(unsafe.Add(a, uint64(b)+56)) = x
	*(*int64)(unsafe.Add(a, uint64(b)+40)) = b + 144
	if e&61440 != 16384 {
	} else {
		if !guarded && m.MemSize.Load() < uint64(_consts[263]) {
			panic(oob{})
		}
		u = int32(*(*uint8)(unsafe.Add(a, _consts[264])))
		if u != 0 {
		} else {
			v = 1
			*(*uint8)(unsafe.Add(a, _consts[264])) = uint8(v)
			o = 0
			m.StepsLeft = c - 1
			Fn427(m, 448827, 1071, o, o)
			a = m.M
			c = m.StepsLeft
		}
	}
	m.StepsLeft = c - 1
	y = Fn7078(m, l0, d, b, l1, l2, e)
	a = m.M
	c = m.StepsLeft
	m.G0 = b + 160
	m.StepsLeft = c
	return base.I32_wrap_i64(y)
}
func Fn7150(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, p, s, t, u, v, g, o, w, x, y, z, A, B, C, D int32
	var E int32
	var f, h, d, i, e, c, j, k, l, F, G, H, I, J, K, L int64
	var q, N, O, P, r, Q, R int64
	_, _, _, _ = w, z, K, P
	n = 0
	f = l0 + 40
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(f)))
	d = 912
	if guarded && uint64(h+d) >= m.MaxMem || !guarded && uint64(h+d)|(m.MemSize.Load()-uint64(h+d+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(a, uint64(h+d)))
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, uint64(i)))
	c = l0 + 736
	m.StepsLeft = b - 1
	Fn1532(m, c)
	a = m.M
	b = m.StepsLeft
	p = 1
	j = *(*int64)(unsafe.Add(a, uint64(f)))
	if guarded && uint64(j+d) >= m.MaxMem || !guarded && uint64(j+d)|(m.MemSize.Load()-uint64(j+d+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, uint64(j+d)))
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, uint64(k)))
	if guarded && uint64(l+132) >= m.MaxMem || !guarded && uint64(l+132)|(m.MemSize.Load()-uint64(l+132+1)) >= 1<<48 {
		panic(oob{})
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint64(l+132))))
	if s&64 == n {
		g = p
		o = n
		goto b
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	t = int32(*(*int16)(unsafe.Add(a, uint64(l0))))
	if -28673 < t {
		g = p
		o = n
		goto b
	}
	if !guarded && uint64(l0+80)|(m.MemSize.Load()-uint64(l0+80+8)) >= 1<<48 {
		panic(oob{})
	}
	F = *(*int64)(unsafe.Add(a, uint64(l0+80)))
	if guarded && uint64(l1+8) >= m.MaxMem || !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l1+8))) = F
	if !guarded && uint64(l0+96)|(m.MemSize.Load()-uint64(l0+96+8)) >= 1<<48 {
		panic(oob{})
	}
	G = *(*int64)(unsafe.Add(a, uint64(l0+96)))
	if !guarded && uint64(l1+32)|(m.MemSize.Load()-uint64(l1+32+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l1+32))) = G
	if !guarded && uint64(l0+116)|(m.MemSize.Load()-uint64(l0+116+4)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int32)(unsafe.Add(a, uint64(l0+116)))
	if !guarded && uint64(l1+52)|(m.MemSize.Load()-uint64(l1+52+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1+52))) = u
	H = *(*int64)(unsafe.Add(a, uint64(l0+104)))
	*(*int64)(unsafe.Add(a, uint64(l1+40))) = H
	if !guarded && uint64(l0+120)|(m.MemSize.Load()-uint64(l0+120+4)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int32)(unsafe.Add(a, uint64(l0+120)))
	if !guarded && uint64(l1+56)|(m.MemSize.Load()-uint64(l1+56+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1+56))) = v & 2147483647
	g = 0
	o = 704
b:
	if l4 != 0 {
		goto e
	}
f:
	if !guarded && uint64(l0+704)|(m.MemSize.Load()-uint64(l0+704+8)) >= 1<<48 {
		panic(oob{})
	}
	J = *(*int64)(unsafe.Add(a, uint64(l0+704)))
	if J&4 == 0 {
		goto g
	}
h:
	K = 0
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+2)) >= 1<<48 {
		panic(oob{})
	}
	w = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(c)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[53]) {
		panic(oob{})
	}
	x = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[54]))))
	if x != 0 {
		goto i
	}
c:
	m.StepsLeft = b
	return
g:
	L = *(*int64)(unsafe.Add(a, uint64(l0+96)))
	y = *(*int32)(unsafe.Add(a, uint64(l0+116)))
	m.StepsLeft = b - 1
	Fn7148(m, l0, l1, l2, l3, o, 0)
	a = m.M
	b = m.StepsLeft
	q = l0 + 80
	N = *(*int64)(unsafe.Add(a, uint64(q)))
	if g != 0 {
		goto j
	}
k:
	P = 0
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+2)) >= 1<<48 {
		panic(oob{})
	}
	z = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(c)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[53]) {
		panic(oob{})
	}
	A = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[54]))))
	if A != 0 {
		goto l
	}
m:
	if g == 0 {
		goto a
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	B = int32(*(*int16)(unsafe.Add(a, uint64(l0))))
	if -28673 < B {
		goto a
	}
	if guarded && uint64(l1+8) >= m.MaxMem || !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if r == N {
		goto n
	}
	m.StepsLeft = b - 1
	Fn2859(m, l0, r)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(e+136) >= m.MaxMem || !guarded && uint64(e+136)|(m.MemSize.Load()-uint64(e+136+1)) >= 1<<48 {
		panic(oob{})
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint64(e+136))))
	if E&2 != 0 {
		goto a
	}
d:
	R = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	m.StepsLeft = b - 1
	Fn2858(m, R)
	a = m.M
	b = m.StepsLeft
a:
	goto c
e:
	if !guarded && uint64(l0+608)|(m.MemSize.Load()-uint64(l0+608+8)) >= 1<<48 {
		panic(oob{})
	}
	I = *(*int64)(unsafe.Add(a, uint64(l0+608)))
	if uint64(l4) < uint64(I) {
		goto h
	}
	goto f
i:
	m.StepsLeft = b - 1
	Fn227(m, c)
	a = m.M
	b = m.StepsLeft
	goto c
j:
	if guarded && uint64(l1+8) >= m.MaxMem || !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	O = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	*(*int64)(unsafe.Add(a, uint64(q))) = O
	goto k
l:
	m.StepsLeft = b - 1
	Fn227(m, c)
	a = m.M
	b = m.StepsLeft
	goto m
n:
	if guarded && uint64(e+136) >= m.MaxMem || !guarded && uint64(e+136)|(m.MemSize.Load()-uint64(e+136+1)) >= 1<<48 {
		panic(oob{})
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint64(e+136))))
	if C&1 == 0 {
		goto a
	}
	if !guarded && uint64(l1+32)|(m.MemSize.Load()-uint64(l1+32+8)) >= 1<<48 {
		panic(oob{})
	}
	Q = *(*int64)(unsafe.Add(a, uint64(l1+32)))
	if L != Q {
		goto d
	}
	if !guarded && uint64(l1+52)|(m.MemSize.Load()-uint64(l1+52+4)) >= 1<<48 {
		panic(oob{})
	}
	D = *(*int32)(unsafe.Add(a, uint64(l1+52)))
	if y != D {
		goto d
	}
	goto a
	goto a
}
func Fn7154(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.M
	var b, c int64
	if guarded && uint64(l0+544) >= m.MaxMem || !guarded && uint64(l0+544)|(m.MemSize.Load()-uint64(l0+544+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l0+544)))
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, uint64(l1)))
	return base.B2i32(b == c)
}
func Fn7158(m *base.Module, l0 int64, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, d, c, e int64
	if l1 != 0 {
		b = l0 + 712
		d = 0
		c = m.G1
		if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
			panic(oob{})
		}
		e = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(m.M, uint64(b))), base.Ui64(c), base.Ui64(d)))
		if e != c {
			m.StepsLeft = a - 1
			Fn1492(m, b)
			a = m.StepsLeft
		} else {
		}
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn7188(m *base.Module, l0 int64, l1 int64) int32 {
	return -107
}
func Fn7190(m *base.Module, l0 int64) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, b, c, f, g, h int64
	var i int32
	e = 0
	i = 0
	base.MemoryFill64(m, l0, i, int64(544))
	b = l0 + 496
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b))) = b
	if !guarded && uint64(l0+504)|(m.MemSize.Load()-uint64(l0+504+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+504))) = b
	c = l0 + 216
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c))) = c
	*(*int64)(unsafe.Add(a, uint64(l0+224))) = c
	f = l0 + 264
	*(*int64)(unsafe.Add(a, uint64(f))) = f
	*(*int64)(unsafe.Add(a, uint64(l0+272))) = f
	g = l0 + 232
	*(*int64)(unsafe.Add(a, uint64(g))) = g
	*(*int64)(unsafe.Add(a, uint64(l0+240))) = g
	*(*int64)(unsafe.Add(a, uint64(l0+360))) = e
	*(*int64)(unsafe.Add(a, uint64(l0+352))) = 141733920768
	h = l0 + 248
	*(*int64)(unsafe.Add(a, uint64(h))) = h
	*(*int64)(unsafe.Add(a, uint64(l0+256))) = h
	m.StepsLeft = d - 1
	Fn1507(m, l0+464)
	a = m.M
	d = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(l0+416))) = e
	*(*int64)(unsafe.Add(a, uint64(l0+408))) = e
	*(*int32)(unsafe.Add(a, uint64(l0+460))) = i
	m.StepsLeft = d
	return
}
func Fn7200(m *base.Module, l0 int64) int32 {
	a := m.M
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0))) = 453872
	return 0
}
func Fn7202(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn4037(m, l0, 3359)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn7230(m *base.Module, l0 int64) {
	var h uint32
	b := m.StepsLeft
	c := m.M
	var a, d, e int64
	var i, j, f, g int32
	if guarded && uint64(l0+32) >= m.MaxMem || !guarded && uint64(l0+32)|(m.MemSize.Load()-uint64(l0+32+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(c, uint64(l0+32)))
	if guarded && uint64(a+40) >= m.MaxMem || !guarded && uint64(a+40)|(m.MemSize.Load()-uint64(a+40+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(a+40)))
	if guarded && uint64(d+120) >= m.MaxMem || !guarded && uint64(d+120)|(m.MemSize.Load()-uint64(d+120+1)) >= 1<<48 {
		panic(oob{})
	}
	i = int32(*(*uint8)(unsafe.Add(c, uint64(d+120))))
	if i&1 == 0 {
		e = a + 576
		if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+4)) >= 1<<48 {
			panic(oob{})
		}
		j = *(*int32)(unsafe.Add(c, uint64(e)))
		f = j
		for {
			h++
			if h&16383 == 0 {
				base.SpinRelax()
			}
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			g = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(c, uint64(e))), base.Ui32(f), base.Ui32(f|32)))
			if f != g {
				f = g
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn7238(m *base.Module, l0 int64) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, b, c, f, g, h int64
	var i int32
	e = 0
	i = 0
	base.MemoryFill64(m, l0+32, i, int64(544))
	b = l0 + 528
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b))) = b
	if !guarded && uint64(l0+536)|(m.MemSize.Load()-uint64(l0+536+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+536))) = b
	c = l0 + 248
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c))) = c
	*(*int64)(unsafe.Add(a, uint64(l0+256))) = c
	f = l0 + 296
	*(*int64)(unsafe.Add(a, uint64(f))) = f
	*(*int64)(unsafe.Add(a, uint64(l0+304))) = f
	g = l0 + 264
	*(*int64)(unsafe.Add(a, uint64(g))) = g
	*(*int64)(unsafe.Add(a, uint64(l0+272))) = g
	*(*int64)(unsafe.Add(a, uint64(l0+392))) = e
	*(*int64)(unsafe.Add(a, uint64(l0+384))) = 141733920768
	h = l0 + 280
	*(*int64)(unsafe.Add(a, uint64(h))) = h
	*(*int64)(unsafe.Add(a, uint64(l0+288))) = h
	m.StepsLeft = d - 1
	Fn1507(m, l0+496)
	a = m.M
	d = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(l0+448))) = e
	*(*int64)(unsafe.Add(a, uint64(l0+440))) = e
	*(*int32)(unsafe.Add(a, uint64(l0+492))) = i
	m.StepsLeft = d
	return
}
func Fn7239(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var j, q, r, s, f, t, h, d, k int32
	var e, l, b, i, n, g, o, u, p, v int64
	_ = q
	j = 0
	if guarded && uint64(l2+48) >= m.MaxMem || !guarded && uint64(l2+48)|(m.MemSize.Load()-uint64(l2+48+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(c, uint64(l2+48)))
	if e == 0 {
		goto c
	}
	if guarded && uint64(e+552) >= m.MaxMem || !guarded && uint64(e+552)|(m.MemSize.Load()-uint64(e+552+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(c, uint64(e+552)))
	q = base.B2i32(b == 0)
	if b == 0 {
		goto b
	}
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+4)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int32)(unsafe.Add(c, uint64(b)))
	if r == 0 {
		goto b
	}
	i = b + 8
d:
	m.StepsLeft = a - 1
	n = Fn7290(m, e)
	c = m.M
	a = m.StepsLeft
	if n == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	s = Fn7243(m, n, l3, j)
	c = m.M
	a = m.StepsLeft
	f = s
f:
	if b == 0 {
		d = f
		goto a
	}
	if f <= 0 {
		d = f
		goto a
	}
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+4)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int32)(unsafe.Add(c, uint64(b)))
	if t == 0 {
		d = f
		goto a
	}
	if guarded {
		if uint64(i+8) >= m.MaxMem {
			panic(oob{})
		}
	}
	g = i + 8
	o = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(c, uint64(g)))
	m.StepsLeft = a - 1
	h = Fn7243(m, u, l3, j)
	c = m.M
	a = m.StepsLeft
	if h <= 0 {
		d = h
		goto a
	}
	p = o + 1
	v = int64(*(*uint32)(unsafe.Add(c, uint64(b))))
	if uint64(p) < uint64(v) {
		g = g + 16
		o = p
		goto g
	}
	d = h
a:
	k = d
h:
	m.StepsLeft = a
	return k
c:
	if l3&256 != 0 {
		d = -10
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn427(m, 454784, 139, l, l)
	c = m.M
	a = m.StepsLeft
	k = -10
	goto h
b:
	i = 0
	goto d
e:
	f = 1
	goto f
}
func Fn7241(m *base.Module, l0 int64, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var j, q, r, s, f, t, h, d, k int32
	var e, l, b, i, n, g, o, u, p, v int64
	_ = q
	j = 1
	if guarded && uint64(l0+48) >= m.MaxMem || !guarded && uint64(l0+48)|(m.MemSize.Load()-uint64(l0+48+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(c, uint64(l0+48)))
	if e == 0 {
		goto c
	}
	if guarded && uint64(e+552) >= m.MaxMem || !guarded && uint64(e+552)|(m.MemSize.Load()-uint64(e+552+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(c, uint64(e+552)))
	q = base.B2i32(b == 0)
	if b == 0 {
		goto b
	}
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+4)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int32)(unsafe.Add(c, uint64(b)))
	if r == 0 {
		goto b
	}
	i = b + 8
d:
	m.StepsLeft = a - 1
	n = Fn7290(m, e)
	c = m.M
	a = m.StepsLeft
	if n == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	s = Fn7243(m, n, l1, j)
	c = m.M
	a = m.StepsLeft
	f = s
f:
	if b == 0 {
		d = f
		goto a
	}
	if f <= 0 {
		d = f
		goto a
	}
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+4)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int32)(unsafe.Add(c, uint64(b)))
	if t == 0 {
		d = f
		goto a
	}
	if guarded {
		if uint64(i+8) >= m.MaxMem {
			panic(oob{})
		}
	}
	g = i + 8
	o = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(c, uint64(g)))
	m.StepsLeft = a - 1
	h = Fn7243(m, u, l1, j)
	c = m.M
	a = m.StepsLeft
	if h <= 0 {
		d = h
		goto a
	}
	p = o + 1
	v = int64(*(*uint32)(unsafe.Add(c, uint64(b))))
	if uint64(p) < uint64(v) {
		g = g + 16
		o = p
		goto g
	}
	d = h
a:
	k = d
h:
	m.StepsLeft = a
	return k
c:
	if l1&256 != 0 {
		d = -10
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn427(m, 454784, 139, l, l)
	c = m.M
	a = m.StepsLeft
	k = -10
	goto h
b:
	i = 0
	goto d
e:
	f = 1
	goto f
}
func Fn7290(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+544) >= m.MaxMem || !guarded && uint64(l0+544)|(m.MemSize.Load()-uint64(l0+544+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+544)))
	return a
}
func Fn7296(m *base.Module, l0 int64, l1 int64) {
	a := m.M
	if guarded && uint64(l0-32) >= m.MaxMem || !guarded && uint64(l0-32)|(m.MemSize.Load()-uint64(l0-32+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0-32))) = l1
	return
}
func Fn7297(m *base.Module, l0 int64) {
	var a int64
	_ = a
	if guarded && uint64(l0+120) >= m.MaxMem || !guarded && uint64(l0+120)|(m.MemSize.Load()-uint64(l0+120+8)) >= 1<<48 {
		panic(oob{})
	}
	a = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(m.M, uint64(l0+120))), base.Ui64(int64(4))))
	return
}
func Fn7301(m *base.Module, l0 int64) {
	var a int64
	_ = a
	if guarded && uint64(l0+120) >= m.MaxMem || !guarded && uint64(l0+120)|(m.MemSize.Load()-uint64(l0+120+8)) >= 1<<48 {
		panic(oob{})
	}
	a = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(m.M, uint64(l0+120))), base.Ui64(int64(2))))
	return
}
func Fn7302(m *base.Module, l0 int64) {
	var a int64
	_ = a
	if guarded && uint64(l0+120) >= m.MaxMem || !guarded && uint64(l0+120)|(m.MemSize.Load()-uint64(l0+120+8)) >= 1<<48 {
		panic(oob{})
	}
	a = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(m.M, uint64(l0+120))), base.Ui64(int64(8))))
	return
}
func Fn7304(m *base.Module, l0 int64) {
	var a int64
	_ = a
	if guarded && uint64(l0+120) >= m.MaxMem || !guarded && uint64(l0+120)|(m.MemSize.Load()-uint64(l0+120+8)) >= 1<<48 {
		panic(oob{})
	}
	a = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(m.M, uint64(l0+120))), base.Ui64(int64(1))))
	return
}
func Fn7305(m *base.Module, l0 int64) {
	var a, b int64
	_ = b
	a = 8
	if guarded && uint64(l0-a) >= m.MaxMem || !guarded && uint64(l0-a)|(m.MemSize.Load()-uint64(l0-a+8)) >= 1<<48 {
		panic(oob{})
	}
	b = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(m.M, uint64(l0-a))), base.Ui64(a)))
	return
}
func Fn7306(m *base.Module, l0 int64) int64 {
	b := m.M
	var a, c int64
	if guarded && uint64(l0+48) >= m.MaxMem || !guarded && uint64(l0+48)|(m.MemSize.Load()-uint64(l0+48+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+48)))
	if guarded && uint64(a-24) >= m.MaxMem || !guarded && uint64(a-24)|(m.MemSize.Load()-uint64(a-24+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(a-24)))
	return c
}
func Fn7340(m *base.Module, l0 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, u, h, q, v, c, i, d, k, e, r, l, f, w, j, n int64
	var o, x, p, y int64
	var z, A, s, B, t int32
	if guarded && uint64(l0+48) >= m.MaxMem || !guarded && uint64(l0+48)|(m.MemSize.Load()-uint64(l0+48+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if g == 0 {
		h = 0
	} else {
		if guarded && uint64(g+544) >= m.MaxMem || !guarded && uint64(g+544)|(m.MemSize.Load()-uint64(g+544+8)) >= 1<<48 {
			panic(oob{})
		}
		u = *(*int64)(unsafe.Add(a, uint64(g+544)))
		h = u
	}
	q = 0
	v = m.G0
	c = v - 32
	m.G0 = c
	i = 48
	d = *(*int64)(unsafe.Add(a, uint64(l0+i)))
	if guarded && uint64(h+i) >= m.MaxMem || !guarded && uint64(h+i)|(m.MemSize.Load()-uint64(h+i+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, uint64(h+i)))
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+29)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+21)) = q
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = q
	e = 72
	if guarded && uint64(d+e) >= m.MaxMem || !guarded && uint64(d+e)|(m.MemSize.Load()-uint64(d+e+4)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int32)(unsafe.Add(a, uint64(d+e)))
	if guarded && uint64(k+e) >= m.MaxMem || !guarded && uint64(k+e)|(m.MemSize.Load()-uint64(k+e+4)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int32)(unsafe.Add(a, uint64(k+e)))
	*(*int32)(unsafe.Add(a, uint64(c))) = z - A
	m.StepsLeft = b - 1
	s = Fn16433(m, c+16, 13, 461449, c)
	a = m.M
	b = m.StepsLeft
	if 13 <= uint32(s) {
		r = 0
		m.StepsLeft = b - 1
		Fn427(m, 461428, 992, r, r)
		a = m.M
		b = m.StepsLeft
		t = -5
	} else {
		if guarded && uint64(d+40) >= m.MaxMem || !guarded && uint64(d+40)|(m.MemSize.Load()-uint64(d+40+8)) >= 1<<48 {
			panic(oob{})
		}
		l = *(*int64)(unsafe.Add(a, uint64(d+40)))
		if guarded && uint64(l+912) >= m.MaxMem || !guarded && uint64(l+912)|(m.MemSize.Load()-uint64(l+912+8)) >= 1<<48 {
			panic(oob{})
		}
		f = *(*int64)(unsafe.Add(a, uint64(l+912)))
		m.StepsLeft = b - 1
		w = Fn7280(m, l0)
		a = m.M
		b = m.StepsLeft
		j = 16
		if guarded && uint64(f+j) >= m.MaxMem || !guarded && uint64(f+j)|(m.MemSize.Load()-uint64(f+j+8)) >= 1<<48 {
			panic(oob{})
		}
		n = *(*int64)(unsafe.Add(a, uint64(f+j)))
		if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+8)) >= 1<<48 {
			panic(oob{})
		}
		o = *(*int64)(unsafe.Add(a, uint64(n)))
		if guarded && uint64(o+24) >= m.MaxMem || !guarded && uint64(o+24)|(m.MemSize.Load()-uint64(o+24+8)) >= 1<<48 {
			panic(oob{})
		}
		x = *(*int64)(unsafe.Add(a, uint64(o+24)))
		if !guarded && uint64(f+109)|(m.MemSize.Load()-uint64(f+109+1)) >= 1<<48 {
			panic(oob{})
		}
		p = int64(*(*uint8)(unsafe.Add(a, uint64(f+109))))
		if guarded && uint64(p<<3+460432) >= m.MaxMem || !guarded && uint64(p<<3+460432)|(m.MemSize.Load()-uint64(p<<3+460432+8)) >= 1<<48 {
			panic(oob{})
		}
		y = *(*int64)(unsafe.Add(a, uint64(p<<3+460432)))
		m.StepsLeft = b - 1
		B = Fn4653(m, x, w, y, c+j, base.I64_extend_i32_u(s), 0)
		a = m.M
		b = m.StepsLeft
		t = B
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return t
}
func Fn7345(m *base.Module, l0 int64, l1 int64) int32 {
	b := m.M
	var a int64
	if guarded && uint64(l0+536) >= m.MaxMem || !guarded && uint64(l0+536)|(m.MemSize.Load()-uint64(l0+536+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+536)))
	return base.B2i32(a == l1)
}
func Fn7348(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.M
	if guarded && uint64(l0+536) >= m.MaxMem || !guarded && uint64(l0+536)|(m.MemSize.Load()-uint64(l0+536+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+536))) = l1
	return 0
}
func Fn7350(m *base.Module, l0 int64, l1 int32, l2 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, o, c, d, j, k, g, h, p, q, r, s, l, n, t, i int64
	var e int64
	var u int32
	f = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(c)+8)) = f
	*(*int64)(unsafe.Add(b, uint64(c))) = f
	m.StepsLeft = a - 1
	d = Fn7291(m, l0, c)
	b = m.M
	a = m.StepsLeft
	if d == f {
		j = -10
		if l2 != 0 {
			e = j
		} else {
			k = 0
			m.StepsLeft = a - 1
			Fn427(m, 461428, 461, k, k)
			b = m.M
			a = m.StepsLeft
			e = j
		}
	} else {
		if guarded && uint64(d+40) >= m.MaxMem || !guarded && uint64(d+40)|(m.MemSize.Load()-uint64(d+40+8)) >= 1<<48 {
			panic(oob{})
		}
		g = *(*int64)(unsafe.Add(b, uint64(d+40)))
		if guarded && uint64(g+122) >= m.MaxMem || !guarded && uint64(g+122)|(m.MemSize.Load()-uint64(g+122+1)) >= 1<<48 {
			panic(oob{})
		}
		u = int32(*(*uint8)(unsafe.Add(b, uint64(g+122))))
		if u&1 == 0 {
			e = f
		} else {
			if l2 != 0 {
				h = *(*int64)(unsafe.Add(b, uint64(c)))
				if guarded && uint64(h+24) >= m.MaxMem || !guarded && uint64(h+24)|(m.MemSize.Load()-uint64(h+24+8)) >= 1<<48 {
					panic(oob{})
				}
				p = *(*int64)(unsafe.Add(b, uint64(h+24)))
				if p != 2233136 {
					e = -10
				} else {
					m.StepsLeft = a - 1
					q = Fn5365(m, d, l1)
					b = m.M
					a = m.StepsLeft
					e = q
				}
			} else {
				if guarded && uint64(l0+40) >= m.MaxMem || !guarded && uint64(l0+40)|(m.MemSize.Load()-uint64(l0+40+8)) >= 1<<48 {
					panic(oob{})
				}
				r = *(*int64)(unsafe.Add(b, uint64(l0+40)))
				m.StepsLeft = a - 1
				s = Fn7270(m, r)
				b = m.M
				a = m.StepsLeft
				if l1 == 16384 {
					l = 461686
				} else {
					l = 461711
				}
				if l1 == 32768 {
					n = 461662
				} else {
					n = l
				}
				m.StepsLeft = a - 1
				t = Fn7332(m, c, n, 1)
				b = m.M
				a = m.StepsLeft
				i = m.G1
				if guarded && uint64(i+1512) >= m.MaxMem || !guarded && uint64(i+1512)|(m.MemSize.Load()-uint64(i+1512+8)) >= 1<<48 {
					panic(oob{})
				}
				*(*int64)(unsafe.Add(b, uint64(i+1512))) = s
				e = t
			}
		}
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return e
}
func Fn7360(m *base.Module, l0 int64, l1 int64) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var o, b, H, d, i, g, y, p, q, r, I, s, z, A, j, B int64
	var J, k, c, f, C, x, l, t, h, K, n, u, L, v, D, N int64
	var w, E, O, P, Q, F, R, G, S, T int64
	var U, V, W, X, Y, Z, aa, ab, ac, ad int32
	_, _ = T, ac
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(o+32) >= m.MaxMem || !guarded && uint64(o+32)|(m.MemSize.Load()-uint64(o+32+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(o+32)))
	H = m.G0
	d = H - 48
	m.G0 = d
	if b == 0 {
		goto a
	}
	if guarded && uint64(b+552) >= m.MaxMem || !guarded && uint64(b+552)|(m.MemSize.Load()-uint64(b+552+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(a, uint64(b+552)))
	if i == 0 {
		goto a
	}
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+4)) >= 1<<48 {
		panic(oob{})
	}
	U = *(*int32)(unsafe.Add(a, uint64(i)))
	if U == 0 {
		goto a
	}
	g = i + 8
c:
	if guarded && uint64(b+544) >= m.MaxMem || !guarded && uint64(b+544)|(m.MemSize.Load()-uint64(b+544+8)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(a, uint64(b+544)))
	if y != 0 {
		goto d
	}
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(a, uint64(g)))
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+8)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int64)(unsafe.Add(a, uint64(s)))
	if !guarded && uint64(g+8)|(m.MemSize.Load()-uint64(g+8+8)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int64)(unsafe.Add(a, uint64(g+8)))
	if A != 0 {
		j = A
		B = z
		goto b
	}
	k = z
	c = 0
e:
	f = 24
	if guarded && uint64(k+f) >= m.MaxMem || !guarded && uint64(k+f)|(m.MemSize.Load()-uint64(k+f+8)) >= 1<<48 {
		panic(oob{})
	}
	C = *(*int64)(unsafe.Add(a, uint64(k+f)))
	x = b + 128
	m.StepsLeft = e - 1
	Fn1532(m, x)
	a = m.M
	e = m.StepsLeft
	l = c + 40
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+8)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(a, uint64(l)))
	h = 1136
	if guarded && uint64(t+h) >= m.MaxMem || !guarded && uint64(t+h)|(m.MemSize.Load()-uint64(t+h+8)) >= 1<<48 {
		panic(oob{})
	}
	K = *(*int64)(unsafe.Add(a, uint64(t+h)))
	if guarded && uint64(c+f) >= m.MaxMem || !guarded && uint64(c+f)|(m.MemSize.Load()-uint64(c+f+4)) >= 1<<48 {
		panic(oob{})
	}
	V = *(*int32)(unsafe.Add(a, uint64(c+f)))
	m.StepsLeft = e - 1
	W = Fn4921(m, C, K, V)
	a = m.M
	e = m.StepsLeft
	n = 28
	u = *(*int64)(unsafe.Add(a, uint64(l)))
	if guarded && uint64(u+h) >= m.MaxMem || !guarded && uint64(u+h)|(m.MemSize.Load()-uint64(u+h+8)) >= 1<<48 {
		panic(oob{})
	}
	L = *(*int64)(unsafe.Add(a, uint64(u+h)))
	X = *(*int32)(unsafe.Add(a, uint64(c+n)))
	m.StepsLeft = e - 1
	Y = Fn4922(m, C, L, X)
	a = m.M
	e = m.StepsLeft
	if guarded && uint64(b+n) >= m.MaxMem || !guarded && uint64(b+n)|(m.MemSize.Load()-uint64(b+n+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+n))) = Y
	if guarded && uint64(b+f) >= m.MaxMem || !guarded && uint64(b+f)|(m.MemSize.Load()-uint64(b+f+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+f))) = W
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+2)) >= 1<<48 {
		panic(oob{})
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint64(c))))
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(b))) = uint16(Z)
	v = 112
	if !guarded && uint64(c+v)|(m.MemSize.Load()-uint64(c+v+4)) >= 1<<48 {
		panic(oob{})
	}
	aa = *(*int32)(unsafe.Add(a, uint64(c+v)))
	D = 88
	N = *(*int64)(unsafe.Add(a, uint64(c+D)))
	*(*int64)(unsafe.Add(a, uint64(b+D))) = N
	*(*int32)(unsafe.Add(a, uint64(b+v))) = aa
	w = 116
	if !guarded && uint64(c+w)|(m.MemSize.Load()-uint64(c+w+4)) >= 1<<48 {
		panic(oob{})
	}
	ab = *(*int32)(unsafe.Add(a, uint64(c+w)))
	E = 96
	O = *(*int64)(unsafe.Add(a, uint64(c+E)))
	*(*int64)(unsafe.Add(a, uint64(b+E))) = O
	*(*int32)(unsafe.Add(a, uint64(b+w))) = ab
	P = *(*int64)(unsafe.Add(a, uint64(c+104)))
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+40)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+32)) = P
	if !guarded && uint64(c+120)|(m.MemSize.Load()-uint64(c+120+4)) >= 1<<48 {
		panic(oob{})
	}
	Q = int64(*(*uint32)(unsafe.Add(a, uint64(c+120))))
	F = Q & 2147483647
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+40)) = F
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = F
	R = *(*int64)(unsafe.Add(a, uint64(d)+32))
	*(*int64)(unsafe.Add(a, uint64(d))) = R
	m.StepsLeft = e - 1
	Fn4455(m, d+16, b, d)
	a = m.M
	e = m.StepsLeft
	G = 80
	S = *(*int64)(unsafe.Add(a, uint64(c+G)))
	*(*int64)(unsafe.Add(a, uint64(b+G))) = S
	T = 0
	ac = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(x)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[53]) {
		panic(oob{})
	}
	ad = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[54]))))
	if ad != 0 {
		goto f
	}
g:
	m.G0 = d + 48
	m.StepsLeft = e
	return
a:
	g = 0
	goto c
b:
	if guarded && uint64(j+48) >= m.MaxMem || !guarded && uint64(j+48)|(m.MemSize.Load()-uint64(j+48+8)) >= 1<<48 {
		panic(oob{})
	}
	J = *(*int64)(unsafe.Add(a, uint64(j+48)))
	k = B
	c = J
	goto e
d:
	if guarded && uint64(b+40) >= m.MaxMem || !guarded && uint64(b+40)|(m.MemSize.Load()-uint64(b+40+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, uint64(b+40)))
	if guarded && uint64(p+912) >= m.MaxMem || !guarded && uint64(p+912)|(m.MemSize.Load()-uint64(p+912+8)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(a, uint64(p+912)))
	if guarded && uint64(q+16) >= m.MaxMem || !guarded && uint64(q+16)|(m.MemSize.Load()-uint64(q+16+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(a, uint64(q+16)))
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+8)) >= 1<<48 {
		panic(oob{})
	}
	I = *(*int64)(unsafe.Add(a, uint64(r)))
	j = y
	B = I
	goto b
f:
	m.StepsLeft = e - 1
	Fn227(m, x)
	a = m.M
	e = m.StepsLeft
	goto g
}
func Fn7384(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn7385(m, l1, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn7386(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, i, n, o, q, r, s, t, p, j, k int32
	var u, c, v, w, d, e, f, x, h, g, y, z int64
	_, _ = r, x
	l = 40960
	i = 0
	u = m.G0
	c = u - 32
	m.G0 = c
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+24)) = 0
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint64(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint64(c)+8)) = i
	if guarded && uint64(l2+24) >= m.MaxMem || !guarded && uint64(l2+24)|(m.MemSize.Load()-uint64(l2+24+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, uint64(l2+24)))
	m.StepsLeft = b - 1
	n = Fn7426(m, v)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		k = n
	} else {
		m.StepsLeft = b - 1
		o = Fn7266(m, l2)
		a = m.M
		b = m.StepsLeft
		if o != 0 {
			k = o
		} else {
			if !guarded && uint64(l2+104)|(m.MemSize.Load()-uint64(l2+104+8)) >= 1<<48 {
				panic(oob{})
			}
			w = *(*int64)(unsafe.Add(a, uint64(l2+104)))
			m.StepsLeft = b - 1
			d = Fn7343(m, w, l, i)
			a = m.M
			b = m.StepsLeft
			if d == 0 {
				j = -12
			} else {
				e = d + 128
				m.StepsLeft = b - 1
				Fn1532(m, e)
				a = m.M
				b = m.StepsLeft
				f = d + 144
				if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+4)) >= 1<<48 {
					panic(oob{})
				}
				q = *(*int32)(unsafe.Add(a, uint64(f)))
				*(*int32)(unsafe.Add(a, uint64(f))) = q | 32768
				x = 0
				if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
					panic(oob{})
				}
				r = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(e)), 65535, base.Ui32(int32(1))))
				if !guarded && m.MemSize.Load() < uint64(_consts[53]) {
					panic(oob{})
				}
				s = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[54]))))
				if s != 0 {
					m.StepsLeft = b - 1
					Fn227(m, e)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				h = *(*int64)(unsafe.Add(a, uint64(l2+24)))
				g = 48
				if guarded && uint64(h+g) >= m.MaxMem || !guarded && uint64(h+g)|(m.MemSize.Load()-uint64(h+g+8)) >= 1<<48 {
					panic(oob{})
				}
				y = *(*int64)(unsafe.Add(a, uint64(h+g)))
				m.StepsLeft = b - 1
				Fn4448(m, l0, d, y, l)
				a = m.M
				b = m.StepsLeft
				if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+2)) >= 1<<48 {
					panic(oob{})
				}
				t = int32(*(*uint16)(unsafe.Add(a, uint64(d))))
				*(*uint16)(unsafe.Add(a, uint64(c)+12)) = uint16(t)
				m.StepsLeft = b - 1
				p = Fn7383(m, l2, d, c+8, 0)
				a = m.M
				b = m.StepsLeft
				z = *(*int64)(unsafe.Add(a, uint64(l2+g)))
				if d == z {
					j = p
				} else {
					m.StepsLeft = b - 1
					Fn4418(m, d)
					a = m.M
					b = m.StepsLeft
					j = p
				}
			}
			m.StepsLeft = b - 1
			Fn7268(m, l2)
			a = m.M
			b = m.StepsLeft
			k = j
		}
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return k
}
func Fn7388(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn7385(m, l1, 1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn7403(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn4289(m, l0, l1, 3436)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn7426(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn7423(m, l0, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn7427(m *base.Module, l0 int64, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e := m.M
	var c, f, d, a int64
	c = 0
	f = m.G0
	d = 16
	a = f - d
	m.G0 = a
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(e, uint64(a)+8)) = c
	m.StepsLeft = b - 1
	Fn1592(m, 464600, c)
	e = m.M
	b = m.StepsLeft
	m.G0 = a + d
	m.StepsLeft = b
	return 0
}
func Fn7428(m *base.Module, l0 int64, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e := m.M
	var c, f, d, a int64
	var g int32
	c = 0
	f = m.G0
	d = 16
	a = f - d
	m.G0 = a
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(e, uint64(a)+8)) = c
	m.StepsLeft = b - 1
	g = Fn16426(m, l0, 2147483647, 464656, c)
	e = m.M
	b = m.StepsLeft
	m.G0 = a + d
	m.StepsLeft = b
	return g
}
func Fn7443(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn4885(m, l0, l1, 3453)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn7445(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn4036(m, l0, 3454)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn7452(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64, l7 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, c, e, d, r, B, o, C, D, f, E, s, F, g, G, p int64
	var q, H, I, h, i, J, t, j, k, K, l int64
	var u, v, w, x, y, L, N, z, n int32
	A = m.G0
	c = A - 16
	m.G0 = c
	if guarded && uint64(l2+104) >= m.MaxMem || !guarded && uint64(l2+104)|(m.MemSize.Load()-uint64(l2+104+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(b, uint64(l2+104)))
	if guarded && uint64(e+912) >= m.MaxMem || !guarded && uint64(e+912)|(m.MemSize.Load()-uint64(e+912+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(b, uint64(e+912)))
	m.StepsLeft = a - 1
	r = Fn7290(m, l3)
	b = m.M
	a = m.StepsLeft
	if r == 0 {
		goto b
	}
	p = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(c)+8)) = p
	*(*int64)(unsafe.Add(b, uint64(c))) = p
	q = r
	x = base.B2i32(l5 != p)
c:
	m.StepsLeft = a - 1
	y = Fn7266(m, l2)
	b = m.M
	a = m.StepsLeft
	if y != 0 {
		n = y
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint64(l2+104)))
	m.StepsLeft = a - 1
	I = Fn7270(m, H)
	b = m.M
	a = m.StepsLeft
	if x != 0 {
		goto d
	}
	if l7 != 2 {
		goto e
	}
f:
	if guarded && uint64(d+16) >= m.MaxMem || !guarded && uint64(d+16)|(m.MemSize.Load()-uint64(d+16+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(b, uint64(d+16)))
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(b, uint64(j)))
	if guarded && uint64(k+24) >= m.MaxMem || !guarded && uint64(k+24)|(m.MemSize.Load()-uint64(k+24+8)) >= 1<<48 {
		panic(oob{})
	}
	K = *(*int64)(unsafe.Add(b, uint64(k+24)))
	m.StepsLeft = a - 1
	N = Fn4658(m, K, q, l4)
	b = m.M
	a = m.StepsLeft
	z = N
g:
	l = m.G1
	if guarded && uint64(l+1512) >= m.MaxMem || !guarded && uint64(l+1512)|(m.MemSize.Load()-uint64(l+1512+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(l+1512))) = I
	m.StepsLeft = a - 1
	Fn7268(m, l2)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7309(m, l3)
	b = m.M
	a = m.StepsLeft
	n = z
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return n
b:
	m.StepsLeft = a - 1
	B = Fn7286(m, l2)
	b = m.M
	a = m.StepsLeft
	o = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(c)+8)) = o
	*(*int64)(unsafe.Add(b, uint64(c))) = o
	u = base.B2i32(l5 != o)
	if u == 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	w = Fn7426(m, l2)
	b = m.M
	a = m.StepsLeft
	if w != 0 {
		n = w
		goto a
	}
	m.StepsLeft = a - 1
	G = Fn7280(m, l2)
	b = m.M
	a = m.StepsLeft
	q = G
	x = u
	goto c
h:
	m.StepsLeft = a - 1
	Fn7282(m, l2, c)
	b = m.M
	a = m.StepsLeft
	C = *(*int64)(unsafe.Add(b, uint64(l2+104)))
	m.StepsLeft = a - 1
	D = Fn7270(m, C)
	b = m.M
	a = m.StepsLeft
	f = *(*int64)(unsafe.Add(b, uint64(c)))
	if guarded && uint64(f+24) >= m.MaxMem || !guarded && uint64(f+24)|(m.MemSize.Load()-uint64(f+24+8)) >= 1<<48 {
		panic(oob{})
	}
	E = *(*int64)(unsafe.Add(b, uint64(f+24)))
	s = 0
	m.StepsLeft = a - 1
	F = Fn4655(m, E, B, l4, s, s)
	b = m.M
	a = m.StepsLeft
	g = m.G1
	if guarded && uint64(g+1512) >= m.MaxMem || !guarded && uint64(g+1512)|(m.MemSize.Load()-uint64(g+1512+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(g+1512))) = D
	v = base.I32_wrap_i64(F)
	if v < 0 {
		n = v
		goto a
	}
	goto i
d:
	if guarded && uint64(d+16) >= m.MaxMem || !guarded && uint64(d+16)|(m.MemSize.Load()-uint64(d+16+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(b, uint64(d+16)))
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(b, uint64(h)))
	if guarded && uint64(i+24) >= m.MaxMem || !guarded && uint64(i+24)|(m.MemSize.Load()-uint64(i+24+8)) >= 1<<48 {
		panic(oob{})
	}
	J = *(*int64)(unsafe.Add(b, uint64(i+24)))
	m.StepsLeft = a - 1
	L = Fn4653(m, J, q, l4, l5, l6, l7)
	b = m.M
	a = m.StepsLeft
	z = L
	goto g
e:
	t = 0
	m.StepsLeft = a - 1
	Fn427(m, 469758, 69, t, t)
	b = m.M
	a = m.StepsLeft
	goto f
}
func Fn7461(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	if !guarded && m.MemSize.Load() < uint64(_consts[265]) {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, _consts[266]))
	m.StepsLeft = a - 1
	Fn3513(m, c, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn7471(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn7472(m, l0, l1, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn7473(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn7472(m, l0, l1, 512)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn7493(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn7494(m, l2, l1, l2, l3, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn7523(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, f, g, u, h, v, i, j, w, x, q, d, k, l, e int64
	var y, z, A, B, C, D, E, n, r, s, F, t, G, o, p int32
	_ = F
	if l3&256 != 0 {
		goto f
	}
	if guarded && uint64(l2+48) >= m.MaxMem || !guarded && uint64(l2+48)|(m.MemSize.Load()-uint64(l2+48+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l2+48)))
	if b == 0 {
		goto g
	}
	if guarded && uint64(b+40) >= m.MaxMem || !guarded && uint64(b+40)|(m.MemSize.Load()-uint64(b+40+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(a, uint64(b+40)))
	if guarded && uint64(i+912) >= m.MaxMem || !guarded && uint64(i+912)|(m.MemSize.Load()-uint64(i+912+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(a, uint64(i+912)))
	if guarded && uint64(j+20) >= m.MaxMem || !guarded && uint64(j+20)|(m.MemSize.Load()-uint64(j+20+4)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int32)(unsafe.Add(a, uint64(j+20)))
	if z == 0 {
		goto d
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[88]) {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, _consts[89]))
	if !guarded && uint64(b+624)|(m.MemSize.Load()-uint64(b+624+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, uint64(b+624)))
	if w-x < 0 {
		goto d
	}
	q = b + 616
	A = *(*int32)(unsafe.Add(a, uint64(q)))
	*(*int32)(unsafe.Add(a, uint64(q))) = A | 1
d:
	if !guarded && uint64(b+616)|(m.MemSize.Load()-uint64(b+616+1)) >= 1<<48 {
		panic(oob{})
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint64(b+616))))
	if B&1 == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	d = Fn7538(m, l2)
	a = m.M
	c = m.StepsLeft
	if 18446744073709547521 <= uint64(d) {
		goto h
	}
	k = *(*int64)(unsafe.Add(a, uint64(b+40)))
	if guarded && uint64(k+912) >= m.MaxMem || !guarded && uint64(k+912)|(m.MemSize.Load()-uint64(k+912+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, uint64(k+912)))
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+1)) >= 1<<48 {
		panic(oob{})
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint64(l))))
	if C&2 != 0 {
		goto i
	}
	m.StepsLeft = c - 1
	E = Fn7476(m, d, b)
	a = m.M
	c = m.StepsLeft
	n = E
j:
	if d == 0 {
		goto a
	}
	e = d + 12
	r = 1
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+4)) >= 1<<48 {
		panic(oob{})
	}
	s = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(e))), base.Ui32(r)))
	if s != r {
		goto k
	}
	m.StepsLeft = c - 1
	F = Fn16108(m, d)
	a = m.M
	c = m.StepsLeft
a:
	t = 0
	if n == -2 {
		o = t
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint64(b+616))))
	if G&1 != 0 {
		o = t
		goto b
	}
	if n < 0 {
		o = n
		goto b
	}
e:
	o = 1
b:
	p = o
c:
	m.StepsLeft = c
	return p
f:
	p = -10
	goto c
g:
	if !guarded && uint64(l2+104)|(m.MemSize.Load()-uint64(l2+104+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(a, uint64(l2+104)))
	if guarded && uint64(f+912) >= m.MaxMem || !guarded && uint64(f+912)|(m.MemSize.Load()-uint64(f+912+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(a, uint64(f+912)))
	if guarded && uint64(g+16) >= m.MaxMem || !guarded && uint64(g+16)|(m.MemSize.Load()-uint64(g+16+4)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int32)(unsafe.Add(a, uint64(g+16)))
	if y == -1 {
		goto e
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[88]) {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(a, _consts[89]))
	if !guarded && uint64(l2+120)|(m.MemSize.Load()-uint64(l2+120+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(l2+120)))
	if guarded && uint64(h+8) >= m.MaxMem || !guarded && uint64(h+8)|(m.MemSize.Load()-uint64(h+8+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, uint64(h+8)))
	p = base.I32_wrap_i64(int64(uint64(u-v) >> 63))
	goto c
h:
	p = base.I32_wrap_i64(d)
	goto c
i:
	m.StepsLeft = c - 1
	D = Fn7492(m, d, b)
	a = m.M
	c = m.StepsLeft
	n = D
	goto j
k:
	if 0 < s {
		goto a
	}
	m.StepsLeft = c - 1
	Fn8760(m, e, 3)
	a = m.M
	c = m.StepsLeft
	goto a
}
func Fn7549(m *base.Module, l0 int64) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var i, j, k, d, l, e, n, a, f, o, g, h, p int64
	var q, r, s, t, u, v, w int32
	_, _, _ = j, l, q
	i = 0
	if guarded && uint64(l0+448) >= m.MaxMem || !guarded && uint64(l0+448)|(m.MemSize.Load()-uint64(l0+448+8)) >= 1<<48 {
		panic(oob{})
	}
	j = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(b, uint64(l0+448))), base.Ui64(int64(16))))
	if guarded && uint64(l0+360) >= m.MaxMem || !guarded && uint64(l0+360)|(m.MemSize.Load()-uint64(l0+360+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(b, uint64(l0+360)))
	if k != i {
		d = l0 + 352
		m.StepsLeft = c - 1
		Fn1534(m, d)
		b = m.M
		c = m.StepsLeft
		l = 0
		if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+2)) >= 1<<48 {
			panic(oob{})
		}
		q = int32(base.AtomicRmwAddLane(unsafe.Add(b, uint64(d)), 65535, base.Ui32(int32(1))))
		if !guarded && m.MemSize.Load() < uint64(_consts[53]) {
			panic(oob{})
		}
		r = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[54]))))
		if r != 0 {
			m.StepsLeft = c - 1
			Fn227(m, d)
			b = m.M
			c = m.StepsLeft
		} else {
		}
		e = m.G3
		if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+4)) >= 1<<48 {
			panic(oob{})
		}
		s = *(*int32)(unsafe.Add(b, uint64(e)))
		if s != 0 {
			m.StepsLeft = c - 1
			Fn166(m)
			b = m.M
			c = m.StepsLeft
		} else {
			m.G2 = 1
		}
	} else {
	}
	m.StepsLeft = c - 1
	Fn2849(m, l0+344, 0, -1)
	b = m.M
	c = m.StepsLeft
	n = m.G0
	a = n - 128
	m.G0 = a
	if guarded && uint64(l0+6) >= m.MaxMem || !guarded && uint64(l0+6)|(m.MemSize.Load()-uint64(l0+6+1)) >= 1<<48 {
		panic(oob{})
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint64(l0+6))))
	if t&1 != 0 {
		u = int32(*(*uint8)(unsafe.Add(b, uint64(l0+6))))
		if u&1 == 0 {
		} else {
			m.StepsLeft = c - 1
			f = Fn5265(m, l0)
			b = m.M
			c = m.StepsLeft
			if f == 0 {
			} else {
				m.StepsLeft = c - 1
				Fn5267(m, f)
				b = m.M
				c = m.StepsLeft
			}
		}
	} else {
	}
	m.StepsLeft = c - 1
	Fn16471(m, l0+352)
	b = m.M
	c = m.StepsLeft
	o = *(*int64)(unsafe.Add(b, uint64(l0+424)))
	if o == 0 {
		g = l0 + 144
		v = *(*int32)(unsafe.Add(b, uint64(g)))
		if v&256 == 0 {
			if guarded && uint64(a+16) >= m.MaxMem || !guarded && uint64(a+16)|(m.MemSize.Load()-uint64(a+16+8)) >= 1<<48 {
				panic(oob{})
			}
			*(*int64)(unsafe.Add(b, uint64(a+16))) = 278867
			if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+12)) >= 1<<48 {
				panic(oob{})
			}
			*(*int32)(unsafe.Add(b, uint64(a)+8)) = 777
			*(*int64)(unsafe.Add(b, uint64(a))) = 278650
			m.StepsLeft = c - 1
			Fn1568(m, 278838, a)
			b = m.M
			c = m.StepsLeft
			m.StepsLeft = c - 1
			Fn424(m, 278879, 0)
			b = m.M
			c = m.StepsLeft
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			w = *(*int32)(unsafe.Add(b, uint64(g)))
			if w&512 != 0 {
				if guarded && uint64(a+80) >= m.MaxMem || !guarded && uint64(a+80)|(m.MemSize.Load()-uint64(a+80+8)) >= 1<<48 {
					panic(oob{})
				}
				*(*int64)(unsafe.Add(b, uint64(a+80))) = 278867
				if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+76)) >= 1<<48 {
					panic(oob{})
				}
				*(*int32)(unsafe.Add(b, uint64(a)+72)) = 778
				*(*int64)(unsafe.Add(b, uint64(a)+64)) = 278650
				m.StepsLeft = c - 1
				Fn1568(m, 278838, a - -64)
				b = m.M
				c = m.StepsLeft
				m.StepsLeft = c - 1
				Fn424(m, 278879, 0)
				b = m.M
				c = m.StepsLeft
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				h = l0 + 264
				p = *(*int64)(unsafe.Add(b, uint64(h)))
				if p != h {
					if guarded && uint64(a+48) >= m.MaxMem || !guarded && uint64(a+48)|(m.MemSize.Load()-uint64(a+48+8)) >= 1<<48 {
						panic(oob{})
					}
					*(*int64)(unsafe.Add(b, uint64(a+48))) = 278867
					if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+44)) >= 1<<48 {
						panic(oob{})
					}
					*(*int32)(unsafe.Add(b, uint64(a)+40)) = 779
					*(*int64)(unsafe.Add(b, uint64(a)+32)) = 278650
					m.StepsLeft = c - 1
					Fn1568(m, 278838, a+32)
					b = m.M
					c = m.StepsLeft
					m.StepsLeft = c - 1
					Fn424(m, 278879, 0)
					b = m.M
					c = m.StepsLeft
					base.Wasm_trap_unreachable()
					for {
					}
				} else {
					*(*int32)(unsafe.Add(b, uint64(l0+144))) = 768
					m.G0 = a + 128
					m.StepsLeft = c
					return
				}
			}
		}
	} else {
		if guarded && uint64(a+112) >= m.MaxMem || !guarded && uint64(a+112)|(m.MemSize.Load()-uint64(a+112+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(b, uint64(a+112))) = 278867
		if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+108)) >= 1<<48 {
			panic(oob{})
		}
		*(*int32)(unsafe.Add(b, uint64(a)+104)) = 776
		*(*int64)(unsafe.Add(b, uint64(a)+96)) = 278650
		m.StepsLeft = c - 1
		Fn1568(m, 278838, a+96)
		b = m.M
		c = m.StepsLeft
		m.StepsLeft = c - 1
		Fn424(m, 278879, 0)
		b = m.M
		c = m.StepsLeft
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn7570(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.M
	var b, c int64
	if guarded && uint64(l0-72) >= m.MaxMem || !guarded && uint64(l0-72)|(m.MemSize.Load()-uint64(l0-72+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l0-72)))
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, uint64(l1)))
	return base.B2i32(b == c)
}
func Fn7581(m *base.Module, l0 int64) {
	a := m.M
	if guarded && uint64(l0+40) >= m.MaxMem || !guarded && uint64(l0+40)|(m.MemSize.Load()-uint64(l0+40+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+40))) = 1
	return
}
func Fn7582(m *base.Module, l0 int64) {
	var a int32
	_ = a
	if guarded && uint64(l0+40) >= m.MaxMem || !guarded && uint64(l0+40)|(m.MemSize.Load()-uint64(l0+40+4)) >= 1<<48 {
		panic(oob{})
	}
	a = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(m.M, uint64(l0+40))), base.Ui32(int32(1))))
	return
}
func Fn7587(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var f, g, u, a, d, h, i, j, v, w, x, k, e, l, n, o int64
	var p, q, y, r, z, A, s, t int32
	f = 480872
	g = 0
	p = 0
	u = m.G0
	a = u - 208
	m.G0 = a
	base.MemoryFill64(m, a+32, p, int64(176))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(l0)))
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(c, uint64(a)+8)) = d
	if guarded && uint64(d+134) >= m.MaxMem || !guarded && uint64(d+134)|(m.MemSize.Load()-uint64(d+134+1)) >= 1<<48 {
		panic(oob{})
	}
	q = int32(*(*uint8)(unsafe.Add(c, uint64(d+134))))
	if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(c, uint64(a)+44)) = 4
	h = base.I64_extend_i32_u(q)
	*(*int64)(unsafe.Add(c, uint64(a)+16)) = l1 << (uint(h) % 64)
	*(*int64)(unsafe.Add(c, uint64(a)+24)) = base.I64_extend_i32_u(int32(1) << (uint(q) % 32))
	m.StepsLeft = b - 1
	y = Fn2701(m, l0, g, 9223372036854775807)
	c = m.M
	b = m.StepsLeft
	if y == p {
		i = 0
		m.StepsLeft = b - 1
		r = Fn5409(m, a+8, f)
		c = m.M
		b = m.StepsLeft
		if 0 < r {
			j = i
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+74)) >= 1<<48 {
					panic(oob{})
				}
				z = int32(*(*uint16)(unsafe.Add(c, uint64(a)+72)))
				if z == 2 {
					if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+75)) >= 1<<48 {
						panic(oob{})
					}
					A = int32(*(*uint8)(unsafe.Add(c, uint64(a)+74)))
					if A&128 != 0 {
						k = -1
					} else {
						v = *(*int64)(unsafe.Add(c, uint64(a)+48))
						w = *(*int64)(unsafe.Add(c, uint64(a)+16))
						x = *(*int64)(unsafe.Add(c, uint64(a)+56))
						k = int64(uint64(v+w-x) >> 9)
					}
					e = int64(uint64(k) >> (uint((h+4294967287)&4294967295) % 64))
				} else {
					e = j
				}
				m.StepsLeft = b - 1
				s = Fn5409(m, a+8, f)
				c = m.M
				b = m.StepsLeft
				if 0 < s {
					j = e
					continue
				}
				break
				break
			}
			l = e
			t = s
		} else {
			l = i
			t = r
		}
		if t != 0 {
			n = 0
		} else {
			n = l
		}
		o = n
	} else {
		o = g
	}
	m.G0 = a + 208
	m.StepsLeft = b
	return o
}
func Fn7645(m *base.Module, l0 int64) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var b, H, e, I, f, c, h, p, i, j, k, s, J, K, g, L int64
	var t, l, N, O, u, n int64
	var q, v, w, x, y, r, z, A, B, o, P, C, D, E, Q, R int32
	var F, G int32
	b = l0 - 256
	H = m.G0
	e = H - 48
	m.G0 = e
	if b == 0 {
		goto a
	}
	if guarded && uint64(b+296) >= m.MaxMem || !guarded && uint64(b+296)|(m.MemSize.Load()-uint64(b+296+8)) >= 1<<48 {
		panic(oob{})
	}
	I = *(*int64)(unsafe.Add(a, uint64(b+296)))
	if !guarded && uint64(b+360)|(m.MemSize.Load()-uint64(b+360+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+360))) = I << 9
	f = 0
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+40)) = f
	*(*int64)(unsafe.Add(a, uint64(e)+32)) = f
	*(*int64)(unsafe.Add(a, uint64(e)+24)) = f
	*(*int64)(unsafe.Add(a, uint64(e)+16)) = f
	*(*int64)(unsafe.Add(a, uint64(e)+8)) = f
	c = m.G1
	if guarded && uint64(c+1840) >= m.MaxMem || !guarded && uint64(c+1840)|(m.MemSize.Load()-uint64(c+1840+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(c+1840)))
	if h == f {
		goto d
	}
	if guarded && uint64(h+12) >= m.MaxMem || !guarded && uint64(h+12)|(m.MemSize.Load()-uint64(h+12+2)) >= 1<<48 {
		panic(oob{})
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint64(h+12))))
	if 8191 < uint32(y) {
		E = y
		goto e
	}
	if guarded && uint64(c+832) >= m.MaxMem || !guarded && uint64(c+832)|(m.MemSize.Load()-uint64(c+832+4)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int32)(unsafe.Add(a, uint64(c+832)))
	if r == 5 {
		o = 24576
		goto b
	}
	z = 8192
	if uint32(r-1) < 2 {
		goto f
	}
	A = 16384
g:
	if r == 6 {
		goto h
	}
	B = A
i:
	o = B
b:
	if guarded && uint64(c+112) >= m.MaxMem || !guarded && uint64(c+112)|(m.MemSize.Load()-uint64(c+112+4)) >= 1<<48 {
		panic(oob{})
	}
	P = *(*int32)(unsafe.Add(a, uint64(c+112)))
	C = base.I32_div_s(P-100, int32(5))
	if 7 < uint32(C) {
		goto j
	}
	D = o | C
k:
	E = D
e:
	p = b + 352
	if !guarded && uint64(b+368)|(m.MemSize.Load()-uint64(b+368+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+368))) = 3613
	if !guarded && uint64(b+388)|(m.MemSize.Load()-uint64(b+388+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(b+388))) = uint16(E)
	if !guarded && uint64(b+400)|(m.MemSize.Load()-uint64(b+400+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(a, uint64(b+400)))
	if guarded && uint64(i+912) >= m.MaxMem || !guarded && uint64(i+912)|(m.MemSize.Load()-uint64(i+912+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(a, uint64(i+912)))
	if guarded && uint64(j+61) >= m.MaxMem || !guarded && uint64(j+61)|(m.MemSize.Load()-uint64(j+61+1)) >= 1<<48 {
		panic(oob{})
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint64(j+61))))
	if Q&1 == 0 {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint64(p)))
	if guarded && uint64(k+6) >= m.MaxMem || !guarded && uint64(k+6)|(m.MemSize.Load()-uint64(k+6+1)) >= 1<<48 {
		panic(oob{})
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint64(k+6))))
	if R&64 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint64(b+384))) = 131072
c:
	s = e + 8
	J = int64(*(*uint16)(unsafe.Add(a, uint64(b+336))))
	K = int64(*(*uint32)(unsafe.Add(a, uint64(b+304))))
	m.StepsLeft = d - 1
	Fn8705(m, s, 0, b, J, K)
	a = m.M
	d = m.StepsLeft
	g = c + 1512
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	L = *(*int64)(unsafe.Add(a, uint64(g)))
	t = b + 352
	l = *(*int64)(unsafe.Add(a, uint64(t)))
	if guarded && uint64(l+48) >= m.MaxMem || !guarded && uint64(l+48)|(m.MemSize.Load()-uint64(l+48+8)) >= 1<<48 {
		panic(oob{})
	}
	N = *(*int64)(unsafe.Add(a, uint64(l+48)))
	*(*int64)(unsafe.Add(a, uint64(g))) = N
	O = *(*int64)(unsafe.Add(a, uint64(t)))
	m.StepsLeft = d - 1
	u = Fn3962(m, O, p, s)
	a = m.M
	d = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(g))) = L
	if u != -529 {
		goto l
	}
m:
	n = b + 408
	F = 1
	if !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+4)) >= 1<<48 {
		panic(oob{})
	}
	G = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(n))), base.Ui32(F)))
	if G != F {
		goto n
	}
	m.StepsLeft = d - 1
	Fn3483(m, b)
	a = m.M
	d = m.StepsLeft
a:
	m.G0 = e + 48
	m.StepsLeft = d
	return
d:
	if guarded && uint64(c+832) >= m.MaxMem || !guarded && uint64(c+832)|(m.MemSize.Load()-uint64(c+832+4)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int32)(unsafe.Add(a, uint64(c+832)))
	if q == 5 {
		o = 24576
		goto b
	}
	v = 8192
	if uint32(q-1) < 2 {
		goto o
	}
	w = 16384
p:
	if q == 6 {
		goto q
	}
	x = w
r:
	o = x
	goto b
o:
	w = v
	goto p
q:
	x = v
	goto r
f:
	A = z
	goto g
h:
	B = z
	goto i
j:
	D = -8192
	goto k
l:
	m.StepsLeft = d - 1
	Fn7647(m, p, u)
	a = m.M
	d = m.StepsLeft
	goto m
n:
	if 0 < G {
		goto a
	}
	m.StepsLeft = d - 1
	Fn8760(m, n, 3)
	a = m.M
	d = m.StepsLeft
	goto a
}
func Fn7672(m *base.Module, l0 int64) int64 {
	b := m.M
	var a, c int64
	if guarded && uint64(l0+104) >= m.MaxMem || !guarded && uint64(l0+104)|(m.MemSize.Load()-uint64(l0+104+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+104)))
	if guarded && uint64(a+8) >= m.MaxMem || !guarded && uint64(a+8)|(m.MemSize.Load()-uint64(a+8+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(a+8)))
	return c
}
func Fn7679(m *base.Module) int32 {
	a := m.M
	if !guarded && m.MemSize.Load() < uint64(_consts[267]) {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, _consts[268])) = 16
	return 0
}
func Fn7684(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	b = l0 + -64
	m.StepsLeft = a - 1
	Fn8012(m, b)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn3483(m, b)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn7705(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	b = l0 + -64
	m.StepsLeft = a - 1
	Fn8019(m, b)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn3483(m, b)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn7738(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	b = l0 + -64
	m.StepsLeft = a - 1
	Fn8016(m, b)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn3483(m, b)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn7754(m *base.Module, l0 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, A, e, j, o, f, p, q, d, B, C, D, r, h, k, E int64
	var l, s, t, F, G, u, c, v, H, I, w, J, x, y, i, K int64
	var z, n int64
	var L, N, O int32
	_, _ = N, O
	if guarded && uint64(l0+800) >= m.MaxMem || !guarded && uint64(l0+800)|(m.MemSize.Load()-uint64(l0+800+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(b, uint64(l0+800)))
	A = m.G0
	e = A - 96
	m.G0 = e
	j = m.G1
	if guarded && uint64(j+976) >= m.MaxMem || !guarded && uint64(j+976)|(m.MemSize.Load()-uint64(j+976+8)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(b, uint64(j+976)))
	base.MemoryFill64(m, e+24, int32(0), int64(72))
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+84)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(e)+80)) = 1
	*(*int64)(unsafe.Add(b, uint64(e)+16)) = g
	*(*int64)(unsafe.Add(b, uint64(e)+8)) = o - -64
	if g&4095 != 0 {
		goto d
	}
	f = o + 144
	m.StepsLeft = a - 1
	L = Fn1515(m, f)
	b = m.M
	a = m.StepsLeft
	if L != 0 {
		goto e
	}
	p = -22
	m.StepsLeft = a - 1
	q = Fn16346(m, e+8, -1)
	b = m.M
	a = m.StepsLeft
	if q == 0 {
		i = p
		goto a
	}
	d = q
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if guarded && uint64(d+72) >= m.MaxMem || !guarded && uint64(d+72)|(m.MemSize.Load()-uint64(d+72+8)) >= 1<<48 {
		panic(oob{})
	}
	B = *(*int64)(unsafe.Add(b, uint64(d+72)))
	if B == 486784 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	r = Fn16346(m, e+8, -1)
	b = m.M
	a = m.StepsLeft
	if r != 0 {
		d = r
		goto f
	}
	i = p
a:
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	K = *(*int64)(unsafe.Add(b, uint64(f)))
	if base.I32_wrap_i64(K)&1 == 0 {
		goto i
	}
j:
	m.StepsLeft = a - 1
	Fn1519(m, f)
	b = m.M
	a = m.StepsLeft
	n = i
c:
	m.G0 = e + 96
	m.StepsLeft = a
	return n
d:
	n = -22
	goto c
e:
	n = -4
	goto c
k:
	if !guarded && uint64(d+88)|(m.MemSize.Load()-uint64(d+88+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(b, uint64(d+88)))
	if guarded && uint64(h+32) >= m.MaxMem || !guarded && uint64(h+32)|(m.MemSize.Load()-uint64(h+32+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(b, uint64(h+32)))
	if guarded && uint64(k+80) >= m.MaxMem || !guarded && uint64(k+80)|(m.MemSize.Load()-uint64(k+80+8)) >= 1<<48 {
		panic(oob{})
	}
	E = *(*int64)(unsafe.Add(b, uint64(k+80)))
	l = 0
	s = 8
	t = e + s
	F = *(*int64)(unsafe.Add(b, uint64(d)))
	G = *(*int64)(unsafe.Add(b, uint64(d+s)))
	m.StepsLeft = a - 1
	N = Fn3351(m, t, d, F, G, l, 0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	u = Fn16346(m, t, -1)
	b = m.M
	a = m.StepsLeft
	if u == l {
		i = l
		goto a
	}
	c = u
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if guarded && uint64(c+8) >= m.MaxMem || !guarded && uint64(c+8)|(m.MemSize.Load()-uint64(c+8+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(b, uint64(c+8)))
	if (E+4095)&-4096 < v-g {
		goto m
	}
	if !guarded && uint64(c+72)|(m.MemSize.Load()-uint64(c+72+8)) >= 1<<48 {
		panic(oob{})
	}
	H = *(*int64)(unsafe.Add(b, uint64(c+72)))
	if H != 486784 {
		goto b
	}
	if !guarded && uint64(c+80)|(m.MemSize.Load()-uint64(c+80+8)) >= 1<<48 {
		panic(oob{})
	}
	I = *(*int64)(unsafe.Add(b, uint64(c+80)))
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(b, uint64(c)))
	if I != int64(uint64(w-g)>>12) {
		goto b
	}
	if !guarded && uint64(c+88)|(m.MemSize.Load()-uint64(c+88+8)) >= 1<<48 {
		panic(oob{})
	}
	J = *(*int64)(unsafe.Add(b, uint64(c+88)))
	if J != h {
		goto b
	}
	m.StepsLeft = a - 1
	O = Fn3351(m, e+8, c, w, v, 0, 0)
	b = m.M
	a = m.StepsLeft
b:
	x = 0
	m.StepsLeft = a - 1
	y = Fn16346(m, e+8, -1)
	b = m.M
	a = m.StepsLeft
	if y != x {
		c = y
		goto l
	}
	i = x
	goto a
g:
	if !guarded && uint64(d+80)|(m.MemSize.Load()-uint64(d+80+8)) >= 1<<48 {
		panic(oob{})
	}
	C = *(*int64)(unsafe.Add(b, uint64(d+80)))
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	D = *(*int64)(unsafe.Add(b, uint64(d)))
	if C == int64(uint64(D-g)>>12) {
		goto k
	}
	goto h
m:
	i = 0
	goto a
i:
	z = 0
	m.StepsLeft = a - 1
	Fn427(m, 487256, 87, z, z)
	b = m.M
	a = m.StepsLeft
	goto j
}
func Fn7797(m *base.Module, l0 int64) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, b, c, f, g, h int64
	var i int32
	e = 0
	i = 0
	base.MemoryFill64(m, l0+8, i, int64(544))
	b = l0 + 504
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b))) = b
	if !guarded && uint64(l0+512)|(m.MemSize.Load()-uint64(l0+512+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+512))) = b
	c = l0 + 224
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c))) = c
	*(*int64)(unsafe.Add(a, uint64(l0+232))) = c
	f = l0 + 272
	*(*int64)(unsafe.Add(a, uint64(f))) = f
	*(*int64)(unsafe.Add(a, uint64(l0+280))) = f
	g = l0 + 240
	*(*int64)(unsafe.Add(a, uint64(g))) = g
	*(*int64)(unsafe.Add(a, uint64(l0+248))) = g
	*(*int64)(unsafe.Add(a, uint64(l0+368))) = e
	*(*int64)(unsafe.Add(a, uint64(l0+360))) = 141733920768
	h = l0 + 256
	*(*int64)(unsafe.Add(a, uint64(h))) = h
	*(*int64)(unsafe.Add(a, uint64(l0+264))) = h
	m.StepsLeft = d - 1
	Fn1507(m, l0+472)
	a = m.M
	d = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(l0+424))) = e
	*(*int64)(unsafe.Add(a, uint64(l0+416))) = e
	*(*int32)(unsafe.Add(a, uint64(l0+468))) = i
	m.StepsLeft = d
	return
}
func Fn7803(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn7798(m, l2, l3, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn7818(m *base.Module, l0 int64) {
	var j uint32
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, g, e, f, l, h, n, d, i, o int64
	var p, q, r, s int32
	_, _ = q, s
	c = l0 - 1152
	if c == 0 {
	} else {
		if guarded && uint64(c+1248) >= m.MaxMem || !guarded && uint64(c+1248)|(m.MemSize.Load()-uint64(c+1248+8)) >= 1<<48 {
			panic(oob{})
		}
		k = *(*int64)(unsafe.Add(b, uint64(c+1248)))
		if uint64(k) < 9 {
		} else {
			g = c + 1152
			m.StepsLeft = a - 1
			p = Fn8763(m, g, 12059368)
			b = m.M
			a = m.StepsLeft
			if p == 0 {
			} else {
				if guarded && uint64(c+856) >= m.MaxMem || !guarded && uint64(c+856)|(m.MemSize.Load()-uint64(c+856+8)) >= 1<<48 {
					panic(oob{})
				}
				e = *(*int64)(unsafe.Add(b, uint64(c+856)))
				if guarded && uint64(e+8) >= m.MaxMem || !guarded && uint64(e+8)|(m.MemSize.Load()-uint64(e+8+8)) >= 1<<48 {
					panic(oob{})
				}
				f = *(*int64)(unsafe.Add(b, uint64(e+8)))
				l = 0
				if guarded && uint64(f+912) >= m.MaxMem || !guarded && uint64(f+912)|(m.MemSize.Load()-uint64(f+912+8)) >= 1<<48 {
					panic(oob{})
				}
				*(*int64)(unsafe.Add(b, uint64(f+912))) = l
				if !guarded && m.MemSize.Load() < uint64(_consts[269]) {
					panic(oob{})
				}
				q = int32(base.AtomicRmwAddLane(unsafe.Add(b, _consts[270]), 65535, base.Ui32(int32(1))))
				r = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[54]))))
				if r != 0 {
					m.StepsLeft = a - 1
					Fn227(m, 12059368)
					b = m.M
					a = m.StepsLeft
				} else {
				}
				m.StepsLeft = a - 1
				Fn951(m, g, 1724448)
				b = m.M
				a = m.StepsLeft
				h = c + 1128
				if !guarded && m.MemSize.Load() < uint64(_consts[271]) {
					panic(oob{})
				}
				n = *(*int64)(unsafe.Add(b, _consts[272]))
				d = n
				for {
					j++
					if j&16383 == 0 {
						base.SpinRelax()
					}
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					*(*int64)(unsafe.Add(b, uint64(h))) = d
					i = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(b, _consts[272])), base.Ui64(d), base.Ui64(h)))
					if d != i {
						d = i
						continue
					}
					break
					break
				}
				if d != 0 {
				} else {
					o = *(*int64)(unsafe.Add(b, _consts[273]))
					m.StepsLeft = a - 1
					s = Fn724(m, 16, o, 2245400)
					b = m.M
					a = m.StepsLeft
				}
			}
		}
	}
	m.StepsLeft = a
	return
}
func Fn7820(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0-40) >= m.MaxMem || !guarded && uint64(l0-40)|(m.MemSize.Load()-uint64(l0-40+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0-40)))
	return a
}
func Fn7844(m *base.Module, l0 int64) int32 {
	c := m.M
	var b int64
	var a int32
	if guarded && uint64(l0+56) >= m.MaxMem || !guarded && uint64(l0+56)|(m.MemSize.Load()-uint64(l0+56+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(c, uint64(l0+56)))
	if b == 0 {
		a = 0
	} else {
		a = -22
	}
	return a
}
func Fn7854(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	return -1
}
func Fn7872(m *base.Module, l0 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, k, d, l, h, n, o, e, p, f, q, r, s int64
	var i, j, t, u, v, w int32
	_, _ = r, w
	c = l0 & -4
	if c == 0 {
		goto a
	}
	i = 1
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+4)) >= 1<<48 {
		panic(oob{})
	}
	j = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(c))), base.Ui32(i)))
	if j != i {
		goto b
	}
	g = c + 120
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, uint64(g)))
	if k&4 != 0 {
		goto c
	}
d:
	r = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(g))), base.Ui64(int64(-1025))))
	if !guarded && m.MemSize.Load() < uint64(_consts[274]) {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(a, _consts[273]))
	m.StepsLeft = b - 1
	w = Fn724(m, 16, s, 2245584)
	a = m.M
	b = m.StepsLeft
a:
	m.StepsLeft = b
	return
b:
	if 0 < j {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8760(m, c, 3)
	a = m.M
	b = m.StepsLeft
	goto a
c:
	d = c - -64
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, uint64(d)))
	h = 48
	m.StepsLeft = b - 1
	n = Fn1533(m, l+h)
	a = m.M
	b = m.StepsLeft
	o = *(*int64)(unsafe.Add(a, uint64(d)))
	e = o + 68
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+4)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int32)(unsafe.Add(a, uint64(e)))
	*(*int32)(unsafe.Add(a, uint64(e))) = t - 1
	p = *(*int64)(unsafe.Add(a, uint64(d)))
	f = p + 72
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+4)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int32)(unsafe.Add(a, uint64(f)))
	v = *(*int32)(unsafe.Add(a, uint64(c+108)))
	*(*int32)(unsafe.Add(a, uint64(f))) = u - v
	q = *(*int64)(unsafe.Add(a, uint64(d)))
	m.StepsLeft = b - 1
	Fn1536(m, q+h, n)
	a = m.M
	b = m.StepsLeft
	goto d
}
func Fn7900(m *base.Module, l0 int64, l1 int64) int32 {
	b := m.M
	var a int64
	if guarded && uint64(l1+8) >= m.MaxMem || !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l1+8)))
	return base.B2i32(l0 == a)
}
func Fn7904(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	var c int32
	b = 0
	m.StepsLeft = a - 1
	c = Fn7895(m, b, b)
	a = m.StepsLeft
	m.StepsLeft = a
	return c
}
func Fn7908(m *base.Module, l0 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, k, d, l, h, n, o, e, p, f, q, r, s int64
	var i, j, t, u, v, w int32
	_, _ = r, w
	if guarded && uint64(l0+88) >= m.MaxMem || !guarded && uint64(l0+88)|(m.MemSize.Load()-uint64(l0+88+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	if c == 0 {
		goto a
	}
	i = 1
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+4)) >= 1<<48 {
		panic(oob{})
	}
	j = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(c))), base.Ui32(i)))
	if j != i {
		goto b
	}
	g = c + 120
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, uint64(g)))
	if k&4 != 0 {
		goto c
	}
d:
	r = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(g))), base.Ui64(int64(-1025))))
	if !guarded && m.MemSize.Load() < uint64(_consts[274]) {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(a, _consts[273]))
	m.StepsLeft = b - 1
	w = Fn724(m, 16, s, 2245584)
	a = m.M
	b = m.StepsLeft
a:
	m.StepsLeft = b
	return
b:
	if 0 < j {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8760(m, c, 3)
	a = m.M
	b = m.StepsLeft
	goto a
c:
	d = c - -64
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, uint64(d)))
	h = 48
	m.StepsLeft = b - 1
	n = Fn1533(m, l+h)
	a = m.M
	b = m.StepsLeft
	o = *(*int64)(unsafe.Add(a, uint64(d)))
	e = o + 68
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+4)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int32)(unsafe.Add(a, uint64(e)))
	*(*int32)(unsafe.Add(a, uint64(e))) = t - 1
	p = *(*int64)(unsafe.Add(a, uint64(d)))
	f = p + 72
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+4)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int32)(unsafe.Add(a, uint64(f)))
	v = *(*int32)(unsafe.Add(a, uint64(c+108)))
	*(*int32)(unsafe.Add(a, uint64(f))) = u - v
	q = *(*int64)(unsafe.Add(a, uint64(d)))
	m.StepsLeft = b - 1
	Fn1536(m, q+h, n)
	a = m.M
	b = m.StepsLeft
	goto d
}
func Fn7911(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, d, g, h, i int64
	if l0 != 0 {
		if guarded && uint64(l0+24) >= m.MaxMem || !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
			panic(oob{})
		}
		e = *(*int64)(unsafe.Add(b, uint64(l0+24)))
		m.StepsLeft = a - 1
		Fn7840(m, e)
		b = m.M
		a = m.StepsLeft
		if !guarded && uint64(l0+32)|(m.MemSize.Load()-uint64(l0+32+8)) >= 1<<48 {
			panic(oob{})
		}
		f = *(*int64)(unsafe.Add(b, uint64(l0+32)))
		m.StepsLeft = a - 1
		Fn7840(m, f)
		b = m.M
		a = m.StepsLeft
		if !guarded && uint64(l0+40)|(m.MemSize.Load()-uint64(l0+40+8)) >= 1<<48 {
			panic(oob{})
		}
		c = *(*int64)(unsafe.Add(b, uint64(l0+40)))
		if c == 0 {
		} else {
			d = 1
			if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
				panic(oob{})
			}
			g = int64(base.AtomicRmwSubU64((*uint64)(unsafe.Add(b, uint64(c))), base.Ui64(d)))
			if g != d {
			} else {
				m.StepsLeft = a - 1
				Fn980(m, c)
				b = m.M
				a = m.StepsLeft
			}
		}
		if !guarded && uint64(l0+48)|(m.MemSize.Load()-uint64(l0+48+8)) >= 1<<48 {
			panic(oob{})
		}
		h = *(*int64)(unsafe.Add(b, uint64(l0+48)))
		m.StepsLeft = a - 1
		Fn3483(m, h)
		b = m.M
		a = m.StepsLeft
		if guarded && uint64(l0 - -64) >= m.MaxMem || !guarded && uint64(l0 - -64)|(m.MemSize.Load()-uint64(l0 - -64 + 8)) >= 1<<48 {
			panic(oob{})
		}
		i = *(*int64)(unsafe.Add(b, uint64(l0 - -64)))
		m.StepsLeft = a - 1
		Fn837(m, i)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn3483(m, l0)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn7919(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d int64
	var e int32
	if guarded && uint64(l0+16) >= m.MaxMem || !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(c, uint64(l0+16)))
	m.StepsLeft = a - 1
	d = Fn3514(m, b)
	c = m.M
	a = m.StepsLeft
	e = base.B2i32(d == 0)
	if e|e == 0 {
		base.MemoryFill64(m, b, int32(0), d)
	} else {
	}
	m.StepsLeft = a - 1
	Fn3483(m, b)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn7921(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	var c int32
	m.StepsLeft = a - 1
	b = Fn3514(m, l0)
	a = m.StepsLeft
	c = base.B2i32(b == 0)
	if c|c == 0 {
		base.MemoryFill64(m, l0, int32(0), b)
	} else {
	}
	m.StepsLeft = a - 1
	Fn3483(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn7923(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d int64
	var e int32
	if guarded && uint64(l0+184) >= m.MaxMem || !guarded && uint64(l0+184)|(m.MemSize.Load()-uint64(l0+184+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(c, uint64(l0+184)))
	m.StepsLeft = a - 1
	d = Fn3514(m, b)
	c = m.M
	a = m.StepsLeft
	e = base.B2i32(d == 0)
	if e|e == 0 {
		base.MemoryFill64(m, b, int32(0), d)
	} else {
	}
	m.StepsLeft = a - 1
	Fn3483(m, b)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn7939(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var h, e, b, i, c int64
	var f, g, j int32
	h = m.G0
	e = h - 48
	m.G0 = e
	b = m.G1
	if guarded && uint64(b+1512) >= m.MaxMem || !guarded && uint64(b+1512)|(m.MemSize.Load()-uint64(b+1512+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(d, uint64(b+1512)))
	f = 0
	m.StepsLeft = a - 1
	g = Fn7961(m, i, 1721600, 25, f)
	d = m.M
	a = m.StepsLeft
	if g == f {
		c = b + 44
		if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+4)) >= 1<<48 {
			panic(oob{})
		}
		j = *(*int32)(unsafe.Add(d, uint64(c)))
		*(*int32)(unsafe.Add(d, uint64(c))) = j | 256
	} else {
	}
	m.G0 = e + 48
	m.StepsLeft = a
	return base.B2i32(g == 0) - 1
}
func Fn8042(m *base.Module, l0 int64) int32 {
	a := m.M
	if !guarded && m.MemSize.Load() < uint64(_consts[275]) {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, _consts[276])) = l0
	return 1
}
func Fn8043(m *base.Module, l0 int64) int32 {
	a := m.M
	if !guarded && m.MemSize.Load() < uint64(_consts[277]) {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, _consts[275])) = l0
	return 1
}
func Fn8044(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	a = 1
	if !guarded && m.MemSize.Load() < uint64(_consts[278]) {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, _consts[279])) = uint8(a)
	return a
}
func Fn8060(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b int64
	var e, f int32
	if guarded && uint64(l1+24) >= m.MaxMem || !guarded && uint64(l1+24)|(m.MemSize.Load()-uint64(l1+24+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(l1+24)))
	if d == 0 {
		goto a
	}
	b = d + 48
	e = 1
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+4)) >= 1<<48 {
		panic(oob{})
	}
	f = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(c, uint64(b))), base.Ui32(e)))
	if f != e {
		goto b
	}
	m.StepsLeft = a - 1
	Fn8065(m, d)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn3483(m, d)
	c = m.M
	a = m.StepsLeft
a:
	m.StepsLeft = a
	return 0
b:
	if 0 < f {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8760(m, b, 3)
	c = m.M
	a = m.StepsLeft
	goto a
}
func Fn8083(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	b = 0
	m.StepsLeft = a - 1
	c = Fn8084(m, l0, l1, l2, b, b, b)
	a = m.StepsLeft
	m.StepsLeft = a
	return c
}
func Fn8086(m *base.Module, l0 int64, l1 int64, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, s, t, u, n, v, o, j int32
	var w, b, i, h, x, y, f, e, p, g, q, r, d, z, k int64
	l = 128
	w = m.G0
	b = w + -64
	m.G0 = b
	i = m.G1
	if guarded && uint64(i+1512) >= m.MaxMem || !guarded && uint64(i+1512)|(m.MemSize.Load()-uint64(i+1512+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(i+1512)))
	if h == 0 {
		goto a
	}
	if guarded && uint64(h+128) >= m.MaxMem || !guarded && uint64(h+128)|(m.MemSize.Load()-uint64(h+128+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, uint64(h+128)))
	if !guarded && m.MemSize.Load() < uint64(_consts[280]) {
		panic(oob{})
	}
	y = int64(*(*uint32)(unsafe.Add(a, _consts[281])))
	f = x + y
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, uint64(f)))
	if e == 0 {
		goto a
	}
	if guarded && uint64(e+36) >= m.MaxMem || !guarded && uint64(e+36)|(m.MemSize.Load()-uint64(e+36+4)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int32)(unsafe.Add(a, uint64(e+36)))
	p = base.I64_extend_i32_u(s - 1)
	g = p<<2 + e + 40
	q = p + 1
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+4)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int32)(unsafe.Add(a, uint64(g)))
	if t&l != 0 {
		goto d
	}
	r = q - 1
	if 0 < r {
		g = g - 4
		q = r
		goto c
	}
a:
	j = 0
b:
	m.G0 = b - -64
	m.StepsLeft = c
	return j
d:
	d = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+64)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint64(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint64(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint64(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint64(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint64(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint64(b))) = d
	if f == d {
		j = 0
		goto b
	}
	m.StepsLeft = c - 1
	u = Fn8110(m, e, l, b, 1)
	a = m.M
	c = m.StepsLeft
	n = 0
	z = *(*int64)(unsafe.Add(a, uint64(f)))
	k = 0
	m.StepsLeft = c - 1
	v = Fn8094(m, z, l0, u, b, k, n, k, k)
	a = m.M
	c = m.StepsLeft
	if v != 0 {
		goto e
	}
	o = -13
f:
	j = o
	goto b
e:
	o = n
	goto f
}
func Fn8089(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, s, t, u, n, v, o, j int32
	var w, b, i, h, x, y, f, e, p, g, q, r, d, z, k int64
	l = 4096
	w = m.G0
	b = w + -64
	m.G0 = b
	i = m.G1
	if guarded && uint64(i+1512) >= m.MaxMem || !guarded && uint64(i+1512)|(m.MemSize.Load()-uint64(i+1512+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(i+1512)))
	if h == 0 {
		goto a
	}
	if guarded && uint64(h+128) >= m.MaxMem || !guarded && uint64(h+128)|(m.MemSize.Load()-uint64(h+128+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, uint64(h+128)))
	if !guarded && m.MemSize.Load() < uint64(_consts[280]) {
		panic(oob{})
	}
	y = int64(*(*uint32)(unsafe.Add(a, _consts[281])))
	f = x + y
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, uint64(f)))
	if e == 0 {
		goto a
	}
	if guarded && uint64(e+36) >= m.MaxMem || !guarded && uint64(e+36)|(m.MemSize.Load()-uint64(e+36+4)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int32)(unsafe.Add(a, uint64(e+36)))
	p = base.I64_extend_i32_u(s - 1)
	g = p<<2 + e + 40
	q = p + 1
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+4)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int32)(unsafe.Add(a, uint64(g)))
	if t&l != 0 {
		goto d
	}
	r = q - 1
	if 0 < r {
		g = g - 4
		q = r
		goto c
	}
a:
	j = 0
b:
	m.G0 = b - -64
	m.StepsLeft = c
	return j
d:
	d = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+64)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint64(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint64(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint64(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint64(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint64(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint64(b))) = d
	if f == d {
		j = 0
		goto b
	}
	m.StepsLeft = c - 1
	u = Fn8110(m, e, l, b, 1)
	a = m.M
	c = m.StepsLeft
	n = 0
	z = *(*int64)(unsafe.Add(a, uint64(f)))
	k = 0
	m.StepsLeft = c - 1
	v = Fn8094(m, z, l0, u, b, k, n, k, k)
	a = m.M
	c = m.StepsLeft
	if v != 0 {
		goto e
	}
	o = -13
f:
	j = o
	goto b
e:
	o = n
	goto f
}
func Fn8090(m *base.Module, l0 int64, l1 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, s, t, u, n, v, o, j int32
	var w, b, i, h, x, y, f, e, p, g, q, r, d, z, k int64
	l = 32
	w = m.G0
	b = w + -64
	m.G0 = b
	i = m.G1
	if guarded && uint64(i+1512) >= m.MaxMem || !guarded && uint64(i+1512)|(m.MemSize.Load()-uint64(i+1512+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(i+1512)))
	if h == 0 {
		goto a
	}
	if guarded && uint64(h+128) >= m.MaxMem || !guarded && uint64(h+128)|(m.MemSize.Load()-uint64(h+128+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, uint64(h+128)))
	if !guarded && m.MemSize.Load() < uint64(_consts[280]) {
		panic(oob{})
	}
	y = int64(*(*uint32)(unsafe.Add(a, _consts[281])))
	f = x + y
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, uint64(f)))
	if e == 0 {
		goto a
	}
	if guarded && uint64(e+36) >= m.MaxMem || !guarded && uint64(e+36)|(m.MemSize.Load()-uint64(e+36+4)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int32)(unsafe.Add(a, uint64(e+36)))
	p = base.I64_extend_i32_u(s - 1)
	g = p<<2 + e + 40
	q = p + 1
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+4)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int32)(unsafe.Add(a, uint64(g)))
	if t&l != 0 {
		goto d
	}
	r = q - 1
	if 0 < r {
		g = g - 4
		q = r
		goto c
	}
a:
	j = 0
b:
	m.G0 = b - -64
	m.StepsLeft = c
	return j
d:
	d = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+64)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint64(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint64(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint64(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint64(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint64(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint64(b))) = d
	if f == d {
		j = 0
		goto b
	}
	m.StepsLeft = c - 1
	u = Fn8110(m, e, l, b, 1)
	a = m.M
	c = m.StepsLeft
	n = 0
	z = *(*int64)(unsafe.Add(a, uint64(f)))
	k = 0
	m.StepsLeft = c - 1
	v = Fn8094(m, z, l0, u, b, k, n, k, k)
	a = m.M
	c = m.StepsLeft
	if v != 0 {
		goto e
	}
	o = -13
f:
	j = o
	goto b
e:
	o = n
	goto f
}
func Fn8091(m *base.Module, l0 int64, l1 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, s, t, u, n, v, o, j int32
	var w, b, i, h, x, y, f, e, p, g, q, r, d, z, k int64
	l = 16
	w = m.G0
	b = w + -64
	m.G0 = b
	i = m.G1
	if guarded && uint64(i+1512) >= m.MaxMem || !guarded && uint64(i+1512)|(m.MemSize.Load()-uint64(i+1512+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(i+1512)))
	if h == 0 {
		goto a
	}
	if guarded && uint64(h+128) >= m.MaxMem || !guarded && uint64(h+128)|(m.MemSize.Load()-uint64(h+128+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, uint64(h+128)))
	if !guarded && m.MemSize.Load() < uint64(_consts[280]) {
		panic(oob{})
	}
	y = int64(*(*uint32)(unsafe.Add(a, _consts[281])))
	f = x + y
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, uint64(f)))
	if e == 0 {
		goto a
	}
	if guarded && uint64(e+36) >= m.MaxMem || !guarded && uint64(e+36)|(m.MemSize.Load()-uint64(e+36+4)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int32)(unsafe.Add(a, uint64(e+36)))
	p = base.I64_extend_i32_u(s - 1)
	g = p<<2 + e + 40
	q = p + 1
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+4)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int32)(unsafe.Add(a, uint64(g)))
	if t&l != 0 {
		goto d
	}
	r = q - 1
	if 0 < r {
		g = g - 4
		q = r
		goto c
	}
a:
	j = 0
b:
	m.G0 = b - -64
	m.StepsLeft = c
	return j
d:
	d = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+64)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint64(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint64(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint64(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint64(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint64(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint64(b))) = d
	if f == d {
		j = 0
		goto b
	}
	m.StepsLeft = c - 1
	u = Fn8110(m, e, l, b, 1)
	a = m.M
	c = m.StepsLeft
	n = 0
	z = *(*int64)(unsafe.Add(a, uint64(f)))
	k = 0
	m.StepsLeft = c - 1
	v = Fn8094(m, z, l0, u, b, k, n, k, k)
	a = m.M
	c = m.StepsLeft
	if v != 0 {
		goto e
	}
	o = -13
f:
	j = o
	goto b
e:
	o = n
	goto f
}
func Fn8092(m *base.Module, l0 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, s, t, u, n, v, o, j int32
	var w, b, i, h, x, y, f, e, p, g, q, r, d, z, k int64
	l = 16384
	w = m.G0
	b = w + -64
	m.G0 = b
	i = m.G1
	if guarded && uint64(i+1512) >= m.MaxMem || !guarded && uint64(i+1512)|(m.MemSize.Load()-uint64(i+1512+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(i+1512)))
	if h == 0 {
		goto a
	}
	if guarded && uint64(h+128) >= m.MaxMem || !guarded && uint64(h+128)|(m.MemSize.Load()-uint64(h+128+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, uint64(h+128)))
	if !guarded && m.MemSize.Load() < uint64(_consts[280]) {
		panic(oob{})
	}
	y = int64(*(*uint32)(unsafe.Add(a, _consts[281])))
	f = x + y
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, uint64(f)))
	if e == 0 {
		goto a
	}
	if guarded && uint64(e+36) >= m.MaxMem || !guarded && uint64(e+36)|(m.MemSize.Load()-uint64(e+36+4)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int32)(unsafe.Add(a, uint64(e+36)))
	p = base.I64_extend_i32_u(s - 1)
	g = p<<2 + e + 40
	q = p + 1
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+4)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int32)(unsafe.Add(a, uint64(g)))
	if t&l != 0 {
		goto d
	}
	r = q - 1
	if 0 < r {
		g = g - 4
		q = r
		goto c
	}
a:
	j = 0
b:
	m.G0 = b - -64
	m.StepsLeft = c
	return j
d:
	d = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+64)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint64(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint64(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint64(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint64(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint64(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint64(b))) = d
	if f == d {
		j = 0
		goto b
	}
	m.StepsLeft = c - 1
	u = Fn8110(m, e, l, b, 1)
	a = m.M
	c = m.StepsLeft
	n = 0
	z = *(*int64)(unsafe.Add(a, uint64(f)))
	k = 0
	m.StepsLeft = c - 1
	v = Fn8094(m, z, l0, u, b, k, n, k, k)
	a = m.M
	c = m.StepsLeft
	if v != 0 {
		goto e
	}
	o = -13
f:
	j = o
	goto b
e:
	o = n
	goto f
}
func Fn8140(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int64
	b = 12065512
	if !guarded && m.MemSize.Load() < uint64(_consts[282]) {
		panic(oob{})
	}
	c = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(m.M, _consts[283])), base.Ui64(int64(-256))))
	if c&-253 == 258 {
		m.StepsLeft = a - 1
		Fn1518(m, b)
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn8141(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	a := m.M
	var b, d, c int64
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(a, uint64(l2)))
	*(*int64)(unsafe.Add(a, uint64(l2))) = d + 1
	if b != 2246720 {
		c = b
	} else {
		c = 0
	}
	return c
}
func Fn8143(m *base.Module) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn8126(m, 1014487, 495600, 0, -1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn8149(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d int64
	b = l0 - 56
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(b)))
	m.StepsLeft = a - 1
	m.T0[d].(func(*base.Module, int64))(m, b)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn8158(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn8161(m, l0, 1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn8160(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn8161(m, l0, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn8182(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+44) >= m.MaxMem || !guarded && uint64(l0+44)|(m.MemSize.Load()-uint64(l0+44+4)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, uint64(l0+44)))
	return a << 4
}
func Fn8186(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+8) >= m.MaxMem || !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+2)) >= 1<<48 {
		panic(oob{})
	}
	a = int32(*(*uint16)(unsafe.Add(b, uint64(l0+8))))
	return a + 6
}
func Fn8189(m *base.Module, l0 int64) int64 {
	b := m.M
	var a, c int64
	if guarded && uint64(l0+16) >= m.MaxMem || !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+16)))
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(a)))
	return c - 648
}
func Fn8202(m *base.Module, l0 int64) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, b, c, f, g, h int64
	var i int32
	e = 0
	i = 0
	base.MemoryFill64(m, l0+648, i, int64(544))
	b = l0 + 1144
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b))) = b
	if !guarded && uint64(l0+1152)|(m.MemSize.Load()-uint64(l0+1152+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+1152))) = b
	c = l0 + 864
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c))) = c
	*(*int64)(unsafe.Add(a, uint64(l0+872))) = c
	f = l0 + 912
	*(*int64)(unsafe.Add(a, uint64(f))) = f
	*(*int64)(unsafe.Add(a, uint64(l0+920))) = f
	g = l0 + 880
	*(*int64)(unsafe.Add(a, uint64(g))) = g
	*(*int64)(unsafe.Add(a, uint64(l0+888))) = g
	*(*int64)(unsafe.Add(a, uint64(l0+1008))) = e
	*(*int64)(unsafe.Add(a, uint64(l0+1000))) = 141733920768
	h = l0 + 896
	*(*int64)(unsafe.Add(a, uint64(h))) = h
	*(*int64)(unsafe.Add(a, uint64(l0+904))) = h
	m.StepsLeft = d - 1
	Fn1507(m, l0+1112)
	a = m.M
	d = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(l0+1064))) = e
	*(*int64)(unsafe.Add(a, uint64(l0+1056))) = e
	*(*int32)(unsafe.Add(a, uint64(l0+1108))) = i
	m.StepsLeft = d
	return
}
func Fn8207(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn4418(m, l0+648)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn8218(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+782) >= m.MaxMem || !guarded && uint64(l0+782)|(m.MemSize.Load()-uint64(l0+782+1)) >= 1<<48 {
		panic(oob{})
	}
	a = int32(*(*uint8)(unsafe.Add(b, uint64(l0+782))))
	return int32(1) << (uint(a) % 32)
}
func Fn8223(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn5028(m, l1, 3866)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn8226(m *base.Module, l0 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, l, g, e, h, v, n, i, w, d, x, y, z, f int64
	var A, o, p, j, k, B, q, r, C, D, s, t int32
	u = m.G0
	c = u - 176
	m.G0 = c
	l = 32
	base.MemoryFill64(m, c+l, int32(0), int64(136))
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+176)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+168)) = 3866
	A = 1
	*(*uint8)(unsafe.Add(a, uint64(c)+52)) = uint8(A)
	g = l0 + 36
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+4)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int32)(unsafe.Add(a, uint64(g)))
	e = l0 + l
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+4)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int32)(unsafe.Add(a, uint64(e)))
	if uint32(o) <= uint32(p) {
		goto b
	}
c:
	*(*int64)(unsafe.Add(a, uint64(c+16))) = 291261
	*(*int32)(unsafe.Add(a, uint64(c)+8)) = 1487
	*(*int64)(unsafe.Add(a, uint64(c))) = 291237
	m.StepsLeft = b - 1
	Fn1568(m, 291208, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn424(m, 291279, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b
	return
a:
	f = *(*int64)(unsafe.Add(a, uint64(c)+32))
	if f != 0 {
		goto e
	}
f:
	m.G0 = c + 176
	goto d
b:
	h = l0 + 24
	j = o
	k = p
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint64(e))) = k - j
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, uint64(h)))
	n = v + base.I64_extend_i32_u(j)
	*(*int64)(unsafe.Add(a, uint64(h))) = n
	if j == k {
		goto h
	}
	i = 8
	if guarded && uint64(l0+i) >= m.MaxMem || !guarded && uint64(l0+i)|(m.MemSize.Load()-uint64(l0+i+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, uint64(l0+i)))
	m.StepsLeft = b - 1
	d = Fn16459(m, w+i, n)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, uint64(d)))
	if x&64 != 0 {
		goto i
	}
	q = 1
j:
	*(*int32)(unsafe.Add(a, uint64(g))) = q
	if d == 0 {
		goto a
	}
	r = 1
	if !guarded && uint64(d+52)|(m.MemSize.Load()-uint64(d+52+4)) >= 1<<48 {
		panic(oob{})
	}
	C = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(d+52))), base.Ui32(r)))
	if C == r {
		goto k
	}
l:
	D = *(*int32)(unsafe.Add(a, uint64(e)))
	*(*int32)(unsafe.Add(a, uint64(c)+48)) = D
	*(*int64)(unsafe.Add(a, uint64(c)+40)) = d
	m.StepsLeft = b - 1
	Fn5041(m, c+32)
	a = m.M
	b = m.StepsLeft
	y = *(*int64)(unsafe.Add(a, uint64(d)))
	if base.I32_wrap_i64(y)&1 == 0 {
		goto m
	}
n:
	s = *(*int32)(unsafe.Add(a, uint64(g)))
	t = *(*int32)(unsafe.Add(a, uint64(e)))
	if uint32(s) <= uint32(t) {
		j = s
		k = t
		goto g
	}
	goto c
h:
	*(*int32)(unsafe.Add(a, uint64(l0+36))) = 0
	goto a
i:
	if !guarded && uint64(d+120)|(m.MemSize.Load()-uint64(d+120+4)) >= 1<<48 {
		panic(oob{})
	}
	B = *(*int32)(unsafe.Add(a, uint64(d+120)))
	q = B
	goto j
k:
	m.StepsLeft = b - 1
	Fn2824(m, d)
	a = m.M
	b = m.StepsLeft
	goto l
m:
	z = *(*int64)(unsafe.Add(a, uint64(d)))
	if z&8 == 0 {
		goto a
	}
	goto n
e:
	if guarded && uint64(f - -64) >= m.MaxMem || !guarded && uint64(f - -64)|(m.MemSize.Load()-uint64(f - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f - -64))) = 2237
	m.StepsLeft = b - 1
	Fn8250(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8313(m, f)
	a = m.M
	b = m.StepsLeft
	goto f
}
func Fn8240(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn8272(m, 12065632, 4, 64, 5)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn8262(m *base.Module, l0 int64) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, j, l, h, b, d, n, f, i, g int64
	var k, o int32
	_ = o
	if guarded && uint64(l0+72) >= m.MaxMem || !guarded && uint64(l0+72)|(m.MemSize.Load()-uint64(l0+72+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, uint64(l0+72)))
	j = e + 8
	m.StepsLeft = c - 1
	l = Fn1533(m, j)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+4)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int32)(unsafe.Add(a, uint64(e)))
	if k != -1 {
		*(*int32)(unsafe.Add(a, uint64(e))) = k + 1
	} else {
	}
	h = e + 16
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(h)))
	if b != h {
		d = 8
		if guarded && uint64(b-d) >= m.MaxMem || !guarded && uint64(b-d)|(m.MemSize.Load()-uint64(b-d+8)) >= 1<<48 {
			panic(oob{})
		}
		n = *(*int64)(unsafe.Add(a, uint64(b-d)))
		m.StepsLeft = c - 1
		o = Fn1058(m, n, 3, 0)
		a = m.M
		c = m.StepsLeft
		if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
			panic(oob{})
		}
		f = *(*int64)(unsafe.Add(a, uint64(b)))
		i = b + d
		if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
			panic(oob{})
		}
		g = *(*int64)(unsafe.Add(a, uint64(i)))
		if guarded && uint64(f+d) >= m.MaxMem || !guarded && uint64(f+d)|(m.MemSize.Load()-uint64(f+d+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(f+d))) = g
		if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(g))) = f
		*(*int64)(unsafe.Add(a, uint64(b))) = b
		*(*int64)(unsafe.Add(a, uint64(i))) = b
	} else {
	}
	m.StepsLeft = c - 1
	Fn1536(m, j, l)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c
	return
}
func Fn8292(m *base.Module, l0 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e := m.M
	var c, f, d, a int64
	c = 0
	f = m.G0
	d = 16
	a = f - d
	m.G0 = a
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(e, uint64(a)+8)) = c
	m.StepsLeft = b - 1
	Fn1592(m, 499270, c)
	e = m.M
	b = m.StepsLeft
	m.G0 = a + d
	m.StepsLeft = b
	return 1
}
func Fn8293(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn3483(m, l0-24)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn8360(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d := m.M
	var c, f, a int64
	var g, e int32
	c = 0
	f = m.G0
	a = f - 16
	m.G0 = a
	if base.B2i32(l1&4095 == c)&base.B2i32(l1 != c) == 0 {
		if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(d, uint64(a))) = l1
		m.StepsLeft = b - 1
		Fn427(m, 343872, 757, 343942, a)
		d = m.M
		b = m.StepsLeft
		e = 0
	} else {
		if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(d, uint64(a)+8)) = c
		m.StepsLeft = b - 1
		g = Fn16432(m, l1, 4096, 503928, c)
		d = m.M
		b = m.StepsLeft
		e = g
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return base.I64_extend_i32_s(e)
}
func Fn8384(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	return l2
}
func Fn8394(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int64
	if guarded && uint64(l0+224) >= m.MaxMem || !guarded && uint64(l0+224)|(m.MemSize.Load()-uint64(l0+224+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+224)))
	return base.B2i32(a == 3980)
}
func Fn8400(m *base.Module, l0 int64, l1 int32) {
	a := m.M
	if guarded && uint64(l0+40) >= m.MaxMem || !guarded && uint64(l0+40)|(m.MemSize.Load()-uint64(l0+40+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0+40))) = l1
	return
}
func Fn8408(m *base.Module, l0 int64) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, F, k, p, v, q, r, w, x, y, s, G, z, A, H, I int32
	var J, B, K, L, N, O, P, Q, R, S int32
	var g, C, T, d, U, t, V, e, l, h, n, W, o, f, X, b int64
	var i, Y, D, j, Z, E int64
	u = 0
	g = l0 + 80
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+2)) >= 1<<48 {
		panic(oob{})
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint64(g))))
	if F != 0 {
		goto b
	}
c:
	V = m.G0
	e = V - 32
	m.G0 = e
	if guarded && uint64(l0+20) >= m.MaxMem || !guarded && uint64(l0+20)|(m.MemSize.Load()-uint64(l0+20+1)) >= 1<<48 {
		panic(oob{})
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint64(l0+20))))
	if I&16 != 0 {
		goto d
	}
e:
	if guarded && uint64(l0+18) >= m.MaxMem || !guarded && uint64(l0+18)|(m.MemSize.Load()-uint64(l0+18+1)) >= 1<<48 {
		panic(oob{})
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint64(l0+18))))
	if L&128 != 0 {
		goto f
	}
g:
	m.StepsLeft = c - 1
	Fn8252(m, l0)
	a = m.M
	c = m.StepsLeft
a:
	m.G0 = e + 32
	m.StepsLeft = c
	return
b:
	if guarded {
		if uint64(l0)+32 >= m.MaxMem {
			panic(oob{})
		}
	}
	k = u
	p = u
	C = 0
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !guarded && uint64(l0+32)|(m.MemSize.Load()-uint64(l0+32+8)) >= 1<<48 {
		panic(oob{})
	}
	T = *(*int64)(unsafe.Add(a, uint64(l0+32)))
	d = T + base.I64_extend_i32_u(p)<<4
	if k != 0 {
		goto i
	}
	if guarded && uint64(d+12) >= m.MaxMem || !guarded && uint64(d+12)|(m.MemSize.Load()-uint64(d+12+4)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int32)(unsafe.Add(a, uint64(d+12)))
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	U = *(*int64)(unsafe.Add(a, uint64(d)))
	q = 4096 - v&4095
	t = U + base.I64_extend_i32_u(int32(uint32(v)>>12))<<6
j:
	if guarded && uint64(d+8) >= m.MaxMem || !guarded && uint64(d+8)|(m.MemSize.Load()-uint64(d+8+4)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int32)(unsafe.Add(a, uint64(d+8)))
	w = 0
	m.StepsLeft = c - 1
	Fn3427(m, t, w)
	a = m.M
	c = m.StepsLeft
	x = r - k
	if uint32(q) < uint32(x) {
		goto k
	}
	y = x
l:
	s = k + y
	G = base.B2i32(s == r)
	if s == r {
		goto m
	}
	z = s
n:
	A = G + p
	H = int32(*(*uint16)(unsafe.Add(a, uint64(g))))
	if uint32(A) < uint32(H) {
		k = z
		p = A
		C = t
		goto h
	}
	goto c
i:
	q = 4096
	t = C - -64
	goto j
k:
	y = q
	goto l
m:
	z = w
	goto n
o:
	if guarded && uint64(e+16) >= m.MaxMem || !guarded && uint64(e+16)|(m.MemSize.Load()-uint64(e+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e+16))) = 497344
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e)+8)) = 845
	*(*int64)(unsafe.Add(a, uint64(e))) = 497288
	m.StepsLeft = c - 1
	Fn1568(m, 497300, e)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn424(m, 497339, 0)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	l = l0 + 84
	if !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+4)) >= 1<<48 {
		panic(oob{})
	}
	J = *(*int32)(unsafe.Add(a, uint64(l)))
	if J == 0 {
		goto o
	}
	B = 1
	K = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(l))), base.Ui32(B)))
	if K != B {
		goto a
	}
	goto e
f:
	h = m.G1
	if guarded && uint64(h+12) >= m.MaxMem || !guarded && uint64(h+12)|(m.MemSize.Load()-uint64(h+12+4)) >= 1<<48 {
		panic(oob{})
	}
	n = int64(*(*uint32)(unsafe.Add(a, uint64(h+12))))
	if guarded && uint64(n<<3+12018992) >= m.MaxMem || !guarded && uint64(n<<3+12018992)|(m.MemSize.Load()-uint64(n<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	W = *(*int64)(unsafe.Add(a, uint64(n<<3+12018992)))
	if !guarded && uint64(l0+88)|(m.MemSize.Load()-uint64(l0+88+8)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	f = 16
	if guarded && uint64(o+f) >= m.MaxMem || !guarded && uint64(o+f)|(m.MemSize.Load()-uint64(o+f+8)) >= 1<<48 {
		panic(oob{})
	}
	X = *(*int64)(unsafe.Add(a, uint64(o+f)))
	b = W + X
	if guarded && uint64(b+20) >= m.MaxMem || !guarded && uint64(b+20)|(m.MemSize.Load()-uint64(b+20+4)) >= 1<<48 {
		panic(oob{})
	}
	N = *(*int32)(unsafe.Add(a, uint64(b+20)))
	if guarded && uint64(b+f) >= m.MaxMem || !guarded && uint64(b+f)|(m.MemSize.Load()-uint64(b+f+4)) >= 1<<48 {
		panic(oob{})
	}
	O = *(*int32)(unsafe.Add(a, uint64(b+f)))
	if 256 < uint32(N+O) {
		goto p
	}
	i = h + 8
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+4)) >= 1<<48 {
		panic(oob{})
	}
	P = *(*int32)(unsafe.Add(a, uint64(i)))
	if P&520093952 == 0 {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint64(i)))
	if R&251658240 != 0 {
		j = b + 8
		if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
			panic(oob{})
		}
		Z = *(*int64)(unsafe.Add(a, uint64(j)))
		if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(l0))) = Z
		*(*int64)(unsafe.Add(a, uint64(j))) = l0
		E = b + 20
		S = *(*int32)(unsafe.Add(a, uint64(E)))
		*(*int32)(unsafe.Add(a, uint64(E))) = S + 1
		goto a
	}
p:
	goto g
q:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	Y = *(*int64)(unsafe.Add(a, uint64(b)))
	if guarded && uint64(l0+8) >= m.MaxMem || !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+8))) = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0))) = Y
	*(*int64)(unsafe.Add(a, uint64(b))) = l0
	D = b + 16
	Q = *(*int32)(unsafe.Add(a, uint64(D)))
	*(*int32)(unsafe.Add(a, uint64(D))) = Q + 1
	goto a
}
func Fn8410(m *base.Module, l0 int64) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var p, c, i, f, j, q, k, e, r, b, g, s, l, h, t, n int64
	var u, v, o, w, x, y, z, A, B, C, D int32
	p = m.G0
	c = p - 32
	m.G0 = c
	if guarded && uint64(l0+20) >= m.MaxMem || !guarded && uint64(l0+20)|(m.MemSize.Load()-uint64(l0+20+1)) >= 1<<48 {
		panic(oob{})
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint64(l0+20))))
	if u&16 != 0 {
		goto b
	}
c:
	if guarded && uint64(l0+18) >= m.MaxMem || !guarded && uint64(l0+18)|(m.MemSize.Load()-uint64(l0+18+1)) >= 1<<48 {
		panic(oob{})
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint64(l0+18))))
	if x&128 != 0 {
		goto d
	}
e:
	m.StepsLeft = d - 1
	Fn8252(m, l0)
	a = m.M
	d = m.StepsLeft
a:
	m.G0 = c + 32
	m.StepsLeft = d
	return
f:
	if guarded && uint64(c+16) >= m.MaxMem || !guarded && uint64(c+16)|(m.MemSize.Load()-uint64(c+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+16))) = 497344
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+8)) = 845
	*(*int64)(unsafe.Add(a, uint64(c))) = 497288
	m.StepsLeft = d - 1
	Fn1568(m, 497300, c)
	a = m.M
	d = m.StepsLeft
	m.StepsLeft = d - 1
	Fn424(m, 497339, 0)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = l0 + 84
	if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+4)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int32)(unsafe.Add(a, uint64(i)))
	if v == 0 {
		goto f
	}
	o = 1
	w = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(i))), base.Ui32(o)))
	if w != o {
		goto a
	}
	goto c
d:
	f = m.G1
	if guarded && uint64(f+12) >= m.MaxMem || !guarded && uint64(f+12)|(m.MemSize.Load()-uint64(f+12+4)) >= 1<<48 {
		panic(oob{})
	}
	j = int64(*(*uint32)(unsafe.Add(a, uint64(f+12))))
	if guarded && uint64(j<<3+12018992) >= m.MaxMem || !guarded && uint64(j<<3+12018992)|(m.MemSize.Load()-uint64(j<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(a, uint64(j<<3+12018992)))
	if !guarded && uint64(l0+88)|(m.MemSize.Load()-uint64(l0+88+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	e = 16
	if guarded && uint64(k+e) >= m.MaxMem || !guarded && uint64(k+e)|(m.MemSize.Load()-uint64(k+e+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(a, uint64(k+e)))
	b = q + r
	if guarded && uint64(b+20) >= m.MaxMem || !guarded && uint64(b+20)|(m.MemSize.Load()-uint64(b+20+4)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int32)(unsafe.Add(a, uint64(b+20)))
	if guarded && uint64(b+e) >= m.MaxMem || !guarded && uint64(b+e)|(m.MemSize.Load()-uint64(b+e+4)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int32)(unsafe.Add(a, uint64(b+e)))
	if 256 < uint32(y+z) {
		goto g
	}
	g = f + 8
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+4)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int32)(unsafe.Add(a, uint64(g)))
	if A&520093952 == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint64(g)))
	if C&251658240 != 0 {
		h = b + 8
		if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
			panic(oob{})
		}
		t = *(*int64)(unsafe.Add(a, uint64(h)))
		if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(l0))) = t
		*(*int64)(unsafe.Add(a, uint64(h))) = l0
		n = b + 20
		D = *(*int32)(unsafe.Add(a, uint64(n)))
		*(*int32)(unsafe.Add(a, uint64(n))) = D + 1
		goto a
	}
g:
	goto e
h:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(a, uint64(b)))
	if guarded && uint64(l0+8) >= m.MaxMem || !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+8))) = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0))) = s
	*(*int64)(unsafe.Add(a, uint64(b))) = l0
	l = b + 16
	B = *(*int32)(unsafe.Add(a, uint64(l)))
	*(*int32)(unsafe.Add(a, uint64(l))) = B + 1
	goto a
}
func Fn8415(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn8416(m, l0, l1, l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return base.B2i32(b != 0)
}
func Fn8424(m *base.Module) int32 {
	b := m.M
	var a int32
	a = 1
	if !guarded && m.MemSize.Load() < uint64(_consts[284]) {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, _consts[285])) = uint8(a)
	return 0
}
func Fn8450(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	var d int32
	_ = d
	if !guarded && m.MemSize.Load() < uint64(_consts[286]) {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, _consts[287]))
	m.StepsLeft = a - 1
	d = Fn733(m, 16, c, l0+496, 0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn8476(m *base.Module, l0 int64) {
	d := m.M
	var b, c, e, a int64
	var f int32
	b = m.G1
	if guarded && uint64(b+12) >= m.MaxMem || !guarded && uint64(b+12)|(m.MemSize.Load()-uint64(b+12+4)) >= 1<<48 {
		panic(oob{})
	}
	c = int64(*(*uint32)(unsafe.Add(d, uint64(b+12))))
	if guarded && uint64(c<<3+12018992) >= m.MaxMem || !guarded && uint64(c<<3+12018992)|(m.MemSize.Load()-uint64(c<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(d, uint64(c<<3+12018992)))
	a = e + 115648
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+4)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int32)(unsafe.Add(d, uint64(a)))
	*(*int32)(unsafe.Add(d, uint64(a))) = f | base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(int32(4)))%64))
	return
}
func Fn8484(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int64
	c = l0 + -64
	if c != 0 {
		if guarded && uint64(l0+-8) >= m.MaxMem || !guarded && uint64(l0+-8)|(m.MemSize.Load()-uint64(l0+-8+8)) >= 1<<48 {
			panic(oob{})
		}
		d = *(*int64)(unsafe.Add(b, uint64(l0+-8)))
		m.StepsLeft = a - 1
		Fn3483(m, d)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn3483(m, c)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn8509(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	if guarded && uint64(l0-8) >= m.MaxMem || !guarded && uint64(l0-8)|(m.MemSize.Load()-uint64(l0-8+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l0-8)))
	m.StepsLeft = a - 1
	Fn16290(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn8582(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	return 0
}
func Fn8583(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) {
	return
}
func Fn8584(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	a = 1
	if !guarded && m.MemSize.Load() < uint64(_consts[288]) {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, _consts[289])) = uint8(a)
	return a
}
func Fn8599(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int64
	if guarded && uint64(l1+16) >= m.MaxMem || !guarded && uint64(l1+16)|(m.MemSize.Load()-uint64(l1+16+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l1+16)))
	m.StepsLeft = a - 1
	d = m.T0[c].(func(*base.Module, int64, int64) int64)(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return d
}
func Fn8607(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn8286(m, 2252256)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn8633(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn8286(m, 2252544)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn8643(m *base.Module, l0 int64) {
	a := m.M
	if guarded && uint64(l0+184) >= m.MaxMem || !guarded && uint64(l0+184)|(m.MemSize.Load()-uint64(l0+184+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+184))) = -1
	return
}
func Fn8761(m *base.Module, l0 int64) int32 {
	var a, b int32
	a = 1
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	b = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(m.M, uint64(l0))), base.Ui32(a), base.Ui32(int32(0))))
	return base.B2i32(b == a)
}
func Fn8842(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int64, l6 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var f, g, h, b, c, i, j, d, e int64
	f = 0
	g = l2
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	h = Fn8723(m, l0, l1, g)
	a = m.StepsLeft
	if uint64(l1) <= uint64(h) {
		goto d
	}
	b = (h+f)&-1 - f
	c = b + base.I64_extend_i32_u(l3)
	if uint64(l1) < uint64(c) {
		goto e
	}
	i = b & -64
	m.StepsLeft = a - 1
	j = Fn8724(m, l0+int64(uint64(b)>>3)&2305843009213693944, c-i)
	a = m.StepsLeft
	d = j + i
	if uint64(d) < uint64(c) {
		goto f
	}
a:
	e = b
b:
	m.StepsLeft = a
	return e
d:
	e = l1
	goto b
e:
	e = l1
	goto b
f:
	if uint64(b) <= uint64(d) {
		g = d + 1
		goto c
	}
	goto a
	goto a
}
func Fn8865(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+8) >= m.MaxMem || !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+8)))
	return a
}
func Fn8866(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+16) >= m.MaxMem || !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+16)))
	return a
}
func Fn8884(m *base.Module, l0 int64) int32 {
	return base.B2i32(18446744073709551496 < uint64(l0))
}
func Fn8888(m *base.Module, l0 int64) int32 {
	var a, b int32
	a = 0
	if 18446744073709551497 <= uint64(l0) {
		b = a - base.I32_wrap_i64(l0)
	} else {
		b = a
	}
	return b
}
func Fn8971(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, d, b, e int64
	c = 12068776
	d = 0
	b = m.G1
	if !guarded && m.MemSize.Load() < uint64(_consts[290]) {
		panic(oob{})
	}
	e = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(m.M, _consts[291])), base.Ui64(b), base.Ui64(d)))
	if e != b {
		m.StepsLeft = a - 1
		Fn1492(m, c)
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn8978(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	return 0
}
func Fn8997(m *base.Module, l0 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = m.Unkernel.Wasm_driver_fb_mode(m)
	a = m.StepsLeft
	m.StepsLeft = a
	return base.I64_extend_i32_u(b)
}
func Fn9004(m *base.Module, l0 int64) {
	var a int32
	_ = a
	if !guarded && m.MemSize.Load() < uint64(_consts[292]) {
		panic(oob{})
	}
	a = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(m.M, _consts[293])), base.Ui32(int32(1))))
	return
}
func Fn9005(m *base.Module, l0 int64) {
	var a int32
	_ = a
	if !guarded && m.MemSize.Load() < uint64(_consts[292]) {
		panic(oob{})
	}
	a = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(m.M, _consts[293])), base.Ui32(int32(1))))
	return
}
func Fn9038(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+564) >= m.MaxMem || !guarded && uint64(l0+564)|(m.MemSize.Load()-uint64(l0+564+1)) >= 1<<48 {
		panic(oob{})
	}
	a = int32(*(*uint8)(unsafe.Add(b, uint64(l0+564))))
	return a
}
func Fn9045(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn1659(m, 10)
	a = m.StepsLeft
	if b != 0 {
		m.StepsLeft = a - 1
		Fn1667(m, b)
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn9050(m *base.Module, l0 int64) int64 {
	var a int64
	if l0 == 0 {
		a = 544075
	} else {
		a = l0 + 312
	}
	return a
}
func Fn9054(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn9055(m, l0, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9058(m *base.Module, l0 int64, l1 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int64
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l0)))
	m.StepsLeft = a - 1
	d = Fn9064(m, c, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return d
}
func Fn9070(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn9055(m, l0-528, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9077(m *base.Module, l0 int64, l1 int32, l2 int64) int64 {
	var a int64
	if l1 == 21520 {
		a = -25
	} else {
		a = -5
	}
	return a
}
func Fn9085(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, s, d, l, t, u, v, w, b, f, h, j, i, x, e, y int64
	var z, A int64
	var n, B, C, o, p, q, k, g int32
	r = 544680
	s = m.G0
	d = s - 48
	m.G0 = d
	if !guarded && m.MemSize.Load() < uint64(_consts[294]) {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, _consts[295]))
	t = *(*int64)(unsafe.Add(a, _consts[296]))
	if t != 0 {
		goto d
	}
	if l == 0 {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, _consts[297]))
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+24)) = v
	*(*int64)(unsafe.Add(a, uint64(d)+16)) = 656321
	m.StepsLeft = c - 1
	Fn1568(m, 656336, d+16)
	a = m.M
	c = m.StepsLeft
	g = -22
a:
	m.G0 = d + 48
	m.StepsLeft = c
	return g
b:
	if !guarded && m.MemSize.Load() < uint64(_consts[130]) {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, _consts[131]))
	m.StepsLeft = c - 1
	b = Fn3508(m, w, 3520, 400)
	a = m.M
	c = m.StepsLeft
	if b == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn16273(m, b+152, 4876, 4877)
	a = m.M
	c = m.StepsLeft
	f = b + 104
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f))) = f
	if !guarded && uint64(b+112)|(m.MemSize.Load()-uint64(b+112+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+112))) = f
	h = b + 296
	if h != -24 {
		goto f
	}
g:
	if !guarded && uint64(b+312)|(m.MemSize.Load()-uint64(b+312+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+312))) = 0
	*(*int64)(unsafe.Add(a, uint64(h))) = h
	*(*int64)(unsafe.Add(a, uint64(b+304))) = h
	m.StepsLeft = c - 1
	Fn1487(m, b+120)
	a = m.M
	c = m.StepsLeft
	x = *(*int64)(unsafe.Add(a, _consts[297]))
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d))) = x
	e = b + 24
	m.StepsLeft = c - 1
	o = Fn10030(m, e, 656376, d)
	a = m.M
	c = m.StepsLeft
	if o != 0 {
		k = o
		goto c
	}
	if !guarded && uint64(b+392)|(m.MemSize.Load()-uint64(b+392+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+392))) = r
	if guarded && uint64(b - -64) >= m.MaxMem || !guarded && uint64(b - -64)|(m.MemSize.Load()-uint64(b - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b - -64))) = 656384
	if !guarded && m.MemSize.Load() < uint64(_consts[133]) {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(a, _consts[134]))
	if guarded && uint64(b+56) >= m.MaxMem || !guarded && uint64(b+56)|(m.MemSize.Load()-uint64(b+56+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+56))) = y
	m.StepsLeft = c - 1
	p = Fn16297(m, b)
	a = m.M
	c = m.StepsLeft
	if p != 0 {
		k = p
		goto c
	}
	z = *(*int64)(unsafe.Add(a, _consts[298]))
	m.StepsLeft = c - 1
	q = Fn5875(m, e, z)
	a = m.M
	c = m.StepsLeft
	if q == 0 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn16293(m, e)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int64)(unsafe.Add(a, uint64(e)))
	m.StepsLeft = c - 1
	Fn2969(m, A)
	a = m.M
	c = m.StepsLeft
	k = q
c:
	m.StepsLeft = c - 1
	Fn3483(m, b)
	a = m.M
	c = m.StepsLeft
	g = k
	goto a
d:
	if l != 0 {
		goto b
	}
	u = *(*int64)(unsafe.Add(a, _consts[297]))
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+40)) = u
	*(*int64)(unsafe.Add(a, uint64(d)+32)) = 656321
	m.StepsLeft = c - 1
	Fn1568(m, 656279, d+32)
	a = m.M
	c = m.StepsLeft
	g = -22
	goto a
e:
	g = -12
	goto a
f:
	n = 1
	if !guarded && uint64(b+376)|(m.MemSize.Load()-uint64(b+376+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+376))) = n
	j = b + 328
	*(*int64)(unsafe.Add(a, uint64(j))) = j
	*(*int64)(unsafe.Add(a, uint64(b+336))) = j
	i = b + 380
	if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+1)) >= 1<<48 {
		panic(oob{})
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint64(i))))
	C = B&240 | n
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(C)
	goto g
h:
	g = 0
	goto a
}
func Fn9087(m *base.Module, l0 int64, l1 int64) int64 {
	return -5
}
func Fn9088(m *base.Module, l0 int64, l1 int64) int32 {
	return 349
}
func Fn9089(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	return -25
}
func Fn9110(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	_ = b
	m.StepsLeft = a - 1
	b = Fn9111(m, l0, l1, l2, l3, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9113(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn9111(m, l0, l1, l2, l3, 1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn9130(m *base.Module, l0 int32) int32 {
	return int32(uint32(l0)>>4)&3 + 5
}
func Fn9132(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, d, e, b, f int64
	c = 36
	if 281474976710620 < uint64(l1) {
		b = c
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	e = Fn355(m, l0, l1, c)
	a = m.StepsLeft
	if e == d {
		f = d
		goto b
	}
	b = e
a:
	if b != 0 {
		goto c
	}
d:
	f = b
b:
	m.StepsLeft = a
	return base.I32_wrap_i64(f)
c:
	base.MemoryFill64(m, l0+(c-b), int32(0), b)
	goto d
}
func Fn9133(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, d, c int64
	b = 36
	if 281474976710620 < uint64(l0) {
		c = b
	} else {
		m.StepsLeft = a - 1
		d = Fn356(m, l0, l1, b)
		a = m.StepsLeft
		c = d
	}
	m.StepsLeft = a
	return base.I32_wrap_i64(c)
}
func Fn9136(m *base.Module, l0 int64, l1 int64) int64 {
	c := m.M
	var b, a int64
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(c, uint64(l1)))
	if b < 31 {
		a = l1
	} else {
		a = 0
	}
	return a
}
func Fn9141(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, f, e, g int64
	if guarded && uint64(l0+8) >= m.MaxMem || !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(l0+8)))
	b = d + 48
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	f = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(c, uint64(b))), base.Ui64(int64(-1))))
	if (f-1)&-9223372032559808513 == int64(-9223372036854775807-1) {
		e = d + 56
		m.StepsLeft = a - 1
		g = Fn1533(m, e)
		c = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn9175(m, b)
		c = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn1536(m, e, g)
		c = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn9157(m *base.Module, l0 int64) {
	a := m.M
	if guarded && uint64(l0+124) >= m.MaxMem || !guarded && uint64(l0+124)|(m.MemSize.Load()-uint64(l0+124+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0+124))) = 8192
	return
}
func Fn9159(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int64
	var f, g, h, i, j, k, l int32
	_, _ = f, l
	c = l0 + 16
	m.StepsLeft = a - 1
	f = Fn753(m, c, 2)
	b = m.M
	a = m.StepsLeft
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+1)) >= 1<<48 {
		panic(oob{})
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint64(c))))
	if g&16 == 0 {
	} else {
		d = m.G1
		if guarded && uint64(d+8) >= m.MaxMem || !guarded && uint64(d+8)|(m.MemSize.Load()-uint64(d+8+4)) >= 1<<48 {
			panic(oob{})
		}
		h = *(*int32)(unsafe.Add(b, uint64(d+8)))
		if h&251658240 == 0 {
		} else {
			if !guarded && m.MemSize.Load() < uint64(_consts[38]) {
				panic(oob{})
			}
			i = int32(*(*uint8)(unsafe.Add(b, _consts[41])))
			if i != 0 {
			} else {
				j = 1
				*(*uint8)(unsafe.Add(b, _consts[41])) = uint8(j)
				e = 0
				m.StepsLeft = a - 1
				Fn427(m, 157709, 4587, e, e)
				b = m.M
				a = m.StepsLeft
			}
		}
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[299]) {
		panic(oob{})
	}
	k = int32(*(*uint8)(unsafe.Add(b, _consts[300])))
	if k != 0 {
		m.StepsLeft = a - 1
		l = Fn749(m, c, 1)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a - 1
	Fn755(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9160(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	_ = b
	m.StepsLeft = a - 1
	b = Fn749(m, l0+16, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9173(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, f, j, d, e, k int64
	var g, h, l int32
	_ = l
	c = l0 + 120
	i = 0
	f = m.G1
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	j = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(b, uint64(c))), base.Ui64(f), base.Ui64(i)))
	if j != f {
		goto b
	}
c:
	if l0 == 0 {
		goto a
	}
	g = 1
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	h = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint64(l0))), base.Ui32(g)))
	if h != g {
		goto d
	}
	d = l0 + 528
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(d))) = 4503599625273344
	if !guarded && uint64(l0+552)|(m.MemSize.Load()-uint64(l0+552+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(l0+552))) = 4239
	e = l0 + 536
	*(*int64)(unsafe.Add(b, uint64(e))) = e
	*(*int64)(unsafe.Add(b, uint64(l0+544))) = e
	if !guarded && m.MemSize.Load() < uint64(_consts[274]) {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(b, _consts[273]))
	m.StepsLeft = a - 1
	l = Fn724(m, 16, k, d)
	b = m.M
	a = m.StepsLeft
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn1492(m, c)
	b = m.M
	a = m.StepsLeft
	goto c
d:
	if 0 < h {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8760(m, l0, 3)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn9183(m *base.Module, l0 int64, l1 int32, l2 int32) {
	i := m.StepsLeft
	b := m.M
	var w, f, g, x, y, j, z, J, A, p, K, q, B, k, l, r int32
	var s, n, L, C, d, e, D, N, E, F, h, o, t, O, G, u int32
	var H int32
	var c, a, v, I int64
	_ = J
	w = 0
	if guarded && uint64(l0+264) >= m.MaxMem || !guarded && uint64(l0+264)|(m.MemSize.Load()-uint64(l0+264+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(l0+264))) = l2
	if l2 != 0 {
		f = l1
	} else {
		f = w
	}
	if guarded && uint64(l0+260) >= m.MaxMem || !guarded && uint64(l0+260)|(m.MemSize.Load()-uint64(l0+260+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(l0+260))) = f
	c = l0 + 232
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+4)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int32)(unsafe.Add(b, uint64(c)))
	x = g & -269422608
	*(*int32)(unsafe.Add(b, uint64(c))) = x
	y = base.I32_div_u_s(l1, int32(50))
	j = g & 269418496
	if j != 0 {
		z = y
	} else {
		z = 0
	}
	J = base.B2i32(g&4111 == 4096)
	if g&4111 == 4096 {
		A = z
	} else {
		A = y
	}
	if j != 268435456 {
		p = A
	} else {
		p = 0
	}
	K = base.I32_div_u_s(l2, int32(50))
	if g&4111 == 4096 {
		q = 0
	} else {
		q = K
	}
	B = -1
	if guarded {
		if uint64(_consts[301]) >= m.MaxMem {
			panic(oob{})
		}
	}
	k = w
	l = x
	r = B
	s = B
	a = -124
	v = 0
	for {
		i--
		if i < 0 {
			i = base.StepsOut(m, i)
		}
		if !guarded && uint64(a+547084)|(m.MemSize.Load()-uint64(a+547084+4)) >= 1<<48 {
			panic(oob{})
		}
		n = *(*int32)(unsafe.Add(b, uint64(a+547084)))
		if uint32(n) < uint32(l2-q) {
			d = l
			e = r
		} else {
			if uint32(q+l2) < uint32(n) {
				d = l
				e = r
			} else {
				if !guarded && uint64(a+547212)|(m.MemSize.Load()-uint64(a+547212+4)) >= 1<<48 {
					panic(oob{})
				}
				L = *(*int32)(unsafe.Add(b, uint64(a+547212)))
				C = l | L
				*(*int32)(unsafe.Add(b, uint64(c))) = C
				d = C
				e = k
			}
		}
		if uint32(n) < uint32(f-p) {
			h = d
			o = s
		} else {
			if uint32(p+f) < uint32(n) {
				h = d
				o = s
			} else {
				D = 0
				if base.B2i32(j == D)&base.B2i32(v == base.I64_extend_i32_u(e)) == D {
					if !guarded && uint64(a+547212)|(m.MemSize.Load()-uint64(a+547212+4)) >= 1<<48 {
						panic(oob{})
					}
					N = *(*int32)(unsafe.Add(b, uint64(a+547212)))
					E = d | N<<16
					*(*int32)(unsafe.Add(b, uint64(c))) = E
					F = E
				} else {
					F = d
				}
				h = F
				o = k
			}
		}
		I = a + 4
		if I != 0 {
			k = k + 1
			l = h
			r = e
			s = o
			a = I
			v = v + 1
			continue
		}
		break
		break
	}
	t = -1
	O = base.B2i32(e == t)
	G = (base.B2i32(l2 != f) | base.B2i32(j != 0)) & base.B2i32(o == t)
	if O|G != 0 {
		if e == t {
			u = h | 4096
		} else {
			u = h
		}
		if G != 0 {
			H = u | 268435456
		} else {
			H = u
		}
		*(*int32)(unsafe.Add(b, uint64(l0+232))) = H
	} else {
	}
	m.StepsLeft = i
	return
}
func Fn9185(m *base.Module, l0 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, k, e, r, o, f int32
	var s, c, d, g, h, t, i, p, q, u, l, v, j, w, x, y int64
	var z int64
	_ = x
	n = 22
	k = 0
	s = m.G0
	c = s - 32
	m.G0 = c
	d = m.G1
	g = d + 1608
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(g)))
	if guarded && uint64(h+424) >= m.MaxMem || !guarded && uint64(h+424)|(m.MemSize.Load()-uint64(h+424+8)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(a, uint64(h+424)))
	if t != l0 {
		f = k
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint64(g)))
	if guarded && uint64(i+392) >= m.MaxMem || !guarded && uint64(i+392)|(m.MemSize.Load()-uint64(i+392+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, uint64(i+392)))
	q = l0 + 424
	m.StepsLeft = b - 1
	u = Fn1533(m, q)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(l0+408) >= m.MaxMem || !guarded && uint64(l0+408)|(m.MemSize.Load()-uint64(l0+408+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, uint64(l0+408)))
	m.StepsLeft = b - 1
	Fn1536(m, q, u)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto b
	}
	if l == p {
		goto b
	}
	if !guarded && uint64(d+1624)|(m.MemSize.Load()-uint64(d+1624+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, uint64(d+1624)))
	e = 21
	if base.I32_wrap_i64(int64(uint64(v)>>(uint(base.I64_extend_i32_u(e))%64)))&1 == 0 {
		goto c
	}
d:
	f = 0
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return f
b:
	if l != 0 {
		f = k
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn9051(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	z = Fn9050(m, l0)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(c+16) >= m.MaxMem || !guarded && uint64(c+16)|(m.MemSize.Load()-uint64(c+16+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c+16))) = n
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = z
	*(*int64)(unsafe.Add(a, uint64(c))) = y
	m.StepsLeft = b - 1
	Fn1568(m, 547212, c)
	a = m.M
	b = m.StepsLeft
	f = k
	goto a
e:
	m.StepsLeft = b - 1
	r = Fn456(m)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto f
	}
	o = -5
g:
	f = o
	goto a
c:
	j = *(*int64)(unsafe.Add(a, uint64(d+1616)))
	if guarded && uint64(j+base.I64_extend_i32_s(e)<<5+32) >= m.MaxMem || !guarded && uint64(j+base.I64_extend_i32_s(e)<<5+32)|(m.MemSize.Load()-uint64(j+base.I64_extend_i32_s(e)<<5+32+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, uint64(j+base.I64_extend_i32_s(e)<<5+32)))
	if w != 1 {
		goto e
	}
	goto d
f:
	m.StepsLeft = b - 1
	Fn589(m, p, n, 1)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	x = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(d))), base.Ui64(int64(2))))
	o = -512
	goto g
}
func Fn9192(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64) int64 {
	return -95
}
func Fn9193(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	return -95
}
func Fn9200(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	if guarded && uint64(l0+24) >= m.MaxMem || !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l0+24)))
	m.StepsLeft = a - 1
	Fn9166(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9221(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn424(m, 548536, 0)
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9230(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn3141(m, 0, 0, 1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9233(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, A, c, t, u, B, e, k, f, g, v, w, C, h, l, i int64
	var j, x, D int64
	var E, F, G, o, p, y, q, H, I, J, r, s, z, n int32
	_, _, _, _, _, _ = E, F, G, H, I, J
	d = 0
	A = m.G0
	c = A - 32
	m.G0 = c
	m.StepsLeft = a - 1
	t = Fn1964(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn2035(m, d, 195680, d)
	b = m.M
	a = m.StepsLeft
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+20)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(c)+16)) = 8
	m.StepsLeft = a - 1
	Fn2035(m, d, 195707, c+16)
	b = m.M
	a = m.StepsLeft
	*(*int64)(unsafe.Add(b, uint64(c))) = t
	m.StepsLeft = a - 1
	Fn2035(m, d, 195736, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn2035(m, d, 195755, d)
	b = m.M
	a = m.StepsLeft
	u = d
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[122]) {
		panic(oob{})
	}
	B = int64(*(*uint16)(unsafe.Add(b, _consts[46])))
	e = B & (int64(-1) << (uint(u) % 64))
	if e != 0 {
		goto b
	}
c:
	w = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int64(*(*uint16)(unsafe.Add(b, _consts[46])))
	h = C & (int64(-1) << (uint(w) % 64))
	if h != 0 {
		goto e
	}
f:
	m.G0 = c + 32
	m.StepsLeft = a
	return
b:
	k = 0
	E = base.B2i32(e&255 == k)
	if e&255 == k {
		goto g
	}
	f = e
h:
	F = base.B2i32(f&15 == 0)
	if f&15 == 0 {
		goto i
	}
	g = f
j:
	G = base.B2i32(g&3 == 0)
	if g&3 == 0 {
		goto k
	}
	v = g
l:
	if e&255 == k {
		goto m
	}
	o = 0
n:
	if f&15 == 0 {
		goto o
	}
	p = o
p:
	if g&3 == 0 {
		goto q
	}
	y = p
r:
	q = base.I32_wrap_i64(v)&1 | y ^ 1
	m.StepsLeft = a - 1
	Fn2036(m, k, q, t)
	b = m.M
	a = m.StepsLeft
	if uint32(q) < 15 {
		u = base.I64_extend_i32_u(q) + 1
		goto a
	}
	goto c
g:
	f = int64(uint64(e) >> 8)
	goto h
i:
	g = int64(uint64(f) >> 4)
	goto j
k:
	v = int64(uint64(g) >> 2)
	goto l
m:
	o = 8
	goto n
o:
	p = o | 4
	goto p
q:
	y = p | 2
	goto r
e:
	l = 0
	H = base.B2i32(h&255 == l)
	if h&255 == l {
		goto s
	}
	i = h
t:
	I = base.B2i32(i&15 == 0)
	if i&15 == 0 {
		goto u
	}
	j = i
v:
	J = base.B2i32(j&3 == 0)
	if j&3 == 0 {
		goto w
	}
	x = j
x:
	if h&255 == l {
		goto y
	}
	r = 0
z:
	if i&15 == 0 {
		goto A
	}
	s = r
B:
	if j&3 == 0 {
		goto C
	}
	z = s
D:
	n = base.I32_wrap_i64(x)&1 | z ^ 1
	m.StepsLeft = a - 1
	D = Fn2165(m, n)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn2037(m, l, D, n)
	b = m.M
	a = m.StepsLeft
	if uint32(n) < 15 {
		w = base.I64_extend_i32_u(n) + 1
		goto d
	}
	goto f
s:
	i = int64(uint64(h) >> 8)
	goto t
u:
	j = int64(uint64(i) >> 4)
	goto v
w:
	x = int64(uint64(j) >> 2)
	goto x
y:
	r = 8
	goto z
A:
	s = r | 4
	goto B
C:
	z = s | 2
	goto D
}
func Fn9234(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var e, a, d, f int64
	var g int32
	_ = g
	if !guarded && m.MemSize.Load() < uint64(_consts[67]) {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(c, _consts[302]))
	m.StepsLeft = b - 1
	a = Fn3508(m, e, 2080, 32)
	c = m.M
	b = m.StepsLeft
	if a != 0 {
		if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(c, uint64(a))) = 4503599625273344
		if !guarded && uint64(a+24)|(m.MemSize.Load()-uint64(a+24+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(c, uint64(a+24))) = 2166
		d = a + 8
		*(*int64)(unsafe.Add(c, uint64(d))) = d
		*(*int64)(unsafe.Add(c, uint64(a+16))) = d
		f = *(*int64)(unsafe.Add(c, _consts[273]))
		m.StepsLeft = b - 1
		g = Fn724(m, 16, f, a)
		c = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn9237(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn1113(m, 2)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9243(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	var e int64
	_ = d
	c = 1
	if guarded && uint64(l0-116) >= m.MaxMem || !guarded && uint64(l0-116)|(m.MemSize.Load()-uint64(l0-116+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(l0-116))) = uint8(c)
	if !guarded && m.MemSize.Load() < uint64(_consts[274]) {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(b, _consts[273]))
	m.StepsLeft = a - 1
	d = Fn724(m, 16, e, 1724912)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9247(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn1607(m, 2255352)
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn9258(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	if guarded && uint64(l0+568) >= m.MaxMem || !guarded && uint64(l0+568)|(m.MemSize.Load()-uint64(l0+568+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l0+568)))
	m.StepsLeft = a - 1
	Fn9166(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9270(m *base.Module, l0 int32, l1 int64, l2 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn259(m, 1, l1, l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn9282(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn9283(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9342(m *base.Module, l0 int64) {
	b := m.M
	var a int32
	a = 1
	if guarded && uint64(l0+565) >= m.MaxMem || !guarded && uint64(l0+565)|(m.MemSize.Load()-uint64(l0+565+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(l0+565))) = uint8(a)
	return
}
func Fn9359(m *base.Module, l0 int64, l1 int64, l2 int32) int64 {
	b := m.M
	var a int64
	a = 0
	if guarded && uint64(l0+104) >= m.MaxMem || !guarded && uint64(l0+104)|(m.MemSize.Load()-uint64(l0+104+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(l0+104))) = a
	return a
}
func Fn9360(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	return l2
}
func Fn9366(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	return -28
}
func Fn9379(m *base.Module, l0 int64) int32 {
	e := m.M
	var b, f, g, c, d, a int32
	b = -22
	if l0 == 0 {
		a = b
		goto a
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	f = int32(*(*uint8)(unsafe.Add(e, uint64(l0))))
	switch f - 48 {
	case 0, 20, 22, 30, 52, 54, 62:
		goto c
	case 1, 21, 36, 41, 53, 68, 73:
		d = 1
		goto b
	default:
		a = b
	case 31, 63:
		goto d
	}
a:
	return a
b:
	if !guarded && m.MemSize.Load() < uint64(_consts[303]) {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(e, _consts[304])) = uint8(d)
	a = 0
	goto a
d:
	if !guarded && uint64(l0+1)|(m.MemSize.Load()-uint64(l0+1+1)) >= 1<<48 {
		panic(oob{})
	}
	g = int32(*(*uint8)(unsafe.Add(e, uint64(l0+1))))
	c = base.I32_rotl(g-70, int32(29))
	if 5 < uint32(c) {
		a = b
		goto a
	}
	if int32(base.Ui32(int32(51))>>(uint(c)%32))&1 == 0 {
		a = b
		goto a
	}
	d = base.I32_wrap_i64(int64(base.Ui64(int64(1099511628032)) >> (uint(base.I64_extend_i32_u(c<<3)) % 64)))
	goto b
c:
	d = 0
	goto b
}
func Fn9380(m *base.Module, l0 int64) int32 {
	e := m.M
	var b, f, g, c, d, a int32
	b = -22
	if l0 == 0 {
		a = b
		goto a
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	f = int32(*(*uint8)(unsafe.Add(e, uint64(l0))))
	switch f - 48 {
	case 0, 20, 22, 30, 52, 54, 62:
		goto c
	case 1, 21, 36, 41, 53, 68, 73:
		d = 1
		goto b
	default:
		a = b
	case 31, 63:
		goto d
	}
a:
	return a
b:
	if !guarded && m.MemSize.Load() < uint64(_consts[305]) {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(e, _consts[303])) = uint8(d)
	a = 0
	goto a
d:
	if !guarded && uint64(l0+1)|(m.MemSize.Load()-uint64(l0+1+1)) >= 1<<48 {
		panic(oob{})
	}
	g = int32(*(*uint8)(unsafe.Add(e, uint64(l0+1))))
	c = base.I32_rotl(g-70, int32(29))
	if 5 < uint32(c) {
		a = b
		goto a
	}
	if int32(base.Ui32(int32(51))>>(uint(c)%32))&1 == 0 {
		a = b
		goto a
	}
	d = base.I32_wrap_i64(int64(base.Ui64(int64(1099511628032)) >> (uint(base.I64_extend_i32_u(c<<3)) % 64)))
	goto b
c:
	d = 0
	goto b
}
func Fn9392(m *base.Module, l0 int64, l1 int64) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, q, b, g, r, e, i, l, j, n, s, h, t, f, u, v int64
	var d, o, p int64
	var w, x int32
	_ = x
	k = 0
	q = m.G0
	b = q + -64
	m.G0 = b
	g = l1 + 24
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(a, uint64(g)))
	if r == k {
		goto c
	}
	e = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+64)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint64(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint64(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint64(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint64(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint64(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint64(b))) = e
	i = k
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l = 64
	m.StepsLeft = c - 1
	j = Fn8693(m, b, l, l1)
	a = m.M
	c = m.StepsLeft
	n = 2261096
	m.StepsLeft = c - 1
	s = Fn1533(m, n)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn8814(m, 2260976, b, j)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1536(m, n, s)
	a = m.M
	c = m.StepsLeft
	h = j + i
	if j != l {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint64(g)))
	if t == 0 {
		goto a
	}
	if h&4032 != 0 {
		i = h
		goto b
	}
	f = m.G1
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(a, uint64(f)))
	if u&4 != 0 {
		goto d
	}
e:
	v = *(*int64)(unsafe.Add(a, uint64(f)))
	if v&2 != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	x = Fn1109(m)
	a = m.M
	c = m.StepsLeft
	i = h
	goto b
f:
	m.StepsLeft = c
	return p
c:
	p = 0
g:
	m.G0 = b - -64
	goto f
h:
	d = 0
	*(*int64)(unsafe.Add(a, uint64(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint64(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint64(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint64(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint64(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint64(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint64(b))) = d
	if h == d {
		goto i
	}
	o = h
j:
	p = o
	goto g
a:
	goto h
d:
	if !guarded && uint64(f+44)|(m.MemSize.Load()-uint64(f+44+4)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int32)(unsafe.Add(a, uint64(f+44)))
	if w&8388608 == 0 {
		goto a
	}
	goto e
i:
	o = -14
	goto j
}
func Fn9396(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, d, p, f, e, q, g, c, i, r, h, s, t, u, k, v int64
	var w int64
	var o, x, y, z, l, A, B, C, D, j int32
	_, _, _, _ = s, t, A, C
	n = 12070584
	if l2 == 0 {
		goto c
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[306]) {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(b, _consts[307]))
	m.StepsLeft = a - 1
	k = Fn3490(m, u, 3264)
	b = m.M
	a = m.StepsLeft
	if k == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	v = Fn4279(m, l0, l1, n, k)
	b = m.M
	a = m.StepsLeft
	if v == 0 {
		goto e
	}
	w = *(*int64)(unsafe.Add(b, _consts[307]))
	m.StepsLeft = a - 1
	Fn3513(m, w, k)
	b = m.M
	a = m.StepsLeft
	j = 0
a:
	m.StepsLeft = a
	return j
c:
	o = 0
	m.StepsLeft = a - 1
	Fn1532(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1532(m, 12033672)
	b = m.M
	a = m.StepsLeft
	if !guarded && m.MemSize.Load() < uint64(_consts[308]) {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(b, _consts[309]))
	if d == 0 {
		l = o
		goto b
	}
	if guarded && uint64(d+24) >= m.MaxMem || !guarded && uint64(d+24)|(m.MemSize.Load()-uint64(d+24+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(b, uint64(d+24)))
	if l1 != p {
		goto f
	}
	g = n
	c = d
g:
	m.StepsLeft = a - 1
	Fn1546(m, c)
	b = m.M
	a = m.StepsLeft
	if guarded && uint64(c+24) >= m.MaxMem || !guarded && uint64(c+24)|(m.MemSize.Load()-uint64(c+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(c+24))) = 0
	x = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(c))) = uint8(x)
	i = m.G3
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+4)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int32)(unsafe.Add(b, uint64(i)))
	if y != 0 {
		goto h
	}
	m.G2 = 1
i:
	r = *(*int64)(unsafe.Add(b, uint64(c+16)))
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(g))) = r
	m.StepsLeft = a - 1
	Fn3108(m, c+32, c)
	b = m.M
	a = m.StepsLeft
	h = l1 + 40
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+4)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int32)(unsafe.Add(b, uint64(h)))
	*(*int32)(unsafe.Add(b, uint64(h))) = z & -8193
	l = 1
b:
	s = 0
	A = int32(base.AtomicRmwAddLane(unsafe.Add(b, _consts[310]), 65535, base.Ui32(int32(1))))
	B = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[54]))))
	if B != 0 {
		goto j
	}
k:
	t = 0
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+2)) >= 1<<48 {
		panic(oob{})
	}
	C = int32(base.AtomicRmwAddLane(unsafe.Add(b, uint64(l1)), 65535, base.Ui32(int32(1))))
	D = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[54]))))
	if D != 0 {
		goto l
	}
m:
	j = l
	goto a
f:
	f = d
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if guarded && uint64(f+16) >= m.MaxMem || !guarded && uint64(f+16)|(m.MemSize.Load()-uint64(f+16+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(b, uint64(f+16)))
	if e == 0 {
		l = o
		goto b
	}
	if guarded && uint64(e+24) >= m.MaxMem || !guarded && uint64(e+24)|(m.MemSize.Load()-uint64(e+24+8)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(b, uint64(e+24)))
	if q != l1 {
		f = e
		goto n
	}
	g = f + 16
	c = e
	goto g
h:
	m.StepsLeft = a - 1
	Fn166(m)
	b = m.M
	a = m.StepsLeft
	goto i
j:
	m.StepsLeft = a - 1
	Fn227(m, 12033672)
	b = m.M
	a = m.StepsLeft
	goto k
l:
	m.StepsLeft = a - 1
	Fn227(m, l1)
	b = m.M
	a = m.StepsLeft
	goto m
d:
	j = -12
	goto a
e:
	j = 1
	goto a
}
func Fn9408(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, d, b, e int64
	c = 12070664
	d = 0
	b = m.G1
	if !guarded && m.MemSize.Load() < uint64(_consts[311]) {
		panic(oob{})
	}
	e = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(m.M, _consts[312])), base.Ui64(b), base.Ui64(d)))
	if e != b {
		m.StepsLeft = a - 1
		Fn1492(m, c)
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn9409(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	a := m.M
	var b, d, c int64
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(a, uint64(l2)))
	*(*int64)(unsafe.Add(a, uint64(l2))) = d + 1
	if b != 2261328 {
		c = b
	} else {
		c = 0
	}
	return c
}
func Fn9462(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn9463(m, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9481(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn9482(m, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9487(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0)))
	return a + 12
}
func Fn9491(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+28) >= m.MaxMem || !guarded && uint64(l0+28)|(m.MemSize.Load()-uint64(l0+28+1)) >= 1<<48 {
		panic(oob{})
	}
	a = int32(*(*uint8)(unsafe.Add(b, uint64(l0+28))))
	return a
}
func Fn9492(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+29) >= m.MaxMem || !guarded && uint64(l0+29)|(m.MemSize.Load()-uint64(l0+29+1)) >= 1<<48 {
		panic(oob{})
	}
	a = int32(*(*uint8)(unsafe.Add(b, uint64(l0+29))))
	return a
}
func Fn9557(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, h, d, p, k, f, l, n, e, g, i int64
	var q, r, s, t, j int32
	o = m.G0
	c = o - 16
	m.G0 = c
	if guarded && uint64(l0+56) >= m.MaxMem || !guarded && uint64(l0+56)|(m.MemSize.Load()-uint64(l0+56+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(l0+56)))
	if guarded && uint64(h+168) >= m.MaxMem || !guarded && uint64(h+168)|(m.MemSize.Load()-uint64(h+168+4)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int32)(unsafe.Add(a, uint64(h+168)))
	if !guarded && uint64(l0+112)|(m.MemSize.Load()-uint64(l0+112+4)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int32)(unsafe.Add(a, uint64(l0+112)))
	if q&r&2 == 0 {
		j = -95
	} else {
		m.StepsLeft = b - 1
		d = Fn9555(m, l0, l1, l2)
		a = m.M
		b = m.StepsLeft
		if 18446744073709547521 <= uint64(d) {
			j = base.I32_wrap_i64(d)
		} else {
			if l0 != 0 {
				if guarded && uint64(l0+8) >= m.MaxMem || !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
					panic(oob{})
				}
				p = *(*int64)(unsafe.Add(a, uint64(l0+8)))
				k = p
			} else {
				k = 0
			}
			f = d + 24
			if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+4)) >= 1<<48 {
				panic(oob{})
			}
			s = *(*int32)(unsafe.Add(a, uint64(f)))
			if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+4)) >= 1<<48 {
				panic(oob{})
			}
			*(*int32)(unsafe.Add(a, uint64(c))) = s
			m.StepsLeft = b - 1
			Fn9709(m, k, 2, 612584, c)
			a = m.M
			b = m.StepsLeft
			t = *(*int32)(unsafe.Add(a, uint64(f)))
			if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+4)) >= 1<<48 {
				panic(oob{})
			}
			*(*int32)(unsafe.Add(a, uint64(l1))) = t
			l = l2 + 160
			m.StepsLeft = b - 1
			Fn1488(m, l)
			a = m.M
			b = m.StepsLeft
			n = 144
			e = l2 + n
			if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
				panic(oob{})
			}
			g = *(*int64)(unsafe.Add(a, uint64(e)))
			i = d + n
			if guarded && uint64(g+8) >= m.MaxMem || !guarded && uint64(g+8)|(m.MemSize.Load()-uint64(g+8+8)) >= 1<<48 {
				panic(oob{})
			}
			*(*int64)(unsafe.Add(a, uint64(g+8))) = i
			if !guarded && uint64(d+152)|(m.MemSize.Load()-uint64(d+152+8)) >= 1<<48 {
				panic(oob{})
			}
			*(*int64)(unsafe.Add(a, uint64(d+152))) = e
			*(*int64)(unsafe.Add(a, uint64(i))) = g
			*(*int64)(unsafe.Add(a, uint64(e))) = i
			m.StepsLeft = b - 1
			Fn1491(m, l)
			a = m.M
			b = m.StepsLeft
			j = 0
		}
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return j
}
func Fn9567(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e int64
	if guarded && uint64(l0+1488) >= m.MaxMem || !guarded && uint64(l0+1488)|(m.MemSize.Load()-uint64(l0+1488+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(l0+1488)))
	b = d + 64
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(c, uint64(b)))
	if e != b {
		m.StepsLeft = a - 1
		Fn427(m, 622799, 966, 622824, 0)
		c = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn9601(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	var a int32
	a = 0
	base.MemoryFill64(m, l1, a, int64(248))
	return a
}
func Fn9628(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn9627(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9646(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l0 != 0 {
		m.StepsLeft = a - 1
		Fn3483(m, l0)
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn9684(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn9683(m, l0, l1, l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn9703(m *base.Module, l0 int64, l1 int64) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var a, e, d, f, g, i, j, h int64
	if guarded && uint64(l0+16) >= m.MaxMem || !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+16)))
	m.StepsLeft = c - 1
	e = Fn16396(m, l1)
	b = m.M
	c = m.StepsLeft
	d = a + 24
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(b, uint64(d)))
	if guarded && uint64(a+8) >= m.MaxMem || !guarded && uint64(a+8)|(m.MemSize.Load()-uint64(a+8+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(b, uint64(a+8)))
	if uint64(e+f) < uint64(g) {
		if e != 0 {
			if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
				panic(oob{})
			}
			i = *(*int64)(unsafe.Add(b, uint64(a)))
			base.MemoryCopy64(m, i+f, l1, e)
		} else {
		}
		j = *(*int64)(unsafe.Add(b, uint64(a+24)))
		h = j + e
	} else {
		h = g
	}
	*(*int64)(unsafe.Add(b, uint64(d))) = h
	m.StepsLeft = c
	return
}
func Fn9722(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l0 != 0 {
		m.StepsLeft = a - 1
		Fn9634(m, l0)
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn9723(m *base.Module, l0 int64) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var i, a, j, d, k int64
	var l, n, f, g, e, h int32
	i = m.G0
	a = i - 16
	m.G0 = a
	if guarded && uint64(l0+24) >= m.MaxMem || !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(c, uint64(l0+24)))
	if j == 0 {
		goto a
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int32)(unsafe.Add(c, uint64(l0)))
	d = l0 + 16
	n = *(*int32)(unsafe.Add(c, uint64(d)))
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(c, uint64(a)+4)) = n
	*(*int32)(unsafe.Add(c, uint64(a))) = l
	k = 0
	f = 0
	m.StepsLeft = b - 1
	Fn9709(m, k, f, 624514, a)
	c = m.M
	b = m.StepsLeft
	g = 1
	e = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(c, uint64(d))), base.Ui32(g)))
	if e == f {
		goto b
	}
	if 0 <= e+1|e {
		goto a
	}
	h = g
c:
	m.StepsLeft = b - 1
	Fn8760(m, d, h)
	c = m.M
	b = m.StepsLeft
a:
	m.G0 = a + 16
	m.StepsLeft = b
	return l0
b:
	h = 2
	goto c
}
func Fn9758(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	var d int32
	_ = d
	if guarded && uint64(l1-16) >= m.MaxMem || !guarded && uint64(l1-16)|(m.MemSize.Load()-uint64(l1-16+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l1-16)))
	m.StepsLeft = a - 1
	d = Fn1058(m, c, 3, 0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9773(m *base.Module, l0 int64, l1 int64, l2 int32) int32 {
	return 0
}
func Fn9774(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d := m.M
	var c, f, a int64
	var g, e int32
	c = 0
	f = m.G0
	a = f - 16
	m.G0 = a
	if base.B2i32(l2&4095 == c)&base.B2i32(l2 != c) == 0 {
		if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(d, uint64(a))) = l2
		m.StepsLeft = b - 1
		Fn427(m, 343872, 757, 343942, a)
		d = m.M
		b = m.StepsLeft
		e = 0
	} else {
		if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(d, uint64(a)+8)) = c
		m.StepsLeft = b - 1
		g = Fn16432(m, l2, 4096, 630677, c)
		d = m.M
		b = m.StepsLeft
		e = g
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return base.I64_extend_i32_s(e)
}
func Fn9783(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+332) >= m.MaxMem || !guarded && uint64(l0+332)|(m.MemSize.Load()-uint64(l0+332+4)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, uint64(l0+332)))
	return base.B2i32(a != 0)
}
func Fn9807(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn9806(m, l0-16)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9814(m *base.Module, l0 int64, l1 int32, l2 int64) int32 {
	return -22
}
func Fn9816(m *base.Module, l0 int64, l1 int32, l2 int64) int32 {
	return 0
}
func Fn9827(m *base.Module, l0 int64) int32 {
	var p uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, D, c, E, f, g, F, v, G, h, H, d, w, I, x, e int64
	var r, l, y, i, J, z int64
	var A, j, s, n, B, k, t, o, C, u int32
	q = 0
	D = m.G0
	c = D - 48
	m.G0 = c
	if guarded && uint64(l0+240) >= m.MaxMem || !guarded && uint64(l0+240)|(m.MemSize.Load()-uint64(l0+240+8)) >= 1<<48 {
		panic(oob{})
	}
	E = *(*int64)(unsafe.Add(a, uint64(l0+240)))
	if E != q {
		goto c
	}
d:
	e = l0 + 380
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+4)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int32)(unsafe.Add(a, uint64(e)))
	if A != 0 {
		goto e
	}
f:
	n = 0
g:
	if n+1|n < 0 {
		goto h
	}
i:
	if n != 0 {
		u = 0
		goto a
	}
	r = l0 + 376
	B = *(*int32)(unsafe.Add(a, uint64(r)))
	if B != 0 {
		goto j
	}
k:
	o = 0
l:
	if o+1|o < 0 {
		goto m
	}
n:
	if o != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	l = Fn9579(m, l0)
	a = m.M
	b = m.StepsLeft
	if 18446744073709547521 <= uint64(l) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint64(l0+376))) = 1
	*(*int64)(unsafe.Add(a, uint64(l0+368))) = l
b:
	*(*int32)(unsafe.Add(a, uint64(e))) = 1
	u = 0
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return u
c:
	f = l0 + 8
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(a, uint64(f)))
	if g != 0 {
		goto p
	}
	v = q
q:
	m.StepsLeft = b - 1
	G = Fn10052(m, v)
	a = m.M
	b = m.StepsLeft
	h = *(*int64)(unsafe.Add(a, uint64(f)))
	if h != 0 {
		goto r
	}
	d = q
s:
	if guarded && uint64(d+80) >= m.MaxMem || !guarded && uint64(d+80)|(m.MemSize.Load()-uint64(d+80+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, uint64(d+80)))
	if w == 0 {
		goto t
	}
	x = w
u:
	if guarded && uint64(c+32) >= m.MaxMem || !guarded && uint64(c+32)|(m.MemSize.Load()-uint64(c+32+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+32))) = 638206
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+24)) = x
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = G
	m.StepsLeft = b - 1
	Fn427(m, 637996, 300, 638035, c+16)
	a = m.M
	b = m.StepsLeft
	goto d
p:
	if guarded && uint64(g+8) >= m.MaxMem || !guarded && uint64(g+8)|(m.MemSize.Load()-uint64(g+8+8)) >= 1<<48 {
		panic(oob{})
	}
	F = *(*int64)(unsafe.Add(a, uint64(g+8)))
	v = F
	goto q
r:
	if guarded && uint64(h+8) >= m.MaxMem || !guarded && uint64(h+8)|(m.MemSize.Load()-uint64(h+8+8)) >= 1<<48 {
		panic(oob{})
	}
	H = *(*int64)(unsafe.Add(a, uint64(h+8)))
	d = H
	goto s
t:
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	I = *(*int64)(unsafe.Add(a, uint64(d)))
	x = I
	goto u
e:
	j = A
v:
	p++
	if p&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint64(e))), base.Ui32(j), base.Ui32(j+1)))
	if s == j {
		n = j
		goto g
	}
	if s != 0 {
		j = s
		goto v
	}
	goto f
h:
	m.StepsLeft = b - 1
	Fn8760(m, e, 0)
	a = m.M
	b = m.StepsLeft
	goto i
j:
	k = B
w:
	p++
	if p&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint64(r))), base.Ui32(k), base.Ui32(k+1)))
	if t == k {
		o = k
		goto l
	}
	if t != 0 {
		k = t
		goto w
	}
	goto k
m:
	m.StepsLeft = b - 1
	Fn8760(m, r, 0)
	a = m.M
	b = m.StepsLeft
	goto n
o:
	y = 0
	if guarded && uint64(l0+8) >= m.MaxMem || !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(a, uint64(l0+8)))
	if i != y {
		goto x
	}
	z = y
y:
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c))) = l
	m.StepsLeft = b - 1
	Fn9709(m, z, 2, 638720, c)
	a = m.M
	b = m.StepsLeft
	C = base.I32_wrap_i64(l)
	if C != 0 {
		u = C
		goto a
	}
	goto b
x:
	if guarded && uint64(i+8) >= m.MaxMem || !guarded && uint64(i+8)|(m.MemSize.Load()-uint64(i+8+8)) >= 1<<48 {
		panic(oob{})
	}
	J = *(*int64)(unsafe.Add(a, uint64(i+8)))
	z = J
	goto y
}
func Fn9838(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn9839(m, l0-96)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9851(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, l int64
	var h, i, j, k int32
	if guarded && uint64(l1+16) >= m.MaxMem || !guarded && uint64(l1+16)|(m.MemSize.Load()-uint64(l1+16+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(b, uint64(l1+16)))
	if e != 0 {
		m.StepsLeft = a - 1
		Fn9634(m, e+24)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	if !guarded && uint64(l1+24)|(m.MemSize.Load()-uint64(l1+24+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(b, uint64(l1+24)))
	if f == 0 {
	} else {
		c = f + 56
		h = 1
		if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+4)) >= 1<<48 {
			panic(oob{})
		}
		i = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint64(c))), base.Ui32(h)))
		if i != h {
			if 0 < i {
			} else {
				m.StepsLeft = a - 1
				Fn8760(m, c, 3)
				b = m.M
				a = m.StepsLeft
			}
		} else {
			m.StepsLeft = a - 1
			Fn10442(m, c)
			b = m.M
			a = m.StepsLeft
		}
	}
	if !guarded && uint64(l1+160)|(m.MemSize.Load()-uint64(l1+160+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(b, uint64(l1+160)))
	if g == 0 {
	} else {
		d = g + 8
		j = 1
		if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+4)) >= 1<<48 {
			panic(oob{})
		}
		k = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint64(d))), base.Ui32(j)))
		if k != j {
			if 0 < k {
			} else {
				m.StepsLeft = a - 1
				Fn8760(m, d, 3)
				b = m.M
				a = m.StepsLeft
			}
		} else {
			m.StepsLeft = a - 1
			Fn797(m, d)
			b = m.M
			a = m.StepsLeft
		}
	}
	l = *(*int64)(unsafe.Add(b, uint64(l1+96)))
	m.StepsLeft = a - 1
	Fn9722(m, l)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn3483(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9855(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, d, c, e, j int64
	var f, g int32
	if guarded && uint64(l1+8) >= m.MaxMem || !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(b, uint64(l1+8)))
	if h != 0 {
		if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
			panic(oob{})
		}
		i = *(*int64)(unsafe.Add(b, uint64(l1)))
		m.StepsLeft = a - 1
		Fn9634(m, i - -64)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	if !guarded && uint64(l1+40)|(m.MemSize.Load()-uint64(l1+40+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(b, uint64(l1+40)))
	if d == 0 {
	} else {
		c = d + 8
		f = 1
		if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+4)) >= 1<<48 {
			panic(oob{})
		}
		g = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint64(c))), base.Ui32(f)))
		if g != f {
			if 0 < g {
			} else {
				m.StepsLeft = a - 1
				Fn8760(m, c, 3)
				b = m.M
				a = m.StepsLeft
			}
		} else {
			m.StepsLeft = a - 1
			Fn797(m, c)
			b = m.M
			a = m.StepsLeft
		}
	}
	if !guarded && uint64(l1+136)|(m.MemSize.Load()-uint64(l1+136+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(b, uint64(l1+136)))
	if e != 0 {
		m.StepsLeft = a - 1
		Fn9806(m, e)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	if !guarded && uint64(l1+152)|(m.MemSize.Load()-uint64(l1+152+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(b, uint64(l1+152)))
	m.StepsLeft = a - 1
	Fn9722(m, j)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn3483(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9882(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn9674(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn3483(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9897(m *base.Module, l0 int64, l1 int32, l2 int64) int32 {
	return base.B2i32(l2 == 0)
}
func Fn9933(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int64
	if guarded && uint64(l0+336) >= m.MaxMem || !guarded && uint64(l0+336)|(m.MemSize.Load()-uint64(l0+336+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+336)))
	return base.B2i32(a == 649552)
}
func Fn9942(m *base.Module, l0 int64, l1 int32) int32 {
	c := m.M
	var b, a int32
	if guarded && uint64(l0+2432) >= m.MaxMem || !guarded && uint64(l0+2432)|(m.MemSize.Load()-uint64(l0+2432+4)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int32)(unsafe.Add(c, uint64(l0+2432)))
	if b != 0 {
		a = 1
	} else {
		a = 2
	}
	return a
}
func Fn9943(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn9466(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn9463(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9946(m *base.Module, l0 int64, l1 int64, l2 int64) {
	return
}
func Fn9975(m *base.Module, l0 int64) int64 {
	return 650976
}
func Fn9976(m *base.Module, l0 int64) int64 {
	return 650987
}
func Fn9981(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int64
	if guarded && uint64(l0+336) >= m.MaxMem || !guarded && uint64(l0+336)|(m.MemSize.Load()-uint64(l0+336+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+336)))
	return base.B2i32(a == 651064)
}
func Fn9986(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, n, f int64
	var g, h, i, j, k, l, o, p int32
	c = l0 + 380
	g = 1
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+4)) >= 1<<48 {
		panic(oob{})
	}
	h = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint64(c))), base.Ui32(g)))
	if h != g {
		goto b
	}
	d = l0 + 376
	i = 1
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+4)) >= 1<<48 {
		panic(oob{})
	}
	j = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint64(d))), base.Ui32(i)))
	if j != i {
		goto c
	}
	e = l0 + 368
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(b, uint64(e)))
	f = l0 + 428
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+1)) >= 1<<48 {
		panic(oob{})
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint64(f))))
	l = 1
	m.StepsLeft = a - 1
	Fn9580(m, l0, n, k&l, int32(uint32(k&2)>>(uint(l)%32)))
	b = m.M
	a = m.StepsLeft
	*(*int64)(unsafe.Add(b, uint64(e))) = 0
	o = int32(*(*uint8)(unsafe.Add(b, uint64(f))))
	p = o & 252
	*(*uint8)(unsafe.Add(b, uint64(f))) = uint8(p)
a:
	m.StepsLeft = a
	return
b:
	if 0 < h {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8760(m, c, 3)
	b = m.M
	a = m.StepsLeft
	goto a
c:
	if 0 < j {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8760(m, d, 3)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn9987(m *base.Module, l0 int64) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, l, b, n, e, f, o, i, p, g, q, d, j, r, k, s int64
	var t, u, v int64
	h = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	if guarded && uint64(l0+240) >= m.MaxMem || !guarded && uint64(l0+240)|(m.MemSize.Load()-uint64(l0+240+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, uint64(l0+240)))
	if n != h {
		e = l0 + 8
		if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
			panic(oob{})
		}
		f = *(*int64)(unsafe.Add(a, uint64(e)))
		if f != 0 {
			if guarded && uint64(f+8) >= m.MaxMem || !guarded && uint64(f+8)|(m.MemSize.Load()-uint64(f+8+8)) >= 1<<48 {
				panic(oob{})
			}
			o = *(*int64)(unsafe.Add(a, uint64(f+8)))
			i = o
		} else {
			i = h
		}
		m.StepsLeft = c - 1
		p = Fn10052(m, i)
		a = m.M
		c = m.StepsLeft
		g = *(*int64)(unsafe.Add(a, uint64(e)))
		if g != 0 {
			if guarded && uint64(g+8) >= m.MaxMem || !guarded && uint64(g+8)|(m.MemSize.Load()-uint64(g+8+8)) >= 1<<48 {
				panic(oob{})
			}
			q = *(*int64)(unsafe.Add(a, uint64(g+8)))
			d = q
		} else {
			d = h
		}
		if guarded && uint64(d+80) >= m.MaxMem || !guarded && uint64(d+80)|(m.MemSize.Load()-uint64(d+80+8)) >= 1<<48 {
			panic(oob{})
		}
		j = *(*int64)(unsafe.Add(a, uint64(d+80)))
		if j == 0 {
			if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
				panic(oob{})
			}
			r = *(*int64)(unsafe.Add(a, uint64(d)))
			k = r
		} else {
			k = j
		}
		if guarded && uint64(b+16) >= m.MaxMem || !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(b+16))) = 638253
		if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+16)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(b)+8)) = k
		*(*int64)(unsafe.Add(a, uint64(b))) = p
		m.StepsLeft = c - 1
		Fn427(m, 637996, 830, 638035, b)
		a = m.M
		c = m.StepsLeft
	} else {
	}
	if guarded && uint64(l0+8) >= m.MaxMem || !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(a, uint64(l0+8)))
	if !guarded && uint64(l0+368)|(m.MemSize.Load()-uint64(l0+368+8)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(a, uint64(l0+368)))
	u = *(*int64)(unsafe.Add(a, uint64(l0+216)))
	m.StepsLeft = c - 1
	v = Fn9702(m, s, t, base.I32_wrap_i64(int64(uint64(u)>>12)))
	a = m.M
	c = m.StepsLeft
	m.G0 = b + 32
	m.StepsLeft = c
	return v
}
func Fn10014(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	return -19
}
func Fn10033(m *base.Module, l0 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var h, b, i, d int64
	var j, e, f, g int32
	if l0 == 0 {
		goto b
	}
	h = m.G0
	b = h - 16
	m.G0 = b
	if l0 == 0 {
		goto a
	}
	if guarded && uint64(l0+60) >= m.MaxMem || !guarded && uint64(l0+60)|(m.MemSize.Load()-uint64(l0+60+1)) >= 1<<48 {
		panic(oob{})
	}
	j = int32(*(*uint8)(unsafe.Add(c, uint64(l0+60))))
	if j&1 == 0 {
		goto c
	}
d:
	d = l0 + 56
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+4)) >= 1<<48 {
		panic(oob{})
	}
	e = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(c, uint64(d))), base.Ui32(int32(1))))
	if e == 0 {
		goto e
	}
	f = 1
	if 0 <= e+f|e {
		goto a
	}
	g = f
f:
	m.StepsLeft = a - 1
	Fn8760(m, d, g)
	c = m.M
	a = m.StepsLeft
a:
	m.G0 = b + 16
	m.StepsLeft = a
	return l0
b:
	m.StepsLeft = a
	return 0
c:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(c, uint64(l0)))
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(c, uint64(b)+8)) = l0
	*(*int64)(unsafe.Add(c, uint64(b))) = i
	m.StepsLeft = a - 1
	Fn427(m, 1027239, 642, 1027253, b)
	c = m.M
	a = m.StepsLeft
	goto d
e:
	g = 2
	goto f
}
func Fn10041(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int64
	if l0 != 0 {
		if guarded && uint64(l0+48) >= m.MaxMem || !guarded && uint64(l0+48)|(m.MemSize.Load()-uint64(l0+48+8)) >= 1<<48 {
			panic(oob{})
		}
		c = *(*int64)(unsafe.Add(b, uint64(l0+48)))
		if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
			panic(oob{})
		}
		d = *(*int64)(unsafe.Add(b, uint64(l1)))
		m.StepsLeft = a - 1
		Fn5814(m, c, d, 0)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn10044(m *base.Module, l0 int64) int32 {
	e := m.M
	var b, f, g, c, d, a int32
	b = -22
	if l0 == 0 {
		a = b
		goto a
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	f = int32(*(*uint8)(unsafe.Add(e, uint64(l0))))
	switch f - 48 {
	case 0, 20, 22, 30, 52, 54, 62:
		goto c
	case 1, 21, 36, 41, 53, 68, 73:
		d = 1
		goto b
	default:
		a = b
	case 31, 63:
		goto d
	}
a:
	return a
b:
	if !guarded && m.MemSize.Load() < uint64(_consts[313]) {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(e, _consts[314])) = uint8(d)
	a = 0
	goto a
d:
	if !guarded && uint64(l0+1)|(m.MemSize.Load()-uint64(l0+1+1)) >= 1<<48 {
		panic(oob{})
	}
	g = int32(*(*uint8)(unsafe.Add(e, uint64(l0+1))))
	c = base.I32_rotl(g-70, int32(29))
	if 5 < uint32(c) {
		a = b
		goto a
	}
	if int32(base.Ui32(int32(51))>>(uint(c)%32))&1 == 0 {
		a = b
		goto a
	}
	d = base.I32_wrap_i64(int64(base.Ui64(int64(1099511628032)) >> (uint(base.I64_extend_i32_u(c<<3)) % 64)))
	goto b
c:
	d = 0
	goto b
}
func Fn10053(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, l, n, o, h, d, p, i, e, v, q, r, f, s, j int64
	var g, w, t, u, x int64
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l1)))
	if guarded && uint64(l0+48) >= m.MaxMem || !guarded && uint64(l0+48)|(m.MemSize.Load()-uint64(l0+48+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(b, uint64(l0+48)))
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(b, uint64(c)))
	if l != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn5788(m, k)
	b = m.M
	a = m.StepsLeft
	h = k
d:
	if !guarded && uint64(c+32)|(m.MemSize.Load()-uint64(c+32+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(b, uint64(c+32)))
	if d == 0 {
		goto a
	}
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(b, uint64(d)))
	if p == 0 {
		goto a
	}
	i = p
	e = d + 8
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(b, uint64(i)))
	q = 0
	m.StepsLeft = a - 1
	Fn5814(m, h, v, q)
	b = m.M
	a = m.StepsLeft
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(b, uint64(e)))
	if r != q {
		i = r
		e = e + 8
		goto e
	}
a:
	if !guarded && uint64(c+40)|(m.MemSize.Load()-uint64(c+40+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(b, uint64(c+40)))
	if f == 0 {
		goto b
	}
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(b, uint64(f)))
	if s == 0 {
		goto b
	}
	j = s
	g = f + 8
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(b, uint64(j)))
	t = 0
	m.StepsLeft = a - 1
	Fn5814(m, h, w, t)
	b = m.M
	a = m.StepsLeft
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(b, uint64(g)))
	if u != t {
		j = u
		g = g + 8
		goto f
	}
b:
	x = *(*int64)(unsafe.Add(b, uint64(c)))
	if x != 0 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	Fn5791(m, h)
	b = m.M
	a = m.StepsLeft
i:
	m.StepsLeft = a
	return
c:
	n = 0
	m.StepsLeft = a - 1
	o = Fn5800(m, k, l, n)
	b = m.M
	a = m.StepsLeft
	if o != n {
		h = o
		goto d
	}
	goto i
g:
	m.StepsLeft = a - 1
	Fn5805(m, h)
	b = m.M
	a = m.StepsLeft
	goto h
}
func Fn10071(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.M
	var b, c int32
	if guarded && uint64(l0+360) >= m.MaxMem || !guarded && uint64(l0+360)|(m.MemSize.Load()-uint64(l0+360+4)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int32)(unsafe.Add(a, uint64(l0+360)))
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+4)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int32)(unsafe.Add(a, uint64(l1)))
	return base.B2i32(b == c)
}
func Fn10097(m *base.Module, l0 int64) int64 {
	c := m.M
	var a, b, d int64
	a = -64
	if guarded && uint64(l0-a) >= m.MaxMem || !guarded && uint64(l0-a)|(m.MemSize.Load()-uint64(l0-a+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(c, uint64(l0-a)))
	if guarded && uint64(b-a) >= m.MaxMem || !guarded && uint64(b-a)|(m.MemSize.Load()-uint64(b-a+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(b-a)))
	return d
}
func Fn10117(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d int64
	_ = d
	if guarded && uint64(l0+96) >= m.MaxMem || !guarded && uint64(l0+96)|(m.MemSize.Load()-uint64(l0+96+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(c, uint64(l0+96)))
	if b == 0 {
	} else {
		m.StepsLeft = a - 1
		d = Fn16291(m, b)
		c = m.M
		a = m.StepsLeft
	}
	m.StepsLeft = a
	return
}
func Fn10118(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b int64
	if guarded && uint64(l0+96) >= m.MaxMem || !guarded && uint64(l0+96)|(m.MemSize.Load()-uint64(l0+96+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(c, uint64(l0+96)))
	if b != 0 {
		m.StepsLeft = a - 1
		Fn16290(m, b)
		c = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn10138(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int64
	if guarded && uint64(l0+40) >= m.MaxMem || !guarded && uint64(l0+40)|(m.MemSize.Load()-uint64(l0+40+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+40)))
	return base.B2i32(a == 655216)
}
func Fn10145(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn10146(m, l0, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn10157(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	if guarded && uint64(l0 - -64) >= m.MaxMem || !guarded && uint64(l0 - -64)|(m.MemSize.Load()-uint64(l0 - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l0 - -64)))
	m.StepsLeft = a - 1
	Fn10155(m, l0, 0, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn10171(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d int64
	_ = d
	if guarded && uint64(l0 - -64) >= m.MaxMem || !guarded && uint64(l0 - -64)|(m.MemSize.Load()-uint64(l0 - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(c, uint64(l0 - -64)))
	if b == 0 {
	} else {
		m.StepsLeft = a - 1
		d = Fn16291(m, b)
		c = m.M
		a = m.StepsLeft
	}
	m.StepsLeft = a
	return
}
func Fn10172(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b int64
	if guarded && uint64(l0 - -64) >= m.MaxMem || !guarded && uint64(l0 - -64)|(m.MemSize.Load()-uint64(l0 - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(c, uint64(l0 - -64)))
	if b != 0 {
		m.StepsLeft = a - 1
		Fn16290(m, b)
		c = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn10183(m *base.Module, l0 int64) int64 {
	b := m.M
	var a, c int64
	if guarded && uint64(l0+368) >= m.MaxMem || !guarded && uint64(l0+368)|(m.MemSize.Load()-uint64(l0+368+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+368)))
	if guarded && uint64(a - -64) >= m.MaxMem || !guarded && uint64(a - -64)|(m.MemSize.Load()-uint64(a - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(a - -64)))
	return c
}
func Fn10191(m *base.Module, l0 int64) int32 {
	return -6
}
func Fn10192(m *base.Module, l0 int64, l1 int64) int32 {
	b := m.M
	var a int64
	if guarded && uint64(l0+104) >= m.MaxMem || !guarded && uint64(l0+104)|(m.MemSize.Load()-uint64(l0+104+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+104)))
	return base.B2i32(a == l1)
}
func Fn10199(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, k, n, o, c, d, f, p, g, q, r int64
	var s, i, t, u, j, v, w, x, y, h, l int32
	_, _ = o, t
	e = l0 + 136
	m.StepsLeft = a - 1
	Fn1532(m, e)
	b = m.M
	a = m.StepsLeft
	if guarded && uint64(l0+128) >= m.MaxMem || !guarded && uint64(l0+128)|(m.MemSize.Load()-uint64(l0+128+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(b, uint64(l0+128)))
	if k == 0 {
		goto b
	}
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(b, uint64(l1)))
	m.StepsLeft = a - 1
	s = Fn16397(m, k, n)
	b = m.M
	a = m.StepsLeft
	i = base.B2i32(s == 0)
c:
	o = 0
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	t = int32(base.AtomicRmwAddLane(unsafe.Add(b, uint64(e)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[53]) {
		panic(oob{})
	}
	u = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[54]))))
	if u != 0 {
		goto d
	}
e:
	if 0 <= i {
		h = i
		goto a
	}
	c = l0 - 16
	if guarded && uint64(l1+152) >= m.MaxMem || !guarded && uint64(l1+152)|(m.MemSize.Load()-uint64(l1+152+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(b, uint64(l1+152)))
	if d != 0 {
		goto f
	}
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(b, uint64(c)))
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(b, uint64(l1)))
	m.StepsLeft = a - 1
	y = Fn16397(m, q, r)
	b = m.M
	a = m.StepsLeft
	h = base.B2i32(y == 0)
a:
	l = h
g:
	m.StepsLeft = a
	return l
b:
	i = -1
	goto c
d:
	m.StepsLeft = a - 1
	Fn227(m, e)
	b = m.M
	a = m.StepsLeft
	goto e
f:
	j = 0
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+1)) >= 1<<48 {
		panic(oob{})
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint64(d))))
	if v == j {
		h = j
		goto a
	}
	if guarded {
		if uint64(l0)+uint64(_consts[315]) >= m.MaxMem {
			panic(oob{})
		}
	}
	f = d
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(b, uint64(c)))
	m.StepsLeft = a - 1
	w = Fn16397(m, p, f)
	b = m.M
	a = m.StepsLeft
	if w == 0 {
		goto i
	}
	g = f + 32
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+1)) >= 1<<48 {
		panic(oob{})
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint64(g))))
	if x != 0 {
		f = g
		goto h
	}
	h = j
	goto a
i:
	if !guarded && uint64(l0+496)|(m.MemSize.Load()-uint64(l0+496+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(l0+496))) = f
	l = base.B2i32(f != 0)
	goto g
}
func Fn10223(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l1)))
	m.StepsLeft = a - 1
	Fn3084(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn10224(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int64
	_ = c
	b = l0 + 40
	if b == 0 {
	} else {
		m.StepsLeft = a - 1
		c = Fn16291(m, b)
		a = m.StepsLeft
	}
	m.StepsLeft = a
	return
}
func Fn10225(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	b = l0 + 40
	if b != 0 {
		m.StepsLeft = a - 1
		Fn16290(m, b)
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn10228(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	return 0
}
func Fn10235(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var f, a, g, d, h, e int64
	var i, j int32
	f = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[316]) {
		panic(oob{})
	}
	i = *(*int32)(unsafe.Add(c, _consts[108]))
	if uint32(i) <= uint32(l0) {
		e = f
	} else {
		a = base.I64_extend_i32_u(l0)
		if guarded && uint64(int64(uint64(a)>>3)&536870904+1080616) >= m.MaxMem || !guarded && uint64(int64(uint64(a)>>3)&536870904+1080616)|(m.MemSize.Load()-uint64(int64(uint64(a)>>3)&536870904+1080616+8)) >= 1<<48 {
			panic(oob{})
		}
		g = *(*int64)(unsafe.Add(c, uint64(int64(uint64(a)>>3)&536870904+1080616)))
		if int64(uint64(g)>>(uint(a)%64))&1 == 0 {
			e = f
		} else {
			if guarded && uint64(a<<3+12018992) >= m.MaxMem || !guarded && uint64(a<<3+12018992)|(m.MemSize.Load()-uint64(a<<3+12018992+8)) >= 1<<48 {
				panic(oob{})
			}
			d = *(*int64)(unsafe.Add(c, uint64(a<<3+12018992)))
			if guarded && uint64(d+113728) >= m.MaxMem || !guarded && uint64(d+113728)|(m.MemSize.Load()-uint64(d+113728+8)) >= 1<<48 {
				panic(oob{})
			}
			h = *(*int64)(unsafe.Add(c, uint64(d+113728)))
			e = h
		}
	}
	m.StepsLeft = b - 1
	j = Fn5873(m, e, 0, 658480)
	c = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return j
}
func Fn10236(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, y, l, z, d, A, n, p, q, r, i, e, s, j, f int64
	var B, t, u, g, v, k, h, C, w, x, D int64
	var E int32
	_ = A
	o = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[316]) {
		panic(oob{})
	}
	E = *(*int32)(unsafe.Add(b, _consts[108]))
	if uint32(E) <= uint32(l0) {
		d = o
		goto a
	}
	c = base.I64_extend_i32_u(l0)
	if guarded && uint64(int64(uint64(c)>>3)&536870904+1080616) >= m.MaxMem || !guarded && uint64(int64(uint64(c)>>3)&536870904+1080616)|(m.MemSize.Load()-uint64(int64(uint64(c)>>3)&536870904+1080616+8)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(b, uint64(int64(uint64(c)>>3)&536870904+1080616)))
	if int64(uint64(y)>>(uint(c)%64))&1 == 0 {
		d = o
		goto a
	}
	if guarded && uint64(c<<3+12018992) >= m.MaxMem || !guarded && uint64(c<<3+12018992)|(m.MemSize.Load()-uint64(c<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(b, uint64(c<<3+12018992)))
	if guarded && uint64(l+113728) >= m.MaxMem || !guarded && uint64(l+113728)|(m.MemSize.Load()-uint64(l+113728+8)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int64)(unsafe.Add(b, uint64(l+113728)))
	d = z
a:
	A = 658480
	if guarded && uint64(d+48) >= m.MaxMem || !guarded && uint64(d+48)|(m.MemSize.Load()-uint64(d+48+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(b, uint64(d+48)))
	p = *(*int64)(unsafe.Add(b, _consts[317]))
	if p != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn5788(m, n)
	b = m.M
	a = m.StepsLeft
	i = n
e:
	e = *(*int64)(unsafe.Add(b, _consts[318]))
	if e == 0 {
		goto b
	}
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(b, uint64(e)))
	if s == 0 {
		goto b
	}
	j = s
	f = e + 8
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	B = *(*int64)(unsafe.Add(b, uint64(j)))
	t = 0
	m.StepsLeft = a - 1
	Fn5814(m, i, B, t)
	b = m.M
	a = m.StepsLeft
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(b, uint64(f)))
	if u != t {
		j = u
		f = f + 8
		goto f
	}
b:
	g = *(*int64)(unsafe.Add(b, _consts[319]))
	if g == 0 {
		goto c
	}
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(b, uint64(g)))
	if v == 0 {
		goto c
	}
	k = v
	h = g + 8
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+8)) >= 1<<48 {
		panic(oob{})
	}
	C = *(*int64)(unsafe.Add(b, uint64(k)))
	w = 0
	m.StepsLeft = a - 1
	Fn5814(m, i, C, w)
	b = m.M
	a = m.StepsLeft
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(b, uint64(h)))
	if x != w {
		k = x
		h = h + 8
		goto g
	}
c:
	D = *(*int64)(unsafe.Add(b, _consts[317]))
	if D != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	Fn5791(m, i)
	b = m.M
	a = m.StepsLeft
j:
	m.StepsLeft = a
	return 0
d:
	q = 0
	m.StepsLeft = a - 1
	r = Fn5800(m, n, p, q)
	b = m.M
	a = m.StepsLeft
	if r != q {
		i = r
		goto e
	}
	goto j
h:
	m.StepsLeft = a - 1
	Fn5805(m, i)
	b = m.M
	a = m.StepsLeft
	goto i
}
func Fn10301(m *base.Module, l0 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var e, f, d int32
	var h, a, g int64
	e = 0
	h = m.G0
	a = h - 16
	m.G0 = a
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(c, uint64(a)+8)) = 0
	m.StepsLeft = b - 1
	f = Fn8794(m, l0, e, a+8)
	c = m.M
	b = m.StepsLeft
	if f < e {
		d = f
	} else {
		g = *(*int64)(unsafe.Add(c, uint64(a)+8))
		if 4294967295 < uint64(g+2147483648) {
			d = -34
		} else {
			if !guarded && m.MemSize.Load() < uint64(_consts[320]) {
				panic(oob{})
			}
			*(*uint32)(unsafe.Add(c, _consts[321])) = uint32(g)
			d = 0
		}
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return base.B2i32(d == 0)
}
func Fn10310(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn10304(m)
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10323(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn10325(m, l0-216, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn10398(m *base.Module, l0 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	m.Unkernel.Wasm_driver_shm_detach(m, base.I32_wrap_i64(l0))
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn10408(m *base.Module, l0 int64, l1 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int64
	b = 0
	m.StepsLeft = a - 1
	c = Fn10407(m, l0, l1, b, b)
	a = m.StepsLeft
	m.StepsLeft = a
	return c
}
func Fn10441(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	var d int32
	_ = d
	if guarded && uint64(l1+24) >= m.MaxMem || !guarded && uint64(l1+24)|(m.MemSize.Load()-uint64(l1+24+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l1+24)))
	m.StepsLeft = a - 1
	d = Fn1058(m, c, 3, 0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn10450(m *base.Module, l0 int64) int64 {
	return 665991
}
func Fn10451(m *base.Module, l0 int64) int64 {
	return 666106
}
func Fn10452(m *base.Module, l0 int64) int64 {
	return 666122
}
func Fn10465(m *base.Module, l0 int64) int64 {
	return 666226
}
func Fn10466(m *base.Module, l0 int64) int64 {
	return 666242
}
func Fn10487(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	_ = b
	m.StepsLeft = a - 1
	b = Fn1394(m, l1-40, 3, 0, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn10526(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.M
	if guarded && uint64(l1+256) >= m.MaxMem || !guarded && uint64(l1+256)|(m.MemSize.Load()-uint64(l1+256+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l1+256))) = 5125
	return 0
}
func Fn10527(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b int64
	var f, d, e int32
	if l1 == 0 {
		goto a
	}
	b = l1 + 212
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+4)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int32)(unsafe.Add(c, uint64(b)))
	if f == 1 {
		goto b
	}
	d = 1
	e = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(c, uint64(b))), base.Ui32(d)))
	if e == d {
		goto b
	}
	if 0 < e {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8760(m, b, 3)
	c = m.M
	a = m.StepsLeft
c:
	m.StepsLeft = a
	return 0
a:
	goto c
b:
	m.StepsLeft = a - 1
	Fn12064(m, l1)
	c = m.M
	a = m.StepsLeft
	goto a
}
func Fn10532(m *base.Module, l0 int64) int64 {
	return 72
}
func Fn10537(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+4348) >= m.MaxMem || !guarded && uint64(l0+4348)|(m.MemSize.Load()-uint64(l0+4348+4)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, uint64(l0+4348)))
	return a
}
func Fn10538(m *base.Module, l0 int64, l1 int32) {
	a := m.M
	if guarded && uint64(l0+4348) >= m.MaxMem || !guarded && uint64(l0+4348)|(m.MemSize.Load()-uint64(l0+4348+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0+4348))) = l1
	return
}
func Fn10550(m *base.Module, l0 int64, l1 int32, l2 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn10551(m, l0, l1, l2, 40)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn10589(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, l, n, o, p, i, d, c, q, r, s, e int64
	var t, u, j, v, k, f int32
	_, _ = o, s
	g = 2270040
	if !guarded && m.MemSize.Load() < uint64(_consts[322]) {
		panic(oob{})
	}
	t = *(*int32)(unsafe.Add(b, _consts[323]))
	if uint32(t) <= 50 {
		goto c
	}
d:
	h = 0
	m.StepsLeft = a - 1
	Fn427(m, 853376, 629, h, h)
	b = m.M
	a = m.StepsLeft
	f = -22
a:
	m.StepsLeft = a
	return f
e:
	l = *(*int64)(unsafe.Add(b, _consts[324]))
	if l == 0 {
		goto f
	}
g:
	o = 2270160
	p = *(*int64)(unsafe.Add(b, _consts[325]))
	if p != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(b, _consts[325])) = 6231
b:
	i = 2270056
	m.StepsLeft = a - 1
	j = Fn1731(m, i)
	b = m.M
	a = m.StepsLeft
	if j != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn1488(m, 12092576)
	b = m.M
	a = m.StepsLeft
	d = 2284008
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(d)))
	if c == 2284008 {
		goto j
	}
	q = *(*int64)(unsafe.Add(b, _consts[326]))
	if guarded && uint64(c+48) >= m.MaxMem || !guarded && uint64(c+48)|(m.MemSize.Load()-uint64(c+48+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(b, uint64(c+48)))
	m.StepsLeft = a - 1
	v = Fn16397(m, q, r)
	b = m.M
	a = m.StepsLeft
	if v != 0 {
		d = c
		goto i
	}
	m.StepsLeft = a - 1
	Fn1491(m, 12092576)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1737(m, i)
	b = m.M
	a = m.StepsLeft
	k = -17
k:
	f = k
	goto a
c:
	if !guarded && m.MemSize.Load() < uint64(_consts[327]) {
		panic(oob{})
	}
	u = *(*int32)(unsafe.Add(b, _consts[328]))
	if uint32(u) < 46 {
		goto e
	}
	goto d
f:
	n = *(*int64)(unsafe.Add(b, _consts[329]))
	if n == 0 {
		goto b
	}
	goto g
j:
	s = 2284016
	if !guarded && m.MemSize.Load() < uint64(_consts[330]) {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(b, _consts[331]))
	*(*int64)(unsafe.Add(b, _consts[332])) = e
	*(*int64)(unsafe.Add(b, _consts[333])) = 2284008
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(e))) = g
	*(*int64)(unsafe.Add(b, _consts[331])) = g
	m.StepsLeft = a - 1
	Fn1491(m, 12092576)
	b = m.M
	a = m.StepsLeft
	f = 0
	goto a
h:
	k = j
	goto k
}
func Fn10591(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	if guarded && uint64(l0+2200) >= m.MaxMem || !guarded && uint64(l0+2200)|(m.MemSize.Load()-uint64(l0+2200+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l0+2200)))
	m.StepsLeft = a - 1
	Fn3483(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn10613(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+2176) >= m.MaxMem || !guarded && uint64(l0+2176)|(m.MemSize.Load()-uint64(l0+2176+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+2176)))
	return a
}
func Fn10656(m *base.Module, l0 int64) int64 {
	return 264
}
func Fn10658(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+2232) >= m.MaxMem || !guarded && uint64(l0+2232)|(m.MemSize.Load()-uint64(l0+2232+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+2232)))
	return a
}
func Fn10667(m *base.Module, l0 int64, l1 int64, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn13048(m, l1, l2+8)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn10723(m *base.Module) int32 {
	a := m.M
	if !guarded && m.MemSize.Load() < uint64(_consts[334]) {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, _consts[335])) = -19
	return 0
}
func Fn10763(m *base.Module, l0 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var a, j, d, f, k, l, n, o int64
	var p, e, g, h, i, q int32
	_ = q
	a = l0 - 568
	j = m.G0
	d = j - 16
	m.G0 = d
	f = a + 560
	m.StepsLeft = b - 1
	k = Fn1533(m, f)
	c = m.M
	b = m.StepsLeft
	if guarded && uint64(a+228) >= m.MaxMem || !guarded && uint64(a+228)|(m.MemSize.Load()-uint64(a+228+1)) >= 1<<48 {
		panic(oob{})
	}
	p = int32(*(*uint8)(unsafe.Add(c, uint64(a+228))))
	if p&2 != 0 {
	} else {
		if guarded && uint64(a+24) >= m.MaxMem || !guarded && uint64(a+24)|(m.MemSize.Load()-uint64(a+24+8)) >= 1<<48 {
			panic(oob{})
		}
		l = *(*int64)(unsafe.Add(c, uint64(a+24)))
		m.StepsLeft = b - 1
		e = Fn10803(m, l, 2080)
		c = m.M
		b = m.StepsLeft
		g = 19
		h = e + g
		if int32(1)<<(uint(h)%32)&786433 != 0 {
			i = base.B2i32(uint32(h) <= uint32(g))
		} else {
			i = 0
		}
		if i != 0 {
		} else {
			if e == -108 {
			} else {
				if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
					panic(oob{})
				}
				n = *(*int64)(unsafe.Add(c, uint64(a)))
				if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+4)) >= 1<<48 {
					panic(oob{})
				}
				*(*int32)(unsafe.Add(c, uint64(d))) = e
				m.StepsLeft = b - 1
				Fn10037(m, n, 690914, d)
				c = m.M
				b = m.StepsLeft
				if !guarded && m.MemSize.Load() < uint64(_consts[88]) {
					panic(oob{})
				}
				o = *(*int64)(unsafe.Add(c, _consts[89]))
				m.StepsLeft = b - 1
				q = Fn1899(m, a+568, o+100)
				c = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b - 1
	Fn1536(m, f, k)
	c = m.M
	b = m.StepsLeft
	m.G0 = d + 16
	m.StepsLeft = b
	return
}
func Fn10776(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn10767(m, l0-352, 1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn10777(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn10767(m, l0-352, 2)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn10793(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn10778(m, l0-168)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn10935(m *base.Module, l0 int64, l1 int64) int32 {
	return -19
}
func Fn10959(m *base.Module, l0 int64) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, j, l, h, b, d, n, f, i, g int64
	var k, o int32
	_ = o
	if guarded && uint64(l0+176) >= m.MaxMem || !guarded && uint64(l0+176)|(m.MemSize.Load()-uint64(l0+176+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, uint64(l0+176)))
	j = e + 8
	m.StepsLeft = c - 1
	l = Fn1533(m, j)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+4)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int32)(unsafe.Add(a, uint64(e)))
	if k != -1 {
		*(*int32)(unsafe.Add(a, uint64(e))) = k + 1
	} else {
	}
	h = e + 16
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(h)))
	if b != h {
		d = 8
		if guarded && uint64(b-d) >= m.MaxMem || !guarded && uint64(b-d)|(m.MemSize.Load()-uint64(b-d+8)) >= 1<<48 {
			panic(oob{})
		}
		n = *(*int64)(unsafe.Add(a, uint64(b-d)))
		m.StepsLeft = c - 1
		o = Fn1058(m, n, 3, 0)
		a = m.M
		c = m.StepsLeft
		if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
			panic(oob{})
		}
		f = *(*int64)(unsafe.Add(a, uint64(b)))
		i = b + d
		if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
			panic(oob{})
		}
		g = *(*int64)(unsafe.Add(a, uint64(i)))
		if guarded && uint64(f+d) >= m.MaxMem || !guarded && uint64(f+d)|(m.MemSize.Load()-uint64(f+d+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(f+d))) = g
		if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(g))) = f
		*(*int64)(unsafe.Add(a, uint64(b))) = b
		*(*int64)(unsafe.Add(a, uint64(i))) = b
	} else {
	}
	m.StepsLeft = c - 1
	Fn1536(m, j, l)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c
	return
}
func Fn11003(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int64
	m.StepsLeft = a - 1
	b = Fn1964(m)
	a = m.StepsLeft
	c = base.I64_div_u_s(b, int64(1000000))
	m.StepsLeft = a
	return base.I32_wrap_i64(c) & 2047
}
func Fn11019(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn9169(m, l0-656)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn11068(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn11015(m, 712928, 713168, 712944)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn11071(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	if guarded && uint64(l0+824) >= m.MaxMem || !guarded && uint64(l0+824)|(m.MemSize.Load()-uint64(l0+824+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l0+824)))
	m.StepsLeft = a - 1
	Fn3483(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn11083(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn11015(m, 713760, 720368, 713776)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn11085(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	if guarded && uint64(l0+208) >= m.MaxMem || !guarded && uint64(l0+208)|(m.MemSize.Load()-uint64(l0+208+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l0+208)))
	m.StepsLeft = a - 1
	Fn3483(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn11097(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn11015(m, 721056, 749397, 721168)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn11123(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn11015(m, 750320, 752864, 750336)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn11161(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l1)))
	m.StepsLeft = a - 1
	Fn11164(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn11171(m *base.Module, l0 int64, l1 int64, l2 int32) int32 {
	return l2
}
func Fn11173(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, f, g, c, k, l, d, n, o, p, q, r, h, e, u, v int64
	var s, w, t, x, y, z int64
	var i int32
	_ = x
	j = 2277360
	f = 0
	g = m.G0
	c = g + -64
	m.G0 = c
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+64)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(c)+56)) = f
	*(*int64)(unsafe.Add(b, uint64(c)+48)) = f
	*(*int64)(unsafe.Add(b, uint64(c)+40)) = f
	*(*int64)(unsafe.Add(b, uint64(c)+32)) = 3
	*(*int64)(unsafe.Add(b, uint64(c)+24)) = f
	*(*int64)(unsafe.Add(b, uint64(c)+8)) = j
	*(*int64)(unsafe.Add(b, uint64(c)+16)) = base.I64_extend_i32_u(int32(uint32(l0) >> 10))
	if l0 < 0 {
		goto b
	}
	i = l0 & 1023
	m.StepsLeft = a - 1
	k = Fn1533(m, j)
	b = m.M
	a = m.StepsLeft
	l = g + -56
	m.StepsLeft = a - 1
	d = Fn16447(m, l)
	b = m.M
	a = m.StepsLeft
	if base.I32_wrap_i64(d&1) != 0 {
		goto c
	}
	if d == 0 {
		goto a
	}
	h = base.I64_extend_i32_u(i)
	e = d + int64(uint64(h)>>3)&120
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(b, uint64(e)))
	if int64(uint64(u)>>(uint(h)%64))&1 == 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint64(e)))
	*(*int64)(unsafe.Add(b, uint64(e))) = v & base.I64_rotl(int64(-2), h)
	m.StepsLeft = a - 1
	Fn16452(m, g+-56, 0)
	b = m.M
	a = m.StepsLeft
	s = 1024
	m.StepsLeft = a - 1
	w = Fn8719(m, d, s)
	b = m.M
	a = m.StepsLeft
	if w != s {
		goto d
	}
	m.StepsLeft = a - 1
	Fn3483(m, d)
	b = m.M
	a = m.StepsLeft
e:
	t = 0
f:
	m.StepsLeft = a - 1
	x = Fn16449(m, l, t)
	b = m.M
	a = m.StepsLeft
d:
	y = *(*int64)(unsafe.Add(b, uint64(c)+8))
	m.StepsLeft = a - 1
	Fn1536(m, y, k)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = c - -64
	m.StepsLeft = a
	return
a:
	z = *(*int64)(unsafe.Add(b, uint64(c)+8))
	m.StepsLeft = a - 1
	Fn1536(m, z, k)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint64(c))) = l0
	m.StepsLeft = a - 1
	Fn427(m, 1026855, 594, 1026865, c)
	b = m.M
	a = m.StepsLeft
	goto b
c:
	if 62 < uint32(i) {
		goto a
	}
	n = 1
	o = int64(uint64(d) >> (uint(n) % 64))
	p = n << (uint(base.I64_extend_i32_u(i)) % 64)
	if o&p == 0 {
		goto a
	}
	q = o & (p ^ -1)
	if q == 0 {
		goto e
	}
	r = 1
	t = q<<(uint(r)%64) | r
	goto f
}
func Fn11201(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c int64
	var b int32
	m.StepsLeft = a - 1
	c = Fn4635(m, l1, 755200, 8)
	a = m.StepsLeft
	if c == 0 {
		b = -12
	} else {
		b = 0
	}
	m.StepsLeft = a
	return b
}
func Fn11205(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	a := m.M
	var b, d, c int64
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(a, uint64(l2)))
	*(*int64)(unsafe.Add(a, uint64(l2))) = d + 1
	if b != 2277328 {
		c = b
	} else {
		c = 0
	}
	return c
}
func Fn11208(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c int64
	var b int32
	m.StepsLeft = a - 1
	c = Fn4635(m, l1, 755504, 8)
	a = m.StepsLeft
	if c == 0 {
		b = -12
	} else {
		b = 0
	}
	m.StepsLeft = a
	return b
}
func Fn11214(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int64
	var f, g, h, i, j, k, l int32
	_, _ = f, l
	c = l0 + 32
	m.StepsLeft = a - 1
	f = Fn753(m, c, 3)
	b = m.M
	a = m.StepsLeft
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+1)) >= 1<<48 {
		panic(oob{})
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint64(c))))
	if g&16 == 0 {
	} else {
		d = m.G1
		if guarded && uint64(d+8) >= m.MaxMem || !guarded && uint64(d+8)|(m.MemSize.Load()-uint64(d+8+4)) >= 1<<48 {
			panic(oob{})
		}
		h = *(*int32)(unsafe.Add(b, uint64(d+8)))
		if h&251658240 == 0 {
		} else {
			if !guarded && m.MemSize.Load() < uint64(_consts[38]) {
				panic(oob{})
			}
			i = int32(*(*uint8)(unsafe.Add(b, _consts[41])))
			if i != 0 {
			} else {
				j = 1
				*(*uint8)(unsafe.Add(b, _consts[41])) = uint8(j)
				e = 0
				m.StepsLeft = a - 1
				Fn427(m, 157709, 4587, e, e)
				b = m.M
				a = m.StepsLeft
			}
		}
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[299]) {
		panic(oob{})
	}
	k = int32(*(*uint8)(unsafe.Add(b, _consts[300])))
	if k != 0 {
		m.StepsLeft = a - 1
		l = Fn749(m, c, 1)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a - 1
	Fn755(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn11225(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, u, c, v, h, w, x, i, e, j, y, f, k, z, l, d int64
	var n, A int64
	var B, o, p, q, C, r, D, s, t int32
	_, _, _ = y, A, D
	g = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	if !guarded && m.MemSize.Load() < uint64(_consts[336]) {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, _consts[337]))
	if !guarded && m.MemSize.Load() < uint64(_consts[338]) {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, _consts[339]))
	B = base.B2i32(h != g)
	if h != g {
		o = 2
	} else {
		o = 1
	}
	w = *(*int64)(unsafe.Add(a, _consts[336]))
	if w == 0 {
		p = B
	} else {
		p = o
	}
	if 2 <= uint32(base.B2i32(v != g)+p) {
		if !guarded && m.MemSize.Load() < uint64(_consts[340]) {
			panic(oob{})
		}
		x = *(*int64)(unsafe.Add(a, _consts[341]))
		if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+16)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(c)+8)) = x
		*(*int64)(unsafe.Add(a, uint64(c))) = 754961
		m.StepsLeft = b - 1
		Fn1568(m, 754894, c)
		a = m.M
		b = m.StepsLeft
		t = -22
	} else {
		i = 12076168
		m.StepsLeft = b - 1
		q = Fn1497(m, i)
		a = m.M
		b = m.StepsLeft
		if q != 0 {
			e = base.I64_extend_i32_s(q)
		} else {
			e = i
		}
		if uint64(e) <= 18446744073709547520 {
			j = 2278520
			if !guarded && m.MemSize.Load() < uint64(_consts[342]) {
				panic(oob{})
			}
			*(*int64)(unsafe.Add(a, _consts[343])) = j
			if !guarded && m.MemSize.Load() < uint64(_consts[344]) {
				panic(oob{})
			}
			*(*int64)(unsafe.Add(a, _consts[342])) = j
			y = 2277352
			f = *(*int64)(unsafe.Add(a, _consts[345]))
			k = 2278536
			*(*int64)(unsafe.Add(a, _consts[345])) = k
			if !guarded && m.MemSize.Load() < uint64(_consts[346]) {
				panic(oob{})
			}
			*(*int64)(unsafe.Add(a, _consts[347])) = f
			*(*int64)(unsafe.Add(a, _consts[344])) = 2277344
			if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
				panic(oob{})
			}
			*(*int64)(unsafe.Add(a, uint64(f))) = k
			z = 2277328
			l = *(*int64)(unsafe.Add(a, _consts[348]))
			if l != z {
				d = l
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					m.StepsLeft = b - 1
					Fn11163(m, d-1008, 2278432)
					a = m.M
					b = m.StepsLeft
					if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
						panic(oob{})
					}
					n = *(*int64)(unsafe.Add(a, uint64(d)))
					if n != 2277328 {
						d = n
						continue
					}
					break
					break
				}
			} else {
			}
			A = 12076192
			if !guarded && m.MemSize.Load() < uint64(_consts[349]) {
				panic(oob{})
			}
			C = *(*int32)(unsafe.Add(a, _consts[350]))
			r = 1
			*(*int32)(unsafe.Add(a, _consts[350])) = C + r
			m.StepsLeft = b - 1
			D = Fn1394(m, 2278224, 3, r, 0)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		if 4096 <= uint64(e+4095) {
			m.StepsLeft = b - 1
			Fn1491(m, e)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		if 18446744073709547520 < uint64(e) {
			s = -4
		} else {
			s = 0
		}
		t = s
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return t
}
func Fn11235(m *base.Module, l0 int64, l1 int32, l2 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn11236(m, l0, l1, l2, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn11266(m *base.Module, l0 int64, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e := m.M
	var c, f, d, a int64
	c = 0
	f = m.G0
	d = 16
	a = f - d
	m.G0 = a
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(e, uint64(a)+8)) = c
	m.StepsLeft = b - 1
	Fn1592(m, 790868, c)
	e = m.M
	b = m.StepsLeft
	m.G0 = a + d
	m.StepsLeft = b
	return
}
func Fn11350(m *base.Module, l0 int64, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e := m.M
	var c, f, d, a int64
	c = 0
	f = m.G0
	d = 16
	a = f - d
	m.G0 = a
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(e, uint64(a)+8)) = c
	m.StepsLeft = b - 1
	Fn1592(m, 787484, c)
	e = m.M
	b = m.StepsLeft
	m.G0 = a + d
	m.StepsLeft = b
	return
}
func Fn11364(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	return -25
}
func Fn11401(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+120) >= m.MaxMem || !guarded && uint64(l0+120)|(m.MemSize.Load()-uint64(l0+120+4)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, uint64(l0+120)))
	return a
}
func Fn11407(m *base.Module, l0 int64, l1 int32, l2 int64) int64 {
	return -19
}
func Fn11408(m *base.Module, l0 int64) int32 {
	return -19
}
func Fn11450(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn11451(m, 0, l0, l1, l2, l3, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn11452(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn11451(m, l0, l1, l2, l3, l4, 1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn11500(m *base.Module, l0 int64, l1 int64) int64 {
	return l1 + 32
}
func Fn11501(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+96) >= m.MaxMem || !guarded && uint64(l0+96)|(m.MemSize.Load()-uint64(l0+96+4)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, uint64(l0+96)))
	return a
}
func Fn11506(m *base.Module, l0 int64) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var a, d, i, j, k, e, f, l, n, o, p, q, r, s int64
	var g, h, t int32
	if guarded && uint64(l0+112) >= m.MaxMem || !guarded && uint64(l0+112)|(m.MemSize.Load()-uint64(l0+112+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+112)))
	d = a + 96
	g = 1
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+4)) >= 1<<48 {
		panic(oob{})
	}
	h = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint64(d))), base.Ui32(g)))
	if h != g {
		goto b
	}
	if !guarded && uint64(a+128)|(m.MemSize.Load()-uint64(a+128+1)) >= 1<<48 {
		panic(oob{})
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint64(a+128))))
	if t == 1 {
		goto c
	}
	e = a + 104
	f = *(*int64)(unsafe.Add(b, uint64(e)))
	if f != 0 {
		goto d
	}
e:
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(b, uint64(a)))
	o = *(*int64)(unsafe.Add(b, uint64(a+16)))
	p = *(*int64)(unsafe.Add(b, uint64(a+24)))
	q = *(*int64)(unsafe.Add(b, uint64(a+32)))
	r = *(*int64)(unsafe.Add(b, uint64(a+40)))
	m.StepsLeft = c - 1
	Fn1843(m, n, o, p, q, r)
	b = m.M
	c = m.StepsLeft
f:
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(b, uint64(a)))
	m.StepsLeft = c - 1
	Fn4065(m, s)
	b = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn3483(m, a)
	b = m.M
	c = m.StepsLeft
a:
	m.StepsLeft = c
	return
b:
	if 0 < h {
		goto a
	}
	m.StepsLeft = c - 1
	Fn8760(m, d, 3)
	b = m.M
	c = m.StepsLeft
	goto a
c:
	if guarded && uint64(a+8) >= m.MaxMem || !guarded && uint64(a+8)|(m.MemSize.Load()-uint64(a+8+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(b, uint64(a+8)))
	if i == 0 {
	}
	j = *(*int64)(unsafe.Add(b, uint64(a+16)))
	k = *(*int64)(unsafe.Add(b, uint64(a+56)))
	m.StepsLeft = c - 1
	Fn1846(m, j, k)
	b = m.M
	c = m.StepsLeft
	goto f
d:
	m.StepsLeft = c - 1
	Fn8679(m, f)
	b = m.M
	c = m.StepsLeft
	l = *(*int64)(unsafe.Add(b, uint64(e)))
	m.StepsLeft = c - 1
	Fn3483(m, l)
	b = m.M
	c = m.StepsLeft
	goto e
}
func Fn11507(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	var d int32
	if guarded && uint64(l0+112) >= m.MaxMem || !guarded && uint64(l0+112)|(m.MemSize.Load()-uint64(l0+112+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l0+112)))
	m.StepsLeft = a - 1
	d = Fn11502(m, c, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return d
}
func Fn11509(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, g, c, h, f, i, o, p, q int32
	var d, r, s, e, t, u, j, k, v int64
	if guarded && uint64(l0+8) >= m.MaxMem || !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+1)) >= 1<<48 {
		panic(oob{})
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint64(l0+8))))
	if l != 1 {
		goto a
	}
	if !guarded && uint64(l0+9)|(m.MemSize.Load()-uint64(l0+9+1)) >= 1<<48 {
		panic(oob{})
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint64(l0+9))))
	if n == 1 {
		goto c
	}
d:
	j = l0 + 16
	if uint64(j) < 18446744073709547521 {
		goto e
	}
f:
	k = 0
	m.StepsLeft = a - 1
	Fn427(m, 819094, 92, k, k)
	b = m.M
	a = m.StepsLeft
a:
	if guarded && uint64(l0+4) >= m.MaxMem || !guarded && uint64(l0+4)|(m.MemSize.Load()-uint64(l0+4+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(l0+4))) = 0
	m.StepsLeft = a - 1
	Fn3483(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
e:
	if guarded && uint64(l0+4) >= m.MaxMem || !guarded && uint64(l0+4)|(m.MemSize.Load()-uint64(l0+4+4)) >= 1<<48 {
		panic(oob{})
	}
	v = int64(*(*uint32)(unsafe.Add(b, uint64(l0+4))))
	m.StepsLeft = a - 1
	Fn3175(m, j, v)
	b = m.M
	a = m.StepsLeft
	q = 0
	*(*uint8)(unsafe.Add(b, uint64(l0+8))) = uint8(q)
	goto a
c:
	if guarded && uint64(l0+4) >= m.MaxMem || !guarded && uint64(l0+4)|(m.MemSize.Load()-uint64(l0+4+4)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int32)(unsafe.Add(b, uint64(l0+4)))
	if g != 0 {
		goto g
	}
b:
	p = 0
	*(*uint8)(unsafe.Add(b, uint64(l0+9))) = uint8(p)
	goto d
g:
	d = l0 + 16
	if !guarded && m.MemSize.Load() < uint64(_consts[158]) {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(b, _consts[159]))
	c = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if guarded && uint64(d+base.I64_extend_i32_s(c)<<3) >= m.MaxMem || !guarded && uint64(d+base.I64_extend_i32_s(c)<<3)|(m.MemSize.Load()-uint64(d+base.I64_extend_i32_s(c)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(b, uint64(d+base.I64_extend_i32_s(c)<<3)))
	if uint64(r) <= uint64(s) {
		goto f
	}
	h = c + 1
	if g != h {
		c = h
		goto h
	}
	f = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = d + base.I64_extend_i32_s(f)<<3
	t = *(*int64)(unsafe.Add(b, _consts[160]))
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(b, uint64(e)))
	*(*int64)(unsafe.Add(b, uint64(e))) = t + u<<6
	i = f + 1
	o = *(*int32)(unsafe.Add(b, uint64(l0+4)))
	if uint32(i) < uint32(o) {
		f = i
		goto i
	}
	goto b
	goto b
}
func Fn11528(m *base.Module, l0 int64) {
	a := m.M
	if guarded && uint64(l0+612) >= m.MaxMem || !guarded && uint64(l0+612)|(m.MemSize.Load()-uint64(l0+612+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0+612))) = -1
	return
}
func Fn11547(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	b := m.M
	var a int32
	a = 0
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(l2))) = a
	return a
}
func Fn11548(m *base.Module, l0 int64, l1 int64, l2 int32) int32 {
	var a int32
	if l2 != 0 {
		a = -22
	} else {
		a = 0
	}
	return a
}
func Fn11562(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn11568(m, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn11563(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	b = 1
	m.StepsLeft = a - 1
	Fn11568(m, b)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn11593(m *base.Module, l0 int64, l1 int64, l2 int32) int64 {
	return -19
}
func Fn11594(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	return -19
}
func Fn11595(m *base.Module, l0 int64, l1 int64) int32 {
	return 40
}
func Fn11597(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	return -19
}
func Fn11649(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	if guarded && uint64(l0+32) >= m.MaxMem || !guarded && uint64(l0+32)|(m.MemSize.Load()-uint64(l0+32+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l0+32)))
	m.StepsLeft = a - 1
	Fn11648(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn11655(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	if guarded && uint64(l0+192) >= m.MaxMem || !guarded && uint64(l0+192)|(m.MemSize.Load()-uint64(l0+192+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l0+192)))
	m.StepsLeft = a - 1
	Fn3483(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn11656(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int64
	var h, i, f, j, g, k int32
	if guarded && uint64(l0+192) >= m.MaxMem || !guarded && uint64(l0+192)|(m.MemSize.Load()-uint64(l0+192+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l0+192)))
	d = m.G1
	if guarded && uint64(d+8) >= m.MaxMem || !guarded && uint64(d+8)|(m.MemSize.Load()-uint64(d+8+4)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int32)(unsafe.Add(b, uint64(d+8)))
	if h&251658240 == 0 {
	} else {
		if guarded && uint64(c+34) >= m.MaxMem || !guarded && uint64(c+34)|(m.MemSize.Load()-uint64(c+34+1)) >= 1<<48 {
			panic(oob{})
		}
		i = int32(*(*uint8)(unsafe.Add(b, uint64(c+34))))
		if i&32 != 0 {
		} else {
			e = 0
			m.StepsLeft = a - 1
			Fn427(m, 193561, 1612, e, e)
			b = m.M
			a = m.StepsLeft
		}
	}
	f = 0
	m.StepsLeft = a - 1
	j = Fn1904(m, c, f)
	b = m.M
	a = m.StepsLeft
	if j < f {
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			m.StepsLeft = a - 1
			Fn167(m)
			b = m.M
			a = m.StepsLeft
			g = 0
			m.StepsLeft = a - 1
			k = Fn1904(m, c, g)
			b = m.M
			a = m.StepsLeft
			if k < g {
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = a
	return 0
}
func Fn11679(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	if guarded && uint64(l0+32) >= m.MaxMem || !guarded && uint64(l0+32)|(m.MemSize.Load()-uint64(l0+32+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l0+32)))
	m.StepsLeft = a - 1
	Fn11676(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn11694(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn11695(m, 827096, l0, 3)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn11698(m *base.Module, l0 int64, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	_ = b
	m.StepsLeft = a - 1
	b = Fn11695(m, 827128, l0, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn11771(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn11772(m, l0, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn11822(m *base.Module, l0 int64, l1 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn3506(m, l1, 265408)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn11823(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	if guarded && uint64(l0+24) >= m.MaxMem || !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l0+24)))
	m.StepsLeft = a - 1
	Fn3483(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn11825(m *base.Module, l0 int64, l1 int64) int64 {
	a := m.M
	var b, c int64
	if guarded && uint64(l0+24) >= m.MaxMem || !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l0+24)))
	if !guarded && m.MemSize.Load() < uint64(_consts[351]) {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, _consts[160]))
	return c + int64(uint64(b+l1)>>6)&288230376151711680
}
func Fn11879(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l1)))
	m.StepsLeft = a - 1
	Fn12361(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn11880(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	b := m.M
	var a int64
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l1)))
	return base.B2i32(l2 == a)
}
func Fn11893(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn11892(m, l0, l1, l2, l3, l4, 1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn11934(m *base.Module, l0 int64) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, i, b, c, f, g, h int64
	var j int32
	e = 0
	j = 0
	i = 544
	base.MemoryFill64(m, l0+192, j, i)
	b = l0 + 688
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b))) = b
	if !guarded && uint64(l0+696)|(m.MemSize.Load()-uint64(l0+696+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+696))) = b
	c = l0 + 408
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c))) = c
	*(*int64)(unsafe.Add(a, uint64(l0+416))) = c
	f = l0 + 456
	*(*int64)(unsafe.Add(a, uint64(f))) = f
	*(*int64)(unsafe.Add(a, uint64(l0+464))) = f
	g = l0 + 424
	*(*int64)(unsafe.Add(a, uint64(g))) = g
	*(*int64)(unsafe.Add(a, uint64(l0+432))) = g
	*(*int64)(unsafe.Add(a, uint64(l0+552))) = e
	*(*int64)(unsafe.Add(a, uint64(l0+i))) = 141733920768
	h = l0 + 440
	*(*int64)(unsafe.Add(a, uint64(h))) = h
	*(*int64)(unsafe.Add(a, uint64(l0+448))) = h
	m.StepsLeft = d - 1
	Fn1507(m, l0+656)
	a = m.M
	d = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(l0+608))) = e
	*(*int64)(unsafe.Add(a, uint64(l0+600))) = e
	*(*int32)(unsafe.Add(a, uint64(l0+652))) = j
	m.StepsLeft = d
	return
}
func Fn11960(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64, l7 int32) int32 {
	return -11
}
func Fn11965(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	if guarded && uint64(l0+648) >= m.MaxMem || !guarded && uint64(l0+648)|(m.MemSize.Load()-uint64(l0+648+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l0+648)))
	m.StepsLeft = a - 1
	m.T0[c].(func(*base.Module, int64))(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn12011(m *base.Module, l0 int64, l1 int32) int32 {
	a := m.M
	if guarded && uint64(l0+108) >= m.MaxMem || !guarded && uint64(l0+108)|(m.MemSize.Load()-uint64(l0+108+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0+108))) = l1
	return 0
}
func Fn12012(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32 {
	return -95
}
func Fn12013(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32 {
	return -95
}
func Fn12014(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	return -19
}
func Fn12015(m *base.Module, l0 int64) {
	b := m.M
	var a int64
	if guarded && uint64(l0+8) >= m.MaxMem || !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+8)))
	if a != 832848 {
	} else {
	}
	return
}
func Fn12037(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int64
	var e int32
	c = 12086008
	m.StepsLeft = a - 1
	Fn1513(m, c)
	b = m.M
	a = m.StepsLeft
	if !guarded && m.MemSize.Load() < uint64(_consts[352]) {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(b, _consts[353]))
	m.StepsLeft = a - 1
	e = Fn12187(m, d, 2280480)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1519(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return e
}
func Fn12040(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	if guarded && uint64(l0+768) >= m.MaxMem || !guarded && uint64(l0+768)|(m.MemSize.Load()-uint64(l0+768+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l0+768)))
	m.StepsLeft = a - 1
	Fn3084(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn12044(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, d, b, e int64
	c = 12085936
	d = 0
	b = m.G1
	if !guarded && m.MemSize.Load() < uint64(_consts[354]) {
		panic(oob{})
	}
	e = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(m.M, _consts[355])), base.Ui64(b), base.Ui64(d)))
	if e != b {
		m.StepsLeft = a - 1
		Fn1492(m, c)
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn12045(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	a := m.M
	var b, d, c int64
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(a, uint64(l2)))
	*(*int64)(unsafe.Add(a, uint64(l2))) = d + 1
	if b != 2280392 {
		c = b
	} else {
		c = 0
	}
	return c
}
func Fn12169(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int64
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0)))
	return base.B2i32(a != 0)
}
func Fn12171(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	var a, b int32
	if l0 != 0 {
		a = l0
	} else {
		a = -1
	}
	if l1 == l2 {
		b = a
	} else {
		b = 0
	}
	return b
}
func Fn12193(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0-72) >= m.MaxMem || !guarded && uint64(l0-72)|(m.MemSize.Load()-uint64(l0-72+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0-72)))
	return a
}
func Fn12342(m *base.Module, l0 int64, l1 int32) {
	a := m.M
	if guarded && uint64(l0+516) >= m.MaxMem || !guarded && uint64(l0+516)|(m.MemSize.Load()-uint64(l0+516+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0+516))) = l1
	return
}
func Fn12367(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn12358(m, l0, 0, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn12411(m *base.Module, l0 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, o, p, e, g, h, q, r, f, i, j, s, k, t, u int64
	var v, l, w, n, x, y int32
	_, _ = p, y
	c = l0 - 976
	m.StepsLeft = b - 1
	Fn1535(m, 12093724)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(c+1248) >= m.MaxMem || !guarded && uint64(c+1248)|(m.MemSize.Load()-uint64(c+1248+1)) >= 1<<48 {
		panic(oob{})
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint64(c+1248))))
	if 2 <= uint32(v) {
		goto c
	}
	d = c + 912
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(a, uint64(d)))
	if o != d {
		goto a
	}
	p = 2284688
	if !guarded && m.MemSize.Load() < uint64(_consts[356]) {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, _consts[357]))
	*(*int64)(unsafe.Add(a, _consts[357])) = d
	*(*int64)(unsafe.Add(a, uint64(c+920))) = e
	*(*int64)(unsafe.Add(a, uint64(d))) = 2284680
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e))) = d
	if c == 0 {
		goto a
	}
	l = m.G2
	m.G2 = 0
	g = m.G1
	if guarded && uint64(g+12) >= m.MaxMem || !guarded && uint64(g+12)|(m.MemSize.Load()-uint64(g+12+4)) >= 1<<48 {
		panic(oob{})
	}
	h = int64(*(*uint32)(unsafe.Add(a, uint64(g+12))))
	if guarded && uint64(h<<3+12018992) >= m.MaxMem || !guarded && uint64(h<<3+12018992)|(m.MemSize.Load()-uint64(h<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(a, uint64(h<<3+12018992)))
	r = *(*int64)(unsafe.Add(a, uint64(c+1224)))
	f = q + r
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+4)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int32)(unsafe.Add(a, uint64(f)))
	n = 1
	*(*int32)(unsafe.Add(a, uint64(f))) = w + n
	if l != n {
		goto b
	}
	i = m.G3
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+4)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int32)(unsafe.Add(a, uint64(i)))
	if x == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
a:
	j = c + 928
	s = *(*int64)(unsafe.Add(a, uint64(j)))
	*(*int64)(unsafe.Add(a, uint64(j))) = s
	k = c + 936
	t = *(*int64)(unsafe.Add(a, uint64(k)))
	*(*int64)(unsafe.Add(a, uint64(k))) = t | 1
	m.StepsLeft = b - 1
	Fn1537(m, 12093724)
	a = m.M
	b = m.StepsLeft
	if !guarded && m.MemSize.Load() < uint64(_consts[274]) {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(a, _consts[273]))
	m.StepsLeft = b - 1
	y = Fn724(m, 16, u, 2284696)
	a = m.M
	b = m.StepsLeft
d:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn1537(m, 12093724)
	a = m.M
	b = m.StepsLeft
	goto d
b:
	m.G2 = l
	goto a
}
func Fn12414(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b int64
	var f, d, e int32
	if l2 == 0 {
		goto a
	}
	b = l2 + 212
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+4)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int32)(unsafe.Add(c, uint64(b)))
	if f == 1 {
		goto b
	}
	d = 1
	e = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(c, uint64(b))), base.Ui32(d)))
	if e == d {
		goto b
	}
	if 0 < e {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8760(m, b, 3)
	c = m.M
	a = m.StepsLeft
c:
	m.StepsLeft = a
	return 0
a:
	goto c
b:
	m.StepsLeft = a - 1
	Fn12064(m, l2)
	c = m.M
	a = m.StepsLeft
	goto a
}
func Fn12415(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b int64
	var f, d, e int32
	if l0 == 0 {
		goto a
	}
	b = l0 + 212
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+4)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int32)(unsafe.Add(c, uint64(b)))
	if f == 1 {
		goto b
	}
	d = 1
	e = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(c, uint64(b))), base.Ui32(d)))
	if e == d {
		goto b
	}
	if 0 < e {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8760(m, b, 3)
	c = m.M
	a = m.StepsLeft
c:
	m.StepsLeft = a
	return 0
a:
	goto c
b:
	m.StepsLeft = a - 1
	Fn12064(m, l0)
	c = m.M
	a = m.StepsLeft
	goto a
}
func Fn12419(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn12420(m, l0-80)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn12422(m *base.Module, l0 int64, l1 int32) int64 {
	return 0
}
func Fn12423(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) {
	return
}
func Fn12428(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	_ = b
	m.StepsLeft = a - 1
	b = Fn963(m, 12091448, l0, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn12440(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b int64
	var f, d, e int32
	if l1 == 0 {
		goto a
	}
	b = l1 + 212
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+4)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int32)(unsafe.Add(c, uint64(b)))
	if f == 1 {
		goto b
	}
	d = 1
	e = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(c, uint64(b))), base.Ui32(d)))
	if e == d {
		goto b
	}
	if 0 < e {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8760(m, b, 3)
	c = m.M
	a = m.StepsLeft
c:
	m.StepsLeft = a
	return -100
a:
	goto c
b:
	m.StepsLeft = a - 1
	Fn12064(m, l1)
	c = m.M
	a = m.StepsLeft
	goto a
}
func Fn12448(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn12449(m, l0, l1, l2, l3, 0, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn12454(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn12292(m, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn12470(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	_ = b
	m.StepsLeft = a - 1
	b = Fn12490(m, 81392, 5)
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn12514(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn13123(m, l0, 6232)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn12532(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn12533(m, 108, l0, l1, l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn12534(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn12533(m, 109, l0, l1, l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn12552(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn16370(m, 2284136, 860340)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn12599(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64 {
	b := m.M
	var a int64
	a = l1
	if guarded && uint64(l0+504) >= m.MaxMem || !guarded && uint64(l0+504)|(m.MemSize.Load()-uint64(l0+504+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint32)(unsafe.Add(b, uint64(l0+504))) = uint32(a)
	return 0
}
func Fn12600(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64 {
	b := m.M
	var a int64
	a = l1
	if guarded && uint64(l0+508) >= m.MaxMem || !guarded && uint64(l0+508)|(m.MemSize.Load()-uint64(l0+508+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint32)(unsafe.Add(b, uint64(l0+508))) = uint32(a)
	return 0
}
func Fn12617(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn12616(m, l0, base.I32_wrap_i64(l1), l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return base.I64_extend_i32_s(b)
}
func Fn12620(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn12619(m, l0, base.I32_wrap_i64(l1), l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return base.I64_extend_i32_s(b)
}
func Fn12641(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64 {
	a := m.M
	var c, g, d, e, p, q, b, r, s, f, h, t, i, j, k, u int64
	var l, v, w, n, x, y, o int64
	_, _ = w, x
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(c+56) >= m.MaxMem || !guarded && uint64(c+56)|(m.MemSize.Load()-uint64(c+56+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(a, uint64(c+56)))
	if g == 0 {
		d = m.G1
		if guarded && uint64(d+12) >= m.MaxMem || !guarded && uint64(d+12)|(m.MemSize.Load()-uint64(d+12+4)) >= 1<<48 {
			panic(oob{})
		}
		e = int64(*(*uint32)(unsafe.Add(a, uint64(d+12))))
		if guarded && uint64(e<<3+12018992) >= m.MaxMem || !guarded && uint64(e<<3+12018992)|(m.MemSize.Load()-uint64(e<<3+12018992+8)) >= 1<<48 {
			panic(oob{})
		}
		p = *(*int64)(unsafe.Add(a, uint64(e<<3+12018992)))
		if !guarded && m.MemSize.Load() < uint64(_consts[358]) {
			panic(oob{})
		}
		q = *(*int64)(unsafe.Add(a, _consts[359]))
		b = p + q
		r = 0
		if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
			panic(oob{})
		}
		s = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(b))), base.Ui64(int64(1))))
		if s == r {
			f = b + 8
			if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
				panic(oob{})
			}
			h = *(*int64)(unsafe.Add(a, uint64(f)))
			if h&4095 == 0 {
				if !guarded && m.MemSize.Load() < uint64(_consts[360]) {
					panic(oob{})
				}
				t = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, _consts[361])), base.Ui64(int64(4096))))
				i = t
			} else {
				i = h
			}
			j = i + 1
			*(*int64)(unsafe.Add(a, uint64(f))) = j
			l = j
		} else {
			k = 1
			if !guarded && m.MemSize.Load() < uint64(_consts[362]) {
				panic(oob{})
			}
			u = int64(base.AtomicRmwSubU64((*uint64)(unsafe.Add(a, _consts[360])), base.Ui64(k)))
			l = u - k
		}
		v = 0
		w = int64(base.AtomicRmwSubU64((*uint64)(unsafe.Add(a, uint64(b))), base.Ui64(int64(1))))
		n = c + 56
		x = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(n))), base.Ui64(v), base.Ui64(l)))
		y = *(*int64)(unsafe.Add(a, uint64(n)))
		o = y
	} else {
		o = g
	}
	return o
}
func Fn12642(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64 {
	a := m.M
	var f, c, d, o, p, b, q, r, e, g, s, h, i, j, t, k int64
	var u, v, l, w, x, n int64
	_, _ = v, w
	if guarded && uint64(l0+56) >= m.MaxMem || !guarded && uint64(l0+56)|(m.MemSize.Load()-uint64(l0+56+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(a, uint64(l0+56)))
	if f == 0 {
		c = m.G1
		if guarded && uint64(c+12) >= m.MaxMem || !guarded && uint64(c+12)|(m.MemSize.Load()-uint64(c+12+4)) >= 1<<48 {
			panic(oob{})
		}
		d = int64(*(*uint32)(unsafe.Add(a, uint64(c+12))))
		if guarded && uint64(d<<3+12018992) >= m.MaxMem || !guarded && uint64(d<<3+12018992)|(m.MemSize.Load()-uint64(d<<3+12018992+8)) >= 1<<48 {
			panic(oob{})
		}
		o = *(*int64)(unsafe.Add(a, uint64(d<<3+12018992)))
		if !guarded && m.MemSize.Load() < uint64(_consts[358]) {
			panic(oob{})
		}
		p = *(*int64)(unsafe.Add(a, _consts[359]))
		b = o + p
		q = 0
		if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
			panic(oob{})
		}
		r = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(b))), base.Ui64(int64(1))))
		if r == q {
			e = b + 8
			if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
				panic(oob{})
			}
			g = *(*int64)(unsafe.Add(a, uint64(e)))
			if g&4095 == 0 {
				if !guarded && m.MemSize.Load() < uint64(_consts[360]) {
					panic(oob{})
				}
				s = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, _consts[361])), base.Ui64(int64(4096))))
				h = s
			} else {
				h = g
			}
			i = h + 1
			*(*int64)(unsafe.Add(a, uint64(e))) = i
			k = i
		} else {
			j = 1
			if !guarded && m.MemSize.Load() < uint64(_consts[362]) {
				panic(oob{})
			}
			t = int64(base.AtomicRmwSubU64((*uint64)(unsafe.Add(a, _consts[360])), base.Ui64(j)))
			k = t - j
		}
		u = 0
		v = int64(base.AtomicRmwSubU64((*uint64)(unsafe.Add(a, uint64(b))), base.Ui64(int64(1))))
		l = l0 + 56
		w = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(l))), base.Ui64(u), base.Ui64(k)))
		x = *(*int64)(unsafe.Add(a, uint64(l)))
		n = x
	} else {
		n = f
	}
	return n
}
func Fn12643(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64 {
	a := m.M
	var f, c, d, o, p, b, q, r, e, g, s, h, i, j, t, k int64
	var u, v, l, w, x, n int64
	_, _ = v, w
	if l0 == 0 {
		return 0
	}
	if guarded && uint64(l0+56) >= m.MaxMem || !guarded && uint64(l0+56)|(m.MemSize.Load()-uint64(l0+56+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(a, uint64(l0+56)))
	if f == 0 {
		c = m.G1
		if guarded && uint64(c+12) >= m.MaxMem || !guarded && uint64(c+12)|(m.MemSize.Load()-uint64(c+12+4)) >= 1<<48 {
			panic(oob{})
		}
		d = int64(*(*uint32)(unsafe.Add(a, uint64(c+12))))
		if guarded && uint64(d<<3+12018992) >= m.MaxMem || !guarded && uint64(d<<3+12018992)|(m.MemSize.Load()-uint64(d<<3+12018992+8)) >= 1<<48 {
			panic(oob{})
		}
		o = *(*int64)(unsafe.Add(a, uint64(d<<3+12018992)))
		if !guarded && m.MemSize.Load() < uint64(_consts[358]) {
			panic(oob{})
		}
		p = *(*int64)(unsafe.Add(a, _consts[359]))
		b = o + p
		q = 0
		if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
			panic(oob{})
		}
		r = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(b))), base.Ui64(int64(1))))
		if r == q {
			e = b + 8
			if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
				panic(oob{})
			}
			g = *(*int64)(unsafe.Add(a, uint64(e)))
			if g&4095 == 0 {
				if !guarded && m.MemSize.Load() < uint64(_consts[360]) {
					panic(oob{})
				}
				s = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, _consts[361])), base.Ui64(int64(4096))))
				h = s
			} else {
				h = g
			}
			i = h + 1
			*(*int64)(unsafe.Add(a, uint64(e))) = i
			k = i
		} else {
			j = 1
			if !guarded && m.MemSize.Load() < uint64(_consts[362]) {
				panic(oob{})
			}
			t = int64(base.AtomicRmwSubU64((*uint64)(unsafe.Add(a, _consts[360])), base.Ui64(j)))
			k = t - j
		}
		u = 0
		v = int64(base.AtomicRmwSubU64((*uint64)(unsafe.Add(a, uint64(b))), base.Ui64(int64(1))))
		l = l0 + 56
		w = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(l))), base.Ui64(u), base.Ui64(k)))
		x = *(*int64)(unsafe.Add(a, uint64(l)))
		n = x
	} else {
		n = f
	}
	return n
}
func Fn12671(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64 {
	return -22
}
func Fn12691(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64 {
	return -524
}
func Fn12692(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64 {
	return -95
}
func Fn12706(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	return -524
}
func Fn12759(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64 {
	b := m.M
	var c, d, a int64
	if guarded && uint64(l0+8) >= m.MaxMem || !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l0+8)))
	if c != 832848 {
		a = 0
	} else {
		if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
			panic(oob{})
		}
		d = *(*int64)(unsafe.Add(b, uint64(l0+24)))
		a = d
	}
	return a
}
func Fn12771(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn13123(m, l0, 6449)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn12787(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int64
	var e int32
	c = 12086008
	m.StepsLeft = a - 1
	Fn1513(m, c)
	b = m.M
	a = m.StepsLeft
	if !guarded && m.MemSize.Load() < uint64(_consts[352]) {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(b, _consts[353]))
	m.StepsLeft = a - 1
	e = Fn12187(m, d, 2284504)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1519(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return e
}
func Fn12793(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+12) >= m.MaxMem || !guarded && uint64(l0+12)|(m.MemSize.Load()-uint64(l0+12+4)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, uint64(l0+12)))
	return base.B2i32(a == 1)
}
func Fn12804(m *base.Module, l0 int64, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, uint64(l0)))
	return a
}
func Fn12859(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+48) >= m.MaxMem || !guarded && uint64(l0+48)|(m.MemSize.Load()-uint64(l0+48+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+48)))
	return a + 192
}
func Fn12860(m *base.Module) int64 {
	return 12086272
}
func Fn12898(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64 {
	b := m.M
	var a int32
	a = 0
	if guarded && uint64(l2+236) >= m.MaxMem || !guarded && uint64(l2+236)|(m.MemSize.Load()-uint64(l2+236+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(b, uint64(l2+236))) = uint16(a)
	return l4
}
func Fn12901(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0-1032) >= m.MaxMem || !guarded && uint64(l0-1032)|(m.MemSize.Load()-uint64(l0-1032+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0-1032)))
	return a + 192
}
func Fn12971(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int64
	if guarded && uint64(l0+1344) >= m.MaxMem || !guarded && uint64(l0+1344)|(m.MemSize.Load()-uint64(l0+1344+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+1344)))
	return base.B2i32(a == 0)
}
func Fn12989(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, e, c, i, d, j int64
	var h, l, k, n, g int32
	_ = n
	f = 2286592
	m.StepsLeft = a - 1
	Fn1513(m, 12086008)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1488(m, 12092552)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	h = Fn969(m, 12088968, f)
	b = m.M
	a = m.StepsLeft
	if h != 0 {
		g = h
		goto a
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[363]) {
		panic(oob{})
	}
	l = int32(*(*uint8)(unsafe.Add(b, _consts[364])))
	if l&1 == 0 {
		g = h
		goto a
	}
	e = 2280592
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(e)))
	if c == 2280592 {
		goto d
	}
	m.StepsLeft = a - 1
	k = Fn12255(m, f, c-32)
	b = m.M
	a = m.StepsLeft
	if k == 0 {
		e = c
		goto c
	}
	if guarded && uint64(c+8) >= m.MaxMem || !guarded && uint64(c+8)|(m.MemSize.Load()-uint64(c+8+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(b, uint64(c+8)))
	if i != 2280592 {
		goto e
	}
b:
	m.StepsLeft = a - 1
	n = Fn970(m, 12088968, f)
	b = m.M
	a = m.StepsLeft
	g = k
a:
	m.StepsLeft = a - 1
	Fn12360(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1519(m, 12086008)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return g
d:
	g = 0
	goto a
e:
	d = i
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn12256(m, f, d-32)
	b = m.M
	a = m.StepsLeft
	if guarded && uint64(d+8) >= m.MaxMem || !guarded && uint64(d+8)|(m.MemSize.Load()-uint64(d+8+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(b, uint64(d+8)))
	if j != 2280592 {
		d = j
		goto f
	}
	goto b
	goto b
}
func Fn13035(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, n, o, p, q int32
	var e, g, h, i, j, b, k, r, d, l, s int64
	_, _ = p, s
	if !guarded && m.MemSize.Load() < uint64(_consts[365]) {
		panic(oob{})
	}
	f = int32(*(*uint16)(unsafe.Add(a, _consts[366])))
	if f == 768 {
		goto c
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[367]) {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, _consts[368]))
	if h != 0 {
		goto d
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[369]) {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(a, _consts[370]))
	if i == 0 {
		goto e
	}
	j = i + 96
f:
	b = j
a:
	if b != 0 {
		goto g
	}
h:
	if !guarded && m.MemSize.Load() < uint64(_consts[376]) {
		panic(oob{})
	}
	n = int32(*(*uint8)(unsafe.Add(a, _consts[377])))
	if n != 0 {
		goto b
	}
	o = 1
	*(*uint8)(unsafe.Add(a, _consts[377])) = uint8(o)
	k = 0
	m.StepsLeft = c - 1
	Fn427(m, 843160, 630, k, k)
	a = m.M
	c = m.StepsLeft
i:
	m.StepsLeft = c
	return 0
b:
	goto i
g:
	r = 12088952
	m.StepsLeft = c - 1
	Fn1532(m, r)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(a, uint64(b)))
	if !guarded && m.MemSize.Load() < uint64(_consts[371]) {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, _consts[372])) = b
	l = 2286928
	*(*int64)(unsafe.Add(a, _consts[373])) = d
	*(*int64)(unsafe.Add(a, uint64(b))) = l
	if guarded && uint64(d+8) >= m.MaxMem || !guarded && uint64(d+8)|(m.MemSize.Load()-uint64(d+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+8))) = l
	s = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[374]) {
		panic(oob{})
	}
	p = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[375]), 65535, base.Ui32(int32(1))))
	q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[54]))))
	if q != 0 {
		goto j
	}
k:
	goto b
c:
	if !guarded && m.MemSize.Load() < uint64(_consts[367]) {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, _consts[368]))
	if !guarded && m.MemSize.Load() < uint64(_consts[369]) {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(a, _consts[370]))
	if g == 0 {
		goto l
	}
	if e == 0 {
		goto m
	}
n:
	b = e + 376
	goto a
m:
	b = g + 80
	goto a
l:
	if e != 0 {
		goto n
	}
	goto h
d:
	b = h + 192
	goto a
e:
	j = base.I64_extend_i32_u(int32(uint32(f)>>8)&15)<<4 + 12089040
	goto f
j:
	m.StepsLeft = c - 1
	Fn227(m, 12088952)
	a = m.M
	c = m.StepsLeft
	goto k
}
func Fn13049(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, f, c, d, e, g, i, j int64
	var k, l, n, o int32
	_, _ = j, n
	m.StepsLeft = b - 1
	Fn1532(m, 12093720)
	a = m.M
	b = m.StepsLeft
	h = 1173520
	f = h
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, uint64(f)))
	if h != c {
		goto b
	}
c:
	d = 8
	if guarded && uint64(c+d) >= m.MaxMem || !guarded && uint64(c+d)|(m.MemSize.Load()-uint64(c+d+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, uint64(c+d)))
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(a, uint64(e)))
	if !guarded && m.MemSize.Load() < uint64(_consts[378]) {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, _consts[379])) = e
	i = 2286976
	*(*int64)(unsafe.Add(a, _consts[380])) = g
	*(*int64)(unsafe.Add(a, uint64(e))) = i
	if guarded && uint64(g+d) >= m.MaxMem || !guarded && uint64(g+d)|(m.MemSize.Load()-uint64(g+d+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+d))) = i
	j = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[381]) {
		panic(oob{})
	}
	n = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[382]), 65535, base.Ui32(int32(1))))
	o = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[54]))))
	if o != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return 0
b:
	if !guarded && m.MemSize.Load() < uint64(_consts[383]) {
		panic(oob{})
	}
	k = int32(*(*uint16)(unsafe.Add(a, _consts[384])))
	if guarded && uint64(c-30) >= m.MaxMem || !guarded && uint64(c-30)|(m.MemSize.Load()-uint64(c-30+2)) >= 1<<48 {
		panic(oob{})
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint64(c-30))))
	if uint32(l) <= uint32(k) {
		f = c
		goto a
	}
	goto c
d:
	m.StepsLeft = b - 1
	Fn227(m, 12093720)
	a = m.M
	b = m.StepsLeft
	goto e
}
func Fn13060(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.M
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0))) = 0
	return 0
}
func Fn13094(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int64
	var c int32
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0)))
	if guarded && uint64(a+56) >= m.MaxMem || !guarded && uint64(a+56)|(m.MemSize.Load()-uint64(a+56+4)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int32)(unsafe.Add(b, uint64(a+56)))
	return c
}
func Fn13110(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn13109(m, l0, l1, 0, 1, 3264)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn13133(m *base.Module, l0 int64, l1 int32, l2 int64) int32 {
	return -515
}
func Fn13178(m *base.Module) int32 {
	e := m.M
	var a, b, f int64
	var c, d int32
	if !guarded && m.MemSize.Load() < uint64(_consts[385]) {
		panic(oob{})
	}
	a = int64(*(*uint8)(unsafe.Add(e, _consts[386])))
	if uint64(a) <= 45 {
		b = 0
		if guarded && uint64(a<<3+12093280) >= m.MaxMem || !guarded && uint64(a<<3+12093280)|(m.MemSize.Load()-uint64(a<<3+12093280+8)) >= 1<<48 {
			panic(oob{})
		}
		f = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(e, uint64(a<<3+12093280))), base.Ui64(b), base.Ui64(int64(896856))))
		if f == b {
			c = 0
		} else {
			c = -16
		}
		d = c
	} else {
		d = -22
	}
	return d
}
func Fn13186(m *base.Module, l0 int64, l1 int32) {
	a := m.M
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint64(l0))) = base.I64_extend_i32_u(l1)
	return
}
func Fn13202(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	return 1
}
func Fn13227(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, d, b, e int64
	c = 12095912
	d = 0
	b = m.G1
	if !guarded && m.MemSize.Load() < uint64(_consts[387]) {
		panic(oob{})
	}
	e = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(m.M, _consts[388])), base.Ui64(b), base.Ui64(d)))
	if e != b {
		m.StepsLeft = a - 1
		Fn1492(m, c)
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn13254(m *base.Module, l0 int64, l1 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, c, g, h, i, j, k, e, l int64
	var n, o int32
	d = 0
	f = m.G0
	c = f - 32
	m.G0 = c
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(c)+24)) = d
	*(*int64)(unsafe.Add(b, uint64(c)+16)) = d
	if !guarded && m.MemSize.Load() < uint64(_consts[389]) {
		panic(oob{})
	}
	n = *(*int32)(unsafe.Add(b, _consts[390]))
	if n <= 0 {
	} else {
		*(*int64)(unsafe.Add(b, uint64(c)+8)) = 0
		m.StepsLeft = a - 1
		o = Fn8755(m, 2325445, c+8)
		b = m.M
		a = m.StepsLeft
		if o == 0 {
		} else {
			m.StepsLeft = a - 1
			Fn9371(m, 12097248, 16)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8756(m, 2325445, 2289848, c+8)
			b = m.M
			a = m.StepsLeft
		}
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[391]) {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(b, _consts[392]))
	*(*int64)(unsafe.Add(b, uint64(c)+16)) = g
	if !guarded && m.MemSize.Load() < uint64(_consts[393]) {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(b, _consts[391]))
	if guarded && uint64(l0+712) >= m.MaxMem || !guarded && uint64(l0+712)|(m.MemSize.Load()-uint64(l0+712+4)) >= 1<<48 {
		panic(oob{})
	}
	i = int64(*(*uint32)(unsafe.Add(b, uint64(l0+712))))
	*(*int64)(unsafe.Add(b, uint64(c)+24)) = h ^ i
	if l1&7 != 0 {
		m.StepsLeft = a - 1
		j = Fn16384(m, l1, 39, c+16)
		b = m.M
		a = m.StepsLeft
		e = j
	} else {
		m.StepsLeft = a - 1
		k = Fn16383(m, l1, 39, c+16)
		b = m.M
		a = m.StepsLeft
		e = k
	}
	m.G0 = c + 32
	m.StepsLeft = a - 1
	l = Fn13255(m, l0, l1, base.I32_wrap_i64(e))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return l
}
func Fn13279(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h, i int64
	var j, k int32
	e = m.G0
	c = e - 16
	m.G0 = c
	if !guarded && m.MemSize.Load() < uint64(_consts[390]) {
		panic(oob{})
	}
	j = *(*int32)(unsafe.Add(b, _consts[394]))
	if j <= 0 {
	} else {
		if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+16)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(b, uint64(c)+8)) = 0
		m.StepsLeft = a - 1
		k = Fn8755(m, 2325444, c+8)
		b = m.M
		a = m.StepsLeft
		if k == 0 {
		} else {
			m.StepsLeft = a - 1
			Fn9371(m, 12097072, 16)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8756(m, 2325444, 2289844, c+8)
			b = m.M
			a = m.StepsLeft
		}
	}
	if guarded && uint64(l0+160) >= m.MaxMem || !guarded && uint64(l0+160)|(m.MemSize.Load()-uint64(l0+160+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(b, uint64(l0+160)))
	if guarded && uint64(l0+136) >= m.MaxMem || !guarded && uint64(l0+136)|(m.MemSize.Load()-uint64(l0+136+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(b, uint64(l0+136)))
	d = 12097072
	m.StepsLeft = a - 1
	h = Fn16383(m, l0+32, 40, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	i = Fn16388(m, l0, f, g, h, d)
	b = m.M
	a = m.StepsLeft
	m.G0 = c + 16
	m.StepsLeft = a
	return base.I32_wrap_i64(i)
}
func Fn13324(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn13261(m, l1, l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn13358(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	if guarded && uint64(l0+32) >= m.MaxMem || !guarded && uint64(l0+32)|(m.MemSize.Load()-uint64(l0+32+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l0+32)))
	m.StepsLeft = a - 1
	Fn3483(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn13476(m *base.Module, l0 int64, l1 int32, l2 int32) int32 {
	f := m.StepsLeft
	b := m.M
	var h, y, d, z, a int64
	var an, j, g, A, B, C, D, ao, E, ap, aq, l, F, n, o, G int32
	var H, I, p, q, r, J, s, K, L, N, t, O, i, e, c, ar int32
	var P, as, Q, at, R, au, S, av, T, U, aw, V, W, ax, X, Y int32
	var ay, Z, aa, az, ab, ac, ad, aA, ae, af, ag, aB, ah, k, ai, aC int32
	var aj, u, v, w, x, ak, al, am int32
	if guarded {
		if uint64(l0) >= m.MaxMem {
			panic(oob{})
		}
	}
	h = 0
l:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	y = h + 1
	if !guarded && uint64(l0+h)|(m.MemSize.Load()-uint64(l0+h+1)) >= 1<<48 {
		panic(oob{})
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint64(l0+h))))
	if an != 0 {
		h = y
		goto l
	}
	j = base.I32_wrap_i64(y - 1)
	g = j + l2 - 559038737
	if uint32(j) < 13 {
		goto m
	}
	if guarded {
		if uint64(l0)+4 >= m.MaxMem {
			panic(oob{})
		}
		if uint64(l0) >= m.MaxMem {
			panic(oob{})
		}
	}
	d = l0
	A = j
	B = g
	C = g
	D = g
n:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if !guarded && uint64(d+4)|(m.MemSize.Load()-uint64(d+4+4)) >= 1<<48 {
		panic(oob{})
	}
	ao = *(*int32)(unsafe.Add(b, uint64(d+4)))
	E = ao + C
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+4)) >= 1<<48 {
		panic(oob{})
	}
	ap = *(*int32)(unsafe.Add(b, uint64(d)))
	if !guarded && uint64(d+8)|(m.MemSize.Load()-uint64(d+8+4)) >= 1<<48 {
		panic(oob{})
	}
	aq = *(*int32)(unsafe.Add(b, uint64(d+8)))
	l = aq + D
	F = 4
	n = ap + B - l ^ base.I32_rotl(l, F)
	o = E - n ^ base.I32_rotl(n, int32(6))
	G = l + E
	H = n + G
	I = o + H
	p = G - o ^ base.I32_rotl(o, int32(8))
	q = H - p ^ base.I32_rotl(p, int32(16))
	r = I - q ^ base.I32_rotl(q, int32(19))
	J = p + I
	s = q + J
	K = r + s
	L = J - r ^ base.I32_rotl(r, F)
	z = d + 12
	N = 12
	t = A - N
	if uint32(N) < uint32(t) {
		d = z
		A = t
		B = s
		C = K
		D = L
		goto n
	}
	a = z
	O = t
	i = s
	e = K
	c = L
o:
	switch O - 1 {
	case 0:
		ah = i
		k = e
		ai = c
		goto a
	case 1:
		ae = i
		af = e
		ag = c
		goto b
	case 2:
		ab = i
		ac = e
		ad = c
		goto c
	case 3:
		Z = e
		aa = c
		goto d
	case 4:
		X = e
		Y = c
		goto e
	case 5:
		V = e
		W = c
		goto f
	case 6:
		T = e
		U = c
		goto g
	case 7:
		S = c
		goto h
	case 8:
		R = c
		goto i
	case 9:
		Q = c
		goto j
	case 10:
		P = c
		goto k
	case 11:
		goto p
	default:
		am = c
	}
q:
	m.StepsLeft = f
	return am
m:
	a = l0
	O = j
	i = g
	e = g
	c = g
	goto o
a:
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+1)) >= 1<<48 {
		panic(oob{})
	}
	aC = int32(*(*uint8)(unsafe.Add(b, uint64(a))))
	aj = 14
	u = k ^ ai - base.I32_rotl(k, aj)
	v = ah + aC ^ u - base.I32_rotl(u, int32(11))
	w = v ^ k - base.I32_rotl(v, int32(25))
	x = w ^ u - base.I32_rotl(w, int32(16))
	ak = x ^ v - base.I32_rotl(x, int32(4))
	al = ak ^ w - base.I32_rotl(ak, aj)
	am = al ^ x - base.I32_rotl(al, int32(24))
	goto q
b:
	if guarded && uint64(a+1) >= m.MaxMem || !guarded && uint64(a+1)|(m.MemSize.Load()-uint64(a+1+1)) >= 1<<48 {
		panic(oob{})
	}
	aB = int32(*(*uint8)(unsafe.Add(b, uint64(a+1))))
	ah = aB<<8 + ae
	k = af
	ai = ag
	goto a
c:
	if guarded && uint64(a+2) >= m.MaxMem || !guarded && uint64(a+2)|(m.MemSize.Load()-uint64(a+2+1)) >= 1<<48 {
		panic(oob{})
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint64(a+2))))
	ae = aA<<16 + ab
	af = ac
	ag = ad
	goto b
d:
	if guarded && uint64(a+3) >= m.MaxMem || !guarded && uint64(a+3)|(m.MemSize.Load()-uint64(a+3+1)) >= 1<<48 {
		panic(oob{})
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint64(a+3))))
	ab = az<<24 + i
	ac = Z
	ad = aa
	goto c
e:
	if guarded && uint64(a+4) >= m.MaxMem || !guarded && uint64(a+4)|(m.MemSize.Load()-uint64(a+4+1)) >= 1<<48 {
		panic(oob{})
	}
	ay = int32(*(*uint8)(unsafe.Add(b, uint64(a+4))))
	Z = X + ay
	aa = Y
	goto d
f:
	if guarded && uint64(a+5) >= m.MaxMem || !guarded && uint64(a+5)|(m.MemSize.Load()-uint64(a+5+1)) >= 1<<48 {
		panic(oob{})
	}
	ax = int32(*(*uint8)(unsafe.Add(b, uint64(a+5))))
	X = ax<<8 + V
	Y = W
	goto e
g:
	if guarded && uint64(a+6) >= m.MaxMem || !guarded && uint64(a+6)|(m.MemSize.Load()-uint64(a+6+1)) >= 1<<48 {
		panic(oob{})
	}
	aw = int32(*(*uint8)(unsafe.Add(b, uint64(a+6))))
	V = aw<<16 + T
	W = U
	goto f
h:
	if guarded && uint64(a+7) >= m.MaxMem || !guarded && uint64(a+7)|(m.MemSize.Load()-uint64(a+7+1)) >= 1<<48 {
		panic(oob{})
	}
	av = int32(*(*uint8)(unsafe.Add(b, uint64(a+7))))
	T = av<<24 + e
	U = S
	goto g
i:
	if guarded && uint64(a+8) >= m.MaxMem || !guarded && uint64(a+8)|(m.MemSize.Load()-uint64(a+8+1)) >= 1<<48 {
		panic(oob{})
	}
	au = int32(*(*uint8)(unsafe.Add(b, uint64(a+8))))
	S = R + au
	goto h
j:
	if guarded && uint64(a+9) >= m.MaxMem || !guarded && uint64(a+9)|(m.MemSize.Load()-uint64(a+9+1)) >= 1<<48 {
		panic(oob{})
	}
	at = int32(*(*uint8)(unsafe.Add(b, uint64(a+9))))
	R = at<<8 + Q
	goto i
k:
	if guarded && uint64(a+10) >= m.MaxMem || !guarded && uint64(a+10)|(m.MemSize.Load()-uint64(a+10+1)) >= 1<<48 {
		panic(oob{})
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint64(a+10))))
	Q = as<<16 + P
	goto j
p:
	if guarded && uint64(a+11) >= m.MaxMem || !guarded && uint64(a+11)|(m.MemSize.Load()-uint64(a+11+1)) >= 1<<48 {
		panic(oob{})
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint64(a+11))))
	P = ar<<24 + c
	goto k
}
func Fn13544(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	if guarded && uint64(l0+88) >= m.MaxMem || !guarded && uint64(l0+88)|(m.MemSize.Load()-uint64(l0+88+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l0+88)))
	m.StepsLeft = a - 1
	Fn3483(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn13577(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	_ = b
	m.StepsLeft = a - 1
	b = Fn749(m, 2290680, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn13588(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+24) >= m.MaxMem || !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+1)) >= 1<<48 {
		panic(oob{})
	}
	a = int32(*(*uint8)(unsafe.Add(b, uint64(l0+24))))
	return base.B2i32(a == 0)
}
func Fn13600(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn13593(m, l0, l1, l2+8)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn13629(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var b, c, e int64
	var f int32
	if guarded && uint64(l1+8) >= m.MaxMem || !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(d, uint64(l1+8)))
	c = b + 16
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(d, uint64(c)))
	if e != c {
	} else {
		if !guarded && uint64(b+200)|(m.MemSize.Load()-uint64(b+200+1)) >= 1<<48 {
			panic(oob{})
		}
		f = int32(*(*uint8)(unsafe.Add(d, uint64(b+200))))
		if f&1 == 0 {
		} else {
			m.StepsLeft = a - 1
			Fn13442(m, l0, b)
			d = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return
}
func Fn13667(m *base.Module, l0 int64, l1 int64, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var f, a int64
	var g, h, i, j, k, d, l, n, o, p, q, e int32
	f = m.G0
	a = f - 16
	m.G0 = a
	if guarded && uint64(l1+8) >= m.MaxMem || !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+1)) >= 1<<48 {
		panic(oob{})
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint64(l1+8))))
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+13)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(a)+12)) = uint8(g)
	m.StepsLeft = c - 1
	h = Fn8916(m, l0, 2, 1, a+12)
	b = m.M
	c = m.StepsLeft
	if h != 0 {
		goto a
	}
	if !guarded && uint64(l1+9)|(m.MemSize.Load()-uint64(l1+9+1)) >= 1<<48 {
		panic(oob{})
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint64(l1+9))))
	if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(a)+12)) = i << 24
	m.StepsLeft = c - 1
	j = Fn8916(m, l0, 3, 4, a+12)
	b = m.M
	c = m.StepsLeft
	if j != 0 {
		goto a
	}
	if !guarded && uint64(l1+10)|(m.MemSize.Load()-uint64(l1+10+1)) >= 1<<48 {
		panic(oob{})
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint64(l1+10))))
	*(*int32)(unsafe.Add(b, uint64(a)+12)) = k << 24
	d = 4
	m.StepsLeft = c - 1
	l = Fn8916(m, l0, d, d, a+12)
	b = m.M
	c = m.StepsLeft
	if l != 0 {
		goto a
	}
	if !guarded && uint64(l1+14)|(m.MemSize.Load()-uint64(l1+14+1)) >= 1<<48 {
		panic(oob{})
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint64(l1+14))))
	*(*int32)(unsafe.Add(b, uint64(a)+12)) = n << 24
	m.StepsLeft = c - 1
	o = Fn8916(m, l0, 5, 4, a+12)
	b = m.M
	c = m.StepsLeft
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint64(l1+11))))
	*(*int32)(unsafe.Add(b, uint64(a)+12)) = p << 24
	m.StepsLeft = c - 1
	q = Fn8916(m, l0, 6, 4, a+12)
	b = m.M
	c = m.StepsLeft
	if q != 0 {
		goto a
	}
	e = 0
b:
	m.G0 = a + 16
	m.StepsLeft = c
	return e
a:
	e = -1
	goto b
}
func Fn13674(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	if guarded && uint64(l1+8) >= m.MaxMem || !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l1+8)))
	m.StepsLeft = a - 1
	Fn3483(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn13679(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	if guarded && uint64(l1+136) >= m.MaxMem || !guarded && uint64(l1+136)|(m.MemSize.Load()-uint64(l1+136+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l1+136)))
	m.StepsLeft = a - 1
	Fn3084(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn13680(m *base.Module, l0 int64, l1 int64, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn13681(m, l0, l1+136, l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn13684(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	if guarded && uint64(l1+8) >= m.MaxMem || !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l1+8)))
	m.StepsLeft = a - 1
	Fn3084(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn13685(m *base.Module, l0 int64, l1 int64, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn13681(m, l0, l1+8, l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn13718(m *base.Module, l0 int64, l1 int64) int64 {
	return 256
}
func Fn13723(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	if guarded && uint64(l1+56) >= m.MaxMem || !guarded && uint64(l1+56)|(m.MemSize.Load()-uint64(l1+56+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l1+56)))
	m.StepsLeft = a - 1
	Fn13448(m, l1, c, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn13739(m *base.Module, l0 int64, l1 int32, l2 int32) int32 {
	h := m.StepsLeft
	b := m.M
	var i, d, x, a int64
	var f, y, z, A, B, al, C, am, an, k, D, l, n, E, F, G int32
	var o, p, q, H, r, I, J, K, s, L, g, e, c, ao, N, ap int32
	var O, aq, P, ar, Q, as, R, S, at, T, U, au, V, W, av, X int32
	var Y, aw, Z, aa, ab, ax, ac, ad, ae, ay, af, j, ag, az, ah, t int32
	var u, v, w, ai, aj, ak int32
	if guarded && uint64(l0+8) >= m.MaxMem || !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(b, uint64(l0+8)))
	f = l1 + l2 - 559038737
	if uint32(l1) < 13 {
		goto l
	}
	if guarded {
		if uint64(i)+4 >= m.MaxMem {
			panic(oob{})
		}
		if uint64(i) >= m.MaxMem {
			panic(oob{})
		}
	}
	d = i
	y = l1
	z = f
	A = f
	B = f
m:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	if !guarded && uint64(d+4)|(m.MemSize.Load()-uint64(d+4+4)) >= 1<<48 {
		panic(oob{})
	}
	al = *(*int32)(unsafe.Add(b, uint64(d+4)))
	C = al + A
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+4)) >= 1<<48 {
		panic(oob{})
	}
	am = *(*int32)(unsafe.Add(b, uint64(d)))
	if !guarded && uint64(d+8)|(m.MemSize.Load()-uint64(d+8+4)) >= 1<<48 {
		panic(oob{})
	}
	an = *(*int32)(unsafe.Add(b, uint64(d+8)))
	k = an + B
	D = 4
	l = am + z - k ^ base.I32_rotl(k, D)
	n = C - l ^ base.I32_rotl(l, int32(6))
	E = k + C
	F = l + E
	G = n + F
	o = E - n ^ base.I32_rotl(n, int32(8))
	p = F - o ^ base.I32_rotl(o, int32(16))
	q = G - p ^ base.I32_rotl(p, int32(19))
	H = o + G
	r = p + H
	I = q + r
	J = H - q ^ base.I32_rotl(q, D)
	x = d + 12
	K = 12
	s = y - K
	if uint32(K) < uint32(s) {
		d = x
		y = s
		z = r
		A = I
		B = J
		goto m
	}
	a = x
	L = s
	g = r
	e = I
	c = J
n:
	switch L - 1 {
	case 0:
		af = g
		j = e
		ag = c
		goto a
	case 1:
		ac = g
		ad = e
		ae = c
		goto b
	case 2:
		Z = g
		aa = e
		ab = c
		goto c
	case 3:
		X = e
		Y = c
		goto d
	case 4:
		V = e
		W = c
		goto e
	case 5:
		T = e
		U = c
		goto f
	case 6:
		R = e
		S = c
		goto g
	case 7:
		Q = c
		goto h
	case 8:
		P = c
		goto i
	case 9:
		O = c
		goto j
	case 10:
		N = c
		goto k
	case 11:
		goto o
	default:
		ak = c
	}
p:
	m.StepsLeft = h
	return ak
l:
	a = i
	L = l1
	g = f
	e = f
	c = f
	goto n
a:
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+1)) >= 1<<48 {
		panic(oob{})
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint64(a))))
	ah = 14
	t = j ^ ag - base.I32_rotl(j, ah)
	u = af + az ^ t - base.I32_rotl(t, int32(11))
	v = u ^ j - base.I32_rotl(u, int32(25))
	w = v ^ t - base.I32_rotl(v, int32(16))
	ai = w ^ u - base.I32_rotl(w, int32(4))
	aj = ai ^ v - base.I32_rotl(ai, ah)
	ak = aj ^ w - base.I32_rotl(aj, int32(24))
	goto p
b:
	if guarded && uint64(a+1) >= m.MaxMem || !guarded && uint64(a+1)|(m.MemSize.Load()-uint64(a+1+1)) >= 1<<48 {
		panic(oob{})
	}
	ay = int32(*(*uint8)(unsafe.Add(b, uint64(a+1))))
	af = ay<<8 + ac
	j = ad
	ag = ae
	goto a
c:
	if guarded && uint64(a+2) >= m.MaxMem || !guarded && uint64(a+2)|(m.MemSize.Load()-uint64(a+2+1)) >= 1<<48 {
		panic(oob{})
	}
	ax = int32(*(*uint8)(unsafe.Add(b, uint64(a+2))))
	ac = ax<<16 + Z
	ad = aa
	ae = ab
	goto b
d:
	if guarded && uint64(a+3) >= m.MaxMem || !guarded && uint64(a+3)|(m.MemSize.Load()-uint64(a+3+1)) >= 1<<48 {
		panic(oob{})
	}
	aw = int32(*(*uint8)(unsafe.Add(b, uint64(a+3))))
	Z = aw<<24 + g
	aa = X
	ab = Y
	goto c
e:
	if guarded && uint64(a+4) >= m.MaxMem || !guarded && uint64(a+4)|(m.MemSize.Load()-uint64(a+4+1)) >= 1<<48 {
		panic(oob{})
	}
	av = int32(*(*uint8)(unsafe.Add(b, uint64(a+4))))
	X = V + av
	Y = W
	goto d
f:
	if guarded && uint64(a+5) >= m.MaxMem || !guarded && uint64(a+5)|(m.MemSize.Load()-uint64(a+5+1)) >= 1<<48 {
		panic(oob{})
	}
	au = int32(*(*uint8)(unsafe.Add(b, uint64(a+5))))
	V = au<<8 + T
	W = U
	goto e
g:
	if guarded && uint64(a+6) >= m.MaxMem || !guarded && uint64(a+6)|(m.MemSize.Load()-uint64(a+6+1)) >= 1<<48 {
		panic(oob{})
	}
	at = int32(*(*uint8)(unsafe.Add(b, uint64(a+6))))
	T = at<<16 + R
	U = S
	goto f
h:
	if guarded && uint64(a+7) >= m.MaxMem || !guarded && uint64(a+7)|(m.MemSize.Load()-uint64(a+7+1)) >= 1<<48 {
		panic(oob{})
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint64(a+7))))
	R = as<<24 + e
	S = Q
	goto g
i:
	if guarded && uint64(a+8) >= m.MaxMem || !guarded && uint64(a+8)|(m.MemSize.Load()-uint64(a+8+1)) >= 1<<48 {
		panic(oob{})
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint64(a+8))))
	Q = P + ar
	goto h
j:
	if guarded && uint64(a+9) >= m.MaxMem || !guarded && uint64(a+9)|(m.MemSize.Load()-uint64(a+9+1)) >= 1<<48 {
		panic(oob{})
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint64(a+9))))
	P = aq<<8 + O
	goto i
k:
	if guarded && uint64(a+10) >= m.MaxMem || !guarded && uint64(a+10)|(m.MemSize.Load()-uint64(a+10+1)) >= 1<<48 {
		panic(oob{})
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint64(a+10))))
	O = ap<<16 + N
	goto j
o:
	if guarded && uint64(a+11) >= m.MaxMem || !guarded && uint64(a+11)|(m.MemSize.Load()-uint64(a+11+1)) >= 1<<48 {
		panic(oob{})
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint64(a+11))))
	N = ao<<24 + c
	goto k
}
func Fn13763(m *base.Module, l0 int32) int32 {
	return l0 << 1
}
func Fn13764(m *base.Module, l0 int32) int32 {
	return int32(uint32(l0) >> 1)
}
func Fn13769(m *base.Module, l0 int64, l1 int64) int64 {
	return 72
}
func Fn13789(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, n, t, e, f, g, o, h, i, j, u, v, d, w, x int64
	var y, z, A, k, l, p, q, B, r, s, C int32
	_, _, _ = y, z, A
	b = l0 - 16
	n = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[187]) {
		panic(oob{})
	}
	t = int64(*(*uint16)(unsafe.Add(c, _consts[27])))
	e = t & (int64(-1) << (uint(n) % 64))
	if e != 0 {
		goto c
	}
d:
	if guarded && uint64(b+8) >= m.MaxMem || !guarded && uint64(b+8)|(m.MemSize.Load()-uint64(b+8+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(c, uint64(b+8)))
	m.StepsLeft = a - 1
	Fn3084(m, v)
	c = m.M
	a = m.StepsLeft
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	B = int32(*(*uint8)(unsafe.Add(c, uint64(b))))
	if B != 0 {
		goto e
	}
a:
	m.StepsLeft = a - 1
	Fn3483(m, b)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
c:
	y = base.B2i32(e&255 == 0)
	if e&255 == 0 {
		goto f
	}
	f = e
g:
	z = base.B2i32(f&15 == 0)
	if f&15 == 0 {
		goto h
	}
	g = f
i:
	A = base.B2i32(g&3 == 0)
	if g&3 == 0 {
		goto j
	}
	o = g
k:
	if e&255 == 0 {
		goto l
	}
	k = 0
m:
	if f&15 == 0 {
		goto n
	}
	l = k
o:
	if g&3 == 0 {
		goto p
	}
	p = l
q:
	q = base.I32_wrap_i64(o)&1 | p ^ 1
	h = base.I64_extend_i32_u(q)
	if guarded && uint64(h<<3+12018992) >= m.MaxMem || !guarded && uint64(h<<3+12018992)|(m.MemSize.Load()-uint64(h<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(c, uint64(h<<3+12018992)))
	if guarded && uint64(b+8) >= m.MaxMem || !guarded && uint64(b+8)|(m.MemSize.Load()-uint64(b+8+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(c, uint64(b+8)))
	if guarded && uint64(i+j) >= m.MaxMem || !guarded && uint64(i+j)|(m.MemSize.Load()-uint64(i+j+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(c, uint64(i+j)))
	m.StepsLeft = a - 1
	Fn3483(m, u)
	c = m.M
	a = m.StepsLeft
	if uint32(q) < 15 {
		n = h + 1
		goto b
	}
	goto d
f:
	f = int64(uint64(e) >> 8)
	goto g
h:
	g = int64(uint64(f) >> 4)
	goto i
j:
	o = int64(uint64(g) >> 2)
	goto k
l:
	k = 8
	goto m
n:
	l = k | 4
	goto o
p:
	p = l | 2
	goto q
e:
	if guarded {
		if uint64(b+56)+uint64(_consts[395]) >= m.MaxMem {
			panic(oob{})
		}
	}
	d = b + 56
	r = 0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !guarded && uint64(d-8)|(m.MemSize.Load()-uint64(d-8+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(c, uint64(d-8)))
	m.StepsLeft = a - 1
	Fn3483(m, w)
	c = m.M
	a = m.StepsLeft
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(c, uint64(d)))
	m.StepsLeft = a - 1
	Fn3483(m, x)
	c = m.M
	a = m.StepsLeft
	s = r + 1
	C = int32(*(*uint8)(unsafe.Add(c, uint64(b))))
	if uint32(s) < uint32(C) {
		d = d + 32
		r = s
		goto r
	}
	goto a
	goto a
}
func Fn13791(m *base.Module, l0 int64, l1 int64) int64 {
	return 48
}
func Fn13812(m *base.Module, l0 int64, l1 int64, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, j, d, f, c, k, v, l, n, g, o int64
	var h, p, w, x, y, q, r, s, i, t, e int32
	u = m.G0
	j = 16
	d = u - j
	m.G0 = d
	h = -1
	p = 1
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(b, uint64(l1)))
	if guarded && uint64(f+120) >= m.MaxMem || !guarded && uint64(f+120)|(m.MemSize.Load()-uint64(f+120+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(f+120)))
	k = c + j
	m.StepsLeft = a - 1
	v = Fn16396(m, k)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	w = Fn8916(m, l0, p, base.I32_wrap_i64(v)+p, k)
	b = m.M
	a = m.StepsLeft
	if w != 0 {
		e = h
	} else {
		if guarded && uint64(c+45) >= m.MaxMem || !guarded && uint64(c+45)|(m.MemSize.Load()-uint64(c+45+1)) >= 1<<48 {
			panic(oob{})
		}
		x = int32(*(*uint8)(unsafe.Add(b, uint64(c+45))))
		if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+16)) >= 1<<48 {
			panic(oob{})
		}
		*(*int32)(unsafe.Add(b, uint64(d)+12)) = x << 24
		m.StepsLeft = a - 1
		y = Fn8916(m, l0, 2, 4, d+12)
		b = m.M
		a = m.StepsLeft
		if y != 0 {
			e = h
		} else {
			if !guarded && uint64(c+100)|(m.MemSize.Load()-uint64(c+100+4)) >= 1<<48 {
				panic(oob{})
			}
			q = *(*int32)(unsafe.Add(b, uint64(c+100)))
			r = *(*int32)(unsafe.Add(b, uint64(c+96)))
			s = (r + 7) & -8
			m.StepsLeft = a - 1
			l = Fn8914(m, l0, 3, s)
			b = m.M
			a = m.StepsLeft
			if l == 0 {
				e = h
			} else {
				n = l + 4
				if q != 0 {
					i = q
				} else {
					i = r
				}
				g = base.I64_extend_i32_u(i)
				if g != 0 {
					base.MemoryCopy64(m, n, l1+8, g)
				} else {
				}
				t = 0
				o = base.I64_extend_i32_u(s - i)
				if o == 0 {
					e = t
				} else {
					base.MemoryFill64(m, n+g, int32(0), o)
					e = t
				}
			}
		}
	}
	m.G0 = d + 16
	m.StepsLeft = a
	return e
}
func Fn13813(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn13818(m, l0, l1, l2, l1+8)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn13815(m *base.Module, l0 int64, l1 int64, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, v, j, d, f, c, k, w, l, n, g, o int64
	var h, p, x, y, z, q, r, s, i, t, e int32
	if guarded && uint64(l1+8) >= m.MaxMem || !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(b, uint64(l1+8)))
	v = m.G0
	j = 16
	d = v - j
	m.G0 = d
	h = -1
	p = 1
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(b, uint64(l1)))
	if guarded && uint64(f+120) >= m.MaxMem || !guarded && uint64(f+120)|(m.MemSize.Load()-uint64(f+120+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(f+120)))
	k = c + j
	m.StepsLeft = a - 1
	w = Fn16396(m, k)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	x = Fn8916(m, l0, p, base.I32_wrap_i64(w)+p, k)
	b = m.M
	a = m.StepsLeft
	if x != 0 {
		e = h
	} else {
		if guarded && uint64(c+45) >= m.MaxMem || !guarded && uint64(c+45)|(m.MemSize.Load()-uint64(c+45+1)) >= 1<<48 {
			panic(oob{})
		}
		y = int32(*(*uint8)(unsafe.Add(b, uint64(c+45))))
		if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+16)) >= 1<<48 {
			panic(oob{})
		}
		*(*int32)(unsafe.Add(b, uint64(d)+12)) = y << 24
		m.StepsLeft = a - 1
		z = Fn8916(m, l0, 2, 4, d+12)
		b = m.M
		a = m.StepsLeft
		if z != 0 {
			e = h
		} else {
			if !guarded && uint64(c+100)|(m.MemSize.Load()-uint64(c+100+4)) >= 1<<48 {
				panic(oob{})
			}
			q = *(*int32)(unsafe.Add(b, uint64(c+100)))
			r = *(*int32)(unsafe.Add(b, uint64(c+96)))
			s = (r + 7) & -8
			m.StepsLeft = a - 1
			l = Fn8914(m, l0, 3, s)
			b = m.M
			a = m.StepsLeft
			if l == 0 {
				e = h
			} else {
				n = l + 4
				if q != 0 {
					i = q
				} else {
					i = r
				}
				g = base.I64_extend_i32_u(i)
				if g != 0 {
					base.MemoryCopy64(m, n, u, g)
				} else {
				}
				t = 0
				o = base.I64_extend_i32_u(s - i)
				if o == 0 {
					e = t
				} else {
					base.MemoryFill64(m, n+g, int32(0), o)
					e = t
				}
			}
		}
	}
	m.G0 = d + 16
	m.StepsLeft = a
	return e
}
func Fn13846(m *base.Module, l0 int64, l1 int64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var g, s, a, e, t, d, i, j, k, l, n, f, h int64
	var u, v, w, o, p, x, q, y, z, r int32
	g = 8
	s = m.G0
	a = s - 16
	m.G0 = a
	e = 24
	if guarded && uint64(l1+32) >= m.MaxMem || !guarded && uint64(l1+32)|(m.MemSize.Load()-uint64(l1+32+8)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(c, uint64(l1+32)))
	if !guarded && uint64(l1+44)|(m.MemSize.Load()-uint64(l1+44+1)) >= 1<<48 {
		panic(oob{})
	}
	u = int32(*(*uint8)(unsafe.Add(c, uint64(l1+44))))
	if guarded && uint64(l1+e) >= m.MaxMem || !guarded && uint64(l1+e)|(m.MemSize.Load()-uint64(l1+e+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(l1+e)))
	i = 56
	j = 65280
	k = 40
	l = 16711680
	n = 4278190080
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(c, uint64(a)+8)) = d<<(uint(i)%64) | d&j<<(uint(k)%64) | (d&l<<(uint(e)%64) | d&n<<(uint(g)%64)) | (int64(uint64(d)>>(uint(g)%64))&n | int64(uint64(d)>>(uint(e)%64))&l | (int64(uint64(d)>>(uint(k)%64))&j | int64(uint64(d)>>(uint(i)%64))))
	m.StepsLeft = b - 1
	v = Fn8917(m, l0, 1, 8, a+g, 6)
	c = m.M
	b = m.StepsLeft
	if v != 0 {
		goto a
	}
	f = base.I64_div_u_s(t, int64(1000000000))
	h = 8
	*(*int64)(unsafe.Add(c, uint64(a)+8)) = int64(uint64(f)>>(uint(h)%64))&117440512 | (f<<56 | f&65280<<40 | (f&16711680<<24 | f&4278190080<<(uint(h)%64)))
	m.StepsLeft = b - 1
	w = Fn8917(m, l0, 2, 8, a+h, 6)
	c = m.M
	b = m.StepsLeft
	if w != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(c, uint64(l1+40)))
	p = 16711935
	*(*int32)(unsafe.Add(c, uint64(a)+8)) = base.I32_rotr(o&p, int32(8)) | base.I32_rotr(o, int32(24))&p
	m.StepsLeft = b - 1
	x = Fn8916(m, l0, 3, 4, a+8)
	c = m.M
	b = m.StepsLeft
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint64(a)+8)) = 0
	q = 4
	m.StepsLeft = b - 1
	y = Fn8916(m, l0, q, q, a+8)
	c = m.M
	b = m.StepsLeft
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint64(a)+8)) = u << 24
	m.StepsLeft = b - 1
	z = Fn8916(m, l0, 5, 4, a+8)
	c = m.M
	b = m.StepsLeft
	if z != 0 {
		goto a
	}
	r = 0
b:
	m.G0 = a + 16
	m.StepsLeft = b
	return r
a:
	r = -1
	goto b
}
func Fn13850(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn13845(m, l1+8, l2, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn13851(m *base.Module, l0 int64, l1 int64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var g, s, a, e, t, d, i, j, k, l, n, f, h int64
	var u, v, w, o, p, x, q, y, z, r int32
	g = 8
	s = m.G0
	a = s - 16
	m.G0 = a
	e = 24
	if guarded && uint64(l1+32) >= m.MaxMem || !guarded && uint64(l1+32)|(m.MemSize.Load()-uint64(l1+32+8)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(c, uint64(l1+32)))
	if !guarded && uint64(l1+44)|(m.MemSize.Load()-uint64(l1+44+1)) >= 1<<48 {
		panic(oob{})
	}
	u = int32(*(*uint8)(unsafe.Add(c, uint64(l1+44))))
	if guarded && uint64(l1+e) >= m.MaxMem || !guarded && uint64(l1+e)|(m.MemSize.Load()-uint64(l1+e+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(l1+e)))
	i = 56
	j = 65280
	k = 40
	l = 16711680
	n = 4278190080
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(c, uint64(a)+8)) = d<<(uint(i)%64) | d&j<<(uint(k)%64) | (d&l<<(uint(e)%64) | d&n<<(uint(g)%64)) | (int64(uint64(d)>>(uint(g)%64))&n | int64(uint64(d)>>(uint(e)%64))&l | (int64(uint64(d)>>(uint(k)%64))&j | int64(uint64(d)>>(uint(i)%64))))
	m.StepsLeft = b - 1
	v = Fn8917(m, l0, 1, 8, a+g, 6)
	c = m.M
	b = m.StepsLeft
	if v != 0 {
		goto a
	}
	f = base.I64_div_u_s(t, int64(1000000000))
	h = 8
	*(*int64)(unsafe.Add(c, uint64(a)+8)) = int64(uint64(f)>>(uint(h)%64))&117440512 | (f<<56 | f&65280<<40 | (f&16711680<<24 | f&4278190080<<(uint(h)%64)))
	m.StepsLeft = b - 1
	w = Fn8917(m, l0, 2, 8, a+h, 6)
	c = m.M
	b = m.StepsLeft
	if w != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(c, uint64(l1+40)))
	p = 16711935
	*(*int32)(unsafe.Add(c, uint64(a)+8)) = base.I32_rotr(o&p, int32(8)) | base.I32_rotr(o, int32(24))&p
	m.StepsLeft = b - 1
	x = Fn8916(m, l0, 3, 4, a+8)
	c = m.M
	b = m.StepsLeft
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint64(a)+8)) = 16777216
	q = 4
	m.StepsLeft = b - 1
	y = Fn8916(m, l0, q, q, a+8)
	c = m.M
	b = m.StepsLeft
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint64(a)+8)) = u << 24
	m.StepsLeft = b - 1
	z = Fn8916(m, l0, 5, 4, a+8)
	c = m.M
	b = m.StepsLeft
	if z != 0 {
		goto a
	}
	r = 0
b:
	m.G0 = a + 16
	m.StepsLeft = b
	return r
a:
	r = -1
	goto b
}
func Fn13855(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	if guarded && uint64(l1+136) >= m.MaxMem || !guarded && uint64(l1+136)|(m.MemSize.Load()-uint64(l1+136+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l1+136)))
	m.StepsLeft = a - 1
	Fn3483(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn13856(m *base.Module, l0 int64, l1 int64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var s, a, h, t, d, i, j, k, l, n, f, e, g int64
	var u, v, w, o, p, x, q, y, z, r int32
	s = m.G0
	a = s - 16
	m.G0 = a
	h = 24
	if guarded && uint64(l1+160) >= m.MaxMem || !guarded && uint64(l1+160)|(m.MemSize.Load()-uint64(l1+160+8)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(c, uint64(l1+160)))
	if !guarded && uint64(l1+172)|(m.MemSize.Load()-uint64(l1+172+1)) >= 1<<48 {
		panic(oob{})
	}
	u = int32(*(*uint8)(unsafe.Add(c, uint64(l1+172))))
	if guarded && uint64(l1+152) >= m.MaxMem || !guarded && uint64(l1+152)|(m.MemSize.Load()-uint64(l1+152+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(l1+152)))
	i = 56
	j = 65280
	k = 40
	l = 16711680
	n = 4278190080
	f = 8
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(c, uint64(a)+8)) = d<<(uint(i)%64) | d&j<<(uint(k)%64) | (d&l<<(uint(h)%64) | d&n<<(uint(f)%64)) | (int64(uint64(d)>>(uint(f)%64))&n | int64(uint64(d)>>(uint(h)%64))&l | (int64(uint64(d)>>(uint(k)%64))&j | int64(uint64(d)>>(uint(i)%64))))
	m.StepsLeft = b - 1
	v = Fn8917(m, l0, 1, 8, a+f, 6)
	c = m.M
	b = m.StepsLeft
	if v != 0 {
		goto a
	}
	e = base.I64_div_u_s(t, int64(1000000000))
	g = 8
	*(*int64)(unsafe.Add(c, uint64(a)+8)) = int64(uint64(e)>>(uint(g)%64))&117440512 | (e<<56 | e&65280<<40 | (e&16711680<<24 | e&4278190080<<(uint(g)%64)))
	m.StepsLeft = b - 1
	w = Fn8917(m, l0, 2, 8, a+g, 6)
	c = m.M
	b = m.StepsLeft
	if w != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(c, uint64(l1+168)))
	p = 16711935
	*(*int32)(unsafe.Add(c, uint64(a)+8)) = base.I32_rotr(o&p, int32(8)) | base.I32_rotr(o, int32(24))&p
	m.StepsLeft = b - 1
	x = Fn8916(m, l0, 3, 4, a+8)
	c = m.M
	b = m.StepsLeft
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint64(a)+8)) = 0
	q = 4
	m.StepsLeft = b - 1
	y = Fn8916(m, l0, q, q, a+8)
	c = m.M
	b = m.StepsLeft
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint64(a)+8)) = u << 24
	m.StepsLeft = b - 1
	z = Fn8916(m, l0, 5, 4, a+8)
	c = m.M
	b = m.StepsLeft
	if z != 0 {
		goto a
	}
	r = 0
b:
	m.G0 = a + 16
	m.StepsLeft = b
	return r
a:
	r = -1
	goto b
}
func Fn13858(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn13845(m, l2+136, l1, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn13859(m *base.Module, l0 int64, l1 int64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var s, a, h, t, d, i, j, k, l, n, f, e, g int64
	var u, v, w, o, p, x, q, y, z, r int32
	s = m.G0
	a = s - 16
	m.G0 = a
	h = 24
	if guarded && uint64(l1+160) >= m.MaxMem || !guarded && uint64(l1+160)|(m.MemSize.Load()-uint64(l1+160+8)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(c, uint64(l1+160)))
	if !guarded && uint64(l1+172)|(m.MemSize.Load()-uint64(l1+172+1)) >= 1<<48 {
		panic(oob{})
	}
	u = int32(*(*uint8)(unsafe.Add(c, uint64(l1+172))))
	if guarded && uint64(l1+152) >= m.MaxMem || !guarded && uint64(l1+152)|(m.MemSize.Load()-uint64(l1+152+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(l1+152)))
	i = 56
	j = 65280
	k = 40
	l = 16711680
	n = 4278190080
	f = 8
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(c, uint64(a)+8)) = d<<(uint(i)%64) | d&j<<(uint(k)%64) | (d&l<<(uint(h)%64) | d&n<<(uint(f)%64)) | (int64(uint64(d)>>(uint(f)%64))&n | int64(uint64(d)>>(uint(h)%64))&l | (int64(uint64(d)>>(uint(k)%64))&j | int64(uint64(d)>>(uint(i)%64))))
	m.StepsLeft = b - 1
	v = Fn8917(m, l0, 1, 8, a+f, 6)
	c = m.M
	b = m.StepsLeft
	if v != 0 {
		goto a
	}
	e = base.I64_div_u_s(t, int64(1000000000))
	g = 8
	*(*int64)(unsafe.Add(c, uint64(a)+8)) = int64(uint64(e)>>(uint(g)%64))&117440512 | (e<<56 | e&65280<<40 | (e&16711680<<24 | e&4278190080<<(uint(g)%64)))
	m.StepsLeft = b - 1
	w = Fn8917(m, l0, 2, 8, a+g, 6)
	c = m.M
	b = m.StepsLeft
	if w != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(c, uint64(l1+168)))
	p = 16711935
	*(*int32)(unsafe.Add(c, uint64(a)+8)) = base.I32_rotr(o&p, int32(8)) | base.I32_rotr(o, int32(24))&p
	m.StepsLeft = b - 1
	x = Fn8916(m, l0, 3, 4, a+8)
	c = m.M
	b = m.StepsLeft
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint64(a)+8)) = 16777216
	q = 4
	m.StepsLeft = b - 1
	y = Fn8916(m, l0, q, q, a+8)
	c = m.M
	b = m.StepsLeft
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint64(a)+8)) = u << 24
	m.StepsLeft = b - 1
	z = Fn8916(m, l0, 5, 4, a+8)
	c = m.M
	b = m.StepsLeft
	if z != 0 {
		goto a
	}
	r = 0
b:
	m.G0 = a + 16
	m.StepsLeft = b
	return r
a:
	r = -1
	goto b
}
func Fn13860(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, f int32
	var e, i, c, j, d int64
	_ = i
	if !guarded && m.MemSize.Load() < uint64(_consts[396]) {
		panic(oob{})
	}
	g = *(*int32)(unsafe.Add(a, _consts[397]))
	if 16 < uint32(g) {
		f = -12
	} else {
		m.StepsLeft = b - 1
		Fn1488(m, 12096960)
		a = m.M
		b = m.StepsLeft
		e = 2292728
		if !guarded && m.MemSize.Load() < uint64(_consts[398]) {
			panic(oob{})
		}
		h = int32(*(*uint8)(unsafe.Add(a, _consts[396])))
		if h == 0 {
			i = 2290568
			c = *(*int64)(unsafe.Add(a, _consts[399]))
			*(*int64)(unsafe.Add(a, _consts[400])) = c
			*(*int64)(unsafe.Add(a, _consts[401])) = 2290560
			if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
				panic(oob{})
			}
			*(*int64)(unsafe.Add(a, uint64(c))) = e
			*(*int64)(unsafe.Add(a, _consts[399])) = e
		} else {
			j = 2290560
			d = *(*int64)(unsafe.Add(a, _consts[402]))
			*(*int64)(unsafe.Add(a, _consts[400])) = j
			*(*int64)(unsafe.Add(a, _consts[401])) = d
			*(*int64)(unsafe.Add(a, _consts[402])) = e
			if guarded && uint64(d+8) >= m.MaxMem || !guarded && uint64(d+8)|(m.MemSize.Load()-uint64(d+8+8)) >= 1<<48 {
				panic(oob{})
			}
			*(*int64)(unsafe.Add(a, uint64(d+8))) = e
		}
		m.StepsLeft = b - 1
		Fn1491(m, 12096960)
		a = m.M
		b = m.StepsLeft
		f = 0
	}
	m.StepsLeft = b
	return f
}
func Fn13869(m *base.Module, l0 int64, l1 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, i, v, d, e, w, j, k, x, f, o, l, n, y, g int64
	var p, q, z, r, s, t, u int32
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, uint64(l0)))
	switch int32(1) {
	case 0:
		goto c
	default:
	case 6:
		goto e
	}
	if guarded && uint64(c+2272) >= m.MaxMem || !guarded && uint64(c+2272)|(m.MemSize.Load()-uint64(c+2272+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, uint64(c+2272)))
	if !guarded && m.MemSize.Load() < uint64(_consts[403]) {
		panic(oob{})
	}
	n = int64(*(*uint32)(unsafe.Add(a, _consts[404])))
	if guarded && uint64(l+n<<3) >= m.MaxMem || !guarded && uint64(l+n<<3)|(m.MemSize.Load()-uint64(l+n<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(a, uint64(l+n<<3)))
	m.StepsLeft = b - 1
	Fn1488(m, 12097456)
	a = m.M
	b = m.StepsLeft
	g = y + 8
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+4)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int32)(unsafe.Add(a, uint64(g)))
	if t == 0 {
		goto a
	}
	u = t - 1
	*(*int32)(unsafe.Add(a, uint64(g))) = u
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13207(m, c, 913440, 4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn14779(m, c)
	a = m.M
	b = m.StepsLeft
a:
	m.StepsLeft = b - 1
	Fn1491(m, 12097456)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
c:
	if guarded && uint64(c+2272) >= m.MaxMem || !guarded && uint64(c+2272)|(m.MemSize.Load()-uint64(c+2272+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(a, uint64(c+2272)))
	if !guarded && m.MemSize.Load() < uint64(_consts[403]) {
		panic(oob{})
	}
	k = int64(*(*uint32)(unsafe.Add(a, _consts[404])))
	if guarded && uint64(j+k<<3) >= m.MaxMem || !guarded && uint64(j+k<<3)|(m.MemSize.Load()-uint64(j+k<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, uint64(j+k<<3)))
	m.StepsLeft = b - 1
	Fn1488(m, 12097456)
	a = m.M
	b = m.StepsLeft
	f = x + 8
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+4)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int32)(unsafe.Add(a, uint64(f)))
	if r == 0 {
		goto d
	}
	s = r - 1
	*(*int32)(unsafe.Add(a, uint64(f))) = s
	if s != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn13207(m, c, 913440, 4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn14779(m, c)
	a = m.M
	b = m.StepsLeft
d:
	o = 12097456
	m.StepsLeft = b - 1
	Fn1491(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1488(m, o)
	a = m.M
	b = m.StepsLeft
	goto a
e:
	if guarded && uint64(c+2272) >= m.MaxMem || !guarded && uint64(c+2272)|(m.MemSize.Load()-uint64(c+2272+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(c+2272)))
	if !guarded && m.MemSize.Load() < uint64(_consts[403]) {
		panic(oob{})
	}
	i = int64(*(*uint32)(unsafe.Add(a, _consts[404])))
	if guarded && uint64(h+i<<3) >= m.MaxMem || !guarded && uint64(h+i<<3)|(m.MemSize.Load()-uint64(h+i<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, uint64(h+i<<3)))
	m.StepsLeft = b - 1
	Fn1488(m, 12097456)
	a = m.M
	b = m.StepsLeft
	if !guarded && m.MemSize.Load() < uint64(_consts[405]) {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(a, _consts[406]))
	if d == 0 {
		goto b
	}
	e = v + 16
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+4)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int32)(unsafe.Add(a, uint64(e)))
	if p == 0 {
		goto b
	}
	q = p - 1
	*(*int32)(unsafe.Add(a, uint64(e))) = q
	if q != 0 {
		goto b
	}
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, uint64(d)))
	if !guarded && uint64(d+8)|(m.MemSize.Load()-uint64(d+8+4)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int32)(unsafe.Add(a, uint64(d+8)))
	m.StepsLeft = b - 1
	Fn13207(m, c, w, z)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b - 1
	Fn1491(m, 12097456)
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn13872(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, b int32
	var d, h, g, e int64
	m.StepsLeft = a - 1
	Fn1488(m, 12096960)
	c = m.M
	a = m.StepsLeft
	if !guarded && m.MemSize.Load() < uint64(_consts[407]) {
		panic(oob{})
	}
	f = *(*int32)(unsafe.Add(c, _consts[408]))
	if !guarded && m.MemSize.Load() < uint64(_consts[409]) {
		panic(oob{})
	}
	b = *(*int32)(unsafe.Add(c, _consts[407]))
	if base.B2i32(uint32(f) < 3)&base.B2i32(uint32(b&255) <= 10) == 0 {
		goto b
	}
	d = base.I64_extend_i32_u(f)
	if guarded && uint64(base.I64_extend_i32_u(b&15)*24+d<<3+12101728) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(b&15)*24+d<<3+12101728)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(b&15)*24+d<<3+12101728+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(c, uint64(base.I64_extend_i32_u(b&15)*24+d<<3+12101728)))
	if h == 0 {
		e = d
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn427(m, 919960, 1838, g, g)
	c = m.M
	a = m.StepsLeft
c:
	m.StepsLeft = a - 1
	Fn1491(m, 12096960)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
a:
	if guarded && uint64(base.I64_extend_i32_s(b)*24+e<<3+12101728) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(b)*24+e<<3+12101728)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(b)*24+e<<3+12101728+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(c, uint64(base.I64_extend_i32_s(b)*24+e<<3+12101728))) = 933416
	goto c
b:
	e = base.I64_extend_i32_u(f)
	goto a
}
func Fn13890(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, f, g, u, v, l, n, w, x, y, o, d, h, p, z, A int64
	var B, q, C, D, r, s, i, e, j, t, E, k int64
	var F, G int32
	_, _ = w, A
	if guarded && uint64(l0+104) >= m.MaxMem || !guarded && uint64(l0+104)|(m.MemSize.Load()-uint64(l0+104+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l0+104)))
	if guarded && uint64(l0+96) >= m.MaxMem || !guarded && uint64(l0+96)|(m.MemSize.Load()-uint64(l0+96+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(a, uint64(l0+96)))
	if guarded && uint64(f+32) >= m.MaxMem || !guarded && uint64(f+32)|(m.MemSize.Load()-uint64(f+32+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(a, uint64(f+32)))
	if guarded && uint64(g+536) >= m.MaxMem || !guarded && uint64(g+536)|(m.MemSize.Load()-uint64(g+536+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(a, uint64(g+536)))
	if l2 != 0 {
		goto c
	}
d:
	l = 0
	if guarded && uint64(b+16) >= m.MaxMem || !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+1)) >= 1<<48 {
		panic(oob{})
	}
	n = int64(*(*uint8)(unsafe.Add(a, uint64(b+16))))
	if 2 < uint64(n) {
		k = l
		goto b
	}
	switch base.I32_wrap_i64(n) - 1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	F = 1
	*(*uint8)(unsafe.Add(a, uint64(b+16))) = uint8(F)
	w = 12102056
	if !guarded && m.MemSize.Load() < uint64(_consts[410]) {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, _consts[411]))
	m.StepsLeft = c - 1
	Fn1488(m, x)
	a = m.M
	c = m.StepsLeft
	y = *(*int64)(unsafe.Add(a, _consts[411]))
	o = y + 24
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b))) = o
	*(*int64)(unsafe.Add(a, uint64(b+8))) = o
a:
	k = b
b:
	m.StepsLeft = c
	return k
c:
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, uint64(l2)))
	*(*int64)(unsafe.Add(a, uint64(l2))) = v + 1
	goto d
f:
	e = b + 8
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(a, uint64(e)))
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(a, uint64(j)))
	*(*int64)(unsafe.Add(a, uint64(e))) = t
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	E = *(*int64)(unsafe.Add(a, uint64(b)))
	if t == E {
		k = l
		goto b
	}
	goto a
e:
	d = b + 8
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(d)))
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, uint64(h)))
	*(*int64)(unsafe.Add(a, uint64(d))) = p
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int64)(unsafe.Add(a, uint64(b)))
	if p != z {
		goto a
	}
	A = 12102056
	if !guarded && m.MemSize.Load() < uint64(_consts[410]) {
		panic(oob{})
	}
	B = *(*int64)(unsafe.Add(a, _consts[411]))
	m.StepsLeft = c - 1
	Fn1491(m, B)
	a = m.M
	c = m.StepsLeft
	q = u & 255 * 56
	C = *(*int64)(unsafe.Add(a, _consts[411]))
	m.StepsLeft = c - 1
	Fn1488(m, q+C)
	a = m.M
	c = m.StepsLeft
	D = *(*int64)(unsafe.Add(a, _consts[411]))
	r = D + q + 24
	*(*int64)(unsafe.Add(a, uint64(b))) = r
	*(*int64)(unsafe.Add(a, uint64(d))) = r
	s = b + 16
	i = int64(*(*uint8)(unsafe.Add(a, uint64(s))))
	if guarded && uint64(i+934850) >= m.MaxMem || !guarded && uint64(i+934850)|(m.MemSize.Load()-uint64(i+934850+1)) >= 1<<48 {
		panic(oob{})
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint64(i+934850))))
	*(*uint8)(unsafe.Add(a, uint64(s))) = uint8(G)
	goto a
}
func Fn13893(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, f, g, u, v, l, n, w, x, y, o, d, h, p, z, A int64
	var B, q, C, D, r, s, i, e, j, t, E, k int64
	var F, G int32
	_, _ = w, A
	if guarded && uint64(l0+104) >= m.MaxMem || !guarded && uint64(l0+104)|(m.MemSize.Load()-uint64(l0+104+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l0+104)))
	if guarded && uint64(l0+96) >= m.MaxMem || !guarded && uint64(l0+96)|(m.MemSize.Load()-uint64(l0+96+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(a, uint64(l0+96)))
	if guarded && uint64(f+32) >= m.MaxMem || !guarded && uint64(f+32)|(m.MemSize.Load()-uint64(f+32+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(a, uint64(f+32)))
	if guarded && uint64(g+536) >= m.MaxMem || !guarded && uint64(g+536)|(m.MemSize.Load()-uint64(g+536+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(a, uint64(g+536)))
	if l2 != 0 {
		goto c
	}
d:
	l = 0
	if guarded && uint64(b+16) >= m.MaxMem || !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+1)) >= 1<<48 {
		panic(oob{})
	}
	n = int64(*(*uint8)(unsafe.Add(a, uint64(b+16))))
	if 2 < uint64(n) {
		k = l
		goto b
	}
	switch base.I32_wrap_i64(n) - 1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	F = 1
	*(*uint8)(unsafe.Add(a, uint64(b+16))) = uint8(F)
	w = 12102056
	if !guarded && m.MemSize.Load() < uint64(_consts[410]) {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, _consts[411]))
	m.StepsLeft = c - 1
	Fn1488(m, x)
	a = m.M
	c = m.StepsLeft
	y = *(*int64)(unsafe.Add(a, _consts[411]))
	o = y + 40
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b))) = o
	*(*int64)(unsafe.Add(a, uint64(b+8))) = o
a:
	k = b
b:
	m.StepsLeft = c
	return k
c:
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, uint64(l2)))
	*(*int64)(unsafe.Add(a, uint64(l2))) = v + 1
	goto d
f:
	e = b + 8
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(a, uint64(e)))
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(a, uint64(j)))
	*(*int64)(unsafe.Add(a, uint64(e))) = t
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	E = *(*int64)(unsafe.Add(a, uint64(b)))
	if t == E {
		k = l
		goto b
	}
	goto a
e:
	d = b + 8
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(d)))
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, uint64(h)))
	*(*int64)(unsafe.Add(a, uint64(d))) = p
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int64)(unsafe.Add(a, uint64(b)))
	if p != z {
		goto a
	}
	A = 12102056
	if !guarded && m.MemSize.Load() < uint64(_consts[410]) {
		panic(oob{})
	}
	B = *(*int64)(unsafe.Add(a, _consts[411]))
	m.StepsLeft = c - 1
	Fn1491(m, B)
	a = m.M
	c = m.StepsLeft
	q = u & 255 * 56
	C = *(*int64)(unsafe.Add(a, _consts[411]))
	m.StepsLeft = c - 1
	Fn1488(m, q+C)
	a = m.M
	c = m.StepsLeft
	D = *(*int64)(unsafe.Add(a, _consts[411]))
	r = D + q + 40
	*(*int64)(unsafe.Add(a, uint64(b))) = r
	*(*int64)(unsafe.Add(a, uint64(d))) = r
	s = b + 16
	i = int64(*(*uint8)(unsafe.Add(a, uint64(s))))
	if guarded && uint64(i+934850) >= m.MaxMem || !guarded && uint64(i+934850)|(m.MemSize.Load()-uint64(i+934850+1)) >= 1<<48 {
		panic(oob{})
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint64(i+934850))))
	*(*uint8)(unsafe.Add(a, uint64(s))) = uint8(G)
	goto a
}
func Fn13896(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var a, g, k, h, l, n, o, i, e, f, d, j int64
	_ = l
	if guarded {
		if uint64(_consts[412]) >= m.MaxMem {
			panic(oob{})
		}
	}
	a = 2293280
	g = base.I64_extend_i32_u(int32(8))
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if !guarded && uint64(a+110)|(m.MemSize.Load()-uint64(a+110+1)) >= 1<<48 {
			panic(oob{})
		}
		k = int64(*(*uint8)(unsafe.Add(c, uint64(a+110))))
		h = k * 56
		l = 12102056
		if !guarded && m.MemSize.Load() < uint64(_consts[410]) {
			panic(oob{})
		}
		n = *(*int64)(unsafe.Add(c, _consts[411]))
		m.StepsLeft = b - 1
		Fn1488(m, h+n)
		c = m.M
		b = m.StepsLeft
		o = *(*int64)(unsafe.Add(c, _consts[411]))
		i = o + h
		e = i + 24
		if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
			panic(oob{})
		}
		f = *(*int64)(unsafe.Add(c, uint64(e)))
		d = 8
		if guarded && uint64(f+d) >= m.MaxMem || !guarded && uint64(f+d)|(m.MemSize.Load()-uint64(f+d+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(c, uint64(f+d))) = a
		if guarded && uint64(a+d) >= m.MaxMem || !guarded && uint64(a+d)|(m.MemSize.Load()-uint64(a+d+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(c, uint64(a+d))) = e
		if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(c, uint64(a))) = f
		*(*int64)(unsafe.Add(c, uint64(e))) = a
		m.StepsLeft = b - 1
		Fn1491(m, i)
		c = m.M
		b = m.StepsLeft
		j = g - 1
		if j != 0 {
			a = a + 112
			g = j
			continue
		}
		break
		break
	}
	m.StepsLeft = b
	return 0
}
func Fn13907(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var a, g, k, h, l, n, o, i, e, f, d, j int64
	_ = l
	if guarded {
		if uint64(_consts[413]) >= m.MaxMem {
			panic(oob{})
		}
	}
	a = 2294400
	g = base.I64_extend_i32_u(int32(6))
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if !guarded && uint64(a+110)|(m.MemSize.Load()-uint64(a+110+1)) >= 1<<48 {
			panic(oob{})
		}
		k = int64(*(*uint8)(unsafe.Add(c, uint64(a+110))))
		h = k * 56
		l = 12102056
		if !guarded && m.MemSize.Load() < uint64(_consts[410]) {
			panic(oob{})
		}
		n = *(*int64)(unsafe.Add(c, _consts[411]))
		m.StepsLeft = b - 1
		Fn1488(m, h+n)
		c = m.M
		b = m.StepsLeft
		o = *(*int64)(unsafe.Add(c, _consts[411]))
		i = o + h
		e = i + 40
		if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
			panic(oob{})
		}
		f = *(*int64)(unsafe.Add(c, uint64(e)))
		d = 8
		if guarded && uint64(f+d) >= m.MaxMem || !guarded && uint64(f+d)|(m.MemSize.Load()-uint64(f+d+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(c, uint64(f+d))) = a
		if guarded && uint64(a+d) >= m.MaxMem || !guarded && uint64(a+d)|(m.MemSize.Load()-uint64(a+d+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(c, uint64(a+d))) = e
		if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(c, uint64(a))) = f
		*(*int64)(unsafe.Add(c, uint64(e))) = a
		m.StepsLeft = b - 1
		Fn1491(m, i)
		c = m.M
		b = m.StepsLeft
		j = g - 1
		if j != 0 {
			a = a + 112
			g = j
			continue
		}
		break
		break
	}
	m.StepsLeft = b
	return 0
}
func Fn13917(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var a, g, k, h, l, n, o, i, e, f, d, j int64
	_ = l
	if guarded {
		if uint64(_consts[414]) >= m.MaxMem {
			panic(oob{})
		}
	}
	a = 2295104
	g = base.I64_extend_i32_u(int32(1))
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if !guarded && uint64(a+110)|(m.MemSize.Load()-uint64(a+110+1)) >= 1<<48 {
			panic(oob{})
		}
		k = int64(*(*uint8)(unsafe.Add(c, uint64(a+110))))
		h = k * 56
		l = 12102056
		if !guarded && m.MemSize.Load() < uint64(_consts[410]) {
			panic(oob{})
		}
		n = *(*int64)(unsafe.Add(c, _consts[411]))
		m.StepsLeft = b - 1
		Fn1488(m, h+n)
		c = m.M
		b = m.StepsLeft
		o = *(*int64)(unsafe.Add(c, _consts[411]))
		i = o + h
		e = i + 40
		if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
			panic(oob{})
		}
		f = *(*int64)(unsafe.Add(c, uint64(e)))
		d = 8
		if guarded && uint64(f+d) >= m.MaxMem || !guarded && uint64(f+d)|(m.MemSize.Load()-uint64(f+d+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(c, uint64(f+d))) = a
		if guarded && uint64(a+d) >= m.MaxMem || !guarded && uint64(a+d)|(m.MemSize.Load()-uint64(a+d+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(c, uint64(a+d))) = e
		if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(c, uint64(a))) = f
		*(*int64)(unsafe.Add(c, uint64(e))) = a
		m.StepsLeft = b - 1
		Fn1491(m, i)
		c = m.M
		b = m.StepsLeft
		j = g - 1
		if j != 0 {
			a = a + 112
			g = j
			continue
		}
		break
		break
	}
	m.StepsLeft = b
	return 0
}
func Fn13924(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var a, g, k, h, l, n, o, i, e, f, d, j int64
	_ = l
	if guarded {
		if uint64(_consts[415]) >= m.MaxMem {
			panic(oob{})
		}
	}
	a = 2295456
	g = base.I64_extend_i32_u(int32(2))
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if !guarded && uint64(a+110)|(m.MemSize.Load()-uint64(a+110+1)) >= 1<<48 {
			panic(oob{})
		}
		k = int64(*(*uint8)(unsafe.Add(c, uint64(a+110))))
		h = k * 56
		l = 12102056
		if !guarded && m.MemSize.Load() < uint64(_consts[410]) {
			panic(oob{})
		}
		n = *(*int64)(unsafe.Add(c, _consts[411]))
		m.StepsLeft = b - 1
		Fn1488(m, h+n)
		c = m.M
		b = m.StepsLeft
		o = *(*int64)(unsafe.Add(c, _consts[411]))
		i = o + h
		e = i + 24
		if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
			panic(oob{})
		}
		f = *(*int64)(unsafe.Add(c, uint64(e)))
		d = 8
		if guarded && uint64(f+d) >= m.MaxMem || !guarded && uint64(f+d)|(m.MemSize.Load()-uint64(f+d+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(c, uint64(f+d))) = a
		if guarded && uint64(a+d) >= m.MaxMem || !guarded && uint64(a+d)|(m.MemSize.Load()-uint64(a+d+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(c, uint64(a+d))) = e
		if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(c, uint64(a))) = f
		*(*int64)(unsafe.Add(c, uint64(e))) = a
		m.StepsLeft = b - 1
		Fn1491(m, i)
		c = m.M
		b = m.StepsLeft
		j = g - 1
		if j != 0 {
			a = a + 112
			g = j
			continue
		}
		break
		break
	}
	m.StepsLeft = b
	return 0
}
func Fn13929(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, f, i, j, k, g, c, d int64
	_ = i
	e = 2295744
	if !guarded && m.MemSize.Load() < uint64(_consts[416]) {
		panic(oob{})
	}
	h = int64(*(*uint8)(unsafe.Add(a, _consts[417])))
	f = h * 56
	i = 12102056
	if !guarded && m.MemSize.Load() < uint64(_consts[410]) {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(a, _consts[411]))
	m.StepsLeft = b - 1
	Fn1488(m, f+j)
	a = m.M
	b = m.StepsLeft
	k = *(*int64)(unsafe.Add(a, _consts[411]))
	g = k + f
	c = g + 24
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(a, uint64(c)))
	if guarded && uint64(d+8) >= m.MaxMem || !guarded && uint64(d+8)|(m.MemSize.Load()-uint64(d+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+8))) = e
	*(*int64)(unsafe.Add(a, _consts[418])) = c
	*(*int64)(unsafe.Add(a, _consts[419])) = d
	*(*int64)(unsafe.Add(a, uint64(c))) = e
	m.StepsLeft = b - 1
	Fn1491(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
}
func Fn13930(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var a, g, k, h, l, n, o, i, e, f, d, j int64
	_ = l
	if guarded {
		if uint64(_consts[420]) >= m.MaxMem {
			panic(oob{})
		}
	}
	a = 2295856
	g = base.I64_extend_i32_u(int32(3))
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if !guarded && uint64(a+110)|(m.MemSize.Load()-uint64(a+110+1)) >= 1<<48 {
			panic(oob{})
		}
		k = int64(*(*uint8)(unsafe.Add(c, uint64(a+110))))
		h = k * 56
		l = 12102056
		if !guarded && m.MemSize.Load() < uint64(_consts[410]) {
			panic(oob{})
		}
		n = *(*int64)(unsafe.Add(c, _consts[411]))
		m.StepsLeft = b - 1
		Fn1488(m, h+n)
		c = m.M
		b = m.StepsLeft
		o = *(*int64)(unsafe.Add(c, _consts[411]))
		i = o + h
		e = i + 24
		if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
			panic(oob{})
		}
		f = *(*int64)(unsafe.Add(c, uint64(e)))
		d = 8
		if guarded && uint64(f+d) >= m.MaxMem || !guarded && uint64(f+d)|(m.MemSize.Load()-uint64(f+d+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(c, uint64(f+d))) = a
		if guarded && uint64(a+d) >= m.MaxMem || !guarded && uint64(a+d)|(m.MemSize.Load()-uint64(a+d+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(c, uint64(a+d))) = e
		if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(c, uint64(a))) = f
		*(*int64)(unsafe.Add(c, uint64(e))) = a
		m.StepsLeft = b - 1
		Fn1491(m, i)
		c = m.M
		b = m.StepsLeft
		j = g - 1
		if j != 0 {
			a = a + 112
			g = j
			continue
		}
		break
		break
	}
	m.StepsLeft = b
	return 0
}
func Fn13935(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, f, i, j, k, g, c, d int64
	_ = i
	e = 2296224
	if !guarded && m.MemSize.Load() < uint64(_consts[421]) {
		panic(oob{})
	}
	h = int64(*(*uint8)(unsafe.Add(a, _consts[422])))
	f = h * 56
	i = 12102056
	if !guarded && m.MemSize.Load() < uint64(_consts[410]) {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(a, _consts[411]))
	m.StepsLeft = b - 1
	Fn1488(m, f+j)
	a = m.M
	b = m.StepsLeft
	k = *(*int64)(unsafe.Add(a, _consts[411]))
	g = k + f
	c = g + 24
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(a, uint64(c)))
	if guarded && uint64(d+8) >= m.MaxMem || !guarded && uint64(d+8)|(m.MemSize.Load()-uint64(d+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+8))) = e
	*(*int64)(unsafe.Add(a, _consts[423])) = c
	*(*int64)(unsafe.Add(a, _consts[424])) = d
	*(*int64)(unsafe.Add(a, uint64(c))) = e
	m.StepsLeft = b - 1
	Fn1491(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
}
func Fn13939(m *base.Module, l0 int64) {
	var a int32
	_ = a
	if guarded && uint64(l0+1772) >= m.MaxMem || !guarded && uint64(l0+1772)|(m.MemSize.Load()-uint64(l0+1772+4)) >= 1<<48 {
		panic(oob{})
	}
	a = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(m.M, uint64(l0+1772))), base.Ui32(int32(1))))
	return
}
func Fn14076(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn14077(m, l0, l1, 2, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn14085(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn14086(m, l0-128)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn14089(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+4) >= m.MaxMem || !guarded && uint64(l0+4)|(m.MemSize.Load()-uint64(l0+4+4)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, uint64(l0+4)))
	return base.B2i32(a == 0)
}
func Fn14100(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn14101(m, l0, l1, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn14128(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn14117(m, l0, l1, l2, l0+1384)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn14149(m *base.Module, l0 int32, l1 int32) int32 {
	return base.B2i32(l0 == 6) & base.B2i32(l1 == 35)
}
func Fn14300(m *base.Module, l0 int64, l1 int64, l2 int32) int32 {
	var a int32
	if uint32(l2) < 16 {
		a = -22
	} else {
		a = 0
	}
	return a
}
func Fn14315(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var b, c, g, i, d int64
	var h, j, k, f int32
	_ = i
	b = 2299208
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = -2
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(e, uint64(b)))
	if c == 2299208 {
		f = h
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn16397(m, c-24, 941237)
	e = m.M
	a = m.StepsLeft
	if j != 0 {
		b = c
		goto b
	}
	g = c - 120
	if g == 0 {
		f = h
		goto a
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[425]) {
		panic(oob{})
	}
	i = int64(base.AtomicRmwXchgU64((*uint64)(unsafe.Add(e, _consts[426])), base.Ui64(g)))
	d = c + 20
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+4)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int32)(unsafe.Add(e, uint64(d)))
	*(*int32)(unsafe.Add(e, uint64(d))) = k | 1
	f = 0
a:
	m.StepsLeft = a
	return f
}
func Fn14332(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int64
	var d int32
	b = l0 - 40
	m.StepsLeft = a - 1
	c = Fn3514(m, b)
	a = m.StepsLeft
	d = base.B2i32(c == 0)
	if d|d == 0 {
		base.MemoryFill64(m, b, int32(0), c)
	} else {
	}
	m.StepsLeft = a - 1
	Fn3483(m, b)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn14358(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	_ = b
	m.StepsLeft = a - 1
	b = Fn14046(m, l0, 0)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn12031(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn14361(m *base.Module, l0 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, u, q, n, r, i, c, e, f, g, s, h, o, j, k int64
	var v, t, l, w int64
	var x, y, z int32
	p = 0
	d = l0 + 272
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	u = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(d))), base.Ui64(p), base.Ui64(int64(1))))
	if u != p {
		goto b
	}
c:
	if !guarded && uint64(l0+360)|(m.MemSize.Load()-uint64(l0+360+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, uint64(l0+360)))
	r = l0 + 352
	if n == r {
		goto a
	}
	if n == 0 {
		goto a
	}
	i = l0 + 368
	c = n
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+4)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int32)(unsafe.Add(a, uint64(i)))
	*(*int32)(unsafe.Add(a, uint64(i))) = y - 1
	e = 8
	f = c + e
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(a, uint64(f)))
	s = 0
	*(*int64)(unsafe.Add(a, uint64(f))) = s
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(c)))
	*(*int64)(unsafe.Add(a, uint64(c))) = s
	if guarded && uint64(h+e) >= m.MaxMem || !guarded && uint64(h+e)|(m.MemSize.Load()-uint64(h+e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+e))) = g
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g))) = h
	m.StepsLeft = b - 1
	Fn12057(m, c)
	a = m.M
	b = m.StepsLeft
	o = *(*int64)(unsafe.Add(a, uint64(l0+360)))
	if o == r {
		goto a
	}
	if o != 0 {
		c = o
		goto d
	}
a:
	j = l0 + 784
	if !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+4)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int32)(unsafe.Add(a, uint64(j)))
	*(*int32)(unsafe.Add(a, uint64(j))) = z & -2
	k = l0 + 792
	if !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, uint64(k)))
	m.StepsLeft = b - 1
	Fn3483(m, v)
	a = m.M
	b = m.StepsLeft
	t = 0
	*(*int64)(unsafe.Add(a, uint64(k))) = t
	l = l0 + 808
	if !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, uint64(l)))
	m.StepsLeft = b - 1
	Fn12418(m, w)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(l))) = t
	m.StepsLeft = b - 1
	Fn11975(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
b:
	q = l0 + 276
	m.StepsLeft = b - 1
	Fn1535(m, q)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint64(d)))
	if x != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint64(l0+272))) = 1
	m.StepsLeft = b - 1
	Fn1537(m, q)
	a = m.M
	b = m.StepsLeft
	goto c
e:
	m.StepsLeft = b - 1
	Fn12025(m, l0)
	a = m.M
	b = m.StepsLeft
	goto f
}
func Fn14402(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn12031(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn14424(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	b := m.M
	var a int32
	a = 1
	if guarded && uint64(l2+60) >= m.MaxMem || !guarded && uint64(l2+60)|(m.MemSize.Load()-uint64(l2+60+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(b, uint64(l2+60))) = uint16(a)
	return 0
}
func Fn14432(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.M
	var b, c int32
	if guarded && uint64(l0+328) >= m.MaxMem || !guarded && uint64(l0+328)|(m.MemSize.Load()-uint64(l0+328+4)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int32)(unsafe.Add(a, uint64(l0+328)))
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+4)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int32)(unsafe.Add(a, uint64(l1)))
	return base.B2i32(b == c)
}
func Fn14437(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, uint64(l0)))
	return base.B2i32(a&240 == 224)
}
func Fn14443(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn12435(m, l0, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn14488(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn965(m, 12109216, l0, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn14509(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn14510(m, l0, l1, 20)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn14513(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn14510(m, l0, l1, 58)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn14573(m *base.Module, l0 int64, l1 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, i, u, v, w, j, x, k, y, z, l, n, o, A, B, f int32
	var C, e, g, p, q, r, d, s, b, D, t, E int64
	h = 0
	C = m.G0
	e = C - 16
	m.G0 = e
	if guarded && uint64(l0+48) >= m.MaxMem || !guarded && uint64(l0+48)|(m.MemSize.Load()-uint64(l0+48+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+4)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int32)(unsafe.Add(a, uint64(l1)))
	m.StepsLeft = c - 1
	u = Fn1486(m, 12092552)
	a = m.M
	c = m.StepsLeft
	if u != 0 {
		goto b
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[427]) {
		panic(oob{})
	}
	v = int32(*(*uint8)(unsafe.Add(a, _consts[428])))
	if v != 0 {
		goto b
	}
	w = 1
	*(*uint8)(unsafe.Add(a, _consts[428])) = uint8(w)
	p = 948528
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e))) = p
	j = 2361
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e)+8)) = j
	m.StepsLeft = c - 1
	Fn427(m, p, j, 948544, e)
	a = m.M
	c = m.StepsLeft
b:
	if i&240 != 224 {
		goto e
	}
	m.StepsLeft = c - 1
	q = Fn14575(m, g, l1)
	a = m.M
	c = m.StepsLeft
	if q == 0 {
		goto f
	}
	if !guarded && uint64(l0+776)|(m.MemSize.Load()-uint64(l0+776+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(a, uint64(l0+776)))
	if r != 0 {
		goto g
	}
	n = h
h:
	o = -105
	if guarded && uint64(g+1700) >= m.MaxMem || !guarded && uint64(g+1700)|(m.MemSize.Load()-uint64(g+1700+4)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int32)(unsafe.Add(a, uint64(g+1700)))
	if A <= n {
		f = o
		goto a
	}
	m.StepsLeft = c - 1
	b = Fn11999(m, l0, 48)
	a = m.M
	c = m.StepsLeft
	if b == 0 {
		f = o
		goto a
	}
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+12)) >= 1<<48 {
		panic(oob{})
	}
	B = *(*int32)(unsafe.Add(a, uint64(l1)+8))
	if guarded && uint64(b+16) >= m.MaxMem || !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+16))) = B
	D = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(b+8) >= m.MaxMem || !guarded && uint64(b+8)|(m.MemSize.Load()-uint64(b+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+8))) = D
	t = l0 + 776
	E = *(*int64)(unsafe.Add(a, uint64(t)))
	if !guarded && uint64(b+20)|(m.MemSize.Load()-uint64(b+20+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+20))) = h
	if !guarded && uint64(b+24)|(m.MemSize.Load()-uint64(b+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+24))) = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b))) = E
	*(*int64)(unsafe.Add(a, uint64(t))) = b
	m.StepsLeft = c - 1
	Fn14556(m, q, i, h)
	a = m.M
	c = m.StepsLeft
	f = 0
a:
	m.G0 = e + 16
	m.StepsLeft = c
	return f
e:
	f = -22
	goto a
f:
	f = -19
	goto a
g:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+4)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int32)(unsafe.Add(a, uint64(l1+8)))
	d = r
	k = h
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if guarded && uint64(d+8) >= m.MaxMem || !guarded && uint64(d+8)|(m.MemSize.Load()-uint64(d+8+4)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int32)(unsafe.Add(a, uint64(d+8)))
	if y != i {
		goto c
	}
	if !guarded && uint64(d+16)|(m.MemSize.Load()-uint64(d+16+4)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int32)(unsafe.Add(a, uint64(d+16)))
	if z != x {
		goto c
	}
	f = -98
	goto a
d:
	n = l
	goto h
c:
	l = k + 1
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(a, uint64(d)))
	if s != 0 {
		d = s
		k = l
		goto i
	}
	goto d
	goto d
}
func Fn14576(m *base.Module, l0 int64, l1 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, j, h, v, w, x, k, y, l, z, A, n, o, p, B, C int32
	var f int32
	var D, e, g, q, r, s, d, t, b, E, u, F int64
	i = 1
	j = 0
	D = m.G0
	e = D - 16
	m.G0 = e
	if guarded && uint64(l0+48) >= m.MaxMem || !guarded && uint64(l0+48)|(m.MemSize.Load()-uint64(l0+48+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+4)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int32)(unsafe.Add(a, uint64(l1)))
	m.StepsLeft = c - 1
	v = Fn1486(m, 12092552)
	a = m.M
	c = m.StepsLeft
	if v != 0 {
		goto b
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[427]) {
		panic(oob{})
	}
	w = int32(*(*uint8)(unsafe.Add(a, _consts[428])))
	if w != 0 {
		goto b
	}
	x = 1
	*(*uint8)(unsafe.Add(a, _consts[428])) = uint8(x)
	q = 948528
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e))) = q
	k = 2361
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e)+8)) = k
	m.StepsLeft = c - 1
	Fn427(m, q, k, 948544, e)
	a = m.M
	c = m.StepsLeft
b:
	if h&240 != 224 {
		goto e
	}
	m.StepsLeft = c - 1
	r = Fn14575(m, g, l1)
	a = m.M
	c = m.StepsLeft
	if r == 0 {
		goto f
	}
	if !guarded && uint64(l0+776)|(m.MemSize.Load()-uint64(l0+776+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(a, uint64(l0+776)))
	if s != 0 {
		goto g
	}
	o = j
h:
	p = -105
	if guarded && uint64(g+1700) >= m.MaxMem || !guarded && uint64(g+1700)|(m.MemSize.Load()-uint64(g+1700+4)) >= 1<<48 {
		panic(oob{})
	}
	B = *(*int32)(unsafe.Add(a, uint64(g+1700)))
	if B <= o {
		f = p
		goto a
	}
	m.StepsLeft = c - 1
	b = Fn11999(m, l0, 48)
	a = m.M
	c = m.StepsLeft
	if b == 0 {
		f = p
		goto a
	}
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+12)) >= 1<<48 {
		panic(oob{})
	}
	C = *(*int32)(unsafe.Add(a, uint64(l1)+8))
	if guarded && uint64(b+16) >= m.MaxMem || !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+16))) = C
	E = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(b+8) >= m.MaxMem || !guarded && uint64(b+8)|(m.MemSize.Load()-uint64(b+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+8))) = E
	u = l0 + 776
	F = *(*int64)(unsafe.Add(a, uint64(u)))
	if !guarded && uint64(b+20)|(m.MemSize.Load()-uint64(b+20+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+20))) = i
	if !guarded && uint64(b+24)|(m.MemSize.Load()-uint64(b+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+24))) = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b))) = F
	*(*int64)(unsafe.Add(a, uint64(u))) = b
	m.StepsLeft = c - 1
	Fn14556(m, r, h, i)
	a = m.M
	c = m.StepsLeft
	f = 0
a:
	m.G0 = e + 16
	m.StepsLeft = c
	return f
e:
	f = -22
	goto a
f:
	f = -19
	goto a
g:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+4)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int32)(unsafe.Add(a, uint64(l1+8)))
	d = s
	l = j
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if guarded && uint64(d+8) >= m.MaxMem || !guarded && uint64(d+8)|(m.MemSize.Load()-uint64(d+8+4)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int32)(unsafe.Add(a, uint64(d+8)))
	if z != h {
		goto c
	}
	if !guarded && uint64(d+16)|(m.MemSize.Load()-uint64(d+16+4)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int32)(unsafe.Add(a, uint64(d+16)))
	if A != y {
		goto c
	}
	f = -98
	goto a
d:
	o = n
	goto h
c:
	n = l + 1
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(a, uint64(d)))
	if t != 0 {
		d = t
		l = n
		goto i
	}
	goto d
	goto d
}
func Fn14615(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, d, t, u, f, n, c, i, o, g, p, e, q, v, r, j int64
	var k, l, s, h int64
	var y, z, A, w, B, C int32
	_, _ = B, C
	x = m.G0
	d = x - 16
	m.G0 = d
	m.StepsLeft = a - 1
	y = Fn1486(m, 12092552)
	b = m.M
	a = m.StepsLeft
	if y != 0 {
	} else {
		if !guarded && m.MemSize.Load() < uint64(_consts[429]) {
			panic(oob{})
		}
		z = int32(*(*uint8)(unsafe.Add(b, _consts[430])))
		if z != 0 {
		} else {
			A = 1
			*(*uint8)(unsafe.Add(b, _consts[430])) = uint8(A)
			t = 950096
			if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
				panic(oob{})
			}
			*(*int64)(unsafe.Add(b, uint64(d))) = t
			w = 154
			if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+12)) >= 1<<48 {
				panic(oob{})
			}
			*(*int32)(unsafe.Add(b, uint64(d)+8)) = w
			m.StepsLeft = a - 1
			Fn427(m, t, w, 950122, d)
			b = m.M
			a = m.StepsLeft
		}
	}
	u = 0
	if guarded && uint64(l0+1352) >= m.MaxMem || !guarded && uint64(l0+1352)|(m.MemSize.Load()-uint64(l0+1352+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(l0+1352))) = u
	if !guarded && uint64(l0+1360)|(m.MemSize.Load()-uint64(l0+1360+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(l0+1360))) = u
	f = 255
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if !guarded && uint64(l0+1384)|(m.MemSize.Load()-uint64(l0+1384+8)) >= 1<<48 {
			panic(oob{})
		}
		n = *(*int64)(unsafe.Add(b, uint64(l0+1384)))
		if guarded && uint64(n+f<<3) >= m.MaxMem || !guarded && uint64(n+f<<3)|(m.MemSize.Load()-uint64(n+f<<3+8)) >= 1<<48 {
			panic(oob{})
		}
		c = *(*int64)(unsafe.Add(b, uint64(n+f<<3)))
		if c != 0 {
			if guarded && uint64(c+8) >= m.MaxMem || !guarded && uint64(c+8)|(m.MemSize.Load()-uint64(c+8+8)) >= 1<<48 {
				panic(oob{})
			}
			i = *(*int64)(unsafe.Add(b, uint64(c+8)))
			if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
				panic(oob{})
			}
			o = *(*int64)(unsafe.Add(b, uint64(c)))
			if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
				panic(oob{})
			}
			*(*int64)(unsafe.Add(b, uint64(i))) = o
			if o != 0 {
				p = c
				q = o
				r = i
				g = p
				e = q
				v = r
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					j = 8
					k = e + j
					if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+8)) >= 1<<48 {
						panic(oob{})
					}
					*(*int64)(unsafe.Add(b, uint64(k))) = v
					if guarded && uint64(g+j) >= m.MaxMem || !guarded && uint64(g+j)|(m.MemSize.Load()-uint64(g+j+8)) >= 1<<48 {
						panic(oob{})
					}
					*(*int64)(unsafe.Add(b, uint64(g+j))) = 290
					m.StepsLeft = a - 1
					B = Fn14650(m, l0, g, 1)
					b = m.M
					a = m.StepsLeft
					m.StepsLeft = a - 1
					Fn14652(m, g)
					b = m.M
					a = m.StepsLeft
					l = *(*int64)(unsafe.Add(b, uint64(k)))
					if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
						panic(oob{})
					}
					s = *(*int64)(unsafe.Add(b, uint64(e)))
					if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+8)) >= 1<<48 {
						panic(oob{})
					}
					*(*int64)(unsafe.Add(b, uint64(l))) = s
					if s != 0 {
						p = e
						q = s
						r = l
						g = p
						e = q
						v = r
						continue
					}
					break
					break
				}
				h = e
			} else {
				h = c
			}
			if guarded && uint64(h+8) >= m.MaxMem || !guarded && uint64(h+8)|(m.MemSize.Load()-uint64(h+8+8)) >= 1<<48 {
				panic(oob{})
			}
			*(*int64)(unsafe.Add(b, uint64(h+8))) = 290
			m.StepsLeft = a - 1
			C = Fn14650(m, l0, h, 1)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn14652(m, h)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		if f != 0 {
			f = f - 1
			continue
		}
		break
		break
	}
	m.G0 = d + 16
	m.StepsLeft = a
	return
}
func Fn14637(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	if guarded && uint64(l0+1400) >= m.MaxMem || !guarded && uint64(l0+1400)|(m.MemSize.Load()-uint64(l0+1400+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l0+1400)))
	m.StepsLeft = a - 1
	Fn3483(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn14652(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn1759(m, l0+24, 7563)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn14691(m *base.Module) int32 {
	var a, c int64
	var b int32
	a = 0
	if guarded && uint64(base.I64_extend_i32_u(int32(47))<<3+12104400) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(int32(47))<<3+12104400)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(int32(47))<<3+12104400+8)) >= 1<<48 {
		panic(oob{})
	}
	c = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(m.M, uint64(base.I64_extend_i32_u(int32(47))<<3+12104400))), base.Ui64(a), base.Ui64(int64(953712))))
	if c != a {
		b = -1
	} else {
		b = 0
	}
	return b
}
func Fn14717(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	b = 1
	m.StepsLeft = a - 1
	Fn14712(m, l0-16, b, b)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn14749(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	if guarded && uint64(l0+1344) >= m.MaxMem || !guarded && uint64(l0+1344)|(m.MemSize.Load()-uint64(l0+1344+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l0+1344)))
	m.StepsLeft = a - 1
	Fn13006(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn14757(m *base.Module, l0 int64) int64 {
	return 40
}
func Fn14758(m *base.Module, l0 int64) {
	b := m.M
	var a int64
	var c int32
	_ = c
	if guarded && uint64(l0+160) >= m.MaxMem || !guarded && uint64(l0+160)|(m.MemSize.Load()-uint64(l0+160+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+160)))
	if guarded && uint64(a+1772) >= m.MaxMem || !guarded && uint64(a+1772)|(m.MemSize.Load()-uint64(a+1772+4)) >= 1<<48 {
		panic(oob{})
	}
	c = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(b, uint64(a+1772))), base.Ui32(int32(1))))
	return
}
func Fn14759(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+1376) >= m.MaxMem || !guarded && uint64(l0+1376)|(m.MemSize.Load()-uint64(l0+1376+1)) >= 1<<48 {
		panic(oob{})
	}
	a = int32(*(*uint8)(unsafe.Add(b, uint64(l0+1376))))
	return (a ^ -1) & 1
}
func Fn14794(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn14795(m, l0, 56)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn14799(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn14795(m, l0, 60)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn14815(m *base.Module, l0 int32, l1 int32) int32 {
	return base.B2i32(l0 == 1) & base.B2i32(l1 == 77)
}
func Fn14874(m *base.Module) int32 {
	e := m.M
	var a, b, f int64
	var c, d int32
	if !guarded && m.MemSize.Load() < uint64(_consts[431]) {
		panic(oob{})
	}
	a = int64(*(*uint8)(unsafe.Add(e, _consts[432])))
	if uint64(a) <= 45 {
		b = 0
		if guarded && uint64(a<<3+12093280) >= m.MaxMem || !guarded && uint64(a<<3+12093280)|(m.MemSize.Load()-uint64(a<<3+12093280+8)) >= 1<<48 {
			panic(oob{})
		}
		f = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(e, uint64(a<<3+12093280))), base.Ui64(b), base.Ui64(int64(977864))))
		if f == b {
			c = 0
		} else {
			c = -16
		}
		d = c
	} else {
		d = -22
	}
	return d
}
func Fn14945(m *base.Module) int32 {
	e := m.M
	var a, b, f int64
	var c, d int32
	if !guarded && m.MemSize.Load() < uint64(_consts[433]) {
		panic(oob{})
	}
	a = int64(*(*uint8)(unsafe.Add(e, _consts[434])))
	if uint64(a) <= 45 {
		b = 0
		if guarded && uint64(a<<3+12093280) >= m.MaxMem || !guarded && uint64(a<<3+12093280)|(m.MemSize.Load()-uint64(a<<3+12093280+8)) >= 1<<48 {
			panic(oob{})
		}
		f = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(e, uint64(a<<3+12093280))), base.Ui64(b), base.Ui64(int64(980208))))
		if f == b {
			c = 0
		} else {
			c = -16
		}
		d = c
	} else {
		d = -22
	}
	return d
}
func Fn14956(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, j, b, g, h int64
	var k, f, l, e, i int32
	_ = k
	d = l0 + 2200
	m.StepsLeft = a - 1
	Fn2630(m, l0+2296)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	k = Fn754(m, d - -64)
	c = m.M
	a = m.StepsLeft
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(c, uint64(d)))
	b = j
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if guarded && uint64(b+48) >= m.MaxMem || !guarded && uint64(b+48)|(m.MemSize.Load()-uint64(b+48+8)) >= 1<<48 {
			panic(oob{})
		}
		g = *(*int64)(unsafe.Add(c, uint64(b+48)))
		if guarded && uint64(b+4) >= m.MaxMem || !guarded && uint64(b+4)|(m.MemSize.Load()-uint64(b+4+4)) >= 1<<48 {
			panic(oob{})
		}
		f = *(*int32)(unsafe.Add(c, uint64(b+4)))
		if f != 0 {
			if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+4)) >= 1<<48 {
				panic(oob{})
			}
			l = *(*int32)(unsafe.Add(c, uint64(b)))
			if guarded && uint64(b - -64) >= m.MaxMem || !guarded && uint64(b - -64)|(m.MemSize.Load()-uint64(b - -64 + 8)) >= 1<<48 {
				panic(oob{})
			}
			h = *(*int64)(unsafe.Add(c, uint64(b - -64)))
			e = 1
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				i = 1
				m.StepsLeft = a - 1
				Fn8739(m, h+base.I64_extend_i32_u(e-i)<<3, int32(uint32(l)>>(uint(f)%32)))
				c = m.M
				a = m.StepsLeft
				if int32(uint32(e)>>(uint(f)%32)) == 0 {
					e = e + i
					continue
				}
				break
				break
			}
			m.StepsLeft = a - 1
			Fn3483(m, h)
			c = m.M
			a = m.StepsLeft
		} else {
		}
		m.StepsLeft = a - 1
		Fn3483(m, b)
		c = m.M
		a = m.StepsLeft
		if g != 0 {
			b = g
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return
}
func Fn14962(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn15004(m, l0+2176, l1, l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn14963(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, g, h, i int64
	var f, j, k, l, e int32
	_ = l
	d = l0 + 2176
	f = -22
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+2)) >= 1<<48 {
		panic(oob{})
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint64(l1)+1)))
	if j&2 == 0 {
		e = f
	} else {
		if !guarded && uint64(l1+240)|(m.MemSize.Load()-uint64(l1+240+8)) >= 1<<48 {
			panic(oob{})
		}
		c = *(*int64)(unsafe.Add(b, uint64(l1+240)))
		if c == 0 {
			e = f
		} else {
			if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
				panic(oob{})
			}
			g = *(*int64)(unsafe.Add(b, uint64(c)))
			if g != d {
				e = f
			} else {
				m.StepsLeft = a - 1
				Fn14999(m, c)
				b = m.M
				a = m.StepsLeft
				m.StepsLeft = a - 1
				Fn15003(m, d)
				b = m.M
				a = m.StepsLeft
				m.StepsLeft = a - 1
				Fn1535(m, d)
				b = m.M
				a = m.StepsLeft
				m.StepsLeft = a - 1
				k = Fn15042(m, d)
				b = m.M
				a = m.StepsLeft
				m.StepsLeft = a - 1
				Fn1537(m, d)
				b = m.M
				a = m.StepsLeft
				if k != 0 {
					if guarded && uint64(l0+2184) >= m.MaxMem || !guarded && uint64(l0+2184)|(m.MemSize.Load()-uint64(l0+2184+8)) >= 1<<48 {
						panic(oob{})
					}
					h = *(*int64)(unsafe.Add(b, uint64(l0+2184)))
					m.StepsLeft = a - 1
					l = Fn12244(m, 8, h)
					b = m.M
					a = m.StepsLeft
				} else {
				}
				if guarded && uint64(l0+2184) >= m.MaxMem || !guarded && uint64(l0+2184)|(m.MemSize.Load()-uint64(l0+2184+8)) >= 1<<48 {
					panic(oob{})
				}
				i = *(*int64)(unsafe.Add(b, uint64(l0+2184)))
				m.StepsLeft = a - 1
				Fn12372(m, i)
				b = m.M
				a = m.StepsLeft
				e = 0
			}
		}
	}
	m.StepsLeft = a
	return e
}
func Fn14965(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32 {
	return -95
}
func Fn14966(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64) int32 {
	return -95
}
func Fn14971(m *base.Module, l0 int64, l1 int64, l2 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, A, B, C, D, h, E, i, q, j, F, k, l, n, r, s int32
	var t, G, H int32
	var I, d, J, c, K, f, u, L, v, g, e, N, O, P, o, w int64
	var x, y, Q, p int64
	z = l2
	I = m.G0
	d = I - 16
	m.G0 = d
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(b, uint64(d)+14)) = uint16(z)
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+4)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int32)(unsafe.Add(b, uint64(l1)))
	*(*int32)(unsafe.Add(b, uint64(d)+8)) = A
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+6)) >= 1<<48 {
		panic(oob{})
	}
	B = int32(*(*uint16)(unsafe.Add(b, uint64(l1)+4)))
	*(*uint16)(unsafe.Add(b, uint64(d)+12)) = uint16(B)
	if guarded && uint64(l0+24) >= m.MaxMem || !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	J = *(*int64)(unsafe.Add(b, uint64(l0+24)))
	c = J
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+4)) >= 1<<48 {
		panic(oob{})
	}
	C = *(*int32)(unsafe.Add(b, uint64(c)))
	if !guarded && uint64(c+8)|(m.MemSize.Load()-uint64(c+8+4)) >= 1<<48 {
		panic(oob{})
	}
	D = *(*int32)(unsafe.Add(b, uint64(c+8)))
	h = D - 559038729
	E = *(*int32)(unsafe.Add(b, uint64(d)+12))
	i = h + E
	q = 14
	j = i ^ h - base.I32_rotl(i, q)
	F = *(*int32)(unsafe.Add(b, uint64(d)+8))
	k = j ^ (F + h) - base.I32_rotl(j, int32(11))
	l = k ^ i - base.I32_rotl(k, int32(25))
	n = l ^ j - base.I32_rotl(l, int32(16))
	r = n ^ k - base.I32_rotl(n, int32(4))
	s = r ^ l - base.I32_rotl(r, q)
	t = (C - 1) & (s ^ n - base.I32_rotl(s, int32(24)))
	G = *(*int32)(unsafe.Add(b, uint64(c+4)))
	if G != 0 {
		goto c
	}
	f = c + base.I64_extend_i32_u(t)<<3 - -64
d:
	u = f | 1
	if guarded {
		if uint64(f) >= m.MaxMem {
			panic(oob{})
		}
	}
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	L = *(*int64)(unsafe.Add(b, uint64(f)))
	v = L & -2
	if v == 0 {
		goto f
	}
	g = v
g:
	if base.I32_wrap_i64(g)&1 == 0 {
		goto h
	}
	w = g
i:
	if w != u {
		goto e
	}
	if !guarded && uint64(c+48)|(m.MemSize.Load()-uint64(c+48+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(b, uint64(c+48)))
	if x != 0 {
		c = x
		goto b
	}
	p = 0
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return p
j:
	y = 0
	if e == y {
		p = y
		goto a
	}
	Q = int64(*(*uint16)(unsafe.Add(b, uint64(l0+46))))
	p = e - Q
	goto a
c:
	m.StepsLeft = a - 1
	K = Fn8740(m, c, t)
	b = m.M
	a = m.StepsLeft
	f = K
	goto d
f:
	g = u
	goto g
h:
	e = g
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !guarded && uint64(l0+44)|(m.MemSize.Load()-uint64(l0+44+2)) >= 1<<48 {
		panic(oob{})
	}
	N = int64(*(*uint16)(unsafe.Add(b, uint64(l0+44))))
	if !guarded && uint64(l0+46)|(m.MemSize.Load()-uint64(l0+46+2)) >= 1<<48 {
		panic(oob{})
	}
	O = int64(*(*uint16)(unsafe.Add(b, uint64(l0+46))))
	P = int64(*(*uint16)(unsafe.Add(b, uint64(l0+42))))
	m.StepsLeft = a - 1
	H = Fn16406(m, N+(e-O), d+8, P)
	b = m.M
	a = m.StepsLeft
	if H == 0 {
		goto j
	}
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(b, uint64(e)))
	if o&1 == 0 {
		e = o
		goto k
	}
	w = o
	goto i
}
func Fn15009(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn3483(m, l0-216)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn15035(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn12292(m, l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn15057(m *base.Module, l0 int32, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, k, d, c, l, q, r, e, s, f, n int64
	var i, o, g, j, p int32
	h = 0
	if h|l1 == h {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	d = l1
f:
	if guarded && uint64(d+8) >= m.MaxMem || !guarded && uint64(d+8)|(m.MemSize.Load()-uint64(d+8+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(d+8)))
	if guarded && uint64(c+248) >= m.MaxMem || !guarded && uint64(c+248)|(m.MemSize.Load()-uint64(c+248+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(b, uint64(c+248)))
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(b, uint64(c)))
	if q&512 != 0 {
		goto g
	}
h:
	i = 0
a:
	o = -4
	m.StepsLeft = a - 1
	f = Fn12051(m, ((i+7)&o+471)&o, 2080, 0)
	b = m.M
	a = m.StepsLeft
	if f == 0 {
		goto i
	}
	g = 0
	m.StepsLeft = a - 1
	j = Fn15055(m, f, l1, g, g, l0, g, 4, c)
	b = m.M
	a = m.StepsLeft
	if g <= j {
		goto j
	}
	if j == -90 {
		goto k
	}
l:
	m.StepsLeft = a - 1
	Fn12057(m, f)
	b = m.M
	a = m.StepsLeft
	p = j
m:
	m.StepsLeft = a - 1
	Fn12497(m, l, 1, p)
	b = m.M
	a = m.StepsLeft
b:
	m.StepsLeft = a
	return
d:
	k = 0
	m.StepsLeft = a - 1
	Fn427(m, 985024, 639, k, k)
	b = m.M
	a = m.StepsLeft
	goto b
e:
	d = h
	goto f
j:
	m.StepsLeft = a - 1
	Fn12496(m, f, l, 0, 1, 0, 2080)
	b = m.M
	a = m.StepsLeft
	goto b
g:
	r = *(*int64)(unsafe.Add(b, uint64(c+232)))
	if r != 7828 {
		goto c
	}
	e = *(*int64)(unsafe.Add(b, uint64(c+240)))
	if e == 0 {
		goto c
	}
	if guarded && uint64(e+32) >= m.MaxMem || !guarded && uint64(e+32)|(m.MemSize.Load()-uint64(e+32+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(b, uint64(e+32)))
	if s&8192 == 0 {
		i = 0
		goto a
	}
	i = 0
	goto a
c:
	goto h
i:
	p = -105
	goto m
k:
	n = 0
	m.StepsLeft = a - 1
	Fn427(m, 985024, 660, n, n)
	b = m.M
	a = m.StepsLeft
	goto l
}
func Fn15065(m *base.Module, l0 int64) int64 {
	return 256
}
func Fn15068(m *base.Module, l0 int64, l1 int64) int64 {
	return 336
}
func Fn15084(m *base.Module, l0 int64, l1 int64) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var e, d, a int64
	var f, g, h, i, j, k, l, n, o int32
	e = m.G0
	d = 32
	a = e - d
	m.G0 = a
	if guarded && uint64(l0+63) >= m.MaxMem || !guarded && uint64(l0+63)|(m.MemSize.Load()-uint64(l0+63+1)) >= 1<<48 {
		panic(oob{})
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint64(l0+63))))
	if !guarded && uint64(l0+64)|(m.MemSize.Load()-uint64(l0+64+1)) >= 1<<48 {
		panic(oob{})
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint64(l0+64))))
	if !guarded && uint64(l0+65)|(m.MemSize.Load()-uint64(l0+65+1)) >= 1<<48 {
		panic(oob{})
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint64(l0+65))))
	if !guarded && uint64(l0+66)|(m.MemSize.Load()-uint64(l0+66+1)) >= 1<<48 {
		panic(oob{})
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint64(l0+66))))
	if !guarded && uint64(l0+67)|(m.MemSize.Load()-uint64(l0+67+1)) >= 1<<48 {
		panic(oob{})
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint64(l0+67))))
	if !guarded && uint64(l0+68)|(m.MemSize.Load()-uint64(l0+68+1)) >= 1<<48 {
		panic(oob{})
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint64(l0+68))))
	if guarded && uint64(l0+62) >= m.MaxMem || !guarded && uint64(l0+62)|(m.MemSize.Load()-uint64(l0+62+1)) >= 1<<48 {
		panic(oob{})
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint64(l0+62))))
	if !guarded && uint64(l0+69)|(m.MemSize.Load()-uint64(l0+69+1)) >= 1<<48 {
		panic(oob{})
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint64(l0+69))))
	if guarded && uint64(a+28) >= m.MaxMem || !guarded && uint64(a+28)|(m.MemSize.Load()-uint64(a+28+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(a+28))) = n
	if guarded && uint64(a+24) >= m.MaxMem || !guarded && uint64(a+24)|(m.MemSize.Load()-uint64(a+24+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(a+24))) = k
	if guarded && uint64(a+20) >= m.MaxMem || !guarded && uint64(a+20)|(m.MemSize.Load()-uint64(a+20+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(a+20))) = j
	if guarded && uint64(a+16) >= m.MaxMem || !guarded && uint64(a+16)|(m.MemSize.Load()-uint64(a+16+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(a+16))) = i
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(a)+12)) = h
	*(*int32)(unsafe.Add(b, uint64(a)+8)) = g
	*(*int32)(unsafe.Add(b, uint64(a)+4)) = f
	*(*int32)(unsafe.Add(b, uint64(a))) = l
	m.StepsLeft = c - 1
	o = Fn5852(m, l1, 984832, a)
	b = m.M
	c = m.StepsLeft
	m.G0 = a + d
	m.StepsLeft = c
	return base.I64_extend_i32_s(o)
}
func Fn15085(m *base.Module, l0 int64, l1 int64) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var e, d, a int64
	var f, g, h, i, j, k, l, n, o int32
	e = m.G0
	d = 32
	a = e - d
	m.G0 = a
	if guarded && uint64(l0+71) >= m.MaxMem || !guarded && uint64(l0+71)|(m.MemSize.Load()-uint64(l0+71+1)) >= 1<<48 {
		panic(oob{})
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint64(l0+71))))
	if !guarded && uint64(l0+72)|(m.MemSize.Load()-uint64(l0+72+1)) >= 1<<48 {
		panic(oob{})
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint64(l0+72))))
	if !guarded && uint64(l0+73)|(m.MemSize.Load()-uint64(l0+73+1)) >= 1<<48 {
		panic(oob{})
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint64(l0+73))))
	if !guarded && uint64(l0+74)|(m.MemSize.Load()-uint64(l0+74+1)) >= 1<<48 {
		panic(oob{})
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint64(l0+74))))
	if !guarded && uint64(l0+75)|(m.MemSize.Load()-uint64(l0+75+1)) >= 1<<48 {
		panic(oob{})
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint64(l0+75))))
	if !guarded && uint64(l0+76)|(m.MemSize.Load()-uint64(l0+76+1)) >= 1<<48 {
		panic(oob{})
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint64(l0+76))))
	if guarded && uint64(l0+70) >= m.MaxMem || !guarded && uint64(l0+70)|(m.MemSize.Load()-uint64(l0+70+1)) >= 1<<48 {
		panic(oob{})
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint64(l0+70))))
	if !guarded && uint64(l0+77)|(m.MemSize.Load()-uint64(l0+77+1)) >= 1<<48 {
		panic(oob{})
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint64(l0+77))))
	if guarded && uint64(a+28) >= m.MaxMem || !guarded && uint64(a+28)|(m.MemSize.Load()-uint64(a+28+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(a+28))) = n
	if guarded && uint64(a+24) >= m.MaxMem || !guarded && uint64(a+24)|(m.MemSize.Load()-uint64(a+24+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(a+24))) = k
	if guarded && uint64(a+20) >= m.MaxMem || !guarded && uint64(a+20)|(m.MemSize.Load()-uint64(a+20+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(a+20))) = j
	if guarded && uint64(a+16) >= m.MaxMem || !guarded && uint64(a+16)|(m.MemSize.Load()-uint64(a+16+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(a+16))) = i
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(a)+12)) = h
	*(*int32)(unsafe.Add(b, uint64(a)+8)) = g
	*(*int32)(unsafe.Add(b, uint64(a)+4)) = f
	*(*int32)(unsafe.Add(b, uint64(a))) = l
	m.StepsLeft = c - 1
	o = Fn5852(m, l1, 984832, a)
	b = m.M
	c = m.StepsLeft
	m.G0 = a + d
	m.StepsLeft = c
	return base.I64_extend_i32_s(o)
}
func Fn15094(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, f, g, h, b, i, k, e, l, n, o, p, j int64
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(l0)))
	f = d + 4
	m.StepsLeft = a - 1
	Fn1535(m, f)
	c = m.M
	a = m.StepsLeft
	if guarded && uint64(d+832) >= m.MaxMem || !guarded && uint64(d+832)|(m.MemSize.Load()-uint64(d+832+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(c, uint64(d+832)))
	if g == 0 {
		goto b
	}
	h = g - 24
	if h == 0 {
		goto b
	}
	b = h
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if guarded && uint64(b+24) >= m.MaxMem || !guarded && uint64(b+24)|(m.MemSize.Load()-uint64(b+24+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(c, uint64(b+24)))
	if guarded && uint64(b+8) >= m.MaxMem || !guarded && uint64(b+8)|(m.MemSize.Load()-uint64(b+8+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(c, uint64(b+8)))
	if k != l0 {
		goto a
	}
	e = b + 40
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(c, uint64(e)))
	if l&2 != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(c, uint64(e)))
	if n&16 != 0 {
		goto d
	}
e:
	p = *(*int64)(unsafe.Add(c, uint64(b+40)))
	if base.I32_wrap_i64(p&1) != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn14973(m, d, b)
	c = m.M
	a = m.StepsLeft
a:
	if i == 0 {
		goto b
	}
	j = i - 24
	if j != 0 {
		b = j
		goto c
	}
b:
	m.StepsLeft = a - 1
	Fn1537(m, f)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
d:
	o = *(*int64)(unsafe.Add(c, uint64(e)))
	if o&32 == 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = a - 1
	Fn14972(m, d, l0, b)
	c = m.M
	a = m.StepsLeft
	goto a
}
func Fn15122(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn15124(m, l0, l2, l3, 7896)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn15123(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, e, g, d int32
	var c, h int64
	m.StepsLeft = a - 1
	Fn1535(m, l0)
	b = m.M
	a = m.StepsLeft
	if guarded && uint64(l0+596) >= m.MaxMem || !guarded && uint64(l0+596)|(m.MemSize.Load()-uint64(l0+596+4)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int32)(unsafe.Add(b, uint64(l0+596)))
	if f != 0 {
		goto c
	}
a:
	c = l0 + 568
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(c))) = l1
	e = 0
	m.StepsLeft = a - 1
	g = Fn16406(m, l0+504, l0+496, 8)
	b = m.M
	a = m.StepsLeft
	if g != 0 {
		d = e
		goto b
	}
	h = *(*int64)(unsafe.Add(b, uint64(c)))
	if guarded && uint64(l0+536) >= m.MaxMem || !guarded && uint64(l0+536)|(m.MemSize.Load()-uint64(l0+536+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(l0+536))) = h
	d = e
b:
	m.StepsLeft = a - 1
	Fn1537(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return d
c:
	if uint64(l1-3001) < 18446744073709548815 {
		d = -34
		goto b
	}
	goto a
	goto a
}
func Fn15126(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn15124(m, l0, l2, l3, 7897)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn15127(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e int64
	var f, d int32
	if 18446744073709550715 <= uint64(l1-1001) {
		m.StepsLeft = a - 1
		Fn1535(m, l0)
		b = m.M
		a = m.StepsLeft
		c = l0 + 560
		if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(b, uint64(c))) = l1
		m.StepsLeft = a - 1
		f = Fn16406(m, l0+504, l0+496, 8)
		b = m.M
		a = m.StepsLeft
		if f == 0 {
			e = *(*int64)(unsafe.Add(b, uint64(c)))
			if guarded && uint64(l0+528) >= m.MaxMem || !guarded && uint64(l0+528)|(m.MemSize.Load()-uint64(l0+528+8)) >= 1<<48 {
				panic(oob{})
			}
			*(*int64)(unsafe.Add(b, uint64(l0+528))) = e
		} else {
		}
		m.StepsLeft = a - 1
		Fn1537(m, l0)
		b = m.M
		a = m.StepsLeft
		d = 0
	} else {
		d = -34
	}
	m.StepsLeft = a
	return d
}
func Fn15129(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn15124(m, l0, l2, l3, 7898)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn15130(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e int64
	var f, d int32
	if 18446744073709548215 <= uint64(l1-4001) {
		m.StepsLeft = a - 1
		Fn1535(m, l0)
		b = m.M
		a = m.StepsLeft
		c = l0 + 552
		if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(b, uint64(c))) = l1
		m.StepsLeft = a - 1
		f = Fn16406(m, l0+504, l0+496, 8)
		b = m.M
		a = m.StepsLeft
		if f == 0 {
			e = *(*int64)(unsafe.Add(b, uint64(c)))
			if guarded && uint64(l0+520) >= m.MaxMem || !guarded && uint64(l0+520)|(m.MemSize.Load()-uint64(l0+520+8)) >= 1<<48 {
				panic(oob{})
			}
			*(*int64)(unsafe.Add(b, uint64(l0+520))) = e
		} else {
		}
		m.StepsLeft = a - 1
		Fn1537(m, l0)
		b = m.M
		a = m.StepsLeft
		d = 0
	} else {
		d = -34
	}
	m.StepsLeft = a
	return d
}
func Fn15132(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn15124(m, l0, l2, l3, 7899)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn15133(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	var d int32
	_ = d
	m.StepsLeft = a - 1
	Fn1535(m, l0)
	b = m.M
	a = m.StepsLeft
	if guarded && uint64(l0+544) >= m.MaxMem || !guarded && uint64(l0+544)|(m.MemSize.Load()-uint64(l0+544+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(l0+544))) = l1
	if !guarded && uint64(l0+576)|(m.MemSize.Load()-uint64(l0+576+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(l0+576))) = l1
	m.StepsLeft = a - 1
	Fn1537(m, l0)
	b = m.M
	a = m.StepsLeft
	if !guarded && m.MemSize.Load() < uint64(_consts[435]) {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, _consts[436]))
	m.StepsLeft = a - 1
	d = Fn733(m, 16, c, l0+720, 0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn15135(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn15124(m, l0, l2, l3, 7900)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn15136(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn15040(m, l0, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn15138(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn15124(m, l0, l2, l3, 7901)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn15141(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn15124(m, l0, l2, l3, 7902)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn15142(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, l, g, n, o, p, q, r int32
	var f, h, d, i, b, j, s, k int64
	e = base.I32_wrap_i64(l1) & 65535
	m.StepsLeft = a - 1
	Fn1535(m, l0)
	c = m.M
	a = m.StepsLeft
	f = l0 + 504
	h = l0 + 496
	m.StepsLeft = a - 1
	l = Fn16406(m, f, h, 8)
	c = m.M
	a = m.StepsLeft
	g = int32(uint32(e) >> 8)
	d = l0 + 184
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(c, uint64(d)))
	if i != d {
		b = i
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if guarded && uint64(b+37) >= m.MaxMem || !guarded && uint64(b+37)|(m.MemSize.Load()-uint64(b+37+1)) >= 1<<48 {
				panic(oob{})
			}
			n = int32(*(*uint8)(unsafe.Add(c, uint64(b+37))))
			if n == 0 {
			} else {
				j = b + 54
				if guarded && uint64(b-16) >= m.MaxMem || !guarded && uint64(b-16)|(m.MemSize.Load()-uint64(b-16+8)) >= 1<<48 {
					panic(oob{})
				}
				s = *(*int64)(unsafe.Add(c, uint64(b-16)))
				m.StepsLeft = a - 1
				o = Fn16406(m, j, s+504, 8)
				c = m.M
				a = m.StepsLeft
				if o != 0 {
				} else {
					if !guarded && uint64(b+44)|(m.MemSize.Load()-uint64(b+44+2)) >= 1<<48 {
						panic(oob{})
					}
					p = int32(*(*uint16)(unsafe.Add(c, uint64(b+44))))
					q = int32(*(*uint16)(unsafe.Add(c, uint64(b+42))))
					if p != q {
					} else {
						if !guarded && uint64(b+55)|(m.MemSize.Load()-uint64(b+55+1)) >= 1<<48 {
							panic(oob{})
						}
						*(*uint8)(unsafe.Add(c, uint64(b+55))) = uint8(e)
						*(*uint8)(unsafe.Add(c, uint64(j))) = uint8(g)
					}
				}
			}
			if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
				panic(oob{})
			}
			k = *(*int64)(unsafe.Add(c, uint64(b)))
			if k != d {
				b = k
				continue
			}
			break
			break
		}
	} else {
	}
	if !guarded && uint64(l0+505)|(m.MemSize.Load()-uint64(l0+505+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(c, uint64(l0+505))) = uint8(e)
	*(*uint8)(unsafe.Add(c, uint64(f))) = uint8(g)
	m.StepsLeft = a - 1
	Fn15026(m, l0)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn15028(m, l0)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	r = Fn16406(m, f, h, 8)
	c = m.M
	a = m.StepsLeft
	if r != 0 {
	} else {
		if l == 0 {
		} else {
			m.StepsLeft = a - 1
			Fn15020(m, l0)
			c = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a - 1
	Fn1537(m, l0)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn15143(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var e, d, a int64
	var f, g, h, i, j, k, l, n, o int32
	e = m.G0
	d = 32
	a = e - d
	m.G0 = a
	if guarded && uint64(l0+1401) >= m.MaxMem || !guarded && uint64(l0+1401)|(m.MemSize.Load()-uint64(l0+1401+1)) >= 1<<48 {
		panic(oob{})
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint64(l0+1401))))
	if !guarded && uint64(l0+1402)|(m.MemSize.Load()-uint64(l0+1402+1)) >= 1<<48 {
		panic(oob{})
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint64(l0+1402))))
	if !guarded && uint64(l0+1403)|(m.MemSize.Load()-uint64(l0+1403+1)) >= 1<<48 {
		panic(oob{})
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint64(l0+1403))))
	if !guarded && uint64(l0+1404)|(m.MemSize.Load()-uint64(l0+1404+1)) >= 1<<48 {
		panic(oob{})
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint64(l0+1404))))
	if !guarded && uint64(l0+1405)|(m.MemSize.Load()-uint64(l0+1405+1)) >= 1<<48 {
		panic(oob{})
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint64(l0+1405))))
	if !guarded && uint64(l0+1406)|(m.MemSize.Load()-uint64(l0+1406+1)) >= 1<<48 {
		panic(oob{})
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint64(l0+1406))))
	if guarded && uint64(l0+1400) >= m.MaxMem || !guarded && uint64(l0+1400)|(m.MemSize.Load()-uint64(l0+1400+1)) >= 1<<48 {
		panic(oob{})
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint64(l0+1400))))
	if !guarded && uint64(l0+1407)|(m.MemSize.Load()-uint64(l0+1407+1)) >= 1<<48 {
		panic(oob{})
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint64(l0+1407))))
	if guarded && uint64(a+28) >= m.MaxMem || !guarded && uint64(a+28)|(m.MemSize.Load()-uint64(a+28+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(a+28))) = n
	if guarded && uint64(a+24) >= m.MaxMem || !guarded && uint64(a+24)|(m.MemSize.Load()-uint64(a+24+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(a+24))) = k
	if guarded && uint64(a+20) >= m.MaxMem || !guarded && uint64(a+20)|(m.MemSize.Load()-uint64(a+20+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(a+20))) = j
	if guarded && uint64(a+16) >= m.MaxMem || !guarded && uint64(a+16)|(m.MemSize.Load()-uint64(a+16+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(a+16))) = i
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(a)+12)) = h
	*(*int32)(unsafe.Add(b, uint64(a)+8)) = g
	*(*int32)(unsafe.Add(b, uint64(a)+4)) = f
	*(*int32)(unsafe.Add(b, uint64(a))) = l
	m.StepsLeft = c - 1
	o = Fn5852(m, l2, 984832, a)
	b = m.M
	c = m.StepsLeft
	m.G0 = a + d
	m.StepsLeft = c
	return base.I64_extend_i32_s(o)
}
func Fn15144(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var e, d, a int64
	var f, g, h, i, j, k, l, n, o int32
	e = m.G0
	d = 32
	a = e - d
	m.G0 = a
	if guarded && uint64(l0+1393) >= m.MaxMem || !guarded && uint64(l0+1393)|(m.MemSize.Load()-uint64(l0+1393+1)) >= 1<<48 {
		panic(oob{})
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint64(l0+1393))))
	if !guarded && uint64(l0+1394)|(m.MemSize.Load()-uint64(l0+1394+1)) >= 1<<48 {
		panic(oob{})
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint64(l0+1394))))
	if !guarded && uint64(l0+1395)|(m.MemSize.Load()-uint64(l0+1395+1)) >= 1<<48 {
		panic(oob{})
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint64(l0+1395))))
	if !guarded && uint64(l0+1396)|(m.MemSize.Load()-uint64(l0+1396+1)) >= 1<<48 {
		panic(oob{})
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint64(l0+1396))))
	if !guarded && uint64(l0+1397)|(m.MemSize.Load()-uint64(l0+1397+1)) >= 1<<48 {
		panic(oob{})
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint64(l0+1397))))
	if !guarded && uint64(l0+1398)|(m.MemSize.Load()-uint64(l0+1398+1)) >= 1<<48 {
		panic(oob{})
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint64(l0+1398))))
	if guarded && uint64(l0+1392) >= m.MaxMem || !guarded && uint64(l0+1392)|(m.MemSize.Load()-uint64(l0+1392+1)) >= 1<<48 {
		panic(oob{})
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint64(l0+1392))))
	if !guarded && uint64(l0+1399)|(m.MemSize.Load()-uint64(l0+1399+1)) >= 1<<48 {
		panic(oob{})
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint64(l0+1399))))
	if guarded && uint64(a+28) >= m.MaxMem || !guarded && uint64(a+28)|(m.MemSize.Load()-uint64(a+28+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(a+28))) = n
	if guarded && uint64(a+24) >= m.MaxMem || !guarded && uint64(a+24)|(m.MemSize.Load()-uint64(a+24+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(a+24))) = k
	if guarded && uint64(a+20) >= m.MaxMem || !guarded && uint64(a+20)|(m.MemSize.Load()-uint64(a+20+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(a+20))) = j
	if guarded && uint64(a+16) >= m.MaxMem || !guarded && uint64(a+16)|(m.MemSize.Load()-uint64(a+16+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(a+16))) = i
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(a)+12)) = h
	*(*int32)(unsafe.Add(b, uint64(a)+8)) = g
	*(*int32)(unsafe.Add(b, uint64(a)+4)) = f
	*(*int32)(unsafe.Add(b, uint64(a))) = l
	m.StepsLeft = c - 1
	o = Fn5852(m, l2, 984832, a)
	b = m.M
	c = m.StepsLeft
	m.G0 = a + d
	m.StepsLeft = c
	return base.I64_extend_i32_s(o)
}
func Fn15155(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn15124(m, l0, l2, l3, 7903)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn15158(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn15124(m, l0, l2, l3, 7904)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn15159(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, g, n, o, h, p, q, i, f, e int32
	var r, s, t, u, v, w, x, y, b, j, k, z, A, B, l int64
	_, _, _, _, _, _ = s, t, v, w, A, B
	d = base.B2i32(l1 != 0)
	switch int32(0) {
	case 0:
		goto e
	case 1, 2:
		f = -95
		goto d
	case 3:
		goto f
	case 4:
		goto g
	default:
	}
	l = 0
	m.StepsLeft = c - 1
	Fn427(m, 980326, 317, l, l)
	a = m.M
	c = m.StepsLeft
b:
	f = 0
d:
	e = f
c:
	m.StepsLeft = c
	return e
g:
	if guarded && uint64(l0+16) >= m.MaxMem || !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, uint64(l0+16)))
	if d^base.B2i32(x&262144 == 0) != 0 {
		goto b
	}
	y = m.G0
	b = y - 32
	m.G0 = b
	m.StepsLeft = c - 1
	g = Fn1486(m, 12092552)
	a = m.M
	c = m.StepsLeft
	if d == 0 {
		goto h
	}
	if g != 0 {
		goto a
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[437]) {
		panic(oob{})
	}
	p = int32(*(*uint8)(unsafe.Add(a, _consts[438])))
	if p != 0 {
		goto a
	}
	q = 1
	*(*uint8)(unsafe.Add(a, _consts[438])) = uint8(q)
	k = 982136
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b))) = k
	i = 616
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b)+8)) = i
	m.StepsLeft = c - 1
	Fn427(m, k, i, 982156, b)
	a = m.M
	c = m.StepsLeft
a:
	m.G0 = b + 32
	z = *(*int64)(unsafe.Add(a, uint64(l0+16)))
	if d^base.B2i32(z&262144 == 0) != 0 {
		goto b
	}
	if l1 != 0 {
		goto i
	}
	B = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(l0+16))), base.Ui64(int64(-262145))))
	goto b
f:
	if guarded && uint64(l0+16) >= m.MaxMem || !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(a, uint64(l0+16)))
	if d^base.B2i32(u&131072 == 0) != 0 {
		f = 0
		goto d
	}
	if l1 != 0 {
		goto j
	}
	w = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(l0+16))), base.Ui64(int64(-131073))))
	e = 0
	goto c
e:
	if guarded && uint64(l0+16) >= m.MaxMem || !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(a, uint64(l0+16)))
	if d^base.B2i32(r&8192 == 0) != 0 {
		f = 0
		goto d
	}
	if l1 == 0 {
		t = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(l0+16))), base.Ui64(int64(-8193))))
		e = 0
		goto c
	}
	s = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(l0+16))), base.Ui64(int64(8192))))
	e = 0
	goto c
j:
	v = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(l0+16))), base.Ui64(int64(131072))))
	e = 0
	goto c
h:
	if g != 0 {
		goto a
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[438]) {
		panic(oob{})
	}
	n = int32(*(*uint8)(unsafe.Add(a, _consts[439])))
	if n != 0 {
		goto a
	}
	o = 1
	*(*uint8)(unsafe.Add(a, _consts[439])) = uint8(o)
	j = 982136
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+16)) = j
	h = 662
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+28)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b)+24)) = h
	m.StepsLeft = c - 1
	Fn427(m, j, h, 982156, b+16)
	a = m.M
	c = m.StepsLeft
	goto a
i:
	A = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(l0+16))), base.Ui64(int64(262144))))
	goto b
}
func Fn15161(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn15124(m, l0, l2, l3, 7905)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn15162(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	d := m.M
	var c, b, f, e, a, g, h int64
	var i int32
	_, _ = g, h
	c = 0
	i = base.B2i32(l1 != c)
	b = base.I64_extend_i32_u(int32(2))
	if guarded && uint64(l0+int64(uint64(b)>>3)&536870904+16) >= m.MaxMem || !guarded && uint64(l0+int64(uint64(b)>>3)&536870904+16)|(m.MemSize.Load()-uint64(l0+int64(uint64(b)>>3)&536870904+16+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(d, uint64(l0+int64(uint64(b)>>3)&536870904+16)))
	if i^base.B2i32(int64(uint64(f)>>(uint(b)%64))&1 == c) == 0 {
		goto b
	}
a:
	return 0
b:
	e = int64(1) << (uint(b) % 64)
	a = l0 + base.I64_extend_i32_u(int32(0))<<3 + 16
	if l1 == c {
		if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
			panic(oob{})
		}
		h = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(d, uint64(a))), base.Ui64(e^-1)))
		goto a
	}
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
		panic(oob{})
	}
	g = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(d, uint64(a))), base.Ui64(e)))
	goto a
}
func Fn15164(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn15124(m, l0, l2, l3, 7906)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn15165(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	d := m.M
	var c, b, f, e, a, g, h int64
	var i int32
	_, _ = g, h
	c = 0
	i = base.B2i32(l1 != c)
	b = base.I64_extend_i32_u(int32(3))
	if guarded && uint64(l0+int64(uint64(b)>>3)&536870904+16) >= m.MaxMem || !guarded && uint64(l0+int64(uint64(b)>>3)&536870904+16)|(m.MemSize.Load()-uint64(l0+int64(uint64(b)>>3)&536870904+16+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(d, uint64(l0+int64(uint64(b)>>3)&536870904+16)))
	if i^base.B2i32(int64(uint64(f)>>(uint(b)%64))&1 == c) == 0 {
		goto b
	}
a:
	return 0
b:
	e = int64(1) << (uint(b) % 64)
	a = l0 + base.I64_extend_i32_u(int32(0))<<3 + 16
	if l1 == c {
		if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
			panic(oob{})
		}
		h = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(d, uint64(a))), base.Ui64(e^-1)))
		goto a
	}
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
		panic(oob{})
	}
	g = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(d, uint64(a))), base.Ui64(e)))
	goto a
}
func Fn15167(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn15124(m, l0, l2, l3, 7907)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn15168(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	d := m.M
	var c, b, f, e, a, g, h int64
	var i int32
	_, _ = g, h
	c = 0
	i = base.B2i32(l1 != c)
	b = base.I64_extend_i32_u(int32(4))
	if guarded && uint64(l0+int64(uint64(b)>>3)&536870904+16) >= m.MaxMem || !guarded && uint64(l0+int64(uint64(b)>>3)&536870904+16)|(m.MemSize.Load()-uint64(l0+int64(uint64(b)>>3)&536870904+16+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(d, uint64(l0+int64(uint64(b)>>3)&536870904+16)))
	if i^base.B2i32(int64(uint64(f)>>(uint(b)%64))&1 == c) == 0 {
		goto b
	}
a:
	return 0
b:
	e = int64(1) << (uint(b) % 64)
	a = l0 + base.I64_extend_i32_u(int32(0))<<3 + 16
	if l1 == c {
		if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
			panic(oob{})
		}
		h = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(d, uint64(a))), base.Ui64(e^-1)))
		goto a
	}
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
		panic(oob{})
	}
	g = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(d, uint64(a))), base.Ui64(e)))
	goto a
}
func Fn15204(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	if !guarded && m.MemSize.Load() < uint64(_consts[440]) {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, _consts[441]))
	m.StepsLeft = a - 1
	Fn5630(m, l0, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn15212(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+2308) >= m.MaxMem || !guarded && uint64(l0+2308)|(m.MemSize.Load()-uint64(l0+2308+4)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, uint64(l0+2308)))
	return base.B2i32(a&-2 == 2)
}
func Fn15237(m *base.Module, l0 int64) {
	b := m.M
	var a int32
	a = 1
	if guarded && uint64(l0-2) >= m.MaxMem || !guarded && uint64(l0-2)|(m.MemSize.Load()-uint64(l0-2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(l0-2))) = uint8(a)
	return
}
func Fn15270(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	b = l0 + 3392
	if b != 0 {
		m.StepsLeft = a - 1
		Fn16290(m, b)
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn15284(m *base.Module, l0 int64, l1 int64, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	b = l1 + 2864
	if b != 0 {
		m.StepsLeft = a - 1
		Fn16290(m, b)
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn15330(m *base.Module, l0 int64, l1 int64, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn3483(m, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn15377(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
		panic(oob{})
	}
	a = int32(*(*uint8)(unsafe.Add(b, uint64(l1))))
	return a
}
func Fn15508(m *base.Module, l0 int64, l1 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var i, j, g, k, f int32
	var l, a, d, n, h, e int64
	i = base.I32_wrap_i64(l1) & 255
	l = m.G0
	a = l - 32
	m.G0 = a
	j = 22
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(a)+31)) = uint8(j)
	*(*uint8)(unsafe.Add(b, uint64(a)+30)) = uint8(i)
	g = 0
	m.StepsLeft = c - 1
	d = Fn15933(m, l0, 8298, 2, a+30, g, 200, 0)
	b = m.M
	c = m.StepsLeft
	if d == -61 {
		f = g
	} else {
		if 18446744073709547521 <= uint64(d) {
			if l0 == 0 {
				h = 1016379
			} else {
				if guarded && uint64(l0+88) >= m.MaxMem || !guarded && uint64(l0+88)|(m.MemSize.Load()-uint64(l0+88+8)) >= 1<<48 {
					panic(oob{})
				}
				n = *(*int64)(unsafe.Add(b, uint64(l0+88)))
				h = n
			}
			*(*int64)(unsafe.Add(b, uint64(a+16))) = d
			*(*int32)(unsafe.Add(b, uint64(a)+8)) = 8298
			*(*int64)(unsafe.Add(b, uint64(a))) = h
			m.StepsLeft = c - 1
			Fn15897(m, 1016347, a)
			b = m.M
			c = m.StepsLeft
			f = base.I32_wrap_i64(d)
		} else {
			if guarded && uint64(d+200) >= m.MaxMem || !guarded && uint64(d+200)|(m.MemSize.Load()-uint64(d+200+8)) >= 1<<48 {
				panic(oob{})
			}
			e = *(*int64)(unsafe.Add(b, uint64(d+200)))
			if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+1)) >= 1<<48 {
				panic(oob{})
			}
			k = int32(*(*uint8)(unsafe.Add(b, uint64(e))))
			m.StepsLeft = c - 1
			Fn12057(m, d)
			b = m.M
			c = m.StepsLeft
			f = k
		}
	}
	m.G0 = a + 32
	m.StepsLeft = c
	return f
}
func Fn15618(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn15619(m, l0, l1, 35, l2, l3)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn15627(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn15957(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn15649(m *base.Module, l0 int64, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, u, v, i, w, x, j, e int32
	var y, d, g, z, A, h, B, C, l, D, E, F, G, n, H, o int64
	var I, J, K, p, k, q, c, L, r, s, N, t int64
	f = 0
	y = m.G0
	d = y - 32
	m.G0 = d
	g = l0 + 96
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int64)(unsafe.Add(a, uint64(g)))
	if z&1 == 0 {
		e = f
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint64(g)))
	if A&2 != 0 {
		e = f
		goto a
	}
	h = l0 + 3856
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	B = *(*int64)(unsafe.Add(a, uint64(h)))
	if base.I32_wrap_i64(B)&1 != 0 {
		e = f
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint64(h)))
	if C&2 != 0 {
		e = f
		goto a
	}
	l = l0 + 3856
	D = *(*int64)(unsafe.Add(a, uint64(l)))
	if D&16 != 0 {
		e = f
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint64(l)))
	if E&2048 != 0 {
		e = f
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint64(l0+3856)))
	if F&67108864 == 0 {
		e = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint64(l0+2308)))
	if u != 0 {
		e = f
		goto a
	}
	m.StepsLeft = b - 1
	Fn15661(m, l0)
	a = m.M
	b = m.StepsLeft
	G = *(*int64)(unsafe.Add(a, uint64(l0+3856)))
	if G&9007199254740992 != 0 {
		goto b
	}
	n = l0 + 3040
	H = *(*int64)(unsafe.Add(a, uint64(n)))
	if H != n {
		goto b
	}
	o = l0 + 3056
	I = *(*int64)(unsafe.Add(a, uint64(o)))
	if I != o {
		goto b
	}
	m.StepsLeft = b - 1
	v = Fn15243(m, l0)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint64(l0+3856)))
	if J&549755813888 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	i = Fn15984(m, l0)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		e = f
		goto a
	}
	if l0 == 0 {
		goto d
	}
	if guarded && uint64(l0+88) >= m.MaxMem || !guarded && uint64(l0+88)|(m.MemSize.Load()-uint64(l0+88+8)) >= 1<<48 {
		panic(oob{})
	}
	K = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	p = K
e:
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+28)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d)+24)) = i
	*(*int64)(unsafe.Add(a, uint64(d)+16)) = p
	m.StepsLeft = b - 1
	Fn15897(m, 1016445, d+16)
	a = m.M
	b = m.StepsLeft
	e = i
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return e
b:
	k = l0 + 2728
	q = *(*int64)(unsafe.Add(a, uint64(k)))
	if q != k {
		goto f
	}
g:
	s = 0
h:
	if s != 0 {
		e = f
		goto a
	}
	m.StepsLeft = b - 1
	j = Fn15951(m, l0)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		e = f
		goto a
	}
	if l0 == 0 {
		goto i
	}
	if guarded && uint64(l0+88) >= m.MaxMem || !guarded && uint64(l0+88)|(m.MemSize.Load()-uint64(l0+88+8)) >= 1<<48 {
		panic(oob{})
	}
	N = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	t = N
j:
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d)+8)) = j
	*(*int64)(unsafe.Add(a, uint64(d))) = t
	m.StepsLeft = b - 1
	Fn15897(m, 1016486, d)
	a = m.M
	b = m.StepsLeft
	e = j
	goto a
d:
	p = 1016379
	goto e
f:
	c = q
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(c+61) >= m.MaxMem || !guarded && uint64(c+61)|(m.MemSize.Load()-uint64(c+61+1)) >= 1<<48 {
		panic(oob{})
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint64(c+61))))
	if w != 128 {
		goto c
	}
	if guarded && uint64(c+56) >= m.MaxMem || !guarded && uint64(c+56)|(m.MemSize.Load()-uint64(c+56+2)) >= 1<<48 {
		panic(oob{})
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint64(c+56))))
	if x != 5 {
		goto c
	}
	if !guarded && uint64(c+2400)|(m.MemSize.Load()-uint64(c+2400+8)) >= 1<<48 {
		panic(oob{})
	}
	L = *(*int64)(unsafe.Add(a, uint64(c+2400)))
	if L&2097152 == 0 {
		s = c
		goto h
	}
c:
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(a, uint64(c)))
	if r != k {
		c = r
		goto k
	}
	goto g
i:
	t = 1016379
	goto j
}
func Fn15676(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn15619(m, l0, l1, 65, l2, l3)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn15679(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, e, d int64
	var g, h, i, j, k, l, n, o int32
	_, _ = k, o
	f = l0 + 48
	m.StepsLeft = a - 1
	Fn1488(m, f)
	b = m.M
	a = m.StepsLeft
	if guarded && uint64(l0+4644) >= m.MaxMem || !guarded && uint64(l0+4644)|(m.MemSize.Load()-uint64(l0+4644+1)) >= 1<<48 {
		panic(oob{})
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint64(l0+4644))))
	m.StepsLeft = a - 1
	c = Fn15231(m, l0, g)
	b = m.M
	a = m.StepsLeft
	if c == 0 {
		goto a
	}
	if guarded && uint64(c+24) >= m.MaxMem || !guarded && uint64(c+24)|(m.MemSize.Load()-uint64(c+24+4)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int32)(unsafe.Add(b, uint64(c+24)))
	if h&32 == 0 {
		goto a
	}
	e = l0 + 4646
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	i = int32(*(*uint16)(unsafe.Add(b, uint64(e))))
	if i != 0 {
		goto b
	}
c:
	if guarded && uint64(c+21) >= m.MaxMem || !guarded && uint64(c+21)|(m.MemSize.Load()-uint64(c+21+1)) >= 1<<48 {
		panic(oob{})
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint64(c+21))))
	m.StepsLeft = a - 1
	d = Fn15233(m, l0, l)
	b = m.M
	a = m.StepsLeft
	if d == 0 {
		goto a
	}
	if guarded && uint64(d+21) >= m.MaxMem || !guarded && uint64(d+21)|(m.MemSize.Load()-uint64(d+21+1)) >= 1<<48 {
		panic(oob{})
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint64(d+21))))
	m.StepsLeft = a - 1
	Fn1491(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	o = Fn15938(m, l0, n, 1)
	b = m.M
	a = m.StepsLeft
d:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a - 1
	Fn1491(m, f)
	b = m.M
	a = m.StepsLeft
	goto d
b:
	j = 0
	*(*uint16)(unsafe.Add(b, uint64(e))) = uint16(j)
	m.StepsLeft = a - 1
	k = Fn756(m, l0+4648)
	b = m.M
	a = m.StepsLeft
	goto c
}
func Fn15713(m *base.Module, l0 int64, l1 int64, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, g int64
	var e, f int32
	if guarded && uint64(l1+48) >= m.MaxMem || !guarded && uint64(l1+48)|(m.MemSize.Load()-uint64(l1+48+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(b, uint64(l1+48)))
	c = d + 96
	e = 1
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+4)) >= 1<<48 {
		panic(oob{})
	}
	f = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint64(c))), base.Ui32(e)))
	if f != e {
		if 0 < f {
		} else {
			m.StepsLeft = a - 1
			Fn8760(m, c, 3)
			b = m.M
			a = m.StepsLeft
		}
	} else {
		m.StepsLeft = a - 1
		Fn11989(m, d)
		b = m.M
		a = m.StepsLeft
	}
	if guarded && uint64(l1+32) >= m.MaxMem || !guarded && uint64(l1+32)|(m.MemSize.Load()-uint64(l1+32+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(b, uint64(l1+32)))
	m.StepsLeft = a - 1
	Fn3483(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn3483(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn15717(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, e, d int64
	var g, h, i, j, k, l, n, o int32
	_, _ = k, o
	f = l0 + 48
	m.StepsLeft = a - 1
	Fn1488(m, f)
	b = m.M
	a = m.StepsLeft
	if guarded && uint64(l0+4644) >= m.MaxMem || !guarded && uint64(l0+4644)|(m.MemSize.Load()-uint64(l0+4644+1)) >= 1<<48 {
		panic(oob{})
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint64(l0+4644))))
	m.StepsLeft = a - 1
	c = Fn15231(m, l0, g)
	b = m.M
	a = m.StepsLeft
	if c == 0 {
		goto a
	}
	if guarded && uint64(c+24) >= m.MaxMem || !guarded && uint64(c+24)|(m.MemSize.Load()-uint64(c+24+4)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int32)(unsafe.Add(b, uint64(c+24)))
	if h&64 == 0 {
		goto a
	}
	e = l0 + 4646
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	i = int32(*(*uint16)(unsafe.Add(b, uint64(e))))
	if i != 0 {
		goto b
	}
c:
	if guarded && uint64(c+21) >= m.MaxMem || !guarded && uint64(c+21)|(m.MemSize.Load()-uint64(c+21+1)) >= 1<<48 {
		panic(oob{})
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint64(c+21))))
	m.StepsLeft = a - 1
	d = Fn15233(m, l0, l)
	b = m.M
	a = m.StepsLeft
	if d == 0 {
		goto a
	}
	if guarded && uint64(d+21) >= m.MaxMem || !guarded && uint64(d+21)|(m.MemSize.Load()-uint64(d+21+1)) >= 1<<48 {
		panic(oob{})
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint64(d+21))))
	m.StepsLeft = a - 1
	Fn1491(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	o = Fn15938(m, l0, n, 1)
	b = m.M
	a = m.StepsLeft
d:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a - 1
	Fn1491(m, f)
	b = m.M
	a = m.StepsLeft
	goto d
b:
	j = 0
	*(*uint16)(unsafe.Add(b, uint64(e))) = uint16(j)
	m.StepsLeft = a - 1
	k = Fn756(m, l0+4648)
	b = m.M
	a = m.StepsLeft
	goto c
}
func Fn15731(m *base.Module, l0 int64, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, h, s, i, j, t, k, l, u, v int32
	var w, c, x, e, y, z, A, n, g, o, d, p, B, f, C, q int64
	_ = r
	m.StepsLeft = b - 1
	r = Fn15957(m, l0)
	a = m.M
	b = m.StepsLeft
	h = 0
	w = m.G0
	c = w - 32
	m.G0 = c
	if guarded && uint64(l0+96) >= m.MaxMem || !guarded && uint64(l0+96)|(m.MemSize.Load()-uint64(l0+96+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, uint64(l0+96)))
	if x&1 == 0 {
	} else {
		e = l0 + 3856
		if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
			panic(oob{})
		}
		y = *(*int64)(unsafe.Add(a, uint64(e)))
		if y&16 != 0 {
		} else {
			z = *(*int64)(unsafe.Add(a, uint64(e)))
			if z&34359738368 == 0 {
			} else {
				A = *(*int64)(unsafe.Add(a, uint64(l0+3856)))
				if A&256 != 0 {
				} else {
					n = l0 + 48
					m.StepsLeft = b - 1
					Fn1488(m, n)
					a = m.M
					b = m.StepsLeft
					s = int32(*(*uint8)(unsafe.Add(a, uint64(l0+642))))
					if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+30)) >= 1<<48 {
						panic(oob{})
					}
					*(*uint8)(unsafe.Add(a, uint64(c)+29)) = uint8(s)
					i = int32(*(*uint8)(unsafe.Add(a, uint64(l0+641))))
					if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+31)) >= 1<<48 {
						panic(oob{})
					}
					*(*uint8)(unsafe.Add(a, uint64(c)+30)) = uint8(i)
					g = l0 + 2864
					o = *(*int64)(unsafe.Add(a, uint64(g)))
					if o != g {
						d = o
						j = h
						for {
							b--
							if b < 0 {
								b = base.StepsOut(m, b)
							}
							if guarded && uint64(d+33) >= m.MaxMem || !guarded && uint64(d+33)|(m.MemSize.Load()-uint64(d+33+1)) >= 1<<48 {
								panic(oob{})
							}
							t = int32(*(*uint8)(unsafe.Add(a, uint64(d+33))))
							k = t | j
							if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
								panic(oob{})
							}
							p = *(*int64)(unsafe.Add(a, uint64(d)))
							if p != g {
								d = p
								j = k
								continue
							}
							break
							break
						}
						l = k
					} else {
						l = h
					}
					if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+32)) >= 1<<48 {
						panic(oob{})
					}
					*(*uint8)(unsafe.Add(a, uint64(c)+31)) = uint8(l)
					B = *(*int64)(unsafe.Add(a, uint64(l0+3856)))
					if B&2147483648 != 0 {
						u = i | 32
						*(*uint8)(unsafe.Add(a, uint64(c)+30)) = uint8(u)
					} else {
					}
					m.StepsLeft = b - 1
					v = Fn16406(m, c+29, l0+638, 3)
					a = m.M
					b = m.StepsLeft
					m.StepsLeft = b - 1
					Fn1491(m, n)
					a = m.M
					b = m.StepsLeft
					if v == 0 {
					} else {
						m.StepsLeft = b - 1
						f = Fn15933(m, l0, 3108, 3, c+29, 0, 200, 0)
						a = m.M
						b = m.StepsLeft
						if f == -61 {
						} else {
							if 18446744073709547521 <= uint64(f) {
								if l0 == 0 {
									q = 1016379
								} else {
									if guarded && uint64(l0+88) >= m.MaxMem || !guarded && uint64(l0+88)|(m.MemSize.Load()-uint64(l0+88+8)) >= 1<<48 {
										panic(oob{})
									}
									C = *(*int64)(unsafe.Add(a, uint64(l0+88)))
									q = C
								}
								*(*int64)(unsafe.Add(a, uint64(c+16))) = f
								*(*int32)(unsafe.Add(a, uint64(c)+8)) = 3108
								*(*int64)(unsafe.Add(a, uint64(c))) = q
								m.StepsLeft = b - 1
								Fn15897(m, 1016347, c)
								a = m.M
								b = m.StepsLeft
							} else {
								m.StepsLeft = b - 1
								Fn12057(m, f)
								a = m.M
								b = m.StepsLeft
							}
						}
					}
				}
			}
		}
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return 0
}
func Fn15735(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int64
	if guarded && uint64(l0+824) >= m.MaxMem || !guarded && uint64(l0+824)|(m.MemSize.Load()-uint64(l0+824+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+824)))
	return base.I32_wrap_i64(a) & 1
}
func Fn15736(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+818) >= m.MaxMem || !guarded && uint64(l0+818)|(m.MemSize.Load()-uint64(l0+818+2)) >= 1<<48 {
		panic(oob{})
	}
	a = int32(*(*uint16)(unsafe.Add(b, uint64(l0+818))))
	return a
}
func Fn15737(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+832) >= m.MaxMem || !guarded && uint64(l0+832)|(m.MemSize.Load()-uint64(l0+832+4)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, uint64(l0+832)))
	return a
}
func Fn15881(m *base.Module, l0 int64, l1 int64) int32 {
	return -38
}
func Fn15882(m *base.Module, l0 int64, l1 int32, l2 int32) {
	return
}
func Fn15883(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64 {
	return -38
}
func Fn15949(m *base.Module, l0 int64, l1 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, g, h, l, n, o, p, q, r, e int32
	var s, b, t, i, d, u, j, f int64
	k = 4
	g = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	if guarded && uint64(l0+96) >= m.MaxMem || !guarded && uint64(l0+96)|(m.MemSize.Load()-uint64(l0+96+8)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(a, uint64(l0+96)))
	if t&128 != 0 {
		e = g
	} else {
		i = l0 + 48
		m.StepsLeft = c - 1
		Fn1488(m, i)
		a = m.M
		c = m.StepsLeft
		m.StepsLeft = c - 1
		Fn15214(m, l0)
		a = m.M
		c = m.StepsLeft
		m.StepsLeft = c - 1
		Fn1491(m, i)
		a = m.M
		c = m.StepsLeft
		h = 0
		if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+29)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint8)(unsafe.Add(a, uint64(b)+28)) = uint8(h)
		*(*uint16)(unsafe.Add(a, uint64(b)+26)) = uint16(h)
		if !guarded && uint64(l0+2634)|(m.MemSize.Load()-uint64(l0+2634+1)) >= 1<<48 {
			panic(oob{})
		}
		l = int32(*(*uint8)(unsafe.Add(a, uint64(l0+2634))))
		if l == 1 {
			if !guarded && m.MemSize.Load() < uint64(_consts[442]) {
				panic(oob{})
			}
			n = int32(*(*uint8)(unsafe.Add(a, _consts[443])))
			*(*uint8)(unsafe.Add(a, uint64(b)+28)) = uint8(n)
			o = int32(*(*uint16)(unsafe.Add(a, _consts[444])))
			*(*uint16)(unsafe.Add(a, uint64(b)+26)) = uint16(o)
		} else {
			if !guarded && m.MemSize.Load() < uint64(_consts[444]) {
				panic(oob{})
			}
			p = int32(*(*uint8)(unsafe.Add(a, _consts[445])))
			*(*uint8)(unsafe.Add(a, uint64(b)+28)) = uint8(p)
			q = int32(*(*uint16)(unsafe.Add(a, _consts[446])))
			*(*uint16)(unsafe.Add(a, uint64(b)+26)) = uint16(q)
		}
		if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+31)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint8)(unsafe.Add(a, uint64(b)+30)) = uint8(g)
		*(*uint8)(unsafe.Add(a, uint64(b)+29)) = uint8(k)
		m.StepsLeft = c - 1
		d = Fn15933(m, l0, 1025, 5, b+26, 0, 200, 0)
		a = m.M
		c = m.StepsLeft
		if d == -61 {
			e = g
		} else {
			if 18446744073709547521 <= uint64(d) {
				if l0 == 0 {
					j = 1016379
				} else {
					if guarded && uint64(l0+88) >= m.MaxMem || !guarded && uint64(l0+88)|(m.MemSize.Load()-uint64(l0+88+8)) >= 1<<48 {
						panic(oob{})
					}
					u = *(*int64)(unsafe.Add(a, uint64(l0+88)))
					j = u
				}
				*(*int64)(unsafe.Add(a, uint64(b+16))) = d
				*(*int32)(unsafe.Add(a, uint64(b)+8)) = 1025
				*(*int64)(unsafe.Add(a, uint64(b))) = j
				m.StepsLeft = c - 1
				Fn15897(m, 1016347, b)
				a = m.M
				c = m.StepsLeft
				e = base.I32_wrap_i64(d)
			} else {
				if guarded && uint64(d+200) >= m.MaxMem || !guarded && uint64(d+200)|(m.MemSize.Load()-uint64(d+200+8)) >= 1<<48 {
					panic(oob{})
				}
				f = *(*int64)(unsafe.Add(a, uint64(d+200)))
				if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+1)) >= 1<<48 {
					panic(oob{})
				}
				r = int32(*(*uint8)(unsafe.Add(a, uint64(f))))
				m.StepsLeft = c - 1
				Fn12057(m, d)
				a = m.M
				c = m.StepsLeft
				e = r
			}
		}
	}
	m.G0 = b + 32
	m.StepsLeft = c
	return e
}
func Fn15977(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn15974(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn15992(m *base.Module, l0 int64, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, A, B, C, D, o, E, j, p, q, k, r, F, G, e int32
	var H, d, I, J, K, s, t, L, l, u, n, h, v, c, w, x int64
	var N, y, O, P, f, Q, z, i int64
	g = 0
	H = m.G0
	d = H - 32
	m.G0 = d
	if guarded && uint64(l0+3856) >= m.MaxMem || !guarded && uint64(l0+3856)|(m.MemSize.Load()-uint64(l0+3856+8)) >= 1<<48 {
		panic(oob{})
	}
	I = *(*int64)(unsafe.Add(a, uint64(l0+3856)))
	if I&34359738368 == 0 {
		e = g
		goto a
	}
	if guarded && uint64(l0+96) >= m.MaxMem || !guarded && uint64(l0+96)|(m.MemSize.Load()-uint64(l0+96+8)) >= 1<<48 {
		panic(oob{})
	}
	J = *(*int64)(unsafe.Add(a, uint64(l0+96)))
	if J&1 == 0 {
		e = g
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint64(l0+3856)))
	if K&16 != 0 {
		e = g
		goto a
	}
	m.StepsLeft = b - 1
	A = Fn15534(m, l0)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		e = g
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint64(l0+2712))))
	if B != 0 {
		e = g
		goto a
	}
	s = l0 + 48
	m.StepsLeft = b - 1
	Fn1488(m, s)
	a = m.M
	b = m.StepsLeft
	t = l0 + 3856
	L = *(*int64)(unsafe.Add(a, uint64(t)))
	if L&536870912 == 0 {
		goto c
	}
	k = 2
d:
	m.StepsLeft = b - 1
	Fn1491(m, s)
	a = m.M
	b = m.StepsLeft
	N = *(*int64)(unsafe.Add(a, uint64(t)))
	r = base.I32_wrap_i64(int64(uint64(N)>>30)) & 1
	y = l0 + 96
	O = *(*int64)(unsafe.Add(a, uint64(y)))
	if base.B2i32(k == 0) != base.I32_wrap_i64(int64(uint64(O&8)>>3)) {
		goto e
	}
f:
	F = k | r
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d)+31)) = uint8(F)
	m.StepsLeft = b - 1
	f = Fn15933(m, l0, 3098, 1, d+31, 0, 200, 0)
	a = m.M
	b = m.StepsLeft
	if f == -61 {
		e = g
		goto a
	}
	if 18446744073709547521 <= uint64(f) {
		goto g
	}
	if guarded && uint64(f+200) >= m.MaxMem || !guarded && uint64(f+200)|(m.MemSize.Load()-uint64(f+200+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(a, uint64(f+200)))
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+1)) >= 1<<48 {
		panic(oob{})
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint64(i))))
	m.StepsLeft = b - 1
	Fn12057(m, f)
	a = m.M
	b = m.StepsLeft
	e = G
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return e
c:
	l = l0 + 2848
	u = *(*int64)(unsafe.Add(a, uint64(l)))
	if u != l {
		goto h
	}
i:
	j = 0
b:
	p = j
j:
	if p != 0 {
		goto k
	}
	q = 0
l:
	k = q
	goto d
h:
	n = l0 + 2728
	h = u
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int64)(unsafe.Add(a, uint64(n)))
	if n != v {
		goto n
	}
o:
	p = 1
	goto j
p:
	o = 1
	if c == 0 {
		j = o
		goto b
	}
	if guarded && uint64(c+56) >= m.MaxMem || !guarded && uint64(c+56)|(m.MemSize.Load()-uint64(c+56+2)) >= 1<<48 {
		panic(oob{})
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint64(c+56))))
	switch E - 1 {
	case 0, 6:
		goto q
	default:
		j = o
		goto b
	}
n:
	c = v
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(c+61) >= m.MaxMem || !guarded && uint64(c+61)|(m.MemSize.Load()-uint64(c+61+1)) >= 1<<48 {
		panic(oob{})
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint64(c+61))))
	if C == 1 {
		goto s
	}
t:
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, uint64(c)))
	if w != n {
		c = w
		goto r
	}
	goto o
s:
	m.StepsLeft = b - 1
	D = Fn16406(m, c+20, h+16, 6)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto p
	}
	goto t
q:
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, uint64(h)))
	if x != l {
		h = x
		goto m
	}
	goto i
k:
	q = 2
	goto l
e:
	P = *(*int64)(unsafe.Add(a, uint64(y)))
	if base.I32_wrap_i64(int64(uint64(P&16)>>4)) == r {
		e = g
		goto a
	}
	goto f
g:
	if l0 == 0 {
		goto u
	}
	if guarded && uint64(l0+88) >= m.MaxMem || !guarded && uint64(l0+88)|(m.MemSize.Load()-uint64(l0+88+8)) >= 1<<48 {
		panic(oob{})
	}
	Q = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	z = Q
v:
	*(*int64)(unsafe.Add(a, uint64(d+16))) = f
	*(*int32)(unsafe.Add(a, uint64(d)+8)) = 3098
	*(*int64)(unsafe.Add(a, uint64(d))) = z
	m.StepsLeft = b - 1
	Fn15897(m, 1016347, d)
	a = m.M
	b = m.StepsLeft
	e = base.I32_wrap_i64(f)
	goto a
u:
	z = 1016379
	goto v
}
func Fn16011(m *base.Module, l0 int64, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, f, v, w, x, e, y, j, g, z, A int64
	var k, B, l, n, h, o, C, i, p, q, r, D, s, t, E, F int32
	var d int32
	u = m.G0
	c = u - 32
	m.G0 = c
	f = l0 + 3856
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, uint64(f)))
	if v&34359738368 != 0 {
		goto c
	}
d:
	z = *(*int64)(unsafe.Add(a, uint64(f)))
	if z&134217728 == 0 {
		d = 0
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn15962(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		d = r
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint64(l0+3856)))
	if A&8388608 == 0 {
		d = 0
		goto a
	}
	if guarded && uint64(l0+669) >= m.MaxMem || !guarded && uint64(l0+669)|(m.MemSize.Load()-uint64(l0+669+1)) >= 1<<48 {
		panic(oob{})
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint64(l0+669))))
	if D&16 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	F = Fn15974(m, l0)
	a = m.M
	b = m.StepsLeft
	d = F
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return d
c:
	w = *(*int64)(unsafe.Add(a, uint64(f)))
	if w&1073741824 == 0 {
		goto b
	}
	k = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+31)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+27)) = k
	*(*int32)(unsafe.Add(a, uint64(c)+24)) = k
	x = *(*int64)(unsafe.Add(a, uint64(l0+3856)))
	if x&2147483648 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint64(c)+24)) = -1635044607
	o = 4
g:
	m.StepsLeft = b - 1
	e = Fn15933(m, l0, 3130, o, c+24, 0, 200, 0)
	a = m.M
	b = m.StepsLeft
	if e == -61 {
		goto b
	}
	if 18446744073709547521 <= uint64(e) {
		goto h
	}
	if guarded && uint64(e+200) >= m.MaxMem || !guarded && uint64(e+200)|(m.MemSize.Load()-uint64(e+200+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(a, uint64(e+200)))
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+1)) >= 1<<48 {
		panic(oob{})
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint64(g))))
	m.StepsLeft = b - 1
	Fn12057(m, e)
	a = m.M
	b = m.StepsLeft
	i = C
i:
	if i != 0 {
		d = i
		goto a
	}
b:
	m.StepsLeft = b - 1
	p = Fn15993(m, l0)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		d = p
		goto a
	}
	m.StepsLeft = b - 1
	q = Fn15958(m, l0)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		d = q
		goto a
	}
	goto d
f:
	B = 40587
	*(*uint16)(unsafe.Add(a, uint64(c)+29)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint64(c)+25)) = 866028288
	l = 2
	if guarded && uint64(l0+1020) >= m.MaxMem || !guarded && uint64(l0+1020)|(m.MemSize.Load()-uint64(l0+1020+1)) >= 1<<48 {
		panic(oob{})
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint64(l0+1020))))
	if uint32(l) <= uint32(n) {
		goto j
	}
	h = n
k:
	*(*uint8)(unsafe.Add(a, uint64(c)+24)) = uint8(h)
	o = h*3 + 1
	goto g
j:
	h = l
	goto k
h:
	if l0 == 0 {
		goto l
	}
	if guarded && uint64(l0+88) >= m.MaxMem || !guarded && uint64(l0+88)|(m.MemSize.Load()-uint64(l0+88+8)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	j = y
m:
	*(*int64)(unsafe.Add(a, uint64(c+16))) = e
	*(*int32)(unsafe.Add(a, uint64(c)+8)) = 3130
	*(*int64)(unsafe.Add(a, uint64(c))) = j
	m.StepsLeft = b - 1
	Fn15897(m, 1016347, c)
	a = m.M
	b = m.StepsLeft
	i = base.I32_wrap_i64(e)
	goto i
l:
	j = 1016379
	goto m
e:
	m.StepsLeft = b - 1
	s = Fn15964(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		d = s
		goto a
	}
	m.StepsLeft = b - 1
	t = Fn15970(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		d = t
		goto a
	}
	m.StepsLeft = b - 1
	E = Fn15971(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	d = E
	goto a
}
func Fn16016(m *base.Module, l0 int64, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, s, t, u, v, h, w, x, n, y, g int32
	var f, c, z, i, o, p, q, d, j, A, B, C, D, e, E, r int64
	var k int64
	l = base.I32_wrap_i64(l1) & 255
	f = m.G0
	c = f + -64
	m.G0 = c
	if guarded && uint64(l0+3856) >= m.MaxMem || !guarded && uint64(l0+3856)|(m.MemSize.Load()-uint64(l0+3856+8)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int64)(unsafe.Add(a, uint64(l0+3856)))
	if z&67108864 == 0 {
		g = 0
		goto a
	}
	if guarded && uint64(l0+669) >= m.MaxMem || !guarded && uint64(l0+669)|(m.MemSize.Load()-uint64(l0+669+1)) >= 1<<48 {
		panic(oob{})
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint64(l0+669))))
	if s&16 != 0 {
		goto c
	}
	i = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+64)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+56)) = i
	*(*int64)(unsafe.Add(a, uint64(c)+48)) = i
	*(*int64)(unsafe.Add(a, uint64(c)+40)) = i
	*(*int64)(unsafe.Add(a, uint64(c)+32)) = i
	if l == 0 {
		goto d
	}
	p = l0 + 48
	m.StepsLeft = b - 1
	Fn1488(m, p)
	a = m.M
	b = m.StepsLeft
	q = f + -32 | 1
	m.StepsLeft = b - 1
	v = Fn15929(m, l0, l, q, 31)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1491(m, p)
	a = m.M
	b = m.StepsLeft
	d = q
	h = v
e:
	j = l0 + 4117
	if !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+1)) >= 1<<48 {
		panic(oob{})
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint64(j))))
	if w != h {
		goto b
	}
	m.StepsLeft = b - 1
	x = Fn16406(m, d, l0+3866, base.I64_extend_i32_u(h))
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		goto b
	}
	g = 0
a:
	m.G0 = c - -64
	m.StepsLeft = b
	return g
c:
	m.StepsLeft = b - 1
	t = Fn15963(m, l0, l)
	a = m.M
	b = m.StepsLeft
	g = t
	goto a
d:
	o = f + -32 | 1
	m.StepsLeft = b - 1
	u = Fn15929(m, l0, 0, o, 31)
	a = m.M
	b = m.StepsLeft
	d = o
	h = u
	goto e
b:
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+31)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int64)(unsafe.Add(a, uint64(d)+23))
	*(*int64)(unsafe.Add(a, uint64(l0+3889))) = A
	B = *(*int64)(unsafe.Add(a, uint64(d)+16))
	*(*int64)(unsafe.Add(a, uint64(l0+3882))) = B
	C = *(*int64)(unsafe.Add(a, uint64(d)+8))
	*(*int64)(unsafe.Add(a, uint64(l0+3874))) = C
	D = *(*int64)(unsafe.Add(a, uint64(d)))
	*(*int64)(unsafe.Add(a, uint64(l0+3866))) = D
	*(*uint8)(unsafe.Add(a, uint64(j))) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint64(c)+32)) = uint8(h)
	n = 0
	m.StepsLeft = b - 1
	e = Fn15933(m, l0, 8200, 32, f+-32, n, 200, 0)
	a = m.M
	b = m.StepsLeft
	if e == -61 {
		g = n
		goto a
	}
	if !(18446744073709547521 <= uint64(e)) {
		if guarded && uint64(e+200) >= m.MaxMem || !guarded && uint64(e+200)|(m.MemSize.Load()-uint64(e+200+8)) >= 1<<48 {
			panic(oob{})
		}
		k = *(*int64)(unsafe.Add(a, uint64(e+200)))
		if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+1)) >= 1<<48 {
			panic(oob{})
		}
		y = int32(*(*uint8)(unsafe.Add(a, uint64(k))))
		m.StepsLeft = b - 1
		Fn12057(m, e)
		a = m.M
		b = m.StepsLeft
		g = y
		goto a
	}
	if l0 == 0 {
		goto f
	}
	if guarded && uint64(l0+88) >= m.MaxMem || !guarded && uint64(l0+88)|(m.MemSize.Load()-uint64(l0+88+8)) >= 1<<48 {
		panic(oob{})
	}
	E = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	r = E
g:
	if guarded && uint64(f+-48) >= m.MaxMem || !guarded && uint64(f+-48)|(m.MemSize.Load()-uint64(f+-48+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f+-48))) = e
	*(*int32)(unsafe.Add(a, uint64(c)+8)) = 8200
	*(*int64)(unsafe.Add(a, uint64(c))) = r
	m.StepsLeft = b - 1
	Fn15897(m, 1016347, c)
	a = m.M
	b = m.StepsLeft
	g = base.I32_wrap_i64(e)
	goto a
f:
	r = 1016379
	goto g
}
func Fn16060(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.M
	var b, c int32
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+2)) >= 1<<48 {
		panic(oob{})
	}
	b = int32(*(*uint16)(unsafe.Add(a, uint64(l1))))
	if guarded && uint64(l0+824) >= m.MaxMem || !guarded && uint64(l0+824)|(m.MemSize.Load()-uint64(l0+824+2)) >= 1<<48 {
		panic(oob{})
	}
	c = int32(*(*uint16)(unsafe.Add(a, uint64(l0+824))))
	return base.B2i32(b == c)
}
func Fn16061(m *base.Module, l0 int64, l1 int64) int32 {
	c := m.StepsLeft
	i := m.M
	var a, b, e, d, f int64
	var j, k, g, h int32
	if guarded {
		if uint64(l0+783) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(l1) >= m.MaxMem {
			panic(oob{})
		}
	}
	a = l0 + 783
	b = l1
	e = 6
a:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+1)) >= 1<<48 {
		panic(oob{})
	}
	j = int32(*(*uint8)(unsafe.Add(i, uint64(a))))
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	k = int32(*(*uint8)(unsafe.Add(i, uint64(b))))
	g = j - k
	if g != 0 {
		h = g
		goto b
	}
	d = 1
	f = e - d
	if f != 0 {
		a = a + d
		b = b + d
		e = f
		goto a
	}
	h = 0
b:
	m.StepsLeft = c
	return base.B2i32(h == 0)
}
func Fn16098(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+8) >= m.MaxMem || !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+1)) >= 1<<48 {
		panic(oob{})
	}
	a = int32(*(*uint8)(unsafe.Add(b, uint64(l0+8))))
	return base.B2i32(a == 2)
}
func Fn16147(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b int64
	if guarded && uint64(l0+640) >= m.MaxMem || !guarded && uint64(l0+640)|(m.MemSize.Load()-uint64(l0+640+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(l0+640)))
	if d != 0 {
		b = 0
		m.StepsLeft = a - 1
		Fn427(m, 337059, 1560, b, b)
		c = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn16166(m *base.Module, l0 int64, l1 int32, l2 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn16167(m, l1, l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn16168(m *base.Module, l0 int64, l1 int32, l2 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn16167(m, l1, l2&4294967295)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn16195(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+4) >= m.MaxMem || !guarded && uint64(l0+4)|(m.MemSize.Load()-uint64(l0+4+4)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, uint64(l0+4)))
	return base.B2i32(a != -1)
}
func Fn16198(m *base.Module) int32 {
	e := m.M
	var a, b, f int64
	var c, d int32
	if !guarded && m.MemSize.Load() < uint64(_consts[447]) {
		panic(oob{})
	}
	a = int64(*(*uint8)(unsafe.Add(e, _consts[448])))
	if uint64(a) <= 45 {
		b = 0
		if guarded && uint64(a<<3+12093280) >= m.MaxMem || !guarded && uint64(a<<3+12093280)|(m.MemSize.Load()-uint64(a<<3+12093280+8)) >= 1<<48 {
			panic(oob{})
		}
		f = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(e, uint64(a<<3+12093280))), base.Ui64(b), base.Ui64(int64(1025736))))
		if f == b {
			c = 0
		} else {
			c = -16
		}
		d = c
	} else {
		d = -22
	}
	return d
}
func Fn16214(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	m.StepsLeft = a - 1
	c = Fn16160(m, l0)
	b = m.M
	a = m.StepsLeft
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(l2))) = uint8(base.B2i32(uint64(l1) <= uint64(c)))
	m.StepsLeft = a
	return 0
}
func Fn16216(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32 {
	return 0
}
func Fn16217(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+1136) >= m.MaxMem || !guarded && uint64(l0+1136)|(m.MemSize.Load()-uint64(l0+1136+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+1136)))
	return a
}
func Fn16218(m *base.Module, l0 int64, l1 int32, l2 int32) int32 {
	return 0
}
func Fn16222(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	return -95
}
func Fn16236(m *base.Module) int32 {
	return 3
}
func Fn16252(m *base.Module, l0 int64, l1 int64) int64 {
	return -1
}
func Fn16255(m *base.Module, l0 int64) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var h, a, d, e, i, f, j, g, k, l int64
	var n, o, p, q int32
	h = m.G0
	a = h - 128
	m.G0 = a
	d = m.G1
	if guarded && uint64(d+12) >= m.MaxMem || !guarded && uint64(d+12)|(m.MemSize.Load()-uint64(d+12+4)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int32)(unsafe.Add(b, uint64(d+12)))
	if !guarded && uint64(d+1504)|(m.MemSize.Load()-uint64(d+1504+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(b, uint64(d+1504)))
	if guarded && uint64(e+24) >= m.MaxMem || !guarded && uint64(e+24)|(m.MemSize.Load()-uint64(e+24+4)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int32)(unsafe.Add(b, uint64(e+24)))
	p = *(*int32)(unsafe.Add(b, uint64(d+1104)))
	m.StepsLeft = c - 1
	i = Fn426(m, 0)
	b = m.M
	c = m.StepsLeft
	f = 2318531
	m.StepsLeft = c - 1
	j = Fn16404(m, f, 1026781)
	b = m.M
	c = m.StepsLeft
	g = 1026780
	if guarded && uint64(a+112) >= m.MaxMem || !guarded && uint64(a+112)|(m.MemSize.Load()-uint64(a+112+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(a+112))) = g
	if guarded && uint64(a+104) >= m.MaxMem || !guarded && uint64(a+104)|(m.MemSize.Load()-uint64(a+104+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(a+104))) = 166214
	if guarded && uint64(a+96) >= m.MaxMem || !guarded && uint64(a+96)|(m.MemSize.Load()-uint64(a+96+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(a+96))) = f
	if guarded && uint64(a+88) >= m.MaxMem || !guarded && uint64(a+88)|(m.MemSize.Load()-uint64(a+88+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint32)(unsafe.Add(b, uint64(a+88))) = uint32(j)
	if guarded && uint64(a+80) >= m.MaxMem || !guarded && uint64(a+80)|(m.MemSize.Load()-uint64(a+80+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(a+80))) = 2318466
	if guarded && uint64(a+72) >= m.MaxMem || !guarded && uint64(a+72)|(m.MemSize.Load()-uint64(a+72+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(a+72))) = i
	if guarded && uint64(a - -64) >= m.MaxMem || !guarded && uint64(a - -64)|(m.MemSize.Load()-uint64(a - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(a - -64))) = g
	if guarded && uint64(a+56) >= m.MaxMem || !guarded && uint64(a+56)|(m.MemSize.Load()-uint64(a+56+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(a+56))) = d + 1528
	if guarded && uint64(a+48) >= m.MaxMem || !guarded && uint64(a+48)|(m.MemSize.Load()-uint64(a+48+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(a+48))) = p
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(a)+44)) = o
	*(*int32)(unsafe.Add(b, uint64(a)+40)) = n
	*(*int64)(unsafe.Add(b, uint64(a)+32)) = l0
	m.StepsLeft = c - 1
	Fn1568(m, 1026722, a+32)
	b = m.M
	c = m.StepsLeft
	if !guarded && m.MemSize.Load() < uint64(_consts[449]) {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(b, _consts[450]))
	if k != 0 {
		m.StepsLeft = c - 1
		l = Fn426(m, 1)
		b = m.M
		c = m.StepsLeft
		*(*int64)(unsafe.Add(b, uint64(a)+24)) = l
		*(*int64)(unsafe.Add(b, uint64(a)+16)) = l0
		m.StepsLeft = c - 1
		Fn1568(m, 1026783, a+16)
		b = m.M
		c = m.StepsLeft
	} else {
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[451]) {
		panic(oob{})
	}
	q = int32(*(*uint8)(unsafe.Add(b, _consts[452])))
	if q != 0 {
		*(*int64)(unsafe.Add(b, uint64(a)+8)) = 12124544
		*(*int64)(unsafe.Add(b, uint64(a))) = l0
		m.StepsLeft = c - 1
		Fn1568(m, 1026789, a)
		b = m.M
		c = m.StepsLeft
	} else {
	}
	m.StepsLeft = c - 1
	Fn780(m, l0, d)
	b = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn2594(m, l0, d)
	b = m.M
	c = m.StepsLeft
	m.G0 = a + 128
	m.StepsLeft = c - 1
	Fn200(m, 0, l0)
	b = m.M
	c = m.StepsLeft
	m.StepsLeft = c
	return
}
func Fn16256(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j int32
	var d, e, c, f, g, h int64
	if l0 == 0 {
		goto b
	}
	if guarded && uint64(l0+16) >= m.MaxMem || !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(b, uint64(l0+16)))
	if e == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3084(m, e)
	b = m.M
	a = m.StepsLeft
	if guarded {
		if uint64(l0+16) >= m.MaxMem {
			panic(oob{})
		}
	}
	c = l0 + 16
	f = base.I64_extend_i32_u(int32(1)) & 7
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = 0
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(c))) = g
	h = f - 1
	if h != g {
		c = c + 24
		f = h
		goto c
	}
a:
	m.StepsLeft = a
	return
b:
	if !guarded && m.MemSize.Load() < uint64(_consts[453]) {
		panic(oob{})
	}
	i = int32(*(*uint8)(unsafe.Add(b, _consts[454])))
	if i != 0 {
		goto a
	}
	j = 1
	*(*uint8)(unsafe.Add(b, _consts[454])) = uint8(j)
	d = 0
	m.StepsLeft = a - 1
	Fn427(m, 531994, 232, d, d)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn16307(m *base.Module, l0 int64, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	_ = b
	m.StepsLeft = a - 1
	b = Fn16304(m, l0, l1, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn16308(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int64
	var e int32
	c = 12086008
	m.StepsLeft = a - 1
	Fn1513(m, c)
	b = m.M
	a = m.StepsLeft
	if !guarded && m.MemSize.Load() < uint64(_consts[352]) {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(b, _consts[353]))
	m.StepsLeft = a - 1
	e = Fn12187(m, d, 2318168)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1519(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return e
}
func Fn16311(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn13123(m, l0, 8624)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn16365(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+4) >= m.MaxMem || !guarded && uint64(l0+4)|(m.MemSize.Load()-uint64(l0+4+4)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, uint64(l0+4)))
	return a & 16777216
}
func Fn16425(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c int64
	var f, g, h, i, j int32
	d = 1030963
	e = m.G0
	c = e - 16
	m.G0 = c
	f = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[455]) {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, _consts[456])) = uint8(f)
	m.StepsLeft = a - 1
	g = Fn16397(m, d, 1030923)
	b = m.M
	a = m.StepsLeft
	if g == 0 {
		m.StepsLeft = a - 1
		Fn1568(m, 1030928, 0)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, _consts[457])) = 0
	} else {
		m.StepsLeft = a - 1
		h = Fn16397(m, d, 1030963)
		b = m.M
		a = m.StepsLeft
		if h == 0 {
			m.StepsLeft = a - 1
			Fn1568(m, 1030969, 0)
			b = m.M
			a = m.StepsLeft
			i = 1
			*(*uint8)(unsafe.Add(b, _consts[456])) = uint8(i)
			*(*int32)(unsafe.Add(b, _consts[457])) = 2
		} else {
			m.StepsLeft = a - 1
			j = Fn16397(m, d, 1031005)
			b = m.M
			a = m.StepsLeft
			if j == 0 {
				m.StepsLeft = a - 1
				Fn1568(m, 1031012, 0)
				b = m.M
				a = m.StepsLeft
				*(*int32)(unsafe.Add(b, _consts[457])) = 1
			} else {
				if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
					panic(oob{})
				}
				*(*int64)(unsafe.Add(b, uint64(c))) = d
				m.StepsLeft = a - 1
				Fn1568(m, 1031049, c)
				b = m.M
				a = m.StepsLeft
				*(*int32)(unsafe.Add(b, _consts[457])) = 0
			}
		}
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return 0
}
func Fn17601(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 68
	return l3 << 8
}
func Fn17602(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 67
	return l3 << 8
}
func Fn17603(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 66
	return l3 << 8
}
func Fn17604(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 65
	return l3 << 8
}
func Fn17605(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 64
	return l3 << 8
}
func Fn17606(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 63
	return l3 << 8
}
func Fn17607(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 62
	return l3 << 8
}
func Fn17608(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 61
	return l3 << 8
}
func Fn17609(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 60
	return l3 << 8
}
func Fn17610(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 59
	return l3 << 8
}
func Fn17611(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 58
	return l3 << 8
}
func Fn17612(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 57
	return l3 << 8
}
func Fn17613(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 56
	return l3 << 8
}
func Fn17614(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 55
	return l3 << 8
}
func Fn17615(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 54
	return l3 << 8
}
func Fn17616(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 53
	return l3 << 8
}
func Fn17617(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 52
	return l3 << 8
}
func Fn17618(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 51
	return l3 << 8
}
func Fn17619(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 50
	return l3 << 8
}
func Fn17620(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 49
	return l3 << 8
}
func Fn17621(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 48
	return l3 << 8
}
func Fn17622(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 47
	return l3 << 8
}
func Fn17623(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 46
	return l3 << 8
}
func Fn17624(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 45
	return l3 << 8
}
func Fn17625(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 44
	return l3 << 8
}
func Fn17626(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 43
	return l3 << 8
}
func Fn17627(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 42
	return l3 << 8
}
func Fn17628(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 41
	return l3 << 8
}
func Fn17629(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 40
	return l3 << 8
}
func Fn17630(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 39
	return l3 << 8
}
func Fn17631(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 38
	return l3 << 8
}
func Fn17632(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 37
	return l3 << 8
}
func Fn17633(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 36
	return l3 << 8
}
func Fn17634(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 35
	return l3 << 8
}
func Fn17635(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 34
	return l3 << 8
}
func Fn17636(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 33
	return l3 << 8
}
func Fn17637(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 32
	return l3 << 8
}
func Fn17638(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 31
	return l3 << 8
}
func Fn17639(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 30
	return l3 << 8
}
func Fn17640(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 29
	return l3 << 8
}
func Fn17641(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 28
	return l3 << 8
}
func Fn17642(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 27
	return l3 << 8
}
func Fn17643(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 26
	return l3 << 8
}
func Fn17644(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 25
	return l3 << 8
}
func Fn17645(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 24
	return l3 << 8
}
func Fn17646(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 23
	return l3 << 8
}
func Fn17647(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 22
	return l3 << 8
}
func Fn17648(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 21
	return l3 << 8
}
func Fn17649(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 20
	return l3 << 8
}
func Fn17650(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 19
	return l3 << 8
}
func Fn17651(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 18
	return l3 << 8
}
func Fn17652(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 17
	return l3 << 8
}
func Fn17653(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 16
	return l3 << 8
}
func Fn17654(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 15
	return l3 << 8
}
func Fn17655(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 14
	return l3 << 8
}
func Fn17656(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 13
	return l3 << 8
}
func Fn17657(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 12
	return l3 << 8
}
func Fn17658(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 11
	return l3 << 8
}
func Fn17659(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 10
	return l3 << 8
}
func Fn17660(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 9
	return l3 << 8
}
func Fn17661(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 8
	return l3 << 8
}
func Fn17662(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 7
	return l3 << 8
}
func Fn17663(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 6
	return l3 << 8
}
func Fn17664(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 5
	return l3 << 8
}
func Fn17665(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 4
	return l3 << 8
}
func Fn17666(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 3
	return l3 << 8
}
func Fn17667(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 2
	return l3 << 8
}
func Fn17668(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 1
	return l3 << 8
}
func Fn17669(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+int64(_consts[458]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1)+uint64(_consts[459]))) = 0
	return l3 << 8
}
func Fn17670(m *base.Module, l0 int64, l1 int64, l2 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	m.T0[int64(9678)].(func(*base.Module, int64, int64, int64))(m, l0, l1, l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn17675(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = m.T0[int64(9677)].(func(*base.Module, int64, int64) int32)(m, l0, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn17676(m *base.Module, l0 int64, l1 int64) {
	var S uint32
	c := m.StepsLeft
	a := m.M
	var w, h, x, y, z, r, A, l, s, n, i, B int32
	var o, t, C, D, e, f, T, U, E, F, j, d, G, V, u, p int64
	var q, v, W, H, k, X, g, b, I, J, K, L, N, O, P, Q int64
	var R, Y int64
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[460]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+uint64(_consts[461]))) = l1
	w = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[462]) {
		panic(oob{})
	}
	o = int64(atomic.LoadUint64((*uint64)(unsafe.Add(a, _consts[463]))))
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[464]))) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(a, uint64(l0)+uint64(_consts[465])))
	if o == t {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+uint64(_consts[465]))) = o
	if 1024 < uint64(o-t) {
		s = w
		goto c
	}
	C = t
	h = w
f:
	S++
	if S&2047 == 0 {
		base.SpinRelax()
	}
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	D = 1
	e = C + D
	if guarded && uint64(e&1023<<3) >= m.MaxMem || !guarded && uint64(e&1023<<3)|(m.MemSize.Load()-uint64(e&1023<<3+int64(_consts[466]))) >= 1<<48 {
		panic(oob{})
	}
	f = int64(atomic.LoadUint64((*uint64)(unsafe.Add(a, uint64(e&1023<<3)+uint64(_consts[467])))))
	T = base.I64_rem_u_s(int64(uint64(e)>>10), int64(4095))
	if int64(uint64(f)>>52) != T+D {
		s = h
		goto c
	}
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[468]))) >= 1<<48 {
		panic(oob{})
	}
	U = int64(*(*uint16)(unsafe.Add(a, uint64(l0)+uint64(_consts[469]))))
	if U == int64(uint64(f)>>36)&65535 {
		l = h
		goto e
	}
	E = 68719476735
	F = f & E
	if F == E {
		s = h
		goto c
	}
	if guarded && uint64(l0+526608+f&16383<<1) >= m.MaxMem || !guarded && uint64(l0+526608+f&16383<<1)|(m.MemSize.Load()-uint64(l0+526608+f&16383<<1+2)) >= 1<<48 {
		panic(oob{})
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint64(l0+526608+f&16383<<1))))
	if x == 0 {
		l = h
		goto e
	}
	y = 0
	z = x
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	j = base.I64_extend_i32_u(z-1) & 65535
	d = l0 + 263944 + j<<4
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	G = *(*int64)(unsafe.Add(a, uint64(d)))
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+16)) >= 1<<48 {
		panic(oob{})
	}
	V = *(*int64)(unsafe.Add(a, uint64(d)+8))
	if F<<12 == G<<12+V {
		goto h
	}
	r = y
i:
	if guarded && uint64(l0+559376+j<<1) >= m.MaxMem || !guarded && uint64(l0+559376+j<<1)|(m.MemSize.Load()-uint64(l0+559376+j<<1+2)) >= 1<<48 {
		panic(oob{})
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint64(l0+559376+j<<1))))
	if A != 0 {
		y = r
		z = A
		goto g
	}
	l = h | r
e:
	if e != o {
		C = e
		h = l
		goto f
	}
	B = l
j:
	if B&1 == 0 {
		goto b
	}
	R = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, _consts[470])), base.Ui64(int64(1))))
	Y = *(*int64)(unsafe.Add(a, uint64(l0)+uint64(_consts[471])))
	if R != Y {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+uint64(_consts[471]))) = R + 1
b:
	m.StepsLeft = c
	return
c:
	if guarded {
		if uint64(l0)+uint64(_consts[472]) >= m.MaxMem {
			panic(oob{})
		}
	}
	u = 0
	n = s
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	p = l0 + u
	q = p + 263944
	if !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, uint64(q)))
	if v == -1 {
		i = n
		goto d
	}
	if !guarded && uint64(p+263952)|(m.MemSize.Load()-uint64(p+263952+8)) >= 1<<48 {
		panic(oob{})
	}
	W = *(*int64)(unsafe.Add(a, uint64(p+263952)))
	H = int64(uint64(W)>>12) + v
	k = H & 1023 << 6
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+int64(_consts[473]))) >= 1<<48 {
		panic(oob{})
	}
	X = *(*int64)(unsafe.Add(a, uint64(k)+uint64(_consts[474])))
	if X != 0 {
		goto a
	}
	g = H & 4503599627370495
	b = k + 12137856
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+16)) >= 1<<48 {
		panic(oob{})
	}
	I = *(*int64)(unsafe.Add(a, uint64(b)+8))
	if base.B2i32(g == int64(uint64(I)>>24))&base.B2i32(I&16777215 != 0) != 0 {
		goto a
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+24)) >= 1<<48 {
		panic(oob{})
	}
	J = *(*int64)(unsafe.Add(a, uint64(b)+16))
	if base.B2i32(g == int64(uint64(J)>>24))&base.B2i32(J&16777215 != 0) != 0 {
		goto a
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+32)) >= 1<<48 {
		panic(oob{})
	}
	K = *(*int64)(unsafe.Add(a, uint64(b)+24))
	if base.B2i32(g == int64(uint64(K)>>24))&base.B2i32(K&16777215 != 0) != 0 {
		goto a
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+40)) >= 1<<48 {
		panic(oob{})
	}
	L = *(*int64)(unsafe.Add(a, uint64(b)+32))
	if base.B2i32(g == int64(uint64(L)>>24))&base.B2i32(L&16777215 != 0) != 0 {
		goto a
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+48)) >= 1<<48 {
		panic(oob{})
	}
	N = *(*int64)(unsafe.Add(a, uint64(b)+40))
	if base.B2i32(g == int64(uint64(N)>>24))&base.B2i32(N&16777215 != 0) != 0 {
		goto a
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+56)) >= 1<<48 {
		panic(oob{})
	}
	O = *(*int64)(unsafe.Add(a, uint64(b)+48))
	if base.B2i32(g == int64(uint64(O)>>24))&base.B2i32(O&16777215 != 0) != 0 {
		goto a
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+64)) >= 1<<48 {
		panic(oob{})
	}
	P = *(*int64)(unsafe.Add(a, uint64(b)+56))
	if int64(uint64(P)>>24) != g {
		i = n
		goto d
	}
	if P&16777215 == 0 {
		i = n
		goto d
	}
a:
	*(*int64)(unsafe.Add(a, uint64(q))) = v | int64(-9223372036854775807-1)
	i = 1
d:
	Q = u + 16
	if Q != 262144 {
		u = Q
		n = i
		goto k
	}
	B = i
	goto j
h:
	*(*int64)(unsafe.Add(a, uint64(d))) = G | int64(-9223372036854775807-1)
	r = 1
	goto i
}
func Fn17952(m *base.Module, l0 int64, l1 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0-l1) >= m.MaxMem || !guarded && uint64(l0-l1)|(m.MemSize.Load()-uint64(l0-l1+1)) >= 1<<48 {
		panic(oob{})
	}
	a = int32(*(*uint8)(unsafe.Add(b, uint64(l0-l1))))
	return a
}
func Fn17976(m *base.Module, l0 int64, l1 int64, l2 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	m.T0[int64(9676)].(func(*base.Module, int64, int64, int64))(m, l0, l1, l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn17978(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	m.T0[int64(9674)].(func(*base.Module, int64, int64))(m, l0, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn17979(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = m.T0[int64(9673)].(func(*base.Module, int64, int64) int32)(m, l0, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn18170(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn16475(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
