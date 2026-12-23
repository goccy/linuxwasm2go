//go:build !(linux || darwin) || !arm64 && !amd64

package p115

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "github.com/goccy/linuxwasm2go/p114"
	"sync/atomic"
	"unsafe"
)

func Fn107(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	return 0
}
func Fn124(m *base.Module, l0 int64) int32 {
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
	f = Fn15708(m, l0, a+8)
	c = m.M
	b = m.StepsLeft
	d = *(*int64)(unsafe.Add(c, uint64(a)+8))
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+1)) >= 1<<48 {
		panic(oob{})
	}
	h = int32(*(*uint8)(unsafe.Add(c, uint64(d))))
	if h == 44 {
		m.StepsLeft = b - 1
		g = Fn15708(m, d+1, 0)
		c = m.M
		b = m.StepsLeft
		if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(c, _consts[1])) = g
		*(*int64)(unsafe.Add(c, _consts[2])) = f
	} else {
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return 0
}
func Fn129(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn2909(m, 0, 0, 1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn180(m *base.Module, l0 int64, l1 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, l, b, e, n, i, o, d, j, f, g int64
	var p, k int32
	h = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[3]) {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = c - 1
	b = Fn3269(m, l, 4197568, 32)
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
	*(*int64)(unsafe.Add(a, uint64(b))) = 1880
	if !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+16))) = 1881
	e = 24
	if !guarded && uint64(b+e)|(m.MemSize.Load()-uint64(b+e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+e))) = 58
	*(*int64)(unsafe.Add(a, uint64(b+8))) = 1882
	if guarded && uint64(l1+e) >= m.MaxMem || !guarded && uint64(l1+e)|(m.MemSize.Load()-uint64(l1+e+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, uint64(l1+e)))
	if n != 0 {
		goto d
	}
e:
	if !guarded && m.MemSize.Load() < uint64(_consts[5]) {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = c - 1
	d = Fn3251(m, o, 3520)
	a = m.M
	c = m.StepsLeft
	if d != 0 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn3244(m, b)
	a = m.M
	c = m.StepsLeft
	goto b
d:
	i = 0
	m.StepsLeft = c - 1
	Fn322(m, 268872, 62, i, i)
	a = m.M
	c = m.StepsLeft
	goto e
f:
	j = l1 + 24
	*(*int64)(unsafe.Add(a, uint64(j))) = d
	m.StepsLeft = c - 1
	Fn1319(m, d+56)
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
func Fn209(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn245(m, 0)
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn238(m *base.Module, l0 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn243(m)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn239(m *base.Module, l0 int64) int64 {
	return -38
}
func Fn274(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn272(m, l0-1040)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn281(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn279(m, l0-1040)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn293(m *base.Module, l0 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, f, e, k, g, h, i, d, l, n, o int64
	var p, q, r, s, t, u, v int32
	c = l0 - 2176
	if guarded && uint64(c+1712) >= m.MaxMem || !guarded && uint64(c+1712)|(m.MemSize.Load()-uint64(c+1712+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(a, uint64(c+1712)))
	if j == 0 {
	} else {
		if !guarded && m.MemSize.Load() < uint64(_consts[7]) {
			panic(oob{})
		}
		p = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
		if p != 0 {
		} else {
			q = 1
			*(*uint8)(unsafe.Add(a, _consts[8])) = uint8(q)
			f = 0
			m.StepsLeft = b - 1
			Fn322(m, 138211, 536, f, f)
			a = m.M
			b = m.StepsLeft
		}
	}
	e = c + 864
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, uint64(e)))
	*(*int64)(unsafe.Add(a, uint64(e))) = 0
	m.StepsLeft = b - 1
	Fn3244(m, k)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(c+2248)|(m.MemSize.Load()-uint64(c+2248+4)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int32)(unsafe.Add(a, uint64(c+2248)))
	if r == 0 {
	} else {
		if !guarded && m.MemSize.Load() < uint64(_consts[9]) {
			panic(oob{})
		}
		s = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
		if s != 0 {
		} else {
			t = 1
			*(*uint8)(unsafe.Add(a, _consts[7])) = uint8(t)
			g = 0
			m.StepsLeft = b - 1
			Fn322(m, 138211, 553, g, g)
			a = m.M
			b = m.StepsLeft
		}
	}
	if guarded && uint64(c+46) >= m.MaxMem || !guarded && uint64(c+46)|(m.MemSize.Load()-uint64(c+46+1)) >= 1<<48 {
		panic(oob{})
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint64(c+46))))
	if u&32 != 0 {
		v = int32(*(*uint8)(unsafe.Add(a, uint64(c+46))))
		if v&32 == 0 {
			h = 0
			m.StepsLeft = b - 1
			Fn322(m, 151665, 85, h, h)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		i = c + 1312
		d = *(*int64)(unsafe.Add(a, uint64(i)))
		if d != 0 {
			*(*int64)(unsafe.Add(a, uint64(i))) = 0
			if guarded && uint64(d+104) >= m.MaxMem || !guarded && uint64(d+104)|(m.MemSize.Load()-uint64(d+104+8)) >= 1<<48 {
				panic(oob{})
			}
			l = *(*int64)(unsafe.Add(a, uint64(d+104)))
			m.StepsLeft = b - 1
			Fn3244(m, l)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn3244(m, d)
			a = m.M
			b = m.StepsLeft
		} else {
		}
	} else {
	}
	n = *(*int64)(unsafe.Add(a, uint64(c+992)))
	m.StepsLeft = b - 1
	Fn308(m, n)
	a = m.M
	b = m.StepsLeft
	if !guarded && m.MemSize.Load() < uint64(_consts[10]) {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	Fn3274(m, o, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn294(m *base.Module, l0 int64) int32 {
	return 0
}
func Fn331(m *base.Module, l0 int64, l1 int64) int32 {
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
	h = Fn15896(m, l0, 4096, 150776, a)
	d = m.M
	b = m.StepsLeft
	m.G0 = a + e
	m.StepsLeft = b
	return h
}
func Fn384(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	b := m.M
	var a int64
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l1)))
	return base.B2i32(a == l2)
}
func Fn460(m *base.Module, l0 int64) {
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
	q = Fn1365(m, p)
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
	B = Fn452(m, l, l0, b, 0)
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
	C = Fn930(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if C != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn923(m, b)
	a = m.M
	c = m.StepsLeft
c:
	y = *(*int64)(unsafe.Add(a, uint64(b+1616)))
	m.StepsLeft = c - 1
	Fn1368(m, y, q)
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
func Fn487(m *base.Module, l0 int64) int64 {
	return -4
}
func Fn508(m *base.Module, l0 int64) int64 {
	return 0
}
func Fn546(m *base.Module, l0 int64, l1 int64) int32 {
	return -22
}
func Fn547(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	return -22
}
func Fn588(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn589(m, l0, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn590(m *base.Module, l0 int64) {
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
	l = Fn1365(m, j)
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
		o = Fn894(m, n, 3, 0)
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
	Fn1368(m, j, l)
	b = m.M
	c = m.StepsLeft
	m.StepsLeft = c
	return
}
func Fn596(m *base.Module, l0 int64) int32 {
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
	k = Fn574(m, l0, 1, c+8)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, uint64(l0)))
	if e&4 == 0 {
		goto a
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[12]) {
		panic(oob{})
	}
	l = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if l != 0 {
		goto a
	}
	n = 1
	*(*uint8)(unsafe.Add(a, _consts[13])) = uint8(n)
	f = 0
	m.StepsLeft = b - 1
	Fn322(m, 146685, 924, f, f)
	a = m.M
	b = m.StepsLeft
a:
	j = *(*int64)(unsafe.Add(a, uint64(l0)))
	if base.I32_wrap_i64(j)&1 != 0 {
		goto b
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[14]) {
		panic(oob{})
	}
	o = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if o != 0 {
		goto b
	}
	p = 1
	*(*uint8)(unsafe.Add(a, _consts[15])) = uint8(p)
	g = 0
	m.StepsLeft = b - 1
	Fn322(m, 146685, 809, g, g)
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
	Fn163(m)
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
func Fn599(m *base.Module, l0 int64) {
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
	o = Fn574(m, l0, 3, c+8)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, uint64(l0)))
	if e&4 == 0 {
		goto a
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[12]) {
		panic(oob{})
	}
	p = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if p != 0 {
		goto a
	}
	q = 1
	*(*uint8)(unsafe.Add(a, _consts[13])) = uint8(q)
	g = 0
	m.StepsLeft = b - 1
	Fn322(m, 146685, 924, g, g)
	a = m.M
	b = m.StepsLeft
a:
	j = int32(uint32(base.I32_wrap_i64(e))>>5) & 65535
	if j != 65535 {
		goto e
	}
	k = 65535
	if !guarded && m.MemSize.Load() < uint64(_consts[16]) {
		panic(oob{})
	}
	r = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if r != 0 {
		f = k
		goto b
	}
	s = 1
	*(*uint8)(unsafe.Add(a, _consts[17])) = uint8(s)
	m.StepsLeft = b - 1
	Fn322(m, 146685, 4550, 148056, 0)
	a = m.M
	b = m.StepsLeft
	f = k
b:
	n = *(*int64)(unsafe.Add(a, uint64(l0)))
	if base.I32_wrap_i64(n)&1 != 0 {
		goto c
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[14]) {
		panic(oob{})
	}
	t = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if t != 0 {
		goto c
	}
	u = 1
	*(*uint8)(unsafe.Add(a, _consts[15])) = uint8(u)
	h = 0
	m.StepsLeft = b - 1
	Fn322(m, 146685, 809, h, h)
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
	Fn163(m)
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
func Fn611(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn610(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn637(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn3244(m, l0-8)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn640(m *base.Module, l0 int64) {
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
	if guarded && uint64(f<<3+11969776) >= m.MaxMem || !guarded && uint64(f<<3+11969776)|(m.MemSize.Load()-uint64(f<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, uint64(f<<3+11969776)))
	e = p + 115584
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
	if guarded && uint64(g<<3+11969776) >= m.MaxMem || !guarded && uint64(g<<3+11969776)|(m.MemSize.Load()-uint64(g<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(g<<3+11969776)))
	if guarded && uint64(h+91064) >= m.MaxMem || !guarded && uint64(h+91064)|(m.MemSize.Load()-uint64(h+91064+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, uint64(h+91064)))
	if k == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn895(m, k)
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
	Fn163(m)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b
	return
b:
	m.G2 = j
	goto c
}
func Fn641(m *base.Module, l0 int64) {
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
	if guarded && uint64(f<<3+11969776) >= m.MaxMem || !guarded && uint64(f<<3+11969776)|(m.MemSize.Load()-uint64(f<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(a, uint64(f<<3+11969776)))
	e = q + 115584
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
	if guarded && uint64(g<<3+11969776) >= m.MaxMem || !guarded && uint64(g<<3+11969776)|(m.MemSize.Load()-uint64(g<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(g<<3+11969776)))
	if guarded && uint64(h+91064) >= m.MaxMem || !guarded && uint64(h+91064)|(m.MemSize.Load()-uint64(h+91064+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, uint64(h+91064)))
	if l == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn895(m, l)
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
	Fn163(m)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b
	return
b:
	m.G2 = k
	goto c
}
func Fn644(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn648(m *base.Module, l0 int32, l1 int32) int32 {
	return 1
}
func Fn681(m *base.Module, l0 int32, l1 int64) int64 {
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
func Fn773(m *base.Module, l0 int32) int32 {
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
	Fn1320(m, 11817648)
	a = m.M
	b = m.StepsLeft
	C = 1675096
	if !guarded && m.MemSize.Load() < uint64(_consts[18]) {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(a, _consts[19]))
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
	if !guarded && m.MemSize.Load() < uint64(_consts[22]) {
		panic(oob{})
	}
	w = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if w != 0 {
		g = p
		goto a
	}
	x = 1
	*(*uint8)(unsafe.Add(a, _consts[23])) = uint8(x)
	s = 0
	m.StepsLeft = b - 1
	Fn322(m, 151665, 946, s, s)
	a = m.M
	b = m.StepsLeft
	g = p
a:
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, uint64(c)))
	if v != 1675096 {
		c = v
		l = g
		goto e
	}
	q = g
h:
	m.StepsLeft = b - 1
	Fn1323(m, 11817648)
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
		f = 11815064
		goto c
	}
	m.StepsLeft = b - 1
	F = Fn1269(m, 1)
	a = m.M
	b = m.StepsLeft
	f = F
c:
	m.StepsLeft = b - 1
	j = Fn1269(m, 1)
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
	if !guarded && m.MemSize.Load() < uint64(_consts[20]) {
		panic(oob{})
	}
	I = *(*int64)(unsafe.Add(a, _consts[21]))
	if I&u == 0 {
		goto j
	}
k:
	K = *(*int64)(unsafe.Add(a, uint64(h)))
	m.StepsLeft = b - 1
	A = Fn922(m, K, d+8)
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
	k = Fn1269(m, 1)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+8)) >= 1<<48 {
		panic(oob{})
	}
	J = *(*int64)(unsafe.Add(a, uint64(k)))
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = J
	goto k
}
func Fn778(m *base.Module, l0 int64) {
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
	l = Fn1365(m, j)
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
		o = Fn894(m, n, 3, 0)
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
	Fn1368(m, j, l)
	b = m.M
	c = m.StepsLeft
	m.StepsLeft = c
	return
}
func Fn804(m *base.Module, l0 int64, l1 int64) int32 {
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
	if !guarded && m.MemSize.Load() < uint64(_consts[24]) {
		panic(oob{})
	}
	F = *(*int32)(unsafe.Add(a, _consts[25]))
	if F == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1345(m, l0)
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
	Fn1351(m, l0)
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
	Fn322(m, 151781, 24, 151828, h)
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
	Fn322(m, 151781, 24, 151828, g)
	a = m.M
	b = m.StepsLeft
	z = -17
	goto g
f:
	r = e
	o = w
	goto a
}
func Fn838(m *base.Module, l0 int64) {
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
	f = Fn808(m, 11817808, 1, c)
	b = m.M
	a = m.StepsLeft
	if !guarded && m.MemSize.Load() < uint64(_consts[24]) {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, _consts[25])) = 6
	m.StepsLeft = a - 1
	Fn555(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn9608(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	g = Fn808(m, 11817984, c, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn830(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn9699(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1400(m, 152284, 0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1447(m, 4, 0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn207(m, c)
	b = m.M
	a = m.StepsLeft
	m.G0 = d + 16
	m.StepsLeft = a
	return
}
func Fn855(m *base.Module) {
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
	r = Fn1785(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	l = Fn1365(m, 11818032)
	b = m.M
	a = m.StepsLeft
	s = 1676312
	if !guarded && m.MemSize.Load() < uint64(_consts[26]) {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(b, _consts[27]))
	if n == s {
		goto d
	}
	d = n - 16
	if d != 0 {
		goto e
	}
d:
	m.StepsLeft = a - 1
	Fn1368(m, 11818032, l)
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
	Fn1368(m, 11818032, l)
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
	Fn1241(m, c+8, 0)
	b = m.M
	a = m.StepsLeft
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	u = Fn1242(m, 1676352, c+8, 2)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	j = Fn1365(m, 11818032)
	b = m.M
	a = m.StepsLeft
	v = 1676312
	o = *(*int64)(unsafe.Add(b, _consts[27]))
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
	Fn1368(m, 11818032, j)
	b = m.M
	a = m.StepsLeft
	if uint64(i) <= uint64(w) {
		goto c
	}
	m.StepsLeft = a - 1
	Fn921(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	k = Fn1365(m, 11818032)
	b = m.M
	a = m.StepsLeft
	x = 1676312
	p = *(*int64)(unsafe.Add(b, _consts[27]))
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
	Fn1368(m, 11818032, k)
	b = m.M
	a = m.StepsLeft
	if uint64(y) < uint64(i) {
		goto f
	}
c:
	m.StepsLeft = a - 1
	Fn1222(m, 1676352, c+8)
	b = m.M
	a = m.StepsLeft
	goto b
g:
	m.StepsLeft = a - 1
	Fn1368(m, 11818032, h)
	b = m.M
	a = m.StepsLeft
	goto c
a:
	goto g
}
func Fn886(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn1364(m, l0+72)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn899(m *base.Module, l0 int64, l1 int64) int32 {
	return 0
}
func Fn930(m *base.Module, l0 int64, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn894(m, l0, l1, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn971(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+248) >= m.MaxMem || !guarded && uint64(l0+248)|(m.MemSize.Load()-uint64(l0+248+4)) >= 1<<48 {
		panic(oob{})
	}
	a = int64(*(*int32)(unsafe.Add(b, uint64(l0+248))))
	return a
}
func Fn1056(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn1038(m, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn1069(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	b = 0
	m.StepsLeft = a - 1
	Fn1070(m, l0, b)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn1073(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+24) >= m.MaxMem || !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+24)))
	return a
}
func Fn1075(m *base.Module, l0 int64, l1 int64, l2 int32) {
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
			Fn211(m, e)
			c = m.M
			b = m.StepsLeft
		}
	}
	m.StepsLeft = b
	return
}
func Fn1080(m *base.Module, l0 int64, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+12) >= m.MaxMem || !guarded && uint64(l0+12)|(m.MemSize.Load()-uint64(l0+12+4)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, uint64(l0+12)))
	return a
}
func Fn1086(m *base.Module, l0 int64, l1 int64) int32 {
	return 1
}
func Fn1186(m *base.Module, l0 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn1187(m)
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn1193(m *base.Module, l0 int64, l1 int32) int32 {
	return 1
}
func Fn1206(m *base.Module, l0 int64, l1 int64) int64 {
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
	Fn1366(m, d)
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
	if !guarded && m.MemSize.Load() < uint64(_consts[28]) {
		panic(oob{})
	}
	C = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[29]))))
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
	l = Fn1770(m, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1366(m, d)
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
	if !guarded && m.MemSize.Load() < uint64(_consts[28]) {
		panic(oob{})
	}
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[29]))))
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
	Fn218(m, d)
	a = m.M
	b = m.StepsLeft
	goto f
g:
	m.StepsLeft = b - 1
	Fn163(m)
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
	Fn218(m, d)
	a = m.M
	b = m.StepsLeft
	goto s
t:
	m.StepsLeft = b - 1
	Fn163(m)
	a = m.M
	b = m.StepsLeft
	goto u
}
func Fn1209(m *base.Module, l0 int64, l1 int64) int64 {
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
	Fn1366(m, e)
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
	if !guarded && m.MemSize.Load() < uint64(_consts[28]) {
		panic(oob{})
	}
	K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[29]))))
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
	if !guarded && m.MemSize.Load() < uint64(_consts[28]) {
		panic(oob{})
	}
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[29]))))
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
	l = Fn1770(m, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1366(m, e)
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
	Fn218(m, e)
	a = m.M
	b = m.StepsLeft
	goto w
x:
	m.StepsLeft = b - 1
	Fn163(m)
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
	Fn218(m, e)
	a = m.M
	b = m.StepsLeft
	goto q
r:
	m.StepsLeft = b - 1
	Fn163(m)
	a = m.M
	b = m.StepsLeft
	goto s
}
func Fn1256(m *base.Module, l0 int64, l1 int64, l2 int64) {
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
	d = Fn994(m, l0, c+128)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn1265(m *base.Module, l0 int64, l1 int32) int64 {
	return 11815064
}
func Fn1268(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn3244(m, l0-16)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn1300(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn1301(m, l0, 8)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn1321(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	_ = b
	m.StepsLeft = a - 1
	b = Fn1322(m, l0, 2)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn1397(m *base.Module, l0 int64) {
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
	q = Fn808(m, 11817808, 3, e)
	b = m.M
	a = m.StepsLeft
	if !guarded && m.MemSize.Load() < uint64(_consts[24]) {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, _consts[25])) = 5
	m.StepsLeft = a - 1
	Fn555(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn9608(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	r = Fn808(m, 11817928, e, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn830(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn9699(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1400(m, 152491, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1430(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1447(m, 4, e)
	b = m.M
	a = m.StepsLeft
	m.G2 = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[30]) {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(b, _consts[31]))
	if o == e {
		d = e
	} else {
		p = *(*int64)(unsafe.Add(b, _consts[32]))
		s = *(*int32)(unsafe.Add(b, _consts[25]))
		if 3 < uint32(s) {
			k = 2336
		} else {
			k = 3520
		}
		m.StepsLeft = a - 1
		c = Fn3269(m, p, k, 64)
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
				*(*int64)(unsafe.Add(b, uint64(c))) = 622
				l = 1
				if !guarded && uint64(c+40)|(m.MemSize.Load()-uint64(c+40+4)) >= 1<<48 {
					panic(oob{})
				}
				*(*int32)(unsafe.Add(b, uint64(c+40))) = l
				*(*int64)(unsafe.Add(b, uint64(c+32))) = 0
				*(*int64)(unsafe.Add(b, uint64(c+24))) = 625
				*(*int32)(unsafe.Add(b, uint64(c+16))) = 0
				if !guarded && uint64(c+48)|(m.MemSize.Load()-uint64(c+48+8)) >= 1<<48 {
					panic(oob{})
				}
				*(*int64)(unsafe.Add(b, uint64(c+48))) = 11817968
				t = int32(*(*uint8)(unsafe.Add(b, uint64(c+44))))
				if t == l {
					m.StepsLeft = a - 1
					u = Fn804(m, 11817968, c)
					b = m.M
					a = m.StepsLeft
					h = u
				} else {
					m.StepsLeft = a - 1
					v = Fn801(m, 11817968, c)
					b = m.M
					a = m.StepsLeft
					h = v
				}
				if h == 0 {
					d = c
				} else {
					m.StepsLeft = a - 1
					Fn3244(m, c)
					b = m.M
					a = m.StepsLeft
					d = base.I64_extend_i32_s(h)
				}
			}
		}
	}
	g = 0
	m.StepsLeft = a - 1
	w = Fn803(m, 11817968, g, g)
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
				y = Fn806(m, i, d)
				b = m.M
				a = m.StepsLeft
				n = y
			} else {
				m.StepsLeft = a - 1
				z = Fn802(m, i, d)
				b = m.M
				a = m.StepsLeft
				n = z
			}
			if n != 0 {
				j = 0
				m.StepsLeft = a - 1
				Fn322(m, 152443, 513, j, j)
				b = m.M
				a = m.StepsLeft
			} else {
			}
			if d == 11817864 {
				f = 0
				if !guarded && m.MemSize.Load() < uint64(_consts[33]) {
					panic(oob{})
				}
				*(*int64)(unsafe.Add(b, _consts[34])) = f
				*(*int64)(unsafe.Add(b, _consts[35])) = f
				*(*int64)(unsafe.Add(b, _consts[36])) = f
				*(*int64)(unsafe.Add(b, _consts[37])) = f
				*(*int64)(unsafe.Add(b, _consts[38])) = f
				*(*int64)(unsafe.Add(b, _consts[39])) = f
				*(*int64)(unsafe.Add(b, _consts[40])) = f
				*(*int64)(unsafe.Add(b, _consts[41])) = f
			} else {
				m.StepsLeft = a - 1
				Fn3244(m, d)
				b = m.M
				a = m.StepsLeft
			}
		}
	}
	m.StepsLeft = a - 1
	Fn245(m, 0)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1455(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+168) >= m.MaxMem || !guarded && uint64(l0+168)|(m.MemSize.Load()-uint64(l0+168+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+168)))
	return a
}
func Fn1472(m *base.Module, l0 int64) {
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
		Fn895(m, b)
		c = m.M
		a = m.StepsLeft
	}
	m.StepsLeft = a
	return
}
func Fn1486(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+24) >= m.MaxMem || !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+4)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, uint64(l0+24)))
	return a
}
func Fn1509(m *base.Module, l0 int32, l1 int64) int32 {
	return 2
}
func Fn1539(m *base.Module, l0 int64, l1 int32) int32 {
	return 0
}
func Fn1555(m *base.Module) int32 {
	return 1
}
func Fn1558(m *base.Module, l0 int64) {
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
	l = Fn1365(m, j)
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
		o = Fn894(m, n, 3, 0)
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
	Fn1368(m, j, l)
	b = m.M
	c = m.StepsLeft
	m.StepsLeft = c
	return
}
func Fn1600(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn1591(m, l0, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn1618(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	_ = b
	m.StepsLeft = a - 1
	b = Fn1641(m, 0)
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1620(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn1622(m)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn1681(m *base.Module, l0 int64) int32 {
	return 1
}
func Fn1704(m *base.Module, l0 int64) int64 {
	return l0
}
func Fn1705(m *base.Module, l0 int64) int64 {
	var a int64
	a = base.I64_div_u_s(l0, int64(10000000))
	return a
}
func Fn1706(m *base.Module, l0 int64) int64 {
	return l0 * 10
}
func Fn1717(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn1718(m, l0, l1, 1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn1721(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn1718(m, l0, l1, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn1768(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn1742(m)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn1849(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if !guarded && m.MemSize.Load() < uint64(_consts[42]) {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, _consts[43]))
	return a
}
func Fn1851(m *base.Module, l0 int64) int64 {
	var a int64
	a = base.I64_div_u_s(l0, int64(100))
	return a
}
func Fn1868(m *base.Module, l0 int32, l1 int64) int32 {
	return -22
}
func Fn1871(m *base.Module, l0 int64) int32 {
	return -95
}
func Fn1878(m *base.Module, l0 int64) {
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
	Fn213(m, 67108864)
	c = m.M
	a = m.StepsLeft
a:
	m.StepsLeft = a
	return
b:
	m.G2 = 0
	m.StepsLeft = a - 1
	Fn163(m)
	c = m.M
	a = m.StepsLeft
	goto a
}
func Fn1880(m *base.Module) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn1786(m, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn1882(m *base.Module) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn1786(m, 1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn1907(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn1784(m, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn1908(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn1786(m, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn1909(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn1809(m, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn1916(m *base.Module, l0 int64) int32 {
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
	if c != 2151680 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn164(m)
	a = m.M
	b = m.StepsLeft
	goto b
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn164(m)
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
	if guarded && uint64(p<<3+11969776) >= m.MaxMem || !guarded && uint64(p<<3+11969776)|(m.MemSize.Load()-uint64(p<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	G = *(*int64)(unsafe.Add(a, uint64(p<<3+11969776)))
	d = *(*int64)(unsafe.Add(a, uint64(c)))
	z = 0
	*(*uint8)(unsafe.Add(a, uint64(u))) = uint8(z)
	if guarded && uint64(l0+248) >= m.MaxMem || !guarded && uint64(l0+248)|(m.MemSize.Load()-uint64(l0+248+8)) >= 1<<48 {
		panic(oob{})
	}
	H = *(*int64)(unsafe.Add(a, uint64(l0+248)))
	m.StepsLeft = b - 1
	P = Fn15836(m, l, c+40)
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
	if G+105088 != d {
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
	Fn1748(m, d)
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
	Fn1368(m, K, t)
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
	t = Fn1365(m, D)
	a = m.M
	b = m.StepsLeft
	i = *(*int64)(unsafe.Add(a, uint64(s)))
	if c == i {
		goto i
	}
	E = *(*int64)(unsafe.Add(a, uint64(c)))
	m.StepsLeft = b - 1
	Fn1368(m, E, t)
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
func Fn1919(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn1785(m)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn1923(m *base.Module, l0 int32, l1 int64) int32 {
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
		if !guarded && m.MemSize.Load() < uint64(_consts[44]) {
			panic(oob{})
		}
		c = *(*int32)(unsafe.Add(b, _consts[45]))
		if c&1 != 0 {
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				m.StepsLeft = a - 1
				Fn164(m)
				b = m.M
				a = m.StepsLeft
				d = *(*int32)(unsafe.Add(b, _consts[45]))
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
		if !guarded && m.MemSize.Load() < uint64(_consts[46]) {
			panic(oob{})
		}
		g = *(*int64)(unsafe.Add(b, _consts[47]))
		if !guarded && m.MemSize.Load() < uint64(_consts[48]) {
			panic(oob{})
		}
		h = int64(*(*uint32)(unsafe.Add(b, _consts[49])))
		if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+16)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(b, uint64(l1)+8)) = h
		*(*int64)(unsafe.Add(b, uint64(l1))) = g
		f = *(*int32)(unsafe.Add(b, _consts[45]))
		if f != e {
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return 0
}
func Fn1926(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn1786(m, 1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn1928(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn1786(m, 2)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn1944(m *base.Module, l0 int32, l1 int64) int32 {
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
	e = Fn688(m, q, 1)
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
			Fn1122(m, e, a)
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
		Fn1699(m, a, v)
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
func Fn2024(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+-64) >= m.MaxMem || !guarded && uint64(l0+-64)|(m.MemSize.Load()-uint64(l0+-64+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+-64)))
	return a
}
func Fn2071(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn2159(m *base.Module, l0 int64) {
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
	f = Fn1365(m, e)
	b = m.M
	a = m.StepsLeft
	d = *(*int64)(unsafe.Add(b, uint64(c)))
	if d != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn1368(m, e, f)
	b = m.M
	a = m.StepsLeft
e:
	m.StepsLeft = a
	return
a:
	goto e
b:
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	o = *(*int64)(unsafe.Add(b, _consts[43]))
	*(*int64)(unsafe.Add(b, uint64(g))) = o
	m.StepsLeft = a - 1
	Fn1368(m, e, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5449(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5419(m, d)
	b = m.M
	a = m.StepsLeft
	goto a
c:
	if !guarded && m.MemSize.Load() < uint64(_consts[42]) {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(b, _consts[43]))
	g = c + 8
	h = *(*int64)(unsafe.Add(b, uint64(g)))
	if l-h < 0 {
		goto b
	}
	i = h + 1
	n = *(*int64)(unsafe.Add(b, _consts[43]))
	if i-n < 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn1722(m, c+16, i)
	b = m.M
	a = m.StepsLeft
	goto d
}
func Fn2184(m *base.Module, l0 int64, l1 int64) int64 {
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
	Fn2140(m, k)
	a = m.M
	c = m.StepsLeft
	base.MemoryFill64(m, k, int32(0), int64(104))
	m.StepsLeft = c - 1
	P = Fn1365(m, 11965408)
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
	Fn2138(m, k)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1368(m, 11965408, P)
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
	S = Fn2139(m, R+o)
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
	N = Fn1365(m, 11965408)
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
	Fn2138(m, k)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1368(m, 11965408, N)
	a = m.M
	c = m.StepsLeft
	K = 1
	*(*uint8)(unsafe.Add(a, uint64(b+16))) = uint8(K)
	goto h
j:
	if !guarded && m.MemSize.Load() < uint64(_consts[50]) {
		panic(oob{})
	}
	I = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if I != 0 {
		G = -22
		goto i
	}
	J = 1
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(J)
	B = 0
	m.StepsLeft = c - 1
	Fn322(m, 190480, 5397, B, B)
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
func Fn2224(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+320) >= m.MaxMem || !guarded && uint64(l0+320)|(m.MemSize.Load()-uint64(l0+320+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+320)))
	return a
}
func Fn2257(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn3244(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn2265(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+248) >= m.MaxMem || !guarded && uint64(l0+248)|(m.MemSize.Load()-uint64(l0+248+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+248)))
	return a
}
func Fn2266(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+264) >= m.MaxMem || !guarded && uint64(l0+264)|(m.MemSize.Load()-uint64(l0+264+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+264)))
	return a
}
func Fn2322(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0-56) >= m.MaxMem || !guarded && uint64(l0-56)|(m.MemSize.Load()-uint64(l0-56+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0-56)))
	return a
}
func Fn2405(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64 {
	return 0
}
func Fn2412(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64 {
	c := m.M
	var a, b int64
	a = m.G1
	if guarded && uint64(a+12) >= m.MaxMem || !guarded && uint64(a+12)|(m.MemSize.Load()-uint64(a+12+4)) >= 1<<48 {
		panic(oob{})
	}
	b = int64(*(*uint32)(unsafe.Add(c, uint64(a+12))))
	return b
}
func Fn2517(m *base.Module) int32 {
	return -19
}
func Fn2519(m *base.Module, l0 int32, l1 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn3251(m, l1, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn2527(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn3274(m, l1, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn2528(m *base.Module, l0 int32, l1 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn3267(m, l1, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn2529(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn3244(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn2530(m *base.Module, l0 int32, l1 int64) int64 {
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
	b = Fn3176(m, l0, base.I32_wrap_i64(l1), e, 0)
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
func Fn2531(m *base.Module, l0 int64, l1 int64) {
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
		Fn3166(m, l0, d, 0)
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
					Fn3166(m, l0+base.I64_extend_i32_s(f<<(uint(b)%32))<<6, b, 0)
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
func Fn2558(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	_ = b
	m.StepsLeft = a - 1
	b = Fn2556(m, l0, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn2622(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn2620(m, l0, l1, -1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn2629(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	_ = b
	m.StepsLeft = a - 1
	b = Fn2628(m, l0, 0, -1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn2680(m *base.Module, l0 int64) {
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
	Fn1339(m, l0+576)
	a = m.M
	d = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(l0+528))) = e
	*(*int64)(unsafe.Add(a, uint64(l0+520))) = e
	*(*int32)(unsafe.Add(a, uint64(l0+572))) = i
	m.StepsLeft = d
	return
}
func Fn2703(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn4551(m, l0, l1, 1394)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn2705(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn3777(m, l0, 1395)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn2712(m *base.Module, l0 int64) int64 {
	return -116
}
func Fn2719(m *base.Module, l0 int64) int64 {
	return l0 - 80
}
func Fn2788(m *base.Module, l0 int32) int32 {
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
	if !guarded && m.MemSize.Load() < uint64(_consts[52]) {
		panic(oob{})
	}
	K = int64(*(*uint16)(unsafe.Add(b, _consts[21])))
	d = K & (int64(-1) << (uint(x) % 64))
	if d != 0 {
		goto c
	}
d:
	a = 2269760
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
	s = Fn2773(m, a)
	b = m.M
	c = m.StepsLeft
	z = 0
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	N = int64(*(*uint16)(unsafe.Add(b, _consts[21])))
	g = N & (int64(-1) << (uint(z) % 64))
	if g != 0 {
		goto g
	}
h:
	if guarded && uint64(a+32) >= m.MaxMem || !guarded && uint64(a+32)|(m.MemSize.Load()-uint64(a+32+8)) >= 1<<48 {
		panic(oob{})
	}
	Q = *(*int64)(unsafe.Add(b, uint64(a+32)))
	if !guarded && m.MemSize.Load() < uint64(_consts[53]) {
		panic(oob{})
	}
	ab = *(*int32)(unsafe.Add(b, _consts[20]))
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
	D = Fn2769(m, a)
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
	if guarded && uint64(j<<3+11969776) >= m.MaxMem || !guarded && uint64(j<<3+11969776)|(m.MemSize.Load()-uint64(j<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(b, uint64(j<<3+11969776)))
	o = *(*int64)(unsafe.Add(b, _consts[54]))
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
	k = B<<3 + 11969776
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
func Fn2807(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	_ = b
	m.StepsLeft = a - 1
	b = Fn2786(m, 1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn2808(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, s, d, l, t, u, v, w, b, f, h, j, i, x, e, y int64
	var z, A int64
	var n, B, C, o, p, q, k, g int32
	r = 221888
	s = m.G0
	d = s - 48
	m.G0 = d
	if !guarded && m.MemSize.Load() < uint64(_consts[55]) {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, _consts[56]))
	t = *(*int64)(unsafe.Add(a, _consts[57]))
	if t != 0 {
		goto d
	}
	if l == 0 {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, _consts[60]))
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+24)) = v
	*(*int64)(unsafe.Add(a, uint64(d)+16)) = 639809
	m.StepsLeft = c - 1
	Fn1400(m, 639824, d+16)
	a = m.M
	c = m.StepsLeft
	g = -22
a:
	m.G0 = d + 48
	m.StepsLeft = c
	return g
b:
	if !guarded && m.MemSize.Load() < uint64(_consts[58]) {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = c - 1
	b = Fn3269(m, w, 3520, 400)
	a = m.M
	c = m.StepsLeft
	if b == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn15735(m, b+152, 4602, 4603)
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
	Fn1319(m, b+120)
	a = m.M
	c = m.StepsLeft
	x = *(*int64)(unsafe.Add(a, _consts[60]))
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d))) = x
	e = b + 24
	m.StepsLeft = c - 1
	o = Fn9565(m, e, 639864, d)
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
	*(*int64)(unsafe.Add(a, uint64(b - -64))) = 639872
	if !guarded && m.MemSize.Load() < uint64(_consts[61]) {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(a, _consts[62]))
	if guarded && uint64(b+56) >= m.MaxMem || !guarded && uint64(b+56)|(m.MemSize.Load()-uint64(b+56+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+56))) = y
	m.StepsLeft = c - 1
	p = Fn15759(m, b)
	a = m.M
	c = m.StepsLeft
	if p != 0 {
		k = p
		goto c
	}
	z = *(*int64)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = c - 1
	q = Fn5503(m, e, z)
	a = m.M
	c = m.StepsLeft
	if q == 0 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn15755(m, e)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int64)(unsafe.Add(a, uint64(e)))
	m.StepsLeft = c - 1
	Fn2740(m, A)
	a = m.M
	c = m.StepsLeft
	k = q
c:
	m.StepsLeft = c - 1
	Fn3244(m, b)
	a = m.M
	c = m.StepsLeft
	g = k
	goto a
d:
	if l != 0 {
		goto b
	}
	u = *(*int64)(unsafe.Add(a, _consts[60]))
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+40)) = u
	*(*int64)(unsafe.Add(a, uint64(d)+32)) = 639809
	m.StepsLeft = c - 1
	Fn1400(m, 639767, d+32)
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
func Fn2841(m *base.Module, l0 int64) int32 {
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
	if !guarded && m.MemSize.Load() < uint64(_consts[64]) {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(e, _consts[65])) = uint8(d)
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
func Fn2842(m *base.Module, l0 int64) int32 {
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
	if !guarded && m.MemSize.Load() < uint64(_consts[66]) {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(e, _consts[64])) = uint8(d)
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
func Fn2843(m *base.Module, l0 int64) int32 {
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
	if !guarded && m.MemSize.Load() < uint64(_consts[67]) {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(e, _consts[68])) = uint8(d)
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
func Fn2886(m *base.Module, l0 int64, l1 int64) int32 {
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
		Fn322(m, 268872, 62, e, e)
		c = m.M
		b = m.StepsLeft
	} else {
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[5]) {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(c, _consts[6]))
	m.StepsLeft = b - 1
	a = Fn3251(m, h, 3520)
	c = m.M
	b = m.StepsLeft
	if a == 0 {
		f = -12
	} else {
		*(*int64)(unsafe.Add(c, uint64(l1+24))) = a
		m.StepsLeft = b - 1
		Fn1319(m, a+56)
		c = m.M
		b = m.StepsLeft
		if guarded && uint64(a+96) >= m.MaxMem || !guarded && uint64(a+96)|(m.MemSize.Load()-uint64(a+96+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(c, uint64(a+96))) = l1
		if guarded && uint64(a+80) >= m.MaxMem || !guarded && uint64(a+80)|(m.MemSize.Load()-uint64(a+80+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(c, uint64(a+80))) = 234248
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
func Fn2888(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, d, b, e int64
	c = 11969944
	d = 0
	b = m.G1
	if !guarded && m.MemSize.Load() < uint64(_consts[69]) {
		panic(oob{})
	}
	e = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(m.M, _consts[70])), base.Ui64(b), base.Ui64(d)))
	if e != b {
		m.StepsLeft = a - 1
		Fn1324(m, c)
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn3122(m *base.Module, l0 int64) {
	a := m.M
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0))) = 0
	return
}
func Fn3134(m *base.Module, l0 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn3267(m, l0, 265664)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn3136(m *base.Module, l0 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn3267(m, l0, 265408)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn3165(m *base.Module, l0 int64, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn3166(m, l0, l1, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn3225(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32 {
	return 0
}
func Fn3335(m *base.Module, l0 int64, l1 int64) int64 {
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
	if !guarded && m.MemSize.Load() < uint64(_consts[71]) {
		panic(oob{})
	}
	F = *(*int64)(unsafe.Add(b, _consts[72]))
	m.StepsLeft = a - 1
	g = Fn3269(m, F, 3520, 8)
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
	I = Fn1365(m, j)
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
	Fn1368(m, j, I)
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
	D = Fn5481(m, l1, 0, 249304, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	L = Fn5481(m, l1, D, 249308, 0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn3244(m, g)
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
	H = Fn1365(m, e)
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
	Fn1368(m, e, H)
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
func Fn3344(m *base.Module, l0 int64, l1 int64) int64 {
	return 0
}
func Fn3348(m *base.Module, l0 int64, l1 int64) int64 {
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
	if !guarded && m.MemSize.Load() < uint64(_consts[71]) {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(b, _consts[72]))
	m.StepsLeft = a - 1
	f = Fn3269(m, v, 3520, 8)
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
				x = Fn1365(m, d)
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
				Fn1368(m, d, x)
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
		t = Fn5481(m, l1, 0, 249304, e)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		z = Fn5481(m, l1, t, 249308, 0)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn3244(m, f)
		b = m.M
		a = m.StepsLeft
		s = base.I64_extend_i32_s(t + z)
	}
	m.G0 = e + 16
	m.StepsLeft = a
	return s
}
func Fn3419(m *base.Module, l0 int64) {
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
	l = Fn1365(m, j)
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
		o = Fn894(m, n, 3, 0)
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
	Fn1368(m, j, l)
	b = m.M
	c = m.StepsLeft
	m.StepsLeft = c
	return
}
func Fn3420(m *base.Module, l0 int64) {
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
	Fn1364(m, h)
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
	if !guarded && m.MemSize.Load() < uint64(_consts[28]) {
		panic(oob{})
	}
	W = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[29]))))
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
	if !guarded && m.MemSize.Load() < uint64(_consts[28]) {
		panic(oob{})
	}
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[29]))))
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
	*(*int64)(unsafe.Add(b, uint64(d+16))) = 251896
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(d)+8)) = 328
	*(*int64)(unsafe.Add(b, uint64(d))) = 251799
	m.StepsLeft = a - 1
	Fn1400(m, 251813, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn319(m, 251858, 0)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto b
f:
	m.StepsLeft = a - 1
	Fn218(m, h)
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
	R = Fn7985(m, H, (y+J)<<3, r<<3, 3072)
	b = m.M
	a = m.StepsLeft
	if R == 0 {
		goto o
	}
p:
	m.StepsLeft = a - 1
	Fn1364(m, i)
	b = m.M
	a = m.StepsLeft
	S = 0
	if guarded && uint64(e-26) >= m.MaxMem || !guarded && uint64(e-26)|(m.MemSize.Load()-uint64(e-26+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(e-26))) = uint8(S)
	m.StepsLeft = a - 1
	Fn3410(m, g, i)
	b = m.M
	a = m.StepsLeft
	N = 0
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+2)) >= 1<<48 {
		panic(oob{})
	}
	T = int32(base.AtomicRmwAddLane(unsafe.Add(b, uint64(i)), 65535, base.Ui32(int32(1))))
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[29]))))
	if U != 0 {
		goto q
	}
r:
	m.StepsLeft = a - 1
	Fn1364(m, h)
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
	L = Fn15838(m, f)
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
	Fn218(m, i)
	b = m.M
	a = m.StepsLeft
	goto r
c:
	m.StepsLeft = a - 1
	Fn218(m, h)
	b = m.M
	a = m.StepsLeft
	goto d
}
func Fn3430(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, d, b, e int64
	c = 11975216
	d = 0
	b = m.G1
	if !guarded && m.MemSize.Load() < uint64(_consts[73]) {
		panic(oob{})
	}
	e = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(m.M, _consts[74])), base.Ui64(b), base.Ui64(d)))
	if e != b {
		m.StepsLeft = a - 1
		Fn1324(m, c)
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn3452(m *base.Module, l0 int64, l1 int64) {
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
		Fn1320(m, 11975840)
		a = m.M
		b = m.StepsLeft
		r = 11975864
		m.StepsLeft = b - 1
		Fn1320(m, r)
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
		Fn1323(m, r)
		a = m.M
		b = m.StepsLeft
		if k == w {
			x = *(*int64)(unsafe.Add(a, uint64(j)))
			m.StepsLeft = b - 1
			Fn9576(m, x, 2176488)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		m.StepsLeft = b - 1
		Fn1323(m, 11975840)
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
			*(*int64)(unsafe.Add(a, uint64(e))) = 253972
			m.StepsLeft = b - 1
			Fn9572(m, y, 253960, e)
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
					Fn1675(m, z, A, B, C, 0)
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
				Fn3244(m, d)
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
		Fn3244(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.G0 = e + 16
	m.StepsLeft = b
	return
}
func Fn3595(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+2048) >= m.MaxMem || !guarded && uint64(l0+2048)|(m.MemSize.Load()-uint64(l0+2048+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+2048)))
	return a
}
func Fn3692(m *base.Module, l0 int64, l1 int64, l2 int32) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+104) >= m.MaxMem || !guarded && uint64(l0+104)|(m.MemSize.Load()-uint64(l0+104+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+104)))
	return a
}
func Fn3728(m *base.Module, l0 int64) int64 {
	return l0 + 176
}
func Fn3743(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn3740(m, l0-136)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn3761(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn3762(m, l0, l1, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn3786(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn3785(m, l0, l1, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn3799(m *base.Module, l0 int32, l1 int64, l2 int64) int64 {
	return l2
}
func Fn3809(m *base.Module, l0 int32, l1 int64, l2 int64) int64 {
	return 0
}
func Fn4039(m *base.Module, l0 int64) {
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
		if uint64(h)+uint64(_consts[75]) >= m.MaxMem {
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
	Fn4037(m, l0, c+8, 1824)
	b = m.M
	a = m.StepsLeft
	l = *(*int64)(unsafe.Add(b, uint64(c)+24))
	if l != g {
		goto b
	}
	m.StepsLeft = a - 1
	p = Fn945(m)
	b = m.M
	a = m.StepsLeft
	n = *(*int64)(unsafe.Add(b, uint64(c)+16))
	if n == 0 {
		goto c
	}
	i = 0
	*(*int64)(unsafe.Add(b, uint64(c)+16)) = i
	m.StepsLeft = a - 1
	Fn4037(m, l0, c+8, 1825)
	b = m.M
	a = m.StepsLeft
	d = *(*int64)(unsafe.Add(b, uint64(c)+16))
	if d == i {
		goto b
	}
	f = d + 128
	m.StepsLeft = a - 1
	Fn1364(m, f)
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
	k = Fn4018(m, j)
	b = m.M
	a = m.StepsLeft
	if k != 0 {
		j = k
		goto e
	}
b:
	m.StepsLeft = a - 1
	Fn4027(m, g)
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
	r = Fn4044(m, d, c+40)
	b = m.M
	a = m.StepsLeft
	o = 0
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+2)) >= 1<<48 {
		panic(oob{})
	}
	s = int32(base.AtomicRmwAddLane(unsafe.Add(b, uint64(f)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[28]) {
		panic(oob{})
	}
	t = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[29]))))
	if t != 0 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	Fn4027(m, g)
	b = m.M
	a = m.StepsLeft
	if r == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1204(m, c+48)
	b = m.M
	a = m.StepsLeft
	goto a
g:
	m.StepsLeft = a - 1
	Fn218(m, f)
	b = m.M
	a = m.StepsLeft
	goto h
}
func Fn4052(m *base.Module, l0 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn4051(m, l0, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn4066(m *base.Module, l0 int64, l1 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn4062(m, l0, l1, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn4082(m *base.Module, l0 int64, l1 int64) int32 {
	return -6
}
func Fn4094(m *base.Module, l0 int64) {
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
	n = Fn2919(m, c+1192, l0+232)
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
	if guarded && uint64(g<<3+11969776) >= m.MaxMem || !guarded && uint64(g<<3+11969776)|(m.MemSize.Load()-uint64(g<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, uint64(g<<3+11969776)))
	d = p + 110456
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
		Fn163(m)
		a = m.M
		b = m.StepsLeft
		goto a
	}
e:
	m.G2 = i
	goto a
}
func Fn4125(m *base.Module, l0 int64) int32 {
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
	if !guarded && m.MemSize.Load() < uint64(_consts[76]) {
		panic(oob{})
	}
	x = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if x != 0 {
		b = l
		goto c
	}
	y = 1
	*(*uint8)(unsafe.Add(a, _consts[77])) = uint8(y)
	o = 0
	m.StepsLeft = c - 1
	Fn322(m, 266731, 1365, o, o)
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
	q = Fn4147(m, v, f)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	n = Fn7544(m, e)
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
	r = Fn4151(m, w, e, d, 0)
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
func Fn4128(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn4129(m, l0, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn4137(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+316) >= m.MaxMem || !guarded && uint64(l0+316)|(m.MemSize.Load()-uint64(l0+316+4)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, uint64(l0+316)))
	return base.B2i32(a == 0)
}
func Fn4156(m *base.Module, l0 int64, l1 int64, l2 int32) int64 {
	return -5
}
func Fn4157(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	return -5
}
func Fn4158(m *base.Module, l0 int64, l1 int64, l2 int32) int32 {
	return -5
}
func Fn4159(m *base.Module, l0 int64, l1 int32, l2 int32) int64 {
	return -5
}
func Fn4160(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32 {
	return -5
}
func Fn4161(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	return -5
}
func Fn4162(m *base.Module, l0 int64, l1 int64) int32 {
	return -5
}
func Fn4163(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	return -5
}
func Fn4164(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64 {
	return -5
}
func Fn4165(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32 {
	return -5
}
func Fn4166(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int32 {
	return -5
}
func Fn4167(m *base.Module, l0 int64, l1 int32, l2 int32) int32 {
	return -5
}
func Fn4190(m *base.Module, l0 int64) {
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
		Fn1324(m, b)
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn4234(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int64
	b = 11992784
	if !guarded && m.MemSize.Load() < uint64(_consts[78]) {
		panic(oob{})
	}
	c = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(m.M, _consts[79])), base.Ui64(int64(-256))))
	if c&-253 == 258 {
		m.StepsLeft = a - 1
		Fn1350(m, b)
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn4295(m *base.Module, l0 int64) {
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
	Fn1345(m, 11992784)
	b = m.M
	a = m.StepsLeft
	if !guarded && m.MemSize.Load() < uint64(_consts[80]) {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, _consts[81])) = l0
	g = 1123972
	m.StepsLeft = a - 1
	Fn1364(m, g)
	b = m.M
	a = m.StepsLeft
	h = 1123968
	k = *(*int32)(unsafe.Add(b, _consts[82]))
	c = 1
	*(*int32)(unsafe.Add(b, _consts[82])) = k + c
	if !guarded && uint64(l0+320)|(m.MemSize.Load()-uint64(l0+320+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(b, uint64(l0+320)))
	m.StepsLeft = a - 1
	Fn4240(m, i, 0)
	b = m.M
	a = m.StepsLeft
	l = *(*int32)(unsafe.Add(b, _consts[82]))
	*(*int32)(unsafe.Add(b, _consts[82])) = l + c
	j = 0
	n = int32(base.AtomicRmwAddLane(unsafe.Add(b, _consts[83]), 65535, base.Ui32(c)))
	o = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[29]))))
	if o != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn4243(m)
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
	Fn8312(m, l0, 3)
	b = m.M
	a = m.StepsLeft
	goto a
c:
	m.StepsLeft = a - 1
	Fn218(m, 1123972)
	b = m.M
	a = m.StepsLeft
	goto d
}
func Fn4297(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+352) >= m.MaxMem || !guarded && uint64(l0+352)|(m.MemSize.Load()-uint64(l0+352+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+352)))
	return a
}
func Fn4299(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, l, c, d, e, n, f, g, h, o, y, p, q, r, s, z int64
	var A, B, C int64
	var i, D, E, F, j, k, t, u, G, v, w int32
	_, _, _, _ = C, D, E, F
	if !guarded && m.MemSize.Load() < uint64(_consts[84]) {
		panic(oob{})
	}
	x = int64(*(*uint16)(unsafe.Add(b, _consts[85])))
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
	Fn4755(m, l0+200)
	b = m.M
	a = m.StepsLeft
	if guarded && uint64(l0+-32) >= m.MaxMem || !guarded && uint64(l0+-32)|(m.MemSize.Load()-uint64(l0+-32+8)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int64)(unsafe.Add(b, uint64(l0+-32)))
	m.StepsLeft = a - 1
	Fn4014(m, z)
	b = m.M
	a = m.StepsLeft
	if guarded && uint64(l0+-24) >= m.MaxMem || !guarded && uint64(l0+-24)|(m.MemSize.Load()-uint64(l0+-24+8)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int64)(unsafe.Add(b, uint64(l0+-24)))
	m.StepsLeft = a - 1
	Fn3753(m, A)
	b = m.M
	a = m.StepsLeft
	if guarded && uint64(l0+244) >= m.MaxMem || !guarded && uint64(l0+244)|(m.MemSize.Load()-uint64(l0+244+4)) >= 1<<48 {
		panic(oob{})
	}
	B = int64(*(*int32)(unsafe.Add(b, uint64(l0+244))))
	m.StepsLeft = a - 1
	C = Fn15923(m, 2183488, B)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1591(m, l0+-64 - -64, 1866)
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
	if guarded && uint64(f<<3+11969776) >= m.MaxMem || !guarded && uint64(f<<3+11969776)|(m.MemSize.Load()-uint64(f<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(b, uint64(f<<3+11969776)))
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
	Fn322(m, 267773, 1391, o, o)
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
	Fn4527(m, r-48)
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
func Fn4303(m *base.Module, l0 int64) {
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
	Fn2326(m, d)
	b = m.M
	a = m.StepsLeft
a:
	m.StepsLeft = a - 1
	Fn3244(m, c)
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
	Fn8312(m, e, 3)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	if 0 < j {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8312(m, f, 3)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn4315(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l1)))
	return base.I64_extend_i32_u(base.B2i32(a == 0))
}
func Fn4388(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	return -21
}
func Fn4397(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn4395(m, l0, 0, 1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn4420(m *base.Module, l0 int64, l1 int64) int64 {
	return -22
}
func Fn4422(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l1+512) >= m.MaxMem || !guarded && uint64(l1+512)|(m.MemSize.Load()-uint64(l1+512+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l1+512)))
	return a
}
func Fn4431(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn3777(m, l0, 1887)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn4433(m *base.Module, l0 int64, l1 int64, l2 int32) int64 {
	return -2
}
func Fn4434(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	return -1
}
func Fn4435(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	return -95
}
func Fn4552(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn4551(m, l0, l1, 1934)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn4553(m *base.Module, l0 int64) int64 {
	a := m.StepsLeft
	d := m.M
	var h, c, b, i, e, j, f, k, g int64
	var l, n, o, p, q, r, s, t int32
	h = 273584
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
	if !guarded && m.MemSize.Load() < uint64(_consts[86]) {
		panic(oob{})
	}
	n = int32(*(*uint8)(unsafe.Add(d, _consts[87])))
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
func Fn4617(m *base.Module, l0 int64) {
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
	Fn4597(m, l0)
	c = m.M
	a = m.StepsLeft
	if guarded && uint64(d+168) >= m.MaxMem || !guarded && uint64(d+168)|(m.MemSize.Load()-uint64(d+168+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(c, uint64(d+168)))
	m.StepsLeft = a - 1
	Fn3274(m, h, l0)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn2357(m, d)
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
	Fn8312(m, l0, 3)
	c = m.M
	a = m.StepsLeft
	goto a
}
func Fn4619(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	return -95
}
func Fn4634(m *base.Module, l0 int64, l1 int32, l2 int64) int32 {
	return -37
}
func Fn4636(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l2+8) >= m.MaxMem || !guarded && uint64(l2+8)|(m.MemSize.Load()-uint64(l2+8+4)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, uint64(l2+8)))
	return a
}
func Fn4637(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64 {
	return 0
}
func Fn4638(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn3777(m, l0, 1961)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn4642(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn3778(m, l0, 1972)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn4644(m *base.Module, l0 int64, l1 int64) int32 {
	return -95
}
func Fn4645(m *base.Module, l0 int64, l1 int64, l2 int32) int64 {
	return -95
}
func Fn4646(m *base.Module, l0 int64, l1 int64, l2 int32) int32 {
	return -95
}
func Fn4647(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32 {
	return -95
}
func Fn4648(m *base.Module, l0 int64, l1 int32) int32 {
	return -95
}
func Fn4701(m *base.Module, l0 int64) int32 {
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
	k = Fn1225(m, l0, c, 1981, c)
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
	Fn1227(m, l0, 2)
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
	Fn322(m, 277942, 2719, g, g)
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
	Fn4661(m, l0, 2049, 0, 1982)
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
	l = Fn1223(m, l0, d, 1981, d)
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
	Fn1227(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	f = -5
	goto j
}
func Fn4711(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn4713(m, l0, l1, 1992)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn4715(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn4713(m, l0, l1, 1993)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn4717(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn4713(m, l0, l1, 1994)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn4728(m *base.Module, l0 int64) {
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
	c = Fn4757(m, l0+528)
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
	if !guarded && m.MemSize.Load() < uint64(_consts[88]) {
		panic(oob{})
	}
	J = int32(*(*uint8)(unsafe.Add(b, _consts[89])))
	if J != 0 {
		goto c
	}
	K = 1
	*(*uint8)(unsafe.Add(b, _consts[89])) = uint8(K)
	t = 0
	m.StepsLeft = a - 1
	Fn322(m, 280438, 97, t, t)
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
	Fn8312(m, f, z)
	b = m.M
	a = m.StepsLeft
f:
	B = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+2)) >= 1<<48 {
		panic(oob{})
	}
	L = int32(base.AtomicRmwAddLane(unsafe.Add(b, uint64(c)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[28]) {
		panic(oob{})
	}
	N = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[29]))))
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
	Fn4753(m, d, C)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1364(m, c)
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
	g = Fn4749(m, c, e+12)
	b = m.M
	a = m.StepsLeft
	D = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+2)) >= 1<<48 {
		panic(oob{})
	}
	O = int32(base.AtomicRmwAddLane(unsafe.Add(b, uint64(c)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[28]) {
		panic(oob{})
	}
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[29]))))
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
	Fn4105(m, g)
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
	Fn1231(m, j)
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
	Fn218(m, c)
	b = m.M
	a = m.StepsLeft
	goto i
j:
	m.StepsLeft = a - 1
	Fn4748(m, n)
	b = m.M
	a = m.StepsLeft
	goto k
l:
	m.StepsLeft = a - 1
	Fn218(m, c)
	b = m.M
	a = m.StepsLeft
	goto m
n:
	m.StepsLeft = a - 1
	Fn4748(m, i)
	b = m.M
	a = m.StepsLeft
	goto o
p:
	R = int32(*(*uint8)(unsafe.Add(b, _consts[90])))
	if R != 0 {
		goto a
	}
	S = 1
	*(*uint8)(unsafe.Add(b, _consts[90])) = uint8(S)
	w = 0
	m.StepsLeft = a - 1
	Fn322(m, 280438, 448, w, w)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn4729(m *base.Module, l0 int64) {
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
	c = Fn4757(m, l0+416)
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
	if !guarded && m.MemSize.Load() < uint64(_consts[88]) {
		panic(oob{})
	}
	J = int32(*(*uint8)(unsafe.Add(b, _consts[89])))
	if J != 0 {
		goto c
	}
	K = 1
	*(*uint8)(unsafe.Add(b, _consts[89])) = uint8(K)
	t = 0
	m.StepsLeft = a - 1
	Fn322(m, 280438, 97, t, t)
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
	Fn8312(m, f, z)
	b = m.M
	a = m.StepsLeft
f:
	B = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+2)) >= 1<<48 {
		panic(oob{})
	}
	L = int32(base.AtomicRmwAddLane(unsafe.Add(b, uint64(c)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[28]) {
		panic(oob{})
	}
	N = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[29]))))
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
	Fn4753(m, d, C)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1364(m, c)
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
	g = Fn4749(m, c, e+12)
	b = m.M
	a = m.StepsLeft
	D = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+2)) >= 1<<48 {
		panic(oob{})
	}
	O = int32(base.AtomicRmwAddLane(unsafe.Add(b, uint64(c)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[28]) {
		panic(oob{})
	}
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[29]))))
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
	Fn4105(m, g)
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
	Fn1231(m, j)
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
	Fn218(m, c)
	b = m.M
	a = m.StepsLeft
	goto i
j:
	m.StepsLeft = a - 1
	Fn4748(m, n)
	b = m.M
	a = m.StepsLeft
	goto k
l:
	m.StepsLeft = a - 1
	Fn218(m, c)
	b = m.M
	a = m.StepsLeft
	goto m
n:
	m.StepsLeft = a - 1
	Fn4748(m, i)
	b = m.M
	a = m.StepsLeft
	goto o
p:
	R = int32(*(*uint8)(unsafe.Add(b, _consts[90])))
	if R != 0 {
		goto a
	}
	S = 1
	*(*uint8)(unsafe.Add(b, _consts[90])) = uint8(S)
	w = 0
	m.StepsLeft = a - 1
	Fn322(m, 280438, 448, w, w)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn4775(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn3244(m, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn4802(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	return -22
}
func Fn4822(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn4815(m, l0, l1, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn4889(m *base.Module, l0 int64, l1 int64) int32 {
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
	e = f + 1116800
	m.StepsLeft = a - 1
	j = Fn1365(m, e)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1238(m, e, b)
	c = m.M
	a = m.StepsLeft
	d = f + 1116808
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
	Fn1368(m, e, j)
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
func Fn4895(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn4873(m, l0+-64)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn4950(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn3244(m, l0-112)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn4986(m *base.Module, l0 int64, l1 int32) int64 {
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
	Fn164(m)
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
func Fn5102(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn5103(m, l0, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn5116(m *base.Module, l0 int64) {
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
	Fn1339(m, l0+536)
	a = m.M
	d = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(l0+488))) = e
	*(*int64)(unsafe.Add(a, uint64(l0+480))) = e
	*(*int32)(unsafe.Add(a, uint64(l0+532))) = i
	m.StepsLeft = d
	return
}
func Fn5141(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn3777(m, l0, 2205)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5180(m *base.Module, l0 int64, l1 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, e, l, h, n, d, i, f, g int64
	var o, j int32
	if !guarded && m.MemSize.Load() < uint64(_consts[3]) {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = c - 1
	b = Fn3269(m, k, 4197568, 32)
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
	*(*int64)(unsafe.Add(a, uint64(b))) = 1880
	if !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+16))) = 1881
	e = 24
	if !guarded && uint64(b+e)|(m.MemSize.Load()-uint64(b+e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+e))) = 2218
	*(*int64)(unsafe.Add(a, uint64(b+8))) = 1882
	if guarded && uint64(l1+e) >= m.MaxMem || !guarded && uint64(l1+e)|(m.MemSize.Load()-uint64(l1+e+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, uint64(l1+e)))
	if l != 0 {
		goto d
	}
e:
	if !guarded && m.MemSize.Load() < uint64(_consts[5]) {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = c - 1
	d = Fn3251(m, n, 3520)
	a = m.M
	c = m.StepsLeft
	if d != 0 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn3244(m, b)
	a = m.M
	c = m.StepsLeft
	goto b
d:
	h = 0
	m.StepsLeft = c - 1
	Fn322(m, 268872, 62, h, h)
	a = m.M
	c = m.StepsLeft
	goto e
f:
	i = l1 + 24
	*(*int64)(unsafe.Add(a, uint64(i))) = d
	m.StepsLeft = c - 1
	Fn1319(m, d+56)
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
func Fn5183(m *base.Module, l0 int64, l1 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, e, l, h, n, d, i, f, g int64
	var o, j int32
	if !guarded && m.MemSize.Load() < uint64(_consts[3]) {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = c - 1
	b = Fn3269(m, k, 4197568, 32)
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
	*(*int64)(unsafe.Add(a, uint64(b))) = 1880
	if !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+16))) = 1881
	e = 24
	if !guarded && uint64(b+e)|(m.MemSize.Load()-uint64(b+e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+e))) = 2219
	*(*int64)(unsafe.Add(a, uint64(b+8))) = 1882
	if guarded && uint64(l1+e) >= m.MaxMem || !guarded && uint64(l1+e)|(m.MemSize.Load()-uint64(l1+e+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, uint64(l1+e)))
	if l != 0 {
		goto d
	}
e:
	if !guarded && m.MemSize.Load() < uint64(_consts[5]) {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = c - 1
	d = Fn3251(m, n, 3520)
	a = m.M
	c = m.StepsLeft
	if d != 0 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn3244(m, b)
	a = m.M
	c = m.StepsLeft
	goto b
d:
	h = 0
	m.StepsLeft = c - 1
	Fn322(m, 268872, 62, h, h)
	a = m.M
	c = m.StepsLeft
	goto e
f:
	i = l1 + 24
	*(*int64)(unsafe.Add(a, uint64(i))) = d
	m.StepsLeft = c - 1
	Fn1319(m, d+56)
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
func Fn5187(m *base.Module, l0 int64, l1 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, e, l, h, n, d, i, f, g int64
	var o, j int32
	if !guarded && m.MemSize.Load() < uint64(_consts[3]) {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = c - 1
	b = Fn3269(m, k, 4197568, 32)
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
	*(*int64)(unsafe.Add(a, uint64(b))) = 1880
	if !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+16))) = 1881
	e = 24
	if !guarded && uint64(b+e)|(m.MemSize.Load()-uint64(b+e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+e))) = 2220
	*(*int64)(unsafe.Add(a, uint64(b+8))) = 1882
	if guarded && uint64(l1+e) >= m.MaxMem || !guarded && uint64(l1+e)|(m.MemSize.Load()-uint64(l1+e+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, uint64(l1+e)))
	if l != 0 {
		goto d
	}
e:
	if !guarded && m.MemSize.Load() < uint64(_consts[5]) {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = c - 1
	d = Fn3251(m, n, 3520)
	a = m.M
	c = m.StepsLeft
	if d != 0 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn3244(m, b)
	a = m.M
	c = m.StepsLeft
	goto b
d:
	h = 0
	m.StepsLeft = c - 1
	Fn322(m, 268872, 62, h, h)
	a = m.M
	c = m.StepsLeft
	goto e
f:
	i = l1 + 24
	*(*int64)(unsafe.Add(a, uint64(i))) = d
	m.StepsLeft = c - 1
	Fn1319(m, d+56)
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
func Fn5227(m *base.Module, l0 int64, l1 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, e, l, h, n, d, i, f, g int64
	var o, j int32
	if !guarded && m.MemSize.Load() < uint64(_consts[3]) {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = c - 1
	b = Fn3269(m, k, 4197568, 32)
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
	*(*int64)(unsafe.Add(a, uint64(b))) = 1880
	if !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+16))) = 1881
	e = 24
	if !guarded && uint64(b+e)|(m.MemSize.Load()-uint64(b+e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+e))) = 2225
	*(*int64)(unsafe.Add(a, uint64(b+8))) = 1882
	if guarded && uint64(l1+e) >= m.MaxMem || !guarded && uint64(l1+e)|(m.MemSize.Load()-uint64(l1+e+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, uint64(l1+e)))
	if l != 0 {
		goto d
	}
e:
	if !guarded && m.MemSize.Load() < uint64(_consts[5]) {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = c - 1
	d = Fn3251(m, n, 3520)
	a = m.M
	c = m.StepsLeft
	if d != 0 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn3244(m, b)
	a = m.M
	c = m.StepsLeft
	goto b
d:
	h = 0
	m.StepsLeft = c - 1
	Fn322(m, 268872, 62, h, h)
	a = m.M
	c = m.StepsLeft
	goto e
f:
	i = l1 + 24
	*(*int64)(unsafe.Add(a, uint64(i))) = d
	m.StepsLeft = c - 1
	Fn1319(m, d+56)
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
func Fn5237(m *base.Module, l0 int64, l1 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, e, l, h, n, d, i, f, g int64
	var o, j int32
	if !guarded && m.MemSize.Load() < uint64(_consts[3]) {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = c - 1
	b = Fn3269(m, k, 4197568, 32)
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
	*(*int64)(unsafe.Add(a, uint64(b))) = 1880
	if !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+16))) = 1881
	e = 24
	if !guarded && uint64(b+e)|(m.MemSize.Load()-uint64(b+e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+e))) = 2226
	*(*int64)(unsafe.Add(a, uint64(b+8))) = 1882
	if guarded && uint64(l1+e) >= m.MaxMem || !guarded && uint64(l1+e)|(m.MemSize.Load()-uint64(l1+e+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, uint64(l1+e)))
	if l != 0 {
		goto d
	}
e:
	if !guarded && m.MemSize.Load() < uint64(_consts[5]) {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = c - 1
	d = Fn3251(m, n, 3520)
	a = m.M
	c = m.StepsLeft
	if d != 0 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn3244(m, b)
	a = m.M
	c = m.StepsLeft
	goto b
d:
	h = 0
	m.StepsLeft = c - 1
	Fn322(m, 268872, 62, h, h)
	a = m.M
	c = m.StepsLeft
	goto e
f:
	i = l1 + 24
	*(*int64)(unsafe.Add(a, uint64(i))) = d
	m.StepsLeft = c - 1
	Fn1319(m, d+56)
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
func Fn5275(m *base.Module, l0 int64, l1 int64) int32 {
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
		Fn322(m, 268872, 62, e, e)
		c = m.M
		b = m.StepsLeft
	} else {
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[5]) {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(c, _consts[6]))
	m.StepsLeft = b - 1
	a = Fn3251(m, h, 3520)
	c = m.M
	b = m.StepsLeft
	if a == 0 {
		f = -12
	} else {
		*(*int64)(unsafe.Add(c, uint64(l1+24))) = a
		m.StepsLeft = b - 1
		Fn1319(m, a+56)
		c = m.M
		b = m.StepsLeft
		if guarded && uint64(a+96) >= m.MaxMem || !guarded && uint64(a+96)|(m.MemSize.Load()-uint64(a+96+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(c, uint64(a+96))) = l1
		if guarded && uint64(a+80) >= m.MaxMem || !guarded && uint64(a+80)|(m.MemSize.Load()-uint64(a+80+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(c, uint64(a+80))) = 318440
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
func Fn5277(m *base.Module, l0 int64, l1 int64) {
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
	Fn4597(m, l1)
	c = m.M
	a = m.StepsLeft
	if guarded && uint64(d+168) >= m.MaxMem || !guarded && uint64(d+168)|(m.MemSize.Load()-uint64(d+168+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(c, uint64(d+168)))
	m.StepsLeft = a - 1
	Fn3274(m, h, l1)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn2357(m, d)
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
	Fn8312(m, l1, 3)
	c = m.M
	a = m.StepsLeft
	goto a
}
func Fn5280(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn5282(m, l0, l1, 2324)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5284(m *base.Module, l0 int64, l1 int64, l2 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn5285(m, l0, l1, 2324)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5287(m *base.Module, l0 int64, l1 int64, l2 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn5285(m, l0, l1, 2326)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5290(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn5282(m, l0, l1, 2326)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5293(m *base.Module, l0 int64, l1 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, e, l, h, n, d, i, f, g int64
	var o, j int32
	if !guarded && m.MemSize.Load() < uint64(_consts[3]) {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = c - 1
	b = Fn3269(m, k, 4197568, 32)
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
	*(*int64)(unsafe.Add(a, uint64(b))) = 1880
	if !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+16))) = 1881
	e = 24
	if !guarded && uint64(b+e)|(m.MemSize.Load()-uint64(b+e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+e))) = 2327
	*(*int64)(unsafe.Add(a, uint64(b+8))) = 1882
	if guarded && uint64(l1+e) >= m.MaxMem || !guarded && uint64(l1+e)|(m.MemSize.Load()-uint64(l1+e+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, uint64(l1+e)))
	if l != 0 {
		goto d
	}
e:
	if !guarded && m.MemSize.Load() < uint64(_consts[5]) {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = c - 1
	d = Fn3251(m, n, 3520)
	a = m.M
	c = m.StepsLeft
	if d != 0 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn3244(m, b)
	a = m.M
	c = m.StepsLeft
	goto b
d:
	h = 0
	m.StepsLeft = c - 1
	Fn322(m, 268872, 62, h, h)
	a = m.M
	c = m.StepsLeft
	goto e
f:
	i = l1 + 24
	*(*int64)(unsafe.Add(a, uint64(i))) = d
	m.StepsLeft = c - 1
	Fn1319(m, d+56)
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
func Fn5296(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, d, b, e int64
	c = 12019928
	d = 0
	b = m.G1
	if !guarded && m.MemSize.Load() < uint64(_consts[91]) {
		panic(oob{})
	}
	e = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(m.M, _consts[92])), base.Ui64(b), base.Ui64(d)))
	if e != b {
		m.StepsLeft = a - 1
		Fn1324(m, c)
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn5304(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, d, b, e int64
	c = 11960184
	d = 0
	b = m.G1
	if !guarded && m.MemSize.Load() < uint64(_consts[93]) {
		panic(oob{})
	}
	e = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(m.M, _consts[94])), base.Ui64(b), base.Ui64(d)))
	if e != b {
		m.StepsLeft = a - 1
		Fn1324(m, c)
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn5308(m *base.Module, l0 int64, l1 int64) int32 {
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
		Fn322(m, 268872, 62, e, e)
		c = m.M
		b = m.StepsLeft
	} else {
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[5]) {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(c, _consts[6]))
	m.StepsLeft = b - 1
	a = Fn3251(m, h, 3520)
	c = m.M
	b = m.StepsLeft
	if a == 0 {
		f = -12
	} else {
		*(*int64)(unsafe.Add(c, uint64(l1+24))) = a
		m.StepsLeft = b - 1
		Fn1319(m, a+56)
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
func Fn5355(m *base.Module, l0 int64, l1 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn5356(m, l0, l1, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5357(m *base.Module, l0 int64, l1 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn5356(m, l0, l1, 1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5500(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn5501(m, l0, 0, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5514(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn3777(m, l0, 2466)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5529(m *base.Module, l0 int64) {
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
		Fn1350(m, b)
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn5538(m *base.Module, l0 int64, l1 int64) int32 {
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
		Fn2567(m, l1, l0, base.B2i32(i&16384 == e))
		b = m.M
		a = m.StepsLeft
		if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
			panic(oob{})
		}
		f = *(*int64)(unsafe.Add(b, uint64(l0)))
		if f == e {
		} else {
			m.StepsLeft = a - 1
			Fn4443(m, f, 64)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return base.B2i32(d == 0)
}
func Fn5544(m *base.Module, l0 int64) int64 {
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
	*(*int64)(unsafe.Add(b, uint64(c)+24)) = 509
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
	Fn1221(m, g, c+8, 2)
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
	u = Fn5546(m, l0, 2483)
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
	Fn921(m)
	b = m.M
	a = m.StepsLeft
	goto a
f:
	m.StepsLeft = a
	return e
g:
	m.StepsLeft = a - 1
	Fn1222(m, g, c+8)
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
	v = Fn945(m)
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
func Fn5941(m *base.Module, l0 int64) int32 {
	f := m.StepsLeft
	c := m.M
	var A, L, B, N, d, i, b, O, P, j, Q, k, R, e, S, T int32
	var U, V, y, p, t, W, C, q, u, v, l, X, D, r, Y, E int32
	var z int32
	var F, h, G, a, H, w, x, s, I, n, J, g, o, K int64
	A = -1
	F = 1020
	if !guarded && m.MemSize.Load() < uint64(_consts[95]) {
		panic(oob{})
	}
	L = int32(*(*uint8)(unsafe.Add(c, _consts[96])))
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
			o = 503552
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
			if guarded && uint64(base.I64_extend_i32_u(int32(uint32(d)>>(uint(i)%32))&b)<<(uint(a)%64)+1061168) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(int32(uint32(d)>>(uint(i)%32))&b)<<(uint(a)%64)+1061168)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(int32(uint32(d)>>(uint(i)%32))&b)<<(uint(a)%64)+1061168+4)) >= 1<<48 {
				panic(oob{})
			}
			O = *(*int32)(unsafe.Add(c, uint64(base.I64_extend_i32_u(int32(uint32(d)>>(uint(i)%32))&b)<<(uint(a)%64)+1061168)))
			if guarded && uint64(base.I64_extend_i32_u(d&b)<<(uint(a)%64)+1062192) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(d&b)<<(uint(a)%64)+1062192)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(d&b)<<(uint(a)%64)+1062192+4)) >= 1<<48 {
				panic(oob{})
			}
			P = *(*int32)(unsafe.Add(c, uint64(base.I64_extend_i32_u(d&b)<<(uint(a)%64)+1062192)))
			j = 16
			if guarded && uint64(base.I64_extend_i32_u(int32(uint32(d)>>(uint(j)%32))&b)<<(uint(a)%64)+1060144) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(int32(uint32(d)>>(uint(j)%32))&b)<<(uint(a)%64)+1060144)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(int32(uint32(d)>>(uint(j)%32))&b)<<(uint(a)%64)+1060144+4)) >= 1<<48 {
				panic(oob{})
			}
			Q = *(*int32)(unsafe.Add(c, uint64(base.I64_extend_i32_u(int32(uint32(d)>>(uint(j)%32))&b)<<(uint(a)%64)+1060144)))
			k = 24
			if guarded && uint64(base.I64_extend_i32_u(int32(uint32(d)>>(uint(k)%32)))<<(uint(a)%64)+1059120) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(int32(uint32(d)>>(uint(k)%32)))<<(uint(a)%64)+1059120)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(int32(uint32(d)>>(uint(k)%32)))<<(uint(a)%64)+1059120+4)) >= 1<<48 {
				panic(oob{})
			}
			R = *(*int32)(unsafe.Add(c, uint64(base.I64_extend_i32_u(int32(uint32(d)>>(uint(k)%32)))<<(uint(a)%64)+1059120)))
			if !guarded && uint64(h+4)|(m.MemSize.Load()-uint64(h+4+4)) >= 1<<48 {
				panic(oob{})
			}
			e = *(*int32)(unsafe.Add(c, uint64(h+4)))
			if guarded && uint64(base.I64_extend_i32_u(e&b)<<(uint(a)%64)+1058096) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(e&b)<<(uint(a)%64)+1058096)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(e&b)<<(uint(a)%64)+1058096+4)) >= 1<<48 {
				panic(oob{})
			}
			S = *(*int32)(unsafe.Add(c, uint64(base.I64_extend_i32_u(e&b)<<(uint(a)%64)+1058096)))
			if guarded && uint64(base.I64_extend_i32_u(int32(uint32(e)>>(uint(i)%32))&b)<<(uint(a)%64)+1057072) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(int32(uint32(e)>>(uint(i)%32))&b)<<(uint(a)%64)+1057072)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(int32(uint32(e)>>(uint(i)%32))&b)<<(uint(a)%64)+1057072+4)) >= 1<<48 {
				panic(oob{})
			}
			T = *(*int32)(unsafe.Add(c, uint64(base.I64_extend_i32_u(int32(uint32(e)>>(uint(i)%32))&b)<<(uint(a)%64)+1057072)))
			if guarded && uint64(base.I64_extend_i32_u(int32(uint32(e)>>(uint(j)%32))&b)<<(uint(a)%64)+1056048) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(int32(uint32(e)>>(uint(j)%32))&b)<<(uint(a)%64)+1056048)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(int32(uint32(e)>>(uint(j)%32))&b)<<(uint(a)%64)+1056048+4)) >= 1<<48 {
				panic(oob{})
			}
			U = *(*int32)(unsafe.Add(c, uint64(base.I64_extend_i32_u(int32(uint32(e)>>(uint(j)%32))&b)<<(uint(a)%64)+1056048)))
			if guarded && uint64(base.I64_extend_i32_u(int32(uint32(e)>>(uint(k)%32)))<<(uint(a)%64)+1055024) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(int32(uint32(e)>>(uint(k)%32)))<<(uint(a)%64)+1055024)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(int32(uint32(e)>>(uint(k)%32)))<<(uint(a)%64)+1055024+4)) >= 1<<48 {
				panic(oob{})
			}
			V = *(*int32)(unsafe.Add(c, uint64(base.I64_extend_i32_u(int32(uint32(e)>>(uint(k)%32)))<<(uint(a)%64)+1055024)))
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
				if guarded && uint64(base.I64_extend_i32_u(t^p&255)<<2+1055024) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(t^p&255)<<2+1055024)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(t^p&255)<<2+1055024+4)) >= 1<<48 {
					panic(oob{})
				}
				W = *(*int32)(unsafe.Add(c, uint64(base.I64_extend_i32_u(t^p&255)<<2+1055024)))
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
func Fn5987(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn3785(m, l0, 2586, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn6012(m *base.Module, l0 int64) {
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
	Fn5957(m, l0, 348943, 348946, d)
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
	u = Fn7758(m, l)
	a = m.M
	b = m.StepsLeft
	if u != 0 {
		goto b
	}
	n = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(c+504))), base.Ui64(int64(2))))
	o = *(*int64)(unsafe.Add(a, uint64(g)))
	m.StepsLeft = b - 1
	v = Fn7759(m, o)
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
	Fn4628(m, l0, i, 5, i, i, -108, 3264)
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
	Fn6141(m, f, -108)
	a = m.M
	b = m.StepsLeft
	goto a
c:
	m.StepsLeft = b - 1
	w = Fn5979(m, l0)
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
	Fn6141(m, e, -108)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn6022(m *base.Module, l0 int64) {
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
	l = Fn1365(m, j)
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
		o = Fn894(m, n, 3, 0)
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
	Fn1368(m, j, l)
	b = m.M
	c = m.StepsLeft
	m.StepsLeft = c
	return
}
func Fn6055(m *base.Module, l0 int64) int32 {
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
	g = Fn7521(m, i, 1672448, 21, f)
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
func Fn6201(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn3785(m, l0, 2683, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn6209(m *base.Module, l0 int64) {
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
	Fn1339(m, a+464)
	b = m.M
	e = m.StepsLeft
	*(*int64)(unsafe.Add(b, uint64(a+416))) = f
	*(*int64)(unsafe.Add(b, uint64(a+408))) = f
	*(*int32)(unsafe.Add(b, uint64(a+460))) = j
	m.StepsLeft = e
	return
}
func Fn6241(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, c, z, A, B, o, C, p, q, g, d, D, i, r, s int64
	var j, e, h, k, E, F, f, G, H, I, l, t, J int64
	var u, K, L, v, n, N, O, w int32
	_, _, _, _, _ = x, G, I, J, N
	x = 2190192
	y = m.G0
	c = y - 32
	m.G0 = c
	if !guarded && m.MemSize.Load() < uint64(_consts[97]) {
		panic(oob{})
	}
	z = *(*int64)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	A = Fn15861(m, z, 46)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		goto e
	}
	if guarded && uint64(c+16) >= m.MaxMem || !guarded && uint64(c+16)|(m.MemSize.Load()-uint64(c+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+16))) = 267589
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+8)) = 105
	*(*int64)(unsafe.Add(a, uint64(c))) = 267572
	m.StepsLeft = b - 1
	Fn1400(m, 267543, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn319(m, 267609, 0)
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
	if !guarded && m.MemSize.Load() < uint64(_consts[99]) {
		panic(oob{})
	}
	B = *(*int64)(unsafe.Add(a, _consts[100]))
	if B == 0 {
		goto g
	}
	w = u
h:
	m.G0 = c + 32
	goto f
g:
	m.StepsLeft = b - 1
	Fn1364(m, 11992728)
	a = m.M
	b = m.StepsLeft
	o = *(*int64)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	C = Fn15858(m, o)
	a = m.M
	b = m.StepsLeft
	if !guarded && m.MemSize.Load() < uint64(_consts[101]) {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, _consts[102]))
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
	K = Fn15860(m, D, o, g)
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
	N = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[103]), 65535, base.Ui32(int32(1))))
	O = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[29]))))
	if O != 0 {
		goto j
	}
k:
	w = n
	goto h
a:
	j = 2190240
	e = 0
	h = 11992736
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
	F = 11992736
	f = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, _consts[100])) = F
	*(*int64)(unsafe.Add(a, _consts[104])) = f
	*(*int64)(unsafe.Add(a, _consts[102])) = j
	if f == 0 {
		goto d
	}
	if guarded && uint64(f+8) >= m.MaxMem || !guarded && uint64(f+8)|(m.MemSize.Load()-uint64(f+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f+8))) = j
d:
	G = 11992744
	if !guarded && m.MemSize.Load() < uint64(_consts[105]) {
		panic(oob{})
	}
	H = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, _consts[101])) = H + 1
	I = 11992752
	if !guarded && m.MemSize.Load() < uint64(_consts[106]) {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, _consts[105]))
	t = 0
	*(*int64)(unsafe.Add(a, _consts[105])) = t
	v = 0
	if l == t {
		n = v
		goto c
	}
	m.StepsLeft = b - 1
	Fn2876(m, l, l)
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
	*(*int64)(unsafe.Add(a, _consts[100])) = e
	*(*int64)(unsafe.Add(a, _consts[104])) = E
	*(*int64)(unsafe.Add(a, uint64(e))) = j
	goto d
j:
	m.StepsLeft = b - 1
	Fn218(m, 11992728)
	a = m.M
	b = m.StepsLeft
	goto k
}
func Fn6248(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn3777(m, l0, 2726)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn6251(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64 {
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
	if guarded && uint64(c+992) >= m.MaxMem || !guarded && uint64(c+992)|(m.MemSize.Load()-uint64(c+992+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(d, uint64(c+992)))
	if f&2147483648 != 0 {
		m.StepsLeft = a - 1
		g = Fn3027(m, l1, l2, l4)
		d = m.M
		a = m.StepsLeft
		e = g
	} else {
		m.StepsLeft = a - 1
		h = Fn3028(m, l1, l2, l4)
		d = m.M
		a = m.StepsLeft
		e = h
	}
	m.StepsLeft = a
	return e
}
func Fn6321(m *base.Module, l0 int64, l1 int64) int32 {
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
	*(*int64)(unsafe.Add(c, uint64(a)+136)) = 2776
	*(*int32)(unsafe.Add(c, uint64(a)+16)) = e
	m.StepsLeft = b - 1
	Fn4706(m, a)
	c = m.M
	b = m.StepsLeft
	d = *(*int64)(unsafe.Add(c, uint64(a)))
	if d != 0 {
		if guarded && uint64(d - -64) >= m.MaxMem || !guarded && uint64(d - -64)|(m.MemSize.Load()-uint64(d - -64 + 8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(c, uint64(d - -64))) = 1990
		m.StepsLeft = b - 1
		Fn7808(m, d)
		c = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn7871(m, d)
		c = m.M
		b = m.StepsLeft
	} else {
	}
	m.G0 = a + 144
	m.StepsLeft = b
	return 0
}
func Fn6323(m *base.Module, l0 int64) {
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
	*(*int64)(unsafe.Add(a, uint64(c)+168)) = 2776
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
	*(*int64)(unsafe.Add(a, uint64(c+16))) = 278845
	*(*int32)(unsafe.Add(a, uint64(c)+8)) = 1487
	*(*int64)(unsafe.Add(a, uint64(c))) = 278821
	m.StepsLeft = b - 1
	Fn1400(m, 278792, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn319(m, 278863, 0)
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
	d = Fn15921(m, w+i, n)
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
	Fn4706(m, c+32)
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
	Fn2595(m, d)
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
	*(*int64)(unsafe.Add(a, uint64(f - -64))) = 1990
	m.StepsLeft = b - 1
	Fn7808(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7871(m, f)
	a = m.M
	b = m.StepsLeft
	goto f
}
func Fn6356(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, c, z, A, B, o, C, p, q, g, d, D, i, r, s int64
	var j, e, h, k, E, F, f, G, H, I, l, t, J int64
	var u, K, L, v, n, N, O, w int32
	_, _, _, _, _ = x, G, I, J, N
	x = 2190280
	y = m.G0
	c = y - 32
	m.G0 = c
	if !guarded && m.MemSize.Load() < uint64(_consts[107]) {
		panic(oob{})
	}
	z = *(*int64)(unsafe.Add(a, _consts[108]))
	m.StepsLeft = b - 1
	A = Fn15861(m, z, 46)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		goto e
	}
	if guarded && uint64(c+16) >= m.MaxMem || !guarded && uint64(c+16)|(m.MemSize.Load()-uint64(c+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+16))) = 267589
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+8)) = 105
	*(*int64)(unsafe.Add(a, uint64(c))) = 267572
	m.StepsLeft = b - 1
	Fn1400(m, 267543, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn319(m, 267609, 0)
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
	if !guarded && m.MemSize.Load() < uint64(_consts[109]) {
		panic(oob{})
	}
	B = *(*int64)(unsafe.Add(a, _consts[110]))
	if B == 0 {
		goto g
	}
	w = u
h:
	m.G0 = c + 32
	goto f
g:
	m.StepsLeft = b - 1
	Fn1364(m, 11992728)
	a = m.M
	b = m.StepsLeft
	o = *(*int64)(unsafe.Add(a, _consts[108]))
	m.StepsLeft = b - 1
	C = Fn15858(m, o)
	a = m.M
	b = m.StepsLeft
	if !guarded && m.MemSize.Load() < uint64(_consts[101]) {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, _consts[102]))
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
	K = Fn15860(m, D, o, g)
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
	N = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[103]), 65535, base.Ui32(int32(1))))
	O = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[29]))))
	if O != 0 {
		goto j
	}
k:
	w = n
	goto h
a:
	j = 2190328
	e = 0
	h = 11992736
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
	F = 11992736
	f = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, _consts[110])) = F
	*(*int64)(unsafe.Add(a, _consts[111])) = f
	*(*int64)(unsafe.Add(a, _consts[102])) = j
	if f == 0 {
		goto d
	}
	if guarded && uint64(f+8) >= m.MaxMem || !guarded && uint64(f+8)|(m.MemSize.Load()-uint64(f+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f+8))) = j
d:
	G = 11992744
	if !guarded && m.MemSize.Load() < uint64(_consts[105]) {
		panic(oob{})
	}
	H = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, _consts[101])) = H + 1
	I = 11992752
	if !guarded && m.MemSize.Load() < uint64(_consts[106]) {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, _consts[105]))
	t = 0
	*(*int64)(unsafe.Add(a, _consts[105])) = t
	v = 0
	if l == t {
		n = v
		goto c
	}
	m.StepsLeft = b - 1
	Fn2876(m, l, l)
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
	*(*int64)(unsafe.Add(a, _consts[110])) = e
	*(*int64)(unsafe.Add(a, _consts[111])) = E
	*(*int64)(unsafe.Add(a, uint64(e))) = j
	goto d
j:
	m.StepsLeft = b - 1
	Fn218(m, 11992728)
	a = m.M
	b = m.StepsLeft
	goto k
}
func Fn6358(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn6315(m, l0, l1, 1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn6359(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn3785(m, l0, 2806, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn6360(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn6316(m, l0, l1, 2807)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn6376(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, c, z, A, B, o, C, p, q, g, d, D, i, r, s int64
	var j, e, h, k, E, F, f, G, H, I, l, t, J int64
	var u, K, L, v, n, N, O, w int32
	_, _, _, _, _ = x, G, I, J, N
	x = 2190352
	y = m.G0
	c = y - 32
	m.G0 = c
	if !guarded && m.MemSize.Load() < uint64(_consts[112]) {
		panic(oob{})
	}
	z = *(*int64)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	A = Fn15861(m, z, 46)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		goto e
	}
	if guarded && uint64(c+16) >= m.MaxMem || !guarded && uint64(c+16)|(m.MemSize.Load()-uint64(c+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+16))) = 267589
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+8)) = 105
	*(*int64)(unsafe.Add(a, uint64(c))) = 267572
	m.StepsLeft = b - 1
	Fn1400(m, 267543, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn319(m, 267609, 0)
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
	if !guarded && m.MemSize.Load() < uint64(_consts[114]) {
		panic(oob{})
	}
	B = *(*int64)(unsafe.Add(a, _consts[115]))
	if B == 0 {
		goto g
	}
	w = u
h:
	m.G0 = c + 32
	goto f
g:
	m.StepsLeft = b - 1
	Fn1364(m, 11992728)
	a = m.M
	b = m.StepsLeft
	o = *(*int64)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	C = Fn15858(m, o)
	a = m.M
	b = m.StepsLeft
	if !guarded && m.MemSize.Load() < uint64(_consts[101]) {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, _consts[102]))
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
	K = Fn15860(m, D, o, g)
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
	N = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[103]), 65535, base.Ui32(int32(1))))
	O = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[29]))))
	if O != 0 {
		goto j
	}
k:
	w = n
	goto h
a:
	j = 2190400
	e = 0
	h = 11992736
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
	F = 11992736
	f = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, _consts[115])) = F
	*(*int64)(unsafe.Add(a, _consts[116])) = f
	*(*int64)(unsafe.Add(a, _consts[102])) = j
	if f == 0 {
		goto d
	}
	if guarded && uint64(f+8) >= m.MaxMem || !guarded && uint64(f+8)|(m.MemSize.Load()-uint64(f+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f+8))) = j
d:
	G = 11992744
	if !guarded && m.MemSize.Load() < uint64(_consts[105]) {
		panic(oob{})
	}
	H = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, _consts[101])) = H + 1
	I = 11992752
	if !guarded && m.MemSize.Load() < uint64(_consts[106]) {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, _consts[105]))
	t = 0
	*(*int64)(unsafe.Add(a, _consts[105])) = t
	v = 0
	if l == t {
		n = v
		goto c
	}
	m.StepsLeft = b - 1
	Fn2876(m, l, l)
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
	*(*int64)(unsafe.Add(a, _consts[115])) = e
	*(*int64)(unsafe.Add(a, _consts[116])) = E
	*(*int64)(unsafe.Add(a, uint64(e))) = j
	goto d
j:
	m.StepsLeft = b - 1
	Fn218(m, 11992728)
	a = m.M
	b = m.StepsLeft
	goto k
}
func Fn6378(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn6315(m, l0, l1, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn6379(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn3785(m, l0, 2826, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn6380(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn6316(m, l0, l1, 2827)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn6394(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	_ = b
	m.StepsLeft = a - 1
	b = Fn6392(m, l0, 1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn6419(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn3995(m, l0, l1, 2864)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn6442(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn3785(m, l0, 2870, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn6515(m *base.Module, l0 int64, l1 int64) int32 {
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
	*(*int64)(unsafe.Add(c, uint64(a)+136)) = 2905
	*(*int32)(unsafe.Add(c, uint64(a)+16)) = e
	m.StepsLeft = b - 1
	Fn4706(m, a)
	c = m.M
	b = m.StepsLeft
	d = *(*int64)(unsafe.Add(c, uint64(a)))
	if d != 0 {
		if guarded && uint64(d - -64) >= m.MaxMem || !guarded && uint64(d - -64)|(m.MemSize.Load()-uint64(d - -64 + 8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(c, uint64(d - -64))) = 1990
		m.StepsLeft = b - 1
		Fn7808(m, d)
		c = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn7871(m, d)
		c = m.M
		b = m.StepsLeft
	} else {
	}
	m.G0 = a + 144
	m.StepsLeft = b
	return 0
}
func Fn6516(m *base.Module, l0 int64) {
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
	*(*int64)(unsafe.Add(a, uint64(c)+168)) = 2905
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
	*(*int64)(unsafe.Add(a, uint64(c+16))) = 278845
	*(*int32)(unsafe.Add(a, uint64(c)+8)) = 1487
	*(*int64)(unsafe.Add(a, uint64(c))) = 278821
	m.StepsLeft = b - 1
	Fn1400(m, 278792, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn319(m, 278863, 0)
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
	d = Fn15921(m, w+i, n)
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
	Fn4706(m, c+32)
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
	Fn2595(m, d)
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
	*(*int64)(unsafe.Add(a, uint64(f - -64))) = 1990
	m.StepsLeft = b - 1
	Fn7808(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7871(m, f)
	a = m.M
	b = m.StepsLeft
	goto f
}
func Fn6517(m *base.Module, l0 int64, l1 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn4699(m, l0, l1, 2905)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn6521(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn3785(m, l0, 2906, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn6535(m *base.Module, l0 int64) {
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
	Fn1339(m, l0+512)
	a = m.M
	d = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(l0+464))) = e
	*(*int64)(unsafe.Add(a, uint64(l0+456))) = e
	*(*int32)(unsafe.Add(a, uint64(l0+508))) = j
	m.StepsLeft = d
	return
}
func Fn6564(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, j, f, d, c, g, k, l int64
	var n, o, p, q, h, i int32
	_, _, _, _ = k, l, n, p
	e = 2190664
	if !guarded && m.MemSize.Load() < uint64(_consts[117]) {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(b, _consts[118]))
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
	*(*int64)(unsafe.Add(b, _consts[119])) = f
	m.StepsLeft = a - 1
	Fn1364(m, 12008920)
	b = m.M
	a = m.StepsLeft
	d = *(*int64)(unsafe.Add(b, _consts[120]))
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
	if !guarded && m.MemSize.Load() < uint64(_consts[121]) {
		panic(oob{})
	}
	n = int32(base.AtomicRmwAddLane(unsafe.Add(b, _consts[122]), 65535, base.Ui32(int32(1))))
	o = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[29]))))
	if o != 0 {
		goto g
	}
h:
	i = -16
	goto d
a:
	*(*int64)(unsafe.Add(b, _consts[118])) = d
	*(*int64)(unsafe.Add(b, _consts[120])) = e
	l = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[121]) {
		panic(oob{})
	}
	p = int32(base.AtomicRmwAddLane(unsafe.Add(b, _consts[122]), 65535, base.Ui32(int32(1))))
	q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[29]))))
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
	Fn218(m, 12008920)
	b = m.M
	a = m.StepsLeft
	goto h
i:
	m.StepsLeft = a - 1
	Fn218(m, 12008920)
	b = m.M
	a = m.StepsLeft
	goto j
}
func Fn6567(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, j, f, d, c, g, k, l int64
	var n, o, p, q, h, i int32
	_, _, _, _ = k, l, n, p
	e = 2190728
	if !guarded && m.MemSize.Load() < uint64(_consts[123]) {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(b, _consts[124]))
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
	*(*int64)(unsafe.Add(b, _consts[125])) = f
	m.StepsLeft = a - 1
	Fn1364(m, 12008920)
	b = m.M
	a = m.StepsLeft
	d = *(*int64)(unsafe.Add(b, _consts[120]))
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
	if !guarded && m.MemSize.Load() < uint64(_consts[121]) {
		panic(oob{})
	}
	n = int32(base.AtomicRmwAddLane(unsafe.Add(b, _consts[122]), 65535, base.Ui32(int32(1))))
	o = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[29]))))
	if o != 0 {
		goto g
	}
h:
	i = -16
	goto d
a:
	*(*int64)(unsafe.Add(b, _consts[124])) = d
	*(*int64)(unsafe.Add(b, _consts[120])) = e
	l = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[121]) {
		panic(oob{})
	}
	p = int32(base.AtomicRmwAddLane(unsafe.Add(b, _consts[122]), 65535, base.Ui32(int32(1))))
	q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[29]))))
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
	Fn218(m, 12008920)
	b = m.M
	a = m.StepsLeft
	goto h
i:
	m.StepsLeft = a - 1
	Fn218(m, 12008920)
	b = m.M
	a = m.StepsLeft
	goto j
}
func Fn6618(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	b = l1 + 80
	m.StepsLeft = a - 1
	Fn1320(m, b)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn6598(m, l1)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1323(m, b)
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn6629(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+172) >= m.MaxMem || !guarded && uint64(l0+172)|(m.MemSize.Load()-uint64(l0+172+4)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, uint64(l0+172)))
	return a
}
func Fn6630(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+168) >= m.MaxMem || !guarded && uint64(l0+168)|(m.MemSize.Load()-uint64(l0+168+4)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, uint64(l0+168)))
	return a
}
func Fn6632(m *base.Module, l0 int64, l1 int64) {
	a := m.M
	if guarded && uint64(l0+8) >= m.MaxMem || !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+8))) = l1
	return
}
func Fn6669(m *base.Module, l0 int64) {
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
	Fn1364(m, q)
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
	if !guarded && m.MemSize.Load() < uint64(_consts[28]) {
		panic(oob{})
	}
	L = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[29]))))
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
	if !guarded && m.MemSize.Load() < uint64(_consts[126]) {
		panic(oob{})
	}
	N = *(*int32)(unsafe.Add(a, _consts[127]))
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
	Fn1364(m, r)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint64(l0)))
	s = r
	A = J | 8
	goto c
d:
	m.StepsLeft = b - 1
	Fn218(m, s)
	a = m.M
	b = m.StepsLeft
	goto a
e:
	c = *(*int64)(unsafe.Add(a, uint64(o)))
	g = int64(uint64(l0*7046029254386353131)>>55) & 496
	t = g + 12009208
	m.StepsLeft = b - 1
	Fn1364(m, t)
	a = m.M
	b = m.StepsLeft
	e = g + 12009200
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
	Fn15834(m, d, e)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(g+12009208)|(m.MemSize.Load()-uint64(g+12009208+2)) >= 1<<48 {
		panic(oob{})
	}
	O = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(g+12009208)), 65535, base.Ui32(int32(1))))
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[29]))))
	if P != 0 {
		goto k
	}
l:
	goto f
g:
	m.StepsLeft = b - 1
	Fn15835(m, d, e)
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
	Fn218(m, t)
	a = m.M
	b = m.StepsLeft
	goto l
}
func Fn6807(m *base.Module, l0 int64, l1 int64) int32 {
	return -107
}
func Fn6809(m *base.Module, l0 int64) {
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
	Fn1339(m, l0+464)
	a = m.M
	d = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(l0+416))) = e
	*(*int64)(unsafe.Add(a, uint64(l0+408))) = e
	*(*int32)(unsafe.Add(a, uint64(l0+460))) = i
	m.StepsLeft = d
	return
}
func Fn6821(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn3778(m, l0, 3102)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn6857(m *base.Module, l0 int64) {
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
	Fn1339(m, l0+496)
	a = m.M
	d = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(l0+448))) = e
	*(*int64)(unsafe.Add(a, uint64(l0+440))) = e
	*(*int32)(unsafe.Add(a, uint64(l0+492))) = i
	m.StepsLeft = d
	return
}
func Fn6858(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32 {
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
	n = Fn6909(m, e)
	c = m.M
	a = m.StepsLeft
	if n == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	s = Fn6862(m, n, l3, j)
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
	h = Fn6862(m, u, l3, j)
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
	Fn322(m, 441472, 139, l, l)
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
func Fn6860(m *base.Module, l0 int64, l1 int32) int32 {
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
	n = Fn6909(m, e)
	c = m.M
	a = m.StepsLeft
	if n == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	s = Fn6862(m, n, l1, j)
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
	h = Fn6862(m, u, l1, j)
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
	Fn322(m, 441472, 139, l, l)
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
func Fn6909(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+544) >= m.MaxMem || !guarded && uint64(l0+544)|(m.MemSize.Load()-uint64(l0+544+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+544)))
	return a
}
func Fn6915(m *base.Module, l0 int64, l1 int64) {
	a := m.M
	if guarded && uint64(l0-32) >= m.MaxMem || !guarded && uint64(l0-32)|(m.MemSize.Load()-uint64(l0-32+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0-32))) = l1
	return
}
func Fn7003(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn7004(m, l1, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn7007(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn7004(m, l1, 1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn7022(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn3995(m, l0, l1, 3179)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn7045(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn7042(m, l0, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn7062(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn4551(m, l0, l1, 3196)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn7064(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn3777(m, l0, 3197)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn7090(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn7091(m, l0, l1, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn7092(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn7091(m, l0, l1, 512)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn7142(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32 {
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
	if !guarded && m.MemSize.Load() < uint64(_consts[42]) {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, _consts[43]))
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
	d = Fn7157(m, l2)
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
	E = Fn7095(m, d, b)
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
	F = Fn15572(m, d)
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
	if !guarded && m.MemSize.Load() < uint64(_consts[42]) {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(a, _consts[43]))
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
	D = Fn7111(m, d, b)
	a = m.M
	c = m.StepsLeft
	n = D
	goto j
k:
	if 0 < s {
		goto a
	}
	m.StepsLeft = c - 1
	Fn8312(m, e, 3)
	a = m.M
	c = m.StepsLeft
	goto a
}
func Fn7199(m *base.Module, l0 int64) {
	a := m.M
	if guarded && uint64(l0+40) >= m.MaxMem || !guarded && uint64(l0+40)|(m.MemSize.Load()-uint64(l0+40+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+40))) = 1
	return
}
func Fn7263(m *base.Module, l0 int64) {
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
	*(*int64)(unsafe.Add(a, uint64(b+368))) = 3355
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
	Fn8259(m, s, 0, b, J, K)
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
	u = Fn3710(m, O, p, s)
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
	Fn3244(m, b)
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
	Fn7265(m, p, u)
	a = m.M
	d = m.StepsLeft
	goto m
n:
	if 0 < G {
		goto a
	}
	m.StepsLeft = d - 1
	Fn8312(m, n, 3)
	a = m.M
	d = m.StepsLeft
	goto a
}
func Fn7378(m *base.Module, l0 int64) {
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
	Fn1339(m, l0+472)
	a = m.M
	d = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(l0+424))) = e
	*(*int64)(unsafe.Add(a, uint64(l0+416))) = e
	*(*int32)(unsafe.Add(a, uint64(l0+468))) = i
	m.StepsLeft = d
	return
}
func Fn7382(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn7366(m, l2, l3, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn7394(m *base.Module, l0 int64) {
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
			p = Fn8315(m, g, 12010152)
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
				if !guarded && m.MemSize.Load() < uint64(_consts[128]) {
					panic(oob{})
				}
				q = int32(base.AtomicRmwAddLane(unsafe.Add(b, _consts[129]), 65535, base.Ui32(int32(1))))
				r = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[29]))))
				if r != 0 {
					m.StepsLeft = a - 1
					Fn218(m, 12010152)
					b = m.M
					a = m.StepsLeft
				} else {
				}
				m.StepsLeft = a - 1
				Fn791(m, g, 1675296)
				b = m.M
				a = m.StepsLeft
				h = c + 1128
				if !guarded && m.MemSize.Load() < uint64(_consts[130]) {
					panic(oob{})
				}
				n = *(*int64)(unsafe.Add(b, _consts[131]))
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
					i = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(b, _consts[131])), base.Ui64(d), base.Ui64(h)))
					if d != i {
						d = i
						continue
					}
					break
					break
				}
				if d != 0 {
				} else {
					o = *(*int64)(unsafe.Add(b, _consts[132]))
					m.StepsLeft = a - 1
					s = Fn564(m, 16, o, 2196056)
					b = m.M
					a = m.StepsLeft
				}
			}
		}
	}
	m.StepsLeft = a
	return
}
func Fn7396(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0-40) >= m.MaxMem || !guarded && uint64(l0-40)|(m.MemSize.Load()-uint64(l0-40+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0-40)))
	return a
}
func Fn7430(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	return -1
}
func Fn7448(m *base.Module, l0 int64) {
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
	if !guarded && m.MemSize.Load() < uint64(_consts[133]) {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	w = Fn564(m, 16, s, 2196240)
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
	Fn8312(m, c, 3)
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
	n = Fn1365(m, l+h)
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
	Fn1368(m, q+h, n)
	a = m.M
	b = m.StepsLeft
	goto d
}
func Fn7465(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	var c int32
	b = 0
	m.StepsLeft = a - 1
	c = Fn7457(m, b, b)
	a = m.StepsLeft
	m.StepsLeft = a
	return c
}
func Fn7472(m *base.Module, l0 int64) {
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
		Fn7416(m, e)
		b = m.M
		a = m.StepsLeft
		if !guarded && uint64(l0+32)|(m.MemSize.Load()-uint64(l0+32+8)) >= 1<<48 {
			panic(oob{})
		}
		f = *(*int64)(unsafe.Add(b, uint64(l0+32)))
		m.StepsLeft = a - 1
		Fn7416(m, f)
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
				Fn820(m, c)
				b = m.M
				a = m.StepsLeft
			}
		}
		if !guarded && uint64(l0+48)|(m.MemSize.Load()-uint64(l0+48+8)) >= 1<<48 {
			panic(oob{})
		}
		h = *(*int64)(unsafe.Add(b, uint64(l0+48)))
		m.StepsLeft = a - 1
		Fn3244(m, h)
		b = m.M
		a = m.StepsLeft
		if guarded && uint64(l0 - -64) >= m.MaxMem || !guarded && uint64(l0 - -64)|(m.MemSize.Load()-uint64(l0 - -64 + 8)) >= 1<<48 {
			panic(oob{})
		}
		i = *(*int64)(unsafe.Add(b, uint64(l0 - -64)))
		m.StepsLeft = a - 1
		Fn677(m, i)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn3244(m, l0)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn7482(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	var c int32
	m.StepsLeft = a - 1
	b = Fn3275(m, l0)
	a = m.StepsLeft
	c = base.B2i32(b == 0)
	if c|c == 0 {
		base.MemoryFill64(m, l0, int32(0), b)
	} else {
	}
	m.StepsLeft = a - 1
	Fn3244(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn7499(m *base.Module, l0 int64, l1 int64) int32 {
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
	g = Fn7521(m, i, 1672448, 25, f)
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
func Fn7644(m *base.Module, l0 int64, l1 int64, l2 int32) int32 {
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
	if !guarded && m.MemSize.Load() < uint64(_consts[134]) {
		panic(oob{})
	}
	y = int64(*(*uint32)(unsafe.Add(a, _consts[135])))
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
	u = Fn7668(m, e, l, b, 1)
	a = m.M
	c = m.StepsLeft
	n = 0
	z = *(*int64)(unsafe.Add(a, uint64(f)))
	k = 0
	m.StepsLeft = c - 1
	v = Fn7652(m, z, l0, u, b, k, n, k, k)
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
func Fn7647(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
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
	if !guarded && m.MemSize.Load() < uint64(_consts[134]) {
		panic(oob{})
	}
	y = int64(*(*uint32)(unsafe.Add(a, _consts[135])))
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
	u = Fn7668(m, e, l, b, 1)
	a = m.M
	c = m.StepsLeft
	n = 0
	z = *(*int64)(unsafe.Add(a, uint64(f)))
	k = 0
	m.StepsLeft = c - 1
	v = Fn7652(m, z, l0, u, b, k, n, k, k)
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
func Fn7648(m *base.Module, l0 int64, l1 int64) int32 {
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
	if !guarded && m.MemSize.Load() < uint64(_consts[134]) {
		panic(oob{})
	}
	y = int64(*(*uint32)(unsafe.Add(a, _consts[135])))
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
	u = Fn7668(m, e, l, b, 1)
	a = m.M
	c = m.StepsLeft
	n = 0
	z = *(*int64)(unsafe.Add(a, uint64(f)))
	k = 0
	m.StepsLeft = c - 1
	v = Fn7652(m, z, l0, u, b, k, n, k, k)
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
func Fn7649(m *base.Module, l0 int64, l1 int64) int32 {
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
	if !guarded && m.MemSize.Load() < uint64(_consts[134]) {
		panic(oob{})
	}
	y = int64(*(*uint32)(unsafe.Add(a, _consts[135])))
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
	u = Fn7668(m, e, l, b, 1)
	a = m.M
	c = m.StepsLeft
	n = 0
	z = *(*int64)(unsafe.Add(a, uint64(f)))
	k = 0
	m.StepsLeft = c - 1
	v = Fn7652(m, z, l0, u, b, k, n, k, k)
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
func Fn7650(m *base.Module, l0 int64) int32 {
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
	if !guarded && m.MemSize.Load() < uint64(_consts[134]) {
		panic(oob{})
	}
	y = int64(*(*uint32)(unsafe.Add(a, _consts[135])))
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
	u = Fn7668(m, e, l, b, 1)
	a = m.M
	c = m.StepsLeft
	n = 0
	z = *(*int64)(unsafe.Add(a, uint64(f)))
	k = 0
	m.StepsLeft = c - 1
	v = Fn7652(m, z, l0, u, b, k, n, k, k)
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
func Fn7698(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int64
	b = 12016296
	if !guarded && m.MemSize.Load() < uint64(_consts[136]) {
		panic(oob{})
	}
	c = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(m.M, _consts[137])), base.Ui64(int64(-256))))
	if c&-253 == 258 {
		m.StepsLeft = a - 1
		Fn1350(m, b)
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn7716(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn7719(m, l0, 1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn7718(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn7719(m, l0, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn7746(m *base.Module, l0 int64) int64 {
	return l0 - 648
}
func Fn7760(m *base.Module, l0 int64) {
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
	Fn1339(m, l0+1112)
	a = m.M
	d = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(l0+1064))) = e
	*(*int64)(unsafe.Add(a, uint64(l0+1056))) = e
	*(*int32)(unsafe.Add(a, uint64(l0+1108))) = i
	m.StepsLeft = d
	return
}
func Fn7765(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn4105(m, l0+648)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn7781(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn4693(m, l1, 3606)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn7784(m *base.Module, l0 int64) {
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
	*(*int64)(unsafe.Add(a, uint64(c)+168)) = 3606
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
	*(*int64)(unsafe.Add(a, uint64(c+16))) = 278845
	*(*int32)(unsafe.Add(a, uint64(c)+8)) = 1487
	*(*int64)(unsafe.Add(a, uint64(c))) = 278821
	m.StepsLeft = b - 1
	Fn1400(m, 278792, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn319(m, 278863, 0)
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
	d = Fn15921(m, w+i, n)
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
	Fn4706(m, c+32)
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
	Fn2595(m, d)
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
	*(*int64)(unsafe.Add(a, uint64(f - -64))) = 1990
	m.StepsLeft = b - 1
	Fn7808(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7871(m, f)
	a = m.M
	b = m.StepsLeft
	goto f
}
func Fn7851(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn3244(m, l0-24)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn7942(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	return l2
}
func Fn7958(m *base.Module, l0 int64, l1 int32) {
	a := m.M
	if guarded && uint64(l0+40) >= m.MaxMem || !guarded && uint64(l0+40)|(m.MemSize.Load()-uint64(l0+40+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0+40))) = l1
	return
}
func Fn7966(m *base.Module, l0 int64) {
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
	Fn7810(m, l0)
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
	Fn3188(m, t, w)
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
	*(*int64)(unsafe.Add(a, uint64(e+16))) = 484032
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e)+8)) = 845
	*(*int64)(unsafe.Add(a, uint64(e))) = 483976
	m.StepsLeft = c - 1
	Fn1400(m, 483988, e)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn319(m, 484027, 0)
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
	if guarded && uint64(n<<3+11969776) >= m.MaxMem || !guarded && uint64(n<<3+11969776)|(m.MemSize.Load()-uint64(n<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	W = *(*int64)(unsafe.Add(a, uint64(n<<3+11969776)))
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
func Fn7968(m *base.Module, l0 int64) {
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
	Fn7810(m, l0)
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
	*(*int64)(unsafe.Add(a, uint64(c+16))) = 484032
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+8)) = 845
	*(*int64)(unsafe.Add(a, uint64(c))) = 483976
	m.StepsLeft = d - 1
	Fn1400(m, 483988, c)
	a = m.M
	d = m.StepsLeft
	m.StepsLeft = d - 1
	Fn319(m, 484027, 0)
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
	if guarded && uint64(j<<3+11969776) >= m.MaxMem || !guarded && uint64(j<<3+11969776)|(m.MemSize.Load()-uint64(j<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(a, uint64(j<<3+11969776)))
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
func Fn8034(m *base.Module, l0 int64) {
	d := m.M
	var b, c, e, a int64
	var f int32
	b = m.G1
	if guarded && uint64(b+12) >= m.MaxMem || !guarded && uint64(b+12)|(m.MemSize.Load()-uint64(b+12+4)) >= 1<<48 {
		panic(oob{})
	}
	c = int64(*(*uint32)(unsafe.Add(d, uint64(b+12))))
	if guarded && uint64(c<<3+11969776) >= m.MaxMem || !guarded && uint64(c<<3+11969776)|(m.MemSize.Load()-uint64(c<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(d, uint64(c<<3+11969776)))
	a = e + 115584
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+4)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int32)(unsafe.Add(d, uint64(a)))
	*(*int32)(unsafe.Add(d, uint64(a))) = f | base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(int32(4)))%64))
	return
}
func Fn8042(m *base.Module, l0 int64) {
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
		Fn3244(m, d)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn3244(m, c)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn8136(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	return 0
}
func Fn8137(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) {
	return
}
func Fn8161(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn7844(m, 2202912)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn8187(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn7844(m, 2203200)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn8417(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+8) >= m.MaxMem || !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+8)))
	return a
}
func Fn8418(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+16) >= m.MaxMem || !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+16)))
	return a
}
func Fn8436(m *base.Module, l0 int64) int32 {
	return base.B2i32(18446744073709551496 < uint64(l0))
}
func Fn8519(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, d, b, e int64
	c = 12019560
	d = 0
	b = m.G1
	if !guarded && m.MemSize.Load() < uint64(_consts[138]) {
		panic(oob{})
	}
	e = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(m.M, _consts[139])), base.Ui64(b), base.Ui64(d)))
	if e != b {
		m.StepsLeft = a - 1
		Fn1324(m, c)
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn8526(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	return 0
}
func Fn8545(m *base.Module, l0 int64) int64 {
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
func Fn8586(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+564) >= m.MaxMem || !guarded && uint64(l0+564)|(m.MemSize.Load()-uint64(l0+564+1)) >= 1<<48 {
		panic(oob{})
	}
	a = int32(*(*uint8)(unsafe.Add(b, uint64(l0+564))))
	return a
}
func Fn8593(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn1491(m, 10)
	a = m.StepsLeft
	if b != 0 {
		m.StepsLeft = a - 1
		Fn1499(m, b)
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn8602(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn8603(m, l0, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn8606(m *base.Module, l0 int64, l1 int64) int64 {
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
	d = Fn8612(m, c, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return d
}
func Fn8633(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, s, d, l, t, u, v, w, b, f, h, j, i, x, e, y int64
	var z, A int64
	var n, B, C, o, p, q, k, g int32
	r = 531368
	s = m.G0
	d = s - 48
	m.G0 = d
	if !guarded && m.MemSize.Load() < uint64(_consts[140]) {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, _consts[141]))
	t = *(*int64)(unsafe.Add(a, _consts[142]))
	if t != 0 {
		goto d
	}
	if l == 0 {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, _consts[143]))
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+24)) = v
	*(*int64)(unsafe.Add(a, uint64(d)+16)) = 639809
	m.StepsLeft = c - 1
	Fn1400(m, 639824, d+16)
	a = m.M
	c = m.StepsLeft
	g = -22
a:
	m.G0 = d + 48
	m.StepsLeft = c
	return g
b:
	if !guarded && m.MemSize.Load() < uint64(_consts[58]) {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = c - 1
	b = Fn3269(m, w, 3520, 400)
	a = m.M
	c = m.StepsLeft
	if b == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn15735(m, b+152, 4602, 4603)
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
	Fn1319(m, b+120)
	a = m.M
	c = m.StepsLeft
	x = *(*int64)(unsafe.Add(a, _consts[143]))
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d))) = x
	e = b + 24
	m.StepsLeft = c - 1
	o = Fn9565(m, e, 639864, d)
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
	*(*int64)(unsafe.Add(a, uint64(b - -64))) = 639872
	if !guarded && m.MemSize.Load() < uint64(_consts[61]) {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(a, _consts[62]))
	if guarded && uint64(b+56) >= m.MaxMem || !guarded && uint64(b+56)|(m.MemSize.Load()-uint64(b+56+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+56))) = y
	m.StepsLeft = c - 1
	p = Fn15759(m, b)
	a = m.M
	c = m.StepsLeft
	if p != 0 {
		k = p
		goto c
	}
	z = *(*int64)(unsafe.Add(a, _consts[144]))
	m.StepsLeft = c - 1
	q = Fn5503(m, e, z)
	a = m.M
	c = m.StepsLeft
	if q == 0 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn15755(m, e)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int64)(unsafe.Add(a, uint64(e)))
	m.StepsLeft = c - 1
	Fn2740(m, A)
	a = m.M
	c = m.StepsLeft
	k = q
c:
	m.StepsLeft = c - 1
	Fn3244(m, b)
	a = m.M
	c = m.StepsLeft
	g = k
	goto a
d:
	if l != 0 {
		goto b
	}
	u = *(*int64)(unsafe.Add(a, _consts[143]))
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+40)) = u
	*(*int64)(unsafe.Add(a, uint64(d)+32)) = 639809
	m.StepsLeft = c - 1
	Fn1400(m, 639767, d+32)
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
func Fn8635(m *base.Module, l0 int64, l1 int64) int64 {
	return -5
}
func Fn8636(m *base.Module, l0 int64, l1 int64) int32 {
	return 349
}
func Fn8637(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	return -25
}
func Fn8679(m *base.Module, l0 int64, l1 int64) int32 {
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
	e = Fn254(m, l0, l1, c)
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
func Fn8680(m *base.Module, l0 int64, l1 int64) int32 {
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
		d = Fn255(m, l0, l1, b)
		a = m.StepsLeft
		c = d
	}
	m.StepsLeft = a
	return base.I32_wrap_i64(c)
}
func Fn8706(m *base.Module, l0 int64) {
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
	f = Fn593(m, c, 2)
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
			if !guarded && m.MemSize.Load() < uint64(_consts[13]) {
				panic(oob{})
			}
			i = int32(*(*uint8)(unsafe.Add(b, _consts[16])))
			if i != 0 {
			} else {
				j = 1
				*(*uint8)(unsafe.Add(b, _consts[16])) = uint8(j)
				e = 0
				m.StepsLeft = a - 1
				Fn322(m, 146685, 4587, e, e)
				b = m.M
				a = m.StepsLeft
			}
		}
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[145]) {
		panic(oob{})
	}
	k = int32(*(*uint8)(unsafe.Add(b, _consts[146])))
	if k != 0 {
		m.StepsLeft = a - 1
		l = Fn589(m, c, 1)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a - 1
	Fn595(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn8707(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	_ = b
	m.StepsLeft = a - 1
	b = Fn589(m, l0+16, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn8732(m *base.Module, l0 int64) int32 {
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
	u = Fn1365(m, q)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(l0+408) >= m.MaxMem || !guarded && uint64(l0+408)|(m.MemSize.Load()-uint64(l0+408+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, uint64(l0+408)))
	m.StepsLeft = b - 1
	Fn1368(m, q, u)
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
	y = Fn8599(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	z = Fn8598(m, l0)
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
	Fn1400(m, 533900, c)
	a = m.M
	b = m.StepsLeft
	f = k
	goto a
e:
	m.StepsLeft = b - 1
	r = Fn351(m)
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
	Fn471(m, p, n, 1)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	x = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(d))), base.Ui64(int64(2))))
	o = -512
	goto g
}
func Fn8739(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64) int64 {
	return -95
}
func Fn8740(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	return -95
}
func Fn8767(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn319(m, 535224, 0)
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8776(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn2909(m, 0, 0, 1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn8779(m *base.Module, l0 int32) {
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
	t = Fn1785(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1855(m, d, 184608, d)
	b = m.M
	a = m.StepsLeft
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+20)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(c)+16)) = 8
	m.StepsLeft = a - 1
	Fn1855(m, d, 184635, c+16)
	b = m.M
	a = m.StepsLeft
	*(*int64)(unsafe.Add(b, uint64(c))) = t
	m.StepsLeft = a - 1
	Fn1855(m, d, 184664, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1855(m, d, 184683, d)
	b = m.M
	a = m.StepsLeft
	u = d
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[52]) {
		panic(oob{})
	}
	B = int64(*(*uint16)(unsafe.Add(b, _consts[21])))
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
	C = int64(*(*uint16)(unsafe.Add(b, _consts[21])))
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
	Fn1856(m, k, q, t)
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
	D = Fn1971(m, n)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1857(m, l, D, n)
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
func Fn8780(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var e, a, d, f int64
	var g int32
	_ = g
	if !guarded && m.MemSize.Load() < uint64(_consts[32]) {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(c, _consts[147]))
	m.StepsLeft = b - 1
	a = Fn3269(m, e, 2080, 32)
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
		*(*int64)(unsafe.Add(c, uint64(a+24))) = 1920
		d = a + 8
		*(*int64)(unsafe.Add(c, uint64(d))) = d
		*(*int64)(unsafe.Add(c, uint64(a+16))) = d
		f = *(*int64)(unsafe.Add(c, _consts[132]))
		m.StepsLeft = b - 1
		g = Fn564(m, 16, f, a)
		c = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn8783(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn949(m, 2)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn8793(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn1439(m, 2206008)
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn8816(m *base.Module, l0 int32, l1 int64, l2 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn246(m, 1, l1, l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn8828(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn8829(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn8906(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	return l2
}
func Fn8912(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	return -28
}
func Fn8925(m *base.Module, l0 int64) int32 {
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
	if !guarded && m.MemSize.Load() < uint64(_consts[148]) {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(e, _consts[149])) = uint8(d)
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
func Fn8926(m *base.Module, l0 int64) int32 {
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
	if !guarded && m.MemSize.Load() < uint64(_consts[150]) {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(e, _consts[148])) = uint8(d)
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
func Fn8938(m *base.Module, l0 int64, l1 int64) int64 {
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
	j = Fn8247(m, b, l, l1)
	a = m.M
	c = m.StepsLeft
	n = 2211752
	m.StepsLeft = c - 1
	s = Fn1365(m, n)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn8366(m, 2211632, b, j)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1368(m, n, s)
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
	x = Fn945(m)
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
func Fn8954(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, d, b, e int64
	c = 12021448
	d = 0
	b = m.G1
	if !guarded && m.MemSize.Load() < uint64(_consts[151]) {
		panic(oob{})
	}
	e = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(m.M, _consts[152])), base.Ui64(b), base.Ui64(d)))
	if e != b {
		m.StepsLeft = a - 1
		Fn1324(m, c)
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn9007(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn9008(m, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9026(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn9027(m, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9032(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0)))
	return a + 12
}
func Fn9036(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+28) >= m.MaxMem || !guarded && uint64(l0+28)|(m.MemSize.Load()-uint64(l0+28+1)) >= 1<<48 {
		panic(oob{})
	}
	a = int32(*(*uint8)(unsafe.Add(b, uint64(l0+28))))
	return a
}
func Fn9037(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+29) >= m.MaxMem || !guarded && uint64(l0+29)|(m.MemSize.Load()-uint64(l0+29+1)) >= 1<<48 {
		panic(oob{})
	}
	a = int32(*(*uint8)(unsafe.Add(b, uint64(l0+29))))
	return a
}
func Fn9102(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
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
		d = Fn9100(m, l0, l1, l2)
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
			Fn9253(m, k, 2, 599256, c)
			a = m.M
			b = m.StepsLeft
			t = *(*int32)(unsafe.Add(a, uint64(f)))
			if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+4)) >= 1<<48 {
				panic(oob{})
			}
			*(*int32)(unsafe.Add(a, uint64(l1))) = t
			l = l2 + 160
			m.StepsLeft = b - 1
			Fn1320(m, l)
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
			Fn1323(m, l)
			a = m.M
			b = m.StepsLeft
			j = 0
		}
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return j
}
func Fn9172(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn9171(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9228(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn9227(m, l0, l1, l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn9267(m *base.Module, l0 int64) int64 {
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
	Fn9253(m, k, f, 611186, a)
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
	Fn8312(m, d, h)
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
func Fn9317(m *base.Module, l0 int64, l1 int64, l2 int32) int32 {
	return 0
}
func Fn9351(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn9350(m, l0-16)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9362(m *base.Module, l0 int64) int32 {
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
	l = Fn9124(m, l0)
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
	G = Fn9587(m, v)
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
	*(*int64)(unsafe.Add(a, uint64(c+32))) = 621692
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+24)) = x
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = G
	m.StepsLeft = b - 1
	Fn322(m, 621482, 300, 621521, c+16)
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
	Fn8312(m, e, 0)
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
	Fn8312(m, r, 0)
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
	Fn9253(m, z, 2, 622208, c)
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
func Fn9373(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn9374(m, l0-96)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9386(m *base.Module, l0 int64, l1 int64) {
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
		Fn9178(m, e+24)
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
				Fn8312(m, c, 3)
				b = m.M
				a = m.StepsLeft
			}
		} else {
			m.StepsLeft = a - 1
			Fn9976(m, c)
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
				Fn8312(m, d, 3)
				b = m.M
				a = m.StepsLeft
			}
		} else {
			m.StepsLeft = a - 1
			Fn637(m, d)
			b = m.M
			a = m.StepsLeft
		}
	}
	l = *(*int64)(unsafe.Add(b, uint64(l1+96)))
	m.StepsLeft = a - 1
	Fn9266(m, l)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn3244(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9390(m *base.Module, l0 int64, l1 int64) {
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
		Fn9178(m, i - -64)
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
				Fn8312(m, c, 3)
				b = m.M
				a = m.StepsLeft
			}
		} else {
			m.StepsLeft = a - 1
			Fn637(m, c)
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
		Fn9350(m, e)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	if !guarded && uint64(l1+152)|(m.MemSize.Load()-uint64(l1+152+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(b, uint64(l1+152)))
	m.StepsLeft = a - 1
	Fn9266(m, j)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn3244(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9417(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn9218(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn3244(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9432(m *base.Module, l0 int64, l1 int32, l2 int64) int32 {
	return base.B2i32(l2 == 0)
}
func Fn9478(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn9011(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn9008(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9481(m *base.Module, l0 int64, l1 int64, l2 int64) {
	return
}
func Fn9511(m *base.Module, l0 int64) int64 {
	return 634475
}
func Fn9521(m *base.Module, l0 int64) {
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
	Fn9125(m, l0, n, k&l, int32(uint32(k&2)>>(uint(l)%32)))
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
	Fn8312(m, c, 3)
	b = m.M
	a = m.StepsLeft
	goto a
c:
	if 0 < j {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8312(m, d, 3)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn9522(m *base.Module, l0 int64) int64 {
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
		p = Fn9587(m, i)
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
		*(*int64)(unsafe.Add(a, uint64(b+16))) = 621739
		if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+16)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(b)+8)) = k
		*(*int64)(unsafe.Add(a, uint64(b))) = p
		m.StepsLeft = c - 1
		Fn322(m, 621482, 830, 621521, b)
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
	v = Fn9246(m, s, t, base.I32_wrap_i64(int64(uint64(u)>>12)))
	a = m.M
	c = m.StepsLeft
	m.G0 = b + 32
	m.StepsLeft = c
	return v
}
func Fn9549(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	return -19
}
func Fn9579(m *base.Module, l0 int64) int32 {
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
	if !guarded && m.MemSize.Load() < uint64(_consts[153]) {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(e, _consts[154])) = uint8(d)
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
func Fn9588(m *base.Module, l0 int64, l1 int64) {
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
	Fn5416(m, k)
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
	Fn5442(m, h, v, q)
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
	Fn5442(m, h, w, t)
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
	Fn5419(m, h)
	b = m.M
	a = m.StepsLeft
i:
	m.StepsLeft = a
	return
c:
	n = 0
	m.StepsLeft = a - 1
	o = Fn5428(m, k, l, n)
	b = m.M
	a = m.StepsLeft
	if o != n {
		h = o
		goto d
	}
	goto i
g:
	m.StepsLeft = a - 1
	Fn5433(m, h)
	b = m.M
	a = m.StepsLeft
	goto h
}
func Fn9680(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn9681(m, l0, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn9726(m *base.Module, l0 int64) int32 {
	return -6
}
func Fn9734(m *base.Module, l0 int64, l1 int64) int32 {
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
	Fn1364(m, e)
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
	s = Fn15859(m, k, n)
	b = m.M
	a = m.StepsLeft
	i = base.B2i32(s == 0)
c:
	o = 0
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	t = int32(base.AtomicRmwAddLane(unsafe.Add(b, uint64(e)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[28]) {
		panic(oob{})
	}
	u = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[29]))))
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
	y = Fn15859(m, q, r)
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
	Fn218(m, e)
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
		if uint64(l0)+uint64(_consts[155]) >= m.MaxMem {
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
	w = Fn15859(m, p, f)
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
func Fn9758(m *base.Module, l0 int64, l1 int64) {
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
	Fn2852(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9759(m *base.Module, l0 int64) {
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
		c = Fn15753(m, b)
		a = m.StepsLeft
	}
	m.StepsLeft = a
	return
}
func Fn9760(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	b = l0 + 40
	if b != 0 {
		m.StepsLeft = a - 1
		Fn15752(m, b)
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn9763(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	return 0
}
func Fn9845(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn9839(m)
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9932(m *base.Module, l0 int64) int64 {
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
func Fn9984(m *base.Module, l0 int64) int64 {
	return 649479
}
func Fn9985(m *base.Module, l0 int64) int64 {
	return 649594
}
func Fn9986(m *base.Module, l0 int64) int64 {
	return 649610
}
func Fn9999(m *base.Module, l0 int64) int64 {
	return 649714
}
func Fn10000(m *base.Module, l0 int64) int64 {
	return 649730
}
func Fn10061(m *base.Module, l0 int64, l1 int64) int32 {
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
	Fn8312(m, b, 3)
	c = m.M
	a = m.StepsLeft
c:
	m.StepsLeft = a
	return 0
a:
	goto c
b:
	m.StepsLeft = a - 1
	Fn11545(m, l1)
	c = m.M
	a = m.StepsLeft
	goto a
}
func Fn10066(m *base.Module, l0 int64) int64 {
	return 72
}
func Fn10071(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+4348) >= m.MaxMem || !guarded && uint64(l0+4348)|(m.MemSize.Load()-uint64(l0+4348+4)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, uint64(l0+4348)))
	return a
}
func Fn10121(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, l, n, o, p, i, d, c, q, r, s, e int64
	var t, u, j, v, k, f int32
	_, _ = o, s
	g = 2220688
	if !guarded && m.MemSize.Load() < uint64(_consts[156]) {
		panic(oob{})
	}
	t = *(*int32)(unsafe.Add(b, _consts[157]))
	if uint32(t) <= 50 {
		goto c
	}
d:
	h = 0
	m.StepsLeft = a - 1
	Fn322(m, 836672, 629, h, h)
	b = m.M
	a = m.StepsLeft
	f = -22
a:
	m.StepsLeft = a
	return f
e:
	l = *(*int64)(unsafe.Add(b, _consts[158]))
	if l == 0 {
		goto f
	}
g:
	o = 2220808
	p = *(*int64)(unsafe.Add(b, _consts[159]))
	if p != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(b, _consts[159])) = 5947
b:
	i = 2220704
	m.StepsLeft = a - 1
	j = Fn1563(m, i)
	b = m.M
	a = m.StepsLeft
	if j != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn1320(m, 12043360)
	b = m.M
	a = m.StepsLeft
	d = 2234664
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(d)))
	if c == 2234664 {
		goto j
	}
	q = *(*int64)(unsafe.Add(b, _consts[160]))
	if guarded && uint64(c+48) >= m.MaxMem || !guarded && uint64(c+48)|(m.MemSize.Load()-uint64(c+48+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(b, uint64(c+48)))
	m.StepsLeft = a - 1
	v = Fn15859(m, q, r)
	b = m.M
	a = m.StepsLeft
	if v != 0 {
		d = c
		goto i
	}
	m.StepsLeft = a - 1
	Fn1323(m, 12043360)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1569(m, i)
	b = m.M
	a = m.StepsLeft
	k = -17
k:
	f = k
	goto a
c:
	if !guarded && m.MemSize.Load() < uint64(_consts[161]) {
		panic(oob{})
	}
	u = *(*int32)(unsafe.Add(b, _consts[162]))
	if uint32(u) < 46 {
		goto e
	}
	goto d
f:
	n = *(*int64)(unsafe.Add(b, _consts[163]))
	if n == 0 {
		goto b
	}
	goto g
j:
	s = 2234672
	if !guarded && m.MemSize.Load() < uint64(_consts[164]) {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(b, _consts[165]))
	*(*int64)(unsafe.Add(b, _consts[166])) = e
	*(*int64)(unsafe.Add(b, _consts[167])) = 2234664
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(e))) = g
	*(*int64)(unsafe.Add(b, _consts[165])) = g
	m.StepsLeft = a - 1
	Fn1323(m, 12043360)
	b = m.M
	a = m.StepsLeft
	f = 0
	goto a
h:
	k = j
	goto k
}
func Fn10145(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+2176) >= m.MaxMem || !guarded && uint64(l0+2176)|(m.MemSize.Load()-uint64(l0+2176+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+2176)))
	return a
}
func Fn10188(m *base.Module, l0 int64) int64 {
	return 264
}
func Fn10190(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+2232) >= m.MaxMem || !guarded && uint64(l0+2232)|(m.MemSize.Load()-uint64(l0+2232+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+2232)))
	return a
}
func Fn10199(m *base.Module, l0 int64, l1 int64, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn12521(m, l1, l2+8)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn10295(m *base.Module, l0 int64) {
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
	k = Fn1365(m, f)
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
		e = Fn10335(m, l, 2080)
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
				Fn9572(m, n, 674386, d)
				c = m.M
				b = m.StepsLeft
				if !guarded && m.MemSize.Load() < uint64(_consts[42]) {
					panic(oob{})
				}
				o = *(*int64)(unsafe.Add(c, _consts[43]))
				m.StepsLeft = b - 1
				q = Fn1721(m, a+568, o+100)
				c = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b - 1
	Fn1368(m, f, k)
	c = m.M
	b = m.StepsLeft
	m.G0 = d + 16
	m.StepsLeft = b
	return
}
func Fn10325(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn10310(m, l0-168)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn10467(m *base.Module, l0 int64, l1 int64) int32 {
	return -19
}
func Fn10544(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn8716(m, l0-656)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn10686(m *base.Module, l0 int64, l1 int64) {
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
	Fn10689(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn10696(m *base.Module, l0 int64, l1 int64, l2 int32) int32 {
	return l2
}
func Fn10698(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, f, g, c, k, l, d, n, o, p, q, r, h, e, u, v int64
	var s, w, t, x, y, z int64
	var i int32
	_ = x
	j = 2228000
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
	k = Fn1365(m, j)
	b = m.M
	a = m.StepsLeft
	l = g + -56
	m.StepsLeft = a - 1
	d = Fn15909(m, l)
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
	Fn15914(m, g+-56, 0)
	b = m.M
	a = m.StepsLeft
	s = 1024
	m.StepsLeft = a - 1
	w = Fn8271(m, d, s)
	b = m.M
	a = m.StepsLeft
	if w != s {
		goto d
	}
	m.StepsLeft = a - 1
	Fn3244(m, d)
	b = m.M
	a = m.StepsLeft
e:
	t = 0
f:
	m.StepsLeft = a - 1
	x = Fn15911(m, l, t)
	b = m.M
	a = m.StepsLeft
d:
	y = *(*int64)(unsafe.Add(b, uint64(c)+8))
	m.StepsLeft = a - 1
	Fn1368(m, y, k)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = c - -64
	m.StepsLeft = a
	return
a:
	z = *(*int64)(unsafe.Add(b, uint64(c)+8))
	m.StepsLeft = a - 1
	Fn1368(m, z, k)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint64(c))) = l0
	m.StepsLeft = a - 1
	Fn322(m, 1009991, 594, 1010001, c)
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
func Fn10739(m *base.Module, l0 int64) {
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
	f = Fn593(m, c, 3)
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
			if !guarded && m.MemSize.Load() < uint64(_consts[13]) {
				panic(oob{})
			}
			i = int32(*(*uint8)(unsafe.Add(b, _consts[16])))
			if i != 0 {
			} else {
				j = 1
				*(*uint8)(unsafe.Add(b, _consts[16])) = uint8(j)
				e = 0
				m.StepsLeft = a - 1
				Fn322(m, 146685, 4587, e, e)
				b = m.M
				a = m.StepsLeft
			}
		}
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[145]) {
		panic(oob{})
	}
	k = int32(*(*uint8)(unsafe.Add(b, _consts[146])))
	if k != 0 {
		m.StepsLeft = a - 1
		l = Fn589(m, c, 1)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a - 1
	Fn595(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn10750(m *base.Module) int32 {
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
	if !guarded && m.MemSize.Load() < uint64(_consts[168]) {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, _consts[169]))
	if !guarded && m.MemSize.Load() < uint64(_consts[170]) {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, _consts[171]))
	B = base.B2i32(h != g)
	if h != g {
		o = 2
	} else {
		o = 1
	}
	w = *(*int64)(unsafe.Add(a, _consts[168]))
	if w == 0 {
		p = B
	} else {
		p = o
	}
	if 2 <= uint32(base.B2i32(v != g)+p) {
		if !guarded && m.MemSize.Load() < uint64(_consts[172]) {
			panic(oob{})
		}
		x = *(*int64)(unsafe.Add(a, _consts[173]))
		if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+16)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(c)+8)) = x
		*(*int64)(unsafe.Add(a, uint64(c))) = 738321
		m.StepsLeft = b - 1
		Fn1400(m, 738254, c)
		a = m.M
		b = m.StepsLeft
		t = -22
	} else {
		i = 12026952
		m.StepsLeft = b - 1
		q = Fn1329(m, i)
		a = m.M
		b = m.StepsLeft
		if q != 0 {
			e = base.I64_extend_i32_s(q)
		} else {
			e = i
		}
		if uint64(e) <= 18446744073709547520 {
			j = 2229160
			if !guarded && m.MemSize.Load() < uint64(_consts[174]) {
				panic(oob{})
			}
			*(*int64)(unsafe.Add(a, _consts[175])) = j
			if !guarded && m.MemSize.Load() < uint64(_consts[176]) {
				panic(oob{})
			}
			*(*int64)(unsafe.Add(a, _consts[174])) = j
			y = 2227992
			f = *(*int64)(unsafe.Add(a, _consts[177]))
			k = 2229176
			*(*int64)(unsafe.Add(a, _consts[177])) = k
			if !guarded && m.MemSize.Load() < uint64(_consts[178]) {
				panic(oob{})
			}
			*(*int64)(unsafe.Add(a, _consts[179])) = f
			*(*int64)(unsafe.Add(a, _consts[176])) = 2227984
			if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
				panic(oob{})
			}
			*(*int64)(unsafe.Add(a, uint64(f))) = k
			z = 2227968
			l = *(*int64)(unsafe.Add(a, _consts[180]))
			if l != z {
				d = l
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					m.StepsLeft = b - 1
					Fn10688(m, d-1008, 2229072)
					a = m.M
					b = m.StepsLeft
					if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
						panic(oob{})
					}
					n = *(*int64)(unsafe.Add(a, uint64(d)))
					if n != 2227968 {
						d = n
						continue
					}
					break
					break
				}
			} else {
			}
			A = 12026976
			if !guarded && m.MemSize.Load() < uint64(_consts[181]) {
				panic(oob{})
			}
			C = *(*int32)(unsafe.Add(a, _consts[182]))
			r = 1
			*(*int32)(unsafe.Add(a, _consts[182])) = C + r
			m.StepsLeft = b - 1
			D = Fn1226(m, 2228864, 3, r, 0)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		if 4096 <= uint64(e+4095) {
			m.StepsLeft = b - 1
			Fn1323(m, e)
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
func Fn10789(m *base.Module, l0 int64, l1 int32) {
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
	Fn1424(m, 774196, c)
	e = m.M
	b = m.StepsLeft
	m.G0 = a + d
	m.StepsLeft = b
	return
}
func Fn10873(m *base.Module, l0 int64, l1 int32) {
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
	Fn1424(m, 770812, c)
	e = m.M
	b = m.StepsLeft
	m.G0 = a + d
	m.StepsLeft = b
	return
}
func Fn10887(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	return -25
}
func Fn10924(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+120) >= m.MaxMem || !guarded && uint64(l0+120)|(m.MemSize.Load()-uint64(l0+120+4)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, uint64(l0+120)))
	return a
}
func Fn10930(m *base.Module, l0 int64, l1 int32, l2 int64) int64 {
	return -19
}
func Fn10931(m *base.Module, l0 int64) int32 {
	return -19
}
func Fn11020(m *base.Module, l0 int64, l1 int64) int64 {
	return l1 + 32
}
func Fn11021(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+96) >= m.MaxMem || !guarded && uint64(l0+96)|(m.MemSize.Load()-uint64(l0+96+4)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, uint64(l0+96)))
	return a
}
func Fn11029(m *base.Module, l0 int64) {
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
	Fn322(m, 802390, 92, k, k)
	b = m.M
	a = m.StepsLeft
a:
	if guarded && uint64(l0+4) >= m.MaxMem || !guarded && uint64(l0+4)|(m.MemSize.Load()-uint64(l0+4+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(l0+4))) = 0
	m.StepsLeft = a - 1
	Fn3244(m, l0)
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
	Fn2943(m, j, v)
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
	if !guarded && m.MemSize.Load() < uint64(_consts[183]) {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(b, _consts[184]))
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
	t = *(*int64)(unsafe.Add(b, _consts[185]))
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
func Fn11067(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	b := m.M
	var a int32
	a = 0
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(l2))) = a
	return a
}
func Fn11068(m *base.Module, l0 int64, l1 int64, l2 int32) int32 {
	var a int32
	if l2 != 0 {
		a = -22
	} else {
		a = 0
	}
	return a
}
func Fn11082(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn11088(m, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn11083(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	b = 1
	m.StepsLeft = a - 1
	Fn11088(m, b)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn11113(m *base.Module, l0 int64, l1 int64, l2 int32) int64 {
	return -19
}
func Fn11114(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	return -19
}
func Fn11115(m *base.Module, l0 int64, l1 int64) int32 {
	return 40
}
func Fn11117(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	return -19
}
func Fn11269(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn11270(m, l0, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn11320(m *base.Module, l0 int64, l1 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn3267(m, l1, 265408)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn11376(m *base.Module, l0 int64, l1 int64) {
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
	Fn11841(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn11377(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	b := m.M
	var a int64
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l1)))
	return base.B2i32(l2 == a)
}
func Fn11419(m *base.Module, l0 int64) {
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
	Fn1339(m, l0+656)
	a = m.M
	d = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(l0+608))) = e
	*(*int64)(unsafe.Add(a, uint64(l0+600))) = e
	*(*int32)(unsafe.Add(a, uint64(l0+652))) = j
	m.StepsLeft = d
	return
}
func Fn11443(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64, l7 int32) int32 {
	return -11
}
func Fn11493(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32 {
	return -95
}
func Fn11494(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32 {
	return -95
}
func Fn11495(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	return -19
}
func Fn11496(m *base.Module, l0 int64) {
	b := m.M
	var a int64
	if guarded && uint64(l0+8) >= m.MaxMem || !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+8)))
	if a != 816144 {
	} else {
	}
	return
}
func Fn11518(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int64
	var e int32
	c = 12036792
	m.StepsLeft = a - 1
	Fn1345(m, c)
	b = m.M
	a = m.StepsLeft
	if !guarded && m.MemSize.Load() < uint64(_consts[186]) {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(b, _consts[187]))
	m.StepsLeft = a - 1
	e = Fn11667(m, d, 2231104)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1351(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return e
}
func Fn11525(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, d, b, e int64
	c = 12036720
	d = 0
	b = m.G1
	if !guarded && m.MemSize.Load() < uint64(_consts[188]) {
		panic(oob{})
	}
	e = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(m.M, _consts[189])), base.Ui64(b), base.Ui64(d)))
	if e != b {
		m.StepsLeft = a - 1
		Fn1324(m, c)
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn11649(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int64
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0)))
	return base.B2i32(a != 0)
}
func Fn11673(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0-72) >= m.MaxMem || !guarded && uint64(l0-72)|(m.MemSize.Load()-uint64(l0-72+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0-72)))
	return a
}
func Fn11847(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn11838(m, l0, 0, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn11891(m *base.Module, l0 int64) {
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
	Fn1367(m, 12044508)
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
	p = 2235344
	if !guarded && m.MemSize.Load() < uint64(_consts[190]) {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, _consts[191]))
	*(*int64)(unsafe.Add(a, _consts[191])) = d
	*(*int64)(unsafe.Add(a, uint64(c+920))) = e
	*(*int64)(unsafe.Add(a, uint64(d))) = 2235336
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
	if guarded && uint64(h<<3+11969776) >= m.MaxMem || !guarded && uint64(h<<3+11969776)|(m.MemSize.Load()-uint64(h<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(a, uint64(h<<3+11969776)))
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
	Fn163(m)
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
	Fn1369(m, 12044508)
	a = m.M
	b = m.StepsLeft
	if !guarded && m.MemSize.Load() < uint64(_consts[133]) {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	y = Fn564(m, 16, u, 2235352)
	a = m.M
	b = m.StepsLeft
d:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn1369(m, 12044508)
	a = m.M
	b = m.StepsLeft
	goto d
b:
	m.G2 = l
	goto a
}
func Fn11894(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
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
	Fn8312(m, b, 3)
	c = m.M
	a = m.StepsLeft
c:
	m.StepsLeft = a
	return 0
a:
	goto c
b:
	m.StepsLeft = a - 1
	Fn11545(m, l2)
	c = m.M
	a = m.StepsLeft
	goto a
}
func Fn11895(m *base.Module, l0 int64) int32 {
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
	Fn8312(m, b, 3)
	c = m.M
	a = m.StepsLeft
c:
	m.StepsLeft = a
	return 0
a:
	goto c
b:
	m.StepsLeft = a - 1
	Fn11545(m, l0)
	c = m.M
	a = m.StepsLeft
	goto a
}
func Fn11899(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn11900(m, l0-80)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn11902(m *base.Module, l0 int64, l1 int32) int64 {
	return 0
}
func Fn11903(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) {
	return
}
func Fn11920(m *base.Module, l0 int64, l1 int64) int32 {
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
	Fn8312(m, b, 3)
	c = m.M
	a = m.StepsLeft
c:
	m.StepsLeft = a
	return -100
a:
	goto c
b:
	m.StepsLeft = a - 1
	Fn11545(m, l1)
	c = m.M
	a = m.StepsLeft
	goto a
}
func Fn11934(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn11772(m, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn11994(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn12596(m, l0, 5948)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn12121(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64 {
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
		if guarded && uint64(e<<3+11969776) >= m.MaxMem || !guarded && uint64(e<<3+11969776)|(m.MemSize.Load()-uint64(e<<3+11969776+8)) >= 1<<48 {
			panic(oob{})
		}
		p = *(*int64)(unsafe.Add(a, uint64(e<<3+11969776)))
		if !guarded && m.MemSize.Load() < uint64(_consts[192]) {
			panic(oob{})
		}
		q = *(*int64)(unsafe.Add(a, _consts[193]))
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
				if !guarded && m.MemSize.Load() < uint64(_consts[194]) {
					panic(oob{})
				}
				t = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, _consts[195])), base.Ui64(int64(4096))))
				i = t
			} else {
				i = h
			}
			j = i + 1
			*(*int64)(unsafe.Add(a, uint64(f))) = j
			l = j
		} else {
			k = 1
			if !guarded && m.MemSize.Load() < uint64(_consts[196]) {
				panic(oob{})
			}
			u = int64(base.AtomicRmwSubU64((*uint64)(unsafe.Add(a, _consts[194])), base.Ui64(k)))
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
func Fn12122(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64 {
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
		if guarded && uint64(d<<3+11969776) >= m.MaxMem || !guarded && uint64(d<<3+11969776)|(m.MemSize.Load()-uint64(d<<3+11969776+8)) >= 1<<48 {
			panic(oob{})
		}
		o = *(*int64)(unsafe.Add(a, uint64(d<<3+11969776)))
		if !guarded && m.MemSize.Load() < uint64(_consts[192]) {
			panic(oob{})
		}
		p = *(*int64)(unsafe.Add(a, _consts[193]))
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
				if !guarded && m.MemSize.Load() < uint64(_consts[194]) {
					panic(oob{})
				}
				s = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, _consts[195])), base.Ui64(int64(4096))))
				h = s
			} else {
				h = g
			}
			i = h + 1
			*(*int64)(unsafe.Add(a, uint64(e))) = i
			k = i
		} else {
			j = 1
			if !guarded && m.MemSize.Load() < uint64(_consts[196]) {
				panic(oob{})
			}
			t = int64(base.AtomicRmwSubU64((*uint64)(unsafe.Add(a, _consts[194])), base.Ui64(j)))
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
func Fn12151(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64 {
	return -22
}
func Fn12171(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64 {
	return -524
}
func Fn12172(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64 {
	return -95
}
func Fn12186(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	return -524
}
func Fn12195(m *base.Module, l0 int64, l1 int32, l2 int64) int32 {
	return 0
}
func Fn12240(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64 {
	b := m.M
	var c, d, a int64
	if guarded && uint64(l0+8) >= m.MaxMem || !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l0+8)))
	if c != 816144 {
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
func Fn12252(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn12596(m, l0, 6165)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn12268(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int64
	var e int32
	c = 12036792
	m.StepsLeft = a - 1
	Fn1345(m, c)
	b = m.M
	a = m.StepsLeft
	if !guarded && m.MemSize.Load() < uint64(_consts[186]) {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(b, _consts[187]))
	m.StepsLeft = a - 1
	e = Fn11667(m, d, 2235160)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1351(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return e
}
func Fn12285(m *base.Module, l0 int64, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, uint64(l0)))
	return a
}
func Fn12341(m *base.Module) int64 {
	return 12037056
}
func Fn12452(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int64
	if guarded && uint64(l0+1344) >= m.MaxMem || !guarded && uint64(l0+1344)|(m.MemSize.Load()-uint64(l0+1344+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+1344)))
	return base.B2i32(a == 0)
}
func Fn12470(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, e, c, i, d, j int64
	var h, l, k, n, g int32
	_ = n
	f = 2237248
	m.StepsLeft = a - 1
	Fn1345(m, 12036792)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1320(m, 12043336)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	h = Fn809(m, 12039752, f)
	b = m.M
	a = m.StepsLeft
	if h != 0 {
		g = h
		goto a
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[197]) {
		panic(oob{})
	}
	l = int32(*(*uint8)(unsafe.Add(b, _consts[198])))
	if l&1 == 0 {
		g = h
		goto a
	}
	e = 2231216
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(e)))
	if c == 2231216 {
		goto d
	}
	m.StepsLeft = a - 1
	k = Fn11735(m, f, c-32)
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
	if i != 2231216 {
		goto e
	}
b:
	m.StepsLeft = a - 1
	n = Fn810(m, 12039752, f)
	b = m.M
	a = m.StepsLeft
	g = k
a:
	m.StepsLeft = a - 1
	Fn11840(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1351(m, 12036792)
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
	Fn11736(m, f, d-32)
	b = m.M
	a = m.StepsLeft
	if guarded && uint64(d+8) >= m.MaxMem || !guarded && uint64(d+8)|(m.MemSize.Load()-uint64(d+8+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(b, uint64(d+8)))
	if j != 2231216 {
		d = j
		goto f
	}
	goto b
	goto b
}
func Fn12508(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, n, o, p, q int32
	var e, g, h, i, j, b, k, r, d, l, s int64
	_, _ = p, s
	if !guarded && m.MemSize.Load() < uint64(_consts[199]) {
		panic(oob{})
	}
	f = int32(*(*uint16)(unsafe.Add(a, _consts[200])))
	if f == 768 {
		goto c
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[201]) {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, _consts[202]))
	if h != 0 {
		goto d
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[203]) {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(a, _consts[204]))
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
	if !guarded && m.MemSize.Load() < uint64(_consts[210]) {
		panic(oob{})
	}
	n = int32(*(*uint8)(unsafe.Add(a, _consts[211])))
	if n != 0 {
		goto b
	}
	o = 1
	*(*uint8)(unsafe.Add(a, _consts[211])) = uint8(o)
	k = 0
	m.StepsLeft = c - 1
	Fn322(m, 826456, 630, k, k)
	a = m.M
	c = m.StepsLeft
i:
	m.StepsLeft = c
	return 0
b:
	goto i
g:
	r = 12039736
	m.StepsLeft = c - 1
	Fn1364(m, r)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(a, uint64(b)))
	if !guarded && m.MemSize.Load() < uint64(_consts[205]) {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, _consts[206])) = b
	l = 2237584
	*(*int64)(unsafe.Add(a, _consts[207])) = d
	*(*int64)(unsafe.Add(a, uint64(b))) = l
	if guarded && uint64(d+8) >= m.MaxMem || !guarded && uint64(d+8)|(m.MemSize.Load()-uint64(d+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+8))) = l
	s = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[208]) {
		panic(oob{})
	}
	p = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[209]), 65535, base.Ui32(int32(1))))
	q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[29]))))
	if q != 0 {
		goto j
	}
k:
	goto b
c:
	if !guarded && m.MemSize.Load() < uint64(_consts[201]) {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, _consts[202]))
	if !guarded && m.MemSize.Load() < uint64(_consts[203]) {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(a, _consts[204]))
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
	j = base.I64_extend_i32_u(int32(uint32(f)>>8)&15)<<4 + 12039824
	goto f
j:
	m.StepsLeft = c - 1
	Fn218(m, 12039736)
	a = m.M
	c = m.StepsLeft
	goto k
}
func Fn12522(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, f, c, d, e, g, i, j int64
	var k, l, n, o int32
	_, _ = j, n
	m.StepsLeft = b - 1
	Fn1364(m, 12044504)
	a = m.M
	b = m.StepsLeft
	h = 1124368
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
	if !guarded && m.MemSize.Load() < uint64(_consts[212]) {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, _consts[213])) = e
	i = 2237632
	*(*int64)(unsafe.Add(a, _consts[214])) = g
	*(*int64)(unsafe.Add(a, uint64(e))) = i
	if guarded && uint64(g+d) >= m.MaxMem || !guarded && uint64(g+d)|(m.MemSize.Load()-uint64(g+d+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+d))) = i
	j = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[215]) {
		panic(oob{})
	}
	n = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[216]), 65535, base.Ui32(int32(1))))
	o = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[29]))))
	if o != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return 0
b:
	if !guarded && m.MemSize.Load() < uint64(_consts[217]) {
		panic(oob{})
	}
	k = int32(*(*uint16)(unsafe.Add(a, _consts[218])))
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
	Fn218(m, 12044504)
	a = m.M
	b = m.StepsLeft
	goto e
}
func Fn12533(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.M
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0))) = 0
	return 0
}
func Fn12606(m *base.Module, l0 int64, l1 int32, l2 int64) int32 {
	return -515
}
func Fn12651(m *base.Module) int32 {
	e := m.M
	var a, b, f int64
	var c, d int32
	if !guarded && m.MemSize.Load() < uint64(_consts[219]) {
		panic(oob{})
	}
	a = int64(*(*uint8)(unsafe.Add(e, _consts[220])))
	if uint64(a) <= 45 {
		b = 0
		if guarded && uint64(a<<3+12044064) >= m.MaxMem || !guarded && uint64(a<<3+12044064)|(m.MemSize.Load()-uint64(a<<3+12044064+8)) >= 1<<48 {
			panic(oob{})
		}
		f = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(e, uint64(a<<3+12044064))), base.Ui64(b), base.Ui64(int64(880088))))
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
func Fn12673(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	return 1
}
func Fn12698(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, d, b, e int64
	c = 12046696
	d = 0
	b = m.G1
	if !guarded && m.MemSize.Load() < uint64(_consts[221]) {
		panic(oob{})
	}
	e = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(m.M, _consts[222])), base.Ui64(b), base.Ui64(d)))
	if e != b {
		m.StepsLeft = a - 1
		Fn1324(m, c)
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn12750(m *base.Module, l0 int64) int32 {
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
	if !guarded && m.MemSize.Load() < uint64(_consts[223]) {
		panic(oob{})
	}
	j = *(*int32)(unsafe.Add(b, _consts[224]))
	if j <= 0 {
	} else {
		if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+16)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(b, uint64(c)+8)) = 0
		m.StepsLeft = a - 1
		k = Fn8307(m, 2275899, c+8)
		b = m.M
		a = m.StepsLeft
		if k == 0 {
		} else {
			m.StepsLeft = a - 1
			Fn8917(m, 12047856, 16)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8308(m, 2275899, 2240500, c+8)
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
	d = 12047856
	m.StepsLeft = a - 1
	h = Fn15845(m, l0+32, 40, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	i = Fn15850(m, l0, f, g, h, d)
	b = m.M
	a = m.StepsLeft
	m.G0 = c + 16
	m.StepsLeft = a
	return base.I32_wrap_i64(i)
}
func Fn12795(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn12732(m, l1, l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn13048(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	_ = b
	m.StepsLeft = a - 1
	b = Fn589(m, 2241336, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn13059(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+24) >= m.MaxMem || !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+1)) >= 1<<48 {
		panic(oob{})
	}
	a = int32(*(*uint8)(unsafe.Add(b, uint64(l0+24))))
	return base.B2i32(a == 0)
}
func Fn13138(m *base.Module, l0 int64, l1 int64, l2 int32) int32 {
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
	h = Fn8468(m, l0, 2, 1, a+12)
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
	j = Fn8468(m, l0, 3, 4, a+12)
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
	l = Fn8468(m, l0, d, d, a+12)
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
	o = Fn8468(m, l0, 5, 4, a+12)
	b = m.M
	c = m.StepsLeft
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint64(l1+11))))
	*(*int32)(unsafe.Add(b, uint64(a)+12)) = p << 24
	m.StepsLeft = c - 1
	q = Fn8468(m, l0, 6, 4, a+12)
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
func Fn13189(m *base.Module, l0 int64, l1 int64) int64 {
	return 256
}
func Fn13234(m *base.Module, l0 int32) int32 {
	return l0 << 1
}
func Fn13235(m *base.Module, l0 int32) int32 {
	return int32(uint32(l0) >> 1)
}
func Fn13240(m *base.Module, l0 int64, l1 int64) int64 {
	return 72
}
func Fn13260(m *base.Module, l0 int64) {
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
	if !guarded && m.MemSize.Load() < uint64(_consts[84]) {
		panic(oob{})
	}
	t = int64(*(*uint16)(unsafe.Add(c, _consts[85])))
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
	Fn2852(m, v)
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
	Fn3244(m, b)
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
	if guarded && uint64(h<<3+11969776) >= m.MaxMem || !guarded && uint64(h<<3+11969776)|(m.MemSize.Load()-uint64(h<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(c, uint64(h<<3+11969776)))
	if guarded && uint64(b+8) >= m.MaxMem || !guarded && uint64(b+8)|(m.MemSize.Load()-uint64(b+8+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(c, uint64(b+8)))
	if guarded && uint64(i+j) >= m.MaxMem || !guarded && uint64(i+j)|(m.MemSize.Load()-uint64(i+j+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(c, uint64(i+j)))
	m.StepsLeft = a - 1
	Fn3244(m, u)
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
		if uint64(b+56)+uint64(_consts[225]) >= m.MaxMem {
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
	Fn3244(m, w)
	c = m.M
	a = m.StepsLeft
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(c, uint64(d)))
	m.StepsLeft = a - 1
	Fn3244(m, x)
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
func Fn13262(m *base.Module, l0 int64, l1 int64) int64 {
	return 48
}
func Fn13331(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, f int32
	var e, i, c, j, d int64
	_ = i
	if !guarded && m.MemSize.Load() < uint64(_consts[226]) {
		panic(oob{})
	}
	g = *(*int32)(unsafe.Add(a, _consts[227]))
	if 16 < uint32(g) {
		f = -12
	} else {
		m.StepsLeft = b - 1
		Fn1320(m, 12047744)
		a = m.M
		b = m.StepsLeft
		e = 2243384
		if !guarded && m.MemSize.Load() < uint64(_consts[228]) {
			panic(oob{})
		}
		h = int32(*(*uint8)(unsafe.Add(a, _consts[226])))
		if h == 0 {
			i = 2241224
			c = *(*int64)(unsafe.Add(a, _consts[229]))
			*(*int64)(unsafe.Add(a, _consts[230])) = c
			*(*int64)(unsafe.Add(a, _consts[231])) = 2241216
			if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
				panic(oob{})
			}
			*(*int64)(unsafe.Add(a, uint64(c))) = e
			*(*int64)(unsafe.Add(a, _consts[229])) = e
		} else {
			j = 2241216
			d = *(*int64)(unsafe.Add(a, _consts[232]))
			*(*int64)(unsafe.Add(a, _consts[230])) = j
			*(*int64)(unsafe.Add(a, _consts[231])) = d
			*(*int64)(unsafe.Add(a, _consts[232])) = e
			if guarded && uint64(d+8) >= m.MaxMem || !guarded && uint64(d+8)|(m.MemSize.Load()-uint64(d+8+8)) >= 1<<48 {
				panic(oob{})
			}
			*(*int64)(unsafe.Add(a, uint64(d+8))) = e
		}
		m.StepsLeft = b - 1
		Fn1323(m, 12047744)
		a = m.M
		b = m.StepsLeft
		f = 0
	}
	m.StepsLeft = b
	return f
}
func Fn13340(m *base.Module, l0 int64, l1 int64) {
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
	if !guarded && m.MemSize.Load() < uint64(_consts[233]) {
		panic(oob{})
	}
	n = int64(*(*uint32)(unsafe.Add(a, _consts[234])))
	if guarded && uint64(l+n<<3) >= m.MaxMem || !guarded && uint64(l+n<<3)|(m.MemSize.Load()-uint64(l+n<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(a, uint64(l+n<<3)))
	m.StepsLeft = b - 1
	Fn1320(m, 12048240)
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
	Fn12678(m, c, 896672, 4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn14246(m, c)
	a = m.M
	b = m.StepsLeft
a:
	m.StepsLeft = b - 1
	Fn1323(m, 12048240)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
c:
	if guarded && uint64(c+2272) >= m.MaxMem || !guarded && uint64(c+2272)|(m.MemSize.Load()-uint64(c+2272+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(a, uint64(c+2272)))
	if !guarded && m.MemSize.Load() < uint64(_consts[233]) {
		panic(oob{})
	}
	k = int64(*(*uint32)(unsafe.Add(a, _consts[234])))
	if guarded && uint64(j+k<<3) >= m.MaxMem || !guarded && uint64(j+k<<3)|(m.MemSize.Load()-uint64(j+k<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, uint64(j+k<<3)))
	m.StepsLeft = b - 1
	Fn1320(m, 12048240)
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
	Fn12678(m, c, 896672, 4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn14246(m, c)
	a = m.M
	b = m.StepsLeft
d:
	o = 12048240
	m.StepsLeft = b - 1
	Fn1323(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1320(m, o)
	a = m.M
	b = m.StepsLeft
	goto a
e:
	if guarded && uint64(c+2272) >= m.MaxMem || !guarded && uint64(c+2272)|(m.MemSize.Load()-uint64(c+2272+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(c+2272)))
	if !guarded && m.MemSize.Load() < uint64(_consts[233]) {
		panic(oob{})
	}
	i = int64(*(*uint32)(unsafe.Add(a, _consts[234])))
	if guarded && uint64(h+i<<3) >= m.MaxMem || !guarded && uint64(h+i<<3)|(m.MemSize.Load()-uint64(h+i<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, uint64(h+i<<3)))
	m.StepsLeft = b - 1
	Fn1320(m, 12048240)
	a = m.M
	b = m.StepsLeft
	if !guarded && m.MemSize.Load() < uint64(_consts[235]) {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(a, _consts[236]))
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
	Fn12678(m, c, w, z)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b - 1
	Fn1323(m, 12048240)
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn13343(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, b int32
	var d, h, g, e int64
	m.StepsLeft = a - 1
	Fn1320(m, 12047744)
	c = m.M
	a = m.StepsLeft
	if !guarded && m.MemSize.Load() < uint64(_consts[237]) {
		panic(oob{})
	}
	f = *(*int32)(unsafe.Add(c, _consts[238]))
	if !guarded && m.MemSize.Load() < uint64(_consts[239]) {
		panic(oob{})
	}
	b = *(*int32)(unsafe.Add(c, _consts[237]))
	if base.B2i32(uint32(f) < 3)&base.B2i32(uint32(b&255) <= 10) == 0 {
		goto b
	}
	d = base.I64_extend_i32_u(f)
	if guarded && uint64(base.I64_extend_i32_u(b&15)*24+d<<3+12052512) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(b&15)*24+d<<3+12052512)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(b&15)*24+d<<3+12052512+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(c, uint64(base.I64_extend_i32_u(b&15)*24+d<<3+12052512)))
	if h == 0 {
		e = d
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn322(m, 903192, 1838, g, g)
	c = m.M
	a = m.StepsLeft
c:
	m.StepsLeft = a - 1
	Fn1323(m, 12047744)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
a:
	if guarded && uint64(base.I64_extend_i32_s(b)*24+e<<3+12052512) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(b)*24+e<<3+12052512)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(b)*24+e<<3+12052512+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(c, uint64(base.I64_extend_i32_s(b)*24+e<<3+12052512))) = 916648
	goto c
b:
	e = base.I64_extend_i32_u(f)
	goto a
}
func Fn13361(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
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
	w = 12052840
	if !guarded && m.MemSize.Load() < uint64(_consts[240]) {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, _consts[241]))
	m.StepsLeft = c - 1
	Fn1320(m, x)
	a = m.M
	c = m.StepsLeft
	y = *(*int64)(unsafe.Add(a, _consts[241]))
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
	A = 12052840
	if !guarded && m.MemSize.Load() < uint64(_consts[240]) {
		panic(oob{})
	}
	B = *(*int64)(unsafe.Add(a, _consts[241]))
	m.StepsLeft = c - 1
	Fn1323(m, B)
	a = m.M
	c = m.StepsLeft
	q = u & 255 * 56
	C = *(*int64)(unsafe.Add(a, _consts[241]))
	m.StepsLeft = c - 1
	Fn1320(m, q+C)
	a = m.M
	c = m.StepsLeft
	D = *(*int64)(unsafe.Add(a, _consts[241]))
	r = D + q + 24
	*(*int64)(unsafe.Add(a, uint64(b))) = r
	*(*int64)(unsafe.Add(a, uint64(d))) = r
	s = b + 16
	i = int64(*(*uint8)(unsafe.Add(a, uint64(s))))
	if guarded && uint64(i+918082) >= m.MaxMem || !guarded && uint64(i+918082)|(m.MemSize.Load()-uint64(i+918082+1)) >= 1<<48 {
		panic(oob{})
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint64(i+918082))))
	*(*uint8)(unsafe.Add(a, uint64(s))) = uint8(G)
	goto a
}
func Fn13364(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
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
	w = 12052840
	if !guarded && m.MemSize.Load() < uint64(_consts[240]) {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, _consts[241]))
	m.StepsLeft = c - 1
	Fn1320(m, x)
	a = m.M
	c = m.StepsLeft
	y = *(*int64)(unsafe.Add(a, _consts[241]))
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
	A = 12052840
	if !guarded && m.MemSize.Load() < uint64(_consts[240]) {
		panic(oob{})
	}
	B = *(*int64)(unsafe.Add(a, _consts[241]))
	m.StepsLeft = c - 1
	Fn1323(m, B)
	a = m.M
	c = m.StepsLeft
	q = u & 255 * 56
	C = *(*int64)(unsafe.Add(a, _consts[241]))
	m.StepsLeft = c - 1
	Fn1320(m, q+C)
	a = m.M
	c = m.StepsLeft
	D = *(*int64)(unsafe.Add(a, _consts[241]))
	r = D + q + 40
	*(*int64)(unsafe.Add(a, uint64(b))) = r
	*(*int64)(unsafe.Add(a, uint64(d))) = r
	s = b + 16
	i = int64(*(*uint8)(unsafe.Add(a, uint64(s))))
	if guarded && uint64(i+918082) >= m.MaxMem || !guarded && uint64(i+918082)|(m.MemSize.Load()-uint64(i+918082+1)) >= 1<<48 {
		panic(oob{})
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint64(i+918082))))
	*(*uint8)(unsafe.Add(a, uint64(s))) = uint8(G)
	goto a
}
func Fn13367(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var a, g, k, h, l, n, o, i, e, f, d, j int64
	_ = l
	if guarded {
		if uint64(_consts[242]) >= m.MaxMem {
			panic(oob{})
		}
	}
	a = 2243936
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
		l = 12052840
		if !guarded && m.MemSize.Load() < uint64(_consts[240]) {
			panic(oob{})
		}
		n = *(*int64)(unsafe.Add(c, _consts[241]))
		m.StepsLeft = b - 1
		Fn1320(m, h+n)
		c = m.M
		b = m.StepsLeft
		o = *(*int64)(unsafe.Add(c, _consts[241]))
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
		Fn1323(m, i)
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
func Fn13378(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var a, g, k, h, l, n, o, i, e, f, d, j int64
	_ = l
	if guarded {
		if uint64(_consts[243]) >= m.MaxMem {
			panic(oob{})
		}
	}
	a = 2245056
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
		l = 12052840
		if !guarded && m.MemSize.Load() < uint64(_consts[240]) {
			panic(oob{})
		}
		n = *(*int64)(unsafe.Add(c, _consts[241]))
		m.StepsLeft = b - 1
		Fn1320(m, h+n)
		c = m.M
		b = m.StepsLeft
		o = *(*int64)(unsafe.Add(c, _consts[241]))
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
		Fn1323(m, i)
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
func Fn13388(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var a, g, k, h, l, n, o, i, e, f, d, j int64
	_ = l
	if guarded {
		if uint64(_consts[244]) >= m.MaxMem {
			panic(oob{})
		}
	}
	a = 2245760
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
		l = 12052840
		if !guarded && m.MemSize.Load() < uint64(_consts[240]) {
			panic(oob{})
		}
		n = *(*int64)(unsafe.Add(c, _consts[241]))
		m.StepsLeft = b - 1
		Fn1320(m, h+n)
		c = m.M
		b = m.StepsLeft
		o = *(*int64)(unsafe.Add(c, _consts[241]))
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
		Fn1323(m, i)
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
func Fn13395(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var a, g, k, h, l, n, o, i, e, f, d, j int64
	_ = l
	if guarded {
		if uint64(_consts[245]) >= m.MaxMem {
			panic(oob{})
		}
	}
	a = 2246112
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
		l = 12052840
		if !guarded && m.MemSize.Load() < uint64(_consts[240]) {
			panic(oob{})
		}
		n = *(*int64)(unsafe.Add(c, _consts[241]))
		m.StepsLeft = b - 1
		Fn1320(m, h+n)
		c = m.M
		b = m.StepsLeft
		o = *(*int64)(unsafe.Add(c, _consts[241]))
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
		Fn1323(m, i)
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
func Fn13400(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, f, i, j, k, g, c, d int64
	_ = i
	e = 2246400
	if !guarded && m.MemSize.Load() < uint64(_consts[246]) {
		panic(oob{})
	}
	h = int64(*(*uint8)(unsafe.Add(a, _consts[247])))
	f = h * 56
	i = 12052840
	if !guarded && m.MemSize.Load() < uint64(_consts[240]) {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(a, _consts[241]))
	m.StepsLeft = b - 1
	Fn1320(m, f+j)
	a = m.M
	b = m.StepsLeft
	k = *(*int64)(unsafe.Add(a, _consts[241]))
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
	*(*int64)(unsafe.Add(a, _consts[248])) = c
	*(*int64)(unsafe.Add(a, _consts[249])) = d
	*(*int64)(unsafe.Add(a, uint64(c))) = e
	m.StepsLeft = b - 1
	Fn1323(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
}
func Fn13401(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var a, g, k, h, l, n, o, i, e, f, d, j int64
	_ = l
	if guarded {
		if uint64(_consts[250]) >= m.MaxMem {
			panic(oob{})
		}
	}
	a = 2246512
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
		l = 12052840
		if !guarded && m.MemSize.Load() < uint64(_consts[240]) {
			panic(oob{})
		}
		n = *(*int64)(unsafe.Add(c, _consts[241]))
		m.StepsLeft = b - 1
		Fn1320(m, h+n)
		c = m.M
		b = m.StepsLeft
		o = *(*int64)(unsafe.Add(c, _consts[241]))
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
		Fn1323(m, i)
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
func Fn13406(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, f, i, j, k, g, c, d int64
	_ = i
	e = 2246880
	if !guarded && m.MemSize.Load() < uint64(_consts[251]) {
		panic(oob{})
	}
	h = int64(*(*uint8)(unsafe.Add(a, _consts[252])))
	f = h * 56
	i = 12052840
	if !guarded && m.MemSize.Load() < uint64(_consts[240]) {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(a, _consts[241]))
	m.StepsLeft = b - 1
	Fn1320(m, f+j)
	a = m.M
	b = m.StepsLeft
	k = *(*int64)(unsafe.Add(a, _consts[241]))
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
	*(*int64)(unsafe.Add(a, _consts[253])) = c
	*(*int64)(unsafe.Add(a, _consts[254])) = d
	*(*int64)(unsafe.Add(a, uint64(c))) = e
	m.StepsLeft = b - 1
	Fn1323(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
}
func Fn13555(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn13556(m, l0-128)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn13559(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+4) >= m.MaxMem || !guarded && uint64(l0+4)|(m.MemSize.Load()-uint64(l0+4+4)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, uint64(l0+4)))
	return base.B2i32(a == 0)
}
func Fn13570(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn13571(m, l0, l1, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn13770(m *base.Module, l0 int64, l1 int64, l2 int32) int32 {
	var a int32
	if uint32(l2) < 16 {
		a = -22
	} else {
		a = 0
	}
	return a
}
func Fn13802(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int64
	var d int32
	b = l0 - 40
	m.StepsLeft = a - 1
	c = Fn3275(m, b)
	a = m.StepsLeft
	d = base.B2i32(c == 0)
	if d|d == 0 {
		base.MemoryFill64(m, b, int32(0), c)
	} else {
	}
	m.StepsLeft = a - 1
	Fn3244(m, b)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn13872(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn11512(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn13913(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn11915(m, l0, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn13958(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn805(m, 12060000, l0, 0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn13979(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn13980(m, l0, l1, 20)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn13983(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn13980(m, l0, l1, 58)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn14042(m *base.Module, l0 int64, l1 int64) int32 {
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
	u = Fn1318(m, 12043336)
	a = m.M
	c = m.StepsLeft
	if u != 0 {
		goto b
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[255]) {
		panic(oob{})
	}
	v = int32(*(*uint8)(unsafe.Add(a, _consts[256])))
	if v != 0 {
		goto b
	}
	w = 1
	*(*uint8)(unsafe.Add(a, _consts[256])) = uint8(w)
	p = 931736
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
	Fn322(m, p, j, 931752, e)
	a = m.M
	c = m.StepsLeft
b:
	if i&240 != 224 {
		goto e
	}
	m.StepsLeft = c - 1
	q = Fn14044(m, g, l1)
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
	b = Fn11480(m, l0, 48)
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
	Fn14025(m, q, i, h)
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
func Fn14045(m *base.Module, l0 int64, l1 int64) int32 {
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
	v = Fn1318(m, 12043336)
	a = m.M
	c = m.StepsLeft
	if v != 0 {
		goto b
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[255]) {
		panic(oob{})
	}
	w = int32(*(*uint8)(unsafe.Add(a, _consts[256])))
	if w != 0 {
		goto b
	}
	x = 1
	*(*uint8)(unsafe.Add(a, _consts[256])) = uint8(x)
	q = 931736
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
	Fn322(m, q, k, 931752, e)
	a = m.M
	c = m.StepsLeft
b:
	if h&240 != 224 {
		goto e
	}
	m.StepsLeft = c - 1
	r = Fn14044(m, g, l1)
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
	b = Fn11480(m, l0, 48)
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
	Fn14025(m, r, h, i)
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
func Fn14082(m *base.Module, l0 int64, l1 int64) {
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
	y = Fn1318(m, 12043336)
	b = m.M
	a = m.StepsLeft
	if y != 0 {
	} else {
		if !guarded && m.MemSize.Load() < uint64(_consts[257]) {
			panic(oob{})
		}
		z = int32(*(*uint8)(unsafe.Add(b, _consts[258])))
		if z != 0 {
		} else {
			A = 1
			*(*uint8)(unsafe.Add(b, _consts[258])) = uint8(A)
			t = 933312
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
			Fn322(m, t, w, 933338, d)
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
					B = Fn14117(m, l0, g, 1)
					b = m.M
					a = m.StepsLeft
					m.StepsLeft = a - 1
					Fn14119(m, g)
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
			C = Fn14117(m, l0, h, 1)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn14119(m, h)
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
func Fn14158(m *base.Module) int32 {
	var a, c int64
	var b int32
	a = 0
	if guarded && uint64(base.I64_extend_i32_u(int32(47))<<3+12055184) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(int32(47))<<3+12055184)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(int32(47))<<3+12055184+8)) >= 1<<48 {
		panic(oob{})
	}
	c = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(m.M, uint64(base.I64_extend_i32_u(int32(47))<<3+12055184))), base.Ui64(a), base.Ui64(int64(936928))))
	if c != a {
		b = -1
	} else {
		b = 0
	}
	return b
}
func Fn14224(m *base.Module, l0 int64) int64 {
	return 40
}
func Fn14261(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn14262(m, l0, 56)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn14266(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn14262(m, l0, 60)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn14340(m *base.Module) int32 {
	e := m.M
	var a, b, f int64
	var c, d int32
	if !guarded && m.MemSize.Load() < uint64(_consts[259]) {
		panic(oob{})
	}
	a = int64(*(*uint8)(unsafe.Add(e, _consts[260])))
	if uint64(a) <= 45 {
		b = 0
		if guarded && uint64(a<<3+12044064) >= m.MaxMem || !guarded && uint64(a<<3+12044064)|(m.MemSize.Load()-uint64(a<<3+12044064+8)) >= 1<<48 {
			panic(oob{})
		}
		f = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(e, uint64(a<<3+12044064))), base.Ui64(b), base.Ui64(int64(961064))))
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
func Fn14410(m *base.Module) int32 {
	e := m.M
	var a, b, f int64
	var c, d int32
	if !guarded && m.MemSize.Load() < uint64(_consts[261]) {
		panic(oob{})
	}
	a = int64(*(*uint8)(unsafe.Add(e, _consts[262])))
	if uint64(a) <= 45 {
		b = 0
		if guarded && uint64(a<<3+12044064) >= m.MaxMem || !guarded && uint64(a<<3+12044064)|(m.MemSize.Load()-uint64(a<<3+12044064+8)) >= 1<<48 {
			panic(oob{})
		}
		f = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(e, uint64(a<<3+12044064))), base.Ui64(b), base.Ui64(int64(963392))))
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
func Fn14421(m *base.Module, l0 int64) {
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
	Fn2402(m, l0+2296)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	k = Fn594(m, d - -64)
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
				Fn8291(m, h+base.I64_extend_i32_u(e-i)<<3, int32(uint32(l)>>(uint(f)%32)))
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
			Fn3244(m, h)
			c = m.M
			a = m.StepsLeft
		} else {
		}
		m.StepsLeft = a - 1
		Fn3244(m, b)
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
func Fn14430(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32 {
	return -95
}
func Fn14431(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64) int32 {
	return -95
}
func Fn14474(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn3244(m, l0-216)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn14500(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn11772(m, l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn14522(m *base.Module, l0 int32, l1 int64) {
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
	f = Fn11532(m, ((i+7)&o+471)&o, 2080, 0)
	b = m.M
	a = m.StepsLeft
	if f == 0 {
		goto i
	}
	g = 0
	m.StepsLeft = a - 1
	j = Fn14520(m, f, l1, g, g, l0, g, 4, c)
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
	Fn11538(m, f)
	b = m.M
	a = m.StepsLeft
	p = j
m:
	m.StepsLeft = a - 1
	Fn11977(m, l, 1, p)
	b = m.M
	a = m.StepsLeft
b:
	m.StepsLeft = a
	return
d:
	k = 0
	m.StepsLeft = a - 1
	Fn322(m, 968208, 639, k, k)
	b = m.M
	a = m.StepsLeft
	goto b
e:
	d = h
	goto f
j:
	m.StepsLeft = a - 1
	Fn11976(m, f, l, 0, 1, 0, 2080)
	b = m.M
	a = m.StepsLeft
	goto b
g:
	r = *(*int64)(unsafe.Add(b, uint64(c+232)))
	if r != 7541 {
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
	Fn322(m, 968208, 660, n, n)
	b = m.M
	a = m.StepsLeft
	goto l
}
func Fn14530(m *base.Module, l0 int64) int64 {
	return 256
}
func Fn14533(m *base.Module, l0 int64, l1 int64) int64 {
	return 336
}
func Fn14549(m *base.Module, l0 int64, l1 int64) int64 {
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
	o = Fn5480(m, l1, 968016, a)
	b = m.M
	c = m.StepsLeft
	m.G0 = a + d
	m.StepsLeft = c
	return base.I64_extend_i32_s(o)
}
func Fn14588(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, e, g, d int32
	var c, h int64
	m.StepsLeft = a - 1
	Fn1367(m, l0)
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
	g = Fn15868(m, l0+504, l0+496, 8)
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
	Fn1369(m, l0)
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
func Fn14592(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e int64
	var f, d int32
	if 18446744073709550715 <= uint64(l1-1001) {
		m.StepsLeft = a - 1
		Fn1367(m, l0)
		b = m.M
		a = m.StepsLeft
		c = l0 + 560
		if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(b, uint64(c))) = l1
		m.StepsLeft = a - 1
		f = Fn15868(m, l0+504, l0+496, 8)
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
		Fn1369(m, l0)
		b = m.M
		a = m.StepsLeft
		d = 0
	} else {
		d = -34
	}
	m.StepsLeft = a
	return d
}
func Fn14595(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e int64
	var f, d int32
	if 18446744073709548215 <= uint64(l1-4001) {
		m.StepsLeft = a - 1
		Fn1367(m, l0)
		b = m.M
		a = m.StepsLeft
		c = l0 + 552
		if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(b, uint64(c))) = l1
		m.StepsLeft = a - 1
		f = Fn15868(m, l0+504, l0+496, 8)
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
		Fn1369(m, l0)
		b = m.M
		a = m.StepsLeft
		d = 0
	} else {
		d = -34
	}
	m.StepsLeft = a
	return d
}
func Fn14598(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	var d int32
	_ = d
	m.StepsLeft = a - 1
	Fn1367(m, l0)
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
	Fn1369(m, l0)
	b = m.M
	a = m.StepsLeft
	if !guarded && m.MemSize.Load() < uint64(_consts[263]) {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, _consts[264]))
	m.StepsLeft = a - 1
	d = Fn573(m, 16, c, l0+720, 0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn14601(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn14505(m, l0, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn14702(m *base.Module, l0 int64) {
	b := m.M
	var a int32
	a = 1
	if guarded && uint64(l0-2) >= m.MaxMem || !guarded && uint64(l0-2)|(m.MemSize.Load()-uint64(l0-2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(l0-2))) = uint8(a)
	return
}
func Fn14735(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	b = l0 + 3392
	if b != 0 {
		m.StepsLeft = a - 1
		Fn15752(m, b)
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn14749(m *base.Module, l0 int64, l1 int64, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	b = l1 + 2864
	if b != 0 {
		m.StepsLeft = a - 1
		Fn15752(m, b)
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn14795(m *base.Module, l0 int64, l1 int64, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn3244(m, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn14842(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
		panic(oob{})
	}
	a = int32(*(*uint8)(unsafe.Add(b, uint64(l1))))
	return a
}
func Fn15092(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn15421(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn15114(m *base.Module, l0 int64, l1 int64) int32 {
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
	Fn15126(m, l0)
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
	v = Fn14708(m, l0)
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
	i = Fn15448(m, l0)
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
	Fn15361(m, 999613, d+16)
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
	j = Fn15415(m, l0)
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
	Fn15361(m, 999654, d)
	a = m.M
	b = m.StepsLeft
	e = j
	goto a
d:
	p = 999547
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
	t = 999547
	goto j
}
func Fn15144(m *base.Module, l0 int64, l1 int64) int32 {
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
	Fn1320(m, f)
	b = m.M
	a = m.StepsLeft
	if guarded && uint64(l0+4644) >= m.MaxMem || !guarded && uint64(l0+4644)|(m.MemSize.Load()-uint64(l0+4644+1)) >= 1<<48 {
		panic(oob{})
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint64(l0+4644))))
	m.StepsLeft = a - 1
	c = Fn14696(m, l0, g)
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
	d = Fn14698(m, l0, l)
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
	Fn1323(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	o = Fn15402(m, l0, n, 1)
	b = m.M
	a = m.StepsLeft
d:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a - 1
	Fn1323(m, f)
	b = m.M
	a = m.StepsLeft
	goto d
b:
	j = 0
	*(*uint16)(unsafe.Add(b, uint64(e))) = uint16(j)
	m.StepsLeft = a - 1
	k = Fn596(m, l0+4648)
	b = m.M
	a = m.StepsLeft
	goto c
}
func Fn15178(m *base.Module, l0 int64, l1 int64, l2 int32) {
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
			Fn8312(m, c, 3)
			b = m.M
			a = m.StepsLeft
		}
	} else {
		m.StepsLeft = a - 1
		Fn11470(m, d)
		b = m.M
		a = m.StepsLeft
	}
	if guarded && uint64(l1+32) >= m.MaxMem || !guarded && uint64(l1+32)|(m.MemSize.Load()-uint64(l1+32+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(b, uint64(l1+32)))
	m.StepsLeft = a - 1
	Fn3244(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn3244(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn15182(m *base.Module, l0 int64, l1 int64) int32 {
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
	Fn1320(m, f)
	b = m.M
	a = m.StepsLeft
	if guarded && uint64(l0+4644) >= m.MaxMem || !guarded && uint64(l0+4644)|(m.MemSize.Load()-uint64(l0+4644+1)) >= 1<<48 {
		panic(oob{})
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint64(l0+4644))))
	m.StepsLeft = a - 1
	c = Fn14696(m, l0, g)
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
	d = Fn14698(m, l0, l)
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
	Fn1323(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	o = Fn15402(m, l0, n, 1)
	b = m.M
	a = m.StepsLeft
d:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a - 1
	Fn1323(m, f)
	b = m.M
	a = m.StepsLeft
	goto d
b:
	j = 0
	*(*uint16)(unsafe.Add(b, uint64(e))) = uint16(j)
	m.StepsLeft = a - 1
	k = Fn596(m, l0+4648)
	b = m.M
	a = m.StepsLeft
	goto c
}
func Fn15201(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+818) >= m.MaxMem || !guarded && uint64(l0+818)|(m.MemSize.Load()-uint64(l0+818+2)) >= 1<<48 {
		panic(oob{})
	}
	a = int32(*(*uint16)(unsafe.Add(b, uint64(l0+818))))
	return a
}
func Fn15202(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+832) >= m.MaxMem || !guarded && uint64(l0+832)|(m.MemSize.Load()-uint64(l0+832+4)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, uint64(l0+832)))
	return a
}
func Fn15345(m *base.Module, l0 int64, l1 int64) int32 {
	return -38
}
func Fn15346(m *base.Module, l0 int64, l1 int32, l2 int32) {
	return
}
func Fn15347(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64 {
	return -38
}
func Fn15413(m *base.Module, l0 int64, l1 int64) int32 {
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
		Fn1320(m, i)
		a = m.M
		c = m.StepsLeft
		m.StepsLeft = c - 1
		Fn14679(m, l0)
		a = m.M
		c = m.StepsLeft
		m.StepsLeft = c - 1
		Fn1323(m, i)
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
			if !guarded && m.MemSize.Load() < uint64(_consts[265]) {
				panic(oob{})
			}
			n = int32(*(*uint8)(unsafe.Add(a, _consts[266])))
			*(*uint8)(unsafe.Add(a, uint64(b)+28)) = uint8(n)
			o = int32(*(*uint16)(unsafe.Add(a, _consts[267])))
			*(*uint16)(unsafe.Add(a, uint64(b)+26)) = uint16(o)
		} else {
			if !guarded && m.MemSize.Load() < uint64(_consts[267]) {
				panic(oob{})
			}
			p = int32(*(*uint8)(unsafe.Add(a, _consts[268])))
			*(*uint8)(unsafe.Add(a, uint64(b)+28)) = uint8(p)
			q = int32(*(*uint16)(unsafe.Add(a, _consts[269])))
			*(*uint16)(unsafe.Add(a, uint64(b)+26)) = uint16(q)
		}
		if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+31)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint8)(unsafe.Add(a, uint64(b)+30)) = uint8(g)
		*(*uint8)(unsafe.Add(a, uint64(b)+29)) = uint8(k)
		m.StepsLeft = c - 1
		d = Fn15397(m, l0, 1025, 5, b+26, 0, 200, 0)
		a = m.M
		c = m.StepsLeft
		if d == -61 {
			e = g
		} else {
			if 18446744073709547521 <= uint64(d) {
				if l0 == 0 {
					j = 999547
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
				Fn15361(m, 999515, b)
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
				Fn11538(m, d)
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
func Fn15441(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn15438(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn15456(m *base.Module, l0 int64, l1 int64) int32 {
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
	A = Fn14999(m, l0)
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
	Fn1320(m, s)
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
	Fn1323(m, s)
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
	f = Fn15397(m, l0, 3098, 1, d+31, 0, 200, 0)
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
	Fn11538(m, f)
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
	D = Fn15868(m, c+20, h+16, 6)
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
	Fn15361(m, 999515, d)
	a = m.M
	b = m.StepsLeft
	e = base.I32_wrap_i64(f)
	goto a
u:
	z = 999547
	goto v
}
func Fn15475(m *base.Module, l0 int64, l1 int64) int32 {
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
	r = Fn15426(m, l0, 0)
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
	F = Fn15438(m, l0)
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
	e = Fn15397(m, l0, 3130, o, c+24, 0, 200, 0)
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
	Fn11538(m, e)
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
	p = Fn15457(m, l0)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		d = p
		goto a
	}
	m.StepsLeft = b - 1
	q = Fn15422(m, l0)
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
	Fn15361(m, 999515, c)
	a = m.M
	b = m.StepsLeft
	i = base.I32_wrap_i64(e)
	goto i
l:
	j = 999547
	goto m
e:
	m.StepsLeft = b - 1
	s = Fn15428(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		d = s
		goto a
	}
	m.StepsLeft = b - 1
	t = Fn15434(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		d = t
		goto a
	}
	m.StepsLeft = b - 1
	E = Fn15435(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	d = E
	goto a
}
func Fn15611(m *base.Module, l0 int64) {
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
		Fn322(m, 323811, 1560, b, b)
		c = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn15660(m *base.Module) int32 {
	e := m.M
	var a, b, f int64
	var c, d int32
	if !guarded && m.MemSize.Load() < uint64(_consts[270]) {
		panic(oob{})
	}
	a = int64(*(*uint8)(unsafe.Add(e, _consts[271])))
	if uint64(a) <= 45 {
		b = 0
		if guarded && uint64(a<<3+12044064) >= m.MaxMem || !guarded && uint64(a<<3+12044064)|(m.MemSize.Load()-uint64(a<<3+12044064+8)) >= 1<<48 {
			panic(oob{})
		}
		f = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(e, uint64(a<<3+12044064))), base.Ui64(b), base.Ui64(int64(1008864))))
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
func Fn15678(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32 {
	return 0
}
func Fn15679(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+1136) >= m.MaxMem || !guarded && uint64(l0+1136)|(m.MemSize.Load()-uint64(l0+1136+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+1136)))
	return a
}
func Fn15680(m *base.Module, l0 int64, l1 int32, l2 int32) int32 {
	return 0
}
func Fn15684(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	return -95
}
func Fn15698(m *base.Module) int32 {
	return 3
}
func Fn15714(m *base.Module, l0 int64, l1 int64) int64 {
	return -1
}
func Fn15718(m *base.Module, l0 int64) {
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
	Fn2852(m, e)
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
	if !guarded && m.MemSize.Load() < uint64(_consts[272]) {
		panic(oob{})
	}
	i = int32(*(*uint8)(unsafe.Add(b, _consts[273])))
	if i != 0 {
		goto a
	}
	j = 1
	*(*uint8)(unsafe.Add(b, _consts[273])) = uint8(j)
	d = 0
	m.StepsLeft = a - 1
	Fn322(m, 518682, 232, d, d)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn15770(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int64
	var e int32
	c = 12036792
	m.StepsLeft = a - 1
	Fn1345(m, c)
	b = m.M
	a = m.StepsLeft
	if !guarded && m.MemSize.Load() < uint64(_consts[186]) {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(b, _consts[187]))
	m.StepsLeft = a - 1
	e = Fn11667(m, d, 2268720)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1351(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return e
}
func Fn15773(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn12596(m, l0, 8335)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn15887(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c int64
	var f, g, h, i, j int32
	d = 1014099
	e = m.G0
	c = e - 16
	m.G0 = c
	f = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[274]) {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, _consts[275])) = uint8(f)
	m.StepsLeft = a - 1
	g = Fn15859(m, d, 1014059)
	b = m.M
	a = m.StepsLeft
	if g == 0 {
		m.StepsLeft = a - 1
		Fn1400(m, 1014064, 0)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, _consts[276])) = 0
	} else {
		m.StepsLeft = a - 1
		h = Fn15859(m, d, 1014099)
		b = m.M
		a = m.StepsLeft
		if h == 0 {
			m.StepsLeft = a - 1
			Fn1400(m, 1014105, 0)
			b = m.M
			a = m.StepsLeft
			i = 1
			*(*uint8)(unsafe.Add(b, _consts[275])) = uint8(i)
			*(*int32)(unsafe.Add(b, _consts[276])) = 2
		} else {
			m.StepsLeft = a - 1
			j = Fn15859(m, d, 1014141)
			b = m.M
			a = m.StepsLeft
			if j == 0 {
				m.StepsLeft = a - 1
				Fn1400(m, 1014148, 0)
				b = m.M
				a = m.StepsLeft
				*(*int32)(unsafe.Add(b, _consts[276])) = 1
			} else {
				if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
					panic(oob{})
				}
				*(*int64)(unsafe.Add(b, uint64(c))) = d
				m.StepsLeft = a - 1
				Fn1400(m, 1014185, c)
				b = m.M
				a = m.StepsLeft
				*(*int32)(unsafe.Add(b, _consts[276])) = 0
			}
		}
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return 0
}
func Fn17058(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	m.T0[int64(9379)].(func(*base.Module, int64))(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
