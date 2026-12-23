//go:build !(linux || darwin) || !arm64 && !amd64

package p7

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "github.com/goccy/linuxwasm2go/p6"
	"sync/atomic"
	"unsafe"
)

func Fn5518(m *base.Module, l0 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, bh, bi, bj, as, bk, c, C, bl, Z, aa, D, E, at, bm, R int64
	var au, av, aw, ax, bn, bo, bp, ay, bq, ab, br, d, v, o, az, S int64
	var bs, bt, bu, bv, e, T, F, aA, G, bw, U, aB, bx, aC, V, by int64
	var aD, bz, bA, aE, w, i, aF, bB, bC, bD, ac, j, W, aG, ad, H int64
	var ae, aH, bE, af, aI, aJ, h, I, r, s, bF, bG, l, bH, aK, ag int64
	var bI, J, bJ, bK, aL, bL, aM, bM, aN, bN, aO, f, ah, aP, g, bO int64
	var t, K, aQ, bP, aR, bQ, aS, aT, ai, bR, x, aU, aV, L, p, bS int64
	var aj, y, k, bT, bU, aW, ak, aX, aY, aZ, a0, bV, bW, bX, X, a1 int64
	var bY, al, n, a2, z, bZ, N, Y, a3, b0, a4, a5 int64
	var b1, a6, b2, b3, am, a7, b4, a8, an, q, a9, b5, ba, b6, O, b7 int32
	var bb, u, bc, b8, b9, ca, P, bd, cb, cc, cd, ao, A, ce, ap, be int32
	var cf, cg, ch, Q, ci, cj, aq, ck, B, bf, bg, cl, cm, cn, co int32
	_, _ = bK, bL
	ar = 0
	if guarded && uint64(l0+8) >= m.MaxMem || !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
		panic(oob{})
	}
	bh = *(*int64)(unsafe.Add(a, uint64(l0+8)))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	bi = *(*int64)(unsafe.Add(a, uint64(l0)))
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	bj = *(*int64)(unsafe.Add(a, uint64(l0+24)))
	as = 12
	if !guarded && uint64(l0+32)|(m.MemSize.Load()-uint64(l0+32+4)) >= 1<<48 {
		panic(oob{})
	}
	bk = int64(*(*uint32)(unsafe.Add(a, uint64(l0+32))))
	m.StepsLeft = b - 1
	c = Fn5550(m, bh, bi, bj<<(uint(as)%64), bk<<(uint(as)%64), 0)
	a = m.M
	b = m.StepsLeft
	if uint64(c) <= 18446744073709547520 {
		goto m
	}
n:
	m.StepsLeft = b
	return
m:
	C = c + 592
	if guarded && uint64(C) >= m.MaxMem || !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+8)) >= 1<<48 {
		panic(oob{})
	}
	bl = *(*int64)(unsafe.Add(a, uint64(C)))
	*(*int64)(unsafe.Add(a, uint64(C))) = bl | 256
	Z = c + 464
	aa = c + 504
	D = c + 88
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+8)) >= 1<<48 {
		panic(oob{})
	}
	E = *(*int64)(unsafe.Add(a, uint64(D)))
	if E == 0 {
		goto f
	}
	if guarded && uint64(E+32) >= m.MaxMem || !guarded && uint64(E+32)|(m.MemSize.Load()-uint64(E+32+8)) >= 1<<48 {
		panic(oob{})
	}
	at = *(*int64)(unsafe.Add(a, uint64(E+32)))
	if at == 0 {
		goto f
	}
	bm = *(*int64)(unsafe.Add(a, uint64(c+496)))
	m.StepsLeft = b - 1
	m.T0[at].(func(*base.Module, int64, int64, int64, int64))(m, D, aa, Z, bm)
	a = m.M
	b = m.StepsLeft
f:
	if !guarded && uint64(c+600)|(m.MemSize.Load()-uint64(c+600+8)) >= 1<<48 {
		panic(oob{})
	}
	R = *(*int64)(unsafe.Add(a, uint64(c+600)))
	if guarded && uint64(R+40) >= m.MaxMem || !guarded && uint64(R+40)|(m.MemSize.Load()-uint64(R+40+8)) >= 1<<48 {
		panic(oob{})
	}
	au = *(*int64)(unsafe.Add(a, uint64(R+40)))
	if au != 0 {
		goto o
	}
p:
	av = *(*int64)(unsafe.Add(a, uint64(Z)))
	aw = *(*int64)(unsafe.Add(a, uint64(aa)))
	ax = l0 + 24
	bn = *(*int64)(unsafe.Add(a, uint64(ax)))
	if aw == bn<<12 {
		goto q
	}
r:
	m.StepsLeft = b - 1
	Fn2594(m, l0, aw, av)
	a = m.M
	b = m.StepsLeft
	bp = *(*int64)(unsafe.Add(a, uint64(ax)))
	ay = 12
	*(*int64)(unsafe.Add(a, uint64(aa))) = bp << (uint(ay) % 64)
	bq = int64(*(*uint32)(unsafe.Add(a, uint64(l0+32))))
	*(*int64)(unsafe.Add(a, uint64(Z))) = bq << (uint(ay) % 64)
s:
	ab = c + 344
	b1 = *(*int32)(unsafe.Add(a, uint64(c+560)))
	a6 = *(*int32)(unsafe.Add(a, uint64(c+552)))
	br = m.G0
	d = br - 80
	m.G0 = d
	v = l0 + 32
	b2 = *(*int32)(unsafe.Add(a, uint64(v)))
	o = l0 + 36
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+4)) >= 1<<48 {
		panic(oob{})
	}
	b3 = *(*int32)(unsafe.Add(a, uint64(o)))
	if b2 == b3 {
		y = ar
		goto b
	}
	az = c + 352
	S = ar
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(a6 != 3264) == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	bv = Fn2525(m, 12004232, a6)
	a = m.M
	b = m.StepsLeft
	e = bv
v:
	if e != 0 {
		goto w
	}
	aI = c + 352
	aJ = *(*int64)(unsafe.Add(a, uint64(aI)))
	if aJ != 0 {
		goto x
	}
y:
	bN = m.G0
	aO = 256
	f = bN - aO
	m.G0 = f
	base.MemoryFill64(m, f, int32(0), aO)
	ah = c + 352
	aP = *(*int64)(unsafe.Add(a, uint64(ah)))
	if aP == 0 {
		goto g
	}
	g = aP
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(g+288) >= m.MaxMem || !guarded && uint64(g+288)|(m.MemSize.Load()-uint64(g+288+8)) >= 1<<48 {
		panic(oob{})
	}
	bO = *(*int64)(unsafe.Add(a, uint64(g+288)))
	*(*int64)(unsafe.Add(a, uint64(ah))) = bO
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+1)) >= 1<<48 {
		panic(oob{})
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint64(g))))
	if ca != 0 {
		goto A
	}
B:
	m.StepsLeft = b - 1
	Fn2526(m, g, 12004232)
	a = m.M
	b = m.StepsLeft
	aS = *(*int64)(unsafe.Add(a, uint64(ah)))
	if aS != 0 {
		g = aS
		goto z
	}
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+1)) >= 1<<48 {
		panic(oob{})
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint64(f))))
	if cb == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn2614(m, f)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = f + 256
	aT = 0
	*(*int64)(unsafe.Add(a, uint64(aI))) = aT
	*(*int64)(unsafe.Add(a, uint64(ab))) = aT
	ak = -12
C:
	m.G0 = d + 80
	if 0 <= ak {
		goto D
	}
	cm = *(*int32)(unsafe.Add(a, uint64(c+588)))
	if cm == 2 {
		goto h
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	cn = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if cn != 0 {
		goto h
	}
	co = 1
	*(*uint8)(unsafe.Add(a, _consts[1])) = uint8(co)
	a5 = 0
	m.StepsLeft = b - 1
	Fn322(m, 334320, 201, a5, a5)
	a = m.M
	b = m.StepsLeft
h:
	m.StepsLeft = b - 1
	Fn5551(m, c)
	a = m.M
	b = m.StepsLeft
	goto n
o:
	m.StepsLeft = b - 1
	m.T0[au].(func(*base.Module, int64))(m, c)
	a = m.M
	b = m.StepsLeft
	goto p
q:
	bo = int64(*(*uint32)(unsafe.Add(a, uint64(l0+32))))
	if av == bo<<12 {
		goto s
	}
	goto r
b:
	*(*int64)(unsafe.Add(a, uint64(c+384))) = y
	k = c + 360
	ch = 0
	bT = *(*int64)(unsafe.Add(a, uint64(c+352)))
	bU = m.G0
	aW = bU - 32
	m.G0 = aW
	Q = 0
	*(*int32)(unsafe.Add(a, uint64(k)+3)) = Q
	*(*uint8)(unsafe.Add(a, uint64(k)+2)) = uint8(ch)
	ci = 4
	*(*uint16)(unsafe.Add(a, uint64(k))) = uint16(ci)
	*(*uint8)(unsafe.Add(a, uint64(k)+7)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint64(k)+33)) = Q
	*(*uint8)(unsafe.Add(a, uint64(k)+32)) = uint8(Q)
	*(*int64)(unsafe.Add(a, uint64(k)+24)) = y
	*(*int64)(unsafe.Add(a, uint64(k)+16)) = bT
	*(*int32)(unsafe.Add(a, uint64(k)+36)) = Q
	*(*int64)(unsafe.Add(a, uint64(k)+8)) = 0
	m.G0 = aW + 32
	ak = y
	goto C
E:
	y = aj
	goto b
i:
	*(*uint8)(unsafe.Add(a, uint64(e))) = uint8(ao)
	if guarded {
		if uint64(w) >= m.MaxMem {
			panic(oob{})
		}
	}
	aV = S
	L = w
	A = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, uint64(L)))
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+8)) >= 1<<48 {
		panic(oob{})
	}
	bS = *(*int64)(unsafe.Add(a, uint64(p)))
	if bS&64 != 0 {
		goto G
	}
	ap = 0
H:
	if guarded && uint64(e+256+base.I64_extend_i32_s(A)) >= m.MaxMem || !guarded && uint64(e+256+base.I64_extend_i32_s(A))|(m.MemSize.Load()-uint64(e+256+base.I64_extend_i32_s(A)+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e+256+base.I64_extend_i32_s(A)))) = uint8(ap)
	aj = int64(4096)<<(uint(base.I64_extend_i32_u(ap))%64) + aV
	be = A + 1
	if ao != be {
		aV = aj
		L = L + 8
		A = be
		goto F
	}
	cf = *(*int32)(unsafe.Add(a, uint64(v)))
	cg = *(*int32)(unsafe.Add(a, uint64(o)))
	if cf != cg {
		S = aj
		goto t
	}
	goto E
j:
	cc = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if cc != 0 {
		y = S
		goto b
	}
	cd = 1
	*(*uint8)(unsafe.Add(a, _consts[2])) = uint8(cd)
	aU = 0
	m.StepsLeft = b - 1
	Fn322(m, 334549, 147, aU, aU)
	a = m.M
	b = m.StepsLeft
	y = S
	goto b
I:
	ai = 16
	*(*int64)(unsafe.Add(a, uint64(d+ai))) = 334628
	*(*int32)(unsafe.Add(a, uint64(d)+8)) = 1527
	*(*int64)(unsafe.Add(a, uint64(d))) = 334604
	bR = m.G0
	x = bR - ai
	m.G0 = x
	if guarded && uint64(x) >= m.MaxMem || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(x)+8)) = d
	m.StepsLeft = b - 1
	Fn1424(m, 334575, d)
	a = m.M
	b = m.StepsLeft
	m.G0 = x + ai
	m.StepsLeft = b - 1
	Fn319(m, 334646, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if !guarded && m.MemSize.Load() < uint64(_consts[3]) {
		panic(oob{})
	}
	bs = *(*int64)(unsafe.Add(a, _consts[4]))
	if !guarded && m.MemSize.Load() < uint64(_consts[5]) {
		panic(oob{})
	}
	bt = *(*int64)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	bu = m.T0[bt].(func(*base.Module, int32, int64) int64)(m, 3264, bs)
	a = m.M
	b = m.StepsLeft
	e = bu
	goto v
w:
	am = 0
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(am)
	T = e + 324
	if !guarded && uint64(T)|(m.MemSize.Load()-uint64(T+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(T))) = am
	*(*int32)(unsafe.Add(a, uint64(e+320))) = b1
	F = 0
	*(*int64)(unsafe.Add(a, uint64(e+312))) = F
	*(*int64)(unsafe.Add(a, uint64(e+304))) = F
	aA = e + 296
	*(*int64)(unsafe.Add(a, uint64(aA))) = F
	*(*int64)(unsafe.Add(a, uint64(e+288))) = F
	*(*uint8)(unsafe.Add(a, uint64(e+2))) = uint8(am)
	a7 = 1
	if !guarded && m.MemSize.Load() < uint64(_consts[6]) {
		panic(oob{})
	}
	b4 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[7])), base.Ui32(a7)))
	*(*int32)(unsafe.Add(a, uint64(T))) = b4 + a7
	G = *(*int64)(unsafe.Add(a, uint64(ab)))
	*(*int64)(unsafe.Add(a, uint64(aA))) = G
	bw = *(*int64)(unsafe.Add(a, uint64(az)))
	if bw == F {
		goto J
	}
	if guarded && uint64(G+288) >= m.MaxMem || !guarded && uint64(G+288)|(m.MemSize.Load()-uint64(G+288+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(G+288))) = e
K:
	*(*int64)(unsafe.Add(a, uint64(ab))) = e
	U = 0
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+80)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+72)) = U
	*(*int64)(unsafe.Add(a, uint64(d)+64)) = U
	*(*int64)(unsafe.Add(a, uint64(d)+56)) = U
	*(*int64)(unsafe.Add(a, uint64(d)+40)) = U
	aB = 8
	bx = *(*int64)(unsafe.Add(a, uint64(l0+aB)))
	*(*int64)(unsafe.Add(a, uint64(d)+24)) = bx + aB
	a8 = *(*int32)(unsafe.Add(a, uint64(v)))
	an = *(*int32)(unsafe.Add(a, uint64(o)))
	if uint32(a8) < uint32(an) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint64(v))) = a8 - an
	*(*int32)(unsafe.Add(a, uint64(o))) = 0
	aC = 24
	V = l0 + aC
	by = *(*int64)(unsafe.Add(a, uint64(V)))
	aD = by + base.I64_extend_i32_u(an)
	*(*int64)(unsafe.Add(a, uint64(V))) = aD
	*(*int64)(unsafe.Add(a, uint64(d)+48)) = 3
	*(*int64)(unsafe.Add(a, uint64(d)+32)) = aD
	bz = *(*int64)(unsafe.Add(a, uint64(V)))
	bA = int64(*(*uint32)(unsafe.Add(a, uint64(v))))
	m.StepsLeft = b - 1
	aE = Fn15918(m, d+aC, bz+bA-1)
	a = m.M
	b = m.StepsLeft
	if aE == 0 {
		goto j
	}
	w = e + 8
	i = aE
	q = 0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = i - 1026
	if 4 < uint64(aF) {
		goto k
	}
	switch base.I32_wrap_i64(aF) - 1 {
	case 0, 1, 2:
		goto k
	case 3:
		O = q
		goto l
	default:
	}
	*(*int64)(unsafe.Add(a, uint64(d)+48)) = 3
	O = q
l:
	bC = *(*int64)(unsafe.Add(a, uint64(V)))
	bD = int64(*(*uint32)(unsafe.Add(a, uint64(v))))
	ac = bC + bD - 1
	j = *(*int64)(unsafe.Add(a, uint64(d)+48))
	if j == 0 {
		goto a
	}
	if j&3 != 0 {
		goto a
	}
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+1)) >= 1<<48 {
		panic(oob{})
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint64(j))))
	if b7 != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint64(d)+32))
	bb = int32(*(*uint8)(unsafe.Add(a, uint64(d)+42)))
	if W&63 != base.I64_extend_i32_u(bb)&255 {
		goto a
	}
	if uint64(ac) < uint64(W) {
		goto M
	}
	aG = ac
N:
	ad = W
	u = bb
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == aG {
		goto a
	}
	if u&255 == 63 {
		goto a
	}
	H = 3
	if guarded && uint64(j+48+base.I64_extend_i32_u(u)&255<<(uint(H)%64)) >= m.MaxMem || !guarded && uint64(j+48+base.I64_extend_i32_u(u)&255<<(uint(H)%64))|(m.MemSize.Load()-uint64(j+48+base.I64_extend_i32_u(u)&255<<(uint(H)%64)+8)) >= 1<<48 {
		panic(oob{})
	}
	ae = *(*int64)(unsafe.Add(a, uint64(j+48+base.I64_extend_i32_u(u)&255<<(uint(H)%64))))
	if ae&H == 2 {
		goto a
	}
	aH = ad + 1
	*(*int64)(unsafe.Add(a, uint64(d)+32)) = aH
	bc = u + 1
	*(*uint8)(unsafe.Add(a, uint64(d)+42)) = uint8(bc)
	if ae == 0 {
		ad = aH
		u = bc
		goto O
	}
	af = ae
P:
	if af != 0 {
		i = af
		q = O
		goto L
	}
	if O != 0 {
		ao = O
		goto i
	}
	goto j
J:
	*(*int64)(unsafe.Add(a, uint64(az))) = e
	goto K
k:
	if guarded && uint64(w+base.I64_extend_i32_u(q)<<3) >= m.MaxMem || !guarded && uint64(w+base.I64_extend_i32_u(q)<<3)|(m.MemSize.Load()-uint64(w+base.I64_extend_i32_u(q)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(w+base.I64_extend_i32_u(q)<<3))) = i
	a9 = q + 1
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
		panic(oob{})
	}
	bB = *(*int64)(unsafe.Add(a, uint64(i)))
	if bB&64 != 0 {
		goto Q
	}
	ba = 1
R:
	b6 = *(*int32)(unsafe.Add(a, uint64(o)))
	*(*int32)(unsafe.Add(a, uint64(o))) = ba + b6
	if a9 != 31 {
		O = a9
		goto l
	}
	ao = 31
	goto i
Q:
	if !guarded && uint64(i+120)|(m.MemSize.Load()-uint64(i+120+4)) >= 1<<48 {
		panic(oob{})
	}
	b5 = *(*int32)(unsafe.Add(a, uint64(i+120)))
	ba = b5
	goto R
a:
	m.StepsLeft = b - 1
	bE = Fn15918(m, d+24, ac)
	a = m.M
	b = m.StepsLeft
	af = bE
	goto P
M:
	aG = W
	goto N
x:
	h = aJ
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+1)) >= 1<<48 {
		panic(oob{})
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint64(h))))
	if b8 != 0 {
		goto T
	}
U:
	if !guarded && uint64(h+288)|(m.MemSize.Load()-uint64(h+288+8)) >= 1<<48 {
		panic(oob{})
	}
	aN = *(*int64)(unsafe.Add(a, uint64(h+288)))
	if aN != 0 {
		h = aN
		goto S
	}
	goto y
T:
	if guarded {
		if uint64(h+8) >= m.MaxMem {
			panic(oob{})
		}
	}
	I = h + 8
	r = 0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(a, uint64(I)))
	bF = 0
	bG = m.G0
	l = bG - 16
	m.G0 = l
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+8)) >= 1<<48 {
		panic(oob{})
	}
	bH = int64(base.AtomicRmwXorU64((*uint64)(unsafe.Add(a, uint64(s))), base.Ui64(int64(1))))
	if bH&128 != bF {
		goto W
	}
X:
	m.G0 = l + 16
	aL = 1
	if guarded && uint64(h+304+int64(uint64(r)>>3)&2305843009213693944) >= m.MaxMem || !guarded && uint64(h+304+int64(uint64(r)>>3)&2305843009213693944)|(m.MemSize.Load()-uint64(h+304+int64(uint64(r)>>3)&2305843009213693944+8)) >= 1<<48 {
		panic(oob{})
	}
	bL = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(h+304+int64(uint64(r)>>3)&2305843009213693944))), base.Ui64(aL<<(uint(r)%64))))
	aM = r + aL
	bM = int64(*(*uint8)(unsafe.Add(a, uint64(h))))
	if uint64(aM) < uint64(bM) {
		I = I + 8
		r = aM
		goto V
	}
	goto U
W:
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint64(l))) = s
	aK = int64(uint64(s*7046029254386353131)>>56) * 24
	ag = aK + 1116800
	m.StepsLeft = b - 1
	bI = Fn1365(m, ag)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1238(m, ag, l)
	a = m.M
	b = m.StepsLeft
	J = aK + 1116808
	if guarded && uint64(J) >= m.MaxMem || !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+8)) >= 1<<48 {
		panic(oob{})
	}
	bJ = *(*int64)(unsafe.Add(a, uint64(J)))
	if bJ != J {
		goto Y
	}
Z:
	bK = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(s))), base.Ui64(int64(-129))))
aa:
	m.StepsLeft = b - 1
	Fn1368(m, ag, bI)
	a = m.M
	b = m.StepsLeft
	goto X
Y:
	b9 = *(*int32)(unsafe.Add(a, uint64(l)+12))
	if b9 != 0 {
		goto aa
	}
	goto Z
A:
	if guarded {
		if uint64(g+8) >= m.MaxMem {
			panic(oob{})
		}
	}
	t = 0
	K = g + 8
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+8)) >= 1<<48 {
		panic(oob{})
	}
	aQ = *(*int64)(unsafe.Add(a, uint64(K)))
	if aQ == 0 {
		goto d
	}
	if guarded && uint64(g+304+int64(uint64(t)>>3)&2305843009213693944) >= m.MaxMem || !guarded && uint64(g+304+int64(uint64(t)>>3)&2305843009213693944)|(m.MemSize.Load()-uint64(g+304+int64(uint64(t)>>3)&2305843009213693944+8)) >= 1<<48 {
		panic(oob{})
	}
	bP = *(*int64)(unsafe.Add(a, uint64(g+304+int64(uint64(t)>>3)&2305843009213693944)))
	if int64(uint64(bP)>>(uint(t)%64))&1 == 0 {
		goto d
	}
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+1)) >= 1<<48 {
		panic(oob{})
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint64(f))))
	if guarded && uint64(f+8+base.I64_extend_i32_u(P)&255<<3) >= m.MaxMem || !guarded && uint64(f+8+base.I64_extend_i32_u(P)&255<<3)|(m.MemSize.Load()-uint64(f+8+base.I64_extend_i32_u(P)&255<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f+8+base.I64_extend_i32_u(P)&255<<3))) = aQ
	bd = P + 1
	*(*uint8)(unsafe.Add(a, uint64(f))) = uint8(bd)
	if bd&255 != 31 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn2614(m, f)
	a = m.M
	b = m.StepsLeft
d:
	aR = t + 1
	bQ = int64(*(*uint8)(unsafe.Add(a, uint64(g))))
	if uint64(aR) < uint64(bQ) {
		t = aR
		K = K + 8
		goto ab
	}
	goto B
G:
	if guarded && uint64(p - -64) >= m.MaxMem || !guarded && uint64(p - -64)|(m.MemSize.Load()-uint64(p - -64 + 1)) >= 1<<48 {
		panic(oob{})
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint64(p - -64))))
	ap = ce
	goto H
D:
	aX = c + 528
	aY = c + 504
	aZ = *(*int64)(unsafe.Add(a, uint64(aY)))
	*(*int64)(unsafe.Add(a, uint64(aX))) = aZ
	a0 = c + 592
	bV = *(*int64)(unsafe.Add(a, uint64(a0)))
	*(*int64)(unsafe.Add(a, uint64(a0))) = bV | 131072
	*(*int64)(unsafe.Add(a, uint64(c+456))) = ak + aZ
	bW = *(*int64)(unsafe.Add(a, uint64(aX)))
	bX = *(*int64)(unsafe.Add(a, uint64(aY)))
	X = bW - bX
	a1 = *(*int64)(unsafe.Add(a, uint64(c+464)))
	if uint64(a1) <= uint64(X) {
		goto ac
	}
	bY = *(*int64)(unsafe.Add(a, uint64(c+352)))
	cj = int32(*(*uint8)(unsafe.Add(a, uint64(c+401))))
	al = X
	n = bY
	aq = cj
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+1)) >= 1<<48 {
		panic(oob{})
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint64(n))))
	if uint32(ck) <= uint32(aq) {
		goto ae
	}
	z = n
	B = aq
af:
	if guarded && uint64(z+base.I64_extend_i32_u(B)+256) >= m.MaxMem || !guarded && uint64(z+base.I64_extend_i32_u(B)+256)|(m.MemSize.Load()-uint64(z+base.I64_extend_i32_u(B)+256+1)) >= 1<<48 {
		panic(oob{})
	}
	bZ = int64(*(*uint8)(unsafe.Add(a, uint64(z+base.I64_extend_i32_u(B)+256))))
	N = int64(4096)<<(uint(bZ)%64) + al
	if 262143 < uint64(N-X) {
		Y = N
		goto e
	}
	if uint64(N) < uint64(a1) {
		al = N
		n = z
		aq = B + 1
		goto ad
	}
	Y = N
e:
	*(*int64)(unsafe.Add(a, uint64(c+480))) = Y
	m.StepsLeft = b - 1
	Fn5519(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5520(m, c)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto c
	}
	a3 = c + 588
	bf = 1
	bg = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(a3))), base.Ui32(bf)))
	if bg != bf {
		goto ag
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[8]) {
		panic(oob{})
	}
	b0 = *(*int64)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	cl = Fn564(m, 16, b0, c)
	a = m.M
	b = m.StepsLeft
	if cl != 0 {
		goto c
	}
	a4 = 0
	m.StepsLeft = b - 1
	Fn322(m, 334320, 185, a4, a4)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b
	return
ac:
	Y = X
	goto e
ae:
	if !guarded && uint64(n+288)|(m.MemSize.Load()-uint64(n+288+8)) >= 1<<48 {
		panic(oob{})
	}
	a2 = *(*int64)(unsafe.Add(a, uint64(n+288)))
	if a2 == 0 {
		Y = al
		goto e
	}
	z = a2
	B = 0
	goto af
ag:
	if 0 < bg {
		goto c
	}
	m.StepsLeft = b - 1
	Fn8312(m, a3, 3)
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn8431(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Cz, ar, CA, q8, CB, bC, CC, q9, ra, o, my, rb, rc, N, n8, n9 int64
	var CD, oa, rd, re, rf, ob, oc, g, an, aU, jt, ju, CE, eT, rg, CF int64
	var rh, CG, ri, CH, rj, CI, rk, CJ, rl, CK, rm, c5, mz, rn, mA, aZ int64
	var jv, c6, eU, bD, ro, eV, dP, dQ, dR, a0, CL, jw, dS, CM, jx, dT int64
	var CN, jy, dU, CO, rp, jz, CP, jA, CQ, eW, bE, rq, eX, c7, bF, dV int64
	var aG, CR, jB, dW, CS, jC, dX, CT, jD, dY, CU, jE, dZ, CV, rr, a1 int64
	var aK, aV, od, rs, rt, d0, d1, ru, gd, mB, rv, rw, rx, d2, CW, ry int64
	var jF, oe, mC, ge, mD, bG, CX, of, rz, rA, gf, rB, c8, rC, rD, rE int64
	var og, oh, jG, jH, CY, eY, rF, CZ, rG, C0, rH, C1, rI, C2, rJ, C3 int64
	var rK, C4, rL, oi, d3, eZ, rM, rN, mE, rO, mF, aj, rP, e0, e1, d4 int64
	var ak, e2, e3, e4, e5, rQ, jI, C5, jJ, C6, au, c9, e6, rR, oj, rS int64
	var jK, e7, ok, d5, bq, e8, e9, rT, rU, rV, rW, ol, om, rX, C7, C8 int64
	var rY, on, gg, da, fa, jL, k, br, jM, jN, C9, fb, rZ, Da, r0, Db int64
	var r1, Dc, r2, Dd, r3, De, r4, Df, r5, oo, d6, fc, r6, r7, mG, r8 int64
	var mH, al, r9, fd, fe, d7, am, ff, fg, fh, fi, sa, jO, Dg, jP, Dh int64
	var av, db, fj, sb, op, sc, jQ, fk, oq, d8, bs, fl, fm, sd, se, sf int64
	var sg, or, os, sh, si, Di, sj, aW, jR, Dj, jS, Dk, ot, gh, mI, ou int64
	var Dl, ov, ow, sk, sl, Dm, Dn, Do, Dp, Dq, jT, ao, sm, sn, so, Dr int64
	var ox, sp, sq, sr, oy, mJ, oz, ss, oA, Ds, st, su, Dt, Du, mK, aH int64
	var sv, sw, Dv, oB, sx, sy, sz, oC, jU, sA, sB, Dw, bH, j, ap, mL int64
	var aX, sC, sD, sE, sF, sG, Dx, sH, mM, fn, jV, sI, oD, gi, fo, mN int64
	var fp, sJ, jW, jX, sK, sL, oE, Dy, aL, d9, sM, sN, sO, sP, sQ, sR int64
	var sS, sT, a2, fq, a3, fr, sU, jY, jZ, Dz, aM, ea, sV, sW, sX, sY int64
	var sZ, s0, s1, s2, a4, fs, a5, ft, s3, j0, j1, DA, aN, eb, s4, s5 int64
	var s6, s7, s8, s9, ta, tb, a6, dc, tc, j2, td, te, ec, B, e, DB int64
	var d, DC, tf, tg, aY, th, oF, aq, a7, ab, oG, oH, oI, a8, ti, gj int64
	var gk, oJ, tj, ed, tk, DD, tl, DE, tm, DF, tn, DG, to, DH, tp, DI int64
	var tq, tr, fu, mO, j3, DJ, ts, tt, gl, tu, gm, tv, gn, bI, tw, j4 int64
	var DK, tx, ty, gp, tz, gq, tA, gr, bJ, tB, tC, j5, DL, tD, tE, gs int64
	var tF, gt, tG, mP, j6, ee, tH, bK, fv, fw, dd, tI, gu, oK, oL, oM int64
	var oN, oO, ef, a9, de, aO, df, DM, DN, DO, dg, tJ, tK, tL, gv, tM int64
	var tN, tO, oP, tP, tQ, tR, j7, gw, mQ, tS, tT, gx, tU, gy, tV, bt int64
	var ba, tW, tX, bb, bc, DP, j8, DQ, j9, DR, ka, tY, gz, tZ, gA, t0 int64
	var kb, gB, kc, kd, ke, t1, t2, oQ, t3, oR, oS, gC, oT, eg, t4, t5 int64
	var h, fx, gD, gE, oU, DS, DT, eh, bd, dh, DU, DV, aP, DW, DX, di int64
	var DY, DZ, D0, dj, t6, D1, t7, t8, D2, gF, t9, ua, ub, oV, uc, ud int64
	var ue, kf, fy, mR, D3, oW, gG, D4, kg, D5, oX, kh, D6, uf, D7, oY int64
	var be, bf, D8, oZ, D9, Ea, gH, Eb, ki, Ec, o0, kj, Ed, p, O, gI int64
	var mS, kk, ei, kl, ug, uh, km, kn, ui, o1, uj, uk, ul, o2, o3, P int64
	var Q, gJ, gK, gL, gM, gN, gO, gP, um, un, o4, Ee, Ef, uo, bL, bM int64
	var up, gQ, Eg, Eh, Ei, Ej, uq, ur, mT, fz, ko, us, ut, uu, kp, kq int64
	var o5, uv, uw, ux, o6, o7, R, S, gR, gS, gT, gU, gV, gW, gX, uy int64
	var uz, Ek, uA, gY, aw, gZ, g0, uB, dk, ej, El, Em, En, Eo, uC, bN int64
	var bO, uD, g1, Ep, Eq, Er, Es, uE, uF, uG, mU, o8, uH, uI, r, C int64
	var g2, Et, Eu, bP, bQ, uJ, g3, Ev, Ew, Ex, Ey, uK, uL, g4, fA, g5 int64
	var fB, Ez, kr, EA, EB, mV, uM, uN, ek, bR, ks, kt, EC, uO, uP, ED int64
	var EE, bS, bT, uQ, g6, EF, EG, EH, EI, uR, uS, uT, g7, dl, el, g8 int64
	var EJ, EK, ku, EL, g9, EM, bU, bV, uU, ha, EN, EO, EP, EQ, uV, uW int64
	var uX, mW, o9, uY, uZ, D, s, hb, ER, ES, bW, bX, u0, hc, ET, EU int64
	var EV, EW, u1, u2, hd, fC, he, fD, EX, kv, EY, EZ, mX, u3, u4, em int64
	var bY, kw, kx, E0, u5, u6, E1, E2, bZ, b0, u7, hf, E3, E4, E5, E6 int64
	var u8, u9, ax, aI, ky, va, hg, dm, en, hh, E7, E8, kz, E9, hi, Fa int64
	var b1, b2, vb, hj, Fb, Fc, Fd, Fe, vc, vd, ve, mY, pa, vf, vg, t int64
	var E, hk, Ff, Fg, b3, b4, vh, hl, Fh, Fi, Fj, Fk, vi, vj, hm, fE int64
	var hn, fF, Fl, kA, Fm, Fn, mZ, vk, vl, eo, b5, kB, kC, Fo, vm, vn int64
	var Fp, Fq, b6, b7, vo, ho, Fr, Fs, Ft, Fu, vp, vq, Fv, Fw, Fx, Fy int64
	var Fz, FA, FB, FC, FD, FE, FF, FG, ag, hp, bu, pb, pc, FH, FI, pd int64
	var vr, vs, pe, vt, vu, vv, hq, pf, ep, vw, vx, i, hr, l, q, hs int64
	var m0, kD, eq, kE, vy, vz, kF, kG, vA, pg, vB, vC, vD, ph, pi, T int64
	var U, ht, hu, hv, hw, hx, hy, hz, vE, vF, pj, FJ, FK, vG, b8, b9 int64
	var vH, hA, FL, FM, FN, FO, vI, vJ, m1, fG, kH, vK, vL, vM, kI, kJ int64
	var pk, vN, vO, vP, pl, pm, V, W, hB, hC, hD, hE, hF, hG, hH, vQ int64
	var vR, FP, vS, hI, ay, hJ, hK, vT, dn, er, FQ, FR, FS, FT, vU, ca int64
	var cb, vV, hL, FU, FV, FW, FX, vW, vX, vY, m2, pn, vZ, v0, u, F int64
	var hM, FY, FZ, cc, cd, v1, hN, F0, F1, F2, F3, v2, v3, hO, fH, hP int64
	var fI, F4, kK, F5, F6, m3, v4, v5, es, ce, kL, kM, F7, v6, v7, F8 int64
	var F9, cf, cg, v8, hQ, Ga, Gb, Gc, Gd, v9, wa, wb, hR, do, et, hS int64
	var Ge, Gf, kN, Gg, hT, Gh, ch, ci, wc, hU, Gi, Gj, Gk, Gl, wd, we int64
	var wf, m4, po, wg, wh, G, hV, v, Gm, Gn, cj, ck, wi, hW, Go, Gp int64
	var Gq, Gr, wj, wk, hX, fJ, hY, fK, Gs, kO, Gt, Gu, m5, wl, wm, eu int64
	var cl, kP, kQ, Gv, wn, wo, Gw, Gx, cm, cn, wp, hZ, Gy, Gz, GA, GB int64
	var wq, wr, az, kR, ws, h0, dp, ev, h1, GC, GD, kS, GE, h2, GF, co int64
	var cp, wt, h3, GG, GH, GI, GJ, wu, wv, ww, m6, pp, wx, wy, w, H int64
	var h4, GK, GL, cq, cr, wz, h5, GM, GN, GO, GP, wA, wB, h6, fL, h7 int64
	var fM, GQ, kT, GR, GS, m7, wC, wD, ew, cs, kU, kV, GT, wE, wF, GU int64
	var GV, ct, cu, wG, h8, GW, GX, GY, GZ, wH, wI, G1, G2, G3, G4, G5 int64
	var G6, G7, G8, G9, Ha, Hb, Hc, ah, bv, pq, pr, wJ, wK, Hd, h9, m8 int64
	var ps, m9, na, nb, wL, kW, pt, wM, nc, wN, ac, ad, ae, He, c, wO int64
	var wP, wQ, ex, nd, dq, ia, bg, wR, wS, wT, wU, ne, ib, pu, wV, ey int64
	var wW, Hf, wX, Hg, wY, Hh, wZ, Hi, w0, Hj, w1, Hk, w2, w3, fN, nf int64
	var kX, Hl, w4, ic, w5, id, w6, cv, ie, kY, Hm, w7, ig, w8, ih, w9 int64
	var dr, ng, xa, kZ, Hn, k0, Ho, k1, Hp, ez, xb, n, k2, ii, pv, Hq int64
	var Hr, eA, bh, ds, Hs, Ht, aQ, Hu, Hv, dt, Hw, Hx, Hy, du, xc, Hz int64
	var xd, xe, HA, ij, xf, xg, xh, pw, xi, xj, xk, xl, ai, k3, ik, HB int64
	var aJ, il, HC, k4, HD, px, k5, HE, xm, HF, cw, bi, bj, HG, py, HH int64
	var HI, im, HJ, k6, HK, pz, k7, HL, pA, xn, xo, pB, xp, xq, nh, aA int64
	var xr, dv, eB, HM, HN, k8, HO, in, HP, cx, cy, xs, io, HQ, HR, HS int64
	var HT, xt, xu, xv, ni, pC, xw, xx, xy, x, I, ip, HU, HV, cz, cA int64
	var xz, iq, HW, HX, HY, HZ, xA, xB, ir, fO, is, fP, H0, k9, H1, H2 int64
	var nj, xC, xD, eC, cB, la, lb, H3, xE, xF, H4, H5, cC, cD, xG, it int64
	var H6, H7, H8, H9, xH, xI, af, lc, eD, ld, xJ, xK, le, lf, xL, pD int64
	var xM, xN, xO, pE, pF, X, Y, iu, iv, iw, ix, iy, iz, iA, xP, xQ int64
	var pG, Ia, Ib, xR, cE, cF, xS, iB, Ic, Id, Ie, If, xT, xU, fQ, nk int64
	var lg, xV, xW, lh, xX, li, pH, xY, xZ, x0, pI, pJ, Z, aa, iC, iD int64
	var iE, iF, iG, iH, iI, x1, x2, fR, aB, eE, x3, iJ, dw, eF, Ig, Ih int64
	var Ii, Ij, x4, cG, cH, x5, iK, Ik, Il, Im, In, x6, x7, x8, nl, pK int64
	var x9, ya, yb, y, J, iL, Io, Ip, cI, cJ, yc, iM, Iq, Ir, Is, It int64
	var yd, ye, iN, fS, iO, fT, Iu, lj, Iv, Iw, nm, yf, yg, eG, cK, lk int64
	var ll, Ix, yh, yi, Iy, Iz, cL, cM, yj, iP, IA, IB, IC, ID, yk, yl int64
	var IE, IF, IG, IH, II, IJ, IK, IL, bw, ym, aC, lm, iQ, pL, IM, IN int64
	var eH, bk, dx, IO, IP, aR, IQ, IR, dy, IS, IT, IU, dz, yn, IV, yo int64
	var yp, IW, iR, yq, yr, ys, pM, yt, yu, yv, yw, bx, pN, nn, IX, eI int64
	var iS, IY, ln, IZ, pO, lo, I0, yx, I1, fU, bl, bm, I2, pP, I3, I4 int64
	var iT, I5, lp, I6, pQ, lq, I7, aD, yy, dA, eJ, I8, I9, lr, Ja, iU int64
	var Jb, cN, cO, yz, iV, Jc, Jd, Je, Jf, yA, yB, yC, no, pR, yD, yE int64
	var yF, z, K, iW, Jg, Jh, cP, cQ, yG, iX, Ji, Jj, Jk, Jl, yH, yI int64
	var iY, fV, iZ, fW, Jm, ls, Jn, Jo, np, yJ, yK, eK, cR, lt, lu, Jp int64
	var yL, yM, Jq, Jr, cS, cT, yN, i0, Js, Jt, Ju, Jv, yO, yP, Jw, Jx int64
	var Jy, Jz, by, yQ, bz, yR, pS, pT, pU, pV, pW, JA, JB, JC, nq, i1 int64
	var pX, nr, yS, pY, lv, yT, ns, yU, as, JD, f, JE, yV, yW, nt, pZ int64
	var JF, p0, p1, yX, nu, yY, yZ, y0, fX, y1, nv, i2, p2, y2, eL, y3 int64
	var JG, y4, JH, y5, JI, y6, JJ, y7, JK, y8, JL, y9, za, nw, fY, lw int64
	var JM, zb, i3, zc, i4, zd, i5, cU, lx, JN, ze, i6, zf, i7, zg, nx int64
	var dB, zh, ly, JO, lz, JP, lA, JQ, aE, p3, i8, lB, JR, JS, eM, bn int64
	var dC, JT, JU, aS, JV, JW, dD, JX, JY, JZ, dE, zi, J0, zj, zk, J1 int64
	var i9, zl, zm, zn, p4, zo, zp, zq, zr, p5, bA, ny, J2, eN, ja, J3 int64
	var lC, J4, p6, lD, J5, zs, J6, fZ, bo, bp, J7, p7, J8, J9, jb, Ka int64
	var lE, Kb, p8, lF, Kc, aF, zt, dF, eO, Kd, Ke, lG, Kf, jc, Kg, cV int64
	var cW, zu, jd, Kh, Ki, Kj, Kk, zv, zw, zx, nz, p9, zy, zz, zA, A int64
	var L, je, Kl, Km, cX, cY, zB, jf, Kn, Ko, Kp, Kq, zC, zD, jg, f0 int64
	var jh, f1, Kr, lH, Ks, Kt, nA, zE, zF, eP, cZ, lI, lJ, Ku, zG, zH int64
	var Kv, Kw, c0, c1, zI, ji, Kx, Ky, Kz, KA, zJ, zK, KB, KC, KD, KE int64
	var bB, zL, KF, KG, KH, lK, qa, nB, zM, c2, eQ, eR int64
	var KI, jj, qb, KJ, KK, jk, zN, zO, zP, zQ, lL, nC, KL, KM, qc, KN int32
	var lM, KO, zR, zS, eS, zT, qd, jl, qe, KP, qf, zU, lN, zV, KQ, KR int32
	var zW, KS, KT, zX, KU, KV, zY, KW, KX, qg, zZ, qh, jm, qi, KY, qj int32
	var z0, lO, z1, KZ, K0, z2, K1, K2, z3, K3, K4, z4, K5, K6, z5, K7 int32
	var K8, qk, aT, jn, ql, K9, qm, z6, nD, z7, z8, z9, La, Lb, qn, nE int32
	var qo, Lc, Ld, Aa, Ab, f2, Le, Lf, Lg, Ac, Lh, Ad, Ae, nF, Af, Ag int32
	var Ah, f3, jo, qp, Li, qq, Ai, lP, Aj, Lj, Lk, Ak, Ll, Lm, Al, Ln int32
	var Lo, Am, Lp, Lq, qr, An, qs, c3, Lr, Ls, qt, qu, Lt, Lu, Ao, Ap int32
	var Lv, Lw, Aq, qv, Lx, Ar, As, At, f4, jp, qw, Ly, qx, Au, lQ, Av int32
	var Lz, LA, Aw, LB, LC, Ax, LD, LE, Ay, LF, LG, qy, Az, qz, c4, LH int32
	var LI, qA, qB, LJ, LK, AA, AB, LL, LM, AC, qC, AD, LN, LO, AE, LP int32
	var LQ, LR, LS, LT, qD, LU, LV, LW, qE, AF, LX, LY, LZ, nG, qF, AG int32
	var L0, AH, L3, nH, nI, nJ, AI, L5, L7, AJ, L9, Ma, AK, AL, AM, Mb int32
	var AN, Mc, Md, AO, Me, Mf, AP, AQ, AR, Mg, AS, Mh, Mi, AT, Mj, Mk int32
	var AU, AV, AW, Ml, at, AX, f5, AY, lR, Mm, AZ, nK, A0, A1, A2, A3 int32
	var A4, A5, lS, dG, A6, A7, qG, A8, nL, lT, dH, A9, Ba, qH, Bb, nM int32
	var lU, dI, Bc, Bd, qI, Be, lV, nN, jq, nO, nP, Bf, lW, lX, lY, nQ int32
	var lZ, Bg, Bh, l6, Bi, dJ, Bj, Bk, qJ, Bl, f6, Bm, qK, Bn, Bo, dK int32
	var qL, Bp, Bq, qM, Br, jr, Bs, nR, js, nS, nT, Bt, l7, l8, l9, nU int32
	var ma, Bu, Bv, Bw, mb, Bx, qN, By, Mn, Bz, BA, f7, qO, BB, qP, Mo int32
	var Mp, Mq, Mr, Ms, Mt, Mu, Mv, Mw, Mx, My, Mz, MA, MB, MC, MD, ME int32
	var MF, MG, MH, MI, MJ, MK, ML, MM, MN, MO, MP, MQ, MR, MS, MT, MU int32
	var MV, BC, MW, BD, BE, BF, qQ, MX, MY, MZ, M0, M1, M2, M3, M4, M5 int32
	var M6, M7, M8, M9, Na, Nb, Nc, Nd, Ne, Nf, Ng, Nh, Ni, Nj, Nk, Nl int32
	var Nm, Nn, No, Np, Nq, Nr, Ns, Nt, Nu, BG, Nv, BH, Nw, BI, BJ, BK int32
	var BL, mc, dL, BM, BN, qR, BO, nV, md, dM, BP, BQ, qS, BR, nW, me int32
	var f8, BS, qT, mf, nX, nY, BT, mg, mh, mi, nZ, mj, BU, BV, BW, mk int32
	var BX, qU, BY, Nx, BZ, B0, f9, qV, B1, qW, Ny, Nz, NA, NB, NC, ND int32
	var NE, NF, NG, NH, NI, NJ, NK, NL, NM, NN, NO, NP, NQ, NR, NS, NT int32
	var NU, NV, NW, NX, NY, NZ, B2, qX, n0, n1, B3, ml, mm, mn, n2, mo int32
	var B4, B5, B6, mp, B7, qY, B8, N0, B9, Ca, ga, qZ, Cb, q0, N1, N2 int32
	var N3, N4, N5, Cc, Cd, N6, N7, N8, Ce, Cf, Cg, Ch, mq, dN, Ci, Cj int32
	var q1, Ck, n3, mr, dO, Cl, Cm, q2, Cn, n4, ms, gb, Co, q3, q4, n5 int32
	var n6, Cp, mt, mu, mv, n7, mw, Cq, Cr, Cs, mx, Ct, q5, Cu, N9, Cv int32
	var Cw, gc, q6, Cx, q7, Oa, Ob, Oc, Od, Oe, Cy, Of int32
	Cz = m.G0
	ar = Cz - 16
	m.G0 = ar
	if guarded && uint64(l0+30168) >= m.MaxMem || !guarded && uint64(l0+30168)|(m.MemSize.Load()-uint64(l0+30168+4)) >= 1<<48 {
		panic(oob{})
	}
	KI = *(*int32)(unsafe.Add(a, uint64(l0+30168)))
	if KI != 0 {
		goto bi
	}
	q8 = 131072
bj:
	if uint64(q8) < uint64(l4) {
		eQ = -72
		eR = ar
		goto s
	}
	if uint64(l4) < 2 {
		j = ar
		ap = -20
		goto e
	}
	if guarded && uint64(l3) >= m.MaxMem || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+1)) >= 1<<48 {
		panic(oob{})
	}
	jj = int32(*(*uint8)(unsafe.Add(a, uint64(l3))))
	qb = jj & 3
	KJ = *(*int32)(unsafe.Add(a, uint64(l0+30168)))
	if KJ != 0 {
		goto bk
	}
	bC = 131072
bl:
	switch qb - 1 {
	case 0:
		goto bm
	case 1:
		goto W
	case 2:
		goto bn
	default:
	}
	switch int32(uint32(jj)>>2)&3 - 1 {
	case 0:
		goto bo
	default:
	case 2:
		goto bp
	}
	jT = 1
	ao = base.I64_extend_i32_u(int32(uint32(jj) >> 3))
X:
	sm = -70
	sn = 0
	if base.B2i32(l1 == sn)&base.B2i32(ao != sn) != 0 {
		bH = sm
		goto f
	}
	if uint64(bC) < uint64(ao) {
		j = ar
		ap = -20
		goto e
	}
	if uint64(l2) < uint64(ao) {
		bH = sm
		goto f
	}
	if uint64(bC) < uint64(l2) {
		goto bq
	}
	so = l2
br:
	LT = *(*int32)(unsafe.Add(a, uint64(l0+30168)))
	if LT != 0 {
		goto bs
	}
	ox = 131072
bt:
	if l5 != 0 {
		goto Y
	}
	if uint64(l2) <= uint64(ao+ox - -64) {
		goto Y
	}
	sp = l1 + ox + 32
	if !guarded && uint64(l0+30344)|(m.MemSize.Load()-uint64(l0+30344+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+30344))) = sp
	qD = 1
	oy = sp + ao
Z:
	if !guarded && uint64(l0+30360)|(m.MemSize.Load()-uint64(l0+30360+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0+30360))) = qD
	*(*int64)(unsafe.Add(a, uint64(l0+30352))) = oy
	mJ = ao + jT
	if uint64(l4) < uint64(mJ+32) {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint64(l0+30360))) = 0
	if guarded && uint64(l0+30144) >= m.MaxMem || !guarded && uint64(l0+30144)|(m.MemSize.Load()-uint64(l0+30144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+30144))) = ao
	st = l3 + jT
	if guarded && uint64(l0+30112) >= m.MaxMem || !guarded && uint64(l0+30112)|(m.MemSize.Load()-uint64(l0+30112+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+30112))) = st
	*(*int64)(unsafe.Add(a, uint64(l0+30352))) = ao + st
	j = ar
	ap = mJ
e:
	if 18446744073709551496 < uint64(ap) {
		eQ = ap
		eR = j
		goto s
	}
	mL = l4 - ap
	aX = l3 + ap
	LZ = *(*int32)(unsafe.Add(a, uint64(l0+30168)))
	if LZ != 0 {
		goto bv
	}
	sE = 131072
	if uint64(sE) <= uint64(l2) {
		goto bw
	}
	sF = l2
bx:
	sG = sF
by:
	if !guarded && uint64(l0+30196)|(m.MemSize.Load()-uint64(l0+30196+4)) >= 1<<48 {
		panic(oob{})
	}
	nG = *(*int32)(unsafe.Add(a, uint64(l0+30196)))
	if guarded && uint64(l0+29904) >= m.MaxMem || !guarded && uint64(l0+29904)|(m.MemSize.Load()-uint64(l0+29904+8)) >= 1<<48 {
		panic(oob{})
	}
	Dx = *(*int64)(unsafe.Add(a, uint64(l0+29904)))
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(j)+12)) = 0
	sH = j + 12
	mM = -72
	if mL == 0 {
		dc = mM
		goto o
	}
	fn = mL + aX
	jV = aX + 1
	if guarded && uint64(aX) >= m.MaxMem || !guarded && uint64(aX)|(m.MemSize.Load()-uint64(aX+1)) >= 1<<48 {
		panic(oob{})
	}
	qF = int32(*(*uint8)(unsafe.Add(a, uint64(aX))))
	AG = base.I32_extend8_s(qF)
	if AG < 0 {
		goto bz
	}
	oD = jV
	nH = qF
bA:
	*(*int32)(unsafe.Add(a, uint64(sH))) = nH
	if nH == 0 {
		goto bB
	}
	gi = oD
	nI = nH
bC:
	fo = gi + 1
	if uint64(fn) < uint64(fo) {
		dc = mM
		goto o
	}
	mN = -20
	if guarded && uint64(gi) >= m.MaxMem || !guarded && uint64(gi)|(m.MemSize.Load()-uint64(gi+1)) >= 1<<48 {
		panic(oob{})
	}
	nJ = int32(*(*uint8)(unsafe.Add(a, uint64(gi))))
	if nJ&3 != 0 {
		dc = mN
		goto o
	}
	fp = l0 + 32
	AI = 35
	sJ = fn - fo
	jW = 514992
	jX = 515136
	sK = l0 + 30004
	L5 = *(*int32)(unsafe.Add(a, uint64(sK)))
	sL = l0 + 30196
	L7 = *(*int32)(unsafe.Add(a, uint64(sL)))
	oE = l0 + 27324
	Dy = m.G0
	aL = Dy - 128
	m.G0 = aL
	if guarded && uint64(aL) >= m.MaxMem || !guarded && uint64(aL)|(m.MemSize.Load()-uint64(aL+128)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aL)+124)) = AI
	switch int32(uint32(nJ)>>6) - 1 {
	case 0:
		goto bD
	case 1:
		goto bE
	case 2:
		goto bF
	default:
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0))) = 515184
	a2 = 0
g:
	m.G0 = aL + 128
	if 18446744073709551496 < uint64(a2) {
		dc = mN
		goto o
	}
	fq = l0 + 4136
	a3 = l0 + 16
	AN = 31
	fr = fo + a2
	sU = fn - fr
	jY = 515712
	jZ = 515840
	Mc = *(*int32)(unsafe.Add(a, uint64(sK)))
	Md = *(*int32)(unsafe.Add(a, uint64(sL)))
	Dz = m.G0
	aM = Dz - 128
	m.G0 = aM
	if guarded && uint64(aM) >= m.MaxMem || !guarded && uint64(aM)|(m.MemSize.Load()-uint64(aM+128)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aM)+124)) = AN
	switch int32(uint32(nJ)>>4)&3 - 1 {
	case 0:
		goto bG
	case 1:
		goto bH
	case 2:
		goto bI
	default:
	}
	if guarded && uint64(a3) >= m.MaxMem || !guarded && uint64(a3)|(m.MemSize.Load()-uint64(a3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a3))) = 515872
	a4 = 0
h:
	m.G0 = aM + 128
	if 18446744073709551496 < uint64(a4) {
		dc = mN
		goto o
	}
	fs = l0 + 6192
	a5 = l0 + 8
	AS = 52
	ft = a4 + fr
	s3 = fn - ft
	j0 = 516144
	j1 = 516368
	Mh = *(*int32)(unsafe.Add(a, uint64(l0+30004)))
	Mi = *(*int32)(unsafe.Add(a, uint64(l0+30196)))
	DA = m.G0
	aN = DA - 128
	m.G0 = aN
	if guarded && uint64(aN) >= m.MaxMem || !guarded && uint64(aN)|(m.MemSize.Load()-uint64(aN+128)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aN)+124)) = AS
	switch int32(uint32(nJ)>>2)&3 - 1 {
	case 0:
		goto bJ
	case 1:
		goto bK
	case 2:
		goto bL
	default:
	}
	if guarded && uint64(a5) >= m.MaxMem || !guarded && uint64(a5)|(m.MemSize.Load()-uint64(a5+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a5))) = 516432
	a6 = 0
i:
	m.G0 = aN + 128
	if 18446744073709551496 < uint64(a6) {
		dc = mN
		goto o
	}
	dc = a6 + ft - aX
o:
	j2 = dc
bM:
	if 18446744073709551496 < uint64(j2) {
		goto bN
	}
	td = -70
	if 18446744073708503039 < uint64(l1) {
		eQ = td
		eR = j
		goto s
	}
	te = 0
	at = *(*int32)(unsafe.Add(a, uint64(j)+12))
	if (base.B2i32(l1 == te)|base.B2i32(l2 == te))&base.B2i32(0 < at) != 0 {
		eQ = td
		eR = j
		goto s
	}
	if nG != 0 {
		nK = nG
		goto I
	}
	if uint64(l1+sG-Dx) < 16777217 {
		nK = nG
		goto I
	}
	if at < 9 {
		nK = nG
		goto I
	}
	if guarded && uint64(l0+16) >= m.MaxMem || !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	ec = *(*int64)(unsafe.Add(a, uint64(l0+16)))
	if guarded && uint64(ec+4) >= m.MaxMem || !guarded && uint64(ec+4)|(m.MemSize.Load()-uint64(ec+4+4)) >= 1<<48 {
		panic(oob{})
	}
	AX = *(*int32)(unsafe.Add(a, uint64(ec+4)))
	f5 = 1
	AY = 0
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lR = 1
	if guarded && uint64(ec+base.I64_extend_i32_u(f5-lR)<<3+10) >= m.MaxMem || !guarded && uint64(ec+base.I64_extend_i32_u(f5-lR)<<3+10)|(m.MemSize.Load()-uint64(ec+base.I64_extend_i32_u(f5-lR)<<3+10+1)) >= 1<<48 {
		panic(oob{})
	}
	Mm = int32(*(*uint8)(unsafe.Add(a, uint64(ec+base.I64_extend_i32_u(f5-lR)<<3+10))))
	AZ = AY + base.B2i32(22 < uint32(Mm))
	if int32(uint32(f5)>>(uint(AX)%32)) == 0 {
		f5 = f5 + lR
		AY = AZ
		goto bO
	}
	nK = base.B2i32(6 < uint32(AZ<<(uint(8-AX)%32)))
I:
	B = mL - j2
	e = j2 + aX
	*(*int32)(unsafe.Add(a, uint64(l0+30196))) = 0
	if nK != 0 {
		goto bP
	}
	if !guarded && uint64(l0+30360)|(m.MemSize.Load()-uint64(l0+30360+4)) >= 1<<48 {
		panic(oob{})
	}
	Nw = *(*int32)(unsafe.Add(a, uint64(l0+30360)))
	if Nw == 2 {
		goto bQ
	}
	JD = m.G0
	f = JD - 176
	m.G0 = f
	N8 = *(*int32)(unsafe.Add(a, uint64(l0+30360)))
	if N8 != 0 {
		goto bR
	}
	yV = 0
	if yV < l2 {
		goto bS
	}
	yW = yV
bT:
	nt = l1 + yW
bU:
	pZ = *(*int64)(unsafe.Add(a, uint64(l0+30112)))
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+152)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f)+144)) = pZ
	JF = *(*int64)(unsafe.Add(a, uint64(l0+30144)))
	p0 = pZ + JF
	if at != 0 {
		goto bV
	}
	lK = l1
	qa = pZ
bW:
	nB = p0 - qa
	if uint64(nt-lK) < uint64(nB) {
		c2 = -70
		goto k
	}
	if lK == 0 {
		goto bX
	}
	if nB != 0 {
		goto bY
	}
bZ:
	zM = lK + nB
b0:
	c2 = zM - l1
k:
	m.G0 = f + 176
	eQ = c2
	eR = j
s:
	m.G0 = eR + 16
	m.StepsLeft = b
	return eQ
bi:
	if guarded && uint64(l0+29944) >= m.MaxMem || !guarded && uint64(l0+29944)|(m.MemSize.Load()-uint64(l0+29944+4)) >= 1<<48 {
		panic(oob{})
	}
	CA = int64(*(*uint32)(unsafe.Add(a, uint64(l0+29944))))
	q8 = CA
	goto bj
bk:
	if guarded && uint64(l0+29944) >= m.MaxMem || !guarded && uint64(l0+29944)|(m.MemSize.Load()-uint64(l0+29944+4)) >= 1<<48 {
		panic(oob{})
	}
	CB = int64(*(*uint32)(unsafe.Add(a, uint64(l0+29944))))
	bC = CB
	goto bl
f:
	j = ar
	ap = bH
	goto e
bm:
	switch int32(uint32(jj)>>2)&3 - 1 {
	case 0:
		goto b1
	default:
	case 2:
		goto b2
	}
	mK = 1
	aH = base.I64_extend_i32_u(int32(uint32(jj) >> 3))
aa:
	sv = 0
	if base.B2i32(l1 == sv)&base.B2i32(aH != sv) != 0 {
		bH = -70
		goto f
	}
	if uint64(bC) < uint64(aH) {
		bH = -20
		goto f
	}
	if uint64(l2) < uint64(aH) {
		bH = -70
		goto f
	}
	if uint64(bC) < uint64(l2) {
		goto b3
	}
	sw = l2
b4:
	LW = *(*int32)(unsafe.Add(a, uint64(l0+30168)))
	if LW != 0 {
		goto b5
	}
	oB = 131072
b6:
	if l5 != 0 {
		goto ab
	}
	if uint64(l2) <= uint64(aH+oB - -64) {
		goto ab
	}
	sx = l1 + oB + 32
	if !guarded && uint64(l0+30344)|(m.MemSize.Load()-uint64(l0+30344+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+30344))) = sx
	qE = 1
	oC = sx + aH
ac:
	if !guarded && uint64(l0+30360)|(m.MemSize.Load()-uint64(l0+30360+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0+30360))) = qE
	*(*int64)(unsafe.Add(a, uint64(l0+30352))) = oC
	jU = mK + l3
	if guarded && uint64(jU) >= m.MaxMem || !guarded && uint64(jU)|(m.MemSize.Load()-uint64(jU+1)) >= 1<<48 {
		panic(oob{})
	}
	AF = int32(*(*uint8)(unsafe.Add(a, uint64(jU))))
	sA = *(*int64)(unsafe.Add(a, uint64(l0+30344)))
	LX = *(*int32)(unsafe.Add(a, uint64(l0+30360)))
	if LX == 2 {
		goto b7
	}
	if aH == 0 {
		goto ad
	}
	base.MemoryFill64(m, sA, AF, aH)
ad:
	if guarded && uint64(l0+30144) >= m.MaxMem || !guarded && uint64(l0+30144)|(m.MemSize.Load()-uint64(l0+30144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+30144))) = aH
	Dw = *(*int64)(unsafe.Add(a, uint64(l0+30344)))
	if guarded && uint64(l0+30112) >= m.MaxMem || !guarded && uint64(l0+30112)|(m.MemSize.Load()-uint64(l0+30112+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+30112))) = Dw
	bH = mK + 1
	goto f
W:
	if uint64(l4) < 5 {
		j = ar
		ap = -20
		goto e
	}
	if !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+4)) >= 1<<48 {
		panic(oob{})
	}
	jk = *(*int32)(unsafe.Add(a, uint64(l3)))
	zN = 2
	zO = int32(uint32(jj)>>(uint(zN)%32)) & 3
	switch zO - zN {
	case 0:
		goto b8
	case 1:
		goto b9
	default:
	}
	zP = 1023
	o = base.I64_extend_i32_u(int32(uint32(jk)>>14) & zP)
	my = 3
	lL = int32(uint32(jk)>>4) & zP
	nC = base.B2i32(zO != 0)
ca:
	if !guarded && uint64(l0+30220)|(m.MemSize.Load()-uint64(l0+30220+4)) >= 1<<48 {
		panic(oob{})
	}
	KL = *(*int32)(unsafe.Add(a, uint64(l0+30220)))
	rb = -70
	if lL != 0 {
		goto cb
	}
	rc = 1
cc:
	if rc == 0 {
		bH = rb
		goto f
	}
	N = base.I64_extend_i32_u(lL)
	if uint64(bC) < uint64(N) {
		j = ar
		ap = -20
		goto e
	}
	if base.B2i32(uint32(lL) < 6)&nC != 0 {
		j = ar
		ap = -24
		goto e
	}
	n8 = o + my
	if uint64(l4) < uint64(n8) {
		j = ar
		ap = -20
		goto e
	}
	if uint64(bC) < uint64(l2) {
		goto cd
	}
	n9 = l2
ce:
	if uint64(n9) < uint64(N) {
		bH = rb
		goto f
	}
	KM = *(*int32)(unsafe.Add(a, uint64(l0+30168)))
	if KM != 0 {
		goto cf
	}
	oa = 131072
cg:
	if l5 != 0 {
		goto ae
	}
	if uint64(l2) <= uint64(N+oa - -64) {
		goto ae
	}
	rd = l1 + oa + 32
	if !guarded && uint64(l0+30344)|(m.MemSize.Load()-uint64(l0+30344+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+30344))) = rd
	qc = 1
	ob = rd + N
af:
	if !guarded && uint64(l0+30360)|(m.MemSize.Load()-uint64(l0+30360+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0+30360))) = qc
	*(*int64)(unsafe.Add(a, uint64(l0+30352))) = ob
	KN = *(*int32)(unsafe.Add(a, uint64(l0+30196)))
	if KN == 0 {
		goto J
	}
	if uint32(lL) < 769 {
		goto J
	}
	oc = 0
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 16323 < uint64(oc) {
		goto J
	}
	oc = oc + 512
	goto ch
bn:
	if guarded && uint64(l0+30000) >= m.MaxMem || !guarded && uint64(l0+30000)|(m.MemSize.Load()-uint64(l0+30000+4)) >= 1<<48 {
		panic(oob{})
	}
	KK = *(*int32)(unsafe.Add(a, uint64(l0+30000)))
	if KK != 0 {
		goto W
	}
	j = ar
	ap = -30
	goto e
ag:
	o = ra
	my = q9
	lL = zQ
	nC = 1
	goto ca
b9:
	if !guarded && uint64(l3+4)|(m.MemSize.Load()-uint64(l3+4+1)) >= 1<<48 {
		panic(oob{})
	}
	CC = int64(*(*uint8)(unsafe.Add(a, uint64(l3+4))))
	q9 = 5
	zQ = int32(uint32(jk)>>4) & 262143
	ra = base.I64_extend_i32_u(int32(uint32(jk)>>22)) | CC<<10
	goto ag
b8:
	q9 = 4
	zQ = int32(uint32(jk)>>4) & 16383
	ra = base.I64_extend_i32_u(int32(uint32(jk) >> 18))
	goto ag
cb:
	rc = l1
	goto cc
cd:
	n9 = bC
	goto ce
cf:
	if guarded && uint64(l0+29944) >= m.MaxMem || !guarded && uint64(l0+29944)|(m.MemSize.Load()-uint64(l0+29944+4)) >= 1<<48 {
		panic(oob{})
	}
	CD = int64(*(*uint32)(unsafe.Add(a, uint64(l0+29944))))
	oa = CD
	goto cg
ae:
	if !(uint64(N) <= 65536) {
		rf = l1 + n9
		if !guarded && uint64(l0+30344)|(m.MemSize.Load()-uint64(l0+30344+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(l0+30344))) = rf - N
		qc = 2
		ob = rf
		goto af
	}
	re = l0 + 30364
	if !guarded && uint64(l0+30344)|(m.MemSize.Load()-uint64(l0+30344+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+30344))) = re
	qc = 0
	ob = re + N
	goto af
J:
	if KL != 0 {
		goto ci
	}
	lM = 0
cj:
	if qb == 3 {
		goto ck
	}
	on = l0 + 27324
	gg = l3 + my
	da = l0 + 10296
	fa = *(*int64)(unsafe.Add(a, uint64(l0+30344)))
	if nC == 0 {
		goto cl
	}
	if N == 0 {
		gh = -70
		goto v
	}
	if o == 0 {
		gh = -20
		goto v
	}
	AD = base.I32_wrap_i64(int64(uint64(N) >> 8))
	if uint64(o) < uint64(N) {
		goto cm
	}
	sj = 15
cn:
	aW = sj << 4
	if guarded && uint64(aW+513996) >= m.MaxMem || !guarded && uint64(aW+513996)|(m.MemSize.Load()-uint64(aW+513996+4)) >= 1<<48 {
		panic(oob{})
	}
	LN = *(*int32)(unsafe.Add(a, uint64(aW+513996)))
	if guarded && uint64(aW+513992) >= m.MaxMem || !guarded && uint64(aW+513992)|(m.MemSize.Load()-uint64(aW+513992+4)) >= 1<<48 {
		panic(oob{})
	}
	LO = *(*int32)(unsafe.Add(a, uint64(aW+513992)))
	AE = AD*LN + LO
	if guarded && uint64(aW+513984) >= m.MaxMem || !guarded && uint64(aW+513984)|(m.MemSize.Load()-uint64(aW+513984+4)) >= 1<<48 {
		panic(oob{})
	}
	LP = *(*int32)(unsafe.Add(a, uint64(aW+513984)))
	LQ = *(*int32)(unsafe.Add(a, uint64(aW+513988)))
	if uint32(int32(uint32(AE)>>5)+AE) < uint32(LP+LQ*AD) {
		goto co
	}
	m.StepsLeft = b - 1
	jS = Fn8409(m, da, gg, o, on)
	a = m.M
	b = m.StepsLeft
	if 18446744073709551496 < uint64(jS) {
		ot = jS
		goto ah
	}
	if uint64(o) <= uint64(jS) {
		gh = -72
		goto v
	}
	m.StepsLeft = b - 1
	Dk = Fn8414(m, fa, N, gg+jS, o-jS, da, lM)
	a = m.M
	b = m.StepsLeft
	ot = Dk
ah:
	gh = ot
v:
	mI = gh
K:
	LR = *(*int32)(unsafe.Add(a, uint64(l0+30360)))
	if LR == 2 {
		goto cp
	}
cq:
	if 18446744073709551496 < uint64(mI) {
		bH = -20
		goto f
	}
	if guarded && uint64(l0+30144) >= m.MaxMem || !guarded && uint64(l0+30144)|(m.MemSize.Load()-uint64(l0+30144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+30144))) = N
	if guarded && uint64(l0+30000) >= m.MaxMem || !guarded && uint64(l0+30000)|(m.MemSize.Load()-uint64(l0+30000+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0+30000))) = 1
	Do = *(*int64)(unsafe.Add(a, uint64(l0+30344)))
	*(*int64)(unsafe.Add(a, uint64(l0+30112))) = Do
	if qb != 2 {
		j = ar
		ap = n8
		goto e
	}
	if guarded && uint64(l0+24) >= m.MaxMem || !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+24))) = l0 + 10296
	j = ar
	ap = n8
	goto e
ci:
	lM = 16
	goto cj
ck:
	g = l3 + my
	if guarded && uint64(l0+24) >= m.MaxMem || !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	an = *(*int64)(unsafe.Add(a, uint64(l0+24)))
	aU = *(*int64)(unsafe.Add(a, uint64(l0+30344)))
	if nC == 0 {
		goto cr
	}
	if guarded && uint64(an) >= m.MaxMem || !guarded && uint64(an)|(m.MemSize.Load()-uint64(an+2)) >= 1<<48 {
		panic(oob{})
	}
	Lx = int32(*(*uint8)(unsafe.Add(a, uint64(an)+1)))
	if Lx != 0 {
		goto cs
	}
	m.StepsLeft = b - 1
	C8 = Fn8414(m, aU, N, g, o, an, lM)
	a = m.M
	b = m.StepsLeft
	rY = C8
ct:
	mI = rY
	goto K
cr:
	if guarded && uint64(an) >= m.MaxMem || !guarded && uint64(an)|(m.MemSize.Load()-uint64(an+2)) >= 1<<48 {
		panic(oob{})
	}
	KO = int32(*(*uint8)(unsafe.Add(a, uint64(an)+1)))
	if KO != 0 {
		goto cu
	}
	if o == 0 {
		goto cv
	}
	if !guarded && uint64(an)|(m.MemSize.Load()-uint64(an+4)) >= 1<<48 {
		panic(oob{})
	}
	Af = int32(*(*uint16)(unsafe.Add(a, uint64(an)+2)))
	if 8 <= uint64(o) {
		goto cw
	}
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+1)) >= 1<<48 {
		panic(oob{})
	}
	eY = int64(*(*uint8)(unsafe.Add(a, uint64(g))))
	rF = o - 2
	if uint64(rF) <= 5 {
		goto cx
	}
	rL = eY
cy:
	if guarded && uint64(g+o-1) >= m.MaxMem || !guarded && uint64(g+o-1)|(m.MemSize.Load()-uint64(g+o-1+1)) >= 1<<48 {
		panic(oob{})
	}
	Ah = int32(*(*uint8)(unsafe.Add(a, uint64(g+o-1))))
	if Ah == 0 {
		goto cz
	}
	oi = rL
	d3 = g
	f3 = base.I32_clz(Ah) - base.I32_wrap_i64(o)<<3 + 41
cA:
	eZ = an + 4
	rM = 0
	if rM < N {
		goto cB
	}
	rN = rM
cC:
	mE = aU + rN
	rO = g + 8
	if 4 <= N {
		goto cD
	}
	if uint64(rO) <= uint64(d3) {
		goto cE
	}
	if g == d3 {
		goto cF
	}
	An = int32(uint32(f3) >> 3)
	if uint64(d3-base.I64_extend_i32_u(An)) < uint64(g) {
		goto cG
	}
	qs = An
cH:
	jJ = d3 - base.I64_extend_i32_u(qs)
	if guarded && uint64(jJ) >= m.MaxMem || !guarded && uint64(jJ)|(m.MemSize.Load()-uint64(jJ+8)) >= 1<<48 {
		panic(oob{})
	}
	C6 = *(*int64)(unsafe.Add(a, uint64(jJ)))
	au = aU
	c3 = f3 - qs<<3
	c9 = C6
	e6 = jJ
t:
	if uint64(mE) <= uint64(au) {
		qv = c3
		goto ai
	}
	rR = 1
	oj = base.I64_extend_i32_u((0 - Af) & 63)
	rS = mE - au
	if base.I32_wrap_i64(rS&rR) != 0 {
		goto cI
	}
	ok = au
	qt = c3
cJ:
	if au+rR == mE {
		qv = qt
		goto ai
	}
	if guarded {
		if uint64(ok) >= m.MaxMem {
			panic(oob{})
		}
	}
	d5 = ok
	qu = qt
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = 1
	e8 = eZ + int64(uint64(c9<<(uint(base.I64_extend_i32_u(qu))%64))>>(uint(oj)%64))<<(uint(bq)%64)
	if guarded && uint64(e8) >= m.MaxMem || !guarded && uint64(e8)|(m.MemSize.Load()-uint64(e8+1)) >= 1<<48 {
		panic(oob{})
	}
	Lt = int32(*(*uint8)(unsafe.Add(a, uint64(e8))))
	if !guarded && uint64(e8+bq)|(m.MemSize.Load()-uint64(e8+bq+1)) >= 1<<48 {
		panic(oob{})
	}
	Lu = int32(*(*uint8)(unsafe.Add(a, uint64(e8+bq))))
	if !guarded && uint64(d5)|(m.MemSize.Load()-uint64(d5+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d5))) = uint8(Lu)
	Ao = 255
	Ap = qu + Lt&Ao
	e9 = eZ + int64(uint64(c9<<(uint(base.I64_extend_i32_u(Ap))%64))>>(uint(oj)%64))<<(uint(bq)%64)
	if guarded && uint64(e9) >= m.MaxMem || !guarded && uint64(e9)|(m.MemSize.Load()-uint64(e9+1)) >= 1<<48 {
		panic(oob{})
	}
	Lv = int32(*(*uint8)(unsafe.Add(a, uint64(e9))))
	if !guarded && uint64(e9+bq)|(m.MemSize.Load()-uint64(e9+bq+1)) >= 1<<48 {
		panic(oob{})
	}
	Lw = int32(*(*uint8)(unsafe.Add(a, uint64(e9+bq))))
	if !guarded && uint64(d5+bq)|(m.MemSize.Load()-uint64(d5+bq+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d5+bq))) = uint8(Lw)
	Aq = Ap + Lv&Ao
	rT = d5 + 2
	if rT != au+rS {
		d5 = rT
		qu = Aq
		goto cK
	}
	qv = Aq
ai:
	rU = -20
	if qv != 64 {
		goto cL
	}
	rV = N
cM:
	if g != e6 {
		goto cN
	}
	rW = rV
cO:
	ol = rW
aj:
	om = ol
ak:
	rX = om
cP:
	mI = rX
	goto K
cu:
	if o == 0 {
		oh = -72
		goto al
	}
	if 8 <= uint64(o) {
		goto cQ
	}
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+1)) >= 1<<48 {
		panic(oob{})
	}
	eT = int64(*(*uint8)(unsafe.Add(a, uint64(g))))
	rg = o - 2
	if uint64(rg) <= 5 {
		goto cR
	}
	rm = eT
cS:
	if guarded && uint64(o+g-1) >= m.MaxMem || !guarded && uint64(o+g-1)|(m.MemSize.Load()-uint64(o+g-1+1)) >= 1<<48 {
		panic(oob{})
	}
	zS = int32(*(*uint8)(unsafe.Add(a, uint64(o+g-1))))
	if zS == 0 {
		oh = -20
		goto al
	}
	eS = base.I32_clz(zS) - base.I32_wrap_i64(o)<<3 + 41
	c5 = g
	mz = rm
cT:
	rn = 8
	mA = g + rn
	aZ = an + 4
	if !guarded && uint64(an)|(m.MemSize.Load()-uint64(an+4)) >= 1<<48 {
		panic(oob{})
	}
	zT = *(*int32)(unsafe.Add(a, uint64(an)))
	qd = int32(uint32(zT) >> 16)
	jv = N + aU
	if uint64(rn) <= uint64(N) {
		goto cU
	}
	if uint64(mA) <= uint64(c5) {
		goto cV
	}
	if c5 == g {
		goto cW
	}
	zZ = int32(uint32(eS) >> 3)
	if uint64(c5-base.I64_extend_i32_u(zZ)) < uint64(g) {
		goto cX
	}
	qh = zZ
cY:
	jA = c5 - base.I64_extend_i32_u(qh)
	if guarded && uint64(jA) >= m.MaxMem || !guarded && uint64(jA)|(m.MemSize.Load()-uint64(jA+8)) >= 1<<48 {
		panic(oob{})
	}
	CQ = *(*int64)(unsafe.Add(a, uint64(jA)))
	aT = eS - qh<<3
	a1 = jA
	aK = aU
	aV = CQ
j:
	if 2 <= uint64(jv-aK) {
		goto cZ
	}
	f2 = aT
	rA = a1
	gf = aK
	rB = aV
c0:
	if uint64(jv) <= uint64(gf) {
		nF = f2
		goto L
	}
	c8 = aZ + int64(uint64(rB<<(uint(base.I64_extend_i32_u(f2))%64))>>(uint(base.I64_extend_i32_u(0-qd))%64))<<2
	if guarded && uint64(c8) >= m.MaxMem || !guarded && uint64(c8)|(m.MemSize.Load()-uint64(c8+1)) >= 1<<48 {
		panic(oob{})
	}
	Le = int32(*(*uint8)(unsafe.Add(a, uint64(c8))))
	if guarded && uint64(gf) >= m.MaxMem || !guarded && uint64(gf)|(m.MemSize.Load()-uint64(gf+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(gf))) = uint8(Le)
	if !guarded && uint64(c8+3)|(m.MemSize.Load()-uint64(c8+3+1)) >= 1<<48 {
		panic(oob{})
	}
	Lf = int32(*(*uint8)(unsafe.Add(a, uint64(c8+3))))
	if Lf == 1 {
		goto c1
	}
	if 63 < uint32(f2) {
		nF = f2
		goto L
	}
	Ac = 64
	Lh = int32(*(*uint8)(unsafe.Add(a, uint64(c8+2))))
	Ad = f2 + Lh
	if uint32(Ac) <= uint32(Ad) {
		goto c2
	}
	Ae = Ad
c3:
	nF = Ae
L:
	rC = -20
	if nF != 64 {
		goto c4
	}
	rD = N
c5:
	if rA != g {
		goto c6
	}
	rE = rD
c7:
	og = rE
am:
	oh = og
al:
	rX = oh
	goto cP
cQ:
	jt = o + g
	if guarded && uint64(jt-1) >= m.MaxMem || !guarded && uint64(jt-1)|(m.MemSize.Load()-uint64(jt-1+1)) >= 1<<48 {
		panic(oob{})
	}
	zR = int32(*(*uint8)(unsafe.Add(a, uint64(jt-1))))
	if zR == 0 {
		og = -1
		goto am
	}
	if 18446744073709551496 < uint64(o) {
		og = o
		goto am
	}
	ju = jt - 8
	if guarded && uint64(ju) >= m.MaxMem || !guarded && uint64(ju)|(m.MemSize.Load()-uint64(ju+8)) >= 1<<48 {
		panic(oob{})
	}
	CE = *(*int64)(unsafe.Add(a, uint64(ju)))
	eS = 8 - (base.I32_clz(zR) ^ 31)
	c5 = ju
	mz = CE
	goto cT
cR:
	switch base.I32_wrap_i64(rg) - 1 {
	case 0:
		rk = eT
		goto an
	case 1:
		rj = eT
		goto ao
	case 2:
		ri = eT
		goto ap
	case 3:
		rh = eT
		goto aq
	case 4:
		goto c8
	default:
		rl = eT
	}
c9:
	if !guarded && uint64(g+1)|(m.MemSize.Load()-uint64(g+1+1)) >= 1<<48 {
		panic(oob{})
	}
	CK = int64(*(*uint8)(unsafe.Add(a, uint64(g+1))))
	rm = CK<<8 + rl
	goto cS
an:
	if !guarded && uint64(g+2)|(m.MemSize.Load()-uint64(g+2+1)) >= 1<<48 {
		panic(oob{})
	}
	CJ = int64(*(*uint8)(unsafe.Add(a, uint64(g+2))))
	rl = CJ<<16 + rk
	goto c9
ao:
	if !guarded && uint64(g+3)|(m.MemSize.Load()-uint64(g+3+1)) >= 1<<48 {
		panic(oob{})
	}
	CI = int64(*(*uint8)(unsafe.Add(a, uint64(g+3))))
	rk = CI<<24 + rj
	goto an
ap:
	if !guarded && uint64(g+4)|(m.MemSize.Load()-uint64(g+4+1)) >= 1<<48 {
		panic(oob{})
	}
	CH = int64(*(*uint8)(unsafe.Add(a, uint64(g+4))))
	rj = CH<<32 + ri
	goto ao
aq:
	if !guarded && uint64(g+5)|(m.MemSize.Load()-uint64(g+5+1)) >= 1<<48 {
		panic(oob{})
	}
	CG = int64(*(*uint8)(unsafe.Add(a, uint64(g+5))))
	ri = CG<<40 + rh
	goto ap
c8:
	if !guarded && uint64(g+6)|(m.MemSize.Load()-uint64(g+6+1)) >= 1<<48 {
		panic(oob{})
	}
	CF = int64(*(*uint8)(unsafe.Add(a, uint64(g+6))))
	rh = CF<<48 | eT
	goto aq
da:
	jm = eS
	eW = c5
	bE = aU
	rq = mz
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(mA) <= uint64(eW) {
		goto dc
	}
	if eW == g {
		goto dd
	}
	qi = int32(uint32(jm) >> 3)
	KY = base.B2i32(uint64(g) <= uint64(eW-base.I64_extend_i32_u(qi)))
	if uint64(g) <= uint64(eW-base.I64_extend_i32_u(qi)) {
		goto de
	}
	qj = base.I32_wrap_i64(eW - g)
df:
	z0 = KY
	lO = jm - qj<<3
	z1 = qj
dg:
	eX = eW - base.I64_extend_i32_u(z1)
	if guarded && uint64(eX) >= m.MaxMem || !guarded && uint64(eX)|(m.MemSize.Load()-uint64(eX+8)) >= 1<<48 {
		panic(oob{})
	}
	c7 = *(*int64)(unsafe.Add(a, uint64(eX)))
	if uint64(jv-9) <= uint64(bE) {
		goto dh
	}
	if z0 == 0 {
		goto di
	}
	bF = 2
	dV = aZ + int64(uint64(c7<<(uint(base.I64_extend_i32_u(lO))%64))>>(uint(c6)%64))<<(uint(bF)%64)
	if guarded && uint64(dV) >= m.MaxMem || !guarded && uint64(dV)|(m.MemSize.Load()-uint64(dV+2)) >= 1<<48 {
		panic(oob{})
	}
	KZ = int32(*(*uint16)(unsafe.Add(a, uint64(dV))))
	if guarded && uint64(bE) >= m.MaxMem || !guarded && uint64(bE)|(m.MemSize.Load()-uint64(bE+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(bE))) = uint16(KZ)
	aG = 3
	if !guarded && uint64(dV+aG)|(m.MemSize.Load()-uint64(dV+aG+1)) >= 1<<48 {
		panic(oob{})
	}
	CR = int64(*(*uint8)(unsafe.Add(a, uint64(dV+aG))))
	jB = bE + CR
	K0 = int32(*(*uint8)(unsafe.Add(a, uint64(dV+bF))))
	z2 = lO + K0
	dW = aZ + int64(uint64(c7<<(uint(base.I64_extend_i32_u(z2))%64))>>(uint(c6)%64))<<(uint(bF)%64)
	if guarded && uint64(dW) >= m.MaxMem || !guarded && uint64(dW)|(m.MemSize.Load()-uint64(dW+2)) >= 1<<48 {
		panic(oob{})
	}
	K1 = int32(*(*uint16)(unsafe.Add(a, uint64(dW))))
	if guarded && uint64(jB) >= m.MaxMem || !guarded && uint64(jB)|(m.MemSize.Load()-uint64(jB+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(jB))) = uint16(K1)
	if !guarded && uint64(dW+aG)|(m.MemSize.Load()-uint64(dW+aG+1)) >= 1<<48 {
		panic(oob{})
	}
	CS = int64(*(*uint8)(unsafe.Add(a, uint64(dW+aG))))
	jC = jB + CS
	K2 = int32(*(*uint8)(unsafe.Add(a, uint64(dW+bF))))
	z3 = z2 + K2
	dX = aZ + int64(uint64(c7<<(uint(base.I64_extend_i32_u(z3))%64))>>(uint(c6)%64))<<(uint(bF)%64)
	if guarded && uint64(dX) >= m.MaxMem || !guarded && uint64(dX)|(m.MemSize.Load()-uint64(dX+2)) >= 1<<48 {
		panic(oob{})
	}
	K3 = int32(*(*uint16)(unsafe.Add(a, uint64(dX))))
	if guarded && uint64(jC) >= m.MaxMem || !guarded && uint64(jC)|(m.MemSize.Load()-uint64(jC+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(jC))) = uint16(K3)
	if !guarded && uint64(dX+aG)|(m.MemSize.Load()-uint64(dX+aG+1)) >= 1<<48 {
		panic(oob{})
	}
	CT = int64(*(*uint8)(unsafe.Add(a, uint64(dX+aG))))
	jD = jC + CT
	K4 = int32(*(*uint8)(unsafe.Add(a, uint64(dX+bF))))
	z4 = z3 + K4
	dY = aZ + int64(uint64(c7<<(uint(base.I64_extend_i32_u(z4))%64))>>(uint(c6)%64))<<(uint(bF)%64)
	if guarded && uint64(dY) >= m.MaxMem || !guarded && uint64(dY)|(m.MemSize.Load()-uint64(dY+2)) >= 1<<48 {
		panic(oob{})
	}
	K5 = int32(*(*uint16)(unsafe.Add(a, uint64(dY))))
	if guarded && uint64(jD) >= m.MaxMem || !guarded && uint64(jD)|(m.MemSize.Load()-uint64(jD+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(jD))) = uint16(K5)
	if !guarded && uint64(dY+aG)|(m.MemSize.Load()-uint64(dY+aG+1)) >= 1<<48 {
		panic(oob{})
	}
	CU = int64(*(*uint8)(unsafe.Add(a, uint64(dY+aG))))
	jE = jD + CU
	K6 = int32(*(*uint8)(unsafe.Add(a, uint64(dY+bF))))
	z5 = z4 + K6
	dZ = aZ + int64(uint64(c7<<(uint(base.I64_extend_i32_u(z5))%64))>>(uint(c6)%64))<<(uint(bF)%64)
	if guarded && uint64(dZ) >= m.MaxMem || !guarded && uint64(dZ)|(m.MemSize.Load()-uint64(dZ+2)) >= 1<<48 {
		panic(oob{})
	}
	K7 = int32(*(*uint16)(unsafe.Add(a, uint64(dZ))))
	if guarded && uint64(jE) >= m.MaxMem || !guarded && uint64(jE)|(m.MemSize.Load()-uint64(jE+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(jE))) = uint16(K7)
	if !guarded && uint64(dZ+aG)|(m.MemSize.Load()-uint64(dZ+aG+1)) >= 1<<48 {
		panic(oob{})
	}
	CV = int64(*(*uint8)(unsafe.Add(a, uint64(dZ+aG))))
	rr = jE + CV
	K8 = int32(*(*uint8)(unsafe.Add(a, uint64(dZ+bF))))
	qk = z5 + K8
	if uint32(qk) <= 64 {
		jm = qk
		eW = eX
		bE = rr
		rq = c7
		goto db
	}
	aT = qk
	a1 = 514240
	aK = rr
	aV = c7
	goto j
cU:
	c6 = base.I64_extend_i32_u((0 - qd) & 63)
	if uint32(zT&16515072) < 786432 {
		goto da
	}
	jl = eS
	eU = c5
	bD = aU
	ro = mz
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(mA) <= uint64(eU) {
		goto dk
	}
	if eU == g {
		goto dl
	}
	qe = int32(uint32(jl) >> 3)
	KP = base.B2i32(uint64(g) <= uint64(eU-base.I64_extend_i32_u(qe)))
	if uint64(g) <= uint64(eU-base.I64_extend_i32_u(qe)) {
		goto dm
	}
	qf = base.I32_wrap_i64(eU - g)
dn:
	zU = KP
	lN = jl - qf<<3
	zV = qf
do:
	eV = eU - base.I64_extend_i32_u(zV)
	if guarded && uint64(eV) >= m.MaxMem || !guarded && uint64(eV)|(m.MemSize.Load()-uint64(eV+8)) >= 1<<48 {
		panic(oob{})
	}
	dP = *(*int64)(unsafe.Add(a, uint64(eV)))
	if uint64(jv-7) <= uint64(bD) {
		goto dp
	}
	if zU == 0 {
		goto dq
	}
	dQ = 2
	dR = aZ + int64(uint64(dP<<(uint(base.I64_extend_i32_u(lN))%64))>>(uint(c6)%64))<<(uint(dQ)%64)
	if guarded && uint64(dR) >= m.MaxMem || !guarded && uint64(dR)|(m.MemSize.Load()-uint64(dR+2)) >= 1<<48 {
		panic(oob{})
	}
	KQ = int32(*(*uint16)(unsafe.Add(a, uint64(dR))))
	if guarded && uint64(bD) >= m.MaxMem || !guarded && uint64(bD)|(m.MemSize.Load()-uint64(bD+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(bD))) = uint16(KQ)
	a0 = 3
	if !guarded && uint64(dR+a0)|(m.MemSize.Load()-uint64(dR+a0+1)) >= 1<<48 {
		panic(oob{})
	}
	CL = int64(*(*uint8)(unsafe.Add(a, uint64(dR+a0))))
	jw = bD + CL
	KR = int32(*(*uint8)(unsafe.Add(a, uint64(dR+dQ))))
	zW = lN + KR
	dS = aZ + int64(uint64(dP<<(uint(base.I64_extend_i32_u(zW))%64))>>(uint(c6)%64))<<(uint(dQ)%64)
	if guarded && uint64(dS) >= m.MaxMem || !guarded && uint64(dS)|(m.MemSize.Load()-uint64(dS+2)) >= 1<<48 {
		panic(oob{})
	}
	KS = int32(*(*uint16)(unsafe.Add(a, uint64(dS))))
	if guarded && uint64(jw) >= m.MaxMem || !guarded && uint64(jw)|(m.MemSize.Load()-uint64(jw+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(jw))) = uint16(KS)
	if !guarded && uint64(dS+a0)|(m.MemSize.Load()-uint64(dS+a0+1)) >= 1<<48 {
		panic(oob{})
	}
	CM = int64(*(*uint8)(unsafe.Add(a, uint64(dS+a0))))
	jx = jw + CM
	KT = int32(*(*uint8)(unsafe.Add(a, uint64(dS+dQ))))
	zX = zW + KT
	dT = aZ + int64(uint64(dP<<(uint(base.I64_extend_i32_u(zX))%64))>>(uint(c6)%64))<<(uint(dQ)%64)
	if guarded && uint64(dT) >= m.MaxMem || !guarded && uint64(dT)|(m.MemSize.Load()-uint64(dT+2)) >= 1<<48 {
		panic(oob{})
	}
	KU = int32(*(*uint16)(unsafe.Add(a, uint64(dT))))
	if guarded && uint64(jx) >= m.MaxMem || !guarded && uint64(jx)|(m.MemSize.Load()-uint64(jx+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(jx))) = uint16(KU)
	if !guarded && uint64(dT+a0)|(m.MemSize.Load()-uint64(dT+a0+1)) >= 1<<48 {
		panic(oob{})
	}
	CN = int64(*(*uint8)(unsafe.Add(a, uint64(dT+a0))))
	jy = jx + CN
	KV = int32(*(*uint8)(unsafe.Add(a, uint64(dT+dQ))))
	zY = zX + KV
	dU = aZ + int64(uint64(dP<<(uint(base.I64_extend_i32_u(zY))%64))>>(uint(c6)%64))<<(uint(dQ)%64)
	if guarded && uint64(dU) >= m.MaxMem || !guarded && uint64(dU)|(m.MemSize.Load()-uint64(dU+2)) >= 1<<48 {
		panic(oob{})
	}
	KW = int32(*(*uint16)(unsafe.Add(a, uint64(dU))))
	if guarded && uint64(jy) >= m.MaxMem || !guarded && uint64(jy)|(m.MemSize.Load()-uint64(jy+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(jy))) = uint16(KW)
	if !guarded && uint64(dU+a0)|(m.MemSize.Load()-uint64(dU+a0+1)) >= 1<<48 {
		panic(oob{})
	}
	CO = int64(*(*uint8)(unsafe.Add(a, uint64(dU+a0))))
	rp = jy + CO
	KX = int32(*(*uint8)(unsafe.Add(a, uint64(dU+dQ))))
	qg = zY + KX
	if uint32(qg) <= 64 {
		jl = qg
		eU = eV
		bD = rp
		ro = dP
		goto dj
	}
	aT = qg
	a1 = 514240
	aK = rp
	aV = dP
	goto j
dk:
	zU = 1
	lN = jl & 7
	zV = int32(uint32(jl) >> 3)
	goto do
dl:
	aT = jl
	a1 = g
	aK = bD
	aV = ro
	goto j
dm:
	qf = qe
	goto dn
dp:
	aT = lN
	a1 = eV
	aK = bD
	aV = dP
	goto j
dq:
	aT = lN
	a1 = eV
	aK = bD
	aV = dP
	goto j
cV:
	jz = c5 - base.I64_extend_i32_u(int32(uint32(eS)>>3))
	if guarded && uint64(jz) >= m.MaxMem || !guarded && uint64(jz)|(m.MemSize.Load()-uint64(jz+8)) >= 1<<48 {
		panic(oob{})
	}
	CP = *(*int64)(unsafe.Add(a, uint64(jz)))
	aT = eS & 7
	a1 = jz
	aK = aU
	aV = CP
	goto j
cW:
	aT = eS
	a1 = g
	aK = aU
	aV = mz
	goto j
cX:
	qh = base.I32_wrap_i64(c5 - g)
	goto cY
dc:
	z0 = 1
	lO = jm & 7
	z1 = int32(uint32(jm) >> 3)
	goto dg
dd:
	aT = jm
	a1 = g
	aK = bE
	aV = rq
	goto j
de:
	qj = qi
	goto df
dh:
	aT = lO
	a1 = eX
	aK = bE
	aV = c7
	goto j
di:
	aT = lO
	a1 = eX
	aK = bE
	aV = c7
	goto j
cZ:
	od = jv - 2
	rs = base.I64_extend_i32_u((0 - qd) & 63)
	rt = 514240
	if 64 < uint32(aT) {
		nE = aT
		jF = aK
		oe = rt
		mC = aV
		goto ar
	}
	jn = aT
	d0 = a1
	d1 = aK
	ru = aV
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(mA) <= uint64(d0) {
		goto ds
	}
	if d0 == g {
		z9 = jn
		rv = d0
		rw = ru
		goto dt
	}
	ql = int32(uint32(jn) >> 3)
	K9 = base.B2i32(uint64(g) <= uint64(d0-base.I64_extend_i32_u(ql)))
	if uint64(g) <= uint64(d0-base.I64_extend_i32_u(ql)) {
		goto du
	}
	qm = base.I32_wrap_i64(d0 - g)
dv:
	z6 = K9
	nD = jn - qm<<3
	z7 = qm
dw:
	gd = d0 - base.I64_extend_i32_u(z7)
	if guarded && uint64(gd) >= m.MaxMem || !guarded && uint64(gd)|(m.MemSize.Load()-uint64(gd+8)) >= 1<<48 {
		panic(oob{})
	}
	mB = *(*int64)(unsafe.Add(a, uint64(gd)))
	if z6 != 0 {
		goto dx
	}
	z8 = 0
dy:
	if z8 != 0 {
		goto dz
	}
	z9 = nD
	rv = gd
	rw = mB
dt:
	nE = z9
	jF = d1
	oe = rv
	mC = rw
ar:
	if uint64(jF) <= uint64(od) {
		goto dA
	}
	Ab = nE
	rz = jF
dB:
	f2 = Ab
	rA = oe
	gf = rz
	rB = mC
	goto c0
dC:
	nE = qn
	jF = ry
	oe = rt
	mC = mB
	goto ar
dz:
	rx = 2
	d2 = aZ + int64(uint64(mB<<(uint(base.I64_extend_i32_u(nD))%64))>>(uint(rs)%64))<<(uint(rx)%64)
	if guarded && uint64(d2) >= m.MaxMem || !guarded && uint64(d2)|(m.MemSize.Load()-uint64(d2+2)) >= 1<<48 {
		panic(oob{})
	}
	La = int32(*(*uint16)(unsafe.Add(a, uint64(d2))))
	if guarded && uint64(d1) >= m.MaxMem || !guarded && uint64(d1)|(m.MemSize.Load()-uint64(d1+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(d1))) = uint16(La)
	if !guarded && uint64(d2+3)|(m.MemSize.Load()-uint64(d2+3+1)) >= 1<<48 {
		panic(oob{})
	}
	CW = int64(*(*uint8)(unsafe.Add(a, uint64(d2+3))))
	ry = d1 + CW
	Lb = int32(*(*uint8)(unsafe.Add(a, uint64(d2+rx))))
	qn = nD + Lb
	if uint32(qn) <= 64 {
		jn = qn
		d0 = gd
		d1 = ry
		ru = mB
		goto dr
	}
	goto dC
ds:
	z6 = 1
	nD = jn & 7
	z7 = int32(uint32(jn) >> 3)
	goto dw
du:
	qm = ql
	goto dv
dx:
	z8 = base.B2i32(uint64(d1) <= uint64(od))
	goto dy
dA:
	qo = nE
	ge = jF
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mD = 2
	bG = aZ + int64(uint64(mC<<(uint(base.I64_extend_i32_u(qo))%64))>>(uint(rs)%64))<<(uint(mD)%64)
	if guarded && uint64(bG) >= m.MaxMem || !guarded && uint64(bG)|(m.MemSize.Load()-uint64(bG+2)) >= 1<<48 {
		panic(oob{})
	}
	Lc = int32(*(*uint16)(unsafe.Add(a, uint64(bG))))
	if guarded && uint64(ge) >= m.MaxMem || !guarded && uint64(ge)|(m.MemSize.Load()-uint64(ge+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(ge))) = uint16(Lc)
	if !guarded && uint64(bG+mD)|(m.MemSize.Load()-uint64(bG+mD+1)) >= 1<<48 {
		panic(oob{})
	}
	Ld = int32(*(*uint8)(unsafe.Add(a, uint64(bG+mD))))
	Aa = qo + Ld
	if !guarded && uint64(bG+3)|(m.MemSize.Load()-uint64(bG+3+1)) >= 1<<48 {
		panic(oob{})
	}
	CX = int64(*(*uint8)(unsafe.Add(a, uint64(bG+3))))
	of = ge + CX
	if uint64(of) <= uint64(od) {
		qo = Aa
		ge = of
		goto dD
	}
	Ab = Aa
	rz = of
	goto dB
c1:
	Lg = int32(*(*uint8)(unsafe.Add(a, uint64(c8+2))))
	nF = f2 + Lg
	goto L
c2:
	Ae = Ac
	goto c3
c4:
	rD = rC
	goto c5
c6:
	rE = rC
	goto c7
cv:
	om = -72
	goto ak
cw:
	jG = g + o
	if guarded && uint64(jG-1) >= m.MaxMem || !guarded && uint64(jG-1)|(m.MemSize.Load()-uint64(jG-1+1)) >= 1<<48 {
		panic(oob{})
	}
	Ag = int32(*(*uint8)(unsafe.Add(a, uint64(jG-1))))
	if Ag == 0 {
		ol = -1
		goto aj
	}
	if 18446744073709551496 < uint64(o) {
		ol = o
		goto aj
	}
	jH = jG - 8
	if guarded && uint64(jH) >= m.MaxMem || !guarded && uint64(jH)|(m.MemSize.Load()-uint64(jH+8)) >= 1<<48 {
		panic(oob{})
	}
	CY = *(*int64)(unsafe.Add(a, uint64(jH)))
	oi = CY
	d3 = jH
	f3 = 8 - (base.I32_clz(Ag) ^ 31)
	goto cA
cx:
	switch base.I32_wrap_i64(rF) - 1 {
	case 0:
		rJ = eY
		goto as
	case 1:
		rI = eY
		goto at
	case 2:
		rH = eY
		goto au
	case 3:
		rG = eY
		goto av
	case 4:
		goto dE
	default:
		rK = eY
	}
dF:
	if !guarded && uint64(g+1)|(m.MemSize.Load()-uint64(g+1+1)) >= 1<<48 {
		panic(oob{})
	}
	C4 = int64(*(*uint8)(unsafe.Add(a, uint64(g+1))))
	rL = C4<<8 + rK
	goto cy
as:
	if !guarded && uint64(g+2)|(m.MemSize.Load()-uint64(g+2+1)) >= 1<<48 {
		panic(oob{})
	}
	C3 = int64(*(*uint8)(unsafe.Add(a, uint64(g+2))))
	rK = C3<<16 + rJ
	goto dF
at:
	if !guarded && uint64(g+3)|(m.MemSize.Load()-uint64(g+3+1)) >= 1<<48 {
		panic(oob{})
	}
	C2 = int64(*(*uint8)(unsafe.Add(a, uint64(g+3))))
	rJ = C2<<24 + rI
	goto as
au:
	if !guarded && uint64(g+4)|(m.MemSize.Load()-uint64(g+4+1)) >= 1<<48 {
		panic(oob{})
	}
	C1 = int64(*(*uint8)(unsafe.Add(a, uint64(g+4))))
	rI = C1<<32 + rH
	goto at
av:
	if !guarded && uint64(g+5)|(m.MemSize.Load()-uint64(g+5+1)) >= 1<<48 {
		panic(oob{})
	}
	C0 = int64(*(*uint8)(unsafe.Add(a, uint64(g+5))))
	rH = C0<<40 + rG
	goto au
dE:
	if !guarded && uint64(g+6)|(m.MemSize.Load()-uint64(g+6+1)) >= 1<<48 {
		panic(oob{})
	}
	CZ = int64(*(*uint8)(unsafe.Add(a, uint64(g+6))))
	rG = CZ<<48 | eY
	goto av
cz:
	om = -20
	goto ak
cB:
	rN = N
	goto cC
cD:
	mF = base.I64_extend_i32_u((0 - Af) & 63)
	aj = aU
	jo = f3
	rP = oi
	e0 = d3
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(rO) <= uint64(e0) {
		goto dH
	}
	if g == e0 {
		goto dI
	}
	qp = int32(uint32(jo) >> 3)
	Li = base.B2i32(uint64(g) <= uint64(e0-base.I64_extend_i32_u(qp)))
	if uint64(g) <= uint64(e0-base.I64_extend_i32_u(qp)) {
		goto dJ
	}
	qq = base.I32_wrap_i64(e0 - g)
dK:
	Ai = qq
	lP = jo - qq<<3
	Aj = Li
dL:
	e1 = e0 - base.I64_extend_i32_u(Ai)
	if guarded && uint64(e1) >= m.MaxMem || !guarded && uint64(e1)|(m.MemSize.Load()-uint64(e1+8)) >= 1<<48 {
		panic(oob{})
	}
	d4 = *(*int64)(unsafe.Add(a, uint64(e1)))
	if uint64(mE-3) <= uint64(aj) {
		goto dM
	}
	if Aj == 0 {
		goto dN
	}
	ak = 1
	e2 = eZ + int64(uint64(d4<<(uint(base.I64_extend_i32_u(lP))%64))>>(uint(mF)%64))<<(uint(ak)%64)
	if guarded && uint64(e2) >= m.MaxMem || !guarded && uint64(e2)|(m.MemSize.Load()-uint64(e2+1)) >= 1<<48 {
		panic(oob{})
	}
	Lj = int32(*(*uint8)(unsafe.Add(a, uint64(e2))))
	if !guarded && uint64(e2+ak)|(m.MemSize.Load()-uint64(e2+ak+1)) >= 1<<48 {
		panic(oob{})
	}
	Lk = int32(*(*uint8)(unsafe.Add(a, uint64(e2+ak))))
	if guarded && uint64(aj) >= m.MaxMem || !guarded && uint64(aj)|(m.MemSize.Load()-uint64(aj+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aj))) = uint8(Lk)
	Ak = Lj + lP
	e3 = eZ + int64(uint64(d4<<(uint(base.I64_extend_i32_u(Ak))%64))>>(uint(mF)%64))<<(uint(ak)%64)
	if guarded && uint64(e3) >= m.MaxMem || !guarded && uint64(e3)|(m.MemSize.Load()-uint64(e3+1)) >= 1<<48 {
		panic(oob{})
	}
	Ll = int32(*(*uint8)(unsafe.Add(a, uint64(e3))))
	if !guarded && uint64(e3+ak)|(m.MemSize.Load()-uint64(e3+ak+1)) >= 1<<48 {
		panic(oob{})
	}
	Lm = int32(*(*uint8)(unsafe.Add(a, uint64(e3+ak))))
	if !guarded && uint64(aj+ak)|(m.MemSize.Load()-uint64(aj+ak+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aj+ak))) = uint8(Lm)
	Al = Ak + Ll
	e4 = eZ + int64(uint64(d4<<(uint(base.I64_extend_i32_u(Al))%64))>>(uint(mF)%64))<<(uint(ak)%64)
	if guarded && uint64(e4) >= m.MaxMem || !guarded && uint64(e4)|(m.MemSize.Load()-uint64(e4+1)) >= 1<<48 {
		panic(oob{})
	}
	Ln = int32(*(*uint8)(unsafe.Add(a, uint64(e4))))
	if !guarded && uint64(e4+ak)|(m.MemSize.Load()-uint64(e4+ak+1)) >= 1<<48 {
		panic(oob{})
	}
	Lo = int32(*(*uint8)(unsafe.Add(a, uint64(e4+ak))))
	if !guarded && uint64(aj+2)|(m.MemSize.Load()-uint64(aj+2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aj+2))) = uint8(Lo)
	Am = Al + Ln
	e5 = eZ + int64(uint64(d4<<(uint(base.I64_extend_i32_u(Am))%64))>>(uint(mF)%64))<<(uint(ak)%64)
	if guarded && uint64(e5) >= m.MaxMem || !guarded && uint64(e5)|(m.MemSize.Load()-uint64(e5+1)) >= 1<<48 {
		panic(oob{})
	}
	Lp = int32(*(*uint8)(unsafe.Add(a, uint64(e5))))
	if !guarded && uint64(e5+ak)|(m.MemSize.Load()-uint64(e5+ak+1)) >= 1<<48 {
		panic(oob{})
	}
	Lq = int32(*(*uint8)(unsafe.Add(a, uint64(e5+ak))))
	if !guarded && uint64(aj+3)|(m.MemSize.Load()-uint64(aj+3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aj+3))) = uint8(Lq)
	rQ = aj + 4
	qr = Am + Lp
	if uint32(qr) <= 64 {
		aj = rQ
		jo = qr
		rP = d4
		e0 = e1
		goto dG
	}
	au = rQ
	c3 = qr
	c9 = d4
	e6 = 514240
	goto t
dH:
	Ai = int32(uint32(jo) >> 3)
	lP = jo & 7
	Aj = 1
	goto dL
dI:
	au = aj
	c3 = jo
	c9 = rP
	e6 = g
	goto t
dJ:
	qq = qp
	goto dK
dM:
	au = aj
	c3 = lP
	c9 = d4
	e6 = e1
	goto t
dN:
	au = aj
	c3 = lP
	c9 = d4
	e6 = e1
	goto t
cE:
	jI = d3 - base.I64_extend_i32_u(int32(uint32(f3)>>3))
	if guarded && uint64(jI) >= m.MaxMem || !guarded && uint64(jI)|(m.MemSize.Load()-uint64(jI+8)) >= 1<<48 {
		panic(oob{})
	}
	C5 = *(*int64)(unsafe.Add(a, uint64(jI)))
	au = aU
	c3 = f3 & 7
	c9 = C5
	e6 = jI
	goto t
cF:
	au = aU
	c3 = f3
	c9 = oi
	e6 = g
	goto t
cG:
	qs = base.I32_wrap_i64(d3 - g)
	goto cH
cI:
	jK = 1
	e7 = eZ + int64(uint64(c9<<(uint(base.I64_extend_i32_u(c3))%64))>>(uint(oj)%64))<<(uint(jK)%64)
	if guarded && uint64(e7) >= m.MaxMem || !guarded && uint64(e7)|(m.MemSize.Load()-uint64(e7+1)) >= 1<<48 {
		panic(oob{})
	}
	Lr = int32(*(*uint8)(unsafe.Add(a, uint64(e7))))
	if !guarded && uint64(e7+jK)|(m.MemSize.Load()-uint64(e7+jK+1)) >= 1<<48 {
		panic(oob{})
	}
	Ls = int32(*(*uint8)(unsafe.Add(a, uint64(e7+jK))))
	if guarded && uint64(au) >= m.MaxMem || !guarded && uint64(au)|(m.MemSize.Load()-uint64(au+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(au))) = uint8(Ls)
	ok = au + jK
	qt = c3 + Lr&255
	goto cJ
cL:
	rV = rU
	goto cM
cN:
	rW = rU
	goto cO
cs:
	m.StepsLeft = b - 1
	C7 = Fn8413(m, aU, N, g, o, an, lM)
	a = m.M
	b = m.StepsLeft
	rY = C7
	goto ct
cl:
	m.StepsLeft = b - 1
	jL = Fn8409(m, da, gg, o, on)
	a = m.M
	b = m.StepsLeft
	if 18446744073709551496 < uint64(jL) {
		goto dO
	}
	if uint64(jL) < uint64(o) {
		goto dP
	}
	sh = -72
dQ:
	si = sh
dR:
	mI = si
	goto K
dO:
	si = jL
	goto dR
dP:
	k = jL + gg
	br = o - jL
	if br == 0 {
		goto dS
	}
	if guarded && uint64(da) >= m.MaxMem || !guarded && uint64(da)|(m.MemSize.Load()-uint64(da+4)) >= 1<<48 {
		panic(oob{})
	}
	Ar = int32(*(*uint16)(unsafe.Add(a, uint64(da)+2)))
	if 8 <= uint64(br) {
		goto dT
	}
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+1)) >= 1<<48 {
		panic(oob{})
	}
	fb = int64(*(*uint8)(unsafe.Add(a, uint64(k))))
	rZ = br - 2
	if uint64(rZ) <= 5 {
		goto dU
	}
	r5 = fb
dV:
	if guarded && uint64(k+br-1) >= m.MaxMem || !guarded && uint64(k+br-1)|(m.MemSize.Load()-uint64(k+br-1+1)) >= 1<<48 {
		panic(oob{})
	}
	At = int32(*(*uint8)(unsafe.Add(a, uint64(k+br-1))))
	if At == 0 {
		goto dW
	}
	oo = r5
	d6 = k
	f4 = base.I32_clz(At) - base.I32_wrap_i64(br)<<3 + 41
dX:
	fc = l0 + 10300
	r6 = 0
	if r6 < N {
		goto dY
	}
	r7 = r6
dZ:
	mG = fa + r7
	r8 = k + 8
	if 4 <= N {
		goto d0
	}
	if uint64(r8) <= uint64(d6) {
		goto d1
	}
	if k == d6 {
		goto d2
	}
	Az = int32(uint32(f4) >> 3)
	if uint64(d6-base.I64_extend_i32_u(Az)) < uint64(k) {
		goto d3
	}
	qz = Az
d4:
	jP = d6 - base.I64_extend_i32_u(qz)
	if guarded && uint64(jP) >= m.MaxMem || !guarded && uint64(jP)|(m.MemSize.Load()-uint64(jP+8)) >= 1<<48 {
		panic(oob{})
	}
	Dh = *(*int64)(unsafe.Add(a, uint64(jP)))
	av = fa
	c4 = f4 - qz<<3
	db = Dh
	fj = jP
u:
	if uint64(mG) <= uint64(av) {
		qC = c4
		goto aw
	}
	sb = 1
	op = base.I64_extend_i32_u((0 - Ar) & 63)
	sc = mG - av
	if base.I32_wrap_i64(sc&sb) != 0 {
		goto d5
	}
	oq = av
	qA = c4
d6:
	if av+sb == mG {
		qC = qA
		goto aw
	}
	if guarded {
		if uint64(oq) >= m.MaxMem {
			panic(oob{})
		}
	}
	d8 = oq
	qB = qA
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = 1
	fl = fc + int64(uint64(db<<(uint(base.I64_extend_i32_u(qB))%64))>>(uint(op)%64))<<(uint(bs)%64)
	if guarded && uint64(fl) >= m.MaxMem || !guarded && uint64(fl)|(m.MemSize.Load()-uint64(fl+1)) >= 1<<48 {
		panic(oob{})
	}
	LJ = int32(*(*uint8)(unsafe.Add(a, uint64(fl))))
	if !guarded && uint64(fl+bs)|(m.MemSize.Load()-uint64(fl+bs+1)) >= 1<<48 {
		panic(oob{})
	}
	LK = int32(*(*uint8)(unsafe.Add(a, uint64(fl+bs))))
	if !guarded && uint64(d8)|(m.MemSize.Load()-uint64(d8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d8))) = uint8(LK)
	AA = 255
	AB = qB + LJ&AA
	fm = fc + int64(uint64(db<<(uint(base.I64_extend_i32_u(AB))%64))>>(uint(op)%64))<<(uint(bs)%64)
	if guarded && uint64(fm) >= m.MaxMem || !guarded && uint64(fm)|(m.MemSize.Load()-uint64(fm+1)) >= 1<<48 {
		panic(oob{})
	}
	LL = int32(*(*uint8)(unsafe.Add(a, uint64(fm))))
	if !guarded && uint64(fm+bs)|(m.MemSize.Load()-uint64(fm+bs+1)) >= 1<<48 {
		panic(oob{})
	}
	LM = int32(*(*uint8)(unsafe.Add(a, uint64(fm+bs))))
	if !guarded && uint64(d8+bs)|(m.MemSize.Load()-uint64(d8+bs+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d8+bs))) = uint8(LM)
	AC = AB + LL&AA
	sd = d8 + 2
	if sd != av+sc {
		d8 = sd
		qB = AC
		goto d7
	}
	qC = AC
aw:
	se = -20
	if qC != 64 {
		goto d8
	}
	sf = N
d9:
	if k != fj {
		goto ea
	}
	sg = sf
eb:
	or = sg
ax:
	os = or
ay:
	sh = os
	goto dQ
dS:
	os = -72
	goto ay
dT:
	jM = k + br
	if guarded && uint64(jM-1) >= m.MaxMem || !guarded && uint64(jM-1)|(m.MemSize.Load()-uint64(jM-1+1)) >= 1<<48 {
		panic(oob{})
	}
	As = int32(*(*uint8)(unsafe.Add(a, uint64(jM-1))))
	if As == 0 {
		or = -1
		goto ax
	}
	if 18446744073709551496 < uint64(br) {
		or = br
		goto ax
	}
	jN = jM - 8
	if guarded && uint64(jN) >= m.MaxMem || !guarded && uint64(jN)|(m.MemSize.Load()-uint64(jN+8)) >= 1<<48 {
		panic(oob{})
	}
	C9 = *(*int64)(unsafe.Add(a, uint64(jN)))
	oo = C9
	d6 = jN
	f4 = 8 - (base.I32_clz(As) ^ 31)
	goto dX
dU:
	switch base.I32_wrap_i64(rZ) - 1 {
	case 0:
		r3 = fb
		goto az
	case 1:
		r2 = fb
		goto aA
	case 2:
		r1 = fb
		goto aB
	case 3:
		r0 = fb
		goto aC
	case 4:
		goto ec
	default:
		r4 = fb
	}
ed:
	if !guarded && uint64(k+1)|(m.MemSize.Load()-uint64(k+1+1)) >= 1<<48 {
		panic(oob{})
	}
	Df = int64(*(*uint8)(unsafe.Add(a, uint64(k+1))))
	r5 = Df<<8 + r4
	goto dV
az:
	if !guarded && uint64(k+2)|(m.MemSize.Load()-uint64(k+2+1)) >= 1<<48 {
		panic(oob{})
	}
	De = int64(*(*uint8)(unsafe.Add(a, uint64(k+2))))
	r4 = De<<16 + r3
	goto ed
aA:
	if !guarded && uint64(k+3)|(m.MemSize.Load()-uint64(k+3+1)) >= 1<<48 {
		panic(oob{})
	}
	Dd = int64(*(*uint8)(unsafe.Add(a, uint64(k+3))))
	r3 = Dd<<24 + r2
	goto az
aB:
	if !guarded && uint64(k+4)|(m.MemSize.Load()-uint64(k+4+1)) >= 1<<48 {
		panic(oob{})
	}
	Dc = int64(*(*uint8)(unsafe.Add(a, uint64(k+4))))
	r2 = Dc<<32 + r1
	goto aA
aC:
	if !guarded && uint64(k+5)|(m.MemSize.Load()-uint64(k+5+1)) >= 1<<48 {
		panic(oob{})
	}
	Db = int64(*(*uint8)(unsafe.Add(a, uint64(k+5))))
	r1 = Db<<40 + r0
	goto aB
ec:
	if !guarded && uint64(k+6)|(m.MemSize.Load()-uint64(k+6+1)) >= 1<<48 {
		panic(oob{})
	}
	Da = int64(*(*uint8)(unsafe.Add(a, uint64(k+6))))
	r0 = Da<<48 | fb
	goto aC
dW:
	os = -20
	goto ay
dY:
	r7 = N
	goto dZ
d0:
	mH = base.I64_extend_i32_u((0 - Ar) & 63)
	al = fa
	jp = f4
	r9 = oo
	fd = d6
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(r8) <= uint64(fd) {
		goto ef
	}
	if k == fd {
		goto eg
	}
	qw = int32(uint32(jp) >> 3)
	Ly = base.B2i32(uint64(k) <= uint64(fd-base.I64_extend_i32_u(qw)))
	if uint64(k) <= uint64(fd-base.I64_extend_i32_u(qw)) {
		goto eh
	}
	qx = base.I32_wrap_i64(fd - k)
ei:
	Au = qx
	lQ = jp - qx<<3
	Av = Ly
ej:
	fe = fd - base.I64_extend_i32_u(Au)
	if guarded && uint64(fe) >= m.MaxMem || !guarded && uint64(fe)|(m.MemSize.Load()-uint64(fe+8)) >= 1<<48 {
		panic(oob{})
	}
	d7 = *(*int64)(unsafe.Add(a, uint64(fe)))
	if uint64(mG-3) <= uint64(al) {
		goto ek
	}
	if Av == 0 {
		goto el
	}
	am = 1
	ff = fc + int64(uint64(d7<<(uint(base.I64_extend_i32_u(lQ))%64))>>(uint(mH)%64))<<(uint(am)%64)
	if guarded && uint64(ff) >= m.MaxMem || !guarded && uint64(ff)|(m.MemSize.Load()-uint64(ff+1)) >= 1<<48 {
		panic(oob{})
	}
	Lz = int32(*(*uint8)(unsafe.Add(a, uint64(ff))))
	if !guarded && uint64(ff+am)|(m.MemSize.Load()-uint64(ff+am+1)) >= 1<<48 {
		panic(oob{})
	}
	LA = int32(*(*uint8)(unsafe.Add(a, uint64(ff+am))))
	if guarded && uint64(al) >= m.MaxMem || !guarded && uint64(al)|(m.MemSize.Load()-uint64(al+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(al))) = uint8(LA)
	Aw = Lz + lQ
	fg = fc + int64(uint64(d7<<(uint(base.I64_extend_i32_u(Aw))%64))>>(uint(mH)%64))<<(uint(am)%64)
	if guarded && uint64(fg) >= m.MaxMem || !guarded && uint64(fg)|(m.MemSize.Load()-uint64(fg+1)) >= 1<<48 {
		panic(oob{})
	}
	LB = int32(*(*uint8)(unsafe.Add(a, uint64(fg))))
	if !guarded && uint64(fg+am)|(m.MemSize.Load()-uint64(fg+am+1)) >= 1<<48 {
		panic(oob{})
	}
	LC = int32(*(*uint8)(unsafe.Add(a, uint64(fg+am))))
	if !guarded && uint64(al+am)|(m.MemSize.Load()-uint64(al+am+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(al+am))) = uint8(LC)
	Ax = Aw + LB
	fh = fc + int64(uint64(d7<<(uint(base.I64_extend_i32_u(Ax))%64))>>(uint(mH)%64))<<(uint(am)%64)
	if guarded && uint64(fh) >= m.MaxMem || !guarded && uint64(fh)|(m.MemSize.Load()-uint64(fh+1)) >= 1<<48 {
		panic(oob{})
	}
	LD = int32(*(*uint8)(unsafe.Add(a, uint64(fh))))
	if !guarded && uint64(fh+am)|(m.MemSize.Load()-uint64(fh+am+1)) >= 1<<48 {
		panic(oob{})
	}
	LE = int32(*(*uint8)(unsafe.Add(a, uint64(fh+am))))
	if !guarded && uint64(al+2)|(m.MemSize.Load()-uint64(al+2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(al+2))) = uint8(LE)
	Ay = Ax + LD
	fi = fc + int64(uint64(d7<<(uint(base.I64_extend_i32_u(Ay))%64))>>(uint(mH)%64))<<(uint(am)%64)
	if guarded && uint64(fi) >= m.MaxMem || !guarded && uint64(fi)|(m.MemSize.Load()-uint64(fi+1)) >= 1<<48 {
		panic(oob{})
	}
	LF = int32(*(*uint8)(unsafe.Add(a, uint64(fi))))
	if !guarded && uint64(fi+am)|(m.MemSize.Load()-uint64(fi+am+1)) >= 1<<48 {
		panic(oob{})
	}
	LG = int32(*(*uint8)(unsafe.Add(a, uint64(fi+am))))
	if !guarded && uint64(al+3)|(m.MemSize.Load()-uint64(al+3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(al+3))) = uint8(LG)
	sa = al + 4
	qy = Ay + LF
	if uint32(qy) <= 64 {
		al = sa
		jp = qy
		r9 = d7
		fd = fe
		goto ee
	}
	av = sa
	c4 = qy
	db = d7
	fj = 514240
	goto u
ef:
	Au = int32(uint32(jp) >> 3)
	lQ = jp & 7
	Av = 1
	goto ej
eg:
	av = al
	c4 = jp
	db = r9
	fj = k
	goto u
eh:
	qx = qw
	goto ei
ek:
	av = al
	c4 = lQ
	db = d7
	fj = fe
	goto u
el:
	av = al
	c4 = lQ
	db = d7
	fj = fe
	goto u
d1:
	jO = d6 - base.I64_extend_i32_u(int32(uint32(f4)>>3))
	if guarded && uint64(jO) >= m.MaxMem || !guarded && uint64(jO)|(m.MemSize.Load()-uint64(jO+8)) >= 1<<48 {
		panic(oob{})
	}
	Dg = *(*int64)(unsafe.Add(a, uint64(jO)))
	av = fa
	c4 = f4 & 7
	db = Dg
	fj = jO
	goto u
d2:
	av = fa
	c4 = f4
	db = oo
	fj = k
	goto u
d3:
	qz = base.I32_wrap_i64(d6 - k)
	goto d4
d5:
	jQ = 1
	fk = fc + int64(uint64(db<<(uint(base.I64_extend_i32_u(c4))%64))>>(uint(op)%64))<<(uint(jQ)%64)
	if guarded && uint64(fk) >= m.MaxMem || !guarded && uint64(fk)|(m.MemSize.Load()-uint64(fk+1)) >= 1<<48 {
		panic(oob{})
	}
	LH = int32(*(*uint8)(unsafe.Add(a, uint64(fk))))
	if !guarded && uint64(fk+jQ)|(m.MemSize.Load()-uint64(fk+jQ+1)) >= 1<<48 {
		panic(oob{})
	}
	LI = int32(*(*uint8)(unsafe.Add(a, uint64(fk+jQ))))
	if guarded && uint64(av) >= m.MaxMem || !guarded && uint64(av)|(m.MemSize.Load()-uint64(av+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(av))) = uint8(LI)
	oq = av + jQ
	qA = c4 + LH&255
	goto d6
d8:
	sf = se
	goto d9
ea:
	sg = se
	goto eb
cm:
	Di = base.I64_div_u_s(o<<4, N)
	sj = Di & 4294967295
	goto cn
co:
	m.StepsLeft = b - 1
	jR = Fn8410(m, da, gg, o, on, 2560)
	a = m.M
	b = m.StepsLeft
	if 18446744073709551496 < uint64(jR) {
		ot = jR
		goto ah
	}
	if uint64(o) <= uint64(jR) {
		gh = -72
		goto v
	}
	m.StepsLeft = b - 1
	Dj = Fn8413(m, fa, N, gg+jR, o-jR, da, lM)
	a = m.M
	b = m.StepsLeft
	gh = Dj
	goto v
cp:
	ou = l0 + 30352
	Dl = *(*int64)(unsafe.Add(a, uint64(ou)))
	ov = 65536
	base.MemoryCopy64(m, l0+30364, Dl-ov, ov)
	ow = l0 + 30344
	sk = N - ov
	if sk != 0 {
		goto em
	}
en:
	Dm = *(*int64)(unsafe.Add(a, uint64(ow)))
	*(*int64)(unsafe.Add(a, uint64(ow))) = Dm + 65504
	Dn = *(*int64)(unsafe.Add(a, uint64(ou)))
	*(*int64)(unsafe.Add(a, uint64(ou))) = Dn - 32
	goto cq
em:
	sl = *(*int64)(unsafe.Add(a, uint64(ow)))
	base.MemoryCopy64(m, sl+65504, sl, sk)
	goto en
bp:
	if l4 == 2 {
		j = ar
		ap = -20
		goto e
	}
	if !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+2)) >= 1<<48 {
		panic(oob{})
	}
	Dp = int64(*(*uint16)(unsafe.Add(a, uint64(l3))))
	if !guarded && uint64(l3+2)|(m.MemSize.Load()-uint64(l3+2+1)) >= 1<<48 {
		panic(oob{})
	}
	Dq = int64(*(*uint8)(unsafe.Add(a, uint64(l3+2))))
	jT = 3
	ao = int64(uint64(Dp|Dq<<16) >> 4)
	goto X
bo:
	if !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+2)) >= 1<<48 {
		panic(oob{})
	}
	LS = int32(*(*uint16)(unsafe.Add(a, uint64(l3))))
	jT = 2
	ao = base.I64_extend_i32_u(int32(uint32(LS) >> 4))
	goto X
bq:
	so = bC
	goto br
bs:
	if guarded && uint64(l0+29944) >= m.MaxMem || !guarded && uint64(l0+29944)|(m.MemSize.Load()-uint64(l0+29944+4)) >= 1<<48 {
		panic(oob{})
	}
	Dr = int64(*(*uint32)(unsafe.Add(a, uint64(l0+29944))))
	ox = Dr
	goto bt
Y:
	if !(uint64(ao) <= 65536) {
		sr = l1 + so - ao + 65504
		if !guarded && uint64(l0+30344)|(m.MemSize.Load()-uint64(l0+30344+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(l0+30344))) = sr
		qD = 2
		oy = ao + sr - 65536
		goto Z
	}
	sq = l0 + 30364
	if !guarded && uint64(l0+30344)|(m.MemSize.Load()-uint64(l0+30344+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+30344))) = sq
	qD = 0
	oy = sq + ao
	goto Z
bu:
	if uint64(l4) < uint64(mJ) {
		bH = -20
		goto f
	}
	oz = l3 + jT
	ss = *(*int64)(unsafe.Add(a, uint64(l0+30344)))
	LU = *(*int32)(unsafe.Add(a, uint64(l0+30360)))
	if LU == 2 {
		goto eo
	}
	if ao == 0 {
		goto aD
	}
	base.MemoryCopy64(m, ss, oz, ao)
aD:
	if guarded && uint64(l0+30144) >= m.MaxMem || !guarded && uint64(l0+30144)|(m.MemSize.Load()-uint64(l0+30144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+30144))) = ao
	Ds = *(*int64)(unsafe.Add(a, uint64(l0+30344)))
	if guarded && uint64(l0+30112) >= m.MaxMem || !guarded && uint64(l0+30112)|(m.MemSize.Load()-uint64(l0+30112+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+30112))) = Ds
	j = ar
	ap = mJ
	goto e
eo:
	oA = ao - 65536
	if oA != 0 {
		goto ep
	}
eq:
	base.MemoryCopy64(m, l0+30364, oA+oz, int64(65536))
	goto aD
ep:
	base.MemoryCopy64(m, ss, oz, oA)
	goto eq
b2:
	if uint64(l4) < 4 {
		j = ar
		ap = -20
		goto e
	}
	if !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+2)) >= 1<<48 {
		panic(oob{})
	}
	Dt = int64(*(*uint16)(unsafe.Add(a, uint64(l3))))
	if !guarded && uint64(l3+2)|(m.MemSize.Load()-uint64(l3+2+1)) >= 1<<48 {
		panic(oob{})
	}
	Du = int64(*(*uint8)(unsafe.Add(a, uint64(l3+2))))
	mK = 3
	aH = int64(uint64(Dt|Du<<16) >> 4)
	goto aa
b1:
	su = 2
	if l4 == su {
		j = ar
		ap = -20
		goto e
	}
	if !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+2)) >= 1<<48 {
		panic(oob{})
	}
	LV = int32(*(*uint16)(unsafe.Add(a, uint64(l3))))
	mK = su
	aH = base.I64_extend_i32_u(int32(uint32(LV) >> 4))
	goto aa
b3:
	sw = bC
	goto b4
b5:
	if guarded && uint64(l0+29944) >= m.MaxMem || !guarded && uint64(l0+29944)|(m.MemSize.Load()-uint64(l0+29944+4)) >= 1<<48 {
		panic(oob{})
	}
	Dv = int64(*(*uint32)(unsafe.Add(a, uint64(l0+29944))))
	oB = Dv
	goto b6
ab:
	if !(uint64(aH) <= 65536) {
		sz = l1 + sw - aH + 65504
		if !guarded && uint64(l0+30344)|(m.MemSize.Load()-uint64(l0+30344+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(l0+30344))) = sz
		qE = 2
		oC = aH + sz - 65536
		goto ac
	}
	sy = l0 + 30364
	if !guarded && uint64(l0+30344)|(m.MemSize.Load()-uint64(l0+30344+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+30344))) = sy
	qE = 0
	oC = sy + aH
	goto ac
b7:
	sB = aH - 65536
	if sB != 0 {
		goto er
	}
es:
	LY = int32(*(*uint8)(unsafe.Add(a, uint64(jU))))
	base.MemoryFill64(m, l0+30364, LY, int64(65536))
	goto ad
er:
	base.MemoryFill64(m, sA, AF, sB)
	goto es
bv:
	if guarded && uint64(l0+29944) >= m.MaxMem || !guarded && uint64(l0+29944)|(m.MemSize.Load()-uint64(l0+29944+4)) >= 1<<48 {
		panic(oob{})
	}
	sC = int64(*(*uint32)(unsafe.Add(a, uint64(l0+29944))))
	if uint64(l2) < uint64(sC) {
		goto et
	}
	sD = sC
eu:
	sG = sD
	goto by
et:
	sD = l2
	goto eu
bw:
	sF = sE
	goto bx
bB:
	if oD != fn {
		goto ev
	}
	tc = mL
ew:
	j2 = tc
	goto bM
bz:
	if AG == -1 {
		goto ex
	}
	if uint64(fn) <= uint64(jV) {
		dc = mM
		goto o
	}
	if !guarded && uint64(aX+1)|(m.MemSize.Load()-uint64(aX+1+1)) >= 1<<48 {
		panic(oob{})
	}
	L3 = int32(*(*uint8)(unsafe.Add(a, uint64(aX+1))))
	oD = aX + 2
	nH = L3 | qF<<8 - 32768
	goto bA
ex:
	sI = aX + 3
	if uint64(fn) < uint64(sI) {
		dc = mM
		goto o
	}
	if !guarded && uint64(jV)|(m.MemSize.Load()-uint64(jV+2)) >= 1<<48 {
		panic(oob{})
	}
	L0 = int32(*(*uint16)(unsafe.Add(a, uint64(jV))))
	AH = L0 + 32512
	*(*int32)(unsafe.Add(a, uint64(sH))) = AH
	gi = sI
	nI = AH
	goto bC
bE:
	AL = 0
	*(*int32)(unsafe.Add(a, uint64(aL)+120)) = AL
	base.MemoryFill64(m, aL, AL, int64(106))
	sS = -20
	m.StepsLeft = b - 1
	sT = Fn8437(m, aL, aL+124, aL+120, fo, sJ)
	a = m.M
	b = m.StepsLeft
	if 18446744073709551496 < uint64(sT) {
		a2 = sS
		goto g
	}
	AM = *(*int32)(unsafe.Add(a, uint64(aL)+120))
	if 9 < uint32(AM) {
		a2 = sS
		goto g
	}
	Mb = *(*int32)(unsafe.Add(a, uint64(aL)+124))
	m.StepsLeft = b - 1
	Fn8429(m, fp, aL, Mb, jW, jX, AM, oE)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0))) = fp
	a2 = sT
	goto g
bF:
	if L5 == 0 {
		goto ey
	}
	sM = 0
	if L7 == 0 {
		a2 = sM
		goto g
	}
	if uint32(nI) < 25 {
		a2 = sM
		goto g
	}
	sN = base.I64_extend_i32_u(int32(64))
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sO = sN - 8
	if sO != 0 {
		sN = sO
		goto ez
	}
	sP = 0
	sQ = sP
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sR = sQ - -64
	if sR != 64 {
		sQ = sR
		goto eA
	}
	a2 = sP
	goto g
bD:
	if sJ == 0 {
		goto eB
	}
	if !guarded && uint64(fo)|(m.MemSize.Load()-uint64(fo+1)) >= 1<<48 {
		panic(oob{})
	}
	AJ = int32(*(*uint8)(unsafe.Add(a, uint64(fo))))
	if uint32(AI) < uint32(AJ) {
		goto eC
	}
	d9 = base.I64_extend_i32_u(AJ)
	if guarded && uint64(jX+d9) >= m.MaxMem || !guarded && uint64(jX+d9)|(m.MemSize.Load()-uint64(jX+d9+1)) >= 1<<48 {
		panic(oob{})
	}
	L9 = int32(*(*uint8)(unsafe.Add(a, uint64(jX+d9))))
	if guarded && uint64(jW+d9<<2) >= m.MaxMem || !guarded && uint64(jW+d9<<2)|(m.MemSize.Load()-uint64(jW+d9<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	Ma = *(*int32)(unsafe.Add(a, uint64(jW+d9<<2)))
	AK = 0
	if guarded && uint64(l0+43) >= m.MaxMem || !guarded && uint64(l0+43)|(m.MemSize.Load()-uint64(l0+43+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0+43))) = uint8(AK)
	if guarded && uint64(fp) >= m.MaxMem || !guarded && uint64(fp)|(m.MemSize.Load()-uint64(fp+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(fp))) = 0
	*(*int32)(unsafe.Add(a, uint64(l0+44))) = Ma
	*(*uint8)(unsafe.Add(a, uint64(l0+42))) = uint8(L9)
	*(*uint16)(unsafe.Add(a, uint64(l0+40))) = uint16(AK)
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0))) = fp
	a2 = 1
	goto g
eB:
	a2 = -72
	goto g
eC:
	a2 = -20
	goto g
ey:
	a2 = -20
	goto g
bH:
	AQ = 0
	*(*int32)(unsafe.Add(a, uint64(aM)+120)) = AQ
	base.MemoryFill64(m, aM, AQ, int64(106))
	s1 = -20
	m.StepsLeft = b - 1
	s2 = Fn8437(m, aM, aM+124, aM+120, fr, sU)
	a = m.M
	b = m.StepsLeft
	if 18446744073709551496 < uint64(s2) {
		a4 = s1
		goto h
	}
	AR = *(*int32)(unsafe.Add(a, uint64(aM)+120))
	if 8 < uint32(AR) {
		a4 = s1
		goto h
	}
	Mg = *(*int32)(unsafe.Add(a, uint64(aM)+124))
	m.StepsLeft = b - 1
	Fn8429(m, fq, aM, Mg, jY, jZ, AR, oE)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(a3) >= m.MaxMem || !guarded && uint64(a3)|(m.MemSize.Load()-uint64(a3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a3))) = fq
	a4 = s2
	goto h
bI:
	if Mc == 0 {
		goto eD
	}
	sV = 0
	if Md == 0 {
		a4 = sV
		goto h
	}
	if uint32(nI) < 25 {
		a4 = sV
		goto h
	}
	sW = base.I64_extend_i32_u(int32(32))
eE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sX = sW - 8
	if sX != 0 {
		sW = sX
		goto eE
	}
	sY = 0
	sZ = sY
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s0 = sZ - -64
	if s0 != 64 {
		sZ = s0
		goto eF
	}
	a4 = sY
	goto h
bG:
	if sU == 0 {
		goto eG
	}
	if guarded && uint64(fr) >= m.MaxMem || !guarded && uint64(fr)|(m.MemSize.Load()-uint64(fr+1)) >= 1<<48 {
		panic(oob{})
	}
	AO = int32(*(*uint8)(unsafe.Add(a, uint64(fr))))
	if uint32(AN) < uint32(AO) {
		goto eH
	}
	ea = base.I64_extend_i32_u(AO)
	if guarded && uint64(jZ+ea) >= m.MaxMem || !guarded && uint64(jZ+ea)|(m.MemSize.Load()-uint64(jZ+ea+1)) >= 1<<48 {
		panic(oob{})
	}
	Me = int32(*(*uint8)(unsafe.Add(a, uint64(jZ+ea))))
	if guarded && uint64(jY+ea<<2) >= m.MaxMem || !guarded && uint64(jY+ea<<2)|(m.MemSize.Load()-uint64(jY+ea<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	Mf = *(*int32)(unsafe.Add(a, uint64(jY+ea<<2)))
	AP = 0
	if guarded && uint64(l0+4147) >= m.MaxMem || !guarded && uint64(l0+4147)|(m.MemSize.Load()-uint64(l0+4147+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0+4147))) = uint8(AP)
	if guarded && uint64(fq) >= m.MaxMem || !guarded && uint64(fq)|(m.MemSize.Load()-uint64(fq+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(fq))) = 0
	*(*int32)(unsafe.Add(a, uint64(l0+4148))) = Mf
	*(*uint8)(unsafe.Add(a, uint64(l0+4146))) = uint8(Me)
	*(*uint16)(unsafe.Add(a, uint64(l0+4144))) = uint16(AP)
	if guarded && uint64(a3) >= m.MaxMem || !guarded && uint64(a3)|(m.MemSize.Load()-uint64(a3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a3))) = fq
	a4 = 1
	goto h
eG:
	a4 = -72
	goto h
eH:
	a4 = -20
	goto h
eD:
	a4 = -20
	goto h
bK:
	AV = 0
	*(*int32)(unsafe.Add(a, uint64(aN)+120)) = AV
	base.MemoryFill64(m, aN, AV, int64(106))
	ta = -20
	m.StepsLeft = b - 1
	tb = Fn8437(m, aN, aN+124, aN+120, ft, s3)
	a = m.M
	b = m.StepsLeft
	if 18446744073709551496 < uint64(tb) {
		a6 = ta
		goto i
	}
	AW = *(*int32)(unsafe.Add(a, uint64(aN)+120))
	if 9 < uint32(AW) {
		a6 = ta
		goto i
	}
	Ml = *(*int32)(unsafe.Add(a, uint64(aN)+124))
	m.StepsLeft = b - 1
	Fn8429(m, fs, aN, Ml, j0, j1, AW, oE)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(a5) >= m.MaxMem || !guarded && uint64(a5)|(m.MemSize.Load()-uint64(a5+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a5))) = fs
	a6 = tb
	goto i
bL:
	if Mh == 0 {
		goto eI
	}
	s4 = 0
	if Mi == 0 {
		a6 = s4
		goto i
	}
	if uint32(nI) < 25 {
		a6 = s4
		goto i
	}
	s5 = base.I64_extend_i32_u(int32(64))
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s6 = s5 - 8
	if s6 != 0 {
		s5 = s6
		goto eJ
	}
	s7 = 0
	s8 = s7
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s9 = s8 - -64
	if s9 != 64 {
		s8 = s9
		goto eK
	}
	a6 = s7
	goto i
bJ:
	if s3 == 0 {
		goto eL
	}
	if guarded && uint64(ft) >= m.MaxMem || !guarded && uint64(ft)|(m.MemSize.Load()-uint64(ft+1)) >= 1<<48 {
		panic(oob{})
	}
	AT = int32(*(*uint8)(unsafe.Add(a, uint64(ft))))
	if uint32(AS) < uint32(AT) {
		goto eM
	}
	eb = base.I64_extend_i32_u(AT)
	if guarded && uint64(j1+eb) >= m.MaxMem || !guarded && uint64(j1+eb)|(m.MemSize.Load()-uint64(j1+eb+1)) >= 1<<48 {
		panic(oob{})
	}
	Mj = int32(*(*uint8)(unsafe.Add(a, uint64(j1+eb))))
	if guarded && uint64(j0+eb<<2) >= m.MaxMem || !guarded && uint64(j0+eb<<2)|(m.MemSize.Load()-uint64(j0+eb<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	Mk = *(*int32)(unsafe.Add(a, uint64(j0+eb<<2)))
	AU = 0
	if guarded && uint64(l0+6203) >= m.MaxMem || !guarded && uint64(l0+6203)|(m.MemSize.Load()-uint64(l0+6203+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0+6203))) = uint8(AU)
	if guarded && uint64(fs) >= m.MaxMem || !guarded && uint64(fs)|(m.MemSize.Load()-uint64(fs+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(fs))) = 0
	*(*int32)(unsafe.Add(a, uint64(l0+6204))) = Mk
	*(*uint8)(unsafe.Add(a, uint64(l0+6202))) = uint8(Mj)
	*(*uint16)(unsafe.Add(a, uint64(l0+6200))) = uint16(AU)
	if guarded && uint64(a5) >= m.MaxMem || !guarded && uint64(a5)|(m.MemSize.Load()-uint64(a5+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a5))) = fs
	a6 = 1
	goto i
eL:
	a6 = -72
	goto i
eM:
	a6 = -20
	goto i
eI:
	a6 = -20
	goto i
ev:
	tc = -20
	goto ew
bN:
	eQ = j2
	eR = j
	goto s
bP:
	DB = m.G0
	d = DB - 464
	m.G0 = d
	if !guarded && uint64(l0+30360)|(m.MemSize.Load()-uint64(l0+30360+4)) >= 1<<48 {
		panic(oob{})
	}
	A0 = *(*int32)(unsafe.Add(a, uint64(l0+30360)))
	if A0 == 1 {
		goto eN
	}
	tf = 0
	if tf < l2 {
		goto eO
	}
	tg = tf
eP:
	aY = l1 + tg
eQ:
	th = *(*int64)(unsafe.Add(a, uint64(l0+30112)))
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+464)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+456)) = th
	oF = *(*int64)(unsafe.Add(a, uint64(l0+30352)))
	if at == 0 {
		goto eR
	}
	aq = *(*int64)(unsafe.Add(a, uint64(l0+29912)))
	a7 = *(*int64)(unsafe.Add(a, uint64(l0+29904)))
	if guarded && uint64(l0+29896) >= m.MaxMem || !guarded && uint64(l0+29896)|(m.MemSize.Load()-uint64(l0+29896+8)) >= 1<<48 {
		panic(oob{})
	}
	ab = *(*int64)(unsafe.Add(a, uint64(l0+29896)))
	A1 = 0
	base.MemoryFill64(m, d+256, A1, int64(192))
	base.MemoryFill64(m, d+144, A1, int64(88))
	*(*int32)(unsafe.Add(a, uint64(l0+30004))) = 1
	if guarded && uint64(l0+26684) >= m.MaxMem || !guarded && uint64(l0+26684)|(m.MemSize.Load()-uint64(l0+26684+4)) >= 1<<48 {
		panic(oob{})
	}
	oG = int64(*(*uint32)(unsafe.Add(a, uint64(l0+26684))))
	*(*int64)(unsafe.Add(a, uint64(d)+232)) = oG
	oH = int64(*(*uint32)(unsafe.Add(a, uint64(l0+26688))))
	*(*int64)(unsafe.Add(a, uint64(d)+240)) = oH
	oI = int64(*(*uint32)(unsafe.Add(a, uint64(l0+26692))))
	*(*int64)(unsafe.Add(a, uint64(d)+248)) = oI
	a8 = -20
	if B == 0 {
		ac = d
		ad = a8
		ae = j
		goto a
	}
	*(*int64)(unsafe.Add(a, uint64(d)+168)) = e
	ti = 8
	gj = e + ti
	*(*int64)(unsafe.Add(a, uint64(d)+176)) = gj
	if uint64(ti) <= uint64(B) {
		goto eS
	}
	*(*int64)(unsafe.Add(a, uint64(d)+160)) = e
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+1)) >= 1<<48 {
		panic(oob{})
	}
	ed = int64(*(*uint8)(unsafe.Add(a, uint64(e))))
	*(*int64)(unsafe.Add(a, uint64(d)+144)) = ed
	tk = B - 2
	if uint64(tk) <= 5 {
		goto eT
	}
	tr = ed
eU:
	if guarded && uint64(B+e-1) >= m.MaxMem || !guarded && uint64(B+e-1)|(m.MemSize.Load()-uint64(B+e-1+1)) >= 1<<48 {
		panic(oob{})
	}
	A3 = int32(*(*uint8)(unsafe.Add(a, uint64(B+e-1))))
	if A3 == 0 {
		ac = d
		ad = a8
		ae = j
		goto a
	}
	A4 = base.I32_clz(A3) - base.I32_wrap_i64(B)<<3 + 41
	*(*int32)(unsafe.Add(a, uint64(d)+152)) = A4
	fu = e
	mO = tr
	A5 = A4
eV:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	j3 = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(j3+4) >= m.MaxMem || !guarded && uint64(j3+4)|(m.MemSize.Load()-uint64(j3+4+4)) >= 1<<48 {
		panic(oob{})
	}
	lS = *(*int32)(unsafe.Add(a, uint64(j3+4)))
	dG = lS + A5
	*(*int32)(unsafe.Add(a, uint64(d)+152)) = dG
	if guarded && uint64(base.I64_extend_i32_u(lS)<<2+516960) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(lS)<<2+516960)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(lS)<<2+516960+4)) >= 1<<48 {
		panic(oob{})
	}
	DJ = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(lS)<<2+516960))))
	ts = DJ & int64(uint64(mO)>>(uint(base.I64_extend_i32_u(0-dG))%64))
	*(*int64)(unsafe.Add(a, uint64(d)+184)) = ts
	if 65 <= uint32(dG) {
		goto eW
	}
	if uint64(gj) <= uint64(fu) {
		goto eX
	}
	if fu == e {
		goto eY
	}
	A7 = int32(uint32(dG) >> 3)
	if uint64(fu-base.I64_extend_i32_u(A7)) < uint64(e) {
		goto eZ
	}
	qG = A7
e0:
	A8 = dG - qG<<3
	*(*int32)(unsafe.Add(a, uint64(d)+152)) = A8
	gm = fu - base.I64_extend_i32_u(qG)
	*(*int64)(unsafe.Add(a, uint64(d)+160)) = gm
	if guarded && uint64(gm) >= m.MaxMem || !guarded && uint64(gm)|(m.MemSize.Load()-uint64(gm+8)) >= 1<<48 {
		panic(oob{})
	}
	tv = *(*int64)(unsafe.Add(a, uint64(gm)))
	*(*int64)(unsafe.Add(a, uint64(d)+144)) = tv
	gn = tv
	nL = A8
	bI = gm
M:
	tw = j3 + 8
	*(*int64)(unsafe.Add(a, uint64(d)+192)) = tw
	j4 = *(*int64)(unsafe.Add(a, uint64(l0+16)))
	if guarded && uint64(j4+4) >= m.MaxMem || !guarded && uint64(j4+4)|(m.MemSize.Load()-uint64(j4+4+4)) >= 1<<48 {
		panic(oob{})
	}
	lT = *(*int32)(unsafe.Add(a, uint64(j4+4)))
	dH = lT + nL
	*(*int32)(unsafe.Add(a, uint64(d)+152)) = dH
	if guarded && uint64(base.I64_extend_i32_u(lT)<<2+516960) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(lT)<<2+516960)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(lT)<<2+516960+4)) >= 1<<48 {
		panic(oob{})
	}
	DK = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(lT)<<2+516960))))
	tx = DK & int64(uint64(gn)>>(uint(base.I64_extend_i32_u(0-dH))%64))
	*(*int64)(unsafe.Add(a, uint64(d)+200)) = tx
	if 65 <= uint32(dH) {
		goto e1
	}
	if uint64(gj) <= uint64(bI) {
		goto e2
	}
	if bI == e {
		gr = gn
		nM = dH
		bJ = bI
		goto N
	}
	Ba = int32(uint32(dH) >> 3)
	if uint64(bI-base.I64_extend_i32_u(Ba)) < uint64(e) {
		goto e3
	}
	qH = Ba
e4:
	Bb = dH - qH<<3
	*(*int32)(unsafe.Add(a, uint64(d)+152)) = Bb
	gq = bI - base.I64_extend_i32_u(qH)
	*(*int64)(unsafe.Add(a, uint64(d)+160)) = gq
	if guarded && uint64(gq) >= m.MaxMem || !guarded && uint64(gq)|(m.MemSize.Load()-uint64(gq+8)) >= 1<<48 {
		panic(oob{})
	}
	tA = *(*int64)(unsafe.Add(a, uint64(gq)))
	*(*int64)(unsafe.Add(a, uint64(d)+144)) = tA
	gr = tA
	nM = Bb
	bJ = gq
N:
	tB = 8
	tC = j4 + tB
	*(*int64)(unsafe.Add(a, uint64(d)+208)) = tC
	j5 = *(*int64)(unsafe.Add(a, uint64(l0+tB)))
	if guarded && uint64(j5+4) >= m.MaxMem || !guarded && uint64(j5+4)|(m.MemSize.Load()-uint64(j5+4+4)) >= 1<<48 {
		panic(oob{})
	}
	lU = *(*int32)(unsafe.Add(a, uint64(j5+4)))
	dI = lU + nM
	*(*int32)(unsafe.Add(a, uint64(d)+152)) = dI
	if guarded && uint64(base.I64_extend_i32_u(lU)<<2+516960) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(lU)<<2+516960)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(lU)<<2+516960+4)) >= 1<<48 {
		panic(oob{})
	}
	DL = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(lU)<<2+516960))))
	tD = DL & int64(uint64(gr)>>(uint(base.I64_extend_i32_u(0-dI))%64))
	*(*int64)(unsafe.Add(a, uint64(d)+216)) = tD
	if 65 <= uint32(dI) {
		goto e5
	}
	if uint64(gj) <= uint64(bJ) {
		goto e6
	}
	if bJ == e {
		mP = gr
		lV = dI
		j6 = bJ
		goto O
	}
	Bd = int32(uint32(dI) >> 3)
	if uint64(bJ-base.I64_extend_i32_u(Bd)) < uint64(e) {
		goto e7
	}
	qI = Bd
e8:
	Be = dI - qI<<3
	*(*int32)(unsafe.Add(a, uint64(d)+152)) = Be
	gt = bJ - base.I64_extend_i32_u(qI)
	*(*int64)(unsafe.Add(a, uint64(d)+160)) = gt
	if guarded && uint64(gt) >= m.MaxMem || !guarded && uint64(gt)|(m.MemSize.Load()-uint64(gt+8)) >= 1<<48 {
		panic(oob{})
	}
	tG = *(*int64)(unsafe.Add(a, uint64(gt)))
	*(*int64)(unsafe.Add(a, uint64(d)+144)) = tG
	mP = tG
	lV = Be
	j6 = gt
O:
	if at < 8 {
		goto e9
	}
	nN = 8
fa:
	ee = d + 232
	tH = j5 + 8
	*(*int64)(unsafe.Add(a, uint64(d)+224)) = tH
	if at <= 0 {
		goto fb
	}
	bK = d + 256
	fv = mP
	fw = oH
	jq = lV
	dd = j6
	tI = base.I64_extend_i32_u(nN)
	gu = oG
	oK = tD
	oL = base.I64_extend_i32_u(at - 1)
	oM = ts
	oN = tx
	oO = oI
fc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = 3
	a9 = tH + oK<<(uint(ef)%64)
	de = 2
	if guarded && uint64(a9+de) >= m.MaxMem || !guarded && uint64(a9+de)|(m.MemSize.Load()-uint64(a9+de+1)) >= 1<<48 {
		panic(oob{})
	}
	nO = int32(*(*uint8)(unsafe.Add(a, uint64(a9+de))))
	aO = tw + oM<<(uint(ef)%64)
	if guarded && uint64(aO+de) >= m.MaxMem || !guarded && uint64(aO+de)|(m.MemSize.Load()-uint64(aO+de+1)) >= 1<<48 {
		panic(oob{})
	}
	nP = int32(*(*uint8)(unsafe.Add(a, uint64(aO+de))))
	df = tC + oN<<(uint(ef)%64)
	if guarded && uint64(df) >= m.MaxMem || !guarded && uint64(df)|(m.MemSize.Load()-uint64(df+2)) >= 1<<48 {
		panic(oob{})
	}
	DM = int64(*(*uint16)(unsafe.Add(a, uint64(df))))
	if guarded && uint64(a9) >= m.MaxMem || !guarded && uint64(a9)|(m.MemSize.Load()-uint64(a9+2)) >= 1<<48 {
		panic(oob{})
	}
	DN = int64(*(*uint16)(unsafe.Add(a, uint64(a9))))
	if guarded && uint64(aO) >= m.MaxMem || !guarded && uint64(aO)|(m.MemSize.Load()-uint64(aO+2)) >= 1<<48 {
		panic(oob{})
	}
	DO = int64(*(*uint16)(unsafe.Add(a, uint64(aO))))
	dg = 4
	if !guarded && uint64(df+dg)|(m.MemSize.Load()-uint64(df+dg+4)) >= 1<<48 {
		panic(oob{})
	}
	Bf = *(*int32)(unsafe.Add(a, uint64(df+dg)))
	if !guarded && uint64(a9+dg)|(m.MemSize.Load()-uint64(a9+dg+4)) >= 1<<48 {
		panic(oob{})
	}
	tJ = int64(*(*uint32)(unsafe.Add(a, uint64(a9+dg))))
	lW = int32(*(*uint8)(unsafe.Add(a, uint64(df+ef))))
	lX = int32(*(*uint8)(unsafe.Add(a, uint64(a9+ef))))
	if !guarded && uint64(aO+ef)|(m.MemSize.Load()-uint64(aO+ef+1)) >= 1<<48 {
		panic(oob{})
	}
	lY = int32(*(*uint8)(unsafe.Add(a, uint64(aO+ef))))
	if !guarded && uint64(aO+dg)|(m.MemSize.Load()-uint64(aO+dg+4)) >= 1<<48 {
		panic(oob{})
	}
	nQ = *(*int32)(unsafe.Add(a, uint64(aO+dg)))
	lZ = int32(*(*uint8)(unsafe.Add(a, uint64(df+de))))
	if 2 <= uint32(lZ) {
		goto fd
	}
	if lZ == 0 {
		goto fe
	}
	Bh = jq + 1
	*(*int32)(unsafe.Add(a, uint64(d)+152)) = Bh
	gv = base.I64_extend_i32_u(Bf+base.B2i32(nQ == 0)) + int64(uint64(fv<<(uint(base.I64_extend_i32_u(jq))%64))>>63)
	if gv == 3 {
		goto ff
	}
	if guarded && uint64(ee+gv<<3) >= m.MaxMem || !guarded && uint64(ee+gv<<3)|(m.MemSize.Load()-uint64(ee+gv<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	tO = *(*int64)(unsafe.Add(a, uint64(ee+gv<<3)))
	if tO == 0 {
		goto fg
	}
	oP = tO
fh:
	if gv == 1 {
		tQ = oP
		tR = oO
		goto fi
	}
	tP = oP
fj:
	*(*int64)(unsafe.Add(a, uint64(d)+248)) = fw
	tQ = tP
	tR = fw
fi:
	j7 = gu
	gw = tQ
	mQ = tR
	l6 = Bh
aE:
	*(*int64)(unsafe.Add(a, uint64(d)+232)) = gw
	*(*int64)(unsafe.Add(a, uint64(d)+240)) = j7
	if nO == 0 {
		goto fk
	}
	Bi = nO + l6
	*(*int32)(unsafe.Add(a, uint64(d)+152)) = Bi
	tS = int64(uint64(fv<<(uint(base.I64_extend_i32_u(l6))%64))>>(uint(base.I64_extend_i32_u(0-nO))%64)) + tJ
	dJ = Bi
fl:
	if uint32((lZ+(nO+nP))&255) < 31 {
		bt = fv
		ba = dd
		f6 = dJ
		goto z
	}
	if 65 <= uint32(dJ) {
		goto fm
	}
	if uint64(gj) <= uint64(dd) {
		goto fn
	}
	if dd == e {
		bt = fv
		ba = dd
		f6 = dJ
		goto z
	}
	Bk = int32(uint32(dJ) >> 3)
	if uint64(dd-base.I64_extend_i32_u(Bk)) < uint64(e) {
		goto fo
	}
	qJ = Bk
fp:
	Bl = dJ - qJ<<3
	*(*int32)(unsafe.Add(a, uint64(d)+152)) = Bl
	gy = dd - base.I64_extend_i32_u(qJ)
	*(*int64)(unsafe.Add(a, uint64(d)+160)) = gy
	if guarded && uint64(gy) >= m.MaxMem || !guarded && uint64(gy)|(m.MemSize.Load()-uint64(gy+8)) >= 1<<48 {
		panic(oob{})
	}
	tV = *(*int64)(unsafe.Add(a, uint64(gy)))
	*(*int64)(unsafe.Add(a, uint64(d)+144)) = tV
	bt = tV
	ba = gy
	f6 = Bl
z:
	tW = base.I64_extend_i32_u(nQ)
	if nP == 0 {
		goto fq
	}
	Bm = f6 + nP
	*(*int32)(unsafe.Add(a, uint64(d)+152)) = Bm
	tX = int64(uint64(bt<<(uint(base.I64_extend_i32_u(f6))%64))>>(uint(base.I64_extend_i32_u(0-nP))%64)) + tW
	qK = Bm
fr:
	if oL == 0 {
		kb = bt
		jr = qK
		gB = ba
		kc = oK
		kd = oM
		ke = oN
		goto A
	}
	Bn = qK + lY
	Bo = Bn + lX
	dK = Bo + lW
	*(*int32)(unsafe.Add(a, uint64(d)+152)) = dK
	bb = 2
	bc = 516960
	if guarded && uint64(base.I64_extend_i32_u(lY)<<(uint(bb)%64)+bc) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(lY)<<(uint(bb)%64)+bc)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(lY)<<(uint(bb)%64)+bc+4)) >= 1<<48 {
		panic(oob{})
	}
	DP = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(lY)<<(uint(bb)%64)+bc))))
	qL = 0
	j8 = DP&int64(uint64(bt)>>(uint(base.I64_extend_i32_u(qL-Bn))%64)) + DO
	*(*int64)(unsafe.Add(a, uint64(d)+184)) = j8
	if guarded && uint64(base.I64_extend_i32_u(lX)<<(uint(bb)%64)+bc) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(lX)<<(uint(bb)%64)+bc)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(lX)<<(uint(bb)%64)+bc+4)) >= 1<<48 {
		panic(oob{})
	}
	DQ = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(lX)<<(uint(bb)%64)+bc))))
	j9 = DQ&int64(uint64(bt)>>(uint(base.I64_extend_i32_u(qL-Bo))%64)) + DN
	*(*int64)(unsafe.Add(a, uint64(d)+216)) = j9
	if guarded && uint64(base.I64_extend_i32_u(lW)<<(uint(bb)%64)+bc) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(lW)<<(uint(bb)%64)+bc)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(lW)<<(uint(bb)%64)+bc+4)) >= 1<<48 {
		panic(oob{})
	}
	DR = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(lW)<<(uint(bb)%64)+bc))))
	ka = DR&int64(uint64(bt)>>(uint(base.I64_extend_i32_u(qL-dK))%64)) + DM
	*(*int64)(unsafe.Add(a, uint64(d)+200)) = ka
	if 65 <= uint32(dK) {
		goto fs
	}
	if uint64(gj) <= uint64(ba) {
		goto ft
	}
	if ba == e {
		kb = bt
		jr = dK
		gB = ba
		kc = j9
		kd = j8
		ke = ka
		goto A
	}
	Bq = int32(uint32(dK) >> 3)
	if uint64(ba-base.I64_extend_i32_u(Bq)) < uint64(e) {
		goto fu
	}
	qM = Bq
fv:
	Br = dK - qM<<3
	*(*int32)(unsafe.Add(a, uint64(d)+152)) = Br
	gA = ba - base.I64_extend_i32_u(qM)
	*(*int64)(unsafe.Add(a, uint64(d)+160)) = gA
	if guarded && uint64(gA) >= m.MaxMem || !guarded && uint64(gA)|(m.MemSize.Load()-uint64(gA+8)) >= 1<<48 {
		panic(oob{})
	}
	t0 = *(*int64)(unsafe.Add(a, uint64(gA)))
	*(*int64)(unsafe.Add(a, uint64(d)+144)) = t0
	kb = t0
	jr = Br
	gB = gA
	kc = j9
	kd = j8
	ke = ka
A:
	if guarded && uint64(bK) >= m.MaxMem || !guarded && uint64(bK)|(m.MemSize.Load()-uint64(bK+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bK))) = tX
	if !guarded && uint64(bK+16)|(m.MemSize.Load()-uint64(bK+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bK+16))) = gw
	*(*int64)(unsafe.Add(a, uint64(bK+8))) = tS
	t1 = 1
	t2 = tI - t1
	if t2 != 0 {
		bK = bK + 24
		fv = kb
		fw = j7
		jq = jr
		dd = gB
		tI = t2
		gu = gw
		oK = kc
		oL = oL - t1
		oM = kd
		oN = ke
		oO = mQ
		goto fc
	}
	oQ = j7
	Bs = jr
	t3 = gB
	oR = gw
	oS = mQ
	nR = nN
fw:
	if at <= nR {
		goto fx
	}
	gC = l0 + 30380
	oT = l0 + 95900
	eg = l0 + 30364
	t4 = aY - 32
	t5 = l0 + 30360
	h = l1
	fx = oQ
	gD = oF
	gE = oR
	oU = oS
	js = nR
fy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	DS = *(*int64)(unsafe.Add(a, uint64(d)+224))
	DT = *(*int64)(unsafe.Add(a, uint64(d)+216))
	eh = 3
	bd = DS + DT<<(uint(eh)%64)
	dh = 2
	if guarded && uint64(bd+dh) >= m.MaxMem || !guarded && uint64(bd+dh)|(m.MemSize.Load()-uint64(bd+dh+1)) >= 1<<48 {
		panic(oob{})
	}
	nS = int32(*(*uint8)(unsafe.Add(a, uint64(bd+dh))))
	DU = *(*int64)(unsafe.Add(a, uint64(d)+192))
	DV = *(*int64)(unsafe.Add(a, uint64(d)+184))
	aP = DU + DV<<(uint(eh)%64)
	if guarded && uint64(aP+dh) >= m.MaxMem || !guarded && uint64(aP+dh)|(m.MemSize.Load()-uint64(aP+dh+1)) >= 1<<48 {
		panic(oob{})
	}
	nT = int32(*(*uint8)(unsafe.Add(a, uint64(aP+dh))))
	DW = *(*int64)(unsafe.Add(a, uint64(d)+208))
	DX = *(*int64)(unsafe.Add(a, uint64(d)+200))
	di = DW + DX<<(uint(eh)%64)
	if guarded && uint64(di) >= m.MaxMem || !guarded && uint64(di)|(m.MemSize.Load()-uint64(di+2)) >= 1<<48 {
		panic(oob{})
	}
	DY = int64(*(*uint16)(unsafe.Add(a, uint64(di))))
	if guarded && uint64(bd) >= m.MaxMem || !guarded && uint64(bd)|(m.MemSize.Load()-uint64(bd+2)) >= 1<<48 {
		panic(oob{})
	}
	DZ = int64(*(*uint16)(unsafe.Add(a, uint64(bd))))
	if guarded && uint64(aP) >= m.MaxMem || !guarded && uint64(aP)|(m.MemSize.Load()-uint64(aP+2)) >= 1<<48 {
		panic(oob{})
	}
	D0 = int64(*(*uint16)(unsafe.Add(a, uint64(aP))))
	dj = 4
	if !guarded && uint64(di+dj)|(m.MemSize.Load()-uint64(di+dj+4)) >= 1<<48 {
		panic(oob{})
	}
	Bt = *(*int32)(unsafe.Add(a, uint64(di+dj)))
	if !guarded && uint64(bd+dj)|(m.MemSize.Load()-uint64(bd+dj+4)) >= 1<<48 {
		panic(oob{})
	}
	t6 = int64(*(*uint32)(unsafe.Add(a, uint64(bd+dj))))
	l7 = int32(*(*uint8)(unsafe.Add(a, uint64(di+eh))))
	l8 = int32(*(*uint8)(unsafe.Add(a, uint64(bd+eh))))
	if !guarded && uint64(aP+eh)|(m.MemSize.Load()-uint64(aP+eh+1)) >= 1<<48 {
		panic(oob{})
	}
	l9 = int32(*(*uint8)(unsafe.Add(a, uint64(aP+eh))))
	if !guarded && uint64(aP+dj)|(m.MemSize.Load()-uint64(aP+dj+4)) >= 1<<48 {
		panic(oob{})
	}
	nU = *(*int32)(unsafe.Add(a, uint64(aP+dj)))
	ma = int32(*(*uint8)(unsafe.Add(a, uint64(di+dh))))
	if 2 <= uint32(ma) {
		goto fz
	}
	if ma == 0 {
		goto fA
	}
	Bv = *(*int32)(unsafe.Add(a, uint64(d)+152))
	*(*int32)(unsafe.Add(a, uint64(d)+152)) = Bv + 1
	D2 = *(*int64)(unsafe.Add(a, uint64(d)+144))
	gF = base.I64_extend_i32_u(Bt+base.B2i32(nU == 0)) + int64(uint64(D2<<(uint(base.I64_extend_i32_u(Bv))%64))>>63)
	if gF == 3 {
		goto fB
	}
	if guarded && uint64(ee+gF<<3) >= m.MaxMem || !guarded && uint64(ee+gF<<3)|(m.MemSize.Load()-uint64(ee+gF<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	ub = *(*int64)(unsafe.Add(a, uint64(ee+gF<<3)))
	if ub == 0 {
		goto fC
	}
	oV = ub
fD:
	if gF == 1 {
		ud = oV
		ue = oU
		goto fE
	}
	uc = oV
fF:
	*(*int64)(unsafe.Add(a, uint64(d)+248)) = fx
	ud = uc
	ue = fx
fE:
	kf = gE
	fy = ud
	mR = ue
aF:
	*(*int64)(unsafe.Add(a, uint64(d)+232)) = fy
	*(*int64)(unsafe.Add(a, uint64(d)+240)) = kf
	if nS != 0 {
		goto fG
	}
	oW = t6
fH:
	if uint32((ma+(nS+nT))&255) < 31 {
		goto B
	}
	mb = *(*int32)(unsafe.Add(a, uint64(d)+152))
	if 65 <= uint32(mb) {
		goto fI
	}
	gG = *(*int64)(unsafe.Add(a, uint64(d)+160))
	D4 = *(*int64)(unsafe.Add(a, uint64(d)+176))
	if uint64(D4) <= uint64(gG) {
		goto fJ
	}
	oX = *(*int64)(unsafe.Add(a, uint64(d)+168))
	if gG == oX {
		goto B
	}
	Bx = int32(uint32(mb) >> 3)
	if uint64(gG-base.I64_extend_i32_u(Bx)) < uint64(oX) {
		goto fK
	}
	qN = Bx
fL:
	*(*int32)(unsafe.Add(a, uint64(d)+152)) = mb - qN<<3
	kh = gG - base.I64_extend_i32_u(qN)
	*(*int64)(unsafe.Add(a, uint64(d)+160)) = kh
	if guarded && uint64(kh) >= m.MaxMem || !guarded && uint64(kh)|(m.MemSize.Load()-uint64(kh+8)) >= 1<<48 {
		panic(oob{})
	}
	D6 = *(*int64)(unsafe.Add(a, uint64(kh)))
	*(*int64)(unsafe.Add(a, uint64(d)+144)) = D6
B:
	uf = base.I64_extend_i32_u(nU)
	if nT != 0 {
		goto fM
	}
	oY = uf
fN:
	if js == at-1 {
		goto C
	}
	Mn = *(*int32)(unsafe.Add(a, uint64(d)+152))
	Bz = Mn + l9
	BA = Bz + l8
	f7 = BA + l7
	*(*int32)(unsafe.Add(a, uint64(d)+152)) = f7
	be = 2
	bf = 516960
	if guarded && uint64(base.I64_extend_i32_u(l9)<<(uint(be)%64)+bf) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(l9)<<(uint(be)%64)+bf)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l9)<<(uint(be)%64)+bf+4)) >= 1<<48 {
		panic(oob{})
	}
	D8 = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(l9)<<(uint(be)%64)+bf))))
	oZ = *(*int64)(unsafe.Add(a, uint64(d)+144))
	qO = 0
	*(*int64)(unsafe.Add(a, uint64(d)+184)) = D8&int64(uint64(oZ)>>(uint(base.I64_extend_i32_u(qO-Bz))%64)) + D0
	if guarded && uint64(base.I64_extend_i32_u(l8)<<(uint(be)%64)+bf) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(l8)<<(uint(be)%64)+bf)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l8)<<(uint(be)%64)+bf+4)) >= 1<<48 {
		panic(oob{})
	}
	D9 = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(l8)<<(uint(be)%64)+bf))))
	*(*int64)(unsafe.Add(a, uint64(d)+216)) = D9&int64(uint64(oZ)>>(uint(base.I64_extend_i32_u(qO-BA))%64)) + DZ
	if guarded && uint64(base.I64_extend_i32_u(l7)<<(uint(be)%64)+bf) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(l7)<<(uint(be)%64)+bf)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l7)<<(uint(be)%64)+bf+4)) >= 1<<48 {
		panic(oob{})
	}
	Ea = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(l7)<<(uint(be)%64)+bf))))
	*(*int64)(unsafe.Add(a, uint64(d)+200)) = Ea&int64(uint64(oZ)>>(uint(base.I64_extend_i32_u(qO-f7))%64)) + DY
	if 65 <= uint32(f7) {
		goto fO
	}
	gH = *(*int64)(unsafe.Add(a, uint64(d)+160))
	Eb = *(*int64)(unsafe.Add(a, uint64(d)+176))
	if uint64(Eb) <= uint64(gH) {
		goto fP
	}
	o0 = *(*int64)(unsafe.Add(a, uint64(d)+168))
	if gH == o0 {
		goto C
	}
	BB = int32(uint32(f7) >> 3)
	if uint64(gH-base.I64_extend_i32_u(BB)) < uint64(o0) {
		goto fQ
	}
	qP = BB
fR:
	*(*int32)(unsafe.Add(a, uint64(d)+152)) = f7 - qP<<3
	kj = gH - base.I64_extend_i32_u(qP)
	*(*int64)(unsafe.Add(a, uint64(d)+160)) = kj
	if guarded && uint64(kj) >= m.MaxMem || !guarded && uint64(kj)|(m.MemSize.Load()-uint64(kj+8)) >= 1<<48 {
		panic(oob{})
	}
	Ed = *(*int64)(unsafe.Add(a, uint64(kj)))
	*(*int64)(unsafe.Add(a, uint64(d)+144)) = Ed
C:
	Mo = *(*int32)(unsafe.Add(a, uint64(t5)))
	if Mo == 2 {
		goto fS
	}
	ax = *(*int64)(unsafe.Add(a, uint64(d)+456))
	aI = d + 256 + base.I64_extend_i32_u(js&7)*24
	if guarded && uint64(aI) >= m.MaxMem || !guarded && uint64(aI)|(m.MemSize.Load()-uint64(aI+8)) >= 1<<48 {
		panic(oob{})
	}
	ky = *(*int64)(unsafe.Add(a, uint64(aI)))
	va = ax + ky
	if uint64(gD) < uint64(va) {
		goto aG
	}
	if !guarded && uint64(aI)|(m.MemSize.Load()-uint64(aI+16)) >= 1<<48 {
		panic(oob{})
	}
	hg = *(*int64)(unsafe.Add(a, uint64(aI)+8))
	dm = hg + ky
	if uint64(t4) < uint64(h+dm) {
		goto aG
	}
	en = h + ky
	if !guarded && uint64(aI)|(m.MemSize.Load()-uint64(aI+24)) >= 1<<48 {
		panic(oob{})
	}
	hh = *(*int64)(unsafe.Add(a, uint64(aI)+16))
	if guarded && uint64(ax) >= m.MaxMem || !guarded && uint64(ax)|(m.MemSize.Load()-uint64(ax+8)) >= 1<<48 {
		panic(oob{})
	}
	E7 = *(*int64)(unsafe.Add(a, uint64(ax)))
	if !guarded && uint64(ax)|(m.MemSize.Load()-uint64(ax+16)) >= 1<<48 {
		panic(oob{})
	}
	E8 = *(*int64)(unsafe.Add(a, uint64(ax)+8))
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h)+8)) = E8
	*(*int64)(unsafe.Add(a, uint64(h))) = E7
	if uint64(ky) <= 16 {
		goto aH
	}
	kz = 16
	if !guarded && uint64(ax+kz)|(m.MemSize.Load()-uint64(ax+kz+8)) >= 1<<48 {
		panic(oob{})
	}
	E9 = *(*int64)(unsafe.Add(a, uint64(ax+kz)))
	hi = 24
	if !guarded && uint64(ax+hi)|(m.MemSize.Load()-uint64(ax+hi+8)) >= 1<<48 {
		panic(oob{})
	}
	Fa = *(*int64)(unsafe.Add(a, uint64(ax+hi)))
	if !guarded && uint64(h+hi)|(m.MemSize.Load()-uint64(h+hi+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+hi))) = Fa
	*(*int64)(unsafe.Add(a, uint64(h+kz))) = E9
	if ky-kz < 17 {
		goto aH
	}
	if guarded {
		if uint64(ax+48)+uint64(_consts[10]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(h+32) >= m.MaxMem {
			panic(oob{})
		}
	}
	b1 = h + 32
	b2 = ax + 48
fT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vb = 16
	hj = b2 - vb
	if !guarded && uint64(hj)|(m.MemSize.Load()-uint64(hj+8)) >= 1<<48 {
		panic(oob{})
	}
	Fb = *(*int64)(unsafe.Add(a, uint64(hj)))
	if !guarded && uint64(hj)|(m.MemSize.Load()-uint64(hj+16)) >= 1<<48 {
		panic(oob{})
	}
	Fc = *(*int64)(unsafe.Add(a, uint64(hj)+8))
	if !guarded && uint64(b1)|(m.MemSize.Load()-uint64(b1+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b1)+8)) = Fc
	*(*int64)(unsafe.Add(a, uint64(b1))) = Fb
	if guarded && uint64(b2) >= m.MaxMem || !guarded && uint64(b2)|(m.MemSize.Load()-uint64(b2+8)) >= 1<<48 {
		panic(oob{})
	}
	Fd = *(*int64)(unsafe.Add(a, uint64(b2)))
	if !guarded && uint64(b2)|(m.MemSize.Load()-uint64(b2+16)) >= 1<<48 {
		panic(oob{})
	}
	Fe = *(*int64)(unsafe.Add(a, uint64(b2)+8))
	if !guarded && uint64(b1+24)|(m.MemSize.Load()-uint64(b1+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b1+24))) = Fe
	*(*int64)(unsafe.Add(a, uint64(b1+vb))) = Fd
	vc = 32
	vd = b1 + vc
	if uint64(vd) < uint64(en) {
		b1 = vd
		b2 = b2 + vc
		goto fT
	}
aH:
	ve = en - hh
	*(*int64)(unsafe.Add(a, uint64(d)+456)) = va
	if uint64(en-ab) < uint64(hh) {
		goto fU
	}
	t = en
	E = ve
	hk = hg
fV:
	if 16 <= uint64(hh) {
		goto fW
	}
	if uint64(hh) <= 7 {
		goto fX
	}
	if guarded && uint64(E) >= m.MaxMem || !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+8)) >= 1<<48 {
		panic(oob{})
	}
	Fn = *(*int64)(unsafe.Add(a, uint64(E)))
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(t))) = Fn
	mZ = E
fY:
	if uint64(hk) < 9 {
		ag = dm
		goto b
	}
	vk = t + hk
	vl = 8
	eo = t + vl
	b5 = mZ + vl
	if eo-b5 <= 15 {
		goto fZ
	}
	if guarded && uint64(b5) >= m.MaxMem || !guarded && uint64(b5)|(m.MemSize.Load()-uint64(b5+8)) >= 1<<48 {
		panic(oob{})
	}
	Fp = *(*int64)(unsafe.Add(a, uint64(b5)))
	if !guarded && uint64(b5)|(m.MemSize.Load()-uint64(b5+16)) >= 1<<48 {
		panic(oob{})
	}
	Fq = *(*int64)(unsafe.Add(a, uint64(b5)+8))
	if guarded && uint64(eo) >= m.MaxMem || !guarded && uint64(eo)|(m.MemSize.Load()-uint64(eo+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(eo)+8)) = Fq
	*(*int64)(unsafe.Add(a, uint64(eo))) = Fp
	if hk-8 < 17 {
		ag = dm
		goto b
	}
	if guarded {
		if uint64(mZ+40)+uint64(_consts[10]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(t+24) >= m.MaxMem {
			panic(oob{})
		}
	}
	b6 = t + 24
	b7 = mZ + 40
f0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vo = 16
	ho = b7 - vo
	if !guarded && uint64(ho)|(m.MemSize.Load()-uint64(ho+8)) >= 1<<48 {
		panic(oob{})
	}
	Fr = *(*int64)(unsafe.Add(a, uint64(ho)))
	if !guarded && uint64(ho)|(m.MemSize.Load()-uint64(ho+16)) >= 1<<48 {
		panic(oob{})
	}
	Fs = *(*int64)(unsafe.Add(a, uint64(ho)+8))
	if !guarded && uint64(b6)|(m.MemSize.Load()-uint64(b6+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b6)+8)) = Fs
	*(*int64)(unsafe.Add(a, uint64(b6))) = Fr
	if guarded && uint64(b7) >= m.MaxMem || !guarded && uint64(b7)|(m.MemSize.Load()-uint64(b7+8)) >= 1<<48 {
		panic(oob{})
	}
	Ft = *(*int64)(unsafe.Add(a, uint64(b7)))
	if !guarded && uint64(b7)|(m.MemSize.Load()-uint64(b7+16)) >= 1<<48 {
		panic(oob{})
	}
	Fu = *(*int64)(unsafe.Add(a, uint64(b7)+8))
	if !guarded && uint64(b6+24)|(m.MemSize.Load()-uint64(b6+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b6+24))) = Fu
	*(*int64)(unsafe.Add(a, uint64(b6+vo))) = Ft
	vp = 32
	vq = b6 + vp
	if uint64(vq) < uint64(vk) {
		b6 = vq
		b7 = b7 + vp
		goto f0
	}
	ag = dm
b:
	if 18446744073709551496 < uint64(ag) {
		goto f1
	}
	hp = d + 256 + base.I64_extend_i32_u(js&7)*24
	if guarded && uint64(hp) >= m.MaxMem || !guarded && uint64(hp)|(m.MemSize.Load()-uint64(hp+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(hp)+16)) = fy
	*(*int64)(unsafe.Add(a, uint64(hp)+8)) = oW
	*(*int64)(unsafe.Add(a, uint64(hp))) = oY
	pb = h + ag
	pc = gD
f2:
	BC = js + 1
	if BC != at {
		h = pb
		fx = kf
		gD = pc
		gE = fy
		oU = mR
		js = BC
		goto fy
	}
	MW = *(*int32)(unsafe.Add(a, uint64(d)+152))
	FH = *(*int64)(unsafe.Add(a, uint64(d)+168))
	FI = *(*int64)(unsafe.Add(a, uint64(d)+160))
	pd = pb
	vr = kf
	BD = MW
	vs = FI
	pe = pc
	vt = fy
	vu = FH
	vv = mR
	BE = at
f3:
	if vs != vu {
		ac = d
		ad = a8
		ae = j
		goto a
	}
	if BD != 64 {
		ac = d
		ad = a8
		ae = j
		goto a
	}
	BF = BE - nN
	if BF < at {
		goto f4
	}
	wJ = pd
	wK = pe
f5:
	*(*uint32)(unsafe.Add(a, uint64(l0+26692))) = uint32(vv)
	*(*uint32)(unsafe.Add(a, uint64(l0+26688))) = uint32(vr)
	*(*uint32)(unsafe.Add(a, uint64(l0+26684))) = uint32(vt)
	Nv = *(*int32)(unsafe.Add(a, uint64(l0+30360)))
	Hd = *(*int64)(unsafe.Add(a, uint64(d)+456))
	h9 = wJ
	m8 = Hd
	BH = Nv
	ps = wK
	m9 = d
	na = j
f6:
	if BH == 2 {
		goto f7
	}
	kW = h9
	pt = m8
	wM = ps
f8:
	nc = wM - pt
	if uint64(aY-kW) < uint64(nc) {
		goto f9
	}
	if kW == 0 {
		goto ga
	}
	if nc != 0 {
		goto gb
	}
gc:
	wN = kW + nc
gd:
	ac = m9
	ad = wN - l1
	ae = na
a:
	m.G0 = ac + 464
	eQ = ad
	eR = ae
	goto s
eN:
	DC = *(*int64)(unsafe.Add(a, uint64(l0+30344)))
	aY = DC
	goto eQ
eO:
	tg = l2
	goto eP
eR:
	h9 = l1
	m8 = th
	BH = A0
	ps = oF
	m9 = d
	na = j
	goto f6
eS:
	gk = B + e - 8
	*(*int64)(unsafe.Add(a, uint64(d)+160)) = gk
	if guarded && uint64(gk) >= m.MaxMem || !guarded && uint64(gk)|(m.MemSize.Load()-uint64(gk+8)) >= 1<<48 {
		panic(oob{})
	}
	oJ = *(*int64)(unsafe.Add(a, uint64(gk)))
	*(*int64)(unsafe.Add(a, uint64(d)+144)) = oJ
	tj = int64(uint64(oJ) >> 56)
	if tj == 0 {
		ac = d
		ad = a8
		ae = j
		goto a
	}
	A2 = 8 - (base.I32_clz(base.I32_wrap_i64(tj)) ^ 31)
	*(*int32)(unsafe.Add(a, uint64(d)+152)) = A2
	if uint64(B) <= 18446744073709551496 {
		fu = gk
		mO = oJ
		A5 = A2
		goto eV
	}
	ac = d
	ad = a8
	ae = j
	goto a
eT:
	switch base.I32_wrap_i64(tk) - 1 {
	case 0:
		to = ed
		goto aI
	case 1:
		tn = ed
		goto aJ
	case 2:
		tm = ed
		goto aK
	case 3:
		tl = ed
		goto aL
	case 4:
		goto ge
	default:
		tp = ed
	}
gf:
	if !guarded && uint64(e+1)|(m.MemSize.Load()-uint64(e+1+1)) >= 1<<48 {
		panic(oob{})
	}
	DI = int64(*(*uint8)(unsafe.Add(a, uint64(e+1))))
	tq = DI<<8 + tp
	*(*int64)(unsafe.Add(a, uint64(d)+144)) = tq
	tr = tq
	goto eU
aI:
	if !guarded && uint64(e+2)|(m.MemSize.Load()-uint64(e+2+1)) >= 1<<48 {
		panic(oob{})
	}
	DH = int64(*(*uint8)(unsafe.Add(a, uint64(e+2))))
	tp = DH<<16 + to
	goto gf
aJ:
	if !guarded && uint64(e+3)|(m.MemSize.Load()-uint64(e+3+1)) >= 1<<48 {
		panic(oob{})
	}
	DG = int64(*(*uint8)(unsafe.Add(a, uint64(e+3))))
	to = DG<<24 + tn
	goto aI
aK:
	if !guarded && uint64(e+4)|(m.MemSize.Load()-uint64(e+4+1)) >= 1<<48 {
		panic(oob{})
	}
	DF = int64(*(*uint8)(unsafe.Add(a, uint64(e+4))))
	tn = DF<<32 + tm
	goto aJ
aL:
	if !guarded && uint64(e+5)|(m.MemSize.Load()-uint64(e+5+1)) >= 1<<48 {
		panic(oob{})
	}
	DE = int64(*(*uint8)(unsafe.Add(a, uint64(e+5))))
	tm = DE<<40 + tl
	goto aK
ge:
	if !guarded && uint64(e+6)|(m.MemSize.Load()-uint64(e+6+1)) >= 1<<48 {
		panic(oob{})
	}
	DD = int64(*(*uint8)(unsafe.Add(a, uint64(e+6))))
	tl = DD<<48 | ed
	goto aL
eW:
	tt = 517088
	*(*int64)(unsafe.Add(a, uint64(d)+160)) = tt
	gn = mO
	nL = dG
	bI = tt
	goto M
eX:
	A6 = dG & 7
	*(*int32)(unsafe.Add(a, uint64(d)+152)) = A6
	gl = fu - base.I64_extend_i32_u(int32(uint32(dG)>>3))
	*(*int64)(unsafe.Add(a, uint64(d)+160)) = gl
	if guarded && uint64(gl) >= m.MaxMem || !guarded && uint64(gl)|(m.MemSize.Load()-uint64(gl+8)) >= 1<<48 {
		panic(oob{})
	}
	tu = *(*int64)(unsafe.Add(a, uint64(gl)))
	*(*int64)(unsafe.Add(a, uint64(d)+144)) = tu
	gn = tu
	nL = A6
	bI = gl
	goto M
eY:
	gn = mO
	nL = dG
	bI = e
	goto M
eZ:
	qG = base.I32_wrap_i64(fu - e)
	goto e0
e1:
	ty = 517088
	*(*int64)(unsafe.Add(a, uint64(d)+160)) = ty
	gr = gn
	nM = dH
	bJ = ty
	goto N
e2:
	A9 = dH & 7
	*(*int32)(unsafe.Add(a, uint64(d)+152)) = A9
	gp = bI - base.I64_extend_i32_u(int32(uint32(dH)>>3))
	*(*int64)(unsafe.Add(a, uint64(d)+160)) = gp
	if guarded && uint64(gp) >= m.MaxMem || !guarded && uint64(gp)|(m.MemSize.Load()-uint64(gp+8)) >= 1<<48 {
		panic(oob{})
	}
	tz = *(*int64)(unsafe.Add(a, uint64(gp)))
	*(*int64)(unsafe.Add(a, uint64(d)+144)) = tz
	gr = tz
	nM = A9
	bJ = gp
	goto N
e3:
	qH = base.I32_wrap_i64(bI - e)
	goto e4
e5:
	tE = 517088
	*(*int64)(unsafe.Add(a, uint64(d)+160)) = tE
	mP = gr
	lV = dI
	j6 = tE
	goto O
e6:
	Bc = dI & 7
	*(*int32)(unsafe.Add(a, uint64(d)+152)) = Bc
	gs = bJ - base.I64_extend_i32_u(int32(uint32(dI)>>3))
	*(*int64)(unsafe.Add(a, uint64(d)+160)) = gs
	if guarded && uint64(gs) >= m.MaxMem || !guarded && uint64(gs)|(m.MemSize.Load()-uint64(gs+8)) >= 1<<48 {
		panic(oob{})
	}
	tF = *(*int64)(unsafe.Add(a, uint64(gs)))
	*(*int64)(unsafe.Add(a, uint64(d)+144)) = tF
	mP = tF
	lV = Bc
	j6 = gs
	goto O
e7:
	qI = base.I32_wrap_i64(bJ - e)
	goto e8
e9:
	nN = at
	goto fa
fb:
	oQ = oH
	Bs = lV
	t3 = j6
	oR = oG
	oS = oI
	nR = 0
	goto fw
fd:
	*(*int64)(unsafe.Add(a, uint64(d)+248)) = fw
	Bg = jq + lZ
	*(*int32)(unsafe.Add(a, uint64(d)+152)) = Bg
	j7 = gu
	gw = base.I64_extend_i32_u(Bf) + int64(uint64(fv<<(uint(base.I64_extend_i32_u(jq))%64))>>(uint(base.I64_extend_i32_u(0-lZ))%64))
	mQ = fw
	l6 = Bg
	goto aE
fe:
	if nQ != 0 {
		goto gg
	}
	tK = gu
gh:
	if nQ != 0 {
		goto gi
	}
	tL = fw
gj:
	j7 = tK
	gw = tL
	mQ = oO
	l6 = jq
	goto aE
gg:
	tK = fw
	goto gh
gi:
	tL = gu
	goto gj
ff:
	tM = gu - 1
	if tM == 0 {
		goto gk
	}
	tN = tM
gl:
	tP = tN
	goto fj
gk:
	tN = -1
	goto gl
fg:
	oP = -1
	goto fh
fk:
	tS = tJ
	dJ = l6
	goto fl
fm:
	tT = 517088
	*(*int64)(unsafe.Add(a, uint64(d)+160)) = tT
	bt = fv
	ba = tT
	f6 = dJ
	goto z
fn:
	Bj = dJ & 7
	*(*int32)(unsafe.Add(a, uint64(d)+152)) = Bj
	gx = dd - base.I64_extend_i32_u(int32(uint32(dJ)>>3))
	*(*int64)(unsafe.Add(a, uint64(d)+160)) = gx
	if guarded && uint64(gx) >= m.MaxMem || !guarded && uint64(gx)|(m.MemSize.Load()-uint64(gx+8)) >= 1<<48 {
		panic(oob{})
	}
	tU = *(*int64)(unsafe.Add(a, uint64(gx)))
	*(*int64)(unsafe.Add(a, uint64(d)+144)) = tU
	bt = tU
	ba = gx
	f6 = Bj
	goto z
fo:
	qJ = base.I32_wrap_i64(dd - e)
	goto fp
fq:
	tX = tW
	qK = f6
	goto fr
fs:
	tY = 517088
	*(*int64)(unsafe.Add(a, uint64(d)+160)) = tY
	kb = bt
	jr = dK
	gB = tY
	kc = j9
	kd = j8
	ke = ka
	goto A
ft:
	Bp = dK & 7
	*(*int32)(unsafe.Add(a, uint64(d)+152)) = Bp
	gz = ba - base.I64_extend_i32_u(int32(uint32(dK)>>3))
	*(*int64)(unsafe.Add(a, uint64(d)+160)) = gz
	if guarded && uint64(gz) >= m.MaxMem || !guarded && uint64(gz)|(m.MemSize.Load()-uint64(gz+8)) >= 1<<48 {
		panic(oob{})
	}
	tZ = *(*int64)(unsafe.Add(a, uint64(gz)))
	*(*int64)(unsafe.Add(a, uint64(d)+144)) = tZ
	kb = tZ
	jr = Bp
	gB = gz
	kc = j9
	kd = j8
	ke = ka
	goto A
fu:
	qM = base.I32_wrap_i64(ba - e)
	goto fv
fx:
	pd = l1
	vr = oQ
	BD = Bs
	vs = t3
	pe = oF
	vt = oR
	vu = e
	vv = oS
	BE = nR
	goto f3
fz:
	*(*int64)(unsafe.Add(a, uint64(d)+248)) = fx
	Bu = *(*int32)(unsafe.Add(a, uint64(d)+152))
	*(*int32)(unsafe.Add(a, uint64(d)+152)) = Bu + ma
	D1 = *(*int64)(unsafe.Add(a, uint64(d)+144))
	kf = gE
	fy = base.I64_extend_i32_u(Bt) + int64(uint64(D1<<(uint(base.I64_extend_i32_u(Bu))%64))>>(uint(base.I64_extend_i32_u(0-ma))%64))
	mR = fx
	goto aF
fA:
	if nU != 0 {
		goto gm
	}
	t7 = gE
gn:
	if nU != 0 {
		goto gp
	}
	t8 = fx
gq:
	kf = t7
	fy = t8
	mR = oU
	goto aF
gm:
	t7 = fx
	goto gn
gp:
	t8 = gE
	goto gq
fB:
	t9 = gE - 1
	if t9 == 0 {
		goto gr
	}
	ua = t9
gs:
	uc = ua
	goto fF
gr:
	ua = -1
	goto gs
fC:
	oV = -1
	goto fD
fG:
	Bw = *(*int32)(unsafe.Add(a, uint64(d)+152))
	*(*int32)(unsafe.Add(a, uint64(d)+152)) = Bw + nS
	D3 = *(*int64)(unsafe.Add(a, uint64(d)+144))
	oW = int64(uint64(D3<<(uint(base.I64_extend_i32_u(Bw))%64))>>(uint(base.I64_extend_i32_u(0-nS))%64)) + t6
	goto fH
fI:
	*(*int64)(unsafe.Add(a, uint64(d)+160)) = 517088
	goto B
fJ:
	*(*int32)(unsafe.Add(a, uint64(d)+152)) = mb & 7
	kg = gG - base.I64_extend_i32_u(int32(uint32(mb)>>3))
	*(*int64)(unsafe.Add(a, uint64(d)+160)) = kg
	if guarded && uint64(kg) >= m.MaxMem || !guarded && uint64(kg)|(m.MemSize.Load()-uint64(kg+8)) >= 1<<48 {
		panic(oob{})
	}
	D5 = *(*int64)(unsafe.Add(a, uint64(kg)))
	*(*int64)(unsafe.Add(a, uint64(d)+144)) = D5
	goto B
fK:
	qN = base.I32_wrap_i64(gG - oX)
	goto fL
fM:
	By = *(*int32)(unsafe.Add(a, uint64(d)+152))
	*(*int32)(unsafe.Add(a, uint64(d)+152)) = By + nT
	D7 = *(*int64)(unsafe.Add(a, uint64(d)+144))
	oY = int64(uint64(D7<<(uint(base.I64_extend_i32_u(By))%64))>>(uint(base.I64_extend_i32_u(0-nT))%64)) + uf
	goto fN
fO:
	*(*int64)(unsafe.Add(a, uint64(d)+160)) = 517088
	goto C
fP:
	*(*int32)(unsafe.Add(a, uint64(d)+152)) = f7 & 7
	ki = gH - base.I64_extend_i32_u(int32(uint32(f7)>>3))
	*(*int64)(unsafe.Add(a, uint64(d)+160)) = ki
	if guarded && uint64(ki) >= m.MaxMem || !guarded && uint64(ki)|(m.MemSize.Load()-uint64(ki+8)) >= 1<<48 {
		panic(oob{})
	}
	Ec = *(*int64)(unsafe.Add(a, uint64(ki)))
	*(*int64)(unsafe.Add(a, uint64(d)+144)) = Ec
	goto C
fQ:
	qP = base.I32_wrap_i64(gH - o0)
	goto fR
l:
	if 18446744073709551496 < uint64(bu) {
		goto gt
	}
	*(*int64)(unsafe.Add(a, uint64(O)+16)) = fy
	*(*int64)(unsafe.Add(a, uint64(O)+8)) = oW
	*(*int64)(unsafe.Add(a, uint64(O))) = oY
	pb = aw + bu
	pc = oT
	goto f2
aG:
	if !guarded && uint64(aI)|(m.MemSize.Load()-uint64(aI+24)) >= 1<<48 {
		panic(oob{})
	}
	FD = *(*int64)(unsafe.Add(a, uint64(aI)+16))
	*(*int64)(unsafe.Add(a, uint64(d)+136)) = FD
	FE = *(*int64)(unsafe.Add(a, uint64(aI)+8))
	*(*int64)(unsafe.Add(a, uint64(d)+128)) = FE
	FF = *(*int64)(unsafe.Add(a, uint64(aI)))
	*(*int64)(unsafe.Add(a, uint64(d)+120)) = FF
	m.StepsLeft = b - 1
	FG = Fn8432(m, h, aY, d+120, d+456, gD, ab, a7, aq)
	a = m.M
	b = m.StepsLeft
	ag = FG
	goto b
aM:
	if !guarded && uint64(O)|(m.MemSize.Load()-uint64(O+24)) >= 1<<48 {
		panic(oob{})
	}
	Fz = *(*int64)(unsafe.Add(a, uint64(O)+16))
	*(*int64)(unsafe.Add(a, uint64(d)+112)) = Fz
	FA = *(*int64)(unsafe.Add(a, uint64(O)+8))
	*(*int64)(unsafe.Add(a, uint64(d)+104)) = FA
	FB = *(*int64)(unsafe.Add(a, uint64(O)))
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = FB
	m.StepsLeft = b - 1
	FC = Fn8433(m, h, aY, uT, d+96, d+456, gD, ab, a7, aq)
	a = m.M
	b = m.StepsLeft
	ag = FC
	goto b
aN:
	Fv = *(*int64)(unsafe.Add(a, uint64(O)+16))
	*(*int64)(unsafe.Add(a, uint64(d)+88)) = Fv
	Fw = *(*int64)(unsafe.Add(a, uint64(O)+8))
	*(*int64)(unsafe.Add(a, uint64(d)+80)) = Fw
	Fx = *(*int64)(unsafe.Add(a, uint64(O)))
	*(*int64)(unsafe.Add(a, uint64(d)+72)) = Fx
	m.StepsLeft = b - 1
	Fy = Fn8432(m, aw, aY, d+72, d+456, oT, ab, a7, aq)
	a = m.M
	b = m.StepsLeft
	bu = Fy
	goto l
fS:
	p = *(*int64)(unsafe.Add(a, uint64(d)+456))
	O = d + 256 + base.I64_extend_i32_u(js&7)*24
	if guarded && uint64(O) >= m.MaxMem || !guarded && uint64(O)|(m.MemSize.Load()-uint64(O+8)) >= 1<<48 {
		panic(oob{})
	}
	gI = *(*int64)(unsafe.Add(a, uint64(O)))
	mS = p + gI
	kk = *(*int64)(unsafe.Add(a, uint64(l0+30352)))
	if uint64(kk) < uint64(mS) {
		goto gu
	}
	uT = mS - 32
	if uint64(gD) < uint64(mS) {
		goto aM
	}
	if !guarded && uint64(O)|(m.MemSize.Load()-uint64(O+16)) >= 1<<48 {
		panic(oob{})
	}
	g7 = *(*int64)(unsafe.Add(a, uint64(O)+8))
	dl = g7 + gI
	if uint64(uT) < uint64(h+dl) {
		goto aM
	}
	el = h + gI
	if !guarded && uint64(O)|(m.MemSize.Load()-uint64(O+24)) >= 1<<48 {
		panic(oob{})
	}
	g8 = *(*int64)(unsafe.Add(a, uint64(O)+16))
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+8)) >= 1<<48 {
		panic(oob{})
	}
	EJ = *(*int64)(unsafe.Add(a, uint64(p)))
	if !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+16)) >= 1<<48 {
		panic(oob{})
	}
	EK = *(*int64)(unsafe.Add(a, uint64(p)+8))
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h)+8)) = EK
	*(*int64)(unsafe.Add(a, uint64(h))) = EJ
	if uint64(gI) <= 16 {
		goto aO
	}
	ku = 16
	if !guarded && uint64(p+ku)|(m.MemSize.Load()-uint64(p+ku+8)) >= 1<<48 {
		panic(oob{})
	}
	EL = *(*int64)(unsafe.Add(a, uint64(p+ku)))
	g9 = 24
	if !guarded && uint64(p+g9)|(m.MemSize.Load()-uint64(p+g9+8)) >= 1<<48 {
		panic(oob{})
	}
	EM = *(*int64)(unsafe.Add(a, uint64(p+g9)))
	if !guarded && uint64(h+g9)|(m.MemSize.Load()-uint64(h+g9+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+g9))) = EM
	*(*int64)(unsafe.Add(a, uint64(h+ku))) = EL
	if gI-ku < 17 {
		goto aO
	}
	if guarded {
		if uint64(p+48)+uint64(_consts[10]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(h+32) >= m.MaxMem {
			panic(oob{})
		}
	}
	bU = h + 32
	bV = p + 48
gv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uU = 16
	ha = bV - uU
	if !guarded && uint64(ha)|(m.MemSize.Load()-uint64(ha+8)) >= 1<<48 {
		panic(oob{})
	}
	EN = *(*int64)(unsafe.Add(a, uint64(ha)))
	if !guarded && uint64(ha)|(m.MemSize.Load()-uint64(ha+16)) >= 1<<48 {
		panic(oob{})
	}
	EO = *(*int64)(unsafe.Add(a, uint64(ha)+8))
	if !guarded && uint64(bU)|(m.MemSize.Load()-uint64(bU+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bU)+8)) = EO
	*(*int64)(unsafe.Add(a, uint64(bU))) = EN
	if guarded && uint64(bV) >= m.MaxMem || !guarded && uint64(bV)|(m.MemSize.Load()-uint64(bV+8)) >= 1<<48 {
		panic(oob{})
	}
	EP = *(*int64)(unsafe.Add(a, uint64(bV)))
	if !guarded && uint64(bV)|(m.MemSize.Load()-uint64(bV+16)) >= 1<<48 {
		panic(oob{})
	}
	EQ = *(*int64)(unsafe.Add(a, uint64(bV)+8))
	if !guarded && uint64(bU+24)|(m.MemSize.Load()-uint64(bU+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bU+24))) = EQ
	*(*int64)(unsafe.Add(a, uint64(bU+uU))) = EP
	uV = 32
	uW = bU + uV
	if uint64(uW) < uint64(el) {
		bU = uW
		bV = bV + uV
		goto gv
	}
aO:
	uX = el - g8
	*(*int64)(unsafe.Add(a, uint64(d)+456)) = mS
	if uint64(el-ab) < uint64(g8) {
		goto gw
	}
	D = uX
	s = el
	hb = g7
gx:
	if 16 <= uint64(g8) {
		goto gy
	}
	if uint64(g8) <= 7 {
		goto gz
	}
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+8)) >= 1<<48 {
		panic(oob{})
	}
	EZ = *(*int64)(unsafe.Add(a, uint64(D)))
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(s))) = EZ
	mX = D
gA:
	if uint64(hb) < 9 {
		ag = dl
		goto b
	}
	u3 = s + hb
	u4 = 8
	em = s + u4
	bY = mX + u4
	if em-bY <= 15 {
		goto gB
	}
	if guarded && uint64(bY) >= m.MaxMem || !guarded && uint64(bY)|(m.MemSize.Load()-uint64(bY+8)) >= 1<<48 {
		panic(oob{})
	}
	E1 = *(*int64)(unsafe.Add(a, uint64(bY)))
	if !guarded && uint64(bY)|(m.MemSize.Load()-uint64(bY+16)) >= 1<<48 {
		panic(oob{})
	}
	E2 = *(*int64)(unsafe.Add(a, uint64(bY)+8))
	if guarded && uint64(em) >= m.MaxMem || !guarded && uint64(em)|(m.MemSize.Load()-uint64(em+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(em)+8)) = E2
	*(*int64)(unsafe.Add(a, uint64(em))) = E1
	if hb-8 < 17 {
		ag = dl
		goto b
	}
	if guarded {
		if uint64(mX+40)+uint64(_consts[10]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(s+24) >= m.MaxMem {
			panic(oob{})
		}
	}
	bZ = s + 24
	b0 = mX + 40
gC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u7 = 16
	hf = b0 - u7
	if !guarded && uint64(hf)|(m.MemSize.Load()-uint64(hf+8)) >= 1<<48 {
		panic(oob{})
	}
	E3 = *(*int64)(unsafe.Add(a, uint64(hf)))
	if !guarded && uint64(hf)|(m.MemSize.Load()-uint64(hf+16)) >= 1<<48 {
		panic(oob{})
	}
	E4 = *(*int64)(unsafe.Add(a, uint64(hf)+8))
	if !guarded && uint64(bZ)|(m.MemSize.Load()-uint64(bZ+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bZ)+8)) = E4
	*(*int64)(unsafe.Add(a, uint64(bZ))) = E3
	if guarded && uint64(b0) >= m.MaxMem || !guarded && uint64(b0)|(m.MemSize.Load()-uint64(b0+8)) >= 1<<48 {
		panic(oob{})
	}
	E5 = *(*int64)(unsafe.Add(a, uint64(b0)))
	if !guarded && uint64(b0)|(m.MemSize.Load()-uint64(b0+16)) >= 1<<48 {
		panic(oob{})
	}
	E6 = *(*int64)(unsafe.Add(a, uint64(b0)+8))
	if !guarded && uint64(bZ+24)|(m.MemSize.Load()-uint64(bZ+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bZ+24))) = E6
	*(*int64)(unsafe.Add(a, uint64(bZ+u7))) = E5
	u8 = 32
	u9 = bZ + u8
	if uint64(u9) < uint64(u3) {
		bZ = u9
		b0 = b0 + u8
		goto gC
	}
	ag = dl
	goto b
gu:
	if p == kk {
		goto gD
	}
	ei = kk - p
	if uint64(aY-h) < uint64(ei) {
		goto gE
	}
	kl = h + ei
	ug = h - p
	if base.B2i32(ug <= -8)&base.B2i32(7 < ei) == 0 {
		goto gF
	}
	if 18446744073709551599 < uint64(ug) {
		goto gG
	}
	o4 = kl - 32
	if uint64(o4) < uint64(h) {
		mT = h
		fz = h
		ko = p
		goto aP
	}
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+8)) >= 1<<48 {
		panic(oob{})
	}
	Ee = *(*int64)(unsafe.Add(a, uint64(p)))
	if !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+16)) >= 1<<48 {
		panic(oob{})
	}
	Ef = *(*int64)(unsafe.Add(a, uint64(p)+8))
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h)+8)) = Ef
	*(*int64)(unsafe.Add(a, uint64(h))) = Ee
	uo = ei - 32
	if 49 <= uint64(ei) {
		goto gH
	}
gI:
	mT = o4
	fz = o4
	ko = p + uo
aP:
	if uint64(kl) <= uint64(fz) {
		goto w
	}
	us = h + ei - mT
	ut = us & 7
	if ut == 0 {
		goto gJ
	}
	if guarded {
		if uint64(ko) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(fz) >= m.MaxMem {
			panic(oob{})
		}
	}
	uu = ut
	kp = ko
	kq = fz
gK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(kp)|(m.MemSize.Load()-uint64(kp+1)) >= 1<<48 {
		panic(oob{})
	}
	My = int32(*(*uint8)(unsafe.Add(a, uint64(kp))))
	if !guarded && uint64(kq)|(m.MemSize.Load()-uint64(kq+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(kq))) = uint8(My)
	o5 = 1
	uv = kq + o5
	uw = kp + o5
	ux = uu - o5
	if ux != 0 {
		uu = ux
		kp = uw
		kq = uv
		goto gK
	}
	o6 = uw
	o7 = uv
gL:
	if uint64(h+kk+(mT+p^-1)) < 7 {
		goto w
	}
	if guarded {
		if uint64(o6) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(o7) >= m.MaxMem {
			panic(oob{})
		}
	}
	R = o6
	S = o7
gM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(R)|(m.MemSize.Load()-uint64(R+1)) >= 1<<48 {
		panic(oob{})
	}
	Mz = int32(*(*uint8)(unsafe.Add(a, uint64(R))))
	if !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(S))) = uint8(Mz)
	gR = 1
	if !guarded && uint64(R+gR)|(m.MemSize.Load()-uint64(R+gR+1)) >= 1<<48 {
		panic(oob{})
	}
	MA = int32(*(*uint8)(unsafe.Add(a, uint64(R+gR))))
	if !guarded && uint64(S+gR)|(m.MemSize.Load()-uint64(S+gR+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(S+gR))) = uint8(MA)
	gS = 2
	if !guarded && uint64(R+gS)|(m.MemSize.Load()-uint64(R+gS+1)) >= 1<<48 {
		panic(oob{})
	}
	MB = int32(*(*uint8)(unsafe.Add(a, uint64(R+gS))))
	if !guarded && uint64(S+gS)|(m.MemSize.Load()-uint64(S+gS+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(S+gS))) = uint8(MB)
	gT = 3
	if !guarded && uint64(R+gT)|(m.MemSize.Load()-uint64(R+gT+1)) >= 1<<48 {
		panic(oob{})
	}
	MC = int32(*(*uint8)(unsafe.Add(a, uint64(R+gT))))
	if !guarded && uint64(S+gT)|(m.MemSize.Load()-uint64(S+gT+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(S+gT))) = uint8(MC)
	gU = 4
	if !guarded && uint64(R+gU)|(m.MemSize.Load()-uint64(R+gU+1)) >= 1<<48 {
		panic(oob{})
	}
	MD = int32(*(*uint8)(unsafe.Add(a, uint64(R+gU))))
	if !guarded && uint64(S+gU)|(m.MemSize.Load()-uint64(S+gU+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(S+gU))) = uint8(MD)
	gV = 5
	if !guarded && uint64(R+gV)|(m.MemSize.Load()-uint64(R+gV+1)) >= 1<<48 {
		panic(oob{})
	}
	ME = int32(*(*uint8)(unsafe.Add(a, uint64(R+gV))))
	if !guarded && uint64(S+gV)|(m.MemSize.Load()-uint64(S+gV+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(S+gV))) = uint8(ME)
	gW = 6
	if !guarded && uint64(R+gW)|(m.MemSize.Load()-uint64(R+gW+1)) >= 1<<48 {
		panic(oob{})
	}
	MF = int32(*(*uint8)(unsafe.Add(a, uint64(R+gW))))
	if !guarded && uint64(S+gW)|(m.MemSize.Load()-uint64(S+gW+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(S+gW))) = uint8(MF)
	gX = 7
	if !guarded && uint64(R+gX)|(m.MemSize.Load()-uint64(R+gX+1)) >= 1<<48 {
		panic(oob{})
	}
	MG = int32(*(*uint8)(unsafe.Add(a, uint64(R+gX))))
	if !guarded && uint64(S+gX)|(m.MemSize.Load()-uint64(S+gX+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(S+gX))) = uint8(MG)
	uy = 8
	uz = S + uy
	if uz != fz+us {
		R = R + uy
		S = uz
		goto gM
	}
w:
	Ek = *(*int64)(unsafe.Add(a, uint64(O)))
	uA = Ek - ei
	*(*int64)(unsafe.Add(a, uint64(O))) = uA
	gY = uA
	aw = kl
gN:
	*(*int32)(unsafe.Add(a, uint64(t5))) = 0
	if !guarded && uint64(O)|(m.MemSize.Load()-uint64(O+24)) >= 1<<48 {
		panic(oob{})
	}
	gZ = *(*int64)(unsafe.Add(a, uint64(O)+16))
	g0 = *(*int64)(unsafe.Add(a, uint64(O)+8))
	*(*int64)(unsafe.Add(a, uint64(d)+456)) = eg
	uB = gY + eg
	if uint64(oT) < uint64(uB) {
		goto aN
	}
	dk = gY + g0
	if uint64(t4) < uint64(aw+dk) {
		goto aN
	}
	ej = gY + aw
	if !guarded && uint64(eg)|(m.MemSize.Load()-uint64(eg+8)) >= 1<<48 {
		panic(oob{})
	}
	El = *(*int64)(unsafe.Add(a, uint64(eg)))
	if !guarded && uint64(eg)|(m.MemSize.Load()-uint64(eg+16)) >= 1<<48 {
		panic(oob{})
	}
	Em = *(*int64)(unsafe.Add(a, uint64(eg)+8))
	if guarded && uint64(aw) >= m.MaxMem || !guarded && uint64(aw)|(m.MemSize.Load()-uint64(aw+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aw)+8)) = Em
	*(*int64)(unsafe.Add(a, uint64(aw))) = El
	if uint64(gY) <= 16 {
		goto aQ
	}
	if !guarded && uint64(gC)|(m.MemSize.Load()-uint64(gC+8)) >= 1<<48 {
		panic(oob{})
	}
	En = *(*int64)(unsafe.Add(a, uint64(gC)))
	if !guarded && uint64(gC)|(m.MemSize.Load()-uint64(gC+16)) >= 1<<48 {
		panic(oob{})
	}
	Eo = *(*int64)(unsafe.Add(a, uint64(gC)+8))
	if !guarded && uint64(aw+24)|(m.MemSize.Load()-uint64(aw+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aw+24))) = Eo
	uC = 16
	*(*int64)(unsafe.Add(a, uint64(aw+uC))) = En
	if gY-uC < 17 {
		goto aQ
	}
	if guarded {
		if uint64(l0+30412)+uint64(_consts[10]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(aw+32) >= m.MaxMem {
			panic(oob{})
		}
	}
	bN = aw + 32
	bO = l0 + 30412
gO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uD = 16
	g1 = bO - uD
	if !guarded && uint64(g1)|(m.MemSize.Load()-uint64(g1+8)) >= 1<<48 {
		panic(oob{})
	}
	Ep = *(*int64)(unsafe.Add(a, uint64(g1)))
	if !guarded && uint64(g1)|(m.MemSize.Load()-uint64(g1+16)) >= 1<<48 {
		panic(oob{})
	}
	Eq = *(*int64)(unsafe.Add(a, uint64(g1)+8))
	if !guarded && uint64(bN)|(m.MemSize.Load()-uint64(bN+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bN)+8)) = Eq
	*(*int64)(unsafe.Add(a, uint64(bN))) = Ep
	if guarded && uint64(bO) >= m.MaxMem || !guarded && uint64(bO)|(m.MemSize.Load()-uint64(bO+8)) >= 1<<48 {
		panic(oob{})
	}
	Er = *(*int64)(unsafe.Add(a, uint64(bO)))
	if !guarded && uint64(bO)|(m.MemSize.Load()-uint64(bO+16)) >= 1<<48 {
		panic(oob{})
	}
	Es = *(*int64)(unsafe.Add(a, uint64(bO)+8))
	if !guarded && uint64(bN+24)|(m.MemSize.Load()-uint64(bN+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bN+24))) = Es
	*(*int64)(unsafe.Add(a, uint64(bN+uD))) = Er
	uE = 32
	uF = bN + uE
	if uint64(uF) < uint64(ej) {
		bN = uF
		bO = bO + uE
		goto gO
	}
aQ:
	uG = ej - gZ
	*(*int64)(unsafe.Add(a, uint64(d)+456)) = uB
	if uint64(ej-ab) < uint64(gZ) {
		goto gP
	}
	r = ej
	C = uG
	g2 = g0
gQ:
	if 16 <= uint64(gZ) {
		goto gR
	}
	if uint64(gZ) <= 7 {
		goto gS
	}
	if guarded && uint64(C) >= m.MaxMem || !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+8)) >= 1<<48 {
		panic(oob{})
	}
	EB = *(*int64)(unsafe.Add(a, uint64(C)))
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(r))) = EB
	mV = C
gT:
	if uint64(g2) < 9 {
		bu = dk
		goto l
	}
	uM = r + g2
	uN = 8
	ek = r + uN
	bR = mV + uN
	if ek-bR <= 15 {
		goto gU
	}
	if guarded && uint64(bR) >= m.MaxMem || !guarded && uint64(bR)|(m.MemSize.Load()-uint64(bR+8)) >= 1<<48 {
		panic(oob{})
	}
	ED = *(*int64)(unsafe.Add(a, uint64(bR)))
	if !guarded && uint64(bR)|(m.MemSize.Load()-uint64(bR+16)) >= 1<<48 {
		panic(oob{})
	}
	EE = *(*int64)(unsafe.Add(a, uint64(bR)+8))
	if guarded && uint64(ek) >= m.MaxMem || !guarded && uint64(ek)|(m.MemSize.Load()-uint64(ek+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ek)+8)) = EE
	*(*int64)(unsafe.Add(a, uint64(ek))) = ED
	if g2-8 < 17 {
		bu = dk
		goto l
	}
	if guarded {
		if uint64(mV+40)+uint64(_consts[10]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(r+24) >= m.MaxMem {
			panic(oob{})
		}
	}
	bS = r + 24
	bT = mV + 40
gV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uQ = 16
	g6 = bT - uQ
	if !guarded && uint64(g6)|(m.MemSize.Load()-uint64(g6+8)) >= 1<<48 {
		panic(oob{})
	}
	EF = *(*int64)(unsafe.Add(a, uint64(g6)))
	if !guarded && uint64(g6)|(m.MemSize.Load()-uint64(g6+16)) >= 1<<48 {
		panic(oob{})
	}
	EG = *(*int64)(unsafe.Add(a, uint64(g6)+8))
	if !guarded && uint64(bS)|(m.MemSize.Load()-uint64(bS+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bS)+8)) = EG
	*(*int64)(unsafe.Add(a, uint64(bS))) = EF
	if guarded && uint64(bT) >= m.MaxMem || !guarded && uint64(bT)|(m.MemSize.Load()-uint64(bT+8)) >= 1<<48 {
		panic(oob{})
	}
	EH = *(*int64)(unsafe.Add(a, uint64(bT)))
	if !guarded && uint64(bT)|(m.MemSize.Load()-uint64(bT+16)) >= 1<<48 {
		panic(oob{})
	}
	EI = *(*int64)(unsafe.Add(a, uint64(bT)+8))
	if !guarded && uint64(bS+24)|(m.MemSize.Load()-uint64(bS+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bS+24))) = EI
	*(*int64)(unsafe.Add(a, uint64(bS+uQ))) = EH
	uR = 32
	uS = bS + uR
	if uint64(uS) < uint64(uM) {
		bS = uS
		bT = bT + uR
		goto gV
	}
	bu = dk
	goto l
gD:
	gY = gI
	aw = h
	goto gN
gE:
	ac = d
	ad = -70
	ae = j
	goto a
gF:
	if uint64(kl) <= uint64(h) {
		goto w
	}
	uh = ei & 7
	if uh == 0 {
		goto gW
	}
	if guarded {
		if uint64(p) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(h) >= m.MaxMem {
			panic(oob{})
		}
	}
	km = h
	kn = p
	ui = uh
gX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(kn)|(m.MemSize.Load()-uint64(kn+1)) >= 1<<48 {
		panic(oob{})
	}
	Mp = int32(*(*uint8)(unsafe.Add(a, uint64(kn))))
	if !guarded && uint64(km)|(m.MemSize.Load()-uint64(km+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(km))) = uint8(Mp)
	o1 = 1
	uj = km + o1
	uk = kn + o1
	ul = ui - o1
	if ul != 0 {
		km = uj
		kn = uk
		ui = ul
		goto gX
	}
	o2 = uj
	o3 = uk
gY:
	if 18446744073709551608 < uint64(p-kk) {
		goto w
	}
	if guarded {
		if uint64(o3) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(o2) >= m.MaxMem {
			panic(oob{})
		}
	}
	P = o2
	Q = o3
gZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(Q)|(m.MemSize.Load()-uint64(Q+1)) >= 1<<48 {
		panic(oob{})
	}
	Mq = int32(*(*uint8)(unsafe.Add(a, uint64(Q))))
	if !guarded && uint64(P)|(m.MemSize.Load()-uint64(P+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(P))) = uint8(Mq)
	gJ = 1
	if !guarded && uint64(Q+gJ)|(m.MemSize.Load()-uint64(Q+gJ+1)) >= 1<<48 {
		panic(oob{})
	}
	Mr = int32(*(*uint8)(unsafe.Add(a, uint64(Q+gJ))))
	if !guarded && uint64(P+gJ)|(m.MemSize.Load()-uint64(P+gJ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(P+gJ))) = uint8(Mr)
	gK = 2
	if !guarded && uint64(Q+gK)|(m.MemSize.Load()-uint64(Q+gK+1)) >= 1<<48 {
		panic(oob{})
	}
	Ms = int32(*(*uint8)(unsafe.Add(a, uint64(Q+gK))))
	if !guarded && uint64(P+gK)|(m.MemSize.Load()-uint64(P+gK+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(P+gK))) = uint8(Ms)
	gL = 3
	if !guarded && uint64(Q+gL)|(m.MemSize.Load()-uint64(Q+gL+1)) >= 1<<48 {
		panic(oob{})
	}
	Mt = int32(*(*uint8)(unsafe.Add(a, uint64(Q+gL))))
	if !guarded && uint64(P+gL)|(m.MemSize.Load()-uint64(P+gL+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(P+gL))) = uint8(Mt)
	gM = 4
	if !guarded && uint64(Q+gM)|(m.MemSize.Load()-uint64(Q+gM+1)) >= 1<<48 {
		panic(oob{})
	}
	Mu = int32(*(*uint8)(unsafe.Add(a, uint64(Q+gM))))
	if !guarded && uint64(P+gM)|(m.MemSize.Load()-uint64(P+gM+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(P+gM))) = uint8(Mu)
	gN = 5
	if !guarded && uint64(Q+gN)|(m.MemSize.Load()-uint64(Q+gN+1)) >= 1<<48 {
		panic(oob{})
	}
	Mv = int32(*(*uint8)(unsafe.Add(a, uint64(Q+gN))))
	if !guarded && uint64(P+gN)|(m.MemSize.Load()-uint64(P+gN+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(P+gN))) = uint8(Mv)
	gO = 6
	if !guarded && uint64(Q+gO)|(m.MemSize.Load()-uint64(Q+gO+1)) >= 1<<48 {
		panic(oob{})
	}
	Mw = int32(*(*uint8)(unsafe.Add(a, uint64(Q+gO))))
	if !guarded && uint64(P+gO)|(m.MemSize.Load()-uint64(P+gO+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(P+gO))) = uint8(Mw)
	gP = 7
	if !guarded && uint64(Q+gP)|(m.MemSize.Load()-uint64(Q+gP+1)) >= 1<<48 {
		panic(oob{})
	}
	Mx = int32(*(*uint8)(unsafe.Add(a, uint64(Q+gP))))
	if !guarded && uint64(P+gP)|(m.MemSize.Load()-uint64(P+gP+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(P+gP))) = uint8(Mx)
	um = 8
	un = P + um
	if un != kl {
		P = un
		Q = Q + um
		goto gZ
	}
	goto w
gW:
	o2 = h
	o3 = p
	goto gY
gG:
	mT = h
	fz = h
	ko = p
	goto aP
gH:
	if guarded {
		if uint64(p+32)+uint64(_consts[10]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(h+16) >= m.MaxMem {
			panic(oob{})
		}
	}
	bL = h + 16
	bM = p + 32
g0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	up = 16
	gQ = bM - up
	if !guarded && uint64(gQ)|(m.MemSize.Load()-uint64(gQ+8)) >= 1<<48 {
		panic(oob{})
	}
	Eg = *(*int64)(unsafe.Add(a, uint64(gQ)))
	if !guarded && uint64(gQ)|(m.MemSize.Load()-uint64(gQ+16)) >= 1<<48 {
		panic(oob{})
	}
	Eh = *(*int64)(unsafe.Add(a, uint64(gQ)+8))
	if !guarded && uint64(bL)|(m.MemSize.Load()-uint64(bL+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bL)+8)) = Eh
	*(*int64)(unsafe.Add(a, uint64(bL))) = Eg
	if guarded && uint64(bM) >= m.MaxMem || !guarded && uint64(bM)|(m.MemSize.Load()-uint64(bM+8)) >= 1<<48 {
		panic(oob{})
	}
	Ei = *(*int64)(unsafe.Add(a, uint64(bM)))
	if !guarded && uint64(bM)|(m.MemSize.Load()-uint64(bM+16)) >= 1<<48 {
		panic(oob{})
	}
	Ej = *(*int64)(unsafe.Add(a, uint64(bM)+8))
	if !guarded && uint64(bL+24)|(m.MemSize.Load()-uint64(bL+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bL+24))) = Ej
	*(*int64)(unsafe.Add(a, uint64(bL+up))) = Ei
	uq = 32
	ur = bL + uq
	if uint64(ur) < uint64(h+uo) {
		bL = ur
		bM = bM + uq
		goto g0
	}
	goto gI
gJ:
	o6 = ko
	o7 = fz
	goto gL
gP:
	if uint64(ej-a7) < uint64(gZ) {
		ac = d
		ad = a8
		ae = j
		goto a
	}
	mU = uG - ab
	o8 = aq + mU
	if uint64(o8+g0) <= uint64(aq) {
		goto g1
	}
	uH = 0
	uI = uH - mU
	if uI != uH {
		goto g2
	}
g3:
	r = ej - mU
	C = ab
	g2 = mU + g0
	goto gQ
g1:
	if g0 == 0 {
		bu = dk
		goto l
	}
	base.MemoryCopy64(m, ej, o8, g0)
	bu = dk
	goto l
g2:
	base.MemoryCopy64(m, ej, o8, uI)
	goto g3
gR:
	if guarded && uint64(C) >= m.MaxMem || !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+8)) >= 1<<48 {
		panic(oob{})
	}
	Et = *(*int64)(unsafe.Add(a, uint64(C)))
	if !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+16)) >= 1<<48 {
		panic(oob{})
	}
	Eu = *(*int64)(unsafe.Add(a, uint64(C)+8))
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(r)+8)) = Eu
	*(*int64)(unsafe.Add(a, uint64(r))) = Et
	if g2 < 17 {
		bu = dk
		goto l
	}
	if guarded {
		if uint64(C+32)+uint64(_consts[10]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(r+16) >= m.MaxMem {
			panic(oob{})
		}
	}
	bP = r + 16
	bQ = C + 32
g4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uJ = 16
	g3 = bQ - uJ
	if !guarded && uint64(g3)|(m.MemSize.Load()-uint64(g3+8)) >= 1<<48 {
		panic(oob{})
	}
	Ev = *(*int64)(unsafe.Add(a, uint64(g3)))
	if !guarded && uint64(g3)|(m.MemSize.Load()-uint64(g3+16)) >= 1<<48 {
		panic(oob{})
	}
	Ew = *(*int64)(unsafe.Add(a, uint64(g3)+8))
	if !guarded && uint64(bP)|(m.MemSize.Load()-uint64(bP+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bP)+8)) = Ew
	*(*int64)(unsafe.Add(a, uint64(bP))) = Ev
	if guarded && uint64(bQ) >= m.MaxMem || !guarded && uint64(bQ)|(m.MemSize.Load()-uint64(bQ+8)) >= 1<<48 {
		panic(oob{})
	}
	Ex = *(*int64)(unsafe.Add(a, uint64(bQ)))
	if !guarded && uint64(bQ)|(m.MemSize.Load()-uint64(bQ+16)) >= 1<<48 {
		panic(oob{})
	}
	Ey = *(*int64)(unsafe.Add(a, uint64(bQ)+8))
	if !guarded && uint64(bP+24)|(m.MemSize.Load()-uint64(bP+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bP+24))) = Ey
	*(*int64)(unsafe.Add(a, uint64(bP+uJ))) = Ex
	uK = 32
	uL = bP + uK
	if uint64(uL) < uint64(r+g2) {
		bP = uL
		bQ = bQ + uK
		goto g4
	}
	bu = dk
	goto l
gS:
	if guarded && uint64(C) >= m.MaxMem || !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+1)) >= 1<<48 {
		panic(oob{})
	}
	MH = int32(*(*uint8)(unsafe.Add(a, uint64(C))))
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(r))) = uint8(MH)
	g4 = 1
	if !guarded && uint64(C+g4)|(m.MemSize.Load()-uint64(C+g4+1)) >= 1<<48 {
		panic(oob{})
	}
	MI = int32(*(*uint8)(unsafe.Add(a, uint64(C+g4))))
	if !guarded && uint64(r+g4)|(m.MemSize.Load()-uint64(r+g4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(r+g4))) = uint8(MI)
	fA = 2
	if !guarded && uint64(C+fA)|(m.MemSize.Load()-uint64(C+fA+1)) >= 1<<48 {
		panic(oob{})
	}
	MJ = int32(*(*uint8)(unsafe.Add(a, uint64(C+fA))))
	if !guarded && uint64(r+fA)|(m.MemSize.Load()-uint64(r+fA+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(r+fA))) = uint8(MJ)
	g5 = 3
	if !guarded && uint64(C+g5)|(m.MemSize.Load()-uint64(C+g5+1)) >= 1<<48 {
		panic(oob{})
	}
	MK = int32(*(*uint8)(unsafe.Add(a, uint64(C+g5))))
	if !guarded && uint64(r+g5)|(m.MemSize.Load()-uint64(r+g5+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(r+g5))) = uint8(MK)
	fB = gZ << (uint(fA) % 64)
	if guarded && uint64(fB+517104) >= m.MaxMem || !guarded && uint64(fB+517104)|(m.MemSize.Load()-uint64(fB+517104+4)) >= 1<<48 {
		panic(oob{})
	}
	Ez = int64(*(*uint32)(unsafe.Add(a, uint64(fB+517104))))
	kr = C + Ez
	if guarded && uint64(kr) >= m.MaxMem || !guarded && uint64(kr)|(m.MemSize.Load()-uint64(kr+4)) >= 1<<48 {
		panic(oob{})
	}
	ML = *(*int32)(unsafe.Add(a, uint64(kr)))
	if !guarded && uint64(r+4)|(m.MemSize.Load()-uint64(r+4+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(r+4))) = ML
	if !guarded && uint64(fB+517136)|(m.MemSize.Load()-uint64(fB+517136+4)) >= 1<<48 {
		panic(oob{})
	}
	EA = int64(*(*int32)(unsafe.Add(a, uint64(fB+517136))))
	mV = kr - EA
	goto gT
gU:
	if guarded {
		if uint64(bR) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(ek) >= m.MaxMem {
			panic(oob{})
		}
	}
	ks = ek
	kt = bR
g5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(kt)|(m.MemSize.Load()-uint64(kt+8)) >= 1<<48 {
		panic(oob{})
	}
	EC = *(*int64)(unsafe.Add(a, uint64(kt)))
	if !guarded && uint64(ks)|(m.MemSize.Load()-uint64(ks+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ks))) = EC
	uO = 8
	uP = ks + uO
	if uint64(uP) < uint64(uM) {
		ks = uP
		kt = kt + uO
		goto g5
	}
	bu = dk
	goto l
gw:
	if uint64(el-a7) < uint64(g8) {
		ac = d
		ad = a8
		ae = j
		goto a
	}
	mW = uX - ab
	o9 = aq + mW
	if uint64(o9+g7) <= uint64(aq) {
		goto g6
	}
	uY = 0
	uZ = uY - mW
	if uZ != uY {
		goto g7
	}
g8:
	D = ab
	s = el - mW
	hb = mW + g7
	goto gx
g6:
	if g7 == 0 {
		ag = dl
		goto b
	}
	base.MemoryCopy64(m, el, o9, g7)
	ag = dl
	goto b
g7:
	base.MemoryCopy64(m, el, o9, uZ)
	goto g8
gy:
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+8)) >= 1<<48 {
		panic(oob{})
	}
	ER = *(*int64)(unsafe.Add(a, uint64(D)))
	if !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+16)) >= 1<<48 {
		panic(oob{})
	}
	ES = *(*int64)(unsafe.Add(a, uint64(D)+8))
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(s)+8)) = ES
	*(*int64)(unsafe.Add(a, uint64(s))) = ER
	if hb < 17 {
		ag = dl
		goto b
	}
	if guarded {
		if uint64(D+32)+uint64(_consts[10]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(s+16) >= m.MaxMem {
			panic(oob{})
		}
	}
	bW = s + 16
	bX = D + 32
g9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u0 = 16
	hc = bX - u0
	if !guarded && uint64(hc)|(m.MemSize.Load()-uint64(hc+8)) >= 1<<48 {
		panic(oob{})
	}
	ET = *(*int64)(unsafe.Add(a, uint64(hc)))
	if !guarded && uint64(hc)|(m.MemSize.Load()-uint64(hc+16)) >= 1<<48 {
		panic(oob{})
	}
	EU = *(*int64)(unsafe.Add(a, uint64(hc)+8))
	if !guarded && uint64(bW)|(m.MemSize.Load()-uint64(bW+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bW)+8)) = EU
	*(*int64)(unsafe.Add(a, uint64(bW))) = ET
	if guarded && uint64(bX) >= m.MaxMem || !guarded && uint64(bX)|(m.MemSize.Load()-uint64(bX+8)) >= 1<<48 {
		panic(oob{})
	}
	EV = *(*int64)(unsafe.Add(a, uint64(bX)))
	if !guarded && uint64(bX)|(m.MemSize.Load()-uint64(bX+16)) >= 1<<48 {
		panic(oob{})
	}
	EW = *(*int64)(unsafe.Add(a, uint64(bX)+8))
	if !guarded && uint64(bW+24)|(m.MemSize.Load()-uint64(bW+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bW+24))) = EW
	*(*int64)(unsafe.Add(a, uint64(bW+u0))) = EV
	u1 = 32
	u2 = bW + u1
	if uint64(u2) < uint64(s+hb) {
		bW = u2
		bX = bX + u1
		goto g9
	}
	ag = dl
	goto b
gz:
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+1)) >= 1<<48 {
		panic(oob{})
	}
	MM = int32(*(*uint8)(unsafe.Add(a, uint64(D))))
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(s))) = uint8(MM)
	hd = 1
	if !guarded && uint64(D+hd)|(m.MemSize.Load()-uint64(D+hd+1)) >= 1<<48 {
		panic(oob{})
	}
	MN = int32(*(*uint8)(unsafe.Add(a, uint64(D+hd))))
	if !guarded && uint64(s+hd)|(m.MemSize.Load()-uint64(s+hd+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(s+hd))) = uint8(MN)
	fC = 2
	if !guarded && uint64(D+fC)|(m.MemSize.Load()-uint64(D+fC+1)) >= 1<<48 {
		panic(oob{})
	}
	MO = int32(*(*uint8)(unsafe.Add(a, uint64(D+fC))))
	if !guarded && uint64(s+fC)|(m.MemSize.Load()-uint64(s+fC+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(s+fC))) = uint8(MO)
	he = 3
	if !guarded && uint64(D+he)|(m.MemSize.Load()-uint64(D+he+1)) >= 1<<48 {
		panic(oob{})
	}
	MP = int32(*(*uint8)(unsafe.Add(a, uint64(D+he))))
	if !guarded && uint64(s+he)|(m.MemSize.Load()-uint64(s+he+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(s+he))) = uint8(MP)
	fD = g8 << (uint(fC) % 64)
	if guarded && uint64(fD+517104) >= m.MaxMem || !guarded && uint64(fD+517104)|(m.MemSize.Load()-uint64(fD+517104+4)) >= 1<<48 {
		panic(oob{})
	}
	EX = int64(*(*uint32)(unsafe.Add(a, uint64(fD+517104))))
	kv = D + EX
	if guarded && uint64(kv) >= m.MaxMem || !guarded && uint64(kv)|(m.MemSize.Load()-uint64(kv+4)) >= 1<<48 {
		panic(oob{})
	}
	MQ = *(*int32)(unsafe.Add(a, uint64(kv)))
	if !guarded && uint64(s+4)|(m.MemSize.Load()-uint64(s+4+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(s+4))) = MQ
	if !guarded && uint64(fD+517136)|(m.MemSize.Load()-uint64(fD+517136+4)) >= 1<<48 {
		panic(oob{})
	}
	EY = int64(*(*int32)(unsafe.Add(a, uint64(fD+517136))))
	mX = kv - EY
	goto gA
gB:
	if guarded {
		if uint64(bY) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(em) >= m.MaxMem {
			panic(oob{})
		}
	}
	kw = em
	kx = bY
ha:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(kx)|(m.MemSize.Load()-uint64(kx+8)) >= 1<<48 {
		panic(oob{})
	}
	E0 = *(*int64)(unsafe.Add(a, uint64(kx)))
	if !guarded && uint64(kw)|(m.MemSize.Load()-uint64(kw+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(kw))) = E0
	u5 = 8
	u6 = kw + u5
	if uint64(u6) < uint64(u3) {
		kw = u6
		kx = kx + u5
		goto ha
	}
	ag = dl
	goto b
fU:
	if uint64(en-a7) < uint64(hh) {
		ac = d
		ad = a8
		ae = j
		goto a
	}
	mY = ve - ab
	pa = aq + mY
	if uint64(pa+hg) <= uint64(aq) {
		goto hb
	}
	vf = 0
	vg = vf - mY
	if vg != vf {
		goto hc
	}
hd:
	t = en - mY
	E = ab
	hk = mY + hg
	goto fV
hb:
	if hg == 0 {
		ag = dm
		goto b
	}
	base.MemoryCopy64(m, en, pa, hg)
	ag = dm
	goto b
hc:
	base.MemoryCopy64(m, en, pa, vg)
	goto hd
fW:
	if guarded && uint64(E) >= m.MaxMem || !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+8)) >= 1<<48 {
		panic(oob{})
	}
	Ff = *(*int64)(unsafe.Add(a, uint64(E)))
	if !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+16)) >= 1<<48 {
		panic(oob{})
	}
	Fg = *(*int64)(unsafe.Add(a, uint64(E)+8))
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(t)+8)) = Fg
	*(*int64)(unsafe.Add(a, uint64(t))) = Ff
	if hk < 17 {
		ag = dm
		goto b
	}
	if guarded {
		if uint64(E+32)+uint64(_consts[10]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(t+16) >= m.MaxMem {
			panic(oob{})
		}
	}
	b3 = t + 16
	b4 = E + 32
he:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vh = 16
	hl = b4 - vh
	if !guarded && uint64(hl)|(m.MemSize.Load()-uint64(hl+8)) >= 1<<48 {
		panic(oob{})
	}
	Fh = *(*int64)(unsafe.Add(a, uint64(hl)))
	if !guarded && uint64(hl)|(m.MemSize.Load()-uint64(hl+16)) >= 1<<48 {
		panic(oob{})
	}
	Fi = *(*int64)(unsafe.Add(a, uint64(hl)+8))
	if !guarded && uint64(b3)|(m.MemSize.Load()-uint64(b3+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b3)+8)) = Fi
	*(*int64)(unsafe.Add(a, uint64(b3))) = Fh
	if guarded && uint64(b4) >= m.MaxMem || !guarded && uint64(b4)|(m.MemSize.Load()-uint64(b4+8)) >= 1<<48 {
		panic(oob{})
	}
	Fj = *(*int64)(unsafe.Add(a, uint64(b4)))
	if !guarded && uint64(b4)|(m.MemSize.Load()-uint64(b4+16)) >= 1<<48 {
		panic(oob{})
	}
	Fk = *(*int64)(unsafe.Add(a, uint64(b4)+8))
	if !guarded && uint64(b3+24)|(m.MemSize.Load()-uint64(b3+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b3+24))) = Fk
	*(*int64)(unsafe.Add(a, uint64(b3+vh))) = Fj
	vi = 32
	vj = b3 + vi
	if uint64(vj) < uint64(t+hk) {
		b3 = vj
		b4 = b4 + vi
		goto he
	}
	ag = dm
	goto b
fX:
	if guarded && uint64(E) >= m.MaxMem || !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+1)) >= 1<<48 {
		panic(oob{})
	}
	MR = int32(*(*uint8)(unsafe.Add(a, uint64(E))))
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(t))) = uint8(MR)
	hm = 1
	if !guarded && uint64(E+hm)|(m.MemSize.Load()-uint64(E+hm+1)) >= 1<<48 {
		panic(oob{})
	}
	MS = int32(*(*uint8)(unsafe.Add(a, uint64(E+hm))))
	if !guarded && uint64(t+hm)|(m.MemSize.Load()-uint64(t+hm+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(t+hm))) = uint8(MS)
	fE = 2
	if !guarded && uint64(E+fE)|(m.MemSize.Load()-uint64(E+fE+1)) >= 1<<48 {
		panic(oob{})
	}
	MT = int32(*(*uint8)(unsafe.Add(a, uint64(E+fE))))
	if !guarded && uint64(t+fE)|(m.MemSize.Load()-uint64(t+fE+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(t+fE))) = uint8(MT)
	hn = 3
	if !guarded && uint64(E+hn)|(m.MemSize.Load()-uint64(E+hn+1)) >= 1<<48 {
		panic(oob{})
	}
	MU = int32(*(*uint8)(unsafe.Add(a, uint64(E+hn))))
	if !guarded && uint64(t+hn)|(m.MemSize.Load()-uint64(t+hn+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(t+hn))) = uint8(MU)
	fF = hh << (uint(fE) % 64)
	if guarded && uint64(fF+517104) >= m.MaxMem || !guarded && uint64(fF+517104)|(m.MemSize.Load()-uint64(fF+517104+4)) >= 1<<48 {
		panic(oob{})
	}
	Fl = int64(*(*uint32)(unsafe.Add(a, uint64(fF+517104))))
	kA = E + Fl
	if guarded && uint64(kA) >= m.MaxMem || !guarded && uint64(kA)|(m.MemSize.Load()-uint64(kA+4)) >= 1<<48 {
		panic(oob{})
	}
	MV = *(*int32)(unsafe.Add(a, uint64(kA)))
	if !guarded && uint64(t+4)|(m.MemSize.Load()-uint64(t+4+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(t+4))) = MV
	if !guarded && uint64(fF+517136)|(m.MemSize.Load()-uint64(fF+517136+4)) >= 1<<48 {
		panic(oob{})
	}
	Fm = int64(*(*int32)(unsafe.Add(a, uint64(fF+517136))))
	mZ = kA - Fm
	goto fY
fZ:
	if guarded {
		if uint64(b5) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(eo) >= m.MaxMem {
			panic(oob{})
		}
	}
	kB = eo
	kC = b5
hf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(kC)|(m.MemSize.Load()-uint64(kC+8)) >= 1<<48 {
		panic(oob{})
	}
	Fo = *(*int64)(unsafe.Add(a, uint64(kC)))
	if !guarded && uint64(kB)|(m.MemSize.Load()-uint64(kB+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(kB))) = Fo
	vm = 8
	vn = kB + vm
	if uint64(vn) < uint64(vk) {
		kB = vn
		kC = kC + vm
		goto hf
	}
	ag = dm
	goto b
f1:
	ac = d
	ad = ag
	ae = j
	goto a
gt:
	ac = d
	ad = bu
	ae = j
	goto a
f4:
	hq = l0 + 30380
	pf = l0 + 95900
	ep = l0 + 30364
	vw = aY - 32
	vx = l0 + 30360
	i = pd
	qQ = BF
	hr = pe
hg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = d + 256 + base.I64_extend_i32_u(qQ&7)*24
	MX = *(*int32)(unsafe.Add(a, uint64(vx)))
	if MX == 2 {
		goto hh
	}
	az = *(*int64)(unsafe.Add(a, uint64(d)+456))
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+8)) >= 1<<48 {
		panic(oob{})
	}
	kR = *(*int64)(unsafe.Add(a, uint64(l)))
	ws = az + kR
	if uint64(hr) < uint64(ws) {
		goto aR
	}
	if !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+16)) >= 1<<48 {
		panic(oob{})
	}
	h0 = *(*int64)(unsafe.Add(a, uint64(l)+8))
	dp = h0 + kR
	if uint64(vw) < uint64(i+dp) {
		goto aR
	}
	ev = i + kR
	if !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+24)) >= 1<<48 {
		panic(oob{})
	}
	h1 = *(*int64)(unsafe.Add(a, uint64(l)+16))
	if guarded && uint64(az) >= m.MaxMem || !guarded && uint64(az)|(m.MemSize.Load()-uint64(az+8)) >= 1<<48 {
		panic(oob{})
	}
	GC = *(*int64)(unsafe.Add(a, uint64(az)))
	if !guarded && uint64(az)|(m.MemSize.Load()-uint64(az+16)) >= 1<<48 {
		panic(oob{})
	}
	GD = *(*int64)(unsafe.Add(a, uint64(az)+8))
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(i)+8)) = GD
	*(*int64)(unsafe.Add(a, uint64(i))) = GC
	if uint64(kR) <= 16 {
		goto aS
	}
	kS = 16
	if !guarded && uint64(az+kS)|(m.MemSize.Load()-uint64(az+kS+8)) >= 1<<48 {
		panic(oob{})
	}
	GE = *(*int64)(unsafe.Add(a, uint64(az+kS)))
	h2 = 24
	if !guarded && uint64(az+h2)|(m.MemSize.Load()-uint64(az+h2+8)) >= 1<<48 {
		panic(oob{})
	}
	GF = *(*int64)(unsafe.Add(a, uint64(az+h2)))
	if !guarded && uint64(i+h2)|(m.MemSize.Load()-uint64(i+h2+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(i+h2))) = GF
	*(*int64)(unsafe.Add(a, uint64(i+kS))) = GE
	if kR-kS < 17 {
		goto aS
	}
	if guarded {
		if uint64(az+48)+uint64(_consts[10]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(i+32) >= m.MaxMem {
			panic(oob{})
		}
	}
	co = i + 32
	cp = az + 48
hi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wt = 16
	h3 = cp - wt
	if !guarded && uint64(h3)|(m.MemSize.Load()-uint64(h3+8)) >= 1<<48 {
		panic(oob{})
	}
	GG = *(*int64)(unsafe.Add(a, uint64(h3)))
	if !guarded && uint64(h3)|(m.MemSize.Load()-uint64(h3+16)) >= 1<<48 {
		panic(oob{})
	}
	GH = *(*int64)(unsafe.Add(a, uint64(h3)+8))
	if !guarded && uint64(co)|(m.MemSize.Load()-uint64(co+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(co)+8)) = GH
	*(*int64)(unsafe.Add(a, uint64(co))) = GG
	if guarded && uint64(cp) >= m.MaxMem || !guarded && uint64(cp)|(m.MemSize.Load()-uint64(cp+8)) >= 1<<48 {
		panic(oob{})
	}
	GI = *(*int64)(unsafe.Add(a, uint64(cp)))
	if !guarded && uint64(cp)|(m.MemSize.Load()-uint64(cp+16)) >= 1<<48 {
		panic(oob{})
	}
	GJ = *(*int64)(unsafe.Add(a, uint64(cp)+8))
	if !guarded && uint64(co+24)|(m.MemSize.Load()-uint64(co+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(co+24))) = GJ
	*(*int64)(unsafe.Add(a, uint64(co+wt))) = GI
	wu = 32
	wv = co + wu
	if uint64(wv) < uint64(ev) {
		co = wv
		cp = cp + wu
		goto hi
	}
aS:
	ww = ev - h1
	*(*int64)(unsafe.Add(a, uint64(d)+456)) = ws
	if uint64(ev-ab) < uint64(h1) {
		goto hj
	}
	w = ev
	H = ww
	h4 = h0
hk:
	if 16 <= uint64(h1) {
		goto hl
	}
	if uint64(h1) <= 7 {
		goto hm
	}
	if guarded && uint64(H) >= m.MaxMem || !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+8)) >= 1<<48 {
		panic(oob{})
	}
	GS = *(*int64)(unsafe.Add(a, uint64(H)))
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(w))) = GS
	m7 = H
hn:
	if uint64(h4) < 9 {
		ah = dp
		goto c
	}
	wC = w + h4
	wD = 8
	ew = w + wD
	cs = m7 + wD
	if ew-cs <= 15 {
		goto ho
	}
	if guarded && uint64(cs) >= m.MaxMem || !guarded && uint64(cs)|(m.MemSize.Load()-uint64(cs+8)) >= 1<<48 {
		panic(oob{})
	}
	GU = *(*int64)(unsafe.Add(a, uint64(cs)))
	if !guarded && uint64(cs)|(m.MemSize.Load()-uint64(cs+16)) >= 1<<48 {
		panic(oob{})
	}
	GV = *(*int64)(unsafe.Add(a, uint64(cs)+8))
	if guarded && uint64(ew) >= m.MaxMem || !guarded && uint64(ew)|(m.MemSize.Load()-uint64(ew+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ew)+8)) = GV
	*(*int64)(unsafe.Add(a, uint64(ew))) = GU
	if h4-8 < 17 {
		ah = dp
		goto c
	}
	if guarded {
		if uint64(m7+40)+uint64(_consts[10]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(w+24) >= m.MaxMem {
			panic(oob{})
		}
	}
	ct = w + 24
	cu = m7 + 40
hp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wG = 16
	h8 = cu - wG
	if !guarded && uint64(h8)|(m.MemSize.Load()-uint64(h8+8)) >= 1<<48 {
		panic(oob{})
	}
	GW = *(*int64)(unsafe.Add(a, uint64(h8)))
	if !guarded && uint64(h8)|(m.MemSize.Load()-uint64(h8+16)) >= 1<<48 {
		panic(oob{})
	}
	GX = *(*int64)(unsafe.Add(a, uint64(h8)+8))
	if !guarded && uint64(ct)|(m.MemSize.Load()-uint64(ct+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ct)+8)) = GX
	*(*int64)(unsafe.Add(a, uint64(ct))) = GW
	if guarded && uint64(cu) >= m.MaxMem || !guarded && uint64(cu)|(m.MemSize.Load()-uint64(cu+8)) >= 1<<48 {
		panic(oob{})
	}
	GY = *(*int64)(unsafe.Add(a, uint64(cu)))
	if !guarded && uint64(cu)|(m.MemSize.Load()-uint64(cu+16)) >= 1<<48 {
		panic(oob{})
	}
	GZ = *(*int64)(unsafe.Add(a, uint64(cu)+8))
	if !guarded && uint64(ct+24)|(m.MemSize.Load()-uint64(ct+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ct+24))) = GZ
	*(*int64)(unsafe.Add(a, uint64(ct+wG))) = GY
	wH = 32
	wI = ct + wH
	if uint64(wI) < uint64(wC) {
		ct = wI
		cu = cu + wH
		goto hp
	}
	ah = dp
c:
	if 18446744073709551496 < uint64(ah) {
		goto hq
	}
	pq = hr
	pr = i + ah
hr:
	BG = qQ + 1
	if BG != at {
		i = pr
		qQ = BG
		hr = pq
		goto hg
	}
	wJ = pr
	wK = pq
	goto f5
m:
	if 18446744073709551497 <= uint64(bv) {
		goto hs
	}
	pq = pf
	pr = ay + bv
	goto hr
aR:
	if !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+24)) >= 1<<48 {
		panic(oob{})
	}
	G9 = *(*int64)(unsafe.Add(a, uint64(l)+16))
	*(*int64)(unsafe.Add(a, uint64(d)+64)) = G9
	Ha = *(*int64)(unsafe.Add(a, uint64(l)+8))
	*(*int64)(unsafe.Add(a, uint64(d)+56)) = Ha
	Hb = *(*int64)(unsafe.Add(a, uint64(l)))
	*(*int64)(unsafe.Add(a, uint64(d)+48)) = Hb
	m.StepsLeft = b - 1
	Hc = Fn8432(m, i, aY, d+48, d+456, hr, ab, a7, aq)
	a = m.M
	b = m.StepsLeft
	ah = Hc
	goto c
aT:
	if !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+24)) >= 1<<48 {
		panic(oob{})
	}
	G5 = *(*int64)(unsafe.Add(a, uint64(l)+16))
	*(*int64)(unsafe.Add(a, uint64(d)+40)) = G5
	G6 = *(*int64)(unsafe.Add(a, uint64(l)+8))
	*(*int64)(unsafe.Add(a, uint64(d)+32)) = G6
	G7 = *(*int64)(unsafe.Add(a, uint64(l)))
	*(*int64)(unsafe.Add(a, uint64(d)+24)) = G7
	m.StepsLeft = b - 1
	G8 = Fn8433(m, i, aY, wb, d+24, d+456, hr, ab, a7, aq)
	a = m.M
	b = m.StepsLeft
	ah = G8
	goto c
aU:
	G1 = *(*int64)(unsafe.Add(a, uint64(l)+16))
	*(*int64)(unsafe.Add(a, uint64(d)+16)) = G1
	G2 = *(*int64)(unsafe.Add(a, uint64(l)+8))
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = G2
	G3 = *(*int64)(unsafe.Add(a, uint64(l)))
	*(*int64)(unsafe.Add(a, uint64(d))) = G3
	m.StepsLeft = b - 1
	G4 = Fn8432(m, ay, aY, d, d+456, pf, ab, a7, aq)
	a = m.M
	b = m.StepsLeft
	bv = G4
	goto m
hh:
	q = *(*int64)(unsafe.Add(a, uint64(d)+456))
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+8)) >= 1<<48 {
		panic(oob{})
	}
	hs = *(*int64)(unsafe.Add(a, uint64(l)))
	m0 = q + hs
	kD = *(*int64)(unsafe.Add(a, uint64(l0+30352)))
	if uint64(kD) < uint64(m0) {
		goto ht
	}
	wb = m0 - 32
	if uint64(hr) < uint64(m0) {
		goto aT
	}
	if !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+16)) >= 1<<48 {
		panic(oob{})
	}
	hR = *(*int64)(unsafe.Add(a, uint64(l)+8))
	do = hR + hs
	if uint64(wb) < uint64(i+do) {
		goto aT
	}
	et = i + hs
	if !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+24)) >= 1<<48 {
		panic(oob{})
	}
	hS = *(*int64)(unsafe.Add(a, uint64(l)+16))
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+8)) >= 1<<48 {
		panic(oob{})
	}
	Ge = *(*int64)(unsafe.Add(a, uint64(q)))
	if !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+16)) >= 1<<48 {
		panic(oob{})
	}
	Gf = *(*int64)(unsafe.Add(a, uint64(q)+8))
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(i)+8)) = Gf
	*(*int64)(unsafe.Add(a, uint64(i))) = Ge
	if uint64(hs) <= 16 {
		goto aV
	}
	kN = 16
	if !guarded && uint64(q+kN)|(m.MemSize.Load()-uint64(q+kN+8)) >= 1<<48 {
		panic(oob{})
	}
	Gg = *(*int64)(unsafe.Add(a, uint64(q+kN)))
	hT = 24
	if !guarded && uint64(q+hT)|(m.MemSize.Load()-uint64(q+hT+8)) >= 1<<48 {
		panic(oob{})
	}
	Gh = *(*int64)(unsafe.Add(a, uint64(q+hT)))
	if !guarded && uint64(i+hT)|(m.MemSize.Load()-uint64(i+hT+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(i+hT))) = Gh
	*(*int64)(unsafe.Add(a, uint64(i+kN))) = Gg
	if hs-kN < 17 {
		goto aV
	}
	if guarded {
		if uint64(q+48)+uint64(_consts[10]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(i+32) >= m.MaxMem {
			panic(oob{})
		}
	}
	ch = i + 32
	ci = q + 48
hu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wc = 16
	hU = ci - wc
	if !guarded && uint64(hU)|(m.MemSize.Load()-uint64(hU+8)) >= 1<<48 {
		panic(oob{})
	}
	Gi = *(*int64)(unsafe.Add(a, uint64(hU)))
	if !guarded && uint64(hU)|(m.MemSize.Load()-uint64(hU+16)) >= 1<<48 {
		panic(oob{})
	}
	Gj = *(*int64)(unsafe.Add(a, uint64(hU)+8))
	if !guarded && uint64(ch)|(m.MemSize.Load()-uint64(ch+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ch)+8)) = Gj
	*(*int64)(unsafe.Add(a, uint64(ch))) = Gi
	if guarded && uint64(ci) >= m.MaxMem || !guarded && uint64(ci)|(m.MemSize.Load()-uint64(ci+8)) >= 1<<48 {
		panic(oob{})
	}
	Gk = *(*int64)(unsafe.Add(a, uint64(ci)))
	if !guarded && uint64(ci)|(m.MemSize.Load()-uint64(ci+16)) >= 1<<48 {
		panic(oob{})
	}
	Gl = *(*int64)(unsafe.Add(a, uint64(ci)+8))
	if !guarded && uint64(ch+24)|(m.MemSize.Load()-uint64(ch+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ch+24))) = Gl
	*(*int64)(unsafe.Add(a, uint64(ch+wc))) = Gk
	wd = 32
	we = ch + wd
	if uint64(we) < uint64(et) {
		ch = we
		ci = ci + wd
		goto hu
	}
aV:
	wf = et - hS
	*(*int64)(unsafe.Add(a, uint64(d)+456)) = m0
	if uint64(et-ab) < uint64(hS) {
		goto hv
	}
	G = wf
	hV = hR
	v = et
hw:
	if 16 <= uint64(hS) {
		goto hx
	}
	if uint64(hS) <= 7 {
		goto hy
	}
	if guarded && uint64(G) >= m.MaxMem || !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+8)) >= 1<<48 {
		panic(oob{})
	}
	Gu = *(*int64)(unsafe.Add(a, uint64(G)))
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(v))) = Gu
	m5 = G
hz:
	if uint64(hV) < 9 {
		ah = do
		goto c
	}
	wl = hV + v
	wm = 8
	eu = v + wm
	cl = m5 + wm
	if eu-cl <= 15 {
		goto hA
	}
	if guarded && uint64(cl) >= m.MaxMem || !guarded && uint64(cl)|(m.MemSize.Load()-uint64(cl+8)) >= 1<<48 {
		panic(oob{})
	}
	Gw = *(*int64)(unsafe.Add(a, uint64(cl)))
	if !guarded && uint64(cl)|(m.MemSize.Load()-uint64(cl+16)) >= 1<<48 {
		panic(oob{})
	}
	Gx = *(*int64)(unsafe.Add(a, uint64(cl)+8))
	if guarded && uint64(eu) >= m.MaxMem || !guarded && uint64(eu)|(m.MemSize.Load()-uint64(eu+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(eu)+8)) = Gx
	*(*int64)(unsafe.Add(a, uint64(eu))) = Gw
	if hV-8 < 17 {
		ah = do
		goto c
	}
	if guarded {
		if uint64(m5+40)+uint64(_consts[10]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(v+24) >= m.MaxMem {
			panic(oob{})
		}
	}
	cm = v + 24
	cn = m5 + 40
hB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wp = 16
	hZ = cn - wp
	if !guarded && uint64(hZ)|(m.MemSize.Load()-uint64(hZ+8)) >= 1<<48 {
		panic(oob{})
	}
	Gy = *(*int64)(unsafe.Add(a, uint64(hZ)))
	if !guarded && uint64(hZ)|(m.MemSize.Load()-uint64(hZ+16)) >= 1<<48 {
		panic(oob{})
	}
	Gz = *(*int64)(unsafe.Add(a, uint64(hZ)+8))
	if !guarded && uint64(cm)|(m.MemSize.Load()-uint64(cm+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cm)+8)) = Gz
	*(*int64)(unsafe.Add(a, uint64(cm))) = Gy
	if guarded && uint64(cn) >= m.MaxMem || !guarded && uint64(cn)|(m.MemSize.Load()-uint64(cn+8)) >= 1<<48 {
		panic(oob{})
	}
	GA = *(*int64)(unsafe.Add(a, uint64(cn)))
	if !guarded && uint64(cn)|(m.MemSize.Load()-uint64(cn+16)) >= 1<<48 {
		panic(oob{})
	}
	GB = *(*int64)(unsafe.Add(a, uint64(cn)+8))
	if !guarded && uint64(cm+24)|(m.MemSize.Load()-uint64(cm+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cm+24))) = GB
	*(*int64)(unsafe.Add(a, uint64(cm+wp))) = GA
	wq = 32
	wr = cm + wq
	if uint64(wr) < uint64(wl) {
		cm = wr
		cn = cn + wq
		goto hB
	}
	ah = do
	goto c
ht:
	if q == kD {
		goto hC
	}
	eq = kD - q
	if uint64(aY-i) < uint64(eq) {
		goto hD
	}
	kE = i + eq
	vy = i - q
	if base.B2i32(vy <= -8)&base.B2i32(7 < eq) == 0 {
		goto hE
	}
	if 18446744073709551599 < uint64(vy) {
		goto hF
	}
	pj = kE - 32
	if uint64(pj) < uint64(i) {
		m1 = i
		fG = i
		kH = q
		goto aW
	}
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+8)) >= 1<<48 {
		panic(oob{})
	}
	FJ = *(*int64)(unsafe.Add(a, uint64(q)))
	if !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+16)) >= 1<<48 {
		panic(oob{})
	}
	FK = *(*int64)(unsafe.Add(a, uint64(q)+8))
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(i)+8)) = FK
	*(*int64)(unsafe.Add(a, uint64(i))) = FJ
	vG = eq - 32
	if 49 <= uint64(eq) {
		goto hG
	}
hH:
	m1 = pj
	fG = pj
	kH = q + vG
aW:
	if uint64(kE) <= uint64(fG) {
		goto x
	}
	vK = i + eq - m1
	vL = vK & 7
	if vL == 0 {
		goto hI
	}
	if guarded {
		if uint64(kH) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(fG) >= m.MaxMem {
			panic(oob{})
		}
	}
	vM = vL
	kI = kH
	kJ = fG
hJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(kI)|(m.MemSize.Load()-uint64(kI+1)) >= 1<<48 {
		panic(oob{})
	}
	M7 = int32(*(*uint8)(unsafe.Add(a, uint64(kI))))
	if !guarded && uint64(kJ)|(m.MemSize.Load()-uint64(kJ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(kJ))) = uint8(M7)
	pk = 1
	vN = kJ + pk
	vO = kI + pk
	vP = vM - pk
	if vP != 0 {
		vM = vP
		kI = vO
		kJ = vN
		goto hJ
	}
	pl = vO
	pm = vN
hK:
	if uint64(i+kD+(m1+q^-1)) < 7 {
		goto x
	}
	if guarded {
		if uint64(pl) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(pm) >= m.MaxMem {
			panic(oob{})
		}
	}
	V = pl
	W = pm
hL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(V)|(m.MemSize.Load()-uint64(V+1)) >= 1<<48 {
		panic(oob{})
	}
	M8 = int32(*(*uint8)(unsafe.Add(a, uint64(V))))
	if !guarded && uint64(W)|(m.MemSize.Load()-uint64(W+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(W))) = uint8(M8)
	hB = 1
	if !guarded && uint64(V+hB)|(m.MemSize.Load()-uint64(V+hB+1)) >= 1<<48 {
		panic(oob{})
	}
	M9 = int32(*(*uint8)(unsafe.Add(a, uint64(V+hB))))
	if !guarded && uint64(W+hB)|(m.MemSize.Load()-uint64(W+hB+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(W+hB))) = uint8(M9)
	hC = 2
	if !guarded && uint64(V+hC)|(m.MemSize.Load()-uint64(V+hC+1)) >= 1<<48 {
		panic(oob{})
	}
	Na = int32(*(*uint8)(unsafe.Add(a, uint64(V+hC))))
	if !guarded && uint64(W+hC)|(m.MemSize.Load()-uint64(W+hC+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(W+hC))) = uint8(Na)
	hD = 3
	if !guarded && uint64(V+hD)|(m.MemSize.Load()-uint64(V+hD+1)) >= 1<<48 {
		panic(oob{})
	}
	Nb = int32(*(*uint8)(unsafe.Add(a, uint64(V+hD))))
	if !guarded && uint64(W+hD)|(m.MemSize.Load()-uint64(W+hD+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(W+hD))) = uint8(Nb)
	hE = 4
	if !guarded && uint64(V+hE)|(m.MemSize.Load()-uint64(V+hE+1)) >= 1<<48 {
		panic(oob{})
	}
	Nc = int32(*(*uint8)(unsafe.Add(a, uint64(V+hE))))
	if !guarded && uint64(W+hE)|(m.MemSize.Load()-uint64(W+hE+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(W+hE))) = uint8(Nc)
	hF = 5
	if !guarded && uint64(V+hF)|(m.MemSize.Load()-uint64(V+hF+1)) >= 1<<48 {
		panic(oob{})
	}
	Nd = int32(*(*uint8)(unsafe.Add(a, uint64(V+hF))))
	if !guarded && uint64(W+hF)|(m.MemSize.Load()-uint64(W+hF+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(W+hF))) = uint8(Nd)
	hG = 6
	if !guarded && uint64(V+hG)|(m.MemSize.Load()-uint64(V+hG+1)) >= 1<<48 {
		panic(oob{})
	}
	Ne = int32(*(*uint8)(unsafe.Add(a, uint64(V+hG))))
	if !guarded && uint64(W+hG)|(m.MemSize.Load()-uint64(W+hG+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(W+hG))) = uint8(Ne)
	hH = 7
	if !guarded && uint64(V+hH)|(m.MemSize.Load()-uint64(V+hH+1)) >= 1<<48 {
		panic(oob{})
	}
	Nf = int32(*(*uint8)(unsafe.Add(a, uint64(V+hH))))
	if !guarded && uint64(W+hH)|(m.MemSize.Load()-uint64(W+hH+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(W+hH))) = uint8(Nf)
	vQ = 8
	vR = W + vQ
	if vR != fG+vK {
		V = V + vQ
		W = vR
		goto hL
	}
x:
	FP = *(*int64)(unsafe.Add(a, uint64(l)))
	vS = FP - eq
	*(*int64)(unsafe.Add(a, uint64(l))) = vS
	hI = vS
	ay = kE
hM:
	*(*int32)(unsafe.Add(a, uint64(vx))) = 0
	if !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+24)) >= 1<<48 {
		panic(oob{})
	}
	hJ = *(*int64)(unsafe.Add(a, uint64(l)+16))
	hK = *(*int64)(unsafe.Add(a, uint64(l)+8))
	*(*int64)(unsafe.Add(a, uint64(d)+456)) = ep
	vT = hI + ep
	if uint64(pf) < uint64(vT) {
		goto aU
	}
	dn = hI + hK
	if uint64(vw) < uint64(ay+dn) {
		goto aU
	}
	er = hI + ay
	if !guarded && uint64(ep)|(m.MemSize.Load()-uint64(ep+8)) >= 1<<48 {
		panic(oob{})
	}
	FQ = *(*int64)(unsafe.Add(a, uint64(ep)))
	if !guarded && uint64(ep)|(m.MemSize.Load()-uint64(ep+16)) >= 1<<48 {
		panic(oob{})
	}
	FR = *(*int64)(unsafe.Add(a, uint64(ep)+8))
	if guarded && uint64(ay) >= m.MaxMem || !guarded && uint64(ay)|(m.MemSize.Load()-uint64(ay+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ay)+8)) = FR
	*(*int64)(unsafe.Add(a, uint64(ay))) = FQ
	if uint64(hI) <= 16 {
		goto aX
	}
	if !guarded && uint64(hq)|(m.MemSize.Load()-uint64(hq+8)) >= 1<<48 {
		panic(oob{})
	}
	FS = *(*int64)(unsafe.Add(a, uint64(hq)))
	if !guarded && uint64(hq)|(m.MemSize.Load()-uint64(hq+16)) >= 1<<48 {
		panic(oob{})
	}
	FT = *(*int64)(unsafe.Add(a, uint64(hq)+8))
	if !guarded && uint64(ay+24)|(m.MemSize.Load()-uint64(ay+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ay+24))) = FT
	vU = 16
	*(*int64)(unsafe.Add(a, uint64(ay+vU))) = FS
	if hI-vU < 17 {
		goto aX
	}
	if guarded {
		if uint64(l0+30412)+uint64(_consts[10]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(ay+32) >= m.MaxMem {
			panic(oob{})
		}
	}
	ca = ay + 32
	cb = l0 + 30412
hN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vV = 16
	hL = cb - vV
	if !guarded && uint64(hL)|(m.MemSize.Load()-uint64(hL+8)) >= 1<<48 {
		panic(oob{})
	}
	FU = *(*int64)(unsafe.Add(a, uint64(hL)))
	if !guarded && uint64(hL)|(m.MemSize.Load()-uint64(hL+16)) >= 1<<48 {
		panic(oob{})
	}
	FV = *(*int64)(unsafe.Add(a, uint64(hL)+8))
	if !guarded && uint64(ca)|(m.MemSize.Load()-uint64(ca+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ca)+8)) = FV
	*(*int64)(unsafe.Add(a, uint64(ca))) = FU
	if guarded && uint64(cb) >= m.MaxMem || !guarded && uint64(cb)|(m.MemSize.Load()-uint64(cb+8)) >= 1<<48 {
		panic(oob{})
	}
	FW = *(*int64)(unsafe.Add(a, uint64(cb)))
	if !guarded && uint64(cb)|(m.MemSize.Load()-uint64(cb+16)) >= 1<<48 {
		panic(oob{})
	}
	FX = *(*int64)(unsafe.Add(a, uint64(cb)+8))
	if !guarded && uint64(ca+24)|(m.MemSize.Load()-uint64(ca+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ca+24))) = FX
	*(*int64)(unsafe.Add(a, uint64(ca+vV))) = FW
	vW = 32
	vX = ca + vW
	if uint64(vX) < uint64(er) {
		ca = vX
		cb = cb + vW
		goto hN
	}
aX:
	vY = er - hJ
	*(*int64)(unsafe.Add(a, uint64(d)+456)) = vT
	if uint64(er-ab) < uint64(hJ) {
		goto hO
	}
	u = er
	F = vY
	hM = hK
hP:
	if 16 <= uint64(hJ) {
		goto hQ
	}
	if uint64(hJ) <= 7 {
		goto hR
	}
	if guarded && uint64(F) >= m.MaxMem || !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+8)) >= 1<<48 {
		panic(oob{})
	}
	F6 = *(*int64)(unsafe.Add(a, uint64(F)))
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(u))) = F6
	m3 = F
hS:
	if uint64(hM) < 9 {
		bv = dn
		goto m
	}
	v4 = u + hM
	v5 = 8
	es = u + v5
	ce = m3 + v5
	if es-ce <= 15 {
		goto hT
	}
	if guarded && uint64(ce) >= m.MaxMem || !guarded && uint64(ce)|(m.MemSize.Load()-uint64(ce+8)) >= 1<<48 {
		panic(oob{})
	}
	F8 = *(*int64)(unsafe.Add(a, uint64(ce)))
	if !guarded && uint64(ce)|(m.MemSize.Load()-uint64(ce+16)) >= 1<<48 {
		panic(oob{})
	}
	F9 = *(*int64)(unsafe.Add(a, uint64(ce)+8))
	if guarded && uint64(es) >= m.MaxMem || !guarded && uint64(es)|(m.MemSize.Load()-uint64(es+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(es)+8)) = F9
	*(*int64)(unsafe.Add(a, uint64(es))) = F8
	if hM-8 < 17 {
		bv = dn
		goto m
	}
	if guarded {
		if uint64(m3+40)+uint64(_consts[10]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(u+24) >= m.MaxMem {
			panic(oob{})
		}
	}
	cf = u + 24
	cg = m3 + 40
hU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v8 = 16
	hQ = cg - v8
	if !guarded && uint64(hQ)|(m.MemSize.Load()-uint64(hQ+8)) >= 1<<48 {
		panic(oob{})
	}
	Ga = *(*int64)(unsafe.Add(a, uint64(hQ)))
	if !guarded && uint64(hQ)|(m.MemSize.Load()-uint64(hQ+16)) >= 1<<48 {
		panic(oob{})
	}
	Gb = *(*int64)(unsafe.Add(a, uint64(hQ)+8))
	if !guarded && uint64(cf)|(m.MemSize.Load()-uint64(cf+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cf)+8)) = Gb
	*(*int64)(unsafe.Add(a, uint64(cf))) = Ga
	if guarded && uint64(cg) >= m.MaxMem || !guarded && uint64(cg)|(m.MemSize.Load()-uint64(cg+8)) >= 1<<48 {
		panic(oob{})
	}
	Gc = *(*int64)(unsafe.Add(a, uint64(cg)))
	if !guarded && uint64(cg)|(m.MemSize.Load()-uint64(cg+16)) >= 1<<48 {
		panic(oob{})
	}
	Gd = *(*int64)(unsafe.Add(a, uint64(cg)+8))
	if !guarded && uint64(cf+24)|(m.MemSize.Load()-uint64(cf+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cf+24))) = Gd
	*(*int64)(unsafe.Add(a, uint64(cf+v8))) = Gc
	v9 = 32
	wa = cf + v9
	if uint64(wa) < uint64(v4) {
		cf = wa
		cg = cg + v9
		goto hU
	}
	bv = dn
	goto m
hC:
	hI = hs
	ay = i
	goto hM
hD:
	ac = d
	ad = -70
	ae = j
	goto a
hE:
	if uint64(kE) <= uint64(i) {
		goto x
	}
	vz = eq & 7
	if vz == 0 {
		goto hV
	}
	if guarded {
		if uint64(q) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(i) >= m.MaxMem {
			panic(oob{})
		}
	}
	kF = i
	kG = q
	vA = vz
hW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(kG)|(m.MemSize.Load()-uint64(kG+1)) >= 1<<48 {
		panic(oob{})
	}
	MY = int32(*(*uint8)(unsafe.Add(a, uint64(kG))))
	if !guarded && uint64(kF)|(m.MemSize.Load()-uint64(kF+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(kF))) = uint8(MY)
	pg = 1
	vB = kF + pg
	vC = kG + pg
	vD = vA - pg
	if vD != 0 {
		kF = vB
		kG = vC
		vA = vD
		goto hW
	}
	ph = vB
	pi = vC
hX:
	if 18446744073709551608 < uint64(q-kD) {
		goto x
	}
	if guarded {
		if uint64(pi) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(ph) >= m.MaxMem {
			panic(oob{})
		}
	}
	T = ph
	U = pi
hY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(U)|(m.MemSize.Load()-uint64(U+1)) >= 1<<48 {
		panic(oob{})
	}
	MZ = int32(*(*uint8)(unsafe.Add(a, uint64(U))))
	if !guarded && uint64(T)|(m.MemSize.Load()-uint64(T+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(T))) = uint8(MZ)
	ht = 1
	if !guarded && uint64(U+ht)|(m.MemSize.Load()-uint64(U+ht+1)) >= 1<<48 {
		panic(oob{})
	}
	M0 = int32(*(*uint8)(unsafe.Add(a, uint64(U+ht))))
	if !guarded && uint64(T+ht)|(m.MemSize.Load()-uint64(T+ht+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(T+ht))) = uint8(M0)
	hu = 2
	if !guarded && uint64(U+hu)|(m.MemSize.Load()-uint64(U+hu+1)) >= 1<<48 {
		panic(oob{})
	}
	M1 = int32(*(*uint8)(unsafe.Add(a, uint64(U+hu))))
	if !guarded && uint64(T+hu)|(m.MemSize.Load()-uint64(T+hu+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(T+hu))) = uint8(M1)
	hv = 3
	if !guarded && uint64(U+hv)|(m.MemSize.Load()-uint64(U+hv+1)) >= 1<<48 {
		panic(oob{})
	}
	M2 = int32(*(*uint8)(unsafe.Add(a, uint64(U+hv))))
	if !guarded && uint64(T+hv)|(m.MemSize.Load()-uint64(T+hv+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(T+hv))) = uint8(M2)
	hw = 4
	if !guarded && uint64(U+hw)|(m.MemSize.Load()-uint64(U+hw+1)) >= 1<<48 {
		panic(oob{})
	}
	M3 = int32(*(*uint8)(unsafe.Add(a, uint64(U+hw))))
	if !guarded && uint64(T+hw)|(m.MemSize.Load()-uint64(T+hw+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(T+hw))) = uint8(M3)
	hx = 5
	if !guarded && uint64(U+hx)|(m.MemSize.Load()-uint64(U+hx+1)) >= 1<<48 {
		panic(oob{})
	}
	M4 = int32(*(*uint8)(unsafe.Add(a, uint64(U+hx))))
	if !guarded && uint64(T+hx)|(m.MemSize.Load()-uint64(T+hx+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(T+hx))) = uint8(M4)
	hy = 6
	if !guarded && uint64(U+hy)|(m.MemSize.Load()-uint64(U+hy+1)) >= 1<<48 {
		panic(oob{})
	}
	M5 = int32(*(*uint8)(unsafe.Add(a, uint64(U+hy))))
	if !guarded && uint64(T+hy)|(m.MemSize.Load()-uint64(T+hy+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(T+hy))) = uint8(M5)
	hz = 7
	if !guarded && uint64(U+hz)|(m.MemSize.Load()-uint64(U+hz+1)) >= 1<<48 {
		panic(oob{})
	}
	M6 = int32(*(*uint8)(unsafe.Add(a, uint64(U+hz))))
	if !guarded && uint64(T+hz)|(m.MemSize.Load()-uint64(T+hz+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(T+hz))) = uint8(M6)
	vE = 8
	vF = T + vE
	if vF != kE {
		T = vF
		U = U + vE
		goto hY
	}
	goto x
hV:
	ph = i
	pi = q
	goto hX
hF:
	m1 = i
	fG = i
	kH = q
	goto aW
hG:
	if guarded {
		if uint64(q+32)+uint64(_consts[10]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(i+16) >= m.MaxMem {
			panic(oob{})
		}
	}
	b8 = i + 16
	b9 = q + 32
hZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vH = 16
	hA = b9 - vH
	if !guarded && uint64(hA)|(m.MemSize.Load()-uint64(hA+8)) >= 1<<48 {
		panic(oob{})
	}
	FL = *(*int64)(unsafe.Add(a, uint64(hA)))
	if !guarded && uint64(hA)|(m.MemSize.Load()-uint64(hA+16)) >= 1<<48 {
		panic(oob{})
	}
	FM = *(*int64)(unsafe.Add(a, uint64(hA)+8))
	if !guarded && uint64(b8)|(m.MemSize.Load()-uint64(b8+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b8)+8)) = FM
	*(*int64)(unsafe.Add(a, uint64(b8))) = FL
	if guarded && uint64(b9) >= m.MaxMem || !guarded && uint64(b9)|(m.MemSize.Load()-uint64(b9+8)) >= 1<<48 {
		panic(oob{})
	}
	FN = *(*int64)(unsafe.Add(a, uint64(b9)))
	if !guarded && uint64(b9)|(m.MemSize.Load()-uint64(b9+16)) >= 1<<48 {
		panic(oob{})
	}
	FO = *(*int64)(unsafe.Add(a, uint64(b9)+8))
	if !guarded && uint64(b8+24)|(m.MemSize.Load()-uint64(b8+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b8+24))) = FO
	*(*int64)(unsafe.Add(a, uint64(b8+vH))) = FN
	vI = 32
	vJ = b8 + vI
	if uint64(vJ) < uint64(i+vG) {
		b8 = vJ
		b9 = b9 + vI
		goto hZ
	}
	goto hH
hI:
	pl = kH
	pm = fG
	goto hK
hO:
	if uint64(er-a7) < uint64(hJ) {
		ac = d
		ad = a8
		ae = j
		goto a
	}
	m2 = vY - ab
	pn = aq + m2
	if uint64(pn+hK) <= uint64(aq) {
		goto h0
	}
	vZ = 0
	v0 = vZ - m2
	if v0 != vZ {
		goto h1
	}
h2:
	u = er - m2
	F = ab
	hM = m2 + hK
	goto hP
h0:
	if hK == 0 {
		bv = dn
		goto m
	}
	base.MemoryCopy64(m, er, pn, hK)
	bv = dn
	goto m
h1:
	base.MemoryCopy64(m, er, pn, v0)
	goto h2
hQ:
	if guarded && uint64(F) >= m.MaxMem || !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+8)) >= 1<<48 {
		panic(oob{})
	}
	FY = *(*int64)(unsafe.Add(a, uint64(F)))
	if !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+16)) >= 1<<48 {
		panic(oob{})
	}
	FZ = *(*int64)(unsafe.Add(a, uint64(F)+8))
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(u)+8)) = FZ
	*(*int64)(unsafe.Add(a, uint64(u))) = FY
	if hM < 17 {
		bv = dn
		goto m
	}
	if guarded {
		if uint64(F+32)+uint64(_consts[10]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(u+16) >= m.MaxMem {
			panic(oob{})
		}
	}
	cc = u + 16
	cd = F + 32
h3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v1 = 16
	hN = cd - v1
	if !guarded && uint64(hN)|(m.MemSize.Load()-uint64(hN+8)) >= 1<<48 {
		panic(oob{})
	}
	F0 = *(*int64)(unsafe.Add(a, uint64(hN)))
	if !guarded && uint64(hN)|(m.MemSize.Load()-uint64(hN+16)) >= 1<<48 {
		panic(oob{})
	}
	F1 = *(*int64)(unsafe.Add(a, uint64(hN)+8))
	if !guarded && uint64(cc)|(m.MemSize.Load()-uint64(cc+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cc)+8)) = F1
	*(*int64)(unsafe.Add(a, uint64(cc))) = F0
	if guarded && uint64(cd) >= m.MaxMem || !guarded && uint64(cd)|(m.MemSize.Load()-uint64(cd+8)) >= 1<<48 {
		panic(oob{})
	}
	F2 = *(*int64)(unsafe.Add(a, uint64(cd)))
	if !guarded && uint64(cd)|(m.MemSize.Load()-uint64(cd+16)) >= 1<<48 {
		panic(oob{})
	}
	F3 = *(*int64)(unsafe.Add(a, uint64(cd)+8))
	if !guarded && uint64(cc+24)|(m.MemSize.Load()-uint64(cc+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cc+24))) = F3
	*(*int64)(unsafe.Add(a, uint64(cc+v1))) = F2
	v2 = 32
	v3 = cc + v2
	if uint64(v3) < uint64(u+hM) {
		cc = v3
		cd = cd + v2
		goto h3
	}
	bv = dn
	goto m
hR:
	if guarded && uint64(F) >= m.MaxMem || !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+1)) >= 1<<48 {
		panic(oob{})
	}
	Ng = int32(*(*uint8)(unsafe.Add(a, uint64(F))))
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(u))) = uint8(Ng)
	hO = 1
	if !guarded && uint64(F+hO)|(m.MemSize.Load()-uint64(F+hO+1)) >= 1<<48 {
		panic(oob{})
	}
	Nh = int32(*(*uint8)(unsafe.Add(a, uint64(F+hO))))
	if !guarded && uint64(u+hO)|(m.MemSize.Load()-uint64(u+hO+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(u+hO))) = uint8(Nh)
	fH = 2
	if !guarded && uint64(F+fH)|(m.MemSize.Load()-uint64(F+fH+1)) >= 1<<48 {
		panic(oob{})
	}
	Ni = int32(*(*uint8)(unsafe.Add(a, uint64(F+fH))))
	if !guarded && uint64(u+fH)|(m.MemSize.Load()-uint64(u+fH+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(u+fH))) = uint8(Ni)
	hP = 3
	if !guarded && uint64(F+hP)|(m.MemSize.Load()-uint64(F+hP+1)) >= 1<<48 {
		panic(oob{})
	}
	Nj = int32(*(*uint8)(unsafe.Add(a, uint64(F+hP))))
	if !guarded && uint64(u+hP)|(m.MemSize.Load()-uint64(u+hP+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(u+hP))) = uint8(Nj)
	fI = hJ << (uint(fH) % 64)
	if guarded && uint64(fI+517104) >= m.MaxMem || !guarded && uint64(fI+517104)|(m.MemSize.Load()-uint64(fI+517104+4)) >= 1<<48 {
		panic(oob{})
	}
	F4 = int64(*(*uint32)(unsafe.Add(a, uint64(fI+517104))))
	kK = F + F4
	if guarded && uint64(kK) >= m.MaxMem || !guarded && uint64(kK)|(m.MemSize.Load()-uint64(kK+4)) >= 1<<48 {
		panic(oob{})
	}
	Nk = *(*int32)(unsafe.Add(a, uint64(kK)))
	if !guarded && uint64(u+4)|(m.MemSize.Load()-uint64(u+4+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(u+4))) = Nk
	if !guarded && uint64(fI+517136)|(m.MemSize.Load()-uint64(fI+517136+4)) >= 1<<48 {
		panic(oob{})
	}
	F5 = int64(*(*int32)(unsafe.Add(a, uint64(fI+517136))))
	m3 = kK - F5
	goto hS
hT:
	if guarded {
		if uint64(ce) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(es) >= m.MaxMem {
			panic(oob{})
		}
	}
	kL = es
	kM = ce
h4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(kM)|(m.MemSize.Load()-uint64(kM+8)) >= 1<<48 {
		panic(oob{})
	}
	F7 = *(*int64)(unsafe.Add(a, uint64(kM)))
	if !guarded && uint64(kL)|(m.MemSize.Load()-uint64(kL+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(kL))) = F7
	v6 = 8
	v7 = kL + v6
	if uint64(v7) < uint64(v4) {
		kL = v7
		kM = kM + v6
		goto h4
	}
	bv = dn
	goto m
hv:
	if uint64(et-a7) < uint64(hS) {
		ac = d
		ad = a8
		ae = j
		goto a
	}
	m4 = wf - ab
	po = aq + m4
	if uint64(po+hR) <= uint64(aq) {
		goto h5
	}
	wg = 0
	wh = wg - m4
	if wh != wg {
		goto h6
	}
h7:
	G = ab
	hV = m4 + hR
	v = et - m4
	goto hw
h5:
	if hR == 0 {
		ah = do
		goto c
	}
	base.MemoryCopy64(m, et, po, hR)
	ah = do
	goto c
h6:
	base.MemoryCopy64(m, et, po, wh)
	goto h7
hx:
	if guarded && uint64(G) >= m.MaxMem || !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+8)) >= 1<<48 {
		panic(oob{})
	}
	Gm = *(*int64)(unsafe.Add(a, uint64(G)))
	if !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+16)) >= 1<<48 {
		panic(oob{})
	}
	Gn = *(*int64)(unsafe.Add(a, uint64(G)+8))
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(v)+8)) = Gn
	*(*int64)(unsafe.Add(a, uint64(v))) = Gm
	if hV < 17 {
		ah = do
		goto c
	}
	if guarded {
		if uint64(G+32)+uint64(_consts[10]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(v+16) >= m.MaxMem {
			panic(oob{})
		}
	}
	cj = v + 16
	ck = G + 32
h8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wi = 16
	hW = ck - wi
	if !guarded && uint64(hW)|(m.MemSize.Load()-uint64(hW+8)) >= 1<<48 {
		panic(oob{})
	}
	Go = *(*int64)(unsafe.Add(a, uint64(hW)))
	if !guarded && uint64(hW)|(m.MemSize.Load()-uint64(hW+16)) >= 1<<48 {
		panic(oob{})
	}
	Gp = *(*int64)(unsafe.Add(a, uint64(hW)+8))
	if !guarded && uint64(cj)|(m.MemSize.Load()-uint64(cj+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cj)+8)) = Gp
	*(*int64)(unsafe.Add(a, uint64(cj))) = Go
	if guarded && uint64(ck) >= m.MaxMem || !guarded && uint64(ck)|(m.MemSize.Load()-uint64(ck+8)) >= 1<<48 {
		panic(oob{})
	}
	Gq = *(*int64)(unsafe.Add(a, uint64(ck)))
	if !guarded && uint64(ck)|(m.MemSize.Load()-uint64(ck+16)) >= 1<<48 {
		panic(oob{})
	}
	Gr = *(*int64)(unsafe.Add(a, uint64(ck)+8))
	if !guarded && uint64(cj+24)|(m.MemSize.Load()-uint64(cj+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cj+24))) = Gr
	*(*int64)(unsafe.Add(a, uint64(cj+wi))) = Gq
	wj = 32
	wk = cj + wj
	if uint64(wk) < uint64(hV+v) {
		cj = wk
		ck = ck + wj
		goto h8
	}
	ah = do
	goto c
hy:
	if guarded && uint64(G) >= m.MaxMem || !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+1)) >= 1<<48 {
		panic(oob{})
	}
	Nl = int32(*(*uint8)(unsafe.Add(a, uint64(G))))
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(v))) = uint8(Nl)
	hX = 1
	if !guarded && uint64(G+hX)|(m.MemSize.Load()-uint64(G+hX+1)) >= 1<<48 {
		panic(oob{})
	}
	Nm = int32(*(*uint8)(unsafe.Add(a, uint64(G+hX))))
	if !guarded && uint64(v+hX)|(m.MemSize.Load()-uint64(v+hX+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(v+hX))) = uint8(Nm)
	fJ = 2
	if !guarded && uint64(G+fJ)|(m.MemSize.Load()-uint64(G+fJ+1)) >= 1<<48 {
		panic(oob{})
	}
	Nn = int32(*(*uint8)(unsafe.Add(a, uint64(G+fJ))))
	if !guarded && uint64(v+fJ)|(m.MemSize.Load()-uint64(v+fJ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(v+fJ))) = uint8(Nn)
	hY = 3
	if !guarded && uint64(G+hY)|(m.MemSize.Load()-uint64(G+hY+1)) >= 1<<48 {
		panic(oob{})
	}
	No = int32(*(*uint8)(unsafe.Add(a, uint64(G+hY))))
	if !guarded && uint64(v+hY)|(m.MemSize.Load()-uint64(v+hY+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(v+hY))) = uint8(No)
	fK = hS << (uint(fJ) % 64)
	if guarded && uint64(fK+517104) >= m.MaxMem || !guarded && uint64(fK+517104)|(m.MemSize.Load()-uint64(fK+517104+4)) >= 1<<48 {
		panic(oob{})
	}
	Gs = int64(*(*uint32)(unsafe.Add(a, uint64(fK+517104))))
	kO = G + Gs
	if guarded && uint64(kO) >= m.MaxMem || !guarded && uint64(kO)|(m.MemSize.Load()-uint64(kO+4)) >= 1<<48 {
		panic(oob{})
	}
	Np = *(*int32)(unsafe.Add(a, uint64(kO)))
	if !guarded && uint64(v+4)|(m.MemSize.Load()-uint64(v+4+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(v+4))) = Np
	if !guarded && uint64(fK+517136)|(m.MemSize.Load()-uint64(fK+517136+4)) >= 1<<48 {
		panic(oob{})
	}
	Gt = int64(*(*int32)(unsafe.Add(a, uint64(fK+517136))))
	m5 = kO - Gt
	goto hz
hA:
	if guarded {
		if uint64(cl) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(eu) >= m.MaxMem {
			panic(oob{})
		}
	}
	kP = eu
	kQ = cl
h9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(kQ)|(m.MemSize.Load()-uint64(kQ+8)) >= 1<<48 {
		panic(oob{})
	}
	Gv = *(*int64)(unsafe.Add(a, uint64(kQ)))
	if !guarded && uint64(kP)|(m.MemSize.Load()-uint64(kP+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(kP))) = Gv
	wn = 8
	wo = kP + wn
	if uint64(wo) < uint64(wl) {
		kP = wo
		kQ = kQ + wn
		goto h9
	}
	ah = do
	goto c
hj:
	if uint64(ev-a7) < uint64(h1) {
		ac = d
		ad = a8
		ae = j
		goto a
	}
	m6 = ww - ab
	pp = aq + m6
	if uint64(pp+h0) <= uint64(aq) {
		goto ia
	}
	wx = 0
	wy = wx - m6
	if wy != wx {
		goto ib
	}
ic:
	w = ev - m6
	H = ab
	h4 = m6 + h0
	goto hk
ia:
	if h0 == 0 {
		ah = dp
		goto c
	}
	base.MemoryCopy64(m, ev, pp, h0)
	ah = dp
	goto c
ib:
	base.MemoryCopy64(m, ev, pp, wy)
	goto ic
hl:
	if guarded && uint64(H) >= m.MaxMem || !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+8)) >= 1<<48 {
		panic(oob{})
	}
	GK = *(*int64)(unsafe.Add(a, uint64(H)))
	if !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+16)) >= 1<<48 {
		panic(oob{})
	}
	GL = *(*int64)(unsafe.Add(a, uint64(H)+8))
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(w)+8)) = GL
	*(*int64)(unsafe.Add(a, uint64(w))) = GK
	if h4 < 17 {
		ah = dp
		goto c
	}
	if guarded {
		if uint64(H+32)+uint64(_consts[10]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(w+16) >= m.MaxMem {
			panic(oob{})
		}
	}
	cq = w + 16
	cr = H + 32
id:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wz = 16
	h5 = cr - wz
	if !guarded && uint64(h5)|(m.MemSize.Load()-uint64(h5+8)) >= 1<<48 {
		panic(oob{})
	}
	GM = *(*int64)(unsafe.Add(a, uint64(h5)))
	if !guarded && uint64(h5)|(m.MemSize.Load()-uint64(h5+16)) >= 1<<48 {
		panic(oob{})
	}
	GN = *(*int64)(unsafe.Add(a, uint64(h5)+8))
	if !guarded && uint64(cq)|(m.MemSize.Load()-uint64(cq+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cq)+8)) = GN
	*(*int64)(unsafe.Add(a, uint64(cq))) = GM
	if guarded && uint64(cr) >= m.MaxMem || !guarded && uint64(cr)|(m.MemSize.Load()-uint64(cr+8)) >= 1<<48 {
		panic(oob{})
	}
	GO = *(*int64)(unsafe.Add(a, uint64(cr)))
	if !guarded && uint64(cr)|(m.MemSize.Load()-uint64(cr+16)) >= 1<<48 {
		panic(oob{})
	}
	GP = *(*int64)(unsafe.Add(a, uint64(cr)+8))
	if !guarded && uint64(cq+24)|(m.MemSize.Load()-uint64(cq+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cq+24))) = GP
	*(*int64)(unsafe.Add(a, uint64(cq+wz))) = GO
	wA = 32
	wB = cq + wA
	if uint64(wB) < uint64(w+h4) {
		cq = wB
		cr = cr + wA
		goto id
	}
	ah = dp
	goto c
hm:
	if guarded && uint64(H) >= m.MaxMem || !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+1)) >= 1<<48 {
		panic(oob{})
	}
	Nq = int32(*(*uint8)(unsafe.Add(a, uint64(H))))
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(w))) = uint8(Nq)
	h6 = 1
	if !guarded && uint64(H+h6)|(m.MemSize.Load()-uint64(H+h6+1)) >= 1<<48 {
		panic(oob{})
	}
	Nr = int32(*(*uint8)(unsafe.Add(a, uint64(H+h6))))
	if !guarded && uint64(w+h6)|(m.MemSize.Load()-uint64(w+h6+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(w+h6))) = uint8(Nr)
	fL = 2
	if !guarded && uint64(H+fL)|(m.MemSize.Load()-uint64(H+fL+1)) >= 1<<48 {
		panic(oob{})
	}
	Ns = int32(*(*uint8)(unsafe.Add(a, uint64(H+fL))))
	if !guarded && uint64(w+fL)|(m.MemSize.Load()-uint64(w+fL+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(w+fL))) = uint8(Ns)
	h7 = 3
	if !guarded && uint64(H+h7)|(m.MemSize.Load()-uint64(H+h7+1)) >= 1<<48 {
		panic(oob{})
	}
	Nt = int32(*(*uint8)(unsafe.Add(a, uint64(H+h7))))
	if !guarded && uint64(w+h7)|(m.MemSize.Load()-uint64(w+h7+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(w+h7))) = uint8(Nt)
	fM = h1 << (uint(fL) % 64)
	if guarded && uint64(fM+517104) >= m.MaxMem || !guarded && uint64(fM+517104)|(m.MemSize.Load()-uint64(fM+517104+4)) >= 1<<48 {
		panic(oob{})
	}
	GQ = int64(*(*uint32)(unsafe.Add(a, uint64(fM+517104))))
	kT = H + GQ
	if guarded && uint64(kT) >= m.MaxMem || !guarded && uint64(kT)|(m.MemSize.Load()-uint64(kT+4)) >= 1<<48 {
		panic(oob{})
	}
	Nu = *(*int32)(unsafe.Add(a, uint64(kT)))
	if !guarded && uint64(w+4)|(m.MemSize.Load()-uint64(w+4+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(w+4))) = Nu
	if !guarded && uint64(fM+517136)|(m.MemSize.Load()-uint64(fM+517136+4)) >= 1<<48 {
		panic(oob{})
	}
	GR = int64(*(*int32)(unsafe.Add(a, uint64(fM+517136))))
	m7 = kT - GR
	goto hn
ho:
	if guarded {
		if uint64(cs) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(ew) >= m.MaxMem {
			panic(oob{})
		}
	}
	kU = ew
	kV = cs
ie:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(kV)|(m.MemSize.Load()-uint64(kV+8)) >= 1<<48 {
		panic(oob{})
	}
	GT = *(*int64)(unsafe.Add(a, uint64(kV)))
	if !guarded && uint64(kU)|(m.MemSize.Load()-uint64(kU+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(kU))) = GT
	wE = 8
	wF = kU + wE
	if uint64(wF) < uint64(wC) {
		kU = wF
		kV = kV + wE
		goto ie
	}
	ah = dp
	goto c
hq:
	ac = d
	ad = ah
	ae = j
	goto a
hs:
	ac = d
	ad = bv
	ae = j
	goto a
f7:
	nb = ps - m8
	if uint64(aY-h9) < uint64(nb) {
		goto ig
	}
	if h9 == 0 {
		goto ih
	}
	if nb != 0 {
		goto ii
	}
ij:
	wL = h9 + nb
ik:
	kW = wL
	pt = l0 + 30364
	wM = l0 + 95900
	goto f8
ig:
	ac = m9
	ad = -70
	ae = na
	goto a
ih:
	wL = 0
	goto ik
ii:
	base.MemoryCopy64(m, h9, m8, nb)
	goto ij
f9:
	ac = m9
	ad = -70
	ae = na
	goto a
ga:
	wN = 0
	goto gd
gb:
	base.MemoryCopy64(m, kW, pt, nc)
	goto gc
bQ:
	He = m.G0
	c = He - 224
	m.G0 = c
	wO = *(*int64)(unsafe.Add(a, uint64(l0+30112)))
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+200)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+192)) = wO
	wP = 0
	if wP < l2 {
		goto il
	}
	wQ = wP
im:
	ex = l1 + wQ
	nd = *(*int64)(unsafe.Add(a, uint64(l0+30352)))
	if at != 0 {
		goto in
	}
	nq = wO
	i1 = l1
	pX = nd
io:
	N7 = *(*int32)(unsafe.Add(a, uint64(l0+30360)))
	if N7 == 2 {
		goto ip
	}
	pY = nq
	lv = i1
	yT = pX
iq:
	ns = yT - pY
	if uint64(ex-lv) < uint64(ns) {
		goto ir
	}
	if lv == 0 {
		goto is
	}
	if ns != 0 {
		goto it
	}
iu:
	yU = lv + ns
iv:
	as = yU - l1
d:
	m.G0 = c + 224
	eQ = as
	eR = j
	goto s
il:
	wQ = l2
	goto im
in:
	dq = *(*int64)(unsafe.Add(a, uint64(l0+29912)))
	ia = *(*int64)(unsafe.Add(a, uint64(l0+29904)))
	if guarded && uint64(l0+29896) >= m.MaxMem || !guarded && uint64(l0+29896)|(m.MemSize.Load()-uint64(l0+29896+8)) >= 1<<48 {
		panic(oob{})
	}
	bg = *(*int64)(unsafe.Add(a, uint64(l0+29896)))
	base.MemoryFill64(m, c+80, int32(0), int64(88))
	*(*int32)(unsafe.Add(a, uint64(l0+30004))) = 1
	if guarded && uint64(l0+26684) >= m.MaxMem || !guarded && uint64(l0+26684)|(m.MemSize.Load()-uint64(l0+26684+4)) >= 1<<48 {
		panic(oob{})
	}
	wR = int64(*(*uint32)(unsafe.Add(a, uint64(l0+26684))))
	*(*int64)(unsafe.Add(a, uint64(c)+168)) = wR
	wS = int64(*(*uint32)(unsafe.Add(a, uint64(l0+26688))))
	*(*int64)(unsafe.Add(a, uint64(c)+176)) = wS
	wT = int64(*(*uint32)(unsafe.Add(a, uint64(l0+26692))))
	*(*int64)(unsafe.Add(a, uint64(c)+184)) = wT
	if B == 0 {
		goto iw
	}
	*(*int64)(unsafe.Add(a, uint64(c)+104)) = e
	wU = 8
	ne = e + wU
	*(*int64)(unsafe.Add(a, uint64(c)+112)) = ne
	if uint64(wU) <= uint64(B) {
		goto ix
	}
	*(*int64)(unsafe.Add(a, uint64(c)+96)) = e
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+1)) >= 1<<48 {
		panic(oob{})
	}
	ey = int64(*(*uint8)(unsafe.Add(a, uint64(e))))
	*(*int64)(unsafe.Add(a, uint64(c)+80)) = ey
	wW = B - 2
	if uint64(wW) <= 5 {
		goto iy
	}
	w3 = ey
iz:
	if guarded && uint64(B+e-1) >= m.MaxMem || !guarded && uint64(B+e-1)|(m.MemSize.Load()-uint64(B+e-1+1)) >= 1<<48 {
		panic(oob{})
	}
	BI = int32(*(*uint8)(unsafe.Add(a, uint64(B+e-1))))
	if BI != 0 {
		goto iA
	}
	as = -20
	goto d
iw:
	as = -20
	goto d
aY:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	kX = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(kX+4) >= m.MaxMem || !guarded && uint64(kX+4)|(m.MemSize.Load()-uint64(kX+4+4)) >= 1<<48 {
		panic(oob{})
	}
	mc = *(*int32)(unsafe.Add(a, uint64(kX+4)))
	dL = mc + BL
	*(*int32)(unsafe.Add(a, uint64(c)+88)) = dL
	if guarded && uint64(base.I64_extend_i32_u(mc)<<2+516960) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(mc)<<2+516960)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(mc)<<2+516960+4)) >= 1<<48 {
		panic(oob{})
	}
	Hl = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(mc)<<2+516960))))
	*(*int64)(unsafe.Add(a, uint64(c)+120)) = Hl & int64(uint64(nf)>>(uint(base.I64_extend_i32_u(0-dL))%64))
	if 65 <= uint32(dL) {
		goto iB
	}
	if uint64(ne) <= uint64(fN) {
		goto iC
	}
	if fN == e {
		goto iD
	}
	BN = int32(uint32(dL) >> 3)
	if uint64(fN-base.I64_extend_i32_u(BN)) < uint64(e) {
		goto iE
	}
	qR = BN
iF:
	BO = dL - qR<<3
	*(*int32)(unsafe.Add(a, uint64(c)+88)) = BO
	id = fN - base.I64_extend_i32_u(qR)
	*(*int64)(unsafe.Add(a, uint64(c)+96)) = id
	if guarded && uint64(id) >= m.MaxMem || !guarded && uint64(id)|(m.MemSize.Load()-uint64(id+8)) >= 1<<48 {
		panic(oob{})
	}
	w6 = *(*int64)(unsafe.Add(a, uint64(id)))
	*(*int64)(unsafe.Add(a, uint64(c)+80)) = w6
	cv = id
	nV = BO
	ie = w6
P:
	*(*int64)(unsafe.Add(a, uint64(c)+128)) = kX + 8
	kY = *(*int64)(unsafe.Add(a, uint64(l0+16)))
	if guarded && uint64(kY+4) >= m.MaxMem || !guarded && uint64(kY+4)|(m.MemSize.Load()-uint64(kY+4+4)) >= 1<<48 {
		panic(oob{})
	}
	md = *(*int32)(unsafe.Add(a, uint64(kY+4)))
	dM = md + nV
	*(*int32)(unsafe.Add(a, uint64(c)+88)) = dM
	if guarded && uint64(base.I64_extend_i32_u(md)<<2+516960) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(md)<<2+516960)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(md)<<2+516960+4)) >= 1<<48 {
		panic(oob{})
	}
	Hm = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(md)<<2+516960))))
	*(*int64)(unsafe.Add(a, uint64(c)+136)) = Hm & int64(uint64(ie)>>(uint(base.I64_extend_i32_u(0-dM))%64))
	if 65 <= uint32(dM) {
		goto iG
	}
	if uint64(ne) <= uint64(cv) {
		goto iH
	}
	if cv == e {
		dr = cv
		nW = dM
		ng = ie
		goto Q
	}
	BQ = int32(uint32(dM) >> 3)
	if uint64(cv-base.I64_extend_i32_u(BQ)) < uint64(e) {
		goto iI
	}
	qS = BQ
iJ:
	BR = dM - qS<<3
	*(*int32)(unsafe.Add(a, uint64(c)+88)) = BR
	ih = cv - base.I64_extend_i32_u(qS)
	*(*int64)(unsafe.Add(a, uint64(c)+96)) = ih
	if guarded && uint64(ih) >= m.MaxMem || !guarded && uint64(ih)|(m.MemSize.Load()-uint64(ih+8)) >= 1<<48 {
		panic(oob{})
	}
	w9 = *(*int64)(unsafe.Add(a, uint64(ih)))
	*(*int64)(unsafe.Add(a, uint64(c)+80)) = w9
	dr = ih
	nW = BR
	ng = w9
Q:
	xa = 8
	*(*int64)(unsafe.Add(a, uint64(c)+144)) = kY + xa
	kZ = *(*int64)(unsafe.Add(a, uint64(l0+xa)))
	if guarded && uint64(kZ+4) >= m.MaxMem || !guarded && uint64(kZ+4)|(m.MemSize.Load()-uint64(kZ+4+4)) >= 1<<48 {
		panic(oob{})
	}
	me = *(*int32)(unsafe.Add(a, uint64(kZ+4)))
	f8 = me + nW
	*(*int32)(unsafe.Add(a, uint64(c)+88)) = f8
	if guarded && uint64(base.I64_extend_i32_u(me)<<2+516960) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(me)<<2+516960)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(me)<<2+516960+4)) >= 1<<48 {
		panic(oob{})
	}
	Hn = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(me)<<2+516960))))
	*(*int64)(unsafe.Add(a, uint64(c)+152)) = Hn & int64(uint64(ng)>>(uint(base.I64_extend_i32_u(0-f8))%64))
	if 65 <= uint32(f8) {
		goto iK
	}
	if uint64(ne) <= uint64(dr) {
		goto iL
	}
	if dr == e {
		goto R
	}
	BS = int32(uint32(f8) >> 3)
	if uint64(dr-base.I64_extend_i32_u(BS)) < uint64(e) {
		goto iM
	}
	qT = BS
iN:
	*(*int32)(unsafe.Add(a, uint64(c)+88)) = f8 - qT<<3
	k1 = dr - base.I64_extend_i32_u(qT)
	*(*int64)(unsafe.Add(a, uint64(c)+96)) = k1
	if guarded && uint64(k1) >= m.MaxMem || !guarded && uint64(k1)|(m.MemSize.Load()-uint64(k1+8)) >= 1<<48 {
		panic(oob{})
	}
	Hp = *(*int64)(unsafe.Add(a, uint64(k1)))
	*(*int64)(unsafe.Add(a, uint64(c)+80)) = Hp
R:
	ez = c + 168
	*(*int64)(unsafe.Add(a, uint64(c)+160)) = kZ + 8
	xb = l0 + 30352
	n = l1
	k2 = wR
	ii = wS
	pv = wT
	mf = at
iO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hq = *(*int64)(unsafe.Add(a, uint64(c)+160))
	Hr = *(*int64)(unsafe.Add(a, uint64(c)+152))
	eA = 3
	bh = Hq + Hr<<(uint(eA)%64)
	ds = 2
	if guarded && uint64(bh+ds) >= m.MaxMem || !guarded && uint64(bh+ds)|(m.MemSize.Load()-uint64(bh+ds+1)) >= 1<<48 {
		panic(oob{})
	}
	nX = int32(*(*uint8)(unsafe.Add(a, uint64(bh+ds))))
	Hs = *(*int64)(unsafe.Add(a, uint64(c)+128))
	Ht = *(*int64)(unsafe.Add(a, uint64(c)+120))
	aQ = Hs + Ht<<(uint(eA)%64)
	if guarded && uint64(aQ+ds) >= m.MaxMem || !guarded && uint64(aQ+ds)|(m.MemSize.Load()-uint64(aQ+ds+1)) >= 1<<48 {
		panic(oob{})
	}
	nY = int32(*(*uint8)(unsafe.Add(a, uint64(aQ+ds))))
	Hu = *(*int64)(unsafe.Add(a, uint64(c)+144))
	Hv = *(*int64)(unsafe.Add(a, uint64(c)+136))
	dt = Hu + Hv<<(uint(eA)%64)
	if guarded && uint64(dt) >= m.MaxMem || !guarded && uint64(dt)|(m.MemSize.Load()-uint64(dt+2)) >= 1<<48 {
		panic(oob{})
	}
	Hw = int64(*(*uint16)(unsafe.Add(a, uint64(dt))))
	if guarded && uint64(bh) >= m.MaxMem || !guarded && uint64(bh)|(m.MemSize.Load()-uint64(bh+2)) >= 1<<48 {
		panic(oob{})
	}
	Hx = int64(*(*uint16)(unsafe.Add(a, uint64(bh))))
	if guarded && uint64(aQ) >= m.MaxMem || !guarded && uint64(aQ)|(m.MemSize.Load()-uint64(aQ+2)) >= 1<<48 {
		panic(oob{})
	}
	Hy = int64(*(*uint16)(unsafe.Add(a, uint64(aQ))))
	du = 4
	if !guarded && uint64(dt+du)|(m.MemSize.Load()-uint64(dt+du+4)) >= 1<<48 {
		panic(oob{})
	}
	BT = *(*int32)(unsafe.Add(a, uint64(dt+du)))
	if !guarded && uint64(bh+du)|(m.MemSize.Load()-uint64(bh+du+4)) >= 1<<48 {
		panic(oob{})
	}
	xc = int64(*(*uint32)(unsafe.Add(a, uint64(bh+du))))
	mg = int32(*(*uint8)(unsafe.Add(a, uint64(dt+eA))))
	mh = int32(*(*uint8)(unsafe.Add(a, uint64(bh+eA))))
	if !guarded && uint64(aQ+eA)|(m.MemSize.Load()-uint64(aQ+eA+1)) >= 1<<48 {
		panic(oob{})
	}
	mi = int32(*(*uint8)(unsafe.Add(a, uint64(aQ+eA))))
	if !guarded && uint64(aQ+du)|(m.MemSize.Load()-uint64(aQ+du+4)) >= 1<<48 {
		panic(oob{})
	}
	nZ = *(*int32)(unsafe.Add(a, uint64(aQ+du)))
	mj = int32(*(*uint8)(unsafe.Add(a, uint64(dt+ds))))
	if 2 <= uint32(mj) {
		goto iP
	}
	if mj == 0 {
		goto iQ
	}
	BV = *(*int32)(unsafe.Add(a, uint64(c)+88))
	*(*int32)(unsafe.Add(a, uint64(c)+88)) = BV + 1
	HA = *(*int64)(unsafe.Add(a, uint64(c)+80))
	ij = base.I64_extend_i32_u(BT+base.B2i32(nZ == 0)) + int64(uint64(HA<<(uint(base.I64_extend_i32_u(BV))%64))>>63)
	if ij == 3 {
		goto iR
	}
	if guarded && uint64(ez+ij<<3) >= m.MaxMem || !guarded && uint64(ez+ij<<3)|(m.MemSize.Load()-uint64(ez+ij<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	xh = *(*int64)(unsafe.Add(a, uint64(ez+ij<<3)))
	if xh == 0 {
		goto iS
	}
	pw = xh
iT:
	if ij == 1 {
		xk = pw
		xl = pv
		goto iU
	}
	xi = pw
iV:
	*(*int64)(unsafe.Add(a, uint64(c)+184)) = ii
	xj = xi
iW:
	xk = xj
	xl = ii
iU:
	ai = xk
	k3 = xl
	ik = k2
iX:
	*(*int64)(unsafe.Add(a, uint64(c)+168)) = ai
	*(*int64)(unsafe.Add(a, uint64(c)+176)) = ik
	if nX != 0 {
		goto iY
	}
	aJ = xc
iZ:
	if uint32((mj+(nX+nY))&255) < 31 {
		goto D
	}
	mk = *(*int32)(unsafe.Add(a, uint64(c)+88))
	if 65 <= uint32(mk) {
		goto i0
	}
	il = *(*int64)(unsafe.Add(a, uint64(c)+96))
	HC = *(*int64)(unsafe.Add(a, uint64(c)+112))
	if uint64(HC) <= uint64(il) {
		goto i1
	}
	px = *(*int64)(unsafe.Add(a, uint64(c)+104))
	if il == px {
		goto D
	}
	BX = int32(uint32(mk) >> 3)
	if uint64(il-base.I64_extend_i32_u(BX)) < uint64(px) {
		goto i2
	}
	qU = BX
i3:
	*(*int32)(unsafe.Add(a, uint64(c)+88)) = mk - qU<<3
	k5 = il - base.I64_extend_i32_u(qU)
	*(*int64)(unsafe.Add(a, uint64(c)+96)) = k5
	if guarded && uint64(k5) >= m.MaxMem || !guarded && uint64(k5)|(m.MemSize.Load()-uint64(k5+8)) >= 1<<48 {
		panic(oob{})
	}
	HE = *(*int64)(unsafe.Add(a, uint64(k5)))
	*(*int64)(unsafe.Add(a, uint64(c)+80)) = HE
D:
	xm = base.I64_extend_i32_u(nZ)
	if nY != 0 {
		goto i4
	}
	cw = xm
i5:
	if mf != 1 {
		goto i6
	}
	pB = *(*int64)(unsafe.Add(a, uint64(c)+192))
	xp = pB + cw
	xq = *(*int64)(unsafe.Add(a, uint64(xb)))
	if uint64(xq) < uint64(xp) {
		af = pB
		lc = xq
		goto aZ
	}
	nh = xp
	aA = pB
i7:
	xr = nh - 32
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+208)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+200)) = cw
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+216)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+208)) = aJ
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+224)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+216)) = ai
	if uint64(nd) < uint64(nh) {
		goto a0
	}
	dv = cw + aJ
	if uint64(xr) < uint64(n+dv) {
		goto a0
	}
	eB = n + cw
	if guarded && uint64(aA) >= m.MaxMem || !guarded && uint64(aA)|(m.MemSize.Load()-uint64(aA+8)) >= 1<<48 {
		panic(oob{})
	}
	HM = *(*int64)(unsafe.Add(a, uint64(aA)))
	if !guarded && uint64(aA)|(m.MemSize.Load()-uint64(aA+16)) >= 1<<48 {
		panic(oob{})
	}
	HN = *(*int64)(unsafe.Add(a, uint64(aA)+8))
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(n)+8)) = HN
	*(*int64)(unsafe.Add(a, uint64(n))) = HM
	if uint64(cw) <= 16 {
		goto a1
	}
	k8 = 16
	if !guarded && uint64(aA+k8)|(m.MemSize.Load()-uint64(aA+k8+8)) >= 1<<48 {
		panic(oob{})
	}
	HO = *(*int64)(unsafe.Add(a, uint64(aA+k8)))
	in = 24
	if !guarded && uint64(aA+in)|(m.MemSize.Load()-uint64(aA+in+8)) >= 1<<48 {
		panic(oob{})
	}
	HP = *(*int64)(unsafe.Add(a, uint64(aA+in)))
	if !guarded && uint64(n+in)|(m.MemSize.Load()-uint64(n+in+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(n+in))) = HP
	*(*int64)(unsafe.Add(a, uint64(n+k8))) = HO
	if cw-k8 < 17 {
		goto a1
	}
	if guarded {
		if uint64(aA+48)+uint64(_consts[10]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(n+32) >= m.MaxMem {
			panic(oob{})
		}
	}
	cx = aA + 48
	cy = n + 32
i8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xs = 16
	io = cx - xs
	if !guarded && uint64(io)|(m.MemSize.Load()-uint64(io+8)) >= 1<<48 {
		panic(oob{})
	}
	HQ = *(*int64)(unsafe.Add(a, uint64(io)))
	if !guarded && uint64(io)|(m.MemSize.Load()-uint64(io+16)) >= 1<<48 {
		panic(oob{})
	}
	HR = *(*int64)(unsafe.Add(a, uint64(io)+8))
	if !guarded && uint64(cy)|(m.MemSize.Load()-uint64(cy+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cy)+8)) = HR
	*(*int64)(unsafe.Add(a, uint64(cy))) = HQ
	if guarded && uint64(cx) >= m.MaxMem || !guarded && uint64(cx)|(m.MemSize.Load()-uint64(cx+8)) >= 1<<48 {
		panic(oob{})
	}
	HS = *(*int64)(unsafe.Add(a, uint64(cx)))
	if !guarded && uint64(cx)|(m.MemSize.Load()-uint64(cx+16)) >= 1<<48 {
		panic(oob{})
	}
	HT = *(*int64)(unsafe.Add(a, uint64(cx)+8))
	if !guarded && uint64(cy+24)|(m.MemSize.Load()-uint64(cy+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cy+24))) = HT
	*(*int64)(unsafe.Add(a, uint64(cy+xs))) = HS
	xt = 32
	xu = cy + xt
	if uint64(xu) < uint64(eB) {
		cx = cx + xt
		cy = xu
		goto i8
	}
a1:
	xv = eB - ai
	*(*int64)(unsafe.Add(a, uint64(c)+192)) = nh
	if uint64(eB-bg) < uint64(ai) {
		goto i9
	}
	x = eB
	I = xv
	ip = aJ
ja:
	if 16 <= uint64(ai) {
		goto jb
	}
	if uint64(ai) <= 7 {
		goto jc
	}
	if guarded && uint64(I) >= m.MaxMem || !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+8)) >= 1<<48 {
		panic(oob{})
	}
	H2 = *(*int64)(unsafe.Add(a, uint64(I)))
	if guarded && uint64(x) >= m.MaxMem || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(x))) = H2
	nj = I
jd:
	if uint64(ip) < 9 {
		bz = dv
		goto p
	}
	xC = x + ip
	xD = 8
	eC = x + xD
	cB = nj + xD
	if eC-cB <= 15 {
		goto je
	}
	if guarded && uint64(cB) >= m.MaxMem || !guarded && uint64(cB)|(m.MemSize.Load()-uint64(cB+8)) >= 1<<48 {
		panic(oob{})
	}
	H4 = *(*int64)(unsafe.Add(a, uint64(cB)))
	if !guarded && uint64(cB)|(m.MemSize.Load()-uint64(cB+16)) >= 1<<48 {
		panic(oob{})
	}
	H5 = *(*int64)(unsafe.Add(a, uint64(cB)+8))
	if guarded && uint64(eC) >= m.MaxMem || !guarded && uint64(eC)|(m.MemSize.Load()-uint64(eC+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(eC)+8)) = H5
	*(*int64)(unsafe.Add(a, uint64(eC))) = H4
	if ip-8 < 17 {
		bz = dv
		goto p
	}
	if guarded {
		if uint64(nj+40)+uint64(_consts[10]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(x+24) >= m.MaxMem {
			panic(oob{})
		}
	}
	cC = x + 24
	cD = nj + 40
jf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xG = 16
	it = cD - xG
	if !guarded && uint64(it)|(m.MemSize.Load()-uint64(it+8)) >= 1<<48 {
		panic(oob{})
	}
	H6 = *(*int64)(unsafe.Add(a, uint64(it)))
	if !guarded && uint64(it)|(m.MemSize.Load()-uint64(it+16)) >= 1<<48 {
		panic(oob{})
	}
	H7 = *(*int64)(unsafe.Add(a, uint64(it)+8))
	if !guarded && uint64(cC)|(m.MemSize.Load()-uint64(cC+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cC)+8)) = H7
	*(*int64)(unsafe.Add(a, uint64(cC))) = H6
	if guarded && uint64(cD) >= m.MaxMem || !guarded && uint64(cD)|(m.MemSize.Load()-uint64(cD+8)) >= 1<<48 {
		panic(oob{})
	}
	H8 = *(*int64)(unsafe.Add(a, uint64(cD)))
	if !guarded && uint64(cD)|(m.MemSize.Load()-uint64(cD+16)) >= 1<<48 {
		panic(oob{})
	}
	H9 = *(*int64)(unsafe.Add(a, uint64(cD)+8))
	if !guarded && uint64(cC+24)|(m.MemSize.Load()-uint64(cC+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cC+24))) = H9
	*(*int64)(unsafe.Add(a, uint64(cC+xG))) = H8
	xH = 32
	xI = cC + xH
	if uint64(xI) < uint64(xC) {
		cC = xI
		cD = cD + xH
		goto jf
	}
	bz = dv
p:
	if 18446744073709551496 < uint64(bz) {
		as = bz
		goto d
	}
	yR = n + bz
	Cd = mf - 1
	if Cd != 0 {
		n = yR
		k2 = ai
		ii = ik
		pv = k3
		mf = Cd
		goto iO
	}
	pS = yR
	pT = ai
	pU = nd
	pV = ik
	pW = k3
a2:
	JA = *(*int64)(unsafe.Add(a, uint64(c)+96))
	JB = *(*int64)(unsafe.Add(a, uint64(c)+104))
	if JA != JB {
		goto jg
	}
	N6 = *(*int32)(unsafe.Add(a, uint64(c)+88))
	if N6 != 64 {
		as = -20
		goto d
	}
	*(*uint32)(unsafe.Add(a, uint64(l0+26692))) = uint32(pW)
	*(*uint32)(unsafe.Add(a, uint64(l0+26688))) = uint32(pV)
	*(*uint32)(unsafe.Add(a, uint64(l0+26684))) = uint32(pT)
	JC = *(*int64)(unsafe.Add(a, uint64(c)+192))
	nq = JC
	i1 = pS
	pX = pU
	goto io
iA:
	BK = base.I32_clz(BI) - base.I32_wrap_i64(B)<<3 + 41
	*(*int32)(unsafe.Add(a, uint64(c)+88)) = BK
	fN = e
	BL = BK
	nf = w3
	goto aY
jh:
	BJ = 8 - (base.I32_clz(base.I32_wrap_i64(wV)) ^ 31)
	*(*int32)(unsafe.Add(a, uint64(c)+88)) = BJ
	if uint64(B) <= 18446744073709551496 {
		fN = ib
		BL = BJ
		nf = pu
		goto aY
	}
	as = -20
	goto d
ix:
	ib = B + e - 8
	*(*int64)(unsafe.Add(a, uint64(c)+96)) = ib
	if guarded && uint64(ib) >= m.MaxMem || !guarded && uint64(ib)|(m.MemSize.Load()-uint64(ib+8)) >= 1<<48 {
		panic(oob{})
	}
	pu = *(*int64)(unsafe.Add(a, uint64(ib)))
	*(*int64)(unsafe.Add(a, uint64(c)+80)) = pu
	wV = int64(uint64(pu) >> 56)
	if wV != 0 {
		goto jh
	}
	as = -20
	goto d
iy:
	switch base.I32_wrap_i64(wW) - 1 {
	case 0:
		w0 = ey
		goto a3
	case 1:
		wZ = ey
		goto a4
	case 2:
		wY = ey
		goto a5
	case 3:
		wX = ey
		goto a6
	case 4:
		goto ji
	default:
		w1 = ey
	}
jj:
	if !guarded && uint64(e+1)|(m.MemSize.Load()-uint64(e+1+1)) >= 1<<48 {
		panic(oob{})
	}
	Hk = int64(*(*uint8)(unsafe.Add(a, uint64(e+1))))
	w2 = Hk<<8 + w1
	*(*int64)(unsafe.Add(a, uint64(c)+80)) = w2
	w3 = w2
	goto iz
a3:
	if !guarded && uint64(e+2)|(m.MemSize.Load()-uint64(e+2+1)) >= 1<<48 {
		panic(oob{})
	}
	Hj = int64(*(*uint8)(unsafe.Add(a, uint64(e+2))))
	w1 = Hj<<16 + w0
	goto jj
a4:
	if !guarded && uint64(e+3)|(m.MemSize.Load()-uint64(e+3+1)) >= 1<<48 {
		panic(oob{})
	}
	Hi = int64(*(*uint8)(unsafe.Add(a, uint64(e+3))))
	w0 = Hi<<24 + wZ
	goto a3
a5:
	if !guarded && uint64(e+4)|(m.MemSize.Load()-uint64(e+4+1)) >= 1<<48 {
		panic(oob{})
	}
	Hh = int64(*(*uint8)(unsafe.Add(a, uint64(e+4))))
	wZ = Hh<<32 + wY
	goto a4
a6:
	if !guarded && uint64(e+5)|(m.MemSize.Load()-uint64(e+5+1)) >= 1<<48 {
		panic(oob{})
	}
	Hg = int64(*(*uint8)(unsafe.Add(a, uint64(e+5))))
	wY = Hg<<40 + wX
	goto a5
ji:
	if !guarded && uint64(e+6)|(m.MemSize.Load()-uint64(e+6+1)) >= 1<<48 {
		panic(oob{})
	}
	Hf = int64(*(*uint8)(unsafe.Add(a, uint64(e+6))))
	wX = Hf<<48 | ey
	goto a6
iB:
	w4 = 517088
	*(*int64)(unsafe.Add(a, uint64(c)+96)) = w4
	cv = w4
	nV = dL
	ie = nf
	goto P
iC:
	BM = dL & 7
	*(*int32)(unsafe.Add(a, uint64(c)+88)) = BM
	ic = fN - base.I64_extend_i32_u(int32(uint32(dL)>>3))
	*(*int64)(unsafe.Add(a, uint64(c)+96)) = ic
	if guarded && uint64(ic) >= m.MaxMem || !guarded && uint64(ic)|(m.MemSize.Load()-uint64(ic+8)) >= 1<<48 {
		panic(oob{})
	}
	w5 = *(*int64)(unsafe.Add(a, uint64(ic)))
	*(*int64)(unsafe.Add(a, uint64(c)+80)) = w5
	cv = ic
	nV = BM
	ie = w5
	goto P
iD:
	cv = e
	nV = dL
	ie = nf
	goto P
iE:
	qR = base.I32_wrap_i64(fN - e)
	goto iF
iG:
	w7 = 517088
	*(*int64)(unsafe.Add(a, uint64(c)+96)) = w7
	dr = w7
	nW = dM
	ng = ie
	goto Q
iH:
	BP = dM & 7
	*(*int32)(unsafe.Add(a, uint64(c)+88)) = BP
	ig = cv - base.I64_extend_i32_u(int32(uint32(dM)>>3))
	*(*int64)(unsafe.Add(a, uint64(c)+96)) = ig
	if guarded && uint64(ig) >= m.MaxMem || !guarded && uint64(ig)|(m.MemSize.Load()-uint64(ig+8)) >= 1<<48 {
		panic(oob{})
	}
	w8 = *(*int64)(unsafe.Add(a, uint64(ig)))
	*(*int64)(unsafe.Add(a, uint64(c)+80)) = w8
	dr = ig
	nW = BP
	ng = w8
	goto Q
iI:
	qS = base.I32_wrap_i64(cv - e)
	goto iJ
iK:
	*(*int64)(unsafe.Add(a, uint64(c)+96)) = 517088
	goto R
iL:
	*(*int32)(unsafe.Add(a, uint64(c)+88)) = f8 & 7
	k0 = dr - base.I64_extend_i32_u(int32(uint32(f8)>>3))
	*(*int64)(unsafe.Add(a, uint64(c)+96)) = k0
	if guarded && uint64(k0) >= m.MaxMem || !guarded && uint64(k0)|(m.MemSize.Load()-uint64(k0+8)) >= 1<<48 {
		panic(oob{})
	}
	Ho = *(*int64)(unsafe.Add(a, uint64(k0)))
	*(*int64)(unsafe.Add(a, uint64(c)+80)) = Ho
	goto R
iM:
	qT = base.I32_wrap_i64(dr - e)
	goto iN
iP:
	*(*int64)(unsafe.Add(a, uint64(c)+184)) = ii
	BU = *(*int32)(unsafe.Add(a, uint64(c)+88))
	*(*int32)(unsafe.Add(a, uint64(c)+88)) = BU + mj
	Hz = *(*int64)(unsafe.Add(a, uint64(c)+80))
	xj = base.I64_extend_i32_u(BT) + int64(uint64(Hz<<(uint(base.I64_extend_i32_u(BU))%64))>>(uint(base.I64_extend_i32_u(0-mj))%64))
	goto iW
iQ:
	if nZ != 0 {
		goto jk
	}
	xd = ii
jl:
	if nZ != 0 {
		goto jm
	}
	xe = k2
jn:
	ai = xd
	k3 = pv
	ik = xe
	goto iX
jk:
	xd = k2
	goto jl
jm:
	xe = ii
	goto jn
iR:
	xf = k2 - 1
	if xf == 0 {
		goto jo
	}
	xg = xf
jp:
	xi = xg
	goto iV
jo:
	xg = -1
	goto jp
iS:
	pw = -1
	goto iT
iY:
	BW = *(*int32)(unsafe.Add(a, uint64(c)+88))
	*(*int32)(unsafe.Add(a, uint64(c)+88)) = BW + nX
	HB = *(*int64)(unsafe.Add(a, uint64(c)+80))
	aJ = int64(uint64(HB<<(uint(base.I64_extend_i32_u(BW))%64))>>(uint(base.I64_extend_i32_u(0-nX))%64)) + xc
	goto iZ
i0:
	*(*int64)(unsafe.Add(a, uint64(c)+96)) = 517088
	goto D
i1:
	*(*int32)(unsafe.Add(a, uint64(c)+88)) = mk & 7
	k4 = il - base.I64_extend_i32_u(int32(uint32(mk)>>3))
	*(*int64)(unsafe.Add(a, uint64(c)+96)) = k4
	if guarded && uint64(k4) >= m.MaxMem || !guarded && uint64(k4)|(m.MemSize.Load()-uint64(k4+8)) >= 1<<48 {
		panic(oob{})
	}
	HD = *(*int64)(unsafe.Add(a, uint64(k4)))
	*(*int64)(unsafe.Add(a, uint64(c)+80)) = HD
	goto D
i2:
	qU = base.I32_wrap_i64(il - px)
	goto i3
i4:
	BY = *(*int32)(unsafe.Add(a, uint64(c)+88))
	*(*int32)(unsafe.Add(a, uint64(c)+88)) = BY + nY
	HF = *(*int64)(unsafe.Add(a, uint64(c)+80))
	cw = int64(uint64(HF<<(uint(base.I64_extend_i32_u(BY))%64))>>(uint(base.I64_extend_i32_u(0-nY))%64)) + xm
	goto i5
n:
	if 18446744073709551496 < uint64(bw) {
		as = bw
		goto d
	}
	ym = bw + aB
	B2 = mf - 1
	if B2 == 0 {
		pS = ym
		pT = ai
		pU = iJ
		pV = ik
		pW = k3
		goto a2
	}
	aC = ym
	lm = ai
	iQ = ik
	pL = k3
	qX = B2
jq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	IM = *(*int64)(unsafe.Add(a, uint64(c)+160))
	IN = *(*int64)(unsafe.Add(a, uint64(c)+152))
	eH = 3
	bk = IM + IN<<(uint(eH)%64)
	dx = 2
	if guarded && uint64(bk+dx) >= m.MaxMem || !guarded && uint64(bk+dx)|(m.MemSize.Load()-uint64(bk+dx+1)) >= 1<<48 {
		panic(oob{})
	}
	n0 = int32(*(*uint8)(unsafe.Add(a, uint64(bk+dx))))
	IO = *(*int64)(unsafe.Add(a, uint64(c)+128))
	IP = *(*int64)(unsafe.Add(a, uint64(c)+120))
	aR = IO + IP<<(uint(eH)%64)
	if guarded && uint64(aR+dx) >= m.MaxMem || !guarded && uint64(aR+dx)|(m.MemSize.Load()-uint64(aR+dx+1)) >= 1<<48 {
		panic(oob{})
	}
	n1 = int32(*(*uint8)(unsafe.Add(a, uint64(aR+dx))))
	IQ = *(*int64)(unsafe.Add(a, uint64(c)+144))
	IR = *(*int64)(unsafe.Add(a, uint64(c)+136))
	dy = IQ + IR<<(uint(eH)%64)
	if guarded && uint64(dy) >= m.MaxMem || !guarded && uint64(dy)|(m.MemSize.Load()-uint64(dy+2)) >= 1<<48 {
		panic(oob{})
	}
	IS = int64(*(*uint16)(unsafe.Add(a, uint64(dy))))
	if guarded && uint64(bk) >= m.MaxMem || !guarded && uint64(bk)|(m.MemSize.Load()-uint64(bk+2)) >= 1<<48 {
		panic(oob{})
	}
	IT = int64(*(*uint16)(unsafe.Add(a, uint64(bk))))
	if guarded && uint64(aR) >= m.MaxMem || !guarded && uint64(aR)|(m.MemSize.Load()-uint64(aR+2)) >= 1<<48 {
		panic(oob{})
	}
	IU = int64(*(*uint16)(unsafe.Add(a, uint64(aR))))
	dz = 4
	if !guarded && uint64(dy+dz)|(m.MemSize.Load()-uint64(dy+dz+4)) >= 1<<48 {
		panic(oob{})
	}
	B3 = *(*int32)(unsafe.Add(a, uint64(dy+dz)))
	if !guarded && uint64(bk+dz)|(m.MemSize.Load()-uint64(bk+dz+4)) >= 1<<48 {
		panic(oob{})
	}
	yn = int64(*(*uint32)(unsafe.Add(a, uint64(bk+dz))))
	ml = int32(*(*uint8)(unsafe.Add(a, uint64(dy+eH))))
	mm = int32(*(*uint8)(unsafe.Add(a, uint64(bk+eH))))
	if !guarded && uint64(aR+eH)|(m.MemSize.Load()-uint64(aR+eH+1)) >= 1<<48 {
		panic(oob{})
	}
	mn = int32(*(*uint8)(unsafe.Add(a, uint64(aR+eH))))
	if !guarded && uint64(aR+dz)|(m.MemSize.Load()-uint64(aR+dz+4)) >= 1<<48 {
		panic(oob{})
	}
	n2 = *(*int32)(unsafe.Add(a, uint64(aR+dz)))
	mo = int32(*(*uint8)(unsafe.Add(a, uint64(dy+dx))))
	if 2 <= uint32(mo) {
		goto jr
	}
	if mo == 0 {
		goto js
	}
	B5 = *(*int32)(unsafe.Add(a, uint64(c)+88))
	*(*int32)(unsafe.Add(a, uint64(c)+88)) = B5 + 1
	IW = *(*int64)(unsafe.Add(a, uint64(c)+80))
	iR = base.I64_extend_i32_u(B3+base.B2i32(n2 == 0)) + int64(uint64(IW<<(uint(base.I64_extend_i32_u(B5))%64))>>63)
	if iR == 3 {
		goto jt
	}
	if guarded && uint64(ez+iR<<3) >= m.MaxMem || !guarded && uint64(ez+iR<<3)|(m.MemSize.Load()-uint64(ez+iR<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	ys = *(*int64)(unsafe.Add(a, uint64(ez+iR<<3)))
	if ys == 0 {
		goto ju
	}
	pM = ys
jv:
	if iR == 1 {
		yv = pM
		yw = pL
		goto jw
	}
	yt = pM
jx:
	*(*int64)(unsafe.Add(a, uint64(c)+184)) = iQ
	yu = yt
jy:
	yv = yu
	yw = iQ
jw:
	bx = yv
	pN = yw
	nn = lm
jz:
	*(*int64)(unsafe.Add(a, uint64(c)+168)) = bx
	*(*int64)(unsafe.Add(a, uint64(c)+176)) = nn
	if n0 != 0 {
		goto jA
	}
	eI = yn
jB:
	if uint32((mo+(n0+n1))&255) < 31 {
		goto E
	}
	mp = *(*int32)(unsafe.Add(a, uint64(c)+88))
	if 65 <= uint32(mp) {
		goto jC
	}
	iS = *(*int64)(unsafe.Add(a, uint64(c)+96))
	IY = *(*int64)(unsafe.Add(a, uint64(c)+112))
	if uint64(IY) <= uint64(iS) {
		goto jD
	}
	pO = *(*int64)(unsafe.Add(a, uint64(c)+104))
	if iS == pO {
		goto E
	}
	B7 = int32(uint32(mp) >> 3)
	if uint64(iS-base.I64_extend_i32_u(B7)) < uint64(pO) {
		goto jE
	}
	qY = B7
jF:
	*(*int32)(unsafe.Add(a, uint64(c)+88)) = mp - qY<<3
	lo = iS - base.I64_extend_i32_u(qY)
	*(*int64)(unsafe.Add(a, uint64(c)+96)) = lo
	if guarded && uint64(lo) >= m.MaxMem || !guarded && uint64(lo)|(m.MemSize.Load()-uint64(lo+8)) >= 1<<48 {
		panic(oob{})
	}
	I0 = *(*int64)(unsafe.Add(a, uint64(lo)))
	*(*int64)(unsafe.Add(a, uint64(c)+80)) = I0
E:
	yx = base.I64_extend_i32_u(n2)
	if n1 != 0 {
		goto jG
	}
	fU = yx
jH:
	if qX == 1 {
		goto F
	}
	N0 = *(*int32)(unsafe.Add(a, uint64(c)+88))
	B9 = N0 + mn
	Ca = B9 + mm
	ga = Ca + ml
	*(*int32)(unsafe.Add(a, uint64(c)+88)) = ga
	bl = 2
	bm = 516960
	if guarded && uint64(base.I64_extend_i32_u(mn)<<(uint(bl)%64)+bm) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(mn)<<(uint(bl)%64)+bm)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(mn)<<(uint(bl)%64)+bm+4)) >= 1<<48 {
		panic(oob{})
	}
	I2 = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(mn)<<(uint(bl)%64)+bm))))
	pP = *(*int64)(unsafe.Add(a, uint64(c)+80))
	qZ = 0
	*(*int64)(unsafe.Add(a, uint64(c)+120)) = I2&int64(uint64(pP)>>(uint(base.I64_extend_i32_u(qZ-B9))%64)) + IU
	if guarded && uint64(base.I64_extend_i32_u(mm)<<(uint(bl)%64)+bm) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(mm)<<(uint(bl)%64)+bm)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(mm)<<(uint(bl)%64)+bm+4)) >= 1<<48 {
		panic(oob{})
	}
	I3 = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(mm)<<(uint(bl)%64)+bm))))
	*(*int64)(unsafe.Add(a, uint64(c)+152)) = I3&int64(uint64(pP)>>(uint(base.I64_extend_i32_u(qZ-Ca))%64)) + IT
	if guarded && uint64(base.I64_extend_i32_u(ml)<<(uint(bl)%64)+bm) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(ml)<<(uint(bl)%64)+bm)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(ml)<<(uint(bl)%64)+bm+4)) >= 1<<48 {
		panic(oob{})
	}
	I4 = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(ml)<<(uint(bl)%64)+bm))))
	*(*int64)(unsafe.Add(a, uint64(c)+136)) = I4&int64(uint64(pP)>>(uint(base.I64_extend_i32_u(qZ-ga))%64)) + IS
	if 65 <= uint32(ga) {
		goto jI
	}
	iT = *(*int64)(unsafe.Add(a, uint64(c)+96))
	I5 = *(*int64)(unsafe.Add(a, uint64(c)+112))
	if uint64(I5) <= uint64(iT) {
		goto jJ
	}
	pQ = *(*int64)(unsafe.Add(a, uint64(c)+104))
	if iT == pQ {
		goto F
	}
	Cb = int32(uint32(ga) >> 3)
	if uint64(iT-base.I64_extend_i32_u(Cb)) < uint64(pQ) {
		goto jK
	}
	q0 = Cb
jL:
	*(*int32)(unsafe.Add(a, uint64(c)+88)) = ga - q0<<3
	lq = iT - base.I64_extend_i32_u(q0)
	*(*int64)(unsafe.Add(a, uint64(c)+96)) = lq
	if guarded && uint64(lq) >= m.MaxMem || !guarded && uint64(lq)|(m.MemSize.Load()-uint64(lq+8)) >= 1<<48 {
		panic(oob{})
	}
	I7 = *(*int64)(unsafe.Add(a, uint64(lq)))
	*(*int64)(unsafe.Add(a, uint64(c)+80)) = I7
F:
	*(*int64)(unsafe.Add(a, uint64(c)+200)) = fU
	*(*int64)(unsafe.Add(a, uint64(c)+208)) = eI
	*(*int64)(unsafe.Add(a, uint64(c)+216)) = bx
	aD = *(*int64)(unsafe.Add(a, uint64(c)+192))
	yy = aD + fU
	if uint64(iJ) < uint64(yy) {
		goto a7
	}
	dA = fU + eI
	if uint64(ex-32) < uint64(aC+dA) {
		goto a7
	}
	eJ = aC + fU
	if guarded && uint64(aD) >= m.MaxMem || !guarded && uint64(aD)|(m.MemSize.Load()-uint64(aD+8)) >= 1<<48 {
		panic(oob{})
	}
	I8 = *(*int64)(unsafe.Add(a, uint64(aD)))
	if !guarded && uint64(aD)|(m.MemSize.Load()-uint64(aD+16)) >= 1<<48 {
		panic(oob{})
	}
	I9 = *(*int64)(unsafe.Add(a, uint64(aD)+8))
	if guarded && uint64(aC) >= m.MaxMem || !guarded && uint64(aC)|(m.MemSize.Load()-uint64(aC+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aC)+8)) = I9
	*(*int64)(unsafe.Add(a, uint64(aC))) = I8
	if uint64(fU) <= 16 {
		goto a8
	}
	lr = 16
	if !guarded && uint64(aD+lr)|(m.MemSize.Load()-uint64(aD+lr+8)) >= 1<<48 {
		panic(oob{})
	}
	Ja = *(*int64)(unsafe.Add(a, uint64(aD+lr)))
	iU = 24
	if !guarded && uint64(aD+iU)|(m.MemSize.Load()-uint64(aD+iU+8)) >= 1<<48 {
		panic(oob{})
	}
	Jb = *(*int64)(unsafe.Add(a, uint64(aD+iU)))
	if !guarded && uint64(aC+iU)|(m.MemSize.Load()-uint64(aC+iU+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aC+iU))) = Jb
	*(*int64)(unsafe.Add(a, uint64(aC+lr))) = Ja
	if fU-lr < 17 {
		goto a8
	}
	if guarded {
		if uint64(aD+48)+uint64(_consts[10]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(aC+32) >= m.MaxMem {
			panic(oob{})
		}
	}
	cN = aD + 48
	cO = aC + 32
jM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yz = 16
	iV = cN - yz
	if !guarded && uint64(iV)|(m.MemSize.Load()-uint64(iV+8)) >= 1<<48 {
		panic(oob{})
	}
	Jc = *(*int64)(unsafe.Add(a, uint64(iV)))
	if !guarded && uint64(iV)|(m.MemSize.Load()-uint64(iV+16)) >= 1<<48 {
		panic(oob{})
	}
	Jd = *(*int64)(unsafe.Add(a, uint64(iV)+8))
	if !guarded && uint64(cO)|(m.MemSize.Load()-uint64(cO+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cO)+8)) = Jd
	*(*int64)(unsafe.Add(a, uint64(cO))) = Jc
	if guarded && uint64(cN) >= m.MaxMem || !guarded && uint64(cN)|(m.MemSize.Load()-uint64(cN+8)) >= 1<<48 {
		panic(oob{})
	}
	Je = *(*int64)(unsafe.Add(a, uint64(cN)))
	if !guarded && uint64(cN)|(m.MemSize.Load()-uint64(cN+16)) >= 1<<48 {
		panic(oob{})
	}
	Jf = *(*int64)(unsafe.Add(a, uint64(cN)+8))
	if !guarded && uint64(cO+24)|(m.MemSize.Load()-uint64(cO+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cO+24))) = Jf
	*(*int64)(unsafe.Add(a, uint64(cO+yz))) = Je
	yA = 32
	yB = cO + yA
	if uint64(yB) < uint64(eJ) {
		cN = cN + yA
		cO = yB
		goto jM
	}
a8:
	yC = eJ - bx
	*(*int64)(unsafe.Add(a, uint64(c)+192)) = yy
	if uint64(eJ-bg) < uint64(bx) {
		goto jN
	}
	z = eJ
	K = yC
	iW = eI
jO:
	if 16 <= uint64(bx) {
		goto jP
	}
	if uint64(bx) <= 7 {
		goto jQ
	}
	if guarded && uint64(K) >= m.MaxMem || !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+8)) >= 1<<48 {
		panic(oob{})
	}
	Jo = *(*int64)(unsafe.Add(a, uint64(K)))
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(z))) = Jo
	np = K
jR:
	if uint64(iW) < 9 {
		by = dA
		goto q
	}
	yJ = z + iW
	yK = 8
	eK = z + yK
	cR = np + yK
	if eK-cR <= 15 {
		goto jS
	}
	if guarded && uint64(cR) >= m.MaxMem || !guarded && uint64(cR)|(m.MemSize.Load()-uint64(cR+8)) >= 1<<48 {
		panic(oob{})
	}
	Jq = *(*int64)(unsafe.Add(a, uint64(cR)))
	if !guarded && uint64(cR)|(m.MemSize.Load()-uint64(cR+16)) >= 1<<48 {
		panic(oob{})
	}
	Jr = *(*int64)(unsafe.Add(a, uint64(cR)+8))
	if guarded && uint64(eK) >= m.MaxMem || !guarded && uint64(eK)|(m.MemSize.Load()-uint64(eK+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(eK)+8)) = Jr
	*(*int64)(unsafe.Add(a, uint64(eK))) = Jq
	if iW-8 < 17 {
		by = dA
		goto q
	}
	if guarded {
		if uint64(np+40)+uint64(_consts[10]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(z+24) >= m.MaxMem {
			panic(oob{})
		}
	}
	cS = z + 24
	cT = np + 40
jT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yN = 16
	i0 = cT - yN
	if !guarded && uint64(i0)|(m.MemSize.Load()-uint64(i0+8)) >= 1<<48 {
		panic(oob{})
	}
	Js = *(*int64)(unsafe.Add(a, uint64(i0)))
	if !guarded && uint64(i0)|(m.MemSize.Load()-uint64(i0+16)) >= 1<<48 {
		panic(oob{})
	}
	Jt = *(*int64)(unsafe.Add(a, uint64(i0)+8))
	if !guarded && uint64(cS)|(m.MemSize.Load()-uint64(cS+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cS)+8)) = Jt
	*(*int64)(unsafe.Add(a, uint64(cS))) = Js
	if guarded && uint64(cT) >= m.MaxMem || !guarded && uint64(cT)|(m.MemSize.Load()-uint64(cT+8)) >= 1<<48 {
		panic(oob{})
	}
	Ju = *(*int64)(unsafe.Add(a, uint64(cT)))
	if !guarded && uint64(cT)|(m.MemSize.Load()-uint64(cT+16)) >= 1<<48 {
		panic(oob{})
	}
	Jv = *(*int64)(unsafe.Add(a, uint64(cT)+8))
	if !guarded && uint64(cS+24)|(m.MemSize.Load()-uint64(cS+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cS+24))) = Jv
	*(*int64)(unsafe.Add(a, uint64(cS+yN))) = Ju
	yO = 32
	yP = cS + yO
	if uint64(yP) < uint64(yJ) {
		cS = yP
		cT = cT + yO
		goto jT
	}
	by = dA
q:
	if 18446744073709551496 < uint64(by) {
		as = by
		goto d
	}
	yQ = aC + by
	Cc = qX - 1
	if Cc != 0 {
		aC = yQ
		lm = bx
		iQ = nn
		pL = pN
		qX = Cc
		goto jq
	}
	pS = yQ
	pT = bx
	pU = iJ
	pV = nn
	pW = pN
	goto a2
a9:
	II = *(*int64)(unsafe.Add(a, uint64(c)+216))
	*(*int64)(unsafe.Add(a, uint64(c)+48)) = II
	IJ = *(*int64)(unsafe.Add(a, uint64(c)+208))
	*(*int64)(unsafe.Add(a, uint64(c)+40)) = IJ
	IK = *(*int64)(unsafe.Add(a, uint64(c)+200))
	*(*int64)(unsafe.Add(a, uint64(c)+32)) = IK
	m.StepsLeft = b - 1
	IL = Fn8432(m, aB, ex, c+32, c+192, iJ, bg, ia, dq)
	a = m.M
	b = m.StepsLeft
	bw = IL
	goto n
a0:
	IE = *(*int64)(unsafe.Add(a, uint64(c)+216))
	*(*int64)(unsafe.Add(a, uint64(c)+72)) = IE
	IF = *(*int64)(unsafe.Add(a, uint64(c)+208))
	*(*int64)(unsafe.Add(a, uint64(c)+64)) = IF
	IG = *(*int64)(unsafe.Add(a, uint64(c)+200))
	*(*int64)(unsafe.Add(a, uint64(c)+56)) = IG
	m.StepsLeft = b - 1
	IH = Fn8433(m, n, ex, xr, c+56, c+192, nd, bg, ia, dq)
	a = m.M
	b = m.StepsLeft
	bz = IH
	goto p
aZ:
	if af == lc {
		goto jU
	}
	eD = lc - af
	if uint64(ex-n) < uint64(eD) {
		as = -70
		goto d
	}
	ld = n + eD
	xJ = n - af
	if base.B2i32(xJ <= -8)&base.B2i32(7 < eD) == 0 {
		goto jV
	}
	if 18446744073709551599 < uint64(xJ) {
		goto jW
	}
	pG = ld - 32
	if uint64(pG) < uint64(n) {
		fQ = n
		nk = n
		lg = af
		goto ba
	}
	if guarded && uint64(af) >= m.MaxMem || !guarded && uint64(af)|(m.MemSize.Load()-uint64(af+8)) >= 1<<48 {
		panic(oob{})
	}
	Ia = *(*int64)(unsafe.Add(a, uint64(af)))
	if !guarded && uint64(af)|(m.MemSize.Load()-uint64(af+16)) >= 1<<48 {
		panic(oob{})
	}
	Ib = *(*int64)(unsafe.Add(a, uint64(af)+8))
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(n)+8)) = Ib
	*(*int64)(unsafe.Add(a, uint64(n))) = Ia
	xR = eD - 32
	if 49 <= uint64(eD) {
		goto jX
	}
jY:
	fQ = pG
	nk = pG
	lg = af + xR
ba:
	if uint64(ld) <= uint64(fQ) {
		goto y
	}
	xV = n + eD - nk
	xW = xV & 7
	if xW == 0 {
		goto jZ
	}
	if guarded {
		if uint64(lg) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(fQ) >= m.MaxMem {
			panic(oob{})
		}
	}
	lh = lg
	xX = xW
	li = fQ
j0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(lh)|(m.MemSize.Load()-uint64(lh+1)) >= 1<<48 {
		panic(oob{})
	}
	NM = int32(*(*uint8)(unsafe.Add(a, uint64(lh))))
	if !guarded && uint64(li)|(m.MemSize.Load()-uint64(li+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(li))) = uint8(NM)
	pH = 1
	xY = li + pH
	xZ = lh + pH
	x0 = xX - pH
	if x0 != 0 {
		lh = xZ
		xX = x0
		li = xY
		goto j0
	}
	pI = xZ
	pJ = xY
j1:
	if 18446744073709551608 < uint64(nk-(n+lc)+af) {
		goto y
	}
	if guarded {
		if uint64(pI) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(pJ) >= m.MaxMem {
			panic(oob{})
		}
	}
	Z = pI
	aa = pJ
j2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(Z)|(m.MemSize.Load()-uint64(Z+1)) >= 1<<48 {
		panic(oob{})
	}
	NN = int32(*(*uint8)(unsafe.Add(a, uint64(Z))))
	if !guarded && uint64(aa)|(m.MemSize.Load()-uint64(aa+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aa))) = uint8(NN)
	iC = 1
	if !guarded && uint64(Z+iC)|(m.MemSize.Load()-uint64(Z+iC+1)) >= 1<<48 {
		panic(oob{})
	}
	NO = int32(*(*uint8)(unsafe.Add(a, uint64(Z+iC))))
	if !guarded && uint64(aa+iC)|(m.MemSize.Load()-uint64(aa+iC+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aa+iC))) = uint8(NO)
	iD = 2
	if !guarded && uint64(Z+iD)|(m.MemSize.Load()-uint64(Z+iD+1)) >= 1<<48 {
		panic(oob{})
	}
	NP = int32(*(*uint8)(unsafe.Add(a, uint64(Z+iD))))
	if !guarded && uint64(aa+iD)|(m.MemSize.Load()-uint64(aa+iD+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aa+iD))) = uint8(NP)
	iE = 3
	if !guarded && uint64(Z+iE)|(m.MemSize.Load()-uint64(Z+iE+1)) >= 1<<48 {
		panic(oob{})
	}
	NQ = int32(*(*uint8)(unsafe.Add(a, uint64(Z+iE))))
	if !guarded && uint64(aa+iE)|(m.MemSize.Load()-uint64(aa+iE+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aa+iE))) = uint8(NQ)
	iF = 4
	if !guarded && uint64(Z+iF)|(m.MemSize.Load()-uint64(Z+iF+1)) >= 1<<48 {
		panic(oob{})
	}
	NR = int32(*(*uint8)(unsafe.Add(a, uint64(Z+iF))))
	if !guarded && uint64(aa+iF)|(m.MemSize.Load()-uint64(aa+iF+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aa+iF))) = uint8(NR)
	iG = 5
	if !guarded && uint64(Z+iG)|(m.MemSize.Load()-uint64(Z+iG+1)) >= 1<<48 {
		panic(oob{})
	}
	NS = int32(*(*uint8)(unsafe.Add(a, uint64(Z+iG))))
	if !guarded && uint64(aa+iG)|(m.MemSize.Load()-uint64(aa+iG+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aa+iG))) = uint8(NS)
	iH = 6
	if !guarded && uint64(Z+iH)|(m.MemSize.Load()-uint64(Z+iH+1)) >= 1<<48 {
		panic(oob{})
	}
	NT = int32(*(*uint8)(unsafe.Add(a, uint64(Z+iH))))
	if !guarded && uint64(aa+iH)|(m.MemSize.Load()-uint64(aa+iH+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aa+iH))) = uint8(NT)
	iI = 7
	if !guarded && uint64(Z+iI)|(m.MemSize.Load()-uint64(Z+iI+1)) >= 1<<48 {
		panic(oob{})
	}
	NU = int32(*(*uint8)(unsafe.Add(a, uint64(Z+iI))))
	if !guarded && uint64(aa+iI)|(m.MemSize.Load()-uint64(aa+iI+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aa+iI))) = uint8(NU)
	x1 = 8
	x2 = aa + x1
	if x2 != fQ+xV {
		Z = Z + x1
		aa = x2
		goto j2
	}
y:
	fR = cw - eD
	aB = ld
j3:
	*(*int32)(unsafe.Add(a, uint64(l0+30360))) = 0
	eE = l0 + 30364
	*(*int64)(unsafe.Add(a, uint64(c)+192)) = eE
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+208)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+200)) = fR
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+216)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+208)) = aJ
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+224)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+216)) = ai
	x3 = eE + fR
	iJ = l0 + 95900
	if uint64(iJ) < uint64(x3) {
		goto a9
	}
	dw = fR + aJ
	if uint64(ex-32) < uint64(aB+dw) {
		goto a9
	}
	eF = fR + aB
	if !guarded && uint64(eE)|(m.MemSize.Load()-uint64(eE+8)) >= 1<<48 {
		panic(oob{})
	}
	Ig = *(*int64)(unsafe.Add(a, uint64(eE)))
	if !guarded && uint64(eE)|(m.MemSize.Load()-uint64(eE+16)) >= 1<<48 {
		panic(oob{})
	}
	Ih = *(*int64)(unsafe.Add(a, uint64(eE)+8))
	if guarded && uint64(aB) >= m.MaxMem || !guarded && uint64(aB)|(m.MemSize.Load()-uint64(aB+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aB)+8)) = Ih
	*(*int64)(unsafe.Add(a, uint64(aB))) = Ig
	if uint64(fR) <= 16 {
		goto bb
	}
	if !guarded && uint64(l0+30380)|(m.MemSize.Load()-uint64(l0+30380+8)) >= 1<<48 {
		panic(oob{})
	}
	Ii = *(*int64)(unsafe.Add(a, uint64(l0+30380)))
	if !guarded && uint64(l0+30388)|(m.MemSize.Load()-uint64(l0+30388+8)) >= 1<<48 {
		panic(oob{})
	}
	Ij = *(*int64)(unsafe.Add(a, uint64(l0+30388)))
	if !guarded && uint64(aB+24)|(m.MemSize.Load()-uint64(aB+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aB+24))) = Ij
	x4 = 16
	*(*int64)(unsafe.Add(a, uint64(aB+x4))) = Ii
	if fR-x4 < 17 {
		goto bb
	}
	if guarded {
		if uint64(l0+30412)+uint64(_consts[10]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(aB+32) >= m.MaxMem {
			panic(oob{})
		}
	}
	cG = l0 + 30412
	cH = aB + 32
j4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x5 = 16
	iK = cG - x5
	if !guarded && uint64(iK)|(m.MemSize.Load()-uint64(iK+8)) >= 1<<48 {
		panic(oob{})
	}
	Ik = *(*int64)(unsafe.Add(a, uint64(iK)))
	if !guarded && uint64(iK)|(m.MemSize.Load()-uint64(iK+16)) >= 1<<48 {
		panic(oob{})
	}
	Il = *(*int64)(unsafe.Add(a, uint64(iK)+8))
	if !guarded && uint64(cH)|(m.MemSize.Load()-uint64(cH+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cH)+8)) = Il
	*(*int64)(unsafe.Add(a, uint64(cH))) = Ik
	if guarded && uint64(cG) >= m.MaxMem || !guarded && uint64(cG)|(m.MemSize.Load()-uint64(cG+8)) >= 1<<48 {
		panic(oob{})
	}
	Im = *(*int64)(unsafe.Add(a, uint64(cG)))
	if !guarded && uint64(cG)|(m.MemSize.Load()-uint64(cG+16)) >= 1<<48 {
		panic(oob{})
	}
	In = *(*int64)(unsafe.Add(a, uint64(cG)+8))
	if !guarded && uint64(cH+24)|(m.MemSize.Load()-uint64(cH+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cH+24))) = In
	*(*int64)(unsafe.Add(a, uint64(cH+x5))) = Im
	x6 = 32
	x7 = cH + x6
	if uint64(x7) < uint64(eF) {
		cG = cG + x6
		cH = x7
		goto j4
	}
bb:
	x8 = eF - ai
	*(*int64)(unsafe.Add(a, uint64(c)+192)) = x3
	if uint64(eF-bg) < uint64(ai) {
		goto j5
	}
	y = eF
	J = x8
	iL = aJ
j6:
	if 16 <= uint64(ai) {
		goto j7
	}
	if uint64(ai) <= 7 {
		goto j8
	}
	if guarded && uint64(J) >= m.MaxMem || !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+8)) >= 1<<48 {
		panic(oob{})
	}
	Iw = *(*int64)(unsafe.Add(a, uint64(J)))
	if guarded && uint64(y) >= m.MaxMem || !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(y))) = Iw
	nm = J
j9:
	if uint64(iL) < 9 {
		bw = dw
		goto n
	}
	yf = y + iL
	yg = 8
	eG = y + yg
	cK = nm + yg
	if eG-cK <= 15 {
		goto ka
	}
	if guarded && uint64(cK) >= m.MaxMem || !guarded && uint64(cK)|(m.MemSize.Load()-uint64(cK+8)) >= 1<<48 {
		panic(oob{})
	}
	Iy = *(*int64)(unsafe.Add(a, uint64(cK)))
	if !guarded && uint64(cK)|(m.MemSize.Load()-uint64(cK+16)) >= 1<<48 {
		panic(oob{})
	}
	Iz = *(*int64)(unsafe.Add(a, uint64(cK)+8))
	if guarded && uint64(eG) >= m.MaxMem || !guarded && uint64(eG)|(m.MemSize.Load()-uint64(eG+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(eG)+8)) = Iz
	*(*int64)(unsafe.Add(a, uint64(eG))) = Iy
	if iL-8 < 17 {
		bw = dw
		goto n
	}
	if guarded {
		if uint64(nm+40)+uint64(_consts[10]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(y+24) >= m.MaxMem {
			panic(oob{})
		}
	}
	cL = y + 24
	cM = nm + 40
kb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yj = 16
	iP = cM - yj
	if !guarded && uint64(iP)|(m.MemSize.Load()-uint64(iP+8)) >= 1<<48 {
		panic(oob{})
	}
	IA = *(*int64)(unsafe.Add(a, uint64(iP)))
	if !guarded && uint64(iP)|(m.MemSize.Load()-uint64(iP+16)) >= 1<<48 {
		panic(oob{})
	}
	IB = *(*int64)(unsafe.Add(a, uint64(iP)+8))
	if !guarded && uint64(cL)|(m.MemSize.Load()-uint64(cL+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cL)+8)) = IB
	*(*int64)(unsafe.Add(a, uint64(cL))) = IA
	if guarded && uint64(cM) >= m.MaxMem || !guarded && uint64(cM)|(m.MemSize.Load()-uint64(cM+8)) >= 1<<48 {
		panic(oob{})
	}
	IC = *(*int64)(unsafe.Add(a, uint64(cM)))
	if !guarded && uint64(cM)|(m.MemSize.Load()-uint64(cM+16)) >= 1<<48 {
		panic(oob{})
	}
	ID = *(*int64)(unsafe.Add(a, uint64(cM)+8))
	if !guarded && uint64(cL+24)|(m.MemSize.Load()-uint64(cL+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cL+24))) = ID
	*(*int64)(unsafe.Add(a, uint64(cL+yj))) = IC
	yk = 32
	yl = cL + yk
	if uint64(yl) < uint64(yf) {
		cL = yl
		cM = cM + yk
		goto kb
	}
	bw = dw
	goto n
i6:
	Nx = *(*int32)(unsafe.Add(a, uint64(c)+88))
	BZ = Nx + mi
	B0 = BZ + mh
	f9 = B0 + mg
	*(*int32)(unsafe.Add(a, uint64(c)+88)) = f9
	bi = 2
	bj = 516960
	if guarded && uint64(base.I64_extend_i32_u(mi)<<(uint(bi)%64)+bj) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(mi)<<(uint(bi)%64)+bj)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(mi)<<(uint(bi)%64)+bj+4)) >= 1<<48 {
		panic(oob{})
	}
	HG = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(mi)<<(uint(bi)%64)+bj))))
	py = *(*int64)(unsafe.Add(a, uint64(c)+80))
	qV = 0
	*(*int64)(unsafe.Add(a, uint64(c)+120)) = HG&int64(uint64(py)>>(uint(base.I64_extend_i32_u(qV-BZ))%64)) + Hy
	if guarded && uint64(base.I64_extend_i32_u(mh)<<(uint(bi)%64)+bj) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(mh)<<(uint(bi)%64)+bj)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(mh)<<(uint(bi)%64)+bj+4)) >= 1<<48 {
		panic(oob{})
	}
	HH = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(mh)<<(uint(bi)%64)+bj))))
	*(*int64)(unsafe.Add(a, uint64(c)+152)) = HH&int64(uint64(py)>>(uint(base.I64_extend_i32_u(qV-B0))%64)) + Hx
	if guarded && uint64(base.I64_extend_i32_u(mg)<<(uint(bi)%64)+bj) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(mg)<<(uint(bi)%64)+bj)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(mg)<<(uint(bi)%64)+bj+4)) >= 1<<48 {
		panic(oob{})
	}
	HI = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(mg)<<(uint(bi)%64)+bj))))
	*(*int64)(unsafe.Add(a, uint64(c)+136)) = HI&int64(uint64(py)>>(uint(base.I64_extend_i32_u(qV-f9))%64)) + Hw
	if 65 <= uint32(f9) {
		goto kc
	}
	im = *(*int64)(unsafe.Add(a, uint64(c)+96))
	HJ = *(*int64)(unsafe.Add(a, uint64(c)+112))
	if uint64(HJ) <= uint64(im) {
		goto kd
	}
	pz = *(*int64)(unsafe.Add(a, uint64(c)+104))
	if im == pz {
		goto S
	}
	B1 = int32(uint32(f9) >> 3)
	if uint64(im-base.I64_extend_i32_u(B1)) < uint64(pz) {
		goto ke
	}
	qW = B1
kf:
	*(*int32)(unsafe.Add(a, uint64(c)+88)) = f9 - qW<<3
	k7 = im - base.I64_extend_i32_u(qW)
	*(*int64)(unsafe.Add(a, uint64(c)+96)) = k7
	if guarded && uint64(k7) >= m.MaxMem || !guarded && uint64(k7)|(m.MemSize.Load()-uint64(k7+8)) >= 1<<48 {
		panic(oob{})
	}
	HL = *(*int64)(unsafe.Add(a, uint64(k7)))
	*(*int64)(unsafe.Add(a, uint64(c)+80)) = HL
S:
	pA = *(*int64)(unsafe.Add(a, uint64(c)+192))
	xn = pA + cw
	xo = *(*int64)(unsafe.Add(a, uint64(xb)))
	if uint64(xn) <= uint64(xo) {
		nh = xn
		aA = pA
		goto i7
	}
	if 0 < mf {
		af = pA
		lc = xo
		goto aZ
	}
	as = -20
	goto d
kc:
	*(*int64)(unsafe.Add(a, uint64(c)+96)) = 517088
	goto S
kd:
	*(*int32)(unsafe.Add(a, uint64(c)+88)) = f9 & 7
	k6 = im - base.I64_extend_i32_u(int32(uint32(f9)>>3))
	*(*int64)(unsafe.Add(a, uint64(c)+96)) = k6
	if guarded && uint64(k6) >= m.MaxMem || !guarded && uint64(k6)|(m.MemSize.Load()-uint64(k6+8)) >= 1<<48 {
		panic(oob{})
	}
	HK = *(*int64)(unsafe.Add(a, uint64(k6)))
	*(*int64)(unsafe.Add(a, uint64(c)+80)) = HK
	goto S
ke:
	qW = base.I32_wrap_i64(im - pz)
	goto kf
i9:
	if uint64(eB-ia) < uint64(ai) {
		goto kg
	}
	ni = xv - bg
	pC = dq + ni
	if uint64(pC+aJ) <= uint64(dq) {
		goto kh
	}
	xw = 0
	xx = xw - ni
	if xx != xw {
		goto ki
	}
kj:
	xy = ni + aJ
	*(*int64)(unsafe.Add(a, uint64(c)+208)) = xy
	x = eB - ni
	I = bg
	ip = xy
	goto ja
kg:
	as = -20
	goto d
kh:
	if aJ == 0 {
		bz = dv
		goto p
	}
	base.MemoryCopy64(m, eB, pC, aJ)
	bz = dv
	goto p
ki:
	base.MemoryCopy64(m, eB, pC, xx)
	goto kj
jb:
	if guarded && uint64(I) >= m.MaxMem || !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+8)) >= 1<<48 {
		panic(oob{})
	}
	HU = *(*int64)(unsafe.Add(a, uint64(I)))
	if !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+16)) >= 1<<48 {
		panic(oob{})
	}
	HV = *(*int64)(unsafe.Add(a, uint64(I)+8))
	if guarded && uint64(x) >= m.MaxMem || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(x)+8)) = HV
	*(*int64)(unsafe.Add(a, uint64(x))) = HU
	if ip < 17 {
		bz = dv
		goto p
	}
	if guarded {
		if uint64(I+32)+uint64(_consts[10]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(x+16) >= m.MaxMem {
			panic(oob{})
		}
	}
	cz = x + 16
	cA = I + 32
kk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xz = 16
	iq = cA - xz
	if !guarded && uint64(iq)|(m.MemSize.Load()-uint64(iq+8)) >= 1<<48 {
		panic(oob{})
	}
	HW = *(*int64)(unsafe.Add(a, uint64(iq)))
	if !guarded && uint64(iq)|(m.MemSize.Load()-uint64(iq+16)) >= 1<<48 {
		panic(oob{})
	}
	HX = *(*int64)(unsafe.Add(a, uint64(iq)+8))
	if !guarded && uint64(cz)|(m.MemSize.Load()-uint64(cz+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cz)+8)) = HX
	*(*int64)(unsafe.Add(a, uint64(cz))) = HW
	if guarded && uint64(cA) >= m.MaxMem || !guarded && uint64(cA)|(m.MemSize.Load()-uint64(cA+8)) >= 1<<48 {
		panic(oob{})
	}
	HY = *(*int64)(unsafe.Add(a, uint64(cA)))
	if !guarded && uint64(cA)|(m.MemSize.Load()-uint64(cA+16)) >= 1<<48 {
		panic(oob{})
	}
	HZ = *(*int64)(unsafe.Add(a, uint64(cA)+8))
	if !guarded && uint64(cz+24)|(m.MemSize.Load()-uint64(cz+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cz+24))) = HZ
	*(*int64)(unsafe.Add(a, uint64(cz+xz))) = HY
	xA = 32
	xB = cz + xA
	if uint64(xB) < uint64(x+ip) {
		cz = xB
		cA = cA + xA
		goto kk
	}
	bz = dv
	goto p
jc:
	if guarded && uint64(I) >= m.MaxMem || !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+1)) >= 1<<48 {
		panic(oob{})
	}
	Ny = int32(*(*uint8)(unsafe.Add(a, uint64(I))))
	if guarded && uint64(x) >= m.MaxMem || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(x))) = uint8(Ny)
	ir = 1
	if !guarded && uint64(I+ir)|(m.MemSize.Load()-uint64(I+ir+1)) >= 1<<48 {
		panic(oob{})
	}
	Nz = int32(*(*uint8)(unsafe.Add(a, uint64(I+ir))))
	if !guarded && uint64(x+ir)|(m.MemSize.Load()-uint64(x+ir+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(x+ir))) = uint8(Nz)
	fO = 2
	if !guarded && uint64(I+fO)|(m.MemSize.Load()-uint64(I+fO+1)) >= 1<<48 {
		panic(oob{})
	}
	NA = int32(*(*uint8)(unsafe.Add(a, uint64(I+fO))))
	if !guarded && uint64(x+fO)|(m.MemSize.Load()-uint64(x+fO+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(x+fO))) = uint8(NA)
	is = 3
	if !guarded && uint64(I+is)|(m.MemSize.Load()-uint64(I+is+1)) >= 1<<48 {
		panic(oob{})
	}
	NB = int32(*(*uint8)(unsafe.Add(a, uint64(I+is))))
	if !guarded && uint64(x+is)|(m.MemSize.Load()-uint64(x+is+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(x+is))) = uint8(NB)
	fP = ai << (uint(fO) % 64)
	if guarded && uint64(fP+517104) >= m.MaxMem || !guarded && uint64(fP+517104)|(m.MemSize.Load()-uint64(fP+517104+4)) >= 1<<48 {
		panic(oob{})
	}
	H0 = int64(*(*uint32)(unsafe.Add(a, uint64(fP+517104))))
	k9 = I + H0
	if guarded && uint64(k9) >= m.MaxMem || !guarded && uint64(k9)|(m.MemSize.Load()-uint64(k9+4)) >= 1<<48 {
		panic(oob{})
	}
	NC = *(*int32)(unsafe.Add(a, uint64(k9)))
	if !guarded && uint64(x+4)|(m.MemSize.Load()-uint64(x+4+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(x+4))) = NC
	if !guarded && uint64(fP+517136)|(m.MemSize.Load()-uint64(fP+517136+4)) >= 1<<48 {
		panic(oob{})
	}
	H1 = int64(*(*int32)(unsafe.Add(a, uint64(fP+517136))))
	nj = k9 - H1
	goto jd
je:
	if guarded {
		if uint64(cB) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(eC) >= m.MaxMem {
			panic(oob{})
		}
	}
	la = eC
	lb = cB
kl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(lb)|(m.MemSize.Load()-uint64(lb+8)) >= 1<<48 {
		panic(oob{})
	}
	H3 = *(*int64)(unsafe.Add(a, uint64(lb)))
	if !guarded && uint64(la)|(m.MemSize.Load()-uint64(la+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(la))) = H3
	xE = 8
	xF = la + xE
	if uint64(xF) < uint64(xC) {
		la = xF
		lb = lb + xE
		goto kl
	}
	bz = dv
	goto p
jU:
	fR = cw
	aB = n
	goto j3
jV:
	if uint64(ld) <= uint64(n) {
		goto y
	}
	xK = eD & 7
	if xK == 0 {
		goto km
	}
	if guarded {
		if uint64(af) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(n) >= m.MaxMem {
			panic(oob{})
		}
	}
	le = af
	lf = n
	xL = xK
kn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(le)|(m.MemSize.Load()-uint64(le+1)) >= 1<<48 {
		panic(oob{})
	}
	ND = int32(*(*uint8)(unsafe.Add(a, uint64(le))))
	if !guarded && uint64(lf)|(m.MemSize.Load()-uint64(lf+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(lf))) = uint8(ND)
	pD = 1
	xM = lf + pD
	xN = le + pD
	xO = xL - pD
	if xO != 0 {
		le = xN
		lf = xM
		xL = xO
		goto kn
	}
	pE = xN
	pF = xM
ko:
	if 18446744073709551608 < uint64(af-lc) {
		goto y
	}
	if guarded {
		if uint64(pE) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(pF) >= m.MaxMem {
			panic(oob{})
		}
	}
	X = pE
	Y = pF
kp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(X)|(m.MemSize.Load()-uint64(X+1)) >= 1<<48 {
		panic(oob{})
	}
	NE = int32(*(*uint8)(unsafe.Add(a, uint64(X))))
	if !guarded && uint64(Y)|(m.MemSize.Load()-uint64(Y+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Y))) = uint8(NE)
	iu = 1
	if !guarded && uint64(X+iu)|(m.MemSize.Load()-uint64(X+iu+1)) >= 1<<48 {
		panic(oob{})
	}
	NF = int32(*(*uint8)(unsafe.Add(a, uint64(X+iu))))
	if !guarded && uint64(Y+iu)|(m.MemSize.Load()-uint64(Y+iu+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Y+iu))) = uint8(NF)
	iv = 2
	if !guarded && uint64(X+iv)|(m.MemSize.Load()-uint64(X+iv+1)) >= 1<<48 {
		panic(oob{})
	}
	NG = int32(*(*uint8)(unsafe.Add(a, uint64(X+iv))))
	if !guarded && uint64(Y+iv)|(m.MemSize.Load()-uint64(Y+iv+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Y+iv))) = uint8(NG)
	iw = 3
	if !guarded && uint64(X+iw)|(m.MemSize.Load()-uint64(X+iw+1)) >= 1<<48 {
		panic(oob{})
	}
	NH = int32(*(*uint8)(unsafe.Add(a, uint64(X+iw))))
	if !guarded && uint64(Y+iw)|(m.MemSize.Load()-uint64(Y+iw+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Y+iw))) = uint8(NH)
	ix = 4
	if !guarded && uint64(X+ix)|(m.MemSize.Load()-uint64(X+ix+1)) >= 1<<48 {
		panic(oob{})
	}
	NI = int32(*(*uint8)(unsafe.Add(a, uint64(X+ix))))
	if !guarded && uint64(Y+ix)|(m.MemSize.Load()-uint64(Y+ix+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Y+ix))) = uint8(NI)
	iy = 5
	if !guarded && uint64(X+iy)|(m.MemSize.Load()-uint64(X+iy+1)) >= 1<<48 {
		panic(oob{})
	}
	NJ = int32(*(*uint8)(unsafe.Add(a, uint64(X+iy))))
	if !guarded && uint64(Y+iy)|(m.MemSize.Load()-uint64(Y+iy+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Y+iy))) = uint8(NJ)
	iz = 6
	if !guarded && uint64(X+iz)|(m.MemSize.Load()-uint64(X+iz+1)) >= 1<<48 {
		panic(oob{})
	}
	NK = int32(*(*uint8)(unsafe.Add(a, uint64(X+iz))))
	if !guarded && uint64(Y+iz)|(m.MemSize.Load()-uint64(Y+iz+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Y+iz))) = uint8(NK)
	iA = 7
	if !guarded && uint64(X+iA)|(m.MemSize.Load()-uint64(X+iA+1)) >= 1<<48 {
		panic(oob{})
	}
	NL = int32(*(*uint8)(unsafe.Add(a, uint64(X+iA))))
	if !guarded && uint64(Y+iA)|(m.MemSize.Load()-uint64(Y+iA+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Y+iA))) = uint8(NL)
	xP = 8
	xQ = Y + xP
	if xQ != ld {
		X = X + xP
		Y = xQ
		goto kp
	}
	goto y
km:
	pE = af
	pF = n
	goto ko
jW:
	fQ = n
	nk = n
	lg = af
	goto ba
jX:
	if guarded {
		if uint64(af+32)+uint64(_consts[10]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(n+16) >= m.MaxMem {
			panic(oob{})
		}
	}
	cE = n + 16
	cF = af + 32
kq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xS = 16
	iB = cF - xS
	if !guarded && uint64(iB)|(m.MemSize.Load()-uint64(iB+8)) >= 1<<48 {
		panic(oob{})
	}
	Ic = *(*int64)(unsafe.Add(a, uint64(iB)))
	if !guarded && uint64(iB)|(m.MemSize.Load()-uint64(iB+16)) >= 1<<48 {
		panic(oob{})
	}
	Id = *(*int64)(unsafe.Add(a, uint64(iB)+8))
	if !guarded && uint64(cE)|(m.MemSize.Load()-uint64(cE+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cE)+8)) = Id
	*(*int64)(unsafe.Add(a, uint64(cE))) = Ic
	if guarded && uint64(cF) >= m.MaxMem || !guarded && uint64(cF)|(m.MemSize.Load()-uint64(cF+8)) >= 1<<48 {
		panic(oob{})
	}
	Ie = *(*int64)(unsafe.Add(a, uint64(cF)))
	if !guarded && uint64(cF)|(m.MemSize.Load()-uint64(cF+16)) >= 1<<48 {
		panic(oob{})
	}
	If = *(*int64)(unsafe.Add(a, uint64(cF)+8))
	if !guarded && uint64(cE+24)|(m.MemSize.Load()-uint64(cE+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cE+24))) = If
	*(*int64)(unsafe.Add(a, uint64(cE+xS))) = Ie
	xT = 32
	xU = cE + xT
	if uint64(xU) < uint64(n+xR) {
		cE = xU
		cF = cF + xT
		goto kq
	}
	goto jY
jZ:
	pI = lg
	pJ = fQ
	goto j1
j5:
	if uint64(eF-ia) < uint64(ai) {
		goto kr
	}
	nl = x8 - bg
	pK = dq + nl
	if uint64(pK+aJ) <= uint64(dq) {
		goto ks
	}
	x9 = 0
	ya = x9 - nl
	if ya != x9 {
		goto kt
	}
ku:
	yb = nl + aJ
	*(*int64)(unsafe.Add(a, uint64(c)+208)) = yb
	y = eF - nl
	J = bg
	iL = yb
	goto j6
kr:
	as = -20
	goto d
ks:
	if aJ == 0 {
		bw = dw
		goto n
	}
	base.MemoryCopy64(m, eF, pK, aJ)
	bw = dw
	goto n
kt:
	base.MemoryCopy64(m, eF, pK, ya)
	goto ku
j7:
	if guarded && uint64(J) >= m.MaxMem || !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+8)) >= 1<<48 {
		panic(oob{})
	}
	Io = *(*int64)(unsafe.Add(a, uint64(J)))
	if !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+16)) >= 1<<48 {
		panic(oob{})
	}
	Ip = *(*int64)(unsafe.Add(a, uint64(J)+8))
	if guarded && uint64(y) >= m.MaxMem || !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(y)+8)) = Ip
	*(*int64)(unsafe.Add(a, uint64(y))) = Io
	if iL < 17 {
		bw = dw
		goto n
	}
	if guarded {
		if uint64(J+32)+uint64(_consts[10]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(y+16) >= m.MaxMem {
			panic(oob{})
		}
	}
	cI = y + 16
	cJ = J + 32
kv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yc = 16
	iM = cJ - yc
	if !guarded && uint64(iM)|(m.MemSize.Load()-uint64(iM+8)) >= 1<<48 {
		panic(oob{})
	}
	Iq = *(*int64)(unsafe.Add(a, uint64(iM)))
	if !guarded && uint64(iM)|(m.MemSize.Load()-uint64(iM+16)) >= 1<<48 {
		panic(oob{})
	}
	Ir = *(*int64)(unsafe.Add(a, uint64(iM)+8))
	if !guarded && uint64(cI)|(m.MemSize.Load()-uint64(cI+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cI)+8)) = Ir
	*(*int64)(unsafe.Add(a, uint64(cI))) = Iq
	if guarded && uint64(cJ) >= m.MaxMem || !guarded && uint64(cJ)|(m.MemSize.Load()-uint64(cJ+8)) >= 1<<48 {
		panic(oob{})
	}
	Is = *(*int64)(unsafe.Add(a, uint64(cJ)))
	if !guarded && uint64(cJ)|(m.MemSize.Load()-uint64(cJ+16)) >= 1<<48 {
		panic(oob{})
	}
	It = *(*int64)(unsafe.Add(a, uint64(cJ)+8))
	if !guarded && uint64(cI+24)|(m.MemSize.Load()-uint64(cI+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cI+24))) = It
	*(*int64)(unsafe.Add(a, uint64(cI+yc))) = Is
	yd = 32
	ye = cI + yd
	if uint64(ye) < uint64(y+iL) {
		cI = ye
		cJ = cJ + yd
		goto kv
	}
	bw = dw
	goto n
j8:
	if guarded && uint64(J) >= m.MaxMem || !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+1)) >= 1<<48 {
		panic(oob{})
	}
	NV = int32(*(*uint8)(unsafe.Add(a, uint64(J))))
	if guarded && uint64(y) >= m.MaxMem || !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(y))) = uint8(NV)
	iN = 1
	if !guarded && uint64(J+iN)|(m.MemSize.Load()-uint64(J+iN+1)) >= 1<<48 {
		panic(oob{})
	}
	NW = int32(*(*uint8)(unsafe.Add(a, uint64(J+iN))))
	if !guarded && uint64(y+iN)|(m.MemSize.Load()-uint64(y+iN+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(y+iN))) = uint8(NW)
	fS = 2
	if !guarded && uint64(J+fS)|(m.MemSize.Load()-uint64(J+fS+1)) >= 1<<48 {
		panic(oob{})
	}
	NX = int32(*(*uint8)(unsafe.Add(a, uint64(J+fS))))
	if !guarded && uint64(y+fS)|(m.MemSize.Load()-uint64(y+fS+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(y+fS))) = uint8(NX)
	iO = 3
	if !guarded && uint64(J+iO)|(m.MemSize.Load()-uint64(J+iO+1)) >= 1<<48 {
		panic(oob{})
	}
	NY = int32(*(*uint8)(unsafe.Add(a, uint64(J+iO))))
	if !guarded && uint64(y+iO)|(m.MemSize.Load()-uint64(y+iO+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(y+iO))) = uint8(NY)
	fT = ai << (uint(fS) % 64)
	if guarded && uint64(fT+517104) >= m.MaxMem || !guarded && uint64(fT+517104)|(m.MemSize.Load()-uint64(fT+517104+4)) >= 1<<48 {
		panic(oob{})
	}
	Iu = int64(*(*uint32)(unsafe.Add(a, uint64(fT+517104))))
	lj = J + Iu
	if guarded && uint64(lj) >= m.MaxMem || !guarded && uint64(lj)|(m.MemSize.Load()-uint64(lj+4)) >= 1<<48 {
		panic(oob{})
	}
	NZ = *(*int32)(unsafe.Add(a, uint64(lj)))
	if !guarded && uint64(y+4)|(m.MemSize.Load()-uint64(y+4+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(y+4))) = NZ
	if !guarded && uint64(fT+517136)|(m.MemSize.Load()-uint64(fT+517136+4)) >= 1<<48 {
		panic(oob{})
	}
	Iv = int64(*(*int32)(unsafe.Add(a, uint64(fT+517136))))
	nm = lj - Iv
	goto j9
ka:
	if guarded {
		if uint64(cK) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(eG) >= m.MaxMem {
			panic(oob{})
		}
	}
	lk = eG
	ll = cK
kw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(ll)|(m.MemSize.Load()-uint64(ll+8)) >= 1<<48 {
		panic(oob{})
	}
	Ix = *(*int64)(unsafe.Add(a, uint64(ll)))
	if !guarded && uint64(lk)|(m.MemSize.Load()-uint64(lk+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(lk))) = Ix
	yh = 8
	yi = lk + yh
	if uint64(yi) < uint64(yf) {
		lk = yi
		ll = ll + yh
		goto kw
	}
	bw = dw
	goto n
jr:
	*(*int64)(unsafe.Add(a, uint64(c)+184)) = iQ
	B4 = *(*int32)(unsafe.Add(a, uint64(c)+88))
	*(*int32)(unsafe.Add(a, uint64(c)+88)) = B4 + mo
	IV = *(*int64)(unsafe.Add(a, uint64(c)+80))
	yu = base.I64_extend_i32_u(B3) + int64(uint64(IV<<(uint(base.I64_extend_i32_u(B4))%64))>>(uint(base.I64_extend_i32_u(0-mo))%64))
	goto jy
js:
	if n2 != 0 {
		goto kx
	}
	yo = iQ
ky:
	if n2 != 0 {
		goto kz
	}
	yp = lm
kA:
	bx = yo
	pN = pL
	nn = yp
	goto jz
kx:
	yo = lm
	goto ky
kz:
	yp = iQ
	goto kA
jt:
	yq = lm - 1
	if yq == 0 {
		goto kB
	}
	yr = yq
kC:
	yt = yr
	goto jx
kB:
	yr = -1
	goto kC
ju:
	pM = -1
	goto jv
jA:
	B6 = *(*int32)(unsafe.Add(a, uint64(c)+88))
	*(*int32)(unsafe.Add(a, uint64(c)+88)) = B6 + n0
	IX = *(*int64)(unsafe.Add(a, uint64(c)+80))
	eI = int64(uint64(IX<<(uint(base.I64_extend_i32_u(B6))%64))>>(uint(base.I64_extend_i32_u(0-n0))%64)) + yn
	goto jB
jC:
	*(*int64)(unsafe.Add(a, uint64(c)+96)) = 517088
	goto E
jD:
	*(*int32)(unsafe.Add(a, uint64(c)+88)) = mp & 7
	ln = iS - base.I64_extend_i32_u(int32(uint32(mp)>>3))
	*(*int64)(unsafe.Add(a, uint64(c)+96)) = ln
	if guarded && uint64(ln) >= m.MaxMem || !guarded && uint64(ln)|(m.MemSize.Load()-uint64(ln+8)) >= 1<<48 {
		panic(oob{})
	}
	IZ = *(*int64)(unsafe.Add(a, uint64(ln)))
	*(*int64)(unsafe.Add(a, uint64(c)+80)) = IZ
	goto E
jE:
	qY = base.I32_wrap_i64(iS - pO)
	goto jF
jG:
	B8 = *(*int32)(unsafe.Add(a, uint64(c)+88))
	*(*int32)(unsafe.Add(a, uint64(c)+88)) = B8 + n1
	I1 = *(*int64)(unsafe.Add(a, uint64(c)+80))
	fU = int64(uint64(I1<<(uint(base.I64_extend_i32_u(B8))%64))>>(uint(base.I64_extend_i32_u(0-n1))%64)) + yx
	goto jH
jI:
	*(*int64)(unsafe.Add(a, uint64(c)+96)) = 517088
	goto F
jJ:
	*(*int32)(unsafe.Add(a, uint64(c)+88)) = ga & 7
	lp = iT - base.I64_extend_i32_u(int32(uint32(ga)>>3))
	*(*int64)(unsafe.Add(a, uint64(c)+96)) = lp
	if guarded && uint64(lp) >= m.MaxMem || !guarded && uint64(lp)|(m.MemSize.Load()-uint64(lp+8)) >= 1<<48 {
		panic(oob{})
	}
	I6 = *(*int64)(unsafe.Add(a, uint64(lp)))
	*(*int64)(unsafe.Add(a, uint64(c)+80)) = I6
	goto F
jK:
	q0 = base.I32_wrap_i64(iT - pQ)
	goto jL
a7:
	Jw = *(*int64)(unsafe.Add(a, uint64(c)+216))
	*(*int64)(unsafe.Add(a, uint64(c)+24)) = Jw
	Jx = *(*int64)(unsafe.Add(a, uint64(c)+208))
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = Jx
	Jy = *(*int64)(unsafe.Add(a, uint64(c)+200))
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = Jy
	m.StepsLeft = b - 1
	Jz = Fn8432(m, aC, ex, c+8, c+192, iJ, bg, ia, dq)
	a = m.M
	b = m.StepsLeft
	by = Jz
	goto q
jN:
	if uint64(eJ-ia) < uint64(bx) {
		goto kD
	}
	no = yC - bg
	pR = dq + no
	if uint64(pR+eI) <= uint64(dq) {
		goto kE
	}
	yD = 0
	yE = yD - no
	if yE != yD {
		goto kF
	}
kG:
	yF = no + eI
	*(*int64)(unsafe.Add(a, uint64(c)+208)) = yF
	z = eJ - no
	K = bg
	iW = yF
	goto jO
kD:
	as = -20
	goto d
kE:
	if eI == 0 {
		by = dA
		goto q
	}
	base.MemoryCopy64(m, eJ, pR, eI)
	by = dA
	goto q
kF:
	base.MemoryCopy64(m, eJ, pR, yE)
	goto kG
jP:
	if guarded && uint64(K) >= m.MaxMem || !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+8)) >= 1<<48 {
		panic(oob{})
	}
	Jg = *(*int64)(unsafe.Add(a, uint64(K)))
	if !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+16)) >= 1<<48 {
		panic(oob{})
	}
	Jh = *(*int64)(unsafe.Add(a, uint64(K)+8))
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(z)+8)) = Jh
	*(*int64)(unsafe.Add(a, uint64(z))) = Jg
	if iW < 17 {
		by = dA
		goto q
	}
	if guarded {
		if uint64(K+32)+uint64(_consts[10]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(z+16) >= m.MaxMem {
			panic(oob{})
		}
	}
	cP = z + 16
	cQ = K + 32
kH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yG = 16
	iX = cQ - yG
	if !guarded && uint64(iX)|(m.MemSize.Load()-uint64(iX+8)) >= 1<<48 {
		panic(oob{})
	}
	Ji = *(*int64)(unsafe.Add(a, uint64(iX)))
	if !guarded && uint64(iX)|(m.MemSize.Load()-uint64(iX+16)) >= 1<<48 {
		panic(oob{})
	}
	Jj = *(*int64)(unsafe.Add(a, uint64(iX)+8))
	if !guarded && uint64(cP)|(m.MemSize.Load()-uint64(cP+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cP)+8)) = Jj
	*(*int64)(unsafe.Add(a, uint64(cP))) = Ji
	if guarded && uint64(cQ) >= m.MaxMem || !guarded && uint64(cQ)|(m.MemSize.Load()-uint64(cQ+8)) >= 1<<48 {
		panic(oob{})
	}
	Jk = *(*int64)(unsafe.Add(a, uint64(cQ)))
	if !guarded && uint64(cQ)|(m.MemSize.Load()-uint64(cQ+16)) >= 1<<48 {
		panic(oob{})
	}
	Jl = *(*int64)(unsafe.Add(a, uint64(cQ)+8))
	if !guarded && uint64(cP+24)|(m.MemSize.Load()-uint64(cP+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cP+24))) = Jl
	*(*int64)(unsafe.Add(a, uint64(cP+yG))) = Jk
	yH = 32
	yI = cP + yH
	if uint64(yI) < uint64(z+iW) {
		cP = yI
		cQ = cQ + yH
		goto kH
	}
	by = dA
	goto q
jQ:
	if guarded && uint64(K) >= m.MaxMem || !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+1)) >= 1<<48 {
		panic(oob{})
	}
	N1 = int32(*(*uint8)(unsafe.Add(a, uint64(K))))
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(z))) = uint8(N1)
	iY = 1
	if !guarded && uint64(K+iY)|(m.MemSize.Load()-uint64(K+iY+1)) >= 1<<48 {
		panic(oob{})
	}
	N2 = int32(*(*uint8)(unsafe.Add(a, uint64(K+iY))))
	if !guarded && uint64(z+iY)|(m.MemSize.Load()-uint64(z+iY+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(z+iY))) = uint8(N2)
	fV = 2
	if !guarded && uint64(K+fV)|(m.MemSize.Load()-uint64(K+fV+1)) >= 1<<48 {
		panic(oob{})
	}
	N3 = int32(*(*uint8)(unsafe.Add(a, uint64(K+fV))))
	if !guarded && uint64(z+fV)|(m.MemSize.Load()-uint64(z+fV+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(z+fV))) = uint8(N3)
	iZ = 3
	if !guarded && uint64(K+iZ)|(m.MemSize.Load()-uint64(K+iZ+1)) >= 1<<48 {
		panic(oob{})
	}
	N4 = int32(*(*uint8)(unsafe.Add(a, uint64(K+iZ))))
	if !guarded && uint64(z+iZ)|(m.MemSize.Load()-uint64(z+iZ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(z+iZ))) = uint8(N4)
	fW = bx << (uint(fV) % 64)
	if guarded && uint64(fW+517104) >= m.MaxMem || !guarded && uint64(fW+517104)|(m.MemSize.Load()-uint64(fW+517104+4)) >= 1<<48 {
		panic(oob{})
	}
	Jm = int64(*(*uint32)(unsafe.Add(a, uint64(fW+517104))))
	ls = K + Jm
	if guarded && uint64(ls) >= m.MaxMem || !guarded && uint64(ls)|(m.MemSize.Load()-uint64(ls+4)) >= 1<<48 {
		panic(oob{})
	}
	N5 = *(*int32)(unsafe.Add(a, uint64(ls)))
	if !guarded && uint64(z+4)|(m.MemSize.Load()-uint64(z+4+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(z+4))) = N5
	if !guarded && uint64(fW+517136)|(m.MemSize.Load()-uint64(fW+517136+4)) >= 1<<48 {
		panic(oob{})
	}
	Jn = int64(*(*int32)(unsafe.Add(a, uint64(fW+517136))))
	np = ls - Jn
	goto jR
jS:
	if guarded {
		if uint64(cR) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(eK) >= m.MaxMem {
			panic(oob{})
		}
	}
	lt = eK
	lu = cR
kI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(lu)|(m.MemSize.Load()-uint64(lu+8)) >= 1<<48 {
		panic(oob{})
	}
	Jp = *(*int64)(unsafe.Add(a, uint64(lu)))
	if !guarded && uint64(lt)|(m.MemSize.Load()-uint64(lt+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(lt))) = Jp
	yL = 8
	yM = lt + yL
	if uint64(yM) < uint64(yJ) {
		lt = yM
		lu = lu + yL
		goto kI
	}
	by = dA
	goto q
jg:
	as = -20
	goto d
ip:
	nr = pX - nq
	if uint64(ex-i1) < uint64(nr) {
		goto kJ
	}
	if i1 == 0 {
		goto kK
	}
	if nr != 0 {
		goto kL
	}
kM:
	yS = i1 + nr
kN:
	*(*int32)(unsafe.Add(a, uint64(l0+30360))) = 0
	pY = l0 + 30364
	lv = yS
	yT = l0 + 95900
	goto iq
kJ:
	as = -70
	goto d
kK:
	yS = 0
	goto kN
kL:
	base.MemoryCopy64(m, i1, nq, nr)
	goto kM
ir:
	as = -70
	goto d
is:
	yU = 0
	goto iv
it:
	base.MemoryCopy64(m, lv, pY, ns)
	goto iu
bR:
	JE = *(*int64)(unsafe.Add(a, uint64(l0+30344)))
	nt = JE
	goto bU
bS:
	yW = l2
	goto bT
bV:
	p1 = *(*int64)(unsafe.Add(a, uint64(l0+29912)))
	yX = *(*int64)(unsafe.Add(a, uint64(l0+29904)))
	if guarded && uint64(l0+29896) >= m.MaxMem || !guarded && uint64(l0+29896)|(m.MemSize.Load()-uint64(l0+29896+8)) >= 1<<48 {
		panic(oob{})
	}
	nu = *(*int64)(unsafe.Add(a, uint64(l0+29896)))
	base.MemoryFill64(m, f+32, int32(0), int64(88))
	*(*int32)(unsafe.Add(a, uint64(l0+30004))) = 1
	if guarded && uint64(l0+26684) >= m.MaxMem || !guarded && uint64(l0+26684)|(m.MemSize.Load()-uint64(l0+26684+4)) >= 1<<48 {
		panic(oob{})
	}
	yY = int64(*(*uint32)(unsafe.Add(a, uint64(l0+26684))))
	*(*int64)(unsafe.Add(a, uint64(f)+120)) = yY
	yZ = int64(*(*uint32)(unsafe.Add(a, uint64(l0+26688))))
	*(*int64)(unsafe.Add(a, uint64(f)+128)) = yZ
	y0 = int64(*(*uint32)(unsafe.Add(a, uint64(l0+26692))))
	*(*int64)(unsafe.Add(a, uint64(f)+136)) = y0
	fX = -20
	if B == 0 {
		c2 = fX
		goto k
	}
	*(*int64)(unsafe.Add(a, uint64(f)+56)) = e
	y1 = 8
	nv = e + y1
	*(*int64)(unsafe.Add(a, uint64(f)+64)) = nv
	if uint64(y1) <= uint64(B) {
		goto kO
	}
	*(*int64)(unsafe.Add(a, uint64(f)+48)) = e
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+1)) >= 1<<48 {
		panic(oob{})
	}
	eL = int64(*(*uint8)(unsafe.Add(a, uint64(e))))
	*(*int64)(unsafe.Add(a, uint64(f)+32)) = eL
	y3 = B - 2
	if uint64(y3) <= 5 {
		goto kP
	}
	za = eL
kQ:
	if guarded && uint64(e+B-1) >= m.MaxMem || !guarded && uint64(e+B-1)|(m.MemSize.Load()-uint64(e+B-1+1)) >= 1<<48 {
		panic(oob{})
	}
	Cf = int32(*(*uint8)(unsafe.Add(a, uint64(e+B-1))))
	if Cf == 0 {
		c2 = fX
		goto k
	}
	Cg = base.I32_clz(Cf) - base.I32_wrap_i64(B)<<3 + 41
	*(*int32)(unsafe.Add(a, uint64(f)+40)) = Cg
	nw = za
	fY = e
	Ch = Cg
kR:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	lw = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(lw+4) >= m.MaxMem || !guarded && uint64(lw+4)|(m.MemSize.Load()-uint64(lw+4+4)) >= 1<<48 {
		panic(oob{})
	}
	mq = *(*int32)(unsafe.Add(a, uint64(lw+4)))
	dN = mq + Ch
	*(*int32)(unsafe.Add(a, uint64(f)+40)) = dN
	if guarded && uint64(base.I64_extend_i32_u(mq)<<2+516960) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(mq)<<2+516960)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(mq)<<2+516960+4)) >= 1<<48 {
		panic(oob{})
	}
	JM = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(mq)<<2+516960))))
	*(*int64)(unsafe.Add(a, uint64(f)+72)) = JM & int64(uint64(nw)>>(uint(base.I64_extend_i32_u(0-dN))%64))
	if 65 <= uint32(dN) {
		goto kS
	}
	if uint64(nv) <= uint64(fY) {
		goto kT
	}
	if fY == e {
		goto kU
	}
	Cj = int32(uint32(dN) >> 3)
	if uint64(fY-base.I64_extend_i32_u(Cj)) < uint64(e) {
		goto kV
	}
	q1 = Cj
kW:
	Ck = dN - q1<<3
	*(*int32)(unsafe.Add(a, uint64(f)+40)) = Ck
	i4 = fY - base.I64_extend_i32_u(q1)
	*(*int64)(unsafe.Add(a, uint64(f)+48)) = i4
	if guarded && uint64(i4) >= m.MaxMem || !guarded && uint64(i4)|(m.MemSize.Load()-uint64(i4+8)) >= 1<<48 {
		panic(oob{})
	}
	zd = *(*int64)(unsafe.Add(a, uint64(i4)))
	*(*int64)(unsafe.Add(a, uint64(f)+32)) = zd
	i5 = zd
	n3 = Ck
	cU = i4
T:
	*(*int64)(unsafe.Add(a, uint64(f)+80)) = lw + 8
	lx = *(*int64)(unsafe.Add(a, uint64(l0+16)))
	if guarded && uint64(lx+4) >= m.MaxMem || !guarded && uint64(lx+4)|(m.MemSize.Load()-uint64(lx+4+4)) >= 1<<48 {
		panic(oob{})
	}
	mr = *(*int32)(unsafe.Add(a, uint64(lx+4)))
	dO = mr + n3
	*(*int32)(unsafe.Add(a, uint64(f)+40)) = dO
	if guarded && uint64(base.I64_extend_i32_u(mr)<<2+516960) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(mr)<<2+516960)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(mr)<<2+516960+4)) >= 1<<48 {
		panic(oob{})
	}
	JN = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(mr)<<2+516960))))
	*(*int64)(unsafe.Add(a, uint64(f)+88)) = JN & int64(uint64(i5)>>(uint(base.I64_extend_i32_u(0-dO))%64))
	if 65 <= uint32(dO) {
		goto kX
	}
	if uint64(nv) <= uint64(cU) {
		goto kY
	}
	if e == cU {
		nx = i5
		n4 = dO
		dB = cU
		goto U
	}
	Cm = int32(uint32(dO) >> 3)
	if uint64(cU-base.I64_extend_i32_u(Cm)) < uint64(e) {
		goto kZ
	}
	q2 = Cm
k0:
	Cn = dO - q2<<3
	*(*int32)(unsafe.Add(a, uint64(f)+40)) = Cn
	i7 = cU - base.I64_extend_i32_u(q2)
	*(*int64)(unsafe.Add(a, uint64(f)+48)) = i7
	if guarded && uint64(i7) >= m.MaxMem || !guarded && uint64(i7)|(m.MemSize.Load()-uint64(i7+8)) >= 1<<48 {
		panic(oob{})
	}
	zg = *(*int64)(unsafe.Add(a, uint64(i7)))
	*(*int64)(unsafe.Add(a, uint64(f)+32)) = zg
	nx = zg
	n4 = Cn
	dB = i7
U:
	zh = 8
	*(*int64)(unsafe.Add(a, uint64(f)+96)) = lx + zh
	ly = *(*int64)(unsafe.Add(a, uint64(l0+zh)))
	if guarded && uint64(ly+4) >= m.MaxMem || !guarded && uint64(ly+4)|(m.MemSize.Load()-uint64(ly+4+4)) >= 1<<48 {
		panic(oob{})
	}
	ms = *(*int32)(unsafe.Add(a, uint64(ly+4)))
	gb = ms + n4
	*(*int32)(unsafe.Add(a, uint64(f)+40)) = gb
	if guarded && uint64(base.I64_extend_i32_u(ms)<<2+516960) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(ms)<<2+516960)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(ms)<<2+516960+4)) >= 1<<48 {
		panic(oob{})
	}
	JO = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(ms)<<2+516960))))
	*(*int64)(unsafe.Add(a, uint64(f)+104)) = JO & int64(uint64(nx)>>(uint(base.I64_extend_i32_u(0-gb))%64))
	if 65 <= uint32(gb) {
		goto k1
	}
	if uint64(nv) <= uint64(dB) {
		goto k2
	}
	if e == dB {
		goto V
	}
	Co = int32(uint32(gb) >> 3)
	if uint64(dB-base.I64_extend_i32_u(Co)) < uint64(e) {
		goto k3
	}
	q3 = Co
k4:
	*(*int32)(unsafe.Add(a, uint64(f)+40)) = gb - q3<<3
	lA = dB - base.I64_extend_i32_u(q3)
	*(*int64)(unsafe.Add(a, uint64(f)+48)) = lA
	if guarded && uint64(lA) >= m.MaxMem || !guarded && uint64(lA)|(m.MemSize.Load()-uint64(lA+8)) >= 1<<48 {
		panic(oob{})
	}
	JQ = *(*int64)(unsafe.Add(a, uint64(lA)))
	*(*int64)(unsafe.Add(a, uint64(f)+32)) = JQ
V:
	*(*int64)(unsafe.Add(a, uint64(f)+112)) = ly + 8
	aE = l1
	p3 = y0
	i8 = yZ
	lB = yY
	q4 = at
k5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	JR = *(*int64)(unsafe.Add(a, uint64(f)+112))
	JS = *(*int64)(unsafe.Add(a, uint64(f)+104))
	eM = 3
	bn = JR + JS<<(uint(eM)%64)
	dC = 2
	if guarded && uint64(bn+dC) >= m.MaxMem || !guarded && uint64(bn+dC)|(m.MemSize.Load()-uint64(bn+dC+1)) >= 1<<48 {
		panic(oob{})
	}
	n5 = int32(*(*uint8)(unsafe.Add(a, uint64(bn+dC))))
	JT = *(*int64)(unsafe.Add(a, uint64(f)+80))
	JU = *(*int64)(unsafe.Add(a, uint64(f)+72))
	aS = JT + JU<<(uint(eM)%64)
	if guarded && uint64(aS+dC) >= m.MaxMem || !guarded && uint64(aS+dC)|(m.MemSize.Load()-uint64(aS+dC+1)) >= 1<<48 {
		panic(oob{})
	}
	n6 = int32(*(*uint8)(unsafe.Add(a, uint64(aS+dC))))
	JV = *(*int64)(unsafe.Add(a, uint64(f)+96))
	JW = *(*int64)(unsafe.Add(a, uint64(f)+88))
	dD = JV + JW<<(uint(eM)%64)
	if guarded && uint64(dD) >= m.MaxMem || !guarded && uint64(dD)|(m.MemSize.Load()-uint64(dD+2)) >= 1<<48 {
		panic(oob{})
	}
	JX = int64(*(*uint16)(unsafe.Add(a, uint64(dD))))
	if guarded && uint64(bn) >= m.MaxMem || !guarded && uint64(bn)|(m.MemSize.Load()-uint64(bn+2)) >= 1<<48 {
		panic(oob{})
	}
	JY = int64(*(*uint16)(unsafe.Add(a, uint64(bn))))
	if guarded && uint64(aS) >= m.MaxMem || !guarded && uint64(aS)|(m.MemSize.Load()-uint64(aS+2)) >= 1<<48 {
		panic(oob{})
	}
	JZ = int64(*(*uint16)(unsafe.Add(a, uint64(aS))))
	dE = 4
	if !guarded && uint64(dD+dE)|(m.MemSize.Load()-uint64(dD+dE+4)) >= 1<<48 {
		panic(oob{})
	}
	Cp = *(*int32)(unsafe.Add(a, uint64(dD+dE)))
	if !guarded && uint64(bn+dE)|(m.MemSize.Load()-uint64(bn+dE+4)) >= 1<<48 {
		panic(oob{})
	}
	zi = int64(*(*uint32)(unsafe.Add(a, uint64(bn+dE))))
	mt = int32(*(*uint8)(unsafe.Add(a, uint64(dD+eM))))
	mu = int32(*(*uint8)(unsafe.Add(a, uint64(bn+eM))))
	if !guarded && uint64(aS+eM)|(m.MemSize.Load()-uint64(aS+eM+1)) >= 1<<48 {
		panic(oob{})
	}
	mv = int32(*(*uint8)(unsafe.Add(a, uint64(aS+eM))))
	if !guarded && uint64(aS+dE)|(m.MemSize.Load()-uint64(aS+dE+4)) >= 1<<48 {
		panic(oob{})
	}
	n7 = *(*int32)(unsafe.Add(a, uint64(aS+dE)))
	mw = int32(*(*uint8)(unsafe.Add(a, uint64(dD+dC))))
	if 2 <= uint32(mw) {
		goto k6
	}
	if mw == 0 {
		goto k7
	}
	Cr = *(*int32)(unsafe.Add(a, uint64(f)+40))
	*(*int32)(unsafe.Add(a, uint64(f)+40)) = Cr + 1
	J1 = *(*int64)(unsafe.Add(a, uint64(f)+32))
	i9 = base.I64_extend_i32_u(Cp+base.B2i32(n7 == 0)) + int64(uint64(J1<<(uint(base.I64_extend_i32_u(Cr))%64))>>63)
	if i9 == 3 {
		goto k8
	}
	if guarded && uint64(f+120+i9<<3) >= m.MaxMem || !guarded && uint64(f+120+i9<<3)|(m.MemSize.Load()-uint64(f+120+i9<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	zn = *(*int64)(unsafe.Add(a, uint64(f+120+i9<<3)))
	if zn == 0 {
		goto k9
	}
	p4 = zn
la:
	if i9 == 1 {
		zq = p3
		zr = p4
		goto lb
	}
	zo = p4
lc:
	*(*int64)(unsafe.Add(a, uint64(f)+136)) = i8
	zp = zo
ld:
	zq = i8
	zr = zp
lb:
	p5 = zq
	bA = zr
	ny = lB
le:
	*(*int64)(unsafe.Add(a, uint64(f)+120)) = bA
	*(*int64)(unsafe.Add(a, uint64(f)+128)) = ny
	if n5 != 0 {
		goto lf
	}
	eN = zi
lg:
	if uint32((mw+(n5+n6))&255) < 31 {
		goto G
	}
	mx = *(*int32)(unsafe.Add(a, uint64(f)+40))
	if 65 <= uint32(mx) {
		goto lh
	}
	ja = *(*int64)(unsafe.Add(a, uint64(f)+48))
	J3 = *(*int64)(unsafe.Add(a, uint64(f)+64))
	if uint64(J3) <= uint64(ja) {
		goto li
	}
	p6 = *(*int64)(unsafe.Add(a, uint64(f)+56))
	if ja == p6 {
		goto G
	}
	Ct = int32(uint32(mx) >> 3)
	if uint64(ja-base.I64_extend_i32_u(Ct)) < uint64(p6) {
		goto lj
	}
	q5 = Ct
lk:
	*(*int32)(unsafe.Add(a, uint64(f)+40)) = mx - q5<<3
	lD = ja - base.I64_extend_i32_u(q5)
	*(*int64)(unsafe.Add(a, uint64(f)+48)) = lD
	if guarded && uint64(lD) >= m.MaxMem || !guarded && uint64(lD)|(m.MemSize.Load()-uint64(lD+8)) >= 1<<48 {
		panic(oob{})
	}
	J5 = *(*int64)(unsafe.Add(a, uint64(lD)))
	*(*int64)(unsafe.Add(a, uint64(f)+32)) = J5
G:
	zs = base.I64_extend_i32_u(n7)
	if n6 != 0 {
		goto ll
	}
	fZ = zs
lm:
	if q4 == 1 {
		goto H
	}
	N9 = *(*int32)(unsafe.Add(a, uint64(f)+40))
	Cv = N9 + mv
	Cw = Cv + mu
	gc = Cw + mt
	*(*int32)(unsafe.Add(a, uint64(f)+40)) = gc
	bo = 2
	bp = 516960
	if guarded && uint64(base.I64_extend_i32_u(mv)<<(uint(bo)%64)+bp) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(mv)<<(uint(bo)%64)+bp)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(mv)<<(uint(bo)%64)+bp+4)) >= 1<<48 {
		panic(oob{})
	}
	J7 = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(mv)<<(uint(bo)%64)+bp))))
	p7 = *(*int64)(unsafe.Add(a, uint64(f)+32))
	q6 = 0
	*(*int64)(unsafe.Add(a, uint64(f)+72)) = J7&int64(uint64(p7)>>(uint(base.I64_extend_i32_u(q6-Cv))%64)) + JZ
	if guarded && uint64(base.I64_extend_i32_u(mu)<<(uint(bo)%64)+bp) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(mu)<<(uint(bo)%64)+bp)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(mu)<<(uint(bo)%64)+bp+4)) >= 1<<48 {
		panic(oob{})
	}
	J8 = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(mu)<<(uint(bo)%64)+bp))))
	*(*int64)(unsafe.Add(a, uint64(f)+104)) = J8&int64(uint64(p7)>>(uint(base.I64_extend_i32_u(q6-Cw))%64)) + JY
	if guarded && uint64(base.I64_extend_i32_u(mt)<<(uint(bo)%64)+bp) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(mt)<<(uint(bo)%64)+bp)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(mt)<<(uint(bo)%64)+bp+4)) >= 1<<48 {
		panic(oob{})
	}
	J9 = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(mt)<<(uint(bo)%64)+bp))))
	*(*int64)(unsafe.Add(a, uint64(f)+88)) = J9&int64(uint64(p7)>>(uint(base.I64_extend_i32_u(q6-gc))%64)) + JX
	if 65 <= uint32(gc) {
		goto ln
	}
	jb = *(*int64)(unsafe.Add(a, uint64(f)+48))
	Ka = *(*int64)(unsafe.Add(a, uint64(f)+64))
	if uint64(Ka) <= uint64(jb) {
		goto lo
	}
	p8 = *(*int64)(unsafe.Add(a, uint64(f)+56))
	if jb == p8 {
		goto H
	}
	Cx = int32(uint32(gc) >> 3)
	if uint64(jb-base.I64_extend_i32_u(Cx)) < uint64(p8) {
		goto lp
	}
	q7 = Cx
lq:
	*(*int32)(unsafe.Add(a, uint64(f)+40)) = gc - q7<<3
	lF = jb - base.I64_extend_i32_u(q7)
	*(*int64)(unsafe.Add(a, uint64(f)+48)) = lF
	if guarded && uint64(lF) >= m.MaxMem || !guarded && uint64(lF)|(m.MemSize.Load()-uint64(lF+8)) >= 1<<48 {
		panic(oob{})
	}
	Kc = *(*int64)(unsafe.Add(a, uint64(lF)))
	*(*int64)(unsafe.Add(a, uint64(f)+32)) = Kc
H:
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+160)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f)+152)) = fZ
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+168)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f)+160)) = eN
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+176)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f)+168)) = bA
	aF = *(*int64)(unsafe.Add(a, uint64(f)+144))
	zt = aF + fZ
	if uint64(p0) < uint64(zt) {
		goto bc
	}
	dF = fZ + eN
	if uint64(nt-32) < uint64(aE+dF) {
		goto bc
	}
	eO = aE + fZ
	if guarded && uint64(aF) >= m.MaxMem || !guarded && uint64(aF)|(m.MemSize.Load()-uint64(aF+8)) >= 1<<48 {
		panic(oob{})
	}
	Kd = *(*int64)(unsafe.Add(a, uint64(aF)))
	if !guarded && uint64(aF)|(m.MemSize.Load()-uint64(aF+16)) >= 1<<48 {
		panic(oob{})
	}
	Ke = *(*int64)(unsafe.Add(a, uint64(aF)+8))
	if guarded && uint64(aE) >= m.MaxMem || !guarded && uint64(aE)|(m.MemSize.Load()-uint64(aE+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aE)+8)) = Ke
	*(*int64)(unsafe.Add(a, uint64(aE))) = Kd
	if uint64(fZ) <= 16 {
		goto bd
	}
	lG = 16
	if !guarded && uint64(aF+lG)|(m.MemSize.Load()-uint64(aF+lG+8)) >= 1<<48 {
		panic(oob{})
	}
	Kf = *(*int64)(unsafe.Add(a, uint64(aF+lG)))
	jc = 24
	if !guarded && uint64(aF+jc)|(m.MemSize.Load()-uint64(aF+jc+8)) >= 1<<48 {
		panic(oob{})
	}
	Kg = *(*int64)(unsafe.Add(a, uint64(aF+jc)))
	if !guarded && uint64(aE+jc)|(m.MemSize.Load()-uint64(aE+jc+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aE+jc))) = Kg
	*(*int64)(unsafe.Add(a, uint64(aE+lG))) = Kf
	if fZ-lG < 17 {
		goto bd
	}
	if guarded {
		if uint64(aF+48)+uint64(_consts[10]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(aE+32) >= m.MaxMem {
			panic(oob{})
		}
	}
	cV = aF + 48
	cW = aE + 32
lr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zu = 16
	jd = cV - zu
	if !guarded && uint64(jd)|(m.MemSize.Load()-uint64(jd+8)) >= 1<<48 {
		panic(oob{})
	}
	Kh = *(*int64)(unsafe.Add(a, uint64(jd)))
	if !guarded && uint64(jd)|(m.MemSize.Load()-uint64(jd+16)) >= 1<<48 {
		panic(oob{})
	}
	Ki = *(*int64)(unsafe.Add(a, uint64(jd)+8))
	if !guarded && uint64(cW)|(m.MemSize.Load()-uint64(cW+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cW)+8)) = Ki
	*(*int64)(unsafe.Add(a, uint64(cW))) = Kh
	if guarded && uint64(cV) >= m.MaxMem || !guarded && uint64(cV)|(m.MemSize.Load()-uint64(cV+8)) >= 1<<48 {
		panic(oob{})
	}
	Kj = *(*int64)(unsafe.Add(a, uint64(cV)))
	if !guarded && uint64(cV)|(m.MemSize.Load()-uint64(cV+16)) >= 1<<48 {
		panic(oob{})
	}
	Kk = *(*int64)(unsafe.Add(a, uint64(cV)+8))
	if !guarded && uint64(cW+24)|(m.MemSize.Load()-uint64(cW+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cW+24))) = Kk
	*(*int64)(unsafe.Add(a, uint64(cW+zu))) = Kj
	zv = 32
	zw = cW + zv
	if uint64(zw) < uint64(eO) {
		cV = cV + zv
		cW = zw
		goto lr
	}
bd:
	zx = eO - bA
	*(*int64)(unsafe.Add(a, uint64(f)+144)) = zt
	if uint64(eO-nu) < uint64(bA) {
		goto ls
	}
	A = eO
	L = zx
	je = eN
lt:
	if 16 <= uint64(bA) {
		goto lu
	}
	if uint64(bA) <= 7 {
		goto lv
	}
	if guarded && uint64(L) >= m.MaxMem || !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+8)) >= 1<<48 {
		panic(oob{})
	}
	Kt = *(*int64)(unsafe.Add(a, uint64(L)))
	if guarded && uint64(A) >= m.MaxMem || !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(A))) = Kt
	nA = L
lw:
	if uint64(je) < 9 {
		bB = dF
		goto r
	}
	zE = A + je
	zF = 8
	eP = A + zF
	cZ = nA + zF
	if eP-cZ <= 15 {
		goto lx
	}
	if guarded && uint64(cZ) >= m.MaxMem || !guarded && uint64(cZ)|(m.MemSize.Load()-uint64(cZ+8)) >= 1<<48 {
		panic(oob{})
	}
	Kv = *(*int64)(unsafe.Add(a, uint64(cZ)))
	if !guarded && uint64(cZ)|(m.MemSize.Load()-uint64(cZ+16)) >= 1<<48 {
		panic(oob{})
	}
	Kw = *(*int64)(unsafe.Add(a, uint64(cZ)+8))
	if guarded && uint64(eP) >= m.MaxMem || !guarded && uint64(eP)|(m.MemSize.Load()-uint64(eP+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(eP)+8)) = Kw
	*(*int64)(unsafe.Add(a, uint64(eP))) = Kv
	if je-8 < 17 {
		bB = dF
		goto r
	}
	if guarded {
		if uint64(nA+40)+uint64(_consts[10]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(A+24) >= m.MaxMem {
			panic(oob{})
		}
	}
	c0 = A + 24
	c1 = nA + 40
ly:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zI = 16
	ji = c1 - zI
	if !guarded && uint64(ji)|(m.MemSize.Load()-uint64(ji+8)) >= 1<<48 {
		panic(oob{})
	}
	Kx = *(*int64)(unsafe.Add(a, uint64(ji)))
	if !guarded && uint64(ji)|(m.MemSize.Load()-uint64(ji+16)) >= 1<<48 {
		panic(oob{})
	}
	Ky = *(*int64)(unsafe.Add(a, uint64(ji)+8))
	if !guarded && uint64(c0)|(m.MemSize.Load()-uint64(c0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c0)+8)) = Ky
	*(*int64)(unsafe.Add(a, uint64(c0))) = Kx
	if guarded && uint64(c1) >= m.MaxMem || !guarded && uint64(c1)|(m.MemSize.Load()-uint64(c1+8)) >= 1<<48 {
		panic(oob{})
	}
	Kz = *(*int64)(unsafe.Add(a, uint64(c1)))
	if !guarded && uint64(c1)|(m.MemSize.Load()-uint64(c1+16)) >= 1<<48 {
		panic(oob{})
	}
	KA = *(*int64)(unsafe.Add(a, uint64(c1)+8))
	if !guarded && uint64(c0+24)|(m.MemSize.Load()-uint64(c0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c0+24))) = KA
	*(*int64)(unsafe.Add(a, uint64(c0+zI))) = Kz
	zJ = 32
	zK = c0 + zJ
	if uint64(zK) < uint64(zE) {
		c0 = zK
		c1 = c1 + zJ
		goto ly
	}
	bB = dF
r:
	if 18446744073709551496 < uint64(bB) {
		goto lz
	}
	zL = aE + bB
	Cy = q4 - 1
	if Cy != 0 {
		aE = zL
		p3 = p5
		i8 = ny
		lB = bA
		q4 = Cy
		goto k5
	}
	KF = *(*int64)(unsafe.Add(a, uint64(f)+48))
	KG = *(*int64)(unsafe.Add(a, uint64(f)+56))
	if KF != KG {
		c2 = fX
		goto k
	}
	Of = *(*int32)(unsafe.Add(a, uint64(f)+40))
	if Of != 64 {
		c2 = fX
		goto k
	}
	*(*uint32)(unsafe.Add(a, uint64(l0+26692))) = uint32(p5)
	*(*uint32)(unsafe.Add(a, uint64(l0+26688))) = uint32(ny)
	*(*uint32)(unsafe.Add(a, uint64(l0+26684))) = uint32(bA)
	KH = *(*int64)(unsafe.Add(a, uint64(f)+144))
	lK = zL
	qa = KH
	goto bW
kO:
	i2 = e + B - 8
	*(*int64)(unsafe.Add(a, uint64(f)+48)) = i2
	if guarded && uint64(i2) >= m.MaxMem || !guarded && uint64(i2)|(m.MemSize.Load()-uint64(i2+8)) >= 1<<48 {
		panic(oob{})
	}
	p2 = *(*int64)(unsafe.Add(a, uint64(i2)))
	*(*int64)(unsafe.Add(a, uint64(f)+32)) = p2
	y2 = int64(uint64(p2) >> 56)
	if y2 == 0 {
		c2 = fX
		goto k
	}
	Ce = 8 - (base.I32_clz(base.I32_wrap_i64(y2)) ^ 31)
	*(*int32)(unsafe.Add(a, uint64(f)+40)) = Ce
	if uint64(B) <= 18446744073709551496 {
		nw = p2
		fY = i2
		Ch = Ce
		goto kR
	}
	c2 = fX
	goto k
kP:
	switch base.I32_wrap_i64(y3) - 1 {
	case 0:
		y7 = eL
		goto be
	case 1:
		y6 = eL
		goto bf
	case 2:
		y5 = eL
		goto bg
	case 3:
		y4 = eL
		goto bh
	case 4:
		goto lA
	default:
		y8 = eL
	}
lB:
	if !guarded && uint64(e+1)|(m.MemSize.Load()-uint64(e+1+1)) >= 1<<48 {
		panic(oob{})
	}
	JL = int64(*(*uint8)(unsafe.Add(a, uint64(e+1))))
	y9 = JL<<8 + y8
	*(*int64)(unsafe.Add(a, uint64(f)+32)) = y9
	za = y9
	goto kQ
be:
	if !guarded && uint64(e+2)|(m.MemSize.Load()-uint64(e+2+1)) >= 1<<48 {
		panic(oob{})
	}
	JK = int64(*(*uint8)(unsafe.Add(a, uint64(e+2))))
	y8 = JK<<16 + y7
	goto lB
bf:
	if !guarded && uint64(e+3)|(m.MemSize.Load()-uint64(e+3+1)) >= 1<<48 {
		panic(oob{})
	}
	JJ = int64(*(*uint8)(unsafe.Add(a, uint64(e+3))))
	y7 = JJ<<24 + y6
	goto be
bg:
	if !guarded && uint64(e+4)|(m.MemSize.Load()-uint64(e+4+1)) >= 1<<48 {
		panic(oob{})
	}
	JI = int64(*(*uint8)(unsafe.Add(a, uint64(e+4))))
	y6 = JI<<32 + y5
	goto bf
bh:
	if !guarded && uint64(e+5)|(m.MemSize.Load()-uint64(e+5+1)) >= 1<<48 {
		panic(oob{})
	}
	JH = int64(*(*uint8)(unsafe.Add(a, uint64(e+5))))
	y5 = JH<<40 + y4
	goto bg
lA:
	if !guarded && uint64(e+6)|(m.MemSize.Load()-uint64(e+6+1)) >= 1<<48 {
		panic(oob{})
	}
	JG = int64(*(*uint8)(unsafe.Add(a, uint64(e+6))))
	y4 = JG<<48 | eL
	goto bh
kS:
	zb = 517088
	*(*int64)(unsafe.Add(a, uint64(f)+48)) = zb
	i5 = nw
	n3 = dN
	cU = zb
	goto T
kT:
	Ci = dN & 7
	*(*int32)(unsafe.Add(a, uint64(f)+40)) = Ci
	i3 = fY - base.I64_extend_i32_u(int32(uint32(dN)>>3))
	*(*int64)(unsafe.Add(a, uint64(f)+48)) = i3
	if guarded && uint64(i3) >= m.MaxMem || !guarded && uint64(i3)|(m.MemSize.Load()-uint64(i3+8)) >= 1<<48 {
		panic(oob{})
	}
	zc = *(*int64)(unsafe.Add(a, uint64(i3)))
	*(*int64)(unsafe.Add(a, uint64(f)+32)) = zc
	i5 = zc
	n3 = Ci
	cU = i3
	goto T
kU:
	i5 = nw
	n3 = dN
	cU = e
	goto T
kV:
	q1 = base.I32_wrap_i64(fY - e)
	goto kW
kX:
	ze = 517088
	*(*int64)(unsafe.Add(a, uint64(f)+48)) = ze
	nx = i5
	n4 = dO
	dB = ze
	goto U
kY:
	Cl = dO & 7
	*(*int32)(unsafe.Add(a, uint64(f)+40)) = Cl
	i6 = cU - base.I64_extend_i32_u(int32(uint32(dO)>>3))
	*(*int64)(unsafe.Add(a, uint64(f)+48)) = i6
	if guarded && uint64(i6) >= m.MaxMem || !guarded && uint64(i6)|(m.MemSize.Load()-uint64(i6+8)) >= 1<<48 {
		panic(oob{})
	}
	zf = *(*int64)(unsafe.Add(a, uint64(i6)))
	*(*int64)(unsafe.Add(a, uint64(f)+32)) = zf
	nx = zf
	n4 = Cl
	dB = i6
	goto U
kZ:
	q2 = base.I32_wrap_i64(cU - e)
	goto k0
k1:
	*(*int64)(unsafe.Add(a, uint64(f)+48)) = 517088
	goto V
k2:
	*(*int32)(unsafe.Add(a, uint64(f)+40)) = gb & 7
	lz = dB - base.I64_extend_i32_u(int32(uint32(gb)>>3))
	*(*int64)(unsafe.Add(a, uint64(f)+48)) = lz
	if guarded && uint64(lz) >= m.MaxMem || !guarded && uint64(lz)|(m.MemSize.Load()-uint64(lz+8)) >= 1<<48 {
		panic(oob{})
	}
	JP = *(*int64)(unsafe.Add(a, uint64(lz)))
	*(*int64)(unsafe.Add(a, uint64(f)+32)) = JP
	goto V
k3:
	q3 = base.I32_wrap_i64(dB - e)
	goto k4
k6:
	*(*int64)(unsafe.Add(a, uint64(f)+136)) = i8
	Cq = *(*int32)(unsafe.Add(a, uint64(f)+40))
	*(*int32)(unsafe.Add(a, uint64(f)+40)) = Cq + mw
	J0 = *(*int64)(unsafe.Add(a, uint64(f)+32))
	zp = base.I64_extend_i32_u(Cp) + int64(uint64(J0<<(uint(base.I64_extend_i32_u(Cq))%64))>>(uint(base.I64_extend_i32_u(0-mw))%64))
	goto ld
k7:
	if n7 != 0 {
		goto lC
	}
	zj = i8
lD:
	if n7 != 0 {
		goto lE
	}
	zk = lB
lF:
	p5 = p3
	bA = zj
	ny = zk
	goto le
lC:
	zj = lB
	goto lD
lE:
	zk = i8
	goto lF
k8:
	zl = lB - 1
	if zl == 0 {
		goto lG
	}
	zm = zl
lH:
	zo = zm
	goto lc
lG:
	zm = -1
	goto lH
k9:
	p4 = -1
	goto la
lf:
	Cs = *(*int32)(unsafe.Add(a, uint64(f)+40))
	*(*int32)(unsafe.Add(a, uint64(f)+40)) = Cs + n5
	J2 = *(*int64)(unsafe.Add(a, uint64(f)+32))
	eN = int64(uint64(J2<<(uint(base.I64_extend_i32_u(Cs))%64))>>(uint(base.I64_extend_i32_u(0-n5))%64)) + zi
	goto lg
lh:
	*(*int64)(unsafe.Add(a, uint64(f)+48)) = 517088
	goto G
li:
	*(*int32)(unsafe.Add(a, uint64(f)+40)) = mx & 7
	lC = ja - base.I64_extend_i32_u(int32(uint32(mx)>>3))
	*(*int64)(unsafe.Add(a, uint64(f)+48)) = lC
	if guarded && uint64(lC) >= m.MaxMem || !guarded && uint64(lC)|(m.MemSize.Load()-uint64(lC+8)) >= 1<<48 {
		panic(oob{})
	}
	J4 = *(*int64)(unsafe.Add(a, uint64(lC)))
	*(*int64)(unsafe.Add(a, uint64(f)+32)) = J4
	goto G
lj:
	q5 = base.I32_wrap_i64(ja - p6)
	goto lk
ll:
	Cu = *(*int32)(unsafe.Add(a, uint64(f)+40))
	*(*int32)(unsafe.Add(a, uint64(f)+40)) = Cu + n6
	J6 = *(*int64)(unsafe.Add(a, uint64(f)+32))
	fZ = int64(uint64(J6<<(uint(base.I64_extend_i32_u(Cu))%64))>>(uint(base.I64_extend_i32_u(0-n6))%64)) + zs
	goto lm
ln:
	*(*int64)(unsafe.Add(a, uint64(f)+48)) = 517088
	goto H
lo:
	*(*int32)(unsafe.Add(a, uint64(f)+40)) = gc & 7
	lE = jb - base.I64_extend_i32_u(int32(uint32(gc)>>3))
	*(*int64)(unsafe.Add(a, uint64(f)+48)) = lE
	if guarded && uint64(lE) >= m.MaxMem || !guarded && uint64(lE)|(m.MemSize.Load()-uint64(lE+8)) >= 1<<48 {
		panic(oob{})
	}
	Kb = *(*int64)(unsafe.Add(a, uint64(lE)))
	*(*int64)(unsafe.Add(a, uint64(f)+32)) = Kb
	goto H
lp:
	q7 = base.I32_wrap_i64(jb - p8)
	goto lq
bc:
	KB = *(*int64)(unsafe.Add(a, uint64(f)+168))
	*(*int64)(unsafe.Add(a, uint64(f)+24)) = KB
	KC = *(*int64)(unsafe.Add(a, uint64(f)+160))
	*(*int64)(unsafe.Add(a, uint64(f)+16)) = KC
	KD = *(*int64)(unsafe.Add(a, uint64(f)+152))
	*(*int64)(unsafe.Add(a, uint64(f)+8)) = KD
	m.StepsLeft = b - 1
	KE = Fn8432(m, aE, nt, f+8, f+144, p0, nu, yX, p1)
	a = m.M
	b = m.StepsLeft
	bB = KE
	goto r
ls:
	if uint64(eO-yX) < uint64(bA) {
		c2 = fX
		goto k
	}
	nz = zx - nu
	p9 = p1 + nz
	if uint64(p9+eN) <= uint64(p1) {
		goto lI
	}
	zy = 0
	zz = zy - nz
	if zz != zy {
		goto lJ
	}
lK:
	zA = nz + eN
	*(*int64)(unsafe.Add(a, uint64(f)+160)) = zA
	A = eO - nz
	L = nu
	je = zA
	goto lt
lI:
	if eN == 0 {
		bB = dF
		goto r
	}
	base.MemoryCopy64(m, eO, p9, eN)
	bB = dF
	goto r
lJ:
	base.MemoryCopy64(m, eO, p9, zz)
	goto lK
lu:
	if guarded && uint64(L) >= m.MaxMem || !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+8)) >= 1<<48 {
		panic(oob{})
	}
	Kl = *(*int64)(unsafe.Add(a, uint64(L)))
	if !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+16)) >= 1<<48 {
		panic(oob{})
	}
	Km = *(*int64)(unsafe.Add(a, uint64(L)+8))
	if guarded && uint64(A) >= m.MaxMem || !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(A)+8)) = Km
	*(*int64)(unsafe.Add(a, uint64(A))) = Kl
	if je < 17 {
		bB = dF
		goto r
	}
	if guarded {
		if uint64(L+32)+uint64(_consts[10]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(A+16) >= m.MaxMem {
			panic(oob{})
		}
	}
	cX = A + 16
	cY = L + 32
lL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zB = 16
	jf = cY - zB
	if !guarded && uint64(jf)|(m.MemSize.Load()-uint64(jf+8)) >= 1<<48 {
		panic(oob{})
	}
	Kn = *(*int64)(unsafe.Add(a, uint64(jf)))
	if !guarded && uint64(jf)|(m.MemSize.Load()-uint64(jf+16)) >= 1<<48 {
		panic(oob{})
	}
	Ko = *(*int64)(unsafe.Add(a, uint64(jf)+8))
	if !guarded && uint64(cX)|(m.MemSize.Load()-uint64(cX+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cX)+8)) = Ko
	*(*int64)(unsafe.Add(a, uint64(cX))) = Kn
	if guarded && uint64(cY) >= m.MaxMem || !guarded && uint64(cY)|(m.MemSize.Load()-uint64(cY+8)) >= 1<<48 {
		panic(oob{})
	}
	Kp = *(*int64)(unsafe.Add(a, uint64(cY)))
	if !guarded && uint64(cY)|(m.MemSize.Load()-uint64(cY+16)) >= 1<<48 {
		panic(oob{})
	}
	Kq = *(*int64)(unsafe.Add(a, uint64(cY)+8))
	if !guarded && uint64(cX+24)|(m.MemSize.Load()-uint64(cX+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cX+24))) = Kq
	*(*int64)(unsafe.Add(a, uint64(cX+zB))) = Kp
	zC = 32
	zD = cX + zC
	if uint64(zD) < uint64(A+je) {
		cX = zD
		cY = cY + zC
		goto lL
	}
	bB = dF
	goto r
lv:
	if guarded && uint64(L) >= m.MaxMem || !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+1)) >= 1<<48 {
		panic(oob{})
	}
	Oa = int32(*(*uint8)(unsafe.Add(a, uint64(L))))
	if guarded && uint64(A) >= m.MaxMem || !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(A))) = uint8(Oa)
	jg = 1
	if !guarded && uint64(L+jg)|(m.MemSize.Load()-uint64(L+jg+1)) >= 1<<48 {
		panic(oob{})
	}
	Ob = int32(*(*uint8)(unsafe.Add(a, uint64(L+jg))))
	if !guarded && uint64(A+jg)|(m.MemSize.Load()-uint64(A+jg+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(A+jg))) = uint8(Ob)
	f0 = 2
	if !guarded && uint64(L+f0)|(m.MemSize.Load()-uint64(L+f0+1)) >= 1<<48 {
		panic(oob{})
	}
	Oc = int32(*(*uint8)(unsafe.Add(a, uint64(L+f0))))
	if !guarded && uint64(A+f0)|(m.MemSize.Load()-uint64(A+f0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(A+f0))) = uint8(Oc)
	jh = 3
	if !guarded && uint64(L+jh)|(m.MemSize.Load()-uint64(L+jh+1)) >= 1<<48 {
		panic(oob{})
	}
	Od = int32(*(*uint8)(unsafe.Add(a, uint64(L+jh))))
	if !guarded && uint64(A+jh)|(m.MemSize.Load()-uint64(A+jh+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(A+jh))) = uint8(Od)
	f1 = bA << (uint(f0) % 64)
	if guarded && uint64(f1+517104) >= m.MaxMem || !guarded && uint64(f1+517104)|(m.MemSize.Load()-uint64(f1+517104+4)) >= 1<<48 {
		panic(oob{})
	}
	Kr = int64(*(*uint32)(unsafe.Add(a, uint64(f1+517104))))
	lH = L + Kr
	if guarded && uint64(lH) >= m.MaxMem || !guarded && uint64(lH)|(m.MemSize.Load()-uint64(lH+4)) >= 1<<48 {
		panic(oob{})
	}
	Oe = *(*int32)(unsafe.Add(a, uint64(lH)))
	if !guarded && uint64(A+4)|(m.MemSize.Load()-uint64(A+4+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(A+4))) = Oe
	if !guarded && uint64(f1+517136)|(m.MemSize.Load()-uint64(f1+517136+4)) >= 1<<48 {
		panic(oob{})
	}
	Ks = int64(*(*int32)(unsafe.Add(a, uint64(f1+517136))))
	nA = lH - Ks
	goto lw
lx:
	if guarded {
		if uint64(cZ) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(eP) >= m.MaxMem {
			panic(oob{})
		}
	}
	lI = eP
	lJ = cZ
lM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(lJ)|(m.MemSize.Load()-uint64(lJ+8)) >= 1<<48 {
		panic(oob{})
	}
	Ku = *(*int64)(unsafe.Add(a, uint64(lJ)))
	if !guarded && uint64(lI)|(m.MemSize.Load()-uint64(lI+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(lI))) = Ku
	zG = 8
	zH = lI + zG
	if uint64(zH) < uint64(zE) {
		lI = zH
		lJ = lJ + zG
		goto lM
	}
	bB = dF
	goto r
lz:
	c2 = bB
	goto k
bX:
	zM = 0
	goto b0
bY:
	base.MemoryCopy64(m, lK, qa, nB)
	goto bZ
}
func Fn12256(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, kq, tD, tE, cn, tF, tG, K5, tH, ew, tI, f, K6, kr, K7, K8 int64
	var gB, bR, K9, bm, gC, tJ, tK, La, Lb, Lc, gD, bS, Ld, Le, tL, Lf int64
	var tM, gE, Lg, gF, Lh, tN, gG, Li, gH, Lj, Lk, gI, bT, Ll, Lm, D int64
	var ex, Ln, Lo, Lp, tO, Lq, Lr, d, tP, od, tQ, tR, gJ, tS, Ls, e int64
	var tT, oe, tU, tV, gK, tW, Lt, Lu, gL, of, bU, Lv, ey, ks, kt, Lw int64
	var Lx, gM, ku, c, Ly, kv, Lz, tX, LA, LB, LC, kw, tY, LD, LE, LF int64
	var tZ, kx, t0, t1, t2, gN, t3, LG, LH, t4, gO, LI, gP, LJ, LK, t5 int64
	var LL, ky, t6, l, LM, x, LN, LO, t7, kz, t8, kA, t9, og, LP, LQ int64
	var ez, ua, ub, LR, LS, LT, eA, uc, ud, LU, LV, LW, eB, ue, uf, LX int64
	var ug, LY, uh, LZ, y, L0, L2, ui, gQ, uj, oh, uk, ul, gR, um, kB int64
	var L5, un, kC, gS, kD, kE, L6, Q, bV, gT, ab, cK, uo, oi, oj, at int64
	var gU, ok, up, uq, ol, ur, eC, gV, om, bW, us, ut, W, uu, L7, bX int64
	var uv, on, oo, au, gW, op, uw, ux, oq, uy, eD, gX, or, bY, uz, Z int64
	var gY, co, uA, os, ot, av, gZ, ou, uB, uC, ov, uD, eE, g0, ow, bZ int64
	var uE, L9, ac, uF, Ma, b0, uG, ox, oy, aw, g1, oz, uH, uI, oA, uJ int64
	var eF, g2, oB, b1, uK, ad, kF, cp, uL, oC, oD, ax, g3, oE, uM, uN int64
	var oF, uO, eG, g4, oG, b2, uP, g5, ae, cq, uQ, oH, oI, ay, g6, oJ int64
	var uR, uS, oK, uT, eH, g7, oL, b3, uU, uV, uW, Mb, Mc, uX, uY, Md int64
	var aW, uZ, b4, Me, Mf, oM, u0, u1, g8, u2, Mg, kG, Mh, u3, Mi, u4 int64
	var u5, g9, Mj, oN, Mk, cr, kH, u6, u7, u8, u9, Ml, va, Mm, aa, oO int64
	var cL, vb, Mn, vc, vd, oP, ve, vf, ha, vg, hb, hc, vh, oQ, vi, kI int64
	var Mo, Mp, hd, kJ, vj, vk, Mq, vl, kK, vm, Mr, cM, kL, vn, vo, vp int64
	var he, vq, Ms, E, kM, vr, dC, hf, Mt, kN, Mu, vs, eI, vt, oR, vu int64
	var kO, vv, eJ, eK, eL, eM, vw, vx, vy, vz, Mv, Mw, eN, vA, vB, Mx int64
	var My, Mz, eO, vC, vD, MA, vE, MB, vF, eP, vG, MC, vH, MD, P, eQ int64
	var kP, ME, oS, vI, vJ, hg, vK, eR, MF, kQ, MG, kR, vL, MH, cN, kS int64
	var vM, MI, oT, MJ, vN, b5, MK, vO, ML, MM, MN, az, oU, b6, MO, vP int64
	var oV, vQ, vR, hh, vS, MP, MQ, hi, kT, eS, vT, vU, eT, vV, MR, MS int64
	var a3, kU, kV, vW, vX, MT, vY, MU, I, kW, cO, MV, vZ, v0, oW, v1 int64
	var v2, hj, v3, dD, MW, v4, aR, cP, kX, v5, v6, v7, MX, v8, MY, F int64
	var bn, cQ, MZ, M0, v9, oX, wa, wb, hk, wc, cR, hl, kY, M1, wd, kZ int64
	var k0, k1, M2, M3, cs, M4, M5, k2, we, wf, M6, wg, M7, b7, oY, k3 int64
	var M8, oZ, wh, wi, hm, wj, k4, M9, Na, a4, o0, cS, Nb, wk, wl, o1 int64
	var wm, wn, hn, wo, k5, wp, wq, Nc, Nd, Ne, Nf, Ng, wr, Nh, ws, wt int64
	var wu, ho, Ni, o2, Nj, aS, o3, wv, ww, hp, wx, bo, wy, Nk, hq, wz int64
	var wA, Nl, wB, aT, cT, wC, Nm, hr, wD, Nn, ct, wE, No, wF, wG, wH int64
	var hs, Np, o4, Nq, b8, wI, dE, Nr, k6, k7, wJ, wK, wL, ht, wM, Ns int64
	var Nt, hu, a5, k8, Nu, Nv, hv, k9, Nw, la, Nx, wN, Ny, wO, lb, Nz int64
	var cU, NA, wP, wQ, lc, NB, wR, NC, ND, NE, wS, NF, NG, NH, NI, NJ int64
	var wT, NK, ld, NL, NM, NN, o5, NO, wU, NP, NQ, NR, le, wV, NS, NT int64
	var lf, NU, NV, hw, lg, NW, hx, NX, NY, bp, wW, cV, NZ, wX, wY, lh int64
	var wZ, w0, w1, hy, w2, o6, N0, o7, o8, N1, w3, w4, w5, hz, N2, o9 int64
	var N3, bC, li, w6, w7, w8, hA, w9, pa, N4, xa, xb, xc, hB, N5, pb int64
	var xd, N6, xe, xf, pc, xg, xh, hC, xi, xj, pd, N7, pe, xk, xl, xm int64
	var lj, xn, xo, N8, xp, lk, xq, N9, cW, ll, xr, xs, xt, hD, xu, Oa int64
	var T, cu, xv, Ob, hE, xw, xx, xy, hF, xz, lm, xA, xB, xC, hG, xD int64
	var eU, xE, Oc, hH, xF, Od, Oe, Of, Og, hI, Oh, xG, Oi, Oj, Ok, pf int64
	var Ol, O, a6, Om, xH, pg, xI, xJ, hJ, xK, xL, ph, xM, xN, hK, xO int64
	var On, hL, xP, Oo, Op, xQ, hM, xR, Oq, Or, Os, hN, Ot, xS, Ou, Ov int64
	var hO, a7, xT, xU, hP, xV, xW, Ow, xX, Ox, U, hQ, Oy, eV, pi, xY int64
	var xZ, x0, Oz, x1, OA, OB, x2, eW, OC, cX, x3, OD, pj, pk, x4, x5 int64
	var hR, OE, pl, OF, S, b9, x6, OG, eX, pm, x7, x8, x9, OH, ya, OI int64
	var OJ, OK, pn, hS, cY, yb, hT, OL, dF, yc, OM, po, eY, yd, cv, ye int64
	var hU, ln, dG, eZ, pp, yf, ON, OO, cZ, OP, yg, c0, OQ, pq, yh, lo int64
	var yi, OR, cw, yj, lp, OS, lq, lr, yk, yl, ym, hV, yn, ls, OT, pr int64
	var OU, yo, OV, lt, aF, yp, yq, yr, hW, ys, lu, yt, yu, yv, yw, yx int64
	var yy, ps, yz, dH, pt, yA, bq, yB, OW, hX, yC, yD, OX, OY, yE, yF int64
	var OZ, yG, dI, yH, yI, O0, pu, O1, af, e0, dJ, yJ, O2, hY, yK, lv int64
	var yL, yM, hZ, yN, pv, O3, yO, yP, yQ, O4, h0, yR, O5, O6, lw, O7 int64
	var O8, h1, O9, yS, Pa, yT, yU, Pb, h2, Pc, pw, Pd, Pe, ag, c1, e1 int64
	var yV, Pf, h3, yW, yX, yY, yZ, h4, y0, lx, bD, y1, px, aG, y2, py int64
	var y3, e2, y4, y5, Pg, pz, Ph, h5, y6, Pi, Pj, Pk, ly, Pl, h6, Pm int64
	var y7, Pn, Po, pA, h7, K, ak, cx, Pp, y8, y9, pB, za, zb, h8, zc int64
	var Pq, zd, Pr, ze, e3, h9, zf, Ps, ia, zg, Pt, Pu, Pv, pC, ib, c2 int64
	var zh, ic, Pw, dK, zi, Px, pD, e4, zj, cy, zk, id, lz, dL, e5, ah int64
	var zl, zm, zn, Py, zo, zp, Pz, lA, PA, zq, zr, PB, zs, zt, zu, PC int64
	var zv, zw, zx, PD, zy, zz, zA, PE, pE, PF, ie, PG, zB, PH, PI, n int64
	var B, cz, PJ, zC, zD, zE, pF, zF, zG, ig, zH, PK, br, zI, PL, pG int64
	var zJ, pH, aH, zK, pI, zL, e6, zM, pJ, zN, zO, e7, zP, zQ, e8, zR int64
	var zS, PM, ih, zT, PN, PO, zU, cA, lB, PP, zV, PQ, aA, ii, zW, zX int64
	var bE, zY, zZ, PR, z0, e9, PS, z1, ij, PT, z2, L, bF, PU, PV, dM int64
	var z3, PW, z4, lC, ik, an, z5, z6, z7, PX, PY, PZ, P0, P1, P2, pK int64
	var il, pL, dN, pM, im, pN, in, z8, P3, z9, P4, io, pO, Aa, P5, Ab int64
	var fa, P6, P7, P8, dO, bG, fb, Ac, fc, lD, lE, lF, lG, lH, lI, Ad int64
	var c3, Ae, ip, iq, bH, a8, Af, c4, Ag, Ah, lJ, lK, lL, lM, lN, lO int64
	var Ai, ca, aB, Aj, P9, pP, ir, c5, Ak, is, Qa, dP, Al, Qb, pQ, fd int64
	var Am, cB, An, it, lP, dQ, fe, cb, Ao, pR, lQ, pS, Qc, Qd, Qe, pT int64
	var z, c6, pU, Ap, Qf, Aq, lR, dR, Qg, iu, Ar, a9, As, lS, lT, At int64
	var Au, Av, Aw, Qh, Ax, Ay, lU, Az, ao, lV, c7, c8, lW, lX, lY, pV int64
	var AA, c9, lZ, l5, l6, AB, AC, Qi, iv, AD, dS, Qj, iw, AE, bs, Qk int64
	var Ql, ix, Qm, AF, Qn, l7, aI, AG, AH, AI, pW, Qo, Qp, Qq, l8, iy int64
	var pX, l9, iz, AJ, dT, AK, AL, AM, AN, Qr, AO, AP, iA, Qs, pY, Qt int64
	var aJ, pZ, AQ, p0, AR, AS, iB, AT, AU, p1, AV, AW, iC, AX, AY, p2 int64
	var p3, Qu, p4, AZ, A0, A1, Qv, Qw, Qx, Qy, Qz, A2, QA, A3, A4, p5 int64
	var A5, A6, iD, A7, QB, QC, p6, A8, QD, A9, QE, QF, bI, iE, ma, Ba int64
	var Bb, Bc, QG, Bd, QH, w, cC, da, QI, QJ, Be, p7, Bf, Bg, iF, Bh int64
	var mb, QK, QL, QM, QN, QO, QP, N, iG, Bi, Bj, Bk, bJ, iH, Bl, QQ int64
	var iI, ff, Bm, QR, mc, QS, p8, iJ, db, Bn, iK, QT, dU, Bo, QU, p9 int64
	var fg, Bp, cD, Bq, iL, md, dV, fh, aC, Br, qa, QV, Bs, dW, Bt, Bu int64
	var aX, Bv, qb, qc, iM, Bw, Bx, me, qd, By, mf, Bz, qe, R, H, fi int64
	var fj, mg, fk, fl, fm, dX, dc, QW, iN, QX, QY, iO, QZ, BA, BB, aK int64
	var Q0, mh, BC, Q1, aU, Q2, BD, dY, BE, BF, aY, BG, qf, qg, iP, BH int64
	var BI, Q3, BJ, dZ, BK, aD, Q4, BL, qh, BM, Q5, mi, Q6, iQ, Q7, BN int64
	var Q8, mj, d0, BO, Q9, BP, BQ, Ra, iR, BR, Rb, Rc, mk, Rd, Re, iS int64
	var Rf, BS, Rg, ai, Rh, cc, Ri, Rj, BT, ml, Rk, mm, Rl, mn, Rm, ba int64
	var bb, bc, bd, be, bf, bg, Rn, cd, qi, mo, Ro, qj, BU, BV, iT, BW int64
	var mp, Rp, Rq, bK, qk, iU, Rr, ql, BX, BY, iV, BZ, Rs, B0, Rt, B1 int64
	var Ru, aj, qm, ce, Rv, Rw, mq, B2, B3, B4, iW, B5, Rx, mr, Ry, B6 int64
	var qn, Rz, B7, B8, B9, iX, RA, qo, RB, X, d1, RC, Ca, RD, Cb, RE int64
	var aL, iY, qp, Cc, Cd, iZ, Ce, ms, RF, mt, fn, i0, Cf, Cg, Ch, RG int64
	var Ci, RH, aZ, i1, mu, RI, mv, fo, i2, Cj, Ck, RJ, aM, qq, i3, RK int64
	var qr, Cl, Cm, i4, Cn, Co, mw, RL, d2, RM, Cp, dd, Cq, RN, qs, RO int64
	var aV, qt, i5, RP, qu, Cr, Cs, i6, Ct, mx, my, Cu, RQ, Cv, i7, RR int64
	var RS, aE, qv, mz, Cw, Cx, Cy, i8, Cz, cE, CA, RT, CB, qw, RU, mA int64
	var a0, cF, CC, RV, CD, qx, RW, cG, qy, RX, CE, CF, CG, i9, RY, qz int64
	var aN, RZ, bL, qA, mB, CH, CI, ja, CJ, R0, ap, mC, R1, CK, de, mD int64
	var fp, CL, R2, CM, mE, R3, CN, fq, CO, qB, CP, mF, CQ, fr, fs, ft int64
	var fu, CR, CS, CT, qC, mG, CU, mH, R4, CV, R5, CW, fv, mI, CX, jb int64
	var R6, CY, fw, CZ, qD, C0, mJ, C1, fx, fy, fz, fA, C2, C3, C4, mK int64
	var R7, A, df, R8, R9, C5, dg, mL, fB, C6, Sa, C7, jc, C8, Sb, Sc int64
	var C9, Da, dh, qE, qF, qG, qH, mM, qI, qJ, qK, Db, qL, Dc, qM, Dd int64
	var De, jd, Df, Dg, qN, Dh, Di, Dj, Dk, Dl, Sd, Se, Dm, mN, mO, Sf int64
	var Dn, fC, Do, qO, Dp, mP, Dq, fD, fE, fF, fG, Dr, Ds, Dt, qP, Du int64
	var qQ, qR, mQ, mR, Sg, Dv, qS, Dw, Dx, je, Dy, d3, Sh, Dz, fH, mS int64
	var DA, jf, Si, DB, fI, DC, qT, DD, mT, DE, fJ, fK, fL, fM, DF, DG int64
	var DH, mU, fN, qU, DI, mV, DJ, jg, Sj, DK, fO, DL, qV, DM, mW, DN int64
	var fP, fQ, fR, fS, DO, DP, DQ, mX, mY, Sk, d4, G, Sl, Sm, DR, mZ int64
	var Sn, DS, qW, DT, DU, jh, DV, DW, So, DX, m0, Sp, m1, m2, DY, bt int64
	var di, Sq, Sr, fT, Ss, m3, St, DZ, m4, m5, m6, D0, bu, dj, Su, Sv int64
	var fU, Sw, m7, Sx, D1, m8, m9, na, D2, bv, dk, Sy, Sz, fV, SA, nb int64
	var SB, D3, nc, D4, SC, D5, SD, C, SE, SF, D6, nd, SG, D7, qX, D8 int64
	var D9, ji, Ea, qY, ne, Eb, Ec, jj, Ed, SH, SI, SJ, SK, SL, SM, qZ int64
	var Ee, dl, nf, fW, Ef, SN, Eg, jk, SO, q0, Eh, dm, ng, fX, Ei, SP int64
	var Ej, jl, SQ, q1, Ek, dn, nh, fY, El, SR, Em, jm, SS, ni, ST, SU int64
	var al, bM, q2, jn, SV, nj, SW, q3, En, Eo, jo, Ep, q4, jp, d5, Eq int64
	var SX, SY, nk, SZ, S0, Er, S1, nl, S2, d6, S3, Es, do, Et, S4, q5 int64
	var S5, aq, bN, q6, jq, S6, nm, S7, q7, Eu, Ev, jr, Ew, js, nn, Ex int64
	var S8, Ey, fZ, d7, Ez, S9, Ta, no, Tb, Tc, EA, Td, np, Te, Tf, bO int64
	var Tg, Th, nq, EB, EC, ED, Ti, EE, Tj, bh, q8, nr, Tk, q9, EF, EG int64
	var jt, EH, ns, Tl, k, p, j, q, v, r, nt, EI, Tm, Tn, bw, To int64
	var Tp, EJ, f0, EK, f1, EL, EM, EN, EO, EP, Tq, ra, Y, bx, ar, am int64
	var a1, Tr, nu, Ts, EQ, Tt, nv, nw, Tu, Tv, ju, nx, Tw, ER, Tx, ES int64
	var f2, f3, f4, rb, f5, ET, Ty, EU, f6, EV, Tz, EW, f7, TA, TB, jv int64
	var cf, TC, TD, EX, TE, EY, jw, TF, jx, TG, EZ, jy, TH, jz, TI, TJ int64
	var E0, jA, TK, jB, TL, E1, TM, TN, TO, E2, jC, TP, jD, TQ, TR, E3 int64
	var jE, TS, jF, TT, TU, jG, cg, TV, TW, E4, TX, E5, jH, TY, jI, TZ int64
	var E6, jJ, T1, jK, T2, E7, T3, T4, T5, T6, jL, ch, T7, T8, E8, T9 int64
	var E9, jM, Ua, jN, Ub, Fa, jO, Uc, jP, Ud, Fb, Ue, Uf, Ug, Uh, Ui int64
	var jQ, Uj, Uk, Ul, jR, ny, Um, Fc, Fd, Fe, Un, jS, Ff, Fg, Fh, Fi int32
	var h, Uo, Fj, Up, Uq, Ur, Fk, Us, rc, Fl, Fm, Ut, nz, Uu, Uv, Uw int32
	var Fn, Ux, Uy, Fo, Uz, UA, UB, UC, UD, UE, rd, Fp, Fq, Fr, re, Fs int32
	var Ft, Fu, UF, UG, UH, UI, UJ, Fv, UK, UL, g, UM, UN, Fw, UO, Fx int32
	var UP, Fy, Fz, ci, UQ, FA, UR, FB, rf, rg, i, rh, US, UT, UU, FC int32
	var FD, FE, UV, UW, UX, UY, FF, FG, J, UZ, U0, U1, FH, U2, FI, FJ int32
	var FK, U3, U4, U5, U6, U7, U8, FL, nA, FM, U9, Va, Vb, FN, FO, Vc int32
	var Vd, ri, Ve, Vf, Vg, Vh, Vi, Vj, Vk, Vl, Vm, Vn, Vo, Vp, Vq, Vr int32
	var nB, FP, Vs, Vt, FQ, Vu, Vv, FR, Vw, FS, Vx, FT, Vy, FU, Vz, FV int32
	var FW, FX, FY, FZ, VA, VB, F0, d8, VC, F1, F2, F3, F4, f8, F5, F6 int32
	var F7, VD, VE, VF, VG, F8, F9, Ga, Gb, VH, VI, Gc, VJ, d9, VK, Gd int32
	var VL, rj, Ge, VM, VN, VO, VP, Gf, VQ, VR, VS, VT, rk, rl, rm, rn int32
	var Gg, Gh, ro, VU, Gi, VV, VW, VX, rp, VY, VZ, jT, Gj, Gk, V0, V1 int32
	var V2, nC, rq, V3, Gl, Gm, V4, Gn, V5, Go, nD, Gp, rr, Gq, rs, V6 int32
	var Gr, rt, dp, Gs, Gt, ru, Gu, V7, Gv, V8, rv, V9, rw, Wa, rx, Wb int32
	var ry, Wc, rz, Wd, rA, We, rB, Wf, rC, Wg, rD, Wh, rE, Wi, rF, Wj int32
	var rG, Wk, rH, Wl, rI, Wm, rJ, Wn, rK, Wo, rL, Wp, rM, Wq, rN, Wr int32
	var rO, Ws, rP, Wt, Wu, f9, Gw, Gx, rQ, Wv, Ww, nE, Wx, Wy, Wz, WA int32
	var WB, WC, WD, WE, WF, dq, Gy, Gz, WG, rR, GA, GB, jU, rS, GC, WH int32
	var WI, GD, nF, ga, GE, WJ, GF, WK, gb, GG, WL, WM, cj, GH, GI, nG int32
	var GJ, WN, nH, rT, WO, WP, jV, ea, WQ, nI, WR, rU, WS, GK, WT, WU int32
	var WV, GL, GM, WW, WX, GN, GO, WY, GP, WZ, GQ, W0, jW, W1, GR, W2 int32
	var GS, W3, W4, W5, W6, jX, eb, W7, W8, GT, GU, nJ, nK, rV, W9, Xa int32
	var jY, ec, GV, Xb, GW, Xc, Xd, GX, gc, GY, nL, GZ, Xe, G4, G5, Xf int32
	var Xg, Xh, rW, G6, G7, G8, G9, nM, Ha, Xi, Hb, Hc, Xj, Hd, He, dr int32
	var Hf, Hg, Hh, Hi, Hj, Xk, Xl, nN, Xm, Hk, Xn, Xo, Hl, Hm, nO, Hn int32
	var Xp, Xq, rX, ck, Xr, rY, Ho, nP, Xs, Xt, Hp, Xu, Xv, Xw, Hq, nQ int32
	var jZ, Xx, rZ, Hr, Hs, Xy, Xz, r0, Ht, XA, XB, nR, Hu, Hv, j0, XC int32
	var XD, Hw, XE, XF, XG, Hx, nS, j1, XH, XI, XJ, Hy, Hz, ed, ee, XK int32
	var HA, HB, ef, XL, XM, HC, HD, j2, HE, cl, nT, XN, XO, r1, gd, eg int32
	var r2, XP, XQ, HF, nU, j3, r3, HG, HH, HI, HJ, HK, HL, HM, HN, XR int32
	var XS, HO, nV, ds, cH, HP, dt, XT, ge, XU, XV, XW, XX, r4, XY, XZ int32
	var X0, gf, X1, HQ, HR, gg, X2, HS, X3, X4, HT, r5, eh, HU, HV, r6 int32
	var HW, r7, X5, X6, X7, j4, nW, X8, r8, HX, HY, HZ, ei, ej, X9, Ya int32
	var Yb, H0, j5, Yc, Yd, H1, du, bP, Ye, aO, Yf, dv, ek, Yg, Yh, Yi int32
	var j6, j7, Yj, r9, nX, H2, H3, Yk, sa, dw, gh, Yl, Ym, gi, Yn, H4 int32
	var H5, gj, j8, Yo, gk, Yp, Yq, Yr, Ys, sb, Yt, Yu, gl, sc, H6, Yv int32
	var Yw, H7, j9, H8, Yx, nY, H9, sd, Ia, Yy, Ib, Ic, Yz, ka, Id, YA int32
	var Ie, YB, YC, nZ, gm, YD, If, Ig, Ih, Ii, YE, Ij, Ik, Il, Im, YF int32
	var YG, YH, In, YI, YJ, Io, YK, Ip, Iq, gn, YL, YM, Ir, YN, n0, YO int32
	var YP, se, YQ, Is, YR, It, Iu, dx, Iv, YS, YT, YU, YV, YW, YX, YY int32
	var Iw, Ix, Iy, Iz, IA, el, YZ, Y0, Y1, Y2, Y3, Y4, Y5, Y6, Y7, IB int32
	var Y8, Y9, IC, em, en, sf, Za, Zb, ID, Zc, IE, IF, n1, Zd, IG, IH int32
	var kb, Ze, Zf, Zg, Zh, Zi, Zj, Zk, Zl, Zm, Zn, Zo, II, Zp, IJ, IK int32
	var IL, Zq, Zr, by, gp, aP, n2, Zs, Zt, sg, IM, IN, IO, kc, IP, Zu int32
	var IQ, Zv, IR, kd, gq, IS, gr, Zw, Zx, IT, IU, IV, sh, Zy, Zz, ZA int32
	var ZB, ZC, ZD, ZE, ZF, IW, ZG, IX, ZH, ZI, ZJ, ZK, IY, IZ, ZL, n3 int32
	var ZM, ZN, ZO, ZP, I0, eo, ep, ZQ, ZR, si, sj, I1, sk, I2, sl, I3 int32
	var sm, I4, n4, I5, sn, I6, so, I7, gs, gt, gu, n5, sp, sq, I8, sr int32
	var I9, ss, Ja, st, Jb, n6, Jc, su, Jd, sv, sw, Je, sx, ZS, eq, ZT int32
	var gv, ZU, Jf, sy, Jg, Jh, gw, Ji, sz, Jj, sA, Jk, sB, as, Jl, sC int32
	var Jm, sD, Jn, sE, Jo, sF, Jp, sG, ke, ZV, ZW, sH, ZX, ZY, ZZ, Jq int32
	var Z0, sI, Jr, kf, Js, Jt, kg, Ju, Z1, Jv, Jw, Z2, dy, Z3, Z4, Jx int32
	var Jy, Jz, JA, Z5, Z6, JB, JC, Z7, JD, Z8, JE, JF, Z9, aaa, aab, bi int32
	var bj, bk, bl, aac, sJ, JG, JH, n7, JI, JJ, sK, JK, er, JL, JM, aad int32
	var sL, aae, aaf, JN, kh, es, JO, JP, aag, aah, aai, JQ, JR, aaj, aak, aal int32
	var sM, JS, gx, aam, JT, aan, aao, sN, aap, aaq, ki, kj, aar, aas, aat, aau int32
	var aav, JU, JV, sO, cI, kk, aaw, aax, aay, aaz, aaA, aaB, aaC, aaD, cJ, et int32
	var JW, JX, aaE, aaF, aaG, n8, kl, eu, JY, aaH, aaI, sP, sQ, aaJ, aaK, JZ int32
	var aQ, J0, J1, aaL, J2, J3, aaM, aaN, aaO, aaP, sR, sS, sT, sU, J4, J5 int32
	var J6, J7, J8, aaQ, aaR, aaS, aaT, sV, sW, sX, sY, J9, Ka, km, Kb, Kc int32
	var Kd, aaU, aaV, aaW, aaX, sZ, s0, s1, s2, Ke, Kf, n9, Kg, aaY, Kh, aaZ int32
	var s3, aa0, s4, aa1, s5, aa2, s6, aa3, s7, aa4, s8, aa5, s9, aa6, ta, aa7 int32
	var tb, aa8, tc, aa9, td, aba, te, abb, tf, abc, tg, abd, th, abe, ti, abf int32
	var tj, abg, tk, abh, tl, abi, tm, abj, tn, abk, Ki, Kj, abl, abm, abn, abo int32
	var to, tp, tq, tr, Kk, Kl, oa, Km, abp, abq, abr, abs, ts, tt, tu, tv int32
	var Kn, Ko, abt, Kp, ob, kn, abu, abv, abw, Kq, abx, aby, Kr, Ks, Kt, abz int32
	var abA, abB, abC, Ku, ko, abD, abE, abF, Kv, tw, abG, abH, abI, abJ, abK, ev int32
	var Kw, dz, tx, Kx, abL, abM, abN, abO, abP, abQ, abR, abS, ty, Ky, tz, bz int32
	var Kz, dA, tA, KA, abT, abU, abV, abW, abX, abY, abZ, ab0, ab1, ab2, KB, bA int32
	var KC, ab3, ab4, ab5, KD, tB, KE, KF, KG, ab6, kp, s, u, o, t, ab7 int32
	var ab8, KH, ab9, aca, acb, KI, KJ, KK, KL, gy, acc, acd, bB, bQ, a2, ace int32
	var KM, acf, KN, acg, KO, KP, KQ, gz, gA, oc, tC, ach, aci, acj, KR, ack int32
	var acl, KS, acm, acn, KT, KU, aco, KV, acp, KW, KX, acq, KY, KZ, acr, acs int32
	var act, K0, acu, acv, K1, acw, acx, K2, acy, acz, acA, K3, acB, acC, K4, acD int32
	var acE, acF, acG, acH, acI, cm, acJ, dB int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = K5, Nz, NL, PZ, P2, P5, Qk, Up, Uq, UI, UJ, VQ, VR, VS, VT, WN
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = W6, Xe, YL, Zf, Zq, Zv, Zx, aaM, aaN, aaO, aaP, aaQ, aaR, aaS, aaT, aaU
	_, _, _, _, _, _, _, _, _, _, _, _, _ = aaV, aaW, aaX, abl, abm, abn, abo, abp, abq, abr, abs, abt, aca
	V = 0
	jQ = 0
	Uj = base.B2i32(l4 == V)
	if Uj == jQ {
		goto di
	}
dj:
	Ul = 0
	if guarded && uint64(l2+15) >= m.MaxMem || !guarded && uint64(l2+15)|(m.MemSize.Load()-uint64(l2+15+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l2+15))) = uint8(Ul)
	if l1 == 35088 {
		goto dk
	}
	Ff = 58
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+1)) >= 1<<48 {
		panic(oob{})
	}
	Fg = int32(*(*uint8)(unsafe.Add(a, uint64(l2))))
	if Fg != Ff {
		goto dl
	}
	tI = l2
dm:
	f = tI
dn:
	h = base.B2i32(f == 0)
	if h == 0 {
		goto do
	}
dp:
	Fj = -25
	switch l1 - 35089 {
	case 0, 14, 15:
		dB = Fj
		goto s
	default:
	case 2, 12, 16, 24, 34, 49, 95:
		goto dq
	case 3, 13, 17, 19, 31, 32, 33, 38, 56, 127, 128, 129, 132, 159:
		goto bn
	case 18, 54, 55:
		goto dr
	case 22:
		goto ds
	case 50, 96:
		goto dt
	case 53:
		goto du
	case 57, 160:
		goto dv
	case 130, 131:
		goto bo
	}
	if l1&-16 != 35312 {
		dB = Fj
		goto s
	}
dv:
	m.StepsLeft = b - 1
	T5 = Fn15865(m, l2, 16)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(l0+672) >= m.MaxMem || !guarded && uint64(l0+672)|(m.MemSize.Load()-uint64(l0+672+8)) >= 1<<48 {
		panic(oob{})
	}
	T6 = *(*int64)(unsafe.Add(a, uint64(l0+672)))
	m.StepsLeft = b - 1
	acz = Fn3895(m, l0, l2, base.I32_wrap_i64(T5))
	a = m.M
	b = m.StepsLeft
	jL = T6 + base.I64_extend_i32_u(int32(uint32(acz*1640531527)>>24))<<3
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(jL) >= m.MaxMem || !guarded && uint64(jL)|(m.MemSize.Load()-uint64(jL+8)) >= 1<<48 {
		panic(oob{})
	}
	ch = *(*int64)(unsafe.Add(a, uint64(jL)))
	if ch == 0 {
		goto dx
	}
	if guarded && uint64(ch+40) >= m.MaxMem || !guarded && uint64(ch+40)|(m.MemSize.Load()-uint64(ch+40+8)) >= 1<<48 {
		panic(oob{})
	}
	T7 = *(*int64)(unsafe.Add(a, uint64(ch+40)))
	m.StepsLeft = b - 1
	acA = Fn15859(m, T7, l2)
	a = m.M
	b = m.StepsLeft
	if acA != 0 {
		jL = ch
		goto dw
	}
	if guarded && uint64(ch+32) >= m.MaxMem || !guarded && uint64(ch+32)|(m.MemSize.Load()-uint64(ch+32+8)) >= 1<<48 {
		panic(oob{})
	}
	T8 = *(*int64)(unsafe.Add(a, uint64(ch+32)))
	E8 = T8
dy:
	if E8 == 0 {
		goto dz
	}
dA:
	Ud = 12043336
	Fb = 0
	Ue = m.G1
	if !guarded && m.MemSize.Load() < uint64(_consts[11]) {
		panic(oob{})
	}
	Uf = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[12])), base.Ui64(Fb), base.Ui64(Ue)))
	if Uf != Fb {
		goto dB
	}
dC:
	m.StepsLeft = b - 1
	acF = Fn12257(m, l0, l2, l3, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn11840(m)
	a = m.M
	b = m.StepsLeft
	dB = acF
s:
	m.StepsLeft = b
	return dB
di:
	Uk = 1
	if guarded && uint64(l4) >= m.MaxMem || !guarded && uint64(l4)|(m.MemSize.Load()-uint64(l4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l4))) = uint8(Uk)
	goto dj
dk:
	if !guarded && uint64(l2+16)|(m.MemSize.Load()-uint64(l2+16+4)) >= 1<<48 {
		panic(oob{})
	}
	jR = *(*int32)(unsafe.Add(a, uint64(l2+16)))
	ny = -19
	if guarded && uint64(l0+680) >= m.MaxMem || !guarded && uint64(l0+680)|(m.MemSize.Load()-uint64(l0+680+8)) >= 1<<48 {
		panic(oob{})
	}
	kq = *(*int64)(unsafe.Add(a, uint64(l0+680)))
	if guarded && uint64(kq+base.I64_extend_i32_u(jR&255)<<3) >= m.MaxMem || !guarded && uint64(kq+base.I64_extend_i32_u(jR&255)<<3)|(m.MemSize.Load()-uint64(kq+base.I64_extend_i32_u(jR&255)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	tD = *(*int64)(unsafe.Add(a, uint64(kq+base.I64_extend_i32_u(jR&255)<<3)))
	if tD == 0 {
		jS = ny
		goto Y
	}
	tE = tD - 1104
	if tE == 0 {
		jS = ny
		goto Y
	}
	cn = tE
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(cn+208) >= m.MaxMem || !guarded && uint64(cn+208)|(m.MemSize.Load()-uint64(cn+208+4)) >= 1<<48 {
		panic(oob{})
	}
	Um = *(*int32)(unsafe.Add(a, uint64(cn+208)))
	if jR != Um {
		goto dE
	}
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[13]) {
		panic(oob{})
	}
	Fc = *(*int32)(unsafe.Add(a, _consts[14]))
	if Fc&1 != 0 {
		goto bp
	}
	Fe = Fc
dG:
	m.StepsLeft = b - 1
	K5 = Fn15855(m, l2, cn+256, 16)
	a = m.M
	b = m.StepsLeft
	Un = *(*int32)(unsafe.Add(a, _consts[14]))
	if Un != Fe {
		goto dF
	}
	jS = 0
Y:
	m.StepsLeft = b
	return jS
dE:
	if !guarded && uint64(cn+1104)|(m.MemSize.Load()-uint64(cn+1104+8)) >= 1<<48 {
		panic(oob{})
	}
	tF = *(*int64)(unsafe.Add(a, uint64(cn+1104)))
	if tF == 0 {
		jS = ny
		goto Y
	}
	tG = tF - 1104
	if tG != 0 {
		cn = tG
		goto dD
	}
	jS = ny
	goto Y
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn164(m)
	a = m.M
	b = m.StepsLeft
	Fd = *(*int32)(unsafe.Add(a, _consts[14]))
	if Fd&1 != 0 {
		goto bp
	}
	Fe = Fd
	goto dG
dl:
	tH = l2
	Fh = Fg
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Fh == 0 {
		goto dI
	}
	ew = tH + 1
	if guarded && uint64(ew) >= m.MaxMem || !guarded && uint64(ew)|(m.MemSize.Load()-uint64(ew+1)) >= 1<<48 {
		panic(oob{})
	}
	Fi = int32(*(*uint8)(unsafe.Add(a, uint64(ew))))
	if Fi != Ff {
		tH = ew
		Fh = Fi
		goto dH
	}
	tI = ew
	goto dm
dI:
	f = 0
	goto dn
do:
	Uo = 0
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(f))) = uint8(Uo)
	goto dp
l:
	if f == 0 {
		dB = cm
		goto s
	}
	acJ = 58
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(f))) = uint8(acJ)
	m.StepsLeft = b
	return cm
dJ:
	if guarded && uint64(D+296) >= m.MaxMem || !guarded && uint64(D+296)|(m.MemSize.Load()-uint64(D+296+8)) >= 1<<48 {
		panic(oob{})
	}
	Ug = *(*int64)(unsafe.Add(a, uint64(D+296)))
	if !guarded && uint64(l2+16)|(m.MemSize.Load()-uint64(l2+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l2+16))) = Ug
	if guarded && uint64(D+288) >= m.MaxMem || !guarded && uint64(D+288)|(m.MemSize.Load()-uint64(D+288+8)) >= 1<<48 {
		panic(oob{})
	}
	Uh = *(*int64)(unsafe.Add(a, uint64(D+288)))
	if !guarded && uint64(l2+24)|(m.MemSize.Load()-uint64(l2+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l2+24))) = Uh
	if !guarded && uint64(D+304)|(m.MemSize.Load()-uint64(D+304+8)) >= 1<<48 {
		panic(oob{})
	}
	Ui = *(*int64)(unsafe.Add(a, uint64(D+304)))
	if !guarded && uint64(l2+32)|(m.MemSize.Load()-uint64(l2+32+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l2+32))) = uint16(Ui)
	if !guarded && uint64(D+780)|(m.MemSize.Load()-uint64(D+780+4)) >= 1<<48 {
		panic(oob{})
	}
	acG = *(*int32)(unsafe.Add(a, uint64(D+780)))
	if !guarded && uint64(l2+34)|(m.MemSize.Load()-uint64(l2+34+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l2+34))) = uint8(acG)
	acH = int32(*(*uint8)(unsafe.Add(a, uint64(D+734))))
	if !guarded && uint64(l2+35)|(m.MemSize.Load()-uint64(l2+35+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l2+35))) = uint8(acH)
	acI = int32(*(*uint8)(unsafe.Add(a, uint64(D+733))))
	if !guarded && uint64(l2+36)|(m.MemSize.Load()-uint64(l2+36+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l2+36))) = uint8(acI)
	cm = 0
	goto l
bo:
	m.StepsLeft = b - 1
	TT = Fn15865(m, l2, 16)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(l0+672) >= m.MaxMem || !guarded && uint64(l0+672)|(m.MemSize.Load()-uint64(l0+672+8)) >= 1<<48 {
		panic(oob{})
	}
	TU = *(*int64)(unsafe.Add(a, uint64(l0+672)))
	m.StepsLeft = b - 1
	acs = Fn3895(m, l0, l2, base.I32_wrap_i64(TT))
	a = m.M
	b = m.StepsLeft
	jG = TU + base.I64_extend_i32_u(int32(uint32(acs*1640531527)>>24))<<3
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(jG) >= m.MaxMem || !guarded && uint64(jG)|(m.MemSize.Load()-uint64(jG+8)) >= 1<<48 {
		panic(oob{})
	}
	cg = *(*int64)(unsafe.Add(a, uint64(jG)))
	if cg == 0 {
		goto dL
	}
	if guarded && uint64(cg+40) >= m.MaxMem || !guarded && uint64(cg+40)|(m.MemSize.Load()-uint64(cg+40+8)) >= 1<<48 {
		panic(oob{})
	}
	TV = *(*int64)(unsafe.Add(a, uint64(cg+40)))
	m.StepsLeft = b - 1
	act = Fn15859(m, TV, l2)
	a = m.M
	b = m.StepsLeft
	if act != 0 {
		jG = cg
		goto dK
	}
	if guarded && uint64(cg+32) >= m.MaxMem || !guarded && uint64(cg+32)|(m.MemSize.Load()-uint64(cg+32+8)) >= 1<<48 {
		panic(oob{})
	}
	TW = *(*int64)(unsafe.Add(a, uint64(cg+32)))
	E4 = TW
dM:
	if E4 == 0 {
		goto dN
	}
dO:
	T2 = 12043336
	E7 = 0
	T3 = m.G1
	if !guarded && m.MemSize.Load() < uint64(_consts[11]) {
		panic(oob{})
	}
	T4 = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[12])), base.Ui64(E7), base.Ui64(T3)))
	if T4 != E7 {
		goto dP
	}
dQ:
	m.StepsLeft = b - 1
	K2 = Fn12257(m, l0, l2, l3, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn11840(m)
	a = m.M
	b = m.StepsLeft
	if l4 == V {
		dB = K2
		goto s
	}
	acy = 0
	if guarded && uint64(l4) >= m.MaxMem || !guarded && uint64(l4)|(m.MemSize.Load()-uint64(l4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l4))) = uint8(acy)
	m.StepsLeft = b
	return K2
bn:
	if guarded && uint64(l0+120) >= m.MaxMem || !guarded && uint64(l0+120)|(m.MemSize.Load()-uint64(l0+120+8)) >= 1<<48 {
		panic(oob{})
	}
	TQ = *(*int64)(unsafe.Add(a, uint64(l0+120)))
	TR = m.G0
	E3 = TR - 48
	m.G0 = E3
	jE = m.G1
	if guarded && uint64(jE+1512) >= m.MaxMem || !guarded && uint64(jE+1512)|(m.MemSize.Load()-uint64(jE+1512+8)) >= 1<<48 {
		panic(oob{})
	}
	TS = *(*int64)(unsafe.Add(a, uint64(jE+1512)))
	KY = 0
	m.StepsLeft = b - 1
	KZ = Fn7521(m, TS, TQ, 12, KY)
	a = m.M
	b = m.StepsLeft
	if KZ == KY {
		goto dR
	}
dS:
	m.G0 = E3 + 48
	if KZ == 0 {
		goto bo
	}
	m.StepsLeft = b
	return -1
dt:
	TO = m.G0
	E2 = TO - 48
	m.G0 = E2
	jC = m.G1
	if guarded && uint64(jC+1512) >= m.MaxMem || !guarded && uint64(jC+1512)|(m.MemSize.Load()-uint64(jC+1512+8)) >= 1<<48 {
		panic(oob{})
	}
	TP = *(*int64)(unsafe.Add(a, uint64(jC+1512)))
	KW = 0
	m.StepsLeft = b - 1
	KX = Fn7521(m, TP, 1672448, 12, KW)
	a = m.M
	b = m.StepsLeft
	if KX == KW {
		goto dT
	}
dU:
	m.G0 = E2 + 48
	if KX == 0 {
		goto bn
	}
	m.StepsLeft = b
	return -1
dr:
	m.StepsLeft = b - 1
	TA = Fn15865(m, l2, 16)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(l0+672) >= m.MaxMem || !guarded && uint64(l0+672)|(m.MemSize.Load()-uint64(l0+672+8)) >= 1<<48 {
		panic(oob{})
	}
	TB = *(*int64)(unsafe.Add(a, uint64(l0+672)))
	m.StepsLeft = b - 1
	aci = Fn3895(m, l0, l2, base.I32_wrap_i64(TA))
	a = m.M
	b = m.StepsLeft
	jv = TB + base.I64_extend_i32_u(int32(uint32(aci*1640531527)>>24))<<3
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(jv) >= m.MaxMem || !guarded && uint64(jv)|(m.MemSize.Load()-uint64(jv+8)) >= 1<<48 {
		panic(oob{})
	}
	cf = *(*int64)(unsafe.Add(a, uint64(jv)))
	if cf == 0 {
		goto dW
	}
	if guarded && uint64(cf+40) >= m.MaxMem || !guarded && uint64(cf+40)|(m.MemSize.Load()-uint64(cf+40+8)) >= 1<<48 {
		panic(oob{})
	}
	TC = *(*int64)(unsafe.Add(a, uint64(cf+40)))
	m.StepsLeft = b - 1
	acj = Fn15859(m, TC, l2)
	a = m.M
	b = m.StepsLeft
	if acj != 0 {
		jv = cf
		goto dV
	}
	if guarded && uint64(cf+32) >= m.MaxMem || !guarded && uint64(cf+32)|(m.MemSize.Load()-uint64(cf+32+8)) >= 1<<48 {
		panic(oob{})
	}
	TD = *(*int64)(unsafe.Add(a, uint64(cf+32)))
	EX = TD
dX:
	if EX == 0 {
		goto dY
	}
dZ:
	if guarded && uint64(l0+120) >= m.MaxMem || !guarded && uint64(l0+120)|(m.MemSize.Load()-uint64(l0+120+8)) >= 1<<48 {
		panic(oob{})
	}
	TI = *(*int64)(unsafe.Add(a, uint64(l0+120)))
	TJ = m.G0
	E0 = TJ - 48
	m.G0 = E0
	jA = m.G1
	if guarded && uint64(jA+1512) >= m.MaxMem || !guarded && uint64(jA+1512)|(m.MemSize.Load()-uint64(jA+1512+8)) >= 1<<48 {
		panic(oob{})
	}
	TK = *(*int64)(unsafe.Add(a, uint64(jA+1512)))
	KT = 0
	m.StepsLeft = b - 1
	KU = Fn7521(m, TK, TI, 12, KT)
	a = m.M
	b = m.StepsLeft
	if KU == KT {
		goto d0
	}
d1:
	m.G0 = E0 + 48
	if base.B2i32(KU == 0) == 0 {
		goto d2
	}
	TL = 12043336
	E1 = 0
	TM = m.G1
	if !guarded && m.MemSize.Load() < uint64(_consts[11]) {
		panic(oob{})
	}
	TN = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[12])), base.Ui64(E1), base.Ui64(TM)))
	if TN != E1 {
		goto d3
	}
d4:
	m.StepsLeft = b - 1
	KV = Fn12257(m, l0, l2, l3, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn11840(m)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		dB = KV
		goto s
	}
	acp = 58
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(f))) = uint8(acp)
	m.StepsLeft = b
	return KV
du:
	m.StepsLeft = b - 1
	Lq = Fn11707(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	if Lq == 0 {
		goto d5
	}
d6:
	Lr = m.G0
	d = Lr - 160
	m.G0 = d
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+140)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d)+136)) = 0
	tP = d + 136
	od = 4
	if 281474976710652 < uint64(l3) {
		gJ = od
		goto d7
	}
	tQ = 0
	m.StepsLeft = b - 1
	tR = Fn254(m, tP, l3, od)
	a = m.M
	b = m.StepsLeft
	if tR == tQ {
		tS = tQ
		goto d8
	}
	gJ = tR
d7:
	if gJ != 0 {
		goto d9
	}
ea:
	tS = gJ
d8:
	if tS != 0 {
		goto eb
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[15]) {
		panic(oob{})
	}
	Ls = *(*int64)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	e = Fn3269(m, Ls, 3520, 208)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto ec
	}
	Fv = *(*int32)(unsafe.Add(a, uint64(d)+136))
	if Fv == 51 {
		goto ed
	}
	g = Fv
ee:
	m.StepsLeft = b - 1
	Lt = Fn15865(m, l2, 16)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(l0+672) >= m.MaxMem || !guarded && uint64(l0+672)|(m.MemSize.Load()-uint64(l0+672+8)) >= 1<<48 {
		panic(oob{})
	}
	Lu = *(*int64)(unsafe.Add(a, uint64(l0+672)))
	m.StepsLeft = b - 1
	UM = Fn3895(m, l0, l2, base.I32_wrap_i64(Lt))
	a = m.M
	b = m.StepsLeft
	gL = Lu + base.I64_extend_i32_u(int32(uint32(UM*1640531527)>>24))<<3
ef:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	of = 0
	if guarded && uint64(gL) >= m.MaxMem || !guarded && uint64(gL)|(m.MemSize.Load()-uint64(gL+8)) >= 1<<48 {
		panic(oob{})
	}
	bU = *(*int64)(unsafe.Add(a, uint64(gL)))
	if bU == of {
		c = of
		goto bq
	}
	if guarded && uint64(bU+40) >= m.MaxMem || !guarded && uint64(bU+40)|(m.MemSize.Load()-uint64(bU+40+8)) >= 1<<48 {
		panic(oob{})
	}
	Lv = *(*int64)(unsafe.Add(a, uint64(bU+40)))
	m.StepsLeft = b - 1
	UN = Fn15859(m, Lv, l2)
	a = m.M
	b = m.StepsLeft
	if UN != 0 {
		gL = bU
		goto ef
	}
	if guarded && uint64(bU+32) >= m.MaxMem || !guarded && uint64(bU+32)|(m.MemSize.Load()-uint64(bU+32+8)) >= 1<<48 {
		panic(oob{})
	}
	ey = *(*int64)(unsafe.Add(a, uint64(bU+32)))
	if ey == 0 {
		c = of
		goto bq
	}
	Fw = m.G2
	m.G2 = 0
	ks = m.G1
	if guarded && uint64(ks+12) >= m.MaxMem || !guarded && uint64(ks+12)|(m.MemSize.Load()-uint64(ks+12+4)) >= 1<<48 {
		panic(oob{})
	}
	kt = int64(*(*uint32)(unsafe.Add(a, uint64(ks+12))))
	if guarded && uint64(kt<<3+11969776) >= m.MaxMem || !guarded && uint64(kt<<3+11969776)|(m.MemSize.Load()-uint64(kt<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	Lw = *(*int64)(unsafe.Add(a, uint64(kt<<3+11969776)))
	if guarded && uint64(ey+1224) >= m.MaxMem || !guarded && uint64(ey+1224)|(m.MemSize.Load()-uint64(ey+1224+8)) >= 1<<48 {
		panic(oob{})
	}
	Lx = *(*int64)(unsafe.Add(a, uint64(ey+1224)))
	gM = Lw + Lx
	if guarded && uint64(gM) >= m.MaxMem || !guarded && uint64(gM)|(m.MemSize.Load()-uint64(gM+4)) >= 1<<48 {
		panic(oob{})
	}
	UO = *(*int32)(unsafe.Add(a, uint64(gM)))
	Fx = 1
	*(*int32)(unsafe.Add(a, uint64(gM))) = UO + Fx
	if Fw != Fx {
		goto br
	}
	ku = m.G3
	if guarded && uint64(ku) >= m.MaxMem || !guarded && uint64(ku)|(m.MemSize.Load()-uint64(ku+4)) >= 1<<48 {
		panic(oob{})
	}
	UP = *(*int32)(unsafe.Add(a, uint64(ku)))
	if UP == 0 {
		goto br
	}
	m.StepsLeft = b - 1
	Fn163(m)
	a = m.M
	b = m.StepsLeft
eg:
	c = ey
bq:
	if c == 0 {
		goto eh
	}
	if guarded && uint64(c+2073) >= m.MaxMem || !guarded && uint64(c+2073)|(m.MemSize.Load()-uint64(c+2073+1)) >= 1<<48 {
		panic(oob{})
	}
	Fy = int32(*(*uint8)(unsafe.Add(a, uint64(c+2073))))
	if Fy == 0 {
		goto ei
	}
ej:
	if uint32(g) <= 59 {
		goto ek
	}
el:
	if guarded && uint64(c+720) >= m.MaxMem || !guarded && uint64(c+720)|(m.MemSize.Load()-uint64(c+720+8)) >= 1<<48 {
		panic(oob{})
	}
	kv = *(*int64)(unsafe.Add(a, uint64(c+720)))
	Fz = 1
	switch g - Fz {
	case 0, 1, 75, 76:
		ci = Fz
		goto i
	default:
	case 9:
		goto em
	case 14:
		goto en
	case 16:
		goto eo
	case 17:
		goto ep
	case 18:
		goto eq
	case 25:
		goto er
	case 39:
		goto es
	case 41, 56, 70:
		goto et
	case 60:
		goto eu
	}
ev:
	FB = 0
	if Fy != 0 {
		rg = FB
		goto bs
	}
	rf = FB
ew:
	if guarded && uint64(c+1800) >= m.MaxMem || !guarded && uint64(c+1800)|(m.MemSize.Load()-uint64(c+1800+8)) >= 1<<48 {
		panic(oob{})
	}
	LC = *(*int64)(unsafe.Add(a, uint64(c+1800)))
	if LC == 0 {
		i = rf
		goto ex
	}
	rg = rf
bs:
	kw = c + 2080
	tY = 0
	LD = m.G1
	if !guarded && uint64(kw)|(m.MemSize.Load()-uint64(kw+8)) >= 1<<48 {
		panic(oob{})
	}
	LE = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(kw))), base.Ui64(tY), base.Ui64(LD)))
	if LE != tY {
		goto ey
	}
ez:
	i = rg
ex:
	rh = -19
	if guarded && uint64(c+1248) >= m.MaxMem || !guarded && uint64(c+1248)|(m.MemSize.Load()-uint64(c+1248+1)) >= 1<<48 {
		panic(oob{})
	}
	US = int32(*(*uint8)(unsafe.Add(a, uint64(c+1248))))
	if 1 < uint32(US) {
		bB = rh
		Y = c
		bx = l3
		ar = d
		am = e
		a1 = f
		bQ = i
		a2 = h
		goto j
	}
	UT = int32(*(*uint8)(unsafe.Add(a, uint64(c+1250))))
	if UT != 0 {
		bB = rh
		Y = c
		bx = l3
		ar = d
		am = e
		a1 = f
		bQ = i
		a2 = h
		goto j
	}
	if guarded && uint64(c+248) >= m.MaxMem || !guarded && uint64(c+248)|(m.MemSize.Load()-uint64(c+248+8)) >= 1<<48 {
		panic(oob{})
	}
	LF = *(*int64)(unsafe.Add(a, uint64(c+248)))
	if LF != l0 {
		bB = rh
		Y = c
		bx = l3
		ar = d
		am = e
		a1 = f
		bQ = i
		a2 = h
		goto j
	}
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+144)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d)+140)) = 0
	if g == 75 {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint64(d)+140)) = g
	FC = g
eB:
	switch FC - 1 {
	case 0, 2, 6, 9, 13, 15, 17, 19, 21, 23, 26, 28, 29, 31, 32, 34, 36, 38, 40, 42, 44, 45, 46, 47, 54, 55, 57, 59, 64, 67, 69, 71, 73, 75, 77, 79:
		goto eC
	default:
	}
	if guarded && uint64(l0+120) >= m.MaxMem || !guarded && uint64(l0+120)|(m.MemSize.Load()-uint64(l0+120+8)) >= 1<<48 {
		panic(oob{})
	}
	LG = *(*int64)(unsafe.Add(a, uint64(l0+120)))
	LH = m.G0
	t4 = LH - 48
	m.G0 = t4
	gO = m.G1
	if guarded && uint64(gO+1512) >= m.MaxMem || !guarded && uint64(gO+1512)|(m.MemSize.Load()-uint64(gO+1512+8)) >= 1<<48 {
		panic(oob{})
	}
	LI = *(*int64)(unsafe.Add(a, uint64(gO+1512)))
	FD = 0
	m.StepsLeft = b - 1
	FE = Fn7521(m, LI, LG, 12, FD)
	a = m.M
	b = m.StepsLeft
	if FE == FD {
		goto eD
	}
eE:
	m.G0 = t4 + 48
	if base.B2i32(FE == 0) == 0 {
		bB = -1
		Y = c
		bx = l3
		ar = d
		am = e
		a1 = f
		bQ = i
		a2 = h
		goto j
	}
eC:
	UW = int32(*(*uint8)(unsafe.Add(a, uint64(c+2073))))
	if UW != 0 {
		goto Z
	}
	LJ = *(*int64)(unsafe.Add(a, uint64(c+1800)))
	if LJ != 0 {
		goto Z
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[11]) {
		panic(oob{})
	}
	LK = *(*int64)(unsafe.Add(a, _consts[12]))
	if 7 < uint64(LK) {
		goto Z
	}
	UX = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if UX != 0 {
		goto Z
	}
	UY = 1
	*(*uint8)(unsafe.Add(a, _consts[17])) = uint8(UY)
	t5 = 880315
	*(*int64)(unsafe.Add(a, uint64(d)+112)) = t5
	FF = 72
	*(*int32)(unsafe.Add(a, uint64(d)+120)) = FF
	m.StepsLeft = b - 1
	Fn322(m, t5, FF, 880226, d+112)
	a = m.M
	b = m.StepsLeft
Z:
	if guarded && uint64(c+152) >= m.MaxMem || !guarded && uint64(c+152)|(m.MemSize.Load()-uint64(c+152+8)) >= 1<<48 {
		panic(oob{})
	}
	LL = *(*int64)(unsafe.Add(a, uint64(c+152)))
	if LL&2 == 0 {
		goto eF
	}
	ky = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(ky+232) >= m.MaxMem || !guarded && uint64(ky+232)|(m.MemSize.Load()-uint64(ky+232+8)) >= 1<<48 {
		panic(oob{})
	}
	t6 = *(*int64)(unsafe.Add(a, uint64(ky+232)))
	if t6 != 0 {
		goto eG
	}
eH:
	l = *(*int64)(unsafe.Add(a, uint64(c+168)))
	J = -95
	switch g - 1 {
	case 0:
		goto eI
	case 1:
		goto eJ
	case 2:
		goto eK
	case 3:
		goto eL
	case 4:
		goto eM
	case 5:
		goto eN
	case 6:
		goto eO
	case 7:
		goto eP
	case 8:
		goto eQ
	case 9:
		goto eR
	case 10:
		goto eS
	case 11:
		goto eT
	default:
		s = J
		k = c
		p = l3
		j = d
		q = e
		v = l
		r = f
		u = g
		o = i
		t = h
	case 13:
		goto eU
	case 14:
		goto eV
	case 15:
		goto eW
	case 16:
		goto eX
	case 17:
		goto eY
	case 18:
		goto eZ
	case 19, 21, 23, 29, 34, 42:
		goto e0
	case 20, 22, 24, 30, 35, 43:
		goto e1
	case 25:
		goto e2
	case 26:
		goto e3
	case 27:
		goto e4
	case 28:
		goto e5
	case 31:
		goto e6
	case 36:
		goto e7
	case 37:
		goto e8
	case 38:
		goto e9
	case 39:
		goto fa
	case 40:
		goto fb
	case 41:
		goto fc
	case 44:
		goto fd
	case 45, 46, 47:
		goto fe
	case 48, 49:
		goto ff
	case 50:
		goto fg
	case 51:
		goto fh
	case 54:
		goto fi
	case 55:
		goto fj
	case 56:
		goto fk
	case 57:
		goto fl
	case 58:
		goto fm
	case 59:
		goto fn
	case 60:
		goto fo
	case 61:
		goto fp
	case 62:
		goto fq
	case 63:
		goto fr
	case 64:
		goto fs
	case 65:
		goto ft
	case 66:
		goto fu
	case 67:
		goto fv
	case 68:
		goto fw
	case 69:
		goto fx
	case 70:
		goto fy
	case 71:
		goto fz
	case 72:
		goto fA
	case 73:
		goto fB
	case 74:
		goto fC
	case 75:
		goto fD
	case 76:
		goto fE
	case 77:
		goto fF
	case 78:
		goto fG
	case 79:
		goto fH
	case 80:
		goto fI
	}
a:
	if guarded && uint64(k+720) >= m.MaxMem || !guarded && uint64(k+720)|(m.MemSize.Load()-uint64(k+720+8)) >= 1<<48 {
		panic(oob{})
	}
	nt = *(*int64)(unsafe.Add(a, uint64(k+720)))
	if guarded && uint64(nt+240) >= m.MaxMem || !guarded && uint64(nt+240)|(m.MemSize.Load()-uint64(nt+240+8)) >= 1<<48 {
		panic(oob{})
	}
	EI = *(*int64)(unsafe.Add(a, uint64(nt+240)))
	if EI != 0 {
		goto fJ
	}
fK:
	if u == 28 {
		bB = s
		Y = k
		bx = p
		ar = j
		am = q
		a1 = r
		bQ = o
		a2 = t
		goto j
	}
	if guarded && uint64(k+168) >= m.MaxMem || !guarded && uint64(k+168)|(m.MemSize.Load()-uint64(k+168+8)) >= 1<<48 {
		panic(oob{})
	}
	Tm = *(*int64)(unsafe.Add(a, uint64(k+168)))
	if v == Tm {
		bB = s
		Y = k
		bx = p
		ar = j
		am = q
		a1 = r
		bQ = o
		a2 = t
		goto j
	}
	if o != 0 {
		goto fL
	}
	f0 = k + 256
	acb = int32(*(*uint8)(unsafe.Add(a, uint64(f0))))
	if acb != 0 {
		goto fM
	}
	EO = 880576
fN:
	if !guarded && uint64(k+1248)|(m.MemSize.Load()-uint64(k+1248+1)) >= 1<<48 {
		panic(oob{})
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint64(k+1248))))
	if 6 <= uint32(gy) {
		goto fO
	}
	if guarded && uint64(base.I64_extend_i32_u(gy)<<3) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(gy)<<3)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(gy)<<3+int64(_consts[18]))) >= 1<<48 {
		panic(oob{})
	}
	Tq = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(gy)<<3)+uint64(_consts[19])))
	ra = Tq
bt:
	if guarded && uint64(j+16) >= m.MaxMem || !guarded && uint64(j+16)|(m.MemSize.Load()-uint64(j+16+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(j+16))) = u
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(j)+8)) = ra
	*(*int64)(unsafe.Add(a, uint64(j))) = EO
	m.StepsLeft = b - 1
	Fn322(m, 880206, 3585, 880367, j)
	a = m.M
	b = m.StepsLeft
	bB = s
	Y = k
	bx = p
	ar = j
	am = q
	a1 = r
	bQ = o
	a2 = t
j:
	if guarded && uint64(Y+2073) >= m.MaxMem || !guarded && uint64(Y+2073)|(m.MemSize.Load()-uint64(Y+2073+1)) >= 1<<48 {
		panic(oob{})
	}
	ace = int32(*(*uint8)(unsafe.Add(a, uint64(Y+2073))))
	if ace == 0 {
		goto fP
	}
fQ:
	nu = Y + 2080
	Ts = 0
	EQ = m.G1
	if !guarded && uint64(nu)|(m.MemSize.Load()-uint64(nu+8)) >= 1<<48 {
		panic(oob{})
	}
	Tt = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(nu))), base.Ui64(EQ), base.Ui64(Ts)))
	if Tt != EQ {
		goto fR
	}
bu:
	if bQ != 0 {
		goto fS
	}
fT:
	KM = m.G2
	m.G2 = 0
	nv = m.G1
	if guarded && uint64(nv+12) >= m.MaxMem || !guarded && uint64(nv+12)|(m.MemSize.Load()-uint64(nv+12+4)) >= 1<<48 {
		panic(oob{})
	}
	nw = int64(*(*uint32)(unsafe.Add(a, uint64(nv+12))))
	if guarded && uint64(nw<<3+11969776) >= m.MaxMem || !guarded && uint64(nw<<3+11969776)|(m.MemSize.Load()-uint64(nw<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	Tu = *(*int64)(unsafe.Add(a, uint64(nw<<3+11969776)))
	if guarded && uint64(Y+1224) >= m.MaxMem || !guarded && uint64(Y+1224)|(m.MemSize.Load()-uint64(Y+1224+8)) >= 1<<48 {
		panic(oob{})
	}
	Tv = *(*int64)(unsafe.Add(a, uint64(Y+1224)))
	ju = Tu + Tv
	if guarded && uint64(ju) >= m.MaxMem || !guarded && uint64(ju)|(m.MemSize.Load()-uint64(ju+4)) >= 1<<48 {
		panic(oob{})
	}
	acf = *(*int32)(unsafe.Add(a, uint64(ju)))
	KN = 1
	*(*int32)(unsafe.Add(a, uint64(ju))) = acf - KN
	if KM != KN {
		goto bv
	}
	nx = m.G3
	if guarded && uint64(nx) >= m.MaxMem || !guarded && uint64(nx)|(m.MemSize.Load()-uint64(nx+4)) >= 1<<48 {
		panic(oob{})
	}
	acg = *(*int32)(unsafe.Add(a, uint64(nx)))
	if acg == 0 {
		goto bv
	}
	m.StepsLeft = b - 1
	Fn163(m)
	a = m.M
	b = m.StepsLeft
fU:
	if bB != 0 {
		gz = bB
		f2 = ar
		f3 = am
		f4 = a1
		gA = a2
		goto M
	}
	if guarded && uint64(ar) >= m.MaxMem || !guarded && uint64(ar)|(m.MemSize.Load()-uint64(ar+140)) >= 1<<48 {
		panic(oob{})
	}
	KO = *(*int32)(unsafe.Add(a, uint64(ar)+136))
	if KO != 3 {
		goto fV
	}
	ER = 196
	if 281474976710460 < uint64(bx) {
		ES = ER
		goto fW
	}
	m.StepsLeft = b - 1
	Tx = Fn255(m, bx, am+8, ER)
	a = m.M
	b = m.StepsLeft
	ES = Tx
fW:
	if ES == 0 {
		goto fX
	}
	KQ = -14
fY:
	gz = KQ
	f2 = ar
	f3 = am
	f4 = a1
	gA = a2
M:
	m.StepsLeft = b - 1
	Fn3244(m, f3)
	a = m.M
	b = m.StepsLeft
	oc = gz
	rb = f2
	f5 = f4
	tC = gA
bw:
	m.G0 = rb + 160
	if tC != 0 {
		dB = oc
		goto s
	}
	ach = 58
	if guarded && uint64(f5) >= m.MaxMem || !guarded && uint64(f5)|(m.MemSize.Load()-uint64(f5+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(f5))) = uint8(ach)
	m.StepsLeft = b
	return oc
dq:
	m.StepsLeft = b - 1
	Lb = Fn15865(m, l2, 16)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(l0+672) >= m.MaxMem || !guarded && uint64(l0+672)|(m.MemSize.Load()-uint64(l0+672+8)) >= 1<<48 {
		panic(oob{})
	}
	Lc = *(*int64)(unsafe.Add(a, uint64(l0+672)))
	m.StepsLeft = b - 1
	Uv = Fn3895(m, l0, l2, base.I32_wrap_i64(Lb))
	a = m.M
	b = m.StepsLeft
	gD = Lc + base.I64_extend_i32_u(int32(uint32(Uv*1640531527)>>24))<<3
fZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(gD) >= m.MaxMem || !guarded && uint64(gD)|(m.MemSize.Load()-uint64(gD+8)) >= 1<<48 {
		panic(oob{})
	}
	bS = *(*int64)(unsafe.Add(a, uint64(gD)))
	if bS == 0 {
		goto f0
	}
	if guarded && uint64(bS+40) >= m.MaxMem || !guarded && uint64(bS+40)|(m.MemSize.Load()-uint64(bS+40+8)) >= 1<<48 {
		panic(oob{})
	}
	Ld = *(*int64)(unsafe.Add(a, uint64(bS+40)))
	m.StepsLeft = b - 1
	Uw = Fn15859(m, Ld, l2)
	a = m.M
	b = m.StepsLeft
	if Uw != 0 {
		gD = bS
		goto fZ
	}
	if guarded && uint64(bS+32) >= m.MaxMem || !guarded && uint64(bS+32)|(m.MemSize.Load()-uint64(bS+32+8)) >= 1<<48 {
		panic(oob{})
	}
	Le = *(*int64)(unsafe.Add(a, uint64(bS+32)))
	tL = Le
f1:
	if tL == 0 {
		goto f2
	}
f3:
	m.StepsLeft = b - 1
	Lj = Fn15865(m, l2, 16)
	a = m.M
	b = m.StepsLeft
	Lk = *(*int64)(unsafe.Add(a, uint64(l0+672)))
	m.StepsLeft = b - 1
	UB = Fn3895(m, l0, l2, base.I32_wrap_i64(Lj))
	a = m.M
	b = m.StepsLeft
	gI = Lk + base.I64_extend_i32_u(int32(uint32(UB*1640531527)>>24))<<3
f4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(gI) >= m.MaxMem || !guarded && uint64(gI)|(m.MemSize.Load()-uint64(gI+8)) >= 1<<48 {
		panic(oob{})
	}
	bT = *(*int64)(unsafe.Add(a, uint64(gI)))
	if bT == 0 {
		goto f5
	}
	if guarded && uint64(bT+40) >= m.MaxMem || !guarded && uint64(bT+40)|(m.MemSize.Load()-uint64(bT+40+8)) >= 1<<48 {
		panic(oob{})
	}
	Ll = *(*int64)(unsafe.Add(a, uint64(bT+40)))
	m.StepsLeft = b - 1
	UC = Fn15859(m, Ll, l2)
	a = m.M
	b = m.StepsLeft
	if UC != 0 {
		gI = bT
		goto f4
	}
	if guarded && uint64(bT+32) >= m.MaxMem || !guarded && uint64(bT+32)|(m.MemSize.Load()-uint64(bT+32+8)) >= 1<<48 {
		panic(oob{})
	}
	Lm = *(*int64)(unsafe.Add(a, uint64(bT+32)))
	D = Lm
f6:
	if D == 0 {
		goto f7
	}
	switch l1 - 35091 {
	case 0:
		goto f8
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46:
		goto f9
	case 10:
		goto ga
	case 14:
		goto gb
	case 22:
		cm = -22
		goto l
	case 32:
		goto gc
	case 47:
		goto gd
	default:
	}
	if l1 == 35184 {
		goto dJ
	}
f9:
	tO = 0
	m.StepsLeft = b - 1
	Fn322(m, 868508, 181, tO, tO)
	a = m.M
	b = m.StepsLeft
	cm = -25
	goto l
ds:
	m.StepsLeft = b - 1
	K6 = Fn11707(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	if K6 == 0 {
		goto ge
	}
gf:
	kr = 16
	m.StepsLeft = b - 1
	Fn1340(m, 12039784)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	K7 = Fn15865(m, l2, kr)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(l0+672) >= m.MaxMem || !guarded && uint64(l0+672)|(m.MemSize.Load()-uint64(l0+672+8)) >= 1<<48 {
		panic(oob{})
	}
	K8 = *(*int64)(unsafe.Add(a, uint64(l0+672)))
	m.StepsLeft = b - 1
	Ur = Fn3895(m, l0, l2, base.I32_wrap_i64(K7))
	a = m.M
	b = m.StepsLeft
	gB = K8 + base.I64_extend_i32_u(int32(uint32(Ur*1640531527)>>24))<<3
gg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Fk = -19
	if guarded && uint64(gB) >= m.MaxMem || !guarded && uint64(gB)|(m.MemSize.Load()-uint64(gB+8)) >= 1<<48 {
		panic(oob{})
	}
	bR = *(*int64)(unsafe.Add(a, uint64(gB)))
	if bR == 0 {
		nz = Fk
		goto bx
	}
	if guarded && uint64(bR+40) >= m.MaxMem || !guarded && uint64(bR+40)|(m.MemSize.Load()-uint64(bR+40+8)) >= 1<<48 {
		panic(oob{})
	}
	K9 = *(*int64)(unsafe.Add(a, uint64(bR+40)))
	m.StepsLeft = b - 1
	Us = Fn15859(m, K9, l2)
	a = m.M
	b = m.StepsLeft
	if Us != 0 {
		gB = bR
		goto gg
	}
	if guarded && uint64(bR+32) >= m.MaxMem || !guarded && uint64(bR+32)|(m.MemSize.Load()-uint64(bR+32+8)) >= 1<<48 {
		panic(oob{})
	}
	bm = *(*int64)(unsafe.Add(a, uint64(bR+32)))
	if bm == 0 {
		nz = Fk
		goto bx
	}
	gC = l2 + 18
	if guarded && uint64(bm+768) >= m.MaxMem || !guarded && uint64(bm+768)|(m.MemSize.Load()-uint64(bm+768+1)) >= 1<<48 {
		panic(oob{})
	}
	rc = int32(*(*uint8)(unsafe.Add(a, uint64(bm+768))))
	if rc == 0 {
		goto gh
	}
	Fl = 14
	if uint32(Fl) <= uint32(rc) {
		goto gi
	}
	Fm = rc
gj:
	tK = base.I64_extend_i32_u(Fm)
	if tK == 0 {
		goto by
	}
	if !guarded && uint64(bm+1040)|(m.MemSize.Load()-uint64(bm+1040+8)) >= 1<<48 {
		panic(oob{})
	}
	La = *(*int64)(unsafe.Add(a, uint64(bm+1040)))
	base.MemoryCopy64(m, gC, La, tK)
by:
	if guarded && uint64(bm+512) >= m.MaxMem || !guarded && uint64(bm+512)|(m.MemSize.Load()-uint64(bm+512+2)) >= 1<<48 {
		panic(oob{})
	}
	Ut = int32(*(*uint16)(unsafe.Add(a, uint64(bm+512))))
	if !guarded && uint64(l2+kr)|(m.MemSize.Load()-uint64(l2+kr+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l2+kr))) = uint16(Ut)
	nz = 0
bx:
	m.StepsLeft = b - 1
	Fn1349(m, 12039784)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		dB = nz
		goto s
	}
	Uu = 58
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(f))) = uint8(Uu)
	m.StepsLeft = b
	return nz
ge:
	m.StepsLeft = b - 1
	Up = Fn426(m, 12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Uq = Fn426(m, 16)
	a = m.M
	b = m.StepsLeft
	goto gf
gh:
	tJ = 0
	if !guarded && uint64(gC)|(m.MemSize.Load()-uint64(gC+14)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(gC)+6)) = tJ
	*(*int64)(unsafe.Add(a, uint64(gC))) = tJ
	goto by
gi:
	Fm = Fl
	goto gj
f0:
	tL = 0
	goto f1
f2:
	Lf = m.G0
	tM = Lf - 48
	m.G0 = tM
	gE = m.G1
	if guarded && uint64(gE+1512) >= m.MaxMem || !guarded && uint64(gE+1512)|(m.MemSize.Load()-uint64(gE+1512+8)) >= 1<<48 {
		panic(oob{})
	}
	Lg = *(*int64)(unsafe.Add(a, uint64(gE+1512)))
	Fn = 0
	m.StepsLeft = b - 1
	Ux = Fn7521(m, Lg, 1672448, 12, Fn)
	a = m.M
	b = m.StepsLeft
	if Ux == Fn {
		goto gk
	}
gl:
	m.G0 = tM + 48
	Lh = m.G0
	tN = Lh - 48
	m.G0 = tN
	gG = m.G1
	if guarded && uint64(gG+1512) >= m.MaxMem || !guarded && uint64(gG+1512)|(m.MemSize.Load()-uint64(gG+1512+8)) >= 1<<48 {
		panic(oob{})
	}
	Li = *(*int64)(unsafe.Add(a, uint64(gG+1512)))
	Fo = 0
	m.StepsLeft = b - 1
	Uz = Fn7521(m, Li, 1672448, 16, Fo)
	a = m.M
	b = m.StepsLeft
	if Uz == Fo {
		goto gm
	}
gn:
	m.G0 = tN + 48
	goto f3
gk:
	gF = gE + 44
	if guarded && uint64(gF) >= m.MaxMem || !guarded && uint64(gF)|(m.MemSize.Load()-uint64(gF+4)) >= 1<<48 {
		panic(oob{})
	}
	Uy = *(*int32)(unsafe.Add(a, uint64(gF)))
	*(*int32)(unsafe.Add(a, uint64(gF))) = Uy | 256
	goto gl
gm:
	gH = gG + 44
	if guarded && uint64(gH) >= m.MaxMem || !guarded && uint64(gH)|(m.MemSize.Load()-uint64(gH+4)) >= 1<<48 {
		panic(oob{})
	}
	UA = *(*int32)(unsafe.Add(a, uint64(gH)))
	*(*int32)(unsafe.Add(a, uint64(gH))) = UA | 256
	goto gn
f5:
	D = 0
	goto f6
f7:
	cm = -19
	goto l
gd:
	if guarded && uint64(D+1136) >= m.MaxMem || !guarded && uint64(D+1136)|(m.MemSize.Load()-uint64(D+1136+4)) >= 1<<48 {
		panic(oob{})
	}
	UH = *(*int32)(unsafe.Add(a, uint64(D+1136)))
	if !guarded && uint64(l2+16)|(m.MemSize.Load()-uint64(l2+16+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l2+16))) = UH
	cm = 0
	goto l
gc:
	if guarded && uint64(D+208) >= m.MaxMem || !guarded && uint64(D+208)|(m.MemSize.Load()-uint64(D+208+4)) >= 1<<48 {
		panic(oob{})
	}
	UG = *(*int32)(unsafe.Add(a, uint64(D+208)))
	if !guarded && uint64(l2+16)|(m.MemSize.Load()-uint64(l2+16+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l2+16))) = UG
	cm = 0
	goto l
gb:
	if guarded && uint64(D+56) >= m.MaxMem || !guarded && uint64(D+56)|(m.MemSize.Load()-uint64(D+56+4)) >= 1<<48 {
		panic(oob{})
	}
	UF = *(*int32)(unsafe.Add(a, uint64(D+56)))
	if !guarded && uint64(l2+16)|(m.MemSize.Load()-uint64(l2+16+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l2+16))) = UF
	cm = 0
	goto l
ga:
	Fu = 0
	if !guarded && uint64(l2+16)|(m.MemSize.Load()-uint64(l2+16+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l2+16))) = Fu
	cm = Fu
	goto l
f8:
	if guarded && uint64(D+160) >= m.MaxMem || !guarded && uint64(D+160)|(m.MemSize.Load()-uint64(D+160+4)) >= 1<<48 {
		panic(oob{})
	}
	UD = *(*int32)(unsafe.Add(a, uint64(D+160)))
	if !guarded && uint64(D+448)|(m.MemSize.Load()-uint64(D+448+2)) >= 1<<48 {
		panic(oob{})
	}
	UE = int32(*(*uint16)(unsafe.Add(a, uint64(D+448))))
	rd = UD&-197441 | UE&768
	ex = D + 152
	if guarded && uint64(ex) >= m.MaxMem || !guarded && uint64(ex)|(m.MemSize.Load()-uint64(ex+8)) >= 1<<48 {
		panic(oob{})
	}
	Ln = *(*int64)(unsafe.Add(a, uint64(ex)))
	if base.I32_wrap_i64(Ln&1) != 0 {
		goto gp
	}
	Ft = rd
gq:
	if !guarded && uint64(l2+16)|(m.MemSize.Load()-uint64(l2+16+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l2+16))) = uint16(Ft)
	cm = 0
	goto l
gp:
	Lo = *(*int64)(unsafe.Add(a, uint64(ex)))
	Fp = rd | 64
	if !guarded && uint64(D+728)|(m.MemSize.Load()-uint64(D+728+4)) >= 1<<48 {
		panic(oob{})
	}
	Fq = *(*int32)(unsafe.Add(a, uint64(D+728)))
	if Fq != 0 {
		goto gr
	}
	Fr = Fp
gs:
	if Fq == 6 {
		goto gt
	}
	re = Fr
gu:
	Lp = *(*int64)(unsafe.Add(a, uint64(ex)))
	if Lp&4 == 0 {
		goto gv
	}
	Fs = re
gw:
	Ft = base.I32_wrap_i64(Lo)<<13&131072 | Fs
	goto gq
gr:
	Fr = rd
	goto gs
gt:
	re = Fp
	goto gu
gv:
	Fs = re | 65536
	goto gw
d5:
	m.StepsLeft = b - 1
	UI = Fn426(m, 12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	UJ = Fn426(m, 16)
	a = m.M
	b = m.StepsLeft
	goto d6
bz:
	*(*int64)(unsafe.Add(a, uint64(d+96))) = 880532
	*(*int32)(unsafe.Add(a, uint64(d)+88)) = 248
	*(*int64)(unsafe.Add(a, uint64(d)+80)) = 880206
	EV = d + 80
	Tz = m.G0
	EW = 16
	f7 = Tz - EW
	m.G0 = f7
	if guarded && uint64(f7) >= m.MaxMem || !guarded && uint64(f7)|(m.MemSize.Load()-uint64(f7+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f7)+8)) = EV
	m.StepsLeft = b - 1
	Fn1424(m, 880261, EV)
	a = m.M
	b = m.StepsLeft
	m.G0 = f7 + EW
	m.StepsLeft = b - 1
	Fn319(m, 880310, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	if guarded && uint64(d - -64) >= m.MaxMem || !guarded && uint64(d - -64)|(m.MemSize.Load()-uint64(d - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d - -64))) = 880532
	*(*int32)(unsafe.Add(a, uint64(d)+56)) = 248
	*(*int64)(unsafe.Add(a, uint64(d)+48)) = 880206
	ET = d + 48
	Ty = m.G0
	EU = 16
	f6 = Ty - EU
	m.G0 = f6
	if guarded && uint64(f6) >= m.MaxMem || !guarded && uint64(f6)|(m.MemSize.Load()-uint64(f6+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f6)+8)) = ET
	m.StepsLeft = b - 1
	Fn1424(m, 880261, ET)
	a = m.M
	b = m.StepsLeft
	m.G0 = f6 + EU
	m.StepsLeft = b - 1
	Fn319(m, 880310, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d9:
	base.MemoryFill64(m, tP+(od-gJ), int32(0), gJ)
	goto ea
eb:
	oc = -14
	rb = d
	f5 = f
	tC = h
	goto bw
ec:
	oc = -12
	rb = d
	f5 = f
	tC = h
	goto bw
ed:
	tT = e + 8
	oe = 136
	if 281474976710520 < uint64(l3) {
		gK = oe
		goto gx
	}
	tU = 0
	m.StepsLeft = b - 1
	tV = Fn254(m, tT, l3, oe)
	a = m.M
	b = m.StepsLeft
	if tV == tU {
		tW = tU
		goto gy
	}
	gK = tV
gx:
	if gK != 0 {
		goto gz
	}
gA:
	tW = gK
gy:
	if tW != 0 {
		goto gB
	}
	UK = 0
	if guarded && uint64(e+143) >= m.MaxMem || !guarded && uint64(e+143)|(m.MemSize.Load()-uint64(e+143+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e+143))) = uint8(UK)
	UL = *(*int32)(unsafe.Add(a, uint64(d)+136))
	g = UL
	goto ee
gz:
	base.MemoryFill64(m, tT+(oe-gK), int32(0), gK)
	goto gA
gB:
	gz = -14
	f2 = d
	f3 = e
	f4 = f
	gA = h
	goto M
br:
	m.G2 = Fw
	goto eg
eh:
	gz = -19
	f2 = d
	f3 = e
	f4 = f
	gA = h
	goto M
aM:
	Lz = 12043336
	tX = 0
	LA = m.G1
	if !guarded && m.MemSize.Load() < uint64(_consts[11]) {
		panic(oob{})
	}
	LB = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[12])), base.Ui64(tX), base.Ui64(LA)))
	if LB != tX {
		goto gC
	}
gD:
	FA = 1
	UR = int32(*(*uint8)(unsafe.Add(a, uint64(c+2073))))
	if UR == 0 {
		rf = FA
		goto ew
	}
	rg = FA
	goto bs
ei:
	if guarded && uint64(c+1800) >= m.MaxMem || !guarded && uint64(c+1800)|(m.MemSize.Load()-uint64(c+1800+8)) >= 1<<48 {
		panic(oob{})
	}
	Ly = *(*int64)(unsafe.Add(a, uint64(c+1800)))
	if Ly == 0 {
		goto aM
	}
	goto ej
ek:
	if int64(1)<<(uint(base.I64_extend_i32_u(g))%64)&576478690278375424 != 0 {
		goto aM
	}
	goto el
i:
	if guarded && uint64(kv+28) >= m.MaxMem || !guarded && uint64(kv+28)|(m.MemSize.Load()-uint64(kv+28+4)) >= 1<<48 {
		panic(oob{})
	}
	UQ = *(*int32)(unsafe.Add(a, uint64(kv+28)))
	if UQ&ci == 0 {
		goto ev
	}
	goto aM
er:
	ci = 512
	goto i
em:
	ci = 256
	goto i
et:
	ci = 128
	goto i
eq:
	ci = 64
	goto i
ep:
	ci = 32
	goto i
en:
	ci = 16
	goto i
eu:
	ci = 8
	goto i
eo:
	ci = 4
	goto i
es:
	ci = 2
	goto i
gC:
	m.StepsLeft = b - 1
	Fn1321(m, Lz)
	a = m.M
	b = m.StepsLeft
	goto gD
ey:
	m.StepsLeft = b - 1
	Fn1321(m, kw)
	a = m.M
	b = m.StepsLeft
	goto ez
gE:
	UU = *(*int32)(unsafe.Add(a, uint64(d)+140))
	FC = UU
	goto eB
eA:
	tZ = d + 140
	kx = 4
	t0 = l3 + kx
	if 281474976710652 < uint64(t0) {
		gN = kx
		goto gF
	}
	t1 = 0
	m.StepsLeft = b - 1
	t2 = Fn254(m, tZ, t0, kx)
	a = m.M
	b = m.StepsLeft
	if t2 == t1 {
		t3 = t1
		goto gG
	}
	gN = t2
gF:
	if gN != 0 {
		goto gH
	}
gI:
	t3 = gN
gG:
	if t3 == 0 {
		goto gE
	}
	bB = -14
	Y = c
	bx = l3
	ar = d
	am = e
	a1 = f
	bQ = i
	a2 = h
	goto j
gH:
	base.MemoryFill64(m, tZ+(kx-gN), int32(0), gN)
	goto gI
eD:
	gP = gO + 44
	if guarded && uint64(gP) >= m.MaxMem || !guarded && uint64(gP)|(m.MemSize.Load()-uint64(gP+4)) >= 1<<48 {
		panic(oob{})
	}
	UV = *(*int32)(unsafe.Add(a, uint64(gP)))
	*(*int32)(unsafe.Add(a, uint64(gP))) = UV | 256
	goto eE
eF:
	bB = -19
	Y = c
	bx = l3
	ar = d
	am = e
	a1 = f
	bQ = i
	a2 = h
	goto j
eG:
	m.StepsLeft = b - 1
	FG = m.T0[t6].(func(*base.Module, int64) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	if FG < 0 {
		bB = FG
		Y = c
		bx = l3
		ar = d
		am = e
		a1 = f
		bQ = i
		a2 = h
		goto j
	}
	goto eH
fI:
	Tj = m.G0
	bh = Tj - 16
	m.G0 = bh
	q8 = 0
	if guarded && uint64(bh) >= m.MaxMem || !guarded && uint64(bh)|(m.MemSize.Load()-uint64(bh+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bh)+8)) = q8
	*(*int64)(unsafe.Add(a, uint64(bh))) = q8
	nr = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(nr+536) >= m.MaxMem || !guarded && uint64(nr+536)|(m.MemSize.Load()-uint64(nr+536+8)) >= 1<<48 {
		panic(oob{})
	}
	Tk = *(*int64)(unsafe.Add(a, uint64(nr+536)))
	if Tk == q8 {
		goto gJ
	}
	q9 = 16
	if 281474976710640 < uint64(l3) {
		jt = q9
		goto gK
	}
	EF = 0
	m.StepsLeft = b - 1
	EG = Fn254(m, bh, l3, q9)
	a = m.M
	b = m.StepsLeft
	if EG == EF {
		EH = EF
		goto gL
	}
	jt = EG
gK:
	if jt != 0 {
		goto gM
	}
gN:
	EH = jt
gL:
	if EH != 0 {
		goto gO
	}
	KE = -22
	KF = *(*int32)(unsafe.Add(a, uint64(bh)+8))
	if KF == 0 {
		kp = KE
		goto aa
	}
	if KF&1 != 0 {
		kp = KE
		goto aa
	}
	KG = 0
	*(*int32)(unsafe.Add(a, uint64(bh)+12)) = KG
	*(*int32)(unsafe.Add(a, uint64(bh)+4)) = KG
	ns = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(ns+536) >= m.MaxMem || !guarded && uint64(ns+536)|(m.MemSize.Load()-uint64(ns+536+8)) >= 1<<48 {
		panic(oob{})
	}
	Tl = *(*int64)(unsafe.Add(a, uint64(ns+536)))
	m.StepsLeft = b - 1
	ab6 = m.T0[Tl].(func(*base.Module, int64, int64) int32)(m, c, bh)
	a = m.M
	b = m.StepsLeft
	kp = ab6
aa:
	m.G0 = bh + 16
	s = kp
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
fH:
	Tf = m.G0
	bO = Tf - 16
	m.G0 = bO
	Tg = *(*int64)(unsafe.Add(a, _consts[20]))
	if guarded && uint64(bO) >= m.MaxMem || !guarded && uint64(bO)|(m.MemSize.Load()-uint64(bO+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bO)+8)) = Tg
	Th = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint64(bO))) = Th
	nq = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(nq+528) >= m.MaxMem || !guarded && uint64(nq+528)|(m.MemSize.Load()-uint64(nq+528+8)) >= 1<<48 {
		panic(oob{})
	}
	EB = *(*int64)(unsafe.Add(a, uint64(nq+528)))
	if EB == 0 {
		tB = J
		goto bB
	}
	m.StepsLeft = b - 1
	KC = m.T0[EB].(func(*base.Module, int64, int64) int32)(m, c, bO)
	a = m.M
	b = m.StepsLeft
	if KC != 0 {
		tB = KC
		goto bB
	}
	ab3 = *(*int32)(unsafe.Add(a, uint64(bO)+12))
	if ab3 != 0 {
		goto gP
	}
gQ:
	ED = 16
	if 281474976710640 < uint64(l3) {
		EE = ED
		goto gR
	}
	m.StepsLeft = b - 1
	Ti = Fn255(m, l3, bO, ED)
	a = m.M
	b = m.StepsLeft
	EE = Ti
gR:
	if EE == 0 {
		goto gS
	}
	KD = -14
gT:
	tB = KD
bB:
	m.G0 = bO + 16
	s = tB
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
fG:
	S5 = m.G0
	aq = S5 - 16
	m.G0 = aq
	bN = *(*int64)(unsafe.Add(a, uint64(c+1840)))
	q6 = 0
	if guarded && uint64(aq) >= m.MaxMem || !guarded && uint64(aq)|(m.MemSize.Load()-uint64(aq+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aq)+8)) = q6
	*(*int64)(unsafe.Add(a, uint64(aq))) = q6
	if bN == q6 {
		goto aN
	}
	if guarded && uint64(bN+528) >= m.MaxMem || !guarded && uint64(bN+528)|(m.MemSize.Load()-uint64(bN+528+8)) >= 1<<48 {
		panic(oob{})
	}
	jq = *(*int64)(unsafe.Add(a, uint64(bN+528)))
	if jq == 0 {
		goto aN
	}
	if guarded && uint64(jq+488) >= m.MaxMem || !guarded && uint64(jq+488)|(m.MemSize.Load()-uint64(jq+488+8)) >= 1<<48 {
		panic(oob{})
	}
	S6 = *(*int64)(unsafe.Add(a, uint64(jq+488)))
	if S6 == 0 {
		goto aN
	}
	Kz = 1
gU:
	q7 = 16
	if 281474976710640 < uint64(l3) {
		jr = q7
		goto gV
	}
	Eu = 0
	m.StepsLeft = b - 1
	Ev = Fn254(m, aq, l3, q7)
	a = m.M
	b = m.StepsLeft
	if Ev == Eu {
		Ew = Eu
		goto gW
	}
	jr = Ev
gV:
	if jr != 0 {
		goto gX
	}
gY:
	Ew = jr
gW:
	if Ew != 0 {
		goto gZ
	}
	dA = -22
	tA = *(*int32)(unsafe.Add(a, uint64(aq)+4))
	if 6 < uint32(tA) {
		bA = dA
		goto g
	}
	KA = int32(1) << (uint(tA) % 32)
	if KA&22 == 0 {
		goto g0
	}
	abV = *(*int32)(unsafe.Add(a, uint64(aq)+12))
	if abV != 1 {
		bA = dA
		goto g
	}
	abW = *(*int32)(unsafe.Add(a, uint64(aq)+8))
	if abW != 1 {
		bA = dA
		goto g
	}
	js = 1
bC:
	m.StepsLeft = b - 1
	nn = Fn3268(m, js, 1060032)
	a = m.M
	b = m.StepsLeft
	if nn == 0 {
		goto g1
	}
	if 2147483648 <= uint64(js) {
		goto g2
	}
	m.StepsLeft = b - 1
	S8 = Fn8318(m, nn, l3+16, js)
	a = m.M
	b = m.StepsLeft
	if S8 == 0 {
		Ey = nn
		goto g3
	}
bD:
	m.StepsLeft = b - 1
	Fn3244(m, nn)
	a = m.M
	b = m.StepsLeft
	Ey = -14
g3:
	fZ = Ey
g4:
	if 18446744073709547521 <= uint64(fZ) {
		goto g5
	}
	if Kz != 0 {
		goto g6
	}
	np = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(np+560) >= m.MaxMem || !guarded && uint64(np+560)|(m.MemSize.Load()-uint64(np+560+8)) >= 1<<48 {
		panic(oob{})
	}
	Te = *(*int64)(unsafe.Add(a, uint64(np+560)))
	m.StepsLeft = b - 1
	ab2 = m.T0[Te].(func(*base.Module, int64, int64, int64) int32)(m, c, aq, fZ)
	a = m.M
	b = m.StepsLeft
	KB = ab2
g7:
	m.StepsLeft = b - 1
	Fn3244(m, fZ)
	a = m.M
	b = m.StepsLeft
	bA = KB
g:
	m.G0 = aq + 16
	s = bA
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
fF:
	SU = m.G0
	al = SU - 16
	m.G0 = al
	bM = *(*int64)(unsafe.Add(a, uint64(c+1840)))
	q2 = 0
	if guarded && uint64(al) >= m.MaxMem || !guarded && uint64(al)|(m.MemSize.Load()-uint64(al+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(al)+8)) = q2
	*(*int64)(unsafe.Add(a, uint64(al))) = q2
	if bM == q2 {
		goto aO
	}
	if guarded && uint64(bM+528) >= m.MaxMem || !guarded && uint64(bM+528)|(m.MemSize.Load()-uint64(bM+528+8)) >= 1<<48 {
		panic(oob{})
	}
	jn = *(*int64)(unsafe.Add(a, uint64(bM+528)))
	if jn == 0 {
		goto aO
	}
	if guarded && uint64(jn+488) >= m.MaxMem || !guarded && uint64(jn+488)|(m.MemSize.Load()-uint64(jn+488+8)) >= 1<<48 {
		panic(oob{})
	}
	SV = *(*int64)(unsafe.Add(a, uint64(jn+488)))
	if SV == 0 {
		goto aO
	}
	Kw = 1
g8:
	q3 = 16
	if 281474976710640 < uint64(l3) {
		jo = q3
		goto g9
	}
	En = 0
	m.StepsLeft = b - 1
	Eo = Fn254(m, al, l3, q3)
	a = m.M
	b = m.StepsLeft
	if Eo == En {
		Ep = En
		goto ha
	}
	jo = Eo
g9:
	if jo != 0 {
		goto hb
	}
hc:
	Ep = jo
ha:
	if Ep != 0 {
		goto hd
	}
	dz = -22
	tx = *(*int32)(unsafe.Add(a, uint64(al)+4))
	if 6 < uint32(tx) {
		bz = dz
		goto h
	}
	Kx = int32(1) << (uint(tx) % 32)
	if Kx&22 == 0 {
		goto he
	}
	abN = *(*int32)(unsafe.Add(a, uint64(al)+12))
	if abN != 1 {
		bz = dz
		goto h
	}
	abO = *(*int32)(unsafe.Add(a, uint64(al)+8))
	if abO != 1 {
		bz = dz
		goto h
	}
	q4 = 1
bE:
	m.StepsLeft = b - 1
	jp = Fn3267(m, q4, 1052096)
	a = m.M
	b = m.StepsLeft
	if jp == 0 {
		goto hf
	}
	if Kw != 0 {
		goto hg
	}
	nl = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(nl+552) >= m.MaxMem || !guarded && uint64(nl+552)|(m.MemSize.Load()-uint64(nl+552+8)) >= 1<<48 {
		panic(oob{})
	}
	S2 = *(*int64)(unsafe.Add(a, uint64(nl+552)))
	m.StepsLeft = b - 1
	abS = m.T0[S2].(func(*base.Module, int64, int64, int64) int32)(m, c, al, jp)
	a = m.M
	b = m.StepsLeft
	ty = abS
hh:
	if ty != 0 {
		tz = ty
		goto bF
	}
	d6 = int64(*(*uint32)(unsafe.Add(a, uint64(al)+12)))
	if 5 <= uint64(d6) {
		goto hi
	}
	Et = l3 + 16
	if 281474976710656 < uint64(d6) {
		q5 = d6
		goto bG
	}
	if uint64(281474976710656-d6) < uint64(Et) {
		q5 = d6
		goto bG
	}
	m.StepsLeft = b - 1
	S4 = Fn255(m, Et, jp, d6)
	a = m.M
	b = m.StepsLeft
	q5 = S4
bG:
	if q5 == 0 {
		goto hj
	}
	Ky = -14
hk:
	tz = Ky
bF:
	m.StepsLeft = b - 1
	Fn3244(m, jp)
	a = m.M
	b = m.StepsLeft
	bz = tz
h:
	m.G0 = al + 16
	s = bz
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
fE:
	SD = m.G0
	C = SD - 224
	m.G0 = C
	base.MemoryFill64(m, C+24, int32(0), int64(104))
	abD = int32(*(*uint8)(unsafe.Add(a, uint64(c+2073))))
	if abD != 0 {
		goto ab
	}
	SE = *(*int64)(unsafe.Add(a, uint64(c+1800)))
	if SE != 0 {
		goto ab
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[11]) {
		panic(oob{})
	}
	SF = *(*int64)(unsafe.Add(a, _consts[12]))
	if 7 < uint64(SF) {
		goto ab
	}
	abE = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if abE != 0 {
		goto ab
	}
	abF = 1
	*(*uint8)(unsafe.Add(a, _consts[17])) = uint8(abF)
	D6 = 880315
	if guarded && uint64(C) >= m.MaxMem || !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(C))) = D6
	Kv = 72
	if !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(C)+8)) = Kv
	m.StepsLeft = b - 1
	Fn322(m, D6, Kv, 880226, C)
	a = m.M
	b = m.StepsLeft
ab:
	nd = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(nd+512) >= m.MaxMem || !guarded && uint64(nd+512)|(m.MemSize.Load()-uint64(nd+512+8)) >= 1<<48 {
		panic(oob{})
	}
	SG = *(*int64)(unsafe.Add(a, uint64(nd+512)))
	if SG == 0 {
		ev = J
		goto C
	}
	D7 = C + 24
	qX = 48
	if 281474976710608 < uint64(l3) {
		ji = qX
		goto hl
	}
	D8 = 0
	m.StepsLeft = b - 1
	D9 = Fn254(m, D7, l3, qX)
	a = m.M
	b = m.StepsLeft
	if D9 == D8 {
		Ea = D8
		goto hm
	}
	ji = D9
hl:
	if ji != 0 {
		goto hn
	}
ho:
	Ea = ji
hm:
	if Ea != 0 {
		ev = -14
		goto C
	}
	tw = -22
	if guarded && uint64(C) >= m.MaxMem || !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+40)) >= 1<<48 {
		panic(oob{})
	}
	abG = int32(*(*uint8)(unsafe.Add(a, uint64(C)+39)))
	if abG != 4 {
		ev = tw
		goto C
	}
	qY = C + 128
	ne = 96
	base.MemoryFill64(m, qY, int32(0), ne)
	if 281474976710560 < uint64(l3) {
		jj = ne
		goto hp
	}
	Eb = 0
	m.StepsLeft = b - 1
	Ec = Fn254(m, qY, l3, ne)
	a = m.M
	b = m.StepsLeft
	if Ec == Eb {
		Ed = Eb
		goto hq
	}
	jj = Ec
hp:
	if jj != 0 {
		goto hr
	}
hs:
	Ed = jj
hq:
	if Ed != 0 {
		goto ht
	}
	if !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+176)) >= 1<<48 {
		panic(oob{})
	}
	SH = *(*int64)(unsafe.Add(a, uint64(C)+168))
	*(*int64)(unsafe.Add(a, uint64(C)+64)) = SH
	SI = *(*int64)(unsafe.Add(a, uint64(C)+160))
	*(*int64)(unsafe.Add(a, uint64(C)+56)) = SI
	SJ = *(*int64)(unsafe.Add(a, uint64(C)+152))
	*(*int64)(unsafe.Add(a, uint64(C)+48)) = SJ
	SK = *(*int64)(unsafe.Add(a, uint64(C)+144))
	*(*int64)(unsafe.Add(a, uint64(C)+40)) = SK
	SL = *(*int64)(unsafe.Add(a, uint64(C)+136))
	*(*int64)(unsafe.Add(a, uint64(C)+32)) = SL
	SM = *(*int64)(unsafe.Add(a, uint64(C)+128))
	*(*int64)(unsafe.Add(a, uint64(C)+24)) = SM
	qZ = C + 72
	Ee = base.I64_extend_i32_u(int32(4))
	if guarded {
		if uint64(C+176) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(qZ) >= m.MaxMem {
			panic(oob{})
		}
	}
	dl = C + 176
	nf = 1
	fW = qZ
hu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(dl)|(m.MemSize.Load()-uint64(dl+4)) >= 1<<48 {
		panic(oob{})
	}
	Ef = int64(*(*uint32)(unsafe.Add(a, uint64(dl))))
	if !guarded && uint64(fW)|(m.MemSize.Load()-uint64(fW+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(fW))) = Ef
	if uint64(nf) < uint64(Ee) {
		goto hv
	}
hw:
	Eg = 8
	if uint64(nf+1) < uint64(Ee) {
		dl = dl + Eg
		nf = nf + 2
		fW = fW + Eg
		goto hu
	}
	jk = qZ + base.I64_extend_i32_u(int32(1))<<3
	if guarded && uint64(jk) >= m.MaxMem || !guarded && uint64(jk)|(m.MemSize.Load()-uint64(jk+8)) >= 1<<48 {
		panic(oob{})
	}
	SO = *(*int64)(unsafe.Add(a, uint64(jk)))
	*(*int64)(unsafe.Add(a, uint64(jk))) = SO & int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(-125)))%64))
	q0 = C + 88
	Eh = base.I64_extend_i32_u(int32(4))
	if guarded {
		if uint64(C+192) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(q0) >= m.MaxMem {
			panic(oob{})
		}
	}
	dm = C + 192
	ng = 1
	fX = q0
hx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(dm)|(m.MemSize.Load()-uint64(dm+4)) >= 1<<48 {
		panic(oob{})
	}
	Ei = int64(*(*uint32)(unsafe.Add(a, uint64(dm))))
	if !guarded && uint64(fX)|(m.MemSize.Load()-uint64(fX+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(fX))) = Ei
	if uint64(ng) < uint64(Eh) {
		goto hy
	}
hz:
	Ej = 8
	if uint64(ng+1) < uint64(Eh) {
		dm = dm + Ej
		ng = ng + 2
		fX = fX + Ej
		goto hx
	}
	jl = q0 + base.I64_extend_i32_u(int32(1))<<3
	if guarded && uint64(jl) >= m.MaxMem || !guarded && uint64(jl)|(m.MemSize.Load()-uint64(jl+8)) >= 1<<48 {
		panic(oob{})
	}
	SQ = *(*int64)(unsafe.Add(a, uint64(jl)))
	*(*int64)(unsafe.Add(a, uint64(jl))) = SQ & int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(-125)))%64))
	q1 = C + 104
	Ek = base.I64_extend_i32_u(int32(4))
	if guarded {
		if uint64(C+208) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(q1) >= m.MaxMem {
			panic(oob{})
		}
	}
	dn = C + 208
	nh = 1
	fY = q1
hA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(dn)|(m.MemSize.Load()-uint64(dn+4)) >= 1<<48 {
		panic(oob{})
	}
	El = int64(*(*uint32)(unsafe.Add(a, uint64(dn))))
	if !guarded && uint64(fY)|(m.MemSize.Load()-uint64(fY+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(fY))) = El
	if uint64(nh) < uint64(Ek) {
		goto hB
	}
hC:
	Em = 8
	if uint64(nh+1) < uint64(Ek) {
		dn = dn + Em
		nh = nh + 2
		fY = fY + Em
		goto hA
	}
	jm = q1 + base.I64_extend_i32_u(int32(1))<<3
	if guarded && uint64(jm) >= m.MaxMem || !guarded && uint64(jm)|(m.MemSize.Load()-uint64(jm+8)) >= 1<<48 {
		panic(oob{})
	}
	SS = *(*int64)(unsafe.Add(a, uint64(jm)))
	*(*int64)(unsafe.Add(a, uint64(jm))) = SS & int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(-125)))%64))
	abH = int32(*(*uint8)(unsafe.Add(a, uint64(C)+39)))
	if abH != 4 {
		ev = tw
		goto C
	}
	abI = int32(*(*uint8)(unsafe.Add(a, uint64(C)+41)))
	abJ = int32(*(*uint8)(unsafe.Add(a, uint64(C)+42)))
	if abI|abJ != 0 {
		ev = tw
		goto C
	}
	ni = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(ni+512) >= m.MaxMem || !guarded && uint64(ni+512)|(m.MemSize.Load()-uint64(ni+512+8)) >= 1<<48 {
		panic(oob{})
	}
	ST = *(*int64)(unsafe.Add(a, uint64(ni+512)))
	m.StepsLeft = b - 1
	abK = m.T0[ST].(func(*base.Module, int64, int64) int32)(m, c, C+24)
	a = m.M
	b = m.StepsLeft
	ev = abK
C:
	m.G0 = C + 224
	s = ev
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
fD:
	d4 = m.G0
	G = d4 - 224
	m.G0 = G
	abu = int32(*(*uint8)(unsafe.Add(a, uint64(c+2073))))
	if abu != 0 {
		goto ac
	}
	Sl = *(*int64)(unsafe.Add(a, uint64(c+1800)))
	if Sl != 0 {
		goto ac
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[11]) {
		panic(oob{})
	}
	Sm = *(*int64)(unsafe.Add(a, _consts[12]))
	if 7 < uint64(Sm) {
		goto ac
	}
	abv = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if abv != 0 {
		goto ac
	}
	abw = 1
	*(*uint8)(unsafe.Add(a, _consts[17])) = uint8(abw)
	DR = 880315
	if guarded && uint64(G) >= m.MaxMem || !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(G))) = DR
	Kq = 72
	if !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(G)+8)) = Kq
	m.StepsLeft = b - 1
	Fn322(m, DR, Kq, 880226, G)
	a = m.M
	b = m.StepsLeft
ac:
	base.MemoryFill64(m, G+24, int32(0), int64(104))
	mZ = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(mZ+504) >= m.MaxMem || !guarded && uint64(mZ+504)|(m.MemSize.Load()-uint64(mZ+504+8)) >= 1<<48 {
		panic(oob{})
	}
	Sn = *(*int64)(unsafe.Add(a, uint64(mZ+504)))
	if Sn == 0 {
		ko = J
		goto ad
	}
	DS = G + 24
	qW = 48
	if 281474976710608 < uint64(l3) {
		jh = qW
		goto hD
	}
	DT = 0
	m.StepsLeft = b - 1
	DU = Fn254(m, DS, l3, qW)
	a = m.M
	b = m.StepsLeft
	if DU == DT {
		DV = DT
		goto hE
	}
	jh = DU
hD:
	if jh != 0 {
		goto hF
	}
hG:
	DV = jh
hE:
	if DV != 0 {
		goto hH
	}
	if guarded && uint64(G) >= m.MaxMem || !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+40)) >= 1<<48 {
		panic(oob{})
	}
	abx = int32(*(*uint8)(unsafe.Add(a, uint64(G)+39)))
	base.MemoryFill64(m, G+24, int32(0), int64(104))
	if abx != 4 {
		goto hI
	}
	m0 = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(m0+504) >= m.MaxMem || !guarded && uint64(m0+504)|(m.MemSize.Load()-uint64(m0+504+8)) >= 1<<48 {
		panic(oob{})
	}
	Sp = *(*int64)(unsafe.Add(a, uint64(m0+504)))
	m.StepsLeft = b - 1
	Ks = m.T0[Sp].(func(*base.Module, int64, int64) int32)(m, c, G+24)
	a = m.M
	b = m.StepsLeft
	if Ks < 0 {
		ko = Ks
		goto ad
	}
	Kt = 0
	if !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+44)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(G)+43)) = uint8(Kt)
	*(*uint16)(unsafe.Add(a, uint64(G)+41)) = uint16(Kt)
	abz = 4
	*(*uint8)(unsafe.Add(a, uint64(G)+39)) = uint8(abz)
	*(*int32)(unsafe.Add(a, uint64(G)+24)) = 76
	base.MemoryCopy64(m, G+128, G+24, int64(96))
	if guarded {
		if uint64(d4)+uint64(_consts[22]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(d4)+uint64(_consts[23]) >= m.MaxMem {
			panic(oob{})
		}
	}
	m1 = 3
	m2 = 0
	DY = 2
hJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = G + 176 + m2
	di = G + 72 + m2
	if !guarded && uint64(di)|(m.MemSize.Load()-uint64(di+8)) >= 1<<48 {
		panic(oob{})
	}
	Sq = *(*int64)(unsafe.Add(a, uint64(di)))
	if !guarded && uint64(bt)|(m.MemSize.Load()-uint64(bt+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint32)(unsafe.Add(a, uint64(bt))) = uint32(Sq)
	if uint64(m1-2) < 4 {
		goto hK
	}
hL:
	fT = 8
	if !guarded && uint64(di+fT)|(m.MemSize.Load()-uint64(di+fT+8)) >= 1<<48 {
		panic(oob{})
	}
	Ss = *(*int64)(unsafe.Add(a, uint64(di+fT)))
	if !guarded && uint64(bt+fT)|(m.MemSize.Load()-uint64(bt+fT+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint32)(unsafe.Add(a, uint64(bt+fT))) = uint32(Ss)
	if uint64(m1) < 4 {
		goto hM
	}
hN:
	DZ = DY - 2
	if DZ != 0 {
		m1 = m1 + 4
		m2 = m2 + 16
		DY = DZ
		goto hJ
	}
	m4 = G + 188
	if !guarded && uint64(m4)|(m.MemSize.Load()-uint64(m4+4)) >= 1<<48 {
		panic(oob{})
	}
	abA = *(*int32)(unsafe.Add(a, uint64(m4)))
	*(*int32)(unsafe.Add(a, uint64(m4))) = abA & 536870911
	if guarded {
		if uint64(d4)+uint64(_consts[24]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(d4)+uint64(_consts[25]) >= m.MaxMem {
			panic(oob{})
		}
	}
	m5 = 3
	m6 = 0
	D0 = 2
hO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = G + 192 + m6
	dj = G + 88 + m6
	if !guarded && uint64(dj)|(m.MemSize.Load()-uint64(dj+8)) >= 1<<48 {
		panic(oob{})
	}
	Su = *(*int64)(unsafe.Add(a, uint64(dj)))
	if !guarded && uint64(bu)|(m.MemSize.Load()-uint64(bu+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint32)(unsafe.Add(a, uint64(bu))) = uint32(Su)
	if uint64(m5-2) < 4 {
		goto hP
	}
hQ:
	fU = 8
	if !guarded && uint64(dj+fU)|(m.MemSize.Load()-uint64(dj+fU+8)) >= 1<<48 {
		panic(oob{})
	}
	Sw = *(*int64)(unsafe.Add(a, uint64(dj+fU)))
	if !guarded && uint64(bu+fU)|(m.MemSize.Load()-uint64(bu+fU+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint32)(unsafe.Add(a, uint64(bu+fU))) = uint32(Sw)
	if uint64(m5) < 4 {
		goto hR
	}
hS:
	D1 = D0 - 2
	if D1 != 0 {
		m5 = m5 + 4
		m6 = m6 + 16
		D0 = D1
		goto hO
	}
	m8 = G + 204
	if !guarded && uint64(m8)|(m.MemSize.Load()-uint64(m8+4)) >= 1<<48 {
		panic(oob{})
	}
	abB = *(*int32)(unsafe.Add(a, uint64(m8)))
	*(*int32)(unsafe.Add(a, uint64(m8))) = abB & 536870911
	if guarded {
		if uint64(d4)+uint64(_consts[26]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(d4)+uint64(_consts[10]) >= m.MaxMem {
			panic(oob{})
		}
	}
	m9 = 3
	na = 0
	D2 = 2
hT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = G + 208 + na
	dk = G + 104 + na
	if !guarded && uint64(dk)|(m.MemSize.Load()-uint64(dk+8)) >= 1<<48 {
		panic(oob{})
	}
	Sy = *(*int64)(unsafe.Add(a, uint64(dk)))
	if !guarded && uint64(bv)|(m.MemSize.Load()-uint64(bv+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint32)(unsafe.Add(a, uint64(bv))) = uint32(Sy)
	if uint64(m9-2) < 4 {
		goto hU
	}
hV:
	fV = 8
	if !guarded && uint64(dk+fV)|(m.MemSize.Load()-uint64(dk+fV+8)) >= 1<<48 {
		panic(oob{})
	}
	SA = *(*int64)(unsafe.Add(a, uint64(dk+fV)))
	if !guarded && uint64(bv+fV)|(m.MemSize.Load()-uint64(bv+fV+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint32)(unsafe.Add(a, uint64(bv+fV))) = uint32(SA)
	if uint64(m9) < 4 {
		goto hW
	}
hX:
	D3 = D2 - 2
	if D3 != 0 {
		m9 = m9 + 4
		na = na + 16
		D2 = D3
		goto hT
	}
	nc = G + 220
	if !guarded && uint64(nc)|(m.MemSize.Load()-uint64(nc+4)) >= 1<<48 {
		panic(oob{})
	}
	abC = *(*int32)(unsafe.Add(a, uint64(nc)))
	*(*int32)(unsafe.Add(a, uint64(nc))) = abC & 536870911
	D4 = 96
	if 281474976710560 < uint64(l3) {
		D5 = D4
		goto hY
	}
	m.StepsLeft = b - 1
	SC = Fn255(m, l3, G+128, D4)
	a = m.M
	b = m.StepsLeft
	D5 = SC
hY:
	if D5 == 0 {
		goto hZ
	}
	Ku = -14
h0:
	ko = Ku
ad:
	m.G0 = G + 224
	s = ko
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
fC:
	J1 = *(*int32)(unsafe.Add(a, uint64(d)+140))
	RZ = m.G0
	bL = RZ - 528
	m.G0 = bL
	qA = bL + 8
	mB = 520
	base.MemoryFill64(m, qA, int32(0), mB)
	if 281474976710136 < uint64(l3) {
		ja = mB
		goto h1
	}
	CH = 0
	m.StepsLeft = b - 1
	CI = Fn254(m, qA, l3, mB)
	a = m.M
	b = m.StepsLeft
	if CI == CH {
		CJ = CH
		goto h2
	}
	ja = CI
h1:
	if ja != 0 {
		goto h3
	}
h4:
	CJ = ja
h2:
	if CJ != 0 {
		goto h5
	}
	if guarded && uint64(bL) >= m.MaxMem || !guarded && uint64(bL)|(m.MemSize.Load()-uint64(bL+16)) >= 1<<48 {
		panic(oob{})
	}
	aaL = *(*int32)(unsafe.Add(a, uint64(bL)+12))
	if J1 != aaL {
		goto h6
	}
	switch J1 - 14 {
	case 0:
		goto h7
	case 1:
		goto h8
	default:
		kn = J
	}
ae:
	m.G0 = bL + 528
	s = kn
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
fB:
	RS = m.G0
	aE = RS - 16
	m.G0 = aE
	qv = *(*int64)(unsafe.Add(a, uint64(c+1840)))
	if guarded && uint64(aE) >= m.MaxMem || !guarded && uint64(aE)|(m.MemSize.Load()-uint64(aE+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aE)+8)) = 0
	mz = 8
	Cw = aE + mz
	if 281474976710648 < uint64(l3) {
		i8 = mz
		goto h9
	}
	Cx = 0
	m.StepsLeft = b - 1
	Cy = Fn254(m, Cw, l3, mz)
	a = m.M
	b = m.StepsLeft
	if Cy == Cx {
		Cz = Cx
		goto ia
	}
	i8 = Cy
h9:
	if i8 != 0 {
		goto ib
	}
ic:
	Cz = i8
ia:
	if Cz == 0 {
		goto id
	}
	J0 = -14
ie:
	m.G0 = aE + 16
	s = J0
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
fA:
	RO = m.G0
	aV = RO - 16
	m.G0 = aV
	qt = 0
	if guarded && uint64(aV) >= m.MaxMem || !guarded && uint64(aV)|(m.MemSize.Load()-uint64(aV+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aV)+8)) = qt
	*(*int64)(unsafe.Add(a, uint64(aV))) = qt
	i5 = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(i5+480) >= m.MaxMem || !guarded && uint64(i5+480)|(m.MemSize.Load()-uint64(i5+480+8)) >= 1<<48 {
		panic(oob{})
	}
	RP = *(*int64)(unsafe.Add(a, uint64(i5+480)))
	if RP == qt {
		cJ = J
		goto o
	}
	qu = 16
	if 281474976710640 < uint64(l3) {
		i6 = qu
		goto ig
	}
	Cr = 0
	m.StepsLeft = b - 1
	Cs = Fn254(m, aV, l3, qu)
	a = m.M
	b = m.StepsLeft
	if Cs == Cr {
		Ct = Cr
		goto ih
	}
	i6 = Cs
ig:
	if i6 != 0 {
		goto ii
	}
ij:
	Ct = i6
ih:
	if Ct != 0 {
		goto ik
	}
	kk = -22
	aaw = *(*int32)(unsafe.Add(a, uint64(aV)+4))
	switch aaw - 1 {
	case 0, 1, 3:
		goto il
	case 2:
		goto im
	default:
		cJ = kk
	}
o:
	m.G0 = aV + 16
	s = cJ
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
fz:
	RJ = m.G0
	aM = RJ - 16
	m.G0 = aM
	qq = 0
	if guarded && uint64(aM) >= m.MaxMem || !guarded && uint64(aM)|(m.MemSize.Load()-uint64(aM+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aM)+8)) = qq
	*(*int64)(unsafe.Add(a, uint64(aM))) = qq
	i3 = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(i3+472) >= m.MaxMem || !guarded && uint64(i3+472)|(m.MemSize.Load()-uint64(i3+472+8)) >= 1<<48 {
		panic(oob{})
	}
	RK = *(*int64)(unsafe.Add(a, uint64(i3+472)))
	if RK == qq {
		cI = J
		goto p
	}
	qr = 16
	if 281474976710640 < uint64(l3) {
		i4 = qr
		goto in
	}
	Cl = 0
	m.StepsLeft = b - 1
	Cm = Fn254(m, aM, l3, qr)
	a = m.M
	b = m.StepsLeft
	if Cm == Cl {
		Cn = Cl
		goto io
	}
	i4 = Cm
in:
	if i4 != 0 {
		goto ip
	}
iq:
	Cn = i4
io:
	if Cn != 0 {
		goto ir
	}
	kj = -22
	aar = *(*int32)(unsafe.Add(a, uint64(aM)+4))
	switch aar - 1 {
	case 0, 1, 3:
		goto is
	case 2:
		goto it
	default:
		cI = kj
	}
p:
	m.G0 = aM + 16
	s = cI
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
fu:
	RH = m.G0
	aZ = RH - 48
	m.G0 = aZ
	if guarded && uint64(aZ) >= m.MaxMem || !guarded && uint64(aZ)|(m.MemSize.Load()-uint64(aZ+44)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aZ)+40)) = 0
	i1 = 0
	*(*int64)(unsafe.Add(a, uint64(aZ)+32)) = i1
	*(*int64)(unsafe.Add(a, uint64(aZ)+24)) = i1
	*(*int64)(unsafe.Add(a, uint64(aZ)+16)) = i1
	*(*int64)(unsafe.Add(a, uint64(aZ)+8)) = i1
	*(*int64)(unsafe.Add(a, uint64(aZ))) = i1
	mu = *(*int64)(unsafe.Add(a, uint64(c+1920)))
	if guarded && uint64(mu+44) >= m.MaxMem || !guarded && uint64(mu+44)|(m.MemSize.Load()-uint64(mu+44+1)) >= 1<<48 {
		panic(oob{})
	}
	aam = int32(*(*uint8)(unsafe.Add(a, uint64(mu+44))))
	if aam&4 != 0 {
		ki = -16
		goto af
	}
	JT = -95
	RI = *(*int64)(unsafe.Add(a, uint64(c+1848)))
	if RI != 0 {
		ki = JT
		goto af
	}
	mv = *(*int64)(unsafe.Add(a, uint64(c+720)))
	fo = *(*int64)(unsafe.Add(a, uint64(c+1840)))
	if fo == 0 {
		goto aP
	}
	if guarded && uint64(fo+528) >= m.MaxMem || !guarded && uint64(fo+528)|(m.MemSize.Load()-uint64(fo+528+8)) >= 1<<48 {
		panic(oob{})
	}
	i2 = *(*int64)(unsafe.Add(a, uint64(fo+528)))
	if i2 == 0 {
		goto aP
	}
	if guarded && uint64(i2+392) >= m.MaxMem || !guarded && uint64(i2+392)|(m.MemSize.Load()-uint64(i2+392+8)) >= 1<<48 {
		panic(oob{})
	}
	Cj = *(*int64)(unsafe.Add(a, uint64(i2+392)))
	if Cj == 0 {
		goto aP
	}
	m.StepsLeft = b - 1
	aan = m.T0[Cj].(func(*base.Module, int64, int64) int32)(m, fo, aZ)
	a = m.M
	b = m.StepsLeft
	sN = aan
iu:
	if sN != 0 {
		ki = sN
		goto af
	}
	aap = *(*int32)(unsafe.Add(a, uint64(aZ)+8))
	m.StepsLeft = b - 1
	aaq = Fn12663(m, c, l3, 6435, aap)
	a = m.M
	b = m.StepsLeft
	ki = aaq
af:
	m.G0 = aZ + 48
	s = ki
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
ft:
	RE = m.G0
	aL = RE - 48
	m.G0 = aL
	if guarded && uint64(aL) >= m.MaxMem || !guarded && uint64(aL)|(m.MemSize.Load()-uint64(aL+44)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aL)+40)) = 0
	iY = 0
	*(*int64)(unsafe.Add(a, uint64(aL)+32)) = iY
	*(*int64)(unsafe.Add(a, uint64(aL)+24)) = iY
	*(*int64)(unsafe.Add(a, uint64(aL)+16)) = iY
	*(*int64)(unsafe.Add(a, uint64(aL)+8)) = iY
	*(*int64)(unsafe.Add(a, uint64(aL))) = iY
	qp = 44
	if 281474976710612 < uint64(l3) {
		iZ = qp
		goto iv
	}
	Cc = 0
	m.StepsLeft = b - 1
	Cd = Fn254(m, aL, l3, qp)
	a = m.M
	b = m.StepsLeft
	if Cd == Cc {
		Ce = Cc
		goto iw
	}
	iZ = Cd
iv:
	if iZ != 0 {
		goto ix
	}
iy:
	Ce = iZ
iw:
	if Ce != 0 {
		goto iz
	}
	ms = *(*int64)(unsafe.Add(a, uint64(c+1920)))
	if guarded && uint64(ms+44) >= m.MaxMem || !guarded && uint64(ms+44)|(m.MemSize.Load()-uint64(ms+44+1)) >= 1<<48 {
		panic(oob{})
	}
	aaj = int32(*(*uint8)(unsafe.Add(a, uint64(ms+44))))
	if aaj&4 != 0 {
		goto iA
	}
	RF = *(*int64)(unsafe.Add(a, uint64(c+1848)))
	if RF != 0 {
		gx = J
		goto N
	}
	mt = *(*int64)(unsafe.Add(a, uint64(c+720)))
	fn = *(*int64)(unsafe.Add(a, uint64(c+1840)))
	if fn == 0 {
		goto aQ
	}
	if guarded && uint64(fn+528) >= m.MaxMem || !guarded && uint64(fn+528)|(m.MemSize.Load()-uint64(fn+528+8)) >= 1<<48 {
		panic(oob{})
	}
	i0 = *(*int64)(unsafe.Add(a, uint64(fn+528)))
	if i0 == 0 {
		goto aQ
	}
	if guarded && uint64(i0+392) >= m.MaxMem || !guarded && uint64(i0+392)|(m.MemSize.Load()-uint64(i0+392+8)) >= 1<<48 {
		panic(oob{})
	}
	Cf = *(*int64)(unsafe.Add(a, uint64(i0+392)))
	if Cf == 0 {
		goto aQ
	}
	m.StepsLeft = b - 1
	aak = m.T0[Cf].(func(*base.Module, int64, int64) int32)(m, fn, aL)
	a = m.M
	b = m.StepsLeft
	sM = aak
iB:
	if sM != 0 {
		gx = sM
		goto N
	}
	Ch = 44
	if 281474976710612 < uint64(l3) {
		Ci = Ch
		goto iC
	}
	m.StepsLeft = b - 1
	RG = Fn255(m, l3, aL, Ch)
	a = m.M
	b = m.StepsLeft
	Ci = RG
iC:
	if Ci == 0 {
		goto iD
	}
	JS = -14
iE:
	gx = JS
N:
	m.G0 = aL + 48
	s = gx
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
fs:
	RB = m.G0
	X = RB - 80
	m.G0 = X
	d1 = 0
	if guarded && uint64(X) >= m.MaxMem || !guarded && uint64(X)|(m.MemSize.Load()-uint64(X+80)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(X)+72)) = d1
	*(*int64)(unsafe.Add(a, uint64(X)+64)) = d1
	*(*int64)(unsafe.Add(a, uint64(X)+56)) = d1
	*(*int64)(unsafe.Add(a, uint64(X)+48)) = d1
	JO = 0
	*(*int32)(unsafe.Add(a, uint64(X)+44)) = JO
	*(*int64)(unsafe.Add(a, uint64(X)+36)) = d1
	*(*int64)(unsafe.Add(a, uint64(X)+28)) = d1
	*(*int64)(unsafe.Add(a, uint64(X)+20)) = d1
	m.StepsLeft = b - 1
	JP = Fn12668(m, c, X+48)
	a = m.M
	b = m.StepsLeft
	if JP == JO {
		goto iF
	}
	JR = JP
iG:
	m.G0 = X + 80
	s = JR
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
fr:
	Ru = m.G0
	aj = Ru - 32
	m.G0 = aj
	qm = 0
	if guarded && uint64(aj) >= m.MaxMem || !guarded && uint64(aj)|(m.MemSize.Load()-uint64(aj+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aj)+24)) = qm
	*(*int64)(unsafe.Add(a, uint64(aj)+16)) = qm
	JI = -95
	ce = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(ce+408) >= m.MaxMem || !guarded && uint64(ce+408)|(m.MemSize.Load()-uint64(ce+408+8)) >= 1<<48 {
		panic(oob{})
	}
	Rv = *(*int64)(unsafe.Add(a, uint64(ce+408)))
	if Rv == qm {
		es = JI
		goto D
	}
	if guarded && uint64(ce+400) >= m.MaxMem || !guarded && uint64(ce+400)|(m.MemSize.Load()-uint64(ce+400+8)) >= 1<<48 {
		panic(oob{})
	}
	Rw = *(*int64)(unsafe.Add(a, uint64(ce+400)))
	if Rw == 0 {
		es = JI
		goto D
	}
	mq = 16
	B2 = aj + mq
	if 281474976710640 < uint64(l3) {
		iW = mq
		goto iH
	}
	B3 = 0
	m.StepsLeft = b - 1
	B4 = Fn254(m, B2, l3, mq)
	a = m.M
	b = m.StepsLeft
	if B4 == B3 {
		B5 = B3
		goto iI
	}
	iW = B4
iH:
	if iW != 0 {
		goto iJ
	}
iK:
	B5 = iW
iI:
	if B5 != 0 {
		es = -14
		goto D
	}
	*(*int32)(unsafe.Add(a, uint64(aj)+12)) = 0
	*(*int64)(unsafe.Add(a, uint64(aj)+4)) = 0
	*(*int32)(unsafe.Add(a, uint64(aj))) = 63
	Rx = *(*int64)(unsafe.Add(a, uint64(ce+400)))
	m.StepsLeft = b - 1
	JJ = m.T0[Rx].(func(*base.Module, int64, int64) int32)(m, c, aj)
	a = m.M
	b = m.StepsLeft
	if JJ != 0 {
		es = JJ
		goto D
	}
	sK = *(*int32)(unsafe.Add(a, uint64(aj)+12))
	JK = *(*int32)(unsafe.Add(a, uint64(aj)+28))
	if uint32(sK) < uint32(JK) {
		goto iL
	}
	er = JK
iM:
	if er == 0 {
		es = -14
		goto D
	}
	*(*int32)(unsafe.Add(a, uint64(aj)+28)) = er
	m.StepsLeft = b - 1
	mr = Fn3267(m, base.I64_extend_i32_u(sK), 265664)
	a = m.M
	b = m.StepsLeft
	if mr == 0 {
		goto iN
	}
	Ry = *(*int64)(unsafe.Add(a, uint64(ce+408)))
	m.StepsLeft = b - 1
	JL = m.T0[Ry].(func(*base.Module, int64, int64, int64) int32)(m, c, aj+16, mr)
	a = m.M
	b = m.StepsLeft
	if JL != 0 {
		kh = JL
		goto ag
	}
	JM = *(*int32)(unsafe.Add(a, uint64(aj)+28))
	if JM == er {
		goto bH
	}
	aad = *(*int32)(unsafe.Add(a, uint64(aj)+12))
	if JM == aad {
		goto bH
	}
	B6 = 0
	m.StepsLeft = b - 1
	Fn322(m, 880206, 2834, B6, B6)
	a = m.M
	b = m.StepsLeft
bH:
	*(*int32)(unsafe.Add(a, uint64(aj)+28)) = er
	sL = -14
	qn = 16
	if 281474976710640 < uint64(l3) {
		B7 = qn
		goto iO
	}
	m.StepsLeft = b - 1
	Rz = Fn255(m, l3, aj+qn, qn)
	a = m.M
	b = m.StepsLeft
	B7 = Rz
iO:
	if B7 != 0 {
		kh = sL
		goto ag
	}
	if er < 0 {
		goto iP
	}
	B9 = l3 + 16
	iX = base.I64_extend_i32_u(er)
	if 281474976710656 < uint64(iX) {
		qo = iX
		goto bI
	}
	if uint64(281474976710656-iX) < uint64(B9) {
		qo = iX
		goto bI
	}
	m.StepsLeft = b - 1
	RA = Fn255(m, B9, mr, iX)
	a = m.M
	b = m.StepsLeft
	qo = RA
bI:
	if qo == 0 {
		goto iQ
	}
	JN = -14
iR:
	kh = JN
ag:
	m.StepsLeft = b - 1
	Fn3244(m, mr)
	a = m.M
	b = m.StepsLeft
	es = kh
D:
	m.G0 = aj + 32
	s = es
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
fq:
	Rq = m.G0
	bK = Rq - 16
	m.G0 = bK
	qk = 0
	if guarded && uint64(bK) >= m.MaxMem || !guarded && uint64(bK)|(m.MemSize.Load()-uint64(bK+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bK)+8)) = qk
	*(*int64)(unsafe.Add(a, uint64(bK))) = qk
	iU = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(iU+400) >= m.MaxMem || !guarded && uint64(iU+400)|(m.MemSize.Load()-uint64(iU+400+8)) >= 1<<48 {
		panic(oob{})
	}
	Rr = *(*int64)(unsafe.Add(a, uint64(iU+400)))
	if Rr == qk {
		n7 = J
		goto aR
	}
	ql = 16
	if 281474976710640 < uint64(l3) {
		iV = ql
		goto iS
	}
	BX = 0
	m.StepsLeft = b - 1
	BY = Fn254(m, bK, l3, ql)
	a = m.M
	b = m.StepsLeft
	if BY == BX {
		BZ = BX
		goto iT
	}
	iV = BY
iS:
	if iV != 0 {
		goto iU
	}
iV:
	BZ = iV
iT:
	if BZ != 0 {
		goto iW
	}
	Rs = *(*int64)(unsafe.Add(a, uint64(iU+400)))
	m.StepsLeft = b - 1
	JG = m.T0[Rs].(func(*base.Module, int64, int64) int32)(m, c, bK)
	a = m.M
	b = m.StepsLeft
	if JG != 0 {
		n7 = JG
		goto aR
	}
	B0 = 16
	if 281474976710640 < uint64(l3) {
		B1 = B0
		goto iX
	}
	m.StepsLeft = b - 1
	Rt = Fn255(m, l3, bK, B0)
	a = m.M
	b = m.StepsLeft
	B1 = Rt
iX:
	if B1 == 0 {
		goto iY
	}
	JH = -14
iZ:
	n7 = JH
aR:
	m.G0 = bK + 16
	s = n7
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
fp:
	Rn = m.G0
	cd = Rn - 16
	m.G0 = cd
	qi = 0
	if guarded && uint64(cd) >= m.MaxMem || !guarded && uint64(cd)|(m.MemSize.Load()-uint64(cd+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cd)+8)) = qi
	*(*int64)(unsafe.Add(a, uint64(cd))) = qi
	mo = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(mo+416) >= m.MaxMem || !guarded && uint64(mo+416)|(m.MemSize.Load()-uint64(mo+416+8)) >= 1<<48 {
		panic(oob{})
	}
	Ro = *(*int64)(unsafe.Add(a, uint64(mo+416)))
	if Ro == qi {
		sJ = -95
		goto bJ
	}
	qj = 16
	if 281474976710640 < uint64(l3) {
		iT = qj
		goto i0
	}
	BU = 0
	m.StepsLeft = b - 1
	BV = Fn254(m, cd, l3, qj)
	a = m.M
	b = m.StepsLeft
	if BV == BU {
		BW = BU
		goto i1
	}
	iT = BV
i0:
	if iT != 0 {
		goto i2
	}
i3:
	BW = iT
i1:
	if BW != 0 {
		sJ = -14
		goto bJ
	}
	mp = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(mp+416) >= m.MaxMem || !guarded && uint64(mp+416)|(m.MemSize.Load()-uint64(mp+416+8)) >= 1<<48 {
		panic(oob{})
	}
	Rp = *(*int64)(unsafe.Add(a, uint64(mp+416)))
	m.StepsLeft = b - 1
	aac = m.T0[Rp].(func(*base.Module, int64, int64) int32)(m, c, cd)
	a = m.M
	b = m.StepsLeft
	sJ = aac
bJ:
	m.G0 = cd + 16
	s = sJ
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
fo:
	QH = m.G0
	w = QH - 112
	m.G0 = w
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+108)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(w)+104)) = 0
	cC = 0
	*(*int64)(unsafe.Add(a, uint64(w)+96)) = cC
	*(*int64)(unsafe.Add(a, uint64(w)+88)) = cC
	*(*int64)(unsafe.Add(a, uint64(w)+80)) = cC
	*(*int64)(unsafe.Add(a, uint64(w)+72)) = cC
	*(*int64)(unsafe.Add(a, uint64(w)+64)) = cC
	*(*int64)(unsafe.Add(a, uint64(w)+56)) = cC
	*(*int64)(unsafe.Add(a, uint64(w)+48)) = cC
	*(*int64)(unsafe.Add(a, uint64(w)+40)) = cC
	*(*int32)(unsafe.Add(a, uint64(w)+36)) = 60
	IV = -95
	da = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(da+392) >= m.MaxMem || !guarded && uint64(da+392)|(m.MemSize.Load()-uint64(da+392+8)) >= 1<<48 {
		panic(oob{})
	}
	QI = *(*int64)(unsafe.Add(a, uint64(da+392)))
	if QI == cC {
		ba = w
		bb = c
		bc = l3
		bd = d
		be = e
		bf = l
		bg = f
		bi = IV
		bj = g
		bk = i
		bl = h
		goto e
	}
	if guarded && uint64(da+384) >= m.MaxMem || !guarded && uint64(da+384)|(m.MemSize.Load()-uint64(da+384+8)) >= 1<<48 {
		panic(oob{})
	}
	QJ = *(*int64)(unsafe.Add(a, uint64(da+384)))
	if QJ == 0 {
		ba = w
		bb = c
		bc = l3
		bd = d
		be = e
		bf = l
		bg = f
		bi = IV
		bj = g
		bk = i
		bl = h
		goto e
	}
	Be = w + 72
	p7 = 36
	if 281474976710620 < uint64(l3) {
		iF = p7
		goto i4
	}
	Bf = 0
	m.StepsLeft = b - 1
	Bg = Fn254(m, Be, l3, p7)
	a = m.M
	b = m.StepsLeft
	if Bg == Bf {
		Bh = Bf
		goto i5
	}
	iF = Bg
i4:
	if iF != 0 {
		goto i6
	}
i7:
	Bh = iF
i5:
	if Bh != 0 {
		goto i8
	}
	mb = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(mb+384) >= m.MaxMem || !guarded && uint64(mb+384)|(m.MemSize.Load()-uint64(mb+384+8)) >= 1<<48 {
		panic(oob{})
	}
	QK = *(*int64)(unsafe.Add(a, uint64(mb+384)))
	m.StepsLeft = b - 1
	m.T0[QK].(func(*base.Module, int64, int64))(m, c, w+36)
	a = m.M
	b = m.StepsLeft
	sh = *(*int32)(unsafe.Add(a, uint64(w)+92))
	Zy = *(*int32)(unsafe.Add(a, uint64(w)+56))
	if sh != Zy {
		goto ah
	}
	Zz = *(*int32)(unsafe.Add(a, uint64(w)+96))
	ZA = *(*int32)(unsafe.Add(a, uint64(w)+60))
	if Zz != ZA {
		goto ah
	}
	ZB = *(*int32)(unsafe.Add(a, uint64(w)+104))
	ZC = *(*int32)(unsafe.Add(a, uint64(w)+68))
	if ZB != ZC {
		goto ah
	}
	ZD = *(*int32)(unsafe.Add(a, uint64(w)+100))
	ZE = *(*int32)(unsafe.Add(a, uint64(w)+64))
	if ZD != ZE {
		goto ah
	}
	ba = w
	bb = c
	bc = l3
	bd = d
	be = e
	bf = l
	bg = f
	bi = 0
	bj = g
	bk = i
	bl = h
e:
	m.G0 = ba + 112
	s = bi
	k = bb
	p = bc
	j = bd
	q = be
	v = bf
	r = bg
	u = bj
	o = bk
	t = bl
	goto a
fn:
	QF = m.G0
	bI = QF - 48
	m.G0 = bI
	iE = 0
	if guarded && uint64(bI) >= m.MaxMem || !guarded && uint64(bI)|(m.MemSize.Load()-uint64(bI+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bI)+40)) = iE
	*(*int64)(unsafe.Add(a, uint64(bI)+32)) = iE
	*(*int64)(unsafe.Add(a, uint64(bI)+24)) = iE
	*(*int64)(unsafe.Add(a, uint64(bI)+16)) = iE
	*(*int32)(unsafe.Add(a, uint64(bI)+12)) = 60
	ma = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(ma+384) >= m.MaxMem || !guarded && uint64(ma+384)|(m.MemSize.Load()-uint64(ma+384+8)) >= 1<<48 {
		panic(oob{})
	}
	Ba = *(*int64)(unsafe.Add(a, uint64(ma+384)))
	if Ba == iE {
		goto i9
	}
	Bb = bI + 12
	m.StepsLeft = b - 1
	m.T0[Ba].(func(*base.Module, int64, int64))(m, c, Bb)
	a = m.M
	b = m.StepsLeft
	Bc = 36
	if 281474976710620 < uint64(l3) {
		Bd = Bc
		goto ja
	}
	m.StepsLeft = b - 1
	QG = Fn255(m, l3, Bb, Bc)
	a = m.M
	b = m.StepsLeft
	Bd = QG
ja:
	if Bd == 0 {
		goto jb
	}
	IT = -14
jc:
	IU = IT
jd:
	m.G0 = bI + 48
	s = IU
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
e1:
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+152)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+144)) = 0
	A4 = d + 144
	p5 = 8
	if 281474976710648 < uint64(l3) {
		iD = p5
		goto je
	}
	A5 = 0
	m.StepsLeft = b - 1
	A6 = Fn254(m, A4, l3, p5)
	a = m.M
	b = m.StepsLeft
	if A6 == A5 {
		A7 = A5
		goto jf
	}
	iD = A6
je:
	if iD != 0 {
		goto jg
	}
jh:
	A7 = iD
jf:
	if A7 != 0 {
		goto ji
	}
	gr = g - 21
	if 23 < uint32(gr) {
		goto bz
	}
	if int32(base.Ui32(int32(12633631))>>(uint(gr)%32))&1 == 0 {
		goto bz
	}
	QB = *(*int64)(unsafe.Add(a, uint64(c+456)))
	if guarded && uint64(base.I64_extend_i32_u(gr)<<3) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(gr)<<3)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(gr)<<3+int64(_consts[27]))) >= 1<<48 {
		panic(oob{})
	}
	QC = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(gr)<<3)+uint64(_consts[28])))
	p6 = QB & QC
	if p6 == 0 {
		goto jj
	}
	Zw = *(*int32)(unsafe.Add(a, uint64(d)+148))
	if Zw != 0 {
		goto jk
	}
	A9 = c + 464
	QE = *(*int64)(unsafe.Add(a, uint64(A9)))
	*(*int64)(unsafe.Add(a, uint64(A9))) = QE & (p6 ^ -1)
jl:
	m.StepsLeft = b - 1
	Zx = Fn11733(m, c)
	a = m.M
	b = m.StepsLeft
	s = 0
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
e0:
	gq = g - 20
	if 23 < uint32(gq) {
		goto bA
	}
	if int32(base.Ui32(int32(8490047))>>(uint(gq)%32))&1 == 0 {
		goto bA
	}
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+148)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d)+144)) = g
	if guarded && uint64(base.I64_extend_i32_u(gq)<<3) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(gq)<<3)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(gq)<<3+int64(_consts[29]))) >= 1<<48 {
		panic(oob{})
	}
	Qz = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(gq)<<3)+uint64(_consts[30])))
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+152)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d)+148)) = base.B2i32(Qz&l != 0)
	A2 = 8
	if 281474976710648 < uint64(l3) {
		A3 = A2
		goto jm
	}
	m.StepsLeft = b - 1
	QA = Fn255(m, l3, d+144, A2)
	a = m.M
	b = m.StepsLeft
	A3 = QA
jm:
	if A3 == 0 {
		goto jn
	}
	IS = -14
jo:
	s = IS
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
fm:
	Qt = m.G0
	aJ = Qt - 32
	m.G0 = aJ
	pZ = 0
	if guarded && uint64(aJ) >= m.MaxMem || !guarded && uint64(aJ)|(m.MemSize.Load()-uint64(aJ+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aJ)+24)) = pZ
	*(*int64)(unsafe.Add(a, uint64(aJ)+8)) = pZ
	*(*int64)(unsafe.Add(a, uint64(aJ))) = pZ
	IP = -14
	AQ = aJ + 24
	p0 = 8
	if 281474976710648 < uint64(l3) {
		iB = p0
		goto jp
	}
	AR = 0
	m.StepsLeft = b - 1
	AS = Fn254(m, AQ, l3, p0)
	a = m.M
	b = m.StepsLeft
	if AS == AR {
		AT = AR
		goto jq
	}
	iB = AS
jp:
	if iB != 0 {
		goto jr
	}
js:
	AT = iB
jq:
	if AT != 0 {
		kd = IP
		goto ai
	}
	Zu = *(*int32)(unsafe.Add(a, uint64(aJ)+28))
	if Zu != 2 {
		goto jt
	}
	AU = l3 + 8
	p1 = 16
	if 281474976710640 < uint64(AU) {
		iC = p1
		goto ju
	}
	AV = 0
	m.StepsLeft = b - 1
	AW = Fn254(m, aJ, AU, p1)
	a = m.M
	b = m.StepsLeft
	if AW == AV {
		AX = AV
		goto jv
	}
	iC = AW
ju:
	if iC != 0 {
		goto jw
	}
jx:
	AX = iC
jv:
	if AX != 0 {
		kd = IP
		goto ai
	}
	AY = int64(*(*uint32)(unsafe.Add(a, uint64(aJ))))
	if AY&1024 != 0 {
		kd = -22
		goto ai
	}
	p2 = c + 464
	p3 = *(*int64)(unsafe.Add(a, uint64(c+456)))
	Qu = int64(*(*uint32)(unsafe.Add(a, uint64(aJ)+8)))
	p4 = Qu<<32 | AY
	IQ = base.B2i32(p4&(p3^-1) != 0)
	if p4&(p3^-1) != 0 {
		goto jy
	}
	AZ = -1025
jz:
	A0 = AZ & p4
	A1 = *(*int64)(unsafe.Add(a, uint64(p2)))
	Qv = int64(*(*uint32)(unsafe.Add(a, uint64(aJ)+4)))
	Qw = int64(*(*uint32)(unsafe.Add(a, uint64(aJ)+12)))
	*(*int64)(unsafe.Add(a, uint64(p2))) = A0&(A1^(Qv|Qw<<32)) ^ A1
	m.StepsLeft = b - 1
	Zv = Fn11733(m, c)
	a = m.M
	b = m.StepsLeft
	Qx = *(*int64)(unsafe.Add(a, uint64(c+168)))
	Qy = *(*int64)(unsafe.Add(a, uint64(p2)))
	if (Qx^Qy)&A0 == 0 {
		goto jA
	}
	IR = IQ | 2
jB:
	kd = IR
ai:
	m.G0 = aJ + 32
	s = kd
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
fl:
	l7 = m.G0
	aI = l7 + -64
	m.G0 = aI
	if guarded && uint64(aI) >= m.MaxMem || !guarded && uint64(aI)|(m.MemSize.Load()-uint64(aI+64)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aI)+56)) = 8589934650
	*(*int32)(unsafe.Add(a, uint64(aI)+44)) = 0
	*(*int32)(unsafe.Add(a, uint64(aI)+28)) = 1024
	AG = *(*int64)(unsafe.Add(a, uint64(c+168)))
	*(*uint32)(unsafe.Add(a, uint64(aI)+24)) = uint32(AG)
	AH = *(*int64)(unsafe.Add(a, uint64(c+464)))
	*(*uint32)(unsafe.Add(a, uint64(aI)+20)) = uint32(AH)
	AI = *(*int64)(unsafe.Add(a, uint64(c+456)))
	*(*uint32)(unsafe.Add(a, uint64(aI)+16)) = uint32(AI)
	pW = 32
	Qo = int64(uint64(AG) >> (uint(pW) % 64))
	*(*uint32)(unsafe.Add(a, uint64(aI)+40)) = uint32(Qo)
	Qp = int64(uint64(AH) >> (uint(pW) % 64))
	*(*uint32)(unsafe.Add(a, uint64(aI)+36)) = uint32(Qp)
	Qq = int64(uint64(AI) >> (uint(pW) % 64))
	*(*uint32)(unsafe.Add(a, uint64(aI)+32)) = uint32(Qq)
	n2 = -14
	l8 = l3 + 4
	if 281474976710652 < uint64(l8) {
		kc = n2
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint64(aI)+12)) = 0
	if l8&3 == 0 {
		goto jC
	}
	pX = l7 + -52
	l9 = l8
	iz = 4
jD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AJ = 4096 - l9&4095
	if uint64(iz) < uint64(AJ) {
		goto jE
	}
	dT = AJ
jF:
	m.StepsLeft = b - 1
	AK = Fn253(m, l9, dT, 0)
	a = m.M
	b = m.StepsLeft
	if AK == 0 {
		goto jG
	}
	if dT != 0 {
		goto jH
	}
jI:
	AL = iz - dT
	if AL != 0 {
		pX = pX + dT
		l9 = l9 + dT
		iz = AL
		goto jD
	}
	AM = 0
jJ:
	if AM != 0 {
		kc = n2
		goto aj
	}
	Zt = *(*int32)(unsafe.Add(a, uint64(aI)+12))
	sg = Zt
jK:
	AN = 8
	if 281474976710648 < uint64(l3) {
		AO = AN
		goto jL
	}
	m.StepsLeft = b - 1
	Qr = Fn255(m, l3, l7+-8, AN)
	a = m.M
	b = m.StepsLeft
	AO = Qr
jL:
	if AO != 0 {
		kc = n2
		goto aj
	}
	AP = l3 + 8
	IM = 2
	if uint32(IM) <= uint32(sg) {
		goto jM
	}
	IN = sg
jN:
	iA = base.I64_extend_i32_u(IN << 4)
	if 281474976710656 < uint64(iA) {
		pY = iA
		goto bK
	}
	if uint64(281474976710656-iA) < uint64(AP) {
		pY = iA
		goto bK
	}
	m.StepsLeft = b - 1
	Qs = Fn255(m, AP, l7+-48, iA)
	a = m.M
	b = m.StepsLeft
	pY = Qs
bK:
	if pY == 0 {
		goto jO
	}
	IO = -14
jP:
	kc = IO
aj:
	m.G0 = aI - -64
	s = kc
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
fy:
	PI = m.G0
	n = PI - 96
	m.G0 = n
	B = *(*int64)(unsafe.Add(a, uint64(c+720)))
	cz = 0
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+96)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(n)+88)) = cz
	*(*int64)(unsafe.Add(a, uint64(n)+80)) = cz
	*(*int64)(unsafe.Add(a, uint64(n)+72)) = cz
	*(*int64)(unsafe.Add(a, uint64(n)+64)) = cz
	*(*int64)(unsafe.Add(a, uint64(n)+56)) = cz
	*(*int64)(unsafe.Add(a, uint64(n)+48)) = cz
	*(*int64)(unsafe.Add(a, uint64(n)+40)) = cz
	*(*int64)(unsafe.Add(a, uint64(n)+32)) = cz
	if guarded && uint64(B+336) >= m.MaxMem || !guarded && uint64(B+336)|(m.MemSize.Load()-uint64(B+336+8)) >= 1<<48 {
		panic(oob{})
	}
	PJ = *(*int64)(unsafe.Add(a, uint64(B+336)))
	if PJ == cz {
		goto jQ
	}
	if guarded && uint64(B+320) >= m.MaxMem || !guarded && uint64(B+320)|(m.MemSize.Load()-uint64(B+320+8)) >= 1<<48 {
		panic(oob{})
	}
	zC = *(*int64)(unsafe.Add(a, uint64(B+320)))
	if zC != 0 {
		goto jR
	}
	aO = jQ
jS:
	if guarded && uint64(B+312) >= m.MaxMem || !guarded && uint64(B+312)|(m.MemSize.Load()-uint64(B+312+8)) >= 1<<48 {
		panic(oob{})
	}
	zD = *(*int64)(unsafe.Add(a, uint64(B+312)))
	if zD != 0 {
		goto jT
	}
	dv = jQ
jU:
	zE = n + 32
	pF = 24
	if 281474976710632 < uint64(l3) {
		ig = pF
		goto jV
	}
	zF = 0
	m.StepsLeft = b - 1
	zG = Fn254(m, zE, l3, pF)
	a = m.M
	b = m.StepsLeft
	if zG == zF {
		zH = zF
		goto jW
	}
	ig = zG
jV:
	if ig != 0 {
		goto jX
	}
jY:
	zH = ig
jW:
	if zH != 0 {
		goto jZ
	}
	ek = -22
	Yg = int32(*(*uint8)(unsafe.Add(a, uint64(n)+50)))
	if Yg != 0 {
		aP = ek
		goto c
	}
	Yh = int32(*(*uint8)(unsafe.Add(a, uint64(n)+51)))
	if Yh != 0 {
		aP = ek
		goto c
	}
	Yi = *(*int32)(unsafe.Add(a, uint64(n)+52))
	if Yi != 0 {
		aP = ek
		goto c
	}
	j6 = *(*int32)(unsafe.Add(a, uint64(n)+36))
	if j6 == 0 {
		goto bL
	}
	if !guarded && uint64(B+360)|(m.MemSize.Load()-uint64(B+360+8)) >= 1<<48 {
		panic(oob{})
	}
	PK = *(*int64)(unsafe.Add(a, uint64(B+360)))
	if PK != 0 {
		goto bL
	}
	aP = -95
c:
	m.G0 = n + 96
	s = aP
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
fx:
	h7 = m.G0
	K = h7 + -64
	m.G0 = K
	ak = *(*int64)(unsafe.Add(a, uint64(c+720)))
	cx = 0
	if guarded && uint64(K) >= m.MaxMem || !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+64)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(K)+56)) = cx
	*(*int64)(unsafe.Add(a, uint64(K)+48)) = cx
	*(*int64)(unsafe.Add(a, uint64(K)+40)) = cx
	*(*int64)(unsafe.Add(a, uint64(K)+32)) = cx
	*(*int64)(unsafe.Add(a, uint64(K)+24)) = cx
	*(*int64)(unsafe.Add(a, uint64(K)+16)) = cx
	*(*int64)(unsafe.Add(a, uint64(K)+8)) = cx
	*(*int64)(unsafe.Add(a, uint64(K))) = cx
	HU = -95
	if guarded && uint64(ak+328) >= m.MaxMem || !guarded && uint64(ak+328)|(m.MemSize.Load()-uint64(ak+328+8)) >= 1<<48 {
		panic(oob{})
	}
	Pp = *(*int64)(unsafe.Add(a, uint64(ak+328)))
	if Pp == cx {
		bP = HU
		goto k
	}
	if guarded && uint64(ak+320) >= m.MaxMem || !guarded && uint64(ak+320)|(m.MemSize.Load()-uint64(ak+320+8)) >= 1<<48 {
		panic(oob{})
	}
	y8 = *(*int64)(unsafe.Add(a, uint64(ak+320)))
	if y8 != 0 {
		goto j0
	}
	r6 = 0
j1:
	if guarded && uint64(ak+312) >= m.MaxMem || !guarded && uint64(ak+312)|(m.MemSize.Load()-uint64(ak+312+8)) >= 1<<48 {
		panic(oob{})
	}
	y9 = *(*int64)(unsafe.Add(a, uint64(ak+312)))
	if y9 != 0 {
		goto j2
	}
	r7 = jQ
j3:
	pB = 24
	if 281474976710632 < uint64(l3) {
		h8 = pB
		goto j4
	}
	za = 0
	m.StepsLeft = b - 1
	zb = Fn254(m, K, l3, pB)
	a = m.M
	b = m.StepsLeft
	if zb == za {
		zc = za
		goto j5
	}
	h8 = zb
j4:
	if h8 != 0 {
		goto j6
	}
j7:
	zc = h8
j5:
	if zc != 0 {
		goto j8
	}
	X5 = int32(*(*uint8)(unsafe.Add(a, uint64(K)+18)))
	if X5 != 0 {
		goto j9
	}
	X6 = int32(*(*uint8)(unsafe.Add(a, uint64(K)+19)))
	if X6 != 0 {
		goto ka
	}
	X7 = *(*int32)(unsafe.Add(a, uint64(K)+20))
	if X7 != 0 {
		goto kb
	}
	j4 = *(*int32)(unsafe.Add(a, uint64(K)+12))
	nW = *(*int32)(unsafe.Add(a, uint64(K)+8))
	X8 = *(*int32)(unsafe.Add(a, uint64(K)+4))
	if X8 != 0 {
		goto kc
	}
kd:
	*(*int32)(unsafe.Add(a, uint64(K)+12)) = r7
	*(*int32)(unsafe.Add(a, uint64(K)+8)) = r6
	zd = 24
	if 281474976710632 < uint64(l3) {
		ze = zd
		goto ke
	}
	m.StepsLeft = b - 1
	Pr = Fn255(m, l3, K, zd)
	a = m.M
	b = m.StepsLeft
	ze = Pr
ke:
	if ze != 0 {
		bP = -14
		goto k
	}
	if nW == 0 {
		goto bM
	}
	if nW == r6 {
		goto bM
	}
	bP = -22
k:
	m.G0 = K - -64
	s = bP
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
fk:
	Pe = m.G0
	ag = Pe - 48
	m.G0 = ag
	c1 = *(*int64)(unsafe.Add(a, uint64(c+720)))
	e1 = 0
	if guarded && uint64(ag) >= m.MaxMem || !guarded && uint64(ag)|(m.MemSize.Load()-uint64(ag+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ag)+40)) = e1
	*(*int64)(unsafe.Add(a, uint64(ag)+32)) = e1
	*(*int64)(unsafe.Add(a, uint64(ag)+24)) = e1
	*(*int64)(unsafe.Add(a, uint64(ag)+16)) = e1
	*(*int64)(unsafe.Add(a, uint64(ag)+8)) = e1
	if guarded && uint64(c1+320) >= m.MaxMem || !guarded && uint64(c1+320)|(m.MemSize.Load()-uint64(c1+320+8)) >= 1<<48 {
		panic(oob{})
	}
	yV = *(*int64)(unsafe.Add(a, uint64(c1+320)))
	if yV == e1 {
		eh = J
		goto E
	}
	if !guarded && uint64(c1+336)|(m.MemSize.Load()-uint64(c1+336+8)) >= 1<<48 {
		panic(oob{})
	}
	Pf = *(*int64)(unsafe.Add(a, uint64(c1+336)))
	if Pf == 0 {
		eh = J
		goto E
	}
	m.StepsLeft = b - 1
	cH = m.T0[yV].(func(*base.Module, int64) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint64(ag)+12)) = cH
	if cH == 0 {
		eh = J
		goto E
	}
	*(*int32)(unsafe.Add(a, uint64(ag)+4)) = 0
	h3 = 4
	yW = ag + h3
	yX = l3 + h3
	if 281474976710652 < uint64(yX) {
		h4 = h3
		goto kf
	}
	yY = 0
	m.StepsLeft = b - 1
	yZ = Fn254(m, yW, yX, h3)
	a = m.M
	b = m.StepsLeft
	if yZ == yY {
		y0 = yY
		goto kg
	}
	h4 = yZ
kf:
	if h4 != 0 {
		goto kh
	}
ki:
	y0 = h4
kg:
	if y0 != 0 {
		goto kj
	}
	HP = *(*int32)(unsafe.Add(a, uint64(ag)+4))
	if HP == 0 {
		goto bN
	}
	if HP == cH {
		goto bN
	}
	eh = -22
E:
	m.G0 = ag + 48
	s = eh
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
fj:
	O1 = m.G0
	af = O1 - 48
	m.G0 = af
	e0 = 0
	if guarded && uint64(af) >= m.MaxMem || !guarded && uint64(af)|(m.MemSize.Load()-uint64(af+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(af)+40)) = e0
	*(*int64)(unsafe.Add(a, uint64(af)+32)) = e0
	*(*int64)(unsafe.Add(a, uint64(af)+24)) = e0
	*(*int64)(unsafe.Add(a, uint64(af)+16)) = e0
	*(*int64)(unsafe.Add(a, uint64(af)+8)) = e0
	r3 = -95
	dJ = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(dJ+320) >= m.MaxMem || !guarded && uint64(dJ+320)|(m.MemSize.Load()-uint64(dJ+320+8)) >= 1<<48 {
		panic(oob{})
	}
	yJ = *(*int64)(unsafe.Add(a, uint64(dJ+320)))
	if yJ == e0 {
		ds = r3
		goto t
	}
	if !guarded && uint64(dJ+328)|(m.MemSize.Load()-uint64(dJ+328+8)) >= 1<<48 {
		panic(oob{})
	}
	O2 = *(*int64)(unsafe.Add(a, uint64(dJ+328)))
	if O2 == 0 {
		ds = r3
		goto t
	}
	m.StepsLeft = b - 1
	HG = m.T0[yJ].(func(*base.Module, int64) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint64(af)+12)) = HG
	if HG == 0 {
		ds = r3
		goto t
	}
	*(*int32)(unsafe.Add(a, uint64(af)+4)) = 0
	HH = -14
	hY = 4
	yK = af + hY
	lv = l3 + hY
	if 281474976710652 < uint64(lv) {
		hZ = hY
		goto kk
	}
	yL = 0
	m.StepsLeft = b - 1
	yM = Fn254(m, yK, lv, hY)
	a = m.M
	b = m.StepsLeft
	if yM == yL {
		yN = yL
		goto kl
	}
	hZ = yM
kk:
	if hZ != 0 {
		goto km
	}
kn:
	yN = hZ
kl:
	if yN != 0 {
		ds = HH
		goto t
	}
	pv = 4
	if 281474976710652 < uint64(lv) {
		yO = pv
		goto ko
	}
	m.StepsLeft = b - 1
	O3 = Fn255(m, lv, af+8|pv, pv)
	a = m.M
	b = m.StepsLeft
	yO = O3
ko:
	if yO != 0 {
		ds = HH
		goto t
	}
	HI = *(*int32)(unsafe.Add(a, uint64(af)+4))
	HJ = *(*int32)(unsafe.Add(a, uint64(af)+12))
	if uint32(HI) < uint32(HJ) {
		goto kp
	}
	m.StepsLeft = b - 1
	yP = Fn3267(m, base.I64_extend_i32_u(HJ)<<2, 1052096)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(af)+16)) = yP
	if yP == 0 {
		goto kq
	}
	yQ = c + 1920
	O4 = *(*int64)(unsafe.Add(a, uint64(yQ)))
	h0 = O4 + 16
	yR = 0
	O5 = m.G1
	if guarded && uint64(h0) >= m.MaxMem || !guarded && uint64(h0)|(m.MemSize.Load()-uint64(h0+8)) >= 1<<48 {
		panic(oob{})
	}
	O6 = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(h0))), base.Ui64(yR), base.Ui64(O5)))
	if O6 != yR {
		goto kr
	}
ks:
	lw = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(lw+328) >= m.MaxMem || !guarded && uint64(lw+328)|(m.MemSize.Load()-uint64(lw+328+8)) >= 1<<48 {
		panic(oob{})
	}
	O7 = *(*int64)(unsafe.Add(a, uint64(lw+328)))
	m.StepsLeft = b - 1
	HL = m.T0[O7].(func(*base.Module, int64, int64) int32)(m, c, af+8)
	a = m.M
	b = m.StepsLeft
	O8 = *(*int64)(unsafe.Add(a, uint64(yQ)))
	h1 = O8 + 16
	O9 = 0
	yS = m.G1
	if guarded && uint64(h1) >= m.MaxMem || !guarded && uint64(h1)|(m.MemSize.Load()-uint64(h1+8)) >= 1<<48 {
		panic(oob{})
	}
	Pa = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(h1))), base.Ui64(yS), base.Ui64(O9)))
	if Pa != yS {
		goto kt
	}
ku:
	if HL != 0 {
		nV = HL
		goto aS
	}
	HM = *(*int32)(unsafe.Add(a, uint64(af)+12))
	if 536870912 <= uint32(HM) {
		goto kv
	}
	yU = l3 + 8
	Pb = *(*int64)(unsafe.Add(a, uint64(af)+16))
	h2 = base.I64_extend_i32_u(HM) << 2
	if 281474976710656 < uint64(h2) {
		pw = h2
		goto bO
	}
	if uint64(281474976710656-h2) < uint64(yU) {
		pw = h2
		goto bO
	}
	m.StepsLeft = b - 1
	Pc = Fn255(m, yU, Pb, h2)
	a = m.M
	b = m.StepsLeft
	pw = Pc
bO:
	if pw == 0 {
		goto kw
	}
	HO = -14
kx:
	nV = HO
aS:
	Pd = *(*int64)(unsafe.Add(a, uint64(af)+16))
	m.StepsLeft = b - 1
	Fn3244(m, Pd)
	a = m.M
	b = m.StepsLeft
	ds = nV
t:
	m.G0 = af + 48
	s = ds
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
fi:
	OV = m.G0
	lt = 16
	aF = OV - lt
	m.G0 = aF
	yp = 0
	if guarded && uint64(aF) >= m.MaxMem || !guarded && uint64(aF)|(m.MemSize.Load()-uint64(aF+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aF)+8)) = yp
	*(*int64)(unsafe.Add(a, uint64(aF))) = yp
	if 281474976710640 < uint64(l3) {
		hW = lt
		goto ky
	}
	yq = 0
	m.StepsLeft = b - 1
	yr = Fn254(m, aF, l3, lt)
	a = m.M
	b = m.StepsLeft
	if yr == yq {
		ys = yq
		goto kz
	}
	hW = yr
ky:
	if hW != 0 {
		goto kA
	}
kB:
	ys = hW
kz:
	if ys != 0 {
		goto kC
	}
	lu = *(*int64)(unsafe.Add(a, uint64(aF)+8))
	if lu == 0 {
		j3 = jQ
		goto ak
	}
	yt = lu - int64(uint64(lu)>>1)&6148914691236517205
	yu = 3689348814741910323
	yv = int64(uint64(yt)>>2)&yu + yt&yu
	yw = (int64(uint64(yv)>>4) + yv) & 1085102592571150095
	yx = int64(uint64(yw)>>8) + yw
	yy = int64(uint64(yx)>>16) + yx
	ps = 0
	*(*int64)(unsafe.Add(a, uint64(aF))) = ps
	*(*int64)(unsafe.Add(a, uint64(aF)+8)) = ps
	*(*int32)(unsafe.Add(a, uint64(aF))) = 55
	HE = -12
	yz = (int64(uint64(yy)>>32) + yy) & 255 << 32
	if yz < ps {
		j3 = HE
		goto ak
	}
	m.StepsLeft = b - 1
	dH = Fn3267(m, int64(uint64(yz)>>30), 1052096)
	a = m.M
	b = m.StepsLeft
	if dH == 0 {
		j3 = HE
		goto ak
	}
	cl = 0
	pt = 0
	nT = 0
kD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yA = int64(1) << (uint(pt) % 64)
	if yA&lu == 0 {
		eg = cl
		goto al
	}
	bq = *(*int64)(unsafe.Add(a, uint64(c+720)))
	switch nT - 4 {
	case 0:
		gd = 64
		goto F
	case 1:
		goto kE
	case 2:
		goto kF
	case 3:
		goto kG
	case 4:
		goto kH
	case 5:
		goto kI
	default:
	}
am:
	if guarded && uint64(bq+264) >= m.MaxMem || !guarded && uint64(bq+264)|(m.MemSize.Load()-uint64(bq+264+8)) >= 1<<48 {
		panic(oob{})
	}
	yD = *(*int64)(unsafe.Add(a, uint64(bq+264)))
	if yD == 0 {
		eg = cl
		goto al
	}
	if guarded && uint64(bq+208) >= m.MaxMem || !guarded && uint64(bq+208)|(m.MemSize.Load()-uint64(bq+208+8)) >= 1<<48 {
		panic(oob{})
	}
	OX = *(*int64)(unsafe.Add(a, uint64(bq+208)))
	if OX == 0 {
		eg = cl
		goto al
	}
	m.StepsLeft = b - 1
	XO = m.T0[yD].(func(*base.Module, int64, int32) int32)(m, c, nT)
	a = m.M
	b = m.StepsLeft
	r1 = XO
kJ:
	if 0 <= r1 {
		gd = r1
		goto F
	}
	eg = cl
al:
	yE = pt + 1
	if yE != 64 {
		cl = eg
		pt = yE
		nT = nT + 1
		goto kD
	}
	r2 = -14
	yF = 16
	if 281474976710640 < uint64(l3) {
		yG = yF
		goto kK
	}
	m.StepsLeft = b - 1
	OZ = Fn255(m, l3, aF, yF)
	a = m.M
	b = m.StepsLeft
	yG = OZ
kK:
	if yG != 0 {
		nU = r2
		goto aT
	}
	if eg < 0 {
		goto kL
	}
	dI = base.I64_extend_i32_s(eg) << 2
kM:
	if 2147483648 <= uint64(dI) {
		goto kN
	}
	yI = l3 + 16
	if 281474976710656 < uint64(dI) {
		pu = dI
		goto bP
	}
	if uint64(281474976710656-dI) < uint64(yI) {
		pu = dI
		goto bP
	}
	m.StepsLeft = b - 1
	O0 = Fn255(m, yI, dH, dI)
	a = m.M
	b = m.StepsLeft
	pu = O0
bP:
	if pu == 0 {
		goto kO
	}
	HF = -14
kP:
	nU = HF
aT:
	m.StepsLeft = b - 1
	Fn3244(m, dH)
	a = m.M
	b = m.StepsLeft
	j3 = nU
ak:
	m.G0 = aF + 16
	s = j3
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
fh:
	OR = m.G0
	cw = OR - 16
	m.G0 = cw
	yj = 0
	if guarded && uint64(cw) >= m.MaxMem || !guarded && uint64(cw)|(m.MemSize.Load()-uint64(cw+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cw)+8)) = yj
	lp = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(lp+296) >= m.MaxMem || !guarded && uint64(lp+296)|(m.MemSize.Load()-uint64(lp+296+8)) >= 1<<48 {
		panic(oob{})
	}
	OS = *(*int64)(unsafe.Add(a, uint64(lp+296)))
	if OS == yj {
		j2 = J
		goto an
	}
	lq = *(*int64)(unsafe.Add(a, uint64(c+1920)))
	if guarded && uint64(lq+44) >= m.MaxMem || !guarded && uint64(lq+44)|(m.MemSize.Load()-uint64(lq+44+1)) >= 1<<48 {
		panic(oob{})
	}
	XM = int32(*(*uint8)(unsafe.Add(a, uint64(lq+44))))
	if XM&4 != 0 {
		goto kQ
	}
	lr = 8
	yk = cw + lr
	if 281474976710648 < uint64(l3) {
		hV = lr
		goto kR
	}
	yl = 0
	m.StepsLeft = b - 1
	ym = Fn254(m, yk, l3, lr)
	a = m.M
	b = m.StepsLeft
	if ym == yl {
		yn = yl
		goto kS
	}
	hV = ym
kR:
	if hV != 0 {
		goto kT
	}
kU:
	yn = hV
kS:
	if yn != 0 {
		goto kV
	}
	ls = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(ls+296) >= m.MaxMem || !guarded && uint64(ls+296)|(m.MemSize.Load()-uint64(ls+296+8)) >= 1<<48 {
		panic(oob{})
	}
	OT = *(*int64)(unsafe.Add(a, uint64(ls+296)))
	m.StepsLeft = b - 1
	HC = m.T0[OT].(func(*base.Module, int64, int64) int32)(m, c, cw+8|4)
	a = m.M
	b = m.StepsLeft
	if HC != 0 {
		j2 = HC
		goto an
	}
	pr = 8
	if 281474976710648 < uint64(l3) {
		yo = pr
		goto kW
	}
	m.StepsLeft = b - 1
	OU = Fn255(m, l3, cw+pr, pr)
	a = m.M
	b = m.StepsLeft
	yo = OU
kW:
	if yo == 0 {
		goto kX
	}
	HD = -14
kY:
	j2 = HD
an:
	m.G0 = cw + 16
	s = j2
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
fg:
	lo = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(lo+288) >= m.MaxMem || !guarded && uint64(lo+288)|(m.MemSize.Load()-uint64(lo+288+8)) >= 1<<48 {
		panic(oob{})
	}
	yi = *(*int64)(unsafe.Add(a, uint64(lo+288)))
	if yi == 0 {
		goto kZ
	}
	m.StepsLeft = b - 1
	XL = m.T0[yi].(func(*base.Module, int64, int64) int32)(m, c, e+8)
	a = m.M
	b = m.StepsLeft
	s = XL
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
ff:
	OF = m.G0
	S = OF - 208
	m.G0 = S
	b9 = *(*int64)(unsafe.Add(a, uint64(c+720)))
	x6 = 192
	base.MemoryFill64(m, S+16, int32(0), x6)
	if guarded && uint64(S) >= m.MaxMem || !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(S)+8)) = x6
	if guarded && uint64(b9+280) >= m.MaxMem || !guarded && uint64(b9+280)|(m.MemSize.Load()-uint64(b9+280+8)) >= 1<<48 {
		panic(oob{})
	}
	OG = *(*int64)(unsafe.Add(a, uint64(b9+280)))
	if OG == 0 {
		ef = J
		goto G
	}
	eX = S + 16
	pm = S + 8
	if 2 <= uint32(g-41) {
		goto k0
	}
	x9 = 16
	*(*int64)(unsafe.Add(a, uint64(pm))) = x9
	Hw = -14
	m.StepsLeft = b - 1
	OH = Fn8318(m, eX, l3, x9)
	a = m.M
	b = m.StepsLeft
	if OH != 0 {
		nS = Hw
		goto ao
	}
	if !guarded && uint64(S+23)|(m.MemSize.Load()-uint64(S+23+1)) >= 1<<48 {
		panic(oob{})
	}
	XE = int32(*(*uint8)(unsafe.Add(a, uint64(S+23))))
	if XE&32 == 0 {
		goto aU
	}
	ya = 192
	*(*int64)(unsafe.Add(a, uint64(pm))) = ya
	m.StepsLeft = b - 1
	OI = Fn8318(m, eX, l3, ya)
	a = m.M
	b = m.StepsLeft
	if OI != 0 {
		nS = Hw
		goto ao
	}
	XF = int32(*(*uint8)(unsafe.Add(a, uint64(S+23))))
	if XF&32 != 0 {
		goto aU
	}
	j1 = -22
aV:
	if j1 != 0 {
		ef = j1
		goto G
	}
	if g == 50 {
		goto k1
	}
	ON = *(*int64)(unsafe.Add(a, uint64(b9+280)))
	m.StepsLeft = b - 1
	XK = m.T0[ON].(func(*base.Module, int64, int64) int32)(m, c, S+16)
	a = m.M
	b = m.StepsLeft
	ef = XK
G:
	m.G0 = S + 208
	s = ef
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
fe:
	Ox = m.G0
	U = Ox - 208
	m.G0 = U
	hQ = *(*int64)(unsafe.Add(a, uint64(c+720)))
	base.MemoryFill64(m, U+16, int32(0), int64(192))
	if guarded && uint64(hQ+272) >= m.MaxMem || !guarded && uint64(hQ+272)|(m.MemSize.Load()-uint64(hQ+272+8)) >= 1<<48 {
		panic(oob{})
	}
	Oy = *(*int64)(unsafe.Add(a, uint64(hQ+272)))
	if Oy == 0 {
		goto k2
	}
	if guarded && uint64(U) >= m.MaxMem || !guarded && uint64(U)|(m.MemSize.Load()-uint64(U+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(U)+8)) = 192
	eV = U + 16
	pi = U + 8
	if 2 <= uint32(g-41) {
		goto k3
	}
	x0 = 16
	*(*int64)(unsafe.Add(a, uint64(pi))) = x0
	Hp = -14
	m.StepsLeft = b - 1
	Oz = Fn8318(m, eV, l3, x0)
	a = m.M
	b = m.StepsLeft
	if Oz != 0 {
		nQ = Hp
		goto ap
	}
	if !guarded && uint64(U+23)|(m.MemSize.Load()-uint64(U+23+1)) >= 1<<48 {
		panic(oob{})
	}
	Xu = int32(*(*uint8)(unsafe.Add(a, uint64(U+23))))
	if Xu&32 == 0 {
		goto aW
	}
	x1 = 192
	*(*int64)(unsafe.Add(a, uint64(pi))) = x1
	m.StepsLeft = b - 1
	OA = Fn8318(m, eV, l3, x1)
	a = m.M
	b = m.StepsLeft
	if OA != 0 {
		nQ = Hp
		goto ap
	}
	Xv = int32(*(*uint8)(unsafe.Add(a, uint64(U+23))))
	if Xv&32 != 0 {
		goto aW
	}
	jZ = -22
aX:
	if jZ != 0 {
		j0 = jZ
		goto aq
	}
	if !guarded && uint64(U)|(m.MemSize.Load()-uint64(U+20)) >= 1<<48 {
		panic(oob{})
	}
	Xx = *(*int32)(unsafe.Add(a, uint64(U)+16))
	if Xx != 48 {
		eW = V
		goto bQ
	}
	if !guarded && uint64(U)|(m.MemSize.Load()-uint64(U+204)) >= 1<<48 {
		panic(oob{})
	}
	rZ = *(*int32)(unsafe.Add(a, uint64(U)+200))
	if rZ == 0 {
		eW = V
		goto bQ
	}
	Hr = -12
	if 1048576 < uint32(rZ) {
		j0 = Hr
		goto aq
	}
	m.StepsLeft = b - 1
	x2 = Fn3267(m, base.I64_extend_i32_u(rZ<<2), 1052096)
	a = m.M
	b = m.StepsLeft
	if x2 == 0 {
		j0 = Hr
		goto aq
	}
	eW = x2
bQ:
	OC = *(*int64)(unsafe.Add(a, uint64(hQ+272)))
	m.StepsLeft = b - 1
	Hs = m.T0[OC].(func(*base.Module, int64, int64, int64) int32)(m, c, U+16, eW)
	a = m.M
	b = m.StepsLeft
	if 0 <= Hs {
		goto k4
	}
	Hv = Hs
k5:
	m.StepsLeft = b - 1
	Fn3244(m, eW)
	a = m.M
	b = m.StepsLeft
	j0 = Hv
aq:
	m.G0 = U + 208
	s = j0
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
fd:
	Ov = m.G0
	hO = 192
	a7 = Ov - hO
	m.G0 = a7
	base.MemoryFill64(m, a7, int32(0), hO)
	if 281474976710464 < uint64(l3) {
		hP = hO
		goto k6
	}
	xT = 0
	m.StepsLeft = b - 1
	xU = Fn254(m, a7, l3, hO)
	a = m.M
	b = m.StepsLeft
	if xU == xT {
		xV = xT
		goto k7
	}
	hP = xU
k6:
	if hP != 0 {
		goto k8
	}
k9:
	xV = hP
k7:
	if xV != 0 {
		goto la
	}
	if guarded && uint64(a7) >= m.MaxMem || !guarded && uint64(a7)|(m.MemSize.Load()-uint64(a7+4)) >= 1<<48 {
		panic(oob{})
	}
	Xr = *(*int32)(unsafe.Add(a, uint64(a7)))
	if Xr != 45 {
		goto lb
	}
	m.StepsLeft = b - 1
	rY = Fn12666(m, c)
	a = m.M
	b = m.StepsLeft
	if rY < 0 {
		nP = rY
		goto aY
	}
	if !guarded && uint64(a7)|(m.MemSize.Load()-uint64(a7+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a7)+8)) = base.I64_extend_i32_u(rY)
	xW = 192
	if 281474976710464 < uint64(l3) {
		xX = xW
		goto lc
	}
	m.StepsLeft = b - 1
	Ow = Fn255(m, l3, a7, xW)
	a = m.M
	b = m.StepsLeft
	xX = Ow
lc:
	if base.I32_wrap_i64(xX) != 0 {
		goto ld
	}
	Ho = 0
le:
	nP = Ho
aY:
	m.G0 = a7 + 192
	s = nP
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
fc:
	Ol = m.G0
	O = Ol - 256
	m.G0 = O
	a6 = *(*int64)(unsafe.Add(a, uint64(c+720)))
	Hf = 0
	if guarded && uint64(O) >= m.MaxMem || !guarded && uint64(O)|(m.MemSize.Load()-uint64(O+256)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(O)+252)) = Hf
	base.MemoryFill64(m, O+48, Hf, int64(192))
	if guarded && uint64(a6+352) >= m.MaxMem || !guarded && uint64(a6+352)|(m.MemSize.Load()-uint64(a6+352+8)) >= 1<<48 {
		panic(oob{})
	}
	Om = *(*int64)(unsafe.Add(a, uint64(a6+352)))
	if Om == 0 {
		goto lf
	}
	Hg = -14
	xH = O + 48
	pg = 16
	if 281474976710640 < uint64(l3) {
		hJ = pg
		goto lg
	}
	xI = 0
	m.StepsLeft = b - 1
	xJ = Fn254(m, xH, l3, pg)
	a = m.M
	b = m.StepsLeft
	if xJ == xI {
		xK = xI
		goto lh
	}
	hJ = xJ
lg:
	if hJ != 0 {
		goto li
	}
lj:
	xK = hJ
lh:
	if xK != 0 {
		ck = Hg
		goto m
	}
	Hh = *(*int32)(unsafe.Add(a, uint64(O)+52))
	if Hh&536870912 != 0 {
		goto lk
	}
	Xl = *(*int32)(unsafe.Add(a, uint64(O)+48))
	if Xl == 42 {
		nN = Hh
		goto bR
	}
	ck = -22
m:
	m.G0 = O + 256
	s = ck
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
fb:
	Oa = m.G0
	T = Oa - 208
	m.G0 = T
	G6 = 0
	base.MemoryFill64(m, T+16, G6, int64(192))
	cu = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(T) >= m.MaxMem || !guarded && uint64(T)|(m.MemSize.Load()-uint64(T+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(T)+8)) = G6
	xv = 0
	*(*int64)(unsafe.Add(a, uint64(T))) = xv
	if guarded && uint64(cu+344) >= m.MaxMem || !guarded && uint64(cu+344)|(m.MemSize.Load()-uint64(cu+344+8)) >= 1<<48 {
		panic(oob{})
	}
	Ob = *(*int64)(unsafe.Add(a, uint64(cu+344)))
	if Ob == xv {
		goto ll
	}
	hE = 16
	G7 = -14
	xw = T + hE
	if 281474976710640 < uint64(l3) {
		hF = hE
		goto lm
	}
	xx = 0
	m.StepsLeft = b - 1
	xy = Fn254(m, xw, l3, hE)
	a = m.M
	b = m.StepsLeft
	if xy == xx {
		xz = xx
		goto ln
	}
	hF = xy
lm:
	if hF != 0 {
		goto lo
	}
lp:
	xz = hF
ln:
	if xz != 0 {
		dr = G7
		goto u
	}
	if !guarded && uint64(T)|(m.MemSize.Load()-uint64(T+24)) >= 1<<48 {
		panic(oob{})
	}
	G8 = *(*int32)(unsafe.Add(a, uint64(T)+20))
	if G8&536870912 == 0 {
		eU = hE
		nM = G8
		goto bS
	}
	lm = 192
	xA = T + 16
	if 281474976710464 < uint64(l3) {
		hG = lm
		goto lq
	}
	xB = 0
	m.StepsLeft = b - 1
	xC = Fn254(m, xA, l3, lm)
	a = m.M
	b = m.StepsLeft
	if xC == xB {
		xD = xB
		goto lr
	}
	hG = xC
lq:
	if hG != 0 {
		goto ls
	}
lt:
	xD = hG
lr:
	if xD != 0 {
		dr = G7
		goto u
	}
	G9 = *(*int32)(unsafe.Add(a, uint64(T)+20))
	if G9&536870912 != 0 {
		eU = lm
		nM = G9
		goto bS
	}
	dr = -22
u:
	m.G0 = T + 208
	s = dr
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
fa:
	lk = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(lk+256) >= m.MaxMem || !guarded && uint64(lk+256)|(m.MemSize.Load()-uint64(lk+256+8)) >= 1<<48 {
		panic(oob{})
	}
	xq = *(*int64)(unsafe.Add(a, uint64(lk+256)))
	N9 = m.G0
	cW = N9 - 16
	m.G0 = cW
	if xq == 0 {
		rW = -95
		goto bT
	}
	if guarded && uint64(cW) >= m.MaxMem || !guarded && uint64(cW)|(m.MemSize.Load()-uint64(cW+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cW)+8)) = 0
	ll = 8
	xr = cW + ll
	if 281474976710648 < uint64(l3) {
		hD = ll
		goto lu
	}
	xs = 0
	m.StepsLeft = b - 1
	xt = Fn254(m, xr, l3, ll)
	a = m.M
	b = m.StepsLeft
	if xt == xs {
		xu = xs
		goto lv
	}
	hD = xt
lu:
	if hD != 0 {
		goto lw
	}
lx:
	xu = hD
lv:
	if xu != 0 {
		rW = -14
		goto bT
	}
	Xg = *(*int32)(unsafe.Add(a, uint64(cW)+12))
	m.StepsLeft = b - 1
	Xh = m.T0[xq].(func(*base.Module, int64, int32) int32)(m, c, Xg)
	a = m.M
	b = m.StepsLeft
	rW = Xh
bT:
	m.G0 = cW + 16
	s = rW
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
e9:
	lj = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(lj+248) >= m.MaxMem || !guarded && uint64(lj+248)|(m.MemSize.Load()-uint64(lj+248+8)) >= 1<<48 {
		panic(oob{})
	}
	xn = *(*int64)(unsafe.Add(a, uint64(lj+248)))
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+148)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d)+144)) = 39
	if xn == 0 {
		s = J
		k = c
		p = l3
		j = d
		q = e
		v = l
		r = f
		u = g
		o = i
		t = h
		goto a
	}
	m.StepsLeft = b - 1
	Xf = m.T0[xn].(func(*base.Module, int64) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+152)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d)+148)) = Xf
	xo = 8
	if 281474976710648 < uint64(l3) {
		xp = xo
		goto ly
	}
	m.StepsLeft = b - 1
	N8 = Fn255(m, l3, d+144, xo)
	a = m.M
	b = m.StepsLeft
	xp = N8
ly:
	if xp != 0 {
		goto lz
	}
	s = 0
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
e8:
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+152)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+144)) = 0
	xf = d + 144
	pc = 8
	if 281474976710648 < uint64(l3) {
		hC = pc
		goto lA
	}
	xg = 0
	m.StepsLeft = b - 1
	xh = Fn254(m, xf, l3, pc)
	a = m.M
	b = m.StepsLeft
	if xh == xg {
		xi = xg
		goto lB
	}
	hC = xh
lA:
	if hC != 0 {
		goto lC
	}
lD:
	xi = hC
lB:
	if xi != 0 {
		s = -14
		k = c
		p = l3
		j = d
		q = e
		v = l
		r = f
		u = g
		o = i
		t = h
		goto a
	}
	nL = *(*int32)(unsafe.Add(a, uint64(d)+148))
	if nL&-402686337 != 0 {
		goto lE
	}
	xj = base.I64_extend_i32_u(nL&33152) | base.I64_extend_i32_u(nL&134217728)<<11
	if uint32(nL) < 268435456 {
		goto lF
	}
	pd = xj | 549755813888
lG:
	N7 = *(*int64)(unsafe.Add(a, uint64(c+168)))
	pe = pd ^ N7&824633753984
	xk = *(*int64)(unsafe.Add(a, uint64(c+456)))
	if pe&(xk^-1) != 0 {
		goto lH
	}
	xl = c + 464
	xm = *(*int64)(unsafe.Add(a, uint64(xl)))
	*(*int64)(unsafe.Add(a, uint64(xl))) = (pd^xm)&pe ^ xm
	m.StepsLeft = b - 1
	Xe = Fn11733(m, c)
	a = m.M
	b = m.StepsLeft
	G4 = 0
lI:
	G5 = G4
lJ:
	s = G5
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
e7:
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+148)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d)+144)) = 37
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+152)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d)+148)) = base.I32_wrap_i64(int64(uint64(l)>>11))&402653184 | base.I32_wrap_i64(l)&33152
	xd = 8
	if 281474976710648 < uint64(l3) {
		xe = xd
		goto lK
	}
	m.StepsLeft = b - 1
	N6 = Fn255(m, l3, d+144, xd)
	a = m.M
	b = m.StepsLeft
	xe = N6
lK:
	if xe == 0 {
		goto lL
	}
	GY = -14
lM:
	s = GY
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
e6:
	N3 = m.G0
	bC = N3 - 16
	m.G0 = bC
	if guarded && uint64(bC) >= m.MaxMem || !guarded && uint64(bC)|(m.MemSize.Load()-uint64(bC+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bC)+8)) = 0
	li = 8
	w6 = bC + li
	if 281474976710648 < uint64(l3) {
		hA = li
		goto lN
	}
	w7 = 0
	m.StepsLeft = b - 1
	w8 = Fn254(m, w6, l3, li)
	a = m.M
	b = m.StepsLeft
	if w8 == w7 {
		w9 = w7
		goto lO
	}
	hA = w8
lN:
	if hA != 0 {
		goto lP
	}
lQ:
	w9 = hA
lO:
	if w9 != 0 {
		gc = -14
		goto O
	}
	GV = int32(*(*uint8)(unsafe.Add(a, uint64(c+768))))
	Xb = *(*int32)(unsafe.Add(a, uint64(bC)+12))
	if uint32(Xb) < uint32(GV) {
		gc = -525
		goto O
	}
	*(*int32)(unsafe.Add(a, uint64(bC)+12)) = GV
	pa = 8
	if 281474976710648 < uint64(l3) {
		xa = pa
		goto lR
	}
	m.StepsLeft = b - 1
	N4 = Fn255(m, l3, bC+pa, pa)
	a = m.M
	b = m.StepsLeft
	xa = N4
lR:
	if xa != 0 {
		gc = -14
		goto O
	}
	GW = *(*int32)(unsafe.Add(a, uint64(bC)+12))
	if GW < 0 {
		goto lS
	}
	xc = l3 + 8
	hB = base.I64_extend_i32_u(GW)
	if 281474976710656 < uint64(hB) {
		pb = hB
		goto bU
	}
	if uint64(281474976710656-hB) < uint64(xc) {
		pb = hB
		goto bU
	}
	m.StepsLeft = b - 1
	N5 = Fn255(m, xc, c+735, hB)
	a = m.M
	b = m.StepsLeft
	pb = N5
bU:
	if pb == 0 {
		goto lT
	}
	GX = -14
lU:
	gc = GX
O:
	m.G0 = bC + 16
	s = gc
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
e5:
	NY = m.G0
	bp = NY - 16
	m.G0 = bp
	wW = 0
	if guarded && uint64(bp) >= m.MaxMem || !guarded && uint64(bp)|(m.MemSize.Load()-uint64(bp+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bp)+8)) = wW
	cV = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(cV+224) >= m.MaxMem || !guarded && uint64(cV+224)|(m.MemSize.Load()-uint64(cV+224+8)) >= 1<<48 {
		panic(oob{})
	}
	NZ = *(*int64)(unsafe.Add(a, uint64(cV+224)))
	if NZ == wW {
		ec = J
		goto H
	}
	if !guarded && uint64(cV+264)|(m.MemSize.Load()-uint64(cV+264+8)) >= 1<<48 {
		panic(oob{})
	}
	wX = *(*int64)(unsafe.Add(a, uint64(cV+264)))
	if wX == 0 {
		ec = J
		goto H
	}
	m.StepsLeft = b - 1
	eb = m.T0[wX].(func(*base.Module, int64, int32) int32)(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if eb < 0 {
		goto lV
	}
	if 268435455 < uint32(eb) {
		ec = -12
		goto H
	}
	if eb != 0 {
		goto bV
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[31]) {
		panic(oob{})
	}
	W7 = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if W7 != 0 {
		goto bV
	}
	W8 = 1
	*(*uint8)(unsafe.Add(a, _consts[32])) = uint8(W8)
	wY = 0
	m.StepsLeft = b - 1
	Fn322(m, 880206, 2542, wY, wY)
	a = m.M
	b = m.StepsLeft
bV:
	lh = 8
	wZ = bp + lh
	if 281474976710648 < uint64(l3) {
		hy = lh
		goto lW
	}
	w0 = 0
	m.StepsLeft = b - 1
	w1 = Fn254(m, wZ, l3, lh)
	a = m.M
	b = m.StepsLeft
	if w1 == w0 {
		w2 = w0
		goto lX
	}
	hy = w1
lW:
	if hy != 0 {
		goto lY
	}
lZ:
	w2 = hy
lX:
	if w2 != 0 {
		ec = -14
		goto H
	}
	GT = *(*int32)(unsafe.Add(a, uint64(bp)+12))
	if GT == eb {
		goto l0
	}
	GU = 0
l1:
	if GT != 0 {
		goto l2
	}
	nJ = eb
l3:
	*(*int32)(unsafe.Add(a, uint64(bp)+12)) = nJ
	if nJ != 0 {
		goto l4
	}
	o7 = 0
l5:
	nK = -14
	o8 = 8
	if 281474976710648 < uint64(l3) {
		w3 = o8
		goto l6
	}
	m.StepsLeft = b - 1
	N1 = Fn255(m, l3, bp+o8, o8)
	a = m.M
	b = m.StepsLeft
	w3 = N1
l6:
	if w3 != 0 {
		jY = nK
		goto ar
	}
	rV = *(*int32)(unsafe.Add(a, uint64(bp)+12))
	if rV != 0 {
		goto l7
	}
l8:
	jY = 0
ar:
	m.StepsLeft = b - 1
	Fn3244(m, o7)
	a = m.M
	b = m.StepsLeft
	ec = jY
H:
	m.G0 = bp + 16
	s = ec
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
e4:
	Nq = m.G0
	b8 = Nq - 16
	m.G0 = b8
	wI = 0
	if guarded && uint64(b8) >= m.MaxMem || !guarded && uint64(b8)|(m.MemSize.Load()-uint64(b8+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b8)+8)) = wI
	dE = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(dE+216) >= m.MaxMem || !guarded && uint64(dE+216)|(m.MemSize.Load()-uint64(dE+216+8)) >= 1<<48 {
		panic(oob{})
	}
	Nr = *(*int64)(unsafe.Add(a, uint64(dE+216)))
	if Nr == wI {
		goto l9
	}
	k6 = *(*int64)(unsafe.Add(a, uint64(c+1920)))
	if guarded && uint64(k6+44) >= m.MaxMem || !guarded && uint64(k6+44)|(m.MemSize.Load()-uint64(k6+44+1)) >= 1<<48 {
		panic(oob{})
	}
	WQ = int32(*(*uint8)(unsafe.Add(a, uint64(k6+44))))
	if WQ&1 != 0 {
		goto ma
	}
	k7 = 8
	wJ = b8 + k7
	if 281474976710648 < uint64(l3) {
		ht = k7
		goto mb
	}
	wK = 0
	m.StepsLeft = b - 1
	wL = Fn254(m, wJ, l3, k7)
	a = m.M
	b = m.StepsLeft
	if wL == wK {
		wM = wK
		goto mc
	}
	ht = wL
mb:
	if ht != 0 {
		goto md
	}
me:
	wM = ht
mc:
	if wM != 0 {
		goto mf
	}
	Ns = *(*int64)(unsafe.Add(a, uint64(dE+216)))
	m.StepsLeft = b - 1
	nI = m.T0[Ns].(func(*base.Module, int64, int32) int32)(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if nI < 0 {
		jX = nI
		goto as
	}
	Nt = *(*int64)(unsafe.Add(a, uint64(c+1920)))
	hu = Nt + 44
	if guarded && uint64(hu) >= m.MaxMem || !guarded && uint64(hu)|(m.MemSize.Load()-uint64(hu+1)) >= 1<<48 {
		panic(oob{})
	}
	WR = int32(*(*uint8)(unsafe.Add(a, uint64(hu))))
	rU = 1
	WS = WR | rU
	*(*uint8)(unsafe.Add(a, uint64(hu))) = uint8(WS)
	GK = m.G2
	m.G2 = 0
	a5 = m.G1
	if guarded && uint64(a5+12) >= m.MaxMem || !guarded && uint64(a5+12)|(m.MemSize.Load()-uint64(a5+12+4)) >= 1<<48 {
		panic(oob{})
	}
	k8 = int64(*(*uint32)(unsafe.Add(a, uint64(a5+12))))
	if guarded && uint64(k8<<3+11969776) >= m.MaxMem || !guarded && uint64(k8<<3+11969776)|(m.MemSize.Load()-uint64(k8<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	Nu = *(*int64)(unsafe.Add(a, uint64(k8<<3+11969776)))
	Nv = *(*int64)(unsafe.Add(a, uint64(c+1224)))
	hv = Nu + Nv
	if guarded && uint64(hv) >= m.MaxMem || !guarded && uint64(hv)|(m.MemSize.Load()-uint64(hv+4)) >= 1<<48 {
		panic(oob{})
	}
	WT = *(*int32)(unsafe.Add(a, uint64(hv)))
	*(*int32)(unsafe.Add(a, uint64(hv))) = WT + rU
	if GK != rU {
		goto bW
	}
	k9 = m.G3
	if guarded && uint64(k9) >= m.MaxMem || !guarded && uint64(k9)|(m.MemSize.Load()-uint64(k9+4)) >= 1<<48 {
		panic(oob{})
	}
	WU = *(*int32)(unsafe.Add(a, uint64(k9)))
	if WU == 0 {
		goto bW
	}
	m.StepsLeft = b - 1
	Fn163(m)
	a = m.M
	b = m.StepsLeft
mg:
	WV = int32(*(*uint8)(unsafe.Add(a, uint64(c+2073))))
	if WV == 0 {
		goto mh
	}
mi:
	la = c + 2080
	Nx = 0
	wN = m.G1
	if !guarded && uint64(la)|(m.MemSize.Load()-uint64(la+8)) >= 1<<48 {
		panic(oob{})
	}
	Ny = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(la))), base.Ui64(wN), base.Ui64(Nx)))
	if Ny != wN {
		goto mj
	}
bX:
	if i != 0 {
		goto mk
	}
ml:
	if nI == 0 {
		goto mm
	}
	cU = c + 2080
	NA = int64(*(*uint32)(unsafe.Add(a, uint64(b8)+12)))
	GM = nI << 1
	WW = base.I32_div_s(int32(100), GM)
	wP = c + 2073
	wQ = c + 1800
	lc = 0
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto mn
	}
mo:
	WX = int32(*(*uint8)(unsafe.Add(a, uint64(wP))))
	if WX == 0 {
		goto mp
	}
mq:
	wS = 0
	NF = m.G1
	if !guarded && uint64(cU)|(m.MemSize.Load()-uint64(cU+8)) >= 1<<48 {
		panic(oob{})
	}
	NG = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(cU))), base.Ui64(wS), base.Ui64(NF)))
	if NG != wS {
		goto mr
	}
bZ:
	if lc&1 == 0 {
		goto ms
	}
	GN = 3
mt:
	NH = *(*int64)(unsafe.Add(a, uint64(dE+216)))
	m.StepsLeft = b - 1
	GO = m.T0[NH].(func(*base.Module, int64, int32) int32)(m, c, GN)
	a = m.M
	b = m.StepsLeft
	WY = int32(*(*uint8)(unsafe.Add(a, uint64(wP))))
	if WY == 0 {
		goto mu
	}
mv:
	NJ = 0
	wT = m.G1
	if !guarded && uint64(cU)|(m.MemSize.Load()-uint64(cU+8)) >= 1<<48 {
		panic(oob{})
	}
	NK = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(cU))), base.Ui64(wT), base.Ui64(NJ)))
	if NK != wT {
		goto mw
	}
b0:
	if i != 0 {
		goto mx
	}
my:
	if GO != 0 {
		jW = GO
		goto at
	}
	ld = m.G1
	if guarded && uint64(ld+24) >= m.MaxMem || !guarded && uint64(ld+24)|(m.MemSize.Load()-uint64(ld+24+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(ld+24))) = 1
	m.StepsLeft = b - 1
	NL = Fn1770(m, base.I64_extend_i32_s(WW))
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(a5) >= m.MaxMem || !guarded && uint64(a5)|(m.MemSize.Load()-uint64(a5+8)) >= 1<<48 {
		panic(oob{})
	}
	NM = *(*int64)(unsafe.Add(a, uint64(a5)))
	if NM&4 != 0 {
		goto mz
	}
mA:
	GQ = 0
	NN = *(*int64)(unsafe.Add(a, uint64(a5)))
	if NN&2 != 0 {
		jW = GQ
		goto at
	}
	o5 = lc + 1
	W0 = *(*int32)(unsafe.Add(a, uint64(b8)+12))
	if W0 == 0 {
		lc = o5
		goto bY
	}
	if uint64(o5) < uint64(NA*base.I64_extend_i32_u(GM)) {
		lc = o5
		goto bY
	}
	jW = GQ
at:
	if i != 0 {
		goto mB
	}
mC:
	W1 = int32(*(*uint8)(unsafe.Add(a, uint64(c+2073))))
	if W1 == 0 {
		goto mD
	}
mE:
	le = c + 2080
	wV = 0
	NS = m.G1
	if !guarded && uint64(le)|(m.MemSize.Load()-uint64(le+8)) >= 1<<48 {
		panic(oob{})
	}
	NT = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(le))), base.Ui64(wV), base.Ui64(NS)))
	if NT != wV {
		goto mF
	}
b1:
	GR = m.G2
	m.G2 = 0
	lf = int64(*(*uint32)(unsafe.Add(a, uint64(a5+12))))
	if guarded && uint64(lf<<3+11969776) >= m.MaxMem || !guarded && uint64(lf<<3+11969776)|(m.MemSize.Load()-uint64(lf<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	NU = *(*int64)(unsafe.Add(a, uint64(lf<<3+11969776)))
	NV = *(*int64)(unsafe.Add(a, uint64(c+1224)))
	hw = NU + NV
	if guarded && uint64(hw) >= m.MaxMem || !guarded && uint64(hw)|(m.MemSize.Load()-uint64(hw+4)) >= 1<<48 {
		panic(oob{})
	}
	W2 = *(*int32)(unsafe.Add(a, uint64(hw)))
	GS = 1
	*(*int32)(unsafe.Add(a, uint64(hw))) = W2 - GS
	if GR != GS {
		goto b2
	}
	lg = m.G3
	if guarded && uint64(lg) >= m.MaxMem || !guarded && uint64(lg)|(m.MemSize.Load()-uint64(lg+4)) >= 1<<48 {
		panic(oob{})
	}
	W3 = *(*int32)(unsafe.Add(a, uint64(lg)))
	if W3 == 0 {
		goto b2
	}
	m.StepsLeft = b - 1
	Fn163(m)
	a = m.M
	b = m.StepsLeft
mG:
	NW = *(*int64)(unsafe.Add(a, uint64(c+1920)))
	hx = NW + 44
	if guarded && uint64(hx) >= m.MaxMem || !guarded && uint64(hx)|(m.MemSize.Load()-uint64(hx+1)) >= 1<<48 {
		panic(oob{})
	}
	W4 = int32(*(*uint8)(unsafe.Add(a, uint64(hx))))
	W5 = W4 & 254
	*(*uint8)(unsafe.Add(a, uint64(hx))) = uint8(W5)
	NX = *(*int64)(unsafe.Add(a, uint64(dE+216)))
	m.StepsLeft = b - 1
	W6 = m.T0[NX].(func(*base.Module, int64, int32) int32)(m, c, 0)
	a = m.M
	b = m.StepsLeft
	jX = jW
as:
	m.G0 = b8 + 16
	s = jX
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
e3:
	Nj = m.G0
	aS = Nj - 16
	m.G0 = aS
	if guarded && uint64(aS) >= m.MaxMem || !guarded && uint64(aS)|(m.MemSize.Load()-uint64(aS+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aS)+8)) = 0
	*(*int64)(unsafe.Add(a, uint64(aS))) = 0
	o3 = 12
	if 281474976710644 < uint64(l3) {
		hp = o3
		goto mH
	}
	wv = 0
	m.StepsLeft = b - 1
	ww = Fn254(m, aS, l3, o3)
	a = m.M
	b = m.StepsLeft
	if ww == wv {
		wx = wv
		goto mI
	}
	hp = ww
mH:
	if hp != 0 {
		goto mJ
	}
mK:
	wx = hp
mI:
	if wx != 0 {
		goto mL
	}
	bo = *(*int64)(unsafe.Add(a, uint64(c+720)))
	GE = *(*int32)(unsafe.Add(a, uint64(aS)+4))
	switch GE - 4 {
	case 0:
		cj = 64
		goto v
	case 1:
		goto mM
	case 2:
		goto mN
	case 3:
		goto mO
	case 4:
		goto mP
	case 5:
		goto mQ
	default:
	}
au:
	GF = -95
	if guarded && uint64(bo+264) >= m.MaxMem || !guarded && uint64(bo+264)|(m.MemSize.Load()-uint64(bo+264+8)) >= 1<<48 {
		panic(oob{})
	}
	wA = *(*int64)(unsafe.Add(a, uint64(bo+264)))
	if wA == 0 {
		ea = GF
		goto I
	}
	if guarded && uint64(bo+208) >= m.MaxMem || !guarded && uint64(bo+208)|(m.MemSize.Load()-uint64(bo+208+8)) >= 1<<48 {
		panic(oob{})
	}
	Nl = *(*int64)(unsafe.Add(a, uint64(bo+208)))
	if Nl == 0 {
		ea = GF
		goto I
	}
	m.StepsLeft = b - 1
	WK = m.T0[wA].(func(*base.Module, int64, int32) int32)(m, c, GE)
	a = m.M
	b = m.StepsLeft
	gb = WK
mR:
	if gb < 0 {
		ea = gb
		goto I
	}
	if 67108863 < uint32(gb) {
		goto mS
	}
	if gb != 0 {
		cj = gb
		goto v
	}
	GG = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[32]) {
		panic(oob{})
	}
	WL = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if WL != 0 {
		cj = GG
		goto v
	}
	WM = 1
	*(*uint8)(unsafe.Add(a, _consts[33])) = uint8(WM)
	wB = 0
	m.StepsLeft = b - 1
	Fn322(m, 880206, 2411, wB, wB)
	a = m.M
	b = m.StepsLeft
	cj = GG
v:
	GH = *(*int32)(unsafe.Add(a, uint64(aS)+8))
	if GH == cj {
		goto mT
	}
	GI = 0
mU:
	if GH != 0 {
		goto mV
	}
	nG = cj
mW:
	*(*int32)(unsafe.Add(a, uint64(aS)+8)) = nG
	if nG == 0 {
		ct = 0
		goto w
	}
	m.StepsLeft = b - 1
	aT = Fn3267(m, base.I64_extend_i32_u(nG<<5), 265664)
	a = m.M
	b = m.StepsLeft
	if aT == 0 {
		goto mX
	}
	cT = *(*int64)(unsafe.Add(a, uint64(c+720)))
	GJ = *(*int32)(unsafe.Add(a, uint64(aS)+4))
	switch GJ - 4 {
	case 0:
		goto mY
	case 1:
		goto mZ
	case 2:
		goto m0
	case 3:
		goto m1
	case 4:
		goto m2
	case 5:
		goto m3
	default:
	}
av:
	if guarded && uint64(cT+208) >= m.MaxMem || !guarded && uint64(cT+208)|(m.MemSize.Load()-uint64(cT+208+8)) >= 1<<48 {
		panic(oob{})
	}
	Nn = *(*int64)(unsafe.Add(a, uint64(cT+208)))
	m.StepsLeft = b - 1
	m.T0[Nn].(func(*base.Module, int64, int32, int64))(m, c, GJ, aT)
	a = m.M
	b = m.StepsLeft
	ct = aT
w:
	nH = -14
	wE = 12
	if 281474976710644 < uint64(l3) {
		wF = wE
		goto m4
	}
	m.StepsLeft = b - 1
	No = Fn255(m, l3, aS, wE)
	a = m.M
	b = m.StepsLeft
	wF = No
m4:
	if wF != 0 {
		jV = nH
		goto aw
	}
	rT = *(*int32)(unsafe.Add(a, uint64(aS)+8))
	if rT != 0 {
		goto m5
	}
m6:
	jV = 0
aw:
	m.StepsLeft = b - 1
	Fn3244(m, ct)
	a = m.M
	b = m.StepsLeft
	ea = jV
I:
	m.G0 = aS + 16
	s = ea
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
e2:
	Na = m.G0
	a4 = Na - 16
	m.G0 = a4
	o0 = 0
	if guarded && uint64(a4) >= m.MaxMem || !guarded && uint64(a4)|(m.MemSize.Load()-uint64(a4+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a4)+8)) = o0
	*(*int64)(unsafe.Add(a, uint64(a4))) = o0
	GA = -95
	cS = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(cS+200) >= m.MaxMem || !guarded && uint64(cS+200)|(m.MemSize.Load()-uint64(cS+200+8)) >= 1<<48 {
		panic(oob{})
	}
	Nb = *(*int64)(unsafe.Add(a, uint64(cS+200)))
	if Nb == o0 {
		ga = GA
		goto P
	}
	if !guarded && uint64(cS+264)|(m.MemSize.Load()-uint64(cS+264+8)) >= 1<<48 {
		panic(oob{})
	}
	wk = *(*int64)(unsafe.Add(a, uint64(cS+264)))
	if wk == 0 {
		ga = GA
		goto P
	}
	GB = 0
	m.StepsLeft = b - 1
	jU = m.T0[wk].(func(*base.Module, int64, int32) int32)(m, c, GB)
	a = m.M
	b = m.StepsLeft
	if jU < GB {
		ga = jU
		goto P
	}
	if jU == 0 {
		goto m7
	}
m8:
	o1 = 16
	if 281474976710640 < uint64(l3) {
		hn = o1
		goto m9
	}
	wm = 0
	m.StepsLeft = b - 1
	wn = Fn254(m, a4, l3, o1)
	a = m.M
	b = m.StepsLeft
	if wn == wm {
		wo = wm
		goto na
	}
	hn = wn
m9:
	if hn != 0 {
		goto nb
	}
nc:
	wo = hn
na:
	if wo != 0 {
		goto nd
	}
	*(*int32)(unsafe.Add(a, uint64(a4)+12)) = jU
	m.StepsLeft = b - 1
	k5 = Fn3267(m, base.I64_extend_i32_u(jU)<<3, 1052096)
	a = m.M
	b = m.StepsLeft
	if k5 == 0 {
		goto ne
	}
	wp = c + 152
	wq = 32
	Nc = 0
	Nd = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(wp))), base.Ui64(wq)))
	if Nd&wq == Nc {
		goto nf
	}
ng:
	Ne = *(*int64)(unsafe.Add(a, uint64(cS+200)))
	m.StepsLeft = b - 1
	m.T0[Ne].(func(*base.Module, int64, int64, int64))(m, c, a4, k5)
	a = m.M
	b = m.StepsLeft
	Nf = 0
	Ng = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(wp))), base.Ui64(int64(-33))))
	if Ng&32 != Nf {
		goto nh
	}
ni:
	rS = -14
	wr = 16
	if 281474976710640 < uint64(l3) {
		ws = wr
		goto nj
	}
	m.StepsLeft = b - 1
	Nh = Fn255(m, l3, a4, wr)
	a = m.M
	b = m.StepsLeft
	ws = Nh
nj:
	if ws != 0 {
		nF = rS
		goto aZ
	}
	GC = *(*int32)(unsafe.Add(a, uint64(a4)+12))
	if 268435456 <= uint32(GC) {
		goto nk
	}
	wu = l3 + 16
	ho = base.I64_extend_i32_u(GC) << 3
	if 281474976710656 < uint64(ho) {
		o2 = ho
		goto b3
	}
	if uint64(281474976710656-ho) < uint64(wu) {
		o2 = ho
		goto b3
	}
	m.StepsLeft = b - 1
	Ni = Fn255(m, wu, k5, ho)
	a = m.M
	b = m.StepsLeft
	o2 = Ni
b3:
	if o2 == 0 {
		goto nl
	}
	GD = -14
nm:
	nF = GD
aZ:
	m.StepsLeft = b - 1
	Fn3244(m, k5)
	a = m.M
	b = m.StepsLeft
	ga = nF
P:
	m.G0 = a4 + 16
	s = ga
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
eZ:
	M7 = m.G0
	b7 = M7 - 16
	m.G0 = b7
	oY = 0
	if guarded && uint64(b7) >= m.MaxMem || !guarded && uint64(b7)|(m.MemSize.Load()-uint64(b7+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b7)+8)) = oY
	*(*int64)(unsafe.Add(a, uint64(b7))) = oY
	k3 = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(k3+192) >= m.MaxMem || !guarded && uint64(k3+192)|(m.MemSize.Load()-uint64(k3+192+8)) >= 1<<48 {
		panic(oob{})
	}
	M8 = *(*int64)(unsafe.Add(a, uint64(k3+192)))
	if M8 == oY {
		rR = -95
		goto b4
	}
	oZ = 16
	if 281474976710640 < uint64(l3) {
		hm = oZ
		goto nn
	}
	wh = 0
	m.StepsLeft = b - 1
	wi = Fn254(m, b7, l3, oZ)
	a = m.M
	b = m.StepsLeft
	if wi == wh {
		wj = wh
		goto no
	}
	hm = wi
nn:
	if hm != 0 {
		goto np
	}
nq:
	wj = hm
no:
	if wj != 0 {
		rR = -14
		goto b4
	}
	k4 = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(k4+192) >= m.MaxMem || !guarded && uint64(k4+192)|(m.MemSize.Load()-uint64(k4+192+8)) >= 1<<48 {
		panic(oob{})
	}
	M9 = *(*int64)(unsafe.Add(a, uint64(k4+192)))
	m.StepsLeft = b - 1
	WG = m.T0[M9].(func(*base.Module, int64, int64) int32)(m, c, b7)
	a = m.M
	b = m.StepsLeft
	rR = WG
b4:
	m.G0 = b7 + 16
	s = rR
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
eY:
	M3 = m.G0
	cs = M3 - 16
	m.G0 = cs
	M4 = *(*int64)(unsafe.Add(a, _consts[34]))
	if guarded && uint64(cs) >= m.MaxMem || !guarded && uint64(cs)|(m.MemSize.Load()-uint64(cs+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cs)+8)) = M4
	M5 = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint64(cs))) = M5
	k2 = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(k2+184) >= m.MaxMem || !guarded && uint64(k2+184)|(m.MemSize.Load()-uint64(k2+184+8)) >= 1<<48 {
		panic(oob{})
	}
	we = *(*int64)(unsafe.Add(a, uint64(k2+184)))
	if we == 0 {
		goto nr
	}
	m.StepsLeft = b - 1
	m.T0[we].(func(*base.Module, int64, int64))(m, c, cs)
	a = m.M
	b = m.StepsLeft
	wf = 16
	if 281474976710640 < uint64(l3) {
		wg = wf
		goto ns
	}
	m.StepsLeft = b - 1
	M6 = Fn255(m, l3, cs, wf)
	a = m.M
	b = m.StepsLeft
	wg = M6
ns:
	if wg == 0 {
		goto nt
	}
	Gy = -14
nu:
	Gz = Gy
nv:
	m.G0 = cs + 16
	s = Gz
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
eX:
	MY = m.G0
	F = MY - 112
	m.G0 = F
	rQ = 0
	if guarded && uint64(F) >= m.MaxMem || !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+108)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(F)+104)) = rQ
	bn = 0
	*(*int64)(unsafe.Add(a, uint64(F)+96)) = bn
	*(*int64)(unsafe.Add(a, uint64(F)+88)) = bn
	*(*int64)(unsafe.Add(a, uint64(F)+80)) = bn
	*(*int32)(unsafe.Add(a, uint64(F)+72)) = rQ
	*(*int64)(unsafe.Add(a, uint64(F)+64)) = bn
	*(*int64)(unsafe.Add(a, uint64(F)+56)) = bn
	*(*int64)(unsafe.Add(a, uint64(F)+48)) = bn
	*(*int64)(unsafe.Add(a, uint64(F)+40)) = bn
	*(*int32)(unsafe.Add(a, uint64(F)+32)) = rQ
	*(*int64)(unsafe.Add(a, uint64(F)+24)) = bn
	*(*int64)(unsafe.Add(a, uint64(F)+16)) = bn
	*(*int64)(unsafe.Add(a, uint64(F)+8)) = bn
	*(*int64)(unsafe.Add(a, uint64(F))) = bn
	cQ = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(cQ+168) >= m.MaxMem || !guarded && uint64(cQ+168)|(m.MemSize.Load()-uint64(cQ+168+8)) >= 1<<48 {
		panic(oob{})
	}
	MZ = *(*int64)(unsafe.Add(a, uint64(cQ+168)))
	if MZ == bn {
		dq = J
		goto x
	}
	if guarded && uint64(cQ+160) >= m.MaxMem || !guarded && uint64(cQ+160)|(m.MemSize.Load()-uint64(cQ+160+8)) >= 1<<48 {
		panic(oob{})
	}
	M0 = *(*int64)(unsafe.Add(a, uint64(cQ+160)))
	if M0 == 0 {
		dq = J
		goto x
	}
	v9 = F + 40
	oX = 36
	if 281474976710620 < uint64(l3) {
		hk = oX
		goto nw
	}
	wa = 0
	m.StepsLeft = b - 1
	wb = Fn254(m, v9, l3, oX)
	a = m.M
	b = m.StepsLeft
	if wb == wa {
		wc = wa
		goto nx
	}
	hk = wb
nw:
	if hk != 0 {
		goto ny
	}
nz:
	wc = hk
nx:
	if wc != 0 {
		dq = -14
		goto x
	}
	cR = 0
	*(*int64)(unsafe.Add(a, uint64(F)+28)) = cR
	*(*int64)(unsafe.Add(a, uint64(F)+20)) = cR
	*(*int64)(unsafe.Add(a, uint64(F)+12)) = cR
	*(*int64)(unsafe.Add(a, uint64(F)+4)) = cR
	hl = F + 80
	*(*int32)(unsafe.Add(a, uint64(hl)+24)) = 0
	*(*int64)(unsafe.Add(a, uint64(hl)+16)) = cR
	*(*int64)(unsafe.Add(a, uint64(hl)+8)) = cR
	*(*int64)(unsafe.Add(a, uint64(hl))) = cR
	*(*int32)(unsafe.Add(a, uint64(F))) = 16
	kY = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(kY+160) >= m.MaxMem || !guarded && uint64(kY+160)|(m.MemSize.Load()-uint64(kY+160+8)) >= 1<<48 {
		panic(oob{})
	}
	M1 = *(*int64)(unsafe.Add(a, uint64(kY+160)))
	m.StepsLeft = b - 1
	m.T0[M1].(func(*base.Module, int64, int64, int64, int64))(m, c, F, hl, cR)
	a = m.M
	b = m.StepsLeft
	wd = c + 1904
	kZ = *(*int64)(unsafe.Add(a, uint64(wd)))
	if guarded && uint64(kZ+4) >= m.MaxMem || !guarded && uint64(kZ+4)|(m.MemSize.Load()-uint64(kZ+4+1)) >= 1<<48 {
		panic(oob{})
	}
	Wv = int32(*(*uint8)(unsafe.Add(a, uint64(kZ+4))))
	*(*uint8)(unsafe.Add(a, uint64(F+84))) = uint8(Wv)
	k0 = *(*int64)(unsafe.Add(a, uint64(wd)))
	if guarded && uint64(k0) >= m.MaxMem || !guarded && uint64(k0)|(m.MemSize.Load()-uint64(k0+4)) >= 1<<48 {
		panic(oob{})
	}
	Ww = *(*int32)(unsafe.Add(a, uint64(k0)))
	*(*int32)(unsafe.Add(a, uint64(F+100))) = Ww
	nE = -22
	Wx = *(*int32)(unsafe.Add(a, uint64(F)+60))
	Wy = *(*int32)(unsafe.Add(a, uint64(F)+4))
	if uint32(Wy) < uint32(Wx) {
		dq = nE
		goto x
	}
	Wz = *(*int32)(unsafe.Add(a, uint64(F)+64))
	WA = *(*int32)(unsafe.Add(a, uint64(F)+8))
	if uint32(WA) < uint32(Wz) {
		dq = nE
		goto x
	}
	WB = *(*int32)(unsafe.Add(a, uint64(F)+68))
	WC = *(*int32)(unsafe.Add(a, uint64(F)+12))
	if uint32(WC) < uint32(WB) {
		dq = nE
		goto x
	}
	WD = *(*int32)(unsafe.Add(a, uint64(F)+72))
	WE = *(*int32)(unsafe.Add(a, uint64(F)+16))
	if uint32(WE) < uint32(WD) {
		dq = nE
		goto x
	}
	k1 = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(k1+168) >= m.MaxMem || !guarded && uint64(k1+168)|(m.MemSize.Load()-uint64(k1+168+8)) >= 1<<48 {
		panic(oob{})
	}
	M2 = *(*int64)(unsafe.Add(a, uint64(k1+168)))
	m.StepsLeft = b - 1
	WF = m.T0[M2].(func(*base.Module, int64, int64, int64, int64) int32)(m, c, F+40, F+80, 0)
	a = m.M
	b = m.StepsLeft
	dq = WF
x:
	m.G0 = F + 112
	s = dq
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
eW:
	v4 = m.G0
	aR = v4 + -64
	m.G0 = aR
	cP = 0
	if guarded && uint64(aR) >= m.MaxMem || !guarded && uint64(aR)|(m.MemSize.Load()-uint64(aR+64)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aR)+56)) = cP
	*(*int64)(unsafe.Add(a, uint64(aR)+48)) = cP
	*(*int64)(unsafe.Add(a, uint64(aR)+40)) = cP
	*(*int64)(unsafe.Add(a, uint64(aR)+32)) = cP
	*(*int32)(unsafe.Add(a, uint64(aR)+28)) = 16
	*(*int32)(unsafe.Add(a, uint64(aR)+24)) = 0
	*(*int64)(unsafe.Add(a, uint64(aR)+16)) = cP
	*(*int64)(unsafe.Add(a, uint64(aR)+8)) = cP
	*(*int64)(unsafe.Add(a, uint64(aR))) = cP
	kX = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(kX+160) >= m.MaxMem || !guarded && uint64(kX+160)|(m.MemSize.Load()-uint64(kX+160+8)) >= 1<<48 {
		panic(oob{})
	}
	v5 = *(*int64)(unsafe.Add(a, uint64(kX+160)))
	if v5 == cP {
		goto nA
	}
	v6 = v4 + -36
	m.StepsLeft = b - 1
	m.T0[v5].(func(*base.Module, int64, int64, int64, int64))(m, c, v6, aR, 0)
	a = m.M
	b = m.StepsLeft
	v7 = 36
	if 281474976710620 < uint64(l3) {
		v8 = v7
		goto nB
	}
	m.StepsLeft = b - 1
	MX = Fn255(m, l3, v6, v7)
	a = m.M
	b = m.StepsLeft
	v8 = MX
nB:
	if v8 == 0 {
		goto nC
	}
	Gw = -14
nD:
	Gx = Gw
nE:
	m.G0 = aR - -64
	s = Gx
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
eV:
	MU = m.G0
	I = MU - 128
	m.G0 = I
	kW = 0
	if guarded && uint64(I) >= m.MaxMem || !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+128)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(I)+120)) = kW
	*(*int64)(unsafe.Add(a, uint64(I)+112)) = kW
	*(*int64)(unsafe.Add(a, uint64(I)+104)) = kW
	base.MemoryFill64(m, I+12, int32(0), int64(92))
	cO = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(cO+152) >= m.MaxMem || !guarded && uint64(cO+152)|(m.MemSize.Load()-uint64(cO+152+8)) >= 1<<48 {
		panic(oob{})
	}
	MV = *(*int64)(unsafe.Add(a, uint64(cO+152)))
	if MV == kW {
		f9 = J
		goto Q
	}
	if guarded && uint64(cO+144) >= m.MaxMem || !guarded && uint64(cO+144)|(m.MemSize.Load()-uint64(cO+144+8)) >= 1<<48 {
		panic(oob{})
	}
	vZ = *(*int64)(unsafe.Add(a, uint64(cO+144)))
	if vZ == 0 {
		f9 = J
		goto Q
	}
	m.StepsLeft = b - 1
	Gu = m.T0[vZ].(func(*base.Module, int64, int64, int64, int64) int32)(m, c, I+12, I+104, 0)
	a = m.M
	b = m.StepsLeft
	if Gu != 0 {
		f9 = Gu
		goto Q
	}
	v0 = I + 12
	oW = 92
	if 281474976710564 < uint64(l3) {
		hj = oW
		goto nF
	}
	v1 = 0
	m.StepsLeft = b - 1
	v2 = Fn254(m, v0, l3, oW)
	a = m.M
	b = m.StepsLeft
	if v2 == v1 {
		v3 = v1
		goto nG
	}
	hj = v2
nF:
	if hj != 0 {
		goto nH
	}
nI:
	v3 = hj
nG:
	if v3 != 0 {
		f9 = -14
		goto Q
	}
	V7 = *(*int32)(unsafe.Add(a, uint64(I)+16))
	Gv = base.B2i32(V7 != 0)
	V8 = *(*int32)(unsafe.Add(a, uint64(I)+20))
	if V8 != 0 {
		goto nJ
	}
	rv = Gv
nK:
	V9 = *(*int32)(unsafe.Add(a, uint64(I)+24))
	if V9 != 0 {
		goto nL
	}
	rw = rv
nM:
	Wa = *(*int32)(unsafe.Add(a, uint64(I)+28))
	if Wa != 0 {
		goto nN
	}
	rx = rw
nO:
	Wb = *(*int32)(unsafe.Add(a, uint64(I)+32))
	if Wb != 0 {
		goto nP
	}
	ry = rx
nQ:
	Wc = *(*int32)(unsafe.Add(a, uint64(I)+36))
	if Wc != 0 {
		goto nR
	}
	rz = ry
nS:
	Wd = *(*int32)(unsafe.Add(a, uint64(I)+40))
	if Wd != 0 {
		goto nT
	}
	rA = rz
nU:
	We = *(*int32)(unsafe.Add(a, uint64(I)+44))
	if We != 0 {
		goto nV
	}
	rB = rA
nW:
	Wf = *(*int32)(unsafe.Add(a, uint64(I)+48))
	if Wf != 0 {
		goto nX
	}
	rC = rB
nY:
	Wg = *(*int32)(unsafe.Add(a, uint64(I)+52))
	if Wg != 0 {
		goto nZ
	}
	rD = rC
n0:
	Wh = *(*int32)(unsafe.Add(a, uint64(I)+56))
	if Wh != 0 {
		goto n1
	}
	rE = rD
n2:
	Wi = *(*int32)(unsafe.Add(a, uint64(I)+60))
	if Wi != 0 {
		goto n3
	}
	rF = rE
n4:
	Wj = *(*int32)(unsafe.Add(a, uint64(I)+64))
	if Wj != 0 {
		goto n5
	}
	rG = rF
n6:
	Wk = *(*int32)(unsafe.Add(a, uint64(I)+68))
	if Wk != 0 {
		goto n7
	}
	rH = rG
n8:
	Wl = *(*int32)(unsafe.Add(a, uint64(I)+72))
	if Wl != 0 {
		goto n9
	}
	rI = rH
oa:
	Wm = *(*int32)(unsafe.Add(a, uint64(I)+76))
	if Wm != 0 {
		goto ob
	}
	rJ = rI
oc:
	Wn = *(*int32)(unsafe.Add(a, uint64(I)+80))
	if Wn != 0 {
		goto od
	}
	rK = rJ
oe:
	Wo = *(*int32)(unsafe.Add(a, uint64(I)+84))
	if Wo != 0 {
		goto of
	}
	rL = rK
og:
	Wp = *(*int32)(unsafe.Add(a, uint64(I)+88))
	if Wp != 0 {
		goto oh
	}
	rM = rL
oi:
	Wq = *(*int32)(unsafe.Add(a, uint64(I)+92))
	if Wq != 0 {
		goto oj
	}
	rN = rM
ok:
	Wr = *(*int32)(unsafe.Add(a, uint64(I)+96))
	if Wr != 0 {
		goto ol
	}
	rO = rN
om:
	Ws = *(*int32)(unsafe.Add(a, uint64(I)+100))
	if Ws != 0 {
		goto on
	}
	rP = rO
oo:
	dD = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(dD+16) >= m.MaxMem || !guarded && uint64(dD+16)|(m.MemSize.Load()-uint64(dD+16+4)) >= 1<<48 {
		panic(oob{})
	}
	Wt = *(*int32)(unsafe.Add(a, uint64(dD+16)))
	if rP&Wt != rP {
		f9 = -95
		goto Q
	}
	if !guarded && uint64(dD+152)|(m.MemSize.Load()-uint64(dD+152+8)) >= 1<<48 {
		panic(oob{})
	}
	MW = *(*int64)(unsafe.Add(a, uint64(dD+152)))
	m.StepsLeft = b - 1
	Wu = m.T0[MW].(func(*base.Module, int64, int64, int64, int64) int32)(m, c, I+12, I+104, 0)
	a = m.M
	b = m.StepsLeft
	f9 = Wu
Q:
	m.G0 = I + 128
	s = f9
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
eU:
	MS = m.G0
	a3 = MS - 128
	m.G0 = a3
	base.MemoryFill64(m, a3+40, int32(0), int64(88))
	if guarded && uint64(a3) >= m.MaxMem || !guarded && uint64(a3)|(m.MemSize.Load()-uint64(a3+40)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(a3)+36)) = 14
	kU = 0
	*(*int64)(unsafe.Add(a, uint64(a3)+24)) = kU
	*(*int64)(unsafe.Add(a, uint64(a3)+16)) = kU
	*(*int64)(unsafe.Add(a, uint64(a3)+8)) = kU
	kV = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(kV+144) >= m.MaxMem || !guarded && uint64(kV+144)|(m.MemSize.Load()-uint64(kV+144+8)) >= 1<<48 {
		panic(oob{})
	}
	vW = *(*int64)(unsafe.Add(a, uint64(kV+144)))
	if vW == kU {
		ru = J
		goto b5
	}
	m.StepsLeft = b - 1
	Gs = m.T0[vW].(func(*base.Module, int64, int64, int64, int64) int32)(m, c, a3+36, a3+8, 0)
	a = m.M
	b = m.StepsLeft
	if Gs != 0 {
		ru = Gs
		goto b5
	}
	vX = 92
	if 281474976710564 < uint64(l3) {
		vY = vX
		goto op
	}
	m.StepsLeft = b - 1
	MT = Fn255(m, l3, a3+36, vX)
	a = m.M
	b = m.StepsLeft
	vY = MT
op:
	if vY == 0 {
		goto oq
	}
	Gt = -14
or:
	ru = Gt
b5:
	m.G0 = a3 + 128
	s = ru
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
eT:
	MN = m.G0
	az = MN - 16
	m.G0 = az
	oU = 0
	if guarded && uint64(az) >= m.MaxMem || !guarded && uint64(az)|(m.MemSize.Load()-uint64(az+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(az)+8)) = oU
	*(*int64)(unsafe.Add(a, uint64(az))) = oU
	rq = -95
	b6 = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(b6+136) >= m.MaxMem || !guarded && uint64(b6+136)|(m.MemSize.Load()-uint64(b6+136+8)) >= 1<<48 {
		panic(oob{})
	}
	MO = *(*int64)(unsafe.Add(a, uint64(b6+136)))
	if MO == oU {
		dp = rq
		goto y
	}
	if guarded && uint64(b6+120) >= m.MaxMem || !guarded && uint64(b6+120)|(m.MemSize.Load()-uint64(b6+120+8)) >= 1<<48 {
		panic(oob{})
	}
	vP = *(*int64)(unsafe.Add(a, uint64(b6+120)))
	if vP == 0 {
		dp = rq
		goto y
	}
	m.StepsLeft = b - 1
	V3 = m.T0[vP].(func(*base.Module, int64) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	if V3 == 0 {
		dp = rq
		goto y
	}
	oV = 16
	if 281474976710640 < uint64(l3) {
		hh = oV
		goto os
	}
	vQ = 0
	m.StepsLeft = b - 1
	vR = Fn254(m, az, l3, oV)
	a = m.M
	b = m.StepsLeft
	if vR == vQ {
		vS = vQ
		goto ot
	}
	hh = vR
os:
	if hh != 0 {
		goto ou
	}
ov:
	vS = hh
ot:
	if vS != 0 {
		goto ow
	}
	Gl = -22
	Gm = *(*int32)(unsafe.Add(a, uint64(az)+8))
	V4 = *(*int32)(unsafe.Add(a, uint64(az)+12))
	Gn = Gm + V4
	if uint32(Gn) <= uint32(Gm) {
		dp = Gl
		goto y
	}
	MP = *(*int64)(unsafe.Add(a, uint64(b6+120)))
	m.StepsLeft = b - 1
	V5 = m.T0[MP].(func(*base.Module, int64) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	if uint32(V5) < uint32(Gn) {
		dp = Gl
		goto y
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[36]) {
		panic(oob{})
	}
	MQ = *(*int64)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	hi = Fn3269(m, MQ, 1052096, 4096)
	a = m.M
	b = m.StepsLeft
	if hi == 0 {
		goto ox
	}
	Go = *(*int32)(unsafe.Add(a, uint64(az)+12))
	if Go != 0 {
		goto oy
	}
oz:
	rt = 0
b6:
	m.StepsLeft = b - 1
	Fn3244(m, hi)
	a = m.M
	b = m.StepsLeft
	dp = rt
y:
	m.G0 = az + 16
	s = dp
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
eS:
	b5 = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(b5+128) >= m.MaxMem || !guarded && uint64(b5+128)|(m.MemSize.Load()-uint64(b5+128+8)) >= 1<<48 {
		panic(oob{})
	}
	MK = *(*int64)(unsafe.Add(a, uint64(b5+128)))
	if MK == 0 {
		nC = J
		goto a0
	}
	if guarded && uint64(b5+120) >= m.MaxMem || !guarded && uint64(b5+120)|(m.MemSize.Load()-uint64(b5+120+8)) >= 1<<48 {
		panic(oob{})
	}
	vO = *(*int64)(unsafe.Add(a, uint64(b5+120)))
	if vO == 0 {
		nC = J
		goto a0
	}
	m.StepsLeft = b - 1
	V0 = m.T0[vO].(func(*base.Module, int64) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	if V0 == 0 {
		nC = J
		goto a0
	}
	ML = *(*int64)(unsafe.Add(a, uint64(b5+128)))
	MM = *(*int64)(unsafe.Add(a, uint64(b5+120)))
	m.StepsLeft = b - 1
	V1 = m.T0[MM].(func(*base.Module, int64) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	V2 = Fn12663(m, c, l3, ML, V1)
	a = m.M
	b = m.StepsLeft
	nC = V2
a0:
	s = nC
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
eR:
	MH = m.G0
	cN = MH - 16
	m.G0 = cN
	if guarded && uint64(cN) >= m.MaxMem || !guarded && uint64(cN)|(m.MemSize.Load()-uint64(cN+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cN)+8)) = 10
	kS = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(kS+96) >= m.MaxMem || !guarded && uint64(kS+96)|(m.MemSize.Load()-uint64(kS+96+8)) >= 1<<48 {
		panic(oob{})
	}
	vM = *(*int64)(unsafe.Add(a, uint64(kS+96)))
	if vM == 0 {
		jT = -95
		goto b7
	}
	MI = *(*int64)(unsafe.Add(a, uint64(c+152)))
	if MI&1 == 0 {
		jT = 0
		goto b7
	}
	m.StepsLeft = b - 1
	VZ = m.T0[vM].(func(*base.Module, int64) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	jT = base.B2i32(VZ != 0)
b7:
	if 0 <= jT {
		goto oA
	}
	Gk = jT
oB:
	m.G0 = cN + 16
	s = Gk
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
eQ:
	kR = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(kR+88) >= m.MaxMem || !guarded && uint64(kR+88)|(m.MemSize.Load()-uint64(kR+88+8)) >= 1<<48 {
		panic(oob{})
	}
	vL = *(*int64)(unsafe.Add(a, uint64(kR+88)))
	if vL == 0 {
		s = J
		k = c
		p = l3
		j = d
		q = e
		v = l
		r = f
		u = g
		o = i
		t = h
		goto a
	}
	m.StepsLeft = b - 1
	VY = m.T0[vL].(func(*base.Module, int64) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	s = VY
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
fw:
	MD = m.G0
	P = MD - 96
	m.G0 = P
	eQ = 0
	if guarded && uint64(P) >= m.MaxMem || !guarded && uint64(P)|(m.MemSize.Load()-uint64(P+40)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(P)+32)) = eQ
	*(*int64)(unsafe.Add(a, uint64(P)+24)) = eQ
	*(*int64)(unsafe.Add(a, uint64(P)+16)) = eQ
	*(*int64)(unsafe.Add(a, uint64(P)+8)) = eQ
	*(*int64)(unsafe.Add(a, uint64(P))) = eQ
	kP = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(kP+464) >= m.MaxMem || !guarded && uint64(kP+464)|(m.MemSize.Load()-uint64(kP+464+8)) >= 1<<48 {
		panic(oob{})
	}
	ME = *(*int64)(unsafe.Add(a, uint64(kP+464)))
	if ME == eQ {
		rp = -95
		goto b8
	}
	oS = 40
	if 281474976710616 < uint64(l3) {
		hg = oS
		goto oC
	}
	vI = 0
	m.StepsLeft = b - 1
	vJ = Fn254(m, P, l3, oS)
	a = m.M
	b = m.StepsLeft
	if vJ == vI {
		vK = vI
		goto oD
	}
	hg = vJ
oC:
	if hg != 0 {
		goto oE
	}
oF:
	vK = hg
oD:
	if vK != 0 {
		rp = -14
		goto b8
	}
	eR = 0
	if !guarded && uint64(P)|(m.MemSize.Load()-uint64(P+96)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(P)+88)) = eR
	*(*int64)(unsafe.Add(a, uint64(P)+80)) = eR
	*(*int64)(unsafe.Add(a, uint64(P)+72)) = eR
	*(*int64)(unsafe.Add(a, uint64(P)+64)) = eR
	*(*int64)(unsafe.Add(a, uint64(P)+48)) = eR
	*(*int64)(unsafe.Add(a, uint64(P)+40)) = eR
	MF = int64(*(*uint32)(unsafe.Add(a, uint64(P)+8)))
	*(*int64)(unsafe.Add(a, uint64(P)+56)) = MF
	VU = *(*int32)(unsafe.Add(a, uint64(P)+20))
	Gi = 0
	*(*uint8)(unsafe.Add(a, uint64(P)+94)) = uint8(base.B2i32(VU != Gi))
	VV = *(*int32)(unsafe.Add(a, uint64(P)+24))
	*(*uint8)(unsafe.Add(a, uint64(P)+92)) = uint8(base.B2i32(VV != Gi))
	VW = *(*int32)(unsafe.Add(a, uint64(P)+28))
	*(*int32)(unsafe.Add(a, uint64(P)+88)) = VW
	kQ = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(kQ+464) >= m.MaxMem || !guarded && uint64(kQ+464)|(m.MemSize.Load()-uint64(kQ+464+8)) >= 1<<48 {
		panic(oob{})
	}
	MG = *(*int64)(unsafe.Add(a, uint64(kQ+464)))
	m.StepsLeft = b - 1
	VX = m.T0[MG].(func(*base.Module, int64, int64) int32)(m, c, P+40)
	a = m.M
	b = m.StepsLeft
	rp = VX
b8:
	m.G0 = P + 96
	s = rp
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
fv:
	Ms = m.G0
	E = Ms - 96
	m.G0 = E
	kM = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(kM+456) >= m.MaxMem || !guarded && uint64(kM+456)|(m.MemSize.Load()-uint64(kM+456+8)) >= 1<<48 {
		panic(oob{})
	}
	vr = *(*int64)(unsafe.Add(a, uint64(kM+456)))
	if vr == 0 {
		ro = J
		goto b9
	}
	dC = 0
	if guarded && uint64(E) >= m.MaxMem || !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+96)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(E)+88)) = dC
	*(*int64)(unsafe.Add(a, uint64(E)+80)) = dC
	*(*int64)(unsafe.Add(a, uint64(E)+72)) = dC
	*(*int64)(unsafe.Add(a, uint64(E)+64)) = dC
	*(*int64)(unsafe.Add(a, uint64(E)+56)) = dC
	*(*int64)(unsafe.Add(a, uint64(E)+48)) = dC
	*(*int64)(unsafe.Add(a, uint64(E)+40)) = dC
	m.StepsLeft = b - 1
	Ge = m.T0[vr].(func(*base.Module, int64, int64) int32)(m, c, E+40)
	a = m.M
	b = m.StepsLeft
	if Ge != 0 {
		ro = Ge
		goto b9
	}
	hf = 0
	*(*int64)(unsafe.Add(a, uint64(E)+16)) = hf
	*(*int64)(unsafe.Add(a, uint64(E)+24)) = hf
	*(*int64)(unsafe.Add(a, uint64(E))) = hf
	*(*int64)(unsafe.Add(a, uint64(E)+32)) = hf
	*(*int64)(unsafe.Add(a, uint64(E)+8)) = hf
	VM = int32(*(*uint8)(unsafe.Add(a, uint64(E)+93)))
	*(*int32)(unsafe.Add(a, uint64(E)+16)) = VM
	VN = int32(*(*uint8)(unsafe.Add(a, uint64(E)+94)))
	*(*int32)(unsafe.Add(a, uint64(E)+20)) = VN
	VO = int32(*(*uint8)(unsafe.Add(a, uint64(E)+92)))
	*(*int32)(unsafe.Add(a, uint64(E)+24)) = VO
	VP = *(*int32)(unsafe.Add(a, uint64(E)+88))
	*(*int32)(unsafe.Add(a, uint64(E)+28)) = VP
	Mt = *(*int64)(unsafe.Add(a, uint64(E)+40))
	*(*uint32)(unsafe.Add(a, uint64(E)+4)) = uint32(Mt)
	kN = 125
	Mu = *(*int64)(unsafe.Add(a, uint64(E+40)))
	vs = Mu & -4294967296
	if vs == 0 {
		goto oG
	}
	kO = vs
	vv = 0
oH:
	Gf = base.I32_wrap_i64(kO)
	if Gf != 0 {
		goto oI
	}
	eJ = int64(uint64(kO) >> 32)
oJ:
	VQ = base.B2i32(eJ&65535 == 0)
	if eJ&65535 == 0 {
		goto oK
	}
	eK = eJ
oL:
	VR = base.B2i32(eK&255 == 0)
	if eK&255 == 0 {
		goto oM
	}
	eL = eK
oN:
	VS = base.B2i32(eL&15 == 0)
	if eL&15 == 0 {
		goto oO
	}
	eM = eL
oP:
	VT = base.B2i32(eM&3 == 0)
	if eM&3 == 0 {
		goto oQ
	}
	vw = eM
oR:
	if Gf != 0 {
		goto oS
	}
	rk = 32
oT:
	if eJ&65535 == 0 {
		goto oU
	}
	rl = rk
oV:
	if eK&255 == 0 {
		goto oW
	}
	rm = rl
oX:
	if eL&15 == 0 {
		goto oY
	}
	rn = rm
oZ:
	if eM&3 == 0 {
		goto o0
	}
	Gg = rn
o1:
	vx = vv + base.I64_extend_i32_u((base.I32_wrap_i64(vw)^-1)&1+Gg)
	if uint64(vx) < uint64(kN) {
		goto o2
	}
	vy = kN
o3:
	vz = vy
o4:
	Mv = *(*int64)(unsafe.Add(a, uint64(E)+56))
	*(*uint32)(unsafe.Add(a, uint64(E)+8)) = uint32(Mv)
	Mw = *(*int64)(unsafe.Add(a, uint64(E+56)))
	if Mw&-4294967296 == 0 {
		goto o5
	}
ca:
	My = *(*int64)(unsafe.Add(a, uint64(E)+72))
	*(*uint32)(unsafe.Add(a, uint64(E)+12)) = uint32(My)
	Mz = *(*int64)(unsafe.Add(a, uint64(E+72)))
	if Mz&-4294967296 == 0 {
		goto o6
	}
cb:
	if vz != 125 {
		goto o7
	}
o8:
	vG = 40
	if 281474976710616 < uint64(l3) {
		vH = vG
		goto o9
	}
	m.StepsLeft = b - 1
	MC = Fn255(m, l3, E, vG)
	a = m.M
	b = m.StepsLeft
	vH = MC
o9:
	if vH == 0 {
		goto pa
	}
	Gh = -14
pb:
	ro = Gh
b9:
	m.G0 = E + 96
	s = ro
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
eP:
	kK = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(kK+80) >= m.MaxMem || !guarded && uint64(kK+80)|(m.MemSize.Load()-uint64(kK+80+8)) >= 1<<48 {
		panic(oob{})
	}
	vm = *(*int64)(unsafe.Add(a, uint64(kK+80)))
	Mr = m.G0
	cM = Mr - 16
	m.G0 = cM
	if vm == 0 {
		rj = -95
		goto cc
	}
	if guarded && uint64(cM) >= m.MaxMem || !guarded && uint64(cM)|(m.MemSize.Load()-uint64(cM+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cM)+8)) = 0
	kL = 8
	vn = cM + kL
	if 281474976710648 < uint64(l3) {
		he = kL
		goto pc
	}
	vo = 0
	m.StepsLeft = b - 1
	vp = Fn254(m, vn, l3, kL)
	a = m.M
	b = m.StepsLeft
	if vp == vo {
		vq = vo
		goto pd
	}
	he = vp
pc:
	if he != 0 {
		goto pe
	}
pf:
	vq = he
pd:
	if vq != 0 {
		rj = -14
		goto cc
	}
	VL = *(*int32)(unsafe.Add(a, uint64(cM)+12))
	m.StepsLeft = b - 1
	m.T0[vm].(func(*base.Module, int64, int32))(m, c, VL)
	a = m.M
	b = m.StepsLeft
	rj = 0
cc:
	m.G0 = cM + 16
	s = rj
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
eO:
	kJ = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(kJ+72) >= m.MaxMem || !guarded && uint64(kJ+72)|(m.MemSize.Load()-uint64(kJ+72+8)) >= 1<<48 {
		panic(oob{})
	}
	vj = *(*int64)(unsafe.Add(a, uint64(kJ+72)))
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+148)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d)+144)) = 7
	if vj == 0 {
		s = J
		k = c
		p = l3
		j = d
		q = e
		v = l
		r = f
		u = g
		o = i
		t = h
		goto a
	}
	m.StepsLeft = b - 1
	VK = m.T0[vj].(func(*base.Module, int64) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+152)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d)+148)) = VK
	vk = 8
	if 281474976710648 < uint64(l3) {
		vl = vk
		goto pg
	}
	m.StepsLeft = b - 1
	Mq = Fn255(m, l3, d+144, vk)
	a = m.M
	b = m.StepsLeft
	vl = Mq
pg:
	if vl == 0 {
		goto ph
	}
	Gd = -14
pi:
	s = Gd
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
eN:
	Mm = m.G0
	aa = Mm - 48
	m.G0 = aa
	if guarded && uint64(aa) >= m.MaxMem || !guarded && uint64(aa)|(m.MemSize.Load()-uint64(aa+44)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aa)+40)) = 0
	oO = 0
	*(*int64)(unsafe.Add(a, uint64(aa)+32)) = oO
	*(*int64)(unsafe.Add(a, uint64(aa)+24)) = oO
	cL = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(cL+56) >= m.MaxMem || !guarded && uint64(cL+56)|(m.MemSize.Load()-uint64(cL+56+8)) >= 1<<48 {
		panic(oob{})
	}
	vb = *(*int64)(unsafe.Add(a, uint64(cL+56)))
	if vb == oO {
		d9 = J
		goto J
	}
	if guarded && uint64(cL - -64) >= m.MaxMem || !guarded && uint64(cL - -64)|(m.MemSize.Load()-uint64(cL - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	Mn = *(*int64)(unsafe.Add(a, uint64(cL - -64)))
	if Mn == 0 {
		d9 = J
		goto J
	}
	vc = 0
	*(*int64)(unsafe.Add(a, uint64(aa)+16)) = vc
	*(*int64)(unsafe.Add(a, uint64(aa)+8)) = vc
	*(*int32)(unsafe.Add(a, uint64(aa)+4)) = 5
	m.StepsLeft = b - 1
	m.T0[vb].(func(*base.Module, int64, int64))(m, c, aa+4)
	a = m.M
	b = m.StepsLeft
	vd = aa + 24
	oP = 20
	if 281474976710636 < uint64(l3) {
		ha = oP
		goto pj
	}
	ve = 0
	m.StepsLeft = b - 1
	vf = Fn254(m, vd, l3, oP)
	a = m.M
	b = m.StepsLeft
	if vf == ve {
		vg = ve
		goto pk
	}
	ha = vf
pj:
	if ha != 0 {
		goto pl
	}
pm:
	vg = ha
pk:
	if vg != 0 {
		goto pn
	}
	F7 = *(*int32)(unsafe.Add(a, uint64(aa)+32))
	VD = *(*int32)(unsafe.Add(a, uint64(aa)+8))
	if F7&(VD^-1) != 0 {
		goto po
	}
	VE = *(*int32)(unsafe.Add(a, uint64(aa)+12))
	if F7 != VE {
		goto cd
	}
	if guarded {
		if uint64(aa+36) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(aa+16) >= m.MaxMem {
			panic(oob{})
		}
	}
	hb = aa + 36
	hc = aa + 16
	vh = 6
pp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(hb)|(m.MemSize.Load()-uint64(hb+1)) >= 1<<48 {
		panic(oob{})
	}
	VF = int32(*(*uint8)(unsafe.Add(a, uint64(hb))))
	if !guarded && uint64(hc)|(m.MemSize.Load()-uint64(hc+1)) >= 1<<48 {
		panic(oob{})
	}
	VG = int32(*(*uint8)(unsafe.Add(a, uint64(hc))))
	F8 = VF - VG
	if F8 != 0 {
		F9 = F8
		goto pq
	}
	oQ = 1
	vi = vh - oQ
	if vi != 0 {
		hb = hb + oQ
		hc = hc + oQ
		vh = vi
		goto pp
	}
	F9 = 0
pq:
	if F9 != 0 {
		goto cd
	}
	d9 = 0
J:
	m.G0 = aa + 48
	s = d9
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
eM:
	Mk = m.G0
	cr = Mk - 32
	m.G0 = cr
	kH = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(kH+56) >= m.MaxMem || !guarded && uint64(kH+56)|(m.MemSize.Load()-uint64(kH+56+8)) >= 1<<48 {
		panic(oob{})
	}
	u6 = *(*int64)(unsafe.Add(a, uint64(kH+56)))
	if u6 == 0 {
		goto pr
	}
	u7 = 0
	if guarded && uint64(cr) >= m.MaxMem || !guarded && uint64(cr)|(m.MemSize.Load()-uint64(cr+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cr)+24)) = u7
	*(*int64)(unsafe.Add(a, uint64(cr)+16)) = u7
	*(*int32)(unsafe.Add(a, uint64(cr)+12)) = 5
	u8 = cr + 12
	m.StepsLeft = b - 1
	m.T0[u6].(func(*base.Module, int64, int64))(m, c, u8)
	a = m.M
	b = m.StepsLeft
	u9 = 20
	if 281474976710636 < uint64(l3) {
		va = u9
		goto ps
	}
	m.StepsLeft = b - 1
	Ml = Fn255(m, l3, u8, u9)
	a = m.M
	b = m.StepsLeft
	va = Ml
ps:
	if va == 0 {
		goto pt
	}
	F5 = -14
pu:
	F6 = F5
pv:
	m.G0 = cr + 32
	s = F6
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
eL:
	Md = m.G0
	aW = Md - 16
	m.G0 = aW
	if guarded && uint64(aW) >= m.MaxMem || !guarded && uint64(aW)|(m.MemSize.Load()-uint64(aW+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aW)+8)) = 0
	uZ = 0
	*(*int64)(unsafe.Add(a, uint64(aW))) = uZ
	b4 = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(b4+48) >= m.MaxMem || !guarded && uint64(b4+48)|(m.MemSize.Load()-uint64(b4+48+8)) >= 1<<48 {
		panic(oob{})
	}
	Me = *(*int64)(unsafe.Add(a, uint64(b4+48)))
	if Me == uZ {
		f8 = J
		goto R
	}
	if guarded && uint64(b4+40) >= m.MaxMem || !guarded && uint64(b4+40)|(m.MemSize.Load()-uint64(b4+40+8)) >= 1<<48 {
		panic(oob{})
	}
	Mf = *(*int64)(unsafe.Add(a, uint64(b4+40)))
	if Mf == 0 {
		f8 = J
		goto R
	}
	oM = 12
	if 281474976710644 < uint64(l3) {
		g8 = oM
		goto pw
	}
	u0 = 0
	m.StepsLeft = b - 1
	u1 = Fn254(m, aW, l3, oM)
	a = m.M
	b = m.StepsLeft
	if u1 == u0 {
		u2 = u0
		goto px
	}
	g8 = u1
pw:
	if g8 != 0 {
		goto py
	}
pz:
	u2 = g8
px:
	if u2 != 0 {
		goto pA
	}
	Mg = *(*int64)(unsafe.Add(a, uint64(b4+40)))
	m.StepsLeft = b - 1
	d8 = m.T0[Mg].(func(*base.Module, int64) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	if d8 <= 0 {
		goto pB
	}
	VC = *(*int32)(unsafe.Add(a, uint64(aW)+8))
	if uint32(d8) < uint32(VC) {
		goto pC
	}
pD:
	m.StepsLeft = b - 1
	kG = Fn3267(m, base.I64_extend_i32_u(d8), 265664)
	a = m.M
	b = m.StepsLeft
	if kG == 0 {
		goto pE
	}
	F1 = *(*int32)(unsafe.Add(a, uint64(aW)+8))
	Mh = *(*int64)(unsafe.Add(a, uint64(b4+48)))
	m.StepsLeft = b - 1
	m.T0[Mh].(func(*base.Module, int64, int64, int64))(m, c, aW, kG)
	a = m.M
	b = m.StepsLeft
	u3 = 12
	if 281474976710644 < uint64(l3) {
		u4 = u3
		goto pF
	}
	m.StepsLeft = b - 1
	Mi = Fn255(m, l3, aW, u3)
	a = m.M
	b = m.StepsLeft
	u4 = Mi
pF:
	if u4 == 0 {
		goto pG
	}
	F4 = -14
pH:
	m.StepsLeft = b - 1
	Fn3244(m, kG)
	a = m.M
	b = m.StepsLeft
	f8 = F4
R:
	m.G0 = aW + 16
	s = f8
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
eK:
	Q = *(*int64)(unsafe.Add(a, uint64(c+1344)))
	bV = *(*int64)(unsafe.Add(a, uint64(c+720)))
	gT = e + 8
	if guarded && uint64(gT) >= m.MaxMem || !guarded && uint64(gT)|(m.MemSize.Load()-uint64(gT+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(gT))) = 3
	ab = e + 44
	cK = 2268994
	uo = 32
	oi = 0
	if (ab|cK)&7 != oi {
		ur = uo
		eC = oi
		goto pI
	}
	if guarded {
		if uint64(_consts[38]) >= m.MaxMem {
			panic(oob{})
		}
	}
	oj = uo
	at = oi
pJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(cK+at)|(m.MemSize.Load()-uint64(cK+at+8)) >= 1<<48 {
		panic(oob{})
	}
	gU = *(*int64)(unsafe.Add(a, uint64(cK+at)))
	ok = (gU ^ -1) & (gU - 72340172838076673) & -9187201950435737472
	if ok != 0 {
		goto pK
	}
	if oj == 8 {
		goto pL
	}
	if guarded && uint64(ab+at) >= m.MaxMem || !guarded && uint64(ab+at)|(m.MemSize.Load()-uint64(ab+at+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ab+at))) = gU
	up = 8
	uq = at + up
	ol = oj - up
	if 7 < uint64(ol) {
		oj = ol
		at = uq
		goto pJ
	}
	ur = ol
	eC = uq
pI:
	gV = ur - 1
	om = gV
	bW = eC
pM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if om == 0 {
		goto pN
	}
	if guarded && uint64(cK+bW) >= m.MaxMem || !guarded && uint64(cK+bW)|(m.MemSize.Load()-uint64(cK+bW+1)) >= 1<<48 {
		panic(oob{})
	}
	FP = int32(*(*uint8)(unsafe.Add(a, uint64(cK+bW))))
	if guarded && uint64(ab+bW) >= m.MaxMem || !guarded && uint64(ab+bW)|(m.MemSize.Load()-uint64(ab+bW+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ab+bW))) = uint8(FP)
	us = 1
	if FP != 0 {
		om = om - us
		bW = bW + us
		goto pM
	}
a1:
	if guarded && uint64(bV+32) >= m.MaxMem || !guarded && uint64(bV+32)|(m.MemSize.Load()-uint64(bV+32+8)) >= 1<<48 {
		panic(oob{})
	}
	ut = *(*int64)(unsafe.Add(a, uint64(bV+32)))
	if ut != 0 {
		goto pO
	}
	if Q == 0 {
		goto ce
	}
	if guarded && uint64(Q+104) >= m.MaxMem || !guarded && uint64(Q+104)|(m.MemSize.Load()-uint64(Q+104+8)) >= 1<<48 {
		panic(oob{})
	}
	L9 = *(*int64)(unsafe.Add(a, uint64(Q+104)))
	if L9 == 0 {
		goto ce
	}
	ac = e + 108
	if guarded && uint64(Q+80) >= m.MaxMem || !guarded && uint64(Q+80)|(m.MemSize.Load()-uint64(Q+80+8)) >= 1<<48 {
		panic(oob{})
	}
	uF = *(*int64)(unsafe.Add(a, uint64(Q+80)))
	if uF == 0 {
		goto pP
	}
	b0 = uF
pQ:
	uG = 32
	ox = 0
	if (ac|b0)&7 != ox {
		uJ = uG
		eF = ox
		goto pR
	}
	if guarded {
		if uint64(b0) >= m.MaxMem {
			panic(oob{})
		}
	}
	oy = uG
	aw = ox
pS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(b0+aw)|(m.MemSize.Load()-uint64(b0+aw+8)) >= 1<<48 {
		panic(oob{})
	}
	g1 = *(*int64)(unsafe.Add(a, uint64(b0+aw)))
	oz = (g1 ^ -1) & (g1 - 72340172838076673) & -9187201950435737472
	if oz != 0 {
		goto pT
	}
	if oy == 8 {
		goto pU
	}
	if guarded && uint64(ac+aw) >= m.MaxMem || !guarded && uint64(ac+aw)|(m.MemSize.Load()-uint64(ac+aw+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ac+aw))) = g1
	uH = 8
	uI = aw + uH
	oA = oy - uH
	if 7 < uint64(oA) {
		oy = oA
		aw = uI
		goto pS
	}
	uJ = oA
	eF = uI
pR:
	g2 = uJ - 1
	oB = g2
	b1 = eF
pV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if oB == 0 {
		goto pW
	}
	if guarded && uint64(b0+b1) >= m.MaxMem || !guarded && uint64(b0+b1)|(m.MemSize.Load()-uint64(b0+b1+1)) >= 1<<48 {
		panic(oob{})
	}
	FS = int32(*(*uint8)(unsafe.Add(a, uint64(b0+b1))))
	if guarded && uint64(ac+b1) >= m.MaxMem || !guarded && uint64(ac+b1)|(m.MemSize.Load()-uint64(ac+b1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ac+b1))) = uint8(FS)
	uK = 1
	if FS != 0 {
		oB = oB - uK
		b1 = b1 + uK
		goto pV
	}
a2:
	ad = e + 12
	kF = *(*int64)(unsafe.Add(a, uint64(Q+104)))
	if guarded && uint64(kF) >= m.MaxMem || !guarded && uint64(kF)|(m.MemSize.Load()-uint64(kF+8)) >= 1<<48 {
		panic(oob{})
	}
	cp = *(*int64)(unsafe.Add(a, uint64(kF)))
	uL = 32
	oC = 0
	if (ad|cp)&7 != oC {
		uO = uL
		eG = oC
		goto pX
	}
	if guarded {
		if uint64(cp) >= m.MaxMem {
			panic(oob{})
		}
	}
	oD = uL
	ax = oC
pY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(cp+ax)|(m.MemSize.Load()-uint64(cp+ax+8)) >= 1<<48 {
		panic(oob{})
	}
	g3 = *(*int64)(unsafe.Add(a, uint64(cp+ax)))
	oE = (g3 ^ -1) & (g3 - 72340172838076673) & -9187201950435737472
	if oE != 0 {
		goto pZ
	}
	if oD == 8 {
		goto p0
	}
	if guarded && uint64(ad+ax) >= m.MaxMem || !guarded && uint64(ad+ax)|(m.MemSize.Load()-uint64(ad+ax+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ad+ax))) = g3
	uM = 8
	uN = ax + uM
	oF = oD - uM
	if 7 < uint64(oF) {
		oD = oF
		ax = uN
		goto pY
	}
	uO = oF
	eG = uN
pX:
	g4 = uO - 1
	oG = g4
	b2 = eG
p1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if oG == 0 {
		goto p2
	}
	if guarded && uint64(cp+b2) >= m.MaxMem || !guarded && uint64(cp+b2)|(m.MemSize.Load()-uint64(cp+b2+1)) >= 1<<48 {
		panic(oob{})
	}
	FT = int32(*(*uint8)(unsafe.Add(a, uint64(cp+b2))))
	if guarded && uint64(ad+b2) >= m.MaxMem || !guarded && uint64(ad+b2)|(m.MemSize.Load()-uint64(ad+b2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ad+b2))) = uint8(FT)
	uP = 1
	if FT != 0 {
		oG = oG - uP
		b2 = b2 + uP
		goto p1
	}
q:
	if !guarded && uint64(bV+264)|(m.MemSize.Load()-uint64(bV+264+8)) >= 1<<48 {
		panic(oob{})
	}
	uV = *(*int64)(unsafe.Add(a, uint64(bV+264)))
	if uV == 0 {
		goto cf
	}
	FV = 0
	m.StepsLeft = b - 1
	FW = m.T0[uV].(func(*base.Module, int64, int32) int32)(m, c, FV)
	a = m.M
	b = m.StepsLeft
	if FV <= FW {
		goto p3
	}
p4:
	uW = bV + 264
	Mb = *(*int64)(unsafe.Add(a, uint64(uW)))
	m.StepsLeft = b - 1
	FX = m.T0[Mb].(func(*base.Module, int64, int32) int32)(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if 0 <= FX {
		goto p5
	}
p6:
	Mc = *(*int64)(unsafe.Add(a, uint64(uW)))
	m.StepsLeft = b - 1
	FY = m.T0[Mc].(func(*base.Module, int64, int32) int32)(m, c, 2)
	a = m.M
	b = m.StepsLeft
	if FY < 0 {
		goto cf
	}
	if !guarded && uint64(e+184)|(m.MemSize.Load()-uint64(e+184+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e+184))) = FY
cf:
	uX = *(*int64)(unsafe.Add(a, uint64(bV+40)))
	if uX == 0 {
		goto cg
	}
	m.StepsLeft = b - 1
	FZ = m.T0[uX].(func(*base.Module, int64) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	if FZ <= 0 {
		goto cg
	}
	if !guarded && uint64(e+200)|(m.MemSize.Load()-uint64(e+200+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e+200))) = FZ
cg:
	uY = *(*int64)(unsafe.Add(a, uint64(bV+120)))
	if uY != 0 {
		goto p7
	}
p8:
	if !guarded && uint64(e+76)|(m.MemSize.Load()-uint64(e+76+1)) >= 1<<48 {
		panic(oob{})
	}
	VB = int32(*(*uint8)(unsafe.Add(a, uint64(e+76))))
	if VB == 0 {
		goto p9
	}
qa:
	F0 = 0
qb:
	s = F0
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
eJ:
	FM = 0
	LZ = m.G0
	y = LZ - 176
	m.G0 = y
	U9 = int32(*(*uint8)(unsafe.Add(a, uint64(c+2073))))
	if U9 != 0 {
		goto ax
	}
	L0 = *(*int64)(unsafe.Add(a, uint64(c+1800)))
	if L0 != 0 {
		goto ax
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[11]) {
		panic(oob{})
	}
	L2 = *(*int64)(unsafe.Add(a, _consts[12]))
	if 7 < uint64(L2) {
		goto ax
	}
	Va = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if Va != 0 {
		goto ax
	}
	Vb = 1
	*(*uint8)(unsafe.Add(a, _consts[17])) = uint8(Vb)
	ui = 880315
	if guarded && uint64(y) >= m.MaxMem || !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(y))) = ui
	FN = 72
	if !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(y)+8)) = FN
	m.StepsLeft = b - 1
	Fn322(m, ui, FN, 880226, y)
	a = m.M
	b = m.StepsLeft
ax:
	FO = 0
	base.MemoryFill64(m, y+72, FO, int64(104))
	if guarded && uint64(y) >= m.MaxMem || !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+68)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(y)+64)) = FO
	gQ = 0
	*(*int64)(unsafe.Add(a, uint64(y)+56)) = gQ
	*(*int64)(unsafe.Add(a, uint64(y)+48)) = gQ
	*(*int64)(unsafe.Add(a, uint64(y)+40)) = gQ
	*(*int64)(unsafe.Add(a, uint64(y)+32)) = gQ
	*(*int64)(unsafe.Add(a, uint64(y)+24)) = gQ
	uj = y + 24
	oh = 44
	if 281474976710612 < uint64(l3) {
		gR = oh
		goto qc
	}
	uk = 0
	m.StepsLeft = b - 1
	ul = Fn254(m, uj, l3, oh)
	a = m.M
	b = m.StepsLeft
	if ul == uk {
		um = uk
		goto qd
	}
	gR = ul
qc:
	if gR != 0 {
		goto qe
	}
qf:
	um = gR
qd:
	if um != 0 {
		nB = -14
		goto a3
	}
	kB = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(kB+512) >= m.MaxMem || !guarded && uint64(kB+512)|(m.MemSize.Load()-uint64(kB+512+8)) >= 1<<48 {
		panic(oob{})
	}
	L5 = *(*int64)(unsafe.Add(a, uint64(kB+512)))
	if L5 == 0 {
		nB = -95
		goto a3
	}
	un = y + 72
	base.MemoryFill64(m, un, int32(0), int64(104))
	Vc = *(*int32)(unsafe.Add(a, uint64(y+44)))
	if Vc != 0 {
		ri = FM
		goto ch
	}
	Vd = *(*int32)(unsafe.Add(a, uint64(y+48)))
	if Vd != 0 {
		ri = FM
		goto ch
	}
	ri = 1
ch:
	kC = y + 120
	Ve = *(*int32)(unsafe.Add(a, uint64(y+28)))
	if !guarded && uint64(kC)|(m.MemSize.Load()-uint64(kC+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(kC)+8)) = 0
	*(*int64)(unsafe.Add(a, uint64(kC))) = base.I64_extend_i32_u(Ve)
	gS = un - -64
	Vf = *(*int32)(unsafe.Add(a, uint64(y+32)))
	if guarded && uint64(gS) >= m.MaxMem || !guarded && uint64(gS)|(m.MemSize.Load()-uint64(gS+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(gS)+8)) = 0
	*(*int64)(unsafe.Add(a, uint64(gS))) = base.I64_extend_i32_u(Vf)
	kD = y + 152
	Vg = *(*int32)(unsafe.Add(a, uint64(y+56)))
	if !guarded && uint64(kD)|(m.MemSize.Load()-uint64(kD+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(kD)+8)) = 0
	*(*int64)(unsafe.Add(a, uint64(kD))) = base.I64_extend_i32_u(Vg)
	Vh = int32(*(*uint16)(unsafe.Add(a, uint64(y+36))))
	Vi = int32(*(*uint16)(unsafe.Add(a, uint64(y+52))))
	*(*int32)(unsafe.Add(a, uint64(y+76))) = Vh | Vi<<16
	Vj = int32(*(*uint8)(unsafe.Add(a, uint64(y+38))))
	*(*uint8)(unsafe.Add(a, uint64(y+80))) = uint8(Vj)
	Vk = int32(*(*uint8)(unsafe.Add(a, uint64(y+39))))
	*(*uint8)(unsafe.Add(a, uint64(y+81))) = uint8(Vk)
	Vl = int32(*(*uint8)(unsafe.Add(a, uint64(y+40))))
	*(*uint8)(unsafe.Add(a, uint64(y+82))) = uint8(Vl)
	Vm = int32(*(*uint8)(unsafe.Add(a, uint64(y+42))))
	*(*uint8)(unsafe.Add(a, uint64(y+83))) = uint8(Vm)
	Vn = int32(*(*uint8)(unsafe.Add(a, uint64(y+43))))
	*(*uint8)(unsafe.Add(a, uint64(y+84))) = uint8(Vn)
	Vo = int32(*(*uint8)(unsafe.Add(a, uint64(y+54))))
	*(*uint8)(unsafe.Add(a, uint64(y+85))) = uint8(Vo)
	Vp = int32(*(*uint8)(unsafe.Add(a, uint64(y+55))))
	*(*uint8)(unsafe.Add(a, uint64(y+86))) = uint8(Vp)
	if ri == 0 {
		nB = -22
		goto a3
	}
	Vq = 4
	*(*uint8)(unsafe.Add(a, uint64(y)+87)) = uint8(Vq)
	kE = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(kE+512) >= m.MaxMem || !guarded && uint64(kE+512)|(m.MemSize.Load()-uint64(kE+512+8)) >= 1<<48 {
		panic(oob{})
	}
	L6 = *(*int64)(unsafe.Add(a, uint64(kE+512)))
	m.StepsLeft = b - 1
	Vr = m.T0[L6].(func(*base.Module, int64, int64) int32)(m, c, y+72)
	a = m.M
	b = m.StepsLeft
	nB = Vr
a3:
	m.G0 = y + 176
	s = nB
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
eI:
	LM = m.G0
	x = LM - 176
	m.G0 = x
	UZ = int32(*(*uint8)(unsafe.Add(a, uint64(c+2073))))
	if UZ != 0 {
		goto ay
	}
	LN = *(*int64)(unsafe.Add(a, uint64(c+1800)))
	if LN != 0 {
		goto ay
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[11]) {
		panic(oob{})
	}
	LO = *(*int64)(unsafe.Add(a, _consts[12]))
	if 7 < uint64(LO) {
		goto ay
	}
	U0 = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if U0 != 0 {
		goto ay
	}
	U1 = 1
	*(*uint8)(unsafe.Add(a, _consts[17])) = uint8(U1)
	t7 = 880315
	if guarded && uint64(x) >= m.MaxMem || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(x))) = t7
	FH = 72
	if !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(x)+8)) = FH
	m.StepsLeft = b - 1
	Fn322(m, t7, FH, 880226, x)
	a = m.M
	b = m.StepsLeft
ay:
	kz = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(kz+504) >= m.MaxMem || !guarded && uint64(kz+504)|(m.MemSize.Load()-uint64(kz+504+8)) >= 1<<48 {
		panic(oob{})
	}
	t8 = *(*int64)(unsafe.Add(a, uint64(kz+504)))
	if t8 == 0 {
		nA = J
		goto a4
	}
	kA = *(*int64)(unsafe.Add(a, uint64(c+1920)))
	if guarded && uint64(kA+44) >= m.MaxMem || !guarded && uint64(kA+44)|(m.MemSize.Load()-uint64(kA+44+1)) >= 1<<48 {
		panic(oob{})
	}
	U2 = int32(*(*uint8)(unsafe.Add(a, uint64(kA+44))))
	if U2&4 != 0 {
		goto qg
	}
	t9 = x + 72
	FI = 0
	base.MemoryFill64(m, t9, FI, int64(104))
	m.StepsLeft = b - 1
	FJ = m.T0[t8].(func(*base.Module, int64, int64) int32)(m, c, t9)
	a = m.M
	b = m.StepsLeft
	if FJ < FI {
		nA = FJ
		goto a4
	}
	og = 0
	if guarded && uint64(x) >= m.MaxMem || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+72)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(x)+64)) = og
	*(*int64)(unsafe.Add(a, uint64(x)+56)) = og
	*(*int64)(unsafe.Add(a, uint64(x)+48)) = og
	if !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+128)) >= 1<<48 {
		panic(oob{})
	}
	LP = *(*int64)(unsafe.Add(a, uint64(x)+120))
	*(*uint32)(unsafe.Add(a, uint64(x)+32)) = uint32(LP)
	LQ = *(*int64)(unsafe.Add(a, uint64(x+120)))
	if LQ&-4294967296 == 0 {
		goto qh
	}
ci:
	if !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+144)) >= 1<<48 {
		panic(oob{})
	}
	LS = *(*int64)(unsafe.Add(a, uint64(x)+136))
	*(*uint32)(unsafe.Add(a, uint64(x)+36)) = uint32(LS)
	LT = *(*int64)(unsafe.Add(a, uint64(x+136)))
	if LT&-4294967296 == 0 {
		goto qi
	}
cj:
	if !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+160)) >= 1<<48 {
		panic(oob{})
	}
	LV = *(*int64)(unsafe.Add(a, uint64(x)+152))
	*(*uint32)(unsafe.Add(a, uint64(x)+60)) = uint32(LV)
	LW = *(*int64)(unsafe.Add(a, uint64(x+152)))
	if LW&-4294967296 == 0 {
		goto qj
	}
ck:
	*(*int32)(unsafe.Add(a, uint64(x)+28)) = 1
	FK = *(*int32)(unsafe.Add(a, uint64(x)+76))
	*(*uint16)(unsafe.Add(a, uint64(x)+40)) = uint16(FK)
	U3 = int32(*(*uint8)(unsafe.Add(a, uint64(x)+80)))
	*(*uint8)(unsafe.Add(a, uint64(x)+42)) = uint8(U3)
	U4 = int32(*(*uint16)(unsafe.Add(a, uint64(x)+81)))
	*(*uint16)(unsafe.Add(a, uint64(x)+43)) = uint16(U4)
	U5 = int32(*(*uint16)(unsafe.Add(a, uint64(x)+83)))
	*(*uint16)(unsafe.Add(a, uint64(x)+46)) = uint16(U5)
	U6 = int32(*(*uint16)(unsafe.Add(a, uint64(x)+85)))
	*(*uint16)(unsafe.Add(a, uint64(x)+58)) = uint16(U6)
	U7 = int32(*(*uint8)(unsafe.Add(a, uint64(x)+88)))
	*(*uint8)(unsafe.Add(a, uint64(x)+45)) = uint8(U7)
	U8 = int32(uint32(FK) >> 16)
	*(*uint16)(unsafe.Add(a, uint64(x)+56)) = uint16(U8)
	ug = 44
	if 281474976710612 < uint64(l3) {
		uh = ug
		goto qk
	}
	m.StepsLeft = b - 1
	LY = Fn255(m, l3, x+28, ug)
	a = m.M
	b = m.StepsLeft
	uh = LY
qk:
	if uh == 0 {
		goto ql
	}
	FL = -14
qm:
	nA = FL
a4:
	m.G0 = x + 176
	s = nA
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
qg:
	nA = -16
	goto a4
qh:
	ez = x + 128
	ua = 0
qn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ub = ua - -64
	if 125 <= uint64(ub) {
		goto ci
	}
	if guarded && uint64(ez) >= m.MaxMem || !guarded && uint64(ez)|(m.MemSize.Load()-uint64(ez+8)) >= 1<<48 {
		panic(oob{})
	}
	LR = *(*int64)(unsafe.Add(a, uint64(ez)))
	if LR == 0 {
		ez = ez + 8
		ua = ub
		goto qn
	}
	goto ci
qi:
	eA = x + 144
	uc = 0
qo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ud = uc - -64
	if 125 <= uint64(ud) {
		goto cj
	}
	if guarded && uint64(eA) >= m.MaxMem || !guarded && uint64(eA)|(m.MemSize.Load()-uint64(eA+8)) >= 1<<48 {
		panic(oob{})
	}
	LU = *(*int64)(unsafe.Add(a, uint64(eA)))
	if LU == 0 {
		eA = eA + 8
		uc = ud
		goto qo
	}
	goto cj
qj:
	eB = x + 160
	ue = 0
qp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uf = ue - -64
	if 125 <= uint64(uf) {
		goto ck
	}
	if guarded && uint64(eB) >= m.MaxMem || !guarded && uint64(eB)|(m.MemSize.Load()-uint64(eB+8)) >= 1<<48 {
		panic(oob{})
	}
	LX = *(*int64)(unsafe.Add(a, uint64(eB)))
	if LX == 0 {
		eB = eB + 8
		ue = uf
		goto qp
	}
	goto ck
ql:
	FL = 0
	goto qm
qe:
	base.MemoryFill64(m, uj+(oh-gR), int32(0), gR)
	goto qf
pN:
	Vs = 0
	if guarded && uint64(ab+(gV+eC)) >= m.MaxMem || !guarded && uint64(ab+(gV+eC))|(m.MemSize.Load()-uint64(ab+(gV+eC)+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ab+(gV+eC)))) = uint8(Vs)
	goto a1
pK:
	if guarded && uint64(ab+at) >= m.MaxMem || !guarded && uint64(ab+at)|(m.MemSize.Load()-uint64(ab+at+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ab+at))) = int64(uint64((ok-1)&(ok^-1))>>7) & gU
	goto a1
pL:
	if guarded && uint64(ab+at) >= m.MaxMem || !guarded && uint64(ab+at)|(m.MemSize.Load()-uint64(ab+at+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ab+at))) = gU & 72057594037927935
	goto a1
pO:
	m.StepsLeft = b - 1
	m.T0[ut].(func(*base.Module, int64, int64))(m, c, gT)
	a = m.M
	b = m.StepsLeft
	W = e + 108
	if !guarded && uint64(W)|(m.MemSize.Load()-uint64(W+1)) >= 1<<48 {
		panic(oob{})
	}
	Vt = int32(*(*uint8)(unsafe.Add(a, uint64(W))))
	if Vt != 0 {
		goto S
	}
	if Q == 0 {
		goto S
	}
	if guarded && uint64(Q+80) >= m.MaxMem || !guarded && uint64(Q+80)|(m.MemSize.Load()-uint64(Q+80+8)) >= 1<<48 {
		panic(oob{})
	}
	uu = *(*int64)(unsafe.Add(a, uint64(Q+80)))
	if uu == 0 {
		goto qq
	}
	bX = uu
qr:
	uv = 32
	on = 0
	if (W|bX)&7 != on {
		uy = uv
		eD = on
		goto qs
	}
	if guarded {
		if uint64(bX) >= m.MaxMem {
			panic(oob{})
		}
	}
	oo = uv
	au = on
qt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(bX+au)|(m.MemSize.Load()-uint64(bX+au+8)) >= 1<<48 {
		panic(oob{})
	}
	gW = *(*int64)(unsafe.Add(a, uint64(bX+au)))
	op = (gW ^ -1) & (gW - 72340172838076673) & -9187201950435737472
	if op != 0 {
		goto qu
	}
	if oo == 8 {
		goto qv
	}
	if guarded && uint64(W+au) >= m.MaxMem || !guarded && uint64(W+au)|(m.MemSize.Load()-uint64(W+au+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(W+au))) = gW
	uw = 8
	ux = au + uw
	oq = oo - uw
	if 7 < uint64(oq) {
		oo = oq
		au = ux
		goto qt
	}
	uy = oq
	eD = ux
qs:
	gX = uy - 1
	or = gX
	bY = eD
qw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if or == 0 {
		goto qx
	}
	if guarded && uint64(bX+bY) >= m.MaxMem || !guarded && uint64(bX+bY)|(m.MemSize.Load()-uint64(bX+bY+1)) >= 1<<48 {
		panic(oob{})
	}
	FQ = int32(*(*uint8)(unsafe.Add(a, uint64(bX+bY))))
	if guarded && uint64(W+bY) >= m.MaxMem || !guarded && uint64(W+bY)|(m.MemSize.Load()-uint64(W+bY+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(W+bY))) = uint8(FQ)
	uz = 1
	if FQ != 0 {
		or = or - uz
		bY = bY + uz
		goto qw
	}
S:
	Z = e + 12
	Vv = int32(*(*uint8)(unsafe.Add(a, uint64(Z))))
	if Vv != 0 {
		goto q
	}
	if Q == 0 {
		goto q
	}
	if guarded && uint64(Q+104) >= m.MaxMem || !guarded && uint64(Q+104)|(m.MemSize.Load()-uint64(Q+104+8)) >= 1<<48 {
		panic(oob{})
	}
	gY = *(*int64)(unsafe.Add(a, uint64(Q+104)))
	if gY == 0 {
		goto q
	}
	if guarded && uint64(gY) >= m.MaxMem || !guarded && uint64(gY)|(m.MemSize.Load()-uint64(gY+8)) >= 1<<48 {
		panic(oob{})
	}
	co = *(*int64)(unsafe.Add(a, uint64(gY)))
	uA = 32
	os = 0
	if (Z|co)&7 != os {
		uD = uA
		eE = os
		goto qy
	}
	if guarded {
		if uint64(co) >= m.MaxMem {
			panic(oob{})
		}
	}
	ot = uA
	av = os
qz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(co+av)|(m.MemSize.Load()-uint64(co+av+8)) >= 1<<48 {
		panic(oob{})
	}
	gZ = *(*int64)(unsafe.Add(a, uint64(co+av)))
	ou = (gZ ^ -1) & (gZ - 72340172838076673) & -9187201950435737472
	if ou != 0 {
		goto qA
	}
	if ot == 8 {
		goto qB
	}
	if guarded && uint64(Z+av) >= m.MaxMem || !guarded && uint64(Z+av)|(m.MemSize.Load()-uint64(Z+av+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(Z+av))) = gZ
	uB = 8
	uC = av + uB
	ov = ot - uB
	if 7 < uint64(ov) {
		ot = ov
		av = uC
		goto qz
	}
	uD = ov
	eE = uC
qy:
	g0 = uD - 1
	ow = g0
	bZ = eE
qC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ow == 0 {
		goto qD
	}
	if guarded && uint64(co+bZ) >= m.MaxMem || !guarded && uint64(co+bZ)|(m.MemSize.Load()-uint64(co+bZ+1)) >= 1<<48 {
		panic(oob{})
	}
	FR = int32(*(*uint8)(unsafe.Add(a, uint64(co+bZ))))
	if guarded && uint64(Z+bZ) >= m.MaxMem || !guarded && uint64(Z+bZ)|(m.MemSize.Load()-uint64(Z+bZ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Z+bZ))) = uint8(FR)
	uE = 1
	if FR != 0 {
		ow = ow - uE
		bZ = bZ + uE
		goto qC
	}
a5:
	goto q
qq:
	if guarded && uint64(Q) >= m.MaxMem || !guarded && uint64(Q)|(m.MemSize.Load()-uint64(Q+8)) >= 1<<48 {
		panic(oob{})
	}
	L7 = *(*int64)(unsafe.Add(a, uint64(Q)))
	bX = L7
	goto qr
qx:
	Vu = 0
	if guarded && uint64(W+(gX+eD)) >= m.MaxMem || !guarded && uint64(W+(gX+eD))|(m.MemSize.Load()-uint64(W+(gX+eD)+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(W+(gX+eD)))) = uint8(Vu)
	goto S
qu:
	if guarded && uint64(W+au) >= m.MaxMem || !guarded && uint64(W+au)|(m.MemSize.Load()-uint64(W+au+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(W+au))) = int64(uint64((op-1)&(op^-1))>>7) & gW
	goto S
qv:
	if guarded && uint64(W+au) >= m.MaxMem || !guarded && uint64(W+au)|(m.MemSize.Load()-uint64(W+au+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(W+au))) = gW & 72057594037927935
	goto S
qD:
	Vw = 0
	if guarded && uint64(Z+(g0+eE)) >= m.MaxMem || !guarded && uint64(Z+(g0+eE))|(m.MemSize.Load()-uint64(Z+(g0+eE)+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Z+(g0+eE)))) = uint8(Vw)
	goto a5
qA:
	if guarded && uint64(Z+av) >= m.MaxMem || !guarded && uint64(Z+av)|(m.MemSize.Load()-uint64(Z+av+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(Z+av))) = int64(uint64((ou-1)&(ou^-1))>>7) & gZ
	goto a5
qB:
	if guarded && uint64(Z+av) >= m.MaxMem || !guarded && uint64(Z+av)|(m.MemSize.Load()-uint64(Z+av+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(Z+av))) = gZ & 72057594037927935
	goto a5
ce:
	g5 = *(*int64)(unsafe.Add(a, uint64(c+1784)))
	if g5 == 0 {
		F0 = -95
		goto qb
	}
	ae = e + 12
	if guarded && uint64(g5+48) >= m.MaxMem || !guarded && uint64(g5+48)|(m.MemSize.Load()-uint64(g5+48+8)) >= 1<<48 {
		panic(oob{})
	}
	cq = *(*int64)(unsafe.Add(a, uint64(g5+48)))
	uQ = 32
	oH = 0
	if (ae|cq)&7 != oH {
		uT = uQ
		eH = oH
		goto qE
	}
	if guarded {
		if uint64(cq) >= m.MaxMem {
			panic(oob{})
		}
	}
	oI = uQ
	ay = oH
qF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(cq+ay)|(m.MemSize.Load()-uint64(cq+ay+8)) >= 1<<48 {
		panic(oob{})
	}
	g6 = *(*int64)(unsafe.Add(a, uint64(cq+ay)))
	oJ = (g6 ^ -1) & (g6 - 72340172838076673) & -9187201950435737472
	if oJ != 0 {
		goto qG
	}
	if oI == 8 {
		goto qH
	}
	if guarded && uint64(ae+ay) >= m.MaxMem || !guarded && uint64(ae+ay)|(m.MemSize.Load()-uint64(ae+ay+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ae+ay))) = g6
	uR = 8
	uS = ay + uR
	oK = oI - uR
	if 7 < uint64(oK) {
		oI = oK
		ay = uS
		goto qF
	}
	uT = oK
	eH = uS
qE:
	g7 = uT - 1
	oL = g7
	b3 = eH
qI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if oL == 0 {
		goto qJ
	}
	if guarded && uint64(cq+b3) >= m.MaxMem || !guarded && uint64(cq+b3)|(m.MemSize.Load()-uint64(cq+b3+1)) >= 1<<48 {
		panic(oob{})
	}
	FU = int32(*(*uint8)(unsafe.Add(a, uint64(cq+b3))))
	if guarded && uint64(ae+b3) >= m.MaxMem || !guarded && uint64(ae+b3)|(m.MemSize.Load()-uint64(ae+b3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ae+b3))) = uint8(FU)
	uU = 1
	if FU != 0 {
		oL = oL - uU
		b3 = b3 + uU
		goto qI
	}
a6:
	goto q
pP:
	if guarded && uint64(Q) >= m.MaxMem || !guarded && uint64(Q)|(m.MemSize.Load()-uint64(Q+8)) >= 1<<48 {
		panic(oob{})
	}
	Ma = *(*int64)(unsafe.Add(a, uint64(Q)))
	b0 = Ma
	goto pQ
pW:
	Vx = 0
	if guarded && uint64(ac+(g2+eF)) >= m.MaxMem || !guarded && uint64(ac+(g2+eF))|(m.MemSize.Load()-uint64(ac+(g2+eF)+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ac+(g2+eF)))) = uint8(Vx)
	goto a2
pT:
	if guarded && uint64(ac+aw) >= m.MaxMem || !guarded && uint64(ac+aw)|(m.MemSize.Load()-uint64(ac+aw+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ac+aw))) = int64(uint64((oz-1)&(oz^-1))>>7) & g1
	goto a2
pU:
	if guarded && uint64(ac+aw) >= m.MaxMem || !guarded && uint64(ac+aw)|(m.MemSize.Load()-uint64(ac+aw+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ac+aw))) = g1 & 72057594037927935
	goto a2
p2:
	Vy = 0
	if guarded && uint64(ad+(g4+eG)) >= m.MaxMem || !guarded && uint64(ad+(g4+eG))|(m.MemSize.Load()-uint64(ad+(g4+eG)+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ad+(g4+eG)))) = uint8(Vy)
	goto q
pZ:
	if guarded && uint64(ad+ax) >= m.MaxMem || !guarded && uint64(ad+ax)|(m.MemSize.Load()-uint64(ad+ax+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ad+ax))) = int64(uint64((oE-1)&(oE^-1))>>7) & g3
	goto q
p0:
	if guarded && uint64(ad+ax) >= m.MaxMem || !guarded && uint64(ad+ax)|(m.MemSize.Load()-uint64(ad+ax+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ad+ax))) = g3 & 72057594037927935
	goto q
qJ:
	Vz = 0
	if guarded && uint64(ae+(g7+eH)) >= m.MaxMem || !guarded && uint64(ae+(g7+eH))|(m.MemSize.Load()-uint64(ae+(g7+eH)+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ae+(g7+eH)))) = uint8(Vz)
	goto a6
qG:
	if guarded && uint64(ae+ay) >= m.MaxMem || !guarded && uint64(ae+ay)|(m.MemSize.Load()-uint64(ae+ay+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ae+ay))) = int64(uint64((oJ-1)&(oJ^-1))>>7) & g6
	goto a6
qH:
	if guarded && uint64(ae+ay) >= m.MaxMem || !guarded && uint64(ae+ay)|(m.MemSize.Load()-uint64(ae+ay+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ae+ay))) = g6 & 72057594037927935
	goto a6
p3:
	if !guarded && uint64(e+192)|(m.MemSize.Load()-uint64(e+192+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e+192))) = FW
	goto p4
p5:
	if !guarded && uint64(e+188)|(m.MemSize.Load()-uint64(e+188+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e+188))) = FX
	goto p6
p7:
	m.StepsLeft = b - 1
	VA = m.T0[uY].(func(*base.Module, int64) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(e+196)|(m.MemSize.Load()-uint64(e+196+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e+196))) = VA
	goto p8
p9:
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e))) = 0
	goto qa
py:
	base.MemoryFill64(m, aW+(oM-g8), int32(0), g8)
	goto pz
pA:
	f8 = -14
	goto R
pB:
	f8 = d8
	goto R
pC:
	*(*int32)(unsafe.Add(a, uint64(aW)+8)) = d8
	goto pD
pE:
	f8 = -12
	goto R
pG:
	u5 = l3 + 12
	if uint32(F1) < uint32(d8) {
		goto qK
	}
	F2 = d8
qL:
	g9 = base.I64_extend_i32_u(F2)
	if 281474976710656 < uint64(g9) {
		oN = g9
		goto cl
	}
	if uint64(281474976710656-g9) < uint64(u5) {
		oN = g9
		goto cl
	}
	m.StepsLeft = b - 1
	Mj = Fn255(m, u5, kG, g9)
	a = m.M
	b = m.StepsLeft
	oN = Mj
cl:
	if oN == 0 {
		goto qM
	}
	F3 = -14
qN:
	F4 = F3
	goto pH
qK:
	F2 = F1
	goto qL
qM:
	F3 = 0
	goto qN
pr:
	F6 = -95
	goto pv
pt:
	F5 = 0
	goto pu
pl:
	base.MemoryFill64(m, vd+(oP-ha), int32(0), ha)
	goto pm
pn:
	d9 = -14
	goto J
po:
	d9 = -22
	goto J
cd:
	kI = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(kI - -64) >= m.MaxMem || !guarded && uint64(kI - -64)|(m.MemSize.Load()-uint64(kI - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	Mo = *(*int64)(unsafe.Add(a, uint64(kI - -64)))
	m.StepsLeft = b - 1
	Ga = m.T0[Mo].(func(*base.Module, int64, int64) int32)(m, c, aa+24)
	a = m.M
	b = m.StepsLeft
	if Ga != 0 {
		d9 = Ga
		goto J
	}
	Gb = 0
	Mp = *(*int64)(unsafe.Add(a, uint64(c+1920)))
	hd = Mp + 44
	if guarded && uint64(hd) >= m.MaxMem || !guarded && uint64(hd)|(m.MemSize.Load()-uint64(hd+1)) >= 1<<48 {
		panic(oob{})
	}
	VH = int32(*(*uint8)(unsafe.Add(a, uint64(hd))))
	VI = *(*int32)(unsafe.Add(a, uint64(aa)+32))
	if VI != 0 {
		goto qO
	}
	Gc = Gb
qP:
	VJ = VH&253 | Gc
	*(*uint8)(unsafe.Add(a, uint64(hd))) = uint8(VJ)
	d9 = Gb
	goto J
qO:
	Gc = 2
	goto qP
ph:
	Gd = 0
	goto pi
pe:
	base.MemoryFill64(m, vn+(kL-he), int32(0), he)
	goto pf
oG:
	eI = E + 48
	vt = 0
qQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oR = vt - -64
	if uint64(kN) <= uint64(oR) {
		vz = kN
		goto o4
	}
	if guarded && uint64(eI) >= m.MaxMem || !guarded && uint64(eI)|(m.MemSize.Load()-uint64(eI+8)) >= 1<<48 {
		panic(oob{})
	}
	vu = *(*int64)(unsafe.Add(a, uint64(eI)))
	if vu == 0 {
		eI = eI + 8
		vt = oR
		goto qQ
	}
	kO = vu
	vv = oR
	goto oH
oI:
	eJ = kO
	goto oJ
oK:
	eK = int64(uint64(eJ) >> 16)
	goto oL
oM:
	eL = int64(uint64(eK) >> 8)
	goto oN
oO:
	eM = int64(uint64(eL) >> 4)
	goto oP
oQ:
	vw = int64(uint64(eM) >> 2)
	goto oR
oS:
	rk = 0
	goto oT
oU:
	rl = rk | 16
	goto oV
oW:
	rm = rl | 8
	goto oX
oY:
	rn = rm | 4
	goto oZ
o0:
	Gg = rn + 2
	goto o1
o2:
	vy = vx
	goto o3
o5:
	eN = E + 64
	vA = 0
qR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vB = vA - -64
	if 125 <= uint64(vB) {
		goto ca
	}
	if guarded && uint64(eN) >= m.MaxMem || !guarded && uint64(eN)|(m.MemSize.Load()-uint64(eN+8)) >= 1<<48 {
		panic(oob{})
	}
	Mx = *(*int64)(unsafe.Add(a, uint64(eN)))
	if Mx == 0 {
		eN = eN + 8
		vA = vB
		goto qR
	}
	goto ca
o6:
	eO = E + 80
	vC = 0
qS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vD = vC - -64
	if 125 <= uint64(vD) {
		goto cb
	}
	if guarded && uint64(eO) >= m.MaxMem || !guarded && uint64(eO)|(m.MemSize.Load()-uint64(eO+8)) >= 1<<48 {
		panic(oob{})
	}
	MA = *(*int64)(unsafe.Add(a, uint64(eO)))
	if MA == 0 {
		eO = eO + 8
		vC = vD
		goto qS
	}
	goto cb
o7:
	vE = 0
	MB = m.G0
	vF = 16
	eP = MB - vF
	m.G0 = eP
	if guarded && uint64(eP) >= m.MaxMem || !guarded && uint64(eP)|(m.MemSize.Load()-uint64(eP+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(eP)+8)) = vE
	m.StepsLeft = b - 1
	Fn1424(m, 880434, vE)
	a = m.M
	b = m.StepsLeft
	m.G0 = eP + vF
	goto o8
pa:
	Gh = 0
	goto pb
oE:
	base.MemoryFill64(m, P+(oS-hg), int32(0), hg)
	goto oF
oA:
	*(*int32)(unsafe.Add(a, uint64(cN)+12)) = jT
	oT = 8
	if 281474976710648 < uint64(l3) {
		vN = oT
		goto qT
	}
	m.StepsLeft = b - 1
	MJ = Fn255(m, l3, cN+oT, oT)
	a = m.M
	b = m.StepsLeft
	vN = MJ
qT:
	if vN == 0 {
		goto qU
	}
	Gj = -14
qV:
	Gk = Gj
	goto oB
qU:
	Gj = 0
	goto qV
ou:
	base.MemoryFill64(m, az+(oV-hh), int32(0), hh)
	goto ov
ow:
	dp = -14
	goto y
ox:
	dp = -12
	goto y
oy:
	kT = l3 + 16
	nD = Go
qW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gp = 4096
	if uint32(Gp) <= uint32(nD) {
		goto qX
	}
	rr = nD
qY:
	*(*int32)(unsafe.Add(a, uint64(az)+12)) = rr
	eS = base.I64_extend_i32_u(rr)
	if 281474976710656 < uint64(eS) {
		eT = eS
		goto cm
	}
	if uint64(281474976710656-eS) < uint64(kT) {
		eT = eS
		goto cm
	}
	vT = 0
	m.StepsLeft = b - 1
	vU = Fn254(m, hi, kT, eS)
	a = m.M
	b = m.StepsLeft
	if vU == vT {
		vV = vT
		goto qZ
	}
	eT = vU
cm:
	if eT != 0 {
		goto q0
	}
q1:
	vV = eT
qZ:
	if vV != 0 {
		goto q2
	}
	MR = *(*int64)(unsafe.Add(a, uint64(b6+136)))
	m.StepsLeft = b - 1
	Gq = m.T0[MR].(func(*base.Module, int64, int64, int64) int32)(m, c, az, hi)
	a = m.M
	b = m.StepsLeft
	if Gq != 0 {
		rt = Gq
		goto b6
	}
	rs = *(*int32)(unsafe.Add(a, uint64(az)+12))
	V6 = *(*int32)(unsafe.Add(a, uint64(az)+8))
	*(*int32)(unsafe.Add(a, uint64(az)+8)) = rs + V6
	Gr = nD - rs
	if Gr != 0 {
		kT = kT + base.I64_extend_i32_u(rs)
		nD = Gr
		goto qW
	}
	goto oz
qX:
	rr = Gp
	goto qY
q0:
	base.MemoryFill64(m, hi+(eS-eT), int32(0), eT)
	goto q1
q2:
	rt = -14
	goto b6
oq:
	Gt = 0
	goto or
nH:
	base.MemoryFill64(m, v0+(oW-hj), int32(0), hj)
	goto nI
nJ:
	rv = Gv | 2
	goto nK
nL:
	rw = rv | 4
	goto nM
nN:
	rx = rw | 8
	goto nO
nP:
	ry = rx | 16
	goto nQ
nR:
	rz = ry | 32
	goto nS
nT:
	rA = rz | 64
	goto nU
nV:
	rB = rA | 128
	goto nW
nX:
	rC = rB | 256
	goto nY
nZ:
	rD = rC | 512
	goto n0
n1:
	rE = rD | 1024
	goto n2
n3:
	rF = rE | 2048
	goto n4
n5:
	rG = rF | 4096
	goto n6
n7:
	rH = rG | 8192
	goto n8
n9:
	rI = rH | 16384
	goto oa
ob:
	rJ = rI | 32768
	goto oc
od:
	rK = rJ | 65536
	goto oe
of:
	rL = rK | 131072
	goto og
oh:
	rM = rL | 262144
	goto oi
oj:
	rN = rM | 524288
	goto ok
ol:
	rO = rN | 1048576
	goto om
on:
	rP = rO | 2097152
	goto oo
nA:
	Gx = -95
	goto nE
nC:
	Gw = 0
	goto nD
ny:
	base.MemoryFill64(m, v9+(oX-hk), int32(0), hk)
	goto nz
nr:
	Gz = -95
	goto nv
nt:
	Gy = 0
	goto nu
np:
	base.MemoryFill64(m, b7+(oZ-hm), int32(0), hm)
	goto nq
m7:
	wl = 0
	m.StepsLeft = b - 1
	Fn322(m, 880206, 2370, wl, wl)
	a = m.M
	b = m.StepsLeft
	goto m8
nb:
	base.MemoryFill64(m, a4+(o1-hn), int32(0), hn)
	goto nc
nd:
	ga = -14
	goto P
ne:
	ga = -12
	goto P
nf:
	m.StepsLeft = b - 1
	Fn12039(m, c)
	a = m.M
	b = m.StepsLeft
	goto ng
nh:
	m.StepsLeft = b - 1
	Fn12039(m, c)
	a = m.M
	b = m.StepsLeft
	goto ni
nk:
	if !guarded && m.MemSize.Load() < uint64(_consts[33]) {
		panic(oob{})
	}
	WH = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if WH != 0 {
		nF = rS
		goto aZ
	}
	WI = 1
	*(*uint8)(unsafe.Add(a, _consts[39])) = uint8(WI)
	wt = 0
	m.StepsLeft = b - 1
	Fn322(m, 880341, 57, wt, wt)
	a = m.M
	b = m.StepsLeft
	nF = rS
	goto aZ
nl:
	GD = 0
	goto nm
mJ:
	base.MemoryFill64(m, aS+(o3-hp), int32(0), hp)
	goto mK
mL:
	ea = -14
	goto I
mQ:
	cj = 125
	goto v
mO:
	wy = *(*int64)(unsafe.Add(a, uint64(c+1840)))
	if wy == 0 {
		goto au
	}
	if guarded && uint64(bo+544) >= m.MaxMem || !guarded && uint64(bo+544)|(m.MemSize.Load()-uint64(bo+544+8)) >= 1<<48 {
		panic(oob{})
	}
	Nk = *(*int64)(unsafe.Add(a, uint64(bo+544)))
	if Nk != 0 {
		goto au
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[40]) {
		panic(oob{})
	}
	hq = *(*int64)(unsafe.Add(a, _consts[41]))
	if hq == 0 {
		goto au
	}
	if guarded && uint64(hq) >= m.MaxMem || !guarded && uint64(hq)|(m.MemSize.Load()-uint64(hq+8)) >= 1<<48 {
		panic(oob{})
	}
	wz = *(*int64)(unsafe.Add(a, uint64(hq)))
	if wz == 0 {
		goto au
	}
	m.StepsLeft = b - 1
	WJ = m.T0[wz].(func(*base.Module, int64) int32)(m, wy)
	a = m.M
	b = m.StepsLeft
	gb = WJ
	goto mR
mP:
	cj = 7
	goto v
mN:
	cj = 5
	goto v
mM:
	cj = 3
	goto v
mS:
	ea = -12
	goto I
mT:
	GI = cj
	goto mU
mV:
	nG = GI
	goto mW
mX:
	ea = -12
	goto I
m3:
	base.MemoryCopy64(m, aT, int64(883696), int64(4000))
	ct = aT
	goto w
m1:
	wC = *(*int64)(unsafe.Add(a, uint64(c+1840)))
	if wC == 0 {
		goto av
	}
	if guarded && uint64(cT+544) >= m.MaxMem || !guarded && uint64(cT+544)|(m.MemSize.Load()-uint64(cT+544+8)) >= 1<<48 {
		panic(oob{})
	}
	Nm = *(*int64)(unsafe.Add(a, uint64(cT+544)))
	if Nm != 0 {
		goto av
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[40]) {
		panic(oob{})
	}
	hr = *(*int64)(unsafe.Add(a, _consts[41]))
	if hr == 0 {
		goto av
	}
	if guarded && uint64(hr+8) >= m.MaxMem || !guarded && uint64(hr+8)|(m.MemSize.Load()-uint64(hr+8+8)) >= 1<<48 {
		panic(oob{})
	}
	wD = *(*int64)(unsafe.Add(a, uint64(hr+8)))
	if wD == 0 {
		goto av
	}
	m.StepsLeft = b - 1
	WN = m.T0[wD].(func(*base.Module, int64, int64) int32)(m, wC, aT)
	a = m.M
	b = m.StepsLeft
	ct = aT
	goto w
m2:
	base.MemoryCopy64(m, aT, int64(883472), int64(224))
	ct = aT
	goto w
m0:
	base.MemoryCopy64(m, aT, int64(883312), int64(160))
	ct = aT
	goto w
mZ:
	base.MemoryCopy64(m, aT, int64(883216), int64(96))
	ct = aT
	goto w
mY:
	base.MemoryCopy64(m, aT, int64(881168), int64(2048))
	ct = aT
	goto w
m5:
	if 67108864 <= uint32(rT) {
		goto q3
	}
	wH = l3 + 12
	hs = base.I64_extend_i32_u(rT) << 5
	if 281474976710656 < uint64(hs) {
		o4 = hs
		goto cn
	}
	if uint64(281474976710656-hs) < uint64(wH) {
		o4 = hs
		goto cn
	}
	m.StepsLeft = b - 1
	Np = Fn255(m, wH, ct, hs)
	a = m.M
	b = m.StepsLeft
	o4 = Np
cn:
	if o4 != 0 {
		jV = nH
		goto aw
	}
	goto m6
q3:
	if !guarded && m.MemSize.Load() < uint64(_consts[33]) {
		panic(oob{})
	}
	WO = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if WO != 0 {
		jV = nH
		goto aw
	}
	WP = 1
	*(*uint8)(unsafe.Add(a, _consts[39])) = uint8(WP)
	wG = 0
	m.StepsLeft = b - 1
	Fn322(m, 880341, 57, wG, wG)
	a = m.M
	b = m.StepsLeft
	jV = nH
	goto aw
l9:
	jX = -95
	goto as
ma:
	jX = -16
	goto as
md:
	base.MemoryFill64(m, wJ+(k7-ht), int32(0), ht)
	goto me
mf:
	jX = -14
	goto as
bW:
	m.G2 = GK
	goto mg
mh:
	Nw = *(*int64)(unsafe.Add(a, uint64(c+1800)))
	if Nw == 0 {
		goto bX
	}
	goto mi
mj:
	m.StepsLeft = b - 1
	Fn1324(m, la)
	a = m.M
	b = m.StepsLeft
	goto bX
mk:
	m.StepsLeft = b - 1
	Fn11840(m)
	a = m.M
	b = m.StepsLeft
	goto ml
mm:
	GL = *(*int32)(unsafe.Add(a, uint64(b8)+12))
	if GL != 0 {
		goto q4
	}
	wO = 9223372036854775807
q5:
	lb = m.G1
	if guarded && uint64(lb+24) >= m.MaxMem || !guarded && uint64(lb+24)|(m.MemSize.Load()-uint64(lb+24+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(lb+24))) = 1
	m.StepsLeft = b - 1
	Nz = Fn1770(m, wO)
	a = m.M
	b = m.StepsLeft
	jW = 0
	goto at
q4:
	wO = base.I64_extend_i32_u(GL * 100)
	goto q5
mn:
	NB = 12043336
	wR = 0
	NC = m.G1
	if !guarded && m.MemSize.Load() < uint64(_consts[11]) {
		panic(oob{})
	}
	ND = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[12])), base.Ui64(wR), base.Ui64(NC)))
	if ND != wR {
		goto q6
	}
q7:
	goto mo
q6:
	m.StepsLeft = b - 1
	Fn1321(m, NB)
	a = m.M
	b = m.StepsLeft
	goto q7
mp:
	NE = *(*int64)(unsafe.Add(a, uint64(wQ)))
	if NE == 0 {
		goto bZ
	}
	goto mq
mr:
	m.StepsLeft = b - 1
	Fn1321(m, cU)
	a = m.M
	b = m.StepsLeft
	goto bZ
ms:
	GN = 2
	goto mt
mu:
	NI = *(*int64)(unsafe.Add(a, uint64(wQ)))
	if NI == 0 {
		goto b0
	}
	goto mv
mw:
	m.StepsLeft = b - 1
	Fn1324(m, cU)
	a = m.M
	b = m.StepsLeft
	goto b0
mx:
	m.StepsLeft = b - 1
	Fn11840(m)
	a = m.M
	b = m.StepsLeft
	goto my
mz:
	GP = 0
	if !guarded && uint64(a5+44)|(m.MemSize.Load()-uint64(a5+44+4)) >= 1<<48 {
		panic(oob{})
	}
	WZ = *(*int32)(unsafe.Add(a, uint64(a5+44)))
	if WZ&8388608 == GP {
		jW = GP
		goto at
	}
	goto mA
mB:
	NO = 12043336
	wU = 0
	NP = m.G1
	if !guarded && m.MemSize.Load() < uint64(_consts[11]) {
		panic(oob{})
	}
	NQ = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[12])), base.Ui64(wU), base.Ui64(NP)))
	if NQ != wU {
		goto q8
	}
q9:
	goto mC
q8:
	m.StepsLeft = b - 1
	Fn1321(m, NO)
	a = m.M
	b = m.StepsLeft
	goto q9
mD:
	NR = *(*int64)(unsafe.Add(a, uint64(c+1800)))
	if NR == 0 {
		goto b1
	}
	goto mE
mF:
	m.StepsLeft = b - 1
	Fn1321(m, le)
	a = m.M
	b = m.StepsLeft
	goto b1
b2:
	m.G2 = GR
	goto mG
lV:
	ec = eb
	goto H
lY:
	base.MemoryFill64(m, wZ+(lh-hy), int32(0), hy)
	goto lZ
l0:
	GU = eb
	goto l1
l2:
	nJ = GU
	goto l3
l4:
	m.StepsLeft = b - 1
	o6 = Fn3267(m, base.I64_extend_i32_u(nJ<<3), 265664)
	a = m.M
	b = m.StepsLeft
	if o6 == 0 {
		ec = -12
		goto H
	}
	N0 = *(*int64)(unsafe.Add(a, uint64(cV+224)))
	m.StepsLeft = b - 1
	m.T0[N0].(func(*base.Module, int64, int64, int64))(m, c, bp+8, o6)
	a = m.M
	b = m.StepsLeft
	o7 = o6
	goto l5
l7:
	if 268435456 <= uint32(rV) {
		goto ra
	}
	w5 = l3 + 8
	hz = base.I64_extend_i32_u(rV) << 3
	if 281474976710656 < uint64(hz) {
		o9 = hz
		goto co
	}
	if uint64(281474976710656-hz) < uint64(w5) {
		o9 = hz
		goto co
	}
	m.StepsLeft = b - 1
	N2 = Fn255(m, w5, o7, hz)
	a = m.M
	b = m.StepsLeft
	o9 = N2
co:
	if o9 != 0 {
		jY = nK
		goto ar
	}
	goto l8
ra:
	if !guarded && m.MemSize.Load() < uint64(_consts[33]) {
		panic(oob{})
	}
	W9 = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if W9 != 0 {
		jY = nK
		goto ar
	}
	Xa = 1
	*(*uint8)(unsafe.Add(a, _consts[39])) = uint8(Xa)
	w4 = 0
	m.StepsLeft = b - 1
	Fn322(m, 880341, 57, w4, w4)
	a = m.M
	b = m.StepsLeft
	jY = nK
	goto ar
lP:
	base.MemoryFill64(m, w6+(li-hA), int32(0), hA)
	goto lQ
lS:
	if !guarded && m.MemSize.Load() < uint64(_consts[33]) {
		panic(oob{})
	}
	Xc = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if Xc != 0 {
		gc = -14
		goto O
	}
	Xd = 1
	*(*uint8)(unsafe.Add(a, _consts[39])) = uint8(Xd)
	xb = 0
	m.StepsLeft = b - 1
	Fn322(m, 880341, 57, xb, xb)
	a = m.M
	b = m.StepsLeft
	gc = -14
	goto O
lT:
	GX = 0
	goto lU
lL:
	GY = 0
	goto lM
lC:
	base.MemoryFill64(m, xf+(pc-hC), int32(0), hC)
	goto lD
lE:
	G5 = -22
	goto lJ
lF:
	pd = xj
	goto lG
lH:
	if pe&xk == 0 {
		goto rb
	}
	GZ = -22
rc:
	G4 = GZ
	goto lI
rb:
	GZ = -95
	goto rc
lz:
	s = -14
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
lw:
	base.MemoryFill64(m, xr+(ll-hD), int32(0), hD)
	goto lx
ll:
	dr = -95
	goto u
lo:
	base.MemoryFill64(m, xw+(hE-hF), int32(0), hF)
	goto lp
bS:
	Ha = -22
	Xi = *(*int32)(unsafe.Add(a, uint64(T)+16))
	if Xi != 41 {
		dr = Ha
		goto u
	}
	if !guarded && uint64(T)|(m.MemSize.Load()-uint64(T+204)) >= 1<<48 {
		panic(oob{})
	}
	Hb = *(*int32)(unsafe.Add(a, uint64(T)+200))
	Hc = nM & 536870912
	if Hc == 0 {
		goto cp
	}
	if Hb == 0 {
		goto cp
	}
	if guarded && uint64(cu) >= m.MaxMem || !guarded && uint64(cu)|(m.MemSize.Load()-uint64(cu+2)) >= 1<<48 {
		panic(oob{})
	}
	Xj = int32(*(*uint8)(unsafe.Add(a, uint64(cu)+1)))
	if Xj&2 == 0 {
		dr = Ha
		goto u
	}
	*(*int32)(unsafe.Add(a, uint64(T)+4)) = nM & -536870913
rd:
	*(*int32)(unsafe.Add(a, uint64(T)+8)) = Hb
re:
	xE = c + 1920
	Oc = *(*int64)(unsafe.Add(a, uint64(xE)))
	hH = Oc + 16
	xF = 0
	Od = m.G1
	if guarded && uint64(hH) >= m.MaxMem || !guarded && uint64(hH)|(m.MemSize.Load()-uint64(hH+8)) >= 1<<48 {
		panic(oob{})
	}
	Oe = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(hH))), base.Ui64(xF), base.Ui64(Od)))
	if Oe != xF {
		goto rf
	}
rg:
	Of = *(*int64)(unsafe.Add(a, uint64(cu+344)))
	m.StepsLeft = b - 1
	Hd = m.T0[Of].(func(*base.Module, int64, int64) int32)(m, c, T)
	a = m.M
	b = m.StepsLeft
	Og = *(*int64)(unsafe.Add(a, uint64(xE)))
	hI = Og + 16
	Oh = 0
	xG = m.G1
	if guarded && uint64(hI) >= m.MaxMem || !guarded && uint64(hI)|(m.MemSize.Load()-uint64(hI+8)) >= 1<<48 {
		panic(oob{})
	}
	Oi = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(hI))), base.Ui64(xG), base.Ui64(Oh)))
	if Oi != xG {
		goto rh
	}
ri:
	if Hd < 0 {
		dr = Hd
		goto u
	}
	Oj = int64(*(*uint32)(unsafe.Add(a, uint64(T))))
	*(*int64)(unsafe.Add(a, uint64(T)+24)) = Oj
	if 281474976710656 < uint64(eU) {
		pf = eU
		goto cq
	}
	if uint64(281474976710656-eU) < uint64(l3) {
		pf = eU
		goto cq
	}
	m.StepsLeft = b - 1
	Ok = Fn255(m, l3, T+16, eU)
	a = m.M
	b = m.StepsLeft
	pf = Ok
cq:
	if base.I32_wrap_i64(pf) != 0 {
		goto rj
	}
	He = 0
rk:
	dr = He
	goto u
ls:
	base.MemoryFill64(m, xA+(lm-hG), int32(0), hG)
	goto lt
cp:
	*(*int32)(unsafe.Add(a, uint64(T)+4)) = nM & -536870913
	if Hc == 0 {
		goto re
	}
	goto rd
rf:
	m.StepsLeft = b - 1
	Fn1321(m, hH)
	a = m.M
	b = m.StepsLeft
	goto rg
rh:
	m.StepsLeft = b - 1
	Fn1324(m, hI)
	a = m.M
	b = m.StepsLeft
	goto ri
rj:
	He = -14
	goto rk
lf:
	ck = -95
	goto m
li:
	base.MemoryFill64(m, xH+(pg-hJ), int32(0), hJ)
	goto lj
bR:
	Xm = int32(*(*uint8)(unsafe.Add(a, uint64(O)+57)))
	if Xm&2 != 0 {
		goto rl
	}
rm:
	if nN&536870912 == 0 {
		goto a7
	}
	Xn = *(*int32)(unsafe.Add(a, uint64(O)+232))
	if Xn == 0 {
		goto a7
	}
	if guarded && uint64(a6) >= m.MaxMem || !guarded && uint64(a6)|(m.MemSize.Load()-uint64(a6+2)) >= 1<<48 {
		panic(oob{})
	}
	Xo = int32(*(*uint8)(unsafe.Add(a, uint64(a6)+1)))
	if Xo&2 != 0 {
		goto a7
	}
	ck = -22
	goto m
lk:
	xL = O + 48
	ph = 192
	if 281474976710464 < uint64(l3) {
		hK = ph
		goto rn
	}
	xM = 0
	m.StepsLeft = b - 1
	xN = Fn254(m, xL, l3, ph)
	a = m.M
	b = m.StepsLeft
	if xN == xM {
		xO = xM
		goto ro
	}
	hK = xN
rn:
	if hK != 0 {
		goto rp
	}
rq:
	xO = hK
ro:
	if xO != 0 {
		ck = Hg
		goto m
	}
	Hi = -22
	Hj = *(*int32)(unsafe.Add(a, uint64(O)+52))
	if Hj&536870912 == 0 {
		ck = Hi
		goto m
	}
	Xk = *(*int32)(unsafe.Add(a, uint64(O)+48))
	if Xk != 42 {
		ck = Hi
		goto m
	}
	nN = Hj
	goto bR
rp:
	base.MemoryFill64(m, xL+(ph-hK), int32(0), hK)
	goto rq
rl:
	Hk = -22
	if 30 < uint32(nN) {
		ck = Hk
		goto m
	}
	if int32(1)<<(uint(nN)%32)&1431443936 == 0 {
		ck = Hk
		goto m
	}
	goto rm
a7:
	On = *(*int64)(unsafe.Add(a, uint64(c+1920)))
	hL = On + 16
	xP = 0
	Oo = m.G1
	if guarded && uint64(hL) >= m.MaxMem || !guarded && uint64(hL)|(m.MemSize.Load()-uint64(hL+8)) >= 1<<48 {
		panic(oob{})
	}
	Op = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(hL))), base.Ui64(xP), base.Ui64(Oo)))
	if Op != xP {
		goto rr
	}
rs:
	if guarded && uint64(a6+328) >= m.MaxMem || !guarded && uint64(a6+328)|(m.MemSize.Load()-uint64(a6+328+8)) >= 1<<48 {
		panic(oob{})
	}
	xQ = *(*int64)(unsafe.Add(a, uint64(a6+328)))
	if xQ == 0 {
		goto az
	}
	hM = 0
	*(*int64)(unsafe.Add(a, uint64(O)+40)) = hM
	*(*int64)(unsafe.Add(a, uint64(O)+32)) = hM
	*(*int64)(unsafe.Add(a, uint64(O)+24)) = hM
	*(*int64)(unsafe.Add(a, uint64(O)+16)) = hM
	*(*int64)(unsafe.Add(a, uint64(O)+8)) = hM
	m.StepsLeft = b - 1
	Hl = m.T0[xQ].(func(*base.Module, int64, int64) int32)(m, c, O+8)
	a = m.M
	b = m.StepsLeft
	if Hl != 0 {
		rX = Hl
		goto cr
	}
	Hm = int32(*(*uint8)(unsafe.Add(a, uint64(O)+45)))
	if Hm == 255 {
		goto az
	}
	if Hm&3 == 0 {
		goto az
	}
	xR = *(*int64)(unsafe.Add(a, uint64(O)+56))
	nO = base.I32_wrap_i64(xR)
	if base.B2i32((int32(uint32(nO)>>6)^int32(uint32(nO)>>7)|(int32(uint32(nO)>>4)^int32(uint32(nO)>>5)))&1 == 0)&base.B2i32(xR&-241 == 0) != 0 {
		goto az
	}
	rX = -22
cr:
	Os = *(*int64)(unsafe.Add(a, uint64(c+1920)))
	hN = Os + 16
	Ot = 0
	xS = m.G1
	if guarded && uint64(hN) >= m.MaxMem || !guarded && uint64(hN)|(m.MemSize.Load()-uint64(hN+8)) >= 1<<48 {
		panic(oob{})
	}
	Ou = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(hN))), base.Ui64(xS), base.Ui64(Ot)))
	if Ou != xS {
		goto rt
	}
ru:
	ck = rX
	goto m
rr:
	m.StepsLeft = b - 1
	Fn1321(m, hL)
	a = m.M
	b = m.StepsLeft
	goto rs
az:
	Oq = *(*int64)(unsafe.Add(a, uint64(O)+56))
	*(*uint32)(unsafe.Add(a, uint64(O)+244)) = uint32(Oq)
	Hn = *(*int32)(unsafe.Add(a, uint64(O)+52))
	*(*int32)(unsafe.Add(a, uint64(O)+248)) = Hn & -536870913
	if Hn&536870912 != 0 {
		goto rv
	}
rw:
	Or = *(*int64)(unsafe.Add(a, uint64(a6+352)))
	m.StepsLeft = b - 1
	Xq = m.T0[Or].(func(*base.Module, int64, int64, int64) int32)(m, c, O+244, 0)
	a = m.M
	b = m.StepsLeft
	rX = Xq
	goto cr
rv:
	Xp = *(*int32)(unsafe.Add(a, uint64(O)+232))
	*(*int32)(unsafe.Add(a, uint64(O)+252)) = Xp
	goto rw
rt:
	m.StepsLeft = b - 1
	Fn1324(m, hN)
	a = m.M
	b = m.StepsLeft
	goto ru
k8:
	base.MemoryFill64(m, a7+(hO-hP), int32(0), hP)
	goto k9
la:
	nP = -14
	goto aY
lb:
	nP = -22
	goto aY
ld:
	Ho = -14
	goto le
k2:
	j0 = -95
	goto aq
ap:
	jZ = nQ
	goto aX
aW:
	if !guarded && uint64(eV)|(m.MemSize.Load()-uint64(eV+4)) >= 1<<48 {
		panic(oob{})
	}
	Xw = *(*int32)(unsafe.Add(a, uint64(eV)))
	if Xw != g {
		goto rx
	}
	Hq = 0
ry:
	nQ = Hq
	goto ap
rz:
	m.StepsLeft = b - 1
	OB = Fn8318(m, eV, l3, xY)
	a = m.M
	b = m.StepsLeft
	if OB == 0 {
		goto aW
	}
	jZ = -14
	goto aX
k3:
	xY = *(*int64)(unsafe.Add(a, uint64(pi)))
	if uint64(xY) <= 2147483647 {
		goto rz
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[33]) {
		panic(oob{})
	}
	Xs = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if Xs != 0 {
		nQ = -14
		goto ap
	}
	Xt = 1
	*(*uint8)(unsafe.Add(a, _consts[39])) = uint8(Xt)
	xZ = 0
	m.StepsLeft = b - 1
	Fn322(m, 880341, 57, xZ, xZ)
	a = m.M
	b = m.StepsLeft
	jZ = -14
	goto aX
rx:
	Hq = -22
	goto ry
k4:
	cX = *(*int64)(unsafe.Add(a, uint64(U)+8))
	if 2147483648 <= uint64(cX) {
		goto rA
	}
	if 281474976710656 < uint64(cX) {
		pj = cX
		goto cs
	}
	if uint64(281474976710656-cX) < uint64(l3) {
		pj = cX
		goto cs
	}
	m.StepsLeft = b - 1
	OD = Fn255(m, l3, U+16, cX)
	a = m.M
	b = m.StepsLeft
	pj = OD
cs:
	pk = pj
ct:
	r0 = -14
	if base.I32_wrap_i64(pk) != 0 {
		nR = r0
		goto a8
	}
	if eW != 0 {
		goto rB
	}
rC:
	nR = 0
a8:
	Hu = nR
rD:
	Hv = Hu
	goto k5
rA:
	if !guarded && m.MemSize.Load() < uint64(_consts[33]) {
		panic(oob{})
	}
	Xy = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if Xy != 0 {
		pk = cX
		goto ct
	}
	Xz = 1
	*(*uint8)(unsafe.Add(a, _consts[39])) = uint8(Xz)
	x3 = 0
	m.StepsLeft = b - 1
	Fn322(m, 880341, 57, x3, x3)
	a = m.M
	b = m.StepsLeft
	pk = cX
	goto ct
rB:
	if !guarded && uint64(U+200)|(m.MemSize.Load()-uint64(U+200+4)) >= 1<<48 {
		panic(oob{})
	}
	Ht = *(*int32)(unsafe.Add(a, uint64(U+200)))
	if 536870912 <= uint32(Ht) {
		goto rE
	}
	x5 = l3 + 188
	hR = base.I64_extend_i32_u(Ht) << 2
	if 281474976710656 < uint64(hR) {
		pl = hR
		goto cu
	}
	if uint64(281474976710656-hR) < uint64(x5) {
		pl = hR
		goto cu
	}
	m.StepsLeft = b - 1
	OE = Fn255(m, x5, eW, hR)
	a = m.M
	b = m.StepsLeft
	pl = OE
cu:
	if pl != 0 {
		nR = r0
		goto a8
	}
	goto rC
rE:
	if !guarded && m.MemSize.Load() < uint64(_consts[33]) {
		panic(oob{})
	}
	XA = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if XA != 0 {
		nR = r0
		goto a8
	}
	XB = 1
	*(*uint8)(unsafe.Add(a, _consts[39])) = uint8(XB)
	x4 = 0
	m.StepsLeft = b - 1
	Fn322(m, 880341, 57, x4, x4)
	a = m.M
	b = m.StepsLeft
	Hu = -14
	goto rD
ao:
	j1 = nS
	goto aV
aU:
	if !guarded && uint64(eX)|(m.MemSize.Load()-uint64(eX+4)) >= 1<<48 {
		panic(oob{})
	}
	XG = *(*int32)(unsafe.Add(a, uint64(eX)))
	if XG != g {
		goto rF
	}
	Hx = 0
rG:
	nS = Hx
	goto ao
rH:
	m.StepsLeft = b - 1
	OJ = Fn8318(m, eX, l3, x7)
	a = m.M
	b = m.StepsLeft
	if OJ == 0 {
		goto aU
	}
	j1 = -14
	goto aV
k0:
	x7 = *(*int64)(unsafe.Add(a, uint64(pm)))
	if uint64(x7) <= 2147483647 {
		goto rH
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[33]) {
		panic(oob{})
	}
	XC = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if XC != 0 {
		nS = -14
		goto ao
	}
	XD = 1
	*(*uint8)(unsafe.Add(a, _consts[39])) = uint8(XD)
	x8 = 0
	m.StepsLeft = b - 1
	Fn322(m, 880341, 57, x8, x8)
	a = m.M
	b = m.StepsLeft
	j1 = -14
	goto aV
rF:
	Hx = -22
	goto rG
a9:
	OO = *(*int64)(unsafe.Add(a, uint64(b9+280)))
	m.StepsLeft = b - 1
	HA = m.T0[OO].(func(*base.Module, int64, int64) int32)(m, c, S+16)
	a = m.M
	b = m.StepsLeft
	if HA != 0 {
		ef = HA
		goto G
	}
	cZ = *(*int64)(unsafe.Add(a, uint64(S)+8))
	if 193 <= uint64(cZ) {
		goto rI
	}
	if 281474976710656 < uint64(cZ) {
		pq = cZ
		goto cv
	}
	if uint64(281474976710656-cZ) < uint64(l3) {
		pq = cZ
		goto cv
	}
	m.StepsLeft = b - 1
	OQ = Fn255(m, l3, S+16, cZ)
	a = m.M
	b = m.StepsLeft
	pq = OQ
cv:
	yh = pq
rJ:
	if base.I32_wrap_i64(yh) != 0 {
		goto rK
	}
	HB = 0
rL:
	ef = HB
	goto G
k1:
	if !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+36)) >= 1<<48 {
		panic(oob{})
	}
	XH = int32(*(*uint8)(unsafe.Add(a, uint64(S)+35)))
	if XH&32 == 0 {
		goto a9
	}
	if guarded && uint64(b9) >= m.MaxMem || !guarded && uint64(b9)|(m.MemSize.Load()-uint64(b9+2)) >= 1<<48 {
		panic(oob{})
	}
	XI = int32(*(*uint8)(unsafe.Add(a, uint64(b9)+1)))
	if XI&8 != 0 {
		goto rM
	}
	if !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+188)) >= 1<<48 {
		panic(oob{})
	}
	XJ = *(*int32)(unsafe.Add(a, uint64(S)+184))
	if XJ != 0 {
		ef = -22
		goto G
	}
rM:
	if !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+204)) >= 1<<48 {
		panic(oob{})
	}
	Hy = *(*int32)(unsafe.Add(a, uint64(S)+200))
	if Hy == 0 {
		goto a9
	}
	OK = *(*int64)(unsafe.Add(a, uint64(c+1920)))
	pn = base.I64_extend_i32_u(Hy)
	hS = OK + 8
	Hz = 0
rN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = 3
	ed = Hz
rO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yb = cY & 3
	if yb == 0 {
		goto rP
	}
	if cY&17179869180 == 0 {
		goto ba
	}
	if uint64(cY) < 18446744073709535238 {
		goto ba
	}
	if yb != 2 {
		goto ba
	}
	dG = 0
	eZ = cY
	ee = ed
T:
	if dG != 1030 {
		goto rQ
	}
	pp = 0
rR:
	yf = pp - 1026
	if 4 < uint64(yf) {
		goto cw
	}
	switch base.I32_wrap_i64(yf) - 1 {
	case 0, 1, 2:
		goto cw
	case 3:
		cY = eZ
		ed = ee
		goto rO
	default:
		Hz = ee
		goto rN
	}
rS:
	if pp != 0 {
		goto a9
	}
	ef = -22
	goto G
cx:
	if uint64(eY) < 4097 {
		dG = eY
		eZ = po
		ee = ed
		goto T
	}
	if eY&3 != 2 {
		dG = eY
		eZ = po
		ee = ed
		goto T
	}
	yd = eY
rT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = yd - 2
	if guarded && uint64(cv) >= m.MaxMem || !guarded && uint64(cv)|(m.MemSize.Load()-uint64(cv+1)) >= 1<<48 {
		panic(oob{})
	}
	ye = int64(*(*uint8)(unsafe.Add(a, uint64(cv))))
	hU = int64(uint64(pn) >> (uint(ye) % 64))
	if guarded && uint64(cv+hU&63<<3+40) >= m.MaxMem || !guarded && uint64(cv+hU&63<<3+40)|(m.MemSize.Load()-uint64(cv+hU&63<<3+40+8)) >= 1<<48 {
		panic(oob{})
	}
	ln = *(*int64)(unsafe.Add(a, uint64(cv+hU&63<<3+40)))
	if ye == 0 {
		goto cy
	}
	if uint64(ln) < 4097 {
		goto cy
	}
	if ln&3 == 2 {
		yd = ln
		goto rT
	}
cy:
	dG = ln
	eZ = cv
	ee = base.I32_wrap_i64(hU) & 63
	goto T
rP:
	if cY == 0 {
		goto rU
	}
	hT = cY + base.I64_extend_i32_u(ed)&255<<3 + 40
rV:
	if guarded && uint64(hT) >= m.MaxMem || !guarded && uint64(hT)|(m.MemSize.Load()-uint64(hT+8)) >= 1<<48 {
		panic(oob{})
	}
	OL = *(*int64)(unsafe.Add(a, uint64(hT)))
	po = cY
	eY = OL
	goto cx
rU:
	hT = hS
	goto rV
ba:
	if guarded && uint64(hS) >= m.MaxMem || !guarded && uint64(hS)|(m.MemSize.Load()-uint64(hS+8)) >= 1<<48 {
		panic(oob{})
	}
	dF = *(*int64)(unsafe.Add(a, uint64(hS)))
	if base.B2i32(4097 <= uint64(dF))&base.B2i32(dF&3 == 2) == 0 {
		goto rW
	}
	if guarded && uint64(dF-2) >= m.MaxMem || !guarded && uint64(dF-2)|(m.MemSize.Load()-uint64(dF-2+1)) >= 1<<48 {
		panic(oob{})
	}
	OM = int64(*(*uint8)(unsafe.Add(a, uint64(dF-2))))
	if !(uint64(int64(uint64(pn)>>(uint(OM)%64))) <= 63) {
		dG = 0
		eZ = 1
		ee = ed
		goto T
	}
rX:
	po = 0
	eY = dF
	goto cx
rW:
	yc = 0
	if pn == yc {
		goto rX
	}
	dG = yc
	eZ = 1
	ee = ed
	goto T
cw:
	goto rS
rQ:
	pp = dG
	goto rR
rI:
	OP = m.G0
	yg = 16
	c0 = OP - yg
	m.G0 = c0
	if guarded && uint64(c0) >= m.MaxMem || !guarded && uint64(c0)|(m.MemSize.Load()-uint64(c0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c0)+8)) = cZ
	*(*int32)(unsafe.Add(a, uint64(c0))) = 192
	m.StepsLeft = b - 1
	Fn322(m, 210039, 234, 210052, c0)
	a = m.M
	b = m.StepsLeft
	m.G0 = c0 + yg
	yh = cZ
	goto rJ
rK:
	HB = -14
	goto rL
kZ:
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e))) = 0
	s = 0
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
kQ:
	j2 = -16
	goto an
kT:
	base.MemoryFill64(m, yk+(lr-hV), int32(0), hV)
	goto kU
kV:
	j2 = -14
	goto an
kX:
	HD = 0
	goto kY
kA:
	base.MemoryFill64(m, aF+(lt-hW), int32(0), hW)
	goto kB
kC:
	j3 = -14
	goto ak
F:
	if guarded && uint64(dH+base.I64_extend_i32_s(cl)<<2) >= m.MaxMem || !guarded && uint64(dH+base.I64_extend_i32_s(cl)<<2)|(m.MemSize.Load()-uint64(dH+base.I64_extend_i32_s(cl)<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(dH+base.I64_extend_i32_s(cl)<<2))) = gd
	OY = *(*int64)(unsafe.Add(a, uint64(aF)+8))
	*(*int64)(unsafe.Add(a, uint64(aF)+8)) = OY | yA
	eg = cl + 1
	goto al
kE:
	gd = 3
	goto F
kI:
	gd = 125
	goto F
kG:
	yB = *(*int64)(unsafe.Add(a, uint64(c+1840)))
	if yB == 0 {
		goto am
	}
	if guarded && uint64(bq+544) >= m.MaxMem || !guarded && uint64(bq+544)|(m.MemSize.Load()-uint64(bq+544+8)) >= 1<<48 {
		panic(oob{})
	}
	OW = *(*int64)(unsafe.Add(a, uint64(bq+544)))
	if OW != 0 {
		goto am
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[40]) {
		panic(oob{})
	}
	hX = *(*int64)(unsafe.Add(a, _consts[41]))
	if hX == 0 {
		goto am
	}
	if guarded && uint64(hX) >= m.MaxMem || !guarded && uint64(hX)|(m.MemSize.Load()-uint64(hX+8)) >= 1<<48 {
		panic(oob{})
	}
	yC = *(*int64)(unsafe.Add(a, uint64(hX)))
	if yC == 0 {
		goto am
	}
	m.StepsLeft = b - 1
	XN = m.T0[yC].(func(*base.Module, int64) int32)(m, yB)
	a = m.M
	b = m.StepsLeft
	r1 = XN
	goto kJ
kH:
	gd = 7
	goto F
kF:
	gd = 5
	goto F
kL:
	dI = -1
	goto kM
kN:
	if !guarded && m.MemSize.Load() < uint64(_consts[33]) {
		panic(oob{})
	}
	XP = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if XP != 0 {
		nU = r2
		goto aT
	}
	XQ = 1
	*(*uint8)(unsafe.Add(a, _consts[39])) = uint8(XQ)
	yH = 0
	m.StepsLeft = b - 1
	Fn322(m, 880341, 57, yH, yH)
	a = m.M
	b = m.StepsLeft
	nU = r2
	goto aT
kO:
	HF = 0
	goto kP
km:
	base.MemoryFill64(m, yK+(hY-hZ), int32(0), hZ)
	goto kn
kp:
	if HI != 0 {
		goto rY
	}
	HK = 0
rZ:
	ds = HK
	goto t
rY:
	HK = -22
	goto rZ
kq:
	ds = -12
	goto t
kr:
	m.StepsLeft = b - 1
	Fn1321(m, h0)
	a = m.M
	b = m.StepsLeft
	goto ks
kt:
	m.StepsLeft = b - 1
	Fn1324(m, h1)
	a = m.M
	b = m.StepsLeft
	goto ku
kv:
	HN = -14
	if !guarded && m.MemSize.Load() < uint64(_consts[33]) {
		panic(oob{})
	}
	XR = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if XR != 0 {
		nV = HN
		goto aS
	}
	XS = 1
	*(*uint8)(unsafe.Add(a, _consts[39])) = uint8(XS)
	yT = 0
	m.StepsLeft = b - 1
	Fn322(m, 880341, 57, yT, yT)
	a = m.M
	b = m.StepsLeft
	nV = HN
	goto aS
kw:
	HO = 0
	goto kx
kh:
	base.MemoryFill64(m, yW+(h3-h4), int32(0), h4)
	goto ki
kj:
	eh = -14
	goto E
bN:
	lx = base.I64_extend_i32_u(cH)
	m.StepsLeft = b - 1
	bD = Fn3267(m, lx<<2, 1052096)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(ag)+16)) = bD
	if bD == 0 {
		goto r0
	}
	m.StepsLeft = b - 1
	dt = Fn12666(m, c)
	a = m.M
	b = m.StepsLeft
	if dt < 0 {
		r5 = dt
		pA = bD
		goto cz
	}
	XT = *(*int32)(unsafe.Add(a, uint64(ag)+4))
	if XT == 0 {
		goto r1
	}
	if 536870912 <= uint32(cH) {
		goto r2
	}
	m.StepsLeft = b - 1
	Pg = Fn8318(m, bD, l3+8, base.I64_extend_i32_u(cH<<2))
	a = m.M
	b = m.StepsLeft
	if Pg != 0 {
		goto r3
	}
	if cH == 0 {
		goto r4
	}
	gf = 0
r5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(bD+base.I64_extend_i32_s(gf)<<2) >= m.MaxMem || !guarded && uint64(bD+base.I64_extend_i32_s(gf)<<2)|(m.MemSize.Load()-uint64(bD+base.I64_extend_i32_s(gf)<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	X1 = *(*int32)(unsafe.Add(a, uint64(bD+base.I64_extend_i32_s(gf)<<2)))
	if uint32(dt) <= uint32(X1) {
		goto r6
	}
	HQ = gf + 1
	if cH != HQ {
		gf = HQ
		goto r5
	}
	gg = 0
aA:
	if gg != 0 {
		r5 = gg
		pA = bD
		goto cz
	}
cA:
	X2 = 0
	*(*uint8)(unsafe.Add(a, uint64(ag)+8)) = uint8(X2)
	pz = c + 1920
	Ph = *(*int64)(unsafe.Add(a, uint64(pz)))
	h5 = Ph + 16
	y6 = 0
	Pi = m.G1
	if guarded && uint64(h5) >= m.MaxMem || !guarded && uint64(h5)|(m.MemSize.Load()-uint64(h5+8)) >= 1<<48 {
		panic(oob{})
	}
	Pj = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(h5))), base.Ui64(y6), base.Ui64(Pi)))
	if Pj != y6 {
		goto r7
	}
r8:
	Pk = *(*int64)(unsafe.Add(a, uint64(c1+336)))
	m.StepsLeft = b - 1
	HS = m.T0[Pk].(func(*base.Module, int64, int64, int64) int32)(m, c, ag+8, 0)
	a = m.M
	b = m.StepsLeft
	if HS == 0 {
		goto r9
	}
sa:
	Pl = *(*int64)(unsafe.Add(a, uint64(pz)))
	h6 = Pl + 16
	Pm = 0
	y7 = m.G1
	if guarded && uint64(h6) >= m.MaxMem || !guarded && uint64(h6)|(m.MemSize.Load()-uint64(h6+8)) >= 1<<48 {
		panic(oob{})
	}
	Pn = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(h6))), base.Ui64(y7), base.Ui64(Pm)))
	if Pn != y7 {
		goto sb
	}
sc:
	Po = *(*int64)(unsafe.Add(a, uint64(ag)+16))
	r5 = HS
	pA = Po
cz:
	m.StepsLeft = b - 1
	Fn3244(m, pA)
	a = m.M
	b = m.StepsLeft
	eh = r5
	goto E
r0:
	eh = -12
	goto E
r1:
	y1 = lx & 3
	if 4 <= uint32(cH) {
		goto sd
	}
	py = V
se:
	y3 = y1
	e2 = bD + py<<2
	r4 = base.I32_wrap_i64(py)
sf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	XY = base.I32_rem_u_s(r4, dt)
	if guarded && uint64(e2) >= m.MaxMem || !guarded && uint64(e2)|(m.MemSize.Load()-uint64(e2+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e2))) = XY
	y4 = y3 - 1
	if y4 != 0 {
		y3 = y4
		e2 = e2 + 4
		r4 = r4 + 1
		goto sf
	}
	goto cA
sd:
	px = V
	ge = 3
sg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = px + bD
	XU = base.I32_rem_u_s(ge, dt)
	if guarded && uint64(aG+12) >= m.MaxMem || !guarded && uint64(aG+12)|(m.MemSize.Load()-uint64(aG+12+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aG+12))) = XU
	XV = base.I32_rem_u_s(ge-1, dt)
	if guarded && uint64(aG+8) >= m.MaxMem || !guarded && uint64(aG+8)|(m.MemSize.Load()-uint64(aG+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aG+8))) = XV
	XW = base.I32_rem_u_s(ge-2, dt)
	if guarded && uint64(aG+4) >= m.MaxMem || !guarded && uint64(aG+4)|(m.MemSize.Load()-uint64(aG+4+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aG+4))) = XW
	XX = base.I32_rem_u_s(ge-3, dt)
	if guarded && uint64(aG) >= m.MaxMem || !guarded && uint64(aG)|(m.MemSize.Load()-uint64(aG+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aG))) = XX
	y2 = px + 16
	if lx<<2&17179869168 != y2 {
		px = y2
		ge = ge + 4
		goto sg
	}
	if y1 == 0 {
		goto cA
	}
	py = lx & 4294967292
	goto se
cB:
	gg = HR
	goto aA
r2:
	if !guarded && m.MemSize.Load() < uint64(_consts[33]) {
		panic(oob{})
	}
	XZ = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if XZ != 0 {
		HR = -14
		goto cB
	}
	X0 = 1
	*(*uint8)(unsafe.Add(a, _consts[39])) = uint8(X0)
	y5 = 0
	m.StepsLeft = b - 1
	Fn322(m, 880341, 57, y5, y5)
	a = m.M
	b = m.StepsLeft
	gg = -14
	goto aA
r3:
	gg = -14
	goto aA
r4:
	gg = 0
	goto aA
r6:
	HR = -22
	goto cB
r7:
	m.StepsLeft = b - 1
	Fn1321(m, h5)
	a = m.M
	b = m.StepsLeft
	goto r8
r9:
	ly = *(*int64)(unsafe.Add(a, uint64(pz)))
	X3 = *(*int32)(unsafe.Add(a, uint64(ag)+12))
	X4 = *(*int32)(unsafe.Add(a, uint64(ag)+4))
	if X4 != 0 {
		goto sh
	}
	HT = 0
si:
	if guarded && uint64(ly+40) >= m.MaxMem || !guarded && uint64(ly+40)|(m.MemSize.Load()-uint64(ly+40+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(ly+40))) = HT
	goto sa
sh:
	HT = X3
	goto si
sb:
	m.StepsLeft = b - 1
	Fn1324(m, h6)
	a = m.M
	b = m.StepsLeft
	goto sc
j0:
	m.StepsLeft = b - 1
	HV = m.T0[y8].(func(*base.Module, int64) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint64(K)+28)) = HV
	r6 = HV
	goto j1
j2:
	m.StepsLeft = b - 1
	HW = m.T0[y9].(func(*base.Module, int64) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint64(K)+40)) = HW
	r7 = HW
	goto j3
j6:
	base.MemoryFill64(m, K+(pB-h8), int32(0), h8)
	goto j7
j8:
	bP = -14
	goto k
j9:
	bP = -22
	goto k
ka:
	bP = -22
	goto k
kb:
	bP = -22
	goto k
kc:
	if !guarded && uint64(ak+360)|(m.MemSize.Load()-uint64(ak+360+8)) >= 1<<48 {
		panic(oob{})
	}
	Pq = *(*int64)(unsafe.Add(a, uint64(ak+360)))
	if Pq == 0 {
		bP = HU
		goto k
	}
	goto kd
bM:
	if j4 != 0 {
		goto sj
	}
sk:
	r8 = nW << 2
	HX = r8 + j4
	e3 = base.I64_extend_i32_u(HX)
	m.StepsLeft = b - 1
	h9 = Fn3267(m, e3, 1052096)
	a = m.M
	b = m.StepsLeft
	if h9 == 0 {
		goto sl
	}
	if nW != 0 {
		goto sm
	}
sn:
	if j4 != 0 {
		goto so
	}
sp:
	zf = c + 1920
	Ps = *(*int64)(unsafe.Add(a, uint64(zf)))
	ia = Ps + 16
	zg = 0
	Pt = m.G1
	if guarded && uint64(ia) >= m.MaxMem || !guarded && uint64(ia)|(m.MemSize.Load()-uint64(ia+8)) >= 1<<48 {
		panic(oob{})
	}
	Pu = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(ia))), base.Ui64(zg), base.Ui64(Pt)))
	if Pu != zg {
		goto sq
	}
sr:
	HY = *(*int32)(unsafe.Add(a, uint64(K)+4))
	if HY != 0 {
		goto ss
	}
	lA = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(lA+328) >= m.MaxMem || !guarded && uint64(lA+328)|(m.MemSize.Load()-uint64(lA+328+8)) >= 1<<48 {
		panic(oob{})
	}
	PA = *(*int64)(unsafe.Add(a, uint64(lA+328)))
	m.StepsLeft = b - 1
	H0 = m.T0[PA].(func(*base.Module, int64, int64) int32)(m, c, h7+-40)
	a = m.M
	b = m.StepsLeft
	if H0 != 0 {
		du = H0
		goto z
	}
st:
	j5 = -14
	zq = l3 + 16
	zr = 1
	if 281474976710655 < uint64(zq) {
		zs = zr
		goto su
	}
	m.StepsLeft = b - 1
	PB = Fn255(m, zq, h7+-40, zr)
	a = m.M
	b = m.StepsLeft
	zs = PB
su:
	if zs != 0 {
		du = j5
		goto z
	}
	zt = l3 + 17
	zu = 1
	if 281474976710655 < uint64(zt) {
		zv = zu
		goto sv
	}
	m.StepsLeft = b - 1
	PC = Fn255(m, zt, h7+-3, zu)
	a = m.M
	b = m.StepsLeft
	zv = PC
sv:
	if zv != 0 {
		du = j5
		goto z
	}
	zw = l3 + 12
	zx = 4
	if 281474976710652 < uint64(zw) {
		zy = zx
		goto sw
	}
	m.StepsLeft = b - 1
	PD = Fn255(m, zw, h7+-24, zx)
	a = m.M
	b = m.StepsLeft
	zy = PD
sw:
	if zy != 0 {
		du = j5
		goto z
	}
	if HX < 0 {
		goto sx
	}
	zA = l3 + 24
	if 281474976710656 < uint64(e3) {
		pE = e3
		goto cC
	}
	if uint64(281474976710656-e3) < uint64(zA) {
		pE = e3
		goto cC
	}
	m.StepsLeft = b - 1
	PE = Fn255(m, zA, h9, e3)
	a = m.M
	b = m.StepsLeft
	pE = PE
cC:
	if pE == 0 {
		goto sy
	}
	H1 = -14
sz:
	du = H1
z:
	PF = *(*int64)(unsafe.Add(a, uint64(c+1920)))
	ie = PF + 16
	PG = 0
	zB = m.G1
	if guarded && uint64(ie) >= m.MaxMem || !guarded && uint64(ie)|(m.MemSize.Load()-uint64(ie+8)) >= 1<<48 {
		panic(oob{})
	}
	PH = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(ie))), base.Ui64(zB), base.Ui64(PG)))
	if PH != zB {
		goto sA
	}
sB:
	m.StepsLeft = b - 1
	Fn3244(m, h9)
	a = m.M
	b = m.StepsLeft
	bP = du
	goto k
sj:
	if r7 != j4 {
		bP = -22
		goto k
	}
	goto sk
sl:
	bP = -12
	goto k
sm:
	*(*int64)(unsafe.Add(a, uint64(K)+32)) = h9
	goto sn
so:
	*(*int64)(unsafe.Add(a, uint64(K)+48)) = h9 + base.I64_extend_i32_u(r8)
	goto sp
sq:
	m.StepsLeft = b - 1
	Fn1321(m, ia)
	a = m.M
	b = m.StepsLeft
	goto sr
ss:
	Pv = *(*int64)(unsafe.Add(a, uint64(zf)))
	pC = base.I64_extend_i32_u(HY)
	ib = Pv + 8
	HZ = 0
sC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = 3
	ei = HZ
sD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zh = c2 & 3
	if zh == 0 {
		goto sE
	}
	if c2&17179869180 == 0 {
		goto bb
	}
	if uint64(c2) < 18446744073709535238 {
		goto bb
	}
	if zh != 2 {
		goto bb
	}
	dL = 0
	e5 = c2
	ej = ei
U:
	if dL != 1030 {
		goto sF
	}
	ah = 0
sG:
	zl = ah - 1026
	if 4 < uint64(zl) {
		goto cD
	}
	switch base.I32_wrap_i64(zl) - 1 {
	case 0, 1, 2:
		goto cD
	case 3:
		c2 = e5
		ei = ej
		goto sD
	default:
		HZ = ej
		goto sC
	}
sH:
	if ah == 0 {
		goto sI
	}
	zm = *(*int64)(unsafe.Add(a, uint64(K)+32))
	if zm == 0 {
		goto cE
	}
	zn = base.I64_extend_i32_u(r8)
	if zn == 0 {
		goto cE
	}
	if guarded && uint64(ah+12) >= m.MaxMem || !guarded && uint64(ah+12)|(m.MemSize.Load()-uint64(ah+12+2)) >= 1<<48 {
		panic(oob{})
	}
	Py = int64(*(*uint16)(unsafe.Add(a, uint64(ah+12))))
	base.MemoryCopy64(m, zm, ah+(Py+3)&131068+24, zn)
cE:
	if guarded && uint64(ak) >= m.MaxMem || !guarded && uint64(ak)|(m.MemSize.Load()-uint64(ak+2)) >= 1<<48 {
		panic(oob{})
	}
	X9 = int32(*(*uint8)(unsafe.Add(a, uint64(ak)+1)))
	if X9&4 == 0 {
		goto sJ
	}
	zo = *(*int64)(unsafe.Add(a, uint64(K)+48))
	if zo == 0 {
		goto cF
	}
	zp = base.I64_extend_i32_u(j4)
	if zp == 0 {
		goto cF
	}
	if guarded && uint64(ah+20) >= m.MaxMem || !guarded && uint64(ah+20)|(m.MemSize.Load()-uint64(ah+20+4)) >= 1<<48 {
		panic(oob{})
	}
	Pz = int64(*(*uint32)(unsafe.Add(a, uint64(ah+20))))
	base.MemoryCopy64(m, zo, ah+Pz+24, zp)
cF:
	if guarded && uint64(ah+14) >= m.MaxMem || !guarded && uint64(ah+14)|(m.MemSize.Load()-uint64(ah+14+1)) >= 1<<48 {
		panic(oob{})
	}
	Ya = int32(*(*uint8)(unsafe.Add(a, uint64(ah+14))))
	*(*uint8)(unsafe.Add(a, uint64(K)+24)) = uint8(Ya)
sK:
	if guarded && uint64(ah+15) >= m.MaxMem || !guarded && uint64(ah+15)|(m.MemSize.Load()-uint64(ah+15+1)) >= 1<<48 {
		panic(oob{})
	}
	Yb = int32(*(*uint8)(unsafe.Add(a, uint64(ah+15))))
	*(*uint8)(unsafe.Add(a, uint64(K)+61)) = uint8(Yb)
	goto st
cG:
	if uint64(e4) < 4097 {
		dL = e4
		e5 = pD
		ej = ei
		goto U
	}
	if e4&3 != 2 {
		dL = e4
		e5 = pD
		ej = ei
		goto U
	}
	zj = e4
sL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = zj - 2
	if guarded && uint64(cy) >= m.MaxMem || !guarded && uint64(cy)|(m.MemSize.Load()-uint64(cy+1)) >= 1<<48 {
		panic(oob{})
	}
	zk = int64(*(*uint8)(unsafe.Add(a, uint64(cy))))
	id = int64(uint64(pC) >> (uint(zk) % 64))
	if guarded && uint64(cy+id&63<<3+40) >= m.MaxMem || !guarded && uint64(cy+id&63<<3+40)|(m.MemSize.Load()-uint64(cy+id&63<<3+40+8)) >= 1<<48 {
		panic(oob{})
	}
	lz = *(*int64)(unsafe.Add(a, uint64(cy+id&63<<3+40)))
	if zk == 0 {
		goto cH
	}
	if uint64(lz) < 4097 {
		goto cH
	}
	if lz&3 == 2 {
		zj = lz
		goto sL
	}
cH:
	dL = lz
	e5 = cy
	ej = base.I32_wrap_i64(id) & 63
	goto U
sE:
	if c2 == 0 {
		goto sM
	}
	ic = c2 + base.I64_extend_i32_u(ei)&255<<3 + 40
sN:
	if guarded && uint64(ic) >= m.MaxMem || !guarded && uint64(ic)|(m.MemSize.Load()-uint64(ic+8)) >= 1<<48 {
		panic(oob{})
	}
	Pw = *(*int64)(unsafe.Add(a, uint64(ic)))
	pD = c2
	e4 = Pw
	goto cG
sM:
	ic = ib
	goto sN
bb:
	if guarded && uint64(ib) >= m.MaxMem || !guarded && uint64(ib)|(m.MemSize.Load()-uint64(ib+8)) >= 1<<48 {
		panic(oob{})
	}
	dK = *(*int64)(unsafe.Add(a, uint64(ib)))
	if base.B2i32(4097 <= uint64(dK))&base.B2i32(dK&3 == 2) == 0 {
		goto sO
	}
	if guarded && uint64(dK-2) >= m.MaxMem || !guarded && uint64(dK-2)|(m.MemSize.Load()-uint64(dK-2+1)) >= 1<<48 {
		panic(oob{})
	}
	Px = int64(*(*uint8)(unsafe.Add(a, uint64(dK-2))))
	if !(uint64(int64(uint64(pC)>>(uint(Px)%64))) <= 63) {
		dL = 0
		e5 = 1
		ej = ei
		goto U
	}
sP:
	pD = 0
	e4 = dK
	goto cG
sO:
	zi = 0
	if pC == zi {
		goto sP
	}
	dL = zi
	e5 = 1
	ej = ei
	goto U
cD:
	goto sH
sF:
	ah = dL
	goto sG
sI:
	du = -2
	goto z
sJ:
	*(*int32)(unsafe.Add(a, uint64(K)+40)) = 0
	goto sK
sx:
	if !guarded && m.MemSize.Load() < uint64(_consts[33]) {
		panic(oob{})
	}
	Yc = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if Yc != 0 {
		du = j5
		goto z
	}
	Yd = 1
	*(*uint8)(unsafe.Add(a, _consts[39])) = uint8(Yd)
	zz = 0
	m.StepsLeft = b - 1
	Fn322(m, 880341, 57, zz, zz)
	a = m.M
	b = m.StepsLeft
	du = j5
	goto z
sy:
	H1 = 0
	goto sz
sA:
	m.StepsLeft = b - 1
	Fn1324(m, ie)
	a = m.M
	b = m.StepsLeft
	goto sB
jQ:
	aP = -95
	goto c
jR:
	m.StepsLeft = b - 1
	Ye = m.T0[zC].(func(*base.Module, int64) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	aO = Ye
	goto jS
jT:
	m.StepsLeft = b - 1
	Yf = m.T0[zD].(func(*base.Module, int64) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	dv = Yf
	goto jU
jX:
	base.MemoryFill64(m, zE+(pF-ig), int32(0), ig)
	goto jY
jZ:
	aP = -14
	goto c
bL:
	j7 = int32(*(*int8)(unsafe.Add(a, uint64(n)+49)))
	if uint32((j7-3)&255) < 252 {
		aP = ek
		goto c
	}
	if j7 == -1 {
		goto sQ
	}
	if guarded && uint64(B) >= m.MaxMem || !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+2)) >= 1<<48 {
		panic(oob{})
	}
	Yj = int32(*(*uint16)(unsafe.Add(a, uint64(B))))
	if j7&(Yj^65535) != 0 {
		aP = -95
		goto c
	}
sQ:
	r9 = *(*int32)(unsafe.Add(a, uint64(n)+40))
	if base.B2i32(2 <= uint32(r9+1))&base.B2i32(r9 != aO) != 0 {
		aP = ek
		goto c
	}
	nX = *(*int32)(unsafe.Add(a, uint64(n)+44))
	if nX != dv {
		goto sR
	}
	H2 = 0
sS:
	if H2 != 0 {
		aP = ek
		goto c
	}
	H3 = int32(*(*uint8)(unsafe.Add(a, uint64(n)+48)))
	if j7 != -1 {
		goto aB
	}
	if j6 == -1 {
		goto aB
	}
	if r9 != -1 {
		goto aB
	}
	if nX != 0 {
		goto aB
	}
	if H3 == 0 {
		aP = ek
		goto c
	}
aB:
	if j6 == 0 {
		goto cI
	}
	if guarded && uint64(B) >= m.MaxMem || !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+2)) >= 1<<48 {
		panic(oob{})
	}
	Yk = int32(*(*uint8)(unsafe.Add(a, uint64(B)+1)))
	if Yk&4 != 0 {
		goto cI
	}
	if 0 < j7 {
		goto sT
	}
	if nX != 0 {
		goto sU
	}
	if H3 != 0 {
		aP = -95
		goto c
	}
cI:
	sa = aO << 2
	m.StepsLeft = b - 1
	br = Fn3267(m, base.I64_extend_i32_u(dv+sa), 1052096)
	a = m.M
	b = m.StepsLeft
	if br == 0 {
		goto sV
	}
	m.StepsLeft = b - 1
	dw = Fn12666(m, c)
	a = m.M
	b = m.StepsLeft
	if dw < 0 {
		gp = dw
		goto K
	}
	gh = *(*int32)(unsafe.Add(a, uint64(n)+40))
	if uint32(gh-1) <= 4294967293 {
		goto sW
	}
	j8 = 0
	if gh != 0 {
		gl = j8
		goto V
	}
	Yo = *(*int32)(unsafe.Add(a, uint64(n)+36))
	if Yo == 0 {
		goto sX
	}
	Yu = 1
	*(*uint8)(unsafe.Add(a, uint64(n)+92)) = uint8(Yu)
	gl = j8
V:
	sc = *(*int32)(unsafe.Add(a, uint64(n)+44))
	if sc != 0 {
		goto sY
	}
sZ:
	zS = c + 1920
	PM = *(*int64)(unsafe.Add(a, uint64(zS)))
	ih = PM + 16
	zT = 0
	PN = m.G1
	if guarded && uint64(ih) >= m.MaxMem || !guarded && uint64(ih)|(m.MemSize.Load()-uint64(ih+8)) >= 1<<48 {
		panic(oob{})
	}
	PO = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(ih))), base.Ui64(zT), base.Ui64(PN)))
	if PO != zT {
		goto s0
	}
s1:
	H7 = int32(*(*uint8)(unsafe.Add(a, uint64(n)+49)))
	zU = m.G0
	cA = zU - 16
	m.G0 = cA
	if uint32(H7-1) <= 253 {
		goto s2
	}
s3:
	sd = 0
s4:
	m.G0 = cA + 16
	if sd != 0 {
		by = sd
		goto f
	}
	Ia = *(*int32)(unsafe.Add(a, uint64(n)+36))
	if Ia == 0 {
		goto cJ
	}
	Yy = int32(*(*uint8)(unsafe.Add(a, uint64(n)+92)))
	if Yy == 0 {
		goto cJ
	}
	Ib = 0
	PQ = m.G0
	aA = PQ - 192
	m.G0 = aA
	ii = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(ii+272) >= m.MaxMem || !guarded && uint64(ii+272)|(m.MemSize.Load()-uint64(ii+272+8)) >= 1<<48 {
		panic(oob{})
	}
	zW = *(*int64)(unsafe.Add(a, uint64(ii+272)))
	if zW == 0 {
		gm = Ib
		goto aC
	}
	base.MemoryFill64(m, aA, int32(0), int64(192))
	if guarded && uint64(aA) >= m.MaxMem || !guarded && uint64(aA)|(m.MemSize.Load()-uint64(aA+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aA))) = 46
	m.StepsLeft = b - 1
	Ic = m.T0[zW].(func(*base.Module, int64, int64, int64) int32)(m, c, aA, 0)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(aA)|(m.MemSize.Load()-uint64(aA+188)) >= 1<<48 {
		panic(oob{})
	}
	Yz = *(*int32)(unsafe.Add(a, uint64(aA)+184))
	if Ic != 0 {
		goto s5
	}
	ka = Yz
s6:
	if ka == 0 {
		gm = Ib
		goto aC
	}
	if ka < 0 {
		goto s7
	}
	zX = base.I64_extend_i32_u(ka)
	m.StepsLeft = b - 1
	bE = Fn3277(m, zX<<2+192, 3520, -1)
	a = m.M
	b = m.StepsLeft
	if bE == 0 {
		goto s8
	}
	if guarded && uint64(bE) >= m.MaxMem || !guarded && uint64(bE)|(m.MemSize.Load()-uint64(bE+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(bE))) = 48
	if !guarded && uint64(bE+184)|(m.MemSize.Load()-uint64(bE+184+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(bE+184))) = ka
	zY = bE + 188
	zZ = ii + 272
	PR = *(*int64)(unsafe.Add(a, uint64(zZ)))
	m.StepsLeft = b - 1
	Id = m.T0[PR].(func(*base.Module, int64, int64, int64) int32)(m, c, bE, zY)
	a = m.M
	b = m.StepsLeft
	if Id != 0 {
		nZ = Id
		goto bc
	}
	z0 = zX
	e9 = zY
s9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	base.MemoryFill64(m, aA, int32(0), int64(192))
	*(*int32)(unsafe.Add(a, uint64(aA))) = 47
	if guarded && uint64(e9) >= m.MaxMem || !guarded && uint64(e9)|(m.MemSize.Load()-uint64(e9+4)) >= 1<<48 {
		panic(oob{})
	}
	YA = *(*int32)(unsafe.Add(a, uint64(e9)))
	*(*int32)(unsafe.Add(a, uint64(aA)+176)) = YA
	PS = *(*int64)(unsafe.Add(a, uint64(zZ)))
	m.StepsLeft = b - 1
	Ie = m.T0[PS].(func(*base.Module, int64, int64, int64) int32)(m, c, aA, 0)
	a = m.M
	b = m.StepsLeft
	if Ie != 0 {
		nZ = Ie
		goto bc
	}
	YB = int32(*(*uint8)(unsafe.Add(a, uint64(aA)+19)))
	if YB&32 == 0 {
		goto cK
	}
	YC = *(*int32)(unsafe.Add(a, uint64(aA)+184))
	if YC != Ia {
		goto cK
	}
	nZ = -16
bc:
	m.StepsLeft = b - 1
	Fn3244(m, bE)
	a = m.M
	b = m.StepsLeft
	gm = nZ
aC:
	m.G0 = aA + 192
	if gm != 0 {
		by = gm
		goto f
	}
cJ:
	if j6 == -1 {
		goto ta
	}
	IB = *(*int32)(unsafe.Add(a, uint64(n)+36))
	if IB == 0 {
		goto tb
	}
	P9 = *(*int64)(unsafe.Add(a, uint64(c+1920)))
	pP = base.I64_extend_i32_u(IB)
	ir = P9 + 8
	IC = 0
tc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = 3
	em = IC
td:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ak = c5 & 3
	if Ak == 0 {
		goto te
	}
	if c5&17179869180 == 0 {
		goto bd
	}
	if uint64(c5) < 18446744073709535238 {
		goto bd
	}
	if Ak != 2 {
		goto bd
	}
	dQ = 0
	fe = c5
	en = em
W:
	if dQ != 1030 {
		goto tf
	}
	cb = 0
tg:
	Ao = cb - 1026
	if 4 < uint64(Ao) {
		goto cL
	}
	switch base.I32_wrap_i64(Ao) - 1 {
	case 0, 1, 2:
		goto cL
	case 3:
		c5 = fe
		em = en
		goto td
	default:
		IC = en
		goto tc
	}
sR:
	H2 = nX
	goto sS
sT:
	aP = -95
	goto c
sU:
	aP = -95
	goto c
sV:
	aP = -12
	goto c
K:
	m.StepsLeft = b - 1
	Fn3244(m, br)
	a = m.M
	b = m.StepsLeft
	aP = gp
	goto c
sW:
	*(*int32)(unsafe.Add(a, uint64(n)+60)) = aO
	*(*int64)(unsafe.Add(a, uint64(n)+64)) = br
	if 536870912 <= uint32(gh) {
		goto th
	}
	m.StepsLeft = b - 1
	PL = Fn8318(m, br, l3+24, base.I64_extend_i32_u(gh<<2))
	a = m.M
	b = m.StepsLeft
	if PL != 0 {
		goto ti
	}
	if gh == 0 {
		goto tj
	}
	gi = 0
tk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(br+base.I64_extend_i32_s(gi)<<2) >= m.MaxMem || !guarded && uint64(br+base.I64_extend_i32_s(gi)<<2)|(m.MemSize.Load()-uint64(br+base.I64_extend_i32_s(gi)<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	Yn = *(*int32)(unsafe.Add(a, uint64(br+base.I64_extend_i32_s(gi)<<2)))
	if uint32(dw) <= uint32(Yn) {
		goto tl
	}
	H4 = gi + 1
	if gh != H4 {
		gi = H4
		goto tk
	}
	gj = 0
aD:
	if gj == 0 {
		gl = sa
		goto V
	}
	gp = gj
	goto K
cM:
	gj = H5
	goto aD
th:
	if !guarded && m.MemSize.Load() < uint64(_consts[33]) {
		panic(oob{})
	}
	Yl = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if Yl != 0 {
		H5 = -14
		goto cM
	}
	Ym = 1
	*(*uint8)(unsafe.Add(a, _consts[39])) = uint8(Ym)
	zI = 0
	m.StepsLeft = b - 1
	Fn322(m, 880341, 57, zI, zI)
	a = m.M
	b = m.StepsLeft
	gj = -14
	goto aD
ti:
	gj = -14
	goto aD
tj:
	gj = 0
	goto aD
tl:
	H5 = -22
	goto cM
sX:
	*(*int32)(unsafe.Add(a, uint64(n)+60)) = aO
	*(*int64)(unsafe.Add(a, uint64(n)+64)) = br
	if aO == 0 {
		gl = j8
		goto V
	}
	pG = base.I64_extend_i32_u(aO)
	zJ = pG & 3
	if 4 <= uint32(aO) {
		goto tm
	}
	pI = V
tn:
	sb = base.I32_wrap_i64(pI)
	zL = zJ
	e6 = br + pI<<2
to:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Yt = base.I32_rem_u_s(sb, dw)
	if guarded && uint64(e6) >= m.MaxMem || !guarded && uint64(e6)|(m.MemSize.Load()-uint64(e6+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e6))) = Yt
	zM = zL - 1
	if zM != 0 {
		sb = sb + 1
		zL = zM
		e6 = e6 + 4
		goto to
	}
	gl = j8
	goto V
tm:
	gk = 3
	pH = V
tp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = br + pH
	Yp = base.I32_rem_u_s(gk, dw)
	if guarded && uint64(aH+12) >= m.MaxMem || !guarded && uint64(aH+12)|(m.MemSize.Load()-uint64(aH+12+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aH+12))) = Yp
	Yq = base.I32_rem_u_s(gk-1, dw)
	if guarded && uint64(aH+8) >= m.MaxMem || !guarded && uint64(aH+8)|(m.MemSize.Load()-uint64(aH+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aH+8))) = Yq
	Yr = base.I32_rem_u_s(gk-2, dw)
	if guarded && uint64(aH+4) >= m.MaxMem || !guarded && uint64(aH+4)|(m.MemSize.Load()-uint64(aH+4+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aH+4))) = Yr
	Ys = base.I32_rem_u_s(gk-3, dw)
	if guarded && uint64(aH) >= m.MaxMem || !guarded && uint64(aH)|(m.MemSize.Load()-uint64(aH+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aH))) = Ys
	zK = pH + 16
	if pG<<2&17179869168 != zK {
		gk = gk + 4
		pH = zK
		goto tp
	}
	if zJ == 0 {
		gl = j8
		goto V
	}
	pI = pG & 4294967292
	goto tn
sY:
	*(*int32)(unsafe.Add(a, uint64(n)+72)) = dv
	pJ = br + base.I64_extend_i32_u(sa)
	*(*int64)(unsafe.Add(a, uint64(n)+80)) = pJ
	if sc < 0 {
		goto tq
	}
	zO = l3 + base.I64_extend_i32_u(gl) + 24
	e7 = base.I64_extend_i32_u(sc)
	if 281474976710656 < uint64(e7) {
		e8 = e7
		goto cN
	}
	if uint64(281474976710656-e7) < uint64(zO) {
		e8 = e7
		goto cN
	}
	zP = 0
	m.StepsLeft = b - 1
	zQ = Fn254(m, pJ, zO, e7)
	a = m.M
	b = m.StepsLeft
	if zQ == zP {
		zR = zP
		goto tr
	}
	e8 = zQ
cN:
	if e8 != 0 {
		goto ts
	}
tt:
	zR = e8
tr:
	if zR != 0 {
		gp = -14
		goto K
	}
	goto sZ
tq:
	H6 = -14
	if !guarded && m.MemSize.Load() < uint64(_consts[33]) {
		panic(oob{})
	}
	Yv = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if Yv != 0 {
		gp = H6
		goto K
	}
	Yw = 1
	*(*uint8)(unsafe.Add(a, _consts[39])) = uint8(Yw)
	zN = 0
	m.StepsLeft = b - 1
	Fn322(m, 880341, 57, zN, zN)
	a = m.M
	b = m.StepsLeft
	gp = H6
	goto K
ts:
	base.MemoryFill64(m, pJ+(e7-e8), int32(0), e8)
	goto tt
s0:
	m.StepsLeft = b - 1
	Fn1321(m, ih)
	a = m.M
	b = m.StepsLeft
	goto s1
s2:
	lB = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded {
		if uint64(zU)+uint64(_consts[10]) >= m.MaxMem {
			panic(oob{})
		}
	}
	j9 = 0
tu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H8 = 0
	if !guarded && uint64(cA)|(m.MemSize.Load()-uint64(cA+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(cA)+12)) = H8
	*(*int32)(unsafe.Add(a, uint64(cA)+8)) = j9
	*(*int32)(unsafe.Add(a, uint64(cA)+4)) = H8
	if 30 < uint32(j9) {
		goto aE
	}
	if int32(1)<<(uint(j9)%32)&2147426302 == 0 {
		goto aE
	}
	if guarded && uint64(lB+344) >= m.MaxMem || !guarded && uint64(lB+344)|(m.MemSize.Load()-uint64(lB+344+8)) >= 1<<48 {
		panic(oob{})
	}
	PP = *(*int64)(unsafe.Add(a, uint64(lB+344)))
	m.StepsLeft = b - 1
	Yx = m.T0[PP].(func(*base.Module, int64, int64) int32)(m, c, cA+4)
	a = m.M
	b = m.StepsLeft
	if Yx != 0 {
		goto aE
	}
	if H7&3 == 0 {
		goto aE
	}
	zV = int64(*(*uint32)(unsafe.Add(a, uint64(cA)+4)))
	nY = base.I32_wrap_i64(zV)
	if base.B2i32((int32(uint32(nY)>>6)^int32(uint32(nY)>>7)|(int32(uint32(nY)>>4)^int32(uint32(nY)>>5)))&1 == 0)&base.B2i32(zV&-241 == 0) == 0 {
		sd = -22
		goto s4
	}
aE:
	H9 = j9 + 1
	if H9 != 31 {
		j9 = H9
		goto tu
	}
	goto s3
f:
	Ql = *(*int64)(unsafe.Add(a, uint64(zS)))
	ix = Ql + 16
	Qm = 0
	AF = m.G1
	if guarded && uint64(ix) >= m.MaxMem || !guarded && uint64(ix)|(m.MemSize.Load()-uint64(ix+8)) >= 1<<48 {
		panic(oob{})
	}
	Qn = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(ix))), base.Ui64(AF), base.Ui64(Qm)))
	if Qn != AF {
		goto tv
	}
tw:
	gp = by
	goto K
s5:
	ka = Ic
	goto s6
s7:
	gm = -22
	goto aC
s8:
	gm = -12
	goto aC
tx:
	nZ = 0
	goto bc
cK:
	z1 = z0 - 1
	if z1 != 0 {
		z0 = z1
		e9 = e9 + 4
		goto s9
	}
	goto tx
cO:
	dS = *(*int64)(unsafe.Add(a, uint64(c+1920)))
	Qj = int64(*(*uint32)(unsafe.Add(a, uint64(n)+36)))
	iw = 0
	AE = m.G0
	bs = AE + -64
	m.G0 = bs
	m.StepsLeft = b - 1
	Fn1364(m, dS)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(bs) >= m.MaxMem || !guarded && uint64(bs)|(m.MemSize.Load()-uint64(bs+64)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bs)+56)) = iw
	*(*int64)(unsafe.Add(a, uint64(bs)+48)) = iw
	*(*int64)(unsafe.Add(a, uint64(bs)+40)) = iw
	*(*int64)(unsafe.Add(a, uint64(bs)+32)) = 3
	*(*int64)(unsafe.Add(a, uint64(bs)+24)) = iw
	*(*int64)(unsafe.Add(a, uint64(bs)+16)) = Qj
	*(*int64)(unsafe.Add(a, uint64(bs)+8)) = dS
	m.StepsLeft = b - 1
	Qk = Fn15911(m, AE+-56, iw)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(dS) >= m.MaxMem || !guarded && uint64(dS)|(m.MemSize.Load()-uint64(dS+2)) >= 1<<48 {
		panic(oob{})
	}
	Zq = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(dS)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[42]) {
		panic(oob{})
	}
	Zr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[43]))))
	if Zr != 0 {
		goto ty
	}
tz:
	m.G0 = bs - -64
	m.StepsLeft = b - 1
	Fn3244(m, AD)
	a = m.M
	b = m.StepsLeft
	by = IL
	goto f
r:
	pU = 4
	Ap = l3 + pU
	if 281474976710652 < uint64(Ap) {
		Aq = pU
		goto tA
	}
	m.StepsLeft = b - 1
	Qf = Fn255(m, Ap, c6, pU)
	a = m.M
	b = m.StepsLeft
	Aq = Qf
tA:
	Zd = *(*int32)(unsafe.Add(a, uint64(n)+88))
	if Zd != 0 {
		goto cP
	}
	IG = *(*int32)(unsafe.Add(a, uint64(n)+40))
	switch IG + 1 {
	case 0:
		goto cP
	case 1:
		IH = IG
		goto tB
	default:
	}
	IH = aO
tB:
	lR = *(*int64)(unsafe.Add(a, uint64(c+1920)))
	if guarded && uint64(lR+40) >= m.MaxMem || !guarded && uint64(lR+40)|(m.MemSize.Load()-uint64(lR+40+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(lR+40))) = IH
cP:
	if Aq == 0 {
		goto tC
	}
	kb = -14
tD:
	Ze = int32(*(*uint8)(unsafe.Add(a, uint64(n)+92)))
	if Ze != 0 {
		goto tE
	}
	if z == 0 {
		by = kb
		goto f
	}
	Qh = *(*int64)(unsafe.Add(a, uint64(n)+64))
	if Qh != 0 {
		goto tF
	}
tG:
	AB = *(*int64)(unsafe.Add(a, uint64(n)+80))
	if AB != 0 {
		goto tH
	}
tI:
	IJ = int32(*(*uint8)(unsafe.Add(a, uint64(n)+56)))
	if IJ != 0 {
		goto tJ
	}
tK:
	IK = int32(*(*uint8)(unsafe.Add(a, uint64(n)+93)))
	if IK == 255 {
		by = kb
		goto f
	}
	if guarded && uint64(z+15) >= m.MaxMem || !guarded && uint64(z+15)|(m.MemSize.Load()-uint64(z+15+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(z+15))) = uint8(IK)
	by = kb
	goto f
cQ:
	if se != 0 {
		AD = L
		IL = se
		goto cO
	}
	z = L
	c6 = fa
	goto r
be:
	if j6 != -1 {
		by = n1
		goto f
	}
	AD = pT
	IL = n1
	goto cO
tL:
	Zc = int32(*(*uint8)(unsafe.Add(a, uint64(n)+92)))
	if Zc != 0 {
		goto tM
	}
	if !guarded && uint64(B+368)|(m.MemSize.Load()-uint64(B+368+8)) >= 1<<48 {
		panic(oob{})
	}
	Qe = *(*int64)(unsafe.Add(a, uint64(B+368)))
	m.StepsLeft = b - 1
	IF = m.T0[Qe].(func(*base.Module, int64, int64, int64, int64) int32)(m, c, cb, n+56, 0)
	a = m.M
	b = m.StepsLeft
	if IF == 0 {
		z = cb
		c6 = pR
		goto r
	}
	pT = cb
	n1 = IF
	goto be
bf:
	Qc = *(*int64)(unsafe.Add(a, uint64(B+336)))
	m.StepsLeft = b - 1
	ID = m.T0[Qc].(func(*base.Module, int64, int64, int64) int32)(m, c, n+56, 0)
	a = m.M
	b = m.StepsLeft
	if ID != 0 {
		pT = lQ
		n1 = ID
		goto be
	}
	z = lQ
	c6 = pS
	goto r
ta:
	*(*int32)(unsafe.Add(a, uint64(n)+28)) = 0
	YD = int32(*(*uint8)(unsafe.Add(a, uint64(n)+92)))
	if YD != 0 {
		goto tN
	}
	ij = B + 10
	if guarded && uint64(ij) >= m.MaxMem || !guarded && uint64(ij)|(m.MemSize.Load()-uint64(ij+2)) >= 1<<48 {
		panic(oob{})
	}
	PT = int64(*(*uint16)(unsafe.Add(a, uint64(ij))))
	if guarded && uint64(B+4) >= m.MaxMem || !guarded && uint64(B+4)|(m.MemSize.Load()-uint64(B+4+4)) >= 1<<48 {
		panic(oob{})
	}
	If = *(*int32)(unsafe.Add(a, uint64(B+4)))
	if uint32(If) < uint32(aO) {
		goto tO
	}
	Ig = If
tP:
	z2 = (PT+3)&131068 + base.I64_extend_i32_u(Ig)<<2
	Ih = int32(*(*uint16)(unsafe.Add(a, uint64(B+8))))
	if uint32(Ih) < uint32(dv) {
		goto tQ
	}
	Ii = Ih
tR:
	m.StepsLeft = b - 1
	L = Fn3267(m, z2+base.I64_extend_i32_u(Ii&65535)+24, 4197824)
	a = m.M
	b = m.StepsLeft
	if L != 0 {
		goto tS
	}
tT:
	if L == 0 {
		goto tU
	}
	Ij = 1
	*(*int32)(unsafe.Add(a, uint64(n)+24)) = Ij
	Ik = *(*int32)(unsafe.Add(a, uint64(B+12)))
	if Ik != 0 {
		goto tV
	}
	Il = -2
tW:
	*(*int32)(unsafe.Add(a, uint64(n)+20)) = Il
	bF = *(*int64)(unsafe.Add(a, uint64(c+1920)))
	PU = *(*int64)(unsafe.Add(a, uint64(n)+20))
	*(*int64)(unsafe.Add(a, uint64(n)+8)) = PU
	PV = m.G0
	dM = PV - 16
	m.G0 = dM
	m.StepsLeft = b - 1
	Fn1364(m, bF)
	a = m.M
	b = m.StepsLeft
	z3 = 8
	PW = *(*int64)(unsafe.Add(a, uint64(n+z3)))
	if guarded && uint64(dM) >= m.MaxMem || !guarded && uint64(dM)|(m.MemSize.Load()-uint64(dM+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dM)+8)) = PW
	z4 = dM + z3
	lC = 0
	ik = m.G0
	an = ik + -64
	m.G0 = an
	if guarded && uint64(an) >= m.MaxMem || !guarded && uint64(an)|(m.MemSize.Load()-uint64(an+64)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(an)+56)) = lC
	*(*int64)(unsafe.Add(a, uint64(an)+48)) = lC
	*(*int64)(unsafe.Add(a, uint64(an)+40)) = lC
	*(*int64)(unsafe.Add(a, uint64(an)+24)) = lC
	*(*int64)(unsafe.Add(a, uint64(an)+8)) = bF
	*(*int64)(unsafe.Add(a, uint64(an)+32)) = 3
	if 1026 < uint64(L) {
		goto cR
	}
	if L&3 != 2 {
		goto cR
	}
	Im = -22
	if !guarded && m.MemSize.Load() < uint64(_consts[44]) {
		panic(oob{})
	}
	YF = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if YF != 0 {
		gn = Im
		goto aF
	}
	YG = 1
	*(*uint8)(unsafe.Add(a, _consts[45])) = uint8(YG)
	z5 = 0
	m.StepsLeft = b - 1
	Fn322(m, 1015613, 1995, z5, z5)
	a = m.M
	b = m.StepsLeft
	gn = Im
aF:
	m.G0 = an - -64
	P5 = 0
	if guarded && uint64(bF) >= m.MaxMem || !guarded && uint64(bF)|(m.MemSize.Load()-uint64(bF+2)) >= 1<<48 {
		panic(oob{})
	}
	YL = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(bF)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[42]) {
		panic(oob{})
	}
	YM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[43]))))
	if YM != 0 {
		goto tX
	}
tY:
	m.G0 = dM + 16
	if gn < 0 {
		goto tZ
	}
	Ir = *(*int32)(unsafe.Add(a, uint64(n)+28))
	if Ir == 0 {
		goto t0
	}
	n0 = Ir
t1:
	*(*int32)(unsafe.Add(a, uint64(n)+36)) = n0
	*(*int32)(unsafe.Add(a, uint64(n)+88)) = n0
	YO = int32(*(*uint8)(unsafe.Add(a, uint64(n)+48)))
	*(*uint8)(unsafe.Add(a, uint64(n)+56)) = uint8(YO)
	YP = int32(*(*uint8)(unsafe.Add(a, uint64(n)+49)))
	*(*uint8)(unsafe.Add(a, uint64(n)+93)) = uint8(YP)
	fa = n + 88
	if n0 == 0 {
		lQ = L
		pS = fa
		goto bf
	}
	if !guarded && uint64(B+360)|(m.MemSize.Load()-uint64(B+360+8)) >= 1<<48 {
		panic(oob{})
	}
	P6 = *(*int64)(unsafe.Add(a, uint64(B+360)))
	m.StepsLeft = b - 1
	se = m.T0[P6].(func(*base.Module, int64, int64, int64, int64) int32)(m, c, L, n+56, 0)
	a = m.M
	b = m.StepsLeft
	if se != 0 {
		goto cQ
	}
	P7 = *(*int64)(unsafe.Add(a, uint64(n)+80))
	if P7 != 0 {
		goto cQ
	}
	if guarded && uint64(B) >= m.MaxMem || !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+2)) >= 1<<48 {
		panic(oob{})
	}
	YQ = int32(*(*uint8)(unsafe.Add(a, uint64(B)+1)))
	if YQ&4 == 0 {
		z = L
		c6 = fa
		goto r
	}
	if guarded && uint64(L+20) >= m.MaxMem || !guarded && uint64(L+20)|(m.MemSize.Load()-uint64(L+20+4)) >= 1<<48 {
		panic(oob{})
	}
	P8 = int64(*(*uint32)(unsafe.Add(a, uint64(L+20))))
	dO = L + P8
	bG = dO + 24
	if guarded && uint64(L+4) >= m.MaxMem || !guarded && uint64(L+4)|(m.MemSize.Load()-uint64(L+4+4)) >= 1<<48 {
		panic(oob{})
	}
	fb = int64(*(*uint32)(unsafe.Add(a, uint64(L+4))))
	Ac = 0
	if uint64(fb) <= 16 {
		goto t2
	}
	Iu = 0
	dx = base.I32_wrap_i64(bG) & 7
	if dx == Iu {
		ip = bG
		iq = fb
		goto cS
	}
	Iv = 8 - dx
	if guarded && uint64(bG) >= m.MaxMem || !guarded && uint64(bG)|(m.MemSize.Load()-uint64(bG+1)) >= 1<<48 {
		panic(oob{})
	}
	YS = int32(*(*uint8)(unsafe.Add(a, uint64(bG))))
	if YS != Iu {
		c3 = bG
		goto A
	}
	if dx == 7 {
		goto L
	}
	lD = dO + 25
	if !guarded && uint64(lD)|(m.MemSize.Load()-uint64(lD+1)) >= 1<<48 {
		panic(oob{})
	}
	YT = int32(*(*uint8)(unsafe.Add(a, uint64(lD))))
	if YT != 0 {
		c3 = lD
		goto A
	}
	if dx == 6 {
		goto L
	}
	lE = dO + 26
	if !guarded && uint64(lE)|(m.MemSize.Load()-uint64(lE+1)) >= 1<<48 {
		panic(oob{})
	}
	YU = int32(*(*uint8)(unsafe.Add(a, uint64(lE))))
	if YU != 0 {
		c3 = lE
		goto A
	}
	if dx == 5 {
		goto L
	}
	lF = dO + 27
	if !guarded && uint64(lF)|(m.MemSize.Load()-uint64(lF+1)) >= 1<<48 {
		panic(oob{})
	}
	YV = int32(*(*uint8)(unsafe.Add(a, uint64(lF))))
	if YV != 0 {
		c3 = lF
		goto A
	}
	if dx == 4 {
		goto L
	}
	lG = dO + 28
	if !guarded && uint64(lG)|(m.MemSize.Load()-uint64(lG+1)) >= 1<<48 {
		panic(oob{})
	}
	YW = int32(*(*uint8)(unsafe.Add(a, uint64(lG))))
	if YW != 0 {
		c3 = lG
		goto A
	}
	if dx == 3 {
		goto L
	}
	lH = dO + 29
	if !guarded && uint64(lH)|(m.MemSize.Load()-uint64(lH+1)) >= 1<<48 {
		panic(oob{})
	}
	YX = int32(*(*uint8)(unsafe.Add(a, uint64(lH))))
	if YX != 0 {
		c3 = lH
		goto A
	}
	if dx == 2 {
		goto L
	}
	lI = dO + 30
	if !guarded && uint64(lI)|(m.MemSize.Load()-uint64(lI+1)) >= 1<<48 {
		panic(oob{})
	}
	YY = int32(*(*uint8)(unsafe.Add(a, uint64(lI))))
	if YY != 0 {
		c3 = lI
		goto A
	}
L:
	Ad = base.I64_extend_i32_u(Iv)
	ip = bG + Ad
	iq = fb - Ad
cS:
	bH = ip + iq&-8
	if guarded {
		if uint64(ip) >= m.MaxMem {
			panic(oob{})
		}
	}
	a8 = ip
	Af = int64(uint64(iq) >> 3)
t3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(a8)|(m.MemSize.Load()-uint64(a8+8)) >= 1<<48 {
		panic(oob{})
	}
	c4 = *(*int64)(unsafe.Add(a, uint64(a8)))
	if base.I64_extend_i32_u(int32(0))*4294967297 != c4 {
		goto t4
	}
	Ah = Af - 1
	if Ah != 0 {
		a8 = a8 + 8
		Af = Ah
		goto t3
	}
	el = base.I32_wrap_i64(iq) & 7
	if el == 0 {
		goto t5
	}
	if guarded && uint64(bH) >= m.MaxMem || !guarded && uint64(bH)|(m.MemSize.Load()-uint64(bH+1)) >= 1<<48 {
		panic(oob{})
	}
	YZ = int32(*(*uint8)(unsafe.Add(a, uint64(bH))))
	if YZ != 0 {
		goto t6
	}
	if el == 1 {
		goto t7
	}
	lJ = bH + 1
	if !guarded && uint64(lJ)|(m.MemSize.Load()-uint64(lJ+1)) >= 1<<48 {
		panic(oob{})
	}
	Y0 = int32(*(*uint8)(unsafe.Add(a, uint64(lJ))))
	if Y0 != 0 {
		ca = lJ
		goto n
	}
	if el == 2 {
		goto t8
	}
	lK = bH + 2
	if !guarded && uint64(lK)|(m.MemSize.Load()-uint64(lK+1)) >= 1<<48 {
		panic(oob{})
	}
	Y1 = int32(*(*uint8)(unsafe.Add(a, uint64(lK))))
	if Y1 != 0 {
		ca = lK
		goto n
	}
	if el == 3 {
		goto t9
	}
	lL = bH + 3
	if !guarded && uint64(lL)|(m.MemSize.Load()-uint64(lL+1)) >= 1<<48 {
		panic(oob{})
	}
	Y2 = int32(*(*uint8)(unsafe.Add(a, uint64(lL))))
	if Y2 != 0 {
		ca = lL
		goto n
	}
	if el == 4 {
		goto ua
	}
	lM = bH + 4
	if !guarded && uint64(lM)|(m.MemSize.Load()-uint64(lM+1)) >= 1<<48 {
		panic(oob{})
	}
	Y3 = int32(*(*uint8)(unsafe.Add(a, uint64(lM))))
	if Y3 != 0 {
		ca = lM
		goto n
	}
	if el == 5 {
		goto ub
	}
	lN = bH + 5
	if !guarded && uint64(lN)|(m.MemSize.Load()-uint64(lN+1)) >= 1<<48 {
		panic(oob{})
	}
	Y4 = int32(*(*uint8)(unsafe.Add(a, uint64(lN))))
	if Y4 != 0 {
		ca = lN
		goto n
	}
	if el == 6 {
		ca = 0
		goto n
	}
	lO = bH + 6
	if !guarded && uint64(lO)|(m.MemSize.Load()-uint64(lO+1)) >= 1<<48 {
		panic(oob{})
	}
	Y5 = int32(*(*uint8)(unsafe.Add(a, uint64(lO))))
	if Y5 != 0 {
		goto uc
	}
	Ai = 0
ud:
	ca = Ai
n:
	aB = ca
b:
	if aB != 0 {
		z = L
		c6 = fa
		goto r
	}
	Y6 = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if Y6 != 0 {
		z = L
		c6 = fa
		goto r
	}
	Y7 = 1
	*(*uint8)(unsafe.Add(a, _consts[31])) = uint8(Y7)
	Aj = 0
	m.StepsLeft = b - 1
	Fn322(m, 880206, 1721, Aj, Aj)
	a = m.M
	b = m.StepsLeft
	z = L
	c6 = fa
	goto r
tN:
	by = -22
	goto f
tO:
	Ig = aO
	goto tP
tQ:
	Ii = dv
	goto tR
tS:
	if guarded && uint64(L) >= m.MaxMem || !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(L))) = aO
	if !guarded && uint64(L+20)|(m.MemSize.Load()-uint64(L+20+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint32)(unsafe.Add(a, uint64(L+20))) = uint32(z2)
	*(*int32)(unsafe.Add(a, uint64(L+4))) = dv
	YE = int32(*(*uint16)(unsafe.Add(a, uint64(ij))))
	*(*uint16)(unsafe.Add(a, uint64(L+12))) = uint16(YE)
	goto tT
tU:
	by = -12
	goto f
tV:
	Il = Ik - Ij
	goto tW
cR:
	if guarded && uint64(bF+4) >= m.MaxMem || !guarded && uint64(bF+4)|(m.MemSize.Load()-uint64(bF+4+1)) >= 1<<48 {
		panic(oob{})
	}
	YH = int32(*(*uint8)(unsafe.Add(a, uint64(bF+4))))
	if YH&4 == 0 {
		goto ue
	}
	if L == 0 {
		goto uf
	}
	z7 = L
ug:
	PX = int64(*(*uint32)(unsafe.Add(a, uint64(z4))))
	PY = int64(*(*uint32)(unsafe.Add(a, uint64(z4)+4)))
uh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint64(an)+16)) = PY
	m.StepsLeft = b - 1
	PZ = Fn15919(m, ik+-56, PX, 0)
	a = m.M
	b = m.StepsLeft
	P0 = *(*int64)(unsafe.Add(a, uint64(an)+32))
	if P0 == 3 {
		goto ui
	}
	P1 = *(*int64)(unsafe.Add(a, uint64(an)+16))
	*(*uint32)(unsafe.Add(a, uint64(n+28))) = uint32(P1)
uj:
	m.StepsLeft = b - 1
	P2 = Fn15911(m, ik+-56, z7)
	a = m.M
	b = m.StepsLeft
	pK = *(*int64)(unsafe.Add(a, uint64(an)+32))
	if pK&3 != 0 {
		goto aG
	}
	if pK != 0 {
		goto uk
	}
ul:
	P4 = *(*int64)(unsafe.Add(a, uint64(an)+8))
	io = P4 + 4
	if guarded && uint64(io) >= m.MaxMem || !guarded && uint64(io)|(m.MemSize.Load()-uint64(io+4)) >= 1<<48 {
		panic(oob{})
	}
	Io = *(*int32)(unsafe.Add(a, uint64(io)))
	if Io&16777216 == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint64(io))) = Io & -16777217
aG:
	m.StepsLeft = b - 1
	YK = Fn15924(m, ik+-56, 4197568)
	a = m.M
	b = m.StepsLeft
	if YK != 0 {
		goto uh
	}
	pO = *(*int64)(unsafe.Add(a, uint64(an)+32))
	Aa = 2
	if pO&3 == Aa {
		goto um
	}
	Ip = 0
un:
	if 18446744073709535237 < uint64(pO) {
		goto uo
	}
	Iq = 0
up:
	gn = Iq
	goto aF
ue:
	In = -22
	if !guarded && m.MemSize.Load() < uint64(_consts[46]) {
		panic(oob{})
	}
	YI = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if YI != 0 {
		gn = In
		goto aF
	}
	YJ = 1
	*(*uint8)(unsafe.Add(a, _consts[44])) = uint8(YJ)
	z6 = 0
	m.StepsLeft = b - 1
	Fn322(m, 1015613, 1997, z6, z6)
	a = m.M
	b = m.StepsLeft
	gn = In
	goto aF
uf:
	z7 = 1030
	goto ug
ui:
	*(*int64)(unsafe.Add(a, uint64(an)+32)) = -62
	goto uj
uk:
	pL = ik + -38
	pM = pK
	il = pL
	dN = pM
uq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	im = dN + 552
	if guarded && uint64(il) >= m.MaxMem || !guarded && uint64(il)|(m.MemSize.Load()-uint64(il+1)) >= 1<<48 {
		panic(oob{})
	}
	pN = int64(*(*uint8)(unsafe.Add(a, uint64(il))))
	in = im + int64(uint64(pN)>>3)&24
	if guarded && uint64(in) >= m.MaxMem || !guarded && uint64(in)|(m.MemSize.Load()-uint64(in+8)) >= 1<<48 {
		panic(oob{})
	}
	z8 = *(*int64)(unsafe.Add(a, uint64(in)))
	*(*int64)(unsafe.Add(a, uint64(in))) = z8 & base.I64_rotl(int64(-2), pN)
	if int64(uint64(z8)>>(uint(pN)%64))&1 == 0 {
		goto aG
	}
	if guarded && uint64(im) >= m.MaxMem || !guarded && uint64(im)|(m.MemSize.Load()-uint64(im+8)) >= 1<<48 {
		panic(oob{})
	}
	P3 = *(*int64)(unsafe.Add(a, uint64(im)))
	if P3 != 0 {
		goto aG
	}
	if guarded && uint64(dN+8) >= m.MaxMem || !guarded && uint64(dN+8)|(m.MemSize.Load()-uint64(dN+8+8)) >= 1<<48 {
		panic(oob{})
	}
	z9 = *(*int64)(unsafe.Add(a, uint64(dN+8)))
	if z9 != 0 {
		pL = dN + 1
		pM = z9
		il = pL
		dN = pM
		goto uq
	}
	goto ul
um:
	Ip = base.I32_wrap_i64(int64(uint64(pO) >> (uint(Aa) % 64)))
	goto un
uo:
	Iq = Ip
	goto up
tX:
	m.StepsLeft = b - 1
	Fn218(m, bF)
	a = m.M
	b = m.StepsLeft
	goto tY
tZ:
	m.StepsLeft = b - 1
	Fn3244(m, L)
	a = m.M
	b = m.StepsLeft
	by = gn
	goto f
t0:
	Ab = 0
	m.StepsLeft = b - 1
	Fn322(m, 880206, 1699, Ab, Ab)
	a = m.M
	b = m.StepsLeft
	YN = *(*int32)(unsafe.Add(a, uint64(n)+28))
	n0 = YN
	goto t1
t2:
	if fb == 0 {
		ca = Ac
		goto n
	}
	if guarded {
		if uint64(bG) >= m.MaxMem {
			panic(oob{})
		}
	}
	fc = bG
	Is = base.I32_wrap_i64(fb)
ur:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(fc)|(m.MemSize.Load()-uint64(fc+1)) >= 1<<48 {
		panic(oob{})
	}
	YR = int32(*(*uint8)(unsafe.Add(a, uint64(fc))))
	if 0 != YR {
		goto us
	}
	It = Is - 1
	if It != 0 {
		fc = fc + 1
		Is = It
		goto ur
	}
	ca = Ac
	goto n
us:
	aB = fc
	goto b
A:
	if c3 != 0 {
		ca = c3
		goto n
	}
	Ae = base.I64_extend_i32_u(Iv)
	ip = bG + Ae
	iq = fb - Ae
	goto cS
t4:
	Iw = 0
	Ix = base.I32_wrap_i64(c4)
	if Iw != Ix&255 {
		goto ut
	}
	if Iw != int32(uint32(Ix)>>8)&255 {
		goto uu
	}
	Iy = 0
	if Iy != base.I32_wrap_i64(int64(uint64(c4)>>16))&255 {
		goto uv
	}
	if Iy != base.I32_wrap_i64(int64(uint64(c4)>>24))&255 {
		goto uw
	}
	Iz = 0
	if Iz != base.I32_wrap_i64(int64(uint64(c4)>>32))&255 {
		goto ux
	}
	if Iz != base.I32_wrap_i64(int64(uint64(c4)>>40))&255 {
		goto uy
	}
	IA = 0
	if IA != base.I32_wrap_i64(int64(uint64(c4)>>48))&255 {
		goto uz
	}
	if base.I32_wrap_i64(int64(uint64(c4)>>56)) != IA {
		goto uA
	}
	Ag = 0
uB:
	aB = Ag
	goto b
ut:
	aB = a8
	goto b
uu:
	aB = a8 + 1
	goto b
uv:
	aB = a8 + 2
	goto b
uw:
	aB = a8 + 3
	goto b
ux:
	aB = a8 + 4
	goto b
uy:
	aB = a8 + 5
	goto b
uz:
	aB = a8 + 6
	goto b
uA:
	Ag = a8 + 7
	goto uB
t5:
	aB = 0
	goto b
t6:
	aB = bH
	goto b
t7:
	aB = 0
	goto b
t8:
	aB = 0
	goto b
t9:
	aB = 0
	goto b
ua:
	aB = 0
	goto b
ub:
	aB = 0
	goto b
uc:
	Ai = lO
	goto ud
tb:
	*(*int32)(unsafe.Add(a, uint64(n)+88)) = 0
	Y8 = int32(*(*uint8)(unsafe.Add(a, uint64(n)+48)))
	*(*uint8)(unsafe.Add(a, uint64(n)+56)) = uint8(Y8)
	Y9 = int32(*(*uint8)(unsafe.Add(a, uint64(n)+49)))
	*(*uint8)(unsafe.Add(a, uint64(n)+93)) = uint8(Y9)
	lQ = 0
	pS = n + 88
	goto bf
uC:
	if cb == 0 {
		goto uD
	}
	sf = *(*int32)(unsafe.Add(a, uint64(n)+36))
	*(*int32)(unsafe.Add(a, uint64(n)+88)) = sf
	Za = int32(*(*uint8)(unsafe.Add(a, uint64(n)+48)))
	*(*uint8)(unsafe.Add(a, uint64(n)+56)) = uint8(Za)
	Zb = int32(*(*uint8)(unsafe.Add(a, uint64(n)+49)))
	*(*uint8)(unsafe.Add(a, uint64(n)+93)) = uint8(Zb)
	pR = n + 88
	if sf != 0 {
		goto tL
	}
	lQ = cb
	pS = pR
	goto bf
cT:
	if uint64(fd) < 4097 {
		dQ = fd
		fe = pQ
		en = em
		goto W
	}
	if fd&3 != 2 {
		dQ = fd
		fe = pQ
		en = em
		goto W
	}
	Am = fd
uE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = Am - 2
	if guarded && uint64(cB) >= m.MaxMem || !guarded && uint64(cB)|(m.MemSize.Load()-uint64(cB+1)) >= 1<<48 {
		panic(oob{})
	}
	An = int64(*(*uint8)(unsafe.Add(a, uint64(cB))))
	it = int64(uint64(pP) >> (uint(An) % 64))
	if guarded && uint64(cB+it&63<<3+40) >= m.MaxMem || !guarded && uint64(cB+it&63<<3+40)|(m.MemSize.Load()-uint64(cB+it&63<<3+40+8)) >= 1<<48 {
		panic(oob{})
	}
	lP = *(*int64)(unsafe.Add(a, uint64(cB+it&63<<3+40)))
	if An == 0 {
		goto cU
	}
	if uint64(lP) < 4097 {
		goto cU
	}
	if lP&3 == 2 {
		Am = lP
		goto uE
	}
cU:
	dQ = lP
	fe = cB
	en = base.I32_wrap_i64(it) & 63
	goto W
te:
	if c5 == 0 {
		goto uF
	}
	is = c5 + base.I64_extend_i32_u(em)&255<<3 + 40
uG:
	if guarded && uint64(is) >= m.MaxMem || !guarded && uint64(is)|(m.MemSize.Load()-uint64(is+8)) >= 1<<48 {
		panic(oob{})
	}
	Qa = *(*int64)(unsafe.Add(a, uint64(is)))
	pQ = c5
	fd = Qa
	goto cT
uF:
	is = ir
	goto uG
bd:
	if guarded && uint64(ir) >= m.MaxMem || !guarded && uint64(ir)|(m.MemSize.Load()-uint64(ir+8)) >= 1<<48 {
		panic(oob{})
	}
	dP = *(*int64)(unsafe.Add(a, uint64(ir)))
	if base.B2i32(4097 <= uint64(dP))&base.B2i32(dP&3 == 2) == 0 {
		goto uH
	}
	if guarded && uint64(dP-2) >= m.MaxMem || !guarded && uint64(dP-2)|(m.MemSize.Load()-uint64(dP-2+1)) >= 1<<48 {
		panic(oob{})
	}
	Qb = int64(*(*uint8)(unsafe.Add(a, uint64(dP-2))))
	if !(uint64(int64(uint64(pP)>>(uint(Qb)%64))) <= 63) {
		dQ = 0
		fe = 1
		en = em
		goto W
	}
uI:
	pQ = 0
	fd = dP
	goto cT
uH:
	Al = 0
	if pP == Al {
		goto uI
	}
	dQ = Al
	fe = 1
	en = em
	goto W
cL:
	goto uC
tf:
	cb = dQ
	goto tg
uD:
	by = -2
	goto f
tM:
	if !guarded && uint64(B+376)|(m.MemSize.Load()-uint64(B+376+8)) >= 1<<48 {
		panic(oob{})
	}
	Qd = *(*int64)(unsafe.Add(a, uint64(B+376)))
	m.StepsLeft = b - 1
	IE = m.T0[Qd].(func(*base.Module, int64, int64, int32, int64) int32)(m, c, cb, sf, 0)
	a = m.M
	b = m.StepsLeft
	if IE != 0 {
		pT = cb
		n1 = IE
		goto be
	}
	z = cb
	c6 = pR
	goto r
tC:
	kb = 0
	goto tD
tE:
	dR = *(*int64)(unsafe.Add(a, uint64(c+1920)))
	Qg = int64(*(*uint32)(unsafe.Add(a, uint64(n)+36)))
	iu = 0
	Ar = m.G0
	a9 = Ar + -64
	m.G0 = a9
	m.StepsLeft = b - 1
	Fn1364(m, dR)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(a9) >= m.MaxMem || !guarded && uint64(a9)|(m.MemSize.Load()-uint64(a9+64)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a9)+56)) = iu
	*(*int64)(unsafe.Add(a, uint64(a9)+48)) = iu
	*(*int64)(unsafe.Add(a, uint64(a9)+40)) = iu
	*(*int64)(unsafe.Add(a, uint64(a9)+32)) = 3
	*(*int64)(unsafe.Add(a, uint64(a9)+24)) = iu
	*(*int64)(unsafe.Add(a, uint64(a9)+16)) = Qg
	*(*int64)(unsafe.Add(a, uint64(a9)+8)) = dR
	m.StepsLeft = b - 1
	As = Fn15911(m, Ar+-56, iu)
	a = m.M
	b = m.StepsLeft
	lS = *(*int64)(unsafe.Add(a, uint64(a9)+32))
	if guarded && uint64(dR) >= m.MaxMem || !guarded && uint64(dR)|(m.MemSize.Load()-uint64(dR+2)) >= 1<<48 {
		panic(oob{})
	}
	Zf = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(dR)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[42]) {
		panic(oob{})
	}
	Zg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[43]))))
	if Zg != 0 {
		goto uJ
	}
uK:
	m.G0 = a9 - -64
	if As != 1030 {
		goto uL
	}
	lT = 0
uM:
	if lS&17179869180 == 0 {
		goto uN
	}
	At = lS
uO:
	if lS&3 != 2 {
		goto uP
	}
	Au = At
uQ:
	if uint64(lS) < 18446744073709535238 {
		goto uR
	}
	Av = Au
uS:
	if Av != z {
		goto uT
	}
uU:
	m.StepsLeft = b - 1
	Fn3244(m, z)
	a = m.M
	b = m.StepsLeft
	by = kb
	goto f
uJ:
	m.StepsLeft = b - 1
	Fn218(m, dR)
	a = m.M
	b = m.StepsLeft
	goto uK
uL:
	lT = As
	goto uM
uN:
	At = lT
	goto uO
uP:
	Au = lT
	goto uQ
uR:
	Av = lT
	goto uS
uT:
	Aw = 0
	m.StepsLeft = b - 1
	Fn322(m, 880206, 1753, Aw, Aw)
	a = m.M
	b = m.StepsLeft
	goto uU
tF:
	if aO == 0 {
		goto cV
	}
	Ax = 0
	if aO != 1 {
		goto uV
	}
	AA = Ax
uW:
	c9 = AA << 2
	if guarded && uint64(z+12) >= m.MaxMem || !guarded && uint64(z+12)|(m.MemSize.Load()-uint64(z+12+2)) >= 1<<48 {
		panic(oob{})
	}
	lZ = int64(*(*uint16)(unsafe.Add(a, uint64(z+12))))
	l5 = *(*int64)(unsafe.Add(a, uint64(n)+64))
	if guarded && uint64(l5+c9) >= m.MaxMem || !guarded && uint64(l5+c9)|(m.MemSize.Load()-uint64(l5+c9+4)) >= 1<<48 {
		panic(oob{})
	}
	Zj = *(*int32)(unsafe.Add(a, uint64(l5+c9)))
	if guarded && uint64(c9+(z+24+(lZ+3)&131068)) >= m.MaxMem || !guarded && uint64(c9+(z+24+(lZ+3)&131068))|(m.MemSize.Load()-uint64(c9+(z+24+(lZ+3)&131068)+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c9+(z+24+(lZ+3)&131068)))) = Zj
cV:
	Zk = *(*int32)(unsafe.Add(a, uint64(n)+40))
	if guarded && uint64(z+8) >= m.MaxMem || !guarded && uint64(z+8)|(m.MemSize.Load()-uint64(z+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(z+8))) = aO
	l6 = z + 16
	if !guarded && uint64(l6)|(m.MemSize.Load()-uint64(l6+1)) >= 1<<48 {
		panic(oob{})
	}
	Zl = int32(*(*uint8)(unsafe.Add(a, uint64(l6))))
	Zm = Zl&254 | base.B2i32(uint32(Zk-1) < 4294967294)
	*(*uint8)(unsafe.Add(a, uint64(l6))) = uint8(Zm)
	goto tG
uV:
	Ay = base.I64_extend_i32_u(aO)
	lU = z + 12
	if guarded {
		if uint64(z)+12 >= m.MaxMem {
			panic(oob{})
		}
	}
	Az = Ax
	ao = 0
uX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(lU)|(m.MemSize.Load()-uint64(lU+2)) >= 1<<48 {
		panic(oob{})
	}
	lV = int64(*(*uint16)(unsafe.Add(a, uint64(lU))))
	c7 = 3
	c8 = 131068
	lW = *(*int64)(unsafe.Add(a, uint64(n)+64))
	if guarded && uint64(lW+ao) >= m.MaxMem || !guarded && uint64(lW+ao)|(m.MemSize.Load()-uint64(lW+ao+4)) >= 1<<48 {
		panic(oob{})
	}
	Zh = *(*int32)(unsafe.Add(a, uint64(lW+ao)))
	if guarded && uint64(z+(ao+(lV+c7)&c8)+24) >= m.MaxMem || !guarded && uint64(z+(ao+(lV+c7)&c8)+24)|(m.MemSize.Load()-uint64(z+(ao+(lV+c7)&c8)+24+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(z+(ao+(lV+c7)&c8)+24))) = Zh
	lX = int64(*(*uint16)(unsafe.Add(a, uint64(lU))))
	lY = *(*int64)(unsafe.Add(a, uint64(n)+64))
	if guarded && uint64(lY+ao+4) >= m.MaxMem || !guarded && uint64(lY+ao+4)|(m.MemSize.Load()-uint64(lY+ao+4+4)) >= 1<<48 {
		panic(oob{})
	}
	Zi = *(*int32)(unsafe.Add(a, uint64(lY+ao+4)))
	if guarded && uint64(z+(ao+(lX+c7)&c8)+28) >= m.MaxMem || !guarded && uint64(z+(ao+(lX+c7)&c8)+28)|(m.MemSize.Load()-uint64(z+(ao+(lX+c7)&c8)+28+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(z+(ao+(lX+c7)&c8)+28))) = Zi
	pV = Az + 2
	if Ay&4294967294 != pV {
		Az = pV
		ao = ao + 8
		goto uX
	}
	if Ay&1 == 0 {
		goto cV
	}
	AA = pV
	goto uW
tH:
	AC = base.I64_extend_i32_u(dv)
	if AC != 0 {
		goto uY
	}
uZ:
	iv = z + 16
	if guarded && uint64(iv) >= m.MaxMem || !guarded && uint64(iv)|(m.MemSize.Load()-uint64(iv+1)) >= 1<<48 {
		panic(oob{})
	}
	Zn = int32(*(*uint8)(unsafe.Add(a, uint64(iv))))
	Zo = *(*int32)(unsafe.Add(a, uint64(n)+44))
	if Zo != 0 {
		goto u0
	}
	II = 0
u1:
	Zp = Zn&253 | II
	*(*uint8)(unsafe.Add(a, uint64(iv))) = uint8(Zp)
	goto tI
uY:
	if guarded && uint64(z+20) >= m.MaxMem || !guarded && uint64(z+20)|(m.MemSize.Load()-uint64(z+20+4)) >= 1<<48 {
		panic(oob{})
	}
	Qi = int64(*(*uint32)(unsafe.Add(a, uint64(z+20))))
	base.MemoryCopy64(m, z+Qi+24, AB, AC)
	goto uZ
u0:
	II = 2
	goto u1
tJ:
	if guarded && uint64(z+14) >= m.MaxMem || !guarded && uint64(z+14)|(m.MemSize.Load()-uint64(z+14+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(z+14))) = uint8(IJ)
	goto tK
ty:
	m.StepsLeft = b - 1
	Fn218(m, dS)
	a = m.M
	b = m.StepsLeft
	goto tz
tv:
	m.StepsLeft = b - 1
	Fn1324(m, ix)
	a = m.M
	b = m.StepsLeft
	goto tw
jC:
	m.StepsLeft = b - 1
	iy = Fn253(m, l8, 4, 0)
	a = m.M
	b = m.StepsLeft
	if iy == 0 {
		kc = n2
		goto aj
	}
	if guarded && uint64(iy) >= m.MaxMem || !guarded && uint64(iy)|(m.MemSize.Load()-uint64(iy+4)) >= 1<<48 {
		panic(oob{})
	}
	Zs = *(*int32)(unsafe.Add(a, uint64(iy)))
	sg = Zs
	goto jK
jE:
	dT = iz
	goto jF
jG:
	AM = iz
	goto jJ
jH:
	base.MemoryCopy64(m, pX, AK, dT)
	goto jI
jM:
	IN = IM
	goto jN
jO:
	IO = 0
	goto jP
jr:
	base.MemoryFill64(m, AQ+(p0-iB), int32(0), iB)
	goto js
jt:
	kd = -22
	goto ai
jw:
	base.MemoryFill64(m, aJ+(p1-iC), int32(0), iC)
	goto jx
jy:
	AZ = p3
	goto jz
jA:
	IR = IQ
	goto jB
jn:
	IS = 0
	goto jo
jg:
	base.MemoryFill64(m, A4+(p5-iD), int32(0), iD)
	goto jh
ji:
	s = -14
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
jj:
	s = -95
	k = c
	p = l3
	j = d
	q = e
	v = l
	r = f
	u = g
	o = i
	t = h
	goto a
jk:
	A8 = c + 464
	QD = *(*int64)(unsafe.Add(a, uint64(A8)))
	*(*int64)(unsafe.Add(a, uint64(A8))) = QD | p6
	goto jl
i9:
	IU = -95
	goto jd
jb:
	IT = 0
	goto jc
i6:
	base.MemoryFill64(m, Be+(p7-iF), int32(0), iF)
	goto i7
i8:
	ba = w
	bb = c
	bc = l3
	bd = d
	be = e
	bf = l
	bg = f
	bi = -14
	bj = g
	bk = i
	bl = h
	goto e
ah:
	ZF = *(*int32)(unsafe.Add(a, uint64(w)+40))
	if uint32(ZF) < uint32(sh) {
		goto u2
	}
	IW = *(*int32)(unsafe.Add(a, uint64(w)+96))
	ZG = *(*int32)(unsafe.Add(a, uint64(w)+44))
	if uint32(ZG) < uint32(IW) {
		goto u3
	}
	IX = *(*int32)(unsafe.Add(a, uint64(w)+104))
	ZH = *(*int32)(unsafe.Add(a, uint64(w)+52))
	if uint32(ZH) < uint32(IX) {
		goto u4
	}
	ZI = *(*int32)(unsafe.Add(a, uint64(w)+100))
	ZJ = *(*int32)(unsafe.Add(a, uint64(w)+48))
	if uint32(ZJ) < uint32(ZI) {
		goto u5
	}
	if IX != 0 {
		goto cW
	}
	if sh == 0 {
		goto u6
	}
	if IW != 0 {
		goto cW
	}
	ba = w
	bb = c
	bc = l3
	bd = d
	be = e
	bf = l
	bg = f
	bi = -22
	bj = g
	bk = i
	bl = h
	goto e
u2:
	ba = w
	bb = c
	bc = l3
	bd = d
	be = e
	bf = l
	bg = f
	bi = -22
	bj = g
	bk = i
	bl = h
	goto e
u3:
	ba = w
	bb = c
	bc = l3
	bd = d
	be = e
	bf = l
	bg = f
	bi = -22
	bj = g
	bk = i
	bl = h
	goto e
u4:
	ba = w
	bb = c
	bc = l3
	bd = d
	be = e
	bf = l
	bg = f
	bi = -22
	bj = g
	bk = i
	bl = h
	goto e
u5:
	ba = w
	bb = c
	bc = l3
	bd = d
	be = e
	bf = l
	bg = f
	bi = -22
	bj = g
	bk = i
	bl = h
	goto e
cW:
	ZK = *(*int32)(unsafe.Add(a, uint64(w)+104))
	*(*int32)(unsafe.Add(a, uint64(w)+32)) = ZK
	QL = *(*int64)(unsafe.Add(a, uint64(w)+96))
	*(*int64)(unsafe.Add(a, uint64(w)+24)) = QL
	QM = *(*int64)(unsafe.Add(a, uint64(w)+88))
	*(*int64)(unsafe.Add(a, uint64(w)+16)) = QM
	QN = *(*int64)(unsafe.Add(a, uint64(w)+80))
	*(*int64)(unsafe.Add(a, uint64(w)+8)) = QN
	QO = *(*int64)(unsafe.Add(a, uint64(w)+72))
	*(*int64)(unsafe.Add(a, uint64(w))) = QO
	IY = 0
	QP = m.G0
	N = QP - 320
	m.G0 = N
	iG = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(iG+272) >= m.MaxMem || !guarded && uint64(iG+272)|(m.MemSize.Load()-uint64(iG+272+8)) >= 1<<48 {
		panic(oob{})
	}
	Bi = *(*int64)(unsafe.Add(a, uint64(iG+272)))
	if Bi == 0 {
		R = w
		H = c
		fi = l3
		fj = d
		mg = V
		fk = e
		fl = l
		fm = f
		gs = g
		gt = i
		gu = h
		goto bg
	}
	Bj = N + 120
	base.MemoryFill64(m, Bj, int32(0), int64(192))
	if guarded && uint64(N) >= m.MaxMem || !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+124)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(N)+120)) = 46
	m.StepsLeft = b - 1
	IZ = m.T0[Bi].(func(*base.Module, int64, int64, int64) int32)(m, c, Bj, 0)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+308)) >= 1<<48 {
		panic(oob{})
	}
	ZL = *(*int32)(unsafe.Add(a, uint64(N)+304))
	if IZ != 0 {
		goto u7
	}
	n3 = ZL
u8:
	if n3 <= 0 {
		R = w
		H = c
		fi = l3
		fj = d
		mg = V
		fk = e
		fl = l
		fm = f
		gs = g
		gt = i
		gu = h
		goto bg
	}
	Bk = base.I64_extend_i32_u(n3)
	m.StepsLeft = b - 1
	bJ = Fn3277(m, Bk<<2+192, 3520, -1)
	a = m.M
	b = m.StepsLeft
	if bJ == 0 {
		R = w
		H = c
		fi = l3
		fj = d
		mg = V
		fk = e
		fl = l
		fm = f
		gs = g
		gt = i
		gu = h
		goto bg
	}
	if guarded && uint64(bJ) >= m.MaxMem || !guarded && uint64(bJ)|(m.MemSize.Load()-uint64(bJ+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(bJ))) = 48
	if !guarded && uint64(bJ+184)|(m.MemSize.Load()-uint64(bJ+184+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(bJ+184))) = n3
	iH = bJ + 188
	Bl = iG + 272
	QQ = *(*int64)(unsafe.Add(a, uint64(Bl)))
	m.StepsLeft = b - 1
	ZM = m.T0[QQ].(func(*base.Module, int64, int64, int64) int32)(m, c, bJ, iH)
	a = m.M
	b = m.StepsLeft
	if ZM != 0 {
		qe = V
		goto cX
	}
	iI = V
	ff = V
u9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bm = N + 120
	base.MemoryFill64(m, Bm, int32(0), int64(192))
	*(*int32)(unsafe.Add(a, uint64(N)+120)) = 47
	if guarded && uint64(iH+ff<<2) >= m.MaxMem || !guarded && uint64(iH+ff<<2)|(m.MemSize.Load()-uint64(iH+ff<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	ZN = *(*int32)(unsafe.Add(a, uint64(iH+ff<<2)))
	*(*int32)(unsafe.Add(a, uint64(N)+296)) = ZN
	QR = *(*int64)(unsafe.Add(a, uint64(Bl)))
	m.StepsLeft = b - 1
	ZO = m.T0[QR].(func(*base.Module, int64, int64, int64) int32)(m, c, Bm, 0)
	a = m.M
	b = m.StepsLeft
	if ZO != 0 {
		goto va
	}
	mc = *(*int64)(unsafe.Add(a, uint64(N)+288))
	if 18446744073709551613 < uint64(mc) {
		mf = iI
		goto cY
	}
	if mc&1095216660480 != 0 {
		mf = iI
		goto cY
	}
	ZP = int32(*(*uint8)(unsafe.Add(a, uint64(N)+127)))
	if ZP&32 != 0 {
		goto vb
	}
	qd = mc
vc:
	if uint64(qd) < uint64(iI) {
		goto vd
	}
	By = qd
ve:
	mf = By
cY:
	Bz = ff + 1
	if Bz != Bk {
		iI = mf
		ff = Bz
		goto u9
	}
	qe = mf
cX:
	m.StepsLeft = b - 1
	Fn3244(m, bJ)
	a = m.M
	b = m.StepsLeft
	R = w
	H = c
	fi = l3
	fj = d
	mg = qe
	fk = e
	fl = l
	fm = f
	gs = g
	gt = i
	gu = h
bg:
	dX = 0
	if guarded && uint64(N) >= m.MaxMem || !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+160)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(N)+152)) = dX
	*(*int64)(unsafe.Add(a, uint64(N)+144)) = dX
	*(*int64)(unsafe.Add(a, uint64(N)+136)) = dX
	*(*int64)(unsafe.Add(a, uint64(N)+128)) = dX
	*(*int64)(unsafe.Add(a, uint64(N)+120)) = dX
	dc = H + 1920
	if guarded && uint64(dc) >= m.MaxMem || !guarded && uint64(dc)|(m.MemSize.Load()-uint64(dc+8)) >= 1<<48 {
		panic(oob{})
	}
	QW = *(*int64)(unsafe.Add(a, uint64(dc)))
	iN = QW + 16
	QX = m.G1
	if guarded && uint64(iN) >= m.MaxMem || !guarded && uint64(iN)|(m.MemSize.Load()-uint64(iN+8)) >= 1<<48 {
		panic(oob{})
	}
	QY = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(iN))), base.Ui64(dX), base.Ui64(QX)))
	if QY != dX {
		goto vf
	}
vg:
	iO = 0
	if !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+320)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(N)+312)) = iO
	QZ = *(*int64)(unsafe.Add(a, uint64(dc)))
	BA = N + 312
	BB = m.G0
	aK = BB + -64
	m.G0 = aK
	if guarded && uint64(aK) >= m.MaxMem || !guarded && uint64(aK)|(m.MemSize.Load()-uint64(aK+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aK)+8)) = QZ
	if !guarded && uint64(aK)|(m.MemSize.Load()-uint64(aK+64)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aK)+56)) = iO
	*(*int64)(unsafe.Add(a, uint64(aK)+48)) = iO
	*(*int64)(unsafe.Add(a, uint64(aK)+40)) = iO
	*(*int64)(unsafe.Add(a, uint64(aK)+32)) = 3
	*(*int64)(unsafe.Add(a, uint64(aK)+24)) = iO
	Q0 = *(*int64)(unsafe.Add(a, uint64(BA)))
	*(*int64)(unsafe.Add(a, uint64(aK)+16)) = Q0
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	mh = Fn15918(m, BB+-56, -1)
	a = m.M
	b = m.StepsLeft
	BC = mh - 1026
	if 4 < uint64(BC) {
		goto c0
	}
	switch base.I32_wrap_i64(BC) - 1 {
	case 0, 1, 2:
		goto c0
	case 3:
		goto cZ
	default:
	}
	*(*int64)(unsafe.Add(a, uint64(aK)+32)) = 3
	goto cZ
u6:
	ba = w
	bb = c
	bc = l3
	bd = d
	be = e
	bf = l
	bg = f
	bi = -22
	bj = g
	bk = i
	bl = h
	goto e
u7:
	n3 = IZ
	goto u8
va:
	qe = 0
	goto cX
vb:
	QS = *(*int64)(unsafe.Add(a, uint64(c+1920)))
	p8 = int64(*(*uint32)(unsafe.Add(a, uint64(N)+304)))
	iJ = QS + 8
	I0 = 0
vh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = 3
	eo = I0
vi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bn = db & 3
	if Bn == 0 {
		goto vj
	}
	if db&17179869180 == 0 {
		goto bh
	}
	if uint64(db) < 18446744073709535238 {
		goto bh
	}
	if Bn != 2 {
		goto bh
	}
	dV = 0
	fh = db
	ep = eo
X:
	if dV != 1030 {
		goto vk
	}
	aC = 0
vl:
	Br = aC - 1026
	if 4 < uint64(Br) {
		goto c1
	}
	switch base.I32_wrap_i64(Br) - 1 {
	case 0, 1, 2:
		goto c1
	case 3:
		db = fh
		eo = ep
		goto vi
	default:
		I0 = ep
		goto vh
	}
aH:
	qd = me + mc
	goto vc
vm:
	if aC == 0 {
		goto vn
	}
	if guarded && uint64(aC) >= m.MaxMem || !guarded && uint64(aC)|(m.MemSize.Load()-uint64(aC+4)) >= 1<<48 {
		panic(oob{})
	}
	si = *(*int32)(unsafe.Add(a, uint64(aC)))
	if si == 0 {
		me = 0
		goto aH
	}
	if !guarded && uint64(aC+12)|(m.MemSize.Load()-uint64(aC+12+2)) >= 1<<48 {
		panic(oob{})
	}
	QV = int64(*(*uint16)(unsafe.Add(a, uint64(aC+12))))
	Bs = 3
	dW = (QV + Bs) & 131068
	Bt = base.I64_extend_i32_u(si)
	Bu = Bt & Bs
	if uint32(si) < 4 {
		goto vo
	}
	if guarded {
		if uint64(aC+dW+36)+uint64(_consts[47]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(aC+dW+36)+uint64(_consts[48]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(aC+dW+36)+uint64(_consts[49]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(aC+dW+36) >= m.MaxMem {
			panic(oob{})
		}
	}
	aX = aC + dW + 36
	Bv = 0
	sj = 0
vp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(aX-12)|(m.MemSize.Load()-uint64(aX-12+4)) >= 1<<48 {
		panic(oob{})
	}
	I1 = *(*int32)(unsafe.Add(a, uint64(aX-12)))
	if uint32(I1) < uint32(sj) {
		goto vq
	}
	sk = I1
vr:
	if !guarded && uint64(aX-8)|(m.MemSize.Load()-uint64(aX-8+4)) >= 1<<48 {
		panic(oob{})
	}
	I2 = *(*int32)(unsafe.Add(a, uint64(aX-8)))
	if uint32(I2) < uint32(sk) {
		goto vs
	}
	sl = I2
vt:
	if !guarded && uint64(aX-4)|(m.MemSize.Load()-uint64(aX-4+4)) >= 1<<48 {
		panic(oob{})
	}
	I3 = *(*int32)(unsafe.Add(a, uint64(aX-4)))
	if uint32(I3) < uint32(sl) {
		goto vu
	}
	sm = I3
vv:
	if !guarded && uint64(aX)|(m.MemSize.Load()-uint64(aX+4)) >= 1<<48 {
		panic(oob{})
	}
	I4 = *(*int32)(unsafe.Add(a, uint64(aX)))
	if uint32(I4) < uint32(sm) {
		goto vw
	}
	n4 = I4
vx:
	qb = Bv + 4
	if Bt&4294967292 != qb {
		aX = aX + 16
		Bv = qb
		sj = n4
		goto vp
	}
	if Bu == 0 {
		I7 = n4
		goto vy
	}
	qc = qb
	I5 = n4
vz:
	if guarded {
		if uint64(aC+(qc<<2+dW)+24) >= m.MaxMem {
			panic(oob{})
		}
	}
	iM = aC + (qc<<2 + dW) + 24
	Bw = Bu
	sn = I5
vA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(iM)|(m.MemSize.Load()-uint64(iM+4)) >= 1<<48 {
		panic(oob{})
	}
	I6 = *(*int32)(unsafe.Add(a, uint64(iM)))
	if uint32(I6) < uint32(sn) {
		goto vB
	}
	so = I6
vC:
	Bx = Bw - 1
	if Bx != 0 {
		iM = iM + 4
		Bw = Bx
		sn = so
		goto vA
	}
	I7 = so
vy:
	me = base.I64_extend_i32_u(I7)
	goto aH
c2:
	if uint64(fg) < 4097 {
		dV = fg
		fh = p9
		ep = eo
		goto X
	}
	if fg&3 != 2 {
		dV = fg
		fh = p9
		ep = eo
		goto X
	}
	Bp = fg
vD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = Bp - 2
	if guarded && uint64(cD) >= m.MaxMem || !guarded && uint64(cD)|(m.MemSize.Load()-uint64(cD+1)) >= 1<<48 {
		panic(oob{})
	}
	Bq = int64(*(*uint8)(unsafe.Add(a, uint64(cD))))
	iL = int64(uint64(p8) >> (uint(Bq) % 64))
	if guarded && uint64(cD+iL&63<<3+40) >= m.MaxMem || !guarded && uint64(cD+iL&63<<3+40)|(m.MemSize.Load()-uint64(cD+iL&63<<3+40+8)) >= 1<<48 {
		panic(oob{})
	}
	md = *(*int64)(unsafe.Add(a, uint64(cD+iL&63<<3+40)))
	if Bq == 0 {
		goto c3
	}
	if uint64(md) < 4097 {
		goto c3
	}
	if md&3 == 2 {
		Bp = md
		goto vD
	}
c3:
	dV = md
	fh = cD
	ep = base.I32_wrap_i64(iL) & 63
	goto X
vj:
	if db == 0 {
		goto vE
	}
	iK = db + base.I64_extend_i32_u(eo)&255<<3 + 40
vF:
	if guarded && uint64(iK) >= m.MaxMem || !guarded && uint64(iK)|(m.MemSize.Load()-uint64(iK+8)) >= 1<<48 {
		panic(oob{})
	}
	QT = *(*int64)(unsafe.Add(a, uint64(iK)))
	p9 = db
	fg = QT
	goto c2
vE:
	iK = iJ
	goto vF
bh:
	if guarded && uint64(iJ) >= m.MaxMem || !guarded && uint64(iJ)|(m.MemSize.Load()-uint64(iJ+8)) >= 1<<48 {
		panic(oob{})
	}
	dU = *(*int64)(unsafe.Add(a, uint64(iJ)))
	if base.B2i32(4097 <= uint64(dU))&base.B2i32(dU&3 == 2) == 0 {
		goto vG
	}
	if guarded && uint64(dU-2) >= m.MaxMem || !guarded && uint64(dU-2)|(m.MemSize.Load()-uint64(dU-2+1)) >= 1<<48 {
		panic(oob{})
	}
	QU = int64(*(*uint8)(unsafe.Add(a, uint64(dU-2))))
	if !(uint64(int64(uint64(p8)>>(uint(QU)%64))) <= 63) {
		dV = 0
		fh = 1
		ep = eo
		goto X
	}
vH:
	p9 = 0
	fg = dU
	goto c2
vG:
	Bo = 0
	if p8 == Bo {
		goto vH
	}
	dV = Bo
	fh = 1
	ep = eo
	goto X
c1:
	goto vm
vk:
	aC = dV
	goto vl
vn:
	if !guarded && m.MemSize.Load() < uint64(_consts[50]) {
		panic(oob{})
	}
	ZQ = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if ZQ != 0 {
		me = 0
		goto aH
	}
	ZR = 1
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(ZR)
	qa = 0
	m.StepsLeft = b - 1
	Fn322(m, 891745, 670, qa, qa)
	a = m.M
	b = m.StepsLeft
	me = qa
	goto aH
vo:
	qc = 0
	I5 = 0
	goto vz
vq:
	sk = sj
	goto vr
vs:
	sl = sk
	goto vt
vu:
	sm = sl
	goto vv
vw:
	n4 = sm
	goto vx
vB:
	so = sn
	goto vC
vd:
	By = iI
	goto ve
vf:
	m.StepsLeft = b - 1
	Fn1321(m, iN)
	a = m.M
	b = m.StepsLeft
	goto vg
vI:
	if mh != 0 {
		goto vJ
	}
	eq = IY
vK:
	Q6 = *(*int64)(unsafe.Add(a, uint64(dc)))
	iQ = Q6 + 16
	Q7 = 0
	BN = m.G1
	if guarded && uint64(iQ) >= m.MaxMem || !guarded && uint64(iQ)|(m.MemSize.Load()-uint64(iQ+8)) >= 1<<48 {
		panic(oob{})
	}
	Q8 = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(iQ))), base.Ui64(BN), base.Ui64(Q7)))
	if Q8 != BN {
		goto vL
	}
vM:
	mj = *(*int64)(unsafe.Add(a, uint64(dc)))
	if guarded && uint64(mj+40) >= m.MaxMem || !guarded && uint64(mj+40)|(m.MemSize.Load()-uint64(mj+40+4)) >= 1<<48 {
		panic(oob{})
	}
	ZT = *(*int32)(unsafe.Add(a, uint64(mj+40)))
	if ZT == 0 {
		goto vN
	}
	if guarded && uint64(H+720) >= m.MaxMem || !guarded && uint64(H+720)|(m.MemSize.Load()-uint64(H+720+8)) >= 1<<48 {
		panic(oob{})
	}
	d0 = *(*int64)(unsafe.Add(a, uint64(H+720)))
	if guarded && uint64(d0+320) >= m.MaxMem || !guarded && uint64(d0+320)|(m.MemSize.Load()-uint64(d0+320+8)) >= 1<<48 {
		panic(oob{})
	}
	BO = *(*int64)(unsafe.Add(a, uint64(d0+320)))
	if BO == 0 {
		goto vO
	}
	if !guarded && uint64(d0+328)|(m.MemSize.Load()-uint64(d0+328+8)) >= 1<<48 {
		panic(oob{})
	}
	Q9 = *(*int64)(unsafe.Add(a, uint64(d0+328)))
	if Q9 == 0 {
		goto vP
	}
	m.StepsLeft = b - 1
	gv = m.T0[BO].(func(*base.Module, int64) int32)(m, H)
	a = m.M
	b = m.StepsLeft
	if gv == 0 {
		goto vQ
	}
	m.StepsLeft = b - 1
	BP = Fn3267(m, base.I64_extend_i32_u(gv)<<2, 1052096)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(N)+128)) = BP
	if BP == 0 {
		goto vR
	}
	BQ = H + 1920
	Ra = *(*int64)(unsafe.Add(a, uint64(BQ)))
	iR = Ra + 16
	BR = 0
	Rb = m.G1
	if guarded && uint64(iR) >= m.MaxMem || !guarded && uint64(iR)|(m.MemSize.Load()-uint64(iR+8)) >= 1<<48 {
		panic(oob{})
	}
	Rc = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(iR))), base.Ui64(BR), base.Ui64(Rb)))
	if Rc != BR {
		goto vS
	}
vT:
	mk = *(*int64)(unsafe.Add(a, uint64(H+720)))
	if guarded && uint64(mk+328) >= m.MaxMem || !guarded && uint64(mk+328)|(m.MemSize.Load()-uint64(mk+328+8)) >= 1<<48 {
		panic(oob{})
	}
	Rd = *(*int64)(unsafe.Add(a, uint64(mk+328)))
	m.StepsLeft = b - 1
	ZU = m.T0[Rd].(func(*base.Module, int64, int64) int32)(m, H, N+120)
	a = m.M
	b = m.StepsLeft
	Re = *(*int64)(unsafe.Add(a, uint64(BQ)))
	iS = Re + 16
	Rf = 0
	BS = m.G1
	if guarded && uint64(iS) >= m.MaxMem || !guarded && uint64(iS)|(m.MemSize.Load()-uint64(iS+8)) >= 1<<48 {
		panic(oob{})
	}
	Rg = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(iS))), base.Ui64(BS), base.Ui64(Rf)))
	if Rg != BS {
		goto vU
	}
vV:
	ai = *(*int64)(unsafe.Add(a, uint64(N)+128))
	if ZU != 0 {
		sG = -1
		goto c4
	}
	Jf = gv & 3
	if Jf == 0 {
		goto vW
	}
	sy = eq
	Jg = gv
	Jh = Jf
vX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gw = Jg - 1
	if guarded && uint64(ai+base.I64_extend_i32_u(gw)<<2) >= m.MaxMem || !guarded && uint64(ai+base.I64_extend_i32_u(gw)<<2)|(m.MemSize.Load()-uint64(ai+base.I64_extend_i32_u(gw)<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	Ji = *(*int32)(unsafe.Add(a, uint64(ai+base.I64_extend_i32_u(gw)<<2)))
	if uint32(Ji) < uint32(sy) {
		goto vY
	}
	sz = Ji
vZ:
	Jj = Jh - 1
	if Jj != 0 {
		sy = sz
		Jg = gw
		Jh = Jj
		goto vX
	}
	sA = sz
	Jk = gw
v0:
	if uint32(gv) < 4 {
		sG = sA
		goto c4
	}
	sB = sA
	as = Jk - 2
v1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(ai+base.I64_extend_i32_u(as+1)<<2) >= m.MaxMem || !guarded && uint64(ai+base.I64_extend_i32_u(as+1)<<2)|(m.MemSize.Load()-uint64(ai+base.I64_extend_i32_u(as+1)<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	Jl = *(*int32)(unsafe.Add(a, uint64(ai+base.I64_extend_i32_u(as+1)<<2)))
	if uint32(Jl) < uint32(sB) {
		goto v2
	}
	sC = Jl
v3:
	if guarded && uint64(ai+base.I64_extend_i32_u(as)<<2) >= m.MaxMem || !guarded && uint64(ai+base.I64_extend_i32_u(as)<<2)|(m.MemSize.Load()-uint64(ai+base.I64_extend_i32_u(as)<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	Jm = *(*int32)(unsafe.Add(a, uint64(ai+base.I64_extend_i32_u(as)<<2)))
	if uint32(Jm) < uint32(sC) {
		goto v4
	}
	sD = Jm
v5:
	if guarded && uint64(ai+base.I64_extend_i32_u(as-1)<<2) >= m.MaxMem || !guarded && uint64(ai+base.I64_extend_i32_u(as-1)<<2)|(m.MemSize.Load()-uint64(ai+base.I64_extend_i32_u(as-1)<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	Jn = *(*int32)(unsafe.Add(a, uint64(ai+base.I64_extend_i32_u(as-1)<<2)))
	if uint32(Jn) < uint32(sD) {
		goto v6
	}
	sE = Jn
v7:
	if guarded && uint64(ai+base.I64_extend_i32_u(as-2)<<2) >= m.MaxMem || !guarded && uint64(ai+base.I64_extend_i32_u(as-2)<<2)|(m.MemSize.Load()-uint64(ai+base.I64_extend_i32_u(as-2)<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	Jo = *(*int32)(unsafe.Add(a, uint64(ai+base.I64_extend_i32_u(as-2)<<2)))
	if uint32(Jo) < uint32(sE) {
		goto v8
	}
	sF = Jo
v9:
	Jp = as - 4
	if Jp != -2 {
		sB = sF
		as = Jp
		goto v1
	}
	sG = sF
c4:
	m.StepsLeft = b - 1
	Fn3244(m, ai)
	a = m.M
	b = m.StepsLeft
	ke = sG
aI:
	if guarded && uint64(R) >= m.MaxMem || !guarded && uint64(R)|(m.MemSize.Load()-uint64(R+24)) >= 1<<48 {
		panic(oob{})
	}
	ZV = *(*int32)(unsafe.Add(a, uint64(R)+20))
	if !guarded && uint64(R)|(m.MemSize.Load()-uint64(R+36)) >= 1<<48 {
		panic(oob{})
	}
	ZW = *(*int32)(unsafe.Add(a, uint64(R)+32))
	sH = ZV + ZW
	if uint32(ke) < uint32(sH) {
		goto wa
	}
vR:
	kg = -22
bi:
	m.G0 = N + 320
	if kg != 0 {
		ba = R
		bb = H
		bc = fi
		bd = fj
		be = fk
		bf = fl
		bg = fm
		bi = kg
		bj = gs
		bk = gt
		bl = gu
		goto e
	}
	if guarded && uint64(R) >= m.MaxMem || !guarded && uint64(R)|(m.MemSize.Load()-uint64(R+108)) >= 1<<48 {
		panic(oob{})
	}
	Ju = *(*int32)(unsafe.Add(a, uint64(R)+104))
	Z1 = *(*int32)(unsafe.Add(a, uint64(R)+92))
	Jv = Ju + Z1
	Jw = *(*int32)(unsafe.Add(a, uint64(R)+68))
	Z2 = *(*int32)(unsafe.Add(a, uint64(R)+56))
	if uint32(Jv) < uint32(Jw+Z2) {
		goto wb
	}
	JB = Jw
	JC = Ju
wc:
	Z7 = *(*int32)(unsafe.Add(a, uint64(R)+96))
	JD = JC + Z7
	Z8 = *(*int32)(unsafe.Add(a, uint64(R)+60))
	if uint32(Z8+JB) <= uint32(JD) {
		goto wd
	}
	JE = JD
we:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	JF = JE + 1
	Z9 = *(*int32)(unsafe.Add(a, uint64(R)+60))
	aaa = *(*int32)(unsafe.Add(a, uint64(R)+68))
	if uint32(JF) < uint32(Z9+aaa) {
		JE = JF
		goto we
	}
wd:
	if guarded && uint64(H+720) >= m.MaxMem || !guarded && uint64(H+720)|(m.MemSize.Load()-uint64(H+720+8)) >= 1<<48 {
		panic(oob{})
	}
	mn = *(*int64)(unsafe.Add(a, uint64(H+720)))
	if guarded && uint64(mn+392) >= m.MaxMem || !guarded && uint64(mn+392)|(m.MemSize.Load()-uint64(mn+392+8)) >= 1<<48 {
		panic(oob{})
	}
	Rm = *(*int64)(unsafe.Add(a, uint64(mn+392)))
	m.StepsLeft = b - 1
	aab = m.T0[Rm].(func(*base.Module, int64, int64) int32)(m, H, R+72)
	a = m.M
	b = m.StepsLeft
	ba = R
	bb = H
	bc = fi
	bd = fj
	be = fk
	bf = fl
	bg = fm
	bi = aab
	bj = gs
	bk = gt
	bl = gu
	goto e
wf:
	if mh != 0 {
		goto wg
	}
wh:
	m.G0 = aK - -64
	goto vI
c0:
	goto wf
wg:
	Q1 = *(*int64)(unsafe.Add(a, uint64(aK)+16))
	*(*int64)(unsafe.Add(a, uint64(BA))) = Q1
	goto wh
vJ:
	n5 = IY
	aU = mh
wi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(aU) >= m.MaxMem || !guarded && uint64(aU)|(m.MemSize.Load()-uint64(aU+4)) >= 1<<48 {
		panic(oob{})
	}
	sp = *(*int32)(unsafe.Add(a, uint64(aU)))
	if sp != 0 {
		goto wj
	}
	sx = n5
wk:
	Q3 = *(*int64)(unsafe.Add(a, uint64(dc)))
	BJ = N + 312
	dZ = 0
	BK = m.G0
	aD = BK + -64
	m.G0 = aD
	if guarded && uint64(aD) >= m.MaxMem || !guarded && uint64(aD)|(m.MemSize.Load()-uint64(aD+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aD)+8)) = Q3
	if !guarded && uint64(aD)|(m.MemSize.Load()-uint64(aD+64)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aD)+56)) = dZ
	*(*int64)(unsafe.Add(a, uint64(aD)+48)) = dZ
	*(*int64)(unsafe.Add(a, uint64(aD)+40)) = dZ
	*(*int64)(unsafe.Add(a, uint64(aD)+32)) = 3
	*(*int64)(unsafe.Add(a, uint64(aD)+24)) = dZ
	Q4 = *(*int64)(unsafe.Add(a, uint64(BJ)))
	BL = Q4 + 1
	*(*int64)(unsafe.Add(a, uint64(aD)+16)) = BL
	if BL == dZ {
		mi = dZ
		goto bj
	}
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	qh = Fn15918(m, BK+-56, -1)
	a = m.M
	b = m.StepsLeft
	ZS = int32(*(*uint8)(unsafe.Add(a, uint64(aD)+32)))
	if ZS&3 != 0 {
		goto bk
	}
	BM = qh - 1026
	if 4 < uint64(BM) {
		goto bk
	}
	switch base.I32_wrap_i64(BM) - 1 {
	case 0, 1, 2:
		goto bk
	case 3:
		goto c5
	default:
	}
	*(*int64)(unsafe.Add(a, uint64(aD)+32)) = 3
	goto c5
wl:
	eq = sx
	goto vK
wj:
	if !guarded && uint64(aU+12)|(m.MemSize.Load()-uint64(aU+12+2)) >= 1<<48 {
		panic(oob{})
	}
	Q2 = int64(*(*uint16)(unsafe.Add(a, uint64(aU+12))))
	BD = 3
	dY = (Q2 + BD) & 131068
	BE = base.I64_extend_i32_u(sp)
	BF = BE & BD
	if uint32(sp) < 4 {
		goto wm
	}
	if guarded {
		if uint64(dY+aU+36)+uint64(_consts[47]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(dY+aU+36)+uint64(_consts[48]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(dY+aU+36)+uint64(_consts[49]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(dY+aU+36) >= m.MaxMem {
			panic(oob{})
		}
	}
	aY = dY + aU + 36
	BG = 0
	sq = 0
wn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(aY-12)|(m.MemSize.Load()-uint64(aY-12+4)) >= 1<<48 {
		panic(oob{})
	}
	I8 = *(*int32)(unsafe.Add(a, uint64(aY-12)))
	if uint32(I8) < uint32(sq) {
		goto wo
	}
	sr = I8
wp:
	if !guarded && uint64(aY-8)|(m.MemSize.Load()-uint64(aY-8+4)) >= 1<<48 {
		panic(oob{})
	}
	I9 = *(*int32)(unsafe.Add(a, uint64(aY-8)))
	if uint32(I9) < uint32(sr) {
		goto wq
	}
	ss = I9
wr:
	if !guarded && uint64(aY-4)|(m.MemSize.Load()-uint64(aY-4+4)) >= 1<<48 {
		panic(oob{})
	}
	Ja = *(*int32)(unsafe.Add(a, uint64(aY-4)))
	if uint32(Ja) < uint32(ss) {
		goto ws
	}
	st = Ja
wt:
	if !guarded && uint64(aY)|(m.MemSize.Load()-uint64(aY+4)) >= 1<<48 {
		panic(oob{})
	}
	Jb = *(*int32)(unsafe.Add(a, uint64(aY)))
	if uint32(Jb) < uint32(st) {
		goto wu
	}
	n6 = Jb
wv:
	qf = BG + 4
	if BE&4294967292 != qf {
		aY = aY + 16
		BG = qf
		sq = n6
		goto wn
	}
	if BF == 0 {
		sw = n6
		goto ww
	}
	qg = qf
	Jc = n6
wx:
	if guarded {
		if uint64(aU+(qg<<2+dY)+24) >= m.MaxMem {
			panic(oob{})
		}
	}
	iP = aU + (qg<<2 + dY) + 24
	BH = BF
	su = Jc
wy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(iP)|(m.MemSize.Load()-uint64(iP+4)) >= 1<<48 {
		panic(oob{})
	}
	Jd = *(*int32)(unsafe.Add(a, uint64(iP)))
	if uint32(Jd) < uint32(su) {
		goto wz
	}
	sv = Jd
wA:
	BI = BH - 1
	if BI != 0 {
		iP = iP + 4
		BH = BI
		su = sv
		goto wy
	}
	sw = sv
ww:
	if uint32(sw) < uint32(n5) {
		goto wB
	}
	Je = sw
wC:
	sx = Je
	goto wk
wm:
	qg = 0
	Jc = 0
	goto wx
wo:
	sr = sq
	goto wp
wq:
	ss = sr
	goto wr
ws:
	st = ss
	goto wt
wu:
	n6 = st
	goto wv
wz:
	sv = su
	goto wA
wB:
	Je = n5
	goto wC
wD:
	if mi != 0 {
		n5 = sx
		aU = mi
		goto wi
	}
	goto wl
bj:
	m.G0 = aD - -64
	goto wD
wE:
	if qh == 0 {
		mi = dZ
		goto bj
	}
	Q5 = *(*int64)(unsafe.Add(a, uint64(aD)+16))
	*(*int64)(unsafe.Add(a, uint64(BJ))) = Q5
	mi = qh
	goto bj
bk:
	goto wE
vL:
	m.StepsLeft = b - 1
	Fn1324(m, iQ)
	a = m.M
	b = m.StepsLeft
	goto vM
wa:
	if uint64(base.I64_extend_i32_u(sH)) <= uint64(mg) {
		kg = -22
		goto bi
	}
	Rh = m.G0
	cc = Rh - 16
	m.G0 = cc
	if !guarded && uint64(H+2073)|(m.MemSize.Load()-uint64(H+2073+1)) >= 1<<48 {
		panic(oob{})
	}
	ZX = int32(*(*uint8)(unsafe.Add(a, uint64(H+2073))))
	if ZX != 0 {
		goto aJ
	}
	if guarded && uint64(H+1800) >= m.MaxMem || !guarded && uint64(H+1800)|(m.MemSize.Load()-uint64(H+1800+8)) >= 1<<48 {
		panic(oob{})
	}
	Ri = *(*int64)(unsafe.Add(a, uint64(H+1800)))
	if Ri != 0 {
		goto aJ
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[11]) {
		panic(oob{})
	}
	Rj = *(*int64)(unsafe.Add(a, _consts[12]))
	if 7 < uint64(Rj) {
		goto aJ
	}
	ZY = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if ZY != 0 {
		goto aJ
	}
	ZZ = 1
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(ZZ)
	BT = 830351
	if guarded && uint64(cc) >= m.MaxMem || !guarded && uint64(cc)|(m.MemSize.Load()-uint64(cc+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cc))) = BT
	Jq = 72
	if !guarded && uint64(cc)|(m.MemSize.Load()-uint64(cc+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(cc)+8)) = Jq
	m.StepsLeft = b - 1
	Fn322(m, BT, Jq, 826504, cc)
	a = m.M
	b = m.StepsLeft
aJ:
	if guarded && uint64(H+212) >= m.MaxMem || !guarded && uint64(H+212)|(m.MemSize.Load()-uint64(H+212+4)) >= 1<<48 {
		panic(oob{})
	}
	Z0 = *(*int32)(unsafe.Add(a, uint64(H+212)))
	sI = Z0 + 1
wF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Jr = 0
	kf = sI - 2
	if kf < Jr {
		Jt = Jr
		goto wG
	}
	Js = sI - 1
	ml = *(*int64)(unsafe.Add(a, uint64(H+216)))
	if guarded && uint64(ml+base.I64_extend_i32_u(kf)<<8+176) >= m.MaxMem || !guarded && uint64(ml+base.I64_extend_i32_u(kf)<<8+176)|(m.MemSize.Load()-uint64(ml+base.I64_extend_i32_u(kf)<<8+176+8)) >= 1<<48 {
		panic(oob{})
	}
	Rk = *(*int64)(unsafe.Add(a, uint64(ml+base.I64_extend_i32_u(kf)<<8+176)))
	if Rk == 0 {
		sI = Js
		goto wF
	}
	Jt = Js
wG:
	m.G0 = cc + 16
	if uint32(Jt) < uint32(sH) {
		kg = 0
		goto bi
	}
	kg = -22
	goto bi
vN:
	ke = eq
	goto aI
vO:
	ke = eq
	goto aI
vP:
	ke = eq
	goto aI
vQ:
	ke = eq
	goto aI
vS:
	m.StepsLeft = b - 1
	Fn1321(m, iR)
	a = m.M
	b = m.StepsLeft
	goto vT
vU:
	m.StepsLeft = b - 1
	Fn1324(m, iS)
	a = m.M
	b = m.StepsLeft
	goto vV
vW:
	sA = eq
	Jk = gv
	goto v0
vY:
	sz = sy
	goto vZ
v2:
	sC = sB
	goto v3
v4:
	sD = sC
	goto v5
v6:
	sE = sD
	goto v7
v8:
	sF = sE
	goto v9
wb:
	dy = Jv
wH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Z3 = Fn12451(m, H, dy)
	a = m.M
	b = m.StepsLeft
	if Z3 != 0 {
		goto wI
	}
	if guarded && uint64(H+212) >= m.MaxMem || !guarded && uint64(H+212)|(m.MemSize.Load()-uint64(H+212+4)) >= 1<<48 {
		panic(oob{})
	}
	Z4 = *(*int32)(unsafe.Add(a, uint64(H+212)))
	if uint32(dy) < uint32(Z4) {
		goto wJ
	}
	Jx = 0
wK:
	if Jx == 0 {
		Jy = 0
		goto wL
	}
wI:
	Jy = 1
wL:
	if Jy == 0 {
		goto wM
	}
	ba = R
	bb = H
	bc = fi
	bd = fj
	be = fk
	bf = fl
	bg = fm
	bi = -22
	bj = gs
	bk = gt
	bl = gu
	goto e
wN:
	Z6 = *(*int32)(unsafe.Add(a, uint64(R)+104))
	JB = JA
	JC = Z6
	goto wc
wJ:
	mm = *(*int64)(unsafe.Add(a, uint64(H+216)))
	if guarded && uint64(mm+base.I64_extend_i32_u(dy)<<8+176) >= m.MaxMem || !guarded && uint64(mm+base.I64_extend_i32_u(dy)<<8+176)|(m.MemSize.Load()-uint64(mm+base.I64_extend_i32_u(dy)<<8+176+8)) >= 1<<48 {
		panic(oob{})
	}
	Rl = *(*int64)(unsafe.Add(a, uint64(mm+base.I64_extend_i32_u(dy)<<8+176)))
	Jx = base.B2i32(Rl != 0)
	goto wK
wM:
	Jz = dy + 1
	JA = *(*int32)(unsafe.Add(a, uint64(R)+68))
	Z5 = *(*int32)(unsafe.Add(a, uint64(R)+56))
	if uint32(Jz) < uint32(JA+Z5) {
		dy = Jz
		goto wH
	}
	goto wN
i2:
	base.MemoryFill64(m, cd+(qj-iT), int32(0), iT)
	goto i3
iU:
	base.MemoryFill64(m, bK+(ql-iV), int32(0), iV)
	goto iV
iW:
	n7 = -14
	goto aR
iY:
	JH = 0
	goto iZ
iJ:
	base.MemoryFill64(m, B2+(mq-iW), int32(0), iW)
	goto iK
iL:
	er = sK
	goto iM
iN:
	es = -12
	goto D
iP:
	if !guarded && m.MemSize.Load() < uint64(_consts[33]) {
		panic(oob{})
	}
	aae = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if aae != 0 {
		kh = sL
		goto ag
	}
	aaf = 1
	*(*uint8)(unsafe.Add(a, _consts[39])) = uint8(aaf)
	B8 = 0
	m.StepsLeft = b - 1
	Fn322(m, 880341, 57, B8, B8)
	a = m.M
	b = m.StepsLeft
	kh = sL
	goto ag
iQ:
	JN = 0
	goto iR
iF:
	aag = *(*int32)(unsafe.Add(a, uint64(X)+48))
	*(*int32)(unsafe.Add(a, uint64(X)+4)) = aag
	RC = *(*int64)(unsafe.Add(a, uint64(X)+52))
	*(*int64)(unsafe.Add(a, uint64(X)+8)) = RC
	aah = *(*int32)(unsafe.Add(a, uint64(X)+72))
	*(*int32)(unsafe.Add(a, uint64(X)+16)) = aah
	aai = *(*int32)(unsafe.Add(a, uint64(X)+76))
	*(*int32)(unsafe.Add(a, uint64(X)+32)) = aai
	Ca = 44
	if 281474976710612 < uint64(l3) {
		Cb = Ca
		goto wO
	}
	m.StepsLeft = b - 1
	RD = Fn255(m, l3, X+4, Ca)
	a = m.M
	b = m.StepsLeft
	Cb = RD
wO:
	if Cb == 0 {
		goto wP
	}
	JQ = -14
wQ:
	JR = JQ
	goto iG
wP:
	JQ = 0
	goto wQ
ix:
	base.MemoryFill64(m, aL+(qp-iZ), int32(0), iZ)
	goto iy
iz:
	gx = -14
	goto N
iA:
	gx = -16
	goto N
aQ:
	if guarded && uint64(mt+440) >= m.MaxMem || !guarded && uint64(mt+440)|(m.MemSize.Load()-uint64(mt+440+8)) >= 1<<48 {
		panic(oob{})
	}
	Cg = *(*int64)(unsafe.Add(a, uint64(mt+440)))
	if Cg == 0 {
		gx = J
		goto N
	}
	m.StepsLeft = b - 1
	aal = m.T0[Cg].(func(*base.Module, int64, int64) int32)(m, c, aL)
	a = m.M
	b = m.StepsLeft
	sM = aal
	goto iB
iD:
	JS = 0
	goto iE
aP:
	if guarded && uint64(mv+440) >= m.MaxMem || !guarded && uint64(mv+440)|(m.MemSize.Load()-uint64(mv+440+8)) >= 1<<48 {
		panic(oob{})
	}
	Ck = *(*int64)(unsafe.Add(a, uint64(mv+440)))
	if Ck == 0 {
		ki = JT
		goto af
	}
	m.StepsLeft = b - 1
	aao = m.T0[Ck].(func(*base.Module, int64, int64) int32)(m, c, aZ)
	a = m.M
	b = m.StepsLeft
	sN = aao
	goto iu
ip:
	base.MemoryFill64(m, aM+(qr-i4), int32(0), i4)
	goto iq
ir:
	cI = -14
	goto p
c6:
	m.StepsLeft = b - 1
	mw = Fn3267(m, Co, 1052096)
	a = m.M
	b = m.StepsLeft
	if mw == 0 {
		goto wR
	}
	RL = *(*int64)(unsafe.Add(a, uint64(i3+472)))
	m.StepsLeft = b - 1
	JU = m.T0[RL].(func(*base.Module, int64, int64, int64) int32)(m, c, aM, mw)
	a = m.M
	b = m.StepsLeft
	if JU != 0 {
		sO = JU
		goto c7
	}
	d2 = int64(*(*uint32)(unsafe.Add(a, uint64(aM)+12)))
	if 5 <= uint64(d2) {
		goto wS
	}
	Cq = l3 + 16
	if 281474976710656 < uint64(d2) {
		qs = d2
		goto c8
	}
	if uint64(281474976710656-d2) < uint64(Cq) {
		qs = d2
		goto c8
	}
	m.StepsLeft = b - 1
	RN = Fn255(m, Cq, mw, d2)
	a = m.M
	b = m.StepsLeft
	qs = RN
c8:
	if qs == 0 {
		goto wT
	}
	JV = -14
wU:
	sO = JV
c7:
	m.StepsLeft = b - 1
	Fn3244(m, mw)
	a = m.M
	b = m.StepsLeft
	cI = sO
	goto p
it:
	aau = *(*int32)(unsafe.Add(a, uint64(aM)+12))
	if aau != 2 {
		cI = kj
		goto p
	}
	aav = *(*int32)(unsafe.Add(a, uint64(aM)+8))
	if aav != 2 {
		cI = kj
		goto p
	}
	Co = 2
	goto c6
is:
	aas = *(*int32)(unsafe.Add(a, uint64(aM)+12))
	if aas != 4 {
		cI = kj
		goto p
	}
	aat = *(*int32)(unsafe.Add(a, uint64(aM)+8))
	if aat != 3 {
		cI = kj
		goto p
	}
	Co = 4
	goto c6
wR:
	cI = -12
	goto p
wS:
	RM = m.G0
	Cp = 16
	dd = RM - Cp
	m.G0 = dd
	if guarded && uint64(dd) >= m.MaxMem || !guarded && uint64(dd)|(m.MemSize.Load()-uint64(dd+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dd)+8)) = d2
	*(*int32)(unsafe.Add(a, uint64(dd))) = 4
	m.StepsLeft = b - 1
	Fn322(m, 210039, 234, 210052, dd)
	a = m.M
	b = m.StepsLeft
	m.G0 = dd + Cp
	sO = -14
	goto c7
wT:
	JV = 0
	goto wU
ii:
	base.MemoryFill64(m, aV+(qu-i6), int32(0), i6)
	goto ij
ik:
	cJ = -14
	goto o
c9:
	m.StepsLeft = b - 1
	my = Fn3268(m, mx, 1060032)
	a = m.M
	b = m.StepsLeft
	if my == 0 {
		goto wV
	}
	if 2147483648 <= uint64(mx) {
		goto wW
	}
	m.StepsLeft = b - 1
	RQ = Fn8318(m, my, l3+16, mx)
	a = m.M
	b = m.StepsLeft
	if RQ == 0 {
		Cv = my
		goto wX
	}
da:
	m.StepsLeft = b - 1
	Fn3244(m, my)
	a = m.M
	b = m.StepsLeft
	Cv = -14
wX:
	i7 = Cv
wY:
	if 18446744073709547521 <= uint64(i7) {
		goto wZ
	}
	RR = *(*int64)(unsafe.Add(a, uint64(i5+480)))
	m.StepsLeft = b - 1
	aaD = m.T0[RR].(func(*base.Module, int64, int64, int64) int32)(m, c, aV, i7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3244(m, i7)
	a = m.M
	b = m.StepsLeft
	cJ = aaD
	goto o
im:
	aaz = *(*int32)(unsafe.Add(a, uint64(aV)+12))
	if aaz != 2 {
		cJ = kk
		goto o
	}
	aaA = *(*int32)(unsafe.Add(a, uint64(aV)+8))
	if aaA != 2 {
		cJ = kk
		goto o
	}
	mx = 2
	goto c9
il:
	aax = *(*int32)(unsafe.Add(a, uint64(aV)+12))
	if aax != 4 {
		cJ = kk
		goto o
	}
	aay = *(*int32)(unsafe.Add(a, uint64(aV)+8))
	if aay != 3 {
		cJ = kk
		goto o
	}
	mx = 4
	goto c9
wV:
	i7 = -12
	goto wY
wW:
	if !guarded && m.MemSize.Load() < uint64(_consts[53]) {
		panic(oob{})
	}
	aaB = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if aaB != 0 {
		goto da
	}
	aaC = 1
	*(*uint8)(unsafe.Add(a, _consts[54])) = uint8(aaC)
	Cu = 0
	m.StepsLeft = b - 1
	Fn322(m, 216555, 57, Cu, Cu)
	a = m.M
	b = m.StepsLeft
	goto da
wZ:
	cJ = base.I32_wrap_i64(i7)
	goto o
ib:
	base.MemoryFill64(m, Cw+(mz-i8), int32(0), i8)
	goto ic
id:
	if qv == 0 {
		a0 = V
		goto B
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[40]) {
		panic(oob{})
	}
	cE = *(*int64)(unsafe.Add(a, _consts[41]))
	if cE == 0 {
		a0 = V
		goto B
	}
	if guarded && uint64(cE) >= m.MaxMem || !guarded && uint64(cE)|(m.MemSize.Load()-uint64(cE+8)) >= 1<<48 {
		panic(oob{})
	}
	CA = *(*int64)(unsafe.Add(a, uint64(cE)))
	if CA == 0 {
		a0 = V
		goto B
	}
	if !guarded && uint64(cE+16)|(m.MemSize.Load()-uint64(cE+16+8)) >= 1<<48 {
		panic(oob{})
	}
	RT = *(*int64)(unsafe.Add(a, uint64(cE+16)))
	if RT == 0 {
		a0 = V
		goto B
	}
	m.StepsLeft = b - 1
	et = m.T0[CA].(func(*base.Module, int64) int32)(m, qv)
	a = m.M
	b = m.StepsLeft
	JW = *(*int32)(unsafe.Add(a, uint64(aE)+12))
	if JW == 0 {
		goto db
	}
	if JW == et {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint64(aE)+12)) = 0
	cG = V
bl:
	sP = -14
	qy = 8
	if 281474976710648 < uint64(l3) {
		CE = qy
		goto w0
	}
	m.StepsLeft = b - 1
	RX = Fn255(m, l3, aE+qy, qy)
	a = m.M
	b = m.StepsLeft
	CE = RX
w0:
	if CE != 0 {
		aQ = sP
		aN = cG
		goto d
	}
	sQ = *(*int32)(unsafe.Add(a, uint64(aE)+12))
	if sQ == 0 {
		goto w1
	}
	if 268435456 <= uint32(sQ) {
		goto w2
	}
	CG = l3 + 8
	i9 = base.I64_extend_i32_u(sQ) << 3
	if 281474976710656 < uint64(i9) {
		qz = i9
		goto dc
	}
	if uint64(281474976710656-i9) < uint64(CG) {
		qz = i9
		goto dc
	}
	m.StepsLeft = b - 1
	RY = Fn255(m, CG, cG, i9)
	a = m.M
	b = m.StepsLeft
	qz = RY
dc:
	if qz == 0 {
		goto w3
	}
	JZ = -14
w4:
	aQ = JZ
	aN = cG
d:
	m.StepsLeft = b - 1
	Fn3244(m, aN)
	a = m.M
	b = m.StepsLeft
	J0 = aQ
	goto ie
B:
	kl = -95
	cF = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if cF == 0 {
		aQ = kl
		aN = a0
		goto d
	}
	if guarded && uint64(cF+264) >= m.MaxMem || !guarded && uint64(cF+264)|(m.MemSize.Load()-uint64(cF+264+8)) >= 1<<48 {
		panic(oob{})
	}
	CC = *(*int64)(unsafe.Add(a, uint64(cF+264)))
	if CC == 0 {
		aQ = kl
		aN = a0
		goto d
	}
	if !guarded && uint64(cF+544)|(m.MemSize.Load()-uint64(cF+544+8)) >= 1<<48 {
		panic(oob{})
	}
	RV = *(*int64)(unsafe.Add(a, uint64(cF+544)))
	if RV == 0 {
		aQ = kl
		aN = a0
		goto d
	}
	m.StepsLeft = b - 1
	eu = m.T0[CC].(func(*base.Module, int64, int32) int32)(m, c, 7)
	a = m.M
	b = m.StepsLeft
	JY = *(*int32)(unsafe.Add(a, uint64(aE)+12))
	if JY == 0 {
		goto dd
	}
	if eu == JY {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint64(aE)+12)) = 0
	cG = a0
	goto bl
db:
	if et < 0 {
		goto w5
	}
	JX = -12
	if 268435455 < uint32(et) {
		aQ = JX
		aN = V
		goto d
	}
	if et == 0 {
		goto w6
	}
	m.StepsLeft = b - 1
	qw = Fn3267(m, base.I64_extend_i32_u(et<<3), 265664)
	a = m.M
	b = m.StepsLeft
	if qw == 0 {
		aQ = JX
		aN = V
		goto d
	}
	*(*int32)(unsafe.Add(a, uint64(aE)+12)) = et
	RU = *(*int64)(unsafe.Add(a, uint64(cE+16)))
	m.StepsLeft = b - 1
	aaG = m.T0[RU].(func(*base.Module, int64, int64, int64) int32)(m, qv, aE+8, qw)
	a = m.M
	b = m.StepsLeft
	mA = qw
	n8 = aaG
w7:
	if n8 == 0 {
		cG = mA
		goto bl
	}
	if n8 != -95 {
		aQ = n8
		aN = mA
		goto d
	}
	a0 = mA
	goto B
w5:
	mA = V
	n8 = et
	goto w7
w6:
	aaE = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if aaE != 0 {
		a0 = V
		goto B
	}
	aaF = 1
	*(*uint8)(unsafe.Add(a, _consts[55])) = uint8(aaF)
	CB = 0
	m.StepsLeft = b - 1
	Fn322(m, 880206, 2581, CB, CB)
	a = m.M
	b = m.StepsLeft
	a0 = V
	goto B
dd:
	if eu < 0 {
		goto w8
	}
	if 268435455 < uint32(eu) {
		goto w9
	}
	if eu == 0 {
		goto xa
	}
	m.StepsLeft = b - 1
	qx = Fn3267(m, base.I64_extend_i32_u(eu<<3), 265664)
	a = m.M
	b = m.StepsLeft
	if qx == 0 {
		goto xb
	}
	*(*int32)(unsafe.Add(a, uint64(aE)+12)) = eu
	RW = *(*int64)(unsafe.Add(a, uint64(cF+544)))
	m.StepsLeft = b - 1
	m.T0[RW].(func(*base.Module, int64, int64, int64))(m, c, aE+8, qx)
	a = m.M
	b = m.StepsLeft
	cG = qx
	goto bl
w8:
	aQ = eu
	aN = a0
	goto d
w9:
	aQ = -12
	aN = a0
	goto d
xa:
	if !guarded && m.MemSize.Load() < uint64(_consts[56]) {
		panic(oob{})
	}
	aaH = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if aaH != 0 {
		aQ = kl
		aN = a0
		goto d
	}
	aaI = 1
	*(*uint8)(unsafe.Add(a, _consts[55])) = uint8(aaI)
	CD = 0
	m.StepsLeft = b - 1
	Fn322(m, 880206, 2581, CD, CD)
	a = m.M
	b = m.StepsLeft
	aQ = kl
	aN = a0
	goto d
xb:
	aQ = -12
	aN = 0
	goto d
w1:
	aQ = 0
	aN = cG
	goto d
w2:
	if !guarded && m.MemSize.Load() < uint64(_consts[33]) {
		panic(oob{})
	}
	aaJ = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if aaJ != 0 {
		aQ = sP
		aN = cG
		goto d
	}
	aaK = 1
	*(*uint8)(unsafe.Add(a, _consts[39])) = uint8(aaK)
	CF = 0
	m.StepsLeft = b - 1
	Fn322(m, 880341, 57, CF, CF)
	a = m.M
	b = m.StepsLeft
	aQ = sP
	aN = cG
	goto d
w3:
	JZ = 0
	goto w4
h3:
	base.MemoryFill64(m, qA+(mB-ja), int32(0), ja)
	goto h4
h5:
	kn = -14
	goto ae
h6:
	kn = -22
	goto ae
h8:
	R7 = m.G0
	A = R7 - 624
	m.G0 = A
	base.MemoryFill64(m, A+112, int32(0), int64(512))
	df = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(df+496) >= m.MaxMem || !guarded && uint64(df+496)|(m.MemSize.Load()-uint64(df+496+8)) >= 1<<48 {
		panic(oob{})
	}
	R8 = *(*int64)(unsafe.Add(a, uint64(df+496)))
	if R8 == 0 {
		ob = J
		goto bm
	}
	if guarded && uint64(df+488) >= m.MaxMem || !guarded && uint64(df+488)|(m.MemSize.Load()-uint64(df+488+8)) >= 1<<48 {
		panic(oob{})
	}
	R9 = *(*int64)(unsafe.Add(a, uint64(df+488)))
	if R9 == 0 {
		ob = J
		goto bm
	}
	C5 = base.I64_extend_i32_u(int32(128))
	if guarded {
		if uint64(bL+16) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(A+112) >= m.MaxMem {
			panic(oob{})
		}
	}
	dg = bL + 16
	mL = 1
	fB = A + 112
xc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(dg)|(m.MemSize.Load()-uint64(dg+4)) >= 1<<48 {
		panic(oob{})
	}
	C6 = int64(*(*uint32)(unsafe.Add(a, uint64(dg))))
	if !guarded && uint64(fB)|(m.MemSize.Load()-uint64(fB+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(fB))) = C6
	if uint64(mL) < uint64(C5) {
		goto xd
	}
xe:
	C7 = 8
	if uint64(mL+1) < uint64(C5) {
		dg = dg + C7
		mL = mL + 2
		fB = fB + C7
		goto xc
	}
	if guarded {
		if uint64(A+112) >= m.MaxMem {
			panic(oob{})
		}
	}
	Kb = 0
	jc = A + 112
	C8 = base.I64_extend_i32_u(int32(64))
xf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(jc)|(m.MemSize.Load()-uint64(jc+8)) >= 1<<48 {
		panic(oob{})
	}
	Sb = *(*int64)(unsafe.Add(a, uint64(jc)))
	m.StepsLeft = b - 1
	Sc = Fn8380(m, Sb)
	a = m.M
	b = m.StepsLeft
	Kc = Kb + base.I32_wrap_i64(Sc)
	C9 = C8 - 1
	if C9 != 0 {
		Kb = Kc
		jc = jc + 8
		C8 = C9
		goto xf
	}
	Da = base.I64_extend_i32_s(Kc)
	dh = 0
	if Da|dh == dh {
		goto xg
	}
	qF = Da
	qH = dh
	qI = 92
	qK = dh
	qL = dh
	qM = dh
	qE = qF
	qG = qH
	mM = qI
	qJ = qK
	Db = qL
	Dc = qM
xh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Dd = 63
	De = 0
	jd = 1
	Df = De - qE&jd
	Dg = mM & Df
	qN = Dg + Dc
	Dh = Db + Df&qJ + base.I64_extend_i32_u(base.B2i32(uint64(qN) < uint64(Dg)))
	Di = qG<<(uint(Dd)%64) | int64(uint64(qE)>>(uint(jd)%64))
	Dj = int64(uint64(qG) >> (uint(jd) % 64))
	if Di|Dj != De {
		qF = Di
		qH = Dj
		qI = mM << (uint(jd) % 64)
		qK = int64(uint64(mM)>>(uint(Dd)%64)) | qJ<<(uint(jd)%64)
		qL = Dh
		qM = qN
		qE = qF
		qG = qH
		mM = qI
		qJ = qK
		Db = qL
		Dc = qM
		goto xh
	}
	Dk = Dh
	Dl = qN
xi:
	if guarded && uint64(A) >= m.MaxMem || !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(A))) = Dl
	if !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(A)+8)) = Dk
	Sd = *(*int64)(unsafe.Add(a, uint64(A)))
	Se = *(*int64)(unsafe.Add(a, uint64(A)+8))
	if Se != 0 {
		goto xj
	}
	Dm = Sd
xk:
	m.StepsLeft = b - 1
	mN = Fn3267(m, Dm, 3264)
	a = m.M
	b = m.StepsLeft
	if mN == 0 {
		goto xl
	}
	mO = 4096
	if !guarded && uint64(A+112)|(m.MemSize.Load()-uint64(A+112+8)) >= 1<<48 {
		panic(oob{})
	}
	Sf = *(*int64)(unsafe.Add(a, uint64(A+112)))
	Dn = Sf & -1
	if Dn == 0 {
		goto xm
	}
	mP = Dn
	Dq = 0
xn:
	Kd = base.I32_wrap_i64(mP)
	if Kd != 0 {
		goto xo
	}
	fD = int64(uint64(mP) >> 32)
xp:
	aaU = base.B2i32(fD&65535 == 0)
	if fD&65535 == 0 {
		goto xq
	}
	fE = fD
xr:
	aaV = base.B2i32(fE&255 == 0)
	if fE&255 == 0 {
		goto xs
	}
	fF = fE
xt:
	aaW = base.B2i32(fF&15 == 0)
	if fF&15 == 0 {
		goto xu
	}
	fG = fF
xv:
	aaX = base.B2i32(fG&3 == 0)
	if fG&3 == 0 {
		goto xw
	}
	Dr = fG
xx:
	if Kd != 0 {
		goto xy
	}
	sZ = 32
xz:
	if fD&65535 == 0 {
		goto xA
	}
	s0 = sZ
xB:
	if fE&255 == 0 {
		goto xC
	}
	s1 = s0
xD:
	if fF&15 == 0 {
		goto xE
	}
	s2 = s1
xF:
	if fG&3 == 0 {
		goto xG
	}
	Ke = s2
xH:
	Ds = Dq + base.I64_extend_i32_u((base.I32_wrap_i64(Dr)^-1)&1+Ke)
	if uint64(Ds) < uint64(mO) {
		goto xI
	}
	Dt = mO
xJ:
	qP = Dt
xK:
	Kf = base.I32_wrap_i64(qP)
	if uint32(Kf) <= 4095 {
		goto xL
	}
xM:
	Kp = 0
xN:
	m.StepsLeft = b - 1
	Fn3244(m, mN)
	a = m.M
	b = m.StepsLeft
	ob = Kp
bm:
	m.G0 = A + 624
	kn = ob
	goto ae
h7:
	J2 = 0
	R0 = m.G0
	ap = R0 - 608
	m.G0 = ap
	base.MemoryFill64(m, ap+96, J2, int64(512))
	mC = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(mC+488) >= m.MaxMem || !guarded && uint64(mC+488)|(m.MemSize.Load()-uint64(mC+488+8)) >= 1<<48 {
		panic(oob{})
	}
	R1 = *(*int64)(unsafe.Add(a, uint64(mC+488)))
	if R1 == 0 {
		goto xO
	}
	CK = base.I64_extend_i32_u(int32(128))
	if guarded {
		if uint64(bL+16) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(ap+96) >= m.MaxMem {
			panic(oob{})
		}
	}
	de = bL + 16
	mD = 1
	fp = ap + 96
xP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(de)|(m.MemSize.Load()-uint64(de+4)) >= 1<<48 {
		panic(oob{})
	}
	CL = int64(*(*uint32)(unsafe.Add(a, uint64(de))))
	if !guarded && uint64(fp)|(m.MemSize.Load()-uint64(fp+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(fp))) = CL
	if uint64(mD) < uint64(CK) {
		goto xQ
	}
xR:
	CM = 8
	if uint64(mD+1) < uint64(CK) {
		de = de + CM
		mD = mD + 2
		fp = fp + CM
		goto xP
	}
	mE = 4096
	if guarded && uint64(ap+96) >= m.MaxMem || !guarded && uint64(ap+96)|(m.MemSize.Load()-uint64(ap+96+8)) >= 1<<48 {
		panic(oob{})
	}
	R3 = *(*int64)(unsafe.Add(a, uint64(ap+96)))
	CN = R3 & -1
	if CN == 0 {
		goto xS
	}
	mF = CN
	CQ = 0
xT:
	J3 = base.I32_wrap_i64(mF)
	if J3 != 0 {
		goto xU
	}
	fr = int64(uint64(mF) >> 32)
xV:
	aaM = base.B2i32(fr&65535 == 0)
	if fr&65535 == 0 {
		goto xW
	}
	fs = fr
xX:
	aaN = base.B2i32(fs&255 == 0)
	if fs&255 == 0 {
		goto xY
	}
	ft = fs
xZ:
	aaO = base.B2i32(ft&15 == 0)
	if ft&15 == 0 {
		goto x0
	}
	fu = ft
x1:
	aaP = base.B2i32(fu&3 == 0)
	if fu&3 == 0 {
		goto x2
	}
	CR = fu
x3:
	if J3 != 0 {
		goto x4
	}
	sR = 32
x5:
	if fr&65535 == 0 {
		goto x6
	}
	sS = sR
x7:
	if fs&255 == 0 {
		goto x8
	}
	sT = sS
x9:
	if ft&15 == 0 {
		goto ya
	}
	sU = sT
yb:
	if fu&3 == 0 {
		goto yc
	}
	J4 = sU
yd:
	CS = CQ + base.I64_extend_i32_u((base.I32_wrap_i64(CR)^-1)&1+J4)
	if uint64(CS) < uint64(mE) {
		goto ye
	}
	CT = mE
yf:
	qC = CT
yg:
	J5 = base.I32_wrap_i64(qC)
	if 4095 < uint32(J5) {
		km = J2
		goto aK
	}
	J6 = J5
	mG = l3 + 520
	CU = qC
yh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	base.MemoryFill64(m, ap+8, int32(0), int64(88))
	if guarded && uint64(ap) >= m.MaxMem || !guarded && uint64(ap)|(m.MemSize.Load()-uint64(ap+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(ap)+4)) = 14
	mH = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(mH+488) >= m.MaxMem || !guarded && uint64(mH+488)|(m.MemSize.Load()-uint64(mH+488+8)) >= 1<<48 {
		panic(oob{})
	}
	R4 = *(*int64)(unsafe.Add(a, uint64(mH+488)))
	m.StepsLeft = b - 1
	J7 = m.T0[R4].(func(*base.Module, int64, int32, int64) int32)(m, c, J6, ap+4)
	a = m.M
	b = m.StepsLeft
	if J7 != 0 {
		km = J7
		goto aK
	}
	CV = 92
	if 281474976710564 < uint64(mG) {
		CW = CV
		goto yi
	}
	m.StepsLeft = b - 1
	R5 = Fn255(m, mG, ap+4, CV)
	a = m.M
	b = m.StepsLeft
	CW = R5
yi:
	if CW != 0 {
		goto yj
	}
	fv = 4096
	mI = (CU + 1) & 4294967295
	if uint64(fv) <= uint64(mI) {
		mK = fv
		goto de
	}
	CX = int64(uint64(mI) >> 6)
	jb = ap + 96 + CX<<3
	if guarded && uint64(jb) >= m.MaxMem || !guarded && uint64(jb)|(m.MemSize.Load()-uint64(jb+8)) >= 1<<48 {
		panic(oob{})
	}
	R6 = *(*int64)(unsafe.Add(a, uint64(jb)))
	CY = R6 & (int64(-1) << (uint(mI) % 64))
	if CY == 0 {
		goto yk
	}
	mJ = CY
	C1 = mI & -64
yl:
	J8 = base.I32_wrap_i64(mJ)
	if J8 != 0 {
		goto ym
	}
	fx = int64(uint64(mJ) >> 32)
yn:
	aaQ = base.B2i32(fx&65535 == 0)
	if fx&65535 == 0 {
		goto yo
	}
	fy = fx
yp:
	aaR = base.B2i32(fy&255 == 0)
	if fy&255 == 0 {
		goto yq
	}
	fz = fy
yr:
	aaS = base.B2i32(fz&15 == 0)
	if fz&15 == 0 {
		goto ys
	}
	fA = fz
yt:
	aaT = base.B2i32(fA&3 == 0)
	if fA&3 == 0 {
		goto yu
	}
	C2 = fA
yv:
	if J8 != 0 {
		goto yw
	}
	sV = 32
yx:
	if fx&65535 == 0 {
		goto yy
	}
	sW = sV
yz:
	if fy&255 == 0 {
		goto yA
	}
	sX = sW
yB:
	if fz&15 == 0 {
		goto yC
	}
	sY = sX
yD:
	if fA&3 == 0 {
		goto yE
	}
	J9 = sY
yF:
	C3 = C1 + base.I64_extend_i32_u((base.I32_wrap_i64(C2)^-1)&1+J9)
	if uint64(C3) < uint64(fv) {
		goto yG
	}
	C4 = fv
yH:
	mK = C4
de:
	Ka = base.I32_wrap_i64(mK)
	if uint32(Ka) < 4096 {
		J6 = Ka
		mG = mG + 92
		CU = mK
		goto yh
	}
	km = 0
aK:
	m.G0 = ap + 608
	kn = km
	goto ae
xO:
	km = -95
	goto aK
xQ:
	if !guarded && uint64(de+4)|(m.MemSize.Load()-uint64(de+4+4)) >= 1<<48 {
		panic(oob{})
	}
	R2 = int64(*(*uint32)(unsafe.Add(a, uint64(de+4))))
	*(*int64)(unsafe.Add(a, uint64(fp))) = R2<<32 | CL
	goto xR
xS:
	fq = ap + 104
	CO = 0
yI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qB = CO - -64
	if uint64(mE) <= uint64(qB) {
		qC = mE
		goto yg
	}
	if guarded && uint64(fq) >= m.MaxMem || !guarded && uint64(fq)|(m.MemSize.Load()-uint64(fq+8)) >= 1<<48 {
		panic(oob{})
	}
	CP = *(*int64)(unsafe.Add(a, uint64(fq)))
	if CP == 0 {
		fq = fq + 8
		CO = qB
		goto yI
	}
	mF = CP
	CQ = qB
	goto xT
xU:
	fr = mF
	goto xV
xW:
	fs = int64(uint64(fr) >> 16)
	goto xX
xY:
	ft = int64(uint64(fs) >> 8)
	goto xZ
x0:
	fu = int64(uint64(ft) >> 4)
	goto x1
x2:
	CR = int64(uint64(fu) >> 2)
	goto x3
x4:
	sR = 0
	goto x5
x6:
	sS = sR | 16
	goto x7
x8:
	sT = sS | 8
	goto x9
ya:
	sU = sT | 4
	goto yb
yc:
	J4 = sU + 2
	goto yd
ye:
	CT = CS
	goto yf
yj:
	km = -14
	goto aK
yk:
	fw = jb + 8
	CZ = CX << 6
yJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qD = CZ - -64
	if uint64(fv) <= uint64(qD) {
		mK = fv
		goto de
	}
	if guarded && uint64(fw) >= m.MaxMem || !guarded && uint64(fw)|(m.MemSize.Load()-uint64(fw+8)) >= 1<<48 {
		panic(oob{})
	}
	C0 = *(*int64)(unsafe.Add(a, uint64(fw)))
	if C0 == 0 {
		fw = fw + 8
		CZ = qD
		goto yJ
	}
	mJ = C0
	C1 = qD
	goto yl
ym:
	fx = mJ
	goto yn
yo:
	fy = int64(uint64(fx) >> 16)
	goto yp
yq:
	fz = int64(uint64(fy) >> 8)
	goto yr
ys:
	fA = int64(uint64(fz) >> 4)
	goto yt
yu:
	C2 = int64(uint64(fA) >> 2)
	goto yv
yw:
	sV = 0
	goto yx
yy:
	sW = sV | 16
	goto yz
yA:
	sX = sW | 8
	goto yB
yC:
	sY = sX | 4
	goto yD
yE:
	J9 = sY + 2
	goto yF
yG:
	C4 = C3
	goto yH
xd:
	if !guarded && uint64(dg+4)|(m.MemSize.Load()-uint64(dg+4+4)) >= 1<<48 {
		panic(oob{})
	}
	Sa = int64(*(*uint32)(unsafe.Add(a, uint64(dg+4))))
	*(*int64)(unsafe.Add(a, uint64(fB))) = Sa<<32 | C6
	goto xe
xg:
	Dk = dh
	Dl = dh
	goto xi
xj:
	Dm = -1
	goto xk
xl:
	ob = -12
	goto bm
aL:
	fN = qR & 4095
	qU = mN
	DI = 0
yK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mV = base.I64_extend32_s(DI)
	if uint64(fN) <= uint64(mV) {
		mX = fN
		goto df
	}
	DJ = int64(uint64(mV) >> 6)
	jg = A + 112 + DJ<<3
	if guarded && uint64(jg) >= m.MaxMem || !guarded && uint64(jg)|(m.MemSize.Load()-uint64(jg+8)) >= 1<<48 {
		panic(oob{})
	}
	Sj = *(*int64)(unsafe.Add(a, uint64(jg)))
	DK = Sj & (int64(-1) << (uint(mV) % 64))
	if DK == 0 {
		goto yL
	}
	mW = DK
	DN = mV & -64
yM:
	Km = base.I32_wrap_i64(mW)
	if Km != 0 {
		goto yN
	}
	fP = int64(uint64(mW) >> 32)
yO:
	abp = base.B2i32(fP&65535 == 0)
	if fP&65535 == 0 {
		goto yP
	}
	fQ = fP
yQ:
	abq = base.B2i32(fQ&255 == 0)
	if fQ&255 == 0 {
		goto yR
	}
	fR = fQ
yS:
	abr = base.B2i32(fR&15 == 0)
	if fR&15 == 0 {
		goto yT
	}
	fS = fR
yU:
	abs = base.B2i32(fS&3 == 0)
	if fS&3 == 0 {
		goto yV
	}
	DO = fS
yW:
	if Km != 0 {
		goto yX
	}
	ts = 32
yY:
	if fP&65535 == 0 {
		goto yZ
	}
	tt = ts
y0:
	if fQ&255 == 0 {
		goto y1
	}
	tu = tt
y2:
	if fR&15 == 0 {
		goto y3
	}
	tv = tu
y4:
	if fS&3 == 0 {
		goto y5
	}
	Kn = tv
y6:
	DP = DN + base.I64_extend_i32_u((base.I32_wrap_i64(DO)^-1)&1+Kn)
	if uint64(DP) < uint64(fN) {
		goto y7
	}
	DQ = fN
y8:
	mX = DQ
df:
	Ko = base.I32_wrap_i64(mX)
	if uint32(n9) <= uint32(Ko) {
		Kp = oa
		goto xN
	}
	mY = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(mY+496) >= m.MaxMem || !guarded && uint64(mY+496)|(m.MemSize.Load()-uint64(mY+496+8)) >= 1<<48 {
		panic(oob{})
	}
	Sk = *(*int64)(unsafe.Add(a, uint64(mY+496)))
	m.StepsLeft = b - 1
	abt = m.T0[Sk].(func(*base.Module, int64, int32, int64) int32)(m, c, Ko, qU)
	a = m.M
	b = m.StepsLeft
	qU = qU + 92
	DI = mX + 1
	goto yK
xm:
	fC = A + 120
	Do = 0
y9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qO = Do - -64
	if uint64(mO) <= uint64(qO) {
		qP = mO
		goto xK
	}
	if guarded && uint64(fC) >= m.MaxMem || !guarded && uint64(fC)|(m.MemSize.Load()-uint64(fC+8)) >= 1<<48 {
		panic(oob{})
	}
	Dp = *(*int64)(unsafe.Add(a, uint64(fC)))
	if Dp == 0 {
		fC = fC + 8
		Do = qO
		goto y9
	}
	mP = Dp
	Dq = qO
	goto xn
xo:
	fD = mP
	goto xp
xq:
	fE = int64(uint64(fD) >> 16)
	goto xr
xs:
	fF = int64(uint64(fE) >> 8)
	goto xt
xu:
	fG = int64(uint64(fF) >> 4)
	goto xv
xw:
	Dr = int64(uint64(fG) >> 2)
	goto xx
xy:
	sZ = 0
	goto xz
xA:
	s0 = sZ | 16
	goto xB
xC:
	s1 = s0 | 8
	goto xD
xE:
	s2 = s1 | 4
	goto xF
xG:
	Ke = s2 + 2
	goto xH
xI:
	Dt = Ds
	goto xJ
xL:
	Du = c + 720
	qQ = mN
	qR = qP
	mQ = l3 + 520
	n9 = Kf
za:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	base.MemoryFill64(m, A+20, int32(0), int64(92))
	mR = *(*int64)(unsafe.Add(a, uint64(Du)))
	if guarded && uint64(mR+488) >= m.MaxMem || !guarded && uint64(mR+488)|(m.MemSize.Load()-uint64(mR+488+8)) >= 1<<48 {
		panic(oob{})
	}
	Sg = *(*int64)(unsafe.Add(a, uint64(mR+488)))
	m.StepsLeft = b - 1
	Kg = m.T0[Sg].(func(*base.Module, int64, int32, int64) int32)(m, c, n9, qQ)
	a = m.M
	b = m.StepsLeft
	if Kg != 0 {
		oa = Kg
		goto aL
	}
	Dv = A + 20
	qS = 92
	if 281474976710564 < uint64(mQ) {
		je = qS
		goto zb
	}
	Dw = 0
	m.StepsLeft = b - 1
	Dx = Fn254(m, Dv, mQ, qS)
	a = m.M
	b = m.StepsLeft
	if Dx == Dw {
		Dy = Dw
		goto zc
	}
	je = Dx
zb:
	if je != 0 {
		goto zd
	}
ze:
	Dy = je
zc:
	if Dy != 0 {
		goto zf
	}
	aaY = *(*int32)(unsafe.Add(a, uint64(A)+24))
	Kh = base.B2i32(aaY != 0)
	aaZ = *(*int32)(unsafe.Add(a, uint64(A)+28))
	if aaZ != 0 {
		goto zg
	}
	s3 = Kh
zh:
	aa0 = *(*int32)(unsafe.Add(a, uint64(A)+32))
	if aa0 != 0 {
		goto zi
	}
	s4 = s3
zj:
	aa1 = *(*int32)(unsafe.Add(a, uint64(A)+36))
	if aa1 != 0 {
		goto zk
	}
	s5 = s4
zl:
	aa2 = *(*int32)(unsafe.Add(a, uint64(A)+40))
	if aa2 != 0 {
		goto zm
	}
	s6 = s5
zn:
	aa3 = *(*int32)(unsafe.Add(a, uint64(A)+44))
	if aa3 != 0 {
		goto zo
	}
	s7 = s6
zp:
	aa4 = *(*int32)(unsafe.Add(a, uint64(A)+48))
	if aa4 != 0 {
		goto zq
	}
	s8 = s7
zr:
	aa5 = *(*int32)(unsafe.Add(a, uint64(A)+52))
	if aa5 != 0 {
		goto zs
	}
	s9 = s8
zt:
	aa6 = *(*int32)(unsafe.Add(a, uint64(A)+56))
	if aa6 != 0 {
		goto zu
	}
	ta = s9
zv:
	aa7 = *(*int32)(unsafe.Add(a, uint64(A)+60))
	if aa7 != 0 {
		goto zw
	}
	tb = ta
zx:
	aa8 = *(*int32)(unsafe.Add(a, uint64(A)+64))
	if aa8 != 0 {
		goto zy
	}
	tc = tb
zz:
	aa9 = *(*int32)(unsafe.Add(a, uint64(A)+68))
	if aa9 != 0 {
		goto zA
	}
	td = tc
zB:
	aba = *(*int32)(unsafe.Add(a, uint64(A)+72))
	if aba != 0 {
		goto zC
	}
	te = td
zD:
	abb = *(*int32)(unsafe.Add(a, uint64(A)+76))
	if abb != 0 {
		goto zE
	}
	tf = te
zF:
	abc = *(*int32)(unsafe.Add(a, uint64(A)+80))
	if abc != 0 {
		goto zG
	}
	tg = tf
zH:
	abd = *(*int32)(unsafe.Add(a, uint64(A)+84))
	if abd != 0 {
		goto zI
	}
	th = tg
zJ:
	abe = *(*int32)(unsafe.Add(a, uint64(A)+88))
	if abe != 0 {
		goto zK
	}
	ti = th
zL:
	abf = *(*int32)(unsafe.Add(a, uint64(A)+92))
	if abf != 0 {
		goto zM
	}
	tj = ti
zN:
	abg = *(*int32)(unsafe.Add(a, uint64(A)+96))
	if abg != 0 {
		goto zO
	}
	tk = tj
zP:
	abh = *(*int32)(unsafe.Add(a, uint64(A)+100))
	if abh != 0 {
		goto zQ
	}
	tl = tk
zR:
	abi = *(*int32)(unsafe.Add(a, uint64(A)+104))
	if abi != 0 {
		goto zS
	}
	tm = tl
zT:
	abj = *(*int32)(unsafe.Add(a, uint64(A)+108))
	if abj != 0 {
		goto zU
	}
	tn = tm
zV:
	d3 = *(*int64)(unsafe.Add(a, uint64(Du)))
	if guarded && uint64(d3+16) >= m.MaxMem || !guarded && uint64(d3+16)|(m.MemSize.Load()-uint64(d3+16+4)) >= 1<<48 {
		panic(oob{})
	}
	abk = *(*int32)(unsafe.Add(a, uint64(d3+16)))
	if tn&abk != tn {
		goto zW
	}
	if !guarded && uint64(d3+496)|(m.MemSize.Load()-uint64(d3+496+8)) >= 1<<48 {
		panic(oob{})
	}
	Sh = *(*int64)(unsafe.Add(a, uint64(d3+496)))
	m.StepsLeft = b - 1
	Ki = m.T0[Sh].(func(*base.Module, int64, int32, int64) int32)(m, c, n9, A+20)
	a = m.M
	b = m.StepsLeft
	if Ki != 0 {
		oa = Ki
		goto aL
	}
	Dz = 92
	fH = 4096
	mS = (qR + 1) & 4294967295
	if uint64(fH) <= uint64(mS) {
		mU = fH
		goto dg
	}
	DA = int64(uint64(mS) >> 6)
	jf = A + 112 + DA<<3
	if guarded && uint64(jf) >= m.MaxMem || !guarded && uint64(jf)|(m.MemSize.Load()-uint64(jf+8)) >= 1<<48 {
		panic(oob{})
	}
	Si = *(*int64)(unsafe.Add(a, uint64(jf)))
	DB = Si & (int64(-1) << (uint(mS) % 64))
	if DB == 0 {
		goto zX
	}
	mT = DB
	DE = mS & -64
zY:
	Kj = base.I32_wrap_i64(mT)
	if Kj != 0 {
		goto zZ
	}
	fJ = int64(uint64(mT) >> 32)
z0:
	abl = base.B2i32(fJ&65535 == 0)
	if fJ&65535 == 0 {
		goto z1
	}
	fK = fJ
z2:
	abm = base.B2i32(fK&255 == 0)
	if fK&255 == 0 {
		goto z3
	}
	fL = fK
z4:
	abn = base.B2i32(fL&15 == 0)
	if fL&15 == 0 {
		goto z5
	}
	fM = fL
z6:
	abo = base.B2i32(fM&3 == 0)
	if fM&3 == 0 {
		goto z7
	}
	DF = fM
z8:
	if Kj != 0 {
		goto z9
	}
	to = 32
Aa:
	if fJ&65535 == 0 {
		goto Ab
	}
	tp = to
Ac:
	if fK&255 == 0 {
		goto Ad
	}
	tq = tp
Ae:
	if fL&15 == 0 {
		goto Af
	}
	tr = tq
Ag:
	if fM&3 == 0 {
		goto Ah
	}
	Kk = tr
Ai:
	DG = DE + base.I64_extend_i32_u((base.I32_wrap_i64(DF)^-1)&1+Kk)
	if uint64(DG) < uint64(fH) {
		goto Aj
	}
	DH = fH
Ak:
	mU = DH
dg:
	Kl = base.I32_wrap_i64(mU)
	if uint32(Kl) < 4096 {
		qQ = qQ + Dz
		qR = mU
		mQ = mQ + Dz
		n9 = Kl
		goto za
	}
	goto xM
zd:
	base.MemoryFill64(m, Dv+(qS-je), int32(0), je)
	goto ze
zf:
	oa = -14
	goto aL
zg:
	s3 = Kh | 2
	goto zh
zi:
	s4 = s3 | 4
	goto zj
zk:
	s5 = s4 | 8
	goto zl
zm:
	s6 = s5 | 16
	goto zn
zo:
	s7 = s6 | 32
	goto zp
zq:
	s8 = s7 | 64
	goto zr
zs:
	s9 = s8 | 128
	goto zt
zu:
	ta = s9 | 256
	goto zv
zw:
	tb = ta | 512
	goto zx
zy:
	tc = tb | 1024
	goto zz
zA:
	td = tc | 2048
	goto zB
zC:
	te = td | 4096
	goto zD
zE:
	tf = te | 8192
	goto zF
zG:
	tg = tf | 16384
	goto zH
zI:
	th = tg | 32768
	goto zJ
zK:
	ti = th | 65536
	goto zL
zM:
	tj = ti | 131072
	goto zN
zO:
	tk = tj | 262144
	goto zP
zQ:
	tl = tk | 524288
	goto zR
zS:
	tm = tl | 1048576
	goto zT
zU:
	tn = tm | 2097152
	goto zV
zW:
	oa = -95
	goto aL
zX:
	fI = jf + 8
	DC = DA << 6
Al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qT = DC - -64
	if uint64(fH) <= uint64(qT) {
		mU = fH
		goto dg
	}
	if guarded && uint64(fI) >= m.MaxMem || !guarded && uint64(fI)|(m.MemSize.Load()-uint64(fI+8)) >= 1<<48 {
		panic(oob{})
	}
	DD = *(*int64)(unsafe.Add(a, uint64(fI)))
	if DD == 0 {
		fI = fI + 8
		DC = qT
		goto Al
	}
	mT = DD
	DE = qT
	goto zY
zZ:
	fJ = mT
	goto z0
z1:
	fK = int64(uint64(fJ) >> 16)
	goto z2
z3:
	fL = int64(uint64(fK) >> 8)
	goto z4
z5:
	fM = int64(uint64(fL) >> 4)
	goto z6
z7:
	DF = int64(uint64(fM) >> 2)
	goto z8
z9:
	to = 0
	goto Aa
Ab:
	tp = to | 16
	goto Ac
Ad:
	tq = tp | 8
	goto Ae
Af:
	tr = tq | 4
	goto Ag
Ah:
	Kk = tr + 2
	goto Ai
Aj:
	DH = DG
	goto Ak
yL:
	fO = jg + 8
	DL = DJ << 6
Am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qV = DL - -64
	if uint64(fN) <= uint64(qV) {
		mX = fN
		goto df
	}
	if guarded && uint64(fO) >= m.MaxMem || !guarded && uint64(fO)|(m.MemSize.Load()-uint64(fO+8)) >= 1<<48 {
		panic(oob{})
	}
	DM = *(*int64)(unsafe.Add(a, uint64(fO)))
	if DM == 0 {
		fO = fO + 8
		DL = qV
		goto Am
	}
	mW = DM
	DN = qV
	goto yM
yN:
	fP = mW
	goto yO
yP:
	fQ = int64(uint64(fP) >> 16)
	goto yQ
yR:
	fR = int64(uint64(fQ) >> 8)
	goto yS
yT:
	fS = int64(uint64(fR) >> 4)
	goto yU
yV:
	DO = int64(uint64(fS) >> 2)
	goto yW
yX:
	ts = 0
	goto yY
yZ:
	tt = ts | 16
	goto y0
y1:
	tu = tt | 8
	goto y2
y3:
	tv = tu | 4
	goto y4
y5:
	Kn = tv + 2
	goto y6
y7:
	DQ = DP
	goto y8
hF:
	base.MemoryFill64(m, DS+(qW-jh), int32(0), jh)
	goto hG
hH:
	ko = -14
	goto ad
hI:
	aby = 252
	*(*uint8)(unsafe.Add(a, uint64(G)+39)) = uint8(aby)
	*(*int32)(unsafe.Add(a, uint64(G)+24)) = 76
	DW = 48
	if 281474976710608 < uint64(l3) {
		DX = DW
		goto An
	}
	m.StepsLeft = b - 1
	So = Fn255(m, l3, G+24, DW)
	a = m.M
	b = m.StepsLeft
	DX = So
An:
	if DX == 0 {
		goto Ao
	}
	Kr = -14
Ap:
	ko = Kr
	goto ad
Ao:
	Kr = 0
	goto Ap
hK:
	Sr = int64(*(*uint32)(unsafe.Add(a, uint64(di)+4)))
	if !guarded && uint64(bt+4)|(m.MemSize.Load()-uint64(bt+4+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint32)(unsafe.Add(a, uint64(bt+4))) = uint32(Sr)
	goto hL
hM:
	m3 = 12
	St = int64(*(*uint32)(unsafe.Add(a, uint64(di+m3))))
	if !guarded && uint64(bt+m3)|(m.MemSize.Load()-uint64(bt+m3+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint32)(unsafe.Add(a, uint64(bt+m3))) = uint32(St)
	goto hN
hP:
	Sv = int64(*(*uint32)(unsafe.Add(a, uint64(dj)+4)))
	if !guarded && uint64(bu+4)|(m.MemSize.Load()-uint64(bu+4+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint32)(unsafe.Add(a, uint64(bu+4))) = uint32(Sv)
	goto hQ
hR:
	m7 = 12
	Sx = int64(*(*uint32)(unsafe.Add(a, uint64(dj+m7))))
	if !guarded && uint64(bu+m7)|(m.MemSize.Load()-uint64(bu+m7+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint32)(unsafe.Add(a, uint64(bu+m7))) = uint32(Sx)
	goto hS
hU:
	Sz = int64(*(*uint32)(unsafe.Add(a, uint64(dk)+4)))
	if !guarded && uint64(bv+4)|(m.MemSize.Load()-uint64(bv+4+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint32)(unsafe.Add(a, uint64(bv+4))) = uint32(Sz)
	goto hV
hW:
	nb = 12
	SB = int64(*(*uint32)(unsafe.Add(a, uint64(dk+nb))))
	if !guarded && uint64(bv+nb)|(m.MemSize.Load()-uint64(bv+nb+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint32)(unsafe.Add(a, uint64(bv+nb))) = uint32(SB)
	goto hX
hZ:
	Ku = 0
	goto h0
hn:
	base.MemoryFill64(m, D7+(qX-ji), int32(0), ji)
	goto ho
hr:
	base.MemoryFill64(m, qY+(ne-jj), int32(0), jj)
	goto hs
ht:
	ev = -14
	goto C
hv:
	if !guarded && uint64(dl+4)|(m.MemSize.Load()-uint64(dl+4+4)) >= 1<<48 {
		panic(oob{})
	}
	SN = int64(*(*uint32)(unsafe.Add(a, uint64(dl+4))))
	*(*int64)(unsafe.Add(a, uint64(fW))) = SN<<32 | Ef
	goto hw
hy:
	if !guarded && uint64(dm+4)|(m.MemSize.Load()-uint64(dm+4+4)) >= 1<<48 {
		panic(oob{})
	}
	SP = int64(*(*uint32)(unsafe.Add(a, uint64(dm+4))))
	*(*int64)(unsafe.Add(a, uint64(fX))) = SP<<32 | Ei
	goto hz
hB:
	if !guarded && uint64(dn+4)|(m.MemSize.Load()-uint64(dn+4+4)) >= 1<<48 {
		panic(oob{})
	}
	SR = int64(*(*uint32)(unsafe.Add(a, uint64(dn+4))))
	*(*int64)(unsafe.Add(a, uint64(fY))) = SR<<32 | El
	goto hC
Aq:
	bz = -95
	goto h
aO:
	nj = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(nj+552) >= m.MaxMem || !guarded && uint64(nj+552)|(m.MemSize.Load()-uint64(nj+552+8)) >= 1<<48 {
		panic(oob{})
	}
	SW = *(*int64)(unsafe.Add(a, uint64(nj+552)))
	if SW == 0 {
		goto Aq
	}
	Kw = 0
	goto g8
hb:
	base.MemoryFill64(m, al+(q3-jo), int32(0), jo)
	goto hc
hd:
	bz = -14
	goto h
Ar:
	abP = *(*int32)(unsafe.Add(a, uint64(al)+12))
	if abP != 4 {
		bz = dz
		goto h
	}
	abQ = *(*int32)(unsafe.Add(a, uint64(al)+8))
	if abQ != 3 {
		bz = dz
		goto h
	}
	q4 = 4
	goto bE
he:
	if Kx&96 != 0 {
		goto Ar
	}
	if tx != 3 {
		bz = dz
		goto h
	}
	abL = *(*int32)(unsafe.Add(a, uint64(al)+12))
	if abL != 2 {
		bz = dz
		goto h
	}
	abM = *(*int32)(unsafe.Add(a, uint64(al)+8))
	if abM != 2 {
		bz = dz
		goto h
	}
	q4 = 2
	goto bE
hf:
	bz = -12
	goto h
hg:
	d5 = bM + 1016
	Eq = 0
	SX = m.G1
	if guarded && uint64(d5) >= m.MaxMem || !guarded && uint64(d5)|(m.MemSize.Load()-uint64(d5+8)) >= 1<<48 {
		panic(oob{})
	}
	SY = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(d5))), base.Ui64(Eq), base.Ui64(SX)))
	if SY != Eq {
		goto As
	}
At:
	if guarded && uint64(bM+528) >= m.MaxMem || !guarded && uint64(bM+528)|(m.MemSize.Load()-uint64(bM+528+8)) >= 1<<48 {
		panic(oob{})
	}
	nk = *(*int64)(unsafe.Add(a, uint64(bM+528)))
	if guarded && uint64(nk+488) >= m.MaxMem || !guarded && uint64(nk+488)|(m.MemSize.Load()-uint64(nk+488+8)) >= 1<<48 {
		panic(oob{})
	}
	SZ = *(*int64)(unsafe.Add(a, uint64(nk+488)))
	m.StepsLeft = b - 1
	abR = m.T0[SZ].(func(*base.Module, int64, int64, int64) int32)(m, bM, al, jp)
	a = m.M
	b = m.StepsLeft
	S0 = 0
	Er = m.G1
	S1 = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(d5))), base.Ui64(Er), base.Ui64(S0)))
	if S1 != Er {
		goto Au
	}
Av:
	ty = abR
	goto hh
As:
	m.StepsLeft = b - 1
	Fn1321(m, d5)
	a = m.M
	b = m.StepsLeft
	goto At
Au:
	m.StepsLeft = b - 1
	Fn1324(m, d5)
	a = m.M
	b = m.StepsLeft
	goto Av
hi:
	S3 = m.G0
	Es = 16
	do = S3 - Es
	m.G0 = do
	if guarded && uint64(do) >= m.MaxMem || !guarded && uint64(do)|(m.MemSize.Load()-uint64(do+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(do)+8)) = d6
	*(*int32)(unsafe.Add(a, uint64(do))) = 4
	m.StepsLeft = b - 1
	Fn322(m, 210039, 234, 210052, do)
	a = m.M
	b = m.StepsLeft
	m.G0 = do + Es
	tz = -14
	goto bF
hj:
	Ky = 0
	goto hk
Aw:
	bA = -95
	goto g
aN:
	nm = *(*int64)(unsafe.Add(a, uint64(c+720)))
	if guarded && uint64(nm+560) >= m.MaxMem || !guarded && uint64(nm+560)|(m.MemSize.Load()-uint64(nm+560+8)) >= 1<<48 {
		panic(oob{})
	}
	S7 = *(*int64)(unsafe.Add(a, uint64(nm+560)))
	if S7 == 0 {
		goto Aw
	}
	Kz = 0
	goto gU
gX:
	base.MemoryFill64(m, aq+(q7-jr), int32(0), jr)
	goto gY
gZ:
	bA = -14
	goto g
Ax:
	abX = *(*int32)(unsafe.Add(a, uint64(aq)+12))
	if abX != 4 {
		bA = dA
		goto g
	}
	abY = *(*int32)(unsafe.Add(a, uint64(aq)+8))
	if abY != 3 {
		bA = dA
		goto g
	}
	js = 4
	goto bC
g0:
	if KA&96 != 0 {
		goto Ax
	}
	if tA != 3 {
		bA = dA
		goto g
	}
	abT = *(*int32)(unsafe.Add(a, uint64(aq)+12))
	if abT != 2 {
		bA = dA
		goto g
	}
	abU = *(*int32)(unsafe.Add(a, uint64(aq)+8))
	if abU != 2 {
		bA = dA
		goto g
	}
	js = 2
	goto bC
g1:
	fZ = -12
	goto g4
g2:
	if !guarded && m.MemSize.Load() < uint64(_consts[53]) {
		panic(oob{})
	}
	abZ = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if abZ != 0 {
		goto bD
	}
	ab0 = 1
	*(*uint8)(unsafe.Add(a, _consts[54])) = uint8(ab0)
	Ex = 0
	m.StepsLeft = b - 1
	Fn322(m, 216555, 57, Ex, Ex)
	a = m.M
	b = m.StepsLeft
	goto bD
g5:
	bA = base.I32_wrap_i64(fZ)
	goto g
g6:
	d7 = bN + 1016
	Ez = 0
	S9 = m.G1
	if guarded && uint64(d7) >= m.MaxMem || !guarded && uint64(d7)|(m.MemSize.Load()-uint64(d7+8)) >= 1<<48 {
		panic(oob{})
	}
	Ta = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(d7))), base.Ui64(Ez), base.Ui64(S9)))
	if Ta != Ez {
		goto Ay
	}
Az:
	if guarded && uint64(bN+528) >= m.MaxMem || !guarded && uint64(bN+528)|(m.MemSize.Load()-uint64(bN+528+8)) >= 1<<48 {
		panic(oob{})
	}
	no = *(*int64)(unsafe.Add(a, uint64(bN+528)))
	if guarded && uint64(no+496) >= m.MaxMem || !guarded && uint64(no+496)|(m.MemSize.Load()-uint64(no+496+8)) >= 1<<48 {
		panic(oob{})
	}
	Tb = *(*int64)(unsafe.Add(a, uint64(no+496)))
	m.StepsLeft = b - 1
	ab1 = m.T0[Tb].(func(*base.Module, int64, int64, int64) int32)(m, bN, aq, fZ)
	a = m.M
	b = m.StepsLeft
	Tc = 0
	EA = m.G1
	Td = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(d7))), base.Ui64(EA), base.Ui64(Tc)))
	if Td != EA {
		goto AA
	}
AB:
	KB = ab1
	goto g7
Ay:
	m.StepsLeft = b - 1
	Fn1321(m, d7)
	a = m.M
	b = m.StepsLeft
	goto Az
AA:
	m.StepsLeft = b - 1
	Fn1324(m, d7)
	a = m.M
	b = m.StepsLeft
	goto AB
gP:
	if !guarded && m.MemSize.Load() < uint64(_consts[57]) {
		panic(oob{})
	}
	ab4 = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if ab4 == 0 {
		goto AC
	}
AD:
	*(*int32)(unsafe.Add(a, uint64(bO)+12)) = 0
	goto gQ
AC:
	ab5 = 1
	*(*uint8)(unsafe.Add(a, _consts[56])) = uint8(ab5)
	EC = 0
	m.StepsLeft = b - 1
	Fn322(m, 880206, 3249, EC, EC)
	a = m.M
	b = m.StepsLeft
	goto AD
gS:
	KD = 0
	goto gT
gJ:
	kp = -95
	goto aa
gM:
	base.MemoryFill64(m, bh+(q9-jt), int32(0), jt)
	goto gN
gO:
	kp = -14
	goto aa
fJ:
	m.StepsLeft = b - 1
	m.T0[EI].(func(*base.Module, int64))(m, k)
	a = m.M
	b = m.StepsLeft
	goto fK
fL:
	Tn = m.G0
	bw = Tn - 32
	m.G0 = bw
	if guarded && uint64(bw) >= m.MaxMem || !guarded && uint64(bw)|(m.MemSize.Load()-uint64(bw+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bw)+24)) = 0
	*(*int64)(unsafe.Add(a, uint64(bw)+16)) = k
	To = *(*int64)(unsafe.Add(a, uint64(k+248)))
	if !guarded && m.MemSize.Load() < uint64(_consts[11]) {
		panic(oob{})
	}
	Tp = *(*int64)(unsafe.Add(a, _consts[12]))
	if 7 < uint64(Tp) {
		goto dh
	}
	ab7 = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if ab7 != 0 {
		goto dh
	}
	ab8 = 1
	*(*uint8)(unsafe.Add(a, _consts[58])) = uint8(ab8)
	EJ = 826456
	*(*int64)(unsafe.Add(a, uint64(bw))) = EJ
	KH = 2268
	*(*int32)(unsafe.Add(a, uint64(bw)+8)) = KH
	m.StepsLeft = b - 1
	Fn322(m, EJ, KH, 826504, bw)
	a = m.M
	b = m.StepsLeft
dh:
	m.StepsLeft = b - 1
	ab9 = Fn811(m, To+704, 12, bw+16)
	a = m.M
	b = m.StepsLeft
	if ab9&32768 == 0 {
		goto AE
	}
AF:
	m.G0 = bw + 32
	bB = s
	Y = k
	bx = p
	ar = j
	am = q
	a1 = r
	bQ = o
	a2 = t
	goto j
AE:
	m.StepsLeft = b - 1
	aca = Fn811(m, 12039752, 12, bw+16)
	a = m.M
	b = m.StepsLeft
	goto AF
fM:
	KI = 37
	KJ = int32(*(*uint8)(unsafe.Add(a, uint64(f0))))
	if KJ != KI {
		goto AG
	}
	EL = f0
AH:
	EM = EL
AI:
	if EM == 0 {
		goto AJ
	}
	EN = 880576
AK:
	EO = EN
	goto fN
AG:
	EK = f0
	KK = KJ
AL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if KK == 0 {
		goto AM
	}
	f1 = EK + 1
	if guarded && uint64(f1) >= m.MaxMem || !guarded && uint64(f1)|(m.MemSize.Load()-uint64(f1+1)) >= 1<<48 {
		panic(oob{})
	}
	KL = int32(*(*uint8)(unsafe.Add(a, uint64(f1))))
	if KL != KI {
		EK = f1
		KK = KL
		goto AL
	}
	EL = f1
	goto AH
AM:
	EM = 0
	goto AI
AJ:
	EN = f0
	goto AK
fO:
	EP = 880721
	if !guarded && m.MemSize.Load() < uint64(_consts[59]) {
		panic(oob{})
	}
	acc = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if acc != 0 {
		ra = EP
		goto bt
	}
	acd = 1
	*(*uint8)(unsafe.Add(a, _consts[57])) = uint8(acd)
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+40)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(j)+32)) = f0
	if !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+44)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(j)+40)) = gy
	m.StepsLeft = b - 1
	Fn322(m, 880669, 5744, 880695, j+32)
	a = m.M
	b = m.StepsLeft
	ra = EP
	goto bt
fP:
	if guarded && uint64(Y+1800) >= m.MaxMem || !guarded && uint64(Y+1800)|(m.MemSize.Load()-uint64(Y+1800+8)) >= 1<<48 {
		panic(oob{})
	}
	Tr = *(*int64)(unsafe.Add(a, uint64(Y+1800)))
	if Tr == 0 {
		goto bu
	}
	goto fQ
fR:
	m.StepsLeft = b - 1
	Fn1324(m, nu)
	a = m.M
	b = m.StepsLeft
	goto bu
fS:
	m.StepsLeft = b - 1
	Fn11840(m)
	a = m.M
	b = m.StepsLeft
	goto fT
bv:
	m.G2 = KM
	goto fU
fV:
	if KO != 51 {
		goto AN
	}
	if guarded && uint64(am) >= m.MaxMem || !guarded && uint64(am)|(m.MemSize.Load()-uint64(am+8)) >= 1<<48 {
		panic(oob{})
	}
	Tw = *(*int64)(unsafe.Add(a, uint64(am)))
	if Tw == 0 {
		goto AO
	}
	KP = -95
AP:
	gz = KP
	f2 = ar
	f3 = am
	f4 = a1
	gA = a2
	goto M
AN:
	gz = 0
	f2 = ar
	f3 = am
	f4 = a1
	gA = a2
	goto M
AO:
	KP = 0
	goto AP
fX:
	KQ = 0
	goto fY
dW:
	EX = 0
	goto dX
dY:
	TE = m.G0
	EY = TE - 48
	m.G0 = EY
	jw = m.G1
	if guarded && uint64(jw+1512) >= m.MaxMem || !guarded && uint64(jw+1512)|(m.MemSize.Load()-uint64(jw+1512+8)) >= 1<<48 {
		panic(oob{})
	}
	TF = *(*int64)(unsafe.Add(a, uint64(jw+1512)))
	KR = 0
	m.StepsLeft = b - 1
	ack = Fn7521(m, TF, 1672448, 12, KR)
	a = m.M
	b = m.StepsLeft
	if ack == KR {
		goto AQ
	}
AR:
	m.G0 = EY + 48
	TG = m.G0
	EZ = TG - 48
	m.G0 = EZ
	jy = m.G1
	if guarded && uint64(jy+1512) >= m.MaxMem || !guarded && uint64(jy+1512)|(m.MemSize.Load()-uint64(jy+1512+8)) >= 1<<48 {
		panic(oob{})
	}
	TH = *(*int64)(unsafe.Add(a, uint64(jy+1512)))
	KS = 0
	m.StepsLeft = b - 1
	acm = Fn7521(m, TH, 1672448, 16, KS)
	a = m.M
	b = m.StepsLeft
	if acm == KS {
		goto AS
	}
AT:
	m.G0 = EZ + 48
	goto dZ
AQ:
	jx = jw + 44
	if guarded && uint64(jx) >= m.MaxMem || !guarded && uint64(jx)|(m.MemSize.Load()-uint64(jx+4)) >= 1<<48 {
		panic(oob{})
	}
	acl = *(*int32)(unsafe.Add(a, uint64(jx)))
	*(*int32)(unsafe.Add(a, uint64(jx))) = acl | 256
	goto AR
AS:
	jz = jy + 44
	if guarded && uint64(jz) >= m.MaxMem || !guarded && uint64(jz)|(m.MemSize.Load()-uint64(jz+4)) >= 1<<48 {
		panic(oob{})
	}
	acn = *(*int32)(unsafe.Add(a, uint64(jz)))
	*(*int32)(unsafe.Add(a, uint64(jz))) = acn | 256
	goto AT
d0:
	jB = jA + 44
	if guarded && uint64(jB) >= m.MaxMem || !guarded && uint64(jB)|(m.MemSize.Load()-uint64(jB+4)) >= 1<<48 {
		panic(oob{})
	}
	aco = *(*int32)(unsafe.Add(a, uint64(jB)))
	*(*int32)(unsafe.Add(a, uint64(jB))) = aco | 256
	goto d1
d2:
	m.StepsLeft = b
	return -1
d3:
	m.StepsLeft = b - 1
	Fn1321(m, TL)
	a = m.M
	b = m.StepsLeft
	goto d4
dT:
	jD = jC + 44
	if guarded && uint64(jD) >= m.MaxMem || !guarded && uint64(jD)|(m.MemSize.Load()-uint64(jD+4)) >= 1<<48 {
		panic(oob{})
	}
	acq = *(*int32)(unsafe.Add(a, uint64(jD)))
	*(*int32)(unsafe.Add(a, uint64(jD))) = acq | 256
	goto dU
dR:
	jF = jE + 44
	if guarded && uint64(jF) >= m.MaxMem || !guarded && uint64(jF)|(m.MemSize.Load()-uint64(jF+4)) >= 1<<48 {
		panic(oob{})
	}
	acr = *(*int32)(unsafe.Add(a, uint64(jF)))
	*(*int32)(unsafe.Add(a, uint64(jF))) = acr | 256
	goto dS
dL:
	E4 = 0
	goto dM
dN:
	TX = m.G0
	E5 = TX - 48
	m.G0 = E5
	jH = m.G1
	if guarded && uint64(jH+1512) >= m.MaxMem || !guarded && uint64(jH+1512)|(m.MemSize.Load()-uint64(jH+1512+8)) >= 1<<48 {
		panic(oob{})
	}
	TY = *(*int64)(unsafe.Add(a, uint64(jH+1512)))
	K0 = 0
	m.StepsLeft = b - 1
	acu = Fn7521(m, TY, 1672448, 12, K0)
	a = m.M
	b = m.StepsLeft
	if acu == K0 {
		goto AU
	}
AV:
	m.G0 = E5 + 48
	TZ = m.G0
	E6 = TZ - 48
	m.G0 = E6
	jJ = m.G1
	if guarded && uint64(jJ+1512) >= m.MaxMem || !guarded && uint64(jJ+1512)|(m.MemSize.Load()-uint64(jJ+1512+8)) >= 1<<48 {
		panic(oob{})
	}
	T1 = *(*int64)(unsafe.Add(a, uint64(jJ+1512)))
	K1 = 0
	m.StepsLeft = b - 1
	acw = Fn7521(m, T1, 1672448, 16, K1)
	a = m.M
	b = m.StepsLeft
	if acw == K1 {
		goto AW
	}
AX:
	m.G0 = E6 + 48
	goto dO
AU:
	jI = jH + 44
	if guarded && uint64(jI) >= m.MaxMem || !guarded && uint64(jI)|(m.MemSize.Load()-uint64(jI+4)) >= 1<<48 {
		panic(oob{})
	}
	acv = *(*int32)(unsafe.Add(a, uint64(jI)))
	*(*int32)(unsafe.Add(a, uint64(jI))) = acv | 256
	goto AV
AW:
	jK = jJ + 44
	if guarded && uint64(jK) >= m.MaxMem || !guarded && uint64(jK)|(m.MemSize.Load()-uint64(jK+4)) >= 1<<48 {
		panic(oob{})
	}
	acx = *(*int32)(unsafe.Add(a, uint64(jK)))
	*(*int32)(unsafe.Add(a, uint64(jK))) = acx | 256
	goto AX
dP:
	m.StepsLeft = b - 1
	Fn1321(m, T2)
	a = m.M
	b = m.StepsLeft
	goto dQ
dx:
	E8 = 0
	goto dy
dz:
	T9 = m.G0
	E9 = T9 - 48
	m.G0 = E9
	jM = m.G1
	if guarded && uint64(jM+1512) >= m.MaxMem || !guarded && uint64(jM+1512)|(m.MemSize.Load()-uint64(jM+1512+8)) >= 1<<48 {
		panic(oob{})
	}
	Ua = *(*int64)(unsafe.Add(a, uint64(jM+1512)))
	K3 = 0
	m.StepsLeft = b - 1
	acB = Fn7521(m, Ua, 1672448, 12, K3)
	a = m.M
	b = m.StepsLeft
	if acB == K3 {
		goto AY
	}
AZ:
	m.G0 = E9 + 48
	Ub = m.G0
	Fa = Ub - 48
	m.G0 = Fa
	jO = m.G1
	if guarded && uint64(jO+1512) >= m.MaxMem || !guarded && uint64(jO+1512)|(m.MemSize.Load()-uint64(jO+1512+8)) >= 1<<48 {
		panic(oob{})
	}
	Uc = *(*int64)(unsafe.Add(a, uint64(jO+1512)))
	K4 = 0
	m.StepsLeft = b - 1
	acD = Fn7521(m, Uc, 1672448, 16, K4)
	a = m.M
	b = m.StepsLeft
	if acD == K4 {
		goto A0
	}
A1:
	m.G0 = Fa + 48
	goto dA
AY:
	jN = jM + 44
	if guarded && uint64(jN) >= m.MaxMem || !guarded && uint64(jN)|(m.MemSize.Load()-uint64(jN+4)) >= 1<<48 {
		panic(oob{})
	}
	acC = *(*int32)(unsafe.Add(a, uint64(jN)))
	*(*int32)(unsafe.Add(a, uint64(jN))) = acC | 256
	goto AZ
A0:
	jP = jO + 44
	if guarded && uint64(jP) >= m.MaxMem || !guarded && uint64(jP)|(m.MemSize.Load()-uint64(jP+4)) >= 1<<48 {
		panic(oob{})
	}
	acE = *(*int32)(unsafe.Add(a, uint64(jP)))
	*(*int32)(unsafe.Add(a, uint64(jP))) = acE | 256
	goto A1
dB:
	m.StepsLeft = b - 1
	Fn1321(m, Ud)
	a = m.M
	b = m.StepsLeft
	goto dC
}
func Fn15467(m *base.Module, l0 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ix, ra, c, dm, rb, rc, iy, rd, re, rf, dn, do, iz, hb, iA, dp int64
	var dq, iB, hc, iC, rg, rh, bg, iD, ri, rj, rk, iE, rl, iF, rm, rn int64
	var ro, rp, rq, iG, bh, cF, dr, rr, rs, iH, rt, ru, iI, v, iJ, rv int64
	var rw, rx, ds, dt, du, iK, hd, iL, fw, bi, iM, dv, iN, cL, dw, iO int64
	var dx, dy, iP, he, iQ, ry, hf, dz, dA, iR, hg, iS, iT, rz, rA, rB int64
	var rC, rD, iU, rE, bj, rF, iV, rG, iW, w, fx, dB, iX, bk, rH, iY int64
	var rI, iZ, x, fy, dC, i0, cM, rJ, i1, rK, i2, y, cX, rL, hh, dD int64
	var dE, i3, hi, i4, i5, i6, rM, rN, rO, i7, rP, bl, rQ, i8, rR, i9 int64
	var z, fz, dF, ja, bm, rS, jb, rT, jc, A, fA, dG, jd, bn, rU, je int64
	var rV, jf, B, fB, dH, jg, cN, rW, jh, rX, ji, C, cY, rY, jj, bo int64
	var rZ, jk, r0, jl, D, fC, dI, r1, bp, r2, bq, r3, jm, jn, r4, jo int64
	var E, fD, dJ, r5, aG, r6, jp, br, r7, jq, dK, r8, jr, F, fE, dL int64
	var r9, bs, sa, bt, sb, js, jt, sc, ju, G, fF, dM, jv, bu, sd, jw int64
	var se, jx, H, fG, dN, sf, bv, bw, sg, jy, jz, sh, jA, I, fH, dO int64
	var si, hj, bx, sj, sk, jB, cs, sl, jC, fI, sm, aJ, jD, by, sn, jE int64
	var dP, so, jF, J, fJ, dQ, sp, aK, jG, bz, sq, jH, dR, sr, jI, K int64
	var fK, dS, ss, aL, jJ, bA, st, jK, dT, su, jL, L, fL, dU, sv, aM int64
	var sw, jM, bB, sx, jN, dV, sy, jO, N, fM, dW, sz, aN, jP, bC, sA int64
	var jQ, dX, sB, jR, O, fN, dY, sC, aO, jS, bD, sD, jT, dZ, sE, jU int64
	var P, fO, d0, sF, cO, sG, sH, sI, Q, sJ, sK, ct, sL, jV, fP, sM int64
	var bE, bF, sN, jW, jX, sO, jY, R, fQ, d1, sP, bG, sQ, bH, sR, jZ int64
	var j0, sS, j1, S, fR, d2, sT, sU, co, aH, j2, bI, sV, j3, j4, sW int64
	var T, fS, d3, j5, bJ, sX, j6, sY, j7, U, fT, d4, cp, aI, j8, bK int64
	var sZ, j9, ka, s0, V, fU, d5, kb, bL, s1, kc, s2, kd, W, fV, d6 int64
	var s3, aP, ke, bM, s4, kf, d7, s5, kg, X, fW, d8, s6, s7, s, s8 int64
	var bN, s9, kh, ki, ta, kj, Y, fX, d9, tb, bO, bP, tc, kk, kl, td int64
	var km, Z, fY, ea, kn, bQ, te, ko, tf, kp, aa, fZ, eb, tg, aQ, th int64
	var kq, bR, ti, kr, ec, tj, ks, ab, f0, ed, tk, aR, tl, kt, bS, tm int64
	var ku, ee, tn, kv, ac, f1, ef, to, bT, bU, tp, kw, kx, tq, ky, ad int64
	var f2, eg, tr, d, ts, kz, kA, tt, bV, tu, kB, kC, tv, kD, ae, f3 int64
	var eh, tw, aS, kE, bW, tx, kF, ei, ty, kG, af, f4, ej, tz, aT, tA int64
	var kH, bX, tB, kI, ek, tC, kJ, ag, f5, el, tD, aU, kK, bY, tE, kL int64
	var em, tF, kM, ah, f6, en, tG, aV, kN, bZ, tH, kO, eo, tI, kP, ai int64
	var f7, ep, tJ, aW, kQ, b0, tK, kR, eq, tL, kS, aj, f8, er, tM, aX int64
	var kT, b1, tN, kU, es, tO, kV, ak, f9, et, tP, b2, tQ, b3, tR, kW int64
	var kX, tS, kY, al, ga, eu, tT, aY, kZ, b4, tU, k0, ev, tV, k1, am int64
	var gb, ew, tW, aZ, k2, b5, tX, k3, ex, tY, k4, an, gc, ey, tZ, a0 int64
	var k5, b6, t0, k6, ez, t1, k7, ao, gd, eA, t2, a1, t3, b7, t4, k8 int64
	var k9, t5, la, ap, ge, eB, t6, a2, o, cu, t7, lb, gf, cv, t8, lc int64
	var gg, a3, p, cw, t9, ld, gh, cx, ua, le, gi, a4, q, cy, ub, lf int64
	var gj, cz, uc, lg, gk, ud, a5, lh, b8, ue, li, eC, uf, lj, aq, gl int64
	var eD, ug, t, b9, uh, lk, ll, ui, lm, ar, gm, eE, uj, u, uk, ca int64
	var ul, ln, lo, um, lp, as, gn, eF, un, at, cb, uo, lq, lr, up, ls int64
	var au, gp, eG, uq, i, lt, e, ur, lu, us, lv, av, gq, ut, a6, lw int64
	var lx, uu, hk, uv, a7, ly, lz, lA, cA, uw, cB, lB, gr, lC, ux, a8 int64
	var lD, lE, uy, hl, uz, a9, lF, lG, lH, cG, uA, aw, lI, lJ, uB, eH int64
	var hm, uC, g, f, uD, lK, uE, lL, ax, gs, uF, ba, lM, lN, uG, hn int64
	var uH, bb, lO, lP, lQ, cc, eI, gt, lR, uI, bc, lS, lT, uJ, ho, uK int64
	var bd, lU, lV, lW, cH, uL, cq, lX, lY, uM, eJ, lZ, cd, uN, l1, hp int64
	var uO, ay, gu, eK, uP, l2, ce, uQ, l3, eL, uR, l4, az, gv, eM, uS int64
	var be, l5, cf, uT, l6, eN, uU, l7, aA, gw, eO, uV, cg, uW, uX, ch int64
	var uY, l8, l9, uZ, ma, aB, gx, eP, u0, ci, u1, u2, cj, u3, mb, mc int64
	var u4, md, aC, gy, eQ, u5, ck, cl, u6, me, mf, u7, mg, aD, gz, eR int64
	var u8, r, u9, cm, va, mh, mi, vb, mj, aE, gA, eS, hq, vc, vd, ve int64
	var mk, vf, ml, vg, vh, mm, mn, mo, vi, mp, vj, mq, vk, vl, vm, hr int64
	var mr, cC, ms, vn, mt, vo, vp, vq, mu, vr, vs, mv, vt, vu, vv, n int64
	var mw, hs, mx, cn, my, mz, vw, ht, eT, cP, vx, j, vy, mA, mB, vz int64
	var cZ, cD, mC, eU, eV, mD, hu, cI, c0, eW, eX, mE, eY, hv, cQ, vA int64
	var k, vB, mF, mG, vC, c1, cE, mH, eZ, e0, mI, hw, cJ, c2, e1, e2 int64
	var mJ, e3, hx, mK, hy, vD, gB, gC, mL, hz, c3, mM, gD, c4, vE, vF int64
	var hA, vG, vH, vI int64
	var mN, mO, vJ, vK, mP, mQ, mR, vL, vM, mS, mT, vN, mU, vO, hB, vP int32
	var hC, mV, vQ, vR, mW, mX, mY, mZ, m0, vS, c5, e4, m1, vT, vU, m2 int32
	var m3, vV, vW, vX, vY, vZ, v0, v1, v2, gE, m4, m5, v3, v4, m6, m7 int32
	var m8, e5, e6, m9, na, v5, v6, nb, nc, hD, nd, v7, v8, ne, nf, hE int32
	var ng, gF, v9, nh, ni, e7, nj, nk, wa, wb, nl, nm, wc, hF, nn, no int32
	var wd, we, np, nq, hG, nr, wf, wg, ns, nt, hH, nu, wh, wi, nv, nw int32
	var hI, nx, e8, wj, ny, nz, wk, nA, wl, wm, nB, nC, hJ, gG, wn, wo int32
	var nD, wp, wq, nE, nF, c6, gH, wr, hK, ws, wt, nG, nH, c7, hL, wu int32
	var wv, hM, ww, wx, wy, nI, nJ, e9, wz, nK, wA, wB, nL, nM, hN, hO int32
	var wC, nN, wD, wE, nO, nP, fa, nQ, wF, fb, wG, hP, wH, wI, nR, nS int32
	var gI, hQ, wJ, wK, nT, nU, gJ, hR, wL, wM, nV, nW, gK, gL, wN, nX int32
	var wO, wP, nY, nZ, c8, hS, wQ, wR, n0, n1, gM, hT, wS, wT, n2, n3 int32
	var gN, n4, c9, wU, fc, gO, n5, wV, wW, wX, n6, n7, gP, gQ, wY, wZ int32
	var n8, w0, w1, n9, oa, hU, da, w2, ob, w3, w4, oc, od, hV, w5, hW int32
	var w6, oe, w7, w8, of, og, cR, hX, w9, xa, oh, xb, xc, oi, oj, ok int32
	var xd, xe, ol, om, cS, hY, xf, xg, on, oo, gR, xh, l, op, gS, xi int32
	var hZ, xj, xk, xl, oq, or, db, h0, xm, xn, os, ot, ou, ov, xo, xp int32
	var xq, ow, ox, fd, xr, oy, xs, xt, oz, oA, h1, fe, xu, xv, oB, xw int32
	var xx, oC, oD, cT, gT, xy, oE, xz, xA, oF, oG, dc, h2, xB, xC, xD int32
	var xE, xF, oH, oI, h3, ff, xG, gU, xH, fg, oJ, oK, xI, oL, h4, xJ int32
	var xK, xL, gV, fh, xM, xN, oM, h5, oN, oO, h6, h7, oP, oQ, h8, oR int32
	var oS, xO, oT, h9, xP, oU, gW, xQ, oV, oW, ia, oX, oY, xR, oZ, o0 int32
	var o1, o2, xS, xT, xU, xV, o3, o4, xW, xX, o5, xY, o6, xZ, x0, o7 int32
	var o8, fi, gX, x1, x2, o9, x3, x4, pa, pb, dd, gY, x5, pc, x6, x7 int32
	var pd, pe, de, ib, x8, pf, x9, ya, pg, ph, fj, ic, yb, pi, yc, yd int32
	var pj, pk, fk, id, ye, pl, yf, yg, pm, pn, fl, ie, yh, po, yi, yj int32
	var pp, pq, fm, gZ, yk, yl, ym, yn, pr, ps, df, ig, yo, pt, yp, yq int32
	var pu, pv, fn, ih, yr, pw, ys, yt, px, py, fo, ii, yu, pz, yv, yw int32
	var pA, pB, fp, g0, yx, yy, pC, pD, yz, pE, yA, yB, pF, pG, dg, yC int32
	var pH, yD, ij, g1, yE, yF, yG, yH, cU, yI, pI, pJ, g2, yJ, yK, yL int32
	var yM, cV, pK, yN, pL, pM, g3, yO, yP, yQ, yR, dh, fq, ik, yS, pN int32
	var yT, yU, pO, pP, fr, pQ, yV, pR, fs, pS, pT, il, pU, pV, pW, pX int32
	var pY, yW, yX, pZ, p0, g4, h, g5, yY, im, yZ, y0, y1, p1, p2, di int32
	var in, y2, p3, p4, y3, io, p5, p6, p7, y4, y5, y6, p8, y7, y8, p9 int32
	var qa, dj, y9, qb, qc, za, zb, ip, qd, qe, zc, qf, qg, zd, qh, qi int32
	var ze, zf, qj, g6, qk, ql, zg, qm, qn, zh, qo, zi, zj, zk, zl, zm int32
	var qp, qq, zn, iq, qr, zo, zp, ir, qs, qt, zq, qu, qv, zr, qw, zs int32
	var qx, zt, zu, qy, g7, qz, qA, zv, qB, qC, zw, qD, zx, zy, zz, zA int32
	var zB, qE, qF, zC, qG, zD, zE, qH, qI, is, zF, qJ, zG, zH, qK, qL int32
	var it, iu, zI, qM, zJ, zK, qN, qO, ft, g8, zL, zM, zN, zO, qP, qQ int32
	var cW, dk, zP, zQ, qR, zR, zS, zT, qS, qT, cK, zU, iv, zV, zW, zX int32
	var zY, qU, qV, fu, qW, zZ, z0, z1, qX, qY, z2, iw, qZ, z3, z4, q0 int32
	var q1, g9, cr, z5, aF, z6, dl, z7, fv, q2, ha, z8, z9, q3, Aa, q4 int32
	var q5, Ab, Ac, Ad, Ae, Af, Ag, Ah, Ai, Aj, Ak, Al, Am, An, Ao, Ap int32
	var Aq, Ar, As, q6, q7, At, q8, q9, Au, bf int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = rm, rn, ro, rA, rE, rP, sT, sU, s6, ve, vi, vj, vk, vp, vF, vG
	_, _, _, _, _, _, _, _, _ = vP, Aa, Ab, Ac, Ad, Ak, Al, Ar, Au
	ix = 0
	mN = 0
	ra = m.G0
	c = ra - 432
	m.G0 = c
	dm = l0 + 3856
	if guarded && uint64(dm) >= m.MaxMem || !guarded && uint64(dm)|(m.MemSize.Load()-uint64(dm+8)) >= 1<<48 {
		panic(oob{})
	}
	rb = *(*int64)(unsafe.Add(a, uint64(dm)))
	if rb&2048 != ix {
		goto cF
	}
	rc = *(*int64)(unsafe.Add(a, uint64(dm)))
	if base.I32_wrap_i64(rc)&1 != 0 {
		goto i
	}
	iy = l0 + 3856
	rd = *(*int64)(unsafe.Add(a, uint64(iy)))
	if rd&2 != 0 {
		goto i
	}
	re = *(*int64)(unsafe.Add(a, uint64(iy)))
	if re&32 != 0 {
		goto cG
	}
	rf = *(*int64)(unsafe.Add(a, uint64(l0+3856)))
	if rf&8192 != 0 {
		goto i
	}
	mO = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+412)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(c)+410)) = uint16(mO)
	*(*int32)(unsafe.Add(a, uint64(c)+406)) = mO
	if guarded {
		if uint64(l0+107) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(c+406) >= m.MaxMem {
			panic(oob{})
		}
	}
	dn = l0 + 107
	do = c + 406
	iz = 6
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(dn)|(m.MemSize.Load()-uint64(dn+1)) >= 1<<48 {
		panic(oob{})
	}
	vJ = int32(*(*uint8)(unsafe.Add(a, uint64(dn))))
	if !guarded && uint64(do)|(m.MemSize.Load()-uint64(do+1)) >= 1<<48 {
		panic(oob{})
	}
	vK = int32(*(*uint8)(unsafe.Add(a, uint64(do))))
	mP = vJ - vK
	if mP != 0 {
		mQ = mP
		goto cI
	}
	hb = 1
	iA = iz - hb
	if iA != 0 {
		dn = dn + hb
		do = do + hb
		iz = iA
		goto cH
	}
	mQ = 0
cI:
	if mQ != 0 {
		goto i
	}
	mR = 0
	*(*uint16)(unsafe.Add(a, uint64(c)+404)) = uint16(mR)
	*(*int32)(unsafe.Add(a, uint64(c)+400)) = mR
	if guarded {
		if uint64(l0+131) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(c+400) >= m.MaxMem {
			panic(oob{})
		}
	}
	dp = l0 + 131
	dq = c + 400
	iB = 6
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(dp)|(m.MemSize.Load()-uint64(dp+1)) >= 1<<48 {
		panic(oob{})
	}
	vL = int32(*(*uint8)(unsafe.Add(a, uint64(dp))))
	if !guarded && uint64(dq)|(m.MemSize.Load()-uint64(dq+1)) >= 1<<48 {
		panic(oob{})
	}
	vM = int32(*(*uint8)(unsafe.Add(a, uint64(dq))))
	mS = vL - vM
	if mS != 0 {
		mT = mS
		goto cK
	}
	hc = 1
	iC = iB - hc
	if iC != 0 {
		dp = dp + hc
		dq = dq + hc
		iB = iC
		goto cJ
	}
	mT = 0
cK:
	if mT != 0 {
		goto i
	}
	bf = -99
c:
	m.G0 = c + 432
	m.StepsLeft = b
	return bf
cF:
	bf = -19
	goto c
i:
	if guarded && uint64(l0+96) >= m.MaxMem || !guarded && uint64(l0+96)|(m.MemSize.Load()-uint64(l0+96+8)) >= 1<<48 {
		panic(oob{})
	}
	rg = *(*int64)(unsafe.Add(a, uint64(l0+96)))
	if base.I32_wrap_i64(rg)&1 != 0 {
		goto cL
	}
	if !guarded && uint64(l0+5096)|(m.MemSize.Load()-uint64(l0+5096+8)) >= 1<<48 {
		panic(oob{})
	}
	rh = *(*int64)(unsafe.Add(a, uint64(l0+5096)))
	m.StepsLeft = b - 1
	vN = m.T0[rh].(func(*base.Module, int64) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	if vN != 0 {
		goto cM
	}
	bg = l0 + 48
	iD = 0
	ri = m.G1
	if guarded && uint64(bg) >= m.MaxMem || !guarded && uint64(bg)|(m.MemSize.Load()-uint64(bg+8)) >= 1<<48 {
		panic(oob{})
	}
	rj = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(bg))), base.Ui64(iD), base.Ui64(ri)))
	if rj != iD {
		goto cN
	}
cO:
	rk = 0
	iE = m.G1
	rl = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(bg))), base.Ui64(iE), base.Ui64(rk)))
	if rl != iE {
		goto cP
	}
cQ:
	iF = l0 + 96
	rm = 0
	rn = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(iF))), base.Ui64(int64(4))))
	m.StepsLeft = b - 1
	Fn15207(m, l0, 7)
	a = m.M
	b = m.StepsLeft
	mU = 1
	*(*int32)(unsafe.Add(a, uint64(l0+1168))) = mU
	ro = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(iF))), base.Ui64(int64(2))))
	rp = *(*int64)(unsafe.Add(a, uint64(l0+3856)))
	if base.I32_wrap_i64(rp)&mU == 0 {
		goto cR
	}
cS:
	m.StepsLeft = b - 1
	Fn15207(m, l0, 9)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(l0+5120)|(m.MemSize.Load()-uint64(l0+5120+8)) >= 1<<48 {
		panic(oob{})
	}
	iG = *(*int64)(unsafe.Add(a, uint64(l0+5120)))
	if iG == 0 {
		goto cT
	}
	m.StepsLeft = b - 1
	vO = m.T0[iG].(func(*base.Module, int64) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	hB = vO
cU:
	bh = l0 + 1160
	vP = base.B2i32(l0 == 0)
	if guarded {
		if uint64(_consts[60]) >= m.MaxMem {
			panic(oob{})
		}
	}
	cF = -160
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(cF+1000448)|(m.MemSize.Load()-uint64(cF+1000448+8)) >= 1<<48 {
		panic(oob{})
	}
	dr = *(*int64)(unsafe.Add(a, uint64(cF+1000448)))
	if guarded && uint64(bh+int64(uint64(dr)>>3)&2305843009213693944) >= m.MaxMem || !guarded && uint64(bh+int64(uint64(dr)>>3)&2305843009213693944)|(m.MemSize.Load()-uint64(bh+int64(uint64(dr)>>3)&2305843009213693944+8)) >= 1<<48 {
		panic(oob{})
	}
	rr = *(*int64)(unsafe.Add(a, uint64(bh+int64(uint64(dr)>>3)&2305843009213693944)))
	if base.I32_wrap_i64(int64(uint64(rr)>>(uint(dr)%64))&1) != 0 {
		goto cW
	}
cX:
	iJ = cF + 16
	if iJ != 0 {
		cF = iJ
		goto cV
	}
	rv = *(*int64)(unsafe.Add(a, uint64(bh)))
	if rv&128 == 0 {
		goto cY
	}
	hC = 1
cZ:
	if hB != 0 {
		goto c0
	}
	rx = *(*int64)(unsafe.Add(a, uint64(bh)))
	if rx&256 == 0 {
		goto j
	}
	mV = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+418)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(c)+416)) = uint16(mV)
	*(*int32)(unsafe.Add(a, uint64(c)+412)) = mV
	ds = l0 + 119
	if guarded {
		if uint64(ds) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(c+412) >= m.MaxMem {
			panic(oob{})
		}
	}
	dt = ds
	du = c + 412
	iK = 6
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(dt)|(m.MemSize.Load()-uint64(dt+1)) >= 1<<48 {
		panic(oob{})
	}
	vQ = int32(*(*uint8)(unsafe.Add(a, uint64(dt))))
	if !guarded && uint64(du)|(m.MemSize.Load()-uint64(du+1)) >= 1<<48 {
		panic(oob{})
	}
	vR = int32(*(*uint8)(unsafe.Add(a, uint64(du))))
	mW = vQ - vR
	if mW != 0 {
		mX = mW
		goto c2
	}
	hd = 1
	iL = iK - hd
	if iL != 0 {
		dt = dt + hd
		du = du + hd
		iK = iL
		goto c1
	}
	mX = 0
c2:
	if mX != 0 {
		goto j
	}
	fw = *(*int64)(unsafe.Add(a, uint64(l0+3456)))
	if guarded && uint64(fw+352) >= m.MaxMem || !guarded && uint64(fw+352)|(m.MemSize.Load()-uint64(fw+352+8)) >= 1<<48 {
		panic(oob{})
	}
	bi = *(*int64)(unsafe.Add(a, uint64(fw+352)))
	mY = 0
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+430)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(c)+428)) = uint16(mY)
	*(*int32)(unsafe.Add(a, uint64(c)+424)) = mY
	iM = c + 424
	mZ = -22
	if bi == 0 {
		c5 = mZ
		goto k
	}
	if 18446744073709547520 < uint64(bi) {
		c5 = mZ
		goto k
	}
	if guarded && uint64(bi+8) >= m.MaxMem || !guarded && uint64(bi+8)|(m.MemSize.Load()-uint64(bi+8+8)) >= 1<<48 {
		panic(oob{})
	}
	dv = *(*int64)(unsafe.Add(a, uint64(bi+8)))
	if dv == 0 {
		e4 = -6
		goto s
	}
	if guarded && uint64(dv - -64) >= m.MaxMem || !guarded && uint64(dv - -64)|(m.MemSize.Load()-uint64(dv - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	iN = *(*int64)(unsafe.Add(a, uint64(dv - -64)))
	if iN == 0 {
		e4 = -6
		goto s
	}
	m.StepsLeft = b - 1
	m0 = m.T0[iN].(func(*base.Module, int64, int64, int32, int64, int64) int32)(m, bi, 1001191, 1, iM, 6)
	a = m.M
	b = m.StepsLeft
	if m0 != -22 {
		c5 = m0
		goto k
	}
	if guarded && uint64(bi) >= m.MaxMem || !guarded && uint64(bi)|(m.MemSize.Load()-uint64(bi+8)) >= 1<<48 {
		panic(oob{})
	}
	cL = *(*int64)(unsafe.Add(a, uint64(bi)))
	if cL == 0 {
		e4 = -22
		goto s
	}
	if 18446744073709547520 < uint64(cL) {
		c5 = -22
		goto k
	}
	if guarded && uint64(cL+8) >= m.MaxMem || !guarded && uint64(cL+8)|(m.MemSize.Load()-uint64(cL+8+8)) >= 1<<48 {
		panic(oob{})
	}
	dw = *(*int64)(unsafe.Add(a, uint64(cL+8)))
	if dw == 0 {
		e4 = -6
		goto s
	}
	if guarded && uint64(dw - -64) >= m.MaxMem || !guarded && uint64(dw - -64)|(m.MemSize.Load()-uint64(dw - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	iO = *(*int64)(unsafe.Add(a, uint64(dw - -64)))
	if iO == 0 {
		c5 = -6
		goto k
	}
	m.StepsLeft = b - 1
	vS = m.T0[iO].(func(*base.Module, int64, int64, int32, int64, int64) int32)(m, cL, 1001191, 1, iM, 6)
	a = m.M
	b = m.StepsLeft
	c5 = vS
k:
	e4 = c5
s:
	if e4 < 0 {
		goto j
	}
	m1 = 0
	*(*uint16)(unsafe.Add(a, uint64(c)+422)) = uint16(m1)
	*(*int32)(unsafe.Add(a, uint64(c)+418)) = m1
	if guarded {
		if uint64(c+424) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(c+418) >= m.MaxMem {
			panic(oob{})
		}
	}
	dx = c + 424
	dy = c + 418
	iP = 6
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(dx)|(m.MemSize.Load()-uint64(dx+1)) >= 1<<48 {
		panic(oob{})
	}
	vT = int32(*(*uint8)(unsafe.Add(a, uint64(dx))))
	if !guarded && uint64(dy)|(m.MemSize.Load()-uint64(dy+1)) >= 1<<48 {
		panic(oob{})
	}
	vU = int32(*(*uint8)(unsafe.Add(a, uint64(dy))))
	m2 = vT - vU
	if m2 != 0 {
		m3 = m2
		goto c4
	}
	he = 1
	iQ = iP - he
	if iQ != 0 {
		dx = dx + he
		dy = dy + he
		iP = iQ
		goto c3
	}
	m3 = 0
c4:
	if m3 == 0 {
		goto j
	}
	ry = *(*int64)(unsafe.Add(a, uint64(bh)))
	if ry&512 != 0 {
		goto c5
	}
	v1 = int32(*(*uint16)(unsafe.Add(a, uint64(c)+428)))
	*(*uint16)(unsafe.Add(a, uint64(ds)+4)) = uint16(v1)
	v2 = *(*int32)(unsafe.Add(a, uint64(c)+424))
	*(*int32)(unsafe.Add(a, uint64(ds))) = v2
j:
	gE = 0
	if hC == gE {
		e5 = gE
		e6 = mN
		goto t
	}
	m4 = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+430)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(c)+428)) = uint16(m4)
	*(*int32)(unsafe.Add(a, uint64(c)+424)) = m4
	m5 = 1
	hf = l0 + 119
	if guarded {
		if uint64(hf) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(c+424) >= m.MaxMem {
			panic(oob{})
		}
	}
	dz = hf
	dA = c + 424
	iR = 6
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(dz)|(m.MemSize.Load()-uint64(dz+1)) >= 1<<48 {
		panic(oob{})
	}
	v3 = int32(*(*uint8)(unsafe.Add(a, uint64(dz))))
	if !guarded && uint64(dA)|(m.MemSize.Load()-uint64(dA+1)) >= 1<<48 {
		panic(oob{})
	}
	v4 = int32(*(*uint8)(unsafe.Add(a, uint64(dA))))
	m6 = v3 - v4
	if m6 != 0 {
		m7 = m6
		goto c7
	}
	hg = 1
	iS = iR - hg
	if iS != 0 {
		dz = dz + hg
		dA = dA + hg
		iR = iS
		goto c6
	}
	m7 = 0
c7:
	if m7 == 0 {
		e5 = gE
		e6 = m5
		goto t
	}
	if !guarded && uint64(l0+5184)|(m.MemSize.Load()-uint64(l0+5184+8)) >= 1<<48 {
		panic(oob{})
	}
	iT = *(*int64)(unsafe.Add(a, uint64(l0+5184)))
	if iT == 0 {
		e5 = gE
		e6 = m5
		goto t
	}
	m.StepsLeft = b - 1
	m8 = m.T0[iT].(func(*base.Module, int64, int64) int32)(m, l0, hf)
	a = m.M
	b = m.StepsLeft
	e5 = m8
	e6 = base.B2i32(m8 != 0)
t:
	m9 = 0
	rz = *(*int64)(unsafe.Add(a, uint64(bh)))
	if base.B2i32(e6 == m9)&base.B2i32(rz&64 == 0) == m9 {
		goto c8
	}
c9:
	rB = *(*int64)(unsafe.Add(a, uint64(l0+3856)))
	if rB&4096 == 0 {
		e7 = e5
		goto u
	}
	rC = *(*int64)(unsafe.Add(a, uint64(bh)))
	if rC&2 != 0 {
		e7 = 0
		goto u
	}
	rD = *(*int64)(unsafe.Add(a, uint64(bh)))
	if base.I32_wrap_i64(rD)&1 != 0 {
		goto bh
	}
	iU = 0
	rE = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(l0+96))), base.Ui64(int64(512))))
	na = 0
	m.StepsLeft = b - 1
	bj = Fn15397(m, l0, 3075, na, iU, na, 200, iU)
	a = m.M
	b = m.StepsLeft
	if bj == -61 {
		goto bh
	}
	if 18446744073709547521 <= uint64(bj) {
		goto da
	}
	if guarded && uint64(bj+200) >= m.MaxMem || !guarded && uint64(bj+200)|(m.MemSize.Load()-uint64(bj+200+8)) >= 1<<48 {
		panic(oob{})
	}
	fx = *(*int64)(unsafe.Add(a, uint64(bj+200)))
	if guarded && uint64(fx) >= m.MaxMem || !guarded && uint64(fx)|(m.MemSize.Load()-uint64(fx+1)) >= 1<<48 {
		panic(oob{})
	}
	v5 = int32(*(*uint8)(unsafe.Add(a, uint64(fx))))
	if bj == 0 {
		goto L
	}
	dB = bj + 212
	if !guarded && uint64(dB)|(m.MemSize.Load()-uint64(dB+4)) >= 1<<48 {
		panic(oob{})
	}
	v6 = *(*int32)(unsafe.Add(a, uint64(dB)))
	if v6 == 1 {
		goto bi
	}
	nb = 1
	nc = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(dB))), base.Ui32(nb)))
	if nc == nb {
		goto bi
	}
	if 0 < nc {
		goto L
	}
	m.StepsLeft = b - 1
	Fn8312(m, dB, 3)
	a = m.M
	b = m.StepsLeft
db:
	hD = v5
dc:
	if hD != 0 {
		gF = hD
		goto bj
	}
bh:
	nd = 0
	iX = 0
	m.StepsLeft = b - 1
	bk = Fn15397(m, l0, 4097, nd, iX, nd, 200, iX)
	a = m.M
	b = m.StepsLeft
	if bk != -61 {
		goto dd
	}
de:
	ng = 0
	i0 = 0
	m.StepsLeft = b - 1
	cM = Fn15397(m, l0, 4105, ng, i0, ng, 200, i0)
	a = m.M
	b = m.StepsLeft
	if cM == -61 {
		goto bk
	}
	if uint64(cM) < 18446744073709547521 {
		goto df
	}
	if l0 == 0 {
		goto dg
	}
	rJ = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	i1 = rJ
dh:
	if guarded && uint64(c+304) >= m.MaxMem || !guarded && uint64(c+304)|(m.MemSize.Load()-uint64(c+304+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+304))) = cM
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+300)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+296)) = 4105
	*(*int64)(unsafe.Add(a, uint64(c)+288)) = i1
	rK = m.G0
	i2 = 32
	y = rK - i2
	m.G0 = y
	if guarded && uint64(y) >= m.MaxMem || !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(y)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(y)+8)) = c + 288
	*(*int64)(unsafe.Add(a, uint64(y))) = y + 16
	if !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(y)+24)) = y + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, y)
	a = m.M
	b = m.StepsLeft
	m.G0 = y + i2
	gF = base.I32_wrap_i64(cM)
bj:
	if gF < 0 {
		e7 = gF
		goto u
	}
bk:
	e7 = 0
u:
	rL = *(*int64)(unsafe.Add(a, uint64(l0+3856)))
	if rL&2 != 0 {
		goto di
	}
	hF = e7
dj:
	if hF != 0 {
		aF = hF
		goto d
	}
	nn = 0
	i6 = l0 + 3856
	rM = *(*int64)(unsafe.Add(a, uint64(i6)))
	if rM&4096 != 0 {
		aF = nn
		goto d
	}
	rN = *(*int64)(unsafe.Add(a, uint64(i6)))
	if rN&8192 != 0 {
		aF = nn
		goto d
	}
	rO = *(*int64)(unsafe.Add(a, uint64(l0+1160)))
	if base.I32_wrap_i64(rO)&1 != 0 {
		goto bl
	}
	i7 = 0
	rP = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(l0+96))), base.Ui64(int64(512))))
	no = 0
	m.StepsLeft = b - 1
	bl = Fn15397(m, l0, 3075, no, i7, no, 200, i7)
	a = m.M
	b = m.StepsLeft
	if bl == -61 {
		goto bl
	}
	if 18446744073709547521 <= uint64(bl) {
		goto dk
	}
	if guarded && uint64(bl+200) >= m.MaxMem || !guarded && uint64(bl+200)|(m.MemSize.Load()-uint64(bl+200+8)) >= 1<<48 {
		panic(oob{})
	}
	fz = *(*int64)(unsafe.Add(a, uint64(bl+200)))
	if guarded && uint64(fz) >= m.MaxMem || !guarded && uint64(fz)|(m.MemSize.Load()-uint64(fz+1)) >= 1<<48 {
		panic(oob{})
	}
	wd = int32(*(*uint8)(unsafe.Add(a, uint64(fz))))
	if bl == 0 {
		goto M
	}
	dF = bl + 212
	if !guarded && uint64(dF)|(m.MemSize.Load()-uint64(dF+4)) >= 1<<48 {
		panic(oob{})
	}
	we = *(*int32)(unsafe.Add(a, uint64(dF)))
	if we == 1 {
		goto bm
	}
	np = 1
	nq = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(dF))), base.Ui32(np)))
	if nq == np {
		goto bm
	}
	if 0 < nq {
		goto M
	}
	m.StepsLeft = b - 1
	Fn8312(m, dF, 3)
	a = m.M
	b = m.StepsLeft
dl:
	hG = wd
dm:
	if hG != 0 {
		e8 = hG
		goto N
	}
bl:
	nr = 0
	ja = 0
	m.StepsLeft = b - 1
	bm = Fn15397(m, l0, 4099, nr, ja, nr, 200, ja)
	a = m.M
	b = m.StepsLeft
	if bm != -61 {
		goto dn
	}
do:
	nu = 0
	jd = 0
	m.StepsLeft = b - 1
	bn = Fn15397(m, l0, 4097, nu, jd, nu, 200, jd)
	a = m.M
	b = m.StepsLeft
	if bn != -61 {
		goto dp
	}
dq:
	nx = 0
	jg = 0
	m.StepsLeft = b - 1
	cN = Fn15397(m, l0, 4105, nx, jg, nx, 200, jg)
	a = m.M
	b = m.StepsLeft
	if cN == -61 {
		goto bn
	}
	if uint64(cN) < 18446744073709547521 {
		goto dr
	}
	if l0 == 0 {
		goto ds
	}
	rW = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	jh = rW
dt:
	if guarded && uint64(c+176) >= m.MaxMem || !guarded && uint64(c+176)|(m.MemSize.Load()-uint64(c+176+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+176))) = cN
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+172)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+168)) = 4105
	*(*int64)(unsafe.Add(a, uint64(c)+160)) = jh
	rX = m.G0
	ji = 32
	C = rX - ji
	m.G0 = C
	if guarded && uint64(C) >= m.MaxMem || !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(C)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(C)+8)) = c + 160
	*(*int64)(unsafe.Add(a, uint64(C))) = C + 16
	if !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(C)+24)) = C + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, C)
	a = m.M
	b = m.StepsLeft
	m.G0 = C + ji
	e8 = base.I32_wrap_i64(cN)
N:
	if e8 < 0 {
		aF = e8
		goto d
	}
bn:
	wk = int32(*(*uint8)(unsafe.Add(a, uint64(l0+1008))))
	if uint32(wk) < 2 {
		goto O
	}
	rY = *(*int64)(unsafe.Add(a, uint64(l0+1160)))
	if rY&16 != 0 {
		goto O
	}
	nA = 0
	jj = 0
	m.StepsLeft = b - 1
	bo = Fn15397(m, l0, 4098, nA, jj, nA, 200, jj)
	a = m.M
	b = m.StepsLeft
	if bo == -61 {
		goto O
	}
	if 18446744073709547521 <= uint64(bo) {
		goto du
	}
	if guarded && uint64(bo+200) >= m.MaxMem || !guarded && uint64(bo+200)|(m.MemSize.Load()-uint64(bo+200+8)) >= 1<<48 {
		panic(oob{})
	}
	fC = *(*int64)(unsafe.Add(a, uint64(bo+200)))
	if guarded && uint64(fC) >= m.MaxMem || !guarded && uint64(fC)|(m.MemSize.Load()-uint64(fC+1)) >= 1<<48 {
		panic(oob{})
	}
	wl = int32(*(*uint8)(unsafe.Add(a, uint64(fC))))
	if bo == 0 {
		goto P
	}
	dI = bo + 212
	if !guarded && uint64(dI)|(m.MemSize.Load()-uint64(dI+4)) >= 1<<48 {
		panic(oob{})
	}
	wm = *(*int32)(unsafe.Add(a, uint64(dI)))
	if wm == 1 {
		goto bo
	}
	nB = 1
	nC = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(dI))), base.Ui32(nB)))
	if nC == nB {
		goto bo
	}
	if 0 < nC {
		goto P
	}
	m.StepsLeft = b - 1
	Fn8312(m, dI, 3)
	a = m.M
	b = m.StepsLeft
dv:
	hJ = wl
dw:
	if hJ != 0 {
		l = hJ
		goto b
	}
O:
	gG = 0
	r1 = m.G0
	bp = r1 - 32
	m.G0 = bp
	wn = 1
	if guarded && uint64(bp) >= m.MaxMem || !guarded && uint64(bp)|(m.MemSize.Load()-uint64(bp+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bp)+31)) = uint8(wn)
	wo = int32(*(*uint8)(unsafe.Add(a, uint64(l0+650))))
	if wo&8 == gG {
		c6 = gG
		goto v
	}
	r2 = *(*int64)(unsafe.Add(a, uint64(l0+3856)))
	if r2&524288 == 0 {
		c6 = gG
		goto v
	}
	nD = 1
	*(*uint8)(unsafe.Add(a, uint64(l0+643))) = uint8(nD)
	m.StepsLeft = b - 1
	bq = Fn15397(m, l0, 3158, nD, bp+31, 0, 200, 0)
	a = m.M
	b = m.StepsLeft
	if bq == -61 {
		c6 = gG
		goto v
	}
	if 18446744073709547521 <= uint64(bq) {
		goto dx
	}
	if guarded && uint64(bq+200) >= m.MaxMem || !guarded && uint64(bq+200)|(m.MemSize.Load()-uint64(bq+200+8)) >= 1<<48 {
		panic(oob{})
	}
	fD = *(*int64)(unsafe.Add(a, uint64(bq+200)))
	if guarded && uint64(fD) >= m.MaxMem || !guarded && uint64(fD)|(m.MemSize.Load()-uint64(fD+1)) >= 1<<48 {
		panic(oob{})
	}
	wp = int32(*(*uint8)(unsafe.Add(a, uint64(fD))))
	if bq == 0 {
		goto Q
	}
	dJ = bq + 212
	if !guarded && uint64(dJ)|(m.MemSize.Load()-uint64(dJ+4)) >= 1<<48 {
		panic(oob{})
	}
	wq = *(*int32)(unsafe.Add(a, uint64(dJ)))
	if wq == 1 {
		goto bp
	}
	nE = 1
	nF = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(dJ))), base.Ui32(nE)))
	if nF == nE {
		goto bp
	}
	if 0 < nF {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn8312(m, dJ, 3)
	a = m.M
	b = m.StepsLeft
dy:
	c6 = wp
v:
	m.G0 = bp + 32
	if c6 != 0 {
		l = c6
		goto b
	}
	gH = 0
	r5 = m.G0
	aG = r5 - 272
	m.G0 = aG
	wr = int32(*(*uint8)(unsafe.Add(a, uint64(l0+650))))
	if wr&8 == gH {
		c7 = gH
		goto w
	}
	r6 = *(*int64)(unsafe.Add(a, uint64(l0+3856)))
	if r6&524288 != 0 {
		c7 = gH
		goto w
	}
	hK = 0
	base.MemoryFill64(m, l0+396, hK, int64(240))
	jp = aG + 31
	base.MemoryFill64(m, jp, hK, int64(241))
	m.StepsLeft = b - 1
	br = Fn15397(m, l0, 3154, 241, jp, hK, 200, 0)
	a = m.M
	b = m.StepsLeft
	if br == -61 {
		c7 = gH
		goto w
	}
	if 18446744073709547521 <= uint64(br) {
		goto dz
	}
	if guarded && uint64(br+200) >= m.MaxMem || !guarded && uint64(br+200)|(m.MemSize.Load()-uint64(br+200+8)) >= 1<<48 {
		panic(oob{})
	}
	fE = *(*int64)(unsafe.Add(a, uint64(br+200)))
	if guarded && uint64(fE) >= m.MaxMem || !guarded && uint64(fE)|(m.MemSize.Load()-uint64(fE+1)) >= 1<<48 {
		panic(oob{})
	}
	ws = int32(*(*uint8)(unsafe.Add(a, uint64(fE))))
	if br == 0 {
		goto R
	}
	dL = br + 212
	if !guarded && uint64(dL)|(m.MemSize.Load()-uint64(dL+4)) >= 1<<48 {
		panic(oob{})
	}
	wt = *(*int32)(unsafe.Add(a, uint64(dL)))
	if wt == 1 {
		goto bq
	}
	nG = 1
	nH = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(dL))), base.Ui32(nG)))
	if nH == nG {
		goto bq
	}
	if 0 < nH {
		goto R
	}
	m.StepsLeft = b - 1
	Fn8312(m, dL, 3)
	a = m.M
	b = m.StepsLeft
dA:
	c7 = ws
w:
	m.G0 = aG + 272
	if c7 != 0 {
		l = c7
		goto b
	}
	hL = 0
	r9 = m.G0
	bs = r9 - 32
	m.G0 = bs
	wu = int32(*(*uint8)(unsafe.Add(a, uint64(l0+647))))
	if wu&64 == hL {
		goto dB
	}
dC:
	wv = int32(*(*uint8)(unsafe.Add(a, uint64(l0+650))))
	hM = 1
	ww = wv&hM + hM
	if guarded && uint64(bs) >= m.MaxMem || !guarded && uint64(bs)|(m.MemSize.Load()-uint64(bs+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bs)+31)) = uint8(ww)
	m.StepsLeft = b - 1
	bt = Fn15397(m, l0, 3141, hM, bs+31, 0, 200, 0)
	a = m.M
	b = m.StepsLeft
	if bt == -61 {
		e9 = hL
		goto S
	}
	if 18446744073709547521 <= uint64(bt) {
		goto dD
	}
	if guarded && uint64(bt+200) >= m.MaxMem || !guarded && uint64(bt+200)|(m.MemSize.Load()-uint64(bt+200+8)) >= 1<<48 {
		panic(oob{})
	}
	fF = *(*int64)(unsafe.Add(a, uint64(bt+200)))
	if guarded && uint64(fF) >= m.MaxMem || !guarded && uint64(fF)|(m.MemSize.Load()-uint64(fF+1)) >= 1<<48 {
		panic(oob{})
	}
	wx = int32(*(*uint8)(unsafe.Add(a, uint64(fF))))
	if bt == 0 {
		goto T
	}
	dM = bt + 212
	if !guarded && uint64(dM)|(m.MemSize.Load()-uint64(dM+4)) >= 1<<48 {
		panic(oob{})
	}
	wy = *(*int32)(unsafe.Add(a, uint64(dM)))
	if wy == 1 {
		goto br
	}
	nI = 1
	nJ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(dM))), base.Ui32(nI)))
	if nJ == nI {
		goto br
	}
	if 0 < nJ {
		goto T
	}
	m.StepsLeft = b - 1
	Fn8312(m, dM, 3)
	a = m.M
	b = m.StepsLeft
dE:
	e9 = wx
S:
	m.G0 = bs + 32
	if e9 != 0 {
		l = e9
		goto b
	}
	wz = int32(*(*uint8)(unsafe.Add(a, uint64(l0+651))))
	if wz&2 == 0 {
		goto bs
	}
	nK = 0
	jv = 0
	m.StepsLeft = b - 1
	bu = Fn15397(m, l0, 3160, nK, jv, nK, 200, jv)
	a = m.M
	b = m.StepsLeft
	if bu == -61 {
		goto bs
	}
	if 18446744073709547521 <= uint64(bu) {
		goto dF
	}
	if guarded && uint64(bu+200) >= m.MaxMem || !guarded && uint64(bu+200)|(m.MemSize.Load()-uint64(bu+200+8)) >= 1<<48 {
		panic(oob{})
	}
	fG = *(*int64)(unsafe.Add(a, uint64(bu+200)))
	if guarded && uint64(fG) >= m.MaxMem || !guarded && uint64(fG)|(m.MemSize.Load()-uint64(fG+1)) >= 1<<48 {
		panic(oob{})
	}
	wA = int32(*(*uint8)(unsafe.Add(a, uint64(fG))))
	if bu == 0 {
		goto U
	}
	dN = bu + 212
	if !guarded && uint64(dN)|(m.MemSize.Load()-uint64(dN+4)) >= 1<<48 {
		panic(oob{})
	}
	wB = *(*int32)(unsafe.Add(a, uint64(dN)))
	if wB == 1 {
		goto bt
	}
	nL = 1
	nM = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(dN))), base.Ui32(nL)))
	if nM == nL {
		goto bt
	}
	if 0 < nM {
		goto U
	}
	m.StepsLeft = b - 1
	Fn8312(m, dN, 3)
	a = m.M
	b = m.StepsLeft
dG:
	hN = wA
dH:
	if hN != 0 {
		l = hN
		goto b
	}
bs:
	hO = 0
	sf = m.G0
	bv = sf - 32
	m.G0 = bv
	wC = int32(*(*int8)(unsafe.Add(a, uint64(l0+651))))
	if hO <= wC {
		fa = hO
		goto V
	}
	nN = 1
	if guarded && uint64(bv) >= m.MaxMem || !guarded && uint64(bv)|(m.MemSize.Load()-uint64(bv+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bv)+31)) = uint8(nN)
	m.StepsLeft = b - 1
	bw = Fn15397(m, l0, 4100, nN, bv+31, 0, 200, 0)
	a = m.M
	b = m.StepsLeft
	if bw == -61 {
		fa = hO
		goto V
	}
	if 18446744073709547521 <= uint64(bw) {
		goto dI
	}
	if guarded && uint64(bw+200) >= m.MaxMem || !guarded && uint64(bw+200)|(m.MemSize.Load()-uint64(bw+200+8)) >= 1<<48 {
		panic(oob{})
	}
	fH = *(*int64)(unsafe.Add(a, uint64(bw+200)))
	if guarded && uint64(fH) >= m.MaxMem || !guarded && uint64(fH)|(m.MemSize.Load()-uint64(fH+1)) >= 1<<48 {
		panic(oob{})
	}
	wD = int32(*(*uint8)(unsafe.Add(a, uint64(fH))))
	if bw == 0 {
		goto W
	}
	dO = bw + 212
	if !guarded && uint64(dO)|(m.MemSize.Load()-uint64(dO+4)) >= 1<<48 {
		panic(oob{})
	}
	wE = *(*int32)(unsafe.Add(a, uint64(dO)))
	if wE == 1 {
		goto bu
	}
	nO = 1
	nP = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(dO))), base.Ui32(nO)))
	if nP == nO {
		goto bu
	}
	if 0 < nP {
		goto W
	}
	m.StepsLeft = b - 1
	Fn8312(m, dO, 3)
	a = m.M
	b = m.StepsLeft
dJ:
	fa = wD
V:
	m.G0 = bv + 32
	if fa != 0 {
		l = fa
		goto b
	}
	nQ = 0
	si = m.G0
	hj = 32
	bx = si - hj
	m.G0 = bx
	sj = *(*int64)(unsafe.Add(a, uint64(l0+96)))
	sk = *(*int64)(unsafe.Add(a, uint64(l0+3856)))
	jB = int64(uint64(sk&4294967296) >> (uint(hj) % 64))
	if guarded && uint64(bx) >= m.MaxMem || !guarded && uint64(bx)|(m.MemSize.Load()-uint64(bx+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bx)+31)) = uint8(jB)
	if base.I32_wrap_i64(jB) == base.I32_wrap_i64(int64(uint64(sj&hj)>>5)) {
		fb = nQ
		goto X
	}
	m.StepsLeft = b - 1
	cs = Fn15397(m, l0, 3104, 1, bx+31, 0, 200, 0)
	a = m.M
	b = m.StepsLeft
	if cs == -61 {
		fb = nQ
		goto X
	}
	if 18446744073709547521 <= uint64(cs) {
		goto dK
	}
	if guarded && uint64(cs+200) >= m.MaxMem || !guarded && uint64(cs+200)|(m.MemSize.Load()-uint64(cs+200+8)) >= 1<<48 {
		panic(oob{})
	}
	fI = *(*int64)(unsafe.Add(a, uint64(cs+200)))
	if guarded && uint64(fI) >= m.MaxMem || !guarded && uint64(fI)|(m.MemSize.Load()-uint64(fI+1)) >= 1<<48 {
		panic(oob{})
	}
	wF = int32(*(*uint8)(unsafe.Add(a, uint64(fI))))
	m.StepsLeft = b - 1
	Fn11538(m, cs)
	a = m.M
	b = m.StepsLeft
	fb = wF
X:
	m.G0 = bx + 32
	if fb != 0 {
		l = fb
		goto b
	}
	wG = int32(*(*uint8)(unsafe.Add(a, uint64(l0+648))))
	if wG&32 == 0 {
		goto dL
	}
	sU = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(l0+3856))), base.Ui64(int64(-34359738369))))
dM:
	w2 = int32(*(*uint8)(unsafe.Add(a, uint64(l0+648))))
	if w2&64 == 0 {
		goto Y
	}
	co = m.G0
	aH = co + -64
	m.G0 = aH
	ob = 0
	j2 = 0
	m.StepsLeft = b - 1
	bI = Fn15397(m, l0, 8195, ob, j2, ob, 200, j2)
	a = m.M
	b = m.StepsLeft
	if bI != -61 {
		goto dN
	}
dO:
	w5 = int32(*(*int8)(unsafe.Add(a, uint64(l0+675))))
	if 0 <= w5 {
		goto dP
	}
	hW = 0
	w6 = int32(*(*uint8)(unsafe.Add(a, uint64(l0+991))))
	if w6&4 == hW {
		cR = hW
		goto l
	}
	oe = 0
	j5 = 0
	m.StepsLeft = b - 1
	bJ = Fn15397(m, l0, 8327, oe, j5, oe, 200, j5)
	a = m.M
	b = m.StepsLeft
	if bJ == -61 {
		cR = hW
		goto l
	}
	if 18446744073709547521 <= uint64(bJ) {
		goto dQ
	}
	if guarded && uint64(bJ+200) >= m.MaxMem || !guarded && uint64(bJ+200)|(m.MemSize.Load()-uint64(bJ+200+8)) >= 1<<48 {
		panic(oob{})
	}
	fT = *(*int64)(unsafe.Add(a, uint64(bJ+200)))
	if guarded && uint64(fT) >= m.MaxMem || !guarded && uint64(fT)|(m.MemSize.Load()-uint64(fT+1)) >= 1<<48 {
		panic(oob{})
	}
	w7 = int32(*(*uint8)(unsafe.Add(a, uint64(fT))))
	if bJ == 0 {
		goto Z
	}
	d4 = bJ + 212
	if !guarded && uint64(d4)|(m.MemSize.Load()-uint64(d4+4)) >= 1<<48 {
		panic(oob{})
	}
	w8 = *(*int32)(unsafe.Add(a, uint64(d4)))
	if w8 == 1 {
		goto bv
	}
	of = 1
	og = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(d4))), base.Ui32(of)))
	if og == of {
		goto bv
	}
	if 0 < og {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn8312(m, d4, 3)
	a = m.M
	b = m.StepsLeft
dR:
	cR = w7
l:
	m.G0 = aH - -64
	if cR != 0 {
		l = cR
		goto b
	}
	hX = 0
	cp = m.G0
	aI = cp + -64
	m.G0 = aI
	w9 = int32(*(*uint8)(unsafe.Add(a, uint64(l0+671))))
	if w9&112 == hX {
		goto bw
	}
	xa = int32(*(*uint8)(unsafe.Add(a, uint64(l0+985))))
	if xa&32 == 0 {
		goto bw
	}
	oh = 0
	j8 = 0
	m.StepsLeft = b - 1
	bK = Fn15397(m, l0, 8288, oh, j8, oh, 200, j8)
	a = m.M
	b = m.StepsLeft
	if bK == -61 {
		cS = hX
		goto m
	}
	if 18446744073709547521 <= uint64(bK) {
		goto dS
	}
	if guarded && uint64(bK+200) >= m.MaxMem || !guarded && uint64(bK+200)|(m.MemSize.Load()-uint64(bK+200+8)) >= 1<<48 {
		panic(oob{})
	}
	fU = *(*int64)(unsafe.Add(a, uint64(bK+200)))
	if guarded && uint64(fU) >= m.MaxMem || !guarded && uint64(fU)|(m.MemSize.Load()-uint64(fU+1)) >= 1<<48 {
		panic(oob{})
	}
	xb = int32(*(*uint8)(unsafe.Add(a, uint64(fU))))
	if bK == 0 {
		goto aa
	}
	d5 = bK + 212
	if !guarded && uint64(d5)|(m.MemSize.Load()-uint64(d5+4)) >= 1<<48 {
		panic(oob{})
	}
	xc = *(*int32)(unsafe.Add(a, uint64(d5)))
	if xc == 1 {
		goto bx
	}
	oi = 1
	oj = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(d5))), base.Ui32(oi)))
	if oj == oi {
		goto bx
	}
	if 0 < oj {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn8312(m, d5, 3)
	a = m.M
	b = m.StepsLeft
dT:
	cS = xb
m:
	m.G0 = aI - -64
	if cS != 0 {
		l = cS
		goto b
	}
	hY = 0
	s3 = m.G0
	aP = s3 - 32
	m.G0 = aP
	ke = 0
	m.StepsLeft = b - 1
	bM = Fn15397(m, l0, 8220, hY, ke, hY, 200, ke)
	a = m.M
	b = m.StepsLeft
	if bM == -61 {
		gR = hY
		goto by
	}
	if 18446744073709547521 <= uint64(bM) {
		goto dU
	}
	if guarded && uint64(bM+200) >= m.MaxMem || !guarded && uint64(bM+200)|(m.MemSize.Load()-uint64(bM+200+8)) >= 1<<48 {
		panic(oob{})
	}
	fW = *(*int64)(unsafe.Add(a, uint64(bM+200)))
	if guarded && uint64(fW) >= m.MaxMem || !guarded && uint64(fW)|(m.MemSize.Load()-uint64(fW+1)) >= 1<<48 {
		panic(oob{})
	}
	xf = int32(*(*uint8)(unsafe.Add(a, uint64(fW))))
	if bM == 0 {
		goto ab
	}
	d8 = bM + 212
	if !guarded && uint64(d8)|(m.MemSize.Load()-uint64(d8+4)) >= 1<<48 {
		panic(oob{})
	}
	xg = *(*int32)(unsafe.Add(a, uint64(d8)))
	if xg == 1 {
		goto bz
	}
	on = 1
	oo = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(d8))), base.Ui32(on)))
	if oo == on {
		goto bz
	}
	if 0 < oo {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn8312(m, d8, 3)
	a = m.M
	b = m.StepsLeft
dV:
	gR = xf
by:
	m.G0 = aP + 32
	if gR != 0 {
		l = gR
		goto b
	}
	xh = int32(*(*uint8)(unsafe.Add(a, uint64(l0+648))))
	if xh&32 == 0 {
		goto Y
	}
	s6 = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(l0+3856))), base.Ui64(int64(67108864))))
Y:
	m.StepsLeft = b - 1
	op = Fn15468(m, l0)
	a = m.M
	b = m.StepsLeft
	if op != 0 {
		h = op
		goto a
	}
	gS = 0
	s7 = m.G0
	s = s7 - 32
	m.G0 = s
	xi = int32(*(*uint8)(unsafe.Add(a, uint64(l0+950))))
	if xi&32 == gS {
		db = gS
		goto x
	}
	s8 = *(*int64)(unsafe.Add(a, uint64(l0+1160)))
	if s8&32 != 0 {
		db = gS
		goto x
	}
	hZ = 0
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+30)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(s)+28)) = uint16(hZ)
	*(*int32)(unsafe.Add(a, uint64(s)+24)) = hZ
	xj = 1
	if !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+31)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(s)+30)) = uint8(xj)
	m.StepsLeft = b - 1
	bN = Fn15397(m, l0, 3085, 7, s+24, hZ, 200, 0)
	a = m.M
	b = m.StepsLeft
	if bN == -61 {
		db = gS
		goto x
	}
	if 18446744073709547521 <= uint64(bN) {
		goto dW
	}
	if guarded && uint64(bN+200) >= m.MaxMem || !guarded && uint64(bN+200)|(m.MemSize.Load()-uint64(bN+200+8)) >= 1<<48 {
		panic(oob{})
	}
	fX = *(*int64)(unsafe.Add(a, uint64(bN+200)))
	if guarded && uint64(fX) >= m.MaxMem || !guarded && uint64(fX)|(m.MemSize.Load()-uint64(fX+1)) >= 1<<48 {
		panic(oob{})
	}
	xk = int32(*(*uint8)(unsafe.Add(a, uint64(fX))))
	if bN == 0 {
		goto ac
	}
	d9 = bN + 212
	if !guarded && uint64(d9)|(m.MemSize.Load()-uint64(d9+4)) >= 1<<48 {
		panic(oob{})
	}
	xl = *(*int32)(unsafe.Add(a, uint64(d9)))
	if xl == 1 {
		goto bA
	}
	oq = 1
	or = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(d9))), base.Ui32(oq)))
	if or == oq {
		goto bA
	}
	if 0 < or {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn8312(m, d9, 3)
	a = m.M
	b = m.StepsLeft
dX:
	db = xk
x:
	m.G0 = s + 32
	if db != 0 {
		h = db
		goto a
	}
	h0 = 0
	tb = m.G0
	bO = tb - 32
	m.G0 = bO
	xm = int32(*(*uint8)(unsafe.Add(a, uint64(l0+949))))
	if xm&16 == h0 {
		fd = h0
		goto ad
	}
	xn = int32(*(*uint8)(unsafe.Add(a, uint64(l0+645))))
	os = 3
	ot = int32(*(*int8)(unsafe.Add(a, uint64(l0+644))))
	ou = int32(uint32(ot)>>5) & os
	if ot < 0 {
		goto dY
	}
	ov = ou
dZ:
	xo = xn<<(uint(os)%32)&8 | ov
	if guarded && uint64(bO) >= m.MaxMem || !guarded && uint64(bO)|(m.MemSize.Load()-uint64(bO+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(bO)+30)) = uint16(xo)
	m.StepsLeft = b - 1
	bP = Fn15397(m, l0, 2063, 2, bO+30, 0, 200, 0)
	a = m.M
	b = m.StepsLeft
	if bP == -61 {
		fd = h0
		goto ad
	}
	if 18446744073709547521 <= uint64(bP) {
		goto d0
	}
	if guarded && uint64(bP+200) >= m.MaxMem || !guarded && uint64(bP+200)|(m.MemSize.Load()-uint64(bP+200+8)) >= 1<<48 {
		panic(oob{})
	}
	fY = *(*int64)(unsafe.Add(a, uint64(bP+200)))
	if guarded && uint64(fY) >= m.MaxMem || !guarded && uint64(fY)|(m.MemSize.Load()-uint64(fY+1)) >= 1<<48 {
		panic(oob{})
	}
	xp = int32(*(*uint8)(unsafe.Add(a, uint64(fY))))
	if bP == 0 {
		goto ae
	}
	ea = bP + 212
	if !guarded && uint64(ea)|(m.MemSize.Load()-uint64(ea+4)) >= 1<<48 {
		panic(oob{})
	}
	xq = *(*int32)(unsafe.Add(a, uint64(ea)))
	if xq == 1 {
		goto bB
	}
	ow = 1
	ox = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(ea))), base.Ui32(ow)))
	if ox == ow {
		goto bB
	}
	if 0 < ox {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn8312(m, ea, 3)
	a = m.M
	b = m.StepsLeft
d1:
	fd = xp
ad:
	m.G0 = bO + 32
	if fd != 0 {
		h = fd
		goto a
	}
	xr = int32(*(*uint8)(unsafe.Add(a, uint64(l0+952))))
	if xr&1 == 0 {
		goto bC
	}
	oy = 0
	kn = 0
	m.StepsLeft = b - 1
	bQ = Fn15397(m, l0, 3099, oy, kn, oy, 200, kn)
	a = m.M
	b = m.StepsLeft
	if bQ == -61 {
		goto bC
	}
	if 18446744073709547521 <= uint64(bQ) {
		goto d2
	}
	if guarded && uint64(bQ+200) >= m.MaxMem || !guarded && uint64(bQ+200)|(m.MemSize.Load()-uint64(bQ+200+8)) >= 1<<48 {
		panic(oob{})
	}
	fZ = *(*int64)(unsafe.Add(a, uint64(bQ+200)))
	if guarded && uint64(fZ) >= m.MaxMem || !guarded && uint64(fZ)|(m.MemSize.Load()-uint64(fZ+1)) >= 1<<48 {
		panic(oob{})
	}
	xs = int32(*(*uint8)(unsafe.Add(a, uint64(fZ))))
	if bQ == 0 {
		goto af
	}
	eb = bQ + 212
	if !guarded && uint64(eb)|(m.MemSize.Load()-uint64(eb+4)) >= 1<<48 {
		panic(oob{})
	}
	xt = *(*int32)(unsafe.Add(a, uint64(eb)))
	if xt == 1 {
		goto bD
	}
	oz = 1
	oA = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(eb))), base.Ui32(oz)))
	if oA == oz {
		goto bD
	}
	if 0 < oA {
		goto af
	}
	m.StepsLeft = b - 1
	Fn8312(m, eb, 3)
	a = m.M
	b = m.StepsLeft
d3:
	h1 = xs
d4:
	if h1 != 0 {
		h = h1
		goto a
	}
bC:
	fe = 0
	tg = m.G0
	aQ = tg - 32
	m.G0 = aQ
	xu = int32(*(*uint8)(unsafe.Add(a, uint64(l0+962))))
	if xu&4 == fe {
		cT = fe
		goto n
	}
	xv = int32(*(*uint8)(unsafe.Add(a, uint64(l0+650))))
	if xv&32 == 0 {
		cT = fe
		goto n
	}
	th = *(*int64)(unsafe.Add(a, uint64(l0+1160)))
	if th&131072 != 0 {
		cT = fe
		goto n
	}
	oB = 0
	kq = 0
	m.StepsLeft = b - 1
	bR = Fn15397(m, l0, 3162, oB, kq, oB, 200, kq)
	a = m.M
	b = m.StepsLeft
	if bR == -61 {
		cT = fe
		goto n
	}
	if 18446744073709547521 <= uint64(bR) {
		goto d5
	}
	if guarded && uint64(bR+200) >= m.MaxMem || !guarded && uint64(bR+200)|(m.MemSize.Load()-uint64(bR+200+8)) >= 1<<48 {
		panic(oob{})
	}
	f0 = *(*int64)(unsafe.Add(a, uint64(bR+200)))
	if guarded && uint64(f0) >= m.MaxMem || !guarded && uint64(f0)|(m.MemSize.Load()-uint64(f0+1)) >= 1<<48 {
		panic(oob{})
	}
	xw = int32(*(*uint8)(unsafe.Add(a, uint64(f0))))
	if bR == 0 {
		goto ag
	}
	ed = bR + 212
	if !guarded && uint64(ed)|(m.MemSize.Load()-uint64(ed+4)) >= 1<<48 {
		panic(oob{})
	}
	xx = *(*int32)(unsafe.Add(a, uint64(ed)))
	if xx == 1 {
		goto bE
	}
	oC = 1
	oD = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(ed))), base.Ui32(oC)))
	if oD == oC {
		goto bE
	}
	if 0 < oD {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn8312(m, ed, 3)
	a = m.M
	b = m.StepsLeft
d6:
	cT = xw
n:
	m.G0 = aQ + 32
	if cT != 0 {
		h = cT
		goto a
	}
	gT = 0
	tk = m.G0
	aR = tk - 32
	m.G0 = aR
	xy = int32(*(*uint8)(unsafe.Add(a, uint64(l0+957))))
	if xy&1 == gT {
		dc = gT
		goto y
	}
	tl = *(*int64)(unsafe.Add(a, uint64(l0+1160)))
	if tl&8589934592 != 0 {
		dc = gT
		goto y
	}
	oE = 0
	kt = 0
	m.StepsLeft = b - 1
	bS = Fn15397(m, l0, 3142, oE, kt, oE, 200, kt)
	a = m.M
	b = m.StepsLeft
	if bS == -61 {
		dc = gT
		goto y
	}
	if 18446744073709547521 <= uint64(bS) {
		goto d7
	}
	if guarded && uint64(bS+200) >= m.MaxMem || !guarded && uint64(bS+200)|(m.MemSize.Load()-uint64(bS+200+8)) >= 1<<48 {
		panic(oob{})
	}
	f1 = *(*int64)(unsafe.Add(a, uint64(bS+200)))
	if guarded && uint64(f1) >= m.MaxMem || !guarded && uint64(f1)|(m.MemSize.Load()-uint64(f1+1)) >= 1<<48 {
		panic(oob{})
	}
	xz = int32(*(*uint8)(unsafe.Add(a, uint64(f1))))
	if bS == 0 {
		goto ah
	}
	ef = bS + 212
	if !guarded && uint64(ef)|(m.MemSize.Load()-uint64(ef+4)) >= 1<<48 {
		panic(oob{})
	}
	xA = *(*int32)(unsafe.Add(a, uint64(ef)))
	if xA == 1 {
		goto bF
	}
	oF = 1
	oG = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(ef))), base.Ui32(oF)))
	if oG == oF {
		goto bF
	}
	if 0 < oG {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn8312(m, ef, 3)
	a = m.M
	b = m.StepsLeft
d8:
	dc = xz
y:
	m.G0 = aR + 32
	if dc != 0 {
		h = dc
		goto a
	}
	h2 = 0
	to = m.G0
	bT = to - 32
	m.G0 = bT
	xB = int32(*(*int8)(unsafe.Add(a, uint64(l0+651))))
	if h2 <= xB {
		ff = h2
		goto ai
	}
	xC = int32(*(*uint8)(unsafe.Add(a, uint64(l0+643))))
	if uint32(xC) < 2 {
		ff = h2
		goto ai
	}
	xD = 2
	if guarded && uint64(bT) >= m.MaxMem || !guarded && uint64(bT)|(m.MemSize.Load()-uint64(bT+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bT)+31)) = uint8(xD)
	m.StepsLeft = b - 1
	bU = Fn15397(m, l0, 4100, 1, bT+31, 0, 200, 0)
	a = m.M
	b = m.StepsLeft
	if bU != -61 {
		goto d9
	}
ea:
	ff = 0
ai:
	m.G0 = bT + 32
	if ff != 0 {
		h = ff
		goto a
	}
	xG = int32(*(*uint8)(unsafe.Add(a, uint64(l0+648))))
	if xG&64 == 0 {
		goto eb
	}
	gU = 0
	tr = m.G0
	d = tr - 32
	m.G0 = d
	xH = int32(*(*uint8)(unsafe.Add(a, uint64(l0+648))))
	if xH&64 == gU {
		fi = gU
		goto aj
	}
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+24)) = 0
	fg = int32(*(*int8)(unsafe.Add(a, uint64(l0+668))))
	oJ = fg<<4&48 | fg<<1&64
	if fg&35 != 0 {
		goto ec
	}
ed:
	oK = fg & 64
	if oK == 0 {
		goto ee
	}
ef:
	ts = *(*int64)(unsafe.Add(a, uint64(l0+1160)))
	if ts&67108864 == 0 {
		goto eg
	}
	h4 = gU
eh:
	if oK == 0 {
		gV = h4
		goto bG
	}
	kz = l0 + 3864
	xJ = int32(*(*uint8)(unsafe.Add(a, uint64(kz))))
	xK = int32(*(*uint8)(unsafe.Add(a, uint64(l0+983))))
	xL = xJ | int32(uint32(xK)>>1)&2 | 4
	*(*uint8)(unsafe.Add(a, uint64(kz))) = uint8(xL)
	gV = h4
bG:
	fh = int32(*(*uint8)(unsafe.Add(a, uint64(l0+671))))
	if fh&3 != 0 {
		goto ei
	}
ej:
	if fg < 0 {
		goto ek
	}
	h5 = gV
el:
	oN = int32(*(*uint8)(unsafe.Add(a, uint64(l0+669))))
	if oN&64 != 0 {
		goto em
	}
	h6 = 0
en:
	h7 = int32(*(*uint8)(unsafe.Add(a, uint64(l0+970))))
	oP = 2
	oQ = int32(uint32(h7)>>(uint(oP)%32))&oP | int32(uint32(h7)>>4)&1 | oJ
	if h7&24 != 0 {
		goto eo
	}
ep:
	h8 = int32(*(*uint8)(unsafe.Add(a, uint64(l0+971))))
	oR = h8&4 | int32(uint32(h8)>>2)&8 | oQ
	if h8&36 != 0 {
		goto eq
	}
er:
	oS = int32(*(*uint8)(unsafe.Add(a, uint64(l0+978))))
	if oS&2 != 0 {
		goto es
	}
et:
	if oS&4 != 0 {
		goto eu
	}
	h9 = h5
ev:
	xP = int32(*(*uint8)(unsafe.Add(a, uint64(l0+979))))
	if xP&96 != 0 {
		goto ew
	}
	gW = h9
ex:
	xQ = int32(*(*uint8)(unsafe.Add(a, uint64(l0+981))))
	oV = 96
	if xQ&oV != oV {
		ia = gW
		goto bH
	}
	tt = *(*int64)(unsafe.Add(a, uint64(l0+1160)))
	if tt&4194304 != 0 {
		ia = gW
		goto bH
	}
	oW = gW | 16
	*(*uint8)(unsafe.Add(a, uint64(d)+25)) = uint8(oW)
	ia = oW
bH:
	if oN&16 != 0 {
		goto ey
	}
	oY = h6
ez:
	if fh&2 != 0 {
		goto eA
	}
eB:
	if fh&48 != 0 {
		goto eC
	}
	o2 = 60
eD:
	if fh&64 != 0 {
		goto eE
	}
eF:
	xU = int32(*(*int8)(unsafe.Add(a, uint64(l0+675))))
	if xU < 0 {
		goto eG
	}
	o3 = 248
eH:
	o4 = 64
	xW = int32(*(*uint8)(unsafe.Add(a, uint64(l0+673))))
	if xW&o4 != 0 {
		goto eI
	}
	o5 = o4
eJ:
	xY = int32(*(*uint8)(unsafe.Add(a, uint64(l0+677))))
	if xY&1 != 0 {
		goto eK
	}
eL:
	o6 = 0
	m.StepsLeft = b - 1
	bV = Fn15397(m, l0, 8193, 8, d+24, o6, 200, 0)
	a = m.M
	b = m.StepsLeft
	if bV == -61 {
		fi = o6
		goto aj
	}
	if 18446744073709547521 <= uint64(bV) {
		goto eM
	}
	if guarded && uint64(bV+200) >= m.MaxMem || !guarded && uint64(bV+200)|(m.MemSize.Load()-uint64(bV+200+8)) >= 1<<48 {
		panic(oob{})
	}
	f3 = *(*int64)(unsafe.Add(a, uint64(bV+200)))
	if guarded && uint64(f3) >= m.MaxMem || !guarded && uint64(f3)|(m.MemSize.Load()-uint64(f3+1)) >= 1<<48 {
		panic(oob{})
	}
	xZ = int32(*(*uint8)(unsafe.Add(a, uint64(f3))))
	if bV == 0 {
		goto ak
	}
	eh = bV + 212
	if !guarded && uint64(eh)|(m.MemSize.Load()-uint64(eh+4)) >= 1<<48 {
		panic(oob{})
	}
	x0 = *(*int32)(unsafe.Add(a, uint64(eh)))
	if x0 == 1 {
		goto bI
	}
	o7 = 1
	o8 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(eh))), base.Ui32(o7)))
	if o8 == o7 {
		goto bI
	}
	if 0 < o8 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn8312(m, eh, 3)
	a = m.M
	b = m.StepsLeft
eN:
	fi = xZ
aj:
	m.G0 = d + 32
	if fi != 0 {
		h = fi
		goto a
	}
	gX = 0
	tw = m.G0
	aS = tw - 32
	m.G0 = aS
	x1 = int32(*(*uint8)(unsafe.Add(a, uint64(l0+969))))
	if x1&64 == gX {
		dd = gX
		goto z
	}
	x2 = int32(*(*uint8)(unsafe.Add(a, uint64(l0+669))))
	if x2&16 != 0 {
		dd = gX
		goto z
	}
	o9 = 0
	kE = 0
	m.StepsLeft = b - 1
	bW = Fn15397(m, l0, 8199, o9, kE, o9, 200, kE)
	a = m.M
	b = m.StepsLeft
	if bW == -61 {
		dd = gX
		goto z
	}
	if 18446744073709547521 <= uint64(bW) {
		goto eO
	}
	if guarded && uint64(bW+200) >= m.MaxMem || !guarded && uint64(bW+200)|(m.MemSize.Load()-uint64(bW+200+8)) >= 1<<48 {
		panic(oob{})
	}
	f4 = *(*int64)(unsafe.Add(a, uint64(bW+200)))
	if guarded && uint64(f4) >= m.MaxMem || !guarded && uint64(f4)|(m.MemSize.Load()-uint64(f4+1)) >= 1<<48 {
		panic(oob{})
	}
	x3 = int32(*(*uint8)(unsafe.Add(a, uint64(f4))))
	if bW == 0 {
		goto al
	}
	ej = bW + 212
	if !guarded && uint64(ej)|(m.MemSize.Load()-uint64(ej+4)) >= 1<<48 {
		panic(oob{})
	}
	x4 = *(*int32)(unsafe.Add(a, uint64(ej)))
	if x4 == 1 {
		goto bJ
	}
	pa = 1
	pb = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(ej))), base.Ui32(pa)))
	if pb == pa {
		goto bJ
	}
	if 0 < pb {
		goto al
	}
	m.StepsLeft = b - 1
	Fn8312(m, ej, 3)
	a = m.M
	b = m.StepsLeft
eP:
	dd = x3
z:
	m.G0 = aS + 32
	if dd != 0 {
		h = dd
		goto a
	}
	gY = 0
	tz = m.G0
	aT = tz - 32
	m.G0 = aT
	x5 = int32(*(*int8)(unsafe.Add(a, uint64(l0+982))))
	if gY <= x5 {
		de = gY
		goto A
	}
	tA = *(*int64)(unsafe.Add(a, uint64(l0+1160)))
	if tA&524288 != 0 {
		de = gY
		goto A
	}
	pc = 0
	kH = 0
	m.StepsLeft = b - 1
	bX = Fn15397(m, l0, 8267, pc, kH, pc, 200, kH)
	a = m.M
	b = m.StepsLeft
	if bX == -61 {
		de = gY
		goto A
	}
	if 18446744073709547521 <= uint64(bX) {
		goto eQ
	}
	if guarded && uint64(bX+200) >= m.MaxMem || !guarded && uint64(bX+200)|(m.MemSize.Load()-uint64(bX+200+8)) >= 1<<48 {
		panic(oob{})
	}
	f5 = *(*int64)(unsafe.Add(a, uint64(bX+200)))
	if guarded && uint64(f5) >= m.MaxMem || !guarded && uint64(f5)|(m.MemSize.Load()-uint64(f5+1)) >= 1<<48 {
		panic(oob{})
	}
	x6 = int32(*(*uint8)(unsafe.Add(a, uint64(f5))))
	if bX == 0 {
		goto am
	}
	el = bX + 212
	if !guarded && uint64(el)|(m.MemSize.Load()-uint64(el+4)) >= 1<<48 {
		panic(oob{})
	}
	x7 = *(*int32)(unsafe.Add(a, uint64(el)))
	if x7 == 1 {
		goto bK
	}
	pd = 1
	pe = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(el))), base.Ui32(pd)))
	if pe == pd {
		goto bK
	}
	if 0 < pe {
		goto am
	}
	m.StepsLeft = b - 1
	Fn8312(m, el, 3)
	a = m.M
	b = m.StepsLeft
eR:
	de = x6
A:
	m.G0 = aT + 32
	if de != 0 {
		h = de
		goto a
	}
	ib = 0
	tD = m.G0
	aU = tD - 32
	m.G0 = aU
	x8 = int32(*(*uint8)(unsafe.Add(a, uint64(l0+970))))
	if x8&64 == ib {
		fj = ib
		goto an
	}
	pf = 0
	kK = 0
	m.StepsLeft = b - 1
	bY = Fn15397(m, l0, 8207, pf, kK, pf, 200, kK)
	a = m.M
	b = m.StepsLeft
	if bY == -61 {
		fj = ib
		goto an
	}
	if 18446744073709547521 <= uint64(bY) {
		goto eS
	}
	if guarded && uint64(bY+200) >= m.MaxMem || !guarded && uint64(bY+200)|(m.MemSize.Load()-uint64(bY+200+8)) >= 1<<48 {
		panic(oob{})
	}
	f6 = *(*int64)(unsafe.Add(a, uint64(bY+200)))
	if guarded && uint64(f6) >= m.MaxMem || !guarded && uint64(f6)|(m.MemSize.Load()-uint64(f6+1)) >= 1<<48 {
		panic(oob{})
	}
	x9 = int32(*(*uint8)(unsafe.Add(a, uint64(f6))))
	if bY == 0 {
		goto ao
	}
	en = bY + 212
	if !guarded && uint64(en)|(m.MemSize.Load()-uint64(en+4)) >= 1<<48 {
		panic(oob{})
	}
	ya = *(*int32)(unsafe.Add(a, uint64(en)))
	if ya == 1 {
		goto bL
	}
	pg = 1
	ph = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(en))), base.Ui32(pg)))
	if ph == pg {
		goto bL
	}
	if 0 < ph {
		goto ao
	}
	m.StepsLeft = b - 1
	Fn8312(m, en, 3)
	a = m.M
	b = m.StepsLeft
eT:
	fj = x9
an:
	m.G0 = aU + 32
	if fj != 0 {
		h = fj
		goto a
	}
	ic = 0
	tG = m.G0
	aV = tG - 32
	m.G0 = aV
	yb = int32(*(*int8)(unsafe.Add(a, uint64(l0+970))))
	if ic <= yb {
		fk = ic
		goto ap
	}
	pi = 0
	kN = 0
	m.StepsLeft = b - 1
	bZ = Fn15397(m, l0, 8208, pi, kN, pi, 200, kN)
	a = m.M
	b = m.StepsLeft
	if bZ == -61 {
		fk = ic
		goto ap
	}
	if 18446744073709547521 <= uint64(bZ) {
		goto eU
	}
	if guarded && uint64(bZ+200) >= m.MaxMem || !guarded && uint64(bZ+200)|(m.MemSize.Load()-uint64(bZ+200+8)) >= 1<<48 {
		panic(oob{})
	}
	f7 = *(*int64)(unsafe.Add(a, uint64(bZ+200)))
	if guarded && uint64(f7) >= m.MaxMem || !guarded && uint64(f7)|(m.MemSize.Load()-uint64(f7+1)) >= 1<<48 {
		panic(oob{})
	}
	yc = int32(*(*uint8)(unsafe.Add(a, uint64(f7))))
	if bZ == 0 {
		goto aq
	}
	ep = bZ + 212
	if !guarded && uint64(ep)|(m.MemSize.Load()-uint64(ep+4)) >= 1<<48 {
		panic(oob{})
	}
	yd = *(*int32)(unsafe.Add(a, uint64(ep)))
	if yd == 1 {
		goto bM
	}
	pj = 1
	pk = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(ep))), base.Ui32(pj)))
	if pk == pj {
		goto bM
	}
	if 0 < pk {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn8312(m, ep, 3)
	a = m.M
	b = m.StepsLeft
eV:
	fk = yc
ap:
	m.G0 = aV + 32
	if fk != 0 {
		h = fk
		goto a
	}
	id = 0
	tJ = m.G0
	aW = tJ - 32
	m.G0 = aW
	ye = int32(*(*uint8)(unsafe.Add(a, uint64(l0+978))))
	if ye&64 == id {
		fl = id
		goto ar
	}
	pl = 0
	kQ = 0
	m.StepsLeft = b - 1
	b0 = Fn15397(m, l0, 8234, pl, kQ, pl, 200, kQ)
	a = m.M
	b = m.StepsLeft
	if b0 == -61 {
		fl = id
		goto ar
	}
	if 18446744073709547521 <= uint64(b0) {
		goto eW
	}
	if guarded && uint64(b0+200) >= m.MaxMem || !guarded && uint64(b0+200)|(m.MemSize.Load()-uint64(b0+200+8)) >= 1<<48 {
		panic(oob{})
	}
	f8 = *(*int64)(unsafe.Add(a, uint64(b0+200)))
	if guarded && uint64(f8) >= m.MaxMem || !guarded && uint64(f8)|(m.MemSize.Load()-uint64(f8+1)) >= 1<<48 {
		panic(oob{})
	}
	yf = int32(*(*uint8)(unsafe.Add(a, uint64(f8))))
	if b0 == 0 {
		goto as
	}
	er = b0 + 212
	if !guarded && uint64(er)|(m.MemSize.Load()-uint64(er+4)) >= 1<<48 {
		panic(oob{})
	}
	yg = *(*int32)(unsafe.Add(a, uint64(er)))
	if yg == 1 {
		goto bN
	}
	pm = 1
	pn = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(er))), base.Ui32(pm)))
	if pn == pm {
		goto bN
	}
	if 0 < pn {
		goto as
	}
	m.StepsLeft = b - 1
	Fn8312(m, er, 3)
	a = m.M
	b = m.StepsLeft
eX:
	fl = yf
ar:
	m.G0 = aW + 32
	if fl != 0 {
		h = fl
		goto a
	}
	ie = 0
	tM = m.G0
	aX = tM - 32
	m.G0 = aX
	yh = int32(*(*uint8)(unsafe.Add(a, uint64(l0+978))))
	if yh&32 == ie {
		fm = ie
		goto at
	}
	po = 0
	kT = 0
	m.StepsLeft = b - 1
	b1 = Fn15397(m, l0, 8233, po, kT, po, 200, kT)
	a = m.M
	b = m.StepsLeft
	if b1 == -61 {
		fm = ie
		goto at
	}
	if 18446744073709547521 <= uint64(b1) {
		goto eY
	}
	if guarded && uint64(b1+200) >= m.MaxMem || !guarded && uint64(b1+200)|(m.MemSize.Load()-uint64(b1+200+8)) >= 1<<48 {
		panic(oob{})
	}
	f9 = *(*int64)(unsafe.Add(a, uint64(b1+200)))
	if guarded && uint64(f9) >= m.MaxMem || !guarded && uint64(f9)|(m.MemSize.Load()-uint64(f9+1)) >= 1<<48 {
		panic(oob{})
	}
	yi = int32(*(*uint8)(unsafe.Add(a, uint64(f9))))
	if b1 == 0 {
		goto au
	}
	et = b1 + 212
	if !guarded && uint64(et)|(m.MemSize.Load()-uint64(et+4)) >= 1<<48 {
		panic(oob{})
	}
	yj = *(*int32)(unsafe.Add(a, uint64(et)))
	if yj == 1 {
		goto bO
	}
	pp = 1
	pq = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(et))), base.Ui32(pp)))
	if pq == pp {
		goto bO
	}
	if 0 < pq {
		goto au
	}
	m.StepsLeft = b - 1
	Fn8312(m, et, 3)
	a = m.M
	b = m.StepsLeft
eZ:
	fm = yi
at:
	m.G0 = aX + 32
	if fm != 0 {
		h = fm
		goto a
	}
	gZ = 0
	tP = m.G0
	b2 = tP - 32
	m.G0 = b2
	yk = *(*int32)(unsafe.Add(a, uint64(l0+4780)))
	if guarded && uint64(b2) >= m.MaxMem || !guarded && uint64(b2)|(m.MemSize.Load()-uint64(b2+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(b2)+30)) = uint16(yk)
	yl = int32(*(*uint8)(unsafe.Add(a, uint64(l0+979))))
	if yl&4 == gZ {
		df = gZ
		goto B
	}
	tQ = *(*int64)(unsafe.Add(a, uint64(l0+1160)))
	if tQ&33554432 != 0 {
		df = gZ
		goto B
	}
	m.StepsLeft = b - 1
	b3 = Fn15397(m, l0, 8238, 2, b2+30, 0, 200, 0)
	a = m.M
	b = m.StepsLeft
	if b3 == -61 {
		df = gZ
		goto B
	}
	if 18446744073709547521 <= uint64(b3) {
		goto e0
	}
	if guarded && uint64(b3+200) >= m.MaxMem || !guarded && uint64(b3+200)|(m.MemSize.Load()-uint64(b3+200+8)) >= 1<<48 {
		panic(oob{})
	}
	ga = *(*int64)(unsafe.Add(a, uint64(b3+200)))
	if guarded && uint64(ga) >= m.MaxMem || !guarded && uint64(ga)|(m.MemSize.Load()-uint64(ga+1)) >= 1<<48 {
		panic(oob{})
	}
	ym = int32(*(*uint8)(unsafe.Add(a, uint64(ga))))
	if b3 == 0 {
		goto av
	}
	eu = b3 + 212
	if !guarded && uint64(eu)|(m.MemSize.Load()-uint64(eu+4)) >= 1<<48 {
		panic(oob{})
	}
	yn = *(*int32)(unsafe.Add(a, uint64(eu)))
	if yn == 1 {
		goto bP
	}
	pr = 1
	ps = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(eu))), base.Ui32(pr)))
	if ps == pr {
		goto bP
	}
	if 0 < ps {
		goto av
	}
	m.StepsLeft = b - 1
	Fn8312(m, eu, 3)
	a = m.M
	b = m.StepsLeft
e1:
	df = ym
B:
	m.G0 = b2 + 32
	if df != 0 {
		h = df
		goto a
	}
	ig = 0
	tT = m.G0
	aY = tT - 32
	m.G0 = aY
	yo = int32(*(*uint8)(unsafe.Add(a, uint64(l0+668))))
	if yo&32 == ig {
		fn = ig
		goto aw
	}
	pt = 0
	kZ = 0
	m.StepsLeft = b - 1
	b4 = Fn15397(m, l0, 8239, pt, kZ, pt, 200, kZ)
	a = m.M
	b = m.StepsLeft
	if b4 == -61 {
		fn = ig
		goto aw
	}
	if 18446744073709547521 <= uint64(b4) {
		goto e2
	}
	if guarded && uint64(b4+200) >= m.MaxMem || !guarded && uint64(b4+200)|(m.MemSize.Load()-uint64(b4+200+8)) >= 1<<48 {
		panic(oob{})
	}
	gb = *(*int64)(unsafe.Add(a, uint64(b4+200)))
	if guarded && uint64(gb) >= m.MaxMem || !guarded && uint64(gb)|(m.MemSize.Load()-uint64(gb+1)) >= 1<<48 {
		panic(oob{})
	}
	yp = int32(*(*uint8)(unsafe.Add(a, uint64(gb))))
	if b4 == 0 {
		goto ax
	}
	ew = b4 + 212
	if !guarded && uint64(ew)|(m.MemSize.Load()-uint64(ew+4)) >= 1<<48 {
		panic(oob{})
	}
	yq = *(*int32)(unsafe.Add(a, uint64(ew)))
	if yq == 1 {
		goto bQ
	}
	pu = 1
	pv = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(ew))), base.Ui32(pu)))
	if pv == pu {
		goto bQ
	}
	if 0 < pv {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn8312(m, ew, 3)
	a = m.M
	b = m.StepsLeft
e3:
	fn = yp
aw:
	m.G0 = aY + 32
	if fn != 0 {
		h = fn
		goto a
	}
	ih = 0
	tW = m.G0
	aZ = tW - 32
	m.G0 = aZ
	yr = int32(*(*uint8)(unsafe.Add(a, uint64(l0+668))))
	if yr&32 == ih {
		fo = ih
		goto ay
	}
	pw = 0
	k2 = 0
	m.StepsLeft = b - 1
	b5 = Fn15397(m, l0, 8227, pw, k2, pw, 200, k2)
	a = m.M
	b = m.StepsLeft
	if b5 == -61 {
		fo = ih
		goto ay
	}
	if 18446744073709547521 <= uint64(b5) {
		goto e4
	}
	if guarded && uint64(b5+200) >= m.MaxMem || !guarded && uint64(b5+200)|(m.MemSize.Load()-uint64(b5+200+8)) >= 1<<48 {
		panic(oob{})
	}
	gc = *(*int64)(unsafe.Add(a, uint64(b5+200)))
	if guarded && uint64(gc) >= m.MaxMem || !guarded && uint64(gc)|(m.MemSize.Load()-uint64(gc+1)) >= 1<<48 {
		panic(oob{})
	}
	ys = int32(*(*uint8)(unsafe.Add(a, uint64(gc))))
	if b5 == 0 {
		goto az
	}
	ey = b5 + 212
	if !guarded && uint64(ey)|(m.MemSize.Load()-uint64(ey+4)) >= 1<<48 {
		panic(oob{})
	}
	yt = *(*int32)(unsafe.Add(a, uint64(ey)))
	if yt == 1 {
		goto bR
	}
	px = 1
	py = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(ey))), base.Ui32(px)))
	if py == px {
		goto bR
	}
	if 0 < py {
		goto az
	}
	m.StepsLeft = b - 1
	Fn8312(m, ey, 3)
	a = m.M
	b = m.StepsLeft
e5:
	fo = ys
ay:
	m.G0 = aZ + 32
	if fo != 0 {
		h = fo
		goto a
	}
	ii = 0
	tZ = m.G0
	a0 = tZ - 32
	m.G0 = a0
	yu = int32(*(*uint8)(unsafe.Add(a, uint64(l0+669))))
	if yu&16 == ii {
		fp = ii
		goto aA
	}
	pz = 0
	k5 = 0
	m.StepsLeft = b - 1
	b6 = Fn15397(m, l0, 8251, pz, k5, pz, 200, k5)
	a = m.M
	b = m.StepsLeft
	if b6 == -61 {
		fp = ii
		goto aA
	}
	if 18446744073709547521 <= uint64(b6) {
		goto e6
	}
	if guarded && uint64(b6+200) >= m.MaxMem || !guarded && uint64(b6+200)|(m.MemSize.Load()-uint64(b6+200+8)) >= 1<<48 {
		panic(oob{})
	}
	gd = *(*int64)(unsafe.Add(a, uint64(b6+200)))
	if guarded && uint64(gd) >= m.MaxMem || !guarded && uint64(gd)|(m.MemSize.Load()-uint64(gd+1)) >= 1<<48 {
		panic(oob{})
	}
	yv = int32(*(*uint8)(unsafe.Add(a, uint64(gd))))
	if b6 == 0 {
		goto aB
	}
	eA = b6 + 212
	if !guarded && uint64(eA)|(m.MemSize.Load()-uint64(eA+4)) >= 1<<48 {
		panic(oob{})
	}
	yw = *(*int32)(unsafe.Add(a, uint64(eA)))
	if yw == 1 {
		goto bS
	}
	pA = 1
	pB = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(eA))), base.Ui32(pA)))
	if pB == pA {
		goto bS
	}
	if 0 < pB {
		goto aB
	}
	m.StepsLeft = b - 1
	Fn8312(m, eA, 3)
	a = m.M
	b = m.StepsLeft
e7:
	fp = yv
aA:
	m.G0 = a0 + 32
	if fp != 0 {
		h = fp
		goto a
	}
	g0 = 0
	t2 = m.G0
	a1 = t2 - 32
	m.G0 = a1
	yx = int32(*(*uint8)(unsafe.Add(a, uint64(l0+648))))
	if yx&32 != 0 {
		dg = g0
		goto C
	}
	yy = 0
	if guarded && uint64(a1) >= m.MaxMem || !guarded && uint64(a1)|(m.MemSize.Load()-uint64(a1+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(a1)+30)) = uint16(yy)
	t3 = *(*int64)(unsafe.Add(a, uint64(l0+3856)))
	if t3&67108864 != 0 {
		goto e8
	}
	pD = g0
e9:
	yz = int32(*(*uint8)(unsafe.Add(a, uint64(l0+652))))
	pE = 1
	if pD == int32(uint32(yz)>>(uint(pE)%32))&pE {
		dg = g0
		goto C
	}
	m.StepsLeft = b - 1
	b7 = Fn15397(m, l0, 3181, 2, a1+30, 0, 200, 0)
	a = m.M
	b = m.StepsLeft
	if b7 == -61 {
		dg = g0
		goto C
	}
	if 18446744073709547521 <= uint64(b7) {
		goto fa
	}
	if guarded && uint64(b7+200) >= m.MaxMem || !guarded && uint64(b7+200)|(m.MemSize.Load()-uint64(b7+200+8)) >= 1<<48 {
		panic(oob{})
	}
	ge = *(*int64)(unsafe.Add(a, uint64(b7+200)))
	if guarded && uint64(ge) >= m.MaxMem || !guarded && uint64(ge)|(m.MemSize.Load()-uint64(ge+1)) >= 1<<48 {
		panic(oob{})
	}
	yA = int32(*(*uint8)(unsafe.Add(a, uint64(ge))))
	if b7 == 0 {
		goto aC
	}
	eB = b7 + 212
	if !guarded && uint64(eB)|(m.MemSize.Load()-uint64(eB+4)) >= 1<<48 {
		panic(oob{})
	}
	yB = *(*int32)(unsafe.Add(a, uint64(eB)))
	if yB == 1 {
		goto bT
	}
	pF = 1
	pG = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(eB))), base.Ui32(pF)))
	if pG == pF {
		goto bT
	}
	if 0 < pG {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn8312(m, eB, 3)
	a = m.M
	b = m.StepsLeft
fb:
	dg = yA
C:
	m.G0 = a1 + 32
	if dg != 0 {
		h = dg
		goto a
	}
	yC = int32(*(*uint8)(unsafe.Add(a, uint64(l0+671))))
	if yC&48 != 0 {
		goto fc
	}
fd:
	yI = int32(*(*uint8)(unsafe.Add(a, uint64(l0+673))))
	if yI&64 != 0 {
		goto fe
	}
ff:
	pK = 0
	yN = int32(*(*uint8)(unsafe.Add(a, uint64(l0+677))))
	if yN&1 == pK {
		fq = pK
		goto aD
	}
	pL = 73
	pM = 1
	g3 = 0
	a4 = m.G0
	q = a4 + -64
	m.G0 = q
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+60)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(q)+58)) = uint16(g3)
	yO = int32(*(*int8)(unsafe.Add(a, uint64(l0+675))))
	if g3 <= yO {
		goto bU
	}
	yP = int32(*(*uint8)(unsafe.Add(a, uint64(l0+991))))
	if yP&16 == 0 {
		goto bU
	}
	if !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+63)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(q)+62)) = uint8(pM)
	*(*uint16)(unsafe.Add(a, uint64(q)+60)) = uint16(pL)
	m.StepsLeft = b - 1
	cy = Fn15397(m, l0, 8343, 3, a4+-4, 0, 200, 0)
	a = m.M
	b = m.StepsLeft
	if cy == -61 {
		dh = g3
		goto o
	}
	if 18446744073709547521 <= uint64(cy) {
		goto fg
	}
	if guarded && uint64(cy+200) >= m.MaxMem || !guarded && uint64(cy+200)|(m.MemSize.Load()-uint64(cy+200+8)) >= 1<<48 {
		panic(oob{})
	}
	gj = *(*int64)(unsafe.Add(a, uint64(cy+200)))
	if guarded && uint64(gj) >= m.MaxMem || !guarded && uint64(gj)|(m.MemSize.Load()-uint64(gj+1)) >= 1<<48 {
		panic(oob{})
	}
	yQ = int32(*(*uint8)(unsafe.Add(a, uint64(gj))))
	m.StepsLeft = b - 1
	Fn11538(m, cy)
	a = m.M
	b = m.StepsLeft
	dh = yQ
o:
	m.G0 = q - -64
	fq = dh
aD:
	if fq != 0 {
		h = fq
		goto a
	}
	ik = 0
	ud = m.G0
	a5 = ud - 32
	m.G0 = a5
	yS = int32(*(*uint8)(unsafe.Add(a, uint64(l0+677))))
	if yS&1 == ik {
		fr = ik
		goto aE
	}
	pN = 0
	lh = 0
	m.StepsLeft = b - 1
	b8 = Fn15397(m, l0, 8355, pN, lh, pN, 200, lh)
	a = m.M
	b = m.StepsLeft
	if b8 == -61 {
		fr = ik
		goto aE
	}
	if 18446744073709547521 <= uint64(b8) {
		goto fh
	}
	if guarded && uint64(b8+200) >= m.MaxMem || !guarded && uint64(b8+200)|(m.MemSize.Load()-uint64(b8+200+8)) >= 1<<48 {
		panic(oob{})
	}
	gl = *(*int64)(unsafe.Add(a, uint64(b8+200)))
	if guarded && uint64(gl) >= m.MaxMem || !guarded && uint64(gl)|(m.MemSize.Load()-uint64(gl+1)) >= 1<<48 {
		panic(oob{})
	}
	yT = int32(*(*uint8)(unsafe.Add(a, uint64(gl))))
	if b8 == 0 {
		goto aF
	}
	eD = b8 + 212
	if !guarded && uint64(eD)|(m.MemSize.Load()-uint64(eD+4)) >= 1<<48 {
		panic(oob{})
	}
	yU = *(*int32)(unsafe.Add(a, uint64(eD)))
	if yU == 1 {
		goto bV
	}
	pO = 1
	pP = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(eD))), base.Ui32(pO)))
	if pP == pO {
		goto bV
	}
	if 0 < pP {
		goto aF
	}
	m.StepsLeft = b - 1
	Fn8312(m, eD, 3)
	a = m.M
	b = m.StepsLeft
fi:
	fr = yT
aE:
	m.G0 = a5 + 32
	if fr != 0 {
		h = fr
		goto a
	}
	pQ = 0
	ug = m.G0
	t = ug - 48
	m.G0 = t
	yV = int32(*(*uint8)(unsafe.Add(a, uint64(l0+677))))
	if yV&1 == pQ {
		g4 = pQ
		goto aG
	}
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(t)+44)) = 65537
	*(*int64)(unsafe.Add(a, uint64(t)+34)) = 281474976972801
	pR = 10
	fs = int32(*(*uint16)(unsafe.Add(a, uint64(l0+1070))))
	if uint32(fs) <= uint32(pR) {
		goto fj
	}
	pS = fs
fk:
	*(*uint16)(unsafe.Add(a, uint64(t)+30)) = uint16(pS)
	pT = 120
	if uint32(fs) <= uint32(pT) {
		goto fl
	}
	il = fs
fm:
	*(*uint16)(unsafe.Add(a, uint64(t)+32)) = uint16(il)
	pU = 199
	pV = base.I32_div_u_s(il, int32(10))
	if uint32(pV) <= uint32(pU) {
		goto fn
	}
	pW = pV
fo:
	if 31989 < uint32(fs) {
		goto fp
	}
	pX = pW + 1
fq:
	*(*uint16)(unsafe.Add(a, uint64(t)+42)) = uint16(pX)
	pY = 0
	m.StepsLeft = b - 1
	b9 = Fn15397(m, l0, 8354, 18, t+30, pY, 200, 0)
	a = m.M
	b = m.StepsLeft
	if b9 == -61 {
		g4 = pY
		goto aG
	}
	if 18446744073709547521 <= uint64(b9) {
		goto fr
	}
	if guarded && uint64(b9+200) >= m.MaxMem || !guarded && uint64(b9+200)|(m.MemSize.Load()-uint64(b9+200+8)) >= 1<<48 {
		panic(oob{})
	}
	gm = *(*int64)(unsafe.Add(a, uint64(b9+200)))
	if guarded && uint64(gm) >= m.MaxMem || !guarded && uint64(gm)|(m.MemSize.Load()-uint64(gm+1)) >= 1<<48 {
		panic(oob{})
	}
	yW = int32(*(*uint8)(unsafe.Add(a, uint64(gm))))
	if b9 == 0 {
		goto aH
	}
	eE = b9 + 212
	if !guarded && uint64(eE)|(m.MemSize.Load()-uint64(eE+4)) >= 1<<48 {
		panic(oob{})
	}
	yX = *(*int32)(unsafe.Add(a, uint64(eE)))
	if yX == 1 {
		goto bW
	}
	pZ = 1
	p0 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(eE))), base.Ui32(pZ)))
	if p0 == pZ {
		goto bW
	}
	if 0 < p0 {
		goto aH
	}
	m.StepsLeft = b - 1
	Fn8312(m, eE, 3)
	a = m.M
	b = m.StepsLeft
fs:
	g4 = yW
aG:
	m.G0 = t + 48
	h = g4
a:
	if h < 0 {
		aF = h
		goto d
	}
eb:
	g5 = 0
	uj = m.G0
	u = uj - 32
	m.G0 = u
	yY = int32(*(*int8)(unsafe.Add(a, uint64(l0+950))))
	if g5 <= yY {
		di = g5
		goto D
	}
	uk = *(*int64)(unsafe.Add(a, uint64(l0+1160)))
	if uk&32 != 0 {
		di = g5
		goto D
	}
	im = 0
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+30)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(u)+28)) = uint16(im)
	*(*int32)(unsafe.Add(a, uint64(u)+24)) = im
	yZ = 1
	if !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+31)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(u)+30)) = uint8(yZ)
	m.StepsLeft = b - 1
	ca = Fn15397(m, l0, 3090, 7, u+24, im, 200, 0)
	a = m.M
	b = m.StepsLeft
	if ca == -61 {
		di = g5
		goto D
	}
	if 18446744073709547521 <= uint64(ca) {
		goto ft
	}
	if guarded && uint64(ca+200) >= m.MaxMem || !guarded && uint64(ca+200)|(m.MemSize.Load()-uint64(ca+200+8)) >= 1<<48 {
		panic(oob{})
	}
	gn = *(*int64)(unsafe.Add(a, uint64(ca+200)))
	if guarded && uint64(gn) >= m.MaxMem || !guarded && uint64(gn)|(m.MemSize.Load()-uint64(gn+1)) >= 1<<48 {
		panic(oob{})
	}
	y0 = int32(*(*uint8)(unsafe.Add(a, uint64(gn))))
	if ca == 0 {
		goto aI
	}
	eF = ca + 212
	if !guarded && uint64(eF)|(m.MemSize.Load()-uint64(eF+4)) >= 1<<48 {
		panic(oob{})
	}
	y1 = *(*int32)(unsafe.Add(a, uint64(eF)))
	if y1 == 1 {
		goto bX
	}
	p1 = 1
	p2 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(eF))), base.Ui32(p1)))
	if p2 == p1 {
		goto bX
	}
	if 0 < p2 {
		goto aI
	}
	m.StepsLeft = b - 1
	Fn8312(m, eF, 3)
	a = m.M
	b = m.StepsLeft
fu:
	di = y0
D:
	m.G0 = u + 32
	if di != 0 {
		cr = di
		goto e
	}
	in = 0
	un = m.G0
	at = un - 32
	m.G0 = at
	if guarded && uint64(at) >= m.MaxMem || !guarded && uint64(at)|(m.MemSize.Load()-uint64(at+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(at)+24)) = 0
	y2 = int32(*(*uint8)(unsafe.Add(a, uint64(l0+966))))
	if y2&4 == in {
		dj = in
		goto E
	}
	p3 = int32(*(*uint8)(unsafe.Add(a, uint64(l0+660))))
	p4 = p3 & 1
	if p4 != 0 {
		goto fv
	}
	io = in
fw:
	if p3&2 != 0 {
		goto fx
	}
	p6 = io
	p7 = p4
fy:
	y4 = int32(*(*uint8)(unsafe.Add(a, uint64(l0+661))))
	if y4&2 == 0 {
		goto fz
	}
fA:
	y6 = p6 | 128
	*(*uint8)(unsafe.Add(a, uint64(at)+26)) = uint8(y6)
fB:
	p8 = 0
	m.StepsLeft = b - 1
	cb = Fn15397(m, l0, 3171, 8, at+24, p8, 200, 0)
	a = m.M
	b = m.StepsLeft
	if cb == -61 {
		dj = p8
		goto E
	}
	if 18446744073709547521 <= uint64(cb) {
		goto fC
	}
	if guarded && uint64(cb+200) >= m.MaxMem || !guarded && uint64(cb+200)|(m.MemSize.Load()-uint64(cb+200+8)) >= 1<<48 {
		panic(oob{})
	}
	gp = *(*int64)(unsafe.Add(a, uint64(cb+200)))
	if guarded && uint64(gp) >= m.MaxMem || !guarded && uint64(gp)|(m.MemSize.Load()-uint64(gp+1)) >= 1<<48 {
		panic(oob{})
	}
	y7 = int32(*(*uint8)(unsafe.Add(a, uint64(gp))))
	if cb == 0 {
		goto aJ
	}
	eG = cb + 212
	if !guarded && uint64(eG)|(m.MemSize.Load()-uint64(eG+4)) >= 1<<48 {
		panic(oob{})
	}
	y8 = *(*int32)(unsafe.Add(a, uint64(eG)))
	if y8 == 1 {
		goto bY
	}
	p9 = 1
	qa = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(eG))), base.Ui32(p9)))
	if qa == p9 {
		goto bY
	}
	if 0 < qa {
		goto aJ
	}
	m.StepsLeft = b - 1
	Fn8312(m, eG, 3)
	a = m.M
	b = m.StepsLeft
fD:
	dj = y7
E:
	m.G0 = at + 32
	if dj != 0 {
		cr = dj
		goto e
	}
	y9 = int32(*(*uint8)(unsafe.Add(a, uint64(l0+989))))
	if y9&4 != 0 {
		goto fE
	}
	zn = int32(*(*uint8)(unsafe.Add(a, uint64(l0+973))))
	if zn&32 == 0 {
		goto bZ
	}
	iq = 0
	hm = 0
	uC = m.G0
	g = uC - 32
	m.G0 = g
	m.StepsLeft = b - 1
	f = Fn15397(m, l0, 4107, iq, hm, iq, 200, hm)
	a = m.M
	b = m.StepsLeft
	if 18446744073709547521 <= uint64(f) {
		goto fF
	}
	qr = 0
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+31)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(g)+27)) = qr
	*(*int32)(unsafe.Add(a, uint64(g)+24)) = qr
	if guarded && uint64(f+112) >= m.MaxMem || !guarded && uint64(f+112)|(m.MemSize.Load()-uint64(f+112+4)) >= 1<<48 {
		panic(oob{})
	}
	zo = *(*int32)(unsafe.Add(a, uint64(f+112)))
	if uint32(zo) < 3 {
		goto f
	}
	if !guarded && uint64(f+200)|(m.MemSize.Load()-uint64(f+200+8)) >= 1<<48 {
		panic(oob{})
	}
	gs = *(*int64)(unsafe.Add(a, uint64(f+200)))
	if guarded && uint64(gs) >= m.MaxMem || !guarded && uint64(gs)|(m.MemSize.Load()-uint64(gs+1)) >= 1<<48 {
		panic(oob{})
	}
	zp = int32(*(*uint8)(unsafe.Add(a, uint64(gs))))
	if zp != 0 {
		goto f
	}
	ir = 1
	uF = m.G0
	ba = uF - 32
	m.G0 = ba
	lM = f + 112
	qs = *(*int32)(unsafe.Add(a, uint64(lM)))
	if uint32(qs) < uint32(ir) {
		goto fG
	}
	qt = qs - ir
	*(*int32)(unsafe.Add(a, uint64(lM))) = qt
	zq = *(*int32)(unsafe.Add(a, uint64(f+116)))
	if uint32(qt) < uint32(zq) {
		goto fH
	}
	lN = f + 200
	uG = *(*int64)(unsafe.Add(a, uint64(lN)))
	*(*int64)(unsafe.Add(a, uint64(lN))) = uG + base.I64_extend_i32_u(ir)
fI:
	m.G0 = ba + 32
	hn = 1
	uH = m.G0
	bb = uH - 32
	m.G0 = bb
	lO = f + 112
	qu = *(*int32)(unsafe.Add(a, uint64(lO)))
	if uint64(hn) <= uint64(base.I64_extend_i32_u(qu)) {
		goto fJ
	}
	cc = 0
fK:
	m.G0 = bb + 32
	if cc == 0 {
		goto f
	}
	if guarded && uint64(cc) >= m.MaxMem || !guarded && uint64(cc)|(m.MemSize.Load()-uint64(cc+1)) >= 1<<48 {
		panic(oob{})
	}
	qw = int32(*(*uint8)(unsafe.Add(a, uint64(cc))))
	zs = *(*int32)(unsafe.Add(a, uint64(f+112)))
	if uint32(zs) < uint32(qw) {
		goto f
	}
	qx = 0
	*(*int32)(unsafe.Add(a, uint64(g)+27)) = qx
	*(*int32)(unsafe.Add(a, uint64(g)+24)) = qx
	if qw != 0 {
		goto fL
	}
	g7 = iq
fM:
	uI = m.G0
	bc = uI - 32
	m.G0 = bc
	lS = f + 112
	qz = *(*int32)(unsafe.Add(a, uint64(lS)))
	if uint32(qz) < uint32(g7) {
		goto fN
	}
	qA = qz - g7
	*(*int32)(unsafe.Add(a, uint64(lS))) = qA
	zv = *(*int32)(unsafe.Add(a, uint64(f+116)))
	if uint32(qA) < uint32(zv) {
		goto fO
	}
	lT = f + 200
	uJ = *(*int64)(unsafe.Add(a, uint64(lT)))
	*(*int64)(unsafe.Add(a, uint64(lT))) = uJ + base.I64_extend_i32_u(g7)
fP:
	m.G0 = bc + 32
	ho = 1
	uK = m.G0
	bd = uK - 32
	m.G0 = bd
	lU = f + 112
	qB = *(*int32)(unsafe.Add(a, uint64(lU)))
	if uint64(ho) <= uint64(base.I64_extend_i32_u(qB)) {
		goto fQ
	}
	cH = 0
fR:
	m.G0 = bd + 32
	if cH == 0 {
		goto f
	}
	uL = int64(*(*uint32)(unsafe.Add(a, uint64(f+112))))
	if guarded && uint64(cH) >= m.MaxMem || !guarded && uint64(cH)|(m.MemSize.Load()-uint64(cH+1)) >= 1<<48 {
		panic(oob{})
	}
	qD = int32(*(*uint8)(unsafe.Add(a, uint64(cH))))
	if uint64(uL) < uint64(base.I64_extend_i32_u(qD)&255<<2) {
		goto f
	}
	if qD&255 == 0 {
		goto f
	}
	cq = cH + 3
	lX = 0
fS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zx = 255
	*(*uint8)(unsafe.Add(a, uint64(g)+24)) = uint8(zx)
	if guarded && uint64(cq-2) >= m.MaxMem || !guarded && uint64(cq-2)|(m.MemSize.Load()-uint64(cq-2+2)) >= 1<<48 {
		panic(oob{})
	}
	zy = int32(*(*uint16)(unsafe.Add(a, uint64(cq-2))))
	*(*uint16)(unsafe.Add(a, uint64(g)+25)) = uint16(zy)
	if guarded && uint64(cq) >= m.MaxMem || !guarded && uint64(cq)|(m.MemSize.Load()-uint64(cq+2)) >= 1<<48 {
		panic(oob{})
	}
	zz = int32(*(*uint16)(unsafe.Add(a, uint64(cq))))
	zA = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+30)) = uint8(zA)
	*(*uint16)(unsafe.Add(a, uint64(g)+27)) = uint16(zz)
	m.StepsLeft = b - 1
	Fn15389(m, l0, 3, g+24)
	a = m.M
	b = m.StepsLeft
	lY = lX + 1
	uM = int64(*(*uint8)(unsafe.Add(a, uint64(cH))))
	if uint64(lY) < uint64(uM) {
		cq = cq + 4
		lX = lY
		goto fS
	}
f:
	if f == 0 {
		goto aK
	}
	eJ = f + 212
	if !guarded && uint64(eJ)|(m.MemSize.Load()-uint64(eJ+4)) >= 1<<48 {
		panic(oob{})
	}
	zB = *(*int32)(unsafe.Add(a, uint64(eJ)))
	if zB == 1 {
		goto b0
	}
	qE = 1
	qF = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(eJ))), base.Ui32(qE)))
	if qF == qE {
		goto b0
	}
	if 0 < qF {
		goto aK
	}
	m.StepsLeft = b - 1
	Fn8312(m, eJ, 3)
	a = m.M
	b = m.StepsLeft
b1:
	m.G0 = g + 32
bZ:
	zC = int32(*(*uint8)(unsafe.Add(a, uint64(l0+985))))
	if zC&8 == 0 {
		goto b2
	}
	qG = 0
	lZ = 0
	m.StepsLeft = b - 1
	cd = Fn15397(m, l0, 4108, qG, lZ, qG, 200, lZ)
	a = m.M
	b = m.StepsLeft
	if cd == -61 {
		goto b2
	}
	if 18446744073709547521 <= uint64(cd) {
		goto fT
	}
	if guarded && uint64(cd+200) >= m.MaxMem || !guarded && uint64(cd+200)|(m.MemSize.Load()-uint64(cd+200+8)) >= 1<<48 {
		panic(oob{})
	}
	gu = *(*int64)(unsafe.Add(a, uint64(cd+200)))
	if guarded && uint64(gu) >= m.MaxMem || !guarded && uint64(gu)|(m.MemSize.Load()-uint64(gu+1)) >= 1<<48 {
		panic(oob{})
	}
	zD = int32(*(*uint8)(unsafe.Add(a, uint64(gu))))
	if cd == 0 {
		goto aL
	}
	eK = cd + 212
	if !guarded && uint64(eK)|(m.MemSize.Load()-uint64(eK+4)) >= 1<<48 {
		panic(oob{})
	}
	zE = *(*int32)(unsafe.Add(a, uint64(eK)))
	if zE == 1 {
		goto b3
	}
	qH = 1
	qI = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(eK))), base.Ui32(qH)))
	if qI == qH {
		goto b3
	}
	if 0 < qI {
		goto aL
	}
	m.StepsLeft = b - 1
	Fn8312(m, eK, 3)
	a = m.M
	b = m.StepsLeft
fU:
	is = zD
fV:
	if is != 0 {
		cr = is
		goto e
	}
b2:
	zF = int32(*(*uint8)(unsafe.Add(a, uint64(l0+974))))
	if zF&8 == 0 {
		goto aM
	}
	uP = *(*int64)(unsafe.Add(a, uint64(l0+1160)))
	if uP&8388608 != 0 {
		goto aM
	}
	qJ = 0
	l2 = 0
	m.StepsLeft = b - 1
	ce = Fn15397(m, l0, 5132, qJ, l2, qJ, 200, l2)
	a = m.M
	b = m.StepsLeft
	if ce == -61 {
		goto aM
	}
	if 18446744073709547521 <= uint64(ce) {
		goto fW
	}
	if guarded && uint64(ce+200) >= m.MaxMem || !guarded && uint64(ce+200)|(m.MemSize.Load()-uint64(ce+200+8)) >= 1<<48 {
		panic(oob{})
	}
	gv = *(*int64)(unsafe.Add(a, uint64(ce+200)))
	if guarded && uint64(gv) >= m.MaxMem || !guarded && uint64(gv)|(m.MemSize.Load()-uint64(gv+1)) >= 1<<48 {
		panic(oob{})
	}
	zG = int32(*(*uint8)(unsafe.Add(a, uint64(gv))))
	if ce == 0 {
		goto aN
	}
	eM = ce + 212
	if !guarded && uint64(eM)|(m.MemSize.Load()-uint64(eM+4)) >= 1<<48 {
		panic(oob{})
	}
	zH = *(*int32)(unsafe.Add(a, uint64(eM)))
	if zH == 1 {
		goto b4
	}
	qK = 1
	qL = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(eM))), base.Ui32(qK)))
	if qL == qK {
		goto b4
	}
	if 0 < qL {
		goto aN
	}
	m.StepsLeft = b - 1
	Fn8312(m, eM, 3)
	a = m.M
	b = m.StepsLeft
fX:
	it = zG
fY:
	if it != 0 {
		cr = it
		goto e
	}
aM:
	iu = 0
	uS = m.G0
	be = uS - 32
	m.G0 = be
	zI = int32(*(*uint8)(unsafe.Add(a, uint64(l0+660))))
	if zI&4 == iu {
		ft = iu
		goto aO
	}
	qM = 0
	l5 = 0
	m.StepsLeft = b - 1
	cf = Fn15397(m, l0, 3191, qM, l5, qM, 200, l5)
	a = m.M
	b = m.StepsLeft
	if cf == -61 {
		ft = iu
		goto aO
	}
	if 18446744073709547521 <= uint64(cf) {
		goto fZ
	}
	if guarded && uint64(cf+200) >= m.MaxMem || !guarded && uint64(cf+200)|(m.MemSize.Load()-uint64(cf+200+8)) >= 1<<48 {
		panic(oob{})
	}
	gw = *(*int64)(unsafe.Add(a, uint64(cf+200)))
	if guarded && uint64(gw) >= m.MaxMem || !guarded && uint64(gw)|(m.MemSize.Load()-uint64(gw+1)) >= 1<<48 {
		panic(oob{})
	}
	zJ = int32(*(*uint8)(unsafe.Add(a, uint64(gw))))
	if cf == 0 {
		goto aP
	}
	eO = cf + 212
	if !guarded && uint64(eO)|(m.MemSize.Load()-uint64(eO+4)) >= 1<<48 {
		panic(oob{})
	}
	zK = *(*int32)(unsafe.Add(a, uint64(eO)))
	if zK == 1 {
		goto b5
	}
	qN = 1
	qO = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(eO))), base.Ui32(qN)))
	if qO == qN {
		goto b5
	}
	if 0 < qO {
		goto aP
	}
	m.StepsLeft = b - 1
	Fn8312(m, eO, 3)
	a = m.M
	b = m.StepsLeft
f0:
	ft = zJ
aO:
	m.G0 = be + 32
	if ft != 0 {
		cr = ft
		goto e
	}
	g8 = 0
	uV = m.G0
	cg = uV - 32
	m.G0 = cg
	zL = 1
	if guarded && uint64(cg) >= m.MaxMem || !guarded && uint64(cg)|(m.MemSize.Load()-uint64(cg+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cg)+31)) = uint8(zL)
	uW = *(*int64)(unsafe.Add(a, uint64(l0+3856)))
	if uW&524288 == 0 {
		cW = g8
		goto p
	}
	zM = int32(*(*uint8)(unsafe.Add(a, uint64(l0+661))))
	if zM&1 == 0 {
		cW = g8
		goto p
	}
	uX = *(*int64)(unsafe.Add(a, uint64(l0+3856)))
	if uX&1048576 == 0 {
		cW = g8
		goto p
	}
	m.StepsLeft = b - 1
	ch = Fn15397(m, l0, 3194, 1, cg+31, 0, 200, 0)
	a = m.M
	b = m.StepsLeft
	if ch == -61 {
		cW = g8
		goto p
	}
	if 18446744073709547521 <= uint64(ch) {
		goto f1
	}
	if guarded && uint64(ch+200) >= m.MaxMem || !guarded && uint64(ch+200)|(m.MemSize.Load()-uint64(ch+200+8)) >= 1<<48 {
		panic(oob{})
	}
	gx = *(*int64)(unsafe.Add(a, uint64(ch+200)))
	if guarded && uint64(gx) >= m.MaxMem || !guarded && uint64(gx)|(m.MemSize.Load()-uint64(gx+1)) >= 1<<48 {
		panic(oob{})
	}
	zN = int32(*(*uint8)(unsafe.Add(a, uint64(gx))))
	if ch == 0 {
		goto aQ
	}
	eP = ch + 212
	if !guarded && uint64(eP)|(m.MemSize.Load()-uint64(eP+4)) >= 1<<48 {
		panic(oob{})
	}
	zO = *(*int32)(unsafe.Add(a, uint64(eP)))
	if zO == 1 {
		goto b6
	}
	qP = 1
	qQ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(eP))), base.Ui32(qP)))
	if qQ == qP {
		goto b6
	}
	if 0 < qQ {
		goto aQ
	}
	m.StepsLeft = b - 1
	Fn8312(m, eP, 3)
	a = m.M
	b = m.StepsLeft
f2:
	cW = zN
p:
	m.G0 = cg + 32
	if cW != 0 {
		cr = cW
		goto e
	}
	dk = 0
	u0 = m.G0
	ci = u0 - 32
	m.G0 = ci
	u1 = *(*int64)(unsafe.Add(a, uint64(l0+3856)))
	zP = int32(*(*uint8)(unsafe.Add(a, uint64(l0+962))))
	if zP&8 == dk {
		cK = dk
		goto h
	}
	zQ = int32(*(*uint8)(unsafe.Add(a, uint64(l0+650))))
	if zQ&32 == 0 {
		cK = dk
		goto h
	}
	u2 = *(*int64)(unsafe.Add(a, uint64(l0+1160)))
	if u2&131072 != 0 {
		cK = dk
		goto h
	}
	qR = base.I32_wrap_i64(int64(uint64(u1)>>37)) & 1
	zR = int32(*(*uint8)(unsafe.Add(a, uint64(l0+1028))))
	if qR == zR {
		cK = dk
		goto h
	}
	if guarded && uint64(ci) >= m.MaxMem || !guarded && uint64(ci)|(m.MemSize.Load()-uint64(ci+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ci)+31)) = uint8(qR)
	m.StepsLeft = b - 1
	cj = Fn15397(m, l0, 3163, 1, ci+31, 0, 200, 0)
	a = m.M
	b = m.StepsLeft
	if cj == -61 {
		cK = dk
		goto h
	}
	if 18446744073709547521 <= uint64(cj) {
		goto f3
	}
	if guarded && uint64(cj+200) >= m.MaxMem || !guarded && uint64(cj+200)|(m.MemSize.Load()-uint64(cj+200+8)) >= 1<<48 {
		panic(oob{})
	}
	gy = *(*int64)(unsafe.Add(a, uint64(cj+200)))
	if guarded && uint64(gy) >= m.MaxMem || !guarded && uint64(gy)|(m.MemSize.Load()-uint64(gy+1)) >= 1<<48 {
		panic(oob{})
	}
	zS = int32(*(*uint8)(unsafe.Add(a, uint64(gy))))
	if cj == 0 {
		goto aR
	}
	eQ = cj + 212
	if !guarded && uint64(eQ)|(m.MemSize.Load()-uint64(eQ+4)) >= 1<<48 {
		panic(oob{})
	}
	zT = *(*int32)(unsafe.Add(a, uint64(eQ)))
	if zT == 1 {
		goto b7
	}
	qS = 1
	qT = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(eQ))), base.Ui32(qS)))
	if qT == qS {
		goto b7
	}
	if 0 < qT {
		goto aR
	}
	m.StepsLeft = b - 1
	Fn8312(m, eQ, 3)
	a = m.M
	b = m.StepsLeft
f4:
	cK = zS
h:
	m.G0 = ci + 32
	if cK != 0 {
		cr = cK
		goto e
	}
	zU = int32(*(*uint8)(unsafe.Add(a, uint64(l0+648))))
	if zU&64 == 0 {
		goto f5
	}
	iv = 0
	u5 = m.G0
	ck = u5 - 32
	m.G0 = ck
	zV = int32(*(*uint8)(unsafe.Add(a, uint64(l0+668))))
	if zV&32 == iv {
		fu = iv
		goto aS
	}
	zW = *(*int32)(unsafe.Add(a, uint64(l0+1076)))
	if guarded && uint64(ck) >= m.MaxMem || !guarded && uint64(ck)|(m.MemSize.Load()-uint64(ck+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(ck)+28)) = zW
	m.StepsLeft = b - 1
	cl = Fn15397(m, l0, 8228, 4, ck+28, 0, 200, 0)
	a = m.M
	b = m.StepsLeft
	if cl == -61 {
		fu = iv
		goto aS
	}
	if 18446744073709547521 <= uint64(cl) {
		goto f6
	}
	if guarded && uint64(cl+200) >= m.MaxMem || !guarded && uint64(cl+200)|(m.MemSize.Load()-uint64(cl+200+8)) >= 1<<48 {
		panic(oob{})
	}
	gz = *(*int64)(unsafe.Add(a, uint64(cl+200)))
	if guarded && uint64(gz) >= m.MaxMem || !guarded && uint64(gz)|(m.MemSize.Load()-uint64(gz+1)) >= 1<<48 {
		panic(oob{})
	}
	zX = int32(*(*uint8)(unsafe.Add(a, uint64(gz))))
	if cl == 0 {
		goto aT
	}
	eR = cl + 212
	if !guarded && uint64(eR)|(m.MemSize.Load()-uint64(eR+4)) >= 1<<48 {
		panic(oob{})
	}
	zY = *(*int32)(unsafe.Add(a, uint64(eR)))
	if zY == 1 {
		goto b8
	}
	qU = 1
	qV = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(eR))), base.Ui32(qU)))
	if qV == qU {
		goto b8
	}
	if 0 < qV {
		goto aT
	}
	m.StepsLeft = b - 1
	Fn8312(m, eR, 3)
	a = m.M
	b = m.StepsLeft
f7:
	fu = zX
aS:
	m.G0 = ck + 32
	if fu != 0 {
		cr = fu
		goto e
	}
	qW = 0
	u8 = m.G0
	r = u8 - 32
	m.G0 = r
	zZ = int32(*(*uint8)(unsafe.Add(a, uint64(l0+979))))
	if zZ&32 == qW {
		goto f8
	}
	z1 = 256
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+31)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(r)+29)) = uint16(z1)
	qX = int32(*(*uint8)(unsafe.Add(a, uint64(l0+669))))
	qY = 1
	if !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(r)+31)) = uint8(qY)
	if qX&qY != 0 {
		goto f9
	}
	iw = 5
ga:
	if qX&8 == 0 {
		goto b9
	}
	u9 = *(*int64)(unsafe.Add(a, uint64(l0+1160)))
	if u9&536870912 != 0 {
		goto b9
	}
	*(*uint8)(unsafe.Add(a, uint64(r)+31)) = uint8(iw)
	*(*uint8)(unsafe.Add(a, uint64(r)+30)) = uint8(iw)
b9:
	qZ = 0
	m.StepsLeft = b - 1
	cm = Fn15397(m, l0, 8241, 3, r+29, qZ, 200, 0)
	a = m.M
	b = m.StepsLeft
	if cm == -61 {
		g9 = qZ
		goto aU
	}
	if 18446744073709547521 <= uint64(cm) {
		goto gb
	}
	if guarded && uint64(cm+200) >= m.MaxMem || !guarded && uint64(cm+200)|(m.MemSize.Load()-uint64(cm+200+8)) >= 1<<48 {
		panic(oob{})
	}
	gA = *(*int64)(unsafe.Add(a, uint64(cm+200)))
	if guarded && uint64(gA) >= m.MaxMem || !guarded && uint64(gA)|(m.MemSize.Load()-uint64(gA+1)) >= 1<<48 {
		panic(oob{})
	}
	z3 = int32(*(*uint8)(unsafe.Add(a, uint64(gA))))
	if cm == 0 {
		goto aV
	}
	eS = cm + 212
	if !guarded && uint64(eS)|(m.MemSize.Load()-uint64(eS+4)) >= 1<<48 {
		panic(oob{})
	}
	z4 = *(*int32)(unsafe.Add(a, uint64(eS)))
	if z4 == 1 {
		goto ca
	}
	q0 = 1
	q1 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(eS))), base.Ui32(q0)))
	if q1 == q0 {
		goto ca
	}
	if 0 < q1 {
		goto aV
	}
	m.StepsLeft = b - 1
	Fn8312(m, eS, 3)
	a = m.M
	b = m.StepsLeft
gc:
	g9 = z3
aU:
	m.G0 = r + 32
	cr = g9
e:
	if cr < 0 {
		aF = cr
		goto d
	}
f5:
	hq = l0 + 3856
	vc = *(*int64)(unsafe.Add(a, uint64(hq)))
	if base.I32_wrap_i64(vc)&1 == 0 {
		goto gd
	}
ge:
	ve = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(hq))), base.Ui64(int64(4))))
gf:
	if !guarded && uint64(l0+5168)|(m.MemSize.Load()-uint64(l0+5168+8)) >= 1<<48 {
		panic(oob{})
	}
	mk = *(*int64)(unsafe.Add(a, uint64(l0+5168)))
	if mk == 0 {
		aF = 0
		goto d
	}
	m.StepsLeft = b - 1
	z5 = m.T0[mk].(func(*base.Module, int64) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	aF = z5
d:
	vf = *(*int64)(unsafe.Add(a, uint64(l0+1160)))
	if vf&4096 == 0 {
		dl = aF
		goto F
	}
	ml = l0 + 3856
	vg = *(*int64)(unsafe.Add(a, uint64(ml)))
	if vg&8192 != 0 {
		dl = aF
		goto F
	}
	vh = *(*int64)(unsafe.Add(a, uint64(ml)))
	if vh&4398046511104 == 0 {
		dl = aF
		goto F
	}
	if !guarded && uint64(l0+5176)|(m.MemSize.Load()-uint64(l0+5176+8)) >= 1<<48 {
		panic(oob{})
	}
	mm = *(*int64)(unsafe.Add(a, uint64(l0+5176)))
	if mm == 0 {
		dl = aF
		goto F
	}
	m.StepsLeft = b - 1
	z6 = m.T0[mm].(func(*base.Module, int64, int32) int32)(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	dl = z6
F:
	mn = l0 + 3856
	mo = l0 + 96
	vi = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(mo))), base.Ui64(int64(-3))))
	if dl == 0 {
		goto gg
	}
	m.StepsLeft = b - 1
	Ab = Fn589(m, l0+2008, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Ac = Fn589(m, l0+1944, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Ad = Fn589(m, l0+1976, 0)
	a = m.M
	b = m.StepsLeft
	cP = l0 + 2176
	vx = m.G0
	j = vx - 32
	m.G0 = j
	vy = *(*int64)(unsafe.Add(a, uint64(cP)))
	if vy == cP {
		goto G
	}
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(j)+24)) = 0
	*(*int32)(unsafe.Add(a, uint64(j)+24)) = 0
	mA = j + 8
	*(*int64)(unsafe.Add(a, uint64(j)+16)) = mA
	*(*int64)(unsafe.Add(a, uint64(j)+8)) = mA
	mB = l0 + 2196
	m.StepsLeft = b - 1
	vz = Fn1365(m, mB)
	a = m.M
	b = m.StepsLeft
	cZ = *(*int64)(unsafe.Add(a, uint64(cP)))
	if cP != cZ {
		goto gh
	}
gi:
	m.StepsLeft = b - 1
	Fn1368(m, mB, vz)
	a = m.M
	b = m.StepsLeft
	hu = *(*int64)(unsafe.Add(a, uint64(j)+8))
	if hu == j+8 {
		goto G
	}
	if hu == 0 {
		goto G
	}
	cI = hu
gj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ag = *(*int32)(unsafe.Add(a, uint64(j)+24))
	*(*int32)(unsafe.Add(a, uint64(j)+24)) = Ag - 1
	c0 = 8
	eW = cI + c0
	if guarded && uint64(eW) >= m.MaxMem || !guarded && uint64(eW)|(m.MemSize.Load()-uint64(eW+8)) >= 1<<48 {
		panic(oob{})
	}
	eX = *(*int64)(unsafe.Add(a, uint64(eW)))
	mE = 0
	*(*int64)(unsafe.Add(a, uint64(eW))) = mE
	if guarded && uint64(cI) >= m.MaxMem || !guarded && uint64(cI)|(m.MemSize.Load()-uint64(cI+8)) >= 1<<48 {
		panic(oob{})
	}
	eY = *(*int64)(unsafe.Add(a, uint64(cI)))
	*(*int64)(unsafe.Add(a, uint64(cI))) = mE
	if guarded && uint64(eY+c0) >= m.MaxMem || !guarded && uint64(eY+c0)|(m.MemSize.Load()-uint64(eY+c0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(eY+c0))) = eX
	if guarded && uint64(eX) >= m.MaxMem || !guarded && uint64(eX)|(m.MemSize.Load()-uint64(eX+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(eX))) = eY
	m.StepsLeft = b - 1
	Fn11538(m, cI)
	a = m.M
	b = m.StepsLeft
	hv = *(*int64)(unsafe.Add(a, uint64(j)+8))
	if hv == j+c0 {
		goto G
	}
	if hv != 0 {
		cI = hv
		goto gj
	}
G:
	m.G0 = j + 32
	cQ = l0 + 2128
	vA = m.G0
	k = vA - 32
	m.G0 = k
	vB = *(*int64)(unsafe.Add(a, uint64(cQ)))
	if vB == cQ {
		goto H
	}
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(k)+24)) = 0
	*(*int32)(unsafe.Add(a, uint64(k)+24)) = 0
	mF = k + 8
	*(*int64)(unsafe.Add(a, uint64(k)+16)) = mF
	*(*int64)(unsafe.Add(a, uint64(k)+8)) = mF
	mG = l0 + 2148
	m.StepsLeft = b - 1
	vC = Fn1365(m, mG)
	a = m.M
	b = m.StepsLeft
	c1 = *(*int64)(unsafe.Add(a, uint64(cQ)))
	if cQ != c1 {
		goto gk
	}
gl:
	m.StepsLeft = b - 1
	Fn1368(m, mG, vC)
	a = m.M
	b = m.StepsLeft
	hw = *(*int64)(unsafe.Add(a, uint64(k)+8))
	if hw == k+8 {
		goto H
	}
	if hw == 0 {
		goto H
	}
	cJ = hw
gm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Aj = *(*int32)(unsafe.Add(a, uint64(k)+24))
	*(*int32)(unsafe.Add(a, uint64(k)+24)) = Aj - 1
	c2 = 8
	e1 = cJ + c2
	if guarded && uint64(e1) >= m.MaxMem || !guarded && uint64(e1)|(m.MemSize.Load()-uint64(e1+8)) >= 1<<48 {
		panic(oob{})
	}
	e2 = *(*int64)(unsafe.Add(a, uint64(e1)))
	mJ = 0
	*(*int64)(unsafe.Add(a, uint64(e1))) = mJ
	if guarded && uint64(cJ) >= m.MaxMem || !guarded && uint64(cJ)|(m.MemSize.Load()-uint64(cJ+8)) >= 1<<48 {
		panic(oob{})
	}
	e3 = *(*int64)(unsafe.Add(a, uint64(cJ)))
	*(*int64)(unsafe.Add(a, uint64(cJ))) = mJ
	if guarded && uint64(e3+c2) >= m.MaxMem || !guarded && uint64(e3+c2)|(m.MemSize.Load()-uint64(e3+c2+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e3+c2))) = e2
	if guarded && uint64(e2) >= m.MaxMem || !guarded && uint64(e2)|(m.MemSize.Load()-uint64(e2+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e2))) = e3
	m.StepsLeft = b - 1
	Fn11538(m, cJ)
	a = m.M
	b = m.StepsLeft
	hx = *(*int64)(unsafe.Add(a, uint64(k)+8))
	if hx == k+c2 {
		goto H
	}
	if hx != 0 {
		cJ = hx
		goto gm
	}
H:
	m.G0 = k + 32
	if !guarded && uint64(l0+5112)|(m.MemSize.Load()-uint64(l0+5112+8)) >= 1<<48 {
		panic(oob{})
	}
	mK = *(*int64)(unsafe.Add(a, uint64(l0+5112)))
	if mK != 0 {
		goto gn
	}
gp:
	hy = l0 + 2200
	vD = *(*int64)(unsafe.Add(a, uint64(hy)))
	if vD != 0 {
		goto gq
	}
gr:
	mM = l0 + 2272
	gD = *(*int64)(unsafe.Add(a, uint64(mM)))
	if gD != 0 {
		goto gs
	}
gt:
	hA = l0 + 96
	vG = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(hA))), base.Ui64(int64(-5))))
	m.StepsLeft = b - 1
	Fn15207(m, l0, 8)
	a = m.M
	b = m.StepsLeft
	vH = *(*int64)(unsafe.Add(a, uint64(l0+5104)))
	m.StepsLeft = b - 1
	Au = m.T0[vH].(func(*base.Module, int64) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	vI = *(*int64)(unsafe.Add(a, uint64(hA)))
	*(*int64)(unsafe.Add(a, uint64(hA))) = vI & 256
	bf = dl
	goto c
cG:
	bf = -132
	goto c
cL:
	bf = -114
	goto c
cM:
	bf = -5
	goto c
cN:
	m.StepsLeft = b - 1
	Fn1321(m, bg)
	a = m.M
	b = m.StepsLeft
	goto cO
cP:
	m.StepsLeft = b - 1
	Fn1324(m, bg)
	a = m.M
	b = m.StepsLeft
	goto cQ
cR:
	rq = *(*int64)(unsafe.Add(a, uint64(l0+1160)))
	if rq&8192 == 0 {
		e7 = mN
		goto u
	}
	goto cS
cT:
	hB = 0
	goto cU
cW:
	if l0 == 0 {
		goto gu
	}
	rs = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	iH = rs
gv:
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+392)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+384)) = iH
	if !guarded && uint64(cF+1000456)|(m.MemSize.Load()-uint64(cF+1000456+8)) >= 1<<48 {
		panic(oob{})
	}
	rt = *(*int64)(unsafe.Add(a, uint64(cF+1000456)))
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+400)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+392)) = rt
	ru = m.G0
	iI = 32
	v = ru - iI
	m.G0 = v
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(v)+16)) = 1000448
	*(*int64)(unsafe.Add(a, uint64(v)+8)) = c + 384
	*(*int64)(unsafe.Add(a, uint64(v))) = v + 16
	if !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(v)+24)) = v + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998658, v)
	a = m.M
	b = m.StepsLeft
	m.G0 = v + iI
	goto cX
gu:
	iH = 999547
	goto gv
cY:
	rw = *(*int64)(unsafe.Add(a, uint64(bh)))
	hC = base.I32_wrap_i64(int64(uint64(rw&256) >> 8))
	goto cZ
c0:
	e5 = hB
	e6 = hC
	goto t
c5:
	vV = int32(*(*uint8)(unsafe.Add(a, uint64(c+429))))
	*(*uint8)(unsafe.Add(a, uint64(ds))) = uint8(vV)
	vW = int32(*(*uint8)(unsafe.Add(a, uint64(c+428))))
	*(*uint8)(unsafe.Add(a, uint64(l0+120))) = uint8(vW)
	vX = int32(*(*uint8)(unsafe.Add(a, uint64(c+427))))
	*(*uint8)(unsafe.Add(a, uint64(l0+121))) = uint8(vX)
	vY = int32(*(*uint8)(unsafe.Add(a, uint64(c+426))))
	*(*uint8)(unsafe.Add(a, uint64(l0+122))) = uint8(vY)
	vZ = int32(*(*uint8)(unsafe.Add(a, uint64(c+425))))
	*(*uint8)(unsafe.Add(a, uint64(l0+123))) = uint8(vZ)
	v0 = int32(*(*uint8)(unsafe.Add(a, uint64(c+424))))
	*(*uint8)(unsafe.Add(a, uint64(l0+124))) = uint8(v0)
	goto j
c8:
	rA = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(l0+3856))), base.Ui64(int64(4096))))
	goto c9
df:
	if cM == 0 {
		goto aW
	}
	cX = cM + 212
	if guarded && uint64(cX) >= m.MaxMem || !guarded && uint64(cX)|(m.MemSize.Load()-uint64(cX+4)) >= 1<<48 {
		panic(oob{})
	}
	v9 = *(*int32)(unsafe.Add(a, uint64(cX)))
	if v9 == 1 {
		goto cb
	}
	nh = 1
	ni = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(cX))), base.Ui32(nh)))
	if ni == nh {
		goto cb
	}
	if 0 < ni {
		goto aW
	}
	m.StepsLeft = b - 1
	Fn8312(m, cX, 3)
	a = m.M
	b = m.StepsLeft
gw:
	goto bk
da:
	if l0 == 0 {
		goto gx
	}
	rF = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	iV = rF
gy:
	if guarded && uint64(c+368) >= m.MaxMem || !guarded && uint64(c+368)|(m.MemSize.Load()-uint64(c+368+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+368))) = bj
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+364)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+360)) = 3075
	*(*int64)(unsafe.Add(a, uint64(c)+352)) = iV
	rG = m.G0
	iW = 32
	w = rG - iW
	m.G0 = w
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(w)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(w)+8)) = c + 352
	*(*int64)(unsafe.Add(a, uint64(w))) = w + 16
	if !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(w)+24)) = w + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, w)
	a = m.M
	b = m.StepsLeft
	m.G0 = w + iW
	hD = base.I32_wrap_i64(bj)
	goto dc
gx:
	iV = 999547
	goto gy
L:
	goto db
bi:
	m.StepsLeft = b - 1
	Fn11545(m, bj)
	a = m.M
	b = m.StepsLeft
	goto L
dd:
	if 18446744073709547521 <= uint64(bk) {
		goto gz
	}
	if guarded && uint64(bk+200) >= m.MaxMem || !guarded && uint64(bk+200)|(m.MemSize.Load()-uint64(bk+200+8)) >= 1<<48 {
		panic(oob{})
	}
	fy = *(*int64)(unsafe.Add(a, uint64(bk+200)))
	if guarded && uint64(fy) >= m.MaxMem || !guarded && uint64(fy)|(m.MemSize.Load()-uint64(fy+1)) >= 1<<48 {
		panic(oob{})
	}
	v7 = int32(*(*uint8)(unsafe.Add(a, uint64(fy))))
	if bk == 0 {
		goto aX
	}
	dC = bk + 212
	if !guarded && uint64(dC)|(m.MemSize.Load()-uint64(dC+4)) >= 1<<48 {
		panic(oob{})
	}
	v8 = *(*int32)(unsafe.Add(a, uint64(dC)))
	if v8 == 1 {
		goto cc
	}
	ne = 1
	nf = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(dC))), base.Ui32(ne)))
	if nf == ne {
		goto cc
	}
	if 0 < nf {
		goto aX
	}
	m.StepsLeft = b - 1
	Fn8312(m, dC, 3)
	a = m.M
	b = m.StepsLeft
gA:
	hE = v7
gB:
	if hE != 0 {
		gF = hE
		goto bj
	}
	goto de
gz:
	if l0 == 0 {
		goto gC
	}
	rH = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	iY = rH
gD:
	if guarded && uint64(c+336) >= m.MaxMem || !guarded && uint64(c+336)|(m.MemSize.Load()-uint64(c+336+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+336))) = bk
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+332)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+328)) = 4097
	*(*int64)(unsafe.Add(a, uint64(c)+320)) = iY
	rI = m.G0
	iZ = 32
	x = rI - iZ
	m.G0 = x
	if guarded && uint64(x) >= m.MaxMem || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(x)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(x)+8)) = c + 320
	*(*int64)(unsafe.Add(a, uint64(x))) = x + 16
	if !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(x)+24)) = x + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, x)
	a = m.M
	b = m.StepsLeft
	m.G0 = x + iZ
	hE = base.I32_wrap_i64(bk)
	goto gB
gC:
	iY = 999547
	goto gD
aX:
	goto gA
cc:
	m.StepsLeft = b - 1
	Fn11545(m, bk)
	a = m.M
	b = m.StepsLeft
	goto aX
dg:
	i1 = 999547
	goto dh
aW:
	goto gw
cb:
	m.StepsLeft = b - 1
	Fn11545(m, cM)
	a = m.M
	b = m.StepsLeft
	goto aW
di:
	nj = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+430)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(c)+428)) = uint16(nj)
	*(*int32)(unsafe.Add(a, uint64(c)+424)) = nj
	nk = -99
	hh = l0 + 119
	if guarded {
		if uint64(hh) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(c+424) >= m.MaxMem {
			panic(oob{})
		}
	}
	dD = hh
	dE = c + 424
	i3 = 6
gE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(dD)|(m.MemSize.Load()-uint64(dD+1)) >= 1<<48 {
		panic(oob{})
	}
	wa = int32(*(*uint8)(unsafe.Add(a, uint64(dD))))
	if !guarded && uint64(dE)|(m.MemSize.Load()-uint64(dE+1)) >= 1<<48 {
		panic(oob{})
	}
	wb = int32(*(*uint8)(unsafe.Add(a, uint64(dE))))
	nl = wa - wb
	if nl != 0 {
		nm = nl
		goto gF
	}
	hi = 1
	i4 = i3 - hi
	if i4 != 0 {
		dD = dD + hi
		dE = dE + hi
		i3 = i4
		goto gE
	}
	nm = 0
gF:
	if nm == 0 {
		aF = nk
		goto d
	}
	if !guarded && uint64(l0+5184)|(m.MemSize.Load()-uint64(l0+5184+8)) >= 1<<48 {
		panic(oob{})
	}
	i5 = *(*int64)(unsafe.Add(a, uint64(l0+5184)))
	if i5 == 0 {
		aF = nk
		goto d
	}
	m.StepsLeft = b - 1
	wc = m.T0[i5].(func(*base.Module, int64, int64) int32)(m, l0, hh)
	a = m.M
	b = m.StepsLeft
	hF = wc
	goto dj
dr:
	if cN == 0 {
		goto aY
	}
	cY = cN + 212
	if guarded && uint64(cY) >= m.MaxMem || !guarded && uint64(cY)|(m.MemSize.Load()-uint64(cY+4)) >= 1<<48 {
		panic(oob{})
	}
	wj = *(*int32)(unsafe.Add(a, uint64(cY)))
	if wj == 1 {
		goto cd
	}
	ny = 1
	nz = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(cY))), base.Ui32(ny)))
	if nz == ny {
		goto cd
	}
	if 0 < nz {
		goto aY
	}
	m.StepsLeft = b - 1
	Fn8312(m, cY, 3)
	a = m.M
	b = m.StepsLeft
gG:
	goto bn
dk:
	if l0 == 0 {
		goto gH
	}
	rQ = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	i8 = rQ
gI:
	if guarded && uint64(c+272) >= m.MaxMem || !guarded && uint64(c+272)|(m.MemSize.Load()-uint64(c+272+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+272))) = bl
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+268)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+264)) = 3075
	*(*int64)(unsafe.Add(a, uint64(c)+256)) = i8
	rR = m.G0
	i9 = 32
	z = rR - i9
	m.G0 = z
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(z)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(z)+8)) = c + 256
	*(*int64)(unsafe.Add(a, uint64(z))) = z + 16
	if !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(z)+24)) = z + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, z)
	a = m.M
	b = m.StepsLeft
	m.G0 = z + i9
	hG = base.I32_wrap_i64(bl)
	goto dm
gH:
	i8 = 999547
	goto gI
M:
	goto dl
bm:
	m.StepsLeft = b - 1
	Fn11545(m, bl)
	a = m.M
	b = m.StepsLeft
	goto M
dn:
	if 18446744073709547521 <= uint64(bm) {
		goto gJ
	}
	if guarded && uint64(bm+200) >= m.MaxMem || !guarded && uint64(bm+200)|(m.MemSize.Load()-uint64(bm+200+8)) >= 1<<48 {
		panic(oob{})
	}
	fA = *(*int64)(unsafe.Add(a, uint64(bm+200)))
	if guarded && uint64(fA) >= m.MaxMem || !guarded && uint64(fA)|(m.MemSize.Load()-uint64(fA+1)) >= 1<<48 {
		panic(oob{})
	}
	wf = int32(*(*uint8)(unsafe.Add(a, uint64(fA))))
	if bm == 0 {
		goto aZ
	}
	dG = bm + 212
	if !guarded && uint64(dG)|(m.MemSize.Load()-uint64(dG+4)) >= 1<<48 {
		panic(oob{})
	}
	wg = *(*int32)(unsafe.Add(a, uint64(dG)))
	if wg == 1 {
		goto ce
	}
	ns = 1
	nt = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(dG))), base.Ui32(ns)))
	if nt == ns {
		goto ce
	}
	if 0 < nt {
		goto aZ
	}
	m.StepsLeft = b - 1
	Fn8312(m, dG, 3)
	a = m.M
	b = m.StepsLeft
gK:
	hH = wf
gL:
	if hH != 0 {
		e8 = hH
		goto N
	}
	goto do
gJ:
	if l0 == 0 {
		goto gM
	}
	rS = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	jb = rS
gN:
	if guarded && uint64(c+240) >= m.MaxMem || !guarded && uint64(c+240)|(m.MemSize.Load()-uint64(c+240+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+240))) = bm
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+236)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+232)) = 4099
	*(*int64)(unsafe.Add(a, uint64(c)+224)) = jb
	rT = m.G0
	jc = 32
	A = rT - jc
	m.G0 = A
	if guarded && uint64(A) >= m.MaxMem || !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(A)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(A)+8)) = c + 224
	*(*int64)(unsafe.Add(a, uint64(A))) = A + 16
	if !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(A)+24)) = A + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, A)
	a = m.M
	b = m.StepsLeft
	m.G0 = A + jc
	hH = base.I32_wrap_i64(bm)
	goto gL
gM:
	jb = 999547
	goto gN
aZ:
	goto gK
ce:
	m.StepsLeft = b - 1
	Fn11545(m, bm)
	a = m.M
	b = m.StepsLeft
	goto aZ
dp:
	if 18446744073709547521 <= uint64(bn) {
		goto gO
	}
	if guarded && uint64(bn+200) >= m.MaxMem || !guarded && uint64(bn+200)|(m.MemSize.Load()-uint64(bn+200+8)) >= 1<<48 {
		panic(oob{})
	}
	fB = *(*int64)(unsafe.Add(a, uint64(bn+200)))
	if guarded && uint64(fB) >= m.MaxMem || !guarded && uint64(fB)|(m.MemSize.Load()-uint64(fB+1)) >= 1<<48 {
		panic(oob{})
	}
	wh = int32(*(*uint8)(unsafe.Add(a, uint64(fB))))
	if bn == 0 {
		goto a0
	}
	dH = bn + 212
	if !guarded && uint64(dH)|(m.MemSize.Load()-uint64(dH+4)) >= 1<<48 {
		panic(oob{})
	}
	wi = *(*int32)(unsafe.Add(a, uint64(dH)))
	if wi == 1 {
		goto cf
	}
	nv = 1
	nw = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(dH))), base.Ui32(nv)))
	if nw == nv {
		goto cf
	}
	if 0 < nw {
		goto a0
	}
	m.StepsLeft = b - 1
	Fn8312(m, dH, 3)
	a = m.M
	b = m.StepsLeft
gP:
	hI = wh
gQ:
	if hI != 0 {
		e8 = hI
		goto N
	}
	goto dq
gO:
	if l0 == 0 {
		goto gR
	}
	rU = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	je = rU
gS:
	if guarded && uint64(c+208) >= m.MaxMem || !guarded && uint64(c+208)|(m.MemSize.Load()-uint64(c+208+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+208))) = bn
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+204)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+200)) = 4097
	*(*int64)(unsafe.Add(a, uint64(c)+192)) = je
	rV = m.G0
	jf = 32
	B = rV - jf
	m.G0 = B
	if guarded && uint64(B) >= m.MaxMem || !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(B)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(B)+8)) = c + 192
	*(*int64)(unsafe.Add(a, uint64(B))) = B + 16
	if !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(B)+24)) = B + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, B)
	a = m.M
	b = m.StepsLeft
	m.G0 = B + jf
	hI = base.I32_wrap_i64(bn)
	goto gQ
gR:
	je = 999547
	goto gS
a0:
	goto gP
cf:
	m.StepsLeft = b - 1
	Fn11545(m, bn)
	a = m.M
	b = m.StepsLeft
	goto a0
ds:
	jh = 999547
	goto dt
aY:
	goto gG
cd:
	m.StepsLeft = b - 1
	Fn11545(m, cN)
	a = m.M
	b = m.StepsLeft
	goto aY
b:
	if l < 0 {
		aF = l
		goto d
	}
	goto Y
du:
	if l0 == 0 {
		goto gT
	}
	rZ = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	jk = rZ
gU:
	if guarded && uint64(c+144) >= m.MaxMem || !guarded && uint64(c+144)|(m.MemSize.Load()-uint64(c+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+144))) = bo
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+140)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+136)) = 4098
	*(*int64)(unsafe.Add(a, uint64(c)+128)) = jk
	r0 = m.G0
	jl = 32
	D = r0 - jl
	m.G0 = D
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(D)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(D)+8)) = c + 128
	*(*int64)(unsafe.Add(a, uint64(D))) = D + 16
	if !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(D)+24)) = D + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, D)
	a = m.M
	b = m.StepsLeft
	m.G0 = D + jl
	hJ = base.I32_wrap_i64(bo)
	goto dw
gT:
	jk = 999547
	goto gU
P:
	goto dv
bo:
	m.StepsLeft = b - 1
	Fn11545(m, bo)
	a = m.M
	b = m.StepsLeft
	goto P
dx:
	if l0 == 0 {
		goto gV
	}
	r3 = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	jm = r3
gW:
	jn = 16
	*(*int64)(unsafe.Add(a, uint64(bp+jn))) = bq
	*(*int32)(unsafe.Add(a, uint64(bp)+8)) = 3158
	*(*int64)(unsafe.Add(a, uint64(bp))) = jm
	r4 = m.G0
	jo = 32
	E = r4 - jo
	m.G0 = E
	if guarded && uint64(E) >= m.MaxMem || !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(E)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(E)+8)) = bp
	*(*int64)(unsafe.Add(a, uint64(E))) = E + jn
	if !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(E)+24)) = E + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, E)
	a = m.M
	b = m.StepsLeft
	m.G0 = E + jo
	c6 = base.I32_wrap_i64(bq)
	goto v
gV:
	jm = 999547
	goto gW
Q:
	goto dy
bp:
	m.StepsLeft = b - 1
	Fn11545(m, bq)
	a = m.M
	b = m.StepsLeft
	goto Q
dz:
	if l0 == 0 {
		goto gX
	}
	r7 = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	jq = r7
gY:
	dK = 16
	if guarded && uint64(aG+dK) >= m.MaxMem || !guarded && uint64(aG+dK)|(m.MemSize.Load()-uint64(aG+dK+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aG+dK))) = br
	if guarded && uint64(aG) >= m.MaxMem || !guarded && uint64(aG)|(m.MemSize.Load()-uint64(aG+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aG)+8)) = 3154
	*(*int64)(unsafe.Add(a, uint64(aG))) = jq
	r8 = m.G0
	jr = 32
	F = r8 - jr
	m.G0 = F
	if guarded && uint64(F) >= m.MaxMem || !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(F)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(F)+8)) = aG
	*(*int64)(unsafe.Add(a, uint64(F))) = F + dK
	if !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(F)+24)) = F + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, F)
	a = m.M
	b = m.StepsLeft
	m.G0 = F + jr
	c7 = base.I32_wrap_i64(br)
	goto w
gX:
	jq = 999547
	goto gY
R:
	goto dA
bq:
	m.StepsLeft = b - 1
	Fn11545(m, br)
	a = m.M
	b = m.StepsLeft
	goto R
dB:
	sa = *(*int64)(unsafe.Add(a, uint64(l0+1160)))
	if sa&8 == 0 {
		e9 = hL
		goto S
	}
	goto dC
dD:
	if l0 == 0 {
		goto gZ
	}
	sb = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	js = sb
g0:
	jt = 16
	*(*int64)(unsafe.Add(a, uint64(bs+jt))) = bt
	*(*int32)(unsafe.Add(a, uint64(bs)+8)) = 3141
	*(*int64)(unsafe.Add(a, uint64(bs))) = js
	sc = m.G0
	ju = 32
	G = sc - ju
	m.G0 = G
	if guarded && uint64(G) >= m.MaxMem || !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(G)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(G)+8)) = bs
	*(*int64)(unsafe.Add(a, uint64(G))) = G + jt
	if !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(G)+24)) = G + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, G)
	a = m.M
	b = m.StepsLeft
	m.G0 = G + ju
	e9 = base.I32_wrap_i64(bt)
	goto S
gZ:
	js = 999547
	goto g0
T:
	goto dE
br:
	m.StepsLeft = b - 1
	Fn11545(m, bt)
	a = m.M
	b = m.StepsLeft
	goto T
dF:
	if l0 == 0 {
		goto g1
	}
	sd = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	jw = sd
g2:
	if guarded && uint64(c+112) >= m.MaxMem || !guarded && uint64(c+112)|(m.MemSize.Load()-uint64(c+112+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+112))) = bu
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+108)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+104)) = 3160
	*(*int64)(unsafe.Add(a, uint64(c)+96)) = jw
	se = m.G0
	jx = 32
	H = se - jx
	m.G0 = H
	if guarded && uint64(H) >= m.MaxMem || !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(H)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(H)+8)) = c + 96
	*(*int64)(unsafe.Add(a, uint64(H))) = H + 16
	if !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(H)+24)) = H + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, H)
	a = m.M
	b = m.StepsLeft
	m.G0 = H + jx
	hN = base.I32_wrap_i64(bu)
	goto dH
g1:
	jw = 999547
	goto g2
U:
	goto dG
bt:
	m.StepsLeft = b - 1
	Fn11545(m, bu)
	a = m.M
	b = m.StepsLeft
	goto U
dI:
	if l0 == 0 {
		goto g3
	}
	sg = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	jy = sg
g4:
	jz = 16
	*(*int64)(unsafe.Add(a, uint64(bv+jz))) = bw
	*(*int32)(unsafe.Add(a, uint64(bv)+8)) = 4100
	*(*int64)(unsafe.Add(a, uint64(bv))) = jy
	sh = m.G0
	jA = 32
	I = sh - jA
	m.G0 = I
	if guarded && uint64(I) >= m.MaxMem || !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(I)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(I)+8)) = bv
	*(*int64)(unsafe.Add(a, uint64(I))) = I + jz
	if !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(I)+24)) = I + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, I)
	a = m.M
	b = m.StepsLeft
	m.G0 = I + jA
	fa = base.I32_wrap_i64(bw)
	goto V
g3:
	jy = 999547
	goto g4
W:
	goto dJ
bu:
	m.StepsLeft = b - 1
	Fn11545(m, bw)
	a = m.M
	b = m.StepsLeft
	goto W
dK:
	if l0 == 0 {
		goto g5
	}
	sl = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	jC = sl
g6:
	*(*int64)(unsafe.Add(a, uint64(bx+16))) = cs
	*(*int32)(unsafe.Add(a, uint64(bx)+8)) = 3104
	*(*int64)(unsafe.Add(a, uint64(bx))) = jC
	m.StepsLeft = b - 1
	Fn15361(m, 999515, bx)
	a = m.M
	b = m.StepsLeft
	fb = base.I32_wrap_i64(cs)
	goto X
g5:
	jC = 999547
	goto g6
dL:
	hP = 0
	sm = m.G0
	aJ = sm - 32
	m.G0 = aJ
	jD = 0
	m.StepsLeft = b - 1
	by = Fn15397(m, l0, 4101, hP, jD, hP, 200, jD)
	a = m.M
	b = m.StepsLeft
	if by == -61 {
		gI = hP
		goto cg
	}
	if 18446744073709547521 <= uint64(by) {
		goto g7
	}
	if guarded && uint64(by+200) >= m.MaxMem || !guarded && uint64(by+200)|(m.MemSize.Load()-uint64(by+200+8)) >= 1<<48 {
		panic(oob{})
	}
	fJ = *(*int64)(unsafe.Add(a, uint64(by+200)))
	if guarded && uint64(fJ) >= m.MaxMem || !guarded && uint64(fJ)|(m.MemSize.Load()-uint64(fJ+1)) >= 1<<48 {
		panic(oob{})
	}
	wH = int32(*(*uint8)(unsafe.Add(a, uint64(fJ))))
	if by == 0 {
		goto a1
	}
	dQ = by + 212
	if !guarded && uint64(dQ)|(m.MemSize.Load()-uint64(dQ+4)) >= 1<<48 {
		panic(oob{})
	}
	wI = *(*int32)(unsafe.Add(a, uint64(dQ)))
	if wI == 1 {
		goto ch
	}
	nR = 1
	nS = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(dQ))), base.Ui32(nR)))
	if nS == nR {
		goto ch
	}
	if 0 < nS {
		goto a1
	}
	m.StepsLeft = b - 1
	Fn8312(m, dQ, 3)
	a = m.M
	b = m.StepsLeft
g8:
	gI = wH
cg:
	m.G0 = aJ + 32
	if gI != 0 {
		l = gI
		goto b
	}
	hQ = 0
	sp = m.G0
	aK = sp - 32
	m.G0 = aK
	jG = 0
	m.StepsLeft = b - 1
	bz = Fn15397(m, l0, 3107, hQ, jG, hQ, 200, jG)
	a = m.M
	b = m.StepsLeft
	if bz == -61 {
		gJ = hQ
		goto ci
	}
	if 18446744073709547521 <= uint64(bz) {
		goto g9
	}
	if guarded && uint64(bz+200) >= m.MaxMem || !guarded && uint64(bz+200)|(m.MemSize.Load()-uint64(bz+200+8)) >= 1<<48 {
		panic(oob{})
	}
	fK = *(*int64)(unsafe.Add(a, uint64(bz+200)))
	if guarded && uint64(fK) >= m.MaxMem || !guarded && uint64(fK)|(m.MemSize.Load()-uint64(fK+1)) >= 1<<48 {
		panic(oob{})
	}
	wJ = int32(*(*uint8)(unsafe.Add(a, uint64(fK))))
	if bz == 0 {
		goto a2
	}
	dS = bz + 212
	if !guarded && uint64(dS)|(m.MemSize.Load()-uint64(dS+4)) >= 1<<48 {
		panic(oob{})
	}
	wK = *(*int32)(unsafe.Add(a, uint64(dS)))
	if wK == 1 {
		goto cj
	}
	nT = 1
	nU = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(dS))), base.Ui32(nT)))
	if nU == nT {
		goto cj
	}
	if 0 < nU {
		goto a2
	}
	m.StepsLeft = b - 1
	Fn8312(m, dS, 3)
	a = m.M
	b = m.StepsLeft
ha:
	gJ = wJ
ci:
	m.G0 = aK + 32
	if gJ != 0 {
		l = gJ
		goto b
	}
	hR = 0
	ss = m.G0
	aL = ss - 32
	m.G0 = aL
	jJ = 0
	m.StepsLeft = b - 1
	bA = Fn15397(m, l0, 3092, hR, jJ, hR, 200, jJ)
	a = m.M
	b = m.StepsLeft
	if bA == -61 {
		gK = hR
		goto ck
	}
	if 18446744073709547521 <= uint64(bA) {
		goto hb
	}
	if guarded && uint64(bA+200) >= m.MaxMem || !guarded && uint64(bA+200)|(m.MemSize.Load()-uint64(bA+200+8)) >= 1<<48 {
		panic(oob{})
	}
	fL = *(*int64)(unsafe.Add(a, uint64(bA+200)))
	if guarded && uint64(fL) >= m.MaxMem || !guarded && uint64(fL)|(m.MemSize.Load()-uint64(fL+1)) >= 1<<48 {
		panic(oob{})
	}
	wL = int32(*(*uint8)(unsafe.Add(a, uint64(fL))))
	if bA == 0 {
		goto a3
	}
	dU = bA + 212
	if !guarded && uint64(dU)|(m.MemSize.Load()-uint64(dU+4)) >= 1<<48 {
		panic(oob{})
	}
	wM = *(*int32)(unsafe.Add(a, uint64(dU)))
	if wM == 1 {
		goto cl
	}
	nV = 1
	nW = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(dU))), base.Ui32(nV)))
	if nW == nV {
		goto cl
	}
	if 0 < nW {
		goto a3
	}
	m.StepsLeft = b - 1
	Fn8312(m, dU, 3)
	a = m.M
	b = m.StepsLeft
hc:
	gK = wL
ck:
	m.G0 = aL + 32
	if gK != 0 {
		l = gK
		goto b
	}
	gL = 0
	sv = m.G0
	aM = sv - 32
	m.G0 = aM
	wN = int32(*(*uint8)(unsafe.Add(a, uint64(l0+953))))
	if wN&4 == gL {
		c8 = gL
		goto I
	}
	sw = *(*int64)(unsafe.Add(a, uint64(l0+1160)))
	if sw&4294967296 != 0 {
		c8 = gL
		goto I
	}
	nX = 0
	jM = 0
	m.StepsLeft = b - 1
	bB = Fn15397(m, l0, 3109, nX, jM, nX, 200, jM)
	a = m.M
	b = m.StepsLeft
	if bB == -61 {
		c8 = gL
		goto I
	}
	if 18446744073709547521 <= uint64(bB) {
		goto hd
	}
	if guarded && uint64(bB+200) >= m.MaxMem || !guarded && uint64(bB+200)|(m.MemSize.Load()-uint64(bB+200+8)) >= 1<<48 {
		panic(oob{})
	}
	fM = *(*int64)(unsafe.Add(a, uint64(bB+200)))
	if guarded && uint64(fM) >= m.MaxMem || !guarded && uint64(fM)|(m.MemSize.Load()-uint64(fM+1)) >= 1<<48 {
		panic(oob{})
	}
	wO = int32(*(*uint8)(unsafe.Add(a, uint64(fM))))
	if bB == 0 {
		goto a4
	}
	dW = bB + 212
	if !guarded && uint64(dW)|(m.MemSize.Load()-uint64(dW+4)) >= 1<<48 {
		panic(oob{})
	}
	wP = *(*int32)(unsafe.Add(a, uint64(dW)))
	if wP == 1 {
		goto cm
	}
	nY = 1
	nZ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(dW))), base.Ui32(nY)))
	if nZ == nY {
		goto cm
	}
	if 0 < nZ {
		goto a4
	}
	m.StepsLeft = b - 1
	Fn8312(m, dW, 3)
	a = m.M
	b = m.StepsLeft
he:
	c8 = wO
I:
	m.G0 = aM + 32
	if c8 != 0 {
		l = c8
		goto b
	}
	hS = 0
	sz = m.G0
	aN = sz - 32
	m.G0 = aN
	jP = 0
	m.StepsLeft = b - 1
	bC = Fn15397(m, l0, 3128, hS, jP, hS, 200, jP)
	a = m.M
	b = m.StepsLeft
	if bC == -61 {
		gM = hS
		goto cn
	}
	if 18446744073709547521 <= uint64(bC) {
		goto hf
	}
	if guarded && uint64(bC+200) >= m.MaxMem || !guarded && uint64(bC+200)|(m.MemSize.Load()-uint64(bC+200+8)) >= 1<<48 {
		panic(oob{})
	}
	fN = *(*int64)(unsafe.Add(a, uint64(bC+200)))
	if guarded && uint64(fN) >= m.MaxMem || !guarded && uint64(fN)|(m.MemSize.Load()-uint64(fN+1)) >= 1<<48 {
		panic(oob{})
	}
	wQ = int32(*(*uint8)(unsafe.Add(a, uint64(fN))))
	if bC == 0 {
		goto a5
	}
	dY = bC + 212
	if !guarded && uint64(dY)|(m.MemSize.Load()-uint64(dY+4)) >= 1<<48 {
		panic(oob{})
	}
	wR = *(*int32)(unsafe.Add(a, uint64(dY)))
	if wR == 1 {
		goto co
	}
	n0 = 1
	n1 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(dY))), base.Ui32(n0)))
	if n1 == n0 {
		goto co
	}
	if 0 < n1 {
		goto a5
	}
	m.StepsLeft = b - 1
	Fn8312(m, dY, 3)
	a = m.M
	b = m.StepsLeft
hg:
	gM = wQ
cn:
	m.G0 = aN + 32
	if gM != 0 {
		l = gM
		goto b
	}
	hT = 0
	sC = m.G0
	aO = sC - 32
	m.G0 = aO
	jS = 0
	m.StepsLeft = b - 1
	bD = Fn15397(m, l0, 3129, hT, jS, hT, 200, jS)
	a = m.M
	b = m.StepsLeft
	if bD == -61 {
		gN = hT
		goto cp
	}
	if 18446744073709547521 <= uint64(bD) {
		goto hh
	}
	if guarded && uint64(bD+200) >= m.MaxMem || !guarded && uint64(bD+200)|(m.MemSize.Load()-uint64(bD+200+8)) >= 1<<48 {
		panic(oob{})
	}
	fO = *(*int64)(unsafe.Add(a, uint64(bD+200)))
	if guarded && uint64(fO) >= m.MaxMem || !guarded && uint64(fO)|(m.MemSize.Load()-uint64(fO+1)) >= 1<<48 {
		panic(oob{})
	}
	wS = int32(*(*uint8)(unsafe.Add(a, uint64(fO))))
	if bD == 0 {
		goto a6
	}
	d0 = bD + 212
	if !guarded && uint64(d0)|(m.MemSize.Load()-uint64(d0+4)) >= 1<<48 {
		panic(oob{})
	}
	wT = *(*int32)(unsafe.Add(a, uint64(d0)))
	if wT == 1 {
		goto cq
	}
	n2 = 1
	n3 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(d0))), base.Ui32(n2)))
	if n3 == n2 {
		goto cq
	}
	if 0 < n3 {
		goto a6
	}
	m.StepsLeft = b - 1
	Fn8312(m, d0, 3)
	a = m.M
	b = m.StepsLeft
hi:
	gN = wS
cp:
	m.G0 = aO + 32
	if gN != 0 {
		l = gN
		goto b
	}
	n4 = 0
	sF = m.G0
	cO = sF - 16
	m.G0 = cO
	sG = *(*int64)(unsafe.Add(a, uint64(l0+3856)))
	if sG&274877906944 == 0 {
		gO = n4
		goto cr
	}
	sH = *(*int64)(unsafe.Add(a, uint64(l0+1160)))
	if sH&1048576 != 0 {
		gO = n4
		goto cr
	}
	c9 = 0
	if guarded && uint64(cO) >= m.MaxMem || !guarded && uint64(cO)|(m.MemSize.Load()-uint64(cO+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(cO)+14)) = uint16(c9)
	*(*int32)(unsafe.Add(a, uint64(cO)+10)) = c9
	sI = m.G0
	Q = sI - 48
	m.G0 = Q
	sJ = *(*int64)(unsafe.Add(a, uint64(l0+3856)))
	if sJ&34359738368 == 0 {
		fc = c9
		goto J
	}
	sK = *(*int64)(unsafe.Add(a, uint64(l0+1160)))
	if sK&1048576 != 0 {
		fc = c9
		goto J
	}
	if guarded && uint64(Q) >= m.MaxMem || !guarded && uint64(Q)|(m.MemSize.Load()-uint64(Q+40)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Q)+39)) = uint8(c9)
	if !guarded && uint64(Q)|(m.MemSize.Load()-uint64(Q+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(Q)+40)) = 0
	m.StepsLeft = b - 1
	ct = Fn15397(m, l0, 3077, 1, Q+39, 0, 200, 0)
	a = m.M
	b = m.StepsLeft
	if ct == -61 {
		fc = c9
		goto J
	}
	if 18446744073709547521 <= uint64(ct) {
		goto hj
	}
	if guarded && uint64(ct+200) >= m.MaxMem || !guarded && uint64(ct+200)|(m.MemSize.Load()-uint64(ct+200+8)) >= 1<<48 {
		panic(oob{})
	}
	fP = *(*int64)(unsafe.Add(a, uint64(ct+200)))
	if guarded && uint64(fP) >= m.MaxMem || !guarded && uint64(fP)|(m.MemSize.Load()-uint64(fP+1)) >= 1<<48 {
		panic(oob{})
	}
	wU = int32(*(*uint8)(unsafe.Add(a, uint64(fP))))
	m.StepsLeft = b - 1
	Fn11538(m, ct)
	a = m.M
	b = m.StepsLeft
	fc = wU
J:
	m.G0 = Q + 48
	gO = fc
cr:
	m.G0 = cO + 16
	if gO != 0 {
		l = gO
		goto b
	}
	n5 = 0
	sM = m.G0
	bE = sM - 32
	m.G0 = bE
	wV = 32000
	if guarded && uint64(bE) >= m.MaxMem || !guarded && uint64(bE)|(m.MemSize.Load()-uint64(bE+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(bE)+30)) = uint16(wV)
	m.StepsLeft = b - 1
	bF = Fn15397(m, l0, 3094, 2, bE+30, n5, 200, 0)
	a = m.M
	b = m.StepsLeft
	if bF == -61 {
		gP = n5
		goto cs
	}
	if 18446744073709547521 <= uint64(bF) {
		goto hk
	}
	if guarded && uint64(bF+200) >= m.MaxMem || !guarded && uint64(bF+200)|(m.MemSize.Load()-uint64(bF+200+8)) >= 1<<48 {
		panic(oob{})
	}
	fQ = *(*int64)(unsafe.Add(a, uint64(bF+200)))
	if guarded && uint64(fQ) >= m.MaxMem || !guarded && uint64(fQ)|(m.MemSize.Load()-uint64(fQ+1)) >= 1<<48 {
		panic(oob{})
	}
	wW = int32(*(*uint8)(unsafe.Add(a, uint64(fQ))))
	if bF == 0 {
		goto a7
	}
	d1 = bF + 212
	if !guarded && uint64(d1)|(m.MemSize.Load()-uint64(d1+4)) >= 1<<48 {
		panic(oob{})
	}
	wX = *(*int32)(unsafe.Add(a, uint64(d1)))
	if wX == 1 {
		goto ct
	}
	n6 = 1
	n7 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(d1))), base.Ui32(n6)))
	if n7 == n6 {
		goto ct
	}
	if 0 < n7 {
		goto a7
	}
	m.StepsLeft = b - 1
	Fn8312(m, d1, 3)
	a = m.M
	b = m.StepsLeft
hl:
	gP = wW
cs:
	m.G0 = bE + 32
	if gP != 0 {
		l = gP
		goto b
	}
	gQ = 0
	sP = m.G0
	bG = sP - 32
	m.G0 = bG
	wY = int32(*(*uint8)(unsafe.Add(a, uint64(l0+645))))
	if wY&8 == gQ {
		da = gQ
		goto K
	}
	wZ = int32(*(*uint8)(unsafe.Add(a, uint64(l0+954))))
	if wZ&16 == 0 {
		da = gQ
		goto K
	}
	sQ = *(*int64)(unsafe.Add(a, uint64(l0+1160)))
	if sQ&32768 == 0 {
		da = gQ
		goto K
	}
	n8 = 1
	if guarded && uint64(bG) >= m.MaxMem || !guarded && uint64(bG)|(m.MemSize.Load()-uint64(bG+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bG)+31)) = uint8(n8)
	m.StepsLeft = b - 1
	bH = Fn15397(m, l0, 3119, n8, bG+31, 0, 200, 0)
	a = m.M
	b = m.StepsLeft
	if bH != -61 {
		goto hm
	}
hn:
	sT = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(l0+3856))), base.Ui64(int64(1099511627776))))
	da = 0
K:
	m.G0 = bG + 32
	if da == 0 {
		goto dM
	}
	l = da
	goto b
g7:
	if l0 == 0 {
		goto ho
	}
	sn = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	jE = sn
hp:
	dP = 16
	if guarded && uint64(aJ+dP) >= m.MaxMem || !guarded && uint64(aJ+dP)|(m.MemSize.Load()-uint64(aJ+dP+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aJ+dP))) = by
	if guarded && uint64(aJ) >= m.MaxMem || !guarded && uint64(aJ)|(m.MemSize.Load()-uint64(aJ+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aJ)+8)) = 4101
	*(*int64)(unsafe.Add(a, uint64(aJ))) = jE
	so = m.G0
	jF = 32
	J = so - jF
	m.G0 = J
	if guarded && uint64(J) >= m.MaxMem || !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(J)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(J)+8)) = aJ
	*(*int64)(unsafe.Add(a, uint64(J))) = J + dP
	if !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(J)+24)) = J + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, J)
	a = m.M
	b = m.StepsLeft
	m.G0 = J + jF
	gI = base.I32_wrap_i64(by)
	goto cg
ho:
	jE = 999547
	goto hp
a1:
	goto g8
ch:
	m.StepsLeft = b - 1
	Fn11545(m, by)
	a = m.M
	b = m.StepsLeft
	goto a1
g9:
	if l0 == 0 {
		goto hq
	}
	sq = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	jH = sq
hr:
	dR = 16
	if guarded && uint64(aK+dR) >= m.MaxMem || !guarded && uint64(aK+dR)|(m.MemSize.Load()-uint64(aK+dR+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aK+dR))) = bz
	if guarded && uint64(aK) >= m.MaxMem || !guarded && uint64(aK)|(m.MemSize.Load()-uint64(aK+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aK)+8)) = 3107
	*(*int64)(unsafe.Add(a, uint64(aK))) = jH
	sr = m.G0
	jI = 32
	K = sr - jI
	m.G0 = K
	if guarded && uint64(K) >= m.MaxMem || !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(K)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(K)+8)) = aK
	*(*int64)(unsafe.Add(a, uint64(K))) = K + dR
	if !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(K)+24)) = K + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, K)
	a = m.M
	b = m.StepsLeft
	m.G0 = K + jI
	gJ = base.I32_wrap_i64(bz)
	goto ci
hq:
	jH = 999547
	goto hr
a2:
	goto ha
cj:
	m.StepsLeft = b - 1
	Fn11545(m, bz)
	a = m.M
	b = m.StepsLeft
	goto a2
hb:
	if l0 == 0 {
		goto hs
	}
	st = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	jK = st
ht:
	dT = 16
	if guarded && uint64(aL+dT) >= m.MaxMem || !guarded && uint64(aL+dT)|(m.MemSize.Load()-uint64(aL+dT+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aL+dT))) = bA
	if guarded && uint64(aL) >= m.MaxMem || !guarded && uint64(aL)|(m.MemSize.Load()-uint64(aL+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aL)+8)) = 3092
	*(*int64)(unsafe.Add(a, uint64(aL))) = jK
	su = m.G0
	jL = 32
	L = su - jL
	m.G0 = L
	if guarded && uint64(L) >= m.MaxMem || !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(L)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(L)+8)) = aL
	*(*int64)(unsafe.Add(a, uint64(L))) = L + dT
	if !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(L)+24)) = L + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, L)
	a = m.M
	b = m.StepsLeft
	m.G0 = L + jL
	gK = base.I32_wrap_i64(bA)
	goto ck
hs:
	jK = 999547
	goto ht
a3:
	goto hc
cl:
	m.StepsLeft = b - 1
	Fn11545(m, bA)
	a = m.M
	b = m.StepsLeft
	goto a3
hd:
	if l0 == 0 {
		goto hu
	}
	sx = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	jN = sx
hv:
	dV = 16
	if guarded && uint64(aM+dV) >= m.MaxMem || !guarded && uint64(aM+dV)|(m.MemSize.Load()-uint64(aM+dV+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aM+dV))) = bB
	if guarded && uint64(aM) >= m.MaxMem || !guarded && uint64(aM)|(m.MemSize.Load()-uint64(aM+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aM)+8)) = 3109
	*(*int64)(unsafe.Add(a, uint64(aM))) = jN
	sy = m.G0
	jO = 32
	N = sy - jO
	m.G0 = N
	if guarded && uint64(N) >= m.MaxMem || !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(N)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(N)+8)) = aM
	*(*int64)(unsafe.Add(a, uint64(N))) = N + dV
	if !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(N)+24)) = N + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, N)
	a = m.M
	b = m.StepsLeft
	m.G0 = N + jO
	c8 = base.I32_wrap_i64(bB)
	goto I
hu:
	jN = 999547
	goto hv
a4:
	goto he
cm:
	m.StepsLeft = b - 1
	Fn11545(m, bB)
	a = m.M
	b = m.StepsLeft
	goto a4
hf:
	if l0 == 0 {
		goto hw
	}
	sA = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	jQ = sA
hx:
	dX = 16
	if guarded && uint64(aN+dX) >= m.MaxMem || !guarded && uint64(aN+dX)|(m.MemSize.Load()-uint64(aN+dX+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aN+dX))) = bC
	if guarded && uint64(aN) >= m.MaxMem || !guarded && uint64(aN)|(m.MemSize.Load()-uint64(aN+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aN)+8)) = 3128
	*(*int64)(unsafe.Add(a, uint64(aN))) = jQ
	sB = m.G0
	jR = 32
	O = sB - jR
	m.G0 = O
	if guarded && uint64(O) >= m.MaxMem || !guarded && uint64(O)|(m.MemSize.Load()-uint64(O+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(O)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(O)+8)) = aN
	*(*int64)(unsafe.Add(a, uint64(O))) = O + dX
	if !guarded && uint64(O)|(m.MemSize.Load()-uint64(O+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(O)+24)) = O + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, O)
	a = m.M
	b = m.StepsLeft
	m.G0 = O + jR
	gM = base.I32_wrap_i64(bC)
	goto cn
hw:
	jQ = 999547
	goto hx
a5:
	goto hg
co:
	m.StepsLeft = b - 1
	Fn11545(m, bC)
	a = m.M
	b = m.StepsLeft
	goto a5
hh:
	if l0 == 0 {
		goto hy
	}
	sD = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	jT = sD
hz:
	dZ = 16
	if guarded && uint64(aO+dZ) >= m.MaxMem || !guarded && uint64(aO+dZ)|(m.MemSize.Load()-uint64(aO+dZ+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aO+dZ))) = bD
	if guarded && uint64(aO) >= m.MaxMem || !guarded && uint64(aO)|(m.MemSize.Load()-uint64(aO+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aO)+8)) = 3129
	*(*int64)(unsafe.Add(a, uint64(aO))) = jT
	sE = m.G0
	jU = 32
	P = sE - jU
	m.G0 = P
	if guarded && uint64(P) >= m.MaxMem || !guarded && uint64(P)|(m.MemSize.Load()-uint64(P+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(P)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(P)+8)) = aO
	*(*int64)(unsafe.Add(a, uint64(P))) = P + dZ
	if !guarded && uint64(P)|(m.MemSize.Load()-uint64(P+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(P)+24)) = P + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, P)
	a = m.M
	b = m.StepsLeft
	m.G0 = P + jU
	gN = base.I32_wrap_i64(bD)
	goto cp
hy:
	jT = 999547
	goto hz
a6:
	goto hi
cq:
	m.StepsLeft = b - 1
	Fn11545(m, bD)
	a = m.M
	b = m.StepsLeft
	goto a6
hj:
	if l0 == 0 {
		goto hA
	}
	sL = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	jV = sL
hB:
	*(*int64)(unsafe.Add(a, uint64(Q+16))) = ct
	*(*int32)(unsafe.Add(a, uint64(Q)+8)) = 3077
	*(*int64)(unsafe.Add(a, uint64(Q))) = jV
	m.StepsLeft = b - 1
	Fn15361(m, 999515, Q)
	a = m.M
	b = m.StepsLeft
	fc = base.I32_wrap_i64(ct)
	goto J
hA:
	jV = 999547
	goto hB
hk:
	if l0 == 0 {
		goto hC
	}
	sN = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	jW = sN
hD:
	jX = 16
	*(*int64)(unsafe.Add(a, uint64(bE+jX))) = bF
	*(*int32)(unsafe.Add(a, uint64(bE)+8)) = 3094
	*(*int64)(unsafe.Add(a, uint64(bE))) = jW
	sO = m.G0
	jY = 32
	R = sO - jY
	m.G0 = R
	if guarded && uint64(R) >= m.MaxMem || !guarded && uint64(R)|(m.MemSize.Load()-uint64(R+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(R)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(R)+8)) = bE
	*(*int64)(unsafe.Add(a, uint64(R))) = R + jX
	if !guarded && uint64(R)|(m.MemSize.Load()-uint64(R+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(R)+24)) = R + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, R)
	a = m.M
	b = m.StepsLeft
	m.G0 = R + jY
	gP = base.I32_wrap_i64(bF)
	goto cs
hC:
	jW = 999547
	goto hD
a7:
	goto hl
ct:
	m.StepsLeft = b - 1
	Fn11545(m, bF)
	a = m.M
	b = m.StepsLeft
	goto a7
hm:
	if 18446744073709547521 <= uint64(bH) {
		goto hE
	}
	if guarded && uint64(bH+200) >= m.MaxMem || !guarded && uint64(bH+200)|(m.MemSize.Load()-uint64(bH+200+8)) >= 1<<48 {
		panic(oob{})
	}
	fR = *(*int64)(unsafe.Add(a, uint64(bH+200)))
	if guarded && uint64(fR) >= m.MaxMem || !guarded && uint64(fR)|(m.MemSize.Load()-uint64(fR+1)) >= 1<<48 {
		panic(oob{})
	}
	w0 = int32(*(*uint8)(unsafe.Add(a, uint64(fR))))
	if bH == 0 {
		goto a8
	}
	d2 = bH + 212
	if !guarded && uint64(d2)|(m.MemSize.Load()-uint64(d2+4)) >= 1<<48 {
		panic(oob{})
	}
	w1 = *(*int32)(unsafe.Add(a, uint64(d2)))
	if w1 == 1 {
		goto cu
	}
	n9 = 1
	oa = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(d2))), base.Ui32(n9)))
	if oa == n9 {
		goto cu
	}
	if 0 < oa {
		goto a8
	}
	m.StepsLeft = b - 1
	Fn8312(m, d2, 3)
	a = m.M
	b = m.StepsLeft
hF:
	hU = w0
hG:
	if hU != 0 {
		da = hU
		goto K
	}
	goto hn
hE:
	if l0 == 0 {
		goto hH
	}
	sR = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	jZ = sR
hI:
	j0 = 16
	*(*int64)(unsafe.Add(a, uint64(bG+j0))) = bH
	*(*int32)(unsafe.Add(a, uint64(bG)+8)) = 3119
	*(*int64)(unsafe.Add(a, uint64(bG))) = jZ
	sS = m.G0
	j1 = 32
	S = sS - j1
	m.G0 = S
	if guarded && uint64(S) >= m.MaxMem || !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(S)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(S)+8)) = bG
	*(*int64)(unsafe.Add(a, uint64(S))) = S + j0
	if !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(S)+24)) = S + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, S)
	a = m.M
	b = m.StepsLeft
	m.G0 = S + j1
	hU = base.I32_wrap_i64(bH)
	goto hG
hH:
	jZ = 999547
	goto hI
a8:
	goto hF
cu:
	m.StepsLeft = b - 1
	Fn11545(m, bH)
	a = m.M
	b = m.StepsLeft
	goto a8
dN:
	if 18446744073709547521 <= uint64(bI) {
		goto hJ
	}
	if guarded && uint64(bI+200) >= m.MaxMem || !guarded && uint64(bI+200)|(m.MemSize.Load()-uint64(bI+200+8)) >= 1<<48 {
		panic(oob{})
	}
	fS = *(*int64)(unsafe.Add(a, uint64(bI+200)))
	if guarded && uint64(fS) >= m.MaxMem || !guarded && uint64(fS)|(m.MemSize.Load()-uint64(fS+1)) >= 1<<48 {
		panic(oob{})
	}
	w3 = int32(*(*uint8)(unsafe.Add(a, uint64(fS))))
	if bI == 0 {
		goto a9
	}
	d3 = bI + 212
	if !guarded && uint64(d3)|(m.MemSize.Load()-uint64(d3+4)) >= 1<<48 {
		panic(oob{})
	}
	w4 = *(*int32)(unsafe.Add(a, uint64(d3)))
	if w4 == 1 {
		goto cv
	}
	oc = 1
	od = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(d3))), base.Ui32(oc)))
	if od == oc {
		goto cv
	}
	if 0 < od {
		goto a9
	}
	m.StepsLeft = b - 1
	Fn8312(m, d3, 3)
	a = m.M
	b = m.StepsLeft
hK:
	hV = w3
hL:
	if hV != 0 {
		cR = hV
		goto l
	}
	goto dO
hJ:
	if l0 == 0 {
		goto hM
	}
	sV = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	j3 = sV
hN:
	if guarded && uint64(co+-16) >= m.MaxMem || !guarded && uint64(co+-16)|(m.MemSize.Load()-uint64(co+-16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(co+-16))) = bI
	if guarded && uint64(aH) >= m.MaxMem || !guarded && uint64(aH)|(m.MemSize.Load()-uint64(aH+44)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aH)+40)) = 8195
	*(*int64)(unsafe.Add(a, uint64(aH)+32)) = j3
	j4 = 32
	sW = m.G0
	T = sW - j4
	m.G0 = T
	if guarded && uint64(T) >= m.MaxMem || !guarded && uint64(T)|(m.MemSize.Load()-uint64(T+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(T)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(T)+8)) = co + -32
	*(*int64)(unsafe.Add(a, uint64(T))) = T + 16
	if !guarded && uint64(T)|(m.MemSize.Load()-uint64(T+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(T)+24)) = T + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, T)
	a = m.M
	b = m.StepsLeft
	m.G0 = T + j4
	hV = base.I32_wrap_i64(bI)
	goto hL
hM:
	j3 = 999547
	goto hN
a9:
	goto hK
cv:
	m.StepsLeft = b - 1
	Fn11545(m, bI)
	a = m.M
	b = m.StepsLeft
	goto a9
dP:
	cR = 0
	goto l
dQ:
	if l0 == 0 {
		goto hO
	}
	sX = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	j6 = sX
hP:
	if guarded && uint64(co+-48) >= m.MaxMem || !guarded && uint64(co+-48)|(m.MemSize.Load()-uint64(co+-48+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(co+-48))) = bJ
	if guarded && uint64(aH) >= m.MaxMem || !guarded && uint64(aH)|(m.MemSize.Load()-uint64(aH+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aH)+8)) = 8327
	*(*int64)(unsafe.Add(a, uint64(aH))) = j6
	sY = m.G0
	j7 = 32
	U = sY - j7
	m.G0 = U
	if guarded && uint64(U) >= m.MaxMem || !guarded && uint64(U)|(m.MemSize.Load()-uint64(U+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(U)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(U)+8)) = aH
	*(*int64)(unsafe.Add(a, uint64(U))) = U + 16
	if !guarded && uint64(U)|(m.MemSize.Load()-uint64(U+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(U)+24)) = U + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, U)
	a = m.M
	b = m.StepsLeft
	m.G0 = U + j7
	cR = base.I32_wrap_i64(bJ)
	goto l
hO:
	j6 = 999547
	goto hP
Z:
	goto dR
bv:
	m.StepsLeft = b - 1
	Fn11545(m, bJ)
	a = m.M
	b = m.StepsLeft
	goto Z
bw:
	ok = 0
	kb = 0
	m.StepsLeft = b - 1
	bL = Fn15397(m, l0, 8194, ok, kb, ok, 200, kb)
	a = m.M
	b = m.StepsLeft
	if bL == -61 {
		cS = hX
		goto m
	}
	if 18446744073709547521 <= uint64(bL) {
		goto hQ
	}
	if guarded && uint64(bL+200) >= m.MaxMem || !guarded && uint64(bL+200)|(m.MemSize.Load()-uint64(bL+200+8)) >= 1<<48 {
		panic(oob{})
	}
	fV = *(*int64)(unsafe.Add(a, uint64(bL+200)))
	if guarded && uint64(fV) >= m.MaxMem || !guarded && uint64(fV)|(m.MemSize.Load()-uint64(fV+1)) >= 1<<48 {
		panic(oob{})
	}
	xd = int32(*(*uint8)(unsafe.Add(a, uint64(fV))))
	if bL == 0 {
		goto ba
	}
	d6 = bL + 212
	if !guarded && uint64(d6)|(m.MemSize.Load()-uint64(d6+4)) >= 1<<48 {
		panic(oob{})
	}
	xe = *(*int32)(unsafe.Add(a, uint64(d6)))
	if xe == 1 {
		goto cw
	}
	ol = 1
	om = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(d6))), base.Ui32(ol)))
	if om == ol {
		goto cw
	}
	if 0 < om {
		goto ba
	}
	m.StepsLeft = b - 1
	Fn8312(m, d6, 3)
	a = m.M
	b = m.StepsLeft
hR:
	cS = xd
	goto m
dS:
	if l0 == 0 {
		goto hS
	}
	sZ = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	j9 = sZ
hT:
	if guarded && uint64(cp+-16) >= m.MaxMem || !guarded && uint64(cp+-16)|(m.MemSize.Load()-uint64(cp+-16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cp+-16))) = bK
	if guarded && uint64(aI) >= m.MaxMem || !guarded && uint64(aI)|(m.MemSize.Load()-uint64(aI+44)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aI)+40)) = 8288
	*(*int64)(unsafe.Add(a, uint64(aI)+32)) = j9
	ka = 32
	s0 = m.G0
	V = s0 - ka
	m.G0 = V
	if guarded && uint64(V) >= m.MaxMem || !guarded && uint64(V)|(m.MemSize.Load()-uint64(V+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(V)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(V)+8)) = cp + -32
	*(*int64)(unsafe.Add(a, uint64(V))) = V + 16
	if !guarded && uint64(V)|(m.MemSize.Load()-uint64(V+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(V)+24)) = V + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, V)
	a = m.M
	b = m.StepsLeft
	m.G0 = V + ka
	cS = base.I32_wrap_i64(bK)
	goto m
hS:
	j9 = 999547
	goto hT
aa:
	goto dT
bx:
	m.StepsLeft = b - 1
	Fn11545(m, bK)
	a = m.M
	b = m.StepsLeft
	goto aa
hQ:
	if l0 == 0 {
		goto hU
	}
	s1 = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	kc = s1
hV:
	if guarded && uint64(cp+-48) >= m.MaxMem || !guarded && uint64(cp+-48)|(m.MemSize.Load()-uint64(cp+-48+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cp+-48))) = bL
	if guarded && uint64(aI) >= m.MaxMem || !guarded && uint64(aI)|(m.MemSize.Load()-uint64(aI+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aI)+8)) = 8194
	*(*int64)(unsafe.Add(a, uint64(aI))) = kc
	s2 = m.G0
	kd = 32
	W = s2 - kd
	m.G0 = W
	if guarded && uint64(W) >= m.MaxMem || !guarded && uint64(W)|(m.MemSize.Load()-uint64(W+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(W)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(W)+8)) = aI
	*(*int64)(unsafe.Add(a, uint64(W))) = W + 16
	if !guarded && uint64(W)|(m.MemSize.Load()-uint64(W+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(W)+24)) = W + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, W)
	a = m.M
	b = m.StepsLeft
	m.G0 = W + kd
	cS = base.I32_wrap_i64(bL)
	goto m
hU:
	kc = 999547
	goto hV
ba:
	goto hR
cw:
	m.StepsLeft = b - 1
	Fn11545(m, bL)
	a = m.M
	b = m.StepsLeft
	goto ba
dU:
	if l0 == 0 {
		goto hW
	}
	s4 = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	kf = s4
hX:
	d7 = 16
	if guarded && uint64(aP+d7) >= m.MaxMem || !guarded && uint64(aP+d7)|(m.MemSize.Load()-uint64(aP+d7+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aP+d7))) = bM
	if guarded && uint64(aP) >= m.MaxMem || !guarded && uint64(aP)|(m.MemSize.Load()-uint64(aP+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aP)+8)) = 8220
	*(*int64)(unsafe.Add(a, uint64(aP))) = kf
	s5 = m.G0
	kg = 32
	X = s5 - kg
	m.G0 = X
	if guarded && uint64(X) >= m.MaxMem || !guarded && uint64(X)|(m.MemSize.Load()-uint64(X+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(X)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(X)+8)) = aP
	*(*int64)(unsafe.Add(a, uint64(X))) = X + d7
	if !guarded && uint64(X)|(m.MemSize.Load()-uint64(X+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(X)+24)) = X + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, X)
	a = m.M
	b = m.StepsLeft
	m.G0 = X + kg
	gR = base.I32_wrap_i64(bM)
	goto by
hW:
	kf = 999547
	goto hX
ab:
	goto dV
bz:
	m.StepsLeft = b - 1
	Fn11545(m, bM)
	a = m.M
	b = m.StepsLeft
	goto ab
dW:
	if l0 == 0 {
		goto hY
	}
	s9 = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	kh = s9
hZ:
	ki = 16
	*(*int64)(unsafe.Add(a, uint64(s+ki))) = bN
	*(*int32)(unsafe.Add(a, uint64(s)+8)) = 3085
	*(*int64)(unsafe.Add(a, uint64(s))) = kh
	ta = m.G0
	kj = 32
	Y = ta - kj
	m.G0 = Y
	if guarded && uint64(Y) >= m.MaxMem || !guarded && uint64(Y)|(m.MemSize.Load()-uint64(Y+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(Y)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(Y)+8)) = s
	*(*int64)(unsafe.Add(a, uint64(Y))) = Y + ki
	if !guarded && uint64(Y)|(m.MemSize.Load()-uint64(Y+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(Y)+24)) = Y + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, Y)
	a = m.M
	b = m.StepsLeft
	m.G0 = Y + kj
	db = base.I32_wrap_i64(bN)
	goto x
hY:
	kh = 999547
	goto hZ
ac:
	goto dX
bA:
	m.StepsLeft = b - 1
	Fn11545(m, bN)
	a = m.M
	b = m.StepsLeft
	goto ac
dY:
	ov = ou | 4
	goto dZ
d0:
	if l0 == 0 {
		goto h0
	}
	tc = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	kk = tc
h1:
	kl = 16
	*(*int64)(unsafe.Add(a, uint64(bO+kl))) = bP
	*(*int32)(unsafe.Add(a, uint64(bO)+8)) = 2063
	*(*int64)(unsafe.Add(a, uint64(bO))) = kk
	td = m.G0
	km = 32
	Z = td - km
	m.G0 = Z
	if guarded && uint64(Z) >= m.MaxMem || !guarded && uint64(Z)|(m.MemSize.Load()-uint64(Z+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(Z)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(Z)+8)) = bO
	*(*int64)(unsafe.Add(a, uint64(Z))) = Z + kl
	if !guarded && uint64(Z)|(m.MemSize.Load()-uint64(Z+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(Z)+24)) = Z + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, Z)
	a = m.M
	b = m.StepsLeft
	m.G0 = Z + km
	fd = base.I32_wrap_i64(bP)
	goto ad
h0:
	kk = 999547
	goto h1
ae:
	goto d1
bB:
	m.StepsLeft = b - 1
	Fn11545(m, bP)
	a = m.M
	b = m.StepsLeft
	goto ae
d2:
	if l0 == 0 {
		goto h2
	}
	te = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	ko = te
h3:
	if guarded && uint64(c+80) >= m.MaxMem || !guarded && uint64(c+80)|(m.MemSize.Load()-uint64(c+80+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+80))) = bQ
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+76)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+72)) = 3099
	*(*int64)(unsafe.Add(a, uint64(c)+64)) = ko
	tf = m.G0
	kp = 32
	aa = tf - kp
	m.G0 = aa
	if guarded && uint64(aa) >= m.MaxMem || !guarded && uint64(aa)|(m.MemSize.Load()-uint64(aa+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aa)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(aa)+8)) = c - -64
	*(*int64)(unsafe.Add(a, uint64(aa))) = aa + 16
	if !guarded && uint64(aa)|(m.MemSize.Load()-uint64(aa+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aa)+24)) = aa + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, aa)
	a = m.M
	b = m.StepsLeft
	m.G0 = aa + kp
	h1 = base.I32_wrap_i64(bQ)
	goto d4
h2:
	ko = 999547
	goto h3
af:
	goto d3
bD:
	m.StepsLeft = b - 1
	Fn11545(m, bQ)
	a = m.M
	b = m.StepsLeft
	goto af
d5:
	if l0 == 0 {
		goto h4
	}
	ti = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	kr = ti
h5:
	ec = 16
	if guarded && uint64(aQ+ec) >= m.MaxMem || !guarded && uint64(aQ+ec)|(m.MemSize.Load()-uint64(aQ+ec+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aQ+ec))) = bR
	if guarded && uint64(aQ) >= m.MaxMem || !guarded && uint64(aQ)|(m.MemSize.Load()-uint64(aQ+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aQ)+8)) = 3162
	*(*int64)(unsafe.Add(a, uint64(aQ))) = kr
	tj = m.G0
	ks = 32
	ab = tj - ks
	m.G0 = ab
	if guarded && uint64(ab) >= m.MaxMem || !guarded && uint64(ab)|(m.MemSize.Load()-uint64(ab+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ab)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(ab)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint64(ab))) = ab + ec
	if !guarded && uint64(ab)|(m.MemSize.Load()-uint64(ab+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ab)+24)) = ab + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, ab)
	a = m.M
	b = m.StepsLeft
	m.G0 = ab + ks
	cT = base.I32_wrap_i64(bR)
	goto n
h4:
	kr = 999547
	goto h5
ag:
	goto d6
bE:
	m.StepsLeft = b - 1
	Fn11545(m, bR)
	a = m.M
	b = m.StepsLeft
	goto ag
d7:
	if l0 == 0 {
		goto h6
	}
	tm = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	ku = tm
h7:
	ee = 16
	if guarded && uint64(aR+ee) >= m.MaxMem || !guarded && uint64(aR+ee)|(m.MemSize.Load()-uint64(aR+ee+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aR+ee))) = bS
	if guarded && uint64(aR) >= m.MaxMem || !guarded && uint64(aR)|(m.MemSize.Load()-uint64(aR+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aR)+8)) = 3142
	*(*int64)(unsafe.Add(a, uint64(aR))) = ku
	tn = m.G0
	kv = 32
	ac = tn - kv
	m.G0 = ac
	if guarded && uint64(ac) >= m.MaxMem || !guarded && uint64(ac)|(m.MemSize.Load()-uint64(ac+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ac)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(ac)+8)) = aR
	*(*int64)(unsafe.Add(a, uint64(ac))) = ac + ee
	if !guarded && uint64(ac)|(m.MemSize.Load()-uint64(ac+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ac)+24)) = ac + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, ac)
	a = m.M
	b = m.StepsLeft
	m.G0 = ac + kv
	dc = base.I32_wrap_i64(bS)
	goto y
h6:
	ku = 999547
	goto h7
ah:
	goto d8
bF:
	m.StepsLeft = b - 1
	Fn11545(m, bS)
	a = m.M
	b = m.StepsLeft
	goto ah
d9:
	if 18446744073709547521 <= uint64(bU) {
		goto h8
	}
	if guarded && uint64(bU+200) >= m.MaxMem || !guarded && uint64(bU+200)|(m.MemSize.Load()-uint64(bU+200+8)) >= 1<<48 {
		panic(oob{})
	}
	f2 = *(*int64)(unsafe.Add(a, uint64(bU+200)))
	if guarded && uint64(f2) >= m.MaxMem || !guarded && uint64(f2)|(m.MemSize.Load()-uint64(f2+1)) >= 1<<48 {
		panic(oob{})
	}
	xE = int32(*(*uint8)(unsafe.Add(a, uint64(f2))))
	if bU == 0 {
		goto bb
	}
	eg = bU + 212
	if !guarded && uint64(eg)|(m.MemSize.Load()-uint64(eg+4)) >= 1<<48 {
		panic(oob{})
	}
	xF = *(*int32)(unsafe.Add(a, uint64(eg)))
	if xF == 1 {
		goto cx
	}
	oH = 1
	oI = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(eg))), base.Ui32(oH)))
	if oI == oH {
		goto cx
	}
	if 0 < oI {
		goto bb
	}
	m.StepsLeft = b - 1
	Fn8312(m, eg, 3)
	a = m.M
	b = m.StepsLeft
h9:
	h3 = xE
ia:
	if h3 != 0 {
		ff = h3
		goto ai
	}
	goto ea
h8:
	if l0 == 0 {
		goto ib
	}
	tp = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	kw = tp
ic:
	kx = 16
	*(*int64)(unsafe.Add(a, uint64(bT+kx))) = bU
	*(*int32)(unsafe.Add(a, uint64(bT)+8)) = 4100
	*(*int64)(unsafe.Add(a, uint64(bT))) = kw
	tq = m.G0
	ky = 32
	ad = tq - ky
	m.G0 = ad
	if guarded && uint64(ad) >= m.MaxMem || !guarded && uint64(ad)|(m.MemSize.Load()-uint64(ad+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ad)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(ad)+8)) = bT
	*(*int64)(unsafe.Add(a, uint64(ad))) = ad + kx
	if !guarded && uint64(ad)|(m.MemSize.Load()-uint64(ad+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ad)+24)) = ad + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, ad)
	a = m.M
	b = m.StepsLeft
	m.G0 = ad + ky
	h3 = base.I32_wrap_i64(bU)
	goto ia
ib:
	kw = 999547
	goto ic
bb:
	goto h9
cx:
	m.StepsLeft = b - 1
	Fn11545(m, bU)
	a = m.M
	b = m.StepsLeft
	goto bb
ec:
	*(*uint8)(unsafe.Add(a, uint64(d)+24)) = uint8(oJ)
	goto ed
ee:
	xI = int32(*(*uint8)(unsafe.Add(a, uint64(l0+669))))
	if xI&16 == 0 {
		gV = gU
		goto bG
	}
	goto ef
eg:
	oL = 2
	*(*uint8)(unsafe.Add(a, uint64(d)+25)) = uint8(oL)
	h4 = oL
	goto eh
ei:
	kA = l0 + 3864
	xM = int32(*(*uint8)(unsafe.Add(a, uint64(kA))))
	xN = xM | 8
	*(*uint8)(unsafe.Add(a, uint64(kA))) = uint8(xN)
	goto ej
ek:
	oM = gV | 4
	*(*uint8)(unsafe.Add(a, uint64(d)+25)) = uint8(oM)
	h5 = oM
	goto el
em:
	oO = 8
	*(*uint8)(unsafe.Add(a, uint64(d)+26)) = uint8(oO)
	h6 = oO
	goto en
eo:
	*(*uint8)(unsafe.Add(a, uint64(d)+24)) = uint8(oQ)
	goto ep
eq:
	*(*uint8)(unsafe.Add(a, uint64(d)+24)) = uint8(oR)
	goto er
es:
	xO = oR | 128
	*(*uint8)(unsafe.Add(a, uint64(d)+24)) = uint8(xO)
	goto et
eu:
	oT = h5 | 1
	*(*uint8)(unsafe.Add(a, uint64(d)+25)) = uint8(oT)
	h9 = oT
	goto ev
ew:
	oU = h9 | 8
	*(*uint8)(unsafe.Add(a, uint64(d)+25)) = uint8(oU)
	gW = oU
	goto ex
ey:
	oX = h6 | 2
	*(*uint8)(unsafe.Add(a, uint64(d)+26)) = uint8(oX)
	oY = oX
	goto ez
eA:
	xR = oY | 128
	*(*uint8)(unsafe.Add(a, uint64(d)+26)) = uint8(xR)
	goto eB
eC:
	oZ = fh & 32
	if oZ != 0 {
		goto id
	}
	o0 = 1
ie:
	*(*uint8)(unsafe.Add(a, uint64(d)+27)) = uint8(o0)
	if oZ != 0 {
		goto ig
	}
	o1 = 61
ih:
	o2 = o1
	goto eD
id:
	o0 = 3
	goto ie
ig:
	o1 = 63
	goto ih
eE:
	xS = 2
	*(*uint8)(unsafe.Add(a, uint64(d)+28)) = uint8(xS)
	*(*uint8)(unsafe.Add(a, uint64(d)+27)) = uint8(o2)
	xT = ia | 224
	*(*uint8)(unsafe.Add(a, uint64(d)+25)) = uint8(xT)
	goto eF
eG:
	xV = 4
	*(*uint8)(unsafe.Add(a, uint64(d)+29)) = uint8(xV)
	o3 = 252
	goto eH
eI:
	xX = 7
	*(*uint8)(unsafe.Add(a, uint64(d)+30)) = uint8(xX)
	*(*uint8)(unsafe.Add(a, uint64(d)+29)) = uint8(o3)
	o5 = 71
	goto eJ
eK:
	*(*uint8)(unsafe.Add(a, uint64(d)+30)) = uint8(o5)
	goto eL
eM:
	if l0 == 0 {
		goto ii
	}
	tu = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	kB = tu
ij:
	kC = 16
	*(*int64)(unsafe.Add(a, uint64(d+kC))) = bV
	*(*int32)(unsafe.Add(a, uint64(d)+8)) = 8193
	*(*int64)(unsafe.Add(a, uint64(d))) = kB
	tv = m.G0
	kD = 32
	ae = tv - kD
	m.G0 = ae
	if guarded && uint64(ae) >= m.MaxMem || !guarded && uint64(ae)|(m.MemSize.Load()-uint64(ae+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ae)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(ae)+8)) = d
	*(*int64)(unsafe.Add(a, uint64(ae))) = ae + kC
	if !guarded && uint64(ae)|(m.MemSize.Load()-uint64(ae+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ae)+24)) = ae + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, ae)
	a = m.M
	b = m.StepsLeft
	m.G0 = ae + kD
	fi = base.I32_wrap_i64(bV)
	goto aj
ii:
	kB = 999547
	goto ij
ak:
	goto eN
bI:
	m.StepsLeft = b - 1
	Fn11545(m, bV)
	a = m.M
	b = m.StepsLeft
	goto ak
eO:
	if l0 == 0 {
		goto ik
	}
	tx = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	kF = tx
il:
	ei = 16
	if guarded && uint64(aS+ei) >= m.MaxMem || !guarded && uint64(aS+ei)|(m.MemSize.Load()-uint64(aS+ei+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aS+ei))) = bW
	if guarded && uint64(aS) >= m.MaxMem || !guarded && uint64(aS)|(m.MemSize.Load()-uint64(aS+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aS)+8)) = 8199
	*(*int64)(unsafe.Add(a, uint64(aS))) = kF
	ty = m.G0
	kG = 32
	af = ty - kG
	m.G0 = af
	if guarded && uint64(af) >= m.MaxMem || !guarded && uint64(af)|(m.MemSize.Load()-uint64(af+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(af)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(af)+8)) = aS
	*(*int64)(unsafe.Add(a, uint64(af))) = af + ei
	if !guarded && uint64(af)|(m.MemSize.Load()-uint64(af+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(af)+24)) = af + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, af)
	a = m.M
	b = m.StepsLeft
	m.G0 = af + kG
	dd = base.I32_wrap_i64(bW)
	goto z
ik:
	kF = 999547
	goto il
al:
	goto eP
bJ:
	m.StepsLeft = b - 1
	Fn11545(m, bW)
	a = m.M
	b = m.StepsLeft
	goto al
eQ:
	if l0 == 0 {
		goto im
	}
	tB = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	kI = tB
in:
	ek = 16
	if guarded && uint64(aT+ek) >= m.MaxMem || !guarded && uint64(aT+ek)|(m.MemSize.Load()-uint64(aT+ek+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aT+ek))) = bX
	if guarded && uint64(aT) >= m.MaxMem || !guarded && uint64(aT)|(m.MemSize.Load()-uint64(aT+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aT)+8)) = 8267
	*(*int64)(unsafe.Add(a, uint64(aT))) = kI
	tC = m.G0
	kJ = 32
	ag = tC - kJ
	m.G0 = ag
	if guarded && uint64(ag) >= m.MaxMem || !guarded && uint64(ag)|(m.MemSize.Load()-uint64(ag+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ag)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(ag)+8)) = aT
	*(*int64)(unsafe.Add(a, uint64(ag))) = ag + ek
	if !guarded && uint64(ag)|(m.MemSize.Load()-uint64(ag+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ag)+24)) = ag + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, ag)
	a = m.M
	b = m.StepsLeft
	m.G0 = ag + kJ
	de = base.I32_wrap_i64(bX)
	goto A
im:
	kI = 999547
	goto in
am:
	goto eR
bK:
	m.StepsLeft = b - 1
	Fn11545(m, bX)
	a = m.M
	b = m.StepsLeft
	goto am
eS:
	if l0 == 0 {
		goto io
	}
	tE = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	kL = tE
ip:
	em = 16
	if guarded && uint64(aU+em) >= m.MaxMem || !guarded && uint64(aU+em)|(m.MemSize.Load()-uint64(aU+em+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aU+em))) = bY
	if guarded && uint64(aU) >= m.MaxMem || !guarded && uint64(aU)|(m.MemSize.Load()-uint64(aU+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aU)+8)) = 8207
	*(*int64)(unsafe.Add(a, uint64(aU))) = kL
	tF = m.G0
	kM = 32
	ah = tF - kM
	m.G0 = ah
	if guarded && uint64(ah) >= m.MaxMem || !guarded && uint64(ah)|(m.MemSize.Load()-uint64(ah+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ah)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(ah)+8)) = aU
	*(*int64)(unsafe.Add(a, uint64(ah))) = ah + em
	if !guarded && uint64(ah)|(m.MemSize.Load()-uint64(ah+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ah)+24)) = ah + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, ah)
	a = m.M
	b = m.StepsLeft
	m.G0 = ah + kM
	fj = base.I32_wrap_i64(bY)
	goto an
io:
	kL = 999547
	goto ip
ao:
	goto eT
bL:
	m.StepsLeft = b - 1
	Fn11545(m, bY)
	a = m.M
	b = m.StepsLeft
	goto ao
eU:
	if l0 == 0 {
		goto iq
	}
	tH = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	kO = tH
ir:
	eo = 16
	if guarded && uint64(aV+eo) >= m.MaxMem || !guarded && uint64(aV+eo)|(m.MemSize.Load()-uint64(aV+eo+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aV+eo))) = bZ
	if guarded && uint64(aV) >= m.MaxMem || !guarded && uint64(aV)|(m.MemSize.Load()-uint64(aV+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aV)+8)) = 8208
	*(*int64)(unsafe.Add(a, uint64(aV))) = kO
	tI = m.G0
	kP = 32
	ai = tI - kP
	m.G0 = ai
	if guarded && uint64(ai) >= m.MaxMem || !guarded && uint64(ai)|(m.MemSize.Load()-uint64(ai+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ai)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(ai)+8)) = aV
	*(*int64)(unsafe.Add(a, uint64(ai))) = ai + eo
	if !guarded && uint64(ai)|(m.MemSize.Load()-uint64(ai+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ai)+24)) = ai + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, ai)
	a = m.M
	b = m.StepsLeft
	m.G0 = ai + kP
	fk = base.I32_wrap_i64(bZ)
	goto ap
iq:
	kO = 999547
	goto ir
aq:
	goto eV
bM:
	m.StepsLeft = b - 1
	Fn11545(m, bZ)
	a = m.M
	b = m.StepsLeft
	goto aq
eW:
	if l0 == 0 {
		goto is
	}
	tK = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	kR = tK
it:
	eq = 16
	if guarded && uint64(aW+eq) >= m.MaxMem || !guarded && uint64(aW+eq)|(m.MemSize.Load()-uint64(aW+eq+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aW+eq))) = b0
	if guarded && uint64(aW) >= m.MaxMem || !guarded && uint64(aW)|(m.MemSize.Load()-uint64(aW+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aW)+8)) = 8234
	*(*int64)(unsafe.Add(a, uint64(aW))) = kR
	tL = m.G0
	kS = 32
	aj = tL - kS
	m.G0 = aj
	if guarded && uint64(aj) >= m.MaxMem || !guarded && uint64(aj)|(m.MemSize.Load()-uint64(aj+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aj)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(aj)+8)) = aW
	*(*int64)(unsafe.Add(a, uint64(aj))) = aj + eq
	if !guarded && uint64(aj)|(m.MemSize.Load()-uint64(aj+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aj)+24)) = aj + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, aj)
	a = m.M
	b = m.StepsLeft
	m.G0 = aj + kS
	fl = base.I32_wrap_i64(b0)
	goto ar
is:
	kR = 999547
	goto it
as:
	goto eX
bN:
	m.StepsLeft = b - 1
	Fn11545(m, b0)
	a = m.M
	b = m.StepsLeft
	goto as
eY:
	if l0 == 0 {
		goto iu
	}
	tN = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	kU = tN
iv:
	es = 16
	if guarded && uint64(aX+es) >= m.MaxMem || !guarded && uint64(aX+es)|(m.MemSize.Load()-uint64(aX+es+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aX+es))) = b1
	if guarded && uint64(aX) >= m.MaxMem || !guarded && uint64(aX)|(m.MemSize.Load()-uint64(aX+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aX)+8)) = 8233
	*(*int64)(unsafe.Add(a, uint64(aX))) = kU
	tO = m.G0
	kV = 32
	ak = tO - kV
	m.G0 = ak
	if guarded && uint64(ak) >= m.MaxMem || !guarded && uint64(ak)|(m.MemSize.Load()-uint64(ak+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ak)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(ak)+8)) = aX
	*(*int64)(unsafe.Add(a, uint64(ak))) = ak + es
	if !guarded && uint64(ak)|(m.MemSize.Load()-uint64(ak+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ak)+24)) = ak + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, ak)
	a = m.M
	b = m.StepsLeft
	m.G0 = ak + kV
	fm = base.I32_wrap_i64(b1)
	goto at
iu:
	kU = 999547
	goto iv
au:
	goto eZ
bO:
	m.StepsLeft = b - 1
	Fn11545(m, b1)
	a = m.M
	b = m.StepsLeft
	goto au
e0:
	if l0 == 0 {
		goto iw
	}
	tR = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	kW = tR
ix:
	kX = 16
	*(*int64)(unsafe.Add(a, uint64(b2+kX))) = b3
	*(*int32)(unsafe.Add(a, uint64(b2)+8)) = 8238
	*(*int64)(unsafe.Add(a, uint64(b2))) = kW
	tS = m.G0
	kY = 32
	al = tS - kY
	m.G0 = al
	if guarded && uint64(al) >= m.MaxMem || !guarded && uint64(al)|(m.MemSize.Load()-uint64(al+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(al)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(al)+8)) = b2
	*(*int64)(unsafe.Add(a, uint64(al))) = al + kX
	if !guarded && uint64(al)|(m.MemSize.Load()-uint64(al+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(al)+24)) = al + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, al)
	a = m.M
	b = m.StepsLeft
	m.G0 = al + kY
	df = base.I32_wrap_i64(b3)
	goto B
iw:
	kW = 999547
	goto ix
av:
	goto e1
bP:
	m.StepsLeft = b - 1
	Fn11545(m, b3)
	a = m.M
	b = m.StepsLeft
	goto av
e2:
	if l0 == 0 {
		goto iy
	}
	tU = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	k0 = tU
iz:
	ev = 16
	if guarded && uint64(aY+ev) >= m.MaxMem || !guarded && uint64(aY+ev)|(m.MemSize.Load()-uint64(aY+ev+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aY+ev))) = b4
	if guarded && uint64(aY) >= m.MaxMem || !guarded && uint64(aY)|(m.MemSize.Load()-uint64(aY+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aY)+8)) = 8239
	*(*int64)(unsafe.Add(a, uint64(aY))) = k0
	tV = m.G0
	k1 = 32
	am = tV - k1
	m.G0 = am
	if guarded && uint64(am) >= m.MaxMem || !guarded && uint64(am)|(m.MemSize.Load()-uint64(am+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(am)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(am)+8)) = aY
	*(*int64)(unsafe.Add(a, uint64(am))) = am + ev
	if !guarded && uint64(am)|(m.MemSize.Load()-uint64(am+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(am)+24)) = am + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, am)
	a = m.M
	b = m.StepsLeft
	m.G0 = am + k1
	fn = base.I32_wrap_i64(b4)
	goto aw
iy:
	k0 = 999547
	goto iz
ax:
	goto e3
bQ:
	m.StepsLeft = b - 1
	Fn11545(m, b4)
	a = m.M
	b = m.StepsLeft
	goto ax
e4:
	if l0 == 0 {
		goto iA
	}
	tX = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	k3 = tX
iB:
	ex = 16
	if guarded && uint64(aZ+ex) >= m.MaxMem || !guarded && uint64(aZ+ex)|(m.MemSize.Load()-uint64(aZ+ex+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aZ+ex))) = b5
	if guarded && uint64(aZ) >= m.MaxMem || !guarded && uint64(aZ)|(m.MemSize.Load()-uint64(aZ+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aZ)+8)) = 8227
	*(*int64)(unsafe.Add(a, uint64(aZ))) = k3
	tY = m.G0
	k4 = 32
	an = tY - k4
	m.G0 = an
	if guarded && uint64(an) >= m.MaxMem || !guarded && uint64(an)|(m.MemSize.Load()-uint64(an+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(an)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(an)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint64(an))) = an + ex
	if !guarded && uint64(an)|(m.MemSize.Load()-uint64(an+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(an)+24)) = an + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, an)
	a = m.M
	b = m.StepsLeft
	m.G0 = an + k4
	fo = base.I32_wrap_i64(b5)
	goto ay
iA:
	k3 = 999547
	goto iB
az:
	goto e5
bR:
	m.StepsLeft = b - 1
	Fn11545(m, b5)
	a = m.M
	b = m.StepsLeft
	goto az
e6:
	if l0 == 0 {
		goto iC
	}
	t0 = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	k6 = t0
iD:
	ez = 16
	if guarded && uint64(a0+ez) >= m.MaxMem || !guarded && uint64(a0+ez)|(m.MemSize.Load()-uint64(a0+ez+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a0+ez))) = b6
	if guarded && uint64(a0) >= m.MaxMem || !guarded && uint64(a0)|(m.MemSize.Load()-uint64(a0+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(a0)+8)) = 8251
	*(*int64)(unsafe.Add(a, uint64(a0))) = k6
	t1 = m.G0
	k7 = 32
	ao = t1 - k7
	m.G0 = ao
	if guarded && uint64(ao) >= m.MaxMem || !guarded && uint64(ao)|(m.MemSize.Load()-uint64(ao+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ao)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(ao)+8)) = a0
	*(*int64)(unsafe.Add(a, uint64(ao))) = ao + ez
	if !guarded && uint64(ao)|(m.MemSize.Load()-uint64(ao+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ao)+24)) = ao + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, ao)
	a = m.M
	b = m.StepsLeft
	m.G0 = ao + k7
	fp = base.I32_wrap_i64(b6)
	goto aA
iC:
	k6 = 999547
	goto iD
aB:
	goto e7
bS:
	m.StepsLeft = b - 1
	Fn11545(m, b6)
	a = m.M
	b = m.StepsLeft
	goto aB
e8:
	pC = 1
	*(*uint16)(unsafe.Add(a, uint64(a1)+30)) = uint16(pC)
	pD = pC
	goto e9
fa:
	if l0 == 0 {
		goto iE
	}
	t4 = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	k8 = t4
iF:
	k9 = 16
	*(*int64)(unsafe.Add(a, uint64(a1+k9))) = b7
	*(*int32)(unsafe.Add(a, uint64(a1)+8)) = 3181
	*(*int64)(unsafe.Add(a, uint64(a1))) = k8
	t5 = m.G0
	la = 32
	ap = t5 - la
	m.G0 = ap
	if guarded && uint64(ap) >= m.MaxMem || !guarded && uint64(ap)|(m.MemSize.Load()-uint64(ap+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ap)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(ap)+8)) = a1
	*(*int64)(unsafe.Add(a, uint64(ap))) = ap + k9
	if !guarded && uint64(ap)|(m.MemSize.Load()-uint64(ap+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ap)+24)) = ap + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, ap)
	a = m.M
	b = m.StepsLeft
	m.G0 = ap + la
	dg = base.I32_wrap_i64(b7)
	goto C
iE:
	k8 = 999547
	goto iF
aC:
	goto fb
bT:
	m.StepsLeft = b - 1
	Fn11545(m, b7)
	a = m.M
	b = m.StepsLeft
	goto aC
fc:
	pH = 32
	yD = int32(*(*uint8)(unsafe.Add(a, uint64(l0+648))))
	if yD&64 != 0 {
		goto iG
	}
	ij = 0
iH:
	g1 = 0
	a2 = m.G0
	o = a2 + -64
	m.G0 = o
	if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+60)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(o)+58)) = uint16(g1)
	yE = int32(*(*int8)(unsafe.Add(a, uint64(l0+675))))
	if g1 <= yE {
		goto cy
	}
	yF = int32(*(*uint8)(unsafe.Add(a, uint64(l0+991))))
	if yF&16 == 0 {
		goto cy
	}
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+63)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(o)+62)) = uint8(ij)
	*(*uint16)(unsafe.Add(a, uint64(o)+60)) = uint16(pH)
	m.StepsLeft = b - 1
	cu = Fn15397(m, l0, 8343, 3, a2+-4, 0, 200, 0)
	a = m.M
	b = m.StepsLeft
	if cu == -61 {
		cU = g1
		goto q
	}
	if 18446744073709547521 <= uint64(cu) {
		goto iI
	}
	if guarded && uint64(cu+200) >= m.MaxMem || !guarded && uint64(cu+200)|(m.MemSize.Load()-uint64(cu+200+8)) >= 1<<48 {
		panic(oob{})
	}
	gf = *(*int64)(unsafe.Add(a, uint64(cu+200)))
	if guarded && uint64(gf) >= m.MaxMem || !guarded && uint64(gf)|(m.MemSize.Load()-uint64(gf+1)) >= 1<<48 {
		panic(oob{})
	}
	yG = int32(*(*uint8)(unsafe.Add(a, uint64(gf))))
	m.StepsLeft = b - 1
	Fn11538(m, cu)
	a = m.M
	b = m.StepsLeft
	cU = yG
q:
	m.G0 = o - -64
	if cU != 0 {
		fq = cU
		goto aD
	}
	goto fd
iG:
	t6 = *(*int64)(unsafe.Add(a, uint64(l0+3856)))
	ij = base.I32_wrap_i64(int64(uint64(t6&67108864) >> 26))
	goto iH
cy:
	*(*uint8)(unsafe.Add(a, uint64(o)+59)) = uint8(ij)
	*(*uint8)(unsafe.Add(a, uint64(o)+58)) = uint8(pH)
	m.StepsLeft = b - 1
	cv = Fn15397(m, l0, 8308, 2, a2+-6, 0, 200, 0)
	a = m.M
	b = m.StepsLeft
	if cv == -61 {
		cU = g1
		goto q
	}
	if 18446744073709547521 <= uint64(cv) {
		goto iJ
	}
	if guarded && uint64(cv+200) >= m.MaxMem || !guarded && uint64(cv+200)|(m.MemSize.Load()-uint64(cv+200+8)) >= 1<<48 {
		panic(oob{})
	}
	gg = *(*int64)(unsafe.Add(a, uint64(cv+200)))
	if guarded && uint64(gg) >= m.MaxMem || !guarded && uint64(gg)|(m.MemSize.Load()-uint64(gg+1)) >= 1<<48 {
		panic(oob{})
	}
	yH = int32(*(*uint8)(unsafe.Add(a, uint64(gg))))
	m.StepsLeft = b - 1
	Fn11538(m, cv)
	a = m.M
	b = m.StepsLeft
	cU = yH
	goto q
iI:
	if l0 == 0 {
		goto iK
	}
	t7 = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	lb = t7
iL:
	if guarded && uint64(a2+-16) >= m.MaxMem || !guarded && uint64(a2+-16)|(m.MemSize.Load()-uint64(a2+-16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a2+-16))) = cu
	*(*int32)(unsafe.Add(a, uint64(o)+40)) = 8343
	*(*int64)(unsafe.Add(a, uint64(o)+32)) = lb
	m.StepsLeft = b - 1
	Fn15361(m, 999515, a2+-32)
	a = m.M
	b = m.StepsLeft
	cU = base.I32_wrap_i64(cu)
	goto q
iK:
	lb = 999547
	goto iL
iJ:
	if l0 == 0 {
		goto iM
	}
	t8 = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	lc = t8
iN:
	if guarded && uint64(a2+-48) >= m.MaxMem || !guarded && uint64(a2+-48)|(m.MemSize.Load()-uint64(a2+-48+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a2+-48))) = cv
	*(*int32)(unsafe.Add(a, uint64(o)+8)) = 8308
	*(*int64)(unsafe.Add(a, uint64(o))) = lc
	m.StepsLeft = b - 1
	Fn15361(m, 999515, o)
	a = m.M
	b = m.StepsLeft
	cU = base.I32_wrap_i64(cv)
	goto q
iM:
	lc = 999547
	goto iN
fe:
	pI = 47
	pJ = 1
	g2 = 0
	a3 = m.G0
	p = a3 + -64
	m.G0 = p
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+60)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(p)+58)) = uint16(g2)
	yJ = int32(*(*int8)(unsafe.Add(a, uint64(l0+675))))
	if g2 <= yJ {
		goto cz
	}
	yK = int32(*(*uint8)(unsafe.Add(a, uint64(l0+991))))
	if yK&16 == 0 {
		goto cz
	}
	if !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+63)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(p)+62)) = uint8(pJ)
	*(*uint16)(unsafe.Add(a, uint64(p)+60)) = uint16(pI)
	m.StepsLeft = b - 1
	cw = Fn15397(m, l0, 8343, 3, a3+-4, 0, 200, 0)
	a = m.M
	b = m.StepsLeft
	if cw == -61 {
		cV = g2
		goto r
	}
	if 18446744073709547521 <= uint64(cw) {
		goto iO
	}
	if guarded && uint64(cw+200) >= m.MaxMem || !guarded && uint64(cw+200)|(m.MemSize.Load()-uint64(cw+200+8)) >= 1<<48 {
		panic(oob{})
	}
	gh = *(*int64)(unsafe.Add(a, uint64(cw+200)))
	if guarded && uint64(gh) >= m.MaxMem || !guarded && uint64(gh)|(m.MemSize.Load()-uint64(gh+1)) >= 1<<48 {
		panic(oob{})
	}
	yL = int32(*(*uint8)(unsafe.Add(a, uint64(gh))))
	m.StepsLeft = b - 1
	Fn11538(m, cw)
	a = m.M
	b = m.StepsLeft
	cV = yL
r:
	m.G0 = p - -64
	if cV != 0 {
		fq = cV
		goto aD
	}
	goto ff
cz:
	*(*uint8)(unsafe.Add(a, uint64(p)+59)) = uint8(pJ)
	*(*uint8)(unsafe.Add(a, uint64(p)+58)) = uint8(pI)
	m.StepsLeft = b - 1
	cx = Fn15397(m, l0, 8308, 2, a3+-6, 0, 200, 0)
	a = m.M
	b = m.StepsLeft
	if cx == -61 {
		cV = g2
		goto r
	}
	if 18446744073709547521 <= uint64(cx) {
		goto iP
	}
	if guarded && uint64(cx+200) >= m.MaxMem || !guarded && uint64(cx+200)|(m.MemSize.Load()-uint64(cx+200+8)) >= 1<<48 {
		panic(oob{})
	}
	gi = *(*int64)(unsafe.Add(a, uint64(cx+200)))
	if guarded && uint64(gi) >= m.MaxMem || !guarded && uint64(gi)|(m.MemSize.Load()-uint64(gi+1)) >= 1<<48 {
		panic(oob{})
	}
	yM = int32(*(*uint8)(unsafe.Add(a, uint64(gi))))
	m.StepsLeft = b - 1
	Fn11538(m, cx)
	a = m.M
	b = m.StepsLeft
	cV = yM
	goto r
iO:
	if l0 == 0 {
		goto iQ
	}
	t9 = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	ld = t9
iR:
	if guarded && uint64(a3+-16) >= m.MaxMem || !guarded && uint64(a3+-16)|(m.MemSize.Load()-uint64(a3+-16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a3+-16))) = cw
	*(*int32)(unsafe.Add(a, uint64(p)+40)) = 8343
	*(*int64)(unsafe.Add(a, uint64(p)+32)) = ld
	m.StepsLeft = b - 1
	Fn15361(m, 999515, a3+-32)
	a = m.M
	b = m.StepsLeft
	cV = base.I32_wrap_i64(cw)
	goto r
iQ:
	ld = 999547
	goto iR
iP:
	if l0 == 0 {
		goto iS
	}
	ua = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	le = ua
iT:
	if guarded && uint64(a3+-48) >= m.MaxMem || !guarded && uint64(a3+-48)|(m.MemSize.Load()-uint64(a3+-48+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a3+-48))) = cx
	*(*int32)(unsafe.Add(a, uint64(p)+8)) = 8308
	*(*int64)(unsafe.Add(a, uint64(p))) = le
	m.StepsLeft = b - 1
	Fn15361(m, 999515, p)
	a = m.M
	b = m.StepsLeft
	cV = base.I32_wrap_i64(cx)
	goto r
iS:
	le = 999547
	goto iT
bU:
	*(*uint8)(unsafe.Add(a, uint64(q)+59)) = uint8(pM)
	*(*uint8)(unsafe.Add(a, uint64(q)+58)) = uint8(pL)
	m.StepsLeft = b - 1
	cz = Fn15397(m, l0, 8308, 2, a4+-6, 0, 200, 0)
	a = m.M
	b = m.StepsLeft
	if cz == -61 {
		dh = g3
		goto o
	}
	if 18446744073709547521 <= uint64(cz) {
		goto iU
	}
	if guarded && uint64(cz+200) >= m.MaxMem || !guarded && uint64(cz+200)|(m.MemSize.Load()-uint64(cz+200+8)) >= 1<<48 {
		panic(oob{})
	}
	gk = *(*int64)(unsafe.Add(a, uint64(cz+200)))
	if guarded && uint64(gk) >= m.MaxMem || !guarded && uint64(gk)|(m.MemSize.Load()-uint64(gk+1)) >= 1<<48 {
		panic(oob{})
	}
	yR = int32(*(*uint8)(unsafe.Add(a, uint64(gk))))
	m.StepsLeft = b - 1
	Fn11538(m, cz)
	a = m.M
	b = m.StepsLeft
	dh = yR
	goto o
fg:
	if l0 == 0 {
		goto iV
	}
	ub = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	lf = ub
iW:
	if guarded && uint64(a4+-16) >= m.MaxMem || !guarded && uint64(a4+-16)|(m.MemSize.Load()-uint64(a4+-16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a4+-16))) = cy
	*(*int32)(unsafe.Add(a, uint64(q)+40)) = 8343
	*(*int64)(unsafe.Add(a, uint64(q)+32)) = lf
	m.StepsLeft = b - 1
	Fn15361(m, 999515, a4+-32)
	a = m.M
	b = m.StepsLeft
	dh = base.I32_wrap_i64(cy)
	goto o
iV:
	lf = 999547
	goto iW
iU:
	if l0 == 0 {
		goto iX
	}
	uc = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	lg = uc
iY:
	if guarded && uint64(a4+-48) >= m.MaxMem || !guarded && uint64(a4+-48)|(m.MemSize.Load()-uint64(a4+-48+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a4+-48))) = cz
	*(*int32)(unsafe.Add(a, uint64(q)+8)) = 8308
	*(*int64)(unsafe.Add(a, uint64(q))) = lg
	m.StepsLeft = b - 1
	Fn15361(m, 999515, q)
	a = m.M
	b = m.StepsLeft
	dh = base.I32_wrap_i64(cz)
	goto o
iX:
	lg = 999547
	goto iY
fh:
	if l0 == 0 {
		goto iZ
	}
	ue = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	li = ue
i0:
	eC = 16
	if guarded && uint64(a5+eC) >= m.MaxMem || !guarded && uint64(a5+eC)|(m.MemSize.Load()-uint64(a5+eC+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a5+eC))) = b8
	if guarded && uint64(a5) >= m.MaxMem || !guarded && uint64(a5)|(m.MemSize.Load()-uint64(a5+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(a5)+8)) = 8355
	*(*int64)(unsafe.Add(a, uint64(a5))) = li
	uf = m.G0
	lj = 32
	aq = uf - lj
	m.G0 = aq
	if guarded && uint64(aq) >= m.MaxMem || !guarded && uint64(aq)|(m.MemSize.Load()-uint64(aq+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aq)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(aq)+8)) = a5
	*(*int64)(unsafe.Add(a, uint64(aq))) = aq + eC
	if !guarded && uint64(aq)|(m.MemSize.Load()-uint64(aq+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aq)+24)) = aq + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, aq)
	a = m.M
	b = m.StepsLeft
	m.G0 = aq + lj
	fr = base.I32_wrap_i64(b8)
	goto aE
iZ:
	li = 999547
	goto i0
aF:
	goto fi
bV:
	m.StepsLeft = b - 1
	Fn11545(m, b8)
	a = m.M
	b = m.StepsLeft
	goto aF
fj:
	pS = pR
	goto fk
fl:
	il = pT
	goto fm
fn:
	pW = pU
	goto fo
fp:
	pX = 3200
	goto fq
fr:
	if l0 == 0 {
		goto i1
	}
	uh = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	lk = uh
i2:
	ll = 16
	*(*int64)(unsafe.Add(a, uint64(t+ll))) = b9
	*(*int32)(unsafe.Add(a, uint64(t)+8)) = 8354
	*(*int64)(unsafe.Add(a, uint64(t))) = lk
	ui = m.G0
	lm = 32
	ar = ui - lm
	m.G0 = ar
	if guarded && uint64(ar) >= m.MaxMem || !guarded && uint64(ar)|(m.MemSize.Load()-uint64(ar+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ar)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(ar)+8)) = t
	*(*int64)(unsafe.Add(a, uint64(ar))) = ar + ll
	if !guarded && uint64(ar)|(m.MemSize.Load()-uint64(ar+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ar)+24)) = ar + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, ar)
	a = m.M
	b = m.StepsLeft
	m.G0 = ar + lm
	g4 = base.I32_wrap_i64(b9)
	goto aG
i1:
	lk = 999547
	goto i2
aH:
	goto fs
bW:
	m.StepsLeft = b - 1
	Fn11545(m, b9)
	a = m.M
	b = m.StepsLeft
	goto aH
ft:
	if l0 == 0 {
		goto i3
	}
	ul = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	ln = ul
i4:
	lo = 16
	*(*int64)(unsafe.Add(a, uint64(u+lo))) = ca
	*(*int32)(unsafe.Add(a, uint64(u)+8)) = 3090
	*(*int64)(unsafe.Add(a, uint64(u))) = ln
	um = m.G0
	lp = 32
	as = um - lp
	m.G0 = as
	if guarded && uint64(as) >= m.MaxMem || !guarded && uint64(as)|(m.MemSize.Load()-uint64(as+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(as)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(as)+8)) = u
	*(*int64)(unsafe.Add(a, uint64(as))) = as + lo
	if !guarded && uint64(as)|(m.MemSize.Load()-uint64(as+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(as)+24)) = as + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, as)
	a = m.M
	b = m.StepsLeft
	m.G0 = as + lp
	di = base.I32_wrap_i64(ca)
	goto D
i3:
	ln = 999547
	goto i4
aI:
	goto fu
bX:
	m.StepsLeft = b - 1
	Fn11545(m, ca)
	a = m.M
	b = m.StepsLeft
	goto aI
fv:
	y3 = 10432
	*(*uint16)(unsafe.Add(a, uint64(at)+25)) = uint16(y3)
	io = 40
	goto fw
fx:
	p5 = io | 23
	*(*uint8)(unsafe.Add(a, uint64(at)+26)) = uint8(p5)
	p6 = p5
	p7 = 1
	goto fy
i5:
	if p7 != 0 {
		goto fB
	}
	dj = 0
	goto E
fz:
	y5 = int32(*(*uint8)(unsafe.Add(a, uint64(l0+668))))
	if y5&16 == 0 {
		goto i5
	}
	goto fA
fC:
	if l0 == 0 {
		goto i6
	}
	uo = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	lq = uo
i7:
	lr = 16
	*(*int64)(unsafe.Add(a, uint64(at+lr))) = cb
	*(*int32)(unsafe.Add(a, uint64(at)+8)) = 3171
	*(*int64)(unsafe.Add(a, uint64(at))) = lq
	up = m.G0
	ls = 32
	au = up - ls
	m.G0 = au
	if guarded && uint64(au) >= m.MaxMem || !guarded && uint64(au)|(m.MemSize.Load()-uint64(au+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(au)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(au)+8)) = at
	*(*int64)(unsafe.Add(a, uint64(au))) = au + lr
	if !guarded && uint64(au)|(m.MemSize.Load()-uint64(au+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(au)+24)) = au + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, au)
	a = m.M
	b = m.StepsLeft
	m.G0 = au + ls
	dj = base.I32_wrap_i64(cb)
	goto E
i6:
	lq = 999547
	goto i7
aJ:
	goto fD
bY:
	m.StepsLeft = b - 1
	Fn11545(m, cb)
	a = m.M
	b = m.StepsLeft
	goto aJ
fE:
	uq = m.G0
	i = uq - 32
	m.G0 = i
	qb = 0
	lt = 0
	m.StepsLeft = b - 1
	e = Fn15397(m, l0, 4109, qb, lt, qb, 200, lt)
	a = m.M
	b = m.StepsLeft
	if 18446744073709547521 <= uint64(e) {
		goto i8
	}
	qc = 0
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+31)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(i)+27)) = qc
	*(*int32)(unsafe.Add(a, uint64(i)+24)) = qc
	if guarded && uint64(e+112) >= m.MaxMem || !guarded && uint64(e+112)|(m.MemSize.Load()-uint64(e+112+4)) >= 1<<48 {
		panic(oob{})
	}
	za = *(*int32)(unsafe.Add(a, uint64(e+112)))
	if uint32(za) < 3 {
		goto g
	}
	if !guarded && uint64(e+200)|(m.MemSize.Load()-uint64(e+200+8)) >= 1<<48 {
		panic(oob{})
	}
	gq = *(*int64)(unsafe.Add(a, uint64(e+200)))
	if guarded && uint64(gq) >= m.MaxMem || !guarded && uint64(gq)|(m.MemSize.Load()-uint64(gq+1)) >= 1<<48 {
		panic(oob{})
	}
	zb = int32(*(*uint8)(unsafe.Add(a, uint64(gq))))
	if zb != 0 {
		goto g
	}
	ip = 1
	ut = m.G0
	a6 = ut - 32
	m.G0 = a6
	lw = e + 112
	qd = *(*int32)(unsafe.Add(a, uint64(lw)))
	if uint32(qd) < uint32(ip) {
		goto i9
	}
	qe = qd - ip
	*(*int32)(unsafe.Add(a, uint64(lw))) = qe
	zc = *(*int32)(unsafe.Add(a, uint64(e+116)))
	if uint32(qe) < uint32(zc) {
		goto ja
	}
	lx = e + 200
	uu = *(*int64)(unsafe.Add(a, uint64(lx)))
	*(*int64)(unsafe.Add(a, uint64(lx))) = uu + base.I64_extend_i32_u(ip)
jb:
	m.G0 = a6 + 32
	hk = 1
	uv = m.G0
	a7 = uv - 32
	m.G0 = a7
	ly = e + 112
	qf = *(*int32)(unsafe.Add(a, uint64(ly)))
	if uint64(hk) <= uint64(base.I64_extend_i32_u(qf)) {
		goto jc
	}
	cA = 0
jd:
	m.G0 = a7 + 32
	if cA == 0 {
		goto g
	}
	uw = int64(*(*uint32)(unsafe.Add(a, uint64(e+112))))
	if guarded && uint64(cA) >= m.MaxMem || !guarded && uint64(cA)|(m.MemSize.Load()-uint64(cA+1)) >= 1<<48 {
		panic(oob{})
	}
	qh = int32(*(*uint8)(unsafe.Add(a, uint64(cA))))
	if uint64(uw) < uint64(base.I64_extend_i32_u(qh)&255<<1) {
		goto g
	}
	qi = 0
	*(*int32)(unsafe.Add(a, uint64(i)+27)) = qi
	*(*int32)(unsafe.Add(a, uint64(i)+24)) = qi
	if qh != 0 {
		goto je
	}
	g6 = 0
jf:
	ux = m.G0
	a8 = ux - 32
	m.G0 = a8
	lD = e + 112
	qk = *(*int32)(unsafe.Add(a, uint64(lD)))
	if uint32(qk) < uint32(g6) {
		goto jg
	}
	ql = qk - g6
	*(*int32)(unsafe.Add(a, uint64(lD))) = ql
	zg = *(*int32)(unsafe.Add(a, uint64(e+116)))
	if uint32(ql) < uint32(zg) {
		goto jh
	}
	lE = e + 200
	uy = *(*int64)(unsafe.Add(a, uint64(lE)))
	*(*int64)(unsafe.Add(a, uint64(lE))) = uy + base.I64_extend_i32_u(g6)
ji:
	m.G0 = a8 + 32
	hl = 1
	uz = m.G0
	a9 = uz - 32
	m.G0 = a9
	lF = e + 112
	qm = *(*int32)(unsafe.Add(a, uint64(lF)))
	if uint64(hl) <= uint64(base.I64_extend_i32_u(qm)) {
		goto jj
	}
	cG = 0
jk:
	m.G0 = a9 + 32
	if cG == 0 {
		goto g
	}
	uA = int64(*(*uint32)(unsafe.Add(a, uint64(e+112))))
	if guarded && uint64(cG) >= m.MaxMem || !guarded && uint64(cG)|(m.MemSize.Load()-uint64(cG+1)) >= 1<<48 {
		panic(oob{})
	}
	qo = int32(*(*uint8)(unsafe.Add(a, uint64(cG))))
	if uint64(uA) < uint64(base.I64_extend_i32_u(qo)&255*5) {
		goto g
	}
	if qo == 0 {
		goto g
	}
	aw = cG + 5
	lI = 0
jl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zi = 255
	*(*uint8)(unsafe.Add(a, uint64(i)+24)) = uint8(zi)
	if guarded && uint64(aw-4) >= m.MaxMem || !guarded && uint64(aw-4)|(m.MemSize.Load()-uint64(aw-4+2)) >= 1<<48 {
		panic(oob{})
	}
	zj = int32(*(*uint16)(unsafe.Add(a, uint64(aw-4))))
	*(*uint16)(unsafe.Add(a, uint64(i)+25)) = uint16(zj)
	if guarded && uint64(aw-2) >= m.MaxMem || !guarded && uint64(aw-2)|(m.MemSize.Load()-uint64(aw-2+2)) >= 1<<48 {
		panic(oob{})
	}
	zk = int32(*(*uint16)(unsafe.Add(a, uint64(aw-2))))
	*(*uint16)(unsafe.Add(a, uint64(i)+27)) = uint16(zk)
	if guarded && uint64(aw) >= m.MaxMem || !guarded && uint64(aw)|(m.MemSize.Load()-uint64(aw+1)) >= 1<<48 {
		panic(oob{})
	}
	zl = int32(*(*uint8)(unsafe.Add(a, uint64(aw))))
	m.StepsLeft = b - 1
	Fn15389(m, l0, zl, i+24)
	a = m.M
	b = m.StepsLeft
	lJ = lI + 1
	uB = int64(*(*uint8)(unsafe.Add(a, uint64(cG))))
	if uint64(lJ) < uint64(uB) {
		aw = aw + 5
		lI = lJ
		goto jl
	}
g:
	if e == 0 {
		goto bc
	}
	eH = e + 212
	if !guarded && uint64(eH)|(m.MemSize.Load()-uint64(eH+4)) >= 1<<48 {
		panic(oob{})
	}
	zm = *(*int32)(unsafe.Add(a, uint64(eH)))
	if zm == 1 {
		goto cA
	}
	qp = 1
	qq = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(eH))), base.Ui32(qp)))
	if qq == qp {
		goto cA
	}
	if 0 < qq {
		goto bc
	}
	m.StepsLeft = b - 1
	Fn8312(m, eH, 3)
	a = m.M
	b = m.StepsLeft
cB:
	m.G0 = i + 32
	goto bZ
i8:
	if l0 == 0 {
		goto jm
	}
	ur = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	lu = ur
jn:
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(i)+8)) = e
	*(*int64)(unsafe.Add(a, uint64(i))) = lu
	us = m.G0
	lv = 32
	av = us - lv
	m.G0 = av
	if guarded && uint64(av) >= m.MaxMem || !guarded && uint64(av)|(m.MemSize.Load()-uint64(av+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(av)+16)) = 999416
	*(*int64)(unsafe.Add(a, uint64(av)+8)) = i
	*(*int64)(unsafe.Add(a, uint64(av))) = av + 16
	if !guarded && uint64(av)|(m.MemSize.Load()-uint64(av+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(av)+24)) = av + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, av)
	a = m.M
	b = m.StepsLeft
	m.G0 = av + lv
	goto cB
jm:
	lu = 999465
	goto jn
ja:
	if guarded && uint64(a6+16) >= m.MaxMem || !guarded && uint64(a6+16)|(m.MemSize.Load()-uint64(a6+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a6+16))) = 823193
	if guarded && uint64(a6) >= m.MaxMem || !guarded && uint64(a6)|(m.MemSize.Load()-uint64(a6+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(a6)+8)) = 2831
	*(*int64)(unsafe.Add(a, uint64(a6))) = 822992
	m.StepsLeft = b - 1
	Fn1400(m, 819320, a6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn319(m, 819358, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i9:
	goto jb
jo:
	if guarded && uint64(a7+16) >= m.MaxMem || !guarded && uint64(a7+16)|(m.MemSize.Load()-uint64(a7+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a7+16))) = 823193
	if guarded && uint64(a7) >= m.MaxMem || !guarded && uint64(a7)|(m.MemSize.Load()-uint64(a7+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(a7)+8)) = 2831
	*(*int64)(unsafe.Add(a, uint64(a7))) = 822992
	m.StepsLeft = b - 1
	Fn1400(m, 819320, a7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn319(m, 819358, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jc:
	qg = qf - base.I32_wrap_i64(hk)
	*(*int32)(unsafe.Add(a, uint64(ly))) = qg
	zd = *(*int32)(unsafe.Add(a, uint64(e+116)))
	if uint32(qg) < uint32(zd) {
		goto jo
	}
	lz = e + 200
	lA = *(*int64)(unsafe.Add(a, uint64(lz)))
	*(*int64)(unsafe.Add(a, uint64(lz))) = lA + hk
	cA = lA
	goto jd
je:
	if guarded {
		if uint64(cA+2)+uint64(_consts[61]) >= m.MaxMem {
			panic(oob{})
		}
	}
	cB = cA + 2
	lB = ix
jp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = 1
	if !guarded && uint64(cB-gr)|(m.MemSize.Load()-uint64(cB-gr+1)) >= 1<<48 {
		panic(oob{})
	}
	ze = int32(*(*uint8)(unsafe.Add(a, uint64(cB-gr))))
	*(*uint8)(unsafe.Add(a, uint64(i)+24)) = uint8(ze)
	if guarded && uint64(cB) >= m.MaxMem || !guarded && uint64(cB)|(m.MemSize.Load()-uint64(cB+1)) >= 1<<48 {
		panic(oob{})
	}
	zf = int32(*(*uint8)(unsafe.Add(a, uint64(cB))))
	m.StepsLeft = b - 1
	Fn15389(m, l0, zf, i+24)
	a = m.M
	b = m.StepsLeft
	lC = lB + gr
	qj = int32(*(*uint8)(unsafe.Add(a, uint64(cA))))
	if uint64(lC) < uint64(base.I64_extend_i32_u(qj)) {
		cB = cB + 2
		lB = lC
		goto jp
	}
	g6 = qj << 1
	goto jf
jh:
	if guarded && uint64(a8+16) >= m.MaxMem || !guarded && uint64(a8+16)|(m.MemSize.Load()-uint64(a8+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a8+16))) = 823193
	if guarded && uint64(a8) >= m.MaxMem || !guarded && uint64(a8)|(m.MemSize.Load()-uint64(a8+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(a8)+8)) = 2831
	*(*int64)(unsafe.Add(a, uint64(a8))) = 822992
	m.StepsLeft = b - 1
	Fn1400(m, 819320, a8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn319(m, 819358, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jg:
	goto ji
jq:
	if guarded && uint64(a9+16) >= m.MaxMem || !guarded && uint64(a9+16)|(m.MemSize.Load()-uint64(a9+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a9+16))) = 823193
	if guarded && uint64(a9) >= m.MaxMem || !guarded && uint64(a9)|(m.MemSize.Load()-uint64(a9+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(a9)+8)) = 2831
	*(*int64)(unsafe.Add(a, uint64(a9))) = 822992
	m.StepsLeft = b - 1
	Fn1400(m, 819320, a9)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn319(m, 819358, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jj:
	qn = qm - base.I32_wrap_i64(hl)
	*(*int32)(unsafe.Add(a, uint64(lF))) = qn
	zh = *(*int32)(unsafe.Add(a, uint64(e+116)))
	if uint32(qn) < uint32(zh) {
		goto jq
	}
	lG = e + 200
	lH = *(*int64)(unsafe.Add(a, uint64(lG)))
	*(*int64)(unsafe.Add(a, uint64(lG))) = lH + hl
	cG = lH
	goto jk
bc:
	goto cB
cA:
	m.StepsLeft = b - 1
	Fn11545(m, e)
	a = m.M
	b = m.StepsLeft
	goto bc
fF:
	if l0 == 0 {
		goto jr
	}
	uD = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	lK = uD
js:
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g)+8)) = f
	*(*int64)(unsafe.Add(a, uint64(g))) = lK
	uE = m.G0
	lL = 32
	ax = uE - lL
	m.G0 = ax
	if guarded && uint64(ax) >= m.MaxMem || !guarded && uint64(ax)|(m.MemSize.Load()-uint64(ax+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ax)+16)) = 999416
	*(*int64)(unsafe.Add(a, uint64(ax)+8)) = g
	*(*int64)(unsafe.Add(a, uint64(ax))) = ax + 16
	if !guarded && uint64(ax)|(m.MemSize.Load()-uint64(ax+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ax)+24)) = ax + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, ax)
	a = m.M
	b = m.StepsLeft
	m.G0 = ax + lL
	goto b1
jr:
	lK = 999465
	goto js
fH:
	if guarded && uint64(ba+16) >= m.MaxMem || !guarded && uint64(ba+16)|(m.MemSize.Load()-uint64(ba+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ba+16))) = 823193
	if guarded && uint64(ba) >= m.MaxMem || !guarded && uint64(ba)|(m.MemSize.Load()-uint64(ba+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(ba)+8)) = 2831
	*(*int64)(unsafe.Add(a, uint64(ba))) = 822992
	m.StepsLeft = b - 1
	Fn1400(m, 819320, ba)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn319(m, 819358, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fG:
	goto fI
jt:
	if guarded && uint64(bb+16) >= m.MaxMem || !guarded && uint64(bb+16)|(m.MemSize.Load()-uint64(bb+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bb+16))) = 823193
	if guarded && uint64(bb) >= m.MaxMem || !guarded && uint64(bb)|(m.MemSize.Load()-uint64(bb+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(bb)+8)) = 2831
	*(*int64)(unsafe.Add(a, uint64(bb))) = 822992
	m.StepsLeft = b - 1
	Fn1400(m, 819320, bb)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn319(m, 819358, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fJ:
	qv = qu - base.I32_wrap_i64(hn)
	*(*int32)(unsafe.Add(a, uint64(lO))) = qv
	zr = *(*int32)(unsafe.Add(a, uint64(f+116)))
	if uint32(qv) < uint32(zr) {
		goto jt
	}
	lP = f + 200
	lQ = *(*int64)(unsafe.Add(a, uint64(lP)))
	*(*int64)(unsafe.Add(a, uint64(lP))) = lQ + hn
	cc = lQ
	goto fK
fL:
	if guarded {
		if uint64(cc)+1 >= m.MaxMem {
			panic(oob{})
		}
	}
	eI = hm
ju:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gt = 1
	if !guarded && uint64(eI+cc+gt)|(m.MemSize.Load()-uint64(eI+cc+gt+1)) >= 1<<48 {
		panic(oob{})
	}
	zt = int32(*(*uint8)(unsafe.Add(a, uint64(eI+cc+gt))))
	zu = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+30)) = uint8(zu)
	*(*uint8)(unsafe.Add(a, uint64(g)+24)) = uint8(zt)
	m.StepsLeft = b - 1
	Fn15389(m, l0, 3, g+24)
	a = m.M
	b = m.StepsLeft
	lR = eI + gt
	qy = int32(*(*uint8)(unsafe.Add(a, uint64(cc))))
	if uint64(lR) < uint64(base.I64_extend_i32_u(qy)) {
		eI = lR
		goto ju
	}
	g7 = qy
	goto fM
fO:
	if guarded && uint64(bc+16) >= m.MaxMem || !guarded && uint64(bc+16)|(m.MemSize.Load()-uint64(bc+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bc+16))) = 823193
	if guarded && uint64(bc) >= m.MaxMem || !guarded && uint64(bc)|(m.MemSize.Load()-uint64(bc+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(bc)+8)) = 2831
	*(*int64)(unsafe.Add(a, uint64(bc))) = 822992
	m.StepsLeft = b - 1
	Fn1400(m, 819320, bc)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn319(m, 819358, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fN:
	goto fP
jv:
	if guarded && uint64(bd+16) >= m.MaxMem || !guarded && uint64(bd+16)|(m.MemSize.Load()-uint64(bd+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bd+16))) = 823193
	if guarded && uint64(bd) >= m.MaxMem || !guarded && uint64(bd)|(m.MemSize.Load()-uint64(bd+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(bd)+8)) = 2831
	*(*int64)(unsafe.Add(a, uint64(bd))) = 822992
	m.StepsLeft = b - 1
	Fn1400(m, 819320, bd)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn319(m, 819358, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fQ:
	qC = qB - base.I32_wrap_i64(ho)
	*(*int32)(unsafe.Add(a, uint64(lU))) = qC
	zw = *(*int32)(unsafe.Add(a, uint64(f+116)))
	if uint32(qC) < uint32(zw) {
		goto jv
	}
	lV = f + 200
	lW = *(*int64)(unsafe.Add(a, uint64(lV)))
	*(*int64)(unsafe.Add(a, uint64(lV))) = lW + ho
	cH = lW
	goto fR
aK:
	goto b1
b0:
	m.StepsLeft = b - 1
	Fn11545(m, f)
	a = m.M
	b = m.StepsLeft
	goto aK
fT:
	if l0 == 0 {
		goto jw
	}
	uN = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	l1 = uN
jx:
	if guarded && uint64(c+48) >= m.MaxMem || !guarded && uint64(c+48)|(m.MemSize.Load()-uint64(c+48+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+48))) = cd
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+44)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+40)) = 4108
	*(*int64)(unsafe.Add(a, uint64(c)+32)) = l1
	hp = 32
	uO = m.G0
	ay = uO - hp
	m.G0 = ay
	if guarded && uint64(ay) >= m.MaxMem || !guarded && uint64(ay)|(m.MemSize.Load()-uint64(ay+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ay)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(ay)+8)) = c + hp
	*(*int64)(unsafe.Add(a, uint64(ay))) = ay + 16
	if !guarded && uint64(ay)|(m.MemSize.Load()-uint64(ay+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ay)+24)) = ay + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, ay)
	a = m.M
	b = m.StepsLeft
	m.G0 = ay + hp
	is = base.I32_wrap_i64(cd)
	goto fV
jw:
	l1 = 999547
	goto jx
aL:
	goto fU
b3:
	m.StepsLeft = b - 1
	Fn11545(m, cd)
	a = m.M
	b = m.StepsLeft
	goto aL
fW:
	if l0 == 0 {
		goto jy
	}
	uQ = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	l3 = uQ
jz:
	eL = 16
	if guarded && uint64(c+eL) >= m.MaxMem || !guarded && uint64(c+eL)|(m.MemSize.Load()-uint64(c+eL+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+eL))) = ce
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+8)) = 5132
	*(*int64)(unsafe.Add(a, uint64(c))) = l3
	uR = m.G0
	l4 = 32
	az = uR - l4
	m.G0 = az
	if guarded && uint64(az) >= m.MaxMem || !guarded && uint64(az)|(m.MemSize.Load()-uint64(az+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(az)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(az)+8)) = c
	*(*int64)(unsafe.Add(a, uint64(az))) = az + eL
	if !guarded && uint64(az)|(m.MemSize.Load()-uint64(az+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(az)+24)) = az + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, az)
	a = m.M
	b = m.StepsLeft
	m.G0 = az + l4
	it = base.I32_wrap_i64(ce)
	goto fY
jy:
	l3 = 999547
	goto jz
aN:
	goto fX
b4:
	m.StepsLeft = b - 1
	Fn11545(m, ce)
	a = m.M
	b = m.StepsLeft
	goto aN
fZ:
	if l0 == 0 {
		goto jA
	}
	uT = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	l6 = uT
jB:
	eN = 16
	if guarded && uint64(be+eN) >= m.MaxMem || !guarded && uint64(be+eN)|(m.MemSize.Load()-uint64(be+eN+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(be+eN))) = cf
	if guarded && uint64(be) >= m.MaxMem || !guarded && uint64(be)|(m.MemSize.Load()-uint64(be+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(be)+8)) = 3191
	*(*int64)(unsafe.Add(a, uint64(be))) = l6
	uU = m.G0
	l7 = 32
	aA = uU - l7
	m.G0 = aA
	if guarded && uint64(aA) >= m.MaxMem || !guarded && uint64(aA)|(m.MemSize.Load()-uint64(aA+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aA)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(aA)+8)) = be
	*(*int64)(unsafe.Add(a, uint64(aA))) = aA + eN
	if !guarded && uint64(aA)|(m.MemSize.Load()-uint64(aA+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aA)+24)) = aA + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, aA)
	a = m.M
	b = m.StepsLeft
	m.G0 = aA + l7
	ft = base.I32_wrap_i64(cf)
	goto aO
jA:
	l6 = 999547
	goto jB
aP:
	goto f0
b5:
	m.StepsLeft = b - 1
	Fn11545(m, cf)
	a = m.M
	b = m.StepsLeft
	goto aP
f1:
	if l0 == 0 {
		goto jC
	}
	uY = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	l8 = uY
jD:
	l9 = 16
	*(*int64)(unsafe.Add(a, uint64(cg+l9))) = ch
	*(*int32)(unsafe.Add(a, uint64(cg)+8)) = 3194
	*(*int64)(unsafe.Add(a, uint64(cg))) = l8
	uZ = m.G0
	ma = 32
	aB = uZ - ma
	m.G0 = aB
	if guarded && uint64(aB) >= m.MaxMem || !guarded && uint64(aB)|(m.MemSize.Load()-uint64(aB+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aB)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(aB)+8)) = cg
	*(*int64)(unsafe.Add(a, uint64(aB))) = aB + l9
	if !guarded && uint64(aB)|(m.MemSize.Load()-uint64(aB+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aB)+24)) = aB + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, aB)
	a = m.M
	b = m.StepsLeft
	m.G0 = aB + ma
	cW = base.I32_wrap_i64(ch)
	goto p
jC:
	l8 = 999547
	goto jD
aQ:
	goto f2
b6:
	m.StepsLeft = b - 1
	Fn11545(m, ch)
	a = m.M
	b = m.StepsLeft
	goto aQ
f3:
	if l0 == 0 {
		goto jE
	}
	u3 = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	mb = u3
jF:
	mc = 16
	*(*int64)(unsafe.Add(a, uint64(ci+mc))) = cj
	*(*int32)(unsafe.Add(a, uint64(ci)+8)) = 3163
	*(*int64)(unsafe.Add(a, uint64(ci))) = mb
	u4 = m.G0
	md = 32
	aC = u4 - md
	m.G0 = aC
	if guarded && uint64(aC) >= m.MaxMem || !guarded && uint64(aC)|(m.MemSize.Load()-uint64(aC+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aC)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(aC)+8)) = ci
	*(*int64)(unsafe.Add(a, uint64(aC))) = aC + mc
	if !guarded && uint64(aC)|(m.MemSize.Load()-uint64(aC+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aC)+24)) = aC + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, aC)
	a = m.M
	b = m.StepsLeft
	m.G0 = aC + md
	cK = base.I32_wrap_i64(cj)
	goto h
jE:
	mb = 999547
	goto jF
aR:
	goto f4
b7:
	m.StepsLeft = b - 1
	Fn11545(m, cj)
	a = m.M
	b = m.StepsLeft
	goto aR
f6:
	if l0 == 0 {
		goto jG
	}
	u6 = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	me = u6
jH:
	mf = 16
	*(*int64)(unsafe.Add(a, uint64(ck+mf))) = cl
	*(*int32)(unsafe.Add(a, uint64(ck)+8)) = 8228
	*(*int64)(unsafe.Add(a, uint64(ck))) = me
	u7 = m.G0
	mg = 32
	aD = u7 - mg
	m.G0 = aD
	if guarded && uint64(aD) >= m.MaxMem || !guarded && uint64(aD)|(m.MemSize.Load()-uint64(aD+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aD)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(aD)+8)) = ck
	*(*int64)(unsafe.Add(a, uint64(aD))) = aD + mf
	if !guarded && uint64(aD)|(m.MemSize.Load()-uint64(aD+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aD)+24)) = aD + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, aD)
	a = m.M
	b = m.StepsLeft
	m.G0 = aD + mg
	fu = base.I32_wrap_i64(cl)
	goto aS
jG:
	me = 999547
	goto jH
aT:
	goto f7
b8:
	m.StepsLeft = b - 1
	Fn11545(m, cl)
	a = m.M
	b = m.StepsLeft
	goto aT
f8:
	z0 = 257
	*(*uint16)(unsafe.Add(a, uint64(l0+1248))) = uint16(z0)
	g9 = qW
	goto aU
f9:
	z2 = 771
	*(*uint16)(unsafe.Add(a, uint64(r)+30)) = uint16(z2)
	iw = 7
	goto ga
gb:
	if l0 == 0 {
		goto jI
	}
	va = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	mh = va
jJ:
	mi = 16
	*(*int64)(unsafe.Add(a, uint64(r+mi))) = cm
	*(*int32)(unsafe.Add(a, uint64(r)+8)) = 8241
	*(*int64)(unsafe.Add(a, uint64(r))) = mh
	vb = m.G0
	mj = 32
	aE = vb - mj
	m.G0 = aE
	if guarded && uint64(aE) >= m.MaxMem || !guarded && uint64(aE)|(m.MemSize.Load()-uint64(aE+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aE)+16)) = 999515
	*(*int64)(unsafe.Add(a, uint64(aE)+8)) = r
	*(*int64)(unsafe.Add(a, uint64(aE))) = aE + mi
	if !guarded && uint64(aE)|(m.MemSize.Load()-uint64(aE+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aE)+24)) = aE + 8
	m.StepsLeft = b - 1
	Fn1400(m, 998675, aE)
	a = m.M
	b = m.StepsLeft
	m.G0 = aE + mj
	g9 = base.I32_wrap_i64(cm)
	goto aU
jI:
	mh = 999547
	goto jJ
aV:
	goto gc
ca:
	m.StepsLeft = b - 1
	Fn11545(m, cm)
	a = m.M
	b = m.StepsLeft
	goto aV
gd:
	vd = *(*int64)(unsafe.Add(a, uint64(hq)))
	if vd&2 == 0 {
		goto gf
	}
	goto ge
gg:
	mp = l0 + 3392
	if mp == 0 {
		goto jK
	}
	m.StepsLeft = b - 1
	vj = Fn15753(m, mp)
	a = m.M
	b = m.StepsLeft
jK:
	mq = 0
	vk = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(mn))), base.Ui64(int64(16777216))))
	vl = m.G1
	vm = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(bg))), base.Ui64(mq), base.Ui64(vl)))
	if vm != mq {
		goto jL
	}
jM:
	z7 = 1
	hr = l0 + 4624
	mr = *(*int64)(unsafe.Add(a, uint64(hr)))
	if mr != hr {
		goto jN
	}
jO:
	vn = 0
	mt = m.G1
	vo = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(bg))), base.Ui64(mt), base.Ui64(vn)))
	if vo != mt {
		goto jP
	}
jQ:
	vp = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(mo))), base.Ui64(int64(1))))
	m.StepsLeft = b - 1
	Fn15207(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	fv = 0
	vq = *(*int64)(unsafe.Add(a, uint64(mn)))
	if base.I32_wrap_i64(vq)&1 != 0 {
		bf = fv
		goto c
	}
	mu = l0 + 3856
	vr = *(*int64)(unsafe.Add(a, uint64(mu)))
	if vr&2 != 0 {
		bf = fv
		goto c
	}
	vs = *(*int64)(unsafe.Add(a, uint64(mu)))
	if vs&4096 != 0 {
		bf = fv
		goto c
	}
	mv = l0 + 3856
	vt = *(*int64)(unsafe.Add(a, uint64(mv)))
	if vt&8192 != 0 {
		bf = fv
		goto c
	}
	vu = *(*int64)(unsafe.Add(a, uint64(mv)))
	if vu&64 == 0 {
		bf = fv
		goto c
	}
	m.StepsLeft = b - 1
	q2 = Fn15464(m, l0)
	a = m.M
	b = m.StepsLeft
	vv = m.G0
	n = vv - 32
	m.G0 = n
	ha = 0
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+21)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(n)+17)) = ha
	*(*uint8)(unsafe.Add(a, uint64(n)+16)) = uint8(ha)
	*(*int64)(unsafe.Add(a, uint64(n)+8)) = l0
	*(*int64)(unsafe.Add(a, uint64(n))) = 0
	if !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(n)+20)) = ha
	mw = l0 + 48
	m.StepsLeft = b - 1
	Fn1320(m, mw)
	a = m.M
	b = m.StepsLeft
	if q2 == ha {
		goto jR
	}
jS:
	m.StepsLeft = b - 1
	Fn15373(m, 5, l0, 1, 7894, n)
	a = m.M
	b = m.StepsLeft
	vw = *(*int64)(unsafe.Add(a, uint64(n)))
	m.StepsLeft = b - 1
	z9 = Fn14981(m, l0)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(n)+28)) = z9
	q3 = 6
	m.StepsLeft = b - 1
	Aa = Fn15368(m, q3, l0, n+28, 4, q3, vw)
	a = m.M
	b = m.StepsLeft
	ht = *(*int64)(unsafe.Add(a, uint64(n)))
	if ht == 0 {
		goto bd
	}
	eT = ht + 96
	q4 = 1
	if guarded && uint64(eT) >= m.MaxMem || !guarded && uint64(eT)|(m.MemSize.Load()-uint64(eT+4)) >= 1<<48 {
		panic(oob{})
	}
	q5 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(eT))), base.Ui32(q4)))
	if q5 != q4 {
		goto jT
	}
	m.StepsLeft = b - 1
	Fn11470(m, ht)
	a = m.M
	b = m.StepsLeft
bd:
	m.StepsLeft = b - 1
	Fn1323(m, mw)
	a = m.M
	b = m.StepsLeft
	m.G0 = n + 32
	bf = q2
	goto c
jL:
	m.StepsLeft = b - 1
	Fn1321(m, bg)
	a = m.M
	b = m.StepsLeft
	goto jM
jN:
	cC = mr
jU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(cC+814) >= m.MaxMem || !guarded && uint64(cC+814)|(m.MemSize.Load()-uint64(cC+814+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cC+814))) = uint8(z7)
	if guarded && uint64(cC) >= m.MaxMem || !guarded && uint64(cC)|(m.MemSize.Load()-uint64(cC+8)) >= 1<<48 {
		panic(oob{})
	}
	ms = *(*int64)(unsafe.Add(a, uint64(cC)))
	if ms != hr {
		cC = ms
		goto jU
	}
	goto jO
jP:
	m.StepsLeft = b - 1
	Fn1324(m, bg)
	a = m.M
	b = m.StepsLeft
	goto jQ
jR:
	hs = l0 + 3024
	mx = *(*int64)(unsafe.Add(a, uint64(hs)))
	if mx != hs {
		goto jV
	}
jW:
	m.StepsLeft = b - 1
	Fn15458(m, l0)
	a = m.M
	b = m.StepsLeft
	goto jS
jV:
	cn = mx
jX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn14714(m, cn)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(cn - -64) >= m.MaxMem || !guarded && uint64(cn - -64)|(m.MemSize.Load()-uint64(cn - -64 + 4)) >= 1<<48 {
		panic(oob{})
	}
	z8 = *(*int32)(unsafe.Add(a, uint64(cn - -64)))
	switch z8 - 1 {
	case 0:
		goto jY
	case 1, 2:
		my = l0 + 3040
		goto cC
	default:
	}
jZ:
	if guarded && uint64(cn) >= m.MaxMem || !guarded && uint64(cn)|(m.MemSize.Load()-uint64(cn+8)) >= 1<<48 {
		panic(oob{})
	}
	mz = *(*int64)(unsafe.Add(a, uint64(cn)))
	if mz != hs {
		cn = mz
		goto jX
	}
	goto jW
cC:
	m.StepsLeft = b - 1
	Fn14715(m, cn, my)
	a = m.M
	b = m.StepsLeft
	goto jZ
jY:
	my = l0 + 3056
	goto cC
jT:
	if 0 < q5 {
		goto bd
	}
	m.StepsLeft = b - 1
	Fn8312(m, eT, 3)
	a = m.M
	b = m.StepsLeft
	goto bd
gh:
	cD = 8
	mC = l0 + 2184
	eU = *(*int64)(unsafe.Add(a, uint64(mC)))
	eV = *(*int64)(unsafe.Add(a, uint64(j)+8))
	if guarded && uint64(cZ+cD) >= m.MaxMem || !guarded && uint64(cZ+cD)|(m.MemSize.Load()-uint64(cZ+cD+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cZ+cD))) = j + cD
	*(*int64)(unsafe.Add(a, uint64(j)+8)) = cZ
	if guarded && uint64(eU) >= m.MaxMem || !guarded && uint64(eU)|(m.MemSize.Load()-uint64(eU+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(eU))) = eV
	if guarded && uint64(eV+cD) >= m.MaxMem || !guarded && uint64(eV+cD)|(m.MemSize.Load()-uint64(eV+cD+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(eV+cD))) = eU
	*(*int64)(unsafe.Add(a, uint64(mC))) = cP
	mD = l0 + 2192
	Ae = *(*int32)(unsafe.Add(a, uint64(mD)))
	*(*int32)(unsafe.Add(a, uint64(mD))) = 0
	*(*int64)(unsafe.Add(a, uint64(cP))) = cP
	Af = *(*int32)(unsafe.Add(a, uint64(j)+24))
	*(*int32)(unsafe.Add(a, uint64(j)+24)) = Ae + Af
	goto gi
gk:
	cE = 8
	mH = l0 + 2136
	eZ = *(*int64)(unsafe.Add(a, uint64(mH)))
	e0 = *(*int64)(unsafe.Add(a, uint64(k)+8))
	if guarded && uint64(c1+cE) >= m.MaxMem || !guarded && uint64(c1+cE)|(m.MemSize.Load()-uint64(c1+cE+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c1+cE))) = k + cE
	*(*int64)(unsafe.Add(a, uint64(k)+8)) = c1
	if guarded && uint64(eZ) >= m.MaxMem || !guarded && uint64(eZ)|(m.MemSize.Load()-uint64(eZ+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(eZ))) = e0
	if guarded && uint64(e0+cE) >= m.MaxMem || !guarded && uint64(e0+cE)|(m.MemSize.Load()-uint64(e0+cE+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e0+cE))) = eZ
	*(*int64)(unsafe.Add(a, uint64(mH))) = cQ
	mI = l0 + 2144
	Ah = *(*int32)(unsafe.Add(a, uint64(mI)))
	*(*int32)(unsafe.Add(a, uint64(mI))) = 0
	*(*int64)(unsafe.Add(a, uint64(cQ))) = cQ
	Ai = *(*int32)(unsafe.Add(a, uint64(k)+24))
	*(*int32)(unsafe.Add(a, uint64(k)+24)) = Ah + Ai
	goto gl
gn:
	m.StepsLeft = b - 1
	Ak = m.T0[mK].(func(*base.Module, int64) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	goto gp
gq:
	gB = l0 + 1768
	m.StepsLeft = b - 1
	Al = Fn593(m, gB, 3)
	a = m.M
	b = m.StepsLeft
	Am = int32(*(*uint8)(unsafe.Add(a, uint64(gB))))
	if Am&16 == 0 {
		goto be
	}
	gC = m.G1
	if guarded && uint64(gC+8) >= m.MaxMem || !guarded && uint64(gC+8)|(m.MemSize.Load()-uint64(gC+8+4)) >= 1<<48 {
		panic(oob{})
	}
	An = *(*int32)(unsafe.Add(a, uint64(gC+8)))
	if An&251658240 == 0 {
		goto be
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[62]) {
		panic(oob{})
	}
	Ao = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if Ao != 0 {
		goto be
	}
	Ap = 1
	*(*uint8)(unsafe.Add(a, _consts[63])) = uint8(Ap)
	mL = 0
	m.StepsLeft = b - 1
	Fn322(m, 146685, 4587, mL, mL)
	a = m.M
	b = m.StepsLeft
be:
	if !guarded && m.MemSize.Load() < uint64(_consts[64]) {
		panic(oob{})
	}
	Aq = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if Aq != 0 {
		goto j0
	}
j1:
	m.StepsLeft = b - 1
	Fn595(m, gB)
	a = m.M
	b = m.StepsLeft
	hz = *(*int64)(unsafe.Add(a, uint64(hy)))
	if hz == 0 {
		goto bf
	}
	c3 = hz + 212
	if guarded && uint64(c3) >= m.MaxMem || !guarded && uint64(c3)|(m.MemSize.Load()-uint64(c3+4)) >= 1<<48 {
		panic(oob{})
	}
	As = *(*int32)(unsafe.Add(a, uint64(c3)))
	if As == 1 {
		goto cD
	}
	q6 = 1
	q7 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(c3))), base.Ui32(q6)))
	if q7 == q6 {
		goto cD
	}
	if 0 < q7 {
		goto bf
	}
	m.StepsLeft = b - 1
	Fn8312(m, c3, 3)
	a = m.M
	b = m.StepsLeft
j2:
	*(*int64)(unsafe.Add(a, uint64(hy))) = 0
	goto gr
j0:
	m.StepsLeft = b - 1
	Ar = Fn589(m, gB, 1)
	a = m.M
	b = m.StepsLeft
	goto j1
bf:
	goto j2
cD:
	m.StepsLeft = b - 1
	Fn11545(m, hz)
	a = m.M
	b = m.StepsLeft
	goto bf
gs:
	if gD == 0 {
		goto bg
	}
	c4 = gD + 212
	if guarded && uint64(c4) >= m.MaxMem || !guarded && uint64(c4)|(m.MemSize.Load()-uint64(c4+4)) >= 1<<48 {
		panic(oob{})
	}
	At = *(*int32)(unsafe.Add(a, uint64(c4)))
	if At == 1 {
		goto cE
	}
	q8 = 1
	q9 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(c4))), base.Ui32(q8)))
	if q9 == q8 {
		goto cE
	}
	if 0 < q9 {
		goto bg
	}
	m.StepsLeft = b - 1
	Fn8312(m, c4, 3)
	a = m.M
	b = m.StepsLeft
j3:
	vE = 0
	*(*int64)(unsafe.Add(a, uint64(mM))) = vE
	vF = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(l0+3856))), base.Ui64(int64(-70368744177665))))
	goto gt
bg:
	goto j3
cE:
	m.StepsLeft = b - 1
	Fn11545(m, gD)
	a = m.M
	b = m.StepsLeft
	goto bg
}
