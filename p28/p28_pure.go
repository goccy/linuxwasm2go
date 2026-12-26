//go:build !(linux || darwin) || !arm64 && !amd64

package p28

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "github.com/goccy/linuxwasm2go/p27"
	"sync/atomic"
	"unsafe"
)

func Fn2907(m *base.Module, l0 int64, l1 int32, l2 int64) int32 {
	var ae uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, af, H, ag, t, u, I, v, J, h, c, K, L, N, ah int64
	var B, O, P, C, i, ai, Q, D, aj, R, n, ak, o, k, e, al int64
	var am, S, w, T, an, ao, x, ap, aq, U, f, ar, as, V, y, W int64
	var at, p, au, q, r, l, j, av, s, aw, z, ax int64
	var X, Y, ay, A, az, E, Z, aA, aB, F, aC, aD, G, aE, aF, aG int32
	var aH, aI, aJ, aa, aK, ab, aL, ac, ad int32
	_, _, _, _, _, _ = an, ap, at, ax, aE, aI
	if guarded && uint64(l0+32) >= m.MaxMem || !guarded && uint64(l0+32)|(m.MemSize.Load()-uint64(l0+32+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(a, uint64(l0+32)))
	g = d - 104
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	af = *(*int64)(unsafe.Add(a, uint64(g)))
	H = af & 2
	if l1 != 0 {
		goto i
	}
	if l2 == 0 {
		goto b
	}
	if H == 0 {
		goto b
	}
	if guarded && uint64(d+80) >= m.MaxMem || !guarded && uint64(d+80)|(m.MemSize.Load()-uint64(d+80+8)) >= 1<<48 {
		panic(oob{})
	}
	aq = *(*int64)(unsafe.Add(a, uint64(d+80)))
	m.StepsLeft = b - 1
	Fn1532(m, 12019376)
	a = m.M
	b = m.StepsLeft
	U = int64(uint64(aq+4095) >> 12)
	if l2 == 0 {
		goto j
	}
	f = l2
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = 0
	if guarded && uint64(f+base.I64_extend_i32_u(int32(3))<<3+160) >= m.MaxMem || !guarded && uint64(f+base.I64_extend_i32_u(int32(3))<<3+160)|(m.MemSize.Load()-uint64(f+base.I64_extend_i32_u(int32(3))<<3+160+8)) >= 1<<48 {
		panic(oob{})
	}
	as = int64(base.AtomicRmwSubU64((*uint64)(unsafe.Add(a, uint64(f+base.I64_extend_i32_u(int32(3))<<3+160))), base.Ui64(U)))
	if ar <= as-U {
		goto e
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[2]) {
		panic(oob{})
	}
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if aG != 0 {
		goto e
	}
	aH = 1
	*(*uint8)(unsafe.Add(a, _consts[3])) = uint8(aH)
	V = 0
	m.StepsLeft = b - 1
	Fn427(m, 164610, 276, V, V)
	a = m.M
	b = m.StepsLeft
e:
	if guarded && uint64(f+16) >= m.MaxMem || !guarded && uint64(f+16)|(m.MemSize.Load()-uint64(f+16+8)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(a, uint64(f+16)))
	if guarded && uint64(y+792) >= m.MaxMem || !guarded && uint64(y+792)|(m.MemSize.Load()-uint64(y+792+8)) >= 1<<48 {
		panic(oob{})
	}
	W = *(*int64)(unsafe.Add(a, uint64(y+792)))
	if W != 0 {
		f = W
		goto k
	}
j:
	at = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[4]) {
		panic(oob{})
	}
	aI = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[5]), 65535, base.Ui32(int32(1))))
	aJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[6]))))
	if aJ != 0 {
		goto l
	}
m:
	p = l2 + 48
	aa = 1
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+4)) >= 1<<48 {
		panic(oob{})
	}
	aK = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(p))), base.Ui32(aa)))
	ab = aK - aa
	if 0 <= ab {
		goto c
	}
	m.StepsLeft = b - 1
	aL = Fn8765(m, p, ab)
	a = m.M
	b = m.StepsLeft
	if aL == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	au = Fn1533(m, 11867288)
	a = m.M
	b = m.StepsLeft
	q = l2 + 8
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(a, uint64(q)))
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, uint64(l2)))
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(r))) = l
	if base.I32_wrap_i64(l)&1 == 0 {
		goto n
	}
o:
	*(*int64)(unsafe.Add(a, uint64(q))) = 290
	m.StepsLeft = b - 1
	Fn1536(m, 11867288, au)
	a = m.M
	b = m.StepsLeft
	j = *(*int64)(unsafe.Add(a, uint64(l2+16)))
	if j == 0 {
		goto a
	}
	if guarded && uint64(j+352) >= m.MaxMem || !guarded && uint64(j+352)|(m.MemSize.Load()-uint64(j+352+8)) >= 1<<48 {
		panic(oob{})
	}
	av = *(*int64)(unsafe.Add(a, uint64(j+352)))
	if uint64(av) < 9 {
		goto a
	}
	s = j + 256
	ac = 1
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+4)) >= 1<<48 {
		panic(oob{})
	}
	ad = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(s))), base.Ui32(ac)))
	if ad != ac {
		goto p
	}
	m.StepsLeft = b - 1
	Fn2552(m, j)
	a = m.M
	b = m.StepsLeft
a:
	if l2 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3108(m, l2+32, l2)
	a = m.M
	b = m.StepsLeft
c:
	aw = *(*int64)(unsafe.Add(a, uint64(g)))
	*(*int64)(unsafe.Add(a, uint64(g))) = aw & -3
	if guarded && uint64(l0+16) >= m.MaxMem || !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int64)(unsafe.Add(a, uint64(l0+16)))
	if guarded && uint64(z+104) >= m.MaxMem || !guarded && uint64(z+104)|(m.MemSize.Load()-uint64(z+104+8)) >= 1<<48 {
		panic(oob{})
	}
	ax = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(z+104))), base.Ui64(int64(-9))))
b:
	m.StepsLeft = b
	return 0
i:
	if H != 0 {
		goto b
	}
	if guarded && uint64(d+80) >= m.MaxMem || !guarded && uint64(d+80)|(m.MemSize.Load()-uint64(d+80+8)) >= 1<<48 {
		panic(oob{})
	}
	ag = *(*int64)(unsafe.Add(a, uint64(d+80)))
	t = m.G1
	if guarded && uint64(t+1608) >= m.MaxMem || !guarded && uint64(t+1608)|(m.MemSize.Load()-uint64(t+1608+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(a, uint64(t+1608)))
	if guarded && uint64(u+816) >= m.MaxMem || !guarded && uint64(u+816)|(m.MemSize.Load()-uint64(u+816+8)) >= 1<<48 {
		panic(oob{})
	}
	I = *(*int64)(unsafe.Add(a, uint64(u+816)))
	m.StepsLeft = b - 1
	Fn1532(m, 12019376)
	a = m.M
	b = m.StepsLeft
	v = int64(uint64(ag+4095) >> 12)
	J = 0
	if l2 == J {
		goto q
	}
	h = base.I64_extend_i32_u(int32(3)) << 3
	c = l2
	K = J
	L = 9223372036854775807
r:
	ae++
	if ae&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 9223372036854775807
	if guarded && uint64(c+h+160) >= m.MaxMem || !guarded && uint64(c+h+160)|(m.MemSize.Load()-uint64(c+h+160+8)) >= 1<<48 {
		panic(oob{})
	}
	ah = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(c+h+160))), base.Ui64(v)))
	B = ah + v
	if l2 == c {
		goto s
	}
	O = K
t:
	if L < B {
		goto u
	}
	P = O
v:
	if B < 0 {
		goto w
	}
	C = P
x:
	if guarded && uint64(c+16) >= m.MaxMem || !guarded && uint64(c+16)|(m.MemSize.Load()-uint64(c+16+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(a, uint64(c+16)))
	if guarded && uint64(i+h+904) >= m.MaxMem || !guarded && uint64(i+h+904)|(m.MemSize.Load()-uint64(i+h+904+8)) >= 1<<48 {
		panic(oob{})
	}
	ai = *(*int64)(unsafe.Add(a, uint64(i+h+904)))
	if guarded && uint64(i+792) >= m.MaxMem || !guarded && uint64(i+792)|(m.MemSize.Load()-uint64(i+792+8)) >= 1<<48 {
		panic(oob{})
	}
	Q = *(*int64)(unsafe.Add(a, uint64(i+792)))
	if Q != 0 {
		c = Q
		K = C
		L = ai
		goto r
	}
	D = C
y:
	if D != 9223372036854775807 {
		goto z
	}
A:
	aj = m.G0
	R = aj - 48
	m.G0 = R
	n = m.G1
	if guarded && uint64(n+1512) >= m.MaxMem || !guarded && uint64(n+1512)|(m.MemSize.Load()-uint64(n+1512+8)) >= 1<<48 {
		panic(oob{})
	}
	ak = *(*int64)(unsafe.Add(a, uint64(n+1512)))
	X = 0
	m.StepsLeft = b - 1
	Y = Fn7961(m, ak, 1721600, 14, X)
	a = m.M
	b = m.StepsLeft
	if Y == X {
		goto B
	}
C:
	m.G0 = R + 48
	if base.B2i32(Y == 0) == 0 {
		goto d
	}
D:
	A = 1
	k = l2 + 48
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+4)) >= 1<<48 {
		panic(oob{})
	}
	az = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(k))), base.Ui32(A)))
	if az+A < 0 {
		goto E
	}
	if l2 != 0 {
		G = A
		goto f
	}
d:
	if l2 == 0 {
		goto F
	}
	e = l2
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = 0
	if guarded && uint64(e+base.I64_extend_i32_u(int32(3))<<3+160) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(int32(3))<<3+160)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(int32(3))<<3+160+8)) >= 1<<48 {
		panic(oob{})
	}
	am = int64(base.AtomicRmwSubU64((*uint64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(int32(3))<<3+160))), base.Ui64(v)))
	if al <= am-v {
		goto g
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[2]) {
		panic(oob{})
	}
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if aC != 0 {
		goto g
	}
	aD = 1
	*(*uint8)(unsafe.Add(a, _consts[3])) = uint8(aD)
	S = 0
	m.StepsLeft = b - 1
	Fn427(m, 164610, 276, S, S)
	a = m.M
	b = m.StepsLeft
g:
	if guarded && uint64(e+16) >= m.MaxMem || !guarded && uint64(e+16)|(m.MemSize.Load()-uint64(e+16+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, uint64(e+16)))
	if guarded && uint64(w+792) >= m.MaxMem || !guarded && uint64(w+792)|(m.MemSize.Load()-uint64(w+792+8)) >= 1<<48 {
		panic(oob{})
	}
	T = *(*int64)(unsafe.Add(a, uint64(w+792)))
	if T != 0 {
		e = T
		goto G
	}
F:
	G = 0
f:
	an = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[4]) {
		panic(oob{})
	}
	aE = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[5]), 65535, base.Ui32(int32(1))))
	aF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[6]))))
	if aF != 0 {
		goto H
	}
I:
	if G == 0 {
		goto J
	}
	ao = *(*int64)(unsafe.Add(a, uint64(g)))
	*(*int64)(unsafe.Add(a, uint64(g))) = ao | 2
	if guarded && uint64(l0+16) >= m.MaxMem || !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, uint64(l0+16)))
	if guarded && uint64(x+104) >= m.MaxMem || !guarded && uint64(x+104)|(m.MemSize.Load()-uint64(x+104+8)) >= 1<<48 {
		panic(oob{})
	}
	ap = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(x+104))), base.Ui64(int64(8))))
	m.StepsLeft = b
	return 0
q:
	D = 0
	goto y
s:
	O = B
	goto t
u:
	P = N
	goto v
w:
	C = N
	goto x
z:
	if base.B2i32(I != -1)&base.B2i32(uint64(int64(uint64(I)>>12)) < uint64(D)) == 0 {
		goto D
	}
	goto A
B:
	o = n + 44
	if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+4)) >= 1<<48 {
		panic(oob{})
	}
	ay = *(*int32)(unsafe.Add(a, uint64(o)))
	*(*int32)(unsafe.Add(a, uint64(o))) = ay | 256
	goto C
E:
	E = *(*int32)(unsafe.Add(a, uint64(k)))
	if 3221225471 < uint32(E) {
		F = -536870912
		goto h
	}
	if 0 <= E {
		goto K
	}
	Z = -1610612736
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if aA != 0 {
		F = Z
		goto h
	}
	aB = 1
	*(*uint8)(unsafe.Add(a, _consts[1])) = uint8(aB)
	m.StepsLeft = b - 1
	Fn427(m, 514056, 214, 514069, 0)
	a = m.M
	b = m.StepsLeft
	F = Z
h:
	*(*int32)(unsafe.Add(a, uint64(k))) = F
K:
	if l2 == 0 {
		goto d
	}
	if base.B2i32(uint32(E) < 3221225472)&1 == 0 {
		goto d
	}
	G = A
	goto f
H:
	m.StepsLeft = b - 1
	Fn227(m, 12019376)
	a = m.M
	b = m.StepsLeft
	goto I
J:
	m.StepsLeft = b
	return -12
l:
	m.StepsLeft = b - 1
	Fn227(m, 12019376)
	a = m.M
	b = m.StepsLeft
	goto m
n:
	if guarded && uint64(l+8) >= m.MaxMem || !guarded && uint64(l+8)|(m.MemSize.Load()-uint64(l+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l+8))) = r
	goto o
p:
	if 0 < ad {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8760(m, s, 3)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn10025(m *base.Module, l0 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, k, G, e, H, n, z, o, d, Y, h, Z, p, aa, I, J int64
	var f, c, ab, i, ac, q, r, K, A, L, j, s, N, O, P, l int64
	var Q, t, g, R, u, S, T, B, v, C, w int64
	var ad, E, U, V, ae, F, W, X, D, x, af int32
	if guarded && uint64(l0+352) >= m.MaxMem || !guarded && uint64(l0+352)|(m.MemSize.Load()-uint64(l0+352+8)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(a, uint64(l0+352)))
	k = y + 40
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+8)) >= 1<<48 {
		panic(oob{})
	}
	G = *(*int64)(unsafe.Add(a, uint64(k)))
	if G != k {
		goto h
	}
i:
	m.StepsLeft = b
	return
h:
	e = G
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	H = *(*int64)(unsafe.Add(a, uint64(e)))
	n = 16
	z = e + n
	if !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+8)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(a, uint64(z)))
	if guarded && uint64(o+n) >= m.MaxMem || !guarded && uint64(o+n)|(m.MemSize.Load()-uint64(o+n+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(a, uint64(o+n)))
	if d != 0 {
		goto k
	}
	I = o
l:
	m.StepsLeft = b - 1
	J = Fn10250(m, I)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		goto a
	}
	f = J
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(f+16) >= m.MaxMem || !guarded && uint64(f+16)|(m.MemSize.Load()-uint64(f+16+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, uint64(f+16)))
	if c == 0 {
		goto e
	}
	ab = m.G0
	i = ab - 16
	m.G0 = i
	if c == 0 {
		goto f
	}
	if guarded && uint64(c+60) >= m.MaxMem || !guarded && uint64(c+60)|(m.MemSize.Load()-uint64(c+60+1)) >= 1<<48 {
		panic(oob{})
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint64(c+60))))
	if ae&1 == 0 {
		goto n
	}
o:
	q = c + 56
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+4)) >= 1<<48 {
		panic(oob{})
	}
	F = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(q))), base.Ui32(int32(1))))
	if F == 0 {
		goto p
	}
	W = 1
	if 0 <= F+W|F {
		goto f
	}
	X = W
q:
	m.StepsLeft = b - 1
	Fn8760(m, q, X)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = i + 16
	if c == 0 {
		goto e
	}
	if 18446744073709547520 < uint64(f) {
		goto d
	}
	if guarded && uint64(f+8) >= m.MaxMem || !guarded && uint64(f+8)|(m.MemSize.Load()-uint64(f+8+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(a, uint64(f+8)))
	if r == 0 {
		goto d
	}
	if guarded && uint64(r+8) >= m.MaxMem || !guarded && uint64(r+8)|(m.MemSize.Load()-uint64(r+8+8)) >= 1<<48 {
		panic(oob{})
	}
	K = *(*int64)(unsafe.Add(a, uint64(r+8)))
	if K == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int64))(m, f)
	a = m.M
	b = m.StepsLeft
d:
	D = 1
	if guarded && uint64(c+352) >= m.MaxMem || !guarded && uint64(c+352)|(m.MemSize.Load()-uint64(c+352+8)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int64)(unsafe.Add(a, uint64(c+352)))
	if A == 0 {
		l = c
		x = D
		goto b
	}
	if 18446744073709547520 < uint64(A) {
		l = c
		x = D
		goto b
	}
	if A == y {
		goto c
	}
	m.StepsLeft = b - 1
	L = Fn10250(m, y)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		l = c
		x = D
		goto b
	}
	j = L
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == A {
		goto s
	}
	m.StepsLeft = b - 1
	O = Fn10251(m, j)
	a = m.M
	b = m.StepsLeft
	if O != 0 {
		j = O
		goto r
	}
	l = c
	x = D
b:
	Q = e - 8
	m.StepsLeft = b - 1
	af = Fn10081(m, l, y, Q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn16290(m, l)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		goto a
	}
	if af == -11 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint64(e)))
	g = 8
	R = e + g
	u = *(*int64)(unsafe.Add(a, uint64(R)))
	if guarded && uint64(t+g) >= m.MaxMem || !guarded && uint64(t+g)|(m.MemSize.Load()-uint64(t+g+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(t+g))) = u
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(u))) = t
	S = 290
	*(*int64)(unsafe.Add(a, uint64(R))) = S
	T = 256
	*(*int64)(unsafe.Add(a, uint64(e))) = T
	B = e + 24
	if !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, uint64(B)))
	C = e + 32
	if !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, uint64(C)))
	if guarded && uint64(v+g) >= m.MaxMem || !guarded && uint64(v+g)|(m.MemSize.Load()-uint64(v+g+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(v+g))) = w
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(w))) = v
	*(*int64)(unsafe.Add(a, uint64(C))) = S
	*(*int64)(unsafe.Add(a, uint64(B))) = T
	m.StepsLeft = b - 1
	Fn3483(m, Q)
	a = m.M
	b = m.StepsLeft
a:
	if H != k {
		e = H
		goto j
	}
	goto i
c:
	m.StepsLeft = b - 1
	Fn16290(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
k:
	Y = m.G0
	h = Y - 16
	m.G0 = h
	if d == 0 {
		goto g
	}
	if guarded && uint64(d+60) >= m.MaxMem || !guarded && uint64(d+60)|(m.MemSize.Load()-uint64(d+60+1)) >= 1<<48 {
		panic(oob{})
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint64(d+60))))
	if ad&1 == 0 {
		goto t
	}
u:
	p = d + 56
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+4)) >= 1<<48 {
		panic(oob{})
	}
	E = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(p))), base.Ui32(int32(1))))
	if E == 0 {
		goto v
	}
	U = 1
	if 0 <= E+U|E {
		goto g
	}
	V = U
w:
	m.StepsLeft = b - 1
	Fn8760(m, p, V)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = h + 16
	if d != 0 {
		l = d
		x = 0
		goto b
	}
	aa = *(*int64)(unsafe.Add(a, uint64(z)))
	I = aa
	goto l
t:
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	Z = *(*int64)(unsafe.Add(a, uint64(d)))
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h)+8)) = d
	*(*int64)(unsafe.Add(a, uint64(h))) = Z
	m.StepsLeft = b - 1
	Fn427(m, 1027239, 642, 1027253, h)
	a = m.M
	b = m.StepsLeft
	goto u
v:
	V = 2
	goto w
e:
	m.StepsLeft = b - 1
	P = Fn10251(m, f)
	a = m.M
	b = m.StepsLeft
	if P != 0 {
		f = P
		goto m
	}
	goto a
n:
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	ac = *(*int64)(unsafe.Add(a, uint64(c)))
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(i)+8)) = c
	*(*int64)(unsafe.Add(a, uint64(i))) = ac
	m.StepsLeft = b - 1
	Fn427(m, 1027239, 642, 1027253, i)
	a = m.M
	b = m.StepsLeft
	goto o
p:
	X = 2
	goto q
s:
	if guarded && uint64(j+8) >= m.MaxMem || !guarded && uint64(j+8)|(m.MemSize.Load()-uint64(j+8+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(a, uint64(j+8)))
	if s == 0 {
		goto c
	}
	if guarded && uint64(s+8) >= m.MaxMem || !guarded && uint64(s+8)|(m.MemSize.Load()-uint64(s+8+8)) >= 1<<48 {
		panic(oob{})
	}
	N = *(*int64)(unsafe.Add(a, uint64(s+8)))
	if N == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module, int64))(m, j)
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn10032(m *base.Module, l0 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var gB, d, gC, al, gD, a9, ba, gE, gF, n, cM, b4, aG, b5, dt, cN int64
	var du, gG, aH, dv, gH, bb, dw, gI, dx, aI, o, gJ, am, gK, bc, V int64
	var aJ, gL, dy, b6, gM, z, gN, H, gO, gP, L, b7, gQ, b8, gR, gS int64
	var dz, gT, dA, gU, p, gV, dB, gW, dC, cO, dD, N, gX, bd, an, gY int64
	var dE, dF, gZ, g0, b9, ca, be, g1, W, cP, dG, bf, ao, dH, g, g2 int64
	var dI, bg, g3, dJ, X, A, bh, g4, dK, cb, bi, g5, dL, bj, ap, dM int64
	var h, g6, dN, bk, g7, dO, Y, B, bl, g8, dP, cc, dQ, g9, cd, bm int64
	var aq, dR, dS, i, ha, dT, bn, hb, dU, Z, C, bo, hc, dV, ce, bp int64
	var hd, bq, he, br, hf, O, aa, q, dW, dX, aK, hg, dY, dZ, r, d0 int64
	var d1, aL, hh, d2, d3, s, d4, d5, aM, hi, d6, d7, ab, hj, hk, hl int64
	var hm, t, hn, d8, ho, hp, hq, u, hr, d9, hs, ht, v, hu, ea, hv int64
	var hw, hx, hy, hz, ac, eb, ec, ed, ad, ee, ef, eg, ae, eh, ei, ej int64
	var cf, hA, c, ek, el, P, hB, bs, ar, hC, em, I, hD, as, hE, bt int64
	var hF, e, cg, bu, hG, en, hH, eo, aN, ch, hI, hJ, aO, ci, w, ep int64
	var eq, aP, hK, er, es, cj, et, Q, eu, ev, aQ, hL, ew, ex, ey, ez int64
	var hM, ck, bv, at, eA, eB, j, hN, eC, bw, hO, eD, af, D, bx, hP int64
	var eE, cl, eF, by, au, eG, k, hQ, eH, bz, hR, eI, ag, E, bA, hS int64
	var eJ, cm, hT, eK, eL, hU, eM, bB, hV, cn, eN, aR, eO, eP, eQ, co int64
	var ah, eR, eS, eT, hW, hX, F, hY, hZ, h0, h1, h2, x, h3, bC, cQ int64
	var eU, cR, h4, aS, cS, bD, av, eV, eW, l, h5, eX, bE, h6, eY, ai int64
	var G, bF, h7, eZ, cp, h8, f, e0, h9, e1, ia, e2, ib, ic, e3, id int64
	var ie, ig, ih, e4, e5, R, ii, bG, aw, ij, e6, e7, ik, il, cq, aT int64
	var bH, im, e8, e9, bI, in, bJ, io, fa, ip, iq, aU, fb, ir, J, fc int64
	var aV, is, bK, bL, aj, bM, bN, fd, fe, bO, cr, bP, ff, fg, cT, fh int64
	var it, iu, fi, iv, cs, fj, iw, ix, iy, iz, fk, iA, iB, iC, iD, fl int64
	var iE, iF, cU, fm, aW, bQ, fn, iG, iH, fo, iI, bR, iJ, iK, fp, cV int64
	var fq, S, iL, bS, ax, iM, fr, fs, iN, iO, ct, cu, bT, iP, aE, aF int64
	var ft, iQ, iR, iS, aX, fu, ak, fv, fw, iT, fx, iU, iV, iW, iX, ay int64
	var bU, bV, cv, iY, iZ, i0, i1, i2, i3, T, i4, i5, fy, i6, fz, fA int64
	var bW, cw, i7, cW, i8, i9, ja, jb, K, jc, jd, y, cx, je, fB, jf int64
	var fC, cy, jg, jh, ji, jj, U, fD, cX, jk, cz, fE, bX, jl, cY, cZ int64
	var aY, bY, bZ, jm, cA, cB, c0 int64
	var cC, jn, c1, fF, fG, jo, jp, fH, jq, c2, fI, fJ, fK, jr, fL, js int32
	var b0, jt, ju, jv, fM, jw, jx, jy, jz, c3, jA, jB, jC, jD, jE, jF int32
	var jG, fN, fO, jH, fP, cD, c4, jI, jJ, jK, jL, jM, fQ, fR, jN, fS int32
	var cE, c5, jO, jP, jQ, jR, jS, fT, fU, jT, fV, cF, c6, fW, fX, cG int32
	var fY, fZ, az, c7, aZ, jU, f0, aA, c8, a0, f1, aB, c9, a1, f2, jV int32
	var jW, jX, jY, da, f3, f4, jZ, j0, j1, j2, db, dc, j3, f5, j4, j5 int32
	var j6, j7, dd, f6, f7, a2, de, a3, df, a4, b1, j8, dg, f8, f9, j9 int32
	var ka, ga, aC, dh, a5, kb, gb, aD, di, a6, kc, kd, ke, kf, kg, gc int32
	var gd, kh, ge, cH, dj, ki, kj, kk, kl, km, gf, gg, kn, gh, cI, dk int32
	var dl, ko, a7, dm, a8, gi, b2, kp, dn, kq, do, kr, dp, gj, ks, kt int32
	var ku, kv, kw, kx, gk, gl, ky, gm, cJ, gn, cK, gp, gq, gr, kz, kA int32
	var kB, kC, kD, kE, kF, kG, kH, kI, gs, gt, gu, kJ, kK, kL, kM, dq int32
	var gv, gw, kN, kO, kP, gx, gy, kQ, kR, gz, kS, kT, kU, kV, gA, dr int32
	var b3, cL, ds int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gS, gZ, g1, g2, g6, ha, hG, hN, hQ, h5, ic, ie, ik, im, iz, iN
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iP, i8, jo, jA, jD, jJ, jP, j9, kd, kj, ks, ku, kA, kC, kE, kF
	_, _, _, _ = kJ, kL, kO, kR
	gB = m.G0
	d = gB - 32
	m.G0 = d
	cC = -22
	if l0 == 0 {
		c0 = d
		ds = cC
		goto D
	}
	gC = m.G0
	al = gC - 16
	m.G0 = al
	if l0 == 0 {
		goto E
	}
	if guarded && uint64(l0+60) >= m.MaxMem || !guarded && uint64(l0+60)|(m.MemSize.Load()-uint64(l0+60+1)) >= 1<<48 {
		panic(oob{})
	}
	jn = int32(*(*uint8)(unsafe.Add(a, uint64(l0+60))))
	if jn&1 == 0 {
		goto ad
	}
ae:
	a9 = l0 + 56
	if guarded && uint64(a9) >= m.MaxMem || !guarded && uint64(a9)|(m.MemSize.Load()-uint64(a9+4)) >= 1<<48 {
		panic(oob{})
	}
	c1 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(a9))), base.Ui32(int32(1))))
	if c1 == 0 {
		goto af
	}
	fF = 1
	if 0 <= c1+fF|c1 {
		goto E
	}
	fG = fF
ag:
	m.StepsLeft = b - 1
	Fn8760(m, a9, fG)
	a = m.M
	b = m.StepsLeft
E:
	m.G0 = al + 16
	if l0 == 0 {
		c0 = d
		ds = cC
		goto D
	}
	ba = l0 + 72
	if guarded && uint64(ba) >= m.MaxMem || !guarded && uint64(ba)|(m.MemSize.Load()-uint64(ba+8)) >= 1<<48 {
		panic(oob{})
	}
	gE = *(*int64)(unsafe.Add(a, uint64(ba)))
	if gE == 0 {
		goto ah
	}
ai:
	b5 = l0 + 80
	if !guarded && uint64(b5)|(m.MemSize.Load()-uint64(b5+8)) >= 1<<48 {
		panic(oob{})
	}
	dt = *(*int64)(unsafe.Add(a, uint64(b5)))
	if dt != 0 {
		goto aj
	}
ak:
	dv = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	gH = *(*int64)(unsafe.Add(a, uint64(l0)))
	if gH == dv {
		goto al
	}
am:
	if guarded && uint64(l0 - -64) >= m.MaxMem || !guarded && uint64(l0 - -64)|(m.MemSize.Load()-uint64(l0 - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(a, uint64(l0 - -64)))
	if o != 0 {
		goto an
	}
	V = dv
ao:
	m.StepsLeft = b - 1
	aJ = Fn10057(m, l0, V)
	a = m.M
	b = m.StepsLeft
	if 18446744073709547521 <= uint64(aJ) {
		goto ap
	}
	if aJ == 0 {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint64(l0+24))) = aJ
	dy = aJ
ar:
	b6 = 0
	gM = m.G0
	z = gM - 32
	m.G0 = z
	fK = -22
	if l0 == b6 {
		b0 = fK
		goto l
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint64(l0+60))))
	if jr&1 == 0 {
		goto as
	}
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(z)+24)) = b6
	m.StepsLeft = b - 1
	fL = Fn16284(m, l0, b6, b6)
	a = m.M
	b = m.StepsLeft
	if fL != 0 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint64(l0+24))) = dy
	m.StepsLeft = b - 1
	js = Fn16287(m, l0)
	a = m.M
	b = m.StepsLeft
	b0 = js
l:
	m.G0 = z + 32
	if b0 == 0 {
		goto au
	}
	U = aJ
	gz = b0
av:
	if U == 0 {
		goto d
	}
	if !guarded && uint64(l0+392)|(m.MemSize.Load()-uint64(l0+392+8)) >= 1<<48 {
		panic(oob{})
	}
	fD = *(*int64)(unsafe.Add(a, uint64(l0+392)))
	if fD == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	cX = Fn10169(m, fD)
	a = m.M
	b = m.StepsLeft
	if cX == 0 {
		goto d
	}
	if guarded && uint64(U+32) >= m.MaxMem || !guarded && uint64(U+32)|(m.MemSize.Load()-uint64(U+32+8)) >= 1<<48 {
		panic(oob{})
	}
	jk = *(*int64)(unsafe.Add(a, uint64(U+32)))
	m.StepsLeft = b - 1
	Fn16290(m, cX+24)
	a = m.M
	b = m.StepsLeft
	if jk != cX+296 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1488(m, 12071024)
	a = m.M
	b = m.StepsLeft
	cz = U + 56
	if !guarded && uint64(cz)|(m.MemSize.Load()-uint64(cz+4)) >= 1<<48 {
		panic(oob{})
	}
	kS = *(*int32)(unsafe.Add(a, uint64(cz)))
	kT = *(*int32)(unsafe.Add(a, uint64(cz)))
	if kT != 0 {
		goto F
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[7]) {
		panic(oob{})
	}
	kU = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if kU != 0 {
		goto F
	}
	kV = 1
	*(*uint8)(unsafe.Add(a, _consts[8])) = uint8(kV)
	fE = 0
	m.StepsLeft = b - 1
	Fn427(m, 652592, 3419, fE, fE)
	a = m.M
	b = m.StepsLeft
F:
	bX = *(*int64)(unsafe.Add(a, uint64(U+48)))
	if bX == 0 {
		goto aw
	}
	if guarded && uint64(bX - -64) >= m.MaxMem || !guarded && uint64(bX - -64)|(m.MemSize.Load()-uint64(bX - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	jl = *(*int64)(unsafe.Add(a, uint64(bX - -64)))
	gA = base.B2i32(jl == 0)
ax:
	if gA == 0 {
		goto G
	}
	if kS != 1 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn16293(m, U)
	a = m.M
	b = m.StepsLeft
G:
	m.StepsLeft = b - 1
	Fn16290(m, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1491(m, 12071024)
	a = m.M
	b = m.StepsLeft
d:
	cY = l0
	cZ = d
	dr = gz
ay:
	if V == 0 {
		aY = cY
		bY = cZ
		b3 = dr
		goto e
	}
	m.StepsLeft = b - 1
	Fn16290(m, V)
	a = m.M
	b = m.StepsLeft
	aY = cY
	bY = cZ
	b3 = dr
e:
	bZ = aY + 72
	if guarded && uint64(bZ) >= m.MaxMem || !guarded && uint64(bZ)|(m.MemSize.Load()-uint64(bZ+8)) >= 1<<48 {
		panic(oob{})
	}
	jm = *(*int64)(unsafe.Add(a, uint64(bZ)))
	m.StepsLeft = b - 1
	Fn3483(m, jm)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(bZ))) = 0
	cA = aY
	cB = bY
	cL = b3
m:
	m.StepsLeft = b - 1
	Fn16290(m, cA)
	a = m.M
	b = m.StepsLeft
	c0 = cB
	ds = cL
D:
	m.G0 = c0 + 32
	m.StepsLeft = b
	return ds
ad:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	gD = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(al) >= m.MaxMem || !guarded && uint64(al)|(m.MemSize.Load()-uint64(al+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(al)+8)) = l0
	*(*int64)(unsafe.Add(a, uint64(al))) = gD
	m.StepsLeft = b - 1
	Fn427(m, 1027239, 642, 1027253, al)
	a = m.M
	b = m.StepsLeft
	goto ae
af:
	fG = 2
	goto ag
ah:
	if !guarded && m.MemSize.Load() < uint64(_consts[9]) {
		panic(oob{})
	}
	gF = *(*int64)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	n = Fn3508(m, gF, 3520, 216)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(ba))) = n
	if n != 0 {
		if guarded && uint64(n+200) >= m.MaxMem || !guarded && uint64(n+200)|(m.MemSize.Load()-uint64(n+200+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(n+200))) = l0
		if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+4)) >= 1<<48 {
			panic(oob{})
		}
		*(*int32)(unsafe.Add(a, uint64(n))) = 0
		*(*int64)(unsafe.Add(a, uint64(n+32))) = 4808
		*(*int64)(unsafe.Add(a, uint64(n+24))) = 4807
		cM = n + 8
		*(*int64)(unsafe.Add(a, uint64(cM))) = cM
		*(*int64)(unsafe.Add(a, uint64(n+16))) = cM
		b4 = *(*int64)(unsafe.Add(a, uint64(l0+72)))
		aG = b4 + 168
		if guarded && uint64(aG) >= m.MaxMem || !guarded && uint64(aG)|(m.MemSize.Load()-uint64(aG+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(aG))) = aG
		if !guarded && uint64(b4+176)|(m.MemSize.Load()-uint64(b4+176+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(b4+176))) = aG
		goto ai
	}
	cA = l0
	cB = d
	cL = -12
	goto m
aj:
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+16)) = dt
	cN = 16
	du = d + cN
	gG = m.G0
	aH = gG - cN
	m.G0 = aH
	if guarded && uint64(aH) >= m.MaxMem || !guarded && uint64(aH)|(m.MemSize.Load()-uint64(aH+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aH)+8)) = du
	m.StepsLeft = b - 1
	jo = Fn16284(m, l0, 653112, du)
	a = m.M
	b = m.StepsLeft
	m.G0 = aH + cN
	*(*int64)(unsafe.Add(a, uint64(b5))) = 0
	goto ak
al:
	if !guarded && uint64(l0+96)|(m.MemSize.Load()-uint64(l0+96+8)) >= 1<<48 {
		panic(oob{})
	}
	bb = *(*int64)(unsafe.Add(a, uint64(l0+96)))
	if bb == 0 {
		aY = l0
		bY = d
		b3 = cC
		goto e
	}
	if guarded && uint64(bb+8) >= m.MaxMem || !guarded && uint64(bb+8)|(m.MemSize.Load()-uint64(bb+8+8)) >= 1<<48 {
		panic(oob{})
	}
	dw = *(*int64)(unsafe.Add(a, uint64(bb+8)))
	if dw == 0 {
		aY = l0
		bY = d
		b3 = cC
		goto e
	}
	if !guarded && uint64(l0+364)|(m.MemSize.Load()-uint64(l0+364+4)) >= 1<<48 {
		panic(oob{})
	}
	jp = *(*int32)(unsafe.Add(a, uint64(l0+364)))
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d)+8)) = jp
	*(*int64)(unsafe.Add(a, uint64(d))) = dw
	gI = m.G0
	dx = 16
	aI = gI - dx
	m.G0 = aI
	if guarded && uint64(aI) >= m.MaxMem || !guarded && uint64(aI)|(m.MemSize.Load()-uint64(aI+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aI)+8)) = d
	m.StepsLeft = b - 1
	fH = Fn16284(m, l0, 653115, d)
	a = m.M
	b = m.StepsLeft
	m.G0 = aI + dx
	if fH != 0 {
		aY = l0
		bY = d
		b3 = fH
		goto e
	}
	goto am
an:
	gJ = m.G0
	am = gJ - 16
	m.G0 = am
	if o == 0 {
		goto H
	}
	if guarded && uint64(o+60) >= m.MaxMem || !guarded && uint64(o+60)|(m.MemSize.Load()-uint64(o+60+1)) >= 1<<48 {
		panic(oob{})
	}
	jq = int32(*(*uint8)(unsafe.Add(a, uint64(o+60))))
	if jq&1 == 0 {
		goto az
	}
aA:
	bc = o + 56
	if guarded && uint64(bc) >= m.MaxMem || !guarded && uint64(bc)|(m.MemSize.Load()-uint64(bc+4)) >= 1<<48 {
		panic(oob{})
	}
	c2 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(bc))), base.Ui32(int32(1))))
	if c2 == 0 {
		goto aB
	}
	fI = 1
	if 0 <= c2+fI|c2 {
		goto H
	}
	fJ = fI
aC:
	m.StepsLeft = b - 1
	Fn8760(m, bc, fJ)
	a = m.M
	b = m.StepsLeft
H:
	m.G0 = am + 16
	V = o
	goto ao
az:
	if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+8)) >= 1<<48 {
		panic(oob{})
	}
	gK = *(*int64)(unsafe.Add(a, uint64(o)))
	if guarded && uint64(am) >= m.MaxMem || !guarded && uint64(am)|(m.MemSize.Load()-uint64(am+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(am)+8)) = o
	*(*int64)(unsafe.Add(a, uint64(am))) = gK
	m.StepsLeft = b - 1
	Fn427(m, 1027239, 642, 1027253, am)
	a = m.M
	b = m.StepsLeft
	goto aA
aB:
	fJ = 2
	goto aC
ap:
	cY = l0
	cZ = d
	dr = base.I32_wrap_i64(aJ)
	goto ay
aq:
	gL = *(*int64)(unsafe.Add(a, uint64(l0+24)))
	dy = gL
	goto ar
as:
	gN = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(z)+8)) = l0
	*(*int64)(unsafe.Add(a, uint64(z))) = gN
	m.StepsLeft = b - 1
	Fn1568(m, 1027125, z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn16254(m, 1027093)
	a = m.M
	b = m.StepsLeft
	b0 = fK
	goto l
at:
	m.StepsLeft = b - 1
	Fn1568(m, 1027554, 0)
	a = m.M
	b = m.StepsLeft
	b0 = fL
	goto l
au:
	m.StepsLeft = b - 1
	H = Fn4613(m, l0)
	a = m.M
	b = m.StepsLeft
	if H == 0 {
		goto a
	}
	if uint64(H) <= 18446744073709547520 {
		goto aD
	}
aE:
	if guarded && uint64(H) >= m.MaxMem || !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+8)) >= 1<<48 {
		panic(oob{})
	}
	gP = *(*int64)(unsafe.Add(a, uint64(H)))
	L = gP
aF:
	if L == 0 {
		goto a
	}
	if 18446744073709547520 < uint64(L) {
		goto a
	}
	b7 = L + -64
	if b7 == 0 {
		goto a
	}
	if guarded && uint64(L+8) >= m.MaxMem || !guarded && uint64(L+8)|(m.MemSize.Load()-uint64(L+8+8)) >= 1<<48 {
		panic(oob{})
	}
	gQ = *(*int64)(unsafe.Add(a, uint64(L+8)))
	if gQ != 660672 {
		goto a
	}
	m.StepsLeft = b - 1
	jt = Fn10080(m, l0, L)
	a = m.M
	b = m.StepsLeft
	if jt != 0 {
		goto I
	}
	b8 = L + 16
	if !guarded && uint64(b8)|(m.MemSize.Load()-uint64(b8+8)) >= 1<<48 {
		panic(oob{})
	}
	gR = *(*int64)(unsafe.Add(a, uint64(b8)))
	if gR != 0 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint64(b8))) = l0
I:
	m.StepsLeft = b - 1
	gS = Fn16291(m, b7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ju = Fn5866(m, l0, b7, 660856)
	a = m.M
	b = m.StepsLeft
	if ju != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint64(l0+80)))
	if dz == 0 {
		goto aG
	}
	dA = dz
aH:
	m.StepsLeft = b - 1
	jv = Fn5866(m, b7, l0, dA)
	a = m.M
	b = m.StepsLeft
	if jv == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5867(m, l0, 660856)
	a = m.M
	b = m.StepsLeft
a:
	gU = m.G0
	p = gU - 16
	m.G0 = p
	if l0 == 0 {
		goto aI
	}
	gV = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if gV != 0 {
		goto aJ
	}
aI:
	dB = 0
	m.StepsLeft = b - 1
	Fn427(m, 343872, 373, dB, dB)
	a = m.M
	b = m.StepsLeft
	c3 = -22
aK:
	m.G0 = p + 16
	if c3 == 0 {
		goto aL
	}
	gy = c3
aM:
	m.StepsLeft = b - 1
	K = Fn4613(m, l0)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		goto b
	}
	if uint64(K) <= 18446744073709547520 {
		goto aN
	}
aO:
	if guarded && uint64(K) >= m.MaxMem || !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+8)) >= 1<<48 {
		panic(oob{})
	}
	jd = *(*int64)(unsafe.Add(a, uint64(K)))
	y = jd
aP:
	if y == 0 {
		goto b
	}
	if 18446744073709547520 < uint64(y) {
		goto b
	}
	cx = y + -64
	if cx == 0 {
		goto b
	}
	if guarded && uint64(y+8) >= m.MaxMem || !guarded && uint64(y+8)|(m.MemSize.Load()-uint64(y+8+8)) >= 1<<48 {
		panic(oob{})
	}
	je = *(*int64)(unsafe.Add(a, uint64(y+8)))
	if je != 660672 {
		goto b
	}
	fB = *(*int64)(unsafe.Add(a, uint64(l0+80)))
	if fB == 0 {
		goto aQ
	}
	fC = fB
aR:
	m.StepsLeft = b - 1
	Fn5867(m, cx, fC)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5867(m, l0, 660856)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	kQ = Fn10080(m, l0, y)
	a = m.M
	b = m.StepsLeft
	if kQ != 0 {
		goto J
	}
	cy = y + 16
	if !guarded && uint64(cy)|(m.MemSize.Load()-uint64(cy+8)) >= 1<<48 {
		panic(oob{})
	}
	jg = *(*int64)(unsafe.Add(a, uint64(cy)))
	if jg != l0 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint64(cy))) = 0
J:
	m.StepsLeft = b - 1
	Fn16290(m, cx)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(y+80)|(m.MemSize.Load()-uint64(y+80+8)) >= 1<<48 {
		panic(oob{})
	}
	jh = *(*int64)(unsafe.Add(a, uint64(y+80)))
	if jh != l0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn10078(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn16290(m, cx)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b - 1
	kR = Fn16304(m, l0, 1, 0)
	a = m.M
	b = m.StepsLeft
	ji = *(*int64)(unsafe.Add(a, uint64(l0+24)))
	if l0 != 0 {
		goto aS
	}
aT:
	U = ji
	gz = gy
	goto av
aD:
	if guarded && uint64(H+8) >= m.MaxMem || !guarded && uint64(H+8)|(m.MemSize.Load()-uint64(H+8+8)) >= 1<<48 {
		panic(oob{})
	}
	gO = *(*int64)(unsafe.Add(a, uint64(H+8)))
	if gO == 660672 {
		L = H
		goto aF
	}
	goto aE
aG:
	gT = *(*int64)(unsafe.Add(a, uint64(l0)))
	dA = gT
	goto aH
aJ:
	fM = 0
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(p)+8)) = fM
	if !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(p)+12)) = fM
	m.StepsLeft = b - 1
	Fn16282(m, l0, p+12, p+8)
	a = m.M
	b = m.StepsLeft
	gW = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if !guarded && m.MemSize.Load() < uint64(_consts[11]) {
		panic(oob{})
	}
	jw = int32(*(*uint16)(unsafe.Add(a, _consts[12])))
	jx = *(*int32)(unsafe.Add(a, uint64(p)+12))
	jy = *(*int32)(unsafe.Add(a, uint64(p)+8))
	m.StepsLeft = b - 1
	jz = Fn5842(m, gW, 654368, jw, jx, jy)
	a = m.M
	b = m.StepsLeft
	c3 = jz
	goto aK
aL:
	if !guarded && uint64(l0+392)|(m.MemSize.Load()-uint64(l0+392+8)) >= 1<<48 {
		panic(oob{})
	}
	dC = *(*int64)(unsafe.Add(a, uint64(l0+392)))
	cO = 0
	if dC == cO {
		W = cO
		goto K
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[13]) {
		panic(oob{})
	}
	dD = *(*int64)(unsafe.Add(a, _consts[14]))
	if dD == 0 {
		W = cO
		goto K
	}
	m.StepsLeft = b - 1
	Fn1532(m, dD+16)
	a = m.M
	b = m.StepsLeft
	N = *(*int64)(unsafe.Add(a, _consts[14]))
	if guarded && uint64(N) >= m.MaxMem || !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+8)) >= 1<<48 {
		panic(oob{})
	}
	gX = *(*int64)(unsafe.Add(a, uint64(N)))
	if N == gX {
		b9 = N
		ca = 0
		goto n
	}
	bd = N
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(bd) >= m.MaxMem || !guarded && uint64(bd)|(m.MemSize.Load()-uint64(bd+8)) >= 1<<48 {
		panic(oob{})
	}
	an = *(*int64)(unsafe.Add(a, uint64(bd)))
	if N == an {
		b9 = N
		ca = 0
		goto n
	}
	if guarded && uint64(an+360) >= m.MaxMem || !guarded && uint64(an+360)|(m.MemSize.Load()-uint64(an+360+8)) >= 1<<48 {
		panic(oob{})
	}
	gY = *(*int64)(unsafe.Add(a, uint64(an+360)))
	if gY != dC {
		bd = an
		goto aU
	}
	dE = 0
	dF = an - 32
	if dF == dE {
		b9 = N
		ca = dE
		goto n
	}
	m.StepsLeft = b - 1
	gZ = Fn16291(m, an-8)
	a = m.M
	b = m.StepsLeft
	g0 = *(*int64)(unsafe.Add(a, _consts[14]))
	b9 = g0
	ca = dF
n:
	be = b9 + 16
	g1 = 0
	if guarded && uint64(be) >= m.MaxMem || !guarded && uint64(be)|(m.MemSize.Load()-uint64(be+2)) >= 1<<48 {
		panic(oob{})
	}
	jA = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(be)), 65535, base.Ui32(int32(1))))
	jB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[6]))))
	if jB != 0 {
		goto aV
	}
aW:
	W = ca
K:
	if W == 0 {
		cG = 0
		goto L
	}
	cP = W + 24
	dG = 654466
	if l0 == 0 {
		goto aX
	}
	bf = l0 + 48
aY:
	if guarded && uint64(bf) >= m.MaxMem || !guarded && uint64(bf)|(m.MemSize.Load()-uint64(bf+8)) >= 1<<48 {
		panic(oob{})
	}
	ao = *(*int64)(unsafe.Add(a, uint64(bf)))
	if ao == 0 {
		goto aZ
	}
	if base.B2i32(ao != 0)&1 == 0 {
		goto a0
	}
	m.StepsLeft = b - 1
	Fn1532(m, 12053252)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(W+72) >= m.MaxMem || !guarded && uint64(W+72)|(m.MemSize.Load()-uint64(W+72+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(a, uint64(W+72)))
	jC = base.B2i32(g == 0)
	if jC == 0 {
		goto a1
	}
a2:
	g2 = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[15]) {
		panic(oob{})
	}
	jD = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[16]), 65535, base.Ui32(int32(1))))
	jE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[6]))))
	if jE != 0 {
		goto a3
	}
a4:
	if g == 0 {
		cD = -2
		goto o
	}
	if guarded && uint64(g+8) >= m.MaxMem || !guarded && uint64(g+8)|(m.MemSize.Load()-uint64(g+8+8)) >= 1<<48 {
		panic(oob{})
	}
	dI = *(*int64)(unsafe.Add(a, uint64(g+8)))
	if dI == 0 {
		goto a5
	}
	bg = dI
a6:
	if guarded && uint64(bg+80) >= m.MaxMem || !guarded && uint64(bg+80)|(m.MemSize.Load()-uint64(bg+80+8)) >= 1<<48 {
		panic(oob{})
	}
	g3 = *(*int64)(unsafe.Add(a, uint64(bg+80)))
	dJ = g3 + 136
	m.StepsLeft = b - 1
	Fn1508(m, dJ)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(g+112)|(m.MemSize.Load()-uint64(g+112+8)) >= 1<<48 {
		panic(oob{})
	}
	X = *(*int64)(unsafe.Add(a, uint64(g+112)))
	if X == 0 {
		goto a7
	}
	if guarded && uint64(X+4) >= m.MaxMem || !guarded && uint64(X+4)|(m.MemSize.Load()-uint64(X+4+4)) >= 1<<48 {
		panic(oob{})
	}
	jF = *(*int32)(unsafe.Add(a, uint64(X+4)))
	if guarded && uint64(X) >= m.MaxMem || !guarded && uint64(X)|(m.MemSize.Load()-uint64(X+4)) >= 1<<48 {
		panic(oob{})
	}
	jG = *(*int32)(unsafe.Add(a, uint64(X)))
	fN = jF
	fO = jG
a8:
	m.StepsLeft = b - 1
	Fn1517(m, dJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	A = Fn5794(m, ao, dG, 41471, fO, fN, 4)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		cb = -12
		goto a9
	}
	if guarded && uint64(ao+60) >= m.MaxMem || !guarded && uint64(ao+60)|(m.MemSize.Load()-uint64(ao+60+1)) >= 1<<48 {
		panic(oob{})
	}
	jH = int32(*(*uint8)(unsafe.Add(a, uint64(ao+60))))
	if jH&32 != 0 {
		goto ba
	}
bb:
	if guarded && uint64(A - -64) >= m.MaxMem || !guarded && uint64(A - -64)|(m.MemSize.Load()-uint64(A - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(A - -64))) = g
	m.StepsLeft = b - 1
	Fn5788(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fP = Fn5796(m, A)
	a = m.M
	b = m.StepsLeft
	if fP != 0 {
		goto bc
	}
	dK = A
bd:
	cb = dK
a9:
	m.StepsLeft = b - 1
	Fn5791(m, g)
	a = m.M
	b = m.StepsLeft
	if uint64(cb) < 18446744073709547521 {
		cD = 0
		goto o
	}
	if cb == -17 {
		goto be
	}
bf:
	cD = base.I32_wrap_i64(cb)
o:
	c4 = cD
bg:
	if c4 == 0 {
		goto bh
	}
	fX = c4
bi:
	if l0 == 0 {
		goto bj
	}
	br = l0 + 48
bk:
	if guarded && uint64(br) >= m.MaxMem || !guarded && uint64(br)|(m.MemSize.Load()-uint64(br+8)) >= 1<<48 {
		panic(oob{})
	}
	hf = *(*int64)(unsafe.Add(a, uint64(br)))
	m.StepsLeft = b - 1
	Fn5814(m, hf, 654458, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn16290(m, cP)
	a = m.M
	b = m.StepsLeft
	cG = fX
L:
	if cG == 0 {
		goto bl
	}
	gx = cG
bm:
	ja = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if !guarded && m.MemSize.Load() < uint64(_consts[12]) {
		panic(oob{})
	}
	jb = *(*int64)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	Fn5814(m, ja, jb, 0)
	a = m.M
	b = m.StepsLeft
	gy = gx
	goto aM
aV:
	m.StepsLeft = b - 1
	Fn227(m, be)
	a = m.M
	b = m.StepsLeft
	goto aW
aX:
	bf = 12053264
	goto aY
aZ:
	c4 = -14
	goto bg
a0:
	dH = 0
	m.StepsLeft = b - 1
	Fn427(m, 345386, 26, dH, dH)
	a = m.M
	b = m.StepsLeft
	cD = -22
	goto o
a1:
	m.StepsLeft = b - 1
	Fn5788(m, g)
	a = m.M
	b = m.StepsLeft
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn227(m, 12053252)
	a = m.M
	b = m.StepsLeft
	goto a4
a5:
	bg = g
	goto a6
a7:
	fN = 0
	fO = 0
	goto a8
ba:
	bh = 48
	g4 = *(*int64)(unsafe.Add(a, uint64(g+bh)))
	if guarded && uint64(A+bh) >= m.MaxMem || !guarded && uint64(A+bh)|(m.MemSize.Load()-uint64(A+bh+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(A+bh))) = g4
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn5791(m, A)
	a = m.M
	b = m.StepsLeft
	dK = base.I64_extend_i32_s(fP)
	goto bd
be:
	m.StepsLeft = b - 1
	Fn5863(m, ao, dG)
	a = m.M
	b = m.StepsLeft
	goto bf
bh:
	if guarded && uint64(l0 - -64) >= m.MaxMem || !guarded && uint64(l0 - -64)|(m.MemSize.Load()-uint64(l0 - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	bi = *(*int64)(unsafe.Add(a, uint64(l0 - -64)))
	if bi == 0 {
		goto M
	}
	g5 = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	if g5 == 508416 {
		goto M
	}
	dL = 654476
	if l0 == 0 {
		goto bn
	}
	bj = l0 + 48
bo:
	if guarded && uint64(bj) >= m.MaxMem || !guarded && uint64(bj)|(m.MemSize.Load()-uint64(bj+8)) >= 1<<48 {
		panic(oob{})
	}
	ap = *(*int64)(unsafe.Add(a, uint64(bj)))
	if ap == 0 {
		goto bp
	}
	if base.B2i32(ap != 0)&1 == 0 {
		goto bq
	}
	m.StepsLeft = b - 1
	Fn1532(m, 12053252)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(bi+48) >= m.MaxMem || !guarded && uint64(bi+48)|(m.MemSize.Load()-uint64(bi+48+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(bi+48)))
	jI = base.B2i32(h == 0)
	if jI == 0 {
		goto br
	}
bs:
	g6 = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[15]) {
		panic(oob{})
	}
	jJ = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[16]), 65535, base.Ui32(int32(1))))
	jK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[6]))))
	if jK != 0 {
		goto bt
	}
bu:
	if h == 0 {
		cE = -2
		goto p
	}
	if guarded && uint64(h+8) >= m.MaxMem || !guarded && uint64(h+8)|(m.MemSize.Load()-uint64(h+8+8)) >= 1<<48 {
		panic(oob{})
	}
	dN = *(*int64)(unsafe.Add(a, uint64(h+8)))
	if dN == 0 {
		goto bv
	}
	bk = dN
bw:
	if guarded && uint64(bk+80) >= m.MaxMem || !guarded && uint64(bk+80)|(m.MemSize.Load()-uint64(bk+80+8)) >= 1<<48 {
		panic(oob{})
	}
	g7 = *(*int64)(unsafe.Add(a, uint64(bk+80)))
	dO = g7 + 136
	m.StepsLeft = b - 1
	Fn1508(m, dO)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(h+112)|(m.MemSize.Load()-uint64(h+112+8)) >= 1<<48 {
		panic(oob{})
	}
	Y = *(*int64)(unsafe.Add(a, uint64(h+112)))
	if Y == 0 {
		goto bx
	}
	if guarded && uint64(Y+4) >= m.MaxMem || !guarded && uint64(Y+4)|(m.MemSize.Load()-uint64(Y+4+4)) >= 1<<48 {
		panic(oob{})
	}
	jL = *(*int32)(unsafe.Add(a, uint64(Y+4)))
	if guarded && uint64(Y) >= m.MaxMem || !guarded && uint64(Y)|(m.MemSize.Load()-uint64(Y+4)) >= 1<<48 {
		panic(oob{})
	}
	jM = *(*int32)(unsafe.Add(a, uint64(Y)))
	fQ = jL
	fR = jM
by:
	m.StepsLeft = b - 1
	Fn1517(m, dO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	B = Fn5794(m, ap, dL, 41471, fR, fQ, 4)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		cc = -12
		goto bz
	}
	if guarded && uint64(ap+60) >= m.MaxMem || !guarded && uint64(ap+60)|(m.MemSize.Load()-uint64(ap+60+1)) >= 1<<48 {
		panic(oob{})
	}
	jN = int32(*(*uint8)(unsafe.Add(a, uint64(ap+60))))
	if jN&32 != 0 {
		goto bA
	}
bB:
	if guarded && uint64(B - -64) >= m.MaxMem || !guarded && uint64(B - -64)|(m.MemSize.Load()-uint64(B - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(B - -64))) = h
	m.StepsLeft = b - 1
	Fn5788(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fS = Fn5796(m, B)
	a = m.M
	b = m.StepsLeft
	if fS != 0 {
		goto bC
	}
	dP = B
bD:
	cc = dP
bz:
	m.StepsLeft = b - 1
	Fn5791(m, h)
	a = m.M
	b = m.StepsLeft
	if uint64(cc) < 18446744073709547521 {
		cE = 0
		goto p
	}
	if cc == -17 {
		goto bE
	}
bF:
	cE = base.I32_wrap_i64(cc)
p:
	c5 = cE
bG:
	if c5 != 0 {
		fW = c5
		goto bH
	}
M:
	dQ = *(*int64)(unsafe.Add(a, uint64(l0+80)))
	if dQ == 0 {
		goto bI
	}
	cd = dQ
bJ:
	if cP == 0 {
		goto bK
	}
	bm = W + 72
bL:
	if guarded && uint64(bm) >= m.MaxMem || !guarded && uint64(bm)|(m.MemSize.Load()-uint64(bm+8)) >= 1<<48 {
		panic(oob{})
	}
	aq = *(*int64)(unsafe.Add(a, uint64(bm)))
	if aq == 0 {
		goto bM
	}
	dR = 0
	if base.B2i32(aq != dR)&base.B2i32(cd != dR) == 0 {
		goto bN
	}
	m.StepsLeft = b - 1
	Fn1532(m, 12053252)
	a = m.M
	b = m.StepsLeft
	i = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	jO = base.B2i32(i == 0)
	if jO == 0 {
		goto bO
	}
bP:
	ha = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[15]) {
		panic(oob{})
	}
	jP = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[16]), 65535, base.Ui32(int32(1))))
	jQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[6]))))
	if jQ != 0 {
		goto bQ
	}
bR:
	if i == 0 {
		cF = -2
		goto q
	}
	if guarded && uint64(i+8) >= m.MaxMem || !guarded && uint64(i+8)|(m.MemSize.Load()-uint64(i+8+8)) >= 1<<48 {
		panic(oob{})
	}
	dT = *(*int64)(unsafe.Add(a, uint64(i+8)))
	if dT == 0 {
		goto bS
	}
	bn = dT
bT:
	if guarded && uint64(bn+80) >= m.MaxMem || !guarded && uint64(bn+80)|(m.MemSize.Load()-uint64(bn+80+8)) >= 1<<48 {
		panic(oob{})
	}
	hb = *(*int64)(unsafe.Add(a, uint64(bn+80)))
	dU = hb + 136
	m.StepsLeft = b - 1
	Fn1508(m, dU)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(i+112)|(m.MemSize.Load()-uint64(i+112+8)) >= 1<<48 {
		panic(oob{})
	}
	Z = *(*int64)(unsafe.Add(a, uint64(i+112)))
	if Z == 0 {
		goto bU
	}
	if guarded && uint64(Z+4) >= m.MaxMem || !guarded && uint64(Z+4)|(m.MemSize.Load()-uint64(Z+4+4)) >= 1<<48 {
		panic(oob{})
	}
	jR = *(*int32)(unsafe.Add(a, uint64(Z+4)))
	if guarded && uint64(Z) >= m.MaxMem || !guarded && uint64(Z)|(m.MemSize.Load()-uint64(Z+4)) >= 1<<48 {
		panic(oob{})
	}
	jS = *(*int32)(unsafe.Add(a, uint64(Z)))
	fT = jR
	fU = jS
bV:
	m.StepsLeft = b - 1
	Fn1517(m, dU)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	C = Fn5794(m, aq, cd, 41471, fU, fT, 4)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		ce = -12
		goto bW
	}
	if guarded && uint64(aq+60) >= m.MaxMem || !guarded && uint64(aq+60)|(m.MemSize.Load()-uint64(aq+60+1)) >= 1<<48 {
		panic(oob{})
	}
	jT = int32(*(*uint8)(unsafe.Add(a, uint64(aq+60))))
	if jT&32 != 0 {
		goto bX
	}
bY:
	if guarded && uint64(C - -64) >= m.MaxMem || !guarded && uint64(C - -64)|(m.MemSize.Load()-uint64(C - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(C - -64))) = i
	m.StepsLeft = b - 1
	Fn5788(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fV = Fn5796(m, C)
	a = m.M
	b = m.StepsLeft
	if fV != 0 {
		goto bZ
	}
	dV = C
b0:
	ce = dV
bW:
	m.StepsLeft = b - 1
	Fn5791(m, i)
	a = m.M
	b = m.StepsLeft
	if uint64(ce) < 18446744073709547521 {
		cF = 0
		goto q
	}
	if ce == -17 {
		goto b1
	}
b2:
	cF = base.I32_wrap_i64(ce)
q:
	c6 = cF
b3:
	if c6 == 0 {
		goto b4
	}
	if l0 == 0 {
		goto b5
	}
	bp = l0 + 48
b6:
	if guarded && uint64(bp) >= m.MaxMem || !guarded && uint64(bp)|(m.MemSize.Load()-uint64(bp+8)) >= 1<<48 {
		panic(oob{})
	}
	hd = *(*int64)(unsafe.Add(a, uint64(bp)))
	m.StepsLeft = b - 1
	Fn5814(m, hd, 654476, 0)
	a = m.M
	b = m.StepsLeft
	fW = c6
bH:
	if l0 == 0 {
		goto b7
	}
	bq = l0 + 48
b8:
	if guarded && uint64(bq) >= m.MaxMem || !guarded && uint64(bq)|(m.MemSize.Load()-uint64(bq+8)) >= 1<<48 {
		panic(oob{})
	}
	he = *(*int64)(unsafe.Add(a, uint64(bq)))
	m.StepsLeft = b - 1
	Fn5814(m, he, 654466, 0)
	a = m.M
	b = m.StepsLeft
	fX = fW
	goto bi
bn:
	bj = 12053264
	goto bo
bp:
	c5 = -14
	goto bG
bq:
	dM = 0
	m.StepsLeft = b - 1
	Fn427(m, 345386, 26, dM, dM)
	a = m.M
	b = m.StepsLeft
	cE = -22
	goto p
br:
	m.StepsLeft = b - 1
	Fn5788(m, h)
	a = m.M
	b = m.StepsLeft
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn227(m, 12053252)
	a = m.M
	b = m.StepsLeft
	goto bu
bv:
	bk = h
	goto bw
bx:
	fQ = 0
	fR = 0
	goto by
bA:
	bl = 48
	g8 = *(*int64)(unsafe.Add(a, uint64(h+bl)))
	if guarded && uint64(B+bl) >= m.MaxMem || !guarded && uint64(B+bl)|(m.MemSize.Load()-uint64(B+bl+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(B+bl))) = g8
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn5791(m, B)
	a = m.M
	b = m.StepsLeft
	dP = base.I64_extend_i32_s(fS)
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn5863(m, ap, dL)
	a = m.M
	b = m.StepsLeft
	goto bF
bI:
	g9 = *(*int64)(unsafe.Add(a, uint64(l0)))
	cd = g9
	goto bJ
bK:
	bm = 12053264
	goto bL
bM:
	c6 = -14
	goto b3
bN:
	dS = 0
	m.StepsLeft = b - 1
	Fn427(m, 345386, 26, dS, dS)
	a = m.M
	b = m.StepsLeft
	cF = -22
	goto q
bO:
	m.StepsLeft = b - 1
	Fn5788(m, i)
	a = m.M
	b = m.StepsLeft
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn227(m, 12053252)
	a = m.M
	b = m.StepsLeft
	goto bR
bS:
	bn = i
	goto bT
bU:
	fT = 0
	fU = 0
	goto bV
bX:
	bo = 48
	hc = *(*int64)(unsafe.Add(a, uint64(i+bo)))
	if guarded && uint64(C+bo) >= m.MaxMem || !guarded && uint64(C+bo)|(m.MemSize.Load()-uint64(C+bo+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(C+bo))) = hc
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn5791(m, C)
	a = m.M
	b = m.StepsLeft
	dV = base.I64_extend_i32_s(fV)
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn5863(m, aq, cd)
	a = m.M
	b = m.StepsLeft
	goto b2
b4:
	m.StepsLeft = b - 1
	Fn16290(m, cP)
	a = m.M
	b = m.StepsLeft
	cG = 0
	goto L
b5:
	bp = 12053264
	goto b6
b7:
	bq = 12053264
	goto b8
bj:
	br = 12053264
	goto bk
bl:
	O = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	aa = *(*int64)(unsafe.Add(a, uint64(l0+392)))
	fY = base.B2i32(aa == 0)
	if fY == 0 {
		goto b9
	}
ca:
	jU = base.B2i32(O == 0)
	if jU == 0 {
		goto cb
	}
cc:
	if !guarded && uint64(l0+400)|(m.MemSize.Load()-uint64(l0+400+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(a, uint64(l0+400)))
	f1 = 0
	if s == 0 {
		a1 = f1
		goto f
	}
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+8)) >= 1<<48 {
		panic(oob{})
	}
	d4 = *(*int64)(unsafe.Add(a, uint64(s)))
	if d4 == 0 {
		a1 = f1
		goto f
	}
	d5 = d4
	aB = -1
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	c9 = Fn5873(m, l0, 0, d5)
	a = m.M
	b = m.StepsLeft
	if c9 != 0 {
		goto ce
	}
	if guarded && uint64(s+base.I64_extend_i32_s(aB+2)<<3) >= m.MaxMem || !guarded && uint64(s+base.I64_extend_i32_s(aB+2)<<3)|(m.MemSize.Load()-uint64(s+base.I64_extend_i32_s(aB+2)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	d7 = *(*int64)(unsafe.Add(a, uint64(s+base.I64_extend_i32_s(aB+2)<<3)))
	if d7 != 0 {
		d5 = d7
		aB = aB + 1
		goto cd
	}
	a1 = 0
f:
	if a1 == 0 {
		goto cf
	}
	de = a1
cg:
	if O == 0 {
		df = de
		goto N
	}
	if guarded && uint64(O+8) >= m.MaxMem || !guarded && uint64(O+8)|(m.MemSize.Load()-uint64(O+8+8)) >= 1<<48 {
		panic(oob{})
	}
	ad = *(*int64)(unsafe.Add(a, uint64(O+8)))
	if ad == 0 {
		goto O
	}
	if guarded && uint64(ad) >= m.MaxMem || !guarded && uint64(ad)|(m.MemSize.Load()-uint64(ad+8)) >= 1<<48 {
		panic(oob{})
	}
	ee = *(*int64)(unsafe.Add(a, uint64(ad)))
	if ee == 0 {
		goto O
	}
	ef = ee
	a3 = 1
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn5874(m, l0, ef)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(ad+base.I64_extend_i32_s(a3)<<3) >= m.MaxMem || !guarded && uint64(ad+base.I64_extend_i32_s(a3)<<3)|(m.MemSize.Load()-uint64(ad+base.I64_extend_i32_s(a3)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	eg = *(*int64)(unsafe.Add(a, uint64(ad+base.I64_extend_i32_s(a3)<<3)))
	if eg != 0 {
		ef = eg
		a3 = a3 + 1
		goto ch
	}
O:
	df = de
N:
	if fY == 0 {
		goto ci
	}
cj:
	b1 = df
r:
	if b1 == 0 {
		goto ck
	}
	gw = b1
cl:
	i3 = *(*int64)(unsafe.Add(a, uint64(l0+392)))
	m.StepsLeft = b - 1
	T = Fn10169(m, i3)
	a = m.M
	b = m.StepsLeft
	if T != 0 {
		goto cm
	}
cn:
	gx = gw
	goto bm
b9:
	if guarded && uint64(aa+16) >= m.MaxMem || !guarded && uint64(aa+16)|(m.MemSize.Load()-uint64(aa+16+8)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(a, uint64(aa+16)))
	fZ = 0
	if q == 0 {
		aZ = fZ
		goto g
	}
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+8)) >= 1<<48 {
		panic(oob{})
	}
	dW = *(*int64)(unsafe.Add(a, uint64(q)))
	if dW == 0 {
		aZ = fZ
		goto g
	}
	dX = dW
	az = -1
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	c7 = Fn5873(m, l0, 0, dX)
	a = m.M
	b = m.StepsLeft
	if c7 != 0 {
		goto cp
	}
	if guarded && uint64(q+base.I64_extend_i32_s(az+2)<<3) >= m.MaxMem || !guarded && uint64(q+base.I64_extend_i32_s(az+2)<<3)|(m.MemSize.Load()-uint64(q+base.I64_extend_i32_s(az+2)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	dZ = *(*int64)(unsafe.Add(a, uint64(q+base.I64_extend_i32_s(az+2)<<3)))
	if dZ != 0 {
		dX = dZ
		az = az + 1
		goto co
	}
	aZ = 0
g:
	if aZ != 0 {
		b1 = aZ
		goto r
	}
	goto ca
cp:
	if az < 0 {
		aZ = c7
		goto g
	}
	aK = base.I64_extend_i32_u(az) << 3
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(q+aK) >= m.MaxMem || !guarded && uint64(q+aK)|(m.MemSize.Load()-uint64(q+aK+8)) >= 1<<48 {
		panic(oob{})
	}
	hg = *(*int64)(unsafe.Add(a, uint64(q+aK)))
	m.StepsLeft = b - 1
	Fn5874(m, l0, hg)
	a = m.M
	b = m.StepsLeft
	dY = aK - 8
	if dY != -8 {
		aK = dY
		goto cq
	}
	aZ = c7
	goto g
cb:
	if guarded && uint64(O+8) >= m.MaxMem || !guarded && uint64(O+8)|(m.MemSize.Load()-uint64(O+8+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(a, uint64(O+8)))
	f0 = 0
	if r == 0 {
		a0 = f0
		goto h
	}
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+8)) >= 1<<48 {
		panic(oob{})
	}
	d0 = *(*int64)(unsafe.Add(a, uint64(r)))
	if d0 == 0 {
		a0 = f0
		goto h
	}
	d1 = d0
	aA = -1
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	c8 = Fn5873(m, l0, 0, d1)
	a = m.M
	b = m.StepsLeft
	if c8 != 0 {
		goto cs
	}
	if guarded && uint64(r+base.I64_extend_i32_s(aA+2)<<3) >= m.MaxMem || !guarded && uint64(r+base.I64_extend_i32_s(aA+2)<<3)|(m.MemSize.Load()-uint64(r+base.I64_extend_i32_s(aA+2)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	d3 = *(*int64)(unsafe.Add(a, uint64(r+base.I64_extend_i32_s(aA+2)<<3)))
	if d3 != 0 {
		d1 = d3
		aA = aA + 1
		goto cr
	}
	a0 = 0
h:
	if a0 != 0 {
		df = a0
		goto N
	}
	goto cc
cs:
	if aA < 0 {
		a0 = c8
		goto h
	}
	aL = base.I64_extend_i32_u(aA) << 3
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(r+aL) >= m.MaxMem || !guarded && uint64(r+aL)|(m.MemSize.Load()-uint64(r+aL+8)) >= 1<<48 {
		panic(oob{})
	}
	hh = *(*int64)(unsafe.Add(a, uint64(r+aL)))
	m.StepsLeft = b - 1
	Fn5874(m, l0, hh)
	a = m.M
	b = m.StepsLeft
	d2 = aL - 8
	if d2 != -8 {
		aL = d2
		goto ct
	}
	a0 = c8
	goto h
ce:
	if aB < 0 {
		a1 = c9
		goto f
	}
	aM = base.I64_extend_i32_u(aB) << 3
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(s+aM) >= m.MaxMem || !guarded && uint64(s+aM)|(m.MemSize.Load()-uint64(s+aM+8)) >= 1<<48 {
		panic(oob{})
	}
	hi = *(*int64)(unsafe.Add(a, uint64(s+aM)))
	m.StepsLeft = b - 1
	Fn5874(m, l0, hi)
	a = m.M
	b = m.StepsLeft
	d6 = aM - 8
	if d6 != -8 {
		aM = d6
		goto cu
	}
	a1 = c9
	goto f
cf:
	ab = *(*int64)(unsafe.Add(a, uint64(l0+96)))
	if ab == 0 {
		goto i
	}
	if guarded && uint64(ab+104) >= m.MaxMem || !guarded && uint64(ab+104)|(m.MemSize.Load()-uint64(ab+104+8)) >= 1<<48 {
		panic(oob{})
	}
	hj = *(*int64)(unsafe.Add(a, uint64(ab+104)))
	if hj == 0 {
		goto i
	}
	if guarded && uint64(ab+96) >= m.MaxMem || !guarded && uint64(ab+96)|(m.MemSize.Load()-uint64(ab+96+8)) >= 1<<48 {
		panic(oob{})
	}
	hk = *(*int64)(unsafe.Add(a, uint64(ab+96)))
	if hk == 0 {
		goto i
	}
	if !guarded && uint64(l0+448)|(m.MemSize.Load()-uint64(l0+448+8)) >= 1<<48 {
		panic(oob{})
	}
	hl = *(*int64)(unsafe.Add(a, uint64(l0+448)))
	if hl&256 != 0 {
		goto i
	}
	hm = m.G0
	t = hm - 16
	m.G0 = t
	if l0 == 0 {
		goto cv
	}
	hn = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if hn != 0 {
		goto cw
	}
cv:
	d8 = 0
	m.StepsLeft = b - 1
	Fn427(m, 343872, 373, d8, d8)
	a = m.M
	b = m.StepsLeft
	da = -22
cx:
	m.G0 = t + 16
	if da != 0 {
		f7 = da
		goto cy
	}
i:
	if !guarded && m.MemSize.Load() < uint64(_consts[18]) {
		panic(oob{})
	}
	f3 = *(*int32)(unsafe.Add(a, _consts[19]))
	if f3 == 0 {
		goto s
	}
	if f3 == 384 {
		goto s
	}
	hp = *(*int64)(unsafe.Add(a, uint64(l0+352)))
	if hp == 0 {
		goto s
	}
	hq = m.G0
	u = hq - 16
	m.G0 = u
	if l0 == 0 {
		goto cz
	}
	hr = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if hr != 0 {
		goto cA
	}
cz:
	d9 = 0
	m.StepsLeft = b - 1
	Fn427(m, 343872, 373, d9, d9)
	a = m.M
	b = m.StepsLeft
	db = -22
cB:
	m.G0 = u + 16
	if db != 0 {
		f6 = db
		goto cC
	}
s:
	dc = 0
	if !guarded && uint64(l0+440)|(m.MemSize.Load()-uint64(l0+440+4)) >= 1<<48 {
		panic(oob{})
	}
	j3 = *(*int32)(unsafe.Add(a, uint64(l0+440)))
	if j3 == dc {
		b1 = dc
		goto r
	}
	ht = m.G0
	v = ht - 16
	m.G0 = v
	if l0 == 0 {
		goto cD
	}
	hu = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if hu != 0 {
		goto cE
	}
cD:
	ea = 0
	m.StepsLeft = b - 1
	Fn427(m, 343872, 373, ea, ea)
	a = m.M
	b = m.StepsLeft
	dd = -22
cF:
	m.G0 = v + 16
	if dd == 0 {
		b1 = dc
		goto r
	}
	hw = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	hx = *(*int64)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	Fn5814(m, hw, hx, 0)
	a = m.M
	b = m.StepsLeft
	f6 = dd
cC:
	hy = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	hz = *(*int64)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	Fn5814(m, hy, hz, 0)
	a = m.M
	b = m.StepsLeft
	f7 = f6
cy:
	ac = *(*int64)(unsafe.Add(a, uint64(l0+400)))
	if ac == 0 {
		goto P
	}
	if guarded && uint64(ac) >= m.MaxMem || !guarded && uint64(ac)|(m.MemSize.Load()-uint64(ac+8)) >= 1<<48 {
		panic(oob{})
	}
	eb = *(*int64)(unsafe.Add(a, uint64(ac)))
	if eb == 0 {
		goto P
	}
	ec = eb
	a2 = 1
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn5874(m, l0, ec)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(ac+base.I64_extend_i32_s(a2)<<3) >= m.MaxMem || !guarded && uint64(ac+base.I64_extend_i32_s(a2)<<3)|(m.MemSize.Load()-uint64(ac+base.I64_extend_i32_s(a2)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	ed = *(*int64)(unsafe.Add(a, uint64(ac+base.I64_extend_i32_s(a2)<<3)))
	if ed != 0 {
		ec = ed
		a2 = a2 + 1
		goto cG
	}
P:
	de = f7
	goto cg
cw:
	f2 = 0
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(t)+8)) = f2
	if !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(t)+12)) = f2
	m.StepsLeft = b - 1
	Fn16282(m, l0, t+12, t+8)
	a = m.M
	b = m.StepsLeft
	ho = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if !guarded && m.MemSize.Load() < uint64(_consts[22]) {
		panic(oob{})
	}
	jV = int32(*(*uint16)(unsafe.Add(a, _consts[23])))
	jW = *(*int32)(unsafe.Add(a, uint64(t)+12))
	jX = *(*int32)(unsafe.Add(a, uint64(t)+8))
	m.StepsLeft = b - 1
	jY = Fn5842(m, ho, 654544, jV, jW, jX)
	a = m.M
	b = m.StepsLeft
	da = jY
	goto cx
cA:
	f4 = 0
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(u)+8)) = f4
	if !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(u)+12)) = f4
	m.StepsLeft = b - 1
	Fn16282(m, l0, u+12, u+8)
	a = m.M
	b = m.StepsLeft
	hs = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	jZ = int32(*(*uint16)(unsafe.Add(a, _consts[24])))
	j0 = *(*int32)(unsafe.Add(a, uint64(u)+12))
	j1 = *(*int32)(unsafe.Add(a, uint64(u)+8))
	m.StepsLeft = b - 1
	j2 = Fn5842(m, hs, 653984, jZ, j0, j1)
	a = m.M
	b = m.StepsLeft
	db = j2
	goto cB
cE:
	f5 = 0
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(v)+8)) = f5
	if !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(v)+12)) = f5
	m.StepsLeft = b - 1
	Fn16282(m, l0, v+12, v+8)
	a = m.M
	b = m.StepsLeft
	hv = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	j4 = int32(*(*uint16)(unsafe.Add(a, _consts[25])))
	j5 = *(*int32)(unsafe.Add(a, uint64(v)+12))
	j6 = *(*int32)(unsafe.Add(a, uint64(v)+8))
	m.StepsLeft = b - 1
	j7 = Fn5842(m, hv, 654592, j4, j5, j6)
	a = m.M
	b = m.StepsLeft
	dd = j7
	goto cF
ci:
	if guarded && uint64(aa+16) >= m.MaxMem || !guarded && uint64(aa+16)|(m.MemSize.Load()-uint64(aa+16+8)) >= 1<<48 {
		panic(oob{})
	}
	ae = *(*int64)(unsafe.Add(a, uint64(aa+16)))
	if ae == 0 {
		goto Q
	}
	if guarded && uint64(ae) >= m.MaxMem || !guarded && uint64(ae)|(m.MemSize.Load()-uint64(ae+8)) >= 1<<48 {
		panic(oob{})
	}
	eh = *(*int64)(unsafe.Add(a, uint64(ae)))
	if eh == 0 {
		goto Q
	}
	ei = eh
	a4 = 1
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn5874(m, l0, ei)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(ae+base.I64_extend_i32_s(a4)<<3) >= m.MaxMem || !guarded && uint64(ae+base.I64_extend_i32_s(a4)<<3)|(m.MemSize.Load()-uint64(ae+base.I64_extend_i32_s(a4)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	ej = *(*int64)(unsafe.Add(a, uint64(ae+base.I64_extend_i32_s(a4)<<3)))
	if ej != 0 {
		ei = ej
		a4 = a4 + 1
		goto cH
	}
Q:
	goto cj
ck:
	cf = 0
	hA = m.G0
	c = hA - 48
	m.G0 = c
	ek = *(*int64)(unsafe.Add(a, uint64(l0+96)))
	if ek == cf {
		b2 = 0
		goto t
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[26]) {
		panic(oob{})
	}
	el = *(*int64)(unsafe.Add(a, _consts[27]))
	if el != 0 {
		goto cI
	}
cJ:
	en = *(*int64)(unsafe.Add(a, uint64(l0+80)))
	if en == 0 {
		goto cK
	}
	eo = en
cL:
	aN = 16
	ch = *(*int64)(unsafe.Add(a, uint64(l0+96)))
	if guarded && uint64(ch) >= m.MaxMem || !guarded && uint64(ch)|(m.MemSize.Load()-uint64(ch+8)) >= 1<<48 {
		panic(oob{})
	}
	hI = *(*int64)(unsafe.Add(a, uint64(ch)))
	if guarded && uint64(c+aN) >= m.MaxMem || !guarded && uint64(c+aN)|(m.MemSize.Load()-uint64(c+aN+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+aN))) = hI
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = eo
	*(*int64)(unsafe.Add(a, uint64(c))) = 654935
	hJ = m.G0
	aO = hJ - aN
	m.G0 = aO
	if guarded && uint64(aO) >= m.MaxMem || !guarded && uint64(aO)|(m.MemSize.Load()-uint64(aO+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aO)+8)) = c
	m.StepsLeft = b - 1
	Fn1592(m, 654880, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = aO + aN
	b2 = -22
t:
	m.G0 = c + 48
	if b2 == 0 {
		goto cM
	}
	gv = b2
cN:
	iX = m.G0
	ay = iX - 16
	m.G0 = ay
	bU = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	bV = *(*int64)(unsafe.Add(a, uint64(l0+392)))
	cv = l0 + 432
	if !guarded && uint64(cv)|(m.MemSize.Load()-uint64(cv+8)) >= 1<<48 {
		panic(oob{})
	}
	iY = *(*int64)(unsafe.Add(a, uint64(cv)))
	if iY != 0 {
		goto cO
	}
cP:
	if l0 != 0 {
		goto cQ
	}
cR:
	i0 = *(*int64)(unsafe.Add(a, uint64(l0+400)))
	m.StepsLeft = b - 1
	Fn5876(m, l0, i0)
	a = m.M
	b = m.StepsLeft
	if bU != 0 {
		goto cS
	}
cT:
	if bV != 0 {
		goto cU
	}
cV:
	m.G0 = ay + 16
	gw = gv
	goto cl
cW:
	if guarded && uint64(e+280) >= m.MaxMem || !guarded && uint64(e+280)|(m.MemSize.Load()-uint64(e+280+8)) >= 1<<48 {
		panic(oob{})
	}
	ci = *(*int64)(unsafe.Add(a, uint64(e+280)))
	if guarded && uint64(ci+24) >= m.MaxMem || !guarded && uint64(ci+24)|(m.MemSize.Load()-uint64(ci+24+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, uint64(ci+24)))
	ga = 0
	if w == 0 {
		a5 = ga
		goto j
	}
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+8)) >= 1<<48 {
		panic(oob{})
	}
	ep = *(*int64)(unsafe.Add(a, uint64(w)))
	if ep == 0 {
		a5 = ga
		goto j
	}
	eq = ep
	aC = -1
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dh = Fn5873(m, l0, 0, eq)
	a = m.M
	b = m.StepsLeft
	if dh != 0 {
		goto cY
	}
	if guarded && uint64(w+base.I64_extend_i32_s(aC+2)<<3) >= m.MaxMem || !guarded && uint64(w+base.I64_extend_i32_s(aC+2)<<3)|(m.MemSize.Load()-uint64(w+base.I64_extend_i32_s(aC+2)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	es = *(*int64)(unsafe.Add(a, uint64(w+base.I64_extend_i32_s(aC+2)<<3)))
	if es != 0 {
		eq = es
		aC = aC + 1
		goto cX
	}
	a5 = 0
j:
	if a5 == 0 {
		goto cZ
	}
	gi = a5
c0:
	m.StepsLeft = b - 1
	Fn16290(m, e+24)
	a = m.M
	b = m.StepsLeft
	b2 = gi
	goto t
cI:
	m.StepsLeft = b - 1
	Fn1532(m, el+16)
	a = m.M
	b = m.StepsLeft
	P = *(*int64)(unsafe.Add(a, _consts[27]))
	if guarded && uint64(P) >= m.MaxMem || !guarded && uint64(P)|(m.MemSize.Load()-uint64(P+8)) >= 1<<48 {
		panic(oob{})
	}
	hB = *(*int64)(unsafe.Add(a, uint64(P)))
	if P == hB {
		e = cf
		cg = P
		goto u
	}
	bs = P
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(bs) >= m.MaxMem || !guarded && uint64(bs)|(m.MemSize.Load()-uint64(bs+8)) >= 1<<48 {
		panic(oob{})
	}
	ar = *(*int64)(unsafe.Add(a, uint64(bs)))
	if ar == P {
		e = cf
		cg = P
		goto u
	}
	if guarded && uint64(ar+248) >= m.MaxMem || !guarded && uint64(ar+248)|(m.MemSize.Load()-uint64(ar+248+8)) >= 1<<48 {
		panic(oob{})
	}
	hC = *(*int64)(unsafe.Add(a, uint64(ar+248)))
	if hC != ek {
		bs = ar
		goto c1
	}
	em = ar - 32
	if em == 0 {
		e = cf
		cg = P
		goto u
	}
	I = ar - 8
	hD = m.G0
	as = hD - 16
	m.G0 = as
	if I == 0 {
		goto R
	}
	if guarded && uint64(I+60) >= m.MaxMem || !guarded && uint64(I+60)|(m.MemSize.Load()-uint64(I+60+1)) >= 1<<48 {
		panic(oob{})
	}
	j8 = int32(*(*uint8)(unsafe.Add(a, uint64(I+60))))
	if j8&1 == 0 {
		goto c2
	}
c3:
	bt = I + 56
	if guarded && uint64(bt) >= m.MaxMem || !guarded && uint64(bt)|(m.MemSize.Load()-uint64(bt+4)) >= 1<<48 {
		panic(oob{})
	}
	dg = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(bt))), base.Ui32(int32(1))))
	if dg == 0 {
		goto c4
	}
	f8 = 1
	if 0 <= dg+f8|dg {
		goto R
	}
	f9 = f8
c5:
	m.StepsLeft = b - 1
	Fn8760(m, bt, f9)
	a = m.M
	b = m.StepsLeft
R:
	m.G0 = as + 16
	hF = *(*int64)(unsafe.Add(a, _consts[27]))
	e = em
	cg = hF
u:
	bu = cg + 16
	hG = 0
	if guarded && uint64(bu) >= m.MaxMem || !guarded && uint64(bu)|(m.MemSize.Load()-uint64(bu+2)) >= 1<<48 {
		panic(oob{})
	}
	j9 = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(bu)), 65535, base.Ui32(int32(1))))
	ka = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[6]))))
	if ka != 0 {
		goto c6
	}
c7:
	if e != 0 {
		goto cW
	}
	goto cJ
c2:
	if guarded && uint64(I) >= m.MaxMem || !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+8)) >= 1<<48 {
		panic(oob{})
	}
	hE = *(*int64)(unsafe.Add(a, uint64(I)))
	if guarded && uint64(as) >= m.MaxMem || !guarded && uint64(as)|(m.MemSize.Load()-uint64(as+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(as)+8)) = I
	*(*int64)(unsafe.Add(a, uint64(as))) = hE
	m.StepsLeft = b - 1
	Fn427(m, 1027239, 642, 1027253, as)
	a = m.M
	b = m.StepsLeft
	goto c3
c4:
	f9 = 2
	goto c5
c6:
	m.StepsLeft = b - 1
	Fn227(m, bu)
	a = m.M
	b = m.StepsLeft
	goto c7
cK:
	hH = *(*int64)(unsafe.Add(a, uint64(l0)))
	eo = hH
	goto cL
cY:
	if aC < 0 {
		a5 = dh
		goto j
	}
	aP = base.I64_extend_i32_u(aC) << 3
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(w+aP) >= m.MaxMem || !guarded && uint64(w+aP)|(m.MemSize.Load()-uint64(w+aP+8)) >= 1<<48 {
		panic(oob{})
	}
	hK = *(*int64)(unsafe.Add(a, uint64(w+aP)))
	m.StepsLeft = b - 1
	Fn5874(m, l0, hK)
	a = m.M
	b = m.StepsLeft
	er = aP - 8
	if er != -8 {
		aP = er
		goto c8
	}
	a5 = dh
	goto j
cZ:
	cj = *(*int64)(unsafe.Add(a, uint64(l0+96)))
	if guarded && uint64(cj+160) >= m.MaxMem || !guarded && uint64(cj+160)|(m.MemSize.Load()-uint64(cj+160+1)) >= 1<<48 {
		panic(oob{})
	}
	kb = int32(*(*uint8)(unsafe.Add(a, uint64(cj+160))))
	if kb == 1 {
		goto c9
	}
da:
	if guarded && uint64(e+96) >= m.MaxMem || !guarded && uint64(e+96)|(m.MemSize.Load()-uint64(e+96+8)) >= 1<<48 {
		panic(oob{})
	}
	ey = *(*int64)(unsafe.Add(a, uint64(e+96)))
	ez = *(*int64)(unsafe.Add(a, uint64(l0+80)))
	if ez == 0 {
		goto db
	}
	ck = ez
dc:
	if ey+24 == 0 {
		goto dd
	}
	bv = ey + 72
de:
	if guarded && uint64(bv) >= m.MaxMem || !guarded && uint64(bv)|(m.MemSize.Load()-uint64(bv+8)) >= 1<<48 {
		panic(oob{})
	}
	at = *(*int64)(unsafe.Add(a, uint64(bv)))
	if at == 0 {
		goto df
	}
	eA = 0
	if base.B2i32(at != eA)&base.B2i32(ck != eA) == 0 {
		goto dg
	}
	m.StepsLeft = b - 1
	Fn1532(m, 12053252)
	a = m.M
	b = m.StepsLeft
	j = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	kc = base.B2i32(j == 0)
	if kc == 0 {
		goto dh
	}
di:
	hN = 0
	kd = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[16]), 65535, base.Ui32(int32(1))))
	ke = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[6]))))
	if ke != 0 {
		goto dj
	}
dk:
	if j == 0 {
		cH = -2
		goto v
	}
	if guarded && uint64(j+8) >= m.MaxMem || !guarded && uint64(j+8)|(m.MemSize.Load()-uint64(j+8+8)) >= 1<<48 {
		panic(oob{})
	}
	eC = *(*int64)(unsafe.Add(a, uint64(j+8)))
	if eC == 0 {
		goto dl
	}
	bw = eC
dm:
	if guarded && uint64(bw+80) >= m.MaxMem || !guarded && uint64(bw+80)|(m.MemSize.Load()-uint64(bw+80+8)) >= 1<<48 {
		panic(oob{})
	}
	hO = *(*int64)(unsafe.Add(a, uint64(bw+80)))
	eD = hO + 136
	m.StepsLeft = b - 1
	Fn1508(m, eD)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(j+112)|(m.MemSize.Load()-uint64(j+112+8)) >= 1<<48 {
		panic(oob{})
	}
	af = *(*int64)(unsafe.Add(a, uint64(j+112)))
	if af == 0 {
		goto dn
	}
	if guarded && uint64(af+4) >= m.MaxMem || !guarded && uint64(af+4)|(m.MemSize.Load()-uint64(af+4+4)) >= 1<<48 {
		panic(oob{})
	}
	kf = *(*int32)(unsafe.Add(a, uint64(af+4)))
	if guarded && uint64(af) >= m.MaxMem || !guarded && uint64(af)|(m.MemSize.Load()-uint64(af+4)) >= 1<<48 {
		panic(oob{})
	}
	kg = *(*int32)(unsafe.Add(a, uint64(af)))
	gc = kf
	gd = kg
do:
	m.StepsLeft = b - 1
	Fn1517(m, eD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	D = Fn5794(m, at, ck, 41471, gd, gc, 4)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		cl = -12
		goto dp
	}
	if guarded && uint64(at+60) >= m.MaxMem || !guarded && uint64(at+60)|(m.MemSize.Load()-uint64(at+60+1)) >= 1<<48 {
		panic(oob{})
	}
	kh = int32(*(*uint8)(unsafe.Add(a, uint64(at+60))))
	if kh&32 != 0 {
		goto dq
	}
dr:
	if guarded && uint64(D - -64) >= m.MaxMem || !guarded && uint64(D - -64)|(m.MemSize.Load()-uint64(D - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(D - -64))) = j
	m.StepsLeft = b - 1
	Fn5788(m, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ge = Fn5796(m, D)
	a = m.M
	b = m.StepsLeft
	if ge != 0 {
		goto ds
	}
	eE = D
dt:
	cl = eE
dp:
	m.StepsLeft = b - 1
	Fn5791(m, j)
	a = m.M
	b = m.StepsLeft
	if uint64(cl) < 18446744073709547521 {
		cH = 0
		goto v
	}
	if cl == -17 {
		goto du
	}
dv:
	cH = base.I32_wrap_i64(cl)
v:
	dj = cH
dw:
	if dj == 0 {
		goto dx
	}
	dl = dj
dy:
	cn = *(*int64)(unsafe.Add(a, uint64(l0+96)))
	if guarded && uint64(cn+160) >= m.MaxMem || !guarded && uint64(cn+160)|(m.MemSize.Load()-uint64(cn+160+1)) >= 1<<48 {
		panic(oob{})
	}
	ko = int32(*(*uint8)(unsafe.Add(a, uint64(cn+160))))
	if ko != 1 {
		dm = dl
		goto S
	}
	eN = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+40)) = eN
	*(*int64)(unsafe.Add(a, uint64(c)+32)) = 654952
	aR = c + 32
	if aR == eN {
		goto T
	}
	eO = *(*int64)(unsafe.Add(a, uint64(aR)))
	if eO == 0 {
		goto T
	}
	eP = eO
	a7 = 1
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn5874(m, l0, eP)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(aR+base.I64_extend_i32_s(a7)<<3) >= m.MaxMem || !guarded && uint64(aR+base.I64_extend_i32_s(a7)<<3)|(m.MemSize.Load()-uint64(aR+base.I64_extend_i32_s(a7)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	eQ = *(*int64)(unsafe.Add(a, uint64(aR+base.I64_extend_i32_s(a7)<<3)))
	if eQ != 0 {
		eP = eQ
		a7 = a7 + 1
		goto dz
	}
T:
	dm = dl
S:
	co = *(*int64)(unsafe.Add(a, uint64(e+280)))
	if guarded && uint64(co+24) >= m.MaxMem || !guarded && uint64(co+24)|(m.MemSize.Load()-uint64(co+24+8)) >= 1<<48 {
		panic(oob{})
	}
	ah = *(*int64)(unsafe.Add(a, uint64(co+24)))
	if ah == 0 {
		goto U
	}
	if guarded && uint64(ah) >= m.MaxMem || !guarded && uint64(ah)|(m.MemSize.Load()-uint64(ah+8)) >= 1<<48 {
		panic(oob{})
	}
	eR = *(*int64)(unsafe.Add(a, uint64(ah)))
	if eR == 0 {
		goto U
	}
	eS = eR
	a8 = 1
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn5874(m, l0, eS)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(ah+base.I64_extend_i32_s(a8)<<3) >= m.MaxMem || !guarded && uint64(ah+base.I64_extend_i32_s(a8)<<3)|(m.MemSize.Load()-uint64(ah+base.I64_extend_i32_s(a8)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	eT = *(*int64)(unsafe.Add(a, uint64(ah+base.I64_extend_i32_s(a8)<<3)))
	if eT != 0 {
		eS = eT
		a8 = a8 + 1
		goto dA
	}
U:
	gi = dm
	goto c0
c9:
	et = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+40)) = et
	*(*int64)(unsafe.Add(a, uint64(c)+32)) = 654952
	Q = c + 32
	gb = 0
	if Q == et {
		a6 = gb
		goto k
	}
	eu = *(*int64)(unsafe.Add(a, uint64(Q)))
	if eu == 0 {
		a6 = gb
		goto k
	}
	ev = eu
	aD = -1
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	di = Fn5873(m, l0, 0, ev)
	a = m.M
	b = m.StepsLeft
	if di != 0 {
		goto dC
	}
	if guarded && uint64(Q+base.I64_extend_i32_s(aD+2)<<3) >= m.MaxMem || !guarded && uint64(Q+base.I64_extend_i32_s(aD+2)<<3)|(m.MemSize.Load()-uint64(Q+base.I64_extend_i32_s(aD+2)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	ex = *(*int64)(unsafe.Add(a, uint64(Q+base.I64_extend_i32_s(aD+2)<<3)))
	if ex != 0 {
		ev = ex
		aD = aD + 1
		goto dB
	}
	a6 = 0
k:
	if a6 != 0 {
		dm = a6
		goto S
	}
	goto da
dC:
	if aD < 0 {
		a6 = di
		goto k
	}
	aQ = base.I64_extend_i32_u(aD) << 3
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(Q+aQ) >= m.MaxMem || !guarded && uint64(Q+aQ)|(m.MemSize.Load()-uint64(Q+aQ+8)) >= 1<<48 {
		panic(oob{})
	}
	hL = *(*int64)(unsafe.Add(a, uint64(Q+aQ)))
	m.StepsLeft = b - 1
	Fn5874(m, l0, hL)
	a = m.M
	b = m.StepsLeft
	ew = aQ - 8
	if ew != -8 {
		aQ = ew
		goto dD
	}
	a6 = di
	goto k
db:
	hM = *(*int64)(unsafe.Add(a, uint64(l0)))
	ck = hM
	goto dc
dd:
	bv = 12053264
	goto de
df:
	dj = -14
	goto dw
dg:
	eB = 0
	m.StepsLeft = b - 1
	Fn427(m, 345386, 26, eB, eB)
	a = m.M
	b = m.StepsLeft
	cH = -22
	goto v
dh:
	m.StepsLeft = b - 1
	Fn5788(m, j)
	a = m.M
	b = m.StepsLeft
	goto di
dj:
	m.StepsLeft = b - 1
	Fn227(m, 12053252)
	a = m.M
	b = m.StepsLeft
	goto dk
dl:
	bw = j
	goto dm
dn:
	gc = 0
	gd = 0
	goto do
dq:
	bx = 48
	hP = *(*int64)(unsafe.Add(a, uint64(j+bx)))
	if guarded && uint64(D+bx) >= m.MaxMem || !guarded && uint64(D+bx)|(m.MemSize.Load()-uint64(D+bx+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(D+bx))) = hP
	goto dr
ds:
	m.StepsLeft = b - 1
	Fn5791(m, D)
	a = m.M
	b = m.StepsLeft
	eE = base.I64_extend_i32_s(ge)
	goto dt
du:
	m.StepsLeft = b - 1
	Fn5863(m, at, ck)
	a = m.M
	b = m.StepsLeft
	goto dv
dx:
	eF = 655000
	if l0 == 0 {
		goto dE
	}
	by = l0 + 48
dF:
	if guarded && uint64(by) >= m.MaxMem || !guarded && uint64(by)|(m.MemSize.Load()-uint64(by+8)) >= 1<<48 {
		panic(oob{})
	}
	au = *(*int64)(unsafe.Add(a, uint64(by)))
	if au == 0 {
		goto dG
	}
	if base.B2i32(au != 0)&1 == 0 {
		goto dH
	}
	m.StepsLeft = b - 1
	Fn1532(m, 12053252)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(e+72) >= m.MaxMem || !guarded && uint64(e+72)|(m.MemSize.Load()-uint64(e+72+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, uint64(e+72)))
	ki = base.B2i32(k == 0)
	if ki == 0 {
		goto dI
	}
dJ:
	hQ = 0
	kj = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[16]), 65535, base.Ui32(int32(1))))
	kk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[6]))))
	if kk != 0 {
		goto dK
	}
dL:
	if k == 0 {
		cI = -2
		goto w
	}
	if guarded && uint64(k+8) >= m.MaxMem || !guarded && uint64(k+8)|(m.MemSize.Load()-uint64(k+8+8)) >= 1<<48 {
		panic(oob{})
	}
	eH = *(*int64)(unsafe.Add(a, uint64(k+8)))
	if eH == 0 {
		goto dM
	}
	bz = eH
dN:
	if guarded && uint64(bz+80) >= m.MaxMem || !guarded && uint64(bz+80)|(m.MemSize.Load()-uint64(bz+80+8)) >= 1<<48 {
		panic(oob{})
	}
	hR = *(*int64)(unsafe.Add(a, uint64(bz+80)))
	eI = hR + 136
	m.StepsLeft = b - 1
	Fn1508(m, eI)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(k+112)|(m.MemSize.Load()-uint64(k+112+8)) >= 1<<48 {
		panic(oob{})
	}
	ag = *(*int64)(unsafe.Add(a, uint64(k+112)))
	if ag == 0 {
		goto dO
	}
	if guarded && uint64(ag+4) >= m.MaxMem || !guarded && uint64(ag+4)|(m.MemSize.Load()-uint64(ag+4+4)) >= 1<<48 {
		panic(oob{})
	}
	kl = *(*int32)(unsafe.Add(a, uint64(ag+4)))
	if guarded && uint64(ag) >= m.MaxMem || !guarded && uint64(ag)|(m.MemSize.Load()-uint64(ag+4)) >= 1<<48 {
		panic(oob{})
	}
	km = *(*int32)(unsafe.Add(a, uint64(ag)))
	gf = kl
	gg = km
dP:
	m.StepsLeft = b - 1
	Fn1517(m, eI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	E = Fn5794(m, au, eF, 41471, gg, gf, 4)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		cm = -12
		goto dQ
	}
	if guarded && uint64(au+60) >= m.MaxMem || !guarded && uint64(au+60)|(m.MemSize.Load()-uint64(au+60+1)) >= 1<<48 {
		panic(oob{})
	}
	kn = int32(*(*uint8)(unsafe.Add(a, uint64(au+60))))
	if kn&32 != 0 {
		goto dR
	}
dS:
	if guarded && uint64(E - -64) >= m.MaxMem || !guarded && uint64(E - -64)|(m.MemSize.Load()-uint64(E - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(E - -64))) = k
	m.StepsLeft = b - 1
	Fn5788(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	gh = Fn5796(m, E)
	a = m.M
	b = m.StepsLeft
	if gh != 0 {
		goto dT
	}
	eJ = E
dU:
	cm = eJ
dQ:
	m.StepsLeft = b - 1
	Fn5791(m, k)
	a = m.M
	b = m.StepsLeft
	if uint64(cm) < 18446744073709547521 {
		cI = 0
		goto w
	}
	if cm == -17 {
		goto dV
	}
dW:
	cI = base.I32_wrap_i64(cm)
w:
	dk = cI
dX:
	if dk == 0 {
		goto dY
	}
	eK = *(*int64)(unsafe.Add(a, uint64(e+96)))
	eL = *(*int64)(unsafe.Add(a, uint64(l0+80)))
	if eL == 0 {
		goto dZ
	}
	eM = eL
d0:
	if eK+24 == 0 {
		goto d1
	}
	bB = eK + 72
d2:
	if guarded && uint64(bB) >= m.MaxMem || !guarded && uint64(bB)|(m.MemSize.Load()-uint64(bB+8)) >= 1<<48 {
		panic(oob{})
	}
	hV = *(*int64)(unsafe.Add(a, uint64(bB)))
	m.StepsLeft = b - 1
	Fn5814(m, hV, eM, 0)
	a = m.M
	b = m.StepsLeft
	dl = dk
	goto dy
dE:
	by = 12053264
	goto dF
dG:
	dk = -14
	goto dX
dH:
	eG = 0
	m.StepsLeft = b - 1
	Fn427(m, 345386, 26, eG, eG)
	a = m.M
	b = m.StepsLeft
	cI = -22
	goto w
dI:
	m.StepsLeft = b - 1
	Fn5788(m, k)
	a = m.M
	b = m.StepsLeft
	goto dJ
dK:
	m.StepsLeft = b - 1
	Fn227(m, 12053252)
	a = m.M
	b = m.StepsLeft
	goto dL
dM:
	bz = k
	goto dN
dO:
	gf = 0
	gg = 0
	goto dP
dR:
	bA = 48
	hS = *(*int64)(unsafe.Add(a, uint64(k+bA)))
	if guarded && uint64(E+bA) >= m.MaxMem || !guarded && uint64(E+bA)|(m.MemSize.Load()-uint64(E+bA+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(E+bA))) = hS
	goto dS
dT:
	m.StepsLeft = b - 1
	Fn5791(m, E)
	a = m.M
	b = m.StepsLeft
	eJ = base.I64_extend_i32_s(gh)
	goto dU
dV:
	m.StepsLeft = b - 1
	Fn5863(m, au, eF)
	a = m.M
	b = m.StepsLeft
	goto dW
dY:
	hT = *(*int64)(unsafe.Add(a, uint64(l0+72)))
	m.StepsLeft = b - 1
	Fn16274(m, hT+104, e+152)
	a = m.M
	b = m.StepsLeft
	b2 = 0
	goto t
dZ:
	hU = *(*int64)(unsafe.Add(a, uint64(l0)))
	eM = hU
	goto d0
d1:
	bB = 12053264
	goto d2
cM:
	kp = *(*int32)(unsafe.Add(a, uint64(l0+360)))
	if 1048576 <= uint32(kp) {
		goto d3
	}
d4:
	e4 = *(*int64)(unsafe.Add(a, uint64(l0+96)))
	if e4 == 0 {
		goto x
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[26]) {
		panic(oob{})
	}
	e5 = *(*int64)(unsafe.Add(a, _consts[27]))
	if e5 == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn1532(m, e5+16)
	a = m.M
	b = m.StepsLeft
	R = *(*int64)(unsafe.Add(a, _consts[27]))
	if guarded && uint64(R) >= m.MaxMem || !guarded && uint64(R)|(m.MemSize.Load()-uint64(R+8)) >= 1<<48 {
		panic(oob{})
	}
	ii = *(*int64)(unsafe.Add(a, uint64(R)))
	if R == ii {
		cq = R
		aT = 0
		goto y
	}
	bG = R
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(bG) >= m.MaxMem || !guarded && uint64(bG)|(m.MemSize.Load()-uint64(bG+8)) >= 1<<48 {
		panic(oob{})
	}
	aw = *(*int64)(unsafe.Add(a, uint64(bG)))
	if R == aw {
		cq = R
		aT = 0
		goto y
	}
	if guarded && uint64(aw+248) >= m.MaxMem || !guarded && uint64(aw+248)|(m.MemSize.Load()-uint64(aw+248+8)) >= 1<<48 {
		panic(oob{})
	}
	ij = *(*int64)(unsafe.Add(a, uint64(aw+248)))
	if ij != e4 {
		bG = aw
		goto d5
	}
	e6 = 0
	e7 = aw - 32
	if e7 == e6 {
		cq = R
		aT = e6
		goto y
	}
	m.StepsLeft = b - 1
	ik = Fn16291(m, aw-8)
	a = m.M
	b = m.StepsLeft
	il = *(*int64)(unsafe.Add(a, _consts[27]))
	cq = il
	aT = e7
y:
	bH = cq + 16
	im = 0
	if guarded && uint64(bH) >= m.MaxMem || !guarded && uint64(bH)|(m.MemSize.Load()-uint64(bH+2)) >= 1<<48 {
		panic(oob{})
	}
	kC = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(bH)), 65535, base.Ui32(int32(1))))
	kD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[6]))))
	if kD != 0 {
		goto d6
	}
d7:
	if aT == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	kE = Fn968(m, aT+232, base.I64_extend_i32_u(int32(0)), l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn16290(m, aT+24)
	a = m.M
	b = m.StepsLeft
x:
	m.StepsLeft = b - 1
	kF = Fn16304(m, l0, 0, 0)
	a = m.M
	b = m.StepsLeft
	e8 = l0 + 352
	e9 = *(*int64)(unsafe.Add(a, uint64(e8)))
	if e9 == 0 {
		goto z
	}
	bI = e9 + 16
	if guarded && uint64(bI) >= m.MaxMem || !guarded && uint64(bI)|(m.MemSize.Load()-uint64(bI+8)) >= 1<<48 {
		panic(oob{})
	}
	in = *(*int64)(unsafe.Add(a, uint64(bI)))
	if in != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint64(bI))) = l0
	if !guarded && m.MemSize.Load() < uint64(_consts[18]) {
		panic(oob{})
	}
	kG = *(*int32)(unsafe.Add(a, _consts[19]))
	if kG != 0 {
		goto d8
	}
z:
	cs = l0 + 144
	fj = 0
	iw = m.G1
	ix = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(cs))), base.Ui64(fj), base.Ui64(iw)))
	if ix != fj {
		goto d9
	}
ea:
	iy = 0
	if !guarded && uint64(l0+448)|(m.MemSize.Load()-uint64(l0+448+8)) >= 1<<48 {
		panic(oob{})
	}
	iz = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(l0+448))), base.Ui64(int64(1))))
	fk = m.G1
	iA = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(cs))), base.Ui64(fk), base.Ui64(iy)))
	if iA != fk {
		goto eb
	}
ec:
	m.StepsLeft = b - 1
	Fn10112(m, l0)
	a = m.M
	b = m.StepsLeft
	iB = *(*int64)(unsafe.Add(a, uint64(e8)))
	if iB == 0 {
		goto c
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[28]) {
		panic(oob{})
	}
	kI = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if kI&1 == 0 {
		goto c
	}
	iC = *(*int64)(unsafe.Add(a, uint64(l0+448)))
	if iC&2 != 0 {
		goto c
	}
	gs = *(*int32)(unsafe.Add(a, _consts[19]))
	if gs == 0 {
		goto c
	}
	if gs == 384 {
		goto c
	}
	iD = 12070968
	fl = 0
	iE = m.G1
	if !guarded && m.MemSize.Load() < uint64(_consts[30]) {
		panic(oob{})
	}
	iF = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[31])), base.Ui64(fl), base.Ui64(iE)))
	if iF != fl {
		goto ed
	}
ee:
	cU = l0 + 184
	fm = *(*int64)(unsafe.Add(a, uint64(cU)))
	if fm != cU {
		goto ef
	}
eg:
	iG = 12070968
	iH = 0
	fo = m.G1
	iI = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[31])), base.Ui64(fo), base.Ui64(iH)))
	if iI != fo {
		goto eh
	}
c:
	if V != 0 {
		goto ei
	}
ej:
	gu = 0
	fp = *(*int64)(unsafe.Add(a, uint64(l0+392)))
	cV = 0
	if fp == cV {
		aE = cV
		goto V
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[13]) {
		panic(oob{})
	}
	fq = *(*int64)(unsafe.Add(a, _consts[14]))
	if fq == 0 {
		aE = cV
		goto V
	}
	m.StepsLeft = b - 1
	Fn1532(m, fq+16)
	a = m.M
	b = m.StepsLeft
	S = *(*int64)(unsafe.Add(a, _consts[14]))
	if guarded && uint64(S) >= m.MaxMem || !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+8)) >= 1<<48 {
		panic(oob{})
	}
	iL = *(*int64)(unsafe.Add(a, uint64(S)))
	if S == iL {
		ct = S
		cu = 0
		goto A
	}
	bS = S
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(bS) >= m.MaxMem || !guarded && uint64(bS)|(m.MemSize.Load()-uint64(bS+8)) >= 1<<48 {
		panic(oob{})
	}
	ax = *(*int64)(unsafe.Add(a, uint64(bS)))
	if S == ax {
		ct = S
		cu = 0
		goto A
	}
	if guarded && uint64(ax+360) >= m.MaxMem || !guarded && uint64(ax+360)|(m.MemSize.Load()-uint64(ax+360+8)) >= 1<<48 {
		panic(oob{})
	}
	iM = *(*int64)(unsafe.Add(a, uint64(ax+360)))
	if iM != fp {
		bS = ax
		goto ek
	}
	fr = 0
	fs = ax - 32
	if fs == fr {
		ct = S
		cu = fr
		goto A
	}
	m.StepsLeft = b - 1
	iN = Fn16291(m, ax-8)
	a = m.M
	b = m.StepsLeft
	iO = *(*int64)(unsafe.Add(a, _consts[14]))
	ct = iO
	cu = fs
A:
	bT = ct + 16
	iP = 0
	if guarded && uint64(bT) >= m.MaxMem || !guarded && uint64(bT)|(m.MemSize.Load()-uint64(bT+2)) >= 1<<48 {
		panic(oob{})
	}
	kJ = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(bT)), 65535, base.Ui32(int32(1))))
	kK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[6]))))
	if kK != 0 {
		goto el
	}
em:
	aE = cu
V:
	if aE == 0 {
		cA = l0
		cB = d
		cL = gu
		goto m
	}
	aF = aE + 120
	ft = 0
	iQ = m.G1
	if guarded && uint64(aF) >= m.MaxMem || !guarded && uint64(aF)|(m.MemSize.Load()-uint64(aF+8)) >= 1<<48 {
		panic(oob{})
	}
	iR = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(aF))), base.Ui64(ft), base.Ui64(iQ)))
	if iR != ft {
		goto en
	}
eo:
	iS = *(*int64)(unsafe.Add(a, uint64(l0+72)))
	m.StepsLeft = b - 1
	Fn16274(m, iS+136, aE+152)
	a = m.M
	b = m.StepsLeft
	aX = aE + 104
	if guarded && uint64(aX) >= m.MaxMem || !guarded && uint64(aX)|(m.MemSize.Load()-uint64(aX+8)) >= 1<<48 {
		panic(oob{})
	}
	fu = *(*int64)(unsafe.Add(a, uint64(aX)))
	if fu != aX {
		goto ep
	}
eq:
	iT = 0
	fx = m.G1
	iU = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(aF))), base.Ui64(fx), base.Ui64(iT)))
	if iU != fx {
		goto er
	}
es:
	m.StepsLeft = b - 1
	Fn16290(m, aE+24)
	a = m.M
	b = m.StepsLeft
	cA = l0
	cB = d
	cL = gu
	goto m
B:
	*(*int64)(unsafe.Add(a, uint64(l0+104))) = 0
	m.StepsLeft = b - 1
	Fn10113(m, l0)
	a = m.M
	b = m.StepsLeft
	gv = dq
	goto cN
et:
	kM = *(*int32)(unsafe.Add(a, uint64(l0+360)))
	if uint32(kM) < 1048576 {
		dq = cK
		goto B
	}
	iV = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if !guarded && m.MemSize.Load() < uint64(_consts[32]) {
		panic(oob{})
	}
	iW = *(*int64)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	Fn5814(m, iV, iW, 0)
	a = m.M
	b = m.StepsLeft
	dq = cK
	goto B
d3:
	hW = 654632
	hX = m.G0
	F = hX - 32
	m.G0 = F
	if l0 == 0 {
		goto eu
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[34]) {
		panic(oob{})
	}
	dn = int32(*(*uint16)(unsafe.Add(a, _consts[32])))
	if dn&146 == 0 {
		do = dn
		goto W
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[35]) {
		panic(oob{})
	}
	hY = *(*int64)(unsafe.Add(a, _consts[36]))
	if hY != 0 {
		do = dn
		goto W
	}
	hZ = *(*int64)(unsafe.Add(a, _consts[33]))
	if guarded && uint64(F) >= m.MaxMem || !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(F)+16)) = hZ
	m.StepsLeft = b - 1
	Fn427(m, 652592, 3128, 652955, F+16)
	a = m.M
	b = m.StepsLeft
	kq = int32(*(*uint16)(unsafe.Add(a, _consts[32])))
	do = kq
W:
	if do&292 == 0 {
		goto X
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[36]) {
		panic(oob{})
	}
	h0 = *(*int64)(unsafe.Add(a, _consts[37]))
	if h0 != 0 {
		goto X
	}
	h1 = *(*int64)(unsafe.Add(a, _consts[33]))
	if guarded && uint64(F) >= m.MaxMem || !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(F))) = h1
	m.StepsLeft = b - 1
	Fn427(m, 652592, 3131, 653003, F)
	a = m.M
	b = m.StepsLeft
X:
	m.StepsLeft = b - 1
	kr = Fn5843(m, l0, hW)
	a = m.M
	b = m.StepsLeft
	dp = kr
ev:
	m.G0 = F + 32
	if dp != 0 {
		dq = dp
		goto B
	}
	h2 = m.G0
	x = h2 - 32
	m.G0 = x
	h3 = *(*int64)(unsafe.Add(a, uint64(l0+392)))
	if h3 == 507712 {
		goto ew
	}
	bC = 12070936
ex:
	if guarded && uint64(bC) >= m.MaxMem || !guarded && uint64(bC)|(m.MemSize.Load()-uint64(bC+8)) >= 1<<48 {
		panic(oob{})
	}
	cQ = *(*int64)(unsafe.Add(a, uint64(bC)))
	if cQ == 0 {
		goto ey
	}
	eU = 0
	if guarded && uint64(x) >= m.MaxMem || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+31)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(x)+23)) = eU
	*(*int64)(unsafe.Add(a, uint64(x)+16)) = eU
	gj = *(*int32)(unsafe.Add(a, uint64(l0+360)))
	*(*int32)(unsafe.Add(a, uint64(x))) = int32(uint32(gj) >> 20)
	*(*int32)(unsafe.Add(a, uint64(x)+4)) = gj & 1048575
	cR = 16
	h4 = m.G0
	aS = h4 - cR
	m.G0 = aS
	if guarded && uint64(aS) >= m.MaxMem || !guarded && uint64(aS)|(m.MemSize.Load()-uint64(aS+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aS)+8)) = x
	m.StepsLeft = b - 1
	ks = Fn16426(m, x+cR, 2147483647, 654671, x)
	a = m.M
	b = m.StepsLeft
	m.G0 = aS + cR
	cS = x + 16
	if cQ == 0 {
		goto ez
	}
	bD = cQ + 48
eA:
	if guarded && uint64(bD) >= m.MaxMem || !guarded && uint64(bD)|(m.MemSize.Load()-uint64(bD+8)) >= 1<<48 {
		panic(oob{})
	}
	av = *(*int64)(unsafe.Add(a, uint64(bD)))
	if av == 0 {
		goto eB
	}
	eV = 0
	if base.B2i32(av != eV)&base.B2i32(cS != eV) == 0 {
		goto eC
	}
	m.StepsLeft = b - 1
	Fn1532(m, 12053252)
	a = m.M
	b = m.StepsLeft
	l = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	kt = base.B2i32(l == 0)
	if kt == 0 {
		goto eD
	}
eE:
	h5 = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[15]) {
		panic(oob{})
	}
	ku = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[16]), 65535, base.Ui32(int32(1))))
	kv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[6]))))
	if kv != 0 {
		goto eF
	}
eG:
	if l == 0 {
		cJ = -2
		goto C
	}
	if guarded && uint64(l+8) >= m.MaxMem || !guarded && uint64(l+8)|(m.MemSize.Load()-uint64(l+8+8)) >= 1<<48 {
		panic(oob{})
	}
	eX = *(*int64)(unsafe.Add(a, uint64(l+8)))
	if eX == 0 {
		goto eH
	}
	bE = eX
eI:
	if guarded && uint64(bE+80) >= m.MaxMem || !guarded && uint64(bE+80)|(m.MemSize.Load()-uint64(bE+80+8)) >= 1<<48 {
		panic(oob{})
	}
	h6 = *(*int64)(unsafe.Add(a, uint64(bE+80)))
	eY = h6 + 136
	m.StepsLeft = b - 1
	Fn1508(m, eY)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(l+112)|(m.MemSize.Load()-uint64(l+112+8)) >= 1<<48 {
		panic(oob{})
	}
	ai = *(*int64)(unsafe.Add(a, uint64(l+112)))
	if ai == 0 {
		goto eJ
	}
	if guarded && uint64(ai+4) >= m.MaxMem || !guarded && uint64(ai+4)|(m.MemSize.Load()-uint64(ai+4+4)) >= 1<<48 {
		panic(oob{})
	}
	kw = *(*int32)(unsafe.Add(a, uint64(ai+4)))
	if guarded && uint64(ai) >= m.MaxMem || !guarded && uint64(ai)|(m.MemSize.Load()-uint64(ai+4)) >= 1<<48 {
		panic(oob{})
	}
	kx = *(*int32)(unsafe.Add(a, uint64(ai)))
	gk = kw
	gl = kx
eK:
	m.StepsLeft = b - 1
	Fn1517(m, eY)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	G = Fn5794(m, av, cS, 41471, gl, gk, 4)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		cp = -12
		goto eL
	}
	if guarded && uint64(av+60) >= m.MaxMem || !guarded && uint64(av+60)|(m.MemSize.Load()-uint64(av+60+1)) >= 1<<48 {
		panic(oob{})
	}
	ky = int32(*(*uint8)(unsafe.Add(a, uint64(av+60))))
	if ky&32 != 0 {
		goto eM
	}
eN:
	if guarded && uint64(G - -64) >= m.MaxMem || !guarded && uint64(G - -64)|(m.MemSize.Load()-uint64(G - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(G - -64))) = l
	m.StepsLeft = b - 1
	Fn5788(m, l)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	gm = Fn5796(m, G)
	a = m.M
	b = m.StepsLeft
	if gm != 0 {
		goto eO
	}
	eZ = G
eP:
	cp = eZ
eL:
	m.StepsLeft = b - 1
	Fn5791(m, l)
	a = m.M
	b = m.StepsLeft
	if uint64(cp) < 18446744073709547521 {
		cJ = 0
		goto C
	}
	if cp == -17 {
		goto eQ
	}
eR:
	cJ = base.I32_wrap_i64(cp)
C:
	gn = cJ
eS:
	cK = gn
eT:
	m.G0 = x + 32
	if cK != 0 {
		goto et
	}
	h8 = m.G0
	f = h8 - 96
	m.G0 = f
	e0 = 0
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+96)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f)+88)) = e0
	if !guarded && m.MemSize.Load() < uint64(_consts[38]) {
		panic(oob{})
	}
	h9 = *(*int64)(unsafe.Add(a, _consts[39]))
	if h9 == e0 {
		goto Y
	}
	base.MemoryFill64(m, f+8, int32(0), int64(80))
	m.StepsLeft = b - 1
	e1 = Fn10064(m, l0, f - -64, f+68, f+72, f+88)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(f)+56)) = e1
	if e1 == 0 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint64(f)+80)) = l0
	ia = *(*int64)(unsafe.Add(a, uint64(l0+392)))
	if ia == 507712 {
		goto eU
	}
	gp = 8192
eV:
	gq = int32(*(*uint16)(unsafe.Add(a, uint64(f)+64)))
	if gq != 0 {
		goto eW
	}
	gr = 384
eX:
	kz = gp | gr
	*(*uint16)(unsafe.Add(a, uint64(f)+64)) = uint16(kz)
	e2 = f + 8
	ib = *(*int64)(unsafe.Add(a, uint64(f)+88))
	ic = 0
	e3 = f + 16
	*(*int32)(unsafe.Add(a, uint64(e3))) = 0
	m.StepsLeft = b - 1
	Fn1382(m, f+24)
	a = m.M
	b = m.StepsLeft
	id = 12071520
	m.StepsLeft = b - 1
	Fn1532(m, id)
	a = m.M
	b = m.StepsLeft
	ie = 12071528
	if !guarded && m.MemSize.Load() < uint64(_consts[40]) {
		panic(oob{})
	}
	ig = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint64(e2))) = ig
	*(*int64)(unsafe.Add(a, _consts[41])) = e2
	kA = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[42]), 65535, base.Ui32(int32(1))))
	kB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[6]))))
	if kB != 0 {
		goto eY
	}
eZ:
	ih = *(*int64)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	Fn1059(m, ih)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1372(m, e3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3483(m, ib)
	a = m.M
	b = m.StepsLeft
Y:
	m.G0 = f + 96
	goto d4
eu:
	dp = 0
	goto ev
ew:
	bC = 12070928
	goto ex
ey:
	cK = 0
	goto eT
ez:
	bD = 12053264
	goto eA
eB:
	gn = -14
	goto eS
eC:
	eW = 0
	m.StepsLeft = b - 1
	Fn427(m, 345386, 26, eW, eW)
	a = m.M
	b = m.StepsLeft
	cJ = -22
	goto C
eD:
	m.StepsLeft = b - 1
	Fn5788(m, l)
	a = m.M
	b = m.StepsLeft
	goto eE
eF:
	m.StepsLeft = b - 1
	Fn227(m, 12053252)
	a = m.M
	b = m.StepsLeft
	goto eG
eH:
	bE = l
	goto eI
eJ:
	gk = 0
	gl = 0
	goto eK
eM:
	bF = 48
	h7 = *(*int64)(unsafe.Add(a, uint64(l+bF)))
	if guarded && uint64(G+bF) >= m.MaxMem || !guarded && uint64(G+bF)|(m.MemSize.Load()-uint64(G+bF+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(G+bF))) = h7
	goto eN
eO:
	m.StepsLeft = b - 1
	Fn5791(m, G)
	a = m.M
	b = m.StepsLeft
	eZ = base.I64_extend_i32_s(gm)
	goto eP
eQ:
	m.StepsLeft = b - 1
	Fn5863(m, av, cS)
	a = m.M
	b = m.StepsLeft
	goto eR
eU:
	gp = 24576
	goto eV
eW:
	gr = gq
	goto eX
eY:
	m.StepsLeft = b - 1
	Fn227(m, 12071520)
	a = m.M
	b = m.StepsLeft
	goto eZ
d6:
	m.StepsLeft = b - 1
	Fn227(m, bH)
	a = m.M
	b = m.StepsLeft
	goto d7
d8:
	bJ = *(*int64)(unsafe.Add(a, uint64(l0+352)))
	m.StepsLeft = b - 1
	Fn10061(m, bJ)
	a = m.M
	b = m.StepsLeft
	io = 12070944
	fa = 0
	ip = m.G1
	if !guarded && m.MemSize.Load() < uint64(_consts[43]) {
		panic(oob{})
	}
	iq = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[44])), base.Ui64(fa), base.Ui64(ip)))
	if iq != fa {
		goto e0
	}
e1:
	m.StepsLeft = b - 1
	Fn10025(m, l0)
	a = m.M
	b = m.StepsLeft
	aU = bJ + 24
	if guarded && uint64(aU) >= m.MaxMem || !guarded && uint64(aU)|(m.MemSize.Load()-uint64(aU+8)) >= 1<<48 {
		panic(oob{})
	}
	fb = *(*int64)(unsafe.Add(a, uint64(aU)))
	if fb != aU {
		goto e2
	}
e3:
	ff = 0
	m.StepsLeft = b - 1
	fg = Fn10254(m, bJ, ff)
	a = m.M
	b = m.StepsLeft
	if fg != ff {
		goto e4
	}
e5:
	it = 12070944
	iu = 0
	fi = m.G1
	iv = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[44])), base.Ui64(fi), base.Ui64(iu)))
	if iv != fi {
		goto e6
	}
e7:
	goto z
e0:
	m.StepsLeft = b - 1
	Fn1489(m, io)
	a = m.M
	b = m.StepsLeft
	goto e1
e2:
	ir = *(*int64)(unsafe.Add(a, uint64(l0+352)))
	J = fb
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(J) >= m.MaxMem || !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+8)) >= 1<<48 {
		panic(oob{})
	}
	fc = *(*int64)(unsafe.Add(a, uint64(J)))
	aV = J - 32
	if guarded && uint64(aV) >= m.MaxMem || !guarded && uint64(aV)|(m.MemSize.Load()-uint64(aV+8)) >= 1<<48 {
		panic(oob{})
	}
	is = *(*int64)(unsafe.Add(a, uint64(aV)))
	m.StepsLeft = b - 1
	kH = Fn10081(m, l0, is, aV)
	a = m.M
	b = m.StepsLeft
	if ir != bJ {
		goto Z
	}
	if kH == -11 {
		goto Z
	}
	bK = J - 24
	if guarded && uint64(bK) >= m.MaxMem || !guarded && uint64(bK)|(m.MemSize.Load()-uint64(bK+8)) >= 1<<48 {
		panic(oob{})
	}
	bL = *(*int64)(unsafe.Add(a, uint64(bK)))
	aj = 8
	bM = J - 16
	if guarded && uint64(bM) >= m.MaxMem || !guarded && uint64(bM)|(m.MemSize.Load()-uint64(bM+8)) >= 1<<48 {
		panic(oob{})
	}
	bN = *(*int64)(unsafe.Add(a, uint64(bM)))
	if guarded && uint64(bL+aj) >= m.MaxMem || !guarded && uint64(bL+aj)|(m.MemSize.Load()-uint64(bL+aj+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bL+aj))) = bN
	if guarded && uint64(bN) >= m.MaxMem || !guarded && uint64(bN)|(m.MemSize.Load()-uint64(bN+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bN))) = bL
	fd = 290
	*(*int64)(unsafe.Add(a, uint64(bM))) = fd
	fe = 256
	*(*int64)(unsafe.Add(a, uint64(bK))) = fe
	bO = *(*int64)(unsafe.Add(a, uint64(J)))
	cr = J + aj
	if !guarded && uint64(cr)|(m.MemSize.Load()-uint64(cr+8)) >= 1<<48 {
		panic(oob{})
	}
	bP = *(*int64)(unsafe.Add(a, uint64(cr)))
	if guarded && uint64(bO+aj) >= m.MaxMem || !guarded && uint64(bO+aj)|(m.MemSize.Load()-uint64(bO+aj+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bO+aj))) = bP
	if guarded && uint64(bP) >= m.MaxMem || !guarded && uint64(bP)|(m.MemSize.Load()-uint64(bP+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bP))) = bO
	*(*int64)(unsafe.Add(a, uint64(cr))) = fd
	*(*int64)(unsafe.Add(a, uint64(J))) = fe
	m.StepsLeft = b - 1
	Fn3483(m, aV)
	a = m.M
	b = m.StepsLeft
Z:
	if fc != aU {
		J = fc
		goto e8
	}
	goto e3
e4:
	cT = fg
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn10062(m, l0, cT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fh = Fn10254(m, bJ, cT)
	a = m.M
	b = m.StepsLeft
	if fh != 0 {
		cT = fh
		goto e9
	}
	goto e5
e6:
	m.StepsLeft = b - 1
	Fn1492(m, it)
	a = m.M
	b = m.StepsLeft
	goto e7
d9:
	m.StepsLeft = b - 1
	Fn1489(m, cs)
	a = m.M
	b = m.StepsLeft
	goto ea
eb:
	m.StepsLeft = b - 1
	Fn1492(m, cs)
	a = m.M
	b = m.StepsLeft
	goto ec
ed:
	m.StepsLeft = b - 1
	Fn1489(m, iD)
	a = m.M
	b = m.StepsLeft
	goto ee
ef:
	aW = fm
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = aW + 500
	if guarded && uint64(bQ) >= m.MaxMem || !guarded && uint64(bQ)|(m.MemSize.Load()-uint64(bQ+4)) >= 1<<48 {
		panic(oob{})
	}
	gt = *(*int32)(unsafe.Add(a, uint64(bQ)))
	if gt&256 == 0 {
		goto aa
	}
	if gt&-833 == 128 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint64(bQ))) = 448
aa:
	if guarded && uint64(aW) >= m.MaxMem || !guarded && uint64(aW)|(m.MemSize.Load()-uint64(aW+8)) >= 1<<48 {
		panic(oob{})
	}
	fn = *(*int64)(unsafe.Add(a, uint64(aW)))
	if fn != cU {
		aW = fn
		goto fa
	}
	goto eg
eh:
	m.StepsLeft = b - 1
	Fn1492(m, iG)
	a = m.M
	b = m.StepsLeft
	goto c
ei:
	bR = 72
	iJ = *(*int64)(unsafe.Add(a, uint64(l0+bR)))
	if guarded && uint64(V+bR) >= m.MaxMem || !guarded && uint64(V+bR)|(m.MemSize.Load()-uint64(V+bR+8)) >= 1<<48 {
		panic(oob{})
	}
	iK = *(*int64)(unsafe.Add(a, uint64(V+bR)))
	m.StepsLeft = b - 1
	Fn16274(m, iJ+40, iK)
	a = m.M
	b = m.StepsLeft
	goto ej
el:
	m.StepsLeft = b - 1
	Fn227(m, bT)
	a = m.M
	b = m.StepsLeft
	goto em
en:
	m.StepsLeft = b - 1
	Fn1489(m, aF)
	a = m.M
	b = m.StepsLeft
	goto eo
ep:
	ak = fu
fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(ak+24) >= m.MaxMem || !guarded && uint64(ak+24)|(m.MemSize.Load()-uint64(ak+24+8)) >= 1<<48 {
		panic(oob{})
	}
	fv = *(*int64)(unsafe.Add(a, uint64(ak+24)))
	if fv != 0 {
		goto fc
	}
fd:
	if guarded && uint64(ak) >= m.MaxMem || !guarded && uint64(ak)|(m.MemSize.Load()-uint64(ak+8)) >= 1<<48 {
		panic(oob{})
	}
	fw = *(*int64)(unsafe.Add(a, uint64(ak)))
	if fw != aX {
		ak = fw
		goto fb
	}
	goto eq
fc:
	m.StepsLeft = b - 1
	kL = m.T0[fv].(func(*base.Module, int64) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	goto fd
er:
	m.StepsLeft = b - 1
	Fn1492(m, aF)
	a = m.M
	b = m.StepsLeft
	goto es
cO:
	if guarded && uint64(ay) >= m.MaxMem || !guarded && uint64(ay)|(m.MemSize.Load()-uint64(ay+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ay)+8)) = 0
	*(*int64)(unsafe.Add(a, uint64(ay))) = 654488
	m.StepsLeft = b - 1
	Fn5876(m, l0, ay)
	a = m.M
	b = m.StepsLeft
	iZ = *(*int64)(unsafe.Add(a, uint64(cv)))
	m.StepsLeft = b - 1
	Fn3483(m, iZ)
	a = m.M
	b = m.StepsLeft
	goto cP
cQ:
	m.StepsLeft = b - 1
	Fn5847(m, l0, 654592)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5847(m, l0, 653984)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5847(m, l0, 654544)
	a = m.M
	b = m.StepsLeft
	goto cR
cS:
	if guarded && uint64(bU+8) >= m.MaxMem || !guarded && uint64(bU+8)|(m.MemSize.Load()-uint64(bU+8+8)) >= 1<<48 {
		panic(oob{})
	}
	i1 = *(*int64)(unsafe.Add(a, uint64(bU+8)))
	m.StepsLeft = b - 1
	Fn5876(m, l0, i1)
	a = m.M
	b = m.StepsLeft
	goto cT
cU:
	if guarded && uint64(bV+16) >= m.MaxMem || !guarded && uint64(bV+16)|(m.MemSize.Load()-uint64(bV+16+8)) >= 1<<48 {
		panic(oob{})
	}
	i2 = *(*int64)(unsafe.Add(a, uint64(bV+16)))
	m.StepsLeft = b - 1
	Fn5876(m, l0, i2)
	a = m.M
	b = m.StepsLeft
	goto cV
cm:
	if guarded && uint64(l0 - -64) >= m.MaxMem || !guarded && uint64(l0 - -64)|(m.MemSize.Load()-uint64(l0 - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	i4 = *(*int64)(unsafe.Add(a, uint64(l0 - -64)))
	if i4 == 0 {
		goto ab
	}
	i5 = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	if i5 == 508416 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn5867(m, l0, 654476)
	a = m.M
	b = m.StepsLeft
ab:
	m.StepsLeft = b - 1
	Fn5867(m, l0, 654466)
	a = m.M
	b = m.StepsLeft
	fy = *(*int64)(unsafe.Add(a, uint64(l0+80)))
	if fy == 0 {
		goto fe
	}
	fz = fy
ff:
	m.StepsLeft = b - 1
	Fn1532(m, 12053252)
	a = m.M
	b = m.StepsLeft
	fA = 0
	bW = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if bW == fA {
		cW = fA
		goto ac
	}
	if guarded && uint64(T+72) >= m.MaxMem || !guarded && uint64(T+72)|(m.MemSize.Load()-uint64(T+72+8)) >= 1<<48 {
		panic(oob{})
	}
	cw = *(*int64)(unsafe.Add(a, uint64(T+72)))
	if guarded && uint64(cw+60) >= m.MaxMem || !guarded && uint64(cw+60)|(m.MemSize.Load()-uint64(cw+60+1)) >= 1<<48 {
		panic(oob{})
	}
	kN = int32(*(*uint8)(unsafe.Add(a, uint64(cw+60))))
	if kN&32 == 0 {
		cW = 0
		goto ac
	}
	if guarded && uint64(bW+48) >= m.MaxMem || !guarded && uint64(bW+48)|(m.MemSize.Load()-uint64(bW+48+8)) >= 1<<48 {
		panic(oob{})
	}
	i7 = *(*int64)(unsafe.Add(a, uint64(bW+48)))
	cW = i7
ac:
	i8 = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[15]) {
		panic(oob{})
	}
	kO = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[16]), 65535, base.Ui32(int32(1))))
	kP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[6]))))
	if kP != 0 {
		goto fg
	}
fh:
	if guarded && uint64(T+72) >= m.MaxMem || !guarded && uint64(T+72)|(m.MemSize.Load()-uint64(T+72+8)) >= 1<<48 {
		panic(oob{})
	}
	i9 = *(*int64)(unsafe.Add(a, uint64(T+72)))
	m.StepsLeft = b - 1
	Fn5814(m, i9, fz, cW)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn16290(m, T+24)
	a = m.M
	b = m.StepsLeft
	goto cn
fe:
	i6 = *(*int64)(unsafe.Add(a, uint64(l0)))
	fz = i6
	goto ff
fg:
	m.StepsLeft = b - 1
	Fn227(m, 12053252)
	a = m.M
	b = m.StepsLeft
	goto fh
aN:
	if guarded && uint64(K+8) >= m.MaxMem || !guarded && uint64(K+8)|(m.MemSize.Load()-uint64(K+8+8)) >= 1<<48 {
		panic(oob{})
	}
	jc = *(*int64)(unsafe.Add(a, uint64(K+8)))
	if jc == 660672 {
		y = K
		goto aP
	}
	goto aO
aQ:
	jf = *(*int64)(unsafe.Add(a, uint64(l0)))
	fC = jf
	goto aR
aS:
	jj = *(*int64)(unsafe.Add(a, uint64(l0+24)))
	m.StepsLeft = b - 1
	Fn16292(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn16290(m, jj)
	a = m.M
	b = m.StepsLeft
	goto aT
aw:
	gA = 1
	goto ax
}
func Fn10062(m *base.Module, l0 int64, l1 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, B, Q, c, C, h, R, l, n, e, o, p, D, E, q, y int64
	var r, F, G, i, j, H, S, d, I, k, T, s, t, f, u, v int64
	var J, K, w, z, x, L, N, A, O, P int64
	var U, V int32
	g = l1 + 24
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	B = *(*int64)(unsafe.Add(a, uint64(g)))
	if B != g {
		if guarded && uint64(l0+352) >= m.MaxMem || !guarded && uint64(l0+352)|(m.MemSize.Load()-uint64(l0+352+8)) >= 1<<48 {
			panic(oob{})
		}
		Q = *(*int64)(unsafe.Add(a, uint64(l0+352)))
		c = B
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
				panic(oob{})
			}
			C = *(*int64)(unsafe.Add(a, uint64(c)))
			h = c - 32
			if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
				panic(oob{})
			}
			R = *(*int64)(unsafe.Add(a, uint64(h)))
			m.StepsLeft = b - 1
			U = Fn10081(m, l0, R, h)
			a = m.M
			b = m.StepsLeft
			if Q != l1 {
			} else {
				if U == -11 {
				} else {
					l = c - 24
					if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+8)) >= 1<<48 {
						panic(oob{})
					}
					n = *(*int64)(unsafe.Add(a, uint64(l)))
					e = 8
					o = c - 16
					if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+8)) >= 1<<48 {
						panic(oob{})
					}
					p = *(*int64)(unsafe.Add(a, uint64(o)))
					if guarded && uint64(n+e) >= m.MaxMem || !guarded && uint64(n+e)|(m.MemSize.Load()-uint64(n+e+8)) >= 1<<48 {
						panic(oob{})
					}
					*(*int64)(unsafe.Add(a, uint64(n+e))) = p
					if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+8)) >= 1<<48 {
						panic(oob{})
					}
					*(*int64)(unsafe.Add(a, uint64(p))) = n
					D = 290
					*(*int64)(unsafe.Add(a, uint64(o))) = D
					E = 256
					*(*int64)(unsafe.Add(a, uint64(l))) = E
					q = *(*int64)(unsafe.Add(a, uint64(c)))
					y = c + e
					if !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+8)) >= 1<<48 {
						panic(oob{})
					}
					r = *(*int64)(unsafe.Add(a, uint64(y)))
					if guarded && uint64(q+e) >= m.MaxMem || !guarded && uint64(q+e)|(m.MemSize.Load()-uint64(q+e+8)) >= 1<<48 {
						panic(oob{})
					}
					*(*int64)(unsafe.Add(a, uint64(q+e))) = r
					if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+8)) >= 1<<48 {
						panic(oob{})
					}
					*(*int64)(unsafe.Add(a, uint64(r))) = q
					*(*int64)(unsafe.Add(a, uint64(y))) = D
					*(*int64)(unsafe.Add(a, uint64(c))) = E
					m.StepsLeft = b - 1
					Fn3483(m, h)
					a = m.M
					b = m.StepsLeft
				}
			}
			if C != g {
				c = C
				continue
			}
			break
			break
		}
	} else {
	}
	F = 0
	m.StepsLeft = b - 1
	G = Fn10254(m, l1, F)
	a = m.M
	b = m.StepsLeft
	if G != F {
		i = G
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			j = i + 24
			if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
				panic(oob{})
			}
			H = *(*int64)(unsafe.Add(a, uint64(j)))
			if H != j {
				if guarded && uint64(l0+352) >= m.MaxMem || !guarded && uint64(l0+352)|(m.MemSize.Load()-uint64(l0+352+8)) >= 1<<48 {
					panic(oob{})
				}
				S = *(*int64)(unsafe.Add(a, uint64(l0+352)))
				d = H
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
						panic(oob{})
					}
					I = *(*int64)(unsafe.Add(a, uint64(d)))
					k = d - 32
					if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+8)) >= 1<<48 {
						panic(oob{})
					}
					T = *(*int64)(unsafe.Add(a, uint64(k)))
					m.StepsLeft = b - 1
					V = Fn10081(m, l0, T, k)
					a = m.M
					b = m.StepsLeft
					if S != i {
					} else {
						if V == -11 {
						} else {
							s = d - 24
							if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+8)) >= 1<<48 {
								panic(oob{})
							}
							t = *(*int64)(unsafe.Add(a, uint64(s)))
							f = 8
							u = d - 16
							if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+8)) >= 1<<48 {
								panic(oob{})
							}
							v = *(*int64)(unsafe.Add(a, uint64(u)))
							if guarded && uint64(t+f) >= m.MaxMem || !guarded && uint64(t+f)|(m.MemSize.Load()-uint64(t+f+8)) >= 1<<48 {
								panic(oob{})
							}
							*(*int64)(unsafe.Add(a, uint64(t+f))) = v
							if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+8)) >= 1<<48 {
								panic(oob{})
							}
							*(*int64)(unsafe.Add(a, uint64(v))) = t
							J = 290
							*(*int64)(unsafe.Add(a, uint64(u))) = J
							K = 256
							*(*int64)(unsafe.Add(a, uint64(s))) = K
							w = *(*int64)(unsafe.Add(a, uint64(d)))
							z = d + f
							if !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+8)) >= 1<<48 {
								panic(oob{})
							}
							x = *(*int64)(unsafe.Add(a, uint64(z)))
							if guarded && uint64(w+f) >= m.MaxMem || !guarded && uint64(w+f)|(m.MemSize.Load()-uint64(w+f+8)) >= 1<<48 {
								panic(oob{})
							}
							*(*int64)(unsafe.Add(a, uint64(w+f))) = x
							if guarded && uint64(x) >= m.MaxMem || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+8)) >= 1<<48 {
								panic(oob{})
							}
							*(*int64)(unsafe.Add(a, uint64(x))) = w
							*(*int64)(unsafe.Add(a, uint64(z))) = J
							*(*int64)(unsafe.Add(a, uint64(d))) = K
							m.StepsLeft = b - 1
							Fn3483(m, k)
							a = m.M
							b = m.StepsLeft
						}
					}
					if I != j {
						d = I
						continue
					}
					break
					break
				}
			} else {
			}
			L = 0
			m.StepsLeft = b - 1
			N = Fn10254(m, i, L)
			a = m.M
			b = m.StepsLeft
			if N != L {
				A = N
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					m.StepsLeft = b - 1
					Fn10062(m, l0, A)
					a = m.M
					b = m.StepsLeft
					m.StepsLeft = b - 1
					O = Fn10254(m, i, A)
					a = m.M
					b = m.StepsLeft
					if O != 0 {
						A = O
						continue
					}
					break
					break
				}
			} else {
			}
			m.StepsLeft = b - 1
			P = Fn10254(m, l1, i)
			a = m.M
			b = m.StepsLeft
			if P != 0 {
				i = P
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
func Fn10081(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cw, Q, g, cx, a7, a8, x, R, a9, ba, cy, bb, cz, cA, S, cB int64
	var bc, cC, cD, bd, cE, be, G, cF, cG, bf, cH, cI, cJ, cK, bg, r int64
	var j, cL, y, cM, T, U, bh, bi, o, cN, z, cO, V, c, cP, t int64
	var cQ, k, H, aF, bj, bk, bl, cR, bm, cS, cT, cU, u, W, aw, bn int64
	var bo, X, bp, I, bq, p, br, bs, aG, Y, f, cV, J, ax, e, ay int64
	var bt, az, bu, cW, d, K, cX, A, cY, Z, aa, bv, cZ, B, c0, ab int64
	var ac, bw, bx, by, ad, c1, bz, bA, c2, bB, bC, bD, ae, c3, bE, af int64
	var bF, c4, bG, L, c5, N, c6, aH, aI, bH, aJ, aK, aL, c7, aM, aN int64
	var bI, bJ, ag, bK, ah, aO, c8, v, bL, aP, c9, bM, O, F, ai, bN int64
	var aj, ak, al, da, am, db, bO, aQ, bP, an, bQ, bR, aR, bS, q, dc int64
	var bT, w, dd, de, bU, df, C, bV, dg, bW, ao, dh, di, bX, s, dj int64
	var h, dk, D, dl, ap, bY, l, dm, i, dn, E, do, aq, ar, bZ, b0 int64
	var dp, aA, dq, b1, dr, ds, dt, b2, as, du, aS, b3, b4, dv, aT, b5 int32
	var b6, dw, b7, dx, at, dy, b8, dz, b9, P, dA, au, aB, ca, aC, cb int32
	var aU, cc, cd, aV, ce, cf, aW, cg, aX, av, ch, aY, ci, dB, cj, dC int32
	var dD, dE, dF, aZ, dG, a0, ck, cl, dH, a1, cm, cn, dI, dJ, dK, a2 int32
	var co, dL, dM, cp, a3, cq, dN, dO, dP, dQ, dR, dS, dT, aD, a4, dU int32
	var a5, cr, cs, dV, ct, dW, a6, cu, cv, dX, aE, n int32
	_, _, _, _, _ = c7, c9, db, dK, dR
	cw = m.G0
	Q = 48
	g = cw - Q
	m.G0 = g
	if guarded && uint64(l2+Q) >= m.MaxMem || !guarded && uint64(l2+Q)|(m.MemSize.Load()-uint64(l2+Q+1)) >= 1<<48 {
		panic(oob{})
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint64(l2+Q))))
	if dp&2 != 0 {
		n = 0
		goto a
	}
	if guarded && uint64(l1+56) >= m.MaxMem || !guarded && uint64(l1+56)|(m.MemSize.Load()-uint64(l1+56+8)) >= 1<<48 {
		panic(oob{})
	}
	cx = *(*int64)(unsafe.Add(a, uint64(l1+56)))
	if cx&8 == 0 {
		goto g
	}
	if l1 == 0 {
		goto g
	}
	if 18446744073709547520 < uint64(l1) {
		goto g
	}
	aA = -22
	if guarded && uint64(l0+352) >= m.MaxMem || !guarded && uint64(l0+352)|(m.MemSize.Load()-uint64(l0+352+8)) >= 1<<48 {
		panic(oob{})
	}
	a7 = *(*int64)(unsafe.Add(a, uint64(l0+352)))
	if a7 == l1 {
		n = aA
		goto a
	}
	m.StepsLeft = b - 1
	a8 = Fn10250(m, a7)
	a = m.M
	b = m.StepsLeft
	if a8 == 0 {
		goto g
	}
	x = a8
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l1 == x {
		goto G
	}
	m.StepsLeft = b - 1
	ba = Fn10251(m, x)
	a = m.M
	b = m.StepsLeft
	if ba != 0 {
		x = ba
		goto F
	}
g:
	cy = 12070968
	bb = 0
	cz = m.G1
	if !guarded && m.MemSize.Load() < uint64(_consts[30]) {
		panic(oob{})
	}
	cA = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[31])), base.Ui64(bb), base.Ui64(cz)))
	if cA != bb {
		goto H
	}
I:
	S = l2 + 24
	if guarded && uint64(S) >= m.MaxMem || !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+8)) >= 1<<48 {
		panic(oob{})
	}
	cB = *(*int64)(unsafe.Add(a, uint64(S)))
	m.StepsLeft = b - 1
	dq = Fn10082(m, cB, l1)
	a = m.M
	b = m.StepsLeft
	if dq == 0 {
		goto J
	}
	bc = l2 + 48
	b1 = int32(*(*uint8)(unsafe.Add(a, uint64(bc))))
	if b1&1 == 0 {
		dr = b1 | 1
		*(*uint8)(unsafe.Add(a, uint64(bc))) = uint8(dr)
		cC = *(*int64)(unsafe.Add(a, uint64(l2+24)))
		if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+8)) >= 1<<48 {
			panic(oob{})
		}
		cD = *(*int64)(unsafe.Add(a, uint64(l2)))
		if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+48)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(g)+40)) = cD
		*(*int64)(unsafe.Add(a, uint64(g)+32)) = cC
		bd = g + 32
		cE = m.G0
		be = 16
		G = cE - be
		m.G0 = G
		if guarded && uint64(G) >= m.MaxMem || !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+16)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(G)+8)) = bd
		m.StepsLeft = b - 1
		Fn1592(m, 653334, bd)
		a = m.M
		b = m.StepsLeft
		m.G0 = G + be
	}
J:
	cF = 12070968
	cG = 0
	bf = m.G1
	cH = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[31])), base.Ui64(bf), base.Ui64(cG)))
	if cH != bf {
		goto K
	}
L:
	if guarded && uint64(l0+352) >= m.MaxMem || !guarded && uint64(l0+352)|(m.MemSize.Load()-uint64(l0+352+8)) >= 1<<48 {
		panic(oob{})
	}
	cI = *(*int64)(unsafe.Add(a, uint64(l0+352)))
	cJ = *(*int64)(unsafe.Add(a, uint64(S)))
	if cI == cJ {
		goto M
	}
	as = 384
N:
	cK = *(*int64)(unsafe.Add(a, uint64(l1+56)))
	if cK&2 != 0 {
		goto O
	}
	if guarded && uint64(l1+16) >= m.MaxMem || !guarded && uint64(l1+16)|(m.MemSize.Load()-uint64(l1+16+8)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(a, uint64(l1+16)))
	if o == 0 {
		goto h
	}
	cN = m.G0
	z = cN - 16
	m.G0 = z
	if o == 0 {
		goto n
	}
	if guarded && uint64(o+60) >= m.MaxMem || !guarded && uint64(o+60)|(m.MemSize.Load()-uint64(o+60+1)) >= 1<<48 {
		panic(oob{})
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint64(o+60))))
	if dv&1 == 0 {
		goto P
	}
Q:
	V = o + 56
	if guarded && uint64(V) >= m.MaxMem || !guarded && uint64(V)|(m.MemSize.Load()-uint64(V+4)) >= 1<<48 {
		panic(oob{})
	}
	aT = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(V))), base.Ui32(int32(1))))
	if aT == 0 {
		goto R
	}
	b5 = 1
	if 0 <= aT+b5|aT {
		goto n
	}
	b6 = b5
S:
	m.StepsLeft = b - 1
	Fn8760(m, V, b6)
	a = m.M
	b = m.StepsLeft
n:
	m.G0 = z + 16
	if o == 0 {
		goto h
	}
	c = o
i:
	if guarded && uint64(c+216) >= m.MaxMem || !guarded && uint64(c+216)|(m.MemSize.Load()-uint64(c+216+4)) >= 1<<48 {
		panic(oob{})
	}
	dw = *(*int32)(unsafe.Add(a, uint64(c+216)))
	if dw == 0 {
		goto T
	}
U:
	b7 = 0
	if l0 == c {
		aD = b7
		goto j
	}
	t = 0
	cQ = m.G0
	k = cQ - 32
	m.G0 = k
	if c == l0 {
		C = t
		goto c
	}
	if l0 == 0 {
		C = t
		goto c
	}
	if c == 0 {
		C = t
		goto c
	}
	H = base.I64_extend_i32_u(as)
	if H&4294966336 != 0 {
		C = t
		goto c
	}
	aF = 0
	dx = base.B2i32(H&1 == aF)
	if base.B2i32(dx == 0)&base.B2i32(H&946 != aF) != 0 {
		C = t
		goto c
	}
	bj = 0
	if base.B2i32(H&32 != bj)&base.B2i32(H&18 != bj) != 0 {
		C = t
		goto c
	}
	if H&1 == aF {
		goto V
	}
	at = as
W:
	bk = base.I64_extend_i32_u(at)
	bl = bk & 128
	if base.B2i32(at&-833 != 128)&base.B2i32(bl != 0) != 0 {
		C = t
		goto c
	}
	cR = 12070968
	bm = 0
	cS = m.G1
	cT = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[31])), base.Ui64(bm), base.Ui64(cS)))
	if cT != bm {
		goto X
	}
Y:
	if guarded && uint64(c+60) >= m.MaxMem || !guarded && uint64(c+60)|(m.MemSize.Load()-uint64(c+60+1)) >= 1<<48 {
		panic(oob{})
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint64(c+60))))
	if dy&2 == 0 {
		w = t
		goto b
	}
	if bl == 0 {
		goto Z
	}
	if guarded && uint64(l0+216) >= m.MaxMem || !guarded && uint64(l0+216)|(m.MemSize.Load()-uint64(l0+216+4)) >= 1<<48 {
		panic(oob{})
	}
	dA = *(*int32)(unsafe.Add(a, uint64(l0+216)))
	if 1 < uint32(dA) {
		w = t
		goto b
	}
aa:
	if bk&16 == 0 {
		goto ab
	}
	au = at & -3
ac:
	aG = c + 184
	Y = aG
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(Y) >= m.MaxMem || !guarded && uint64(Y)|(m.MemSize.Load()-uint64(Y+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(a, uint64(Y)))
	if f == aG {
		goto ae
	}
	if guarded && uint64(f+16) >= m.MaxMem || !guarded && uint64(f+16)|(m.MemSize.Load()-uint64(f+16+8)) >= 1<<48 {
		panic(oob{})
	}
	cV = *(*int64)(unsafe.Add(a, uint64(f+16)))
	if cV != l0 {
		Y = f
		goto ad
	}
	if !guarded && uint64(f+500)|(m.MemSize.Load()-uint64(f+500+4)) >= 1<<48 {
		panic(oob{})
	}
	aB = *(*int32)(unsafe.Add(a, uint64(f+500)))
	if au&256 != 0 {
		aC = aB
		goto o
	}
	if aB&256 == 0 {
		aC = aB
		goto o
	}
	ca = aB & -257
	*(*int32)(unsafe.Add(a, uint64(f+500))) = ca
	aC = ca
o:
	J = base.I64_extend_i32_u(au)
	if J&4 == 0 {
		goto k
	}
	if aC&4 == 0 {
		goto af
	}
ag:
	if J&8 == 0 {
		goto k
	}
	cb = 1
	ax = f + 504
	if !guarded && uint64(ax)|(m.MemSize.Load()-uint64(ax+4)) >= 1<<48 {
		panic(oob{})
	}
	aU = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(ax))), base.Ui32(cb)))
	if aU == 0 {
		goto ah
	}
	if 0 <= aU+1|aU {
		goto k
	}
	cc = cb
ai:
	m.StepsLeft = b - 1
	Fn8760(m, ax, cc)
	a = m.M
	b = m.StepsLeft
k:
	e = f - 8
	if base.I32_wrap_i64(J&1) != 0 {
		goto aj
	}
	if J&16 != 0 {
		goto ak
	}
	cg = *(*int32)(unsafe.Add(a, uint64(f+500)))
	if J&2 != 0 {
		av = cg
		goto p
	}
	aX = cg & -19
al:
	*(*int32)(unsafe.Add(a, uint64(f+500))) = aX
	av = aX
p:
	if av&64 == 0 {
		goto am
	}
	aZ = av
an:
	if J&128 != 0 {
		w = e
		goto b
	}
	if aZ&128 == 0 {
		w = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint64(f+500))) = aZ & -129
	aO = e
q:
	c8 = m.G0
	v = c8 - 16
	m.G0 = v
	if guarded && uint64(l0+60) >= m.MaxMem || !guarded && uint64(l0+60)|(m.MemSize.Load()-uint64(l0+60+1)) >= 1<<48 {
		panic(oob{})
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint64(l0+60))))
	if dQ&2 == 0 {
		goto l
	}
	bL = *(*int64)(unsafe.Add(a, _consts[45]))
	if bL == 0 {
		goto l
	}
	aP = 16
	m.StepsLeft = b - 1
	Fn1532(m, bL+aP)
	a = m.M
	b = m.StepsLeft
	c9 = 12070904
	bM = *(*int64)(unsafe.Add(a, _consts[45]))
	O = 8
	F = l0 + O
	if guarded && uint64(F) >= m.MaxMem || !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+8)) >= 1<<48 {
		panic(oob{})
	}
	ai = *(*int64)(unsafe.Add(a, uint64(F)))
	bN = l0 + aP
	aj = *(*int64)(unsafe.Add(a, uint64(bN)))
	if guarded && uint64(ai+O) >= m.MaxMem || !guarded && uint64(ai+O)|(m.MemSize.Load()-uint64(ai+O+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ai+O))) = aj
	if guarded && uint64(aj) >= m.MaxMem || !guarded && uint64(aj)|(m.MemSize.Load()-uint64(aj+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aj))) = ai
	ak = bM + O
	if guarded && uint64(ak) >= m.MaxMem || !guarded && uint64(ak)|(m.MemSize.Load()-uint64(ak+8)) >= 1<<48 {
		panic(oob{})
	}
	al = *(*int64)(unsafe.Add(a, uint64(ak)))
	*(*int64)(unsafe.Add(a, uint64(ak))) = F
	*(*int64)(unsafe.Add(a, uint64(bN))) = al
	*(*int64)(unsafe.Add(a, uint64(F))) = bM
	if guarded && uint64(al) >= m.MaxMem || !guarded && uint64(al)|(m.MemSize.Load()-uint64(al+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(al))) = F
	da = *(*int64)(unsafe.Add(a, _consts[45]))
	am = da + aP
	db = 0
	if guarded && uint64(am) >= m.MaxMem || !guarded && uint64(am)|(m.MemSize.Load()-uint64(am+2)) >= 1<<48 {
		panic(oob{})
	}
	dR = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(am)), 65535, base.Ui32(int32(1))))
	dS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[6]))))
	if dS != 0 {
		goto ao
	}
l:
	if l0 == 0 {
		goto r
	}
	bO = *(*int64)(unsafe.Add(a, uint64(l0+72)))
	if bO == 0 {
		goto r
	}
	aQ = 0
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(v)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint64(v))) = aQ
	m.StepsLeft = b - 1
	Fn9471(m, bO, v)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bP = Fn16279(m, v)
	a = m.M
	b = m.StepsLeft
	if bP == aQ {
		goto s
	}
	an = bP
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(an+160) >= m.MaxMem || !guarded && uint64(an+160)|(m.MemSize.Load()-uint64(an+160+8)) >= 1<<48 {
		panic(oob{})
	}
	bQ = *(*int64)(unsafe.Add(a, uint64(an+160)))
	if bQ == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn10026(m, bQ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bR = Fn16279(m, v)
	a = m.M
	b = m.StepsLeft
	if bR != 0 {
		an = bR
		goto ap
	}
s:
	m.StepsLeft = b - 1
	Fn16278(m, v)
	a = m.M
	b = m.StepsLeft
r:
	aR = l0 + 184
	bS = *(*int64)(unsafe.Add(a, uint64(aR)))
	if bS != aR {
		goto aq
	}
ar:
	m.G0 = v + 16
	w = aO
b:
	dd = 12070968
	de = 0
	bU = m.G1
	df = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[31])), base.Ui64(bU), base.Ui64(de)))
	if df != bU {
		goto as
	}
at:
	C = w
c:
	m.G0 = k + 32
	if C != 0 {
		aD = b7
		goto j
	}
	if guarded && uint64(c+80) >= m.MaxMem || !guarded && uint64(c+80)|(m.MemSize.Load()-uint64(c+80+8)) >= 1<<48 {
		panic(oob{})
	}
	bV = *(*int64)(unsafe.Add(a, uint64(c+80)))
	if bV == 0 {
		goto au
	}
	bW = bV
av:
	ao = 16
	dh = *(*int64)(unsafe.Add(a, uint64(l2+24)))
	if guarded && uint64(g+ao) >= m.MaxMem || !guarded && uint64(g+ao)|(m.MemSize.Load()-uint64(g+ao+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+ao))) = dh
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g)+8)) = bW
	*(*int32)(unsafe.Add(a, uint64(g))) = as
	di = m.G0
	bX = 32
	s = di - bX
	m.G0 = s
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(s)+16)) = 653270
	*(*int64)(unsafe.Add(a, uint64(s)+8)) = g
	if !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(s)+24)) = s + 8
	m.StepsLeft = b - 1
	Fn10074(m, 653222, l0, s+ao)
	a = m.M
	b = m.StepsLeft
	m.G0 = s + bX
	aD = -22
j:
	m.StepsLeft = b - 1
	Fn16290(m, c)
	a = m.M
	b = m.StepsLeft
	n = aD
a:
	m.G0 = g + 48
	m.StepsLeft = b
	return n
G:
	if guarded && uint64(x+8) >= m.MaxMem || !guarded && uint64(x+8)|(m.MemSize.Load()-uint64(x+8+8)) >= 1<<48 {
		panic(oob{})
	}
	R = *(*int64)(unsafe.Add(a, uint64(x+8)))
	if R == 0 {
		n = aA
		goto a
	}
	if guarded && uint64(R+8) >= m.MaxMem || !guarded && uint64(R+8)|(m.MemSize.Load()-uint64(R+8+8)) >= 1<<48 {
		panic(oob{})
	}
	a9 = *(*int64)(unsafe.Add(a, uint64(R+8)))
	if a9 == 0 {
		n = aA
		goto a
	}
	m.StepsLeft = b - 1
	m.T0[a9].(func(*base.Module, int64))(m, x)
	a = m.M
	b = m.StepsLeft
	n = aA
	goto a
H:
	m.StepsLeft = b - 1
	Fn1489(m, cy)
	a = m.M
	b = m.StepsLeft
	goto I
K:
	m.StepsLeft = b - 1
	Fn1492(m, cF)
	a = m.M
	b = m.StepsLeft
	goto L
M:
	ds = *(*int32)(unsafe.Add(a, _consts[19]))
	dt = int32(*(*uint8)(unsafe.Add(a, uint64(l2+48))))
	if dt&1 != 0 {
		goto aw
	}
	b2 = ds
ax:
	as = b2
	goto N
aw:
	b2 = 896
	goto ax
h:
	dj = *(*int64)(unsafe.Add(a, uint64(l1+56)))
	if dj&4 != 0 {
		goto ay
	}
az:
	ct = -11
	m.StepsLeft = b - 1
	bY = Fn10250(m, l1)
	a = m.M
	b = m.StepsLeft
	if bY == 0 {
		n = ct
		goto a
	}
	l = bY
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(l+56) >= m.MaxMem || !guarded && uint64(l+56)|(m.MemSize.Load()-uint64(l+56+8)) >= 1<<48 {
		panic(oob{})
	}
	dm = *(*int64)(unsafe.Add(a, uint64(l+56)))
	if dm&4 == 0 {
		goto t
	}
	if guarded && uint64(l+16) >= m.MaxMem || !guarded && uint64(l+16)|(m.MemSize.Load()-uint64(l+16+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(a, uint64(l+16)))
	if i == 0 {
		goto u
	}
	dn = m.G0
	E = dn - 16
	m.G0 = E
	if i == 0 {
		goto v
	}
	if guarded && uint64(i+60) >= m.MaxMem || !guarded && uint64(i+60)|(m.MemSize.Load()-uint64(i+60+1)) >= 1<<48 {
		panic(oob{})
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint64(i+60))))
	if dW&1 == 0 {
		goto aB
	}
aC:
	aq = i + 56
	if guarded && uint64(aq) >= m.MaxMem || !guarded && uint64(aq)|(m.MemSize.Load()-uint64(aq+4)) >= 1<<48 {
		panic(oob{})
	}
	a6 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(aq))), base.Ui32(int32(1))))
	if a6 == 0 {
		goto aD
	}
	cu = 1
	if 0 <= a6+cu|a6 {
		goto v
	}
	cv = cu
aE:
	m.StepsLeft = b - 1
	Fn8760(m, aq, cv)
	a = m.M
	b = m.StepsLeft
v:
	m.G0 = E + 16
	if i == 0 {
		goto u
	}
	if guarded && uint64(i+216) >= m.MaxMem || !guarded && uint64(i+216)|(m.MemSize.Load()-uint64(i+216+4)) >= 1<<48 {
		panic(oob{})
	}
	dX = *(*int32)(unsafe.Add(a, uint64(i+216)))
	m.StepsLeft = b - 1
	Fn16290(m, i)
	a = m.M
	b = m.StepsLeft
	if dX != 0 {
		goto t
	}
u:
	aE = -22
	if 18446744073709547520 < uint64(l) {
		n = aE
		goto a
	}
	if guarded && uint64(l+8) >= m.MaxMem || !guarded && uint64(l+8)|(m.MemSize.Load()-uint64(l+8+8)) >= 1<<48 {
		panic(oob{})
	}
	ar = *(*int64)(unsafe.Add(a, uint64(l+8)))
	if ar == 0 {
		n = aE
		goto a
	}
	if guarded && uint64(ar+8) >= m.MaxMem || !guarded && uint64(ar+8)|(m.MemSize.Load()-uint64(ar+8+8)) >= 1<<48 {
		panic(oob{})
	}
	bZ = *(*int64)(unsafe.Add(a, uint64(ar+8)))
	if bZ == 0 {
		n = aE
		goto a
	}
	m.StepsLeft = b - 1
	m.T0[bZ].(func(*base.Module, int64))(m, l)
	a = m.M
	b = m.StepsLeft
	n = aE
	goto a
O:
	m.StepsLeft = b - 1
	bg = Fn10250(m, l1)
	a = m.M
	b = m.StepsLeft
	if bg == 0 {
		goto h
	}
	r = bg
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(r+16) >= m.MaxMem || !guarded && uint64(r+16)|(m.MemSize.Load()-uint64(r+16+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(a, uint64(r+16)))
	if j == 0 {
		goto w
	}
	cL = m.G0
	y = cL - 16
	m.G0 = y
	if j == 0 {
		goto x
	}
	if guarded && uint64(j+60) >= m.MaxMem || !guarded && uint64(j+60)|(m.MemSize.Load()-uint64(j+60+1)) >= 1<<48 {
		panic(oob{})
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint64(j+60))))
	if du&1 == 0 {
		goto aG
	}
aH:
	T = j + 56
	if guarded && uint64(T) >= m.MaxMem || !guarded && uint64(T)|(m.MemSize.Load()-uint64(T+4)) >= 1<<48 {
		panic(oob{})
	}
	aS = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(T))), base.Ui32(int32(1))))
	if aS == 0 {
		goto aI
	}
	b3 = 1
	if 0 <= aS+b3|aS {
		goto x
	}
	b4 = b3
aJ:
	m.StepsLeft = b - 1
	Fn8760(m, T, b4)
	a = m.M
	b = m.StepsLeft
x:
	m.G0 = y + 16
	if j == 0 {
		goto w
	}
	if 18446744073709547520 < uint64(r) {
		c = j
		goto i
	}
	if guarded && uint64(r+8) >= m.MaxMem || !guarded && uint64(r+8)|(m.MemSize.Load()-uint64(r+8+8)) >= 1<<48 {
		panic(oob{})
	}
	U = *(*int64)(unsafe.Add(a, uint64(r+8)))
	if U == 0 {
		c = j
		goto i
	}
	if guarded && uint64(U+8) >= m.MaxMem || !guarded && uint64(U+8)|(m.MemSize.Load()-uint64(U+8+8)) >= 1<<48 {
		panic(oob{})
	}
	bh = *(*int64)(unsafe.Add(a, uint64(U+8)))
	if bh == 0 {
		c = j
		goto i
	}
	m.StepsLeft = b - 1
	m.T0[bh].(func(*base.Module, int64))(m, r)
	a = m.M
	b = m.StepsLeft
	c = j
	goto i
w:
	m.StepsLeft = b - 1
	bi = Fn10251(m, r)
	a = m.M
	b = m.StepsLeft
	if bi != 0 {
		r = bi
		goto aF
	}
	goto h
aG:
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	cM = *(*int64)(unsafe.Add(a, uint64(j)))
	if guarded && uint64(y) >= m.MaxMem || !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(y)+8)) = j
	*(*int64)(unsafe.Add(a, uint64(y))) = cM
	m.StepsLeft = b - 1
	Fn427(m, 1027239, 642, 1027253, y)
	a = m.M
	b = m.StepsLeft
	goto aH
aI:
	b4 = 2
	goto aJ
P:
	if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+8)) >= 1<<48 {
		panic(oob{})
	}
	cO = *(*int64)(unsafe.Add(a, uint64(o)))
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(z)+8)) = o
	*(*int64)(unsafe.Add(a, uint64(z))) = cO
	m.StepsLeft = b - 1
	Fn427(m, 1027239, 642, 1027253, z)
	a = m.M
	b = m.StepsLeft
	goto Q
R:
	b6 = 2
	goto S
T:
	cP = *(*int64)(unsafe.Add(a, uint64(l1+56)))
	if cP&4 != 0 {
		aD = -22
		goto j
	}
	goto U
V:
	at = as | 64
	goto W
X:
	m.StepsLeft = b - 1
	Fn1489(m, cR)
	a = m.M
	b = m.StepsLeft
	goto Y
Z:
	cU = m.G0
	u = cU - 16
	m.G0 = u
	if l0 == c {
		goto aK
	}
	W = c
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(W - -64) >= m.MaxMem || !guarded && uint64(W - -64)|(m.MemSize.Load()-uint64(W - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	aw = *(*int64)(unsafe.Add(a, uint64(W - -64)))
	if aw != l0 {
		goto aM
	}
aN:
	if aw != 0 {
		goto aO
	}
	if l0 == 0 {
		goto m
	}
	if guarded && uint64(l0+72) >= m.MaxMem || !guarded && uint64(l0+72)|(m.MemSize.Load()-uint64(l0+72+8)) >= 1<<48 {
		panic(oob{})
	}
	bn = *(*int64)(unsafe.Add(a, uint64(l0+72)))
	if bn == 0 {
		goto m
	}
	bo = 0
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(u)+8)) = bo
	*(*int64)(unsafe.Add(a, uint64(u))) = bo
	m.StepsLeft = b - 1
	Fn9471(m, bn, u)
	a = m.M
	b = m.StepsLeft
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	X = Fn16279(m, u)
	a = m.M
	b = m.StepsLeft
	if X == 0 {
		goto y
	}
	if guarded && uint64(X+160) >= m.MaxMem || !guarded && uint64(X+160)|(m.MemSize.Load()-uint64(X+160+8)) >= 1<<48 {
		panic(oob{})
	}
	bp = *(*int64)(unsafe.Add(a, uint64(X+160)))
	if bp == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	b8 = Fn10028(m, bp, c)
	a = m.M
	b = m.StepsLeft
	if b8 == 0 {
		goto aP
	}
	m.StepsLeft = b - 1
	Fn16278(m, u)
	a = m.M
	b = m.StepsLeft
	P = b8
f:
	m.G0 = u + 16
	if P == 0 {
		goto aa
	}
	w = t
	goto b
aK:
	P = 1
	goto f
aM:
	if aw != 0 {
		W = aw
		goto aL
	}
	goto aN
aO:
	P = 1
	goto f
m:
	I = l0 + 184
	if guarded && uint64(I) >= m.MaxMem || !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+8)) >= 1<<48 {
		panic(oob{})
	}
	bq = *(*int64)(unsafe.Add(a, uint64(I)))
	if bq != I {
		goto aQ
	}
aR:
	P = 0
	goto f
y:
	m.StepsLeft = b - 1
	Fn16278(m, u)
	a = m.M
	b = m.StepsLeft
	goto m
aQ:
	p = bq
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(p+500) >= m.MaxMem || !guarded && uint64(p+500)|(m.MemSize.Load()-uint64(p+500+4)) >= 1<<48 {
		panic(oob{})
	}
	dz = *(*int32)(unsafe.Add(a, uint64(p+500)))
	if dz&-833 != 128 {
		goto aT
	}
aU:
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+8)) >= 1<<48 {
		panic(oob{})
	}
	bs = *(*int64)(unsafe.Add(a, uint64(p)))
	if bs != I {
		p = bs
		goto aS
	}
	goto aR
aT:
	if guarded && uint64(p+16) >= m.MaxMem || !guarded && uint64(p+16)|(m.MemSize.Load()-uint64(p+16+8)) >= 1<<48 {
		panic(oob{})
	}
	br = *(*int64)(unsafe.Add(a, uint64(p+16)))
	if c == br {
		goto aV
	}
	m.StepsLeft = b - 1
	b9 = Fn10028(m, br, c)
	a = m.M
	b = m.StepsLeft
	if b9 != 0 {
		P = b9
		goto f
	}
	goto aU
aV:
	P = 1
	goto f
ab:
	au = at
	goto ac
ae:
	cW = *(*int64)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	d = Fn3508(m, cW, 3520, 560)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		w = t
		goto b
	}
	K = d + 512
	if guarded && uint64(K) >= m.MaxMem || !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(K))) = 1
	cX = m.G0
	A = cX - 16
	m.G0 = A
	if c == 0 {
		goto z
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint64(c+60))))
	if dG&1 == 0 {
		goto aW
	}
aX:
	Z = c + 56
	if guarded && uint64(Z) >= m.MaxMem || !guarded && uint64(Z)|(m.MemSize.Load()-uint64(Z+4)) >= 1<<48 {
		panic(oob{})
	}
	a0 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(Z))), base.Ui32(int32(1))))
	if a0 == 0 {
		goto aY
	}
	ck = 1
	if 0 <= a0+ck|a0 {
		goto z
	}
	cl = ck
aZ:
	m.StepsLeft = b - 1
	Fn8760(m, Z, cl)
	a = m.M
	b = m.StepsLeft
z:
	m.G0 = A + 16
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d))) = c
	aa = d + 8
	*(*int64)(unsafe.Add(a, uint64(aa))) = aa
	bv = 16
	*(*int64)(unsafe.Add(a, uint64(d+bv))) = aa
	cZ = m.G0
	B = cZ - bv
	m.G0 = B
	if l0 == 0 {
		goto A
	}
	if guarded && uint64(l0+60) >= m.MaxMem || !guarded && uint64(l0+60)|(m.MemSize.Load()-uint64(l0+60+1)) >= 1<<48 {
		panic(oob{})
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint64(l0+60))))
	if dH&1 == 0 {
		goto a0
	}
a1:
	ab = l0 + 56
	if guarded && uint64(ab) >= m.MaxMem || !guarded && uint64(ab)|(m.MemSize.Load()-uint64(ab+4)) >= 1<<48 {
		panic(oob{})
	}
	a1 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(ab))), base.Ui32(int32(1))))
	if a1 == 0 {
		goto a2
	}
	cm = 1
	if 0 <= a1+cm|a1 {
		goto A
	}
	cn = cm
a3:
	m.StepsLeft = b - 1
	Fn8760(m, ab, cn)
	a = m.M
	b = m.StepsLeft
A:
	m.G0 = B + 16
	ac = d + 32
	*(*int64)(unsafe.Add(a, uint64(ac))) = ac
	*(*int64)(unsafe.Add(a, uint64(d+40))) = ac
	*(*int64)(unsafe.Add(a, uint64(d+24))) = l0
	*(*int32)(unsafe.Add(a, uint64(d+508))) = au
	*(*int64)(unsafe.Add(a, uint64(d+440))) = 652672
	if !guarded && uint64(d+516)|(m.MemSize.Load()-uint64(d+516+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+516))) = 1
	bw = d + 276
	dI = int32(*(*uint16)(unsafe.Add(a, uint64(bw))))
	dJ = dI | 128
	*(*uint16)(unsafe.Add(a, uint64(bw))) = uint16(dJ)
	bx = *(*int64)(unsafe.Add(a, uint64(c+96)))
	if bx != 0 {
		ad = bx
		goto B
	}
	if !guarded && uint64(c+392)|(m.MemSize.Load()-uint64(c+392+8)) >= 1<<48 {
		panic(oob{})
	}
	by = *(*int64)(unsafe.Add(a, uint64(c+392)))
	if by != 0 {
		ad = by
		goto B
	}
	bz = 653912
a4:
	bA = *(*int64)(unsafe.Add(a, uint64(c+80)))
	if bA == 0 {
		goto a5
	}
	bB = bA
a6:
	if guarded && uint64(l0+96) >= m.MaxMem || !guarded && uint64(l0+96)|(m.MemSize.Load()-uint64(l0+96+8)) >= 1<<48 {
		panic(oob{})
	}
	bC = *(*int64)(unsafe.Add(a, uint64(l0+96)))
	if bC != 0 {
		ae = bC
		goto C
	}
	if !guarded && uint64(l0+392)|(m.MemSize.Load()-uint64(l0+392+8)) >= 1<<48 {
		panic(oob{})
	}
	bD = *(*int64)(unsafe.Add(a, uint64(l0+392)))
	if bD != 0 {
		ae = bD
		goto C
	}
	bE = 653912
a7:
	af = d + 48
	if guarded && uint64(l0+80) >= m.MaxMem || !guarded && uint64(l0+80)|(m.MemSize.Load()-uint64(l0+80+8)) >= 1<<48 {
		panic(oob{})
	}
	bF = *(*int64)(unsafe.Add(a, uint64(l0+80)))
	if bF == 0 {
		goto a8
	}
	bG = bF
a9:
	if guarded && uint64(k+24) >= m.MaxMem || !guarded && uint64(k+24)|(m.MemSize.Load()-uint64(k+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(k+24))) = bG
	L = 16
	if guarded && uint64(k+L) >= m.MaxMem || !guarded && uint64(k+L)|(m.MemSize.Load()-uint64(k+L+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(k+L))) = bE
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(k)+8)) = bB
	*(*int64)(unsafe.Add(a, uint64(k))) = bz
	c5 = m.G0
	N = c5 - L
	m.G0 = N
	if guarded && uint64(N) >= m.MaxMem || !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(N)+8)) = k
	m.StepsLeft = b - 1
	dK = Fn16284(m, af, 652768, k)
	a = m.M
	b = m.StepsLeft
	m.G0 = N + L
	a2 = 0
	c6 = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint64(d+80))) = c6
	m.StepsLeft = b - 1
	Fn16285(m, af, 653056)
	a = m.M
	b = m.StepsLeft
	aH = d + 376
	*(*int64)(unsafe.Add(a, uint64(aH))) = aH
	*(*int64)(unsafe.Add(a, uint64(d+384))) = aH
	m.StepsLeft = b - 1
	Fn1487(m, d+192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint64(d+416))) = a2
	*(*int32)(unsafe.Add(a, uint64(d+184))) = a2
	aI = d + 424
	*(*int64)(unsafe.Add(a, uint64(aI))) = aI
	*(*int64)(unsafe.Add(a, uint64(d+432))) = aI
	bH = d + 276
	co = int32(*(*uint16)(unsafe.Add(a, uint64(bH))))
	if co&256 == a2 {
		goto ba
	}
bb:
	aJ = d + 232
	*(*int64)(unsafe.Add(a, uint64(aJ))) = aJ
	*(*int64)(unsafe.Add(a, uint64(d+240))) = aJ
	aK = d + 216
	*(*int64)(unsafe.Add(a, uint64(aK))) = aK
	*(*int64)(unsafe.Add(a, uint64(d+224))) = aK
	*(*int32)(unsafe.Add(a, uint64(d+264))) = 0
	aL = d + 248
	*(*int64)(unsafe.Add(a, uint64(aL))) = aL
	*(*int64)(unsafe.Add(a, uint64(d+256))) = aL
	c7 = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(d+496))), base.Ui64(int64(64))))
	m.StepsLeft = b - 1
	dM = Fn10032(m, af)
	a = m.M
	b = m.StepsLeft
	if dM != 0 {
		goto bc
	}
	aN = base.I64_extend_i32_u(au)
	bI = 12
	if aN&bI != bI {
		goto D
	}
	cp = 1
	a3 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(K))), base.Ui32(cp)))
	if a3 == 0 {
		goto bd
	}
	if 0 <= a3+1|a3 {
		goto D
	}
	cq = cp
be:
	m.StepsLeft = b - 1
	Fn8760(m, K, cq)
	a = m.M
	b = m.StepsLeft
D:
	if base.I32_wrap_i64(aN&1) != 0 {
		goto bf
	}
	dN = *(*int32)(unsafe.Add(a, uint64(c+216)))
	switch dN - 1 {
	case 0:
		goto bg
	case 1:
		goto bh
	case 2:
		goto bi
	default:
	}
	*(*int32)(unsafe.Add(a, uint64(d+504))) = 0
d:
	*(*int64)(unsafe.Add(a, uint64(d+8))) = aG
	bJ = c + 192
	ag = *(*int64)(unsafe.Add(a, uint64(bJ)))
	*(*int64)(unsafe.Add(a, uint64(d+16))) = ag
	if guarded && uint64(ag) >= m.MaxMem || !guarded && uint64(ag)|(m.MemSize.Load()-uint64(ag+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ag))) = aa
	*(*int64)(unsafe.Add(a, uint64(bJ))) = aa
	*(*int64)(unsafe.Add(a, uint64(d+32))) = l0 + 168
	bK = l0 + 176
	ah = *(*int64)(unsafe.Add(a, uint64(bK)))
	*(*int64)(unsafe.Add(a, uint64(d+40))) = ah
	if guarded && uint64(ah) >= m.MaxMem || !guarded && uint64(ah)|(m.MemSize.Load()-uint64(ah+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ah))) = ac
	*(*int64)(unsafe.Add(a, uint64(bK))) = ac
	if aN&128 != 0 {
		w = d
		goto b
	}
	aO = d
	goto q
af:
	*(*int32)(unsafe.Add(a, uint64(f+500))) = aC | 4
	goto ag
ah:
	cc = 2
	goto ai
aj:
	cd = 1
	ay = f + 508
	if !guarded && uint64(ay)|(m.MemSize.Load()-uint64(ay+4)) >= 1<<48 {
		panic(oob{})
	}
	aV = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(ay))), base.Ui32(cd)))
	if aV == 0 {
		goto bj
	}
	if 0 <= aV+1|aV {
		goto bk
	}
	ce = cd
bl:
	m.StepsLeft = b - 1
	Fn8760(m, ay, ce)
	a = m.M
	b = m.StepsLeft
bk:
	bt = f + 500
	cf = *(*int32)(unsafe.Add(a, uint64(bt)))
	*(*int32)(unsafe.Add(a, uint64(bt))) = cf | 1
	if cf&129 == 128 {
		aO = e
		goto q
	}
	w = e
	goto b
bj:
	ce = 2
	goto bl
ak:
	aW = *(*int32)(unsafe.Add(a, uint64(f+500)))
	if aW&2 == 0 {
		av = aW
		goto p
	}
	aX = aW&-19 | 16
	goto al
am:
	ch = 1
	az = f + 508
	if !guarded && uint64(az)|(m.MemSize.Load()-uint64(az+4)) >= 1<<48 {
		panic(oob{})
	}
	aY = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(az))), base.Ui32(ch)))
	if aY == 0 {
		goto bm
	}
	if 0 <= aY+1|aY {
		cj = av
		goto bn
	}
	ci = ch
bo:
	m.StepsLeft = b - 1
	Fn8760(m, az, ci)
	a = m.M
	b = m.StepsLeft
	dB = *(*int32)(unsafe.Add(a, uint64(f+500)))
	cj = dB
bn:
	bu = f + 500
	*(*int32)(unsafe.Add(a, uint64(bu))) = cj | 64
	dC = *(*int32)(unsafe.Add(a, uint64(c+216)))
	switch dC - 1 {
	case 0:
		goto bp
	case 1:
		goto bq
	case 2:
		goto br
	default:
	}
	if guarded && uint64(e+504) >= m.MaxMem || !guarded && uint64(e+504)|(m.MemSize.Load()-uint64(e+504+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e+504))) = 0
e:
	dF = *(*int32)(unsafe.Add(a, uint64(bu)))
	aZ = dF
	goto an
bm:
	ci = 2
	goto bo
br:
	if guarded && uint64(e+504) >= m.MaxMem || !guarded && uint64(e+504)|(m.MemSize.Load()-uint64(e+504+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e+504))) = 4
	goto e
bq:
	if guarded && uint64(l0+216) >= m.MaxMem || !guarded && uint64(l0+216)|(m.MemSize.Load()-uint64(l0+216+4)) >= 1<<48 {
		panic(oob{})
	}
	dE = *(*int32)(unsafe.Add(a, uint64(l0+216)))
	switch dE - 1 {
	case 0:
		goto bs
	case 1:
		goto bt
	default:
	}
	if guarded && uint64(e+504) >= m.MaxMem || !guarded && uint64(e+504)|(m.MemSize.Load()-uint64(e+504+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e+504))) = 1
	goto e
bp:
	if guarded && uint64(l0+216) >= m.MaxMem || !guarded && uint64(l0+216)|(m.MemSize.Load()-uint64(l0+216+4)) >= 1<<48 {
		panic(oob{})
	}
	dD = *(*int32)(unsafe.Add(a, uint64(l0+216)))
	if dD != 1 {
		if guarded && uint64(e+504) >= m.MaxMem || !guarded && uint64(e+504)|(m.MemSize.Load()-uint64(e+504+4)) >= 1<<48 {
			panic(oob{})
		}
		*(*int32)(unsafe.Add(a, uint64(e+504))) = 0
		goto e
	}
	if guarded && uint64(e+504) >= m.MaxMem || !guarded && uint64(e+504)|(m.MemSize.Load()-uint64(e+504+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e+504))) = 2
	goto e
bt:
	if guarded && uint64(e+504) >= m.MaxMem || !guarded && uint64(e+504)|(m.MemSize.Load()-uint64(e+504+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e+504))) = 3
	goto e
bs:
	if guarded && uint64(e+504) >= m.MaxMem || !guarded && uint64(e+504)|(m.MemSize.Load()-uint64(e+504+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e+504))) = 2
	goto e
aW:
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	cY = *(*int64)(unsafe.Add(a, uint64(c)))
	if guarded && uint64(A) >= m.MaxMem || !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(A)+8)) = c
	*(*int64)(unsafe.Add(a, uint64(A))) = cY
	m.StepsLeft = b - 1
	Fn427(m, 1027239, 642, 1027253, A)
	a = m.M
	b = m.StepsLeft
	goto aX
aY:
	cl = 2
	goto aZ
a0:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	c0 = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(B) >= m.MaxMem || !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(B)+8)) = l0
	*(*int64)(unsafe.Add(a, uint64(B))) = c0
	m.StepsLeft = b - 1
	Fn427(m, 1027239, 642, 1027253, B)
	a = m.M
	b = m.StepsLeft
	goto a1
a2:
	cn = 2
	goto a3
B:
	if guarded && uint64(ad) >= m.MaxMem || !guarded && uint64(ad)|(m.MemSize.Load()-uint64(ad+8)) >= 1<<48 {
		panic(oob{})
	}
	c1 = *(*int64)(unsafe.Add(a, uint64(ad)))
	bz = c1
	goto a4
a5:
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	c2 = *(*int64)(unsafe.Add(a, uint64(c)))
	bB = c2
	goto a6
C:
	if guarded && uint64(ae) >= m.MaxMem || !guarded && uint64(ae)|(m.MemSize.Load()-uint64(ae+8)) >= 1<<48 {
		panic(oob{})
	}
	c3 = *(*int64)(unsafe.Add(a, uint64(ae)))
	bE = c3
	goto a7
a8:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	c4 = *(*int64)(unsafe.Add(a, uint64(l0)))
	bG = c4
	goto a9
ba:
	*(*int64)(unsafe.Add(a, uint64(d+312))) = 0
	*(*int32)(unsafe.Add(a, uint64(d+284))) = 0
	dL = co | 256
	*(*uint16)(unsafe.Add(a, uint64(bH))) = uint16(dL)
	goto bb
bc:
	aM = 0
	if af == aM {
		w = aM
		goto b
	}
	m.StepsLeft = b - 1
	Fn16290(m, af)
	a = m.M
	b = m.StepsLeft
	w = aM
	goto b
bd:
	cq = 2
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint64(d+504))) = -1
	goto d
bi:
	*(*int32)(unsafe.Add(a, uint64(d+504))) = 4
	goto d
bh:
	dP = *(*int32)(unsafe.Add(a, uint64(l0+216)))
	switch dP - 1 {
	case 0:
		goto bu
	case 1:
		goto bv
	default:
	}
	*(*int32)(unsafe.Add(a, uint64(d+504))) = 1
	goto d
bg:
	dO = *(*int32)(unsafe.Add(a, uint64(l0+216)))
	if dO != 1 {
		*(*int32)(unsafe.Add(a, uint64(d+504))) = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint64(d+504))) = 2
	goto d
bv:
	*(*int32)(unsafe.Add(a, uint64(d+504))) = 3
	goto d
bu:
	*(*int32)(unsafe.Add(a, uint64(d+504))) = 2
	goto d
ao:
	m.StepsLeft = b - 1
	Fn227(m, am)
	a = m.M
	b = m.StepsLeft
	goto l
aq:
	q = bS
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(q+500) >= m.MaxMem || !guarded && uint64(q+500)|(m.MemSize.Load()-uint64(q+500+4)) >= 1<<48 {
		panic(oob{})
	}
	dT = *(*int32)(unsafe.Add(a, uint64(q+500)))
	if dT&-833 != 128 {
		goto bx
	}
by:
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+8)) >= 1<<48 {
		panic(oob{})
	}
	bT = *(*int64)(unsafe.Add(a, uint64(q)))
	if bT != aR {
		q = bT
		goto bw
	}
	goto ar
bx:
	if guarded && uint64(q+16) >= m.MaxMem || !guarded && uint64(q+16)|(m.MemSize.Load()-uint64(q+16+8)) >= 1<<48 {
		panic(oob{})
	}
	dc = *(*int64)(unsafe.Add(a, uint64(q+16)))
	m.StepsLeft = b - 1
	Fn10026(m, dc)
	a = m.M
	b = m.StepsLeft
	goto by
as:
	m.StepsLeft = b - 1
	Fn1492(m, dd)
	a = m.M
	b = m.StepsLeft
	goto at
au:
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	dg = *(*int64)(unsafe.Add(a, uint64(c)))
	bW = dg
	goto av
ay:
	a4 = -22
	if guarded && uint64(l1+16) >= m.MaxMem || !guarded && uint64(l1+16)|(m.MemSize.Load()-uint64(l1+16+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(l1+16)))
	if h == 0 {
		n = a4
		goto a
	}
	dk = m.G0
	D = dk - 16
	m.G0 = D
	if h == 0 {
		goto E
	}
	if guarded && uint64(h+60) >= m.MaxMem || !guarded && uint64(h+60)|(m.MemSize.Load()-uint64(h+60+1)) >= 1<<48 {
		panic(oob{})
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint64(h+60))))
	if dU&1 == 0 {
		goto bz
	}
bA:
	ap = h + 56
	if guarded && uint64(ap) >= m.MaxMem || !guarded && uint64(ap)|(m.MemSize.Load()-uint64(ap+4)) >= 1<<48 {
		panic(oob{})
	}
	a5 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(ap))), base.Ui32(int32(1))))
	if a5 == 0 {
		goto bB
	}
	cr = 1
	if 0 <= a5+cr|a5 {
		goto E
	}
	cs = cr
bC:
	m.StepsLeft = b - 1
	Fn8760(m, ap, cs)
	a = m.M
	b = m.StepsLeft
E:
	m.G0 = D + 16
	if h == 0 {
		n = a4
		goto a
	}
	if guarded && uint64(h+216) >= m.MaxMem || !guarded && uint64(h+216)|(m.MemSize.Load()-uint64(h+216+4)) >= 1<<48 {
		panic(oob{})
	}
	dV = *(*int32)(unsafe.Add(a, uint64(h+216)))
	m.StepsLeft = b - 1
	Fn16290(m, h)
	a = m.M
	b = m.StepsLeft
	if dV == 0 {
		n = a4
		goto a
	}
	goto az
bz:
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	dl = *(*int64)(unsafe.Add(a, uint64(h)))
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(D)+8)) = h
	*(*int64)(unsafe.Add(a, uint64(D))) = dl
	m.StepsLeft = b - 1
	Fn427(m, 1027239, 642, 1027253, D)
	a = m.M
	b = m.StepsLeft
	goto bA
bB:
	cs = 2
	goto bC
bD:
	n = ct
	goto a
t:
	m.StepsLeft = b - 1
	b0 = Fn10251(m, l)
	a = m.M
	b = m.StepsLeft
	if b0 != 0 {
		l = b0
		goto aA
	}
	goto bD
aB:
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
		panic(oob{})
	}
	do = *(*int64)(unsafe.Add(a, uint64(i)))
	if guarded && uint64(E) >= m.MaxMem || !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(E)+8)) = i
	*(*int64)(unsafe.Add(a, uint64(E))) = do
	m.StepsLeft = b - 1
	Fn427(m, 1027239, 642, 1027253, E)
	a = m.M
	b = m.StepsLeft
	goto aC
aD:
	cv = 2
	goto aE
}
func Fn10112(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, z, d, O, o, g, P, A, B, c, Q, h, R, p, S, t int64
	var k, q, T, C, w, D, e, U, r, i, V, E, F, W, X, u int64
	var v, s, Y, j, l, G, Z, aa, n, H, f, I, J, ab, K, ac int64
	var ad, x, L, N, ae, af, ag, ah, ai, aj, ak, al int32
	_, _, _, _, _, _, _ = T, W, Y, ae, ag, ak, al
	if guarded && uint64(l0+96) >= m.MaxMem || !guarded && uint64(l0+96)|(m.MemSize.Load()-uint64(l0+96+8)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(b, uint64(l0+96)))
	if y == 0 {
		goto a
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[26]) {
		panic(oob{})
	}
	z = *(*int64)(unsafe.Add(b, _consts[27]))
	if z == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1532(m, z+16)
	b = m.M
	a = m.StepsLeft
	d = *(*int64)(unsafe.Add(b, _consts[27]))
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	O = *(*int64)(unsafe.Add(b, uint64(d)))
	if d == O {
		t = d
		k = 0
		goto b
	}
	o = d
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(b, uint64(o)))
	if d == g {
		t = d
		k = 0
		goto b
	}
	if guarded && uint64(g+248) >= m.MaxMem || !guarded && uint64(g+248)|(m.MemSize.Load()-uint64(g+248+8)) >= 1<<48 {
		panic(oob{})
	}
	P = *(*int64)(unsafe.Add(b, uint64(g+248)))
	if P != y {
		o = g
		goto g
	}
	A = 0
	B = g - 32
	if B == A {
		t = d
		k = A
		goto b
	}
	c = g - 8
	Q = m.G0
	h = Q - 16
	m.G0 = h
	if c == 0 {
		goto d
	}
	if guarded && uint64(c+60) >= m.MaxMem || !guarded && uint64(c+60)|(m.MemSize.Load()-uint64(c+60+1)) >= 1<<48 {
		panic(oob{})
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint64(c+60))))
	if ad&1 == 0 {
		goto h
	}
i:
	p = c + 56
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+4)) >= 1<<48 {
		panic(oob{})
	}
	x = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(b, uint64(p))), base.Ui32(int32(1))))
	if x == 0 {
		goto j
	}
	L = 1
	if 0 <= x+L|x {
		goto d
	}
	N = L
k:
	m.StepsLeft = a - 1
	Fn8760(m, p, N)
	b = m.M
	a = m.StepsLeft
d:
	m.G0 = h + 16
	S = *(*int64)(unsafe.Add(b, _consts[27]))
	t = S
	k = B
b:
	q = t + 16
	T = 0
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+2)) >= 1<<48 {
		panic(oob{})
	}
	ae = int32(base.AtomicRmwAddLane(unsafe.Add(b, uint64(q)), 65535, base.Ui32(int32(1))))
	af = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[6]))))
	if af != 0 {
		goto l
	}
m:
	if k == 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint64(l0+96)))
	w = 0
	if C == w {
		j = w
		goto e
	}
	D = *(*int64)(unsafe.Add(b, _consts[27]))
	if D == 0 {
		j = w
		goto e
	}
	m.StepsLeft = a - 1
	Fn1532(m, D+16)
	b = m.M
	a = m.StepsLeft
	e = *(*int64)(unsafe.Add(b, _consts[27]))
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	U = *(*int64)(unsafe.Add(b, uint64(e)))
	if e == U {
		u = e
		v = 0
		goto c
	}
	r = e
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(b, uint64(r)))
	if e == i {
		u = e
		v = 0
		goto c
	}
	if guarded && uint64(i+248) >= m.MaxMem || !guarded && uint64(i+248)|(m.MemSize.Load()-uint64(i+248+8)) >= 1<<48 {
		panic(oob{})
	}
	V = *(*int64)(unsafe.Add(b, uint64(i+248)))
	if V != C {
		r = i
		goto n
	}
	E = 0
	F = i - 32
	if F == E {
		u = e
		v = E
		goto c
	}
	m.StepsLeft = a - 1
	W = Fn16291(m, i-8)
	b = m.M
	a = m.StepsLeft
	X = *(*int64)(unsafe.Add(b, _consts[27]))
	u = X
	v = F
c:
	s = u + 16
	Y = 0
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+2)) >= 1<<48 {
		panic(oob{})
	}
	ag = int32(base.AtomicRmwAddLane(unsafe.Add(b, uint64(s)), 65535, base.Ui32(int32(1))))
	ah = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, _consts[6]))))
	if ah != 0 {
		goto o
	}
p:
	j = v
e:
	if j != 0 {
		goto q
	}
r:
	l = k + 120
	G = 0
	Z = m.G1
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+8)) >= 1<<48 {
		panic(oob{})
	}
	aa = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(b, uint64(l))), base.Ui64(G), base.Ui64(Z)))
	if aa != G {
		goto s
	}
t:
	n = k + 104
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+8)) >= 1<<48 {
		panic(oob{})
	}
	H = *(*int64)(unsafe.Add(b, uint64(n)))
	if H != n {
		goto u
	}
v:
	ab = 0
	K = m.G1
	ac = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(b, uint64(l))), base.Ui64(K), base.Ui64(ab)))
	if ac != K {
		goto w
	}
x:
	m.StepsLeft = a - 1
	Fn16290(m, k+24)
	b = m.M
	a = m.StepsLeft
a:
	m.StepsLeft = a
	return
h:
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	R = *(*int64)(unsafe.Add(b, uint64(c)))
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(h)+8)) = c
	*(*int64)(unsafe.Add(b, uint64(h))) = R
	m.StepsLeft = a - 1
	Fn427(m, 1027239, 642, 1027253, h)
	b = m.M
	a = m.StepsLeft
	goto i
j:
	N = 2
	goto k
l:
	m.StepsLeft = a - 1
	Fn227(m, q)
	b = m.M
	a = m.StepsLeft
	goto m
o:
	m.StepsLeft = a - 1
	Fn227(m, s)
	b = m.M
	a = m.StepsLeft
	goto p
q:
	if guarded && uint64(j+272) >= m.MaxMem || !guarded && uint64(j+272)|(m.MemSize.Load()-uint64(j+272+1)) >= 1<<48 {
		panic(oob{})
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint64(j+272))))
	if ai&1 == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	aj = Fn10146(m, l0, 1)
	b = m.M
	a = m.StepsLeft
	if aj != 2 {
		goto f
	}
	m.StepsLeft = a - 1
	ak = Fn10146(m, l0, 0)
	b = m.M
	a = m.StepsLeft
f:
	m.StepsLeft = a - 1
	Fn16290(m, j+24)
	b = m.M
	a = m.StepsLeft
	goto r
s:
	m.StepsLeft = a - 1
	Fn1489(m, l)
	b = m.M
	a = m.StepsLeft
	goto t
u:
	f = H
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if guarded && uint64(f+16) >= m.MaxMem || !guarded && uint64(f+16)|(m.MemSize.Load()-uint64(f+16+8)) >= 1<<48 {
		panic(oob{})
	}
	I = *(*int64)(unsafe.Add(b, uint64(f+16)))
	if I != 0 {
		goto z
	}
A:
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	J = *(*int64)(unsafe.Add(b, uint64(f)))
	if J != n {
		f = J
		goto y
	}
	goto v
z:
	m.StepsLeft = a - 1
	al = m.T0[I].(func(*base.Module, int64, int64) int32)(m, l0, f-16)
	b = m.M
	a = m.StepsLeft
	goto A
w:
	m.StepsLeft = a - 1
	Fn1492(m, l)
	b = m.M
	a = m.StepsLeft
	goto x
}
func Fn10142(m *base.Module, l0 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, ae, h, aO, t, n, aP, af, ag, aQ, aR, K, r, u, aS, L int64
	var N, ah, Y, v, o, ai, aj, d, aT, ak, w, aU, al, j, f, x int64
	var aV, am, O, P, Q, an, y, p, ao, e, aW, ap, z, aX, aq, k int64
	var g, A, aY, ar, R, S, as, aZ, B, a0, at, au, i, a1, C, q int64
	var a2, av, aw, a3, a4, T, s, D, a5, a6, ax, a7, a8, E, ay, c int64
	var az, U, Z, V, F, l, aA, G, H, aB, I, aC, J, aa, a9, ba int64
	var aD, bb int64
	var bc, bd, be, bf, bg, bh, bi, bj, aE, aF, bk, aG, W, ab, bl, bm int32
	var bn, bo, bp, aH, aI, bq, aJ, X, ac, aK, br, bs, bt, aL, bu, aM int32
	var aN int32
	_, _, _, _, _, _, _, _, _, _, _, _ = aQ, aS, aT, aW, a3, a5, bc, be, bg, bm, br, bt
	if guarded && uint64(l0+96) >= m.MaxMem || !guarded && uint64(l0+96)|(m.MemSize.Load()-uint64(l0+96+8)) >= 1<<48 {
		panic(oob{})
	}
	ad = *(*int64)(unsafe.Add(a, uint64(l0+96)))
	if ad == 0 {
		goto b
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[26]) {
		panic(oob{})
	}
	ae = *(*int64)(unsafe.Add(a, _consts[27]))
	if ae == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1532(m, ae+16)
	a = m.M
	b = m.StepsLeft
	h = *(*int64)(unsafe.Add(a, _consts[27]))
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	aO = *(*int64)(unsafe.Add(a, uint64(h)))
	if h == aO {
		K = h
		r = 0
		goto c
	}
	t = h
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, uint64(t)))
	if h == n {
		K = h
		r = 0
		goto c
	}
	if guarded && uint64(n+248) >= m.MaxMem || !guarded && uint64(n+248)|(m.MemSize.Load()-uint64(n+248+8)) >= 1<<48 {
		panic(oob{})
	}
	aP = *(*int64)(unsafe.Add(a, uint64(n+248)))
	if aP != ad {
		t = n
		goto h
	}
	af = 0
	ag = n - 32
	if ag == af {
		K = h
		r = af
		goto c
	}
	m.StepsLeft = b - 1
	aQ = Fn16291(m, n-8)
	a = m.M
	b = m.StepsLeft
	aR = *(*int64)(unsafe.Add(a, _consts[27]))
	K = aR
	r = ag
c:
	u = K + 16
	aS = 0
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+2)) >= 1<<48 {
		panic(oob{})
	}
	bc = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(u)), 65535, base.Ui32(int32(1))))
	bd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[6]))))
	if bd != 0 {
		goto i
	}
j:
	if r == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	be = Fn968(m, r+232, base.I64_extend_i32_u(int32(3)), l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn16290(m, r+24)
	a = m.M
	b = m.StepsLeft
b:
	L = l0 + 104
	if !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+8)) >= 1<<48 {
		panic(oob{})
	}
	N = *(*int64)(unsafe.Add(a, uint64(L)))
	if guarded && uint64(N+136) >= m.MaxMem || !guarded && uint64(N+136)|(m.MemSize.Load()-uint64(N+136+8)) >= 1<<48 {
		panic(oob{})
	}
	ah = *(*int64)(unsafe.Add(a, uint64(N+136)))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	Y = *(*int64)(unsafe.Add(a, uint64(l0)))
	if ah == 0 {
		goto k
	}
	v = ah + 48
l:
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+8)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(a, uint64(v)))
	if o == 0 {
		goto m
	}
	ai = 0
	if base.B2i32(o != ai)&base.B2i32(Y != ai) == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1532(m, 12053252)
	a = m.M
	b = m.StepsLeft
	d = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	bf = base.B2i32(d == 0)
	if bf == 0 {
		goto o
	}
p:
	aT = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[15]) {
		panic(oob{})
	}
	bg = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[16]), 65535, base.Ui32(int32(1))))
	bh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[6]))))
	if bh != 0 {
		goto q
	}
r:
	if d == 0 {
		W = -2
		goto d
	}
	if guarded && uint64(d+8) >= m.MaxMem || !guarded && uint64(d+8)|(m.MemSize.Load()-uint64(d+8+8)) >= 1<<48 {
		panic(oob{})
	}
	ak = *(*int64)(unsafe.Add(a, uint64(d+8)))
	if ak == 0 {
		goto s
	}
	w = ak
t:
	if guarded && uint64(w+80) >= m.MaxMem || !guarded && uint64(w+80)|(m.MemSize.Load()-uint64(w+80+8)) >= 1<<48 {
		panic(oob{})
	}
	aU = *(*int64)(unsafe.Add(a, uint64(w+80)))
	al = aU + 136
	m.StepsLeft = b - 1
	Fn1508(m, al)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(d+112)|(m.MemSize.Load()-uint64(d+112+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(a, uint64(d+112)))
	if j == 0 {
		goto u
	}
	if guarded && uint64(j+4) >= m.MaxMem || !guarded && uint64(j+4)|(m.MemSize.Load()-uint64(j+4+4)) >= 1<<48 {
		panic(oob{})
	}
	bi = *(*int32)(unsafe.Add(a, uint64(j+4)))
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+4)) >= 1<<48 {
		panic(oob{})
	}
	bj = *(*int32)(unsafe.Add(a, uint64(j)))
	aE = bi
	aF = bj
v:
	m.StepsLeft = b - 1
	Fn1517(m, al)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn5794(m, o, Y, 41471, aF, aE, 4)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		O = -12
		goto w
	}
	if guarded && uint64(o+60) >= m.MaxMem || !guarded && uint64(o+60)|(m.MemSize.Load()-uint64(o+60+1)) >= 1<<48 {
		panic(oob{})
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint64(o+60))))
	if bk&32 != 0 {
		goto x
	}
y:
	if guarded && uint64(f - -64) >= m.MaxMem || !guarded && uint64(f - -64)|(m.MemSize.Load()-uint64(f - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f - -64))) = d
	m.StepsLeft = b - 1
	Fn5788(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aG = Fn5796(m, f)
	a = m.M
	b = m.StepsLeft
	if aG != 0 {
		goto z
	}
	am = f
A:
	O = am
w:
	m.StepsLeft = b - 1
	Fn5791(m, d)
	a = m.M
	b = m.StepsLeft
	if uint64(O) < 18446744073709547521 {
		W = 0
		goto d
	}
	if O == -17 {
		goto B
	}
C:
	W = base.I32_wrap_i64(O)
d:
	ab = W
D:
	if ab == 0 {
		goto E
	}
	aK = ab
F:
	at = *(*int64)(unsafe.Add(a, uint64(l0+96)))
	if at == 0 {
		goto e
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[26]) {
		panic(oob{})
	}
	au = *(*int64)(unsafe.Add(a, _consts[27]))
	if au == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1532(m, au+16)
	a = m.M
	b = m.StepsLeft
	i = *(*int64)(unsafe.Add(a, _consts[27]))
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
		panic(oob{})
	}
	a1 = *(*int64)(unsafe.Add(a, uint64(i)))
	if i == a1 {
		T = i
		s = 0
		goto f
	}
	C = i
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(C) >= m.MaxMem || !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+8)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(a, uint64(C)))
	if i == q {
		T = i
		s = 0
		goto f
	}
	if guarded && uint64(q+248) >= m.MaxMem || !guarded && uint64(q+248)|(m.MemSize.Load()-uint64(q+248+8)) >= 1<<48 {
		panic(oob{})
	}
	a2 = *(*int64)(unsafe.Add(a, uint64(q+248)))
	if a2 != at {
		C = q
		goto G
	}
	av = 0
	aw = q - 32
	if aw == av {
		T = i
		s = av
		goto f
	}
	m.StepsLeft = b - 1
	a3 = Fn16291(m, q-8)
	a = m.M
	b = m.StepsLeft
	a4 = *(*int64)(unsafe.Add(a, _consts[27]))
	T = a4
	s = aw
f:
	D = T + 16
	a5 = 0
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+2)) >= 1<<48 {
		panic(oob{})
	}
	br = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(D)), 65535, base.Ui32(int32(1))))
	bs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[6]))))
	if bs != 0 {
		goto H
	}
I:
	if s == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	bt = Fn968(m, s+232, base.I64_extend_i32_u(int32(7)), l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn16290(m, s+24)
	a = m.M
	b = m.StepsLeft
e:
	m.StepsLeft = b
	return aK
i:
	m.StepsLeft = b - 1
	Fn227(m, u)
	a = m.M
	b = m.StepsLeft
	goto j
J:
	a6 = 12070968
	ax = 0
	a7 = m.G1
	if !guarded && m.MemSize.Load() < uint64(_consts[30]) {
		panic(oob{})
	}
	a8 = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[31])), base.Ui64(ax), base.Ui64(a7)))
	if a8 != ax {
		goto K
	}
L:
	E = l0 + 168
	if !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+8)) >= 1<<48 {
		panic(oob{})
	}
	ay = *(*int64)(unsafe.Add(a, uint64(E)))
	if ay != E {
		goto M
	}
N:
	if !guarded && uint64(l0+216)|(m.MemSize.Load()-uint64(l0+216+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0+216))) = 1
	a9 = 12070968
	ba = 0
	aD = m.G1
	bb = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[31])), base.Ui64(aD), base.Ui64(ba)))
	if bb != aD {
		goto O
	}
P:
	m.StepsLeft = b - 1
	Fn10143(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
k:
	v = 12053264
	goto l
m:
	ab = -14
	goto D
n:
	aj = 0
	m.StepsLeft = b - 1
	Fn427(m, 345386, 26, aj, aj)
	a = m.M
	b = m.StepsLeft
	W = -22
	goto d
o:
	m.StepsLeft = b - 1
	Fn5788(m, d)
	a = m.M
	b = m.StepsLeft
	goto p
q:
	m.StepsLeft = b - 1
	Fn227(m, 12053252)
	a = m.M
	b = m.StepsLeft
	goto r
s:
	w = d
	goto t
u:
	aE = 0
	aF = 0
	goto v
x:
	x = 48
	aV = *(*int64)(unsafe.Add(a, uint64(d+x)))
	if guarded && uint64(f+x) >= m.MaxMem || !guarded && uint64(f+x)|(m.MemSize.Load()-uint64(f+x+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f+x))) = aV
	goto y
z:
	m.StepsLeft = b - 1
	Fn5791(m, f)
	a = m.M
	b = m.StepsLeft
	am = base.I64_extend_i32_s(aG)
	goto A
B:
	m.StepsLeft = b - 1
	Fn5863(m, o, Y)
	a = m.M
	b = m.StepsLeft
	goto C
E:
	P = *(*int64)(unsafe.Add(a, uint64(L)))
	if guarded && uint64(P+136) >= m.MaxMem || !guarded && uint64(P+136)|(m.MemSize.Load()-uint64(P+136+8)) >= 1<<48 {
		panic(oob{})
	}
	Q = *(*int64)(unsafe.Add(a, uint64(P+136)))
	an = 655597
	if l0 == 0 {
		goto Q
	}
	y = l0 + 48
R:
	if guarded && uint64(y) >= m.MaxMem || !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, uint64(y)))
	if p == 0 {
		goto S
	}
	if base.B2i32(p != 0)&1 == 0 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn1532(m, 12053252)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(Q+48) >= m.MaxMem || !guarded && uint64(Q+48)|(m.MemSize.Load()-uint64(Q+48+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, uint64(Q+48)))
	bl = base.B2i32(e == 0)
	if bl == 0 {
		goto U
	}
V:
	aW = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[15]) {
		panic(oob{})
	}
	bm = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[16]), 65535, base.Ui32(int32(1))))
	bn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[6]))))
	if bn != 0 {
		goto W
	}
X:
	if e == 0 {
		X = -2
		goto g
	}
	if guarded && uint64(e+8) >= m.MaxMem || !guarded && uint64(e+8)|(m.MemSize.Load()-uint64(e+8+8)) >= 1<<48 {
		panic(oob{})
	}
	ap = *(*int64)(unsafe.Add(a, uint64(e+8)))
	if ap == 0 {
		goto Y
	}
	z = ap
Z:
	if guarded && uint64(z+80) >= m.MaxMem || !guarded && uint64(z+80)|(m.MemSize.Load()-uint64(z+80+8)) >= 1<<48 {
		panic(oob{})
	}
	aX = *(*int64)(unsafe.Add(a, uint64(z+80)))
	aq = aX + 136
	m.StepsLeft = b - 1
	Fn1508(m, aq)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(e+112)|(m.MemSize.Load()-uint64(e+112+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, uint64(e+112)))
	if k == 0 {
		goto aa
	}
	if guarded && uint64(k+4) >= m.MaxMem || !guarded && uint64(k+4)|(m.MemSize.Load()-uint64(k+4+4)) >= 1<<48 {
		panic(oob{})
	}
	bo = *(*int32)(unsafe.Add(a, uint64(k+4)))
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+4)) >= 1<<48 {
		panic(oob{})
	}
	bp = *(*int32)(unsafe.Add(a, uint64(k)))
	aH = bo
	aI = bp
ab:
	m.StepsLeft = b - 1
	Fn1517(m, aq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g = Fn5794(m, p, an, 41471, aI, aH, 4)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		R = -12
		goto ac
	}
	if guarded && uint64(p+60) >= m.MaxMem || !guarded && uint64(p+60)|(m.MemSize.Load()-uint64(p+60+1)) >= 1<<48 {
		panic(oob{})
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint64(p+60))))
	if bq&32 != 0 {
		goto ad
	}
ae:
	if guarded && uint64(g - -64) >= m.MaxMem || !guarded && uint64(g - -64)|(m.MemSize.Load()-uint64(g - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g - -64))) = e
	m.StepsLeft = b - 1
	Fn5788(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aJ = Fn5796(m, g)
	a = m.M
	b = m.StepsLeft
	if aJ != 0 {
		goto af
	}
	ar = g
ag:
	R = ar
ac:
	m.StepsLeft = b - 1
	Fn5791(m, e)
	a = m.M
	b = m.StepsLeft
	if uint64(R) < 18446744073709547521 {
		X = 0
		goto g
	}
	if R == -17 {
		goto ah
	}
ai:
	X = base.I32_wrap_i64(R)
g:
	ac = X
aj:
	if ac == 0 {
		goto J
	}
	S = *(*int64)(unsafe.Add(a, uint64(l0+104)))
	if guarded && uint64(S+136) >= m.MaxMem || !guarded && uint64(S+136)|(m.MemSize.Load()-uint64(S+136+8)) >= 1<<48 {
		panic(oob{})
	}
	as = *(*int64)(unsafe.Add(a, uint64(S+136)))
	aZ = *(*int64)(unsafe.Add(a, uint64(l0)))
	if as == 0 {
		goto ak
	}
	B = as + 48
al:
	if guarded && uint64(B) >= m.MaxMem || !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+8)) >= 1<<48 {
		panic(oob{})
	}
	a0 = *(*int64)(unsafe.Add(a, uint64(B)))
	m.StepsLeft = b - 1
	Fn5814(m, a0, aZ, 0)
	a = m.M
	b = m.StepsLeft
	aK = ac
	goto F
Q:
	y = 12053264
	goto R
S:
	ac = -14
	goto aj
T:
	ao = 0
	m.StepsLeft = b - 1
	Fn427(m, 345386, 26, ao, ao)
	a = m.M
	b = m.StepsLeft
	X = -22
	goto g
U:
	m.StepsLeft = b - 1
	Fn5788(m, e)
	a = m.M
	b = m.StepsLeft
	goto V
W:
	m.StepsLeft = b - 1
	Fn227(m, 12053252)
	a = m.M
	b = m.StepsLeft
	goto X
Y:
	z = e
	goto Z
aa:
	aH = 0
	aI = 0
	goto ab
ad:
	A = 48
	aY = *(*int64)(unsafe.Add(a, uint64(e+A)))
	if guarded && uint64(g+A) >= m.MaxMem || !guarded && uint64(g+A)|(m.MemSize.Load()-uint64(g+A+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+A))) = aY
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5791(m, g)
	a = m.M
	b = m.StepsLeft
	ar = base.I64_extend_i32_s(aJ)
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5863(m, p, an)
	a = m.M
	b = m.StepsLeft
	goto ai
ak:
	B = 12053264
	goto al
H:
	m.StepsLeft = b - 1
	Fn227(m, D)
	a = m.M
	b = m.StepsLeft
	goto I
K:
	m.StepsLeft = b - 1
	Fn1489(m, a6)
	a = m.M
	b = m.StepsLeft
	goto L
M:
	c = ay
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	az = *(*int64)(unsafe.Add(a, uint64(c)))
	U = c + 476
	if !guarded && uint64(U)|(m.MemSize.Load()-uint64(U+4)) >= 1<<48 {
		panic(oob{})
	}
	aL = *(*int32)(unsafe.Add(a, uint64(U)))
	if aL&64 == 0 {
		goto a
	}
	Z = c + 472
	bu = *(*int32)(unsafe.Add(a, uint64(Z)))
	if bu != 1 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint64(Z))) = 2
a:
	if az != E {
		c = az
		goto am
	}
	goto N
an:
	*(*int32)(unsafe.Add(a, uint64(Z))) = -1
	*(*int32)(unsafe.Add(a, uint64(U))) = aL & -65
	V = c + 484
	aM = 1
	if !guarded && uint64(V)|(m.MemSize.Load()-uint64(V+4)) >= 1<<48 {
		panic(oob{})
	}
	aN = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(V))), base.Ui32(aM)))
	if aN != aM {
		goto ao
	}
	if guarded && uint64(c-24) >= m.MaxMem || !guarded && uint64(c-24)|(m.MemSize.Load()-uint64(c-24+8)) >= 1<<48 {
		panic(oob{})
	}
	F = *(*int64)(unsafe.Add(a, uint64(c-24)))
	l = 8
	aA = 16
	G = c - aA
	if guarded && uint64(G) >= m.MaxMem || !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+8)) >= 1<<48 {
		panic(oob{})
	}
	H = *(*int64)(unsafe.Add(a, uint64(G)))
	if guarded && uint64(F+l) >= m.MaxMem || !guarded && uint64(F+l)|(m.MemSize.Load()-uint64(F+l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(F+l))) = H
	if guarded && uint64(H) >= m.MaxMem || !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(H))) = F
	aB = 290
	*(*int64)(unsafe.Add(a, uint64(G))) = aB
	I = *(*int64)(unsafe.Add(a, uint64(c)))
	aC = c + l
	J = *(*int64)(unsafe.Add(a, uint64(aC)))
	if guarded && uint64(I+l) >= m.MaxMem || !guarded && uint64(I+l)|(m.MemSize.Load()-uint64(I+l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(I+l))) = J
	if guarded && uint64(J) >= m.MaxMem || !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(J))) = I
	*(*int64)(unsafe.Add(a, uint64(aC))) = aB
	aa = c + aA
	m.StepsLeft = b - 1
	Fn10035(m, aa)
	a = m.M
	b = m.StepsLeft
	if aa == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16290(m, aa)
	a = m.M
	b = m.StepsLeft
	goto a
ao:
	if 0 < aN {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8760(m, V, 3)
	a = m.M
	b = m.StepsLeft
	goto a
O:
	m.StepsLeft = b - 1
	Fn1492(m, a9)
	a = m.M
	b = m.StepsLeft
	goto P
}
func Fn10143(m *base.Module, l0 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ck, D, N, O, cl, cm, bc, aM, cn, co, g, F, cp, cq, bd, cr int64
	var cs, P, be, l, bf, Q, R, q, S, T, bg, bh, U, aN, V, ct int64
	var cu, bi, cv, cw, bj, cx, cy, a0, cz, bk, bl, j, a1, W, cA, cB int64
	var a2, bm, w, e, a3, bn, X, E, cC, aO, cD, f, r, s, aP, aQ int64
	var G, bo, Y, H, Z, aa, t, bp, ab, bq, br, bs, ac, bt, ad, bu int64
	var bv, a4, bw, cE, bx, cF, cG, by, cH, cI, cJ, cK, bz, cL, cM, a5 int64
	var bA, n, ae, af, bB, x, cN, cO, bC, cP, cQ, aR, y, cR, cS, ag int64
	var cT, cU, bD, cV, bE, a6, aS, cW, ah, cX, ai, cY, cZ, aj, ak, c0 int64
	var al, c1, c2, a7, bF, h, bG, c3, am, c4, bH, c5, bI, an, bJ, d int64
	var bK, ao, c, aT, ap, u, bL, aq, ar, bM, as, bN, at, a8, c6, au int64
	var c7, bO, c8, aU, av, v, bP, aw, ax, bQ, ay, bR, az, a9, bS, bT int64
	var z, c9, aA, da, aB, db, dc, aC, aD, dd, aE, de, df, ba, bU, i int64
	var bV, dg, aF, dh, bW, di, bX, aG, dj, dk, bY, dl, dm, bZ, dn, do int64
	var b0, A, I, aV, aH, b1, aW, B, dp, aX, dq, dr, b2, ds, dt, b3 int64
	var du, dv, dw, J, dx, aI, dy, aJ, b4, dz, dA, b5, dB, dC, b6, dD int64
	var o, dE, bb, dF, dG, aY, b7, b8, p, dH, aK, C, dI, b9, ca, dJ int64
	var dK, aZ, K, aL, dL, dM, cb, k int64
	var cc, dN, dO, dP, dQ, cd, ce, dR, dS, dT, dU, L, cf, cg, dV, dW int32
	var ch, ci, dX, dY, dZ, d0, d1, d2, cj, d3, d4, d5, d6, d7, d8 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cB, cS, cZ, c3, c5, dc, dg, di, dx, dy, dJ, dL, d2, d5, d7, d8
	ck = m.G0
	D = ck - 16
	m.G0 = D
	N = l0 + 72
	if guarded && uint64(N) >= m.MaxMem || !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+8)) >= 1<<48 {
		panic(oob{})
	}
	O = *(*int64)(unsafe.Add(a, uint64(N)))
	if O == 0 {
		goto o
	}
	if guarded && uint64(O+72) >= m.MaxMem || !guarded && uint64(O+72)|(m.MemSize.Load()-uint64(O+72+8)) >= 1<<48 {
		panic(oob{})
	}
	cl = *(*int64)(unsafe.Add(a, uint64(O+72)))
	if cl != 0 {
		goto p
	}
	cm = *(*int64)(unsafe.Add(a, uint64(l0+72)))
	bc = cm
q:
	if !guarded && uint64(l0+104)|(m.MemSize.Load()-uint64(l0+104+8)) >= 1<<48 {
		panic(oob{})
	}
	aM = *(*int64)(unsafe.Add(a, uint64(l0+104)))
	if guarded && uint64(aM+136) >= m.MaxMem || !guarded && uint64(aM+136)|(m.MemSize.Load()-uint64(aM+136+8)) >= 1<<48 {
		panic(oob{})
	}
	cn = *(*int64)(unsafe.Add(a, uint64(aM+136)))
	m.StepsLeft = b - 1
	Fn16274(m, bc+72, cn - -64)
	a = m.M
	b = m.StepsLeft
	co = m.G0
	g = co - 16
	m.G0 = g
	if !guarded && uint64(l0+352)|(m.MemSize.Load()-uint64(l0+352+8)) >= 1<<48 {
		panic(oob{})
	}
	F = *(*int64)(unsafe.Add(a, uint64(l0+352)))
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g)+8)) = g
	*(*int64)(unsafe.Add(a, uint64(g))) = g
	if F == 0 {
		goto f
	}
	if guarded && uint64(F+16) >= m.MaxMem || !guarded && uint64(F+16)|(m.MemSize.Load()-uint64(F+16+8)) >= 1<<48 {
		panic(oob{})
	}
	cp = *(*int64)(unsafe.Add(a, uint64(F+16)))
	if cp != l0 {
		goto f
	}
	cq = 12070944
	bd = 0
	cr = m.G1
	if !guarded && m.MemSize.Load() < uint64(_consts[43]) {
		panic(oob{})
	}
	cs = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[44])), base.Ui64(bd), base.Ui64(cr)))
	if cs != bd {
		goto r
	}
s:
	P = F + 24
	if !guarded && uint64(P)|(m.MemSize.Load()-uint64(P+8)) >= 1<<48 {
		panic(oob{})
	}
	be = *(*int64)(unsafe.Add(a, uint64(P)))
	if be != P {
		goto t
	}
u:
	ct = 12070944
	cu = 0
	bi = m.G1
	cv = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[44])), base.Ui64(bi), base.Ui64(cu)))
	if cv != bi {
		goto v
	}
w:
	cw = 12070944
	bj = 0
	cx = m.G1
	cy = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[44])), base.Ui64(bj), base.Ui64(cx)))
	if cy != bj {
		goto x
	}
y:
	a0 = l0 + 352
	cz = *(*int64)(unsafe.Add(a, uint64(a0)))
	bk = 0
	m.StepsLeft = b - 1
	bl = Fn10254(m, cz, bk)
	a = m.M
	b = m.StepsLeft
	if bl != bk {
		goto z
	}
A:
	m.StepsLeft = b - 1
	Fn10025(m, l0)
	a = m.M
	b = m.StepsLeft
	cF = 12070944
	cG = 0
	by = m.G1
	cH = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[44])), base.Ui64(by), base.Ui64(cG)))
	if cH != by {
		goto B
	}
f:
	dP = base.B2i32(l0 == 0)
	if dP == 0 {
		goto C
	}
D:
	cK = 12070968
	bz = 0
	cL = m.G1
	if !guarded && m.MemSize.Load() < uint64(_consts[30]) {
		panic(oob{})
	}
	cM = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[31])), base.Ui64(bz), base.Ui64(cL)))
	if cM != bz {
		goto E
	}
F:
	a5 = l0 + 184
	bA = *(*int64)(unsafe.Add(a, uint64(a5)))
	if bA != a5 {
		goto G
	}
H:
	a6 = l0 + 168
	dS = *(*int32)(unsafe.Add(a, _consts[47]))
	if dS != 0 {
		goto I
	}
	if l0 == 0 {
		goto b
	}
	ak = *(*int64)(unsafe.Add(a, uint64(l0+104)))
	if ak != 0 {
		goto J
	}
K:
	al = *(*int64)(unsafe.Add(a, uint64(l0+96)))
	if al == 0 {
		goto b
	}
	if guarded && uint64(al - -64) >= m.MaxMem || !guarded && uint64(al - -64)|(m.MemSize.Load()-uint64(al - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	c1 = *(*int64)(unsafe.Add(a, uint64(al - -64)))
	if c1 == 0 {
		goto b
	}
L:
	if !guarded && uint64(l0+448)|(m.MemSize.Load()-uint64(l0+448+8)) >= 1<<48 {
		panic(oob{})
	}
	c2 = *(*int64)(unsafe.Add(a, uint64(l0+448)))
	if c2&32 != 0 {
		goto b
	}
	a7 = l0 + 184
	bF = *(*int64)(unsafe.Add(a, uint64(a7)))
	if bF != a7 {
		goto M
	}
N:
	c3 = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(l0+448))), base.Ui64(int64(32))))
	am = l0 + 200
	c4 = *(*int64)(unsafe.Add(a, uint64(am)))
	if c4 != am {
		goto O
	}
	m.StepsLeft = b - 1
	c5 = Fn16291(m, l0)
	a = m.M
	b = m.StepsLeft
	bI = g + 8
	an = *(*int64)(unsafe.Add(a, uint64(bI)))
	*(*int64)(unsafe.Add(a, uint64(bI))) = am
	*(*int64)(unsafe.Add(a, uint64(l0+208))) = an
	*(*int64)(unsafe.Add(a, uint64(am))) = g
	if guarded && uint64(an) >= m.MaxMem || !guarded && uint64(an)|(m.MemSize.Load()-uint64(an+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(an))) = am
b:
	bJ = *(*int64)(unsafe.Add(a, uint64(a6)))
	if a6 != bJ {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint64(l0+216))) = 2
	dj = 12070968
	dk = 0
	bY = m.G1
	dl = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[31])), base.Ui64(bY), base.Ui64(dk)))
	if dl != bY {
		goto R
	}
S:
	m.StepsLeft = b - 1
	Fn10039(m, g, l0)
	a = m.M
	b = m.StepsLeft
	m.G0 = g + 16
	dm = 12071088
	bZ = 0
	dn = m.G1
	if !guarded && m.MemSize.Load() < uint64(_consts[48]) {
		panic(oob{})
	}
	do = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[49])), base.Ui64(bZ), base.Ui64(dn)))
	if do != bZ {
		goto T
	}
U:
	b0 = *(*int64)(unsafe.Add(a, uint64(N)))
	A = b0 + 168
	if guarded && uint64(A) >= m.MaxMem || !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+8)) >= 1<<48 {
		panic(oob{})
	}
	I = *(*int64)(unsafe.Add(a, uint64(A)))
	if I != A {
		goto V
	}
W:
	dq = 12071088
	dr = 0
	b2 = m.G1
	ds = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[49])), base.Ui64(b2), base.Ui64(dr)))
	if ds != b2 {
		goto X
	}
Y:
	d1 = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if d1 != 0 {
		goto Z
	}
aa:
	b7 = *(*int64)(unsafe.Add(a, uint64(l0+96)))
	if b7 == 0 {
		goto g
	}
	b8 = *(*int64)(unsafe.Add(a, _consts[27]))
	if b8 == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1532(m, b8+16)
	a = m.M
	b = m.StepsLeft
	p = *(*int64)(unsafe.Add(a, _consts[27]))
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+8)) >= 1<<48 {
		panic(oob{})
	}
	dH = *(*int64)(unsafe.Add(a, uint64(p)))
	if p == dH {
		aZ = p
		K = 0
		goto h
	}
	aK = p
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(aK) >= m.MaxMem || !guarded && uint64(aK)|(m.MemSize.Load()-uint64(aK+8)) >= 1<<48 {
		panic(oob{})
	}
	C = *(*int64)(unsafe.Add(a, uint64(aK)))
	if p == C {
		aZ = p
		K = 0
		goto h
	}
	if guarded && uint64(C+248) >= m.MaxMem || !guarded && uint64(C+248)|(m.MemSize.Load()-uint64(C+248+8)) >= 1<<48 {
		panic(oob{})
	}
	dI = *(*int64)(unsafe.Add(a, uint64(C+248)))
	if dI != b7 {
		aK = C
		goto ab
	}
	b9 = 0
	ca = C - 32
	if ca == b9 {
		aZ = p
		K = b9
		goto h
	}
	m.StepsLeft = b - 1
	dJ = Fn16291(m, C-8)
	a = m.M
	b = m.StepsLeft
	dK = *(*int64)(unsafe.Add(a, _consts[27]))
	aZ = dK
	K = ca
h:
	aL = aZ + 16
	dL = 0
	if guarded && uint64(aL) >= m.MaxMem || !guarded && uint64(aL)|(m.MemSize.Load()-uint64(aL+2)) >= 1<<48 {
		panic(oob{})
	}
	d5 = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(aL)), 65535, base.Ui32(int32(1))))
	d6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[6]))))
	if d6 != 0 {
		goto ac
	}
ad:
	if K == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	d7 = Fn968(m, K+232, base.I64_extend_i32_u(int32(4)), l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn16290(m, K+24)
	a = m.M
	b = m.StepsLeft
g:
	m.StepsLeft = b - 1
	d8 = Fn16304(m, l0, 6, 0)
	a = m.M
	b = m.StepsLeft
ae:
	m.G0 = D + 16
	m.StepsLeft = b
	return
p:
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(D))) = 655630
	dM = m.G0
	cb = 32
	k = dM - cb
	m.G0 = k
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(k)+16)) = 655604
	*(*int64)(unsafe.Add(a, uint64(k)+8)) = D
	if !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(k)+24)) = k + 8
	m.StepsLeft = b - 1
	Fn10074(m, 653225, l0, k+16)
	a = m.M
	b = m.StepsLeft
	m.G0 = k + cb
	goto ae
o:
	bc = 0
	goto q
r:
	m.StepsLeft = b - 1
	Fn1489(m, cq)
	a = m.M
	b = m.StepsLeft
	goto s
t:
	l = be
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+8)) >= 1<<48 {
		panic(oob{})
	}
	bf = *(*int64)(unsafe.Add(a, uint64(l)))
	Q = l - 24
	if guarded && uint64(Q) >= m.MaxMem || !guarded && uint64(Q)|(m.MemSize.Load()-uint64(Q+8)) >= 1<<48 {
		panic(oob{})
	}
	R = *(*int64)(unsafe.Add(a, uint64(Q)))
	q = 8
	S = l - 16
	if guarded && uint64(S) >= m.MaxMem || !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+8)) >= 1<<48 {
		panic(oob{})
	}
	T = *(*int64)(unsafe.Add(a, uint64(S)))
	if guarded && uint64(R+q) >= m.MaxMem || !guarded && uint64(R+q)|(m.MemSize.Load()-uint64(R+q+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(R+q))) = T
	if guarded && uint64(T) >= m.MaxMem || !guarded && uint64(T)|(m.MemSize.Load()-uint64(T+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(T))) = R
	bg = 290
	*(*int64)(unsafe.Add(a, uint64(S))) = bg
	bh = 256
	*(*int64)(unsafe.Add(a, uint64(Q))) = bh
	U = *(*int64)(unsafe.Add(a, uint64(l)))
	aN = l + q
	if !guarded && uint64(aN)|(m.MemSize.Load()-uint64(aN+8)) >= 1<<48 {
		panic(oob{})
	}
	V = *(*int64)(unsafe.Add(a, uint64(aN)))
	if guarded && uint64(U+q) >= m.MaxMem || !guarded && uint64(U+q)|(m.MemSize.Load()-uint64(U+q+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(U+q))) = V
	if guarded && uint64(V) >= m.MaxMem || !guarded && uint64(V)|(m.MemSize.Load()-uint64(V+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(V))) = U
	*(*int64)(unsafe.Add(a, uint64(aN))) = bg
	*(*int64)(unsafe.Add(a, uint64(l))) = bh
	m.StepsLeft = b - 1
	Fn3483(m, l-32)
	a = m.M
	b = m.StepsLeft
	if bf != P {
		l = bf
		goto af
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn1492(m, ct)
	a = m.M
	b = m.StepsLeft
	goto w
x:
	m.StepsLeft = b - 1
	Fn1489(m, cw)
	a = m.M
	b = m.StepsLeft
	goto y
z:
	j = bl
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int64)(unsafe.Add(a, uint64(a0)))
	if guarded && uint64(j+16) >= m.MaxMem || !guarded && uint64(j+16)|(m.MemSize.Load()-uint64(j+16+8)) >= 1<<48 {
		panic(oob{})
	}
	W = *(*int64)(unsafe.Add(a, uint64(j+16)))
	if W != 0 {
		goto ah
	}
ai:
	if !guarded && uint64(j+56)|(m.MemSize.Load()-uint64(j+56+8)) >= 1<<48 {
		panic(oob{})
	}
	cB = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(j+56))), base.Ui64(int64(2))))
	a2 = j + 40
	bm = *(*int64)(unsafe.Add(a, uint64(a2)))
	if bm != a2 {
		goto aj
	}
ak:
	bu = 0
	m.StepsLeft = b - 1
	bv = Fn10254(m, j, bu)
	a = m.M
	b = m.StepsLeft
	if bv == bu {
		goto i
	}
	a4 = bv
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn10024(m, a4, a1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bw = Fn10254(m, j, a4)
	a = m.M
	b = m.StepsLeft
	if bw != 0 {
		a4 = bw
		goto al
	}
i:
	cE = *(*int64)(unsafe.Add(a, uint64(a0)))
	m.StepsLeft = b - 1
	bx = Fn10254(m, cE, j)
	a = m.M
	b = m.StepsLeft
	if bx != 0 {
		j = bx
		goto ag
	}
	goto A
ah:
	if guarded && uint64(W+96) >= m.MaxMem || !guarded && uint64(W+96)|(m.MemSize.Load()-uint64(W+96+8)) >= 1<<48 {
		panic(oob{})
	}
	cA = *(*int64)(unsafe.Add(a, uint64(W+96)))
	if cA != 0 {
		goto i
	}
	goto ai
aj:
	w = a1 + 40
	e = bm
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(e+40) >= m.MaxMem || !guarded && uint64(e+40)|(m.MemSize.Load()-uint64(e+40+1)) >= 1<<48 {
		panic(oob{})
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint64(e+40))))
	if guarded && uint64(e+16) >= m.MaxMem || !guarded && uint64(e+16)|(m.MemSize.Load()-uint64(e+16+8)) >= 1<<48 {
		panic(oob{})
	}
	a3 = *(*int64)(unsafe.Add(a, uint64(e+16)))
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	bn = *(*int64)(unsafe.Add(a, uint64(e)))
	X = w
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(X) >= m.MaxMem || !guarded && uint64(X)|(m.MemSize.Load()-uint64(X+8)) >= 1<<48 {
		panic(oob{})
	}
	E = *(*int64)(unsafe.Add(a, uint64(X)))
	if E == w {
		goto ao
	}
	if guarded && uint64(E+16) >= m.MaxMem || !guarded && uint64(E+16)|(m.MemSize.Load()-uint64(E+16+8)) >= 1<<48 {
		panic(oob{})
	}
	cC = *(*int64)(unsafe.Add(a, uint64(E+16)))
	if cC != a3 {
		X = E
		goto an
	}
	aO = E + 40
	if !guarded && uint64(aO)|(m.MemSize.Load()-uint64(aO+1)) >= 1<<48 {
		panic(oob{})
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint64(aO))))
	dO = dN | cc
	*(*uint8)(unsafe.Add(a, uint64(aO))) = uint8(dO)
j:
	aa = *(*int64)(unsafe.Add(a, uint64(e)))
	t = 8
	bp = e + t
	ab = *(*int64)(unsafe.Add(a, uint64(bp)))
	if guarded && uint64(aa+t) >= m.MaxMem || !guarded && uint64(aa+t)|(m.MemSize.Load()-uint64(aa+t+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aa+t))) = ab
	if guarded && uint64(ab) >= m.MaxMem || !guarded && uint64(ab)|(m.MemSize.Load()-uint64(ab+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ab))) = aa
	bq = 290
	*(*int64)(unsafe.Add(a, uint64(bp))) = bq
	br = 256
	*(*int64)(unsafe.Add(a, uint64(e))) = br
	bs = e + 24
	ac = *(*int64)(unsafe.Add(a, uint64(bs)))
	bt = e + 32
	ad = *(*int64)(unsafe.Add(a, uint64(bt)))
	if guarded && uint64(ac+t) >= m.MaxMem || !guarded && uint64(ac+t)|(m.MemSize.Load()-uint64(ac+t+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ac+t))) = ad
	if guarded && uint64(ad) >= m.MaxMem || !guarded && uint64(ad)|(m.MemSize.Load()-uint64(ad+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ad))) = ac
	*(*int64)(unsafe.Add(a, uint64(bt))) = bq
	*(*int64)(unsafe.Add(a, uint64(bs))) = br
	m.StepsLeft = b - 1
	Fn3483(m, e-8)
	a = m.M
	b = m.StepsLeft
	if bn != a2 {
		e = bn
		goto am
	}
	goto ak
ao:
	cD = *(*int64)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	f = Fn3508(m, cD, 3520, 56)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto j
	}
	r = 8
	s = f + r
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(s))) = s
	aP = f + 16
	if !guarded && uint64(aP)|(m.MemSize.Load()-uint64(aP+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aP))) = s
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f))) = a1
	aQ = 24
	if !guarded && uint64(f+aQ)|(m.MemSize.Load()-uint64(f+aQ+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f+aQ))) = a3
	if !guarded && uint64(f+48)|(m.MemSize.Load()-uint64(f+48+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(f+48))) = uint8(cc)
	G = f + 32
	*(*int64)(unsafe.Add(a, uint64(G))) = G
	bo = f + 40
	*(*int64)(unsafe.Add(a, uint64(bo))) = G
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+8)) >= 1<<48 {
		panic(oob{})
	}
	Y = *(*int64)(unsafe.Add(a, uint64(w)))
	if guarded && uint64(Y+r) >= m.MaxMem || !guarded && uint64(Y+r)|(m.MemSize.Load()-uint64(Y+r+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(Y+r))) = s
	*(*int64)(unsafe.Add(a, uint64(aP))) = w
	*(*int64)(unsafe.Add(a, uint64(s))) = Y
	*(*int64)(unsafe.Add(a, uint64(w))) = s
	H = a3 + aQ
	if guarded && uint64(H) >= m.MaxMem || !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+8)) >= 1<<48 {
		panic(oob{})
	}
	Z = *(*int64)(unsafe.Add(a, uint64(H)))
	if guarded && uint64(Z+r) >= m.MaxMem || !guarded && uint64(Z+r)|(m.MemSize.Load()-uint64(Z+r+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(Z+r))) = G
	*(*int64)(unsafe.Add(a, uint64(bo))) = H
	*(*int64)(unsafe.Add(a, uint64(G))) = Z
	*(*int64)(unsafe.Add(a, uint64(H))) = G
	goto j
B:
	m.StepsLeft = b - 1
	Fn1492(m, cF)
	a = m.M
	b = m.StepsLeft
	goto f
C:
	if guarded && uint64(l0+48) >= m.MaxMem || !guarded && uint64(l0+48)|(m.MemSize.Load()-uint64(l0+48+8)) >= 1<<48 {
		panic(oob{})
	}
	cI = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if !guarded && m.MemSize.Load() < uint64(_consts[24]) {
		panic(oob{})
	}
	cJ = *(*int64)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	Fn5814(m, cI, cJ, 0)
	a = m.M
	b = m.StepsLeft
	goto D
E:
	m.StepsLeft = b - 1
	Fn1489(m, cK)
	a = m.M
	b = m.StepsLeft
	goto F
G:
	n = bA
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = n + 500
	if guarded && uint64(ae) >= m.MaxMem || !guarded && uint64(ae)|(m.MemSize.Load()-uint64(ae+1)) >= 1<<48 {
		panic(oob{})
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint64(ae))))
	if dQ&64 == 0 {
		goto e
	}
	af = n + 496
	if guarded && uint64(af) >= m.MaxMem || !guarded && uint64(af)|(m.MemSize.Load()-uint64(af+4)) >= 1<<48 {
		panic(oob{})
	}
	cd = *(*int32)(unsafe.Add(a, uint64(af)))
	ce = 2
	if uint32(cd-ce) < uint32(ce) {
		goto e
	}
	if cd != 0 {
		goto aq
	}
ar:
	*(*int32)(unsafe.Add(a, uint64(af))) = 1
	dR = int32(*(*uint8)(unsafe.Add(a, uint64(ae))))
	if dR&32 == 0 {
		goto e
	}
	if guarded && uint64(n+16) >= m.MaxMem || !guarded && uint64(n+16)|(m.MemSize.Load()-uint64(n+16+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, uint64(n+16)))
	if guarded && uint64(x+448) >= m.MaxMem || !guarded && uint64(x+448)|(m.MemSize.Load()-uint64(x+448+8)) >= 1<<48 {
		panic(oob{})
	}
	cN = *(*int64)(unsafe.Add(a, uint64(x+448)))
	if cN&2 != 0 {
		goto as
	}
e:
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+8)) >= 1<<48 {
		panic(oob{})
	}
	bE = *(*int64)(unsafe.Add(a, uint64(n)))
	if bE != a5 {
		n = bE
		goto ap
	}
	goto H
aq:
	bB = 0
	m.StepsLeft = b - 1
	Fn427(m, 652592, 1415, bB, bB)
	a = m.M
	b = m.StepsLeft
	goto ar
as:
	cO = 12071088
	bC = 0
	cP = m.G1
	if !guarded && m.MemSize.Load() < uint64(_consts[48]) {
		panic(oob{})
	}
	cQ = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[49])), base.Ui64(bC), base.Ui64(cP)))
	if cQ != bC {
		goto at
	}
au:
	if guarded && uint64(x+72) >= m.MaxMem || !guarded && uint64(x+72)|(m.MemSize.Load()-uint64(x+72+8)) >= 1<<48 {
		panic(oob{})
	}
	aR = *(*int64)(unsafe.Add(a, uint64(x+72)))
	y = aR + 168
	if guarded && uint64(y) >= m.MaxMem || !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+8)) >= 1<<48 {
		panic(oob{})
	}
	cR = *(*int64)(unsafe.Add(a, uint64(y)))
	if cR == y {
		goto av
	}
aw:
	cT = 12071088
	cU = 0
	bD = m.G1
	cV = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[49])), base.Ui64(bD), base.Ui64(cU)))
	if cV != bD {
		goto ax
	}
ay:
	goto e
at:
	m.StepsLeft = b - 1
	Fn1489(m, cO)
	a = m.M
	b = m.StepsLeft
	goto au
av:
	cS = 2265032
	ag = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, _consts[52])) = y
	if !guarded && uint64(aR+176)|(m.MemSize.Load()-uint64(aR+176+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aR+176))) = ag
	*(*int64)(unsafe.Add(a, uint64(y))) = 2265024
	if guarded && uint64(ag) >= m.MaxMem || !guarded && uint64(ag)|(m.MemSize.Load()-uint64(ag+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ag))) = y
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn1492(m, cT)
	a = m.M
	b = m.StepsLeft
	goto ay
I:
	aS = l0 + 200
	cW = *(*int64)(unsafe.Add(a, uint64(aS)))
	if l0 == 0 {
		goto b
	}
	if aS != cW {
		goto b
	}
	ah = *(*int64)(unsafe.Add(a, uint64(l0+104)))
	if ah != 0 {
		goto az
	}
aA:
	ai = *(*int64)(unsafe.Add(a, uint64(l0+96)))
	if ai == 0 {
		goto b
	}
	if guarded && uint64(ai - -64) >= m.MaxMem || !guarded && uint64(ai - -64)|(m.MemSize.Load()-uint64(ai - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	cY = *(*int64)(unsafe.Add(a, uint64(ai - -64)))
	if cY == 0 {
		goto b
	}
aB:
	cZ = 2264272
	aj = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, _consts[53])) = aS
	*(*int64)(unsafe.Add(a, uint64(l0+208))) = aj
	*(*int64)(unsafe.Add(a, uint64(l0+200))) = 2264264
	if guarded && uint64(aj) >= m.MaxMem || !guarded && uint64(aj)|(m.MemSize.Load()-uint64(aj+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aj))) = aS
	goto b
az:
	if guarded && uint64(ah - -64) >= m.MaxMem || !guarded && uint64(ah - -64)|(m.MemSize.Load()-uint64(ah - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	cX = *(*int64)(unsafe.Add(a, uint64(ah - -64)))
	if cX != 0 {
		goto aB
	}
	goto aA
J:
	if guarded && uint64(ak - -64) >= m.MaxMem || !guarded && uint64(ak - -64)|(m.MemSize.Load()-uint64(ak - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	c0 = *(*int64)(unsafe.Add(a, uint64(ak - -64)))
	if c0 != 0 {
		goto L
	}
	goto K
M:
	h = bF
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(h+500) >= m.MaxMem || !guarded && uint64(h+500)|(m.MemSize.Load()-uint64(h+500+1)) >= 1<<48 {
		panic(oob{})
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint64(h+500))))
	if dT&64 != 0 {
		goto aD
	}
aE:
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	bG = *(*int64)(unsafe.Add(a, uint64(h)))
	if bG != a7 {
		h = bG
		goto aC
	}
	goto N
aD:
	if guarded && uint64(h+496) >= m.MaxMem || !guarded && uint64(h+496)|(m.MemSize.Load()-uint64(h+496+4)) >= 1<<48 {
		panic(oob{})
	}
	dU = *(*int32)(unsafe.Add(a, uint64(h+496)))
	if dU != 3 {
		goto b
	}
	goto aE
O:
	bH = 0
	m.StepsLeft = b - 1
	Fn427(m, 652592, 1222, bH, bH)
	a = m.M
	b = m.StepsLeft
	goto b
P:
	d = bJ
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	bK = *(*int64)(unsafe.Add(a, uint64(d)))
	ao = d + 476
	if !guarded && uint64(ao)|(m.MemSize.Load()-uint64(ao+4)) >= 1<<48 {
		panic(oob{})
	}
	L = *(*int32)(unsafe.Add(a, uint64(ao)))
	if L&64 == 0 {
		goto a
	}
	if guarded && uint64(d-32) >= m.MaxMem || !guarded && uint64(d-32)|(m.MemSize.Load()-uint64(d-32+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, uint64(d-32)))
	if L&128 != 0 {
		goto aG
	}
	dV = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if dV != 0 {
		goto aH
	}
aI:
	au = *(*int64)(unsafe.Add(a, uint64(l0+352)))
	if au == 0 {
		goto d
	}
	if guarded && uint64(au+56) >= m.MaxMem || !guarded && uint64(au+56)|(m.MemSize.Load()-uint64(au+56+8)) >= 1<<48 {
		panic(oob{})
	}
	c7 = *(*int64)(unsafe.Add(a, uint64(au+56)))
	if L&256 == 0 {
		goto d
	}
	if c7&16 != 0 {
		goto k
	}
d:
	bS = d + 472
	dX = *(*int32)(unsafe.Add(a, uint64(bS)))
	if dX != 2 {
		goto aJ
	}
aK:
	*(*int32)(unsafe.Add(a, uint64(bS))) = 3
c:
	dY = *(*int32)(unsafe.Add(a, _consts[47]))
	if dY != 0 {
		goto aL
	}
	if c == 0 {
		goto a
	}
	if guarded && uint64(c+104) >= m.MaxMem || !guarded && uint64(c+104)|(m.MemSize.Load()-uint64(c+104+8)) >= 1<<48 {
		panic(oob{})
	}
	aD = *(*int64)(unsafe.Add(a, uint64(c+104)))
	if aD != 0 {
		goto aM
	}
aN:
	if guarded && uint64(c+96) >= m.MaxMem || !guarded && uint64(c+96)|(m.MemSize.Load()-uint64(c+96+8)) >= 1<<48 {
		panic(oob{})
	}
	aE = *(*int64)(unsafe.Add(a, uint64(c+96)))
	if aE == 0 {
		goto a
	}
	if guarded && uint64(aE - -64) >= m.MaxMem || !guarded && uint64(aE - -64)|(m.MemSize.Load()-uint64(aE - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	de = *(*int64)(unsafe.Add(a, uint64(aE - -64)))
	if de == 0 {
		goto a
	}
aO:
	if !guarded && uint64(c+448)|(m.MemSize.Load()-uint64(c+448+8)) >= 1<<48 {
		panic(oob{})
	}
	df = *(*int64)(unsafe.Add(a, uint64(c+448)))
	if df&32 != 0 {
		goto a
	}
	ba = c + 184
	bU = *(*int64)(unsafe.Add(a, uint64(ba)))
	if bU != ba {
		goto aP
	}
aQ:
	dg = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(c+448))), base.Ui64(int64(32))))
	aF = c + 200
	dh = *(*int64)(unsafe.Add(a, uint64(aF)))
	if dh != aF {
		goto aR
	}
	m.StepsLeft = b - 1
	di = Fn16291(m, c)
	a = m.M
	b = m.StepsLeft
	bX = g + 8
	aG = *(*int64)(unsafe.Add(a, uint64(bX)))
	*(*int64)(unsafe.Add(a, uint64(bX))) = aF
	*(*int64)(unsafe.Add(a, uint64(c+208))) = aG
	*(*int64)(unsafe.Add(a, uint64(aF))) = g
	if guarded && uint64(aG) >= m.MaxMem || !guarded && uint64(aG)|(m.MemSize.Load()-uint64(aG+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aG))) = aF
a:
	if bK != a6 {
		d = bK
		goto aF
	}
	goto Q
aG:
	*(*int32)(unsafe.Add(a, uint64(d+472))) = -1
	*(*int32)(unsafe.Add(a, uint64(ao))) = L & -65
	aT = d + 484
	cf = 1
	if !guarded && uint64(aT)|(m.MemSize.Load()-uint64(aT+4)) >= 1<<48 {
		panic(oob{})
	}
	cg = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(aT))), base.Ui32(cf)))
	if cg != cf {
		goto aS
	}
	if guarded && uint64(d-24) >= m.MaxMem || !guarded && uint64(d-24)|(m.MemSize.Load()-uint64(d-24+8)) >= 1<<48 {
		panic(oob{})
	}
	ap = *(*int64)(unsafe.Add(a, uint64(d-24)))
	u = 8
	bL = 16
	aq = d - bL
	if guarded && uint64(aq) >= m.MaxMem || !guarded && uint64(aq)|(m.MemSize.Load()-uint64(aq+8)) >= 1<<48 {
		panic(oob{})
	}
	ar = *(*int64)(unsafe.Add(a, uint64(aq)))
	if guarded && uint64(ap+u) >= m.MaxMem || !guarded && uint64(ap+u)|(m.MemSize.Load()-uint64(ap+u+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ap+u))) = ar
	if guarded && uint64(ar) >= m.MaxMem || !guarded && uint64(ar)|(m.MemSize.Load()-uint64(ar+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ar))) = ap
	bM = 290
	*(*int64)(unsafe.Add(a, uint64(aq))) = bM
	as = *(*int64)(unsafe.Add(a, uint64(d)))
	bN = d + u
	at = *(*int64)(unsafe.Add(a, uint64(bN)))
	if guarded && uint64(as+u) >= m.MaxMem || !guarded && uint64(as+u)|(m.MemSize.Load()-uint64(as+u+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(as+u))) = at
	if guarded && uint64(at) >= m.MaxMem || !guarded && uint64(at)|(m.MemSize.Load()-uint64(at+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(at))) = as
	*(*int64)(unsafe.Add(a, uint64(bN))) = bM
	a8 = d + bL
	m.StepsLeft = b - 1
	Fn10035(m, a8)
	a = m.M
	b = m.StepsLeft
	if a8 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn16290(m, a8)
	a = m.M
	b = m.StepsLeft
	goto c
aS:
	if 0 < cg {
		goto c
	}
	m.StepsLeft = b - 1
	Fn8760(m, aT, 3)
	a = m.M
	b = m.StepsLeft
	goto c
k:
	bO = d + 472
	dW = *(*int32)(unsafe.Add(a, uint64(bO)))
	if dW == 2 {
		goto d
	}
	if guarded && uint64(c+448) >= m.MaxMem || !guarded && uint64(c+448)|(m.MemSize.Load()-uint64(c+448+8)) >= 1<<48 {
		panic(oob{})
	}
	c8 = *(*int64)(unsafe.Add(a, uint64(c+448)))
	if c8&2 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint64(bO))) = -1
	*(*int32)(unsafe.Add(a, uint64(ao))) = L & -193
	aU = d + 484
	ch = 1
	if !guarded && uint64(aU)|(m.MemSize.Load()-uint64(aU+4)) >= 1<<48 {
		panic(oob{})
	}
	ci = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(aU))), base.Ui32(ch)))
	if ci != ch {
		goto aT
	}
	if guarded && uint64(d-24) >= m.MaxMem || !guarded && uint64(d-24)|(m.MemSize.Load()-uint64(d-24+8)) >= 1<<48 {
		panic(oob{})
	}
	av = *(*int64)(unsafe.Add(a, uint64(d-24)))
	v = 8
	bP = 16
	aw = d - bP
	if guarded && uint64(aw) >= m.MaxMem || !guarded && uint64(aw)|(m.MemSize.Load()-uint64(aw+8)) >= 1<<48 {
		panic(oob{})
	}
	ax = *(*int64)(unsafe.Add(a, uint64(aw)))
	if guarded && uint64(av+v) >= m.MaxMem || !guarded && uint64(av+v)|(m.MemSize.Load()-uint64(av+v+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(av+v))) = ax
	if guarded && uint64(ax) >= m.MaxMem || !guarded && uint64(ax)|(m.MemSize.Load()-uint64(ax+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ax))) = av
	bQ = 290
	*(*int64)(unsafe.Add(a, uint64(aw))) = bQ
	ay = *(*int64)(unsafe.Add(a, uint64(d)))
	bR = d + v
	az = *(*int64)(unsafe.Add(a, uint64(bR)))
	if guarded && uint64(ay+v) >= m.MaxMem || !guarded && uint64(ay+v)|(m.MemSize.Load()-uint64(ay+v+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ay+v))) = az
	if guarded && uint64(az) >= m.MaxMem || !guarded && uint64(az)|(m.MemSize.Load()-uint64(az+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(az))) = ay
	*(*int64)(unsafe.Add(a, uint64(bR))) = bQ
	a9 = d + bP
	m.StepsLeft = b - 1
	Fn10035(m, a9)
	a = m.M
	b = m.StepsLeft
	if a9 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn16290(m, a9)
	a = m.M
	b = m.StepsLeft
	goto c
aU:
	if L&256 == 0 {
		goto d
	}
	goto k
aH:
	if !guarded && uint64(l0+448)|(m.MemSize.Load()-uint64(l0+448+8)) >= 1<<48 {
		panic(oob{})
	}
	c6 = *(*int64)(unsafe.Add(a, uint64(l0+448)))
	if c6&2 != 0 {
		goto aU
	}
	goto aI
aT:
	if 0 < ci {
		goto c
	}
	m.StepsLeft = b - 1
	Fn8760(m, aU, 3)
	a = m.M
	b = m.StepsLeft
	goto c
aJ:
	bT = 0
	m.StepsLeft = b - 1
	Fn427(m, 652592, 1454, bT, bT)
	a = m.M
	b = m.StepsLeft
	goto aK
aL:
	z = c + 200
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+8)) >= 1<<48 {
		panic(oob{})
	}
	c9 = *(*int64)(unsafe.Add(a, uint64(z)))
	if c == 0 {
		goto a
	}
	if z != c9 {
		goto a
	}
	if guarded && uint64(c+104) >= m.MaxMem || !guarded && uint64(c+104)|(m.MemSize.Load()-uint64(c+104+8)) >= 1<<48 {
		panic(oob{})
	}
	aA = *(*int64)(unsafe.Add(a, uint64(c+104)))
	if aA != 0 {
		goto aV
	}
aW:
	if guarded && uint64(c+96) >= m.MaxMem || !guarded && uint64(c+96)|(m.MemSize.Load()-uint64(c+96+8)) >= 1<<48 {
		panic(oob{})
	}
	aB = *(*int64)(unsafe.Add(a, uint64(c+96)))
	if aB == 0 {
		goto a
	}
	if guarded && uint64(aB - -64) >= m.MaxMem || !guarded && uint64(aB - -64)|(m.MemSize.Load()-uint64(aB - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	db = *(*int64)(unsafe.Add(a, uint64(aB - -64)))
	if db == 0 {
		goto a
	}
aX:
	dc = 2264272
	aC = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, _consts[53])) = z
	if !guarded && uint64(c+208)|(m.MemSize.Load()-uint64(c+208+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+208))) = aC
	*(*int64)(unsafe.Add(a, uint64(z))) = 2264264
	if guarded && uint64(aC) >= m.MaxMem || !guarded && uint64(aC)|(m.MemSize.Load()-uint64(aC+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aC))) = z
	goto a
aV:
	if guarded && uint64(aA - -64) >= m.MaxMem || !guarded && uint64(aA - -64)|(m.MemSize.Load()-uint64(aA - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	da = *(*int64)(unsafe.Add(a, uint64(aA - -64)))
	if da != 0 {
		goto aX
	}
	goto aW
aM:
	if guarded && uint64(aD - -64) >= m.MaxMem || !guarded && uint64(aD - -64)|(m.MemSize.Load()-uint64(aD - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	dd = *(*int64)(unsafe.Add(a, uint64(aD - -64)))
	if dd != 0 {
		goto aO
	}
	goto aN
aP:
	i = bU
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(i+500) >= m.MaxMem || !guarded && uint64(i+500)|(m.MemSize.Load()-uint64(i+500+1)) >= 1<<48 {
		panic(oob{})
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint64(i+500))))
	if dZ&64 != 0 {
		goto aZ
	}
a0:
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
		panic(oob{})
	}
	bV = *(*int64)(unsafe.Add(a, uint64(i)))
	if bV != ba {
		i = bV
		goto aY
	}
	goto aQ
aZ:
	if guarded && uint64(i+496) >= m.MaxMem || !guarded && uint64(i+496)|(m.MemSize.Load()-uint64(i+496+4)) >= 1<<48 {
		panic(oob{})
	}
	d0 = *(*int32)(unsafe.Add(a, uint64(i+496)))
	if d0 != 3 {
		goto a
	}
	goto a0
aR:
	bW = 0
	m.StepsLeft = b - 1
	Fn427(m, 652592, 1222, bW, bW)
	a = m.M
	b = m.StepsLeft
	goto a
R:
	m.StepsLeft = b - 1
	Fn1492(m, dj)
	a = m.M
	b = m.StepsLeft
	goto S
T:
	m.StepsLeft = b - 1
	Fn1489(m, dm)
	a = m.M
	b = m.StepsLeft
	goto U
V:
	aV = b0 + 176
	if !guarded && uint64(aV)|(m.MemSize.Load()-uint64(aV+8)) >= 1<<48 {
		panic(oob{})
	}
	aH = *(*int64)(unsafe.Add(a, uint64(aV)))
	if guarded && uint64(I+8) >= m.MaxMem || !guarded && uint64(I+8)|(m.MemSize.Load()-uint64(I+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(I+8))) = aH
	if guarded && uint64(aH) >= m.MaxMem || !guarded && uint64(aH)|(m.MemSize.Load()-uint64(aH+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aH))) = I
	*(*int64)(unsafe.Add(a, uint64(A))) = A
	*(*int64)(unsafe.Add(a, uint64(aV))) = A
	b1 = l0 + 72
	aW = *(*int64)(unsafe.Add(a, uint64(b1)))
	B = 192
	if guarded && uint64(aW+B) >= m.MaxMem || !guarded && uint64(aW+B)|(m.MemSize.Load()-uint64(aW+B+8)) >= 1<<48 {
		panic(oob{})
	}
	dp = *(*int64)(unsafe.Add(a, uint64(aW+B)))
	m.StepsLeft = b - 1
	Fn3483(m, dp)
	a = m.M
	b = m.StepsLeft
	aX = *(*int64)(unsafe.Add(a, uint64(b1)))
	if guarded && uint64(aX+B) >= m.MaxMem || !guarded && uint64(aX+B)|(m.MemSize.Load()-uint64(aX+B+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aX+B))) = 0
	goto W
X:
	m.StepsLeft = b - 1
	Fn1492(m, dq)
	a = m.M
	b = m.StepsLeft
	goto Y
Z:
	dt = 12071088
	b3 = 0
	du = m.G1
	dv = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[49])), base.Ui64(b3), base.Ui64(du)))
	if dv != b3 {
		goto a1
	}
a2:
	d2 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[54])), base.Ui32(int32(1))))
	dw = 2265024
	J = *(*int64)(unsafe.Add(a, _consts[55]))
	if J != dw {
		goto a3
	}
a4:
	dz = 12071088
	dA = 0
	b5 = m.G1
	dB = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[49])), base.Ui64(b5), base.Ui64(dA)))
	if dB != b5 {
		goto a5
	}
a6:
	dC = *(*int64)(unsafe.Add(a, _consts[56]))
	b6 = 2265056
	dD = m.G0
	o = dD - 16
	m.G0 = o
	cj = m.G2
	m.G2 = 0
	dE = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, _consts[57])), base.Ui64(int64(1))))
	if base.I32_wrap_i64(dE)&1 != 0 {
		goto l
	}
	bb = *(*int64)(unsafe.Add(a, _consts[57]))
	if bb&4 != 0 {
		goto m
	}
	if bb&2097120 == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn725(m, o+4, bb)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+8)) >= 1<<48 {
		panic(oob{})
	}
	d3 = *(*int32)(unsafe.Add(a, uint64(o)+4))
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+16)) >= 1<<48 {
		panic(oob{})
	}
	dF = int64(*(*uint32)(unsafe.Add(a, uint64(o)+12)))
	dG = int64(*(*uint32)(unsafe.Add(a, uint64(o)+8)))
	m.StepsLeft = b - 1
	Fn726(m, b6, d3, dF|dG<<5)
	a = m.M
	b = m.StepsLeft
l:
	if cj != 1 {
		goto n
	}
	aY = m.G3
	if guarded && uint64(aY) >= m.MaxMem || !guarded && uint64(aY)|(m.MemSize.Load()-uint64(aY+4)) >= 1<<48 {
		panic(oob{})
	}
	d4 = *(*int32)(unsafe.Add(a, uint64(aY)))
	if d4 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
a7:
	m.G0 = o + 16
	goto aa
a1:
	m.StepsLeft = b - 1
	Fn1489(m, dt)
	a = m.M
	b = m.StepsLeft
	goto a2
a3:
	dx = 2265032
	aI = *(*int64)(unsafe.Add(a, _consts[52]))
	dy = 2265048
	aJ = *(*int64)(unsafe.Add(a, _consts[58]))
	if guarded && uint64(J+8) >= m.MaxMem || !guarded && uint64(J+8)|(m.MemSize.Load()-uint64(J+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(J+8))) = aJ
	if guarded && uint64(aJ) >= m.MaxMem || !guarded && uint64(aJ)|(m.MemSize.Load()-uint64(aJ+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aJ))) = J
	if guarded && uint64(aI) >= m.MaxMem || !guarded && uint64(aI)|(m.MemSize.Load()-uint64(aI+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aI))) = 2265040
	b4 = 2265024
	*(*int64)(unsafe.Add(a, _consts[55])) = b4
	*(*int64)(unsafe.Add(a, _consts[58])) = aI
	*(*int64)(unsafe.Add(a, _consts[52])) = b4
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn1492(m, dz)
	a = m.M
	b = m.StepsLeft
	goto a6
m:
	m.StepsLeft = b - 1
	Fn727(m, 16, dC, b6)
	a = m.M
	b = m.StepsLeft
	goto l
n:
	m.G2 = cj
	goto a7
ac:
	m.StepsLeft = b - 1
	Fn227(m, aL)
	a = m.M
	b = m.StepsLeft
	goto ad
}
func Fn10146(m *base.Module, l0 int64, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, Q, ar, R, S, T, U, as, V, W, X, x, y, at, au, Y int32
	var Z, av, aa, ab, n, aw, ax, ac, ay, az, aA, aB, aC, aD, aE, ad int32
	var aF, aG, ae, k, I int32
	var af, aH, e, g, aI, aJ, h, aK, aL, ag, z, aM, aN, A, aO, B int64
	var aP, aQ, o, ah, d, ai, C, J, D, p, i, aj, q, r, ak, s int64
	var al, t, K, aR, aS, aT, am, aU, aV, c, E, j, F, l, L, an int64
	var N, aW, ao, aX, u, aY, v, aZ, a0, G, w, a1, f, ap, a2, O int64
	var a3, a4, H, a5, aq, a6 int64
	_, _, _, _, _, _, _ = ay, az, aS, aW, aX, aY, aZ
	P = l1
	af = 0
	Q = 0
	aH = m.G0
	e = aH - 16
	m.G0 = e
	g = l0 + 144
	aI = m.G1
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	aJ = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(g))), base.Ui64(af), base.Ui64(aI)))
	if aJ != af {
		goto j
	}
k:
	if guarded && uint64(l0+72) >= m.MaxMem || !guarded && uint64(l0+72)|(m.MemSize.Load()-uint64(l0+72+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(l0+72)))
	if guarded && uint64(h+208) >= m.MaxMem || !guarded && uint64(h+208)|(m.MemSize.Load()-uint64(h+208+1)) >= 1<<48 {
		panic(oob{})
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint64(h+208))))
	if ar&1 != 0 {
		k = Q
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint64(l0+104)))
	if aK != 0 {
		goto l
	}
	x = 0
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+15)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e)+11)) = x
	*(*uint16)(unsafe.Add(a, uint64(e)+9)) = uint16(x)
	*(*uint8)(unsafe.Add(a, uint64(e)+8)) = uint8(P)
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e)+15)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint64(e))) = l0
	aR = *(*int64)(unsafe.Add(a, uint64(l0+96)))
	m.StepsLeft = b - 1
	y = Fn10111(m, aR, e, 4864)
	a = m.M
	b = m.StepsLeft
	if P == x {
		k = y
		goto a
	}
	if y != 0 {
		k = y
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint64(e)+10)))
	if at&1 == 0 {
		k = y
		goto a
	}
	if l0 == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	aS = Fn16291(m, l0)
	a = m.M
	b = m.StepsLeft
m:
	aT = 0
	am = m.G1
	aU = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(g))), base.Ui64(am), base.Ui64(aT)))
	if aU != am {
		goto n
	}
o:
	if !guarded && m.MemSize.Load() < uint64(_consts[59]) {
		panic(oob{})
	}
	aV = *(*int64)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	c = Fn3508(m, aV, 3520, 96)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	Fn3483(m, c)
	a = m.M
	b = m.StepsLeft
	ae = 0
r:
	if ae != 0 {
		I = 0
		goto c
	}
	if l0 != 0 {
		goto s
	}
t:
	I = 2
c:
	m.G0 = e + 16
	m.StepsLeft = b
	return I
j:
	m.StepsLeft = b - 1
	Fn1489(m, g)
	a = m.M
	b = m.StepsLeft
	goto k
a:
	a5 = 0
	aq = m.G1
	a6 = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(g))), base.Ui64(aq), base.Ui64(a5)))
	if a6 != aq {
		goto u
	}
v:
	I = k
	goto c
w:
	*(*int64)(unsafe.Add(a, uint64(l0+104))) = 0
	k = Q
	goto a
l:
	if h == 0 {
		goto x
	}
	if guarded && uint64(h+72) >= m.MaxMem || !guarded && uint64(h+72)|(m.MemSize.Load()-uint64(h+72+8)) >= 1<<48 {
		panic(oob{})
	}
	aL = *(*int64)(unsafe.Add(a, uint64(h+72)))
	if base.B2i32(aL != 0) != 0 {
		k = 1
		goto a
	}
x:
	m.StepsLeft = b - 1
	Fn10120(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	ag = l0 + 104
	z = *(*int64)(unsafe.Add(a, uint64(ag)))
	if guarded && uint64(z+136) >= m.MaxMem || !guarded && uint64(z+136)|(m.MemSize.Load()-uint64(z+136+8)) >= 1<<48 {
		panic(oob{})
	}
	aM = *(*int64)(unsafe.Add(a, uint64(z+136)))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	aN = *(*int64)(unsafe.Add(a, uint64(l0)))
	m.StepsLeft = b - 1
	R = Fn5866(m, aM, l0, aN)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		goto y
	}
	T = R
z:
	m.StepsLeft = b - 1
	Fn10120(m, l0, 7)
	a = m.M
	b = m.StepsLeft
	X = T
A:
	if X != 0 {
		goto w
	}
	k = 1
	goto a
B:
	m.StepsLeft = b - 1
	Fn1488(m, 12070968)
	a = m.M
	b = m.StepsLeft
	o = l0 + 168
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+8)) >= 1<<48 {
		panic(oob{})
	}
	ah = *(*int64)(unsafe.Add(a, uint64(o)))
	if ah != o {
		goto C
	}
D:
	if !guarded && uint64(l0+216)|(m.MemSize.Load()-uint64(l0+216+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0+216))) = 1
	m.StepsLeft = b - 1
	Fn1491(m, 12070968)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn10143(m, l0)
	a = m.M
	b = m.StepsLeft
	X = 0
	goto A
y:
	A = *(*int64)(unsafe.Add(a, uint64(ag)))
	if guarded && uint64(A+136) >= m.MaxMem || !guarded && uint64(A+136)|(m.MemSize.Load()-uint64(A+136+8)) >= 1<<48 {
		panic(oob{})
	}
	aO = *(*int64)(unsafe.Add(a, uint64(A+136)))
	m.StepsLeft = b - 1
	S = Fn5866(m, l0, aO, 655597)
	a = m.M
	b = m.StepsLeft
	if S == 0 {
		goto B
	}
	B = *(*int64)(unsafe.Add(a, uint64(l0+104)))
	if guarded && uint64(B+136) >= m.MaxMem || !guarded && uint64(B+136)|(m.MemSize.Load()-uint64(B+136+8)) >= 1<<48 {
		panic(oob{})
	}
	aP = *(*int64)(unsafe.Add(a, uint64(B+136)))
	aQ = *(*int64)(unsafe.Add(a, uint64(l0)))
	m.StepsLeft = b - 1
	Fn5867(m, aP, aQ)
	a = m.M
	b = m.StepsLeft
	T = S
	goto z
C:
	d = ah
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	ai = *(*int64)(unsafe.Add(a, uint64(d)))
	C = d + 476
	if !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+4)) >= 1<<48 {
		panic(oob{})
	}
	U = *(*int32)(unsafe.Add(a, uint64(C)))
	if U&64 == 0 {
		goto b
	}
	J = d + 472
	as = *(*int32)(unsafe.Add(a, uint64(J)))
	if as != 1 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint64(J))) = 2
b:
	if ai != o {
		d = ai
		goto E
	}
	goto D
F:
	*(*int32)(unsafe.Add(a, uint64(J))) = -1
	*(*int32)(unsafe.Add(a, uint64(C))) = U & -65
	D = d + 484
	V = 1
	if !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+4)) >= 1<<48 {
		panic(oob{})
	}
	W = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(D))), base.Ui32(V)))
	if W != V {
		goto G
	}
	if guarded && uint64(d-24) >= m.MaxMem || !guarded && uint64(d-24)|(m.MemSize.Load()-uint64(d-24+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, uint64(d-24)))
	i = 8
	aj = 16
	q = d - aj
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(a, uint64(q)))
	if guarded && uint64(p+i) >= m.MaxMem || !guarded && uint64(p+i)|(m.MemSize.Load()-uint64(p+i+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(p+i))) = r
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(r))) = p
	ak = 290
	*(*int64)(unsafe.Add(a, uint64(q))) = ak
	s = *(*int64)(unsafe.Add(a, uint64(d)))
	al = d + i
	t = *(*int64)(unsafe.Add(a, uint64(al)))
	if guarded && uint64(s+i) >= m.MaxMem || !guarded && uint64(s+i)|(m.MemSize.Load()-uint64(s+i+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(s+i))) = t
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(t))) = s
	*(*int64)(unsafe.Add(a, uint64(al))) = ak
	K = d + aj
	m.StepsLeft = b - 1
	Fn10035(m, K)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn16290(m, K)
	a = m.M
	b = m.StepsLeft
	goto b
G:
	if 0 < W {
		goto b
	}
	m.StepsLeft = b - 1
	Fn8760(m, D, 3)
	a = m.M
	b = m.StepsLeft
	goto b
n:
	m.StepsLeft = b - 1
	Fn1492(m, g)
	a = m.M
	b = m.StepsLeft
	goto o
H:
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c))) = c
	E = c + 8
	if !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(E))) = c
	j = c + 16
	if !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(j))) = j
	F = c + 24
	if !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(F))) = j
	l = c + 32
	if !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l))) = 4503599625273344
	if !guarded && uint64(c+88)|(m.MemSize.Load()-uint64(c+88+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+88))) = 1725480
	*(*int64)(unsafe.Add(a, uint64(c+80))) = l0
	*(*int64)(unsafe.Add(a, uint64(c+72))) = 4865
	*(*int64)(unsafe.Add(a, uint64(c+56))) = 883
	L = c + 40
	*(*int64)(unsafe.Add(a, uint64(L))) = L
	*(*int64)(unsafe.Add(a, uint64(c+48))) = L
	an = 11867248
	Y = 0
	Z = m.G2
	m.G2 = Y
	av = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if av == Y {
		goto I
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[62]) {
		panic(oob{})
	}
	n = *(*int32)(unsafe.Add(a, _consts[63]))
	if int32(uint32(n)>>16) == n&65535 {
		goto J
	}
K:
	m.StepsLeft = b - 1
	Fn228(m, an)
	a = m.M
	b = m.StepsLeft
d:
	N = base.I64_extend_i32_u(Z)
L:
	*(*int64)(unsafe.Add(a, uint64(c))) = 1725480
	aW = 1725456
	ao = *(*int64)(unsafe.Add(a, _consts[64]))
	if guarded && uint64(c - -64) >= m.MaxMem || !guarded && uint64(c - -64)|(m.MemSize.Load()-uint64(c - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c - -64))) = ao
	aX = 1725488
	u = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, _consts[65])) = c
	*(*int64)(unsafe.Add(a, uint64(E))) = u
	*(*int64)(unsafe.Add(a, _consts[64])) = ao + 1
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(u))) = c
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if ax&1 != 0 {
		goto M
	}
N:
	aZ = 0
	ac = 1
	ay = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[67])), base.Ui32(ac)))
	a0 = 11867248
	if !guarded && m.MemSize.Load() < uint64(_consts[68]) {
		panic(oob{})
	}
	az = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[63]), 65535, base.Ui32(ac)))
	aA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[6]))))
	if aA != 0 {
		goto O
	}
P:
	if N != 1 {
		goto e
	}
	G = m.G3
	if guarded && uint64(G) >= m.MaxMem || !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+4)) >= 1<<48 {
		panic(oob{})
	}
	aB = *(*int32)(unsafe.Add(a, uint64(G)))
	if aB == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
Q:
	if !guarded && m.MemSize.Load() < uint64(_consts[69]) {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, _consts[70]))
	a1 = m.G0
	f = a1 - 16
	m.G0 = f
	if guarded && uint64(w+256) >= m.MaxMem || !guarded && uint64(w+256)|(m.MemSize.Load()-uint64(w+256+1)) >= 1<<48 {
		panic(oob{})
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint64(w+256))))
	if aC&2 != 0 {
		goto f
	}
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if aD != 0 {
		goto f
	}
	aE = 1
	*(*uint8)(unsafe.Add(a, _consts[71])) = uint8(aE)
	ap = 0
	m.StepsLeft = b - 1
	Fn427(m, 157709, 2575, ap, ap)
	a = m.M
	b = m.StepsLeft
f:
	ad = m.G2
	m.G2 = 0
	a2 = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(l))), base.Ui64(int64(1))))
	if base.I32_wrap_i64(a2)&1 != 0 {
		goto g
	}
	O = *(*int64)(unsafe.Add(a, uint64(l)))
	if O&4 != 0 {
		goto h
	}
	if O&2097120 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn725(m, f+4, O)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	aF = *(*int32)(unsafe.Add(a, uint64(f)+4))
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+16)) >= 1<<48 {
		panic(oob{})
	}
	a3 = int64(*(*uint32)(unsafe.Add(a, uint64(f)+12)))
	a4 = int64(*(*uint32)(unsafe.Add(a, uint64(f)+8)))
	m.StepsLeft = b - 1
	Fn726(m, l, aF, a3|a4<<5)
	a = m.M
	b = m.StepsLeft
g:
	if ad != 1 {
		goto i
	}
	H = m.G3
	if guarded && uint64(H) >= m.MaxMem || !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+4)) >= 1<<48 {
		panic(oob{})
	}
	aG = *(*int32)(unsafe.Add(a, uint64(H)))
	if aG == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
R:
	m.G0 = f + 16
	ae = 1
	goto r
p:
	if !guarded && m.MemSize.Load() < uint64(_consts[63]) {
		panic(oob{})
	}
	au = *(*int32)(unsafe.Add(a, _consts[67]))
	if au < 32769 {
		goto H
	}
	goto q
I:
	if !guarded && m.MemSize.Load() < uint64(_consts[62]) {
		panic(oob{})
	}
	aa = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[63])), base.Ui32(int32(65536))))
	ab = int32(uint32(aa) >> 16)
	if ab == aa&65535 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn226(m, an, ab)
	a = m.M
	b = m.StepsLeft
	N = base.I64_extend_i32_u(Z)
	goto L
J:
	aw = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[63])), base.Ui32(n), base.Ui32(n+65536)))
	if aw == n {
		goto d
	}
	goto K
M:
	aY = 1725472
	v = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint64(F))) = v
	*(*int64)(unsafe.Add(a, uint64(j))) = 1725464
	*(*int64)(unsafe.Add(a, _consts[72])) = j
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(v))) = j
	goto N
O:
	m.StepsLeft = b - 1
	Fn227(m, a0)
	a = m.M
	b = m.StepsLeft
	goto P
e:
	m.G2 = base.I32_wrap_i64(N)
	goto Q
h:
	m.StepsLeft = b - 1
	Fn727(m, 16, w, l)
	a = m.M
	b = m.StepsLeft
	goto g
i:
	m.G2 = ad
	goto R
s:
	m.StepsLeft = b - 1
	Fn16290(m, l0)
	a = m.M
	b = m.StepsLeft
	goto t
u:
	m.StepsLeft = b - 1
	Fn1492(m, g)
	a = m.M
	b = m.StepsLeft
	goto v
}
func Fn10383(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var gP, ct, cu, gQ, lo, lp, aV, lq, aW, lr, c, aX, e, d, gR, aY int64
	var gS, gT, eI, aZ, dT, dU, dV, gU, gV, gW, dW, f, gX, C, dX, gY int64
	var s, bh, dY, dZ, gZ, bi, t, g0, U, cv, ls, a0, eJ, u, eK, g1 int64
	var eL, cw, lt, lu, g2, V, g3, g4, d0, g5, g6, cx, g7, cy, eM, d1 int64
	var bj, cz, g8, g9, cA, ha, bk, d2, hb, cB, cC, lv, hc, hd, eN, d3 int64
	var W, a1, lw, he, eO, cD, bl, cE, hf, hg, eP, bm, bn, bo, bp, hh int64
	var hi, hj, eQ, X, aD, hk, D, Y, hl, Z, bq, eR, eS, hm, cF, q int64
	var cG, hn, ho, cH, E, cI, d4, cJ, cK, cL, lx, ly, cM, lz, lA, a2 int64
	var hp, l, br, aE, lB, eT, eU, hq, cN, hr, eV, hs, bs, ht, hu, d5 int64
	var hv, bt, v, hw, aa, cO, lC, w, eW, a3, eX, hx, eY, cP, lD, lE int64
	var hy, aF, hz, hA, d6, hB, hC, cQ, hD, cR, eZ, d7, bu, cS, hE, hF int64
	var cT, hG, bv, d8, hH, cU, cV, lF, hI, hJ, e0, d9, ab, a4, lG, hK int64
	var e1, cW, bw, cX, hL, hM, e2, bx, by, bz, bA, hN, hO, hP, e3, ac int64
	var aG, hQ, F, ad, hR, ae, bB, e4, e5, hS, cY, r, cZ, hT, hU, c0 int64
	var G, c1, ea, c2, c3, c4, lH, lI, c5, lJ, lK, bC, hV, n, bD, aH int64
	var lL, e6, e7, hW, c6, hX, e8, hY, bE, hZ, h0, eb, h1, aI, ec, h2 int64
	var h3, h4, h5, h6, a5, h7, h8, x, h9, af, c7, lM, a6, e9, y, fa int64
	var ia, fb, c8, lN, lO, ed, aJ, ee, c9, ib, ef, da, ic, db, dc, fc int64
	var eg, bF, dd, id, ie, de, ig, bG, eh, ih, df, dg, lP, ii, ij, ag int64
	var ei, a7, ik, il, a8, lQ, im, in, fd, dh, io, aK, ip, bH, di, iq int64
	var ir, fe, bI, bJ, bK, bL, is, it, iu, ff, ah, aL, iv, H, ai, iw int64
	var aj, bM, fg, ix, bN, bO, dj, iy, iz, fh, bP, bQ, bR, bS, iA, iB int64
	var iC, fi, ak, aM, iD, I, al, iE, am, bT, fj, iF, iG, fk, dk, bU int64
	var dl, iH, iI, fl, bV, bW, bX, bY, iJ, iK, iL, fm, an, aN, iM, J int64
	var ao, iN, ap, bZ, fn, iO, j, b0, dm, iP, ej, g, ek, iQ, fo, dn int64
	var K, do, el, dp, dq, dr, lR, lS, ds, lT, lU, L, b1, iR, iS, o int64
	var b2, aO, lV, fp, fq, dt, iT, iU, fr, b3, iV, iW, iX, em, iY, aP int64
	var en, iZ, i0, i1, i2, a9, i3, i4, z, aq, i5, du, lW, A, fs, ba int64
	var ft, i6, fu, dv, lX, lY, eo, bb, ep, dw, i7, eq, dx, i8, dy, dz int64
	var fv, er, b4, dA, i9, ja, dB, jb, b5, es, jc, dC, dD, lZ, jd, je int64
	var ar, bc, et, jf, jg, bd, l3, jh, ji, fw, dE, jj, aQ, jk, b6, dF int64
	var jl, jm, fx, b7, b8, b9, ca, jn, jo, jp, fy, as, aR, jq, N, at int64
	var jr, au, cb, fz, js, cc, cd, dG, jt, ju, fA, ce, cf, cg, ch, jv int64
	var jw, jx, fB, av, aS, jy, O, aw, jz, ax, ci, fC, jA, jB, fD, dH int64
	var cj, dI, jC, jD, fE, ck, cl, cm, cn, jE, jF, jG, fF, ay, aT, jH int64
	var P, az, jI, aA, co, fG, jJ, k, cp, dJ, jK, eu, h, ev, jL, fH int64
	var dK, Q, dL, ew, dM, dN, dO, l4, l5, dP, l6, l7, aB, cq, jM, jN int64
	var p, cr, aU, l8, fI, fJ, dQ, jO, jP, fK, cs, jQ, jR, jS, jT, jU int64
	var jV, dR int64
	var i, l9, ma, mb, mc, B, be, jW, md, fL, ex, ey, jX, jY, jZ, j0 int32
	var j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, fM, fN, R, kc, fO int32
	var kd, ez, dS, aC, ke, fP, fQ, kf, fR, me, mf, mg, mh, mi, eA, mj int32
	var mk, kg, kh, ki, fS, kj, ml, kk, mm, mn, mo, mp, fT, fU, fV, fW int32
	var kl, mq, mr, ms, mt, mu, mv, km, fX, kn, mw, fY, ko, fZ, f0, kp int32
	var mx, my, mz, mA, mB, mC, mD, mE, f1, f2, kq, f3, mF, mG, mH, mI int32
	var mJ, eB, mK, mL, kr, ks, kt, f4, ku, mM, kv, mN, mO, mP, mQ, f5 int32
	var f6, f7, f8, kw, mR, mS, mT, mU, mV, mW, kx, f9, ky, mX, ga, kz int32
	var gb, gc, kA, mY, mZ, m0, m1, m2, m3, m4, m5, S, m6, gd, ge, kB int32
	var gf, m7, m8, m9, na, nb, nc, eC, nd, ne, kC, kD, kE, gg, kF, nf int32
	var kG, ng, nh, ni, nj, gh, gi, gj, gk, kH, nk, nl, nm, nn, no, np int32
	var kI, kJ, nq, nr, ns, nt, gl, gm, gn, gp, kK, nu, nv, nw, nx, ny int32
	var nz, kL, nA, nB, nC, nD, gq, gr, gs, gt, kM, nE, nF, nG, nH, nI int32
	var nJ, bf, kN, kO, nK, eD, kP, kQ, kR, kS, kT, kU, kV, gu, kW, gv int32
	var eE, kX, nL, nM, nN, nO, nP, nQ, nR, nS, nT, gw, gx, kY, gy, nU int32
	var nV, nW, nX, nY, nZ, eF, n0, n1, kZ, k0, k1, gz, k2, n2, k3, n3 int32
	var n4, n5, n6, gA, gB, gC, gD, k4, n7, n8, n9, oa, ob, oc, k5, k6 int32
	var od, oe, of, og, gE, gF, gG, gH, k7, oh, oi, oj, ok, ol, om, k8 int32
	var on, oo, op, oq, gI, gJ, gK, gL, k9, or, os, ot, ou, ov, ow, bg int32
	var la, lb, ox, eG, lc, ld, le, lf, lg, lh, li, gM, lj, gN, eH, lk int32
	var oy, oz, oA, oB, oC, oD, oE, oF, oG, T, ll, lm, oH, ln, gO int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mm, mn, mo, mp, mN, mO, mP, mQ, m8, ng, nh, ni, nj, nq, nr, ns
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nt, nA, nB, nC, nD, nN, nV, n3, n4, n5, n6, od, oe, of, og, on
	_, _, _, _ = oo, op, oq, oA
	gP = 0
	i = 0
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	ct = *(*int64)(unsafe.Add(a, uint64(l1)))
	cu = ct + 16
	if guarded && uint64(cu) >= m.MaxMem || !guarded && uint64(cu)|(m.MemSize.Load()-uint64(cu+8)) >= 1<<48 {
		panic(oob{})
	}
	gQ = *(*int64)(unsafe.Add(a, uint64(cu)))
	if gQ == gP {
		goto T
	}
	aW = 24
	if guarded && uint64(l0+aW) >= m.MaxMem || !guarded && uint64(l0+aW)|(m.MemSize.Load()-uint64(l0+aW+8)) >= 1<<48 {
		panic(oob{})
	}
	lr = *(*int64)(unsafe.Add(a, uint64(l0+aW)))
	base.MemoryCopy64(m, gQ, lr, int64(16416))
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, uint64(l2)))
	aX = 16
	if !guarded && uint64(l2+aX)|(m.MemSize.Load()-uint64(l2+aX+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, uint64(l2+aX)))
	B = *(*int32)(unsafe.Add(a, uint64(l2+8)))
	if !guarded && uint64(l2+aW)|(m.MemSize.Load()-uint64(l2+aW+4)) >= 1<<48 {
		panic(oob{})
	}
	be = *(*int32)(unsafe.Add(a, uint64(l2+aW)))
	if guarded && uint64(l0+aX) >= m.MaxMem || !guarded && uint64(l0+aX)|(m.MemSize.Load()-uint64(l0+aX+4)) >= 1<<48 {
		panic(oob{})
	}
	jW = *(*int32)(unsafe.Add(a, uint64(l0+aX)))
	d = *(*int64)(unsafe.Add(a, uint64(cu)))
	if guarded && uint64(d+16388) >= m.MaxMem || !guarded && uint64(d+16388)|(m.MemSize.Load()-uint64(d+16388+4)) >= 1<<48 {
		panic(oob{})
	}
	md = *(*int32)(unsafe.Add(a, uint64(d+16388)))
	if md == 0 {
		goto U
	}
	jV = l2
	ln = i
V:
	dR = jV
	gO = ln
W:
	if gO == 0 {
		goto X
	}
	if guarded && uint64(dR+24) >= m.MaxMem || !guarded && uint64(dR+24)|(m.MemSize.Load()-uint64(dR+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dR+24))) = base.I64_extend_i32_s(gO)
	m.StepsLeft = b
	return 0
T:
	if guarded && uint64(ct) >= m.MaxMem || !guarded && uint64(ct)|(m.MemSize.Load()-uint64(ct+8)) >= 1<<48 {
		panic(oob{})
	}
	lo = *(*int64)(unsafe.Add(a, uint64(ct)))
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+8)) >= 1<<48 {
		panic(oob{})
	}
	lp = *(*int64)(unsafe.Add(a, uint64(l2)))
	aV = 16
	if !guarded && uint64(l2+aV)|(m.MemSize.Load()-uint64(l2+aV+8)) >= 1<<48 {
		panic(oob{})
	}
	lq = *(*int64)(unsafe.Add(a, uint64(l2+aV)))
	l9 = *(*int32)(unsafe.Add(a, uint64(l2+8)))
	if !guarded && uint64(l2+24)|(m.MemSize.Load()-uint64(l2+24+4)) >= 1<<48 {
		panic(oob{})
	}
	ma = *(*int32)(unsafe.Add(a, uint64(l2+24)))
	if guarded && uint64(l0+aV) >= m.MaxMem || !guarded && uint64(l0+aV)|(m.MemSize.Load()-uint64(l0+aV+4)) >= 1<<48 {
		panic(oob{})
	}
	mb = *(*int32)(unsafe.Add(a, uint64(l0+aV)))
	m.StepsLeft = b - 1
	mc = Fn8854(m, lo, lp, lq, l9, ma, mb)
	a = m.M
	b = m.StepsLeft
	dR = l2
	gO = mc
	goto W
U:
	if !guarded && uint64(d+16392)|(m.MemSize.Load()-uint64(d+16392+8)) >= 1<<48 {
		panic(oob{})
	}
	gR = *(*int64)(unsafe.Add(a, uint64(d+16392)))
	if !guarded && uint64(d+16408)|(m.MemSize.Load()-uint64(d+16408+4)) >= 1<<48 {
		panic(oob{})
	}
	fL = *(*int32)(unsafe.Add(a, uint64(d+16408)))
	aY = gR + base.I64_extend_i32_u(fL)
	if guarded && uint64(d+16384) >= m.MaxMem || !guarded && uint64(d+16384)|(m.MemSize.Load()-uint64(d+16384+4)) >= 1<<48 {
		panic(oob{})
	}
	ex = *(*int32)(unsafe.Add(a, uint64(d+16384)))
	if uint32(ex) <= 2147483648 {
		goto Y
	}
Z:
	ey = ex - 65536
	if guarded {
		if uint64(d) >= m.MaxMem {
			panic(oob{})
		}
	}
	eI = gP
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = eI + d
	if !guarded && uint64(aZ)|(m.MemSize.Load()-uint64(aZ+4)) >= 1<<48 {
		panic(oob{})
	}
	jX = *(*int32)(unsafe.Add(a, uint64(aZ)))
	jY = jX - ey
	if uint32(jY) <= uint32(jX) {
		goto ab
	}
	jZ = 0
ac:
	*(*int32)(unsafe.Add(a, uint64(aZ))) = jZ
	dT = aZ + 4
	if !guarded && uint64(dT)|(m.MemSize.Load()-uint64(dT+4)) >= 1<<48 {
		panic(oob{})
	}
	j0 = *(*int32)(unsafe.Add(a, uint64(dT)))
	j1 = j0 - ey
	if uint32(j1) <= uint32(j0) {
		goto ad
	}
	j2 = 0
ae:
	*(*int32)(unsafe.Add(a, uint64(dT))) = j2
	dU = aZ + 8
	if !guarded && uint64(dU)|(m.MemSize.Load()-uint64(dU+4)) >= 1<<48 {
		panic(oob{})
	}
	j3 = *(*int32)(unsafe.Add(a, uint64(dU)))
	j4 = j3 - ey
	if uint32(j4) <= uint32(j3) {
		goto af
	}
	j5 = 0
ag:
	*(*int32)(unsafe.Add(a, uint64(dU))) = j5
	dV = aZ + 12
	if !guarded && uint64(dV)|(m.MemSize.Load()-uint64(dV+4)) >= 1<<48 {
		panic(oob{})
	}
	j6 = *(*int32)(unsafe.Add(a, uint64(dV)))
	j7 = j6 - ey
	if uint32(j7) <= uint32(j6) {
		goto ah
	}
	j8 = 0
ai:
	*(*int32)(unsafe.Add(a, uint64(dV))) = j8
	gU = eI + 16
	if gU != 16384 {
		eI = gU
		goto aa
	}
	j9 = 65536
	*(*int32)(unsafe.Add(a, uint64(d+16384))) = j9
	gV = d + 16408
	ka = *(*int32)(unsafe.Add(a, uint64(gV)))
	if 65537 <= uint32(ka) {
		goto aj
	}
	fM = ka
ak:
	gW = aY - base.I64_extend_i32_u(fM)
	*(*int64)(unsafe.Add(a, uint64(d+16392))) = gW
	dW = gW
	fN = fM
	R = j9
al:
	f = c + base.I64_extend_i32_s(B)
	if uint64(f) <= uint64(dW) {
		C = dW
		dS = fN
		goto m
	}
	if uint64(aY) <= uint64(f) {
		C = dW
		dS = fN
		goto m
	}
	kc = 65536
	fO = base.I32_wrap_i64(aY - f)
	if uint32(kc) <= uint32(fO) {
		goto am
	}
	kd = fO
an:
	if 4 <= uint32(fO) {
		goto ao
	}
	ez = 0
ap:
	*(*int32)(unsafe.Add(a, uint64(d+16408))) = ez
	gX = aY - base.I64_extend_i32_u(ez)
	*(*int64)(unsafe.Add(a, uint64(d+16392))) = gX
	C = gX
	dS = ez
m:
	if 1 < jW {
		goto aq
	}
	aC = 1
ar:
	ke = base.B2i32(uint32(dS) < 65536) & base.B2i32(uint32(dS) < uint32(R))
	dX = base.I64_extend_i32_u(dS)
	if aY == c {
		goto as
	}
	if ke != 0 {
		goto at
	}
	if 2113929216 < uint32(B) {
		T = i
		goto a
	}
	if uint32(B) < 13 {
		p = e
		cr = c
		goto c
	}
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	em = *(*int64)(unsafe.Add(a, uint64(c)))
	if guarded && uint64(d+int64(uint64(em*-3523014627271114752)>>50)&16380) >= m.MaxMem || !guarded && uint64(d+int64(uint64(em*-3523014627271114752)>>50)&16380)|(m.MemSize.Load()-uint64(d+int64(uint64(em*-3523014627271114752)>>50)&16380+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+int64(uint64(em*-3523014627271114752)>>50)&16380))) = R
	iY = c + 2
	aP = f - 12
	if uint64(aP) < uint64(iY) {
		p = e
		cr = c
		goto c
	}
	en = f - 5
	iZ = e + base.I64_extend_i32_s(be)
	i0 = dX + C
	i1 = i0 - c
	i2 = base.I64_extend_i32_u(R)
	a9 = c - i2
	i3 = f - 6
	i4 = f - 8
	z = e
	aq = c
	i5 = iY
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = aq + 1
	if guarded && uint64(du) >= m.MaxMem || !guarded && uint64(du)|(m.MemSize.Load()-uint64(du+8)) >= 1<<48 {
		panic(oob{})
	}
	lW = *(*int64)(unsafe.Add(a, uint64(du)))
	fs = du
	ft = i5
	fu = lW
	gx = aC<<6 | 1
	gy = aC & 67108863
	A = fs
	ba = ft
	i6 = fu
	gw = gx
	kY = gy
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = d + int64(uint64(i6*-3523014627271114752)>>50)&16380
	if guarded && uint64(dv) >= m.MaxMem || !guarded && uint64(dv)|(m.MemSize.Load()-uint64(dv+4)) >= 1<<48 {
		panic(oob{})
	}
	nU = *(*int32)(unsafe.Add(a, uint64(dv)))
	if guarded && uint64(ba) >= m.MaxMem || !guarded && uint64(ba)|(m.MemSize.Load()-uint64(ba+8)) >= 1<<48 {
		panic(oob{})
	}
	lX = *(*int64)(unsafe.Add(a, uint64(ba)))
	lY = A - a9
	*(*uint32)(unsafe.Add(a, uint64(dv))) = uint32(lY)
	eo = base.I64_extend_i32_u(nU)
	bb = a9 + eo
	if uint64(A) <= uint64(bb+65535) {
		goto aw
	}
ax:
	i7 = ba + base.I64_extend_i32_u(kY)
	if uint64(i7) <= uint64(aP) {
		fs = ba
		ft = i7
		fu = lX
		gx = gw + 1
		gy = int32(uint32(gw) >> 6)
		A = fs
		ba = ft
		i6 = fu
		gw = gx
		kY = gy
		goto av
	}
	p = z
	cr = aq
c:
	aU = f - cr
	l8 = base.I64_div_u_s(aU+240, int64(255))
	if uint64(base.I64_extend_i32_u(be)) < uint64(aU+(p-e)+l8+1) {
		T = i
		goto a
	}
	if 15 <= uint64(aU) {
		goto ay
	}
	oG = base.I32_wrap_i64(aU) << 4
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(p))) = uint8(oG)
	jR = p
az:
	jS = jR + 1
	if aU != 0 {
		goto aA
	}
aB:
	T = base.I32_wrap_i64(jS + aU - e)
a:
	*(*int64)(unsafe.Add(a, uint64(d+16392))) = c
	jT = l2
	ll = T
	lm = B
aC:
	*(*int32)(unsafe.Add(a, uint64(d+16408))) = lm
	jU = d + 16384
	oH = *(*int32)(unsafe.Add(a, uint64(jU)))
	*(*int32)(unsafe.Add(a, uint64(jU))) = oH + B
	jV = jT
	ln = ll
	goto V
Y:
	if uint64(aY) < uint64(c) {
		goto aD
	}
	gS = c
aE:
	if fL != 0 {
		goto aF
	}
	gT = c
aG:
	if uint64(base.I64_extend_i32_u(ex)) <= uint64(gT) {
		dW = gR
		fN = fL
		R = ex
		goto al
	}
	goto Z
aD:
	gS = aY
	goto aE
aF:
	gT = gS
	goto aG
ab:
	jZ = jY
	goto ac
ad:
	j2 = j1
	goto ae
af:
	j5 = j4
	goto ag
ah:
	j8 = j7
	goto ai
aj:
	kb = 65536
	*(*int32)(unsafe.Add(a, uint64(gV))) = kb
	fM = kb
	goto ak
am:
	kd = kc
	goto an
ao:
	ez = kd
	goto ap
aq:
	aC = jW
	goto ar
as:
	gY = f - 5
	s = f - 12
	bh = c - dX
	dY = e + base.I64_extend_i32_s(be)
	if ke != 0 {
		goto aH
	}
	if 2113929216 < uint32(B) {
		S = i
		goto b
	}
	if uint32(B) < 13 {
		goto aI
	}
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	d5 = *(*int64)(unsafe.Add(a, uint64(c)))
	if guarded && uint64(d+int64(uint64(d5*-3523014627271114752)>>50)&16380) >= m.MaxMem || !guarded && uint64(d+int64(uint64(d5*-3523014627271114752)>>50)&16380)|(m.MemSize.Load()-uint64(d+int64(uint64(d5*-3523014627271114752)>>50)&16380+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+int64(uint64(d5*-3523014627271114752)>>50)&16380))) = R
	hv = c + 2
	if uint64(s) < uint64(hv) {
		goto aJ
	}
	bt = c - base.I64_extend_i32_u(R)
	v = e
	hw = hv
	aa = c
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = aa + 1
	if guarded && uint64(cO) >= m.MaxMem || !guarded && uint64(cO)|(m.MemSize.Load()-uint64(cO+8)) >= 1<<48 {
		panic(oob{})
	}
	lC = *(*int64)(unsafe.Add(a, uint64(cO)))
	eW = cO
	eX = hw
	eY = lC
	f2 = aC<<6 | 1
	f3 = aC & 67108863
	w = eW
	a3 = eX
	hx = eY
	f1 = f2
	kq = f3
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = d + int64(uint64(hx*-3523014627271114752)>>50)&16380
	if guarded && uint64(cP) >= m.MaxMem || !guarded && uint64(cP)|(m.MemSize.Load()-uint64(cP+4)) >= 1<<48 {
		panic(oob{})
	}
	mF = *(*int32)(unsafe.Add(a, uint64(cP)))
	if guarded && uint64(a3) >= m.MaxMem || !guarded && uint64(a3)|(m.MemSize.Load()-uint64(a3+8)) >= 1<<48 {
		panic(oob{})
	}
	lD = *(*int64)(unsafe.Add(a, uint64(a3)))
	lE = w - bt
	*(*uint32)(unsafe.Add(a, uint64(cP))) = uint32(lE)
	hy = base.I64_extend_i32_u(mF)
	aF = bt + hy
	if uint64(w) <= uint64(aF+65535) {
		goto aM
	}
aN:
	hz = a3 + base.I64_extend_i32_u(kq)
	if uint64(hz) <= uint64(s) {
		eW = a3
		eX = hz
		eY = lD
		f2 = f1 + 1
		f3 = int32(uint32(f1) >> 6)
		w = eW
		a3 = eX
		hx = eY
		f1 = f2
		kq = f3
		goto aL
	}
	n = v
	bD = aa
d:
	aH = f - bD
	lL = base.I64_div_u_s(aH+240, int64(255))
	if uint64(base.I64_extend_i32_u(be)) < uint64(aH+(n-e)+lL+1) {
		S = i
		goto b
	}
	if 15 <= uint64(aH) {
		goto aO
	}
	m5 = base.I32_wrap_i64(aH) << 4
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(n))) = uint8(m5)
	hZ = n
aP:
	h0 = hZ + 1
	if aH != 0 {
		goto aQ
	}
aR:
	S = base.I32_wrap_i64(h0 + aH - e)
b:
	m6 = *(*int32)(unsafe.Add(a, uint64(d+16408)))
	jT = l2
	ll = S
	lm = m6 + B
	goto aC
aH:
	if 2113929216 < uint32(B) {
		S = i
		goto b
	}
	if uint32(B) < 13 {
		goto aS
	}
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	dZ = *(*int64)(unsafe.Add(a, uint64(c)))
	if guarded && uint64(d+int64(uint64(dZ*-3523014627271114752)>>50)&16380) >= m.MaxMem || !guarded && uint64(d+int64(uint64(dZ*-3523014627271114752)>>50)&16380)|(m.MemSize.Load()-uint64(d+int64(uint64(dZ*-3523014627271114752)>>50)&16380+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+int64(uint64(dZ*-3523014627271114752)>>50)&16380))) = R
	gZ = c + 2
	if uint64(s) < uint64(gZ) {
		goto aT
	}
	bi = c - base.I64_extend_i32_u(R)
	t = e
	g0 = gZ
	U = c
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = U + 1
	if guarded && uint64(cv) >= m.MaxMem || !guarded && uint64(cv)|(m.MemSize.Load()-uint64(cv+8)) >= 1<<48 {
		panic(oob{})
	}
	ls = *(*int64)(unsafe.Add(a, uint64(cv)))
	eJ = g0
	eK = cv
	eL = ls
	fQ = aC<<6 | 1
	fR = aC & 67108863
	a0 = eJ
	u = eK
	g1 = eL
	fP = fQ
	kf = fR
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = d + int64(uint64(g1*-3523014627271114752)>>50)&16380
	if guarded && uint64(cw) >= m.MaxMem || !guarded && uint64(cw)|(m.MemSize.Load()-uint64(cw+4)) >= 1<<48 {
		panic(oob{})
	}
	me = *(*int32)(unsafe.Add(a, uint64(cw)))
	if guarded && uint64(a0) >= m.MaxMem || !guarded && uint64(a0)|(m.MemSize.Load()-uint64(a0+8)) >= 1<<48 {
		panic(oob{})
	}
	lt = *(*int64)(unsafe.Add(a, uint64(a0)))
	lu = u - bi
	*(*uint32)(unsafe.Add(a, uint64(cw))) = uint32(lu)
	g2 = base.I64_extend_i32_u(me)
	V = bi + g2
	if uint64(V) < uint64(bh) {
		goto n
	}
	if uint64(V+65535) < uint64(u) {
		goto n
	}
	if guarded && uint64(V) >= m.MaxMem || !guarded && uint64(V)|(m.MemSize.Load()-uint64(V+4)) >= 1<<48 {
		panic(oob{})
	}
	mf = *(*int32)(unsafe.Add(a, uint64(V)))
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+4)) >= 1<<48 {
		panic(oob{})
	}
	mg = *(*int32)(unsafe.Add(a, uint64(u)))
	if mf == mg {
		goto aW
	}
n:
	g3 = a0 + base.I64_extend_i32_u(kf)
	if uint64(g3) <= uint64(s) {
		eJ = g3
		eK = a0
		eL = lt
		fQ = fP + 1
		fR = int32(uint32(fP) >> 6)
		a0 = eJ
		u = eK
		g1 = eL
		fP = fQ
		kf = fR
		goto aV
	}
	l = t
	br = U
e:
	aE = f - br
	lB = base.I64_div_u_s(aE+240, int64(255))
	if uint64(base.I64_extend_i32_u(be)) < uint64(aE+(l-e)+lB+1) {
		S = i
		goto b
	}
	if 15 <= uint64(aE) {
		goto aX
	}
	mE = base.I32_wrap_i64(aE) << 4
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l))) = uint8(mE)
	ht = l
aY:
	hu = ht + 1
	if aE != 0 {
		goto aZ
	}
a0:
	S = base.I32_wrap_i64(hu + aE - e)
	goto b
aS:
	l = e
	br = c
	goto e
aT:
	l = e
	br = c
	goto e
a1:
	l = E
	br = q
	goto e
aW:
	if uint64(V) <= uint64(bh) {
		goto a2
	}
	if uint64(u) <= uint64(U) {
		goto a3
	}
	g4 = g2 + bi
	d0 = 0
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g5 = u + d0
	g6 = 1
	cx = g5 - g6
	if guarded && uint64(cx) >= m.MaxMem || !guarded && uint64(cx)|(m.MemSize.Load()-uint64(cx+1)) >= 1<<48 {
		panic(oob{})
	}
	mh = int32(*(*uint8)(unsafe.Add(a, uint64(cx))))
	g7 = d0 + g4
	cy = g7 - g6
	if guarded && uint64(cy) >= m.MaxMem || !guarded && uint64(cy)|(m.MemSize.Load()-uint64(cy+1)) >= 1<<48 {
		panic(oob{})
	}
	mi = int32(*(*uint8)(unsafe.Add(a, uint64(cy))))
	if mh != mi {
		d1 = g7
		bj = g5
		goto g
	}
	eM = d0 - 1
	if base.B2i32(uint64(U) < uint64(cx))&base.B2i32(uint64(bh) < uint64(cy)) != 0 {
		d0 = eM
		goto a4
	}
	d1 = eM + g4
	bj = u + eM
g:
	cz = t + 1
	g8 = bj - U
	g9 = g8 & 4294967295
	eA = base.I32_wrap_i64(g8)
	mj = base.I32_div_u_s(eA, int32(255))
	if uint64(dY) < uint64(cz+g9+base.I64_extend_i32_u(mj)+8) {
		S = i
		goto b
	}
	if 15 <= uint32(eA) {
		goto a5
	}
	ml = eA << 4
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(t))) = uint8(ml)
	d2 = cz
a6:
	hb = d2 + g9
	if guarded {
		if uint64(U) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(d2) >= m.MaxMem {
			panic(oob{})
		}
	}
	cB = d2
	cC = U
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(cC)|(m.MemSize.Load()-uint64(cC+8)) >= 1<<48 {
		panic(oob{})
	}
	lv = *(*int64)(unsafe.Add(a, uint64(cC)))
	if !guarded && uint64(cB)|(m.MemSize.Load()-uint64(cB+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cB))) = lv
	hc = 8
	hd = cB + hc
	if uint64(hd) < uint64(hb) {
		cB = hd
		cC = cC + hc
		goto a7
	}
	eN = d1
	d3 = bj
	W = hb
	a1 = t
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lw = d3 - eN
	if guarded && uint64(W) >= m.MaxMem || !guarded && uint64(W)|(m.MemSize.Load()-uint64(W+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(W))) = uint16(lw)
	he = 4
	eO = eN + he
	cD = d3 + he
	if uint64(s) <= uint64(cD) {
		goto a9
	}
	if guarded {
		if uint64(eO) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(cD) >= m.MaxMem {
			panic(oob{})
		}
	}
	bl = cD
	cE = eO
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(cE)|(m.MemSize.Load()-uint64(cE+8)) >= 1<<48 {
		panic(oob{})
	}
	hf = *(*int64)(unsafe.Add(a, uint64(cE)))
	if !guarded && uint64(bl)|(m.MemSize.Load()-uint64(bl+8)) >= 1<<48 {
		panic(oob{})
	}
	hg = *(*int64)(unsafe.Add(a, uint64(bl)))
	if hf != hg {
		goto bb
	}
	hi = 8
	hj = cE + hi
	eQ = bl + hi
	if uint64(eQ) < uint64(s) {
		bl = eQ
		cE = hj
		goto ba
	}
	X = eQ
	aD = hj
bc:
	if uint64(f-8) <= uint64(X) {
		D = X
		Y = aD
		goto o
	}
	if guarded && uint64(aD) >= m.MaxMem || !guarded && uint64(aD)|(m.MemSize.Load()-uint64(aD+4)) >= 1<<48 {
		panic(oob{})
	}
	mq = *(*int32)(unsafe.Add(a, uint64(aD)))
	if guarded && uint64(X) >= m.MaxMem || !guarded && uint64(X)|(m.MemSize.Load()-uint64(X+4)) >= 1<<48 {
		panic(oob{})
	}
	mr = *(*int32)(unsafe.Add(a, uint64(X)))
	if mq != mr {
		D = X
		Y = aD
		goto o
	}
	hk = 4
	D = X + hk
	Y = aD + hk
o:
	if uint64(f-6) <= uint64(D) {
		Z = D
		bq = Y
		goto p
	}
	if guarded && uint64(Y) >= m.MaxMem || !guarded && uint64(Y)|(m.MemSize.Load()-uint64(Y+2)) >= 1<<48 {
		panic(oob{})
	}
	ms = int32(*(*uint16)(unsafe.Add(a, uint64(Y))))
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+2)) >= 1<<48 {
		panic(oob{})
	}
	mt = int32(*(*uint16)(unsafe.Add(a, uint64(D))))
	if ms != mt {
		Z = D
		bq = Y
		goto p
	}
	hl = 2
	Z = D + hl
	bq = Y + hl
p:
	if uint64(gY) <= uint64(Z) {
		eR = Z
		goto q
	}
	if guarded && uint64(bq) >= m.MaxMem || !guarded && uint64(bq)|(m.MemSize.Load()-uint64(bq+1)) >= 1<<48 {
		panic(oob{})
	}
	mu = int32(*(*uint8)(unsafe.Add(a, uint64(bq))))
	if guarded && uint64(Z) >= m.MaxMem || !guarded && uint64(Z)|(m.MemSize.Load()-uint64(Z+1)) >= 1<<48 {
		panic(oob{})
	}
	mv = int32(*(*uint8)(unsafe.Add(a, uint64(Z))))
	eR = Z + base.I64_extend_i32_u(base.B2i32(mu == mv))
q:
	eS = eR - cD
	hm = 8
	if uint64(dY) < uint64(W+int64(uint64(eS)>>(uint(hm)%64))&16777215+hm) {
		S = i
		goto b
	}
	cF = W + 2
	q = d3 + (eS+4)&4294967295
	if guarded && uint64(a1) >= m.MaxMem || !guarded && uint64(a1)|(m.MemSize.Load()-uint64(a1+1)) >= 1<<48 {
		panic(oob{})
	}
	km = int32(*(*uint8)(unsafe.Add(a, uint64(a1))))
	fX = base.I32_wrap_i64(eS)
	if 15 <= uint32(fX) {
		goto bd
	}
	my = km + fX
	*(*uint8)(unsafe.Add(a, uint64(a1))) = uint8(my)
	E = cF
be:
	if uint64(s) < uint64(q) {
		l = E
		br = q
		goto e
	}
	cI = q - 2
	if guarded && uint64(cI) >= m.MaxMem || !guarded && uint64(cI)|(m.MemSize.Load()-uint64(cI+8)) >= 1<<48 {
		panic(oob{})
	}
	d4 = *(*int64)(unsafe.Add(a, uint64(cI)))
	cJ = -3523014627271114752
	cK = 50
	cL = 16380
	lx = cI - bi
	if guarded && uint64(d+int64(uint64(d4*cJ)>>(uint(cK)%64))&cL) >= m.MaxMem || !guarded && uint64(d+int64(uint64(d4*cJ)>>(uint(cK)%64))&cL)|(m.MemSize.Load()-uint64(d+int64(uint64(d4*cJ)>>(uint(cK)%64))&cL+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint32)(unsafe.Add(a, uint64(d+int64(uint64(d4*cJ)>>(uint(cK)%64))&cL))) = uint32(lx)
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+8)) >= 1<<48 {
		panic(oob{})
	}
	ly = *(*int64)(unsafe.Add(a, uint64(q)))
	cM = d + int64(uint64(ly*cJ)>>(uint(cK)%64))&cL
	if guarded && uint64(cM) >= m.MaxMem || !guarded && uint64(cM)|(m.MemSize.Load()-uint64(cM+4)) >= 1<<48 {
		panic(oob{})
	}
	lz = int64(*(*uint32)(unsafe.Add(a, uint64(cM))))
	lA = q - bi
	*(*uint32)(unsafe.Add(a, uint64(cM))) = uint32(lA)
	a2 = lz + bi
	if uint64(a2) < uint64(bh) {
		goto h
	}
	if uint64(a2+65535) < uint64(q) {
		goto h
	}
	if guarded && uint64(a2) >= m.MaxMem || !guarded && uint64(a2)|(m.MemSize.Load()-uint64(a2+4)) >= 1<<48 {
		panic(oob{})
	}
	mz = *(*int32)(unsafe.Add(a, uint64(a2)))
	mA = *(*int32)(unsafe.Add(a, uint64(q)))
	if mz != mA {
		goto h
	}
	mB = 0
	if guarded && uint64(E) >= m.MaxMem || !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(E))) = uint8(mB)
	eN = a2
	d3 = q
	W = E + 1
	a1 = E
	goto a8
a2:
	d1 = V
	bj = u
	goto g
a3:
	d1 = V
	bj = u
	goto g
a5:
	mk = 240
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(t))) = uint8(mk)
	kg = eA - 15
	if 255 <= kg {
		goto bf
	}
	bk = cz
	kj = kg
bg:
	if guarded && uint64(bk) >= m.MaxMem || !guarded && uint64(bk)|(m.MemSize.Load()-uint64(bk+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bk))) = uint8(kj)
	d2 = bk + 1
	goto a6
bf:
	if guarded {
		if uint64(cz) >= m.MaxMem {
			panic(oob{})
		}
	}
	cA = cz
	kh = base.I32_wrap_i64(bj) - base.I32_wrap_i64(U) + 240
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ki = 255
	if !guarded && uint64(cA)|(m.MemSize.Load()-uint64(cA+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cA))) = uint8(ki)
	ha = cA + 1
	fS = kh - ki
	if 509 < uint32(fS) {
		cA = ha
		kh = fS
		goto bh
	}
	bk = ha
	kj = fS - 255
	goto bg
bi:
	hp = q + 2
	if uint64(hp) <= uint64(s) {
		t = E
		g0 = hp
		U = q
		goto aU
	}
	goto a1
a9:
	X = cD
	aD = eO
	goto bc
bb:
	eP = hf ^ hg
	kk = base.I32_wrap_i64(eP)
	if kk != 0 {
		goto bj
	}
	bm = int64(uint64(eP) >> 32)
bk:
	mm = base.B2i32(bm&65535 == 0)
	if bm&65535 == 0 {
		goto bl
	}
	bn = bm
bm:
	mn = base.B2i32(bn&255 == 0)
	if bn&255 == 0 {
		goto bn
	}
	bo = bn
bo:
	mo = base.B2i32(bo&15 == 0)
	if bo&15 == 0 {
		goto bp
	}
	bp = bo
bq:
	mp = base.B2i32(bp&3 == 0)
	if bp&3 == 0 {
		goto br
	}
	hh = bp
bs:
	if kk != 0 {
		goto bt
	}
	fT = 32
bu:
	if bm&65535 == 0 {
		goto bv
	}
	fU = fT
bw:
	if bn&255 == 0 {
		goto bx
	}
	fV = fU
by:
	if bo&15 == 0 {
		goto bz
	}
	fW = fV
bA:
	if bp&3 == 0 {
		goto bB
	}
	kl = fW
bC:
	eR = bl + base.I64_extend_i32_u(int32(uint32((base.I32_wrap_i64(hh)^-1)&1+kl)>>3))
	goto q
bj:
	bm = eP
	goto bk
bl:
	bn = int64(uint64(bm) >> 16)
	goto bm
bn:
	bo = int64(uint64(bn) >> 8)
	goto bo
bp:
	bp = int64(uint64(bo) >> 4)
	goto bq
br:
	hh = int64(uint64(bp) >> 2)
	goto bs
bt:
	fT = 0
	goto bu
bv:
	fU = fT | 16
	goto bw
bx:
	fV = fU | 8
	goto by
bz:
	fW = fV | 4
	goto bA
bB:
	kl = fW + 2
	goto bC
bd:
	kn = 15
	mw = km + kn
	*(*uint8)(unsafe.Add(a, uint64(a1))) = uint8(mw)
	if !guarded && uint64(cF)|(m.MemSize.Load()-uint64(cF+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(cF))) = -1
	fY = fX - kn
	if 1020 <= uint32(fY) {
		goto bD
	}
	ho = cF
	f0 = fY
bE:
	kp = base.I32_div_u_s(f0&65535, int32(255))
	cH = ho + base.I64_extend_i32_u(kp)
	mx = f0 + kp
	if guarded && uint64(cH) >= m.MaxMem || !guarded && uint64(cH)|(m.MemSize.Load()-uint64(cH+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cH))) = uint8(mx)
	E = cH + 1
	goto be
bD:
	if guarded {
		if uint64(W+6) >= m.MaxMem {
			panic(oob{})
		}
	}
	cG = W + 6
	ko = fY
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(cG)|(m.MemSize.Load()-uint64(cG+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(cG))) = -1
	hn = cG + 4
	fZ = ko - 1020
	if 1019 < uint32(fZ) {
		cG = hn
		ko = fZ
		goto bF
	}
	ho = hn - 4
	f0 = fZ
	goto bE
h:
	goto bi
aX:
	mC = 240
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l))) = uint8(mC)
	eT = l + 1
	eU = aE - 15
	if 255 <= uint64(eU) {
		goto bG
	}
	hs = eU
	bs = eT
bH:
	if guarded && uint64(bs) >= m.MaxMem || !guarded && uint64(bs)|(m.MemSize.Load()-uint64(bs+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bs))) = uint8(hs)
	ht = bs
	goto aY
bG:
	if guarded {
		if uint64(eT) >= m.MaxMem {
			panic(oob{})
		}
	}
	hq = eU
	cN = eT
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mD = 255
	if !guarded && uint64(cN)|(m.MemSize.Load()-uint64(cN+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cN))) = uint8(mD)
	hr = cN + 1
	eV = hq - 255
	if 254 < uint64(eV) {
		hq = eV
		cN = hr
		goto bI
	}
	hs = eV
	bs = hr
	goto bH
aZ:
	base.MemoryCopy64(m, hu, br, aE)
	goto a0
aI:
	n = e
	bD = c
	goto d
aJ:
	n = e
	bD = c
	goto d
bJ:
	n = G
	bD = r
	goto d
bK:
	if uint64(aF) <= uint64(bh) {
		goto bL
	}
	if uint64(w) <= uint64(aa) {
		goto bM
	}
	hA = hy + bt
	d6 = 0
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hB = w + d6
	hC = 1
	cQ = hB - hC
	if guarded && uint64(cQ) >= m.MaxMem || !guarded && uint64(cQ)|(m.MemSize.Load()-uint64(cQ+1)) >= 1<<48 {
		panic(oob{})
	}
	mI = int32(*(*uint8)(unsafe.Add(a, uint64(cQ))))
	hD = d6 + hA
	cR = hD - hC
	if guarded && uint64(cR) >= m.MaxMem || !guarded && uint64(cR)|(m.MemSize.Load()-uint64(cR+1)) >= 1<<48 {
		panic(oob{})
	}
	mJ = int32(*(*uint8)(unsafe.Add(a, uint64(cR))))
	if mI != mJ {
		d7 = hD
		bu = hB
		goto i
	}
	eZ = d6 - 1
	if base.B2i32(uint64(aa) < uint64(cQ))&base.B2i32(uint64(bh) < uint64(cR)) != 0 {
		d6 = eZ
		goto bN
	}
	d7 = eZ + hA
	bu = w + eZ
i:
	cS = v + 1
	hE = bu - aa
	hF = hE & 4294967295
	eB = base.I32_wrap_i64(hE)
	mK = base.I32_div_u_s(eB, int32(255))
	if uint64(dY) < uint64(cS+hF+base.I64_extend_i32_u(mK)+8) {
		S = i
		goto b
	}
	if 15 <= uint32(eB) {
		goto bO
	}
	mM = eB << 4
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(v))) = uint8(mM)
	d8 = cS
bP:
	hH = d8 + hF
	if guarded {
		if uint64(aa) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(d8) >= m.MaxMem {
			panic(oob{})
		}
	}
	cU = d8
	cV = aa
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(cV)|(m.MemSize.Load()-uint64(cV+8)) >= 1<<48 {
		panic(oob{})
	}
	lF = *(*int64)(unsafe.Add(a, uint64(cV)))
	if !guarded && uint64(cU)|(m.MemSize.Load()-uint64(cU+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cU))) = lF
	hI = 8
	hJ = cU + hI
	if uint64(hJ) < uint64(hH) {
		cU = hJ
		cV = cV + hI
		goto bQ
	}
	e0 = d7
	d9 = bu
	ab = hH
	a4 = v
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lG = d9 - e0
	if guarded && uint64(ab) >= m.MaxMem || !guarded && uint64(ab)|(m.MemSize.Load()-uint64(ab+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(ab))) = uint16(lG)
	hK = 4
	e1 = e0 + hK
	cW = d9 + hK
	if uint64(s) <= uint64(cW) {
		goto bS
	}
	if guarded {
		if uint64(e1) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(cW) >= m.MaxMem {
			panic(oob{})
		}
	}
	bw = cW
	cX = e1
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(cX)|(m.MemSize.Load()-uint64(cX+8)) >= 1<<48 {
		panic(oob{})
	}
	hL = *(*int64)(unsafe.Add(a, uint64(cX)))
	if !guarded && uint64(bw)|(m.MemSize.Load()-uint64(bw+8)) >= 1<<48 {
		panic(oob{})
	}
	hM = *(*int64)(unsafe.Add(a, uint64(bw)))
	if hL != hM {
		goto bU
	}
	hO = 8
	hP = cX + hO
	e3 = bw + hO
	if uint64(e3) < uint64(s) {
		bw = e3
		cX = hP
		goto bT
	}
	ac = e3
	aG = hP
bV:
	if uint64(f-8) <= uint64(ac) {
		F = ac
		ad = aG
		goto r
	}
	if guarded && uint64(aG) >= m.MaxMem || !guarded && uint64(aG)|(m.MemSize.Load()-uint64(aG+4)) >= 1<<48 {
		panic(oob{})
	}
	mR = *(*int32)(unsafe.Add(a, uint64(aG)))
	if guarded && uint64(ac) >= m.MaxMem || !guarded && uint64(ac)|(m.MemSize.Load()-uint64(ac+4)) >= 1<<48 {
		panic(oob{})
	}
	mS = *(*int32)(unsafe.Add(a, uint64(ac)))
	if mR != mS {
		F = ac
		ad = aG
		goto r
	}
	hQ = 4
	F = ac + hQ
	ad = aG + hQ
r:
	if uint64(f-6) <= uint64(F) {
		ae = F
		bB = ad
		goto s
	}
	if guarded && uint64(ad) >= m.MaxMem || !guarded && uint64(ad)|(m.MemSize.Load()-uint64(ad+2)) >= 1<<48 {
		panic(oob{})
	}
	mT = int32(*(*uint16)(unsafe.Add(a, uint64(ad))))
	if guarded && uint64(F) >= m.MaxMem || !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+2)) >= 1<<48 {
		panic(oob{})
	}
	mU = int32(*(*uint16)(unsafe.Add(a, uint64(F))))
	if mT != mU {
		ae = F
		bB = ad
		goto s
	}
	hR = 2
	ae = F + hR
	bB = ad + hR
s:
	if uint64(gY) <= uint64(ae) {
		e4 = ae
		goto t
	}
	if guarded && uint64(bB) >= m.MaxMem || !guarded && uint64(bB)|(m.MemSize.Load()-uint64(bB+1)) >= 1<<48 {
		panic(oob{})
	}
	mV = int32(*(*uint8)(unsafe.Add(a, uint64(bB))))
	if guarded && uint64(ae) >= m.MaxMem || !guarded && uint64(ae)|(m.MemSize.Load()-uint64(ae+1)) >= 1<<48 {
		panic(oob{})
	}
	mW = int32(*(*uint8)(unsafe.Add(a, uint64(ae))))
	e4 = ae + base.I64_extend_i32_u(base.B2i32(mV == mW))
t:
	e5 = e4 - cW
	hS = 8
	if uint64(dY) < uint64(ab+int64(uint64(e5)>>(uint(hS)%64))&16777215+hS) {
		S = i
		goto b
	}
	cY = ab + 2
	r = d9 + (e5+4)&4294967295
	if guarded && uint64(a4) >= m.MaxMem || !guarded && uint64(a4)|(m.MemSize.Load()-uint64(a4+1)) >= 1<<48 {
		panic(oob{})
	}
	kx = int32(*(*uint8)(unsafe.Add(a, uint64(a4))))
	f9 = base.I32_wrap_i64(e5)
	if 15 <= uint32(f9) {
		goto bW
	}
	mZ = kx + f9
	*(*uint8)(unsafe.Add(a, uint64(a4))) = uint8(mZ)
	G = cY
bX:
	if uint64(s) < uint64(r) {
		n = G
		bD = r
		goto d
	}
	c1 = r - 2
	if guarded && uint64(c1) >= m.MaxMem || !guarded && uint64(c1)|(m.MemSize.Load()-uint64(c1+8)) >= 1<<48 {
		panic(oob{})
	}
	ea = *(*int64)(unsafe.Add(a, uint64(c1)))
	c2 = -3523014627271114752
	c3 = 50
	c4 = 16380
	lH = c1 - bt
	if guarded && uint64(d+int64(uint64(ea*c2)>>(uint(c3)%64))&c4) >= m.MaxMem || !guarded && uint64(d+int64(uint64(ea*c2)>>(uint(c3)%64))&c4)|(m.MemSize.Load()-uint64(d+int64(uint64(ea*c2)>>(uint(c3)%64))&c4+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint32)(unsafe.Add(a, uint64(d+int64(uint64(ea*c2)>>(uint(c3)%64))&c4))) = uint32(lH)
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+8)) >= 1<<48 {
		panic(oob{})
	}
	lI = *(*int64)(unsafe.Add(a, uint64(r)))
	c5 = d + int64(uint64(lI*c2)>>(uint(c3)%64))&c4
	if guarded && uint64(c5) >= m.MaxMem || !guarded && uint64(c5)|(m.MemSize.Load()-uint64(c5+4)) >= 1<<48 {
		panic(oob{})
	}
	lJ = int64(*(*uint32)(unsafe.Add(a, uint64(c5))))
	lK = r - bt
	*(*uint32)(unsafe.Add(a, uint64(c5))) = uint32(lK)
	bC = lJ + bt
	if uint64(bC+65535) < uint64(r) {
		goto u
	}
	if guarded && uint64(bC) >= m.MaxMem || !guarded && uint64(bC)|(m.MemSize.Load()-uint64(bC+4)) >= 1<<48 {
		panic(oob{})
	}
	m0 = *(*int32)(unsafe.Add(a, uint64(bC)))
	m1 = *(*int32)(unsafe.Add(a, uint64(r)))
	if m0 != m1 {
		goto u
	}
	m2 = 0
	if guarded && uint64(G) >= m.MaxMem || !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(G))) = uint8(m2)
	e0 = bC
	d9 = r
	ab = G + 1
	a4 = G
	goto bR
aM:
	if guarded && uint64(aF) >= m.MaxMem || !guarded && uint64(aF)|(m.MemSize.Load()-uint64(aF+4)) >= 1<<48 {
		panic(oob{})
	}
	mG = *(*int32)(unsafe.Add(a, uint64(aF)))
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+4)) >= 1<<48 {
		panic(oob{})
	}
	mH = *(*int32)(unsafe.Add(a, uint64(w)))
	if mG == mH {
		goto bK
	}
	goto aN
bL:
	d7 = aF
	bu = w
	goto i
bM:
	d7 = aF
	bu = w
	goto i
bO:
	mL = 240
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(v))) = uint8(mL)
	kr = eB - 15
	if 255 <= kr {
		goto bY
	}
	bv = cS
	ku = kr
bZ:
	if guarded && uint64(bv) >= m.MaxMem || !guarded && uint64(bv)|(m.MemSize.Load()-uint64(bv+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bv))) = uint8(ku)
	d8 = bv + 1
	goto bP
bY:
	if guarded {
		if uint64(cS) >= m.MaxMem {
			panic(oob{})
		}
	}
	cT = cS
	ks = base.I32_wrap_i64(bu) - base.I32_wrap_i64(aa) + 240
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kt = 255
	if !guarded && uint64(cT)|(m.MemSize.Load()-uint64(cT+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cT))) = uint8(kt)
	hG = cT + 1
	f4 = ks - kt
	if 509 < uint32(f4) {
		cT = hG
		ks = f4
		goto b0
	}
	bv = hG
	ku = f4 - 255
	goto bZ
b1:
	hV = r + 2
	if uint64(hV) <= uint64(s) {
		v = G
		hw = hV
		aa = r
		goto aK
	}
	goto bJ
bS:
	ac = cW
	aG = e1
	goto bV
bU:
	e2 = hL ^ hM
	kv = base.I32_wrap_i64(e2)
	if kv != 0 {
		goto b2
	}
	bx = int64(uint64(e2) >> 32)
b3:
	mN = base.B2i32(bx&65535 == 0)
	if bx&65535 == 0 {
		goto b4
	}
	by = bx
b5:
	mO = base.B2i32(by&255 == 0)
	if by&255 == 0 {
		goto b6
	}
	bz = by
b7:
	mP = base.B2i32(bz&15 == 0)
	if bz&15 == 0 {
		goto b8
	}
	bA = bz
b9:
	mQ = base.B2i32(bA&3 == 0)
	if bA&3 == 0 {
		goto ca
	}
	hN = bA
cb:
	if kv != 0 {
		goto cc
	}
	f5 = 32
cd:
	if bx&65535 == 0 {
		goto ce
	}
	f6 = f5
cf:
	if by&255 == 0 {
		goto cg
	}
	f7 = f6
ch:
	if bz&15 == 0 {
		goto ci
	}
	f8 = f7
cj:
	if bA&3 == 0 {
		goto ck
	}
	kw = f8
cl:
	e4 = bw + base.I64_extend_i32_u(int32(uint32((base.I32_wrap_i64(hN)^-1)&1+kw)>>3))
	goto t
b2:
	bx = e2
	goto b3
b4:
	by = int64(uint64(bx) >> 16)
	goto b5
b6:
	bz = int64(uint64(by) >> 8)
	goto b7
b8:
	bA = int64(uint64(bz) >> 4)
	goto b9
ca:
	hN = int64(uint64(bA) >> 2)
	goto cb
cc:
	f5 = 0
	goto cd
ce:
	f6 = f5 | 16
	goto cf
cg:
	f7 = f6 | 8
	goto ch
ci:
	f8 = f7 | 4
	goto cj
ck:
	kw = f8 + 2
	goto cl
bW:
	ky = 15
	mX = kx + ky
	*(*uint8)(unsafe.Add(a, uint64(a4))) = uint8(mX)
	if !guarded && uint64(cY)|(m.MemSize.Load()-uint64(cY+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(cY))) = -1
	ga = f9 - ky
	if 1020 <= uint32(ga) {
		goto cm
	}
	hU = cY
	gc = ga
cn:
	kA = base.I32_div_u_s(gc&65535, int32(255))
	c0 = hU + base.I64_extend_i32_u(kA)
	mY = gc + kA
	if guarded && uint64(c0) >= m.MaxMem || !guarded && uint64(c0)|(m.MemSize.Load()-uint64(c0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c0))) = uint8(mY)
	G = c0 + 1
	goto bX
cm:
	if guarded {
		if uint64(ab+6) >= m.MaxMem {
			panic(oob{})
		}
	}
	cZ = ab + 6
	kz = ga
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(cZ)|(m.MemSize.Load()-uint64(cZ+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(cZ))) = -1
	hT = cZ + 4
	gb = kz - 1020
	if 1019 < uint32(gb) {
		cZ = hT
		kz = gb
		goto co
	}
	hU = hT - 4
	gc = gb
	goto cn
u:
	goto b1
aO:
	m3 = 240
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(n))) = uint8(m3)
	e6 = n + 1
	e7 = aH - 15
	if 255 <= uint64(e7) {
		goto cp
	}
	hY = e7
	bE = e6
cq:
	if guarded && uint64(bE) >= m.MaxMem || !guarded && uint64(bE)|(m.MemSize.Load()-uint64(bE+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bE))) = uint8(hY)
	hZ = bE
	goto aP
cp:
	if guarded {
		if uint64(e6) >= m.MaxMem {
			panic(oob{})
		}
	}
	hW = e7
	c6 = e6
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m4 = 255
	if !guarded && uint64(c6)|(m.MemSize.Load()-uint64(c6+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c6))) = uint8(m4)
	hX = c6 + 1
	e8 = hW - 255
	if 254 < uint64(e8) {
		hW = e8
		c6 = hX
		goto cr
	}
	hY = e8
	bE = hX
	goto cq
aQ:
	base.MemoryCopy64(m, h0, bD, aH)
	goto aR
at:
	if 2113929216 < uint32(B) {
		T = i
		goto a
	}
	if uint32(B) < 13 {
		o = e
		b2 = c
		goto f
	}
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	eb = *(*int64)(unsafe.Add(a, uint64(c)))
	if guarded && uint64(d+int64(uint64(eb*-3523014627271114752)>>50)&16380) >= m.MaxMem || !guarded && uint64(d+int64(uint64(eb*-3523014627271114752)>>50)&16380)|(m.MemSize.Load()-uint64(d+int64(uint64(eb*-3523014627271114752)>>50)&16380+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+int64(uint64(eb*-3523014627271114752)>>50)&16380))) = R
	h1 = c + 2
	aI = f - 12
	if uint64(aI) < uint64(h1) {
		o = e
		b2 = c
		goto f
	}
	ec = f - 5
	h2 = c - dX
	h3 = e + base.I64_extend_i32_s(be)
	h4 = dX + C
	h5 = h4 - c
	h6 = base.I64_extend_i32_u(R)
	a5 = c - h6
	h7 = f - 6
	h8 = f - 8
	x = e
	h9 = h1
	af = c
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = af + 1
	if guarded && uint64(c7) >= m.MaxMem || !guarded && uint64(c7)|(m.MemSize.Load()-uint64(c7+8)) >= 1<<48 {
		panic(oob{})
	}
	lM = *(*int64)(unsafe.Add(a, uint64(c7)))
	e9 = h9
	fa = c7
	fb = lM
	ge = aC<<6 | 1
	gf = aC & 67108863
	a6 = e9
	y = fa
	ia = fb
	gd = ge
	kB = gf
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = d + int64(uint64(ia*-3523014627271114752)>>50)&16380
	if guarded && uint64(c8) >= m.MaxMem || !guarded && uint64(c8)|(m.MemSize.Load()-uint64(c8+4)) >= 1<<48 {
		panic(oob{})
	}
	m7 = *(*int32)(unsafe.Add(a, uint64(c8)))
	if guarded && uint64(a6) >= m.MaxMem || !guarded && uint64(a6)|(m.MemSize.Load()-uint64(a6+8)) >= 1<<48 {
		panic(oob{})
	}
	lN = *(*int64)(unsafe.Add(a, uint64(a6)))
	lO = y - a5
	*(*uint32)(unsafe.Add(a, uint64(c8))) = uint32(lO)
	ed = base.I64_extend_i32_u(m7)
	aJ = a5 + ed
	if uint64(aJ) < uint64(h2) {
		goto v
	}
	if uint64(aJ+65535) < uint64(y) {
		goto v
	}
	m8 = base.B2i32(uint64(aJ) < uint64(c))
	if uint64(aJ) < uint64(c) {
		goto cu
	}
	ee = 0
cv:
	c9 = aJ + ee
	if guarded && uint64(c9) >= m.MaxMem || !guarded && uint64(c9)|(m.MemSize.Load()-uint64(c9+4)) >= 1<<48 {
		panic(oob{})
	}
	m9 = *(*int32)(unsafe.Add(a, uint64(c9)))
	if guarded && uint64(y) >= m.MaxMem || !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+4)) >= 1<<48 {
		panic(oob{})
	}
	na = *(*int32)(unsafe.Add(a, uint64(y)))
	if m9 == na {
		goto cw
	}
v:
	ib = a6 + base.I64_extend_i32_u(kB)
	if uint64(ib) <= uint64(aI) {
		e9 = ib
		fa = a6
		fb = lN
		ge = gd + 1
		gf = int32(uint32(gd) >> 6)
		a6 = e9
		y = fa
		ia = fb
		gd = ge
		kB = gf
		goto ct
	}
	o = x
	b2 = af
f:
	aO = f - b2
	lV = base.I64_div_u_s(aO+240, int64(255))
	if uint64(base.I64_extend_i32_u(be)) < uint64(aO+(o-e)+lV+1) {
		T = i
		goto a
	}
	if 15 <= uint64(aO) {
		goto cx
	}
	nT = base.I32_wrap_i64(aO) << 4
	if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(o))) = uint8(nT)
	iW = o
cy:
	iX = iW + 1
	if aO != 0 {
		goto cz
	}
cA:
	T = base.I32_wrap_i64(iX + aO - e)
	goto a
cB:
	o = K
	b2 = j
	goto f
cw:
	if uint64(aJ) < uint64(c) {
		goto cC
	}
	ef = c
cD:
	if uint64(y) <= uint64(af) {
		goto cE
	}
	if uint64(c9) <= uint64(ef) {
		goto cF
	}
	da = 0
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ic = da + y
	db = ic - 1
	if guarded && uint64(db) >= m.MaxMem || !guarded && uint64(db)|(m.MemSize.Load()-uint64(db+1)) >= 1<<48 {
		panic(oob{})
	}
	nb = int32(*(*uint8)(unsafe.Add(a, uint64(db))))
	dc = da + (h6 ^ -1 + c + (ed + ee))
	if guarded && uint64(dc) >= m.MaxMem || !guarded && uint64(dc)|(m.MemSize.Load()-uint64(dc+1)) >= 1<<48 {
		panic(oob{})
	}
	nc = int32(*(*uint8)(unsafe.Add(a, uint64(dc))))
	if nb != nc {
		goto cH
	}
	fc = da - 1
	if base.B2i32(uint64(af) < uint64(db))&base.B2i32(uint64(ef) < uint64(dc)) != 0 {
		da = fc
		goto cG
	}
	eg = ed + a5 + fc
	bF = fc + y
j:
	dd = x + 1
	id = bF - af
	ie = id & 4294967295
	eC = base.I32_wrap_i64(id)
	nd = base.I32_div_u_s(eC, int32(255))
	if uint64(h3) < uint64(dd+ie+base.I64_extend_i32_u(nd)+8) {
		T = i
		goto a
	}
	if 15 <= uint32(eC) {
		goto cI
	}
	nf = eC << 4
	if guarded && uint64(x) >= m.MaxMem || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(x))) = uint8(nf)
	eh = dd
cJ:
	ih = ie + eh
	if guarded {
		if uint64(af) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(eh) >= m.MaxMem {
			panic(oob{})
		}
	}
	df = af
	dg = eh
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(df)|(m.MemSize.Load()-uint64(df+8)) >= 1<<48 {
		panic(oob{})
	}
	lP = *(*int64)(unsafe.Add(a, uint64(df)))
	if !guarded && uint64(dg)|(m.MemSize.Load()-uint64(dg+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dg))) = lP
	ii = 8
	ij = dg + ii
	if uint64(ij) < uint64(ih) {
		df = df + ii
		dg = ij
		goto cK
	}
	ag = ih
	ei = eg
	a7 = bF
	ik = ef
	il = ee
	a8 = x
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lQ = a7 - ei
	if guarded && uint64(ag) >= m.MaxMem || !guarded && uint64(ag)|(m.MemSize.Load()-uint64(ag+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(ag))) = uint16(lQ)
	if ik == C {
		goto cM
	}
	iG = 4
	fk = ei + iG
	dk = a7 + iG
	if uint64(aI) <= uint64(dk) {
		goto cN
	}
	if guarded {
		if uint64(fk) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(dk) >= m.MaxMem {
			panic(oob{})
		}
	}
	bU = dk
	dl = fk
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(dl)|(m.MemSize.Load()-uint64(dl+8)) >= 1<<48 {
		panic(oob{})
	}
	iH = *(*int64)(unsafe.Add(a, uint64(dl)))
	if !guarded && uint64(bU)|(m.MemSize.Load()-uint64(bU+8)) >= 1<<48 {
		panic(oob{})
	}
	iI = *(*int64)(unsafe.Add(a, uint64(bU)))
	if iH != iI {
		goto cP
	}
	iK = 8
	iL = dl + iK
	fm = bU + iK
	if uint64(fm) < uint64(aI) {
		bU = fm
		dl = iL
		goto cO
	}
	an = fm
	aN = iL
cQ:
	if uint64(h8) <= uint64(an) {
		J = an
		ao = aN
		goto w
	}
	if guarded && uint64(aN) >= m.MaxMem || !guarded && uint64(aN)|(m.MemSize.Load()-uint64(aN+4)) >= 1<<48 {
		panic(oob{})
	}
	nE = *(*int32)(unsafe.Add(a, uint64(aN)))
	if guarded && uint64(an) >= m.MaxMem || !guarded && uint64(an)|(m.MemSize.Load()-uint64(an+4)) >= 1<<48 {
		panic(oob{})
	}
	nF = *(*int32)(unsafe.Add(a, uint64(an)))
	if nE != nF {
		J = an
		ao = aN
		goto w
	}
	iM = 4
	J = an + iM
	ao = aN + iM
w:
	if uint64(h7) <= uint64(J) {
		ap = J
		bZ = ao
		goto x
	}
	if guarded && uint64(ao) >= m.MaxMem || !guarded && uint64(ao)|(m.MemSize.Load()-uint64(ao+2)) >= 1<<48 {
		panic(oob{})
	}
	nG = int32(*(*uint16)(unsafe.Add(a, uint64(ao))))
	if guarded && uint64(J) >= m.MaxMem || !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+2)) >= 1<<48 {
		panic(oob{})
	}
	nH = int32(*(*uint16)(unsafe.Add(a, uint64(J))))
	if nG != nH {
		ap = J
		bZ = ao
		goto x
	}
	iN = 2
	ap = J + iN
	bZ = ao + iN
x:
	if uint64(ec) <= uint64(ap) {
		fn = ap
		goto y
	}
	if guarded && uint64(bZ) >= m.MaxMem || !guarded && uint64(bZ)|(m.MemSize.Load()-uint64(bZ+1)) >= 1<<48 {
		panic(oob{})
	}
	nI = int32(*(*uint8)(unsafe.Add(a, uint64(bZ))))
	if guarded && uint64(ap) >= m.MaxMem || !guarded && uint64(ap)|(m.MemSize.Load()-uint64(ap+1)) >= 1<<48 {
		panic(oob{})
	}
	nJ = int32(*(*uint8)(unsafe.Add(a, uint64(ap))))
	fn = ap + base.I64_extend_i32_u(base.B2i32(nI == nJ))
y:
	iO = fn - dk
	j = a7 + (iO+4)&4294967295
	bf = base.I32_wrap_i64(iO)
z:
	if uint64(h3) < uint64(ag+base.I64_extend_i32_u(int32(uint32(bf)>>8))+8) {
		T = i
		goto a
	}
	b0 = ag + 2
	if guarded && uint64(a8) >= m.MaxMem || !guarded && uint64(a8)|(m.MemSize.Load()-uint64(a8+1)) >= 1<<48 {
		panic(oob{})
	}
	kN = int32(*(*uint8)(unsafe.Add(a, uint64(a8))))
	if 15 <= uint32(bf) {
		goto cR
	}
	nM = kN + bf
	*(*uint8)(unsafe.Add(a, uint64(a8))) = uint8(nM)
	K = b0
cS:
	if uint64(aI) < uint64(j) {
		o = K
		b2 = j
		goto f
	}
	do = j - 2
	if guarded && uint64(do) >= m.MaxMem || !guarded && uint64(do)|(m.MemSize.Load()-uint64(do+8)) >= 1<<48 {
		panic(oob{})
	}
	el = *(*int64)(unsafe.Add(a, uint64(do)))
	dp = -3523014627271114752
	dq = 50
	dr = 16380
	lR = do - a5
	if guarded && uint64(d+int64(uint64(el*dp)>>(uint(dq)%64))&dr) >= m.MaxMem || !guarded && uint64(d+int64(uint64(el*dp)>>(uint(dq)%64))&dr)|(m.MemSize.Load()-uint64(d+int64(uint64(el*dp)>>(uint(dq)%64))&dr+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint32)(unsafe.Add(a, uint64(d+int64(uint64(el*dp)>>(uint(dq)%64))&dr))) = uint32(lR)
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	lS = *(*int64)(unsafe.Add(a, uint64(j)))
	ds = d + int64(uint64(lS*dp)>>(uint(dq)%64))&dr
	if guarded && uint64(ds) >= m.MaxMem || !guarded && uint64(ds)|(m.MemSize.Load()-uint64(ds+4)) >= 1<<48 {
		panic(oob{})
	}
	lT = int64(*(*uint32)(unsafe.Add(a, uint64(ds))))
	lU = j - a5
	*(*uint32)(unsafe.Add(a, uint64(ds))) = uint32(lU)
	L = lT + a5
	if uint64(L) < uint64(h2) {
		goto k
	}
	if uint64(L+65535) < uint64(j) {
		goto k
	}
	nN = base.B2i32(uint64(L) < uint64(c))
	if uint64(L) < uint64(c) {
		goto cT
	}
	b1 = 0
cU:
	if guarded && uint64(L+b1) >= m.MaxMem || !guarded && uint64(L+b1)|(m.MemSize.Load()-uint64(L+b1+4)) >= 1<<48 {
		panic(oob{})
	}
	nO = *(*int32)(unsafe.Add(a, uint64(L+b1)))
	nP = *(*int32)(unsafe.Add(a, uint64(j)))
	if nO != nP {
		goto k
	}
	if uint64(L) < uint64(c) {
		goto cV
	}
	iR = c
cW:
	nQ = 0
	if guarded && uint64(K) >= m.MaxMem || !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(K))) = uint8(nQ)
	ag = K + 1
	ei = L
	a7 = j
	ik = iR
	il = b1
	a8 = K
	goto cL
cu:
	ee = h5
	goto cv
cC:
	ef = C
	goto cD
cE:
	eg = aJ
	bF = y
	goto j
cF:
	eg = aJ
	bF = y
	goto j
cH:
	eg = ed + a5 + da
	bF = ic
	goto j
cI:
	ne = 240
	if guarded && uint64(x) >= m.MaxMem || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(x))) = uint8(ne)
	kC = eC - 15
	if 255 <= kC {
		goto cX
	}
	bG = dd
	kF = kC
cY:
	if guarded && uint64(bG) >= m.MaxMem || !guarded && uint64(bG)|(m.MemSize.Load()-uint64(bG+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bG))) = uint8(kF)
	eh = bG + 1
	goto cJ
cX:
	if guarded {
		if uint64(dd) >= m.MaxMem {
			panic(oob{})
		}
	}
	de = dd
	kD = base.I32_wrap_i64(bF) - base.I32_wrap_i64(af) + 240
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kE = 255
	if !guarded && uint64(de)|(m.MemSize.Load()-uint64(de+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(de))) = uint8(kE)
	ig = de + 1
	gg = kD - kE
	if 509 < uint32(gg) {
		de = ig
		kD = gg
		goto cZ
	}
	bG = ig
	kF = gg - 255
	goto cY
c0:
	iS = j + 2
	if uint64(iS) <= uint64(aI) {
		x = K
		h9 = iS
		af = j
		goto cs
	}
	goto cB
cM:
	im = ei + il
	in = 4
	fd = im + in
	dh = a7 + in
	io = a7 + (h4 - im)
	if uint64(ec) < uint64(io) {
		goto c1
	}
	aK = io
c2:
	ip = aK - 7
	if uint64(ip) <= uint64(dh) {
		goto c3
	}
	if guarded {
		if uint64(fd) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(dh) >= m.MaxMem {
			panic(oob{})
		}
	}
	bH = dh
	di = fd
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(di)|(m.MemSize.Load()-uint64(di+8)) >= 1<<48 {
		panic(oob{})
	}
	iq = *(*int64)(unsafe.Add(a, uint64(di)))
	if !guarded && uint64(bH)|(m.MemSize.Load()-uint64(bH+8)) >= 1<<48 {
		panic(oob{})
	}
	ir = *(*int64)(unsafe.Add(a, uint64(bH)))
	if iq != ir {
		goto c5
	}
	it = 8
	iu = di + it
	ff = bH + it
	if uint64(ff) < uint64(ip) {
		bH = ff
		di = iu
		goto c4
	}
	ah = ff
	aL = iu
c6:
	if uint64(aK-3) <= uint64(ah) {
		H = ah
		ai = aL
		goto A
	}
	if guarded && uint64(aL) >= m.MaxMem || !guarded && uint64(aL)|(m.MemSize.Load()-uint64(aL+4)) >= 1<<48 {
		panic(oob{})
	}
	nk = *(*int32)(unsafe.Add(a, uint64(aL)))
	if guarded && uint64(ah) >= m.MaxMem || !guarded && uint64(ah)|(m.MemSize.Load()-uint64(ah+4)) >= 1<<48 {
		panic(oob{})
	}
	nl = *(*int32)(unsafe.Add(a, uint64(ah)))
	if nk != nl {
		H = ah
		ai = aL
		goto A
	}
	iv = 4
	H = ah + iv
	ai = aL + iv
A:
	if uint64(aK-1) <= uint64(H) {
		aj = H
		bM = ai
		goto B
	}
	if guarded && uint64(ai) >= m.MaxMem || !guarded && uint64(ai)|(m.MemSize.Load()-uint64(ai+2)) >= 1<<48 {
		panic(oob{})
	}
	nm = int32(*(*uint16)(unsafe.Add(a, uint64(ai))))
	if guarded && uint64(H) >= m.MaxMem || !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+2)) >= 1<<48 {
		panic(oob{})
	}
	nn = int32(*(*uint16)(unsafe.Add(a, uint64(H))))
	if nm != nn {
		aj = H
		bM = ai
		goto B
	}
	iw = 2
	aj = H + iw
	bM = ai + iw
B:
	if uint64(aK) <= uint64(aj) {
		fg = aj
		goto C
	}
	if guarded && uint64(bM) >= m.MaxMem || !guarded && uint64(bM)|(m.MemSize.Load()-uint64(bM+1)) >= 1<<48 {
		panic(oob{})
	}
	no = int32(*(*uint8)(unsafe.Add(a, uint64(bM))))
	if guarded && uint64(aj) >= m.MaxMem || !guarded && uint64(aj)|(m.MemSize.Load()-uint64(aj+1)) >= 1<<48 {
		panic(oob{})
	}
	np = int32(*(*uint8)(unsafe.Add(a, uint64(aj))))
	fg = aj + base.I64_extend_i32_u(base.B2i32(no == np))
C:
	ix = fg - dh
	kI = base.I32_wrap_i64(ix)
	bN = a7 + (ix+4)&4294967295
	if bN != aK {
		j = bN
		bf = kI
		goto z
	}
	if uint64(aK) < uint64(aI) {
		goto c7
	}
	ak = bN
	aM = c
c8:
	if uint64(h8) <= uint64(ak) {
		I = ak
		al = aM
		goto D
	}
	if guarded && uint64(aM) >= m.MaxMem || !guarded && uint64(aM)|(m.MemSize.Load()-uint64(aM+4)) >= 1<<48 {
		panic(oob{})
	}
	nu = *(*int32)(unsafe.Add(a, uint64(aM)))
	if guarded && uint64(ak) >= m.MaxMem || !guarded && uint64(ak)|(m.MemSize.Load()-uint64(ak+4)) >= 1<<48 {
		panic(oob{})
	}
	nv = *(*int32)(unsafe.Add(a, uint64(ak)))
	if nu != nv {
		I = ak
		al = aM
		goto D
	}
	iD = 4
	I = ak + iD
	al = aM + iD
D:
	if uint64(h7) <= uint64(I) {
		am = I
		bT = al
		goto E
	}
	if guarded && uint64(al) >= m.MaxMem || !guarded && uint64(al)|(m.MemSize.Load()-uint64(al+2)) >= 1<<48 {
		panic(oob{})
	}
	nw = int32(*(*uint16)(unsafe.Add(a, uint64(al))))
	if guarded && uint64(I) >= m.MaxMem || !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+2)) >= 1<<48 {
		panic(oob{})
	}
	nx = int32(*(*uint16)(unsafe.Add(a, uint64(I))))
	if nw != nx {
		am = I
		bT = al
		goto E
	}
	iE = 2
	am = I + iE
	bT = al + iE
E:
	if uint64(ec) <= uint64(am) {
		fj = am
		goto F
	}
	if guarded && uint64(bT) >= m.MaxMem || !guarded && uint64(bT)|(m.MemSize.Load()-uint64(bT+1)) >= 1<<48 {
		panic(oob{})
	}
	ny = int32(*(*uint8)(unsafe.Add(a, uint64(bT))))
	if guarded && uint64(am) >= m.MaxMem || !guarded && uint64(am)|(m.MemSize.Load()-uint64(am+1)) >= 1<<48 {
		panic(oob{})
	}
	nz = int32(*(*uint8)(unsafe.Add(a, uint64(am))))
	fj = am + base.I64_extend_i32_u(base.B2i32(ny == nz))
F:
	iF = fj - aK
	j = bN + iF&4294967295
	bf = base.I32_wrap_i64(iF) + kI
	goto z
c1:
	aK = ec
	goto c2
c3:
	ah = dh
	aL = fd
	goto c6
c5:
	fe = iq ^ ir
	kG = base.I32_wrap_i64(fe)
	if kG != 0 {
		goto c9
	}
	bI = int64(uint64(fe) >> 32)
da:
	ng = base.B2i32(bI&65535 == 0)
	if bI&65535 == 0 {
		goto db
	}
	bJ = bI
dc:
	nh = base.B2i32(bJ&255 == 0)
	if bJ&255 == 0 {
		goto dd
	}
	bK = bJ
de:
	ni = base.B2i32(bK&15 == 0)
	if bK&15 == 0 {
		goto df
	}
	bL = bK
dg:
	nj = base.B2i32(bL&3 == 0)
	if bL&3 == 0 {
		goto dh
	}
	is = bL
di:
	if kG != 0 {
		goto dj
	}
	gh = 32
dk:
	if bI&65535 == 0 {
		goto dl
	}
	gi = gh
dm:
	if bJ&255 == 0 {
		goto dn
	}
	gj = gi
do:
	if bK&15 == 0 {
		goto dp
	}
	gk = gj
dq:
	if bL&3 == 0 {
		goto dr
	}
	kH = gk
ds:
	fg = bH + base.I64_extend_i32_u(int32(uint32((base.I32_wrap_i64(is)^-1)&1+kH)>>3))
	goto C
c9:
	bI = fe
	goto da
db:
	bJ = int64(uint64(bI) >> 16)
	goto dc
dd:
	bK = int64(uint64(bJ) >> 8)
	goto de
df:
	bL = int64(uint64(bK) >> 4)
	goto dg
dh:
	is = int64(uint64(bL) >> 2)
	goto di
dj:
	gh = 0
	goto dk
dl:
	gi = gh | 16
	goto dm
dn:
	gj = gi | 8
	goto do
dp:
	gk = gj | 4
	goto dq
dr:
	kH = gk + 2
	goto ds
c7:
	if guarded {
		if uint64(c) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(bN) >= m.MaxMem {
			panic(oob{})
		}
	}
	bO = bN
	dj = c
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(dj)|(m.MemSize.Load()-uint64(dj+8)) >= 1<<48 {
		panic(oob{})
	}
	iy = *(*int64)(unsafe.Add(a, uint64(dj)))
	if !guarded && uint64(bO)|(m.MemSize.Load()-uint64(bO+8)) >= 1<<48 {
		panic(oob{})
	}
	iz = *(*int64)(unsafe.Add(a, uint64(bO)))
	if iy != iz {
		goto du
	}
	iB = 8
	iC = dj + iB
	fi = bO + iB
	if uint64(fi) < uint64(aI) {
		bO = fi
		dj = iC
		goto dt
	}
	ak = fi
	aM = iC
	goto c8
du:
	fh = iy ^ iz
	kJ = base.I32_wrap_i64(fh)
	if kJ != 0 {
		goto dv
	}
	bP = int64(uint64(fh) >> 32)
dw:
	nq = base.B2i32(bP&65535 == 0)
	if bP&65535 == 0 {
		goto dx
	}
	bQ = bP
dy:
	nr = base.B2i32(bQ&255 == 0)
	if bQ&255 == 0 {
		goto dz
	}
	bR = bQ
dA:
	ns = base.B2i32(bR&15 == 0)
	if bR&15 == 0 {
		goto dB
	}
	bS = bR
dC:
	nt = base.B2i32(bS&3 == 0)
	if bS&3 == 0 {
		goto dD
	}
	iA = bS
dE:
	if kJ != 0 {
		goto dF
	}
	gl = 32
dG:
	if bP&65535 == 0 {
		goto dH
	}
	gm = gl
dI:
	if bQ&255 == 0 {
		goto dJ
	}
	gn = gm
dK:
	if bR&15 == 0 {
		goto dL
	}
	gp = gn
dM:
	if bS&3 == 0 {
		goto dN
	}
	kK = gp
dO:
	fj = bO + base.I64_extend_i32_u(int32(uint32((base.I32_wrap_i64(iA)^-1)&1+kK)>>3))
	goto F
dv:
	bP = fh
	goto dw
dx:
	bQ = int64(uint64(bP) >> 16)
	goto dy
dz:
	bR = int64(uint64(bQ) >> 8)
	goto dA
dB:
	bS = int64(uint64(bR) >> 4)
	goto dC
dD:
	iA = int64(uint64(bS) >> 2)
	goto dE
dF:
	gl = 0
	goto dG
dH:
	gm = gl | 16
	goto dI
dJ:
	gn = gm | 8
	goto dK
dL:
	gp = gn | 4
	goto dM
dN:
	kK = gp + 2
	goto dO
cN:
	an = dk
	aN = fk
	goto cQ
cP:
	fl = iH ^ iI
	kL = base.I32_wrap_i64(fl)
	if kL != 0 {
		goto dP
	}
	bV = int64(uint64(fl) >> 32)
dQ:
	nA = base.B2i32(bV&65535 == 0)
	if bV&65535 == 0 {
		goto dR
	}
	bW = bV
dS:
	nB = base.B2i32(bW&255 == 0)
	if bW&255 == 0 {
		goto dT
	}
	bX = bW
dU:
	nC = base.B2i32(bX&15 == 0)
	if bX&15 == 0 {
		goto dV
	}
	bY = bX
dW:
	nD = base.B2i32(bY&3 == 0)
	if bY&3 == 0 {
		goto dX
	}
	iJ = bY
dY:
	if kL != 0 {
		goto dZ
	}
	gq = 32
d0:
	if bV&65535 == 0 {
		goto d1
	}
	gr = gq
d2:
	if bW&255 == 0 {
		goto d3
	}
	gs = gr
d4:
	if bX&15 == 0 {
		goto d5
	}
	gt = gs
d6:
	if bY&3 == 0 {
		goto d7
	}
	kM = gt
d8:
	fn = bU + base.I64_extend_i32_u(int32(uint32((base.I32_wrap_i64(iJ)^-1)&1+kM)>>3))
	goto y
dP:
	bV = fl
	goto dQ
dR:
	bW = int64(uint64(bV) >> 16)
	goto dS
dT:
	bX = int64(uint64(bW) >> 8)
	goto dU
dV:
	bY = int64(uint64(bX) >> 4)
	goto dW
dX:
	iJ = int64(uint64(bY) >> 2)
	goto dY
dZ:
	gq = 0
	goto d0
d1:
	gr = gq | 16
	goto d2
d3:
	gs = gr | 8
	goto d4
d5:
	gt = gs | 4
	goto d6
d7:
	kM = gt + 2
	goto d8
cR:
	kO = 15
	nK = kN + kO
	*(*uint8)(unsafe.Add(a, uint64(a8))) = uint8(nK)
	if !guarded && uint64(b0)|(m.MemSize.Load()-uint64(b0+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b0))) = -1
	eD = bf - kO
	if uint32(eD) < 1020 {
		fo = b0
		eE = eD
		goto G
	}
	kP = bf - 1035
	kQ = base.I32_div_u_s(kP, int32(1020))
	kR = 7
	if kQ&kR != kR {
		goto d9
	}
	ej = b0
	gu = eD
ea:
	if uint32(kP) < 7140 {
		fo = ej
		eE = gu
		goto G
	}
	if guarded {
		if uint64(ej)+28 >= m.MaxMem {
			panic(oob{})
		}
	}
	g = ej
	kW = gu
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = -1
	if !guarded && uint64(g+28)|(m.MemSize.Load()-uint64(g+28+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+28))) = ek
	if guarded && uint64(g+20) >= m.MaxMem || !guarded && uint64(g+20)|(m.MemSize.Load()-uint64(g+20+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+20))) = ek
	if guarded && uint64(g+12) >= m.MaxMem || !guarded && uint64(g+12)|(m.MemSize.Load()-uint64(g+12+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+12))) = ek
	if guarded && uint64(g+4) >= m.MaxMem || !guarded && uint64(g+4)|(m.MemSize.Load()-uint64(g+4+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+4))) = ek
	iQ = g + 32
	gv = kW - 8160
	if 1019 < uint32(gv) {
		g = iQ
		kW = gv
		goto eb
	}
	fo = iQ
	eE = gv
G:
	kX = base.I32_div_u_s(eE&65535, int32(255))
	dn = fo + base.I64_extend_i32_u(kX)
	nL = eE + kX
	if guarded && uint64(dn) >= m.MaxMem || !guarded && uint64(dn)|(m.MemSize.Load()-uint64(dn+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dn))) = uint8(nL)
	K = dn + 1
	goto cS
d9:
	if guarded {
		if uint64(ag+6) >= m.MaxMem {
			panic(oob{})
		}
	}
	dm = ag + 6
	kS = eD
	kT = (kQ + 1) & 7
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(dm)|(m.MemSize.Load()-uint64(dm+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(dm))) = -1
	iP = dm + 4
	kU = kS - 1020
	kV = kT - 1
	if kV != 0 {
		dm = iP
		kS = kU
		kT = kV
		goto ec
	}
	ej = iP - 4
	gu = kU
	goto ea
k:
	goto c0
cT:
	b1 = h5
	goto cU
cV:
	iR = C
	goto cW
cx:
	nR = 240
	if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(o))) = uint8(nR)
	fp = o + 1
	fq = aO - 15
	if 255 <= uint64(fq) {
		goto ed
	}
	b3 = fp
	iV = fq
ee:
	if guarded && uint64(b3) >= m.MaxMem || !guarded && uint64(b3)|(m.MemSize.Load()-uint64(b3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b3))) = uint8(iV)
	iW = b3
	goto cy
ed:
	if guarded {
		if uint64(fp) >= m.MaxMem {
			panic(oob{})
		}
	}
	dt = fp
	iT = fq
ef:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nS = 255
	if !guarded && uint64(dt)|(m.MemSize.Load()-uint64(dt+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dt))) = uint8(nS)
	iU = dt + 1
	fr = iT - 255
	if 254 < uint64(fr) {
		dt = iU
		iT = fr
		goto ef
	}
	b3 = iU
	iV = fr
	goto ee
cz:
	base.MemoryCopy64(m, iX, b2, aO)
	goto cA
eg:
	p = Q
	cr = k
	goto c
eh:
	if uint64(bb) < uint64(c) {
		goto ei
	}
	eq = c
ej:
	if uint64(A) <= uint64(aq) {
		goto ek
	}
	if uint64(dw) <= uint64(eq) {
		goto el
	}
	dx = 0
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i8 = A + dx
	dy = i8 - 1
	if guarded && uint64(dy) >= m.MaxMem || !guarded && uint64(dy)|(m.MemSize.Load()-uint64(dy+1)) >= 1<<48 {
		panic(oob{})
	}
	nY = int32(*(*uint8)(unsafe.Add(a, uint64(dy))))
	dz = dx + (i2 ^ -1 + c + (eo + ep))
	if guarded && uint64(dz) >= m.MaxMem || !guarded && uint64(dz)|(m.MemSize.Load()-uint64(dz+1)) >= 1<<48 {
		panic(oob{})
	}
	nZ = int32(*(*uint8)(unsafe.Add(a, uint64(dz))))
	if nY != nZ {
		goto en
	}
	fv = dx - 1
	if base.B2i32(uint64(aq) < uint64(dy))&base.B2i32(uint64(eq) < uint64(dz)) != 0 {
		dx = fv
		goto em
	}
	er = eo + a9 + fv
	b4 = A + fv
l:
	dA = z + 1
	i9 = b4 - aq
	ja = i9 & 4294967295
	eF = base.I32_wrap_i64(i9)
	n0 = base.I32_div_u_s(eF, int32(255))
	if uint64(iZ) < uint64(dA+ja+base.I64_extend_i32_u(n0)+8) {
		T = i
		goto a
	}
	if 15 <= uint32(eF) {
		goto eo
	}
	n2 = eF << 4
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(z))) = uint8(n2)
	es = dA
ep:
	jc = ja + es
	if guarded {
		if uint64(aq) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(es) >= m.MaxMem {
			panic(oob{})
		}
	}
	dC = es
	dD = aq
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(dD)|(m.MemSize.Load()-uint64(dD+8)) >= 1<<48 {
		panic(oob{})
	}
	lZ = *(*int64)(unsafe.Add(a, uint64(dD)))
	if !guarded && uint64(dC)|(m.MemSize.Load()-uint64(dC+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dC))) = lZ
	jd = 8
	je = dC + jd
	if uint64(je) < uint64(jc) {
		dC = je
		dD = dD + jd
		goto eq
	}
	ar = jc
	bc = b4
	et = er
	jf = eq
	jg = ep
	bd = z
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l3 = bc - et
	if guarded && uint64(ar) >= m.MaxMem || !guarded && uint64(ar)|(m.MemSize.Load()-uint64(ar+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(ar))) = uint16(l3)
	if jf == C {
		goto es
	}
	jB = 4
	fD = et + jB
	dH = bc + jB
	if uint64(aP) <= uint64(dH) {
		goto et
	}
	if guarded {
		if uint64(fD) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(dH) >= m.MaxMem {
			panic(oob{})
		}
	}
	cj = dH
	dI = fD
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(dI)|(m.MemSize.Load()-uint64(dI+8)) >= 1<<48 {
		panic(oob{})
	}
	jC = *(*int64)(unsafe.Add(a, uint64(dI)))
	if !guarded && uint64(cj)|(m.MemSize.Load()-uint64(cj+8)) >= 1<<48 {
		panic(oob{})
	}
	jD = *(*int64)(unsafe.Add(a, uint64(cj)))
	if jC != jD {
		goto ev
	}
	jF = 8
	jG = dI + jF
	fF = cj + jF
	if uint64(fF) < uint64(aP) {
		cj = fF
		dI = jG
		goto eu
	}
	ay = fF
	aT = jG
ew:
	if uint64(i4) <= uint64(ay) {
		P = ay
		az = aT
		goto H
	}
	if guarded && uint64(aT) >= m.MaxMem || !guarded && uint64(aT)|(m.MemSize.Load()-uint64(aT+4)) >= 1<<48 {
		panic(oob{})
	}
	or = *(*int32)(unsafe.Add(a, uint64(aT)))
	if guarded && uint64(ay) >= m.MaxMem || !guarded && uint64(ay)|(m.MemSize.Load()-uint64(ay+4)) >= 1<<48 {
		panic(oob{})
	}
	os = *(*int32)(unsafe.Add(a, uint64(ay)))
	if or != os {
		P = ay
		az = aT
		goto H
	}
	jH = 4
	P = ay + jH
	az = aT + jH
H:
	if uint64(i3) <= uint64(P) {
		aA = P
		co = az
		goto I
	}
	if guarded && uint64(az) >= m.MaxMem || !guarded && uint64(az)|(m.MemSize.Load()-uint64(az+2)) >= 1<<48 {
		panic(oob{})
	}
	ot = int32(*(*uint16)(unsafe.Add(a, uint64(az))))
	if guarded && uint64(P) >= m.MaxMem || !guarded && uint64(P)|(m.MemSize.Load()-uint64(P+2)) >= 1<<48 {
		panic(oob{})
	}
	ou = int32(*(*uint16)(unsafe.Add(a, uint64(P))))
	if ot != ou {
		aA = P
		co = az
		goto I
	}
	jI = 2
	aA = P + jI
	co = az + jI
I:
	if uint64(en) <= uint64(aA) {
		fG = aA
		goto J
	}
	if guarded && uint64(co) >= m.MaxMem || !guarded && uint64(co)|(m.MemSize.Load()-uint64(co+1)) >= 1<<48 {
		panic(oob{})
	}
	ov = int32(*(*uint8)(unsafe.Add(a, uint64(co))))
	if guarded && uint64(aA) >= m.MaxMem || !guarded && uint64(aA)|(m.MemSize.Load()-uint64(aA+1)) >= 1<<48 {
		panic(oob{})
	}
	ow = int32(*(*uint8)(unsafe.Add(a, uint64(aA))))
	fG = aA + base.I64_extend_i32_u(base.B2i32(ov == ow))
J:
	jJ = fG - dH
	k = bc + (jJ+4)&4294967295
	bg = base.I32_wrap_i64(jJ)
K:
	if uint64(iZ) < uint64(ar+base.I64_extend_i32_u(int32(uint32(bg)>>8))+8) {
		T = i
		goto a
	}
	cp = ar + 2
	if guarded && uint64(bd) >= m.MaxMem || !guarded && uint64(bd)|(m.MemSize.Load()-uint64(bd+1)) >= 1<<48 {
		panic(oob{})
	}
	la = int32(*(*uint8)(unsafe.Add(a, uint64(bd))))
	if 15 <= uint32(bg) {
		goto ex
	}
	oz = la + bg
	*(*uint8)(unsafe.Add(a, uint64(bd))) = uint8(oz)
	Q = cp
ey:
	if uint64(aP) < uint64(k) {
		p = Q
		cr = k
		goto c
	}
	dL = k - 2
	if guarded && uint64(dL) >= m.MaxMem || !guarded && uint64(dL)|(m.MemSize.Load()-uint64(dL+8)) >= 1<<48 {
		panic(oob{})
	}
	ew = *(*int64)(unsafe.Add(a, uint64(dL)))
	dM = -3523014627271114752
	dN = 50
	dO = 16380
	l4 = dL - a9
	if guarded && uint64(d+int64(uint64(ew*dM)>>(uint(dN)%64))&dO) >= m.MaxMem || !guarded && uint64(d+int64(uint64(ew*dM)>>(uint(dN)%64))&dO)|(m.MemSize.Load()-uint64(d+int64(uint64(ew*dM)>>(uint(dN)%64))&dO+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint32)(unsafe.Add(a, uint64(d+int64(uint64(ew*dM)>>(uint(dN)%64))&dO))) = uint32(l4)
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+8)) >= 1<<48 {
		panic(oob{})
	}
	l5 = *(*int64)(unsafe.Add(a, uint64(k)))
	dP = d + int64(uint64(l5*dM)>>(uint(dN)%64))&dO
	if guarded && uint64(dP) >= m.MaxMem || !guarded && uint64(dP)|(m.MemSize.Load()-uint64(dP+4)) >= 1<<48 {
		panic(oob{})
	}
	l6 = int64(*(*uint32)(unsafe.Add(a, uint64(dP))))
	l7 = k - a9
	*(*uint32)(unsafe.Add(a, uint64(dP))) = uint32(l7)
	aB = l6 + a9
	if uint64(aB+65535) < uint64(k) {
		goto L
	}
	oA = base.B2i32(uint64(aB) < uint64(c))
	if uint64(aB) < uint64(c) {
		goto ez
	}
	cq = 0
eA:
	if guarded && uint64(aB+cq) >= m.MaxMem || !guarded && uint64(aB+cq)|(m.MemSize.Load()-uint64(aB+cq+4)) >= 1<<48 {
		panic(oob{})
	}
	oB = *(*int32)(unsafe.Add(a, uint64(aB+cq)))
	oC = *(*int32)(unsafe.Add(a, uint64(k)))
	if oB != oC {
		goto L
	}
	if uint64(aB) < uint64(c) {
		goto eB
	}
	jM = c
eC:
	oD = 0
	if guarded && uint64(Q) >= m.MaxMem || !guarded && uint64(Q)|(m.MemSize.Load()-uint64(Q+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Q))) = uint8(oD)
	ar = Q + 1
	bc = k
	et = aB
	jf = jM
	jg = cq
	bd = Q
	goto er
aw:
	nV = base.B2i32(uint64(bb) < uint64(c))
	if uint64(bb) < uint64(c) {
		goto eD
	}
	ep = 0
eE:
	dw = bb + ep
	if guarded && uint64(dw) >= m.MaxMem || !guarded && uint64(dw)|(m.MemSize.Load()-uint64(dw+4)) >= 1<<48 {
		panic(oob{})
	}
	nW = *(*int32)(unsafe.Add(a, uint64(dw)))
	if guarded && uint64(A) >= m.MaxMem || !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+4)) >= 1<<48 {
		panic(oob{})
	}
	nX = *(*int32)(unsafe.Add(a, uint64(A)))
	if nW == nX {
		goto eh
	}
	goto ax
eD:
	ep = i1
	goto eE
ei:
	eq = C
	goto ej
ek:
	er = bb
	b4 = A
	goto l
el:
	er = bb
	b4 = A
	goto l
en:
	er = eo + a9 + dx
	b4 = i8
	goto l
eo:
	n1 = 240
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(z))) = uint8(n1)
	kZ = eF - 15
	if 255 <= kZ {
		goto eF
	}
	b5 = dA
	k2 = kZ
eG:
	if guarded && uint64(b5) >= m.MaxMem || !guarded && uint64(b5)|(m.MemSize.Load()-uint64(b5+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b5))) = uint8(k2)
	es = b5 + 1
	goto ep
eF:
	if guarded {
		if uint64(dA) >= m.MaxMem {
			panic(oob{})
		}
	}
	dB = dA
	k0 = base.I32_wrap_i64(b4) - base.I32_wrap_i64(aq) + 240
eH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k1 = 255
	if !guarded && uint64(dB)|(m.MemSize.Load()-uint64(dB+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dB))) = uint8(k1)
	jb = dB + 1
	gz = k0 - k1
	if 509 < uint32(gz) {
		dB = jb
		k0 = gz
		goto eH
	}
	b5 = jb
	k2 = gz - 255
	goto eG
eI:
	jN = k + 2
	if uint64(jN) <= uint64(aP) {
		z = Q
		aq = k
		i5 = jN
		goto au
	}
	goto eg
es:
	jh = et + jg
	ji = 4
	fw = jh + ji
	dE = bc + ji
	jj = bc + (i0 - jh)
	if uint64(en) < uint64(jj) {
		goto eJ
	}
	aQ = jj
eK:
	jk = aQ - 7
	if uint64(jk) <= uint64(dE) {
		goto eL
	}
	if guarded {
		if uint64(fw) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(dE) >= m.MaxMem {
			panic(oob{})
		}
	}
	b6 = dE
	dF = fw
eM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(dF)|(m.MemSize.Load()-uint64(dF+8)) >= 1<<48 {
		panic(oob{})
	}
	jl = *(*int64)(unsafe.Add(a, uint64(dF)))
	if !guarded && uint64(b6)|(m.MemSize.Load()-uint64(b6+8)) >= 1<<48 {
		panic(oob{})
	}
	jm = *(*int64)(unsafe.Add(a, uint64(b6)))
	if jl != jm {
		goto eN
	}
	jo = 8
	jp = dF + jo
	fy = b6 + jo
	if uint64(fy) < uint64(jk) {
		b6 = fy
		dF = jp
		goto eM
	}
	as = fy
	aR = jp
eO:
	if uint64(aQ-3) <= uint64(as) {
		N = as
		at = aR
		goto M
	}
	if guarded && uint64(aR) >= m.MaxMem || !guarded && uint64(aR)|(m.MemSize.Load()-uint64(aR+4)) >= 1<<48 {
		panic(oob{})
	}
	n7 = *(*int32)(unsafe.Add(a, uint64(aR)))
	if guarded && uint64(as) >= m.MaxMem || !guarded && uint64(as)|(m.MemSize.Load()-uint64(as+4)) >= 1<<48 {
		panic(oob{})
	}
	n8 = *(*int32)(unsafe.Add(a, uint64(as)))
	if n7 != n8 {
		N = as
		at = aR
		goto M
	}
	jq = 4
	N = as + jq
	at = aR + jq
M:
	if uint64(aQ-1) <= uint64(N) {
		au = N
		cb = at
		goto N
	}
	if guarded && uint64(at) >= m.MaxMem || !guarded && uint64(at)|(m.MemSize.Load()-uint64(at+2)) >= 1<<48 {
		panic(oob{})
	}
	n9 = int32(*(*uint16)(unsafe.Add(a, uint64(at))))
	if guarded && uint64(N) >= m.MaxMem || !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+2)) >= 1<<48 {
		panic(oob{})
	}
	oa = int32(*(*uint16)(unsafe.Add(a, uint64(N))))
	if n9 != oa {
		au = N
		cb = at
		goto N
	}
	jr = 2
	au = N + jr
	cb = at + jr
N:
	if uint64(aQ) <= uint64(au) {
		fz = au
		goto O
	}
	if guarded && uint64(cb) >= m.MaxMem || !guarded && uint64(cb)|(m.MemSize.Load()-uint64(cb+1)) >= 1<<48 {
		panic(oob{})
	}
	ob = int32(*(*uint8)(unsafe.Add(a, uint64(cb))))
	if guarded && uint64(au) >= m.MaxMem || !guarded && uint64(au)|(m.MemSize.Load()-uint64(au+1)) >= 1<<48 {
		panic(oob{})
	}
	oc = int32(*(*uint8)(unsafe.Add(a, uint64(au))))
	fz = au + base.I64_extend_i32_u(base.B2i32(ob == oc))
O:
	js = fz - dE
	k5 = base.I32_wrap_i64(js)
	cc = bc + (js+4)&4294967295
	if cc != aQ {
		k = cc
		bg = k5
		goto K
	}
	if uint64(aQ) < uint64(aP) {
		goto eP
	}
	av = cc
	aS = c
eQ:
	if uint64(i4) <= uint64(av) {
		O = av
		aw = aS
		goto P
	}
	if guarded && uint64(aS) >= m.MaxMem || !guarded && uint64(aS)|(m.MemSize.Load()-uint64(aS+4)) >= 1<<48 {
		panic(oob{})
	}
	oh = *(*int32)(unsafe.Add(a, uint64(aS)))
	if guarded && uint64(av) >= m.MaxMem || !guarded && uint64(av)|(m.MemSize.Load()-uint64(av+4)) >= 1<<48 {
		panic(oob{})
	}
	oi = *(*int32)(unsafe.Add(a, uint64(av)))
	if oh != oi {
		O = av
		aw = aS
		goto P
	}
	jy = 4
	O = av + jy
	aw = aS + jy
P:
	if uint64(i3) <= uint64(O) {
		ax = O
		ci = aw
		goto Q
	}
	if guarded && uint64(aw) >= m.MaxMem || !guarded && uint64(aw)|(m.MemSize.Load()-uint64(aw+2)) >= 1<<48 {
		panic(oob{})
	}
	oj = int32(*(*uint16)(unsafe.Add(a, uint64(aw))))
	if guarded && uint64(O) >= m.MaxMem || !guarded && uint64(O)|(m.MemSize.Load()-uint64(O+2)) >= 1<<48 {
		panic(oob{})
	}
	ok = int32(*(*uint16)(unsafe.Add(a, uint64(O))))
	if oj != ok {
		ax = O
		ci = aw
		goto Q
	}
	jz = 2
	ax = O + jz
	ci = aw + jz
Q:
	if uint64(en) <= uint64(ax) {
		fC = ax
		goto R
	}
	if guarded && uint64(ci) >= m.MaxMem || !guarded && uint64(ci)|(m.MemSize.Load()-uint64(ci+1)) >= 1<<48 {
		panic(oob{})
	}
	ol = int32(*(*uint8)(unsafe.Add(a, uint64(ci))))
	if guarded && uint64(ax) >= m.MaxMem || !guarded && uint64(ax)|(m.MemSize.Load()-uint64(ax+1)) >= 1<<48 {
		panic(oob{})
	}
	om = int32(*(*uint8)(unsafe.Add(a, uint64(ax))))
	fC = ax + base.I64_extend_i32_u(base.B2i32(ol == om))
R:
	jA = fC - aQ
	k = cc + jA&4294967295
	bg = base.I32_wrap_i64(jA) + k5
	goto K
eJ:
	aQ = en
	goto eK
eL:
	as = dE
	aR = fw
	goto eO
eN:
	fx = jl ^ jm
	k3 = base.I32_wrap_i64(fx)
	if k3 != 0 {
		goto eR
	}
	b7 = int64(uint64(fx) >> 32)
eS:
	n3 = base.B2i32(b7&65535 == 0)
	if b7&65535 == 0 {
		goto eT
	}
	b8 = b7
eU:
	n4 = base.B2i32(b8&255 == 0)
	if b8&255 == 0 {
		goto eV
	}
	b9 = b8
eW:
	n5 = base.B2i32(b9&15 == 0)
	if b9&15 == 0 {
		goto eX
	}
	ca = b9
eY:
	n6 = base.B2i32(ca&3 == 0)
	if ca&3 == 0 {
		goto eZ
	}
	jn = ca
e0:
	if k3 != 0 {
		goto e1
	}
	gA = 32
e2:
	if b7&65535 == 0 {
		goto e3
	}
	gB = gA
e4:
	if b8&255 == 0 {
		goto e5
	}
	gC = gB
e6:
	if b9&15 == 0 {
		goto e7
	}
	gD = gC
e8:
	if ca&3 == 0 {
		goto e9
	}
	k4 = gD
fa:
	fz = b6 + base.I64_extend_i32_u(int32(uint32((base.I32_wrap_i64(jn)^-1)&1+k4)>>3))
	goto O
eR:
	b7 = fx
	goto eS
eT:
	b8 = int64(uint64(b7) >> 16)
	goto eU
eV:
	b9 = int64(uint64(b8) >> 8)
	goto eW
eX:
	ca = int64(uint64(b9) >> 4)
	goto eY
eZ:
	jn = int64(uint64(ca) >> 2)
	goto e0
e1:
	gA = 0
	goto e2
e3:
	gB = gA | 16
	goto e4
e5:
	gC = gB | 8
	goto e6
e7:
	gD = gC | 4
	goto e8
e9:
	k4 = gD + 2
	goto fa
eP:
	if guarded {
		if uint64(c) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(cc) >= m.MaxMem {
			panic(oob{})
		}
	}
	cd = cc
	dG = c
fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(dG)|(m.MemSize.Load()-uint64(dG+8)) >= 1<<48 {
		panic(oob{})
	}
	jt = *(*int64)(unsafe.Add(a, uint64(dG)))
	if !guarded && uint64(cd)|(m.MemSize.Load()-uint64(cd+8)) >= 1<<48 {
		panic(oob{})
	}
	ju = *(*int64)(unsafe.Add(a, uint64(cd)))
	if jt != ju {
		goto fc
	}
	jw = 8
	jx = dG + jw
	fB = cd + jw
	if uint64(fB) < uint64(aP) {
		cd = fB
		dG = jx
		goto fb
	}
	av = fB
	aS = jx
	goto eQ
fc:
	fA = jt ^ ju
	k6 = base.I32_wrap_i64(fA)
	if k6 != 0 {
		goto fd
	}
	ce = int64(uint64(fA) >> 32)
fe:
	od = base.B2i32(ce&65535 == 0)
	if ce&65535 == 0 {
		goto ff
	}
	cf = ce
fg:
	oe = base.B2i32(cf&255 == 0)
	if cf&255 == 0 {
		goto fh
	}
	cg = cf
fi:
	of = base.B2i32(cg&15 == 0)
	if cg&15 == 0 {
		goto fj
	}
	ch = cg
fk:
	og = base.B2i32(ch&3 == 0)
	if ch&3 == 0 {
		goto fl
	}
	jv = ch
fm:
	if k6 != 0 {
		goto fn
	}
	gE = 32
fo:
	if ce&65535 == 0 {
		goto fp
	}
	gF = gE
fq:
	if cf&255 == 0 {
		goto fr
	}
	gG = gF
fs:
	if cg&15 == 0 {
		goto ft
	}
	gH = gG
fu:
	if ch&3 == 0 {
		goto fv
	}
	k7 = gH
fw:
	fC = cd + base.I64_extend_i32_u(int32(uint32((base.I32_wrap_i64(jv)^-1)&1+k7)>>3))
	goto R
fd:
	ce = fA
	goto fe
ff:
	cf = int64(uint64(ce) >> 16)
	goto fg
fh:
	cg = int64(uint64(cf) >> 8)
	goto fi
fj:
	ch = int64(uint64(cg) >> 4)
	goto fk
fl:
	jv = int64(uint64(ch) >> 2)
	goto fm
fn:
	gE = 0
	goto fo
fp:
	gF = gE | 16
	goto fq
fr:
	gG = gF | 8
	goto fs
ft:
	gH = gG | 4
	goto fu
fv:
	k7 = gH + 2
	goto fw
et:
	ay = dH
	aT = fD
	goto ew
ev:
	fE = jC ^ jD
	k8 = base.I32_wrap_i64(fE)
	if k8 != 0 {
		goto fx
	}
	ck = int64(uint64(fE) >> 32)
fy:
	on = base.B2i32(ck&65535 == 0)
	if ck&65535 == 0 {
		goto fz
	}
	cl = ck
fA:
	oo = base.B2i32(cl&255 == 0)
	if cl&255 == 0 {
		goto fB
	}
	cm = cl
fC:
	op = base.B2i32(cm&15 == 0)
	if cm&15 == 0 {
		goto fD
	}
	cn = cm
fE:
	oq = base.B2i32(cn&3 == 0)
	if cn&3 == 0 {
		goto fF
	}
	jE = cn
fG:
	if k8 != 0 {
		goto fH
	}
	gI = 32
fI:
	if ck&65535 == 0 {
		goto fJ
	}
	gJ = gI
fK:
	if cl&255 == 0 {
		goto fL
	}
	gK = gJ
fM:
	if cm&15 == 0 {
		goto fN
	}
	gL = gK
fO:
	if cn&3 == 0 {
		goto fP
	}
	k9 = gL
fQ:
	fG = cj + base.I64_extend_i32_u(int32(uint32((base.I32_wrap_i64(jE)^-1)&1+k9)>>3))
	goto J
fx:
	ck = fE
	goto fy
fz:
	cl = int64(uint64(ck) >> 16)
	goto fA
fB:
	cm = int64(uint64(cl) >> 8)
	goto fC
fD:
	cn = int64(uint64(cm) >> 4)
	goto fE
fF:
	jE = int64(uint64(cn) >> 2)
	goto fG
fH:
	gI = 0
	goto fI
fJ:
	gJ = gI | 16
	goto fK
fL:
	gK = gJ | 8
	goto fM
fN:
	gL = gK | 4
	goto fO
fP:
	k9 = gL + 2
	goto fQ
ex:
	lb = 15
	ox = la + lb
	*(*uint8)(unsafe.Add(a, uint64(bd))) = uint8(ox)
	if !guarded && uint64(cp)|(m.MemSize.Load()-uint64(cp+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(cp))) = -1
	eG = bg - lb
	if uint32(eG) < 1020 {
		fH = cp
		eH = eG
		goto S
	}
	lc = bg - 1035
	ld = base.I32_div_u_s(lc, int32(1020))
	le = 7
	if ld&le != le {
		goto fR
	}
	eu = cp
	gM = eG
fS:
	if uint32(lc) < 7140 {
		fH = eu
		eH = gM
		goto S
	}
	if guarded {
		if uint64(eu)+28 >= m.MaxMem {
			panic(oob{})
		}
	}
	h = eu
	lj = gM
fT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = -1
	if !guarded && uint64(h+28)|(m.MemSize.Load()-uint64(h+28+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+28))) = ev
	if guarded && uint64(h+20) >= m.MaxMem || !guarded && uint64(h+20)|(m.MemSize.Load()-uint64(h+20+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+20))) = ev
	if guarded && uint64(h+12) >= m.MaxMem || !guarded && uint64(h+12)|(m.MemSize.Load()-uint64(h+12+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+12))) = ev
	if guarded && uint64(h+4) >= m.MaxMem || !guarded && uint64(h+4)|(m.MemSize.Load()-uint64(h+4+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+4))) = ev
	jL = h + 32
	gN = lj - 8160
	if 1019 < uint32(gN) {
		h = jL
		lj = gN
		goto fT
	}
	fH = jL
	eH = gN
S:
	lk = base.I32_div_u_s(eH&65535, int32(255))
	dK = fH + base.I64_extend_i32_u(lk)
	oy = eH + lk
	if guarded && uint64(dK) >= m.MaxMem || !guarded && uint64(dK)|(m.MemSize.Load()-uint64(dK+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dK))) = uint8(oy)
	Q = dK + 1
	goto ey
fR:
	if guarded {
		if uint64(ar+6) >= m.MaxMem {
			panic(oob{})
		}
	}
	dJ = ar + 6
	lf = eG
	lg = (ld + 1) & 7
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(dJ)|(m.MemSize.Load()-uint64(dJ+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(dJ))) = -1
	jK = dJ + 4
	lh = lf - 1020
	li = lg - 1
	if li != 0 {
		dJ = jK
		lf = lh
		lg = li
		goto fU
	}
	eu = jK - 4
	gM = lh
	goto fS
L:
	goto eI
ez:
	cq = i1
	goto eA
eB:
	jM = C
	goto eC
ay:
	oE = 240
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(p))) = uint8(oE)
	fI = p + 1
	fJ = aU - 15
	if 255 <= uint64(fJ) {
		goto fV
	}
	cs = fI
	jQ = fJ
fW:
	if guarded && uint64(cs) >= m.MaxMem || !guarded && uint64(cs)|(m.MemSize.Load()-uint64(cs+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cs))) = uint8(jQ)
	jR = cs
	goto az
fV:
	if guarded {
		if uint64(fI) >= m.MaxMem {
			panic(oob{})
		}
	}
	dQ = fI
	jO = fJ
fX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oF = 255
	if !guarded && uint64(dQ)|(m.MemSize.Load()-uint64(dQ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dQ))) = uint8(oF)
	jP = dQ + 1
	fK = jO - 255
	if 254 < uint64(fK) {
		dQ = jP
		jO = fK
		goto fX
	}
	cs = jP
	jQ = fK
	goto fW
aA:
	base.MemoryCopy64(m, jS, cr, aU)
	goto aB
X:
	m.StepsLeft = b
	return -22
}
func Fn11269(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	j := m.StepsLeft
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	i := m.M
	var E, an, P, ao, ap, Q, p, F, aq, ar, R, e, a, h, as, at int32
	var f, g, au, S, s, T, U, av, aw, ax, n int32
	var ay, x, q, A, B, o, C, u, y, V, W, X, Y, Z, aa, ab int64
	var v, G, ac, H, az, w, c, b, d, k, ad, I, J, l, z, K int64
	var ae, af, ag, L, ah, N, ai, t, O, r, aj, ak, al, D, am int64
	_ = at
	E = 0
	ay = m.G0
	x = 32
	q = ay - x
	m.G0 = q
	if guarded && uint64(l1+x) >= m.MaxMem || !guarded && uint64(l1+x)|(m.MemSize.Load()-uint64(l1+x+8)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int64)(unsafe.Add(i, uint64(l1+x)))
	if guarded && uint64(A+76) >= m.MaxMem || !guarded && uint64(A+76)|(m.MemSize.Load()-uint64(A+76+4)) >= 1<<48 {
		panic(oob{})
	}
	B = int64(*(*uint32)(unsafe.Add(i, uint64(A+76))))
	if guarded && uint64(B&1048575<<3+12077008) >= m.MaxMem || !guarded && uint64(B&1048575<<3+12077008)|(m.MemSize.Load()-uint64(B&1048575<<3+12077008+8)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(i, uint64(B&1048575<<3+12077008)))
	if guarded && uint64(l2+4) >= m.MaxMem || !guarded && uint64(l2+4)|(m.MemSize.Load()-uint64(l2+4+4)) >= 1<<48 {
		panic(oob{})
	}
	an = *(*int32)(unsafe.Add(i, uint64(l2+4)))
	m.StepsLeft = j - 1
	P = Fn11270(m, l1, an)
	i = m.M
	j = m.StepsLeft
	if P != 0 {
		n = P
		goto f
	}
	if guarded && uint64(o+11) >= m.MaxMem || !guarded && uint64(o+11)|(m.MemSize.Load()-uint64(o+11+1)) >= 1<<48 {
		panic(oob{})
	}
	ao = int32(*(*uint8)(unsafe.Add(i, uint64(o+11))))
	if ao&32 != 0 {
		goto n
	}
	Q = 0
o:
	C = l2 + 48
	u = 0
	if !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(i, uint64(C))) = u
	if !guarded && uint64(l2+56)|(m.MemSize.Load()-uint64(l2+56+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(i, uint64(l2+56))) = u
	*(*int64)(unsafe.Add(i, uint64(l2+40))) = u
	*(*int64)(unsafe.Add(i, uint64(l2+32))) = u
	*(*int64)(unsafe.Add(i, uint64(l2+24))) = u
	*(*int64)(unsafe.Add(i, uint64(l2+16))) = u
	y = l2 + 8
	*(*int64)(unsafe.Add(i, uint64(y))) = u
	*(*int32)(unsafe.Add(i, uint64(C))) = Q
	p = -22
	F = *(*int32)(unsafe.Add(i, uint64(l2+4)))
	switch F - 1 {
	case 0, 8:
		goto p
	case 1, 9:
		goto q
	case 2:
		goto r
	default:
		n = p
	case 10:
		goto s
	case 11:
		goto t
	case 12:
		goto u
	case 13:
		goto v
	}
f:
	m.G0 = q + 32
	m.StepsLeft = j
	return n
n:
	if !guarded && uint64(l2+48)|(m.MemSize.Load()-uint64(l2+48+4)) >= 1<<48 {
		panic(oob{})
	}
	ap = *(*int32)(unsafe.Add(i, uint64(l2+48)))
	Q = ap
	goto o
g:
	m.StepsLeft = j - 1
	R = m.T0[v].(func(*base.Module, int64, int64, int64) int32)(m, l1, 0, l2)
	i = m.M
	j = m.StepsLeft
	if R != 0 {
		n = R
		goto f
	}
	e = 0
	G = l2 + 44
	a = *(*int32)(unsafe.Add(i, uint64(G)))
	if a <= 892420695 {
		goto w
	}
	if a <= 1162166895 {
		goto x
	}
	if a <= 1345597784 {
		goto y
	}
	if a <= 1448433984 {
		goto z
	}
	if a <= 1497715270 {
		goto A
	}
	if a <= 1647538280 {
		goto B
	}
	if a <= 1915973736 {
		goto C
	}
	if a == 1915973737 {
		goto D
	}
	if a != 2033414249 {
		goto b
	}
	b = 781536
a:
	d = b
	f = e
	g = E
d:
	au = *(*int32)(unsafe.Add(i, uint64(l2+4)))
	if au == 13 {
		goto E
	}
F:
	if f != 0 {
		goto k
	}
	k = l2 + 12
	ad = 32
	I = 0
	if (k|d)&7 != I {
		ah = ad
		N = I
		goto G
	}
	if guarded {
		if uint64(d) >= m.MaxMem {
			panic(oob{})
		}
	}
	J = ad
	l = I
H:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	if !guarded && uint64(d+l)|(m.MemSize.Load()-uint64(d+l+8)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int64)(unsafe.Add(i, uint64(d+l)))
	K = (z ^ -1) & (z - 72340172838076673) & -9187201950435737472
	if K != 0 {
		goto I
	}
	if J == 8 {
		goto J
	}
	if guarded && uint64(k+l) >= m.MaxMem || !guarded && uint64(k+l)|(m.MemSize.Load()-uint64(k+l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(i, uint64(k+l))) = z
	af = 8
	ag = l + af
	L = J - af
	if 7 < uint64(L) {
		J = L
		l = ag
		goto H
	}
	ah = L
	N = ag
G:
	ai = ah - 1
	t = ai + N
	O = ai
	r = N
K:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	if O == 0 {
		goto L
	}
	if guarded && uint64(d+r) >= m.MaxMem || !guarded && uint64(d+r)|(m.MemSize.Load()-uint64(d+r+1)) >= 1<<48 {
		panic(oob{})
	}
	U = int32(*(*uint8)(unsafe.Add(i, uint64(d+r))))
	if guarded && uint64(k+r) >= m.MaxMem || !guarded && uint64(k+r)|(m.MemSize.Load()-uint64(k+r+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(i, uint64(k+r))) = uint8(U)
	aj = 1
	ak = r + aj
	if U != 0 {
		O = O - aj
		r = ak
		goto K
	}
	D = ak - 1
i:
	if 0 <= D {
		goto k
	}
	am = 0
	m.StepsLeft = j - 1
	Fn427(m, 774365, 1591, am, am)
	i = m.M
	j = m.StepsLeft
k:
	ax = *(*int32)(unsafe.Add(i, uint64(y)))
	*(*int32)(unsafe.Add(i, uint64(y))) = ax | g
	n = 0
	goto f
v:
	if guarded && uint64(l0+56) >= m.MaxMem || !guarded && uint64(l0+56)|(m.MemSize.Load()-uint64(l0+56+8)) >= 1<<48 {
		panic(oob{})
	}
	ab = *(*int64)(unsafe.Add(i, uint64(l0+56)))
	if ab == 0 {
		n = p
		goto f
	}
	v = ab
	goto g
u:
	if guarded && uint64(l0+48) >= m.MaxMem || !guarded && uint64(l0+48)|(m.MemSize.Load()-uint64(l0+48+8)) >= 1<<48 {
		panic(oob{})
	}
	aa = *(*int64)(unsafe.Add(i, uint64(l0+48)))
	if aa != 0 {
		v = aa
		goto g
	}
	n = p
	goto f
t:
	if guarded && uint64(l0+40) >= m.MaxMem || !guarded && uint64(l0+40)|(m.MemSize.Load()-uint64(l0+40+8)) >= 1<<48 {
		panic(oob{})
	}
	Z = *(*int64)(unsafe.Add(i, uint64(l0+40)))
	if Z != 0 {
		v = Z
		goto g
	}
	n = p
	goto f
s:
	if guarded && uint64(l0+32) >= m.MaxMem || !guarded && uint64(l0+32)|(m.MemSize.Load()-uint64(l0+32+8)) >= 1<<48 {
		panic(oob{})
	}
	Y = *(*int64)(unsafe.Add(i, uint64(l0+32)))
	if Y != 0 {
		v = Y
		goto g
	}
	n = p
	goto f
q:
	if guarded && uint64(o+9) >= m.MaxMem || !guarded && uint64(o+9)|(m.MemSize.Load()-uint64(o+9+1)) >= 1<<48 {
		panic(oob{})
	}
	ar = int32(*(*uint8)(unsafe.Add(i, uint64(o+9))))
	if base.B2i32(F != 10) == base.B2i32(ar&96 != 0) {
		n = p
		goto f
	}
	if guarded && uint64(l0+24) >= m.MaxMem || !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	X = *(*int64)(unsafe.Add(i, uint64(l0+24)))
	if X != 0 {
		v = X
		goto g
	}
	n = p
	goto f
r:
	if guarded && uint64(l0+16) >= m.MaxMem || !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	W = *(*int64)(unsafe.Add(i, uint64(l0+16)))
	if W != 0 {
		v = W
		goto g
	}
	n = p
	goto f
p:
	if guarded && uint64(o+9) >= m.MaxMem || !guarded && uint64(o+9)|(m.MemSize.Load()-uint64(o+9+1)) >= 1<<48 {
		panic(oob{})
	}
	aq = int32(*(*uint8)(unsafe.Add(i, uint64(o+9))))
	if base.B2i32(F != 9) == base.B2i32(aq&80 != 0) {
		n = p
		goto f
	}
	if guarded && uint64(l0+8) >= m.MaxMem || !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
		panic(oob{})
	}
	V = *(*int64)(unsafe.Add(i, uint64(l0+8)))
	if V != 0 {
		v = V
		goto g
	}
	n = p
	goto f
M:
	b = 782308
	goto a
c:
	d = c
	f = e
	g = E
	goto d
b:
	h = 1
	if a <= 1127559224 {
		goto N
	}
	if a <= 1229141330 {
		goto O
	}
	if a <= 1379030092 {
		goto P
	}
	if a <= 1481527122 {
		goto Q
	}
	if a <= 1731281743 {
		goto R
	}
	if a == 1731281744 {
		goto S
	}
	if a != 1731347280 {
		goto e
	}
	d = 786374
	f = e
	g = h
	goto d
T:
	if a == 825382478 {
		goto M
	}
	goto b
U:
	c = 785274
	goto c
V:
	c = 785214
	goto c
W:
	c = 785075
	goto c
X:
	c = 785049
	goto c
Y:
	c = 785030
	goto c
Z:
	c = 785011
	goto c
aa:
	c = 784992
	goto c
ab:
	c = 784960
	goto c
ac:
	c = 784908
	goto c
ad:
	c = 784888
	goto c
ae:
	c = 784856
	goto c
af:
	c = 784793
	goto c
ag:
	c = 784765
	goto c
ah:
	c = 784713
	goto c
ai:
	c = 784629
	goto c
aj:
	c = 784590
	goto c
ak:
	c = 784544
	goto c
al:
	c = 784519
	goto c
am:
	c = 784468
	goto c
an:
	c = 784441
	goto c
ao:
	c = 784421
	goto c
ap:
	c = 784400
	goto c
aq:
	c = 784379
	goto c
ar:
	if a != 942752592 {
		goto b
	}
	c = 784358
	goto c
as:
	c = 784326
	goto c
at:
	if a != 875647811 {
		goto b
	}
	c = 784312
	goto c
au:
	c = 784287
	goto c
av:
	c = 784276
	goto c
aw:
	c = 784256
	goto c
ax:
	c = 784211
	goto c
ay:
	c = 784157
	goto c
az:
	c = 784143
	goto c
aA:
	c = 784115
	goto c
aB:
	c = 784036
	goto c
aC:
	c = 784013
	goto c
aD:
	c = 783990
	goto c
l:
	b = 783968
	goto a
aE:
	c = 783908
	goto c
aF:
	c = 783878
	goto c
aG:
	c = 783848
	goto c
aH:
	c = 783825
	goto c
aI:
	c = 783802
	goto c
aJ:
	c = 783756
	goto c
aK:
	c = 783734
	goto c
aL:
	c = 783704
	goto c
aM:
	c = 783644
	goto c
aN:
	c = 783591
	goto c
aO:
	c = 783568
	goto c
aP:
	c = 783545
	goto c
aQ:
	c = 783522
	goto c
aR:
	c = 783500
	goto c
aS:
	c = 783471
	goto c
aT:
	c = 783413
	goto c
aU:
	c = 783384
	goto c
aV:
	c = 783354
	goto c
aW:
	c = 783324
	goto c
aX:
	c = 783294
	goto c
aY:
	c = 783264
	goto c
D:
	c = 783234
	goto c
aZ:
	c = 783204
	goto c
a0:
	c = 783144
	goto c
a1:
	c = 783114
	goto c
a2:
	c = 783024
	goto c
a3:
	b = 783001
	goto a
a4:
	b = 782955
	goto a
a5:
	b = 782932
	goto a
a6:
	b = 782910
	goto a
a7:
	b = 782866
	goto a
a8:
	if a != 842288473 {
		goto b
	}
	b = 782821
	goto a
a9:
	b = 782798
	goto a
ba:
	b = 782775
	goto a
bb:
	b = 782752
	goto a
bc:
	b = 782729
	goto a
bd:
	b = 782706
	goto a
be:
	b = 782682
	goto a
bf:
	b = 782655
	goto a
bg:
	b = 782628
	goto a
bh:
	b = 782611
	goto a
bi:
	b = 782594
	goto a
bj:
	b = 782577
	goto a
bk:
	b = 782560
	goto a
m:
	b = 782529
	goto a
bl:
	b = 782503
	goto a
bm:
	b = 782477
	goto a
bn:
	b = 782453
	goto a
bo:
	b = 782435
	goto a
bp:
	b = 782417
	goto a
bq:
	b = 782406
	goto a
br:
	if a != 875714126 {
		goto b
	}
	b = 782395
	goto a
bs:
	b = 782357
	goto a
bt:
	b = 782297
	goto a
bu:
	b = 782256
	goto a
bv:
	b = 782213
	goto a
bw:
	b = 782196
	goto a
bx:
	b = 782156
	goto a
by:
	b = 782116
	goto a
bz:
	b = 782096
	goto a
bA:
	b = 782076
	goto a
bB:
	b = 782031
	goto a
bC:
	b = 782014
	goto a
bD:
	b = 781970
	goto a
bE:
	b = 781934
	goto a
bF:
	b = 781906
	goto a
bG:
	b = 781884
	goto a
bH:
	b = 781873
	goto a
bI:
	b = 781862
	goto a
bJ:
	b = 781845
	goto a
bK:
	b = 781828
	goto a
bL:
	b = 781803
	goto a
bM:
	b = 781789
	goto a
bN:
	b = 781728
	goto a
bO:
	b = 781715
	goto a
bP:
	b = 781686
	goto a
bQ:
	b = 781598
	goto a
bR:
	b = 781567
	goto a
bS:
	b = 781505
	goto a
bT:
	b = 781459
	goto a
bU:
	b = 781442
	goto a
bV:
	b = 781425
	goto a
bW:
	b = 781396
	goto a
bX:
	b = 781362
	goto a
bY:
	b = 781330
	goto a
bZ:
	b = 781314
	goto a
b0:
	if a != 842085442 {
		goto b
	}
	b = 781296
	goto a
b1:
	b = 781279
	goto a
b2:
	b = 781259
	goto a
b3:
	b = 781239
	goto a
b4:
	b = 781216
	goto a
b5:
	b = 781193
	goto a
b6:
	b = 781150
	goto a
b7:
	b = 781130
	goto a
b8:
	b = 781110
	goto a
b9:
	b = 781090
	goto a
ca:
	b = 781070
	goto a
cb:
	b = 781050
	goto a
cc:
	b = 781028
	goto a
cd:
	b = 780988
	goto a
ce:
	b = 780966
	goto a
cf:
	b = 780932
	goto a
cg:
	b = 780911
	goto a
ch:
	b = 780891
	goto a
ci:
	b = 780845
	goto a
cj:
	b = 780783
	goto a
ck:
	b = 780763
	goto a
cl:
	b = 780743
	goto a
cm:
	b = 780723
	goto a
cn:
	b = 780703
	goto a
co:
	b = 780643
	goto a
cp:
	b = 780621
	goto a
cq:
	b = 780601
	goto a
cr:
	b = 780581
	goto a
cs:
	b = 780561
	goto a
ct:
	b = 780541
	goto a
cu:
	b = 780521
	goto a
cv:
	b = 780501
	goto a
cw:
	b = 780481
	goto a
cx:
	b = 780461
	goto a
cy:
	b = 780439
	goto a
w:
	if a <= 842090305 {
		goto cz
	}
	if a <= 875644737 {
		goto cA
	}
	if a <= 875714125 {
		goto cB
	}
	if a <= 877807425 {
		goto cC
	}
	if a <= 892351826 {
		goto cD
	}
	switch a - 892420418 {
	case 0:
		goto ck
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto b
	case 16:
		goto cm
	default:
	}
	if a == 892351827 {
		goto aA
	}
	if a != 892420673 {
		goto b
	}
	b = 780683
	goto a
cz:
	if a <= 808665425 {
		goto cE
	}
	if a <= 826427217 {
		goto cF
	}
	if a <= 842085441 {
		goto cG
	}
	switch a - 842088770 {
	case 0:
		goto aO
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 13, 14, 15:
		goto b
	case 5:
		goto cr
	case 12:
		goto ac
	case 16:
		goto cv
	default:
	}
	switch a - 842089025 {
	case 0:
		goto ct
	case 1, 2, 3, 4, 5, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22:
		goto b
	case 6:
		goto aP
	case 23:
		goto cs
	default:
		goto b0
	}
cE:
	if a <= 808529999 {
		goto cH
	}
	if a <= 808538690 {
		goto cI
	}
	if a <= 808600399 {
		goto cJ
	}
	if a == 808600400 {
		goto aq
	}
	if a == 808604227 {
		goto l
	}
	if a != 808605262 {
		goto b
	}
	b = 782368
	goto a
cH:
	if a <= 540291160 {
		goto cK
	}
	if a <= 540422488 {
		goto cL
	}
	switch a - 540422489 {
	case 0:
		goto bU
	case 1:
		goto bO
	default:
	}
	if a == 540563029 {
		goto bL
	}
	if a != 541669465 {
		goto b
	}
	b = 781629
	goto a
cK:
	if a <= -1255058880 {
		goto cM
	}
	if a <= 540029272 {
		goto cN
	}
	if a == 540029273 {
		goto bX
	}
	if a != 540160345 {
		goto b
	}
	b = 781379
	goto a
cM:
	if a == -1607061159 {
		goto bT
	}
	if a == -1305390002 {
		goto ab
	}
	if a != -1305388991 {
		goto b
	}
	c = 784929
	goto c
cN:
	if a == -1255058879 {
		goto ci
	}
	if a != -1255058856 {
		goto b
	}
	b = 780868
	goto a
cL:
	if a == 540291161 {
		goto bY
	}
	if a == 540291417 {
		goto bV
	}
	if a != 540422233 {
		goto b
	}
	b = 781346
	goto a
cI:
	if a <= 808534598 {
		goto cO
	}
	switch a - 808535874 {
	case 0:
		goto a5
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto b
	case 16:
		goto a3
	default:
	}
	if a == 808534599 {
		goto a4
	}
	if a != 808535106 {
		goto b
	}
	c = 783442
	goto c
cO:
	switch a - 808530000 {
	case 0:
		goto bp
	case 1, 2, 3:
		goto b
	case 4:
		goto m
	default:
	}
	if a == 808530521 {
		goto aa
	}
	if a != 808534338 {
		goto b
	}
	b = 782978
	goto a
cJ:
	if a == 808538691 {
		goto aR
	}
	if a == 808596557 {
		goto bu
	}
	if a != 808597843 {
		goto b
	}
	c = 784082
	goto c
cF:
	if a <= 825380172 {
		goto cP
	}
	if a <= 825642317 {
		goto cQ
	}
	switch a - 825642318 {
	case 0:
		goto bh
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10:
		goto b
	case 11:
		goto ba
	default:
	}
	if a == 825644622 {
		goto bs
	}
	if a != 825770306 {
		goto b
	}
	b = 782844
	goto a
cP:
	if a <= 808865107 {
		goto cR
	}
	if a == 808865108 {
		goto ay
	}
	if a == 808990291 {
		goto az
	}
	if a != 825242963 {
		goto b
	}
	c = 784101
	goto c
cR:
	if a == 808665426 {
		goto b5
	}
	if a == 808669761 {
		goto b4
	}
	if a != 808671314 {
		goto b
	}
	b = 781170
	goto a
cQ:
	switch a - 825380173 {
	case 0:
		goto ax
	case 1:
		goto bj
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto b
	case 12:
		goto bc
	default:
		goto T
	}
cG:
	if a <= 842084952 {
		goto cS
	}
	if a == 842084953 {
		goto Z
	}
	if a == 842085186 {
		goto b1
	}
	if a != 842085209 {
		goto b
	}
	b = 782273
	goto a
cS:
	switch a - 842084432 {
	case 0:
		goto bo
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto b
	case 9:
		goto bW
	default:
	}
	if a != 826427218 {
		goto b
	}
	d = 780423
	f = e
	g = E
	goto d
cA:
	if a <= 842093905 {
		goto cT
	}
	if a <= 842290765 {
		goto cU
	}
	if a <= 861030209 {
		goto cV
	}
	if a <= 861295960 {
		goto cW
	}
	if a == 861295961 {
		goto bB
	}
	if a != 875643463 {
		goto b
	}
	c = 783779
	goto c
cT:
	if a <= 842093120 {
		goto cX
	}
	switch a - 842093121 {
	case 0:
		goto cx
	case 1, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22:
		goto b
	case 2:
		goto aK
	case 23:
		goto cw
	default:
	}
	switch a - 842093633 {
	case 0:
		goto ad
	default:
		goto b
	case 18:
		goto bl
	case 21:
		goto bn
	}
cX:
	switch a - 842091848 {
	case 0:
		goto bm
	case 1, 2, 3, 4, 5, 7, 9, 10, 11, 13, 15, 16:
		goto b
	case 6:
		goto bk
	case 8:
		goto be
	case 12:
		goto bg
	case 14:
		goto bf
	case 17:
		goto bd
	default:
	}
	switch a - 842090306 {
	case 0:
		goto aQ
	default:
		goto b
	case 16:
		goto aN
	}
cU:
	if a <= 842094657 {
		goto cY
	}
	switch a - 842094658 {
	case 0:
		goto cq
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto b
	case 16:
		goto cu
	default:
		goto a8
	}
cY:
	switch a - 842093906 {
	case 0:
		goto as
	case 1, 2, 3, 4, 5, 6:
		goto b
	case 7:
		goto bv
	default:
	}
	switch a - 842094158 {
	case 0:
		goto bt
	default:
		goto b
	case 11:
		goto bJ
	}
cV:
	if a == 842290766 {
		goto bq
	}
	if a == 844257602 {
		goto aD
	}
	if a != 859981650 {
		goto b
	}
	b = 780949
	goto a
cW:
	if a == 861030210 {
		goto cf
	}
	if a != 861295432 {
		goto b
	}
	c = 784239
	goto c
cB:
	if a <= 875708992 {
		goto cZ
	}
	if a <= 875711832 {
		goto c0
	}
	if a == 875711833 {
		goto a9
	}
	if a == 875713089 {
		goto cd
	}
	if a != 875713112 {
		goto b
	}
	b = 781008
	goto a
cZ:
	if a <= 875647810 {
		goto c1
	}
	switch a - 875708738 {
	case 0:
		goto cb
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto b
	case 16:
		goto b9
	default:
		goto at
	}
c1:
	switch a - 875644738 {
	case 0:
		goto aJ
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto b
	case 16:
		goto aH
	default:
	}
	switch a - 875647555 {
	case 0:
		goto l
	default:
		goto b
	case 4:
		goto aI
	}
c0:
	if a == 875708993 {
		goto b7
	}
	if a == 875709016 {
		goto b6
	}
	if a != 875710792 {
		goto b
	}
	b = 782230
	goto a
cC:
	if a <= 875836497 {
		goto c2
	}
	switch a - 875836498 {
	case 0:
		goto cy
	case 1, 2, 3, 4, 5, 6:
		goto b
	case 7:
		goto bD
	default:
	}
	if a == 876758866 {
		goto cc
	}
	if a != 877022787 {
		goto b
	}
	b = 781757
	goto a
c2:
	switch a - 875714626 {
	case 0:
		goto ca
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto b
	case 16:
		goto b8
	default:
		goto br
	}
cD:
	if a == 877807426 {
		goto ce
	}
	if a == 878072648 {
		goto aw
	}
	if a != 878073177 {
		goto b
	}
	b = 782054
	goto a
x:
	if a <= 943802208 {
		goto c3
	}
	if a <= 1096176984 {
		goto c4
	}
	if a <= 1128482671 {
		goto c5
	}
	if a <= 1128681553 {
		goto c6
	}
	if a <= 1160856396 {
		goto c7
	}
	if a == 1160856397 {
		goto V
	}
	if a != 1160858450 {
		goto b
	}
	c = 784685
	goto c
c3:
	if a <= 909201990 {
		goto c8
	}
	if a <= 942687315 {
		goto c9
	}
	if a <= 942752591 {
		goto da
	}
	switch a - 943800929 {
	case 0:
		goto aY
	case 1:
		goto aU
	default:
		goto ar
	}
c8:
	if a <= 909193816 {
		goto db
	}
	if a <= 909198419 {
		goto dc
	}
	switch a - 909200718 {
	case 0:
		goto bi
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10:
		goto b
	case 11:
		goto bb
	default:
	}
	if a == 909198420 {
		goto ap
	}
	if a != 909199186 {
		goto b
	}
	c = 784059
	goto c
db:
	if a <= 892425301 {
		goto dd
	}
	switch a - 892426306 {
	case 0:
		goto cj
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto b
	case 16:
		goto cl
	default:
	}
	if a == 892425302 {
		goto m
	}
	if a != 892425806 {
		goto b
	}
	b = 782319
	goto a
dd:
	if a == 892420696 {
		goto cn
	}
	if a == 892424769 {
		goto co
	}
	if a != 892424792 {
		goto b
	}
	b = 780663
	goto a
dc:
	if a == 909193817 {
		goto Y
	}
	if a == 909197895 {
		goto aC
	}
	if a != 909198160 {
		goto b
	}
	c = 784337
	goto c
c9:
	if a <= 910313297 {
		goto de
	}
	if a == 910313298 {
		goto b2
	}
	if a == 911361858 {
		goto b3
	}
	if a != 942683475 {
		goto b
	}
	c = 784129
	goto c
de:
	switch a - 909202755 {
	case 0:
		goto au
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
		goto b
	case 17:
		goto an
	default:
	}
	if a == 909201991 {
		goto aB
	}
	if a != 909203022 {
		goto b
	}
	b = 782346
	goto a
da:
	switch a - 942691651 {
	case 0:
		goto av
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
		goto b
	case 17:
		goto am
	default:
	}
	if a == 942687316 {
		goto ao
	}
	if a != 942691139 {
		goto b
	}
	c = 784301
	goto c
c4:
	if a <= 961893976 {
		goto df
	}
	if a <= 1094795887 {
		goto dg
	}
	if a <= 1094799983 {
		goto dh
	}
	if a == 1094799984 {
		goto a1
	}
	if a != 1094805360 {
		goto b
	}
	c = 783084
	goto c
df:
	if a <= 943810400 {
		goto di
	}
	if a == 943810401 {
		goto aW
	}
	if a == 944521552 {
		goto bM
	}
	if a != 945046861 {
		goto b
	}
	c = 785131
	goto c
di:
	switch a - 943802209 {
	case 0:
		goto aX
	case 1:
		goto aT
	default:
	}
	switch a - 943805025 {
	case 0:
		goto aV
	case 1:
		goto aS
	default:
		goto b
	}
dg:
	if a == 961893977 {
		goto bK
	}
	if a == 961959257 {
		goto bw
	}
	if a != 1093747533 {
		goto b
	}
	c = 785154
	goto c
dh:
	if a == 1094795888 {
		goto a2
	}
	if a != 1094797168 {
		goto b
	}
	c = 783054
	goto c
c5:
	if a <= 1111967569 {
		goto dj
	}
	if a <= 1128419409 {
		goto dk
	}
	if a == 1128419410 {
		goto X
	}
	if a != 1128481392 {
		goto b
	}
	c = 783614
	goto c
dj:
	if a == 1096176985 {
		goto bx
	}
	if a == 1096373590 {
		goto by
	}
	if a != 1110454617 {
		goto b
	}
	b = 781479
	goto a
dk:
	if a == 1111967570 {
		goto a6
	}
	if a != 1127301965 {
		goto b
	}
	c = 785184
	goto c
c6:
	if a == 1128482672 {
		goto aM
	}
	if a == 1128485488 {
		goto aL
	}
	if a != 1128490864 {
		goto b
	}
	c = 783674
	goto c
c7:
	if a == 1128681554 {
		goto W
	}
	if a != 1146505558 {
		goto b
	}
	c = 784614
	goto c
y:
	if a <= 1230655048 {
		goto dl
	}
	if a <= 1345335640 {
		goto dm
	}
	if a <= 1345407825 {
		goto dn
	}
	if a <= 1345466712 {
		goto do
	}
	if a == 1345466713 {
		goto bR
	}
	if a != 1345466932 {
		goto b
	}
	b = 781917
	goto a
dl:
	if a <= 1196573254 {
		goto dp
	}
	if a <= 1213351745 {
		goto dq
	}
	if a <= 1228288344 {
		goto dr
	}
	if a == 1228288345 {
		goto bP
	}
	if a != 1229868875 {
		goto b
	}
	c = 784195
	goto c
dp:
	if a <= 1162176367 {
		goto ds
	}
	if a <= 1194553448 {
		goto dt
	}
	if a == 1194553449 {
		goto aZ
	}
	if a != 1195528775 {
		goto b
	}
	b = 782888
	goto a
ds:
	if a == 1162166896 {
		goto aG
	}
	if a == 1162168176 {
		goto aF
	}
	if a != 1162170992 {
		goto b
	}
	c = 783938
	goto c
dt:
	if a == 1162176368 {
		goto aE
	}
	if a != 1194410829 {
		goto b
	}
	c = 785244
	goto c
dq:
	if a == 1196573255 {
		goto a7
	}
	if a == 1212372565 {
		goto ak
	}
	if a != 1213223766 {
		goto b
	}
	c = 784494
	goto c
dr:
	if a == 1213351746 {
		goto cg
	}
	if a != 1228026201 {
		goto b
	}
	b = 781657
	goto a
dm:
	if a <= 1297101634 {
		goto du
	}
	if a <= 1329743697 {
		goto dv
	}
	if a == 1329743698 {
		goto cp
	}
	if a != 1331058009 {
		goto b
	}
	b = 781992
	goto a
du:
	if a == 1230655049 {
		goto bN
	}
	if a == 1261519693 {
		goto U
	}
	if a != 1296258645 {
		goto b
	}
	c = 784572
	goto c
dv:
	if a == 1297101635 {
		goto ah
	}
	if a != 1328628557 {
		goto b
	}
	c = 785304
	goto c
dn:
	if a == 1345335641 {
		goto bS
	}
	if a == 1345401140 {
		goto bE
	}
	if a != 1345401945 {
		goto b
	}
	b = 781951
	goto a
do:
	if a == 1345407826 {
		goto ai
	}
	if a != 1345409604 {
		goto b
	}
	c = 784824
	goto c
z:
	if a <= 1395741251 {
		goto dw
	}
	if a <= 1414550357 {
		goto dx
	}
	if a <= 1431918168 {
		goto dy
	}
	if a == 1431918169 {
		goto bG
	}
	if a != 1448364355 {
		goto b
	}
	c = 784178
	goto c
dw:
	if a <= 1347835224 {
		goto dz
	}
	if a <= 1380075345 {
		goto dA
	}
	if a == 1380075346 {
		goto ch
	}
	if a != 1395739474 {
		goto b
	}
	c = 784657
	goto c
dz:
	if a == 1345597785 {
		goto bQ
	}
	if a == 1345664323 {
		goto ag
	}
	if a != 1346520914 {
		goto b
	}
	b = 780803
	goto a
dA:
	if a == 1347835225 {
		goto bC
	}
	if a != 1363298130 {
		goto b
	}
	b = 780820
	goto a
dx:
	if a == 1395741252 {
		goto ae
	}
	if a == 1395995971 {
		goto af
	}
	if a != 1397117010 {
		goto b
	}
	c = 785101
	goto c
dy:
	if a == 1414550358 {
		goto al
	}
	if a != 1414738755 {
		goto b
	}
	c = 784739
	goto c
A:
	if a <= 1448695128 {
		goto dB
	}
	if a <= 1482175555 {
		goto dC
	}
	if a == 1482175556 {
		goto aj
	}
	if a != 1482249558 {
		goto b
	}
	b = 782136
	goto a
dB:
	switch a - 1448433985 {
	case 0:
		goto bA
	default:
		goto b
	case 23:
		goto bz
	case 24:
		goto bH
	}
dC:
	if a == 1448695129 {
		goto bI
	}
	if a != 1482052953 {
		goto b
	}
	b = 782176
	goto a
B:
	if a == 1497715271 {
		goto bZ
	}
	if a == 1498765654 {
		goto bF
	}
	if a != 1498831189 {
		goto b
	}
	b = 781895
	goto a
C:
	if a == 1647538281 {
		goto a0
	}
	if a != 1731424361 {
		goto b
	}
	c = 783174
	goto c
dD:
	d = 786344
	f = e
	g = h
	goto d
e:
	ac = l2 + 12
	as = int32(*(*uint8)(unsafe.Add(i, uint64(ac))))
	if as != 0 {
		n = e
		goto f
	}
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+20)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(i, uint64(q)+16)) = a
	H = 16
	m.StepsLeft = j - 1
	Fn427(m, 774365, 1566, 786465, q+H)
	i = m.M
	j = m.StepsLeft
	*(*int64)(unsafe.Add(i, uint64(q))) = G
	az = m.G0
	w = az - H
	m.G0 = w
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(i, uint64(w)+8)) = q
	m.StepsLeft = j - 1
	at = Fn16426(m, ac, 32, 786493, q)
	i = m.M
	j = m.StepsLeft
	m.G0 = w + H
	d = 0
	f = 1
	g = 0
	goto d
dE:
	if a == 1194476368 {
		goto dD
	}
	goto e
dF:
	d = 786404
	f = e
	g = h
	goto d
dG:
	d = 786283
	f = e
	g = h
	goto d
S:
	d = 786223
	f = e
	g = h
	goto d
dH:
	d = 786193
	f = e
	g = h
	goto d
dI:
	d = 786163
	f = e
	g = h
	goto d
dJ:
	d = 786110
	f = e
	g = h
	goto d
dK:
	d = 786085
	f = e
	g = h
	goto d
dL:
	d = 786048
	f = e
	g = h
	goto d
dM:
	d = 785932
	f = e
	g = h
	goto d
dN:
	d = 785920
	f = e
	g = h
	goto d
dO:
	d = 785910
	f = e
	g = h
	goto d
dP:
	d = 785898
	f = e
	g = h
	goto d
dQ:
	d = 785886
	f = e
	g = h
	goto d
dR:
	d = 785875
	f = e
	g = h
	goto d
dS:
	d = 785862
	f = e
	g = h
	goto d
dT:
	d = 785847
	f = e
	g = h
	goto d
dU:
	d = 785831
	f = e
	g = h
	goto d
dV:
	d = 785816
	f = e
	g = h
	goto d
dW:
	d = 785789
	f = e
	g = h
	goto d
dX:
	d = 785744
	f = e
	g = h
	goto d
dY:
	d = 785714
	f = e
	g = h
	goto d
dZ:
	d = 785695
	f = e
	g = h
	goto d
d0:
	d = 785663
	f = e
	g = h
	goto d
d1:
	if a != 1213679187 {
		goto e
	}
	d = 785621
	f = e
	g = h
	goto d
d2:
	d = 785593
	f = e
	g = h
	goto d
d3:
	d = 785588
	f = e
	g = h
	goto d
d4:
	d = 785574
	f = e
	g = h
	goto d
d5:
	d = 785564
	f = e
	g = h
	goto d
d6:
	d = 785508
	f = e
	g = h
	goto d
d7:
	d = 785503
	f = e
	g = h
	goto d
d8:
	d = 785486
	f = e
	g = h
	goto d
d9:
	d = 785451
	f = e
	g = h
	goto d
ea:
	d = 785411
	f = e
	g = h
	goto d
eb:
	d = 785401
	f = e
	g = h
	goto d
ec:
	d = 785372
	f = e
	g = h
	goto d
N:
	if a <= 843274063 {
		goto ed
	}
	if a <= 892744274 {
		goto ee
	}
	if a <= 1096175190 {
		goto ef
	}
	if a <= 1110590287 {
		goto eg
	}
	if a == 1110590288 {
		goto dF
	}
	if a != 1127231825 {
		goto e
	}
	d = 786018
	f = e
	g = h
	goto d
ed:
	if a <= 825242706 {
		goto eh
	}
	if a <= 825636178 {
		goto ei
	}
	if a <= 826496847 {
		goto ej
	}
	if a == 826496848 {
		goto dY
	}
	if a != 826757197 {
		goto e
	}
	d = 785441
	f = e
	g = h
	goto d
eh:
	if a <= 808736337 {
		goto ek
	}
	if a <= 809062485 {
		goto el
	}
	if a == 809062486 {
		goto d4
	}
	if a != 810242131 {
		goto e
	}
	d = 785636
	f = e
	g = h
	goto d
ek:
	if a <= 808602697 {
		goto em
	}
	if a == 808602698 {
		goto dU
	}
	if a != 808670802 {
		goto e
	}
	d = 785651
	f = e
	g = h
	goto d
em:
	if a == 808530765 {
		goto dV
	}
	if a != 808532307 {
		goto e
	}
	d = 785700
	f = e
	g = h
	goto d
el:
	if a == 808736338 {
		goto d0
	}
	if a != 808996950 {
		goto e
	}
	d = 785560
	f = e
	g = h
	goto d
ei:
	if a <= 825308494 {
		goto en
	}
	if a == 825308495 {
		goto dQ
	}
	if a != 825381965 {
		goto e
	}
	d = 785962
	f = e
	g = h
	goto d
en:
	if a == 825242707 {
		goto dN
	}
	if a != 825251393 {
		goto e
	}
	d = 786070
	f = e
	g = h
	goto d
ej:
	if a == 825636179 {
		goto dW
	}
	if a != 826496577 {
		goto e
	}
	d = 785378
	f = e
	g = h
	goto d
ee:
	if a <= 875967047 {
		goto eo
	}
	switch a - 875967048 {
	case 0:
		goto ec
	case 1, 2, 3, 4, 6, 7, 8, 9, 10:
		goto e
	case 5:
		goto eb
	case 11:
		goto ea
	default:
	}
	if a == 877088845 {
		goto d8
	}
	if a != 892483141 {
		goto e
	}
	d = 785774
	f = e
	g = h
	goto d
eo:
	if a == 843274064 {
		goto dX
	}
	if a == 843534413 {
		goto d9
	}
	if a != 859189832 {
		goto e
	}
	d = 785435
	f = e
	g = h
	goto d
ef:
	if a <= 942749006 {
		goto ep
	}
	if a == 942749007 {
		goto dP
	}
	if a != 1095323715 {
		goto e
	}
	d = 785680
	f = e
	g = h
	goto d
ep:
	if a == 892744275 {
		goto d2
	}
	if a != 925905488 {
		goto e
	}
	d = 785803
	f = e
	g = h
	goto d
eg:
	if a == 1096175191 {
		goto dZ
	}
	if a != 1110524752 {
		goto e
	}
	d = 786253
	f = e
	g = h
	goto d
eq:
	d = 785361
	f = e
	g = h
	goto d
er:
	d = 785346
	f = e
	g = h
	goto d
O:
	if a <= 1194476367 {
		goto es
	}
	if a <= 1196444224 {
		goto et
	}
	switch a - 1196444225 {
	case 0:
		goto dL
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14:
		goto e
	case 12:
		d = 785334
		f = e
		g = h
		goto d
	case 15:
		goto dR
	default:
		goto d1
	}
es:
	if a <= 1178095701 {
		goto eu
	}
	switch a - 1194410832 {
	case 0:
		goto dH
	case 1, 2, 3, 4, 5:
		goto e
	case 6:
		goto d6
	default:
	}
	if a == 1178095702 {
		goto d5
	}
	if a != 1178161238 {
		goto e
	}
	d = 785578
	f = e
	g = h
	goto d
eu:
	if a <= 1129727303 {
		goto ev
	}
	if a == 1129727304 {
		goto d3
	}
	if a == 1145656920 {
		goto d7
	}
	if a != 1177638465 {
		goto e
	}
	d = 786060
	f = e
	g = h
	goto d
ev:
	if a == 1127559225 {
		goto dS
	}
	if a != 1127755857 {
		goto e
	}
	d = 785989
	f = e
	g = h
	goto d
et:
	switch a - 1195724874 {
	case 0:
		goto er
	case 1, 2:
		goto e
	case 3:
		goto eq
	default:
		goto dE
	}
P:
	if a <= 1295074127 {
		goto ew
	}
	if a <= 1378960207 {
		goto ex
	}
	if a == 1378960208 {
		goto dI
	}
	if a != 1379025744 {
		goto e
	}
	d = 786314
	f = e
	g = h
	goto d
ew:
	if a <= 1279742025 {
		goto ey
	}
	if a == 1279742026 {
		goto dO
	}
	if a != 1280596040 {
		goto e
	}
	d = 786137
	f = e
	g = h
	goto d
ey:
	if a == 1229141331 {
		goto dM
	}
	if a != 1278296918 {
		goto e
	}
	d = 785534
	f = e
	g = h
	goto d
ex:
	if a == 1295074128 {
		goto dG
	}
	if a != 1295139664 {
		goto e
	}
	d = 786434
	f = e
	g = h
	goto d
Q:
	if a <= 1412584524 {
		goto ez
	}
	if a == 1412584525 {
		goto dK
	}
	if a != 1414027078 {
		goto e
	}
	d = 785616
	f = e
	g = h
	goto d
ez:
	if a == 1379030093 {
		goto dJ
	}
	if a != 1395803981 {
		goto e
	}
	d = 785461
	f = e
	g = h
	goto d
R:
	if a == 1481527123 {
		goto dT
	}
	if a != 1685288548 {
		goto e
	}
	d = 785356
	f = e
	g = h
	goto d
E:
	S = *(*int32)(unsafe.Add(i, uint64(y)))
	s = *(*int32)(unsafe.Add(i, uint64(G)))
	if s <= 1160856396 {
		goto eA
	}
	if s <= 1261519692 {
		goto eB
	}
	if s == 1328628557 {
		goto h
	}
	if s != 1261519693 {
		goto j
	}
h:
	T = S | 512
eC:
	*(*int32)(unsafe.Add(i, uint64(y))) = T
	goto F
j:
	T = S & -513
	goto eC
eA:
	if s == 945046861 {
		goto h
	}
	if s == 1093747533 {
		goto h
	}
	if s != 1127301965 {
		goto j
	}
	goto h
eB:
	if s == 1160856397 {
		goto h
	}
	if s == 1194410829 {
		goto h
	}
	goto j
L:
	av = 0
	if guarded && uint64(k+t) >= m.MaxMem || !guarded && uint64(k+t)|(m.MemSize.Load()-uint64(k+t+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(i, uint64(k+t))) = uint8(av)
	if guarded && uint64(d+t) >= m.MaxMem || !guarded && uint64(d+t)|(m.MemSize.Load()-uint64(d+t+1)) >= 1<<48 {
		panic(oob{})
	}
	aw = int32(*(*uint8)(unsafe.Add(i, uint64(d+t))))
	if aw != 0 {
		goto eD
	}
	al = t
eE:
	D = al
	goto i
I:
	ae = int64(uint64((K-1)&(K^-1)) >> 7)
	if guarded && uint64(k+l) >= m.MaxMem || !guarded && uint64(k+l)|(m.MemSize.Load()-uint64(k+l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(i, uint64(k+l))) = ae & z
	D = int64(uint64(ae*283686952306184)>>56) + l
	goto i
J:
	if guarded && uint64(k+l) >= m.MaxMem || !guarded && uint64(k+l)|(m.MemSize.Load()-uint64(k+l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(i, uint64(k+l))) = z & 72057594037927935
	D = -7
	goto i
eD:
	al = -7
	goto eE
}
func Fn13496(m *base.Module, l0 int64, l1 int64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aA, iP, d, a0, dY, iQ, dZ, U, E, a1, d0, d1, V, fh, n, d2 int64
	var d3, aB, fI, aj, t, aC, d4, I, fi, F, fJ, fK, iR, fj, J, fL int64
	var fM, fN, d5, c, fO, i, a2, iS, fk, a3, h, f, fP, W, iT, a4 int64
	var fQ, z, ak, a5, a6, a7, d6, a8, aD, fR, G, fS, a9, ba, bb, d7 int64
	var bc, bd, be, d8, bf, bg, d9, bh, bi, ea, bj, eb, bk, bl, fT, K int64
	var ec, bm, fU, o, fV, iU, al, bn, ed, bo, iV, iW, bp, bq, fW, br int64
	var fX, bs, bt, bu, fY, bv, fZ, bw, bx, f0, by, iX, iY, iZ, bz, f1 int64
	var u, f2, i0, bA, bB, bC, f3, bD, bE, f4, i1, bF, ee, bG, bH, f5 int64
	var bI, f6, bJ, bK, bL, f7, bM, f8, bN, f9, i2, bO, ga, gb, bP, bQ int64
	var bR, ef, bS, gc, bT, gd, ge, X, gf, aE, gg, i3, i4, fl, bU, i5 int64
	var gh, eg, fm, bV, aF, Y, bW, eh, ei, i6, i7, bX, ej, aG, gi, aH int64
	var i8, bY, gj, ek, i9, gk, bZ, gl, el, gm, b0, gn, gp, Z, gq, aI int64
	var gr, ja, jb, fn, b1, jc, gs, em, fo, b2, aJ, aa, b3, en, eo, jd int64
	var je, b4, ep, aK, gt, b5, b6, b7, b8, b9, ca, eq, cb, cc, cd, gu int64
	var ce, gv, cf, cg, gw, ch, ci, gx, cj, gy, ck, gz, jf, cl, cm, cn int64
	var co, er, cp, cq, gA, es, jg, cr, cs, et, ct, cu, cv, gB, cw, gC int64
	var cx, L, fp, gD, am, cy, ab, eu, cz, cA, cB, cC, cD, ev, H, cE int64
	var gE, gF, gG, aL, v, gH, ew, N, cF, jh, O, cG, ex, ji, q, aM int64
	var jj, cH, gI, cI, jk, jl, ac, ey, jm, P, cJ, cK, cL, gJ, cM, cN int64
	var ez, aN, cO, fq, Q, eA, eB, eC, eD, jn, r, gK, an, jo, cP, gL int64
	var cQ, jp, cR, gM, cS, gN, cT, ad, jq, p, cU, jr, js, cV, eE, jt int64
	var R, cW, cX, cY, cZ, gO, c0, gP, c1, c2, A, eF, gQ, ju, jv, c3 int64
	var c4, gR, c5, c6, c7, gS, jw, c8, gT, gU, c9, jx, da, eG, db, dc int64
	var dd, eH, de, fr, gV, df, aO, dg, gW, gX, j, ae, jy, eI, jz, gY int64
	var dh, gZ, g0, di, dj, dk, eJ, dl, aP, aQ, g1, aR, dm, g2, g3, k int64
	var af, jA, eK, jB, g4, fs, g5, w, g6, jC, dn, do, dp, g7, dq, dr int64
	var g8, jD, ds, eL, dt, du, g9, dv, ha, dw, eM, jE, hb, dx, hc, s int64
	var ao, dy, eN, dz, eO, hd, jF, he, ft, jG, hf, fu, hg, jH, eP, hh int64
	var jI, jJ, eQ, eR, eS, hi, x, hj, hk, eT, hl, aS, e, dA, dB, eU int64
	var ap, eV, eW, dC, eX, dD, aT, dE, jK, fv, jL, l, hm, eY, jM, jN int64
	var dF, hn, aq, ar, dG, eZ, dH, g, jO, ag, ho, e0, hp, hq, hr, hs int64
	var ht, jP, fw, aU, hu, as, at, dI, e1, dJ, dK, jQ, jR, jS, jT, jU int64
	var jV, fx, dL, hv, hw, au, hx, ah, jW, hy, hz, jX, fy, jY, e2, hA int64
	var jZ, B, e3, hB, j0, j1, fz, hC, av, aw, dM, e4, dN, C, e5, j2 int64
	var aV, hD, ax, ay, dO, e6, dP, j3, hE, S, hF, dQ, j4, hG, e7, e8 int64
	var fA, hH, D, aW, e9, dR, hI, aX, j5, hJ, j6, hK, T, hL, hM, j7 int64
	var j8, aY, dS, dT, ai, fa, fb, hN, dU, j9, hO, dV, hP, y, fc, hQ int64
	var ka, az, dW, hR, dX, hS, kb, hT, kc int64
	var hU, kd, ke, fd, kf, kg, kh, ki, hV, hW, kj, hX, hY, hZ, h0, kk int32
	var kl, km, kn, ko, kp, kq, fe, fB, kr, h1, h2, ks, kt, h3, h4, ff int32
	var h5, ku, kv, kw, kx, ky, kz, kA, kB, h6, h7, kC, h8, kD, kE, kF int32
	var h9, kG, kH, kI, kJ, kK, ia, kL, kM, kN, kO, kP, kQ, kR, kS, ib int32
	var kT, kU, kV, ic, kW, id, kX, ie, kY, ig, kZ, fC, k0, ih, k1, k2 int32
	var k3, k4, ii, k5, ij, k6, ik, k7, il, k8, fD, k9, la, lb, lc, im int32
	var ld, le, lf, lg, lh, li, in, lj, lk, ll, lm, ln, lo, lp, lq, lr int32
	var ls, io, fE, ip, lt, lu, lv, lw, iq, lx, fg, ir, ly, lz, lA, fF int32
	var lB, lC, is, lD, lE, it, lF, lG, iu, lH, lI, lJ, lK, lL, lM, lN int32
	var lO, iv, lP, lQ, lR, lS, iw, lT, lU, ix, lV, lW, iy, lX, iz, lY int32
	var lZ, l3, iA, iB, l4, iC, l5, iD, l6, l7, iE, iF, l8, iG, l9, ma int32
	var mb, mc, iH, md, me, iI, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo int32
	var mp, iJ, mq, mr, ms, mt, mu, fG, iK, mv, mw, mx, my, mz, mA, mB int32
	var mC, mD, mE, mF, mG, mH, iL, mI, mJ, mK, iM, aZ, iN, mL, fH, iO int32
	var mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV int32
	_, _, _, _, _, _, _ = iQ, jG, jI, lx, l5, l9, mK
	aA = 0
	iP = m.G0
	d = iP - 112
	m.G0 = d
	a0 = l0 + 2272
	if guarded && uint64(a0) >= m.MaxMem || !guarded && uint64(a0)|(m.MemSize.Load()-uint64(a0+8)) >= 1<<48 {
		panic(oob{})
	}
	dY = *(*int64)(unsafe.Add(a, uint64(a0)))
	iQ = 12101992
	if !guarded && m.MemSize.Load() < uint64(_consts[73]) {
		panic(oob{})
	}
	dZ = int64(*(*uint32)(unsafe.Add(a, _consts[74])))
	U = 3
	if guarded && uint64(dY+dZ<<(uint(U)%64)) >= m.MaxMem || !guarded && uint64(dY+dZ<<(uint(U)%64))|(m.MemSize.Load()-uint64(dY+dZ<<(uint(U)%64)+8)) >= 1<<48 {
		panic(oob{})
	}
	E = *(*int64)(unsafe.Add(a, uint64(dY+dZ<<(uint(U)%64))))
	a1 = E + 168
	if guarded && uint64(a1) >= m.MaxMem || !guarded && uint64(a1)|(m.MemSize.Load()-uint64(a1+4)) >= 1<<48 {
		panic(oob{})
	}
	hU = *(*int32)(unsafe.Add(a, uint64(a1)))
	*(*int32)(unsafe.Add(a, uint64(a1))) = hU + 1
	d0 = *(*int64)(unsafe.Add(a, uint64(a0)))
	d1 = int64(*(*uint32)(unsafe.Add(a, _consts[74])))
	if guarded && uint64(d0+d1<<(uint(U)%64)) >= m.MaxMem || !guarded && uint64(d0+d1<<(uint(U)%64))|(m.MemSize.Load()-uint64(d0+d1<<(uint(U)%64)+8)) >= 1<<48 {
		panic(oob{})
	}
	V = *(*int64)(unsafe.Add(a, uint64(d0+d1<<(uint(U)%64))))
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+56)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+48)) = aA
	*(*int64)(unsafe.Add(a, uint64(d)+40)) = aA
	*(*int64)(unsafe.Add(a, uint64(d)+32)) = aA
	*(*int64)(unsafe.Add(a, uint64(d)+24)) = aA
	*(*int64)(unsafe.Add(a, uint64(d)+16)) = aA
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = aA
	*(*int64)(unsafe.Add(a, uint64(d))) = l0
	if l2 == 2 {
		goto Z
	}
	hY = 0
aa:
	if guarded && uint64(V+24) >= m.MaxMem || !guarded && uint64(V+24)|(m.MemSize.Load()-uint64(V+24+8)) >= 1<<48 {
		panic(oob{})
	}
	fN = *(*int64)(unsafe.Add(a, uint64(V+24)))
	d5 = V + 16
	if fN != d5 {
		goto ab
	}
ac:
	eM = V + 48
	if !guarded && uint64(eM)|(m.MemSize.Load()-uint64(eM+8)) >= 1<<48 {
		panic(oob{})
	}
	jE = *(*int64)(unsafe.Add(a, uint64(eM)))
	if jE == eM {
		goto o
	}
	mi = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if mi != 0 {
		goto o
	}
	mj = 1
	*(*uint8)(unsafe.Add(a, _consts[75])) = uint8(mj)
	hb = 0
	m.StepsLeft = b - 1
	Fn427(m, 919960, 11484, hb, hb)
	a = m.M
	b = m.StepsLeft
o:
	dx = V + 112
	if !guarded && uint64(dx)|(m.MemSize.Load()-uint64(dx+8)) >= 1<<48 {
		panic(oob{})
	}
	hc = *(*int64)(unsafe.Add(a, uint64(dx)))
	if hc != dx {
		goto ad
	}
ae:
	mk = *(*int32)(unsafe.Add(a, _consts[76]))
	if mk != 0 {
		goto af
	}
	mm = *(*int32)(unsafe.Add(a, _consts[77]))
	if mm != 0 {
		goto ag
	}
	he = 0
ah:
	ft = *(*int64)(unsafe.Add(a, _consts[78]))
	if ft&3 != 0 {
		eP = ft
		goto g
	}
	jG = 2199944
	hf = 1
	*(*int64)(unsafe.Add(a, _consts[78])) = ft | hf
	fu = *(*int64)(unsafe.Add(a, _consts[78]))
	if fu&3 == hf {
		eP = fu
		goto g
	}
	mn = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if mn != 0 {
		eP = fu
		goto g
	}
	mo = 1
	*(*uint8)(unsafe.Add(a, _consts[79])) = uint8(mo)
	hg = 0
	m.StepsLeft = b - 1
	Fn427(m, 189910, 107, hg, hg)
	a = m.M
	b = m.StepsLeft
	jH = *(*int64)(unsafe.Add(a, _consts[78]))
	eP = jH
g:
	*(*int64)(unsafe.Add(a, _consts[80])) = eP
	mp = *(*int32)(unsafe.Add(a, _consts[77]))
	if mp != 0 {
		goto ai
	}
aj:
	m.StepsLeft = b - 1
	Fn1765(m, 2199952)
	a = m.M
	b = m.StepsLeft
	iJ = m.G2
	m.G2 = 0
	mq = *(*int32)(unsafe.Add(a, _consts[81]))
	if uint32(mq) < 2 {
		goto p
	}
	mr = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if mr != 0 {
		goto p
	}
	ms = 1
	*(*uint8)(unsafe.Add(a, _consts[82])) = uint8(ms)
	hh = 0
	m.StepsLeft = b - 1
	Fn427(m, 187553, 3453, hh, hh)
	a = m.M
	b = m.StepsLeft
p:
	jI = 2199872
	jJ = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, _consts[83])) = jJ + 4
	eQ = m.G1
	if guarded && uint64(eQ+12) >= m.MaxMem || !guarded && uint64(eQ+12)|(m.MemSize.Load()-uint64(eQ+12+4)) >= 1<<48 {
		panic(oob{})
	}
	eR = int64(*(*uint32)(unsafe.Add(a, uint64(eQ+12))))
	if guarded && uint64(eR<<3+12018992) >= m.MaxMem || !guarded && uint64(eR<<3+12018992)|(m.MemSize.Load()-uint64(eR<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	eS = *(*int64)(unsafe.Add(a, uint64(eR<<3+12018992)))
	if guarded && uint64(eS+122336) >= m.MaxMem || !guarded && uint64(eS+122336)|(m.MemSize.Load()-uint64(eS+122336+8)) >= 1<<48 {
		panic(oob{})
	}
	hi = *(*int64)(unsafe.Add(a, uint64(eS+122336)))
	if hi != 0 {
		goto ak
	}
al:
	if iJ != 1 {
		goto q
	}
	eT = m.G3
	if guarded && uint64(eT) >= m.MaxMem || !guarded && uint64(eT)|(m.MemSize.Load()-uint64(eT+4)) >= 1<<48 {
		panic(oob{})
	}
	mt = *(*int32)(unsafe.Add(a, uint64(eT)))
	if mt == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
h:
	hl = *(*int64)(unsafe.Add(a, uint64(V+24)))
	if d5 != hl {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, uint64(E+168))) = hU + 2
	if l2 != 0 {
		goto r
	}
	if guarded && uint64(E) >= m.MaxMem || !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+8)) >= 1<<48 {
		panic(oob{})
	}
	hE = *(*int64)(unsafe.Add(a, uint64(E)))
	if hE == E {
		goto r
	}
	S = hE
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mN = 0
	if guarded && uint64(S+456) >= m.MaxMem || !guarded && uint64(S+456)|(m.MemSize.Load()-uint64(S+456+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(S+456))) = uint8(mN)
	if guarded && uint64(S) >= m.MaxMem || !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+8)) >= 1<<48 {
		panic(oob{})
	}
	hF = *(*int64)(unsafe.Add(a, uint64(S)))
	if hF != E {
		S = hF
		goto ao
	}
r:
	dQ = E + 16
	if guarded && uint64(dQ) >= m.MaxMem || !guarded && uint64(dQ)|(m.MemSize.Load()-uint64(dQ+8)) >= 1<<48 {
		panic(oob{})
	}
	j4 = *(*int64)(unsafe.Add(a, uint64(dQ)))
	if j4 == dQ {
		goto s
	}
	mO = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if mO != 0 {
		goto s
	}
	mP = 1
	*(*uint8)(unsafe.Add(a, _consts[84])) = uint8(mP)
	hG = 0
	m.StepsLeft = b - 1
	Fn427(m, 919960, 11517, hG, hG)
	a = m.M
	b = m.StepsLeft
s:
	if l2 == 1 {
		goto ap
	}
	fa = *(*int64)(unsafe.Add(a, uint64(l0+2272)))
	fb = int64(*(*uint32)(unsafe.Add(a, _consts[74])))
	if guarded && uint64(fa+fb<<3) >= m.MaxMem || !guarded && uint64(fa+fb<<3)|(m.MemSize.Load()-uint64(fa+fb<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	hN = *(*int64)(unsafe.Add(a, uint64(fa+fb<<3)))
	dU = hN + 16
	if guarded && uint64(dU) >= m.MaxMem || !guarded && uint64(dU)|(m.MemSize.Load()-uint64(dU+8)) >= 1<<48 {
		panic(oob{})
	}
	j9 = *(*int64)(unsafe.Add(a, uint64(dU)))
	if j9 == dU {
		goto t
	}
	mR = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if mR != 0 {
		goto t
	}
	mS = 1
	*(*uint8)(unsafe.Add(a, _consts[85])) = uint8(mS)
	hO = 0
	m.StepsLeft = b - 1
	Fn427(m, 919960, 10716, hO, hO)
	a = m.M
	b = m.StepsLeft
t:
	dV = hN + 80
	if !guarded && uint64(dV)|(m.MemSize.Load()-uint64(dV+8)) >= 1<<48 {
		panic(oob{})
	}
	hP = *(*int64)(unsafe.Add(a, uint64(dV)))
	if hP != dV {
		goto aq
	}
i:
	hS = E + 128
	kb = 0
	hT = m.G1
	kc = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(hS))), base.Ui64(hT), base.Ui64(kb)))
	if kc != hT {
		goto ar
	}
as:
	m.G0 = d + 112
	m.StepsLeft = b
	return hY
Z:
	fh = m.G0
	n = fh + -64
	m.G0 = n
	d2 = *(*int64)(unsafe.Add(a, uint64(l0+2272)))
	d3 = int64(*(*uint32)(unsafe.Add(a, _consts[74])))
	if guarded && uint64(d2+d3<<3) >= m.MaxMem || !guarded && uint64(d2+d3<<3)|(m.MemSize.Load()-uint64(d2+d3<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	aB = *(*int64)(unsafe.Add(a, uint64(d2+d3<<3)))
	if guarded && uint64(aB) >= m.MaxMem || !guarded && uint64(aB)|(m.MemSize.Load()-uint64(aB+8)) >= 1<<48 {
		panic(oob{})
	}
	fI = *(*int64)(unsafe.Add(a, uint64(aB)))
	if aB != fI {
		goto at
	}
au:
	hX = 0
av:
	m.G0 = n - -64
	hY = hX >> 31 & -11
	goto aa
at:
	aj = fh + -11
	t = fI
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = t + 456
	if guarded && uint64(aC) >= m.MaxMem || !guarded && uint64(aC)|(m.MemSize.Load()-uint64(aC+1)) >= 1<<48 {
		panic(oob{})
	}
	kd = int32(*(*uint8)(unsafe.Add(a, uint64(aC))))
	switch kd - 1 {
	case 0:
		goto ax
	case 1:
		goto u
	default:
	}
ay:
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+8)) >= 1<<48 {
		panic(oob{})
	}
	fM = *(*int64)(unsafe.Add(a, uint64(t)))
	if fM != aB {
		t = fM
		goto aw
	}
	goto au
u:
	fd = 0
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+50)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(n)+48)) = uint16(fd)
	d4 = 0
	*(*int64)(unsafe.Add(a, uint64(n)+40)) = d4
	*(*int64)(unsafe.Add(a, uint64(n)+32)) = d4
	*(*int64)(unsafe.Add(a, uint64(n)+24)) = d4
	*(*int64)(unsafe.Add(a, uint64(n)+8)) = l0
	*(*int64)(unsafe.Add(a, uint64(n)+16)) = t
	if guarded && uint64(t+420) >= m.MaxMem || !guarded && uint64(t+420)|(m.MemSize.Load()-uint64(t+420+1)) >= 1<<48 {
		panic(oob{})
	}
	kf = int32(*(*uint8)(unsafe.Add(a, uint64(t+420))))
	if guarded && uint64(aj) >= m.MaxMem || !guarded && uint64(aj)|(m.MemSize.Load()-uint64(aj+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aj))) = d4
	if !guarded && uint64(aj)|(m.MemSize.Load()-uint64(aj+11)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aj)+7)) = fd
	if !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+53)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(n)+51)) = uint16(fd)
	kg = kf & 63
	*(*uint8)(unsafe.Add(a, uint64(n)+50)) = uint8(kg)
	I = t + 176
	if guarded && uint64(I) >= m.MaxMem || !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+8)) >= 1<<48 {
		panic(oob{})
	}
	fi = *(*int64)(unsafe.Add(a, uint64(I)))
	if fi != I {
		goto az
	}
	fj = fi
	hW = fd
aA:
	if fj != I {
		goto aB
	}
aC:
	if hW != 0 {
		hX = -11
		goto av
	}
	kj = 0
	*(*uint8)(unsafe.Add(a, uint64(aC))) = uint8(kj)
	goto ay
ax:
	ke = 2
	*(*uint8)(unsafe.Add(a, uint64(aC))) = uint8(ke)
	goto u
az:
	F = fi
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(F+52) >= m.MaxMem || !guarded && uint64(F+52)|(m.MemSize.Load()-uint64(F+52+1)) >= 1<<48 {
		panic(oob{})
	}
	kh = int32(*(*uint8)(unsafe.Add(a, uint64(F+52))))
	if kh&1 == 0 {
		goto v
	}
	fJ = F - 32
	*(*int64)(unsafe.Add(a, uint64(n)+24)) = fJ
	m.StepsLeft = b - 1
	ki = Fn13425(m, fh+-56, fJ)
	a = m.M
	b = m.StepsLeft
	if 0 <= ki {
		goto v
	}
	hV = 1
aE:
	iR = *(*int64)(unsafe.Add(a, uint64(I)))
	fj = iR
	hW = hV
	goto aA
aF:
	hV = 0
	goto aE
v:
	if guarded && uint64(F) >= m.MaxMem || !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+8)) >= 1<<48 {
		panic(oob{})
	}
	fK = *(*int64)(unsafe.Add(a, uint64(F)))
	if fK != I {
		F = fK
		goto aD
	}
	goto aF
aB:
	J = fj
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(J+88) >= m.MaxMem || !guarded && uint64(J+88)|(m.MemSize.Load()-uint64(J+88+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(J+88))) = 0
	if guarded && uint64(J) >= m.MaxMem || !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+8)) >= 1<<48 {
		panic(oob{})
	}
	fL = *(*int64)(unsafe.Add(a, uint64(J)))
	if fL != I {
		J = fL
		goto aG
	}
	goto aC
ab:
	c = fN
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fO = 0
	i = c + 32
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+4)) >= 1<<48 {
		panic(oob{})
	}
	hZ = *(*int32)(unsafe.Add(a, uint64(i)))
	if 28 < uint32(hZ) {
		fk = fO
		goto w
	}
	h0 = int32(1) << (uint(hZ) % 32)
	if h0&134217768 == 0 {
		goto aI
	}
	a2 = 64
aJ:
	if guarded && uint64(a2+c) >= m.MaxMem || !guarded && uint64(a2+c)|(m.MemSize.Load()-uint64(a2+c+8)) >= 1<<48 {
		panic(oob{})
	}
	iS = *(*int64)(unsafe.Add(a, uint64(a2+c)))
	fk = iS
w:
	a3 = c + 24
	if guarded && uint64(a3) >= m.MaxMem || !guarded && uint64(a3)|(m.MemSize.Load()-uint64(a3+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(a3)))
	f = c + 8
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	fP = *(*int64)(unsafe.Add(a, uint64(f)))
	*(*int64)(unsafe.Add(a, uint64(d)+16)) = fk
	W = c + 16
	iT = *(*int64)(unsafe.Add(a, uint64(W)))
	*(*int64)(unsafe.Add(a, uint64(d))) = iT
	a4 = *(*int64)(unsafe.Add(a, uint64(a3)))
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = a4
	if guarded && uint64(a4+420) >= m.MaxMem || !guarded && uint64(a4+420)|(m.MemSize.Load()-uint64(a4+420+1)) >= 1<<48 {
		panic(oob{})
	}
	kk = int32(*(*uint8)(unsafe.Add(a, uint64(a4+420))))
	kl = kk & 63
	*(*uint8)(unsafe.Add(a, uint64(d)+42)) = uint8(kl)
	if !guarded && uint64(c+42)|(m.MemSize.Load()-uint64(c+42+1)) >= 1<<48 {
		panic(oob{})
	}
	km = int32(*(*uint8)(unsafe.Add(a, uint64(c+42))))
	kn = km & 1
	*(*uint8)(unsafe.Add(a, uint64(d)+44)) = uint8(kn)
	ko = int32(*(*uint16)(unsafe.Add(a, uint64(c+40))))
	*(*uint16)(unsafe.Add(a, uint64(d)+40)) = uint16(ko)
	kp = *(*int32)(unsafe.Add(a, uint64(c+36)))
	*(*int32)(unsafe.Add(a, uint64(d)+36)) = kp
	fQ = int64(*(*uint32)(unsafe.Add(a, uint64(i))))
	if 32 < uint64(fQ) {
		goto b
	}
	switch base.I32_wrap_i64(fQ) - 1 {
	case 0, 3, 6, 9, 12, 14, 15, 16, 18, 20, 22, 24:
		goto b
	case 1, 25:
		goto aK
	case 2:
		goto aL
	case 4, 26:
		goto aM
	case 5:
		goto aN
	case 7, 27:
		goto aO
	case 8:
		goto aP
	case 10, 28:
		goto aQ
	case 11:
		goto aR
	case 13, 29:
		goto aS
	case 17:
		goto aT
	case 19, 30:
		goto aU
	case 21:
		goto aV
	case 23, 31:
		goto aW
	default:
	}
	z = c + 48
	if !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+1)) >= 1<<48 {
		panic(oob{})
	}
	kq = int32(*(*uint8)(unsafe.Add(a, uint64(z))))
	if kq == 1 {
		goto aX
	}
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	bd = *(*int64)(unsafe.Add(a, uint64(h)))
	be = 8
	d8 = h + be
	if !guarded && uint64(d8)|(m.MemSize.Load()-uint64(d8+8)) >= 1<<48 {
		panic(oob{})
	}
	bf = *(*int64)(unsafe.Add(a, uint64(d8)))
	if guarded && uint64(bd+be) >= m.MaxMem || !guarded && uint64(bd+be)|(m.MemSize.Load()-uint64(bd+be+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bd+be))) = bf
	if guarded && uint64(bf) >= m.MaxMem || !guarded && uint64(bf)|(m.MemSize.Load()-uint64(bf+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bf))) = bd
	*(*int64)(unsafe.Add(a, uint64(d8))) = 290
b:
	if fP != d5 {
		c = fP
		goto aH
	}
	goto ac
aI:
	if h0&268435776 != 0 {
		a2 = 56
		goto aJ
	}
	fk = fO
	goto w
a:
	m.StepsLeft = b - 1
	Fn3483(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
aW:
	if !guarded && uint64(c+76)|(m.MemSize.Load()-uint64(c+76+1)) >= 1<<48 {
		panic(oob{})
	}
	ma = int32(*(*uint8)(unsafe.Add(a, uint64(c+76))))
	if ma == 1 {
		goto aY
	}
	dr = h + 416
	if guarded && uint64(dr) >= m.MaxMem || !guarded && uint64(dr)|(m.MemSize.Load()-uint64(dr+4)) >= 1<<48 {
		panic(oob{})
	}
	iH = *(*int32)(unsafe.Add(a, uint64(dr)))
	if iH != -1 {
		goto aZ
	}
	md = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if md != 0 {
		goto x
	}
	me = 1
	*(*uint8)(unsafe.Add(a, _consts[86])) = uint8(me)
	g8 = 0
	m.StepsLeft = b - 1
	Fn427(m, 920256, 1281, g8, g8)
	a = m.M
	b = m.StepsLeft
x:
	jD = *(*int64)(unsafe.Add(a, uint64(c+48)))
	ds = jD + 40
	if guarded && uint64(ds) >= m.MaxMem || !guarded && uint64(ds)|(m.MemSize.Load()-uint64(ds+1)) >= 1<<48 {
		panic(oob{})
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint64(ds))))
	eL = *(*int64)(unsafe.Add(a, uint64(W)))
	if guarded && uint64(eL+2268) >= m.MaxMem || !guarded && uint64(eL+2268)|(m.MemSize.Load()-uint64(eL+2268+1)) >= 1<<48 {
		panic(oob{})
	}
	mf = int32(*(*uint8)(unsafe.Add(a, uint64(eL+2268))))
	mg = iI&base.I32_rotl(int32(-2), base.B2i32(mf == 0))&3 | iI&252
	*(*uint8)(unsafe.Add(a, uint64(ds))) = uint8(mg)
y:
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	dt = *(*int64)(unsafe.Add(a, uint64(c)))
	du = *(*int64)(unsafe.Add(a, uint64(f)))
	if guarded && uint64(dt+8) >= m.MaxMem || !guarded && uint64(dt+8)|(m.MemSize.Load()-uint64(dt+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dt+8))) = du
	if guarded && uint64(du) >= m.MaxMem || !guarded && uint64(du)|(m.MemSize.Load()-uint64(du+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(du))) = dt
	*(*int64)(unsafe.Add(a, uint64(f))) = 290
	*(*int64)(unsafe.Add(a, uint64(c))) = 256
	mh = *(*int32)(unsafe.Add(a, uint64(i)))
	switch mh - 3 {
	case 0, 6:
		goto a0
	default:
		goto a
	}
aV:
	if !guarded && uint64(c+76)|(m.MemSize.Load()-uint64(c+76+1)) >= 1<<48 {
		panic(oob{})
	}
	l3 = int32(*(*uint8)(unsafe.Add(a, uint64(c+76))))
	if l3 == 1 {
		goto a1
	}
	dh = h + 416
	if guarded && uint64(dh) >= m.MaxMem || !guarded && uint64(dh)|(m.MemSize.Load()-uint64(dh+4)) >= 1<<48 {
		panic(oob{})
	}
	iD = *(*int32)(unsafe.Add(a, uint64(dh)))
	*(*int32)(unsafe.Add(a, uint64(dh))) = iD - 1
	if iD != 0 {
		goto z
	}
	l6 = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if l6 != 0 {
		goto z
	}
	l7 = 1
	*(*uint8)(unsafe.Add(a, _consts[87])) = uint8(l7)
	gZ = 0
	m.StepsLeft = b - 1
	Fn427(m, 920256, 1275, gZ, gZ)
	a = m.M
	b = m.StepsLeft
z:
	g0 = c + 48
	di = *(*int64)(unsafe.Add(a, uint64(g0)))
	if guarded && uint64(di) >= m.MaxMem || !guarded && uint64(di)|(m.MemSize.Load()-uint64(di+8)) >= 1<<48 {
		panic(oob{})
	}
	dj = *(*int64)(unsafe.Add(a, uint64(di)))
	dk = 8
	eJ = di + dk
	if !guarded && uint64(eJ)|(m.MemSize.Load()-uint64(eJ+8)) >= 1<<48 {
		panic(oob{})
	}
	dl = *(*int64)(unsafe.Add(a, uint64(eJ)))
	if guarded && uint64(dj+dk) >= m.MaxMem || !guarded && uint64(dj+dk)|(m.MemSize.Load()-uint64(dj+dk+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dj+dk))) = dl
	if guarded && uint64(dl) >= m.MaxMem || !guarded && uint64(dl)|(m.MemSize.Load()-uint64(dl+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dl))) = dj
	*(*int64)(unsafe.Add(a, uint64(eJ))) = 290
	aP = *(*int64)(unsafe.Add(a, uint64(g0)))
	aQ = aP - -64
	if guarded && uint64(aQ) >= m.MaxMem || !guarded && uint64(aQ)|(m.MemSize.Load()-uint64(aQ+8)) >= 1<<48 {
		panic(oob{})
	}
	g1 = *(*int64)(unsafe.Add(a, uint64(aQ)))
	if g1 == aQ {
		goto b
	}
	aR = g1
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = aR + 16
	if guarded && uint64(aR) >= m.MaxMem || !guarded && uint64(aR)|(m.MemSize.Load()-uint64(aR+8)) >= 1<<48 {
		panic(oob{})
	}
	g2 = *(*int64)(unsafe.Add(a, uint64(aR)))
	if !guarded && uint64(dm)|(m.MemSize.Load()-uint64(dm+8)) >= 1<<48 {
		panic(oob{})
	}
	g3 = *(*int64)(unsafe.Add(a, uint64(dm)))
	if g3 != dm {
		goto a3
	}
a4:
	if g2 != aQ {
		aR = g2
		goto a2
	}
	goto b
aU:
	c8 = h + 416
	if guarded && uint64(c8) >= m.MaxMem || !guarded && uint64(c8)|(m.MemSize.Load()-uint64(c8+4)) >= 1<<48 {
		panic(oob{})
	}
	ix = *(*int32)(unsafe.Add(a, uint64(c8)))
	if ix != -1 {
		goto a5
	}
	lV = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if lV != 0 {
		goto A
	}
	lW = 1
	*(*uint8)(unsafe.Add(a, _consts[86])) = uint8(lW)
	gT = 0
	m.StepsLeft = b - 1
	Fn427(m, 920256, 1281, gT, gT)
	a = m.M
	b = m.StepsLeft
A:
	gU = 48
	c9 = c + gU
	if !guarded && uint64(c9)|(m.MemSize.Load()-uint64(c9+8)) >= 1<<48 {
		panic(oob{})
	}
	jx = *(*int64)(unsafe.Add(a, uint64(c9)))
	da = jx + gU
	if guarded && uint64(da) >= m.MaxMem || !guarded && uint64(da)|(m.MemSize.Load()-uint64(da+1)) >= 1<<48 {
		panic(oob{})
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint64(da))))
	eG = *(*int64)(unsafe.Add(a, uint64(W)))
	if guarded && uint64(eG+2268) >= m.MaxMem || !guarded && uint64(eG+2268)|(m.MemSize.Load()-uint64(eG+2268+1)) >= 1<<48 {
		panic(oob{})
	}
	lX = int32(*(*uint8)(unsafe.Add(a, uint64(eG+2268))))
	iz = 3
	lY = iy&base.I32_rotl(int32(-2), base.B2i32(lX == 0))&iz | iy&252
	*(*uint8)(unsafe.Add(a, uint64(da))) = uint8(lY)
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	db = *(*int64)(unsafe.Add(a, uint64(c)))
	dc = *(*int64)(unsafe.Add(a, uint64(f)))
	if guarded && uint64(db+8) >= m.MaxMem || !guarded && uint64(db+8)|(m.MemSize.Load()-uint64(db+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(db+8))) = dc
	if guarded && uint64(dc) >= m.MaxMem || !guarded && uint64(dc)|(m.MemSize.Load()-uint64(dc+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dc))) = db
	*(*int64)(unsafe.Add(a, uint64(f))) = 290
	*(*int64)(unsafe.Add(a, uint64(c))) = 256
	lZ = *(*int32)(unsafe.Add(a, uint64(i)))
	switch lZ - iz {
	case 0, 6:
		goto a6
	default:
		goto a
	}
aT:
	if guarded && uint64(c - -64) >= m.MaxMem || !guarded && uint64(c - -64)|(m.MemSize.Load()-uint64(c - -64 + 1)) >= 1<<48 {
		panic(oob{})
	}
	lR = int32(*(*uint8)(unsafe.Add(a, uint64(c - -64))))
	if lR == 1 {
		goto a7
	}
	c7 = h + 416
	if guarded && uint64(c7) >= m.MaxMem || !guarded && uint64(c7)|(m.MemSize.Load()-uint64(c7+4)) >= 1<<48 {
		panic(oob{})
	}
	iw = *(*int32)(unsafe.Add(a, uint64(c7)))
	*(*int32)(unsafe.Add(a, uint64(c7))) = iw - 1
	if iw != 0 {
		goto B
	}
	lT = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if lT != 0 {
		goto B
	}
	lU = 1
	*(*uint8)(unsafe.Add(a, _consts[87])) = uint8(lU)
	gS = 0
	m.StepsLeft = b - 1
	Fn427(m, 920256, 1275, gS, gS)
	a = m.M
	b = m.StepsLeft
B:
	if !guarded && uint64(c+48)|(m.MemSize.Load()-uint64(c+48+8)) >= 1<<48 {
		panic(oob{})
	}
	jw = *(*int64)(unsafe.Add(a, uint64(c+48)))
	m.StepsLeft = b - 1
	Fn13492(m, h, jw)
	a = m.M
	b = m.StepsLeft
	goto b
aS:
	ez = c + 60
	if !guarded && uint64(ez)|(m.MemSize.Load()-uint64(ez+4)) >= 1<<48 {
		panic(oob{})
	}
	lA = *(*int32)(unsafe.Add(a, uint64(ez)))
	if lA != 0 {
		goto a8
	}
a9:
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	cY = *(*int64)(unsafe.Add(a, uint64(c)))
	cZ = *(*int64)(unsafe.Add(a, uint64(f)))
	if guarded && uint64(cY+8) >= m.MaxMem || !guarded && uint64(cY+8)|(m.MemSize.Load()-uint64(cY+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cY+8))) = cZ
	if guarded && uint64(cZ) >= m.MaxMem || !guarded && uint64(cZ)|(m.MemSize.Load()-uint64(cZ+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cZ))) = cY
	*(*int64)(unsafe.Add(a, uint64(f))) = 290
	*(*int64)(unsafe.Add(a, uint64(c))) = 256
	lQ = *(*int32)(unsafe.Add(a, uint64(i)))
	switch lQ - 3 {
	case 0, 6:
		goto ba
	default:
		goto a
	}
aR:
	L = c + 56
	if !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+1)) >= 1<<48 {
		panic(oob{})
	}
	lq = int32(*(*uint8)(unsafe.Add(a, uint64(L))))
	if lq == 1 {
		goto bb
	}
	ev = c + 60
	if !guarded && uint64(ev)|(m.MemSize.Load()-uint64(ev+4)) >= 1<<48 {
		panic(oob{})
	}
	ls = *(*int32)(unsafe.Add(a, uint64(ev)))
	if ls != 0 {
		goto bc
	}
bd:
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	cK = *(*int64)(unsafe.Add(a, uint64(c)))
	cL = *(*int64)(unsafe.Add(a, uint64(f)))
	if guarded && uint64(cK+8) >= m.MaxMem || !guarded && uint64(cK+8)|(m.MemSize.Load()-uint64(cK+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cK+8))) = cL
	if guarded && uint64(cL) >= m.MaxMem || !guarded && uint64(cL)|(m.MemSize.Load()-uint64(cL+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cL))) = cK
	*(*int64)(unsafe.Add(a, uint64(f))) = 290
	*(*int64)(unsafe.Add(a, uint64(c))) = 256
	lz = *(*int32)(unsafe.Add(a, uint64(i)))
	switch lz - 3 {
	case 0, 6:
		goto be
	default:
		goto a
	}
aQ:
	cq = h + 416
	if guarded && uint64(cq) >= m.MaxMem || !guarded && uint64(cq)|(m.MemSize.Load()-uint64(cq+4)) >= 1<<48 {
		panic(oob{})
	}
	in = *(*int32)(unsafe.Add(a, uint64(cq)))
	if in != -1 {
		goto bf
	}
	lj = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if lj != 0 {
		goto C
	}
	lk = 1
	*(*uint8)(unsafe.Add(a, _consts[86])) = uint8(lk)
	gA = 0
	m.StepsLeft = b - 1
	Fn427(m, 920256, 1281, gA, gA)
	a = m.M
	b = m.StepsLeft
C:
	es = c + 80
	if !guarded && uint64(es)|(m.MemSize.Load()-uint64(es+8)) >= 1<<48 {
		panic(oob{})
	}
	jg = *(*int64)(unsafe.Add(a, uint64(es)))
	cr = 200
	cs = jg + cr
	if guarded && uint64(cs) >= m.MaxMem || !guarded && uint64(cs)|(m.MemSize.Load()-uint64(cs+2)) >= 1<<48 {
		panic(oob{})
	}
	ll = int32(*(*uint16)(unsafe.Add(a, uint64(cs))))
	et = *(*int64)(unsafe.Add(a, uint64(W)))
	if guarded && uint64(et+2268) >= m.MaxMem || !guarded && uint64(et+2268)|(m.MemSize.Load()-uint64(et+2268+1)) >= 1<<48 {
		panic(oob{})
	}
	lm = int32(*(*uint8)(unsafe.Add(a, uint64(et+2268))))
	ln = ll & (base.I32_rotl(int32(-2), base.B2i32(lm == 0))<<14 | 16383)
	*(*uint16)(unsafe.Add(a, uint64(cs))) = uint16(ln)
	ct = *(*int64)(unsafe.Add(a, uint64(es)))
	if guarded && uint64(ct+cr) >= m.MaxMem || !guarded && uint64(ct+cr)|(m.MemSize.Load()-uint64(ct+cr+1)) >= 1<<48 {
		panic(oob{})
	}
	lo = int32(*(*uint8)(unsafe.Add(a, uint64(ct+cr))))
	if lo&72 != 0 {
		goto bg
	}
bh:
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	cu = *(*int64)(unsafe.Add(a, uint64(c)))
	cv = *(*int64)(unsafe.Add(a, uint64(f)))
	if guarded && uint64(cu+8) >= m.MaxMem || !guarded && uint64(cu+8)|(m.MemSize.Load()-uint64(cu+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cu+8))) = cv
	if guarded && uint64(cv) >= m.MaxMem || !guarded && uint64(cv)|(m.MemSize.Load()-uint64(cv+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cv))) = cu
	*(*int64)(unsafe.Add(a, uint64(f))) = 290
	*(*int64)(unsafe.Add(a, uint64(c))) = 256
	lp = *(*int32)(unsafe.Add(a, uint64(i)))
	switch lp - 3 {
	case 0, 6:
		goto bi
	default:
		goto a
	}
aP:
	b9 = c - -64
	if guarded && uint64(b9) >= m.MaxMem || !guarded && uint64(b9)|(m.MemSize.Load()-uint64(b9+8)) >= 1<<48 {
		panic(oob{})
	}
	ca = *(*int64)(unsafe.Add(a, uint64(b9)))
	eq = c + 72
	if !guarded && uint64(eq)|(m.MemSize.Load()-uint64(eq+8)) >= 1<<48 {
		panic(oob{})
	}
	cb = *(*int64)(unsafe.Add(a, uint64(eq)))
	if guarded && uint64(ca+8) >= m.MaxMem || !guarded && uint64(ca+8)|(m.MemSize.Load()-uint64(ca+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ca+8))) = cb
	if guarded && uint64(cb) >= m.MaxMem || !guarded && uint64(cb)|(m.MemSize.Load()-uint64(cb+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cb))) = ca
	*(*int64)(unsafe.Add(a, uint64(eq))) = 290
	*(*int64)(unsafe.Add(a, uint64(b9))) = 256
	if !guarded && uint64(c+104)|(m.MemSize.Load()-uint64(c+104+1)) >= 1<<48 {
		panic(oob{})
	}
	lb = int32(*(*uint8)(unsafe.Add(a, uint64(c+104))))
	if lb == 1 {
		goto bj
	}
	cg = h + 416
	if guarded && uint64(cg) >= m.MaxMem || !guarded && uint64(cg)|(m.MemSize.Load()-uint64(cg+4)) >= 1<<48 {
		panic(oob{})
	}
	im = *(*int32)(unsafe.Add(a, uint64(cg)))
	*(*int32)(unsafe.Add(a, uint64(cg))) = im - 1
	if im != 0 {
		goto D
	}
	ld = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if ld != 0 {
		goto D
	}
	le = 1
	*(*uint8)(unsafe.Add(a, _consts[87])) = uint8(le)
	gw = 0
	m.StepsLeft = b - 1
	Fn427(m, 920256, 1275, gw, gw)
	a = m.M
	b = m.StepsLeft
D:
	if !guarded && uint64(c+105)|(m.MemSize.Load()-uint64(c+105+1)) >= 1<<48 {
		panic(oob{})
	}
	lf = int32(*(*uint8)(unsafe.Add(a, uint64(c+105))))
	if lf == 1 {
		goto bk
	}
	gz = c + 80
	jf = *(*int64)(unsafe.Add(a, uint64(gz)))
	cl = jf + 200
	if guarded && uint64(cl) >= m.MaxMem || !guarded && uint64(cl)|(m.MemSize.Load()-uint64(cl+2)) >= 1<<48 {
		panic(oob{})
	}
	lh = int32(*(*uint16)(unsafe.Add(a, uint64(cl))))
	li = lh | 8192
	*(*uint16)(unsafe.Add(a, uint64(cl))) = uint16(li)
	cm = *(*int64)(unsafe.Add(a, uint64(gz)))
	if guarded && uint64(cm) >= m.MaxMem || !guarded && uint64(cm)|(m.MemSize.Load()-uint64(cm+8)) >= 1<<48 {
		panic(oob{})
	}
	cn = *(*int64)(unsafe.Add(a, uint64(cm)))
	co = 8
	er = cm + co
	if !guarded && uint64(er)|(m.MemSize.Load()-uint64(er+8)) >= 1<<48 {
		panic(oob{})
	}
	cp = *(*int64)(unsafe.Add(a, uint64(er)))
	if guarded && uint64(cn+co) >= m.MaxMem || !guarded && uint64(cn+co)|(m.MemSize.Load()-uint64(cn+co+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cn+co))) = cp
	if guarded && uint64(cp) >= m.MaxMem || !guarded && uint64(cp)|(m.MemSize.Load()-uint64(cp+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cp))) = cn
	*(*int64)(unsafe.Add(a, uint64(er))) = 290
	goto b
aO:
	aH = c + 56
	if !guarded && uint64(aH)|(m.MemSize.Load()-uint64(aH+8)) >= 1<<48 {
		panic(oob{})
	}
	i8 = *(*int64)(unsafe.Add(a, uint64(aH)))
	bY = i8 + 80
	if guarded && uint64(bY) >= m.MaxMem || !guarded && uint64(bY)|(m.MemSize.Load()-uint64(bY+4)) >= 1<<48 {
		panic(oob{})
	}
	ih = *(*int32)(unsafe.Add(a, uint64(bY)))
	if ih != -1 {
		goto bl
	}
	k1 = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if k1 != 0 {
		goto E
	}
	k2 = 1
	*(*uint8)(unsafe.Add(a, _consts[86])) = uint8(k2)
	gj = 0
	m.StepsLeft = b - 1
	Fn427(m, 920256, 1281, gj, gj)
	a = m.M
	b = m.StepsLeft
E:
	ek = c + 48
	i9 = *(*int64)(unsafe.Add(a, uint64(ek)))
	gk = 16
	bZ = i9 + gk
	if guarded && uint64(bZ) >= m.MaxMem || !guarded && uint64(bZ)|(m.MemSize.Load()-uint64(bZ+8)) >= 1<<48 {
		panic(oob{})
	}
	gl = *(*int64)(unsafe.Add(a, uint64(bZ)))
	el = *(*int64)(unsafe.Add(a, uint64(W)))
	if guarded && uint64(el+2268) >= m.MaxMem || !guarded && uint64(el+2268)|(m.MemSize.Load()-uint64(el+2268+1)) >= 1<<48 {
		panic(oob{})
	}
	k3 = int32(*(*uint8)(unsafe.Add(a, uint64(el+2268))))
	*(*int64)(unsafe.Add(a, uint64(bZ))) = gl&(base.I64_extend_i32_u(base.I32_rotl(int32(-2), base.B2i32(k3 == 0)))<<42)&13194139533312 | gl&-13194139533313
	gm = *(*int64)(unsafe.Add(a, uint64(ek)))
	b0 = gm + gk
	if guarded && uint64(b0) >= m.MaxMem || !guarded && uint64(b0)|(m.MemSize.Load()-uint64(b0+8)) >= 1<<48 {
		panic(oob{})
	}
	gn = *(*int64)(unsafe.Add(a, uint64(b0)))
	if gn&72040001851883520 == 0 {
		goto F
	}
	gp = gm + 24
	Z = gp
	gq = gn
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(Z) >= m.MaxMem || !guarded && uint64(Z)|(m.MemSize.Load()-uint64(Z+8)) >= 1<<48 {
		panic(oob{})
	}
	aI = *(*int64)(unsafe.Add(a, uint64(Z)))
	if aI == 0 {
		goto F
	}
	if guarded && uint64(aI+32) >= m.MaxMem || !guarded && uint64(aI+32)|(m.MemSize.Load()-uint64(aI+32+8)) >= 1<<48 {
		panic(oob{})
	}
	gr = *(*int64)(unsafe.Add(a, uint64(aI+32)))
	if gr != 0 {
		goto bn
	}
	fn = gq
	b1 = aI
bo:
	if guarded && uint64(b1+16) >= m.MaxMem || !guarded && uint64(b1+16)|(m.MemSize.Load()-uint64(b1+16+4)) >= 1<<48 {
		panic(oob{})
	}
	jc = int64(*(*uint32)(unsafe.Add(a, uint64(b1+16))))
	gs = Z + jc
	if gs != gp+int64(uint64(fn)>>44)&4095 {
		Z = gs
		gq = fn
		goto bm
	}
F:
	em = *(*int64)(unsafe.Add(a, uint64(aH)))
	if guarded && uint64(em+84) >= m.MaxMem || !guarded && uint64(em+84)|(m.MemSize.Load()-uint64(em+84+1)) >= 1<<48 {
		panic(oob{})
	}
	k4 = int32(*(*uint8)(unsafe.Add(a, uint64(em+84))))
	if k4&2 != 0 {
		goto bp
	}
bq:
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	b5 = *(*int64)(unsafe.Add(a, uint64(c)))
	b6 = *(*int64)(unsafe.Add(a, uint64(f)))
	if guarded && uint64(b5+8) >= m.MaxMem || !guarded && uint64(b5+8)|(m.MemSize.Load()-uint64(b5+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b5+8))) = b6
	if guarded && uint64(b6) >= m.MaxMem || !guarded && uint64(b6)|(m.MemSize.Load()-uint64(b6+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b6))) = b5
	*(*int64)(unsafe.Add(a, uint64(f))) = 290
	*(*int64)(unsafe.Add(a, uint64(c))) = 256
	la = *(*int32)(unsafe.Add(a, uint64(i)))
	switch la - 3 {
	case 0, 6:
		goto br
	default:
		goto a
	}
aN:
	if !guarded && uint64(c+76)|(m.MemSize.Load()-uint64(c+76+1)) >= 1<<48 {
		panic(oob{})
	}
	kR = int32(*(*uint8)(unsafe.Add(a, uint64(c+76))))
	if kR == 1 {
		goto bs
	}
	f9 = c + 56
	i2 = *(*int64)(unsafe.Add(a, uint64(f9)))
	bO = i2 + 80
	if guarded && uint64(bO) >= m.MaxMem || !guarded && uint64(bO)|(m.MemSize.Load()-uint64(bO+4)) >= 1<<48 {
		panic(oob{})
	}
	ib = *(*int32)(unsafe.Add(a, uint64(bO)))
	*(*int32)(unsafe.Add(a, uint64(bO))) = ib - 1
	if ib != 0 {
		goto G
	}
	kT = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if kT != 0 {
		goto G
	}
	kU = 1
	*(*uint8)(unsafe.Add(a, _consts[87])) = uint8(kU)
	ga = 0
	m.StepsLeft = b - 1
	Fn427(m, 920256, 1275, ga, ga)
	a = m.M
	b = m.StepsLeft
G:
	gb = c + 48
	bP = *(*int64)(unsafe.Add(a, uint64(gb)))
	if guarded && uint64(bP) >= m.MaxMem || !guarded && uint64(bP)|(m.MemSize.Load()-uint64(bP+8)) >= 1<<48 {
		panic(oob{})
	}
	bQ = *(*int64)(unsafe.Add(a, uint64(bP)))
	bR = 8
	ef = bP + bR
	if !guarded && uint64(ef)|(m.MemSize.Load()-uint64(ef+8)) >= 1<<48 {
		panic(oob{})
	}
	bS = *(*int64)(unsafe.Add(a, uint64(ef)))
	if guarded && uint64(bQ+bR) >= m.MaxMem || !guarded && uint64(bQ+bR)|(m.MemSize.Load()-uint64(bQ+bR+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bQ+bR))) = bS
	if guarded && uint64(bS) >= m.MaxMem || !guarded && uint64(bS)|(m.MemSize.Load()-uint64(bS+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bS))) = bQ
	*(*int64)(unsafe.Add(a, uint64(ef))) = 290
	gc = *(*int64)(unsafe.Add(a, uint64(gb)))
	bT = gc + 16
	if guarded && uint64(bT) >= m.MaxMem || !guarded && uint64(bT)|(m.MemSize.Load()-uint64(bT+8)) >= 1<<48 {
		panic(oob{})
	}
	gd = *(*int64)(unsafe.Add(a, uint64(bT)))
	if gd&72040001851883520 == 0 {
		goto H
	}
	ge = gc + 24
	X = ge
	gf = gd
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(X) >= m.MaxMem || !guarded && uint64(X)|(m.MemSize.Load()-uint64(X+8)) >= 1<<48 {
		panic(oob{})
	}
	aE = *(*int64)(unsafe.Add(a, uint64(X)))
	if aE == 0 {
		goto H
	}
	if guarded && uint64(aE+40) >= m.MaxMem || !guarded && uint64(aE+40)|(m.MemSize.Load()-uint64(aE+40+8)) >= 1<<48 {
		panic(oob{})
	}
	gg = *(*int64)(unsafe.Add(a, uint64(aE+40)))
	if gg != 0 {
		goto bu
	}
	fl = gf
	bU = aE
bv:
	if guarded && uint64(bU+16) >= m.MaxMem || !guarded && uint64(bU+16)|(m.MemSize.Load()-uint64(bU+16+4)) >= 1<<48 {
		panic(oob{})
	}
	i5 = int64(*(*uint32)(unsafe.Add(a, uint64(bU+16))))
	gh = X + i5
	if gh != ge+int64(uint64(fl)>>44)&4095 {
		X = gh
		gf = fl
		goto bt
	}
H:
	eg = *(*int64)(unsafe.Add(a, uint64(f9)))
	if guarded && uint64(eg+84) >= m.MaxMem || !guarded && uint64(eg+84)|(m.MemSize.Load()-uint64(eg+84+1)) >= 1<<48 {
		panic(oob{})
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint64(eg+84))))
	if kV&2 == 0 {
		goto b
	}
	if guarded && uint64(c - -64) >= m.MaxMem || !guarded && uint64(c - -64)|(m.MemSize.Load()-uint64(c - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	fm = *(*int64)(unsafe.Add(a, uint64(c - -64)))
	ic = 0
	if fm != 0 {
		goto bw
	}
bx:
	goto b
aM:
	if !guarded && uint64(c+89)|(m.MemSize.Load()-uint64(c+89+1)) >= 1<<48 {
		panic(oob{})
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint64(c+89))))
	if kI == 1 {
		goto by
	}
	bE = h + 416
	if guarded && uint64(bE) >= m.MaxMem || !guarded && uint64(bE)|(m.MemSize.Load()-uint64(bE+4)) >= 1<<48 {
		panic(oob{})
	}
	ia = *(*int32)(unsafe.Add(a, uint64(bE)))
	if ia != -1 {
		goto bz
	}
	kL = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if kL != 0 {
		goto I
	}
	kM = 1
	*(*uint8)(unsafe.Add(a, _consts[86])) = uint8(kM)
	f4 = 0
	m.StepsLeft = b - 1
	Fn427(m, 920256, 1281, f4, f4)
	a = m.M
	b = m.StepsLeft
I:
	if guarded && uint64(c - -64) >= m.MaxMem || !guarded && uint64(c - -64)|(m.MemSize.Load()-uint64(c - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	i1 = *(*int64)(unsafe.Add(a, uint64(c - -64)))
	bF = i1 + 84
	if guarded && uint64(bF) >= m.MaxMem || !guarded && uint64(bF)|(m.MemSize.Load()-uint64(bF+1)) >= 1<<48 {
		panic(oob{})
	}
	kN = int32(*(*uint8)(unsafe.Add(a, uint64(bF))))
	ee = *(*int64)(unsafe.Add(a, uint64(W)))
	if guarded && uint64(ee+2268) >= m.MaxMem || !guarded && uint64(ee+2268)|(m.MemSize.Load()-uint64(ee+2268+1)) >= 1<<48 {
		panic(oob{})
	}
	kO = int32(*(*uint8)(unsafe.Add(a, uint64(ee+2268))))
	kP = kN & (base.I32_rotl(int32(-2), base.B2i32(kO == 0))<<6 | 63)
	*(*uint8)(unsafe.Add(a, uint64(bF))) = uint8(kP)
J:
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	bG = *(*int64)(unsafe.Add(a, uint64(c)))
	bH = *(*int64)(unsafe.Add(a, uint64(f)))
	if guarded && uint64(bG+8) >= m.MaxMem || !guarded && uint64(bG+8)|(m.MemSize.Load()-uint64(bG+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bG+8))) = bH
	if guarded && uint64(bH) >= m.MaxMem || !guarded && uint64(bH)|(m.MemSize.Load()-uint64(bH+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bH))) = bG
	*(*int64)(unsafe.Add(a, uint64(f))) = 290
	*(*int64)(unsafe.Add(a, uint64(c))) = 256
	kQ = *(*int32)(unsafe.Add(a, uint64(i)))
	switch kQ - 3 {
	case 0, 6:
		goto bA
	default:
		goto a
	}
aL:
	if !guarded && uint64(c+89)|(m.MemSize.Load()-uint64(c+89+1)) >= 1<<48 {
		panic(oob{})
	}
	kA = int32(*(*uint8)(unsafe.Add(a, uint64(c+89))))
	if kA == 1 {
		goto bB
	}
	if !guarded && uint64(c+90)|(m.MemSize.Load()-uint64(c+90+1)) >= 1<<48 {
		panic(oob{})
	}
	kE = int32(*(*uint8)(unsafe.Add(a, uint64(c+90))))
	if kE == 1 {
		goto bC
	}
	bx = h + 416
	if guarded && uint64(bx) >= m.MaxMem || !guarded && uint64(bx)|(m.MemSize.Load()-uint64(bx+4)) >= 1<<48 {
		panic(oob{})
	}
	h9 = *(*int32)(unsafe.Add(a, uint64(bx)))
	*(*int32)(unsafe.Add(a, uint64(bx))) = h9 - 1
	if h9 != 0 {
		goto K
	}
	kG = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if kG != 0 {
		goto K
	}
	kH = 1
	*(*uint8)(unsafe.Add(a, _consts[87])) = uint8(kH)
	f0 = 0
	m.StepsLeft = b - 1
	Fn427(m, 920256, 1275, f0, f0)
	a = m.M
	b = m.StepsLeft
K:
	by = c - -64
	if guarded && uint64(by) >= m.MaxMem || !guarded && uint64(by)|(m.MemSize.Load()-uint64(by+8)) >= 1<<48 {
		panic(oob{})
	}
	iX = *(*int64)(unsafe.Add(a, uint64(by)))
	m.StepsLeft = b - 1
	Fn13457(m, iX)
	a = m.M
	b = m.StepsLeft
	iY = *(*int64)(unsafe.Add(a, uint64(W)))
	iZ = *(*int64)(unsafe.Add(a, uint64(by)))
	m.StepsLeft = b - 1
	Fn13489(m, iY, h, iZ, 0)
	a = m.M
	b = m.StepsLeft
	goto b
aK:
	bg = h + 420
	if guarded && uint64(bg) >= m.MaxMem || !guarded && uint64(bg)|(m.MemSize.Load()-uint64(bg+2)) >= 1<<48 {
		panic(oob{})
	}
	kw = int32(*(*uint16)(unsafe.Add(a, uint64(bg))))
	d9 = *(*int64)(unsafe.Add(a, uint64(W)))
	if guarded && uint64(d9+2268) >= m.MaxMem || !guarded && uint64(d9+2268)|(m.MemSize.Load()-uint64(d9+2268+1)) >= 1<<48 {
		panic(oob{})
	}
	kx = int32(*(*uint8)(unsafe.Add(a, uint64(d9+2268))))
	ky = kw & (base.I32_rotl(int32(-2), base.B2i32(kx == 0))<<14 | 16383)
	*(*uint16)(unsafe.Add(a, uint64(bg))) = uint16(ky)
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	bh = *(*int64)(unsafe.Add(a, uint64(c)))
	bi = *(*int64)(unsafe.Add(a, uint64(f)))
	if guarded && uint64(bh+8) >= m.MaxMem || !guarded && uint64(bh+8)|(m.MemSize.Load()-uint64(bh+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bh+8))) = bi
	if guarded && uint64(bi) >= m.MaxMem || !guarded && uint64(bi)|(m.MemSize.Load()-uint64(bi+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bi))) = bh
	*(*int64)(unsafe.Add(a, uint64(f))) = 290
	*(*int64)(unsafe.Add(a, uint64(c))) = 256
	kz = *(*int32)(unsafe.Add(a, uint64(i)))
	switch kz - 3 {
	case 0, 6:
		goto bD
	default:
		goto a
	}
aX:
	ak = h + 420
	if guarded && uint64(ak) >= m.MaxMem || !guarded && uint64(ak)|(m.MemSize.Load()-uint64(ak+2)) >= 1<<48 {
		panic(oob{})
	}
	fe = int32(*(*uint16)(unsafe.Add(a, uint64(ak))))
	fB = int32(uint32(fe) >> 6)
	if fB&56 == 0 {
		goto bE
	}
	if fB&8 != 0 {
		goto bF
	}
	if fB&16 != 0 {
		goto bG
	}
	h4 = fe
bH:
	ff = h4
bI:
	if ff&2048 != 0 {
		goto bJ
	}
	h5 = ff
bK:
	ku = h5 & 61951
	*(*uint16)(unsafe.Add(a, uint64(ak))) = uint16(ku)
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	a9 = *(*int64)(unsafe.Add(a, uint64(c)))
	ba = *(*int64)(unsafe.Add(a, uint64(f)))
	if guarded && uint64(a9+8) >= m.MaxMem || !guarded && uint64(a9+8)|(m.MemSize.Load()-uint64(a9+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a9+8))) = ba
	if guarded && uint64(ba) >= m.MaxMem || !guarded && uint64(ba)|(m.MemSize.Load()-uint64(ba+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ba))) = a9
	*(*int64)(unsafe.Add(a, uint64(f))) = 290
	*(*int64)(unsafe.Add(a, uint64(c))) = 256
	kv = *(*int32)(unsafe.Add(a, uint64(i)))
	switch kv - 3 {
	case 0, 6:
		goto bL
	default:
		goto a
	}
bE:
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	a5 = *(*int64)(unsafe.Add(a, uint64(c)))
	a6 = *(*int64)(unsafe.Add(a, uint64(f)))
	if guarded && uint64(a5+8) >= m.MaxMem || !guarded && uint64(a5+8)|(m.MemSize.Load()-uint64(a5+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a5+8))) = a6
	if guarded && uint64(a6) >= m.MaxMem || !guarded && uint64(a6)|(m.MemSize.Load()-uint64(a6+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a6))) = a5
	*(*int64)(unsafe.Add(a, uint64(f))) = 290
	*(*int64)(unsafe.Add(a, uint64(c))) = 256
	kr = *(*int32)(unsafe.Add(a, uint64(i)))
	switch kr - 3 {
	case 0, 6:
	default:
		goto a
	}
	if c == 0 {
		goto a
	}
	if !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+8)) >= 1<<48 {
		panic(oob{})
	}
	a7 = *(*int64)(unsafe.Add(a, uint64(z)))
	d6 = c + 56
	if !guarded && uint64(d6)|(m.MemSize.Load()-uint64(d6+8)) >= 1<<48 {
		panic(oob{})
	}
	a8 = *(*int64)(unsafe.Add(a, uint64(d6)))
	if guarded && uint64(a7+8) >= m.MaxMem || !guarded && uint64(a7+8)|(m.MemSize.Load()-uint64(a7+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a7+8))) = a8
	if guarded && uint64(a8) >= m.MaxMem || !guarded && uint64(a8)|(m.MemSize.Load()-uint64(a8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a8))) = a7
	*(*int64)(unsafe.Add(a, uint64(d6))) = 290
	*(*int64)(unsafe.Add(a, uint64(z))) = 256
	goto a
bF:
	h1 = fe & 65471
	*(*uint16)(unsafe.Add(a, uint64(ak))) = uint16(h1)
	aD = h + 176
	if guarded && uint64(aD) >= m.MaxMem || !guarded && uint64(aD)|(m.MemSize.Load()-uint64(aD+8)) >= 1<<48 {
		panic(oob{})
	}
	fR = *(*int64)(unsafe.Add(a, uint64(aD)))
	if fR != aD {
		goto bM
	}
	h3 = h1
bN:
	ff = h3 | 64
	goto bI
bM:
	G = fR
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(G+52) >= m.MaxMem || !guarded && uint64(G+52)|(m.MemSize.Load()-uint64(G+52+1)) >= 1<<48 {
		panic(oob{})
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, uint64(G+52))))
	if h2&1 == 0 {
		goto L
	}
	if guarded && uint64(l0+2268) >= m.MaxMem || !guarded && uint64(l0+2268)|(m.MemSize.Load()-uint64(l0+2268+1)) >= 1<<48 {
		panic(oob{})
	}
	ks = int32(*(*uint8)(unsafe.Add(a, uint64(l0+2268))))
	if int32(1)<<(uint(base.B2i32(ks == 0))%32)&int32(uint32(h2)>>6) != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn13489(m, l0, h, G-32, 0)
	a = m.M
	b = m.StepsLeft
L:
	if guarded && uint64(G) >= m.MaxMem || !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+8)) >= 1<<48 {
		panic(oob{})
	}
	fS = *(*int64)(unsafe.Add(a, uint64(G)))
	if fS != aD {
		G = fS
		goto bO
	}
	kt = int32(*(*uint16)(unsafe.Add(a, uint64(ak))))
	h3 = kt
	goto bN
bG:
	h4 = fe & 64959
	goto bH
bJ:
	if !guarded && uint64(h+424)|(m.MemSize.Load()-uint64(h+424+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(h+424))) = 0
	h5 = ff & 65407
	goto bK
bL:
	if c == 0 {
		goto a
	}
	if !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+8)) >= 1<<48 {
		panic(oob{})
	}
	bb = *(*int64)(unsafe.Add(a, uint64(z)))
	d7 = c + 56
	if !guarded && uint64(d7)|(m.MemSize.Load()-uint64(d7+8)) >= 1<<48 {
		panic(oob{})
	}
	bc = *(*int64)(unsafe.Add(a, uint64(d7)))
	if guarded && uint64(bb+8) >= m.MaxMem || !guarded && uint64(bb+8)|(m.MemSize.Load()-uint64(bb+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bb+8))) = bc
	if guarded && uint64(bc) >= m.MaxMem || !guarded && uint64(bc)|(m.MemSize.Load()-uint64(bc+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bc))) = bb
	*(*int64)(unsafe.Add(a, uint64(d7))) = 290
	*(*int64)(unsafe.Add(a, uint64(z))) = 256
	goto a
bD:
	if c == 0 {
		goto a
	}
	ea = c + 48
	if !guarded && uint64(ea)|(m.MemSize.Load()-uint64(ea+8)) >= 1<<48 {
		panic(oob{})
	}
	bj = *(*int64)(unsafe.Add(a, uint64(ea)))
	eb = c + 56
	if !guarded && uint64(eb)|(m.MemSize.Load()-uint64(eb+8)) >= 1<<48 {
		panic(oob{})
	}
	bk = *(*int64)(unsafe.Add(a, uint64(eb)))
	if guarded && uint64(bj+8) >= m.MaxMem || !guarded && uint64(bj+8)|(m.MemSize.Load()-uint64(bj+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bj+8))) = bk
	if guarded && uint64(bk) >= m.MaxMem || !guarded && uint64(bk)|(m.MemSize.Load()-uint64(bk+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bk))) = bj
	*(*int64)(unsafe.Add(a, uint64(eb))) = 290
	*(*int64)(unsafe.Add(a, uint64(ea))) = 256
	goto a
bB:
	bl = c + 104
	if !guarded && uint64(bl)|(m.MemSize.Load()-uint64(bl+8)) >= 1<<48 {
		panic(oob{})
	}
	fT = *(*int64)(unsafe.Add(a, uint64(bl)))
	if fT != bl {
		goto bP
	}
bQ:
	iV = *(*int64)(unsafe.Add(a, uint64(c+80)))
	m.StepsLeft = b - 1
	Fn3084(m, iV)
	a = m.M
	b = m.StepsLeft
	iW = *(*int64)(unsafe.Add(a, uint64(c+72)))
	m.StepsLeft = b - 1
	Fn3483(m, iW)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	bp = *(*int64)(unsafe.Add(a, uint64(c)))
	bq = *(*int64)(unsafe.Add(a, uint64(f)))
	if guarded && uint64(bp+8) >= m.MaxMem || !guarded && uint64(bp+8)|(m.MemSize.Load()-uint64(bp+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bp+8))) = bq
	if guarded && uint64(bq) >= m.MaxMem || !guarded && uint64(bq)|(m.MemSize.Load()-uint64(bq+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bq))) = bp
	*(*int64)(unsafe.Add(a, uint64(f))) = 290
	*(*int64)(unsafe.Add(a, uint64(c))) = 256
	kD = *(*int32)(unsafe.Add(a, uint64(i)))
	switch kD - 3 {
	case 0, 6:
		goto bR
	default:
		goto a
	}
bP:
	if guarded {
		if uint64(h)+420 >= m.MaxMem {
			panic(oob{})
		}
	}
	K = fT
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(K) >= m.MaxMem || !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+8)) >= 1<<48 {
		panic(oob{})
	}
	ec = *(*int64)(unsafe.Add(a, uint64(K)))
	if !guarded && uint64(h+420)|(m.MemSize.Load()-uint64(h+420+1)) >= 1<<48 {
		panic(oob{})
	}
	kB = int32(*(*uint8)(unsafe.Add(a, uint64(h+420))))
	if kB&64 != 0 {
		al = ec
		goto M
	}
	bm = K + 16
	if !guarded && uint64(bm)|(m.MemSize.Load()-uint64(bm+8)) >= 1<<48 {
		panic(oob{})
	}
	fU = *(*int64)(unsafe.Add(a, uint64(bm)))
	if fU == bm {
		al = ec
		goto M
	}
	o = fU
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h6 = 1
	if guarded && uint64(o+56) >= m.MaxMem || !guarded && uint64(o+56)|(m.MemSize.Load()-uint64(o+56+1)) >= 1<<48 {
		panic(oob{})
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint64(o+56))))
	if h7 == h6 {
		goto bU
	}
	h8 = h7
bV:
	m.StepsLeft = b - 1
	Fn13200(m, l0, h8, o)
	a = m.M
	b = m.StepsLeft
bW:
	if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+8)) >= 1<<48 {
		panic(oob{})
	}
	fV = *(*int64)(unsafe.Add(a, uint64(o)))
	if fV != bm {
		o = fV
		goto bT
	}
	iU = *(*int64)(unsafe.Add(a, uint64(K)))
	al = iU
M:
	bn = 8
	ed = K + bn
	if !guarded && uint64(ed)|(m.MemSize.Load()-uint64(ed+8)) >= 1<<48 {
		panic(oob{})
	}
	bo = *(*int64)(unsafe.Add(a, uint64(ed)))
	if guarded && uint64(al+bn) >= m.MaxMem || !guarded && uint64(al+bn)|(m.MemSize.Load()-uint64(al+bn+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(al+bn))) = bo
	if guarded && uint64(bo) >= m.MaxMem || !guarded && uint64(bo)|(m.MemSize.Load()-uint64(bo+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bo))) = al
	*(*int64)(unsafe.Add(a, uint64(ed))) = 290
	m.StepsLeft = b - 1
	Fn1759(m, K+32, 6834)
	a = m.M
	b = m.StepsLeft
	if ec != bl {
		K = ec
		goto bS
	}
	goto bQ
bU:
	if !guarded && uint64(o+60)|(m.MemSize.Load()-uint64(o+60+4)) >= 1<<48 {
		panic(oob{})
	}
	kC = *(*int32)(unsafe.Add(a, uint64(o+60)))
	if kC == 5 {
		h8 = h6
		goto bV
	}
	m.StepsLeft = b - 1
	Fn13200(m, l0, 2, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn13200(m, l0, 10, o)
	a = m.M
	b = m.StepsLeft
	goto bW
bR:
	if c == 0 {
		goto a
	}
	fW = c + 48
	br = *(*int64)(unsafe.Add(a, uint64(fW)))
	fX = c + 56
	bs = *(*int64)(unsafe.Add(a, uint64(fX)))
	if guarded && uint64(br+8) >= m.MaxMem || !guarded && uint64(br+8)|(m.MemSize.Load()-uint64(br+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(br+8))) = bs
	if guarded && uint64(bs) >= m.MaxMem || !guarded && uint64(bs)|(m.MemSize.Load()-uint64(bs+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bs))) = br
	*(*int64)(unsafe.Add(a, uint64(fX))) = 290
	*(*int64)(unsafe.Add(a, uint64(fW))) = 256
	goto a
bC:
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	bt = *(*int64)(unsafe.Add(a, uint64(c)))
	bu = *(*int64)(unsafe.Add(a, uint64(f)))
	if guarded && uint64(bt+8) >= m.MaxMem || !guarded && uint64(bt+8)|(m.MemSize.Load()-uint64(bt+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bt+8))) = bu
	if guarded && uint64(bu) >= m.MaxMem || !guarded && uint64(bu)|(m.MemSize.Load()-uint64(bu+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bu))) = bt
	*(*int64)(unsafe.Add(a, uint64(f))) = 290
	*(*int64)(unsafe.Add(a, uint64(c))) = 256
	kF = *(*int32)(unsafe.Add(a, uint64(i)))
	switch kF - 3 {
	case 0, 6:
	default:
		goto a
	}
	if c == 0 {
		goto a
	}
	fY = c + 48
	bv = *(*int64)(unsafe.Add(a, uint64(fY)))
	fZ = c + 56
	bw = *(*int64)(unsafe.Add(a, uint64(fZ)))
	if guarded && uint64(bv+8) >= m.MaxMem || !guarded && uint64(bv+8)|(m.MemSize.Load()-uint64(bv+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bv+8))) = bw
	if guarded && uint64(bw) >= m.MaxMem || !guarded && uint64(bw)|(m.MemSize.Load()-uint64(bw+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bw))) = bv
	*(*int64)(unsafe.Add(a, uint64(fZ))) = 290
	*(*int64)(unsafe.Add(a, uint64(fY))) = 256
	goto a
by:
	bz = c + 104
	if !guarded && uint64(bz)|(m.MemSize.Load()-uint64(bz+8)) >= 1<<48 {
		panic(oob{})
	}
	f1 = *(*int64)(unsafe.Add(a, uint64(bz)))
	if f1 == bz {
		goto J
	}
	u = f1
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+8)) >= 1<<48 {
		panic(oob{})
	}
	f2 = *(*int64)(unsafe.Add(a, uint64(u)))
	if !guarded && uint64(u+16)|(m.MemSize.Load()-uint64(u+16+8)) >= 1<<48 {
		panic(oob{})
	}
	i0 = *(*int64)(unsafe.Add(a, uint64(u+16)))
	bA = i0 + 65
	if guarded && uint64(bA) >= m.MaxMem || !guarded && uint64(bA)|(m.MemSize.Load()-uint64(bA+1)) >= 1<<48 {
		panic(oob{})
	}
	kJ = int32(*(*uint8)(unsafe.Add(a, uint64(bA))))
	kK = kJ & 254
	*(*uint8)(unsafe.Add(a, uint64(bA))) = uint8(kK)
	bB = *(*int64)(unsafe.Add(a, uint64(u)))
	bC = 8
	f3 = u + bC
	bD = *(*int64)(unsafe.Add(a, uint64(f3)))
	if guarded && uint64(bB+bC) >= m.MaxMem || !guarded && uint64(bB+bC)|(m.MemSize.Load()-uint64(bB+bC+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bB+bC))) = bD
	if guarded && uint64(bD) >= m.MaxMem || !guarded && uint64(bD)|(m.MemSize.Load()-uint64(bD+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bD))) = bB
	*(*int64)(unsafe.Add(a, uint64(f3))) = 290
	*(*int64)(unsafe.Add(a, uint64(u))) = 256
	m.StepsLeft = b - 1
	Fn3483(m, u)
	a = m.M
	b = m.StepsLeft
	if bz != f2 {
		u = f2
		goto bX
	}
	goto J
bz:
	*(*int32)(unsafe.Add(a, uint64(bE))) = ia + 1
	goto I
bA:
	if c == 0 {
		goto a
	}
	f5 = c + 48
	bI = *(*int64)(unsafe.Add(a, uint64(f5)))
	f6 = c + 56
	bJ = *(*int64)(unsafe.Add(a, uint64(f6)))
	if guarded && uint64(bI+8) >= m.MaxMem || !guarded && uint64(bI+8)|(m.MemSize.Load()-uint64(bI+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bI+8))) = bJ
	if guarded && uint64(bJ) >= m.MaxMem || !guarded && uint64(bJ)|(m.MemSize.Load()-uint64(bJ+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bJ))) = bI
	*(*int64)(unsafe.Add(a, uint64(f6))) = 290
	*(*int64)(unsafe.Add(a, uint64(f5))) = 256
	goto a
bs:
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	bK = *(*int64)(unsafe.Add(a, uint64(c)))
	bL = *(*int64)(unsafe.Add(a, uint64(f)))
	if guarded && uint64(bK+8) >= m.MaxMem || !guarded && uint64(bK+8)|(m.MemSize.Load()-uint64(bK+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bK+8))) = bL
	if guarded && uint64(bL) >= m.MaxMem || !guarded && uint64(bL)|(m.MemSize.Load()-uint64(bL+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bL))) = bK
	*(*int64)(unsafe.Add(a, uint64(f))) = 290
	*(*int64)(unsafe.Add(a, uint64(c))) = 256
	kS = *(*int32)(unsafe.Add(a, uint64(i)))
	switch kS - 3 {
	case 0, 6:
	default:
		goto a
	}
	if c == 0 {
		goto a
	}
	f7 = c + 48
	bM = *(*int64)(unsafe.Add(a, uint64(f7)))
	f8 = c + 56
	bN = *(*int64)(unsafe.Add(a, uint64(f8)))
	if guarded && uint64(bM+8) >= m.MaxMem || !guarded && uint64(bM+8)|(m.MemSize.Load()-uint64(bM+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bM+8))) = bN
	if guarded && uint64(bN) >= m.MaxMem || !guarded && uint64(bN)|(m.MemSize.Load()-uint64(bN+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bN))) = bM
	*(*int64)(unsafe.Add(a, uint64(f8))) = 290
	*(*int64)(unsafe.Add(a, uint64(f7))) = 256
	goto a
bu:
	m.StepsLeft = b - 1
	m.T0[gg].(func(*base.Module, int64, int64, int32))(m, d, X, 2)
	a = m.M
	b = m.StepsLeft
	i3 = *(*int64)(unsafe.Add(a, uint64(bT)))
	i4 = *(*int64)(unsafe.Add(a, uint64(X)))
	fl = i3
	bU = i4
	goto bv
bw:
	bV = fm + 264
	if guarded && uint64(bV) >= m.MaxMem || !guarded && uint64(bV)|(m.MemSize.Load()-uint64(bV+8)) >= 1<<48 {
		panic(oob{})
	}
	aF = *(*int64)(unsafe.Add(a, uint64(bV)))
	if guarded && uint64(aF+24) >= m.MaxMem || !guarded && uint64(aF+24)|(m.MemSize.Load()-uint64(aF+24+4)) >= 1<<48 {
		panic(oob{})
	}
	kW = *(*int32)(unsafe.Add(a, uint64(aF+24)))
	if kW != 0 {
		goto bY
	}
	gi = aF
bZ:
	m.StepsLeft = b - 1
	Fn3483(m, gi)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3483(m, fm)
	a = m.M
	b = m.StepsLeft
	goto bx
bY:
	Y = aF + 32
	id = ic
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(Y) >= m.MaxMem || !guarded && uint64(Y)|(m.MemSize.Load()-uint64(Y+4)) >= 1<<48 {
		panic(oob{})
	}
	kX = *(*int32)(unsafe.Add(a, uint64(Y)))
	if kX&-2 != 4 {
		goto j
	}
	if !guarded && uint64(Y+48)|(m.MemSize.Load()-uint64(Y+48+8)) >= 1<<48 {
		panic(oob{})
	}
	bW = *(*int64)(unsafe.Add(a, uint64(Y+48)))
	if bW == 0 {
		goto j
	}
	ie = m.G2
	m.G2 = ic
	eh = m.G1
	if guarded && uint64(eh+12) >= m.MaxMem || !guarded && uint64(eh+12)|(m.MemSize.Load()-uint64(eh+12+4)) >= 1<<48 {
		panic(oob{})
	}
	ei = int64(*(*uint32)(unsafe.Add(a, uint64(eh+12))))
	if guarded && uint64(ei<<3+12018992) >= m.MaxMem || !guarded && uint64(ei<<3+12018992)|(m.MemSize.Load()-uint64(ei<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	i6 = *(*int64)(unsafe.Add(a, uint64(ei<<3+12018992)))
	if guarded && uint64(bW+1224) >= m.MaxMem || !guarded && uint64(bW+1224)|(m.MemSize.Load()-uint64(bW+1224+8)) >= 1<<48 {
		panic(oob{})
	}
	i7 = *(*int64)(unsafe.Add(a, uint64(bW+1224)))
	bX = i6 + i7
	if guarded && uint64(bX) >= m.MaxMem || !guarded && uint64(bX)|(m.MemSize.Load()-uint64(bX+4)) >= 1<<48 {
		panic(oob{})
	}
	kY = *(*int32)(unsafe.Add(a, uint64(bX)))
	ig = 1
	*(*int32)(unsafe.Add(a, uint64(bX))) = kY - ig
	if ie != ig {
		goto N
	}
	ej = m.G3
	if guarded && uint64(ej) >= m.MaxMem || !guarded && uint64(ej)|(m.MemSize.Load()-uint64(ej+4)) >= 1<<48 {
		panic(oob{})
	}
	kZ = *(*int32)(unsafe.Add(a, uint64(ej)))
	if kZ == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
j:
	aG = *(*int64)(unsafe.Add(a, uint64(bV)))
	fC = id + 1
	if guarded && uint64(aG+24) >= m.MaxMem || !guarded && uint64(aG+24)|(m.MemSize.Load()-uint64(aG+24+4)) >= 1<<48 {
		panic(oob{})
	}
	k0 = *(*int32)(unsafe.Add(a, uint64(aG+24)))
	if uint32(fC) < uint32(k0) {
		Y = aG + base.I64_extend_i32_s(fC)<<7 + 32
		id = fC
		goto b0
	}
	gi = aG
	goto bZ
N:
	m.G2 = ie
	goto j
bl:
	*(*int32)(unsafe.Add(a, uint64(bY))) = ih + 1
	goto E
bn:
	m.StepsLeft = b - 1
	m.T0[gr].(func(*base.Module, int64, int64))(m, d, Z)
	a = m.M
	b = m.StepsLeft
	ja = *(*int64)(unsafe.Add(a, uint64(b0)))
	jb = *(*int64)(unsafe.Add(a, uint64(Z)))
	fn = ja
	b1 = jb
	goto bo
bp:
	if guarded && uint64(c - -64) >= m.MaxMem || !guarded && uint64(c - -64)|(m.MemSize.Load()-uint64(c - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	fo = *(*int64)(unsafe.Add(a, uint64(c - -64)))
	ii = 0
	if fo != 0 {
		goto b1
	}
b2:
	goto bq
b1:
	b2 = fo + 264
	if guarded && uint64(b2) >= m.MaxMem || !guarded && uint64(b2)|(m.MemSize.Load()-uint64(b2+8)) >= 1<<48 {
		panic(oob{})
	}
	aJ = *(*int64)(unsafe.Add(a, uint64(b2)))
	if guarded && uint64(aJ+24) >= m.MaxMem || !guarded && uint64(aJ+24)|(m.MemSize.Load()-uint64(aJ+24+4)) >= 1<<48 {
		panic(oob{})
	}
	k5 = *(*int32)(unsafe.Add(a, uint64(aJ+24)))
	if k5 != 0 {
		goto b3
	}
	gt = aJ
b4:
	m.StepsLeft = b - 1
	Fn3483(m, gt)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3483(m, fo)
	a = m.M
	b = m.StepsLeft
	goto b2
b3:
	aa = aJ + 32
	ij = ii
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(aa) >= m.MaxMem || !guarded && uint64(aa)|(m.MemSize.Load()-uint64(aa+4)) >= 1<<48 {
		panic(oob{})
	}
	k6 = *(*int32)(unsafe.Add(a, uint64(aa)))
	if k6&-2 != 4 {
		goto k
	}
	if !guarded && uint64(aa+48)|(m.MemSize.Load()-uint64(aa+48+8)) >= 1<<48 {
		panic(oob{})
	}
	b3 = *(*int64)(unsafe.Add(a, uint64(aa+48)))
	if b3 == 0 {
		goto k
	}
	ik = m.G2
	m.G2 = ii
	en = m.G1
	if guarded && uint64(en+12) >= m.MaxMem || !guarded && uint64(en+12)|(m.MemSize.Load()-uint64(en+12+4)) >= 1<<48 {
		panic(oob{})
	}
	eo = int64(*(*uint32)(unsafe.Add(a, uint64(en+12))))
	if guarded && uint64(eo<<3+12018992) >= m.MaxMem || !guarded && uint64(eo<<3+12018992)|(m.MemSize.Load()-uint64(eo<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	jd = *(*int64)(unsafe.Add(a, uint64(eo<<3+12018992)))
	if guarded && uint64(b3+1224) >= m.MaxMem || !guarded && uint64(b3+1224)|(m.MemSize.Load()-uint64(b3+1224+8)) >= 1<<48 {
		panic(oob{})
	}
	je = *(*int64)(unsafe.Add(a, uint64(b3+1224)))
	b4 = jd + je
	if guarded && uint64(b4) >= m.MaxMem || !guarded && uint64(b4)|(m.MemSize.Load()-uint64(b4+4)) >= 1<<48 {
		panic(oob{})
	}
	k7 = *(*int32)(unsafe.Add(a, uint64(b4)))
	il = 1
	*(*int32)(unsafe.Add(a, uint64(b4))) = k7 - il
	if ik != il {
		goto O
	}
	ep = m.G3
	if guarded && uint64(ep) >= m.MaxMem || !guarded && uint64(ep)|(m.MemSize.Load()-uint64(ep+4)) >= 1<<48 {
		panic(oob{})
	}
	k8 = *(*int32)(unsafe.Add(a, uint64(ep)))
	if k8 == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
k:
	aK = *(*int64)(unsafe.Add(a, uint64(b2)))
	fD = ij + 1
	if guarded && uint64(aK+24) >= m.MaxMem || !guarded && uint64(aK+24)|(m.MemSize.Load()-uint64(aK+24+4)) >= 1<<48 {
		panic(oob{})
	}
	k9 = *(*int32)(unsafe.Add(a, uint64(aK+24)))
	if uint32(fD) < uint32(k9) {
		aa = aK + base.I64_extend_i32_s(fD)<<7 + 32
		ij = fD
		goto b5
	}
	gt = aK
	goto b4
O:
	m.G2 = ik
	goto k
br:
	if c == 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint64(ek)))
	b8 = *(*int64)(unsafe.Add(a, uint64(aH)))
	if guarded && uint64(b7+8) >= m.MaxMem || !guarded && uint64(b7+8)|(m.MemSize.Load()-uint64(b7+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b7+8))) = b8
	if guarded && uint64(b8) >= m.MaxMem || !guarded && uint64(b8)|(m.MemSize.Load()-uint64(b8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b8))) = b7
	*(*int64)(unsafe.Add(a, uint64(aH))) = 290
	*(*int64)(unsafe.Add(a, uint64(ek))) = 256
	goto a
bj:
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	cc = *(*int64)(unsafe.Add(a, uint64(c)))
	cd = *(*int64)(unsafe.Add(a, uint64(f)))
	if guarded && uint64(cc+8) >= m.MaxMem || !guarded && uint64(cc+8)|(m.MemSize.Load()-uint64(cc+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cc+8))) = cd
	if guarded && uint64(cd) >= m.MaxMem || !guarded && uint64(cd)|(m.MemSize.Load()-uint64(cd+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cd))) = cc
	*(*int64)(unsafe.Add(a, uint64(f))) = 290
	*(*int64)(unsafe.Add(a, uint64(c))) = 256
	lc = *(*int32)(unsafe.Add(a, uint64(i)))
	switch lc - 3 {
	case 0, 6:
	default:
		goto a
	}
	if c == 0 {
		goto a
	}
	gu = c + 48
	ce = *(*int64)(unsafe.Add(a, uint64(gu)))
	gv = c + 56
	cf = *(*int64)(unsafe.Add(a, uint64(gv)))
	if guarded && uint64(ce+8) >= m.MaxMem || !guarded && uint64(ce+8)|(m.MemSize.Load()-uint64(ce+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ce+8))) = cf
	if guarded && uint64(cf) >= m.MaxMem || !guarded && uint64(cf)|(m.MemSize.Load()-uint64(cf+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cf))) = ce
	*(*int64)(unsafe.Add(a, uint64(gv))) = 290
	*(*int64)(unsafe.Add(a, uint64(gu))) = 256
	goto a
bk:
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	ch = *(*int64)(unsafe.Add(a, uint64(c)))
	ci = *(*int64)(unsafe.Add(a, uint64(f)))
	if guarded && uint64(ch+8) >= m.MaxMem || !guarded && uint64(ch+8)|(m.MemSize.Load()-uint64(ch+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ch+8))) = ci
	if guarded && uint64(ci) >= m.MaxMem || !guarded && uint64(ci)|(m.MemSize.Load()-uint64(ci+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ci))) = ch
	*(*int64)(unsafe.Add(a, uint64(f))) = 290
	*(*int64)(unsafe.Add(a, uint64(c))) = 256
	lg = *(*int32)(unsafe.Add(a, uint64(i)))
	switch lg - 3 {
	case 0, 6:
	default:
		goto a
	}
	if c == 0 {
		goto a
	}
	gx = c + 48
	cj = *(*int64)(unsafe.Add(a, uint64(gx)))
	gy = c + 56
	ck = *(*int64)(unsafe.Add(a, uint64(gy)))
	if guarded && uint64(cj+8) >= m.MaxMem || !guarded && uint64(cj+8)|(m.MemSize.Load()-uint64(cj+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cj+8))) = ck
	if guarded && uint64(ck) >= m.MaxMem || !guarded && uint64(ck)|(m.MemSize.Load()-uint64(ck+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ck))) = cj
	*(*int64)(unsafe.Add(a, uint64(gy))) = 290
	*(*int64)(unsafe.Add(a, uint64(gx))) = 256
	goto a
bf:
	*(*int32)(unsafe.Add(a, uint64(cq))) = in + 1
	goto C
bg:
	m.StepsLeft = b - 1
	Fn13432(m, d, ct)
	a = m.M
	b = m.StepsLeft
	goto bh
bi:
	if c == 0 {
		goto a
	}
	gB = c + 48
	cw = *(*int64)(unsafe.Add(a, uint64(gB)))
	gC = c + 56
	cx = *(*int64)(unsafe.Add(a, uint64(gC)))
	if guarded && uint64(cw+8) >= m.MaxMem || !guarded && uint64(cw+8)|(m.MemSize.Load()-uint64(cw+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cw+8))) = cx
	if guarded && uint64(cx) >= m.MaxMem || !guarded && uint64(cx)|(m.MemSize.Load()-uint64(cx+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cx))) = cw
	*(*int64)(unsafe.Add(a, uint64(gC))) = 290
	*(*int64)(unsafe.Add(a, uint64(gB))) = 256
	goto a
bb:
	fp = c + 48
	gD = *(*int64)(unsafe.Add(a, uint64(fp)))
	am = gD + 144
	if guarded && uint64(am) >= m.MaxMem || !guarded && uint64(am)|(m.MemSize.Load()-uint64(am+8)) >= 1<<48 {
		panic(oob{})
	}
	cy = *(*int64)(unsafe.Add(a, uint64(am)))
	ab = 8
	eu = gD + 152
	if !guarded && uint64(eu)|(m.MemSize.Load()-uint64(eu+8)) >= 1<<48 {
		panic(oob{})
	}
	cz = *(*int64)(unsafe.Add(a, uint64(eu)))
	if guarded && uint64(cy+ab) >= m.MaxMem || !guarded && uint64(cy+ab)|(m.MemSize.Load()-uint64(cy+ab+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cy+ab))) = cz
	if guarded && uint64(cz) >= m.MaxMem || !guarded && uint64(cz)|(m.MemSize.Load()-uint64(cz+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cz))) = cy
	*(*int64)(unsafe.Add(a, uint64(am))) = am
	*(*int64)(unsafe.Add(a, uint64(eu))) = am
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	cA = *(*int64)(unsafe.Add(a, uint64(c)))
	cB = *(*int64)(unsafe.Add(a, uint64(f)))
	if guarded && uint64(cA+ab) >= m.MaxMem || !guarded && uint64(cA+ab)|(m.MemSize.Load()-uint64(cA+ab+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cA+ab))) = cB
	if guarded && uint64(cB) >= m.MaxMem || !guarded && uint64(cB)|(m.MemSize.Load()-uint64(cB+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cB))) = cA
	*(*int64)(unsafe.Add(a, uint64(f))) = 290
	*(*int64)(unsafe.Add(a, uint64(c))) = 256
	lr = *(*int32)(unsafe.Add(a, uint64(i)))
	switch lr - 3 {
	case 0, 6:
	default:
		goto a
	}
	if c == 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint64(fp)))
	if !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+8)) >= 1<<48 {
		panic(oob{})
	}
	cD = *(*int64)(unsafe.Add(a, uint64(L)))
	if guarded && uint64(cC+8) >= m.MaxMem || !guarded && uint64(cC+8)|(m.MemSize.Load()-uint64(cC+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cC+8))) = cD
	if guarded && uint64(cD) >= m.MaxMem || !guarded && uint64(cD)|(m.MemSize.Load()-uint64(cD+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cD))) = cC
	*(*int64)(unsafe.Add(a, uint64(L))) = 290
	*(*int64)(unsafe.Add(a, uint64(fp))) = 256
	goto a
bc:
	io = 0
	fE = io
	ip = io
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = c - -64 + base.I64_extend_i32_s(fE)<<4
	cE = H + 8
	if guarded && uint64(cE) >= m.MaxMem || !guarded && uint64(cE)|(m.MemSize.Load()-uint64(cE+8)) >= 1<<48 {
		panic(oob{})
	}
	gE = *(*int64)(unsafe.Add(a, uint64(cE)))
	if gE != 0 {
		goto b7
	}
	gG = c + 48
	aL = *(*int64)(unsafe.Add(a, uint64(gG)))
	if guarded && uint64(aL+192) >= m.MaxMem || !guarded && uint64(aL+192)|(m.MemSize.Load()-uint64(aL+192+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, uint64(aL+192)))
	if guarded && uint64(v+164) >= m.MaxMem || !guarded && uint64(v+164)|(m.MemSize.Load()-uint64(v+164+4)) >= 1<<48 {
		panic(oob{})
	}
	gH = int64(*(*uint32)(unsafe.Add(a, uint64(v+164))))
	if guarded && uint64(H) >= m.MaxMem || !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+8)) >= 1<<48 {
		panic(oob{})
	}
	ew = *(*int64)(unsafe.Add(a, uint64(H)))
	if guarded && uint64(v+160) >= m.MaxMem || !guarded && uint64(v+160)|(m.MemSize.Load()-uint64(v+160+1)) >= 1<<48 {
		panic(oob{})
	}
	lt = int32(*(*uint8)(unsafe.Add(a, uint64(v+160))))
	if lt == 1 {
		goto b8
	}
b9:
	jh = *(*int64)(unsafe.Add(a, uint64(d)))
	O = ew + gH
	if O == 0 {
		goto l
	}
	if guarded && uint64(O+4) >= m.MaxMem || !guarded && uint64(O+4)|(m.MemSize.Load()-uint64(O+4+1)) >= 1<<48 {
		panic(oob{})
	}
	cG = int64(*(*uint8)(unsafe.Add(a, uint64(O+4))))
	if cG == 0 {
		goto l
	}
	if guarded && uint64(O+cG) >= m.MaxMem || !guarded && uint64(O+cG)|(m.MemSize.Load()-uint64(O+cG+1)) >= 1<<48 {
		panic(oob{})
	}
	lv = int32(*(*uint8)(unsafe.Add(a, uint64(O+cG))))
	if lv&2 == 0 {
		goto l
	}
	ex = aL + 224
	if !guarded && uint64(ex)|(m.MemSize.Load()-uint64(ex+8)) >= 1<<48 {
		panic(oob{})
	}
	ji = *(*int64)(unsafe.Add(a, uint64(ex)))
	q = ji
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == ex {
		goto d
	}
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+8)) >= 1<<48 {
		panic(oob{})
	}
	aM = *(*int64)(unsafe.Add(a, uint64(q)))
	if !guarded && uint64(q+32)|(m.MemSize.Load()-uint64(q+32+8)) >= 1<<48 {
		panic(oob{})
	}
	jj = *(*int64)(unsafe.Add(a, uint64(q+32)))
	if jj != ew {
		q = aM
		goto ca
	}
	cH = 8
	gI = q + cH
	cI = *(*int64)(unsafe.Add(a, uint64(gI)))
	if guarded && uint64(aM+cH) >= m.MaxMem || !guarded && uint64(aM+cH)|(m.MemSize.Load()-uint64(aM+cH+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aM+cH))) = cI
	if guarded && uint64(cI) >= m.MaxMem || !guarded && uint64(cI)|(m.MemSize.Load()-uint64(cI+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cI))) = aM
	*(*int64)(unsafe.Add(a, uint64(gI))) = 290
	if q == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3108(m, q+16, q)
	a = m.M
	b = m.StepsLeft
d:
	jl = *(*int64)(unsafe.Add(a, uint64(H)))
	ac = *(*int64)(unsafe.Add(a, uint64(gG)))
	if guarded && uint64(ac+192) >= m.MaxMem || !guarded && uint64(ac+192)|(m.MemSize.Load()-uint64(ac+192+8)) >= 1<<48 {
		panic(oob{})
	}
	ey = *(*int64)(unsafe.Add(a, uint64(ac+192)))
	if guarded && uint64(ey+164) >= m.MaxMem || !guarded && uint64(ey+164)|(m.MemSize.Load()-uint64(ey+164+4)) >= 1<<48 {
		panic(oob{})
	}
	jm = int64(*(*uint32)(unsafe.Add(a, uint64(ey+164))))
	P = jl + jm
	if P == 0 {
		goto P
	}
	if guarded && uint64(P+4) >= m.MaxMem || !guarded && uint64(P+4)|(m.MemSize.Load()-uint64(P+4+1)) >= 1<<48 {
		panic(oob{})
	}
	cJ = int64(*(*uint8)(unsafe.Add(a, uint64(P+4))))
	if cJ == 0 {
		goto P
	}
	if guarded && uint64(P+cJ) >= m.MaxMem || !guarded && uint64(P+cJ)|(m.MemSize.Load()-uint64(P+cJ+1)) >= 1<<48 {
		panic(oob{})
	}
	lw = int32(*(*uint8)(unsafe.Add(a, uint64(P+cJ))))
	if lw&2 != 0 {
		fg = 1
		goto Q
	}
P:
	iq = 1
	if guarded && uint64(ac+112) >= m.MaxMem || !guarded && uint64(ac+112)|(m.MemSize.Load()-uint64(ac+112+4)) >= 1<<48 {
		panic(oob{})
	}
	lx = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(ac+112))), base.Ui32(iq)))
	fg = iq
Q:
	ir = fE + 1
	ly = *(*int32)(unsafe.Add(a, uint64(ev)))
	if uint32(ir) < uint32(ly) {
		fE = ir
		ip = fg
		goto b6
	}
	if fg&1 != 0 {
		goto b
	}
	goto bd
b7:
	m.StepsLeft = b - 1
	Fn3483(m, gE)
	a = m.M
	b = m.StepsLeft
	gF = 0
	if guarded && uint64(H) >= m.MaxMem || !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(H))) = gF
	*(*int64)(unsafe.Add(a, uint64(cE))) = gF
	fg = ip
	goto Q
b8:
	N = ew + gH
	if N == 0 {
		goto d
	}
	if guarded && uint64(N+4) >= m.MaxMem || !guarded && uint64(N+4)|(m.MemSize.Load()-uint64(N+4+1)) >= 1<<48 {
		panic(oob{})
	}
	cF = int64(*(*uint8)(unsafe.Add(a, uint64(N+4))))
	if cF == 0 {
		goto d
	}
	if guarded && uint64(N+cF) >= m.MaxMem || !guarded && uint64(N+cF)|(m.MemSize.Load()-uint64(N+cF+1)) >= 1<<48 {
		panic(oob{})
	}
	lu = int32(*(*uint8)(unsafe.Add(a, uint64(N+cF))))
	if lu&2 == 0 {
		goto d
	}
	goto b9
l:
	if guarded && uint64(v+56) >= m.MaxMem || !guarded && uint64(v+56)|(m.MemSize.Load()-uint64(v+56+8)) >= 1<<48 {
		panic(oob{})
	}
	jk = *(*int64)(unsafe.Add(a, uint64(v+56)))
	m.StepsLeft = b - 1
	m.T0[jk].(func(*base.Module, int64, int64, int64))(m, jh, aL, ew)
	a = m.M
	b = m.StepsLeft
	goto d
be:
	if c == 0 {
		goto a
	}
	gJ = c + 48
	cM = *(*int64)(unsafe.Add(a, uint64(gJ)))
	cN = *(*int64)(unsafe.Add(a, uint64(L)))
	if guarded && uint64(cM+8) >= m.MaxMem || !guarded && uint64(cM+8)|(m.MemSize.Load()-uint64(cM+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cM+8))) = cN
	if guarded && uint64(cN) >= m.MaxMem || !guarded && uint64(cN)|(m.MemSize.Load()-uint64(cN+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cN))) = cM
	*(*int64)(unsafe.Add(a, uint64(L))) = 290
	*(*int64)(unsafe.Add(a, uint64(gJ))) = 256
	goto a
a8:
	fF = 0
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = c - -64 + base.I64_extend_i32_s(fF)<<4
	if guarded && uint64(aN) >= m.MaxMem || !guarded && uint64(aN)|(m.MemSize.Load()-uint64(aN+8)) >= 1<<48 {
		panic(oob{})
	}
	cO = *(*int64)(unsafe.Add(a, uint64(aN)))
	fq = c + 48
	Q = *(*int64)(unsafe.Add(a, uint64(fq)))
	if guarded && uint64(Q+192) >= m.MaxMem || !guarded && uint64(Q+192)|(m.MemSize.Load()-uint64(Q+192+8)) >= 1<<48 {
		panic(oob{})
	}
	eA = *(*int64)(unsafe.Add(a, uint64(Q+192)))
	if guarded && uint64(eA+164) >= m.MaxMem || !guarded && uint64(eA+164)|(m.MemSize.Load()-uint64(eA+164+4)) >= 1<<48 {
		panic(oob{})
	}
	eB = int64(*(*uint32)(unsafe.Add(a, uint64(eA+164))))
	if guarded && uint64(cO+eB) >= m.MaxMem || !guarded && uint64(cO+eB)|(m.MemSize.Load()-uint64(cO+eB+1)) >= 1<<48 {
		panic(oob{})
	}
	lB = int32(*(*uint8)(unsafe.Add(a, uint64(cO+eB))))
	eC = *(*int64)(unsafe.Add(a, uint64(d)))
	if guarded && uint64(eC+2268) >= m.MaxMem || !guarded && uint64(eC+2268)|(m.MemSize.Load()-uint64(eC+2268+1)) >= 1<<48 {
		panic(oob{})
	}
	lC = int32(*(*uint8)(unsafe.Add(a, uint64(eC+2268))))
	is = 0
	if int32(uint32(lB)>>(uint(base.B2i32(lC == is))%32))&1 == is {
		goto R
	}
	eD = *(*int64)(unsafe.Add(a, uint64(Q+192)))
	if guarded && uint64(eD+164) >= m.MaxMem || !guarded && uint64(eD+164)|(m.MemSize.Load()-uint64(eD+164+4)) >= 1<<48 {
		panic(oob{})
	}
	jn = int64(*(*uint32)(unsafe.Add(a, uint64(eD+164))))
	r = cO + jn
	if r == 0 {
		goto f
	}
	if guarded && uint64(r+3) >= m.MaxMem || !guarded && uint64(r+3)|(m.MemSize.Load()-uint64(r+3+1)) >= 1<<48 {
		panic(oob{})
	}
	gK = int64(*(*uint8)(unsafe.Add(a, uint64(r+3))))
	if gK == 0 {
		goto e
	}
	if guarded && uint64(Q+76) >= m.MaxMem || !guarded && uint64(Q+76)|(m.MemSize.Load()-uint64(Q+76+4)) >= 1<<48 {
		panic(oob{})
	}
	lD = *(*int32)(unsafe.Add(a, uint64(Q+76)))
	if lD != -256 {
		goto e
	}
	an = r + gK
	if guarded && uint64(an) >= m.MaxMem || !guarded && uint64(an)|(m.MemSize.Load()-uint64(an+4)) >= 1<<48 {
		panic(oob{})
	}
	lE = *(*int32)(unsafe.Add(a, uint64(an)))
	if lE&-2 != -4 {
		goto e
	}
	if !guarded && uint64(an+8)|(m.MemSize.Load()-uint64(an+8+8)) >= 1<<48 {
		panic(oob{})
	}
	jo = *(*int64)(unsafe.Add(a, uint64(an+8)))
	cP = jo + 80
	if guarded && uint64(cP) >= m.MaxMem || !guarded && uint64(cP)|(m.MemSize.Load()-uint64(cP+4)) >= 1<<48 {
		panic(oob{})
	}
	it = *(*int32)(unsafe.Add(a, uint64(cP)))
	if it != -1 {
		goto cc
	}
	lF = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if lF != 0 {
		goto e
	}
	lG = 1
	*(*uint8)(unsafe.Add(a, _consts[86])) = uint8(lG)
	gL = 0
	m.StepsLeft = b - 1
	Fn427(m, 920256, 1281, gL, gL)
	a = m.M
	b = m.StepsLeft
e:
	if !guarded && uint64(r+8)|(m.MemSize.Load()-uint64(r+8+1)) >= 1<<48 {
		panic(oob{})
	}
	cQ = int64(*(*uint8)(unsafe.Add(a, uint64(r+8))))
	if cQ == 0 {
		goto f
	}
	if guarded && uint64(cQ+r) >= m.MaxMem || !guarded && uint64(cQ+r)|(m.MemSize.Load()-uint64(cQ+r+8)) >= 1<<48 {
		panic(oob{})
	}
	jp = *(*int64)(unsafe.Add(a, uint64(cQ+r)))
	cR = jp + 52
	if guarded && uint64(cR) >= m.MaxMem || !guarded && uint64(cR)|(m.MemSize.Load()-uint64(cR+4)) >= 1<<48 {
		panic(oob{})
	}
	iu = *(*int32)(unsafe.Add(a, uint64(cR)))
	if iu != -1 {
		goto cd
	}
	lH = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if lH != 0 {
		goto f
	}
	lI = 1
	*(*uint8)(unsafe.Add(a, _consts[86])) = uint8(lI)
	gM = 0
	m.StepsLeft = b - 1
	Fn427(m, 920256, 1281, gM, gM)
	a = m.M
	b = m.StepsLeft
f:
	cS = *(*int64)(unsafe.Add(a, uint64(d)))
	gN = *(*int64)(unsafe.Add(a, uint64(aN)))
	cT = *(*int64)(unsafe.Add(a, uint64(fq)))
	if guarded && uint64(cT+192) >= m.MaxMem || !guarded && uint64(cT+192)|(m.MemSize.Load()-uint64(cT+192+8)) >= 1<<48 {
		panic(oob{})
	}
	ad = *(*int64)(unsafe.Add(a, uint64(cT+192)))
	if guarded && uint64(ad+164) >= m.MaxMem || !guarded && uint64(ad+164)|(m.MemSize.Load()-uint64(ad+164+4)) >= 1<<48 {
		panic(oob{})
	}
	jq = int64(*(*uint32)(unsafe.Add(a, uint64(ad+164))))
	p = gN + jq
	if p == 0 {
		goto m
	}
	if guarded && uint64(p+4) >= m.MaxMem || !guarded && uint64(p+4)|(m.MemSize.Load()-uint64(p+4+1)) >= 1<<48 {
		panic(oob{})
	}
	cU = int64(*(*uint8)(unsafe.Add(a, uint64(p+4))))
	if cU == 0 {
		goto m
	}
	if guarded && uint64(p+cU) >= m.MaxMem || !guarded && uint64(p+cU)|(m.MemSize.Load()-uint64(p+cU+1)) >= 1<<48 {
		panic(oob{})
	}
	lJ = int32(*(*uint8)(unsafe.Add(a, uint64(p+cU))))
	if lJ&2 == 0 {
		goto m
	}
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+1)) >= 1<<48 {
		panic(oob{})
	}
	lK = int32(*(*uint8)(unsafe.Add(a, uint64(p))))
	if guarded && uint64(cS+2268) >= m.MaxMem || !guarded && uint64(cS+2268)|(m.MemSize.Load()-uint64(cS+2268+1)) >= 1<<48 {
		panic(oob{})
	}
	lL = int32(*(*uint8)(unsafe.Add(a, uint64(cS+2268))))
	lM = lK & base.I32_rotl(int32(-2), base.B2i32(lL == 0))
	*(*uint8)(unsafe.Add(a, uint64(p))) = uint8(lM)
R:
	js = *(*int64)(unsafe.Add(a, uint64(aN)))
	cV = *(*int64)(unsafe.Add(a, uint64(fq)))
	if guarded && uint64(cV+192) >= m.MaxMem || !guarded && uint64(cV+192)|(m.MemSize.Load()-uint64(cV+192+8)) >= 1<<48 {
		panic(oob{})
	}
	eE = *(*int64)(unsafe.Add(a, uint64(cV+192)))
	if guarded && uint64(eE+164) >= m.MaxMem || !guarded && uint64(eE+164)|(m.MemSize.Load()-uint64(eE+164+4)) >= 1<<48 {
		panic(oob{})
	}
	jt = int64(*(*uint32)(unsafe.Add(a, uint64(eE+164))))
	R = js + jt
	if R == 0 {
		goto S
	}
	if guarded && uint64(R+4) >= m.MaxMem || !guarded && uint64(R+4)|(m.MemSize.Load()-uint64(R+4+1)) >= 1<<48 {
		panic(oob{})
	}
	cW = int64(*(*uint8)(unsafe.Add(a, uint64(R+4))))
	if cW == 0 {
		goto S
	}
	if guarded && uint64(R+cW) >= m.MaxMem || !guarded && uint64(R+cW)|(m.MemSize.Load()-uint64(R+cW+1)) >= 1<<48 {
		panic(oob{})
	}
	lN = int32(*(*uint8)(unsafe.Add(a, uint64(R+cW))))
	if lN&2 != 0 {
		goto ce
	}
S:
	cX = cV + 116
	if guarded && uint64(cX) >= m.MaxMem || !guarded && uint64(cX)|(m.MemSize.Load()-uint64(cX+4)) >= 1<<48 {
		panic(oob{})
	}
	lO = *(*int32)(unsafe.Add(a, uint64(cX)))
	*(*int32)(unsafe.Add(a, uint64(cX))) = lO - 1
ce:
	iv = fF + 1
	lP = *(*int32)(unsafe.Add(a, uint64(ez)))
	if uint32(iv) < uint32(lP) {
		fF = iv
		goto cb
	}
	goto a9
cc:
	*(*int32)(unsafe.Add(a, uint64(cP))) = it + 1
	goto e
cd:
	*(*int32)(unsafe.Add(a, uint64(cR))) = iu + 1
	goto f
m:
	if guarded && uint64(ad+32) >= m.MaxMem || !guarded && uint64(ad+32)|(m.MemSize.Load()-uint64(ad+32+8)) >= 1<<48 {
		panic(oob{})
	}
	jr = *(*int64)(unsafe.Add(a, uint64(ad+32)))
	m.StepsLeft = b - 1
	m.T0[jr].(func(*base.Module, int64, int64, int64))(m, cS, cT, gN)
	a = m.M
	b = m.StepsLeft
	goto R
ba:
	if c == 0 {
		goto a
	}
	gO = c + 48
	c0 = *(*int64)(unsafe.Add(a, uint64(gO)))
	gP = c + 56
	c1 = *(*int64)(unsafe.Add(a, uint64(gP)))
	if guarded && uint64(c0+8) >= m.MaxMem || !guarded && uint64(c0+8)|(m.MemSize.Load()-uint64(c0+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c0+8))) = c1
	if guarded && uint64(c1) >= m.MaxMem || !guarded && uint64(c1)|(m.MemSize.Load()-uint64(c1+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c1))) = c0
	*(*int64)(unsafe.Add(a, uint64(gP))) = 290
	*(*int64)(unsafe.Add(a, uint64(gO))) = 256
	goto a
a7:
	c2 = c + 56
	if !guarded && uint64(c2)|(m.MemSize.Load()-uint64(c2+8)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int64)(unsafe.Add(a, uint64(c2)))
	if guarded && uint64(A+128) >= m.MaxMem || !guarded && uint64(A+128)|(m.MemSize.Load()-uint64(A+128+8)) >= 1<<48 {
		panic(oob{})
	}
	eF = *(*int64)(unsafe.Add(a, uint64(A+128)))
	if guarded && uint64(eF+24) >= m.MaxMem || !guarded && uint64(eF+24)|(m.MemSize.Load()-uint64(eF+24+8)) >= 1<<48 {
		panic(oob{})
	}
	gQ = *(*int64)(unsafe.Add(a, uint64(eF+24)))
	if gQ != 0 {
		goto cf
	}
cg:
	if guarded && uint64(A+32) >= m.MaxMem || !guarded && uint64(A+32)|(m.MemSize.Load()-uint64(A+32+8)) >= 1<<48 {
		panic(oob{})
	}
	ju = *(*int64)(unsafe.Add(a, uint64(A+32)))
	m.StepsLeft = b - 1
	Fn3483(m, ju)
	a = m.M
	b = m.StepsLeft
	jv = *(*int64)(unsafe.Add(a, uint64(A+72)))
	m.StepsLeft = b - 1
	Fn3483(m, jv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3483(m, A)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	c3 = *(*int64)(unsafe.Add(a, uint64(c)))
	c4 = *(*int64)(unsafe.Add(a, uint64(f)))
	if guarded && uint64(c3+8) >= m.MaxMem || !guarded && uint64(c3+8)|(m.MemSize.Load()-uint64(c3+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c3+8))) = c4
	if guarded && uint64(c4) >= m.MaxMem || !guarded && uint64(c4)|(m.MemSize.Load()-uint64(c4+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c4))) = c3
	*(*int64)(unsafe.Add(a, uint64(f))) = 290
	*(*int64)(unsafe.Add(a, uint64(c))) = 256
	lS = *(*int32)(unsafe.Add(a, uint64(i)))
	switch lS - 3 {
	case 0, 6:
		goto ch
	default:
		goto a
	}
cf:
	m.StepsLeft = b - 1
	m.T0[gQ].(func(*base.Module, int64, int64))(m, d, A)
	a = m.M
	b = m.StepsLeft
	goto cg
ch:
	if c == 0 {
		goto a
	}
	gR = c + 48
	c5 = *(*int64)(unsafe.Add(a, uint64(gR)))
	c6 = *(*int64)(unsafe.Add(a, uint64(c2)))
	if guarded && uint64(c5+8) >= m.MaxMem || !guarded && uint64(c5+8)|(m.MemSize.Load()-uint64(c5+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c5+8))) = c6
	if guarded && uint64(c6) >= m.MaxMem || !guarded && uint64(c6)|(m.MemSize.Load()-uint64(c6+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c6))) = c5
	*(*int64)(unsafe.Add(a, uint64(c2))) = 290
	*(*int64)(unsafe.Add(a, uint64(gR))) = 256
	goto a
a5:
	*(*int32)(unsafe.Add(a, uint64(c8))) = ix + 1
	goto A
a6:
	if c == 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint64(c9)))
	eH = c + 56
	if !guarded && uint64(eH)|(m.MemSize.Load()-uint64(eH+8)) >= 1<<48 {
		panic(oob{})
	}
	de = *(*int64)(unsafe.Add(a, uint64(eH)))
	if guarded && uint64(dd+8) >= m.MaxMem || !guarded && uint64(dd+8)|(m.MemSize.Load()-uint64(dd+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dd+8))) = de
	if guarded && uint64(de) >= m.MaxMem || !guarded && uint64(de)|(m.MemSize.Load()-uint64(de+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(de))) = dd
	*(*int64)(unsafe.Add(a, uint64(eH))) = 290
	*(*int64)(unsafe.Add(a, uint64(c9))) = 256
	goto a
a1:
	fr = c + 56
	gV = *(*int64)(unsafe.Add(a, uint64(fr)))
	if gV == fr {
		goto b
	}
	df = *(*int64)(unsafe.Add(a, uint64(c+48)))
	aO = gV
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = aO + 16
	if guarded && uint64(aO) >= m.MaxMem || !guarded && uint64(aO)|(m.MemSize.Load()-uint64(aO+8)) >= 1<<48 {
		panic(oob{})
	}
	gW = *(*int64)(unsafe.Add(a, uint64(aO)))
	if !guarded && uint64(dg)|(m.MemSize.Load()-uint64(dg+8)) >= 1<<48 {
		panic(oob{})
	}
	gX = *(*int64)(unsafe.Add(a, uint64(dg)))
	if gX != dg {
		goto cj
	}
ck:
	if gW != fr {
		aO = gW
		goto ci
	}
	goto b
cj:
	j = gX
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iA = 1
	if guarded && uint64(j+56) >= m.MaxMem || !guarded && uint64(j+56)|(m.MemSize.Load()-uint64(j+56+1)) >= 1<<48 {
		panic(oob{})
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint64(j+56))))
	if iB == iA {
		goto cm
	}
	iC = iB
cn:
	m.StepsLeft = b - 1
	Fn13200(m, l0, iC, j)
	a = m.M
	b = m.StepsLeft
co:
	ae = 40
	if guarded && uint64(j+ae) >= m.MaxMem || !guarded && uint64(j+ae)|(m.MemSize.Load()-uint64(j+ae+8)) >= 1<<48 {
		panic(oob{})
	}
	jy = *(*int64)(unsafe.Add(a, uint64(j+ae)))
	if guarded && uint64(df+264) >= m.MaxMem || !guarded && uint64(df+264)|(m.MemSize.Load()-uint64(df+264+8)) >= 1<<48 {
		panic(oob{})
	}
	eI = *(*int64)(unsafe.Add(a, uint64(df+264)))
	if guarded && uint64(eI+ae) >= m.MaxMem || !guarded && uint64(eI+ae)|(m.MemSize.Load()-uint64(eI+ae+8)) >= 1<<48 {
		panic(oob{})
	}
	jz = *(*int64)(unsafe.Add(a, uint64(eI+ae)))
	m.StepsLeft = b - 1
	l5 = m.T0[jz].(func(*base.Module, int64, int64, int32) int32)(m, df+80, jy, 1)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	gY = *(*int64)(unsafe.Add(a, uint64(j)))
	if gY != dg {
		j = gY
		goto cl
	}
	goto ck
cm:
	if !guarded && uint64(j+60)|(m.MemSize.Load()-uint64(j+60+4)) >= 1<<48 {
		panic(oob{})
	}
	l4 = *(*int32)(unsafe.Add(a, uint64(j+60)))
	if l4 == 5 {
		iC = iA
		goto cn
	}
	m.StepsLeft = b - 1
	Fn13200(m, l0, 2, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn13200(m, l0, 10, j)
	a = m.M
	b = m.StepsLeft
	goto co
a3:
	k = g3
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iE = 1
	if guarded && uint64(k+56) >= m.MaxMem || !guarded && uint64(k+56)|(m.MemSize.Load()-uint64(k+56+1)) >= 1<<48 {
		panic(oob{})
	}
	iF = int32(*(*uint8)(unsafe.Add(a, uint64(k+56))))
	if iF == iE {
		goto cq
	}
	iG = iF
cr:
	m.StepsLeft = b - 1
	Fn13200(m, l0, iG, k)
	a = m.M
	b = m.StepsLeft
cs:
	af = 40
	if guarded && uint64(k+af) >= m.MaxMem || !guarded && uint64(k+af)|(m.MemSize.Load()-uint64(k+af+8)) >= 1<<48 {
		panic(oob{})
	}
	jA = *(*int64)(unsafe.Add(a, uint64(k+af)))
	if guarded && uint64(aP+264) >= m.MaxMem || !guarded && uint64(aP+264)|(m.MemSize.Load()-uint64(aP+264+8)) >= 1<<48 {
		panic(oob{})
	}
	eK = *(*int64)(unsafe.Add(a, uint64(aP+264)))
	if guarded && uint64(eK+af) >= m.MaxMem || !guarded && uint64(eK+af)|(m.MemSize.Load()-uint64(eK+af+8)) >= 1<<48 {
		panic(oob{})
	}
	jB = *(*int64)(unsafe.Add(a, uint64(eK+af)))
	m.StepsLeft = b - 1
	l9 = m.T0[jB].(func(*base.Module, int64, int64, int32) int32)(m, aP+80, jA, 1)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+8)) >= 1<<48 {
		panic(oob{})
	}
	g4 = *(*int64)(unsafe.Add(a, uint64(k)))
	if g4 != dm {
		k = g4
		goto cp
	}
	goto a4
cq:
	if !guarded && uint64(k+60)|(m.MemSize.Load()-uint64(k+60+4)) >= 1<<48 {
		panic(oob{})
	}
	l8 = *(*int32)(unsafe.Add(a, uint64(k+60)))
	if l8 == 5 {
		iG = iE
		goto cr
	}
	m.StepsLeft = b - 1
	Fn13200(m, l0, 2, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn13200(m, l0, 10, k)
	a = m.M
	b = m.StepsLeft
	goto cs
aY:
	fs = c + 56
	g5 = *(*int64)(unsafe.Add(a, uint64(fs)))
	if g5 == fs {
		goto y
	}
	w = g5
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+8)) >= 1<<48 {
		panic(oob{})
	}
	g6 = *(*int64)(unsafe.Add(a, uint64(w)))
	if !guarded && uint64(w+16)|(m.MemSize.Load()-uint64(w+16+8)) >= 1<<48 {
		panic(oob{})
	}
	jC = *(*int64)(unsafe.Add(a, uint64(w+16)))
	dn = jC + 65
	if guarded && uint64(dn) >= m.MaxMem || !guarded && uint64(dn)|(m.MemSize.Load()-uint64(dn+1)) >= 1<<48 {
		panic(oob{})
	}
	mb = int32(*(*uint8)(unsafe.Add(a, uint64(dn))))
	mc = mb & 254
	*(*uint8)(unsafe.Add(a, uint64(dn))) = uint8(mc)
	do = *(*int64)(unsafe.Add(a, uint64(w)))
	dp = 8
	g7 = w + dp
	dq = *(*int64)(unsafe.Add(a, uint64(g7)))
	if guarded && uint64(do+dp) >= m.MaxMem || !guarded && uint64(do+dp)|(m.MemSize.Load()-uint64(do+dp+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(do+dp))) = dq
	if guarded && uint64(dq) >= m.MaxMem || !guarded && uint64(dq)|(m.MemSize.Load()-uint64(dq+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dq))) = do
	*(*int64)(unsafe.Add(a, uint64(g7))) = 290
	*(*int64)(unsafe.Add(a, uint64(w))) = 256
	m.StepsLeft = b - 1
	Fn3483(m, w)
	a = m.M
	b = m.StepsLeft
	if fs != g6 {
		w = g6
		goto ct
	}
	goto y
aZ:
	*(*int32)(unsafe.Add(a, uint64(dr))) = iH + 1
	goto x
a0:
	if c == 0 {
		goto a
	}
	g9 = c + 48
	dv = *(*int64)(unsafe.Add(a, uint64(g9)))
	ha = c + 56
	dw = *(*int64)(unsafe.Add(a, uint64(ha)))
	if guarded && uint64(dv+8) >= m.MaxMem || !guarded && uint64(dv+8)|(m.MemSize.Load()-uint64(dv+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dv+8))) = dw
	if guarded && uint64(dw) >= m.MaxMem || !guarded && uint64(dw)|(m.MemSize.Load()-uint64(dw+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dw))) = dv
	*(*int64)(unsafe.Add(a, uint64(ha))) = 290
	*(*int64)(unsafe.Add(a, uint64(g9))) = 256
	goto a
ad:
	s = hc
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+8)) >= 1<<48 {
		panic(oob{})
	}
	ao = *(*int64)(unsafe.Add(a, uint64(s)))
	dy = 8
	eN = s + dy
	if !guarded && uint64(eN)|(m.MemSize.Load()-uint64(eN+8)) >= 1<<48 {
		panic(oob{})
	}
	dz = *(*int64)(unsafe.Add(a, uint64(eN)))
	if guarded && uint64(ao+dy) >= m.MaxMem || !guarded && uint64(ao+dy)|(m.MemSize.Load()-uint64(ao+dy+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ao+dy))) = dz
	if guarded && uint64(dz) >= m.MaxMem || !guarded && uint64(dz)|(m.MemSize.Load()-uint64(dz+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dz))) = ao
	*(*int64)(unsafe.Add(a, uint64(s))) = s
	*(*int64)(unsafe.Add(a, uint64(eN))) = s
	if !guarded && uint64(s+48)|(m.MemSize.Load()-uint64(s+48+8)) >= 1<<48 {
		panic(oob{})
	}
	eO = *(*int64)(unsafe.Add(a, uint64(s+48)))
	if guarded && uint64(eO+112) >= m.MaxMem || !guarded && uint64(eO+112)|(m.MemSize.Load()-uint64(eO+112+8)) >= 1<<48 {
		panic(oob{})
	}
	hd = *(*int64)(unsafe.Add(a, uint64(eO+112)))
	if hd != 0 {
		goto cv
	}
cw:
	if dx != ao {
		s = ao
		goto cu
	}
	goto ae
cv:
	m.StepsLeft = b - 1
	m.T0[hd].(func(*base.Module, int64))(m, s-144)
	a = m.M
	b = m.StepsLeft
	goto cw
af:
	m.StepsLeft = b - 1
	ml = Fn1724(m)
	a = m.M
	b = m.StepsLeft
	if ml == 0 {
		m.StepsLeft = b - 1
		Fn1764(m)
		a = m.M
		b = m.StepsLeft
		goto h
	}
	m.StepsLeft = b - 1
	Fn1763(m)
	a = m.M
	b = m.StepsLeft
	goto h
ag:
	m.StepsLeft = b - 1
	jF = Fn1533(m, 2199168)
	a = m.M
	b = m.StepsLeft
	he = jF
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn1536(m, 2199168, he)
	a = m.M
	b = m.StepsLeft
	goto aj
ak:
	x = hi
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hj = *(*int64)(unsafe.Add(a, _consts[83]))
	if guarded && uint64(x+16) >= m.MaxMem || !guarded && uint64(x+16)|(m.MemSize.Load()-uint64(x+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(x+16))) = hj
	if guarded && uint64(x+8) >= m.MaxMem || !guarded && uint64(x+8)|(m.MemSize.Load()-uint64(x+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(x+8))) = hj
	if !guarded && uint64(x+136)|(m.MemSize.Load()-uint64(x+136+8)) >= 1<<48 {
		panic(oob{})
	}
	hk = *(*int64)(unsafe.Add(a, uint64(x+136)))
	if hk != 0 {
		x = hk
		goto cx
	}
	goto al
q:
	m.G2 = iJ
	goto h
am:
	aS = d + 80
	e = hl
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	dA = *(*int64)(unsafe.Add(a, uint64(e)))
	dB = 8
	eU = e + dB
	if !guarded && uint64(eU)|(m.MemSize.Load()-uint64(eU+8)) >= 1<<48 {
		panic(oob{})
	}
	ap = *(*int64)(unsafe.Add(a, uint64(eU)))
	if guarded && uint64(dA+dB) >= m.MaxMem || !guarded && uint64(dA+dB)|(m.MemSize.Load()-uint64(dA+dB+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dA+dB))) = ap
	if guarded && uint64(ap) >= m.MaxMem || !guarded && uint64(ap)|(m.MemSize.Load()-uint64(ap+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ap))) = dA
	*(*int64)(unsafe.Add(a, uint64(eU))) = 290
	*(*int64)(unsafe.Add(a, uint64(e))) = 256
	eV = e + 32
	if !guarded && uint64(eV)|(m.MemSize.Load()-uint64(eV+4)) >= 1<<48 {
		panic(oob{})
	}
	mu = *(*int32)(unsafe.Add(a, uint64(eV)))
	switch mu - 3 {
	case 0, 6:
		goto cz
	default:
	}
T:
	aT = 0
	if !guarded && uint64(aS)|(m.MemSize.Load()-uint64(aS+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aS)+24)) = aT
	*(*int64)(unsafe.Add(a, uint64(aS)+16)) = aT
	*(*int64)(unsafe.Add(a, uint64(aS)+8)) = aT
	*(*int64)(unsafe.Add(a, uint64(aS))) = aT
	fG = *(*int32)(unsafe.Add(a, uint64(eV)))
	if 28 < uint32(fG) {
		fv = aT
		goto U
	}
	iK = int32(1) << (uint(fG) % 32)
	if iK&134217768 == 0 {
		goto cA
	}
	dE = 64
cB:
	if guarded && uint64(dE+e) >= m.MaxMem || !guarded && uint64(dE+e)|(m.MemSize.Load()-uint64(dE+e+8)) >= 1<<48 {
		panic(oob{})
	}
	jK = *(*int64)(unsafe.Add(a, uint64(dE+e)))
	fv = jK
U:
	*(*int64)(unsafe.Add(a, uint64(d)+72)) = fv
	jL = *(*int64)(unsafe.Add(a, uint64(e+16)))
	*(*int64)(unsafe.Add(a, uint64(d)+56)) = jL
	l = *(*int64)(unsafe.Add(a, uint64(e+24)))
	*(*int64)(unsafe.Add(a, uint64(d)+64)) = l
	if guarded && uint64(l+420) >= m.MaxMem || !guarded && uint64(l+420)|(m.MemSize.Load()-uint64(l+420+1)) >= 1<<48 {
		panic(oob{})
	}
	mv = int32(*(*uint8)(unsafe.Add(a, uint64(l+420))))
	mw = mv & 63
	*(*uint8)(unsafe.Add(a, uint64(d)+98)) = uint8(mw)
	if !guarded && uint64(e+42)|(m.MemSize.Load()-uint64(e+42+1)) >= 1<<48 {
		panic(oob{})
	}
	mx = int32(*(*uint8)(unsafe.Add(a, uint64(e+42))))
	my = mx & 1
	*(*uint8)(unsafe.Add(a, uint64(d)+100)) = uint8(my)
	mz = int32(*(*uint16)(unsafe.Add(a, uint64(e+40))))
	*(*uint16)(unsafe.Add(a, uint64(d)+96)) = uint16(mz)
	mA = *(*int32)(unsafe.Add(a, uint64(e+36)))
	*(*int32)(unsafe.Add(a, uint64(d)+92)) = mA
	switch fG {
	case 0:
		goto cC
	default:
	case 3:
		goto cD
	case 6:
		goto cE
	case 9:
		goto cF
	case 12:
		goto cG
	case 18:
		goto cH
	case 22:
		goto cI
	}
c:
	m.StepsLeft = b - 1
	Fn3483(m, e)
	a = m.M
	b = m.StepsLeft
	if ap != d5 {
		e = ap
		goto cy
	}
	goto an
cz:
	if e == 0 {
		goto T
	}
	eW = e + 48
	if !guarded && uint64(eW)|(m.MemSize.Load()-uint64(eW+8)) >= 1<<48 {
		panic(oob{})
	}
	dC = *(*int64)(unsafe.Add(a, uint64(eW)))
	eX = e + 56
	if !guarded && uint64(eX)|(m.MemSize.Load()-uint64(eX+8)) >= 1<<48 {
		panic(oob{})
	}
	dD = *(*int64)(unsafe.Add(a, uint64(eX)))
	if guarded && uint64(dC+8) >= m.MaxMem || !guarded && uint64(dC+8)|(m.MemSize.Load()-uint64(dC+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dC+8))) = dD
	if guarded && uint64(dD) >= m.MaxMem || !guarded && uint64(dD)|(m.MemSize.Load()-uint64(dD+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dD))) = dC
	*(*int64)(unsafe.Add(a, uint64(eX))) = 290
	*(*int64)(unsafe.Add(a, uint64(eW))) = 256
	goto T
cA:
	if iK&268435776 != 0 {
		dE = 56
		goto cB
	}
	fv = aT
	goto U
cI:
	if !guarded && uint64(e+76)|(m.MemSize.Load()-uint64(e+76+1)) >= 1<<48 {
		panic(oob{})
	}
	mM = int32(*(*uint8)(unsafe.Add(a, uint64(e+76))))
	if mM == 1 {
		goto cJ
	}
	C = *(*int64)(unsafe.Add(a, uint64(e+48)))
	if guarded && uint64(C+264) >= m.MaxMem || !guarded && uint64(C+264)|(m.MemSize.Load()-uint64(C+264+8)) >= 1<<48 {
		panic(oob{})
	}
	e5 = *(*int64)(unsafe.Add(a, uint64(C+264)))
	if guarded && uint64(e5+56) >= m.MaxMem || !guarded && uint64(e5+56)|(m.MemSize.Load()-uint64(e5+56+8)) >= 1<<48 {
		panic(oob{})
	}
	j2 = *(*int64)(unsafe.Add(a, uint64(e5+56)))
	m.StepsLeft = b - 1
	m.T0[j2].(func(*base.Module, int64))(m, C+80)
	a = m.M
	b = m.StepsLeft
	aV = C - -64
	if guarded && uint64(aV) >= m.MaxMem || !guarded && uint64(aV)|(m.MemSize.Load()-uint64(aV+8)) >= 1<<48 {
		panic(oob{})
	}
	hD = *(*int64)(unsafe.Add(a, uint64(aV)))
	if hD != aV {
		goto cK
	}
cL:
	if guarded && uint64(C+24) >= m.MaxMem || !guarded && uint64(C+24)|(m.MemSize.Load()-uint64(C+24+8)) >= 1<<48 {
		panic(oob{})
	}
	j3 = *(*int64)(unsafe.Add(a, uint64(C+24)))
	m.StepsLeft = b - 1
	Fn3483(m, j3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3483(m, C)
	a = m.M
	b = m.StepsLeft
	goto c
cH:
	if !guarded && uint64(e+48)|(m.MemSize.Load()-uint64(e+48+8)) >= 1<<48 {
		panic(oob{})
	}
	B = *(*int64)(unsafe.Add(a, uint64(e+48)))
	if guarded && uint64(B+128) >= m.MaxMem || !guarded && uint64(B+128)|(m.MemSize.Load()-uint64(B+128+8)) >= 1<<48 {
		panic(oob{})
	}
	e3 = *(*int64)(unsafe.Add(a, uint64(B+128)))
	if guarded && uint64(e3+24) >= m.MaxMem || !guarded && uint64(e3+24)|(m.MemSize.Load()-uint64(e3+24+8)) >= 1<<48 {
		panic(oob{})
	}
	hB = *(*int64)(unsafe.Add(a, uint64(e3+24)))
	if hB != 0 {
		goto cM
	}
cN:
	if guarded && uint64(B+32) >= m.MaxMem || !guarded && uint64(B+32)|(m.MemSize.Load()-uint64(B+32+8)) >= 1<<48 {
		panic(oob{})
	}
	j0 = *(*int64)(unsafe.Add(a, uint64(B+32)))
	m.StepsLeft = b - 1
	Fn3483(m, j0)
	a = m.M
	b = m.StepsLeft
	j1 = *(*int64)(unsafe.Add(a, uint64(B+72)))
	m.StepsLeft = b - 1
	Fn3483(m, j1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3483(m, B)
	a = m.M
	b = m.StepsLeft
	goto c
cG:
	e2 = e + 60
	if !guarded && uint64(e2)|(m.MemSize.Load()-uint64(e2+4)) >= 1<<48 {
		panic(oob{})
	}
	iM = *(*int32)(unsafe.Add(a, uint64(e2)))
	if iM == 0 {
		goto c
	}
	aZ = 0
	iN = iM
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(e - -64 + base.I64_extend_i32_s(aZ)<<4) >= m.MaxMem || !guarded && uint64(e - -64 + base.I64_extend_i32_s(aZ)<<4)|(m.MemSize.Load()-uint64(e - -64 + base.I64_extend_i32_s(aZ)<<4 + 8)) >= 1<<48 {
		panic(oob{})
	}
	hA = *(*int64)(unsafe.Add(a, uint64(e - -64 + base.I64_extend_i32_s(aZ)<<4)))
	if hA != 0 {
		goto cP
	}
	fH = iN
cQ:
	iO = aZ + 1
	if uint32(iO) < uint32(fH) {
		aZ = iO
		iN = fH
		goto cO
	}
	goto c
cF:
	if !guarded && uint64(e+80)|(m.MemSize.Load()-uint64(e+80+8)) >= 1<<48 {
		panic(oob{})
	}
	jY = *(*int64)(unsafe.Add(a, uint64(e+80)))
	m.StepsLeft = b - 1
	Fn13442(m, d+56, jY)
	a = m.M
	b = m.StepsLeft
	goto c
cE:
	if !guarded && uint64(e+48)|(m.MemSize.Load()-uint64(e+48+8)) >= 1<<48 {
		panic(oob{})
	}
	fx = *(*int64)(unsafe.Add(a, uint64(e+48)))
	dL = fx + 16
	if guarded && uint64(dL) >= m.MaxMem || !guarded && uint64(dL)|(m.MemSize.Load()-uint64(dL+8)) >= 1<<48 {
		panic(oob{})
	}
	hv = *(*int64)(unsafe.Add(a, uint64(dL)))
	if hv&72040001851883520 == 0 {
		goto V
	}
	hw = fx + 24
	au = hw
	hx = hv
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(au) >= m.MaxMem || !guarded && uint64(au)|(m.MemSize.Load()-uint64(au+8)) >= 1<<48 {
		panic(oob{})
	}
	ah = *(*int64)(unsafe.Add(a, uint64(au)))
	if ah == 0 {
		goto V
	}
	if guarded && uint64(ah+16) >= m.MaxMem || !guarded && uint64(ah+16)|(m.MemSize.Load()-uint64(ah+16+4)) >= 1<<48 {
		panic(oob{})
	}
	jW = int64(*(*uint32)(unsafe.Add(a, uint64(ah+16))))
	hy = au + jW
	if !guarded && uint64(ah+48)|(m.MemSize.Load()-uint64(ah+48+8)) >= 1<<48 {
		panic(oob{})
	}
	hz = *(*int64)(unsafe.Add(a, uint64(ah+48)))
	if hz != 0 {
		goto cS
	}
	fy = hx
cT:
	if hy != hw+int64(uint64(fy)>>44)&4095 {
		au = hy
		hx = fy
		goto cR
	}
V:
	m.StepsLeft = b - 1
	Fn3483(m, fx)
	a = m.M
	b = m.StepsLeft
	goto c
cD:
	if !guarded && uint64(e+89)|(m.MemSize.Load()-uint64(e+89+1)) >= 1<<48 {
		panic(oob{})
	}
	mC = int32(*(*uint8)(unsafe.Add(a, uint64(e+89))))
	if mC == 1 {
		goto cU
	}
	if guarded && uint64(e - -64) >= m.MaxMem || !guarded && uint64(e - -64)|(m.MemSize.Load()-uint64(e - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(a, uint64(e - -64)))
	jO = m.G0
	ag = jO - 16
	m.G0 = ag
	if guarded && uint64(g+80) >= m.MaxMem || !guarded && uint64(g+80)|(m.MemSize.Load()-uint64(g+80+4)) >= 1<<48 {
		panic(oob{})
	}
	mD = *(*int32)(unsafe.Add(a, uint64(g+80)))
	if mD != 0 {
		goto cV
	}
	if guarded && uint64(g - -64) >= m.MaxMem || !guarded && uint64(g - -64)|(m.MemSize.Load()-uint64(g - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	e0 = *(*int64)(unsafe.Add(a, uint64(g - -64)))
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	hp = *(*int64)(unsafe.Add(a, uint64(g)))
	hq = *(*int64)(unsafe.Add(a, uint64(g+8)))
	if hp != hq {
		goto cW
	}
cX:
	m.StepsLeft = b - 1
	Fn3483(m, hp)
	a = m.M
	b = m.StepsLeft
	hr = 0
	if !guarded && uint64(g+112)|(m.MemSize.Load()-uint64(g+112+8)) >= 1<<48 {
		panic(oob{})
	}
	hs = *(*int64)(unsafe.Add(a, uint64(g+112)))
	if hs == hr {
		fw = hr
		goto W
	}
	mE = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if mE != 0 {
		fw = hs
		goto W
	}
	mF = 1
	*(*uint8)(unsafe.Add(a, _consts[88])) = uint8(mF)
	ht = 0
	m.StepsLeft = b - 1
	Fn427(m, 919960, 2357, ht, ht)
	a = m.M
	b = m.StepsLeft
	jP = *(*int64)(unsafe.Add(a, uint64(g+112)))
	fw = jP
W:
	m.StepsLeft = b - 1
	Fn3483(m, fw)
	a = m.M
	b = m.StepsLeft
	mG = int32(*(*uint8)(unsafe.Add(a, uint64(g+84))))
	if mG&1 != 0 {
		goto cY
	}
	jU = *(*int64)(unsafe.Add(a, uint64(g+88)))
	m.StepsLeft = b - 1
	Fn3483(m, jU)
	a = m.M
	b = m.StepsLeft
	jV = *(*int64)(unsafe.Add(a, uint64(g+104)))
	m.StepsLeft = b - 1
	Fn3483(m, jV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3483(m, g)
	a = m.M
	b = m.StepsLeft
X:
	m.G0 = ag + 16
	goto c
cC:
	if guarded && uint64(l+416) >= m.MaxMem || !guarded && uint64(l+416)|(m.MemSize.Load()-uint64(l+416+4)) >= 1<<48 {
		panic(oob{})
	}
	mB = *(*int32)(unsafe.Add(a, uint64(l+416)))
	if mB != 0 {
		goto cZ
	}
	eY = 0
	m.StepsLeft = b - 1
	Fn8753(m, l+16, eY, eY)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8753(m, l+240, eY, eY)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(l+432)|(m.MemSize.Load()-uint64(l+432+8)) >= 1<<48 {
		panic(oob{})
	}
	jM = *(*int64)(unsafe.Add(a, uint64(l+432)))
	m.StepsLeft = b - 1
	Fn3483(m, jM)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(l+448)|(m.MemSize.Load()-uint64(l+448+8)) >= 1<<48 {
		panic(oob{})
	}
	jN = *(*int64)(unsafe.Add(a, uint64(l+448)))
	m.StepsLeft = b - 1
	Fn3483(m, jN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3483(m, l)
	a = m.M
	b = m.StepsLeft
c0:
	goto c
cZ:
	hm = 0
	m.StepsLeft = b - 1
	Fn427(m, 919960, 1825, hm, hm)
	a = m.M
	b = m.StepsLeft
	goto c0
cU:
	dF = e + 104
	if !guarded && uint64(dF)|(m.MemSize.Load()-uint64(dF+8)) >= 1<<48 {
		panic(oob{})
	}
	hn = *(*int64)(unsafe.Add(a, uint64(dF)))
	if hn == dF {
		goto c
	}
	aq = hn
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(aq) >= m.MaxMem || !guarded && uint64(aq)|(m.MemSize.Load()-uint64(aq+8)) >= 1<<48 {
		panic(oob{})
	}
	ar = *(*int64)(unsafe.Add(a, uint64(aq)))
	dG = 8
	eZ = aq + dG
	if !guarded && uint64(eZ)|(m.MemSize.Load()-uint64(eZ+8)) >= 1<<48 {
		panic(oob{})
	}
	dH = *(*int64)(unsafe.Add(a, uint64(eZ)))
	if guarded && uint64(ar+dG) >= m.MaxMem || !guarded && uint64(ar+dG)|(m.MemSize.Load()-uint64(ar+dG+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ar+dG))) = dH
	if guarded && uint64(dH) >= m.MaxMem || !guarded && uint64(dH)|(m.MemSize.Load()-uint64(dH+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dH))) = ar
	*(*int64)(unsafe.Add(a, uint64(eZ))) = 290
	m.StepsLeft = b - 1
	Fn1759(m, aq+32, 6834)
	a = m.M
	b = m.StepsLeft
	if dF != ar {
		aq = ar
		goto c1
	}
	goto c
cV:
	ho = 0
	m.StepsLeft = b - 1
	Fn427(m, 919960, 2366, ho, ho)
	a = m.M
	b = m.StepsLeft
	goto X
cW:
	m.StepsLeft = b - 1
	Fn3483(m, hq)
	a = m.M
	b = m.StepsLeft
	goto cX
cY:
	if guarded && uint64(e0+420) >= m.MaxMem || !guarded && uint64(e0+420)|(m.MemSize.Load()-uint64(e0+420+2)) >= 1<<48 {
		panic(oob{})
	}
	mH = int32(*(*uint16)(unsafe.Add(a, uint64(e0+420))))
	iL = mH & 63
	if iL != 5 {
		goto c2
	}
c3:
	aU = g - 40
	if guarded && uint64(aU) >= m.MaxMem || !guarded && uint64(aU)|(m.MemSize.Load()-uint64(aU+8)) >= 1<<48 {
		panic(oob{})
	}
	hu = *(*int64)(unsafe.Add(a, uint64(aU)))
	if hu == aU {
		goto n
	}
	as = hu
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(as) >= m.MaxMem || !guarded && uint64(as)|(m.MemSize.Load()-uint64(as+8)) >= 1<<48 {
		panic(oob{})
	}
	at = *(*int64)(unsafe.Add(a, uint64(as)))
	dI = 8
	e1 = as + dI
	if !guarded && uint64(e1)|(m.MemSize.Load()-uint64(e1+8)) >= 1<<48 {
		panic(oob{})
	}
	dJ = *(*int64)(unsafe.Add(a, uint64(e1)))
	if guarded && uint64(at+dI) >= m.MaxMem || !guarded && uint64(at+dI)|(m.MemSize.Load()-uint64(at+dI+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(at+dI))) = dJ
	if guarded && uint64(dJ) >= m.MaxMem || !guarded && uint64(dJ)|(m.MemSize.Load()-uint64(dJ+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dJ))) = at
	*(*int64)(unsafe.Add(a, uint64(e1))) = 290
	m.StepsLeft = b - 1
	Fn1759(m, as+32, 6834)
	a = m.M
	b = m.StepsLeft
	if aU != at {
		as = at
		goto c4
	}
n:
	dK = g - 8
	if guarded && uint64(dK) >= m.MaxMem || !guarded && uint64(dK)|(m.MemSize.Load()-uint64(dK+8)) >= 1<<48 {
		panic(oob{})
	}
	jQ = *(*int64)(unsafe.Add(a, uint64(dK)))
	if jQ != 0 {
		goto c5
	}
c6:
	jS = *(*int64)(unsafe.Add(a, uint64(g+88)))
	m.StepsLeft = b - 1
	Fn3483(m, jS)
	a = m.M
	b = m.StepsLeft
	jT = *(*int64)(unsafe.Add(a, uint64(g+104)))
	m.StepsLeft = b - 1
	Fn3483(m, jT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3483(m, g-112)
	a = m.M
	b = m.StepsLeft
	goto X
c2:
	if iL != 1 {
		goto n
	}
	if guarded && uint64(g-52) >= m.MaxMem || !guarded && uint64(g-52)|(m.MemSize.Load()-uint64(g-52+4)) >= 1<<48 {
		panic(oob{})
	}
	mI = *(*int32)(unsafe.Add(a, uint64(g-52)))
	if mI != 5 {
		goto n
	}
	goto c3
c5:
	mJ = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if mJ == 0 {
		goto c7
	}
c8:
	mK = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, _consts[90])), base.Ui32(int32(1))))
	jR = *(*int64)(unsafe.Add(a, uint64(dK)))
	m.StepsLeft = b - 1
	Fn3084(m, jR)
	a = m.M
	b = m.StepsLeft
	goto c6
c7:
	if guarded && uint64(ag) >= m.MaxMem || !guarded && uint64(ag)|(m.MemSize.Load()-uint64(ag+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ag)+8)) = 12101716
	*(*int64)(unsafe.Add(a, uint64(ag))) = 920182
	m.StepsLeft = b - 1
	Fn427(m, 920094, 292, 920121, ag)
	a = m.M
	b = m.StepsLeft
	goto c8
cS:
	m.StepsLeft = b - 1
	m.T0[hz].(func(*base.Module, int64, int64))(m, d+56, au)
	a = m.M
	b = m.StepsLeft
	jX = *(*int64)(unsafe.Add(a, uint64(dL)))
	fy = jX
	goto cT
cP:
	jZ = *(*int64)(unsafe.Add(a, uint64(e+48)))
	m.StepsLeft = b - 1
	Fn13447(m, d+56, jZ, hA, 1)
	a = m.M
	b = m.StepsLeft
	mL = *(*int32)(unsafe.Add(a, uint64(e2)))
	fH = mL
	goto cQ
cM:
	m.StepsLeft = b - 1
	m.T0[hB].(func(*base.Module, int64, int64))(m, d+56, B)
	a = m.M
	b = m.StepsLeft
	goto cN
cJ:
	fz = e + 56
	hC = *(*int64)(unsafe.Add(a, uint64(fz)))
	if hC == fz {
		goto c
	}
	av = hC
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(av) >= m.MaxMem || !guarded && uint64(av)|(m.MemSize.Load()-uint64(av+8)) >= 1<<48 {
		panic(oob{})
	}
	aw = *(*int64)(unsafe.Add(a, uint64(av)))
	dM = 8
	e4 = av + dM
	if !guarded && uint64(e4)|(m.MemSize.Load()-uint64(e4+8)) >= 1<<48 {
		panic(oob{})
	}
	dN = *(*int64)(unsafe.Add(a, uint64(e4)))
	if guarded && uint64(aw+dM) >= m.MaxMem || !guarded && uint64(aw+dM)|(m.MemSize.Load()-uint64(aw+dM+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aw+dM))) = dN
	if guarded && uint64(dN) >= m.MaxMem || !guarded && uint64(dN)|(m.MemSize.Load()-uint64(dN+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dN))) = aw
	*(*int64)(unsafe.Add(a, uint64(e4))) = 290
	m.StepsLeft = b - 1
	Fn1759(m, av+32, 6834)
	a = m.M
	b = m.StepsLeft
	if fz != aw {
		av = aw
		goto c9
	}
	goto c
cK:
	ax = hD
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(ax) >= m.MaxMem || !guarded && uint64(ax)|(m.MemSize.Load()-uint64(ax+8)) >= 1<<48 {
		panic(oob{})
	}
	ay = *(*int64)(unsafe.Add(a, uint64(ax)))
	dO = 8
	e6 = ax + dO
	if !guarded && uint64(e6)|(m.MemSize.Load()-uint64(e6+8)) >= 1<<48 {
		panic(oob{})
	}
	dP = *(*int64)(unsafe.Add(a, uint64(e6)))
	if guarded && uint64(ay+dO) >= m.MaxMem || !guarded && uint64(ay+dO)|(m.MemSize.Load()-uint64(ay+dO+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ay+dO))) = dP
	if guarded && uint64(dP) >= m.MaxMem || !guarded && uint64(dP)|(m.MemSize.Load()-uint64(dP+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dP))) = ay
	*(*int64)(unsafe.Add(a, uint64(e6))) = 290
	m.StepsLeft = b - 1
	Fn1759(m, ax+32, 6834)
	a = m.M
	b = m.StepsLeft
	if aV != ay {
		ax = ay
		goto da
	}
	goto cL
ap:
	e7 = *(*int64)(unsafe.Add(a, uint64(l0+2272)))
	e8 = int64(*(*uint32)(unsafe.Add(a, _consts[74])))
	if guarded && uint64(e7+e8<<3) >= m.MaxMem || !guarded && uint64(e7+e8<<3)|(m.MemSize.Load()-uint64(e7+e8<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	fA = *(*int64)(unsafe.Add(a, uint64(e7+e8<<3)))
	hH = d + 56
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+72)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+64)) = hH
	*(*int64)(unsafe.Add(a, uint64(d)+56)) = hH
	D = fA + 80
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+8)) >= 1<<48 {
		panic(oob{})
	}
	aW = *(*int64)(unsafe.Add(a, uint64(D)))
	if aW != D {
		goto db
	}
dc:
	aX = fA + 128
	j5 = 0
	hJ = m.G1
	if !guarded && uint64(aX)|(m.MemSize.Load()-uint64(aX+8)) >= 1<<48 {
		panic(oob{})
	}
	j6 = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(aX))), base.Ui64(hJ), base.Ui64(j5)))
	if j6 != hJ {
		goto dd
	}
de:
	hK = *(*int64)(unsafe.Add(a, uint64(d)+56))
	if hK != d+56 {
		goto df
	}
dg:
	hM = 0
	j7 = m.G1
	j8 = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(aX))), base.Ui64(hM), base.Ui64(j7)))
	if j8 != hM {
		goto dh
	}
di:
	aY = *(*int64)(unsafe.Add(a, uint64(d)+56))
	if aY == d+56 {
		goto i
	}
	dS = *(*int64)(unsafe.Add(a, uint64(D)))
	dT = *(*int64)(unsafe.Add(a, uint64(d)+64))
	ai = 8
	if guarded && uint64(aY+ai) >= m.MaxMem || !guarded && uint64(aY+ai)|(m.MemSize.Load()-uint64(aY+ai+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aY+ai))) = D
	*(*int64)(unsafe.Add(a, uint64(D))) = aY
	if guarded && uint64(dT) >= m.MaxMem || !guarded && uint64(dT)|(m.MemSize.Load()-uint64(dT+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dT))) = dS
	if guarded && uint64(dS+ai) >= m.MaxMem || !guarded && uint64(dS+ai)|(m.MemSize.Load()-uint64(dS+ai+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dS+ai))) = dT
	goto i
db:
	e9 = fA + 88
	if !guarded && uint64(e9)|(m.MemSize.Load()-uint64(e9+8)) >= 1<<48 {
		panic(oob{})
	}
	dR = *(*int64)(unsafe.Add(a, uint64(e9)))
	hI = d + 56
	if guarded && uint64(aW+8) >= m.MaxMem || !guarded && uint64(aW+8)|(m.MemSize.Load()-uint64(aW+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aW+8))) = hI
	*(*int64)(unsafe.Add(a, uint64(d)+56)) = aW
	if guarded && uint64(dR) >= m.MaxMem || !guarded && uint64(dR)|(m.MemSize.Load()-uint64(dR+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dR))) = hI
	*(*int64)(unsafe.Add(a, uint64(d)+64)) = dR
	*(*int64)(unsafe.Add(a, uint64(D))) = D
	*(*int64)(unsafe.Add(a, uint64(e9))) = D
	goto dc
dd:
	m.StepsLeft = b - 1
	Fn1492(m, aX)
	a = m.M
	b = m.StepsLeft
	goto de
df:
	T = hK
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mQ = 1
	if guarded && uint64(T+72) >= m.MaxMem || !guarded && uint64(T+72)|(m.MemSize.Load()-uint64(T+72+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(T+72))) = uint8(mQ)
	if guarded && uint64(T) >= m.MaxMem || !guarded && uint64(T)|(m.MemSize.Load()-uint64(T+8)) >= 1<<48 {
		panic(oob{})
	}
	hL = *(*int64)(unsafe.Add(a, uint64(T)))
	if hL != d+56 {
		T = hL
		goto dj
	}
	goto dg
dh:
	m.StepsLeft = b - 1
	Fn1489(m, aX)
	a = m.M
	b = m.StepsLeft
	goto di
aq:
	y = hP
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(y) >= m.MaxMem || !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+8)) >= 1<<48 {
		panic(oob{})
	}
	fc = *(*int64)(unsafe.Add(a, uint64(y)))
	if !guarded && uint64(y+72)|(m.MemSize.Load()-uint64(y+72+1)) >= 1<<48 {
		panic(oob{})
	}
	mT = int32(*(*uint8)(unsafe.Add(a, uint64(y+72))))
	if mT != 0 {
		az = fc
		goto Y
	}
	mU = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if mU != 0 {
		az = fc
		goto Y
	}
	mV = 1
	*(*uint8)(unsafe.Add(a, _consts[91])) = uint8(mV)
	hQ = 0
	m.StepsLeft = b - 1
	Fn427(m, 919960, 10718, hQ, hQ)
	a = m.M
	b = m.StepsLeft
	ka = *(*int64)(unsafe.Add(a, uint64(y)))
	az = ka
Y:
	dW = 8
	hR = y + dW
	dX = *(*int64)(unsafe.Add(a, uint64(hR)))
	if guarded && uint64(az+dW) >= m.MaxMem || !guarded && uint64(az+dW)|(m.MemSize.Load()-uint64(az+dW+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(az+dW))) = dX
	if guarded && uint64(dX) >= m.MaxMem || !guarded && uint64(dX)|(m.MemSize.Load()-uint64(dX+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dX))) = az
	*(*int64)(unsafe.Add(a, uint64(hR))) = 290
	*(*int64)(unsafe.Add(a, uint64(y))) = 256
	m.StepsLeft = b - 1
	Fn3483(m, y)
	a = m.M
	b = m.StepsLeft
	if fc != dV {
		y = fc
		goto dk
	}
	goto i
ar:
	m.StepsLeft = b - 1
	Fn1492(m, hS)
	a = m.M
	b = m.StepsLeft
	goto as
}
func Fn16604(m *base.Module, l0 int64, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cp, k1, f, n, g, aW, k2, F, k3, c, z, eU, az, eV, aA, bu int64
	var eW, eX, eY, eZ, bv, e0, O, e1, e2, k4, aX, k5, j, k6, d, e3 int64
	var B, aY, P, e4, bw, e5, cq, cr, Z, cs, e6, ap, aq, Q, aa, k7 int64
	var C, ab, e7, ct, e8, cu, bx, e9, aB, by, bz, bA, cv, cw, cx, fa int64
	var ar, u, fb, bB, fc, cy, cz, fd, fe, ff, fg, R, cA, cB, fh, k8 int64
	var bC, bD, S, fi, fj, cC, fk, k9, bE, cD, cE, cF, cG, cH, cI, cJ int64
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, fl, cW, fm, cX int64
	var fn, cY, ac, D, fo, bF, cZ, bG, fp, c0, c1, fq, fr, fs, ft, c2 int64
	var fu, fv, fw, fx, fy, fz, fA, fB, c3, fC, c4, fD, c5, fE, ad, G int64
	var bH, fF, aZ, c6, c7, c8, c9, bI, da, db, dc, fG, dd, fH, de, fI int64
	var fJ, a0, fK, fL, df, fM, fN, fO, fP, fQ, fR, aC, dg, dh, di, dj int64
	var bJ, dk, dl, dm, fS, dn, fT, do, fU, fV, a1, fW, fX, dp, fY, fZ int64
	var f0, f1, f2, f3, ae, dq, dr, ds, dt, bK, du, dv, dw, f4, dx, f5 int64
	var dy, f6, f7, a2, f8, f9, dz, ga, gb, gc, gd, ge, gf, af, dA, dB int64
	var dC, dD, bL, dE, dF, dG, gg, dH, gh, dI, gi, gj, a3, gk, gl, dJ int64
	var gm, gn, gp, gq, gr, gs, T, dK, dL, dM, dN, bM, dO, dP, dQ, gt int64
	var dR, gu, dS, gv, gw, a4, gx, gy, dT, gz, gA, gB, gC, gD, gE, U int64
	var dU, dV, dW, dX, bN, dY, dZ, d0, gF, d1, gG, d2, gH, gI, a5, gJ int64
	var gK, d3, gL, gM, gN, gO, gP, gQ, gR, gS, gT, la, gU, bO, bP, gV int64
	var lb, gW, lc, gX, d4, gY, ld, gZ, a6, g0, g1, d5, le, lf, lg, as int64
	var bQ, a7, at, g2, H, g3, g4, g5, g6, a8, E, aD, d6, g7, g8, g9 int64
	var ha, hb, lh, o, hc, hd, li, he, hf, hg, lj, hh, hi, lk, ll, hj int64
	var hk, hl, hm, lm, ln, lo, lp, a9, hn, I, lq, aE, ho, hp, ba, aF int64
	var lr, aG, ls, p, hq, hr, lt, hs, ht, hu, lu, hv, hw, lv, lw, hx int64
	var hy, hz, hA, lx, ly, V, ag, hB, W, hC, lz, hD, d7, hE, J, lA int64
	var hF, hG, hH, hI, aH, lB, aI, lC, q, hJ, hK, lD, hL, hM, hN, lE int64
	var hO, hP, lF, lG, hQ, hR, hS, hT, lH, lI, lJ, lK, lL, lM, hU, hV int64
	var hW, hX, hY, hZ, lN, lO, aJ, h0, lP, aK, lQ, l, h1, h2, h3, h4 int64
	var h5, h6, h7, h8, h9, ia, au, lR, ah, lS, lT, ib, ic, lU, lV, lW int64
	var lX, id, lY, ai, lZ, l2, ie, ig, l3, l4, l5, l6, ih, ii, aj, d8 int64
	var ij, ak, aL, av, d9, ik, K, al, L, am, x, ea, il, im, in, y int64
	var eb, io, ip, iq, bb, bc, bR, bS, h, l7, i, ir, r, aM, bd, l8 int64
	var l9, is, it, ma, mb, mc, md, me, mf, mg, mh, ec, bT, bU, bV, iu int64
	var iv, iw, ed, ee, k, mi, mj, mk, ml, mm, mn, ix, ef, mo, mp, mq int64
	var mr, ms, mt, aN, aO, mu, mv, mw, mx, my, mz, iy, iz, iA, iB, mA int64
	var iC, A, mB, mC, bW, mD, iD, mE, iE, mF, mG, mH, mI, mJ, mK, mL int64
	var mM, mN, e, v, iF, iG, an, ao, t, mO, mP, eg, eh, aw, X, ei int64
	var iH, iI, iJ, mQ, mR, mS, mT, mU, mV, iK, iL, iM, s, iN, mW, mX int64
	var mY, mZ, ax, Y, ej, iO, iP, iQ, bX, ek, iR, m0, m1, m2, m3, m4 int64
	var m5, m6, m7, m8, m9, na, nb, iS, iT, w, iU, be, nc, nd, bY, ne int64
	var iV, bZ, nf, b0, b1, ng, iW, nh, aP, ni, nj, nk, nl, nm, nn, ay int64
	var iX, bf, b2, bg, bh, iY, bi, b3, bj, bk, bl, bm, bn, el, iZ, b4 int64
	var em, bo, bp, i0, en, N, b5 int64
	var no, eo, i1, np, nq, i2, bq, i3, i4, nr, ns, ep, i5, i6, nt, nu int32
	var nv, nw, nx, i7, i8, i9, ja, jb, ny, jc, jd, nz, nA, b6, b7, nB int32
	var b8, b9, je, nC, jf, jg, jh, ji, nD, nE, jj, jk, jl, nF, jm, eq int32
	var jn, jo, ca, jp, jq, jr, js, jt, ju, cb, er, jv, jw, jx, jy, nG int32
	var jz, jA, nH, jB, jC, cc, es, jD, et, jE, eu, jF, jG, jH, jI, ev int32
	var jJ, jK, jL, ew, jM, jN, jO, ex, jP, nI, nJ, nK, aQ, jQ, ey, jR int32
	var ez, jS, jT, jU, jV, jW, br, jX, jY, jZ, j0, aR, j1, j2, j3, j4 int32
	var aS, j5, nL, nM, bs, j6, nN, j7, nO, j8, j9, eA, nP, ka, kb, kc int32
	var kd, aT, ke, kf, kg, kh, aU, ki, kj, cd, nQ, ce, aV, cf, cg, kk int32
	var kl, eB, km, eC, eD, eE, nR, kn, ko, eF, kp, eG, eH, eI, nS, kq int32
	var kr, eJ, ks, nT, kt, ku, kv, kw, kx, eK, nU, ky, kz, kA, kB, eL int32
	var eM, nV, kC, kD, kE, kF, eN, eO, nW, ch, kG, kH, kI, nX, nY, kJ int32
	var eP, bt, eQ, nZ, kK, kL, kM, n0, n1, kN, ci, kO, kP, kQ, kR, cj int32
	var ck, eR, cl, n2, cm, kS, kT, kU, kV, eS, n3, kW, eT, kX, kY, n4 int32
	var n5, kZ, cn, k0, co int32
	_, _ = ny, nF
	cp = 0
	k1 = m.G0
	f = k1 - 208
	m.G0 = f
	n = l0 + 298
	g = f + 16
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+302)) >= 1<<48 {
		panic(oob{})
	}
	no = int32(*(*uint16)(unsafe.Add(a, uint64(l0)+300)))
	eo = int32(*(*uint16)(unsafe.Add(a, uint64(l0)+298)))
	i1 = 3
	if int32(uint32(no)>>(uint(int32(uint32(eo)>>10)&14)%32))&i1 == i1 {
		goto F
	}
	aW = l0 + base.I64_extend_i32_u(int32(uint32(eo)>>11))&7<<4
	if guarded && uint64(aW) >= m.MaxMem || !guarded && uint64(aW)|(m.MemSize.Load()-uint64(aW+330)) >= 1<<48 {
		panic(oob{})
	}
	nq = int32(*(*uint16)(unsafe.Add(a, uint64(aW)+328)))
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(f)+8)) = uint16(nq)
	k2 = *(*int64)(unsafe.Add(a, uint64(aW)+320))
	*(*int64)(unsafe.Add(a, uint64(f))) = k2
	F = f
G:
	k3 = m.G0
	c = k3 - 384
	m.G0 = c
	if guarded && uint64(F) >= m.MaxMem || !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+8)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int64)(unsafe.Add(a, uint64(F)))
	if !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+10)) >= 1<<48 {
		panic(oob{})
	}
	i2 = int32(*(*uint16)(unsafe.Add(a, uint64(F)+8)))
	bq = i2 & 32767
	if bq == 0 {
		goto o
	}
	if z < 0 {
		goto o
	}
	eU = -140737488355328
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g)+8)) = eU
	az = 0
	*(*int64)(unsafe.Add(a, uint64(g))) = az
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+64)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g)+56)) = eU
	*(*int64)(unsafe.Add(a, uint64(g)+48)) = az
	i3 = 1
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+97)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(g)+96)) = uint8(i3)
	*(*int64)(unsafe.Add(a, uint64(g)+16)) = az
	*(*int64)(unsafe.Add(a, uint64(g)+64)) = az
	*(*int64)(unsafe.Add(a, uint64(f+40))) = az
	i4 = 0
	*(*int32)(unsafe.Add(a, uint64(f+48))) = i4
	*(*int64)(unsafe.Add(a, uint64(f+88))) = az
	*(*int32)(unsafe.Add(a, uint64(f+96))) = i4
	nr = int32(*(*uint16)(unsafe.Add(a, uint64(n))))
	ns = nr | i3
	*(*uint16)(unsafe.Add(a, uint64(n))) = uint16(ns)
a:
	m.G0 = c + 384
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+113)) >= 1<<48 {
		panic(oob{})
	}
	nQ = int32(*(*uint8)(unsafe.Add(a, uint64(f)+112)))
	if nQ != 0 {
		goto H
	}
I:
	m.G0 = f + 208
	m.StepsLeft = b
	return
F:
	np = eo&64958 | 65
	*(*uint16)(unsafe.Add(a, uint64(n))) = uint16(np)
	F = 1033480
	goto G
o:
	ep = base.I32_extend16_s(i2)
	if base.B2i32(bq == 32767)&base.B2i32(z&9223372036854775807 != 0) == 0 {
		goto J
	}
	if z&4611686018427387904 == 0 {
		goto K
	}
L:
	bu = 0
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g)+16)) = bu
	nx = 1
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+97)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(g)+96)) = uint8(nx)
	*(*int64)(unsafe.Add(a, uint64(g)+64)) = bu
	eW = z << 49
	*(*int64)(unsafe.Add(a, uint64(g))) = eW
	*(*int64)(unsafe.Add(a, uint64(g)+48)) = eW
	*(*int64)(unsafe.Add(a, uint64(f+40))) = bu
	i7 = 0
	*(*int32)(unsafe.Add(a, uint64(f+48))) = i7
	*(*int64)(unsafe.Add(a, uint64(f+88))) = bu
	*(*int32)(unsafe.Add(a, uint64(f+96))) = i7
	eX = base.I64_extend_i32_u(int32(uint32(ep)>>15))<<63 | int64(uint64(z|4611686018427387904)>>15) | 9223090561878065152
	*(*int64)(unsafe.Add(a, uint64(g)+8)) = eX
	*(*int64)(unsafe.Add(a, uint64(g)+56)) = eX
	goto a
p:
	if z == 0 {
		goto M
	}
	i9 = base.B2i32(ep < 0)
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+61)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+60)) = uint8(i9)
	ja = 1
	if uint32(bq) <= uint32(ja) {
		goto N
	}
	jb = bq
O:
	eY = base.I64_clz(z)
	ny = base.B2i32(0 <= z)
	if 0 <= z {
		goto P
	}
	jc = 0
Q:
	jd = jb - jc
	if jd < 16446 {
		goto R
	}
	nz = int32(*(*uint16)(unsafe.Add(a, uint64(n))))
	nA = nz | 1024
	*(*uint16)(unsafe.Add(a, uint64(n))) = uint16(nA)
	base.MemoryFill64(m, g, int32(0), int64(112))
	goto a
J:
	if bq != 32767 {
		goto p
	}
	if z != int64(-9223372036854775807-1) {
		goto p
	}
	eV = -140737488355328
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g)+8)) = eV
	aA = 0
	*(*int64)(unsafe.Add(a, uint64(g))) = aA
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+64)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g)+56)) = eV
	*(*int64)(unsafe.Add(a, uint64(g)+48)) = aA
	i5 = 1
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+97)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(g)+96)) = uint8(i5)
	*(*int64)(unsafe.Add(a, uint64(g)+16)) = aA
	*(*int64)(unsafe.Add(a, uint64(g)+64)) = aA
	*(*int64)(unsafe.Add(a, uint64(f+40))) = aA
	i6 = 0
	*(*int32)(unsafe.Add(a, uint64(f+48))) = i6
	*(*int64)(unsafe.Add(a, uint64(f+88))) = aA
	*(*int32)(unsafe.Add(a, uint64(f+96))) = i6
	nt = int32(*(*uint16)(unsafe.Add(a, uint64(n))))
	nu = nt | i5
	*(*uint16)(unsafe.Add(a, uint64(n))) = uint16(nu)
	goto a
K:
	nv = int32(*(*uint16)(unsafe.Add(a, uint64(n))))
	nw = nv | 1
	*(*uint16)(unsafe.Add(a, uint64(n))) = uint16(nw)
	goto L
q:
	nB = int32(*(*uint16)(unsafe.Add(a, uint64(n))))
	b8 = nB & -1025
	*(*uint16)(unsafe.Add(a, uint64(n))) = uint16(b8)
	e0 = *(*int64)(unsafe.Add(a, uint64(F)))
	b9 = int32(*(*uint16)(unsafe.Add(a, uint64(F)+8)))
	je = b9 & 32767
	if je != 0 {
		goto r
	}
	if e0 != 0 {
		goto r
	}
	nC = 1
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+97)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(g)+96)) = uint8(nC)
	jf = 255
	if l1&jf == jf {
		goto S
	}
	if base.B2i32(b9&32767 == 0)&0 != 0 {
		goto T
	}
	e1 = base.I64_extend_i32_u(b9) & 32767
U:
	e2 = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c))) = e2
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = e1<<48 | base.I64_extend_i32_u(int32(uint32(b9)>>15))<<63 | e2
	k4 = *(*int64)(unsafe.Add(a, uint64(c)+8))
	aX = 0
	*(*int64)(unsafe.Add(a, uint64(f+88))) = aX
	k5 = *(*int64)(unsafe.Add(a, uint64(c)))
	*(*int64)(unsafe.Add(a, uint64(g)+64)) = aX
	*(*int64)(unsafe.Add(a, uint64(f+40))) = aX
	*(*int64)(unsafe.Add(a, uint64(g)+16)) = aX
	*(*int64)(unsafe.Add(a, uint64(g))) = k5
	*(*int64)(unsafe.Add(a, uint64(g)+8)) = k4
	*(*int64)(unsafe.Add(a, uint64(g)+48)) = aX
	*(*int64)(unsafe.Add(a, uint64(g)+56)) = 4611404543450677248
	jg = 0
	*(*int32)(unsafe.Add(a, uint64(f+48))) = jg
	*(*int32)(unsafe.Add(a, uint64(f+96))) = jg
	goto a
M:
	i8 = base.B2i32(ep < 0)
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+61)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+60)) = uint8(i8)
	bv = cp
	b6 = 0
	b7 = i8
	goto q
N:
	jb = ja
	goto O
P:
	jc = base.I32_wrap_i64(eY)
	goto Q
R:
	if 0 <= z {
		goto V
	}
	eZ = 0
W:
	bv = z << (uint(eZ) % 64)
	b6 = jd
	b7 = i9
	goto q
V:
	eZ = eY
	goto W
r:
	if e0 != 0 {
		goto X
	}
	jh = b8
Y:
	if je != 0 {
		goto Z
	}
	ji = jh
aa:
	nD = ji | 32
	*(*uint16)(unsafe.Add(a, uint64(n))) = uint16(nD)
	j = c - -64
	k6 = m.G0
	d = k6 - 592
	m.G0 = d
	if b6 < 16382 {
		goto ab
	}
	B = 0
	if guarded && uint64(d+568) >= m.MaxMem || !guarded && uint64(d+568)|(m.MemSize.Load()-uint64(d+568+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+568))) = B
	if guarded && uint64(d+560) >= m.MaxMem || !guarded && uint64(d+560)|(m.MemSize.Load()-uint64(d+560+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+560))) = B
	if guarded && uint64(d+552) >= m.MaxMem || !guarded && uint64(d+552)|(m.MemSize.Load()-uint64(d+552+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+552))) = B
	aY = d + 544
	if guarded && uint64(aY) >= m.MaxMem || !guarded && uint64(aY)|(m.MemSize.Load()-uint64(aY+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aY))) = bv
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+544)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+536)) = B
	*(*int64)(unsafe.Add(a, uint64(d)+528)) = B
	*(*int64)(unsafe.Add(a, uint64(d)+520)) = B
	*(*int64)(unsafe.Add(a, uint64(d)+512)) = B
	jj = b6 - 126
	P = aY + base.I64_extend_i32_s(0-int32(uint32(jj)>>3)&24)
	if guarded && uint64(P) >= m.MaxMem || !guarded && uint64(P)|(m.MemSize.Load()-uint64(P+24)) >= 1<<48 {
		panic(oob{})
	}
	e4 = *(*int64)(unsafe.Add(a, uint64(P)+16))
	jk = 63
	jl = jj & jk
	bw = base.I64_extend_i32_u(jl)
	e5 = *(*int64)(unsafe.Add(a, uint64(P+8)))
	cq = 1
	cr = base.I64_extend_i32_u(jl ^ jk)
	Z = e4<<(uint(bw)%64) | int64(uint64(int64(uint64(e5)>>(uint(cq)%64)))>>(uint(cr)%64))
	cs = Z - 3958705157555305932
	e6 = *(*int64)(unsafe.Add(a, uint64(P)))
	ap = e5<<(uint(bw)%64) | int64(uint64(int64(uint64(e6)>>(uint(cq)%64)))>>(uint(cr)%64))
	aq = ap + -4611686018427387904
	Q = cs + base.I64_extend_i32_u(base.B2i32(uint64(aq) < uint64(ap)))
	aa = e6 << (uint(bw) % 64)
	if !guarded && uint64(P)|(m.MemSize.Load()-uint64(P+32)) >= 1<<48 {
		panic(oob{})
	}
	k7 = *(*int64)(unsafe.Add(a, uint64(P)+24))
	C = k7<<(uint(bw)%64) | int64(uint64(int64(uint64(e4)>>(uint(cq)%64)))>>(uint(cr)%64))
	ab = base.I64_extend_i32_u(base.B2i32(uint64(Q) < uint64(cs))) + (C + base.I64_extend_i32_u(base.B2i32(uint64(cs) < uint64(Z))))
	if ab != B {
		goto ac
	}
	e7 = base.I64_clz(Q) - -64
ad:
	if aq != 0 {
		goto ae
	}
	ct = base.I64_clz(aa) - -64
af:
	e8 = ct + 128
	nF = base.B2i32(ab|Q != 0)
	if ab|Q != 0 {
		goto ag
	}
	cu = e8
ah:
	jm = base.B2i32(63 < uint64(cu))
	if ab|Q != 0 {
		goto ai
	}
	bx = base.I64_extend_i32_u(base.B2i32(uint64(e8) < uint64(ct)))
aj:
	e9 = 0
	if bx == e9 {
		goto ak
	}
	eq = base.B2i32(bx != e9)
al:
	aB = B - base.I64_extend_i32_u(eq)
	by = 0
	bz = 63 - cu
	bA = by - (bx + base.I64_extend_i32_u(jm))
	if bA == by {
		goto am
	}
	jn = base.B2i32(bA != by)
an:
	if eq != 0 {
		goto ao
	}
	jo = jn
ap:
	ca = base.B2i32(Q|aa|(aq|ab) == B) | jo
	if ca != 0 {
		goto aq
	}
	cv = Q
ar:
	if ca != 0 {
		goto as
	}
	cw = aq
at:
	if ca != 0 {
		goto au
	}
	cx = aa
av:
	if ca != 0 {
		ad = cw
		G = cx
		bH = cv
		goto s
	}
	if bz^255|aB|(bA|aB) == 0 {
		ad = cw
		G = cx
		bH = cv
		goto s
	}
	*(*int64)(unsafe.Add(a, uint64(d+488))) = aq
	fa = d + 480
	*(*int64)(unsafe.Add(a, uint64(fa))) = aa
	*(*int64)(unsafe.Add(a, uint64(d+496))) = Q
	*(*int64)(unsafe.Add(a, uint64(d+504))) = ab
	ar = 0
	*(*int64)(unsafe.Add(a, uint64(d)+472)) = ar
	*(*int64)(unsafe.Add(a, uint64(d)+464)) = ar
	*(*int64)(unsafe.Add(a, uint64(d)+456)) = ar
	*(*int64)(unsafe.Add(a, uint64(d)+448)) = ar
	jp = 255 - base.I32_wrap_i64(bz)
	u = fa + base.I64_extend_i32_s(0-int32(uint32(jp)>>3)&24)
	if guarded && uint64(u+8) >= m.MaxMem || !guarded && uint64(u+8)|(m.MemSize.Load()-uint64(u+8+8)) >= 1<<48 {
		panic(oob{})
	}
	fb = *(*int64)(unsafe.Add(a, uint64(u+8)))
	jq = 63
	jr = jp & jq
	bB = base.I64_extend_i32_u(jr)
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+8)) >= 1<<48 {
		panic(oob{})
	}
	fc = *(*int64)(unsafe.Add(a, uint64(u)))
	cy = 1
	cz = base.I64_extend_i32_u(jr ^ jq)
	fd = fb<<(uint(bB)%64) | int64(uint64(int64(uint64(fc)>>(uint(cy)%64)))>>(uint(cz)%64))
	if !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+24)) >= 1<<48 {
		panic(oob{})
	}
	fe = *(*int64)(unsafe.Add(a, uint64(u)+16))
	ff = fe<<(uint(bB)%64) | int64(uint64(int64(uint64(fb)>>(uint(cy)%64)))>>(uint(cz)%64))
	fg = fc << (uint(bB) % 64)
	R = bz + cy
	cA = bA + base.I64_extend_i32_u(base.B2i32(R == ar))
	cB = aB + base.I64_extend_i32_u(base.B2i32(R|cA == ar))
	fh = aB + base.I64_extend_i32_u(base.B2i32(uint64(cB) < uint64(aB)))
	if R|cB|(cA|fh) != ar {
		goto aw
	}
	c3 = fd
	fC = ff
	c4 = fg
	fD = cp
ax:
	c5 = 1
	fE = 63
	ad = c3<<(uint(c5)%64) | int64(uint64(c4)>>(uint(fE)%64))
	G = fD | c4<<(uint(c5)%64)
	bH = fC<<(uint(c5)%64) | int64(uint64(c3)>>(uint(fE)%64))
s:
	fF = d + 352
	aZ = 0
	if G|ad == aZ {
		goto ay
	}
	c7 = G
	c9 = ad
	da = -7917410315110611863
	dc = 1
	dd = aZ
	de = aZ
	c6 = c7
	c8 = c9
	bI = da
	db = dc
	fG = dd
	fH = de
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = 63
	fJ = 0
	a0 = 1
	fK = fJ - c6&a0
	fL = bI & fK
	df = fL + fH
	fM = fG + fK&db + base.I64_extend_i32_u(base.B2i32(uint64(df) < uint64(fL)))
	fN = c8<<(uint(fI)%64) | int64(uint64(c6)>>(uint(a0)%64))
	fO = int64(uint64(c8) >> (uint(a0) % 64))
	if fN|fO != fJ {
		c7 = fN
		c9 = fO
		da = bI << (uint(a0) % 64)
		dc = int64(uint64(bI)>>(uint(fI)%64)) | db<<(uint(a0)%64)
		dd = fM
		de = df
		c6 = c7
		c8 = c9
		bI = da
		db = dc
		fG = dd
		fH = de
		goto az
	}
	fP = fM
	fQ = df
aA:
	*(*int64)(unsafe.Add(a, uint64(fF))) = fQ
	*(*int64)(unsafe.Add(a, uint64(fF)+8)) = fP
	fR = d + 368
	aC = 0
	if bH|d == aC {
		goto aB
	}
	dh = bH
	dj = d
	dk = aC
	dm = int64(-9223372036854775807 - 1)
	dn = aC
	do = aC
	dg = dh
	di = dj
	bJ = dk
	dl = dm
	fS = dn
	fT = do
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fU = 63
	fV = 0
	a1 = 1
	fW = fV - dg&a1
	fX = bJ & fW
	dp = fX + fT
	fY = fS + fW&dl + base.I64_extend_i32_u(base.B2i32(uint64(dp) < uint64(fX)))
	fZ = di<<(uint(fU)%64) | int64(uint64(dg)>>(uint(a1)%64))
	f0 = int64(uint64(di) >> (uint(a1) % 64))
	if fZ|f0 != fV {
		dh = fZ
		dj = f0
		dk = bJ << (uint(a1) % 64)
		dm = int64(uint64(bJ)>>(uint(fU)%64)) | dl<<(uint(a1)%64)
		dn = fY
		do = dp
		dg = dh
		di = dj
		bJ = dk
		dl = dm
		fS = dn
		fT = do
		goto aC
	}
	f1 = fY
	f2 = dp
aD:
	*(*int64)(unsafe.Add(a, uint64(fR))) = f2
	*(*int64)(unsafe.Add(a, uint64(fR)+8)) = f1
	f3 = d + 288
	ae = 0
	if G|ae == ae {
		goto aE
	}
	dr = G
	dt = ae
	du = int64(-9223372036854775807 - 1)
	dw = ae
	dx = ae
	dy = ae
	dq = dr
	ds = dt
	bK = du
	dv = dw
	f4 = dx
	f5 = dy
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f6 = 63
	f7 = 0
	a2 = 1
	f8 = f7 - dq&a2
	f9 = bK & f8
	dz = f9 + f5
	ga = f4 + f8&dv + base.I64_extend_i32_u(base.B2i32(uint64(dz) < uint64(f9)))
	gb = ds<<(uint(f6)%64) | int64(uint64(dq)>>(uint(a2)%64))
	gc = int64(uint64(ds) >> (uint(a2) % 64))
	if gb|gc != f7 {
		dr = gb
		dt = gc
		du = bK << (uint(a2) % 64)
		dw = int64(uint64(bK)>>(uint(f6)%64)) | dv<<(uint(a2)%64)
		dx = ga
		dy = dz
		dq = dr
		ds = dt
		bK = du
		dv = dw
		f4 = dx
		f5 = dy
		goto aF
	}
	gd = ga
	ge = dz
aG:
	*(*int64)(unsafe.Add(a, uint64(f3))) = ge
	*(*int64)(unsafe.Add(a, uint64(f3)+8)) = gd
	gf = d + 320
	af = 0
	if ad|af == af {
		goto aH
	}
	dB = ad
	dD = af
	dE = int64(-9223372036854775807 - 1)
	dG = af
	dH = af
	dI = af
	dA = dB
	dC = dD
	bL = dE
	dF = dG
	gg = dH
	gh = dI
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = 63
	gj = 0
	a3 = 1
	gk = gj - dA&a3
	gl = bL & gk
	dJ = gl + gh
	gm = gg + gk&dF + base.I64_extend_i32_u(base.B2i32(uint64(dJ) < uint64(gl)))
	gn = dC<<(uint(gi)%64) | int64(uint64(dA)>>(uint(a3)%64))
	gp = int64(uint64(dC) >> (uint(a3) % 64))
	if gn|gp != gj {
		dB = gn
		dD = gp
		dE = bL << (uint(a3) % 64)
		dG = int64(uint64(bL)>>(uint(gi)%64)) | dF<<(uint(a3)%64)
		dH = gm
		dI = dJ
		dA = dB
		dC = dD
		bL = dE
		dF = dG
		gg = dH
		gh = dI
		goto aI
	}
	gq = gm
	gr = dJ
aJ:
	*(*int64)(unsafe.Add(a, uint64(gf))) = gr
	*(*int64)(unsafe.Add(a, uint64(gf)+8)) = gq
	gs = d + 304
	T = 0
	if G|T == T {
		goto aK
	}
	dL = G
	dN = T
	dO = T
	dQ = T
	dR = T
	dS = T
	dK = dL
	dM = dN
	bM = dO
	dP = dQ
	gt = dR
	gu = dS
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gv = 63
	gw = 0
	a4 = 1
	gx = gw - dK&a4
	gy = bM & gx
	dT = gy + gu
	gz = gt + gx&dP + base.I64_extend_i32_u(base.B2i32(uint64(dT) < uint64(gy)))
	gA = dM<<(uint(gv)%64) | int64(uint64(dK)>>(uint(a4)%64))
	gB = int64(uint64(dM) >> (uint(a4) % 64))
	if gA|gB != gw {
		dL = gA
		dN = gB
		dO = bM << (uint(a4) % 64)
		dQ = int64(uint64(bM)>>(uint(gv)%64)) | dP<<(uint(a4)%64)
		dR = gz
		dS = dT
		dK = dL
		dM = dN
		bM = dO
		dP = dQ
		gt = dR
		gu = dS
		goto aL
	}
	gC = gz
	gD = dT
aM:
	*(*int64)(unsafe.Add(a, uint64(gs))) = gD
	*(*int64)(unsafe.Add(a, uint64(gs)+8)) = gC
	gE = d + 336
	U = 0
	if ad|U == U {
		goto aN
	}
	dV = ad
	dX = U
	dY = U
	d0 = U
	d1 = U
	d2 = U
	dU = dV
	dW = dX
	bN = dY
	dZ = d0
	gF = d1
	gG = d2
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gH = 63
	gI = 0
	a5 = 1
	gJ = gI - dU&a5
	gK = bN & gJ
	d3 = gK + gG
	gL = gF + gJ&dZ + base.I64_extend_i32_u(base.B2i32(uint64(d3) < uint64(gK)))
	gM = dW<<(uint(gH)%64) | int64(uint64(dU)>>(uint(a5)%64))
	gN = int64(uint64(dW) >> (uint(a5) % 64))
	if gM|gN != gI {
		dV = gM
		dX = gN
		dY = bN << (uint(a5) % 64)
		d0 = int64(uint64(bN)>>(uint(gH)%64)) | dZ<<(uint(a5)%64)
		d1 = gL
		d2 = d3
		dU = dV
		dW = dX
		bN = dY
		dZ = d0
		gF = d1
		gG = d2
		goto aO
	}
	gO = gL
	gP = d3
aP:
	*(*int64)(unsafe.Add(a, uint64(gE))) = gP
	*(*int64)(unsafe.Add(a, uint64(gE)+8)) = gO
	gQ = *(*int64)(unsafe.Add(a, uint64(d)+304))
	gR = aa - gQ
	gS = *(*int64)(unsafe.Add(a, uint64(d)+288))
	gT = *(*int64)(unsafe.Add(a, uint64(d)+336))
	la = *(*int64)(unsafe.Add(a, uint64(d)+312))
	gU = gT + la
	bO = gS + gU
	jt = base.B2i32(uint64(aa) < uint64(gQ))
	bP = ap - bO - base.I64_extend_i32_u(jt)
	if bP == ap {
		goto aQ
	}
	ju = base.B2i32(uint64(ap) < uint64(bP))
aR:
	gV = *(*int64)(unsafe.Add(a, uint64(d)+320))
	lb = *(*int64)(unsafe.Add(a, uint64(d)+344))
	gW = lb + base.I64_extend_i32_u(base.B2i32(uint64(gU) < uint64(gT)))
	lc = *(*int64)(unsafe.Add(a, uint64(d)+296))
	gX = gW + (lc + base.I64_extend_i32_u(base.B2i32(uint64(bO) < uint64(gS))))
	d4 = gV + gX
	gY = *(*int64)(unsafe.Add(a, uint64(d)+352))
	ld = *(*int64)(unsafe.Add(a, uint64(d)+368))
	gZ = gY + ld
	a6 = d4 + gZ
	g0 = Z - a6
	if bO == ap {
		goto aS
	}
	cb = base.B2i32(uint64(ap) < uint64(bO))
aT:
	g1 = base.I64_extend_i32_u(cb)
	d5 = g0 - g1
	le = *(*int64)(unsafe.Add(a, uint64(d)+328))
	lf = *(*int64)(unsafe.Add(a, uint64(d)+360))
	lg = *(*int64)(unsafe.Add(a, uint64(d)+376))
	as = base.I64_extend_i32_u(base.B2i32(uint64(a6) < uint64(d4))) + (base.I64_extend_i32_u(base.B2i32(uint64(d4) < uint64(gV))) + (le + base.I64_extend_i32_u(base.B2i32(uint64(gX) < uint64(gW)))) + (base.I64_extend_i32_u(base.B2i32(uint64(gZ) < uint64(gY))) + (lf + lg)))
	er = base.B2i32(uint64(Z) < uint64(a6))
	bQ = C - as - base.I64_extend_i32_u(er) - base.I64_extend_i32_u(base.B2i32(uint64(g0) < uint64(g1)))
	if bQ == C {
		goto aU
	}
	jv = base.B2i32(uint64(C) < uint64(bQ))
aV:
	if d5^Z|(bQ^C) == 0 {
		goto aW
	}
	jw = jv
aX:
	a7 = base.I64_extend_i32_u(jw)
	at = 0 - a7
	g2 = gR ^ at
	H = g2 + a7
	g3 = at ^ d5
	g4 = g3 + a7
	jx = base.B2i32(uint64(g2) < uint64(at))
	g5 = at ^ bP
	if bP == 0 {
		goto aY
	}
	jy = base.B2i32(uint64(g5) < uint64(at))
aZ:
	g6 = base.I64_extend_i32_u(jy)
	a8 = g4 - g6
	E = a7 + g5 - base.I64_extend_i32_u(jx)
	aD = at ^ bQ + a7 - base.I64_extend_i32_u(base.B2i32(uint64(g3) < uint64(at))) - base.I64_extend_i32_u(base.B2i32(uint64(g4) < uint64(g6)))
	if H|a8|(E|aD) == 0 {
		goto a0
	}
	nH = base.I32_wrap_i64(G) & 3
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+588)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d)+587)) = uint8(nH)
	if as == C {
		goto a1
	}
	jB = base.B2i32(uint64(C) < uint64(as))
a2:
	if a6^Z|(as^C) == 0 {
		goto a3
	}
	jC = jB
a4:
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+589)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d)+588)) = uint8(jC)
	g7 = 0
	if aD != g7 {
		goto a5
	}
	g8 = base.I64_clz(a8) - -64
a6:
	if E != 0 {
		goto a7
	}
	g9 = base.I64_clz(H) - -64
a8:
	if aD|a8 != 0 {
		goto a9
	}
	ha = g9 + 128
ba:
	cc = base.I32_wrap_i64(ha)
	es = cc ^ 255
	if uint32(es) <= 111 {
		goto bb
	}
	a9 = 0
	*(*int64)(unsafe.Add(a, uint64(d)+168)) = a9
	*(*int64)(unsafe.Add(a, uint64(d)+160)) = a9
	*(*int64)(unsafe.Add(a, uint64(d)+152)) = a9
	*(*int64)(unsafe.Add(a, uint64(d)+144)) = a9
	*(*int64)(unsafe.Add(a, uint64(d)+112)) = H
	*(*int64)(unsafe.Add(a, uint64(d)+120)) = E
	*(*int64)(unsafe.Add(a, uint64(d)+128)) = a8
	*(*int64)(unsafe.Add(a, uint64(d)+136)) = aD
	hn = d + 96
	eu = (-113 - cc) & 255
	jF = int32(uint32(eu)>>3) & 24
	I = base.I64_extend_i32_u(jF) + (d + 112)
	if guarded && uint64(I) >= m.MaxMem || !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+8)) >= 1<<48 {
		panic(oob{})
	}
	lq = *(*int64)(unsafe.Add(a, uint64(I)))
	jG = 63
	jH = eu & jG
	aE = base.I64_extend_i32_u(jH)
	if !guarded && uint64(I+8)|(m.MemSize.Load()-uint64(I+8+8)) >= 1<<48 {
		panic(oob{})
	}
	ho = *(*int64)(unsafe.Add(a, uint64(I+8)))
	hp = 1
	ba = base.I64_extend_i32_u(jH ^ jG)
	aF = int64(uint64(lq)>>(uint(aE)%64)) | ho<<(uint(hp)%64)<<(uint(ba)%64)
	if !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+24)) >= 1<<48 {
		panic(oob{})
	}
	lr = *(*int64)(unsafe.Add(a, uint64(I)+16))
	aG = lr<<(uint(hp)%64)<<(uint(ba)%64) | int64(uint64(ho)>>(uint(aE)%64))
	ls = m.G0
	p = ls - 32
	m.G0 = p
	if aF|aG == a9 {
		goto bc
	}
	if aG != 0 {
		goto bd
	}
	hr = base.I64_clz(aF) - -64
be:
	jI = base.I32_wrap_i64(hr)
	ev = jI ^ 127
	if 113 <= uint32(ev) {
		goto bf
	}
	m.StepsLeft = b - 1
	Fn18167(m, p, aF, aG, (112-ev)&127)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+8)) >= 1<<48 {
		panic(oob{})
	}
	lv = *(*int64)(unsafe.Add(a, uint64(p)))
	if !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+16)) >= 1<<48 {
		panic(oob{})
	}
	lw = *(*int64)(unsafe.Add(a, uint64(p)+8))
	hx = lv
	hy = lw ^ 281474976710656
bg:
	hz = hx
	hA = hy + base.I64_extend_i32_u(ev)<<48 + 4611404543450677248
bh:
	*(*int64)(unsafe.Add(a, uint64(hn))) = hz
	*(*int64)(unsafe.Add(a, uint64(hn)+8)) = hA
	m.G0 = p + 32
	lx = *(*int64)(unsafe.Add(a, uint64(d)+96))
	ly = *(*int64)(unsafe.Add(a, uint64(d)+104))
	V = 0
	m.StepsLeft = b - 1
	Fn18158(m, d+80, lx, ly, V, 4579879346059083776)
	a = m.M
	b = m.StepsLeft
	ag = -1
	*(*int64)(unsafe.Add(a, uint64(d+232))) = ag
	*(*int64)(unsafe.Add(a, uint64(d+224))) = ag
	*(*int64)(unsafe.Add(a, uint64(d+216))) = ag
	hB = d + 208
	*(*int64)(unsafe.Add(a, uint64(hB))) = ag
	*(*int64)(unsafe.Add(a, uint64(d)+200)) = V
	*(*int64)(unsafe.Add(a, uint64(d)+192)) = V
	*(*int64)(unsafe.Add(a, uint64(d)+184)) = V
	*(*int64)(unsafe.Add(a, uint64(d)+176)) = V
	*(*int64)(unsafe.Add(a, uint64(d)+72)) = V
	*(*int64)(unsafe.Add(a, uint64(d)+64)) = V
	*(*int64)(unsafe.Add(a, uint64(d)+56)) = V
	*(*int64)(unsafe.Add(a, uint64(d)+48)) = V
	jK = 0
	W = hB + base.I64_extend_i32_s(jK-jF)
	if guarded && uint64(W) >= m.MaxMem || !guarded && uint64(W)|(m.MemSize.Load()-uint64(W+8)) >= 1<<48 {
		panic(oob{})
	}
	hC = *(*int64)(unsafe.Add(a, uint64(W)))
	*(*int64)(unsafe.Add(a, uint64(d)+16)) = H & (hC<<(uint(aE)%64) ^ ag)
	if !guarded && uint64(W)|(m.MemSize.Load()-uint64(W+32)) >= 1<<48 {
		panic(oob{})
	}
	lz = *(*int64)(unsafe.Add(a, uint64(W)+24))
	hD = *(*int64)(unsafe.Add(a, uint64(W)+16))
	d7 = 1
	*(*int64)(unsafe.Add(a, uint64(d)+40)) = aD & (lz<<(uint(aE)%64) | int64(uint64(int64(uint64(hD)>>(uint(d7)%64)))>>(uint(ba)%64)) ^ ag)
	hE = *(*int64)(unsafe.Add(a, uint64(W)+8))
	*(*int64)(unsafe.Add(a, uint64(d)+32)) = a8 & (hD<<(uint(aE)%64) | int64(uint64(int64(uint64(hE)>>(uint(d7)%64)))>>(uint(ba)%64)) ^ ag)
	*(*int64)(unsafe.Add(a, uint64(d)+24)) = E & (hE<<(uint(aE)%64) | int64(uint64(int64(uint64(hC)>>(uint(d7)%64)))>>(uint(ba)%64)) ^ ag)
	if 120 < uint32(eu) {
		goto bi
	}
	jL = jK
bj:
	ew = jL & 255
	J = base.I64_extend_i32_u(int32(uint32(ew)>>3)&24) + (d + 16)
	if guarded && uint64(J) >= m.MaxMem || !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+8)) >= 1<<48 {
		panic(oob{})
	}
	lA = *(*int64)(unsafe.Add(a, uint64(J)))
	jM = 63
	jN = ew & jM
	hF = base.I64_extend_i32_u(jN)
	if !guarded && uint64(J+8)|(m.MemSize.Load()-uint64(J+8+8)) >= 1<<48 {
		panic(oob{})
	}
	hG = *(*int64)(unsafe.Add(a, uint64(J+8)))
	hH = 1
	hI = base.I64_extend_i32_u(jN ^ jM)
	aH = int64(uint64(lA)>>(uint(hF)%64)) | hG<<(uint(hH)%64)<<(uint(hI)%64)
	if !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+24)) >= 1<<48 {
		panic(oob{})
	}
	lB = *(*int64)(unsafe.Add(a, uint64(J)+16))
	aI = lB<<(uint(hH)%64)<<(uint(hI)%64) | int64(uint64(hG)>>(uint(hF)%64))
	lC = m.G0
	q = lC - 32
	m.G0 = q
	if aH|aI == 0 {
		goto bk
	}
	if aI != 0 {
		goto bl
	}
	hK = base.I64_clz(aH) - -64
bm:
	jO = base.I32_wrap_i64(hK)
	ex = jO ^ 127
	if 113 <= uint32(ex) {
		goto bn
	}
	m.StepsLeft = b - 1
	Fn18167(m, q, aH, aI, (112-ex)&127)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+8)) >= 1<<48 {
		panic(oob{})
	}
	lF = *(*int64)(unsafe.Add(a, uint64(q)))
	if !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+16)) >= 1<<48 {
		panic(oob{})
	}
	lG = *(*int64)(unsafe.Add(a, uint64(q)+8))
	hQ = lF
	hR = lG ^ 281474976710656
bo:
	hS = hQ
	hT = hR + base.I64_extend_i32_u(ex)<<48 + 4611404543450677248
bp:
	*(*int64)(unsafe.Add(a, uint64(d))) = hS
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = hT
	m.G0 = q + 32
	lH = *(*int64)(unsafe.Add(a, uint64(d)))
	lI = *(*int64)(unsafe.Add(a, uint64(d)+8))
	m.StepsLeft = b - 1
	Fn16615(m, d+240, lH, lI, ew-es)
	a = m.M
	b = m.StepsLeft
	lJ = *(*int64)(unsafe.Add(a, uint64(d)+80))
	lK = *(*int64)(unsafe.Add(a, uint64(d)+248))
	lL = *(*int64)(unsafe.Add(a, uint64(d)+240))
	lM = *(*int64)(unsafe.Add(a, uint64(d)+88))
	hU = lL
	hV = lK
	hW = lJ
	hX = lM
bq:
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(j)+16)) = hU
	*(*int64)(unsafe.Add(a, uint64(j))) = hW
	nI = int32(*(*uint8)(unsafe.Add(a, uint64(d)+587)))
	if !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+38)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(j)+37)) = uint8(nI)
	nJ = int32(*(*uint8)(unsafe.Add(a, uint64(d)+588)))
	*(*uint8)(unsafe.Add(a, uint64(j)+36)) = uint8(nJ)
	*(*int32)(unsafe.Add(a, uint64(j)+32)) = 63 - cc
	*(*int64)(unsafe.Add(a, uint64(j)+24)) = hV
	*(*int64)(unsafe.Add(a, uint64(j)+8)) = hX
t:
	m.G0 = d + 592
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+72)) >= 1<<48 {
		panic(oob{})
	}
	hY = *(*int64)(unsafe.Add(a, uint64(c)+64))
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+80)) >= 1<<48 {
		panic(oob{})
	}
	hZ = *(*int64)(unsafe.Add(a, uint64(c)+72))
	m.StepsLeft = b - 1
	Fn18158(m, c+16, hY, hZ, hY, hZ)
	a = m.M
	b = m.StepsLeft
	lN = *(*int64)(unsafe.Add(a, uint64(c)+16))
	lO = *(*int64)(unsafe.Add(a, uint64(c)+24))
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+100)) >= 1<<48 {
		panic(oob{})
	}
	nK = *(*int32)(unsafe.Add(a, uint64(c)+96))
	m.StepsLeft = b - 1
	Fn16615(m, c+32, lN, lO, nK<<1)
	a = m.M
	b = m.StepsLeft
	aJ = c + 112
	h0 = *(*int64)(unsafe.Add(a, uint64(c)+32))
	lP = *(*int64)(unsafe.Add(a, uint64(c)+40))
	aK = 0
	lQ = m.G0
	l = lQ - 128
	m.G0 = l
	h1 = lP ^ int64(-9223372036854775807-1)
	h2 = 4611404543450677248
	h3 = aK
	h4 = aK
	h5 = aK
	h6 = h2
	h7 = aK
	h8 = aK
	h9 = aK
	ia = h2
	aQ = 3
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = l + 112
	jQ = aQ - 1
	ey = aQ * jQ
	lR = m.G0
	ah = lR - 16
	m.G0 = ah
	if ey == 0 {
		goto bs
	}
	jR = base.I32_clz(ey) ^ 31
	m.StepsLeft = b - 1
	Fn18167(m, ah, base.I64_extend_i32_u(ey), 0, 112-jR)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(ah) >= m.MaxMem || !guarded && uint64(ah)|(m.MemSize.Load()-uint64(ah+16)) >= 1<<48 {
		panic(oob{})
	}
	lS = *(*int64)(unsafe.Add(a, uint64(ah)+8))
	lT = *(*int64)(unsafe.Add(a, uint64(ah)))
	ib = lS ^ 281474976710656 + base.I64_extend_i32_u(jR)<<48 + 4611404543450677248
	ic = lT
bt:
	if guarded && uint64(au) >= m.MaxMem || !guarded && uint64(au)|(m.MemSize.Load()-uint64(au+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(au))) = ic
	if !guarded && uint64(au)|(m.MemSize.Load()-uint64(au+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(au)+8)) = ib
	m.G0 = ah + 16
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+120)) >= 1<<48 {
		panic(oob{})
	}
	lU = *(*int64)(unsafe.Add(a, uint64(l)+112))
	lV = *(*int64)(unsafe.Add(a, uint64(l)+120))
	m.StepsLeft = b - 1
	Fn18157(m, l+80, h0, h1, lU, lV)
	a = m.M
	b = m.StepsLeft
	lW = *(*int64)(unsafe.Add(a, uint64(l)+80))
	lX = *(*int64)(unsafe.Add(a, uint64(l)+88))
	m.StepsLeft = b - 1
	Fn18158(m, l+48, h9, ia, lW, lX)
	a = m.M
	b = m.StepsLeft
	id = l + 96
	ez = (aQ - 2) * jQ
	lY = m.G0
	ai = lY - 16
	m.G0 = ai
	if ez == 0 {
		goto bu
	}
	jS = base.I32_clz(ez) ^ 31
	m.StepsLeft = b - 1
	Fn18167(m, ai, base.I64_extend_i32_u(ez), 0, 112-jS)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(ai) >= m.MaxMem || !guarded && uint64(ai)|(m.MemSize.Load()-uint64(ai+16)) >= 1<<48 {
		panic(oob{})
	}
	lZ = *(*int64)(unsafe.Add(a, uint64(ai)+8))
	l2 = *(*int64)(unsafe.Add(a, uint64(ai)))
	ie = lZ ^ 281474976710656 + base.I64_extend_i32_u(jS)<<48 + 4611404543450677248
	ig = l2
bv:
	*(*int64)(unsafe.Add(a, uint64(id))) = ig
	*(*int64)(unsafe.Add(a, uint64(id)+8)) = ie
	m.G0 = ai + 16
	l3 = *(*int64)(unsafe.Add(a, uint64(l)+96))
	l4 = *(*int64)(unsafe.Add(a, uint64(l)+104))
	m.StepsLeft = b - 1
	Fn18157(m, l - -64, h0, h1, l3, l4)
	a = m.M
	b = m.StepsLeft
	l5 = *(*int64)(unsafe.Add(a, uint64(l)+64))
	l6 = *(*int64)(unsafe.Add(a, uint64(l)+72))
	m.StepsLeft = b - 1
	Fn18158(m, l+32, h7, h6, l5, l6)
	a = m.M
	b = m.StepsLeft
	ih = *(*int64)(unsafe.Add(a, uint64(l)+48))
	ii = *(*int64)(unsafe.Add(a, uint64(l)+56))
	m.StepsLeft = b - 1
	Fn18160(m, l+16, h8, h3, ih, ii)
	a = m.M
	b = m.StepsLeft
	aj = *(*int64)(unsafe.Add(a, uint64(l)+32))
	d8 = *(*int64)(unsafe.Add(a, uint64(l)+40))
	m.StepsLeft = b - 1
	Fn18160(m, l, h4, h5, aj, d8)
	a = m.M
	b = m.StepsLeft
	ij = 9223372036854775807
	ak = d8 & ij
	aL = 0
	av = 4576220171361845248
	d9 = ak & ij
	ik = 9223090561878065152
	if d9 == ik {
		goto bw
	}
	jT = base.B2i32(uint64(ik) < uint64(d9))
bx:
	if jT != 0 {
		jW = 1
		goto u
	}
	if aj|aL|(d9|4576220171361845248) == 0 {
		goto by
	}
	if 0 <= ak&av {
		goto bz
	}
	if ak == av {
		goto bA
	}
	jV = base.B2i32(av < ak)
bB:
	if jV == 0 {
		goto bC
	}
	br = -1
b:
	K = *(*int64)(unsafe.Add(a, uint64(l)+8))
	al = *(*int64)(unsafe.Add(a, uint64(l)))
	L = *(*int64)(unsafe.Add(a, uint64(l)+24))
	am = *(*int64)(unsafe.Add(a, uint64(l)+16))
	if br < 0 {
		goto bD
	}
	if base.B2i32(aQ == 65) == 0 {
		h3 = L
		h4 = al
		h5 = K
		h6 = d8
		h7 = aj
		h8 = am
		h9 = ih
		ia = ii
		aQ = aQ + 2
		goto br
	}
bD:
	x = 0
	ea = K & 9223372036854775807
	il = 9223090561878065152
	if ea == il {
		goto bE
	}
	jX = base.B2i32(uint64(il) < uint64(ea))
bF:
	if jX != 0 {
		j0 = 1
		goto v
	}
	if al|x|(ea|0) == 0 {
		goto bG
	}
	if 0 <= K&x {
		goto bH
	}
	if K == x {
		goto bI
	}
	jZ = base.B2i32(x < K)
bJ:
	if jZ == 0 {
		goto bK
	}
	aR = -1
c:
	if aR != 0 {
		goto bL
	}
	im = -4668262488746229760
bM:
	if !guarded && uint64(aJ)|(m.MemSize.Load()-uint64(aJ+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aJ)+24)) = im
	if aR != 0 {
		goto bN
	}
	in = 0
bO:
	*(*int64)(unsafe.Add(a, uint64(aJ)+16)) = in
	y = 0
	eb = L & 9223372036854775807
	io = 9223090561878065152
	if eb == io {
		goto bP
	}
	j1 = base.B2i32(uint64(io) < uint64(eb))
bQ:
	if j1 != 0 {
		j4 = 1
		goto w
	}
	if am|y|(eb|0) == 0 {
		goto bR
	}
	if 0 <= L&y {
		goto bS
	}
	if L == y {
		goto bT
	}
	j3 = base.B2i32(y < L)
bU:
	if j3 == 0 {
		goto bV
	}
	aS = -1
d:
	if aS != 0 {
		goto bW
	}
	ip = -4668262488746229760
bX:
	*(*int64)(unsafe.Add(a, uint64(aJ)+8)) = ip
	if aS != 0 {
		goto bY
	}
	iq = 0
bZ:
	*(*int64)(unsafe.Add(a, uint64(aJ))) = iq
	m.G0 = l + 128
	bb = *(*int64)(unsafe.Add(a, uint64(c)+136))
	bc = *(*int64)(unsafe.Add(a, uint64(c)+128))
	bR = *(*int64)(unsafe.Add(a, uint64(c)+120))
	bS = *(*int64)(unsafe.Add(a, uint64(c)+112))
	j5 = l1 & 255
	if j5 != 242 {
		goto b0
	}
	j8 = 1
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+97)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(g)+96)) = uint8(j8)
	mN = m.G0
	e = mN - 480
	m.G0 = e
	v = c - -64
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+32)) >= 1<<48 {
		panic(oob{})
	}
	iF = *(*int64)(unsafe.Add(a, uint64(v)+24))
	iG = *(*int64)(unsafe.Add(a, uint64(v)+16))
	an = *(*int64)(unsafe.Add(a, uint64(v)+8))
	ao = *(*int64)(unsafe.Add(a, uint64(v)))
	if !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+37)) >= 1<<48 {
		panic(oob{})
	}
	j9 = int32(*(*uint8)(unsafe.Add(a, uint64(v)+36)))
	eA = *(*int32)(unsafe.Add(a, uint64(v)+32))
	if !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+38)) >= 1<<48 {
		panic(oob{})
	}
	nP = int32(*(*uint8)(unsafe.Add(a, uint64(v)+37)))
	if nP&j8 == 0 {
		goto b1
	}
	m.StepsLeft = b - 1
	Fn18159(m, e+272, bc, bb, bS, bR)
	a = m.M
	b = m.StepsLeft
	s = 0
	iN = 4611404543450677248
	m.StepsLeft = b - 1
	Fn18160(m, e+256, bS, bR, s, iN)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+280)) >= 1<<48 {
		panic(oob{})
	}
	mW = *(*int64)(unsafe.Add(a, uint64(e)+272))
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+288)) >= 1<<48 {
		panic(oob{})
	}
	mX = *(*int64)(unsafe.Add(a, uint64(e)+280))
	mY = *(*int64)(unsafe.Add(a, uint64(e)+256))
	mZ = *(*int64)(unsafe.Add(a, uint64(e)+264))
	m.StepsLeft = b - 1
	Fn18157(m, e+240, mW, mX, mY, mZ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn18157(m, e+224, s, iN, ao, an)
	a = m.M
	b = m.StepsLeft
	ax = *(*int64)(unsafe.Add(a, uint64(e)+240))
	Y = *(*int64)(unsafe.Add(a, uint64(e)+248))
	ej = Y & 9223372036854775807
	iO = 9223090561878065152
	if ej == iO {
		goto b2
	}
	ke = base.B2i32(uint64(iO) < uint64(ej))
b3:
	if ke != 0 {
		kh = 1
		goto x
	}
	if ax|s|(ej|0) == 0 {
		goto b4
	}
	if 0 <= Y&s {
		goto b5
	}
	if Y == s {
		goto b6
	}
	kg = base.B2i32(s < Y)
b7:
	if kg == 0 {
		goto b8
	}
	aU = -1
e:
	if aU != 0 {
		goto b9
	}
	iP = s
ca:
	if aU != 0 {
		goto cb
	}
	iQ = -4668262488746229760
cc:
	bX = *(*int64)(unsafe.Add(a, uint64(e)+224))
	ek = *(*int64)(unsafe.Add(a, uint64(e)+232))
	m.StepsLeft = b - 1
	Fn18158(m, e+208, iP, iQ, bX, ek)
	a = m.M
	b = m.StepsLeft
	iR = ek ^ int64(-9223372036854775807-1)
	m.StepsLeft = b - 1
	Fn18156(m, e+192, bX, iR, ao, an, 0, 4611404543450677248)
	a = m.M
	b = m.StepsLeft
	m0 = *(*int64)(unsafe.Add(a, uint64(e)+192))
	m1 = *(*int64)(unsafe.Add(a, uint64(e)+200))
	m.StepsLeft = b - 1
	Fn18157(m, e+176, m0, m1, ao, an)
	a = m.M
	b = m.StepsLeft
	m2 = *(*int64)(unsafe.Add(a, uint64(e)+208))
	m3 = *(*int64)(unsafe.Add(a, uint64(e)+216))
	m4 = *(*int64)(unsafe.Add(a, uint64(e)+176))
	m5 = *(*int64)(unsafe.Add(a, uint64(e)+184))
	m.StepsLeft = b - 1
	Fn18160(m, e+160, m2, m3, m4, m5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn18158(m, e+144, ao, an, ao, an)
	a = m.M
	b = m.StepsLeft
	m6 = *(*int64)(unsafe.Add(a, uint64(e)+144))
	m7 = *(*int64)(unsafe.Add(a, uint64(e)+152))
	m.StepsLeft = b - 1
	Fn18157(m, e+128, iG, iF, m6, m7)
	a = m.M
	b = m.StepsLeft
	m8 = *(*int64)(unsafe.Add(a, uint64(e)+160))
	m9 = *(*int64)(unsafe.Add(a, uint64(e)+168))
	na = *(*int64)(unsafe.Add(a, uint64(e)+128))
	nb = *(*int64)(unsafe.Add(a, uint64(e)+136))
	m.StepsLeft = b - 1
	Fn18159(m, e+112, m8, m9, na, nb)
	a = m.M
	b = m.StepsLeft
	ki = 0
	kj = ki - eA
	iS = *(*int64)(unsafe.Add(a, uint64(e)+120))
	iT = *(*int64)(unsafe.Add(a, uint64(e)+112))
	if (b7^j9)&1 == ki {
		goto cd
	}
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+456)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+448)) = iT
	*(*int64)(unsafe.Add(a, uint64(e)+432)) = bX
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+464)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+456)) = iS
	*(*int64)(unsafe.Add(a, uint64(e)+440)) = ek
	cd = kj
	w = e + 432
g:
	iU = 32
	be = w + iU
	if guarded && uint64(be) >= m.MaxMem || !guarded && uint64(be)|(m.MemSize.Load()-uint64(be+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(be))) = cd
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+8)) >= 1<<48 {
		panic(oob{})
	}
	nc = *(*int64)(unsafe.Add(a, uint64(w)))
	if !guarded && uint64(c+144)|(m.MemSize.Load()-uint64(c+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+144))) = nc
	nd = *(*int64)(unsafe.Add(a, uint64(w+8)))
	if !guarded && uint64(c+152)|(m.MemSize.Load()-uint64(c+152+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+152))) = nd
	bY = c + 160
	ne = *(*int64)(unsafe.Add(a, uint64(w+16)))
	if !guarded && uint64(bY)|(m.MemSize.Load()-uint64(bY+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bY))) = ne
	iV = 24
	bZ = c + 168
	nf = *(*int64)(unsafe.Add(a, uint64(w+iV)))
	if !guarded && uint64(bZ)|(m.MemSize.Load()-uint64(bZ+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bZ))) = nf
	b0 = 40
	b1 = c + 184
	if !guarded && uint64(w+b0)|(m.MemSize.Load()-uint64(w+b0+8)) >= 1<<48 {
		panic(oob{})
	}
	ng = *(*int64)(unsafe.Add(a, uint64(w+b0)))
	if !guarded && uint64(b1)|(m.MemSize.Load()-uint64(b1+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b1))) = ng
	iW = c + 176
	nh = *(*int64)(unsafe.Add(a, uint64(be)))
	*(*int64)(unsafe.Add(a, uint64(iW))) = nh
	m.G0 = e + 480
	aP = 0
	*(*int64)(unsafe.Add(a, uint64(g)+48)) = aP
	*(*int64)(unsafe.Add(a, uint64(f+72))) = aP
	if guarded && uint64(g - -64) >= m.MaxMem || !guarded && uint64(g - -64)|(m.MemSize.Load()-uint64(g - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g - -64))) = aP
	*(*int64)(unsafe.Add(a, uint64(f+88))) = aP
	*(*int64)(unsafe.Add(a, uint64(f+96))) = aP
	*(*int64)(unsafe.Add(a, uint64(f+104))) = aP
	ni = *(*int64)(unsafe.Add(a, uint64(b1)))
	*(*int64)(unsafe.Add(a, uint64(f+56))) = ni
	nj = *(*int64)(unsafe.Add(a, uint64(iW)))
	*(*int64)(unsafe.Add(a, uint64(f+48))) = nj
	nk = *(*int64)(unsafe.Add(a, uint64(bZ)))
	*(*int64)(unsafe.Add(a, uint64(f+b0))) = nk
	nl = *(*int64)(unsafe.Add(a, uint64(bY)))
	*(*int64)(unsafe.Add(a, uint64(f+iU))) = nl
	nm = *(*int64)(unsafe.Add(a, uint64(c)+152))
	*(*int64)(unsafe.Add(a, uint64(f+iV))) = nm
	nn = *(*int64)(unsafe.Add(a, uint64(c)+144))
	*(*int64)(unsafe.Add(a, uint64(g))) = nn
	goto a
S:
	*(*int64)(unsafe.Add(a, uint64(g)+8)) = 4611404543450677248
	O = 0
	*(*int64)(unsafe.Add(a, uint64(g))) = O
	*(*int64)(unsafe.Add(a, uint64(g)+16)) = O
	*(*int64)(unsafe.Add(a, uint64(g)+48)) = O
	*(*int64)(unsafe.Add(a, uint64(f+40))) = O
	*(*int32)(unsafe.Add(a, uint64(f+48))) = 0
	*(*int64)(unsafe.Add(a, uint64(f+72))) = O
	if guarded && uint64(g - -64) >= m.MaxMem || !guarded && uint64(g - -64)|(m.MemSize.Load()-uint64(g - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g - -64))) = O
	*(*int64)(unsafe.Add(a, uint64(f+88))) = O
	*(*int64)(unsafe.Add(a, uint64(f+96))) = O
	*(*int64)(unsafe.Add(a, uint64(f+104))) = O
	goto a
T:
	e1 = 1
	goto U
X:
	jh = b8 | 2
	goto Y
Z:
	ji = b8
	goto aa
ab:
	e3 = 0
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(j)+24)) = e3
	*(*int64)(unsafe.Add(a, uint64(j)+16)) = e3
	nE = 0
	if !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+38)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(j)+36)) = uint16(nE)
	*(*int64)(unsafe.Add(a, uint64(j))) = bv << 49
	*(*int32)(unsafe.Add(a, uint64(j)+32)) = b6 - 16383
	*(*int64)(unsafe.Add(a, uint64(j)+8)) = int64(uint64(bv)>>15) | 4611404543450677248
	goto t
ac:
	e7 = base.I64_clz(ab)
	goto ad
ae:
	ct = base.I64_clz(aq)
	goto af
ag:
	cu = e7
	goto ah
ai:
	bx = 0
	goto aj
ak:
	eq = jm
	goto al
am:
	jn = base.B2i32(255 < uint64(bz))
	goto an
ao:
	jo = base.B2i32(aB != by)
	goto ap
aq:
	cv = B
	goto ar
as:
	cw = 0
	goto at
au:
	cx = 0
	goto av
aw:
	if !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+32)) >= 1<<48 {
		panic(oob{})
	}
	k8 = *(*int64)(unsafe.Add(a, uint64(u)+24))
	bC = 1
	bD = 0
	*(*int64)(unsafe.Add(a, uint64(d)+440)) = bD
	*(*int64)(unsafe.Add(a, uint64(d)+432)) = bD
	*(*int64)(unsafe.Add(a, uint64(d)+424)) = bD
	*(*int64)(unsafe.Add(a, uint64(d)+416)) = bD
	*(*int64)(unsafe.Add(a, uint64(d)+384)) = aa
	*(*int64)(unsafe.Add(a, uint64(d)+392)) = aq
	*(*int64)(unsafe.Add(a, uint64(d)+400)) = Q
	*(*int64)(unsafe.Add(a, uint64(d)+408)) = ab
	js = base.I32_wrap_i64(R)
	S = base.I64_extend_i32_u(int32(uint32(js)>>3)&24) + (d + 384)
	if guarded && uint64(S) >= m.MaxMem || !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+24)) >= 1<<48 {
		panic(oob{})
	}
	fi = *(*int64)(unsafe.Add(a, uint64(S)+16))
	if !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+32)) >= 1<<48 {
		panic(oob{})
	}
	fj = *(*int64)(unsafe.Add(a, uint64(S)+24))
	cC = base.I64_extend_i32_u((js ^ -1) & 63)
	fk = *(*int64)(unsafe.Add(a, uint64(S+8)))
	k9 = *(*int64)(unsafe.Add(a, uint64(S)))
	cD = R
	cF = ff
	cH = fi<<(uint(bC)%64)<<(uint(cC)%64) | int64(uint64(fk)>>(uint(R)%64))
	cJ = fd
	cL = int64(uint64(fi)>>(uint(R)%64)) | fj<<(uint(bC)%64)<<(uint(cC)%64)
	cN = fg
	cP = cA
	cR = cB
	cT = k8<<(uint(bB)%64) | int64(uint64(int64(uint64(fe)>>(uint(bC)%64)))>>(uint(cz)%64))
	cV = fk<<(uint(bC)%64)<<(uint(cC)%64) | int64(uint64(k9)>>(uint(R)%64))
	cW = cp
	cX = fh
	cY = int64(uint64(fj) >> (uint(R) % 64))
	bE = cD
	cE = cF
	cG = cH
	cI = cJ
	cK = cL
	cM = cN
	cO = cP
	cQ = cR
	cS = cT
	cU = cV
	fl = cW
	fm = cX
	fn = cY
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = 63
	D = 1
	fo = fn<<(uint(D)%64) | int64(uint64(cK)>>(uint(ac)%64))
	bF = cK<<(uint(D)%64) | int64(uint64(cG)>>(uint(ac)%64))
	cZ = -7917410315110611863
	bG = int64(uint64(cU)>>(uint(ac)%64)) | cG<<(uint(D)%64)
	fp = 9223372036854775807
	c0 = (D - fo - base.I64_extend_i32_u(base.B2i32(uint64(cZ) < uint64(bF))) - base.I64_extend_i32_u(base.B2i32(uint64(cZ-bF) < uint64(base.I64_extend_i32_u(base.B2i32(uint64(fp) < uint64(bG))&base.B2i32(bG != fp)))))) >> (uint(ac) % 64)
	c1 = c0 & D
	fq = c0 & cZ
	fr = bF - fq
	fs = c0 & int64(-9223372036854775807-1)
	ft = base.I64_extend_i32_u(base.B2i32(uint64(bG) < uint64(fs)))
	c2 = 0
	fu = base.I64_extend_i32_u(base.B2i32(bE|cO == c2))
	fv = cI<<(uint(D)%64) | int64(uint64(cM)>>(uint(ac)%64))
	fw = cE<<(uint(D)%64) | int64(uint64(cI)>>(uint(ac)%64))
	fx = fl | cM<<(uint(D)%64)
	fy = bE - D
	fz = cQ - fu
	fA = cO - base.I64_extend_i32_u(base.B2i32(bE == c2))
	fB = fm - base.I64_extend_i32_u(base.B2i32(uint64(cQ) < uint64(fu)))
	if fz|fy|(fA|fB) != c2 {
		cD = fy
		cF = fw
		cH = bG - fs
		cJ = fv
		cL = fr - ft
		cN = fx
		cP = fA
		cR = fz
		cT = cS<<(uint(D)%64) | int64(uint64(cE)>>(uint(ac)%64))
		cV = cU<<(uint(D)%64) | int64(uint64(cS)>>(uint(ac)%64))
		cW = c1
		cX = fB
		cY = fo - c1 - base.I64_extend_i32_u(base.B2i32(uint64(bF) < uint64(fq))) - base.I64_extend_i32_u(base.B2i32(uint64(fr) < uint64(ft)))
		bE = cD
		cE = cF
		cG = cH
		cI = cJ
		cK = cL
		cM = cN
		cO = cP
		cQ = cR
		cS = cT
		cU = cV
		fl = cW
		fm = cX
		fn = cY
		goto ce
	}
	c3 = fv
	fC = fw
	c4 = fx
	fD = c1
	goto ax
ay:
	fP = aZ
	fQ = aZ
	goto aA
aB:
	f1 = aC
	f2 = aC
	goto aD
aE:
	gd = ae
	ge = ae
	goto aG
aH:
	gq = af
	gr = af
	goto aJ
aK:
	gC = T
	gD = T
	goto aM
aN:
	gO = U
	gP = U
	goto aP
aQ:
	ju = base.B2i32(uint64(aa) < uint64(gR))
	goto aR
aS:
	cb = jt
	goto aT
aU:
	jv = base.B2i32(uint64(Z) < uint64(d5))
	goto aV
aW:
	jw = ju
	goto aX
aY:
	jy = jx
	goto aZ
a0:
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(j)+8)) = 4611404543450677248
	d6 = 0
	*(*int64)(unsafe.Add(a, uint64(j))) = d6
	if !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(j)+24)) = d6
	*(*int64)(unsafe.Add(a, uint64(j)+16)) = d6
	if !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+36)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(j)+32)) = -16600
	nG = base.I32_wrap_i64(G) & 3
	if !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+38)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(j)+37)) = uint8(nG)
	if as == C {
		goto cf
	}
	jz = base.B2i32(uint64(C) < uint64(as))
cg:
	if a6^Z|(as^C) == 0 {
		goto ch
	}
	jA = jz
ci:
	*(*uint8)(unsafe.Add(a, uint64(j)+36)) = uint8(jA)
	goto t
cf:
	jz = er
	goto cg
ch:
	jA = cb
	goto ci
a1:
	jB = er
	goto a2
a3:
	jC = cb
	goto a4
a5:
	g8 = base.I64_clz(aD)
	goto a6
a7:
	g9 = base.I64_clz(E)
	goto a8
a9:
	ha = g8
	goto ba
bb:
	hb = d + 256
	lh = m.G0
	o = lh - 32
	m.G0 = o
	if H|E == 0 {
		goto cj
	}
	if E != 0 {
		goto ck
	}
	hd = base.I64_clz(H) - -64
cl:
	jD = base.I32_wrap_i64(hd)
	et = jD ^ 127
	if 113 <= uint32(et) {
		goto cm
	}
	m.StepsLeft = b - 1
	Fn18167(m, o, H, E, (112-et)&127)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+8)) >= 1<<48 {
		panic(oob{})
	}
	lk = *(*int64)(unsafe.Add(a, uint64(o)))
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+16)) >= 1<<48 {
		panic(oob{})
	}
	ll = *(*int64)(unsafe.Add(a, uint64(o)+8))
	hj = lk
	hk = ll ^ 281474976710656
cn:
	hl = hj
	hm = hk + base.I64_extend_i32_u(et)<<48 + 4611404543450677248
co:
	*(*int64)(unsafe.Add(a, uint64(hb))) = hl
	*(*int64)(unsafe.Add(a, uint64(hb)+8)) = hm
	m.G0 = o + 32
	lm = *(*int64)(unsafe.Add(a, uint64(d)+256))
	ln = *(*int64)(unsafe.Add(a, uint64(d)+264))
	m.StepsLeft = b - 1
	Fn16615(m, d+272, lm, ln, 0-es)
	a = m.M
	b = m.StepsLeft
	lo = *(*int64)(unsafe.Add(a, uint64(d)+272))
	lp = *(*int64)(unsafe.Add(a, uint64(d)+280))
	hU = g7
	hV = 0
	hW = lo
	hX = lp
	goto bq
cj:
	hc = 0
	hl = hc
	hm = hc
	goto co
ck:
	hd = base.I64_clz(E)
	goto cl
cm:
	jE = (14 - jD) & 127
	m.StepsLeft = b - 1
	Fn18166(m, o+16, H, E, jE)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+24)) >= 1<<48 {
		panic(oob{})
	}
	li = *(*int64)(unsafe.Add(a, uint64(o)+16))
	he = 1
	hf = li + he
	hg = 0
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+32)) >= 1<<48 {
		panic(oob{})
	}
	lj = *(*int64)(unsafe.Add(a, uint64(o)+24))
	hh = base.I64_extend_i32_u(base.B2i32(hf == hg)) + (lj ^ 562949953421312)
	if H != hg {
		goto cp
	}
	hi = base.I64_ctz(E) - -64
cq:
	hj = (int64(uint64(hf)>>(uint(he)%64)) | hh<<63) & (base.I64_extend_i32_u(base.B2i32(base.I32_wrap_i64(hi) == jE)) ^ -1)
	hk = int64(uint64(hh) >> 1)
	goto cn
cp:
	hi = base.I64_ctz(H)
	goto cq
bc:
	hq = 0
	hz = hq
	hA = hq
	goto bh
bd:
	hr = base.I64_clz(aG)
	goto be
bf:
	jJ = (14 - jI) & 127
	m.StepsLeft = b - 1
	Fn18166(m, p+16, aF, aG, jJ)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+24)) >= 1<<48 {
		panic(oob{})
	}
	lt = *(*int64)(unsafe.Add(a, uint64(p)+16))
	hs = 1
	ht = lt + hs
	hu = 0
	if !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+32)) >= 1<<48 {
		panic(oob{})
	}
	lu = *(*int64)(unsafe.Add(a, uint64(p)+24))
	hv = base.I64_extend_i32_u(base.B2i32(ht == hu)) + (lu ^ 562949953421312)
	if aF != hu {
		goto cr
	}
	hw = base.I64_ctz(aG) - -64
cs:
	hx = (int64(uint64(ht)>>(uint(hs)%64)) | hv<<63) & (base.I64_extend_i32_u(base.B2i32(base.I32_wrap_i64(hw) == jJ)) ^ -1)
	hy = int64(uint64(hv) >> 1)
	goto bg
cr:
	hw = base.I64_ctz(aF)
	goto cs
bi:
	jL = 23 - cc
	goto bj
bk:
	hJ = 0
	hS = hJ
	hT = hJ
	goto bp
bl:
	hK = base.I64_clz(aI)
	goto bm
bn:
	jP = (14 - jO) & 127
	m.StepsLeft = b - 1
	Fn18166(m, q+16, aH, aI, jP)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+24)) >= 1<<48 {
		panic(oob{})
	}
	lD = *(*int64)(unsafe.Add(a, uint64(q)+16))
	hL = 1
	hM = lD + hL
	hN = 0
	if !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+32)) >= 1<<48 {
		panic(oob{})
	}
	lE = *(*int64)(unsafe.Add(a, uint64(q)+24))
	hO = base.I64_extend_i32_u(base.B2i32(hM == hN)) + (lE ^ 562949953421312)
	if aH != hN {
		goto ct
	}
	hP = base.I64_ctz(aI) - -64
cu:
	hQ = (int64(uint64(hM)>>(uint(hL)%64)) | hO<<63) & (base.I64_extend_i32_u(base.B2i32(base.I32_wrap_i64(hP) == jP)) ^ -1)
	hR = int64(uint64(hO) >> 1)
	goto bo
ct:
	hP = base.I64_ctz(aH)
	goto cu
bs:
	ib = 0
	ic = 0
	goto bt
bu:
	ie = 0
	ig = 0
	goto bv
u:
	br = jW
	goto b
bw:
	jT = base.B2i32(aj != aL)
	goto bx
by:
	br = 0
	goto b
bC:
	jW = base.B2i32(aj^aL|(ak^av) != 0)
	goto u
cv:
	br = base.B2i32(aj^aL|(ak^av) != 0)
	goto b
bz:
	if ak == av {
		goto cw
	}
	jU = base.B2i32(ak < av)
cx:
	if jU == 0 {
		goto cv
	}
	br = -1
	goto b
cw:
	jU = base.B2i32(uint64(aj) < uint64(aL))
	goto cx
bA:
	jV = base.B2i32(uint64(aL) < uint64(aj))
	goto bB
v:
	aR = j0
	goto c
bE:
	jX = base.B2i32(al != x)
	goto bF
bG:
	aR = 0
	goto c
bK:
	j0 = base.B2i32(al^x|(K^x) != 0)
	goto v
cy:
	aR = base.B2i32(al^x|(K^x) != 0)
	goto c
bH:
	if K == x {
		goto cz
	}
	jY = base.B2i32(K < x)
cA:
	if jY == 0 {
		goto cy
	}
	aR = -1
	goto c
cz:
	jY = base.B2i32(uint64(al) < uint64(x))
	goto cA
bI:
	jZ = base.B2i32(uint64(x) < uint64(al))
	goto bJ
bL:
	im = K
	goto bM
bN:
	in = al
	goto bO
w:
	aS = j4
	goto d
bP:
	j1 = base.B2i32(am != y)
	goto bQ
bR:
	aS = 0
	goto d
bV:
	j4 = base.B2i32(am^y|(L^y) != 0)
	goto w
cB:
	aS = base.B2i32(am^y|(L^y) != 0)
	goto d
bS:
	if L == y {
		goto cC
	}
	j2 = base.B2i32(L < y)
cD:
	if j2 == 0 {
		goto cB
	}
	aS = -1
	goto d
cC:
	j2 = base.B2i32(uint64(am) < uint64(y))
	goto cD
bT:
	j3 = base.B2i32(uint64(y) < uint64(am))
	goto bU
bW:
	ip = L
	goto bX
bY:
	iq = am
	goto bZ
b0:
	h = c + 192
	l7 = m.G0
	i = l7 - 208
	m.G0 = i
	ir = -64
	r = c - ir
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+8)) >= 1<<48 {
		panic(oob{})
	}
	aM = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+16)) >= 1<<48 {
		panic(oob{})
	}
	bd = *(*int64)(unsafe.Add(a, uint64(r)+8))
	m.StepsLeft = b - 1
	Fn18158(m, i-ir, bS, bR, aM, bd)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn18160(m, i+80, bc, bb, 0, 4611404543450677248)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+88)) >= 1<<48 {
		panic(oob{})
	}
	l8 = *(*int64)(unsafe.Add(a, uint64(i)+80))
	if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+96)) >= 1<<48 {
		panic(oob{})
	}
	l9 = *(*int64)(unsafe.Add(a, uint64(i)+88))
	if !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+24)) >= 1<<48 {
		panic(oob{})
	}
	is = *(*int64)(unsafe.Add(a, uint64(r)+16))
	if !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+32)) >= 1<<48 {
		panic(oob{})
	}
	it = *(*int64)(unsafe.Add(a, uint64(r)+24))
	m.StepsLeft = b - 1
	Fn18158(m, i+48, l8, l9, is, it)
	a = m.M
	b = m.StepsLeft
	ma = *(*int64)(unsafe.Add(a, uint64(i)+64))
	mb = *(*int64)(unsafe.Add(a, uint64(i)+72))
	mc = *(*int64)(unsafe.Add(a, uint64(i)+48))
	md = *(*int64)(unsafe.Add(a, uint64(i)+56))
	m.StepsLeft = b - 1
	Fn18160(m, i+32, ma, mb, mc, md)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn18158(m, i+16, aM, bd, is, it)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+38)) >= 1<<48 {
		panic(oob{})
	}
	nL = int32(*(*uint8)(unsafe.Add(a, uint64(r)+37)))
	nM = int32(*(*uint8)(unsafe.Add(a, uint64(r)+36)))
	me = *(*int64)(unsafe.Add(a, uint64(i)+16))
	mf = *(*int64)(unsafe.Add(a, uint64(i)+24))
	bs = *(*int32)(unsafe.Add(a, uint64(r)+32))
	j6 = 1
	m.StepsLeft = b - 1
	Fn16615(m, i+96, me, mf, bs<<(uint(j6)%32))
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+104)) >= 1<<48 {
		panic(oob{})
	}
	mg = *(*int64)(unsafe.Add(a, uint64(i)+96))
	if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+112)) >= 1<<48 {
		panic(oob{})
	}
	mh = *(*int64)(unsafe.Add(a, uint64(i)+104))
	m.StepsLeft = b - 1
	Fn18159(m, i, bc, bb, mg, mh)
	a = m.M
	b = m.StepsLeft
	ec = *(*int64)(unsafe.Add(a, uint64(i)+40))
	bT = *(*int64)(unsafe.Add(a, uint64(i)+32))
	bU = *(*int64)(unsafe.Add(a, uint64(i)+8))
	bV = *(*int64)(unsafe.Add(a, uint64(i)))
	if nM&j6 != 0 {
		goto cE
	}
	if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+184)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(i)+176)) = bT
	*(*int64)(unsafe.Add(a, uint64(i)+160)) = aM
	if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+196)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(i)+192)) = bs
	*(*int64)(unsafe.Add(a, uint64(i)+184)) = ec
	*(*int64)(unsafe.Add(a, uint64(i)+168)) = bd
	ed = bd
	ee = ec
	k = i + 160
cF:
	switch base.I32_wrap_i64(base.I64_extend_i32_u(nL)&3) - 1 {
	case 0:
		goto cG
	case 1:
		goto cH
	case 2:
		goto cI
	default:
	}
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+72)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h)+64)) = bV
	*(*int64)(unsafe.Add(a, uint64(h)+56)) = 4611404543450677248
	*(*int64)(unsafe.Add(a, uint64(h)+48)) = 0
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+84)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(h)+80)) = 0
	*(*int64)(unsafe.Add(a, uint64(h)+72)) = bU
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+8)) >= 1<<48 {
		panic(oob{})
	}
	mi = *(*int64)(unsafe.Add(a, uint64(k)))
	*(*int64)(unsafe.Add(a, uint64(h))) = mi
	if !guarded && uint64(k+40)|(m.MemSize.Load()-uint64(k+40+8)) >= 1<<48 {
		panic(oob{})
	}
	mj = *(*int64)(unsafe.Add(a, uint64(k+40)))
	*(*int64)(unsafe.Add(a, uint64(c+232))) = mj
	mk = *(*int64)(unsafe.Add(a, uint64(k+32)))
	*(*int64)(unsafe.Add(a, uint64(c+224))) = mk
	ml = *(*int64)(unsafe.Add(a, uint64(k+24)))
	*(*int64)(unsafe.Add(a, uint64(c+216))) = ml
	mm = *(*int64)(unsafe.Add(a, uint64(k+16)))
	*(*int64)(unsafe.Add(a, uint64(c+208))) = mm
	mn = *(*int64)(unsafe.Add(a, uint64(k+8)))
	*(*int64)(unsafe.Add(a, uint64(c+200))) = mn
h:
	m.G0 = i + 208
	nN = 1
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+97)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(g)+96)) = uint8(nN)
	aN = c + 240
	if j5 == 255 {
		goto cJ
	}
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+224)) >= 1<<48 {
		panic(oob{})
	}
	iy = *(*int64)(unsafe.Add(a, uint64(c)+216))
	iz = *(*int64)(unsafe.Add(a, uint64(c)+208))
	iA = *(*int64)(unsafe.Add(a, uint64(c)+200))
	iB = *(*int64)(unsafe.Add(a, uint64(c)+192))
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+228)) >= 1<<48 {
		panic(oob{})
	}
	j7 = *(*int32)(unsafe.Add(a, uint64(c)+224))
	if b7 == 0 {
		goto cK
	}
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+312)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+304)) = iz
	*(*int64)(unsafe.Add(a, uint64(c)+288)) = iB
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+324)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+320)) = j7
	iC = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint64(c)+312)) = iy ^ iC
	*(*int64)(unsafe.Add(a, uint64(c)+296)) = iA ^ iC
	A = c + 288
cL:
	if guarded && uint64(A) >= m.MaxMem || !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+8)) >= 1<<48 {
		panic(oob{})
	}
	mB = *(*int64)(unsafe.Add(a, uint64(A)))
	*(*int64)(unsafe.Add(a, uint64(g))) = mB
	if !guarded && uint64(aN)|(m.MemSize.Load()-uint64(aN+8)) >= 1<<48 {
		panic(oob{})
	}
	mC = *(*int64)(unsafe.Add(a, uint64(aN)))
	*(*int64)(unsafe.Add(a, uint64(g)+48)) = mC
	bW = 40
	if !guarded && uint64(A+bW)|(m.MemSize.Load()-uint64(A+bW+8)) >= 1<<48 {
		panic(oob{})
	}
	mD = *(*int64)(unsafe.Add(a, uint64(A+bW)))
	*(*int64)(unsafe.Add(a, uint64(f+56))) = mD
	iD = 32
	mE = *(*int64)(unsafe.Add(a, uint64(A+iD)))
	*(*int64)(unsafe.Add(a, uint64(f+48))) = mE
	iE = 24
	mF = *(*int64)(unsafe.Add(a, uint64(A+iE)))
	*(*int64)(unsafe.Add(a, uint64(f+bW))) = mF
	mG = *(*int64)(unsafe.Add(a, uint64(A+16)))
	*(*int64)(unsafe.Add(a, uint64(f+iD))) = mG
	mH = *(*int64)(unsafe.Add(a, uint64(A+8)))
	*(*int64)(unsafe.Add(a, uint64(f+iE))) = mH
	if !guarded && uint64(c+248)|(m.MemSize.Load()-uint64(c+248+8)) >= 1<<48 {
		panic(oob{})
	}
	mI = *(*int64)(unsafe.Add(a, uint64(c+248)))
	*(*int64)(unsafe.Add(a, uint64(f+72))) = mI
	if !guarded && uint64(c+256)|(m.MemSize.Load()-uint64(c+256+8)) >= 1<<48 {
		panic(oob{})
	}
	mJ = *(*int64)(unsafe.Add(a, uint64(c+256)))
	if guarded && uint64(g - -64) >= m.MaxMem || !guarded && uint64(g - -64)|(m.MemSize.Load()-uint64(g - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g - -64))) = mJ
	if !guarded && uint64(c+264)|(m.MemSize.Load()-uint64(c+264+8)) >= 1<<48 {
		panic(oob{})
	}
	mK = *(*int64)(unsafe.Add(a, uint64(c+264)))
	*(*int64)(unsafe.Add(a, uint64(f+88))) = mK
	if !guarded && uint64(c+272)|(m.MemSize.Load()-uint64(c+272+8)) >= 1<<48 {
		panic(oob{})
	}
	mL = *(*int64)(unsafe.Add(a, uint64(c+272)))
	*(*int64)(unsafe.Add(a, uint64(f+96))) = mL
	if !guarded && uint64(c+280)|(m.MemSize.Load()-uint64(c+280+8)) >= 1<<48 {
		panic(oob{})
	}
	mM = *(*int64)(unsafe.Add(a, uint64(c+280)))
	*(*int64)(unsafe.Add(a, uint64(f+104))) = mM
	goto a
cE:
	if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+136)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(i)+128)) = bT
	*(*int64)(unsafe.Add(a, uint64(i)+112)) = aM
	if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+148)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(i)+144)) = bs
	iu = int64(-9223372036854775807 - 1)
	iv = ec ^ iu
	*(*int64)(unsafe.Add(a, uint64(i)+136)) = iv
	iw = bd ^ iu
	*(*int64)(unsafe.Add(a, uint64(i)+120)) = iw
	ed = iw
	ee = iv
	k = i + 112
	goto cF
cI:
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h)+16)) = bV
	*(*int64)(unsafe.Add(a, uint64(h)+8)) = -4611967493404098560
	*(*int64)(unsafe.Add(a, uint64(h))) = 0
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+36)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(h)+32)) = 0
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+8)) >= 1<<48 {
		panic(oob{})
	}
	mo = *(*int64)(unsafe.Add(a, uint64(k)))
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+56)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h)+48)) = mo
	*(*int64)(unsafe.Add(a, uint64(h)+24)) = bU ^ int64(-9223372036854775807-1)
	if !guarded && uint64(k+8)|(m.MemSize.Load()-uint64(k+8+8)) >= 1<<48 {
		panic(oob{})
	}
	mp = *(*int64)(unsafe.Add(a, uint64(k+8)))
	if !guarded && uint64(c+248)|(m.MemSize.Load()-uint64(c+248+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+248))) = mp
	if !guarded && uint64(k+16)|(m.MemSize.Load()-uint64(k+16+8)) >= 1<<48 {
		panic(oob{})
	}
	mq = *(*int64)(unsafe.Add(a, uint64(k+16)))
	if guarded && uint64(h - -64) >= m.MaxMem || !guarded && uint64(h - -64)|(m.MemSize.Load()-uint64(h - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h - -64))) = mq
	if !guarded && uint64(k+24)|(m.MemSize.Load()-uint64(k+24+8)) >= 1<<48 {
		panic(oob{})
	}
	mr = *(*int64)(unsafe.Add(a, uint64(k+24)))
	if !guarded && uint64(c+264)|(m.MemSize.Load()-uint64(c+264+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+264))) = mr
	if !guarded && uint64(k+32)|(m.MemSize.Load()-uint64(k+32+8)) >= 1<<48 {
		panic(oob{})
	}
	ms = *(*int64)(unsafe.Add(a, uint64(k+32)))
	if !guarded && uint64(c+272)|(m.MemSize.Load()-uint64(c+272+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+272))) = ms
	if !guarded && uint64(k+40)|(m.MemSize.Load()-uint64(k+40+8)) >= 1<<48 {
		panic(oob{})
	}
	mt = *(*int64)(unsafe.Add(a, uint64(k+40)))
	if !guarded && uint64(c+280)|(m.MemSize.Load()-uint64(c+280+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+280))) = mt
	goto h
cH:
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+72)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h)+64)) = bV
	*(*int64)(unsafe.Add(a, uint64(h)+56)) = -4611967493404098560
	*(*int64)(unsafe.Add(a, uint64(h)+48)) = 0
	*(*int64)(unsafe.Add(a, uint64(h)+16)) = bT
	*(*int64)(unsafe.Add(a, uint64(h))) = aM
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+84)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(h)+80)) = 0
	*(*int32)(unsafe.Add(a, uint64(h)+32)) = bs
	ef = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint64(h)+72)) = bU ^ ef
	*(*int64)(unsafe.Add(a, uint64(h)+24)) = ee ^ ef
	*(*int64)(unsafe.Add(a, uint64(h)+8)) = ed ^ ef
	goto h
cG:
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+72)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h)+64)) = bT
	*(*int64)(unsafe.Add(a, uint64(h)+48)) = aM
	*(*int64)(unsafe.Add(a, uint64(h)+16)) = bV
	*(*int64)(unsafe.Add(a, uint64(h)+8)) = 4611404543450677248
	*(*int64)(unsafe.Add(a, uint64(h))) = 0
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+84)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(h)+80)) = bs
	*(*int32)(unsafe.Add(a, uint64(h)+32)) = 0
	*(*int64)(unsafe.Add(a, uint64(h)+24)) = bU
	ix = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint64(h)+72)) = ee ^ ix
	*(*int64)(unsafe.Add(a, uint64(h)+56)) = ed ^ ix
	goto h
cJ:
	aO = 0
	*(*int64)(unsafe.Add(a, uint64(g)+48)) = aO
	if !guarded && uint64(aN)|(m.MemSize.Load()-uint64(aN+8)) >= 1<<48 {
		panic(oob{})
	}
	mu = *(*int64)(unsafe.Add(a, uint64(aN)))
	*(*int64)(unsafe.Add(a, uint64(g))) = mu
	*(*int64)(unsafe.Add(a, uint64(f+72))) = aO
	if guarded && uint64(g - -64) >= m.MaxMem || !guarded && uint64(g - -64)|(m.MemSize.Load()-uint64(g - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g - -64))) = aO
	*(*int64)(unsafe.Add(a, uint64(f+88))) = aO
	*(*int64)(unsafe.Add(a, uint64(f+96))) = aO
	*(*int64)(unsafe.Add(a, uint64(f+104))) = aO
	if !guarded && uint64(c+280)|(m.MemSize.Load()-uint64(c+280+8)) >= 1<<48 {
		panic(oob{})
	}
	mv = *(*int64)(unsafe.Add(a, uint64(c+280)))
	*(*int64)(unsafe.Add(a, uint64(f+56))) = mv
	mw = *(*int64)(unsafe.Add(a, uint64(c+272)))
	*(*int64)(unsafe.Add(a, uint64(f+48))) = mw
	mx = *(*int64)(unsafe.Add(a, uint64(c+264)))
	*(*int64)(unsafe.Add(a, uint64(f+40))) = mx
	my = *(*int64)(unsafe.Add(a, uint64(c+256)))
	*(*int64)(unsafe.Add(a, uint64(f+32))) = my
	mz = *(*int64)(unsafe.Add(a, uint64(c+248)))
	*(*int64)(unsafe.Add(a, uint64(f+24))) = mz
	goto a
cK:
	if !guarded && uint64(c+236)|(m.MemSize.Load()-uint64(c+236+4)) >= 1<<48 {
		panic(oob{})
	}
	nO = *(*int32)(unsafe.Add(a, uint64(c+236)))
	if !guarded && uint64(c+380)|(m.MemSize.Load()-uint64(c+380+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c+380))) = nO
	*(*int64)(unsafe.Add(a, uint64(c)+352)) = iz
	*(*int64)(unsafe.Add(a, uint64(c)+336)) = iB
	*(*int32)(unsafe.Add(a, uint64(c)+368)) = j7
	*(*int64)(unsafe.Add(a, uint64(c)+360)) = iy
	*(*int64)(unsafe.Add(a, uint64(c)+344)) = iA
	mA = *(*int64)(unsafe.Add(a, uint64(c+228)))
	*(*int64)(unsafe.Add(a, uint64(c)+372)) = mA
	A = c + 336
	goto cL
b1:
	t = 0
	m.StepsLeft = b - 1
	Fn18160(m, e+96, bc, bb, t, 4611404543450677248)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn18159(m, e - -64, bS, bR, bc, bb)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+72)) >= 1<<48 {
		panic(oob{})
	}
	mO = *(*int64)(unsafe.Add(a, uint64(e)+64))
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+80)) >= 1<<48 {
		panic(oob{})
	}
	mP = *(*int64)(unsafe.Add(a, uint64(e)+72))
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+104)) >= 1<<48 {
		panic(oob{})
	}
	eg = *(*int64)(unsafe.Add(a, uint64(e)+96))
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+112)) >= 1<<48 {
		panic(oob{})
	}
	eh = *(*int64)(unsafe.Add(a, uint64(e)+104))
	m.StepsLeft = b - 1
	Fn18157(m, e+48, mO, mP, eg, eh)
	a = m.M
	b = m.StepsLeft
	aw = *(*int64)(unsafe.Add(a, uint64(e)+48))
	X = *(*int64)(unsafe.Add(a, uint64(e)+56))
	ei = X & 9223372036854775807
	iH = 9223090561878065152
	if ei == iH {
		goto cM
	}
	ka = base.B2i32(uint64(iH) < uint64(ei))
cN:
	if ka != 0 {
		kd = 1
		goto y
	}
	if aw|t|(ei|0) == 0 {
		goto cO
	}
	if 0 <= X&t {
		goto cP
	}
	if X == t {
		goto cQ
	}
	kc = base.B2i32(t < X)
cR:
	if kc == 0 {
		goto cS
	}
	aT = -1
f:
	if aT != 0 {
		goto cT
	}
	iI = t
cU:
	if aT != 0 {
		goto cV
	}
	iJ = 4555109548108546048
cW:
	m.StepsLeft = b - 1
	Fn18158(m, e+32, iI, iJ, ao, an)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn18158(m, e+80, eg, eh, eg, eh)
	a = m.M
	b = m.StepsLeft
	mQ = *(*int64)(unsafe.Add(a, uint64(e)+80))
	mR = *(*int64)(unsafe.Add(a, uint64(e)+88))
	m.StepsLeft = b - 1
	Fn18157(m, e+16, iG, iF, mQ, mR)
	a = m.M
	b = m.StepsLeft
	mS = *(*int64)(unsafe.Add(a, uint64(e)+32))
	mT = *(*int64)(unsafe.Add(a, uint64(e)+40))
	mU = *(*int64)(unsafe.Add(a, uint64(e)+16))
	mV = *(*int64)(unsafe.Add(a, uint64(e)+24))
	m.StepsLeft = b - 1
	Fn18160(m, e, mS, mT, mU, mV)
	a = m.M
	b = m.StepsLeft
	iK = *(*int64)(unsafe.Add(a, uint64(e)+8))
	iL = *(*int64)(unsafe.Add(a, uint64(e)))
	if (b7^j9)&1 != 0 {
		goto cX
	}
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+360)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+352)) = iL
	*(*int64)(unsafe.Add(a, uint64(e)+336)) = ao
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+368)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+360)) = iK
	*(*int64)(unsafe.Add(a, uint64(e)+344)) = an
	cd = eA
	w = e + 336
	goto g
y:
	aT = kd
	goto f
cM:
	ka = base.B2i32(aw != t)
	goto cN
cO:
	aT = 0
	goto f
cS:
	kd = base.B2i32(aw^t|(X^t) != 0)
	goto y
cY:
	aT = base.B2i32(aw^t|(X^t) != 0)
	goto f
cP:
	if X == t {
		goto cZ
	}
	kb = base.B2i32(X < t)
c0:
	if kb == 0 {
		goto cY
	}
	aT = -1
	goto f
cZ:
	kb = base.B2i32(uint64(aw) < uint64(t))
	goto c0
cQ:
	kc = base.B2i32(uint64(t) < uint64(aw))
	goto cR
cT:
	iI = aw
	goto cU
cV:
	iJ = X
	goto cW
cX:
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+312)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+304)) = iL
	*(*int64)(unsafe.Add(a, uint64(e)+288)) = ao
	iM = int64(-9223372036854775807 - 1)
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+320)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+312)) = iK ^ iM
	*(*int64)(unsafe.Add(a, uint64(e)+296)) = an ^ iM
	cd = eA
	w = e + 288
	goto g
x:
	aU = kh
	goto e
b2:
	ke = base.B2i32(ax != s)
	goto b3
b4:
	aU = 0
	goto e
b8:
	kh = base.B2i32(ax^s|(Y^s) != 0)
	goto x
c1:
	aU = base.B2i32(ax^s|(Y^s) != 0)
	goto e
b5:
	if Y == s {
		goto c2
	}
	kf = base.B2i32(Y < s)
c3:
	if kf == 0 {
		goto c1
	}
	aU = -1
	goto e
c2:
	kf = base.B2i32(uint64(ax) < uint64(s))
	goto c3
b6:
	kg = base.B2i32(uint64(s) < uint64(ax))
	goto b7
b9:
	iP = ax
	goto ca
cb:
	iQ = Y
	goto cc
cd:
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+408)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+400)) = iT
	*(*int64)(unsafe.Add(a, uint64(e)+384)) = bX
	*(*int64)(unsafe.Add(a, uint64(e)+392)) = iR
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+416)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+408)) = iS ^ int64(-9223372036854775807-1)
	cd = kj
	w = e + 384
	goto g
H:
	ce = int32(*(*uint16)(unsafe.Add(a, uint64(l0)+296)))
	switch l1&255 - 242 {
	case 0:
		goto c4
	default:
	case 9:
		goto c5
	case 12:
		goto c6
	}
	m.StepsLeft = b - 1
	Fn16612(m, f+192, f+16, ce, n)
	a = m.M
	b = m.StepsLeft
	nT = int32(*(*uint16)(unsafe.Add(a, uint64(l0)+298)))
	kt = int32(uint32(nT) >> 11)
	bn = l0 + base.I64_extend_i32_u(kt&7)<<4
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+202)) >= 1<<48 {
		panic(oob{})
	}
	ku = int32(*(*uint16)(unsafe.Add(a, uint64(f)+200)))
	if guarded && uint64(bn) >= m.MaxMem || !guarded && uint64(bn)|(m.MemSize.Load()-uint64(bn+330)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(bn)+328)) = uint16(ku)
	el = *(*int64)(unsafe.Add(a, uint64(f)+192))
	*(*int64)(unsafe.Add(a, uint64(bn)+320)) = el
	kv = ku & 32767
	if kv != 0 {
		goto c7
	}
	if el == 0 {
		goto c8
	}
	kw = -2
c9:
	eK = kw
z:
	nU = int32(*(*uint16)(unsafe.Add(a, uint64(l0)+300)))
	ky = 3
	kz = kt << 1 & 14
	co = int32(int64(nU&int32(int64(ky<<(uint(kz)%32))^int64(int32(-1)))) | int64(eK&ky<<(uint(kz)%32)))
i:
	*(*uint16)(unsafe.Add(a, uint64(l0)+300)) = uint16(co)
	goto I
j:
	cl = ck + 7
	N = en + base.I64_extend_i32_u(cl)&7<<4
	n2 = int32(*(*uint16)(unsafe.Add(a, uint64(l0)+300)))
	cm = 3
	kS = 1
	kT = 14
	kU = ck << (uint(kS) % 32) & kT
	kV = int32(int64(n2&int32(int64(cm<<(uint(kU)%32))^int64(int32(-1)))) | int64(eR&cm<<(uint(kU)%32)))
	eS = cl << (uint(kS) % 32) & kT
	if int32(uint32(kV&65535)>>(uint(eS)%32))&cm == cm {
		goto da
	}
	n4 = cj&50622 | cl&7<<11 | 577
	*(*uint16)(unsafe.Add(a, uint64(n))) = uint16(n4)
	n5 = 65535
	if guarded && uint64(N) >= m.MaxMem || !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(N)+8)) = uint16(n5)
	*(*int64)(unsafe.Add(a, uint64(N))) = -4611686018427387904
	cn = 2
k:
	k0 = 3
	co = int32(int64(kV&int32(int64(k0<<(uint(eS)%32))^int64(int32(-1)))) | int64(cn&k0<<(uint(eS)%32)))
	goto i
A:
	if ay == 0 {
		goto db
	}
	kR = -2
dc:
	cj = kP
	en = i0
	ck = kQ
	eR = kR
	goto j
l:
	nW = int32(*(*uint16)(unsafe.Add(a, uint64(l0)+300)))
	ch = 3
	kG = 1
	kH = 14
	kI = eN << (uint(kG) % 32) & kH
	nX = int32(int64(nW&int32(int64(ch<<(uint(kI)%32))^int64(int32(-1)))) | int64(eO&ch<<(uint(kI)%32)))
	*(*uint16)(unsafe.Add(a, uint64(l0)+300)) = uint16(nX)
	nY = int32(*(*uint16)(unsafe.Add(a, uint64(l0)+296)))
	m.StepsLeft = b - 1
	Fn16612(m, f+160, f - -64, nY, n)
	a = m.M
	b = m.StepsLeft
	kJ = int32(*(*uint16)(unsafe.Add(a, uint64(l0)+300)))
	eP = int32(*(*uint16)(unsafe.Add(a, uint64(l0)+298)))
	bt = int32(uint32(eP)>>11) + 7
	eQ = bt << (uint(kG) % 32) & kH
	if int32(uint32(kJ)>>(uint(eQ)%32))&ch == ch {
		goto dd
	}
	n0 = eP&50622 | bt&7<<11 | 577
	*(*uint16)(unsafe.Add(a, uint64(n))) = uint16(n0)
	bp = b4 + base.I64_extend_i32_u(bt)&7<<4
	n1 = 65535
	if guarded && uint64(bp) >= m.MaxMem || !guarded && uint64(bp)|(m.MemSize.Load()-uint64(bp+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(bp)+8)) = uint16(n1)
	*(*int64)(unsafe.Add(a, uint64(bp))) = -4611686018427387904
	ci = 2
m:
	kO = 3
	co = int32(int64(kJ&int32(int64(kO<<(uint(eQ)%32))^int64(int32(-1)))) | int64(ci&kO<<(uint(eQ)%32)))
	goto i
B:
	if bh == 0 {
		goto de
	}
	kF = -2
df:
	b4 = iZ
	eN = kE
	eO = kF
	goto l
n:
	nV = int32(*(*uint16)(unsafe.Add(a, uint64(l0)+300)))
	kC = 3
	kD = eL << 1 & 14
	co = int32(int64(nV&int32(int64(kC<<(uint(kD)%32))^int64(int32(-1)))) | int64(eM&kC<<(uint(kD)%32)))
	goto i
C:
	if bk == 0 {
		goto dg
	}
	kB = -2
dh:
	eL = kA
	eM = kB
	goto n
c6:
	m.StepsLeft = b - 1
	Fn16612(m, f+176, f+16, ce, n)
	a = m.M
	b = m.StepsLeft
	eG = int32(*(*uint16)(unsafe.Add(a, uint64(n))))
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+184)) >= 1<<48 {
		panic(oob{})
	}
	bk = *(*int64)(unsafe.Add(a, uint64(f)+176))
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+186)) >= 1<<48 {
		panic(oob{})
	}
	eH = int32(*(*uint16)(unsafe.Add(a, uint64(f)+184)))
	eI = eH & 32767
	if eI != 0 {
		goto D
	}
	if bk == 0 {
		goto D
	}
	nS = eG | 16
	*(*uint16)(unsafe.Add(a, uint64(l0)+298)) = uint16(nS)
	kq = int32(uint32(eG) >> 11)
	bl = l0 + base.I64_extend_i32_u(kq&7)<<4
	if guarded && uint64(bl) >= m.MaxMem || !guarded && uint64(bl)|(m.MemSize.Load()-uint64(bl+330)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(bl)+328)) = uint16(eH)
	*(*int64)(unsafe.Add(a, uint64(bl)+320)) = bk
	kA = kq & 31
	goto C
c5:
	m.StepsLeft = b - 1
	Fn16612(m, f+144, f+16, ce, n)
	a = m.M
	b = m.StepsLeft
	eC = int32(*(*uint16)(unsafe.Add(a, uint64(n))))
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+152)) >= 1<<48 {
		panic(oob{})
	}
	bh = *(*int64)(unsafe.Add(a, uint64(f)+144))
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+154)) >= 1<<48 {
		panic(oob{})
	}
	eD = int32(*(*uint16)(unsafe.Add(a, uint64(f)+152)))
	eE = eD & 32767
	if eE != 0 {
		goto E
	}
	if bh == 0 {
		goto E
	}
	nR = eC | 16
	*(*uint16)(unsafe.Add(a, uint64(l0)+298)) = uint16(nR)
	iY = l0 + 320
	kn = int32(uint32(eC) >> 11)
	bi = iY + base.I64_extend_i32_u(kn&7)<<4
	if guarded && uint64(bi) >= m.MaxMem || !guarded && uint64(bi)|(m.MemSize.Load()-uint64(bi+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(bi)+8)) = uint16(eD)
	*(*int64)(unsafe.Add(a, uint64(bi))) = bh
	iZ = iY
	kE = kn & 31
	goto B
c4:
	m.StepsLeft = b - 1
	Fn16612(m, f+128, f+16, ce, n)
	a = m.M
	b = m.StepsLeft
	aV = int32(*(*uint16)(unsafe.Add(a, uint64(n))))
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+136)) >= 1<<48 {
		panic(oob{})
	}
	ay = *(*int64)(unsafe.Add(a, uint64(f)+128))
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+138)) >= 1<<48 {
		panic(oob{})
	}
	cf = int32(*(*uint16)(unsafe.Add(a, uint64(f)+136)))
	cg = cf & 32767
	if cg != 0 {
		goto di
	}
	if ay != 0 {
		iX = l0 + 320
		kk = int32(uint32(aV) >> 11)
		bf = iX + base.I64_extend_i32_u(kk&7)<<4
		if guarded && uint64(bf) >= m.MaxMem || !guarded && uint64(bf)|(m.MemSize.Load()-uint64(bf+10)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint16)(unsafe.Add(a, uint64(bf)+8)) = uint16(cf)
		*(*int64)(unsafe.Add(a, uint64(bf))) = ay
		kP = aV | 16
		i0 = iX
		kQ = kk & 31
		goto A
	}
di:
	b2 = l0 + 320
	kl = int32(uint32(aV) >> 11)
	bg = b2 + base.I64_extend_i32_u(kl&7)<<4
	if guarded && uint64(bg) >= m.MaxMem || !guarded && uint64(bg)|(m.MemSize.Load()-uint64(bg+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(bg)+8)) = uint16(cf)
	*(*int64)(unsafe.Add(a, uint64(bg))) = ay
	eB = kl & 31
	if cg == 0 {
		kP = aV
		i0 = b2
		kQ = eB
		goto A
	}
	if cg == 32767 {
		cj = aV
		en = b2
		ck = eB
		eR = 2
		goto j
	}
	if 0 <= ay {
		goto dj
	}
	km = 0
dk:
	cj = aV
	en = b2
	ck = eB
	eR = km
	goto j
dj:
	km = -2
	goto dk
E:
	b3 = l0 + 320
	ko = int32(uint32(eC) >> 11)
	bj = b3 + base.I64_extend_i32_u(ko&7)<<4
	if guarded && uint64(bj) >= m.MaxMem || !guarded && uint64(bj)|(m.MemSize.Load()-uint64(bj+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(bj)+8)) = uint16(eD)
	*(*int64)(unsafe.Add(a, uint64(bj))) = bh
	eF = ko & 31
	if eE == 0 {
		iZ = b3
		kE = eF
		goto B
	}
	if eE == 32767 {
		b4 = b3
		eN = eF
		eO = 2
		goto l
	}
	if 0 <= bh {
		goto dl
	}
	kp = 0
dm:
	b4 = b3
	eN = eF
	eO = kp
	goto l
dl:
	kp = -2
	goto dm
D:
	kr = int32(uint32(eG) >> 11)
	bm = l0 + base.I64_extend_i32_u(kr&7)<<4
	if guarded && uint64(bm) >= m.MaxMem || !guarded && uint64(bm)|(m.MemSize.Load()-uint64(bm+330)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(bm)+328)) = uint16(eH)
	*(*int64)(unsafe.Add(a, uint64(bm)+320)) = bk
	eJ = kr & 31
	if eI == 0 {
		kA = eJ
		goto C
	}
	if eI == 32767 {
		eL = eJ
		eM = 2
		goto n
	}
	if 0 <= bk {
		goto dn
	}
	ks = 0
do:
	eL = eJ
	eM = ks
	goto n
dn:
	ks = -2
	goto do
dp:
	if 0 <= el {
		goto dq
	}
	kx = 0
dr:
	eK = kx
	goto z
c7:
	if kv != 32767 {
		goto dp
	}
	eK = 2
	goto z
c8:
	kw = 1
	goto c9
dq:
	kx = -2
	goto dr
dg:
	kB = 1
	goto dh
de:
	kF = 1
	goto df
ds:
	if em == 0 {
		goto dt
	}
	kN = -2
du:
	ci = kN
	goto m
dd:
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+168)) >= 1<<48 {
		panic(oob{})
	}
	em = *(*int64)(unsafe.Add(a, uint64(f)+160))
	nZ = eP&51199 | bt&7<<11
	*(*uint16)(unsafe.Add(a, uint64(n))) = uint16(nZ)
	bo = b4 + base.I64_extend_i32_u(bt)&7<<4
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+170)) >= 1<<48 {
		panic(oob{})
	}
	kK = int32(*(*uint16)(unsafe.Add(a, uint64(f)+168)))
	if guarded && uint64(bo) >= m.MaxMem || !guarded && uint64(bo)|(m.MemSize.Load()-uint64(bo+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(bo)+8)) = uint16(kK)
	*(*int64)(unsafe.Add(a, uint64(bo))) = em
	kL = kK & 32767
	if kL == 0 {
		goto ds
	}
	if kL == 32767 {
		ci = 2
		goto m
	}
	if 0 <= em {
		goto dv
	}
	kM = 0
dw:
	ci = kM
	goto m
dv:
	kM = -2
	goto dw
dt:
	kN = 1
	goto du
db:
	kR = 1
	goto dc
dx:
	if b5 == 0 {
		goto dy
	}
	kZ = -2
dz:
	cn = kZ
	goto k
da:
	n3 = cj&51199 | cl&7<<11
	*(*uint16)(unsafe.Add(a, uint64(n))) = uint16(n3)
	kW = base.B2i32(cg == 32767) & base.B2i32(ay&9223372036854775807 != 0)
	if kW != 0 {
		goto dA
	}
	eT = 16383
dB:
	if guarded && uint64(N) >= m.MaxMem || !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(N)+8)) = uint16(eT)
	if kW != 0 {
		goto dC
	}
	b5 = int64(-9223372036854775807 - 1)
dD:
	*(*int64)(unsafe.Add(a, uint64(N))) = b5
	kX = eT & 32767
	if kX == 0 {
		goto dx
	}
	if kX == 32767 {
		cn = 2
		goto k
	}
	if 0 <= b5 {
		goto dE
	}
	kY = 0
dF:
	cn = kY
	goto k
dA:
	eT = cf
	goto dB
dC:
	b5 = ay
	goto dD
dE:
	kY = -2
	goto dF
dy:
	kZ = 1
	goto dz
}
func Fn17775(m *base.Module, l0 int64, l1 int64) {
	I := m.StepsLeft
	if I < 0 {
		I = base.StepsOut(m, I)
	}
	a := m.M
	var h, J, N, n, i, d7, d8, d9, kd, ke, bJ, kf, bK, ea, kg, eb int32
	var kh, ec, ed, ee, ef, ki, eg, kj, bL, kk, eh, ei, kl, bM, km, ej int32
	var kn, ko, bN, kp, kq, kr, ek, ks, el, em, kt, en, eo, ep, ku, eq int32
	var kv, er, bO, kw, es, et, kx, bP, ky, eu, ev, kz, ew, ex, ey, kA int32
	var kB, ez, eA, eB, kC, eC, eD, eE, eF, eG, kD, kE, eH, eI, eJ, kF int32
	var bQ, eK, eL, kG, kH, eM, eN, eO, kI, kJ, bR, kK, eP, kL, kM, a0 int32
	var kN, eQ, kO, kP, eR, bS, eS, kQ, kR, eT, bT, bU, eU, kS, eV, bV int32
	var eW, eX, eY, kT, e, a1, o, eZ, bW, bX, e0, S, e1, e2, e3, bY int32
	var bZ, e4, aj, a2, e5, e6, b0, b1, e7, e8, e9, a3, kU, kV, kW, kX int32
	var kY, kZ, k0, fa, fb, b2, b3, fc, fd, fe, a4, k1, k2, k3, k4, k5 int32
	var k6, k7, ff, fg, fh, fi, b4, b5, fj, ak, fk, fl, fm, fn, fo, fp int32
	var fq, b6, b7, fr, ac, fs, ft, fu, fv, fw, b8, b9, fx, a5, ad, fy int32
	var fz, fA, fB, ca, cb, fC, al, ae, fD, fE, fF, cc, cd, fG, fH, fI int32
	var a6, k8, k9, la, lb, lc, ld, le, fJ, ce, cf, fK, am, af, fL, fM int32
	var fN, fO, cg, ch, fP, fQ, fR, fS, an, lf, lg, lh, li, lj, lk, ll int32
	var fT, ci, fU, cj, fV, ck, a7, cl, fW, cm, lm, cn, ln, lo, lp, lq int32
	var lr, ls, fX, co, lt, cp, lu, lv, lw, lx, ly, cq, ao, lz, lA, lB int32
	var lC, lD, lE, fY, cr, cs, fZ, ap, a8, f0, f1, f2, ct, cu, f3, f4 int32
	var f5, a9, lF, lG, lH, lI, lJ, lK, lL, f6, cv, cw, f7, cx, ag, f8 int32
	var f9, ga, cy, cz, gb, aq, ar, gc, gd, lM, lN, cA, as, lO, ge, cB int32
	var lP, O, p, j, gf, gg, gh, lQ, lR, cC, lS, cD, gi, lT, gj, lU int32
	var gk, gl, gm, gn, lV, gp, lW, cE, lX, gq, gr, lY, cF, lZ, gs, l2 int32
	var l3, cG, l4, l5, l6, gt, l7, gu, gv, l8, gw, gx, gy, l9, gz, ma int32
	var gA, cH, mb, gB, gC, mc, cI, md, gD, gE, me, gF, gG, gH, mf, mg int32
	var gI, gJ, gK, mh, gL, gM, gN, gO, gP, mi, mj, gQ, gR, gS, mk, cJ int32
	var gT, gU, ml, mm, gV, gW, gX, mn, mo, cK, mp, gY, mq, mr, ba, ms int32
	var gZ, mt, mu, g0, cL, g1, mv, mw, g2, cM, cN, g3, mx, g4, cO, g5 int32
	var g6, g7, my, cP, cQ, g8, cR, mz, mA, mB, mC, mD, g9, ha, cS, cT int32
	var hb, hc, hd, bb, mE, mF, mG, mH, mI, he, cU, cV, hf, at, bc, hg int32
	var hh, hi, hj, hk, hl, mJ, hm, mK, hn, ho, hp, hq, cW, hr, cX, hs int32
	var ht, hu, bd, mL, mM, mN, mO, mP, mQ, mR, hv, hw, cY, hx, cZ, hy int32
	var hz, hA, be, mS, mT, mU, mV, mW, mX, mY, c0, mZ, bf, c1, m0, hB int32
	var m1, au, w, H, T, c2, c3, hC, c4, c5, hD, hE, hF, c6, c7, hG int32
	var c8, hH, av, hI, c9, m2, hJ, da, db, hK, hL, hM, hN, hO, dc, dd int32
	var hP, aw, ah, hQ, hR, hS, m3, hT, hU, m4, hV, de, df, hW, dg, hX int32
	var hY, hZ, dh, h0, h1, h2, m5, m6, di, h3, h4, h5, dj, m7, h6, y int32
	var z, m8, m9, na, nb, nc, bg, h7, h8, dk, h9, ia, ib, ic, id, dl int32
	var bh, nd, ie, ne, bi, nf, ig, ng, nh, ih, dm, ii, ax, ni, ij, nj int32
	var ik, nk, nl, nm, nn, no, dn, il, np, nq, nr, ns, im, in, nt, io int32
	var ip, iq, ay, nu, nv, nw, nx, ny, ir, nz, is, it, iu, iv, iw, nA int32
	var nB, ix, iy, do, iz, iA, iB, iC, iD, dp, bj, nC, iE, nD, bk, nE int32
	var iF, nF, nG, iG, dq, iH, az, nH, iI, nI, iJ, nJ, nK, nL, nM, nN int32
	var dr, nO, ds, nP, iK, dt, iL, nQ, iM, iN, iO, du, iP, nR, iQ, bl int32
	var iR, iS, iT, iU, iV, nS, iW, iX, iY, iZ, i0, i1, i2, bm, dv, dw int32
	var dx, dy, i3, i4, aA, nT, nU, i5, nV, i6, nW, i7, dz, dA, nX, dB int32
	var dC, i8, bn, i9, bo, nY, nZ, ja, n0, jb, n1, n2, aB, dD, aC, jc int32
	var jd, je, jf, jg, jh, n3, n4, n5, n6, bp, n7, ji, dE, jj, n8, jk int32
	var jl, jm, dF, jn, n9, jo, bq, jp, jq, jr, js, jt, oa, ju, jv, jw int32
	var jx, jy, jz, jA, br, dG, dH, dI, dJ, jB, jC, aD, ob, oc, jD, od int32
	var jE, oe, jF, dK, dL, of, dM, dN, jG, jH, bs, jI, og, jJ, oh, jK int32
	var oi, jL, dO, dP, dQ, dR, dS, jM, oj, dT, bt, jN, jO, jP, jQ, U int32
	var V, jR, ok, ol, om, bu, bv, on, dU, oo, op, oq, or, os, A, B int32
	var C, aE, jS, aF, aG, aH, aI, ot, ou, ov int32
	var ow, b, ox, c, oy, oz, bw, d, bx, oA, oB, aJ, aK, aL, W, dV int64
	var f, k, jT, by, dW, aM, aN, bz, dX, aO, oC, oD, oE, P, oF, oG int64
	var oH, oI, oJ, oK, oL, oM, jU, s, jV, oN, oO, oP, oQ, aP, t, jW int64
	var oR, oS, oT, oU, bA, jX, jY, bB, jZ, D, Q, K, aQ, aR, aS, aT int64
	var aU, aV, r, oV, E, oW, oX, oY, oZ, o0, o1, X, o2, o3, o4, o5 int64
	var o6, o7, o8, dY, g, l, j0, bC, dZ, aW, aX, bD, d0, aY, o9, pa int64
	var pb, R, pc, pd, pe, pf, pg, ph, pi, pj, j1, u, j2, pk, pl, pm int64
	var pn, aZ, v, j3, po, pp, pq, pr, bE, j4, j5, bF, j6, j7, F, q int64
	var d1, bG, j8, d2, d3, Y, ps, pt, pu, pv, pw, px, py, pz, pA, G int64
	var x, d4, bH, j9, d5, d6, L, pB, ai, bI, pC, pD, pE, ka, kb, kc int64
	var Z, aa, ab int64
	_ = lO
	h = 0
	ow = m.G0
	b = ow - 496
	m.G0 = b
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
		panic(oob{})
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if guarded && uint64(base.I64_extend_i32_u(J)) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(J))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(J)+int64(_consts[92]))) >= 1<<48 {
		panic(oob{})
	}
	ox = int64(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(J))+uint64(_consts[93]))))
	switch base.I32_wrap_i64(ox&7) - 1 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
		goto ab
	default:
	}
	c = b + 12
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+6)) >= 1<<48 {
		panic(oob{})
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+5)))
	n = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+2)))
	i = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+1)))
	oy = int64(*(*uint8)(unsafe.Add(a, uint64(l1))))
	switch base.I32_wrap_i64(oy) - 1 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2, 3:
		goto ae
	case 4:
		goto af
	case 5:
		goto ag
	case 6:
		goto ah
	case 7:
		goto ai
	case 8:
		goto aj
	case 9:
		goto ak
	case 10:
		goto al
	case 11:
		goto am
	case 12:
		goto an
	case 13:
		goto ao
	case 14:
		goto ap
	case 15:
		goto aq
	case 16:
		goto ar
	case 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 46, 47, 48, 49, 50, 52:
		goto as
	case 45:
		goto at
	case 51:
		goto au
	case 53:
		goto av
	default:
	}
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c))) = 0
	if !guarded && uint64(b+20)|(m.MemSize.Load()-uint64(b+20+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+20))) = 0
a:
	if guarded && uint64(b+20) >= m.MaxMem || !guarded && uint64(b+20)|(m.MemSize.Load()-uint64(b+20+4)) >= 1<<48 {
		panic(oob{})
	}
	kT = *(*int32)(unsafe.Add(a, uint64(b+20)))
	if guarded && uint64(l0+8) >= m.MaxMem || !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0+8))) = kT
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+20)) >= 1<<48 {
		panic(oob{})
	}
	oz = *(*int64)(unsafe.Add(a, uint64(b)+12))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0))) = oz
e:
	m.G0 = b + 496
	m.StepsLeft = I
	return
g:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(aI)
	*(*uint16)(unsafe.Add(a, uint64(l0)+4)) = uint16(aH)
	*(*uint16)(unsafe.Add(a, uint64(l0)+2)) = uint16(aG)
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(aF)
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+79)) >= 1<<48 {
		panic(oob{})
	}
	ot = int32(*(*uint8)(unsafe.Add(a, uint64(b)+78)))
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+9)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+8)) = uint8(ot)
	ou = int32(*(*uint8)(unsafe.Add(a, uint64(b)+77)))
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+9)) = uint8(ou)
	ov = int32(*(*uint8)(unsafe.Add(a, uint64(b)+76)))
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+11)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+10)) = uint8(ov)
	goto e
h:
	jS = 0
	aF = aE
	aG = jS
	aH = jS
	aI = h
	goto g
c:
	aF = A
	aG = B
	aH = 0
	aI = C
	goto g
k:
	if guarded && uint64(aa) >= m.MaxMem || !guarded && uint64(aa)|(m.MemSize.Load()-uint64(aa+1)) >= 1<<48 {
		panic(oob{})
	}
	on = int32(*(*uint8)(unsafe.Add(a, uint64(aa))))
	dU = 1
	oo = on & dU
	*(*uint8)(unsafe.Add(a, uint64(b)+77)) = uint8(oo)
	if guarded && uint64(Z) >= m.MaxMem || !guarded && uint64(Z)|(m.MemSize.Load()-uint64(Z+1)) >= 1<<48 {
		panic(oob{})
	}
	op = int32(*(*uint8)(unsafe.Add(a, uint64(Z))))
	oq = op & dU
	*(*uint8)(unsafe.Add(a, uint64(b)+76)) = uint8(oq)
	if guarded && uint64(ab) >= m.MaxMem || !guarded && uint64(ab)|(m.MemSize.Load()-uint64(ab+1)) >= 1<<48 {
		panic(oob{})
	}
	or = int32(*(*uint8)(unsafe.Add(a, uint64(ab))))
	os = (fW | or) & dU
	*(*uint8)(unsafe.Add(a, uint64(b)+78)) = uint8(os)
	A = fV | bv
	B = bu
	C = 0
	goto c
z:
	Z = ka
	aa = kb
	ab = kc
	bu = a7
	bv = a7
	goto k
f:
	jR = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0)+4)) = jR
	*(*uint16)(unsafe.Add(a, uint64(l0)+2)) = uint16(V)
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(U)
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+83)) >= 1<<48 {
		panic(oob{})
	}
	ok = int32(*(*uint8)(unsafe.Add(a, uint64(b)+82)))
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+9)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+8)) = uint8(ok)
	ol = int32(*(*uint8)(unsafe.Add(a, uint64(b)+81)))
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+9)) = uint8(ol)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+11)) = uint8(jR)
	om = int32(*(*uint8)(unsafe.Add(a, uint64(b)+80)))
	*(*uint8)(unsafe.Add(a, uint64(l0)+10)) = uint8(om)
	goto e
A:
	jQ = 16
	U = jQ
	V = jQ
	goto f
ab:
	if J != 49 {
		goto aw
	}
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	bI = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(bI)
	pC = int64(uint64(bI) >> 48)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(pC)
	pD = int64(uint64(bI) >> 32)
	*(*uint16)(unsafe.Add(a, uint64(l0)+4)) = uint16(pD)
	pE = int64(uint64(bI) >> 16)
	*(*uint16)(unsafe.Add(a, uint64(l0)+2)) = uint16(pE)
	dT = int32(*(*uint8)(unsafe.Add(a, uint64(l1+1))))
	bt = 1
	jN = dT & bt
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+9)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+8)) = uint8(jN)
	jO = int32(uint32(dT)>>(uint(bt)%32)) & bt
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+9)) = uint8(jO)
	jP = int32(uint32(dT)>>2) & bt
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+11)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+10)) = uint8(jP)
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+39)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+38)) = uint8(jN)
	*(*uint8)(unsafe.Add(a, uint64(b)+37)) = uint8(jO)
	*(*uint8)(unsafe.Add(a, uint64(b)+36)) = uint8(jP)
	goto e
aa:
	hB = 5
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+4)) >= 1<<48 {
		panic(oob{})
	}
	m1 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+3)))
	if 8 < uint32(m1) {
		goto ax
	}
	au = 1
ay:
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+6)) >= 1<<48 {
		panic(oob{})
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+5)))
	H = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+2)))
	T = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+1)))
	switch J - 61 {
	case 0:
		goto az
	case 1:
		goto aA
	case 2:
		goto aB
	case 3:
		goto aC
	case 4:
		goto aD
	case 5:
		goto aE
	case 6:
		goto aF
	case 7:
		goto aG
	case 8:
		goto aH
	case 9:
		goto aI
	case 10:
		goto aJ
	default:
	}
	m7 = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+87)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+86)) = uint8(m7)
	h6 = base.B2i32(uint32(T&255) < 2)
	*(*uint8)(unsafe.Add(a, uint64(b)+84)) = uint8(h6)
	*(*uint8)(unsafe.Add(a, uint64(b)+85)) = uint8(h6)
	y = int32(int64(au) | int64(int32(1)<<(uint(H&15)%32)))
	z = au
d:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0)+4)) = 0
	*(*uint16)(unsafe.Add(a, uint64(l0)+2)) = uint16(z)
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(y)
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+87)) >= 1<<48 {
		panic(oob{})
	}
	m8 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+86)))
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+9)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+8)) = uint8(m8)
	m9 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+85)))
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+9)) = uint8(m9)
	na = int32(*(*uint8)(unsafe.Add(a, uint64(b)+84)))
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+11)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+10)) = uint8(na)
	goto e
Z:
	m.StepsLeft = I - 1
	Fn17949(m, b+24, l1)
	a = m.M
	I = m.StepsLeft
	if guarded && uint64(b+32) >= m.MaxMem || !guarded && uint64(b+32)|(m.MemSize.Load()-uint64(b+32+4)) >= 1<<48 {
		panic(oob{})
	}
	m0 = *(*int32)(unsafe.Add(a, uint64(b+32)))
	if guarded && uint64(l0+8) >= m.MaxMem || !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0+8))) = m0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+32)) >= 1<<48 {
		panic(oob{})
	}
	oB = *(*int64)(unsafe.Add(a, uint64(b)+24))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0))) = oB
	goto e
aK:
	c1 = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+82)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+81)) = uint8(c1)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+83)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+82)) = uint8(c1)
	*(*uint8)(unsafe.Add(a, uint64(b)+80)) = uint8(c1)
	U = int32(1) << (uint(hk&15) % 32)
	V = h
	goto f
B:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+2)) >= 1<<48 {
		panic(oob{})
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+1)))
	switch J - 30 {
	case 0, 8:
		goto aL
	case 1:
		goto aM
	case 2:
		goto aN
	case 3:
		goto aK
	case 4:
		goto aO
	case 5, 6, 7, 9:
		goto B
	case 10:
		goto aP
	case 11:
		goto aQ
	default:
	}
	c0 = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+81)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+80)) = uint8(c0)
	mZ = 1
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+82)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+81)) = uint8(mZ)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+83)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+82)) = uint8(c0)
	U = c0
	V = h
	goto f
X:
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+6)) >= 1<<48 {
		panic(oob{})
	}
	e = int32(*(*int8)(unsafe.Add(a, uint64(l1)+5)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+3)))
	o = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+1)))
	switch J - 19 {
	case 0, 1:
		goto aR
	case 2:
		goto aS
	case 3:
		goto aT
	case 4:
		goto aU
	case 5:
		goto aV
	case 6:
		goto aW
	case 7:
		goto aX
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 21, 22, 27, 30, 33, 35, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53:
		goto B
	case 20:
		goto aY
	case 23:
		goto aZ
	case 24:
		goto a0
	case 25:
		goto a1
	case 26:
		goto a2
	case 28:
		goto a3
	case 29:
		goto a4
	case 31:
		goto a5
	case 32:
		goto a6
	case 34:
		goto a7
	case 36:
		goto a8
	case 54:
		goto a9
	default:
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint64(l1+2))))
	if eZ&16 != 0 {
		goto ba
	}
	bW = int32(1) << (uint(eZ&15) % 32)
bb:
	bX = e & 15
	if bX != 4 {
		goto bc
	}
	e0 = bW
bd:
	S = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+177)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+176)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint64(b)+96)) = uint8(S)
	e1 = 1
	e2 = int32(uint32(e)>>5) & e1
	*(*uint8)(unsafe.Add(a, uint64(b)+144)) = uint8(e2)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+337)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+336)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint64(b)+256)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint64(b)+77)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint64(b)+76)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint64(b)+78)) = uint8(e2)
	A = e0
	B = e1 << (uint(o&15) % 32)
	C = h
	goto c
o:
	eW = 1
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+11)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+10)) = uint8(eW)
	*(*uint16)(unsafe.Add(a, uint64(c)+2)) = uint16(bV)
	*(*uint16)(unsafe.Add(a, uint64(c))) = uint16(kC)
	eX = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+8)) = uint8(eX)
	*(*int32)(unsafe.Add(a, uint64(c)+4)) = eX
	eY = 29
	*(*uint8)(unsafe.Add(a, uint64(c)+9)) = uint8(base.B2i32(eW < N<<(uint(eY)%32)>>(uint(eY)%32)))
	goto a
p:
	bU = 1
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+11)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+10)) = uint8(bU)
	*(*uint16)(unsafe.Add(a, uint64(c)+2)) = uint16(bT)
	eU = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+8)) = uint8(eU)
	*(*int32)(unsafe.Add(a, uint64(c)+4)) = eU
	kS = bU << (uint(i&15) % 32)
	*(*uint16)(unsafe.Add(a, uint64(c))) = uint16(kS)
	eV = 29
	*(*uint8)(unsafe.Add(a, uint64(c)+9)) = uint8(base.B2i32(bU < N<<(uint(eV)%32)>>(uint(eV)%32)))
	goto a
be:
	eT = 0
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+4)) = eT
	if !guarded && uint64(b+19)|(m.MemSize.Load()-uint64(b+19+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+19))) = eT
	goto a
bf:
	eR = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+4)) = eR
	if !guarded && uint64(b+19)|(m.MemSize.Load()-uint64(b+19+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+19))) = eR
	bS = 1
	eS = 15
	kQ = bS << (uint(i&eS) % 32)
	*(*uint16)(unsafe.Add(a, uint64(c)+2)) = uint16(kQ)
	kR = int32(int64(bS<<(uint(int32(uint32(n&240)>>4))%32)) | int64(bS<<(uint(n&eS)%32)))
	*(*uint16)(unsafe.Add(a, uint64(c))) = uint16(kR)
	goto a
bg:
	a0 = 1
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+11)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+10)) = uint8(a0)
	kN = 256
	*(*uint16)(unsafe.Add(a, uint64(c)+8)) = uint16(kN)
	*(*int32)(unsafe.Add(a, uint64(c)+4)) = 0
	eQ = 15
	kO = a0 << (uint(i&eQ) % 32)
	*(*uint16)(unsafe.Add(a, uint64(c)+2)) = uint16(kO)
	kP = int32(int64(a0<<(uint(int32(uint32(n&240)>>4))%32)) | int64(a0<<(uint(n&eQ)%32)))
	*(*uint16)(unsafe.Add(a, uint64(c))) = uint16(kP)
	goto a
bh:
	bR = 1
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+11)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+10)) = uint8(bR)
	kK = 256
	*(*uint16)(unsafe.Add(a, uint64(c)+8)) = uint16(kK)
	*(*int32)(unsafe.Add(a, uint64(c)+4)) = 0
	eP = 15
	kL = bR << (uint(i&eP) % 32)
	*(*uint16)(unsafe.Add(a, uint64(c)+2)) = uint16(kL)
	kM = bR << (uint(n&eP) % 32)
	*(*uint16)(unsafe.Add(a, uint64(c))) = uint16(kM)
	goto a
bi:
	eM = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+4)) = eM
	if !guarded && uint64(b+19)|(m.MemSize.Load()-uint64(b+19+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+19))) = eM
	eN = 1
	eO = 15
	kI = eN << (uint(i&eO) % 32)
	*(*uint16)(unsafe.Add(a, uint64(c)+2)) = uint16(kI)
	kJ = eN << (uint(n&eO) % 32)
	*(*uint16)(unsafe.Add(a, uint64(c))) = uint16(kJ)
	goto a
bj:
	eJ = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+11)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+10)) = uint8(eJ)
	kF = 256
	*(*uint16)(unsafe.Add(a, uint64(c)+8)) = uint16(kF)
	*(*int32)(unsafe.Add(a, uint64(c)+4)) = eJ
	bQ = 1
	eK = 15
	eL = 4
	kG = int32(int64(bQ<<(uint(n&eK)%32)) | int64(eL))
	*(*uint16)(unsafe.Add(a, uint64(c))) = uint16(kG)
	kH = int32(int64(bQ<<(uint(int32(uint32(n&240)>>(uint(eL)%32)))%32)) | int64(bQ<<(uint(i&eK)%32)))
	*(*uint16)(unsafe.Add(a, uint64(c)+2)) = uint16(kH)
	goto a
bk:
	eH = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+4)) = eH
	if !guarded && uint64(b+19)|(m.MemSize.Load()-uint64(b+19+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+19))) = eH
	eI = int32(1) << (uint(i&15) % 32)
	*(*uint16)(unsafe.Add(a, uint64(c)+2)) = uint16(eI)
	*(*uint16)(unsafe.Add(a, uint64(c))) = uint16(eI)
	goto a
an:
	eG = int32(1) << (uint(i&15) % 32)
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(c)+2)) = uint16(eG)
	*(*uint16)(unsafe.Add(a, uint64(c))) = uint16(eG)
	if N == 0 {
		goto be
	}
	kD = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+11)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+10)) = uint8(kD)
	kE = 256
	*(*uint16)(unsafe.Add(a, uint64(c)+8)) = uint16(kE)
	*(*int32)(unsafe.Add(a, uint64(c)+4)) = 0
	goto a
ag:
	eE = 7
	if N&eE == eE {
		bT = 0
		goto p
	}
	eF = i & 255
	if 16 <= uint32(eF) {
		goto bl
	}
	bT = int32(1) << (uint(eF) % 32)
	goto p
af:
	ez = 1
	eA = 15
	eB = ez << (uint(i&eA) % 32)
	kC = int32(int64(eB) | int64(ez<<(uint(n&eA)%32)))
	eC = 7
	if N&eC == eC {
		bV = 0
		goto o
	}
	eD = i & 255
	if 15 < uint32(eD) {
		bV = eB
		goto o
	}
	bV = int32(1) << (uint(eD) % 32)
	goto o
as:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	ew = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+4)) = ew
	if !guarded && uint64(b+19)|(m.MemSize.Load()-uint64(b+19+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+19))) = ew
	ex = 1
	ey = 15
	kA = ex << (uint(i&ey) % 32)
	*(*uint16)(unsafe.Add(a, uint64(c)+2)) = uint16(kA)
	kB = ex << (uint(n&ey) % 32)
	*(*uint16)(unsafe.Add(a, uint64(c))) = uint16(kB)
	goto a
ar:
	switch N - 1 {
	case 0, 1, 2, 8, 9, 10:
		goto bh
	case 3, 11, 13:
		goto bg
	case 4, 5, 6, 14, 15:
		goto bf
	case 7:
		goto bi
	case 12:
		goto bj
	default:
		goto bk
	}
au:
	bP = 1
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+11)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+10)) = uint8(bP)
	ky = 256
	*(*uint16)(unsafe.Add(a, uint64(c)+8)) = uint16(ky)
	*(*int32)(unsafe.Add(a, uint64(c)+4)) = 0
	eu = 15
	ev = bP << (uint(i&eu) % 32)
	*(*uint16)(unsafe.Add(a, uint64(c)+2)) = uint16(ev)
	kz = int32(int64(int32(int64(N&2)|int64(bP<<(uint(n&eu)%32)))) | int64(ev))
	*(*uint16)(unsafe.Add(a, uint64(c))) = uint16(kz)
	goto a
av:
	bO = 1
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+11)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+10)) = uint8(bO)
	kw = 256
	*(*uint16)(unsafe.Add(a, uint64(c)+8)) = uint16(kw)
	*(*int32)(unsafe.Add(a, uint64(c)+4)) = 0
	es = 15
	et = bO << (uint(i&es) % 32)
	*(*uint16)(unsafe.Add(a, uint64(c)+2)) = uint16(et)
	kx = int32(int64(bO<<(uint(n&es)%32)) | int64(et))
	*(*uint16)(unsafe.Add(a, uint64(c))) = uint16(kx)
	goto a
aq:
	eq = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+11)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+10)) = uint8(eq)
	kv = 256
	*(*uint16)(unsafe.Add(a, uint64(c)+8)) = uint16(kv)
	*(*int32)(unsafe.Add(a, uint64(c)+4)) = eq
	er = int32(1) << (uint(i&15) % 32)
	*(*uint16)(unsafe.Add(a, uint64(c)+2)) = uint16(er)
	*(*uint16)(unsafe.Add(a, uint64(c))) = uint16(er)
	goto a
ap:
	em = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+11)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+10)) = uint8(em)
	kt = 256
	*(*uint16)(unsafe.Add(a, uint64(c)+8)) = uint16(kt)
	*(*int32)(unsafe.Add(a, uint64(c)+4)) = em
	en = 1
	eo = 15
	ep = en << (uint(i&eo) % 32)
	*(*uint16)(unsafe.Add(a, uint64(c)+2)) = uint16(ep)
	ku = int32(int64(en<<(uint(n&eo)%32)) | int64(ep))
	*(*uint16)(unsafe.Add(a, uint64(c))) = uint16(ku)
	goto a
ao:
	ek = 1
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+11)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+10)) = uint8(ek)
	ks = 256
	*(*uint16)(unsafe.Add(a, uint64(c)+8)) = uint16(ks)
	*(*int32)(unsafe.Add(a, uint64(c)+4)) = 0
	el = ek << (uint(i&15) % 32)
	*(*uint16)(unsafe.Add(a, uint64(c)+2)) = uint16(el)
	*(*uint16)(unsafe.Add(a, uint64(c))) = uint16(el)
	goto a
at:
	bN = 1
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+11)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+10)) = uint8(bN)
	kp = 5
	*(*uint16)(unsafe.Add(a, uint64(c)+2)) = uint16(kp)
	kq = 256
	*(*uint16)(unsafe.Add(a, uint64(c)+8)) = uint16(kq)
	*(*int32)(unsafe.Add(a, uint64(c)+4)) = 0
	kr = int32(int64(bN<<(uint(n&15)%32)) | int64(bN))
	*(*uint16)(unsafe.Add(a, uint64(c))) = uint16(kr)
	goto a
am:
	bM = 1
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+11)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+10)) = uint8(bM)
	km = 256
	*(*uint16)(unsafe.Add(a, uint64(c)+8)) = uint16(km)
	*(*int32)(unsafe.Add(a, uint64(c)+4)) = 0
	ej = 15
	kn = bM << (uint(i&ej) % 32)
	*(*uint16)(unsafe.Add(a, uint64(c)+2)) = uint16(kn)
	ko = bM << (uint(n&ej) % 32)
	*(*uint16)(unsafe.Add(a, uint64(c))) = uint16(ko)
	goto a
al:
	bL = 1
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+11)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+10)) = uint8(bL)
	kk = 256
	*(*uint16)(unsafe.Add(a, uint64(c)+8)) = uint16(kk)
	*(*int32)(unsafe.Add(a, uint64(c)+4)) = 0
	eh = 15
	ei = bL << (uint(i&eh) % 32)
	*(*uint16)(unsafe.Add(a, uint64(c)+2)) = uint16(ei)
	kl = int32(int64(bL<<(uint(n&eh)%32)) | int64(ei))
	*(*uint16)(unsafe.Add(a, uint64(c))) = uint16(kl)
	goto a
ak:
	ef = 1
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+11)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+10)) = uint8(ef)
	ki = 256
	*(*uint16)(unsafe.Add(a, uint64(c)+8)) = uint16(ki)
	*(*int32)(unsafe.Add(a, uint64(c)+4)) = 0
	eg = ef << (uint(i&15) % 32)
	*(*uint16)(unsafe.Add(a, uint64(c)+2)) = uint16(eg)
	kj = int32(int64(eg) | int64(int32(2)))
	*(*uint16)(unsafe.Add(a, uint64(c))) = uint16(kj)
	goto a
aj:
	ec = 1
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+11)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+10)) = uint8(ec)
	ed = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+8)) = uint8(ed)
	*(*int32)(unsafe.Add(a, uint64(c)+4)) = ed
	*(*uint8)(unsafe.Add(a, uint64(c)+9)) = uint8(base.B2i32(2 < uint32(N)))
	ee = ec << (uint(i&15) % 32)
	*(*uint16)(unsafe.Add(a, uint64(c)+2)) = uint16(ee)
	*(*uint16)(unsafe.Add(a, uint64(c))) = uint16(ee)
	goto a
ai:
	eb = 1
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+11)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+10)) = uint8(eb)
	*(*int64)(unsafe.Add(a, uint64(c)+2)) = 0
	kh = eb << (uint(i&15) % 32)
	*(*uint16)(unsafe.Add(a, uint64(c))) = uint16(kh)
	goto a
ah:
	bK = 1
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+11)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+10)) = uint8(bK)
	*(*int64)(unsafe.Add(a, uint64(c)+2)) = 0
	ea = 15
	kg = int32(int64(bK<<(uint(n&ea)%32)) | int64(bK<<(uint(i&ea)%32)))
	*(*uint16)(unsafe.Add(a, uint64(c))) = uint16(kg)
	goto a
ad:
	bJ = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+4)) = bJ
	*(*uint16)(unsafe.Add(a, uint64(c))) = uint16(bJ)
	if !guarded && uint64(b+19)|(m.MemSize.Load()-uint64(b+19+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+19))) = bJ
	kf = int32(1) << (uint(i&15) % 32)
	*(*uint16)(unsafe.Add(a, uint64(c)+2)) = uint16(kf)
	goto a
ac:
	d7 = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+4)) = d7
	if !guarded && uint64(b+19)|(m.MemSize.Load()-uint64(b+19+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+19))) = d7
	d8 = 1
	d9 = 15
	kd = d8 << (uint(i&d9) % 32)
	*(*uint16)(unsafe.Add(a, uint64(c)+2)) = uint16(kd)
	ke = d8 << (uint(n&d9) % 32)
	*(*uint16)(unsafe.Add(a, uint64(c))) = uint16(ke)
	goto a
bl:
	bT = int32(1) << (uint(i&15) % 32)
	goto p
aT:
	hh = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+79)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+78)) = uint8(hh)
	*(*uint8)(unsafe.Add(a, uint64(b)+76)) = uint8(hh)
	hi = 1
	*(*uint8)(unsafe.Add(a, uint64(b)+77)) = uint8(hi)
	hj = 16
	A = int32(int64(hi<<(uint(o&15)%32)) | int64(hj))
	B = hj
	C = h
	goto c
aR:
	he = int32(*(*uint8)(unsafe.Add(a, uint64(l1+2))))
	if he&16 != 0 {
		goto bm
	}
	cU = int32(1) << (uint(he&15) % 32)
bn:
	cV = e & 15
	if cV != 4 {
		goto bo
	}
	hf = cU
bp:
	at = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+177)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+176)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint64(b)+96)) = uint8(at)
	bc = 1
	hg = int32(uint32(e)>>5) & bc
	*(*uint8)(unsafe.Add(a, uint64(b)+144)) = uint8(hg)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+337)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+336)) = uint8(bc)
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint64(b)+256)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint64(b)+77)) = uint8(bc)
	*(*uint8)(unsafe.Add(a, uint64(b)+76)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint64(b)+78)) = uint8(hg)
	A = hf
	B = bc << (uint(o&15) % 32)
	C = h
	goto c
a9:
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	lM = int32(*(*uint16)(unsafe.Add(a, uint64(l1)+6)))
	lN = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+4)))
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+16)) >= 1<<48 {
		panic(oob{})
	}
	bw = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	cA = base.I32_wrap_i64(int64(uint64(bw) >> 32))
	as = cA & 255
	lO = base.B2i32(16 < uint32(as))
	if 16 < uint32(as) {
		cB = 0
		goto C
	}
	ge = 0
	if int32(1)<<(uint(as)%32)&127216 == ge {
		cB = ge
		goto C
	}
	cB = base.I32_wrap_i64(int64(uint64(bw)>>36)) & 240
C:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+416)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(b)+414)) = uint16(lM)
	*(*uint8)(unsafe.Add(a, uint64(b)+412)) = uint8(lN)
	*(*uint8)(unsafe.Add(a, uint64(b)+411)) = uint8(a1)
	*(*uint8)(unsafe.Add(a, uint64(b)+410)) = uint8(cB)
	*(*uint8)(unsafe.Add(a, uint64(b)+409)) = uint8(o)
	lP = 17
	*(*uint8)(unsafe.Add(a, uint64(b)+408)) = uint8(lP)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+424)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+416)) = int64(uint64(bw)>>44) & 63
	*(*uint8)(unsafe.Add(a, uint64(b)+413)) = uint8(cA)
	d = b + 256
	bx = b + 408
	O = int32(*(*uint8)(unsafe.Add(a, uint64(bx)+5)))
	p = int32(*(*uint8)(unsafe.Add(a, uint64(bx)+2)))
	j = int32(*(*uint8)(unsafe.Add(a, uint64(bx)+1)))
	oA = int64(*(*uint8)(unsafe.Add(a, uint64(bx))))
	switch base.I32_wrap_i64(oA) - 1 {
	case 0:
		goto bq
	case 1:
		goto br
	case 2, 3:
		goto bs
	case 4:
		goto bt
	case 5:
		goto bu
	case 6:
		goto bv
	case 7:
		goto bw
	case 8:
		goto bx
	case 9:
		goto by
	case 10:
		goto bz
	case 11:
		goto bA
	case 12:
		goto bB
	case 13:
		goto bC
	case 14:
		goto bD
	case 15:
		goto bE
	case 16:
		goto bF
	case 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 46, 47, 48, 49, 50, 52:
		goto bG
	case 45:
		goto bH
	case 51:
		goto bI
	case 53:
		goto bJ
	default:
	}
	*(*int64)(unsafe.Add(a, uint64(d))) = 0
	*(*int32)(unsafe.Add(a, uint64(b+264))) = 0
b:
	my = int32(*(*uint16)(unsafe.Add(a, uint64(b)+256)))
	if 16 < uint32(as) {
		cP = h
		goto D
	}
	if int32(1)<<(uint(as)%32)&127216 == 0 {
		cP = h
		goto D
	}
	cP = base.I32_wrap_i64(int64(uint64(bw)>>40)) & 15
D:
	cQ = my & -2
	g8 = cA & 255
	if 16 < uint32(g8) {
		cR = cQ
		goto E
	}
	if int32(1)<<(uint(g8)%32)&127216 == 0 {
		cR = cQ
		goto E
	}
	cR = int32(int64(int32(1)<<(uint(cP)%32)) | int64(cQ))
E:
	mz = int32(*(*uint16)(unsafe.Add(a, uint64(b)+266)))
	mA = int32(*(*uint8)(unsafe.Add(a, uint64(b)+264)))
	mB = int32(*(*uint16)(unsafe.Add(a, uint64(b)+262)))
	mC = int32(*(*uint16)(unsafe.Add(a, uint64(b)+260)))
	mD = int32(*(*uint16)(unsafe.Add(a, uint64(b)+258)))
	g9 = int32(*(*uint8)(unsafe.Add(a, uint64(l1+2))))
	ha = 1
	*(*uint8)(unsafe.Add(a, uint64(b)+96)) = uint8(ha)
	if g9&16 != 0 {
		goto bK
	}
	cS = ha << (uint(g9&15) % 32)
bL:
	cT = e & 15
	if cT != 4 {
		goto bM
	}
	hb = cS
bN:
	hc = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+144)) = uint8(hc)
	*(*uint8)(unsafe.Add(a, uint64(b)+176)) = uint8(hc)
	hd = int32(uint32(e) >> 5)
	bb = 1
	mE = hd & bb
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(mE)
	mF = mz & bb
	*(*uint8)(unsafe.Add(a, uint64(b)+76)) = uint8(mF)
	mG = int32(*(*uint8)(unsafe.Add(a, uint64(b)+96)))
	mH = mG & bb
	*(*uint8)(unsafe.Add(a, uint64(b)+77)) = uint8(mH)
	mI = (hd | mA) & bb
	*(*uint8)(unsafe.Add(a, uint64(b)+78)) = uint8(mI)
	aF = cR | hb
	aG = mD
	aH = mC
	aI = mB
	goto g
a7:
	ga = int32(*(*uint8)(unsafe.Add(a, uint64(l1+2))))
	if ga&16 != 0 {
		goto bO
	}
	cy = int32(1) << (uint(ga&15) % 32)
bP:
	cz = e & 15
	if cz != 4 {
		goto bQ
	}
	gb = cy
bR:
	aq = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+177)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+176)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint64(b)+96)) = uint8(aq)
	ar = 1
	gc = int32(uint32(e)>>5) & ar
	*(*uint8)(unsafe.Add(a, uint64(b)+144)) = uint8(gc)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+337)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+336)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint64(b)+256)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint64(b)+77)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint64(b)+76)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint64(b)+78)) = uint8(gc)
	gd = 4
	A = gb | gd
	B = int32(int64(ar<<(uint(o&15)%32)) | int64(ar<<(uint(int32(uint32(o&240)>>(uint(gd)%32)))%32)))
	C = h
	goto c
a8:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint64(l1+2))))
	if f6&16 != 0 {
		goto bS
	}
	cv = int32(1) << (uint(f6&15) % 32)
bT:
	cw = e & 15
	if cw != 4 {
		goto bU
	}
	f7 = cv
bV:
	cx = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+177)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+176)) = uint8(cx)
	*(*uint8)(unsafe.Add(a, uint64(b)+96)) = uint8(cx)
	ag = 1
	f8 = int32(uint32(e)>>5) & ag
	*(*uint8)(unsafe.Add(a, uint64(b)+144)) = uint8(f8)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+337)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+336)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint64(b)+256)) = uint8(cx)
	*(*uint8)(unsafe.Add(a, uint64(b)+77)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint64(b)+76)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint64(b)+78)) = uint8(f8)
	f9 = ag << (uint(o&15) % 32)
	A = int32(int64(f7) | int64(f9))
	B = f9
	C = h
	goto c
a6:
	f2 = int32(*(*uint8)(unsafe.Add(a, uint64(l1+2))))
	if f2&16 != 0 {
		goto bW
	}
	ct = int32(1) << (uint(f2&15) % 32)
bX:
	cu = e & 15
	if cu != 4 {
		goto bY
	}
	f3 = ct
bZ:
	f4 = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+337)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+336)) = uint8(f4)
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(f4)
	f5 = int32(uint32(e) >> 5)
	a9 = 1
	lF = f5 & a9
	*(*uint8)(unsafe.Add(a, uint64(b)+256)) = uint8(lF)
	if !guarded && m.MemSize.Load() < uint64(_consts[94]) {
		panic(oob{})
	}
	lG = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	lH = lG & a9
	*(*uint8)(unsafe.Add(a, uint64(b)+77)) = uint8(lH)
	if !guarded && m.MemSize.Load() < uint64(_consts[96]) {
		panic(oob{})
	}
	lI = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	lJ = lI & a9
	*(*uint8)(unsafe.Add(a, uint64(b)+76)) = uint8(lJ)
	lK = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	lL = (f5 | lK) & a9
	*(*uint8)(unsafe.Add(a, uint64(b)+78)) = uint8(lL)
	aE = f3
	goto h
a5:
	fY = int32(*(*uint8)(unsafe.Add(a, uint64(l1+2))))
	if fY&16 != 0 {
		goto b0
	}
	cr = int32(1) << (uint(fY&15) % 32)
b1:
	cs = e & 15
	if cs != 4 {
		goto b2
	}
	fZ = cr
b3:
	ap = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+177)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+176)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint64(b)+96)) = uint8(ap)
	a8 = 1
	f0 = int32(uint32(e)>>5) & a8
	*(*uint8)(unsafe.Add(a, uint64(b)+144)) = uint8(f0)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+337)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+336)) = uint8(a8)
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint64(b)+256)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint64(b)+77)) = uint8(a8)
	*(*uint8)(unsafe.Add(a, uint64(b)+76)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint64(b)+78)) = uint8(f0)
	f1 = a8 << (uint(o&15) % 32)
	A = int32(int64(fZ) | int64(f1))
	B = f1
	C = h
	goto c
a4:
	fT = int32(*(*uint8)(unsafe.Add(a, uint64(l1+2))))
	if fT&16 != 0 {
		goto b4
	}
	ci = int32(1) << (uint(fT&15) % 32)
b5:
	fU = 15
	cj = e & fU
	if cj != 4 {
		goto b6
	}
	fV = ci
b7:
	ck = 1
	a7 = ck << (uint(o&fU) % 32)
	cl = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+201)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+200)) = uint8(cl)
	*(*uint8)(unsafe.Add(a, uint64(b)+120)) = uint8(cl)
	fW = int32(uint32(e)>>5) & ck
	*(*uint8)(unsafe.Add(a, uint64(b)+96)) = uint8(fW)
	switch int32(uint32(e&192)>>6) - ck {
	case 0, 1:
		Z = 1046260
		aa = 1046259
		ab = 1046258
		bu = h
		bv = cl
		goto k
	case 2:
		goto b8
	default:
	}
	cm = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+144)) = uint8(cm)
	*(*uint8)(unsafe.Add(a, uint64(b)+176)) = uint8(cm)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+225)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(cm)
	if !guarded && m.MemSize.Load() < uint64(_consts[98]) {
		panic(oob{})
	}
	lm = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	cn = 1
	ln = lm & cn
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+409)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+408)) = uint8(ln)
	if !guarded && m.MemSize.Load() < uint64(_consts[100]) {
		panic(oob{})
	}
	lo = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	lp = lo & cn
	*(*uint8)(unsafe.Add(a, uint64(b)+256)) = uint8(lp)
	if !guarded && m.MemSize.Load() < uint64(_consts[101]) {
		panic(oob{})
	}
	lq = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	lr = lq & cn
	*(*uint8)(unsafe.Add(a, uint64(b)+336)) = uint8(lr)
	Z = b + 336
	aa = b + 256
	ab = b + 408
	bu = h
	bv = a7
	goto k
a3:
	fO = int32(*(*uint8)(unsafe.Add(a, uint64(l1+2))))
	if fO&16 != 0 {
		goto b9
	}
	cg = int32(1) << (uint(fO&15) % 32)
ca:
	ch = e & 15
	if ch != 4 {
		goto cb
	}
	fP = cg
cc:
	fQ = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+337)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+336)) = uint8(fQ)
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(fQ)
	fR = 5
	fS = int32(uint32(e) >> (uint(fR) % 32))
	an = 1
	lf = fS & an
	*(*uint8)(unsafe.Add(a, uint64(b)+256)) = uint8(lf)
	if !guarded && m.MemSize.Load() < uint64(_consts[102]) {
		panic(oob{})
	}
	lg = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	lh = lg & an
	*(*uint8)(unsafe.Add(a, uint64(b)+77)) = uint8(lh)
	if !guarded && m.MemSize.Load() < uint64(_consts[104]) {
		panic(oob{})
	}
	li = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	lj = li & an
	*(*uint8)(unsafe.Add(a, uint64(b)+76)) = uint8(lj)
	lk = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	ll = (fS | lk) & an
	*(*uint8)(unsafe.Add(a, uint64(b)+78)) = uint8(ll)
	A = fP | an
	B = fR
	C = h
	goto c
a2:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint64(l1+2))))
	if fJ&16 != 0 {
		goto cd
	}
	ce = int32(1) << (uint(fJ&15) % 32)
ce:
	cf = e & 15
	if cf != 4 {
		goto cf
	}
	fK = ce
cg:
	am = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+177)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+176)) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint64(b)+96)) = uint8(am)
	af = 1
	fL = int32(uint32(e)>>5) & af
	*(*uint8)(unsafe.Add(a, uint64(b)+144)) = uint8(fL)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+337)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+336)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint64(b)+256)) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint64(b)+77)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint64(b)+76)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint64(b)+78)) = uint8(fL)
	fM = af << (uint(o&15) % 32)
	if am <= e {
		goto ch
	}
	fN = am
ci:
	A = fK | fN
	B = fM
	C = h
	goto c
a1:
	fF = int32(*(*uint8)(unsafe.Add(a, uint64(l1+2))))
	if fF&16 != 0 {
		goto cj
	}
	cc = int32(1) << (uint(fF&15) % 32)
ck:
	cd = e & 15
	if cd != 4 {
		goto cl
	}
	fG = cc
cm:
	fH = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+337)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+336)) = uint8(fH)
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(fH)
	fI = int32(uint32(e) >> 5)
	a6 = 1
	k8 = fI & a6
	*(*uint8)(unsafe.Add(a, uint64(b)+256)) = uint8(k8)
	if !guarded && m.MemSize.Load() < uint64(_consts[100]) {
		panic(oob{})
	}
	k9 = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	la = k9 & a6
	*(*uint8)(unsafe.Add(a, uint64(b)+77)) = uint8(la)
	if !guarded && m.MemSize.Load() < uint64(_consts[101]) {
		panic(oob{})
	}
	lb = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	lc = lb & a6
	*(*uint8)(unsafe.Add(a, uint64(b)+76)) = uint8(lc)
	ld = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	le = (fI | ld) & a6
	*(*uint8)(unsafe.Add(a, uint64(b)+78)) = uint8(le)
	aE = fG
	goto h
aZ:
	fB = int32(*(*uint8)(unsafe.Add(a, uint64(l1+2))))
	if fB&16 != 0 {
		goto cn
	}
	ca = int32(1) << (uint(fB&15) % 32)
co:
	cb = e & 15
	if cb != 4 {
		goto cp
	}
	fC = ca
cq:
	al = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+177)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+176)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint64(b)+96)) = uint8(al)
	ae = 1
	fD = int32(uint32(e)>>5) & ae
	*(*uint8)(unsafe.Add(a, uint64(b)+144)) = uint8(fD)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+337)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+336)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint64(b)+256)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint64(b)+77)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint64(b)+76)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint64(b)+78)) = uint8(fD)
	if al <= e {
		goto cr
	}
	fE = al
cs:
	aE = fC | fE
	goto h
aY:
	fw = int32(*(*uint8)(unsafe.Add(a, uint64(l1+2))))
	if fw&16 != 0 {
		goto ct
	}
	b8 = int32(1) << (uint(fw&15) % 32)
cu:
	b9 = e & 15
	if b9 != 4 {
		goto cv
	}
	fx = b8
cw:
	a5 = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+177)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+176)) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint64(b)+96)) = uint8(a5)
	ad = 1
	fy = int32(uint32(e)>>5) & ad
	*(*uint8)(unsafe.Add(a, uint64(b)+144)) = uint8(fy)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+337)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+336)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint64(b)+256)) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint64(b)+77)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint64(b)+76)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint64(b)+78)) = uint8(fy)
	fz = ad << (uint(o&15) % 32)
	if uint32(o&255) <= 223 {
		goto cx
	}
	fA = a5
cy:
	A = int32(int64(fx) | int64(fz))
	B = fA
	C = h
	goto c
aX:
	fq = int32(*(*uint8)(unsafe.Add(a, uint64(l1+2))))
	if fq&16 != 0 {
		goto cz
	}
	b6 = int32(1) << (uint(fq&15) % 32)
cA:
	b7 = e & 15
	if b7 != 4 {
		goto cB
	}
	fr = b6
cC:
	ac = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+177)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+176)) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint64(b)+96)) = uint8(ac)
	fs = 1
	ft = int32(uint32(e)>>5) & fs
	*(*uint8)(unsafe.Add(a, uint64(b)+144)) = uint8(ft)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+225)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(ac)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+257)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+256)) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint64(b)+76)) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint64(b)+78)) = uint8(ft)
	fu = a1 & 63
	fv = base.B2i32(fu == 4) | base.B2i32(fu == 8)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+337)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+336)) = uint8(fv)
	*(*uint8)(unsafe.Add(a, uint64(b)+77)) = uint8(fv)
	aF = fr
	aG = ac
	aH = fs << (uint(o&15) % 32)
	aI = h
	goto g
aW:
	fi = int32(*(*uint8)(unsafe.Add(a, uint64(l1+2))))
	if fi&16 != 0 {
		goto cD
	}
	b4 = int32(1) << (uint(fi&15) % 32)
cE:
	b5 = e & 15
	if b5 != 4 {
		goto cF
	}
	fj = b4
cG:
	ak = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+177)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+176)) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint64(b)+96)) = uint8(ak)
	fk = 1
	fl = int32(uint32(e)>>5) & fk
	*(*uint8)(unsafe.Add(a, uint64(b)+144)) = uint8(fl)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+225)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(ak)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+257)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+256)) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint64(b)+76)) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint64(b)+78)) = uint8(fl)
	fm = 15
	fn = a1 & fm
	fo = base.B2i32(fn == 4) | base.B2i32(fn == 8)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+337)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+336)) = uint8(fo)
	*(*uint8)(unsafe.Add(a, uint64(b)+77)) = uint8(fo)
	fp = fk << (uint(o&fm) % 32)
	aF = fj
	aG = h
	aH = fp & (a1 << 25 >> 31)
	aI = fp
	goto g
aV:
	ff = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+79)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+78)) = uint8(ff)
	*(*uint8)(unsafe.Add(a, uint64(b)+76)) = uint8(ff)
	fg = 1
	*(*uint8)(unsafe.Add(a, uint64(b)+77)) = uint8(fg)
	fh = 16
	A = fh
	B = int32(int64(fg<<(uint(o&15)%32)) | int64(fh))
	C = h
	goto c
aU:
	fa = 16
	fb = int32(*(*uint8)(unsafe.Add(a, uint64(l1+2))))
	if fb&fa != 0 {
		goto cH
	}
	b2 = int32(1) << (uint(fb&15) % 32)
cI:
	b3 = e & 15
	if b3 != 4 {
		goto cJ
	}
	fc = b2
cK:
	fd = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+337)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+336)) = uint8(fd)
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(fd)
	fe = int32(uint32(e) >> 5)
	a4 = 1
	k1 = fe & a4
	*(*uint8)(unsafe.Add(a, uint64(b)+256)) = uint8(k1)
	if !guarded && m.MemSize.Load() < uint64(_consts[106]) {
		panic(oob{})
	}
	k2 = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	k3 = k2 & a4
	*(*uint8)(unsafe.Add(a, uint64(b)+77)) = uint8(k3)
	if !guarded && m.MemSize.Load() < uint64(_consts[108]) {
		panic(oob{})
	}
	k4 = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	k5 = k4 & a4
	*(*uint8)(unsafe.Add(a, uint64(b)+76)) = uint8(k5)
	k6 = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	k7 = (fe | k6) & a4
	*(*uint8)(unsafe.Add(a, uint64(b)+78)) = uint8(k7)
	A = fc | 16
	B = fa
	C = h
	goto c
a0:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint64(l1+2))))
	if e6&16 != 0 {
		goto cL
	}
	b0 = int32(1) << (uint(e6&15) % 32)
cM:
	b1 = e & 15
	if b1 != 4 {
		goto cN
	}
	e7 = b0
cO:
	e8 = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+337)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+336)) = uint8(e8)
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(e8)
	e9 = int32(uint32(e) >> 5)
	a3 = 1
	kU = e9 & a3
	*(*uint8)(unsafe.Add(a, uint64(b)+256)) = uint8(kU)
	if !guarded && m.MemSize.Load() < uint64(_consts[94]) {
		panic(oob{})
	}
	kV = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	kW = kV & a3
	*(*uint8)(unsafe.Add(a, uint64(b)+77)) = uint8(kW)
	if !guarded && m.MemSize.Load() < uint64(_consts[96]) {
		panic(oob{})
	}
	kX = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	kY = kX & a3
	*(*uint8)(unsafe.Add(a, uint64(b)+76)) = uint8(kY)
	kZ = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	k0 = (e9 | kZ) & a3
	*(*uint8)(unsafe.Add(a, uint64(b)+78)) = uint8(k0)
	aE = e7
	goto h
aS:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint64(l1+2))))
	if e3&16 != 0 {
		goto cP
	}
	bY = int32(1) << (uint(e3&15) % 32)
cQ:
	bZ = e & 15
	if bZ != 4 {
		goto cR
	}
	e4 = bY
cS:
	aj = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+177)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+176)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint64(b)+96)) = uint8(aj)
	a2 = 1
	e5 = int32(uint32(e)>>5) & a2
	*(*uint8)(unsafe.Add(a, uint64(b)+144)) = uint8(e5)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+337)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+336)) = uint8(a2)
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint64(b)+256)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint64(b)+77)) = uint8(a2)
	*(*uint8)(unsafe.Add(a, uint64(b)+76)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint64(b)+78)) = uint8(e5)
	aE = int32(int64(e4) | int64(a2<<(uint(o&15)%32)))
	goto h
ba:
	bW = 0
	goto bb
bc:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+409)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+408)) = uint8(bX)
	e0 = int32(int64(int32(1)<<(uint(bX)%32)) | int64(bW))
	goto bd
cP:
	bY = 0
	goto cQ
cR:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+409)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+408)) = uint8(bZ)
	e4 = int32(int64(int32(1)<<(uint(bZ)%32)) | int64(bY))
	goto cS
cL:
	b0 = 0
	goto cM
cN:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+409)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+408)) = uint8(b1)
	e7 = int32(int64(int32(1)<<(uint(b1)%32)) | int64(b0))
	goto cO
cH:
	b2 = 0
	goto cI
cJ:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+409)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+408)) = uint8(b3)
	fc = int32(int64(int32(1)<<(uint(b3)%32)) | int64(b2))
	goto cK
cD:
	b4 = 0
	goto cE
cF:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+409)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+408)) = uint8(b5)
	fj = int32(int64(int32(1)<<(uint(b5)%32)) | int64(b4))
	goto cG
cz:
	b6 = 0
	goto cA
cB:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+409)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+408)) = uint8(b7)
	fr = int32(int64(int32(1)<<(uint(b7)%32)) | int64(b6))
	goto cC
ct:
	b8 = 0
	goto cu
cv:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+409)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+408)) = uint8(b9)
	fx = int32(int64(int32(1)<<(uint(b9)%32)) | int64(b8))
	goto cw
cx:
	fA = fz
	goto cy
cn:
	ca = 0
	goto co
cp:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+409)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+408)) = uint8(cb)
	fC = int32(int64(int32(1)<<(uint(cb)%32)) | int64(ca))
	goto cq
cr:
	fE = ae << (uint(o&15) % 32)
	goto cs
cj:
	cc = 0
	goto ck
cl:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+409)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+408)) = uint8(cd)
	fG = int32(int64(int32(1)<<(uint(cd)%32)) | int64(cc))
	goto cm
cd:
	ce = 0
	goto ce
cf:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+409)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+408)) = uint8(cf)
	fK = int32(int64(int32(1)<<(uint(cf)%32)) | int64(ce))
	goto cg
ch:
	fN = fM
	goto ci
b9:
	cg = 0
	goto ca
cb:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+409)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+408)) = uint8(ch)
	fP = int32(int64(int32(1)<<(uint(ch)%32)) | int64(cg))
	goto cc
b4:
	ci = 0
	goto b5
b6:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+409)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+408)) = uint8(cj)
	fV = int32(int64(int32(1)<<(uint(cj)%32)) | int64(ci))
	goto b7
b8:
	switch int32(uint32(o)>>5) & 3 {
	case 0:
		goto cT
	case 1:
		goto cU
	default:
	}
	cq = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+144)) = uint8(cq)
	*(*uint8)(unsafe.Add(a, uint64(b)+176)) = uint8(cq)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+225)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(cq)
	ao = 1
	if !guarded && m.MemSize.Load() < uint64(_consts[98]) {
		panic(oob{})
	}
	lz = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	lA = lz & ao
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+409)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+408)) = uint8(lA)
	if !guarded && m.MemSize.Load() < uint64(_consts[100]) {
		panic(oob{})
	}
	lB = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	lC = lB & ao
	*(*uint8)(unsafe.Add(a, uint64(b)+256)) = uint8(lC)
	if !guarded && m.MemSize.Load() < uint64(_consts[101]) {
		panic(oob{})
	}
	lD = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	lE = lD & ao
	*(*uint8)(unsafe.Add(a, uint64(b)+336)) = uint8(lE)
	Z = b + 336
	aa = b + 256
	ab = b + 408
	bu = ao
	bv = int32(int64(a7) | int64(ao))
	goto k
cU:
	co = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+144)) = uint8(co)
	*(*uint8)(unsafe.Add(a, uint64(b)+176)) = uint8(co)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+225)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(co)
	if !guarded && m.MemSize.Load() < uint64(_consts[98]) {
		panic(oob{})
	}
	lt = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	cp = 1
	lu = lt & cp
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+409)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+408)) = uint8(lu)
	if !guarded && m.MemSize.Load() < uint64(_consts[100]) {
		panic(oob{})
	}
	lv = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	lw = lv & cp
	*(*uint8)(unsafe.Add(a, uint64(b)+256)) = uint8(lw)
	if !guarded && m.MemSize.Load() < uint64(_consts[101]) {
		panic(oob{})
	}
	lx = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	ly = lx & cp
	*(*uint8)(unsafe.Add(a, uint64(b)+336)) = uint8(ly)
	ka = b + 336
	kb = b + 256
	kc = b + 408
	goto z
cT:
	ls = 1
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+257)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+256)) = uint8(ls)
	fX = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+409)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+408)) = uint8(fX)
	*(*uint8)(unsafe.Add(a, uint64(b)+336)) = uint8(fX)
	ka = b + 336
	kb = b + 256
	kc = b + 408
	goto z
b0:
	cr = 0
	goto b1
b2:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+409)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+408)) = uint8(cs)
	fZ = int32(int64(int32(1)<<(uint(cs)%32)) | int64(cr))
	goto b3
bW:
	ct = 0
	goto bX
bY:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+409)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+408)) = uint8(cu)
	f3 = int32(int64(int32(1)<<(uint(cu)%32)) | int64(ct))
	goto bZ
bS:
	cv = 0
	goto bT
bU:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+409)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+408)) = uint8(cw)
	f7 = int32(int64(int32(1)<<(uint(cw)%32)) | int64(cv))
	goto bV
bO:
	cy = 0
	goto bP
bQ:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+409)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+408)) = uint8(cz)
	gb = int32(int64(int32(1)<<(uint(cz)%32)) | int64(cy))
	goto bR
q:
	g5 = 1
	*(*uint8)(unsafe.Add(a, uint64(d)+10)) = uint8(g5)
	*(*uint16)(unsafe.Add(a, uint64(d)+2)) = uint16(cO)
	*(*uint16)(unsafe.Add(a, uint64(d))) = uint16(mh)
	g6 = 0
	*(*uint8)(unsafe.Add(a, uint64(d)+8)) = uint8(g6)
	*(*int32)(unsafe.Add(a, uint64(d)+4)) = g6
	g7 = 29
	*(*uint8)(unsafe.Add(a, uint64(d)+9)) = uint8(base.B2i32(g5 < O<<(uint(g7)%32)>>(uint(g7)%32)))
	goto b
r:
	cN = 1
	*(*uint8)(unsafe.Add(a, uint64(d)+10)) = uint8(cN)
	*(*uint16)(unsafe.Add(a, uint64(d)+2)) = uint16(cM)
	g3 = 0
	*(*uint8)(unsafe.Add(a, uint64(d)+8)) = uint8(g3)
	*(*int32)(unsafe.Add(a, uint64(d)+4)) = g3
	mx = cN << (uint(j&15) % 32)
	*(*uint16)(unsafe.Add(a, uint64(d))) = uint16(mx)
	g4 = 29
	*(*uint8)(unsafe.Add(a, uint64(d)+9)) = uint8(base.B2i32(cN < O<<(uint(g4)%32)>>(uint(g4)%32)))
	goto b
cV:
	g2 = 0
	*(*int32)(unsafe.Add(a, uint64(d)+4)) = g2
	*(*int32)(unsafe.Add(a, uint64(b+263))) = g2
	goto b
cW:
	g0 = 0
	*(*int32)(unsafe.Add(a, uint64(d)+4)) = g0
	*(*int32)(unsafe.Add(a, uint64(b+263))) = g0
	cL = 1
	g1 = 15
	mv = cL << (uint(j&g1) % 32)
	*(*uint16)(unsafe.Add(a, uint64(d)+2)) = uint16(mv)
	mw = int32(int64(cL<<(uint(int32(uint32(p&240)>>4))%32)) | int64(cL<<(uint(p&g1)%32)))
	*(*uint16)(unsafe.Add(a, uint64(d))) = uint16(mw)
	goto b
cX:
	ba = 1
	*(*uint8)(unsafe.Add(a, uint64(d)+10)) = uint8(ba)
	ms = 256
	*(*uint16)(unsafe.Add(a, uint64(d)+8)) = uint16(ms)
	*(*int32)(unsafe.Add(a, uint64(d)+4)) = 0
	gZ = 15
	mt = ba << (uint(j&gZ) % 32)
	*(*uint16)(unsafe.Add(a, uint64(d)+2)) = uint16(mt)
	mu = int32(int64(ba<<(uint(int32(uint32(p&240)>>4))%32)) | int64(ba<<(uint(p&gZ)%32)))
	*(*uint16)(unsafe.Add(a, uint64(d))) = uint16(mu)
	goto b
cY:
	cK = 1
	*(*uint8)(unsafe.Add(a, uint64(d)+10)) = uint8(cK)
	mp = 256
	*(*uint16)(unsafe.Add(a, uint64(d)+8)) = uint16(mp)
	*(*int32)(unsafe.Add(a, uint64(d)+4)) = 0
	gY = 15
	mq = cK << (uint(j&gY) % 32)
	*(*uint16)(unsafe.Add(a, uint64(d)+2)) = uint16(mq)
	mr = cK << (uint(p&gY) % 32)
	*(*uint16)(unsafe.Add(a, uint64(d))) = uint16(mr)
	goto b
cZ:
	gV = 0
	*(*int32)(unsafe.Add(a, uint64(d)+4)) = gV
	*(*int32)(unsafe.Add(a, uint64(b+263))) = gV
	gW = 1
	gX = 15
	mn = gW << (uint(j&gX) % 32)
	*(*uint16)(unsafe.Add(a, uint64(d)+2)) = uint16(mn)
	mo = gW << (uint(p&gX) % 32)
	*(*uint16)(unsafe.Add(a, uint64(d))) = uint16(mo)
	goto b
c0:
	gS = 0
	*(*uint8)(unsafe.Add(a, uint64(d)+10)) = uint8(gS)
	mk = 256
	*(*uint16)(unsafe.Add(a, uint64(d)+8)) = uint16(mk)
	*(*int32)(unsafe.Add(a, uint64(d)+4)) = gS
	cJ = 1
	gT = 15
	gU = 4
	ml = int32(int64(cJ<<(uint(p&gT)%32)) | int64(gU))
	*(*uint16)(unsafe.Add(a, uint64(d))) = uint16(ml)
	mm = int32(int64(cJ<<(uint(int32(uint32(p&240)>>(uint(gU)%32)))%32)) | int64(cJ<<(uint(j&gT)%32)))
	*(*uint16)(unsafe.Add(a, uint64(d)+2)) = uint16(mm)
	goto b
c1:
	gQ = 0
	*(*int32)(unsafe.Add(a, uint64(d)+4)) = gQ
	*(*int32)(unsafe.Add(a, uint64(b+263))) = gQ
	gR = int32(1) << (uint(j&15) % 32)
	*(*uint16)(unsafe.Add(a, uint64(d)+2)) = uint16(gR)
	*(*uint16)(unsafe.Add(a, uint64(d))) = uint16(gR)
	goto b
bB:
	gP = int32(1) << (uint(j&15) % 32)
	*(*uint16)(unsafe.Add(a, uint64(d)+2)) = uint16(gP)
	*(*uint16)(unsafe.Add(a, uint64(d))) = uint16(gP)
	if O == 0 {
		goto cV
	}
	mi = 1
	*(*uint8)(unsafe.Add(a, uint64(d)+10)) = uint8(mi)
	mj = 256
	*(*uint16)(unsafe.Add(a, uint64(d)+8)) = uint16(mj)
	*(*int32)(unsafe.Add(a, uint64(d)+4)) = 0
	goto b
bu:
	gN = 7
	if O&gN == gN {
		cM = 0
		goto r
	}
	gO = j & 255
	if 16 <= uint32(gO) {
		goto c2
	}
	cM = int32(1) << (uint(gO) % 32)
	goto r
bt:
	gI = 1
	gJ = 15
	gK = gI << (uint(j&gJ) % 32)
	mh = int32(int64(gK) | int64(gI<<(uint(p&gJ)%32)))
	gL = 7
	if O&gL == gL {
		cO = 0
		goto q
	}
	gM = j & 255
	if 15 < uint32(gM) {
		cO = gK
		goto q
	}
	cO = int32(1) << (uint(gM) % 32)
	goto q
bG:
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	gF = 0
	*(*int32)(unsafe.Add(a, uint64(d)+4)) = gF
	*(*int32)(unsafe.Add(a, uint64(b+263))) = gF
	gG = 1
	gH = 15
	mf = gG << (uint(j&gH) % 32)
	*(*uint16)(unsafe.Add(a, uint64(d)+2)) = uint16(mf)
	mg = gG << (uint(p&gH) % 32)
	*(*uint16)(unsafe.Add(a, uint64(d))) = uint16(mg)
	goto b
bF:
	switch O - 1 {
	case 0, 1, 2, 8, 9, 10:
		goto cY
	case 3, 11, 13:
		goto cX
	case 4, 5, 6, 14, 15:
		goto cW
	case 7:
		goto cZ
	case 12:
		goto c0
	default:
		goto c1
	}
bI:
	cI = 1
	*(*uint8)(unsafe.Add(a, uint64(d)+10)) = uint8(cI)
	md = 256
	*(*uint16)(unsafe.Add(a, uint64(d)+8)) = uint16(md)
	*(*int32)(unsafe.Add(a, uint64(d)+4)) = 0
	gD = 15
	gE = cI << (uint(j&gD) % 32)
	*(*uint16)(unsafe.Add(a, uint64(d)+2)) = uint16(gE)
	me = int32(int64(int32(int64(O&2)|int64(cI<<(uint(p&gD)%32)))) | int64(gE))
	*(*uint16)(unsafe.Add(a, uint64(d))) = uint16(me)
	goto b
bJ:
	cH = 1
	*(*uint8)(unsafe.Add(a, uint64(d)+10)) = uint8(cH)
	mb = 256
	*(*uint16)(unsafe.Add(a, uint64(d)+8)) = uint16(mb)
	*(*int32)(unsafe.Add(a, uint64(d)+4)) = 0
	gB = 15
	gC = cH << (uint(j&gB) % 32)
	*(*uint16)(unsafe.Add(a, uint64(d)+2)) = uint16(gC)
	mc = int32(int64(cH<<(uint(p&gB)%32)) | int64(gC))
	*(*uint16)(unsafe.Add(a, uint64(d))) = uint16(mc)
	goto b
bE:
	gz = 0
	*(*uint8)(unsafe.Add(a, uint64(d)+10)) = uint8(gz)
	ma = 256
	*(*uint16)(unsafe.Add(a, uint64(d)+8)) = uint16(ma)
	*(*int32)(unsafe.Add(a, uint64(d)+4)) = gz
	gA = int32(1) << (uint(j&15) % 32)
	*(*uint16)(unsafe.Add(a, uint64(d)+2)) = uint16(gA)
	*(*uint16)(unsafe.Add(a, uint64(d))) = uint16(gA)
	goto b
bD:
	gv = 0
	*(*uint8)(unsafe.Add(a, uint64(d)+10)) = uint8(gv)
	l8 = 256
	*(*uint16)(unsafe.Add(a, uint64(d)+8)) = uint16(l8)
	*(*int32)(unsafe.Add(a, uint64(d)+4)) = gv
	gw = 1
	gx = 15
	gy = gw << (uint(j&gx) % 32)
	*(*uint16)(unsafe.Add(a, uint64(d)+2)) = uint16(gy)
	l9 = int32(int64(gw<<(uint(p&gx)%32)) | int64(gy))
	*(*uint16)(unsafe.Add(a, uint64(d))) = uint16(l9)
	goto b
bC:
	gt = 1
	*(*uint8)(unsafe.Add(a, uint64(d)+10)) = uint8(gt)
	l7 = 256
	*(*uint16)(unsafe.Add(a, uint64(d)+8)) = uint16(l7)
	*(*int32)(unsafe.Add(a, uint64(d)+4)) = 0
	gu = gt << (uint(j&15) % 32)
	*(*uint16)(unsafe.Add(a, uint64(d)+2)) = uint16(gu)
	*(*uint16)(unsafe.Add(a, uint64(d))) = uint16(gu)
	goto b
bH:
	cG = 1
	*(*uint8)(unsafe.Add(a, uint64(d)+10)) = uint8(cG)
	l4 = 5
	*(*uint16)(unsafe.Add(a, uint64(d)+2)) = uint16(l4)
	l5 = 256
	*(*uint16)(unsafe.Add(a, uint64(d)+8)) = uint16(l5)
	*(*int32)(unsafe.Add(a, uint64(d)+4)) = 0
	l6 = int32(int64(cG<<(uint(p&15)%32)) | int64(cG))
	*(*uint16)(unsafe.Add(a, uint64(d))) = uint16(l6)
	goto b
bA:
	cF = 1
	*(*uint8)(unsafe.Add(a, uint64(d)+10)) = uint8(cF)
	lZ = 256
	*(*uint16)(unsafe.Add(a, uint64(d)+8)) = uint16(lZ)
	*(*int32)(unsafe.Add(a, uint64(d)+4)) = 0
	gs = 15
	l2 = cF << (uint(j&gs) % 32)
	*(*uint16)(unsafe.Add(a, uint64(d)+2)) = uint16(l2)
	l3 = cF << (uint(p&gs) % 32)
	*(*uint16)(unsafe.Add(a, uint64(d))) = uint16(l3)
	goto b
bz:
	cE = 1
	*(*uint8)(unsafe.Add(a, uint64(d)+10)) = uint8(cE)
	lX = 256
	*(*uint16)(unsafe.Add(a, uint64(d)+8)) = uint16(lX)
	*(*int32)(unsafe.Add(a, uint64(d)+4)) = 0
	gq = 15
	gr = cE << (uint(j&gq) % 32)
	*(*uint16)(unsafe.Add(a, uint64(d)+2)) = uint16(gr)
	lY = int32(int64(cE<<(uint(p&gq)%32)) | int64(gr))
	*(*uint16)(unsafe.Add(a, uint64(d))) = uint16(lY)
	goto b
by:
	gn = 1
	*(*uint8)(unsafe.Add(a, uint64(d)+10)) = uint8(gn)
	lV = 256
	*(*uint16)(unsafe.Add(a, uint64(d)+8)) = uint16(lV)
	*(*int32)(unsafe.Add(a, uint64(d)+4)) = 0
	gp = gn << (uint(j&15) % 32)
	*(*uint16)(unsafe.Add(a, uint64(d)+2)) = uint16(gp)
	lW = int32(int64(gp) | int64(int32(2)))
	*(*uint16)(unsafe.Add(a, uint64(d))) = uint16(lW)
	goto b
bx:
	gk = 1
	*(*uint8)(unsafe.Add(a, uint64(d)+10)) = uint8(gk)
	gl = 0
	*(*uint8)(unsafe.Add(a, uint64(d)+8)) = uint8(gl)
	*(*int32)(unsafe.Add(a, uint64(d)+4)) = gl
	*(*uint8)(unsafe.Add(a, uint64(d)+9)) = uint8(base.B2i32(2 < uint32(O)))
	gm = gk << (uint(j&15) % 32)
	*(*uint16)(unsafe.Add(a, uint64(d)+2)) = uint16(gm)
	*(*uint16)(unsafe.Add(a, uint64(d))) = uint16(gm)
	goto b
bw:
	gj = 1
	*(*uint8)(unsafe.Add(a, uint64(d)+10)) = uint8(gj)
	*(*int64)(unsafe.Add(a, uint64(d)+2)) = 0
	lU = gj << (uint(j&15) % 32)
	*(*uint16)(unsafe.Add(a, uint64(d))) = uint16(lU)
	goto b
bv:
	cD = 1
	*(*uint8)(unsafe.Add(a, uint64(d)+10)) = uint8(cD)
	*(*int64)(unsafe.Add(a, uint64(d)+2)) = 0
	gi = 15
	lT = int32(int64(cD<<(uint(p&gi)%32)) | int64(cD<<(uint(j&gi)%32)))
	*(*uint16)(unsafe.Add(a, uint64(d))) = uint16(lT)
	goto b
br:
	cC = 0
	*(*int32)(unsafe.Add(a, uint64(d)+4)) = cC
	*(*uint16)(unsafe.Add(a, uint64(d))) = uint16(cC)
	*(*int32)(unsafe.Add(a, uint64(b+263))) = cC
	lS = int32(1) << (uint(j&15) % 32)
	*(*uint16)(unsafe.Add(a, uint64(d)+2)) = uint16(lS)
	goto b
bq:
	gf = 0
	*(*int32)(unsafe.Add(a, uint64(d)+4)) = gf
	*(*int32)(unsafe.Add(a, uint64(b+263))) = gf
	gg = 1
	gh = 15
	lQ = gg << (uint(j&gh) % 32)
	*(*uint16)(unsafe.Add(a, uint64(d)+2)) = uint16(lQ)
	lR = gg << (uint(p&gh) % 32)
	*(*uint16)(unsafe.Add(a, uint64(d))) = uint16(lR)
	goto b
c2:
	cM = int32(1) << (uint(j&15) % 32)
	goto r
bK:
	cS = 0
	goto bL
bM:
	*(*uint8)(unsafe.Add(a, uint64(b)+336)) = uint8(cT)
	hb = int32(int64(int32(1)<<(uint(cT)%32)) | int64(cS))
	goto bN
bm:
	cU = 0
	goto bn
bo:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+409)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+408)) = uint8(cV)
	hf = int32(int64(int32(1)<<(uint(cV)%32)) | int64(cU))
	goto bp
aL:
	bf = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+82)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+81)) = uint8(bf)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+83)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+82)) = uint8(bf)
	*(*uint8)(unsafe.Add(a, uint64(b)+80)) = uint8(bf)
	U = bf
	V = h
	goto f
aQ:
	hv = 16
	if !guarded && uint64(l1+2)|(m.MemSize.Load()-uint64(l1+2+1)) >= 1<<48 {
		panic(oob{})
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint64(l1+2))))
	if hw&hv != 0 {
		goto c3
	}
	cY = int32(1) << (uint(hw&15) % 32)
c4:
	if !guarded && uint64(l1+5)|(m.MemSize.Load()-uint64(l1+5+1)) >= 1<<48 {
		panic(oob{})
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint64(l1+5))))
	cZ = hx & 15
	if cZ != 4 {
		goto c5
	}
	hy = cY
c6:
	hz = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+337)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+336)) = uint8(hz)
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(hz)
	hA = int32(uint32(hx) >> 5)
	be = 1
	mS = hA & be
	*(*uint8)(unsafe.Add(a, uint64(b)+256)) = uint8(mS)
	if !guarded && m.MemSize.Load() < uint64(_consts[106]) {
		panic(oob{})
	}
	mT = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	mU = mT & be
	*(*uint8)(unsafe.Add(a, uint64(b)+81)) = uint8(mU)
	if !guarded && m.MemSize.Load() < uint64(_consts[108]) {
		panic(oob{})
	}
	mV = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	mW = mV & be
	*(*uint8)(unsafe.Add(a, uint64(b)+80)) = uint8(mW)
	mX = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	mY = (hA | mX) & be
	*(*uint8)(unsafe.Add(a, uint64(b)+82)) = uint8(mY)
	U = hy | 16
	V = hv
	goto f
aP:
	if !guarded && uint64(l1+2)|(m.MemSize.Load()-uint64(l1+2+1)) >= 1<<48 {
		panic(oob{})
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint64(l1+2))))
	if hq&16 != 0 {
		goto c7
	}
	cW = int32(1) << (uint(hq&15) % 32)
c8:
	if !guarded && uint64(l1+5)|(m.MemSize.Load()-uint64(l1+5+1)) >= 1<<48 {
		panic(oob{})
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint64(l1+5))))
	cX = hr & 15
	if cX != 4 {
		goto c9
	}
	hs = cW
da:
	ht = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+337)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+336)) = uint8(ht)
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(ht)
	hu = int32(uint32(hr) >> 5)
	bd = 1
	mL = hu & bd
	*(*uint8)(unsafe.Add(a, uint64(b)+256)) = uint8(mL)
	if !guarded && m.MemSize.Load() < uint64(_consts[94]) {
		panic(oob{})
	}
	mM = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	mN = mM & bd
	*(*uint8)(unsafe.Add(a, uint64(b)+81)) = uint8(mN)
	if !guarded && m.MemSize.Load() < uint64(_consts[96]) {
		panic(oob{})
	}
	mO = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	mP = mO & bd
	*(*uint8)(unsafe.Add(a, uint64(b)+80)) = uint8(mP)
	mQ = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	mR = (hu | mQ) & bd
	*(*uint8)(unsafe.Add(a, uint64(b)+82)) = uint8(mR)
	U = hs
	V = h
	goto f
aO:
	hn = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+83)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+82)) = uint8(hn)
	*(*uint8)(unsafe.Add(a, uint64(b)+80)) = uint8(hn)
	ho = 1
	*(*uint8)(unsafe.Add(a, uint64(b)+81)) = uint8(ho)
	hp = 16
	U = int32(int64(ho<<(uint(hk&15)%32)) | int64(hp))
	V = hp
	goto f
aN:
	hm = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+83)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+82)) = uint8(hm)
	mK = 1
	*(*uint8)(unsafe.Add(a, uint64(b)+81)) = uint8(mK)
	*(*uint8)(unsafe.Add(a, uint64(b)+80)) = uint8(hm)
	goto A
aM:
	hl = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+83)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+82)) = uint8(hl)
	mJ = 1
	*(*uint8)(unsafe.Add(a, uint64(b)+81)) = uint8(mJ)
	*(*uint8)(unsafe.Add(a, uint64(b)+80)) = uint8(hl)
	goto A
c7:
	cW = 0
	goto c8
c9:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+409)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+408)) = uint8(cX)
	hs = int32(int64(int32(1)<<(uint(cX)%32)) | int64(cW))
	goto da
c3:
	cY = 0
	goto c4
c5:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+409)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+408)) = uint8(cZ)
	hy = int32(int64(int32(1)<<(uint(cZ)%32)) | int64(cY))
	goto c6
ax:
	au = hB
	goto ay
F:
	h5 = 1
	if guarded && uint64(aJ) >= m.MaxMem || !guarded && uint64(aJ)|(m.MemSize.Load()-uint64(aJ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aJ))) = uint8(h5)
	dj = 0
	if guarded && uint64(aL) >= m.MaxMem || !guarded && uint64(aL)|(m.MemSize.Load()-uint64(aL+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aL))) = uint8(dj)
	if guarded && uint64(aK) >= m.MaxMem || !guarded && uint64(aK)|(m.MemSize.Load()-uint64(aK+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aK))) = uint8(dj)
	*(*uint8)(unsafe.Add(a, uint64(b)+86)) = uint8(hY)
	*(*uint8)(unsafe.Add(a, uint64(b)+85)) = uint8(h5)
	*(*uint8)(unsafe.Add(a, uint64(b)+84)) = uint8(dj)
	y = int32(int64(hW) | int64(hZ))
	z = h4
	goto d
db:
	aJ = b + 256
	aK = b + 408
	h4 = hZ
	aL = b + 336
	goto F
aJ:
	m5 = 1
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+86)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+85)) = uint8(m5)
	m6 = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+87)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+86)) = uint8(m6)
	di = w & 255
	h3 = 5
	*(*uint8)(unsafe.Add(a, uint64(b)+84)) = uint8(base.B2i32(di != h3))
	y = base.B2i32(4 < uint32(di))
	z = base.B2i32(di == h3)
	goto d
aI:
	dh = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+86)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+85)) = uint8(dh)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+87)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+86)) = uint8(dh)
	*(*uint8)(unsafe.Add(a, uint64(b)+84)) = uint8(dh)
	h0 = 1
	h1 = 15
	h2 = int32(int64(h0<<(uint(H&h1)%32)) | int64(h0<<(uint(T&h1)%32)))
	y = h2
	z = h2
	goto d
aH:
	hV = 0
	if H&16 != 0 {
		goto dc
	}
	de = int32(1) << (uint(H&15) % 32)
dd:
	df = w & 15
	if df != 4 {
		goto de
	}
	hW = de
df:
	dg = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+201)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+200)) = uint8(dg)
	*(*uint8)(unsafe.Add(a, uint64(b)+120)) = uint8(dg)
	hX = 1
	hY = int32(uint32(w)>>5) & hX
	*(*uint8)(unsafe.Add(a, uint64(b)+96)) = uint8(hY)
	hZ = hX << (uint(T&15) % 32)
	if w&64 == dg {
		goto db
	}
	aJ = b + 144
	aK = b + 224
	h4 = hV
	aL = b + 176
	goto F
aG:
	hU = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+87)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+86)) = uint8(hU)
	m4 = 1
	*(*uint8)(unsafe.Add(a, uint64(b)+85)) = uint8(m4)
	*(*uint8)(unsafe.Add(a, uint64(b)+84)) = uint8(hU)
	y = 32
	z = 48
	goto d
aF:
	hS = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+87)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+86)) = uint8(hS)
	m3 = 1
	*(*uint8)(unsafe.Add(a, uint64(b)+85)) = uint8(m3)
	*(*uint8)(unsafe.Add(a, uint64(b)+84)) = uint8(hS)
	hT = 16
	y = hT
	z = hT
	goto d
aE:
	hO = 0
	if H&16 != 0 {
		goto dg
	}
	dc = int32(1) << (uint(H&15) % 32)
dh:
	dd = w & 15
	if dd != 4 {
		goto di
	}
	hP = dc
dj:
	aw = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+177)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+176)) = uint8(aw)
	*(*uint8)(unsafe.Add(a, uint64(b)+96)) = uint8(aw)
	ah = 1
	hQ = int32(uint32(w)>>5) & ah
	*(*uint8)(unsafe.Add(a, uint64(b)+144)) = uint8(hQ)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+337)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+336)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint64(b)+256)) = uint8(aw)
	*(*uint8)(unsafe.Add(a, uint64(b)+85)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint64(b)+84)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint64(b)+86)) = uint8(hQ)
	if aw <= base.I32_extend8_s(w) {
		goto dk
	}
	hR = aw
dl:
	y = hP | hR
	z = hO
	goto d
aD:
	db = 1
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+85)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+84)) = uint8(db)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+86)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+85)) = uint8(db)
	hK = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+87)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+86)) = uint8(hK)
	hL = db << (uint(T&15) % 32)
	if w&3 != 0 {
		goto dm
	}
	hM = hK
dn:
	if w&4 != 0 {
		goto do
	}
	hN = int32(1) << (uint(H&15) % 32)
dp:
	y = int32(int64(hN) | int64(hL))
	z = hM
	goto d
aC:
	da = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+86)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+85)) = uint8(da)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+87)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+86)) = uint8(da)
	*(*uint8)(unsafe.Add(a, uint64(b)+84)) = uint8(da)
	y = hB
	z = 4
	goto d
aB:
	c9 = 1
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+85)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+84)) = uint8(c9)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+86)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+85)) = uint8(c9)
	m2 = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+87)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+86)) = uint8(m2)
	hJ = c9 << (uint(T&15) % 32)
	y = int32(int64(hJ) | int64(w&2))
	z = hJ
	goto d
aA:
	hF = 0
	if H&16 != 0 {
		goto dq
	}
	c6 = int32(1) << (uint(H&15) % 32)
dr:
	c7 = w & 15
	if c7 != 4 {
		goto ds
	}
	hG = c6
dt:
	c8 = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+177)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+176)) = uint8(c8)
	*(*uint8)(unsafe.Add(a, uint64(b)+96)) = uint8(c8)
	hH = int32(uint32(w) >> 5)
	av = 1
	hI = hH & av
	*(*uint8)(unsafe.Add(a, uint64(b)+144)) = uint8(hI)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+337)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+336)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint64(b)+256)) = uint8(c8)
	*(*uint8)(unsafe.Add(a, uint64(b)+85)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint64(b)+84)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint64(b)+86)) = uint8(hI)
	y = hG | hH&2
	z = hF
	goto d
az:
	if H&16 != 0 {
		goto du
	}
	c2 = int32(1) << (uint(H&15) % 32)
dv:
	c3 = w & 15
	if c3 != 4 {
		goto dw
	}
	hC = c2
dx:
	c4 = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+177)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+176)) = uint8(c4)
	*(*uint8)(unsafe.Add(a, uint64(b)+96)) = uint8(c4)
	c5 = 1
	hD = int32(uint32(w)>>5) & c5
	*(*uint8)(unsafe.Add(a, uint64(b)+144)) = uint8(hD)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+337)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+336)) = uint8(c5)
	*(*uint8)(unsafe.Add(a, uint64(b)+256)) = uint8(c4)
	*(*uint8)(unsafe.Add(a, uint64(b)+85)) = uint8(c5)
	hE = base.B2i32(uint32(T&255) < 2)
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(hE)
	*(*uint8)(unsafe.Add(a, uint64(b)+86)) = uint8(hD)
	*(*uint8)(unsafe.Add(a, uint64(b)+84)) = uint8(hE)
	y = hC | au
	z = au
	goto d
du:
	c2 = 0
	goto dv
dw:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+409)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+408)) = uint8(c3)
	hC = int32(int64(int32(1)<<(uint(c3)%32)) | int64(c2))
	goto dx
dq:
	c6 = hF
	goto dr
ds:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+409)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+408)) = uint8(c7)
	hG = int32(int64(int32(1)<<(uint(c7)%32)) | int64(c6))
	goto dt
dm:
	hM = hL
	goto dn
do:
	hN = 0
	goto dp
dg:
	dc = hO
	goto dh
di:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+409)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+408)) = uint8(dd)
	hP = int32(int64(int32(1)<<(uint(dd)%32)) | int64(dc))
	goto dj
dk:
	hR = ah << (uint(T&15) % 32)
	goto dl
dc:
	de = hV
	goto dd
de:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+409)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+408)) = uint8(df)
	hW = int32(int64(int32(1)<<(uint(df)%32)) | int64(de))
	goto df
aw:
	m.StepsLeft = I - 1
	Fn17803(m, b+88, l1)
	a = m.M
	I = m.StepsLeft
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+96)) >= 1<<48 {
		panic(oob{})
	}
	nb = int32(*(*uint8)(unsafe.Add(a, uint64(b)+95)))
	if nb != 0 {
		goto dy
	}
	m.StepsLeft = I - 1
	Fn17805(m, b+224, l1)
	a = m.M
	I = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+230)) >= 1<<48 {
		panic(oob{})
	}
	nA = int32(*(*uint8)(unsafe.Add(a, uint64(b)+229)))
	if nA != 0 {
		goto dz
	}
	if guarded && uint64(l0+8) >= m.MaxMem || !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0+8))) = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0))) = 0
	goto e
s:
	if guarded && uint64(L) >= m.MaxMem || !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+8)) >= 1<<48 {
		panic(oob{})
	}
	pB = *(*int64)(unsafe.Add(a, uint64(L)))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0))) = pB
	ai = 8
	if !guarded && uint64(L+ai)|(m.MemSize.Load()-uint64(L+ai+4)) >= 1<<48 {
		panic(oob{})
	}
	oj = *(*int32)(unsafe.Add(a, uint64(L+ai)))
	if !guarded && uint64(l0+ai)|(m.MemSize.Load()-uint64(l0+ai+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0+ai))) = oj
	goto e
t:
	jM = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+53)) = uint8(jM)
	*(*uint8)(unsafe.Add(a, uint64(b)+52)) = uint8(dS)
	*(*uint8)(unsafe.Add(a, uint64(b)+51)) = uint8(dR)
	*(*uint8)(unsafe.Add(a, uint64(b)+50)) = uint8(dP)
	*(*int32)(unsafe.Add(a, uint64(b)+46)) = jM
	*(*uint16)(unsafe.Add(a, uint64(b)+44)) = uint16(dQ)
	*(*uint16)(unsafe.Add(a, uint64(b)+42)) = uint16(dO)
	L = b + 42
	goto s
G:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+143)) >= 1<<48 {
		panic(oob{})
	}
	n3 = *(*int32)(unsafe.Add(a, uint64(b)+139))
	if !guarded && uint64(b+366)|(m.MemSize.Load()-uint64(b+366+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+366))) = n3
	pu = *(*int64)(unsafe.Add(a, uint64(b+152)))
	*(*int64)(unsafe.Add(a, uint64(b+344))) = pu
	pv = *(*int64)(unsafe.Add(a, uint64(b+160)))
	*(*int64)(unsafe.Add(a, uint64(b+352))) = pv
	n4 = int32(*(*uint16)(unsafe.Add(a, uint64(b+168))))
	*(*uint16)(unsafe.Add(a, uint64(b+360))) = uint16(n4)
	pw = *(*int64)(unsafe.Add(a, uint64(b)+144))
	*(*int64)(unsafe.Add(a, uint64(b)+336)) = pw
	*(*uint8)(unsafe.Add(a, uint64(b)+362)) = uint8(je)
	n5 = *(*int32)(unsafe.Add(a, uint64(b)+136))
	*(*int32)(unsafe.Add(a, uint64(b)+363)) = n5
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+373)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+372)) = uint8(jc)
	*(*uint8)(unsafe.Add(a, uint64(b)+371)) = uint8(jf)
	*(*uint8)(unsafe.Add(a, uint64(b)+370)) = uint8(jd)
	n6 = *(*int32)(unsafe.Add(a, uint64(b+128)))
	if !guarded && uint64(b+381)|(m.MemSize.Load()-uint64(b+381+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+381))) = n6
	px = *(*int64)(unsafe.Add(a, uint64(b+104)))
	if !guarded && uint64(b+395)|(m.MemSize.Load()-uint64(b+395+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+395))) = px
	py = *(*int64)(unsafe.Add(a, uint64(b+109)))
	if !guarded && uint64(b+400)|(m.MemSize.Load()-uint64(b+400+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+400))) = py
	*(*uint8)(unsafe.Add(a, uint64(b)+386)) = uint8(jg)
	*(*uint8)(unsafe.Add(a, uint64(b)+385)) = uint8(jh)
	pz = *(*int64)(unsafe.Add(a, uint64(b)+120))
	*(*int64)(unsafe.Add(a, uint64(b)+373)) = pz
	pA = *(*int64)(unsafe.Add(a, uint64(b)+96))
	*(*int64)(unsafe.Add(a, uint64(b)+387)) = pA
	bp = 0
	G = b + 408
	x = b + 336
	n7 = int32(*(*uint8)(unsafe.Add(a, uint64(x)+26)))
	if n7&1 == bp {
		goto u
	}
	ji = int32(*(*uint8)(unsafe.Add(a, uint64(x)+48)))
	dE = int32(uint32(ji) >> 6)
	if dE == 3 {
		goto u
	}
	jj = int32(*(*uint8)(unsafe.Add(a, uint64(x)+46)))
	if jj == 16 {
		goto u
	}
	n8 = int32(*(*uint8)(unsafe.Add(a, uint64(x)+34)))
	if n8&1 == 0 {
		goto dA
	}
u:
	d4 = 0
	if !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(G))) = d4
	if !guarded && uint64(b+424)|(m.MemSize.Load()-uint64(b+424+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+424))) = d4
	*(*int64)(unsafe.Add(a, uint64(b+416))) = d4
H:
	jE = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+417)) >= 1<<48 {
		panic(oob{})
	}
	oe = int32(*(*uint8)(unsafe.Add(a, uint64(b)+416)))
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+425)) >= 1<<48 {
		panic(oob{})
	}
	jF = int32(*(*uint8)(unsafe.Add(a, uint64(b)+424)))
	if jF != 0 {
		goto dB
	}
	dK = jE
dC:
	if dK&16 != 0 {
		goto dD
	}
	dL = int32(1) << (uint(dK&15) % 32)
dE:
	of = int32(*(*uint8)(unsafe.Add(a, uint64(b)+417)))
	if jF != 0 {
		goto dF
	}
	dM = 0
dG:
	dN = dM & 15
	if dN != 4 {
		goto dH
	}
	jG = dL
dI:
	jH = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+173)) = uint8(jH)
	*(*uint8)(unsafe.Add(a, uint64(b)+172)) = uint8(jH)
	bs = 1
	jI = int32(uint32(dM)>>5) & bs
	*(*uint8)(unsafe.Add(a, uint64(b)+174)) = uint8(jI)
	if !guarded && m.MemSize.Load() < uint64(_consts[95]) {
		panic(oob{})
	}
	og = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	jJ = (jI | og) & bs
	*(*uint8)(unsafe.Add(a, uint64(b)+408)) = uint8(jJ)
	if !guarded && m.MemSize.Load() < uint64(_consts[94]) {
		panic(oob{})
	}
	oh = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	jK = oh & bs
	*(*uint8)(unsafe.Add(a, uint64(b)+256)) = uint8(jK)
	if !guarded && m.MemSize.Load() < uint64(_consts[96]) {
		panic(oob{})
	}
	oi = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	jL = oi & bs
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(jL)
	dO = jG
	dP = jJ
	dQ = bp
	dR = jK
	dS = jL
	goto t
v:
	aC = 0
	jc = aC
	jd = aC
	je = dD
	jf = aC
	jg = aC
	jh = aC
	goto G
dJ:
	if !guarded && m.MemSize.Load() < uint64(_consts[110]) {
		panic(oob{})
	}
	ps = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint64(b)+62)) = ps
	pt = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint64(b)+56)) = pt
	L = b + 56
	goto s
dK:
	aB = 0
	*(*uint16)(unsafe.Add(a, uint64(b+168))) = uint16(aB)
	Y = 0
	*(*int64)(unsafe.Add(a, uint64(b+160))) = Y
	*(*int64)(unsafe.Add(a, uint64(b+152))) = Y
	*(*int32)(unsafe.Add(a, uint64(b+128))) = aB
	*(*int64)(unsafe.Add(a, uint64(b+104))) = Y
	*(*int64)(unsafe.Add(a, uint64(b+109))) = Y
	*(*int64)(unsafe.Add(a, uint64(b)+144)) = Y
	*(*int32)(unsafe.Add(a, uint64(b)+136)) = aB
	*(*int32)(unsafe.Add(a, uint64(b)+139)) = aB
	*(*int64)(unsafe.Add(a, uint64(b)+120)) = Y
	*(*int64)(unsafe.Add(a, uint64(b)+96)) = Y
	dD = aB
	goto v
dy:
	nc = int32(*(*uint8)(unsafe.Add(a, uint64(b)+91)))
	if nc != 0 {
		goto dL
	}
	ny = int32(*(*uint8)(unsafe.Add(a, uint64(b)+88)))
	if ny&7 == 2 {
		goto dM
	}
	nz = int32(*(*uint8)(unsafe.Add(a, uint64(b)+94)))
	is = int32(*(*uint8)(unsafe.Add(a, uint64(b)+93)))
	it = 1
	iu = is & it
	*(*uint8)(unsafe.Add(a, uint64(b)+40)) = uint8(iu)
	iv = (nz | is) & it
	*(*uint8)(unsafe.Add(a, uint64(b)+41)) = uint8(iv)
	iw = 0
	dO = iw
	dP = h
	dQ = iw
	dR = iv
	dS = iu
	goto t
dL:
	if J != 35 {
		goto dN
	}
	dV = 1042752
	f = b + 256
	h7 = 0
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+16)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	if k&4096 == 0 {
		dn = h7
		goto I
	}
	h8 = 15
	dk = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+4)))
	if uint32(h8) <= uint32(dk) {
		goto dO
	}
	h9 = dk
dP:
	jT = int64(*(*uint8)(unsafe.Add(a, uint64(l1)+1)))
	by = int64(uint64(k)>>59) & 7
	if uint64(by) <= 3 {
		goto dQ
	}
	dW = 8
J:
	aM = dW
	ib = 0
dR:
	aN = base.I64_extend_i32_u(h9)
	bz = jT & 7
	if uint64(bz) <= 3 {
		goto dS
	}
	dX = 8
K:
	aO = dX
	id = 0
dT:
	if uint64(aN) < uint64(aM+aO) {
		dn = h7
		goto I
	}
	dl = int32(*(*int8)(unsafe.Add(a, uint64(l1)+2)))
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+36)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(f)+35)) = uint8(dk)
	oC = int64(uint64(k) >> 15)
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+50)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(f)+49)) = uint8(oC)
	oD = int64(uint64(k) >> 23)
	*(*uint8)(unsafe.Add(a, uint64(f)+48)) = uint8(oD)
	oE = int64(uint64(k) >> 31)
	*(*uint8)(unsafe.Add(a, uint64(f)+37)) = uint8(oE)
	P = 1
	oF = int64(uint64(k)>>50) & P
	*(*uint8)(unsafe.Add(a, uint64(f)+34)) = uint8(oF)
	oG = int64(uint64(k)>>49) & P
	*(*uint8)(unsafe.Add(a, uint64(f)+33)) = uint8(oG)
	oH = int64(uint64(k)>>48) & P
	*(*uint8)(unsafe.Add(a, uint64(f)+32)) = uint8(oH)
	oI = int64(uint64(k)>>47) & P
	*(*uint8)(unsafe.Add(a, uint64(f)+31)) = uint8(oI)
	oJ = int64(uint64(k)>>46) & P
	*(*uint8)(unsafe.Add(a, uint64(f)+30)) = uint8(oJ)
	oK = int64(uint64(k)>>40) & P
	*(*uint8)(unsafe.Add(a, uint64(f)+27)) = uint8(oK)
	oL = int64(uint64(k)>>39) & P
	*(*uint8)(unsafe.Add(a, uint64(f)+26)) = uint8(oL)
	oM = int64(uint64(k)>>58) & P
	*(*uint8)(unsafe.Add(a, uint64(f)+47)) = uint8(oM)
	bh = 3
	nd = int32(uint32(base.I32_wrap_i64(k))>>13) & bh
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+51)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(f)+50)) = uint8(nd)
	ie = base.I32_wrap_i64(int64(uint64(k&2199023255552) >> 41))
	*(*uint8)(unsafe.Add(a, uint64(f)+28)) = uint8(ie)
	ne = base.I32_wrap_i64(int64(uint64(k)>>51)) & 7
	*(*uint8)(unsafe.Add(a, uint64(f)+24)) = uint8(ne)
	bi = base.I32_wrap_i64(jT)
	nf = int32(uint32(bi)>>(uint(bh)%32)) & 1
	*(*uint8)(unsafe.Add(a, uint64(f)+36)) = uint8(nf)
	ig = 8
	ng = ig << (uint(base.I32_wrap_i64(int64(uint64(k)>>56))&bh) % 32)
	*(*uint8)(unsafe.Add(a, uint64(f)+46)) = uint8(ng)
	nh = ig << (uint(base.I32_wrap_i64(int64(uint64(k)>>54))&bh) % 32)
	*(*uint8)(unsafe.Add(a, uint64(f)+45)) = uint8(nh)
	if ie != 0 {
		goto dU
	}
	ih = 0
dV:
	*(*uint8)(unsafe.Add(a, uint64(f)+29)) = uint8(ih)
	*(*uint8)(unsafe.Add(a, uint64(f)+44)) = uint8(base.B2i32(dl < 0))
	dm = base.I32_wrap_i64(base.I64_extend_i32_u(dl) & 255)
	ii = 6
	ax = 1
	ni = int32(uint32(dm)>>(uint(ii)%32)) & ax
	*(*uint8)(unsafe.Add(a, uint64(f)+43)) = uint8(ni)
	ij = 5
	nj = int32(uint32(dm)>>(uint(ij)%32)) & ax
	*(*uint8)(unsafe.Add(a, uint64(f)+42)) = uint8(nj)
	ik = 4
	nk = int32(uint32(dm)>>(uint(ik)%32)) & ax
	*(*uint8)(unsafe.Add(a, uint64(f)+41)) = uint8(nk)
	nl = dl & 15
	*(*uint8)(unsafe.Add(a, uint64(f)+40)) = uint8(nl)
	nm = int32(uint32(bi) >> (uint(ii) % 32))
	*(*uint8)(unsafe.Add(a, uint64(f)+39)) = uint8(nm)
	nn = int32(uint32(bi)>>(uint(ij)%32)) & ax
	*(*uint8)(unsafe.Add(a, uint64(f)+38)) = uint8(nn)
	no = int32(uint32(bi)>>(uint(ik)%32)) & ax
	*(*uint8)(unsafe.Add(a, uint64(f)+25)) = uint8(no)
	jU = 0
	if id != 0 {
		aP = jU
		goto l
	}
	s = dV + aN - aO
	jV = aO - 1
	if 3 < uint64(jV) {
		goto L
	}
	switch base.I32_wrap_i64(jV) - 1 {
	case 0:
		goto dW
	case 1:
		goto L
	case 2:
		goto dX
	default:
	}
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+1)) >= 1<<48 {
		panic(oob{})
	}
	oN = int64(*(*uint8)(unsafe.Add(a, uint64(s))))
	aP = oN
l:
	*(*int64)(unsafe.Add(a, uint64(f)+16)) = aP
	if ib == 0 {
		goto dY
	}
	jY = jU
dZ:
	bB = 0
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+59)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f)+51)) = bB
	*(*int64)(unsafe.Add(a, uint64(f))) = jY
	*(*int64)(unsafe.Add(a, uint64(f)+8)) = bB
	if !guarded && uint64(b+314)|(m.MemSize.Load()-uint64(b+314+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+314))) = bB
	if aN != bB {
		goto d0
	}
d1:
	dn = 1
I:
	il = dn & 1
	if il == 0 {
		goto d2
	}
	jZ = b + 408
	base.MemoryCopy64(m, jZ, b+256, int64(72))
	D = b + 459
	Q = b + 435
	K = b + 445
	aQ = b + 442
	aR = b + 434
	aS = b + 458
	aT = b + 457
	aU = b + 444
	aV = b + 443
	r = jZ
d3:
	if guarded && uint64(r+24) >= m.MaxMem || !guarded && uint64(r+24)|(m.MemSize.Load()-uint64(r+24+2)) >= 1<<48 {
		panic(oob{})
	}
	np = int32(*(*uint16)(unsafe.Add(a, uint64(r+24))))
	if !guarded && uint64(b+248)|(m.MemSize.Load()-uint64(b+248+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(b+248))) = uint16(np)
	if guarded && uint64(r+16) >= m.MaxMem || !guarded && uint64(r+16)|(m.MemSize.Load()-uint64(r+16+8)) >= 1<<48 {
		panic(oob{})
	}
	oV = *(*int64)(unsafe.Add(a, uint64(r+16)))
	*(*int64)(unsafe.Add(a, uint64(b+240))) = oV
	E = 8
	if guarded && uint64(r+E) >= m.MaxMem || !guarded && uint64(r+E)|(m.MemSize.Load()-uint64(r+E+8)) >= 1<<48 {
		panic(oob{})
	}
	oW = *(*int64)(unsafe.Add(a, uint64(r+E)))
	*(*int64)(unsafe.Add(a, uint64(b+232))) = oW
	if guarded && uint64(K+E) >= m.MaxMem || !guarded && uint64(K+E)|(m.MemSize.Load()-uint64(K+E+4)) >= 1<<48 {
		panic(oob{})
	}
	nq = *(*int32)(unsafe.Add(a, uint64(K+E)))
	*(*int32)(unsafe.Add(a, uint64(b+208))) = nq
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+8)) >= 1<<48 {
		panic(oob{})
	}
	oX = *(*int64)(unsafe.Add(a, uint64(r)))
	*(*int64)(unsafe.Add(a, uint64(b)+224)) = oX
	if guarded && uint64(Q) >= m.MaxMem || !guarded && uint64(Q)|(m.MemSize.Load()-uint64(Q+4)) >= 1<<48 {
		panic(oob{})
	}
	nr = *(*int32)(unsafe.Add(a, uint64(Q)))
	*(*int32)(unsafe.Add(a, uint64(b)+216)) = nr
	if guarded && uint64(K) >= m.MaxMem || !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+8)) >= 1<<48 {
		panic(oob{})
	}
	oY = *(*int64)(unsafe.Add(a, uint64(K)))
	*(*int64)(unsafe.Add(a, uint64(b)+200)) = oY
	if !guarded && uint64(Q+3)|(m.MemSize.Load()-uint64(Q+3+4)) >= 1<<48 {
		panic(oob{})
	}
	ns = *(*int32)(unsafe.Add(a, uint64(Q+3)))
	*(*int32)(unsafe.Add(a, uint64(b)+219)) = ns
	if guarded && uint64(aR) >= m.MaxMem || !guarded && uint64(aR)|(m.MemSize.Load()-uint64(aR+1)) >= 1<<48 {
		panic(oob{})
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint64(aR))))
	if guarded && uint64(aQ) >= m.MaxMem || !guarded && uint64(aQ)|(m.MemSize.Load()-uint64(aQ+1)) >= 1<<48 {
		panic(oob{})
	}
	in = int32(*(*uint8)(unsafe.Add(a, uint64(aQ))))
	if guarded && uint64(aV) >= m.MaxMem || !guarded && uint64(aV)|(m.MemSize.Load()-uint64(aV+1)) >= 1<<48 {
		panic(oob{})
	}
	nt = int32(*(*uint8)(unsafe.Add(a, uint64(aV))))
	if guarded && uint64(aU) >= m.MaxMem || !guarded && uint64(aU)|(m.MemSize.Load()-uint64(aU+1)) >= 1<<48 {
		panic(oob{})
	}
	io = int32(*(*uint8)(unsafe.Add(a, uint64(aU))))
	if guarded && uint64(D+E) >= m.MaxMem || !guarded && uint64(D+E)|(m.MemSize.Load()-uint64(D+E+8)) >= 1<<48 {
		panic(oob{})
	}
	oZ = *(*int64)(unsafe.Add(a, uint64(D+E)))
	*(*int64)(unsafe.Add(a, uint64(b+184))) = oZ
	if !guarded && uint64(D+13)|(m.MemSize.Load()-uint64(D+13+8)) >= 1<<48 {
		panic(oob{})
	}
	o0 = *(*int64)(unsafe.Add(a, uint64(D+13)))
	*(*int64)(unsafe.Add(a, uint64(b+189))) = o0
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+8)) >= 1<<48 {
		panic(oob{})
	}
	o1 = *(*int64)(unsafe.Add(a, uint64(D)))
	*(*int64)(unsafe.Add(a, uint64(b)+176)) = o1
	if il == 0 {
		goto dK
	}
	if io&1 != 0 {
		goto m
	}
	if guarded && uint64(aS) >= m.MaxMem || !guarded && uint64(aS)|(m.MemSize.Load()-uint64(aS+1)) >= 1<<48 {
		panic(oob{})
	}
	ip = int32(*(*uint8)(unsafe.Add(a, uint64(aS))))
	if ip&3 != 0 {
		goto m
	}
	if guarded && uint64(aT) >= m.MaxMem || !guarded && uint64(aT)|(m.MemSize.Load()-uint64(aT+1)) >= 1<<48 {
		panic(oob{})
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint64(aT))))
	if uint32((iq+32)&255) < 248 {
		goto m
	}
	if im&1 == 0 {
		goto m
	}
	if in&1 == 0 {
		goto d4
	}
m:
	ay = 0
	*(*uint16)(unsafe.Add(a, uint64(b+168))) = uint16(ay)
	X = 0
	*(*int64)(unsafe.Add(a, uint64(b+160))) = X
	*(*int64)(unsafe.Add(a, uint64(b+152))) = X
	*(*int32)(unsafe.Add(a, uint64(b+128))) = ay
	*(*int64)(unsafe.Add(a, uint64(b+104))) = X
	*(*int64)(unsafe.Add(a, uint64(b+109))) = X
	*(*int64)(unsafe.Add(a, uint64(b)+144)) = X
	*(*int32)(unsafe.Add(a, uint64(b)+136)) = ay
	*(*int32)(unsafe.Add(a, uint64(b)+139)) = ay
	*(*int64)(unsafe.Add(a, uint64(b)+120)) = X
	*(*int64)(unsafe.Add(a, uint64(b)+96)) = X
	dD = ay
	goto v
dN:
	bg = 0
	if !guarded && uint64(b+168)|(m.MemSize.Load()-uint64(b+168+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(b+168))) = uint16(bg)
	W = 0
	*(*int64)(unsafe.Add(a, uint64(b+160))) = W
	*(*int64)(unsafe.Add(a, uint64(b+152))) = W
	*(*int32)(unsafe.Add(a, uint64(b+128))) = bg
	*(*int64)(unsafe.Add(a, uint64(b+104))) = W
	*(*int64)(unsafe.Add(a, uint64(b+109))) = W
	*(*int64)(unsafe.Add(a, uint64(b)+144)) = W
	*(*int32)(unsafe.Add(a, uint64(b)+136)) = bg
	*(*int32)(unsafe.Add(a, uint64(b)+139)) = bg
	*(*int64)(unsafe.Add(a, uint64(b)+120)) = W
	*(*int64)(unsafe.Add(a, uint64(b)+96)) = W
	dD = h
	goto v
dO:
	h9 = h8
	goto dP
dQ:
	ia = 1
	switch base.I32_wrap_i64(by) - ia {
	case 0, 1:
		dW = by
		goto J
	case 2:
	default:
		aM = by
		ib = ia
		goto dR
	}
	dW = 4
	goto J
dS:
	ic = 1
	switch base.I32_wrap_i64(bz) - ic {
	case 0, 1:
		dX = bz
		goto K
	case 2:
	default:
		aO = bz
		id = ic
		goto dT
	}
	dX = 4
	goto K
dU:
	ih = base.I32_wrap_i64(int64(uint64(k)>>42))&15 | 64
	goto dV
L:
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+8)) >= 1<<48 {
		panic(oob{})
	}
	oQ = *(*int64)(unsafe.Add(a, uint64(s)))
	aP = oQ
	goto l
dX:
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+4)) >= 1<<48 {
		panic(oob{})
	}
	oP = int64(*(*uint32)(unsafe.Add(a, uint64(s))))
	aP = oP
	goto l
dW:
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+2)) >= 1<<48 {
		panic(oob{})
	}
	oO = int64(*(*uint16)(unsafe.Add(a, uint64(s))))
	aP = oO
	goto l
dY:
	t = dV + aN - aO - aM
	jW = aM - 1
	if 3 < uint64(jW) {
		goto M
	}
	switch base.I32_wrap_i64(jW) - 1 {
	case 0:
		goto d5
	case 1:
		goto M
	case 2:
		goto d6
	default:
	}
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+1)) >= 1<<48 {
		panic(oob{})
	}
	oR = int64(*(*uint8)(unsafe.Add(a, uint64(t))))
	bA = oR
w:
	jX = aM * 56
	jY = bA << (uint(jX) % 64) >> (uint(jX) % 64)
	goto dZ
M:
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+8)) >= 1<<48 {
		panic(oob{})
	}
	oU = *(*int64)(unsafe.Add(a, uint64(t)))
	bA = oU
	goto w
d6:
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+4)) >= 1<<48 {
		panic(oob{})
	}
	oT = int64(*(*uint32)(unsafe.Add(a, uint64(t))))
	bA = oT
	goto w
d5:
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+2)) >= 1<<48 {
		panic(oob{})
	}
	oS = int64(*(*uint16)(unsafe.Add(a, uint64(t))))
	bA = oS
	goto w
d0:
	base.MemoryCopy64(m, b+307, dV, aN)
	goto d1
d2:
	D = 1043451
	Q = 1043427
	K = 1043437
	aQ = 1043434
	aR = 1043426
	aS = 1043450
	aT = 1043449
	aU = 1043436
	aV = 1043435
	r = 1043400
	goto d3
d4:
	nu = int32(*(*uint16)(unsafe.Add(a, uint64(b+248))))
	*(*uint16)(unsafe.Add(a, uint64(b+168))) = uint16(nu)
	o2 = *(*int64)(unsafe.Add(a, uint64(b+240)))
	*(*int64)(unsafe.Add(a, uint64(b+160))) = o2
	o3 = *(*int64)(unsafe.Add(a, uint64(b+232)))
	*(*int64)(unsafe.Add(a, uint64(b+152))) = o3
	nv = *(*int32)(unsafe.Add(a, uint64(b+208)))
	*(*int32)(unsafe.Add(a, uint64(b+128))) = nv
	o4 = *(*int64)(unsafe.Add(a, uint64(b+189)))
	*(*int64)(unsafe.Add(a, uint64(b+109))) = o4
	o5 = *(*int64)(unsafe.Add(a, uint64(b+184)))
	*(*int64)(unsafe.Add(a, uint64(b+104))) = o5
	o6 = *(*int64)(unsafe.Add(a, uint64(b)+224))
	*(*int64)(unsafe.Add(a, uint64(b)+144)) = o6
	nw = *(*int32)(unsafe.Add(a, uint64(b)+216))
	*(*int32)(unsafe.Add(a, uint64(b)+136)) = nw
	nx = *(*int32)(unsafe.Add(a, uint64(b)+219))
	*(*int32)(unsafe.Add(a, uint64(b)+139)) = nx
	o7 = *(*int64)(unsafe.Add(a, uint64(b)+200))
	*(*int64)(unsafe.Add(a, uint64(b)+120)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint64(b)+176))
	*(*int64)(unsafe.Add(a, uint64(b)+96)) = o8
	jc = io
	jd = in
	je = im
	jf = nt
	jg = ip
	jh = iq
	goto G
dM:
	ir = 1
	dO = ir
	dP = h
	dQ = ir
	dR = h
	dS = h
	goto t
dz:
	nB = int32(*(*uint8)(unsafe.Add(a, uint64(b)+228)))
	if nB&1 == 0 {
		goto dJ
	}
	dY = 1042752
	g = b + 336
	ix = 0
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+16)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	if l&4096 == 0 {
		dr = ix
		goto N
	}
	iy = 15
	do = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+4)))
	if uint32(iy) <= uint32(do) {
		goto d7
	}
	iz = do
d8:
	j0 = int64(*(*uint8)(unsafe.Add(a, uint64(l1)+1)))
	bC = int64(uint64(l)>>59) & 7
	if uint64(bC) <= 3 {
		goto d9
	}
	dZ = 8
O:
	aW = dZ
	iB = 0
ea:
	aX = base.I64_extend_i32_u(iz)
	bD = j0 & 7
	if uint64(bD) <= 3 {
		goto eb
	}
	d0 = 8
P:
	aY = d0
	iD = 0
ec:
	if uint64(aX) < uint64(aW+aY) {
		dr = ix
		goto N
	}
	dp = int32(*(*int8)(unsafe.Add(a, uint64(l1)+2)))
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+36)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(g)+35)) = uint8(do)
	o9 = int64(uint64(l) >> 15)
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+50)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(g)+49)) = uint8(o9)
	pa = int64(uint64(l) >> 23)
	*(*uint8)(unsafe.Add(a, uint64(g)+48)) = uint8(pa)
	pb = int64(uint64(l) >> 31)
	*(*uint8)(unsafe.Add(a, uint64(g)+37)) = uint8(pb)
	R = 1
	pc = int64(uint64(l)>>50) & R
	*(*uint8)(unsafe.Add(a, uint64(g)+34)) = uint8(pc)
	pd = int64(uint64(l)>>49) & R
	*(*uint8)(unsafe.Add(a, uint64(g)+33)) = uint8(pd)
	pe = int64(uint64(l)>>48) & R
	*(*uint8)(unsafe.Add(a, uint64(g)+32)) = uint8(pe)
	pf = int64(uint64(l)>>47) & R
	*(*uint8)(unsafe.Add(a, uint64(g)+31)) = uint8(pf)
	pg = int64(uint64(l)>>46) & R
	*(*uint8)(unsafe.Add(a, uint64(g)+30)) = uint8(pg)
	ph = int64(uint64(l)>>40) & R
	*(*uint8)(unsafe.Add(a, uint64(g)+27)) = uint8(ph)
	pi = int64(uint64(l)>>39) & R
	*(*uint8)(unsafe.Add(a, uint64(g)+26)) = uint8(pi)
	pj = int64(uint64(l)>>58) & R
	*(*uint8)(unsafe.Add(a, uint64(g)+47)) = uint8(pj)
	bj = 3
	nC = int32(uint32(base.I32_wrap_i64(l))>>13) & bj
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+51)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(g)+50)) = uint8(nC)
	iE = base.I32_wrap_i64(int64(uint64(l&2199023255552) >> 41))
	*(*uint8)(unsafe.Add(a, uint64(g)+28)) = uint8(iE)
	nD = base.I32_wrap_i64(int64(uint64(l)>>51)) & 7
	*(*uint8)(unsafe.Add(a, uint64(g)+24)) = uint8(nD)
	bk = base.I32_wrap_i64(j0)
	nE = int32(uint32(bk)>>(uint(bj)%32)) & 1
	*(*uint8)(unsafe.Add(a, uint64(g)+36)) = uint8(nE)
	iF = 8
	nF = iF << (uint(base.I32_wrap_i64(int64(uint64(l)>>56))&bj) % 32)
	*(*uint8)(unsafe.Add(a, uint64(g)+46)) = uint8(nF)
	nG = iF << (uint(base.I32_wrap_i64(int64(uint64(l)>>54))&bj) % 32)
	*(*uint8)(unsafe.Add(a, uint64(g)+45)) = uint8(nG)
	if iE != 0 {
		goto ed
	}
	iG = 0
ee:
	*(*uint8)(unsafe.Add(a, uint64(g)+29)) = uint8(iG)
	*(*uint8)(unsafe.Add(a, uint64(g)+44)) = uint8(base.B2i32(dp < 0))
	dq = base.I32_wrap_i64(base.I64_extend_i32_u(dp) & 255)
	iH = 6
	az = 1
	nH = int32(uint32(dq)>>(uint(iH)%32)) & az
	*(*uint8)(unsafe.Add(a, uint64(g)+43)) = uint8(nH)
	iI = 5
	nI = int32(uint32(dq)>>(uint(iI)%32)) & az
	*(*uint8)(unsafe.Add(a, uint64(g)+42)) = uint8(nI)
	iJ = 4
	nJ = int32(uint32(dq)>>(uint(iJ)%32)) & az
	*(*uint8)(unsafe.Add(a, uint64(g)+41)) = uint8(nJ)
	nK = dp & 15
	*(*uint8)(unsafe.Add(a, uint64(g)+40)) = uint8(nK)
	nL = int32(uint32(bk) >> (uint(iH) % 32))
	*(*uint8)(unsafe.Add(a, uint64(g)+39)) = uint8(nL)
	nM = int32(uint32(bk)>>(uint(iI)%32)) & az
	*(*uint8)(unsafe.Add(a, uint64(g)+38)) = uint8(nM)
	nN = int32(uint32(bk)>>(uint(iJ)%32)) & az
	*(*uint8)(unsafe.Add(a, uint64(g)+25)) = uint8(nN)
	j1 = 0
	if iD != 0 {
		aZ = j1
		goto n
	}
	u = dY + aX - aY
	j2 = aY - 1
	if 3 < uint64(j2) {
		goto Q
	}
	switch base.I32_wrap_i64(j2) - 1 {
	case 0:
		goto ef
	case 1:
		goto Q
	case 2:
		goto eg
	default:
	}
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+1)) >= 1<<48 {
		panic(oob{})
	}
	pk = int64(*(*uint8)(unsafe.Add(a, uint64(u))))
	aZ = pk
n:
	*(*int64)(unsafe.Add(a, uint64(g)+16)) = aZ
	if iB == 0 {
		goto eh
	}
	j5 = j1
ei:
	bF = 0
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+59)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g)+51)) = bF
	*(*int64)(unsafe.Add(a, uint64(g))) = j5
	*(*int64)(unsafe.Add(a, uint64(g)+8)) = bF
	if !guarded && uint64(b+394)|(m.MemSize.Load()-uint64(b+394+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+394))) = bF
	if aX != bF {
		goto ej
	}
ek:
	dr = 1
N:
	if dr&1 != 0 {
		goto el
	}
	j7 = 1043400
em:
	base.MemoryCopy64(m, b+256, j7, int64(80))
	F = b + 408
	q = b + 256
	ds = 0
	if !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+27)) >= 1<<48 {
		panic(oob{})
	}
	nP = int32(*(*uint8)(unsafe.Add(a, uint64(q)+26)))
	if nP&1 == ds {
		goto x
	}
	if !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+49)) >= 1<<48 {
		panic(oob{})
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint64(q)+48)))
	dt = int32(uint32(iK) >> 6)
	if dt == 3 {
		goto x
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint64(q)+46)))
	if iL == 16 {
		goto x
	}
	nQ = int32(*(*uint8)(unsafe.Add(a, uint64(q)+34)))
	if nQ&1 == 0 {
		goto en
	}
x:
	d1 = 0
	if !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(F))) = d1
	if !guarded && uint64(b+424)|(m.MemSize.Load()-uint64(b+424+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+424))) = d1
	*(*int64)(unsafe.Add(a, uint64(b+416))) = d1
R:
	i6 = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+417)) >= 1<<48 {
		panic(oob{})
	}
	nW = int32(*(*uint8)(unsafe.Add(a, uint64(b)+416)))
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+425)) >= 1<<48 {
		panic(oob{})
	}
	i7 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+424)))
	if i7 != 0 {
		goto eo
	}
	dz = i6
ep:
	if dz&16 != 0 {
		goto eq
	}
	dA = int32(1) << (uint(dz&15) % 32)
er:
	nX = int32(*(*uint8)(unsafe.Add(a, uint64(b)+417)))
	if i7 != 0 {
		goto es
	}
	dB = 0
et:
	dC = dB & 15
	if dC != 4 {
		goto eu
	}
	i8 = dA
ev:
	bn = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+176)) = uint8(bn)
	*(*uint8)(unsafe.Add(a, uint64(b)+96)) = uint8(bn)
	i9 = int32(uint32(dB) >> 5)
	bo = 1
	nY = i9 & bo
	*(*uint8)(unsafe.Add(a, uint64(b)+144)) = uint8(nY)
	if !guarded && m.MemSize.Load() < uint64(_consts[95]) {
		panic(oob{})
	}
	nZ = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	ja = (i9 | nZ) & bo
	*(*uint8)(unsafe.Add(a, uint64(b)+408)) = uint8(ja)
	if !guarded && m.MemSize.Load() < uint64(_consts[94]) {
		panic(oob{})
	}
	n0 = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	jb = n0 & bo
	*(*uint8)(unsafe.Add(a, uint64(b)+336)) = uint8(jb)
	*(*uint16)(unsafe.Add(a, uint64(b)+62)) = uint16(bn)
	*(*uint16)(unsafe.Add(a, uint64(b)+56)) = uint16(i8)
	*(*int32)(unsafe.Add(a, uint64(b)+58)) = bn
	if !guarded && m.MemSize.Load() < uint64(_consts[96]) {
		panic(oob{})
	}
	n1 = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	n2 = n1 & bo
	*(*uint8)(unsafe.Add(a, uint64(b)+66)) = uint8(n2)
	*(*uint8)(unsafe.Add(a, uint64(b)+65)) = uint8(jb)
	*(*uint8)(unsafe.Add(a, uint64(b)+64)) = uint8(ja)
	L = b + 56
	goto s
d7:
	iz = iy
	goto d8
d9:
	iA = 1
	switch base.I32_wrap_i64(bC) - iA {
	case 0, 1:
		dZ = bC
		goto O
	case 2:
	default:
		aW = bC
		iB = iA
		goto ea
	}
	dZ = 4
	goto O
eb:
	iC = 1
	switch base.I32_wrap_i64(bD) - iC {
	case 0, 1:
		d0 = bD
		goto P
	case 2:
	default:
		aY = bD
		iD = iC
		goto ec
	}
	d0 = 4
	goto P
ed:
	iG = base.I32_wrap_i64(int64(uint64(l)>>42))&15 | 64
	goto ee
Q:
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+8)) >= 1<<48 {
		panic(oob{})
	}
	pn = *(*int64)(unsafe.Add(a, uint64(u)))
	aZ = pn
	goto n
eg:
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+4)) >= 1<<48 {
		panic(oob{})
	}
	pm = int64(*(*uint32)(unsafe.Add(a, uint64(u))))
	aZ = pm
	goto n
ef:
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+2)) >= 1<<48 {
		panic(oob{})
	}
	pl = int64(*(*uint16)(unsafe.Add(a, uint64(u))))
	aZ = pl
	goto n
eh:
	v = dY + aX - aY - aW
	j3 = aW - 1
	if 3 < uint64(j3) {
		goto S
	}
	switch base.I32_wrap_i64(j3) - 1 {
	case 0:
		goto ew
	case 1:
		goto S
	case 2:
		goto ex
	default:
	}
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+1)) >= 1<<48 {
		panic(oob{})
	}
	po = int64(*(*uint8)(unsafe.Add(a, uint64(v))))
	bE = po
y:
	j4 = aW * 56
	j5 = bE << (uint(j4) % 64) >> (uint(j4) % 64)
	goto ei
S:
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+8)) >= 1<<48 {
		panic(oob{})
	}
	pr = *(*int64)(unsafe.Add(a, uint64(v)))
	bE = pr
	goto y
ex:
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+4)) >= 1<<48 {
		panic(oob{})
	}
	pq = int64(*(*uint32)(unsafe.Add(a, uint64(v))))
	bE = pq
	goto y
ew:
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+2)) >= 1<<48 {
		panic(oob{})
	}
	pp = int64(*(*uint16)(unsafe.Add(a, uint64(v))))
	bE = pp
	goto y
ej:
	base.MemoryCopy64(m, b+387, dY, aX)
	goto ek
el:
	j6 = b + 408
	base.MemoryCopy64(m, j6, b+336, int64(72))
	nO = 1
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+481)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+480)) = uint8(nO)
	j7 = j6
	goto em
en:
	iM = int32(*(*uint8)(unsafe.Add(a, uint64(q)+47)))
	iN = int32(*(*uint8)(unsafe.Add(a, uint64(q)+44)))
	iO = int32(*(*uint8)(unsafe.Add(a, uint64(q)+36)))
	du = int32(*(*uint8)(unsafe.Add(a, uint64(q)+29)))
	iP = int32(*(*uint8)(unsafe.Add(a, uint64(q)+28)))
	bG = *(*int64)(unsafe.Add(a, uint64(q)))
	nR = int32(*(*uint8)(unsafe.Add(a, uint64(q)+27)))
	if nR&1 == 0 {
		goto ey
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint64(q)+37)))
	if iO&1 != 0 {
		goto ez
	}
	if int32(uint32(du&2)>>1) != 0 {
		goto eA
	}
	iR = 0
eB:
	iS = iP & 1
	if iS != 0 {
		goto eC
	}
	iT = 0
eD:
	iW = int32(uint32(bl)>>3)&7 | iT
	iX = iS & du
eE:
	iY = 3
	iZ = bl & 7
	i0 = iX<<(uint(iY)%32) | iZ
	if dt&iY != 0 {
		goto eF
	}
	i1 = 16
eG:
	if iZ == 5 {
		goto eH
	}
	i2 = i0
eI:
	bm = i2
	dv = int32(uint32(bl)>>1) & 96
	d2 = bG
	dw = iW & 15
T:
	dx = int32(*(*uint8)(unsafe.Add(a, uint64(q)+24)))
	switch dx {
	case 0:
		aA = dx
		goto i
	default:
	case 5:
		goto eJ
	case 6:
		goto eK
	}
	dy = 0
	if iM&1 == dy {
		aA = dy
		goto i
	}
	i3 = 4
	if bm&30 == i3 {
		goto eL
	}
	i4 = i3
eM:
	if dx == i4 {
		aA = dy
		goto i
	}
	d3 = 0
	if !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(F))) = d3
	if !guarded && uint64(b+424)|(m.MemSize.Load()-uint64(b+424+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+424))) = d3
	*(*int64)(unsafe.Add(a, uint64(b+416))) = d3
	goto R
ez:
	iV = 3
	nS = int32(*(*uint8)(unsafe.Add(a, uint64(q)+43)))
	iW = int32(uint32(bl)>>(uint(iV)%32))&7 | nS<<(uint(iV)%32)
	iX = iN & 1
	goto eE
U:
	if iO&1 != 0 {
		goto eN
	}
	iU = du & iP & 1
eO:
	bm = iU<<3 | iQ
	dv = ds
	d2 = bG
	dw = 4
	goto T
ey:
	iQ = iK & 7
	if dt != 0 {
		goto U
	}
	if iQ != 5 {
		goto U
	}
	if iM&1 != 0 {
		goto eP
	}
	j8 = 0 + bG
eQ:
	bm = 17
	dv = ds
	d2 = j8
	dw = 4
	goto T
eP:
	j8 = bG & 4294967295
	goto eQ
eA:
	iR = 8
	goto eB
eC:
	iT = iR
	goto eD
eN:
	iU = iN & 1
	goto eO
eF:
	i1 = i0
	goto eG
eH:
	i2 = i1
	goto eI
i:
	nT = 1
	if !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+17)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(F)+16)) = uint8(nT)
	*(*int64)(unsafe.Add(a, uint64(F))) = d2
	nU = aA | dw
	*(*uint8)(unsafe.Add(a, uint64(F)+9)) = uint8(nU)
	if iL == 32 {
		goto eR
	}
	i5 = 0
eS:
	nV = i5 | dv | bm
	*(*uint8)(unsafe.Add(a, uint64(F)+8)) = uint8(nV)
	goto R
eK:
	aA = 16
	goto i
eJ:
	aA = 32
	goto i
eL:
	i4 = 3
	goto eM
eR:
	i5 = -128
	goto eS
eo:
	dz = nW
	goto ep
eq:
	dA = i6
	goto er
es:
	dB = nX
	goto et
eu:
	*(*uint8)(unsafe.Add(a, uint64(b)+408)) = uint8(dC)
	i8 = int32(int64(int32(1)<<(uint(dC)%32)) | int64(dA))
	goto ev
dA:
	jk = int32(*(*uint8)(unsafe.Add(a, uint64(x)+47)))
	jl = int32(*(*uint8)(unsafe.Add(a, uint64(x)+44)))
	jm = int32(*(*uint8)(unsafe.Add(a, uint64(x)+36)))
	dF = int32(*(*uint8)(unsafe.Add(a, uint64(x)+29)))
	jn = int32(*(*uint8)(unsafe.Add(a, uint64(x)+28)))
	bH = *(*int64)(unsafe.Add(a, uint64(x)))
	n9 = int32(*(*uint8)(unsafe.Add(a, uint64(x)+27)))
	if n9&1 == 0 {
		goto eT
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint64(x)+37)))
	if jm&1 != 0 {
		goto eU
	}
	if int32(uint32(dF&2)>>1) != 0 {
		goto eV
	}
	jp = 0
eW:
	jq = jn & 1
	if jq != 0 {
		goto eX
	}
	jr = 0
eY:
	ju = int32(uint32(bq)>>3)&7 | jr
	jv = jq & dF
eZ:
	jw = 3
	jx = bq & 7
	jy = jv<<(uint(jw)%32) | jx
	if dE&jw != 0 {
		goto e0
	}
	jz = 16
e1:
	if jx == 5 {
		goto e2
	}
	jA = jy
e3:
	br = jA
	dG = int32(uint32(bq)>>1) & 96
	d5 = bH
	dH = ju & 15
V:
	dI = int32(*(*uint8)(unsafe.Add(a, uint64(x)+24)))
	switch dI {
	case 0:
		aD = dI
		goto j
	default:
	case 5:
		goto e4
	case 6:
		goto e5
	}
	dJ = 0
	if jk&1 == dJ {
		aD = dJ
		goto j
	}
	jB = 4
	if br&30 == jB {
		goto e6
	}
	jC = jB
e7:
	if dI == jC {
		aD = dJ
		goto j
	}
	d6 = 0
	if !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(G))) = d6
	if !guarded && uint64(b+424)|(m.MemSize.Load()-uint64(b+424+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+424))) = d6
	*(*int64)(unsafe.Add(a, uint64(b+416))) = d6
	goto H
eU:
	jt = 3
	oa = int32(*(*uint8)(unsafe.Add(a, uint64(x)+43)))
	ju = int32(uint32(bq)>>(uint(jt)%32))&7 | oa<<(uint(jt)%32)
	jv = jl & 1
	goto eZ
W:
	if jm&1 != 0 {
		goto e8
	}
	js = dF & jn & 1
e9:
	br = js<<3 | jo
	dG = bp
	d5 = bH
	dH = 4
	goto V
eT:
	jo = ji & 7
	if dE != 0 {
		goto W
	}
	if jo != 5 {
		goto W
	}
	if jk&1 != 0 {
		goto fa
	}
	j9 = 0 + bH
fb:
	br = 17
	dG = bp
	d5 = j9
	dH = 4
	goto V
fa:
	j9 = bH & 4294967295
	goto fb
eV:
	jp = 8
	goto eW
eX:
	jr = jp
	goto eY
e8:
	js = jl & 1
	goto e9
e0:
	jz = jy
	goto e1
e2:
	jA = jz
	goto e3
j:
	ob = 1
	if !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+17)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(G)+16)) = uint8(ob)
	*(*int64)(unsafe.Add(a, uint64(G))) = d5
	oc = aD | dH
	*(*uint8)(unsafe.Add(a, uint64(G)+9)) = uint8(oc)
	if jj == 32 {
		goto fc
	}
	jD = 0
fd:
	od = jD | dG | br
	*(*uint8)(unsafe.Add(a, uint64(G)+8)) = uint8(od)
	goto H
e5:
	aD = 16
	goto j
e4:
	aD = 32
	goto j
e6:
	jC = 3
	goto e7
fc:
	jD = -128
	goto fd
dB:
	dK = oe
	goto dC
dD:
	dL = jE
	goto dE
dF:
	dM = of
	goto dG
dH:
	*(*uint8)(unsafe.Add(a, uint64(b)+408)) = uint8(dN)
	jG = int32(int64(int32(1)<<(uint(dN)%32)) | int64(dL))
	goto dI
}
func Fn17795(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) {
	c := m.StepsLeft
	a := m.M
	var d, f, e, j, i9, ja, jb, fa, jc, jd, fb, fc, je, jf, jg, jh int32
	var ji, jj, jk, jl, fd, jm, jn, jo, jp, fe, jq, jr, ff, fg, js, jt int32
	var ju, jv, fh, jw, jx, fi, fj, jy, jz, jA, jB, jC, jD, fk, jE, jF int32
	var fl, fm, jG, jH, jI, jJ, fn, jK, jL, fo, fp, jM, jN, jO, jP, jQ int32
	var jR, jS, fq, jT, jU, fr, fs, jV, jW, jX, jY, jZ, j0, j1, j2, j3 int32
	var j4, j5, j6, j7, j8, j9, ka, kb, ft, kc, kd, ke, fu, kf, kg, fv int32
	var fw, kh, ki, kj, kk, fx, kl, km, fy, fz, kn, ko, kp, kq, kr, fA int32
	var ks, kt, fB, fC, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, fD, kE int32
	var kF, fE, fF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, fG, ep, fH, fI int32
	var fJ, fK, fL, ca, eq, by, kP, kQ, kR, fM, kS, kT, fN, fO, kU, kV int32
	var kW, kX, kY, kZ, k0, k1, k2, k3, fP, k4, k5, k6, fQ, k7, k8, fR int32
	var k9, la, lb, fS, lc, ld, fT, fU, le, lf, lg, lh, fV, li, lj, fW int32
	var fX, lk, ll, lm, ln, lo, fY, lp, lq, fZ, f0, lr, ls, lt, lu, f1 int32
	var lv, lw, f2, f3, lx, ly, lz, cb, lA, lB, f4, f5, lC, f6, lD, lE int32
	var lF, f7, lG, lH, lI, lJ, lK, lL, lM, f8, lN, lO, lP, lQ, f9, lR int32
	var lS, ga, gb, lT, lU, lV, lW, lX, gc, lY, lZ, gd, ge, l4, l5, l6 int32
	var l7, gf, l8, l9, gg, gh, ma, mb, mc, cc, md, me, gi, gj, mf, gk int32
	var mg, mh, mi, gl, mj, mk, ml, mm, mn, mo, mp, mq, mr, gm, ms, gn int32
	var mt, n, mu, mv, mw, gp, mx, my, gq, gr, mz int32
	var ar, cd, mA, gs, bz, q, er, ce, mB, gt, es, gu, r, gv, cf, gw int64
	var as, gx, cg, gy, at, ch, gz, au, ci, gA, et, gB, av, cj, gC, aw int64
	var ck, mC, gD, gE, ax, gF, ay, i, b, cl, mD, gG, bA, s, eu, cm int64
	var mE, gH, ev, gI, t, cn, mF, gJ, gK, u, co, mG, gL, bB, v, ew int64
	var cp, mH, gM, ex, gN, w, cq, gO, az, cr, gP, aA, cs, gQ, aB, ct int64
	var mI, gR, bC, cu, mJ, gS, bD, x, ey, cv, mK, gT, ez, gU, y, cw int64
	var mL, gV, gW, z, cx, mM, gX, bE, A, eA, cy, mN, gY, eB, gZ, B int64
	var cz, g0, aC, cA, g1, aD, cB, g2, aE, cC, mO, g3, bF, l, cD, mP int64
	var g4, bG, C, eC, cE, mQ, g5, eD, g6, D, cF, g7, aF, cG, g8, aG int64
	var cH, g9, aH, cI, ha, aI, aJ, cJ, hb, aK, cK, hc, aL, cL, hd, aM int64
	var cM, he, aN, cN, hf, aO, aP, cO, hg, aQ, cP, hh, aR, cQ, hi, aS int64
	var cR, hj, aT, cS, hk, aU, cT, mR, hl, aV, o, cU, mS, hm, bH, E int64
	var eE, cV, mT, hn, eF, ho, F, cW, mU, hp, hq, G, cX, mV, hr, cY int64
	var H, eG, cZ, mW, hs, eH, ht, aW, c0, hu, bI, c1, mX, aX, c2, mY int64
	var hv, bJ, I, eI, c3, mZ, hw, eJ, hx, J, hy, c4, hz, aY, c5, hA int64
	var aZ, c6, hB, a0, c7, hC, a1, c8, hD, a2, c9, m0, hE, a3, p, da int64
	var m1, hF, db, K, eK, dc, m2, hG, eL, hH, a4, dd, m3, hI, m4, L int64
	var de, hJ, a5, df, hK, a6, dg, hL, a7, dh, hM, a8, di, hN, a9, dj int64
	var m5, hO, ba, N, dk, m6, hP, bK, O, eM, dl, m7, hQ, eN, hR, P int64
	var dm, hS, bb, dn, hT, bc, do, hU, bd, bL, dp, hV, be, dq, hW, bf int64
	var dr, hX, bg, ds, hY, bh, dt, hZ, bi, du, m8, h0, bj, k, dv, m9 int64
	var h1, bM, Q, eO, dw, na, h2, eP, h3, dx, nb, h4, bN, R, eQ, dy int64
	var nc, h5, eR, h6, S, dz, nd, h7, h8, T, dA, ne, h9, bO, U, eS int64
	var dB, nf, ia, eT, ib, V, dC, ic, bk, dD, ng, id, eU, W, dE, nh int64
	var ie, bP, X, eV, dF, ni, ig, eW, ih, Y, dG, nj, ii, ij, Z, dH int64
	var nk, ik, bQ, aa, eX, dI, nl, il, eY, im, ab, dJ, in, bl, dK, io int64
	var bm, dL, nm, eZ, bR, ac, dM, nn, ip, ad, dN, no, iq, bn, dO, ir int64
	var is, bo, dP, it, bS, dQ, iu, iv, bT, dR, iw, bU, dS, ix, bV, dT int64
	var iy, bW, dU, iz, bX, dV, iA, bY, dW, np, ae, dX, nq, iB, iC, af int64
	var dY, nr, iD, bZ, ag, e0, dZ, ns, iE, e1, iF, ah, d0, iG, bp, d1 int64
	var nt, iH, e2, ai, d2, nu, iI, b0, aj, e3, d3, nv, iJ, e4, iK, ak int64
	var d4, nw, iL, iM, al, d5, nx, iN, b1, am, e5, d6, ny, iO, e6, iP int64
	var an, d7, iQ, bq, d8, iR, br, d9, nz, e7, b2, ao, ea, nA, iS, ap int64
	var eb, nB, iT, bs, ec, iU, iV, bt, ed, iW, b3, ee, iX, iY, b4, ef int64
	var iZ, b5, eg, i0, b6, eh, i1, b7, ei, i2, b8, ej, i3, b9, ek, nC int64
	var i4, bu, i5, bv, g, h, bw, el, nD, i6, em, e8, aq, en, nE, i7 int64
	var e9, i8, bx, eo, nF int64
	if guarded && uint64(l3) >= m.MaxMem || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+16)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int32)(unsafe.Add(a, uint64(l3)+12))
	f = *(*int32)(unsafe.Add(a, uint64(l3)+8))
	e = *(*int32)(unsafe.Add(a, uint64(l3)+4))
	j = *(*int32)(unsafe.Add(a, uint64(l3)))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[113]))) >= 1<<48 {
		panic(oob{})
	}
	i9 = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114])))
	if uint32(i9) < uint32(j) {
		goto P
	}
Q:
	ar = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if uint64(ar) <= 32767 {
		goto R
	}
	jb = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[116]))) = uint8(jb)
	bz = ar
S:
	if uint32(j) < 128 {
		goto T
	}
	if 32767 < uint64(bz) {
		gv = bz
		goto U
	}
	q = bz
	er = base.I64_extend_i32_u(j)
	fa = j
V:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(q) <= 32767 {
		goto W
	}
	jd = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[116]))) = uint8(jd)
	es = q
X:
	gu = int64(uint64(er) >> 7)
	fb = base.I32_wrap_i64(gu)
	if base.B2i32(uint64(er) < 16384) == 0 {
		q = es
		er = gu
		fa = fb
		goto V
	}
	r = es
	fc = fb
Y:
	if uint64(r) < 32768 {
		goto Z
	}
	gv = r
U:
	je = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[116]))) = uint8(je)
	gx = gv
aa:
	gz = gx
	au = l0 + 4660
ab:
	jg = 0
	if guarded && uint64(au) >= m.MaxMem || !guarded && uint64(au)|(m.MemSize.Load()-uint64(au+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(au))) = uint8(jg)
	gE = gz
	ax = au
ac:
	jk = 0
	if guarded && uint64(ax) >= m.MaxMem || !guarded && uint64(ax)|(m.MemSize.Load()-uint64(ax+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ax))) = uint8(jk)
	gF = gE
	ay = ax
ad:
	jl = 0
	if guarded && uint64(ay) >= m.MaxMem || !guarded && uint64(ay)|(m.MemSize.Load()-uint64(ay+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ay))) = uint8(jl)
	i = gF
	b = ay
ae:
	if l2&1 != 0 {
		l = i
		goto e
	}
	fd = int32(1) << (uint(l1&15) % 32)
	if fd&40449 != 0 {
		l = i
		goto e
	}
	if fd&30 != 0 {
		goto af
	}
	jn = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114])))
	if uint32(jn) < uint32(e) {
		goto ag
	}
ah:
	if uint64(i) <= 32767 {
		goto ai
	}
	jp = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(jp)
	bA = i
aj:
	if uint32(e) < 128 {
		goto ak
	}
	if 32767 < uint64(bA) {
		gK = bA
		goto t
	}
	s = bA
	eu = base.I64_extend_i32_u(e)
	fe = e
al:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(s) <= 32767 {
		goto am
	}
	jr = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(jr)
	ev = s
an:
	gI = int64(uint64(eu) >> 7)
	ff = base.I32_wrap_i64(gI)
	if base.B2i32(uint64(eu) < 16384) == 0 {
		s = ev
		eu = gI
		fe = ff
		goto al
	}
	t = ev
	fg = ff
ao:
	if 32767 < uint64(t) {
		gK = t
		goto t
	}
	cn = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(cn+t) >= m.MaxMem || !guarded && uint64(cn+t)|(m.MemSize.Load()-uint64(cn+t+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cn+t))) = uint8(fg)
	mF = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	gJ = mF + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = gJ
	u = gJ
ap:
	jt = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114])))
	if uint32(jt) < uint32(f) {
		goto aq
	}
ar:
	if uint64(u) <= 32767 {
		goto as
	}
	jv = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(jv)
	bB = u
at:
	if uint32(f) < 128 {
		goto au
	}
	if 32767 < uint64(bB) {
		bC = bB
		goto f
	}
	v = bB
	ew = base.I64_extend_i32_u(f)
	fh = f
av:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(v) <= 32767 {
		goto aw
	}
	jx = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(jx)
	ex = v
ax:
	gN = int64(uint64(ew) >> 7)
	fi = base.I32_wrap_i64(gN)
	if base.B2i32(uint64(ew) < 16384) == 0 {
		v = ex
		ew = gN
		fh = fi
		goto av
	}
	w = ex
	fj = fi
ay:
	if 32768 <= uint64(w) {
		bC = w
		goto f
	}
	cq = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(cq+w) >= m.MaxMem || !guarded && uint64(cq+w)|(m.MemSize.Load()-uint64(cq+w+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cq+w))) = uint8(fj)
	gO = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	az = gO + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = az
	if 32766 < uint64(gO) {
		bC = az
		goto f
	}
	cr = *(*int64)(unsafe.Add(a, uint64(l0)))
	jy = 84
	if guarded && uint64(cr+az) >= m.MaxMem || !guarded && uint64(cr+az)|(m.MemSize.Load()-uint64(cr+az+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cr+az))) = uint8(jy)
	gP = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aA = gP + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aA
	if 32766 < uint64(gP) {
		bC = aA
		goto f
	}
	cs = *(*int64)(unsafe.Add(a, uint64(l0)))
	jz = 173
	if guarded && uint64(cs+aA) >= m.MaxMem || !guarded && uint64(cs+aA)|(m.MemSize.Load()-uint64(cs+aA+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cs+aA))) = uint8(jz)
	gQ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aB = gQ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aB
	if 32766 < uint64(gQ) {
		bC = aB
		goto f
	}
	ct = *(*int64)(unsafe.Add(a, uint64(l0)))
	jA = 132
	if guarded && uint64(ct+aB) >= m.MaxMem || !guarded && uint64(ct+aB)|(m.MemSize.Load()-uint64(ct+aB+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ct+aB))) = uint8(jA)
	mI = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	gR = mI + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = gR
	l = gR
e:
	jQ = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114])))
	if uint32(jQ) < uint32(d) {
		goto az
	}
aA:
	if uint64(l) <= 32767 {
		goto aB
	}
	jS = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(jS)
	bG = l
aC:
	if uint32(d) < 128 {
		goto aD
	}
	if 32767 < uint64(bG) {
		aJ = bG
		goto g
	}
	C = bG
	eC = base.I64_extend_i32_u(d)
	fq = d
aE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(C) <= 32767 {
		goto aF
	}
	jU = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(jU)
	eD = C
aG:
	g6 = int64(uint64(eC) >> 7)
	fr = base.I32_wrap_i64(g6)
	if base.B2i32(uint64(eC) < 16384) == 0 {
		C = eD
		eC = g6
		fq = fr
		goto aE
	}
	D = eD
	fs = fr
aH:
	if 32768 <= uint64(D) {
		aJ = D
		goto g
	}
	cF = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(cF+D) >= m.MaxMem || !guarded && uint64(cF+D)|(m.MemSize.Load()-uint64(cF+D+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cF+D))) = uint8(fs)
	g7 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aF = g7 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aF
	if 32766 < uint64(g7) {
		aJ = aF
		goto g
	}
	cG = *(*int64)(unsafe.Add(a, uint64(l0)))
	jV = 66
	if guarded && uint64(cG+aF) >= m.MaxMem || !guarded && uint64(cG+aF)|(m.MemSize.Load()-uint64(cG+aF+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cG+aF))) = uint8(jV)
	g8 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aG = g8 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aG
	if 32766 < uint64(g8) {
		aJ = aG
		goto g
	}
	cH = *(*int64)(unsafe.Add(a, uint64(l0)))
	jW = 255
	if guarded && uint64(cH+aG) >= m.MaxMem || !guarded && uint64(cH+aG)|(m.MemSize.Load()-uint64(cH+aG+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cH+aG))) = uint8(jW)
	g9 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aH = g9 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aH
	if 32766 < uint64(g9) {
		aJ = aH
		goto g
	}
	cI = *(*int64)(unsafe.Add(a, uint64(l0)))
	jX = 1
	if guarded && uint64(cI+aH) >= m.MaxMem || !guarded && uint64(cI+aH)|(m.MemSize.Load()-uint64(cI+aH+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cI+aH))) = uint8(jX)
	ha = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aI = ha + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aI
	if uint64(ha) < 32767 {
		goto aI
	}
	aJ = aI
g:
	jY = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(jY)
	aP = aJ
h:
	j4 = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(j4)
	aV = aP
i:
	kb = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(kb)
	o = aV
aJ:
	ft = 28
	if (l1<<(uint(ft)%32)-268435456)>>(uint(ft)%32) < 0 {
		p = o
		goto u
	}
	kc = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114])))
	if uint32(kc) < uint32(e) {
		goto aK
	}
aL:
	if uint64(o) <= 32767 {
		goto aM
	}
	ke = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(ke)
	bH = o
aN:
	if uint32(e) < 128 {
		goto aO
	}
	if 32767 < uint64(bH) {
		hq = bH
		goto v
	}
	E = bH
	eE = base.I64_extend_i32_u(e)
	fu = e
aP:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(E) <= 32767 {
		goto aQ
	}
	kg = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(kg)
	eF = E
aR:
	ho = int64(uint64(eE) >> 7)
	fv = base.I32_wrap_i64(ho)
	if base.B2i32(uint64(eE) < 16384) == 0 {
		E = eF
		eE = ho
		fu = fv
		goto aP
	}
	F = eF
	fw = fv
aS:
	if 32767 < uint64(F) {
		hq = F
		goto v
	}
	cW = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(cW+F) >= m.MaxMem || !guarded && uint64(cW+F)|(m.MemSize.Load()-uint64(cW+F+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cW+F))) = uint8(fw)
	mU = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hp = mU + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hp
	G = hp
aT:
	ki = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114])))
	if uint32(ki) < uint32(f) {
		goto aU
	}
aV:
	if uint64(G) <= 32767 {
		goto aW
	}
	kk = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(kk)
	cY = G
aX:
	if uint32(f) < 128 {
		goto aY
	}
	if 32767 < uint64(cY) {
		goto q
	}
	H = cY
	eG = base.I64_extend_i32_u(f)
	fx = f
aZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(H) <= 32767 {
		goto a0
	}
	km = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(km)
	eH = H
a1:
	ht = int64(uint64(eG) >> 7)
	fy = base.I32_wrap_i64(ht)
	if base.B2i32(uint64(eG) < 16384) == 0 {
		H = eH
		eG = ht
		fx = fy
		goto aZ
	}
	aW = eH
	fz = fy
a2:
	if 32768 <= uint64(aW) {
		goto q
	}
	c0 = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(c0+aW) >= m.MaxMem || !guarded && uint64(c0+aW)|(m.MemSize.Load()-uint64(c0+aW+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c0+aW))) = uint8(fz)
	hu = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bI = hu + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bI
	if 32766 < uint64(hu) {
		goto q
	}
	c1 = *(*int64)(unsafe.Add(a, uint64(l0)))
	kn = 133
	if guarded && uint64(c1+bI) >= m.MaxMem || !guarded && uint64(c1+bI)|(m.MemSize.Load()-uint64(c1+bI+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c1+bI))) = uint8(kn)
	mX = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = mX + 1
a3:
	kp = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114])))
	if uint32(kp) < uint32(d) {
		goto a4
	}
a5:
	aX = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if uint64(aX) <= 32767 {
		goto a6
	}
	kr = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(kr)
	bJ = aX
a7:
	if uint32(d) < 128 {
		goto a8
	}
	if 32767 < uint64(bJ) {
		hy = bJ
		goto a9
	}
	I = bJ
	eI = base.I64_extend_i32_u(d)
	fA = d
ba:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(I) <= 32767 {
		goto bb
	}
	kt = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(kt)
	eJ = I
bc:
	hx = int64(uint64(eI) >> 7)
	fB = base.I32_wrap_i64(hx)
	if base.B2i32(uint64(eI) < 16384) == 0 {
		I = eJ
		eI = hx
		fA = fB
		goto ba
	}
	J = eJ
	fC = fB
bd:
	if uint64(J) < 32768 {
		goto be
	}
	hy = J
a9:
	ku = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(ku)
	a3 = hy
j:
	kA = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(kA)
	p = a3
u:
	kB = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114])))
	if uint32(kB) < uint32(d) {
		goto bf
	}
bg:
	if uint64(p) <= 32767 {
		goto bh
	}
	kD = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(kD)
	db = p
bi:
	if uint32(d) < 128 {
		goto bj
	}
	if 32767 < uint64(db) {
		goto w
	}
	K = db
	eK = base.I64_extend_i32_u(d)
	fD = d
bk:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(K) <= 32767 {
		goto bl
	}
	kF = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(kF)
	eL = K
bm:
	hH = int64(uint64(eK) >> 7)
	fE = base.I32_wrap_i64(hH)
	if base.B2i32(uint64(eK) < 16384) == 0 {
		K = eL
		eK = hH
		fD = fE
		goto bk
	}
	a4 = eL
	fF = fE
bn:
	if 32767 < uint64(a4) {
		goto w
	}
	dd = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(dd+a4) >= m.MaxMem || !guarded && uint64(dd+a4)|(m.MemSize.Load()-uint64(dd+a4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dd+a4))) = uint8(fF)
	m3 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hI = m3 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hI
	L = hI
bo:
	if 32768 <= uint64(L) {
		goto bp
	}
	de = *(*int64)(unsafe.Add(a, uint64(l0)))
	kI = 80
	if guarded && uint64(de+L) >= m.MaxMem || !guarded && uint64(de+L)|(m.MemSize.Load()-uint64(de+L+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(de+L))) = uint8(kI)
	hJ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a5 = hJ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a5
	if 32766 < uint64(hJ) {
		ba = a5
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint64(l0)))
	kJ = 173
	if guarded && uint64(df+a5) >= m.MaxMem || !guarded && uint64(df+a5)|(m.MemSize.Load()-uint64(df+a5+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(df+a5))) = uint8(kJ)
	hK = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a6 = hK + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a6
	if 32766 < uint64(hK) {
		ba = a6
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint64(l0)))
	kK = 66
	if guarded && uint64(dg+a6) >= m.MaxMem || !guarded && uint64(dg+a6)|(m.MemSize.Load()-uint64(dg+a6+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dg+a6))) = uint8(kK)
	hL = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a7 = hL + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a7
	if 32766 < uint64(hL) {
		ba = a7
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint64(l0)))
	kL = 6
	if guarded && uint64(dh+a7) >= m.MaxMem || !guarded && uint64(dh+a7)|(m.MemSize.Load()-uint64(dh+a7+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dh+a7))) = uint8(kL)
	hM = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a8 = hM + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a8
	if 32766 < uint64(hM) {
		ba = a8
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint64(l0)))
	kM = 134
	if guarded && uint64(di+a8) >= m.MaxMem || !guarded && uint64(di+a8)|(m.MemSize.Load()-uint64(di+a8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(di+a8))) = uint8(kM)
	hN = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a9 = hN + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a9
	if 32766 < uint64(hN) {
		ba = a9
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint64(l0)))
	kN = 132
	if guarded && uint64(dj+a9) >= m.MaxMem || !guarded && uint64(dj+a9)|(m.MemSize.Load()-uint64(dj+a9+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dj+a9))) = uint8(kN)
	m5 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hO = m5 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hO
	N = hO
bq:
	fG = 15
	ep = l1 & fG
	if ep == fG {
		goto x
	}
	fH = int32(1) << (uint(ep) % 32)
	if fH&8738 != 0 {
		goto br
	}
	if fH&17476 != 0 {
		goto bs
	}
	fI = 1
	if fI<<(uint(ep)%32)&2184 == 0 {
		goto x
	}
	fK = 32
	fL = fI
bt:
	ca = fK
	eq = fL
	by = 0
bu:
	kP = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114])))
	if uint32(kP) < uint32(d) {
		goto bv
	}
bw:
	if uint64(N) <= 32767 {
		goto bx
	}
	kR = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(kR)
	bK = N
by:
	if uint32(d) < 128 {
		goto bz
	}
	if 32767 < uint64(bK) {
		bL = bK
		goto m
	}
	O = bK
	eM = base.I64_extend_i32_u(d)
	fM = d
bA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(O) <= 32767 {
		goto bB
	}
	kT = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(kT)
	eN = O
bC:
	hR = int64(uint64(eM) >> 7)
	fN = base.I32_wrap_i64(hR)
	if base.B2i32(uint64(eM) < 16384) == 0 {
		O = eN
		eM = hR
		fM = fN
		goto bA
	}
	P = eN
	fO = fN
bD:
	if 32768 <= uint64(P) {
		bL = P
		goto m
	}
	dm = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(dm+P) >= m.MaxMem || !guarded && uint64(dm+P)|(m.MemSize.Load()-uint64(dm+P+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dm+P))) = uint8(fO)
	hS = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bb = hS + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bb
	if 32766 < uint64(hS) {
		bL = bb
		goto m
	}
	dn = *(*int64)(unsafe.Add(a, uint64(l0)))
	kU = 66
	if guarded && uint64(dn+bb) >= m.MaxMem || !guarded && uint64(dn+bb)|(m.MemSize.Load()-uint64(dn+bb+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dn+bb))) = uint8(kU)
	hT = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bc = hT + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bc
	if 32766 < uint64(hT) {
		bL = bc
		goto m
	}
	do = *(*int64)(unsafe.Add(a, uint64(l0)))
	kV = ca - 8
	if guarded && uint64(do+bc) >= m.MaxMem || !guarded && uint64(do+bc)|(m.MemSize.Load()-uint64(do+bc+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(do+bc))) = uint8(kV)
	hU = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bd = hU + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bd
	if uint64(hU) < 32767 {
		goto bE
	}
	bL = bd
m:
	kW = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(kW)
	bj = bL
k:
	k3 = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(k3)
	k = bj
bF:
	fP = int32(1) << (uint(l1&15) % 32)
	if fP&65025 != 0 {
		g = l0
		h = b
		n = j
		goto n
	}
	if fP&30 != 0 {
		goto bG
	}
	k9 = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114])))
	if uint32(k9) < uint32(e) {
		goto bH
	}
bI:
	if uint64(k) <= 32767 {
		goto bJ
	}
	lb = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(lb)
	bN = k
bK:
	if uint32(e) < 128 {
		goto bL
	}
	if 32767 < uint64(bN) {
		h8 = bN
		goto y
	}
	R = bN
	eQ = base.I64_extend_i32_u(e)
	fS = e
bM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(R) <= 32767 {
		goto bN
	}
	ld = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(ld)
	eR = R
bO:
	h6 = int64(uint64(eQ) >> 7)
	fT = base.I32_wrap_i64(h6)
	if base.B2i32(uint64(eQ) < 16384) == 0 {
		R = eR
		eQ = h6
		fS = fT
		goto bM
	}
	S = eR
	fU = fT
bP:
	if 32767 < uint64(S) {
		h8 = S
		goto y
	}
	dz = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(dz+S) >= m.MaxMem || !guarded && uint64(dz+S)|(m.MemSize.Load()-uint64(dz+S+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dz+S))) = uint8(fU)
	nd = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	h7 = nd + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = h7
	T = h7
bQ:
	lf = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114])))
	if uint32(lf) < uint32(f) {
		goto bR
	}
bS:
	if uint64(T) <= 32767 {
		goto bT
	}
	lh = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(lh)
	bO = T
bU:
	if 128 <= uint32(f) {
		goto bV
	}
	V = bO
	fX = f
bW:
	if 32768 <= uint64(V) {
		eU = V
		goto r
	}
	dC = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(dC+V) >= m.MaxMem || !guarded && uint64(dC+V)|(m.MemSize.Load()-uint64(dC+V+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dC+V))) = uint8(fX)
	ic = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bk = ic + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bk
	if 32766 < uint64(ic) {
		eU = bk
		goto r
	}
	dD = *(*int64)(unsafe.Add(a, uint64(l0)))
	lk = 133
	if guarded && uint64(dD+bk) >= m.MaxMem || !guarded && uint64(dD+bk)|(m.MemSize.Load()-uint64(dD+bk+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dD+bk))) = uint8(lk)
	ng = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	id = ng + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = id
	W = id
bX:
	lm = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114])))
	if uint32(lm) < uint32(e) {
		goto bY
	}
bZ:
	if uint64(W) <= 32767 {
		goto b0
	}
	lo = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(lo)
	bP = W
b1:
	if 128 <= uint32(e) {
		goto b2
	}
	Y = bP
	f0 = e
b3:
	if 32767 < uint64(Y) {
		ij = Y
		goto z
	}
	dG = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(dG+Y) >= m.MaxMem || !guarded && uint64(dG+Y)|(m.MemSize.Load()-uint64(dG+Y+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dG+Y))) = uint8(f0)
	nj = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ii = nj + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ii
	Z = ii
b4:
	ls = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114])))
	if uint32(ls) < uint32(d) {
		goto b5
	}
b6:
	if uint64(Z) <= 32767 {
		goto b7
	}
	lu = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(lu)
	bQ = Z
b8:
	if 128 <= uint32(d) {
		goto b9
	}
	ab = bQ
	f3 = d
ca:
	if 32768 <= uint64(ab) {
		bR = ab
		goto o
	}
	dJ = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(dJ+ab) >= m.MaxMem || !guarded && uint64(dJ+ab)|(m.MemSize.Load()-uint64(dJ+ab+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dJ+ab))) = uint8(f3)
	in = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bl = in + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bl
	if 32766 < uint64(in) {
		bR = bl
		goto o
	}
	dK = *(*int64)(unsafe.Add(a, uint64(l0)))
	lx = 133
	if guarded && uint64(dK+bl) >= m.MaxMem || !guarded && uint64(dK+bl)|(m.MemSize.Load()-uint64(dK+bl+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dK+bl))) = uint8(lx)
	io = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bm = io + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bm
	if 32766 < uint64(io) {
		bR = bm
		goto o
	}
	dL = *(*int64)(unsafe.Add(a, uint64(l0)))
	ly = 131
	if guarded && uint64(dL+bm) >= m.MaxMem || !guarded && uint64(dL+bm)|(m.MemSize.Load()-uint64(dL+bm+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dL+bm))) = uint8(ly)
	nm = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	eZ = nm + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = eZ
	if by == 0 {
		ac = eZ
		goto A
	}
	bo = eZ
cb:
	if 32767 < uint64(bo) {
		goto b
	}
	dP = *(*int64)(unsafe.Add(a, uint64(l0)))
	lE = 66
	if guarded && uint64(dP+bo) >= m.MaxMem || !guarded && uint64(dP+bo)|(m.MemSize.Load()-uint64(dP+bo+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dP+bo))) = uint8(lE)
	it = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bS = it + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bS
	if 32766 < uint64(it) {
		goto b
	}
	dQ = *(*int64)(unsafe.Add(a, uint64(l0)))
	lF = 4
	if guarded && uint64(dQ+bS) >= m.MaxMem || !guarded && uint64(dQ+bS)|(m.MemSize.Load()-uint64(dQ+bS+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dQ+bS))) = uint8(lF)
	iu = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	iv = iu + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = iv
	if 32767 <= uint64(iu) {
		goto b
	}
	bT = iv
	f7 = 134
cc:
	dR = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(dR+bT) >= m.MaxMem || !guarded && uint64(dR+bT)|(m.MemSize.Load()-uint64(dR+bT+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dR+bT))) = uint8(f7)
	iw = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bU = iw + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bU
	if 32766 < uint64(iw) {
		goto c
	}
	dS = *(*int64)(unsafe.Add(a, uint64(l0)))
	lG = 66
	if guarded && uint64(dS+bU) >= m.MaxMem || !guarded && uint64(dS+bU)|(m.MemSize.Load()-uint64(dS+bU+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dS+bU))) = uint8(lG)
	ix = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bV = ix + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bV
	if 32766 < uint64(ix) {
		goto c
	}
	dT = *(*int64)(unsafe.Add(a, uint64(l0)))
	lH = 128
	if guarded && uint64(dT+bV) >= m.MaxMem || !guarded && uint64(dT+bV)|(m.MemSize.Load()-uint64(dT+bV+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dT+bV))) = uint8(lH)
	iy = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bW = iy + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bW
	if 32766 < uint64(iy) {
		goto c
	}
	dU = *(*int64)(unsafe.Add(a, uint64(l0)))
	lI = 16
	if guarded && uint64(dU+bW) >= m.MaxMem || !guarded && uint64(dU+bW)|(m.MemSize.Load()-uint64(dU+bW+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dU+bW))) = uint8(lI)
	iz = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bX = iz + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bX
	if 32766 < uint64(iz) {
		goto c
	}
	dV = *(*int64)(unsafe.Add(a, uint64(l0)))
	lJ = 131
	if guarded && uint64(dV+bX) >= m.MaxMem || !guarded && uint64(dV+bX)|(m.MemSize.Load()-uint64(dV+bX+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dV+bX))) = uint8(lJ)
	iA = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bY = iA + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bY
	if 32766 < uint64(iA) {
		goto c
	}
	dW = *(*int64)(unsafe.Add(a, uint64(l0)))
	lK = 132
	if guarded && uint64(dW+bY) >= m.MaxMem || !guarded && uint64(dW+bY)|(m.MemSize.Load()-uint64(dW+bY+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dW+bY))) = uint8(lK)
	np = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = np + 1
	g = l0
	h = b
	n = j
n:
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+int64(_consts[113]))) >= 1<<48 {
		panic(oob{})
	}
	mu = *(*int32)(unsafe.Add(a, uint64(g)+uint64(_consts[114])))
	if uint32(mu) < uint32(n) {
		goto cd
	}
ce:
	bw = *(*int64)(unsafe.Add(a, uint64(g)+8))
	if uint64(bw) <= 32767 {
		goto cf
	}
	mw = 0
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(mw)
	em = bw
cg:
	if 128 <= uint32(n) {
		goto ch
	}
	bx = em
	gr = n
ci:
	if 32767 < uint64(bx) {
		goto B
	}
	eo = *(*int64)(unsafe.Add(a, uint64(g)))
	if guarded && uint64(eo+bx) >= m.MaxMem || !guarded && uint64(eo+bx)|(m.MemSize.Load()-uint64(eo+bx+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eo+bx))) = uint8(gr)
	nF = *(*int64)(unsafe.Add(a, uint64(g)+8))
	*(*int64)(unsafe.Add(a, uint64(g)+8)) = nF + 1
	m.StepsLeft = c
	return
P:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114]))) = j
	goto Q
R:
	cd = *(*int64)(unsafe.Add(a, uint64(l0)))
	ja = 32
	if guarded && uint64(cd+ar) >= m.MaxMem || !guarded && uint64(cd+ar)|(m.MemSize.Load()-uint64(cd+ar+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cd+ar))) = uint8(ja)
	mA = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	gs = mA + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = gs
	bz = gs
	goto S
cj:
	ci = *(*int64)(unsafe.Add(a, uint64(l0)))
	if l2&1 != 0 {
		goto ck
	}
	gA = -2262
cl:
	if uint32((l1+3)&15) < 2 {
		goto cm
	}
	et = gA
cn:
	jh = base.I32_wrap_i64(et) | 128
	if guarded && uint64(ci+at) >= m.MaxMem || !guarded && uint64(ci+at)|(m.MemSize.Load()-uint64(ci+at+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ci+at))) = uint8(jh)
	gB = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	av = gB + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = av
	if 32766 < uint64(gB) {
		gE = av
		ax = ch
		goto ac
	}
	cj = *(*int64)(unsafe.Add(a, uint64(l0)))
	ji = base.I32_wrap_i64(int64(uint64(et)>>7)) & 126
	if guarded && uint64(cj+av) >= m.MaxMem || !guarded && uint64(cj+av)|(m.MemSize.Load()-uint64(cj+av+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cj+av))) = uint8(ji)
	gC = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aw = gC + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aw
	if 32766 < uint64(gC) {
		gF = aw
		ay = ch
		goto ad
	}
	ck = *(*int64)(unsafe.Add(a, uint64(l0)))
	jj = 131
	if guarded && uint64(ck+aw) >= m.MaxMem || !guarded && uint64(ck+aw)|(m.MemSize.Load()-uint64(ck+aw+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ck+aw))) = uint8(jj)
	mC = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	gD = mC + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = gD
	i = gD
	b = ch
	goto ae
co:
	cg = *(*int64)(unsafe.Add(a, uint64(l0)))
	jf = 66
	if guarded && uint64(cg+as) >= m.MaxMem || !guarded && uint64(cg+as)|(m.MemSize.Load()-uint64(cg+as+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cg+as))) = uint8(jf)
	gy = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	at = gy + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = at
	ch = l0 + 4660
	if uint64(gy) < 32767 {
		goto cj
	}
	gz = at
	au = ch
	goto ab
Z:
	cf = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(cf+r) >= m.MaxMem || !guarded && uint64(cf+r)|(m.MemSize.Load()-uint64(cf+r+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cf+r))) = uint8(fc)
	gw = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	as = gw + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = as
	if uint64(gw) < 32767 {
		goto co
	}
	gx = as
	goto aa
T:
	r = bz
	fc = j
	goto Y
W:
	ce = *(*int64)(unsafe.Add(a, uint64(l0)))
	jc = fa | 128
	if guarded && uint64(ce+q) >= m.MaxMem || !guarded && uint64(ce+q)|(m.MemSize.Load()-uint64(ce+q+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ce+q))) = uint8(jc)
	mB = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	gt = mB + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = gt
	es = gt
	goto X
ck:
	gA = -2261
	goto cl
cm:
	et = -213
	goto cn
C:
	if uint64(i) <= 32767 {
		goto cp
	}
	jD = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(jD)
	bD = i
cq:
	if uint32(d) < 128 {
		goto cr
	}
	if 32767 < uint64(bD) {
		gW = bD
		goto D
	}
	x = bD
	ey = base.I64_extend_i32_u(d)
	fk = d
cs:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(x) <= 32767 {
		goto ct
	}
	jF = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(jF)
	ez = x
cu:
	gU = int64(uint64(ey) >> 7)
	fl = base.I32_wrap_i64(gU)
	if base.B2i32(uint64(ey) < 16384) == 0 {
		x = ez
		ey = gU
		fk = fl
		goto cs
	}
	y = ez
	fm = fl
cv:
	if 32767 < uint64(y) {
		gW = y
		goto D
	}
	cw = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(cw+y) >= m.MaxMem || !guarded && uint64(cw+y)|(m.MemSize.Load()-uint64(cw+y+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cw+y))) = uint8(fm)
	mL = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	gV = mL + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = gV
	z = gV
cw:
	jH = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114])))
	if uint32(jH) < uint32(e) {
		goto cx
	}
cy:
	if uint64(z) <= 32767 {
		goto cz
	}
	jJ = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(jJ)
	bE = z
cA:
	if uint32(e) < 128 {
		goto cB
	}
	if 32767 < uint64(bE) {
		bF = bE
		goto l
	}
	A = bE
	eA = base.I64_extend_i32_u(e)
	fn = e
cC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(A) <= 32767 {
		goto cD
	}
	jL = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(jL)
	eB = A
cE:
	gZ = int64(uint64(eA) >> 7)
	fo = base.I32_wrap_i64(gZ)
	if base.B2i32(uint64(eA) < 16384) == 0 {
		A = eB
		eA = gZ
		fn = fo
		goto cC
	}
	B = eB
	fp = fo
cF:
	if 32768 <= uint64(B) {
		bF = B
		goto l
	}
	cz = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(cz+B) >= m.MaxMem || !guarded && uint64(cz+B)|(m.MemSize.Load()-uint64(cz+B+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cz+B))) = uint8(fp)
	g0 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aC = g0 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aC
	if 32766 < uint64(g0) {
		bF = aC
		goto l
	}
	cA = *(*int64)(unsafe.Add(a, uint64(l0)))
	jM = 84
	if guarded && uint64(cA+aC) >= m.MaxMem || !guarded && uint64(cA+aC)|(m.MemSize.Load()-uint64(cA+aC+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cA+aC))) = uint8(jM)
	g1 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aD = g1 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aD
	if 32766 < uint64(g1) {
		bF = aD
		goto l
	}
	cB = *(*int64)(unsafe.Add(a, uint64(l0)))
	jN = 173
	if guarded && uint64(cB+aD) >= m.MaxMem || !guarded && uint64(cB+aD)|(m.MemSize.Load()-uint64(cB+aD+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cB+aD))) = uint8(jN)
	g2 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aE = g2 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aE
	if 32766 < uint64(g2) {
		bF = aE
		goto l
	}
	cC = *(*int64)(unsafe.Add(a, uint64(l0)))
	jO = 132
	if guarded && uint64(cC+aE) >= m.MaxMem || !guarded && uint64(cC+aE)|(m.MemSize.Load()-uint64(cC+aE+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cC+aE))) = uint8(jO)
	mO = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	g3 = mO + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = g3
	l = g3
	goto e
af:
	jm = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114])))
	if uint32(d) <= uint32(jm) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114]))) = d
	goto C
ag:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114]))) = e
	goto ah
ai:
	cl = *(*int64)(unsafe.Add(a, uint64(l0)))
	jo = 32
	if guarded && uint64(cl+i) >= m.MaxMem || !guarded && uint64(cl+i)|(m.MemSize.Load()-uint64(cl+i+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cl+i))) = uint8(jo)
	mD = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	gG = mD + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = gG
	bA = gG
	goto aj
t:
	js = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(js)
	u = gK
	goto ap
ak:
	t = bA
	fg = e
	goto ao
am:
	cm = *(*int64)(unsafe.Add(a, uint64(l0)))
	jq = fe | 128
	if guarded && uint64(cm+s) >= m.MaxMem || !guarded && uint64(cm+s)|(m.MemSize.Load()-uint64(cm+s+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cm+s))) = uint8(jq)
	mE = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	gH = mE + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = gH
	ev = gH
	goto an
aq:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114]))) = f
	goto ar
as:
	co = *(*int64)(unsafe.Add(a, uint64(l0)))
	ju = 32
	if guarded && uint64(co+u) >= m.MaxMem || !guarded && uint64(co+u)|(m.MemSize.Load()-uint64(co+u+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(co+u))) = uint8(ju)
	mG = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	gL = mG + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = gL
	bB = gL
	goto at
f:
	jB = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(jB)
	l = bC
	goto e
au:
	w = bB
	fj = f
	goto ay
aw:
	cp = *(*int64)(unsafe.Add(a, uint64(l0)))
	jw = fh | 128
	if guarded && uint64(cp+v) >= m.MaxMem || !guarded && uint64(cp+v)|(m.MemSize.Load()-uint64(cp+v+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cp+v))) = uint8(jw)
	mH = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	gM = mH + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = gM
	ex = gM
	goto ax
cp:
	cu = *(*int64)(unsafe.Add(a, uint64(l0)))
	jC = 32
	if guarded && uint64(cu+i) >= m.MaxMem || !guarded && uint64(cu+i)|(m.MemSize.Load()-uint64(cu+i+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cu+i))) = uint8(jC)
	mJ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	gS = mJ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = gS
	bD = gS
	goto cq
D:
	jG = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(jG)
	z = gW
	goto cw
cr:
	y = bD
	fm = d
	goto cv
ct:
	cv = *(*int64)(unsafe.Add(a, uint64(l0)))
	jE = fk | 128
	if guarded && uint64(cv+x) >= m.MaxMem || !guarded && uint64(cv+x)|(m.MemSize.Load()-uint64(cv+x+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cv+x))) = uint8(jE)
	mK = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	gT = mK + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = gT
	ez = gT
	goto cu
cx:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114]))) = e
	goto cy
cz:
	cx = *(*int64)(unsafe.Add(a, uint64(l0)))
	jI = 32
	if guarded && uint64(cx+z) >= m.MaxMem || !guarded && uint64(cx+z)|(m.MemSize.Load()-uint64(cx+z+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cx+z))) = uint8(jI)
	mM = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	gX = mM + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = gX
	bE = gX
	goto cA
l:
	jP = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(jP)
	l = bF
	goto e
cB:
	B = bE
	fp = e
	goto cF
cD:
	cy = *(*int64)(unsafe.Add(a, uint64(l0)))
	jK = fn | 128
	if guarded && uint64(cy+A) >= m.MaxMem || !guarded && uint64(cy+A)|(m.MemSize.Load()-uint64(cy+A+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cy+A))) = uint8(jK)
	mN = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	gY = mN + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = gY
	eB = gY
	goto cE
az:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114]))) = d
	goto aA
aB:
	cD = *(*int64)(unsafe.Add(a, uint64(l0)))
	jR = 32
	if guarded && uint64(cD+l) >= m.MaxMem || !guarded && uint64(cD+l)|(m.MemSize.Load()-uint64(cD+l+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cD+l))) = uint8(jR)
	mP = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	g4 = mP + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = g4
	bG = g4
	goto aC
cG:
	cO = *(*int64)(unsafe.Add(a, uint64(l0)))
	j5 = 80
	if guarded && uint64(cO+aO) >= m.MaxMem || !guarded && uint64(cO+aO)|(m.MemSize.Load()-uint64(cO+aO+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cO+aO))) = uint8(j5)
	hg = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aQ = hg + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aQ
	if 32766 < uint64(hg) {
		aV = aQ
		goto i
	}
	cP = *(*int64)(unsafe.Add(a, uint64(l0)))
	j6 = 173
	if guarded && uint64(cP+aQ) >= m.MaxMem || !guarded && uint64(cP+aQ)|(m.MemSize.Load()-uint64(cP+aQ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cP+aQ))) = uint8(j6)
	hh = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aR = hh + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aR
	if 32766 < uint64(hh) {
		aV = aR
		goto i
	}
	cQ = *(*int64)(unsafe.Add(a, uint64(l0)))
	j7 = 66
	if guarded && uint64(cQ+aR) >= m.MaxMem || !guarded && uint64(cQ+aR)|(m.MemSize.Load()-uint64(cQ+aR+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cQ+aR))) = uint8(j7)
	hi = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aS = hi + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aS
	if 32766 < uint64(hi) {
		aV = aS
		goto i
	}
	cR = *(*int64)(unsafe.Add(a, uint64(l0)))
	j8 = 2
	if guarded && uint64(cR+aS) >= m.MaxMem || !guarded && uint64(cR+aS)|(m.MemSize.Load()-uint64(cR+aS+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cR+aS))) = uint8(j8)
	hj = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aT = hj + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aT
	if 32766 < uint64(hj) {
		aV = aT
		goto i
	}
	cS = *(*int64)(unsafe.Add(a, uint64(l0)))
	j9 = 134
	if guarded && uint64(cS+aT) >= m.MaxMem || !guarded && uint64(cS+aT)|(m.MemSize.Load()-uint64(cS+aT+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cS+aT))) = uint8(j9)
	hk = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aU = hk + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aU
	if 32766 < uint64(hk) {
		aV = aU
		goto i
	}
	cT = *(*int64)(unsafe.Add(a, uint64(l0)))
	ka = 132
	if guarded && uint64(cT+aU) >= m.MaxMem || !guarded && uint64(cT+aU)|(m.MemSize.Load()-uint64(cT+aU+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cT+aU))) = uint8(ka)
	mR = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hl = mR + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hl
	o = hl
	goto aJ
aI:
	cJ = *(*int64)(unsafe.Add(a, uint64(l0)))
	jZ = 131
	if guarded && uint64(cJ+aI) >= m.MaxMem || !guarded && uint64(cJ+aI)|(m.MemSize.Load()-uint64(cJ+aI+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cJ+aI))) = uint8(jZ)
	hb = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aK = hb + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aK
	if 32766 < uint64(hb) {
		aP = aK
		goto h
	}
	cK = *(*int64)(unsafe.Add(a, uint64(l0)))
	j0 = 123
	if guarded && uint64(cK+aK) >= m.MaxMem || !guarded && uint64(cK+aK)|(m.MemSize.Load()-uint64(cK+aK+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cK+aK))) = uint8(j0)
	hc = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aL = hc + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aL
	if 32766 < uint64(hc) {
		aP = aL
		goto h
	}
	cL = *(*int64)(unsafe.Add(a, uint64(l0)))
	j1 = 66
	if guarded && uint64(cL+aL) >= m.MaxMem || !guarded && uint64(cL+aL)|(m.MemSize.Load()-uint64(cL+aL+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cL+aL))) = uint8(j1)
	hd = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aM = hd + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aM
	if 32766 < uint64(hd) {
		aP = aM
		goto h
	}
	cM = *(*int64)(unsafe.Add(a, uint64(l0)))
	j2 = 1
	if guarded && uint64(cM+aM) >= m.MaxMem || !guarded && uint64(cM+aM)|(m.MemSize.Load()-uint64(cM+aM+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cM+aM))) = uint8(j2)
	he = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aN = he + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aN
	if 32766 < uint64(he) {
		aP = aN
		goto h
	}
	cN = *(*int64)(unsafe.Add(a, uint64(l0)))
	j3 = 131
	if guarded && uint64(cN+aN) >= m.MaxMem || !guarded && uint64(cN+aN)|(m.MemSize.Load()-uint64(cN+aN+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cN+aN))) = uint8(j3)
	hf = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aO = hf + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aO
	if uint64(hf) < 32767 {
		goto cG
	}
	aP = aO
	goto h
aD:
	D = bG
	fs = d
	goto aH
aF:
	cE = *(*int64)(unsafe.Add(a, uint64(l0)))
	jT = fq | 128
	if guarded && uint64(cE+C) >= m.MaxMem || !guarded && uint64(cE+C)|(m.MemSize.Load()-uint64(cE+C+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cE+C))) = uint8(jT)
	mQ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	g5 = mQ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = g5
	eD = g5
	goto aG
aK:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114]))) = e
	goto aL
aM:
	cU = *(*int64)(unsafe.Add(a, uint64(l0)))
	kd = 32
	if guarded && uint64(cU+o) >= m.MaxMem || !guarded && uint64(cU+o)|(m.MemSize.Load()-uint64(cU+o+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cU+o))) = uint8(kd)
	mS = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hm = mS + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hm
	bH = hm
	goto aN
v:
	kh = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(kh)
	G = hq
	goto aT
aO:
	F = bH
	fw = e
	goto aS
aQ:
	cV = *(*int64)(unsafe.Add(a, uint64(l0)))
	kf = fu | 128
	if guarded && uint64(cV+E) >= m.MaxMem || !guarded && uint64(cV+E)|(m.MemSize.Load()-uint64(cV+E+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cV+E))) = uint8(kf)
	mT = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hn = mT + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hn
	eF = hn
	goto aR
aU:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114]))) = f
	goto aV
aW:
	cX = *(*int64)(unsafe.Add(a, uint64(l0)))
	kj = 32
	if guarded && uint64(cX+G) >= m.MaxMem || !guarded && uint64(cX+G)|(m.MemSize.Load()-uint64(cX+G+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cX+G))) = uint8(kj)
	mV = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hr = mV + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hr
	cY = hr
	goto aX
q:
	ko = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(ko)
	goto a3
aY:
	aW = cY
	fz = f
	goto a2
a0:
	cZ = *(*int64)(unsafe.Add(a, uint64(l0)))
	kl = fx | 128
	if guarded && uint64(cZ+H) >= m.MaxMem || !guarded && uint64(cZ+H)|(m.MemSize.Load()-uint64(cZ+H+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cZ+H))) = uint8(kl)
	mW = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hs = mW + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hs
	eH = hs
	goto a1
a4:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114]))) = d
	goto a5
a6:
	c2 = *(*int64)(unsafe.Add(a, uint64(l0)))
	kq = 32
	if guarded && uint64(c2+aX) >= m.MaxMem || !guarded && uint64(c2+aX)|(m.MemSize.Load()-uint64(c2+aX+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c2+aX))) = uint8(kq)
	mY = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hv = mY + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hv
	bJ = hv
	goto a7
be:
	c4 = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(c4+J) >= m.MaxMem || !guarded && uint64(c4+J)|(m.MemSize.Load()-uint64(c4+J+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c4+J))) = uint8(fC)
	hz = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aY = hz + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aY
	if 32766 < uint64(hz) {
		a3 = aY
		goto j
	}
	c5 = *(*int64)(unsafe.Add(a, uint64(l0)))
	kv = 133
	if guarded && uint64(c5+aY) >= m.MaxMem || !guarded && uint64(c5+aY)|(m.MemSize.Load()-uint64(c5+aY+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c5+aY))) = uint8(kv)
	hA = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aZ = hA + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aZ
	if 32766 < uint64(hA) {
		a3 = aZ
		goto j
	}
	c6 = *(*int64)(unsafe.Add(a, uint64(l0)))
	kw = 66
	if guarded && uint64(c6+aZ) >= m.MaxMem || !guarded && uint64(c6+aZ)|(m.MemSize.Load()-uint64(c6+aZ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c6+aZ))) = uint8(kw)
	hB = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a0 = hB + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a0
	if 32766 < uint64(hB) {
		a3 = a0
		goto j
	}
	c7 = *(*int64)(unsafe.Add(a, uint64(l0)))
	kx = 16
	if guarded && uint64(c7+a0) >= m.MaxMem || !guarded && uint64(c7+a0)|(m.MemSize.Load()-uint64(c7+a0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c7+a0))) = uint8(kx)
	hC = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a1 = hC + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a1
	if 32766 < uint64(hC) {
		a3 = a1
		goto j
	}
	c8 = *(*int64)(unsafe.Add(a, uint64(l0)))
	ky = 131
	if guarded && uint64(c8+a1) >= m.MaxMem || !guarded && uint64(c8+a1)|(m.MemSize.Load()-uint64(c8+a1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c8+a1))) = uint8(ky)
	hD = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a2 = hD + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a2
	if 32766 < uint64(hD) {
		a3 = a2
		goto j
	}
	c9 = *(*int64)(unsafe.Add(a, uint64(l0)))
	kz = 132
	if guarded && uint64(c9+a2) >= m.MaxMem || !guarded && uint64(c9+a2)|(m.MemSize.Load()-uint64(c9+a2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c9+a2))) = uint8(kz)
	m0 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hE = m0 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hE
	p = hE
	goto u
a8:
	J = bJ
	fC = d
	goto bd
bb:
	c3 = *(*int64)(unsafe.Add(a, uint64(l0)))
	ks = fA | 128
	if guarded && uint64(c3+I) >= m.MaxMem || !guarded && uint64(c3+I)|(m.MemSize.Load()-uint64(c3+I+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c3+I))) = uint8(ks)
	mZ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hw = mZ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hw
	eJ = hw
	goto bc
bf:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114]))) = d
	goto bg
bh:
	da = *(*int64)(unsafe.Add(a, uint64(l0)))
	kC = 32
	if guarded && uint64(da+p) >= m.MaxMem || !guarded && uint64(da+p)|(m.MemSize.Load()-uint64(da+p+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(da+p))) = uint8(kC)
	m1 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hF = m1 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hF
	db = hF
	goto bi
w:
	kG = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[116]))) = uint8(kG)
	m4 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	L = m4
	goto bo
bj:
	a4 = db
	fF = d
	goto bn
bl:
	dc = *(*int64)(unsafe.Add(a, uint64(l0)))
	kE = fD | 128
	if guarded && uint64(dc+K) >= m.MaxMem || !guarded && uint64(dc+K)|(m.MemSize.Load()-uint64(dc+K+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dc+K))) = uint8(kE)
	m2 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hG = m2 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hG
	eL = hG
	goto bm
a:
	kO = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(kO)
	N = ba
	goto bq
bp:
	kH = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(kH)
	ba = L
	goto a
E:
	fK = fJ
	fL = 1
	goto bt
bs:
	fJ = 16
	goto E
x:
	fJ = 64
	goto E
br:
	ca = 8
	eq = 0
	by = 1
	goto bu
bv:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114]))) = d
	goto bw
bx:
	dk = *(*int64)(unsafe.Add(a, uint64(l0)))
	kQ = 32
	if guarded && uint64(dk+N) >= m.MaxMem || !guarded && uint64(dk+N)|(m.MemSize.Load()-uint64(dk+N+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dk+N))) = uint8(kQ)
	m6 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hP = m6 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hP
	bK = hP
	goto by
bE:
	dp = *(*int64)(unsafe.Add(a, uint64(l0)))
	kX = 136
	if guarded && uint64(dp+bd) >= m.MaxMem || !guarded && uint64(dp+bd)|(m.MemSize.Load()-uint64(dp+bd+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dp+bd))) = uint8(kX)
	hV = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	be = hV + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = be
	if 32766 < uint64(hV) {
		bj = be
		goto k
	}
	dq = *(*int64)(unsafe.Add(a, uint64(l0)))
	kY = 66
	if guarded && uint64(dq+be) >= m.MaxMem || !guarded && uint64(dq+be)|(m.MemSize.Load()-uint64(dq+be+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dq+be))) = uint8(kY)
	hW = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bf = hW + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bf
	if 32766 < uint64(hW) {
		bj = bf
		goto k
	}
	dr = *(*int64)(unsafe.Add(a, uint64(l0)))
	kZ = 128
	if guarded && uint64(dr+bf) >= m.MaxMem || !guarded && uint64(dr+bf)|(m.MemSize.Load()-uint64(dr+bf+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dr+bf))) = uint8(kZ)
	hX = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bg = hX + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bg
	if 32766 < uint64(hX) {
		bj = bg
		goto k
	}
	ds = *(*int64)(unsafe.Add(a, uint64(l0)))
	k0 = 1
	if guarded && uint64(ds+bg) >= m.MaxMem || !guarded && uint64(ds+bg)|(m.MemSize.Load()-uint64(ds+bg+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ds+bg))) = uint8(k0)
	hY = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bh = hY + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bh
	if 32766 < uint64(hY) {
		bj = bh
		goto k
	}
	dt = *(*int64)(unsafe.Add(a, uint64(l0)))
	k1 = 131
	if guarded && uint64(dt+bh) >= m.MaxMem || !guarded && uint64(dt+bh)|(m.MemSize.Load()-uint64(dt+bh+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dt+bh))) = uint8(k1)
	hZ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bi = hZ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bi
	if 32766 < uint64(hZ) {
		bj = bi
		goto k
	}
	du = *(*int64)(unsafe.Add(a, uint64(l0)))
	k2 = 132
	if guarded && uint64(du+bi) >= m.MaxMem || !guarded && uint64(du+bi)|(m.MemSize.Load()-uint64(du+bi+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(du+bi))) = uint8(k2)
	m8 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	h0 = m8 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = h0
	k = h0
	goto bF
bz:
	P = bK
	fO = d
	goto bD
bB:
	dl = *(*int64)(unsafe.Add(a, uint64(l0)))
	kS = fM | 128
	if guarded && uint64(dl+O) >= m.MaxMem || !guarded && uint64(dl+O)|(m.MemSize.Load()-uint64(dl+O+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dl+O))) = uint8(kS)
	m7 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hQ = m7 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hQ
	eN = hQ
	goto bC
F:
	lO = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114])))
	if uint32(lO) < uint32(d) {
		goto cH
	}
cI:
	if uint64(af) <= 32767 {
		goto cJ
	}
	lQ = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(lQ)
	bZ = af
cK:
	if uint32(d) < 128 {
		goto cL
	}
	if 32767 < uint64(bZ) {
		e2 = bZ
		goto s
	}
	ag = bZ
	e0 = base.I64_extend_i32_u(d)
	f9 = d
cM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(ag) <= 32767 {
		goto cN
	}
	lS = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(lS)
	e1 = ag
cO:
	iF = int64(uint64(e0) >> 7)
	ga = base.I32_wrap_i64(iF)
	if base.B2i32(uint64(e0) < 16384) == 0 {
		ag = e1
		e0 = iF
		f9 = ga
		goto cM
	}
	ah = e1
	gb = ga
cP:
	if 32768 <= uint64(ah) {
		e2 = ah
		goto s
	}
	d0 = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(d0+ah) >= m.MaxMem || !guarded && uint64(d0+ah)|(m.MemSize.Load()-uint64(d0+ah+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d0+ah))) = uint8(gb)
	iG = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bp = iG + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bp
	if 32766 < uint64(iG) {
		e2 = bp
		goto s
	}
	d1 = *(*int64)(unsafe.Add(a, uint64(l0)))
	lT = 133
	if guarded && uint64(d1+bp) >= m.MaxMem || !guarded && uint64(d1+bp)|(m.MemSize.Load()-uint64(d1+bp+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d1+bp))) = uint8(lT)
	nt = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	iH = nt + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = iH
	ai = iH
cQ:
	lV = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114])))
	if uint32(lV) < uint32(f) {
		goto cR
	}
cS:
	if uint64(ai) <= 32767 {
		goto cT
	}
	lX = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(lX)
	b0 = ai
cU:
	if 128 <= uint32(f) {
		goto cV
	}
	ak = b0
	ge = f
cW:
	if 32767 < uint64(ak) {
		iM = ak
		goto G
	}
	d4 = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(d4+ak) >= m.MaxMem || !guarded && uint64(d4+ak)|(m.MemSize.Load()-uint64(d4+ak+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d4+ak))) = uint8(ge)
	nw = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	iL = nw + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = iL
	al = iL
cX:
	l5 = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114])))
	if uint32(l5) < uint32(d) {
		goto cY
	}
cZ:
	if uint64(al) <= 32767 {
		goto c0
	}
	l7 = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(l7)
	b1 = al
c1:
	if 128 <= uint32(d) {
		goto c2
	}
	an = b1
	gh = d
c3:
	if 32768 <= uint64(an) {
		b2 = an
		goto p
	}
	d7 = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(d7+an) >= m.MaxMem || !guarded && uint64(d7+an)|(m.MemSize.Load()-uint64(d7+an+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d7+an))) = uint8(gh)
	iQ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bq = iQ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bq
	if 32766 < uint64(iQ) {
		b2 = bq
		goto p
	}
	d8 = *(*int64)(unsafe.Add(a, uint64(l0)))
	ma = 133
	if guarded && uint64(d8+bq) >= m.MaxMem || !guarded && uint64(d8+bq)|(m.MemSize.Load()-uint64(d8+bq+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d8+bq))) = uint8(ma)
	iR = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	br = iR + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = br
	if 32766 < uint64(iR) {
		b2 = br
		goto p
	}
	d9 = *(*int64)(unsafe.Add(a, uint64(l0)))
	mb = 131
	if guarded && uint64(d9+br) >= m.MaxMem || !guarded && uint64(d9+br)|(m.MemSize.Load()-uint64(d9+br+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d9+br))) = uint8(mb)
	nz = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	e7 = nz + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = e7
	if by == 0 {
		ao = e7
		goto H
	}
	bt = e7
c4:
	if 32767 < uint64(bt) {
		goto d
	}
	ed = *(*int64)(unsafe.Add(a, uint64(l0)))
	mh = 66
	if guarded && uint64(ed+bt) >= m.MaxMem || !guarded && uint64(ed+bt)|(m.MemSize.Load()-uint64(ed+bt+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ed+bt))) = uint8(mh)
	iW = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	b3 = iW + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = b3
	if 32766 < uint64(iW) {
		goto d
	}
	ee = *(*int64)(unsafe.Add(a, uint64(l0)))
	mi = 4
	if guarded && uint64(ee+b3) >= m.MaxMem || !guarded && uint64(ee+b3)|(m.MemSize.Load()-uint64(ee+b3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ee+b3))) = uint8(mi)
	iX = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	iY = iX + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = iY
	if 32767 <= uint64(iX) {
		goto d
	}
	b4 = iY
	gl = 134
c5:
	ef = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(ef+b4) >= m.MaxMem || !guarded && uint64(ef+b4)|(m.MemSize.Load()-uint64(ef+b4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ef+b4))) = uint8(gl)
	iZ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	b5 = iZ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = b5
	if 32767 <= uint64(iZ) {
		goto I
	}
	eg = *(*int64)(unsafe.Add(a, uint64(l0)))
	mj = 66
	if guarded && uint64(eg+b5) >= m.MaxMem || !guarded && uint64(eg+b5)|(m.MemSize.Load()-uint64(eg+b5+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eg+b5))) = uint8(mj)
	i0 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	b6 = i0 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = b6
	if 32767 <= uint64(i0) {
		goto J
	}
	eh = *(*int64)(unsafe.Add(a, uint64(l0)))
	mk = 128
	if guarded && uint64(eh+b6) >= m.MaxMem || !guarded && uint64(eh+b6)|(m.MemSize.Load()-uint64(eh+b6+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eh+b6))) = uint8(mk)
	i1 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	b7 = i1 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = b7
	if 32766 < uint64(i1) {
		goto K
	}
	ei = *(*int64)(unsafe.Add(a, uint64(l0)))
	ml = 16
	if guarded && uint64(ei+b7) >= m.MaxMem || !guarded && uint64(ei+b7)|(m.MemSize.Load()-uint64(ei+b7+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ei+b7))) = uint8(ml)
	i2 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	b8 = i2 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = b8
	if 32767 <= uint64(i2) {
		i4 = l0
		bu = b
		gm = j
		goto L
	}
	ej = *(*int64)(unsafe.Add(a, uint64(l0)))
	mm = 131
	if guarded && uint64(ej+b8) >= m.MaxMem || !guarded && uint64(ej+b8)|(m.MemSize.Load()-uint64(ej+b8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ej+b8))) = uint8(mm)
	i3 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	b9 = i3 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = b9
	if 32766 < uint64(i3) {
		i5 = l0
		bv = b
		gn = j
		goto M
	}
	ek = *(*int64)(unsafe.Add(a, uint64(l0)))
	mn = 132
	if guarded && uint64(ek+b9) >= m.MaxMem || !guarded && uint64(ek+b9)|(m.MemSize.Load()-uint64(ek+b9+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ek+b9))) = uint8(mn)
	nC = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = nC + 1
	g = l0
	h = b
	n = j
	goto n
N:
	lN = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(lN)
	af = iC
	goto F
O:
	if 32767 < uint64(ae) {
		iC = ae
		goto N
	}
	dX = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(dX+ae) >= m.MaxMem || !guarded && uint64(dX+ae)|(m.MemSize.Load()-uint64(dX+ae+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dX+ae))) = uint8(f8)
	nq = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	iB = nq + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = iB
	af = iB
	goto F
bG:
	k4 = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114])))
	if uint32(k4) < uint32(e) {
		goto c6
	}
c7:
	if uint64(k) <= 32767 {
		goto c8
	}
	k6 = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(k6)
	bM = k
c9:
	if uint32(e) < 128 {
		ae = bM
		f8 = e
		goto O
	}
	if 32767 < uint64(bM) {
		iC = bM
		goto N
	}
	Q = bM
	eO = base.I64_extend_i32_u(e)
	fQ = e
da:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(Q) <= 32767 {
		goto db
	}
	k8 = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(k8)
	eP = Q
dc:
	h3 = int64(uint64(eO) >> 7)
	fR = base.I32_wrap_i64(h3)
	if base.B2i32(uint64(eO) < 16384) == 0 {
		Q = eP
		eO = h3
		fQ = fR
		goto da
	}
	ae = eP
	f8 = fR
	goto O
c6:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114]))) = e
	goto c7
c8:
	dv = *(*int64)(unsafe.Add(a, uint64(l0)))
	k5 = 32
	if guarded && uint64(dv+k) >= m.MaxMem || !guarded && uint64(dv+k)|(m.MemSize.Load()-uint64(dv+k+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dv+k))) = uint8(k5)
	m9 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	h1 = m9 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = h1
	bM = h1
	goto c9
db:
	dw = *(*int64)(unsafe.Add(a, uint64(l0)))
	k7 = fQ | 128
	if guarded && uint64(dw+Q) >= m.MaxMem || !guarded && uint64(dw+Q)|(m.MemSize.Load()-uint64(dw+Q+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dw+Q))) = uint8(k7)
	na = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	h2 = na + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = h2
	eP = h2
	goto dc
bH:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114]))) = e
	goto bI
bJ:
	dx = *(*int64)(unsafe.Add(a, uint64(l0)))
	la = 32
	if guarded && uint64(dx+k) >= m.MaxMem || !guarded && uint64(dx+k)|(m.MemSize.Load()-uint64(dx+k+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dx+k))) = uint8(la)
	nb = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	h4 = nb + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = h4
	bN = h4
	goto bK
y:
	le = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(le)
	T = h8
	goto bQ
bL:
	S = bN
	fU = e
	goto bP
bN:
	dy = *(*int64)(unsafe.Add(a, uint64(l0)))
	lc = fS | 128
	if guarded && uint64(dy+R) >= m.MaxMem || !guarded && uint64(dy+R)|(m.MemSize.Load()-uint64(dy+R+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dy+R))) = uint8(lc)
	nc = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	h5 = nc + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = h5
	eR = h5
	goto bO
bR:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114]))) = f
	goto bS
bT:
	dA = *(*int64)(unsafe.Add(a, uint64(l0)))
	lg = 32
	if guarded && uint64(dA+T) >= m.MaxMem || !guarded && uint64(dA+T)|(m.MemSize.Load()-uint64(dA+T+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dA+T))) = uint8(lg)
	ne = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	h9 = ne + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = h9
	bO = h9
	goto bU
r:
	ll = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(ll)
	W = eU
	goto bX
bV:
	if 32767 < uint64(bO) {
		eU = bO
		goto r
	}
	U = bO
	eS = base.I64_extend_i32_u(f)
	fV = f
dd:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(U) <= 32767 {
		goto de
	}
	lj = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(lj)
	eT = U
df:
	ib = int64(uint64(eS) >> 7)
	fW = base.I32_wrap_i64(ib)
	if base.B2i32(uint64(eS) < 16384) == 0 {
		U = eT
		eS = ib
		fV = fW
		goto dd
	}
	V = eT
	fX = fW
	goto bW
de:
	dB = *(*int64)(unsafe.Add(a, uint64(l0)))
	li = fV | 128
	if guarded && uint64(dB+U) >= m.MaxMem || !guarded && uint64(dB+U)|(m.MemSize.Load()-uint64(dB+U+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dB+U))) = uint8(li)
	nf = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ia = nf + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ia
	eT = ia
	goto df
bY:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114]))) = e
	goto bZ
b0:
	dE = *(*int64)(unsafe.Add(a, uint64(l0)))
	ln = 32
	if guarded && uint64(dE+W) >= m.MaxMem || !guarded && uint64(dE+W)|(m.MemSize.Load()-uint64(dE+W+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dE+W))) = uint8(ln)
	nh = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ie = nh + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ie
	bP = ie
	goto b1
z:
	lr = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(lr)
	Z = ij
	goto b4
b2:
	if 32767 < uint64(bP) {
		ij = bP
		goto z
	}
	X = bP
	eV = base.I64_extend_i32_u(e)
	fY = e
dg:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(X) <= 32767 {
		goto dh
	}
	lq = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(lq)
	eW = X
di:
	ih = int64(uint64(eV) >> 7)
	fZ = base.I32_wrap_i64(ih)
	if base.B2i32(uint64(eV) < 16384) == 0 {
		X = eW
		eV = ih
		fY = fZ
		goto dg
	}
	Y = eW
	f0 = fZ
	goto b3
dh:
	dF = *(*int64)(unsafe.Add(a, uint64(l0)))
	lp = fY | 128
	if guarded && uint64(dF+X) >= m.MaxMem || !guarded && uint64(dF+X)|(m.MemSize.Load()-uint64(dF+X+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dF+X))) = uint8(lp)
	ni = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ig = ni + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ig
	eW = ig
	goto di
b5:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114]))) = d
	goto b6
b7:
	dH = *(*int64)(unsafe.Add(a, uint64(l0)))
	lt = 32
	if guarded && uint64(dH+Z) >= m.MaxMem || !guarded && uint64(dH+Z)|(m.MemSize.Load()-uint64(dH+Z+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dH+Z))) = uint8(lt)
	nk = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ik = nk + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ik
	bQ = ik
	goto b8
c:
	lM = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(lM)
	g = l0
	h = b
	n = j
	goto n
b:
	lL = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(lL)
	goto c
A:
	cb = ca - 12
	if uint64(ac) <= 32767 {
		goto dj
	}
	lB = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(lB)
	ad = ac
dk:
	f4 = 0
	if eq&base.B2i32(cb&64 == f4) == f4 {
		goto dl
	}
	bn = ad
	f6 = cb
dm:
	if 32768 <= uint64(bn) {
		goto b
	}
	dO = *(*int64)(unsafe.Add(a, uint64(l0)))
	lD = f6 & 127
	if guarded && uint64(dO+bn) >= m.MaxMem || !guarded && uint64(dO+bn)|(m.MemSize.Load()-uint64(dO+bn+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dO+bn))) = uint8(lD)
	ir = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	is = ir + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = is
	if 32767 <= uint64(ir) {
		goto b
	}
	bT = is
	f7 = 136
	goto cc
o:
	lz = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(lz)
	if by != 0 {
		bo = bR
		goto cb
	}
	ac = bR
	goto A
b9:
	if 32767 < uint64(bQ) {
		bR = bQ
		goto o
	}
	aa = bQ
	eX = base.I64_extend_i32_u(d)
	f1 = d
dn:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(aa) <= 32767 {
		goto do
	}
	lw = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(lw)
	eY = aa
dp:
	im = int64(uint64(eX) >> 7)
	f2 = base.I32_wrap_i64(im)
	if base.B2i32(uint64(eX) < 16384) == 0 {
		aa = eY
		eX = im
		f1 = f2
		goto dn
	}
	ab = eY
	f3 = f2
	goto ca
do:
	dI = *(*int64)(unsafe.Add(a, uint64(l0)))
	lv = f1 | 128
	if guarded && uint64(dI+aa) >= m.MaxMem || !guarded && uint64(dI+aa)|(m.MemSize.Load()-uint64(dI+aa+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dI+aa))) = uint8(lv)
	nl = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	il = nl + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = il
	eY = il
	goto dp
dj:
	dM = *(*int64)(unsafe.Add(a, uint64(l0)))
	lA = 66
	if guarded && uint64(dM+ac) >= m.MaxMem || !guarded && uint64(dM+ac)|(m.MemSize.Load()-uint64(dM+ac+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dM+ac))) = uint8(lA)
	nn = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ip = nn + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ip
	ad = ip
	goto dk
dl:
	if 32768 <= uint64(ad) {
		goto b
	}
	dN = *(*int64)(unsafe.Add(a, uint64(l0)))
	f5 = 128
	lC = cb | f5
	if guarded && uint64(dN+ad) >= m.MaxMem || !guarded && uint64(dN+ad)|(m.MemSize.Load()-uint64(dN+ad+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dN+ad))) = uint8(lC)
	no = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	iq = no + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = iq
	bn = iq
	f6 = int32(uint32(cb&f5) >> 7)
	goto dm
cH:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114]))) = d
	goto cI
cJ:
	dY = *(*int64)(unsafe.Add(a, uint64(l0)))
	lP = 32
	if guarded && uint64(dY+af) >= m.MaxMem || !guarded && uint64(dY+af)|(m.MemSize.Load()-uint64(dY+af+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dY+af))) = uint8(lP)
	nr = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	iD = nr + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = iD
	bZ = iD
	goto cK
s:
	lU = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(lU)
	ai = e2
	goto cQ
cL:
	ah = bZ
	gb = d
	goto cP
cN:
	dZ = *(*int64)(unsafe.Add(a, uint64(l0)))
	lR = f9 | 128
	if guarded && uint64(dZ+ag) >= m.MaxMem || !guarded && uint64(dZ+ag)|(m.MemSize.Load()-uint64(dZ+ag+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dZ+ag))) = uint8(lR)
	ns = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	iE = ns + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = iE
	e1 = iE
	goto cO
cR:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114]))) = f
	goto cS
cT:
	d2 = *(*int64)(unsafe.Add(a, uint64(l0)))
	lW = 32
	if guarded && uint64(d2+ai) >= m.MaxMem || !guarded && uint64(d2+ai)|(m.MemSize.Load()-uint64(d2+ai+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d2+ai))) = uint8(lW)
	nu = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	iI = nu + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = iI
	b0 = iI
	goto cU
G:
	l4 = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(l4)
	al = iM
	goto cX
cV:
	if 32767 < uint64(b0) {
		iM = b0
		goto G
	}
	aj = b0
	e3 = base.I64_extend_i32_u(f)
	gc = f
dq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(aj) <= 32767 {
		goto dr
	}
	lZ = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(lZ)
	e4 = aj
ds:
	iK = int64(uint64(e3) >> 7)
	gd = base.I32_wrap_i64(iK)
	if base.B2i32(uint64(e3) < 16384) == 0 {
		aj = e4
		e3 = iK
		gc = gd
		goto dq
	}
	ak = e4
	ge = gd
	goto cW
dr:
	d3 = *(*int64)(unsafe.Add(a, uint64(l0)))
	lY = gc | 128
	if guarded && uint64(d3+aj) >= m.MaxMem || !guarded && uint64(d3+aj)|(m.MemSize.Load()-uint64(d3+aj+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d3+aj))) = uint8(lY)
	nv = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	iJ = nv + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = iJ
	e4 = iJ
	goto ds
cY:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114]))) = d
	goto cZ
c0:
	d5 = *(*int64)(unsafe.Add(a, uint64(l0)))
	l6 = 32
	if guarded && uint64(d5+al) >= m.MaxMem || !guarded && uint64(d5+al)|(m.MemSize.Load()-uint64(d5+al+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d5+al))) = uint8(l6)
	nx = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	iN = nx + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = iN
	b1 = iN
	goto c1
M:
	mt = 0
	if guarded && uint64(bv) >= m.MaxMem || !guarded && uint64(bv)|(m.MemSize.Load()-uint64(bv+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bv))) = uint8(mt)
	g = i5
	h = bv
	n = gn
	goto n
L:
	ms = 0
	if guarded && uint64(bu) >= m.MaxMem || !guarded && uint64(bu)|(m.MemSize.Load()-uint64(bu+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bu))) = uint8(ms)
	i5 = i4
	bv = bu
	gn = gm
	goto M
K:
	mr = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(mr)
	i4 = l0
	bu = b
	gm = j
	goto L
J:
	mq = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(mq)
	goto K
I:
	mp = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(mp)
	goto J
d:
	mo = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(mo)
	goto I
H:
	cc = ca - 12
	if uint64(ao) <= 32767 {
		goto dt
	}
	me = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(me)
	ap = ao
du:
	gi = 0
	if eq&base.B2i32(cc&64 == gi) == gi {
		goto dv
	}
	bs = ap
	gk = cc
dw:
	if 32768 <= uint64(bs) {
		goto d
	}
	ec = *(*int64)(unsafe.Add(a, uint64(l0)))
	mg = gk & 127
	if guarded && uint64(ec+bs) >= m.MaxMem || !guarded && uint64(ec+bs)|(m.MemSize.Load()-uint64(ec+bs+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ec+bs))) = uint8(mg)
	iU = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	iV = iU + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = iV
	if 32767 <= uint64(iU) {
		goto d
	}
	b4 = iV
	gl = 136
	goto c5
p:
	mc = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(mc)
	if by != 0 {
		bt = b2
		goto c4
	}
	ao = b2
	goto H
c2:
	if 32767 < uint64(b1) {
		b2 = b1
		goto p
	}
	am = b1
	e5 = base.I64_extend_i32_u(d)
	gf = d
dx:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(am) <= 32767 {
		goto dy
	}
	l9 = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(l9)
	e6 = am
dz:
	iP = int64(uint64(e5) >> 7)
	gg = base.I32_wrap_i64(iP)
	if base.B2i32(uint64(e5) < 16384) == 0 {
		am = e6
		e5 = iP
		gf = gg
		goto dx
	}
	an = e6
	gh = gg
	goto c3
dy:
	d6 = *(*int64)(unsafe.Add(a, uint64(l0)))
	l8 = gf | 128
	if guarded && uint64(d6+am) >= m.MaxMem || !guarded && uint64(d6+am)|(m.MemSize.Load()-uint64(d6+am+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d6+am))) = uint8(l8)
	ny = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	iO = ny + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = iO
	e6 = iO
	goto dz
dt:
	ea = *(*int64)(unsafe.Add(a, uint64(l0)))
	md = 66
	if guarded && uint64(ea+ao) >= m.MaxMem || !guarded && uint64(ea+ao)|(m.MemSize.Load()-uint64(ea+ao+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ea+ao))) = uint8(md)
	nA = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	iS = nA + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = iS
	ap = iS
	goto du
dv:
	if 32768 <= uint64(ap) {
		goto d
	}
	eb = *(*int64)(unsafe.Add(a, uint64(l0)))
	gj = 128
	mf = cc | gj
	if guarded && uint64(eb+ap) >= m.MaxMem || !guarded && uint64(eb+ap)|(m.MemSize.Load()-uint64(eb+ap+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eb+ap))) = uint8(mf)
	nB = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	iT = nB + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = iT
	bs = iT
	gk = int32(uint32(cc&gj) >> 7)
	goto dw
cd:
	*(*int32)(unsafe.Add(a, uint64(g)+uint64(_consts[114]))) = n
	goto ce
cf:
	el = *(*int64)(unsafe.Add(a, uint64(g)))
	mv = 33
	if guarded && uint64(el+bw) >= m.MaxMem || !guarded && uint64(el+bw)|(m.MemSize.Load()-uint64(el+bw+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(el+bw))) = uint8(mv)
	nD = *(*int64)(unsafe.Add(a, uint64(g)+8))
	i6 = nD + 1
	*(*int64)(unsafe.Add(a, uint64(g)+8)) = i6
	em = i6
	goto cg
B:
	mz = 0
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(mz)
	m.StepsLeft = c
	return
ch:
	if 32767 < uint64(em) {
		goto B
	}
	e8 = base.I64_extend_i32_u(n)
	aq = em
	gp = n
dA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(aq) <= 32767 {
		goto dB
	}
	my = 0
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(my)
	e9 = aq
dC:
	i8 = int64(uint64(e8) >> 7)
	gq = base.I32_wrap_i64(i8)
	if base.B2i32(uint64(e8) < 16384) == 0 {
		e8 = i8
		aq = e9
		gp = gq
		goto dA
	}
	bx = e9
	gr = gq
	goto ci
dB:
	en = *(*int64)(unsafe.Add(a, uint64(g)))
	mx = gp | 128
	if guarded && uint64(en+aq) >= m.MaxMem || !guarded && uint64(en+aq)|(m.MemSize.Load()-uint64(en+aq+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(en+aq))) = uint8(mx)
	nE = *(*int64)(unsafe.Add(a, uint64(g)+8))
	i7 = nE + 1
	*(*int64)(unsafe.Add(a, uint64(g)+8)) = i7
	e9 = i7
	goto dC
}
func Fn17880(m *base.Module, l0 int64, l1 int32, l2 int32) {
	c := m.StepsLeft
	a := m.M
	var eo, i, d, S, e2, ic, e3, id, ie, ig, ih, ii, ij, ik, bX, il int32
	var im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, bY, iy, iz, iA int32
	var iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, r, ep, iO int32
	var iP, e4, eq, T, U, iQ, iR, iS, e5, iT, iU, e6, e7, bZ, iV, iW int32
	var er, iX, iY, e8, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja int32
	var es, jb, jc, b0, jd, je, jf, jg, jh, e9, ji, jj, fa, fb, jk, jl int32
	var jm, jn, jo, fc, jp, jq, fd, fe, jr, ff, js, jt, ju, jv, jw, jx int32
	var jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN int32
	var jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3 int32
	var j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj int32
	var kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz int32
	var kA, et, kB, kC, b1, kD, kE, kF, kG, kH, kI, kJ, kK, fg, kL, kM int32
	var br, k, kN, kO, fh, fi, fj, b2, fk, kP, fl, kQ, kR, kS, kT, kU int32
	var fm, kV, kW, kX, fn, kY, kZ, k0, k1, fo, k2, k3, k4, k5, k6, k7 int32
	var k8, k9, la, lb, lc, ld, le, lf, lg, lh, eu, li, lj, b3, fp, fq int32
	var fr, lk, ll, lm, ln, fs, lo, ft, lp, lq, lr, fu, fv, ls, lt, lu int32
	var V, b4, fw, W, b5, fx, X, b6, fy, Y, b7, b8, fz, Z, b9, fA int64
	var aa, ca, lv, fB, ev, s, cb, fC, ab, fD, cc, fE, ac, cd, fF, ad int64
	var ce, lw, fG, ew, t, cf, fH, ae, cg, fI, af, ex, ch, fJ, ag, ci int64
	var fK, ah, cj, lx, fL, ey, ai, ck, fM, bs, cl, fN, bt, cm, fO, bu int64
	var cn, fP, bv, co, ly, fQ, aj, cp, fR, ak, cq, fS, al, cr, fT, am int64
	var cs, ct, fU, an, cu, fV, ao, cv, lz, fW, ez, fX, b, lA, u, eA int64
	var fY, eB, bw, cw, lB, fZ, bx, v, eC, cx, lC, f0, eD, f1, w, cy int64
	var f2, ap, eE, cz, f3, aq, cA, f4, ar, f5, cB, f6, as, cC, f7, at int64
	var f8, cD, f9, au, cE, ga, av, gb, cF, gc, aw, by, cG, gd, ax, cH int64
	var ge, ay, cI, gf, az, cJ, lD, gg, gh, gi, gj, gk, n, cK, cL, lE int64
	var gl, l, eF, cM, gm, aA, cN, lF, gn, gp, x, cO, lG, gq, bz, y int64
	var eG, cP, lH, gr, eH, gs, z, cQ, gt, aB, cR, lI, gu, eI, A, cS int64
	var lJ, gv, bA, B, eJ, cT, lK, gw, eK, gx, C, cU, lL, gy, gz, e int64
	var cV, gA, aC, cW, lM, gB, gC, D, cX, gD, aD, cY, gE, aE, cZ, lN int64
	var gF, eL, E, c0, gG, aF, c1, lO, gH, gI, aG, c2, gJ, bB, c3, gK int64
	var bC, c4, gL, bD, c5, gM, bE, c6, lP, gN, c7, gO, aH, c8, lQ, gP int64
	var gQ, F, c9, gR, aI, da, gS, aJ, db, lR, gT, eM, G, dc, gU, aK int64
	var dd, gV, aL, eN, de, gW, aM, df, gX, aN, dg, lS, gY, eO, H, dh int64
	var gZ, aO, di, g0, aP, eP, dj, g1, aQ, dk, g2, aR, dl, lT, g3, eQ int64
	var I, dm, g4, aS, dn, lU, g5, g6, J, do, g7, aT, dp, g8, aU, dq int64
	var lV, g9, eR, K, dr, ha, aV, ds, lW, hb, hc, L, dt, hd, aW, du int64
	var he, aX, eS, dv, hf, aY, dw, hg, aZ, dx, lX, hh, eT, hi, o, dy int64
	var dz, lY, hj, p, eU, dA, lZ, hk, l3, a0, dB, hl, bF, dC, hm, bG int64
	var dD, l4, hn, g, N, dE, l5, j, a1, dF, ho, a2, dG, hp, a3, dH int64
	var l6, hq, eV, O, dI, hr, a4, dJ, hs, a5, eW, dK, ht, a6, hu, dL int64
	var hv, a7, dM, l7, hw, hx, P, dN, hy, a8, dO, l8, hz, hA, Q, dP int64
	var hB, a9, dQ, hC, ba, dR, l9, hD, eX, R, dS, hE, bb, dT, hF, bc int64
	var dU, ma, hG, eY, bd, dV, hH, bH, dW, hI, bI, dX, hJ, bJ, dY, hK int64
	var bK, dZ, mb, be, d0, hL, bf, d1, mc, hM, hN, f, d2, hO, bL, bM int64
	var bg, d3, hP, bN, bh, d4, hQ, bO, bi, d5, hR, bP, bj, d6, hS, hT int64
	var bQ, d7, md, hU, hV, q, d8, d9, me, hW, bR, eZ, bS, ea, hX, bT int64
	var eb, mf, hY, bk, ec, mg, bl, ed, hZ, bm, h0, ee, h1, bn, ef, h2 int64
	var bo, e0, eg, h3, bp, eh, h4, bq, ei, mh, h5, e1, h, ej, h6, h7 int64
	var ek, h8, h9, bU, el, ia, bV, em, ib, bW, en, mi int64
	eo = l2 & 1
	if eo != 0 {
		goto W
	}
	i = 111
X:
	d = i + 2
	S = i + 1
	e2 = 30
	if 0 <= l1<<(uint(e2)%32)>>(uint(e2)%32) {
		goto Y
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[113]))) >= 1<<48 {
		panic(oob{})
	}
	e3 = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114])))
	if eo != 0 {
		goto Z
	}
	if uint32(e3) < uint32(d) {
		goto aa
	}
ab:
	V = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if 32767 < uint64(V) {
		b7 = V
		goto e
	}
	b4 = *(*int64)(unsafe.Add(a, uint64(l0)))
	id = 32
	if guarded && uint64(b4+V) >= m.MaxMem || !guarded && uint64(b4+V)|(m.MemSize.Load()-uint64(b4+V+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b4+V))) = uint8(id)
	fw = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	W = fw + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = W
	if 32767 <= uint64(fw) {
		b7 = W
		goto e
	}
	b5 = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(b5+W) >= m.MaxMem || !guarded && uint64(b5+W)|(m.MemSize.Load()-uint64(b5+W+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b5+W))) = uint8(d)
	fx = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	X = fx + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = X
	if 32766 < uint64(fx) {
		b7 = X
		goto e
	}
	b6 = *(*int64)(unsafe.Add(a, uint64(l0)))
	ie = 65
	if guarded && uint64(b6+X) >= m.MaxMem || !guarded && uint64(b6+X)|(m.MemSize.Load()-uint64(b6+X+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b6+X))) = uint8(ie)
	fy = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	Y = fy + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = Y
	if uint64(fy) < 32767 {
		goto ac
	}
	b7 = Y
e:
	ig = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[116]))) = uint8(ig)
	ev = b7
p:
	ik = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[116]))) = uint8(ik)
	s = ev
ad:
	if l1&3 == 2 {
		goto ae
	}
	bX = d
af:
	il = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114])))
	if uint32(il) < uint32(bX) {
		goto ag
	}
ah:
	if uint64(s) <= 32767 {
		goto ai
	}
	fD = s
aj:
	in = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[116]))) = uint8(in)
	ew = fD
q:
	iq = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[116]))) = uint8(iq)
	t = ew
ak:
	ir = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114])))
	if uint32(ir) < 112 {
		goto al
	}
am:
	if 32767 < uint64(t) {
		ex = t
		goto r
	}
	cf = *(*int64)(unsafe.Add(a, uint64(l0)))
	is = 32
	if guarded && uint64(cf+t) >= m.MaxMem || !guarded && uint64(cf+t)|(m.MemSize.Load()-uint64(cf+t+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cf+t))) = uint8(is)
	fH = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ae = fH + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ae
	if 32767 <= uint64(fH) {
		ex = ae
		goto r
	}
	cg = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(cg+ae) >= m.MaxMem || !guarded && uint64(cg+ae)|(m.MemSize.Load()-uint64(cg+ae+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cg+ae))) = uint8(S)
	fI = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	af = fI + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = af
	if uint64(fI) < 32767 {
		goto an
	}
	ex = af
r:
	it = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[116]))) = uint8(it)
	ey = ex
s:
	ix = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[116]))) = uint8(ix)
	ai = ey
ao:
	if l1&3 != 2 {
		goto ap
	}
	bY = d
aq:
	iy = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114])))
	if uint32(iy) < uint32(bY) {
		goto ar
	}
as:
	if uint64(ai) <= 32767 {
		goto at
	}
au:
	iA = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[116]))) = uint8(iA)
t:
	iC = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[116]))) = uint8(iC)
	j = l0
a:
	kJ = 0
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(j)+uint64(_consts[116]))) = uint8(kJ)
	m.StepsLeft = c
	return
W:
	i = 13
	goto X
u:
	a1 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if 32767 < uint64(a1) {
		eV = a1
		goto f
	}
	dF = *(*int64)(unsafe.Add(a, uint64(l0)))
	kK = 32
	if guarded && uint64(dF+a1) >= m.MaxMem || !guarded && uint64(dF+a1)|(m.MemSize.Load()-uint64(dF+a1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dF+a1))) = uint8(kK)
	ho = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a2 = ho + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a2
	if 32767 <= uint64(ho) {
		eV = a2
		goto f
	}
	dG = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(dG+a2) >= m.MaxMem || !guarded && uint64(dG+a2)|(m.MemSize.Load()-uint64(dG+a2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dG+a2))) = uint8(d)
	hp = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a3 = hp + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a3
	if 32766 < uint64(hp) {
		eV = a3
		goto f
	}
	dH = *(*int64)(unsafe.Add(a, uint64(l0)))
	if l2&1 != 0 {
		goto av
	}
	fg = -66
aw:
	if guarded && uint64(dH+a3) >= m.MaxMem || !guarded && uint64(dH+a3)|(m.MemSize.Load()-uint64(dH+a3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dH+a3))) = uint8(fg)
	l6 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hq = l6 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hq
	O = hq
ax:
	kM = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114])))
	if uint32(kM) < uint32(i) {
		goto ay
	}
az:
	if eo != 0 {
		goto aA
	}
	br = -109
aB:
	k = i + 3
	if 32767 < uint64(O) {
		eW = O
		goto v
	}
	dI = *(*int64)(unsafe.Add(a, uint64(l0)))
	kN = 32
	if guarded && uint64(dI+O) >= m.MaxMem || !guarded && uint64(dI+O)|(m.MemSize.Load()-uint64(dI+O+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dI+O))) = uint8(kN)
	hr = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a4 = hr + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a4
	if 32767 <= uint64(hr) {
		eW = a4
		goto v
	}
	dJ = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(dJ+a4) >= m.MaxMem || !guarded && uint64(dJ+a4)|(m.MemSize.Load()-uint64(dJ+a4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dJ+a4))) = uint8(i)
	hs = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a5 = hs + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a5
	if uint64(hs) < 32767 {
		goto aC
	}
	eW = a5
v:
	kO = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[116]))) = uint8(kO)
	hu = eW
aD:
	if l2&1 != 0 {
		goto aE
	}
	fj = -68
aF:
	hx = hu
	fk = fj
aG:
	kP = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[116]))) = uint8(kP)
	P = hx
	fl = fk
aH:
	kQ = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114])))
	if uint32(kQ) < uint32(k) {
		goto aI
	}
aJ:
	if 32768 <= uint64(P) {
		hA = P
		goto w
	}
	dN = *(*int64)(unsafe.Add(a, uint64(l0)))
	kR = 33
	if guarded && uint64(dN+P) >= m.MaxMem || !guarded && uint64(dN+P)|(m.MemSize.Load()-uint64(dN+P+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dN+P))) = uint8(kR)
	hy = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a8 = hy + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a8
	if 32766 < uint64(hy) {
		hA = a8
		goto w
	}
	dO = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(dO+a8) >= m.MaxMem || !guarded && uint64(dO+a8)|(m.MemSize.Load()-uint64(dO+a8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dO+a8))) = uint8(k)
	l8 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hz = l8 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hz
	Q = hz
aK:
	kT = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114])))
	if uint32(kT) < uint32(i) {
		goto aL
	}
aM:
	if 32767 < uint64(Q) {
		eX = Q
		goto g
	}
	dP = *(*int64)(unsafe.Add(a, uint64(l0)))
	kU = 32
	if guarded && uint64(dP+Q) >= m.MaxMem || !guarded && uint64(dP+Q)|(m.MemSize.Load()-uint64(dP+Q+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dP+Q))) = uint8(kU)
	hB = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a9 = hB + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a9
	if 32767 <= uint64(hB) {
		eX = a9
		goto g
	}
	dQ = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(dQ+a9) >= m.MaxMem || !guarded && uint64(dQ+a9)|(m.MemSize.Load()-uint64(dQ+a9+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dQ+a9))) = uint8(i)
	hC = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ba = hC + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ba
	if 32766 < uint64(hC) {
		eX = ba
		goto g
	}
	dR = *(*int64)(unsafe.Add(a, uint64(l0)))
	if l2&1 != 0 {
		goto aN
	}
	fm = -66
aO:
	if guarded && uint64(dR+ba) >= m.MaxMem || !guarded && uint64(dR+ba)|(m.MemSize.Load()-uint64(dR+ba+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dR+ba))) = uint8(fm)
	l9 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hD = l9 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hD
	R = hD
aP:
	kW = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114])))
	if uint32(kW) < uint32(d) {
		goto aQ
	}
aR:
	if 32767 < uint64(R) {
		eY = R
		goto h
	}
	dS = *(*int64)(unsafe.Add(a, uint64(l0)))
	kX = 32
	if guarded && uint64(dS+R) >= m.MaxMem || !guarded && uint64(dS+R)|(m.MemSize.Load()-uint64(dS+R+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dS+R))) = uint8(kX)
	hE = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bb = hE + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bb
	if 32767 <= uint64(hE) {
		eY = bb
		goto h
	}
	dT = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(dT+bb) >= m.MaxMem || !guarded && uint64(dT+bb)|(m.MemSize.Load()-uint64(dT+bb+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dT+bb))) = uint8(d)
	hF = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bc = hF + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bc
	if 32766 < uint64(hF) {
		eY = bc
		goto h
	}
	dU = *(*int64)(unsafe.Add(a, uint64(l0)))
	if l2&1 != 0 {
		goto aS
	}
	fn = -66
aT:
	if guarded && uint64(dU+bc) >= m.MaxMem || !guarded && uint64(dU+bc)|(m.MemSize.Load()-uint64(dU+bc+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dU+bc))) = uint8(fn)
	ma = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hG = ma + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hG
	bd = hG
aU:
	kZ = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114])))
	if uint32(kZ) < uint32(k) {
		goto aV
	}
aW:
	if 32767 < uint64(bd) {
		goto x
	}
	dV = *(*int64)(unsafe.Add(a, uint64(l0)))
	k0 = 32
	if guarded && uint64(dV+bd) >= m.MaxMem || !guarded && uint64(dV+bd)|(m.MemSize.Load()-uint64(dV+bd+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dV+bd))) = uint8(k0)
	hH = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bH = hH + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bH
	if 32767 <= uint64(hH) {
		goto x
	}
	dW = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(dW+bH) >= m.MaxMem || !guarded && uint64(dW+bH)|(m.MemSize.Load()-uint64(dW+bH+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dW+bH))) = uint8(k)
	hI = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bI = hI + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bI
	if uint64(hI) < 32767 {
		goto aX
	}
x:
	k1 = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[116]))) = uint8(k1)
y:
	k2 = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[116]))) = uint8(k2)
aY:
	k3 = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114])))
	if uint32(k3) < uint32(S) {
		goto aZ
	}
a0:
	be = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if 32767 < uint64(be) {
		hN = be
		goto z
	}
	d0 = *(*int64)(unsafe.Add(a, uint64(l0)))
	k4 = 32
	if guarded && uint64(d0+be) >= m.MaxMem || !guarded && uint64(d0+be)|(m.MemSize.Load()-uint64(d0+be+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d0+be))) = uint8(k4)
	hL = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bf = hL + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bf
	if 32766 < uint64(hL) {
		hN = bf
		goto z
	}
	d1 = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(d1+bf) >= m.MaxMem || !guarded && uint64(d1+bf)|(m.MemSize.Load()-uint64(d1+bf+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d1+bf))) = uint8(S)
	mc = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hM = mc + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hM
	f = hM
a1:
	if base.B2i32(l1&3 == 1)&1 != 0 {
		goto a2
	}
	bk = f
a3:
	if 32767 < uint64(bk) {
		goto b
	}
	ec = *(*int64)(unsafe.Add(a, uint64(l0)))
	if l2&1 != 0 {
		goto a4
	}
	fr = -66
a5:
	if guarded && uint64(ec+bk) >= m.MaxMem || !guarded && uint64(ec+bk)|(m.MemSize.Load()-uint64(ec+bk+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ec+bk))) = uint8(fr)
	mg = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = mg + 1
a6:
	ll = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114])))
	if uint32(ll) < uint32(k) {
		goto a7
	}
a8:
	bl = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if uint64(bl) <= 32767 {
		goto a9
	}
	h0 = bl
ba:
	ln = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[116]))) = uint8(ln)
	e0 = h0
A:
	lo = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[116]))) = uint8(lo)
	e1 = e0
B:
	lp = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[116]))) = uint8(lp)
	h = e1
bb:
	if l2&1 != 0 {
		goto bc
	}
	if 32767 < uint64(h) {
		goto c
	}
	ek = *(*int64)(unsafe.Add(a, uint64(l0)))
	lr = 65
	if guarded && uint64(ek+h) >= m.MaxMem || !guarded && uint64(ek+h)|(m.MemSize.Load()-uint64(ek+h+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ek+h))) = uint8(lr)
	h8 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	h9 = h8 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = h9
	if 32767 <= uint64(h8) {
		goto c
	}
	bU = h9
	fu = 116
	fv = 69
bd:
	el = *(*int64)(unsafe.Add(a, uint64(l0)))
	ls = 1
	if guarded && uint64(el+bU) >= m.MaxMem || !guarded && uint64(el+bU)|(m.MemSize.Load()-uint64(el+bU+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(el+bU))) = uint8(ls)
	ia = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bV = ia + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bV
	if 32767 <= uint64(ia) {
		goto i
	}
	em = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(em+bV) >= m.MaxMem || !guarded && uint64(em+bV)|(m.MemSize.Load()-uint64(em+bV+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(em+bV))) = uint8(fu)
	ib = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bW = ib + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bW
	if 32766 < uint64(ib) {
		goto i
	}
	en = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(en+bW) >= m.MaxMem || !guarded && uint64(en+bW)|(m.MemSize.Load()-uint64(en+bW+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(en+bW))) = uint8(fv)
	mi = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = mi + 1
	m.StepsLeft = c
	return
j:
	if 32767 < uint64(N) {
		j = g
		goto a
	}
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	dE = *(*int64)(unsafe.Add(a, uint64(g)))
	kI = 114
	if guarded && uint64(dE+N) >= m.MaxMem || !guarded && uint64(dE+N)|(m.MemSize.Load()-uint64(dE+N+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dE+N))) = uint8(kI)
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+16)) >= 1<<48 {
		panic(oob{})
	}
	l5 = *(*int64)(unsafe.Add(a, uint64(g)+8))
	*(*int64)(unsafe.Add(a, uint64(g)+8)) = l5 + 1
	m.StepsLeft = c
	return
Z:
	if uint32(e3) < uint32(d) {
		goto be
	}
bf:
	aj = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if 32767 < uint64(aj) {
		cs = aj
		goto k
	}
	cp = *(*int64)(unsafe.Add(a, uint64(l0)))
	iF = 32
	if guarded && uint64(cp+aj) >= m.MaxMem || !guarded && uint64(cp+aj)|(m.MemSize.Load()-uint64(cp+aj+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cp+aj))) = uint8(iF)
	fR = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ak = fR + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ak
	if 32767 <= uint64(fR) {
		cs = ak
		goto k
	}
	cq = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(cq+ak) >= m.MaxMem || !guarded && uint64(cq+ak)|(m.MemSize.Load()-uint64(cq+ak+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cq+ak))) = uint8(d)
	fS = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	al = fS + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = al
	if 32766 < uint64(fS) {
		cs = al
		goto k
	}
	cr = *(*int64)(unsafe.Add(a, uint64(l0)))
	iG = 66
	if guarded && uint64(cr+al) >= m.MaxMem || !guarded && uint64(cr+al)|(m.MemSize.Load()-uint64(cr+al+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cr+al))) = uint8(iG)
	fT = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	am = fT + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = am
	if uint64(fT) < 32767 {
		goto bg
	}
	cs = am
k:
	iH = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[116]))) = uint8(iH)
	ez = cs
C:
	iL = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[116]))) = uint8(iL)
	fX = ez
bh:
	if guarded {
		if uint64(l0) >= m.MaxMem {
			panic(oob{})
		}
	}
	lA = l0
	iN = l1
	eA = fX
	eB = 0
	ep = 13
	iP = S
	eq = 1
	b = lA
	iM = iN
	u = eA
	fY = eB
	r = ep
	iO = iP
	e4 = eq
bi:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bw = fY << 2
	if guarded && uint64(bw) >= m.MaxMem || !guarded && uint64(bw)|(m.MemSize.Load()-uint64(bw+int64(_consts[117]))) >= 1<<48 {
		panic(oob{})
	}
	T = *(*int32)(unsafe.Add(a, uint64(bw)+uint64(_consts[118])))
	U = *(*int32)(unsafe.Add(a, uint64(bw)+uint64(_consts[119])))
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[113]))) >= 1<<48 {
		panic(oob{})
	}
	iQ = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[114])))
	if uint32(iQ) < uint32(r) {
		goto bj
	}
bk:
	if uint64(u) <= 32767 {
		goto bl
	}
	iS = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(iS)
	bx = u
bm:
	if 128 <= uint32(r) {
		goto bn
	}
	w = bx
	e7 = r
bo:
	if 32768 <= uint64(w) {
		eE = w
		goto D
	}
	cy = *(*int64)(unsafe.Add(a, uint64(b)))
	if guarded && uint64(cy+w) >= m.MaxMem || !guarded && uint64(cy+w)|(m.MemSize.Load()-uint64(cy+w+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cy+w))) = uint8(e7)
	f2 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	ap = f2 + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = ap
	if uint64(f2) < 32767 {
		goto bp
	}
	eE = ap
D:
	bZ = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(bZ)
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(bZ)
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(bZ)
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(bZ)
	by = eE
d:
	i3 = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(i3)
	gh = by
bq:
	i8 = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(i8)
	gi = gh
br:
	i9 = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(i9)
	gj = gi
bs:
	ja = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(ja)
	gk = gj
bt:
	es = 0
	n = gk
	cK = 4503599627370496
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(n) < 32768 {
		goto bu
	}
	jc = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(jc)
	l = n
bv:
	eF = int64(uint64(cK) >> 7)
	b0 = base.I32_wrap_i64(eF)
	if 16383 < uint64(cK) {
		es = b0
		n = l
		cK = eF
		goto E
	}
	if b0&64 != 0 {
		es = b0
		n = l
		cK = eF
		goto E
	}
	if 32768 <= uint64(l) {
		gp = l
		goto F
	}
	cM = *(*int64)(unsafe.Add(a, uint64(b)))
	if guarded && uint64(cM+l) >= m.MaxMem || !guarded && uint64(cM+l)|(m.MemSize.Load()-uint64(cM+l+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cM+l))) = uint8(b0)
	gm = *(*int64)(unsafe.Add(a, uint64(b)+8))
	aA = gm + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = aA
	if 32766 < uint64(gm) {
		gp = aA
		goto F
	}
	cN = *(*int64)(unsafe.Add(a, uint64(b)))
	jd = 132
	if guarded && uint64(cN+aA) >= m.MaxMem || !guarded && uint64(cN+aA)|(m.MemSize.Load()-uint64(cN+aA+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cN+aA))) = uint8(jd)
	lF = *(*int64)(unsafe.Add(a, uint64(b)+8))
	gn = lF + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = gn
	x = gn
bw:
	jf = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[114])))
	if uint32(jf) < uint32(U) {
		goto bx
	}
by:
	if uint64(x) <= 32767 {
		goto bz
	}
	jh = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(jh)
	bz = x
bA:
	if 128 <= uint32(U) {
		goto bB
	}
	z = bz
	fb = U
bC:
	if 32768 <= uint64(z) {
		eI = z
		goto l
	}
	cQ = *(*int64)(unsafe.Add(a, uint64(b)))
	if guarded && uint64(cQ+z) >= m.MaxMem || !guarded && uint64(cQ+z)|(m.MemSize.Load()-uint64(cQ+z+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cQ+z))) = uint8(fb)
	gt = *(*int64)(unsafe.Add(a, uint64(b)+8))
	aB = gt + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = aB
	if 32766 < uint64(gt) {
		eI = aB
		goto l
	}
	cR = *(*int64)(unsafe.Add(a, uint64(b)))
	jk = 122
	if guarded && uint64(cR+aB) >= m.MaxMem || !guarded && uint64(cR+aB)|(m.MemSize.Load()-uint64(cR+aB+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cR+aB))) = uint8(jk)
	lI = *(*int64)(unsafe.Add(a, uint64(b)+8))
	gu = lI + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = gu
	A = gu
bD:
	jm = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[114])))
	if uint32(jm) < uint32(T) {
		goto bE
	}
bF:
	if uint64(A) <= 32767 {
		goto bG
	}
	jo = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(jo)
	bA = A
bH:
	if 128 <= uint32(T) {
		goto bI
	}
	C = bA
	fe = T
bJ:
	if 32767 < uint64(C) {
		gz = C
		goto G
	}
	cU = *(*int64)(unsafe.Add(a, uint64(b)))
	if guarded && uint64(cU+C) >= m.MaxMem || !guarded && uint64(cU+C)|(m.MemSize.Load()-uint64(cU+C+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cU+C))) = uint8(fe)
	lL = *(*int64)(unsafe.Add(a, uint64(b)+8))
	gy = lL + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = gy
	e = gy
bK:
	if e4&1 != 0 {
		eA = e
		eB = 1
		ep = iO
		eq = 0
		u = eA
		fY = eB
		r = ep
		e4 = eq
		goto bi
	}
	ff = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[114])))
	if iM&3 == 2 {
		goto bL
	}
	if uint32(ff) < 17 {
		goto bM
	}
bN:
	if 32767 < uint64(e) {
		gC = e
		goto H
	}
	cV = *(*int64)(unsafe.Add(a, uint64(b)))
	js = 32
	if guarded && uint64(cV+e) >= m.MaxMem || !guarded && uint64(cV+e)|(m.MemSize.Load()-uint64(cV+e+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cV+e))) = uint8(js)
	gA = *(*int64)(unsafe.Add(a, uint64(b)+8))
	aC = gA + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = aC
	if 32766 < uint64(gA) {
		gC = aC
		goto H
	}
	cW = *(*int64)(unsafe.Add(a, uint64(b)))
	jt = 17
	if guarded && uint64(cW+aC) >= m.MaxMem || !guarded && uint64(cW+aC)|(m.MemSize.Load()-uint64(cW+aC+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cW+aC))) = uint8(jt)
	lM = *(*int64)(unsafe.Add(a, uint64(b)+8))
	gB = lM + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = gB
	D = gB
bO:
	jv = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[114])))
	if uint32(jv) < 19 {
		goto bP
	}
bQ:
	if 32768 <= uint64(D) {
		goto bR
	}
	cX = *(*int64)(unsafe.Add(a, uint64(b)))
	jx = 32
	if guarded && uint64(cX+D) >= m.MaxMem || !guarded && uint64(cX+D)|(m.MemSize.Load()-uint64(cX+D+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cX+D))) = uint8(jx)
	gD = *(*int64)(unsafe.Add(a, uint64(b)+8))
	aD = gD + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = aD
	if 32767 <= uint64(gD) {
		eL = aD
		goto m
	}
	cY = *(*int64)(unsafe.Add(a, uint64(b)))
	jy = 19
	if guarded && uint64(cY+aD) >= m.MaxMem || !guarded && uint64(cY+aD)|(m.MemSize.Load()-uint64(cY+aD+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cY+aD))) = uint8(jy)
	gE = *(*int64)(unsafe.Add(a, uint64(b)+8))
	aE = gE + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = aE
	if 32766 < uint64(gE) {
		eL = aE
		goto m
	}
	cZ = *(*int64)(unsafe.Add(a, uint64(b)))
	jz = 136
	if guarded && uint64(cZ+aE) >= m.MaxMem || !guarded && uint64(cZ+aE)|(m.MemSize.Load()-uint64(cZ+aE+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cZ+aE))) = uint8(jz)
	lN = *(*int64)(unsafe.Add(a, uint64(b)+8))
	gF = lN + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = gF
	E = gF
bS:
	jB = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[114])))
	if uint32(jB) < 18 {
		goto bT
	}
bU:
	if 32767 < uint64(E) {
		gI = E
		goto I
	}
	c0 = *(*int64)(unsafe.Add(a, uint64(b)))
	jC = 32
	if guarded && uint64(c0+E) >= m.MaxMem || !guarded && uint64(c0+E)|(m.MemSize.Load()-uint64(c0+E+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c0+E))) = uint8(jC)
	gG = *(*int64)(unsafe.Add(a, uint64(b)+8))
	aF = gG + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = aF
	if 32766 < uint64(gG) {
		gI = aF
		goto I
	}
	c1 = *(*int64)(unsafe.Add(a, uint64(b)))
	jD = 18
	if guarded && uint64(c1+aF) >= m.MaxMem || !guarded && uint64(c1+aF)|(m.MemSize.Load()-uint64(c1+aF+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c1+aF))) = uint8(jD)
	lO = *(*int64)(unsafe.Add(a, uint64(b)+8))
	gH = lO + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = gH
	aG = gH
bV:
	jF = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[114])))
	if uint32(jF) < 20 {
		goto bW
	}
bX:
	if uint64(aG) <= 32767 {
		goto bY
	}
bZ:
	jH = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(jH)
J:
	jK = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(jK)
	j = b
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114]))) = d
	goto ab
b0:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114]))) = d
	goto u
Y:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[113]))) >= 1<<48 {
		panic(oob{})
	}
	ic = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114])))
	if uint32(ic) < uint32(d) {
		goto b0
	}
	goto u
ac:
	b8 = *(*int64)(unsafe.Add(a, uint64(l0)))
	ih = 1
	if guarded && uint64(b8+Y) >= m.MaxMem || !guarded && uint64(b8+Y)|(m.MemSize.Load()-uint64(b8+Y+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b8+Y))) = uint8(ih)
	fz = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	Z = fz + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = Z
	if 32766 < uint64(fz) {
		ev = Z
		goto p
	}
	b9 = *(*int64)(unsafe.Add(a, uint64(l0)))
	ii = 116
	if guarded && uint64(b9+Z) >= m.MaxMem || !guarded && uint64(b9+Z)|(m.MemSize.Load()-uint64(b9+Z+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b9+Z))) = uint8(ii)
	fA = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aa = fA + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aa
	if 32766 < uint64(fA) {
		ev = aa
		goto p
	}
	ca = *(*int64)(unsafe.Add(a, uint64(l0)))
	ij = 69
	if guarded && uint64(ca+aa) >= m.MaxMem || !guarded && uint64(ca+aa)|(m.MemSize.Load()-uint64(ca+aa+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ca+aa))) = uint8(ij)
	lv = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	fB = lv + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = fB
	s = fB
	goto ad
ae:
	bX = 111
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114]))) = bX
	goto ah
b1:
	cc = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(cc+ab) >= m.MaxMem || !guarded && uint64(cc+ab)|(m.MemSize.Load()-uint64(cc+ab+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cc+ab))) = uint8(bX)
	fE = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ac = fE + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ac
	if 32766 < uint64(fE) {
		ew = ac
		goto q
	}
	cd = *(*int64)(unsafe.Add(a, uint64(l0)))
	io = 190
	if guarded && uint64(cd+ac) >= m.MaxMem || !guarded && uint64(cd+ac)|(m.MemSize.Load()-uint64(cd+ac+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cd+ac))) = uint8(io)
	fF = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ad = fF + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ad
	if 32766 < uint64(fF) {
		ew = ad
		goto q
	}
	ce = *(*int64)(unsafe.Add(a, uint64(l0)))
	ip = 187
	if guarded && uint64(ce+ad) >= m.MaxMem || !guarded && uint64(ce+ad)|(m.MemSize.Load()-uint64(ce+ad+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ce+ad))) = uint8(ip)
	lw = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	fG = lw + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = fG
	t = fG
	goto ak
ai:
	cb = *(*int64)(unsafe.Add(a, uint64(l0)))
	im = 32
	if guarded && uint64(cb+s) >= m.MaxMem || !guarded && uint64(cb+s)|(m.MemSize.Load()-uint64(cb+s+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cb+s))) = uint8(im)
	fC = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ab = fC + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ab
	if uint64(fC) < 32767 {
		goto b1
	}
	fD = ab
	goto aj
al:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114]))) = S
	goto am
an:
	ch = *(*int64)(unsafe.Add(a, uint64(l0)))
	iu = 190
	if guarded && uint64(ch+af) >= m.MaxMem || !guarded && uint64(ch+af)|(m.MemSize.Load()-uint64(ch+af+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ch+af))) = uint8(iu)
	fJ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ag = fJ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ag
	if 32766 < uint64(fJ) {
		ey = ag
		goto s
	}
	ci = *(*int64)(unsafe.Add(a, uint64(l0)))
	iv = 187
	if guarded && uint64(ci+ag) >= m.MaxMem || !guarded && uint64(ci+ag)|(m.MemSize.Load()-uint64(ci+ag+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ci+ag))) = uint8(iv)
	fK = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ah = fK + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ah
	if 32766 < uint64(fK) {
		ey = ah
		goto s
	}
	cj = *(*int64)(unsafe.Add(a, uint64(l0)))
	iw = 162
	if guarded && uint64(cj+ah) >= m.MaxMem || !guarded && uint64(cj+ah)|(m.MemSize.Load()-uint64(cj+ah+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cj+ah))) = uint8(iw)
	lx = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	fL = lx + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = fL
	ai = fL
	goto ao
ap:
	bY = 111
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114]))) = bY
	goto as
b2:
	cn = *(*int64)(unsafe.Add(a, uint64(l0)))
	iD = 187
	if guarded && uint64(cn+bu) >= m.MaxMem || !guarded && uint64(cn+bu)|(m.MemSize.Load()-uint64(cn+bu+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cn+bu))) = uint8(iD)
	fP = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bv = fP + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bv
	if 32766 < uint64(fP) {
		j = l0
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint64(l0)))
	iE = 97
	if guarded && uint64(co+bv) >= m.MaxMem || !guarded && uint64(co+bv)|(m.MemSize.Load()-uint64(co+bv+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(co+bv))) = uint8(iE)
	ly = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	fQ = ly + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = fQ
	g = l0
	N = fQ
	goto j
b3:
	cl = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(cl+bs) >= m.MaxMem || !guarded && uint64(cl+bs)|(m.MemSize.Load()-uint64(cl+bs+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cl+bs))) = uint8(bY)
	fN = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bt = fN + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bt
	if 32766 < uint64(fN) {
		goto t
	}
	cm = *(*int64)(unsafe.Add(a, uint64(l0)))
	iB = 190
	if guarded && uint64(cm+bt) >= m.MaxMem || !guarded && uint64(cm+bt)|(m.MemSize.Load()-uint64(cm+bt+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cm+bt))) = uint8(iB)
	fO = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bu = fO + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bu
	if uint64(fO) < 32767 {
		goto b2
	}
	goto t
at:
	ck = *(*int64)(unsafe.Add(a, uint64(l0)))
	iz = 32
	if guarded && uint64(ck+ai) >= m.MaxMem || !guarded && uint64(ck+ai)|(m.MemSize.Load()-uint64(ck+ai+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ck+ai))) = uint8(iz)
	fM = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bs = fM + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bs
	if uint64(fM) < 32767 {
		goto b3
	}
	goto au
be:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114]))) = d
	goto bf
bg:
	ct = *(*int64)(unsafe.Add(a, uint64(l0)))
	iI = 1
	if guarded && uint64(ct+am) >= m.MaxMem || !guarded && uint64(ct+am)|(m.MemSize.Load()-uint64(ct+am+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ct+am))) = uint8(iI)
	fU = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	an = fU + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = an
	if 32766 < uint64(fU) {
		ez = an
		goto C
	}
	cu = *(*int64)(unsafe.Add(a, uint64(l0)))
	iJ = 134
	if guarded && uint64(cu+an) >= m.MaxMem || !guarded && uint64(cu+an)|(m.MemSize.Load()-uint64(cu+an+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cu+an))) = uint8(iJ)
	fV = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ao = fV + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ao
	if 32766 < uint64(fV) {
		ez = ao
		goto C
	}
	cv = *(*int64)(unsafe.Add(a, uint64(l0)))
	iK = 80
	if guarded && uint64(cv+ao) >= m.MaxMem || !guarded && uint64(cv+ao)|(m.MemSize.Load()-uint64(cv+ao+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cv+ao))) = uint8(iK)
	lz = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	fW = lz + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = fW
	fX = fW
	goto bh
bj:
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[114]))) = r
	goto bk
bl:
	cw = *(*int64)(unsafe.Add(a, uint64(b)))
	iR = 32
	if guarded && uint64(cw+u) >= m.MaxMem || !guarded && uint64(cw+u)|(m.MemSize.Load()-uint64(cw+u+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cw+u))) = uint8(iR)
	lB = *(*int64)(unsafe.Add(a, uint64(b)+8))
	fZ = lB + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = fZ
	bx = fZ
	goto bm
b4:
	cG = *(*int64)(unsafe.Add(a, uint64(b)))
	i4 = 255
	if guarded && uint64(cG+aw) >= m.MaxMem || !guarded && uint64(cG+aw)|(m.MemSize.Load()-uint64(cG+aw+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cG+aw))) = uint8(i4)
	gd = *(*int64)(unsafe.Add(a, uint64(b)+8))
	ax = gd + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = ax
	if 32766 < uint64(gd) {
		gh = ax
		goto bq
	}
	cH = *(*int64)(unsafe.Add(a, uint64(b)))
	i5 = 7
	if guarded && uint64(cH+ax) >= m.MaxMem || !guarded && uint64(cH+ax)|(m.MemSize.Load()-uint64(cH+ax+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cH+ax))) = uint8(i5)
	ge = *(*int64)(unsafe.Add(a, uint64(b)+8))
	ay = ge + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = ay
	if 32767 <= uint64(ge) {
		gi = ay
		goto br
	}
	cI = *(*int64)(unsafe.Add(a, uint64(b)))
	i6 = 131
	if guarded && uint64(cI+ay) >= m.MaxMem || !guarded && uint64(cI+ay)|(m.MemSize.Load()-uint64(cI+ay+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cI+ay))) = uint8(i6)
	gf = *(*int64)(unsafe.Add(a, uint64(b)+8))
	az = gf + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = az
	if 32766 < uint64(gf) {
		gj = az
		goto bs
	}
	cJ = *(*int64)(unsafe.Add(a, uint64(b)))
	i7 = 66
	if guarded && uint64(cJ+az) >= m.MaxMem || !guarded && uint64(cJ+az)|(m.MemSize.Load()-uint64(cJ+az+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cJ+az))) = uint8(i7)
	lD = *(*int64)(unsafe.Add(a, uint64(b)+8))
	gg = lD + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = gg
	gk = gg
	goto bt
bp:
	cz = *(*int64)(unsafe.Add(a, uint64(b)))
	iV = 66
	if guarded && uint64(cz+ap) >= m.MaxMem || !guarded && uint64(cz+ap)|(m.MemSize.Load()-uint64(cz+ap+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cz+ap))) = uint8(iV)
	f3 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	aq = f3 + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = aq
	if uint64(f3) < 32767 {
		goto b5
	}
	f5 = aq
b6:
	er = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(er)
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(er)
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(er)
	by = f5
	goto d
bn:
	if 32767 < uint64(bx) {
		eE = bx
		goto D
	}
	v = bx
	eC = base.I64_extend_i32_u(r)
	e5 = r
b7:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(v) <= 32767 {
		goto b8
	}
	iU = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(iU)
	eD = v
b9:
	f1 = int64(uint64(eC) >> 7)
	e6 = base.I32_wrap_i64(f1)
	if base.B2i32(uint64(eC) < 16384) == 0 {
		v = eD
		eC = f1
		e5 = e6
		goto b7
	}
	w = eD
	e7 = e6
	goto bo
b8:
	cx = *(*int64)(unsafe.Add(a, uint64(b)))
	iT = e5 | 128
	if guarded && uint64(cx+v) >= m.MaxMem || !guarded && uint64(cx+v)|(m.MemSize.Load()-uint64(cx+v+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cx+v))) = uint8(iT)
	lC = *(*int64)(unsafe.Add(a, uint64(b)+8))
	f0 = lC + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = f0
	eD = f0
	goto b9
ca:
	cB = *(*int64)(unsafe.Add(a, uint64(b)))
	iX = 255
	if guarded && uint64(cB+ar) >= m.MaxMem || !guarded && uint64(cB+ar)|(m.MemSize.Load()-uint64(cB+ar+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cB+ar))) = uint8(iX)
	f6 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	as = f6 + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = as
	if uint64(f6) <= 32766 {
		goto cb
	}
	f8 = as
cc:
	e8 = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(e8)
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(e8)
	by = f8
	goto d
b5:
	cA = *(*int64)(unsafe.Add(a, uint64(b)))
	iW = 255
	if guarded && uint64(cA+aq) >= m.MaxMem || !guarded && uint64(cA+aq)|(m.MemSize.Load()-uint64(cA+aq+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cA+aq))) = uint8(iW)
	f4 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	ar = f4 + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = ar
	if uint64(f4) < 32767 {
		goto ca
	}
	f5 = ar
	goto b6
cd:
	cD = *(*int64)(unsafe.Add(a, uint64(b)))
	iZ = 255
	if guarded && uint64(cD+at) >= m.MaxMem || !guarded && uint64(cD+at)|(m.MemSize.Load()-uint64(cD+at+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cD+at))) = uint8(iZ)
	f9 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	au = f9 + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = au
	if uint64(f9) <= 32766 {
		goto ce
	}
	gb = au
cf:
	i1 = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(i1)
	by = gb
	goto d
cb:
	cC = *(*int64)(unsafe.Add(a, uint64(b)))
	iY = 255
	if guarded && uint64(cC+as) >= m.MaxMem || !guarded && uint64(cC+as)|(m.MemSize.Load()-uint64(cC+as+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cC+as))) = uint8(iY)
	f7 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	at = f7 + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = at
	if uint64(f7) < 32767 {
		goto cd
	}
	f8 = at
	goto cc
cg:
	cF = *(*int64)(unsafe.Add(a, uint64(b)))
	i2 = 255
	if guarded && uint64(cF+av) >= m.MaxMem || !guarded && uint64(cF+av)|(m.MemSize.Load()-uint64(cF+av+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cF+av))) = uint8(i2)
	gc = *(*int64)(unsafe.Add(a, uint64(b)+8))
	aw = gc + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = aw
	if uint64(gc) < 32767 {
		goto b4
	}
	by = aw
	goto d
ce:
	cE = *(*int64)(unsafe.Add(a, uint64(b)))
	i0 = 255
	if guarded && uint64(cE+au) >= m.MaxMem || !guarded && uint64(cE+au)|(m.MemSize.Load()-uint64(cE+au+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cE+au))) = uint8(i0)
	ga = *(*int64)(unsafe.Add(a, uint64(b)+8))
	av = ga + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = av
	if uint64(ga) < 32767 {
		goto cg
	}
	gb = av
	goto cf
bu:
	cL = *(*int64)(unsafe.Add(a, uint64(b)))
	jb = es | 128
	if guarded && uint64(cL+n) >= m.MaxMem || !guarded && uint64(cL+n)|(m.MemSize.Load()-uint64(cL+n+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cL+n))) = uint8(jb)
	lE = *(*int64)(unsafe.Add(a, uint64(b)+8))
	gl = lE + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = gl
	l = gl
	goto bv
F:
	je = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(je)
	x = gp
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[114]))) = U
	goto by
bz:
	cO = *(*int64)(unsafe.Add(a, uint64(b)))
	jg = 34
	if guarded && uint64(cO+x) >= m.MaxMem || !guarded && uint64(cO+x)|(m.MemSize.Load()-uint64(cO+x+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cO+x))) = uint8(jg)
	lG = *(*int64)(unsafe.Add(a, uint64(b)+8))
	gq = lG + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = gq
	bz = gq
	goto bA
l:
	jl = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(jl)
	A = eI
	goto bD
bB:
	if 32767 < uint64(bz) {
		eI = bz
		goto l
	}
	y = bz
	eG = base.I64_extend_i32_u(U)
	e9 = U
ch:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(y) <= 32767 {
		goto ci
	}
	jj = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(jj)
	eH = y
cj:
	gs = int64(uint64(eG) >> 7)
	fa = base.I32_wrap_i64(gs)
	if base.B2i32(uint64(eG) < 16384) == 0 {
		y = eH
		eG = gs
		e9 = fa
		goto ch
	}
	z = eH
	fb = fa
	goto bC
ci:
	cP = *(*int64)(unsafe.Add(a, uint64(b)))
	ji = e9 | 128
	if guarded && uint64(cP+y) >= m.MaxMem || !guarded && uint64(cP+y)|(m.MemSize.Load()-uint64(cP+y+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cP+y))) = uint8(ji)
	lH = *(*int64)(unsafe.Add(a, uint64(b)+8))
	gr = lH + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = gr
	eH = gr
	goto cj
bE:
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[114]))) = T
	goto bF
bG:
	cS = *(*int64)(unsafe.Add(a, uint64(b)))
	jn = 33
	if guarded && uint64(cS+A) >= m.MaxMem || !guarded && uint64(cS+A)|(m.MemSize.Load()-uint64(cS+A+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cS+A))) = uint8(jn)
	lJ = *(*int64)(unsafe.Add(a, uint64(b)+8))
	gv = lJ + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = gv
	bA = gv
	goto bH
G:
	jr = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(jr)
	e = gz
	goto bK
bI:
	if 32767 < uint64(bA) {
		gz = bA
		goto G
	}
	B = bA
	eJ = base.I64_extend_i32_u(T)
	fc = T
ck:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(B) <= 32767 {
		goto cl
	}
	jq = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(jq)
	eK = B
cm:
	gx = int64(uint64(eJ) >> 7)
	fd = base.I32_wrap_i64(gx)
	if base.B2i32(uint64(eJ) < 16384) == 0 {
		B = eK
		eJ = gx
		fc = fd
		goto ck
	}
	C = eK
	fe = fd
	goto bJ
cl:
	cT = *(*int64)(unsafe.Add(a, uint64(b)))
	jp = fc | 128
	if guarded && uint64(cT+B) >= m.MaxMem || !guarded && uint64(cT+B)|(m.MemSize.Load()-uint64(cT+B+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cT+B))) = uint8(jp)
	lK = *(*int64)(unsafe.Add(a, uint64(b)+8))
	gw = lK + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = gw
	eK = gw
	goto cm
K:
	if 32767 < uint64(e) {
		gQ = e
		goto L
	}
	c7 = *(*int64)(unsafe.Add(a, uint64(b)))
	jN = 32
	if guarded && uint64(c7+e) >= m.MaxMem || !guarded && uint64(c7+e)|(m.MemSize.Load()-uint64(c7+e+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c7+e))) = uint8(jN)
	gO = *(*int64)(unsafe.Add(a, uint64(b)+8))
	aH = gO + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = aH
	if 32766 < uint64(gO) {
		gQ = aH
		goto L
	}
	c8 = *(*int64)(unsafe.Add(a, uint64(b)))
	jO = 19
	if guarded && uint64(c8+aH) >= m.MaxMem || !guarded && uint64(c8+aH)|(m.MemSize.Load()-uint64(c8+aH+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c8+aH))) = uint8(jO)
	lQ = *(*int64)(unsafe.Add(a, uint64(b)+8))
	gP = lQ + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = gP
	F = gP
cn:
	jQ = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[114])))
	if uint32(jQ) < 20 {
		goto co
	}
cp:
	if 32768 <= uint64(F) {
		goto cq
	}
	c9 = *(*int64)(unsafe.Add(a, uint64(b)))
	jS = 32
	if guarded && uint64(c9+F) >= m.MaxMem || !guarded && uint64(c9+F)|(m.MemSize.Load()-uint64(c9+F+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c9+F))) = uint8(jS)
	gR = *(*int64)(unsafe.Add(a, uint64(b)+8))
	aI = gR + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = aI
	if 32767 <= uint64(gR) {
		eM = aI
		goto n
	}
	da = *(*int64)(unsafe.Add(a, uint64(b)))
	jT = 20
	if guarded && uint64(da+aI) >= m.MaxMem || !guarded && uint64(da+aI)|(m.MemSize.Load()-uint64(da+aI+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(da+aI))) = uint8(jT)
	gS = *(*int64)(unsafe.Add(a, uint64(b)+8))
	aJ = gS + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = aJ
	if 32766 < uint64(gS) {
		eM = aJ
		goto n
	}
	db = *(*int64)(unsafe.Add(a, uint64(b)))
	jU = 124
	if guarded && uint64(db+aJ) >= m.MaxMem || !guarded && uint64(db+aJ)|(m.MemSize.Load()-uint64(db+aJ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(db+aJ))) = uint8(jU)
	lR = *(*int64)(unsafe.Add(a, uint64(b)+8))
	gT = lR + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = gT
	G = gT
cr:
	jW = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[114])))
	if uint32(jW) < 16 {
		goto cs
	}
ct:
	if 32768 <= uint64(G) {
		goto cu
	}
	dc = *(*int64)(unsafe.Add(a, uint64(b)))
	jY = 34
	if guarded && uint64(dc+G) >= m.MaxMem || !guarded && uint64(dc+G)|(m.MemSize.Load()-uint64(dc+G+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dc+G))) = uint8(jY)
	gU = *(*int64)(unsafe.Add(a, uint64(b)+8))
	aK = gU + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = aK
	if 32767 <= uint64(gU) {
		eN = aK
		goto M
	}
	dd = *(*int64)(unsafe.Add(a, uint64(b)))
	jZ = 16
	if guarded && uint64(dd+aK) >= m.MaxMem || !guarded && uint64(dd+aK)|(m.MemSize.Load()-uint64(dd+aK+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dd+aK))) = uint8(jZ)
	gV = *(*int64)(unsafe.Add(a, uint64(b)+8))
	aL = gV + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = aL
	if uint64(gV) < 32767 {
		goto cv
	}
	eN = aL
M:
	j0 = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(j0)
	eO = eN
N:
	j4 = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(j4)
	H = eO
cw:
	j5 = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[114])))
	if uint32(j5) < 16 {
		goto cx
	}
cy:
	if 32768 <= uint64(H) {
		goto cz
	}
	dh = *(*int64)(unsafe.Add(a, uint64(b)))
	j7 = 32
	if guarded && uint64(dh+H) >= m.MaxMem || !guarded && uint64(dh+H)|(m.MemSize.Load()-uint64(dh+H+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dh+H))) = uint8(j7)
	gZ = *(*int64)(unsafe.Add(a, uint64(b)+8))
	aO = gZ + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = aO
	if 32767 <= uint64(gZ) {
		eP = aO
		goto O
	}
	di = *(*int64)(unsafe.Add(a, uint64(b)))
	j8 = 16
	if guarded && uint64(di+aO) >= m.MaxMem || !guarded && uint64(di+aO)|(m.MemSize.Load()-uint64(di+aO+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(di+aO))) = uint8(j8)
	g0 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	aP = g0 + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = aP
	if uint64(g0) < 32767 {
		goto cA
	}
	eP = aP
O:
	j9 = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(j9)
	eQ = eP
P:
	kd = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(kd)
	I = eQ
cB:
	ke = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[114])))
	if uint32(ke) < 17 {
		goto cC
	}
cD:
	if 32767 < uint64(I) {
		g6 = I
		goto Q
	}
	dm = *(*int64)(unsafe.Add(a, uint64(b)))
	kf = 32
	if guarded && uint64(dm+I) >= m.MaxMem || !guarded && uint64(dm+I)|(m.MemSize.Load()-uint64(dm+I+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dm+I))) = uint8(kf)
	g4 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	aS = g4 + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = aS
	if 32766 < uint64(g4) {
		g6 = aS
		goto Q
	}
	dn = *(*int64)(unsafe.Add(a, uint64(b)))
	kg = 17
	if guarded && uint64(dn+aS) >= m.MaxMem || !guarded && uint64(dn+aS)|(m.MemSize.Load()-uint64(dn+aS+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dn+aS))) = uint8(kg)
	lU = *(*int64)(unsafe.Add(a, uint64(b)+8))
	g5 = lU + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = g5
	J = g5
cE:
	ki = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[114])))
	if uint32(ki) < 19 {
		goto cF
	}
cG:
	if 32768 <= uint64(J) {
		goto cH
	}
	do = *(*int64)(unsafe.Add(a, uint64(b)))
	kk = 32
	if guarded && uint64(do+J) >= m.MaxMem || !guarded && uint64(do+J)|(m.MemSize.Load()-uint64(do+J+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(do+J))) = uint8(kk)
	g7 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	aT = g7 + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = aT
	if 32767 <= uint64(g7) {
		eR = aT
		goto o
	}
	dp = *(*int64)(unsafe.Add(a, uint64(b)))
	kl = 19
	if guarded && uint64(dp+aT) >= m.MaxMem || !guarded && uint64(dp+aT)|(m.MemSize.Load()-uint64(dp+aT+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dp+aT))) = uint8(kl)
	g8 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	aU = g8 + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = aU
	if 32766 < uint64(g8) {
		eR = aU
		goto o
	}
	dq = *(*int64)(unsafe.Add(a, uint64(b)))
	km = 136
	if guarded && uint64(dq+aU) >= m.MaxMem || !guarded && uint64(dq+aU)|(m.MemSize.Load()-uint64(dq+aU+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dq+aU))) = uint8(km)
	lV = *(*int64)(unsafe.Add(a, uint64(b)+8))
	g9 = lV + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = g9
	K = g9
cI:
	ko = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[114])))
	if uint32(ko) < 18 {
		goto cJ
	}
cK:
	if 32767 < uint64(K) {
		hc = K
		goto R
	}
	dr = *(*int64)(unsafe.Add(a, uint64(b)))
	kp = 32
	if guarded && uint64(dr+K) >= m.MaxMem || !guarded && uint64(dr+K)|(m.MemSize.Load()-uint64(dr+K+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dr+K))) = uint8(kp)
	ha = *(*int64)(unsafe.Add(a, uint64(b)+8))
	aV = ha + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = aV
	if 32766 < uint64(ha) {
		hc = aV
		goto R
	}
	ds = *(*int64)(unsafe.Add(a, uint64(b)))
	kq = 18
	if guarded && uint64(ds+aV) >= m.MaxMem || !guarded && uint64(ds+aV)|(m.MemSize.Load()-uint64(ds+aV+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ds+aV))) = uint8(kq)
	lW = *(*int64)(unsafe.Add(a, uint64(b)+8))
	hb = lW + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = hb
	L = hb
cL:
	ks = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[114])))
	if uint32(ks) < 20 {
		goto cM
	}
cN:
	if 32768 <= uint64(L) {
		goto cO
	}
	dt = *(*int64)(unsafe.Add(a, uint64(b)))
	ku = 32
	if guarded && uint64(dt+L) >= m.MaxMem || !guarded && uint64(dt+L)|(m.MemSize.Load()-uint64(dt+L+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dt+L))) = uint8(ku)
	hd = *(*int64)(unsafe.Add(a, uint64(b)+8))
	aW = hd + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = aW
	if 32767 <= uint64(hd) {
		eS = aW
		goto S
	}
	du = *(*int64)(unsafe.Add(a, uint64(b)))
	kv = 20
	if guarded && uint64(du+aW) >= m.MaxMem || !guarded && uint64(du+aW)|(m.MemSize.Load()-uint64(du+aW+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(du+aW))) = uint8(kv)
	he = *(*int64)(unsafe.Add(a, uint64(b)+8))
	aX = he + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = aX
	if uint64(he) < 32767 {
		goto cP
	}
	eS = aX
S:
	kw = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(kw)
	eT = eS
T:
	kA = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(kA)
	hi = eT
cQ:
	et = 0
	o = hi
	dy = 9007199254740992
U:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(o) < 32768 {
		goto cR
	}
	kC = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(kC)
	p = o
cS:
	eU = int64(uint64(dy) >> 7)
	b1 = base.I32_wrap_i64(eU)
	if 16383 < uint64(dy) {
		et = b1
		o = p
		dy = eU
		goto U
	}
	if b1&64 != 0 {
		et = b1
		o = p
		dy = eU
		goto U
	}
	if uint64(p) <= 32767 {
		goto cT
	}
	kD = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(kD)
	l3 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	a0 = l3
cU:
	if uint64(a0) <= 32767 {
		goto cV
	}
cW:
	kF = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(kF)
	j = b
	goto a
bL:
	if 19 <= uint32(ff) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[114]))) = 19
	goto K
bM:
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[114]))) = 17
	goto bN
H:
	ju = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(ju)
	D = gC
	goto bO
bP:
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[114]))) = 19
	goto bQ
m:
	jA = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(jA)
	E = eL
	goto bS
bR:
	jw = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(jw)
	eL = D
	goto m
bT:
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[114]))) = 18
	goto bU
I:
	jE = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(jE)
	aG = gI
	goto bV
bW:
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[114]))) = 20
	goto bX
cX:
	c5 = *(*int64)(unsafe.Add(a, uint64(b)))
	jL = 130
	if guarded && uint64(c5+bD) >= m.MaxMem || !guarded && uint64(c5+bD)|(m.MemSize.Load()-uint64(c5+bD+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c5+bD))) = uint8(jL)
	gM = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bE = gM + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = bE
	if 32766 < uint64(gM) {
		j = b
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint64(b)))
	jM = 80
	if guarded && uint64(c6+bE) >= m.MaxMem || !guarded && uint64(c6+bE)|(m.MemSize.Load()-uint64(c6+bE+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c6+bE))) = uint8(jM)
	lP = *(*int64)(unsafe.Add(a, uint64(b)+8))
	gN = lP + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = gN
	g = b
	N = gN
	goto j
cY:
	c3 = *(*int64)(unsafe.Add(a, uint64(b)))
	jI = 20
	if guarded && uint64(c3+bB) >= m.MaxMem || !guarded && uint64(c3+bB)|(m.MemSize.Load()-uint64(c3+bB+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c3+bB))) = uint8(jI)
	gK = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bC = gK + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = bC
	if 32766 < uint64(gK) {
		goto J
	}
	c4 = *(*int64)(unsafe.Add(a, uint64(b)))
	jJ = 136
	if guarded && uint64(c4+bC) >= m.MaxMem || !guarded && uint64(c4+bC)|(m.MemSize.Load()-uint64(c4+bC+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c4+bC))) = uint8(jJ)
	gL = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bD = gL + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = bD
	if uint64(gL) < 32767 {
		goto cX
	}
	goto J
bY:
	c2 = *(*int64)(unsafe.Add(a, uint64(b)))
	jG = 32
	if guarded && uint64(c2+aG) >= m.MaxMem || !guarded && uint64(c2+aG)|(m.MemSize.Load()-uint64(c2+aG+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c2+aG))) = uint8(jG)
	gJ = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bB = gJ + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = bB
	if uint64(gJ) < 32767 {
		goto cY
	}
	goto bZ
L:
	jP = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(jP)
	F = gQ
	goto cn
co:
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[114]))) = 20
	goto cp
n:
	jV = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(jV)
	G = eM
	goto cr
cq:
	jR = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(jR)
	eM = F
	goto n
cs:
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[114]))) = 16
	goto ct
cv:
	de = *(*int64)(unsafe.Add(a, uint64(b)))
	j1 = 66
	if guarded && uint64(de+aL) >= m.MaxMem || !guarded && uint64(de+aL)|(m.MemSize.Load()-uint64(de+aL+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(de+aL))) = uint8(j1)
	gW = *(*int64)(unsafe.Add(a, uint64(b)+8))
	aM = gW + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = aM
	if 32766 < uint64(gW) {
		eO = aM
		goto N
	}
	df = *(*int64)(unsafe.Add(a, uint64(b)))
	j2 = 53
	if guarded && uint64(df+aM) >= m.MaxMem || !guarded && uint64(df+aM)|(m.MemSize.Load()-uint64(df+aM+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(df+aM))) = uint8(j2)
	gX = *(*int64)(unsafe.Add(a, uint64(b)+8))
	aN = gX + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = aN
	if 32766 < uint64(gX) {
		eO = aN
		goto N
	}
	dg = *(*int64)(unsafe.Add(a, uint64(b)))
	j3 = 90
	if guarded && uint64(dg+aN) >= m.MaxMem || !guarded && uint64(dg+aN)|(m.MemSize.Load()-uint64(dg+aN+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dg+aN))) = uint8(j3)
	lS = *(*int64)(unsafe.Add(a, uint64(b)+8))
	gY = lS + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = gY
	H = gY
	goto cw
cu:
	jX = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(jX)
	eN = G
	goto M
cx:
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[114]))) = 16
	goto cy
cA:
	dj = *(*int64)(unsafe.Add(a, uint64(b)))
	ka = 66
	if guarded && uint64(dj+aP) >= m.MaxMem || !guarded && uint64(dj+aP)|(m.MemSize.Load()-uint64(dj+aP+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dj+aP))) = uint8(ka)
	g1 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	aQ = g1 + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = aQ
	if 32766 < uint64(g1) {
		eQ = aQ
		goto P
	}
	dk = *(*int64)(unsafe.Add(a, uint64(b)))
	kb = 52
	if guarded && uint64(dk+aQ) >= m.MaxMem || !guarded && uint64(dk+aQ)|(m.MemSize.Load()-uint64(dk+aQ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dk+aQ))) = uint8(kb)
	g2 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	aR = g2 + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = aR
	if 32766 < uint64(g2) {
		eQ = aR
		goto P
	}
	dl = *(*int64)(unsafe.Add(a, uint64(b)))
	kc = 81
	if guarded && uint64(dl+aR) >= m.MaxMem || !guarded && uint64(dl+aR)|(m.MemSize.Load()-uint64(dl+aR+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dl+aR))) = uint8(kc)
	lT = *(*int64)(unsafe.Add(a, uint64(b)+8))
	g3 = lT + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = g3
	I = g3
	goto cB
cz:
	j6 = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(j6)
	eP = H
	goto O
cC:
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[114]))) = 17
	goto cD
Q:
	kh = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(kh)
	J = g6
	goto cE
cF:
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[114]))) = 19
	goto cG
o:
	kn = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(kn)
	K = eR
	goto cI
cH:
	kj = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(kj)
	eR = J
	goto o
cJ:
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[114]))) = 18
	goto cK
R:
	kr = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(kr)
	L = hc
	goto cL
cM:
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[114]))) = 20
	goto cN
cP:
	dv = *(*int64)(unsafe.Add(a, uint64(b)))
	kx = 136
	if guarded && uint64(dv+aX) >= m.MaxMem || !guarded && uint64(dv+aX)|(m.MemSize.Load()-uint64(dv+aX+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dv+aX))) = uint8(kx)
	hf = *(*int64)(unsafe.Add(a, uint64(b)+8))
	aY = hf + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = aY
	if 32766 < uint64(hf) {
		eT = aY
		goto T
	}
	dw = *(*int64)(unsafe.Add(a, uint64(b)))
	ky = 126
	if guarded && uint64(dw+aY) >= m.MaxMem || !guarded && uint64(dw+aY)|(m.MemSize.Load()-uint64(dw+aY+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dw+aY))) = uint8(ky)
	hg = *(*int64)(unsafe.Add(a, uint64(b)+8))
	aZ = hg + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = aZ
	if 32766 < uint64(hg) {
		eT = aZ
		goto T
	}
	dx = *(*int64)(unsafe.Add(a, uint64(b)))
	kz = 66
	if guarded && uint64(dx+aZ) >= m.MaxMem || !guarded && uint64(dx+aZ)|(m.MemSize.Load()-uint64(dx+aZ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dx+aZ))) = uint8(kz)
	lX = *(*int64)(unsafe.Add(a, uint64(b)+8))
	hh = lX + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = hh
	hi = hh
	goto cQ
cO:
	kt = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[116]))) = uint8(kt)
	eS = L
	goto S
cR:
	dz = *(*int64)(unsafe.Add(a, uint64(b)))
	kB = et | 128
	if guarded && uint64(dz+o) >= m.MaxMem || !guarded && uint64(dz+o)|(m.MemSize.Load()-uint64(dz+o+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dz+o))) = uint8(kB)
	lY = *(*int64)(unsafe.Add(a, uint64(b)+8))
	hj = lY + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = hj
	p = hj
	goto cS
cT:
	dA = *(*int64)(unsafe.Add(a, uint64(b)))
	if guarded && uint64(dA+p) >= m.MaxMem || !guarded && uint64(dA+p)|(m.MemSize.Load()-uint64(dA+p+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dA+p))) = uint8(b1)
	lZ = *(*int64)(unsafe.Add(a, uint64(b)+8))
	hk = lZ + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = hk
	a0 = hk
	goto cU
cZ:
	dC = *(*int64)(unsafe.Add(a, uint64(b)))
	kG = 113
	if guarded && uint64(dC+bF) >= m.MaxMem || !guarded && uint64(dC+bF)|(m.MemSize.Load()-uint64(dC+bF+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dC+bF))) = uint8(kG)
	hm = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bG = hm + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = bG
	if 32766 < uint64(hm) {
		j = b
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint64(b)))
	kH = 114
	if guarded && uint64(dD+bG) >= m.MaxMem || !guarded && uint64(dD+bG)|(m.MemSize.Load()-uint64(dD+bG+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dD+bG))) = uint8(kH)
	l4 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	hn = l4 + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = hn
	g = b
	N = hn
	goto j
cV:
	dB = *(*int64)(unsafe.Add(a, uint64(b)))
	kE = 84
	if guarded && uint64(dB+a0) >= m.MaxMem || !guarded && uint64(dB+a0)|(m.MemSize.Load()-uint64(dB+a0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dB+a0))) = uint8(kE)
	hl = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bF = hl + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = bF
	if uint64(hl) < 32767 {
		goto cZ
	}
	goto cW
f:
	kL = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[116]))) = uint8(kL)
	O = eV
	goto ax
av:
	fg = -65
	goto aw
ay:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114]))) = i
	goto az
aA:
	br = -95
	goto aB
c0:
	dL = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(dL+a6) >= m.MaxMem || !guarded && uint64(dL+a6)|(m.MemSize.Load()-uint64(dL+a6+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dL+a6))) = uint8(br)
	hv = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a7 = hv + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a7
	if fh != 0 {
		goto c1
	}
	b2 = -68
c2:
	if 32766 < uint64(hv) {
		hx = a7
		fk = b2
		goto aG
	}
	dM = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(dM+a7) >= m.MaxMem || !guarded && uint64(dM+a7)|(m.MemSize.Load()-uint64(dM+a7+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dM+a7))) = uint8(b2)
	l7 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hw = l7 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hw
	P = hw
	fl = b2
	goto aH
aC:
	dK = *(*int64)(unsafe.Add(a, uint64(l0)))
	fh = l2 & 1
	if fh != 0 {
		goto c3
	}
	fi = -66
c4:
	if guarded && uint64(dK+a5) >= m.MaxMem || !guarded && uint64(dK+a5)|(m.MemSize.Load()-uint64(dK+a5+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dK+a5))) = uint8(fi)
	ht = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a6 = ht + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a6
	if uint64(ht) < 32767 {
		goto c0
	}
	hu = a6
	goto aD
c3:
	fi = -65
	goto c4
aE:
	fj = -67
	goto aF
c1:
	b2 = -67
	goto c2
aI:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114]))) = k
	goto aJ
w:
	kS = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[116]))) = uint8(kS)
	Q = hA
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114]))) = i
	goto aM
g:
	kV = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[116]))) = uint8(kV)
	R = eX
	goto aP
aN:
	fm = -65
	goto aO
aQ:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114]))) = d
	goto aR
h:
	kY = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[116]))) = uint8(kY)
	bd = eY
	goto aU
aS:
	fn = -65
	goto aT
aV:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114]))) = k
	goto aW
aX:
	dX = *(*int64)(unsafe.Add(a, uint64(l0)))
	if l2&1 != 0 {
		goto c5
	}
	fo = -66
c6:
	if guarded && uint64(dX+bI) >= m.MaxMem || !guarded && uint64(dX+bI)|(m.MemSize.Load()-uint64(dX+bI+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dX+bI))) = uint8(fo)
	hJ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bJ = hJ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bJ
	if 32766 < uint64(hJ) {
		goto y
	}
	dY = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(dY+bJ) >= m.MaxMem || !guarded && uint64(dY+bJ)|(m.MemSize.Load()-uint64(dY+bJ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dY+bJ))) = uint8(br)
	hK = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bK = hK + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bK
	if 32766 < uint64(hK) {
		goto y
	}
	dZ = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(dZ+bK) >= m.MaxMem || !guarded && uint64(dZ+bK)|(m.MemSize.Load()-uint64(dZ+bK+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dZ+bK))) = uint8(br)
	mb = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = mb + 1
	goto aY
c5:
	fo = -65
	goto c6
aZ:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114]))) = S
	goto a0
z:
	k5 = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[116]))) = uint8(k5)
	f = hN
	goto a1
b:
	lk = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[116]))) = uint8(lk)
	goto a6
a2:
	if l2&1 == 0 {
		goto c7
	}
	if uint64(f) <= 32767 {
		goto c8
	}
	lh = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[116]))) = uint8(lh)
	hV = f
c9:
	q = hV
	d8 = -72057594037927936
	eu = 0
V:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(q) <= 32767 {
		goto da
	}
	lj = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[116]))) = uint8(lj)
	bR = q
db:
	b3 = base.I32_wrap_i64(d8)
	eZ = d8 >> 7
	if b3&64 == 0 {
		q = bR
		d8 = eZ
		eu = b3
		goto V
	}
	if eZ != -1 {
		q = bR
		d8 = eZ
		eu = b3
		goto V
	}
	if 32767 < uint64(bR) {
		goto b
	}
	fp = 133
	bS = bR
	fq = b3 & 127
dc:
	ea = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(ea+bS) >= m.MaxMem || !guarded && uint64(ea+bS)|(m.MemSize.Load()-uint64(ea+bS+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ea+bS))) = uint8(fq)
	hX = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bT = hX + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bT
	if 32766 < uint64(hX) {
		goto b
	}
	eb = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(eb+bT) >= m.MaxMem || !guarded && uint64(eb+bT)|(m.MemSize.Load()-uint64(eb+bT+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eb+bT))) = uint8(fp)
	mf = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hY = mf + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hY
	bk = hY
	goto a3
c7:
	if 32768 <= uint64(f) {
		goto dd
	}
	d2 = *(*int64)(unsafe.Add(a, uint64(l0)))
	k6 = 65
	if guarded && uint64(d2+f) >= m.MaxMem || !guarded && uint64(d2+f)|(m.MemSize.Load()-uint64(d2+f+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d2+f))) = uint8(k6)
	hO = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bL = hO + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bL
	bM = l0 + 4660
	if uint64(hO) < 32767 {
		goto de
	}
	bg = bM
df:
	k7 = 0
	if guarded && uint64(bg) >= m.MaxMem || !guarded && uint64(bg)|(m.MemSize.Load()-uint64(bg+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bg))) = uint8(k7)
	bh = bg
dg:
	k9 = 0
	if guarded && uint64(bh) >= m.MaxMem || !guarded && uint64(bh)|(m.MemSize.Load()-uint64(bh+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bh))) = uint8(k9)
	bi = bh
dh:
	lb = 0
	if guarded && uint64(bi) >= m.MaxMem || !guarded && uint64(bi)|(m.MemSize.Load()-uint64(bi+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bi))) = uint8(lb)
	bj = bi
di:
	ld = 0
	if guarded && uint64(bj) >= m.MaxMem || !guarded && uint64(bj)|(m.MemSize.Load()-uint64(bj+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bj))) = uint8(ld)
	bQ = bj
dj:
	lf = 0
	if guarded && uint64(bQ) >= m.MaxMem || !guarded && uint64(bQ)|(m.MemSize.Load()-uint64(bQ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bQ))) = uint8(lf)
	goto b
dk:
	d6 = *(*int64)(unsafe.Add(a, uint64(l0)))
	le = 128
	if guarded && uint64(d6+bP) >= m.MaxMem || !guarded && uint64(d6+bP)|(m.MemSize.Load()-uint64(d6+bP+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d6+bP))) = uint8(le)
	hS = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hT = hS + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hT
	if 32767 <= uint64(hS) {
		bQ = bM
		goto dj
	}
	fp = 115
	bS = hT
	fq = 120
	goto dc
dl:
	d5 = *(*int64)(unsafe.Add(a, uint64(l0)))
	lc = 128
	if guarded && uint64(d5+bO) >= m.MaxMem || !guarded && uint64(d5+bO)|(m.MemSize.Load()-uint64(d5+bO+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d5+bO))) = uint8(lc)
	hR = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bP = hR + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bP
	if uint64(hR) < 32767 {
		goto dk
	}
	bj = bM
	goto di
dm:
	d4 = *(*int64)(unsafe.Add(a, uint64(l0)))
	la = 128
	if guarded && uint64(d4+bN) >= m.MaxMem || !guarded && uint64(d4+bN)|(m.MemSize.Load()-uint64(d4+bN+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d4+bN))) = uint8(la)
	hQ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bO = hQ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bO
	if uint64(hQ) < 32767 {
		goto dl
	}
	bi = bM
	goto dh
de:
	d3 = *(*int64)(unsafe.Add(a, uint64(l0)))
	k8 = 128
	if guarded && uint64(d3+bL) >= m.MaxMem || !guarded && uint64(d3+bL)|(m.MemSize.Load()-uint64(d3+bL+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d3+bL))) = uint8(k8)
	hP = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bN = hP + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bN
	if uint64(hP) < 32767 {
		goto dm
	}
	bh = bM
	goto dg
dd:
	bg = l0 + 4660
	goto df
c8:
	d7 = *(*int64)(unsafe.Add(a, uint64(l0)))
	lg = 66
	if guarded && uint64(d7+f) >= m.MaxMem || !guarded && uint64(d7+f)|(m.MemSize.Load()-uint64(d7+f+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d7+f))) = uint8(lg)
	md = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hU = md + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hU
	hV = hU
	goto c9
da:
	d9 = *(*int64)(unsafe.Add(a, uint64(l0)))
	li = eu | 128
	if guarded && uint64(d9+q) >= m.MaxMem || !guarded && uint64(d9+q)|(m.MemSize.Load()-uint64(d9+q+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d9+q))) = uint8(li)
	me = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hW = me + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hW
	bR = hW
	goto db
a4:
	fr = -65
	goto a5
a7:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[114]))) = k
	goto a8
dn:
	eg = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(eg+bo) >= m.MaxMem || !guarded && uint64(eg+bo)|(m.MemSize.Load()-uint64(eg+bo+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eg+bo))) = uint8(br)
	h3 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bp = h3 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bp
	if 32766 < uint64(h3) {
		e1 = bp
		goto B
	}
	eh = *(*int64)(unsafe.Add(a, uint64(l0)))
	if l2&1 != 0 {
		goto do
	}
	ft = -110
dp:
	if guarded && uint64(eh+bp) >= m.MaxMem || !guarded && uint64(eh+bp)|(m.MemSize.Load()-uint64(eh+bp+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eh+bp))) = uint8(ft)
	h4 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bq = h4 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bq
	if 32766 < uint64(h4) {
		e1 = bq
		goto B
	}
	ei = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(ei+bq) >= m.MaxMem || !guarded && uint64(ei+bq)|(m.MemSize.Load()-uint64(ei+bq+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ei+bq))) = uint8(fl)
	mh = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	h5 = mh + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = h5
	h = h5
	goto bb
dq:
	ee = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(ee+bm) >= m.MaxMem || !guarded && uint64(ee+bm)|(m.MemSize.Load()-uint64(ee+bm+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ee+bm))) = uint8(k)
	h1 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bn = h1 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bn
	if 32766 < uint64(h1) {
		e0 = bn
		goto A
	}
	ef = *(*int64)(unsafe.Add(a, uint64(l0)))
	if l2&1 != 0 {
		goto dr
	}
	fs = -66
ds:
	if guarded && uint64(ef+bn) >= m.MaxMem || !guarded && uint64(ef+bn)|(m.MemSize.Load()-uint64(ef+bn+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ef+bn))) = uint8(fs)
	h2 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bo = h2 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bo
	if uint64(h2) < 32767 {
		goto dn
	}
	e0 = bo
	goto A
a9:
	ed = *(*int64)(unsafe.Add(a, uint64(l0)))
	lm = 32
	if guarded && uint64(ed+bl) >= m.MaxMem || !guarded && uint64(ed+bl)|(m.MemSize.Load()-uint64(ed+bl+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ed+bl))) = uint8(lm)
	hZ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bm = hZ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bm
	if uint64(hZ) < 32767 {
		goto dq
	}
	h0 = bm
	goto ba
dr:
	fs = -65
	goto ds
do:
	ft = -96
	goto dp
i:
	lu = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[116]))) = uint8(lu)
	m.StepsLeft = c
	return
c:
	lt = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[116]))) = uint8(lt)
	goto i
bc:
	if 32767 < uint64(h) {
		goto c
	}
	ej = *(*int64)(unsafe.Add(a, uint64(l0)))
	lq = 66
	if guarded && uint64(ej+h) >= m.MaxMem || !guarded && uint64(ej+h)|(m.MemSize.Load()-uint64(ej+h+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ej+h))) = uint8(lq)
	h6 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	h7 = h6 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = h7
	if 32767 <= uint64(h6) {
		goto c
	}
	bU = h7
	fu = 134
	fv = 80
	goto bd
}
