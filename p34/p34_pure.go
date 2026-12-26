//go:build !(linux || darwin) || !arm64 && !amd64

package p34

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "github.com/goccy/linuxwasm2go/p33"
	"sync/atomic"
	"unsafe"
)

func Fn1113(m *base.Module, l0 int32) {
	var hT uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var hU, db, D, bq, dc, br, dd, q, cv, j, hV, n, E, hW, bs, hX int64
	var hY, hZ, ca, cw, h0, cb, de, df, h1, g, bt, bu, bv, cc, cx, dg int64
	var cy, dh, F, di, G, cz, dj, h2, dk, H, cA, h3, h4, dl, dm, h5 int64
	var dn, h6, do, I, cB, h7, h8, dp, dq, h9, dr, ia, ds, J, cC, ib int64
	var ic, dt, du, id, dv, ie, dw, K, ig, dx, ih, dy, L, dz, ii, dA int64
	var N, dB, ij, dC, O, dD, ik, dE, P, il, dF, im, dG, Q, cD, in int64
	var io, R, dH, ip, dI, S, dJ, iq, T, dK, e, U, V, dL, i, t int64
	var dM, ir, dN, W, dO, is, dP, X, it, dQ, iu, dR, Y, iv, dS, iw int64
	var dT, Z, bw, dU, ix, iy, dV, dW, iz, dX, iA, dY, aa, dZ, cd, iB int64
	var d0, iC, ab, bx, d1, iD, iE, d2, d3, iF, d4, iG, d5, ac, by, d6 int64
	var iH, iI, d7, d8, iJ, d9, iK, ea, ad, iL, eb, iM, ec, ae, iN, ed int64
	var iO, ee, af, bz, iP, bA, ef, ag, d, eg, eh, c, bB, ei, ej, iQ int64
	var ek, ah, iR, ce, cf, u, cE, el, em, en, bC, bD, eo, iS, ep, iT int64
	var eq, ai, iU, cF, cg, ch, v, cG, er, es, bE, bF, et, iV, w, eu int64
	var iW, ev, aj, ew, ex, ey, ak, iX, A, ez, eA, al, iY, am, eB, eC int64
	var an, eD, cH, eE, ao, iZ, B, bG, i0, ci, bH, ap, o, eF, eG, i1 int64
	var eH, eI, eJ, eK, eL, cI, i2, i3, cj, ck, i4, i5, i6, bI, eM, i7 int64
	var eN, i8, aq, bJ, i9, cl, eO, ja, eP, jb, jc, eQ, eR, jd, eS, ar int64
	var cJ, je, jf, eT, eU, jg, eV, jh, eW, as, cK, ji, jj, eX, eY, jk int64
	var eZ, jl, e0, at, e1, bK, au, av, aw, ax, e2, e3, jm, e4, ay, e5 int64
	var jn, e6, az, e7, jo, e8, aA, cL, jp, jq, e9, fa, jr, fb, js, fc int64
	var aB, cM, jt, ju, fd, fe, jv, ff, jw, fg, aC, bL, fh, jx, jy, fi int64
	var fj, jz, fk, jA, fl, aD, aE, fm, jB, aF, fn, jC, fo, aG, fp, jD int64
	var fq, aH, fr, jE, fs, aI, jF, ft, jG, fu, aJ, jH, fv, jI, fw, aK int64
	var jJ, fx, jK, fy, aL, jL, fz, jM, fA, aM, fB, jN, fC, aN, jO, fD int64
	var jP, fE, aO, jQ, fF, jR, fG, aP, jS, fH, jT, fI, aQ, jU, fJ, jV int64
	var fK, aR, cm, jW, fL, jX, fM, aS, jY, fN, jZ, fO, aT, fP, j0, fQ int64
	var aU, fR, j1, fS, aV, fT, j2, fU, aW, bM, j3, j4, k, bN, fV, j5 int64
	var j6, fW, fX, j7, fY, j8, fZ, aX, bO, f0, j9, ka, f1, f2, kb, f3 int64
	var kc, f4, aY, bP, f5, kd, ke, f6, f7, kf, f8, kg, f9, aZ, kh, ga int64
	var ki, gb, a0, kj, gc, kk, gd, a1, kl, cN, ge, km, a2, kn, ko, gf int64
	var a3, kp, bQ, gg, r, gh, kq, gi, a4, gj, gk, kr, a5, ks, kt, gl int64
	var a6, cn, ku, l, gm, kv, gn, a7, gp, kw, gq, a8, gr, kx, gs, ky int64
	var a9, co, C, kz, cO, gt, kA, ba, kB, kC, gu, bb, gv, kD, gw, bc int64
	var gx, kE, gy, bd, gz, kF, gA, be, gB, kG, gC, bf, kH, gD, bg, bR int64
	var kI, bS, gE, f, kJ, bT, gF, kK, gG, bh, gH, kL, gI, bi, kM, bU int64
	var gJ, kN, kO, gK, gL, kP, kQ, s, cP, cQ, kR, p, gM, gN, gO, gP int64
	var gQ, cR, kS, kT, cp, cS, kU, cT, cU, gR, kV, bV, gS, kW, kX, gT int64
	var gU, kY, bW, gV, kZ, k0, gW, gX, k1, bX, gY, k2, k3, gZ, k4, k5 int64
	var g0, k6, g1, k7, g2, bj, bk, g3, k8, g4, bl, k9, cq, cr, x, cV int64
	var g5, g6, g7, bY, bZ, g8, la, g9, lb, ha, bm, lc, cW, cs, ct, y int64
	var cX, hb, hc, b0, b1, hd, ld, z, le, he, bn, hf, lf, hg, bo, hh int64
	var lg, hi, hj, lh, hk, bp int64
	var hl, hm, b2, cY, cu, cZ, li, hn, c0, b3, lj, c1, ho, b4, lk, hp int32
	var hq, ll, lm, ln, lo, hr, hs, lp, ht, hu, hv, hw, hx, hy, hz, hA int32
	var hB, hC, b5, lq, lr, ls, c2, c3, hD, h, lt, b6, lu, hE, lv, lw int32
	var lx, ly, lz, lA, lB, lC, hF, hG, lD, hH, lE, lF, lG, lH, c4, lI int32
	var c5, lJ, c6, lK, c7, lL, hI, hJ, lM, lN, lO, lP, lQ, lR, lS, lT int32
	var lU, c8, lV, hK, c9, b7, lW, da, hL, b8, lX, hM, hN, lY, lZ, l1 int32
	var hO, l2, hP, hQ, l3, b9, l4, hR, l5, l6, l7, l8, l9, ma, mb, mc int32
	var hS int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iR, iU, i9, k9, lc, lj, lk, lq, lr, ls, lw, lx, ly, lB, lC, lE
	_, _, _, _, _, _, _, _, _, _, _, _ = lH, lI, lJ, lK, lL, lW, lX, l6, l7, l8, mb, mc
	hU = 1180352
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	db = *(*int64)(unsafe.Add(a, _consts[1]))
	if db != hU {
		goto o
	}
p:
	if l0 == 0 {
		goto q
	}
r:
	m.StepsLeft = b
	return
o:
	D = db
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = D + 712
	if guarded && uint64(bq) >= m.MaxMem || !guarded && uint64(bq)|(m.MemSize.Load()-uint64(bq+8)) >= 1<<48 {
		panic(oob{})
	}
	dc = *(*int64)(unsafe.Add(a, uint64(bq)))
	br = dc + 16
	if guarded && uint64(br) >= m.MaxMem || !guarded && uint64(br)|(m.MemSize.Load()-uint64(br+8)) >= 1<<48 {
		panic(oob{})
	}
	dd = *(*int64)(unsafe.Add(a, uint64(br)))
	if dd != br {
		goto t
	}
u:
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+8)) >= 1<<48 {
		panic(oob{})
	}
	df = *(*int64)(unsafe.Add(a, uint64(D)))
	if df != 1180352 {
		D = df
		goto s
	}
	goto p
t:
	q = dd
	cv = dc
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(q-1248) >= m.MaxMem || !guarded && uint64(q-1248)|(m.MemSize.Load()-uint64(q-1248+4)) >= 1<<48 {
		panic(oob{})
	}
	hl = *(*int32)(unsafe.Add(a, uint64(q-1248)))
	if l0 == 0 {
		goto b
	}
	if l0&hl == 0 {
		cb = cv
		goto c
	}
	if l0 != 2 {
		goto b
	}
	if hl&1024 != 0 {
		cb = cv
		goto c
	}
b:
	j = q - 1272
	hV = m.G0
	n = hV - 48
	m.G0 = n
	E = j + 2256
	if guarded && uint64(E) >= m.MaxMem || !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+4)) >= 1<<48 {
		panic(oob{})
	}
	hm = *(*int32)(unsafe.Add(a, uint64(E)))
	if hm != 0 {
		goto w
	}
x:
	cu = 0
y:
	if cu+1|cu < 0 {
		goto z
	}
A:
	if cu == 0 {
		goto d
	}
	if guarded && uint64(j+32) >= m.MaxMem || !guarded && uint64(j+32)|(m.MemSize.Load()-uint64(j+32+8)) >= 1<<48 {
		panic(oob{})
	}
	hW = *(*int64)(unsafe.Add(a, uint64(j+32)))
	if hW == 0 {
		goto d
	}
	if guarded && uint64(j+24) >= m.MaxMem || !guarded && uint64(j+24)|(m.MemSize.Load()-uint64(j+24+4)) >= 1<<48 {
		panic(oob{})
	}
	cZ = *(*int32)(unsafe.Add(a, uint64(j+24)))
	if cZ&36864 == 0 {
		goto B
	}
	b3 = 2
C:
	lj = base.B2i32(uint32(b3) < 16)
	if uint32(b3) < 16 {
		goto D
	}
	c1 = 8
E:
	if uint32(b3) < 16 {
		goto F
	}
	ho = 24
G:
	b4 = b3 << (uint(ho) % 32)
	lk = base.B2i32(1073741823 < uint32(b4))
	if 1073741823 < uint32(b4) {
		goto H
	}
	hp = c1 - 2
I:
	if 1073741823 < uint32(b4) {
		goto J
	}
	hq = b4 << 2
K:
	bs = base.I64_extend_i32_u(hp - base.B2i32(-4 < hq))
L:
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+40)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(n)+32)) = j + 1528
	if guarded && uint64(bs+166816) >= m.MaxMem || !guarded && uint64(bs+166816)|(m.MemSize.Load()-uint64(bs+166816+1)) >= 1<<48 {
		panic(oob{})
	}
	ll = int32(*(*uint8)(unsafe.Add(a, uint64(bs+166816))))
	if !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+44)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(n)+40)) = ll
	m.StepsLeft = b - 1
	Fn1568(m, 166219, n+32)
	a = m.M
	b = m.StepsLeft
	lm = *(*int32)(unsafe.Add(a, uint64(j+24)))
	if lm == 0 {
		goto M
	}
N:
	hX = *(*int64)(unsafe.Add(a, uint64(j+1104)))
	ln = *(*int32)(unsafe.Add(a, uint64(j+44)))
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	hY = *(*int64)(unsafe.Add(a, uint64(j)))
	hZ = *(*int64)(unsafe.Add(a, uint64(j+1200)))
	if hZ != 0 {
		goto O
	}
	hr = 0
P:
	*(*int32)(unsafe.Add(a, uint64(n+16))) = hr
	*(*int32)(unsafe.Add(a, uint64(n+20))) = ln
	*(*int64)(unsafe.Add(a, uint64(n+24))) = hY
	*(*int64)(unsafe.Add(a, uint64(n))) = 0
	*(*int64)(unsafe.Add(a, uint64(n)+8)) = hX
	m.StepsLeft = b - 1
	Fn1568(m, 166265, n)
	a = m.M
	b = m.StepsLeft
	cw = 166342
	m.StepsLeft = b - 1
	Fn780(m, cw, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2594(m, cw, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn200(m, j, cw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn371(m, j)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = n + 48
	h0 = *(*int64)(unsafe.Add(a, uint64(bq)))
	cb = h0
c:
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+8)) >= 1<<48 {
		panic(oob{})
	}
	de = *(*int64)(unsafe.Add(a, uint64(q)))
	if de != cb+16 {
		q = de
		cv = cb
		goto v
	}
	goto u
w:
	b2 = hm
Q:
	hT++
	if hT&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint64(E))), base.Ui32(b2), base.Ui32(b2+1)))
	if cY == b2 {
		cu = b2
		goto y
	}
	if cY != 0 {
		b2 = cY
		goto Q
	}
	goto x
z:
	m.StepsLeft = b - 1
	Fn8760(m, E, 0)
	a = m.M
	b = m.StepsLeft
	goto A
B:
	li = *(*int32)(unsafe.Add(a, uint64(j+1000)))
	hn = 1026
	if cZ&hn == hn {
		goto R
	}
	c0 = (li | cZ) & 127
S:
	if c0 == 0 {
		bs = 0
		goto L
	}
	b3 = c0
	goto C
R:
	c0 = 128
	goto S
D:
	c1 = 4
	goto E
F:
	ho = 28
	goto G
H:
	hp = c1
	goto I
J:
	hq = b4
	goto K
M:
	m.StepsLeft = b - 1
	Fn1568(m, 166244, 0)
	a = m.M
	b = m.StepsLeft
	goto N
O:
	ca = *(*int64)(unsafe.Add(a, uint64(j+1112)))
	if guarded && uint64(ca+1104) >= m.MaxMem || !guarded && uint64(ca+1104)|(m.MemSize.Load()-uint64(ca+1104+4)) >= 1<<48 {
		panic(oob{})
	}
	lo = *(*int32)(unsafe.Add(a, uint64(ca+1104)))
	hr = lo
	goto P
q:
	h1 = m.G0
	g = h1 - 448
	m.G0 = g
	hs = m.G2
	m.G2 = 0
	m.StepsLeft = b - 1
	bt = Fn1964(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bu = Fn2172(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bv = Fn2172(m)
	a = m.M
	b = m.StepsLeft
	if hs != 1 {
		goto e
	}
	cc = m.G3
	if guarded && uint64(cc) >= m.MaxMem || !guarded && uint64(cc)|(m.MemSize.Load()-uint64(cc+4)) >= 1<<48 {
		panic(oob{})
	}
	lp = *(*int32)(unsafe.Add(a, uint64(cc)))
	if lp == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
T:
	cx = 2318531
	dg = 171351
	if !guarded && m.MemSize.Load() < uint64(_consts[2]) {
		panic(oob{})
	}
	ht = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if ht == 0 {
		cz = cx
		goto f
	}
	hu = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	hv = ht
	cy = cx
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hw = hv & 255
	if hw != hu {
		goto V
	}
	di = dg
W:
	if di != 0 {
		cz = cy
		goto f
	}
X:
	G = cy + 1
	if guarded && uint64(G) >= m.MaxMem || !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+1)) >= 1<<48 {
		panic(oob{})
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint64(G))))
	if hz != 0 {
		hv = hz
		cy = G
		goto U
	}
	cz = G
f:
	if guarded && uint64(g+208) >= m.MaxMem || !guarded && uint64(g+208)|(m.MemSize.Load()-uint64(g+208+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+208))) = 2318531
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+204)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(g)+200)) = base.I32_wrap_i64(cz - cx)
	*(*int64)(unsafe.Add(a, uint64(g)+192)) = 2318466
	dj = g + 192
	h2 = m.G0
	dk = 16
	H = h2 - dk
	m.G0 = H
	if guarded && uint64(H) >= m.MaxMem || !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(H)+8)) = dj
	m.StepsLeft = b - 1
	Fn1592(m, 171564, dj)
	a = m.M
	b = m.StepsLeft
	m.G0 = H + dk
	cA = 0
	h3 = base.I64_div_u_s(cA-bt, int64(1000000))
	if bt < cA {
		dl = cA - h3
		goto Y
	}
	h4 = base.I64_div_u_s(bt, int64(1000000))
	dl = h4
Y:
	dm = bt >> 63
	h5 = base.I64_rem_u_s(bt^dm-dm, int64(1000000))
	*(*int64)(unsafe.Add(a, uint64(g+176))) = h5
	*(*int64)(unsafe.Add(a, uint64(g)+168)) = dl
	*(*int64)(unsafe.Add(a, uint64(g)+160)) = 171621
	dn = g + 160
	h6 = m.G0
	do = 16
	I = h6 - do
	m.G0 = I
	if guarded && uint64(I) >= m.MaxMem || !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(I)+8)) = dn
	m.StepsLeft = b - 1
	Fn1592(m, 171627, dn)
	a = m.M
	b = m.StepsLeft
	m.G0 = I + do
	cB = 0
	h7 = base.I64_div_u_s(cB-bu, int64(1000000))
	if bu < cB {
		dp = cB - h7
		goto Z
	}
	h8 = base.I64_div_u_s(bu, int64(1000000))
	dp = h8
Z:
	dq = bu >> 63
	h9 = base.I64_rem_u_s(bu^dq-dq, int64(1000000))
	*(*int64)(unsafe.Add(a, uint64(g+144))) = h9
	*(*int64)(unsafe.Add(a, uint64(g)+136)) = dp
	*(*int64)(unsafe.Add(a, uint64(g)+128)) = 171647
	dr = g + 128
	ia = m.G0
	ds = 16
	J = ia - ds
	m.G0 = J
	if guarded && uint64(J) >= m.MaxMem || !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(J)+8)) = dr
	m.StepsLeft = b - 1
	Fn1592(m, 171627, dr)
	a = m.M
	b = m.StepsLeft
	m.G0 = J + ds
	cC = 0
	ib = base.I64_div_u_s(cC-bv, int64(1000000))
	if bv < cC {
		dt = cC - ib
		goto aa
	}
	ic = base.I64_div_u_s(bv, int64(1000000))
	dt = ic
aa:
	du = bv >> 63
	id = base.I64_rem_u_s(bv^du-du, int64(1000000))
	*(*int64)(unsafe.Add(a, uint64(g+112))) = id
	*(*int64)(unsafe.Add(a, uint64(g)+104)) = dt
	*(*int64)(unsafe.Add(a, uint64(g)+96)) = 171657
	dv = g + 96
	ie = m.G0
	dw = 16
	K = ie - dw
	m.G0 = K
	if guarded && uint64(K) >= m.MaxMem || !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(K)+8)) = dv
	m.StepsLeft = b - 1
	Fn1592(m, 171627, dv)
	a = m.M
	b = m.StepsLeft
	m.G0 = K + dw
	*(*int64)(unsafe.Add(a, uint64(g)+80)) = 171677
	ig = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint64(g)+88)) = ig
	dx = g + 80
	ih = m.G0
	dy = 16
	L = ih - dy
	m.G0 = L
	if guarded && uint64(L) >= m.MaxMem || !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(L)+8)) = dx
	m.StepsLeft = b - 1
	Fn1592(m, 171685, dx)
	a = m.M
	b = m.StepsLeft
	m.G0 = L + dy
	dz = 0
	ii = m.G0
	dA = 16
	N = ii - dA
	m.G0 = N
	if guarded && uint64(N) >= m.MaxMem || !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(N)+8)) = dz
	m.StepsLeft = b - 1
	Fn1592(m, 169073, dz)
	a = m.M
	b = m.StepsLeft
	m.G0 = N + dA
	dB = 0
	ij = m.G0
	dC = 16
	O = ij - dC
	m.G0 = O
	if guarded && uint64(O) >= m.MaxMem || !guarded && uint64(O)|(m.MemSize.Load()-uint64(O+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(O)+8)) = dB
	m.StepsLeft = b - 1
	Fn1592(m, 171713, dB)
	a = m.M
	b = m.StepsLeft
	m.G0 = O + dC
	hA = *(*int32)(unsafe.Add(a, _consts[6]))
	hB = 1000000
	hC = base.I32_div_u_s(hA, hB)
	if guarded && uint64(g - -64) >= m.MaxMem || !guarded && uint64(g - -64)|(m.MemSize.Load()-uint64(g - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g - -64))) = base.I64_extend_i32_u(hA - hC*hB)
	*(*int64)(unsafe.Add(a, uint64(g)+48)) = 171750
	*(*int64)(unsafe.Add(a, uint64(g)+56)) = base.I64_extend_i32_u(hC)
	dD = g + 48
	ik = m.G0
	dE = 16
	P = ik - dE
	m.G0 = P
	if guarded && uint64(P) >= m.MaxMem || !guarded && uint64(P)|(m.MemSize.Load()-uint64(P+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(P)+8)) = dD
	m.StepsLeft = b - 1
	Fn1592(m, 171774, dD)
	a = m.M
	b = m.StepsLeft
	m.G0 = P + dE
	*(*int64)(unsafe.Add(a, uint64(g)+32)) = 171812
	il = int64(*(*uint32)(unsafe.Add(a, _consts[7])))
	*(*int64)(unsafe.Add(a, uint64(g)+40)) = il
	dF = g + 32
	im = m.G0
	dG = 16
	Q = im - dG
	m.G0 = Q
	if guarded && uint64(Q) >= m.MaxMem || !guarded && uint64(Q)|(m.MemSize.Load()-uint64(Q+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(Q)+8)) = dF
	m.StepsLeft = b - 1
	Fn1592(m, 171834, dF)
	a = m.M
	b = m.StepsLeft
	m.G0 = Q + dG
	cD = 16
	b5 = *(*int32)(unsafe.Add(a, _consts[8]))
	if guarded && uint64(base.I64_extend_i32_u(b5)<<3+171904) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(b5)<<3+171904)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(b5)<<3+171904+8)) >= 1<<48 {
		panic(oob{})
	}
	in = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(b5)<<3+171904)))
	*(*int64)(unsafe.Add(a, uint64(g+cD))) = in
	*(*int64)(unsafe.Add(a, uint64(g))) = 171870
	*(*int32)(unsafe.Add(a, uint64(g)+8)) = b5
	io = m.G0
	R = io - cD
	m.G0 = R
	if guarded && uint64(R) >= m.MaxMem || !guarded && uint64(R)|(m.MemSize.Load()-uint64(R+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(R)+8)) = g
	m.StepsLeft = b - 1
	Fn1592(m, 171928, g)
	a = m.M
	b = m.StepsLeft
	m.G0 = R + cD
	dH = 0
	ip = m.G0
	dI = 16
	S = ip - dI
	m.G0 = S
	if guarded && uint64(S) >= m.MaxMem || !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(S)+8)) = dH
	m.StepsLeft = b - 1
	Fn1592(m, 169073, dH)
	a = m.M
	b = m.StepsLeft
	m.G0 = S + dI
	m.G0 = g + 448
	dJ = 0
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[9]) {
		panic(oob{})
	}
	iq = int64(*(*uint16)(unsafe.Add(a, _consts[10])))
	T = iq & (int64(-1) << (uint(dJ) % 64))
	if T != 0 {
		goto ac
	}
ad:
	goto r
e:
	m.G2 = hs
	goto T
V:
	hx = hu
	dh = dg
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hx&255 == 0 {
		goto X
	}
	F = dh + 1
	if guarded && uint64(F) >= m.MaxMem || !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+1)) >= 1<<48 {
		panic(oob{})
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint64(F))))
	if hy != hw {
		hx = hy
		dh = F
		goto ae
	}
	di = F
	goto W
ac:
	dK = m.G0
	e = dK - 992
	m.G0 = e
	lq = base.B2i32(T&255 == 0)
	if T&255 == 0 {
		goto af
	}
	U = T
ag:
	lr = base.B2i32(U&15 == 0)
	if U&15 == 0 {
		goto ah
	}
	V = U
ai:
	ls = base.B2i32(V&3 == 0)
	if V&3 == 0 {
		goto aj
	}
	dL = V
ak:
	if T&255 == 0 {
		goto al
	}
	c2 = 0
am:
	if U&15 == 0 {
		goto an
	}
	c3 = c2
ao:
	if V&3 == 0 {
		goto ap
	}
	hD = c3
aq:
	h = base.I32_wrap_i64(dL)&1 | hD ^ 1
	if guarded && uint64(base.I64_extend_i32_s(h)<<3+12018992) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(h)<<3+12018992)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(h)<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(h)<<3+12018992)))
	t = i + 118976
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+644)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e)+640)) = h
	dM = e + 640
	ir = m.G0
	dN = 16
	W = ir - dN
	m.G0 = W
	if guarded && uint64(W) >= m.MaxMem || !guarded && uint64(W)|(m.MemSize.Load()-uint64(W+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(W)+8)) = dM
	m.StepsLeft = b - 1
	Fn1592(m, 171981, dM)
	a = m.M
	b = m.StepsLeft
	m.G0 = W + dN
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+4)) >= 1<<48 {
		panic(oob{})
	}
	lt = *(*int32)(unsafe.Add(a, uint64(t)))
	*(*int32)(unsafe.Add(a, uint64(e)+632)) = lt
	*(*int64)(unsafe.Add(a, uint64(e)+624)) = 171991
	dO = e + 624
	is = m.G0
	dP = 16
	X = is - dP
	m.G0 = X
	if guarded && uint64(X) >= m.MaxMem || !guarded && uint64(X)|(m.MemSize.Load()-uint64(X+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(X)+8)) = dO
	m.StepsLeft = b - 1
	Fn1592(m, 169408, dO)
	a = m.M
	b = m.StepsLeft
	m.G0 = X + dP
	if guarded && uint64(t - -64) >= m.MaxMem || !guarded && uint64(t - -64)|(m.MemSize.Load()-uint64(t - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	it = *(*int64)(unsafe.Add(a, uint64(t - -64)))
	*(*int64)(unsafe.Add(a, uint64(e)+616)) = it
	*(*int64)(unsafe.Add(a, uint64(e)+608)) = 170152
	dQ = e + 608
	iu = m.G0
	dR = 16
	Y = iu - dR
	m.G0 = Y
	if guarded && uint64(Y) >= m.MaxMem || !guarded && uint64(Y)|(m.MemSize.Load()-uint64(Y+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(Y)+8)) = dQ
	m.StepsLeft = b - 1
	Fn1592(m, 172017, dQ)
	a = m.M
	b = m.StepsLeft
	m.G0 = Y + dR
	if !guarded && uint64(i+121744)|(m.MemSize.Load()-uint64(i+121744+8)) >= 1<<48 {
		panic(oob{})
	}
	iv = *(*int64)(unsafe.Add(a, uint64(i+121744)))
	*(*int64)(unsafe.Add(a, uint64(e)+600)) = iv
	*(*int64)(unsafe.Add(a, uint64(e)+592)) = 172034
	dS = e + 592
	iw = m.G0
	dT = 16
	Z = iw - dT
	m.G0 = Z
	if guarded && uint64(Z) >= m.MaxMem || !guarded && uint64(Z)|(m.MemSize.Load()-uint64(Z+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(Z)+8)) = dS
	m.StepsLeft = b - 1
	Fn1592(m, 172017, dS)
	a = m.M
	b = m.StepsLeft
	m.G0 = Z + dT
	if !guarded && uint64(i+121776)|(m.MemSize.Load()-uint64(i+121776+8)) >= 1<<48 {
		panic(oob{})
	}
	bw = *(*int64)(unsafe.Add(a, uint64(i+121776)))
	if bw < 0 {
		goto ar
	}
	iy = base.I64_div_u_s(bw, int64(1000000))
	dV = iy
as:
	dW = bw >> 63
	iz = base.I64_rem_u_s(bw^dW-dW, int64(1000000))
	*(*int64)(unsafe.Add(a, uint64(e+576))) = iz
	*(*int64)(unsafe.Add(a, uint64(e)+568)) = dV
	*(*int64)(unsafe.Add(a, uint64(e)+560)) = 172053
	dX = e + 560
	iA = m.G0
	dY = 16
	aa = iA - dY
	m.G0 = aa
	if guarded && uint64(aa) >= m.MaxMem || !guarded && uint64(aa)|(m.MemSize.Load()-uint64(aa+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aa)+8)) = dX
	m.StepsLeft = b - 1
	Fn1592(m, 169148, dX)
	a = m.M
	b = m.StepsLeft
	m.G0 = aa + dY
	dZ = 16
	cd = *(*int64)(unsafe.Add(a, uint64(i+118992)))
	if guarded && uint64(cd+1104) >= m.MaxMem || !guarded && uint64(cd+1104)|(m.MemSize.Load()-uint64(cd+1104+4)) >= 1<<48 {
		panic(oob{})
	}
	iB = int64(*(*int32)(unsafe.Add(a, uint64(cd+1104))))
	*(*int64)(unsafe.Add(a, uint64(e)+552)) = iB
	*(*int64)(unsafe.Add(a, uint64(e)+544)) = 172066
	d0 = e + 544
	iC = m.G0
	ab = iC - dZ
	m.G0 = ab
	if guarded && uint64(ab) >= m.MaxMem || !guarded && uint64(ab)|(m.MemSize.Load()-uint64(ab+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ab)+8)) = d0
	m.StepsLeft = b - 1
	Fn1592(m, 169480, d0)
	a = m.M
	b = m.StepsLeft
	m.G0 = ab + dZ
	if !guarded && uint64(i+121808)|(m.MemSize.Load()-uint64(i+121808+8)) >= 1<<48 {
		panic(oob{})
	}
	bx = *(*int64)(unsafe.Add(a, uint64(i+121808)))
	if bx < 0 {
		goto at
	}
	iE = base.I64_div_u_s(bx, int64(1000000))
	d2 = iE
au:
	d3 = bx >> 63
	iF = base.I64_rem_u_s(bx^d3-d3, int64(1000000))
	*(*int64)(unsafe.Add(a, uint64(e+528))) = iF
	*(*int64)(unsafe.Add(a, uint64(e)+520)) = d2
	*(*int64)(unsafe.Add(a, uint64(e)+512)) = 172076
	d4 = e + 512
	iG = m.G0
	d5 = 16
	ac = iG - d5
	m.G0 = ac
	if guarded && uint64(ac) >= m.MaxMem || !guarded && uint64(ac)|(m.MemSize.Load()-uint64(ac+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ac)+8)) = d4
	m.StepsLeft = b - 1
	Fn1592(m, 169148, d4)
	a = m.M
	b = m.StepsLeft
	m.G0 = ac + d5
	by = *(*int64)(unsafe.Add(a, uint64(i+121792)))
	if by < 0 {
		goto av
	}
	iI = base.I64_div_u_s(by, int64(1000000))
	d7 = iI
aw:
	d8 = by >> 63
	iJ = base.I64_rem_u_s(by^d8-d8, int64(1000000))
	*(*int64)(unsafe.Add(a, uint64(e+496))) = iJ
	*(*int64)(unsafe.Add(a, uint64(e)+488)) = d7
	*(*int64)(unsafe.Add(a, uint64(e)+480)) = 172082
	d9 = e + 480
	iK = m.G0
	ea = 16
	ad = iK - ea
	m.G0 = ad
	if guarded && uint64(ad) >= m.MaxMem || !guarded && uint64(ad)|(m.MemSize.Load()-uint64(ad+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ad)+8)) = d9
	m.StepsLeft = b - 1
	Fn1592(m, 169148, d9)
	a = m.M
	b = m.StepsLeft
	m.G0 = ad + ea
	if !guarded && uint64(i+122120)|(m.MemSize.Load()-uint64(i+122120+8)) >= 1<<48 {
		panic(oob{})
	}
	iL = *(*int64)(unsafe.Add(a, uint64(i+122120)))
	*(*int64)(unsafe.Add(a, uint64(e)+472)) = iL
	*(*int64)(unsafe.Add(a, uint64(e)+464)) = 172093
	eb = e + 464
	iM = m.G0
	ec = 16
	ae = iM - ec
	m.G0 = ae
	if guarded && uint64(ae) >= m.MaxMem || !guarded && uint64(ae)|(m.MemSize.Load()-uint64(ae+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ae)+8)) = eb
	m.StepsLeft = b - 1
	Fn1592(m, 172017, eb)
	a = m.M
	b = m.StepsLeft
	m.G0 = ae + ec
	if !guarded && uint64(i+122128)|(m.MemSize.Load()-uint64(i+122128+8)) >= 1<<48 {
		panic(oob{})
	}
	iN = *(*int64)(unsafe.Add(a, uint64(i+122128)))
	*(*int64)(unsafe.Add(a, uint64(e)+456)) = iN
	*(*int64)(unsafe.Add(a, uint64(e)+448)) = 172102
	ed = e + 448
	iO = m.G0
	ee = 16
	af = iO - ee
	m.G0 = af
	if guarded && uint64(af) >= m.MaxMem || !guarded && uint64(af)|(m.MemSize.Load()-uint64(af+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(af)+8)) = ed
	m.StepsLeft = b - 1
	Fn1592(m, 172017, ed)
	a = m.M
	b = m.StepsLeft
	m.G0 = af + ee
	bz = base.I64_extend_i32_s(h)<<3 + 12018992
	if guarded && uint64(bz) >= m.MaxMem || !guarded && uint64(bz)|(m.MemSize.Load()-uint64(bz+8)) >= 1<<48 {
		panic(oob{})
	}
	iP = *(*int64)(unsafe.Add(a, uint64(bz)))
	bA = iP + 121712
	if guarded && uint64(bA) >= m.MaxMem || !guarded && uint64(bA)|(m.MemSize.Load()-uint64(bA+8)) >= 1<<48 {
		panic(oob{})
	}
	ef = *(*int64)(unsafe.Add(a, uint64(bA)))
	if ef != bA {
		goto ax
	}
ay:
	if guarded && uint64(base.I64_extend_i32_s(h)<<3+12018992) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(h)<<3+12018992)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(h)<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	bQ = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(h)<<3+12018992)))
	if bQ+119616 != 0 {
		goto az
	}
aA:
	if guarded && uint64(base.I64_extend_i32_s(h)<<3+12018992) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(h)<<3+12018992)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(h)<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	cn = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(h)<<3+12018992)))
	ku = m.G0
	l = ku - 128
	m.G0 = l
	gm = 0
	kv = m.G0
	gn = 16
	a7 = kv - gn
	m.G0 = a7
	if guarded && uint64(a7) >= m.MaxMem || !guarded && uint64(a7)|(m.MemSize.Load()-uint64(a7+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a7)+8)) = gm
	m.StepsLeft = b - 1
	Fn1592(m, 169073, gm)
	a = m.M
	b = m.StepsLeft
	m.G0 = a7 + gn
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+52)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l)+48)) = h
	gp = l + 48
	kw = m.G0
	gq = 16
	a8 = kw - gq
	m.G0 = a8
	if guarded && uint64(a8) >= m.MaxMem || !guarded && uint64(a8)|(m.MemSize.Load()-uint64(a8+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a8)+8)) = gp
	m.StepsLeft = b - 1
	Fn1592(m, 169745, gp)
	a = m.M
	b = m.StepsLeft
	m.G0 = a8 + gq
	gr = 16
	if guarded && uint64(cn+121304) >= m.MaxMem || !guarded && uint64(cn+121304)|(m.MemSize.Load()-uint64(cn+121304+4)) >= 1<<48 {
		panic(oob{})
	}
	kx = int64(*(*uint32)(unsafe.Add(a, uint64(cn+121304))))
	*(*int64)(unsafe.Add(a, uint64(l)+40)) = kx
	*(*int64)(unsafe.Add(a, uint64(l)+32)) = 169759
	gs = l + 32
	ky = m.G0
	a9 = ky - gr
	m.G0 = a9
	if guarded && uint64(a9) >= m.MaxMem || !guarded && uint64(a9)|(m.MemSize.Load()-uint64(a9+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a9)+8)) = gs
	m.StepsLeft = b - 1
	Fn1592(m, 169521, gs)
	a = m.M
	b = m.StepsLeft
	m.G0 = a9 + gr
	if guarded && uint64(base.I64_extend_i32_s(h)<<3+12018992) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(h)<<3+12018992)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(h)<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	co = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(h)<<3+12018992)))
	if guarded && uint64(co+121864) >= m.MaxMem || !guarded && uint64(co+121864)|(m.MemSize.Load()-uint64(co+121864+8)) >= 1<<48 {
		panic(oob{})
	}
	C = *(*int64)(unsafe.Add(a, uint64(co+121864)))
	if guarded && uint64(C+72) >= m.MaxMem || !guarded && uint64(C+72)|(m.MemSize.Load()-uint64(C+72+8)) >= 1<<48 {
		panic(oob{})
	}
	kz = *(*int64)(unsafe.Add(a, uint64(C+72)))
	*(*int64)(unsafe.Add(a, uint64(l)+24)) = kz
	*(*int64)(unsafe.Add(a, uint64(l)+16)) = 169789
	cO = 16
	gt = l + cO
	kA = m.G0
	ba = kA - cO
	m.G0 = ba
	if guarded && uint64(ba) >= m.MaxMem || !guarded && uint64(ba)|(m.MemSize.Load()-uint64(ba+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ba)+8)) = gt
	m.StepsLeft = b - 1
	Fn1592(m, 169799, gt)
	a = m.M
	b = m.StepsLeft
	m.G0 = ba + cO
	if !guarded && uint64(C+80)|(m.MemSize.Load()-uint64(C+80+8)) >= 1<<48 {
		panic(oob{})
	}
	kB = *(*int64)(unsafe.Add(a, uint64(C+80)))
	*(*int64)(unsafe.Add(a, uint64(l)+8)) = kB
	*(*int64)(unsafe.Add(a, uint64(l))) = 169817
	kC = m.G0
	gu = 16
	bb = kC - gu
	m.G0 = bb
	if guarded && uint64(bb) >= m.MaxMem || !guarded && uint64(bb)|(m.MemSize.Load()-uint64(bb+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bb)+8)) = l
	m.StepsLeft = b - 1
	Fn1592(m, 169799, l)
	a = m.M
	b = m.StepsLeft
	m.G0 = bb + gu
	m.G0 = l + 128
	gv = 0
	kD = m.G0
	gw = 16
	bc = kD - gw
	m.G0 = bc
	if guarded && uint64(bc) >= m.MaxMem || !guarded && uint64(bc)|(m.MemSize.Load()-uint64(bc+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bc)+8)) = gv
	m.StepsLeft = b - 1
	Fn1592(m, 169073, gv)
	a = m.M
	b = m.StepsLeft
	m.G0 = bc + gw
	gx = 0
	kE = m.G0
	gy = 16
	bd = kE - gy
	m.G0 = bd
	if guarded && uint64(bd) >= m.MaxMem || !guarded && uint64(bd)|(m.MemSize.Load()-uint64(bd+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bd)+8)) = gx
	m.StepsLeft = b - 1
	Fn1592(m, 172141, gx)
	a = m.M
	b = m.StepsLeft
	m.G0 = bd + gy
	gz = 0
	kF = m.G0
	gA = 16
	be = kF - gA
	m.G0 = be
	if guarded && uint64(be) >= m.MaxMem || !guarded && uint64(be)|(m.MemSize.Load()-uint64(be+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(be)+8)) = gz
	m.StepsLeft = b - 1
	Fn1592(m, 172354, gz)
	a = m.M
	b = m.StepsLeft
	m.G0 = be + gA
	gB = 0
	kG = m.G0
	gC = 16
	bf = kG - gC
	m.G0 = bf
	if guarded && uint64(bf) >= m.MaxMem || !guarded && uint64(bf)|(m.MemSize.Load()-uint64(bf+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bf)+8)) = gB
	m.StepsLeft = b - 1
	Fn1592(m, 172729, gB)
	a = m.M
	b = m.StepsLeft
	m.G0 = bf + gC
	kH = 1180352
	gD = *(*int64)(unsafe.Add(a, _consts[1]))
	if gD != kH {
		goto aB
	}
aC:
	hj = 0
	lh = m.G0
	hk = 16
	bp = lh - hk
	m.G0 = bp
	if guarded && uint64(bp) >= m.MaxMem || !guarded && uint64(bp)|(m.MemSize.Load()-uint64(bp+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bp)+8)) = hj
	m.StepsLeft = b - 1
	Fn1592(m, 169073, hj)
	a = m.M
	b = m.StepsLeft
	m.G0 = bp + hk
	m.G0 = e + 992
	if uint32(h) < 15 {
		dJ = base.I64_extend_i32_u(h) + 1
		goto ab
	}
	goto ad
af:
	U = int64(uint64(T) >> 8)
	goto ag
ah:
	V = int64(uint64(U) >> 4)
	goto ai
aj:
	dL = int64(uint64(V) >> 2)
	goto ak
al:
	c2 = 8
	goto am
an:
	c3 = c2 | 4
	goto ao
ap:
	hD = c3 | 2
	goto aq
ar:
	dU = 0
	ix = base.I64_div_u_s(dU-bw, int64(1000000))
	dV = dU - ix
	goto as
at:
	d1 = 0
	iD = base.I64_div_u_s(d1-bx, int64(1000000))
	d2 = d1 - iD
	goto au
av:
	d6 = 0
	iH = base.I64_div_u_s(d6-by, int64(1000000))
	d7 = d6 - iH
	goto aw
ax:
	ag = ef
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = ag - 336
	if guarded && uint64(ag) >= m.MaxMem || !guarded && uint64(ag)|(m.MemSize.Load()-uint64(ag+8)) >= 1<<48 {
		panic(oob{})
	}
	eg = *(*int64)(unsafe.Add(a, uint64(ag)))
	eh = m.G0
	c = eh - 1600
	m.G0 = c
	bB = base.I64_extend_i32_s(h)<<3 + 12018992
	if guarded && uint64(bB) >= m.MaxMem || !guarded && uint64(bB)|(m.MemSize.Load()-uint64(bB+8)) >= 1<<48 {
		panic(oob{})
	}
	ei = *(*int64)(unsafe.Add(a, uint64(bB)))
	ej = 0
	iQ = m.G0
	ek = 16
	ah = iQ - ek
	m.G0 = ah
	if guarded && uint64(ah) >= m.MaxMem || !guarded && uint64(ah)|(m.MemSize.Load()-uint64(ah+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ah)+8)) = ej
	m.StepsLeft = b - 1
	Fn1592(m, 169073, ej)
	a = m.M
	b = m.StepsLeft
	m.G0 = ah + ek
	iR = 11868328
	if !guarded && m.MemSize.Load() < uint64(_consts[11]) {
		panic(oob{})
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[12]))
	if int32(uint32(b6)>>16) == b6&65535 {
		goto aE
	}
aF:
	hE = 0
aG:
	if hE != 0 {
		goto aH
	}
	cF = c + 1472
	base.MemoryFill64(m, cF, int32(0), int64(128))
	if guarded && uint64(d+352) >= m.MaxMem || !guarded && uint64(d+352)|(m.MemSize.Load()-uint64(d+352+8)) >= 1<<48 {
		panic(oob{})
	}
	cg = *(*int64)(unsafe.Add(a, uint64(d+352)))
	if guarded && uint64(cg) >= m.MaxMem || !guarded && uint64(cg)|(m.MemSize.Load()-uint64(cg+8)) >= 1<<48 {
		panic(oob{})
	}
	ch = *(*int64)(unsafe.Add(a, uint64(cg)))
	if guarded && uint64(ch+296) >= m.MaxMem || !guarded && uint64(ch+296)|(m.MemSize.Load()-uint64(ch+296+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, uint64(ch+296)))
	cG = 0
	er = 125
	if v == cG {
		goto g
	}
	if guarded && uint64(v+8) >= m.MaxMem || !guarded && uint64(v+8)|(m.MemSize.Load()-uint64(v+8+8)) >= 1<<48 {
		panic(oob{})
	}
	es = *(*int64)(unsafe.Add(a, uint64(v+8)))
	if es == 0 {
		goto aI
	}
	bE = es
aJ:
	if guarded && uint64(bE+80) >= m.MaxMem || !guarded && uint64(bE+80)|(m.MemSize.Load()-uint64(bE+80+8)) >= 1<<48 {
		panic(oob{})
	}
	bF = *(*int64)(unsafe.Add(a, uint64(bE+80)))
	if guarded && uint64(bF+8) >= m.MaxMem || !guarded && uint64(bF+8)|(m.MemSize.Load()-uint64(bF+8+1)) >= 1<<48 {
		panic(oob{})
	}
	lA = int32(*(*uint8)(unsafe.Add(a, uint64(bF+8))))
	if lA&16 != 0 {
		goto g
	}
	et = bF + 200
	m.StepsLeft = b - 1
	iV = Fn1539(m, et)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	lB = Fn5785(m, v, cG, cF, er)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1542(m, et, iV)
	a = m.M
	b = m.StepsLeft
aK:
	if guarded {
		if uint64(_consts[13]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(eh)+uint64(_consts[14]) >= m.MaxMem {
			panic(oob{})
		}
	}
	w = 0
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(169109+w)|(m.MemSize.Load()-uint64(169109+w+1)) >= 1<<48 {
		panic(oob{})
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint64(169109+w))))
	if !guarded && uint64(c+1596+w)|(m.MemSize.Load()-uint64(c+1596+w+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c+1596+w))) = uint8(hF)
	if hF != 0 {
		w = w + 1
		goto aL
	}
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+1412)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+1408)) = h
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+1424)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+1416)) = c + 1472
	eu = c + 1408
	iW = m.G0
	ev = 16
	aj = iW - ev
	m.G0 = aj
	if guarded && uint64(aj) >= m.MaxMem || !guarded && uint64(aj)|(m.MemSize.Load()-uint64(aj+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aj)+8)) = eu
	m.StepsLeft = b - 1
	Fn1592(m, 169092, eu)
	a = m.M
	b = m.StepsLeft
	m.G0 = aj + ev
aM:
	hG = m.G2
	m.G2 = 0
	m.StepsLeft = b - 1
	Fn1532(m, ei+119048)
	a = m.M
	b = m.StepsLeft
	ew = -1
	ex = 0
	if guarded && uint64(d - -64) >= m.MaxMem || !guarded && uint64(d - -64)|(m.MemSize.Load()-uint64(d - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	ey = *(*int64)(unsafe.Add(a, uint64(d - -64)))
	if ey == ex {
		goto aN
	}
	ak = ey - 32
aO:
	if ak != 0 {
		goto aP
	}
	A = ew
aQ:
	ez = 0
	if guarded && uint64(d+72) >= m.MaxMem || !guarded && uint64(d+72)|(m.MemSize.Load()-uint64(d+72+8)) >= 1<<48 {
		panic(oob{})
	}
	eA = *(*int64)(unsafe.Add(a, uint64(d+72)))
	if eA == ez {
		goto aR
	}
	al = eA - 32
aS:
	if al != 0 {
		goto aT
	}
	am = ew
aU:
	eB = 0
	if guarded && uint64(d - -64) >= m.MaxMem || !guarded && uint64(d - -64)|(m.MemSize.Load()-uint64(d - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	eC = *(*int64)(unsafe.Add(a, uint64(d - -64)))
	if eC != eB {
		goto aV
	}
	cH = eB
aW:
	eE = 0
	if cH == eE {
		goto aX
	}
	ao = cH - 32
aY:
	if ao == 0 {
		goto aZ
	}
	if guarded && uint64(ao+136) >= m.MaxMem || !guarded && uint64(ao+136)|(m.MemSize.Load()-uint64(ao+136+8)) >= 1<<48 {
		panic(oob{})
	}
	iZ = *(*int64)(unsafe.Add(a, uint64(ao+136)))
	B = iZ
a0:
	if guarded && uint64(d+56) >= m.MaxMem || !guarded && uint64(d+56)|(m.MemSize.Load()-uint64(d+56+4)) >= 1<<48 {
		panic(oob{})
	}
	lD = *(*int32)(unsafe.Add(a, uint64(d+56)))
	bG = d + 40
	if guarded && uint64(bG) >= m.MaxMem || !guarded && uint64(bG)|(m.MemSize.Load()-uint64(bG+8)) >= 1<<48 {
		panic(oob{})
	}
	i0 = *(*int64)(unsafe.Add(a, uint64(bG)))
	if guarded && uint64(d+32) >= m.MaxMem || !guarded && uint64(d+32)|(m.MemSize.Load()-uint64(d+32+8)) >= 1<<48 {
		panic(oob{})
	}
	ci = *(*int64)(unsafe.Add(a, uint64(d+32)))
	bH = *(*int64)(unsafe.Add(a, uint64(d+48)))
	ap = *(*int64)(unsafe.Add(a, uint64(bG)))
	if !guarded && uint64(d+80)|(m.MemSize.Load()-uint64(d+80+8)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(a, uint64(d+80)))
	if o != 0 {
		goto a1
	}
	eG = 0
	if ap == eG {
		bI = eG
		goto a
	}
	i1 = *(*int64)(unsafe.Add(a, uint64(d+32)))
	cj = ap
	ck = i1
h:
	i4 = base.I64_div_s(ck-(cj-1)&(ck>>63), cj)
	bI = i4
a:
	eM = d + 32
	i7 = *(*int64)(unsafe.Add(a, uint64(eM)))
	*(*int64)(unsafe.Add(a, uint64(eM))) = i7 - ap*bI
	eN = d + 48
	i8 = *(*int64)(unsafe.Add(a, uint64(eN)))
	aq = i8 + bI
	*(*int64)(unsafe.Add(a, uint64(eN))) = aq
	bJ = ei + 119048
	i9 = 0
	if guarded && uint64(bJ) >= m.MaxMem || !guarded && uint64(bJ)|(m.MemSize.Load()-uint64(bJ+2)) >= 1<<48 {
		panic(oob{})
	}
	lE = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(bJ)), 65535, base.Ui32(int32(1))))
	lF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if lF != 0 {
		goto a2
	}
a3:
	if hG != 1 {
		goto i
	}
	cl = m.G3
	if guarded && uint64(cl) >= m.MaxMem || !guarded && uint64(cl)|(m.MemSize.Load()-uint64(cl+4)) >= 1<<48 {
		panic(oob{})
	}
	lG = *(*int32)(unsafe.Add(a, uint64(cl)))
	if lG == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
a4:
	eO = am >> 63
	ja = base.I64_rem_u_s(am^eO-eO, int64(1000000))
	if guarded && uint64(c+848) >= m.MaxMem || !guarded && uint64(c+848)|(m.MemSize.Load()-uint64(c+848+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+848))) = ja
	if am < 0 {
		goto a5
	}
	jc = base.I64_div_u_s(am, int64(1000000))
	eQ = jc
a6:
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+848)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+840)) = eQ
	*(*int64)(unsafe.Add(a, uint64(c)+832)) = 169134
	eR = c + 832
	jd = m.G0
	eS = 16
	ar = jd - eS
	m.G0 = ar
	if guarded && uint64(ar) >= m.MaxMem || !guarded && uint64(ar)|(m.MemSize.Load()-uint64(ar+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ar)+8)) = eR
	m.StepsLeft = b - 1
	Fn1592(m, 169148, eR)
	a = m.M
	b = m.StepsLeft
	m.G0 = ar + eS
	cJ = 0
	je = base.I64_div_u_s(cJ-A, int64(1000000))
	if A < cJ {
		eT = cJ - je
		goto a7
	}
	jf = base.I64_div_u_s(A, int64(1000000))
	eT = jf
a7:
	eU = A >> 63
	jg = base.I64_rem_u_s(A^eU-eU, int64(1000000))
	*(*int64)(unsafe.Add(a, uint64(c+816))) = jg
	*(*int64)(unsafe.Add(a, uint64(c)+808)) = eT
	*(*int64)(unsafe.Add(a, uint64(c)+800)) = 169171
	eV = c + 800
	jh = m.G0
	eW = 16
	as = jh - eW
	m.G0 = as
	if guarded && uint64(as) >= m.MaxMem || !guarded && uint64(as)|(m.MemSize.Load()-uint64(as+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(as)+8)) = eV
	m.StepsLeft = b - 1
	Fn1592(m, 169148, eV)
	a = m.M
	b = m.StepsLeft
	m.G0 = as + eW
	cK = 0
	ji = base.I64_div_u_s(cK-bH, int64(1000000))
	if bH < cK {
		eX = cK - ji
		goto a8
	}
	jj = base.I64_div_u_s(bH, int64(1000000))
	eX = jj
a8:
	eY = bH >> 63
	jk = base.I64_rem_u_s(bH^eY-eY, int64(1000000))
	*(*int64)(unsafe.Add(a, uint64(c+784))) = jk
	*(*int64)(unsafe.Add(a, uint64(c)+776)) = eX
	*(*int64)(unsafe.Add(a, uint64(c)+768)) = 169185
	eZ = c + 768
	jl = m.G0
	e0 = 16
	at = jl - e0
	m.G0 = at
	if guarded && uint64(at) >= m.MaxMem || !guarded && uint64(at)|(m.MemSize.Load()-uint64(at+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(at)+8)) = eZ
	m.StepsLeft = b - 1
	Fn1592(m, 169148, eZ)
	a = m.M
	b = m.StepsLeft
	m.G0 = at + e0
	if ci != 0 {
		goto a9
	}
	hJ = -1
ba:
	*(*int32)(unsafe.Add(a, uint64(c+752))) = hJ
	*(*int64)(unsafe.Add(a, uint64(c)+744)) = ci
	*(*int64)(unsafe.Add(a, uint64(c)+736)) = 169224
	e3 = c + 736
	jm = m.G0
	e4 = 16
	ay = jm - e4
	m.G0 = ay
	if guarded && uint64(ay) >= m.MaxMem || !guarded && uint64(ay)|(m.MemSize.Load()-uint64(ay+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ay)+8)) = e3
	m.StepsLeft = b - 1
	Fn1592(m, 169239, e3)
	a = m.M
	b = m.StepsLeft
	m.G0 = ay + e4
	*(*int64)(unsafe.Add(a, uint64(c)+728)) = i0
	*(*int64)(unsafe.Add(a, uint64(c)+720)) = 169281
	e5 = c + 720
	jn = m.G0
	e6 = 16
	az = jn - e6
	m.G0 = az
	if guarded && uint64(az) >= m.MaxMem || !guarded && uint64(az)|(m.MemSize.Load()-uint64(az+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(az)+8)) = e5
	m.StepsLeft = b - 1
	Fn1592(m, 169292, e5)
	a = m.M
	b = m.StepsLeft
	m.G0 = az + e6
	*(*int32)(unsafe.Add(a, uint64(c)+712)) = lD
	*(*int64)(unsafe.Add(a, uint64(c)+704)) = 169323
	e7 = c + 704
	jo = m.G0
	e8 = 16
	aA = jo - e8
	m.G0 = aA
	if guarded && uint64(aA) >= m.MaxMem || !guarded && uint64(aA)|(m.MemSize.Load()-uint64(aA+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aA)+8)) = e7
	m.StepsLeft = b - 1
	Fn1592(m, 169333, e7)
	a = m.M
	b = m.StepsLeft
	m.G0 = aA + e8
	cL = 0
	jp = base.I64_div_u_s(cL-aq, int64(1000000))
	if aq < cL {
		e9 = cL - jp
		goto bb
	}
	jq = base.I64_div_u_s(aq, int64(1000000))
	e9 = jq
bb:
	fa = aq >> 63
	jr = base.I64_rem_u_s(aq^fa-fa, int64(1000000))
	*(*int64)(unsafe.Add(a, uint64(c+688))) = jr
	*(*int64)(unsafe.Add(a, uint64(c)+680)) = e9
	*(*int64)(unsafe.Add(a, uint64(c)+672)) = 169349
	fb = c + 672
	js = m.G0
	fc = 16
	aB = js - fc
	m.G0 = aB
	if guarded && uint64(aB) >= m.MaxMem || !guarded && uint64(aB)|(m.MemSize.Load()-uint64(aB+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aB)+8)) = fb
	m.StepsLeft = b - 1
	Fn1592(m, 169148, fb)
	a = m.M
	b = m.StepsLeft
	m.G0 = aB + fc
	cM = 0
	jt = base.I64_div_u_s(cM-B, int64(1000000))
	if B < cM {
		fd = cM - jt
		goto bc
	}
	ju = base.I64_div_u_s(B, int64(1000000))
	fd = ju
bc:
	fe = B >> 63
	jv = base.I64_rem_u_s(B^fe-fe, int64(1000000))
	*(*int64)(unsafe.Add(a, uint64(c+656))) = jv
	*(*int64)(unsafe.Add(a, uint64(c)+648)) = fd
	*(*int64)(unsafe.Add(a, uint64(c)+640)) = 169362
	ff = c + 640
	jw = m.G0
	fg = 16
	aC = jw - fg
	m.G0 = aC
	if guarded && uint64(aC) >= m.MaxMem || !guarded && uint64(aC)|(m.MemSize.Load()-uint64(aC+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aC)+8)) = ff
	m.StepsLeft = b - 1
	Fn1592(m, 169148, ff)
	a = m.M
	b = m.StepsLeft
	m.G0 = aC + fg
	bL = B - A
	if bL < 0 {
		goto bd
	}
	jy = base.I64_div_u_s(bL, int64(1000000))
	fi = jy
be:
	fj = bL >> 63
	jz = base.I64_rem_u_s(bL^fj-fj, int64(1000000))
	*(*int64)(unsafe.Add(a, uint64(c+624))) = jz
	*(*int64)(unsafe.Add(a, uint64(c)+616)) = fi
	*(*int64)(unsafe.Add(a, uint64(c)+608)) = 169377
	fk = c + 608
	jA = m.G0
	fl = 16
	aD = jA - fl
	m.G0 = aD
	if guarded && uint64(aD) >= m.MaxMem || !guarded && uint64(aD)|(m.MemSize.Load()-uint64(aD+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aD)+8)) = fk
	m.StepsLeft = b - 1
	Fn1592(m, 169148, fk)
	a = m.M
	b = m.StepsLeft
	m.G0 = aD + fl
	aE = 16
	if guarded && uint64(d+aE) >= m.MaxMem || !guarded && uint64(d+aE)|(m.MemSize.Load()-uint64(d+aE+4)) >= 1<<48 {
		panic(oob{})
	}
	lM = *(*int32)(unsafe.Add(a, uint64(d+aE)))
	*(*int32)(unsafe.Add(a, uint64(c)+600)) = lM
	*(*int64)(unsafe.Add(a, uint64(c)+592)) = 169398
	fm = c + 592
	jB = m.G0
	aF = jB - aE
	m.G0 = aF
	if guarded && uint64(aF) >= m.MaxMem || !guarded && uint64(aF)|(m.MemSize.Load()-uint64(aF+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aF)+8)) = fm
	m.StepsLeft = b - 1
	Fn1592(m, 169408, fm)
	a = m.M
	b = m.StepsLeft
	m.G0 = aF + aE
	lN = *(*int32)(unsafe.Add(a, uint64(d+24)))
	*(*int32)(unsafe.Add(a, uint64(c)+584)) = lN
	*(*int64)(unsafe.Add(a, uint64(c)+576)) = 169424
	fn = c + 576
	jC = m.G0
	fo = 16
	aG = jC - fo
	m.G0 = aG
	if guarded && uint64(aG) >= m.MaxMem || !guarded && uint64(aG)|(m.MemSize.Load()-uint64(aG+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aG)+8)) = fn
	m.StepsLeft = b - 1
	Fn1592(m, 169408, fn)
	a = m.M
	b = m.StepsLeft
	m.G0 = aG + fo
	lO = *(*int32)(unsafe.Add(a, uint64(d+20)))
	*(*int32)(unsafe.Add(a, uint64(c)+568)) = lO
	*(*int64)(unsafe.Add(a, uint64(c)+560)) = 169438
	fp = c + 560
	jD = m.G0
	fq = 16
	aH = jD - fq
	m.G0 = aH
	if guarded && uint64(aH) >= m.MaxMem || !guarded && uint64(aH)|(m.MemSize.Load()-uint64(aH+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aH)+8)) = fp
	m.StepsLeft = b - 1
	Fn1592(m, 169408, fp)
	a = m.M
	b = m.StepsLeft
	m.G0 = aH + fq
	lP = *(*int32)(unsafe.Add(a, uint64(d+28)))
	*(*int32)(unsafe.Add(a, uint64(c)+552)) = lP
	*(*int64)(unsafe.Add(a, uint64(c)+544)) = 169450
	fr = c + 544
	jE = m.G0
	fs = 16
	aI = jE - fs
	m.G0 = aI
	if guarded && uint64(aI) >= m.MaxMem || !guarded && uint64(aI)|(m.MemSize.Load()-uint64(aI+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aI)+8)) = fr
	m.StepsLeft = b - 1
	Fn1592(m, 169408, fr)
	a = m.M
	b = m.StepsLeft
	m.G0 = aI + fs
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	jF = *(*int64)(unsafe.Add(a, uint64(d)))
	*(*int64)(unsafe.Add(a, uint64(c)+536)) = jF
	*(*int64)(unsafe.Add(a, uint64(c)+528)) = 169475
	ft = c + 528
	jG = m.G0
	fu = 16
	aJ = jG - fu
	m.G0 = aJ
	if guarded && uint64(aJ) >= m.MaxMem || !guarded && uint64(aJ)|(m.MemSize.Load()-uint64(aJ+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aJ)+8)) = ft
	m.StepsLeft = b - 1
	Fn1592(m, 169480, ft)
	a = m.M
	b = m.StepsLeft
	m.G0 = aJ + fu
	if !guarded && uint64(d+160)|(m.MemSize.Load()-uint64(d+160+8)) >= 1<<48 {
		panic(oob{})
	}
	jH = *(*int64)(unsafe.Add(a, uint64(d+160)))
	*(*int64)(unsafe.Add(a, uint64(c)+520)) = jH
	*(*int64)(unsafe.Add(a, uint64(c)+512)) = 169512
	fv = c + 512
	jI = m.G0
	fw = 16
	aK = jI - fw
	m.G0 = aK
	if guarded && uint64(aK) >= m.MaxMem || !guarded && uint64(aK)|(m.MemSize.Load()-uint64(aK+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aK)+8)) = fv
	m.StepsLeft = b - 1
	Fn1592(m, 169521, fv)
	a = m.M
	b = m.StepsLeft
	m.G0 = aK + fw
	if !guarded && uint64(d+168)|(m.MemSize.Load()-uint64(d+168+8)) >= 1<<48 {
		panic(oob{})
	}
	jJ = *(*int64)(unsafe.Add(a, uint64(d+168)))
	*(*int64)(unsafe.Add(a, uint64(c)+504)) = jJ
	*(*int64)(unsafe.Add(a, uint64(c)+496)) = 169538
	fx = c + 496
	jK = m.G0
	fy = 16
	aL = jK - fy
	m.G0 = aL
	if guarded && uint64(aL) >= m.MaxMem || !guarded && uint64(aL)|(m.MemSize.Load()-uint64(aL+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aL)+8)) = fx
	m.StepsLeft = b - 1
	Fn1592(m, 169521, fx)
	a = m.M
	b = m.StepsLeft
	m.G0 = aL + fy
	if !guarded && uint64(d+176)|(m.MemSize.Load()-uint64(d+176+8)) >= 1<<48 {
		panic(oob{})
	}
	jL = *(*int64)(unsafe.Add(a, uint64(d+176)))
	*(*int64)(unsafe.Add(a, uint64(c)+488)) = jL
	*(*int64)(unsafe.Add(a, uint64(c)+480)) = 169551
	fz = c + 480
	jM = m.G0
	fA = 16
	aM = jM - fA
	m.G0 = aM
	if guarded && uint64(aM) >= m.MaxMem || !guarded && uint64(aM)|(m.MemSize.Load()-uint64(aM+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aM)+8)) = fz
	m.StepsLeft = b - 1
	Fn1592(m, 169521, fz)
	a = m.M
	b = m.StepsLeft
	m.G0 = aM + fA
	if !guarded && uint64(d+184)|(m.MemSize.Load()-uint64(d+184+4)) >= 1<<48 {
		panic(oob{})
	}
	lQ = *(*int32)(unsafe.Add(a, uint64(d+184)))
	*(*int32)(unsafe.Add(a, uint64(c)+472)) = lQ
	*(*int64)(unsafe.Add(a, uint64(c)+464)) = 169560
	fB = c + 464
	jN = m.G0
	fC = 16
	aN = jN - fC
	m.G0 = aN
	if guarded && uint64(aN) >= m.MaxMem || !guarded && uint64(aN)|(m.MemSize.Load()-uint64(aN+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aN)+8)) = fB
	m.StepsLeft = b - 1
	Fn1592(m, 169333, fB)
	a = m.M
	b = m.StepsLeft
	m.G0 = aN + fC
	if !guarded && uint64(d+200)|(m.MemSize.Load()-uint64(d+200+8)) >= 1<<48 {
		panic(oob{})
	}
	jO = *(*int64)(unsafe.Add(a, uint64(d+200)))
	*(*int64)(unsafe.Add(a, uint64(c)+456)) = jO
	*(*int64)(unsafe.Add(a, uint64(c)+448)) = 169569
	fD = c + 448
	jP = m.G0
	fE = 16
	aO = jP - fE
	m.G0 = aO
	if guarded && uint64(aO) >= m.MaxMem || !guarded && uint64(aO)|(m.MemSize.Load()-uint64(aO+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aO)+8)) = fD
	m.StepsLeft = b - 1
	Fn1592(m, 169480, fD)
	a = m.M
	b = m.StepsLeft
	m.G0 = aO + fE
	if !guarded && uint64(d+208)|(m.MemSize.Load()-uint64(d+208+8)) >= 1<<48 {
		panic(oob{})
	}
	jQ = *(*int64)(unsafe.Add(a, uint64(d+208)))
	*(*int64)(unsafe.Add(a, uint64(c)+440)) = jQ
	*(*int64)(unsafe.Add(a, uint64(c)+432)) = 169586
	fF = c + 432
	jR = m.G0
	fG = 16
	aP = jR - fG
	m.G0 = aP
	if guarded && uint64(aP) >= m.MaxMem || !guarded && uint64(aP)|(m.MemSize.Load()-uint64(aP+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aP)+8)) = fF
	m.StepsLeft = b - 1
	Fn1592(m, 169480, fF)
	a = m.M
	b = m.StepsLeft
	m.G0 = aP + fG
	if !guarded && uint64(d+216)|(m.MemSize.Load()-uint64(d+216+8)) >= 1<<48 {
		panic(oob{})
	}
	jS = *(*int64)(unsafe.Add(a, uint64(d+216)))
	*(*int64)(unsafe.Add(a, uint64(c)+424)) = jS
	*(*int64)(unsafe.Add(a, uint64(c)+416)) = 169603
	fH = c + 416
	jT = m.G0
	fI = 16
	aQ = jT - fI
	m.G0 = aQ
	if guarded && uint64(aQ) >= m.MaxMem || !guarded && uint64(aQ)|(m.MemSize.Load()-uint64(aQ+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aQ)+8)) = fH
	m.StepsLeft = b - 1
	Fn1592(m, 169480, fH)
	a = m.M
	b = m.StepsLeft
	m.G0 = aQ + fI
	if !guarded && uint64(d+264)|(m.MemSize.Load()-uint64(d+264+8)) >= 1<<48 {
		panic(oob{})
	}
	jU = *(*int64)(unsafe.Add(a, uint64(d+264)))
	*(*int64)(unsafe.Add(a, uint64(c)+408)) = jU
	*(*int64)(unsafe.Add(a, uint64(c)+400)) = 169624
	fJ = c + 400
	jV = m.G0
	fK = 16
	aR = jV - fK
	m.G0 = aR
	if guarded && uint64(aR) >= m.MaxMem || !guarded && uint64(aR)|(m.MemSize.Load()-uint64(aR+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aR)+8)) = fJ
	m.StepsLeft = b - 1
	Fn1592(m, 169521, fJ)
	a = m.M
	b = m.StepsLeft
	m.G0 = aR + fK
	if !guarded && uint64(d+352)|(m.MemSize.Load()-uint64(d+352+8)) >= 1<<48 {
		panic(oob{})
	}
	cm = *(*int64)(unsafe.Add(a, uint64(d+352)))
	if guarded && uint64(cm+320) >= m.MaxMem || !guarded && uint64(cm+320)|(m.MemSize.Load()-uint64(cm+320+8)) >= 1<<48 {
		panic(oob{})
	}
	jW = *(*int64)(unsafe.Add(a, uint64(cm+320)))
	*(*int64)(unsafe.Add(a, uint64(c)+392)) = jW
	*(*int64)(unsafe.Add(a, uint64(c)+384)) = 169644
	fL = c + 384
	jX = m.G0
	fM = 16
	aS = jX - fM
	m.G0 = aS
	if guarded && uint64(aS) >= m.MaxMem || !guarded && uint64(aS)|(m.MemSize.Load()-uint64(aS+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aS)+8)) = fL
	m.StepsLeft = b - 1
	Fn1592(m, 169480, fL)
	a = m.M
	b = m.StepsLeft
	m.G0 = aS + fM
	jY = *(*int64)(unsafe.Add(a, uint64(d+296)))
	*(*int64)(unsafe.Add(a, uint64(c)+376)) = jY
	*(*int64)(unsafe.Add(a, uint64(c)+368)) = 169656
	fN = c + 368
	jZ = m.G0
	fO = 16
	aT = jZ - fO
	m.G0 = aT
	if guarded && uint64(aT) >= m.MaxMem || !guarded && uint64(aT)|(m.MemSize.Load()-uint64(aT+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aT)+8)) = fN
	m.StepsLeft = b - 1
	Fn1592(m, 169521, fN)
	a = m.M
	b = m.StepsLeft
	m.G0 = aT + fO
	if !guarded && uint64(d+360)|(m.MemSize.Load()-uint64(d+360+4)) >= 1<<48 {
		panic(oob{})
	}
	lR = *(*int32)(unsafe.Add(a, uint64(d+360)))
	*(*int32)(unsafe.Add(a, uint64(c)+360)) = lR
	*(*int64)(unsafe.Add(a, uint64(c)+352)) = 169663
	fP = c + 352
	j0 = m.G0
	fQ = 16
	aU = j0 - fQ
	m.G0 = aU
	if guarded && uint64(aU) >= m.MaxMem || !guarded && uint64(aU)|(m.MemSize.Load()-uint64(aU+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aU)+8)) = fP
	m.StepsLeft = b - 1
	Fn1592(m, 169408, fP)
	a = m.M
	b = m.StepsLeft
	m.G0 = aU + fQ
	if !guarded && uint64(d+424)|(m.MemSize.Load()-uint64(d+424+1)) >= 1<<48 {
		panic(oob{})
	}
	lS = int32(*(*uint8)(unsafe.Add(a, uint64(d+424))))
	*(*int64)(unsafe.Add(a, uint64(c)+336)) = 169668
	*(*int32)(unsafe.Add(a, uint64(c)+344)) = lS & 1
	fR = c + 336
	j1 = m.G0
	fS = 16
	aV = j1 - fS
	m.G0 = aV
	if guarded && uint64(aV) >= m.MaxMem || !guarded && uint64(aV)|(m.MemSize.Load()-uint64(aV+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aV)+8)) = fR
	m.StepsLeft = b - 1
	Fn1592(m, 169408, fR)
	a = m.M
	b = m.StepsLeft
	m.G0 = aV + fS
	if !guarded && uint64(d+428)|(m.MemSize.Load()-uint64(d+428+4)) >= 1<<48 {
		panic(oob{})
	}
	lT = *(*int32)(unsafe.Add(a, uint64(d+428)))
	*(*int32)(unsafe.Add(a, uint64(c)+328)) = lT
	*(*int64)(unsafe.Add(a, uint64(c)+320)) = 169678
	fT = c + 320
	j2 = m.G0
	fU = 16
	aW = j2 - fU
	m.G0 = aW
	if guarded && uint64(aW) >= m.MaxMem || !guarded && uint64(aW)|(m.MemSize.Load()-uint64(aW+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aW)+8)) = fT
	m.StepsLeft = b - 1
	Fn1592(m, 169408, fT)
	a = m.M
	b = m.StepsLeft
	m.G0 = aW + fU
	bM = *(*int64)(unsafe.Add(a, uint64(d+352)))
	if bM == 11867392 {
		goto j
	}
	j3 = *(*int64)(unsafe.Add(a, uint64(bB)))
	if guarded && uint64(bM+256) >= m.MaxMem || !guarded && uint64(bM+256)|(m.MemSize.Load()-uint64(bM+256+8)) >= 1<<48 {
		panic(oob{})
	}
	j4 = *(*int64)(unsafe.Add(a, uint64(bM+256)))
	k = j3 + j4
	if k == -512 {
		goto j
	}
	if guarded && uint64(k+624) >= m.MaxMem || !guarded && uint64(k+624)|(m.MemSize.Load()-uint64(k+624+8)) >= 1<<48 {
		panic(oob{})
	}
	bN = *(*int64)(unsafe.Add(a, uint64(k+624)))
	if bN < 0 {
		goto bf
	}
	j6 = base.I64_div_u_s(bN, int64(1000000))
	fW = j6
bg:
	fX = bN >> 63
	j7 = base.I64_rem_u_s(bN^fX-fX, int64(1000000))
	*(*int64)(unsafe.Add(a, uint64(c+144))) = j7
	*(*int64)(unsafe.Add(a, uint64(c)+136)) = fW
	*(*int64)(unsafe.Add(a, uint64(c)+128)) = 171383
	fY = c + 128
	j8 = m.G0
	fZ = 16
	aX = j8 - fZ
	m.G0 = aX
	if guarded && uint64(aX) >= m.MaxMem || !guarded && uint64(aX)|(m.MemSize.Load()-uint64(aX+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aX)+8)) = fY
	m.StepsLeft = b - 1
	Fn1592(m, 171398, fY)
	a = m.M
	b = m.StepsLeft
	m.G0 = aX + fZ
	if !guarded && uint64(k+648)|(m.MemSize.Load()-uint64(k+648+8)) >= 1<<48 {
		panic(oob{})
	}
	bO = *(*int64)(unsafe.Add(a, uint64(k+648)))
	if bO < 0 {
		goto bh
	}
	ka = base.I64_div_u_s(bO, int64(1000000))
	f1 = ka
bi:
	f2 = bO >> 63
	kb = base.I64_rem_u_s(bO^f2-f2, int64(1000000))
	*(*int64)(unsafe.Add(a, uint64(c+112))) = kb
	*(*int64)(unsafe.Add(a, uint64(c)+104)) = f1
	*(*int64)(unsafe.Add(a, uint64(c)+96)) = 171422
	f3 = c + 96
	kc = m.G0
	f4 = 16
	aY = kc - f4
	m.G0 = aY
	if guarded && uint64(aY) >= m.MaxMem || !guarded && uint64(aY)|(m.MemSize.Load()-uint64(aY+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aY)+8)) = f3
	m.StepsLeft = b - 1
	Fn1592(m, 171398, f3)
	a = m.M
	b = m.StepsLeft
	m.G0 = aY + f4
	bP = *(*int64)(unsafe.Add(a, uint64(k+632)))
	if bP < 0 {
		goto bj
	}
	ke = base.I64_div_u_s(bP, int64(1000000))
	f6 = ke
bk:
	f7 = bP >> 63
	kf = base.I64_rem_u_s(bP^f7-f7, int64(1000000))
	*(*int64)(unsafe.Add(a, uint64(c+80))) = kf
	*(*int64)(unsafe.Add(a, uint64(c)+72)) = f6
	*(*int64)(unsafe.Add(a, uint64(c)+64)) = 171435
	f8 = c - -64
	kg = m.G0
	f9 = 16
	aZ = kg - f9
	m.G0 = aZ
	if guarded && uint64(aZ) >= m.MaxMem || !guarded && uint64(aZ)|(m.MemSize.Load()-uint64(aZ+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aZ)+8)) = f8
	m.StepsLeft = b - 1
	Fn1592(m, 171398, f8)
	a = m.M
	b = m.StepsLeft
	m.G0 = aZ + f9
	if guarded && uint64(k+512) >= m.MaxMem || !guarded && uint64(k+512)|(m.MemSize.Load()-uint64(k+512+8)) >= 1<<48 {
		panic(oob{})
	}
	kh = *(*int64)(unsafe.Add(a, uint64(k+512)))
	*(*int64)(unsafe.Add(a, uint64(c)+56)) = kh
	*(*int64)(unsafe.Add(a, uint64(c)+48)) = 171456
	ga = c + 48
	ki = m.G0
	gb = 16
	a0 = ki - gb
	m.G0 = a0
	if guarded && uint64(a0) >= m.MaxMem || !guarded && uint64(a0)|(m.MemSize.Load()-uint64(a0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a0)+8)) = ga
	m.StepsLeft = b - 1
	Fn1592(m, 169799, ga)
	a = m.M
	b = m.StepsLeft
	m.G0 = a0 + gb
	if !guarded && uint64(k+800)|(m.MemSize.Load()-uint64(k+800+8)) >= 1<<48 {
		panic(oob{})
	}
	kj = *(*int64)(unsafe.Add(a, uint64(k+800)))
	*(*int64)(unsafe.Add(a, uint64(c)+40)) = kj
	*(*int64)(unsafe.Add(a, uint64(c)+32)) = 171472
	gc = c + 32
	kk = m.G0
	gd = 16
	a1 = kk - gd
	m.G0 = a1
	if guarded && uint64(a1) >= m.MaxMem || !guarded && uint64(a1)|(m.MemSize.Load()-uint64(a1+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a1)+8)) = gc
	m.StepsLeft = b - 1
	Fn1592(m, 169799, gc)
	a = m.M
	b = m.StepsLeft
	m.G0 = a1 + gd
	if !guarded && uint64(k+816)|(m.MemSize.Load()-uint64(k+816+8)) >= 1<<48 {
		panic(oob{})
	}
	kl = *(*int64)(unsafe.Add(a, uint64(k+816)))
	*(*int64)(unsafe.Add(a, uint64(c)+24)) = kl
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = 171489
	cN = 16
	ge = c + cN
	km = m.G0
	a2 = km - cN
	m.G0 = a2
	if guarded && uint64(a2) >= m.MaxMem || !guarded && uint64(a2)|(m.MemSize.Load()-uint64(a2+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a2)+8)) = ge
	m.StepsLeft = b - 1
	Fn1592(m, 169799, ge)
	a = m.M
	b = m.StepsLeft
	m.G0 = a2 + cN
	kn = *(*int64)(unsafe.Add(a, uint64(k+808)))
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = kn
	*(*int64)(unsafe.Add(a, uint64(c))) = 171506
	ko = m.G0
	gf = 16
	a3 = ko - gf
	m.G0 = a3
	if guarded && uint64(a3) >= m.MaxMem || !guarded && uint64(a3)|(m.MemSize.Load()-uint64(a3+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a3)+8)) = c
	m.StepsLeft = b - 1
	Fn1592(m, 169799, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = a3 + gf
j:
	m.G0 = c + 1600
	kp = *(*int64)(unsafe.Add(a, uint64(bz)))
	if eg != kp+121712 {
		ag = eg
		goto aD
	}
	goto ay
aE:
	lu = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[12])), base.Ui32(b6), base.Ui32(b6+65536)))
	if lu == b6 {
		hE = 1
		goto aG
	}
	goto aF
aH:
	if guarded && uint64(d+352) >= m.MaxMem || !guarded && uint64(d+352)|(m.MemSize.Load()-uint64(d+352+8)) >= 1<<48 {
		panic(oob{})
	}
	ce = *(*int64)(unsafe.Add(a, uint64(d+352)))
	if guarded && uint64(ce) >= m.MaxMem || !guarded && uint64(ce)|(m.MemSize.Load()-uint64(ce+8)) >= 1<<48 {
		panic(oob{})
	}
	cf = *(*int64)(unsafe.Add(a, uint64(ce)))
	if guarded && uint64(cf+296) >= m.MaxMem || !guarded && uint64(cf+296)|(m.MemSize.Load()-uint64(cf+296+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(a, uint64(cf+296)))
	cE = 0
	el = 11868336
	em = 4096
	if u == cE {
		goto k
	}
	if guarded && uint64(u+8) >= m.MaxMem || !guarded && uint64(u+8)|(m.MemSize.Load()-uint64(u+8+8)) >= 1<<48 {
		panic(oob{})
	}
	en = *(*int64)(unsafe.Add(a, uint64(u+8)))
	if en == 0 {
		goto bl
	}
	bC = en
bm:
	if guarded && uint64(bC+80) >= m.MaxMem || !guarded && uint64(bC+80)|(m.MemSize.Load()-uint64(bC+80+8)) >= 1<<48 {
		panic(oob{})
	}
	bD = *(*int64)(unsafe.Add(a, uint64(bC+80)))
	if guarded && uint64(bD+8) >= m.MaxMem || !guarded && uint64(bD+8)|(m.MemSize.Load()-uint64(bD+8+1)) >= 1<<48 {
		panic(oob{})
	}
	lv = int32(*(*uint8)(unsafe.Add(a, uint64(bD+8))))
	if lv&16 != 0 {
		goto k
	}
	eo = bD + 200
	m.StepsLeft = b - 1
	iS = Fn1539(m, eo)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	lw = Fn5785(m, u, cE, el, em)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1542(m, eo, iS)
	a = m.M
	b = m.StepsLeft
bn:
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+1456)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+1448)) = 11868336
	*(*int32)(unsafe.Add(a, uint64(c)+1440)) = h
	ep = c + 1440
	iT = m.G0
	eq = 16
	ai = iT - eq
	m.G0 = ai
	if guarded && uint64(ai) >= m.MaxMem || !guarded && uint64(ai)|(m.MemSize.Load()-uint64(ai+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ai)+8)) = ep
	m.StepsLeft = b - 1
	Fn1592(m, 169092, ep)
	a = m.M
	b = m.StepsLeft
	m.G0 = ai + eq
	iU = 0
	ly = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[12]), 65535, base.Ui32(int32(1))))
	lz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if lz != 0 {
		goto bo
	}
bp:
	goto aM
k:
	m.StepsLeft = b - 1
	lx = Fn5785(m, u, cE, el, em)
	a = m.M
	b = m.StepsLeft
	goto bn
bl:
	bC = u
	goto bm
bo:
	m.StepsLeft = b - 1
	Fn227(m, 11868328)
	a = m.M
	b = m.StepsLeft
	goto bp
g:
	m.StepsLeft = b - 1
	lC = Fn5785(m, v, cG, cF, er)
	a = m.M
	b = m.StepsLeft
	goto aK
aI:
	bE = v
	goto aJ
aN:
	ak = ex
	goto aO
aP:
	if guarded && uint64(ak - -64) >= m.MaxMem || !guarded && uint64(ak - -64)|(m.MemSize.Load()-uint64(ak - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	iX = *(*int64)(unsafe.Add(a, uint64(ak - -64)))
	A = iX
	goto aQ
aR:
	al = ez
	goto aS
aT:
	if guarded && uint64(al+56) >= m.MaxMem || !guarded && uint64(al+56)|(m.MemSize.Load()-uint64(al+56+8)) >= 1<<48 {
		panic(oob{})
	}
	iY = *(*int64)(unsafe.Add(a, uint64(al+56)))
	am = iY
	goto aU
aV:
	an = eC
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(an+8) >= m.MaxMem || !guarded && uint64(an+8)|(m.MemSize.Load()-uint64(an+8+8)) >= 1<<48 {
		panic(oob{})
	}
	eD = *(*int64)(unsafe.Add(a, uint64(an+8)))
	if eD != 0 {
		an = eD
		goto bq
	}
	cH = an
	goto aW
aX:
	ao = eE
	goto aY
aZ:
	B = -1
	goto a0
br:
	if hH == 0 {
		bI = 0
		goto a
	}
	if !guarded && uint64(o+136)|(m.MemSize.Load()-uint64(o+136+8)) >= 1<<48 {
		panic(oob{})
	}
	i5 = *(*int64)(unsafe.Add(a, uint64(o+136)))
	i6 = *(*int64)(unsafe.Add(a, uint64(d+48)))
	bI = i5 - i6
	goto a
bs:
	if guarded && uint64(o+16) >= m.MaxMem || !guarded && uint64(o+16)|(m.MemSize.Load()-uint64(o+16+8)) >= 1<<48 {
		panic(oob{})
	}
	eH = *(*int64)(unsafe.Add(a, uint64(o+16)))
	eI = 2
	eJ = int64(*(*uint32)(unsafe.Add(a, uint64(d+56))))
	eK = int64(uint64(eH) >> (uint(eJ) % 64))
	if uint64(eK) <= uint64(eI) {
		goto bt
	}
	eL = eK
bu:
	if eJ == 0 {
		goto bv
	}
	cI = eL
bw:
	if !guarded && uint64(o+136)|(m.MemSize.Load()-uint64(o+136+8)) >= 1<<48 {
		panic(oob{})
	}
	i2 = *(*int64)(unsafe.Add(a, uint64(o+136)))
	i3 = *(*int64)(unsafe.Add(a, uint64(d+48)))
	cj = cI + ap
	ck = cI*(i2-i3) + eF
	goto h
a1:
	if guarded && uint64(o+104) >= m.MaxMem || !guarded && uint64(o+104)|(m.MemSize.Load()-uint64(o+104+1)) >= 1<<48 {
		panic(oob{})
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint64(o+104))))
	if ap == 0 {
		goto br
	}
	eF = *(*int64)(unsafe.Add(a, uint64(d+32)))
	if hH != 0 {
		goto bs
	}
	cj = ap
	ck = eF
	goto h
bt:
	eL = eI
	goto bu
bv:
	cI = eH
	goto bw
a2:
	m.StepsLeft = b - 1
	Fn227(m, bJ)
	a = m.M
	b = m.StepsLeft
	goto a3
i:
	m.G2 = hG
	goto a4
a5:
	eP = 0
	jb = base.I64_div_u_s(eP-am, int64(1000000))
	eQ = eP - jb
	goto a6
a9:
	e1 = ci >> 63
	bK = ci ^ e1 - e1
	lH = base.B2i32(4294967295 < uint64(bK))
	if 4294967295 < uint64(bK) {
		goto bx
	}
	c4 = 31
by:
	if 4294967295 < uint64(bK) {
		goto bz
	}
	au = bK << 32
bA:
	lI = base.B2i32(uint64(au) < 281474976710656)
	if uint64(au) < 281474976710656 {
		goto bB
	}
	c5 = c4
bC:
	if uint64(au) < 281474976710656 {
		goto bD
	}
	av = au
bE:
	lJ = base.B2i32(uint64(av) < 72057594037927936)
	if uint64(av) < 72057594037927936 {
		goto bF
	}
	c6 = c5
bG:
	if uint64(av) < 72057594037927936 {
		goto bH
	}
	aw = av
bI:
	lK = base.B2i32(uint64(aw) < 1152921504606846976)
	if uint64(aw) < 1152921504606846976 {
		goto bJ
	}
	c7 = c6
bK:
	if uint64(aw) < 1152921504606846976 {
		goto bL
	}
	ax = aw
bM:
	lL = base.B2i32(uint64(ax) < 4611686018427387904)
	if uint64(ax) < 4611686018427387904 {
		goto bN
	}
	hI = c7
bO:
	if uint64(ax) < 4611686018427387904 {
		goto bP
	}
	e2 = ax
bQ:
	hJ = hI - base.B2i32(0 <= e2)
	goto ba
bx:
	c4 = 63
	goto by
bz:
	au = bK
	goto bA
bB:
	c5 = c4 - 16
	goto bC
bD:
	av = au << 16
	goto bE
bF:
	c6 = c5 - 8
	goto bG
bH:
	aw = av << 8
	goto bI
bJ:
	c7 = c6 - 4
	goto bK
bL:
	ax = aw << 4
	goto bM
bN:
	hI = c7 - 2
	goto bO
bP:
	e2 = ax << 2
	goto bQ
bd:
	fh = 0
	jx = base.I64_div_u_s(fh-bL, int64(1000000))
	fi = fh - jx
	goto be
bf:
	fV = 0
	j5 = base.I64_div_u_s(fV-bN, int64(1000000))
	fW = fV - j5
	goto bg
bh:
	f0 = 0
	j9 = base.I64_div_u_s(f0-bO, int64(1000000))
	f1 = f0 - j9
	goto bi
bj:
	f5 = 0
	kd = base.I64_div_u_s(f5-bP, int64(1000000))
	f6 = f5 - kd
	goto bk
az:
	gg = m.G0
	r = gg + -64
	m.G0 = r
	gh = 0
	kq = m.G0
	gi = 16
	a4 = kq - gi
	m.G0 = a4
	if guarded && uint64(a4) >= m.MaxMem || !guarded && uint64(a4)|(m.MemSize.Load()-uint64(a4+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a4)+8)) = gh
	m.StepsLeft = b - 1
	Fn1592(m, 169073, gh)
	a = m.M
	b = m.StepsLeft
	m.G0 = a4 + gi
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+20)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(r)+16)) = h
	gj = 16
	gk = gg + -48
	kr = m.G0
	a5 = kr - gj
	m.G0 = a5
	if guarded && uint64(a5) >= m.MaxMem || !guarded && uint64(a5)|(m.MemSize.Load()-uint64(a5+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a5)+8)) = gk
	m.StepsLeft = b - 1
	Fn1592(m, 169705, gk)
	a = m.M
	b = m.StepsLeft
	m.G0 = a5 + gj
	if guarded && uint64(bQ+121232) >= m.MaxMem || !guarded && uint64(bQ+121232)|(m.MemSize.Load()-uint64(bQ+121232+4)) >= 1<<48 {
		panic(oob{})
	}
	ks = int64(*(*uint32)(unsafe.Add(a, uint64(bQ+121232))))
	*(*int64)(unsafe.Add(a, uint64(r)+8)) = ks
	*(*int64)(unsafe.Add(a, uint64(r))) = 169719
	kt = m.G0
	gl = 16
	a6 = kt - gl
	m.G0 = a6
	if guarded && uint64(a6) >= m.MaxMem || !guarded && uint64(a6)|(m.MemSize.Load()-uint64(a6+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a6)+8)) = r
	m.StepsLeft = b - 1
	Fn1592(m, 169521, r)
	a = m.M
	b = m.StepsLeft
	m.G0 = a6 + gl
	m.G0 = r - -64
	goto aA
aB:
	bg = gD
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = bg + 712
	if guarded && uint64(bR) >= m.MaxMem || !guarded && uint64(bR)|(m.MemSize.Load()-uint64(bR+8)) >= 1<<48 {
		panic(oob{})
	}
	kI = *(*int64)(unsafe.Add(a, uint64(bR)))
	bS = kI + 16
	if guarded && uint64(bS) >= m.MaxMem || !guarded && uint64(bS)|(m.MemSize.Load()-uint64(bS+8)) >= 1<<48 {
		panic(oob{})
	}
	gE = *(*int64)(unsafe.Add(a, uint64(bS)))
	if gE != bS {
		goto bS
	}
bT:
	if guarded && uint64(bg) >= m.MaxMem || !guarded && uint64(bg)|(m.MemSize.Load()-uint64(bg+8)) >= 1<<48 {
		panic(oob{})
	}
	hi = *(*int64)(unsafe.Add(a, uint64(bg)))
	if hi != 1180352 {
		bg = hi
		goto bR
	}
	goto aC
bS:
	f = gE
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(f-1260) >= m.MaxMem || !guarded && uint64(f-1260)|(m.MemSize.Load()-uint64(f-1260+4)) >= 1<<48 {
		panic(oob{})
	}
	lU = *(*int32)(unsafe.Add(a, uint64(f-1260)))
	if h == lU {
		goto bV
	}
bW:
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	hh = *(*int64)(unsafe.Add(a, uint64(f)))
	lg = *(*int64)(unsafe.Add(a, uint64(bR)))
	if hh != lg+16 {
		f = hh
		goto bU
	}
	goto bT
bV:
	kJ = *(*int64)(unsafe.Add(a, uint64(i+118992)))
	if kJ != f-1272 {
		goto bX
	}
	gH = 0
	kL = m.G0
	gI = 16
	bi = kL - gI
	m.G0 = bi
	if guarded && uint64(bi) >= m.MaxMem || !guarded && uint64(bi)|(m.MemSize.Load()-uint64(bi+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bi)+8)) = gH
	m.StepsLeft = b - 1
	Fn1592(m, 172913, gH)
	a = m.M
	b = m.StepsLeft
	m.G0 = bi + gI
bY:
	if guarded && uint64(f-1128) >= m.MaxMem || !guarded && uint64(f-1128)|(m.MemSize.Load()-uint64(f-1128+8)) >= 1<<48 {
		panic(oob{})
	}
	kM = *(*int64)(unsafe.Add(a, uint64(f-1128)))
	if guarded && uint64(f-168) >= m.MaxMem || !guarded && uint64(f-168)|(m.MemSize.Load()-uint64(f-168+4)) >= 1<<48 {
		panic(oob{})
	}
	lZ = *(*int32)(unsafe.Add(a, uint64(f-168)))
	if guarded && uint64(f-1008) >= m.MaxMem || !guarded && uint64(f-1008)|(m.MemSize.Load()-uint64(f-1008+8)) >= 1<<48 {
		panic(oob{})
	}
	bU = *(*int64)(unsafe.Add(a, uint64(f-1008)))
	if bU < 0 {
		goto bZ
	}
	kO = base.I64_div_u_s(bU, int64(1000000))
	gK = kO
b0:
	gL = bU >> 63
	kP = base.I64_rem_u_s(bU^gL-gL, int64(1000000))
	kQ = m.G0
	s = kQ - 16
	m.G0 = s
	cP = *(*int64)(unsafe.Add(a, uint64(i+119144)))
	cQ = *(*int64)(unsafe.Add(a, uint64(i+119136)))
	if guarded && uint64(f-1144+136) >= m.MaxMem || !guarded && uint64(f-1144+136)|(m.MemSize.Load()-uint64(f-1144+136+8)) >= 1<<48 {
		panic(oob{})
	}
	kR = *(*int64)(unsafe.Add(a, uint64(f-1144+136)))
	p = *(*int64)(unsafe.Add(a, uint64(i+119184)))
	if p == 0 {
		cp = cP
		cS = cQ
		goto l
	}
	if guarded && uint64(p+104) >= m.MaxMem || !guarded && uint64(p+104)|(m.MemSize.Load()-uint64(p+104+1)) >= 1<<48 {
		panic(oob{})
	}
	l1 = int32(*(*uint8)(unsafe.Add(a, uint64(p+104))))
	if l1 == 0 {
		cp = cP
		cS = cQ
		goto l
	}
	if guarded && uint64(p+16) >= m.MaxMem || !guarded && uint64(p+16)|(m.MemSize.Load()-uint64(p+16+8)) >= 1<<48 {
		panic(oob{})
	}
	gM = *(*int64)(unsafe.Add(a, uint64(p+16)))
	gN = 2
	gO = int64(*(*uint32)(unsafe.Add(a, uint64(i+119160))))
	gP = int64(uint64(gM) >> (uint(gO) % 64))
	if uint64(gP) <= uint64(gN) {
		goto b1
	}
	gQ = gP
b2:
	if gO == 0 {
		goto b3
	}
	cR = gQ
b4:
	if !guarded && uint64(p+136)|(m.MemSize.Load()-uint64(p+136+8)) >= 1<<48 {
		panic(oob{})
	}
	kS = *(*int64)(unsafe.Add(a, uint64(p+136)))
	kT = *(*int64)(unsafe.Add(a, uint64(i+119152)))
	cp = cP + cR
	cS = cR*(kS-kT) + cQ
l:
	kU = *(*int64)(unsafe.Add(a, uint64(i+119152)))
	cT = kR - kU
	cU = 63
	m.StepsLeft = b - 1
	Fn16473(m, s, cT, cT>>(uint(cU)%64), cp, cp>>(uint(cU)%64))
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+8)) >= 1<<48 {
		panic(oob{})
	}
	gR = *(*int64)(unsafe.Add(a, uint64(s)))
	if !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+16)) >= 1<<48 {
		panic(oob{})
	}
	kV = *(*int64)(unsafe.Add(a, uint64(s)+8))
	m.G0 = s + 16
	if kV != gR>>(uint(cU)%64) {
		goto b5
	}
	hO = base.B2i32(gR <= cS)
b6:
	if guarded && uint64(f-1088) >= m.MaxMem || !guarded && uint64(f-1088)|(m.MemSize.Load()-uint64(f-1088+8)) >= 1<<48 {
		panic(oob{})
	}
	bV = *(*int64)(unsafe.Add(a, uint64(f-1088)))
	if bV < 0 {
		goto b7
	}
	kX = base.I64_div_u_s(bV, int64(1000000))
	gT = kX
b8:
	gU = bV >> 63
	kY = base.I64_rem_u_s(bV^gU-gU, int64(1000000))
	if guarded && uint64(f-1037) >= m.MaxMem || !guarded && uint64(f-1037)|(m.MemSize.Load()-uint64(f-1037+1)) >= 1<<48 {
		panic(oob{})
	}
	l2 = int32(*(*uint8)(unsafe.Add(a, uint64(f-1037))))
	if guarded && uint64(f-984) >= m.MaxMem || !guarded && uint64(f-984)|(m.MemSize.Load()-uint64(f-984+8)) >= 1<<48 {
		panic(oob{})
	}
	bW = *(*int64)(unsafe.Add(a, uint64(f-984)))
	if bW < 0 {
		goto b9
	}
	k0 = base.I64_div_u_s(bW, int64(1000000))
	gW = k0
ca:
	if hO != 0 {
		goto cb
	}
	hP = 78
cc:
	if l2 != 0 {
		goto cd
	}
	hQ = 32
ce:
	gX = bW >> 63
	k1 = base.I64_rem_u_s(bW^gX-gX, int64(1000000))
	if guarded && uint64(f-1024) >= m.MaxMem || !guarded && uint64(f-1024)|(m.MemSize.Load()-uint64(f-1024+8)) >= 1<<48 {
		panic(oob{})
	}
	bX = *(*int64)(unsafe.Add(a, uint64(f-1024)))
	if bX < 0 {
		goto cf
	}
	k3 = base.I64_div_u_s(bX, int64(1000000))
	gZ = k3
cg:
	if guarded && uint64(f+104) >= m.MaxMem || !guarded && uint64(f+104)|(m.MemSize.Load()-uint64(f+104+8)) >= 1<<48 {
		panic(oob{})
	}
	k4 = *(*int64)(unsafe.Add(a, uint64(f+104)))
	if guarded && uint64(f+96) >= m.MaxMem || !guarded && uint64(f+96)|(m.MemSize.Load()-uint64(f+96+8)) >= 1<<48 {
		panic(oob{})
	}
	k5 = *(*int64)(unsafe.Add(a, uint64(f+96)))
	if guarded && uint64(f-1164) >= m.MaxMem || !guarded && uint64(f-1164)|(m.MemSize.Load()-uint64(f-1164+4)) >= 1<<48 {
		panic(oob{})
	}
	l3 = *(*int32)(unsafe.Add(a, uint64(f-1164)))
	*(*int32)(unsafe.Add(a, uint64(e+224))) = l3
	*(*int64)(unsafe.Add(a, uint64(e+200))) = gZ
	*(*int64)(unsafe.Add(a, uint64(e+192))) = k1
	*(*int64)(unsafe.Add(a, uint64(e+184))) = gW
	*(*int32)(unsafe.Add(a, uint64(e+176))) = hQ
	*(*int64)(unsafe.Add(a, uint64(e+168))) = kY
	*(*int64)(unsafe.Add(a, uint64(e+160))) = gT
	*(*int32)(unsafe.Add(a, uint64(e+152))) = hP
	*(*int64)(unsafe.Add(a, uint64(e+144))) = kP
	*(*int64)(unsafe.Add(a, uint64(e+136))) = gK
	*(*int64)(unsafe.Add(a, uint64(e+128))) = kM
	*(*int64)(unsafe.Add(a, uint64(e+216))) = k4 + k5
	g0 = bX >> 63
	k6 = base.I64_rem_u_s(bX^g0-g0, int64(1000000))
	*(*int64)(unsafe.Add(a, uint64(e+208))) = k6
	*(*int32)(unsafe.Add(a, uint64(e)+120)) = lZ
	*(*int64)(unsafe.Add(a, uint64(e)+112)) = f + 256
	g1 = e + 112
	k7 = m.G0
	g2 = 16
	bj = k7 - g2
	m.G0 = bj
	if guarded && uint64(bj) >= m.MaxMem || !guarded && uint64(bj)|(m.MemSize.Load()-uint64(bj+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bj)+8)) = g1
	m.StepsLeft = b - 1
	Fn1592(m, 173010, g1)
	a = m.M
	b = m.StepsLeft
	m.G0 = bj + g2
	bk = 0
	*(*int64)(unsafe.Add(a, uint64(e+104))) = bk
	*(*int64)(unsafe.Add(a, uint64(e+96))) = bk
	*(*int64)(unsafe.Add(a, uint64(e+88))) = bk
	*(*int64)(unsafe.Add(a, uint64(e+80))) = bk
	*(*int64)(unsafe.Add(a, uint64(e)+72)) = bk
	*(*int64)(unsafe.Add(a, uint64(e)+64)) = bk
	g3 = e - -64
	k8 = m.G0
	g4 = 16
	bl = k8 - g4
	m.G0 = bl
	if guarded && uint64(bl) >= m.MaxMem || !guarded && uint64(bl)|(m.MemSize.Load()-uint64(bl+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bl)+8)) = g3
	m.StepsLeft = b - 1
	Fn1592(m, 173130, g3)
	a = m.M
	b = m.StepsLeft
	m.G0 = bl + g4
	k9 = 11868328
	if !guarded && m.MemSize.Load() < uint64(_consts[11]) {
		panic(oob{})
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[12]))
	if int32(uint32(b9)>>16) == b9&65535 {
		goto ch
	}
ci:
	hR = 0
cj:
	if hR != 0 {
		goto ck
	}
	cW = e + 864
	base.MemoryFill64(m, cW, int32(0), int64(128))
	if guarded && uint64(f-488) >= m.MaxMem || !guarded && uint64(f-488)|(m.MemSize.Load()-uint64(f-488+8)) >= 1<<48 {
		panic(oob{})
	}
	cs = *(*int64)(unsafe.Add(a, uint64(f-488)))
	if guarded && uint64(cs) >= m.MaxMem || !guarded && uint64(cs)|(m.MemSize.Load()-uint64(cs+8)) >= 1<<48 {
		panic(oob{})
	}
	ct = *(*int64)(unsafe.Add(a, uint64(cs)))
	if guarded && uint64(ct+296) >= m.MaxMem || !guarded && uint64(ct+296)|(m.MemSize.Load()-uint64(ct+296+8)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(a, uint64(ct+296)))
	cX = 0
	hb = 125
	if y == cX {
		goto m
	}
	if guarded && uint64(y+8) >= m.MaxMem || !guarded && uint64(y+8)|(m.MemSize.Load()-uint64(y+8+8)) >= 1<<48 {
		panic(oob{})
	}
	hc = *(*int64)(unsafe.Add(a, uint64(y+8)))
	if hc == 0 {
		goto cl
	}
	b0 = hc
cm:
	if guarded && uint64(b0+80) >= m.MaxMem || !guarded && uint64(b0+80)|(m.MemSize.Load()-uint64(b0+80+8)) >= 1<<48 {
		panic(oob{})
	}
	b1 = *(*int64)(unsafe.Add(a, uint64(b0+80)))
	if guarded && uint64(b1+8) >= m.MaxMem || !guarded && uint64(b1+8)|(m.MemSize.Load()-uint64(b1+8+1)) >= 1<<48 {
		panic(oob{})
	}
	ma = int32(*(*uint8)(unsafe.Add(a, uint64(b1+8))))
	if ma&16 != 0 {
		goto m
	}
	hd = b1 + 200
	m.StepsLeft = b - 1
	ld = Fn1539(m, hd)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	mb = Fn5785(m, y, cX, cW, hb)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1542(m, hd, ld)
	a = m.M
	b = m.StepsLeft
cn:
	if guarded {
		if uint64(_consts[13]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(dK)+uint64(_consts[14]) >= m.MaxMem {
			panic(oob{})
		}
	}
	z = 0
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(169109+z)|(m.MemSize.Load()-uint64(169109+z+1)) >= 1<<48 {
		panic(oob{})
	}
	hS = int32(*(*uint8)(unsafe.Add(a, uint64(169109+z))))
	if !guarded && uint64(e+988+z)|(m.MemSize.Load()-uint64(e+988+z+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e+988+z))) = uint8(hS)
	if hS != 0 {
		z = z + 1
		goto co
	}
	*(*int64)(unsafe.Add(a, uint64(e))) = e + 864
	le = m.G0
	he = 16
	bn = le - he
	m.G0 = bn
	if guarded && uint64(bn) >= m.MaxMem || !guarded && uint64(bn)|(m.MemSize.Load()-uint64(bn+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bn)+8)) = e
	m.StepsLeft = b - 1
	Fn1592(m, 173179, e)
	a = m.M
	b = m.StepsLeft
	m.G0 = bn + he
cp:
	hf = 0
	lf = m.G0
	hg = 16
	bo = lf - hg
	m.G0 = bo
	if guarded && uint64(bo) >= m.MaxMem || !guarded && uint64(bo)|(m.MemSize.Load()-uint64(bo+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bo)+8)) = hf
	m.StepsLeft = b - 1
	Fn1592(m, 169073, hf)
	a = m.M
	b = m.StepsLeft
	m.G0 = bo + hg
	goto bW
bX:
	if guarded && uint64(f-1248) >= m.MaxMem || !guarded && uint64(f-1248)|(m.MemSize.Load()-uint64(f-1248+4)) >= 1<<48 {
		panic(oob{})
	}
	c8 = *(*int32)(unsafe.Add(a, uint64(f-1248)))
	if c8&36864 == 0 {
		goto cq
	}
	b7 = 2
cr:
	lW = base.B2i32(uint32(b7) < 16)
	if uint32(b7) < 16 {
		goto cs
	}
	da = 8
ct:
	if uint32(b7) < 16 {
		goto cu
	}
	hL = 24
cv:
	b8 = b7 << (uint(hL) % 32)
	lX = base.B2i32(1073741823 < uint32(b8))
	if 1073741823 < uint32(b8) {
		goto cw
	}
	hM = da - 2
cx:
	if 1073741823 < uint32(b8) {
		goto cy
	}
	hN = b8 << 2
cz:
	bT = base.I64_extend_i32_u(hM - base.B2i32(-4 < hN))
cA:
	if guarded && uint64(bT+173192) >= m.MaxMem || !guarded && uint64(bT+173192)|(m.MemSize.Load()-uint64(bT+173192+1)) >= 1<<48 {
		panic(oob{})
	}
	lY = int32(*(*uint8)(unsafe.Add(a, uint64(bT+173192))))
	*(*int32)(unsafe.Add(a, uint64(e)+416)) = lY
	gF = e + 416
	kK = m.G0
	gG = 16
	bh = kK - gG
	m.G0 = bh
	if guarded && uint64(bh) >= m.MaxMem || !guarded && uint64(bh)|(m.MemSize.Load()-uint64(bh+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bh)+8)) = gF
	m.StepsLeft = b - 1
	Fn1592(m, 172922, gF)
	a = m.M
	b = m.StepsLeft
	m.G0 = bh + gG
	goto bY
cq:
	if guarded && uint64(f-272) >= m.MaxMem || !guarded && uint64(f-272)|(m.MemSize.Load()-uint64(f-272+4)) >= 1<<48 {
		panic(oob{})
	}
	lV = *(*int32)(unsafe.Add(a, uint64(f-272)))
	hK = 1026
	if c8&hK == hK {
		goto cB
	}
	c9 = (lV | c8) & 127
cC:
	if c9 == 0 {
		bT = 0
		goto cA
	}
	b7 = c9
	goto cr
cB:
	c9 = 128
	goto cC
cs:
	da = 4
	goto ct
cu:
	hL = 28
	goto cv
cw:
	hM = da
	goto cx
cy:
	hN = b8
	goto cz
bZ:
	gJ = 0
	kN = base.I64_div_u_s(gJ-bU, int64(1000000))
	gK = gJ - kN
	goto b0
b1:
	gQ = gN
	goto b2
b3:
	cR = gM
	goto b4
b5:
	hO = base.B2i32(cT <= 0)
	goto b6
b7:
	gS = 0
	kW = base.I64_div_u_s(gS-bV, int64(1000000))
	gT = gS - kW
	goto b8
b9:
	gV = 0
	kZ = base.I64_div_u_s(gV-bW, int64(1000000))
	gW = gV - kZ
	goto ca
cb:
	hP = 69
	goto cc
cd:
	hQ = 83
	goto ce
cf:
	gY = 0
	k2 = base.I64_div_u_s(gY-bX, int64(1000000))
	gZ = gY - k2
	goto cg
ch:
	l4 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[12])), base.Ui32(b9), base.Ui32(b9+65536)))
	if l4 == b9 {
		hR = 1
		goto cj
	}
	goto ci
ck:
	if guarded && uint64(f-488) >= m.MaxMem || !guarded && uint64(f-488)|(m.MemSize.Load()-uint64(f-488+8)) >= 1<<48 {
		panic(oob{})
	}
	cq = *(*int64)(unsafe.Add(a, uint64(f-488)))
	if guarded && uint64(cq) >= m.MaxMem || !guarded && uint64(cq)|(m.MemSize.Load()-uint64(cq+8)) >= 1<<48 {
		panic(oob{})
	}
	cr = *(*int64)(unsafe.Add(a, uint64(cq)))
	if guarded && uint64(cr+296) >= m.MaxMem || !guarded && uint64(cr+296)|(m.MemSize.Load()-uint64(cr+296+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, uint64(cr+296)))
	cV = 0
	g5 = 11868336
	g6 = 4096
	if x == cV {
		goto n
	}
	if guarded && uint64(x+8) >= m.MaxMem || !guarded && uint64(x+8)|(m.MemSize.Load()-uint64(x+8+8)) >= 1<<48 {
		panic(oob{})
	}
	g7 = *(*int64)(unsafe.Add(a, uint64(x+8)))
	if g7 == 0 {
		goto cD
	}
	bY = g7
cE:
	if guarded && uint64(bY+80) >= m.MaxMem || !guarded && uint64(bY+80)|(m.MemSize.Load()-uint64(bY+80+8)) >= 1<<48 {
		panic(oob{})
	}
	bZ = *(*int64)(unsafe.Add(a, uint64(bY+80)))
	if guarded && uint64(bZ+8) >= m.MaxMem || !guarded && uint64(bZ+8)|(m.MemSize.Load()-uint64(bZ+8+1)) >= 1<<48 {
		panic(oob{})
	}
	l5 = int32(*(*uint8)(unsafe.Add(a, uint64(bZ+8))))
	if l5&16 != 0 {
		goto n
	}
	g8 = bZ + 200
	m.StepsLeft = b - 1
	la = Fn1539(m, g8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	l6 = Fn5785(m, x, cV, g5, g6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1542(m, g8, la)
	a = m.M
	b = m.StepsLeft
cF:
	*(*int64)(unsafe.Add(a, uint64(e)+32)) = 11868336
	g9 = e + 32
	lb = m.G0
	ha = 16
	bm = lb - ha
	m.G0 = bm
	if guarded && uint64(bm) >= m.MaxMem || !guarded && uint64(bm)|(m.MemSize.Load()-uint64(bm+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bm)+8)) = g9
	m.StepsLeft = b - 1
	Fn1592(m, 173179, g9)
	a = m.M
	b = m.StepsLeft
	m.G0 = bm + ha
	lc = 0
	l8 = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[12]), 65535, base.Ui32(int32(1))))
	l9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if l9 != 0 {
		goto cG
	}
cH:
	goto cp
n:
	m.StepsLeft = b - 1
	l7 = Fn5785(m, x, cV, g5, g6)
	a = m.M
	b = m.StepsLeft
	goto cF
cD:
	bY = x
	goto cE
cG:
	m.StepsLeft = b - 1
	Fn227(m, 11868328)
	a = m.M
	b = m.StepsLeft
	goto cH
m:
	m.StepsLeft = b - 1
	mc = Fn5785(m, y, cX, cW, hb)
	a = m.M
	b = m.StepsLeft
	goto cn
cl:
	b0 = y
	goto cm
}
func Fn3653(m *base.Module, l0 int64) int64 {
	var B uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var iZ, nF, p, i0, nG, i1, cK, nH, cL, bG, nI, nJ, x, i2, nK, nL int64
	var ag, f7, nM, q, ej, i3, i4, i5, nN, G, f8, nO, i6, n, bH, i7 int64
	var ek, nP, i8, nQ, nR, nS, bi, nT, i9, nU, ja, nV, bI, el, em, nW int64
	var en, f9, jb, nX, nY, eo, nZ, n0, cM, n1, ep, n2, n3, cN, eq, er int64
	var bj, Y, cO, n4, n5, n6, aC, aD, aE, bJ, ah, n7, aF, bk, cP, jc int64
	var cQ, jd, bK, cR, es, cS, n8, n9, oa, ob, oc, od, oe, of, C, ga int64
	var je, og, bL, oh, jf, bM, oi, bN, cT, et, oj, eu, cU, gb, cV, ok int64
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, ol int64
	var cW, om, on, oo, jg, gc, j, f, gd, ge, gf, gg, gh, gi, gj, gk int64
	var eK, gl, gm, gn, gp, gq, gr, cX, op, oq, bO, or, eL, os, jh, ji int64
	var cY, jj, cZ, jk, aG, ot, eM, ou, jl, bl, ov, gs, ow, ox, jm, oy int64
	var jn, jo, oz, ai, oA, oB, Z, jp, eN, c0, gt, oC, gu, jq, eO, gv int64
	var jr, bm, oD, oE, js, r, oF, oG, aj, oH, jt, gw, oI, c1, oJ, oK int64
	var gx, oL, N, ju, oM, oN, jv, c2, aH, oO, oP, oQ, ak, oR, oS, gy int64
	var oT, jw, oU, bn, c3, c4, c5, gz, gA, gB, gC, gD, gE, gF, gG, gH int64
	var gI, gJ, gK, gL, gM, gN, gO, gP, jx, jy, jz, jA, jB, jC, jD, jE int64
	var jF, jG, jH, jI, jJ, jK, jL, jM, oV, eP, jN, eQ, eR, eS, eT, bo int64
	var eU, eV, gQ, eW, eX, eY, gR, gS, gT, oW, oX, aI, O, y, aJ, aK int64
	var c6, D, aL, aM, aN, aO, aP, aQ, aR, aS, aT, al, aU, oY, oZ, E int64
	var gU, c7, o0, aa, o1, jO, o2, gV, jP, eZ, o3, c8, jQ, e0, o4, o5 int64
	var o6, o7, jR, gW, gX, gY, gZ, g0, H, g1, g2, g3, g4, g5, g6, g7 int64
	var g8, g9, ha, hb, hc, hd, he, o8, c9, e1, jS, hf, jT, jU, bP, da int64
	var g, jV, jW, bQ, ab, bR, jX, o9, am, jY, pa, jZ, pb, an, j0, pc int64
	var j1, j2, j3, pd, pe, pf, bS, hg, db, bp, bT, hh, pg, j4, u, ph int64
	var pi, e2, v, ao, pj, pk, pl, pm, e3, hi, bq, pn, I, e4, po, pp int64
	var hj, br, e5, j5, k, dc, e6, pq, j6, bU, j7, dd, j8, aV, j9, pr int64
	var de, ka, kb, df, bV, dg, kc, ps, dh, kd, ke, kf, kg, hk, P, kh int64
	var e7, e8, e9, aW, di, pt, fa, c, pu, ki, pv, pw, px, py, pz, dj int64
	var pA, pB, pC, kj, pD, pE, kk, kl, pF, pG, km, kn, pH, z, hl, bW int64
	var pI, ko, pJ, bs, kp, pK, hm, ap, kq, kr, pL, hn, ho, bX, ks, pM int64
	var bY, fb, fc, bZ, fd, hp, kt, dk, pN, fe, pO, pP, dl, pQ, ff, pR int64
	var pS, dm, fg, fh, hq, hr, b0, ku, pT, b1, fi, fj, b2, fk, hs, kv int64
	var dn, pU, fl, pV, pW, do, pX, fm, pY, pZ, dp, fn, fo, ht, b3, kw int64
	var p0, b4, fp, fq, b5, fr, hu, kx, dq, p1, fs, p2, p3, dr, p4, ft int64
	var p5, p6, ds, fu, fv, p7, b6, p8, b7, ky, p9, qa, kz, qb, qc, kA int64
	var qd, qe, qf, kB, qg, kC, qh, qi, dt, du, qj, fw, kD, qk, dv, ql int64
	var qm, qn, qo, ac, fx, fy, kE, qp, b8, hv, fz, kF, kG, b9, fA, qq int64
	var bt, qr, qs, kH, kI, qt, qu, qv, qw, qx, aq, qy, kJ, hw, qz, dw int64
	var qA, qB, kK, hx, qC, Q, kL, qD, qE, ca, kM, hy, hz, fB, hA, hB int64
	var hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, ar, qF int64
	var qG, kN, hQ, fC, hR, hS, hT, bu, hU, hV, hW, hX, hY, hZ, h0, h1 int64
	var h2, h3, h4, h5, h6, qH, as, qI, qJ, h7, kO, kP, h8, h9, ia, kQ int64
	var kR, ib, bv, ic, id, ie, ig, ih, ii, ij, ik, il, qK, aX, at, aY int64
	var aZ, a0, a1, R, a2, a3, S, a4, a5, a6, cb, dx, au, qL, qM, a7 int64
	var qN, qO, fD, dy, qP, kS, kT, av, qQ, qR, cc, fE, qS, kU, cd, kV int64
	var dz, kW, a8, kX, qT, dA, kY, kZ, dB, ce, dC, k0, qU, dD, k1, k2 int64
	var k3, k4, d, qV, k5, qW, qX, qY, qZ, q0, q1, q2, q3, ad, fF, fG int64
	var k6, q4, cf, im, fH, k7, k8, cg, fI, q5, bw, q6, q7, k9, la, q8 int64
	var q9, ra, rb, rc, aw, rd, lb, in, re, dE, rf, rg, io, rh, T, lc int64
	var ri, rj, rk, rl, a9, rm, rn, ld, le, lf, lg, lh, li, lj, lk, ll int64
	var lm, ro, s, dF, ba, w, ch, ci, cj, bb, U, ck, fJ, rp, dG, rq int64
	var ae, dH, rr, rs, rt, ru, rv, dI, rw, fK, rx, fL, ry, rz, rA, rB int64
	var rC, rD, ln, rE, lo, ip, rF, lp, iq, lq, rG, fM, lr, rH, rI, fN int64
	var fO, fP, ls, J, lt, lu, fQ, rJ, lv, rK, cl, cm, cn, lw, dJ, fR int64
	var rL, rM, co, dK, K, lx, i, h, ax, ir, bx, dL, rN, ly, cp, dM int64
	var rO, lz, ay, is, cq, it, lA, dN, dO, lB, rP, rQ, rR, t, cr, iu int64
	var by, rS, lC, af, rT, rU, lD, iv, e, iw, lE, ix, dP, L, fS, bc int64
	var lF, cs, dQ, rV, o, ct, az, iy, lG, lH, fT, cu, V, cv, dR, bz int64
	var lI, rW, lJ, cw, dS, rX, fU, W, fV, bd, lK, cx, dT, rY, l, cy int64
	var aA, iz, lL, lM, fW, cz, cA, X, dU, bA, lN, rZ, lO, cB, dV, r0 int64
	var lP, lQ, dW, lR, fX, fY, lS, r1, lT, r2, r3, dX, fZ, r4, lU, r5 int64
	var lV, aB, bB, dY, f0, dZ, r6, r7, lW, d0, r8, lX, iA, r9, lY, lZ int64
	var d1, f1, cC, d2, l1, sa, l2, l3, sb, sc, l4, sd, l5, se, iB, l6 int64
	var iC, F, bC, sf, l7, d3, cD, cE, f2, sg, l8, l9, ma, d4, mb, mc int64
	var md, sh, me, si, mf, mg, sj, sk, mh, be, bD, mi, sl, sm, sn, d5 int64
	var mj, so, mk, sp, ml, d6, d7, d8, d9, mm, mn, A, mo, mp, sq, mq int64
	var mr, cF, sr, cG int64
	var ms, mt, ss, f3, mu, iD, mv, st, su, sv, sw, sx, sy, mw, mx, my int32
	var sz, sA, sB, mz, sC, sD, sE, sF, sG, sH, sI, sJ, sK, sL, sM, mA int32
	var sN, sO, sP, mB, ea, sQ, iE, mC, sR, sS, sT, mD, mE, bE, iF, sU int32
	var sV, sW, bf, sX, mF, bF, mG, iG, sY, mH, sZ, mI, s0, s1, s2, mJ int32
	var mK, f4, s3, cH, s4, s5, mL, s6, iH, mM, mN, s7, s8, iI, iJ, s9 int32
	var bg, ta, tb, eb, mO, tc, td, mP, te, tf, tg, iK, mQ, th, ti, tj int32
	var tk, ec, mR, mS, tl, mT, tm, tn, to, tp, mU, mV, mW, tq, tr, ts int32
	var mX, tt, tu, tv, tw, mY, mZ, m0, tx, ty, tz, m1, tA, tB, tC, tD int32
	var m2, m3, m4, tE, tF, tG, m5, tH, tI, tJ, iL, tK, m6, tL, f5, m7 int32
	var m8, m9, tM, ed, na, tN, nb, nc, tO, tP, iM, nd, tQ, tR, ne, nf int32
	var tS, tT, tU, ng, tV, nh, tW, tX, tY, ni, tZ, t0, nj, t1, t2, t3 int32
	var nk, iN, t4, t5, iO, t6, t7, iP, ee, t8, t9, nl, ua, nm, ub, iQ int32
	var nn, bh, ef, uc, ud, ue, iR, no, cI, iS, uf, eg, np, nq, ug, nr int32
	var uh, ui, ns, uj, nt, uk, ul, um, nu, un, uo, nv, up, uq, ur, nw int32
	var us, nx, ny, ut, cJ, nz, iT, uu, uv, uw, ux, uy, uz, uA, uB, uC int32
	var uD, uE, uF, uG, uH, nA, uI, uJ, uK, uL, uM, uN, uO, uP, uQ, iU int32
	var iV, nB, nC, uR, uS, uT, uU, uV, uW, uX, uY, nD, uZ, u0, u1, u2 int32
	var u3, u4, u5, nE, iW, u6, u7, u8, f6, eh, u9, va, ei, vb, vc, vd int32
	var ve, vf, vg, vh, vi, vj, vk, vl, vm, vn, vo, iX, vp, vq, vr, iY int32
	var vs, vt int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nQ, nR, nW, nX, n1, n5, n6, n8, oa, ob, oe, oh, or, oK, oV, o0
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = o6, py, pK, pQ, pX, p4, qa, ql, qv, qB, qL, qZ, ra, rg, rs, rt
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = rA, rB, rC, rD, rF, rH, rJ, rM, r6, r9, sk, sn, st, sv, sA, sF
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sH, sJ, sN, sR, sS, s7, s9, tc, tm, tn, tr, ty, tF, tK, tO, tQ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = tS, tW, tZ, t8, uh, uk, un, uu, uw, uy, uA, uM, uN, uO, uP, uQ
	_, _, _, _, _, _, _, _, _, _ = uY, uZ, u1, u3, vj, vm, vn, vp, vq, vr
	iZ = 0
	nF = m.G0
	p = nF - 32
	m.G0 = p
	if guarded && uint64(l0+800) >= m.MaxMem || !guarded && uint64(l0+800)|(m.MemSize.Load()-uint64(l0+800+8)) >= 1<<48 {
		panic(oob{})
	}
	i0 = *(*int64)(unsafe.Add(a, uint64(l0+800)))
	nG = m.G0
	i1 = nG - 48
	m.G0 = i1
	cK = m.G1
	if guarded && uint64(cK+1512) >= m.MaxMem || !guarded && uint64(cK+1512)|(m.MemSize.Load()-uint64(cK+1512+8)) >= 1<<48 {
		panic(oob{})
	}
	nH = *(*int64)(unsafe.Add(a, uint64(cK+1512)))
	ms = 0
	m.StepsLeft = b - 1
	mt = Fn7961(m, nH, 1721600, 21, ms)
	a = m.M
	b = m.StepsLeft
	if mt == ms {
		goto aJ
	}
aK:
	m.G0 = i1 + 48
	if mt == 0 {
		goto aL
	}
	mq = -1
	mr = p
aM:
	m.G0 = mr + 32
	m.StepsLeft = b
	return mq
aN:
	cF = 16
	if guarded && uint64(p+cF) >= m.MaxMem || !guarded && uint64(p+cF)|(m.MemSize.Load()-uint64(p+cF+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(p+cF))) = 264302
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(p)+8)) = 3103
	*(*int64)(unsafe.Add(a, uint64(p))) = 264183
	sr = m.G0
	cG = sr - cF
	m.G0 = cG
	if guarded && uint64(cG) >= m.MaxMem || !guarded && uint64(cG)|(m.MemSize.Load()-uint64(cG+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cG)+8)) = p
	m.StepsLeft = b - 1
	Fn1592(m, 264197, p)
	a = m.M
	b = m.StepsLeft
	m.G0 = cG + cF
	m.StepsLeft = b - 1
	Fn424(m, 264242, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	cL = cK + 44
	if guarded && uint64(cL) >= m.MaxMem || !guarded && uint64(cL)|(m.MemSize.Load()-uint64(cL+4)) >= 1<<48 {
		panic(oob{})
	}
	ss = *(*int32)(unsafe.Add(a, uint64(cL)))
	*(*int32)(unsafe.Add(a, uint64(cL))) = ss | 256
	goto aK
aL:
	bG = m.G1
	if guarded && uint64(bG+976) >= m.MaxMem || !guarded && uint64(bG+976)|(m.MemSize.Load()-uint64(bG+976+8)) >= 1<<48 {
		panic(oob{})
	}
	nI = *(*int64)(unsafe.Add(a, uint64(bG+976)))
	if nI == 0 {
		goto aN
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[16]) {
		panic(oob{})
	}
	nJ = *(*int64)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	x = Fn3490(m, nJ, 3264)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto aO
	}
	i2 = x + 24
	if guarded && uint64(x) >= m.MaxMem || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(x))) = i2
	m.StepsLeft = b - 1
	nK = Fn8926(m, i2, i0, 168)
	a = m.M
	b = m.StepsLeft
	f3 = base.I32_wrap_i64(nK)
	if f3 <= 0 {
		goto aP
	}
	if f3 != 168 {
		goto C
	}
	m.StepsLeft = b - 1
	mu = Fn4163(m, x, i0)
	a = m.M
	b = m.StepsLeft
	if 0 <= mu {
		goto C
	}
	iD = mu
D:
	nL = *(*int64)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	Fn3513(m, nL, x)
	a = m.M
	b = m.StepsLeft
	ag = base.I64_extend_i32_s(iD)
E:
	f7 = 0
	nM = m.G0
	q = nM - 48
	m.G0 = q
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(q)+16)) = f7
	*(*int64)(unsafe.Add(a, uint64(q)+8)) = f7
	ej = base.I64_extend_i32_u(int32(131074))
	*(*int64)(unsafe.Add(a, uint64(q))) = ej
	if ej&2097152 != f7 {
		goto aQ
	}
	i4 = ej
aR:
	if i4&4194368 == 0 {
		goto aS
	}
aT:
	if !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+44)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(q)+40)) = 0
	i5 = 0
	*(*int64)(unsafe.Add(a, uint64(q)+32)) = i5
	*(*int64)(unsafe.Add(a, uint64(q)+24)) = i5
	m.StepsLeft = b - 1
	mv = Fn3924(m, q, q+24)
	a = m.M
	b = m.StepsLeft
	if mv != 0 {
		goto aU
	}
	m.StepsLeft = b - 1
	nN = Fn4223(m, -100, ag, q+24)
	a = m.M
	b = m.StepsLeft
	G = nN
aV:
	m.G0 = q + 48
	if 18446744073709547521 <= uint64(G) {
		goto aW
	}
	if guarded && uint64(G+16) >= m.MaxMem || !guarded && uint64(G+16)|(m.MemSize.Load()-uint64(G+16+8)) >= 1<<48 {
		panic(oob{})
	}
	f8 = *(*int64)(unsafe.Add(a, uint64(G+16)))
	m.StepsLeft = b - 1
	Fn1532(m, 12024140)
	a = m.M
	b = m.StepsLeft
	nO = 2225600
	if !guarded && m.MemSize.Load() < uint64(_consts[18]) {
		panic(oob{})
	}
	i6 = *(*int64)(unsafe.Add(a, _consts[19]))
	if i6 != nO {
		goto aX
	}
aY:
	nQ = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[20]) {
		panic(oob{})
	}
	st = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[21]), 65535, base.Ui32(int32(1))))
	su = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if su != 0 {
		goto aZ
	}
a0:
	d6 = p
	d7 = G
	d8 = ag
	d9 = -22
h:
	m.StepsLeft = b - 1
	vr = Fn3932(m, d7, 0)
	a = m.M
	b = m.StepsLeft
	mm = d9
	mn = d6
	A = d8
a1:
	if A == 0 {
		goto d
	}
	if 18446744073709547520 < uint64(A) {
		goto d
	}
	if guarded && uint64(A+8) >= m.MaxMem || !guarded && uint64(A+8)|(m.MemSize.Load()-uint64(A+8+4)) >= 1<<48 {
		panic(oob{})
	}
	iY = *(*int32)(unsafe.Add(a, uint64(A+8)))
	if iY != 1 {
		goto a2
	}
	if guarded && uint64(A) >= m.MaxMem || !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+8)) >= 1<<48 {
		panic(oob{})
	}
	mp = *(*int64)(unsafe.Add(a, uint64(A)))
	if mp != A+24 {
		goto a3
	}
a4:
	sq = *(*int64)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	Fn3513(m, sq, A)
	a = m.M
	b = m.StepsLeft
d:
	mq = mm
	mr = mn
	goto aM
aO:
	ag = -12
	goto E
C:
	if !guarded && uint64(x+8)|(m.MemSize.Load()-uint64(x+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(x+8))) = 1
	if !guarded && uint64(x+16)|(m.MemSize.Load()-uint64(x+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(x+16))) = 0
	ag = x
	goto E
aP:
	if f3 != 0 {
		iD = f3
		goto D
	}
	iD = -2
	goto D
aQ:
	i3 = ej & 69779456
	*(*int64)(unsafe.Add(a, uint64(q))) = i3
	i4 = i3
	goto aR
aS:
	*(*int64)(unsafe.Add(a, uint64(q)+8)) = 0
	goto aT
aU:
	G = base.I64_extend_i32_s(mv)
	goto aV
aW:
	mm = G
	mn = p
	A = ag
	goto a1
a5:
	if i7&8192 != 0 {
		goto a6
	}
	nS = *(*int64)(unsafe.Add(a, uint64(bG+976)))
	bi = n + 96
	if guarded && uint64(bi) >= m.MaxMem || !guarded && uint64(bi)|(m.MemSize.Load()-uint64(bi+4)) >= 1<<48 {
		panic(oob{})
	}
	nT = int64(*(*uint32)(unsafe.Add(a, uint64(bi))))
	m.StepsLeft = b - 1
	sx = Fn7964(m, nS, nT)
	a = m.M
	b = m.StepsLeft
	if sx == 0 {
		goto a7
	}
	rD = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[20]) {
		panic(oob{})
	}
	uA = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[21]), 65535, base.Ui32(int32(1))))
	uB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if uB != 0 {
		goto a8
	}
a9:
	d6 = p
	d7 = G
	d8 = ag
	d9 = -12
	goto h
aX:
	n = i6
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = n - 40
	if guarded && uint64(bH) >= m.MaxMem || !guarded && uint64(bH)|(m.MemSize.Load()-uint64(bH+8)) >= 1<<48 {
		panic(oob{})
	}
	i7 = *(*int64)(unsafe.Add(a, uint64(bH)))
	if i7&2 != 0 {
		goto bb
	}
bc:
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+8)) >= 1<<48 {
		panic(oob{})
	}
	i8 = *(*int64)(unsafe.Add(a, uint64(n)))
	if i8 != 2225600 {
		n = i8
		goto ba
	}
	goto aY
bb:
	if guarded && uint64(n+144) >= m.MaxMem || !guarded && uint64(n+144)|(m.MemSize.Load()-uint64(n+144+8)) >= 1<<48 {
		panic(oob{})
	}
	ek = *(*int64)(unsafe.Add(a, uint64(n+144)))
	if guarded && uint64(ek+16) >= m.MaxMem || !guarded && uint64(ek+16)|(m.MemSize.Load()-uint64(ek+16+8)) >= 1<<48 {
		panic(oob{})
	}
	nP = *(*int64)(unsafe.Add(a, uint64(ek+16)))
	if nP == f8 {
		goto a5
	}
	goto bc
aZ:
	m.StepsLeft = b - 1
	Fn227(m, 12024140)
	a = m.M
	b = m.StepsLeft
	goto a0
a6:
	nR = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[20]) {
		panic(oob{})
	}
	sv = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[21]), 65535, base.Ui32(int32(1))))
	sw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if sw != 0 {
		goto bd
	}
be:
	d6 = p
	d7 = G
	d8 = ag
	d9 = -16
	goto h
bd:
	m.StepsLeft = b - 1
	Fn227(m, 12024140)
	a = m.M
	b = m.StepsLeft
	goto be
bf:
	ln = 0
	m.StepsLeft = b - 1
	Fn8733(m, w, ln)
	a = m.M
	b = m.StepsLeft
	uC = *(*int32)(unsafe.Add(a, _consts[22]))
	if uC != 0 {
		goto bg
	}
	uE = *(*int32)(unsafe.Add(a, _consts[23]))
	if uE != 0 {
		goto bh
	}
	lo = ln
bi:
	ip = *(*int64)(unsafe.Add(a, _consts[24]))
	if ip&3 != 0 {
		fM = ip
		goto n
	}
	rF = 2199944
	lp = 1
	*(*int64)(unsafe.Add(a, _consts[24])) = ip | lp
	iq = *(*int64)(unsafe.Add(a, _consts[24]))
	if iq&3 == lp {
		fM = iq
		goto n
	}
	uF = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if uF != 0 {
		fM = iq
		goto n
	}
	uG = 1
	*(*uint8)(unsafe.Add(a, _consts[25])) = uint8(uG)
	lq = 0
	m.StepsLeft = b - 1
	Fn427(m, 189910, 107, lq, lq)
	a = m.M
	b = m.StepsLeft
	rG = *(*int64)(unsafe.Add(a, _consts[24]))
	fM = rG
n:
	*(*int64)(unsafe.Add(a, _consts[26])) = fM
	uH = *(*int32)(unsafe.Add(a, _consts[23]))
	if uH != 0 {
		goto bj
	}
bk:
	m.StepsLeft = b - 1
	Fn1765(m, 2199952)
	a = m.M
	b = m.StepsLeft
	nA = m.G2
	m.G2 = 0
	uI = *(*int32)(unsafe.Add(a, _consts[27]))
	if uint32(uI) < 2 {
		goto F
	}
	uJ = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if uJ != 0 {
		goto F
	}
	uK = 1
	*(*uint8)(unsafe.Add(a, _consts[28])) = uint8(uK)
	lr = 0
	m.StepsLeft = b - 1
	Fn427(m, 187553, 3453, lr, lr)
	a = m.M
	b = m.StepsLeft
F:
	rH = 2199872
	rI = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, _consts[29])) = rI + 4
	fN = m.G1
	if guarded && uint64(fN+12) >= m.MaxMem || !guarded && uint64(fN+12)|(m.MemSize.Load()-uint64(fN+12+4)) >= 1<<48 {
		panic(oob{})
	}
	fO = int64(*(*uint32)(unsafe.Add(a, uint64(fN+12))))
	if guarded && uint64(fO<<3+12018992) >= m.MaxMem || !guarded && uint64(fO<<3+12018992)|(m.MemSize.Load()-uint64(fO<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	fP = *(*int64)(unsafe.Add(a, uint64(fO<<3+12018992)))
	if guarded && uint64(fP+122336) >= m.MaxMem || !guarded && uint64(fP+122336)|(m.MemSize.Load()-uint64(fP+122336+8)) >= 1<<48 {
		panic(oob{})
	}
	ls = *(*int64)(unsafe.Add(a, uint64(fP+122336)))
	if ls != 0 {
		goto bl
	}
bm:
	if nA != 1 {
		goto G
	}
	fQ = m.G3
	if guarded && uint64(fQ) >= m.MaxMem || !guarded && uint64(fQ)|(m.MemSize.Load()-uint64(fQ+4)) >= 1<<48 {
		panic(oob{})
	}
	uL = *(*int32)(unsafe.Add(a, uint64(fQ)))
	if uL == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
o:
	m.StepsLeft = b - 1
	rJ = Fn1373(m, s+152, 9223372036854775807, 2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	uM = Fn749(m, s+192, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	uN = Fn749(m, s+224, 0)
	a = m.M
	b = m.StepsLeft
	lv = 0
bn:
	B++
	if B&4095 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rK = int64(*(*uint16)(unsafe.Add(a, _consts[30])))
	cl = rK & (int64(-1) << (uint(lv) % 64))
	if cl != 0 {
		goto bo
	}
bp:
	co = s + 144
	if guarded && uint64(co) >= m.MaxMem || !guarded && uint64(co)|(m.MemSize.Load()-uint64(co+8)) >= 1<<48 {
		panic(oob{})
	}
	dK = *(*int64)(unsafe.Add(a, uint64(co)))
	K = w + 184
	if guarded && uint64(K) >= m.MaxMem || !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+8)) >= 1<<48 {
		panic(oob{})
	}
	lx = *(*int64)(unsafe.Add(a, uint64(K)))
	if lx != 0 {
		goto bq
	}
br:
	dW = w + 16
	if guarded && uint64(dW) >= m.MaxMem || !guarded && uint64(dW)|(m.MemSize.Load()-uint64(dW+8)) >= 1<<48 {
		panic(oob{})
	}
	lR = *(*int64)(unsafe.Add(a, uint64(dW)))
	if lR&128 == 0 {
		goto H
	}
	if guarded && uint64(dK+16) >= m.MaxMem || !guarded && uint64(dK+16)|(m.MemSize.Load()-uint64(dK+16+8)) >= 1<<48 {
		panic(oob{})
	}
	fX = *(*int64)(unsafe.Add(a, uint64(dK+16)))
	*(*int64)(unsafe.Add(a, uint64(dW))) = lR & -129
	if guarded && uint64(fX+96) >= m.MaxMem || !guarded && uint64(fX+96)|(m.MemSize.Load()-uint64(fX+96+8)) >= 1<<48 {
		panic(oob{})
	}
	fY = *(*int64)(unsafe.Add(a, uint64(fX+96)))
	if guarded && uint64(fY+136) >= m.MaxMem || !guarded && uint64(fY+136)|(m.MemSize.Load()-uint64(fY+136+8)) >= 1<<48 {
		panic(oob{})
	}
	lS = *(*int64)(unsafe.Add(a, uint64(fY+136)))
	if lS == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	m.T0[lS].(func(*base.Module, int64))(m, dK)
	a = m.M
	b = m.StepsLeft
H:
	if guarded && uint64(U) >= m.MaxMem || !guarded && uint64(U)|(m.MemSize.Load()-uint64(U+1)) >= 1<<48 {
		panic(oob{})
	}
	uX = int32(*(*uint8)(unsafe.Add(a, uint64(U))))
	if uX&16 == 0 {
		goto bs
	}
bt:
	r1 = 12024432
	lT = 0
	r2 = m.G1
	if !guarded && m.MemSize.Load() < uint64(_consts[31]) {
		panic(oob{})
	}
	r3 = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[32])), base.Ui64(lT), base.Ui64(r2)))
	if r3 != lT {
		goto bu
	}
bv:
	m.StepsLeft = b - 1
	Fn1532(m, 12024140)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1532(m, ci)
	a = m.M
	b = m.StepsLeft
	nD = *(*int32)(unsafe.Add(a, _consts[33]))
	if nD != 0 {
		goto bw
	}
bx:
	m.StepsLeft = b - 1
	Fn1532(m, 1146944)
	a = m.M
	b = m.StepsLeft
	r5 = 2224048
	lV = *(*int64)(unsafe.Add(a, _consts[34]))
	if lV != r5 {
		goto by
	}
bz:
	r6 = 0
	uZ = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[35]), 65535, base.Ui32(int32(1))))
	u0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if u0 != 0 {
		goto bA
	}
I:
	r7 = *(*int64)(unsafe.Add(a, uint64(co)))
	lW = 0
	*(*int64)(unsafe.Add(a, uint64(co))) = lW
	d0 = s + 20
	if guarded && uint64(d0) >= m.MaxMem || !guarded && uint64(d0)|(m.MemSize.Load()-uint64(d0+4)) >= 1<<48 {
		panic(oob{})
	}
	r8 = int64(*(*uint32)(unsafe.Add(a, uint64(d0))))
	*(*int32)(unsafe.Add(a, uint64(d0))) = 0
	lX = s + 24
	iA = *(*int64)(unsafe.Add(a, uint64(lX)))
	*(*int64)(unsafe.Add(a, uint64(lX))) = lW
	if !guarded && uint64(s+184)|(m.MemSize.Load()-uint64(s+184+2)) >= 1<<48 {
		panic(oob{})
	}
	u1 = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(s+184)), 65535, base.Ui32(int32(1))))
	u2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if u2 != 0 {
		goto bB
	}
bC:
	r9 = 0
	u3 = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[21]), 65535, base.Ui32(int32(1))))
	u4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if u4 != 0 {
		goto bD
	}
bE:
	if guarded && uint64(s+16) >= m.MaxMem || !guarded && uint64(s+16)|(m.MemSize.Load()-uint64(s+16+1)) >= 1<<48 {
		panic(oob{})
	}
	u5 = int32(*(*int8)(unsafe.Add(a, uint64(s+16))))
	lY = 0
	lZ = base.I64_extend_i32_s(u5)
	d1 = lZ<<3 + 12024704
	if guarded && uint64(d1) >= m.MaxMem || !guarded && uint64(d1)|(m.MemSize.Load()-uint64(d1+8)) >= 1<<48 {
		panic(oob{})
	}
	f1 = *(*int64)(unsafe.Add(a, uint64(d1)))
	if f1 != lY {
		goto bF
	}
bG:
	sb = 12024432
	sc = 0
	l4 = m.G1
	sd = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[32])), base.Ui64(l4), base.Ui64(sc)))
	if sd != l4 {
		goto bH
	}
bI:
	l5 = s + 112
	se = *(*int64)(unsafe.Add(a, uint64(l5)))
	m.StepsLeft = b - 1
	Fn3483(m, se)
	a = m.M
	b = m.StepsLeft
	iB = 0
	*(*int64)(unsafe.Add(a, uint64(l5))) = iB
	if iA != iB {
		goto bJ
	}
bK:
	if guarded && uint64(bb) >= m.MaxMem || !guarded && uint64(bb)|(m.MemSize.Load()-uint64(bb+8)) >= 1<<48 {
		panic(oob{})
	}
	be = *(*int64)(unsafe.Add(a, uint64(bb)))
	bD = be + 152
	mi = 0
	if guarded && uint64(bD) >= m.MaxMem || !guarded && uint64(bD)|(m.MemSize.Load()-uint64(bD+8)) >= 1<<48 {
		panic(oob{})
	}
	sl = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(bD))), base.Ui64(mi), base.Ui64(int64(1))))
	if sl == mi {
		goto bL
	}
	m.StepsLeft = b - 1
	sn = Fn1514(m, bD, 2)
	a = m.M
	b = m.StepsLeft
bM:
	d5 = be + 4
	if guarded && uint64(d5) >= m.MaxMem || !guarded && uint64(d5)|(m.MemSize.Load()-uint64(d5+4)) >= 1<<48 {
		panic(oob{})
	}
	vl = *(*int32)(unsafe.Add(a, uint64(d5)))
	*(*int32)(unsafe.Add(a, uint64(d5))) = vl & -257
	mj = 0
	if !guarded && uint64(be+160)|(m.MemSize.Load()-uint64(be+160+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(be+160))) = mj
	so = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(bD))), base.Ui64(int64(-1))))
	if so&2 != mj {
		goto bN
	}
bO:
	mk = 0
	m.StepsLeft = b - 1
	vm = Fn3932(m, r7, mk)
	a = m.M
	b = m.StepsLeft
	sp = 12024140
	m.StepsLeft = b - 1
	Fn1532(m, sp)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(U)|(m.MemSize.Load()-uint64(U+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(U))) = mk
	vn = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[21]), 65535, base.Ui32(int32(1))))
	vo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if vo != 0 {
		goto bP
	}
bQ:
	ml = 0
	iX = 1
	vp = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[36])), base.Ui32(iX)))
	m.StepsLeft = b - 1
	vq = Fn1394(m, 2225616, iX, iX, ml)
	a = m.M
	b = m.StepsLeft
	d6 = ch
	d7 = cj
	d8 = ck
	d9 = ml
	goto h
a7:
	i9 = 12018048
	nU = int64(*(*uint32)(unsafe.Add(a, uint64(bi))))
	ja = 0 - nU
	sy = *(*int32)(unsafe.Add(a, _consts[37]))
	mw = 0
	mx = m.G2
	m.G2 = mw
	nV = m.G1
	bI = nV + 12
	if guarded && uint64(bI) >= m.MaxMem || !guarded && uint64(bI)|(m.MemSize.Load()-uint64(bI+4)) >= 1<<48 {
		panic(oob{})
	}
	el = int64(*(*uint32)(unsafe.Add(a, uint64(bI))))
	if guarded && uint64(el<<3+12018992) >= m.MaxMem || !guarded && uint64(el<<3+12018992)|(m.MemSize.Load()-uint64(el<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	em = *(*int64)(unsafe.Add(a, uint64(el<<3+12018992)))
	nW = 12018064
	if !guarded && m.MemSize.Load() < uint64(_consts[38]) {
		panic(oob{})
	}
	en = *(*int64)(unsafe.Add(a, _consts[39]))
	if guarded && uint64(em+en) >= m.MaxMem || !guarded && uint64(em+en)|(m.MemSize.Load()-uint64(em+en+4)) >= 1<<48 {
		panic(oob{})
	}
	my = *(*int32)(unsafe.Add(a, uint64(em+en)))
	f9 = ja + base.I64_extend_i32_s(my)
	jb = f9 >> 63
	if base.I64_extend_i32_s(sy) <= f9^jb-jb {
		goto bR
	}
	mz = m.G2
	m.G2 = mw
	ep = int64(*(*uint32)(unsafe.Add(a, uint64(bI))))
	if guarded && uint64(ep<<3+12018992) >= m.MaxMem || !guarded && uint64(ep<<3+12018992)|(m.MemSize.Load()-uint64(ep<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	n2 = *(*int64)(unsafe.Add(a, uint64(ep<<3+12018992)))
	n3 = *(*int64)(unsafe.Add(a, _consts[39]))
	cN = n2 + n3
	if guarded && uint64(cN) >= m.MaxMem || !guarded && uint64(cN)|(m.MemSize.Load()-uint64(cN+4)) >= 1<<48 {
		panic(oob{})
	}
	sC = *(*int32)(unsafe.Add(a, uint64(cN)))
	*(*int32)(unsafe.Add(a, uint64(cN))) = sC + base.I32_wrap_i64(ja)
	if mz != 1 {
		goto J
	}
	eq = m.G3
	if guarded && uint64(eq) >= m.MaxMem || !guarded && uint64(eq)|(m.MemSize.Load()-uint64(eq+4)) >= 1<<48 {
		panic(oob{})
	}
	sD = *(*int32)(unsafe.Add(a, uint64(eq)))
	if sD == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
K:
	if mx != 1 {
		goto L
	}
	er = m.G3
	if guarded && uint64(er) >= m.MaxMem || !guarded && uint64(er)|(m.MemSize.Load()-uint64(er+4)) >= 1<<48 {
		panic(oob{})
	}
	sE = *(*int32)(unsafe.Add(a, uint64(er)))
	if sE == 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
bS:
	bj = n + 184
	m.StepsLeft = b - 1
	Fn1532(m, bj)
	a = m.M
	b = m.StepsLeft
	Y = n - 56
	m.StepsLeft = b - 1
	Fn1532(m, 12024412)
	a = m.M
	b = m.StepsLeft
	cO = Y + 16
	if guarded && uint64(cO) >= m.MaxMem || !guarded && uint64(cO)|(m.MemSize.Load()-uint64(cO+8)) >= 1<<48 {
		panic(oob{})
	}
	n4 = *(*int64)(unsafe.Add(a, uint64(cO)))
	*(*int64)(unsafe.Add(a, uint64(cO))) = n4 & -3
	if !guarded && uint64(Y+160)|(m.MemSize.Load()-uint64(Y+160+8)) >= 1<<48 {
		panic(oob{})
	}
	n5 = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(Y+160))), base.Ui64(int64(4611686018427387904))))
	m.StepsLeft = b - 1
	Fn16359(m, Y+328, 2225584)
	a = m.M
	b = m.StepsLeft
	n6 = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[40]) {
		panic(oob{})
	}
	sF = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[41]), 65535, base.Ui32(int32(1))))
	sG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if sG != 0 {
		goto bT
	}
bU:
	aC = n - 24
	aD = aC + 8
	if guarded && uint64(aD) >= m.MaxMem || !guarded && uint64(aD)|(m.MemSize.Load()-uint64(aD+8)) >= 1<<48 {
		panic(oob{})
	}
	aE = *(*int64)(unsafe.Add(a, uint64(aD)))
	if aE != aD {
		goto bV
	}
bW:
	bK = aC + 24
	if !guarded && uint64(bK)|(m.MemSize.Load()-uint64(bK+8)) >= 1<<48 {
		panic(oob{})
	}
	cR = *(*int64)(unsafe.Add(a, uint64(bK)))
	es = aC + 32
	if !guarded && uint64(es)|(m.MemSize.Load()-uint64(es+8)) >= 1<<48 {
		panic(oob{})
	}
	cS = *(*int64)(unsafe.Add(a, uint64(es)))
	if guarded && uint64(cR+8) >= m.MaxMem || !guarded && uint64(cR+8)|(m.MemSize.Load()-uint64(cR+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cR+8))) = cS
	if guarded && uint64(cS) >= m.MaxMem || !guarded && uint64(cS)|(m.MemSize.Load()-uint64(cS+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cS))) = cR
	*(*int64)(unsafe.Add(a, uint64(bK))) = bK
	*(*int64)(unsafe.Add(a, uint64(es))) = bK
	n8 = 0
	n9 = int64(*(*uint32)(unsafe.Add(a, uint64(bi))))
	oa = int64(base.AtomicRmwSubU64((*uint64)(unsafe.Add(a, _consts[42])), base.Ui64(n9)))
	ob = 12024392
	oc = *(*int64)(unsafe.Add(a, _consts[43]))
	od = int64(*(*uint32)(unsafe.Add(a, uint64(bi))))
	*(*int64)(unsafe.Add(a, _consts[43])) = oc - od
	if !guarded && uint64(bj)|(m.MemSize.Load()-uint64(bj+2)) >= 1<<48 {
		panic(oob{})
	}
	sH = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(bj)), 65535, base.Ui32(int32(1))))
	sI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if sI != 0 {
		goto bX
	}
bY:
	oe = 0
	sJ = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[21]), 65535, base.Ui32(int32(1))))
	sK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if sK != 0 {
		goto bZ
	}
b0:
	of = m.G0
	C = of - 32
	m.G0 = C
	sL = int32(*(*uint8)(unsafe.Add(a, uint64(Y+16))))
	if sL&2 == 0 {
		goto b1
	}
	bM = 16
	if guarded && uint64(C+bM) >= m.MaxMem || !guarded && uint64(C+bM)|(m.MemSize.Load()-uint64(C+bM+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(C+bM))) = 264319
	if guarded && uint64(C) >= m.MaxMem || !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(C)+8)) = 3039
	*(*int64)(unsafe.Add(a, uint64(C))) = 264183
	oi = m.G0
	bN = oi - bM
	m.G0 = bN
	if guarded && uint64(bN) >= m.MaxMem || !guarded && uint64(bN)|(m.MemSize.Load()-uint64(bN+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bN)+8)) = C
	m.StepsLeft = b - 1
	Fn1592(m, 264197, C)
	a = m.M
	b = m.StepsLeft
	m.G0 = bN + bM
	m.StepsLeft = b - 1
	Fn424(m, 264242, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	m.StepsLeft = b - 1
	Fn1532(m, i9)
	a = m.M
	b = m.StepsLeft
	nX = 12018056
	nY = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, _consts[44])) = nY + f9
	eo = int64(*(*uint32)(unsafe.Add(a, uint64(bI))))
	if guarded && uint64(eo<<3+12018992) >= m.MaxMem || !guarded && uint64(eo<<3+12018992)|(m.MemSize.Load()-uint64(eo<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	nZ = *(*int64)(unsafe.Add(a, uint64(eo<<3+12018992)))
	n0 = *(*int64)(unsafe.Add(a, _consts[39]))
	cM = nZ + n0
	if guarded && uint64(cM) >= m.MaxMem || !guarded && uint64(cM)|(m.MemSize.Load()-uint64(cM+4)) >= 1<<48 {
		panic(oob{})
	}
	sz = *(*int32)(unsafe.Add(a, uint64(cM)))
	*(*int32)(unsafe.Add(a, uint64(cM))) = sz - my
	n1 = 0
	sA = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[45]), 65535, base.Ui32(int32(1))))
	sB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if sB != 0 {
		goto b2
	}
b3:
	goto K
b2:
	m.StepsLeft = b - 1
	Fn227(m, i9)
	a = m.M
	b = m.StepsLeft
	goto b3
J:
	m.G2 = mz
	goto K
L:
	m.G2 = mx
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn227(m, 12024412)
	a = m.M
	b = m.StepsLeft
	goto bU
bV:
	if !guarded && uint64(aC+24)|(m.MemSize.Load()-uint64(aC+24+8)) >= 1<<48 {
		panic(oob{})
	}
	bJ = *(*int64)(unsafe.Add(a, uint64(aC+24)))
	if 2225600 == bJ {
		goto b4
	}
	ah = bJ - 16
	if guarded && uint64(ah) >= m.MaxMem || !guarded && uint64(ah)|(m.MemSize.Load()-uint64(ah+8)) >= 1<<48 {
		panic(oob{})
	}
	n7 = *(*int64)(unsafe.Add(a, uint64(ah)))
	if n7 != ah {
		goto b5
	}
	aF = 8
	if guarded && uint64(aE+aF) >= m.MaxMem || !guarded && uint64(aE+aF)|(m.MemSize.Load()-uint64(aE+aF+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aE+aF))) = ah
	if guarded && uint64(bJ-aF) >= m.MaxMem || !guarded && uint64(bJ-aF)|(m.MemSize.Load()-uint64(bJ-aF+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bJ-aF))) = aD
	*(*int64)(unsafe.Add(a, uint64(ah))) = aE
	*(*int64)(unsafe.Add(a, uint64(aD))) = ah
	bk = ah
M:
	cP = 8
	jc = aC + 16
	cQ = *(*int64)(unsafe.Add(a, uint64(jc)))
	if guarded && uint64(bk+cP) >= m.MaxMem || !guarded && uint64(bk+cP)|(m.MemSize.Load()-uint64(bk+cP+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bk+cP))) = cQ
	if guarded && uint64(cQ) >= m.MaxMem || !guarded && uint64(cQ)|(m.MemSize.Load()-uint64(cQ+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cQ))) = bk
	jd = aC + cP
	*(*int64)(unsafe.Add(a, uint64(jd))) = jd
	*(*int64)(unsafe.Add(a, uint64(jc))) = aD
	goto bW
b4:
	bk = aE
	goto M
b5:
	bk = aE
	goto M
bX:
	m.StepsLeft = b - 1
	Fn227(m, bj)
	a = m.M
	b = m.StepsLeft
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn227(m, 12024140)
	a = m.M
	b = m.StepsLeft
	goto b0
b6:
	cT = bG + 1608
	if !guarded && uint64(cT)|(m.MemSize.Load()-uint64(cT+8)) >= 1<<48 {
		panic(oob{})
	}
	et = *(*int64)(unsafe.Add(a, uint64(cT)))
	sP = 1
	if guarded && uint64(et+984) >= m.MaxMem || !guarded && uint64(et+984)|(m.MemSize.Load()-uint64(et+984+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(et+984))) = uint8(sP)
	if guarded && uint64(n+16) >= m.MaxMem || !guarded && uint64(n+16)|(m.MemSize.Load()-uint64(n+16+1)) >= 1<<48 {
		panic(oob{})
	}
	mB = int32(*(*int8)(unsafe.Add(a, uint64(n+16))))
	oj = m.G0
	eu = oj - 208
	m.G0 = eu
	cU = base.I64_extend_i32_u(mB)
	if guarded && uint64(cU<<3+12024160) >= m.MaxMem || !guarded && uint64(cU<<3+12024160)|(m.MemSize.Load()-uint64(cU<<3+12024160+8)) >= 1<<48 {
		panic(oob{})
	}
	gb = *(*int64)(unsafe.Add(a, uint64(cU<<3+12024160)))
	cV = gb + 160
	if guarded && uint64(cV) >= m.MaxMem || !guarded && uint64(cV)|(m.MemSize.Load()-uint64(cV+8)) >= 1<<48 {
		panic(oob{})
	}
	ok = *(*int64)(unsafe.Add(a, uint64(cV)))
	if ok&-4611686018427387905 == 0 {
		ld = n
		le = eu
		lf = cT
		lg = Y
		lh = p
		li = bj
		lj = G
		lk = f8
		ll = bH
		lm = ag
		goto N
	}
	ev = n
	ew = eu
	ex = cT
	ey = Y
	ez = p
	eA = cV
	eB = bj
	eC = G
	eD = gb + 76
	eE = f8
	eF = bH
	eG = ag
	eH = cU << 58
	eI = eu + 8
	eJ = gb + 80
	ea = mB
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ol = m.G0
	cW = ol - 560
	m.G0 = cW
	om = 2222736
	on = *(*int64)(unsafe.Add(a, _consts[46]))
	if on != om {
		goto b8
	}
	eP = ev
	jN = cW
	eQ = ew
	eR = ex
	eS = ey
	eT = ez
	bo = eA
	eU = eB
	eV = eC
	gQ = eD
	eW = eE
	eX = eF
	eY = eG
	gR = eH
	gS = eI
	gT = eJ
	iI = 0
	iJ = ea
b9:
	m.G0 = jN + 560
	if iI != 0 {
		s = eP
		dF = eQ
		ba = eR
		w = eS
		ch = eT
		ci = eU
		cj = eV
		bb = eW
		U = eX
		ck = eY
		cJ = iI
		goto i
	}
	s9 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[47])), base.Ui32(int32(1))))
	m.StepsLeft = b - 1
	Fn1532(m, 1146944)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(bo) >= m.MaxMem || !guarded && uint64(bo)|(m.MemSize.Load()-uint64(bo+8)) >= 1<<48 {
		panic(oob{})
	}
	oW = *(*int64)(unsafe.Add(a, uint64(bo)))
	if oW&-4611686018427387905 == 0 {
		goto ca
	}
	oX = m.G1
	aI = eP
	O = 2223872
	y = eQ
	aJ = eR
	aK = eS
	c6 = 2224048
	D = oX
	aL = eT
	aM = bo
	aN = eU
	aO = eV
	aP = gQ
	aQ = eW
	aR = eX
	aS = eY
	aT = gR
	al = gS
	aU = gT
	bg = iJ
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+8)) >= 1<<48 {
		panic(oob{})
	}
	oY = *(*int64)(unsafe.Add(a, uint64(D)))
	if oY&4 == 0 {
		goto O
	}
	if !guarded && uint64(D+44)|(m.MemSize.Load()-uint64(D+44+4)) >= 1<<48 {
		panic(oob{})
	}
	ta = *(*int32)(unsafe.Add(a, uint64(D+44)))
	if ta&8388608 != 0 {
		goto O
	}
	aX = aI
	at = O
	aY = y
	aZ = aJ
	a0 = aK
	a1 = aL
	R = aM
	a2 = aN
	a3 = aO
	S = aP
	a4 = aQ
	a5 = aR
	a6 = aS
	cb = aT
	dx = al
	au = aU
	ee = bg
j:
	qL = 0
	t8 = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[35]), 65535, base.Ui32(int32(1))))
	t9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if t9 != 0 {
		goto cc
	}
cd:
	nl = 1
	if guarded && uint64(at+116) >= m.MaxMem || !guarded && uint64(at+116)|(m.MemSize.Load()-uint64(at+116+4)) >= 1<<48 {
		panic(oob{})
	}
	ua = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(at+116))), base.Ui32(nl)))
	if ua == nl {
		goto ce
	}
cf:
	if guarded && uint64(R) >= m.MaxMem || !guarded && uint64(R)|(m.MemSize.Load()-uint64(R+8)) >= 1<<48 {
		panic(oob{})
	}
	qM = *(*int64)(unsafe.Add(a, uint64(R)))
	if qM&-4611686018427387905 == 0 {
		goto e
	}
	a7 = m.G1
	if guarded {
		if uint64(a7) >= m.MaxMem {
			panic(oob{})
		}
	}
	nm = 0
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(a7)|(m.MemSize.Load()-uint64(a7+8)) >= 1<<48 {
		panic(oob{})
	}
	qN = *(*int64)(unsafe.Add(a, uint64(a7)))
	if qN&4 != 0 {
		goto ch
	}
ci:
	qO = *(*int64)(unsafe.Add(a, uint64(a7)))
	if qO&2 != 0 {
		goto e
	}
	iQ = nm + 1
	if guarded && uint64(S) >= m.MaxMem || !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+4)) >= 1<<48 {
		panic(oob{})
	}
	nn = *(*int32)(unsafe.Add(a, uint64(S)))
	if uint32(nn) <= uint32(iQ) {
		cI = iQ
		iS = nn
		goto P
	}
	if guarded {
		if uint64(au) >= m.MaxMem {
			panic(oob{})
		}
	}
	bh = iQ
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = bh & 255
	if !guarded && uint64(au)|(m.MemSize.Load()-uint64(au+8)) >= 1<<48 {
		panic(oob{})
	}
	fD = *(*int64)(unsafe.Add(a, uint64(au)))
	if guarded && uint64(fD+base.I64_extend_i32_u(int32(uint32(bh)>>8))*48+8) >= m.MaxMem || !guarded && uint64(fD+base.I64_extend_i32_u(int32(uint32(bh)>>8))*48+8)|(m.MemSize.Load()-uint64(fD+base.I64_extend_i32_u(int32(uint32(bh)>>8))*48+8+8)) >= 1<<48 {
		panic(oob{})
	}
	dy = *(*int64)(unsafe.Add(a, uint64(fD+base.I64_extend_i32_u(int32(uint32(bh)>>8))*48+8)))
	if dy == 0 {
		goto ck
	}
	if guarded && uint64(dy+base.I64_extend_i32_u(ef)<<3) >= m.MaxMem || !guarded && uint64(dy+base.I64_extend_i32_u(ef)<<3)|(m.MemSize.Load()-uint64(dy+base.I64_extend_i32_u(ef)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	qP = *(*int64)(unsafe.Add(a, uint64(dy+base.I64_extend_i32_u(ef)<<3)))
	kS = 8
	kT = qP + kS
	if uint64(kS) < uint64(kT) {
		goto Q
	}
	switch base.I32_wrap_i64(kT) - 1 {
	case 0, 1, 2, 3, 4, 5, 6:
		goto Q
	default:
	}
ck:
	if ef == 0 {
		goto cl
	}
cm:
	iR = bh + 1
	no = *(*int32)(unsafe.Add(a, uint64(S)))
	if uint32(iR) < uint32(no) {
		bh = iR
		goto cj
	}
	cI = iR
	iS = no
P:
	if cI == iS {
		goto e
	}
	if cI == 0 {
		goto e
	}
	cc = cb | base.I64_extend_i32_u(cI)
	if guarded && uint64(int64(uint64(cc)>>55)&504+12024160) >= m.MaxMem || !guarded && uint64(int64(uint64(cc)>>55)&504+12024160)|(m.MemSize.Load()-uint64(int64(uint64(cc)>>55)&504+12024160+8)) >= 1<<48 {
		panic(oob{})
	}
	fE = *(*int64)(unsafe.Add(a, uint64(int64(uint64(cc)>>55)&504+12024160)))
	if guarded && uint64(fE+80) >= m.MaxMem || !guarded && uint64(fE+80)|(m.MemSize.Load()-uint64(fE+80+8)) >= 1<<48 {
		panic(oob{})
	}
	qS = *(*int64)(unsafe.Add(a, uint64(fE+80)))
	kU = 8
	cd = qS + int64(uint64(cc)>>(uint(kU)%64))&1125899906842623*48 + kU
	if guarded && uint64(cd) >= m.MaxMem || !guarded && uint64(cd)|(m.MemSize.Load()-uint64(cd+8)) >= 1<<48 {
		panic(oob{})
	}
	kV = *(*int64)(unsafe.Add(a, uint64(cd)))
	if kV == 0 {
		goto R
	}
	dz = kV
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kW = 3
	a8 = cc & 255 << (uint(kW) % 64)
	if guarded && uint64(dz+a8) >= m.MaxMem || !guarded && uint64(dz+a8)|(m.MemSize.Load()-uint64(dz+a8+8)) >= 1<<48 {
		panic(oob{})
	}
	kX = *(*int64)(unsafe.Add(a, uint64(dz+a8)))
	if kX&kW != 2 {
		goto R
	}
	qT = *(*int64)(unsafe.Add(a, _consts[48]))
	dA = qT + kX<<4&9223372036854775744
	if guarded && uint64(dA+8) >= m.MaxMem || !guarded && uint64(dA+8)|(m.MemSize.Load()-uint64(dA+8+8)) >= 1<<48 {
		panic(oob{})
	}
	kY = *(*int64)(unsafe.Add(a, uint64(dA+8)))
	kZ = 1
	if kY&kZ == 0 {
		goto co
	}
	dB = kY - kZ
cp:
	ce = dB + 52
	if guarded && uint64(ce) >= m.MaxMem || !guarded && uint64(ce)|(m.MemSize.Load()-uint64(ce+4)) >= 1<<48 {
		panic(oob{})
	}
	uf = *(*int32)(unsafe.Add(a, uint64(ce)))
	eg = uf
cq:
	B++
	if B&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eg == 0 {
		goto S
	}
	np = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint64(ce))), base.Ui32(eg), base.Ui32(eg+1)))
	if eg != np {
		eg = np
		goto cq
	}
	dC = *(*int64)(unsafe.Add(a, uint64(cd)))
	if dC == 0 {
		goto T
	}
	if guarded && uint64(a8+dC) >= m.MaxMem || !guarded && uint64(a8+dC)|(m.MemSize.Load()-uint64(a8+dC+8)) >= 1<<48 {
		panic(oob{})
	}
	k0 = *(*int64)(unsafe.Add(a, uint64(a8+dC)))
	if k0&3 != 2 {
		goto T
	}
	qU = *(*int64)(unsafe.Add(a, _consts[48]))
	dD = qU + k0<<4&9223372036854775744
	if guarded && uint64(dD+8) >= m.MaxMem || !guarded && uint64(dD+8)|(m.MemSize.Load()-uint64(dD+8+8)) >= 1<<48 {
		panic(oob{})
	}
	k1 = *(*int64)(unsafe.Add(a, uint64(dD+8)))
	k2 = 1
	if k1&k2 == 0 {
		goto cr
	}
	k3 = k1 - k2
cs:
	if k3 == dB {
		d = dB
		goto ct
	}
T:
	nq = 1
	ug = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(ce))), base.Ui32(nq)))
	if ug != nq {
		goto S
	}
	m.StepsLeft = b - 1
	Fn2824(m, dB)
	a = m.M
	b = m.StepsLeft
S:
	k4 = *(*int64)(unsafe.Add(a, uint64(cd)))
	if k4 != 0 {
		dz = k4
		goto cn
	}
R:
	d = 0
ct:
	if d == 0 {
		goto U
	}
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	qV = *(*int64)(unsafe.Add(a, uint64(d)))
	if base.I32_wrap_i64(qV)&1 == 0 {
		goto cu
	}
cv:
	nr = 0
	m.StepsLeft = b - 1
	uh = Fn2707(m, d, nr, 2, nr)
	a = m.M
	b = m.StepsLeft
cw:
	qY = *(*int64)(unsafe.Add(a, uint64(d)))
	if qY&2 != 0 {
		goto V
	}
cx:
	q1 = *(*int64)(unsafe.Add(a, uint64(d)))
	if q1&131072 == 0 {
		goto k
	}
	q2 = *(*int64)(unsafe.Add(a, uint64(d)))
	if q2&1024 == 0 {
		goto k
	}
	q3 = *(*int64)(unsafe.Add(a, uint64(d)))
	if q3&2 != 0 {
		goto k
	}
	if !guarded && uint64(d+40)|(m.MemSize.Load()-uint64(d+40+8)) >= 1<<48 {
		panic(oob{})
	}
	ad = *(*int64)(unsafe.Add(a, uint64(d+40)))
	if guarded && uint64(int64(uint64(ad)>>55)&504+12024160) >= m.MaxMem || !guarded && uint64(int64(uint64(ad)>>55)&504+12024160)|(m.MemSize.Load()-uint64(int64(uint64(ad)>>55)&504+12024160+8)) >= 1<<48 {
		panic(oob{})
	}
	fF = *(*int64)(unsafe.Add(a, uint64(int64(uint64(ad)>>55)&504+12024160)))
	if guarded && uint64(fF+80) >= m.MaxMem || !guarded && uint64(fF+80)|(m.MemSize.Load()-uint64(fF+80+8)) >= 1<<48 {
		panic(oob{})
	}
	fG = *(*int64)(unsafe.Add(a, uint64(fF+80)))
	k6 = ad & 255
	q4 = *(*int64)(unsafe.Add(a, uint64(d)))
	if q4&64 != 0 {
		goto cy
	}
	ns = 1
cz:
	if guarded {
		if uint64(fG)+uint64(int64(uint64(ad)>>8)&1125899906842623)*48+8 >= m.MaxMem {
			panic(oob{})
		}
	}
	cf = k6 << 3
	im = k6 + 1
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(fG+int64(uint64(ad)>>8)&1125899906842623*48+8)|(m.MemSize.Load()-uint64(fG+int64(uint64(ad)>>8)&1125899906842623*48+8+8)) >= 1<<48 {
		panic(oob{})
	}
	fH = *(*int64)(unsafe.Add(a, uint64(fG+int64(uint64(ad)>>8)&1125899906842623*48+8)))
	if guarded && uint64(fH+cf) >= m.MaxMem || !guarded && uint64(fH+cf)|(m.MemSize.Load()-uint64(fH+cf+8)) >= 1<<48 {
		panic(oob{})
	}
	k7 = *(*int64)(unsafe.Add(a, uint64(fH+cf)))
	uj = base.B2i32(1152921504606846975 < uint64(k7))
	if uj == 0 {
		goto cB
	}
cC:
	if 1152921504606846975 < uint64(k7) {
		goto k
	}
	k8 = 0
	cg = *(*int64)(unsafe.Add(a, uint64(d+40)))
	if guarded && uint64(int64(uint64(cg)>>55)&504+12024160) >= m.MaxMem || !guarded && uint64(int64(uint64(cg)>>55)&504+12024160)|(m.MemSize.Load()-uint64(int64(uint64(cg)>>55)&504+12024160+8)) >= 1<<48 {
		panic(oob{})
	}
	fI = *(*int64)(unsafe.Add(a, uint64(int64(uint64(cg)>>55)&504+12024160)))
	if guarded && uint64(fI+80) >= m.MaxMem || !guarded && uint64(fI+80)|(m.MemSize.Load()-uint64(fI+80+8)) >= 1<<48 {
		panic(oob{})
	}
	q5 = *(*int64)(unsafe.Add(a, uint64(fI+80)))
	bw = q5 + int64(uint64(cg)>>8)&1125899906842623*48
	m.StepsLeft = b - 1
	Fn1532(m, bw)
	a = m.M
	b = m.StepsLeft
	q6 = *(*int64)(unsafe.Add(a, uint64(d)))
	if q6&64 != k8 {
		goto cD
	}
	k9 = 1
cE:
	la = k8 - k9
	m.StepsLeft = b - 1
	Fn3014(m, 2319296, 19, la)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3725(m, d, 41, base.I32_wrap_i64(la))
	a = m.M
	b = m.StepsLeft
	q8 = 0
	m.StepsLeft = b - 1
	Fn3621(m, bw, d, cg, q8)
	a = m.M
	b = m.StepsLeft
	nt = 1
	if guarded && uint64(bw) >= m.MaxMem || !guarded && uint64(bw)|(m.MemSize.Load()-uint64(bw+2)) >= 1<<48 {
		panic(oob{})
	}
	uk = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(bw)), 65535, base.Ui32(nt)))
	ul = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if ul != 0 {
		goto cF
	}
cG:
	q9 = *(*int64)(unsafe.Add(a, uint64(d)))
	if q9&64 != 0 {
		goto cH
	}
	nu = nt
cI:
	if !guarded && uint64(d+52)|(m.MemSize.Load()-uint64(d+52+4)) >= 1<<48 {
		panic(oob{})
	}
	un = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(d+52))), base.Ui32(nu)))
	ra = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(d))), base.Ui64(int64(16))))
k:
	rb = 0
	rc = m.G0
	aw = rc - 16
	m.G0 = aw
	rd = int64(base.AtomicRmwXorU64((*uint64)(unsafe.Add(a, uint64(d))), base.Ui64(int64(1))))
	if rd&128 != rb {
		goto cJ
	}
cK:
	m.G0 = aw + 16
	nv = 1
	if !guarded && uint64(d+52)|(m.MemSize.Load()-uint64(d+52+4)) >= 1<<48 {
		panic(oob{})
	}
	up = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(d+52))), base.Ui32(nv)))
	if up != nv {
		goto U
	}
	io = 0
	rh = m.G0
	T = rh - 16
	m.G0 = T
	if guarded && uint64(T) >= m.MaxMem || !guarded && uint64(T)|(m.MemSize.Load()-uint64(T+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(T)+8)) = io
	*(*int64)(unsafe.Add(a, uint64(T))) = io
	m.StepsLeft = b - 1
	Fn2825(m, d, T+8, T)
	a = m.M
	b = m.StepsLeft
	lc = *(*int64)(unsafe.Add(a, uint64(T)+8))
	if lc != io {
		goto cL
	}
cM:
	uq = *(*int32)(unsafe.Add(a, _consts[49]))
	if 0 < uq {
		goto cN
	}
cO:
	rj = *(*int64)(unsafe.Add(a, uint64(d)))
	if rj&64 != 0 {
		goto cP
	}
	nw = 0
cQ:
	m.StepsLeft = b - 1
	Fn3404(m, d, nw)
	a = m.M
	b = m.StepsLeft
	m.G0 = T + 16
U:
	rk = *(*int64)(unsafe.Add(a, uint64(R)))
	if rk&-4611686018427387905 != 0 {
		nm = cI
		goto cg
	}
e:
	rl = *(*int64)(unsafe.Add(a, uint64(R)))
	if rl&-4611686018427387905 == 0 {
		ld = aX
		le = aY
		lf = aZ
		lg = a0
		lh = a1
		li = a2
		lj = a3
		lk = a4
		ll = a5
		lm = a6
		goto N
	}
	a9 = m.G1
	if guarded && uint64(a9) >= m.MaxMem || !guarded && uint64(a9)|(m.MemSize.Load()-uint64(a9+8)) >= 1<<48 {
		panic(oob{})
	}
	rm = *(*int64)(unsafe.Add(a, uint64(a9)))
	if rm&4 == 0 {
		goto W
	}
	if !guarded && uint64(a9+44)|(m.MemSize.Load()-uint64(a9+44+4)) >= 1<<48 {
		panic(oob{})
	}
	us = *(*int32)(unsafe.Add(a, uint64(a9+44)))
	if us&8388608 != 0 {
		goto W
	}
	s = aX
	dF = aY
	ba = aZ
	w = a0
	ch = a1
	ci = a2
	cj = a3
	bb = a4
	U = a5
	ck = a6
	cJ = -512
i:
	m.G0 = dF + 208
	if guarded && uint64(ba) >= m.MaxMem || !guarded && uint64(ba)|(m.MemSize.Load()-uint64(ba+8)) >= 1<<48 {
		panic(oob{})
	}
	fJ = *(*int64)(unsafe.Add(a, uint64(ba)))
	nz = 0
	if guarded && uint64(fJ+984) >= m.MaxMem || !guarded && uint64(fJ+984)|(m.MemSize.Load()-uint64(fJ+984+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fJ+984))) = uint8(nz)
	if cJ == nz {
		goto bf
	}
	rp = 12024140
	m.StepsLeft = b - 1
	Fn1532(m, rp)
	a = m.M
	b = m.StepsLeft
	dG = w + 240
	m.StepsLeft = b - 1
	Fn1532(m, dG)
	a = m.M
	b = m.StepsLeft
	rq = m.G0
	ae = rq - 32
	m.G0 = ae
	dH = w + 152
	if guarded && uint64(dH) >= m.MaxMem || !guarded && uint64(dH)|(m.MemSize.Load()-uint64(dH+4)) >= 1<<48 {
		panic(oob{})
	}
	rr = int64(*(*uint32)(unsafe.Add(a, uint64(dH))))
	rs = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, _consts[42])), base.Ui64(rr)))
	rt = 12024392
	ru = *(*int64)(unsafe.Add(a, _consts[43]))
	rv = int64(*(*uint32)(unsafe.Add(a, uint64(dH))))
	*(*int64)(unsafe.Add(a, _consts[43])) = ru + rv
	iT = *(*int32)(unsafe.Add(a, _consts[21]))
	if guarded && uint64(ae) >= m.MaxMem || !guarded && uint64(ae)|(m.MemSize.Load()-uint64(ae+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(ae)+28)) = iT
	if iT&65535 != int32(uint32(iT)>>16) {
		goto cR
	}
	*(*int64)(unsafe.Add(a, uint64(ae+16))) = 264339
	*(*int32)(unsafe.Add(a, uint64(ae)+8)) = 2998
	*(*int64)(unsafe.Add(a, uint64(ae))) = 264183
	m.StepsLeft = b - 1
	Fn1568(m, 264197, ae)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn424(m, 264242, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	sM = *(*int32)(unsafe.Add(a, uint64(Y+76)))
	mA = (sM + 255) & -256
	if mA != 0 {
		goto cS
	}
cT:
	m.G0 = C + 32
	goto b6
cS:
	ga = iZ
	je = iZ
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	og = *(*int64)(unsafe.Add(a, uint64(Y+80)))
	bL = og + ga
	m.StepsLeft = b - 1
	Fn1532(m, bL)
	a = m.M
	b = m.StepsLeft
	oh = 0
	if guarded && uint64(bL) >= m.MaxMem || !guarded && uint64(bL)|(m.MemSize.Load()-uint64(bL+2)) >= 1<<48 {
		panic(oob{})
	}
	sN = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(bL)), 65535, base.Ui32(int32(1))))
	sO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if sO != 0 {
		goto cV
	}
cW:
	jf = je + 256
	if uint64(jf) < uint64(base.I64_extend_i32_u(mA)) {
		ga = ga + 48
		je = jf
		goto cU
	}
	goto cT
cV:
	m.StepsLeft = b - 1
	Fn227(m, bL)
	a = m.M
	b = m.StepsLeft
	goto cW
X:
	if guarded && uint64(bR) >= m.MaxMem || !guarded && uint64(bR)|(m.MemSize.Load()-uint64(bR+8)) >= 1<<48 {
		panic(oob{})
	}
	ro = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(bR))), base.Ui64(int64(-256))))
	if ro&-253 == 258 {
		goto cX
	}
cY:
	ny = 1
	if guarded && uint64(bP+116) >= m.MaxMem || !guarded && uint64(bP+116)|(m.MemSize.Load()-uint64(bP+116+4)) >= 1<<48 {
		panic(oob{})
	}
	ut = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(bP+116))), base.Ui32(ny)))
	if ut == ny {
		goto cZ
	}
c0:
	s = jU
	dF = g
	ba = jV
	w = jW
	ch = jY
	ci = jZ
	cj = j0
	bb = j1
	U = j2
	ck = j3
	cJ = nx
	goto i
N:
	s = ld
	dF = le
	ba = lf
	w = lg
	ch = lh
	ci = li
	cj = lj
	bb = lk
	U = ll
	ck = lm
	cJ = 0
	goto i
c1:
	s = aX
	dF = aY
	ba = aZ
	w = a0
	ch = a1
	ci = a2
	cj = a3
	bb = a4
	U = a5
	ck = a6
	cJ = -512
	goto i
b8:
	m.StepsLeft = b - 1
	Fn1532(m, 12017956)
	a = m.M
	b = m.StepsLeft
	oo = 2222736
	jg = *(*int64)(unsafe.Add(a, _consts[46]))
	if jg == oo {
		gA = ev
		gB = cW
		gC = ew
		gD = ex
		gE = ey
		gF = ez
		gG = eA
		gH = eB
		gI = eC
		gJ = eD
		gK = eE
		gL = eF
		gM = eG
		gN = eH
		gO = eI
		gP = eJ
		iH = ea
		goto Y
	}
	gc = ev
	j = jg
	f = cW
	gd = ew
	ge = ex
	gf = ey
	gg = ez
	gh = eA
	gi = eB
	gj = eC
	gk = eD
	eK = cW + 256
	gl = eE
	gm = eF
	gn = eG
	gp = eH
	gq = eI
	gr = eJ
	sQ = ea
	iE = ea
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = j - 24
	if guarded && uint64(cX) >= m.MaxMem || !guarded && uint64(cX)|(m.MemSize.Load()-uint64(cX+8)) >= 1<<48 {
		panic(oob{})
	}
	op = *(*int64)(unsafe.Add(a, uint64(cX)))
	if op == 0 {
		goto c2
	}
	bO = j + 60
	mC = 1
	or = 0
	if guarded && uint64(bO) >= m.MaxMem || !guarded && uint64(bO)|(m.MemSize.Load()-uint64(bO+4)) >= 1<<48 {
		panic(oob{})
	}
	sR = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(bO))), base.Ui32(mC)))
	sS = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[50]), 65535, base.Ui32(mC)))
	sT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if sT != 0 {
		goto c3
	}
c4:
	eL = j + 112
	if !guarded && uint64(eL)|(m.MemSize.Load()-uint64(eL+8)) >= 1<<48 {
		panic(oob{})
	}
	os = *(*int64)(unsafe.Add(a, uint64(eL)))
	jh = 248
	mD = 0
	base.MemoryFill64(m, f+jh, mD, int64(256))
	base.MemoryFill64(m, f, mD, jh)
	if guarded {
		if uint64(f) >= m.MaxMem {
			panic(oob{})
		}
	}
	ji = 0
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mE = 0
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+251)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(f)+250)) = uint8(mE)
	*(*uint16)(unsafe.Add(a, uint64(f)+248)) = uint16(mE)
	cY = 0
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+560)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f)+552)) = cY
	*(*int64)(unsafe.Add(a, uint64(f)+544)) = cY
	*(*int64)(unsafe.Add(a, uint64(f)+536)) = cY
	*(*int64)(unsafe.Add(a, uint64(f)+528)) = 3
	*(*int64)(unsafe.Add(a, uint64(f)+520)) = cY
	*(*int64)(unsafe.Add(a, uint64(f)+512)) = ji
	*(*int64)(unsafe.Add(a, uint64(f)+504)) = os + 8
	m.StepsLeft = b - 1
	jj = Fn16456(m, f+504, -1)
	a = m.M
	b = m.StepsLeft
	if jj != cY {
		goto c6
	}
c7:
	cH = 0
l:
	m.StepsLeft = b - 1
	Fn164(m)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if guarded && uint64(ak+8) >= m.MaxMem || !guarded && uint64(ak+8)|(m.MemSize.Load()-uint64(ak+8+4)) >= 1<<48 {
		panic(oob{})
	}
	s4 = *(*int32)(unsafe.Add(a, uint64(ak+8)))
	if s4 != 0 {
		goto p
	}
	if guarded && uint64(ak) >= m.MaxMem || !guarded && uint64(ak)|(m.MemSize.Load()-uint64(ak+8)) >= 1<<48 {
		panic(oob{})
	}
	oR = *(*int64)(unsafe.Add(a, uint64(ak)))
	if oR&16 == 0 {
		goto p
	}
	s5 = m.G2
	if s5 == 0 {
		goto p
	}
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1106(m, 1)
	a = m.M
	b = m.StepsLeft
	oS = *(*int64)(unsafe.Add(a, uint64(ak)))
	if oS&16 != 0 {
		goto c8
	}
c9:
	m.StepsLeft = b - 1
	Fn1532(m, 12017956)
	a = m.M
	b = m.StepsLeft
	mL = 1
	s6 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(bO))), base.Ui32(mL)))
	if s6 == mL {
		goto da
	}
db:
	if cH != 0 {
		jx = gc
		jy = f
		jz = gd
		jA = ge
		jB = gf
		jC = gg
		jD = gh
		jE = gi
		jF = gj
		jG = gk
		jH = gl
		jI = gm
		jJ = gn
		jK = gp
		jL = gq
		jM = gr
		mM = cH
		mN = iE
		goto dc
	}
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	gy = *(*int64)(unsafe.Add(a, uint64(j)))
	if j == gy {
		goto dd
	}
	oU = *(*int64)(unsafe.Add(a, uint64(cX)))
	if oU != 0 {
		gz = gy
		goto de
	}
	bn = gy
df:
	c3 = 8
	c4 = j + c3
	if guarded && uint64(c4) >= m.MaxMem || !guarded && uint64(c4)|(m.MemSize.Load()-uint64(c4+8)) >= 1<<48 {
		panic(oob{})
	}
	c5 = *(*int64)(unsafe.Add(a, uint64(c4)))
	if guarded && uint64(bn+c3) >= m.MaxMem || !guarded && uint64(bn+c3)|(m.MemSize.Load()-uint64(bn+c3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bn+c3))) = c5
	if guarded && uint64(c5) >= m.MaxMem || !guarded && uint64(c5)|(m.MemSize.Load()-uint64(c5+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c5))) = bn
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(j))) = j
	*(*int64)(unsafe.Add(a, uint64(c4))) = j
	gz = bn
de:
	if gz != 2222736 {
		j = gz
		goto Z
	}
	gA = gc
	gB = f
	gC = gd
	gD = ge
	gE = gf
	gF = gg
	gG = gh
	gH = gi
	gI = gj
	gJ = gk
	gK = gl
	gL = gm
	gM = gn
	gN = gp
	gO = gq
	gP = gr
	iH = iE
Y:
	jx = gA
	jy = gB
	jz = gC
	jA = gD
	jB = gE
	jC = gF
	jD = gG
	jE = gH
	jF = gI
	jG = gJ
	jH = gK
	jI = gL
	jJ = gM
	jK = gN
	jL = gO
	jM = gP
	mM = 0
	mN = iH
dc:
	oV = 0
	s7 = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[50]), 65535, base.Ui32(int32(1))))
	s8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if s8 != 0 {
		goto dg
	}
dh:
	eP = jx
	jN = jy
	eQ = jz
	eR = jA
	eS = jB
	eT = jC
	bo = jD
	eU = jE
	eV = jF
	gQ = jG
	eW = jH
	eX = jI
	eY = jJ
	gR = jK
	gS = jL
	gT = jM
	iI = mM
	iJ = mN
	goto b9
c2:
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	oq = *(*int64)(unsafe.Add(a, uint64(j)))
	bn = oq
	goto df
c3:
	m.StepsLeft = b - 1
	Fn227(m, 12017956)
	a = m.M
	b = m.StepsLeft
	goto c4
aa:
	jq = 0
	eO = *(*int64)(unsafe.Add(a, uint64(eL)))
	if guarded {
		if uint64(f)+256 >= m.MaxMem {
			panic(oob{})
		}
	}
	gv = jq
	jr = jq
	iG = 0
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = gv + f
	if !guarded && uint64(bm+256)|(m.MemSize.Load()-uint64(bm+256+8)) >= 1<<48 {
		panic(oob{})
	}
	oD = *(*int64)(unsafe.Add(a, uint64(bm+256)))
	*(*int64)(unsafe.Add(a, uint64(f)+504)) = oD
	if guarded && uint64(bm) >= m.MaxMem || !guarded && uint64(bm)|(m.MemSize.Load()-uint64(bm+8)) >= 1<<48 {
		panic(oob{})
	}
	oE = *(*int64)(unsafe.Add(a, uint64(bm)))
	if guarded && uint64(eO+56) >= m.MaxMem || !guarded && uint64(eO+56)|(m.MemSize.Load()-uint64(eO+56+4)) >= 1<<48 {
		panic(oob{})
	}
	sY = *(*int32)(unsafe.Add(a, uint64(eO+56)))
	js = 0
	m.StepsLeft = b - 1
	mH = Fn2904(m, j - -64, oE, f+504, 2, sY, js, js)
	a = m.M
	b = m.StepsLeft
	if mH == 0 {
		goto dj
	}
	mK = -12
	if mH == mK {
		cH = mK
		goto l
	}
	f4 = iG
dk:
	jv = jr + 1
	c2 = int64(*(*uint8)(unsafe.Add(a, uint64(f)+248)))
	if uint64(jv) < uint64(c2) {
		gv = gv + 8
		jr = jv
		iG = f4
		goto di
	}
	if f4 < 0 {
		cH = f4
		goto l
	}
	aH = m.G1
	if guarded && uint64(aH) >= m.MaxMem || !guarded && uint64(aH)|(m.MemSize.Load()-uint64(aH+8)) >= 1<<48 {
		panic(oob{})
	}
	oO = *(*int64)(unsafe.Add(a, uint64(aH)))
	if oO&4 == 0 {
		goto ab
	}
	if !guarded && uint64(aH+44)|(m.MemSize.Load()-uint64(aH+44+4)) >= 1<<48 {
		panic(oob{})
	}
	s3 = *(*int32)(unsafe.Add(a, uint64(aH+44)))
	if s3&8388608 != 0 {
		goto ab
	}
	cH = -512
	goto l
c6:
	cZ = jj
	bE = 0
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jk = cZ - 1026
	if 4 < uint64(jk) {
		goto ac
	}
	switch base.I32_wrap_i64(jk) - 1 {
	case 0, 1, 2:
		goto ac
	case 3:
		bf = bE
		goto f
	default:
	}
	*(*int64)(unsafe.Add(a, uint64(f)+528)) = 3
	bf = bE
f:
	Z = *(*int64)(unsafe.Add(a, uint64(f)+528))
	if Z == 0 {
		goto b
	}
	if Z&3 != 0 {
		goto b
	}
	if guarded && uint64(Z) >= m.MaxMem || !guarded && uint64(Z)|(m.MemSize.Load()-uint64(Z+1)) >= 1<<48 {
		panic(oob{})
	}
	sX = int32(*(*uint8)(unsafe.Add(a, uint64(Z))))
	if sX != 0 {
		goto b
	}
	jp = *(*int64)(unsafe.Add(a, uint64(f)+512))
	mF = int32(*(*uint8)(unsafe.Add(a, uint64(f)+522)))
	if jp&63 != base.I64_extend_i32_u(mF)&255 {
		goto b
	}
	eN = jp + 1
	bF = mF
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eN == 0 {
		goto b
	}
	if bF&255 == 63 {
		goto b
	}
	c0 = 3
	if guarded && uint64(Z+48+base.I64_extend_i32_u(bF)&255<<(uint(c0)%64)) >= m.MaxMem || !guarded && uint64(Z+48+base.I64_extend_i32_u(bF)&255<<(uint(c0)%64))|(m.MemSize.Load()-uint64(Z+48+base.I64_extend_i32_u(bF)&255<<(uint(c0)%64)+8)) >= 1<<48 {
		panic(oob{})
	}
	gt = *(*int64)(unsafe.Add(a, uint64(Z+48+base.I64_extend_i32_u(bF)&255<<(uint(c0)%64))))
	if gt&c0 == 2 {
		goto b
	}
	mG = bF + 1
	*(*uint8)(unsafe.Add(a, uint64(f)+522)) = uint8(mG)
	*(*int64)(unsafe.Add(a, uint64(f)+512)) = eN
	if gt == 0 {
		eN = eN + 1
		bF = mG
		goto dm
	}
	gu = gt
dn:
	if gu != 0 {
		cZ = gu
		bE = bf
		goto dl
	}
	*(*uint8)(unsafe.Add(a, uint64(f)+248)) = uint8(bf)
	if bf&255 != 0 {
		goto aa
	}
	goto c7
ac:
	if cZ&1 == 0 {
		bf = bE
		goto f
	}
	if sQ != base.I32_wrap_i64(int64(uint64(cZ)>>59)) {
		bf = bE
		goto f
	}
	aG = base.I64_extend_i32_u(bE) & 255 << 3
	ot = *(*int64)(unsafe.Add(a, uint64(f)+512))
	if guarded && uint64(f+aG) >= m.MaxMem || !guarded && uint64(f+aG)|(m.MemSize.Load()-uint64(f+aG+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f+aG))) = ot
	if guarded && uint64(aG+eK) >= m.MaxMem || !guarded && uint64(aG+eK)|(m.MemSize.Load()-uint64(aG+eK+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aG+eK))) = cZ
	iF = bE + 1
	if iF&255 == 31 {
		goto do
	}
	eM = m.G1
	if guarded && uint64(eM) >= m.MaxMem || !guarded && uint64(eM)|(m.MemSize.Load()-uint64(eM+8)) >= 1<<48 {
		panic(oob{})
	}
	ou = *(*int64)(unsafe.Add(a, uint64(eM)))
	if ou&16 == 0 {
		bf = iF
		goto f
	}
	jl = f + 528
	bl = *(*int64)(unsafe.Add(a, uint64(jl)))
	if bl&3 != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint64(jl))) = 3
	if bl != 0 {
		goto dp
	}
	jo = f + 512
	oz = *(*int64)(unsafe.Add(a, uint64(jo)))
	*(*int64)(unsafe.Add(a, uint64(jo))) = oz + 1
q:
	m.StepsLeft = b - 1
	Fn164(m)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if guarded && uint64(ai+8) >= m.MaxMem || !guarded && uint64(ai+8)|(m.MemSize.Load()-uint64(ai+8+4)) >= 1<<48 {
		panic(oob{})
	}
	sV = *(*int32)(unsafe.Add(a, uint64(ai+8)))
	if sV != 0 {
		goto r
	}
	if guarded && uint64(ai) >= m.MaxMem || !guarded && uint64(ai)|(m.MemSize.Load()-uint64(ai+8)) >= 1<<48 {
		panic(oob{})
	}
	oA = *(*int64)(unsafe.Add(a, uint64(ai)))
	if oA&16 == 0 {
		goto r
	}
	sW = m.G2
	if sW == 0 {
		goto r
	}
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1106(m, 1)
	a = m.M
	b = m.StepsLeft
	oB = *(*int64)(unsafe.Add(a, uint64(ai)))
	if oB&16 != 0 {
		goto dq
	}
dr:
	bf = iF
	goto f
do:
	sU = 31
	*(*uint8)(unsafe.Add(a, uint64(f)+248)) = uint8(sU)
	goto aa
dp:
	ov = int64(*(*uint8)(unsafe.Add(a, uint64(f+522))))
	if !(uint64(ov) <= 62) {
	}
	gs = f + 512
	ow = *(*int64)(unsafe.Add(a, uint64(gs)))
	if guarded && uint64(bl) >= m.MaxMem || !guarded && uint64(bl)|(m.MemSize.Load()-uint64(bl+1)) >= 1<<48 {
		panic(oob{})
	}
	ox = int64(*(*uint8)(unsafe.Add(a, uint64(bl))))
	jm = ow & (int64(-1) << (uint(ox) % 64))
	*(*int64)(unsafe.Add(a, uint64(gs))) = jm
	oy = int64(*(*uint8)(unsafe.Add(a, uint64(bl))))
	jn = int64(1)<<(uint(oy)%64) + jm
	*(*int64)(unsafe.Add(a, uint64(gs))) = jn
	if jn != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint64(f+528))) = 1
	goto q
r:
	m.StepsLeft = b - 1
	Fn1797(m)
	a = m.M
	b = m.StepsLeft
	goto dr
b:
	m.StepsLeft = b - 1
	oC = Fn16456(m, f+504, -1)
	a = m.M
	b = m.StepsLeft
	gu = oC
	goto dn
dj:
	r = *(*int64)(unsafe.Add(a, uint64(f)+504))
	oF = 0
	oG = m.G0
	aj = oG - 16
	m.G0 = aj
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+8)) >= 1<<48 {
		panic(oob{})
	}
	oH = int64(base.AtomicRmwXorU64((*uint64)(unsafe.Add(a, uint64(r))), base.Ui64(int64(1))))
	if oH&128 != oF {
		goto ds
	}
dt:
	m.G0 = aj + 16
	mI = 1
	if !guarded && uint64(r+52)|(m.MemSize.Load()-uint64(r+52+4)) >= 1<<48 {
		panic(oob{})
	}
	s0 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(r+52))), base.Ui32(mI)))
	if s0 == mI {
		goto du
	}
dv:
	f4 = iG + 1
	goto dk
ds:
	if guarded && uint64(aj) >= m.MaxMem || !guarded && uint64(aj)|(m.MemSize.Load()-uint64(aj+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aj)+8)) = 0
	*(*int64)(unsafe.Add(a, uint64(aj))) = r
	jt = int64(uint64(r*7046029254386353131)>>56) * 24
	gw = jt + 1165952
	m.StepsLeft = b - 1
	oI = Fn1533(m, gw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1406(m, gw, aj)
	a = m.M
	b = m.StepsLeft
	c1 = jt + 1165960
	if guarded && uint64(c1) >= m.MaxMem || !guarded && uint64(c1)|(m.MemSize.Load()-uint64(c1+8)) >= 1<<48 {
		panic(oob{})
	}
	oJ = *(*int64)(unsafe.Add(a, uint64(c1)))
	if oJ != c1 {
		goto dw
	}
dx:
	oK = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(r))), base.Ui64(int64(-129))))
dy:
	m.StepsLeft = b - 1
	Fn1536(m, gw, oI)
	a = m.M
	b = m.StepsLeft
	goto dt
dw:
	sZ = *(*int32)(unsafe.Add(a, uint64(aj)+12))
	if sZ != 0 {
		goto dy
	}
	goto dx
du:
	gx = 0
	oL = m.G0
	N = oL - 16
	m.G0 = N
	if guarded && uint64(N) >= m.MaxMem || !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(N)+8)) = gx
	*(*int64)(unsafe.Add(a, uint64(N))) = gx
	m.StepsLeft = b - 1
	Fn2825(m, r, N+8, N)
	a = m.M
	b = m.StepsLeft
	ju = *(*int64)(unsafe.Add(a, uint64(N)+8))
	if ju != gx {
		goto dz
	}
dA:
	s1 = *(*int32)(unsafe.Add(a, _consts[49]))
	if 0 < s1 {
		goto dB
	}
dC:
	oN = *(*int64)(unsafe.Add(a, uint64(r)))
	if oN&64 != 0 {
		goto dD
	}
	mJ = 0
dE:
	m.StepsLeft = b - 1
	Fn3404(m, r, mJ)
	a = m.M
	b = m.StepsLeft
	m.G0 = N + 16
	goto dv
dz:
	oM = *(*int64)(unsafe.Add(a, uint64(N)))
	m.StepsLeft = b - 1
	Fn1536(m, ju+80, oM)
	a = m.M
	b = m.StepsLeft
	goto dA
dB:
	m.StepsLeft = b - 1
	Fn3780(m, r)
	a = m.M
	b = m.StepsLeft
	goto dC
dD:
	if guarded && uint64(r - -64) >= m.MaxMem || !guarded && uint64(r - -64)|(m.MemSize.Load()-uint64(r - -64 + 1)) >= 1<<48 {
		panic(oob{})
	}
	s2 = int32(*(*uint8)(unsafe.Add(a, uint64(r - -64))))
	mJ = s2
	goto dE
ab:
	oP = *(*int64)(unsafe.Add(a, uint64(aH)))
	if oP&2 == 0 {
		if guarded && uint64(f+(c2-1)&4294967295<<3) >= m.MaxMem || !guarded && uint64(f+(c2-1)&4294967295<<3)|(m.MemSize.Load()-uint64(f+(c2-1)&4294967295<<3+8)) >= 1<<48 {
			panic(oob{})
		}
		oQ = *(*int64)(unsafe.Add(a, uint64(f+(c2-1)&4294967295<<3)))
		ji = oQ
		goto c5
	}
	cH = -512
	goto l
p:
	m.StepsLeft = b - 1
	Fn1797(m)
	a = m.M
	b = m.StepsLeft
	goto c9
da:
	m.StepsLeft = b - 1
	Fn1399(m, bO)
	a = m.M
	b = m.StepsLeft
	goto db
dd:
	oT = 2222736
	jw = *(*int64)(unsafe.Add(a, _consts[46]))
	if jw == oT {
		gA = gc
		gB = f
		gC = gd
		gD = ge
		gE = gf
		gF = gg
		gG = gh
		gH = gi
		gI = gj
		gJ = gk
		gK = gl
		gL = gm
		gM = gn
		gN = gp
		gO = gq
		gP = gr
		iH = iE
		goto Y
	}
	j = jw
	goto Z
dg:
	m.StepsLeft = b - 1
	Fn227(m, 12017956)
	a = m.M
	b = m.StepsLeft
	goto dh
ca:
	aX = eP
	at = 2223872
	aY = eQ
	aZ = eR
	a0 = eS
	a1 = eT
	R = bo
	a2 = eU
	a3 = eV
	S = gQ
	a4 = eW
	a5 = eX
	a6 = eY
	cb = gR
	dx = gS
	au = gT
	ee = iJ
	goto j
dF:
	aX = h7
	at = kP
	aY = h8
	aZ = h9
	a0 = ia
	a1 = ib
	R = bv
	a2 = ic
	a3 = id
	S = ie
	a4 = ig
	a5 = ih
	a6 = ii
	cb = ij
	dx = ik
	au = il
	ee = iP
	goto j
O:
	oZ = *(*int64)(unsafe.Add(a, uint64(D)))
	if oZ&2 != 0 {
		goto dG
	}
	if guarded && uint64(c6) >= m.MaxMem || !guarded && uint64(c6)|(m.MemSize.Load()-uint64(c6+8)) >= 1<<48 {
		panic(oob{})
	}
	E = *(*int64)(unsafe.Add(a, uint64(c6)))
	if E == 2224048 {
		goto dH
	}
	gU = E - 176
	c7 = E - 60
	if guarded && uint64(c7) >= m.MaxMem || !guarded && uint64(c7)|(m.MemSize.Load()-uint64(c7+4)) >= 1<<48 {
		panic(oob{})
	}
	tb = *(*int32)(unsafe.Add(a, uint64(c7)))
	eb = tb
dI:
	B++
	if B&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eb == 0 {
		goto dJ
	}
	mO = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint64(c7))), base.Ui32(eb), base.Ui32(eb+1)))
	if mO != eb {
		eb = mO
		goto dI
	}
	o0 = 0
	tc = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[35]), 65535, base.Ui32(int32(1))))
	td = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if td != 0 {
		goto dK
	}
dL:
	mP = 1
	if guarded && uint64(O+116) >= m.MaxMem || !guarded && uint64(O+116)|(m.MemSize.Load()-uint64(O+116+4)) >= 1<<48 {
		panic(oob{})
	}
	te = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(O+116))), base.Ui32(mP)))
	if te == mP {
		goto dM
	}
dN:
	base.MemoryFill64(m, al, int32(0), int64(80))
	if guarded && uint64(y) >= m.MaxMem || !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+76)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(y)+72)) = 1
	*(*int64)(unsafe.Add(a, uint64(y))) = E - 112
	aa = E - 32
	o1 = 0
	jO = 256
	if guarded && uint64(aa) >= m.MaxMem || !guarded && uint64(aa)|(m.MemSize.Load()-uint64(aa+8)) >= 1<<48 {
		panic(oob{})
	}
	o2 = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(aa))), base.Ui64(jO)))
	gV = o2 + jO
	if o1 <= gV {
		goto ad
	}
	tf = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if tf == 0 {
		goto dO
	}
dP:
	eZ = aa + 8
	if !guarded && uint64(eZ)|(m.MemSize.Load()-uint64(eZ+8)) >= 1<<48 {
		panic(oob{})
	}
	o3 = *(*int64)(unsafe.Add(a, uint64(eZ)))
	c8 = o3
dQ:
	B++
	if B&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c8&3 != 1 {
		goto ad
	}
	jQ = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(eZ))), base.Ui64(c8), base.Ui64(c8|2)))
	if c8 != jQ {
		c8 = jQ
		goto dQ
	}
ad:
	if gV&-9223372036854775801 == 0 {
		goto dR
	}
	m.StepsLeft = b - 1
	o6 = Fn1509(m, aa, gV, 2)
	a = m.M
	b = m.StepsLeft
dS:
	if guarded && uint64(E+848) >= m.MaxMem || !guarded && uint64(E+848)|(m.MemSize.Load()-uint64(E+848+8)) >= 1<<48 {
		panic(oob{})
	}
	o7 = *(*int64)(unsafe.Add(a, uint64(E+848)))
	if o7&4194304 != 0 {
		hQ = aI
		fC = gU
		hR = y
		hS = aJ
		hT = aK
		bu = aa
		hU = E
		hV = D
		hW = aL
		hX = aM
		hY = aN
		hZ = aO
		h0 = aP
		h1 = aQ
		h2 = aR
		h3 = aS
		h4 = aT
		h5 = al
		h6 = aU
		iO = bg
		goto ae
	}
	m.StepsLeft = b - 1
	jR = Fn16346(m, y, -1)
	a = m.M
	b = m.StepsLeft
	if jR == 0 {
		hQ = aI
		fC = gU
		hR = y
		hS = aJ
		hT = aK
		bu = aa
		hU = E
		hV = D
		hW = aL
		hX = aM
		hY = aN
		hZ = aO
		h0 = aP
		h1 = aQ
		h2 = aR
		h3 = aS
		h4 = aT
		h5 = al
		h6 = aU
		iO = bg
		goto ae
	}
	gW = aI
	gX = gU
	gY = y
	gZ = aJ
	g0 = aK
	H = jR
	g1 = aa
	g2 = E
	g3 = D
	g4 = aL
	g5 = aM
	g6 = aN
	g7 = aO
	g8 = aP
	g9 = aQ
	ha = aR
	hb = aS
	hc = aT
	hd = al
	he = aU
	iK = bg
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(H - -64) >= m.MaxMem || !guarded && uint64(H - -64)|(m.MemSize.Load()-uint64(H - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	o8 = *(*int64)(unsafe.Add(a, uint64(H - -64)))
	if o8 != 0 {
		goto dU
	}
	hy = gW
	hz = gX
	fB = gY
	hA = gZ
	hB = g0
	hC = g1
	hD = g2
	hE = g3
	hF = g4
	hG = g5
	hH = g6
	hI = g7
	hJ = g8
	hK = g9
	hL = ha
	hM = hb
	hN = hc
	hO = hd
	hP = he
	iN = iK
dV:
	m.StepsLeft = b - 1
	Fn164(m)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if guarded && uint64(ar+8) >= m.MaxMem || !guarded && uint64(ar+8)|(m.MemSize.Load()-uint64(ar+8+4)) >= 1<<48 {
		panic(oob{})
	}
	t4 = *(*int32)(unsafe.Add(a, uint64(ar+8)))
	if t4 != 0 {
		goto s
	}
	if guarded && uint64(ar) >= m.MaxMem || !guarded && uint64(ar)|(m.MemSize.Load()-uint64(ar+8)) >= 1<<48 {
		panic(oob{})
	}
	qF = *(*int64)(unsafe.Add(a, uint64(ar)))
	if qF&16 == 0 {
		goto s
	}
	t5 = m.G2
	if t5 == 0 {
		goto s
	}
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1106(m, 1)
	a = m.M
	b = m.StepsLeft
	qG = *(*int64)(unsafe.Add(a, uint64(ar)))
	if qG&16 != 0 {
		goto dW
	}
dX:
	m.StepsLeft = b - 1
	kN = Fn16346(m, fB, -1)
	a = m.M
	b = m.StepsLeft
	if kN != 0 {
		gW = hy
		gX = hz
		gY = fB
		gZ = hA
		g0 = hB
		H = kN
		g1 = hC
		g2 = hD
		g3 = hE
		g4 = hF
		g5 = hG
		g6 = hH
		g7 = hI
		g8 = hJ
		g9 = hK
		ha = hL
		hb = hM
		hc = hN
		hd = hO
		he = hP
		iK = iN
		goto dT
	}
	hQ = hy
	fC = hz
	hR = fB
	hS = hA
	hT = hB
	bu = hC
	hU = hD
	hV = hE
	hW = hF
	hX = hG
	hY = hH
	hZ = hI
	h0 = hJ
	h1 = hK
	h2 = hL
	h3 = hM
	h4 = hN
	h5 = hO
	h6 = hP
	iO = iN
ae:
	if guarded && uint64(bu) >= m.MaxMem || !guarded && uint64(bu)|(m.MemSize.Load()-uint64(bu+8)) >= 1<<48 {
		panic(oob{})
	}
	qH = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(bu))), base.Ui64(int64(-256))))
	if qH&-253 == 258 {
		goto dY
	}
dZ:
	m.StepsLeft = b - 1
	Fn164(m)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if guarded && uint64(as+8) >= m.MaxMem || !guarded && uint64(as+8)|(m.MemSize.Load()-uint64(as+8+4)) >= 1<<48 {
		panic(oob{})
	}
	t6 = *(*int32)(unsafe.Add(a, uint64(as+8)))
	if t6 != 0 {
		goto t
	}
	if guarded && uint64(as) >= m.MaxMem || !guarded && uint64(as)|(m.MemSize.Load()-uint64(as+8)) >= 1<<48 {
		panic(oob{})
	}
	qI = *(*int64)(unsafe.Add(a, uint64(as)))
	if qI&16 == 0 {
		goto t
	}
	t7 = m.G2
	if t7 == 0 {
		goto t
	}
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1106(m, 1)
	a = m.M
	b = m.StepsLeft
	qJ = *(*int64)(unsafe.Add(a, uint64(as)))
	if qJ&16 != 0 {
		goto d0
	}
d1:
	m.StepsLeft = b - 1
	Fn1532(m, 1146944)
	a = m.M
	b = m.StepsLeft
	h7 = hQ
	kO = fC
	kP = fC
	h8 = hR
	h9 = hS
	ia = hT
	kQ = hU
	kR = hV
	ib = hW
	bv = hX
	ic = hY
	id = hZ
	ie = h0
	ig = h1
	ih = h2
	ii = h3
	ij = h4
	ik = h5
	il = h6
	iP = iO
d2:
	if guarded && uint64(bv) >= m.MaxMem || !guarded && uint64(bv)|(m.MemSize.Load()-uint64(bv+8)) >= 1<<48 {
		panic(oob{})
	}
	qK = *(*int64)(unsafe.Add(a, uint64(bv)))
	if qK&-4611686018427387905 != 0 {
		aI = h7
		O = kO
		y = h8
		aJ = h9
		aK = ia
		c6 = kQ
		D = kR
		aL = ib
		aM = bv
		aN = ic
		aO = id
		aP = ie
		aQ = ig
		aR = ih
		aS = ii
		aT = ij
		al = ik
		aU = il
		bg = iP
		goto cb
	}
	goto dF
dG:
	aX = aI
	at = O
	aY = y
	aZ = aJ
	a0 = aK
	a1 = aL
	R = aM
	a2 = aN
	a3 = aO
	S = aP
	a4 = aQ
	a5 = aR
	a6 = aS
	cb = aT
	dx = al
	au = aU
	ee = bg
	goto j
dH:
	aX = aI
	at = O
	aY = y
	aZ = aJ
	a0 = aK
	a1 = aL
	R = aM
	a2 = aN
	a3 = aO
	S = aP
	a4 = aQ
	a5 = aR
	a6 = aS
	cb = aT
	dx = al
	au = aU
	ee = bg
	goto j
dJ:
	h7 = aI
	kO = O
	kP = O
	h8 = y
	h9 = aJ
	ia = aK
	kQ = E
	kR = D
	ib = aL
	bv = aM
	ic = aN
	id = aO
	ie = aP
	ig = aQ
	ih = aR
	ii = aS
	ij = aT
	ik = al
	il = aU
	iP = bg
	goto d2
dK:
	m.StepsLeft = b - 1
	Fn227(m, 1146944)
	a = m.M
	b = m.StepsLeft
	goto dL
dM:
	m.StepsLeft = b - 1
	Fn381(m, O)
	a = m.M
	b = m.StepsLeft
	goto dN
dO:
	tg = 1
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(tg)
	jP = 0
	m.StepsLeft = b - 1
	Fn427(m, 175423, 253, jP, jP)
	a = m.M
	b = m.StepsLeft
	goto dP
dR:
	e0 = aa + 8
	o4 = m.G1
	if !guarded && uint64(e0)|(m.MemSize.Load()-uint64(e0+8)) >= 1<<48 {
		panic(oob{})
	}
	o5 = *(*int64)(unsafe.Add(a, uint64(e0)))
	*(*int64)(unsafe.Add(a, uint64(e0))) = o4 | o5&2 | 1
	goto dS
dU:
	c9 = H + 16
	if guarded && uint64(c9) >= m.MaxMem || !guarded && uint64(c9)|(m.MemSize.Load()-uint64(c9+8)) >= 1<<48 {
		panic(oob{})
	}
	e1 = *(*int64)(unsafe.Add(a, uint64(c9)))
	if guarded && uint64(e1+104) >= m.MaxMem || !guarded && uint64(e1+104)|(m.MemSize.Load()-uint64(e1+104+8)) >= 1<<48 {
		panic(oob{})
	}
	jS = *(*int64)(unsafe.Add(a, uint64(e1+104)))
	if guarded && uint64(H) >= m.MaxMem || !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+8)) >= 1<<48 {
		panic(oob{})
	}
	hf = *(*int64)(unsafe.Add(a, uint64(H)))
	jT = *(*int64)(unsafe.Add(a, uint64(H+8)))
	if guarded {
		if uint64(jS+int64(uint64(hf)>>36)&4088) >= m.MaxMem {
			panic(oob{})
		}
	}
	jU = gW
	bP = gX
	da = jS + int64(uint64(hf)>>36)&4088
	g = gY
	jV = gZ
	jW = g0
	bQ = hf
	ab = H
	bR = g1
	jX = jT
	o9 = g2
	am = g3
	jY = g4
	pa = g5
	jZ = g6
	pb = jT - 1
	an = c9
	j0 = g7
	pc = g8
	j1 = g9
	j2 = ha
	j3 = hb
	pd = hc
	pe = hd
	pf = he
	mQ = iK
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(bQ|549755813887) < uint64(pb) {
		goto d4
	}
	bS = jX
d5:
	if !guarded && uint64(da)|(m.MemSize.Load()-uint64(da+8)) >= 1<<48 {
		panic(oob{})
	}
	hg = *(*int64)(unsafe.Add(a, uint64(da)))
	if hg&15 == 1 {
		goto d6
	}
d7:
	if bS != jX {
		da = da + 8
		bQ = bS
		goto d3
	}
	hy = jU
	hz = bP
	fB = g
	hA = jV
	hB = jW
	hC = bR
	hD = o9
	hE = am
	hF = jY
	hG = pa
	hH = jZ
	hI = j0
	hJ = pc
	hK = j1
	hL = j2
	hM = j3
	hN = pd
	hO = pe
	hP = pf
	iN = mQ
	goto dV
d4:
	bS = bQ&-549755813888 + 549755813888
	goto d5
d6:
	if guarded {
		if uint64(hg<<2&72057594037923840|int64(uint64(bQ)>>27)&4088) >= m.MaxMem {
			panic(oob{})
		}
	}
	db = bQ
	bp = hg<<2&72057594037923840 | int64(uint64(bQ)>>27)&4088
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(db|1073741823) < uint64(bS-1) {
		goto d9
	}
	bT = bS
ea:
	if !guarded && uint64(bp)|(m.MemSize.Load()-uint64(bp+8)) >= 1<<48 {
		panic(oob{})
	}
	hh = *(*int64)(unsafe.Add(a, uint64(bp)))
	if hh == 0 {
		goto u
	}
	if hh&15 != 1 {
		goto eb
	}
	e2 = db
	v = hh<<2&72057594037923840 | int64(uint64(db)>>18)&4088
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn164(m)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if guarded && uint64(ao+8) >= m.MaxMem || !guarded && uint64(ao+8)|(m.MemSize.Load()-uint64(ao+8+4)) >= 1<<48 {
		panic(oob{})
	}
	th = *(*int32)(unsafe.Add(a, uint64(ao+8)))
	if th != 0 {
		goto v
	}
	if guarded && uint64(ao) >= m.MaxMem || !guarded && uint64(ao)|(m.MemSize.Load()-uint64(ao+8)) >= 1<<48 {
		panic(oob{})
	}
	pj = *(*int64)(unsafe.Add(a, uint64(ao)))
	if pj&16 == 0 {
		goto v
	}
	ti = m.G2
	if ti == 0 {
		goto v
	}
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1106(m, 1)
	a = m.M
	b = m.StepsLeft
	pk = *(*int64)(unsafe.Add(a, uint64(ao)))
	if pk&16 != 0 {
		goto ed
	}
ee:
	if guarded && uint64(am) >= m.MaxMem || !guarded && uint64(am)|(m.MemSize.Load()-uint64(am+8)) >= 1<<48 {
		panic(oob{})
	}
	pl = *(*int64)(unsafe.Add(a, uint64(am)))
	if pl&4 != 0 {
		goto ef
	}
eg:
	pm = *(*int64)(unsafe.Add(a, uint64(am)))
	if pm&2 == 0 {
		goto eh
	}
ei:
	nx = -512
	goto X
d9:
	bT = db&-1073741824 + 1073741824
	goto ea
u:
	if bT != bS {
		db = bT
		bp = bp + 8
		goto d8
	}
	goto d7
eb:
	pg = m.G0
	j4 = 32
	u = pg - j4
	m.G0 = u
	ph = *(*int64)(unsafe.Add(a, uint64(bp)))
	if guarded && uint64(u+16) >= m.MaxMem || !guarded && uint64(u+16)|(m.MemSize.Load()-uint64(u+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(u+16))) = ph
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(u)+8)) = 44
	*(*int64)(unsafe.Add(a, uint64(u))) = 254386
	m.StepsLeft = b - 1
	Fn1568(m, 254407, u)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(u)+24)) = 0
	pi = *(*int64)(unsafe.Add(a, uint64(u)+24))
	*(*int64)(unsafe.Add(a, uint64(bp))) = pi
	m.G0 = u + j4
	goto u
v:
	m.StepsLeft = b - 1
	Fn1797(m)
	a = m.M
	b = m.StepsLeft
	goto ee
eh:
	if uint64(e2|2097151) < uint64(bT-1) {
		goto ej
	}
	e3 = bT
ek:
	hi = 0
	bq = e2
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hi != 0 {
		goto em
	}
	pn = m.G0
	I = pn - 32
	m.G0 = I
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+8)) >= 1<<48 {
		panic(oob{})
	}
	e4 = *(*int64)(unsafe.Add(a, uint64(v)))
	if guarded && uint64(I) >= m.MaxMem || !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(I)+24)) = e4
	if e4&33 != 0 {
		goto en
	}
eo:
	hj = 0
ep:
	m.G0 = I + 32
	if hj == 0 {
		goto af
	}
	br = hj
eq:
	if guarded && uint64(br) >= m.MaxMem || !guarded && uint64(br)|(m.MemSize.Load()-uint64(br+8)) >= 1<<48 {
		panic(oob{})
	}
	e5 = *(*int64)(unsafe.Add(a, uint64(br)))
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+96)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g)+88)) = e5
	j5 = 0
	if e5&33 == j5 {
		goto er
	}
	k = j5
es:
	if 8070450532247928830 < uint64(k-1) {
		ca = br
		goto c
	}
	dc = int64(uint64(k) >> 58)
	if mQ != base.I32_wrap_i64(dc) {
		ca = br
		goto c
	}
	if guarded && uint64(int64(uint64(k)>>55)&504+12024160) >= m.MaxMem || !guarded && uint64(int64(uint64(k)>>55)&504+12024160)|(m.MemSize.Load()-uint64(int64(uint64(k)>>55)&504+12024160+8)) >= 1<<48 {
		panic(oob{})
	}
	e6 = *(*int64)(unsafe.Add(a, uint64(int64(uint64(k)>>55)&504+12024160)))
	if guarded && uint64(e6+80) >= m.MaxMem || !guarded && uint64(e6+80)|(m.MemSize.Load()-uint64(e6+80+8)) >= 1<<48 {
		panic(oob{})
	}
	pq = *(*int64)(unsafe.Add(a, uint64(e6+80)))
	j6 = 8
	bU = pq + int64(uint64(k)>>(uint(j6)%64))&1125899906842623*48 + j6
	if guarded && uint64(bU) >= m.MaxMem || !guarded && uint64(bU)|(m.MemSize.Load()-uint64(bU+8)) >= 1<<48 {
		panic(oob{})
	}
	j7 = *(*int64)(unsafe.Add(a, uint64(bU)))
	if j7 == 0 {
		goto ag
	}
	dd = j7
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j8 = 3
	aV = k & 255 << (uint(j8) % 64)
	if guarded && uint64(dd+aV) >= m.MaxMem || !guarded && uint64(dd+aV)|(m.MemSize.Load()-uint64(dd+aV+8)) >= 1<<48 {
		panic(oob{})
	}
	j9 = *(*int64)(unsafe.Add(a, uint64(dd+aV)))
	if j9&j8 != 2 {
		goto ag
	}
	pr = *(*int64)(unsafe.Add(a, _consts[48]))
	de = pr + j9<<4&9223372036854775744
	if guarded && uint64(de+8) >= m.MaxMem || !guarded && uint64(de+8)|(m.MemSize.Load()-uint64(de+8+8)) >= 1<<48 {
		panic(oob{})
	}
	ka = *(*int64)(unsafe.Add(a, uint64(de+8)))
	kb = 1
	if ka&kb == 0 {
		goto eu
	}
	df = ka - kb
ev:
	bV = df + 52
	if guarded && uint64(bV) >= m.MaxMem || !guarded && uint64(bV)|(m.MemSize.Load()-uint64(bV+4)) >= 1<<48 {
		panic(oob{})
	}
	tk = *(*int32)(unsafe.Add(a, uint64(bV)))
	ec = tk
ew:
	B++
	if B&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ec == 0 {
		goto ah
	}
	mR = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint64(bV))), base.Ui32(ec), base.Ui32(ec+1)))
	if ec != mR {
		ec = mR
		goto ew
	}
	dg = *(*int64)(unsafe.Add(a, uint64(bU)))
	if dg == 0 {
		goto ai
	}
	if guarded && uint64(aV+dg) >= m.MaxMem || !guarded && uint64(aV+dg)|(m.MemSize.Load()-uint64(aV+dg+8)) >= 1<<48 {
		panic(oob{})
	}
	kc = *(*int64)(unsafe.Add(a, uint64(aV+dg)))
	if kc&3 != 2 {
		goto ai
	}
	ps = *(*int64)(unsafe.Add(a, _consts[48]))
	dh = ps + kc<<4&9223372036854775744
	if guarded && uint64(dh+8) >= m.MaxMem || !guarded && uint64(dh+8)|(m.MemSize.Load()-uint64(dh+8+8)) >= 1<<48 {
		panic(oob{})
	}
	kd = *(*int64)(unsafe.Add(a, uint64(dh+8)))
	ke = 1
	if kd&ke == 0 {
		goto ex
	}
	kf = kd - ke
ey:
	if kf == df {
		hk = df
		goto ez
	}
ai:
	mS = 1
	tl = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(bV))), base.Ui32(mS)))
	if tl != mS {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn2824(m, df)
	a = m.M
	b = m.StepsLeft
ah:
	kg = *(*int64)(unsafe.Add(a, uint64(bU)))
	if kg != 0 {
		dd = kg
		goto et
	}
ag:
	hk = 0
ez:
	if hk != 0 {
		c = hk
		goto aj
	}
	P = 0
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+200)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g)+192)) = P
	*(*int64)(unsafe.Add(a, uint64(g)+184)) = P
	*(*int64)(unsafe.Add(a, uint64(g)+176)) = P
	*(*int64)(unsafe.Add(a, uint64(g)+168)) = P
	*(*int64)(unsafe.Add(a, uint64(g)+160)) = P
	*(*int64)(unsafe.Add(a, uint64(g)+152)) = P
	*(*int64)(unsafe.Add(a, uint64(g)+144)) = P
	*(*int64)(unsafe.Add(a, uint64(g)+136)) = v
	*(*int64)(unsafe.Add(a, uint64(g)+128)) = P
	*(*int64)(unsafe.Add(a, uint64(g)+120)) = bq
	*(*int64)(unsafe.Add(a, uint64(g)+112)) = bq
	*(*int64)(unsafe.Add(a, uint64(g)+104)) = P
	*(*int64)(unsafe.Add(a, uint64(g)+96)) = P
	*(*int64)(unsafe.Add(a, uint64(g)+88)) = ab
	m.StepsLeft = b - 1
	kh = Fn3630(m, k, g+88)
	a = m.M
	b = m.StepsLeft
	if kh != P {
		c = kh
		goto aj
	}
	e7 = 0
	if guarded && uint64(dc<<3+12024160) >= m.MaxMem || !guarded && uint64(dc<<3+12024160)|(m.MemSize.Load()-uint64(dc<<3+12024160+8)) >= 1<<48 {
		panic(oob{})
	}
	e8 = *(*int64)(unsafe.Add(a, uint64(dc<<3+12024160)))
	if guarded && uint64(e8+80) >= m.MaxMem || !guarded && uint64(e8+80)|(m.MemSize.Load()-uint64(e8+80+8)) >= 1<<48 {
		panic(oob{})
	}
	e9 = *(*int64)(unsafe.Add(a, uint64(e8+80)))
	aW = 8
	if guarded && uint64(e9+int64(uint64(k)>>(uint(aW)%64))&17592186044415*48+aW) >= m.MaxMem || !guarded && uint64(e9+int64(uint64(k)>>(uint(aW)%64))&17592186044415*48+aW)|(m.MemSize.Load()-uint64(e9+int64(uint64(k)>>(uint(aW)%64))&17592186044415*48+aW+8)) >= 1<<48 {
		panic(oob{})
	}
	di = *(*int64)(unsafe.Add(a, uint64(e9+int64(uint64(k)>>(uint(aW)%64))&17592186044415*48+aW)))
	if di != e7 {
		goto eA
	}
	fa = e7
eB:
	if uint64(fa) < 1152921504606846976 {
		ca = e7
		goto c
	}
	if base.B2i32(fa&1 == 0)&base.B2i32(fa&3 != 2) != 0 {
		ca = e7
		goto c
	}
	nx = -12
	goto X
ef:
	if !guarded && uint64(am+44)|(m.MemSize.Load()-uint64(am+44+4)) >= 1<<48 {
		panic(oob{})
	}
	tj = *(*int32)(unsafe.Add(a, uint64(am+44)))
	if tj&8388608 == 0 {
		goto ei
	}
	goto eg
ej:
	e3 = e2&-2097152 + 2097152
	goto ek
af:
	if e3 != bT {
		e2 = e3
		v = v + 8
		goto ec
	}
	goto u
em:
	br = hi + 8
	goto eq
eC:
	hj = e4<<2&72057594037923840 | int64(uint64(bq)>>9)&4088
	goto ep
en:
	if e4&14 == 0 {
		goto eC
	}
	po = *(*int64)(unsafe.Add(a, uint64(v)))
	*(*int64)(unsafe.Add(a, uint64(I+16))) = po
	*(*int32)(unsafe.Add(a, uint64(I)+8)) = 56
	*(*int64)(unsafe.Add(a, uint64(I))) = 254386
	m.StepsLeft = b - 1
	Fn1568(m, 254433, I)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(I)+24)) = 0
	pp = *(*int64)(unsafe.Add(a, uint64(I)+24))
	*(*int64)(unsafe.Add(a, uint64(v))) = pp
	goto eo
c:
	kM = bq + 4096
	if kM != e3 {
		hi = ca
		bq = kM
		goto el
	}
	goto af
er:
	k = e5<<51&8935141660703064064 | int64(uint64(e5)>>12)
	goto es
aj:
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	pu = *(*int64)(unsafe.Add(a, uint64(c)))
	if base.I32_wrap_i64(pu)&1 == 0 {
		goto eD
	}
eE:
	mT = 0
	m.StepsLeft = b - 1
	tm = Fn2707(m, c, mT, 2, mT)
	a = m.M
	b = m.StepsLeft
eF:
	px = *(*int64)(unsafe.Add(a, uint64(c)))
	if px&2 != 0 {
		goto ak
	}
eG:
	dj = c + 40
	if !guarded && uint64(dj)|(m.MemSize.Load()-uint64(dj+8)) >= 1<<48 {
		panic(oob{})
	}
	pA = *(*int64)(unsafe.Add(a, uint64(dj)))
	pB = *(*int64)(unsafe.Add(a, uint64(c)))
	if pB&64 != 0 {
		goto eH
	}
	kj = 1
eI:
	pD = *(*int64)(unsafe.Add(a, uint64(c)))
	if pD&131072 == 0 {
		goto g
	}
	pE = *(*int64)(unsafe.Add(a, uint64(c)))
	if pE&1024 == 0 {
		goto g
	}
	if pA != k&(0-kj) {
		goto g
	}
	kk = k & 4503599627370495
	kl = 0
	pF = *(*int64)(unsafe.Add(a, uint64(c)))
	if pF&64 != kl {
		goto eJ
	}
	km = kl
eK:
	kn = 0
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+208)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g)+200)) = kn
	pH = m.G0
	z = pH - 32
	m.G0 = z
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+8)) >= 1<<48 {
		panic(oob{})
	}
	hl = *(*int64)(unsafe.Add(a, uint64(v)))
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(z)+24)) = hl
	if hl&33 == kn {
		goto al
	}
	bW = hl
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bW&14 != 0 {
		goto eM
	}
	ko = bW<<2&72057594037923840 | int64(uint64(bq)>>12)&511<<3
	if ko == 0 {
		goto eN
	}
	pJ = *(*int64)(unsafe.Add(a, _consts[48]))
	bs = pJ + int64(uint64(bW)>>4)&1125899906842560 + 40
	m.StepsLeft = b - 1
	Fn1532(m, bs)
	a = m.M
	b = m.StepsLeft
	kp = *(*int64)(unsafe.Add(a, uint64(v)))
	*(*int64)(unsafe.Add(a, uint64(z)+24)) = kp
	if bW == kp {
		goto eO
	}
	pK = 0
	if guarded && uint64(bs) >= m.MaxMem || !guarded && uint64(bs)|(m.MemSize.Load()-uint64(bs+2)) >= 1<<48 {
		panic(oob{})
	}
	tn = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(bs)), 65535, base.Ui32(int32(1))))
	to = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if to != 0 {
		goto eP
	}
eQ:
	hm = *(*int64)(unsafe.Add(a, uint64(v)))
	*(*int64)(unsafe.Add(a, uint64(z)+24)) = hm
	if hm&33 != 0 {
		bW = hm
		goto eL
	}
al:
	ap = 0
am:
	m.G0 = z + 32
	if ap == 0 {
		goto g
	}
	if guarded && uint64(ap) >= m.MaxMem || !guarded && uint64(ap)|(m.MemSize.Load()-uint64(ap+8)) >= 1<<48 {
		panic(oob{})
	}
	kq = *(*int64)(unsafe.Add(a, uint64(ap)))
	*(*int64)(unsafe.Add(a, uint64(g)+88)) = kq
	if kq&-65 == int64(uint64(k)>>51)&3968|k<<12 {
		goto eR
	}
eS:
	dv = *(*int64)(unsafe.Add(a, uint64(g)+200))
	ql = 0
	if guarded && uint64(dv) >= m.MaxMem || !guarded && uint64(dv)|(m.MemSize.Load()-uint64(dv+2)) >= 1<<48 {
		panic(oob{})
	}
	tS = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(dv)), 65535, base.Ui32(int32(1))))
	tT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if tT != 0 {
		goto eT
	}
g:
	qm = *(*int64)(unsafe.Add(a, uint64(c)))
	if qm&131072 == 0 {
		goto m
	}
	qn = *(*int64)(unsafe.Add(a, uint64(c)))
	if qn&1024 == 0 {
		goto m
	}
	qo = *(*int64)(unsafe.Add(a, uint64(c)))
	if qo&2 != 0 {
		goto m
	}
	ac = *(*int64)(unsafe.Add(a, uint64(dj)))
	if guarded && uint64(int64(uint64(ac)>>55)&504+12024160) >= m.MaxMem || !guarded && uint64(int64(uint64(ac)>>55)&504+12024160)|(m.MemSize.Load()-uint64(int64(uint64(ac)>>55)&504+12024160+8)) >= 1<<48 {
		panic(oob{})
	}
	fx = *(*int64)(unsafe.Add(a, uint64(int64(uint64(ac)>>55)&504+12024160)))
	if guarded && uint64(fx+80) >= m.MaxMem || !guarded && uint64(fx+80)|(m.MemSize.Load()-uint64(fx+80+8)) >= 1<<48 {
		panic(oob{})
	}
	fy = *(*int64)(unsafe.Add(a, uint64(fx+80)))
	kE = ac & 255
	qp = *(*int64)(unsafe.Add(a, uint64(c)))
	if qp&64 != 0 {
		goto eU
	}
	ng = 1
eV:
	if guarded {
		if uint64(fy)+uint64(int64(uint64(ac)>>8)&1125899906842623)*48+8 >= m.MaxMem {
			panic(oob{})
		}
	}
	b8 = kE << 3
	hv = kE + 1
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(fy+int64(uint64(ac)>>8)&1125899906842623*48+8)|(m.MemSize.Load()-uint64(fy+int64(uint64(ac)>>8)&1125899906842623*48+8+8)) >= 1<<48 {
		panic(oob{})
	}
	fz = *(*int64)(unsafe.Add(a, uint64(fy+int64(uint64(ac)>>8)&1125899906842623*48+8)))
	if guarded && uint64(fz+b8) >= m.MaxMem || !guarded && uint64(fz+b8)|(m.MemSize.Load()-uint64(fz+b8+8)) >= 1<<48 {
		panic(oob{})
	}
	kF = *(*int64)(unsafe.Add(a, uint64(fz+b8)))
	tV = base.B2i32(1152921504606846975 < uint64(kF))
	if tV == 0 {
		goto eX
	}
eY:
	if 1152921504606846975 < uint64(kF) {
		goto m
	}
	kG = 0
	b9 = *(*int64)(unsafe.Add(a, uint64(c+40)))
	if guarded && uint64(int64(uint64(b9)>>55)&504+12024160) >= m.MaxMem || !guarded && uint64(int64(uint64(b9)>>55)&504+12024160)|(m.MemSize.Load()-uint64(int64(uint64(b9)>>55)&504+12024160+8)) >= 1<<48 {
		panic(oob{})
	}
	fA = *(*int64)(unsafe.Add(a, uint64(int64(uint64(b9)>>55)&504+12024160)))
	if guarded && uint64(fA+80) >= m.MaxMem || !guarded && uint64(fA+80)|(m.MemSize.Load()-uint64(fA+80+8)) >= 1<<48 {
		panic(oob{})
	}
	qq = *(*int64)(unsafe.Add(a, uint64(fA+80)))
	bt = qq + int64(uint64(b9)>>8)&1125899906842623*48
	m.StepsLeft = b - 1
	Fn1532(m, bt)
	a = m.M
	b = m.StepsLeft
	qr = *(*int64)(unsafe.Add(a, uint64(c)))
	if qr&64 != kG {
		goto eZ
	}
	kH = 1
e0:
	kI = kG - kH
	m.StepsLeft = b - 1
	Fn3014(m, 2319296, 19, kI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3725(m, c, 41, base.I32_wrap_i64(kI))
	a = m.M
	b = m.StepsLeft
	qt = 0
	m.StepsLeft = b - 1
	Fn3621(m, bt, c, b9, qt)
	a = m.M
	b = m.StepsLeft
	nh = 1
	if guarded && uint64(bt) >= m.MaxMem || !guarded && uint64(bt)|(m.MemSize.Load()-uint64(bt+2)) >= 1<<48 {
		panic(oob{})
	}
	tW = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(bt)), 65535, base.Ui32(nh)))
	tX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if tX != 0 {
		goto e1
	}
e2:
	qu = *(*int64)(unsafe.Add(a, uint64(c)))
	if qu&64 != 0 {
		goto e3
	}
	ni = nh
e4:
	if !guarded && uint64(c+52)|(m.MemSize.Load()-uint64(c+52+4)) >= 1<<48 {
		panic(oob{})
	}
	tZ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(c+52))), base.Ui32(ni)))
	qv = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(c))), base.Ui64(int64(16))))
m:
	qw = 0
	qx = m.G0
	aq = qx - 16
	m.G0 = aq
	qy = int64(base.AtomicRmwXorU64((*uint64)(unsafe.Add(a, uint64(c))), base.Ui64(int64(1))))
	if qy&128 != qw {
		goto e5
	}
e6:
	m.G0 = aq + 16
	kK = 0
	nj = 1
	if !guarded && uint64(c+52)|(m.MemSize.Load()-uint64(c+52+4)) >= 1<<48 {
		panic(oob{})
	}
	t1 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(c+52))), base.Ui32(nj)))
	if t1 != nj {
		ca = kK
		goto c
	}
	hx = 0
	qC = m.G0
	Q = qC - 16
	m.G0 = Q
	if guarded && uint64(Q) >= m.MaxMem || !guarded && uint64(Q)|(m.MemSize.Load()-uint64(Q+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(Q)+8)) = hx
	*(*int64)(unsafe.Add(a, uint64(Q))) = hx
	m.StepsLeft = b - 1
	Fn2825(m, c, Q+8, Q)
	a = m.M
	b = m.StepsLeft
	kL = *(*int64)(unsafe.Add(a, uint64(Q)+8))
	if kL != hx {
		goto e7
	}
e8:
	t2 = *(*int32)(unsafe.Add(a, _consts[49]))
	if 0 < t2 {
		goto e9
	}
fa:
	qE = *(*int64)(unsafe.Add(a, uint64(c)))
	if qE&64 != 0 {
		goto fb
	}
	nk = 0
fc:
	m.StepsLeft = b - 1
	Fn3404(m, c, nk)
	a = m.M
	b = m.StepsLeft
	m.G0 = Q + 16
	ca = kK
	goto c
eu:
	df = de
	goto ev
ex:
	kf = dh
	goto ey
eA:
	if guarded && uint64(di+k&255<<3) >= m.MaxMem || !guarded && uint64(di+k&255<<3)|(m.MemSize.Load()-uint64(di+k&255<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	pt = *(*int64)(unsafe.Add(a, uint64(di+k&255<<3)))
	fa = pt
	goto eB
eD:
	ki = 1
	pv = 0
	pw = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(c))), base.Ui64(ki)))
	if pw&ki == pv {
		goto eF
	}
	goto eE
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	py = Fn2988(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2706(m, c, 1)
	a = m.M
	b = m.StepsLeft
	pz = *(*int64)(unsafe.Add(a, uint64(c)))
	if pz&2 != 0 {
		goto ak
	}
	goto eG
eH:
	if !guarded && uint64(c+120)|(m.MemSize.Load()-uint64(c+120+4)) >= 1<<48 {
		panic(oob{})
	}
	pC = int64(*(*uint32)(unsafe.Add(a, uint64(c+120))))
	kj = pC
	goto eI
eJ:
	if !guarded && uint64(c+120)|(m.MemSize.Load()-uint64(c+120+4)) >= 1<<48 {
		panic(oob{})
	}
	pG = int64(*(*uint32)(unsafe.Add(a, uint64(c+120))))
	km = (pG - 1) & kk
	goto eK
eM:
	*(*int64)(unsafe.Add(a, uint64(z+16))) = bW
	*(*int32)(unsafe.Add(a, uint64(z)+8)) = 56
	*(*int64)(unsafe.Add(a, uint64(z))) = 254386
	m.StepsLeft = b - 1
	Fn1568(m, 254433, z)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(z)+24)) = 0
	pI = *(*int64)(unsafe.Add(a, uint64(z)+24))
	*(*int64)(unsafe.Add(a, uint64(v))) = pI
	goto al
eN:
	ap = 0
	goto am
eO:
	*(*int64)(unsafe.Add(a, uint64(g+200))) = bs
	ap = ko
	goto am
eP:
	m.StepsLeft = b - 1
	Fn227(m, bs)
	a = m.M
	b = m.StepsLeft
	goto eQ
eR:
	kr = *(*int64)(unsafe.Add(a, uint64(ap)))
	*(*int64)(unsafe.Add(a, uint64(g)+88)) = kr
	if c == -133 {
		goto fd
	}
	pL = *(*int64)(unsafe.Add(a, uint64(c)))
	if pL&8 != 0 {
		goto fe
	}
	hn = 8935141660703064066
ff:
	if guarded && uint64(an) >= m.MaxMem || !guarded && uint64(an)|(m.MemSize.Load()-uint64(an+8)) >= 1<<48 {
		panic(oob{})
	}
	ho = *(*int64)(unsafe.Add(a, uint64(an)))
	bX = ho + 944
	ks = -1
	tp = *(*int32)(unsafe.Add(a, _consts[52]))
	mU = 0
	mV = m.G2
	m.G2 = mU
	pM = m.G1
	bY = pM + 12
	if guarded && uint64(bY) >= m.MaxMem || !guarded && uint64(bY)|(m.MemSize.Load()-uint64(bY+4)) >= 1<<48 {
		panic(oob{})
	}
	fb = int64(*(*uint32)(unsafe.Add(a, uint64(bY))))
	if guarded && uint64(fb<<3+12018992) >= m.MaxMem || !guarded && uint64(fb<<3+12018992)|(m.MemSize.Load()-uint64(fb<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	fc = *(*int64)(unsafe.Add(a, uint64(fb<<3+12018992)))
	bZ = ho + 960
	if guarded && uint64(bZ) >= m.MaxMem || !guarded && uint64(bZ)|(m.MemSize.Load()-uint64(bZ+8)) >= 1<<48 {
		panic(oob{})
	}
	fd = *(*int64)(unsafe.Add(a, uint64(bZ)))
	if guarded && uint64(fc+fd) >= m.MaxMem || !guarded && uint64(fc+fd)|(m.MemSize.Load()-uint64(fc+fd+4)) >= 1<<48 {
		panic(oob{})
	}
	mW = *(*int32)(unsafe.Add(a, uint64(fc+fd)))
	hp = ks + base.I64_extend_i32_s(mW)
	kt = hp >> 63
	if base.I64_extend_i32_s(tp) <= hp^kt-kt {
		goto fg
	}
	mX = m.G2
	m.G2 = mU
	ff = int64(*(*uint32)(unsafe.Add(a, uint64(bY))))
	if guarded && uint64(ff<<3+12018992) >= m.MaxMem || !guarded && uint64(ff<<3+12018992)|(m.MemSize.Load()-uint64(ff<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	pR = *(*int64)(unsafe.Add(a, uint64(ff<<3+12018992)))
	pS = *(*int64)(unsafe.Add(a, uint64(bZ)))
	dm = pR + pS
	if guarded && uint64(dm) >= m.MaxMem || !guarded && uint64(dm)|(m.MemSize.Load()-uint64(dm+4)) >= 1<<48 {
		panic(oob{})
	}
	tt = *(*int32)(unsafe.Add(a, uint64(dm)))
	*(*int32)(unsafe.Add(a, uint64(dm))) = tt + base.I32_wrap_i64(ks)
	if mX != 1 {
		goto an
	}
	fg = m.G3
	if guarded && uint64(fg) >= m.MaxMem || !guarded && uint64(fg)|(m.MemSize.Load()-uint64(fg+4)) >= 1<<48 {
		panic(oob{})
	}
	tu = *(*int32)(unsafe.Add(a, uint64(fg)))
	if tu == 0 {
		goto an
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
ao:
	if mV != 1 {
		goto ap
	}
	fh = m.G3
	if guarded && uint64(fh) >= m.MaxMem || !guarded && uint64(fh)|(m.MemSize.Load()-uint64(fh+4)) >= 1<<48 {
		panic(oob{})
	}
	tv = *(*int32)(unsafe.Add(a, uint64(fh)))
	if tv == 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
fh:
	kB = hn<<12 | int64(uint64(hn)>>51)
fi:
	*(*int64)(unsafe.Add(a, uint64(g)+88)) = kB
	qg = *(*int64)(unsafe.Add(a, uint64(g)+88))
	*(*int64)(unsafe.Add(a, uint64(ap))) = qg
	kC = 0
	qh = *(*int64)(unsafe.Add(a, uint64(c)))
	if qh&64 != kC {
		goto fj
	}
	dt = kC
fk:
	du = *(*int64)(unsafe.Add(a, uint64(dj)))
	if guarded && uint64(int64(uint64(du)>>55)&504+12024160) >= m.MaxMem || !guarded && uint64(int64(uint64(du)>>55)&504+12024160)|(m.MemSize.Load()-uint64(int64(uint64(du)>>55)&504+12024160+8)) >= 1<<48 {
		panic(oob{})
	}
	qj = *(*int64)(unsafe.Add(a, uint64(int64(uint64(du)>>55)&504+12024160)))
	fw = 0
	tQ = base.B2i32(c+dt<<6 == fw)
	if c+dt<<6 == fw {
		goto fl
	}
	kD = dt
fm:
	qk = *(*int64)(unsafe.Add(a, uint64(c)))
	if qk&64 != 0 {
		goto fn
	}
	ne = 1
fo:
	if c+dt<<6 == fw {
		goto fp
	}
	nf = 1
fq:
	m.StepsLeft = b - 1
	Fn3645(m, qj, (kD+du)&288230376151711743, nf, 0)
	a = m.M
	b = m.StepsLeft
	goto eS
fe:
	hq = c + km<<6
	if guarded && uint64(an) >= m.MaxMem || !guarded && uint64(an)|(m.MemSize.Load()-uint64(an+8)) >= 1<<48 {
		panic(oob{})
	}
	hr = *(*int64)(unsafe.Add(a, uint64(an)))
	b0 = hr + 944
	ku = -1
	tw = *(*int32)(unsafe.Add(a, _consts[52]))
	mY = 0
	mZ = m.G2
	m.G2 = mY
	pT = m.G1
	b1 = pT + 12
	if guarded && uint64(b1) >= m.MaxMem || !guarded && uint64(b1)|(m.MemSize.Load()-uint64(b1+4)) >= 1<<48 {
		panic(oob{})
	}
	fi = int64(*(*uint32)(unsafe.Add(a, uint64(b1))))
	if guarded && uint64(fi<<3+12018992) >= m.MaxMem || !guarded && uint64(fi<<3+12018992)|(m.MemSize.Load()-uint64(fi<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	fj = *(*int64)(unsafe.Add(a, uint64(fi<<3+12018992)))
	b2 = hr + 960
	if guarded && uint64(b2) >= m.MaxMem || !guarded && uint64(b2)|(m.MemSize.Load()-uint64(b2+8)) >= 1<<48 {
		panic(oob{})
	}
	fk = *(*int64)(unsafe.Add(a, uint64(b2)))
	if guarded && uint64(fj+fk) >= m.MaxMem || !guarded && uint64(fj+fk)|(m.MemSize.Load()-uint64(fj+fk+4)) >= 1<<48 {
		panic(oob{})
	}
	m0 = *(*int32)(unsafe.Add(a, uint64(fj+fk)))
	hs = ku + base.I64_extend_i32_s(m0)
	kv = hs >> 63
	if base.I64_extend_i32_s(tw) <= hs^kv-kv {
		goto fr
	}
	m1 = m.G2
	m.G2 = mY
	fm = int64(*(*uint32)(unsafe.Add(a, uint64(b1))))
	if guarded && uint64(fm<<3+12018992) >= m.MaxMem || !guarded && uint64(fm<<3+12018992)|(m.MemSize.Load()-uint64(fm<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	pY = *(*int64)(unsafe.Add(a, uint64(fm<<3+12018992)))
	pZ = *(*int64)(unsafe.Add(a, uint64(b2)))
	dp = pY + pZ
	if guarded && uint64(dp) >= m.MaxMem || !guarded && uint64(dp)|(m.MemSize.Load()-uint64(dp+4)) >= 1<<48 {
		panic(oob{})
	}
	tA = *(*int32)(unsafe.Add(a, uint64(dp)))
	*(*int32)(unsafe.Add(a, uint64(dp))) = tA + base.I32_wrap_i64(ku)
	if m1 != 1 {
		goto aq
	}
	fn = m.G3
	if guarded && uint64(fn) >= m.MaxMem || !guarded && uint64(fn)|(m.MemSize.Load()-uint64(fn+4)) >= 1<<48 {
		panic(oob{})
	}
	tB = *(*int32)(unsafe.Add(a, uint64(fn)))
	if tB == 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
ar:
	if mZ != 1 {
		goto as
	}
	fo = m.G3
	if guarded && uint64(fo) >= m.MaxMem || !guarded && uint64(fo)|(m.MemSize.Load()-uint64(fo+4)) >= 1<<48 {
		panic(oob{})
	}
	tC = *(*int32)(unsafe.Add(a, uint64(fo)))
	if tC == 0 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
fs:
	ht = *(*int64)(unsafe.Add(a, uint64(an)))
	b3 = ht + 920
	kw = 1
	tD = *(*int32)(unsafe.Add(a, _consts[52]))
	m2 = 0
	m3 = m.G2
	m.G2 = m2
	p0 = m.G1
	b4 = p0 + 12
	if guarded && uint64(b4) >= m.MaxMem || !guarded && uint64(b4)|(m.MemSize.Load()-uint64(b4+4)) >= 1<<48 {
		panic(oob{})
	}
	fp = int64(*(*uint32)(unsafe.Add(a, uint64(b4))))
	if guarded && uint64(fp<<3+12018992) >= m.MaxMem || !guarded && uint64(fp<<3+12018992)|(m.MemSize.Load()-uint64(fp<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	fq = *(*int64)(unsafe.Add(a, uint64(fp<<3+12018992)))
	b5 = ht + 936
	if guarded && uint64(b5) >= m.MaxMem || !guarded && uint64(b5)|(m.MemSize.Load()-uint64(b5+8)) >= 1<<48 {
		panic(oob{})
	}
	fr = *(*int64)(unsafe.Add(a, uint64(b5)))
	if guarded && uint64(fq+fr) >= m.MaxMem || !guarded && uint64(fq+fr)|(m.MemSize.Load()-uint64(fq+fr+4)) >= 1<<48 {
		panic(oob{})
	}
	m4 = *(*int32)(unsafe.Add(a, uint64(fq+fr)))
	hu = kw + base.I64_extend_i32_s(m4)
	kx = hu >> 63
	if base.I64_extend_i32_s(tD) <= hu^kx-kx {
		goto ft
	}
	m5 = m.G2
	m.G2 = m2
	ft = int64(*(*uint32)(unsafe.Add(a, uint64(b4))))
	if guarded && uint64(ft<<3+12018992) >= m.MaxMem || !guarded && uint64(ft<<3+12018992)|(m.MemSize.Load()-uint64(ft<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	p5 = *(*int64)(unsafe.Add(a, uint64(ft<<3+12018992)))
	p6 = *(*int64)(unsafe.Add(a, uint64(b5)))
	ds = p5 + p6
	if guarded && uint64(ds) >= m.MaxMem || !guarded && uint64(ds)|(m.MemSize.Load()-uint64(ds+4)) >= 1<<48 {
		panic(oob{})
	}
	tH = *(*int32)(unsafe.Add(a, uint64(ds)))
	*(*int32)(unsafe.Add(a, uint64(ds))) = tH + base.I32_wrap_i64(kw)
	if m5 != 1 {
		goto at
	}
	fu = m.G3
	if guarded && uint64(fu) >= m.MaxMem || !guarded && uint64(fu)|(m.MemSize.Load()-uint64(fu+4)) >= 1<<48 {
		panic(oob{})
	}
	tI = *(*int32)(unsafe.Add(a, uint64(fu)))
	if tI == 0 {
		goto at
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
au:
	if m3 != 1 {
		goto av
	}
	fv = m.G3
	if guarded && uint64(fv) >= m.MaxMem || !guarded && uint64(fv)|(m.MemSize.Load()-uint64(fv+4)) >= 1<<48 {
		panic(oob{})
	}
	tJ = *(*int32)(unsafe.Add(a, uint64(fv)))
	if tJ == 0 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
fu:
	iL = 1
	if !guarded && uint64(c+52)|(m.MemSize.Load()-uint64(c+52+4)) >= 1<<48 {
		panic(oob{})
	}
	tK = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(c+52))), base.Ui32(iL)))
	m6 = int32(uint32(base.I32_wrap_i64(kr))>>6) & iL
	tL = int32(*(*uint8)(unsafe.Add(a, uint64(c+24))))
	if tL&iL == 0 {
		goto fv
	}
	f5 = 1
	p7 = *(*int64)(unsafe.Add(a, uint64(c)))
	if p7&64 != 0 {
		goto fw
	}
	tP = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(c+48))), base.Ui32(int32(1))))
	iM = base.B2i32(tP == -1)
fx:
	if iM != 0 {
		goto fy
	}
fz:
	if m6&1 == 0 {
		goto fA
	}
	b7 = hq + 0
	ky = base.I64_extend_i32_u(f5) & 7
fB:
	B++
	if B&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p9 = 0
	if guarded && uint64(b7) >= m.MaxMem || !guarded && uint64(b7)|(m.MemSize.Load()-uint64(b7+8)) >= 1<<48 {
		panic(oob{})
	}
	qa = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(b7))), base.Ui64(int64(2048))))
	kz = ky - 1
	if kz != p9 {
		b7 = b7 - -64
		ky = kz
		goto fB
	}
fA:
	qb = *(*int64)(unsafe.Add(a, uint64(c)))
	if qb&64 != 0 {
		goto fC
	}
	kA = 1
fD:
	if kA != base.I64_extend_i32_s(f5) {
		goto w
	}
	if guarded && uint64(ab+32) >= m.MaxMem || !guarded && uint64(ab+32)|(m.MemSize.Load()-uint64(ab+32+8)) >= 1<<48 {
		panic(oob{})
	}
	qd = *(*int64)(unsafe.Add(a, uint64(ab+32)))
	if qd&268723200 != 8192 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn3242(m, c)
	a = m.M
	b = m.StepsLeft
w:
	if guarded && uint64(ab+24) >= m.MaxMem || !guarded && uint64(ab+24)|(m.MemSize.Load()-uint64(ab+24+8)) >= 1<<48 {
		panic(oob{})
	}
	qe = *(*int64)(unsafe.Add(a, uint64(ab+24)))
	qf = *(*int64)(unsafe.Add(a, _consts[48]))
	kB = (qe | (hq-qf)<<4) & -65
	goto fi
fd:
	hn = 0
	goto ff
fg:
	m.StepsLeft = b - 1
	Fn1532(m, bX)
	a = m.M
	b = m.StepsLeft
	dk = ho + 952
	if guarded && uint64(dk) >= m.MaxMem || !guarded && uint64(dk)|(m.MemSize.Load()-uint64(dk+8)) >= 1<<48 {
		panic(oob{})
	}
	pN = *(*int64)(unsafe.Add(a, uint64(dk)))
	*(*int64)(unsafe.Add(a, uint64(dk))) = pN + hp
	fe = int64(*(*uint32)(unsafe.Add(a, uint64(bY))))
	if guarded && uint64(fe<<3+12018992) >= m.MaxMem || !guarded && uint64(fe<<3+12018992)|(m.MemSize.Load()-uint64(fe<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	pO = *(*int64)(unsafe.Add(a, uint64(fe<<3+12018992)))
	pP = *(*int64)(unsafe.Add(a, uint64(bZ)))
	dl = pO + pP
	if guarded && uint64(dl) >= m.MaxMem || !guarded && uint64(dl)|(m.MemSize.Load()-uint64(dl+4)) >= 1<<48 {
		panic(oob{})
	}
	tq = *(*int32)(unsafe.Add(a, uint64(dl)))
	*(*int32)(unsafe.Add(a, uint64(dl))) = tq - mW
	pQ = 0
	if guarded && uint64(bX) >= m.MaxMem || !guarded && uint64(bX)|(m.MemSize.Load()-uint64(bX+2)) >= 1<<48 {
		panic(oob{})
	}
	tr = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(bX)), 65535, base.Ui32(int32(1))))
	ts = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if ts != 0 {
		goto fE
	}
fF:
	goto ao
fE:
	m.StepsLeft = b - 1
	Fn227(m, bX)
	a = m.M
	b = m.StepsLeft
	goto fF
an:
	m.G2 = mX
	goto ao
ap:
	m.G2 = mV
	goto fh
fr:
	m.StepsLeft = b - 1
	Fn1532(m, b0)
	a = m.M
	b = m.StepsLeft
	dn = hr + 952
	if guarded && uint64(dn) >= m.MaxMem || !guarded && uint64(dn)|(m.MemSize.Load()-uint64(dn+8)) >= 1<<48 {
		panic(oob{})
	}
	pU = *(*int64)(unsafe.Add(a, uint64(dn)))
	*(*int64)(unsafe.Add(a, uint64(dn))) = pU + hs
	fl = int64(*(*uint32)(unsafe.Add(a, uint64(b1))))
	if guarded && uint64(fl<<3+12018992) >= m.MaxMem || !guarded && uint64(fl<<3+12018992)|(m.MemSize.Load()-uint64(fl<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	pV = *(*int64)(unsafe.Add(a, uint64(fl<<3+12018992)))
	pW = *(*int64)(unsafe.Add(a, uint64(b2)))
	do = pV + pW
	if guarded && uint64(do) >= m.MaxMem || !guarded && uint64(do)|(m.MemSize.Load()-uint64(do+4)) >= 1<<48 {
		panic(oob{})
	}
	tx = *(*int32)(unsafe.Add(a, uint64(do)))
	*(*int32)(unsafe.Add(a, uint64(do))) = tx - m0
	pX = 0
	if guarded && uint64(b0) >= m.MaxMem || !guarded && uint64(b0)|(m.MemSize.Load()-uint64(b0+2)) >= 1<<48 {
		panic(oob{})
	}
	ty = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(b0)), 65535, base.Ui32(int32(1))))
	tz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if tz != 0 {
		goto fG
	}
fH:
	goto ar
fG:
	m.StepsLeft = b - 1
	Fn227(m, b0)
	a = m.M
	b = m.StepsLeft
	goto fH
aq:
	m.G2 = m1
	goto ar
as:
	m.G2 = mZ
	goto fs
ft:
	m.StepsLeft = b - 1
	Fn1532(m, b3)
	a = m.M
	b = m.StepsLeft
	dq = ht + 928
	if guarded && uint64(dq) >= m.MaxMem || !guarded && uint64(dq)|(m.MemSize.Load()-uint64(dq+8)) >= 1<<48 {
		panic(oob{})
	}
	p1 = *(*int64)(unsafe.Add(a, uint64(dq)))
	*(*int64)(unsafe.Add(a, uint64(dq))) = p1 + hu
	fs = int64(*(*uint32)(unsafe.Add(a, uint64(b4))))
	if guarded && uint64(fs<<3+12018992) >= m.MaxMem || !guarded && uint64(fs<<3+12018992)|(m.MemSize.Load()-uint64(fs<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	p2 = *(*int64)(unsafe.Add(a, uint64(fs<<3+12018992)))
	p3 = *(*int64)(unsafe.Add(a, uint64(b5)))
	dr = p2 + p3
	if guarded && uint64(dr) >= m.MaxMem || !guarded && uint64(dr)|(m.MemSize.Load()-uint64(dr+4)) >= 1<<48 {
		panic(oob{})
	}
	tE = *(*int32)(unsafe.Add(a, uint64(dr)))
	*(*int32)(unsafe.Add(a, uint64(dr))) = tE - m4
	p4 = 0
	if guarded && uint64(b3) >= m.MaxMem || !guarded && uint64(b3)|(m.MemSize.Load()-uint64(b3+2)) >= 1<<48 {
		panic(oob{})
	}
	tF = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(b3)), 65535, base.Ui32(int32(1))))
	tG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if tG != 0 {
		goto fI
	}
fJ:
	goto au
fI:
	m.StepsLeft = b - 1
	Fn227(m, b3)
	a = m.M
	b = m.StepsLeft
	goto fJ
at:
	m.G2 = m5
	goto au
av:
	m.G2 = m3
	goto fu
fv:
	m.StepsLeft = b - 1
	Fn3333(m, c, ab, bq, m6)
	a = m.M
	b = m.StepsLeft
	goto w
fw:
	b6 = hq + 48
	m7 = 0
	m8 = f5
fK:
	B++
	if B&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m9 = 1
	if guarded && uint64(b6) >= m.MaxMem || !guarded && uint64(b6)|(m.MemSize.Load()-uint64(b6+4)) >= 1<<48 {
		panic(oob{})
	}
	tM = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(b6))), base.Ui32(m9)))
	ed = m7 + base.B2i32(tM == -1)
	na = m8 - m9
	if 0 < na {
		b6 = b6 - -64
		m7 = ed
		m8 = na
		goto fK
	}
	if ed != 0 {
		goto fL
	}
	nc = 0
fM:
	if !guarded && uint64(c+80)|(m.MemSize.Load()-uint64(c+80+4)) >= 1<<48 {
		panic(oob{})
	}
	tO = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(c+80))), base.Ui32(f5)))
	iM = nc
	goto fx
fL:
	if !guarded && uint64(c+84)|(m.MemSize.Load()-uint64(c+84+4)) >= 1<<48 {
		panic(oob{})
	}
	tN = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(c+84))), base.Ui32(ed)))
	if tN+ed < 8388608 {
		goto fN
	}
	nb = 0
fO:
	nc = nb
	goto fM
fN:
	nb = ed
	goto fO
fy:
	p8 = *(*int64)(unsafe.Add(a, uint64(c+24)))
	if p8&1 == 0 {
		goto fP
	}
	nd = 17
fQ:
	m.StepsLeft = b - 1
	Fn3725(m, c, nd, iM)
	a = m.M
	b = m.StepsLeft
	goto fz
fP:
	nd = 18
	goto fQ
fC:
	if !guarded && uint64(c+120)|(m.MemSize.Load()-uint64(c+120+4)) >= 1<<48 {
		panic(oob{})
	}
	qc = int64(*(*uint32)(unsafe.Add(a, uint64(c+120))))
	kA = qc
	goto fD
fj:
	if !guarded && uint64(c+120)|(m.MemSize.Load()-uint64(c+120+4)) >= 1<<48 {
		panic(oob{})
	}
	qi = int64(*(*uint32)(unsafe.Add(a, uint64(c+120))))
	dt = (qi - 1) & kk
	goto fk
fl:
	kD = fw
	goto fm
fn:
	if !guarded && uint64(c+120)|(m.MemSize.Load()-uint64(c+120+4)) >= 1<<48 {
		panic(oob{})
	}
	tR = *(*int32)(unsafe.Add(a, uint64(c+120)))
	ne = tR
	goto fo
fp:
	nf = ne
	goto fq
eT:
	m.StepsLeft = b - 1
	Fn227(m, dv)
	a = m.M
	b = m.StepsLeft
	goto g
eU:
	if !guarded && uint64(c+120)|(m.MemSize.Load()-uint64(c+120+4)) >= 1<<48 {
		panic(oob{})
	}
	tU = *(*int32)(unsafe.Add(a, uint64(c+120)))
	ng = tU
	goto eV
eX:
	if uint64(hv) < uint64(base.I64_extend_i32_u(ng+base.I32_wrap_i64(ac)&255)) {
		b8 = b8 + 8
		hv = hv + 1
		goto eW
	}
	goto eY
eZ:
	if !guarded && uint64(c+120)|(m.MemSize.Load()-uint64(c+120+4)) >= 1<<48 {
		panic(oob{})
	}
	qs = int64(*(*uint32)(unsafe.Add(a, uint64(c+120))))
	kH = qs
	goto e0
e1:
	m.StepsLeft = b - 1
	Fn227(m, bt)
	a = m.M
	b = m.StepsLeft
	goto e2
e3:
	if !guarded && uint64(c+120)|(m.MemSize.Load()-uint64(c+120+4)) >= 1<<48 {
		panic(oob{})
	}
	tY = *(*int32)(unsafe.Add(a, uint64(c+120)))
	ni = tY
	goto e4
e5:
	if guarded && uint64(aq) >= m.MaxMem || !guarded && uint64(aq)|(m.MemSize.Load()-uint64(aq+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aq)+8)) = 0
	*(*int64)(unsafe.Add(a, uint64(aq))) = c
	kJ = int64(uint64(c*7046029254386353131)>>56) * 24
	hw = kJ + 1165952
	m.StepsLeft = b - 1
	qz = Fn1533(m, hw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1406(m, hw, aq)
	a = m.M
	b = m.StepsLeft
	dw = kJ + 1165960
	if guarded && uint64(dw) >= m.MaxMem || !guarded && uint64(dw)|(m.MemSize.Load()-uint64(dw+8)) >= 1<<48 {
		panic(oob{})
	}
	qA = *(*int64)(unsafe.Add(a, uint64(dw)))
	if qA != dw {
		goto fR
	}
fS:
	qB = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(c))), base.Ui64(int64(-129))))
fT:
	m.StepsLeft = b - 1
	Fn1536(m, hw, qz)
	a = m.M
	b = m.StepsLeft
	goto e6
fR:
	t0 = *(*int32)(unsafe.Add(a, uint64(aq)+12))
	if t0 != 0 {
		goto fT
	}
	goto fS
e7:
	qD = *(*int64)(unsafe.Add(a, uint64(Q)))
	m.StepsLeft = b - 1
	Fn1536(m, kL+80, qD)
	a = m.M
	b = m.StepsLeft
	goto e8
e9:
	m.StepsLeft = b - 1
	Fn3780(m, c)
	a = m.M
	b = m.StepsLeft
	goto fa
fb:
	if guarded && uint64(c - -64) >= m.MaxMem || !guarded && uint64(c - -64)|(m.MemSize.Load()-uint64(c - -64 + 1)) >= 1<<48 {
		panic(oob{})
	}
	t3 = int32(*(*uint8)(unsafe.Add(a, uint64(c - -64))))
	nk = t3
	goto fc
s:
	m.StepsLeft = b - 1
	Fn1797(m)
	a = m.M
	b = m.StepsLeft
	goto dX
dY:
	m.StepsLeft = b - 1
	Fn1518(m, bu)
	a = m.M
	b = m.StepsLeft
	goto dZ
t:
	m.StepsLeft = b - 1
	Fn1797(m)
	a = m.M
	b = m.StepsLeft
	goto d1
cc:
	m.StepsLeft = b - 1
	Fn227(m, 1146944)
	a = m.M
	b = m.StepsLeft
	goto cd
ce:
	m.StepsLeft = b - 1
	Fn381(m, at)
	a = m.M
	b = m.StepsLeft
	goto cf
ch:
	if !guarded && uint64(a7+44)|(m.MemSize.Load()-uint64(a7+44+4)) >= 1<<48 {
		panic(oob{})
	}
	ub = *(*int32)(unsafe.Add(a, uint64(a7+44)))
	if ub&8388608 == 0 {
		goto e
	}
	goto ci
Q:
	uc = *(*int32)(unsafe.Add(a, uint64(S)))
	cI = bh
	iS = uc
	goto P
cl:
	m.StepsLeft = b - 1
	Fn164(m)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if guarded && uint64(av+8) >= m.MaxMem || !guarded && uint64(av+8)|(m.MemSize.Load()-uint64(av+8+4)) >= 1<<48 {
		panic(oob{})
	}
	ud = *(*int32)(unsafe.Add(a, uint64(av+8)))
	if ud != 0 {
		goto x
	}
	if guarded && uint64(av) >= m.MaxMem || !guarded && uint64(av)|(m.MemSize.Load()-uint64(av+8)) >= 1<<48 {
		panic(oob{})
	}
	qQ = *(*int64)(unsafe.Add(a, uint64(av)))
	if qQ&16 == 0 {
		goto x
	}
	ue = m.G2
	if ue == 0 {
		goto x
	}
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1106(m, 1)
	a = m.M
	b = m.StepsLeft
	qR = *(*int64)(unsafe.Add(a, uint64(av)))
	if qR&16 != 0 {
		goto fU
	}
fV:
	goto cm
x:
	m.StepsLeft = b - 1
	Fn1797(m)
	a = m.M
	b = m.StepsLeft
	goto fV
co:
	dB = dA
	goto cp
cr:
	k3 = dD
	goto cs
cu:
	k5 = 1
	qW = 0
	qX = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(d))), base.Ui64(k5)))
	if qX&k5 == qW {
		goto cw
	}
	goto cv
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	qZ = Fn2988(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2706(m, d, 1)
	a = m.M
	b = m.StepsLeft
	q0 = *(*int64)(unsafe.Add(a, uint64(d)))
	if q0&2 != 0 {
		goto V
	}
	goto cx
cy:
	if !guarded && uint64(d+120)|(m.MemSize.Load()-uint64(d+120+4)) >= 1<<48 {
		panic(oob{})
	}
	ui = *(*int32)(unsafe.Add(a, uint64(d+120)))
	ns = ui
	goto cz
cB:
	if uint64(im) < uint64(base.I64_extend_i32_u(ns+base.I32_wrap_i64(ad)&255)) {
		cf = cf + 8
		im = im + 1
		goto cA
	}
	goto cC
cD:
	if !guarded && uint64(d+120)|(m.MemSize.Load()-uint64(d+120+4)) >= 1<<48 {
		panic(oob{})
	}
	q7 = int64(*(*uint32)(unsafe.Add(a, uint64(d+120))))
	k9 = q7
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn227(m, bw)
	a = m.M
	b = m.StepsLeft
	goto cG
cH:
	if !guarded && uint64(d+120)|(m.MemSize.Load()-uint64(d+120+4)) >= 1<<48 {
		panic(oob{})
	}
	um = *(*int32)(unsafe.Add(a, uint64(d+120)))
	nu = um
	goto cI
cJ:
	if guarded && uint64(aw) >= m.MaxMem || !guarded && uint64(aw)|(m.MemSize.Load()-uint64(aw+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aw)+8)) = 0
	*(*int64)(unsafe.Add(a, uint64(aw))) = d
	lb = int64(uint64(d*7046029254386353131)>>56) * 24
	in = lb + 1165952
	m.StepsLeft = b - 1
	re = Fn1533(m, in)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1406(m, in, aw)
	a = m.M
	b = m.StepsLeft
	dE = lb + 1165960
	if guarded && uint64(dE) >= m.MaxMem || !guarded && uint64(dE)|(m.MemSize.Load()-uint64(dE+8)) >= 1<<48 {
		panic(oob{})
	}
	rf = *(*int64)(unsafe.Add(a, uint64(dE)))
	if rf != dE {
		goto fW
	}
fX:
	rg = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(d))), base.Ui64(int64(-129))))
fY:
	m.StepsLeft = b - 1
	Fn1536(m, in, re)
	a = m.M
	b = m.StepsLeft
	goto cK
fW:
	uo = *(*int32)(unsafe.Add(a, uint64(aw)+12))
	if uo != 0 {
		goto fY
	}
	goto fX
cL:
	ri = *(*int64)(unsafe.Add(a, uint64(T)))
	m.StepsLeft = b - 1
	Fn1536(m, lc+80, ri)
	a = m.M
	b = m.StepsLeft
	goto cM
cN:
	m.StepsLeft = b - 1
	Fn3780(m, d)
	a = m.M
	b = m.StepsLeft
	goto cO
cP:
	if guarded && uint64(d - -64) >= m.MaxMem || !guarded && uint64(d - -64)|(m.MemSize.Load()-uint64(d - -64 + 1)) >= 1<<48 {
		panic(oob{})
	}
	ur = int32(*(*uint8)(unsafe.Add(a, uint64(d - -64))))
	nw = ur
	goto cQ
W:
	rn = *(*int64)(unsafe.Add(a, uint64(a9)))
	if rn&2 == 0 {
		ev = aX
		ew = aY
		ex = aZ
		ey = a0
		ez = a1
		eA = R
		eB = a2
		eC = a3
		eD = S
		eE = a4
		eF = a5
		eG = a6
		eH = cb
		eI = dx
		eJ = au
		ea = ee
		goto b7
	}
	goto c1
cX:
	m.StepsLeft = b - 1
	Fn1518(m, bR)
	a = m.M
	b = m.StepsLeft
	goto cY
cZ:
	m.StepsLeft = b - 1
	Fn381(m, bP)
	a = m.M
	b = m.StepsLeft
	goto c0
fZ:
	rB = 0
	if !guarded && uint64(dG)|(m.MemSize.Load()-uint64(dG+2)) >= 1<<48 {
		panic(oob{})
	}
	uw = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(dG)), 65535, base.Ui32(int32(1))))
	ux = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if ux != 0 {
		goto f0
	}
f1:
	rC = 0
	uy = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[21]), 65535, base.Ui32(int32(1))))
	uz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if uz != 0 {
		goto f2
	}
f3:
	d6 = ch
	d7 = cj
	d8 = ck
	d9 = base.I64_extend_i32_s(cJ)
	goto h
cR:
	m.StepsLeft = b - 1
	Fn16358(m, w+32, 2225600)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1532(m, 12024412)
	a = m.M
	b = m.StepsLeft
	dI = w + 16
	if guarded && uint64(dI) >= m.MaxMem || !guarded && uint64(dI)|(m.MemSize.Load()-uint64(dI+8)) >= 1<<48 {
		panic(oob{})
	}
	rw = *(*int64)(unsafe.Add(a, uint64(dI)))
	*(*int64)(unsafe.Add(a, uint64(dI))) = rw | 2
	fK = w + 160
	if !guarded && uint64(fK)|(m.MemSize.Load()-uint64(fK+8)) >= 1<<48 {
		panic(oob{})
	}
	rx = *(*int64)(unsafe.Add(a, uint64(fK)))
	if rx&4611686018427387904 == 0 {
		goto aw
	}
	fL = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(fK))), base.Ui64(int64(-4611686018427387905))))
	ry = int64(*(*uint32)(unsafe.Add(a, uint64(w+152))))
	if fL == ry {
		goto f4
	}
f5:
	m.StepsLeft = b - 1
	Fn16358(m, w+328, 2225584)
	a = m.M
	b = m.StepsLeft
aw:
	rA = 0
	uu = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[41]), 65535, base.Ui32(int32(1))))
	uv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if uv != 0 {
		goto f6
	}
f7:
	m.G0 = ae + 32
	goto fZ
f4:
	rz = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(w+160))), base.Ui64(fL), base.Ui64(fL|4611686018427387904)))
	if rz == fL {
		goto aw
	}
	goto f5
f6:
	m.StepsLeft = b - 1
	Fn227(m, 12024412)
	a = m.M
	b = m.StepsLeft
	goto f7
f0:
	m.StepsLeft = b - 1
	Fn227(m, dG)
	a = m.M
	b = m.StepsLeft
	goto f1
f2:
	m.StepsLeft = b - 1
	Fn227(m, 12024140)
	a = m.M
	b = m.StepsLeft
	goto f3
a8:
	m.StepsLeft = b - 1
	Fn227(m, 12024140)
	a = m.M
	b = m.StepsLeft
	goto a9
bg:
	m.StepsLeft = b - 1
	uD = Fn1724(m)
	a = m.M
	b = m.StepsLeft
	if uD == 0 {
		m.StepsLeft = b - 1
		Fn1764(m)
		a = m.M
		b = m.StepsLeft
		goto o
	}
	m.StepsLeft = b - 1
	Fn1763(m)
	a = m.M
	b = m.StepsLeft
	goto o
bh:
	m.StepsLeft = b - 1
	rE = Fn1533(m, 2199168)
	a = m.M
	b = m.StepsLeft
	lo = rE
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn1536(m, 2199168, lo)
	a = m.M
	b = m.StepsLeft
	goto bk
bl:
	J = ls
f8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lt = *(*int64)(unsafe.Add(a, _consts[29]))
	if guarded && uint64(J+16) >= m.MaxMem || !guarded && uint64(J+16)|(m.MemSize.Load()-uint64(J+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(J+16))) = lt
	if guarded && uint64(J+8) >= m.MaxMem || !guarded && uint64(J+8)|(m.MemSize.Load()-uint64(J+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(J+8))) = lt
	if !guarded && uint64(J+136)|(m.MemSize.Load()-uint64(J+136+8)) >= 1<<48 {
		panic(oob{})
	}
	lu = *(*int64)(unsafe.Add(a, uint64(J+136)))
	if lu != 0 {
		J = lu
		goto f8
	}
	goto bm
G:
	m.G2 = nA
	goto o
bo:
	uO = base.B2i32(cl&255 == 0)
	if cl&255 == 0 {
		goto f9
	}
	cm = cl
ga:
	uP = base.B2i32(cm&15 == 0)
	if cm&15 == 0 {
		goto gb
	}
	cn = cm
gc:
	uQ = base.B2i32(cn&3 == 0)
	if cn&3 == 0 {
		goto gd
	}
	lw = cn
ge:
	if cl&255 == 0 {
		goto gf
	}
	iU = 0
gg:
	if cm&15 == 0 {
		goto gh
	}
	iV = iU
gi:
	if cn&3 == 0 {
		goto gj
	}
	nB = iV
gk:
	nC = base.I32_wrap_i64(lw)&1 | nB ^ 1
	dJ = base.I64_extend_i32_u(nC)
	if guarded && uint64(dJ<<3+12018992) >= m.MaxMem || !guarded && uint64(dJ<<3+12018992)|(m.MemSize.Load()-uint64(dJ<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	fR = *(*int64)(unsafe.Add(a, uint64(dJ<<3+12018992)))
	rL = 0
	if guarded && uint64(fR+110456) >= m.MaxMem || !guarded && uint64(fR+110456)|(m.MemSize.Load()-uint64(fR+110456+8)) >= 1<<48 {
		panic(oob{})
	}
	rM = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(fR+110456))), base.Ui64(w), base.Ui64(rL)))
	if uint32(nC) < 15 {
		lv = dJ + 1
		goto bn
	}
	goto bp
f9:
	cm = int64(uint64(cl) >> 8)
	goto ga
gb:
	cn = int64(uint64(cm) >> 4)
	goto gc
gd:
	lw = int64(uint64(cn) >> 2)
	goto ge
gf:
	iU = 8
	goto gg
gh:
	iV = iU | 4
	goto gi
gj:
	nB = iV | 2
	goto gk
bq:
	i = lx
gl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(i+8) >= m.MaxMem || !guarded && uint64(i+8)|(m.MemSize.Load()-uint64(i+8+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(i+8)))
	if !guarded && uint64(i+16)|(m.MemSize.Load()-uint64(i+16+8)) >= 1<<48 {
		panic(oob{})
	}
	ax = *(*int64)(unsafe.Add(a, uint64(i+16)))
	if ax == 0 {
		goto gm
	}
	if h == 0 {
		goto gn
	}
	if guarded && uint64(h+16) >= m.MaxMem || !guarded && uint64(h+16)|(m.MemSize.Load()-uint64(h+16+8)) >= 1<<48 {
		panic(oob{})
	}
	lz = *(*int64)(unsafe.Add(a, uint64(h+16)))
	if lz != 0 {
		goto gp
	}
	if guarded && uint64(h+8) >= m.MaxMem || !guarded && uint64(h+8)|(m.MemSize.Load()-uint64(h+8+8)) >= 1<<48 {
		panic(oob{})
	}
	rR = *(*int64)(unsafe.Add(a, uint64(h+8)))
	t = h
	cr = rR
	iu = h
	by = ax
gq:
	if guarded && uint64(t+16) >= m.MaxMem || !guarded && uint64(t+16)|(m.MemSize.Load()-uint64(t+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(t+16))) = by
	if guarded && uint64(by) >= m.MaxMem || !guarded && uint64(by)|(m.MemSize.Load()-uint64(by+8)) >= 1<<48 {
		panic(oob{})
	}
	rS = *(*int64)(unsafe.Add(a, uint64(by)))
	*(*int64)(unsafe.Add(a, uint64(by))) = rS&1 + t
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
		panic(oob{})
	}
	lC = *(*int64)(unsafe.Add(a, uint64(i)))
	af = lC & -4
	if af != 0 {
		goto gr
	}
	*(*int64)(unsafe.Add(a, uint64(K))) = t
ax:
	if cr != 0 {
		goto gs
	}
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+8)) >= 1<<48 {
		panic(oob{})
	}
	rU = *(*int64)(unsafe.Add(a, uint64(t)))
	lD = (0 - rU&1) & iu
gt:
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(t))) = lC
	iv = lD
gu:
	if iv == 0 {
		goto a
	}
	iw = iv
	ix = 0
	e = iw
	lE = ix
gv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = e + 8
	if guarded && uint64(dP) >= m.MaxMem || !guarded && uint64(dP)|(m.MemSize.Load()-uint64(dP+8)) >= 1<<48 {
		panic(oob{})
	}
	L = *(*int64)(unsafe.Add(a, uint64(dP)))
	if L != lE {
		goto gw
	}
	fU = e + 16
	if !guarded && uint64(fU)|(m.MemSize.Load()-uint64(fU+8)) >= 1<<48 {
		panic(oob{})
	}
	W = *(*int64)(unsafe.Add(a, uint64(fU)))
	if guarded && uint64(W) >= m.MaxMem || !guarded && uint64(W)|(m.MemSize.Load()-uint64(W+1)) >= 1<<48 {
		panic(oob{})
	}
	uU = int32(*(*uint8)(unsafe.Add(a, uint64(W))))
	if uU&1 != 0 {
		goto gx
	}
	fV = W + 8
	if !guarded && uint64(fV)|(m.MemSize.Load()-uint64(fV+8)) >= 1<<48 {
		panic(oob{})
	}
	bd = *(*int64)(unsafe.Add(a, uint64(fV)))
	*(*int64)(unsafe.Add(a, uint64(fU))) = bd
	*(*int64)(unsafe.Add(a, uint64(fV))) = e
	if guarded && uint64(bd) >= m.MaxMem || !guarded && uint64(bd)|(m.MemSize.Load()-uint64(bd+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bd))) = e + 1
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	lK = *(*int64)(unsafe.Add(a, uint64(e)))
	*(*int64)(unsafe.Add(a, uint64(W))) = lK
	*(*int64)(unsafe.Add(a, uint64(e))) = W
	cx = lK & -4
	if cx != 0 {
		goto gy
	}
	*(*int64)(unsafe.Add(a, uint64(K))) = W
	l = bd
y:
	if guarded && uint64(l+16) >= m.MaxMem || !guarded && uint64(l+16)|(m.MemSize.Load()-uint64(l+16+8)) >= 1<<48 {
		panic(oob{})
	}
	cy = *(*int64)(unsafe.Add(a, uint64(l+16)))
	if cy == 0 {
		goto ay
	}
	if guarded && uint64(cy) >= m.MaxMem || !guarded && uint64(cy)|(m.MemSize.Load()-uint64(cy+1)) >= 1<<48 {
		panic(oob{})
	}
	uV = int32(*(*uint8)(unsafe.Add(a, uint64(cy))))
	if uV&1 != 0 {
		goto ay
	}
	cA = cy
	X = l
az:
	dU = X + 8
	if guarded && uint64(dU) >= m.MaxMem || !guarded && uint64(dU)|(m.MemSize.Load()-uint64(dU+8)) >= 1<<48 {
		panic(oob{})
	}
	bA = *(*int64)(unsafe.Add(a, uint64(dU)))
	*(*int64)(unsafe.Add(a, uint64(e+16))) = bA
	*(*int64)(unsafe.Add(a, uint64(dU))) = e
	lN = X + 1
	if guarded && uint64(cA) >= m.MaxMem || !guarded && uint64(cA)|(m.MemSize.Load()-uint64(cA+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cA))) = lN
	if bA != 0 {
		goto gz
	}
gA:
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	lO = *(*int64)(unsafe.Add(a, uint64(e)))
	if guarded && uint64(X) >= m.MaxMem || !guarded && uint64(X)|(m.MemSize.Load()-uint64(X+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(X))) = lO
	*(*int64)(unsafe.Add(a, uint64(e))) = lN
	cB = lO & -4
	if cB != 0 {
		goto gB
	}
	*(*int64)(unsafe.Add(a, uint64(K))) = X
a:
	m.StepsLeft = b - 1
	Fn3483(m, i)
	a = m.M
	b = m.StepsLeft
	lQ = *(*int64)(unsafe.Add(a, uint64(K)))
	if lQ != 0 {
		i = lQ
		goto gl
	}
	goto br
gm:
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
		panic(oob{})
	}
	ir = *(*int64)(unsafe.Add(a, uint64(i)))
	bx = ir & -4
	if bx != 0 {
		goto gC
	}
	*(*int64)(unsafe.Add(a, uint64(K))) = h
aA:
	if h != 0 {
		goto gD
	}
	if base.I32_wrap_i64(ir&1) != 0 {
		iv = bx
		goto gu
	}
	goto a
gC:
	dL = bx + 16
	if guarded && uint64(dL) >= m.MaxMem || !guarded && uint64(dL)|(m.MemSize.Load()-uint64(dL+8)) >= 1<<48 {
		panic(oob{})
	}
	rN = *(*int64)(unsafe.Add(a, uint64(dL)))
	if i != rN {
		if guarded && uint64(bx+8) >= m.MaxMem || !guarded && uint64(bx+8)|(m.MemSize.Load()-uint64(bx+8+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(bx+8))) = h
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint64(dL))) = h
	goto aA
gD:
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h))) = ir
	goto a
gn:
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
		panic(oob{})
	}
	ly = *(*int64)(unsafe.Add(a, uint64(i)))
	if guarded && uint64(ax) >= m.MaxMem || !guarded && uint64(ax)|(m.MemSize.Load()-uint64(ax+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ax))) = ly
	cp = ly & -4
	if cp == 0 {
		*(*int64)(unsafe.Add(a, uint64(K))) = ax
		goto a
	}
	dM = cp + 16
	if guarded && uint64(dM) >= m.MaxMem || !guarded && uint64(dM)|(m.MemSize.Load()-uint64(dM+8)) >= 1<<48 {
		panic(oob{})
	}
	rO = *(*int64)(unsafe.Add(a, uint64(dM)))
	if i != rO {
		if guarded && uint64(cp+8) >= m.MaxMem || !guarded && uint64(cp+8)|(m.MemSize.Load()-uint64(cp+8+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(cp+8))) = ax
		goto a
	}
	*(*int64)(unsafe.Add(a, uint64(dM))) = ax
	goto a
gp:
	is = lz
	it = h
	ay = is
	cq = it
gE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(ay+16) >= m.MaxMem || !guarded && uint64(ay+16)|(m.MemSize.Load()-uint64(ay+16+8)) >= 1<<48 {
		panic(oob{})
	}
	lA = *(*int64)(unsafe.Add(a, uint64(ay+16)))
	if lA != 0 {
		is = lA
		it = ay
		ay = is
		cq = it
		goto gE
	}
	dN = 16
	dO = ay + 8
	if guarded && uint64(dO) >= m.MaxMem || !guarded && uint64(dO)|(m.MemSize.Load()-uint64(dO+8)) >= 1<<48 {
		panic(oob{})
	}
	lB = *(*int64)(unsafe.Add(a, uint64(dO)))
	if guarded && uint64(cq+dN) >= m.MaxMem || !guarded && uint64(cq+dN)|(m.MemSize.Load()-uint64(cq+dN+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cq+dN))) = lB
	*(*int64)(unsafe.Add(a, uint64(dO))) = h
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	rP = *(*int64)(unsafe.Add(a, uint64(h)))
	*(*int64)(unsafe.Add(a, uint64(h))) = rP&1 + ay
	rQ = *(*int64)(unsafe.Add(a, uint64(i+dN)))
	t = ay
	cr = lB
	iu = cq
	by = rQ
	goto gq
gr:
	if guarded && uint64(af+16) >= m.MaxMem || !guarded && uint64(af+16)|(m.MemSize.Load()-uint64(af+16+8)) >= 1<<48 {
		panic(oob{})
	}
	rT = *(*int64)(unsafe.Add(a, uint64(af+16)))
	if i != rT {
		if guarded && uint64(af+8) >= m.MaxMem || !guarded && uint64(af+8)|(m.MemSize.Load()-uint64(af+8+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(af+8))) = t
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint64(af+16))) = t
	goto ax
gs:
	if guarded && uint64(cr) >= m.MaxMem || !guarded && uint64(cr)|(m.MemSize.Load()-uint64(cr+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cr))) = iu + 1
	lD = 0
	goto gt
aB:
	iw = lP
	ix = e
	e = iw
	lE = ix
	goto gv
gw:
	if guarded && uint64(L) >= m.MaxMem || !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+1)) >= 1<<48 {
		panic(oob{})
	}
	uR = int32(*(*uint8)(unsafe.Add(a, uint64(L))))
	if uR&1 != 0 {
		goto gF
	}
	fS = L + 16
	if !guarded && uint64(fS)|(m.MemSize.Load()-uint64(fS+8)) >= 1<<48 {
		panic(oob{})
	}
	bc = *(*int64)(unsafe.Add(a, uint64(fS)))
	*(*int64)(unsafe.Add(a, uint64(dP))) = bc
	*(*int64)(unsafe.Add(a, uint64(fS))) = e
	if guarded && uint64(bc) >= m.MaxMem || !guarded && uint64(bc)|(m.MemSize.Load()-uint64(bc+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bc))) = e + 1
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	lF = *(*int64)(unsafe.Add(a, uint64(e)))
	*(*int64)(unsafe.Add(a, uint64(L))) = lF
	*(*int64)(unsafe.Add(a, uint64(e))) = L
	cs = lF & -4
	if cs != 0 {
		goto gG
	}
	*(*int64)(unsafe.Add(a, uint64(K))) = L
	o = bc
z:
	if guarded && uint64(o+8) >= m.MaxMem || !guarded && uint64(o+8)|(m.MemSize.Load()-uint64(o+8+8)) >= 1<<48 {
		panic(oob{})
	}
	ct = *(*int64)(unsafe.Add(a, uint64(o+8)))
	if ct == 0 {
		goto aC
	}
	if guarded && uint64(ct) >= m.MaxMem || !guarded && uint64(ct)|(m.MemSize.Load()-uint64(ct+1)) >= 1<<48 {
		panic(oob{})
	}
	uS = int32(*(*uint8)(unsafe.Add(a, uint64(ct))))
	if uS&1 != 0 {
		goto aC
	}
	V = o
	cv = ct
aD:
	dR = V + 16
	if guarded && uint64(dR) >= m.MaxMem || !guarded && uint64(dR)|(m.MemSize.Load()-uint64(dR+8)) >= 1<<48 {
		panic(oob{})
	}
	bz = *(*int64)(unsafe.Add(a, uint64(dR)))
	*(*int64)(unsafe.Add(a, uint64(e+8))) = bz
	*(*int64)(unsafe.Add(a, uint64(dR))) = e
	lI = V + 1
	if guarded && uint64(cv) >= m.MaxMem || !guarded && uint64(cv)|(m.MemSize.Load()-uint64(cv+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cv))) = lI
	if bz != 0 {
		goto gH
	}
gI:
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	lJ = *(*int64)(unsafe.Add(a, uint64(e)))
	if guarded && uint64(V) >= m.MaxMem || !guarded && uint64(V)|(m.MemSize.Load()-uint64(V+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(V))) = lJ
	*(*int64)(unsafe.Add(a, uint64(e))) = lI
	cw = lJ & -4
	if cw != 0 {
		goto gJ
	}
	*(*int64)(unsafe.Add(a, uint64(K))) = V
	goto a
gF:
	o = L
	goto z
gG:
	dQ = cs + 16
	if guarded && uint64(dQ) >= m.MaxMem || !guarded && uint64(dQ)|(m.MemSize.Load()-uint64(dQ+8)) >= 1<<48 {
		panic(oob{})
	}
	rV = *(*int64)(unsafe.Add(a, uint64(dQ)))
	if e != rV {
		if guarded && uint64(cs+8) >= m.MaxMem || !guarded && uint64(cs+8)|(m.MemSize.Load()-uint64(cs+8+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(cs+8))) = L
		o = bc
		goto z
	}
	*(*int64)(unsafe.Add(a, uint64(dQ))) = L
	o = bc
	goto z
aC:
	if !guarded && uint64(o+16)|(m.MemSize.Load()-uint64(o+16+8)) >= 1<<48 {
		panic(oob{})
	}
	az = *(*int64)(unsafe.Add(a, uint64(o+16)))
	if az != 0 {
		goto gK
	}
gL:
	if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(o))) = e
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	iy = *(*int64)(unsafe.Add(a, uint64(e)))
	if base.I32_wrap_i64(iy)&1 == 0 {
		goto gM
	}
	lG = iy & -4
	if lG == 0 {
		goto a
	}
	lP = lG
	goto aB
gN:
	lH = 8
	fT = az + lH
	if !guarded && uint64(fT)|(m.MemSize.Load()-uint64(fT+8)) >= 1<<48 {
		panic(oob{})
	}
	cu = *(*int64)(unsafe.Add(a, uint64(fT)))
	*(*int64)(unsafe.Add(a, uint64(o+16))) = cu
	*(*int64)(unsafe.Add(a, uint64(fT))) = o
	*(*int64)(unsafe.Add(a, uint64(e+lH))) = az
	if cu == 0 {
		V = az
		cv = o
		goto aD
	}
	if guarded && uint64(cu) >= m.MaxMem || !guarded && uint64(cu)|(m.MemSize.Load()-uint64(cu+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cu))) = o + 1
	V = az
	cv = o
	goto aD
gK:
	if guarded && uint64(az) >= m.MaxMem || !guarded && uint64(az)|(m.MemSize.Load()-uint64(az+1)) >= 1<<48 {
		panic(oob{})
	}
	uT = int32(*(*uint8)(unsafe.Add(a, uint64(az))))
	if uT&1 == 0 {
		goto gN
	}
	goto gL
gM:
	*(*int64)(unsafe.Add(a, uint64(e))) = iy | 1
	goto a
gH:
	if guarded && uint64(bz) >= m.MaxMem || !guarded && uint64(bz)|(m.MemSize.Load()-uint64(bz+8)) >= 1<<48 {
		panic(oob{})
	}
	rW = *(*int64)(unsafe.Add(a, uint64(bz)))
	*(*int64)(unsafe.Add(a, uint64(bz))) = rW&1 + e
	goto gI
gJ:
	dS = cw + 16
	if guarded && uint64(dS) >= m.MaxMem || !guarded && uint64(dS)|(m.MemSize.Load()-uint64(dS+8)) >= 1<<48 {
		panic(oob{})
	}
	rX = *(*int64)(unsafe.Add(a, uint64(dS)))
	if e != rX {
		if guarded && uint64(cw+8) >= m.MaxMem || !guarded && uint64(cw+8)|(m.MemSize.Load()-uint64(cw+8+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(cw+8))) = V
		goto a
	}
	*(*int64)(unsafe.Add(a, uint64(dS))) = V
	goto a
gx:
	l = W
	goto y
gy:
	dT = cx + 16
	if guarded && uint64(dT) >= m.MaxMem || !guarded && uint64(dT)|(m.MemSize.Load()-uint64(dT+8)) >= 1<<48 {
		panic(oob{})
	}
	rY = *(*int64)(unsafe.Add(a, uint64(dT)))
	if e != rY {
		if guarded && uint64(cx+8) >= m.MaxMem || !guarded && uint64(cx+8)|(m.MemSize.Load()-uint64(cx+8+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(cx+8))) = W
		l = bd
		goto y
	}
	*(*int64)(unsafe.Add(a, uint64(dT))) = W
	l = bd
	goto y
ay:
	if guarded && uint64(l+8) >= m.MaxMem || !guarded && uint64(l+8)|(m.MemSize.Load()-uint64(l+8+8)) >= 1<<48 {
		panic(oob{})
	}
	aA = *(*int64)(unsafe.Add(a, uint64(l+8)))
	if aA != 0 {
		goto gO
	}
gP:
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l))) = e
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	iz = *(*int64)(unsafe.Add(a, uint64(e)))
	if base.I32_wrap_i64(iz)&1 == 0 {
		goto gQ
	}
	lL = iz & -4
	if lL != 0 {
		lP = lL
		goto aB
	}
	goto a
gR:
	lM = 16
	fW = aA + lM
	if !guarded && uint64(fW)|(m.MemSize.Load()-uint64(fW+8)) >= 1<<48 {
		panic(oob{})
	}
	cz = *(*int64)(unsafe.Add(a, uint64(fW)))
	*(*int64)(unsafe.Add(a, uint64(l+8))) = cz
	*(*int64)(unsafe.Add(a, uint64(fW))) = l
	*(*int64)(unsafe.Add(a, uint64(e+lM))) = aA
	if cz == 0 {
		cA = l
		X = aA
		goto az
	}
	if guarded && uint64(cz) >= m.MaxMem || !guarded && uint64(cz)|(m.MemSize.Load()-uint64(cz+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cz))) = l + 1
	cA = l
	X = aA
	goto az
gO:
	if guarded && uint64(aA) >= m.MaxMem || !guarded && uint64(aA)|(m.MemSize.Load()-uint64(aA+1)) >= 1<<48 {
		panic(oob{})
	}
	uW = int32(*(*uint8)(unsafe.Add(a, uint64(aA))))
	if uW&1 == 0 {
		goto gR
	}
	goto gP
gQ:
	*(*int64)(unsafe.Add(a, uint64(e))) = iz | 1
	goto a
gz:
	if guarded && uint64(bA) >= m.MaxMem || !guarded && uint64(bA)|(m.MemSize.Load()-uint64(bA+8)) >= 1<<48 {
		panic(oob{})
	}
	rZ = *(*int64)(unsafe.Add(a, uint64(bA)))
	*(*int64)(unsafe.Add(a, uint64(bA))) = rZ&1 + e
	goto gA
gB:
	dV = cB + 16
	if guarded && uint64(dV) >= m.MaxMem || !guarded && uint64(dV)|(m.MemSize.Load()-uint64(dV+8)) >= 1<<48 {
		panic(oob{})
	}
	r0 = *(*int64)(unsafe.Add(a, uint64(dV)))
	if e != r0 {
		if guarded && uint64(cB+8) >= m.MaxMem || !guarded && uint64(cB+8)|(m.MemSize.Load()-uint64(cB+8+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(cB+8))) = X
		goto a
	}
	*(*int64)(unsafe.Add(a, uint64(dV))) = X
	goto a
bs:
	uY = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, _consts[53])), base.Ui32(int32(1))))
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn1489(m, r1)
	a = m.M
	b = m.StepsLeft
	goto bv
bw:
	if guarded {
		if uint64(_consts[54]) >= m.MaxMem {
			panic(oob{})
		}
	}
	dX = 0
gS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(dX+12024160)|(m.MemSize.Load()-uint64(dX+12024160+8)) >= 1<<48 {
		panic(oob{})
	}
	fZ = *(*int64)(unsafe.Add(a, uint64(dX+12024160)))
	if guarded && uint64(fZ+160) >= m.MaxMem || !guarded && uint64(fZ+160)|(m.MemSize.Load()-uint64(fZ+160+8)) >= 1<<48 {
		panic(oob{})
	}
	r4 = *(*int64)(unsafe.Add(a, uint64(fZ+160)))
	if r4&-4611686018427387905 != 0 {
		goto I
	}
	lU = dX + 8
	if base.I64_extend_i32_u(nD)<<3 != lU {
		dX = lU
		goto gS
	}
	goto bx
by:
	aB = lV
gT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(aB) >= m.MaxMem || !guarded && uint64(aB)|(m.MemSize.Load()-uint64(aB+8)) >= 1<<48 {
		panic(oob{})
	}
	bB = *(*int64)(unsafe.Add(a, uint64(aB)))
	dY = 8
	f0 = aB + dY
	if !guarded && uint64(f0)|(m.MemSize.Load()-uint64(f0+8)) >= 1<<48 {
		panic(oob{})
	}
	dZ = *(*int64)(unsafe.Add(a, uint64(f0)))
	if guarded && uint64(bB+dY) >= m.MaxMem || !guarded && uint64(bB+dY)|(m.MemSize.Load()-uint64(bB+dY+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bB+dY))) = dZ
	if guarded && uint64(dZ) >= m.MaxMem || !guarded && uint64(dZ)|(m.MemSize.Load()-uint64(dZ+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dZ))) = bB
	*(*int64)(unsafe.Add(a, uint64(aB))) = aB
	*(*int64)(unsafe.Add(a, uint64(f0))) = aB
	if bB != 2224048 {
		aB = bB
		goto gT
	}
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn227(m, 1146944)
	a = m.M
	b = m.StepsLeft
	goto I
bB:
	m.StepsLeft = b - 1
	Fn227(m, ci)
	a = m.M
	b = m.StepsLeft
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn227(m, 12024140)
	a = m.M
	b = m.StepsLeft
	goto bE
bF:
	cC = lZ<<2 + 12024592
	if guarded && uint64(cC) >= m.MaxMem || !guarded && uint64(cC)|(m.MemSize.Load()-uint64(cC+4)) >= 1<<48 {
		panic(oob{})
	}
	nE = *(*int32)(unsafe.Add(a, uint64(cC)))
	if nE != 0 {
		goto gU
	}
gV:
	m.StepsLeft = b - 1
	Fn3483(m, f1)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(d1))) = 0
	*(*int32)(unsafe.Add(a, uint64(cC))) = 0
	goto bG
gU:
	if guarded {
		if uint64(f1+8) >= m.MaxMem {
			panic(oob{})
		}
	}
	iW = nE
	d2 = f1 + 8
	l1 = lY
gW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(d2)|(m.MemSize.Load()-uint64(d2+8)) >= 1<<48 {
		panic(oob{})
	}
	sa = *(*int64)(unsafe.Add(a, uint64(d2)))
	if sa == 0 {
		f6 = iW
		goto aE
	}
	u6 = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if u6 != 0 {
		f6 = iW
		goto aE
	}
	u7 = 1
	*(*uint8)(unsafe.Add(a, _consts[55])) = uint8(u7)
	l2 = 0
	m.StepsLeft = b - 1
	Fn427(m, 265303, 1693, l2, l2)
	a = m.M
	b = m.StepsLeft
	u8 = *(*int32)(unsafe.Add(a, uint64(cC)))
	f6 = u8
aE:
	l3 = l1 + 1
	if uint64(l3) < uint64(base.I64_extend_i32_u(f6)) {
		iW = f6
		d2 = d2 + 16
		l1 = l3
		goto gW
	}
	goto gV
bH:
	m.StepsLeft = b - 1
	Fn1492(m, sb)
	a = m.M
	b = m.StepsLeft
	goto bI
bJ:
	l6 = int64(uint64(r8+255) >> 8)
	if l6 != 0 {
		goto gX
	}
gY:
	m.StepsLeft = b - 1
	Fn3483(m, iA)
	a = m.M
	b = m.StepsLeft
	goto bK
gX:
	iC = iB
gZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = iA + iC*48
	m.StepsLeft = b - 1
	Fn1532(m, F)
	a = m.M
	b = m.StepsLeft
	bC = F + 8
	if guarded && uint64(bC) >= m.MaxMem || !guarded && uint64(bC)|(m.MemSize.Load()-uint64(bC+8)) >= 1<<48 {
		panic(oob{})
	}
	sf = *(*int64)(unsafe.Add(a, uint64(bC)))
	if sf == 0 {
		goto aF
	}
	l7 = 0
	d3 = F + 24
	cD = l7
	cE = l7
	eh = 0
g0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f2 = *(*int64)(unsafe.Add(a, uint64(bC)))
	if guarded && uint64(f2+cD) >= m.MaxMem || !guarded && uint64(f2+cD)|(m.MemSize.Load()-uint64(f2+cD+8)) >= 1<<48 {
		panic(oob{})
	}
	sg = *(*int64)(unsafe.Add(a, uint64(f2+cD)))
	l8 = 8
	l9 = sg + l8
	if uint64(l8) < uint64(l9) {
		goto aG
	}
	switch base.I32_wrap_i64(l9) - 1 {
	case 0, 1, 2, 3, 4, 5, 6:
		goto aG
	case 7:
		ei = eh
		goto A
	default:
	}
	ei = eh + 1
A:
	if !guarded && uint64(d3)|(m.MemSize.Load()-uint64(d3+8)) >= 1<<48 {
		panic(oob{})
	}
	d4 = *(*int64)(unsafe.Add(a, uint64(d3)))
	if d4 == 0 {
		goto B
	}
	if guarded && uint64(cE+d4) >= m.MaxMem || !guarded && uint64(cE+d4)|(m.MemSize.Load()-uint64(cE+d4+2)) >= 1<<48 {
		panic(oob{})
	}
	vb = int32(*(*uint16)(unsafe.Add(a, uint64(cE+d4))))
	if vb == 0 {
		goto B
	}
	vc = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if vc != 0 {
		goto B
	}
	vd = 1
	*(*uint8)(unsafe.Add(a, _consts[56])) = uint8(vd)
	mb = 0
	m.StepsLeft = b - 1
	Fn427(m, 264183, 515, mb, mb)
	a = m.M
	b = m.StepsLeft
B:
	mc = cE + 2
	if mc != 512 {
		cD = cD + 8
		cE = mc
		eh = ei
		goto g0
	}
	if guarded && uint64(F+4) >= m.MaxMem || !guarded && uint64(F+4)|(m.MemSize.Load()-uint64(F+4+2)) >= 1<<48 {
		panic(oob{})
	}
	ve = int32(*(*uint16)(unsafe.Add(a, uint64(F+4))))
	if ei == ve {
		goto aH
	}
	vf = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if vf != 0 {
		goto aH
	}
	vg = 1
	*(*uint8)(unsafe.Add(a, _consts[57])) = uint8(vg)
	md = 0
	m.StepsLeft = b - 1
	Fn427(m, 264183, 518, md, md)
	a = m.M
	b = m.StepsLeft
aH:
	sh = *(*int64)(unsafe.Add(a, uint64(F+16)))
	if sh == 0 {
		goto aI
	}
	vh = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if vh != 0 {
		goto aI
	}
	vi = 1
	*(*uint8)(unsafe.Add(a, _consts[58])) = uint8(vi)
	me = 0
	m.StepsLeft = b - 1
	Fn427(m, 264183, 519, me, me)
	a = m.M
	b = m.StepsLeft
aI:
	si = *(*int64)(unsafe.Add(a, uint64(d3)))
	m.StepsLeft = b - 1
	Fn3483(m, si)
	a = m.M
	b = m.StepsLeft
	mf = 0
	*(*int64)(unsafe.Add(a, uint64(d3))) = mf
	mg = *(*int64)(unsafe.Add(a, uint64(bC)))
	if mg == mf {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint64(bC))) = 0
	sj = *(*int64)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	Fn3513(m, sj, mg)
	a = m.M
	b = m.StepsLeft
aF:
	sk = 0
	if guarded && uint64(F) >= m.MaxMem || !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+2)) >= 1<<48 {
		panic(oob{})
	}
	vj = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(F)), 65535, base.Ui32(int32(1))))
	vk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if vk != 0 {
		goto g1
	}
g2:
	mh = iC + 1
	if mh != l6 {
		iC = mh
		goto gZ
	}
	goto gY
aG:
	u9 = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if u9 != 0 {
		ei = eh
		goto A
	}
	va = 1
	*(*uint8)(unsafe.Add(a, _consts[60])) = uint8(va)
	ma = 0
	m.StepsLeft = b - 1
	Fn427(m, 264183, 514, ma, ma)
	a = m.M
	b = m.StepsLeft
	ei = eh
	goto A
g1:
	m.StepsLeft = b - 1
	Fn227(m, F)
	a = m.M
	b = m.StepsLeft
	goto g2
bL:
	sm = m.G1
	if !guarded && uint64(be+160)|(m.MemSize.Load()-uint64(be+160+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(be+160))) = sm
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn1518(m, bD)
	a = m.M
	b = m.StepsLeft
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn227(m, 12024140)
	a = m.M
	b = m.StepsLeft
	goto bQ
a2:
	if iY != 0 {
		*(*int32)(unsafe.Add(a, uint64(A+8))) = iY - 1
		goto d
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[61]) {
		panic(oob{})
	}
	vs = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if vs != 0 {
		goto d
	}
	vt = 1
	*(*uint8)(unsafe.Add(a, _consts[62])) = uint8(vt)
	mo = 0
	m.StepsLeft = b - 1
	Fn427(m, 275652, 302, mo, mo)
	a = m.M
	b = m.StepsLeft
	goto d
a3:
	m.StepsLeft = b - 1
	Fn3483(m, mp)
	a = m.M
	b = m.StepsLeft
	goto a4
}
func Fn5943(m *base.Module, l0 int64) int32 {
	var gl uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var gm, p, dF, cW, B, cb, cc, cd, ce, a2, cf, dG, dH, cg, dI, cX int64
	var ch, o, ab, dJ, dK, ci, H, a3, dL, ac, gn, cj, gp, dM, gq, dN int64
	var gr, cY, gs, gt, gu, T, a4, gv, a5, gw, ad, dO, gx, gy, gz, ae int64
	var a6, dP, a7, dQ, gA, dR, a8, gB, dS, dT, a9, gC, ba, gD, dU, dV int64
	var dW, gE, dX, ap, gF, c, gG, gH, dY, gI, dZ, aq, gJ, gK, gL, gM int64
	var d0, gN, d1, ar, gO, gP, gQ, d2, gR, d3, as, ck, gS, d4, gT, d5 int64
	var at, bb, bc, d6, gU, d7, au, bd, gV, gW, d8, gX, d9, av, aw, ea int64
	var h, gY, gZ, g0, g1, eb, g2, ec, ax, ed, ee, ef, g3, eg, ay, g4 int64
	var g5, eh, g6, ei, az, cZ, ej, i, g7, g8, g9, ha, hb, ek, aA, el int64
	var hc, q, be, hd, em, bf, af, bg, en, bh, k, he, hf, hg, hh, hi int64
	var eo, cl, ep, c0, hj, N, hk, eq, c1, hl, bi, hm, hn, ho, ag, er int64
	var hp, hq, es, bj, U, c2, C, et, bk, l, hr, hs, ht, hu, hv, eu int64
	var cm, ev, ew, hw, O, hx, ex, c3, hy, bl, hz, hA, hB, ey, hC, hD int64
	var ez, bm, V, c4, cn, eA, bn, W, bo, eB, bp, d, hE, hF, hG, eC int64
	var hH, hI, eD, c5, eE, P, c6, eF, eG, eH, co, I, bq, hJ, hK, hL int64
	var cp, eI, aB, eJ, br, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW int64
	var hX, eK, hY, ah, eL, hZ, h0, eM, bs, X, h1, c7, bt, eN, bu, e int64
	var h2, h3, h4, eO, h5, h6, eP, c8, eQ, Q, c9, eR, eS, eT, cq, J int64
	var bv, h7, h8, h9, cr, eU, aC, eV, bw, ia, ib, ic, id, ie, ig, ih int64
	var ii, ij, ik, il, im, eW, in, ai, eX, io, ip, eY, bx, Y, da, cs int64
	var iq, ir, is, it, eZ, f, iu, iv, t, e0, iw, aD, e1, e2, aE, aF int64
	var ix, iy, iz, e3, iA, u, e4, iB, db, e5, e6, aG, aH, iC, iD, iE int64
	var e7, iF, aI, e8, r, by, v, iG, e9, ct, fa, dc, aJ, iH, j, bz int64
	var dd, bA, w, fb, cu, iI, iJ, aK, fc, iK, iL, iM, iN, iO, iP, cv int64
	var fd, D, g, aL, fe, ff, fg, cw, iQ, iR, de, cx, s, z, iS, iT int64
	var df, y, cy, bB, iU, iV, dg, iW, cz, A, iX, iY, E, aj, K, fh int64
	var cA, iZ, i0, aM, fi, i1, i2, i3, i4, i5, i6, x, aN, aO, dh, bC int64
	var cB, i7, i8, fj, di, i9, cC, aP, bD, fk, cD, fl, bE, dj, aQ, aR int64
	var bF, bG, bH, bI, aS, fm, bJ, cE, bK, ja, R, ak, dk, n, al, aT int64
	var fn, aU, bL, aV, jb, fo, fp, fq, jc, fr, cF, jd, fs, cG, je, ft int64
	var F, jf, jg, fu, bM, jh, dl, dm, fv, aW, fw, ji, dn, fx, fy, cH int64
	var fz, fA, jj, jk, jl, jm, fB, do, bN, S, bO, bP, cI, bQ, cJ, dp int64
	var jn, bR, jo, jp, bS, fC, bT, jq, fD, fE, dq, bU, fF, fG, fH, cK int64
	var fI, Z, bV, bW, cL, bX, fJ, cM, fK, aa, bY, bZ, cN, b0, fL int64
	var jr, b1, js, fM, fN, b2, jt, b3, ju, jv, cO, jw, am, jx, jy, fO int32
	var aX, dr, ds, jz, cP, jA, jB, b4, b5, G, jC, jD, jE, jF, jG, jH int32
	var jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX int32
	var jY, jZ, j0, j1, j2, j3, j4, j5, fP, aY, j6, j7, j8, j9, fQ, ka int32
	var dt, b6, kb, kc, kd, ke, fR, kf, du, cQ, fS, fT, fU, fV, aZ, kg int32
	var kh, ki, kj, kk, b7, b8, kl, km, fW, kn, fX, ko, dv, fY, kp, fZ int32
	var an, f0, kq, kr, dw, a0, ks, kt, ku, kv, kw, b9, kx, ky, f1, kz int32
	var f2, kA, dx, f3, kB, f4, ao, f5, kC, f6, dy, cR, cS, L, kD, kE int32
	var kF, f7, kG, kH, kI, kJ, f8, dz, f9, dA, cT, ga, a1, gb, dB, gc int32
	var ca, kK, kL, kM, kN, gd, kO, kP, kQ, kR, kS, ge, dC, dD, dE, gf int32
	var gg, gh, kT, kU, kV, cU, gi, kW, kX, kY, kZ, k0, k1, k2, gj, gk int32
	var k3, k4, cV int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gx, gA, hk, hn, hp, hq, hx, hA, hC, hD, hN, hQ, hT, hX, hZ, h0
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ib, ie, ii, im, io, ip, is, iu, iF, ja, jb, jl, jo, jp, jA, kl
	_, _, _, _, _, _ = kx, kD, kK, kO, kZ, k3
	gm = m.G0
	p = gm - 32
	m.G0 = p
	dF = l0 + 408
	cW = l0 + 580
	if guarded && uint64(l0 - -64) >= m.MaxMem || !guarded && uint64(l0 - -64)|(m.MemSize.Load()-uint64(l0 - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	B = *(*int64)(unsafe.Add(a, uint64(l0 - -64)))
	cb = l0 + 584
	cc = l0 + 528
	cd = l0 + 520
	ce = l0 + 592
	a2 = l0 + 352
	cf = l0 + 401
	dG = l0 + 560
	dH = l0 + 496
	cg = l0 + 576
	if guarded {
		if uint64(l0)+512 >= m.MaxMem {
			panic(oob{})
		}
	}
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(l0+512)|(m.MemSize.Load()-uint64(l0+512+8)) >= 1<<48 {
		panic(oob{})
	}
	dI = *(*int64)(unsafe.Add(a, uint64(l0+512)))
	if !guarded && uint64(cb)|(m.MemSize.Load()-uint64(cb+1)) >= 1<<48 {
		panic(oob{})
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint64(cb))))
	b1 = jr - 7
	if uint32(b1&255) <= 5 {
		goto U
	}
	fM = 0
V:
	cX = 0
	ch = -1
	fN = 1
	b2 = fM
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = l0 + 144 + cX*96
	if guarded && uint64(o+85) >= m.MaxMem || !guarded && uint64(o+85)|(m.MemSize.Load()-uint64(o+85+1)) >= 1<<48 {
		panic(oob{})
	}
	jt = int32(*(*uint8)(unsafe.Add(a, uint64(o+85))))
	if jt == 1 {
		goto X
	}
	a9 = ch
	G = b2
Y:
	if fN&1 != 0 {
		cX = 1
		ch = a9
		fN = 0
		b2 = G
		goto W
	}
	if a9 == -1 {
		goto s
	}
	gC = *(*int64)(unsafe.Add(a, uint64(cd)))
	if uint64(a9) <= uint64(gC) {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint64(cd))) = a9
s:
	if G&8 != 0 {
		goto Z
	}
	h1 = *(*int64)(unsafe.Add(a, uint64(cd)))
	*(*int64)(unsafe.Add(a, uint64(cc))) = h1
	L = G
b:
	if L&16 == 0 {
		goto aa
	}
	it = 0
	eZ = m.G0
	f = eZ - 48
	m.G0 = f
	if !guarded && uint64(l0+592)|(m.MemSize.Load()-uint64(l0+592+8)) >= 1<<48 {
		panic(oob{})
	}
	iu = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(l0+592))), base.Ui64(int64(16))))
	if guarded && uint64(l0+229) >= m.MaxMem || !guarded && uint64(l0+229)|(m.MemSize.Load()-uint64(l0+229+1)) >= 1<<48 {
		panic(oob{})
	}
	kE = int32(*(*uint8)(unsafe.Add(a, uint64(l0+229))))
	if kE == 1 {
		goto ab
	}
ac:
	kF = int32(*(*uint8)(unsafe.Add(a, uint64(l0+325))))
	if kF == 1 {
		goto ad
	}
ae:
	iF = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(l0+592))), base.Ui64(int64(-17))))
	aI = l0 + 580
	e8 = it
	f7 = 1
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = l0 + 144 + e8*96
	by = r + 86
	if guarded && uint64(by) >= m.MaxMem || !guarded && uint64(by)|(m.MemSize.Load()-uint64(by+1)) >= 1<<48 {
		panic(oob{})
	}
	kG = int32(*(*uint8)(unsafe.Add(a, uint64(by))))
	if kG != 1 {
		goto a
	}
	kH = 0
	*(*uint8)(unsafe.Add(a, uint64(by))) = uint8(kH)
	v = r + 48
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+8)) >= 1<<48 {
		panic(oob{})
	}
	iG = *(*int64)(unsafe.Add(a, uint64(v)))
	if iG == v {
		goto a
	}
	e9 = r + 82
	kI = int32(*(*uint8)(unsafe.Add(a, uint64(e9))))
	if kI != 5 {
		goto t
	}
	if !guarded && uint64(l0+600)|(m.MemSize.Load()-uint64(l0+600+8)) >= 1<<48 {
		panic(oob{})
	}
	ct = *(*int64)(unsafe.Add(a, uint64(l0+600)))
	if guarded && uint64(ct+128) >= m.MaxMem || !guarded && uint64(ct+128)|(m.MemSize.Load()-uint64(ct+128+8)) >= 1<<48 {
		panic(oob{})
	}
	fa = *(*int64)(unsafe.Add(a, uint64(ct+128)))
	if fa == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	m.T0[fa].(func(*base.Module, int64, int64))(m, l0, r)
	a = m.M
	b = m.StepsLeft
t:
	if !guarded && uint64(r+87)|(m.MemSize.Load()-uint64(r+87+1)) >= 1<<48 {
		panic(oob{})
	}
	kJ = int32(*(*uint8)(unsafe.Add(a, uint64(r+87))))
	if kJ != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint64(v)))
	aJ = r + 32
	if guarded && uint64(aJ) >= m.MaxMem || !guarded && uint64(aJ)|(m.MemSize.Load()-uint64(aJ+8)) >= 1<<48 {
		panic(oob{})
	}
	iH = *(*int64)(unsafe.Add(a, uint64(aJ)))
	if iH == 0 {
		goto ag
	}
	D = r + 8
	if guarded {
		if uint64(eZ)+uint64(_consts[63]) >= m.MaxMem {
			panic(oob{})
		}
	}
	g = dc
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = 0
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f)+40)) = aL
	*(*int64)(unsafe.Add(a, uint64(f)+32)) = aL
	*(*int64)(unsafe.Add(a, uint64(f)+24)) = aL
	*(*int64)(unsafe.Add(a, uint64(f)+16)) = aL
	*(*int64)(unsafe.Add(a, uint64(f)+8)) = aL
	if guarded && uint64(g+72) >= m.MaxMem || !guarded && uint64(g+72)|(m.MemSize.Load()-uint64(g+72+8)) >= 1<<48 {
		panic(oob{})
	}
	fe = *(*int64)(unsafe.Add(a, uint64(g+72)))
	if guarded && uint64(g - -64) >= m.MaxMem || !guarded && uint64(g - -64)|(m.MemSize.Load()-uint64(g - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	ff = *(*int64)(unsafe.Add(a, uint64(g - -64)))
	if guarded && uint64(g+56) >= m.MaxMem || !guarded && uint64(g+56)|(m.MemSize.Load()-uint64(g+56+8)) >= 1<<48 {
		panic(oob{})
	}
	fg = *(*int64)(unsafe.Add(a, uint64(g+56)))
	cw = g + 96
	if !guarded && uint64(cw)|(m.MemSize.Load()-uint64(cw+8)) >= 1<<48 {
		panic(oob{})
	}
	iQ = *(*int64)(unsafe.Add(a, uint64(cw)))
	if iQ&1024 != aL {
		goto a
	}
	iR = *(*int64)(unsafe.Add(a, uint64(cw)))
	if iR&512 == 0 {
		goto a
	}
	de = ff - fe
	cx = fe + fg
	s = g - 40
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int64)(unsafe.Add(a, uint64(g)))
	if z == v {
		goto ai
	}
	if guarded && uint64(z+72) >= m.MaxMem || !guarded && uint64(z+72)|(m.MemSize.Load()-uint64(z+72+8)) >= 1<<48 {
		panic(oob{})
	}
	iS = *(*int64)(unsafe.Add(a, uint64(z+72)))
	if guarded && uint64(z+56) >= m.MaxMem || !guarded && uint64(z+56)|(m.MemSize.Load()-uint64(z+56+8)) >= 1<<48 {
		panic(oob{})
	}
	iT = *(*int64)(unsafe.Add(a, uint64(z+56)))
	if iS+iT != ff+fg {
		E = s
		aj = z
		K = de
		goto e
	}
	df = s
	y = z
	cy = de
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = y + 96
	if guarded && uint64(bB) >= m.MaxMem || !guarded && uint64(bB)|(m.MemSize.Load()-uint64(bB+8)) >= 1<<48 {
		panic(oob{})
	}
	iU = *(*int64)(unsafe.Add(a, uint64(bB)))
	if iU&64 != 0 {
		E = df
		aj = y
		K = cy
		goto e
	}
	iV = *(*int64)(unsafe.Add(a, uint64(bB)))
	if iV&512 == 0 {
		E = df
		aj = y
		K = cy
		goto e
	}
	dg = y - 40
	if guarded && uint64(y - -64) >= m.MaxMem || !guarded && uint64(y - -64)|(m.MemSize.Load()-uint64(y - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	iW = *(*int64)(unsafe.Add(a, uint64(y - -64)))
	cz = iW + cy
	if guarded && uint64(y) >= m.MaxMem || !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+8)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int64)(unsafe.Add(a, uint64(y)))
	if A == v {
		E = dg
		aj = A
		K = cz
		goto e
	}
	if guarded && uint64(A+72) >= m.MaxMem || !guarded && uint64(A+72)|(m.MemSize.Load()-uint64(A+72+8)) >= 1<<48 {
		panic(oob{})
	}
	iX = *(*int64)(unsafe.Add(a, uint64(A+72)))
	if guarded && uint64(A+56) >= m.MaxMem || !guarded && uint64(A+56)|(m.MemSize.Load()-uint64(A+56+8)) >= 1<<48 {
		panic(oob{})
	}
	iY = *(*int64)(unsafe.Add(a, uint64(A+56)))
	if iX+iY == cz+cx {
		df = dg
		y = A
		cy = cz
		goto aj
	}
	E = dg
	aj = A
	K = cz
e:
	fh = s + 56
	if guarded && uint64(s+80) >= m.MaxMem || !guarded && uint64(s+80)|(m.MemSize.Load()-uint64(s+80+8)) >= 1<<48 {
		panic(oob{})
	}
	cA = *(*int64)(unsafe.Add(a, uint64(s+80)))
	if !guarded && uint64(s+104)|(m.MemSize.Load()-uint64(s+104+8)) >= 1<<48 {
		panic(oob{})
	}
	iZ = *(*int64)(unsafe.Add(a, uint64(s+104)))
	if !guarded && uint64(s+112)|(m.MemSize.Load()-uint64(s+112+8)) >= 1<<48 {
		panic(oob{})
	}
	i0 = *(*int64)(unsafe.Add(a, uint64(s+112)))
	aM = iZ - i0
	if uint64(aM) < uint64(cA) {
		goto ak
	}
	if uint64(aM) <= uint64(cA) {
		goto u
	}
	m.StepsLeft = b - 1
	Fn8702(m, fh, aM-cA)
	a = m.M
	b = m.StepsLeft
u:
	fi = s + 80
	i1 = *(*int64)(unsafe.Add(a, uint64(fi)))
	if uint64(aM) < uint64(i1) {
		goto al
	}
am:
	i2 = *(*int64)(unsafe.Add(a, uint64(g+40)))
	*(*int64)(unsafe.Add(a, uint64(f)+32)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint64(g+48)))
	*(*int64)(unsafe.Add(a, uint64(f)+40)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint64(g+32)))
	*(*int64)(unsafe.Add(a, uint64(f)+24)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint64(g+24)))
	*(*int64)(unsafe.Add(a, uint64(f)+16)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint64(g+16)))
	*(*int64)(unsafe.Add(a, uint64(f)+8)) = i6
	*(*int64)(unsafe.Add(a, uint64(f)+32)) = K
	dA = 0
	if g == v {
		aQ = s
		aR = K
		bF = g
		bG = cx
		ca = dA
		goto f
	}
	if K == 0 {
		aQ = s
		aR = K
		bF = g
		bG = cx
		ca = dA
		goto f
	}
	x = s
	aN = K
	aO = g
	dh = cx
	cT = dA
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = x + 104
	if guarded && uint64(bC) >= m.MaxMem || !guarded && uint64(bC)|(m.MemSize.Load()-uint64(bC+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bC))) = aN
	if guarded && uint64(x+96) >= m.MaxMem || !guarded && uint64(x+96)|(m.MemSize.Load()-uint64(x+96+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(x+96))) = dh
	cB = x + 136
	if !guarded && uint64(cB)|(m.MemSize.Load()-uint64(cB+8)) >= 1<<48 {
		panic(oob{})
	}
	i7 = *(*int64)(unsafe.Add(a, uint64(cB)))
	*(*int64)(unsafe.Add(a, uint64(cB))) = i7 & -513
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(D))) = aN
	i8 = *(*int64)(unsafe.Add(a, uint64(aJ)))
	m.StepsLeft = b - 1
	m.T0[i8].(func(*base.Module, int64))(m, x)
	a = m.M
	b = m.StepsLeft
	fj = *(*int64)(unsafe.Add(a, uint64(D)))
	if uint64(aN) < uint64(fj) {
		goto ao
	}
	di = fj
ap:
	ga = *(*int32)(unsafe.Add(a, uint64(r+16)))
	if ga != 0 {
		goto aq
	}
	cC = di
ar:
	*(*int64)(unsafe.Add(a, uint64(x+112))) = 0
	*(*int64)(unsafe.Add(a, uint64(bC))) = cC
	aP = aN - cC
	if x != E {
		a1 = cT
		goto v
	}
	if aP == 0 {
		a1 = cT
		goto v
	}
	bD = E + 136
	if guarded && uint64(bD) >= m.MaxMem || !guarded && uint64(bD)|(m.MemSize.Load()-uint64(bD+8)) >= 1<<48 {
		panic(oob{})
	}
	fk = *(*int64)(unsafe.Add(a, uint64(bD)))
	*(*int64)(unsafe.Add(a, uint64(bD))) = fk & -65
	a1 = base.I32_wrap_i64(int64(uint64(fk&64)>>6)) | cT
v:
	cD = cC + dh
	gb = 1
	fl = x + 120
	dB = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(fl))), base.Ui32(gb)))
	if dB == 0 {
		goto as
	}
	if 0 <= dB+1|dB {
		goto at
	}
	gc = gb
au:
	m.StepsLeft = b - 1
	Fn8760(m, fl, gc)
	a = m.M
	b = m.StepsLeft
at:
	m.StepsLeft = b - 1
	Fn5947(m, r, x, f+8)
	a = m.M
	b = m.StepsLeft
	if x == E {
		aQ = x
		aR = aP
		bF = aO
		bG = cD
		ca = a1
		goto f
	}
	if guarded && uint64(aO) >= m.MaxMem || !guarded && uint64(aO)|(m.MemSize.Load()-uint64(aO+8)) >= 1<<48 {
		panic(oob{})
	}
	bE = *(*int64)(unsafe.Add(a, uint64(aO)))
	dj = bE - 40
	if aP == 0 {
		aQ = dj
		aR = aP
		bF = bE
		bG = cD
		ca = a1
		goto f
	}
	if bE != v {
		x = dj
		aN = aP
		aO = bE
		dh = cD
		cT = a1
		goto an
	}
	aQ = dj
	aR = aP
	bF = bE
	bG = cD
	ca = a1
f:
	if aR == 0 {
		goto av
	}
	R = E
	ak = aR
	dk = bG
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	n = Fn5929(m, l0)
	a = m.M
	b = m.StepsLeft
	al = 133
	if guarded && uint64(R+al) >= m.MaxMem || !guarded && uint64(R+al)|(m.MemSize.Load()-uint64(R+al+1)) >= 1<<48 {
		panic(oob{})
	}
	kM = int32(*(*uint8)(unsafe.Add(a, uint64(R+al))))
	if guarded && uint64(n+96) >= m.MaxMem || !guarded && uint64(n+96)|(m.MemSize.Load()-uint64(n+96+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(n+96))) = dk
	if !guarded && uint64(n+al)|(m.MemSize.Load()-uint64(n+al+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(n+al))) = uint8(kM)
	aT = 134
	if !guarded && uint64(R+aT)|(m.MemSize.Load()-uint64(R+aT+1)) >= 1<<48 {
		panic(oob{})
	}
	kN = int32(*(*uint8)(unsafe.Add(a, uint64(R+aT))))
	gd = 1
	*(*uint8)(unsafe.Add(a, uint64(n+132))) = uint8(gd)
	if !guarded && uint64(n+aT)|(m.MemSize.Load()-uint64(n+aT+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(n+aT))) = uint8(kN)
	m.StepsLeft = b - 1
	Fn1532(m, aI)
	a = m.M
	b = m.StepsLeft
	fn = 40
	aU = R + fn
	if guarded && uint64(aU) >= m.MaxMem || !guarded && uint64(aU)|(m.MemSize.Load()-uint64(aU+8)) >= 1<<48 {
		panic(oob{})
	}
	bL = *(*int64)(unsafe.Add(a, uint64(aU)))
	aV = n + fn
	if guarded && uint64(bL+8) >= m.MaxMem || !guarded && uint64(bL+8)|(m.MemSize.Load()-uint64(bL+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bL+8))) = aV
	if guarded && uint64(n+48) >= m.MaxMem || !guarded && uint64(n+48)|(m.MemSize.Load()-uint64(n+48+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(n+48))) = aU
	if guarded && uint64(aV) >= m.MaxMem || !guarded && uint64(aV)|(m.MemSize.Load()-uint64(aV+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aV))) = bL
	*(*int64)(unsafe.Add(a, uint64(aU))) = aV
	jb = 0
	kO = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(aI)), 65535, base.Ui32(gd)))
	if !guarded && m.MemSize.Load() < uint64(_consts[64]) {
		panic(oob{})
	}
	kP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if kP != 0 {
		goto ax
	}
ay:
	if guarded && uint64(r+16) >= m.MaxMem || !guarded && uint64(r+16)|(m.MemSize.Load()-uint64(r+16+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(r+16))) = 2147483647
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(D))) = ak
	kQ = int32(*(*uint8)(unsafe.Add(a, uint64(e9))))
	switch kQ - 5 {
	case 0:
		goto az
	case 1:
		goto n
	default:
	}
	kR = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if kR != 0 {
		goto n
	}
	kS = 1
	*(*uint8)(unsafe.Add(a, _consts[65])) = uint8(kS)
	fq = 0
	m.StepsLeft = b - 1
	Fn427(m, 348652, 180, fq, fq)
	a = m.M
	b = m.StepsLeft
n:
	jc = *(*int64)(unsafe.Add(a, uint64(aJ)))
	m.StepsLeft = b - 1
	m.T0[jc].(func(*base.Module, int64))(m, n)
	a = m.M
	b = m.StepsLeft
	fr = *(*int64)(unsafe.Add(a, uint64(D)))
	if uint64(ak) < uint64(fr) {
		goto aA
	}
	cF = fr
aB:
	jd = *(*int64)(unsafe.Add(a, uint64(n+112)))
	*(*int64)(unsafe.Add(a, uint64(n+104))) = cF + jd
	fs = ak - cF
	ge = base.B2i32(fs == 0)
	if ca&ge != 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn5947(m, r, n, f+8)
	a = m.M
	b = m.StepsLeft
	if ge == 0 {
		R = n
		ak = fs
		dk = cF + dk
		goto aw
	}
g:
	if aj != v {
		g = aj
		goto ah
	}
a:
	if f7 != 0 {
		e8 = 1
		f7 = 0
		goto af
	}
	m.G0 = f + 48
aD:
	ft = l0 + 576
	if guarded && uint64(l0+336) >= m.MaxMem || !guarded && uint64(l0+336)|(m.MemSize.Load()-uint64(l0+336+8)) >= 1<<48 {
		panic(oob{})
	}
	F = *(*int64)(unsafe.Add(a, uint64(l0+336)))
	if F == 0 {
		goto h
	}
	if F == 854 {
		goto h
	}
	dC = *(*int32)(unsafe.Add(a, uint64(ft)))
	if guarded && uint64(F) >= m.MaxMem || !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+4)) >= 1<<48 {
		panic(oob{})
	}
	dD = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(F))), base.Ui32(dC)))
	dE = 0
	gf = base.B2i32(dD <= dE)
	if base.B2i32(gf == dE)&base.B2i32(dD == dC) == dE {
		goto aE
	}
	if !guarded && uint64(F+8)|(m.MemSize.Load()-uint64(F+8+8)) >= 1<<48 {
		panic(oob{})
	}
	jf = *(*int64)(unsafe.Add(a, uint64(F+8)))
	m.StepsLeft = b - 1
	m.T0[jf].(func(*base.Module, int64))(m, F)
	a = m.M
	b = m.StepsLeft
h:
	gh = 0
	*(*int32)(unsafe.Add(a, uint64(ft))) = gh
	if !guarded && uint64(l0+592)|(m.MemSize.Load()-uint64(l0+592+8)) >= 1<<48 {
		panic(oob{})
	}
	jg = *(*int64)(unsafe.Add(a, uint64(l0+592)))
	if jg&2 == 0 {
		cV = gh
		goto o
	}
	fu = 9223372036854775807
	if guarded && uint64(l0+229) >= m.MaxMem || !guarded && uint64(l0+229)|(m.MemSize.Load()-uint64(l0+229+1)) >= 1<<48 {
		panic(oob{})
	}
	kT = int32(*(*uint8)(unsafe.Add(a, uint64(l0+229))))
	if kT != 1 {
		goto aF
	}
	bM = l0 + 192
	if guarded && uint64(bM) >= m.MaxMem || !guarded && uint64(bM)|(m.MemSize.Load()-uint64(bM+8)) >= 1<<48 {
		panic(oob{})
	}
	jh = *(*int64)(unsafe.Add(a, uint64(bM)))
	if jh != bM {
		cV = 0
		goto o
	}
	kU = int32(*(*uint8)(unsafe.Add(a, uint64(l0+232))))
	if kU != 1 {
		goto aG
	}
	dl = *(*int64)(unsafe.Add(a, uint64(l0+216)))
	dm = 9223372036854775807
	kV = base.B2i32(uint64(dl) < uint64(dm))
	if uint64(dl) < uint64(dm) {
		goto aH
	}
	fv = dm
aI:
	aW = fv
	cU = kV
w:
	gi = int32(*(*uint8)(unsafe.Add(a, uint64(l0+325))))
	if gi != 1 {
		goto x
	}
	fw = l0 + 288
	ji = *(*int64)(unsafe.Add(a, uint64(fw)))
	if ji != fw {
		cV = 0
		goto o
	}
	kW = int32(*(*uint8)(unsafe.Add(a, uint64(l0+328))))
	if kW != 1 {
		goto x
	}
	dn = *(*int64)(unsafe.Add(a, uint64(l0+312)))
	kX = base.B2i32(uint64(dn) < uint64(aW))
	if (kX|cU)&1 == 0 {
		goto aJ
	}
	if uint64(dn) < uint64(aW) {
		goto aK
	}
	fx = aW
aL:
	fy = fx
aM:
	*(*int64)(unsafe.Add(a, uint64(l0+472))) = fy
aN:
	if gi == 0 {
		goto p
	}
aJ:
	kY = int32(*(*uint8)(unsafe.Add(a, uint64(l0+327))))
	if kY != 1 {
		goto p
	}
	if guarded && uint64(B+544) >= m.MaxMem || !guarded && uint64(B+544)|(m.MemSize.Load()-uint64(B+544+8)) >= 1<<48 {
		panic(oob{})
	}
	cH = *(*int64)(unsafe.Add(a, uint64(B+544)))
	if guarded && uint64(cH+136) >= m.MaxMem || !guarded && uint64(cH+136)|(m.MemSize.Load()-uint64(cH+136+8)) >= 1<<48 {
		panic(oob{})
	}
	fz = *(*int64)(unsafe.Add(a, uint64(cH+136)))
	if fz == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	m.T0[fz].(func(*base.Module, int64))(m, l0)
	a = m.M
	b = m.StepsLeft
p:
	fA = l0 + 592
	jj = *(*int64)(unsafe.Add(a, uint64(fA)))
	if base.I32_wrap_i64(jj&1) != 0 {
		goto aO
	}
aP:
	k0 = int32(*(*uint8)(unsafe.Add(a, uint64(l0+584))))
	if uint32((k0-7)&255) <= 2 {
		goto aQ
	}
aR:
	bS = l0 + 80
	if guarded && uint64(bS) >= m.MaxMem || !guarded && uint64(bS)|(m.MemSize.Load()-uint64(bS+8)) >= 1<<48 {
		panic(oob{})
	}
	fC = *(*int64)(unsafe.Add(a, uint64(bS)))
	if fC != 0 {
		goto aS
	}
aT:
	cK = l0 + 192
	fI = *(*int64)(unsafe.Add(a, uint64(cK)))
	if fI != cK {
		goto aU
	}
aV:
	cM = l0 + 288
	fK = *(*int64)(unsafe.Add(a, uint64(cM)))
	if fK != cM {
		goto aW
	}
y:
	cV = 1
o:
	m.G0 = p + 32
	m.StepsLeft = b
	return cV
U:
	if guarded && uint64(base.I64_extend_i32_u(b1)&255<<2) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(b1)&255<<2)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(b1)&255<<2+int64(_consts[66]))) >= 1<<48 {
		panic(oob{})
	}
	js = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(b1)&255<<2)+uint64(_consts[67])))
	fM = js
	goto V
X:
	ab = o + 48
	if guarded && uint64(ab) >= m.MaxMem || !guarded && uint64(ab)|(m.MemSize.Load()-uint64(ab+8)) >= 1<<48 {
		panic(oob{})
	}
	dJ = *(*int64)(unsafe.Add(a, uint64(ab)))
	if dJ == ab {
		b4 = b2
		goto i
	}
	dK = dJ - 40
	if dK == 0 {
		b4 = b2
		goto i
	}
	ci = o + 87
	if guarded {
		if uint64(l0)+uint64(cX)*96+208 >= m.MaxMem {
			panic(oob{})
		}
	}
	H = dK
	b3 = b2
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = H + 96
	if guarded && uint64(a3) >= m.MaxMem || !guarded && uint64(a3)|(m.MemSize.Load()-uint64(a3+8)) >= 1<<48 {
		panic(oob{})
	}
	dL = *(*int64)(unsafe.Add(a, uint64(a3)))
	ac = o - -64
	if !guarded && uint64(ac)|(m.MemSize.Load()-uint64(ac+8)) >= 1<<48 {
		panic(oob{})
	}
	gn = *(*int64)(unsafe.Add(a, uint64(ac)))
	if uint64(gn) < uint64(dL) {
		goto aY
	}
aZ:
	cj = H + 136
	if !guarded && uint64(cj)|(m.MemSize.Load()-uint64(cj+8)) >= 1<<48 {
		panic(oob{})
	}
	gp = *(*int64)(unsafe.Add(a, uint64(cj)))
	if gp&256 != 0 {
		b5 = b3
		goto j
	}
	dM = *(*int64)(unsafe.Add(a, uint64(a3)))
	if !guarded && uint64(ci)|(m.MemSize.Load()-uint64(ci+1)) >= 1<<48 {
		panic(oob{})
	}
	ju = int32(*(*uint8)(unsafe.Add(a, uint64(ci))))
	if ju == 1 {
		goto a0
	}
	dN = H + 112
	gr = *(*int64)(unsafe.Add(a, uint64(dN)))
	cY = gr + dM
	gs = *(*int64)(unsafe.Add(a, uint64(ac)))
	if uint64(gs) < uint64(cY) {
		goto a1
	}
	cO = b3
a2:
	gu = *(*int64)(unsafe.Add(a, uint64(cj)))
	if gu&1024 != 0 {
		goto a3
	}
	gy = *(*int64)(unsafe.Add(a, uint64(dN)))
	gz = *(*int64)(unsafe.Add(a, uint64(H+104)))
	if uint64(gz) <= uint64(gy) {
		cP = cO
		goto z
	}
	jz = 1
	*(*uint8)(unsafe.Add(a, uint64(o+86))) = uint8(jz)
	b5 = cO | 20
j:
	if guarded && uint64(o - -64) >= m.MaxMem || !guarded && uint64(o - -64)|(m.MemSize.Load()-uint64(o - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	dS = *(*int64)(unsafe.Add(a, uint64(o - -64)))
	if uint64(dS) < uint64(ch) {
		goto a4
	}
	dT = ch
a5:
	a9 = dT
	G = b5
	goto Y
i:
	a8 = o - -64
	if guarded && uint64(a8) >= m.MaxMem || !guarded && uint64(a8)|(m.MemSize.Load()-uint64(a8+8)) >= 1<<48 {
		panic(oob{})
	}
	gB = *(*int64)(unsafe.Add(a, uint64(a8)))
	if uint64(dI) <= uint64(gB) {
		b5 = b4
		goto j
	}
	*(*int64)(unsafe.Add(a, uint64(a8))) = dI
	b5 = b4
	goto j
a6:
	b4 = cP
	goto i
aY:
	*(*int64)(unsafe.Add(a, uint64(ac))) = dL
	goto aZ
z:
	m.StepsLeft = b - 1
	Fn1532(m, cW)
	a = m.M
	b = m.StepsLeft
	ae = H + 40
	if guarded && uint64(ae) >= m.MaxMem || !guarded && uint64(ae)|(m.MemSize.Load()-uint64(ae+8)) >= 1<<48 {
		panic(oob{})
	}
	a6 = *(*int64)(unsafe.Add(a, uint64(ae)))
	dP = H + 48
	a7 = *(*int64)(unsafe.Add(a, uint64(dP)))
	if guarded && uint64(a6+8) >= m.MaxMem || !guarded && uint64(a6+8)|(m.MemSize.Load()-uint64(a6+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a6+8))) = a7
	if guarded && uint64(a7) >= m.MaxMem || !guarded && uint64(a7)|(m.MemSize.Load()-uint64(a7+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a7))) = a6
	*(*int64)(unsafe.Add(a, uint64(ae))) = ae
	*(*int64)(unsafe.Add(a, uint64(dP))) = ae
	dQ = *(*int64)(unsafe.Add(a, uint64(ab)))
	gA = 0
	jA = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(cW)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[64]) {
		panic(oob{})
	}
	jB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if jB != 0 {
		goto a7
	}
a8:
	m.StepsLeft = b - 1
	Fn5924(m, H)
	a = m.M
	b = m.StepsLeft
	if dQ == ab {
		b4 = cP
		goto i
	}
	dR = dQ - 40
	if dR != 0 {
		H = dR
		b3 = cP
		goto aX
	}
	goto a6
a0:
	gq = *(*int64)(unsafe.Add(a, uint64(H+104)))
	*(*int64)(unsafe.Add(a, uint64(ac))) = gq + dM
	cP = b3 | 36
	goto z
a1:
	*(*int64)(unsafe.Add(a, uint64(ac))) = cY
	jv = 1
	if !guarded && uint64(o+88)|(m.MemSize.Load()-uint64(o+88+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(o+88))) = uint8(jv)
	if guarded && uint64(l0+504) >= m.MaxMem || !guarded && uint64(l0+504)|(m.MemSize.Load()-uint64(l0+504+8)) >= 1<<48 {
		panic(oob{})
	}
	gt = *(*int64)(unsafe.Add(a, uint64(l0+504)))
	*(*int64)(unsafe.Add(a, uint64(o+72))) = cY - gt
	cO = b3 | 4
	goto a2
a3:
	jw = 1
	*(*uint8)(unsafe.Add(a, uint64(ci))) = uint8(jw)
	am = int32(*(*int16)(unsafe.Add(a, uint64(H+124))))
	*(*uint16)(unsafe.Add(a, uint64(o+80))) = uint16(am)
	jx = int32(*(*uint8)(unsafe.Add(a, uint64(o+82))))
	if jx != 5 {
		goto A
	}
	if am == 0 {
		goto A
	}
	if guarded && uint64(l0+72) >= m.MaxMem || !guarded && uint64(l0+72)|(m.MemSize.Load()-uint64(l0+72+8)) >= 1<<48 {
		panic(oob{})
	}
	T = *(*int64)(unsafe.Add(a, uint64(l0+72)))
	m.StepsLeft = b - 1
	Fn8769(m, T+112, am)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(T) >= m.MaxMem || !guarded && uint64(T)|(m.MemSize.Load()-uint64(T+8)) >= 1<<48 {
		panic(oob{})
	}
	a4 = *(*int64)(unsafe.Add(a, uint64(T)))
	if a4 != 0 {
		goto a9
	}
ba:
	if am == -28 {
		goto bb
	}
	dO = 1
bc:
	if !guarded && uint64(T+104)|(m.MemSize.Load()-uint64(T+104+8)) >= 1<<48 {
		panic(oob{})
	}
	gx = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(T+104))), base.Ui64(dO)))
A:
	b5 = cO | 34
	goto j
a9:
	if guarded && uint64(a4+40) >= m.MaxMem || !guarded && uint64(a4+40)|(m.MemSize.Load()-uint64(a4+40+8)) >= 1<<48 {
		panic(oob{})
	}
	gv = *(*int64)(unsafe.Add(a, uint64(a4+40)))
	a5 = gv + 1116
	gw = m.G0
	ad = gw - 16
	m.G0 = ad
	if guarded && uint64(a5) >= m.MaxMem || !guarded && uint64(a5)|(m.MemSize.Load()-uint64(a5+4)) >= 1<<48 {
		panic(oob{})
	}
	jy = *(*int32)(unsafe.Add(a, uint64(a5)))
	if am == 0 {
		goto B
	}
	fO = 0 - am
	if 4095 < uint32(fO) {
		goto B
	}
	aX = jy
bd:
	gl++
	if gl&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = aX<<1&8192 + (aX&-8192 | fO)
	if aX == dr {
		goto q
	}
	ds = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint64(a5))), base.Ui32(aX), base.Ui32(dr)))
	if aX == ds {
		goto q
	}
	if dr != ds {
		aX = ds
		goto bd
	}
q:
	m.G0 = ad + 16
	goto ba
B:
	if guarded && uint64(ad) >= m.MaxMem || !guarded && uint64(ad)|(m.MemSize.Load()-uint64(ad+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(ad))) = am
	m.StepsLeft = b - 1
	Fn427(m, 514129, 76, 514142, ad)
	a = m.M
	b = m.StepsLeft
	goto q
bb:
	dO = 2
	goto bc
a7:
	m.StepsLeft = b - 1
	Fn227(m, cW)
	a = m.M
	b = m.StepsLeft
	goto a8
a4:
	dT = dS
	goto a5
k:
	*(*int64)(unsafe.Add(a, uint64(a2))) = cs
	*(*uint8)(unsafe.Add(a, uint64(cf))) = uint8(cR)
	L = cS
	goto b
C:
	if uint64(ba) <= uint64(eK) {
		cs = c7
		cR = dw
		cS = b7
		goto k
	}
	bt = c7
	a0 = dw
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = base.I64_extend_i32_u(a0)
	bu = bt + eN<<3 + 8
	if guarded && uint64(bu) >= m.MaxMem || !guarded && uint64(bu)|(m.MemSize.Load()-uint64(bu+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, uint64(bu)))
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	h2 = *(*int64)(unsafe.Add(a, uint64(e)))
	if h2&2 != 0 {
		goto D
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[68]) {
		panic(oob{})
	}
	ks = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if ks != 0 {
		goto D
	}
	kt = 1
	*(*uint8)(unsafe.Add(a, _consts[69])) = uint8(kt)
	if !guarded && uint64(e+32)|(m.MemSize.Load()-uint64(e+32+8)) >= 1<<48 {
		panic(oob{})
	}
	h3 = *(*int64)(unsafe.Add(a, uint64(e+32)))
	ku = *(*int32)(unsafe.Add(a, uint64(dG)))
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(p))) = ku
	if !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(p)+8)) = h3
	m.StepsLeft = b - 1
	Fn427(m, 347992, 149, 348161, p)
	a = m.M
	b = m.StepsLeft
D:
	if !guarded && uint64(e+32)|(m.MemSize.Load()-uint64(e+32+8)) >= 1<<48 {
		panic(oob{})
	}
	h4 = *(*int64)(unsafe.Add(a, uint64(e+32)))
	eO = h4 << 12
	h5 = *(*int64)(unsafe.Add(a, uint64(e)))
	if h5&64 != 0 {
		goto bf
	}
	eP = 0
bg:
	c8 = int64(4096) << (uint(eP) % 64)
	if !guarded && uint64(e+40)|(m.MemSize.Load()-uint64(e+40+8)) >= 1<<48 {
		panic(oob{})
	}
	eQ = *(*int64)(unsafe.Add(a, uint64(e+40)))
	if eQ&1 == 0 {
		c9 = c8
		goto E
	}
	Q = eQ & -2
	if Q == 0 {
		c9 = c8
		goto E
	}
	if guarded && uint64(Q+12) >= m.MaxMem || !guarded && uint64(Q+12)|(m.MemSize.Load()-uint64(Q+12+4)) >= 1<<48 {
		panic(oob{})
	}
	kv = *(*int32)(unsafe.Add(a, uint64(Q+12)))
	if guarded && uint64(Q+8) >= m.MaxMem || !guarded && uint64(Q+8)|(m.MemSize.Load()-uint64(Q+8+4)) >= 1<<48 {
		panic(oob{})
	}
	kw = *(*int32)(unsafe.Add(a, uint64(Q+8)))
	c9 = base.I64_extend_i32_u(kv + kw)
E:
	eR = c9 + eO
	eS = *(*int64)(unsafe.Add(a, uint64(dH)))
	if uint64(eR) < uint64(eS) {
		goto bh
	}
	eT = eS
bi:
	if uint64(ba) < uint64(eT) {
		cs = bt
		cR = a0
		cS = b7
		goto k
	}
	b9 = 0
	cq = *(*int64)(unsafe.Add(a, uint64(e+40)))
	if cq&1 == 0 {
		goto F
	}
	J = cq & -2
	if J == 0 {
		goto F
	}
	bv = 12
	if guarded && uint64(J+bv) >= m.MaxMem || !guarded && uint64(J+bv)|(m.MemSize.Load()-uint64(J+bv+4)) >= 1<<48 {
		panic(oob{})
	}
	h7 = int64(*(*uint32)(unsafe.Add(a, uint64(J+bv))))
	if guarded && uint64(J+8) >= m.MaxMem || !guarded && uint64(J+8)|(m.MemSize.Load()-uint64(J+8+4)) >= 1<<48 {
		panic(oob{})
	}
	h8 = int64(*(*uint32)(unsafe.Add(a, uint64(J+8))))
	h9 = *(*int64)(unsafe.Add(a, uint64(e+32)))
	cr = *(*int64)(unsafe.Add(a, uint64(e+24)))
	if guarded && uint64(cr) >= m.MaxMem || !guarded && uint64(cr)|(m.MemSize.Load()-uint64(cr+8)) >= 1<<48 {
		panic(oob{})
	}
	eU = *(*int64)(unsafe.Add(a, uint64(cr)))
	aC = eU + 128
	m.StepsLeft = b - 1
	Fn1532(m, aC)
	a = m.M
	b = m.StepsLeft
	eV = h7 + (h8 + h9<<(uint(bv)%64))
	bw = eU + 576
	if guarded && uint64(bw) >= m.MaxMem || !guarded && uint64(bw)|(m.MemSize.Load()-uint64(bw+8)) >= 1<<48 {
		panic(oob{})
	}
	ia = *(*int64)(unsafe.Add(a, uint64(bw)))
	if uint64(ia) < uint64(eV) {
		goto bj
	}
bk:
	ib = 0
	if guarded && uint64(aC) >= m.MaxMem || !guarded && uint64(aC)|(m.MemSize.Load()-uint64(aC+2)) >= 1<<48 {
		panic(oob{})
	}
	kx = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(aC)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[64]) {
		panic(oob{})
	}
	ky = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if ky != 0 {
		goto bl
	}
bm:
	ic = *(*int64)(unsafe.Add(a, uint64(e)))
	if ic&16384 == 0 {
		goto G
	}
	id = 0
	ie = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(e))), base.Ui64(int64(-16385))))
	*(*int64)(unsafe.Add(a, uint64(e+40))) = id
	f1 = 1
	if !guarded && uint64(e+52)|(m.MemSize.Load()-uint64(e+52+4)) >= 1<<48 {
		panic(oob{})
	}
	kz = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(e+52))), base.Ui32(f1)))
	if kz != f1 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn2824(m, e)
	a = m.M
	b = m.StepsLeft
G:
	m.StepsLeft = b - 1
	Fn3483(m, J)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2712(m, e)
	a = m.M
	b = m.StepsLeft
	f5 = 1
bn:
	eW = eO + c8
	*(*int64)(unsafe.Add(a, uint64(cc))) = eW
	kC = *(*int32)(unsafe.Add(a, uint64(cg)))
	*(*int32)(unsafe.Add(a, uint64(cg))) = f5 + kC
	in = 0
	*(*int64)(unsafe.Add(a, uint64(bu))) = in
	ai = bt + base.I64_extend_i32_u(int32(uint32(a0)>>6))<<3
	eX = base.I64_rotl(int64(-2), eN)
	if guarded && uint64(ai+304) >= m.MaxMem || !guarded && uint64(ai+304)|(m.MemSize.Load()-uint64(ai+304+8)) >= 1<<48 {
		panic(oob{})
	}
	io = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(ai+304))), base.Ui64(eX)))
	if !guarded && uint64(ai+312)|(m.MemSize.Load()-uint64(ai+312+8)) >= 1<<48 {
		panic(oob{})
	}
	ip = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(ai+312))), base.Ui64(eX)))
	f6 = a0 + 1
	if uint32(a0) < 30 {
		goto bo
	}
	eY = l0 + 352
	bx = *(*int64)(unsafe.Add(a, uint64(eY)))
	if guarded && uint64(bx+288) >= m.MaxMem || !guarded && uint64(bx+288)|(m.MemSize.Load()-uint64(bx+288+8)) >= 1<<48 {
		panic(oob{})
	}
	Y = *(*int64)(unsafe.Add(a, uint64(bx+288)))
	if Y != 0 {
		goto bp
	}
bq:
	if Y != 0 {
		da = Y
		dy = 0
		goto H
	}
	*(*uint8)(unsafe.Add(a, uint64(cf))) = uint8(f6)
	L = b7
	goto b
Z:
	ba = *(*int64)(unsafe.Add(a, uint64(cd)))
	gD = *(*int64)(unsafe.Add(a, uint64(cc)))
	if uint64(ba) <= uint64(gD) {
		L = G
		goto b
	}
	if guarded && uint64(a2) >= m.MaxMem || !guarded && uint64(a2)|(m.MemSize.Load()-uint64(a2+8)) >= 1<<48 {
		panic(oob{})
	}
	dU = *(*int64)(unsafe.Add(a, uint64(a2)))
	if dU == 0 {
		goto br
	}
	j5 = int32(*(*uint8)(unsafe.Add(a, uint64(cb))))
	if j5 == 12 {
		goto bs
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint64(cf))))
	if 31 <= uint32(fV) {
		goto bt
	}
	bo = dU
	aZ = fV
bu:
	eB = base.I64_extend_i32_u(aZ)
	bp = bo + eB<<3 + 8
	if guarded && uint64(bp) >= m.MaxMem || !guarded && uint64(bp)|(m.MemSize.Load()-uint64(bp+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(a, uint64(bp)))
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	hE = *(*int64)(unsafe.Add(a, uint64(d)))
	if hE&2 != 0 {
		goto I
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[68]) {
		panic(oob{})
	}
	kg = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if kg != 0 {
		goto I
	}
	kh = 1
	*(*uint8)(unsafe.Add(a, _consts[69])) = uint8(kh)
	if !guarded && uint64(d+32)|(m.MemSize.Load()-uint64(d+32+8)) >= 1<<48 {
		panic(oob{})
	}
	hF = *(*int64)(unsafe.Add(a, uint64(d+32)))
	ki = *(*int32)(unsafe.Add(a, uint64(dG)))
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+20)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(p)+16)) = ki
	if !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(p)+24)) = hF
	m.StepsLeft = b - 1
	Fn427(m, 347992, 149, 348161, p+16)
	a = m.M
	b = m.StepsLeft
I:
	if !guarded && uint64(d+32)|(m.MemSize.Load()-uint64(d+32+8)) >= 1<<48 {
		panic(oob{})
	}
	hG = *(*int64)(unsafe.Add(a, uint64(d+32)))
	eC = hG << 12
	hH = *(*int64)(unsafe.Add(a, uint64(d)))
	if hH&64 != 0 {
		goto bv
	}
	eD = 0
bw:
	c5 = int64(4096) << (uint(eD) % 64)
	if !guarded && uint64(d+40)|(m.MemSize.Load()-uint64(d+40+8)) >= 1<<48 {
		panic(oob{})
	}
	eE = *(*int64)(unsafe.Add(a, uint64(d+40)))
	if eE&1 == 0 {
		c6 = c5
		goto J
	}
	P = eE & -2
	if P == 0 {
		c6 = c5
		goto J
	}
	if guarded && uint64(P+12) >= m.MaxMem || !guarded && uint64(P+12)|(m.MemSize.Load()-uint64(P+12+4)) >= 1<<48 {
		panic(oob{})
	}
	kj = *(*int32)(unsafe.Add(a, uint64(P+12)))
	if guarded && uint64(P+8) >= m.MaxMem || !guarded && uint64(P+8)|(m.MemSize.Load()-uint64(P+8+4)) >= 1<<48 {
		panic(oob{})
	}
	kk = *(*int32)(unsafe.Add(a, uint64(P+8)))
	c6 = base.I64_extend_i32_u(kj + kk)
J:
	eF = c6 + eC
	eG = *(*int64)(unsafe.Add(a, uint64(dH)))
	if uint64(eF) < uint64(eG) {
		goto bx
	}
	eH = eG
by:
	if uint64(ba) < uint64(eH) {
		cs = bo
		cR = aZ
		cS = G
		goto k
	}
	b7 = G | 4
	b8 = 0
	co = *(*int64)(unsafe.Add(a, uint64(d+40)))
	if co&1 == 0 {
		goto K
	}
	I = co & -2
	if I == 0 {
		goto K
	}
	bq = 12
	if guarded && uint64(I+bq) >= m.MaxMem || !guarded && uint64(I+bq)|(m.MemSize.Load()-uint64(I+bq+4)) >= 1<<48 {
		panic(oob{})
	}
	hJ = int64(*(*uint32)(unsafe.Add(a, uint64(I+bq))))
	if guarded && uint64(I+8) >= m.MaxMem || !guarded && uint64(I+8)|(m.MemSize.Load()-uint64(I+8+4)) >= 1<<48 {
		panic(oob{})
	}
	hK = int64(*(*uint32)(unsafe.Add(a, uint64(I+8))))
	hL = *(*int64)(unsafe.Add(a, uint64(d+32)))
	cp = *(*int64)(unsafe.Add(a, uint64(d+24)))
	if guarded && uint64(cp) >= m.MaxMem || !guarded && uint64(cp)|(m.MemSize.Load()-uint64(cp+8)) >= 1<<48 {
		panic(oob{})
	}
	eI = *(*int64)(unsafe.Add(a, uint64(cp)))
	aB = eI + 128
	m.StepsLeft = b - 1
	Fn1532(m, aB)
	a = m.M
	b = m.StepsLeft
	eJ = hJ + (hK + hL<<(uint(bq)%64))
	br = eI + 576
	if guarded && uint64(br) >= m.MaxMem || !guarded && uint64(br)|(m.MemSize.Load()-uint64(br+8)) >= 1<<48 {
		panic(oob{})
	}
	hM = *(*int64)(unsafe.Add(a, uint64(br)))
	if uint64(hM) < uint64(eJ) {
		goto bz
	}
bA:
	hN = 0
	if guarded && uint64(aB) >= m.MaxMem || !guarded && uint64(aB)|(m.MemSize.Load()-uint64(aB+2)) >= 1<<48 {
		panic(oob{})
	}
	kl = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(aB)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[64]) {
		panic(oob{})
	}
	km = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if km != 0 {
		goto bB
	}
bC:
	hO = *(*int64)(unsafe.Add(a, uint64(d)))
	if hO&16384 == 0 {
		goto L
	}
	hP = 0
	hQ = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(d))), base.Ui64(int64(-16385))))
	*(*int64)(unsafe.Add(a, uint64(d+40))) = hP
	fW = 1
	if !guarded && uint64(d+52)|(m.MemSize.Load()-uint64(d+52+4)) >= 1<<48 {
		panic(oob{})
	}
	kn = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(d+52))), base.Ui32(fW)))
	if kn != fW {
		goto L
	}
	m.StepsLeft = b - 1
	Fn2824(m, d)
	a = m.M
	b = m.StepsLeft
L:
	m.StepsLeft = b - 1
	Fn3483(m, I)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2712(m, d)
	a = m.M
	b = m.StepsLeft
	f0 = 1
bD:
	eK = eC + c5
	*(*int64)(unsafe.Add(a, uint64(cc))) = eK
	kq = *(*int32)(unsafe.Add(a, uint64(cg)))
	*(*int32)(unsafe.Add(a, uint64(cg))) = f0 + kq
	hY = 0
	*(*int64)(unsafe.Add(a, uint64(bp))) = hY
	ah = bo + base.I64_extend_i32_u(int32(uint32(aZ)>>6))<<3
	eL = base.I64_rotl(int64(-2), eB)
	if guarded && uint64(ah+304) >= m.MaxMem || !guarded && uint64(ah+304)|(m.MemSize.Load()-uint64(ah+304+8)) >= 1<<48 {
		panic(oob{})
	}
	hZ = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(ah+304))), base.Ui64(eL)))
	if !guarded && uint64(ah+312)|(m.MemSize.Load()-uint64(ah+312+8)) >= 1<<48 {
		panic(oob{})
	}
	h0 = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(ah+312))), base.Ui64(eL)))
	if uint32(aZ) < 30 {
		goto bE
	}
	eM = l0 + 352
	bs = *(*int64)(unsafe.Add(a, uint64(eM)))
	if guarded && uint64(bs+288) >= m.MaxMem || !guarded && uint64(bs+288)|(m.MemSize.Load()-uint64(bs+288+8)) >= 1<<48 {
		panic(oob{})
	}
	X = *(*int64)(unsafe.Add(a, uint64(bs+288)))
	if X != 0 {
		goto bF
	}
bG:
	if X != 0 {
		c7 = X
		dw = 0
		goto C
	}
	kr = 31
	*(*uint8)(unsafe.Add(a, uint64(cf))) = uint8(kr)
	L = b7
	goto b
br:
	if !guarded && m.MemSize.Load() < uint64(_consts[69]) {
		panic(oob{})
	}
	jC = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if jC == 0 {
		goto bH
	}
bI:
	dW = 0
	gE = m.G0
	dX = 16
	ap = gE - dX
	m.G0 = ap
	if guarded && uint64(ap) >= m.MaxMem || !guarded && uint64(ap)|(m.MemSize.Load()-uint64(ap+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ap)+8)) = dW
	m.StepsLeft = b - 1
	Fn1592(m, 348102, dW)
	a = m.M
	b = m.StepsLeft
	m.G0 = ap + dX
	gF = m.G0
	c = gF - 368
	m.G0 = c
	jE = *(*int32)(unsafe.Add(a, uint64(l0+560)))
	if !guarded && uint64(l0+588)|(m.MemSize.Load()-uint64(l0+588+4)) >= 1<<48 {
		panic(oob{})
	}
	jF = *(*int32)(unsafe.Add(a, uint64(l0+588)))
	if !guarded && uint64(l0+592)|(m.MemSize.Load()-uint64(l0+592+8)) >= 1<<48 {
		panic(oob{})
	}
	gG = *(*int64)(unsafe.Add(a, uint64(l0+592)))
	jG = int32(*(*int8)(unsafe.Add(a, uint64(l0+584))))
	gH = *(*int64)(unsafe.Add(a, uint64(l0+488)))
	if guarded && uint64(c+360) >= m.MaxMem || !guarded && uint64(c+360)|(m.MemSize.Load()-uint64(c+360+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+360))) = gH
	if guarded && uint64(c+352) >= m.MaxMem || !guarded && uint64(c+352)|(m.MemSize.Load()-uint64(c+352+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c+352))) = jG
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+352)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+344)) = gG
	*(*int32)(unsafe.Add(a, uint64(c)+340)) = jF
	*(*int32)(unsafe.Add(a, uint64(c)+336)) = jE
	dY = c + 336
	gI = m.G0
	dZ = 16
	aq = gI - dZ
	m.G0 = aq
	if guarded && uint64(aq) >= m.MaxMem || !guarded && uint64(aq)|(m.MemSize.Load()-uint64(aq+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aq)+8)) = dY
	m.StepsLeft = b - 1
	Fn1592(m, 348203, dY)
	a = m.M
	b = m.StepsLeft
	m.G0 = aq + dZ
	gJ = *(*int64)(unsafe.Add(a, uint64(l0+504)))
	gK = *(*int64)(unsafe.Add(a, uint64(l0+472)))
	gL = *(*int64)(unsafe.Add(a, uint64(l0+456)))
	gM = *(*int64)(unsafe.Add(a, uint64(l0+464)))
	*(*int64)(unsafe.Add(a, uint64(c+328))) = gM
	*(*int64)(unsafe.Add(a, uint64(c+320))) = gL
	*(*int64)(unsafe.Add(a, uint64(c)+312)) = gK
	*(*int64)(unsafe.Add(a, uint64(c)+304)) = gJ
	d0 = c + 304
	gN = m.G0
	d1 = 16
	ar = gN - d1
	m.G0 = ar
	if guarded && uint64(ar) >= m.MaxMem || !guarded && uint64(ar)|(m.MemSize.Load()-uint64(ar+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ar)+8)) = d0
	m.StepsLeft = b - 1
	Fn1592(m, 348252, d0)
	a = m.M
	b = m.StepsLeft
	m.G0 = ar + d1
	gO = *(*int64)(unsafe.Add(a, uint64(l0+520)))
	gP = *(*int64)(unsafe.Add(a, uint64(l0+528)))
	gQ = *(*int64)(unsafe.Add(a, uint64(l0+512)))
	*(*int64)(unsafe.Add(a, uint64(c+288))) = gQ
	*(*int64)(unsafe.Add(a, uint64(c)+272)) = gP
	*(*int64)(unsafe.Add(a, uint64(c)+280)) = gO
	d2 = c + 272
	gR = m.G0
	d3 = 16
	as = gR - d3
	m.G0 = as
	if guarded && uint64(as) >= m.MaxMem || !guarded && uint64(as)|(m.MemSize.Load()-uint64(as+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(as)+8)) = d2
	m.StepsLeft = b - 1
	Fn1592(m, 348290, d2)
	a = m.M
	b = m.StepsLeft
	m.G0 = as + d3
	if !guarded && uint64(l0+600)|(m.MemSize.Load()-uint64(l0+600+8)) >= 1<<48 {
		panic(oob{})
	}
	ck = *(*int64)(unsafe.Add(a, uint64(l0+600)))
	if guarded && uint64(ck+120) >= m.MaxMem || !guarded && uint64(ck+120)|(m.MemSize.Load()-uint64(ck+120+8)) >= 1<<48 {
		panic(oob{})
	}
	gS = *(*int64)(unsafe.Add(a, uint64(ck+120)))
	*(*int64)(unsafe.Add(a, uint64(c)+256)) = gS
	d4 = c + 256
	gT = m.G0
	d5 = 16
	at = gT - d5
	m.G0 = at
	if guarded && uint64(at) >= m.MaxMem || !guarded && uint64(at)|(m.MemSize.Load()-uint64(at+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(at)+8)) = d4
	m.StepsLeft = b - 1
	Fn1592(m, 348321, d4)
	a = m.M
	b = m.StepsLeft
	m.G0 = at + d5
	bb = l0 + 227
	if guarded && uint64(bb) >= m.MaxMem || !guarded && uint64(bb)|(m.MemSize.Load()-uint64(bb+1)) >= 1<<48 {
		panic(oob{})
	}
	jH = int32(*(*uint8)(unsafe.Add(a, uint64(bb))))
	if guarded && uint64(l0+226) >= m.MaxMem || !guarded && uint64(l0+226)|(m.MemSize.Load()-uint64(l0+226+1)) >= 1<<48 {
		panic(oob{})
	}
	jI = int32(*(*int8)(unsafe.Add(a, uint64(l0+226))))
	bc = 224
	if guarded && uint64(l0+bc) >= m.MaxMem || !guarded && uint64(l0+bc)|(m.MemSize.Load()-uint64(l0+bc+2)) >= 1<<48 {
		panic(oob{})
	}
	jJ = int32(*(*uint16)(unsafe.Add(a, uint64(l0+bc))))
	jK = int32(*(*uint8)(unsafe.Add(a, uint64(l0+228))))
	jL = int32(*(*uint8)(unsafe.Add(a, uint64(l0+229))))
	jM = int32(*(*uint8)(unsafe.Add(a, uint64(l0+230))))
	jN = int32(*(*uint8)(unsafe.Add(a, uint64(l0+231))))
	*(*int32)(unsafe.Add(a, uint64(c+248))) = jN
	*(*int32)(unsafe.Add(a, uint64(c+244))) = jM
	*(*int32)(unsafe.Add(a, uint64(c+240))) = jL
	*(*int32)(unsafe.Add(a, uint64(c)+236)) = jK
	*(*int32)(unsafe.Add(a, uint64(c)+232)) = jJ
	*(*int32)(unsafe.Add(a, uint64(c)+228)) = jI
	*(*int32)(unsafe.Add(a, uint64(c)+224)) = jH
	d6 = c + bc
	gU = m.G0
	d7 = 16
	au = gU - d7
	m.G0 = au
	if guarded && uint64(au) >= m.MaxMem || !guarded && uint64(au)|(m.MemSize.Load()-uint64(au+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(au)+8)) = d6
	m.StepsLeft = b - 1
	Fn1592(m, 348341, d6)
	a = m.M
	b = m.StepsLeft
	m.G0 = au + d7
	jO = int32(*(*uint8)(unsafe.Add(a, uint64(bb))))
	bd = 208
	if guarded && uint64(l0+bd) >= m.MaxMem || !guarded && uint64(l0+bd)|(m.MemSize.Load()-uint64(l0+bd+8)) >= 1<<48 {
		panic(oob{})
	}
	gV = *(*int64)(unsafe.Add(a, uint64(l0+bd)))
	gW = *(*int64)(unsafe.Add(a, uint64(l0+216)))
	*(*int64)(unsafe.Add(a, uint64(c+bd))) = gW
	*(*int64)(unsafe.Add(a, uint64(c)+200)) = gV
	*(*int32)(unsafe.Add(a, uint64(c)+192)) = jO
	d8 = c + 192
	gX = m.G0
	d9 = 16
	av = gX - d9
	m.G0 = av
	if guarded && uint64(av) >= m.MaxMem || !guarded && uint64(av)|(m.MemSize.Load()-uint64(av+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(av)+8)) = d8
	m.StepsLeft = b - 1
	Fn1592(m, 348388, d8)
	a = m.M
	b = m.StepsLeft
	m.G0 = av + d9
	aw = l0 + 192
	if guarded && uint64(aw) >= m.MaxMem || !guarded && uint64(aw)|(m.MemSize.Load()-uint64(aw+8)) >= 1<<48 {
		panic(oob{})
	}
	ea = *(*int64)(unsafe.Add(a, uint64(aw)))
	if ea != aw {
		goto bJ
	}
bK:
	ee = l0 + 323
	jT = int32(*(*uint8)(unsafe.Add(a, uint64(ee))))
	jU = int32(*(*int8)(unsafe.Add(a, uint64(l0+322))))
	jV = int32(*(*uint16)(unsafe.Add(a, uint64(l0+320))))
	jW = int32(*(*uint8)(unsafe.Add(a, uint64(l0+324))))
	jX = int32(*(*uint8)(unsafe.Add(a, uint64(l0+325))))
	jY = int32(*(*uint8)(unsafe.Add(a, uint64(l0+326))))
	jZ = int32(*(*uint8)(unsafe.Add(a, uint64(l0+327))))
	*(*int32)(unsafe.Add(a, uint64(c+120))) = jZ
	*(*int32)(unsafe.Add(a, uint64(c+116))) = jY
	*(*int32)(unsafe.Add(a, uint64(c+112))) = jX
	*(*int32)(unsafe.Add(a, uint64(c)+108)) = jW
	*(*int32)(unsafe.Add(a, uint64(c)+104)) = jV
	*(*int32)(unsafe.Add(a, uint64(c)+100)) = jU
	*(*int32)(unsafe.Add(a, uint64(c)+96)) = jT
	ef = c + 96
	g3 = m.G0
	eg = 16
	ay = g3 - eg
	m.G0 = ay
	if guarded && uint64(ay) >= m.MaxMem || !guarded && uint64(ay)|(m.MemSize.Load()-uint64(ay+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ay)+8)) = ef
	m.StepsLeft = b - 1
	Fn1592(m, 348341, ef)
	a = m.M
	b = m.StepsLeft
	m.G0 = ay + eg
	j0 = int32(*(*uint8)(unsafe.Add(a, uint64(ee))))
	g4 = *(*int64)(unsafe.Add(a, uint64(l0+304)))
	g5 = *(*int64)(unsafe.Add(a, uint64(l0+312)))
	*(*int64)(unsafe.Add(a, uint64(c+80))) = g5
	*(*int64)(unsafe.Add(a, uint64(c)+72)) = g4
	*(*int32)(unsafe.Add(a, uint64(c)+64)) = j0
	eh = c - -64
	g6 = m.G0
	ei = 16
	az = g6 - ei
	m.G0 = az
	if guarded && uint64(az) >= m.MaxMem || !guarded && uint64(az)|(m.MemSize.Load()-uint64(az+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(az)+8)) = eh
	m.StepsLeft = b - 1
	Fn1592(m, 348388, eh)
	a = m.M
	b = m.StepsLeft
	m.G0 = az + ei
	cZ = l0 + 288
	ej = *(*int64)(unsafe.Add(a, uint64(cZ)))
	if ej != cZ {
		goto bL
	}
bM:
	m.G0 = c + 368
	L = G
	goto b
bH:
	jD = 1
	*(*uint8)(unsafe.Add(a, _consts[70])) = uint8(jD)
	dV = 0
	m.StepsLeft = b - 1
	Fn427(m, 347992, 121, dV, dV)
	a = m.M
	b = m.StepsLeft
	goto bI
bJ:
	h = ea
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(h+94) >= m.MaxMem || !guarded && uint64(h+94)|(m.MemSize.Load()-uint64(h+94+1)) >= 1<<48 {
		panic(oob{})
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint64(h+94))))
	if guarded && uint64(h+86) >= m.MaxMem || !guarded && uint64(h+86)|(m.MemSize.Load()-uint64(h+86+2)) >= 1<<48 {
		panic(oob{})
	}
	jQ = int32(*(*uint16)(unsafe.Add(a, uint64(h+86))))
	jR = int32(*(*int8)(unsafe.Add(a, uint64(h+93))))
	if guarded && uint64(h+56) >= m.MaxMem || !guarded && uint64(h+56)|(m.MemSize.Load()-uint64(h+56+8)) >= 1<<48 {
		panic(oob{})
	}
	gY = *(*int64)(unsafe.Add(a, uint64(h+56)))
	gZ = *(*int64)(unsafe.Add(a, uint64(h+72)))
	if guarded && uint64(h - -64) >= m.MaxMem || !guarded && uint64(h - -64)|(m.MemSize.Load()-uint64(h - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	g0 = *(*int64)(unsafe.Add(a, uint64(h - -64)))
	jS = *(*int32)(unsafe.Add(a, uint64(h+80)))
	if !guarded && uint64(h+96)|(m.MemSize.Load()-uint64(h+96+8)) >= 1<<48 {
		panic(oob{})
	}
	g1 = *(*int64)(unsafe.Add(a, uint64(h+96)))
	*(*int64)(unsafe.Add(a, uint64(c+176))) = g1
	*(*int32)(unsafe.Add(a, uint64(c+168))) = jS
	*(*int64)(unsafe.Add(a, uint64(c+160))) = g0
	*(*int64)(unsafe.Add(a, uint64(c+152))) = gZ
	*(*int64)(unsafe.Add(a, uint64(c+144))) = gY
	*(*int32)(unsafe.Add(a, uint64(c)+136)) = jR
	*(*int32)(unsafe.Add(a, uint64(c)+132)) = jQ
	*(*int32)(unsafe.Add(a, uint64(c)+128)) = jP
	eb = c + 128
	g2 = m.G0
	ec = 16
	ax = g2 - ec
	m.G0 = ax
	if guarded && uint64(ax) >= m.MaxMem || !guarded && uint64(ax)|(m.MemSize.Load()-uint64(ax+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ax)+8)) = eb
	m.StepsLeft = b - 1
	Fn1592(m, 348422, eb)
	a = m.M
	b = m.StepsLeft
	m.G0 = ax + ec
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	ed = *(*int64)(unsafe.Add(a, uint64(h)))
	if ed != aw {
		h = ed
		goto bN
	}
	goto bK
bL:
	i = ej
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(i+94) >= m.MaxMem || !guarded && uint64(i+94)|(m.MemSize.Load()-uint64(i+94+1)) >= 1<<48 {
		panic(oob{})
	}
	j1 = int32(*(*uint8)(unsafe.Add(a, uint64(i+94))))
	if guarded && uint64(i+86) >= m.MaxMem || !guarded && uint64(i+86)|(m.MemSize.Load()-uint64(i+86+2)) >= 1<<48 {
		panic(oob{})
	}
	j2 = int32(*(*uint16)(unsafe.Add(a, uint64(i+86))))
	j3 = int32(*(*int8)(unsafe.Add(a, uint64(i+93))))
	if guarded && uint64(i+56) >= m.MaxMem || !guarded && uint64(i+56)|(m.MemSize.Load()-uint64(i+56+8)) >= 1<<48 {
		panic(oob{})
	}
	g7 = *(*int64)(unsafe.Add(a, uint64(i+56)))
	g8 = *(*int64)(unsafe.Add(a, uint64(i+72)))
	if guarded && uint64(i - -64) >= m.MaxMem || !guarded && uint64(i - -64)|(m.MemSize.Load()-uint64(i - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	g9 = *(*int64)(unsafe.Add(a, uint64(i - -64)))
	j4 = *(*int32)(unsafe.Add(a, uint64(i+80)))
	if !guarded && uint64(i+96)|(m.MemSize.Load()-uint64(i+96+8)) >= 1<<48 {
		panic(oob{})
	}
	ha = *(*int64)(unsafe.Add(a, uint64(i+96)))
	*(*int64)(unsafe.Add(a, uint64(c+48))) = ha
	*(*int32)(unsafe.Add(a, uint64(c+40))) = j4
	*(*int64)(unsafe.Add(a, uint64(c+32))) = g9
	*(*int64)(unsafe.Add(a, uint64(c+24))) = g8
	*(*int64)(unsafe.Add(a, uint64(c+16))) = g7
	*(*int32)(unsafe.Add(a, uint64(c)+8)) = j3
	*(*int32)(unsafe.Add(a, uint64(c)+4)) = j2
	*(*int32)(unsafe.Add(a, uint64(c))) = j1
	hb = m.G0
	ek = 16
	aA = hb - ek
	m.G0 = aA
	if guarded && uint64(aA) >= m.MaxMem || !guarded && uint64(aA)|(m.MemSize.Load()-uint64(aA+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aA)+8)) = c
	m.StepsLeft = b - 1
	Fn1592(m, 348422, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = aA + ek
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
		panic(oob{})
	}
	el = *(*int64)(unsafe.Add(a, uint64(i)))
	if el != cZ {
		i = el
		goto bO
	}
	goto bM
bs:
	hc = m.G0
	q = hc - 32
	m.G0 = q
	be = *(*int64)(unsafe.Add(a, uint64(l0+520)))
	fP = int32(*(*uint8)(unsafe.Add(a, uint64(l0+401))))
	if uint32(fP) < 31 {
		goto bP
	}
	em = l0 + 352
	bf = *(*int64)(unsafe.Add(a, uint64(em)))
	if guarded && uint64(bf+288) >= m.MaxMem || !guarded && uint64(bf+288)|(m.MemSize.Load()-uint64(bf+288+8)) >= 1<<48 {
		panic(oob{})
	}
	af = *(*int64)(unsafe.Add(a, uint64(bf+288)))
	if af != 0 {
		goto bQ
	}
bR:
	aY = 0
	bg = af
bS:
	en = base.I64_extend_i32_u(aY)
	bh = bg + en<<3 + 8
	if guarded && uint64(bh) >= m.MaxMem || !guarded && uint64(bh)|(m.MemSize.Load()-uint64(bh+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, uint64(bh)))
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+8)) >= 1<<48 {
		panic(oob{})
	}
	he = *(*int64)(unsafe.Add(a, uint64(k)))
	if he&32768 != 0 {
		goto M
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[71]) {
		panic(oob{})
	}
	j6 = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if j6 != 0 {
		goto M
	}
	j7 = 1
	*(*uint8)(unsafe.Add(a, _consts[72])) = uint8(j7)
	if !guarded && uint64(k+32)|(m.MemSize.Load()-uint64(k+32+8)) >= 1<<48 {
		panic(oob{})
	}
	hf = *(*int64)(unsafe.Add(a, uint64(k+32)))
	j8 = *(*int32)(unsafe.Add(a, uint64(l0+560)))
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+20)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(q)+16)) = j8
	if !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(q)+24)) = hf
	m.StepsLeft = b - 1
	Fn427(m, 347728, 195, 347752, q+16)
	a = m.M
	b = m.StepsLeft
M:
	if !guarded && uint64(k+32)|(m.MemSize.Load()-uint64(k+32+8)) >= 1<<48 {
		panic(oob{})
	}
	hg = *(*int64)(unsafe.Add(a, uint64(k+32)))
	hh = *(*int64)(unsafe.Add(a, uint64(k)))
	if hh&64 != 0 {
		goto bT
	}
	eo = 0
bU:
	cl = hg<<12 + int64(4096)<<(uint(eo)%64)
	ep = *(*int64)(unsafe.Add(a, uint64(l0+496)))
	if uint64(cl) < uint64(ep) {
		goto bV
	}
	c0 = ep
bW:
	if uint64(be) < uint64(c0) {
		cn = bg
		cQ = aY
		goto l
	}
	hj = m.G0
	N = hj - 16
	m.G0 = N
	hk = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(k))), base.Ui64(int64(-32769))))
	if guarded && uint64(N) >= m.MaxMem || !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(N)+8)) = 15
	*(*int64)(unsafe.Add(a, uint64(N))) = k
	eq = int64(uint64(k*7046029254386353131)>>56) * 24
	c1 = eq + 1165952
	m.StepsLeft = b - 1
	hl = Fn1533(m, c1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1406(m, c1, N)
	a = m.M
	b = m.StepsLeft
	bi = eq + 1165960
	if guarded && uint64(bi) >= m.MaxMem || !guarded && uint64(bi)|(m.MemSize.Load()-uint64(bi+8)) >= 1<<48 {
		panic(oob{})
	}
	hm = *(*int64)(unsafe.Add(a, uint64(bi)))
	if hm != bi {
		goto bX
	}
bY:
	hn = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(k))), base.Ui64(int64(-129))))
bZ:
	m.StepsLeft = b - 1
	Fn1536(m, c1, hl)
	a = m.M
	b = m.StepsLeft
	fQ = 1
	if !guarded && uint64(k+52)|(m.MemSize.Load()-uint64(k+52+4)) >= 1<<48 {
		panic(oob{})
	}
	ka = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(k+52))), base.Ui32(fQ)))
	if ka == fQ {
		goto b0
	}
b1:
	m.G0 = N + 16
	*(*int64)(unsafe.Add(a, uint64(l0+528))) = cl
	ho = 0
	*(*int64)(unsafe.Add(a, uint64(bh))) = ho
	ag = bg + base.I64_extend_i32_u(int32(uint32(aY)>>6))<<3
	er = base.I64_rotl(int64(-2), en)
	if guarded && uint64(ag+304) >= m.MaxMem || !guarded && uint64(ag+304)|(m.MemSize.Load()-uint64(ag+304+8)) >= 1<<48 {
		panic(oob{})
	}
	hp = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(ag+304))), base.Ui64(er)))
	if !guarded && uint64(ag+312)|(m.MemSize.Load()-uint64(ag+312+8)) >= 1<<48 {
		panic(oob{})
	}
	hq = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(ag+312))), base.Ui64(er)))
	if uint32(aY) < 30 {
		goto b2
	}
	es = l0 + 352
	bj = *(*int64)(unsafe.Add(a, uint64(es)))
	if guarded && uint64(bj+288) >= m.MaxMem || !guarded && uint64(bj+288)|(m.MemSize.Load()-uint64(bj+288+8)) >= 1<<48 {
		panic(oob{})
	}
	U = *(*int64)(unsafe.Add(a, uint64(bj+288)))
	if U != 0 {
		goto b3
	}
b4:
	if U == 0 {
		goto b5
	}
	c2 = U
	dt = 0
b6:
	if uint64(be) <= uint64(cl) {
		cn = c2
		cQ = dt
		goto l
	}
	C = c2
	b6 = dt
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = base.I64_extend_i32_u(b6)
	bk = C + et<<3 + 8
	if guarded && uint64(bk) >= m.MaxMem || !guarded && uint64(bk)|(m.MemSize.Load()-uint64(bk+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, uint64(bk)))
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+8)) >= 1<<48 {
		panic(oob{})
	}
	hr = *(*int64)(unsafe.Add(a, uint64(l)))
	if hr&32768 != 0 {
		goto N
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[71]) {
		panic(oob{})
	}
	kb = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if kb != 0 {
		goto N
	}
	kc = 1
	*(*uint8)(unsafe.Add(a, _consts[72])) = uint8(kc)
	if !guarded && uint64(l+32)|(m.MemSize.Load()-uint64(l+32+8)) >= 1<<48 {
		panic(oob{})
	}
	hs = *(*int64)(unsafe.Add(a, uint64(l+32)))
	kd = *(*int32)(unsafe.Add(a, uint64(l0+560)))
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(q))) = kd
	if !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(q)+8)) = hs
	m.StepsLeft = b - 1
	Fn427(m, 347728, 195, 347752, q)
	a = m.M
	b = m.StepsLeft
N:
	if !guarded && uint64(l+32)|(m.MemSize.Load()-uint64(l+32+8)) >= 1<<48 {
		panic(oob{})
	}
	ht = *(*int64)(unsafe.Add(a, uint64(l+32)))
	hu = *(*int64)(unsafe.Add(a, uint64(l)))
	if hu&64 != 0 {
		goto b8
	}
	eu = 0
b9:
	cm = ht<<12 + int64(4096)<<(uint(eu)%64)
	ev = *(*int64)(unsafe.Add(a, uint64(l0+496)))
	if uint64(cm) < uint64(ev) {
		goto ca
	}
	ew = ev
cb:
	if uint64(be) < uint64(ew) {
		cn = C
		cQ = b6
		goto l
	}
	hw = m.G0
	O = hw - 16
	m.G0 = O
	hx = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(l))), base.Ui64(int64(-32769))))
	if guarded && uint64(O) >= m.MaxMem || !guarded && uint64(O)|(m.MemSize.Load()-uint64(O+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(O)+8)) = 15
	*(*int64)(unsafe.Add(a, uint64(O))) = l
	ex = int64(uint64(l*7046029254386353131)>>56) * 24
	c3 = ex + 1165952
	m.StepsLeft = b - 1
	hy = Fn1533(m, c3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1406(m, c3, O)
	a = m.M
	b = m.StepsLeft
	bl = ex + 1165960
	if guarded && uint64(bl) >= m.MaxMem || !guarded && uint64(bl)|(m.MemSize.Load()-uint64(bl+8)) >= 1<<48 {
		panic(oob{})
	}
	hz = *(*int64)(unsafe.Add(a, uint64(bl)))
	if hz != bl {
		goto cc
	}
cd:
	hA = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(l))), base.Ui64(int64(-129))))
ce:
	m.StepsLeft = b - 1
	Fn1536(m, c3, hy)
	a = m.M
	b = m.StepsLeft
	fR = 1
	if !guarded && uint64(l+52)|(m.MemSize.Load()-uint64(l+52+4)) >= 1<<48 {
		panic(oob{})
	}
	kf = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(l+52))), base.Ui32(fR)))
	if kf == fR {
		goto cf
	}
cg:
	m.G0 = O + 16
	*(*int64)(unsafe.Add(a, uint64(l0+528))) = cm
	hB = 0
	*(*int64)(unsafe.Add(a, uint64(bk))) = hB
	ey = base.I64_rotl(int64(-2), et)
	if guarded && uint64(C+304) >= m.MaxMem || !guarded && uint64(C+304)|(m.MemSize.Load()-uint64(C+304+8)) >= 1<<48 {
		panic(oob{})
	}
	hC = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(C+304))), base.Ui64(ey)))
	if !guarded && uint64(C+312)|(m.MemSize.Load()-uint64(C+312+8)) >= 1<<48 {
		panic(oob{})
	}
	hD = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(C+312))), base.Ui64(ey)))
	if uint32(b6) < 30 {
		goto ch
	}
	ez = l0 + 352
	bm = *(*int64)(unsafe.Add(a, uint64(ez)))
	if guarded && uint64(bm+288) >= m.MaxMem || !guarded && uint64(bm+288)|(m.MemSize.Load()-uint64(bm+288+8)) >= 1<<48 {
		panic(oob{})
	}
	V = *(*int64)(unsafe.Add(a, uint64(bm+288)))
	if V != 0 {
		goto ci
	}
cj:
	if V != 0 {
		c4 = V
		du = 0
		goto O
	}
b5:
	fS = 31
	fT = 1
ck:
	*(*uint8)(unsafe.Add(a, uint64(l0+401))) = uint8(fS)
	m.G0 = q + 32
	if fT != 0 {
		goto cl
	}
	fU = G
cm:
	L = fU
	goto b
bP:
	hd = *(*int64)(unsafe.Add(a, uint64(l0+352)))
	aY = fP
	bg = hd
	goto bS
bQ:
	if guarded && uint64(af+296) >= m.MaxMem || !guarded && uint64(af+296)|(m.MemSize.Load()-uint64(af+296+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(af+296))) = 0
	m.StepsLeft = b - 1
	Fn2754(m, bf, 12053448)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(em))) = af
	goto bR
l:
	*(*int64)(unsafe.Add(a, uint64(l0+352))) = cn
	fS = cQ
	fT = base.B2i32(uint64(c0) <= uint64(be))
	goto ck
bT:
	if guarded && uint64(k - -64) >= m.MaxMem || !guarded && uint64(k - -64)|(m.MemSize.Load()-uint64(k - -64 + 1)) >= 1<<48 {
		panic(oob{})
	}
	hi = int64(*(*uint8)(unsafe.Add(a, uint64(k - -64))))
	eo = hi
	goto bU
bV:
	c0 = cl
	goto bW
bX:
	j9 = *(*int32)(unsafe.Add(a, uint64(N)+12))
	if j9 != 0 {
		goto bZ
	}
	goto bY
b0:
	m.StepsLeft = b - 1
	Fn2824(m, k)
	a = m.M
	b = m.StepsLeft
	goto b1
b2:
	c2 = bg
	dt = aY + 1
	goto b6
b3:
	if guarded && uint64(U+296) >= m.MaxMem || !guarded && uint64(U+296)|(m.MemSize.Load()-uint64(U+296+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(U+296))) = 0
	m.StepsLeft = b - 1
	Fn2754(m, bj, 12053448)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(es))) = U
	goto b4
cn:
	cn = c4
	cQ = du
	goto l
b8:
	if guarded && uint64(l - -64) >= m.MaxMem || !guarded && uint64(l - -64)|(m.MemSize.Load()-uint64(l - -64 + 1)) >= 1<<48 {
		panic(oob{})
	}
	hv = int64(*(*uint8)(unsafe.Add(a, uint64(l - -64))))
	eu = hv
	goto b9
ca:
	ew = cm
	goto cb
cc:
	ke = *(*int32)(unsafe.Add(a, uint64(O)+12))
	if ke != 0 {
		goto ce
	}
	goto cd
cf:
	m.StepsLeft = b - 1
	Fn2824(m, l)
	a = m.M
	b = m.StepsLeft
	goto cg
O:
	if uint64(cm) < uint64(be) {
		C = c4
		b6 = du
		goto b7
	}
	goto cn
ch:
	c4 = C
	du = b6 + 1
	goto O
ci:
	if guarded && uint64(V+296) >= m.MaxMem || !guarded && uint64(V+296)|(m.MemSize.Load()-uint64(V+296+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(V+296))) = 0
	m.StepsLeft = b - 1
	Fn2754(m, bm, 12053448)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(ez))) = V
	goto cj
cl:
	fU = G | 4
	goto cm
bt:
	eA = l0 + 352
	bn = *(*int64)(unsafe.Add(a, uint64(eA)))
	if guarded && uint64(bn+288) >= m.MaxMem || !guarded && uint64(bn+288)|(m.MemSize.Load()-uint64(bn+288+8)) >= 1<<48 {
		panic(oob{})
	}
	W = *(*int64)(unsafe.Add(a, uint64(bn+288)))
	if W != 0 {
		goto co
	}
cp:
	if W == 0 {
		L = G
		goto b
	}
	bo = W
	aZ = 0
	goto bu
co:
	if guarded && uint64(W+296) >= m.MaxMem || !guarded && uint64(W+296)|(m.MemSize.Load()-uint64(W+296+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(W+296))) = 0
	m.StepsLeft = b - 1
	Fn2754(m, bn, 12053448)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(eA))) = W
	goto cp
bv:
	if guarded && uint64(d - -64) >= m.MaxMem || !guarded && uint64(d - -64)|(m.MemSize.Load()-uint64(d - -64 + 1)) >= 1<<48 {
		panic(oob{})
	}
	hI = int64(*(*uint8)(unsafe.Add(a, uint64(d - -64))))
	eD = hI
	goto bw
bx:
	eH = eF
	goto by
K:
	if co == 0 {
		an = b8
		goto c
	}
	if co == 854 {
		goto cq
	}
	hU = *(*int64)(unsafe.Add(a, uint64(d)))
	if hU&16 != 0 {
		an = b8
		goto c
	}
	dv = 1
	hV = *(*int64)(unsafe.Add(a, uint64(d)))
	if hV&16384 == 0 {
		an = dv
		goto c
	}
	hW = 0
	hX = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(d))), base.Ui64(int64(-16385))))
	*(*int64)(unsafe.Add(a, uint64(d+40))) = hW
	fY = 1
	if !guarded && uint64(d+52)|(m.MemSize.Load()-uint64(d+52+4)) >= 1<<48 {
		panic(oob{})
	}
	kp = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(d+52))), base.Ui32(fY)))
	if kp != fY {
		an = dv
		goto c
	}
	fZ = dv
cr:
	m.StepsLeft = b - 1
	Fn2824(m, d)
	a = m.M
	b = m.StepsLeft
	an = fZ
c:
	m.StepsLeft = b - 1
	Fn2712(m, d)
	a = m.M
	b = m.StepsLeft
	f0 = an
	goto bD
bz:
	*(*int64)(unsafe.Add(a, uint64(br))) = eJ
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn227(m, aB)
	a = m.M
	b = m.StepsLeft
	goto bC
cq:
	hR = *(*int64)(unsafe.Add(a, uint64(d)))
	if hR&16384 == 0 {
		an = b8
		goto c
	}
	hS = 0
	hT = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(d))), base.Ui64(int64(-16385))))
	*(*int64)(unsafe.Add(a, uint64(d+40))) = hS
	fX = 1
	if !guarded && uint64(d+52)|(m.MemSize.Load()-uint64(d+52+4)) >= 1<<48 {
		panic(oob{})
	}
	ko = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(d+52))), base.Ui32(fX)))
	if ko == fX {
		fZ = b8
		goto cr
	}
	an = b8
	goto c
bE:
	c7 = bo
	dw = aZ + 1
	goto C
bF:
	if guarded && uint64(X+296) >= m.MaxMem || !guarded && uint64(X+296)|(m.MemSize.Load()-uint64(X+296+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(X+296))) = 0
	m.StepsLeft = b - 1
	Fn2754(m, bs, 12053448)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(eM))) = X
	goto bG
cs:
	cs = da
	cR = dy
	cS = b7
	goto k
bf:
	if guarded && uint64(e - -64) >= m.MaxMem || !guarded && uint64(e - -64)|(m.MemSize.Load()-uint64(e - -64 + 1)) >= 1<<48 {
		panic(oob{})
	}
	h6 = int64(*(*uint8)(unsafe.Add(a, uint64(e - -64))))
	eP = h6
	goto bg
bh:
	eT = eR
	goto bi
F:
	if cq == 0 {
		ao = b9
		goto d
	}
	if cq == 854 {
		goto ct
	}
	ij = *(*int64)(unsafe.Add(a, uint64(e)))
	if ij&16 != 0 {
		ao = b9
		goto d
	}
	dx = 1
	ik = *(*int64)(unsafe.Add(a, uint64(e)))
	if ik&16384 == 0 {
		ao = dx
		goto d
	}
	il = 0
	im = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(e))), base.Ui64(int64(-16385))))
	*(*int64)(unsafe.Add(a, uint64(e+40))) = il
	f3 = 1
	if !guarded && uint64(e+52)|(m.MemSize.Load()-uint64(e+52+4)) >= 1<<48 {
		panic(oob{})
	}
	kB = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(e+52))), base.Ui32(f3)))
	if kB != f3 {
		ao = dx
		goto d
	}
	f4 = dx
cu:
	m.StepsLeft = b - 1
	Fn2824(m, e)
	a = m.M
	b = m.StepsLeft
	ao = f4
d:
	m.StepsLeft = b - 1
	Fn2712(m, e)
	a = m.M
	b = m.StepsLeft
	f5 = ao
	goto bn
bj:
	*(*int64)(unsafe.Add(a, uint64(bw))) = eV
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn227(m, aC)
	a = m.M
	b = m.StepsLeft
	goto bm
ct:
	ig = *(*int64)(unsafe.Add(a, uint64(e)))
	if ig&16384 == 0 {
		ao = b9
		goto d
	}
	ih = 0
	ii = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(e))), base.Ui64(int64(-16385))))
	*(*int64)(unsafe.Add(a, uint64(e+40))) = ih
	f2 = 1
	if !guarded && uint64(e+52)|(m.MemSize.Load()-uint64(e+52+4)) >= 1<<48 {
		panic(oob{})
	}
	kA = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(e+52))), base.Ui32(f2)))
	if kA == f2 {
		f4 = b9
		goto cu
	}
	ao = b9
	goto d
H:
	if uint64(eW) < uint64(ba) {
		bt = da
		a0 = dy
		goto be
	}
	goto cs
bo:
	da = bt
	dy = f6
	goto H
bp:
	if guarded && uint64(Y+296) >= m.MaxMem || !guarded && uint64(Y+296)|(m.MemSize.Load()-uint64(Y+296+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(Y+296))) = 0
	m.StepsLeft = b - 1
	Fn2754(m, bx, 12053448)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(eY))) = Y
	goto bq
aa:
	if L&4 != 0 {
		goto cv
	}
	if L&2 != 0 {
		goto m
	}
	goto aD
cv:
	if !guarded && uint64(ce)|(m.MemSize.Load()-uint64(ce+8)) >= 1<<48 {
		panic(oob{})
	}
	iq = *(*int64)(unsafe.Add(a, uint64(ce)))
	if iq&4 == 0 {
		goto m
	}
	ir = 0
	is = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(ce))), base.Ui64(int64(-5))))
	m.StepsLeft = b - 1
	kD = Fn1394(m, dF, 3, 1, ir)
	a = m.M
	b = m.StepsLeft
	goto m
ab:
	iv = m.G0
	t = iv - 48
	m.G0 = t
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(t)+24)) = 751
	*(*int64)(unsafe.Add(a, uint64(t)+8)) = 0
	e0 = t + 32
	if !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(t)+40)) = e0
	*(*int64)(unsafe.Add(a, uint64(t)+32)) = e0
	iw = m.G1
	*(*int64)(unsafe.Add(a, uint64(t)+16)) = iw
	aD = l0 + 192
	if guarded && uint64(aD) >= m.MaxMem || !guarded && uint64(aD)|(m.MemSize.Load()-uint64(aD+8)) >= 1<<48 {
		panic(oob{})
	}
	e1 = *(*int64)(unsafe.Add(a, uint64(aD)))
	if e1 != aD {
		goto cw
	}
cx:
	m.StepsLeft = b - 1
	Fn1390(m, l0+408, t+8)
	a = m.M
	b = m.StepsLeft
	m.G0 = t + 48
	goto ac
cw:
	e2 = l0 + 408
	aE = e1
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = aE + 96
	if guarded && uint64(aF) >= m.MaxMem || !guarded && uint64(aF)|(m.MemSize.Load()-uint64(aF+8)) >= 1<<48 {
		panic(oob{})
	}
	ix = *(*int64)(unsafe.Add(a, uint64(aF)))
	if ix&256 == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn1389(m, e2, t+8, 2)
	a = m.M
	b = m.StepsLeft
	iy = *(*int64)(unsafe.Add(a, uint64(aF)))
	if iy&256 == 0 {
		goto P
	}
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1085(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1389(m, e2, t+8, 2)
	a = m.M
	b = m.StepsLeft
	iz = *(*int64)(unsafe.Add(a, uint64(aF)))
	if iz&256 != 0 {
		goto cz
	}
P:
	if guarded && uint64(aE) >= m.MaxMem || !guarded && uint64(aE)|(m.MemSize.Load()-uint64(aE+8)) >= 1<<48 {
		panic(oob{})
	}
	e3 = *(*int64)(unsafe.Add(a, uint64(aE)))
	if e3 != aD {
		aE = e3
		goto cy
	}
	goto cx
ad:
	iA = m.G0
	u = iA - 48
	m.G0 = u
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(u)+24)) = 751
	*(*int64)(unsafe.Add(a, uint64(u)+8)) = 0
	e4 = u + 32
	if !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(u)+40)) = e4
	*(*int64)(unsafe.Add(a, uint64(u)+32)) = e4
	iB = m.G1
	*(*int64)(unsafe.Add(a, uint64(u)+16)) = iB
	db = l0 + 288
	e5 = *(*int64)(unsafe.Add(a, uint64(db)))
	if e5 != db {
		goto cA
	}
cB:
	m.StepsLeft = b - 1
	Fn1390(m, l0+408, u+8)
	a = m.M
	b = m.StepsLeft
	m.G0 = u + 48
	goto ae
cA:
	e6 = l0 + 408
	aG = e5
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = aG + 96
	if guarded && uint64(aH) >= m.MaxMem || !guarded && uint64(aH)|(m.MemSize.Load()-uint64(aH+8)) >= 1<<48 {
		panic(oob{})
	}
	iC = *(*int64)(unsafe.Add(a, uint64(aH)))
	if iC&256 == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn1389(m, e6, u+8, 2)
	a = m.M
	b = m.StepsLeft
	iD = *(*int64)(unsafe.Add(a, uint64(aH)))
	if iD&256 == 0 {
		goto Q
	}
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1085(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1389(m, e6, u+8, 2)
	a = m.M
	b = m.StepsLeft
	iE = *(*int64)(unsafe.Add(a, uint64(aH)))
	if iE&256 != 0 {
		goto cD
	}
Q:
	if guarded && uint64(aG) >= m.MaxMem || !guarded && uint64(aG)|(m.MemSize.Load()-uint64(aG+8)) >= 1<<48 {
		panic(oob{})
	}
	e7 = *(*int64)(unsafe.Add(a, uint64(aG)))
	if e7 != db {
		aG = e7
		goto cC
	}
	goto cB
ag:
	if dc == v {
		goto a
	}
	j = dc
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = j + 96
	if guarded && uint64(bz) >= m.MaxMem || !guarded && uint64(bz)|(m.MemSize.Load()-uint64(bz+8)) >= 1<<48 {
		panic(oob{})
	}
	dd = *(*int64)(unsafe.Add(a, uint64(bz)))
	if dd&1024 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint64(bz))) = dd & -1537
	if dd&512 != 0 {
		goto cF
	}
cG:
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	fd = *(*int64)(unsafe.Add(a, uint64(j)))
	if fd != v {
		j = fd
		goto cE
	}
	goto a
cF:
	bA = 0
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f)+40)) = bA
	*(*int64)(unsafe.Add(a, uint64(f)+32)) = bA
	*(*int64)(unsafe.Add(a, uint64(f)+24)) = bA
	*(*int64)(unsafe.Add(a, uint64(f)+16)) = bA
	*(*int64)(unsafe.Add(a, uint64(f)+8)) = bA
	w = j - 40
	fb = w + 56
	if guarded && uint64(w+80) >= m.MaxMem || !guarded && uint64(w+80)|(m.MemSize.Load()-uint64(w+80+8)) >= 1<<48 {
		panic(oob{})
	}
	cu = *(*int64)(unsafe.Add(a, uint64(w+80)))
	if !guarded && uint64(w+104)|(m.MemSize.Load()-uint64(w+104+8)) >= 1<<48 {
		panic(oob{})
	}
	iI = *(*int64)(unsafe.Add(a, uint64(w+104)))
	if !guarded && uint64(w+112)|(m.MemSize.Load()-uint64(w+112+8)) >= 1<<48 {
		panic(oob{})
	}
	iJ = *(*int64)(unsafe.Add(a, uint64(w+112)))
	aK = iI - iJ
	if uint64(aK) < uint64(cu) {
		goto cH
	}
	if uint64(aK) <= uint64(cu) {
		goto R
	}
	m.StepsLeft = b - 1
	Fn8702(m, fb, aK-cu)
	a = m.M
	b = m.StepsLeft
R:
	fc = w + 80
	iK = *(*int64)(unsafe.Add(a, uint64(fc)))
	if uint64(aK) < uint64(iK) {
		goto cI
	}
cJ:
	if guarded && uint64(j+48) >= m.MaxMem || !guarded && uint64(j+48)|(m.MemSize.Load()-uint64(j+48+8)) >= 1<<48 {
		panic(oob{})
	}
	iL = *(*int64)(unsafe.Add(a, uint64(j+48)))
	*(*int64)(unsafe.Add(a, uint64(f)+40)) = iL
	if guarded && uint64(j+40) >= m.MaxMem || !guarded && uint64(j+40)|(m.MemSize.Load()-uint64(j+40+8)) >= 1<<48 {
		panic(oob{})
	}
	iM = *(*int64)(unsafe.Add(a, uint64(j+40)))
	*(*int64)(unsafe.Add(a, uint64(f)+32)) = iM
	if guarded && uint64(j+32) >= m.MaxMem || !guarded && uint64(j+32)|(m.MemSize.Load()-uint64(j+32+8)) >= 1<<48 {
		panic(oob{})
	}
	iN = *(*int64)(unsafe.Add(a, uint64(j+32)))
	*(*int64)(unsafe.Add(a, uint64(f)+24)) = iN
	if guarded && uint64(j+24) >= m.MaxMem || !guarded && uint64(j+24)|(m.MemSize.Load()-uint64(j+24+8)) >= 1<<48 {
		panic(oob{})
	}
	iO = *(*int64)(unsafe.Add(a, uint64(j+24)))
	*(*int64)(unsafe.Add(a, uint64(f)+16)) = iO
	if guarded && uint64(j+16) >= m.MaxMem || !guarded && uint64(j+16)|(m.MemSize.Load()-uint64(j+16+8)) >= 1<<48 {
		panic(oob{})
	}
	iP = *(*int64)(unsafe.Add(a, uint64(j+16)))
	*(*int64)(unsafe.Add(a, uint64(f)+8)) = iP
	f8 = 1
	cv = w + 120
	if !guarded && uint64(cv)|(m.MemSize.Load()-uint64(cv+4)) >= 1<<48 {
		panic(oob{})
	}
	dz = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(cv))), base.Ui32(f8)))
	if dz == 0 {
		goto cK
	}
	if 0 <= dz+1|dz {
		goto cL
	}
	f9 = f8
cM:
	m.StepsLeft = b - 1
	Fn8760(m, cv, f9)
	a = m.M
	b = m.StepsLeft
cL:
	m.StepsLeft = b - 1
	Fn5947(m, r, w, f+8)
	a = m.M
	b = m.StepsLeft
	goto cG
cH:
	m.StepsLeft = b - 1
	Fn8698(m, fb, cu-aK)
	a = m.M
	b = m.StepsLeft
	goto R
cI:
	*(*int64)(unsafe.Add(a, uint64(fc))) = aK
	goto cJ
cK:
	f9 = 2
	goto cM
ai:
	E = s
	aj = z
	K = de
	goto e
ak:
	m.StepsLeft = b - 1
	Fn8698(m, fh, cA-aM)
	a = m.M
	b = m.StepsLeft
	goto u
al:
	*(*int64)(unsafe.Add(a, uint64(fi))) = aM
	goto am
ao:
	di = aN
	goto ap
aq:
	m.StepsLeft = b - 1
	i9 = Fn5900(m, f+8, di, base.I64_extend_i32_u(ga))
	a = m.M
	b = m.StepsLeft
	cC = i9
	goto ar
as:
	gc = 2
	goto au
av:
	if aQ == E {
		goto g
	}
	bH = aQ
	bI = bF
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = bH + 40
	if aS == v {
		goto g
	}
	if guarded && uint64(bI) >= m.MaxMem || !guarded && uint64(bI)|(m.MemSize.Load()-uint64(bI+8)) >= 1<<48 {
		panic(oob{})
	}
	fm = *(*int64)(unsafe.Add(a, uint64(bI)))
	m.StepsLeft = b - 1
	Fn1532(m, aI)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(aS) >= m.MaxMem || !guarded && uint64(aS)|(m.MemSize.Load()-uint64(aS+8)) >= 1<<48 {
		panic(oob{})
	}
	bJ = *(*int64)(unsafe.Add(a, uint64(aS)))
	cE = bH + 48
	if !guarded && uint64(cE)|(m.MemSize.Load()-uint64(cE+8)) >= 1<<48 {
		panic(oob{})
	}
	bK = *(*int64)(unsafe.Add(a, uint64(cE)))
	if guarded && uint64(bJ+8) >= m.MaxMem || !guarded && uint64(bJ+8)|(m.MemSize.Load()-uint64(bJ+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bJ+8))) = bK
	if guarded && uint64(bK) >= m.MaxMem || !guarded && uint64(bK)|(m.MemSize.Load()-uint64(bK+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bK))) = bJ
	*(*int64)(unsafe.Add(a, uint64(cE))) = 290
	*(*int64)(unsafe.Add(a, uint64(aS))) = 256
	ja = 0
	kK = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(aI)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[64]) {
		panic(oob{})
	}
	kL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if kL != 0 {
		goto cO
	}
cP:
	m.StepsLeft = b - 1
	Fn5924(m, bH)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(bH == E) == 0 {
		bH = fm - 40
		bI = fm
		goto cN
	}
	goto g
cO:
	m.StepsLeft = b - 1
	Fn227(m, aI)
	a = m.M
	b = m.StepsLeft
	goto cP
ax:
	m.StepsLeft = b - 1
	Fn227(m, aI)
	a = m.M
	b = m.StepsLeft
	goto ay
az:
	fo = int64(*(*uint32)(unsafe.Add(a, uint64(l0+568))))
	if uint64(ak) < uint64(fo) {
		goto cQ
	}
	fp = fo
cR:
	*(*int64)(unsafe.Add(a, uint64(D))) = fp
	goto n
cQ:
	fp = ak
	goto cR
aA:
	cF = ak
	goto aB
aC:
	cG = n + 136
	if !guarded && uint64(cG)|(m.MemSize.Load()-uint64(cG+8)) >= 1<<48 {
		panic(oob{})
	}
	je = *(*int64)(unsafe.Add(a, uint64(cG)))
	*(*int64)(unsafe.Add(a, uint64(cG))) = je | 64
	m.StepsLeft = b - 1
	Fn5947(m, r, n, f+8)
	a = m.M
	b = m.StepsLeft
	goto g
aE:
	gg = 0
	if base.B2i32(gf == gg)&base.B2i32(gg <= dD-dC) != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn8760(m, F, 3)
	a = m.M
	b = m.StepsLeft
	goto h
aF:
	aW = fu
	cU = 0
	goto w
aG:
	aW = fu
	cU = 0
	goto w
aH:
	fv = dl
	goto aI
x:
	if cU == 0 {
		goto aN
	}
	fy = aW
	goto aM
aK:
	fx = dn
	goto aL
aO:
	jk = 0
	jl = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(fA))), base.Ui64(int64(-2))))
	m.StepsLeft = b - 1
	kZ = Fn1394(m, dF, 3, 1, jk)
	a = m.M
	b = m.StepsLeft
	goto aP
aQ:
	if guarded && uint64(B+592) >= m.MaxMem || !guarded && uint64(B+592)|(m.MemSize.Load()-uint64(B+592+8)) >= 1<<48 {
		panic(oob{})
	}
	jm = *(*int64)(unsafe.Add(a, uint64(B+592)))
	if jm&4 != 0 {
		goto S
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[73]) {
		panic(oob{})
	}
	k1 = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if k1 != 0 {
		goto S
	}
	k2 = 1
	*(*uint8)(unsafe.Add(a, _consts[74])) = uint8(k2)
	fB = 0
	m.StepsLeft = b - 1
	Fn427(m, 347084, 282, fB, fB)
	a = m.M
	b = m.StepsLeft
S:
	do = B + 584
	m.StepsLeft = b - 1
	Fn1532(m, do)
	a = m.M
	b = m.StepsLeft
	bN = B + 552
	if guarded && uint64(bN) >= m.MaxMem || !guarded && uint64(bN)|(m.MemSize.Load()-uint64(bN+8)) >= 1<<48 {
		panic(oob{})
	}
	S = *(*int64)(unsafe.Add(a, uint64(bN)))
	if S == bN {
		goto T
	}
	if S == 0 {
		goto T
	}
	if guarded && uint64(S) >= m.MaxMem || !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+8)) >= 1<<48 {
		panic(oob{})
	}
	bO = *(*int64)(unsafe.Add(a, uint64(S)))
	bP = 8
	cI = S + bP
	if !guarded && uint64(cI)|(m.MemSize.Load()-uint64(cI+8)) >= 1<<48 {
		panic(oob{})
	}
	bQ = *(*int64)(unsafe.Add(a, uint64(cI)))
	if guarded && uint64(bO+bP) >= m.MaxMem || !guarded && uint64(bO+bP)|(m.MemSize.Load()-uint64(bO+bP+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bO+bP))) = bQ
	if guarded && uint64(bQ) >= m.MaxMem || !guarded && uint64(bQ)|(m.MemSize.Load()-uint64(bQ+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bQ))) = bO
	*(*int64)(unsafe.Add(a, uint64(cI))) = 290
	*(*int64)(unsafe.Add(a, uint64(S))) = 256
	cJ = S + 16
	if !guarded && uint64(cJ)|(m.MemSize.Load()-uint64(cJ+8)) >= 1<<48 {
		panic(oob{})
	}
	dp = *(*int64)(unsafe.Add(a, uint64(cJ)))
	jn = 0
	*(*int64)(unsafe.Add(a, uint64(cJ))) = jn
	m.StepsLeft = b - 1
	Fn1059(m, dp)
	a = m.M
	b = m.StepsLeft
	bR = dp + 40
	gj = 1
	if guarded && uint64(bR) >= m.MaxMem || !guarded && uint64(bR)|(m.MemSize.Load()-uint64(bR+4)) >= 1<<48 {
		panic(oob{})
	}
	gk = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(bR))), base.Ui32(gj)))
	if gk != gj {
		goto cS
	}
	m.StepsLeft = b - 1
	Fn1759(m, dp+2184, 666)
	a = m.M
	b = m.StepsLeft
r:
	jp = 0
	k3 = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(do)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[64]) {
		panic(oob{})
	}
	k4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if k4 != 0 {
		goto cT
	}
cU:
	goto aR
T:
	jo = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(B+592))), base.Ui64(int64(-5))))
	goto r
cS:
	if 0 < gk {
		goto r
	}
	m.StepsLeft = b - 1
	Fn8760(m, bR, 3)
	a = m.M
	b = m.StepsLeft
	goto r
cT:
	m.StepsLeft = b - 1
	Fn227(m, do)
	a = m.M
	b = m.StepsLeft
	goto cU
aS:
	bT = fC + 8
	if guarded && uint64(bT) >= m.MaxMem || !guarded && uint64(bT)|(m.MemSize.Load()-uint64(bT+8)) >= 1<<48 {
		panic(oob{})
	}
	jq = *(*int64)(unsafe.Add(a, uint64(bT)))
	fD = *(*int64)(unsafe.Add(a, uint64(l0+472)))
	fE = *(*int64)(unsafe.Add(a, uint64(l0+464)))
	if uint64(fD) < uint64(fE) {
		goto cV
	}
	dq = fE
cW:
	*(*int64)(unsafe.Add(a, uint64(bT))) = jq + dq
	bU = *(*int64)(unsafe.Add(a, uint64(bS)))
	if guarded && uint64(bU+16) >= m.MaxMem || !guarded && uint64(bU+16)|(m.MemSize.Load()-uint64(bU+16+8)) >= 1<<48 {
		panic(oob{})
	}
	fF = *(*int64)(unsafe.Add(a, uint64(bU+16)))
	if fF != 0 {
		goto cX
	}
cY:
	*(*int64)(unsafe.Add(a, uint64(l0+80))) = 245
	goto aT
cV:
	dq = fD
	goto cW
cX:
	fG = *(*int64)(unsafe.Add(a, uint64(l0+488)))
	if fG == 0 {
		goto cZ
	}
	fH = fG
c0:
	m.StepsLeft = b - 1
	m.T0[fF].(func(*base.Module, int64, int64))(m, bU, fH)
	a = m.M
	b = m.StepsLeft
	goto cY
cZ:
	fH = dq
	goto c0
aU:
	Z = fI
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(Z) >= m.MaxMem || !guarded && uint64(Z)|(m.MemSize.Load()-uint64(Z+8)) >= 1<<48 {
		panic(oob{})
	}
	bV = *(*int64)(unsafe.Add(a, uint64(Z)))
	bW = 8
	cL = Z + bW
	if !guarded && uint64(cL)|(m.MemSize.Load()-uint64(cL+8)) >= 1<<48 {
		panic(oob{})
	}
	bX = *(*int64)(unsafe.Add(a, uint64(cL)))
	if guarded && uint64(bV+bW) >= m.MaxMem || !guarded && uint64(bV+bW)|(m.MemSize.Load()-uint64(bV+bW+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bV+bW))) = bX
	if guarded && uint64(bX) >= m.MaxMem || !guarded && uint64(bX)|(m.MemSize.Load()-uint64(bX+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bX))) = bV
	*(*int64)(unsafe.Add(a, uint64(cL))) = 290
	*(*int64)(unsafe.Add(a, uint64(Z))) = 256
	m.StepsLeft = b - 1
	Fn5924(m, Z-40)
	a = m.M
	b = m.StepsLeft
	fJ = *(*int64)(unsafe.Add(a, uint64(cK)))
	if fJ != cK {
		Z = fJ
		goto c1
	}
	goto aV
aW:
	aa = fK
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(aa) >= m.MaxMem || !guarded && uint64(aa)|(m.MemSize.Load()-uint64(aa+8)) >= 1<<48 {
		panic(oob{})
	}
	bY = *(*int64)(unsafe.Add(a, uint64(aa)))
	bZ = 8
	cN = aa + bZ
	if !guarded && uint64(cN)|(m.MemSize.Load()-uint64(cN+8)) >= 1<<48 {
		panic(oob{})
	}
	b0 = *(*int64)(unsafe.Add(a, uint64(cN)))
	if guarded && uint64(bY+bZ) >= m.MaxMem || !guarded && uint64(bY+bZ)|(m.MemSize.Load()-uint64(bY+bZ+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bY+bZ))) = b0
	if guarded && uint64(b0) >= m.MaxMem || !guarded && uint64(b0)|(m.MemSize.Load()-uint64(b0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b0))) = bY
	*(*int64)(unsafe.Add(a, uint64(cN))) = 290
	*(*int64)(unsafe.Add(a, uint64(aa))) = 256
	m.StepsLeft = b - 1
	Fn5924(m, aa-40)
	a = m.M
	b = m.StepsLeft
	fL = *(*int64)(unsafe.Add(a, uint64(cM)))
	if fL != cM {
		aa = fL
		goto c2
	}
	goto y
	goto y
}
func Fn6147(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a1, e, q, r, K, a2, ar, z, a3, a4, a5, f, as, L, p, N int64
	var A, at, a6, O, a7, d, B, ag, k, a8, au, P, a9, ba, av, bb int64
	var Q, R, i, bc, bd, aw, be, ax, S, g, j, ay, C, bf, bg, bh int64
	var ah, D, ai, s, T, c, bi, bj, bk, bl, bm, az, bn, bo, bp, bq int64
	var br, bs, E, bt, U, bu, bv, aA, bw, F, t, V, o, bx, u, W int64
	var by, aB, X, Y, bz, aC, aD, bA, bB, bC, bD, Z, aE, bE, G, bF int64
	var H, aj, aF, aa, ab, bG, bH, aG, bI, ak, aH, aI, ac, aJ, v, ad int64
	var ae, bJ, aK, al, am, bK, l, bL, h, bM, aL, bN, bO, bP, bQ, bR int64
	var bS, bT, bU, aM, bV, n, bW, bX, bY, bZ, b0, b1, aN, b2, I, b3 int64
	var b4, b5, b6, af int64
	var an, w, aO, aP, b7, b8, J, aQ, aR, b9, ao, x, aS, ca, cb, aT int32
	var aU, cc, cd, ce, cf, cg, ap, aV, aq, ch, ci, cj, ck, cl, cm, cn int32
	var co, aW, aX, cp, cq, aY, cr, aZ, cs, ct, a0, cu, cv, cw, y int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = bk, br, bC, bD, bS, bU, bZ, b1, ci, ck, cl, cn, cu, cw
	a1 = m.G0
	e = a1 - 80
	m.G0 = e
	if guarded && uint64(l3) >= m.MaxMem || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 0
	an = -117
	if uint64(l1) < 2 {
		y = an
		goto a
	}
	q = 0
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+80)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+72)) = q
	*(*int64)(unsafe.Add(a, uint64(e)+64)) = q
	*(*int64)(unsafe.Add(a, uint64(e)+56)) = q
	*(*int64)(unsafe.Add(a, uint64(e)+48)) = q
	*(*int64)(unsafe.Add(a, uint64(e)+40)) = q
	*(*int64)(unsafe.Add(a, uint64(e)+32)) = q
	*(*int64)(unsafe.Add(a, uint64(e)+24)) = q
	*(*int64)(unsafe.Add(a, uint64(e)+16)) = q
	if guarded && uint64(l0+912) >= m.MaxMem || !guarded && uint64(l0+912)|(m.MemSize.Load()-uint64(l0+912+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(a, uint64(l0+912)))
	if guarded && uint64(r+104) >= m.MaxMem || !guarded && uint64(r+104)|(m.MemSize.Load()-uint64(r+104+8)) >= 1<<48 {
		panic(oob{})
	}
	K = *(*int64)(unsafe.Add(a, uint64(r+104)))
	if guarded && uint64(K) >= m.MaxMem || !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+4)) >= 1<<48 {
		panic(oob{})
	}
	a2 = int64(*(*uint32)(unsafe.Add(a, uint64(K))))
	if uint64(a2) < uint64(l1) {
		y = an
		goto a
	}
	ar = l1 - 1
	z = 32
	if guarded && uint64(r+z) >= m.MaxMem || !guarded && uint64(r+z)|(m.MemSize.Load()-uint64(r+z+8)) >= 1<<48 {
		panic(oob{})
	}
	a3 = *(*int64)(unsafe.Add(a, uint64(r+z)))
	a4 = base.I64_div_u_s(ar, a3)
	w = base.I32_wrap_i64(a4)
	if !guarded && uint64(l3+16)|(m.MemSize.Load()-uint64(l3+16+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+16))) = w
	a5 = m.G0
	f = a5 - z
	m.G0 = f
	as = l0 + 912
	L = *(*int64)(unsafe.Add(a, uint64(as)))
	if guarded && uint64(L - -64) >= m.MaxMem || !guarded && uint64(L - -64)|(m.MemSize.Load()-uint64(L - -64 + 4)) >= 1<<48 {
		panic(oob{})
	}
	aO = *(*int32)(unsafe.Add(a, uint64(L - -64)))
	if uint32(aO) <= uint32(w) {
		goto o
	}
	p = *(*int64)(unsafe.Add(a, uint64(as)))
	if guarded && uint64(p+56) >= m.MaxMem || !guarded && uint64(p+56)|(m.MemSize.Load()-uint64(p+56+4)) >= 1<<48 {
		panic(oob{})
	}
	b7 = *(*int32)(unsafe.Add(a, uint64(p+56)))
	if !guarded && uint64(p+112)|(m.MemSize.Load()-uint64(p+112+8)) >= 1<<48 {
		panic(oob{})
	}
	N = *(*int64)(unsafe.Add(a, uint64(p+112)))
	if !guarded && uint64(p+176)|(m.MemSize.Load()-uint64(p+176+4)) >= 1<<48 {
		panic(oob{})
	}
	b8 = *(*int32)(unsafe.Add(a, uint64(p+176)))
	J = int32(uint32(w) >> (uint(b8) % 32))
	if guarded && uint64(N+base.I64_extend_i32_u(J)<<3) >= m.MaxMem || !guarded && uint64(N+base.I64_extend_i32_u(J)<<3)|(m.MemSize.Load()-uint64(N+base.I64_extend_i32_u(J)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int64)(unsafe.Add(a, uint64(N+base.I64_extend_i32_u(J)<<3)))
	at = 0
	aQ = (b7 - 1) & w
	if A == at {
		goto p
	}
	if guarded && uint64(A+40) >= m.MaxMem || !guarded && uint64(A+40)|(m.MemSize.Load()-uint64(A+40+8)) >= 1<<48 {
		panic(oob{})
	}
	a6 = *(*int64)(unsafe.Add(a, uint64(A+40)))
	O = *(*int64)(unsafe.Add(a, uint64(l0+912)))
	if guarded && uint64(O) >= m.MaxMem || !guarded && uint64(O)|(m.MemSize.Load()-uint64(O+8)) >= 1<<48 {
		panic(oob{})
	}
	a7 = *(*int64)(unsafe.Add(a, uint64(O)))
	d = a6 + a7*base.I64_extend_i32_u(aQ)
e:
	m.G0 = f + 32
	if d != 0 {
		goto q
	}
r:
	y = -5
a:
	m.G0 = e + 80
	m.StepsLeft = b
	return y
c:
	*(*int64)(unsafe.Add(a, uint64(l3))) = c
	y = 0
	goto a
o:
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(f)+20)) = aO
	*(*int32)(unsafe.Add(a, uint64(f)+16)) = w
	aP = 0
	m.StepsLeft = b - 1
	Fn6329(m, l0, 348675, 281, aP, aP, 348695, f+16)
	a = m.M
	b = m.StepsLeft
	d = 0
	goto e
p:
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(f)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint64(f)+4)) = J
	*(*int32)(unsafe.Add(a, uint64(f))) = w
	aR = 0
	m.StepsLeft = b - 1
	Fn6329(m, l0, 348675, 298, aR, aR, 348761, f)
	a = m.M
	b = m.StepsLeft
	d = at
	goto e
q:
	B = 8
	ag = l0 + 912
	k = *(*int64)(unsafe.Add(a, uint64(ag)))
	if guarded && uint64(k+180) >= m.MaxMem || !guarded && uint64(k+180)|(m.MemSize.Load()-uint64(k+180+4)) >= 1<<48 {
		panic(oob{})
	}
	b9 = *(*int32)(unsafe.Add(a, uint64(k+180)))
	if guarded && uint64(k+32) >= m.MaxMem || !guarded && uint64(k+32)|(m.MemSize.Load()-uint64(k+32+8)) >= 1<<48 {
		panic(oob{})
	}
	a8 = *(*int64)(unsafe.Add(a, uint64(k+32)))
	au = base.I64_rem_u_s(ar, a8)
	ao = base.I32_wrap_i64(au)
	if guarded && uint64(k+B) >= m.MaxMem || !guarded && uint64(k+B)|(m.MemSize.Load()-uint64(k+B+4)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int32)(unsafe.Add(a, uint64(k+B)))
	aS = base.I32_div_s(ao, x)
	*(*int64)(unsafe.Add(a, uint64(l3+B))) = base.I64_extend_i32_s(b9 * (ao - aS*x))
	P = *(*int64)(unsafe.Add(a, uint64(ag)))
	if guarded && uint64(P) >= m.MaxMem || !guarded && uint64(P)|(m.MemSize.Load()-uint64(P+8)) >= 1<<48 {
		panic(oob{})
	}
	a9 = *(*int64)(unsafe.Add(a, uint64(P)))
	if 64 <= uint64(a9) {
		goto s
	}
	av = 0
t:
	if guarded && uint64(d+8) >= m.MaxMem || !guarded && uint64(d+8)|(m.MemSize.Load()-uint64(d+8+4)) >= 1<<48 {
		panic(oob{})
	}
	bb = int64(*(*uint32)(unsafe.Add(a, uint64(d+8))))
	Q = av | bb
	R = *(*int64)(unsafe.Add(a, uint64(ag)))
	if guarded && uint64(R+104) >= m.MaxMem || !guarded && uint64(R+104)|(m.MemSize.Load()-uint64(R+104+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(a, uint64(R+104)))
	if guarded && uint64(i+20) >= m.MaxMem || !guarded && uint64(i+20)|(m.MemSize.Load()-uint64(i+20+4)) >= 1<<48 {
		panic(oob{})
	}
	bc = int64(*(*uint32)(unsafe.Add(a, uint64(i+20))))
	if uint64(bc) < uint64(Q) {
		goto u
	}
v:
	cb = *(*int32)(unsafe.Add(a, uint64(l3+16)))
	*(*int32)(unsafe.Add(a, uint64(e)+8)) = cb
	*(*int64)(unsafe.Add(a, uint64(e))) = Q
	ax = 361929
	aT = 4917
	aU = 0
	S = 0
	g = m.G0
	j = g + -64
	m.G0 = j
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+64)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(j)+56)) = S
	*(*int64)(unsafe.Add(a, uint64(j)+48)) = S
	*(*int64)(unsafe.Add(a, uint64(j)+40)) = S
	ay = *(*int64)(unsafe.Add(a, uint64(l0+912)))
	C = ay + 504
	if guarded && uint64(C) >= m.MaxMem || !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+8)) >= 1<<48 {
		panic(oob{})
	}
	bf = *(*int64)(unsafe.Add(a, uint64(C)))
	if bf&2 != S {
		goto f
	}
	bg = *(*int64)(unsafe.Add(a, uint64(C)))
	if bg&8 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	cc = Fn16370(m, ay+1504, 374824)
	a = m.M
	b = m.StepsLeft
	if cc != 0 {
		goto w
	}
x:
	ah = 0
	m.StepsLeft = b - 1
	Fn4963(m, l0, ah, 5, ah, ah, -117, 2080)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6330(m, l0, aU, aU, 0, 0, ax, aT)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = j - -64
	y = an
	goto a
y:
	if guarded && uint64(l0+240) >= m.MaxMem || !guarded && uint64(l0+240)|(m.MemSize.Load()-uint64(l0+240+8)) >= 1<<48 {
		panic(oob{})
	}
	D = *(*int64)(unsafe.Add(a, uint64(l0+240)))
	ai = Q + base.I64_extend_i32_s(aS)
	if guarded && uint64(l0 - -64) >= m.MaxMem || !guarded && uint64(l0 - -64)|(m.MemSize.Load()-uint64(l0 - -64 + 4)) >= 1<<48 {
		panic(oob{})
	}
	cd = *(*int32)(unsafe.Add(a, uint64(l0 - -64)))
	s = 56
	if guarded && uint64(D+s) >= m.MaxMem || !guarded && uint64(D+s)|(m.MemSize.Load()-uint64(D+s+8)) >= 1<<48 {
		panic(oob{})
	}
	T = *(*int64)(unsafe.Add(a, uint64(D+s)))
	if guarded && uint64(T+s) >= m.MaxMem || !guarded && uint64(T+s)|(m.MemSize.Load()-uint64(T+s+4)) >= 1<<48 {
		panic(oob{})
	}
	ce = *(*int32)(unsafe.Add(a, uint64(T+s)))
	m.StepsLeft = b - 1
	c = Fn5012(m, D, ai, cd, ce&-32905|32776)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto z
	}
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	bi = *(*int64)(unsafe.Add(a, uint64(c)))
	if bi&1024 == 0 {
		goto g
	}
	bj = *(*int64)(unsafe.Add(a, uint64(c)))
	if base.I32_wrap_i64(bj)&1 != 0 {
		goto g
	}
	bk = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(c))), base.Ui64(int64(1))))
g:
	bl = *(*int64)(unsafe.Add(a, uint64(c)))
	if base.I32_wrap_i64(bl)&1 != 0 {
		goto c
	}
	bm = *(*int64)(unsafe.Add(a, uint64(c)))
	if bm&4 == 0 {
		goto A
	}
B:
	m.StepsLeft = b - 1
	Fn4985(m, c)
	a = m.M
	b = m.StepsLeft
C:
	bp = *(*int64)(unsafe.Add(a, uint64(c)))
	if bp&1024 == 0 {
		goto h
	}
	bq = *(*int64)(unsafe.Add(a, uint64(c)))
	if base.I32_wrap_i64(bq)&1 != 0 {
		goto h
	}
	br = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(c))), base.Ui64(int64(1))))
h:
	bs = *(*int64)(unsafe.Add(a, uint64(c)))
	if base.I32_wrap_i64(bs)&1 != 0 {
		goto i
	}
	if l2 == 0 {
		goto b
	}
	E = l2 - 152
	if guarded && uint64(E) >= m.MaxMem || !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+8)) >= 1<<48 {
		panic(oob{})
	}
	bt = *(*int64)(unsafe.Add(a, uint64(E)))
	if bt&8589934592 != 0 {
		goto b
	}
	U = *(*int64)(unsafe.Add(a, uint64(l0+912)))
	if guarded && uint64(U) >= m.MaxMem || !guarded && uint64(U)|(m.MemSize.Load()-uint64(U+8)) >= 1<<48 {
		panic(oob{})
	}
	bu = *(*int64)(unsafe.Add(a, uint64(U)))
	if 64 <= uint64(bu) {
		goto D
	}
	aA = 0
E:
	if guarded && uint64(d+4) >= m.MaxMem || !guarded && uint64(d+4)|(m.MemSize.Load()-uint64(d+4+4)) >= 1<<48 {
		panic(oob{})
	}
	bw = int64(*(*uint32)(unsafe.Add(a, uint64(d+4))))
	F = *(*int64)(unsafe.Add(a, uint64(l0+240)))
	if guarded && uint64(l0 - -64) >= m.MaxMem || !guarded && uint64(l0 - -64)|(m.MemSize.Load()-uint64(l0 - -64 + 4)) >= 1<<48 {
		panic(oob{})
	}
	cf = *(*int32)(unsafe.Add(a, uint64(l0 - -64)))
	t = 56
	if guarded && uint64(F+t) >= m.MaxMem || !guarded && uint64(F+t)|(m.MemSize.Load()-uint64(F+t+8)) >= 1<<48 {
		panic(oob{})
	}
	V = *(*int64)(unsafe.Add(a, uint64(F+t)))
	if guarded && uint64(V+t) >= m.MaxMem || !guarded && uint64(V+t)|(m.MemSize.Load()-uint64(V+t+4)) >= 1<<48 {
		panic(oob{})
	}
	cg = *(*int32)(unsafe.Add(a, uint64(V+t)))
	m.StepsLeft = b - 1
	o = Fn5012(m, F, aA|bw, cf, cg&-32905|32776)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto b
	}
	if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+8)) >= 1<<48 {
		panic(oob{})
	}
	bx = *(*int64)(unsafe.Add(a, uint64(o)))
	if bx&1 == 0 {
		goto j
	}
	ap = ao & (0 - x)
	aV = ap + x
	if aV <= ap {
		goto j
	}
	u = base.I64_extend_i32_s(ap)
	aq = x
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u != base.I64_extend32_s(au) {
		goto G
	}
H:
	aB = u + 1
	if base.I64_extend_i32_s(aV) != aB {
		u = aB
		aq = aq - 1
		goto F
	}
	X = o + 88
	if !guarded && uint64(X)|(m.MemSize.Load()-uint64(X+4)) >= 1<<48 {
		panic(oob{})
	}
	ch = *(*int32)(unsafe.Add(a, uint64(X)))
	if ch != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn427(m, 290358, 1071, 290470, 0)
	a = m.M
	b = m.StepsLeft
k:
	bz = *(*int64)(unsafe.Add(a, uint64(l3+8)))
	if !guarded && uint64(c+40)|(m.MemSize.Load()-uint64(c+40+8)) >= 1<<48 {
		panic(oob{})
	}
	aC = *(*int64)(unsafe.Add(a, uint64(c+40)))
	aD = *(*int64)(unsafe.Add(a, uint64(c+32)))
	if aD != 0 {
		goto J
	}
K:
	bA = *(*int64)(unsafe.Add(a, uint64(E)))
	if bA&4294967296 == 0 {
		goto L
	}
M:
	bB = *(*int64)(unsafe.Add(a, uint64(c)))
	if base.I32_wrap_i64(bB)&1 != 0 {
		goto i
	}
	bC = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(c))), base.Ui64(int64(1))))
i:
	bD = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(c))), base.Ui64(int64(-5))))
	m.StepsLeft = b - 1
	Fn1395(m, c, 2)
	a = m.M
	b = m.StepsLeft
	goto c
s:
	if guarded && uint64(d+40) >= m.MaxMem || !guarded && uint64(d+40)|(m.MemSize.Load()-uint64(d+40+4)) >= 1<<48 {
		panic(oob{})
	}
	ba = int64(*(*uint32)(unsafe.Add(a, uint64(d+40))))
	av = ba << 32
	goto t
u:
	if !guarded && uint64(i+96)|(m.MemSize.Load()-uint64(i+96+1)) >= 1<<48 {
		panic(oob{})
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint64(i+96))))
	if ca&128 != 0 {
		goto N
	}
	aw = 0
O:
	if guarded && uint64(i+4) >= m.MaxMem || !guarded && uint64(i+4)|(m.MemSize.Load()-uint64(i+4+4)) >= 1<<48 {
		panic(oob{})
	}
	be = int64(*(*uint32)(unsafe.Add(a, uint64(i+4))))
	if uint64(Q) < uint64(aw|be) {
		goto y
	}
	goto v
N:
	if !guarded && uint64(i+336)|(m.MemSize.Load()-uint64(i+336+4)) >= 1<<48 {
		panic(oob{})
	}
	bd = int64(*(*uint32)(unsafe.Add(a, uint64(i+336))))
	aw = bd << 32
	goto O
w:
	if guarded && uint64(g+-48) >= m.MaxMem || !guarded && uint64(g+-48)|(m.MemSize.Load()-uint64(g+-48+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(g+-48))) = aT
	*(*int64)(unsafe.Add(a, uint64(j)+48)) = 359971
	*(*int64)(unsafe.Add(a, uint64(j)+40)) = e
	*(*int64)(unsafe.Add(a, uint64(j)+56)) = g + -24
	bh = m.G1
	if guarded && uint64(g+-40) >= m.MaxMem || !guarded && uint64(g+-40)|(m.MemSize.Load()-uint64(g+-40+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+-40))) = bh + 1528
	*(*int64)(unsafe.Add(a, uint64(j)+8)) = ax
	if guarded && uint64(g+-32) >= m.MaxMem || !guarded && uint64(g+-32)|(m.MemSize.Load()-uint64(g+-32+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+-32))) = g + -16
	*(*int64)(unsafe.Add(a, uint64(j))) = l0 + 960
	m.StepsLeft = b - 1
	Fn1568(m, 374838, j)
	a = m.M
	b = m.StepsLeft
	goto x
z:
	y = -12
	goto a
A:
	az = 4
	bn = 0
	bo = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(c))), base.Ui64(az)))
	if bo&az == bn {
		goto C
	}
	goto B
b:
	aE = e + 16
	bE = m.G1
	G = bE + 1824
	if guarded && uint64(G) >= m.MaxMem || !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+8)) >= 1<<48 {
		panic(oob{})
	}
	bF = *(*int64)(unsafe.Add(a, uint64(G)))
	if bF == 0 {
		goto P
	}
Q:
	aF = l0 + 912
	aa = *(*int64)(unsafe.Add(a, uint64(aF)))
	if guarded && uint64(aa+188) >= m.MaxMem || !guarded && uint64(aa+188)|(m.MemSize.Load()-uint64(aa+188+4)) >= 1<<48 {
		panic(oob{})
	}
	aW = *(*int32)(unsafe.Add(a, uint64(aa+188)))
	if aW == 0 {
		goto l
	}
	ab = *(*int64)(unsafe.Add(a, uint64(l0+912)))
	if guarded && uint64(ab) >= m.MaxMem || !guarded && uint64(ab)|(m.MemSize.Load()-uint64(ab+8)) >= 1<<48 {
		panic(oob{})
	}
	bG = *(*int64)(unsafe.Add(a, uint64(ab)))
	if 64 <= uint64(bG) {
		goto R
	}
	aG = 0
S:
	bI = int64(*(*uint32)(unsafe.Add(a, uint64(d+8))))
	ak = aG | bI
	aH = base.I64_extend_i32_u(aW)
	aI = ai & (0 - aH)
	if uint64(aI) < uint64(ak) {
		goto T
	}
	ac = aI
U:
	aJ = ac + aH
	v = *(*int64)(unsafe.Add(a, uint64(aF)))
	if guarded && uint64(v+32) >= m.MaxMem || !guarded && uint64(v+32)|(m.MemSize.Load()-uint64(v+32+4)) >= 1<<48 {
		panic(oob{})
	}
	aX = *(*int32)(unsafe.Add(a, uint64(v+32)))
	if !guarded && uint64(v+104)|(m.MemSize.Load()-uint64(v+104+8)) >= 1<<48 {
		panic(oob{})
	}
	ad = *(*int64)(unsafe.Add(a, uint64(v+104)))
	if guarded && uint64(ad+100) >= m.MaxMem || !guarded && uint64(ad+100)|(m.MemSize.Load()-uint64(ad+100+2)) >= 1<<48 {
		panic(oob{})
	}
	cp = int32(*(*uint16)(unsafe.Add(a, uint64(ad+100))))
	if cp&1040 != 0 {
		goto V
	}
	aZ = aX
W:
	cs = base.I32_div_u_s(aZ, x)
	aK = ak + base.I64_extend_i32_u(cs)
	if uint64(aJ) < uint64(aK) {
		goto X
	}
	al = aK
Y:
	if uint64(al) < uint64(ac) {
		goto l
	}
	am = ac
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = m.G0
	l = bK - 32
	m.G0 = l
	bL = *(*int64)(unsafe.Add(a, uint64(l0+240)))
	if guarded && uint64(l0 - -64) >= m.MaxMem || !guarded && uint64(l0 - -64)|(m.MemSize.Load()-uint64(l0 - -64 + 4)) >= 1<<48 {
		panic(oob{})
	}
	ct = *(*int32)(unsafe.Add(a, uint64(l0 - -64)))
	m.StepsLeft = b - 1
	h = Fn5012(m, bL, am, ct, 10240)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		goto aa
	}
ab:
	m.G0 = l + 32
	aM = am + 1
	if uint64(aM) <= uint64(al) {
		am = aM
		goto Z
	}
l:
	bV = m.G0
	n = bV - 32
	m.G0 = n
	bW = *(*int64)(unsafe.Add(a, uint64(c)))
	if bW&4 != 0 {
		goto ac
	}
	if guarded && uint64(n+16) >= m.MaxMem || !guarded && uint64(n+16)|(m.MemSize.Load()-uint64(n+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(n+16))) = 374786
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(n)+8)) = 188
	*(*int64)(unsafe.Add(a, uint64(n))) = 374770
	m.StepsLeft = b - 1
	Fn1568(m, 374741, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn424(m, 374806, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Z = o + 88
	if !guarded && uint64(Z)|(m.MemSize.Load()-uint64(Z+4)) >= 1<<48 {
		panic(oob{})
	}
	cm = *(*int32)(unsafe.Add(a, uint64(Z)))
	if cm != 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn427(m, 290358, 1071, 290470, 0)
	a = m.M
	b = m.StepsLeft
ae:
	goto b
D:
	if !guarded && uint64(d+36)|(m.MemSize.Load()-uint64(d+36+4)) >= 1<<48 {
		panic(oob{})
	}
	bv = int64(*(*uint32)(unsafe.Add(a, uint64(d+36))))
	aA = bv << 32
	goto E
af:
	Y = o + 88
	if !guarded && uint64(Y)|(m.MemSize.Load()-uint64(Y+4)) >= 1<<48 {
		panic(oob{})
	}
	cj = *(*int32)(unsafe.Add(a, uint64(Y)))
	if cj != 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn427(m, 290358, 1071, 290470, 0)
	a = m.M
	b = m.StepsLeft
ah:
	if aq != 0 {
		goto b
	}
	goto k
G:
	if !guarded && uint64(o+40)|(m.MemSize.Load()-uint64(o+40+8)) >= 1<<48 {
		panic(oob{})
	}
	W = *(*int64)(unsafe.Add(a, uint64(o+40)))
	if guarded && uint64(W+int64(uint64(u)>>3)&2305843009213693944) >= m.MaxMem || !guarded && uint64(W+int64(uint64(u)>>3)&2305843009213693944)|(m.MemSize.Load()-uint64(W+int64(uint64(u)>>3)&2305843009213693944+8)) >= 1<<48 {
		panic(oob{})
	}
	by = *(*int64)(unsafe.Add(a, uint64(W+int64(uint64(u)>>3)&2305843009213693944)))
	if base.I32_wrap_i64(int64(uint64(by)>>(uint(u)%64)))&1 != 0 {
		goto af
	}
	goto H
I:
	ci = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(X))), base.Ui32(int32(1))))
	goto k
ag:
	ck = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(Y))), base.Ui32(int32(1))))
	goto ah
J:
	base.MemoryFill64(m, aC, int32(0), aD)
	goto K
L:
	m.StepsLeft = b - 1
	cl = Fn6148(m, l2, aC+bz)
	a = m.M
	b = m.StepsLeft
	goto M
ad:
	cn = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(Z))), base.Ui32(int32(1))))
	goto ae
P:
	H = 0
	*(*int64)(unsafe.Add(a, uint64(aE))) = H
	co = 0
	*(*uint16)(unsafe.Add(a, uint64(e+60))) = uint16(co)
	*(*int32)(unsafe.Add(a, uint64(e+56))) = 1
	*(*int64)(unsafe.Add(a, uint64(e+40))) = H
	*(*int64)(unsafe.Add(a, uint64(e+32))) = H
	*(*int64)(unsafe.Add(a, uint64(e+24))) = H
	*(*int64)(unsafe.Add(a, uint64(e+48))) = H
	aj = e + 64
	*(*int64)(unsafe.Add(a, uint64(aj))) = aj
	*(*int64)(unsafe.Add(a, uint64(e+72))) = aj
	*(*int64)(unsafe.Add(a, uint64(G))) = aE
	goto Q
R:
	if !guarded && uint64(d+40)|(m.MemSize.Load()-uint64(d+40+4)) >= 1<<48 {
		panic(oob{})
	}
	bH = int64(*(*uint32)(unsafe.Add(a, uint64(d+40))))
	aG = bH << 32
	goto S
T:
	ac = ak
	goto U
V:
	ae = *(*int64)(unsafe.Add(a, uint64(l0+912)))
	if guarded && uint64(ae) >= m.MaxMem || !guarded && uint64(ae)|(m.MemSize.Load()-uint64(ae+8)) >= 1<<48 {
		panic(oob{})
	}
	bJ = *(*int64)(unsafe.Add(a, uint64(ae)))
	if 64 <= uint64(bJ) {
		goto ai
	}
	aY = 0
aj:
	if !guarded && uint64(d+28)|(m.MemSize.Load()-uint64(d+28+2)) >= 1<<48 {
		panic(oob{})
	}
	cr = int32(*(*uint16)(unsafe.Add(a, uint64(d+28))))
	aZ = aX - (aY | cr)
	goto W
ai:
	if !guarded && uint64(d+50)|(m.MemSize.Load()-uint64(d+50+2)) >= 1<<48 {
		panic(oob{})
	}
	cq = int32(*(*uint16)(unsafe.Add(a, uint64(d+50))))
	aY = cq << 16
	goto aj
X:
	al = aJ
	goto Y
ak:
	if guarded && uint64(l+16) >= m.MaxMem || !guarded && uint64(l+16)|(m.MemSize.Load()-uint64(l+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l+16))) = 374786
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l)+8)) = 188
	*(*int64)(unsafe.Add(a, uint64(l))) = 374770
	m.StepsLeft = b - 1
	Fn1568(m, 374741, l)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn424(m, 374806, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	bM = *(*int64)(unsafe.Add(a, uint64(h)))
	if bM&4 != 0 {
		goto d
	}
	aL = 4
	bN = 0
	bO = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(h))), base.Ui64(aL)))
	if bO&aL != bN {
		goto d
	}
	bP = *(*int64)(unsafe.Add(a, uint64(h)))
	if bP&4 == 0 {
		goto ak
	}
	bQ = *(*int64)(unsafe.Add(a, uint64(h)))
	if bQ&1024 == 0 {
		goto m
	}
	bR = *(*int64)(unsafe.Add(a, uint64(h)))
	if base.I32_wrap_i64(bR)&1 != 0 {
		goto m
	}
	bS = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(h))), base.Ui64(int64(1))))
m:
	bT = *(*int64)(unsafe.Add(a, uint64(h)))
	if base.I32_wrap_i64(bT&1) != 0 {
		goto al
	}
	bU = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(h))), base.Ui64(int64(-33554433))))
	m.StepsLeft = b - 1
	Fn5010(m, h, 524288, 2230)
	a = m.M
	b = m.StepsLeft
d:
	m.StepsLeft = b - 1
	Fn5007(m, h)
	a = m.M
	b = m.StepsLeft
	goto ab
al:
	m.StepsLeft = b - 1
	Fn4986(m, h)
	a = m.M
	b = m.StepsLeft
	goto d
am:
	aN = e + 16
	b2 = m.G1
	I = b2 + 1824
	if guarded && uint64(I) >= m.MaxMem || !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+8)) >= 1<<48 {
		panic(oob{})
	}
	b3 = *(*int64)(unsafe.Add(a, uint64(I)))
	if b3 == aN {
		goto an
	}
ao:
	b4 = *(*int64)(unsafe.Add(a, uint64(c)))
	if b4&4 != 0 {
		goto ap
	}
aq:
	b6 = *(*int64)(unsafe.Add(a, uint64(c)))
	if base.I32_wrap_i64(b6)&1 != 0 {
		goto c
	}
	if l4 != 0 {
		goto ar
	}
as:
	af = c + 88
	if !guarded && uint64(af)|(m.MemSize.Load()-uint64(af+4)) >= 1<<48 {
		panic(oob{})
	}
	cv = *(*int32)(unsafe.Add(a, uint64(af)))
	if cv != 0 {
		goto at
	}
	m.StepsLeft = b - 1
	Fn427(m, 290358, 1071, 290470, 0)
	a = m.M
	b = m.StepsLeft
au:
	goto r
ac:
	bX = *(*int64)(unsafe.Add(a, uint64(c)))
	if bX&1024 == 0 {
		goto n
	}
	bY = *(*int64)(unsafe.Add(a, uint64(c)))
	if base.I32_wrap_i64(bY)&1 != 0 {
		goto n
	}
	bZ = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(c))), base.Ui64(int64(1))))
n:
	b0 = *(*int64)(unsafe.Add(a, uint64(c)))
	if base.I32_wrap_i64(b0&1) != 0 {
		goto av
	}
	b1 = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(c))), base.Ui64(int64(-33554433))))
	m.StepsLeft = b - 1
	Fn5010(m, c, 12288, 2230)
	a = m.M
	b = m.StepsLeft
aw:
	m.G0 = n + 32
	goto am
av:
	m.StepsLeft = b - 1
	Fn4986(m, c)
	a = m.M
	b = m.StepsLeft
	goto aw
an:
	m.StepsLeft = b - 1
	Fn8314(m, aN, 0)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(I))) = 0
	goto ao
ap:
	b5 = *(*int64)(unsafe.Add(a, uint64(c)))
	if b5&4 != 0 {
		goto ax
	}
ay:
	goto aq
ax:
	a0 = 2
	m.StepsLeft = b - 1
	cu = Fn1391(m, c, a0, 2228, a0)
	a = m.M
	b = m.StepsLeft
	goto ay
ar:
	if guarded && uint64(l4) >= m.MaxMem || !guarded && uint64(l4)|(m.MemSize.Load()-uint64(l4+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l4))) = ai
	goto as
at:
	cw = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(af))), base.Ui32(int32(1))))
	goto au
}
func Fn8177(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c1, r9, c, eE, d, bn, g, ar, as, at, iM, iN, iO, sa, eF, iP int64
	var X, iQ, sb, eG, iR, iS, eH, eI, iT, iU, s, iV, sc, eJ, iW, iX int64
	var iY, a9, au, iZ, i0, i1, sd, eK, i2, c2, c3, i3, se, eL, i4, i5 int64
	var i6, eM, i7, i8, bC, bD, sf, sg, Y, i9, sh, ja, t, eN, eO, c4 int64
	var bE, eP, av, jb, eQ, jc, jd, je, jf, jg, jh, ji, jj, jk, eR, jl int64
	var jm, eS, jn, jo, jp, jq, eT, jr, js, eU, c5, jt, c6, eV, eW, Z int64
	var eX, bF, ju, eY, eZ, e0, aa, e1, e2, e3, jv, c7, e4, e5, bG, bo int64
	var jw, c8, jx, jy, jz, jA, jB, jC, jD, jE, e6, jF, jG, c9, bH, e7 int64
	var jH, jI, da, e8, e9, P, fa, bI, jJ, fb, fc, fd, ab, fe, ff, fg int64
	var jK, db, fh, fi, bJ, bp, jL, dc, jM, jN, jO, jP, jQ, jR, jS, jT int64
	var fj, jU, jV, dd, bK, fk, jW, jX, de, fl, fm, df, aw, ax, ay, jY int64
	var jZ, j0, si, fn, j1, ac, j2, sj, fo, j3, j4, fp, fq, j5, j6, u int64
	var j7, sk, fr, j8, fs, j9, bq, br, ka, kb, kc, kd, ke, dg, ba, az int64
	var kf, kg, kh, sl, ft, ki, dh, di, kj, sm, fu, kk, kl, km, fv, kn int64
	var ko, bL, bM, sn, so, kp, kq, bb, aA, kr, ks, kt, sp, fw, ku, dj int64
	var dk, kv, sq, fx, kw, kx, ky, fy, kz, kA, bN, bO, kB, sr, fz, kC int64
	var kD, kE, bc, aB, kF, kG, kH, ss, fA, kI, dl, dm, kJ, st, fB, kK int64
	var kL, kM, fC, kN, kO, bP, bQ, su, sv, kP, kQ, v, aC, kR, sw, fD int64
	var kS, w, kT, sx, fE, kU, kV, kW, x, kX, sy, fF, kY, kZ, k0, bR int64
	var k1, bS, k2, sz, fG, k3, bT, bU, k4, sA, fH, k5, k6, k7, bV, bW int64
	var sB, sC, ad, fI, bX, k8, fJ, fK, fL, ae, fM, fN, fO, k9, dn, fP int64
	var fQ, bY, bs, la, do, lb, lc, ld, le, lf, lg, lh, li, fR, lj, lk int64
	var dp, bZ, fS, ll, lm, dq, fT, fU, ln, lo, aD, aE, aF, lp, lq, lr int64
	var sD, fV, ls, af, lt, sE, fW, lu, lv, fX, fY, lw, lx, y, ly, sF int64
	var fZ, lz, ag, f0, b0, lA, f1, f2, f3, ah, f4, f5, f6, lB, dr, f7 int64
	var f8, b1, bt, lC, ds, lD, lE, lF, lG, lH, lI, lJ, lK, f9, lL, lM int64
	var dt, b2, ga, lN, lO, du, gb, gc, gd, lP, bu, bv, lQ, lR, lS, lT int64
	var lU, lV, sG, lW, z, ge, gf, dv, b3, gg, aG, lX, gh, lY, lZ, l5 int64
	var l6, l7, l8, l9, ma, mb, gi, mc, md, gj, me, mf, mg, mh, gk, mi int64
	var mj, gl, dw, mk, dx, gm, gn, ai, gp, b4, ml, gq, gr, gs, aj, gt int64
	var gu, gv, mm, dy, gw, gx, b5, bw, mn, dz, mo, mp, mq, mr, ms, mt int64
	var mu, mv, gy, mw, mx, dA, b6, gz, my, mz, dB, gA, gB, mA, sH, mB int64
	var A, gC, gD, dC, b7, gE, aH, mC, gF, mD, mE, mF, mG, mH, mI, mJ int64
	var mK, mL, gG, mM, mN, gH, mO, mP, mQ, mR, gI, mS, mT, gJ, dD, mU int64
	var dE, gK, gL, dF, bd, aI, mV, mW, mX, sI, gM, mY, dG, dH, mZ, sJ int64
	var gN, m0, m1, m2, gO, m3, m4, b8, b9, sK, sL, m5, sM, m6, B, gP int64
	var gQ, dI, ca, gR, aJ, m7, gS, m8, m9, na, nb, nc, nd, ne, nf, ng int64
	var gT, nh, ni, gU, nj, nk, nl, nm, gV, nn, no, gW, dJ, np, dK, gX int64
	var gY, o, dL, dM, dN, h, O, i, nq, nr, be, aK, ns, nt, nu, sN int64
	var gZ, nv, dO, dP, nw, sO, g0, nx, ny, nz, g1, nA, nB, cb, cc, nC int64
	var sP, g2, nD, nE, nF, bf, aL, nG, nH, nI, sQ, g3, nJ, dQ, dR, nK int64
	var sR, g4, nL, nM, nN, g5, nO, nP, cd, ce, sS, sT, nQ, nR, C, nS int64
	var sU, g6, nT, D, nU, sV, g7, nV, nW, nX, E, nY, sW, g8, nZ, n0 int64
	var n1, cf, cg, n2, sX, g9, n3, ch, ci, n4, sY, ha, n5, n6, n7, cj int64
	var ck, sZ, s0, k, r, F, p, e, q, f, ak, hb, cl, n8, hc, hd int64
	var he, al, hf, hg, hh, n9, dS, hi, hj, cm, bx, oa, dT, ob, oc, od int64
	var oe, of, og, oh, oi, hk, oj, ok, dU, cn, hl, ol, om, dV, hm, hn int64
	var on, oo, aM, bg, op, oq, or, s1, ho, os, dW, dX, ot, s2, hp, ou int64
	var ov, ow, hq, ox, oy, co, cp, oz, s3, hr, oA, oB, oC, aN, bh, oD int64
	var oE, oF, s4, hs, oG, dY, dZ, oH, s5, ht, oI, oJ, oK, hu, oL, oM int64
	var cq, cr, s6, s7, aO, oN, s8, oO, G, hv, hw, d0, cs, hx, aP, oP int64
	var hy, oQ, oR, oS, oT, oU, oV, oW, oX, oY, hz, oZ, o0, hA, o1, o2 int64
	var o3, o4, hB, o5, o6, hC, d1, o7, d2, hD, hE, o8, o9, ct, cu, pa int64
	var aQ, s9, hF, pb, cv, cw, pc, ta, hG, pd, pe, pf, cx, cy, pg, tb int64
	var hH, ph, pi, pj, cz, cA, pk, tc, hI, pl, cB, cC, pm, td, hJ, pn int64
	var po, pp, cD, cE, te, tf, pq, pr, H, aR, ps, tg, hK, pt, I, pu int64
	var th, hL, pv, pw, px, J, py, ti, hM, pz, pA, pB, cF, pC, cG, pD int64
	var tj, hN, pE, cH, cI, pF, tk, hO, pG, pH, pI, cJ, cK, tl, tm, pJ int64
	var pK, bi, d3, pL, pM, aS, pN, tn, pO, K, hP, hQ, d4, cL, hR, aT int64
	var pP, hS, pQ, pR, pS, pT, pU, pV, pW, pX, pY, hT, pZ, p0, hU, p1 int64
	var p2, p3, p4, hV, p5, p6, hW, d5, p7, d6, hX, hY, bj, am, aU, j int64
	var Q, an, ao, hZ, cM, p8, h0, h1, h2, ap, h3, h4, h5, p9, d7, h6 int64
	var h7, cN, by, qa, d8, qb, qc, qd, qe, qf, qg, qh, qi, h8, qj, qk int64
	var d9, cO, h9, ql, qm, ea, ia, ib, qn, qo, aV, bk, qp, qq, qr, to int64
	var ic, qs, eb, ec, qt, tp, id, qu, qv, qw, ie, qx, qy, cP, cQ, qz int64
	var tq, ig, qA, qB, qC, aW, bl, qD, qE, qF, tr, ih, qG, ed, ee, qH int64
	var ts, ii, qI, qJ, qK, ij, qL, qM, cR, cS, tt, tu, ef, L, N, tv int64
	var bz, tw, bA, tx, bB, ty, eg, cT, cU, tz, qN int64
	var eh, l, tA, qO, qP, qQ, ik, qR, cV, R, il, ei, aX, aY, qS, qT int32
	var qU, ej, qV, im, qW, ek, qX, in, qY, qZ, q0, tB, q1, q2, q3, el int32
	var q4, io, q5, q6, em, ip, q7, en, q8, iq, q9, ra, rb, eo, rc, ir int32
	var rd, re, is, rf, cW, S, it, ep, aZ, a0, rg, rh, ri, eq, rj, iu int32
	var rk, rl, iv, rm, cX, T, iw, er, a1, a2, rn, ro, rp, rq, ix, rr int32
	var cY, U, iy, es, a3, a4, rs, rt, ru, aq, tC, rv, rw, rx, et, ry int32
	var iz, rz, rA, eu, iA, rB, n, ev, rC, iB, rD, tD, rE, rF, rG, iC int32
	var rH, cZ, V, iD, ew, a5, a6, rI, rJ, rK, ex, ey, rL, iE, rM, rN int32
	var ez, iF, rO, eA, rP, iG, rQ, rR, eB, iH, rS, rT, rU, iI, rV, c0 int32
	var W, iJ, eC, a7, a8, rW, rX, rY, bm, eD, rZ, iK, r0, tE, r1, r2 int32
	var r3, r4, r5, iL, r6, r7, r8 int32
	_, _, _, _, _ = tA, tB, tC, tD, tE
	c1 = 0
	eh = 0
	r9 = m.G0
	c = r9 - 384
	m.G0 = c
	eE = 72
	base.MemoryFill64(m, c+160, eh, eE)
	base.MemoryFill64(m, c+80, eh, eE)
	base.MemoryFill64(m, c, eh, eE)
	if guarded && uint64(l4+40) >= m.MaxMem || !guarded && uint64(l4+40)|(m.MemSize.Load()-uint64(l4+40+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(a, uint64(l4+40)))
	bn = l4 + 32
	if guarded && uint64(bn) >= m.MaxMem || !guarded && uint64(bn)|(m.MemSize.Load()-uint64(bn+1)) >= 1<<48 {
		panic(oob{})
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint64(bn))))
	g = base.I64_extend_i32_u(l)
	if l == eh {
		goto b
	}
	tA = base.B2i32(g == 1)
	if g == 1 {
		goto K
	}
	if guarded {
		if uint64(l2) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(l0) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(c+160) >= m.MaxMem {
			panic(oob{})
		}
	}
	ar = c + 160
	as = l0
	at = l2
	iM = c1
	iN = c1
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(at)|(m.MemSize.Load()-uint64(at+8)) >= 1<<48 {
		panic(oob{})
	}
	iO = *(*int64)(unsafe.Add(a, uint64(at)))
	if !guarded && uint64(as)|(m.MemSize.Load()-uint64(as+8)) >= 1<<48 {
		panic(oob{})
	}
	sa = *(*int64)(unsafe.Add(a, uint64(as)))
	eF = iO - sa
	iP = eF - iM
	if !guarded && uint64(ar)|(m.MemSize.Load()-uint64(ar+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ar))) = iP
	X = 8
	if !guarded && uint64(at+X)|(m.MemSize.Load()-uint64(at+X+8)) >= 1<<48 {
		panic(oob{})
	}
	iQ = *(*int64)(unsafe.Add(a, uint64(at+X)))
	if !guarded && uint64(as+X)|(m.MemSize.Load()-uint64(as+X+8)) >= 1<<48 {
		panic(oob{})
	}
	sb = *(*int64)(unsafe.Add(a, uint64(as+X)))
	eG = iQ - sb
	iR = eG - base.I64_extend_i32_u(base.B2i32(uint64(eF) < uint64(iP))|base.B2i32(uint64(iO) < uint64(eF)))
	if !guarded && uint64(ar+X)|(m.MemSize.Load()-uint64(ar+X+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ar+X))) = iR
	qO = base.B2i32(uint64(eG) < uint64(iR)) | base.B2i32(uint64(iQ) < uint64(eG))
	iS = base.I64_extend_i32_u(qO)
	eH = 16
	eI = iN + 2
	if g&254 != eI {
		ar = ar + eH
		as = as + eH
		at = at + eH
		iM = iS
		iN = eI
		goto L
	}
	if g&1 == 0 {
		qP = qO
		goto M
	}
	iT = iS
	iU = eI
N:
	s = iU << 3
	if guarded && uint64(l2+s) >= m.MaxMem || !guarded && uint64(l2+s)|(m.MemSize.Load()-uint64(l2+s+8)) >= 1<<48 {
		panic(oob{})
	}
	iV = *(*int64)(unsafe.Add(a, uint64(l2+s)))
	if guarded && uint64(l0+s) >= m.MaxMem || !guarded && uint64(l0+s)|(m.MemSize.Load()-uint64(l0+s+8)) >= 1<<48 {
		panic(oob{})
	}
	sc = *(*int64)(unsafe.Add(a, uint64(l0+s)))
	eJ = iV - sc
	iW = eJ - iT
	if guarded && uint64(s+(c+160)) >= m.MaxMem || !guarded && uint64(s+(c+160))|(m.MemSize.Load()-uint64(s+(c+160)+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(s+(c+160)))) = iW
	qP = base.B2i32(uint64(eJ) < uint64(iW)) | base.B2i32(uint64(iV) < uint64(eJ))
M:
	if qP == 0 {
		goto b
	}
	if g == 1 {
		goto O
	}
	iY = 0
	if guarded {
		if uint64(c+160) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(d) >= m.MaxMem {
			panic(oob{})
		}
	}
	a9 = c + 160
	au = d
	iZ = iY
	i0 = iY
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(a9)|(m.MemSize.Load()-uint64(a9+8)) >= 1<<48 {
		panic(oob{})
	}
	i1 = *(*int64)(unsafe.Add(a, uint64(a9)))
	if !guarded && uint64(au)|(m.MemSize.Load()-uint64(au+8)) >= 1<<48 {
		panic(oob{})
	}
	sd = *(*int64)(unsafe.Add(a, uint64(au)))
	eK = i1 + sd
	i2 = eK + iZ
	*(*int64)(unsafe.Add(a, uint64(a9))) = i2
	c2 = 8
	c3 = a9 + c2
	if !guarded && uint64(c3)|(m.MemSize.Load()-uint64(c3+8)) >= 1<<48 {
		panic(oob{})
	}
	i3 = *(*int64)(unsafe.Add(a, uint64(c3)))
	if !guarded && uint64(au+c2)|(m.MemSize.Load()-uint64(au+c2+8)) >= 1<<48 {
		panic(oob{})
	}
	se = *(*int64)(unsafe.Add(a, uint64(au+c2)))
	eL = i3 + se
	i4 = eL + base.I64_extend_i32_u(base.B2i32(uint64(eK) < uint64(i1))|base.B2i32(uint64(i2) < uint64(eK)))
	*(*int64)(unsafe.Add(a, uint64(c3))) = i4
	i5 = base.I64_extend_i32_u(base.B2i32(uint64(eL) < uint64(i3)) | base.B2i32(uint64(i4) < uint64(eL)))
	i6 = 16
	eM = i0 + 2
	if g&254 != eM {
		a9 = a9 + i6
		au = au + i6
		iZ = i5
		i0 = eM
		goto P
	}
	if g&1 == 0 {
		goto b
	}
	i7 = i5
	i8 = eM
Q:
	bC = i8 << 3
	bD = bC + (c + 160)
	if guarded && uint64(bD) >= m.MaxMem || !guarded && uint64(bD)|(m.MemSize.Load()-uint64(bD+8)) >= 1<<48 {
		panic(oob{})
	}
	sf = *(*int64)(unsafe.Add(a, uint64(bD)))
	if guarded && uint64(bC+d) >= m.MaxMem || !guarded && uint64(bC+d)|(m.MemSize.Load()-uint64(bC+d+8)) >= 1<<48 {
		panic(oob{})
	}
	sg = *(*int64)(unsafe.Add(a, uint64(bC+d)))
	*(*int64)(unsafe.Add(a, uint64(bD))) = sf + sg + i7
b:
	Y = c + 160
	i9 = 0
	qQ = 0
	sh = m.G0
	ja = 144
	t = sh - ja
	m.G0 = t
	base.MemoryFill64(m, t, qQ, ja)
	ik = int32(*(*uint8)(unsafe.Add(a, uint64(l4+32))))
	qR = 1
	cV = ik<<(uint(qR)%32) - qR
	eN = i9
	eO = i9
	R = qQ
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	il = R + 1
	if uint32(ik) <= uint32(R) {
		goto S
	}
	ei = 0
T:
	if R < ei {
		goto U
	}
	c4 = 0
	bE = eO
	eP = eN
	aX = ei
	aY = R - ei
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aY < aX {
		goto W
	}
	av = 3
	if guarded && uint64(Y+base.I64_extend_i32_s(aY)<<(uint(av)%64)) >= m.MaxMem || !guarded && uint64(Y+base.I64_extend_i32_s(aY)<<(uint(av)%64))|(m.MemSize.Load()-uint64(Y+base.I64_extend_i32_s(aY)<<(uint(av)%64)+8)) >= 1<<48 {
		panic(oob{})
	}
	jb = *(*int64)(unsafe.Add(a, uint64(Y+base.I64_extend_i32_s(aY)<<(uint(av)%64))))
	eQ = 32
	jc = int64(uint64(jb) >> (uint(eQ) % 64))
	if guarded && uint64(Y+base.I64_extend_i32_s(aX)<<(uint(av)%64)) >= m.MaxMem || !guarded && uint64(Y+base.I64_extend_i32_s(aX)<<(uint(av)%64))|(m.MemSize.Load()-uint64(Y+base.I64_extend_i32_s(aX)<<(uint(av)%64)+8)) >= 1<<48 {
		panic(oob{})
	}
	jd = *(*int64)(unsafe.Add(a, uint64(Y+base.I64_extend_i32_s(aX)<<(uint(av)%64))))
	je = int64(uint64(jd) >> (uint(eQ) % 64))
	jf = jc * je
	jg = 4294967295
	jh = jd & jg
	ji = jc * jh
	jj = jb & jg
	jk = jj * jh
	eR = ji + jj*je + int64(uint64(jk)>>(uint(eQ)%64))
	if uint64(eR) < uint64(ji) {
		goto X
	}
	jl = jf
Y:
	jm = 32
	eS = jl + int64(uint64(eR)>>(uint(jm)%64))
	jn = eR << (uint(jm) % 64)
	jo = jn | jk&4294967295
	if aY <= aX {
		goto Z
	}
	jp = 1
	jq = 63
	eT = jo << (uint(jp) % 64)
	jr = int64(uint64(eS)>>(uint(jq)%64)) + c4
	js = eS<<(uint(jp)%64) | int64(uint64(jn)>>(uint(jq)%64))
aa:
	eU = eT + eP
	qS = base.B2i32(uint64(eU) < uint64(eT))
	c5 = base.I64_extend_i32_u(qS) + (js + bE)
	jt = jr + base.I64_extend_i32_u(base.B2i32(uint64(c5) < uint64(bE))|qS&base.B2i32(c5 == bE))
	qT = 1
	qU = aX + qT
	if qU <= R {
		c4 = jt
		bE = c5
		eP = eU
		aX = qU
		aY = aY - qT
		goto V
	}
	c6 = c5
	eV = jt
	eW = eU
e:
	if guarded && uint64(t+base.I64_extend_i32_s(R)<<3) >= m.MaxMem || !guarded && uint64(t+base.I64_extend_i32_s(R)<<3)|(m.MemSize.Load()-uint64(t+base.I64_extend_i32_s(R)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(t+base.I64_extend_i32_s(R)<<3))) = eW
	if il != cV {
		eN = c6
		eO = eV
		R = il
		goto R
	}
	if guarded && uint64(t+base.I64_extend_i32_u(cV)<<3) >= m.MaxMem || !guarded && uint64(t+base.I64_extend_i32_u(cV)<<3)|(m.MemSize.Load()-uint64(t+base.I64_extend_i32_u(cV)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(t+base.I64_extend_i32_u(cV)<<3))) = c6
	m.StepsLeft = b - 1
	Fn8174(m, Y, t, l4)
	a = m.M
	b = m.StepsLeft
	m.G0 = t + 144
	Z = c + 240
	base.MemoryFill64(m, Z, int32(0), int64(144))
	ej = int32(*(*uint8)(unsafe.Add(a, uint64(bn))))
	eX = 0
	qV = 1
	bF = base.I64_extend_i32_u(ej<<(uint(qV)%32) - qV)
	ju = base.I64_extend_i32_u(ej)
	eY = c + 160
	eZ = eX
	e0 = eX
	aa = eX
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = aa + 1
	if uint64(ju) <= uint64(aa) {
		goto ac
	}
	im = 0
ad:
	e2 = base.I64_extend_i32_u(im)
	if uint64(aa) < uint64(e2) {
		goto f
	}
	if uint32(ej) <= uint32(im) {
		goto f
	}
	e3 = e2 << 3
	if guarded {
		if uint64(l0+e3) >= m.MaxMem {
			panic(oob{})
		}
	}
	jv = 0
	c7 = e0
	e4 = eZ
	e5 = e2
	bG = l0 + e3
	bo = eY - e3
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(bo) >= m.MaxMem || !guarded && uint64(bo)|(m.MemSize.Load()-uint64(bo+8)) >= 1<<48 {
		panic(oob{})
	}
	jw = *(*int64)(unsafe.Add(a, uint64(bo)))
	c8 = 32
	jx = int64(uint64(jw) >> (uint(c8) % 64))
	if !guarded && uint64(bG)|(m.MemSize.Load()-uint64(bG+8)) >= 1<<48 {
		panic(oob{})
	}
	jy = *(*int64)(unsafe.Add(a, uint64(bG)))
	jz = 4294967295
	jA = jy & jz
	jB = jx * jA
	jC = jw & jz
	jD = int64(uint64(jy) >> (uint(c8) % 64))
	jE = jC * jA
	e6 = jB + jC*jD + int64(uint64(jE)>>(uint(c8)%64))
	jF = jx * jD
	if uint64(e6) < uint64(jB) {
		goto af
	}
	jG = jF
ag:
	c9 = jE&4294967295 + e4 + e6<<32
	qW = base.B2i32(uint64(c9) < uint64(e4))
	bH = int64(uint64(e6)>>(uint(c8)%64)) + c7 + jG + base.I64_extend_i32_u(qW)
	e7 = jv + base.I64_extend_i32_u(base.B2i32(uint64(bH) < uint64(c7))|qW&base.B2i32(bH == c7))
	if uint64(aa) <= uint64(e5) {
		da = bH
		e8 = c9
		e9 = e7
		goto g
	}
	jH = 8
	jI = e5 + 1
	if uint64(jI) < uint64(ju) {
		jv = e7
		c7 = bH
		e4 = c9
		e5 = jI
		bG = bG + jH
		bo = bo - jH
		goto ae
	}
	da = bH
	e8 = c9
	e9 = e7
g:
	if guarded && uint64(Z+aa<<3) >= m.MaxMem || !guarded && uint64(Z+aa<<3)|(m.MemSize.Load()-uint64(Z+aa<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(Z+aa<<3))) = e8
	if e1 != bF {
		eY = eY + 8
		eZ = da
		e0 = e9
		aa = e1
		goto ab
	}
	if guarded && uint64(Z+bF<<3) >= m.MaxMem || !guarded && uint64(Z+bF<<3)|(m.MemSize.Load()-uint64(Z+bF<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(Z+bF<<3))) = da
	P = c + 240
	m.StepsLeft = b - 1
	Fn8174(m, l0, P, l4)
	a = m.M
	b = m.StepsLeft
	base.MemoryFill64(m, P, int32(0), int64(144))
	ek = int32(*(*uint8)(unsafe.Add(a, uint64(bn))))
	fa = 0
	qX = 1
	bI = base.I64_extend_i32_u(ek<<(uint(qX)%32) - qX)
	jJ = base.I64_extend_i32_u(ek)
	fb = c + 160
	fc = fa
	fd = fa
	ab = fa
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = ab + 1
	if uint64(jJ) <= uint64(ab) {
		goto ai
	}
	in = 0
aj:
	ff = base.I64_extend_i32_u(in)
	if uint64(ab) < uint64(ff) {
		goto h
	}
	if uint32(ek) <= uint32(in) {
		goto h
	}
	fg = ff << 3
	if guarded {
		if uint64(l2+fg) >= m.MaxMem {
			panic(oob{})
		}
	}
	jK = 0
	db = fd
	fh = fc
	fi = ff
	bJ = l2 + fg
	bp = fb - fg
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(bp) >= m.MaxMem || !guarded && uint64(bp)|(m.MemSize.Load()-uint64(bp+8)) >= 1<<48 {
		panic(oob{})
	}
	jL = *(*int64)(unsafe.Add(a, uint64(bp)))
	dc = 32
	jM = int64(uint64(jL) >> (uint(dc) % 64))
	if !guarded && uint64(bJ)|(m.MemSize.Load()-uint64(bJ+8)) >= 1<<48 {
		panic(oob{})
	}
	jN = *(*int64)(unsafe.Add(a, uint64(bJ)))
	jO = 4294967295
	jP = jN & jO
	jQ = jM * jP
	jR = jL & jO
	jS = int64(uint64(jN) >> (uint(dc) % 64))
	jT = jR * jP
	fj = jQ + jR*jS + int64(uint64(jT)>>(uint(dc)%64))
	jU = jM * jS
	if uint64(fj) < uint64(jQ) {
		goto al
	}
	jV = jU
am:
	dd = jT&4294967295 + fh + fj<<32
	qY = base.B2i32(uint64(dd) < uint64(fh))
	bK = int64(uint64(fj)>>(uint(dc)%64)) + db + jV + base.I64_extend_i32_u(qY)
	fk = jK + base.I64_extend_i32_u(base.B2i32(uint64(bK) < uint64(db))|qY&base.B2i32(bK == db))
	if uint64(ab) <= uint64(fi) {
		de = bK
		fl = dd
		fm = fk
		goto i
	}
	jW = 8
	jX = fi + 1
	if uint64(jX) < uint64(jJ) {
		jK = fk
		db = bK
		fh = dd
		fi = jX
		bJ = bJ + jW
		bp = bp - jW
		goto ak
	}
	de = bK
	fl = dd
	fm = fk
i:
	if guarded && uint64(P+ab<<3) >= m.MaxMem || !guarded && uint64(P+ab<<3)|(m.MemSize.Load()-uint64(P+ab<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(P+ab<<3))) = fl
	if fe != bI {
		fb = fb + 8
		fc = de
		fd = fm
		ab = fe
		goto ah
	}
	if guarded && uint64(P+bI<<3) >= m.MaxMem || !guarded && uint64(P+bI<<3)|(m.MemSize.Load()-uint64(P+bI<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(P+bI<<3))) = de
	m.StepsLeft = b - 1
	Fn8174(m, l2, c+240, l4)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto an
	}
	df = 0
	if l != 1 {
		goto ao
	}
	j5 = df
	j6 = df
ap:
	u = j6 << 3
	if guarded && uint64(l3+u) >= m.MaxMem || !guarded && uint64(l3+u)|(m.MemSize.Load()-uint64(l3+u+8)) >= 1<<48 {
		panic(oob{})
	}
	j7 = *(*int64)(unsafe.Add(a, uint64(l3+u)))
	if guarded && uint64(l1+u) >= m.MaxMem || !guarded && uint64(l1+u)|(m.MemSize.Load()-uint64(l1+u+8)) >= 1<<48 {
		panic(oob{})
	}
	sk = *(*int64)(unsafe.Add(a, uint64(l1+u)))
	fr = j7 + sk
	j8 = fr + j5
	if guarded && uint64(u+(c+160)) >= m.MaxMem || !guarded && uint64(u+(c+160))|(m.MemSize.Load()-uint64(u+(c+160)+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(u+(c+160)))) = j8
	q0 = base.B2i32(uint64(fr) < uint64(j7)) | base.B2i32(uint64(j8) < uint64(fr))
aq:
	if q0 != 0 {
		goto j
	}
	fs = g
ar:
	j9 = fs<<3 - 8
	bq = d + j9
	br = c + 160 + j9
	ka = fs + 1
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kb = ka - 1
	if kb <= 0 {
		goto k
	}
	if guarded && uint64(br) >= m.MaxMem || !guarded && uint64(br)|(m.MemSize.Load()-uint64(br+8)) >= 1<<48 {
		panic(oob{})
	}
	kc = *(*int64)(unsafe.Add(a, uint64(br)))
	if guarded && uint64(bq) >= m.MaxMem || !guarded && uint64(bq)|(m.MemSize.Load()-uint64(bq+8)) >= 1<<48 {
		panic(oob{})
	}
	kd = *(*int64)(unsafe.Add(a, uint64(bq)))
	if uint64(kd) < uint64(kc) {
		goto k
	}
	ke = 8
	if uint64(kd) <= uint64(kc) {
		bq = bq - ke
		br = br - ke
		ka = kb
		goto as
	}
	if l != 0 {
		goto c
	}
at:
	ag = c + 240
	base.MemoryFill64(m, ag, int32(0), int64(144))
	eo = int32(*(*uint8)(unsafe.Add(a, uint64(l4+32))))
	f0 = 0
	rc = 1
	b0 = base.I64_extend_i32_u(eo<<(uint(rc)%32) - rc)
	lA = base.I64_extend_i32_u(eo)
	f1 = c + 80
	f2 = f0
	f3 = f0
	ah = f0
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f4 = ah + 1
	if uint64(lA) <= uint64(ah) {
		goto av
	}
	ir = 0
aw:
	f5 = base.I64_extend_i32_u(ir)
	if uint64(ah) < uint64(f5) {
		goto l
	}
	if uint32(eo) <= uint32(ir) {
		goto l
	}
	f6 = f5 << 3
	if guarded {
		if uint64(l1+f6) >= m.MaxMem {
			panic(oob{})
		}
	}
	lB = 0
	dr = f3
	f7 = f2
	f8 = f5
	b1 = l1 + f6
	bt = f1 - f6
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(bt) >= m.MaxMem || !guarded && uint64(bt)|(m.MemSize.Load()-uint64(bt+8)) >= 1<<48 {
		panic(oob{})
	}
	lC = *(*int64)(unsafe.Add(a, uint64(bt)))
	ds = 32
	lD = int64(uint64(lC) >> (uint(ds) % 64))
	if !guarded && uint64(b1)|(m.MemSize.Load()-uint64(b1+8)) >= 1<<48 {
		panic(oob{})
	}
	lE = *(*int64)(unsafe.Add(a, uint64(b1)))
	lF = 4294967295
	lG = lE & lF
	lH = lD * lG
	lI = lC & lF
	lJ = int64(uint64(lE) >> (uint(ds) % 64))
	lK = lI * lG
	f9 = lH + lI*lJ + int64(uint64(lK)>>(uint(ds)%64))
	lL = lD * lJ
	if uint64(f9) < uint64(lH) {
		goto ay
	}
	lM = lL
az:
	dt = lK&4294967295 + f7 + f9<<32
	rd = base.B2i32(uint64(dt) < uint64(f7))
	b2 = int64(uint64(f9)>>(uint(ds)%64)) + dr + lM + base.I64_extend_i32_u(rd)
	ga = lB + base.I64_extend_i32_u(base.B2i32(uint64(b2) < uint64(dr))|rd&base.B2i32(b2 == dr))
	if uint64(ah) <= uint64(f8) {
		du = b2
		gb = dt
		gc = ga
		goto m
	}
	lN = 8
	lO = f8 + 1
	if uint64(lO) < uint64(lA) {
		lB = ga
		dr = b2
		f7 = dt
		f8 = lO
		b1 = b1 + lN
		bt = bt - lN
		goto ax
	}
	du = b2
	gb = dt
	gc = ga
m:
	if guarded && uint64(ag+ah<<3) >= m.MaxMem || !guarded && uint64(ag+ah<<3)|(m.MemSize.Load()-uint64(ag+ah<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ag+ah<<3))) = gb
	if f4 != b0 {
		f1 = f1 + 8
		f2 = du
		f3 = gc
		ah = f4
		goto au
	}
	if guarded && uint64(ag+b0<<3) >= m.MaxMem || !guarded && uint64(ag+b0<<3)|(m.MemSize.Load()-uint64(ag+b0<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ag+b0<<3))) = du
	m.StepsLeft = b - 1
	Fn8174(m, l1, c+240, l4)
	a = m.M
	b = m.StepsLeft
	gd = 0
aA:
	lP = gd<<3 - 8
	bu = d + lP
	bv = c + 80 + lP
	lQ = gd + 1
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lR = lQ - 1
	if lR <= 0 {
		goto n
	}
	if guarded && uint64(bv) >= m.MaxMem || !guarded && uint64(bv)|(m.MemSize.Load()-uint64(bv+8)) >= 1<<48 {
		panic(oob{})
	}
	lS = *(*int64)(unsafe.Add(a, uint64(bv)))
	if guarded && uint64(bu) >= m.MaxMem || !guarded && uint64(bu)|(m.MemSize.Load()-uint64(bu+8)) >= 1<<48 {
		panic(oob{})
	}
	lT = *(*int64)(unsafe.Add(a, uint64(bu)))
	if uint64(lT) < uint64(lS) {
		goto n
	}
	lU = 8
	if uint64(lT) <= uint64(lS) {
		bu = bu - lU
		bv = bv - lU
		lQ = lR
		goto aB
	}
	lV = 0
	re = 0
	sG = m.G0
	lW = 144
	z = sG - lW
	m.G0 = z
	base.MemoryFill64(m, z, re, lW)
	is = int32(*(*uint8)(unsafe.Add(a, uint64(l4+32))))
	rf = 1
	cW = is<<(uint(rf)%32) - rf
	ge = lV
	gf = lV
	S = re
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	it = S + 1
	if uint32(is) <= uint32(S) {
		goto aD
	}
	ep = 0
aE:
	if S < ep {
		goto aF
	}
	dv = 0
	b3 = gf
	gg = ge
	aZ = ep
	a0 = S - ep
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a0 < aZ {
		goto aH
	}
	aG = 3
	if guarded && uint64(l3+base.I64_extend_i32_s(a0)<<(uint(aG)%64)) >= m.MaxMem || !guarded && uint64(l3+base.I64_extend_i32_s(a0)<<(uint(aG)%64))|(m.MemSize.Load()-uint64(l3+base.I64_extend_i32_s(a0)<<(uint(aG)%64)+8)) >= 1<<48 {
		panic(oob{})
	}
	lX = *(*int64)(unsafe.Add(a, uint64(l3+base.I64_extend_i32_s(a0)<<(uint(aG)%64))))
	gh = 32
	lY = int64(uint64(lX) >> (uint(gh) % 64))
	if guarded && uint64(l3+base.I64_extend_i32_s(aZ)<<(uint(aG)%64)) >= m.MaxMem || !guarded && uint64(l3+base.I64_extend_i32_s(aZ)<<(uint(aG)%64))|(m.MemSize.Load()-uint64(l3+base.I64_extend_i32_s(aZ)<<(uint(aG)%64)+8)) >= 1<<48 {
		panic(oob{})
	}
	lZ = *(*int64)(unsafe.Add(a, uint64(l3+base.I64_extend_i32_s(aZ)<<(uint(aG)%64))))
	l5 = int64(uint64(lZ) >> (uint(gh) % 64))
	l6 = lY * l5
	l7 = 4294967295
	l8 = lZ & l7
	l9 = lY * l8
	ma = lX & l7
	mb = ma * l8
	gi = l9 + ma*l5 + int64(uint64(mb)>>(uint(gh)%64))
	if uint64(gi) < uint64(l9) {
		goto aI
	}
	mc = l6
aJ:
	md = 32
	gj = mc + int64(uint64(gi)>>(uint(md)%64))
	me = gi << (uint(md) % 64)
	mf = me | mb&4294967295
	if a0 <= aZ {
		goto aK
	}
	mg = 1
	mh = 63
	gk = mf << (uint(mg) % 64)
	mi = int64(uint64(gj)>>(uint(mh)%64)) + dv
	mj = gj<<(uint(mg)%64) | int64(uint64(me)>>(uint(mh)%64))
aL:
	gl = gk + gg
	rg = base.B2i32(uint64(gl) < uint64(gk))
	dw = base.I64_extend_i32_u(rg) + (mj + b3)
	mk = mi + base.I64_extend_i32_u(base.B2i32(uint64(dw) < uint64(b3))|rg&base.B2i32(dw == b3))
	rh = 1
	ri = aZ + rh
	if ri <= S {
		dv = mk
		b3 = dw
		gg = gl
		aZ = ri
		a0 = a0 - rh
		goto aG
	}
	dx = dw
	gm = mk
	gn = gl
o:
	if guarded && uint64(z+base.I64_extend_i32_s(S)<<3) >= m.MaxMem || !guarded && uint64(z+base.I64_extend_i32_s(S)<<3)|(m.MemSize.Load()-uint64(z+base.I64_extend_i32_s(S)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(z+base.I64_extend_i32_s(S)<<3))) = gn
	if it != cW {
		ge = dx
		gf = gm
		S = it
		goto aC
	}
	if guarded && uint64(z+base.I64_extend_i32_u(cW)<<3) >= m.MaxMem || !guarded && uint64(z+base.I64_extend_i32_u(cW)<<3)|(m.MemSize.Load()-uint64(z+base.I64_extend_i32_u(cW)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(z+base.I64_extend_i32_u(cW)<<3))) = dx
	m.StepsLeft = b - 1
	Fn8174(m, l2, z, l4)
	a = m.M
	b = m.StepsLeft
	m.G0 = z + 144
	if l != 0 {
		o = l0
		dL = l1
		dM = l3
		dN = l4
		h = c
		O = g
		i = d
		aq = l
		goto p
	}
	ai = c + 240
	base.MemoryFill64(m, ai, int32(0), int64(144))
	eq = int32(*(*uint8)(unsafe.Add(a, uint64(l4+32))))
	gp = 0
	rj = 1
	b4 = base.I64_extend_i32_u(eq<<(uint(rj)%32) - rj)
	ml = base.I64_extend_i32_u(eq)
	gq = c
	gr = gp
	gs = gp
	aj = gp
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gt = aj + 1
	if uint64(ml) <= uint64(aj) {
		goto aN
	}
	iu = 0
aO:
	gu = base.I64_extend_i32_u(iu)
	if uint64(aj) < uint64(gu) {
		goto q
	}
	if uint32(eq) <= uint32(iu) {
		goto q
	}
	gv = gu << 3
	if guarded {
		if uint64(l3+gv) >= m.MaxMem {
			panic(oob{})
		}
	}
	mm = 0
	dy = gs
	gw = gr
	gx = gu
	b5 = l3 + gv
	bw = gq - gv
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(bw) >= m.MaxMem || !guarded && uint64(bw)|(m.MemSize.Load()-uint64(bw+8)) >= 1<<48 {
		panic(oob{})
	}
	mn = *(*int64)(unsafe.Add(a, uint64(bw)))
	dz = 32
	mo = int64(uint64(mn) >> (uint(dz) % 64))
	if !guarded && uint64(b5)|(m.MemSize.Load()-uint64(b5+8)) >= 1<<48 {
		panic(oob{})
	}
	mp = *(*int64)(unsafe.Add(a, uint64(b5)))
	mq = 4294967295
	mr = mp & mq
	ms = mo * mr
	mt = mn & mq
	mu = int64(uint64(mp) >> (uint(dz) % 64))
	mv = mt * mr
	gy = ms + mt*mu + int64(uint64(mv)>>(uint(dz)%64))
	mw = mo * mu
	if uint64(gy) < uint64(ms) {
		goto aQ
	}
	mx = mw
aR:
	dA = mv&4294967295 + gw + gy<<32
	rk = base.B2i32(uint64(dA) < uint64(gw))
	b6 = int64(uint64(gy)>>(uint(dz)%64)) + dy + mx + base.I64_extend_i32_u(rk)
	gz = mm + base.I64_extend_i32_u(base.B2i32(uint64(b6) < uint64(dy))|rk&base.B2i32(b6 == dy))
	if uint64(aj) <= uint64(gx) {
		dB = b6
		gA = dA
		gB = gz
		goto r
	}
	my = 8
	mz = gx + 1
	if uint64(mz) < uint64(ml) {
		mm = gz
		dy = b6
		gw = dA
		gx = mz
		b5 = b5 + my
		bw = bw - my
		goto aP
	}
	dB = b6
	gA = dA
	gB = gz
r:
	if guarded && uint64(ai+aj<<3) >= m.MaxMem || !guarded && uint64(ai+aj<<3)|(m.MemSize.Load()-uint64(ai+aj<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ai+aj<<3))) = gA
	if gt != b4 {
		gq = gq + 8
		gr = dB
		gs = gB
		aj = gt
		goto aM
	}
	if guarded && uint64(ai+b4<<3) >= m.MaxMem || !guarded && uint64(ai+b4<<3)|(m.MemSize.Load()-uint64(ai+b4<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ai+b4<<3))) = dB
	m.StepsLeft = b - 1
	Fn8174(m, l3, c+240, l4)
	a = m.M
	b = m.StepsLeft
	pJ = l0
	pK = l1
	bi = l4
	d3 = c
	pL = g
	pM = d
	rT = l
aS:
	aS = d3 + 160
	pN = 0
	rU = 0
	tn = m.G0
	pO = 144
	K = tn - pO
	m.G0 = K
	base.MemoryFill64(m, K, rU, pO)
	if guarded && uint64(bi+32) >= m.MaxMem || !guarded && uint64(bi+32)|(m.MemSize.Load()-uint64(bi+32+1)) >= 1<<48 {
		panic(oob{})
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint64(bi+32))))
	rV = 1
	c0 = iI<<(uint(rV)%32) - rV
	hP = pN
	hQ = pN
	W = rU
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iJ = W + 1
	if uint32(iI) <= uint32(W) {
		goto aU
	}
	eC = 0
aV:
	if W < eC {
		goto aW
	}
	d4 = 0
	cL = hQ
	hR = hP
	a7 = eC
	a8 = W - eC
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a8 < a7 {
		goto aY
	}
	aT = 3
	if guarded && uint64(aS+base.I64_extend_i32_s(a8)<<(uint(aT)%64)) >= m.MaxMem || !guarded && uint64(aS+base.I64_extend_i32_s(a8)<<(uint(aT)%64))|(m.MemSize.Load()-uint64(aS+base.I64_extend_i32_s(a8)<<(uint(aT)%64)+8)) >= 1<<48 {
		panic(oob{})
	}
	pP = *(*int64)(unsafe.Add(a, uint64(aS+base.I64_extend_i32_s(a8)<<(uint(aT)%64))))
	hS = 32
	pQ = int64(uint64(pP) >> (uint(hS) % 64))
	if guarded && uint64(aS+base.I64_extend_i32_s(a7)<<(uint(aT)%64)) >= m.MaxMem || !guarded && uint64(aS+base.I64_extend_i32_s(a7)<<(uint(aT)%64))|(m.MemSize.Load()-uint64(aS+base.I64_extend_i32_s(a7)<<(uint(aT)%64)+8)) >= 1<<48 {
		panic(oob{})
	}
	pR = *(*int64)(unsafe.Add(a, uint64(aS+base.I64_extend_i32_s(a7)<<(uint(aT)%64))))
	pS = int64(uint64(pR) >> (uint(hS) % 64))
	pT = pQ * pS
	pU = 4294967295
	pV = pR & pU
	pW = pQ * pV
	pX = pP & pU
	pY = pX * pV
	hT = pW + pX*pS + int64(uint64(pY)>>(uint(hS)%64))
	if uint64(hT) < uint64(pW) {
		goto aZ
	}
	pZ = pT
a0:
	p0 = 32
	hU = pZ + int64(uint64(hT)>>(uint(p0)%64))
	p1 = hT << (uint(p0) % 64)
	p2 = p1 | pY&4294967295
	if a8 <= a7 {
		goto a1
	}
	p3 = 1
	p4 = 63
	hV = p2 << (uint(p3) % 64)
	p5 = int64(uint64(hU)>>(uint(p4)%64)) + d4
	p6 = hU<<(uint(p3)%64) | int64(uint64(p1)>>(uint(p4)%64))
a2:
	hW = hV + hR
	rW = base.B2i32(uint64(hW) < uint64(hV))
	d5 = base.I64_extend_i32_u(rW) + (p6 + cL)
	p7 = p5 + base.I64_extend_i32_u(base.B2i32(uint64(d5) < uint64(cL))|rW&base.B2i32(d5 == cL))
	rX = 1
	rY = a7 + rX
	if rY <= W {
		d4 = p7
		cL = d5
		hR = hW
		a7 = rY
		a8 = a8 - rX
		goto aX
	}
	d6 = d5
	hX = p7
	hY = hW
s:
	if guarded && uint64(K+base.I64_extend_i32_s(W)<<3) >= m.MaxMem || !guarded && uint64(K+base.I64_extend_i32_s(W)<<3)|(m.MemSize.Load()-uint64(K+base.I64_extend_i32_s(W)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(K+base.I64_extend_i32_s(W)<<3))) = hY
	if iJ != c0 {
		hP = d6
		hQ = hX
		W = iJ
		goto aT
	}
	if guarded && uint64(K+base.I64_extend_i32_u(c0)<<3) >= m.MaxMem || !guarded && uint64(K+base.I64_extend_i32_u(c0)<<3)|(m.MemSize.Load()-uint64(K+base.I64_extend_i32_u(c0)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(K+base.I64_extend_i32_u(c0)<<3))) = d6
	m.StepsLeft = b - 1
	Fn8174(m, d3, K, bi)
	a = m.M
	b = m.StepsLeft
	m.G0 = K + 144
	bj = pJ
	am = pK
	aU = bi
	j = d3
	Q = pL
	an = pM
	bm = rT
d:
	ao = j + 240
	base.MemoryFill64(m, ao, int32(0), int64(144))
	if guarded && uint64(aU+32) >= m.MaxMem || !guarded && uint64(aU+32)|(m.MemSize.Load()-uint64(aU+32+1)) >= 1<<48 {
		panic(oob{})
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint64(aU+32))))
	hZ = 0
	rZ = 1
	cM = base.I64_extend_i32_u(eD<<(uint(rZ)%32) - rZ)
	p8 = base.I64_extend_i32_u(eD)
	h0 = j + 160
	h1 = hZ
	h2 = hZ
	ap = hZ
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h3 = ap + 1
	if uint64(p8) <= uint64(ap) {
		goto a4
	}
	iK = 0
a5:
	h4 = base.I64_extend_i32_u(iK)
	if uint64(ap) < uint64(h4) {
		goto t
	}
	if uint32(eD) <= uint32(iK) {
		goto t
	}
	h5 = h4 << 3
	if guarded {
		if uint64(j+80+h5) >= m.MaxMem {
			panic(oob{})
		}
	}
	p9 = 0
	d7 = h2
	h6 = h1
	h7 = h4
	cN = j + 80 + h5
	by = h0 - h5
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(by) >= m.MaxMem || !guarded && uint64(by)|(m.MemSize.Load()-uint64(by+8)) >= 1<<48 {
		panic(oob{})
	}
	qa = *(*int64)(unsafe.Add(a, uint64(by)))
	d8 = 32
	qb = int64(uint64(qa) >> (uint(d8) % 64))
	if !guarded && uint64(cN)|(m.MemSize.Load()-uint64(cN+8)) >= 1<<48 {
		panic(oob{})
	}
	qc = *(*int64)(unsafe.Add(a, uint64(cN)))
	qd = 4294967295
	qe = qc & qd
	qf = qb * qe
	qg = qa & qd
	qh = int64(uint64(qc) >> (uint(d8) % 64))
	qi = qg * qe
	h8 = qf + qg*qh + int64(uint64(qi)>>(uint(d8)%64))
	qj = qb * qh
	if uint64(h8) < uint64(qf) {
		goto a7
	}
	qk = qj
a8:
	d9 = qi&4294967295 + h6 + h8<<32
	r0 = base.B2i32(uint64(d9) < uint64(h6))
	cO = int64(uint64(h8)>>(uint(d8)%64)) + d7 + qk + base.I64_extend_i32_u(r0)
	h9 = p9 + base.I64_extend_i32_u(base.B2i32(uint64(cO) < uint64(d7))|r0&base.B2i32(cO == d7))
	if uint64(ap) <= uint64(h7) {
		ea = cO
		ia = d9
		ib = h9
		goto u
	}
	ql = 8
	qm = h7 + 1
	if uint64(qm) < uint64(p8) {
		p9 = h9
		d7 = cO
		h6 = d9
		h7 = qm
		cN = cN + ql
		by = by - ql
		goto a6
	}
	ea = cO
	ia = d9
	ib = h9
u:
	if guarded && uint64(ao+ap<<3) >= m.MaxMem || !guarded && uint64(ao+ap<<3)|(m.MemSize.Load()-uint64(ao+ap<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ao+ap<<3))) = ia
	if h3 != cM {
		h0 = h0 + 8
		h1 = ea
		h2 = ib
		ap = h3
		goto a3
	}
	if guarded && uint64(ao+cM<<3) >= m.MaxMem || !guarded && uint64(ao+cM<<3)|(m.MemSize.Load()-uint64(ao+cM<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ao+cM<<3))) = ea
	m.StepsLeft = b - 1
	Fn8174(m, j+80, j+240, aU)
	a = m.M
	b = m.StepsLeft
	if bm == 0 {
		goto v
	}
	tE = base.B2i32(Q == 1)
	if Q == 1 {
		goto a9
	}
	qo = 0
	if guarded {
		if uint64(j+80) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(am) >= m.MaxMem {
			panic(oob{})
		}
	}
	aV = j + 80
	bk = am
	qp = qo
	qq = qo
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(aV)|(m.MemSize.Load()-uint64(aV+8)) >= 1<<48 {
		panic(oob{})
	}
	qr = *(*int64)(unsafe.Add(a, uint64(aV)))
	if !guarded && uint64(bk)|(m.MemSize.Load()-uint64(bk+8)) >= 1<<48 {
		panic(oob{})
	}
	to = *(*int64)(unsafe.Add(a, uint64(bk)))
	ic = qr - to
	qs = ic - qq
	*(*int64)(unsafe.Add(a, uint64(bk))) = qs
	eb = 8
	ec = bk + eb
	if !guarded && uint64(aV+eb)|(m.MemSize.Load()-uint64(aV+eb+8)) >= 1<<48 {
		panic(oob{})
	}
	qt = *(*int64)(unsafe.Add(a, uint64(aV+eb)))
	if !guarded && uint64(ec)|(m.MemSize.Load()-uint64(ec+8)) >= 1<<48 {
		panic(oob{})
	}
	tp = *(*int64)(unsafe.Add(a, uint64(ec)))
	id = qt - tp
	qu = id - base.I64_extend_i32_u(base.B2i32(uint64(ic) < uint64(qs))|base.B2i32(uint64(qr) < uint64(ic)))
	*(*int64)(unsafe.Add(a, uint64(ec))) = qu
	r1 = base.B2i32(uint64(qt) < uint64(id)) | base.B2i32(uint64(id) < uint64(qu))
	qv = base.I64_extend_i32_u(r1)
	qw = 16
	ie = qp + 2
	if Q&254 != ie {
		aV = aV + qw
		bk = bk + qw
		qp = ie
		qq = qv
		goto ba
	}
	if Q&1 == 0 {
		r2 = r1
		goto bb
	}
	qx = ie
	qy = qv
bc:
	cP = qx << 3
	cQ = am + cP
	if guarded && uint64(j+80+cP) >= m.MaxMem || !guarded && uint64(j+80+cP)|(m.MemSize.Load()-uint64(j+80+cP+8)) >= 1<<48 {
		panic(oob{})
	}
	qz = *(*int64)(unsafe.Add(a, uint64(j+80+cP)))
	if guarded && uint64(cQ) >= m.MaxMem || !guarded && uint64(cQ)|(m.MemSize.Load()-uint64(cQ+8)) >= 1<<48 {
		panic(oob{})
	}
	tq = *(*int64)(unsafe.Add(a, uint64(cQ)))
	ig = qz - tq
	qA = ig - qy
	*(*int64)(unsafe.Add(a, uint64(cQ))) = qA
	r2 = base.B2i32(uint64(qz) < uint64(ig)) | base.B2i32(uint64(ig) < uint64(qA))
bb:
	if r2 == 0 {
		goto w
	}
	if Q == 1 {
		goto bd
	}
	qC = 0
	if guarded {
		if uint64(am) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(an) >= m.MaxMem {
			panic(oob{})
		}
	}
	aW = an
	bl = am
	qD = qC
	qE = qC
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(bl)|(m.MemSize.Load()-uint64(bl+8)) >= 1<<48 {
		panic(oob{})
	}
	qF = *(*int64)(unsafe.Add(a, uint64(bl)))
	if !guarded && uint64(aW)|(m.MemSize.Load()-uint64(aW+8)) >= 1<<48 {
		panic(oob{})
	}
	tr = *(*int64)(unsafe.Add(a, uint64(aW)))
	ih = qF + tr
	qG = ih + qE
	*(*int64)(unsafe.Add(a, uint64(bl))) = qG
	ed = 8
	ee = bl + ed
	if !guarded && uint64(ee)|(m.MemSize.Load()-uint64(ee+8)) >= 1<<48 {
		panic(oob{})
	}
	qH = *(*int64)(unsafe.Add(a, uint64(ee)))
	if !guarded && uint64(aW+ed)|(m.MemSize.Load()-uint64(aW+ed+8)) >= 1<<48 {
		panic(oob{})
	}
	ts = *(*int64)(unsafe.Add(a, uint64(aW+ed)))
	ii = qH + ts
	qI = ii + base.I64_extend_i32_u(base.B2i32(uint64(ih) < uint64(qF))|base.B2i32(uint64(qG) < uint64(ih)))
	*(*int64)(unsafe.Add(a, uint64(ee))) = qI
	qJ = base.I64_extend_i32_u(base.B2i32(uint64(ii) < uint64(qH)) | base.B2i32(uint64(qI) < uint64(ii)))
	qK = 16
	ij = qD + 2
	if Q&254 != ij {
		aW = aW + qK
		bl = bl + qK
		qD = ij
		qE = qJ
		goto be
	}
	if Q&1 == 0 {
		goto w
	}
	qL = ij
	qM = qJ
bf:
	cR = qL << 3
	cS = am + cR
	if guarded && uint64(cS) >= m.MaxMem || !guarded && uint64(cS)|(m.MemSize.Load()-uint64(cS+8)) >= 1<<48 {
		panic(oob{})
	}
	tt = *(*int64)(unsafe.Add(a, uint64(cS)))
	if guarded && uint64(cR+an) >= m.MaxMem || !guarded && uint64(cR+an)|(m.MemSize.Load()-uint64(cR+an+8)) >= 1<<48 {
		panic(oob{})
	}
	tu = *(*int64)(unsafe.Add(a, uint64(cR+an)))
	*(*int64)(unsafe.Add(a, uint64(cS))) = tt + tu + qM
w:
	r3 = bm & 3
	r4 = 0
	if 4 <= uint32(bm) {
		goto bg
	}
	r6 = r4
bh:
	eg = base.I64_extend_i32_u(r6) << 3
	if guarded {
		if uint64(eg+j) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(bj+eg) >= m.MaxMem {
			panic(oob{})
		}
	}
	cT = bj + eg
	cU = eg + j
	r7 = r3
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(cU)|(m.MemSize.Load()-uint64(cU+8)) >= 1<<48 {
		panic(oob{})
	}
	tz = *(*int64)(unsafe.Add(a, uint64(cU)))
	if !guarded && uint64(cT)|(m.MemSize.Load()-uint64(cT+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cT))) = tz
	qN = 8
	r8 = r7 - 1
	if r8 != 0 {
		cT = cT + qN
		cU = cU + qN
		r7 = r8
		goto bi
	}
v:
	m.G0 = j + 384
	m.StepsLeft = b
	return
K:
	iT = c1
	iU = c1
	goto N
O:
	iX = 0
	i7 = iX
	i8 = iX
	goto Q
S:
	ei = il - ik
	goto T
U:
	c6 = eO
	eV = 0
	eW = eN
	goto e
W:
	c6 = bE
	eV = c4
	eW = eP
	goto e
X:
	jl = jf + 4294967296
	goto Y
Z:
	eT = jo
	jr = c4
	js = eS
	goto aa
f:
	da = e0
	e8 = eZ
	e9 = 0
	goto g
ac:
	im = base.I32_wrap_i64(e1) - ej
	goto ad
af:
	jG = jF + 4294967296
	goto ag
h:
	de = fd
	fl = fc
	fm = 0
	goto i
ai:
	in = base.I32_wrap_i64(fe) - ek
	goto aj
al:
	jV = jU + 4294967296
	goto am
a:
	ak = e + 240
	base.MemoryFill64(m, ak, int32(0), int64(144))
	if guarded && uint64(p+32) >= m.MaxMem || !guarded && uint64(p+32)|(m.MemSize.Load()-uint64(p+32+1)) >= 1<<48 {
		panic(oob{})
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint64(p+32))))
	hb = 0
	rC = 1
	cl = base.I64_extend_i32_u(ev<<(uint(rC)%32) - rC)
	n8 = base.I64_extend_i32_u(ev)
	hc = e
	hd = hb
	he = hb
	al = hb
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hf = al + 1
	if uint64(n8) <= uint64(al) {
		goto bk
	}
	iB = 0
bl:
	hg = base.I64_extend_i32_u(iB)
	if uint64(al) < uint64(hg) {
		goto x
	}
	if uint32(ev) <= uint32(iB) {
		goto x
	}
	hh = hg << 3
	if guarded {
		if uint64(F+hh) >= m.MaxMem {
			panic(oob{})
		}
	}
	n9 = 0
	dS = he
	hi = hd
	hj = hg
	cm = F + hh
	bx = hc - hh
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(bx) >= m.MaxMem || !guarded && uint64(bx)|(m.MemSize.Load()-uint64(bx+8)) >= 1<<48 {
		panic(oob{})
	}
	oa = *(*int64)(unsafe.Add(a, uint64(bx)))
	dT = 32
	ob = int64(uint64(oa) >> (uint(dT) % 64))
	if !guarded && uint64(cm)|(m.MemSize.Load()-uint64(cm+8)) >= 1<<48 {
		panic(oob{})
	}
	oc = *(*int64)(unsafe.Add(a, uint64(cm)))
	od = 4294967295
	oe = oc & od
	of = ob * oe
	og = oa & od
	oh = int64(uint64(oc) >> (uint(dT) % 64))
	oi = og * oe
	hk = of + og*oh + int64(uint64(oi)>>(uint(dT)%64))
	oj = ob * oh
	if uint64(hk) < uint64(of) {
		goto bn
	}
	ok = oj
bo:
	dU = oi&4294967295 + hi + hk<<32
	rD = base.B2i32(uint64(dU) < uint64(hi))
	cn = int64(uint64(hk)>>(uint(dT)%64)) + dS + ok + base.I64_extend_i32_u(rD)
	hl = n9 + base.I64_extend_i32_u(base.B2i32(uint64(cn) < uint64(dS))|rD&base.B2i32(cn == dS))
	if uint64(al) <= uint64(hj) {
		dV = cn
		hm = dU
		hn = hl
		goto y
	}
	ol = 8
	om = hj + 1
	if uint64(om) < uint64(n8) {
		n9 = hl
		dS = cn
		hi = dU
		hj = om
		cm = cm + ol
		bx = bx - ol
		goto bm
	}
	dV = cn
	hm = dU
	hn = hl
y:
	if guarded && uint64(ak+al<<3) >= m.MaxMem || !guarded && uint64(ak+al<<3)|(m.MemSize.Load()-uint64(ak+al<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ak+al<<3))) = hm
	if hf != cl {
		hc = hc + 8
		hd = dV
		he = hn
		al = hf
		goto bj
	}
	if guarded && uint64(ak+cl<<3) >= m.MaxMem || !guarded && uint64(ak+cl<<3)|(m.MemSize.Load()-uint64(ak+cl<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ak+cl<<3))) = dV
	m.StepsLeft = b - 1
	Fn8174(m, F, e+240, p)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		pJ = k
		pK = r
		bi = p
		d3 = e
		pL = q
		pM = f
		rT = n
		goto aS
	}
	tD = base.B2i32(q == 1)
	if q == 1 {
		goto bp
	}
	oo = 0
	if guarded {
		if uint64(F) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(r) >= m.MaxMem {
			panic(oob{})
		}
	}
	aM = r
	bg = F
	op = oo
	oq = oo
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(bg)|(m.MemSize.Load()-uint64(bg+8)) >= 1<<48 {
		panic(oob{})
	}
	or = *(*int64)(unsafe.Add(a, uint64(bg)))
	if !guarded && uint64(aM)|(m.MemSize.Load()-uint64(aM+8)) >= 1<<48 {
		panic(oob{})
	}
	s1 = *(*int64)(unsafe.Add(a, uint64(aM)))
	ho = or - s1
	os = ho - oq
	*(*int64)(unsafe.Add(a, uint64(bg))) = os
	dW = 8
	dX = bg + dW
	if !guarded && uint64(dX)|(m.MemSize.Load()-uint64(dX+8)) >= 1<<48 {
		panic(oob{})
	}
	ot = *(*int64)(unsafe.Add(a, uint64(dX)))
	if !guarded && uint64(aM+dW)|(m.MemSize.Load()-uint64(aM+dW+8)) >= 1<<48 {
		panic(oob{})
	}
	s2 = *(*int64)(unsafe.Add(a, uint64(aM+dW)))
	hp = ot - s2
	ou = hp - base.I64_extend_i32_u(base.B2i32(uint64(ho) < uint64(os))|base.B2i32(uint64(or) < uint64(ho)))
	*(*int64)(unsafe.Add(a, uint64(dX))) = ou
	rE = base.B2i32(uint64(ot) < uint64(hp)) | base.B2i32(uint64(hp) < uint64(ou))
	ov = base.I64_extend_i32_u(rE)
	ow = 16
	hq = op + 2
	if q&254 != hq {
		aM = aM + ow
		bg = bg + ow
		op = hq
		oq = ov
		goto bq
	}
	if q&1 == 0 {
		rF = rE
		goto br
	}
	ox = hq
	oy = ov
bs:
	co = ox << 3
	cp = F + co
	if guarded && uint64(cp) >= m.MaxMem || !guarded && uint64(cp)|(m.MemSize.Load()-uint64(cp+8)) >= 1<<48 {
		panic(oob{})
	}
	oz = *(*int64)(unsafe.Add(a, uint64(cp)))
	if guarded && uint64(r+co) >= m.MaxMem || !guarded && uint64(r+co)|(m.MemSize.Load()-uint64(r+co+8)) >= 1<<48 {
		panic(oob{})
	}
	s3 = *(*int64)(unsafe.Add(a, uint64(r+co)))
	hr = oz - s3
	oA = hr - oy
	*(*int64)(unsafe.Add(a, uint64(cp))) = oA
	rF = base.B2i32(uint64(oz) < uint64(hr)) | base.B2i32(uint64(hr) < uint64(oA))
br:
	if rF == 0 {
		goto z
	}
	if q == 1 {
		goto bt
	}
	oC = 0
	if guarded {
		if uint64(F) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(f) >= m.MaxMem {
			panic(oob{})
		}
	}
	aN = f
	bh = F
	oD = oC
	oE = oC
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(bh)|(m.MemSize.Load()-uint64(bh+8)) >= 1<<48 {
		panic(oob{})
	}
	oF = *(*int64)(unsafe.Add(a, uint64(bh)))
	if !guarded && uint64(aN)|(m.MemSize.Load()-uint64(aN+8)) >= 1<<48 {
		panic(oob{})
	}
	s4 = *(*int64)(unsafe.Add(a, uint64(aN)))
	hs = oF + s4
	oG = hs + oE
	*(*int64)(unsafe.Add(a, uint64(bh))) = oG
	dY = 8
	dZ = bh + dY
	if !guarded && uint64(dZ)|(m.MemSize.Load()-uint64(dZ+8)) >= 1<<48 {
		panic(oob{})
	}
	oH = *(*int64)(unsafe.Add(a, uint64(dZ)))
	if !guarded && uint64(aN+dY)|(m.MemSize.Load()-uint64(aN+dY+8)) >= 1<<48 {
		panic(oob{})
	}
	s5 = *(*int64)(unsafe.Add(a, uint64(aN+dY)))
	ht = oH + s5
	oI = ht + base.I64_extend_i32_u(base.B2i32(uint64(hs) < uint64(oF))|base.B2i32(uint64(oG) < uint64(hs)))
	*(*int64)(unsafe.Add(a, uint64(dZ))) = oI
	oJ = base.I64_extend_i32_u(base.B2i32(uint64(ht) < uint64(oH)) | base.B2i32(uint64(oI) < uint64(ht)))
	oK = 16
	hu = oD + 2
	if q&254 != hu {
		aN = aN + oK
		bh = bh + oK
		oD = hu
		oE = oJ
		goto bu
	}
	if q&1 == 0 {
		goto z
	}
	oL = hu
	oM = oJ
bv:
	cq = oL << 3
	cr = F + cq
	if guarded && uint64(cr) >= m.MaxMem || !guarded && uint64(cr)|(m.MemSize.Load()-uint64(cr+8)) >= 1<<48 {
		panic(oob{})
	}
	s6 = *(*int64)(unsafe.Add(a, uint64(cr)))
	if guarded && uint64(cq+f) >= m.MaxMem || !guarded && uint64(cq+f)|(m.MemSize.Load()-uint64(cq+f+8)) >= 1<<48 {
		panic(oob{})
	}
	s7 = *(*int64)(unsafe.Add(a, uint64(cq+f)))
	*(*int64)(unsafe.Add(a, uint64(cr))) = s6 + s7 + oM
z:
	aO = e + 160
	oN = 0
	rG = 0
	s8 = m.G0
	oO = 144
	G = s8 - oO
	m.G0 = G
	base.MemoryFill64(m, G, rG, oO)
	iC = int32(*(*uint8)(unsafe.Add(a, uint64(p+32))))
	rH = 1
	cZ = iC<<(uint(rH)%32) - rH
	hv = oN
	hw = oN
	V = rG
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iD = V + 1
	if uint32(iC) <= uint32(V) {
		goto bx
	}
	ew = 0
by:
	if V < ew {
		goto bz
	}
	d0 = 0
	cs = hw
	hx = hv
	a5 = ew
	a6 = V - ew
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a6 < a5 {
		goto bB
	}
	aP = 3
	if guarded && uint64(aO+base.I64_extend_i32_s(a6)<<(uint(aP)%64)) >= m.MaxMem || !guarded && uint64(aO+base.I64_extend_i32_s(a6)<<(uint(aP)%64))|(m.MemSize.Load()-uint64(aO+base.I64_extend_i32_s(a6)<<(uint(aP)%64)+8)) >= 1<<48 {
		panic(oob{})
	}
	oP = *(*int64)(unsafe.Add(a, uint64(aO+base.I64_extend_i32_s(a6)<<(uint(aP)%64))))
	hy = 32
	oQ = int64(uint64(oP) >> (uint(hy) % 64))
	if guarded && uint64(aO+base.I64_extend_i32_s(a5)<<(uint(aP)%64)) >= m.MaxMem || !guarded && uint64(aO+base.I64_extend_i32_s(a5)<<(uint(aP)%64))|(m.MemSize.Load()-uint64(aO+base.I64_extend_i32_s(a5)<<(uint(aP)%64)+8)) >= 1<<48 {
		panic(oob{})
	}
	oR = *(*int64)(unsafe.Add(a, uint64(aO+base.I64_extend_i32_s(a5)<<(uint(aP)%64))))
	oS = int64(uint64(oR) >> (uint(hy) % 64))
	oT = oQ * oS
	oU = 4294967295
	oV = oR & oU
	oW = oQ * oV
	oX = oP & oU
	oY = oX * oV
	hz = oW + oX*oS + int64(uint64(oY)>>(uint(hy)%64))
	if uint64(hz) < uint64(oW) {
		goto bC
	}
	oZ = oT
bD:
	o0 = 32
	hA = oZ + int64(uint64(hz)>>(uint(o0)%64))
	o1 = hz << (uint(o0) % 64)
	o2 = o1 | oY&4294967295
	if a6 <= a5 {
		goto bE
	}
	o3 = 1
	o4 = 63
	hB = o2 << (uint(o3) % 64)
	o5 = int64(uint64(hA)>>(uint(o4)%64)) + d0
	o6 = hA<<(uint(o3)%64) | int64(uint64(o1)>>(uint(o4)%64))
bF:
	hC = hB + hx
	rI = base.B2i32(uint64(hC) < uint64(hB))
	d1 = base.I64_extend_i32_u(rI) + (o6 + cs)
	o7 = o5 + base.I64_extend_i32_u(base.B2i32(uint64(d1) < uint64(cs))|rI&base.B2i32(d1 == cs))
	rJ = 1
	rK = a5 + rJ
	if rK <= V {
		d0 = o7
		cs = d1
		hx = hC
		a5 = rK
		a6 = a6 - rJ
		goto bA
	}
	d2 = d1
	hD = o7
	hE = hC
A:
	if guarded && uint64(G+base.I64_extend_i32_s(V)<<3) >= m.MaxMem || !guarded && uint64(G+base.I64_extend_i32_s(V)<<3)|(m.MemSize.Load()-uint64(G+base.I64_extend_i32_s(V)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(G+base.I64_extend_i32_s(V)<<3))) = hE
	if iD != cZ {
		hv = d2
		hw = hD
		V = iD
		goto bw
	}
	if guarded && uint64(G+base.I64_extend_i32_u(cZ)<<3) >= m.MaxMem || !guarded && uint64(G+base.I64_extend_i32_u(cZ)<<3)|(m.MemSize.Load()-uint64(G+base.I64_extend_i32_u(cZ)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(G+base.I64_extend_i32_u(cZ)<<3))) = d2
	m.StepsLeft = b - 1
	Fn8174(m, e, G, p)
	a = m.M
	b = m.StepsLeft
	m.G0 = G + 144
	ex = n - 1
	if ex == 0 {
		goto bG
	}
	o8 = 0
	ey = 0
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o9 = 3
	ct = base.I64_extend_i32_s(ey) << (uint(o9) % 64)
	cu = e + ct
	if guarded && uint64(cu) >= m.MaxMem || !guarded && uint64(cu)|(m.MemSize.Load()-uint64(cu+8)) >= 1<<48 {
		panic(oob{})
	}
	pa = *(*int64)(unsafe.Add(a, uint64(cu)))
	aQ = e + 80
	if guarded && uint64(aQ+ct) >= m.MaxMem || !guarded && uint64(aQ+ct)|(m.MemSize.Load()-uint64(aQ+ct+8)) >= 1<<48 {
		panic(oob{})
	}
	s9 = *(*int64)(unsafe.Add(a, uint64(aQ+ct)))
	hF = pa - s9
	pb = hF - o8
	*(*int64)(unsafe.Add(a, uint64(cu))) = pb
	cv = base.I64_extend_i32_s(ey+1) << (uint(o9) % 64)
	cw = e + cv
	if guarded && uint64(cw) >= m.MaxMem || !guarded && uint64(cw)|(m.MemSize.Load()-uint64(cw+8)) >= 1<<48 {
		panic(oob{})
	}
	pc = *(*int64)(unsafe.Add(a, uint64(cw)))
	if guarded && uint64(aQ+cv) >= m.MaxMem || !guarded && uint64(aQ+cv)|(m.MemSize.Load()-uint64(aQ+cv+8)) >= 1<<48 {
		panic(oob{})
	}
	ta = *(*int64)(unsafe.Add(a, uint64(aQ+cv)))
	hG = pc - ta
	pd = hG - base.I64_extend_i32_u(base.B2i32(uint64(hF) < uint64(pb))|base.B2i32(uint64(pa) < uint64(hF)))
	*(*int64)(unsafe.Add(a, uint64(cw))) = pd
	rL = base.B2i32(uint64(hG) < uint64(pd)) | base.B2i32(uint64(pc) < uint64(hG))
	pe = base.I64_extend_i32_u(rL)
	iE = ey + 2
	if n&254 != iE {
		o8 = pe
		ey = iE
		goto bH
	}
	if n&1 == 0 {
		rN = rL
		goto bI
	}
	pf = pe
	rM = iE
bJ:
	cx = base.I64_extend_i32_s(rM) << 3
	cy = e + cx
	if guarded && uint64(cy) >= m.MaxMem || !guarded && uint64(cy)|(m.MemSize.Load()-uint64(cy+8)) >= 1<<48 {
		panic(oob{})
	}
	pg = *(*int64)(unsafe.Add(a, uint64(cy)))
	if guarded && uint64(e+80+cx) >= m.MaxMem || !guarded && uint64(e+80+cx)|(m.MemSize.Load()-uint64(e+80+cx+8)) >= 1<<48 {
		panic(oob{})
	}
	tb = *(*int64)(unsafe.Add(a, uint64(e+80+cx)))
	hH = pg - tb
	ph = hH - pf
	*(*int64)(unsafe.Add(a, uint64(cy))) = ph
	rN = base.B2i32(uint64(pg) < uint64(hH)) | base.B2i32(uint64(hH) < uint64(ph))
bI:
	if rN == 0 {
		goto B
	}
	if ex == 0 {
		goto bK
	}
	pi = 0
	ez = 0
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pj = 3
	cz = base.I64_extend_i32_s(ez) << (uint(pj) % 64)
	cA = e + cz
	if guarded && uint64(cA) >= m.MaxMem || !guarded && uint64(cA)|(m.MemSize.Load()-uint64(cA+8)) >= 1<<48 {
		panic(oob{})
	}
	pk = *(*int64)(unsafe.Add(a, uint64(cA)))
	if guarded && uint64(cz+f) >= m.MaxMem || !guarded && uint64(cz+f)|(m.MemSize.Load()-uint64(cz+f+8)) >= 1<<48 {
		panic(oob{})
	}
	tc = *(*int64)(unsafe.Add(a, uint64(cz+f)))
	hI = pk + tc
	pl = hI + pi
	*(*int64)(unsafe.Add(a, uint64(cA))) = pl
	cB = base.I64_extend_i32_s(ez+1) << (uint(pj) % 64)
	cC = e + cB
	if guarded && uint64(cC) >= m.MaxMem || !guarded && uint64(cC)|(m.MemSize.Load()-uint64(cC+8)) >= 1<<48 {
		panic(oob{})
	}
	pm = *(*int64)(unsafe.Add(a, uint64(cC)))
	if guarded && uint64(cB+f) >= m.MaxMem || !guarded && uint64(cB+f)|(m.MemSize.Load()-uint64(cB+f+8)) >= 1<<48 {
		panic(oob{})
	}
	td = *(*int64)(unsafe.Add(a, uint64(cB+f)))
	hJ = pm + td
	pn = hJ + base.I64_extend_i32_u(base.B2i32(uint64(hI) < uint64(pk))|base.B2i32(uint64(pl) < uint64(hI)))
	*(*int64)(unsafe.Add(a, uint64(cC))) = pn
	po = base.I64_extend_i32_u(base.B2i32(uint64(hJ) < uint64(pm)) | base.B2i32(uint64(pn) < uint64(hJ)))
	iF = ez + 2
	if n&254 != iF {
		pi = po
		ez = iF
		goto bL
	}
	if n&1 == 0 {
		goto B
	}
	pp = po
	rO = iF
bM:
	cD = base.I64_extend_i32_s(rO) << 3
	cE = e + cD
	if guarded && uint64(cE) >= m.MaxMem || !guarded && uint64(cE)|(m.MemSize.Load()-uint64(cE+8)) >= 1<<48 {
		panic(oob{})
	}
	te = *(*int64)(unsafe.Add(a, uint64(cE)))
	if guarded && uint64(cD+f) >= m.MaxMem || !guarded && uint64(cD+f)|(m.MemSize.Load()-uint64(cD+f+8)) >= 1<<48 {
		panic(oob{})
	}
	tf = *(*int64)(unsafe.Add(a, uint64(cD+f)))
	*(*int64)(unsafe.Add(a, uint64(cE))) = te + tf + pp
B:
	if ex == 0 {
		goto bN
	}
	pq = 0
	eA = 0
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pr = 3
	H = base.I64_extend_i32_s(eA) << (uint(pr) % 64)
	aR = e + 80
	if guarded && uint64(H+e) >= m.MaxMem || !guarded && uint64(H+e)|(m.MemSize.Load()-uint64(H+e+8)) >= 1<<48 {
		panic(oob{})
	}
	ps = *(*int64)(unsafe.Add(a, uint64(H+e)))
	if guarded && uint64(k+H) >= m.MaxMem || !guarded && uint64(k+H)|(m.MemSize.Load()-uint64(k+H+8)) >= 1<<48 {
		panic(oob{})
	}
	tg = *(*int64)(unsafe.Add(a, uint64(k+H)))
	hK = ps - tg
	pt = hK - pq
	if guarded && uint64(H+aR) >= m.MaxMem || !guarded && uint64(H+aR)|(m.MemSize.Load()-uint64(H+aR+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(H+aR))) = pt
	I = base.I64_extend_i32_s(eA+1) << (uint(pr) % 64)
	if guarded && uint64(I+e) >= m.MaxMem || !guarded && uint64(I+e)|(m.MemSize.Load()-uint64(I+e+8)) >= 1<<48 {
		panic(oob{})
	}
	pu = *(*int64)(unsafe.Add(a, uint64(I+e)))
	if guarded && uint64(k+I) >= m.MaxMem || !guarded && uint64(k+I)|(m.MemSize.Load()-uint64(k+I+8)) >= 1<<48 {
		panic(oob{})
	}
	th = *(*int64)(unsafe.Add(a, uint64(k+I)))
	hL = pu - th
	pv = hL - base.I64_extend_i32_u(base.B2i32(uint64(hK) < uint64(pt))|base.B2i32(uint64(ps) < uint64(hK)))
	if guarded && uint64(I+aR) >= m.MaxMem || !guarded && uint64(I+aR)|(m.MemSize.Load()-uint64(I+aR+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(I+aR))) = pv
	rP = base.B2i32(uint64(hL) < uint64(pv)) | base.B2i32(uint64(pu) < uint64(hL))
	pw = base.I64_extend_i32_u(rP)
	iG = eA + 2
	if n&254 != iG {
		pq = pw
		eA = iG
		goto bO
	}
	if n&1 == 0 {
		rR = rP
		goto bP
	}
	px = pw
	rQ = iG
bQ:
	J = base.I64_extend_i32_s(rQ) << 3
	if guarded && uint64(J+e) >= m.MaxMem || !guarded && uint64(J+e)|(m.MemSize.Load()-uint64(J+e+8)) >= 1<<48 {
		panic(oob{})
	}
	py = *(*int64)(unsafe.Add(a, uint64(J+e)))
	if guarded && uint64(k+J) >= m.MaxMem || !guarded && uint64(k+J)|(m.MemSize.Load()-uint64(k+J+8)) >= 1<<48 {
		panic(oob{})
	}
	ti = *(*int64)(unsafe.Add(a, uint64(k+J)))
	hM = py - ti
	pz = hM - px
	if guarded && uint64(J+(e+80)) >= m.MaxMem || !guarded && uint64(J+(e+80))|(m.MemSize.Load()-uint64(J+(e+80)+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(J+(e+80)))) = pz
	rR = base.B2i32(uint64(py) < uint64(hM)) | base.B2i32(uint64(hM) < uint64(pz))
bP:
	if rR == 0 {
		bj = k
		am = r
		aU = p
		j = e
		Q = q
		an = f
		bm = n
		goto d
	}
	if ex == 0 {
		goto bR
	}
	pA = 0
	eB = 0
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pB = 3
	cF = base.I64_extend_i32_s(eB) << (uint(pB) % 64)
	pC = e + 80
	cG = cF + pC
	if guarded && uint64(cG) >= m.MaxMem || !guarded && uint64(cG)|(m.MemSize.Load()-uint64(cG+8)) >= 1<<48 {
		panic(oob{})
	}
	pD = *(*int64)(unsafe.Add(a, uint64(cG)))
	if guarded && uint64(cF+f) >= m.MaxMem || !guarded && uint64(cF+f)|(m.MemSize.Load()-uint64(cF+f+8)) >= 1<<48 {
		panic(oob{})
	}
	tj = *(*int64)(unsafe.Add(a, uint64(cF+f)))
	hN = pD + tj
	pE = hN + pA
	*(*int64)(unsafe.Add(a, uint64(cG))) = pE
	cH = base.I64_extend_i32_s(eB+1) << (uint(pB) % 64)
	cI = cH + pC
	if guarded && uint64(cI) >= m.MaxMem || !guarded && uint64(cI)|(m.MemSize.Load()-uint64(cI+8)) >= 1<<48 {
		panic(oob{})
	}
	pF = *(*int64)(unsafe.Add(a, uint64(cI)))
	if guarded && uint64(cH+f) >= m.MaxMem || !guarded && uint64(cH+f)|(m.MemSize.Load()-uint64(cH+f+8)) >= 1<<48 {
		panic(oob{})
	}
	tk = *(*int64)(unsafe.Add(a, uint64(cH+f)))
	hO = pF + tk
	pG = hO + base.I64_extend_i32_u(base.B2i32(uint64(hN) < uint64(pD))|base.B2i32(uint64(pE) < uint64(hN)))
	*(*int64)(unsafe.Add(a, uint64(cI))) = pG
	pH = base.I64_extend_i32_u(base.B2i32(uint64(hO) < uint64(pF)) | base.B2i32(uint64(pG) < uint64(hO)))
	iH = eB + 2
	if n&254 != iH {
		pA = pH
		eB = iH
		goto bS
	}
	if n&1 == 0 {
		bj = k
		am = r
		aU = p
		j = e
		Q = q
		an = f
		bm = n
		goto d
	}
	pI = pH
	rS = iH
bT:
	cJ = base.I64_extend_i32_s(rS) << 3
	cK = cJ + (e + 80)
	if guarded && uint64(cK) >= m.MaxMem || !guarded && uint64(cK)|(m.MemSize.Load()-uint64(cK+8)) >= 1<<48 {
		panic(oob{})
	}
	tl = *(*int64)(unsafe.Add(a, uint64(cK)))
	if guarded && uint64(cJ+f) >= m.MaxMem || !guarded && uint64(cJ+f)|(m.MemSize.Load()-uint64(cJ+f+8)) >= 1<<48 {
		panic(oob{})
	}
	tm = *(*int64)(unsafe.Add(a, uint64(cJ+f)))
	*(*int64)(unsafe.Add(a, uint64(cK))) = tl + tm + pI
	bj = k
	am = r
	aU = p
	j = e
	Q = q
	an = f
	bm = n
	goto d
p:
	tC = base.B2i32(O == 1)
	if O == 1 {
		goto bU
	}
	nr = 0
	if guarded {
		if uint64(l2) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(h+80) >= m.MaxMem {
			panic(oob{})
		}
	}
	be = l2
	aK = h + 80
	ns = nr
	nt = nr
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(be)|(m.MemSize.Load()-uint64(be+8)) >= 1<<48 {
		panic(oob{})
	}
	nu = *(*int64)(unsafe.Add(a, uint64(be)))
	if !guarded && uint64(aK)|(m.MemSize.Load()-uint64(aK+8)) >= 1<<48 {
		panic(oob{})
	}
	sN = *(*int64)(unsafe.Add(a, uint64(aK)))
	gZ = nu - sN
	nv = gZ - ns
	*(*int64)(unsafe.Add(a, uint64(be))) = nv
	dO = 8
	dP = be + dO
	if !guarded && uint64(dP)|(m.MemSize.Load()-uint64(dP+8)) >= 1<<48 {
		panic(oob{})
	}
	nw = *(*int64)(unsafe.Add(a, uint64(dP)))
	if !guarded && uint64(aK+dO)|(m.MemSize.Load()-uint64(aK+dO+8)) >= 1<<48 {
		panic(oob{})
	}
	sO = *(*int64)(unsafe.Add(a, uint64(aK+dO)))
	g0 = nw - sO
	nx = g0 - base.I64_extend_i32_u(base.B2i32(uint64(gZ) < uint64(nv))|base.B2i32(uint64(nu) < uint64(gZ)))
	*(*int64)(unsafe.Add(a, uint64(dP))) = nx
	rv = base.B2i32(uint64(g0) < uint64(nx)) | base.B2i32(uint64(nw) < uint64(g0))
	ny = base.I64_extend_i32_u(rv)
	nz = 16
	g1 = nt + 2
	if O&254 != g1 {
		be = be + nz
		aK = aK + nz
		ns = ny
		nt = g1
		goto bV
	}
	if O&1 == 0 {
		rw = rv
		goto bW
	}
	nA = ny
	nB = g1
bX:
	cb = nB << 3
	cc = l2 + cb
	if guarded && uint64(cc) >= m.MaxMem || !guarded && uint64(cc)|(m.MemSize.Load()-uint64(cc+8)) >= 1<<48 {
		panic(oob{})
	}
	nC = *(*int64)(unsafe.Add(a, uint64(cc)))
	if guarded && uint64(h+80+cb) >= m.MaxMem || !guarded && uint64(h+80+cb)|(m.MemSize.Load()-uint64(h+80+cb+8)) >= 1<<48 {
		panic(oob{})
	}
	sP = *(*int64)(unsafe.Add(a, uint64(h+80+cb)))
	g2 = nC - sP
	nD = g2 - nA
	*(*int64)(unsafe.Add(a, uint64(cc))) = nD
	rw = base.B2i32(uint64(g2) < uint64(nD)) | base.B2i32(uint64(nC) < uint64(g2))
bW:
	if rw == 0 {
		goto C
	}
	if O == 1 {
		goto bY
	}
	nF = 0
	if guarded {
		if uint64(l2) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(i) >= m.MaxMem {
			panic(oob{})
		}
	}
	bf = l2
	aL = i
	nG = nF
	nH = nF
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(bf)|(m.MemSize.Load()-uint64(bf+8)) >= 1<<48 {
		panic(oob{})
	}
	nI = *(*int64)(unsafe.Add(a, uint64(bf)))
	if !guarded && uint64(aL)|(m.MemSize.Load()-uint64(aL+8)) >= 1<<48 {
		panic(oob{})
	}
	sQ = *(*int64)(unsafe.Add(a, uint64(aL)))
	g3 = nI + sQ
	nJ = g3 + nG
	*(*int64)(unsafe.Add(a, uint64(bf))) = nJ
	dQ = 8
	dR = bf + dQ
	if !guarded && uint64(dR)|(m.MemSize.Load()-uint64(dR+8)) >= 1<<48 {
		panic(oob{})
	}
	nK = *(*int64)(unsafe.Add(a, uint64(dR)))
	if !guarded && uint64(aL+dQ)|(m.MemSize.Load()-uint64(aL+dQ+8)) >= 1<<48 {
		panic(oob{})
	}
	sR = *(*int64)(unsafe.Add(a, uint64(aL+dQ)))
	g4 = nK + sR
	nL = g4 + base.I64_extend_i32_u(base.B2i32(uint64(g3) < uint64(nI))|base.B2i32(uint64(nJ) < uint64(g3)))
	*(*int64)(unsafe.Add(a, uint64(dR))) = nL
	nM = base.I64_extend_i32_u(base.B2i32(uint64(g4) < uint64(nK)) | base.B2i32(uint64(nL) < uint64(g4)))
	nN = 16
	g5 = nH + 2
	if O&254 != g5 {
		bf = bf + nN
		aL = aL + nN
		nG = nM
		nH = g5
		goto bZ
	}
	if O&1 == 0 {
		goto C
	}
	nO = nM
	nP = g5
b0:
	cd = nP << 3
	ce = l2 + cd
	if guarded && uint64(ce) >= m.MaxMem || !guarded && uint64(ce)|(m.MemSize.Load()-uint64(ce+8)) >= 1<<48 {
		panic(oob{})
	}
	sS = *(*int64)(unsafe.Add(a, uint64(ce)))
	if guarded && uint64(cd+i) >= m.MaxMem || !guarded && uint64(cd+i)|(m.MemSize.Load()-uint64(cd+i+8)) >= 1<<48 {
		panic(oob{})
	}
	sT = *(*int64)(unsafe.Add(a, uint64(cd+i)))
	*(*int64)(unsafe.Add(a, uint64(ce))) = sS + sT + nO
C:
	rx = aq - 1
	if rx == 0 {
		goto b1
	}
	nQ = 0
	et = 0
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nR = 3
	C = base.I64_extend_i32_s(et) << (uint(nR) % 64)
	if guarded && uint64(o+C) >= m.MaxMem || !guarded && uint64(o+C)|(m.MemSize.Load()-uint64(o+C+8)) >= 1<<48 {
		panic(oob{})
	}
	nS = *(*int64)(unsafe.Add(a, uint64(o+C)))
	if guarded && uint64(l2+C) >= m.MaxMem || !guarded && uint64(l2+C)|(m.MemSize.Load()-uint64(l2+C+8)) >= 1<<48 {
		panic(oob{})
	}
	sU = *(*int64)(unsafe.Add(a, uint64(l2+C)))
	g6 = nS - sU
	nT = g6 - nQ
	if guarded && uint64(h+C) >= m.MaxMem || !guarded && uint64(h+C)|(m.MemSize.Load()-uint64(h+C+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+C))) = nT
	D = base.I64_extend_i32_s(et+1) << (uint(nR) % 64)
	if guarded && uint64(o+D) >= m.MaxMem || !guarded && uint64(o+D)|(m.MemSize.Load()-uint64(o+D+8)) >= 1<<48 {
		panic(oob{})
	}
	nU = *(*int64)(unsafe.Add(a, uint64(o+D)))
	if guarded && uint64(l2+D) >= m.MaxMem || !guarded && uint64(l2+D)|(m.MemSize.Load()-uint64(l2+D+8)) >= 1<<48 {
		panic(oob{})
	}
	sV = *(*int64)(unsafe.Add(a, uint64(l2+D)))
	g7 = nU - sV
	nV = g7 - base.I64_extend_i32_u(base.B2i32(uint64(g6) < uint64(nT))|base.B2i32(uint64(nS) < uint64(g6)))
	if guarded && uint64(h+D) >= m.MaxMem || !guarded && uint64(h+D)|(m.MemSize.Load()-uint64(h+D+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+D))) = nV
	ry = base.B2i32(uint64(nU) < uint64(g7)) | base.B2i32(uint64(g7) < uint64(nV))
	nW = base.I64_extend_i32_u(ry)
	iz = et + 2
	if aq&254 != iz {
		nQ = nW
		et = iz
		goto b2
	}
	if aq&1 == 0 {
		rA = ry
		goto b3
	}
	nX = nW
	rz = iz
b4:
	E = base.I64_extend_i32_s(rz) << 3
	if guarded && uint64(o+E) >= m.MaxMem || !guarded && uint64(o+E)|(m.MemSize.Load()-uint64(o+E+8)) >= 1<<48 {
		panic(oob{})
	}
	nY = *(*int64)(unsafe.Add(a, uint64(o+E)))
	if guarded && uint64(l2+E) >= m.MaxMem || !guarded && uint64(l2+E)|(m.MemSize.Load()-uint64(l2+E+8)) >= 1<<48 {
		panic(oob{})
	}
	sW = *(*int64)(unsafe.Add(a, uint64(l2+E)))
	g8 = nY - sW
	nZ = g8 - nX
	if guarded && uint64(h+E) >= m.MaxMem || !guarded && uint64(h+E)|(m.MemSize.Load()-uint64(h+E+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+E))) = nZ
	rA = base.B2i32(uint64(nY) < uint64(g8)) | base.B2i32(uint64(g8) < uint64(nZ))
b3:
	if rA == 0 {
		k = o
		r = dL
		F = dM
		p = dN
		e = h
		q = O
		f = i
		n = aq
		goto a
	}
	if rx == 0 {
		goto b5
	}
	n0 = 0
	eu = 0
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n1 = 3
	cf = base.I64_extend_i32_s(eu) << (uint(n1) % 64)
	cg = h + cf
	if guarded && uint64(cg) >= m.MaxMem || !guarded && uint64(cg)|(m.MemSize.Load()-uint64(cg+8)) >= 1<<48 {
		panic(oob{})
	}
	n2 = *(*int64)(unsafe.Add(a, uint64(cg)))
	if guarded && uint64(cf+i) >= m.MaxMem || !guarded && uint64(cf+i)|(m.MemSize.Load()-uint64(cf+i+8)) >= 1<<48 {
		panic(oob{})
	}
	sX = *(*int64)(unsafe.Add(a, uint64(cf+i)))
	g9 = n2 + sX
	n3 = g9 + n0
	*(*int64)(unsafe.Add(a, uint64(cg))) = n3
	ch = base.I64_extend_i32_s(eu+1) << (uint(n1) % 64)
	ci = h + ch
	if guarded && uint64(ci) >= m.MaxMem || !guarded && uint64(ci)|(m.MemSize.Load()-uint64(ci+8)) >= 1<<48 {
		panic(oob{})
	}
	n4 = *(*int64)(unsafe.Add(a, uint64(ci)))
	if guarded && uint64(ch+i) >= m.MaxMem || !guarded && uint64(ch+i)|(m.MemSize.Load()-uint64(ch+i+8)) >= 1<<48 {
		panic(oob{})
	}
	sY = *(*int64)(unsafe.Add(a, uint64(ch+i)))
	ha = n4 + sY
	n5 = ha + base.I64_extend_i32_u(base.B2i32(uint64(g9) < uint64(n2))|base.B2i32(uint64(n3) < uint64(g9)))
	*(*int64)(unsafe.Add(a, uint64(ci))) = n5
	n6 = base.I64_extend_i32_u(base.B2i32(uint64(ha) < uint64(n4)) | base.B2i32(uint64(n5) < uint64(ha)))
	iA = eu + 2
	if aq&254 != iA {
		n0 = n6
		eu = iA
		goto b6
	}
	if aq&1 == 0 {
		k = o
		r = dL
		F = dM
		p = dN
		e = h
		q = O
		f = i
		n = aq
		goto a
	}
	n7 = n6
	rB = iA
b7:
	cj = base.I64_extend_i32_s(rB) << 3
	ck = h + cj
	if guarded && uint64(ck) >= m.MaxMem || !guarded && uint64(ck)|(m.MemSize.Load()-uint64(ck+8)) >= 1<<48 {
		panic(oob{})
	}
	sZ = *(*int64)(unsafe.Add(a, uint64(ck)))
	if guarded && uint64(cj+i) >= m.MaxMem || !guarded && uint64(cj+i)|(m.MemSize.Load()-uint64(cj+i+8)) >= 1<<48 {
		panic(oob{})
	}
	s0 = *(*int64)(unsafe.Add(a, uint64(cj+i)))
	*(*int64)(unsafe.Add(a, uint64(ck))) = sZ + s0 + n7
	k = o
	r = dL
	F = dM
	p = dN
	e = h
	q = O
	f = i
	n = aq
	goto a
D:
	dF = 0
	if g != 1 {
		goto b8
	}
	m3 = dF
	m4 = dF
b9:
	b8 = m4 << 3
	b9 = b8 + (c + 80)
	if guarded && uint64(b9) >= m.MaxMem || !guarded && uint64(b9)|(m.MemSize.Load()-uint64(b9+8)) >= 1<<48 {
		panic(oob{})
	}
	sK = *(*int64)(unsafe.Add(a, uint64(b9)))
	if guarded && uint64(b8+d) >= m.MaxMem || !guarded && uint64(b8+d)|(m.MemSize.Load()-uint64(b8+d+8)) >= 1<<48 {
		panic(oob{})
	}
	sL = *(*int64)(unsafe.Add(a, uint64(b8+d)))
	*(*int64)(unsafe.Add(a, uint64(b9))) = sK - (sL + m3)
ca:
	m5 = 0
	rq = 0
	sM = m.G0
	m6 = 144
	B = sM - m6
	m.G0 = B
	base.MemoryFill64(m, B, rq, m6)
	ix = int32(*(*uint8)(unsafe.Add(a, uint64(l4+32))))
	rr = 1
	cY = ix<<(uint(rr)%32) - rr
	gP = m5
	gQ = m5
	U = rq
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iy = U + 1
	if uint32(ix) <= uint32(U) {
		goto cc
	}
	es = 0
cd:
	if U < es {
		goto ce
	}
	dI = 0
	ca = gQ
	gR = gP
	a3 = es
	a4 = U - es
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a4 < a3 {
		goto cg
	}
	aJ = 3
	if guarded && uint64(l3+base.I64_extend_i32_s(a4)<<(uint(aJ)%64)) >= m.MaxMem || !guarded && uint64(l3+base.I64_extend_i32_s(a4)<<(uint(aJ)%64))|(m.MemSize.Load()-uint64(l3+base.I64_extend_i32_s(a4)<<(uint(aJ)%64)+8)) >= 1<<48 {
		panic(oob{})
	}
	m7 = *(*int64)(unsafe.Add(a, uint64(l3+base.I64_extend_i32_s(a4)<<(uint(aJ)%64))))
	gS = 32
	m8 = int64(uint64(m7) >> (uint(gS) % 64))
	if guarded && uint64(l3+base.I64_extend_i32_s(a3)<<(uint(aJ)%64)) >= m.MaxMem || !guarded && uint64(l3+base.I64_extend_i32_s(a3)<<(uint(aJ)%64))|(m.MemSize.Load()-uint64(l3+base.I64_extend_i32_s(a3)<<(uint(aJ)%64)+8)) >= 1<<48 {
		panic(oob{})
	}
	m9 = *(*int64)(unsafe.Add(a, uint64(l3+base.I64_extend_i32_s(a3)<<(uint(aJ)%64))))
	na = int64(uint64(m9) >> (uint(gS) % 64))
	nb = m8 * na
	nc = 4294967295
	nd = m9 & nc
	ne = m8 * nd
	nf = m7 & nc
	ng = nf * nd
	gT = ne + nf*na + int64(uint64(ng)>>(uint(gS)%64))
	if uint64(gT) < uint64(ne) {
		goto ch
	}
	nh = nb
ci:
	ni = 32
	gU = nh + int64(uint64(gT)>>(uint(ni)%64))
	nj = gT << (uint(ni) % 64)
	nk = nj | ng&4294967295
	if a4 <= a3 {
		goto cj
	}
	nl = 1
	nm = 63
	gV = nk << (uint(nl) % 64)
	nn = int64(uint64(gU)>>(uint(nm)%64)) + dI
	no = gU<<(uint(nl)%64) | int64(uint64(nj)>>(uint(nm)%64))
ck:
	gW = gV + gR
	rs = base.B2i32(uint64(gW) < uint64(gV))
	dJ = base.I64_extend_i32_u(rs) + (no + ca)
	np = nn + base.I64_extend_i32_u(base.B2i32(uint64(dJ) < uint64(ca))|rs&base.B2i32(dJ == ca))
	rt = 1
	ru = a3 + rt
	if ru <= U {
		dI = np
		ca = dJ
		gR = gW
		a3 = ru
		a4 = a4 - rt
		goto cf
	}
	dK = dJ
	gX = np
	gY = gW
E:
	if guarded && uint64(B+base.I64_extend_i32_s(U)<<3) >= m.MaxMem || !guarded && uint64(B+base.I64_extend_i32_s(U)<<3)|(m.MemSize.Load()-uint64(B+base.I64_extend_i32_s(U)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(B+base.I64_extend_i32_s(U)<<3))) = gY
	if iy != cY {
		gP = dK
		gQ = gX
		U = iy
		goto cb
	}
	if guarded && uint64(B+base.I64_extend_i32_u(cY)<<3) >= m.MaxMem || !guarded && uint64(B+base.I64_extend_i32_u(cY)<<3)|(m.MemSize.Load()-uint64(B+base.I64_extend_i32_u(cY)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(B+base.I64_extend_i32_u(cY)<<3))) = dK
	m.StepsLeft = b - 1
	Fn8174(m, l2, B, l4)
	a = m.M
	b = m.StepsLeft
	m.G0 = B + 144
	o = l0
	dL = l1
	dM = l3
	dN = l4
	h = c
	O = g
	i = d
	aq = l
	goto p
c:
	tB = base.B2i32(g == 1)
	if g == 1 {
		goto cl
	}
	kq = 0
	if guarded {
		if uint64(l3) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(l1) >= m.MaxMem {
			panic(oob{})
		}
	}
	bb = l3
	aA = l1
	kr = kq
	ks = kq
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(bb)|(m.MemSize.Load()-uint64(bb+8)) >= 1<<48 {
		panic(oob{})
	}
	kt = *(*int64)(unsafe.Add(a, uint64(bb)))
	if !guarded && uint64(aA)|(m.MemSize.Load()-uint64(aA+8)) >= 1<<48 {
		panic(oob{})
	}
	sp = *(*int64)(unsafe.Add(a, uint64(aA)))
	fw = kt - sp
	ku = fw - kr
	*(*int64)(unsafe.Add(a, uint64(bb))) = ku
	dj = 8
	dk = bb + dj
	if !guarded && uint64(dk)|(m.MemSize.Load()-uint64(dk+8)) >= 1<<48 {
		panic(oob{})
	}
	kv = *(*int64)(unsafe.Add(a, uint64(dk)))
	if !guarded && uint64(aA+dj)|(m.MemSize.Load()-uint64(aA+dj+8)) >= 1<<48 {
		panic(oob{})
	}
	sq = *(*int64)(unsafe.Add(a, uint64(aA+dj)))
	fx = kv - sq
	kw = fx - base.I64_extend_i32_u(base.B2i32(uint64(fw) < uint64(ku))|base.B2i32(uint64(kt) < uint64(fw)))
	*(*int64)(unsafe.Add(a, uint64(dk))) = kw
	q1 = base.B2i32(uint64(fx) < uint64(kw)) | base.B2i32(uint64(kv) < uint64(fx))
	kx = base.I64_extend_i32_u(q1)
	ky = 16
	fy = ks + 2
	if g&254 != fy {
		bb = bb + ky
		aA = aA + ky
		kr = kx
		ks = fy
		goto cm
	}
	if g&1 == 0 {
		q2 = q1
		goto cn
	}
	kz = kx
	kA = fy
co:
	bN = kA << 3
	bO = l3 + bN
	if guarded && uint64(bO) >= m.MaxMem || !guarded && uint64(bO)|(m.MemSize.Load()-uint64(bO+8)) >= 1<<48 {
		panic(oob{})
	}
	kB = *(*int64)(unsafe.Add(a, uint64(bO)))
	if guarded && uint64(l1+bN) >= m.MaxMem || !guarded && uint64(l1+bN)|(m.MemSize.Load()-uint64(l1+bN+8)) >= 1<<48 {
		panic(oob{})
	}
	sr = *(*int64)(unsafe.Add(a, uint64(l1+bN)))
	fz = kB - sr
	kC = fz - kz
	*(*int64)(unsafe.Add(a, uint64(bO))) = kC
	q2 = base.B2i32(uint64(fz) < uint64(kC)) | base.B2i32(uint64(kB) < uint64(fz))
cn:
	if q2 == 0 {
		goto F
	}
	if g == 1 {
		goto cp
	}
	kE = 0
	if guarded {
		if uint64(l3) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(d) >= m.MaxMem {
			panic(oob{})
		}
	}
	bc = l3
	aB = d
	kF = kE
	kG = kE
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(bc)|(m.MemSize.Load()-uint64(bc+8)) >= 1<<48 {
		panic(oob{})
	}
	kH = *(*int64)(unsafe.Add(a, uint64(bc)))
	if !guarded && uint64(aB)|(m.MemSize.Load()-uint64(aB+8)) >= 1<<48 {
		panic(oob{})
	}
	ss = *(*int64)(unsafe.Add(a, uint64(aB)))
	fA = kH + ss
	kI = fA + kF
	*(*int64)(unsafe.Add(a, uint64(bc))) = kI
	dl = 8
	dm = bc + dl
	if !guarded && uint64(dm)|(m.MemSize.Load()-uint64(dm+8)) >= 1<<48 {
		panic(oob{})
	}
	kJ = *(*int64)(unsafe.Add(a, uint64(dm)))
	if !guarded && uint64(aB+dl)|(m.MemSize.Load()-uint64(aB+dl+8)) >= 1<<48 {
		panic(oob{})
	}
	st = *(*int64)(unsafe.Add(a, uint64(aB+dl)))
	fB = kJ + st
	kK = fB + base.I64_extend_i32_u(base.B2i32(uint64(fA) < uint64(kH))|base.B2i32(uint64(kI) < uint64(fA)))
	*(*int64)(unsafe.Add(a, uint64(dm))) = kK
	kL = base.I64_extend_i32_u(base.B2i32(uint64(fB) < uint64(kJ)) | base.B2i32(uint64(kK) < uint64(fB)))
	kM = 16
	fC = kG + 2
	if g&254 != fC {
		bc = bc + kM
		aB = aB + kM
		kF = kL
		kG = fC
		goto cq
	}
	if g&1 == 0 {
		goto F
	}
	kN = kL
	kO = fC
cr:
	bP = kO << 3
	bQ = l3 + bP
	if guarded && uint64(bQ) >= m.MaxMem || !guarded && uint64(bQ)|(m.MemSize.Load()-uint64(bQ+8)) >= 1<<48 {
		panic(oob{})
	}
	su = *(*int64)(unsafe.Add(a, uint64(bQ)))
	if guarded && uint64(bP+d) >= m.MaxMem || !guarded && uint64(bP+d)|(m.MemSize.Load()-uint64(bP+d+8)) >= 1<<48 {
		panic(oob{})
	}
	sv = *(*int64)(unsafe.Add(a, uint64(bP+d)))
	*(*int64)(unsafe.Add(a, uint64(bQ))) = su + sv + kN
F:
	q3 = l - 1
	if q3 == 0 {
		goto cs
	}
	kP = 0
	el = 0
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kQ = 3
	v = base.I64_extend_i32_s(el) << (uint(kQ) % 64)
	aC = c + 80
	if guarded && uint64(l2+v) >= m.MaxMem || !guarded && uint64(l2+v)|(m.MemSize.Load()-uint64(l2+v+8)) >= 1<<48 {
		panic(oob{})
	}
	kR = *(*int64)(unsafe.Add(a, uint64(l2+v)))
	if guarded && uint64(l0+v) >= m.MaxMem || !guarded && uint64(l0+v)|(m.MemSize.Load()-uint64(l0+v+8)) >= 1<<48 {
		panic(oob{})
	}
	sw = *(*int64)(unsafe.Add(a, uint64(l0+v)))
	fD = kR - sw
	kS = fD - kP
	if guarded && uint64(v+aC) >= m.MaxMem || !guarded && uint64(v+aC)|(m.MemSize.Load()-uint64(v+aC+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(v+aC))) = kS
	w = base.I64_extend_i32_s(el+1) << (uint(kQ) % 64)
	if guarded && uint64(l2+w) >= m.MaxMem || !guarded && uint64(l2+w)|(m.MemSize.Load()-uint64(l2+w+8)) >= 1<<48 {
		panic(oob{})
	}
	kT = *(*int64)(unsafe.Add(a, uint64(l2+w)))
	if guarded && uint64(l0+w) >= m.MaxMem || !guarded && uint64(l0+w)|(m.MemSize.Load()-uint64(l0+w+8)) >= 1<<48 {
		panic(oob{})
	}
	sx = *(*int64)(unsafe.Add(a, uint64(l0+w)))
	fE = kT - sx
	kU = fE - base.I64_extend_i32_u(base.B2i32(uint64(fD) < uint64(kS))|base.B2i32(uint64(kR) < uint64(fD)))
	if guarded && uint64(w+aC) >= m.MaxMem || !guarded && uint64(w+aC)|(m.MemSize.Load()-uint64(w+aC+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(w+aC))) = kU
	q4 = base.B2i32(uint64(kT) < uint64(fE)) | base.B2i32(uint64(fE) < uint64(kU))
	kV = base.I64_extend_i32_u(q4)
	io = el + 2
	if l&254 != io {
		kP = kV
		el = io
		goto ct
	}
	if l&1 == 0 {
		q6 = q4
		goto cu
	}
	kW = kV
	q5 = io
cv:
	x = base.I64_extend_i32_s(q5) << 3
	if guarded && uint64(l2+x) >= m.MaxMem || !guarded && uint64(l2+x)|(m.MemSize.Load()-uint64(l2+x+8)) >= 1<<48 {
		panic(oob{})
	}
	kX = *(*int64)(unsafe.Add(a, uint64(l2+x)))
	if guarded && uint64(l0+x) >= m.MaxMem || !guarded && uint64(l0+x)|(m.MemSize.Load()-uint64(l0+x+8)) >= 1<<48 {
		panic(oob{})
	}
	sy = *(*int64)(unsafe.Add(a, uint64(l0+x)))
	fF = kX - sy
	kY = fF - kW
	if guarded && uint64(x+(c+80)) >= m.MaxMem || !guarded && uint64(x+(c+80))|(m.MemSize.Load()-uint64(x+(c+80)+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(x+(c+80)))) = kY
	q6 = base.B2i32(uint64(fF) < uint64(kY)) | base.B2i32(uint64(kX) < uint64(fF))
cu:
	if q6 == 0 {
		goto G
	}
	if q3 == 0 {
		goto cw
	}
	kZ = 0
	em = 0
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k0 = 3
	bR = base.I64_extend_i32_s(em) << (uint(k0) % 64)
	k1 = c + 80
	bS = bR + k1
	if guarded && uint64(bS) >= m.MaxMem || !guarded && uint64(bS)|(m.MemSize.Load()-uint64(bS+8)) >= 1<<48 {
		panic(oob{})
	}
	k2 = *(*int64)(unsafe.Add(a, uint64(bS)))
	if guarded && uint64(bR+d) >= m.MaxMem || !guarded && uint64(bR+d)|(m.MemSize.Load()-uint64(bR+d+8)) >= 1<<48 {
		panic(oob{})
	}
	sz = *(*int64)(unsafe.Add(a, uint64(bR+d)))
	fG = k2 + sz
	k3 = fG + kZ
	*(*int64)(unsafe.Add(a, uint64(bS))) = k3
	bT = base.I64_extend_i32_s(em+1) << (uint(k0) % 64)
	bU = bT + k1
	if guarded && uint64(bU) >= m.MaxMem || !guarded && uint64(bU)|(m.MemSize.Load()-uint64(bU+8)) >= 1<<48 {
		panic(oob{})
	}
	k4 = *(*int64)(unsafe.Add(a, uint64(bU)))
	if guarded && uint64(bT+d) >= m.MaxMem || !guarded && uint64(bT+d)|(m.MemSize.Load()-uint64(bT+d+8)) >= 1<<48 {
		panic(oob{})
	}
	sA = *(*int64)(unsafe.Add(a, uint64(bT+d)))
	fH = k4 + sA
	k5 = fH + base.I64_extend_i32_u(base.B2i32(uint64(fG) < uint64(k2))|base.B2i32(uint64(k3) < uint64(fG)))
	*(*int64)(unsafe.Add(a, uint64(bU))) = k5
	k6 = base.I64_extend_i32_u(base.B2i32(uint64(k5) < uint64(fH)) | base.B2i32(uint64(fH) < uint64(k4)))
	ip = em + 2
	if l&254 != ip {
		kZ = k6
		em = ip
		goto cx
	}
	if l&1 == 0 {
		goto G
	}
	k7 = k6
	q7 = ip
cy:
	bV = base.I64_extend_i32_s(q7) << 3
	bW = bV + (c + 80)
	if guarded && uint64(bW) >= m.MaxMem || !guarded && uint64(bW)|(m.MemSize.Load()-uint64(bW+8)) >= 1<<48 {
		panic(oob{})
	}
	sB = *(*int64)(unsafe.Add(a, uint64(bW)))
	if guarded && uint64(bV+d) >= m.MaxMem || !guarded && uint64(bV+d)|(m.MemSize.Load()-uint64(bV+d+8)) >= 1<<48 {
		panic(oob{})
	}
	sC = *(*int64)(unsafe.Add(a, uint64(bV+d)))
	*(*int64)(unsafe.Add(a, uint64(bW))) = sB + sC + k7
G:
	ad = c + 240
	base.MemoryFill64(m, ad, int32(0), int64(144))
	en = int32(*(*uint8)(unsafe.Add(a, uint64(l4+32))))
	fI = 0
	q8 = 1
	bX = base.I64_extend_i32_u(en<<(uint(q8)%32) - q8)
	k8 = base.I64_extend_i32_u(en)
	fJ = c + 80
	fK = fI
	fL = fI
	ae = fI
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = ae + 1
	if uint64(k8) <= uint64(ae) {
		goto cA
	}
	iq = 0
cB:
	fN = base.I64_extend_i32_u(iq)
	if uint64(ae) < uint64(fN) {
		goto H
	}
	if uint32(en) <= uint32(iq) {
		goto H
	}
	fO = fN << 3
	if guarded {
		if uint64(l1+fO) >= m.MaxMem {
			panic(oob{})
		}
	}
	k9 = 0
	dn = fL
	fP = fK
	fQ = fN
	bY = l1 + fO
	bs = fJ - fO
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(bs) >= m.MaxMem || !guarded && uint64(bs)|(m.MemSize.Load()-uint64(bs+8)) >= 1<<48 {
		panic(oob{})
	}
	la = *(*int64)(unsafe.Add(a, uint64(bs)))
	do = 32
	lb = int64(uint64(la) >> (uint(do) % 64))
	if !guarded && uint64(bY)|(m.MemSize.Load()-uint64(bY+8)) >= 1<<48 {
		panic(oob{})
	}
	lc = *(*int64)(unsafe.Add(a, uint64(bY)))
	ld = 4294967295
	le = lc & ld
	lf = lb * le
	lg = la & ld
	lh = int64(uint64(lc) >> (uint(do) % 64))
	li = lg * le
	fR = lf + lg*lh + int64(uint64(li)>>(uint(do)%64))
	lj = lb * lh
	if uint64(fR) < uint64(lf) {
		goto cD
	}
	lk = lj
cE:
	dp = li&4294967295 + fP + fR<<32
	q9 = base.B2i32(uint64(dp) < uint64(fP))
	bZ = int64(uint64(fR)>>(uint(do)%64)) + dn + lk + base.I64_extend_i32_u(q9)
	fS = k9 + base.I64_extend_i32_u(base.B2i32(uint64(bZ) < uint64(dn))|q9&base.B2i32(bZ == dn))
	if uint64(ae) <= uint64(fQ) {
		dq = bZ
		fT = dp
		fU = fS
		goto I
	}
	ll = 8
	lm = fQ + 1
	if uint64(lm) < uint64(k8) {
		k9 = fS
		dn = bZ
		fP = dp
		fQ = lm
		bY = bY + ll
		bs = bs - ll
		goto cC
	}
	dq = bZ
	fT = dp
	fU = fS
I:
	if guarded && uint64(ad+ae<<3) >= m.MaxMem || !guarded && uint64(ad+ae<<3)|(m.MemSize.Load()-uint64(ad+ae<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ad+ae<<3))) = fT
	if fM != bX {
		fJ = fJ + 8
		fK = dq
		fL = fU
		ae = fM
		goto cz
	}
	if guarded && uint64(ad+bX<<3) >= m.MaxMem || !guarded && uint64(ad+bX<<3)|(m.MemSize.Load()-uint64(ad+bX<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ad+bX<<3))) = dq
	m.StepsLeft = b - 1
	Fn8174(m, l1, c+240, l4)
	a = m.M
	b = m.StepsLeft
	if g == 1 {
		goto cF
	}
	lo = 0
	if guarded {
		if uint64(l0) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(l2) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(c+80) >= m.MaxMem {
			panic(oob{})
		}
	}
	aD = c + 80
	aE = l2
	aF = l0
	lp = lo
	lq = lo
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(aF)|(m.MemSize.Load()-uint64(aF+8)) >= 1<<48 {
		panic(oob{})
	}
	lr = *(*int64)(unsafe.Add(a, uint64(aF)))
	if !guarded && uint64(aE)|(m.MemSize.Load()-uint64(aE+8)) >= 1<<48 {
		panic(oob{})
	}
	sD = *(*int64)(unsafe.Add(a, uint64(aE)))
	fV = lr + sD
	ls = fV + lp
	if !guarded && uint64(aD)|(m.MemSize.Load()-uint64(aD+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aD))) = ls
	af = 8
	if !guarded && uint64(aF+af)|(m.MemSize.Load()-uint64(aF+af+8)) >= 1<<48 {
		panic(oob{})
	}
	lt = *(*int64)(unsafe.Add(a, uint64(aF+af)))
	if !guarded && uint64(aE+af)|(m.MemSize.Load()-uint64(aE+af+8)) >= 1<<48 {
		panic(oob{})
	}
	sE = *(*int64)(unsafe.Add(a, uint64(aE+af)))
	fW = lt + sE
	lu = fW + base.I64_extend_i32_u(base.B2i32(uint64(fV) < uint64(lr))|base.B2i32(uint64(ls) < uint64(fV)))
	if !guarded && uint64(aD+af)|(m.MemSize.Load()-uint64(aD+af+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aD+af))) = lu
	ra = base.B2i32(uint64(fW) < uint64(lt)) | base.B2i32(uint64(lu) < uint64(fW))
	lv = base.I64_extend_i32_u(ra)
	fX = 16
	fY = lq + 2
	if g&254 != fY {
		aD = aD + fX
		aE = aE + fX
		aF = aF + fX
		lp = lv
		lq = fY
		goto cG
	}
	if g&1 == 0 {
		rb = ra
		goto cH
	}
	lw = lv
	lx = fY
cI:
	y = lx << 3
	if guarded && uint64(l0+y) >= m.MaxMem || !guarded && uint64(l0+y)|(m.MemSize.Load()-uint64(l0+y+8)) >= 1<<48 {
		panic(oob{})
	}
	ly = *(*int64)(unsafe.Add(a, uint64(l0+y)))
	if guarded && uint64(l2+y) >= m.MaxMem || !guarded && uint64(l2+y)|(m.MemSize.Load()-uint64(l2+y+8)) >= 1<<48 {
		panic(oob{})
	}
	sF = *(*int64)(unsafe.Add(a, uint64(l2+y)))
	fZ = ly + sF
	lz = fZ + lw
	if guarded && uint64(y+(c+80)) >= m.MaxMem || !guarded && uint64(y+(c+80))|(m.MemSize.Load()-uint64(y+(c+80)+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(y+(c+80)))) = lz
	rb = base.B2i32(uint64(fZ) < uint64(ly)) | base.B2i32(uint64(lz) < uint64(fZ))
cH:
	if rb != 0 {
		goto D
	}
	gd = g
	goto aA
j:
	dg = 0
	if g != 1 {
		goto cJ
	}
	kn = dg
	ko = dg
cK:
	bL = ko << 3
	bM = bL + (c + 160)
	if guarded && uint64(bM) >= m.MaxMem || !guarded && uint64(bM)|(m.MemSize.Load()-uint64(bM+8)) >= 1<<48 {
		panic(oob{})
	}
	sn = *(*int64)(unsafe.Add(a, uint64(bM)))
	if guarded && uint64(bL+d) >= m.MaxMem || !guarded && uint64(bL+d)|(m.MemSize.Load()-uint64(bL+d+8)) >= 1<<48 {
		panic(oob{})
	}
	so = *(*int64)(unsafe.Add(a, uint64(bL+d)))
	*(*int64)(unsafe.Add(a, uint64(bM))) = sn - (so + kn)
	goto c
an:
	fs = 0
	goto ar
ao:
	if guarded {
		if uint64(l3) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(l1) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(c+160) >= m.MaxMem {
			panic(oob{})
		}
	}
	aw = c + 160
	ax = l1
	ay = l3
	jY = df
	jZ = df
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(ay)|(m.MemSize.Load()-uint64(ay+8)) >= 1<<48 {
		panic(oob{})
	}
	j0 = *(*int64)(unsafe.Add(a, uint64(ay)))
	if !guarded && uint64(ax)|(m.MemSize.Load()-uint64(ax+8)) >= 1<<48 {
		panic(oob{})
	}
	si = *(*int64)(unsafe.Add(a, uint64(ax)))
	fn = j0 + si
	j1 = fn + jY
	if !guarded && uint64(aw)|(m.MemSize.Load()-uint64(aw+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aw))) = j1
	ac = 8
	if !guarded && uint64(ay+ac)|(m.MemSize.Load()-uint64(ay+ac+8)) >= 1<<48 {
		panic(oob{})
	}
	j2 = *(*int64)(unsafe.Add(a, uint64(ay+ac)))
	if !guarded && uint64(ax+ac)|(m.MemSize.Load()-uint64(ax+ac+8)) >= 1<<48 {
		panic(oob{})
	}
	sj = *(*int64)(unsafe.Add(a, uint64(ax+ac)))
	fo = j2 + sj
	j3 = fo + base.I64_extend_i32_u(base.B2i32(uint64(fn) < uint64(j0))|base.B2i32(uint64(j1) < uint64(fn)))
	if !guarded && uint64(aw+ac)|(m.MemSize.Load()-uint64(aw+ac+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aw+ac))) = j3
	qZ = base.B2i32(uint64(fo) < uint64(j2)) | base.B2i32(uint64(j3) < uint64(fo))
	j4 = base.I64_extend_i32_u(qZ)
	fp = 16
	fq = jZ + 2
	if g&254 != fq {
		aw = aw + fp
		ax = ax + fp
		ay = ay + fp
		jY = j4
		jZ = fq
		goto cL
	}
	if g&1 == 0 {
		q0 = qZ
		goto aq
	}
	j5 = j4
	j6 = fq
	goto ap
k:
	if l == 0 {
		goto at
	}
	goto j
cJ:
	if guarded {
		if uint64(c+160) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(d) >= m.MaxMem {
			panic(oob{})
		}
	}
	ba = c + 160
	az = d
	kf = dg
	kg = dg
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(ba)|(m.MemSize.Load()-uint64(ba+8)) >= 1<<48 {
		panic(oob{})
	}
	kh = *(*int64)(unsafe.Add(a, uint64(ba)))
	if !guarded && uint64(az)|(m.MemSize.Load()-uint64(az+8)) >= 1<<48 {
		panic(oob{})
	}
	sl = *(*int64)(unsafe.Add(a, uint64(az)))
	ft = kh - sl
	ki = ft - kf
	*(*int64)(unsafe.Add(a, uint64(ba))) = ki
	dh = 8
	di = ba + dh
	if !guarded && uint64(di)|(m.MemSize.Load()-uint64(di+8)) >= 1<<48 {
		panic(oob{})
	}
	kj = *(*int64)(unsafe.Add(a, uint64(di)))
	if !guarded && uint64(az+dh)|(m.MemSize.Load()-uint64(az+dh+8)) >= 1<<48 {
		panic(oob{})
	}
	sm = *(*int64)(unsafe.Add(a, uint64(az+dh)))
	fu = kj - sm
	kk = fu - base.I64_extend_i32_u(base.B2i32(uint64(ft) < uint64(ki))|base.B2i32(uint64(kh) < uint64(ft)))
	*(*int64)(unsafe.Add(a, uint64(di))) = kk
	kl = base.I64_extend_i32_u(base.B2i32(uint64(fu) < uint64(kk)) | base.B2i32(uint64(kj) < uint64(fu)))
	km = 16
	fv = kg + 2
	if g&254 != fv {
		ba = ba + km
		az = az + km
		kf = kl
		kg = fv
		goto cM
	}
	if g&1 == 0 {
		goto c
	}
	kn = kl
	ko = fv
	goto cK
cl:
	kp = 0
	kz = kp
	kA = kp
	goto co
cp:
	kD = 0
	kN = kD
	kO = kD
	goto cr
cs:
	kW = 0
	q5 = 0
	goto cv
cw:
	k7 = 0
	q7 = 0
	goto cy
H:
	dq = fL
	fT = fK
	fU = 0
	goto I
cA:
	iq = base.I32_wrap_i64(fM) - en
	goto cB
cD:
	lk = lj + 4294967296
	goto cE
cF:
	ln = 0
	lw = ln
	lx = ln
	goto cI
l:
	du = f3
	gb = f2
	gc = 0
	goto m
av:
	ir = base.I32_wrap_i64(f4) - eo
	goto aw
ay:
	lM = lL + 4294967296
	goto az
n:
	if l != 0 {
		goto D
	}
	mA = 0
	rl = 0
	sH = m.G0
	mB = 144
	A = sH - mB
	m.G0 = A
	base.MemoryFill64(m, A, rl, mB)
	iv = int32(*(*uint8)(unsafe.Add(a, uint64(l4+32))))
	rm = 1
	cX = iv<<(uint(rm)%32) - rm
	gC = mA
	gD = mA
	T = rl
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iw = T + 1
	if uint32(iv) <= uint32(T) {
		goto cO
	}
	er = 0
cP:
	if T < er {
		goto cQ
	}
	dC = 0
	b7 = gD
	gE = gC
	a1 = er
	a2 = T - er
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a2 < a1 {
		goto cS
	}
	aH = 3
	if guarded && uint64(l3+base.I64_extend_i32_s(a2)<<(uint(aH)%64)) >= m.MaxMem || !guarded && uint64(l3+base.I64_extend_i32_s(a2)<<(uint(aH)%64))|(m.MemSize.Load()-uint64(l3+base.I64_extend_i32_s(a2)<<(uint(aH)%64)+8)) >= 1<<48 {
		panic(oob{})
	}
	mC = *(*int64)(unsafe.Add(a, uint64(l3+base.I64_extend_i32_s(a2)<<(uint(aH)%64))))
	gF = 32
	mD = int64(uint64(mC) >> (uint(gF) % 64))
	if guarded && uint64(l3+base.I64_extend_i32_s(a1)<<(uint(aH)%64)) >= m.MaxMem || !guarded && uint64(l3+base.I64_extend_i32_s(a1)<<(uint(aH)%64))|(m.MemSize.Load()-uint64(l3+base.I64_extend_i32_s(a1)<<(uint(aH)%64)+8)) >= 1<<48 {
		panic(oob{})
	}
	mE = *(*int64)(unsafe.Add(a, uint64(l3+base.I64_extend_i32_s(a1)<<(uint(aH)%64))))
	mF = int64(uint64(mE) >> (uint(gF) % 64))
	mG = mD * mF
	mH = 4294967295
	mI = mE & mH
	mJ = mD * mI
	mK = mC & mH
	mL = mK * mI
	gG = mJ + mK*mF + int64(uint64(mL)>>(uint(gF)%64))
	if uint64(gG) < uint64(mJ) {
		goto cT
	}
	mM = mG
cU:
	mN = 32
	gH = mM + int64(uint64(gG)>>(uint(mN)%64))
	mO = gG << (uint(mN) % 64)
	mP = mO | mL&4294967295
	if a2 <= a1 {
		goto cV
	}
	mQ = 1
	mR = 63
	gI = mP << (uint(mQ) % 64)
	mS = int64(uint64(gH)>>(uint(mR)%64)) + dC
	mT = gH<<(uint(mQ)%64) | int64(uint64(mO)>>(uint(mR)%64))
cW:
	gJ = gI + gE
	rn = base.B2i32(uint64(gJ) < uint64(gI))
	dD = base.I64_extend_i32_u(rn) + (mT + b7)
	mU = mS + base.I64_extend_i32_u(base.B2i32(uint64(dD) < uint64(b7))|rn&base.B2i32(dD == b7))
	ro = 1
	rp = a1 + ro
	if rp <= T {
		dC = mU
		b7 = dD
		gE = gJ
		a1 = rp
		a2 = a2 - ro
		goto cR
	}
	dE = dD
	gK = mU
	gL = gJ
J:
	if guarded && uint64(A+base.I64_extend_i32_s(T)<<3) >= m.MaxMem || !guarded && uint64(A+base.I64_extend_i32_s(T)<<3)|(m.MemSize.Load()-uint64(A+base.I64_extend_i32_s(T)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(A+base.I64_extend_i32_s(T)<<3))) = gL
	if iw != cX {
		gC = dE
		gD = gK
		T = iw
		goto cN
	}
	if guarded && uint64(A+base.I64_extend_i32_u(cX)<<3) >= m.MaxMem || !guarded && uint64(A+base.I64_extend_i32_u(cX)<<3)|(m.MemSize.Load()-uint64(A+base.I64_extend_i32_u(cX)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(A+base.I64_extend_i32_u(cX)<<3))) = dE
	m.StepsLeft = b - 1
	Fn8174(m, l2, A, l4)
	a = m.M
	b = m.StepsLeft
	m.G0 = A + 144
	k = l0
	r = l1
	F = l3
	p = l4
	e = c
	q = g
	f = d
	n = l
	goto a
aD:
	ep = it - is
	goto aE
aF:
	dx = gf
	gm = 0
	gn = ge
	goto o
aH:
	dx = b3
	gm = dv
	gn = gg
	goto o
aI:
	mc = l6 + 4294967296
	goto aJ
aK:
	gk = mf
	mi = dv
	mj = gj
	goto aL
q:
	dB = gs
	gA = gr
	gB = 0
	goto r
aN:
	iu = base.I32_wrap_i64(gt) - eq
	goto aO
aQ:
	mx = mw + 4294967296
	goto aR
cO:
	er = iw - iv
	goto cP
cQ:
	dE = gD
	gK = 0
	gL = gC
	goto J
cS:
	dE = b7
	gK = dC
	gL = gE
	goto J
cT:
	mM = mG + 4294967296
	goto cU
cV:
	gI = mP
	mS = dC
	mT = gH
	goto cW
b8:
	if guarded {
		if uint64(c+80) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(d) >= m.MaxMem {
			panic(oob{})
		}
	}
	bd = c + 80
	aI = d
	mV = dF
	mW = dF
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(bd)|(m.MemSize.Load()-uint64(bd+8)) >= 1<<48 {
		panic(oob{})
	}
	mX = *(*int64)(unsafe.Add(a, uint64(bd)))
	if !guarded && uint64(aI)|(m.MemSize.Load()-uint64(aI+8)) >= 1<<48 {
		panic(oob{})
	}
	sI = *(*int64)(unsafe.Add(a, uint64(aI)))
	gM = mX - sI
	mY = gM - mV
	*(*int64)(unsafe.Add(a, uint64(bd))) = mY
	dG = 8
	dH = bd + dG
	if !guarded && uint64(dH)|(m.MemSize.Load()-uint64(dH+8)) >= 1<<48 {
		panic(oob{})
	}
	mZ = *(*int64)(unsafe.Add(a, uint64(dH)))
	if !guarded && uint64(aI+dG)|(m.MemSize.Load()-uint64(aI+dG+8)) >= 1<<48 {
		panic(oob{})
	}
	sJ = *(*int64)(unsafe.Add(a, uint64(aI+dG)))
	gN = mZ - sJ
	m0 = gN - base.I64_extend_i32_u(base.B2i32(uint64(gM) < uint64(mY))|base.B2i32(uint64(mX) < uint64(gM)))
	*(*int64)(unsafe.Add(a, uint64(dH))) = m0
	m1 = base.I64_extend_i32_u(base.B2i32(uint64(gN) < uint64(m0)) | base.B2i32(uint64(mZ) < uint64(gN)))
	m2 = 16
	gO = mW + 2
	if g&254 != gO {
		bd = bd + m2
		aI = aI + m2
		mV = m1
		mW = gO
		goto cX
	}
	if g&1 == 0 {
		goto ca
	}
	m3 = m1
	m4 = gO
	goto b9
cc:
	es = iy - ix
	goto cd
ce:
	dK = gQ
	gX = 0
	gY = gP
	goto E
cg:
	dK = ca
	gX = dI
	gY = gR
	goto E
ch:
	nh = nb + 4294967296
	goto ci
cj:
	gV = nk
	nn = dI
	no = gU
	goto ck
bU:
	nq = 0
	nA = nq
	nB = nq
	goto bX
bY:
	nE = 0
	nO = nE
	nP = nE
	goto b0
b1:
	nX = 0
	rz = 0
	goto b4
b5:
	n7 = 0
	rB = 0
	goto b7
x:
	dV = he
	hm = hd
	hn = 0
	goto y
bk:
	iB = base.I32_wrap_i64(hf) - ev
	goto bl
bn:
	ok = oj + 4294967296
	goto bo
bp:
	on = 0
	ox = on
	oy = on
	goto bs
bt:
	oB = 0
	oL = oB
	oM = oB
	goto bv
bx:
	ew = iD - iC
	goto by
bz:
	d2 = hw
	hD = 0
	hE = hv
	goto A
bB:
	d2 = cs
	hD = d0
	hE = hx
	goto A
bC:
	oZ = oT + 4294967296
	goto bD
bE:
	hB = o2
	o5 = d0
	o6 = hA
	goto bF
bG:
	pf = 0
	rM = 0
	goto bJ
bK:
	pp = 0
	rO = 0
	goto bM
bN:
	px = 0
	rQ = 0
	goto bQ
bR:
	pI = 0
	rS = 0
	goto bT
aU:
	eC = iJ - iI
	goto aV
aW:
	d6 = hQ
	hX = 0
	hY = hP
	goto s
aY:
	d6 = cL
	hX = d4
	hY = hR
	goto s
aZ:
	pZ = pT + 4294967296
	goto a0
a1:
	hV = p2
	p5 = d4
	p6 = hU
	goto a2
t:
	ea = h2
	ia = h1
	ib = 0
	goto u
a4:
	iK = base.I32_wrap_i64(h3) - eD
	goto a5
a7:
	qk = qj + 4294967296
	goto a8
a9:
	qn = 0
	qx = qn
	qy = qn
	goto bc
bd:
	qB = 0
	qL = qB
	qM = qB
	goto bf
bg:
	if guarded {
		if uint64(j) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(bj) >= m.MaxMem {
			panic(oob{})
		}
	}
	ef = 0
	r5 = r4
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = bj + ef
	N = ef + j
	if !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+8)) >= 1<<48 {
		panic(oob{})
	}
	tv = *(*int64)(unsafe.Add(a, uint64(N)))
	if !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(L))) = tv
	bz = 8
	if !guarded && uint64(N+bz)|(m.MemSize.Load()-uint64(N+bz+8)) >= 1<<48 {
		panic(oob{})
	}
	tw = *(*int64)(unsafe.Add(a, uint64(N+bz)))
	if !guarded && uint64(L+bz)|(m.MemSize.Load()-uint64(L+bz+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(L+bz))) = tw
	bA = 16
	if !guarded && uint64(N+bA)|(m.MemSize.Load()-uint64(N+bA+8)) >= 1<<48 {
		panic(oob{})
	}
	tx = *(*int64)(unsafe.Add(a, uint64(N+bA)))
	if !guarded && uint64(L+bA)|(m.MemSize.Load()-uint64(L+bA+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(L+bA))) = tx
	bB = 24
	if !guarded && uint64(N+bB)|(m.MemSize.Load()-uint64(N+bB+8)) >= 1<<48 {
		panic(oob{})
	}
	ty = *(*int64)(unsafe.Add(a, uint64(N+bB)))
	if !guarded && uint64(L+bB)|(m.MemSize.Load()-uint64(L+bB+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(L+bB))) = ty
	iL = r5 + 4
	if bm&252 != iL {
		ef = ef + 32
		r5 = iL
		goto cY
	}
	if r3 == 0 {
		goto v
	}
	r6 = iL
	goto bh
}
func Fn11440(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64, l6 int64) int64 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var at, au, aQ, aR, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg int32
	var ch, ci, cj, ck, aS, aT, aU, aV, aW, cl, cm, cn, co, cp, j, cq int32
	var k, cr, aX, aY, av, aZ, aw, f, i, a0, ax, af, a1, a2, a3, a4 int32
	var a5, a6, I, ag, a7, a8, a9, ba, n, J, bb, bc, bd, K, ay, cs int32
	var be, bf, bg, bh, bi, bj, ct, bk, bl, cu, cv, bm, bn, bo, bp, bq int32
	var br, bs, az, bt, bu, bv, cw, cx, bw, bx, cy, D, cz, cA, cB, aA int32
	var L, E, by, cC, ah, cD, ai, cE, cF, cG, bz, cH, bA, cI, cJ, bB int32
	var aB, aC int32
	var aD, cK, g, c, v, h, w, N, cL, e, aj, bC, bD, bE, ak, bF int64
	var O, u, bG, q, o, B, r, bH, cM, C, bI, aE, aF, b, bJ, aG int64
	var bK, al, bL, aH, bM, am, bN, aI, aJ, bO, bP, aK, an, aL, aM, bQ int64
	var ao, P, cN, cO, bR, cP, cQ, aN, cR, aO, bS, s, x, bT, F, ap int64
	var Q, bU, p, aq, bV, y, cS, bW, G, cT, l, bX, R, S, T, bY int64
	var cU, cV, U, cW, bZ, V, ar, W, t, as, z, X, Y, H, b0, cX int64
	var Z, cY, cZ, aa, c0, b1, c1, c2, ab, ac, b2, c3, c4, b3, ad, ae int64
	var c5, b4, c6, A, aP int64
	_ = cv
	at = 0
	aD = 0
	cK = m.G0
	g = cK - 80
	m.G0 = g
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+72)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g)+64)) = l4
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+80)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g)+72)) = l3
	*(*int64)(unsafe.Add(a, uint64(g)+56)) = l5
	*(*int64)(unsafe.Add(a, uint64(g)+48)) = l6
	*(*int64)(unsafe.Add(a, uint64(g)+40)) = aD
	*(*int32)(unsafe.Add(a, uint64(g)+36)) = at
	*(*int32)(unsafe.Add(a, uint64(g)+32)) = at
	c = g + 36
	v = g + 72
	h = g - -64
	w = g + 56
	N = g + 48
	m.StepsLeft = d - 1
	cL = Fn11464(m, l2)
	a = m.M
	d = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(g+40))) = cL
	e = g + 32
	*(*int32)(unsafe.Add(a, uint64(e))) = at
	if l2 <= 10094848 {
		goto S
	}
	if l2 <= 10488064 {
		goto T
	}
	if l2 <= 10750207 {
		goto U
	}
	if l2 <= 10750507 {
		goto V
	}
	if l2 <= 10750707 {
		goto W
	}
	switch l2 - 10750708 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	case 3, 4:
		goto c
	case 5:
		goto aa
	default:
	}
	switch l2 - 10815744 {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
	}
	if l2 == 10813441 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint64(c))) = 1
g:
	if l2 <= 10160448 {
		goto ad
	}
	if l2 <= 10488163 {
		goto ae
	}
	if l2 <= 10619147 {
		goto af
	}
	aW = l2 - 10619168
	if 59 < uint32(aW) {
		goto w
	}
	bF = base.I64_extend_i32_u(aW)
	if int64(1)<<(uint(bF)%64)&1074791425 != 0 {
		goto l
	}
	if bF != 59 {
		goto w
	}
	cl = *(*int32)(unsafe.Add(a, uint64(e)))
	*(*int32)(unsafe.Add(a, uint64(e))) = cl | 128
a:
	j = *(*int32)(unsafe.Add(a, uint64(g)+36))
	if 255 < uint32(j) {
		goto x
	}
	switch j - 3 {
	case 0, 6:
		goto x
	default:
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint64(g)+24)) = u
	*(*int64)(unsafe.Add(a, uint64(g)+16)) = u
	*(*int64)(unsafe.Add(a, uint64(g)+8)) = u
	bG = *(*int64)(unsafe.Add(a, uint64(g)+40))
	q = *(*int64)(unsafe.Add(a, uint64(g)+72))
	o = *(*int64)(unsafe.Add(a, uint64(g)+64))
	B = *(*int64)(unsafe.Add(a, uint64(g)+56))
	r = *(*int64)(unsafe.Add(a, uint64(g)+48))
	k = *(*int32)(unsafe.Add(a, uint64(g)+32))
	bH = 16
	cM = m.G0
	C = cM - bH
	m.G0 = C
	if guarded && uint64(l0+100) >= m.MaxMem || !guarded && uint64(l0+100)|(m.MemSize.Load()-uint64(l0+100+4)) >= 1<<48 {
		panic(oob{})
	}
	cr = *(*int32)(unsafe.Add(a, uint64(l0+100)))
	if cr != 0 {
		A = u
		goto j
	}
	switch j - 512 {
	case 0:
		goto ag
	case 1, 81, 128:
		goto ah
	case 2:
		goto ai
	case 3:
		goto aj
	case 4:
		goto ak
	case 5:
		goto al
	case 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 119, 120, 121, 122, 123, 124, 125, 126, 127:
		goto y
	case 32, 112:
		goto am
	case 64:
		goto an
	case 80:
		goto ao
	case 82:
		goto ap
	case 96:
		goto aq
	case 97:
		goto ar
	case 113:
		goto as
	case 114:
		goto at
	case 115:
		goto au
	case 116:
		goto av
	case 117:
		goto aw
	case 118:
		goto z
	case 129:
		goto A
	case 130:
		goto ax
	case 131:
		goto ay
	default:
	}
	aX = 8
	switch j - 256 {
	case 0:
		f = 1
		i = k
		goto b
	case 1:
		goto az
	case 2, 16:
		goto z
	case 3, 4, 5, 8, 9, 10, 11, 12, 13, 14, 15:
		goto y
	case 6:
		av = aX
		goto B
	case 7:
		goto A
	case 17:
		goto aA
	default:
	}
	switch j - 5 {
	case 0:
		av = aX
		goto B
	default:
	case 2:
		goto aB
	}
y:
	if uint32(j) < 256 {
		goto aC
	}
	aY = 0
aD:
	av = aY
B:
	if 255 < uint32(j) {
		aw = k
		goto C
	}
	if int32(1)<<(uint(j)%32)&208 != 0 {
		goto aE
	}
	aZ = 0
aF:
	if aZ != 0 {
		aw = k
		goto C
	}
	aw = k | 4096
C:
	f = av
	i = aw
b:
	if 134217727 < uint32(l2) {
		goto m
	}
	if l2 == 0 {
		goto m
	}
	if bG == 0 {
		goto m
	}
	if f == 0 {
		goto m
	}
	if j == 3 {
		goto m
	}
	if j != 9 {
		goto aG
	}
m:
	*(*int32)(unsafe.Add(a, uint64(l0+100))) = -34
	A = u
j:
	m.G0 = C + 16
	aP = A
D:
	m.G0 = g + 80
	m.StepsLeft = d
	return aP
d:
	*(*int32)(unsafe.Add(a, uint64(c))) = 6
	ck = *(*int32)(unsafe.Add(a, uint64(e)))
	*(*int32)(unsafe.Add(a, uint64(e))) = ck | 68
	ak = 0
	*(*int64)(unsafe.Add(a, uint64(N))) = ak
	*(*int64)(unsafe.Add(a, uint64(w))) = ak
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h))) = ak
	*(*int64)(unsafe.Add(a, uint64(v))) = ak
	goto g
E:
	if l2 != 10551297 {
		goto c
	}
	goto d
e:
	*(*int32)(unsafe.Add(a, uint64(c))) = 3
	goto g
i:
	*(*int32)(unsafe.Add(a, uint64(c))) = 2
	*(*int64)(unsafe.Add(a, uint64(v))) = 0
	bE = 1
	*(*int64)(unsafe.Add(a, uint64(w))) = bE
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h))) = bE
	goto g
F:
	if l2 == 10616833 {
		goto d
	}
	if l2 != 10619147 {
		goto c
	}
	goto i
aH:
	if l2 == 10092545 {
		goto d
	}
	goto c
ac:
	*(*int32)(unsafe.Add(a, uint64(c))) = 273
	goto a
ab:
	*(*int32)(unsafe.Add(a, uint64(c))) = 272
	goto a
aI:
	*(*int32)(unsafe.Add(a, uint64(c))) = 262
	cj = *(*int32)(unsafe.Add(a, uint64(e)))
	*(*int32)(unsafe.Add(a, uint64(e))) = cj | 4
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint64(c))) = 643
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint64(c))) = 642
	goto a
Y:
	*(*int32)(unsafe.Add(a, uint64(c))) = 641
	ci = *(*int32)(unsafe.Add(a, uint64(e)))
	*(*int32)(unsafe.Add(a, uint64(e))) = ci | 2048
	goto a
X:
	*(*int32)(unsafe.Add(a, uint64(c))) = 640
	goto a
aJ:
	*(*int32)(unsafe.Add(a, uint64(c))) = 609
	goto a
aK:
	*(*int32)(unsafe.Add(a, uint64(c))) = 608
	goto a
aL:
	*(*int32)(unsafe.Add(a, uint64(c))) = 630
	ch = *(*int32)(unsafe.Add(a, uint64(e)))
	*(*int32)(unsafe.Add(a, uint64(e))) = ch | 2048
	goto a
aM:
	*(*int32)(unsafe.Add(a, uint64(c))) = 629
	cg = *(*int32)(unsafe.Add(a, uint64(e)))
	*(*int32)(unsafe.Add(a, uint64(e))) = cg | 2048
	goto a
aN:
	*(*int32)(unsafe.Add(a, uint64(c))) = 258
	cf = *(*int32)(unsafe.Add(a, uint64(e)))
	*(*int32)(unsafe.Add(a, uint64(e))) = cf | 2048
	goto a
aO:
	*(*int32)(unsafe.Add(a, uint64(c))) = 628
	goto a
aP:
	*(*int32)(unsafe.Add(a, uint64(c))) = 627
	goto a
aQ:
	*(*int32)(unsafe.Add(a, uint64(c))) = 626
	ce = *(*int32)(unsafe.Add(a, uint64(e)))
	*(*int32)(unsafe.Add(a, uint64(e))) = ce | 2048
	goto a
aR:
	*(*int32)(unsafe.Add(a, uint64(c))) = 625
	goto a
aS:
	*(*int32)(unsafe.Add(a, uint64(c))) = 624
	goto a
aT:
	*(*int32)(unsafe.Add(a, uint64(c))) = 576
	goto a
aU:
	*(*int32)(unsafe.Add(a, uint64(c))) = 517
	goto a
aV:
	*(*int32)(unsafe.Add(a, uint64(c))) = 516
	goto a
aW:
	*(*int32)(unsafe.Add(a, uint64(c))) = 515
	goto a
aX:
	*(*int32)(unsafe.Add(a, uint64(c))) = 514
	goto a
aY:
	*(*int32)(unsafe.Add(a, uint64(c))) = 513
	goto a
aZ:
	*(*int32)(unsafe.Add(a, uint64(c))) = 512
	goto a
a0:
	if l2 != 10750308 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint64(c))) = 544
	goto a
a1:
	*(*int32)(unsafe.Add(a, uint64(c))) = 592
	goto a
a2:
	*(*int32)(unsafe.Add(a, uint64(c))) = 594
	goto a
a3:
	*(*int32)(unsafe.Add(a, uint64(c))) = 593
	goto a
a4:
	*(*int32)(unsafe.Add(a, uint64(c))) = 258
	goto a
a5:
	*(*int32)(unsafe.Add(a, uint64(c))) = 257
	goto a
a6:
	*(*int32)(unsafe.Add(a, uint64(c))) = 256
	goto a
a7:
	*(*int32)(unsafe.Add(a, uint64(c))) = 5
	cd = *(*int32)(unsafe.Add(a, uint64(e)))
	*(*int32)(unsafe.Add(a, uint64(e))) = cd | 4
	goto a
a8:
	*(*int32)(unsafe.Add(a, uint64(c))) = 1
	cc = *(*int32)(unsafe.Add(a, uint64(e)))
	*(*int32)(unsafe.Add(a, uint64(e))) = cc | 4
	goto a
a9:
	*(*int32)(unsafe.Add(a, uint64(c))) = 5
	*(*int64)(unsafe.Add(a, uint64(v))) = 0
	*(*int64)(unsafe.Add(a, uint64(N))) = 549764202512
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h))) = 281474976710655
	*(*int64)(unsafe.Add(a, uint64(w))) = 1
	goto a
ba:
	*(*int32)(unsafe.Add(a, uint64(c))) = 5
	cb = *(*int32)(unsafe.Add(a, uint64(e)))
	*(*int32)(unsafe.Add(a, uint64(e))) = cb | 132
	bD = 0
	*(*int64)(unsafe.Add(a, uint64(N))) = bD
	*(*int64)(unsafe.Add(a, uint64(v))) = bD
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h))) = 9223372036854775807
	*(*int64)(unsafe.Add(a, uint64(w))) = 1
	goto a
bb:
	*(*int32)(unsafe.Add(a, uint64(c))) = 5
	ca = *(*int32)(unsafe.Add(a, uint64(e)))
	*(*int32)(unsafe.Add(a, uint64(e))) = ca | 132
	bC = 0
	*(*int64)(unsafe.Add(a, uint64(N))) = bC
	*(*int64)(unsafe.Add(a, uint64(v))) = bC
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h))) = 8589934591
	*(*int64)(unsafe.Add(a, uint64(w))) = 1
	goto a
bc:
	*(*int32)(unsafe.Add(a, uint64(c))) = 1
	b9 = *(*int32)(unsafe.Add(a, uint64(e)))
	*(*int32)(unsafe.Add(a, uint64(e))) = b9 | 4
	goto g
n:
	*(*int32)(unsafe.Add(a, uint64(c))) = 8
	goto g
bd:
	*(*int32)(unsafe.Add(a, uint64(c))) = 1
	*(*int64)(unsafe.Add(a, uint64(w))) = 1
	*(*int64)(unsafe.Add(a, uint64(v))) = 0
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h))) = 65535
	goto a
be:
	*(*int32)(unsafe.Add(a, uint64(c))) = 1
	*(*int64)(unsafe.Add(a, uint64(w))) = 1
	*(*int64)(unsafe.Add(a, uint64(v))) = 0
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h))) = 16777215
	goto g
bf:
	if l2 != 10158081 {
		goto c
	}
	goto d
G:
	*(*int32)(unsafe.Add(a, uint64(c))) = 9
	goto g
H:
	*(*int32)(unsafe.Add(a, uint64(c))) = 7
	goto g
bg:
	*(*int32)(unsafe.Add(a, uint64(c))) = 9
	goto a
p:
	*(*int32)(unsafe.Add(a, uint64(c))) = 4
	b8 = *(*int32)(unsafe.Add(a, uint64(e)))
	*(*int32)(unsafe.Add(a, uint64(e))) = b8 | 576
	aj = 0
	*(*int64)(unsafe.Add(a, uint64(N))) = aj
	*(*int64)(unsafe.Add(a, uint64(w))) = aj
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h))) = aj
	*(*int64)(unsafe.Add(a, uint64(v))) = aj
	goto g
bh:
	*(*int32)(unsafe.Add(a, uint64(c))) = 8
	b7 = *(*int32)(unsafe.Add(a, uint64(e)))
	*(*int32)(unsafe.Add(a, uint64(e))) = b7 | 512
	goto a
bi:
	*(*int32)(unsafe.Add(a, uint64(c))) = 1
	b6 = *(*int32)(unsafe.Add(a, uint64(e)))
	*(*int32)(unsafe.Add(a, uint64(e))) = b6 | 512
	goto a
bj:
	*(*int32)(unsafe.Add(a, uint64(c))) = 1
	goto a
bk:
	*(*int32)(unsafe.Add(a, uint64(c))) = 1
	goto g
bl:
	*(*int32)(unsafe.Add(a, uint64(c))) = 1
	b5 = *(*int32)(unsafe.Add(a, uint64(e)))
	*(*int32)(unsafe.Add(a, uint64(e))) = b5 | 1024
	goto a
S:
	if l2 <= 10029311 {
		goto bm
	}
	switch l2 - 10029312 {
	case 0, 7, 100, 101, 102, 103, 104, 105, 106, 107, 108, 111, 112, 113, 200, 201, 206, 216, 221, 237, 270, 271, 357, 359, 362, 363, 367, 370, 372, 380, 405, 406, 506, 511, 512, 513, 606, 615, 616, 618, 620, 623, 635, 646, 655, 656:
		goto e
	case 1, 2, 3, 4, 5, 6, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 98, 99, 110, 114, 115, 116, 117, 118, 119, 120, 121, 122, 123, 124, 125, 126, 127, 128, 129, 130, 131, 132, 133, 134, 135, 136, 137, 138, 139, 140, 141, 142, 143, 144, 145, 146, 147, 148, 149, 150, 151, 152, 153, 154, 155, 156, 157, 158, 159, 160, 161, 162, 163, 164, 165, 166, 167, 168, 169, 170, 171, 172, 173, 174, 175, 176, 177, 178, 179, 180, 181, 182, 183, 184, 185, 186, 187, 188, 189, 190, 191, 192, 193, 194, 195, 196, 197, 198, 199, 202, 203, 207, 208, 209, 211, 214, 217, 219, 220, 222, 225, 230, 239, 240, 241, 242, 243, 244, 245, 246, 247, 248, 249, 250, 251, 252, 253, 254, 255, 256, 257, 258, 259, 260, 261, 262, 263, 264, 265, 266, 267, 268, 269, 272, 273, 274, 275, 276, 277, 278, 279, 280, 281, 282, 283, 284, 285, 286, 287, 288, 289, 290, 291, 292, 293, 294, 295, 296, 297, 298, 299, 300, 301, 302, 303, 304, 305, 306, 307, 308, 309, 310, 311, 312, 313, 314, 315, 316, 317, 318, 319, 320, 321, 322, 323, 324, 325, 326, 327, 328, 329, 330, 331, 332, 333, 334, 335, 336, 337, 338, 339, 340, 341, 342, 343, 344, 345, 346, 347, 348, 349, 350, 351, 352, 353, 354, 356, 358, 360, 361, 364, 365, 368, 369, 371, 373, 374, 375, 376, 377, 378, 379, 381, 382, 383, 384, 385, 386, 387, 388, 389, 390, 391, 392, 393, 394, 395, 396, 397, 398, 399, 400, 401, 402, 403, 404, 408, 409, 410, 411, 412, 413, 414, 415, 416, 417, 418, 419, 420, 421, 422, 423, 424, 425, 426, 427, 428, 429, 430, 431, 432, 433, 434, 435, 436, 437, 438, 439, 440, 441, 442, 443, 444, 445, 446, 447, 448, 449, 450, 451, 452, 453, 454, 455, 456, 457, 458, 459, 460, 461, 462, 463, 464, 465, 466, 467, 468, 469, 470, 471, 472, 473, 474, 475, 476, 477, 478, 479, 480, 481, 482, 483, 484, 485, 486, 487, 488, 489, 490, 491, 492, 493, 494, 495, 496, 497, 498, 499, 501, 503, 504, 505, 507, 508, 509, 510, 514, 515, 516, 517, 518, 519, 520, 521, 522, 523, 524, 525, 526, 527, 528, 529, 530, 531, 532, 533, 534, 535, 536, 537, 538, 539, 540, 541, 542, 543, 544, 545, 546, 547, 548, 549, 550, 551, 552, 553, 554, 555, 556, 557, 558, 559, 560, 561, 562, 563, 564, 565, 566, 567, 568, 569, 570, 571, 572, 573, 574, 575, 576, 577, 578, 579, 580, 581, 582, 583, 584, 585, 586, 587, 588, 589, 590, 591, 592, 593, 594, 595, 596, 597, 598, 599, 600, 601, 602, 603, 604, 605, 607, 608, 609, 610, 611, 612, 613, 614, 617, 619, 621, 622, 624, 625, 626, 627, 628, 629, 630, 631, 632, 633, 634, 636, 637, 638, 639, 640, 641, 642, 643, 644, 645, 647, 648, 649, 650, 651, 652:
		goto c
	case 109, 204, 205, 210, 212, 213, 215, 218, 226, 231, 238, 355, 366, 407, 654:
		goto i
	case 223:
		goto bb
	case 224:
		goto ba
	case 227, 228, 236, 653:
		goto bk
	case 229:
		goto p
	case 232:
		goto bj
	case 233:
		goto bi
	case 234:
		goto bh
	case 235:
		goto a9
	case 500, 502:
		goto G
	case 657:
		goto a8
	default:
		goto aH
	}
bm:
	switch l2 - 9963785 {
	case 0, 1, 3, 9, 11, 12, 16, 20, 21, 23, 28, 29:
		goto i
	case 2, 5, 6, 7, 8, 10, 13, 14, 17, 18, 19, 24, 27, 32:
		goto c
	case 4:
		goto p
	case 15, 22:
		goto e
	case 25:
		goto bl
	case 26, 34:
		goto be
	case 30, 31:
		goto bc
	case 33:
		goto bd
	default:
	}
	if l2 == 9961473 {
		goto d
	}
	if l2 == 10027009 {
		goto d
	}
	goto c
T:
	if l2 <= 10160388 {
		goto bn
	}
	if l2 <= 10225920 {
		goto bo
	}
	if l2 <= 10354688 {
		goto bp
	}
	if l2 <= 10422528 {
		goto bq
	}
	switch l2 - 10422529 {
	case 0:
		goto bg
	case 1:
		goto a7
	case 2, 3:
		goto e
	default:
	}
	if l2 == 10485761 {
		goto d
	}
	goto c
bn:
	switch l2 - 10094849 {
	case 0, 19, 23, 24, 25, 30, 33, 35:
		goto e
	case 1, 3, 4, 7, 8, 9, 10, 12, 13, 14, 16, 17, 31, 32, 34:
		goto c
	case 2, 11, 15, 20, 21:
		goto i
	case 5, 6, 27, 28:
		goto p
	case 18, 22:
		goto G
	case 26, 29:
		goto n
	default:
		goto bf
	}
bo:
	switch l2 - 10160389 {
	case 0, 1:
		goto H
	case 2, 3, 4, 5, 6, 7, 8, 9, 59, 75, 91:
		goto i
	case 10:
		goto a4
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 92, 93, 94, 95, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106:
		goto c
	case 107:
		goto e
	default:
	}
	if l2 == 10223617 {
		goto d
	}
	goto c
bp:
	switch l2 - 10225921 {
	case 0, 1:
		goto e
	case 2, 3:
		goto p
	case 4, 10, 11, 13:
		goto i
	case 5, 6, 7, 8, 12:
		goto c
	case 9:
		goto n
	default:
	}
	switch l2 - 10291457 {
	case 0:
		goto e
	case 1, 2:
		goto c
	case 3:
		goto n
	default:
	}
	if l2 == 10289153 {
		goto d
	}
	goto c
bq:
	if l2 == 10354689 {
		goto d
	}
	if l2 == 10357000 {
		goto aI
	}
	if l2 == 10420225 {
		goto d
	}
	goto c
br:
	if int64(1)<<(uint(base.I64_extend_i32_u(aR))%64)&1125899907892225 == 0 {
		goto F
	}
	goto i
U:
	if l2 <= 10616832 {
		goto bs
	}
	if l2 <= 10682368 {
		goto bt
	}
	switch l2 - 10684673 {
	case 0:
		goto e
	case 1:
		goto c
	case 2:
		goto a5
	case 3:
		goto a6
	default:
	}
	if l2 == 10682369 {
		goto d
	}
	if l2 == 10747905 {
		goto d
	}
	goto c
bs:
	if l2 <= 10551296 {
		goto bu
	}
	au = l2 - 10553601
	if 7 < uint32(au) {
		goto E
	}
	aQ = int32(1) << (uint(au) % 32)
	if aQ&226 != 0 {
		goto i
	}
	if aQ&24 != 0 {
		goto H
	}
	if au != 0 {
		goto E
	}
	goto e
bu:
	switch l2 - 10488065 {
	case 0, 1, 2:
		goto n
	case 3, 4, 5:
		goto e
	default:
	}
	switch l2 - 10488164 {
	case 0:
		goto n
	case 1, 2:
		goto e
	default:
		goto c
	}
bt:
	aR = l2 - 10619177
	if uint32(aR) <= 50 {
		goto br
	}
	goto F
V:
	switch l2 - 10750208 {
	case 0, 1:
		goto e
	case 2:
		goto aZ
	case 3:
		goto aY
	case 4:
		goto aX
	case 5:
		goto aU
	case 6:
		goto aW
	case 7:
		goto aV
	default:
	}
	switch l2 - 10750408 {
	case 0:
		goto aT
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19:
		goto c
	case 20:
		goto a3
	case 21:
		goto a2
	case 22:
		goto a1
	default:
		goto a0
	}
W:
	switch l2 - 10750508 {
	case 0:
		goto aJ
	case 1:
		goto aK
	default:
		goto c
	case 100:
		goto aS
	case 101:
		goto aR
	case 102:
		goto aQ
	case 103:
		goto aP
	case 104:
		goto aO
	case 105, 106:
		goto e
	case 107:
		goto aN
	case 108:
		goto aM
	case 109:
		goto aL
	}
h:
	goto a
r:
	cp = *(*int32)(unsafe.Add(a, uint64(e)))
	*(*int32)(unsafe.Add(a, uint64(e))) = cp | 8
	goto h
I:
	switch l2 - 10029413 {
	case 0, 4:
		goto r
	case 1, 2, 3:
		goto h
	default:
	}
	if l2 != 10029312 {
		goto h
	}
	goto r
l:
	co = *(*int32)(unsafe.Add(a, uint64(e)))
	*(*int32)(unsafe.Add(a, uint64(e))) = co | 32
	goto a
J:
	switch l2 - 10029514 {
	case 0, 4:
		goto r
	case 1, 2, 3:
		goto h
	default:
	}
	if l2 != 10160385 {
		goto h
	}
	goto l
o:
	cn = *(*int32)(unsafe.Add(a, uint64(e)))
	*(*int32)(unsafe.Add(a, uint64(e))) = cn | 4
	goto a
K:
	if uint32(l2-10488065) < 3 {
		goto o
	}
	switch l2 - 10225925 {
	case 0, 7:
		goto o
	default:
		goto h
	}
w:
	if l2 == 10619148 {
		goto l
	}
	if l2 == 10684674 {
		goto l
	}
	goto h
bv:
	if int64(1)<<(uint(base.I64_extend_i32_u(aV))%64)&844437816016899 == 0 {
		goto K
	}
	goto l
bw:
	cm = *(*int32)(unsafe.Add(a, uint64(e)))
	*(*int32)(unsafe.Add(a, uint64(e))) = cm | 576
	goto h
bx:
	if int64(1)<<(uint(base.I64_extend_i32_u(aS))%64)&68853809647 == 0 {
		goto I
	}
	goto l
ad:
	if l2 <= 10029513 {
		goto by
	}
	aT = l2 - 10094852
	if 31 < uint32(aT) {
		goto J
	}
	aU = int32(1) << (uint(aT) % 32)
	if aU&17539 != 0 {
		goto bw
	}
	if aU&-1006632960 == 0 {
		goto J
	}
	goto o
by:
	aS = l2 - 9963776
	if uint32(aS) <= 36 {
		goto bx
	}
	goto I
ae:
	aV = l2 - 10160449
	if uint32(aV) <= 49 {
		goto bv
	}
	goto K
af:
	if uint32(l2-10553603) < 6 {
		goto o
	}
	switch l2 - 10488164 {
	case 0, 2:
		goto o
	default:
		goto h
	}
x:
	O = l0 + 100
	if guarded && uint64(O) >= m.MaxMem || !guarded && uint64(O)|(m.MemSize.Load()-uint64(O+4)) >= 1<<48 {
		panic(oob{})
	}
	cq = *(*int32)(unsafe.Add(a, uint64(O)))
	if cq != 0 {
		aP = aD
		goto D
	}
	*(*int32)(unsafe.Add(a, uint64(O))) = -22
	aP = aD
	goto D
ay:
	f = 194
	i = k
	goto b
ax:
	f = 1784
	i = k
	goto b
A:
	f = 16
	i = k
	goto b
ar:
	f = 168
	i = k
	goto b
aq:
	f = 2040
	i = k
	goto b
aA:
	f = 24
	i = k
	goto b
av:
	f = 328
	i = k
	goto b
au:
	f = 1000
	i = k
	goto b
aw:
	f = 80
	i = k
	goto b
at:
	f = 280
	i = k
	goto b
as:
	f = 64
	i = k
	goto b
an:
	f = 1232
	i = k
	goto b
al:
	f = 772
	i = k
	goto b
ak:
	f = 560
	i = k
	goto b
aj:
	f = 152
	i = k
	goto b
ai:
	f = 480
	i = k
	goto b
ag:
	f = 1048
	i = k
	goto b
am:
	f = 40
	i = k
	goto b
ao:
	f = 256
	i = k
	goto b
ap:
	f = 32
	i = k
	goto b
ah:
	f = 12
	i = k
	goto b
z:
	f = 4
	i = k
	goto b
az:
	f = 2
	i = k
	goto b
aB:
	f = base.I32_wrap_i64(o) + 1
	i = k
	goto b
aC:
	aY = 4
	goto aD
aE:
	aZ = base.B2i32(uint32(j) <= 7)
	goto aF
aG:
	a0 = 0
	switch j - 1 {
	case 0, 4:
		goto s
	case 1:
		goto bz
	case 2, 8:
		goto bA
	case 3, 5:
		n = a0
		goto f
	case 6:
		goto bB
	case 7:
		goto bC
	default:
	}
	if uint32(j-256) < 3 {
		goto s
	}
	n = a0
f:
	J = n
t:
	if J != 0 {
		goto bD
	}
	if i&2048 != 0 {
		goto bE
	}
	switch j - 4 {
	case 0:
		goto bF
	default:
	case 2:
		goto bG
	}
	bb = f << 1
	if j&-3 == 5 {
		goto bH
	}
	bc = 0
bI:
	if 255 < uint32(j) {
		goto bJ
	}
	bd = bc
bK:
	K = i
	ay = bd
L:
	cs = base.B2i32(255 < uint32(j))
	bI = *(*int64)(unsafe.Add(a, uint64(g+24)))
	be = cs & base.B2i32(bI != 0)
	if be != 0 {
		goto bL
	}
	bf = 0
bM:
	aE = *(*int64)(unsafe.Add(a, uint64(g+bH)))
	if aE != 0 {
		goto bN
	}
	bg = 0
bO:
	if 255 < uint32(j) {
		goto bP
	}
	bh = 0
bQ:
	aF = *(*int64)(unsafe.Add(a, uint64(g+8)))
	if aF != 0 {
		goto bR
	}
	bi = 0
bS:
	if 255 < uint32(j) {
		goto bT
	}
	bj = 0
bU:
	m.StepsLeft = d - 1
	b = Fn3516(m, base.I64_extend_i32_u(ay+bf+bh+bj)+248, 3520, -1)
	a = m.M
	d = m.StepsLeft
	if b == 0 {
		goto bV
	}
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b))) = b
	if !guarded && uint64(b+8)|(m.MemSize.Load()-uint64(b+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+8))) = b
	if !guarded && uint64(b+168)|(m.MemSize.Load()-uint64(b+168+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+168))) = base.I64_extend_i32_u(K)
	*(*int32)(unsafe.Add(a, uint64(b+88))) = j
	*(*int64)(unsafe.Add(a, uint64(b+80))) = bG
	*(*int32)(unsafe.Add(a, uint64(b+72))) = l2
	*(*int64)(unsafe.Add(a, uint64(b+56))) = l1
	*(*int64)(unsafe.Add(a, uint64(b+32))) = l0
	*(*int64)(unsafe.Add(a, uint64(b+152))) = B
	*(*int64)(unsafe.Add(a, uint64(b+104))) = o
	*(*int64)(unsafe.Add(a, uint64(b+96))) = q
	*(*int64)(unsafe.Add(a, uint64(b+112))) = r
	bk = 0
	*(*int32)(unsafe.Add(a, uint64(b+148))) = bk
	bl = 1
	*(*int32)(unsafe.Add(a, uint64(b+128))) = bl
	*(*int32)(unsafe.Add(a, uint64(b+120))) = bl
	if guarded && uint64(b - -64) >= m.MaxMem || !guarded && uint64(b - -64)|(m.MemSize.Load()-uint64(b - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b - -64))) = 796448
	aG = b + 16
	*(*int64)(unsafe.Add(a, uint64(aG))) = aG
	*(*int64)(unsafe.Add(a, uint64(b+24))) = aG
	bK = b + 52
	cu = *(*int32)(unsafe.Add(a, uint64(bK)))
	cv = base.B2i32(j != 7)
	if j != 7 {
		goto bW
	}
	bm = 64
bX:
	bn = 128
	if j != 7 {
		goto bY
	}
	bo = bn
bZ:
	if 255 < uint32(j) {
		goto b0
	}
	bp = bo
b1:
	if 255 < uint32(j) {
		goto b2
	}
	bq = 32
b3:
	if j != 5 {
		goto b4
	}
	br = 0
b5:
	if j != 7 {
		goto b6
	}
	bs = 0
b7:
	az = int32(uint32(K)>>2)&512 | cu&-993 | (bm | bp | bs)
	*(*int32)(unsafe.Add(a, uint64(bK))) = az
	*(*int32)(unsafe.Add(a, uint64(b+124))) = f
	switch j - 3 {
	case 0, 6:
		goto b8
	default:
	}
b9:
	al = b + 200
	bt = base.I32_wrap_i64(r)
	if !guarded && uint64(al)|(m.MemSize.Load()-uint64(al+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(al))) = bt
	bL = b + 196
	*(*int32)(unsafe.Add(a, uint64(bL))) = bt
	*(*int64)(unsafe.Add(a, uint64(b+176))) = 0
	aH = b + 248
	bu = az & 32
	if bu != 0 {
		goto ca
	}
	bM = aH
cb:
	if !guarded && uint64(b+232)|(m.MemSize.Load()-uint64(b+232+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+232))) = bM
	am = b + 240
	bN = base.I64_extend_i32_u(f)
	if bu != 0 {
		goto cc
	}
	aI = aH + bN
cd:
	if !guarded && uint64(am)|(m.MemSize.Load()-uint64(am+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(am))) = aI
	if be == 0 {
		goto M
	}
	if az&256 != 0 {
		goto ce
	}
	aJ = aI + bN
cf:
	*(*int64)(unsafe.Add(a, uint64(b+208))) = aJ
	bO = base.I64_extend_i32_u(f)
	if bO == 0 {
		goto M
	}
	base.MemoryCopy64(m, aJ, bI, bO)
M:
	if K&4096 == 0 {
		goto u
	}
	bP = *(*int64)(unsafe.Add(a, uint64(b+208)))
	if aE == 0 {
		aL = bP
		goto N
	}
	aK = base.I64_extend_i32_u(f)
	an = bP + aK
	*(*int64)(unsafe.Add(a, uint64(b+216))) = an
	if aK == 0 {
		aL = an
		goto N
	}
	base.MemoryCopy64(m, an, aE, aK)
	aL = an
N:
	if aF == 0 {
		goto u
	}
	aM = base.I64_extend_i32_u(f)
	bQ = aL + aM
	*(*int64)(unsafe.Add(a, uint64(b+224))) = bQ
	if aM == 0 {
		goto u
	}
	base.MemoryCopy64(m, bQ, aF, aM)
u:
	if guarded && uint64(b - -64) >= m.MaxMem || !guarded && uint64(b - -64)|(m.MemSize.Load()-uint64(b - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	ao = *(*int64)(unsafe.Add(a, uint64(b - -64)))
	P = 8
	if guarded && uint64(ao+P) >= m.MaxMem || !guarded && uint64(ao+P)|(m.MemSize.Load()-uint64(ao+P+8)) >= 1<<48 {
		panic(oob{})
	}
	cN = *(*int64)(unsafe.Add(a, uint64(ao+P)))
	cO = *(*int64)(unsafe.Add(a, uint64(am)))
	if guarded && uint64(C) >= m.MaxMem || !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(C)+8)) = cO
	bv = 0
	m.StepsLeft = d - 1
	m.T0[cN].(func(*base.Module, int64, int32, int64))(m, b, bv, C+P)
	a = m.M
	d = m.StepsLeft
	cw = int32(*(*uint8)(unsafe.Add(a, uint64(b+53))))
	if cw&2 == bv {
		goto cg
	}
	bw = *(*int32)(unsafe.Add(a, uint64(b+120)))
	*(*int32)(unsafe.Add(a, uint64(b+128))) = bw
	bx = bw
ch:
	cy = *(*int32)(unsafe.Add(a, uint64(b+124)))
	bR = base.I64_extend_i32_u(cy * bx)
	if bR != 0 {
		goto ci
	}
cj:
	D = *(*int32)(unsafe.Add(a, uint64(b+72)))
	if guarded && uint64(l0+96) >= m.MaxMem || !guarded && uint64(l0+96)|(m.MemSize.Load()-uint64(l0+96+2)) >= 1<<48 {
		panic(oob{})
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint64(l0+96))))
	cA = base.I32_rem_u_s(D, cz)
	cB = *(*int32)(unsafe.Add(a, uint64(b+88)))
	if 255 < uint32(cB) {
		goto q
	}
	aA = D&268369920 | 1
	if D == aA {
		goto q
	}
	aN = 0
	if l0 == aN {
		goto ck
	}
	if guarded && uint64(l0+24) >= m.MaxMem || !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	cR = *(*int64)(unsafe.Add(a, uint64(l0+24)))
	m.StepsLeft = d - 1
	Fn1488(m, cR)
	a = m.M
	d = m.StepsLeft
	L = aA & 268435455
	if 134217728 <= uint32(L) {
		goto cl
	}
	cD = int32(*(*uint16)(unsafe.Add(a, uint64(l0+96))))
	ai = base.I32_rem_u_s(L, cD)
	if guarded && uint64(l0 - -64) >= m.MaxMem || !guarded && uint64(l0 - -64)|(m.MemSize.Load()-uint64(l0 - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	F = *(*int64)(unsafe.Add(a, uint64(l0 - -64)))
	if F != 0 {
		goto cm
	}
cn:
	Q = *(*int64)(unsafe.Add(a, uint64(l0+72)))
	if Q == 0 {
		goto co
	}
	if guarded && uint64(Q+base.I64_extend_i32_u(ai)<<3) >= m.MaxMem || !guarded && uint64(Q+base.I64_extend_i32_u(ai)<<3)|(m.MemSize.Load()-uint64(Q+base.I64_extend_i32_u(ai)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	bU = *(*int64)(unsafe.Add(a, uint64(Q+base.I64_extend_i32_u(ai)<<3)))
	if bU == 0 {
		goto cp
	}
	p = bU
cq:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if guarded && uint64(p+24) >= m.MaxMem || !guarded && uint64(p+24)|(m.MemSize.Load()-uint64(p+24+8)) >= 1<<48 {
		panic(oob{})
	}
	aq = *(*int64)(unsafe.Add(a, uint64(p+24)))
	if guarded && uint64(aq+72) >= m.MaxMem || !guarded && uint64(aq+72)|(m.MemSize.Load()-uint64(aq+72+4)) >= 1<<48 {
		panic(oob{})
	}
	cF = *(*int32)(unsafe.Add(a, uint64(aq+72)))
	if cF == L {
		goto cr
	}
	if guarded && uint64(p+16) >= m.MaxMem || !guarded && uint64(p+16)|(m.MemSize.Load()-uint64(p+16+8)) >= 1<<48 {
		panic(oob{})
	}
	bV = *(*int64)(unsafe.Add(a, uint64(p+16)))
	if bV != 0 {
		p = bV
		goto cq
	}
	y = 0
k:
	cS = *(*int64)(unsafe.Add(a, uint64(l0+24)))
	m.StepsLeft = d - 1
	Fn1491(m, cS)
	a = m.M
	d = m.StepsLeft
	bW = y
cs:
	if bW != 0 {
		goto q
	}
	G = 0
	m.StepsLeft = d - 1
	cT = Fn11440(m, l0, G, aA, G, G, G, G)
	a = m.M
	d = m.StepsLeft
	if cT != G {
		goto q
	}
	cG = *(*int32)(unsafe.Add(a, uint64(l0+100)))
	aC = cG
O:
	if aC != 0 {
		goto ct
	}
	ab = l0 + 24
	if guarded && uint64(ab) >= m.MaxMem || !guarded && uint64(ab)|(m.MemSize.Load()-uint64(ab+8)) >= 1<<48 {
		panic(oob{})
	}
	ac = *(*int64)(unsafe.Add(a, uint64(ab)))
	b2 = 0
	c3 = m.G1
	if guarded && uint64(ac) >= m.MaxMem || !guarded && uint64(ac)|(m.MemSize.Load()-uint64(ac+8)) >= 1<<48 {
		panic(oob{})
	}
	c4 = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(ac))), base.Ui64(b2), base.Ui64(c3)))
	if c4 != b2 {
		goto cu
	}
cv:
	*(*int64)(unsafe.Add(a, uint64(b))) = l0 + 32
	b3 = l0 + 40
	ad = *(*int64)(unsafe.Add(a, uint64(b3)))
	*(*int64)(unsafe.Add(a, uint64(b+8))) = ad
	*(*int64)(unsafe.Add(a, uint64(b3))) = b
	if guarded && uint64(ad) >= m.MaxMem || !guarded && uint64(ad)|(m.MemSize.Load()-uint64(ad+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ad))) = b
	ae = *(*int64)(unsafe.Add(a, uint64(ab)))
	c5 = 0
	b4 = m.G1
	if guarded && uint64(ae) >= m.MaxMem || !guarded && uint64(ae)|(m.MemSize.Load()-uint64(ae+8)) >= 1<<48 {
		panic(oob{})
	}
	c6 = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(ae))), base.Ui64(b4), base.Ui64(c5)))
	if c6 != b4 {
		goto cw
	}
cx:
	A = b
	goto j
bB:
	ag = -34
	if r != 0 {
		goto cy
	}
	a7 = 0
cz:
	if B == 0 {
		goto cA
	}
	a8 = a7
cB:
	if o < q {
		goto cC
	}
	a9 = a8
cD:
	if q < 0 {
		goto cE
	}
	ba = a9
cF:
	n = ba
	goto f
bA:
	I = -34
	if o < q {
		n = I
		goto f
	}
	if r < q {
		n = I
		goto f
	}
	if q < 0 {
		n = I
		goto f
	}
	if o < r {
		n = I
		goto f
	}
	if base.B2i32(B != 0)&base.B2i32(64 <= o) != 0 {
		n = I
		goto f
	}
	if r <= 63 {
		goto cG
	}
cH:
	J = 0
	goto t
bC:
	a5 = -34
	if o == 0 {
		n = a5
		goto f
	}
	if q|B != 0 {
		n = a5
		goto f
	}
	if r&(o^-1) == 0 {
		goto cI
	}
	a6 = -34
cJ:
	J = a6
	goto t
s:
	af = -34
	if r < q {
		goto cK
	}
	a1 = 0
cL:
	if B == 0 {
		goto cM
	}
	a2 = a1
cN:
	if o < q {
		goto cO
	}
	a3 = a2
cP:
	if o < r {
		goto cQ
	}
	a4 = a3
cR:
	J = a4
	goto t
bz:
	ax = -34
	if q < 0 {
		n = ax
		goto f
	}
	if 1 < o {
		n = ax
		goto f
	}
	if B != 1 {
		n = ax
		goto f
	}
	goto s
cK:
	a1 = af
	goto cL
cM:
	a2 = af
	goto cN
cO:
	a3 = af
	goto cP
cQ:
	a4 = af
	goto cR
cI:
	a6 = 0
	goto cJ
cG:
	if base.I32_wrap_i64(int64(uint64(B)>>(uint(r)%64)))&1 != 0 {
		n = -22
		goto f
	}
	goto cH
cy:
	a7 = ag
	goto cz
cA:
	a8 = ag
	goto cB
cC:
	a9 = ag
	goto cD
cE:
	ba = ag
	goto cF
bD:
	*(*int32)(unsafe.Add(a, uint64(l0+100))) = J
	A = u
	goto j
bE:
	*(*int32)(unsafe.Add(a, uint64(l0+100))) = -22
	A = u
	goto j
bG:
	K = i | 4
	ay = 0
	goto L
bF:
	K = i | 576
	ay = 0
	goto L
bH:
	bc = bb
	goto bI
bJ:
	bd = bb
	goto bK
bL:
	bf = f
	goto bM
bN:
	bg = f
	goto bO
bP:
	bh = bg
	goto bQ
bR:
	bi = f
	goto bS
bT:
	bj = bi
	goto bU
bV:
	bJ = l0 + 100
	ct = *(*int32)(unsafe.Add(a, uint64(bJ)))
	if ct != 0 {
		A = u
		goto j
	}
	*(*int32)(unsafe.Add(a, uint64(bJ))) = -12
	A = u
	goto j
bW:
	bm = bk
	goto bX
bY:
	bo = 0
	goto bZ
b0:
	bp = bn
	goto b1
b2:
	bq = 0
	goto b3
b4:
	br = bq
	goto b5
b6:
	bs = br
	goto b7
b8:
	*(*int64)(unsafe.Add(a, uint64(b+160))) = 0
	goto b9
ca:
	bM = bL
	goto cb
cc:
	aI = al
	goto cd
ce:
	aJ = aH
	goto cf
cg:
	cx = *(*int32)(unsafe.Add(a, uint64(b+128)))
	bx = cx
	goto ch
ci:
	cP = *(*int64)(unsafe.Add(a, uint64(b+232)))
	cQ = *(*int64)(unsafe.Add(a, uint64(b+240)))
	base.MemoryCopy64(m, cP, cQ, bR)
	goto cj
q:
	bz = *(*int32)(unsafe.Add(a, uint64(l0+100)))
	if bz != 0 {
		aB = bz
		goto P
	}
	m.StepsLeft = d - 1
	l = Fn3506(m, 64, 3520)
	a = m.M
	d = m.StepsLeft
	if l == 0 {
		goto cS
	}
	cI = 0
	if guarded && uint64(l+40) >= m.MaxMem || !guarded && uint64(l+40)|(m.MemSize.Load()-uint64(l+40+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l+40))) = uint8(cI)
	R = 24
	S = l + R
	if guarded && uint64(S) >= m.MaxMem || !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(S))) = b
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l))) = l
	*(*int64)(unsafe.Add(a, uint64(l+8))) = l
	if guarded && uint64(l0+R) >= m.MaxMem || !guarded && uint64(l0+R)|(m.MemSize.Load()-uint64(l0+R+8)) >= 1<<48 {
		panic(oob{})
	}
	T = *(*int64)(unsafe.Add(a, uint64(l0+R)))
	bY = 0
	cU = m.G1
	if guarded && uint64(T) >= m.MaxMem || !guarded && uint64(T)|(m.MemSize.Load()-uint64(T+8)) >= 1<<48 {
		panic(oob{})
	}
	cV = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(T))), base.Ui64(bY), base.Ui64(cU)))
	if cV != bY {
		goto cT
	}
cU:
	U = l0 + 48
	cW = *(*int64)(unsafe.Add(a, uint64(U)))
	bZ = l0 + 56
	V = *(*int64)(unsafe.Add(a, uint64(bZ)))
	if U == cW {
		goto Q
	}
	if guarded && uint64(V+24) >= m.MaxMem || !guarded && uint64(V+24)|(m.MemSize.Load()-uint64(V+24+8)) >= 1<<48 {
		panic(oob{})
	}
	ar = *(*int64)(unsafe.Add(a, uint64(V+24)))
	if guarded && uint64(ar+72) >= m.MaxMem || !guarded && uint64(ar+72)|(m.MemSize.Load()-uint64(ar+72+4)) >= 1<<48 {
		panic(oob{})
	}
	cJ = *(*int32)(unsafe.Add(a, uint64(ar+72)))
	if uint32(cJ) < uint32(D) {
		goto Q
	}
	W = U
cV:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if guarded && uint64(W) >= m.MaxMem || !guarded && uint64(W)|(m.MemSize.Load()-uint64(W+8)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(a, uint64(W)))
	if t == U {
		goto cW
	}
	if guarded && uint64(t+24) >= m.MaxMem || !guarded && uint64(t+24)|(m.MemSize.Load()-uint64(t+24+8)) >= 1<<48 {
		panic(oob{})
	}
	as = *(*int64)(unsafe.Add(a, uint64(t+24)))
	if guarded && uint64(as+72) >= m.MaxMem || !guarded && uint64(as+72)|(m.MemSize.Load()-uint64(as+72+4)) >= 1<<48 {
		panic(oob{})
	}
	bB = *(*int32)(unsafe.Add(a, uint64(as+72)))
	if uint32(bB) < uint32(D) {
		W = t
		goto cV
	}
	if bB == D {
		goto cX
	}
	z = 8
	if guarded && uint64(t+z) >= m.MaxMem || !guarded && uint64(t+z)|(m.MemSize.Load()-uint64(t+z+8)) >= 1<<48 {
		panic(oob{})
	}
	X = *(*int64)(unsafe.Add(a, uint64(t+z)))
	if guarded && uint64(X) >= m.MaxMem || !guarded && uint64(X)|(m.MemSize.Load()-uint64(X+8)) >= 1<<48 {
		panic(oob{})
	}
	Y = *(*int64)(unsafe.Add(a, uint64(X)))
	if guarded && uint64(Y+z) >= m.MaxMem || !guarded && uint64(Y+z)|(m.MemSize.Load()-uint64(Y+z+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(Y+z))) = l
	H = X
	b0 = Y
cY:
	*(*int64)(unsafe.Add(a, uint64(l))) = b0
	*(*int64)(unsafe.Add(a, uint64(l+8))) = H
	if guarded && uint64(H) >= m.MaxMem || !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(H))) = l
cW:
	cX = *(*int64)(unsafe.Add(a, uint64(l0+72)))
	Z = cX + base.I64_extend_i32_u(cA)<<3
	if guarded && uint64(Z) >= m.MaxMem || !guarded && uint64(Z)|(m.MemSize.Load()-uint64(Z+8)) >= 1<<48 {
		panic(oob{})
	}
	cY = *(*int64)(unsafe.Add(a, uint64(Z)))
	*(*int64)(unsafe.Add(a, uint64(l+16))) = cY
	*(*int64)(unsafe.Add(a, uint64(Z))) = l
	cZ = *(*int64)(unsafe.Add(a, uint64(b+32)))
	if cZ != l0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint64(b+48))) = 1
	*(*int64)(unsafe.Add(a, uint64(b+40))) = S
R:
	aa = *(*int64)(unsafe.Add(a, uint64(l0+24)))
	c0 = 0
	b1 = m.G1
	if guarded && uint64(aa) >= m.MaxMem || !guarded && uint64(aa)|(m.MemSize.Load()-uint64(aa+8)) >= 1<<48 {
		panic(oob{})
	}
	c1 = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(aa))), base.Ui64(b1), base.Ui64(c0)))
	if c1 != b1 {
		goto cZ
	}
c0:
	aB = 0
P:
	aC = aB
	goto O
ck:
	bW = 0
	goto cs
cl:
	aO = l0 + 48
	bS = *(*int64)(unsafe.Add(a, uint64(aO)))
	if bS == aO {
		y = aN
		goto k
	}
	s = bS
	E = L + -134217728
c1:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if guarded && uint64(s+24) >= m.MaxMem || !guarded && uint64(s+24)|(m.MemSize.Load()-uint64(s+24+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, uint64(s+24)))
	if guarded && uint64(x+72) >= m.MaxMem || !guarded && uint64(x+72)|(m.MemSize.Load()-uint64(x+72+4)) >= 1<<48 {
		panic(oob{})
	}
	by = *(*int32)(unsafe.Add(a, uint64(x+72)))
	if by&268369920 != 9961472 {
		ah = E
		goto v
	}
	if by&61440 == 0 {
		ah = E
		goto v
	}
	if guarded && uint64(x+52) >= m.MaxMem || !guarded && uint64(x+52)|(m.MemSize.Load()-uint64(x+52+1)) >= 1<<48 {
		panic(oob{})
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint64(x+52))))
	if cC&32 == 0 {
		ah = E
		goto v
	}
	if E == 0 {
		goto c2
	}
	ah = E - 1
v:
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+8)) >= 1<<48 {
		panic(oob{})
	}
	bT = *(*int64)(unsafe.Add(a, uint64(s)))
	if bT != aO {
		s = bT
		E = ah
		goto c1
	}
	y = aN
	goto k
c2:
	y = s
	goto k
cm:
	if guarded && uint64(F+24) >= m.MaxMem || !guarded && uint64(F+24)|(m.MemSize.Load()-uint64(F+24+8)) >= 1<<48 {
		panic(oob{})
	}
	ap = *(*int64)(unsafe.Add(a, uint64(F+24)))
	if guarded && uint64(ap+72) >= m.MaxMem || !guarded && uint64(ap+72)|(m.MemSize.Load()-uint64(ap+72+4)) >= 1<<48 {
		panic(oob{})
	}
	cE = *(*int32)(unsafe.Add(a, uint64(ap+72)))
	if cE == L {
		y = F
		goto k
	}
	goto cn
co:
	y = 0
	goto k
cp:
	y = 0
	goto k
cr:
	if guarded && uint64(l0 - -64) >= m.MaxMem || !guarded && uint64(l0 - -64)|(m.MemSize.Load()-uint64(l0 - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0 - -64))) = p
	y = p
	goto k
cS:
	bX = l0 + 100
	cH = *(*int32)(unsafe.Add(a, uint64(bX)))
	if cH != 0 {
		aB = -12
		goto P
	}
	bA = -12
	*(*int32)(unsafe.Add(a, uint64(bX))) = bA
	aC = bA
	goto O
cT:
	m.StepsLeft = d - 1
	Fn1489(m, T)
	a = m.M
	d = m.StepsLeft
	goto cU
Q:
	*(*int64)(unsafe.Add(a, uint64(bZ))) = l
	H = V
	b0 = U
	goto cY
cX:
	m.StepsLeft = d - 1
	Fn3483(m, l)
	a = m.M
	d = m.StepsLeft
	goto R
cZ:
	m.StepsLeft = d - 1
	Fn1492(m, aa)
	a = m.M
	d = m.StepsLeft
	goto c0
ct:
	c2 = *(*int64)(unsafe.Add(a, uint64(b+184)))
	m.StepsLeft = d - 1
	Fn3483(m, c2)
	a = m.M
	d = m.StepsLeft
	m.StepsLeft = d - 1
	Fn3483(m, b)
	a = m.M
	d = m.StepsLeft
	A = 0
	goto j
cu:
	m.StepsLeft = d - 1
	Fn1489(m, ac)
	a = m.M
	d = m.StepsLeft
	goto cv
cw:
	m.StepsLeft = d - 1
	Fn1492(m, ae)
	a = m.M
	d = m.StepsLeft
	goto cx
}
func Fn11464(m *base.Module, l0 int32) int64 {
	var a int64
	if l0 <= 10092544 {
		goto i
	}
	if l0 <= 10354688 {
		goto j
	}
	if l0 <= 10682368 {
		goto k
	}
	if l0 <= 10750507 {
		goto l
	}
	if l0 <= 10750707 {
		goto m
	}
	switch l0 - 10750708 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3, 4:
		goto a
	case 5:
		goto q
	default:
	}
	switch l0 - 10815744 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	if l0 != 10813441 {
		goto a
	}
	return 812611
t:
	return 810872
b:
	return a
a:
	a = 0
	goto b
u:
	if l0 == 10223617 {
		goto t
	}
	goto a
s:
	return 812657
r:
	return 812632
q:
	return 812596
p:
	return 812575
o:
	return 812554
n:
	return 812530
v:
	return 812506
w:
	return 812481
x:
	return 812456
y:
	return 812440
z:
	return 812423
A:
	return 812400
B:
	return 812380
C:
	return 812358
D:
	return 812331
E:
	return 812303
F:
	return 812275
G:
	return 812249
H:
	return 812220
I:
	return 812198
J:
	return 812175
K:
	return 812154
L:
	if l0 != 10750308 {
		goto a
	}
	return 812128
M:
	return 812105
N:
	return 812083
O:
	return 812054
P:
	return 812034
Q:
	return 812007
R:
	return 811979
S:
	return 811963
T:
	return 811946
U:
	return 811906
V:
	return 811888
W:
	return 811868
X:
	return 811846
Y:
	return 811827
Z:
	return 811818
aa:
	return 811808
ab:
	return 811792
ac:
	return 811784
ad:
	return 811770
ae:
	return 811759
af:
	return 811742
ag:
	return 811733
ah:
	return 811718
ai:
	return 811710
aj:
	if l0 != 10616833 {
		goto a
	}
	return 811692
ak:
	return 811678
al:
	return 811666
am:
	if l0 != 10551297 {
		goto a
	}
	return 811639
an:
	return 811620
ao:
	return 811594
ap:
	return 811580
aq:
	return 811561
ar:
	return 811535
as:
	return 811521
at:
	return 811508
au:
	return 811492
av:
	return 811476
aw:
	if l0 != 10485761 {
		goto a
	}
	return 811453
ax:
	return 811440
ay:
	return 811421
az:
	return 811408
aA:
	return 811397
aB:
	return 811382
aC:
	return 811343
aD:
	return 811318
aE:
	return 811301
aF:
	return 811277
aG:
	return 811261
aH:
	return 811247
aI:
	return 811227
aJ:
	return 811209
aK:
	return 811187
aL:
	return 811172
aM:
	return 811152
aN:
	return 811135
aO:
	return 811116
aP:
	if l0 != 10289153 {
		goto a
	}
	return 811090
aQ:
	return 811069
aR:
	return 811053
aS:
	return 811037
aT:
	return 811030
aU:
	return 811023
aV:
	return 811002
aW:
	return 810980
aX:
	return 810958
aY:
	return 810943
aZ:
	return 810929
a0:
	return 810917
a1:
	return 810910
a2:
	return 810896
a3:
	return 810887
a4:
	return 810849
a5:
	return 810832
a6:
	return 810819
a7:
	return 810798
a8:
	return 810777
a9:
	return 810750
ba:
	return 810719
bb:
	return 810689
bc:
	return 810661
bd:
	return 810638
be:
	return 810612
bf:
	return 810588
bg:
	return 810561
bh:
	return 810531
bi:
	return 810505
bj:
	return 810478
c:
	return 810468
d:
	return 810448
e:
	return 810423
bk:
	return 810407
bl:
	return 810392
bm:
	return 810372
bn:
	return 810361
f:
	return 810346
g:
	return 810334
h:
	return 810317
bo:
	return 810302
bp:
	return 810281
bq:
	return 810237
br:
	return 810214
bs:
	return 810195
bt:
	return 810180
bu:
	return 810168
bv:
	return 810157
bw:
	return 810139
bx:
	return 810120
by:
	return 810103
bz:
	return 810085
bA:
	return 810077
bB:
	return 810066
bC:
	return 810042
bD:
	return 810020
bE:
	return 810004
bF:
	return 809984
bG:
	return 809965
bH:
	return 809936
bI:
	return 809916
bJ:
	return 809901
bK:
	return 809886
bL:
	return 809878
bM:
	return 809861
bN:
	return 809846
bO:
	return 809831
bP:
	return 809803
bQ:
	return 809787
bR:
	return 809771
bS:
	return 809756
bT:
	return 809742
bU:
	return 809730
bV:
	return 809719
bW:
	return 809704
bX:
	return 809690
bY:
	return 809662
bZ:
	return 809638
b0:
	return 809624
b1:
	return 809608
b2:
	return 809598
b3:
	return 809586
b4:
	return 809559
b5:
	return 809528
b6:
	return 809502
b7:
	return 809475
b8:
	return 809446
b9:
	return 809416
ca:
	return 809389
cb:
	return 809359
cc:
	return 809339
cd:
	return 809319
ce:
	return 809291
cf:
	return 809274
cg:
	return 809258
ch:
	return 809226
ci:
	return 809194
cj:
	return 809162
ck:
	return 809130
cl:
	return 809098
cm:
	return 809066
cn:
	return 809034
co:
	return 809005
cp:
	return 808976
cq:
	return 808947
cr:
	return 808918
cs:
	return 808889
ct:
	return 808860
cu:
	return 808831
cv:
	return 808800
cw:
	return 808770
cx:
	return 808755
cy:
	return 808738
cz:
	return 808723
cA:
	return 808700
cB:
	return 808669
cC:
	return 808651
cD:
	return 808620
cE:
	return 808593
cF:
	return 808583
cG:
	return 808572
cH:
	return 808559
cI:
	return 808529
cJ:
	return 808499
cK:
	return 808469
cL:
	return 808439
cM:
	return 808409
cN:
	return 808379
cO:
	return 808357
cP:
	return 808335
cQ:
	return 808313
cR:
	return 808291
cS:
	return 808269
cT:
	return 808259
cU:
	return 808247
cV:
	return 808235
cW:
	return 808214
cX:
	return 808193
cY:
	return 808172
cZ:
	return 808151
c0:
	return 808124
c1:
	return 808092
c2:
	return 808062
c3:
	return 808034
c4:
	return 808006
c5:
	return 807974
c6:
	return 807949
c7:
	return 807927
c8:
	return 807905
c9:
	return 807888
da:
	return 807873
db:
	return 807857
dc:
	return 807847
dd:
	return 807824
de:
	return 807808
df:
	return 807785
dg:
	return 807760
dh:
	return 807733
di:
	return 807703
dj:
	return 807675
dk:
	return 807649
dl:
	return 807631
dm:
	return 807615
dn:
	return 807589
do:
	return 807564
dp:
	return 807539
dq:
	return 807511
dr:
	return 807497
ds:
	return 807485
dt:
	return 807462
du:
	return 807439
dv:
	return 807416
dw:
	return 807393
dx:
	return 807370
dy:
	return 807356
dz:
	return 807344
dA:
	return 807312
dB:
	return 807280
dC:
	return 807248
dD:
	return 807216
dE:
	return 807184
dF:
	return 807152
dG:
	return 807120
dH:
	return 807090
dI:
	return 807060
dJ:
	return 807030
dK:
	return 807000
dL:
	return 806970
dM:
	return 806940
dN:
	return 806912
dO:
	return 806884
dP:
	return 806852
dQ:
	return 806827
dR:
	return 806797
dS:
	return 806765
dT:
	return 806744
dU:
	return 806714
dV:
	return 806682
dW:
	return 806651
dX:
	return 806622
dY:
	return 806590
dZ:
	return 806568
d0:
	return 806542
d1:
	return 806517
d2:
	return 806486
d3:
	return 806456
d4:
	return 806435
d5:
	return 806411
d6:
	return 806388
d7:
	return 806367
d8:
	return 806354
d9:
	return 806332
ea:
	return 806303
eb:
	return 806273
ec:
	return 806262
ed:
	return 806242
ee:
	return 806224
ef:
	return 806203
eg:
	return 806177
eh:
	return 806155
ei:
	return 806133
ej:
	return 806111
ek:
	return 806089
el:
	return 806067
em:
	return 806045
en:
	return 806023
eo:
	return 806001
ep:
	return 805979
eq:
	return 805957
er:
	return 805936
es:
	return 805904
et:
	return 805883
eu:
	return 805869
ev:
	return 805853
ew:
	return 805824
ex:
	return 805803
ey:
	return 805776
ez:
	return 805744
eA:
	return 805723
eB:
	return 805697
eC:
	return 805669
eD:
	return 805644
eE:
	return 805620
eF:
	return 805605
eG:
	return 805594
eH:
	return 805568
eI:
	return 805549
eJ:
	return 805535
eK:
	return 799122
eL:
	return 805516
eM:
	return 805501
eN:
	return 805483
eO:
	return 805468
eP:
	return 805453
eQ:
	return 805440
eR:
	return 805425
eS:
	return 805397
eT:
	return 805382
eU:
	return 805363
eV:
	return 805345
eW:
	return 805334
eX:
	return 805324
eY:
	return 805309
eZ:
	return 805281
e0:
	return 805263
e1:
	return 805239
e2:
	return 805216
e3:
	return 805194
e4:
	return 805179
e5:
	return 805154
e6:
	return 805136
e7:
	return 805116
e8:
	return 805096
e9:
	return 805074
fa:
	return 805050
fb:
	return 805026
fc:
	return 805004
fd:
	return 804992
fe:
	return 804958
ff:
	return 804938
fg:
	return 804922
fh:
	return 804893
fi:
	return 804863
fj:
	return 804849
fk:
	return 804835
fl:
	return 804823
fm:
	return 804806
fn:
	return 804799
fo:
	return 804782
fp:
	return 804760
fq:
	return 804746
fr:
	return 804733
fs:
	return 804722
ft:
	return 804699
fu:
	return 804689
fv:
	return 804663
fw:
	return 804648
fx:
	return 804627
fy:
	return 804613
fz:
	return 804597
fA:
	return 804592
fB:
	return 804576
fC:
	return 804567
fD:
	return 804561
fE:
	return 804548
fF:
	return 804536
fG:
	return 804519
fH:
	return 804494
fI:
	return 804482
fJ:
	return 804473
fK:
	return 804468
fL:
	return 804461
fM:
	return 804456
fN:
	return 804448
fO:
	return 804441
fP:
	return 804437
fQ:
	return 804426
fR:
	return 804417
fS:
	return 804406
i:
	if l0 <= 10029311 {
		goto fT
	}
	switch l0 - 10029312 {
	case 0:
		goto fd
	case 1:
		goto fc
	case 2:
		goto fb
	case 3:
		goto fa
	case 4:
		goto e9
	case 5:
		goto e8
	case 6:
		goto e7
	case 7:
		goto e6
	default:
		goto a
	case 100:
		goto e5
	case 101:
		goto e4
	case 102:
		goto e3
	case 103:
		goto e2
	case 104:
		goto e1
	case 105:
		goto e0
	case 106:
		goto eZ
	case 107:
		goto eY
	case 108:
		goto eX
	case 109:
		goto eW
	case 110:
		goto eV
	case 111:
		goto eU
	case 112:
		goto eT
	case 113:
		goto eS
	case 200:
		goto eR
	case 201:
		goto eQ
	case 202:
		goto eP
	case 203:
		goto eO
	case 204:
		goto eN
	case 205:
		goto eM
	case 206:
		goto eL
	case 207:
		goto eJ
	case 208:
		goto eI
	case 209:
		goto eH
	case 210:
		goto eG
	case 211:
		goto eF
	case 212:
		goto eE
	case 213:
		goto eD
	case 214:
		goto eC
	case 215:
		goto ez
	case 216:
		goto ex
	case 217:
		goto ew
	case 218:
		goto ey
	case 219:
		goto dp
	case 220:
		goto do
	case 221:
		goto dn
	case 222:
		goto dm
	case 223:
		goto dl
	case 224:
		goto dk
	case 225:
		goto di
	case 226:
		goto df
	case 227:
		goto dh
	case 228:
		goto dg
	case 229:
		goto de
	case 230:
		goto dd
	case 231:
		goto es
	case 232:
		goto dc
	case 233:
		goto db
	case 234:
		goto da
	case 235:
		goto dj
	case 236:
		goto eA
	case 237:
		goto eB
	case 238:
		goto er
	case 270:
		goto dz
	case 271:
		goto dy
	case 290:
		goto c8
	case 291:
		goto c7
	case 300:
		goto eq
	case 301:
		goto ep
	case 302:
		goto eo
	case 303:
		goto en
	case 304:
		goto em
	case 350:
		goto el
	case 351:
		goto ek
	case 352:
		goto ej
	case 353:
		goto eh
	case 354:
		goto ei
	case 355:
		goto eg
	case 356:
		goto ef
	case 357:
		goto ee
	case 358:
		goto ed
	case 359:
		goto ec
	case 360:
		goto eb
	case 361:
		goto ea
	case 362:
		goto d9
	case 363:
		goto d8
	case 364:
		goto d7
	case 365:
		goto d6
	case 366:
		goto d5
	case 367:
		goto d4
	case 368:
		goto d3
	case 369:
		goto d2
	case 370:
		goto d1
	case 371:
		goto d0
	case 372:
		goto dZ
	case 373:
		goto dY
	case 374:
		goto dX
	case 375:
		goto dW
	case 376:
		goto dV
	case 377:
		goto dU
	case 378:
		goto dT
	case 379:
		goto dS
	case 380:
		goto dR
	case 381:
		goto dQ
	case 382:
		goto dP
	case 383:
		goto dO
	case 384:
		goto dN
	case 385:
		goto dM
	case 386:
		goto dL
	case 387:
		goto dK
	case 388:
		goto dJ
	case 389:
		goto dI
	case 390:
		goto dH
	case 391:
		goto dG
	case 392:
		goto dF
	case 393:
		goto dE
	case 394:
		goto dD
	case 395:
		goto dC
	case 396:
		goto dB
	case 397:
		goto dA
	case 400:
		goto dx
	case 401:
		goto dw
	case 402:
		goto dv
	case 403:
		goto du
	case 404:
		goto dt
	case 405:
		goto ds
	case 406:
		goto dr
	case 407:
		goto dq
	case 500:
		goto c6
	case 501:
		goto c5
	case 502:
		goto c4
	case 503:
		goto c3
	case 504:
		goto c2
	case 505:
		goto c1
	case 506:
		goto c0
	case 507:
		goto cZ
	case 508:
		goto cY
	case 509:
		goto cX
	case 510:
		goto cW
	case 511:
		goto cV
	case 512:
		goto cU
	case 513:
		goto cT
	case 600:
		goto cP
	case 601:
		goto cO
	case 602:
		goto cS
	case 603:
		goto cR
	case 604:
		goto cQ
	case 605:
		goto cx
	case 606:
		goto cw
	case 607:
		goto cv
	case 608:
		goto cu
	case 609:
		goto ct
	case 610:
		goto cs
	case 611:
		goto cr
	case 612:
		goto cq
	case 613:
		goto cp
	case 614:
		goto co
	case 615:
		goto cH
	case 616:
		goto cG
	case 617:
		goto cE
	case 618:
		goto cF
	case 619:
		goto cD
	case 620:
		goto cy
	case 621:
		goto b8
	case 622:
		goto b7
	case 623:
		goto cC
	case 624:
		goto b9
	case 625:
		goto cA
	case 626:
		goto cB
	case 627:
		goto cz
	case 628:
		goto cg
	case 629:
		goto cf
	case 630:
		goto ce
	case 631:
		goto cb
	case 632:
		goto cd
	case 633:
		goto cc
	case 634:
		goto ca
	case 635:
		goto b6
	case 636:
		goto cn
	case 637:
		goto cm
	case 638:
		goto cl
	case 639:
		goto ck
	case 640:
		goto cj
	case 641:
		goto ci
	case 642:
		goto ch
	case 643:
		goto b5
	case 644:
		goto b4
	case 645:
		goto eK
	case 646:
		goto ev
	case 647:
		goto cN
	case 648:
		goto cM
	case 649:
		goto cL
	case 650:
		goto cK
	case 651:
		goto cJ
	case 652:
		goto cI
	case 653:
		goto eu
	case 654:
		goto et
	case 655:
		goto b3
	case 656:
		goto b2
	case 657:
		goto c9
	}
fT:
	switch l0 - 9963776 {
	case 0:
		goto fS
	case 1:
		goto fR
	case 2:
		goto fQ
	case 3:
		goto fP
	case 4, 22, 23:
		goto a
	case 5:
		goto fO
	case 6:
		goto fN
	case 7:
		goto fM
	case 8:
		goto fL
	case 9:
		goto fK
	case 10:
		goto fJ
	case 11:
		goto fI
	case 12:
		goto fH
	case 13:
		goto fG
	case 14:
		goto fF
	case 15:
		goto fE
	case 16:
		goto fD
	case 17:
		goto fC
	case 18:
		goto fB
	case 19:
		goto fA
	case 20:
		goto fz
	case 21:
		goto fy
	case 24:
		goto fx
	case 25:
		goto fw
	case 26:
		goto fv
	case 27:
		goto fu
	case 28:
		goto ft
	case 29:
		goto fs
	case 30:
		goto fr
	case 31:
		goto fq
	case 32:
		goto fp
	case 33:
		goto fo
	case 34:
		goto fn
	case 35:
		goto fm
	case 36:
		goto fl
	case 37:
		goto fk
	case 38:
		goto fj
	case 39:
		goto fi
	case 40:
		goto fh
	case 41:
		goto fg
	case 42:
		goto ff
	case 43:
		goto fe
	default:
	}
	if l0 == 9961473 {
		a = 804392
		goto b
	}
	if l0 != 10027009 {
		goto a
	}
	return 804977
j:
	if l0 <= 10160384 {
		goto fU
	}
	if l0 <= 10225920 {
		goto fV
	}
	switch l0 - 10225921 {
	case 0:
		goto a3
	case 1:
		goto a2
	case 2:
		goto a1
	case 3:
		goto a0
	case 4:
		goto aZ
	case 5:
		goto aY
	case 6:
		goto aX
	case 7:
		goto aW
	case 8:
		goto aV
	case 9:
		goto aU
	case 10:
		goto aT
	case 11:
		goto aS
	case 12:
		goto aR
	case 13:
		goto aQ
	default:
	}
	switch l0 - 10291457 {
	case 0:
		goto aO
	case 1:
		goto aN
	case 2:
		goto aM
	case 3:
		goto aL
	default:
		goto aP
	}
fU:
	switch l0 - 10094849 {
	case 0:
		goto b0
	case 1:
		goto bZ
	case 2:
		goto bY
	case 3:
		goto bX
	case 4:
		goto bW
	case 5:
		goto bV
	case 6:
		goto bU
	case 7:
		goto bT
	case 8:
		goto bS
	case 9:
		goto bR
	case 10:
		goto bQ
	case 11:
		goto bP
	case 12:
		goto bO
	case 13:
		goto bN
	case 14:
		goto bM
	case 15:
		goto bL
	case 16:
		goto bK
	case 17:
		goto bJ
	case 18:
		goto bI
	case 19:
		goto bH
	case 20:
		goto bG
	case 21:
		goto bF
	case 22:
		goto bE
	case 23:
		goto bD
	case 24:
		goto bC
	case 25:
		goto bB
	case 26:
		goto bA
	case 27:
		goto bz
	case 28:
		goto by
	case 29:
		goto bx
	case 30:
		goto bw
	case 31:
		goto bv
	case 32:
		goto bu
	case 33:
		goto bs
	case 34:
		goto br
	case 35:
		goto bq
	default:
	}
	if l0 == 10092545 {
		goto b1
	}
	if l0 != 10158081 {
		goto a
	}
	return 810253
fV:
	switch l0 - 10160385 {
	case 0:
		goto bp
	case 1:
		goto bo
	case 2:
		goto h
	case 3, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110:
		goto a
	case 4:
		goto g
	case 5:
		goto f
	case 6:
		goto bn
	case 7:
		goto bm
	case 8:
		goto bl
	case 9:
		goto bk
	case 10:
		goto e
	case 11:
		goto d
	case 12:
		goto c
	case 13:
		goto bj
	case 14:
		goto bi
	case 63:
		goto bh
	case 64:
		goto bg
	case 65:
		goto bf
	case 79:
		goto be
	case 80:
		goto bd
	case 81:
		goto bc
	case 82:
		goto bb
	case 83:
		goto ba
	case 95:
		goto a9
	case 96:
		goto a8
	case 97:
		goto a7
	case 111:
		goto a6
	case 112:
		goto a5
	case 113:
		goto a4
	default:
		goto u
	}
k:
	if l0 <= 10488163 {
		goto fW
	}
	if l0 <= 10616832 {
		goto fX
	}
	switch l0 - 10619147 {
	case 0:
		goto ab
	case 1:
		goto aa
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 22, 23, 24, 25, 26, 27, 28, 29, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 47, 48, 49, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79:
		goto a
	case 21:
		goto ai
	case 30:
		goto ah
	case 31:
		goto ag
	case 40:
		goto af
	case 41:
		goto ae
	case 50:
		goto ad
	case 51:
		goto ac
	case 80:
		goto Z
	default:
		goto aj
	}
fW:
	if l0 <= 10422528 {
		goto fY
	}
	switch l0 - 10488065 {
	case 0:
		goto av
	case 1:
		goto au
	case 2:
		goto at
	case 3:
		goto as
	case 4:
		goto ar
	case 5:
		goto aq
	default:
	}
	switch l0 - 10422529 {
	case 0:
		goto aB
	case 1:
		goto aA
	case 2:
		goto az
	case 3:
		goto ay
	case 4:
		goto ax
	default:
		goto aw
	}
fY:
	switch l0 - 10356993 {
	case 0:
		goto aJ
	case 1:
		goto aI
	case 2:
		goto aH
	case 3:
		goto aG
	case 4:
		goto aF
	case 5:
		goto aE
	case 6:
		goto aD
	case 7:
		goto bt
	case 8:
		goto aC
	default:
	}
	if l0 == 10354689 {
		goto aK
	}
	if l0 != 10420225 {
		goto a
	}
	return 811356
fX:
	switch l0 - 10553601 {
	case 0:
		goto al
	case 1:
		goto ak
	case 2:
		goto h
	case 3:
		goto g
	case 4:
		goto f
	case 5:
		goto e
	case 6:
		goto d
	case 7:
		goto c
	default:
	}
	switch l0 - 10488164 {
	case 0:
		goto ap
	case 1:
		goto ao
	case 2:
		goto an
	default:
		goto am
	}
l:
	if l0 <= 10750207 {
		goto fZ
	}
	switch l0 - 10750208 {
	case 0:
		goto T
	case 1:
		goto S
	case 2:
		goto R
	case 3:
		goto Q
	case 4:
		goto P
	case 5:
		goto O
	case 6:
		goto N
	case 7:
		goto M
	default:
	}
	switch l0 - 10750408 {
	case 0:
		goto K
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19:
		goto a
	case 20:
		goto J
	case 21:
		goto I
	case 22:
		goto H
	default:
		goto L
	}
fZ:
	switch l0 - 10684673 {
	case 0:
		goto X
	case 1:
		goto W
	case 2:
		goto V
	case 3:
		goto U
	default:
	}
	if l0 == 10682369 {
		goto Y
	}
	if l0 != 10747905 {
		goto a
	}
	return 811921
m:
	switch l0 - 10750508 {
	case 0:
		goto F
	case 1:
		goto G
	default:
		goto a
	case 100:
		goto E
	case 101:
		goto D
	case 102:
		goto C
	case 103:
		goto B
	case 104:
		goto A
	case 105:
		goto z
	case 106:
		goto y
	case 107:
		goto x
	case 108:
		goto w
	case 109:
		goto v
	}
}
func Fn12521(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int32 {
	var f7 uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f8, e, q, bR, S, cz, cA, ap, aq, bS, ar, cB, f9, cC, as, ga int64
	var a7, cD, gb, gc, i, a8, cE, gd, ge, gf, gg, gh, gi, a9, gj, cF int64
	var gk, gl, cG, gm, gn, gp, gq, ba, cH, gr, gs, cI, gt, gu, cJ, gv int64
	var at, au, T, z, bT, av, cK, cL, cM, bU, U, cN, bV, cO, cP, gw int64
	var s, gx, cQ, cR, cS, gy, cT, gz, aw, ax, ay, gA, az, cU, aA, cV int64
	var aB, cW, aC, cX, aD, cY, aE, aF, cZ, gB, gC, bb, k, gD, c0, c1 int64
	var gE, c2, aG, c3, V, aH, c4, t, g, W, c5, u, c6, h, c7, bc int64
	var P, aI, aJ, c8, bd, c9, D, be, da, G, db, H, dc, I, dd, J int64
	var de, K, gF, gG, bf, gH, L, gI, gJ, bg, gK, A, E, gL, aK, aL int64
	var gM, v, aM, gN, X, F, df, Y, w, aN, o, dg, bh, bi, gO, aO int64
	var gP, bj, gQ, gR, dh, bk, bl, gS, gT, aP, gU, bm, Z, Q, gV, x int64
	var bn, aQ, aR, gW, bW, di, aa, ab, ac, ad, dj, dk, ae, dl, gX, gY int64
	var aS, bX, dm, aT, af, gZ, l, g0, dn, g1, do, g2, g3, g4, g5, g6 int64
	var g7, bo, g8, aU, g9, bY, ag, dp, j, aV, ha, hb, hc, hd, he, hf int64
	var ah, dq, bp, aW, dr, bq, ds, dt, du, br, n, hg, dv, dw, hh, dx int64
	var hi, dy, ai, dz, dA, dB, bZ, aj, hj, hk, dC, aX, dD, bs, bt, hl int64
	var hm, aY, bu, hn, bv, ho, dE, hp int64
	var dF, hq, dG, hr, hs, ht, hu, dH, dI, aZ, hv, hw, hx, hy, dJ, bw int32
	var dK, hz, hA, hB, dL, bx, hC, dM, dN, hD, a0, hE, hF, dO, by, hG int32
	var hH, hI, bz, a1, bA, hJ, b0, b1, hK, hL, hM, dP, hN, hO, b2, b3 int32
	var hP, hQ, dQ, dR, hR, dS, b4, hS, hT, hU, dT, bB, hV, dU, bC, dV int32
	var bD, bE, hW, a2, dW, hX, a3, bF, hY, a4, dX, hZ, a5, dY, h0, bG int32
	var N, h1, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, ak, d9, h2, bH int32
	var ea, h3, eb, h4, h5, h6, h7, ec, h8, h9, ia, ib, ed, ic, id, ee int32
	var ie, ef, eg, bI, ig, eh, ei, f, b5, b6, ej, ih, ek, el, em, en int32
	var eo, b7, ep, eq, ii, ij, b8, er, R, ik, es, b9, bJ, il, et, eu int32
	var ca, im, ev, ew, in, io, ip, cb, ex, ey, ez, iq, eA, cc, cd, eB int32
	var eC, eD, ce, eE, eF, cf, eG, eH, ir, eI, cg, eJ, eK, is, ch, eL int32
	var eM, it, eN, ci, eO, eP, iu, eQ, cj, eR, eS, eT, iv, iw, eU, eV int32
	var ix, iy, bK, bL, iz, eW, eX, r, iA, eY, eZ, e0, ck, iB, e1, e2 int32
	var e3, e4, iC, e5, iD, e6, e7, cl, cm, al, iE, e8, e9, fa, fb, iF int32
	var fc, iG, fd, fe, ff, y, iH, fg, fh, fi, bM, iI, fj, fk, am, cn int32
	var fl, iJ, iK, fm, iL, fn, fo, iM, iN, fp, iO, bN, iP, fq, fr, an int32
	var iQ, fs, iR, ft, fu, fv, fw, iS, bO, iT, iU, iV, iW, co, cp, cq int32
	var fx, cr, fy, cs, ct, fz, iX, fA, fB, B, C, cu, iY, bP, a6, fC int32
	var fD, fE, fF, fG, fH, iZ, O, cv, i0, i1, i2, fI, cw, fJ, fK, fL int32
	var fM, fN, fO, fP, i3, i4, fQ, fR, cx, cy, fS, fT, ao, fU, fV, fW int32
	var fX, fY, fZ, p, f0, d, c, i5, f1, i6, i7, i8, i9, f2, ja, jb int32
	var jc, jd, f3, je, jf, f4, jg, f5, jh, f6, ji, jj, bQ int32
	_, _, _, _, _, _, _, _ = gp, hO, id, iT, iU, iV, iW, jf
	f8 = m.G0
	e = f8 - 240
	m.G0 = e
	if guarded && uint64(l0+8) >= m.MaxMem || !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(a, uint64(l0+8)))
	m.StepsLeft = b - 1
	dF = Fn12503(m, l0, l4, l3)
	a = m.M
	b = m.StepsLeft
	if dF < 0 {
		bQ = dF
		goto l
	}
	bR = 0
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+160)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+152)) = bR
	*(*int64)(unsafe.Add(a, uint64(e)+144)) = bR
	if guarded && uint64(l4+24) >= m.MaxMem || !guarded && uint64(l4+24)|(m.MemSize.Load()-uint64(l4+24+8)) >= 1<<48 {
		panic(oob{})
	}
	S = *(*int64)(unsafe.Add(a, uint64(l4+24)))
	if S != bR {
		goto V
	}
	hs = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+144)) = uint8(hs)
W:
	if !guarded && uint64(l0+248)|(m.MemSize.Load()-uint64(l0+248+8)) >= 1<<48 {
		panic(oob{})
	}
	f9 = *(*int64)(unsafe.Add(a, uint64(l0+248)))
	if f9 != l1 {
		goto X
	}
	aZ = l5
Y:
	if !guarded && uint64(l0+2073)|(m.MemSize.Load()-uint64(l0+2073+1)) >= 1<<48 {
		panic(oob{})
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint64(l0+2073))))
	if hv == 0 {
		goto Z
	}
aa:
	a7 = l0 + 2080
	cD = 0
	gb = m.G1
	if !guarded && uint64(a7)|(m.MemSize.Load()-uint64(a7+8)) >= 1<<48 {
		panic(oob{})
	}
	gc = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(a7))), base.Ui64(cD), base.Ui64(gb)))
	if gc != cD {
		goto ab
	}
o:
	if !guarded && uint64(l4+112)|(m.MemSize.Load()-uint64(l4+112+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(a, uint64(l4+112)))
	if i != 0 {
		goto ac
	}
	bw = aZ
ad:
	if guarded && uint64(l4+8) >= m.MaxMem || !guarded && uint64(l4+8)|(m.MemSize.Load()-uint64(l4+8+8)) >= 1<<48 {
		panic(oob{})
	}
	gh = *(*int64)(unsafe.Add(a, uint64(l4+8)))
	if gh != 0 {
		goto ae
	}
	bx = bw
af:
	at = *(*int64)(unsafe.Add(a, uint64(l4+32)))
	if at != 0 {
		goto ag
	}
	dN = bx
ah:
	if !guarded && uint64(l4+216)|(m.MemSize.Load()-uint64(l4+216+8)) >= 1<<48 {
		panic(oob{})
	}
	au = *(*int64)(unsafe.Add(a, uint64(l4+216)))
	if au != 0 {
		goto ai
	}
	a0 = dN
aj:
	if guarded && uint64(l2+4) >= m.MaxMem || !guarded && uint64(l2+4)|(m.MemSize.Load()-uint64(l2+4+4)) >= 1<<48 {
		panic(oob{})
	}
	hE = *(*int32)(unsafe.Add(a, uint64(l2+4)))
	if hE <= 0 {
		by = a0
		goto p
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint64(e)+144)))
	if hF == 0 {
		by = a0
		goto p
	}
	m.StepsLeft = b - 1
	dO = Fn12240(m, l0, e+144)
	a = m.M
	b = m.StepsLeft
	if dO < 0 {
		d = a0
		c = dO
		goto a
	}
	by = a0 | 1
p:
	T = *(*int64)(unsafe.Add(a, uint64(l4+160)))
	if T == 0 {
		goto ak
	}
	if guarded && uint64(T) >= m.MaxMem || !guarded && uint64(T)|(m.MemSize.Load()-uint64(T+2)) >= 1<<48 {
		panic(oob{})
	}
	hG = int32(*(*uint16)(unsafe.Add(a, uint64(T))))
	z = base.I64_extend_i32_u(hG-4) & 65535
	if 255 < uint64(z) {
		goto al
	}
	hH = base.B2i32(z == 0)
	if z == 0 {
		goto am
	}
	m.StepsLeft = b - 1
	bT = Fn3506(m, z+17, 3264)
	a = m.M
	b = m.StepsLeft
	if bT == 0 {
		goto an
	}
	av = bT + 16
	if hH == 0 {
		goto ao
	}
ap:
	hI = 0
	if guarded && uint64(z+av) >= m.MaxMem || !guarded && uint64(z+av)|(m.MemSize.Load()-uint64(z+av+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(z+av))) = uint8(hI)
	cK = bT
aq:
	cL = 12091360
	m.StepsLeft = b - 1
	Fn1488(m, cL)
	a = m.M
	b = m.StepsLeft
	cM = l0 + 280
	bU = *(*int64)(unsafe.Add(a, uint64(cM)))
	*(*int64)(unsafe.Add(a, uint64(cM))) = cK
	m.StepsLeft = b - 1
	Fn1491(m, cL)
	a = m.M
	b = m.StepsLeft
	if bU != 0 {
		goto ar
	}
as:
	bz = base.I32_wrap_i64(z)
q:
	if bz < 0 {
		d = by
		c = bz
		goto a
	}
	a1 = 3
at:
	U = *(*int64)(unsafe.Add(a, uint64(l4+16)))
	if U != 0 {
		goto au
	}
av:
	if !guarded && uint64(l2+12)|(m.MemSize.Load()-uint64(l2+12+4)) >= 1<<48 {
		panic(oob{})
	}
	b2 = *(*int32)(unsafe.Add(a, uint64(l2+12)))
	b3 = *(*int32)(unsafe.Add(a, uint64(l2+8)))
	if b3 == 0 {
		goto aw
	}
	if b2 == 0 {
		dR = b3
		goto ax
	}
ay:
	hP = *(*int32)(unsafe.Add(a, uint64(l0+160)))
	hQ = int32(*(*uint16)(unsafe.Add(a, uint64(l0+448))))
	dQ = hP&-769 | hQ&768
	dR = (b3^dQ)&b2 ^ dQ
ax:
	cR = l0 + 448
	hR = int32(*(*uint16)(unsafe.Add(a, uint64(cR))))
	cS = l0 + 160
	dS = *(*int32)(unsafe.Add(a, uint64(cS)))
	m.StepsLeft = b - 1
	b4 = Fn12337(m, l0, dR, l3)
	a = m.M
	b = m.StepsLeft
	if 0 <= b4 {
		goto az
	}
aA:
	if 0 <= b4 {
		goto r
	}
	d = a1
	c = b4
a:
	if d&1 == 0 {
		goto s
	}
	if d == 3 {
		goto aB
	}
aC:
	if 0 <= c {
		goto s
	}
	m.StepsLeft = b - 1
	jg = Fn16370(m, 2284136, 860340)
	a = m.M
	b = m.StepsLeft
	if jg != 0 {
		*(*int64)(unsafe.Add(a, uint64(e))) = l0 + 256
		hi = m.G0
		dy = 16
		ai = hi - dy
		m.G0 = ai
		if guarded && uint64(ai) >= m.MaxMem || !guarded && uint64(ai)|(m.MemSize.Load()-uint64(ai+16)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(ai)+8)) = e
		m.StepsLeft = b - 1
		Fn1592(m, 855636, e)
		a = m.M
		b = m.StepsLeft
		m.G0 = ai + dy
	}
s:
	m.StepsLeft = b - 1
	Fn1535(m, 12093724)
	a = m.M
	b = m.StepsLeft
	dz = l0 + 936
	dA = *(*int64)(unsafe.Add(a, uint64(dz)))
	dB = dA & 1
	*(*int64)(unsafe.Add(a, uint64(dz))) = dB ^ dA
	bZ = l0 + 912
	aj = *(*int64)(unsafe.Add(a, uint64(bZ)))
	if aj == bZ {
		goto e
	}
	hj = *(*int64)(unsafe.Add(a, uint64(l0+928)))
	if hj != 0 {
		goto e
	}
	hk = *(*int64)(unsafe.Add(a, uint64(l0+936)))
	if hk != 0 {
		goto e
	}
	dC = l0 + 920
	aX = *(*int64)(unsafe.Add(a, uint64(dC)))
	if guarded && uint64(aj+8) >= m.MaxMem || !guarded && uint64(aj+8)|(m.MemSize.Load()-uint64(aj+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aj+8))) = aX
	if guarded && uint64(aX) >= m.MaxMem || !guarded && uint64(aX)|(m.MemSize.Load()-uint64(aX+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aX))) = aj
	dD = l0 + 912
	*(*int64)(unsafe.Add(a, uint64(dD))) = dD
	*(*int64)(unsafe.Add(a, uint64(dC))) = bZ
	if l0 == 0 {
		goto e
	}
	f5 = m.G2
	m.G2 = 0
	bs = m.G1
	if guarded && uint64(bs+12) >= m.MaxMem || !guarded && uint64(bs+12)|(m.MemSize.Load()-uint64(bs+12+4)) >= 1<<48 {
		panic(oob{})
	}
	bt = int64(*(*uint32)(unsafe.Add(a, uint64(bs+12))))
	if guarded && uint64(bt<<3+12018992) >= m.MaxMem || !guarded && uint64(bt<<3+12018992)|(m.MemSize.Load()-uint64(bt<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	hl = *(*int64)(unsafe.Add(a, uint64(bt<<3+12018992)))
	hm = *(*int64)(unsafe.Add(a, uint64(l0+1224)))
	aY = hl + hm
	if guarded && uint64(aY) >= m.MaxMem || !guarded && uint64(aY)|(m.MemSize.Load()-uint64(aY+4)) >= 1<<48 {
		panic(oob{})
	}
	jh = *(*int32)(unsafe.Add(a, uint64(aY)))
	f6 = 1
	*(*int32)(unsafe.Add(a, uint64(aY))) = jh - f6
	if f5 != f6 {
		goto t
	}
	bu = m.G3
	if guarded && uint64(bu) >= m.MaxMem || !guarded && uint64(bu)|(m.MemSize.Load()-uint64(bu+4)) >= 1<<48 {
		panic(oob{})
	}
	ji = *(*int32)(unsafe.Add(a, uint64(bu)))
	if ji == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1537(m, 12093724)
	a = m.M
	b = m.StepsLeft
aD:
	if dB != 0 {
		goto aE
	}
aF:
	jj = int32(*(*uint8)(unsafe.Add(a, uint64(l0+2073))))
	if jj == 0 {
		goto aG
	}
aH:
	bv = l0 + 2080
	ho = 0
	dE = m.G1
	if !guarded && uint64(bv)|(m.MemSize.Load()-uint64(bv+8)) >= 1<<48 {
		panic(oob{})
	}
	hp = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(bv))), base.Ui64(dE), base.Ui64(ho)))
	if hp != dE {
		goto aI
	}
aJ:
	bQ = c
l:
	m.G0 = e + 240
	m.StepsLeft = b
	return bQ
V:
	cz = e + 144
	cA = 16
	ap = S + 4
	if guarded && uint64(S) >= m.MaxMem || !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+2)) >= 1<<48 {
		panic(oob{})
	}
	hq = int32(*(*uint16)(unsafe.Add(a, uint64(S))))
	dG = hq - 4
	if dG&65535 != 0 {
		goto aK
	}
	bS = 0
aL:
	if uint64(bS) < uint64(cA) {
		goto aM
	}
	ar = 15
aN:
	if ar != 0 {
		goto aO
	}
aP:
	cB = cA - ar
	if cB != 0 {
		goto aQ
	}
aR:
	goto W
aK:
	aq = base.I64_extend_i32_u(dG) & 65535
	if guarded && uint64(aq+ap-1) >= m.MaxMem || !guarded && uint64(aq+ap-1)|(m.MemSize.Load()-uint64(aq+ap-1+1)) >= 1<<48 {
		panic(oob{})
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint64(aq+ap-1))))
	bS = aq - base.I64_extend_i32_u(base.B2i32(hr == 0))
	goto aL
aM:
	ar = bS
	goto aN
aO:
	base.MemoryCopy64(m, cz, ap, ar)
	goto aP
aQ:
	base.MemoryFill64(m, cz+ar, int32(0), cB)
	goto aR
X:
	ht = int32(*(*uint8)(unsafe.Add(a, uint64(e)+144)))
	if ht != 0 {
		goto aS
	}
	cC = 0
aT:
	if !guarded && uint64(l4+392)|(m.MemSize.Load()-uint64(l4+392+8)) >= 1<<48 {
		panic(oob{})
	}
	as = *(*int64)(unsafe.Add(a, uint64(l4+392)))
	if as == 0 {
		goto aU
	}
	if guarded && uint64(as+4) >= m.MaxMem || !guarded && uint64(as+4)|(m.MemSize.Load()-uint64(as+4+4)) >= 1<<48 {
		panic(oob{})
	}
	hu = *(*int32)(unsafe.Add(a, uint64(as+4)))
	dH = hu
aV:
	m.StepsLeft = b - 1
	dI = Fn12370(m, l0, l1, cC, dH, l3)
	a = m.M
	b = m.StepsLeft
	if dI != 0 {
		bQ = dI
		goto l
	}
	aZ = l5 | 1
	goto Y
aS:
	cC = e + 144
	goto aT
aU:
	dH = 0
	goto aV
Z:
	ga = *(*int64)(unsafe.Add(a, uint64(l0+1800)))
	if ga == 0 {
		goto o
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn1489(m, a7)
	a = m.M
	b = m.StepsLeft
	goto o
ac:
	a8 = 0
	*(*int64)(unsafe.Add(a, uint64(e)+32)) = a8
	*(*int64)(unsafe.Add(a, uint64(e)+24)) = a8
	*(*int64)(unsafe.Add(a, uint64(e)+16)) = a8
	if guarded && uint64(q+144) >= m.MaxMem || !guarded && uint64(q+144)|(m.MemSize.Load()-uint64(q+144+8)) >= 1<<48 {
		panic(oob{})
	}
	cE = *(*int64)(unsafe.Add(a, uint64(q+144)))
	if cE == a8 {
		goto aW
	}
	gd = *(*int64)(unsafe.Add(a, uint64(l0+152)))
	if gd&2 == 0 {
		goto aX
	}
	if guarded && uint64(i+4) >= m.MaxMem || !guarded && uint64(i+4)|(m.MemSize.Load()-uint64(i+4+8)) >= 1<<48 {
		panic(oob{})
	}
	ge = *(*int64)(unsafe.Add(a, uint64(i+4)))
	*(*int64)(unsafe.Add(a, uint64(e)+16)) = ge
	if !guarded && uint64(i+12)|(m.MemSize.Load()-uint64(i+12+8)) >= 1<<48 {
		panic(oob{})
	}
	gf = *(*int64)(unsafe.Add(a, uint64(i+12)))
	*(*int64)(unsafe.Add(a, uint64(e)+24)) = gf
	if !guarded && uint64(i+20)|(m.MemSize.Load()-uint64(i+20+8)) >= 1<<48 {
		panic(oob{})
	}
	gg = *(*int64)(unsafe.Add(a, uint64(i+20)))
	*(*uint16)(unsafe.Add(a, uint64(e)+32)) = uint16(gg)
	if !guarded && uint64(i+28)|(m.MemSize.Load()-uint64(i+28+1)) >= 1<<48 {
		panic(oob{})
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint64(i+28))))
	*(*uint8)(unsafe.Add(a, uint64(e)+34)) = uint8(hw)
	if !guarded && uint64(i+30)|(m.MemSize.Load()-uint64(i+30+1)) >= 1<<48 {
		panic(oob{})
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint64(i+30))))
	*(*uint8)(unsafe.Add(a, uint64(e)+35)) = uint8(hx)
	if !guarded && uint64(i+31)|(m.MemSize.Load()-uint64(i+31+1)) >= 1<<48 {
		panic(oob{})
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint64(i+31))))
	*(*uint8)(unsafe.Add(a, uint64(e)+36)) = uint8(hy)
	m.StepsLeft = b - 1
	dJ = m.T0[cE].(func(*base.Module, int64, int64) int32)(m, l0, e+16)
	a = m.M
	b = m.StepsLeft
	if dJ < 0 {
		d = aZ
		c = dJ
		goto a
	}
	bw = 3
	goto ad
aW:
	d = aZ
	c = -95
	goto a
aX:
	d = aZ
	c = -19
	goto a
r:
	aw = *(*int64)(unsafe.Add(a, uint64(l4+80)))
	if aw != 0 {
		goto aY
	}
	bB = a1
aZ:
	if !guarded && uint64(l4+264)|(m.MemSize.Load()-uint64(l4+264+8)) >= 1<<48 {
		panic(oob{})
	}
	ax = *(*int64)(unsafe.Add(a, uint64(l4+264)))
	if ax != 0 {
		goto a0
	}
	bC = bB
a1:
	ay = *(*int64)(unsafe.Add(a, uint64(l4+104)))
	if ay != 0 {
		goto a2
	}
	bD = bC
a3:
	if !guarded && uint64(l4+328)|(m.MemSize.Load()-uint64(l4+328+8)) >= 1<<48 {
		panic(oob{})
	}
	az = *(*int64)(unsafe.Add(a, uint64(l4+328)))
	if az == 0 {
		a2 = bD
		goto u
	}
	if guarded && uint64(az+4) >= m.MaxMem || !guarded && uint64(az+4)|(m.MemSize.Load()-uint64(az+4+4)) >= 1<<48 {
		panic(oob{})
	}
	bE = *(*int32)(unsafe.Add(a, uint64(az+4)))
	cU = l0 + 44
	hW = *(*int32)(unsafe.Add(a, uint64(cU)))
	if bE == hW {
		a2 = bD
		goto u
	}
	*(*int32)(unsafe.Add(a, uint64(cU))) = bE
	if uint32(bE) <= 65536 {
		goto a4
	}
a5:
	a2 = bD | 1
u:
	aA = *(*int64)(unsafe.Add(a, uint64(l4+320)))
	if aA == 0 {
		a3 = a2
		goto v
	}
	if guarded && uint64(aA+4) >= m.MaxMem || !guarded && uint64(aA+4)|(m.MemSize.Load()-uint64(aA+4+4)) >= 1<<48 {
		panic(oob{})
	}
	dW = *(*int32)(unsafe.Add(a, uint64(aA+4)))
	cV = l0 + 52
	hX = int32(*(*uint16)(unsafe.Add(a, uint64(cV))))
	if dW == hX {
		a3 = a2
		goto v
	}
	*(*uint16)(unsafe.Add(a, uint64(cV))) = uint16(dW)
	a3 = a2 | 1
v:
	if !guarded && uint64(l4+464)|(m.MemSize.Load()-uint64(l4+464+8)) >= 1<<48 {
		panic(oob{})
	}
	aB = *(*int64)(unsafe.Add(a, uint64(l4+464)))
	if aB == 0 {
		a4 = a3
		goto w
	}
	if guarded && uint64(aB+4) >= m.MaxMem || !guarded && uint64(aB+4)|(m.MemSize.Load()-uint64(aB+4+4)) >= 1<<48 {
		panic(oob{})
	}
	bF = *(*int32)(unsafe.Add(a, uint64(aB+4)))
	cW = l0 + 224
	hY = *(*int32)(unsafe.Add(a, uint64(cW)))
	if bF == hY {
		a4 = a3
		goto w
	}
	*(*int32)(unsafe.Add(a, uint64(cW))) = bF
	if uint32(bF) <= 65536 {
		goto a6
	}
a7:
	a4 = a3 | 1
w:
	if !guarded && uint64(l4+504)|(m.MemSize.Load()-uint64(l4+504+8)) >= 1<<48 {
		panic(oob{})
	}
	aC = *(*int64)(unsafe.Add(a, uint64(l4+504)))
	if aC == 0 {
		a5 = a4
		goto x
	}
	if guarded && uint64(aC+4) >= m.MaxMem || !guarded && uint64(aC+4)|(m.MemSize.Load()-uint64(aC+4+4)) >= 1<<48 {
		panic(oob{})
	}
	dX = *(*int32)(unsafe.Add(a, uint64(aC+4)))
	cX = l0 + 48
	hZ = *(*int32)(unsafe.Add(a, uint64(cX)))
	if dX == hZ {
		a5 = a4
		goto x
	}
	*(*int32)(unsafe.Add(a, uint64(cX))) = dX
	a5 = a4 | 1
x:
	if !guarded && uint64(l4+512)|(m.MemSize.Load()-uint64(l4+512+8)) >= 1<<48 {
		panic(oob{})
	}
	aD = *(*int64)(unsafe.Add(a, uint64(l4+512)))
	if aD == 0 {
		bG = a5
		goto y
	}
	if guarded && uint64(aD+4) >= m.MaxMem || !guarded && uint64(aD+4)|(m.MemSize.Load()-uint64(aD+4+4)) >= 1<<48 {
		panic(oob{})
	}
	dY = *(*int32)(unsafe.Add(a, uint64(aD+4)))
	cY = l0 + 228
	h0 = *(*int32)(unsafe.Add(a, uint64(cY)))
	if dY == h0 {
		bG = a5
		goto y
	}
	*(*int32)(unsafe.Add(a, uint64(cY))) = dY
	bG = a5 | 1
y:
	aE = *(*int64)(unsafe.Add(a, uint64(l4+128)))
	if aE != 0 {
		goto a8
	}
a9:
	aG = *(*int64)(unsafe.Add(a, uint64(l4+136)))
	if aG == 0 {
		goto ba
	}
	c3 = l0 + 732
	ie = int32(*(*uint8)(unsafe.Add(a, uint64(c3))))
	if guarded && uint64(aG+4) >= m.MaxMem || !guarded && uint64(aG+4)|(m.MemSize.Load()-uint64(aG+4+1)) >= 1<<48 {
		panic(oob{})
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint64(aG+4))))
	*(*uint8)(unsafe.Add(a, uint64(c3))) = uint8(ef)
	if ef != ie {
		goto bb
	}
	eg = bG
bc:
	bI = eg
bd:
	V = *(*int64)(unsafe.Add(a, uint64(l4+176)))
	if V == 0 {
		r = bI
		goto i
	}
	base.MemoryFill64(m, e+16, int32(0), int64(112))
	if guarded && uint64(V) >= m.MaxMem || !guarded && uint64(V)|(m.MemSize.Load()-uint64(V+2)) >= 1<<48 {
		panic(oob{})
	}
	ig = int32(*(*uint16)(unsafe.Add(a, uint64(V))))
	eh = 4
	ei = (ig - eh) & 65535
	if uint32(ei) < uint32(eh) {
		r = bI
		goto i
	}
	aH = l0 + 8
	c4 = l0 + 512
	t = V + 4
	f = bI
	b5 = ei
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+2)) >= 1<<48 {
		panic(oob{})
	}
	b6 = int32(*(*uint16)(unsafe.Add(a, uint64(t))))
	if uint32(b6) < 4 {
		r = f
		goto i
	}
	if uint32(b5) < uint32(b6) {
		r = f
		goto i
	}
	ej = -22
	if !guarded && uint64(t+2)|(m.MemSize.Load()-uint64(t+2+2)) >= 1<<48 {
		panic(oob{})
	}
	ih = int32(*(*uint16)(unsafe.Add(a, uint64(t+2))))
	if ih&16383 != 1 {
		d = f
		c = ej
		goto a
	}
	ek = 4
	el = (b6 - ek) & 65535
	if uint32(el) < uint32(ek) {
		d = f
		c = ej
		goto a
	}
	em = 0
	m.StepsLeft = b - 1
	en = Fn8906(m, t+4, el, 13, 855792, em, 0, e+16, em)
	a = m.M
	b = m.StepsLeft
	if en < 0 {
		d = f
		c = en
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint64(aH)))
	W = *(*int64)(unsafe.Add(a, uint64(e)+24))
	if W == 0 {
		goto bf
	}
	if guarded && uint64(W+4) >= m.MaxMem || !guarded && uint64(W+4)|(m.MemSize.Load()-uint64(W+4+4)) >= 1<<48 {
		panic(oob{})
	}
	eo = *(*int32)(unsafe.Add(a, uint64(W+4)))
	if 2147483646 < uint32(eo) {
		goto bg
	}
	if guarded && uint64(g+224) >= m.MaxMem || !guarded && uint64(g+224)|(m.MemSize.Load()-uint64(g+224+8)) >= 1<<48 {
		panic(oob{})
	}
	c5 = *(*int64)(unsafe.Add(a, uint64(g+224)))
	if c5 == 0 {
		goto bh
	}
	m.StepsLeft = b - 1
	b7 = m.T0[c5].(func(*base.Module, int64, int32, int64) int32)(m, l0, eo, W+8)
	a = m.M
	b = m.StepsLeft
	if b7 < 0 {
		d = f
		c = b7
		goto a
	}
	ep = b7
bi:
	u = *(*int64)(unsafe.Add(a, uint64(e)+32))
	if u != 0 {
		goto bj
	}
	er = ep
bk:
	h = *(*int64)(unsafe.Add(a, uint64(e)+112))
	if h != 0 {
		goto bl
	}
	ex = er
bm:
	aI = *(*int64)(unsafe.Add(a, uint64(e)+40))
	if aI != 0 {
		goto bn
	}
	eB = ex
bo:
	D = *(*int64)(unsafe.Add(a, uint64(e)+64))
	if D != 0 {
		goto bp
	}
	eG = eB
bq:
	G = *(*int64)(unsafe.Add(a, uint64(e)+48))
	if G != 0 {
		goto br
	}
	eJ = eG
bs:
	H = *(*int64)(unsafe.Add(a, uint64(e)+56))
	if H != 0 {
		goto bt
	}
	eL = eJ
bu:
	I = *(*int64)(unsafe.Add(a, uint64(e)+72))
	if I != 0 {
		goto bv
	}
	eO = eL
bw:
	J = *(*int64)(unsafe.Add(a, uint64(e)+88))
	if J != 0 {
		goto bx
	}
	eR = eO
by:
	K = *(*int64)(unsafe.Add(a, uint64(e)+96))
	if K != 0 {
		goto bz
	}
	L = *(*int64)(unsafe.Add(a, uint64(e)+104))
	if L == 0 {
		bK = eR
		goto z
	}
	if guarded && uint64(L+4) >= m.MaxMem || !guarded && uint64(L+4)|(m.MemSize.Load()-uint64(L+4+4)) >= 1<<48 {
		panic(oob{})
	}
	eU = *(*int32)(unsafe.Add(a, uint64(L+4)))
	if 2147483646 < uint32(eU) {
		goto bA
	}
	eV = -95
	if guarded && uint64(g+312) >= m.MaxMem || !guarded && uint64(g+312)|(m.MemSize.Load()-uint64(g+312+8)) >= 1<<48 {
		panic(oob{})
	}
	gI = *(*int64)(unsafe.Add(a, uint64(g+312)))
	if gI == 0 {
		d = f
		c = eV
		goto a
	}
	ix = int32(*(*uint16)(unsafe.Add(a, uint64(c4))))
	if ix != 32 {
		d = f
		c = eV
		goto a
	}
	if !guarded && uint64(L+12)|(m.MemSize.Load()-uint64(L+12+8)) >= 1<<48 {
		panic(oob{})
	}
	gJ = *(*int64)(unsafe.Add(a, uint64(L+12)))
	bg = *(*int64)(unsafe.Add(a, uint64(aH)))
	if guarded && uint64(bg+312) >= m.MaxMem || !guarded && uint64(bg+312)|(m.MemSize.Load()-uint64(bg+312+8)) >= 1<<48 {
		panic(oob{})
	}
	gK = *(*int64)(unsafe.Add(a, uint64(bg+312)))
	m.StepsLeft = b - 1
	iy = m.T0[gK].(func(*base.Module, int64, int32, int64, int32) int32)(m, l0, eU, gJ, 11)
	a = m.M
	b = m.StepsLeft
	bK = iy
z:
	if bK < 0 {
		d = f
		c = bK
		goto a
	}
	bL = 3
	iz = int32(*(*uint16)(unsafe.Add(a, uint64(t))))
	eW = (iz + bL) & 131068
	eX = b5 - eW
	if bL < eX {
		t = t + base.I64_extend_i32_u(eW)
		f = bL
		b5 = eX
		goto be
	}
	r = bL
i:
	A = *(*int64)(unsafe.Add(a, uint64(l4+192)))
	if A == 0 {
		y = r
		goto d
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint64(e)+72)) = E
	*(*int64)(unsafe.Add(a, uint64(e)+64)) = E
	*(*int64)(unsafe.Add(a, uint64(e)+56)) = E
	*(*int64)(unsafe.Add(a, uint64(e)+48)) = E
	*(*int64)(unsafe.Add(a, uint64(e)+40)) = E
	*(*int64)(unsafe.Add(a, uint64(e)+32)) = E
	*(*int64)(unsafe.Add(a, uint64(e)+24)) = E
	*(*int64)(unsafe.Add(a, uint64(e)+16)) = E
	if guarded && uint64(q+288) >= m.MaxMem || !guarded && uint64(q+288)|(m.MemSize.Load()-uint64(q+288+8)) >= 1<<48 {
		panic(oob{})
	}
	gL = *(*int64)(unsafe.Add(a, uint64(q+288)))
	if gL == E {
		goto bB
	}
	if guarded && uint64(A) >= m.MaxMem || !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+2)) >= 1<<48 {
		panic(oob{})
	}
	iA = int32(*(*uint16)(unsafe.Add(a, uint64(A))))
	eY = 4
	eZ = iA - eY
	e0 = eZ & 65535
	if uint32(e0) < uint32(eY) {
		y = r
		goto d
	}
	aK = A + 4
	if !guarded && uint64(aK)|(m.MemSize.Load()-uint64(aK+2)) >= 1<<48 {
		panic(oob{})
	}
	ck = int32(*(*uint16)(unsafe.Add(a, uint64(aK))))
	if uint32(ck) < 4 {
		y = r
		goto d
	}
	if uint32(eZ&65535) < uint32(ck) {
		y = r
		goto d
	}
	if !guarded && uint64(A+6)|(m.MemSize.Load()-uint64(A+6+2)) >= 1<<48 {
		panic(oob{})
	}
	iB = int32(*(*uint16)(unsafe.Add(a, uint64(A+6))))
	if iB&16383 != 1 {
		goto bC
	}
	e1 = 4
	e2 = (ck - e1) & 65535
	if uint32(e2) < uint32(e1) {
		goto bD
	}
	e3 = 0
	m.StepsLeft = b - 1
	e4 = Fn8906(m, A+8, e2, 7, 856016, e3, 0, e+16, e3)
	a = m.M
	b = m.StepsLeft
	if e4 < 0 {
		d = r
		c = e4
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint64(e)+24))
	if aL == 0 {
		goto bE
	}
	if guarded && uint64(aL+4) >= m.MaxMem || !guarded && uint64(aL+4)|(m.MemSize.Load()-uint64(aL+4+4)) >= 1<<48 {
		panic(oob{})
	}
	iC = *(*int32)(unsafe.Add(a, uint64(aL+4)))
	gM = *(*int64)(unsafe.Add(a, uint64(q+288)))
	m.StepsLeft = b - 1
	e5 = m.T0[gM].(func(*base.Module, int64, int32, int64) int32)(m, l0, iC, e+16)
	a = m.M
	b = m.StepsLeft
	if e5 < 0 {
		d = r
		c = e5
		goto a
	}
	iD = int32(*(*uint16)(unsafe.Add(a, uint64(aK))))
	e6 = (iD + 3) & 131068
	e7 = e0 - e6
	if e7 < 4 {
		goto bF
	}
	v = aK + base.I64_extend_i32_u(e6)
	cl = e7
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+2)) >= 1<<48 {
		panic(oob{})
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint64(v))))
	if uint32(cm) < 4 {
		goto bH
	}
	if uint32(cl) < uint32(cm) {
		goto bI
	}
	al = 3
	if !guarded && uint64(v+2)|(m.MemSize.Load()-uint64(v+2+2)) >= 1<<48 {
		panic(oob{})
	}
	iE = int32(*(*uint16)(unsafe.Add(a, uint64(v+2))))
	if iE&16383 != 1 {
		goto bJ
	}
	e8 = 4
	e9 = (cm - e8) & 65535
	if uint32(e9) < uint32(e8) {
		goto bK
	}
	fa = 0
	m.StepsLeft = b - 1
	fb = Fn8906(m, v+4, e9, 7, 856016, fa, 0, e+16, fa)
	a = m.M
	b = m.StepsLeft
	if fb < 0 {
		d = al
		c = fb
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint64(e)+24))
	if aM == 0 {
		goto bL
	}
	if guarded && uint64(aM+4) >= m.MaxMem || !guarded && uint64(aM+4)|(m.MemSize.Load()-uint64(aM+4+4)) >= 1<<48 {
		panic(oob{})
	}
	iF = *(*int32)(unsafe.Add(a, uint64(aM+4)))
	gN = *(*int64)(unsafe.Add(a, uint64(q+288)))
	m.StepsLeft = b - 1
	fc = m.T0[gN].(func(*base.Module, int64, int32, int64) int32)(m, l0, iF, e+16)
	a = m.M
	b = m.StepsLeft
	if fc < 0 {
		d = al
		c = fc
		goto a
	}
	iG = int32(*(*uint16)(unsafe.Add(a, uint64(v))))
	fd = 3
	fe = (iG + fd) & 131068
	ff = cl - fe
	if fd < ff {
		v = v + base.I64_extend_i32_u(fe)
		cl = ff
		goto bG
	}
	y = al
d:
	X = *(*int64)(unsafe.Add(a, uint64(l4+200)))
	if X != 0 {
		goto bM
	}
	bM = y
bN:
	Y = *(*int64)(unsafe.Add(a, uint64(l4+208)))
	if Y == 0 {
		an = bM
		goto j
	}
	if guarded && uint64(Y) >= m.MaxMem || !guarded && uint64(Y)|(m.MemSize.Load()-uint64(Y+2)) >= 1<<48 {
		panic(oob{})
	}
	iI = int32(*(*uint16)(unsafe.Add(a, uint64(Y))))
	fj = 4
	fk = (iI - fj) & 65535
	if uint32(fk) < uint32(fj) {
		an = bM
		goto j
	}
	am = bM
	cn = fk
	w = Y + 4
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+2)) >= 1<<48 {
		panic(oob{})
	}
	fl = int32(*(*uint16)(unsafe.Add(a, uint64(w))))
	if uint32(fl) < 4 {
		an = am
		goto j
	}
	if uint32(cn) < uint32(fl) {
		an = am
		goto j
	}
	if !guarded && uint64(w+2)|(m.MemSize.Load()-uint64(w+2+2)) >= 1<<48 {
		panic(oob{})
	}
	iJ = int32(*(*uint16)(unsafe.Add(a, uint64(w+2))))
	aN = 2284024
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(aN) >= m.MaxMem || !guarded && uint64(aN)|(m.MemSize.Load()-uint64(aN+8)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(a, uint64(aN)))
	if o == 2284024 {
		goto bQ
	}
	if guarded && uint64(o+48) >= m.MaxMem || !guarded && uint64(o+48)|(m.MemSize.Load()-uint64(o+48+4)) >= 1<<48 {
		panic(oob{})
	}
	iK = *(*int32)(unsafe.Add(a, uint64(o+48)))
	if iK != iJ&16383 {
		aN = o
		goto bP
	}
	if guarded && uint64(o+16) >= m.MaxMem || !guarded && uint64(o+16)|(m.MemSize.Load()-uint64(o+16+8)) >= 1<<48 {
		panic(oob{})
	}
	dg = *(*int64)(unsafe.Add(a, uint64(o+16)))
	fm = m.G2
	m.G2 = 0
	bh = m.G1
	if guarded && uint64(bh+12) >= m.MaxMem || !guarded && uint64(bh+12)|(m.MemSize.Load()-uint64(bh+12+4)) >= 1<<48 {
		panic(oob{})
	}
	bi = int64(*(*uint32)(unsafe.Add(a, uint64(bh+12))))
	if guarded && uint64(bi<<3+12018992) >= m.MaxMem || !guarded && uint64(bi<<3+12018992)|(m.MemSize.Load()-uint64(bi<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	gO = *(*int64)(unsafe.Add(a, uint64(bi<<3+12018992)))
	aO = dg + gO
	if guarded && uint64(aO) >= m.MaxMem || !guarded && uint64(aO)|(m.MemSize.Load()-uint64(aO+8)) >= 1<<48 {
		panic(oob{})
	}
	gP = *(*int64)(unsafe.Add(a, uint64(aO)))
	*(*int64)(unsafe.Add(a, uint64(aO))) = gP + 1
	if fm != 1 {
		goto A
	}
	bj = m.G3
	if guarded && uint64(bj) >= m.MaxMem || !guarded && uint64(bj)|(m.MemSize.Load()-uint64(bj+4)) >= 1<<48 {
		panic(oob{})
	}
	iL = *(*int32)(unsafe.Add(a, uint64(bj)))
	if iL == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
bR:
	gQ = *(*int64)(unsafe.Add(a, uint64(o+24)))
	fn = base.B2i32(dg != gQ)
	if o == 0 {
		goto bS
	}
	if !guarded && uint64(o+80)|(m.MemSize.Load()-uint64(o+80+8)) >= 1<<48 {
		panic(oob{})
	}
	gR = *(*int64)(unsafe.Add(a, uint64(o+80)))
	m.StepsLeft = b - 1
	fo = m.T0[gR].(func(*base.Module, int64, int64, int64) int32)(m, l0, w, l3)
	a = m.M
	b = m.StepsLeft
	if uint32(fn) < 2 {
		goto B
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[75]) {
		panic(oob{})
	}
	iM = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if iM != 0 {
		goto B
	}
	iN = 1
	*(*uint8)(unsafe.Add(a, _consts[76])) = uint8(iN)
	dh = 0
	m.StepsLeft = b - 1
	Fn427(m, 855226, 540, dh, dh)
	a = m.M
	b = m.StepsLeft
B:
	fp = m.G2
	m.G2 = 0
	bk = m.G1
	if guarded && uint64(bk+12) >= m.MaxMem || !guarded && uint64(bk+12)|(m.MemSize.Load()-uint64(bk+12+4)) >= 1<<48 {
		panic(oob{})
	}
	bl = int64(*(*uint32)(unsafe.Add(a, uint64(bk+12))))
	if guarded && uint64(bl<<3+12018992) >= m.MaxMem || !guarded && uint64(bl<<3+12018992)|(m.MemSize.Load()-uint64(bl<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	gS = *(*int64)(unsafe.Add(a, uint64(bl<<3+12018992)))
	gT = *(*int64)(unsafe.Add(a, uint64(o+24)))
	aP = gS + (gT + base.I64_extend_i32_s(fn)<<4) + 8
	if guarded && uint64(aP) >= m.MaxMem || !guarded && uint64(aP)|(m.MemSize.Load()-uint64(aP+8)) >= 1<<48 {
		panic(oob{})
	}
	gU = *(*int64)(unsafe.Add(a, uint64(aP)))
	*(*int64)(unsafe.Add(a, uint64(aP))) = gU + 1
	if fp != 1 {
		goto C
	}
	bm = m.G3
	if guarded && uint64(bm) >= m.MaxMem || !guarded && uint64(bm)|(m.MemSize.Load()-uint64(bm+4)) >= 1<<48 {
		panic(oob{})
	}
	iO = *(*int32)(unsafe.Add(a, uint64(bm)))
	if iO == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
bT:
	if fo < 0 {
		d = am
		c = fo
		goto a
	}
	bN = 3
	iP = int32(*(*uint16)(unsafe.Add(a, uint64(w))))
	fq = (iP + bN) & 131068
	fr = cn - fq
	if bN < fr {
		am = bN
		cn = fr
		w = w + base.I64_extend_i32_u(fq)
		goto bO
	}
	an = bN
j:
	Z = *(*int64)(unsafe.Add(a, uint64(l4+312)))
	Q = *(*int64)(unsafe.Add(a, uint64(l4+440)))
	if Z|Q != 0 {
		goto bU
	}
	C = an
bV:
	ae = *(*int64)(unsafe.Add(a, uint64(l4+344)))
	if ae == 0 {
		goto bW
	}
	dl = e + 16
	cu = 0
	base.MemoryFill64(m, dl, cu, int64(72))
	if guarded && uint64(ae) >= m.MaxMem || !guarded && uint64(ae)|(m.MemSize.Load()-uint64(ae+2)) >= 1<<48 {
		panic(oob{})
	}
	iY = int32(*(*uint16)(unsafe.Add(a, uint64(ae))))
	m.StepsLeft = b - 1
	bP = Fn8906(m, ae+4, (iY-4)&65535, 8, 856320, cu, 0, dl, cu)
	a = m.M
	b = m.StepsLeft
	if bP < 0 {
		d = C
		c = bP
		goto a
	}
	gX = *(*int64)(unsafe.Add(a, uint64(e)+32))
	gY = *(*int64)(unsafe.Add(a, uint64(e)+48))
	if gX|gY != 0 {
		goto bX
	}
	aS = *(*int64)(unsafe.Add(a, uint64(e)+40))
	if aS != 0 {
		goto bY
	}
	dm = *(*int64)(unsafe.Add(a, uint64(e)+24))
	if dm == 0 {
		d = C
		c = bP
		goto a
	}
	af = dm
	O = 0
	cv = -1
D:
	if guarded && uint64(af+4) >= m.MaxMem || !guarded && uint64(af+4)|(m.MemSize.Load()-uint64(af+4+4)) >= 1<<48 {
		panic(oob{})
	}
	i0 = *(*int32)(unsafe.Add(a, uint64(af+4)))
	gZ = m.G0
	l = gZ - 32
	m.G0 = l
	if !guarded && m.MemSize.Load() < uint64(_consts[77]) {
		panic(oob{})
	}
	g0 = *(*int64)(unsafe.Add(a, _consts[78]))
	if 7 < uint64(g0) {
		goto E
	}
	i1 = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if i1 != 0 {
		goto E
	}
	i2 = 1
	*(*uint8)(unsafe.Add(a, _consts[79])) = uint8(i2)
	dn = 843160
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l)+16)) = dn
	fI = 10917
	if !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+28)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l)+24)) = fI
	m.StepsLeft = b - 1
	Fn427(m, dn, fI, 843208, l+16)
	a = m.M
	b = m.StepsLeft
E:
	cw = -95
	if 0 <= cv&i0 {
		p = cw
		goto b
	}
	fJ = O & 14
	fK = fJ - int32(uint32(fJ)>>1)&1431655765
	fL = 858993459
	fM = int32(uint32(fK)>>2)&fL + fK&fL
	fN = (int32(uint32(fM)>>4) + fM) & 252645135
	fO = int32(uint32(fN)>>8) + fN
	fP = (int32(uint32(fO)>>16) + fO) & 63
	g1 = *(*int64)(unsafe.Add(a, _consts[78]))
	if 7 < uint64(g1) {
		goto F
	}
	i3 = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if i3 != 0 {
		goto F
	}
	i4 = 1
	*(*uint8)(unsafe.Add(a, _consts[80])) = uint8(i4)
	do = 843160
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l))) = do
	fQ = 10608
	if !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l)+8)) = fQ
	m.StepsLeft = b - 1
	Fn427(m, do, fQ, 843208, l)
	a = m.M
	b = m.StepsLeft
F:
	if 2 <= uint32(fP) {
		goto bZ
	}
	if fP != 0 {
		goto G
	}
	g2 = *(*int64)(unsafe.Add(a, uint64(l0+1928)))
	if g2 != 0 {
		goto H
	}
	g3 = *(*int64)(unsafe.Add(a, uint64(l0+1936)))
	if g3 != 0 {
		goto H
	}
	cx = 0
b0:
	g4 = *(*int64)(unsafe.Add(a, uint64(l0+1944)))
	if g4 == 0 {
		goto b1
	}
b2:
	cy = cx + 1
b3:
	g6 = *(*int64)(unsafe.Add(a, uint64(l0+1960)))
	if g6 == 0 {
		goto b4
	}
b5:
	fS = cy + 1
b6:
	if uint32(fS) < 2 {
		goto G
	}
	fT = -22
	if l3 == 0 {
		p = fT
		goto b
	}
	if guarded && uint64(l3) >= m.MaxMem || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 848416
	p = fT
b:
	m.G0 = l + 32
	if p != 0 {
		goto b7
	}
	f0 = 3
b8:
	d = f0
	c = p
	goto a
b9:
	gy = 12089000
	cT = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[81]) {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, _consts[82])) = cT
	gz = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, _consts[83])), base.Ui64(int64(-1))))
	if gz&2 != cT {
		goto ca
	}
cb:
	d = bw
	c = dL
	goto a
ae:
	dK = 0
	base.MemoryFill64(m, e+16, dK, int64(128))
	hz = int32(*(*uint8)(unsafe.Add(a, uint64(l0+2073))))
	if hz == dK {
		goto cc
	}
cd:
	a9 = l0 + 2080
	gj = 0
	cF = m.G1
	if !guarded && uint64(a9)|(m.MemSize.Load()-uint64(a9+8)) >= 1<<48 {
		panic(oob{})
	}
	gk = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(a9))), base.Ui64(cF), base.Ui64(gj)))
	if gk != cF {
		goto ce
	}
I:
	gl = 12089000
	cG = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[82]) {
		panic(oob{})
	}
	gm = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[83])), base.Ui64(cG), base.Ui64(int64(1))))
	if gm == cG {
		goto cf
	}
	m.StepsLeft = b - 1
	gp = Fn1514(m, gl, 2)
	a = m.M
	b = m.StepsLeft
cg:
	hA = int32(*(*uint8)(unsafe.Add(a, uint64(l0+2073))))
	if hA == 0 {
		goto ch
	}
ci:
	ba = l0 + 2080
	cH = 0
	gr = m.G1
	if !guarded && uint64(ba)|(m.MemSize.Load()-uint64(ba+8)) >= 1<<48 {
		panic(oob{})
	}
	gs = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(ba))), base.Ui64(cH), base.Ui64(gr)))
	if gs != cH {
		goto cj
	}
J:
	hB = int32(*(*uint16)(unsafe.Add(a, uint64(l0+512))))
	*(*uint16)(unsafe.Add(a, uint64(e)+16)) = uint16(hB)
	cI = int64(*(*uint8)(unsafe.Add(a, uint64(l0+768))))
	if cI != 0 {
		goto ck
	}
cl:
	m.StepsLeft = b - 1
	dL = Fn12344(m, l0, e+16, l3)
	a = m.M
	b = m.StepsLeft
	if dL != 0 {
		goto b9
	}
	gu = 12089000
	cJ = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[81]) {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, _consts[82])) = cJ
	gv = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, _consts[83])), base.Ui64(int64(-1))))
	if gv&2 != cJ {
		goto cm
	}
cn:
	bx = bw | 1
	goto af
cc:
	gi = *(*int64)(unsafe.Add(a, uint64(l0+1800)))
	if gi == 0 {
		goto I
	}
	goto cd
ce:
	m.StepsLeft = b - 1
	Fn1492(m, a9)
	a = m.M
	b = m.StepsLeft
	goto I
cf:
	gn = m.G1
	if !guarded && m.MemSize.Load() < uint64(_consts[81]) {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, _consts[82])) = gn
	goto cg
ch:
	gq = *(*int64)(unsafe.Add(a, uint64(l0+1800)))
	if gq == 0 {
		goto J
	}
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn1489(m, ba)
	a = m.M
	b = m.StepsLeft
	goto J
ck:
	gt = *(*int64)(unsafe.Add(a, uint64(l4+8)))
	base.MemoryCopy64(m, e+16|2, gt+4, cI)
	goto cl
cm:
	m.StepsLeft = b - 1
	Fn1518(m, gu)
	a = m.M
	b = m.StepsLeft
	goto cn
ag:
	if guarded && uint64(at+4) >= m.MaxMem || !guarded && uint64(at+4)|(m.MemSize.Load()-uint64(at+4+4)) >= 1<<48 {
		panic(oob{})
	}
	hC = *(*int32)(unsafe.Add(a, uint64(at+4)))
	m.StepsLeft = b - 1
	dM = Fn12339(m, l0, hC, l3)
	a = m.M
	b = m.StepsLeft
	if dM < 0 {
		d = bx
		c = dM
		goto a
	}
	dN = bx | 1
	goto ah
ai:
	if guarded && uint64(au+4) >= m.MaxMem || !guarded && uint64(au+4)|(m.MemSize.Load()-uint64(au+4+4)) >= 1<<48 {
		panic(oob{})
	}
	hD = *(*int32)(unsafe.Add(a, uint64(au+4)))
	*(*int32)(unsafe.Add(a, uint64(l0+516))) = hD
	a0 = 3
	goto aj
ak:
	a1 = by
	goto at
al:
	bz = -22
	goto q
am:
	cK = 0
	goto aq
an:
	bz = -12
	goto q
ao:
	base.MemoryCopy64(m, av, T+4, z)
	goto ap
ar:
	m.StepsLeft = b - 1
	Fn3108(m, bU, bU)
	a = m.M
	b = m.StepsLeft
	goto as
au:
	cN = l0 + 1064
	bA = int32(*(*uint8)(unsafe.Add(a, uint64(l0+768))))
	if guarded && uint64(U) >= m.MaxMem || !guarded && uint64(U)|(m.MemSize.Load()-uint64(U+2)) >= 1<<48 {
		panic(oob{})
	}
	hJ = int32(*(*uint16)(unsafe.Add(a, uint64(U))))
	b0 = (hJ - 4) & 65535
	if bA < b0 {
		goto co
	}
	b1 = b0
cp:
	bV = base.I64_extend_i32_s(b1)
	if bV != 0 {
		goto cq
	}
cr:
	if bA <= b0 {
		goto K
	}
	cO = base.I64_extend_i32_s(bA - b1)
	if cO == 0 {
		goto K
	}
	base.MemoryFill64(m, cN+bV, int32(0), cO)
K:
	cP = 8
	gw = m.G0
	s = gw - 32
	m.G0 = s
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(s)+24)) = 0
	*(*int64)(unsafe.Add(a, uint64(s)+16)) = l0
	gx = *(*int64)(unsafe.Add(a, uint64(l0+248)))
	m.StepsLeft = b - 1
	hK = Fn1486(m, 12092552)
	a = m.M
	b = m.StepsLeft
	if hK != 0 {
		goto L
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[84]) {
		panic(oob{})
	}
	hL = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if hL != 0 {
		goto L
	}
	hM = 1
	*(*uint8)(unsafe.Add(a, _consts[85])) = uint8(hM)
	cQ = 843160
	*(*int64)(unsafe.Add(a, uint64(s))) = cQ
	dP = 2268
	*(*int32)(unsafe.Add(a, uint64(s)+8)) = dP
	m.StepsLeft = b - 1
	Fn427(m, cQ, dP, 843208, s)
	a = m.M
	b = m.StepsLeft
L:
	m.StepsLeft = b - 1
	hN = Fn971(m, gx+704, cP, s+16)
	a = m.M
	b = m.StepsLeft
	if hN&32768 == 0 {
		goto cs
	}
ct:
	m.G0 = s + 32
	goto av
co:
	b1 = bA
	goto cp
cq:
	base.MemoryCopy64(m, cN, U+4, bV)
	goto cr
cs:
	m.StepsLeft = b - 1
	hO = Fn971(m, 12088968, cP, s+16)
	a = m.M
	b = m.StepsLeft
	goto ct
aw:
	if b2 != 0 {
		goto ay
	}
	goto r
az:
	hS = *(*int32)(unsafe.Add(a, uint64(cS)))
	hT = int32(*(*uint16)(unsafe.Add(a, uint64(cR))))
	m.StepsLeft = b - 1
	Fn12334(m, l0, dS, hS^dS|(hT^hR), 0, 0)
	a = m.M
	b = m.StepsLeft
	goto aA
ca:
	m.StepsLeft = b - 1
	Fn1518(m, gy)
	a = m.M
	b = m.StepsLeft
	goto cb
aY:
	if guarded && uint64(aw+4) >= m.MaxMem || !guarded && uint64(aw+4)|(m.MemSize.Load()-uint64(aw+4+4)) >= 1<<48 {
		panic(oob{})
	}
	hU = *(*int32)(unsafe.Add(a, uint64(aw+4)))
	m.StepsLeft = b - 1
	dT = Fn12548(m, l0, hU, l3)
	a = m.M
	b = m.StepsLeft
	if dT == 0 {
		bB = a1 | 1
		goto aZ
	}
	d = a1
	c = dT
	goto a
a0:
	if guarded && uint64(ax+4) >= m.MaxMem || !guarded && uint64(ax+4)|(m.MemSize.Load()-uint64(ax+4+1)) >= 1<<48 {
		panic(oob{})
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint64(ax+4))))
	m.StepsLeft = b - 1
	dU = Fn12346(m, l0, base.B2i32(hV != 0))
	a = m.M
	b = m.StepsLeft
	if dU == 0 {
		bC = bB | 1
		goto a1
	}
	d = bB
	c = dU
	goto a
a2:
	if guarded && uint64(ay+4) >= m.MaxMem || !guarded && uint64(ay+4)|(m.MemSize.Load()-uint64(ay+4+4)) >= 1<<48 {
		panic(oob{})
	}
	gA = int64(*(*uint32)(unsafe.Add(a, uint64(ay+4))))
	m.StepsLeft = b - 1
	dV = Fn12341(m, l0, gA)
	a = m.M
	b = m.StepsLeft
	if dV == 0 {
		bD = bC | 1
		goto a3
	}
	d = bC
	c = dV
	goto a
a4:
	*(*int32)(unsafe.Add(a, uint64(l0+48))) = bE
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint64(l0+228))) = bF
	goto a7
a8:
	aF = l0 + 728
	N = *(*int32)(unsafe.Add(a, uint64(aF)))
	if guarded && uint64(aE+4) >= m.MaxMem || !guarded && uint64(aE+4)|(m.MemSize.Load()-uint64(aE+4+1)) >= 1<<48 {
		panic(oob{})
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint64(aE+4))))
	switch h1 - 4 {
	case 0:
		goto cu
	case 1:
		goto cv
	case 2:
		goto cw
	default:
		ak = N
	}
f:
	d9 = ak & 255
	h2 = *(*int32)(unsafe.Add(a, uint64(aF)))
	bH = h2
cx:
	f7++
	if f7&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bH == d9 {
		goto cy
	}
	ea = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint64(aF))), base.Ui32(bH), base.Ui32(d9)))
	if bH != ea {
		bH = ea
		goto cx
	}
	bb = m.G0
	k = bb + -64
	m.G0 = k
	h3 = int32(*(*uint8)(unsafe.Add(a, uint64(l0+1248))))
	eb = 1
	if uint32(eb) < uint32((h3-eb)&255) {
		goto g
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint64(l0+2073))))
	if h4 != 0 {
		goto g
	}
	gD = *(*int64)(unsafe.Add(a, uint64(l0+1800)))
	if gD != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	h5 = Fn1486(m, 12092552)
	a = m.M
	b = m.StepsLeft
	if h5 != 0 {
		goto g
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[86]) {
		panic(oob{})
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if h6 != 0 {
		goto g
	}
	h7 = 1
	*(*uint8)(unsafe.Add(a, _consts[87])) = uint8(h7)
	c0 = 847055
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(k)+16)) = c0
	ec = 72
	if !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+28)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(k)+24)) = ec
	m.StepsLeft = b - 1
	Fn427(m, c0, ec, 843208, bb+-48)
	a = m.M
	b = m.StepsLeft
g:
	h8 = int32(*(*uint8)(unsafe.Add(a, uint64(l0+160))))
	if h8&1 != 0 {
		goto cz
	}
cA:
	m.G0 = k - -64
cy:
	goto a9
cv:
	d5 = 5
	d6 = *(*int32)(unsafe.Add(a, uint64(aF)))
	if d6 != 0 {
		goto cB
	}
	d7 = d5
cC:
	if d6 == 6 {
		goto cD
	}
	d8 = d7
cE:
	ak = d8
	goto f
cu:
	d1 = 4
	d2 = *(*int32)(unsafe.Add(a, uint64(aF)))
	if d2 != 0 {
		goto cF
	}
	d3 = d1
cG:
	if d2 == 6 {
		goto cH
	}
	d4 = d3
cI:
	ak = d4
	goto f
cw:
	if N&255 != 0 {
		goto cJ
	}
	dZ = 0
cK:
	if dZ != 0 {
		ak = N
		goto f
	}
	cZ = l0 + 152
	gB = *(*int64)(unsafe.Add(a, uint64(cZ)))
	if gB&16 != 0 {
		ak = N
		goto f
	}
	gC = *(*int64)(unsafe.Add(a, uint64(cZ)))
	if gC&32 == 0 {
		goto cL
	}
	d0 = N
cM:
	ak = d0
	goto f
cJ:
	dZ = base.B2i32(N&254 != 4)
	goto cK
cL:
	d0 = 6
	goto cM
cF:
	d3 = N
	goto cG
cH:
	d4 = d1
	goto cI
cB:
	d7 = N
	goto cC
cD:
	d8 = d5
	goto cE
cz:
	c1 = 0
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+64)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(k)+56)) = c1
	*(*int64)(unsafe.Add(a, uint64(k)+48)) = c1
	*(*int64)(unsafe.Add(a, uint64(k)+40)) = l0
	gE = *(*int64)(unsafe.Add(a, uint64(l0+248)))
	m.StepsLeft = b - 1
	h9 = Fn1486(m, 12092552)
	a = m.M
	b = m.StepsLeft
	if h9 != 0 {
		goto M
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[84]) {
		panic(oob{})
	}
	ia = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if ia != 0 {
		goto M
	}
	ib = 1
	*(*uint8)(unsafe.Add(a, _consts[85])) = uint8(ib)
	c2 = 843160
	*(*int64)(unsafe.Add(a, uint64(k))) = c2
	ed = 2268
	*(*int32)(unsafe.Add(a, uint64(k)+8)) = ed
	m.StepsLeft = b - 1
	Fn427(m, c2, ed, 843208, k)
	a = m.M
	b = m.StepsLeft
M:
	m.StepsLeft = b - 1
	ic = Fn971(m, gE+704, 4, bb+-24)
	a = m.M
	b = m.StepsLeft
	if ic&32768 == 0 {
		goto cN
	}
cO:
	ee = 0
	m.StepsLeft = b - 1
	Fn12507(m, l0, ee, 3264, ee, 0)
	a = m.M
	b = m.StepsLeft
	goto cA
cN:
	m.StepsLeft = b - 1
	id = Fn971(m, 12088968, 4, bb+-24)
	a = m.M
	b = m.StepsLeft
	goto cO
ba:
	bI = bG
	goto bd
bb:
	eg = 3
	goto bc
bf:
	ep = -22
	goto bi
bg:
	d = f
	c = -22
	goto a
bh:
	d = f
	c = -95
	goto a
bj:
	if guarded && uint64(u+4) >= m.MaxMem || !guarded && uint64(u+4)|(m.MemSize.Load()-uint64(u+4+4)) >= 1<<48 {
		panic(oob{})
	}
	eq = *(*int32)(unsafe.Add(a, uint64(u+4)))
	if 2147483646 < uint32(eq) {
		goto cP
	}
	if guarded && uint64(g+232) >= m.MaxMem || !guarded && uint64(g+232)|(m.MemSize.Load()-uint64(g+232+8)) >= 1<<48 {
		panic(oob{})
	}
	c6 = *(*int64)(unsafe.Add(a, uint64(g+232)))
	if c6 == 0 {
		goto cQ
	}
	if !guarded && uint64(u+8)|(m.MemSize.Load()-uint64(u+8+2)) >= 1<<48 {
		panic(oob{})
	}
	ii = int32(*(*uint16)(unsafe.Add(a, uint64(u+8))))
	if !guarded && uint64(u+12)|(m.MemSize.Load()-uint64(u+12+1)) >= 1<<48 {
		panic(oob{})
	}
	ij = int32(*(*uint8)(unsafe.Add(a, uint64(u+12))))
	m.StepsLeft = b - 1
	b8 = m.T0[c6].(func(*base.Module, int64, int32, int32, int32, int32) int32)(m, l0, eq, ii, ij, 129)
	a = m.M
	b = m.StepsLeft
	if b8 < 0 {
		d = f
		c = b8
		goto a
	}
	er = b8
	goto bk
cP:
	d = f
	c = -22
	goto a
cQ:
	d = f
	c = -95
	goto a
bl:
	if guarded && uint64(g+232) >= m.MaxMem || !guarded && uint64(g+232)|(m.MemSize.Load()-uint64(g+232+8)) >= 1<<48 {
		panic(oob{})
	}
	c7 = *(*int64)(unsafe.Add(a, uint64(g+232)))
	if c7 == 0 {
		goto cR
	}
	R = -22
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+2)) >= 1<<48 {
		panic(oob{})
	}
	ik = int32(*(*uint16)(unsafe.Add(a, uint64(h))))
	es = 4
	b9 = (ik - es) & 65535
	if uint32(b9) < uint32(es) {
		d = f
		c = R
		goto a
	}
	bc = h + 4
	if !guarded && uint64(bc)|(m.MemSize.Load()-uint64(bc+2)) >= 1<<48 {
		panic(oob{})
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint64(bc))))
	if uint32(bJ) < 4 {
		d = f
		c = R
		goto a
	}
	if uint32(b9) < uint32(bJ) {
		d = f
		c = R
		goto a
	}
	if uint32(bJ) < 20 {
		d = f
		c = R
		goto a
	}
	if !guarded && uint64(h+6)|(m.MemSize.Load()-uint64(h+6+2)) >= 1<<48 {
		panic(oob{})
	}
	il = int32(*(*uint16)(unsafe.Add(a, uint64(h+6))))
	if il&16383 != 1 {
		d = f
		c = R
		goto a
	}
	et = (bJ + 3) & 131068
	eu = b9 - et
	if eu < 4 {
		goto m
	}
	P = bc + base.I64_extend_i32_u(et)
	if guarded && uint64(P) >= m.MaxMem || !guarded && uint64(P)|(m.MemSize.Load()-uint64(P+2)) >= 1<<48 {
		panic(oob{})
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint64(P))))
	if uint32(ca) < 4 {
		goto m
	}
	if uint32(eu) < uint32(ca) {
		goto m
	}
	if !guarded && uint64(P+2)|(m.MemSize.Load()-uint64(P+2+2)) >= 1<<48 {
		panic(oob{})
	}
	im = int32(*(*uint16)(unsafe.Add(a, uint64(P+2))))
	if im&16383 != 1 {
		d = f
		c = R
		goto a
	}
	if uint32(ca) < 20 {
		goto cS
	}
	ev = -95
cT:
	d = f
	c = ev
	goto a
cR:
	d = f
	c = -95
	goto a
m:
	if !guarded && uint64(h+8)|(m.MemSize.Load()-uint64(h+8+4)) >= 1<<48 {
		panic(oob{})
	}
	ew = *(*int32)(unsafe.Add(a, uint64(h+8)))
	if 2147483646 < uint32(ew) {
		d = f
		c = R
		goto a
	}
	if !guarded && uint64(h+12)|(m.MemSize.Load()-uint64(h+12+2)) >= 1<<48 {
		panic(oob{})
	}
	in = int32(*(*uint16)(unsafe.Add(a, uint64(h+12))))
	if !guarded && uint64(h+16)|(m.MemSize.Load()-uint64(h+16+1)) >= 1<<48 {
		panic(oob{})
	}
	io = int32(*(*uint8)(unsafe.Add(a, uint64(h+16))))
	if !guarded && uint64(h+20)|(m.MemSize.Load()-uint64(h+20+2)) >= 1<<48 {
		panic(oob{})
	}
	ip = int32(*(*uint16)(unsafe.Add(a, uint64(h+20))))
	m.StepsLeft = b - 1
	cb = m.T0[c7].(func(*base.Module, int64, int32, int32, int32, int32) int32)(m, l0, ew, in, io, ip)
	a = m.M
	b = m.StepsLeft
	if cb < 0 {
		d = f
		c = cb
		goto a
	}
	ex = cb
	goto bm
cS:
	ev = -22
	goto cT
bn:
	base.MemoryFill64(m, e+168, int32(0), int64(72))
	aJ = aI + 4
	if guarded && uint64(aJ) >= m.MaxMem || !guarded && uint64(aJ)|(m.MemSize.Load()-uint64(aJ+4)) >= 1<<48 {
		panic(oob{})
	}
	ey = *(*int32)(unsafe.Add(a, uint64(aJ)))
	if 2147483646 < uint32(ey) {
		goto cU
	}
	if guarded && uint64(g+264) >= m.MaxMem || !guarded && uint64(g+264)|(m.MemSize.Load()-uint64(g+264+8)) >= 1<<48 {
		panic(oob{})
	}
	c8 = *(*int64)(unsafe.Add(a, uint64(g+264)))
	if c8 == 0 {
		goto cV
	}
	m.StepsLeft = b - 1
	ez = m.T0[c8].(func(*base.Module, int64, int32, int64) int32)(m, l0, ey, e+168)
	a = m.M
	b = m.StepsLeft
	if ez < 0 {
		d = f
		c = ez
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint64(aH)))
	if guarded && uint64(bd+240) >= m.MaxMem || !guarded && uint64(bd+240)|(m.MemSize.Load()-uint64(bd+240+8)) >= 1<<48 {
		panic(oob{})
	}
	c9 = *(*int64)(unsafe.Add(a, uint64(bd+240)))
	if c9 == 0 {
		goto cW
	}
	iq = *(*int32)(unsafe.Add(a, uint64(aJ)))
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+224)) >= 1<<48 {
		panic(oob{})
	}
	eA = *(*int32)(unsafe.Add(a, uint64(e)+220))
	if !guarded && uint64(aI+8)|(m.MemSize.Load()-uint64(aI+8+4)) >= 1<<48 {
		panic(oob{})
	}
	cc = *(*int32)(unsafe.Add(a, uint64(aI+8)))
	if cc == 0 {
		goto N
	}
	if eA <= cc {
		goto N
	}
	d = f
	c = -22
	goto a
cU:
	d = f
	c = -22
	goto a
cV:
	d = f
	c = -95
	goto a
cW:
	d = f
	c = -95
	goto a
N:
	m.StepsLeft = b - 1
	cd = m.T0[c9].(func(*base.Module, int64, int32, int32, int32) int32)(m, l0, iq, eA, cc)
	a = m.M
	b = m.StepsLeft
	if cd < 0 {
		d = f
		c = cd
		goto a
	}
	eB = cd
	goto bo
bp:
	eC = -22
	if guarded && uint64(D+4) >= m.MaxMem || !guarded && uint64(D+4)|(m.MemSize.Load()-uint64(D+4+4)) >= 1<<48 {
		panic(oob{})
	}
	eD = *(*int32)(unsafe.Add(a, uint64(D+4)))
	if 2147483646 < uint32(eD) {
		d = f
		c = eC
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint64(aH)))
	if guarded && uint64(be+240) >= m.MaxMem || !guarded && uint64(be+240)|(m.MemSize.Load()-uint64(be+240+8)) >= 1<<48 {
		panic(oob{})
	}
	da = *(*int64)(unsafe.Add(a, uint64(be+240)))
	if da == 0 {
		goto cX
	}
	if !guarded && uint64(D+12)|(m.MemSize.Load()-uint64(D+12+4)) >= 1<<48 {
		panic(oob{})
	}
	ce = *(*int32)(unsafe.Add(a, uint64(D+12)))
	eE = *(*int32)(unsafe.Add(a, uint64(D+8)))
	if ce < eE {
		goto cY
	}
	eF = 0
cZ:
	if eF != 0 {
		d = f
		c = eC
		goto a
	}
	m.StepsLeft = b - 1
	cf = m.T0[da].(func(*base.Module, int64, int32, int32, int32) int32)(m, l0, eD, eE, ce)
	a = m.M
	b = m.StepsLeft
	if cf < 0 {
		d = f
		c = cf
		goto a
	}
	eG = cf
	goto bq
cX:
	d = f
	c = -95
	goto a
cY:
	eF = ce
	goto cZ
br:
	if guarded && uint64(G+4) >= m.MaxMem || !guarded && uint64(G+4)|(m.MemSize.Load()-uint64(G+4+4)) >= 1<<48 {
		panic(oob{})
	}
	eH = *(*int32)(unsafe.Add(a, uint64(G+4)))
	if 2147483646 < uint32(eH) {
		goto c0
	}
	if guarded && uint64(g+248) >= m.MaxMem || !guarded && uint64(g+248)|(m.MemSize.Load()-uint64(g+248+8)) >= 1<<48 {
		panic(oob{})
	}
	db = *(*int64)(unsafe.Add(a, uint64(g+248)))
	if db == 0 {
		goto c1
	}
	if !guarded && uint64(G+8)|(m.MemSize.Load()-uint64(G+8+4)) >= 1<<48 {
		panic(oob{})
	}
	ir = *(*int32)(unsafe.Add(a, uint64(G+8)))
	eI = 0
	m.StepsLeft = b - 1
	cg = m.T0[db].(func(*base.Module, int64, int32, int32) int32)(m, l0, eH, base.B2i32(ir != eI))
	a = m.M
	b = m.StepsLeft
	if cg < eI {
		d = f
		c = cg
		goto a
	}
	eJ = cg
	goto bs
c0:
	d = f
	c = -22
	goto a
c1:
	d = f
	c = -95
	goto a
bt:
	if guarded && uint64(H+4) >= m.MaxMem || !guarded && uint64(H+4)|(m.MemSize.Load()-uint64(H+4+4)) >= 1<<48 {
		panic(oob{})
	}
	eK = *(*int32)(unsafe.Add(a, uint64(H+4)))
	if 2147483646 < uint32(eK) {
		goto c2
	}
	if guarded && uint64(g+272) >= m.MaxMem || !guarded && uint64(g+272)|(m.MemSize.Load()-uint64(g+272+8)) >= 1<<48 {
		panic(oob{})
	}
	dc = *(*int64)(unsafe.Add(a, uint64(g+272)))
	if dc == 0 {
		goto c3
	}
	if !guarded && uint64(H+8)|(m.MemSize.Load()-uint64(H+8+4)) >= 1<<48 {
		panic(oob{})
	}
	is = *(*int32)(unsafe.Add(a, uint64(H+8)))
	m.StepsLeft = b - 1
	ch = m.T0[dc].(func(*base.Module, int64, int32, int32) int32)(m, l0, eK, is)
	a = m.M
	b = m.StepsLeft
	if ch < 0 {
		d = f
		c = ch
		goto a
	}
	eL = ch
	goto bu
c2:
	d = f
	c = -22
	goto a
c3:
	d = f
	c = -95
	goto a
bv:
	if guarded && uint64(I+4) >= m.MaxMem || !guarded && uint64(I+4)|(m.MemSize.Load()-uint64(I+4+4)) >= 1<<48 {
		panic(oob{})
	}
	eM = *(*int32)(unsafe.Add(a, uint64(I+4)))
	if 2147483646 < uint32(eM) {
		goto c4
	}
	if guarded && uint64(g+320) >= m.MaxMem || !guarded && uint64(g+320)|(m.MemSize.Load()-uint64(g+320+8)) >= 1<<48 {
		panic(oob{})
	}
	dd = *(*int64)(unsafe.Add(a, uint64(g+320)))
	if dd == 0 {
		goto c5
	}
	if !guarded && uint64(I+8)|(m.MemSize.Load()-uint64(I+8+4)) >= 1<<48 {
		panic(oob{})
	}
	it = *(*int32)(unsafe.Add(a, uint64(I+8)))
	eN = 0
	m.StepsLeft = b - 1
	ci = m.T0[dd].(func(*base.Module, int64, int32, int32) int32)(m, l0, eM, base.B2i32(it != eN))
	a = m.M
	b = m.StepsLeft
	if ci < eN {
		d = f
		c = ci
		goto a
	}
	eO = ci
	goto bw
c4:
	d = f
	c = -22
	goto a
c5:
	d = f
	c = -95
	goto a
bx:
	if guarded && uint64(J+4) >= m.MaxMem || !guarded && uint64(J+4)|(m.MemSize.Load()-uint64(J+4+4)) >= 1<<48 {
		panic(oob{})
	}
	eP = *(*int32)(unsafe.Add(a, uint64(J+4)))
	if 2147483646 < uint32(eP) {
		goto c6
	}
	if guarded && uint64(g+256) >= m.MaxMem || !guarded && uint64(g+256)|(m.MemSize.Load()-uint64(g+256+8)) >= 1<<48 {
		panic(oob{})
	}
	de = *(*int64)(unsafe.Add(a, uint64(g+256)))
	if de == 0 {
		goto c7
	}
	if !guarded && uint64(J+8)|(m.MemSize.Load()-uint64(J+8+4)) >= 1<<48 {
		panic(oob{})
	}
	iu = *(*int32)(unsafe.Add(a, uint64(J+8)))
	eQ = 0
	m.StepsLeft = b - 1
	cj = m.T0[de].(func(*base.Module, int64, int32, int32) int32)(m, l0, eP, base.B2i32(iu != eQ))
	a = m.M
	b = m.StepsLeft
	if cj < eQ {
		d = f
		c = cj
		goto a
	}
	eR = cj
	goto by
c6:
	d = f
	c = -22
	goto a
c7:
	d = f
	c = -95
	goto a
bz:
	if guarded && uint64(K+4) >= m.MaxMem || !guarded && uint64(K+4)|(m.MemSize.Load()-uint64(K+4+4)) >= 1<<48 {
		panic(oob{})
	}
	eS = *(*int32)(unsafe.Add(a, uint64(K+4)))
	if 2147483646 < uint32(eS) {
		goto c8
	}
	eT = -95
	if guarded && uint64(g+312) >= m.MaxMem || !guarded && uint64(g+312)|(m.MemSize.Load()-uint64(g+312+8)) >= 1<<48 {
		panic(oob{})
	}
	gF = *(*int64)(unsafe.Add(a, uint64(g+312)))
	if gF == 0 {
		d = f
		c = eT
		goto a
	}
	iv = int32(*(*uint16)(unsafe.Add(a, uint64(c4))))
	if iv != 32 {
		d = f
		c = eT
		goto a
	}
	if !guarded && uint64(K+12)|(m.MemSize.Load()-uint64(K+12+8)) >= 1<<48 {
		panic(oob{})
	}
	gG = *(*int64)(unsafe.Add(a, uint64(K+12)))
	bf = *(*int64)(unsafe.Add(a, uint64(aH)))
	if guarded && uint64(bf+312) >= m.MaxMem || !guarded && uint64(bf+312)|(m.MemSize.Load()-uint64(bf+312+8)) >= 1<<48 {
		panic(oob{})
	}
	gH = *(*int64)(unsafe.Add(a, uint64(bf+312)))
	m.StepsLeft = b - 1
	iw = m.T0[gH].(func(*base.Module, int64, int32, int64, int32) int32)(m, l0, eS, gG, 10)
	a = m.M
	b = m.StepsLeft
	bK = iw
	goto z
c8:
	d = f
	c = -22
	goto a
bA:
	d = f
	c = -22
	goto a
bB:
	d = r
	c = -95
	goto a
bC:
	d = r
	c = -22
	goto a
bD:
	d = r
	c = -22
	goto a
bE:
	d = r
	c = -95
	goto a
bF:
	y = 3
	goto d
bH:
	y = 3
	goto d
bI:
	y = 3
	goto d
bJ:
	d = al
	c = -22
	goto a
bK:
	d = al
	c = -22
	goto a
bL:
	d = al
	c = -95
	goto a
bM:
	F = 0
	*(*int64)(unsafe.Add(a, uint64(e)+72)) = F
	*(*int64)(unsafe.Add(a, uint64(e)+64)) = F
	*(*int64)(unsafe.Add(a, uint64(e)+56)) = F
	*(*int64)(unsafe.Add(a, uint64(e)+48)) = F
	*(*int64)(unsafe.Add(a, uint64(e)+40)) = F
	*(*int64)(unsafe.Add(a, uint64(e)+32)) = F
	*(*int64)(unsafe.Add(a, uint64(e)+24)) = F
	*(*int64)(unsafe.Add(a, uint64(e)+16)) = F
	if guarded && uint64(X) >= m.MaxMem || !guarded && uint64(X)|(m.MemSize.Load()-uint64(X+2)) >= 1<<48 {
		panic(oob{})
	}
	iH = int32(*(*uint16)(unsafe.Add(a, uint64(X))))
	fg = 0
	m.StepsLeft = b - 1
	fh = Fn8906(m, X+4, (iH-4)&65535, 7, 856016, fg, F, e+16, fg)
	a = m.M
	b = m.StepsLeft
	if fh < 0 {
		d = y
		c = fh
		goto a
	}
	if guarded && uint64(q+288) >= m.MaxMem || !guarded && uint64(q+288)|(m.MemSize.Load()-uint64(q+288+8)) >= 1<<48 {
		panic(oob{})
	}
	df = *(*int64)(unsafe.Add(a, uint64(q+288)))
	if df == 0 {
		goto c9
	}
	m.StepsLeft = b - 1
	fi = m.T0[df].(func(*base.Module, int64, int32, int64) int32)(m, l0, -1, e+16)
	a = m.M
	b = m.StepsLeft
	if fi < 0 {
		d = y
		c = fi
		goto a
	}
	bM = 3
	goto bN
c9:
	d = y
	c = -95
	goto a
bQ:
	d = am
	c = -97
	goto a
A:
	m.G2 = fm
	goto bR
bS:
	d = am
	c = -97
	goto a
C:
	m.G2 = fp
	goto bT
bU:
	gV = m.G0
	x = gV - 32
	m.G0 = x
	iQ = int32(*(*uint8)(unsafe.Add(a, uint64(l0+1867))))
	if iQ&2 == 0 {
		goto da
	}
	bn = 0
	if guarded && uint64(x) >= m.MaxMem || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(x)+16)) = bn
	*(*int64)(unsafe.Add(a, uint64(x)+8)) = bn
	*(*int64)(unsafe.Add(a, uint64(x))) = bn
	if Q != bn {
		goto db
	}
dc:
	if Z != 0 {
		goto dd
	}
de:
	B = 0
c:
	m.G0 = x + 32
	if B != 0 {
		d = an
		c = B
		goto a
	}
	C = 3
	goto bV
da:
	fs = -95
	if l3 == 0 {
		B = fs
		goto c
	}
	if guarded && uint64(l3) >= m.MaxMem || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 856144
	B = fs
	goto c
db:
	if guarded && uint64(Q) >= m.MaxMem || !guarded && uint64(Q)|(m.MemSize.Load()-uint64(Q+2)) >= 1<<48 {
		panic(oob{})
	}
	iR = int32(*(*uint16)(unsafe.Add(a, uint64(Q))))
	ft = 0
	m.StepsLeft = b - 1
	fu = Fn8906(m, Q+4, (iR-4)&65535, 2, 856272, ft, 0, x, ft)
	a = m.M
	b = m.StepsLeft
	if fu < 0 {
		B = fu
		goto c
	}
	aQ = *(*int64)(unsafe.Add(a, uint64(x)+16))
	if aQ == 0 {
		goto df
	}
	if guarded && uint64(aQ+4) >= m.MaxMem || !guarded && uint64(aQ+4)|(m.MemSize.Load()-uint64(aQ+4+4)) >= 1<<48 {
		panic(oob{})
	}
	fw = *(*int32)(unsafe.Add(a, uint64(aQ+4)))
	aR = *(*int64)(unsafe.Add(a, uint64(x)+8))
	if aR != 0 {
		goto dg
	}
	bW = 0
dh:
	if bW == 0 {
		goto di
	}
	iS = *(*int32)(unsafe.Add(a, uint64(l0+1204)))
	bO = iS
	di = 0
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = bW & 4294967295 & (int64(-1) << (uint(di) % 64))
	if aa == 0 {
		ct = bO
		goto O
	}
	iT = base.B2i32(aa&65535 == 0)
	if aa&65535 == 0 {
		goto dk
	}
	ab = aa
dl:
	iU = base.B2i32(ab&255 == 0)
	if ab&255 == 0 {
		goto dm
	}
	ac = ab
dn:
	iV = base.B2i32(ac&15 == 0)
	if ac&15 == 0 {
		goto do
	}
	ad = ac
dp:
	iW = base.B2i32(ad&3 == 0)
	if ad&3 == 0 {
		goto dq
	}
	dj = ad
dr:
	if aa&65535 == 0 {
		goto ds
	}
	co = 0
dt:
	if ab&255 == 0 {
		goto du
	}
	cp = co
dv:
	if ac&15 == 0 {
		goto dw
	}
	cq = cp
dx:
	if ad&3 == 0 {
		goto dy
	}
	fx = cq
dz:
	cr = (base.I32_wrap_i64(dj)^-1)&1 + fx
	dk = base.I64_extend_i32_u(cr)
	fy = base.I32_wrap_i64(int64(1) << (uint(dk) % 64))
	if int32(uint32(fw)>>(uint(cr)%32))&1 != 0 {
		goto dA
	}
	cs = bO & (fy ^ -1)
dB:
	if uint32(cr) < 31 {
		bO = cs
		di = dk + 1
		goto dj
	}
	ct = cs
O:
	*(*int32)(unsafe.Add(a, uint64(l0+1204))) = ct
	goto dc
df:
	fv = -22
	if l3 == 0 {
		B = fv
		goto c
	}
	if guarded && uint64(l3) >= m.MaxMem || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 856192
	B = fv
	goto c
dg:
	if guarded && uint64(aR+4) >= m.MaxMem || !guarded && uint64(aR+4)|(m.MemSize.Load()-uint64(aR+4+4)) >= 1<<48 {
		panic(oob{})
	}
	gW = int64(*(*uint32)(unsafe.Add(a, uint64(aR+4))))
	bW = gW
	goto dh
di:
	ct = fw
	goto O
dk:
	ab = int64(uint64(aa) >> 16)
	goto dl
dm:
	ac = int64(uint64(ab) >> 8)
	goto dn
do:
	ad = int64(uint64(ac) >> 4)
	goto dp
dq:
	dj = int64(uint64(ad) >> 2)
	goto dr
ds:
	co = 16
	goto dt
du:
	cp = co | 8
	goto dv
dw:
	cq = cp | 4
	goto dx
dy:
	fx = cq | 2
	goto dz
dA:
	cs = bO | fy
	goto dB
dd:
	if guarded && uint64(Z+4) >= m.MaxMem || !guarded && uint64(Z+4)|(m.MemSize.Load()-uint64(Z+4+1)) >= 1<<48 {
		panic(oob{})
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint64(Z+4))))
	if fz != 0 {
		goto P
	}
	iX = *(*int32)(unsafe.Add(a, uint64(l0+1204)))
	if iX == 0 {
		goto P
	}
	fA = -16
	if l3 == 0 {
		B = fA
		goto c
	}
	if guarded && uint64(l3) >= m.MaxMem || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 856224
	B = fA
	goto c
P:
	m.StepsLeft = b - 1
	fB = Fn12350(m, l0, base.B2i32(fz != 0))
	a = m.M
	b = m.StepsLeft
	if fB != 0 {
		B = fB
		goto c
	}
	goto de
bW:
	d = C
	c = 0
	goto a
bX:
	d = C
	c = -22
	goto a
dC:
	aT = *(*int64)(unsafe.Add(a, uint64(e)+80))
	if aT == 0 {
		goto dD
	}
	if guarded && uint64(aT+4) >= m.MaxMem || !guarded && uint64(aT+4)|(m.MemSize.Load()-uint64(aT+4+4)) >= 1<<48 {
		panic(oob{})
	}
	iZ = *(*int32)(unsafe.Add(a, uint64(aT+4)))
	af = bX
	O = a6
	cv = iZ
	goto D
bY:
	if guarded && uint64(aS+4) >= m.MaxMem || !guarded && uint64(aS+4)|(m.MemSize.Load()-uint64(aS+4+4)) >= 1<<48 {
		panic(oob{})
	}
	a6 = *(*int32)(unsafe.Add(a, uint64(aS+4)))
	if 31 < uint32(a6) {
		goto dE
	}
	fC = a6 & 14
	fD = fC - int32(uint32(fC)>>1)&1431655765
	fE = 858993459
	fF = int32(uint32(fD)>>2)&fE + fD&fE
	fG = (int32(uint32(fF)>>4) + fF) & 252645135
	fH = int32(uint32(fG)>>8) + fG
	if 1 < uint32((int32(uint32(fH)>>16)+fH)&63) {
		goto dF
	}
	bX = *(*int64)(unsafe.Add(a, uint64(e)+24))
	if bX == 0 {
		d = C
		c = bP
		goto a
	}
	if 16 <= uint32(a6) {
		goto dC
	}
	af = bX
	O = a6
	cv = -1
	goto D
dE:
	d = C
	c = -22
	goto a
dF:
	d = C
	c = -22
	goto a
dD:
	d = C
	c = -22
	goto a
bZ:
	fR = -22
	if l3 == 0 {
		p = fR
		goto b
	}
	if guarded && uint64(l3) >= m.MaxMem || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 848368
	p = fR
	goto b
G:
	if O&8 != 0 {
		ao = 2
		goto n
	}
	if O&4 != 0 {
		ao = 1
		goto n
	}
	if O&2 != 0 {
		ao = 0
		goto n
	}
	bo = *(*int64)(unsafe.Add(a, uint64(l0+8)))
	if guarded && uint64(bo+592) >= m.MaxMem || !guarded && uint64(bo+592)|(m.MemSize.Load()-uint64(bo+592+8)) >= 1<<48 {
		panic(oob{})
	}
	g8 = *(*int64)(unsafe.Add(a, uint64(bo+592)))
	ao = base.B2i32(g8 != 0)
n:
	aU = base.I64_extend_i32_u(ao)
	if guarded && uint64(l0+aU<<4+1936) >= m.MaxMem || !guarded && uint64(l0+aU<<4+1936)|(m.MemSize.Load()-uint64(l0+aU<<4+1936+8)) >= 1<<48 {
		panic(oob{})
	}
	g9 = *(*int64)(unsafe.Add(a, uint64(l0+aU<<4+1936)))
	if g9 != 0 {
		goto dG
	}
	bY = l0 + 392
	ag = *(*int64)(unsafe.Add(a, uint64(bY)))
	if ag == bY {
		goto k
	}
	if guarded && uint64(ag-24) >= m.MaxMem || !guarded && uint64(ag-24)|(m.MemSize.Load()-uint64(ag-24+8)) >= 1<<48 {
		panic(oob{})
	}
	dp = *(*int64)(unsafe.Add(a, uint64(ag-24)))
	if dp == 0 {
		goto k
	}
	j = dp
	aV = ag
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(j+1928) >= m.MaxMem || !guarded && uint64(j+1928)|(m.MemSize.Load()-uint64(j+1928+8)) >= 1<<48 {
		panic(oob{})
	}
	ha = *(*int64)(unsafe.Add(a, uint64(j+1928)))
	if ha != 0 {
		goto Q
	}
	if !guarded && uint64(j+1936)|(m.MemSize.Load()-uint64(j+1936+8)) >= 1<<48 {
		panic(oob{})
	}
	hb = *(*int64)(unsafe.Add(a, uint64(j+1936)))
	if hb != 0 {
		goto Q
	}
	fV = 0
dI:
	if !guarded && uint64(j+1944)|(m.MemSize.Load()-uint64(j+1944+8)) >= 1<<48 {
		panic(oob{})
	}
	hc = *(*int64)(unsafe.Add(a, uint64(j+1944)))
	if hc == 0 {
		goto dJ
	}
dK:
	fW = 1
dL:
	if !guarded && uint64(j+1960)|(m.MemSize.Load()-uint64(j+1960+8)) >= 1<<48 {
		panic(oob{})
	}
	he = *(*int64)(unsafe.Add(a, uint64(j+1960)))
	if he != 0 {
		goto R
	}
	if fW != 0 {
		goto R
	}
	if !guarded && uint64(j+1968)|(m.MemSize.Load()-uint64(j+1968+8)) >= 1<<48 {
		panic(oob{})
	}
	hf = *(*int64)(unsafe.Add(a, uint64(j+1968)))
	if hf == 0 {
		goto dM
	}
R:
	fX = -17
	if l3 == 0 {
		p = fX
		goto b
	}
	if guarded && uint64(l3) >= m.MaxMem || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 848528
	p = fX
	goto b
H:
	cx = 1
	goto b0
b1:
	g5 = *(*int64)(unsafe.Add(a, uint64(l0+1952)))
	if g5 == 0 {
		cy = cx
		goto b3
	}
	goto b2
b4:
	g7 = *(*int64)(unsafe.Add(a, uint64(l0+1968)))
	if g7 == 0 {
		fS = cy
		goto b6
	}
	goto b5
dG:
	fU = -16
	if l3 == 0 {
		p = fU
		goto b
	}
	if guarded && uint64(l3) >= m.MaxMem || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 848480
	p = fU
	goto b
k:
	bp = l0 + aU<<4
	aW = bp + 1928
	if guarded && uint64(aW) >= m.MaxMem || !guarded && uint64(aW)|(m.MemSize.Load()-uint64(aW+8)) >= 1<<48 {
		panic(oob{})
	}
	dr = *(*int64)(unsafe.Add(a, uint64(aW)))
	if O&16 == 0 {
		goto S
	}
	if dr == 0 {
		goto S
	}
	fY = -17
	if l3 == 0 {
		p = fY
		goto b
	}
	if guarded && uint64(l3) >= m.MaxMem || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 848592
	p = fY
	goto b
Q:
	fV = 1
	goto dI
dJ:
	if !guarded && uint64(j+1952)|(m.MemSize.Load()-uint64(j+1952+8)) >= 1<<48 {
		panic(oob{})
	}
	hd = *(*int64)(unsafe.Add(a, uint64(j+1952)))
	if hd == 0 {
		fW = fV
		goto dL
	}
	goto dK
dM:
	if guarded && uint64(aV) >= m.MaxMem || !guarded && uint64(aV)|(m.MemSize.Load()-uint64(aV+8)) >= 1<<48 {
		panic(oob{})
	}
	ah = *(*int64)(unsafe.Add(a, uint64(aV)))
	if ah == bY {
		goto k
	}
	if guarded && uint64(ah-24) >= m.MaxMem || !guarded && uint64(ah-24)|(m.MemSize.Load()-uint64(ah-24+8)) >= 1<<48 {
		panic(oob{})
	}
	dq = *(*int64)(unsafe.Add(a, uint64(ah-24)))
	if dq != 0 {
		j = dq
		aV = ah
		goto dH
	}
	goto k
S:
	if dr != 0 {
		goto dN
	}
dO:
	du = 0
	*(*int64)(unsafe.Add(a, uint64(aW))) = du
	if !guarded && uint64(bp+1936)|(m.MemSize.Load()-uint64(bp+1936+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bp+1936))) = du
	p = 0
	goto b
dN:
	if ao == 0 {
		goto dP
	}
	bq = *(*int64)(unsafe.Add(a, uint64(l0+8)))
	if guarded && uint64(bq+592) >= m.MaxMem || !guarded && uint64(bq+592)|(m.MemSize.Load()-uint64(bq+592+8)) >= 1<<48 {
		panic(oob{})
	}
	ds = *(*int64)(unsafe.Add(a, uint64(bq+592)))
	if ds != 0 {
		dt = ds
		goto T
	}
	if l3 == 0 {
		p = cw
		goto b
	}
	if guarded && uint64(l3) >= m.MaxMem || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 848640
	p = cw
	goto b
T:
	m.StepsLeft = b - 1
	fZ = Fn12353(m, l0, ao, dt, l3, O)
	a = m.M
	b = m.StepsLeft
	if fZ != 0 {
		p = fZ
		goto b
	}
	goto dO
dP:
	dt = 6178
	goto T
b7:
	f0 = C
	goto b8
aB:
	br = m.G0
	n = br + -64
	m.G0 = n
	i5 = int32(*(*uint8)(unsafe.Add(a, uint64(l0+1248))))
	f1 = 1
	if uint32(f1) < uint32((i5-f1)&255) {
		goto h
	}
	i6 = int32(*(*uint8)(unsafe.Add(a, uint64(l0+2073))))
	if i6 != 0 {
		goto h
	}
	hg = *(*int64)(unsafe.Add(a, uint64(l0+1800)))
	if hg != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	i7 = Fn1486(m, 12092552)
	a = m.M
	b = m.StepsLeft
	if i7 != 0 {
		goto h
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[86]) {
		panic(oob{})
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if i8 != 0 {
		goto h
	}
	i9 = 1
	*(*uint8)(unsafe.Add(a, _consts[87])) = uint8(i9)
	dv = 847055
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(n)+16)) = dv
	f2 = 72
	if !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+28)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(n)+24)) = f2
	m.StepsLeft = b - 1
	Fn427(m, dv, f2, 843208, br+-48)
	a = m.M
	b = m.StepsLeft
h:
	ja = int32(*(*uint8)(unsafe.Add(a, uint64(l0+160))))
	if ja&1 != 0 {
		goto dQ
	}
dR:
	m.G0 = n - -64
	goto aC
dQ:
	dw = 0
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+64)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(n)+56)) = dw
	*(*int64)(unsafe.Add(a, uint64(n)+48)) = dw
	*(*int64)(unsafe.Add(a, uint64(n)+40)) = l0
	hh = *(*int64)(unsafe.Add(a, uint64(l0+248)))
	m.StepsLeft = b - 1
	jb = Fn1486(m, 12092552)
	a = m.M
	b = m.StepsLeft
	if jb != 0 {
		goto U
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[84]) {
		panic(oob{})
	}
	jc = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if jc != 0 {
		goto U
	}
	jd = 1
	*(*uint8)(unsafe.Add(a, _consts[85])) = uint8(jd)
	dx = 843160
	*(*int64)(unsafe.Add(a, uint64(n))) = dx
	f3 = 2268
	*(*int32)(unsafe.Add(a, uint64(n)+8)) = f3
	m.StepsLeft = b - 1
	Fn427(m, dx, f3, 843208, n)
	a = m.M
	b = m.StepsLeft
U:
	m.StepsLeft = b - 1
	je = Fn971(m, hh+704, 4, br+-24)
	a = m.M
	b = m.StepsLeft
	if je&32768 == 0 {
		goto dS
	}
dT:
	f4 = 0
	m.StepsLeft = b - 1
	Fn12507(m, l0, f4, 3264, f4, 0)
	a = m.M
	b = m.StepsLeft
	goto dR
dS:
	m.StepsLeft = b - 1
	jf = Fn971(m, 12088968, 4, br+-24)
	a = m.M
	b = m.StepsLeft
	goto dT
e:
	m.StepsLeft = b - 1
	Fn1537(m, 12093724)
	a = m.M
	b = m.StepsLeft
	goto aD
t:
	m.G2 = f5
	goto e
aE:
	m.StepsLeft = b - 1
	Fn12410(m, l0)
	a = m.M
	b = m.StepsLeft
	goto aF
aG:
	hn = *(*int64)(unsafe.Add(a, uint64(l0+1800)))
	if hn == 0 {
		bQ = c
		goto l
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn1492(m, bv)
	a = m.M
	b = m.StepsLeft
	goto aJ
}
func Fn14051(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, ha, hb, hc, hd, he, hf, dA, hg, hh, hi, hj, hk, hl, hm int32
	var hn, ho, hp, hq, hr, dB, dC, hs, dD, dE, aF, ht, hu, hv, dF, hw int32
	var hx, hy, hz, hA, hB, dG, dH, dI, hC, hD, hE, hF, dJ, dK, hG, dL int32
	var dM, hH, dN, dO, hI, hJ, hK, hL, hM, dP, cG, dQ, dR, hN, hO, hP int32
	var hQ, hR, hS, dS, cH, dT, hT, cI, dU, dV, dW, hU, dX, hV, Y, hW int32
	var hX, dY, hY, dZ, hZ, cJ, h0, h1, h2, h3, cK, cL, d0, d1, h4, cM int32
	var d2, cN, d3, d4, d5, h5, h6, h7, h8, h9, d6, al, d7, am, d8, d9 int32
	var an, ia, aG, ea, ib, ic, id, R, ie, ig, ih, ii, ij, ik, il, im int32
	var in, io, ip, eb, iq, cO, ec, ao, ir, ed, is, ee, it, ef, iu, eg int32
	var iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, cP, iG, iH, iI, iJ int32
	var cQ, iK, iL, iM, cR, eh, aH, ei, ej, aI, iN, ek, iO, iP, iQ, iR int32
	var iS, el, iT, iU, iV, em, cS, iW, en, iX, iY, eo, iZ, i0, ep, eq int32
	var i1, i2, i3, i4, bE, aJ, i5, i6, i7, i8, i9, er, ja, jb, jc, es int32
	var cT, jd, et, je, jf, eu, jg, jh, ev, ew, ji, jj, jk, jl, bF, aK int32
	var ex, ey, jm, ez, jn, eA, jo, jp, eB, jq, bG, jr, aL, eC, js, aM int32
	var aN, aO, jt, ju, S, jv, eD, jw, jx, eE, Z, jy, jz, jA, eF, jB int32
	var eG, jC, jD, jE, jF, cU, eH, cV, ap, jG, jH, jI, jJ, eI, aa, jK int32
	var jL, jM, eJ, jN, eK, jO, jP, jQ, jR, cW, eL, bH, aP, eM, eN, jS int32
	var eO, aQ, jT, cX, bI, eP, aR, aS, jU, jV, eQ, jW, jX, jY, eR, cY int32
	var jZ, eS, j0, j1, eT, j2, j3, eU, eV, j4, j5, j6, j7, bJ, aq, bK int32
	var eW, j8, cZ, eX, c0, c1, c2, c3, eY, eZ, e0, j9, ka, kb, e1, kc int32
	var e2, kd, ke, e3, kf, e4, kg, kh, e5, ki, e6, kj, e7, e8, kk, e9 int32
	var d int32
	var kl, c, ab, ar, fa, c4, fb, fc, aT, fd, c5, fe, c6, ff, fg, aU int64
	var fh, aV, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz int64
	var kA, kB, kC, kD, kE, kF, kG, q, fi, aW, z, c7, fj, bL, y, fk int64
	var as, c8, aX, fl, aY, aZ, kH, bM, c9, I, a0, a1, a2, da, a3, a4 int64
	var db, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, fm, fn, bN, kS, kT int64
	var fo, a5, kU, a6, bO, kV, kW, fp, a7, kX, a8, kY, kZ, k0, k1, k2 int64
	var k3, k4, T, fq, fr, bP, k5, fs, bQ, ft, t, a9, fu, bR, k6, k7 int64
	var fv, k8, at, au, av, fw, ba, k9, la, bb, bc, lb, lc, ld, fx, le int64
	var lf, fy, bS, lg, fz, bd, lh, li, fA, lj, ac, l, fB, fC, ad, fD int64
	var lk, w, ll, lm, bT, U, ln, bU, be, bV, lo, lp, lq, fE, bW, lr int64
	var bX, ls, bY, bZ, fF, fG, A, fH, fI, b0, b1, lt, lu, bf, b2, J int64
	var b3, b4, lv, lw, bg, b5, ae, lx, fJ, dc, fK, fL, bh, fM, aw, ly int64
	var fN, dd, fO, fP, bi, fQ, ax, b6, fR, fS, fT, bj, fU, lz, fV, af int64
	var lA, fW, de, fX, fY, bk, fZ, ay, lB, f0, df, f1, f2, bl, f3, lC int64
	var lD, f4, B, V, dg, f5, f6, f7, az, f8, dh, di, H, ag, lE, f9 int64
	var dj, ga, gb, bm, gc, lF, b7, lG, b8, ah, lH, lI, lJ, gd, lK, n int64
	var dk, ge, dl, gf, gg, bn, gh, lL, K, gi, gj, lM, b9, gk, bo, dm int64
	var h, dn, gl, ca, cb, D, lN, lO, gm, lP, lQ, gn, lR, o, do, gp int64
	var dp, gq, gr, bp, gs, gt, lS, L, gu, gv, lT, cc, gw, bq, dq, i int64
	var dr, gx, cd, ce, E, lU, lV, gy, lW, lX, lY, e, gz, br, aA, cf int64
	var lZ, cg, ai, l4, gA, ds, gB, gC, bs, gD, gE, dt, gF, gG, bt, gH int64
	var gI, ch, l5, ci, aj, l6, l7, l8, gJ, cj, u, du, dv, P, gK, gL int64
	var aB, gM, ck, r, bu, aC, W, gN, cl, gO, l9, ma, gP, cm, dw, F int64
	var p, gQ, gR, gS, aD, gT, dx, cn, s, bv, aE, X, gU, co, gV, gW int64
	var gX, cp, mb, mc, gY, bw, md, bx, gZ, me, N, g0, g1, mf, cq, g2 int64
	var by, dy, j, dz, g3, cr, cs, G, mg, mh, g4, Q, mi, k, mj, bz int64
	var O, ct, mk, v, g5, cu, ml, x, cv, cw, mm, mn, bA, cx, cy, cz int64
	var g6, g7, C, g8, g9, cA, cB, mo, mp, bB, cC, ak, bC, cD, cE, mq int64
	var mr, bD, cF int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hx, h1, h2, h3, im, i3, i4, jk, jl, j6, j7, km, kn, ko, kp, kq
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, kH
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kY, kZ, k0, k1, k2, k3
	_, _ = lr, ls
	f = l3
	g = 0
	kl = m.G0
	c = kl - 144
	m.G0 = c
	if guarded && uint64(l0+48) >= m.MaxMem || !guarded && uint64(l0+48)|(m.MemSize.Load()-uint64(l0+48+8)) >= 1<<48 {
		panic(oob{})
	}
	ab = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+144)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+140)) = g
	if 51 < uint32(l1) {
		goto P
	}
	if int64(1)<<(uint(base.I64_extend_i32_u(l1))%64)&3940675577757166 == 0 {
		goto P
	}
	if 4 <= uint32(f) {
		goto aE
	}
	if f == 0 {
		goto s
	}
	hc = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+128)) = uint8(hc)
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+8)) >= 1<<48 {
		panic(oob{})
	}
	c5 = *(*int64)(unsafe.Add(a, uint64(l2)))
	if !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+9)) >= 1<<48 {
		panic(oob{})
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+8)))
	if hd&1 != 0 {
		goto aF
	}
	fe = c + 128
	c6 = 1
	if 281474976710655 < uint64(c5) {
		aU = c6
		goto aG
	}
	ff = 0
	m.StepsLeft = b - 1
	fg = Fn355(m, fe, c5, c6)
	a = m.M
	b = m.StepsLeft
	if fg == ff {
		fh = ff
		goto aH
	}
	aU = fg
aG:
	if aU != 0 {
		goto aI
	}
aJ:
	fh = aU
aH:
	if base.I32_wrap_i64(fh) != 0 {
		goto t
	}
	aV = c + 128
aK:
	if guarded && uint64(aV) >= m.MaxMem || !guarded && uint64(aV)|(m.MemSize.Load()-uint64(aV+1)) >= 1<<48 {
		panic(oob{})
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint64(aV))))
	*(*int32)(unsafe.Add(a, uint64(c)+140)) = he
s:
	switch l1 - 1 {
	case 0:
		goto aL
	case 1:
		goto aM
	case 2:
		goto aN
	default:
	case 4:
		goto aO
	case 5:
		goto aP
	case 6:
		goto aQ
	case 7:
		goto aR
	case 9:
		goto aS
	case 10:
		goto aT
	case 11:
		goto aU
	case 12:
		goto aV
	case 14:
		goto aW
	case 17:
		goto aX
	case 18:
		goto aY
	case 19:
		goto aZ
	case 20:
		goto a0
	case 21:
		goto a1
	case 23:
		goto a2
	case 24:
		goto a3
	case 25:
		goto a4
	case 32:
		goto a5
	case 33:
		goto a6
	case 48:
		goto a7
	case 50:
		goto a8
	}
P:
	d5 = l1 - 35
	if uint32(d5) <= 13 {
		goto a9
	}
ba:
	fy = 0
	bS = l0 + 272
	if !guarded && uint64(bS)|(m.MemSize.Load()-uint64(bS+8)) >= 1<<48 {
		panic(oob{})
	}
	lg = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(bS))), base.Ui64(fy), base.Ui64(int64(1))))
	if lg != fy {
		goto bb
	}
bc:
	switch l1 - 4 {
	case 0:
		goto bd
	default:
	case 12, 13:
		goto be
	case 19:
		goto bf
	case 28:
		goto bg
	case 31, 32:
		goto bh
	case 33, 34, 35, 36:
		goto bi
	case 37:
		goto bj
	case 38, 41:
		goto bk
	case 39, 40, 42, 43:
		goto bl
	case 44:
		goto bm
	case 46:
		goto bn
	}
	m.StepsLeft = b - 1
	Fn11975(m, l0)
	a = m.M
	b = m.StepsLeft
	eP = -92
	if 13 < uint32(d5) {
		d = eP
		goto a
	}
	m.StepsLeft = b - 1
	Fn12360(m)
	a = m.M
	b = m.StepsLeft
	d = eP
a:
	m.G0 = c + 144
	m.StepsLeft = b
	return d
t:
	d = -14
	goto a
d:
	aq = *(*int32)(unsafe.Add(a, uint64(c)+136))
	if aq == 0 {
		goto bo
	}
	cy = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if guarded && uint64(cy+680) >= m.MaxMem || !guarded && uint64(cy+680)|(m.MemSize.Load()-uint64(cy+680+8)) >= 1<<48 {
		panic(oob{})
	}
	cz = *(*int64)(unsafe.Add(a, uint64(cy+680)))
	if guarded && uint64(cz+base.I64_extend_i32_u(aq&255)<<3) >= m.MaxMem || !guarded && uint64(cz+base.I64_extend_i32_u(aq&255)<<3)|(m.MemSize.Load()-uint64(cz+base.I64_extend_i32_u(aq&255)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	g6 = *(*int64)(unsafe.Add(a, uint64(cz+base.I64_extend_i32_u(aq&255)<<3)))
	if g6 == 0 {
		goto bp
	}
	g7 = g6 - 1104
	if g7 == 0 {
		goto bq
	}
	C = g7
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(C+208) >= m.MaxMem || !guarded && uint64(C+208)|(m.MemSize.Load()-uint64(C+208+4)) >= 1<<48 {
		panic(oob{})
	}
	ke = *(*int32)(unsafe.Add(a, uint64(C+208)))
	if ke == aq {
		goto bs
	}
	if !guarded && uint64(C+1104)|(m.MemSize.Load()-uint64(C+1104+8)) >= 1<<48 {
		panic(oob{})
	}
	g8 = *(*int64)(unsafe.Add(a, uint64(C+1104)))
	if g8 == 0 {
		goto bt
	}
	g9 = g8 - 1104
	if g9 != 0 {
		C = g9
		goto br
	}
	ak = 0
e:
	if ak != 0 {
		bC = ak
		goto Q
	}
	m.StepsLeft = b - 1
	Fn11975(m, l0)
	a = m.M
	b = m.StepsLeft
	d = -99
	goto a
j:
	if l1 == 35 {
		goto bu
	}
	gZ = c + 128
	me = m.G0
	N = me - 16
	m.G0 = N
	g0 = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	eQ = *(*int32)(unsafe.Add(a, uint64(gZ)))
	m.StepsLeft = b - 1
	jW = Fn1486(m, 12092552)
	a = m.M
	b = m.StepsLeft
	if jW != 0 {
		goto R
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[88]) {
		panic(oob{})
	}
	jX = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if jX != 0 {
		goto R
	}
	jY = 1
	*(*uint8)(unsafe.Add(a, _consts[89])) = uint8(jY)
	g1 = 948528
	if guarded && uint64(N) >= m.MaxMem || !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(N))) = g1
	eR = 2446
	if !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(N)+8)) = eR
	m.StepsLeft = b - 1
	Fn427(m, g1, eR, 948544, N)
	a = m.M
	b = m.StepsLeft
R:
	m.StepsLeft = b - 1
	mf = Fn14575(m, g0, gZ)
	a = m.M
	b = m.StepsLeft
	cY = *(*int32)(unsafe.Add(a, uint64(c+136)))
	if cY != 0 {
		goto S
	}
	jZ = *(*int32)(unsafe.Add(a, uint64(c+132)))
	if jZ != 0 {
		goto S
	}
	if mf == 0 {
		bJ = -19
		goto u
	}
S:
	eS = -99
	cq = l0 + 776
	if !guarded && uint64(cq)|(m.MemSize.Load()-uint64(cq+8)) >= 1<<48 {
		panic(oob{})
	}
	g2 = *(*int64)(unsafe.Add(a, uint64(cq)))
	if g2 == 0 {
		bJ = eS
		goto u
	}
	dy = cq
	dz = g2
	by = dy
	j = dz
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(j+8) >= m.MaxMem || !guarded && uint64(j+8)|(m.MemSize.Load()-uint64(j+8+4)) >= 1<<48 {
		panic(oob{})
	}
	j0 = *(*int32)(unsafe.Add(a, uint64(j+8)))
	if j0 != eQ {
		goto v
	}
	if cY != 0 {
		goto bw
	}
	eT = *(*int32)(unsafe.Add(a, uint64(c+132)))
	if eT == 0 {
		goto T
	}
	if !guarded && uint64(j+12)|(m.MemSize.Load()-uint64(j+12+4)) >= 1<<48 {
		panic(oob{})
	}
	j2 = *(*int32)(unsafe.Add(a, uint64(j+12)))
	if eT != j2 {
		goto v
	}
T:
	g3 = j + 8
	if !guarded && uint64(j+16)|(m.MemSize.Load()-uint64(j+16+4)) >= 1<<48 {
		panic(oob{})
	}
	j3 = *(*int32)(unsafe.Add(a, uint64(j+16)))
	m.StepsLeft = b - 1
	cr = Fn14475(m, g0, j3)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(j+20)|(m.MemSize.Load()-uint64(j+20+4)) >= 1<<48 {
		panic(oob{})
	}
	eU = *(*int32)(unsafe.Add(a, uint64(j+20)))
	cs = j + 24
	if !guarded && uint64(cs)|(m.MemSize.Load()-uint64(cs+8)) >= 1<<48 {
		panic(oob{})
	}
	G = *(*int64)(unsafe.Add(a, uint64(cs)))
	if G == 0 {
		goto bx
	}
	if guarded && uint64(G+4) >= m.MaxMem || !guarded && uint64(G+4)|(m.MemSize.Load()-uint64(G+4+4)) >= 1<<48 {
		panic(oob{})
	}
	j4 = *(*int32)(unsafe.Add(a, uint64(G+4)))
	m.StepsLeft = b - 1
	Fn14578(m, cr, g3, eU, j4, G+24, 0)
	a = m.M
	b = m.StepsLeft
	mg = 0
	*(*int64)(unsafe.Add(a, uint64(cs))) = mg
	if guarded && uint64(G) >= m.MaxMem || !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+4)) >= 1<<48 {
		panic(oob{})
	}
	j5 = *(*int32)(unsafe.Add(a, uint64(G)))
	j6 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(l0+320))), base.Ui32(j5<<2+24)))
	m.StepsLeft = b - 1
	Fn3108(m, G+8, G)
	a = m.M
	b = m.StepsLeft
by:
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	mh = *(*int64)(unsafe.Add(a, uint64(j)))
	if guarded && uint64(by) >= m.MaxMem || !guarded && uint64(by)|(m.MemSize.Load()-uint64(by+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(by))) = mh
	if cr != 0 {
		goto bz
	}
bA:
	j7 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(l0+320))), base.Ui32(int32(48))))
	m.StepsLeft = b - 1
	Fn3108(m, j+32, j)
	a = m.M
	b = m.StepsLeft
	bJ = 0
u:
	m.G0 = N + 16
	m.StepsLeft = b - 1
	Fn11975(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12360(m)
	a = m.M
	b = m.StepsLeft
	d = bJ
	goto a
f:
	m.StepsLeft = b - 1
	jU = Fn14579(m, aS, aR, l0, c+128, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn11975(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12360(m)
	a = m.M
	b = m.StepsLeft
	d = jU
	goto a
b:
	d = -22
	goto a
aE:
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+8)) >= 1<<48 {
		panic(oob{})
	}
	ar = *(*int64)(unsafe.Add(a, uint64(l2)))
	if !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+9)) >= 1<<48 {
		panic(oob{})
	}
	ha = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+8)))
	if ha&1 != 0 {
		goto bB
	}
	fa = c + 140
	c4 = 4
	if 281474976710652 < uint64(ar) {
		aT = c4
		goto bC
	}
	fb = 0
	m.StepsLeft = b - 1
	fc = Fn355(m, fa, ar, c4)
	a = m.M
	b = m.StepsLeft
	if fc == fb {
		fd = fb
		goto bD
	}
	aT = fc
bC:
	if aT != 0 {
		goto bE
	}
bF:
	fd = aT
bD:
	if base.I32_wrap_i64(fd) == 0 {
		goto s
	}
	goto t
bB:
	if guarded && uint64(ar) >= m.MaxMem || !guarded && uint64(ar)|(m.MemSize.Load()-uint64(ar+4)) >= 1<<48 {
		panic(oob{})
	}
	hb = *(*int32)(unsafe.Add(a, uint64(ar)))
	*(*int32)(unsafe.Add(a, uint64(c)+140)) = hb
	goto s
bE:
	base.MemoryFill64(m, fa+(c4-aT), int32(0), aT)
	goto bF
aF:
	aV = c5
	goto aK
aI:
	base.MemoryFill64(m, fe+(c6-aU), int32(0), aU)
	goto aJ
a8:
	d2 = -22
	if f != 4 {
		d = d2
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint64(c)+140))
	d3 = cN & 65535
	if d3 == 0 {
		goto U
	}
	d4 = int32(uint32(cN) >> 16)
	if d4 == 0 {
		goto U
	}
	if uint32(d4) < uint32(d3) {
		d = d2
		goto a
	}
U:
	if !guarded && uint64(l0+768)|(m.MemSize.Load()-uint64(l0+768+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0+768))) = cN
	d = 0
	goto a
aL:
	dW = *(*int32)(unsafe.Add(a, uint64(c)+140))
	fr = 0
	bP = l0 + 272
	if !guarded && uint64(bP)|(m.MemSize.Load()-uint64(bP+8)) >= 1<<48 {
		panic(oob{})
	}
	k5 = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(bP))), base.Ui64(fr), base.Ui64(int64(1))))
	if k5 != fr {
		goto bG
	}
bH:
	bQ = l0 + 748
	if !guarded && uint64(bQ)|(m.MemSize.Load()-uint64(bQ+1)) >= 1<<48 {
		panic(oob{})
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint64(bQ))))
	hV = int32(*(*uint16)(unsafe.Add(a, uint64(l0+494))))
	if hV == 1 {
		goto bI
	}
	Y = dW
bJ:
	if Y != dX {
		goto bK
	}
bL:
	m.StepsLeft = b - 1
	Fn11975(m, l0)
	a = m.M
	b = m.StepsLeft
	d = g
	goto a
aS:
	dV = *(*int32)(unsafe.Add(a, uint64(c)+140))
	if 5 < uint32(dV) {
		goto b
	}
	if !guarded && uint64(l0+751)|(m.MemSize.Load()-uint64(l0+751+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0+751))) = uint8(dV)
	d = g
	goto a
a5:
	cH = -22
	if f == 0 {
		d = cH
		goto a
	}
	dT = 1
	if !guarded && uint64(l0+494)|(m.MemSize.Load()-uint64(l0+494+2)) >= 1<<48 {
		panic(oob{})
	}
	hT = int32(*(*uint16)(unsafe.Add(a, uint64(l0+494))))
	if hT == dT {
		d = cH
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint64(c)+140))
	if cI != -1 {
		goto bM
	}
	dU = dT
bN:
	if !guarded && uint64(l0+750)|(m.MemSize.Load()-uint64(l0+750+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0+750))) = uint8(dU)
	d = 0
	goto a
a0:
	dQ = -22
	if f == 0 {
		d = dQ
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint64(c)+140))
	if 255 < uint32(dR) {
		d = dQ
		goto a
	}
	if dR != 0 {
		goto bO
	}
	dS = 0
bP:
	if !guarded && uint64(l0+749)|(m.MemSize.Load()-uint64(l0+749+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0+749))) = uint8(dS)
	d = 0
	goto a
aM:
	dP = -22
	if f == 0 {
		d = dP
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint64(c)+140))
	if base.B2i32(cG != -1)&base.B2i32(uint32(cG-256) < 4294967041) != 0 {
		d = dP
		goto a
	}
	if !guarded && uint64(l0+732)|(m.MemSize.Load()-uint64(l0+732+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0+732))) = uint16(cG)
	d = 0
	goto a
a2:
	hM = *(*int32)(unsafe.Add(a, uint64(c)+140))
	if hM != 0 {
		goto bQ
	}
	if !guarded && uint64(l0+720)|(m.MemSize.Load()-uint64(l0+720+8)) >= 1<<48 {
		panic(oob{})
	}
	k3 = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(l0+720))), base.Ui64(int64(-262145))))
	d = g
	goto a
a1:
	if !guarded && uint64(l0+494)|(m.MemSize.Load()-uint64(l0+494+2)) >= 1<<48 {
		panic(oob{})
	}
	hK = int32(*(*uint16)(unsafe.Add(a, uint64(l0+494))))
	if hK != 3 {
		goto bR
	}
	hL = *(*int32)(unsafe.Add(a, uint64(c)+140))
	if hL != 0 {
		goto bS
	}
	if !guarded && uint64(l0+720)|(m.MemSize.Load()-uint64(l0+720+8)) >= 1<<48 {
		panic(oob{})
	}
	k1 = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(l0+720))), base.Ui64(int64(-131073))))
	d = g
	goto a
aY:
	hG = *(*int32)(unsafe.Add(a, uint64(c)+140))
	if hG == 0 {
		goto w
	}
	fm = 48
	fn = l0 + fm
	bN = *(*int64)(unsafe.Add(a, uint64(fn)))
	if guarded && uint64(bN+120) >= m.MaxMem || !guarded && uint64(bN+120)|(m.MemSize.Load()-uint64(bN+120+8)) >= 1<<48 {
		panic(oob{})
	}
	kS = *(*int64)(unsafe.Add(a, uint64(bN+120)))
	kT = m.G0
	fo = kT - fm
	m.G0 = fo
	a5 = m.G1
	if guarded && uint64(a5+1512) >= m.MaxMem || !guarded && uint64(a5+1512)|(m.MemSize.Load()-uint64(a5+1512+8)) >= 1<<48 {
		panic(oob{})
	}
	kU = *(*int64)(unsafe.Add(a, uint64(a5+1512)))
	dL = 0
	m.StepsLeft = b - 1
	dM = Fn7961(m, kU, kS, 13, dL)
	a = m.M
	b = m.StepsLeft
	if dM == dL {
		goto bT
	}
bU:
	m.G0 = fo + 48
	if dM == 0 {
		goto w
	}
	bO = *(*int64)(unsafe.Add(a, uint64(fn)))
	if guarded && uint64(bO+120) >= m.MaxMem || !guarded && uint64(bO+120)|(m.MemSize.Load()-uint64(bO+120+8)) >= 1<<48 {
		panic(oob{})
	}
	kV = *(*int64)(unsafe.Add(a, uint64(bO+120)))
	kW = m.G0
	fp = kW - 48
	m.G0 = fp
	a7 = m.G1
	if guarded && uint64(a7+1512) >= m.MaxMem || !guarded && uint64(a7+1512)|(m.MemSize.Load()-uint64(a7+1512+8)) >= 1<<48 {
		panic(oob{})
	}
	kX = *(*int64)(unsafe.Add(a, uint64(a7+1512)))
	dN = 0
	m.StepsLeft = b - 1
	dO = Fn7961(m, kX, kV, 12, dN)
	a = m.M
	b = m.StepsLeft
	if dO == dN {
		goto bV
	}
bW:
	m.G0 = fp + 48
	if dO == 0 {
		goto w
	}
	d = -1
	goto a
a7:
	dJ = -22
	if f == 0 {
		d = dJ
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint64(c)+140))
	if 1 < uint32(dK) {
		d = dJ
		goto a
	}
	if dK != 0 {
		goto bX
	}
	if !guarded && uint64(l0+720)|(m.MemSize.Load()-uint64(l0+720+8)) >= 1<<48 {
		panic(oob{})
	}
	kR = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(l0+720))), base.Ui64(int64(-16385))))
	d = 0
	goto a
a6:
	if f == 0 {
		goto b
	}
	hF = *(*int32)(unsafe.Add(a, uint64(c)+140))
	if hF != 0 {
		goto bY
	}
	if !guarded && uint64(l0+720)|(m.MemSize.Load()-uint64(l0+720+8)) >= 1<<48 {
		panic(oob{})
	}
	kP = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(l0+720))), base.Ui64(int64(-8193))))
	d = g
	goto a
aN:
	if !guarded && uint64(l0+494)|(m.MemSize.Load()-uint64(l0+494+2)) >= 1<<48 {
		panic(oob{})
	}
	hD = int32(*(*uint16)(unsafe.Add(a, uint64(l0+494))))
	if hD != 3 {
		goto bZ
	}
	hE = *(*int32)(unsafe.Add(a, uint64(c)+140))
	if hE != 0 {
		goto b0
	}
	if !guarded && uint64(l0+720)|(m.MemSize.Load()-uint64(l0+720+8)) >= 1<<48 {
		panic(oob{})
	}
	kN = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(l0+720))), base.Ui64(int64(-4097))))
	d = g
	goto a
aW:
	if f == 0 {
		goto b
	}
	hC = *(*int32)(unsafe.Add(a, uint64(c)+140))
	if hC != 0 {
		goto b1
	}
	if !guarded && uint64(l0+720)|(m.MemSize.Load()-uint64(l0+720+8)) >= 1<<48 {
		panic(oob{})
	}
	kL = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(l0+720))), base.Ui64(int64(-2049))))
	d = g
	goto a
a4:
	dI = *(*int32)(unsafe.Add(a, uint64(c)+140))
	if 1 < uint32(dI) {
		goto b
	}
	if dI != 0 {
		goto b2
	}
	if !guarded && uint64(l0+720)|(m.MemSize.Load()-uint64(l0+720+8)) >= 1<<48 {
		panic(oob{})
	}
	kJ = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(l0+720))), base.Ui64(int64(-1025))))
	d = g
	goto a
aT:
	hq = *(*int32)(unsafe.Add(a, uint64(c)+140))
	if hq != 0 {
		goto b3
	}
	if !guarded && uint64(l0+720)|(m.MemSize.Load()-uint64(l0+720+8)) >= 1<<48 {
		panic(oob{})
	}
	kF = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(l0+720))), base.Ui64(int64(-513))))
b4:
	hr = *(*int32)(unsafe.Add(a, uint64(c)+140))
	if hr != 0 {
		d = g
		goto a
	}
	kG = m.G0
	q = kG - 32
	m.G0 = q
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(q)+24)) = 0
	fi = q + 8
	*(*int64)(unsafe.Add(a, uint64(q)+16)) = fi
	*(*int64)(unsafe.Add(a, uint64(q)+8)) = fi
	aW = l0 + 112
	z = l0 + 132
	dB = 0
	dC = m.G2
	m.G2 = dB
	if !guarded && m.MemSize.Load() < uint64(_consts[90]) {
		panic(oob{})
	}
	hs = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if hs == dB {
		goto b5
	}
	if !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+4)) >= 1<<48 {
		panic(oob{})
	}
	aF = *(*int32)(unsafe.Add(a, uint64(z)))
	if int32(uint32(aF)>>16) == aF&65535 {
		goto b6
	}
b7:
	m.StepsLeft = b - 1
	Fn228(m, z)
	a = m.M
	b = m.StepsLeft
V:
	c7 = base.I64_extend_i32_u(dC)
b8:
	if !guarded && uint64(aW)|(m.MemSize.Load()-uint64(aW+8)) >= 1<<48 {
		panic(oob{})
	}
	fj = *(*int64)(unsafe.Add(a, uint64(aW)))
	if aW != fj {
		goto b9
	}
ca:
	kH = 0
	if !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+2)) >= 1<<48 {
		panic(oob{})
	}
	hx = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(z)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[64]) {
		panic(oob{})
	}
	hy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if hy != 0 {
		goto cb
	}
cc:
	if c7 != 1 {
		goto W
	}
	bM = m.G3
	if guarded && uint64(bM) >= m.MaxMem || !guarded && uint64(bM)|(m.MemSize.Load()-uint64(bM+4)) >= 1<<48 {
		panic(oob{})
	}
	hz = *(*int32)(unsafe.Add(a, uint64(bM)))
	if hz == 0 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
cd:
	c9 = *(*int64)(unsafe.Add(a, uint64(q)+8))
	if c9 == q+8 {
		goto x
	}
	if c9 == 0 {
		goto x
	}
	I = c9
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hA = *(*int32)(unsafe.Add(a, uint64(q)+24))
	*(*int32)(unsafe.Add(a, uint64(q)+24)) = hA - 1
	a0 = 8
	a1 = I + a0
	if guarded && uint64(a1) >= m.MaxMem || !guarded && uint64(a1)|(m.MemSize.Load()-uint64(a1+8)) >= 1<<48 {
		panic(oob{})
	}
	a2 = *(*int64)(unsafe.Add(a, uint64(a1)))
	da = 0
	*(*int64)(unsafe.Add(a, uint64(a1))) = da
	if guarded && uint64(I) >= m.MaxMem || !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+8)) >= 1<<48 {
		panic(oob{})
	}
	a3 = *(*int64)(unsafe.Add(a, uint64(I)))
	*(*int64)(unsafe.Add(a, uint64(I))) = da
	if guarded && uint64(a3+a0) >= m.MaxMem || !guarded && uint64(a3+a0)|(m.MemSize.Load()-uint64(a3+a0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a3+a0))) = a2
	if guarded && uint64(a2) >= m.MaxMem || !guarded && uint64(a2)|(m.MemSize.Load()-uint64(a2+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a2))) = a3
	if I == da {
		goto y
	}
	a4 = I + 212
	if !guarded && uint64(a4)|(m.MemSize.Load()-uint64(a4+4)) >= 1<<48 {
		panic(oob{})
	}
	hB = *(*int32)(unsafe.Add(a, uint64(a4)))
	if hB == 1 {
		goto X
	}
	dG = 1
	dH = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(a4))), base.Ui32(dG)))
	if dH == dG {
		goto X
	}
	if 0 < dH {
		goto y
	}
	m.StepsLeft = b - 1
	Fn8760(m, a4, 3)
	a = m.M
	b = m.StepsLeft
cf:
	db = *(*int64)(unsafe.Add(a, uint64(q)+8))
	if db == q+8 {
		goto x
	}
	if db != 0 {
		I = db
		goto ce
	}
x:
	m.G0 = q + 32
	d = g
	goto a
a3:
	if !guarded && uint64(l0+494)|(m.MemSize.Load()-uint64(l0+494+2)) >= 1<<48 {
		panic(oob{})
	}
	ho = int32(*(*uint16)(unsafe.Add(a, uint64(l0+494))))
	if ho&65534 != 2 {
		goto b
	}
	hp = *(*int32)(unsafe.Add(a, uint64(c)+140))
	if hp != 0 {
		goto cg
	}
	if !guarded && uint64(l0+720)|(m.MemSize.Load()-uint64(l0+720+8)) >= 1<<48 {
		panic(oob{})
	}
	kD = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(l0+720))), base.Ui64(int64(-257))))
	d = g
	goto a
aZ:
	hn = *(*int32)(unsafe.Add(a, uint64(c)+140))
	if hn != 0 {
		goto ch
	}
	if !guarded && uint64(l0+720)|(m.MemSize.Load()-uint64(l0+720+8)) >= 1<<48 {
		panic(oob{})
	}
	kB = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(l0+720))), base.Ui64(int64(-65))))
	d = g
	goto a
aX:
	hm = *(*int32)(unsafe.Add(a, uint64(c)+140))
	if hm != 0 {
		goto ci
	}
	if !guarded && uint64(l0+720)|(m.MemSize.Load()-uint64(l0+720+8)) >= 1<<48 {
		panic(oob{})
	}
	kz = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(l0+720))), base.Ui64(int64(-33))))
	d = g
	goto a
aQ:
	hl = *(*int32)(unsafe.Add(a, uint64(c)+140))
	if hl != 0 {
		goto cj
	}
	if !guarded && uint64(l0+720)|(m.MemSize.Load()-uint64(l0+720+8)) >= 1<<48 {
		panic(oob{})
	}
	kx = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(l0+720))), base.Ui64(int64(-17))))
	d = g
	goto a
aP:
	hk = *(*int32)(unsafe.Add(a, uint64(c)+140))
	if hk != 0 {
		goto ck
	}
	if !guarded && uint64(l0+720)|(m.MemSize.Load()-uint64(l0+720+8)) >= 1<<48 {
		panic(oob{})
	}
	kv = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(l0+720))), base.Ui64(int64(-9))))
	d = g
	goto a
aV:
	hj = *(*int32)(unsafe.Add(a, uint64(c)+140))
	if hj != 0 {
		goto cl
	}
	if !guarded && uint64(l0+720)|(m.MemSize.Load()-uint64(l0+720+8)) >= 1<<48 {
		panic(oob{})
	}
	kt = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(l0+720))), base.Ui64(int64(-5))))
	d = g
	goto a
aU:
	hi = *(*int32)(unsafe.Add(a, uint64(c)+140))
	if hi != 0 {
		goto cm
	}
	if !guarded && uint64(l0+720)|(m.MemSize.Load()-uint64(l0+720+8)) >= 1<<48 {
		panic(oob{})
	}
	kr = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(l0+720))), base.Ui64(int64(-3))))
	d = g
	goto a
aR:
	hh = *(*int32)(unsafe.Add(a, uint64(c)+140))
	if hh != 0 {
		goto cn
	}
	if !guarded && uint64(l0+720)|(m.MemSize.Load()-uint64(l0+720+8)) >= 1<<48 {
		panic(oob{})
	}
	kp = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(l0+720))), base.Ui64(int64(-2))))
	d = g
	goto a
aO:
	hf = *(*int32)(unsafe.Add(a, uint64(c)+140))
	m.StepsLeft = b - 1
	dA = Fn14046(m, l0, base.B2i32(hf != 0))
	a = m.M
	b = m.StepsLeft
	if dA != 0 {
		d = dA
		goto a
	}
	hg = *(*int32)(unsafe.Add(a, uint64(c)+140))
	if hg == 0 {
		if !guarded && uint64(l0+720)|(m.MemSize.Load()-uint64(l0+720+8)) >= 1<<48 {
			panic(oob{})
		}
		kn = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(l0+720))), base.Ui64(int64(-1073741825))))
		d = 0
		goto a
	}
	if !guarded && uint64(l0+720)|(m.MemSize.Load()-uint64(l0+720+8)) >= 1<<48 {
		panic(oob{})
	}
	km = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(l0+720))), base.Ui64(int64(1073741824))))
	d = 0
	goto a
cn:
	if !guarded && uint64(l0+720)|(m.MemSize.Load()-uint64(l0+720+8)) >= 1<<48 {
		panic(oob{})
	}
	ko = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(l0+720))), base.Ui64(int64(1))))
	d = g
	goto a
cm:
	if !guarded && uint64(l0+720)|(m.MemSize.Load()-uint64(l0+720+8)) >= 1<<48 {
		panic(oob{})
	}
	kq = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(l0+720))), base.Ui64(int64(2))))
	d = g
	goto a
cl:
	if !guarded && uint64(l0+720)|(m.MemSize.Load()-uint64(l0+720+8)) >= 1<<48 {
		panic(oob{})
	}
	ks = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(l0+720))), base.Ui64(int64(4))))
	d = g
	goto a
ck:
	if !guarded && uint64(l0+720)|(m.MemSize.Load()-uint64(l0+720+8)) >= 1<<48 {
		panic(oob{})
	}
	ku = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(l0+720))), base.Ui64(int64(8))))
	d = g
	goto a
cj:
	if !guarded && uint64(l0+720)|(m.MemSize.Load()-uint64(l0+720+8)) >= 1<<48 {
		panic(oob{})
	}
	kw = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(l0+720))), base.Ui64(int64(16))))
	d = g
	goto a
ci:
	if !guarded && uint64(l0+720)|(m.MemSize.Load()-uint64(l0+720+8)) >= 1<<48 {
		panic(oob{})
	}
	ky = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(l0+720))), base.Ui64(int64(32))))
	d = g
	goto a
ch:
	if !guarded && uint64(l0+720)|(m.MemSize.Load()-uint64(l0+720+8)) >= 1<<48 {
		panic(oob{})
	}
	kA = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(l0+720))), base.Ui64(int64(64))))
	d = g
	goto a
cg:
	if !guarded && uint64(l0+720)|(m.MemSize.Load()-uint64(l0+720+8)) >= 1<<48 {
		panic(oob{})
	}
	kC = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(l0+720))), base.Ui64(int64(256))))
	d = g
	goto a
b3:
	if !guarded && uint64(l0+720)|(m.MemSize.Load()-uint64(l0+720+8)) >= 1<<48 {
		panic(oob{})
	}
	kE = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(l0+720))), base.Ui64(int64(512))))
	goto b4
b5:
	if !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+4)) >= 1<<48 {
		panic(oob{})
	}
	dD = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(z))), base.Ui32(int32(65536))))
	dE = int32(uint32(dD) >> 16)
	if dE == dD&65535 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn226(m, z, dE)
	a = m.M
	b = m.StepsLeft
	c7 = base.I64_extend_i32_u(dC)
	goto b8
b6:
	ht = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint64(z))), base.Ui32(aF), base.Ui32(aF+65536)))
	if ht == aF {
		goto V
	}
	goto b7
b9:
	bL = l0 + 128
	y = fj
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(y) >= m.MaxMem || !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+8)) >= 1<<48 {
		panic(oob{})
	}
	fk = *(*int64)(unsafe.Add(a, uint64(y)))
	if !guarded && uint64(y+68)|(m.MemSize.Load()-uint64(y+68+1)) >= 1<<48 {
		panic(oob{})
	}
	hu = int32(*(*uint8)(unsafe.Add(a, uint64(y+68))))
	if hu&254 != 4 {
		goto cp
	}
cq:
	if fk != aW {
		y = fk
		goto co
	}
	goto ca
cp:
	if !guarded && uint64(bL)|(m.MemSize.Load()-uint64(bL+4)) >= 1<<48 {
		panic(oob{})
	}
	hv = *(*int32)(unsafe.Add(a, uint64(bL)))
	dF = 1
	*(*int32)(unsafe.Add(a, uint64(bL))) = hv - dF
	as = 8
	c8 = y + as
	aX = *(*int64)(unsafe.Add(a, uint64(c8)))
	fl = 0
	*(*int64)(unsafe.Add(a, uint64(c8))) = fl
	aY = *(*int64)(unsafe.Add(a, uint64(y)))
	*(*int64)(unsafe.Add(a, uint64(y))) = fl
	if guarded && uint64(aY+as) >= m.MaxMem || !guarded && uint64(aY+as)|(m.MemSize.Load()-uint64(aY+as+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aY+as))) = aX
	if guarded && uint64(aX) >= m.MaxMem || !guarded && uint64(aX)|(m.MemSize.Load()-uint64(aX+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aX))) = aY
	aZ = *(*int64)(unsafe.Add(a, uint64(q)+16))
	*(*int64)(unsafe.Add(a, uint64(y))) = q + as
	*(*int64)(unsafe.Add(a, uint64(c8))) = aZ
	*(*int64)(unsafe.Add(a, uint64(q)+16)) = y
	if guarded && uint64(aZ) >= m.MaxMem || !guarded && uint64(aZ)|(m.MemSize.Load()-uint64(aZ+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aZ))) = y
	hw = *(*int32)(unsafe.Add(a, uint64(q)+24))
	*(*int32)(unsafe.Add(a, uint64(q)+24)) = hw + dF
	goto cq
cb:
	m.StepsLeft = b - 1
	Fn227(m, z)
	a = m.M
	b = m.StepsLeft
	goto cc
W:
	m.G2 = base.I32_wrap_i64(c7)
	goto cd
y:
	goto cf
X:
	m.StepsLeft = b - 1
	Fn12064(m, I)
	a = m.M
	b = m.StepsLeft
	goto y
b2:
	if !guarded && uint64(l0+720)|(m.MemSize.Load()-uint64(l0+720+8)) >= 1<<48 {
		panic(oob{})
	}
	kI = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(l0+720))), base.Ui64(int64(1024))))
	d = g
	goto a
b1:
	if !guarded && uint64(l0+720)|(m.MemSize.Load()-uint64(l0+720+8)) >= 1<<48 {
		panic(oob{})
	}
	kK = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(l0+720))), base.Ui64(int64(2048))))
	d = g
	goto a
bZ:
	d = -92
	goto a
b0:
	if !guarded && uint64(l0+720)|(m.MemSize.Load()-uint64(l0+720+8)) >= 1<<48 {
		panic(oob{})
	}
	kM = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(l0+720))), base.Ui64(int64(4096))))
	d = g
	goto a
bY:
	if !guarded && uint64(l0+720)|(m.MemSize.Load()-uint64(l0+720+8)) >= 1<<48 {
		panic(oob{})
	}
	kO = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(l0+720))), base.Ui64(int64(8192))))
	d = g
	goto a
bX:
	if !guarded && uint64(l0+720)|(m.MemSize.Load()-uint64(l0+720+8)) >= 1<<48 {
		panic(oob{})
	}
	kQ = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(l0+720))), base.Ui64(int64(16384))))
	d = 0
	goto a
w:
	if f == 0 {
		goto b
	}
	hJ = *(*int32)(unsafe.Add(a, uint64(c)+140))
	if hJ != 0 {
		goto cr
	}
	if !guarded && uint64(l0+720)|(m.MemSize.Load()-uint64(l0+720+8)) >= 1<<48 {
		panic(oob{})
	}
	kZ = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(l0+720))), base.Ui64(int64(-32769))))
	d = g
	goto a
bT:
	a6 = a5 + 44
	if guarded && uint64(a6) >= m.MaxMem || !guarded && uint64(a6)|(m.MemSize.Load()-uint64(a6+4)) >= 1<<48 {
		panic(oob{})
	}
	hH = *(*int32)(unsafe.Add(a, uint64(a6)))
	*(*int32)(unsafe.Add(a, uint64(a6))) = hH | 256
	goto bU
bV:
	a8 = a7 + 44
	if guarded && uint64(a8) >= m.MaxMem || !guarded && uint64(a8)|(m.MemSize.Load()-uint64(a8+4)) >= 1<<48 {
		panic(oob{})
	}
	hI = *(*int32)(unsafe.Add(a, uint64(a8)))
	*(*int32)(unsafe.Add(a, uint64(a8))) = hI | 256
	goto bW
cr:
	if !guarded && uint64(l0+720)|(m.MemSize.Load()-uint64(l0+720+8)) >= 1<<48 {
		panic(oob{})
	}
	kY = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(l0+720))), base.Ui64(int64(32768))))
	d = g
	goto a
bR:
	d = -92
	goto a
bS:
	if !guarded && uint64(l0+720)|(m.MemSize.Load()-uint64(l0+720+8)) >= 1<<48 {
		panic(oob{})
	}
	k0 = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(l0+720))), base.Ui64(int64(131072))))
	d = g
	goto a
bQ:
	if !guarded && uint64(l0+720)|(m.MemSize.Load()-uint64(l0+720+8)) >= 1<<48 {
		panic(oob{})
	}
	k2 = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(l0+720))), base.Ui64(int64(262144))))
	d = g
	goto a
bO:
	k4 = m.G0
	T = k4 - 16
	m.G0 = T
	if !guarded && m.MemSize.Load() < uint64(_consts[92]) {
		panic(oob{})
	}
	hN = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if hN == 0 {
		goto cs
	}
ct:
	if !guarded && m.MemSize.Load() < uint64(_consts[94]) {
		panic(oob{})
	}
	hO = *(*int32)(unsafe.Add(a, _consts[95]))
	if hO != 0 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, _consts[95])) = 1
z:
	m.G0 = T + 16
	hS = *(*int32)(unsafe.Add(a, uint64(c)+140))
	dS = hS
	goto bP
cs:
	if guarded && uint64(T) >= m.MaxMem || !guarded && uint64(T)|(m.MemSize.Load()-uint64(T+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(T)+8)) = 12106584
	*(*int64)(unsafe.Add(a, uint64(T))) = 937830
	m.StepsLeft = b - 1
	Fn427(m, 937742, 309, 937769, T)
	a = m.M
	b = m.StepsLeft
	goto ct
cu:
	hP = *(*int32)(unsafe.Add(a, _consts[95]))
	if hP == 1 {
		goto z
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if hQ != 0 {
		goto z
	}
	hR = 1
	*(*uint8)(unsafe.Add(a, _consts[96])) = uint8(hR)
	fq = 0
	m.StepsLeft = b - 1
	Fn427(m, 937742, 312, fq, fq)
	a = m.M
	b = m.StepsLeft
	goto z
bM:
	if 255 < uint32(cI) {
		d = cH
		goto a
	}
	dU = cI
	goto bN
bG:
	fs = l0 + 276
	m.StepsLeft = b - 1
	Fn1535(m, fs)
	a = m.M
	b = m.StepsLeft
	hU = *(*int32)(unsafe.Add(a, uint64(bP)))
	if hU != 0 {
		goto cv
	}
cw:
	*(*int32)(unsafe.Add(a, uint64(l0+272))) = 1
	m.StepsLeft = b - 1
	Fn1537(m, fs)
	a = m.M
	b = m.StepsLeft
	goto bH
cv:
	m.StepsLeft = b - 1
	Fn12025(m, l0)
	a = m.M
	b = m.StepsLeft
	goto cw
bI:
	Y = dW&-4 | dX&3
	goto bJ
bK:
	*(*uint8)(unsafe.Add(a, uint64(bQ))) = uint8(Y)
	if guarded && uint64(base.I64_extend_i32_u(int32(uint32(Y)>>1))&15+935472) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(int32(uint32(Y)>>1))&15+935472)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(int32(uint32(Y)>>1))&15+935472+1)) >= 1<<48 {
		panic(oob{})
	}
	hW = int32(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(int32(uint32(Y)>>1))&15+935472))))
	*(*int32)(unsafe.Add(a, uint64(l0+480))) = hW
	hX = 65535
	*(*uint16)(unsafe.Add(a, uint64(l0+88))) = uint16(hX)
	*(*int32)(unsafe.Add(a, uint64(l0+456))) = 0
	ft = 0
	t = int64(base.AtomicRmwXchgU64((*uint64)(unsafe.Add(a, uint64(l0+496))), base.Ui64(ft)))
	if t == ft {
		goto A
	}
	a9 = t - -64
	dY = 1
	if guarded && uint64(a9) >= m.MaxMem || !guarded && uint64(a9)|(m.MemSize.Load()-uint64(a9+4)) >= 1<<48 {
		panic(oob{})
	}
	hY = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(a9))), base.Ui32(dY)))
	dZ = hY - dY
	if 0 <= dZ {
		goto A
	}
	m.StepsLeft = b - 1
	hZ = Fn8765(m, a9, dZ)
	a = m.M
	b = m.StepsLeft
	if hZ == 0 {
		goto A
	}
	if guarded && uint64(t+56) >= m.MaxMem || !guarded && uint64(t+56)|(m.MemSize.Load()-uint64(t+56+2)) >= 1<<48 {
		panic(oob{})
	}
	cJ = int32(*(*uint16)(unsafe.Add(a, uint64(t+56))))
	if cJ&128 == 0 {
		cM = cJ
		goto Y
	}
	if !guarded && uint64(t+136)|(m.MemSize.Load()-uint64(t+136+4)) >= 1<<48 {
		panic(oob{})
	}
	h0 = *(*int32)(unsafe.Add(a, uint64(t+136)))
	if h0 != 0 {
		cM = cJ
		goto Y
	}
	fu = 0
	bR = t + 216
	if !guarded && uint64(bR)|(m.MemSize.Load()-uint64(bR+8)) >= 1<<48 {
		panic(oob{})
	}
	k6 = *(*int64)(unsafe.Add(a, uint64(bR)))
	if k6 == fu {
		goto Z
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[97]) {
		panic(oob{})
	}
	k7 = *(*int64)(unsafe.Add(a, _consts[5]))
	if !guarded && uint64(t+224)|(m.MemSize.Load()-uint64(t+224+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(t+224))) = k7
	fv = fu
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k8 = int64(*(*uint16)(unsafe.Add(a, _consts[30])))
	at = k8 & (int64(-1) << (uint(fv) % 64))
	if at == 0 {
		goto Z
	}
	h1 = base.B2i32(at&255 == 0)
	if at&255 == 0 {
		goto cy
	}
	au = at
cz:
	h2 = base.B2i32(au&15 == 0)
	if au&15 == 0 {
		goto cA
	}
	av = au
cB:
	h3 = base.B2i32(av&3 == 0)
	if av&3 == 0 {
		goto cC
	}
	fw = av
cD:
	if at&255 == 0 {
		goto cE
	}
	cK = 0
cF:
	if au&15 == 0 {
		goto cG
	}
	cL = cK
cH:
	if av&3 == 0 {
		goto cI
	}
	d0 = cL
cJ:
	d1 = base.I32_wrap_i64(fw)&1 | d0 ^ 1
	ba = base.I64_extend_i32_u(d1)
	if guarded && uint64(ba<<3+12018992) >= m.MaxMem || !guarded && uint64(ba<<3+12018992)|(m.MemSize.Load()-uint64(ba<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	k9 = *(*int64)(unsafe.Add(a, uint64(ba<<3+12018992)))
	la = *(*int64)(unsafe.Add(a, uint64(bR)))
	bb = k9 + la
	if guarded && uint64(bb+16) >= m.MaxMem || !guarded && uint64(bb+16)|(m.MemSize.Load()-uint64(bb+16+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(bb+16))) = 0
	bc = bb + 8
	if guarded && uint64(bc) >= m.MaxMem || !guarded && uint64(bc)|(m.MemSize.Load()-uint64(bc+8)) >= 1<<48 {
		panic(oob{})
	}
	lb = *(*int64)(unsafe.Add(a, uint64(bc)))
	*(*int64)(unsafe.Add(a, uint64(bc))) = 0
	m.StepsLeft = b - 1
	Fn12418(m, lb)
	a = m.M
	b = m.StepsLeft
	if uint32(d1) < 15 {
		fv = ba + 1
		goto cx
	}
Z:
	h4 = int32(*(*uint16)(unsafe.Add(a, uint64(t+56))))
	cM = h4
Y:
	if cM&8 == 0 {
		goto cK
	}
cL:
	m.StepsLeft = b - 1
	Fn1759(m, t+80, 6198)
	a = m.M
	b = m.StepsLeft
A:
	goto bL
cy:
	au = int64(uint64(at) >> 8)
	goto cz
cA:
	av = int64(uint64(au) >> 4)
	goto cB
cC:
	fw = int64(uint64(av) >> 2)
	goto cD
cE:
	cK = 8
	goto cF
cG:
	cL = cK | 4
	goto cH
cI:
	d0 = cL | 2
	goto cJ
cK:
	if guarded && uint64(t+8) >= m.MaxMem || !guarded && uint64(t+8)|(m.MemSize.Load()-uint64(t+8+8)) >= 1<<48 {
		panic(oob{})
	}
	lc = *(*int64)(unsafe.Add(a, uint64(t+8)))
	m.StepsLeft = b - 1
	Fn8896(m, lc+128, -1, 32)
	a = m.M
	b = m.StepsLeft
	goto cL
a9:
	ld = 12092552
	fx = 0
	le = m.G1
	if !guarded && m.MemSize.Load() < uint64(_consts[77]) {
		panic(oob{})
	}
	lf = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[78])), base.Ui64(fx), base.Ui64(le)))
	if lf != fx {
		goto cM
	}
cN:
	goto ba
cM:
	m.StepsLeft = b - 1
	Fn1489(m, ld)
	a = m.M
	b = m.StepsLeft
	goto cN
bb:
	fz = l0 + 276
	m.StepsLeft = b - 1
	Fn1535(m, fz)
	a = m.M
	b = m.StepsLeft
	h5 = *(*int32)(unsafe.Add(a, uint64(bS)))
	if h5 != 0 {
		goto cO
	}
cP:
	*(*int32)(unsafe.Add(a, uint64(l0+272))) = 1
	m.StepsLeft = b - 1
	Fn1537(m, fz)
	a = m.M
	b = m.StepsLeft
	goto bc
cO:
	m.StepsLeft = b - 1
	Fn12025(m, l0)
	a = m.M
	b = m.StepsLeft
	goto cP
B:
	m.StepsLeft = b - 1
	Fn11975(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12360(m)
	a = m.M
	b = m.StepsLeft
	goto b
k:
	m.StepsLeft = b - 1
	Fn11975(m, l0)
	a = m.M
	b = m.StepsLeft
	goto b
l:
	m.StepsLeft = b - 1
	Fn11975(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12360(m)
	a = m.M
	b = m.StepsLeft
	d = bI
	goto a
C:
	m.StepsLeft = b - 1
	Fn3483(m, H)
	a = m.M
	b = m.StepsLeft
	bI = cX
	goto l
cQ:
	m.StepsLeft = b - 1
	jT = Fn14582(m, l0, H, 0)
	a = m.M
	b = m.StepsLeft
	cX = jT
	goto C
g:
	m.StepsLeft = b - 1
	Fn11975(m, l0)
	a = m.M
	b = m.StepsLeft
	d = aQ
	goto a
be:
	gX = 48
	cp = *(*int64)(unsafe.Add(a, uint64(l0+gX)))
	if guarded && uint64(cp+120) >= m.MaxMem || !guarded && uint64(cp+120)|(m.MemSize.Load()-uint64(cp+120+8)) >= 1<<48 {
		panic(oob{})
	}
	mb = *(*int64)(unsafe.Add(a, uint64(cp+120)))
	mc = m.G0
	gY = mc - gX
	m.G0 = gY
	bw = m.G1
	if guarded && uint64(bw+1512) >= m.MaxMem || !guarded && uint64(bw+1512)|(m.MemSize.Load()-uint64(bw+1512+8)) >= 1<<48 {
		panic(oob{})
	}
	md = *(*int64)(unsafe.Add(a, uint64(bw+1512)))
	eM = 0
	m.StepsLeft = b - 1
	eN = Fn7961(m, md, mb, 12, eM)
	a = m.M
	b = m.StepsLeft
	if eN == eM {
		goto cR
	}
cS:
	m.G0 = gY + 48
	if eN == 0 {
		goto cT
	}
	eO = -1
cU:
	aQ = eO
	goto g
bm:
	ch = m.G1
	if guarded && uint64(ch) >= m.MaxMem || !guarded && uint64(ch)|(m.MemSize.Load()-uint64(ch+8)) >= 1<<48 {
		panic(oob{})
	}
	l5 = *(*int64)(unsafe.Add(a, uint64(ch)))
	if l5&524288 == 0 {
		goto aa
	}
	ci = m.G1
	if guarded && uint64(ci+32) >= m.MaxMem || !guarded && uint64(ci+32)|(m.MemSize.Load()-uint64(ci+32+8)) >= 1<<48 {
		panic(oob{})
	}
	aj = *(*int64)(unsafe.Add(a, uint64(ci+32)))
	if guarded && uint64(aj+16352) >= m.MaxMem || !guarded && uint64(aj+16352)|(m.MemSize.Load()-uint64(aj+16352+8)) >= 1<<48 {
		panic(oob{})
	}
	l6 = *(*int64)(unsafe.Add(a, uint64(aj+16352)))
	if l6 == 1 {
		goto cV
	}
	eD = 0
cW:
	if eD == 0 {
		goto aa
	}
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+16)) >= 1<<48 {
		panic(oob{})
	}
	l7 = *(*int64)(unsafe.Add(a, uint64(l2)+8))
	*(*int64)(unsafe.Add(a, uint64(c)+104)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint64(l2)))
	*(*int64)(unsafe.Add(a, uint64(c)+96)) = l8
	gJ = c + 96
	if f < 140 {
		ap = -22
		goto h
	}
	cj = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if guarded && uint64(cj+760) >= m.MaxMem || !guarded && uint64(cj+760)|(m.MemSize.Load()-uint64(cj+760+4)) >= 1<<48 {
		panic(oob{})
	}
	jw = *(*int32)(unsafe.Add(a, uint64(cj+760)))
	if jw-4 < f {
		ap = -105
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn3506(m, base.I64_extend_i32_s(f+4), 3264)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		ap = -12
		goto h
	}
	du = u + 4
	dv = *(*int64)(unsafe.Add(a, uint64(gJ)))
	P = base.I64_extend_i32_u(f)
	jx = int32(*(*uint8)(unsafe.Add(a, uint64(gJ)+8)))
	if jx&1 == 0 {
		goto cX
	}
	if P == 0 {
		goto ab
	}
	base.MemoryCopy64(m, du, dv, P)
ab:
	eE = -105
	if guarded && uint64(u+140) >= m.MaxMem || !guarded && uint64(u+140)|(m.MemSize.Load()-uint64(u+140+4)) >= 1<<48 {
		panic(oob{})
	}
	Z = *(*int32)(unsafe.Add(a, uint64(u+140)))
	if 33554430 < uint32(Z) {
		cV = eE
		goto ac
	}
	if uint64(P) < uint64(base.I64_extend_i32_u(Z<<7)+140) {
		goto cY
	}
	ck = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if guarded && uint64(ck+1704) >= m.MaxMem || !guarded && uint64(ck+1704)|(m.MemSize.Load()-uint64(ck+1704+4)) >= 1<<48 {
		panic(oob{})
	}
	jy = *(*int32)(unsafe.Add(a, uint64(ck+1704)))
	if uint32(jy) < uint32(Z) {
		cV = eE
		goto ac
	}
	if guarded && uint64(u+4) >= m.MaxMem || !guarded && uint64(u+4)|(m.MemSize.Load()-uint64(u+4+4)) >= 1<<48 {
		panic(oob{})
	}
	jz = *(*int32)(unsafe.Add(a, uint64(u+4)))
	jA = *(*int32)(unsafe.Add(a, uint64(u+136)))
	m.StepsLeft = b - 1
	r = Fn3506(m, base.I64_extend_i32_s(Z)<<2+16, 3264)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto cZ
	}
	eF = -99
	jB = int32(*(*uint16)(unsafe.Add(a, uint64(u+8))))
	if jB != 2 {
		cU = eF
		goto ad
	}
	bu = 12
	if guarded && uint64(r+bu) >= m.MaxMem || !guarded && uint64(r+bu)|(m.MemSize.Load()-uint64(r+bu+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(r+bu))) = Z
	if guarded && uint64(r+8) >= m.MaxMem || !guarded && uint64(r+8)|(m.MemSize.Load()-uint64(r+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(r+8))) = jA
	eG = 0
	if guarded && uint64(r+4) >= m.MaxMem || !guarded && uint64(r+4)|(m.MemSize.Load()-uint64(r+4+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(r+4))) = eG
	jC = *(*int32)(unsafe.Add(a, uint64(u+bu)))
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(r))) = jC
	if eG < Z {
		goto c0
	}
c1:
	m.StepsLeft = b - 1
	jF = Fn14582(m, l0, r, jz)
	a = m.M
	b = m.StepsLeft
	cU = jF
ad:
	m.StepsLeft = b - 1
	Fn3483(m, r)
	a = m.M
	b = m.StepsLeft
	eH = cU
c2:
	cV = eH
ac:
	m.StepsLeft = b - 1
	Fn3483(m, u)
	a = m.M
	b = m.StepsLeft
	ap = cV
h:
	m.StepsLeft = b - 1
	Fn11975(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12360(m)
	a = m.M
	b = m.StepsLeft
	d = ap
	goto a
bl:
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+16)) >= 1<<48 {
		panic(oob{})
	}
	lW = *(*int64)(unsafe.Add(a, uint64(l2)+8))
	*(*int64)(unsafe.Add(a, uint64(c)+72)) = lW
	lX = *(*int64)(unsafe.Add(a, uint64(l2)))
	*(*int64)(unsafe.Add(a, uint64(c)+64)) = lX
	lY = m.G0
	e = lY - 544
	m.G0 = e
	ex = 0
	base.MemoryFill64(m, e+16, ex, int64(264))
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e)+8)) = ex
	gz = 0
	*(*int64)(unsafe.Add(a, uint64(e))) = gz
	br = c - -64
	if guarded && uint64(br) >= m.MaxMem || !guarded && uint64(br)|(m.MemSize.Load()-uint64(br+9)) >= 1<<48 {
		panic(oob{})
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint64(br)+8)))
	aA = *(*int64)(unsafe.Add(a, uint64(br)))
	cf = m.G1
	if guarded && uint64(cf) >= m.MaxMem || !guarded && uint64(cf)|(m.MemSize.Load()-uint64(cf+8)) >= 1<<48 {
		panic(oob{})
	}
	lZ = *(*int64)(unsafe.Add(a, uint64(cf)))
	if lZ&524288 == gz {
		goto ae
	}
	cg = m.G1
	if guarded && uint64(cg+32) >= m.MaxMem || !guarded && uint64(cg+32)|(m.MemSize.Load()-uint64(cg+32+8)) >= 1<<48 {
		panic(oob{})
	}
	ai = *(*int64)(unsafe.Add(a, uint64(cg+32)))
	if guarded && uint64(ai+16352) >= m.MaxMem || !guarded && uint64(ai+16352)|(m.MemSize.Load()-uint64(ai+16352+8)) >= 1<<48 {
		panic(oob{})
	}
	l4 = *(*int64)(unsafe.Add(a, uint64(ai+16352)))
	if l4 == 1 {
		goto c3
	}
	ez = 0
c4:
	if ez == 0 {
		goto ae
	}
	base.MemoryFill64(m, e+284, int32(0), int64(260))
	if f != 260 {
		goto c5
	}
	if ey&1 != 0 {
		goto c6
	}
	gA = e + 284
	ds = 260
	if 281474976710396 < uint64(aA) {
		bs = ds
		goto c7
	}
	gB = 0
	m.StepsLeft = b - 1
	gC = Fn355(m, gA, aA, ds)
	a = m.M
	b = m.StepsLeft
	if gC == gB {
		gD = gB
		goto c8
	}
	bs = gC
c7:
	if bs != 0 {
		goto c9
	}
da:
	gD = bs
c8:
	if base.I32_wrap_i64(gD) == 0 {
		goto af
	}
	S = -14
c:
	m.G0 = e + 544
	m.StepsLeft = b - 1
	Fn11975(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12360(m)
	a = m.M
	b = m.StepsLeft
	d = S
	goto a
bk:
	b7 = m.G1
	if guarded && uint64(b7) >= m.MaxMem || !guarded && uint64(b7)|(m.MemSize.Load()-uint64(b7+8)) >= 1<<48 {
		panic(oob{})
	}
	lG = *(*int64)(unsafe.Add(a, uint64(b7)))
	if lG&524288 == 0 {
		goto ag
	}
	b8 = m.G1
	if guarded && uint64(b8+32) >= m.MaxMem || !guarded && uint64(b8+32)|(m.MemSize.Load()-uint64(b8+32+8)) >= 1<<48 {
		panic(oob{})
	}
	ah = *(*int64)(unsafe.Add(a, uint64(b8+32)))
	if guarded && uint64(ah+16352) >= m.MaxMem || !guarded && uint64(ah+16352)|(m.MemSize.Load()-uint64(ah+16352+8)) >= 1<<48 {
		panic(oob{})
	}
	lH = *(*int64)(unsafe.Add(a, uint64(ah+16352)))
	if lH == 1 {
		goto db
	}
	ek = 0
dc:
	if ek == 0 {
		goto ag
	}
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+16)) >= 1<<48 {
		panic(oob{})
	}
	lI = *(*int64)(unsafe.Add(a, uint64(l2)+8))
	*(*int64)(unsafe.Add(a, uint64(c)+56)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint64(l2)))
	*(*int64)(unsafe.Add(a, uint64(c)+48)) = lJ
	gd = c + 48
	lK = m.G0
	n = lK - 144
	m.G0 = n
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(n)+4)) = 0
	if uint32(f) < 132 {
		aJ = -22
		goto m
	}
	base.MemoryFill64(m, n+12, int32(0), int64(132))
	dk = *(*int64)(unsafe.Add(a, uint64(gd)))
	iO = int32(*(*uint8)(unsafe.Add(a, uint64(gd)+8)))
	if iO&1 != 0 {
		goto dd
	}
	ge = n + 12
	dl = 132
	if 281474976710524 < uint64(dk) {
		bn = dl
		goto de
	}
	gf = 0
	m.StepsLeft = b - 1
	gg = Fn355(m, ge, dk, dl)
	a = m.M
	b = m.StepsLeft
	if gg == gf {
		gh = gf
		goto df
	}
	bn = gg
de:
	if bn != 0 {
		goto dg
	}
dh:
	gh = bn
df:
	if base.I32_wrap_i64(gh) != 0 {
		aJ = -14
		goto m
	}
di:
	if !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+18)) >= 1<<48 {
		panic(oob{})
	}
	iP = int32(*(*uint16)(unsafe.Add(a, uint64(n)+16)))
	if iP != 2 {
		aJ = -22
		goto m
	}
	if !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+24)) >= 1<<48 {
		panic(oob{})
	}
	iQ = *(*int32)(unsafe.Add(a, uint64(n)+20))
	*(*int32)(unsafe.Add(a, uint64(n))) = iQ
	iR = *(*int32)(unsafe.Add(a, uint64(n)+12))
	*(*int32)(unsafe.Add(a, uint64(n)+8)) = iR
	if l1 == 42 {
		goto dj
	}
	lL = m.G0
	K = lL - 16
	m.G0 = K
	gi = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	el = *(*int32)(unsafe.Add(a, uint64(n)))
	m.StepsLeft = b - 1
	iT = Fn1486(m, 12092552)
	a = m.M
	b = m.StepsLeft
	if iT != 0 {
		goto ah
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[88]) {
		panic(oob{})
	}
	iU = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if iU != 0 {
		goto ah
	}
	iV = 1
	*(*uint8)(unsafe.Add(a, _consts[89])) = uint8(iV)
	gj = 948528
	if guarded && uint64(K) >= m.MaxMem || !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(K))) = gj
	em = 2446
	if !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(K)+8)) = em
	m.StepsLeft = b - 1
	Fn427(m, gj, em, 948544, K)
	a = m.M
	b = m.StepsLeft
ah:
	m.StepsLeft = b - 1
	lM = Fn14575(m, gi, n)
	a = m.M
	b = m.StepsLeft
	cS = *(*int32)(unsafe.Add(a, uint64(n+8)))
	if cS != 0 {
		goto ai
	}
	iW = *(*int32)(unsafe.Add(a, uint64(n+4)))
	if iW != 0 {
		goto ai
	}
	if lM == 0 {
		bE = -19
		goto D
	}
ai:
	en = -99
	b9 = l0 + 776
	if !guarded && uint64(b9)|(m.MemSize.Load()-uint64(b9+8)) >= 1<<48 {
		panic(oob{})
	}
	gk = *(*int64)(unsafe.Add(a, uint64(b9)))
	if gk == 0 {
		bE = en
		goto D
	}
	dm = b9
	dn = gk
	bo = dm
	h = dn
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(h+8) >= m.MaxMem || !guarded && uint64(h+8)|(m.MemSize.Load()-uint64(h+8+4)) >= 1<<48 {
		panic(oob{})
	}
	iX = *(*int32)(unsafe.Add(a, uint64(h+8)))
	if iX != el {
		goto E
	}
	if cS != 0 {
		goto dl
	}
	eo = *(*int32)(unsafe.Add(a, uint64(n+4)))
	if eo == 0 {
		goto aj
	}
	if !guarded && uint64(h+12)|(m.MemSize.Load()-uint64(h+12+4)) >= 1<<48 {
		panic(oob{})
	}
	iZ = *(*int32)(unsafe.Add(a, uint64(h+12)))
	if eo != iZ {
		goto E
	}
aj:
	gl = h + 8
	if !guarded && uint64(h+16)|(m.MemSize.Load()-uint64(h+16+4)) >= 1<<48 {
		panic(oob{})
	}
	i0 = *(*int32)(unsafe.Add(a, uint64(h+16)))
	m.StepsLeft = b - 1
	ca = Fn14475(m, gi, i0)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(h+20)|(m.MemSize.Load()-uint64(h+20+4)) >= 1<<48 {
		panic(oob{})
	}
	ep = *(*int32)(unsafe.Add(a, uint64(h+20)))
	cb = h + 24
	if !guarded && uint64(cb)|(m.MemSize.Load()-uint64(cb+8)) >= 1<<48 {
		panic(oob{})
	}
	D = *(*int64)(unsafe.Add(a, uint64(cb)))
	if D == 0 {
		goto dm
	}
	if guarded && uint64(D+4) >= m.MaxMem || !guarded && uint64(D+4)|(m.MemSize.Load()-uint64(D+4+4)) >= 1<<48 {
		panic(oob{})
	}
	i1 = *(*int32)(unsafe.Add(a, uint64(D+4)))
	m.StepsLeft = b - 1
	Fn14578(m, ca, gl, ep, i1, D+24, 0)
	a = m.M
	b = m.StepsLeft
	lN = 0
	*(*int64)(unsafe.Add(a, uint64(cb))) = lN
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+4)) >= 1<<48 {
		panic(oob{})
	}
	i2 = *(*int32)(unsafe.Add(a, uint64(D)))
	i3 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(l0+320))), base.Ui32(i2<<2+24)))
	m.StepsLeft = b - 1
	Fn3108(m, D+8, D)
	a = m.M
	b = m.StepsLeft
dn:
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	lO = *(*int64)(unsafe.Add(a, uint64(h)))
	if guarded && uint64(bo) >= m.MaxMem || !guarded && uint64(bo)|(m.MemSize.Load()-uint64(bo+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bo))) = lO
	if ca != 0 {
		goto do
	}
dp:
	i4 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(l0+320))), base.Ui32(int32(48))))
	m.StepsLeft = b - 1
	Fn3108(m, h+32, h)
	a = m.M
	b = m.StepsLeft
	bE = 0
D:
	m.G0 = K + 16
	aJ = bE
m:
	m.G0 = n + 144
	m.StepsLeft = b - 1
	Fn11975(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12360(m)
	a = m.M
	b = m.StepsLeft
	d = aJ
	goto a
bi:
	*(*int32)(unsafe.Add(a, uint64(c)+136)) = 0
	*(*int64)(unsafe.Add(a, uint64(c)+128)) = 0
	if f != 12 {
		goto B
	}
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+8)) >= 1<<48 {
		panic(oob{})
	}
	ag = *(*int64)(unsafe.Add(a, uint64(l2)))
	if !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+9)) >= 1<<48 {
		panic(oob{})
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+8)))
	if iL&1 != 0 {
		goto dq
	}
	f9 = c + 128
	dj = 12
	if 281474976710644 < uint64(ag) {
		bm = dj
		goto dr
	}
	ga = 0
	m.StepsLeft = b - 1
	gb = Fn355(m, f9, ag, dj)
	a = m.M
	b = m.StepsLeft
	if gb == ga {
		gc = ga
		goto ds
	}
	bm = gb
dr:
	if bm != 0 {
		goto dt
	}
du:
	gc = bm
ds:
	if base.I32_wrap_i64(gc) != 0 {
		bI = -14
		goto l
	}
dv:
	cR = 0
	switch l1 - 37 {
	case 0:
		goto dw
	case 1:
		aR = cR
		aS = 1
		goto f
	case 2:
		goto dx
	default:
	}
	aR = 1
	aS = 0
	goto f
bj:
	if uint32(f) < 16 {
		goto B
	}
	cP = -105
	if guarded && uint64(ab+760) >= m.MaxMem || !guarded && uint64(ab+760)|(m.MemSize.Load()-uint64(ab+760+4)) >= 1<<48 {
		panic(oob{})
	}
	iG = *(*int32)(unsafe.Add(a, uint64(ab+760)))
	if uint32(iG) < uint32(f) {
		bI = cP
		goto l
	}
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+16)) >= 1<<48 {
		panic(oob{})
	}
	lC = *(*int64)(unsafe.Add(a, uint64(l2)+8))
	*(*int64)(unsafe.Add(a, uint64(c)+24)) = lC
	lD = *(*int64)(unsafe.Add(a, uint64(l2)))
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = lD
	f4 = c + 16
	B = base.I64_extend_i32_u(f)
	m.StepsLeft = b - 1
	V = Fn3507(m, B, 1060032)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		H = -12
		goto ak
	}
	dg = *(*int64)(unsafe.Add(a, uint64(f4)))
	iH = int32(*(*uint8)(unsafe.Add(a, uint64(f4)+8)))
	if iH&1 == 0 {
		goto dy
	}
	if B == 0 {
		di = V
		goto F
	}
	base.MemoryCopy64(m, V, dg, B)
	H = V
ak:
	if 18446744073709547521 <= uint64(H) {
		goto dz
	}
	if guarded && uint64(H+12) >= m.MaxMem || !guarded && uint64(H+12)|(m.MemSize.Load()-uint64(H+12+4)) >= 1<<48 {
		panic(oob{})
	}
	cQ = *(*int32)(unsafe.Add(a, uint64(H+12)))
	if 1073741819 < uint32(cQ) {
		cX = cP
		goto C
	}
	if !guarded && uint64(ab+1704)|(m.MemSize.Load()-uint64(ab+1704+4)) >= 1<<48 {
		panic(oob{})
	}
	iK = *(*int32)(unsafe.Add(a, uint64(ab+1704)))
	if uint32(iK) < uint32(cQ) {
		cX = cP
		goto C
	}
	if uint64(base.I64_extend_i32_u(cQ<<2)+16) <= uint64(B) {
		goto cQ
	}
	m.StepsLeft = b - 1
	Fn3483(m, H)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn11975(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12360(m)
	a = m.M
	b = m.StepsLeft
	d = -22
	goto a
bh:
	*(*int32)(unsafe.Add(a, uint64(c)+136)) = 0
	if !guarded && uint64(l0+720)|(m.MemSize.Load()-uint64(l0+720+8)) >= 1<<48 {
		panic(oob{})
	}
	lz = *(*int64)(unsafe.Add(a, uint64(l0+720)))
	fV = 0
	*(*int64)(unsafe.Add(a, uint64(c)+128)) = fV
	if lz&65536 != fV {
		goto dA
	}
	if uint32(f) < 8 {
		goto B
	}
	if 12 <= uint32(f) {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint64(c)+136)) = 0
	*(*int64)(unsafe.Add(a, uint64(c)+128)) = 0
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+8)) >= 1<<48 {
		panic(oob{})
	}
	ay = *(*int64)(unsafe.Add(a, uint64(l2)))
	if !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+9)) >= 1<<48 {
		panic(oob{})
	}
	iF = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+8)))
	if iF&1 != 0 {
		goto dC
	}
	f0 = c + 128
	df = 8
	if 281474976710648 < uint64(ay) {
		bl = df
		goto dD
	}
	f1 = 0
	m.StepsLeft = b - 1
	f2 = Fn355(m, f0, ay, df)
	a = m.M
	b = m.StepsLeft
	if f2 == f1 {
		f3 = f1
		goto dE
	}
	bl = f2
dD:
	if bl != 0 {
		goto dF
	}
dG:
	f3 = bl
dE:
	if base.I32_wrap_i64(f3) == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn11975(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12360(m)
	a = m.M
	b = m.StepsLeft
	d = -14
	goto a
bg:
	*(*int32)(unsafe.Add(a, uint64(c)+136)) = 0
	*(*int64)(unsafe.Add(a, uint64(c)+128)) = 0
	if uint32(f) < 4 {
		goto k
	}
	if !guarded && uint64(l0+494)|(m.MemSize.Load()-uint64(l0+494+2)) >= 1<<48 {
		panic(oob{})
	}
	ix = int32(*(*uint16)(unsafe.Add(a, uint64(l0+494))))
	if ix == 1 {
		goto k
	}
	if 12 <= uint32(f) {
		goto dH
	}
	if 8 <= uint32(f) {
		goto dI
	}
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+8)) >= 1<<48 {
		panic(oob{})
	}
	ax = *(*int64)(unsafe.Add(a, uint64(l2)))
	if !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+9)) >= 1<<48 {
		panic(oob{})
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+8)))
	if iB&1 != 0 {
		goto dJ
	}
	b6 = 4
	fR = c + 128 | b6
	if 281474976710652 < uint64(ax) {
		bj = b6
		goto dK
	}
	fS = 0
	m.StepsLeft = b - 1
	fT = Fn355(m, fR, ax, b6)
	a = m.M
	b = m.StepsLeft
	if fT == fS {
		fU = fS
		goto dL
	}
	bj = fT
dK:
	if bj != 0 {
		goto dM
	}
dN:
	fU = bj
dL:
	if base.I32_wrap_i64(fU) == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn11975(m, l0)
	a = m.M
	b = m.StepsLeft
	d = -14
	goto a
bn:
	if f != 4 {
		goto k
	}
	cO = *(*int32)(unsafe.Add(a, uint64(c)+140))
	if cO == 0 {
		goto dO
	}
	bY = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	ec = 16711935
	ao = base.I32_rotr(cO, int32(24))&ec | base.I32_rotr(cO&ec, int32(8))
	if guarded && uint64(bY+680) >= m.MaxMem || !guarded && uint64(bY+680)|(m.MemSize.Load()-uint64(bY+680+8)) >= 1<<48 {
		panic(oob{})
	}
	bZ = *(*int64)(unsafe.Add(a, uint64(bY+680)))
	if guarded && uint64(bZ+base.I64_extend_i32_u(ao&255)<<3) >= m.MaxMem || !guarded && uint64(bZ+base.I64_extend_i32_u(ao&255)<<3)|(m.MemSize.Load()-uint64(bZ+base.I64_extend_i32_u(ao&255)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	fF = *(*int64)(unsafe.Add(a, uint64(bZ+base.I64_extend_i32_u(ao&255)<<3)))
	if fF == 0 {
		goto dP
	}
	fG = fF - 1104
	if fG == 0 {
		goto dQ
	}
	A = fG
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(A+208) >= m.MaxMem || !guarded && uint64(A+208)|(m.MemSize.Load()-uint64(A+208+4)) >= 1<<48 {
		panic(oob{})
	}
	ir = *(*int32)(unsafe.Add(a, uint64(A+208)))
	if ir == ao {
		goto dS
	}
	if !guarded && uint64(A+1104)|(m.MemSize.Load()-uint64(A+1104+8)) >= 1<<48 {
		panic(oob{})
	}
	fH = *(*int64)(unsafe.Add(a, uint64(A+1104)))
	if fH == 0 {
		goto dT
	}
	fI = fH - 1104
	if fI != 0 {
		A = fI
		goto dR
	}
	J = 0
i:
	if J == 0 {
		goto dU
	}
	ef = m.G2
	m.G2 = 0
	b3 = m.G1
	if guarded && uint64(b3+12) >= m.MaxMem || !guarded && uint64(b3+12)|(m.MemSize.Load()-uint64(b3+12+4)) >= 1<<48 {
		panic(oob{})
	}
	b4 = int64(*(*uint32)(unsafe.Add(a, uint64(b3+12))))
	if guarded && uint64(b4<<3+12018992) >= m.MaxMem || !guarded && uint64(b4<<3+12018992)|(m.MemSize.Load()-uint64(b4<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	lv = *(*int64)(unsafe.Add(a, uint64(b4<<3+12018992)))
	if guarded && uint64(J+1224) >= m.MaxMem || !guarded && uint64(J+1224)|(m.MemSize.Load()-uint64(J+1224+8)) >= 1<<48 {
		panic(oob{})
	}
	lw = *(*int64)(unsafe.Add(a, uint64(J+1224)))
	bg = lv + lw
	if guarded && uint64(bg) >= m.MaxMem || !guarded && uint64(bg)|(m.MemSize.Load()-uint64(bg+4)) >= 1<<48 {
		panic(oob{})
	}
	iu = *(*int32)(unsafe.Add(a, uint64(bg)))
	eg = 1
	*(*int32)(unsafe.Add(a, uint64(bg))) = iu - eg
	if ef != eg {
		goto al
	}
	b5 = m.G3
	if guarded && uint64(b5) >= m.MaxMem || !guarded && uint64(b5)|(m.MemSize.Load()-uint64(b5+4)) >= 1<<48 {
		panic(oob{})
	}
	iv = *(*int32)(unsafe.Add(a, uint64(b5)))
	if iv == 0 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
dV:
	if guarded && uint64(l0+20) >= m.MaxMem || !guarded && uint64(l0+20)|(m.MemSize.Load()-uint64(l0+20+4)) >= 1<<48 {
		panic(oob{})
	}
	iw = *(*int32)(unsafe.Add(a, uint64(l0+20)))
	if iw != 0 {
		goto dW
	}
	if !guarded && uint64(l0+756)|(m.MemSize.Load()-uint64(l0+756+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0+756))) = ao
	m.StepsLeft = b - 1
	Fn11975(m, l0)
	a = m.M
	b = m.StepsLeft
	d = g
	goto a
bf:
	if !guarded && uint64(l0+720)|(m.MemSize.Load()-uint64(l0+720+8)) >= 1<<48 {
		panic(oob{})
	}
	lq = *(*int64)(unsafe.Add(a, uint64(l0+720)))
	fE = lq & 128
	in = *(*int32)(unsafe.Add(a, uint64(c)+140))
	if in != 0 {
		goto dX
	}
	if fE == 0 {
		aQ = g
		goto g
	}
	bX = l0 + 753
	if !guarded && uint64(bX)|(m.MemSize.Load()-uint64(bX+1)) >= 1<<48 {
		panic(oob{})
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint64(bX))))
	if eb != 0 {
		goto dY
	}
dZ:
	ls = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(l0+720))), base.Ui64(int64(-129))))
	m.StepsLeft = b - 1
	Fn11975(m, l0)
	a = m.M
	b = m.StepsLeft
	d = g
	goto a
bd:
	*(*int64)(unsafe.Add(a, uint64(c)+128)) = 0
	if 40 < uint32(f) {
		goto k
	}
	bd = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+16)) >= 1<<48 {
		panic(oob{})
	}
	lh = *(*int64)(unsafe.Add(a, uint64(l2)+8))
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = lh
	li = *(*int64)(unsafe.Add(a, uint64(l2)))
	*(*int64)(unsafe.Add(a, uint64(c))) = li
	fA = c + 128
	lj = m.G0
	ac = lj - 16
	m.G0 = ac
	m.StepsLeft = b - 1
	l = Fn3506(m, base.I64_extend_i32_s((f+3)&-4)+32, 3520)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		R = -12
		goto n
	}
	if f == 0 {
		goto d0
	}
	fB = l + 32
	fC = *(*int64)(unsafe.Add(a, uint64(c)))
	ad = base.I64_extend_i32_s(f)
	h7 = int32(*(*uint8)(unsafe.Add(a, uint64(c)+8)))
	if h7&1 == 0 {
		goto d1
	}
	if ad == 0 {
		goto am
	}
	base.MemoryCopy64(m, fB, fC, ad)
am:
	if f&3 == 0 {
		goto d2
	}
	w = l + 32
	d6 = 0
	if guarded && uint64(w+ad) >= m.MaxMem || !guarded && uint64(w+ad)|(m.MemSize.Load()-uint64(w+ad+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(w+ad))) = uint8(d6)
	al = f + 1
	if al&3 == d6 {
		aG = al
		goto G
	}
	d7 = 0
	if guarded && uint64(w+base.I64_extend_i32_s(al)) >= m.MaxMem || !guarded && uint64(w+base.I64_extend_i32_s(al))|(m.MemSize.Load()-uint64(w+base.I64_extend_i32_s(al)+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(w+base.I64_extend_i32_s(al)))) = uint8(d7)
	am = f + 2
	if am&3 == d7 {
		aG = am
		goto G
	}
	d8 = 0
	if guarded && uint64(w+base.I64_extend_i32_s(am)) >= m.MaxMem || !guarded && uint64(w+base.I64_extend_i32_s(am))|(m.MemSize.Load()-uint64(w+base.I64_extend_i32_s(am)+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(w+base.I64_extend_i32_s(am)))) = uint8(d8)
	d9 = 3
	an = f + d9
	if an&d9 == d8 {
		aG = an
		goto G
	}
	ia = 0
	if guarded && uint64(w+base.I64_extend_i32_s(an)) >= m.MaxMem || !guarded && uint64(w+base.I64_extend_i32_s(an))|(m.MemSize.Load()-uint64(w+base.I64_extend_i32_s(an)+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(w+base.I64_extend_i32_s(an)))) = uint8(ia)
	aG = f + 4
G:
	if guarded && uint64(l+24) >= m.MaxMem || !guarded && uint64(l+24)|(m.MemSize.Load()-uint64(l+24+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l+24))) = uint8(aG)
	if aG == 0 {
		goto H
	}
d3:
	ea = 0
	if guarded && uint64(ac) >= m.MaxMem || !guarded && uint64(ac)|(m.MemSize.Load()-uint64(ac+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(ac)+12)) = ea
	m.StepsLeft = b - 1
	ib = Fn14018(m, bd, l+16, 0, ac+12)
	a = m.M
	b = m.StepsLeft
	if ib == ea {
		goto H
	}
	m.StepsLeft = b - 1
	Fn3483(m, l)
	a = m.M
	b = m.StepsLeft
	R = -22
n:
	m.G0 = ac + 16
	if R != 0 {
		aQ = R
		goto g
	}
	bT = l0 + 736
	if !guarded && uint64(bT)|(m.MemSize.Load()-uint64(bT+8)) >= 1<<48 {
		panic(oob{})
	}
	U = *(*int64)(unsafe.Add(a, uint64(bT)))
	ln = *(*int64)(unsafe.Add(a, uint64(l0+720)))
	if ln&65536 != 0 {
		goto d4
	}
d5:
	lp = *(*int64)(unsafe.Add(a, uint64(c)+128))
	*(*int64)(unsafe.Add(a, uint64(bT))) = lp
	if U == 0 {
		aQ = R
		goto g
	}
	m.StepsLeft = b - 1
	Fn3108(m, U, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn11975(m, l0)
	a = m.M
	b = m.StepsLeft
	d = R
	goto a
H:
	if guarded && uint64(l+25) >= m.MaxMem || !guarded && uint64(l+25)|(m.MemSize.Load()-uint64(l+25+1)) >= 1<<48 {
		panic(oob{})
	}
	ic = int32(*(*uint8)(unsafe.Add(a, uint64(l+25))))
	if ic == 0 {
		goto an
	}
	if guarded && uint64(bd+120) >= m.MaxMem || !guarded && uint64(bd+120)|(m.MemSize.Load()-uint64(bd+120+8)) >= 1<<48 {
		panic(oob{})
	}
	ll = *(*int64)(unsafe.Add(a, uint64(bd+120)))
	m.StepsLeft = b - 1
	id = Fn532(m, ll, 13)
	a = m.M
	b = m.StepsLeft
	if id != 0 {
		goto an
	}
	m.StepsLeft = b - 1
	Fn3483(m, l)
	a = m.M
	b = m.StepsLeft
	R = -1
	goto n
d0:
	h6 = 0
	if guarded && uint64(l+24) >= m.MaxMem || !guarded && uint64(l+24)|(m.MemSize.Load()-uint64(l+24+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l+24))) = uint8(h6)
	goto H
I:
	m.StepsLeft = b - 1
	Fn3483(m, l)
	a = m.M
	b = m.StepsLeft
	R = -14
	goto n
d6:
	m.StepsLeft = b - 1
	lk = Fn8766(m, fB, fC, ad)
	a = m.M
	b = m.StepsLeft
	if base.I32_wrap_i64(lk) != 0 {
		goto I
	}
	goto am
d1:
	if 0 <= f {
		goto d6
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[98]) {
		panic(oob{})
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if h8 != 0 {
		goto I
	}
	h9 = 1
	*(*uint8)(unsafe.Add(a, _consts[99])) = uint8(h9)
	fD = 0
	m.StepsLeft = b - 1
	Fn427(m, 937390, 57, fD, fD)
	a = m.M
	b = m.StepsLeft
	goto I
d2:
	if guarded && uint64(l+24) >= m.MaxMem || !guarded && uint64(l+24)|(m.MemSize.Load()-uint64(l+24+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l+24))) = uint8(f)
	goto d3
an:
	lm = *(*int64)(unsafe.Add(a, uint64(fA)))
	m.StepsLeft = b - 1
	Fn3483(m, lm)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(fA))) = l
	R = 0
	goto n
d4:
	if U != 0 {
		goto d7
	}
d8:
	be = *(*int64)(unsafe.Add(a, uint64(c)+128))
	if be != 0 {
		goto d9
	}
ea:
	if !guarded && uint64(l0+1120)|(m.MemSize.Load()-uint64(l0+1120+4)) >= 1<<48 {
		panic(oob{})
	}
	il = *(*int32)(unsafe.Add(a, uint64(l0+1120)))
	if !guarded && uint64(l0+1160)|(m.MemSize.Load()-uint64(l0+1160+8)) >= 1<<48 {
		panic(oob{})
	}
	lo = *(*int64)(unsafe.Add(a, uint64(l0+1160)))
	m.StepsLeft = b - 1
	im = m.T0[lo].(func(*base.Module, int64, int32) int32)(m, l0, il)
	a = m.M
	b = m.StepsLeft
	goto d5
d7:
	bU = l0 + 1174
	if !guarded && uint64(bU)|(m.MemSize.Load()-uint64(bU+2)) >= 1<<48 {
		panic(oob{})
	}
	ie = int32(*(*uint16)(unsafe.Add(a, uint64(bU))))
	if guarded && uint64(U+24) >= m.MaxMem || !guarded && uint64(U+24)|(m.MemSize.Load()-uint64(U+24+1)) >= 1<<48 {
		panic(oob{})
	}
	ig = int32(*(*uint8)(unsafe.Add(a, uint64(U+24))))
	ih = ie - ig
	*(*uint16)(unsafe.Add(a, uint64(bU))) = uint16(ih)
	goto d8
d9:
	bV = l0 + 1174
	if !guarded && uint64(bV)|(m.MemSize.Load()-uint64(bV+2)) >= 1<<48 {
		panic(oob{})
	}
	ii = int32(*(*uint16)(unsafe.Add(a, uint64(bV))))
	if guarded && uint64(be+24) >= m.MaxMem || !guarded && uint64(be+24)|(m.MemSize.Load()-uint64(be+24+1)) >= 1<<48 {
		panic(oob{})
	}
	ij = int32(*(*uint8)(unsafe.Add(a, uint64(be+24))))
	ik = ii + ij
	*(*uint16)(unsafe.Add(a, uint64(bV))) = uint16(ik)
	goto ea
dX:
	if fE != 0 {
		aQ = g
		goto g
	}
	bW = l0 + 753
	if !guarded && uint64(bW)|(m.MemSize.Load()-uint64(bW+1)) >= 1<<48 {
		panic(oob{})
	}
	io = int32(*(*uint8)(unsafe.Add(a, uint64(bW))))
	ip = io + 1
	*(*uint8)(unsafe.Add(a, uint64(bW))) = uint8(ip)
	lr = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(l0+720))), base.Ui64(int64(128))))
	m.StepsLeft = b - 1
	Fn11975(m, l0)
	a = m.M
	b = m.StepsLeft
	d = g
	goto a
dY:
	iq = eb - 1
	*(*uint8)(unsafe.Add(a, uint64(bX))) = uint8(iq)
	goto dZ
dO:
	if !guarded && uint64(l0+756)|(m.MemSize.Load()-uint64(l0+756+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0+756))) = 0
	m.StepsLeft = b - 1
	Fn11975(m, l0)
	a = m.M
	b = m.StepsLeft
	d = g
	goto a
dP:
	J = 0
	goto i
dQ:
	J = 0
	goto i
dS:
	ed = m.G2
	m.G2 = 0
	b0 = m.G1
	if guarded && uint64(b0+12) >= m.MaxMem || !guarded && uint64(b0+12)|(m.MemSize.Load()-uint64(b0+12+4)) >= 1<<48 {
		panic(oob{})
	}
	b1 = int64(*(*uint32)(unsafe.Add(a, uint64(b0+12))))
	if guarded && uint64(b1<<3+12018992) >= m.MaxMem || !guarded && uint64(b1<<3+12018992)|(m.MemSize.Load()-uint64(b1<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	lt = *(*int64)(unsafe.Add(a, uint64(b1<<3+12018992)))
	if !guarded && uint64(A+1224)|(m.MemSize.Load()-uint64(A+1224+8)) >= 1<<48 {
		panic(oob{})
	}
	lu = *(*int64)(unsafe.Add(a, uint64(A+1224)))
	bf = lt + lu
	if guarded && uint64(bf) >= m.MaxMem || !guarded && uint64(bf)|(m.MemSize.Load()-uint64(bf+4)) >= 1<<48 {
		panic(oob{})
	}
	is = *(*int32)(unsafe.Add(a, uint64(bf)))
	ee = 1
	*(*int32)(unsafe.Add(a, uint64(bf))) = is + ee
	if ed != ee {
		goto ao
	}
	b2 = m.G3
	if guarded && uint64(b2) >= m.MaxMem || !guarded && uint64(b2)|(m.MemSize.Load()-uint64(b2+4)) >= 1<<48 {
		panic(oob{})
	}
	it = *(*int32)(unsafe.Add(a, uint64(b2)))
	if it == 0 {
		goto ao
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
	J = A
	goto i
dT:
	J = 0
	goto i
ao:
	m.G2 = ed
	J = A
	goto i
dU:
	m.StepsLeft = b - 1
	Fn11975(m, l0)
	a = m.M
	b = m.StepsLeft
	d = -99
	goto a
al:
	m.G2 = ef
	goto dV
dW:
	m.StepsLeft = b - 1
	Fn11975(m, l0)
	a = m.M
	b = m.StepsLeft
	d = -22
	goto a
dH:
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+8)) >= 1<<48 {
		panic(oob{})
	}
	ae = *(*int64)(unsafe.Add(a, uint64(l2)))
	if !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+9)) >= 1<<48 {
		panic(oob{})
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+8)))
	if iy&1 != 0 {
		goto eb
	}
	fJ = c + 128
	dc = 12
	if 281474976710644 < uint64(ae) {
		bh = dc
		goto ec
	}
	fK = 0
	m.StepsLeft = b - 1
	fL = Fn355(m, fJ, ae, dc)
	a = m.M
	b = m.StepsLeft
	if fL == fK {
		fM = fK
		goto ed
	}
	bh = fL
ec:
	if bh != 0 {
		goto ee
	}
ef:
	fM = bh
ed:
	if base.I32_wrap_i64(fM) == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn11975(m, l0)
	a = m.M
	b = m.StepsLeft
	d = -14
	goto a
eb:
	if guarded && uint64(ae) >= m.MaxMem || !guarded && uint64(ae)|(m.MemSize.Load()-uint64(ae+12)) >= 1<<48 {
		panic(oob{})
	}
	iz = *(*int32)(unsafe.Add(a, uint64(ae)+8))
	*(*int32)(unsafe.Add(a, uint64(c)+136)) = iz
	lx = *(*int64)(unsafe.Add(a, uint64(ae)))
	*(*int64)(unsafe.Add(a, uint64(c)+128)) = lx
	goto d
ee:
	base.MemoryFill64(m, fJ+(dc-bh), int32(0), bh)
	goto ef
dI:
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+8)) >= 1<<48 {
		panic(oob{})
	}
	aw = *(*int64)(unsafe.Add(a, uint64(l2)))
	if !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+9)) >= 1<<48 {
		panic(oob{})
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+8)))
	if iA&1 != 0 {
		goto eg
	}
	fN = c + 128
	dd = 8
	if 281474976710648 < uint64(aw) {
		bi = dd
		goto eh
	}
	fO = 0
	m.StepsLeft = b - 1
	fP = Fn355(m, fN, aw, dd)
	a = m.M
	b = m.StepsLeft
	if fP == fO {
		fQ = fO
		goto ei
	}
	bi = fP
eh:
	if bi != 0 {
		goto ej
	}
ek:
	fQ = bi
ei:
	if base.I32_wrap_i64(fQ) == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn11975(m, l0)
	a = m.M
	b = m.StepsLeft
	d = -14
	goto a
eg:
	if guarded && uint64(aw) >= m.MaxMem || !guarded && uint64(aw)|(m.MemSize.Load()-uint64(aw+8)) >= 1<<48 {
		panic(oob{})
	}
	ly = *(*int64)(unsafe.Add(a, uint64(aw)))
	*(*int64)(unsafe.Add(a, uint64(c)+128)) = ly
	goto d
ej:
	base.MemoryFill64(m, fN+(dd-bi), int32(0), bi)
	goto ek
dJ:
	if guarded && uint64(ax) >= m.MaxMem || !guarded && uint64(ax)|(m.MemSize.Load()-uint64(ax+4)) >= 1<<48 {
		panic(oob{})
	}
	iC = *(*int32)(unsafe.Add(a, uint64(ax)))
	*(*int32)(unsafe.Add(a, uint64(c)+132)) = iC
	goto d
dM:
	base.MemoryFill64(m, fR+(b6-bj), int32(0), bj)
	goto dN
dA:
	m.StepsLeft = b - 1
	Fn11975(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12360(m)
	a = m.M
	b = m.StepsLeft
	d = -71
	goto a
dB:
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+8)) >= 1<<48 {
		panic(oob{})
	}
	af = *(*int64)(unsafe.Add(a, uint64(l2)))
	if !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+9)) >= 1<<48 {
		panic(oob{})
	}
	iD = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+8)))
	if iD&1 != 0 {
		goto el
	}
	fW = c + 128
	de = 12
	if 281474976710644 < uint64(af) {
		bk = de
		goto em
	}
	fX = 0
	m.StepsLeft = b - 1
	fY = Fn355(m, fW, af, de)
	a = m.M
	b = m.StepsLeft
	if fY == fX {
		fZ = fX
		goto en
	}
	bk = fY
em:
	if bk != 0 {
		goto eo
	}
ep:
	fZ = bk
en:
	if base.I32_wrap_i64(fZ) == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn11975(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12360(m)
	a = m.M
	b = m.StepsLeft
	d = -14
	goto a
el:
	if guarded && uint64(af) >= m.MaxMem || !guarded && uint64(af)|(m.MemSize.Load()-uint64(af+12)) >= 1<<48 {
		panic(oob{})
	}
	iE = *(*int32)(unsafe.Add(a, uint64(af)+8))
	*(*int32)(unsafe.Add(a, uint64(c)+136)) = iE
	lA = *(*int64)(unsafe.Add(a, uint64(af)))
	*(*int64)(unsafe.Add(a, uint64(c)+128)) = lA
	goto j
eo:
	base.MemoryFill64(m, fW+(de-bk), int32(0), bk)
	goto ep
dC:
	if guarded && uint64(ay) >= m.MaxMem || !guarded && uint64(ay)|(m.MemSize.Load()-uint64(ay+8)) >= 1<<48 {
		panic(oob{})
	}
	lB = *(*int64)(unsafe.Add(a, uint64(ay)))
	*(*int64)(unsafe.Add(a, uint64(c)+128)) = lB
	goto j
dF:
	base.MemoryFill64(m, f0+(df-bl), int32(0), bl)
	goto dG
F:
	H = di
	goto ak
J:
	if base.I32_wrap_i64(dh) == 0 {
		di = V
		goto F
	}
	m.StepsLeft = b - 1
	Fn3483(m, V)
	a = m.M
	b = m.StepsLeft
	di = -14
	goto F
eq:
	if 281474976710656 < uint64(B) {
		az = B
		goto ap
	}
	if uint64(281474976710656-B) < uint64(dg) {
		az = B
		goto ap
	}
	f6 = 0
	m.StepsLeft = b - 1
	f7 = Fn355(m, V, dg, B)
	a = m.M
	b = m.StepsLeft
	if f7 == f6 {
		f8 = f6
		goto er
	}
	az = f7
ap:
	if az != 0 {
		goto es
	}
et:
	f8 = az
er:
	dh = f8
	goto J
dy:
	if uint64(B) < 2147483648 {
		goto eq
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[96]) {
		panic(oob{})
	}
	iI = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if iI != 0 {
		dh = B
		goto J
	}
	iJ = 1
	*(*uint8)(unsafe.Add(a, _consts[100])) = uint8(iJ)
	f5 = 0
	m.StepsLeft = b - 1
	Fn427(m, 937716, 57, f5, f5)
	a = m.M
	b = m.StepsLeft
	dh = B
	goto J
es:
	base.MemoryFill64(m, V+(B-az), int32(0), az)
	goto et
dz:
	m.StepsLeft = b - 1
	Fn11975(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12360(m)
	a = m.M
	b = m.StepsLeft
	d = base.I32_wrap_i64(H)
	goto a
dq:
	if guarded && uint64(ag) >= m.MaxMem || !guarded && uint64(ag)|(m.MemSize.Load()-uint64(ag+12)) >= 1<<48 {
		panic(oob{})
	}
	iM = *(*int32)(unsafe.Add(a, uint64(ag)+8))
	*(*int32)(unsafe.Add(a, uint64(c)+136)) = iM
	lE = *(*int64)(unsafe.Add(a, uint64(ag)))
	*(*int64)(unsafe.Add(a, uint64(c)+128)) = lE
	goto dv
dt:
	base.MemoryFill64(m, f9+(dj-bm), int32(0), bm)
	goto du
eu:
	if aH == 0 {
		aR = aI
		aS = aI
		goto f
	}
	if ej == 0 {
		goto t
	}
	bI = aH
	goto l
dx:
	*(*int32)(unsafe.Add(a, uint64(c)+124)) = 0
	lF = *(*int64)(unsafe.Add(a, uint64(c)+128))
	*(*int64)(unsafe.Add(a, uint64(c)+116)) = lF
	eh = 1
	m.StepsLeft = b - 1
	aH = Fn14574(m, l0, c+116, eh)
	a = m.M
	b = m.StepsLeft
	if aH != -98 {
		goto ev
	}
	ei = 0
ew:
	if ei == 0 {
		goto ex
	}
	ej = eh
	aI = cR
ey:
	if aH != -98 {
		goto eu
	}
	aR = aI
	aS = aI
	goto f
dw:
	aR = cR
	aS = 0
	goto f
ev:
	ei = aH
	goto ew
ex:
	ej = 0
	aI = 1
	goto ey
ag:
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+16)) >= 1<<48 {
		panic(oob{})
	}
	lP = *(*int64)(unsafe.Add(a, uint64(l2)+8))
	*(*int64)(unsafe.Add(a, uint64(c)+40)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint64(l2)))
	*(*int64)(unsafe.Add(a, uint64(c)+32)) = lQ
	gn = c + 32
	lR = m.G0
	o = lR - 160
	m.G0 = o
	if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+156)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(o)+152)) = 0
	if uint32(f) < 136 {
		aK = -22
		goto o
	}
	base.MemoryFill64(m, o+8, int32(0), int64(136))
	do = *(*int64)(unsafe.Add(a, uint64(gn)))
	i5 = int32(*(*uint8)(unsafe.Add(a, uint64(gn)+8)))
	if i5&1 != 0 {
		goto ez
	}
	gp = o + 8
	dp = 136
	if 281474976710520 < uint64(do) {
		bp = dp
		goto eA
	}
	gq = 0
	m.StepsLeft = b - 1
	gr = Fn355(m, gp, do, dp)
	a = m.M
	b = m.StepsLeft
	if gr == gq {
		gs = gq
		goto eB
	}
	bp = gr
eA:
	if bp != 0 {
		goto eC
	}
eD:
	gs = bp
eB:
	if base.I32_wrap_i64(gs) != 0 {
		aK = -14
		goto o
	}
eE:
	i6 = int32(*(*uint16)(unsafe.Add(a, uint64(o)+16)))
	if i6 != 2 {
		aK = -22
		goto o
	}
	i7 = *(*int32)(unsafe.Add(a, uint64(o)+20))
	*(*int32)(unsafe.Add(a, uint64(o)+148)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint64(o)+8))
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+160)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(o)+156)) = i8
	if l1 == 42 {
		goto eF
	}
	gt = o + 148
	lS = m.G0
	L = lS - 16
	m.G0 = L
	gu = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	er = *(*int32)(unsafe.Add(a, uint64(gt)))
	m.StepsLeft = b - 1
	ja = Fn1486(m, 12092552)
	a = m.M
	b = m.StepsLeft
	if ja != 0 {
		goto aq
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[88]) {
		panic(oob{})
	}
	jb = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if jb != 0 {
		goto aq
	}
	jc = 1
	*(*uint8)(unsafe.Add(a, _consts[89])) = uint8(jc)
	gv = 948528
	if guarded && uint64(L) >= m.MaxMem || !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(L))) = gv
	es = 2446
	if !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(L)+8)) = es
	m.StepsLeft = b - 1
	Fn427(m, gv, es, 948544, L)
	a = m.M
	b = m.StepsLeft
aq:
	m.StepsLeft = b - 1
	lT = Fn14575(m, gu, gt)
	a = m.M
	b = m.StepsLeft
	cT = *(*int32)(unsafe.Add(a, uint64(o+156)))
	if cT != 0 {
		goto ar
	}
	jd = *(*int32)(unsafe.Add(a, uint64(o+152)))
	if jd != 0 {
		goto ar
	}
	if lT == 0 {
		bF = -19
		goto K
	}
ar:
	et = -99
	cc = l0 + 776
	if !guarded && uint64(cc)|(m.MemSize.Load()-uint64(cc+8)) >= 1<<48 {
		panic(oob{})
	}
	gw = *(*int64)(unsafe.Add(a, uint64(cc)))
	if gw == 0 {
		bF = et
		goto K
	}
	dq = cc
	dr = gw
	bq = dq
	i = dr
eG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(i+8) >= m.MaxMem || !guarded && uint64(i+8)|(m.MemSize.Load()-uint64(i+8+4)) >= 1<<48 {
		panic(oob{})
	}
	je = *(*int32)(unsafe.Add(a, uint64(i+8)))
	if je != er {
		goto L
	}
	if cT != 0 {
		goto eH
	}
	eu = *(*int32)(unsafe.Add(a, uint64(o+152)))
	if eu == 0 {
		goto as
	}
	if !guarded && uint64(i+12)|(m.MemSize.Load()-uint64(i+12+4)) >= 1<<48 {
		panic(oob{})
	}
	jg = *(*int32)(unsafe.Add(a, uint64(i+12)))
	if eu != jg {
		goto L
	}
as:
	gx = i + 8
	if !guarded && uint64(i+16)|(m.MemSize.Load()-uint64(i+16+4)) >= 1<<48 {
		panic(oob{})
	}
	jh = *(*int32)(unsafe.Add(a, uint64(i+16)))
	m.StepsLeft = b - 1
	cd = Fn14475(m, gu, jh)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(i+20)|(m.MemSize.Load()-uint64(i+20+4)) >= 1<<48 {
		panic(oob{})
	}
	ev = *(*int32)(unsafe.Add(a, uint64(i+20)))
	ce = i + 24
	if !guarded && uint64(ce)|(m.MemSize.Load()-uint64(ce+8)) >= 1<<48 {
		panic(oob{})
	}
	E = *(*int64)(unsafe.Add(a, uint64(ce)))
	if E == 0 {
		goto eI
	}
	if guarded && uint64(E+4) >= m.MaxMem || !guarded && uint64(E+4)|(m.MemSize.Load()-uint64(E+4+4)) >= 1<<48 {
		panic(oob{})
	}
	ji = *(*int32)(unsafe.Add(a, uint64(E+4)))
	m.StepsLeft = b - 1
	Fn14578(m, cd, gx, ev, ji, E+24, 0)
	a = m.M
	b = m.StepsLeft
	lU = 0
	*(*int64)(unsafe.Add(a, uint64(ce))) = lU
	if guarded && uint64(E) >= m.MaxMem || !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+4)) >= 1<<48 {
		panic(oob{})
	}
	jj = *(*int32)(unsafe.Add(a, uint64(E)))
	jk = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(l0+320))), base.Ui32(jj<<2+24)))
	m.StepsLeft = b - 1
	Fn3108(m, E+8, E)
	a = m.M
	b = m.StepsLeft
eJ:
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
		panic(oob{})
	}
	lV = *(*int64)(unsafe.Add(a, uint64(i)))
	if guarded && uint64(bq) >= m.MaxMem || !guarded && uint64(bq)|(m.MemSize.Load()-uint64(bq+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bq))) = lV
	if cd != 0 {
		goto eK
	}
eL:
	jl = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(l0+320))), base.Ui32(int32(48))))
	m.StepsLeft = b - 1
	Fn3108(m, i+32, i)
	a = m.M
	b = m.StepsLeft
	bF = 0
K:
	m.G0 = L + 16
	aK = bF
o:
	m.G0 = o + 160
	m.StepsLeft = b - 1
	Fn11975(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12360(m)
	a = m.M
	b = m.StepsLeft
	d = aK
	goto a
db:
	if !guarded && uint64(ah+16368)|(m.MemSize.Load()-uint64(ah+16368+4)) >= 1<<48 {
		panic(oob{})
	}
	iN = *(*int32)(unsafe.Add(a, uint64(ah+16368)))
	ek = base.B2i32(iN != 0)
	goto dc
dd:
	base.MemoryCopy64(m, n+12, dk, int64(132))
	goto di
dg:
	base.MemoryFill64(m, ge+(dl-bn), int32(0), bn)
	goto dh
dj:
	m.StepsLeft = b - 1
	iS = Fn14574(m, l0, n, 0)
	a = m.M
	b = m.StepsLeft
	aJ = iS
	goto m
eM:
	bE = en
	goto D
E:
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	gm = *(*int64)(unsafe.Add(a, uint64(h)))
	if gm != 0 {
		dm = h
		dn = gm
		bo = dm
		h = dn
		goto dk
	}
	goto eM
dl:
	if !guarded && uint64(h+16)|(m.MemSize.Load()-uint64(h+16+4)) >= 1<<48 {
		panic(oob{})
	}
	iY = *(*int32)(unsafe.Add(a, uint64(h+16)))
	if iY == cS {
		goto aj
	}
	goto E
dm:
	eq = 0
	m.StepsLeft = b - 1
	Fn14578(m, ca, gl, ep, eq, 0, eq)
	a = m.M
	b = m.StepsLeft
	goto dn
do:
	m.StepsLeft = b - 1
	Fn14563(m, ca, el)
	a = m.M
	b = m.StepsLeft
	goto dp
ez:
	base.MemoryCopy64(m, o+8, do, int64(136))
	goto eE
eC:
	base.MemoryFill64(m, gp+(dp-bp), int32(0), bp)
	goto eD
eF:
	m.StepsLeft = b - 1
	i9 = Fn14574(m, l0, o+148, 0)
	a = m.M
	b = m.StepsLeft
	aK = i9
	goto o
eN:
	bF = et
	goto K
L:
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
		panic(oob{})
	}
	gy = *(*int64)(unsafe.Add(a, uint64(i)))
	if gy != 0 {
		dq = i
		dr = gy
		bq = dq
		i = dr
		goto eG
	}
	goto eN
eH:
	if !guarded && uint64(i+16)|(m.MemSize.Load()-uint64(i+16+4)) >= 1<<48 {
		panic(oob{})
	}
	jf = *(*int32)(unsafe.Add(a, uint64(i+16)))
	if jf == cT {
		goto as
	}
	goto L
eI:
	ew = 0
	m.StepsLeft = b - 1
	Fn14578(m, cd, gx, ev, ew, 0, ew)
	a = m.M
	b = m.StepsLeft
	goto eJ
eK:
	m.StepsLeft = b - 1
	Fn14563(m, cd, er)
	a = m.M
	b = m.StepsLeft
	goto eL
M:
	eA = -99
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+26)) >= 1<<48 {
		panic(oob{})
	}
	jo = int32(*(*uint16)(unsafe.Add(a, uint64(e)+24)))
	if jo != 2 {
		S = eA
		goto c
	}
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+154)) >= 1<<48 {
		panic(oob{})
	}
	jp = int32(*(*uint16)(unsafe.Add(a, uint64(e)+152)))
	if jp != 2 {
		S = eA
		goto c
	}
	eB = *(*int32)(unsafe.Add(a, uint64(e)+28))
	*(*int32)(unsafe.Add(a, uint64(e))) = eB
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+160)) >= 1<<48 {
		panic(oob{})
	}
	jq = *(*int32)(unsafe.Add(a, uint64(e)+156))
	*(*int32)(unsafe.Add(a, uint64(e)+8)) = jq
	bG = 0
	*(*int32)(unsafe.Add(a, uint64(e)+4)) = bG
	switch l1 - 43 {
	case 0:
		aN = 1
		aO = bG
		goto p
	case 1:
		goto eO
	default:
	case 3:
		goto eP
	}
	aN = 0
	aO = 1
p:
	jt = *(*int32)(unsafe.Add(a, uint64(e)+16))
	m.StepsLeft = b - 1
	ju = Fn14579(m, aN, aO, l0, e, jt)
	a = m.M
	b = m.StepsLeft
	S = ju
	goto c
af:
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+288)) >= 1<<48 {
		panic(oob{})
	}
	jn = *(*int32)(unsafe.Add(a, uint64(e)+284))
	*(*int32)(unsafe.Add(a, uint64(e)+16)) = jn
	gI = 128
	base.MemoryCopy64(m, e+24, e+288, gI)
	base.MemoryCopy64(m, e+152, e+416, gI)
	goto M
ae:
	if f != 264 {
		goto eQ
	}
	if ey&1 != 0 {
		goto eR
	}
	gE = e + 16
	dt = 264
	if 281474976710392 < uint64(aA) {
		bt = dt
		goto eS
	}
	gF = 0
	m.StepsLeft = b - 1
	gG = Fn355(m, gE, aA, dt)
	a = m.M
	b = m.StepsLeft
	if gG == gF {
		gH = gF
		goto eT
	}
	bt = gG
eS:
	if bt != 0 {
		goto eU
	}
eV:
	gH = bt
eT:
	if base.I32_wrap_i64(gH) == 0 {
		goto M
	}
	S = -14
	goto c
c3:
	if !guarded && uint64(ai+16368)|(m.MemSize.Load()-uint64(ai+16368+4)) >= 1<<48 {
		panic(oob{})
	}
	jm = *(*int32)(unsafe.Add(a, uint64(ai+16368)))
	ez = base.B2i32(jm != 0)
	goto c4
c5:
	S = -22
	goto c
c6:
	base.MemoryCopy64(m, e+284, aA, int64(260))
	goto af
c9:
	base.MemoryFill64(m, gA+(ds-bs), int32(0), bs)
	goto da
eQ:
	S = -22
	goto c
eR:
	base.MemoryCopy64(m, e+16, aA, int64(264))
	goto M
eU:
	base.MemoryFill64(m, gE+(dt-bt), int32(0), bt)
	goto eV
eP:
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+292)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e)+288)) = 0
	*(*int32)(unsafe.Add(a, uint64(e)+284)) = eB
	jr = *(*int32)(unsafe.Add(a, uint64(e)+16))
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+296)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e)+292)) = jr
	m.StepsLeft = b - 1
	aL = Fn14574(m, l0, e+284, 1)
	a = m.M
	b = m.StepsLeft
	if aL != -98 {
		goto eW
	}
	eC = 0
eX:
	if eC == 0 {
		goto eY
	}
	aM = bG
eZ:
	if aL == -98 {
		goto e0
	}
	if aL == 0 {
		aN = aM
		aO = aM
		goto p
	}
	S = aL
	goto c
eO:
	aN = 0
	aO = bG
	goto p
eW:
	eC = aL
	goto eX
eY:
	js = *(*int32)(unsafe.Add(a, uint64(e)+292))
	*(*int32)(unsafe.Add(a, uint64(e)+16)) = js
	aM = 1
	goto eZ
e0:
	aN = aM
	aO = aM
	goto p
aa:
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+16)) >= 1<<48 {
		panic(oob{})
	}
	l9 = *(*int64)(unsafe.Add(a, uint64(l2)+8))
	*(*int64)(unsafe.Add(a, uint64(c)+88)) = l9
	ma = *(*int64)(unsafe.Add(a, uint64(l2)))
	*(*int64)(unsafe.Add(a, uint64(c)+80)) = ma
	gP = c + 80
	if uint32(f) < 144 {
		aP = -22
		goto q
	}
	cm = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if guarded && uint64(cm+760) >= m.MaxMem || !guarded && uint64(cm+760)|(m.MemSize.Load()-uint64(cm+760+4)) >= 1<<48 {
		panic(oob{})
	}
	jG = *(*int32)(unsafe.Add(a, uint64(cm+760)))
	if jG < f {
		aP = -105
		goto q
	}
	jH = int32(*(*uint8)(unsafe.Add(a, uint64(gP)+8)))
	dw = *(*int64)(unsafe.Add(a, uint64(gP)))
	F = base.I64_extend_i32_s(f)
	m.StepsLeft = b - 1
	p = Fn3507(m, F, 1060032)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		aP = -12
		goto q
	}
	if jH&1 == 0 {
		goto e1
	}
	if F == 0 {
		goto at
	}
	base.MemoryCopy64(m, p, dw, F)
at:
	if 18446744073709547521 <= uint64(p) {
		gW = p
		goto au
	}
	eI = -105
	if guarded && uint64(p+140) >= m.MaxMem || !guarded && uint64(p+140)|(m.MemSize.Load()-uint64(p+140+4)) >= 1<<48 {
		panic(oob{})
	}
	aa = *(*int32)(unsafe.Add(a, uint64(p+140)))
	if 33554430 < uint32(aa) {
		bH = eI
		goto N
	}
	cn = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if guarded && uint64(cn+1704) >= m.MaxMem || !guarded && uint64(cn+1704)|(m.MemSize.Load()-uint64(cn+1704+4)) >= 1<<48 {
		panic(oob{})
	}
	jK = *(*int32)(unsafe.Add(a, uint64(cn+1704)))
	if uint32(jK) < uint32(aa) {
		bH = eI
		goto N
	}
	if uint64(F) < uint64(base.I64_extend_i32_u(aa<<7)+144) {
		bH = -22
		goto N
	}
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+4)) >= 1<<48 {
		panic(oob{})
	}
	jL = *(*int32)(unsafe.Add(a, uint64(p)))
	jM = *(*int32)(unsafe.Add(a, uint64(p+136)))
	m.StepsLeft = b - 1
	s = Fn3506(m, base.I64_extend_i32_s(aa)<<2+16, 3264)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto e2
	}
	eJ = -99
	jN = int32(*(*uint16)(unsafe.Add(a, uint64(p+8))))
	if jN != 2 {
		cW = eJ
		goto av
	}
	bv = 12
	if guarded && uint64(s+bv) >= m.MaxMem || !guarded && uint64(s+bv)|(m.MemSize.Load()-uint64(s+bv+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(s+bv))) = aa
	if guarded && uint64(s+8) >= m.MaxMem || !guarded && uint64(s+8)|(m.MemSize.Load()-uint64(s+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(s+8))) = jM
	eK = 0
	if guarded && uint64(s+4) >= m.MaxMem || !guarded && uint64(s+4)|(m.MemSize.Load()-uint64(s+4+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(s+4))) = eK
	jO = *(*int32)(unsafe.Add(a, uint64(p+bv)))
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(s))) = jO
	if eK < aa {
		goto e3
	}
e4:
	m.StepsLeft = b - 1
	jR = Fn14582(m, l0, s, jL)
	a = m.M
	b = m.StepsLeft
	cW = jR
av:
	m.StepsLeft = b - 1
	Fn3483(m, s)
	a = m.M
	b = m.StepsLeft
	eL = cW
e5:
	bH = eL
N:
	m.StepsLeft = b - 1
	Fn3483(m, p)
	a = m.M
	b = m.StepsLeft
	aP = bH
q:
	m.StepsLeft = b - 1
	Fn11975(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12360(m)
	a = m.M
	b = m.StepsLeft
	d = aP
	goto a
cV:
	if !guarded && uint64(aj+16368)|(m.MemSize.Load()-uint64(aj+16368+4)) >= 1<<48 {
		panic(oob{})
	}
	jv = *(*int32)(unsafe.Add(a, uint64(aj+16368)))
	eD = base.B2i32(jv != 0)
	goto cW
cX:
	if 281474976710656 < uint64(P) {
		aB = P
		goto aw
	}
	if uint64(281474976710656-P) < uint64(dv) {
		aB = P
		goto aw
	}
	gK = 0
	m.StepsLeft = b - 1
	gL = Fn355(m, du, dv, P)
	a = m.M
	b = m.StepsLeft
	if gL == gK {
		gM = gK
		goto e6
	}
	aB = gL
aw:
	if aB != 0 {
		goto e7
	}
e8:
	gM = aB
e6:
	if base.I32_wrap_i64(gM) == 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn3483(m, u)
	a = m.M
	b = m.StepsLeft
	ap = -14
	goto h
e7:
	base.MemoryFill64(m, du+(P-aB), int32(0), aB)
	goto e8
cY:
	m.StepsLeft = b - 1
	Fn3483(m, u)
	a = m.M
	b = m.StepsLeft
	ap = -22
	goto h
cZ:
	eH = -105
	goto c2
c0:
	if guarded {
		if uint64(u+144) >= m.MaxMem {
			panic(oob{})
		}
	}
	aC = r + 16
	W = u + 144
	gN = base.I64_extend_i32_u(Z)
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(W)|(m.MemSize.Load()-uint64(W+2)) >= 1<<48 {
		panic(oob{})
	}
	jD = int32(*(*uint16)(unsafe.Add(a, uint64(W))))
	if jD != 2 {
		cU = eF
		goto ad
	}
	cl = 4
	if !guarded && uint64(W+cl)|(m.MemSize.Load()-uint64(W+cl+4)) >= 1<<48 {
		panic(oob{})
	}
	jE = *(*int32)(unsafe.Add(a, uint64(W+cl)))
	if guarded && uint64(aC) >= m.MaxMem || !guarded && uint64(aC)|(m.MemSize.Load()-uint64(aC+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aC))) = jE
	gO = gN - 1
	if gO != 0 {
		aC = aC + cl
		W = W + 128
		gN = gO
		goto e9
	}
	goto c1
au:
	aP = base.I32_wrap_i64(gW)
	goto q
O:
	if base.I32_wrap_i64(dx) == 0 {
		goto at
	}
	m.StepsLeft = b - 1
	Fn3483(m, p)
	a = m.M
	b = m.StepsLeft
	gW = -14
	goto au
fa:
	if 281474976710656 < uint64(F) {
		aD = F
		goto ax
	}
	if uint64(281474976710656-F) < uint64(dw) {
		aD = F
		goto ax
	}
	gR = 0
	m.StepsLeft = b - 1
	gS = Fn355(m, p, dw, F)
	a = m.M
	b = m.StepsLeft
	if gS == gR {
		gT = gR
		goto fb
	}
	aD = gS
ax:
	if aD != 0 {
		goto fc
	}
fd:
	gT = aD
fb:
	dx = gT
	goto O
e1:
	if 0 <= f {
		goto fa
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[96]) {
		panic(oob{})
	}
	jI = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if jI != 0 {
		dx = F
		goto O
	}
	jJ = 1
	*(*uint8)(unsafe.Add(a, _consts[100])) = uint8(jJ)
	gQ = 0
	m.StepsLeft = b - 1
	Fn427(m, 937716, 57, gQ, gQ)
	a = m.M
	b = m.StepsLeft
	dx = F
	goto O
fc:
	base.MemoryFill64(m, p+(F-aD), int32(0), aD)
	goto fd
e2:
	eL = -105
	goto e5
e3:
	if guarded {
		if uint64(p+144) >= m.MaxMem {
			panic(oob{})
		}
	}
	aE = s + 16
	X = p + 144
	gU = base.I64_extend_i32_u(aa)
fe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(X)|(m.MemSize.Load()-uint64(X+2)) >= 1<<48 {
		panic(oob{})
	}
	jP = int32(*(*uint16)(unsafe.Add(a, uint64(X))))
	if jP != 2 {
		cW = eJ
		goto av
	}
	co = 4
	if !guarded && uint64(X+co)|(m.MemSize.Load()-uint64(X+co+4)) >= 1<<48 {
		panic(oob{})
	}
	jQ = *(*int32)(unsafe.Add(a, uint64(X+co)))
	if guarded && uint64(aE) >= m.MaxMem || !guarded && uint64(aE)|(m.MemSize.Load()-uint64(aE+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aE))) = jQ
	gV = gU - 1
	if gV != 0 {
		aE = aE + co
		X = X + 128
		gU = gV
		goto fe
	}
	goto e4
cR:
	bx = bw + 44
	if guarded && uint64(bx) >= m.MaxMem || !guarded && uint64(bx)|(m.MemSize.Load()-uint64(bx+4)) >= 1<<48 {
		panic(oob{})
	}
	jS = *(*int32)(unsafe.Add(a, uint64(bx)))
	*(*int32)(unsafe.Add(a, uint64(bx))) = jS | 256
	goto cS
cT:
	eO = -92
	goto cU
bu:
	m.StepsLeft = b - 1
	jV = Fn14574(m, l0, c+128, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn11975(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12360(m)
	a = m.M
	b = m.StepsLeft
	d = jV
	goto a
ff:
	bJ = eS
	goto u
v:
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	g4 = *(*int64)(unsafe.Add(a, uint64(j)))
	if g4 != 0 {
		dy = j
		dz = g4
		by = dy
		j = dz
		goto bv
	}
	goto ff
bw:
	if !guarded && uint64(j+16)|(m.MemSize.Load()-uint64(j+16+4)) >= 1<<48 {
		panic(oob{})
	}
	j1 = *(*int32)(unsafe.Add(a, uint64(j+16)))
	if j1 == cY {
		goto T
	}
	goto v
bx:
	eV = 0
	m.StepsLeft = b - 1
	Fn14578(m, cr, g3, eU, eV, 0, eV)
	a = m.M
	b = m.StepsLeft
	goto by
bz:
	m.StepsLeft = b - 1
	Fn14563(m, cr, eQ)
	a = m.M
	b = m.StepsLeft
	goto bA
ay:
	if !guarded && uint64(l0+764)|(m.MemSize.Load()-uint64(l0+764+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0+764))) = e9
	m.StepsLeft = b - 1
	Fn11975(m, l0)
	a = m.M
	b = m.StepsLeft
	d = g
	goto a
Q:
	e5 = m.G2
	m.G2 = 0
	cD = m.G1
	if guarded && uint64(cD+12) >= m.MaxMem || !guarded && uint64(cD+12)|(m.MemSize.Load()-uint64(cD+12+4)) >= 1<<48 {
		panic(oob{})
	}
	cE = int64(*(*uint32)(unsafe.Add(a, uint64(cD+12))))
	if guarded && uint64(cE<<3+12018992) >= m.MaxMem || !guarded && uint64(cE<<3+12018992)|(m.MemSize.Load()-uint64(cE<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	mq = *(*int64)(unsafe.Add(a, uint64(cE<<3+12018992)))
	if guarded && uint64(bC+1224) >= m.MaxMem || !guarded && uint64(bC+1224)|(m.MemSize.Load()-uint64(bC+1224+8)) >= 1<<48 {
		panic(oob{})
	}
	mr = *(*int64)(unsafe.Add(a, uint64(bC+1224)))
	bD = mq + mr
	if guarded && uint64(bD) >= m.MaxMem || !guarded && uint64(bD)|(m.MemSize.Load()-uint64(bD+4)) >= 1<<48 {
		panic(oob{})
	}
	ki = *(*int32)(unsafe.Add(a, uint64(bD)))
	e6 = 1
	*(*int32)(unsafe.Add(a, uint64(bD))) = ki - e6
	if e5 != e6 {
		goto az
	}
	cF = m.G3
	if guarded && uint64(cF) >= m.MaxMem || !guarded && uint64(cF)|(m.MemSize.Load()-uint64(cF+4)) >= 1<<48 {
		panic(oob{})
	}
	kj = *(*int32)(unsafe.Add(a, uint64(cF)))
	if kj == 0 {
		goto az
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
fg:
	e7 = *(*int32)(unsafe.Add(a, uint64(c)+136))
	if guarded && uint64(l0+20) >= m.MaxMem || !guarded && uint64(l0+20)|(m.MemSize.Load()-uint64(l0+20+4)) >= 1<<48 {
		panic(oob{})
	}
	e8 = *(*int32)(unsafe.Add(a, uint64(l0+20)))
	if e8 == 0 {
		goto aA
	}
	if e7 == e8 {
		goto aA
	}
	m.StepsLeft = b - 1
	Fn11975(m, l0)
	a = m.M
	b = m.StepsLeft
	d = -22
	goto a
fh:
	if guarded && uint64(x+208) >= m.MaxMem || !guarded && uint64(x+208)|(m.MemSize.Load()-uint64(x+208+4)) >= 1<<48 {
		panic(oob{})
	}
	kh = *(*int32)(unsafe.Add(a, uint64(x+208)))
	*(*int32)(unsafe.Add(a, uint64(c)+136)) = kh
	bC = x
	goto Q
bo:
	bK = *(*int32)(unsafe.Add(a, uint64(c)+132))
	if bK == 0 {
		goto fi
	}
	Q = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	mi = m.G0
	k = mi - 112
	m.G0 = k
	if guarded && uint64(Q+1792) >= m.MaxMem || !guarded && uint64(Q+1792)|(m.MemSize.Load()-uint64(Q+1792+8)) >= 1<<48 {
		panic(oob{})
	}
	mj = *(*int64)(unsafe.Add(a, uint64(Q+1792)))
	if guarded && uint64(Q+712) >= m.MaxMem || !guarded && uint64(Q+712)|(m.MemSize.Load()-uint64(Q+712+4)) >= 1<<48 {
		panic(oob{})
	}
	j8 = *(*int32)(unsafe.Add(a, uint64(Q+712)))
	cZ = j8 - 559038733
	eX = 14
	c0 = 0 - base.I32_rotl(cZ, eX)
	c1 = cZ + bK ^ c0 - base.I32_rotl(c0, int32(11))
	c2 = c1 ^ cZ - base.I32_rotl(c1, int32(25))
	c3 = c2 ^ c0 - base.I32_rotl(c2, int32(16))
	eY = c3 ^ c1 - base.I32_rotl(c3, int32(4))
	eZ = eY ^ c2 - base.I32_rotl(eY, eX)
	e0 = 24
	bz = mj + base.I64_extend_i32_u(int32(uint32((eZ^c3-base.I32_rotl(eZ, e0))*1640531527)>>(uint(e0)%32)))<<3
fj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(bz) >= m.MaxMem || !guarded && uint64(bz)|(m.MemSize.Load()-uint64(bz+8)) >= 1<<48 {
		panic(oob{})
	}
	O = *(*int64)(unsafe.Add(a, uint64(bz)))
	if O == 0 {
		goto fk
	}
	if guarded && uint64(O+48) >= m.MaxMem || !guarded && uint64(O+48)|(m.MemSize.Load()-uint64(O+48+4)) >= 1<<48 {
		panic(oob{})
	}
	j9 = *(*int32)(unsafe.Add(a, uint64(O+48)))
	if j9 != bK {
		bz = O
		goto fj
	}
	if guarded && uint64(O+24) >= m.MaxMem || !guarded && uint64(O+24)|(m.MemSize.Load()-uint64(O+24+8)) >= 1<<48 {
		panic(oob{})
	}
	ct = *(*int64)(unsafe.Add(a, uint64(O+24)))
	if guarded && uint64(ct) >= m.MaxMem || !guarded && uint64(ct)|(m.MemSize.Load()-uint64(ct+8)) >= 1<<48 {
		panic(oob{})
	}
	mk = *(*int64)(unsafe.Add(a, uint64(ct)))
	x = mk
r:
	if x == 0 {
		goto aB
	}
	e1 = m.G2
	m.G2 = 0
	cv = m.G1
	if guarded && uint64(cv+12) >= m.MaxMem || !guarded && uint64(cv+12)|(m.MemSize.Load()-uint64(cv+12+4)) >= 1<<48 {
		panic(oob{})
	}
	cw = int64(*(*uint32)(unsafe.Add(a, uint64(cv+12))))
	if guarded && uint64(cw<<3+12018992) >= m.MaxMem || !guarded && uint64(cw<<3+12018992)|(m.MemSize.Load()-uint64(cw<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	mm = *(*int64)(unsafe.Add(a, uint64(cw<<3+12018992)))
	if guarded && uint64(x+1224) >= m.MaxMem || !guarded && uint64(x+1224)|(m.MemSize.Load()-uint64(x+1224+8)) >= 1<<48 {
		panic(oob{})
	}
	mn = *(*int64)(unsafe.Add(a, uint64(x+1224)))
	bA = mm + mn
	if guarded && uint64(bA) >= m.MaxMem || !guarded && uint64(bA)|(m.MemSize.Load()-uint64(bA+4)) >= 1<<48 {
		panic(oob{})
	}
	kc = *(*int32)(unsafe.Add(a, uint64(bA)))
	e2 = 1
	*(*int32)(unsafe.Add(a, uint64(bA))) = kc + e2
	if e1 != e2 {
		goto aC
	}
	cx = m.G3
	if guarded && uint64(cx) >= m.MaxMem || !guarded && uint64(cx)|(m.MemSize.Load()-uint64(cx+4)) >= 1<<48 {
		panic(oob{})
	}
	kd = *(*int32)(unsafe.Add(a, uint64(cx)))
	if kd == 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
aB:
	m.G0 = k + 112
	if x != 0 {
		goto fh
	}
	m.StepsLeft = b - 1
	Fn11975(m, l0)
	a = m.M
	b = m.StepsLeft
	d = -99
	goto a
fi:
	eW = 0
	if !guarded && uint64(l0+760)|(m.MemSize.Load()-uint64(l0+760+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0+760))) = eW
	e9 = eW
	goto ay
fk:
	v = 0
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+104)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(k)+96)) = v
	if !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+112)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(k)+104)) = v
	*(*int64)(unsafe.Add(a, uint64(k)+88)) = v
	*(*int64)(unsafe.Add(a, uint64(k)+80)) = v
	*(*int64)(unsafe.Add(a, uint64(k)+72)) = v
	*(*int64)(unsafe.Add(a, uint64(k)+64)) = v
	*(*int64)(unsafe.Add(a, uint64(k)+56)) = v
	*(*int32)(unsafe.Add(a, uint64(k)+100)) = bK
	*(*int64)(unsafe.Add(a, uint64(k)+48)) = v
	*(*int64)(unsafe.Add(a, uint64(k)+40)) = v
	*(*int64)(unsafe.Add(a, uint64(k)+32)) = v
	*(*int64)(unsafe.Add(a, uint64(k)+24)) = v
	*(*int64)(unsafe.Add(a, uint64(k)+16)) = v
	*(*int64)(unsafe.Add(a, uint64(k)+8)) = v
	m.StepsLeft = b - 1
	g5 = Fn14601(m, Q, 255)
	a = m.M
	b = m.StepsLeft
	if g5 == v {
		x = v
		goto r
	}
	m.StepsLeft = b - 1
	ka = Fn14645(m, g5, k+56, k+8, 1)
	a = m.M
	b = m.StepsLeft
	if ka != 0 {
		x = v
		goto r
	}
	kb = int32(*(*uint8)(unsafe.Add(a, uint64(k)+14)))
	if kb != 2 {
		x = v
		goto r
	}
	cu = *(*int64)(unsafe.Add(a, uint64(k)+24))
	if guarded && uint64(cu) >= m.MaxMem || !guarded && uint64(cu)|(m.MemSize.Load()-uint64(cu+8)) >= 1<<48 {
		panic(oob{})
	}
	ml = *(*int64)(unsafe.Add(a, uint64(cu)))
	x = ml
	goto r
aC:
	m.G2 = e1
	goto aB
bp:
	ak = 0
	goto e
bq:
	ak = 0
	goto e
bs:
	e3 = m.G2
	m.G2 = 0
	cA = m.G1
	if guarded && uint64(cA+12) >= m.MaxMem || !guarded && uint64(cA+12)|(m.MemSize.Load()-uint64(cA+12+4)) >= 1<<48 {
		panic(oob{})
	}
	cB = int64(*(*uint32)(unsafe.Add(a, uint64(cA+12))))
	if guarded && uint64(cB<<3+12018992) >= m.MaxMem || !guarded && uint64(cB<<3+12018992)|(m.MemSize.Load()-uint64(cB<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	mo = *(*int64)(unsafe.Add(a, uint64(cB<<3+12018992)))
	if !guarded && uint64(C+1224)|(m.MemSize.Load()-uint64(C+1224+8)) >= 1<<48 {
		panic(oob{})
	}
	mp = *(*int64)(unsafe.Add(a, uint64(C+1224)))
	bB = mo + mp
	if guarded && uint64(bB) >= m.MaxMem || !guarded && uint64(bB)|(m.MemSize.Load()-uint64(bB+4)) >= 1<<48 {
		panic(oob{})
	}
	kf = *(*int32)(unsafe.Add(a, uint64(bB)))
	e4 = 1
	*(*int32)(unsafe.Add(a, uint64(bB))) = kf + e4
	if e3 != e4 {
		goto aD
	}
	cC = m.G3
	if guarded && uint64(cC) >= m.MaxMem || !guarded && uint64(cC)|(m.MemSize.Load()-uint64(cC+4)) >= 1<<48 {
		panic(oob{})
	}
	kg = *(*int32)(unsafe.Add(a, uint64(cC)))
	if kg == 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
	ak = C
	goto e
bt:
	ak = 0
	goto e
aD:
	m.G2 = e3
	ak = C
	goto e
az:
	m.G2 = e5
	goto fg
aA:
	if !guarded && uint64(l0+760)|(m.MemSize.Load()-uint64(l0+760+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0+760))) = e7
	kk = *(*int32)(unsafe.Add(a, uint64(c)+132))
	e9 = kk
	goto ay
}
func Fn14922(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cI, hz, hA, aS, dX, hB, dY, hC, hD, dZ, d0, aT, hE, d1, hF, d2 int32
	var hG, hH, am, hI, hJ, hK, hL, d3, hM, d4, aU, d5, d6, hN, cJ, W int32
	var hO, cK, hP, d7, d8, hQ, cL, d9, cM, T, x, y, ea, eb, aV, hR int32
	var hS, cN, ec, cO, hT, hU, hV, cP, cQ, ed, ee, hW, ef, eg, eh, ei int32
	var Z, hX, ej, hY, hZ, aa, h0, ek, el, h1, h2, h3, cR, h4, em, h5 int32
	var h6, en, cS, h7, h8, h9, ia, cT, eo, cU, ep, cV, L, p, k, bD int32
	var cW, eq, ib, ic, er, id, ie, es, ig, ih, et, ab, ii, ij, ik, il int32
	var eu, im, in, io, ip, iq, ir, ev, is, it, ac, ew, iu, bE, iv, iw int32
	var q, ex, ix, iy, iz, cX, ey, ez, eA, bF, cY, eB, cZ, eC, c0, eD int32
	var iA, iB, eE, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, eF, bG int32
	var eG, iN, aW, iO, iP, iQ, c1, c2, iR, iS, iT, an, iU, eH, eI, eJ int32
	var iV, eK, c3, eL, eM, iW, iX, iY, c4, eN, iZ, eO, i0, ao, i1, eP int32
	var i2, i3, c5, eQ, i4, eR, eS, eT, eU, i5, l, n, o, c6, eV, i6 int32
	var eW, i7, eX, eY, i8, eZ, bH, e0, i9, e1, ja, jb, e2, e3, aX, jc int32
	var e4, jd, e5, je, jf, ap, jg, jh, ji, jj, e6, jk, e7, aY, aZ, jl int32
	var e8, jm, jn, jo, jp, c7, e9, c8, fa, jq, jr, c9, ad, js, jt, N int32
	var da, fb, db, ju, dc, jv, jw, jx, dd, jy, jz, fc, jA, jB, fd, jC int32
	var jD, fe, ff, fg, bI, jE, jF, Q, jG, jH, de, df, jI, jJ, bJ, fh int32
	var dg, dh, jK, aq, ar, bK, jL, di, dj, jM, bL, fi, dk, dl, fj, dm int32
	var fk, as, at, bM, jN, fl, dn, bN, jO, fm, fn, do, fo, dp, jP, jQ int32
	var bO, jR, jS, jT, ae, jU, jV, jW, jX, fp, jY, jZ, fq, j0, j1, j2 int32
	var j3, fr, j4, j5, fs, j6, j7, ft, j8, j9, fu, ka, kb, au, kc, a0 int32
	var fv, fw, kd, fx, ke, af, kf, fy, fz, dq, fA, kg, fB, kh, av, ki int32
	var fC, fD, fE, kj, fF, kk, kl, dr int32
	var fG, km, c, d, a1, kn, ag, O, X, ko, kp, kq, kr, fH, ks, aw int64
	var bP, bQ, kt, ku, a2, bR, kv, bS, bT, fI, fJ, s, fK, fL, bU, bV int64
	var kw, kx, a3, bW, t, bX, ky, kz, i, ds, dt, kA, fM, du, fN, z int64
	var dv, dw, fO, kB, kC, kD, fP, dx, fQ, dy, bY, bZ, b0, ah, b1, a4 int64
	var kE, fR, b2, b3, a5, fS, fT, dz, b4, kF, e, kG, A, fU, kH, kI int64
	var kJ, a6, kK, fV, fW, a7, kL, fX, ax, ay, az, fY, a8, b5, dA, fZ int64
	var f0, kM, f1, aA, aB, kN, f2, aC, kO, f3, f4, f5, f6, f7, a9, dB int64
	var ai, f8, aj, f9, f, ga, b6, gb, gc, gd, ba, aD, R, b7, kP, kQ int64
	var ge, bb, b8, aE, kR, gf, gg, kS, kT, bc, gh, gi, kU, gj, gk, kV int64
	var kW, B, gl, gm, bd, gn, kX, ak, gp, dC, gq, kY, aF, dD, b9, gr int64
	var gs, dE, dF, ca, cb, kZ, k0, aG, k1, cc, cd, k2, be, gt, gu, Y int64
	var gv, gw, k3, k4, U, gx, gy, bf, ce, cf, k5, bg, bh, dG, k6, gz int64
	var k7, k8, C, gA, gB, cg, ch, k9, la, bi, lb, D, gC, lc, bj, ld int64
	var gD, gE, le, dH, ci, cj, lf, lg, bk, ck, lh, E, gF, li, lj, lk int64
	var bl, ll, gG, gH, gI, j, lm, ln, F, gJ, lo, bm, lp, gK, gL, lq int64
	var dI, aH, P, aI, aJ, cl, cm, lr, ls, bn, cn, lt, co, cp, gM, gN int64
	var u, gO, gP, cq, cr, lu, lv, bo, cs, v, lw, lx, g, dJ, dK, ly int64
	var gQ, dL, gR, G, dM, dN, gS, lz, lA, lB, gT, dO, gU, dP, ct, gV int64
	var aK, gW, dQ, gX, cu, al, gY, lC, r, gZ, g0, g1, dR, cv, g2, h int64
	var aL, lD, bp, lE, H, g3, bq, g4, g5, g6, lF, br, g7, g8, g9, lG int64
	var dS, ha, lH, hb, lI, hc, lJ, hd, lK, aM, dT, he, hf, hg, I, hh int64
	var hi, hj, hk, lL, hl, lM, lN, aN, lO, bs, hm, S, hn, ho, bt, hp int64
	var lP, cw, lQ, lR, hq, bu, cx, lS, bv, bw, hr, hs, dU, aO, bx, ht int64
	var cy, aP, cz, cA, lT, lU, by, cB, bz, w, cC, cD, lV, lW, bA, cE int64
	var aQ, lX, J, hu, lY, bB, lZ, hv, hw, l3, dV, aR, V, cF, cG, l4 int64
	var l5, bC, cH, l6, hx, l7, l8, hy, l9, K, dW int64
	_, _, _, _, _, _, _, _ = hT, hU, hV, h1, h2, iG, i1, kZ
	cI = 0
	fG = 0
	km = m.G0
	c = km - 80
	m.G0 = c
	if guarded && uint64(l0+24) >= m.MaxMem || !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(a, uint64(l0+24)))
	a1 = d + 984
	if guarded && uint64(a1) >= m.MaxMem || !guarded && uint64(a1)|(m.MemSize.Load()-uint64(a1+8)) >= 1<<48 {
		panic(oob{})
	}
	kn = *(*int64)(unsafe.Add(a, uint64(a1)))
	if kn != fG {
		goto at
	}
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	P = *(*int64)(unsafe.Add(a, uint64(l1)))
	eZ = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+80)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = eZ
	aI = 0
	*(*int64)(unsafe.Add(a, uint64(c)+64)) = aI
	*(*int64)(unsafe.Add(a, uint64(c)+56)) = aI
	*(*int64)(unsafe.Add(a, uint64(c)+48)) = aI
	*(*int64)(unsafe.Add(a, uint64(c)+40)) = aI
	*(*uint16)(unsafe.Add(a, uint64(c)+32)) = uint16(eZ)
	*(*int64)(unsafe.Add(a, uint64(c)+24)) = aI
	if !guarded && uint64(d+1268)|(m.MemSize.Load()-uint64(d+1268+1)) >= 1<<48 {
		panic(oob{})
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint64(d+1268))))
	if P == aI {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = -22
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+4)) >= 1<<48 {
		panic(oob{})
	}
	e2 = *(*int32)(unsafe.Add(a, uint64(l1+8)))
	if uint32(e2) < 20 {
		K = c
		goto c
	}
	if guarded && uint64(P+11) >= m.MaxMem || !guarded && uint64(P+11)|(m.MemSize.Load()-uint64(P+11+1)) >= 1<<48 {
		panic(oob{})
	}
	lt = int64(*(*uint8)(unsafe.Add(a, uint64(P+11))))
	if uint64(base.I64_extend_i32_s(e2)) < uint64(lt+12) {
		K = c
		goto c
	}
	if guarded && uint64(P+2) >= m.MaxMem || !guarded && uint64(P+2)|(m.MemSize.Load()-uint64(P+2+2)) >= 1<<48 {
		panic(oob{})
	}
	e3 = int32(*(*uint16)(unsafe.Add(a, uint64(P+2))))
	if guarded && uint64(d+48) >= m.MaxMem || !guarded && uint64(d+48)|(m.MemSize.Load()-uint64(d+48+8)) >= 1<<48 {
		panic(oob{})
	}
	co = *(*int64)(unsafe.Add(a, uint64(d+48)))
	aX = *(*int32)(unsafe.Add(a, uint64(P+4)))
	if guarded && uint64(co+680) >= m.MaxMem || !guarded && uint64(co+680)|(m.MemSize.Load()-uint64(co+680+8)) >= 1<<48 {
		panic(oob{})
	}
	cp = *(*int64)(unsafe.Add(a, uint64(co+680)))
	if guarded && uint64(cp+base.I64_extend_i32_u(aX&255)<<3) >= m.MaxMem || !guarded && uint64(cp+base.I64_extend_i32_u(aX&255)<<3)|(m.MemSize.Load()-uint64(cp+base.I64_extend_i32_u(aX&255)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	gM = *(*int64)(unsafe.Add(a, uint64(cp+base.I64_extend_i32_u(aX&255)<<3)))
	if gM == 0 {
		goto av
	}
	gN = gM - 1104
	if gN == 0 {
		goto aw
	}
	u = gN
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(u+208) >= m.MaxMem || !guarded && uint64(u+208)|(m.MemSize.Load()-uint64(u+208+4)) >= 1<<48 {
		panic(oob{})
	}
	jc = *(*int32)(unsafe.Add(a, uint64(u+208)))
	if jc == aX {
		goto ay
	}
	if !guarded && uint64(u+1104)|(m.MemSize.Load()-uint64(u+1104+8)) >= 1<<48 {
		panic(oob{})
	}
	gO = *(*int64)(unsafe.Add(a, uint64(u+1104)))
	if gO == 0 {
		goto az
	}
	gP = gO - 1104
	if gP != 0 {
		u = gP
		goto ax
	}
	v = 0
h:
	if guarded && uint64(l0+4) >= m.MaxMem || !guarded && uint64(l0+4)|(m.MemSize.Load()-uint64(l0+4+2)) >= 1<<48 {
		panic(oob{})
	}
	jf = int32(*(*uint16)(unsafe.Add(a, uint64(l0+4))))
	if jf != 2 {
		ap = e3
		g = v
		dJ = 0
		goto J
	}
	if v != 0 {
		goto aA
	}
aB:
	ap = e3
	g = v
	dJ = P + 12
J:
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = -6
	if g == 0 {
		K = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = -100
	if guarded && uint64(g+160) >= m.MaxMem || !guarded && uint64(g+160)|(m.MemSize.Load()-uint64(g+160+1)) >= 1<<48 {
		panic(oob{})
	}
	jg = int32(*(*uint8)(unsafe.Add(a, uint64(g+160))))
	if jg&1 == 0 {
		w = g
		goto b
	}
	if guarded && uint64(d+484) >= m.MaxMem || !guarded && uint64(d+484)|(m.MemSize.Load()-uint64(d+484+4)) >= 1<<48 {
		panic(oob{})
	}
	jh = *(*int32)(unsafe.Add(a, uint64(d+484)))
	if guarded && uint64(d+312) >= m.MaxMem || !guarded && uint64(d+312)|(m.MemSize.Load()-uint64(d+312+4)) >= 1<<48 {
		panic(oob{})
	}
	ji = *(*int32)(unsafe.Add(a, uint64(d+312)))
	jj = *(*int32)(unsafe.Add(a, uint64(d+480)))
	dK = 0
	*(*int64)(unsafe.Add(a, uint64(c)+64)) = dK
	*(*int32)(unsafe.Add(a, uint64(c)+60)) = jj
	*(*int32)(unsafe.Add(a, uint64(c)+56)) = 0
	*(*int32)(unsafe.Add(a, uint64(c)+52)) = ji
	*(*int32)(unsafe.Add(a, uint64(c)+48)) = jh
	*(*int64)(unsafe.Add(a, uint64(c)+40)) = dK
	if !guarded && uint64(l1+72)|(m.MemSize.Load()-uint64(l1+72+8)) >= 1<<48 {
		panic(oob{})
	}
	ly = *(*int64)(unsafe.Add(a, uint64(l1+72)))
	if ly != dK {
		goto aC
	}
aD:
	ct = base.I64_extend_i32_u(bH) & 255
	if !guarded && uint64(g+164)|(m.MemSize.Load()-uint64(g+164+2)) >= 1<<48 {
		panic(oob{})
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint64(g+164))))
	if guarded && uint64(l0+4) >= m.MaxMem || !guarded && uint64(l0+4)|(m.MemSize.Load()-uint64(l0+4+2)) >= 1<<48 {
		panic(oob{})
	}
	jl = int32(*(*uint16)(unsafe.Add(a, uint64(l0+4))))
	if bH&255 == 0 {
		r = l2
		goto K
	}
	e8 = -22
	if uint64(l2) < uint64(ct) {
		dq = e8
		goto t
	}
	gV = 10
	aK = l1 + 16
	m.StepsLeft = b - 1
	gW = Fn8693(m, c+24, gV, aK)
	a = m.M
	b = m.StepsLeft
	if gW != gV {
		goto aE
	}
	dQ = l2 - ct
	jm = int32(*(*uint8)(unsafe.Add(a, uint64(c)+24)))
	if jm&1 == 0 {
		goto aF
	}
	jo = int32(*(*uint16)(unsafe.Add(a, uint64(c)+30)))
	jp = int32(*(*uint16)(unsafe.Add(a, uint64(c)+32)))
	c7 = jo + jp + 2
	e9 = int32(*(*uint16)(unsafe.Add(a, uint64(c)+26)))
	if uint32(c7) <= uint32(e9) {
		c8 = e9
		goto L
	}
	*(*uint16)(unsafe.Add(a, uint64(c)+26)) = uint16(c7)
	c8 = c7
L:
	if uint64(dQ) < uint64(base.I64_extend_i32_u(c8)&65535) {
		dq = e8
		goto t
	}
	if bH&255 == 10 {
		r = dQ
		goto K
	}
	gX = ct - 10
	cu = *(*int64)(unsafe.Add(a, uint64(l1+40)))
	if uint64(cu) < uint64(gX) {
		goto aG
	}
	al = gX
aH:
	fa = int32(*(*uint8)(unsafe.Add(a, uint64(aK))))
	if fa == 0 {
		goto M
	}
	switch fa - 1 {
	case 0, 2:
		goto aI
	case 1:
		goto aJ
	case 3:
		goto aK
	case 4:
		goto M
	case 5:
		goto aL
	default:
	}
i:
	r = dQ
K:
	if guarded && uint64(d - -64) >= m.MaxMem || !guarded && uint64(d - -64)|(m.MemSize.Load()-uint64(d - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	gZ = *(*int64)(unsafe.Add(a, uint64(d - -64)))
	jq = base.B2i32(gZ&1048576 == 0)
	if gZ&1048576 == 0 {
		goto aM
	}
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+2)) >= 1<<48 {
		panic(oob{})
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint64(g)+1)))
	if jr&64 == 0 {
		goto aN
	}
	c9 = 4
aO:
	if jl == 3 {
		goto aP
	}
	ad = 0
aQ:
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = -90
	js = int32(*(*uint8)(unsafe.Add(a, uint64(c)+25)))
	if js == 0 {
		goto aR
	}
aS:
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = -105
	N = base.I32_wrap_i64(r)
	if N < aZ {
		goto aT
	}
	da = aZ
aU:
	fb = int32(*(*uint16)(unsafe.Add(a, uint64(c)+26)))
	if fb < da {
		goto aV
	}
	db = fb
aW:
	if guarded && uint64(g+60) >= m.MaxMem || !guarded && uint64(g+60)|(m.MemSize.Load()-uint64(g+60+2)) >= 1<<48 {
		panic(oob{})
	}
	ju = int32(*(*uint16)(unsafe.Add(a, uint64(g+60))))
	dc = (ju+aZ)&131056 + 16
	if !guarded && uint64(g+450)|(m.MemSize.Load()-uint64(g+450+2)) >= 1<<48 {
		panic(oob{})
	}
	jv = int32(*(*uint16)(unsafe.Add(a, uint64(g+450))))
	g0 = base.I64_extend_i32_u(dc + jv)
	if 4095 < uint64(r+g0) {
		goto aX
	}
	g1 = r
aY:
	if db != 0 {
		goto aZ
	}
	dR = r
a0:
	if 557056 < uint64(r-dR) {
		goto a1
	}
	cv = dR
a2:
	g2 = r - cv
	jw = *(*int32)(unsafe.Add(a, uint64(l1+68)))
	m.StepsLeft = b - 1
	h = Fn12001(m, d, cv+g0, g2, jw&64, c+76, 3)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		w = g
		goto b
	}
	aL = h + 200
	if guarded && uint64(aL) >= m.MaxMem || !guarded && uint64(aL)|(m.MemSize.Load()-uint64(aL+8)) >= 1<<48 {
		panic(oob{})
	}
	lD = *(*int64)(unsafe.Add(a, uint64(aL)))
	*(*int64)(unsafe.Add(a, uint64(aL))) = lD + base.I64_extend_i32_u(dc)
	bp = h + 180
	if guarded && uint64(bp) >= m.MaxMem || !guarded && uint64(bp)|(m.MemSize.Load()-uint64(bp+4)) >= 1<<48 {
		panic(oob{})
	}
	jx = *(*int32)(unsafe.Add(a, uint64(bp)))
	*(*int32)(unsafe.Add(a, uint64(bp))) = jx + dc
	dd = base.I32_wrap_i64(cv)
	lE = m.G0
	H = lE - 32
	m.G0 = H
	if guarded && uint64(h+116) >= m.MaxMem || !guarded && uint64(h+116)|(m.MemSize.Load()-uint64(h+116+4)) >= 1<<48 {
		panic(oob{})
	}
	jy = *(*int32)(unsafe.Add(a, uint64(h+116)))
	if jy == 0 {
		goto a3
	}
	if guarded && uint64(H+16) >= m.MaxMem || !guarded && uint64(H+16)|(m.MemSize.Load()-uint64(H+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(H+16))) = 836160
	if guarded && uint64(H) >= m.MaxMem || !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(H)+8)) = 2649
	*(*int64)(unsafe.Add(a, uint64(H))) = 835376
	m.StepsLeft = b - 1
	Fn1568(m, 836024, H)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn424(m, 836062, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.G0 = dW + 80
	m.StepsLeft = b
	return dr
c:
	if guarded && uint64(K) >= m.MaxMem || !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+80)) >= 1<<48 {
		panic(oob{})
	}
	kl = *(*int32)(unsafe.Add(a, uint64(K)+76))
	dW = K
	dr = kl
	goto u
l:
	l8 = 0
	hy = m.G1
	l9 = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(X))), base.Ui64(hy), base.Ui64(l8)))
	if l9 != hy {
		goto a4
	}
a5:
	K = c
	goto c
e:
	fE = m.G2
	m.G2 = 0
	cF = m.G1
	if guarded && uint64(cF+12) >= m.MaxMem || !guarded && uint64(cF+12)|(m.MemSize.Load()-uint64(cF+12+4)) >= 1<<48 {
		panic(oob{})
	}
	cG = int64(*(*uint32)(unsafe.Add(a, uint64(cF+12))))
	if guarded && uint64(cG<<3+12018992) >= m.MaxMem || !guarded && uint64(cG<<3+12018992)|(m.MemSize.Load()-uint64(cG<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	l4 = *(*int64)(unsafe.Add(a, uint64(cG<<3+12018992)))
	if guarded && uint64(V+1224) >= m.MaxMem || !guarded && uint64(V+1224)|(m.MemSize.Load()-uint64(V+1224+8)) >= 1<<48 {
		panic(oob{})
	}
	l5 = *(*int64)(unsafe.Add(a, uint64(V+1224)))
	bC = l4 + l5
	if guarded && uint64(bC) >= m.MaxMem || !guarded && uint64(bC)|(m.MemSize.Load()-uint64(bC+4)) >= 1<<48 {
		panic(oob{})
	}
	kj = *(*int32)(unsafe.Add(a, uint64(bC)))
	fF = 1
	*(*int32)(unsafe.Add(a, uint64(bC))) = kj - fF
	if fE != fF {
		goto N
	}
	cH = m.G3
	if guarded && uint64(cH) >= m.MaxMem || !guarded && uint64(cH)|(m.MemSize.Load()-uint64(cH+4)) >= 1<<48 {
		panic(oob{})
	}
	kk = *(*int32)(unsafe.Add(a, uint64(cH)))
	if kk == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
	l6 = 0
	hx = m.G1
	l7 = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(X))), base.Ui64(hx), base.Ui64(l6)))
	if l7 != hx {
		goto a6
	}
a7:
	K = c
	goto c
m:
	lX = m.G0
	J = lX - 32
	m.G0 = J
	hu = int64(*(*uint32)(unsafe.Add(a, uint64(d+1296))))
	if uint64(hu) <= 2 {
		goto a8
	}
	hv = 978573
	hw = 0
	m.StepsLeft = b - 1
	Fn427(m, hv, 422, 979156, hw)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(J+16) >= m.MaxMem || !guarded && uint64(J+16)|(m.MemSize.Load()-uint64(J+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(J+16))) = 979322
	if guarded && uint64(J) >= m.MaxMem || !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(J)+8)) = 423
	*(*int64)(unsafe.Add(a, uint64(J))) = hv
	m.StepsLeft = b - 1
	Fn1568(m, 978544, J)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn424(m, 978612, hw)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
at:
	hz = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+34)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(c)+32)) = uint16(hz)
	ag = 0
	*(*int64)(unsafe.Add(a, uint64(c)+24)) = ag
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+72)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+64)) = ag
	*(*int64)(unsafe.Add(a, uint64(c)+56)) = ag
	*(*int64)(unsafe.Add(a, uint64(c)+48)) = ag
	*(*int64)(unsafe.Add(a, uint64(c)+40)) = ag
	if guarded && uint64(l1+68) >= m.MaxMem || !guarded && uint64(l1+68)|(m.MemSize.Load()-uint64(l1+68+4)) >= 1<<48 {
		panic(oob{})
	}
	hA = *(*int32)(unsafe.Add(a, uint64(l1+68)))
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	O = *(*int64)(unsafe.Add(a, uint64(l1)))
	if !guarded && uint64(d+1268)|(m.MemSize.Load()-uint64(d+1268+1)) >= 1<<48 {
		panic(oob{})
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint64(d+1268))))
	X = d + 1232
	ko = m.G1
	kp = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(X))), base.Ui64(ag), base.Ui64(ko)))
	if kp != ag {
		goto a9
	}
ba:
	kq = *(*int64)(unsafe.Add(a, uint64(a1)))
	if kq == 0 {
		goto bb
	}
	if O == 0 {
		goto bc
	}
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+80)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = -22
	dZ = *(*int32)(unsafe.Add(a, uint64(l1+8)))
	if uint32(dZ) < 20 {
		goto l
	}
	if guarded && uint64(O+11) >= m.MaxMem || !guarded && uint64(O+11)|(m.MemSize.Load()-uint64(O+11+1)) >= 1<<48 {
		panic(oob{})
	}
	kv = int64(*(*uint8)(unsafe.Add(a, uint64(O+11))))
	if uint64(base.I64_extend_i32_s(dZ)) < uint64(kv+12) {
		goto l
	}
	if guarded && uint64(O+2) >= m.MaxMem || !guarded && uint64(O+2)|(m.MemSize.Load()-uint64(O+2+2)) >= 1<<48 {
		panic(oob{})
	}
	d0 = int32(*(*uint16)(unsafe.Add(a, uint64(O+2))))
	if guarded && uint64(d+48) >= m.MaxMem || !guarded && uint64(d+48)|(m.MemSize.Load()-uint64(d+48+8)) >= 1<<48 {
		panic(oob{})
	}
	bS = *(*int64)(unsafe.Add(a, uint64(d+48)))
	aT = *(*int32)(unsafe.Add(a, uint64(O+4)))
	if guarded && uint64(bS+680) >= m.MaxMem || !guarded && uint64(bS+680)|(m.MemSize.Load()-uint64(bS+680+8)) >= 1<<48 {
		panic(oob{})
	}
	bT = *(*int64)(unsafe.Add(a, uint64(bS+680)))
	if guarded && uint64(bT+base.I64_extend_i32_u(aT&255)<<3) >= m.MaxMem || !guarded && uint64(bT+base.I64_extend_i32_u(aT&255)<<3)|(m.MemSize.Load()-uint64(bT+base.I64_extend_i32_u(aT&255)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	fI = *(*int64)(unsafe.Add(a, uint64(bT+base.I64_extend_i32_u(aT&255)<<3)))
	if fI == 0 {
		goto bd
	}
	fJ = fI - 1104
	if fJ == 0 {
		goto be
	}
	s = fJ
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(s+208) >= m.MaxMem || !guarded && uint64(s+208)|(m.MemSize.Load()-uint64(s+208+4)) >= 1<<48 {
		panic(oob{})
	}
	hE = *(*int32)(unsafe.Add(a, uint64(s+208)))
	if hE == aT {
		goto bg
	}
	if !guarded && uint64(s+1104)|(m.MemSize.Load()-uint64(s+1104+8)) >= 1<<48 {
		panic(oob{})
	}
	fK = *(*int64)(unsafe.Add(a, uint64(s+1104)))
	if fK == 0 {
		goto bh
	}
	fL = fK - 1104
	if fL != 0 {
		s = fL
		goto bf
	}
	t = 0
j:
	bX = *(*int64)(unsafe.Add(a, uint64(d+256)))
	if guarded && uint64(bX+4) >= m.MaxMem || !guarded && uint64(bX+4)|(m.MemSize.Load()-uint64(bX+4+2)) >= 1<<48 {
		panic(oob{})
	}
	hH = int32(*(*uint16)(unsafe.Add(a, uint64(bX+4))))
	if hH != 2 {
		am = d0
		i = t
		ds = 0
		goto O
	}
	if t != 0 {
		goto bi
	}
bj:
	am = d0
	i = t
	ds = O + 12
O:
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+80)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = -6
	if i == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = -100
	if guarded && uint64(i+160) >= m.MaxMem || !guarded && uint64(i+160)|(m.MemSize.Load()-uint64(i+160+1)) >= 1<<48 {
		panic(oob{})
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint64(i+160))))
	if hI&1 == 0 {
		V = i
		goto e
	}
	if guarded && uint64(d+484) >= m.MaxMem || !guarded && uint64(d+484)|(m.MemSize.Load()-uint64(d+484+4)) >= 1<<48 {
		panic(oob{})
	}
	hJ = *(*int32)(unsafe.Add(a, uint64(d+484)))
	if guarded && uint64(d+312) >= m.MaxMem || !guarded && uint64(d+312)|(m.MemSize.Load()-uint64(d+312+4)) >= 1<<48 {
		panic(oob{})
	}
	hK = *(*int32)(unsafe.Add(a, uint64(d+312)))
	hL = *(*int32)(unsafe.Add(a, uint64(d+480)))
	dt = 0
	*(*int64)(unsafe.Add(a, uint64(c)+64)) = dt
	*(*int32)(unsafe.Add(a, uint64(c)+60)) = hL
	*(*int32)(unsafe.Add(a, uint64(c)+56)) = 0
	*(*int32)(unsafe.Add(a, uint64(c)+52)) = hK
	*(*int32)(unsafe.Add(a, uint64(c)+48)) = hJ
	*(*int64)(unsafe.Add(a, uint64(c)+40)) = dt
	if !guarded && uint64(l1+72)|(m.MemSize.Load()-uint64(l1+72+8)) >= 1<<48 {
		panic(oob{})
	}
	kA = *(*int64)(unsafe.Add(a, uint64(l1+72)))
	if kA != dt {
		goto bk
	}
bl:
	d5 = hA & 64
	bY = d + 1000
	d6 = *(*int32)(unsafe.Add(a, uint64(bY)))
	bZ = d + 1300
	if !guarded && uint64(bZ)|(m.MemSize.Load()-uint64(bZ+4)) >= 1<<48 {
		panic(oob{})
	}
	hN = *(*int32)(unsafe.Add(a, uint64(bZ)))
	cJ = d6 - hN + 20
	b0 = i + 164
	if !guarded && uint64(b0)|(m.MemSize.Load()-uint64(b0+2)) >= 1<<48 {
		panic(oob{})
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint64(b0))))
	ah = d + 256
	if guarded && uint64(ah) >= m.MaxMem || !guarded && uint64(ah)|(m.MemSize.Load()-uint64(ah+8)) >= 1<<48 {
		panic(oob{})
	}
	b1 = *(*int64)(unsafe.Add(a, uint64(ah)))
	if guarded && uint64(b1+4) >= m.MaxMem || !guarded && uint64(b1+4)|(m.MemSize.Load()-uint64(b1+4+2)) >= 1<<48 {
		panic(oob{})
	}
	hO = int32(*(*uint16)(unsafe.Add(a, uint64(b1+4))))
	if hO == 3 {
		goto bm
	}
	cK = 0
bn:
	a4 = i + 56
	if guarded && uint64(a4) >= m.MaxMem || !guarded && uint64(a4)|(m.MemSize.Load()-uint64(a4+4)) >= 1<<48 {
		panic(oob{})
	}
	hP = *(*int32)(unsafe.Add(a, uint64(a4)))
	d7 = cK + hP + 4
	if aS&255 != 0 {
		goto bo
	}
	d8 = d7
bp:
	hQ = int32(*(*uint8)(unsafe.Add(a, uint64(l1+68))))
	if hQ&64 == 0 {
		goto bq
	}
	fR = fG
br:
	if uint32(cJ) <= uint32(d7) {
		goto bs
	}
	cL = d8
bt:
	b2 = d + 1312
	if !guarded && uint64(b2)|(m.MemSize.Load()-uint64(b2+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b2))) = 0
	b3 = d + 332
	a5 = d + 992
	fS = d + 1256
	d9 = 8
	fT = d + 1004
	cM = d6
	T = cI
	x = cI
	y = cI
	dz = fR
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = *(*int64)(unsafe.Add(a, uint64(d+984)))
	ea = *(*int32)(unsafe.Add(a, uint64(a5)))
	eb = *(*int32)(unsafe.Add(a, uint64(d+996)))
	aV = base.I32_div_u_s(ea, eb)
	if guarded && uint64(b4+base.I64_extend_i32_u(aV)<<3) >= m.MaxMem || !guarded && uint64(b4+base.I64_extend_i32_u(aV)<<3)|(m.MemSize.Load()-uint64(b4+base.I64_extend_i32_u(aV)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	kF = *(*int64)(unsafe.Add(a, uint64(b4+base.I64_extend_i32_u(aV)<<3)))
	e = kF + base.I64_extend_i32_u((ea-eb*aV)*cM)
	kG = m.G0
	A = kG - 32
	m.G0 = A
	fU = int64(*(*uint32)(unsafe.Add(a, uint64(d+1296))))
	if uint64(fU) <= 2 {
		goto bu
	}
	fV = 978573
	fW = 0
	m.StepsLeft = b - 1
	Fn427(m, fV, 449, 979156, fW)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(A+16) >= m.MaxMem || !guarded && uint64(A+16)|(m.MemSize.Load()-uint64(A+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(A+16))) = 979188
	if guarded && uint64(A) >= m.MaxMem || !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(A)+8)) = 450
	*(*int64)(unsafe.Add(a, uint64(A))) = fV
	m.StepsLeft = b - 1
	Fn1568(m, 978544, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn424(m, 978612, fW)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	m.StepsLeft = b - 1
	Fn1489(m, X)
	a = m.M
	b = m.StepsLeft
	goto ba
bb:
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+80)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = -16
	kr = 0
	fH = m.G1
	ks = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(X))), base.Ui64(fH), base.Ui64(kr)))
	if ks != fH {
		goto bv
	}
bw:
	K = c
	goto c
bv:
	m.StepsLeft = b - 1
	Fn1492(m, X)
	a = m.M
	b = m.StepsLeft
	goto bw
bc:
	if !guarded && uint64(d+1344)|(m.MemSize.Load()-uint64(d+1344+8)) >= 1<<48 {
		panic(oob{})
	}
	aw = *(*int64)(unsafe.Add(a, uint64(d+1344)))
	if aw == 0 {
		goto Q
	}
	dX = m.G2
	m.G2 = 0
	bP = m.G1
	if guarded && uint64(bP+12) >= m.MaxMem || !guarded && uint64(bP+12)|(m.MemSize.Load()-uint64(bP+12+4)) >= 1<<48 {
		panic(oob{})
	}
	bQ = int64(*(*uint32)(unsafe.Add(a, uint64(bP+12))))
	if guarded && uint64(bQ<<3+12018992) >= m.MaxMem || !guarded && uint64(bQ<<3+12018992)|(m.MemSize.Load()-uint64(bQ<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	kt = *(*int64)(unsafe.Add(a, uint64(bQ<<3+12018992)))
	if guarded && uint64(aw+1224) >= m.MaxMem || !guarded && uint64(aw+1224)|(m.MemSize.Load()-uint64(aw+1224+8)) >= 1<<48 {
		panic(oob{})
	}
	ku = *(*int64)(unsafe.Add(a, uint64(aw+1224)))
	a2 = kt + ku
	if guarded && uint64(a2) >= m.MaxMem || !guarded && uint64(a2)|(m.MemSize.Load()-uint64(a2+4)) >= 1<<48 {
		panic(oob{})
	}
	hB = *(*int32)(unsafe.Add(a, uint64(a2)))
	dY = 1
	*(*int32)(unsafe.Add(a, uint64(a2))) = hB + dY
	if dX != dY {
		goto R
	}
	bR = m.G3
	if guarded && uint64(bR) >= m.MaxMem || !guarded && uint64(bR)|(m.MemSize.Load()-uint64(bR+4)) >= 1<<48 {
		panic(oob{})
	}
	hC = *(*int32)(unsafe.Add(a, uint64(bR)))
	if hC == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
Q:
	hD = int32(*(*uint16)(unsafe.Add(a, uint64(d+1270))))
	am = hD
	i = aw
	ds = 0
	goto O
R:
	m.G2 = dX
	goto Q
bd:
	t = 0
	goto j
be:
	t = 0
	goto j
bg:
	d1 = m.G2
	m.G2 = 0
	bU = m.G1
	if guarded && uint64(bU+12) >= m.MaxMem || !guarded && uint64(bU+12)|(m.MemSize.Load()-uint64(bU+12+4)) >= 1<<48 {
		panic(oob{})
	}
	bV = int64(*(*uint32)(unsafe.Add(a, uint64(bU+12))))
	if guarded && uint64(bV<<3+12018992) >= m.MaxMem || !guarded && uint64(bV<<3+12018992)|(m.MemSize.Load()-uint64(bV<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	kw = *(*int64)(unsafe.Add(a, uint64(bV<<3+12018992)))
	if !guarded && uint64(s+1224)|(m.MemSize.Load()-uint64(s+1224+8)) >= 1<<48 {
		panic(oob{})
	}
	kx = *(*int64)(unsafe.Add(a, uint64(s+1224)))
	a3 = kw + kx
	if guarded && uint64(a3) >= m.MaxMem || !guarded && uint64(a3)|(m.MemSize.Load()-uint64(a3+4)) >= 1<<48 {
		panic(oob{})
	}
	hF = *(*int32)(unsafe.Add(a, uint64(a3)))
	d2 = 1
	*(*int32)(unsafe.Add(a, uint64(a3))) = hF + d2
	if d1 != d2 {
		goto S
	}
	bW = m.G3
	if guarded && uint64(bW) >= m.MaxMem || !guarded && uint64(bW)|(m.MemSize.Load()-uint64(bW+4)) >= 1<<48 {
		panic(oob{})
	}
	hG = *(*int32)(unsafe.Add(a, uint64(bW)))
	if hG == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
	t = s
	goto j
bh:
	t = 0
	goto j
S:
	m.G2 = d1
	t = s
	goto j
bi:
	ky = int64(*(*int32)(unsafe.Add(a, uint64(l1+8))))
	if guarded && uint64(t+768) >= m.MaxMem || !guarded && uint64(t+768)|(m.MemSize.Load()-uint64(t+768+1)) >= 1<<48 {
		panic(oob{})
	}
	kz = int64(*(*uint8)(unsafe.Add(a, uint64(t+768))))
	if uint64(ky) < uint64(kz+12) {
		V = t
		goto e
	}
	goto bj
bk:
	fM = *(*int64)(unsafe.Add(a, uint64(l1+72)))
	if uint64(fM) < 16 {
		goto v
	}
	du = l1 + 56
	fN = *(*int64)(unsafe.Add(a, uint64(du)))
	if fN == 0 {
		goto v
	}
	z = fN
	dv = fM
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = -22
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+8)) >= 1<<48 {
		panic(oob{})
	}
	dw = *(*int64)(unsafe.Add(a, uint64(z)))
	if uint64(dw) < 16 {
		aU = d3
		goto w
	}
	fO = *(*int64)(unsafe.Add(a, uint64(du)))
	if uint64(fO+(dv-z)) < uint64(dw) {
		aU = d3
		goto w
	}
	if !guarded && uint64(z+8)|(m.MemSize.Load()-uint64(z+8+4)) >= 1<<48 {
		panic(oob{})
	}
	hM = *(*int32)(unsafe.Add(a, uint64(z+8)))
	if hM == 1 {
		goto by
	}
	fP = dw
	dx = dv
	fQ = fO
bz:
	dy = z + (fP+7)&-8
	if uint64(dx) < uint64(dy-fQ+16) {
		goto v
	}
	if dy != 0 {
		z = dy
		dv = dx
		goto bx
	}
v:
	aU = 0
w:
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = aU
	if aU != 0 {
		V = i
		goto e
	}
	goto bl
by:
	m.StepsLeft = b - 1
	d4 = Fn12002(m, d, z, c+40)
	a = m.M
	b = m.StepsLeft
	if d4 != 0 {
		aU = d4
		goto w
	}
	kB = *(*int64)(unsafe.Add(a, uint64(du)))
	kC = *(*int64)(unsafe.Add(a, uint64(l1+72)))
	kD = *(*int64)(unsafe.Add(a, uint64(z)))
	fP = kD
	dx = kC
	fQ = kB
	goto bz
bm:
	cK = W
	goto bn
bo:
	d8 = cJ
	goto bp
bq:
	kE = *(*int64)(unsafe.Add(a, uint64(d+472)))
	fR = kE
	goto br
bs:
	cL = cJ
	goto bt
a:
	lm = *(*int64)(unsafe.Add(a, uint64(fS)))
	if lm&8 == 0 {
		goto bA
	}
	c6 = 0
	ln = m.G0
	F = ln - 32
	m.G0 = F
	gJ = int64(*(*uint32)(unsafe.Add(a, uint64(d+1296))))
	if uint64(gJ) <= 2 {
		goto bB
	}
	gK = 978573
	gL = 0
	m.StepsLeft = b - 1
	Fn427(m, gK, 422, 979156, gL)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(F+16) >= m.MaxMem || !guarded && uint64(F+16)|(m.MemSize.Load()-uint64(F+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(F+16))) = 979322
	if guarded && uint64(F) >= m.MaxMem || !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(F)+8)) = 423
	*(*int64)(unsafe.Add(a, uint64(F))) = gK
	m.StepsLeft = b - 1
	Fn1568(m, 978544, F)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn424(m, 978612, gL)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
T:
	i5 = *(*int32)(unsafe.Add(a, uint64(bY)))
	cM = i5
	T = eS
	x = eT
	y = eU
	dz = gI
	goto P
bC:
	if guarded && uint64(C) >= m.MaxMem || !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(C))) = 979384
	if !guarded && uint64(C+24)|(m.MemSize.Load()-uint64(C+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(C+24))) = e
	*(*int64)(unsafe.Add(a, uint64(C+16))) = d
	gB = C + 12
	iV = 3
	*(*uint8)(unsafe.Add(a, uint64(gB))) = uint8(iV)
	eK = 1
	*(*int32)(unsafe.Add(a, uint64(C+8))) = eK
	c3 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(b3))), base.Ui32(eK)))
	if c3 == 0 {
		goto bD
	}
	eL = 1
	if 0 <= c3+eL|c3 {
		goto bE
	}
	eM = eL
bF:
	m.StepsLeft = b - 1
	Fn8760(m, b3, eM)
	a = m.M
	b = m.StepsLeft
bE:
	cg = *(*int64)(unsafe.Add(a, uint64(R)))
	ch = int64(*(*uint32)(unsafe.Add(a, uint64(aD))))
	if guarded && uint64(cg+ch+40) >= m.MaxMem || !guarded && uint64(cg+ch+40)|(m.MemSize.Load()-uint64(cg+ch+40+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cg+ch+40))) = C
	k9 = *(*int64)(unsafe.Add(a, uint64(R)))
	la = int64(*(*uint32)(unsafe.Add(a, uint64(aD))))
	bi = k9 + la
	if guarded && uint64(bi) >= m.MaxMem || !guarded && uint64(bi)|(m.MemSize.Load()-uint64(bi+1)) >= 1<<48 {
		panic(oob{})
	}
	iW = int32(*(*uint8)(unsafe.Add(a, uint64(bi))))
	iX = int32(*(*uint8)(unsafe.Add(a, uint64(gB))))
	iY = iW | iX
	*(*uint8)(unsafe.Add(a, uint64(bi))) = uint8(iY)
	c4 = 2
	lb = m.G0
	D = lb - 32
	m.G0 = D
	gC = int64(*(*uint32)(unsafe.Add(a, uint64(d+1296))))
	if uint64(gC) <= 2 {
		goto bG
	}
	gD = 978573
	gE = 0
	m.StepsLeft = b - 1
	Fn427(m, gD, 422, 979156, gE)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(D+16) >= m.MaxMem || !guarded && uint64(D+16)|(m.MemSize.Load()-uint64(D+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(D+16))) = 979322
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(D)+8)) = 423
	*(*int64)(unsafe.Add(a, uint64(D))) = gD
	m.StepsLeft = b - 1
	Fn1568(m, 978544, D)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn424(m, 978612, gE)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
U:
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = eI
	av = eJ
	aQ = gA
	goto m
x:
	if p != 0 {
		goto bH
	}
	k7 = *(*int64)(unsafe.Add(a, uint64(ah)))
	m.StepsLeft = b - 1
	Fn14924(m, f, k7)
	a = m.M
	b = m.StepsLeft
n:
	if !guarded && m.MemSize.Load() < uint64(_consts[101]) {
		panic(oob{})
	}
	k8 = *(*int64)(unsafe.Add(a, _consts[102]))
	m.StepsLeft = b - 1
	C = Fn3508(m, k8, 3264, 32)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		goto bC
	}
	if T <= 0 {
		goto bI
	}
	eH = T
bJ:
	eI = eH
	gA = f
	eJ = 1
	goto U
y:
	l = -90
	n = c1
	o = c2
	j = dG
	goto a
V:
	*(*uint16)(unsafe.Add(a, uint64(f+129))) = uint16(et)
	aD = f + 184
	R = f + 192
	ab = *(*int32)(unsafe.Add(a, uint64(c)+52))
	if ab == 0 {
		goto o
	}
	b7 = *(*int64)(unsafe.Add(a, uint64(f+24)))
	if !guarded && uint64(R)|(m.MemSize.Load()-uint64(R+8)) >= 1<<48 {
		panic(oob{})
	}
	kP = *(*int64)(unsafe.Add(a, uint64(R)))
	kQ = int64(*(*uint32)(unsafe.Add(a, uint64(aD))))
	ge = kP + kQ
	bb = ge + 3
	if guarded && uint64(bb) >= m.MaxMem || !guarded && uint64(bb)|(m.MemSize.Load()-uint64(bb+1)) >= 1<<48 {
		panic(oob{})
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint64(bb))))
	ij = ii | (int32(uint32(ab)>>15)&8 | (ab&3 | int32(uint32(ab)>>2)&64))
	*(*uint8)(unsafe.Add(a, uint64(bb))) = uint8(ij)
	if ab&262915 == 0 {
		goto o
	}
	if ab&128 == 0 {
		goto o
	}
	b8 = ge + 28
	if b8 == 0 {
		goto o
	}
	if ab < 0 {
		goto bK
	}
	if guarded && uint64(b7+444) >= m.MaxMem || !guarded && uint64(b7+444)|(m.MemSize.Load()-uint64(b7+444+4)) >= 1<<48 {
		panic(oob{})
	}
	il = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(b7+444))), base.Ui32(int32(1))))
	eu = il
bL:
	if !guarded && uint64(b8)|(m.MemSize.Load()-uint64(b8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b8))) = eu
o:
	aE = f + 200
	if !guarded && uint64(aE)|(m.MemSize.Load()-uint64(aE+8)) >= 1<<48 {
		panic(oob{})
	}
	kR = *(*int64)(unsafe.Add(a, uint64(aE)))
	gf = kR + base.I64_extend_i32_u(cW)
	*(*int64)(unsafe.Add(a, uint64(aE))) = gf
	gg = f + 180
	im = *(*int32)(unsafe.Add(a, uint64(gg)))
	*(*int32)(unsafe.Add(a, uint64(gg))) = im + cW
	kS = *(*int64)(unsafe.Add(a, uint64(R)))
	kT = gf - kS
	*(*uint16)(unsafe.Add(a, uint64(f+172))) = uint16(kT)
	if guarded && uint64(b6+4) >= m.MaxMem || !guarded && uint64(b6+4)|(m.MemSize.Load()-uint64(b6+4+2)) >= 1<<48 {
		panic(oob{})
	}
	in = int32(*(*uint16)(unsafe.Add(a, uint64(b6+4))))
	if in == 2 {
		goto bM
	}
	if k == 0 {
		goto bN
	}
	gi = f + 200
	kU = *(*int64)(unsafe.Add(a, uint64(gi)))
	gj = kU - base.I64_extend_i32_u(W)
	*(*int64)(unsafe.Add(a, uint64(gi))) = gj
	gk = f + 112
	ip = *(*int32)(unsafe.Add(a, uint64(gk)))
	*(*int32)(unsafe.Add(a, uint64(gk))) = ip + W
	kV = *(*int64)(unsafe.Add(a, uint64(f+192)))
	if uint64(gj) < uint64(kV) {
		goto bO
	}
	kW = m.G0
	B = kW - 32
	m.G0 = B
	iq = *(*int32)(unsafe.Add(a, uint64(f+116)))
	if iq == 0 {
		goto bP
	}
	if guarded && uint64(B+16) >= m.MaxMem || !guarded && uint64(B+16)|(m.MemSize.Load()-uint64(B+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(B+16))) = 836160
	if guarded && uint64(B) >= m.MaxMem || !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(B)+8)) = 2649
	*(*int64)(unsafe.Add(a, uint64(B))) = 835376
	m.StepsLeft = b - 1
	Fn1568(m, 836024, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn424(m, 836062, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if guarded && uint64(ba) >= m.MaxMem || !guarded && uint64(ba)|(m.MemSize.Load()-uint64(ba+2)) >= 1<<48 {
		panic(oob{})
	}
	ih = int32(*(*uint16)(unsafe.Add(a, uint64(ba))))
	et = ih & -4
	goto V
z:
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = T
	V = i
	goto e
bQ:
	if base.B2i32(cN == 1)&base.B2i32(e != 0) == 0 {
		goto bR
	}
	Z = *(*int32)(unsafe.Add(a, uint64(d+1296)))
	switch Z - 1 {
	case 0:
		aB = 4
		goto X
	case 1:
		goto bS
	default:
	}
	aB = 8
X:
	if guarded && uint64(aB+e) >= m.MaxMem || !guarded && uint64(aB+e)|(m.MemSize.Load()-uint64(aB+e+4)) >= 1<<48 {
		panic(oob{})
	}
	aa = *(*int32)(unsafe.Add(a, uint64(aB+e)))
	if uint32(cL) < uint32(aa) {
		goto bT
	}
	h0 = *(*int32)(unsafe.Add(a, uint64(bZ)))
	ek = h0 - 20
	kO = *(*int64)(unsafe.Add(a, uint64(fS)))
	if kO&4 == 0 {
		goto bU
	}
	f3 = 0
	el = -22
	h1 = base.B2i32(Z == 1)
	if Z == 1 {
		goto bV
	}
	f4 = 18
bW:
	h2 = base.B2i32(Z == 2)
	if Z == 2 {
		goto bX
	}
	f5 = f4
bY:
	if Z == 1 {
		goto bZ
	}
	f6 = 16
b0:
	if Z == 2 {
		goto b1
	}
	f7 = f6
b2:
	h3 = int32(*(*uint16)(unsafe.Add(a, uint64(d+494))))
	if h3 == 2 {
		goto b3
	}
	a9 = f7
b4:
	if guarded && uint64(e+a9) >= m.MaxMem || !guarded && uint64(e+a9)|(m.MemSize.Load()-uint64(e+a9+2)) >= 1<<48 {
		panic(oob{})
	}
	cR = int32(*(*uint16)(unsafe.Add(a, uint64(e+a9))))
	if cR < ek {
		l = el
		n = x
		o = y
		j = f3
		goto a
	}
	h4 = *(*int32)(unsafe.Add(a, uint64(bY)))
	if h4-aa < cR {
		l = el
		n = x
		o = y
		j = f3
		goto a
	}
	em = cR
b5:
	dB = 0
	if aa < 0 {
		goto b6
	}
	ai = e + base.I64_extend_i32_s(em)
	h5 = int32(*(*uint16)(unsafe.Add(a, uint64(i+60))))
	if !guarded && uint64(i+450)|(m.MemSize.Load()-uint64(i+450+2)) >= 1<<48 {
		panic(oob{})
	}
	h6 = int32(*(*uint16)(unsafe.Add(a, uint64(i+450))))
	if aS == 0 {
		goto b7
	}
	en = -22
	cS = aa - aS
	if cS < 0 {
		l = en
		n = x
		o = y
		j = dB
		goto a
	}
	if guarded && uint64(ai) >= m.MaxMem || !guarded && uint64(ai)|(m.MemSize.Load()-uint64(ai+10)) >= 1<<48 {
		panic(oob{})
	}
	h7 = int32(*(*uint16)(unsafe.Add(a, uint64(ai)+8)))
	*(*uint16)(unsafe.Add(a, uint64(c)+32)) = uint16(h7)
	f8 = *(*int64)(unsafe.Add(a, uint64(ai)))
	*(*int64)(unsafe.Add(a, uint64(c)+24)) = f8
	if base.I32_wrap_i64(f8)&1 == 0 {
		goto b8
	}
	h9 = int32(*(*uint16)(unsafe.Add(a, uint64(c)+30)))
	ia = int32(*(*uint16)(unsafe.Add(a, uint64(c)+32)))
	cT = h9 + ia + 2
	eo = int32(*(*uint16)(unsafe.Add(a, uint64(c)+26)))
	if uint32(cT) <= uint32(eo) {
		cU = eo
		goto Y
	}
	*(*uint16)(unsafe.Add(a, uint64(c)+26)) = uint16(cT)
	cU = cT
Y:
	ep = cU & 65535
	if uint32(cS) < uint32(ep) {
		l = en
		n = x
		o = y
		j = dB
		goto a
	}
	aj = ai + base.I64_extend_i32_u(aS)
	cV = ep
	L = cS
	p = 1
b9:
	if T^2147483647 < L {
		goto z
	}
	if W < cV {
		goto ca
	}
	k = W
cb:
	bD = k - W
	cW = (h5+W)&131056 + 16
	f9 = 0
	m.StepsLeft = b - 1
	f = Fn12001(m, d, base.I64_extend_i32_s(bD)+base.I64_extend_i32_u(h6+cW+20), f9, int32(uint32(d5)>>6), c+76, 0)
	a = m.M
	b = m.StepsLeft
	if f == f9 {
		goto cc
	}
	b6 = *(*int64)(unsafe.Add(a, uint64(ah)))
	if am != 768 {
		goto cd
	}
ce:
	if guarded && uint64(f+16) >= m.MaxMem || !guarded && uint64(f+16)|(m.MemSize.Load()-uint64(f+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f+16))) = i
	ib = *(*int32)(unsafe.Add(a, uint64(c)+60))
	if !guarded && uint64(f+136)|(m.MemSize.Load()-uint64(f+136+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(f+136))) = ib
	ic = *(*int32)(unsafe.Add(a, uint64(c)+48))
	if !guarded && uint64(f+156)|(m.MemSize.Load()-uint64(f+156+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(f+156))) = ic
	gb = *(*int64)(unsafe.Add(a, uint64(c)+40))
	er = int32(*(*uint8)(unsafe.Add(a, uint64(d+613))))
	switch er {
	case 0, 1:
		es = er
		goto Z
	default:
	case 11:
		goto cf
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[103]) {
		panic(oob{})
	}
	id = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if id == 0 {
		goto cg
	}
ch:
	*(*int64)(unsafe.Add(a, uint64(f+32))) = 0
	ba = f + 129
	goto W
bu:
	switch base.I32_wrap_i64(fU) - 1 {
	case 0:
		goto ci
	case 1:
		goto cj
	default:
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[105]) {
		panic(oob{})
	}
	kH = *(*int64)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	Fn265(m, kH+int64(uint64(e)>>6)&288230376151711680)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	kI = *(*int64)(unsafe.Add(a, uint64(e)))
	cN = base.I32_wrap_i64(kI)
aa:
	m.G0 = A + 32
	goto bQ
cj:
	a6 = e + 20
	if !guarded && m.MemSize.Load() < uint64(_consts[105]) {
		panic(oob{})
	}
	kK = *(*int64)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	Fn265(m, kK+int64(uint64(a6)>>6)&288230376151711680)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(a6) >= m.MaxMem || !guarded && uint64(a6)|(m.MemSize.Load()-uint64(a6+4)) >= 1<<48 {
		panic(oob{})
	}
	hS = *(*int32)(unsafe.Add(a, uint64(a6)))
	cN = hS
	goto aa
ci:
	if !guarded && m.MemSize.Load() < uint64(_consts[105]) {
		panic(oob{})
	}
	kJ = *(*int64)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	Fn265(m, kJ+int64(uint64(e)>>6)&288230376151711680)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+4)) >= 1<<48 {
		panic(oob{})
	}
	hR = *(*int32)(unsafe.Add(a, uint64(e)))
	cN = hR
	goto aa
bR:
	if d5 != 0 {
		goto z
	}
	ec = 0
	a7 = *(*int64)(unsafe.Add(a, uint64(d+1024)))
	if a7 == 0 {
		eh = ec
		goto ck
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[106]) {
		panic(oob{})
	}
	kL = int64(*(*uint16)(unsafe.Add(a, _consts[30])))
	fX = 0
	cO = ec
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int64(-1) << (uint(fX) % 64) & kL
	if ax != 0 {
		goto cm
	}
	eg = cO
cn:
	eh = eg
ck:
	if eh == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	dA = Fn1373(m, b2, dz, 1)
	a = m.M
	b = m.StepsLeft
	if 0 < dA {
		eS = T
		eT = x
		eU = y
		gI = dA
		goto T
	}
	if dA == 0 {
		goto co
	}
	ei = -512
cp:
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = ei
	V = i
	goto e
cm:
	hT = base.B2i32(ax&255 == 0)
	if ax&255 == 0 {
		goto cq
	}
	ay = ax
cr:
	hU = base.B2i32(ay&15 == 0)
	if ay&15 == 0 {
		goto cs
	}
	az = ay
ct:
	hV = base.B2i32(az&3 == 0)
	if az&3 == 0 {
		goto cu
	}
	fY = az
cv:
	if ax&255 == 0 {
		goto cw
	}
	cP = 0
cx:
	if ay&15 == 0 {
		goto cy
	}
	cQ = cP
cz:
	if az&3 == 0 {
		goto cA
	}
	ed = cQ
cB:
	ee = base.I32_wrap_i64(fY)&1 | ed ^ 1
	a8 = base.I64_extend_i32_u(ee)
	if guarded && uint64(a8<<3+12018992) >= m.MaxMem || !guarded && uint64(a8<<3+12018992)|(m.MemSize.Load()-uint64(a8<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	b5 = *(*int64)(unsafe.Add(a, uint64(a8<<3+12018992)))
	if guarded && uint64(b5+a7) >= m.MaxMem || !guarded && uint64(b5+a7)|(m.MemSize.Load()-uint64(b5+a7+4)) >= 1<<48 {
		panic(oob{})
	}
	hW = *(*int32)(unsafe.Add(a, uint64(b5+a7)))
	ef = hW + cO
	if uint32(ee) < 15 {
		fX = a8 + 1
		cO = ef
		goto cl
	}
	eg = ef
	goto cn
cq:
	ay = int64(uint64(ax) >> 8)
	goto cr
cs:
	az = int64(uint64(ay) >> 4)
	goto ct
cu:
	fY = int64(uint64(az) >> 2)
	goto cv
cw:
	cP = 8
	goto cx
cy:
	cQ = cP | 4
	goto cz
cA:
	ed = cQ | 2
	goto cB
co:
	ei = -110
	goto cp
bS:
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+4)) >= 1<<48 {
		panic(oob{})
	}
	hX = *(*int32)(unsafe.Add(a, uint64(e)))
	if hX == 0 {
		goto cC
	}
	fZ = 0
	ej = -22
	if !guarded && m.MemSize.Load() < uint64(_consts[104]) {
		panic(oob{})
	}
	hY = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if hY != 0 {
		l = ej
		n = x
		o = y
		j = fZ
		goto a
	}
	hZ = 1
	*(*uint8)(unsafe.Add(a, _consts[107])) = uint8(hZ)
	f0 = 0
	kM = m.G0
	f1 = 16
	aA = kM - f1
	m.G0 = aA
	if guarded && uint64(aA) >= m.MaxMem || !guarded && uint64(aA)|(m.MemSize.Load()-uint64(aA+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aA)+8)) = f0
	m.StepsLeft = b - 1
	Fn1592(m, 979400, f0)
	a = m.M
	b = m.StepsLeft
	m.G0 = aA + f1
	l = ej
	n = x
	o = y
	j = fZ
	goto a
cC:
	aB = 16
	goto X
bT:
	*(*int32)(unsafe.Add(a, uint64(c)+4)) = cL
	*(*int32)(unsafe.Add(a, uint64(c))) = aa
	kN = m.G0
	f2 = 16
	aC = kN - f2
	m.G0 = aC
	if guarded && uint64(aC) >= m.MaxMem || !guarded && uint64(aC)|(m.MemSize.Load()-uint64(aC+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aC)+8)) = c
	m.StepsLeft = b - 1
	Fn1592(m, 979447, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = aC + f2
	c1 = x
	c2 = y
	dG = 0
	goto y
bU:
	em = ek
	goto b5
bV:
	f4 = 14
	goto bW
bX:
	f5 = 26
	goto bY
bZ:
	f6 = 12
	goto b0
b1:
	f7 = 24
	goto b2
b3:
	a9 = f5
	goto b4
b6:
	l = aa
	n = x
	o = y
	j = dB
	goto a
b7:
	aj = ai
	cV = x
	L = aa
	p = y
	goto b9
b8:
	h8 = int32(*(*uint16)(unsafe.Add(a, uint64(c)+26)))
	cU = h8
	goto Y
ca:
	k = cV
	goto cb
cc:
	ga = 0
	eq = 1
	if 0 < T {
		eI = T
		gA = ga
		eJ = eq
		goto U
	}
	av = eq
	aQ = ga
	goto m
cd:
	if guarded && uint64(f+168) >= m.MaxMem || !guarded && uint64(f+168)|(m.MemSize.Load()-uint64(f+168+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(f+168))) = uint16(am)
	goto ce
Z:
	*(*int64)(unsafe.Add(a, uint64(f+32))) = gb
	gd = f + 129
	if gb == 0 {
		ba = gd
		goto W
	}
	ig = int32(*(*uint16)(unsafe.Add(a, uint64(gd))))
	et = ig&-4 | es
	goto V
cf:
	es = 2
	goto Z
cg:
	ie = 1
	*(*uint8)(unsafe.Add(a, _consts[104])) = uint8(ie)
	gc = 0
	m.StepsLeft = b - 1
	Fn427(m, 979208, 4501, gc, gc)
	a = m.M
	b = m.StepsLeft
	goto ch
bK:
	ik = *(*int32)(unsafe.Add(a, uint64(c)+56))
	eu = ik
	goto bL
ab:
	if aW < 0 {
		l = aW
		n = k
		o = p
		j = f
		goto a
	}
	iO = *(*int32)(unsafe.Add(a, uint64(a4)))
	if uint32(aW) <= uint32(iO+cK) {
		goto x
	}
	if aS != 0 {
		goto x
	}
	if !guarded && uint64(i+512)|(m.MemSize.Load()-uint64(i+512+2)) >= 1<<48 {
		panic(oob{})
	}
	iP = int32(*(*uint16)(unsafe.Add(a, uint64(i+512))))
	if iP != 1 {
		c1 = k
		c2 = p
		dG = f
		goto y
	}
	k5 = *(*int64)(unsafe.Add(a, uint64(aE)))
	bg = *(*int64)(unsafe.Add(a, uint64(R)))
	bh = k5 - bg
	*(*uint16)(unsafe.Add(a, uint64(f+174))) = uint16(bh)
	if guarded && uint64(bg+bh&65535+12) >= m.MaxMem || !guarded && uint64(bg+bh&65535+12)|(m.MemSize.Load()-uint64(bg+bh&65535+12+2)) >= 1<<48 {
		panic(oob{})
	}
	iQ = int32(*(*uint16)(unsafe.Add(a, uint64(bg+bh&65535+12))))
	if iQ == 129 {
		goto x
	}
	c1 = k
	c2 = p
	dG = f
	goto y
k:
	gp = ak & 4095
	if uint64(69632-gp) < uint64(base.I64_extend_i32_s(q)) {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint64(f+116))) = q
	dD = f + 112
	iy = *(*int32)(unsafe.Add(a, uint64(dD)))
	*(*int32)(unsafe.Add(a, uint64(dD))) = iy + q
	b9 = f + 208
	if !guarded && uint64(b9)|(m.MemSize.Load()-uint64(b9+4)) >= 1<<48 {
		panic(oob{})
	}
	iz = *(*int32)(unsafe.Add(a, uint64(b9)))
	*(*int32)(unsafe.Add(a, uint64(b9))) = iz + q
	cX = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(b3))), base.Ui32(q)))
	if cX != 0 {
		goto cE
	}
	ey = 2
cF:
	m.StepsLeft = b - 1
	Fn8760(m, b3, ey)
	a = m.M
	b = m.StepsLeft
cG:
	if q != 0 {
		goto cH
	}
cI:
	iN = *(*int32)(unsafe.Add(a, uint64(dD)))
	if iN != 0 {
		aW = L
		goto ab
	}
	l = -22
	n = k
	o = p
	j = f
	goto a
bM:
	if guarded && uint64(i+16) >= m.MaxMem || !guarded && uint64(i+16)|(m.MemSize.Load()-uint64(i+16+8)) >= 1<<48 {
		panic(oob{})
	}
	bc = *(*int64)(unsafe.Add(a, uint64(i+16)))
	if bc == 0 {
		goto cJ
	}
	if guarded && uint64(bc) >= m.MaxMem || !guarded && uint64(bc)|(m.MemSize.Load()-uint64(bc+8)) >= 1<<48 {
		panic(oob{})
	}
	gh = *(*int64)(unsafe.Add(a, uint64(bc)))
	if gh == 0 {
		goto cK
	}
	m.StepsLeft = b - 1
	io = m.T0[gh].(func(*base.Module, int64, int64, int32, int64, int64, int32) int32)(m, f, i, (am<<(uint(d9)%32)|int32(uint32(am&65280)>>(uint(d9)%32)))&65535, ds, 0, L)
	a = m.M
	b = m.StepsLeft
	if 0 <= io {
		ak = aj
		q = L
		goto k
	}
	l = -22
	n = k
	o = p
	j = f
	goto a
cJ:
	ak = aj
	q = L
	goto k
cK:
	ak = aj
	q = L
	goto k
bN:
	ak = aj
	q = L
	goto k
bO:
	m.StepsLeft = b - 1
	Fn12058(m, f, W, 839862)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	if uint32(k) < uint32(L) {
		goto cM
	}
	ac = L
cN:
	m.StepsLeft = b - 1
	ew = Fn12100(m, f, 0, aj, ac)
	a = m.M
	b = m.StepsLeft
	if ew != 0 {
		aW = ew
		goto ab
	}
	iu = int32(*(*uint16)(unsafe.Add(a, uint64(b0))))
	if uint32(ac) < uint32(iu) {
		goto cO
	}
cP:
	ak = aj + base.I64_extend_i32_u(ac)
	q = L - ac
	goto k
cQ:
	m.StepsLeft = b - 1
	Fn12058(m, f, bD, 839748)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	gl = f + 180
	ir = *(*int32)(unsafe.Add(a, uint64(gl)))
	ev = ir + bD
	*(*int32)(unsafe.Add(a, uint64(gl))) = ev
	gm = f + 112
	is = *(*int32)(unsafe.Add(a, uint64(gm)))
	*(*int32)(unsafe.Add(a, uint64(gm))) = is + bD
	it = *(*int32)(unsafe.Add(a, uint64(f+184)))
	if uint32(it) < uint32(ev) {
		goto cQ
	}
	m.G0 = B + 32
	goto cL
cM:
	ac = k
	goto cN
cO:
	bE = -22
	if !guarded && uint64(i+514)|(m.MemSize.Load()-uint64(i+514+1)) >= 1<<48 {
		panic(oob{})
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint64(i+514))))
	if uint32(ac) < uint32(iv) {
		l = bE
		n = k
		o = p
		j = f
		goto a
	}
	if guarded && uint64(i+16) >= m.MaxMem || !guarded && uint64(i+16)|(m.MemSize.Load()-uint64(i+16+8)) >= 1<<48 {
		panic(oob{})
	}
	bd = *(*int64)(unsafe.Add(a, uint64(i+16)))
	if bd == 0 {
		l = bE
		n = k
		o = p
		j = f
		goto a
	}
	if guarded && uint64(bd+32) >= m.MaxMem || !guarded && uint64(bd+32)|(m.MemSize.Load()-uint64(bd+32+8)) >= 1<<48 {
		panic(oob{})
	}
	gn = *(*int64)(unsafe.Add(a, uint64(bd+32)))
	if gn == 0 {
		l = bE
		n = k
		o = p
		j = f
		goto a
	}
	kX = *(*int64)(unsafe.Add(a, uint64(aE)))
	m.StepsLeft = b - 1
	iw = m.T0[gn].(func(*base.Module, int64, int32) int32)(m, kX, ac)
	a = m.M
	b = m.StepsLeft
	if iw == 0 {
		l = bE
		n = k
		o = p
		j = f
		goto a
	}
	goto cP
cD:
	ex = -14
	m.StepsLeft = b - 1
	ix = Fn16370(m, 2284136, 860340)
	a = m.M
	b = m.StepsLeft
	if ix == 0 {
		l = ex
		n = k
		o = p
		j = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint64(c)+16)) = 17
	dC = 16
	gq = c + dC
	kY = m.G0
	aF = kY - dC
	m.G0 = aF
	if guarded && uint64(aF) >= m.MaxMem || !guarded && uint64(aF)|(m.MemSize.Load()-uint64(aF+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aF)+8)) = gq
	m.StepsLeft = b - 1
	Fn1592(m, 979495, gq)
	a = m.M
	b = m.StepsLeft
	m.G0 = aF + dC
	l = ex
	n = k
	o = p
	j = f
	goto a
cE:
	if 0 <= cX+q|cX {
		goto cG
	}
	ey = 1
	goto cF
cH:
	ez = 4096 - base.I32_wrap_i64(gp)
	if q < ez {
		goto cR
	}
	eA = ez
cS:
	gr = f + 126
	gs = f + 131
	dF = ak
	cY = eA
	cZ = q
	c0 = base.I32_wrap_i64(ak) & 4095
	dE = dF
	bF = cY
	eB = cZ
	eC = c0
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = *(*int64)(unsafe.Add(a, uint64(R)))
	cb = int64(*(*uint32)(unsafe.Add(a, uint64(aD))))
	if guarded && uint64(ca+cb+2) >= m.MaxMem || !guarded && uint64(ca+cb+2)|(m.MemSize.Load()-uint64(ca+cb+2+1)) >= 1<<48 {
		panic(oob{})
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint64(ca+cb+2))))
	kZ = 12018920
	if !guarded && m.MemSize.Load() < uint64(_consts[105]) {
		panic(oob{})
	}
	k0 = *(*int64)(unsafe.Add(a, _consts[48]))
	aG = k0 + int64(uint64(dE)>>6)&288230376151711680
	k1 = *(*int64)(unsafe.Add(a, _consts[48]))
	iA = *(*int32)(unsafe.Add(a, _consts[108]))
	if iA != 0 {
		goto cU
	}
cV:
	be = aG + 8
	if guarded && uint64(be) >= m.MaxMem || !guarded && uint64(be)|(m.MemSize.Load()-uint64(be+8)) >= 1<<48 {
		panic(oob{})
	}
	gt = *(*int64)(unsafe.Add(a, uint64(be)))
	gu = 1
	if gt&gu == 0 {
		goto cW
	}
	Y = gt - gu
cX:
	if guarded && uint64(Y+51) >= m.MaxMem || !guarded && uint64(Y+51)|(m.MemSize.Load()-uint64(Y+51+1)) >= 1<<48 {
		panic(oob{})
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint64(Y+51))))
	eE = iB << 24
	if eE != -184549376 {
		goto cY
	}
	iE = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if iE != 0 {
		goto p
	}
	iF = 1
	*(*uint8)(unsafe.Add(a, _consts[103])) = uint8(iF)
	gw = 0
	m.StepsLeft = b - 1
	Fn427(m, 979551, 2177, gw, gw)
	a = m.M
	b = m.StepsLeft
p:
	k3 = *(*int64)(unsafe.Add(a, uint64(R)))
	k4 = int64(*(*uint32)(unsafe.Add(a, uint64(aD))))
	U = k3 + k4 + base.I64_extend_i32_u(eD)&255<<4
	if guarded && uint64(U+60) >= m.MaxMem || !guarded && uint64(U+60)|(m.MemSize.Load()-uint64(U+60+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(U+60))) = eC
	if guarded && uint64(U+48) >= m.MaxMem || !guarded && uint64(U+48)|(m.MemSize.Load()-uint64(U+48+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(U+48))) = aG
	*(*int32)(unsafe.Add(a, uint64(U+56))) = bF
	if base.I32_wrap_i64(aG&1) != 0 {
		goto cZ
	}
	gx = *(*int64)(unsafe.Add(a, uint64(be)))
	gy = 1
	if gx&gy == 0 {
		goto c0
	}
	bf = gx - gy
c1:
	if guarded && uint64(bf+8) >= m.MaxMem || !guarded && uint64(bf+8)|(m.MemSize.Load()-uint64(bf+8+1)) >= 1<<48 {
		panic(oob{})
	}
	iJ = int32(*(*uint8)(unsafe.Add(a, uint64(bf+8))))
	if iJ&2 == 0 {
		goto ac
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint64(gr))))
	iL = iK | 64
	*(*uint8)(unsafe.Add(a, uint64(gr))) = uint8(iL)
ac:
	ce = *(*int64)(unsafe.Add(a, uint64(R)))
	cf = int64(*(*uint32)(unsafe.Add(a, uint64(aD))))
	iM = eD + 1
	if guarded && uint64(ce+cf+2) >= m.MaxMem || !guarded && uint64(ce+cf+2)|(m.MemSize.Load()-uint64(ce+cf+2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ce+cf+2))) = uint8(iM)
	eF = 4096
	bG = eB - bF
	if eF <= bG {
		goto c2
	}
	eG = bG
c3:
	if bG != 0 {
		dF = dE + base.I64_extend_i32_s(bF)
		cY = eG
		cZ = bG
		c0 = 0
		dE = dF
		bF = cY
		eB = cZ
		eC = c0
		goto cT
	}
	goto cI
cR:
	eA = q
	goto cS
cU:
	cc = m.G1
	if guarded && uint64(cc+12) >= m.MaxMem || !guarded && uint64(cc+12)|(m.MemSize.Load()-uint64(cc+12+4)) >= 1<<48 {
		panic(oob{})
	}
	cd = int64(*(*uint32)(unsafe.Add(a, uint64(cc+12))))
	if guarded && uint64(cd<<3+1711408) >= m.MaxMem || !guarded && uint64(cd<<3+1711408)|(m.MemSize.Load()-uint64(cd<<3+1711408+8)) >= 1<<48 {
		panic(oob{})
	}
	k2 = *(*int64)(unsafe.Add(a, uint64(cd<<3+1711408)))
	m.StepsLeft = b - 1
	Fn17670(m, k2, (aG-k1)<<6, 4096)
	a = m.M
	b = m.StepsLeft
	goto cV
c4:
	if !guarded && uint64(Y+52)|(m.MemSize.Load()-uint64(Y+52+4)) >= 1<<48 {
		panic(oob{})
	}
	iG = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(Y+52))), base.Ui32(int32(1))))
	goto p
cW:
	Y = aG
	goto cX
cY:
	if eE != -134217728 {
		goto c4
	}
	iC = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if iC != 0 {
		goto p
	}
	iD = 1
	*(*uint8)(unsafe.Add(a, _consts[109])) = uint8(iD)
	gv = 0
	m.StepsLeft = b - 1
	Fn427(m, 979551, 2179, gv, gv)
	a = m.M
	b = m.StepsLeft
	goto p
cZ:
	iH = int32(*(*uint8)(unsafe.Add(a, uint64(gs))))
	iI = iH | 1
	*(*uint8)(unsafe.Add(a, uint64(gs))) = uint8(iI)
	goto ac
c0:
	bf = aG
	goto c1
c2:
	eG = eF
	goto c3
bH:
	m.StepsLeft = b - 1
	iR = Fn14923(m, f, c+24)
	a = m.M
	b = m.StepsLeft
	if iR != 0 {
		goto c5
	}
	k6 = *(*int64)(unsafe.Add(a, uint64(ah)))
	m.StepsLeft = b - 1
	Fn14924(m, f, k6)
	a = m.M
	b = m.StepsLeft
	gz = f + 168
	iS = int32(*(*uint16)(unsafe.Add(a, uint64(gz))))
	if iS != 0 {
		goto n
	}
	iT = int32(*(*uint8)(unsafe.Add(a, uint64(c)+25)))
	an = iT&127 - 1
	if 4 < uint32(an) {
		goto n
	}
	if int32(base.Ui32(int32(29))>>(uint(an)%32))&1 == 0 {
		goto n
	}
	if guarded && uint64(base.I64_extend_i32_s(an)<<1) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(an)<<1)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(an)<<1+int64(_consts[110]))) >= 1<<48 {
		panic(oob{})
	}
	iU = int32(*(*uint16)(unsafe.Add(a, uint64(base.I64_extend_i32_s(an)<<1)+uint64(_consts[111]))))
	*(*uint16)(unsafe.Add(a, uint64(gz))) = uint16(iU)
	goto n
c5:
	l = -22
	n = k
	o = 1
	j = f
	goto a
bI:
	eH = -12
	goto bJ
bD:
	eM = 2
	goto bF
c6:
	eN = m.G2
	m.G2 = 0
	ci = m.G1
	if guarded && uint64(ci+12) >= m.MaxMem || !guarded && uint64(ci+12)|(m.MemSize.Load()-uint64(ci+12+4)) >= 1<<48 {
		panic(oob{})
	}
	cj = int64(*(*uint32)(unsafe.Add(a, uint64(ci+12))))
	if guarded && uint64(cj<<3+12018992) >= m.MaxMem || !guarded && uint64(cj<<3+12018992)|(m.MemSize.Load()-uint64(cj<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	lf = *(*int64)(unsafe.Add(a, uint64(cj<<3+12018992)))
	lg = *(*int64)(unsafe.Add(a, uint64(d+1024)))
	bk = lf + lg
	if guarded && uint64(bk) >= m.MaxMem || !guarded && uint64(bk)|(m.MemSize.Load()-uint64(bk+4)) >= 1<<48 {
		panic(oob{})
	}
	iZ = *(*int32)(unsafe.Add(a, uint64(bk)))
	eO = 1
	*(*int32)(unsafe.Add(a, uint64(bk))) = iZ + eO
	if eN != eO {
		goto ad
	}
	ck = m.G3
	if guarded && uint64(ck) >= m.MaxMem || !guarded && uint64(ck)|(m.MemSize.Load()-uint64(ck+4)) >= 1<<48 {
		panic(oob{})
	}
	i0 = *(*int32)(unsafe.Add(a, uint64(ck)))
	if i0 == 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
c7:
	m.StepsLeft = b - 1
	ao = Fn14926(m, d, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = ao
	if ao != 0 {
		goto c8
	}
c9:
	eQ = *(*int32)(unsafe.Add(a, uint64(a5)))
	i4 = *(*int32)(unsafe.Add(a, uint64(fT)))
	if eQ != i4 {
		goto da
	}
	eR = 0
db:
	*(*int32)(unsafe.Add(a, uint64(a5))) = eR
	eS = aW + T
	eT = k
	eU = p
	gI = dz
	goto T
A:
	m.StepsLeft = b - 1
	Fn265(m, dH)
	a = m.M
	b = m.StepsLeft
	m.G0 = D + 32
	goto c6
dc:
	if !guarded && m.MemSize.Load() < uint64(_consts[105]) {
		panic(oob{})
	}
	le = *(*int64)(unsafe.Add(a, _consts[48]))
	dH = le + int64(uint64(e)>>6)&288230376151711680
	goto A
bG:
	switch base.I32_wrap_i64(gC) - 1 {
	case 0:
		goto dd
	case 1:
		goto de
	default:
	}
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e))) = base.I64_extend_i32_s(c4)
	goto dc
de:
	bj = e + 20
	if guarded && uint64(bj) >= m.MaxMem || !guarded && uint64(bj)|(m.MemSize.Load()-uint64(bj+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(bj))) = c4
	if !guarded && m.MemSize.Load() < uint64(_consts[105]) {
		panic(oob{})
	}
	ld = *(*int64)(unsafe.Add(a, _consts[48]))
	dH = ld + int64(uint64(bj)>>6)&288230376151711680
	goto A
dd:
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e))) = c4
	if !guarded && m.MemSize.Load() < uint64(_consts[105]) {
		panic(oob{})
	}
	lc = *(*int64)(unsafe.Add(a, _consts[48]))
	dH = lc + int64(uint64(e)>>6)&288230376151711680
	goto A
ad:
	m.G2 = eN
	goto c7
c8:
	if 0 < ao {
		goto df
	}
dg:
	lh = m.G0
	E = lh - 32
	m.G0 = E
	gF = int64(*(*uint32)(unsafe.Add(a, uint64(d+1296))))
	if uint64(gF) <= 2 {
		goto dh
	}
	gG = 978573
	gH = 0
	m.StepsLeft = b - 1
	Fn427(m, gG, 449, 979156, gH)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(E+16) >= m.MaxMem || !guarded && uint64(E+16)|(m.MemSize.Load()-uint64(E+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(E+16))) = 979188
	if guarded && uint64(E) >= m.MaxMem || !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(E)+8)) = 450
	*(*int64)(unsafe.Add(a, uint64(E))) = gG
	m.StepsLeft = b - 1
	Fn1568(m, 978544, E)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn424(m, 978612, gH)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = 0
	goto c9
df:
	i1 = base.B2i32(ao == 2)
	if ao == 2 {
		goto di
	}
	eP = -105
dj:
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = eP
	if ao == 2 {
		goto ae
	}
	goto dg
di:
	eP = 0
	goto dj
dk:
	if c5 != 0 {
		goto ae
	}
	av = 1
	aQ = 0
	goto m
dh:
	switch base.I32_wrap_i64(gF) - 1 {
	case 0:
		goto dl
	case 1:
		goto dm
	default:
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[105]) {
		panic(oob{})
	}
	li = *(*int64)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	Fn265(m, li+int64(uint64(e)>>6)&288230376151711680)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	lj = *(*int64)(unsafe.Add(a, uint64(e)))
	c5 = base.I32_wrap_i64(lj)
af:
	m.G0 = E + 32
	goto dk
dm:
	bl = e + 20
	if !guarded && m.MemSize.Load() < uint64(_consts[105]) {
		panic(oob{})
	}
	ll = *(*int64)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	Fn265(m, ll+int64(uint64(bl)>>6)&288230376151711680)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(bl) >= m.MaxMem || !guarded && uint64(bl)|(m.MemSize.Load()-uint64(bl+4)) >= 1<<48 {
		panic(oob{})
	}
	i3 = *(*int32)(unsafe.Add(a, uint64(bl)))
	c5 = i3
	goto af
dl:
	if !guarded && m.MemSize.Load() < uint64(_consts[105]) {
		panic(oob{})
	}
	lk = *(*int64)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	Fn265(m, lk+int64(uint64(e)>>6)&288230376151711680)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+4)) >= 1<<48 {
		panic(oob{})
	}
	i2 = *(*int32)(unsafe.Add(a, uint64(e)))
	c5 = i2
	goto af
da:
	eR = eQ + 1
	goto db
bA:
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = l
	av = 4
	aQ = j
	goto m
dn:
	eV = *(*int32)(unsafe.Add(a, uint64(a5)))
	i6 = *(*int32)(unsafe.Add(a, uint64(fT)))
	if eV != i6 {
		goto do
	}
	eW = 0
dp:
	*(*int32)(unsafe.Add(a, uint64(a5))) = eW
	if j == 0 {
		goto B
	}
	aH = j + 212
	if guarded && uint64(aH) >= m.MaxMem || !guarded && uint64(aH)|(m.MemSize.Load()-uint64(aH+4)) >= 1<<48 {
		panic(oob{})
	}
	i7 = *(*int32)(unsafe.Add(a, uint64(aH)))
	if i7 == 1 {
		goto ag
	}
	eX = 1
	eY = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(aH))), base.Ui32(eX)))
	if eY == eX {
		goto ag
	}
	if 0 < eY {
		goto B
	}
	m.StepsLeft = b - 1
	Fn8760(m, aH, 3)
	a = m.M
	b = m.StepsLeft
dq:
	i8 = *(*int32)(unsafe.Add(a, uint64(bY)))
	cM = i8
	x = n
	y = o
	goto P
C:
	m.StepsLeft = b - 1
	Fn265(m, dI)
	a = m.M
	b = m.StepsLeft
	m.G0 = F + 32
	goto dn
dr:
	if !guarded && m.MemSize.Load() < uint64(_consts[105]) {
		panic(oob{})
	}
	lq = *(*int64)(unsafe.Add(a, _consts[48]))
	dI = lq + int64(uint64(e)>>6)&288230376151711680
	goto C
bB:
	switch base.I32_wrap_i64(gJ) - 1 {
	case 0:
		goto ds
	case 1:
		goto dt
	default:
	}
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e))) = base.I64_extend_i32_s(c6)
	goto dr
dt:
	bm = e + 20
	if guarded && uint64(bm) >= m.MaxMem || !guarded && uint64(bm)|(m.MemSize.Load()-uint64(bm+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(bm))) = c6
	if !guarded && m.MemSize.Load() < uint64(_consts[105]) {
		panic(oob{})
	}
	lp = *(*int64)(unsafe.Add(a, _consts[48]))
	dI = lp + int64(uint64(bm)>>6)&288230376151711680
	goto C
ds:
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e))) = c6
	if !guarded && m.MemSize.Load() < uint64(_consts[105]) {
		panic(oob{})
	}
	lo = *(*int64)(unsafe.Add(a, _consts[48]))
	dI = lo + int64(uint64(e)>>6)&288230376151711680
	goto C
do:
	eW = eV + 1
	goto dp
B:
	goto dq
ag:
	m.StepsLeft = b - 1
	Fn12064(m, j)
	a = m.M
	b = m.StepsLeft
	goto B
b:
	fA = m.G2
	m.G2 = 0
	cC = m.G1
	if guarded && uint64(cC+12) >= m.MaxMem || !guarded && uint64(cC+12)|(m.MemSize.Load()-uint64(cC+12+4)) >= 1<<48 {
		panic(oob{})
	}
	cD = int64(*(*uint32)(unsafe.Add(a, uint64(cC+12))))
	if guarded && uint64(cD<<3+12018992) >= m.MaxMem || !guarded && uint64(cD<<3+12018992)|(m.MemSize.Load()-uint64(cD<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	lV = *(*int64)(unsafe.Add(a, uint64(cD<<3+12018992)))
	if guarded && uint64(w+1224) >= m.MaxMem || !guarded && uint64(w+1224)|(m.MemSize.Load()-uint64(w+1224+8)) >= 1<<48 {
		panic(oob{})
	}
	lW = *(*int64)(unsafe.Add(a, uint64(w+1224)))
	bA = lV + lW
	if guarded && uint64(bA) >= m.MaxMem || !guarded && uint64(bA)|(m.MemSize.Load()-uint64(bA+4)) >= 1<<48 {
		panic(oob{})
	}
	kg = *(*int32)(unsafe.Add(a, uint64(bA)))
	fB = 1
	*(*int32)(unsafe.Add(a, uint64(bA))) = kg - fB
	if fA != fB {
		goto ah
	}
	cE = m.G3
	if guarded && uint64(cE) >= m.MaxMem || !guarded && uint64(cE)|(m.MemSize.Load()-uint64(cE+4)) >= 1<<48 {
		panic(oob{})
	}
	kh = *(*int32)(unsafe.Add(a, uint64(cE)))
	if kh == 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
	K = c
	goto c
au:
	if !guarded && uint64(d+1344)|(m.MemSize.Load()-uint64(d+1344+8)) >= 1<<48 {
		panic(oob{})
	}
	aJ = *(*int64)(unsafe.Add(a, uint64(d+1344)))
	if aJ == 0 {
		goto ai
	}
	e0 = m.G2
	m.G2 = 0
	cl = m.G1
	if guarded && uint64(cl+12) >= m.MaxMem || !guarded && uint64(cl+12)|(m.MemSize.Load()-uint64(cl+12+4)) >= 1<<48 {
		panic(oob{})
	}
	cm = int64(*(*uint32)(unsafe.Add(a, uint64(cl+12))))
	if guarded && uint64(cm<<3+12018992) >= m.MaxMem || !guarded && uint64(cm<<3+12018992)|(m.MemSize.Load()-uint64(cm<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	lr = *(*int64)(unsafe.Add(a, uint64(cm<<3+12018992)))
	if guarded && uint64(aJ+1224) >= m.MaxMem || !guarded && uint64(aJ+1224)|(m.MemSize.Load()-uint64(aJ+1224+8)) >= 1<<48 {
		panic(oob{})
	}
	ls = *(*int64)(unsafe.Add(a, uint64(aJ+1224)))
	bn = lr + ls
	if guarded && uint64(bn) >= m.MaxMem || !guarded && uint64(bn)|(m.MemSize.Load()-uint64(bn+4)) >= 1<<48 {
		panic(oob{})
	}
	i9 = *(*int32)(unsafe.Add(a, uint64(bn)))
	e1 = 1
	*(*int32)(unsafe.Add(a, uint64(bn))) = i9 + e1
	if e0 != e1 {
		goto aj
	}
	cn = m.G3
	if guarded && uint64(cn) >= m.MaxMem || !guarded && uint64(cn)|(m.MemSize.Load()-uint64(cn+4)) >= 1<<48 {
		panic(oob{})
	}
	ja = *(*int32)(unsafe.Add(a, uint64(cn)))
	if ja == 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
ai:
	jb = int32(*(*uint16)(unsafe.Add(a, uint64(d+1270))))
	ap = jb
	g = aJ
	dJ = 0
	goto J
aj:
	m.G2 = e0
	goto ai
av:
	v = 0
	goto h
aw:
	v = 0
	goto h
ay:
	e4 = m.G2
	m.G2 = 0
	cq = m.G1
	if guarded && uint64(cq+12) >= m.MaxMem || !guarded && uint64(cq+12)|(m.MemSize.Load()-uint64(cq+12+4)) >= 1<<48 {
		panic(oob{})
	}
	cr = int64(*(*uint32)(unsafe.Add(a, uint64(cq+12))))
	if guarded && uint64(cr<<3+12018992) >= m.MaxMem || !guarded && uint64(cr<<3+12018992)|(m.MemSize.Load()-uint64(cr<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	lu = *(*int64)(unsafe.Add(a, uint64(cr<<3+12018992)))
	if !guarded && uint64(u+1224)|(m.MemSize.Load()-uint64(u+1224+8)) >= 1<<48 {
		panic(oob{})
	}
	lv = *(*int64)(unsafe.Add(a, uint64(u+1224)))
	bo = lu + lv
	if guarded && uint64(bo) >= m.MaxMem || !guarded && uint64(bo)|(m.MemSize.Load()-uint64(bo+4)) >= 1<<48 {
		panic(oob{})
	}
	jd = *(*int32)(unsafe.Add(a, uint64(bo)))
	e5 = 1
	*(*int32)(unsafe.Add(a, uint64(bo))) = jd + e5
	if e4 != e5 {
		goto ak
	}
	cs = m.G3
	if guarded && uint64(cs) >= m.MaxMem || !guarded && uint64(cs)|(m.MemSize.Load()-uint64(cs+4)) >= 1<<48 {
		panic(oob{})
	}
	je = *(*int32)(unsafe.Add(a, uint64(cs)))
	if je == 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
	v = u
	goto h
az:
	v = 0
	goto h
ak:
	m.G2 = e4
	v = u
	goto h
aA:
	lw = int64(*(*int32)(unsafe.Add(a, uint64(l1+8))))
	if guarded && uint64(v+768) >= m.MaxMem || !guarded && uint64(v+768)|(m.MemSize.Load()-uint64(v+768+1)) >= 1<<48 {
		panic(oob{})
	}
	lx = int64(*(*uint8)(unsafe.Add(a, uint64(v+768))))
	if uint64(lw) < uint64(lx+12) {
		w = v
		goto b
	}
	goto aB
aC:
	gQ = *(*int64)(unsafe.Add(a, uint64(l1+72)))
	if uint64(gQ) < 16 {
		goto D
	}
	dL = l1 + 56
	gR = *(*int64)(unsafe.Add(a, uint64(dL)))
	if gR == 0 {
		goto D
	}
	G = gR
	dM = gQ
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = -22
	if guarded && uint64(G) >= m.MaxMem || !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+8)) >= 1<<48 {
		panic(oob{})
	}
	dN = *(*int64)(unsafe.Add(a, uint64(G)))
	if uint64(dN) < 16 {
		aY = e6
		goto E
	}
	gS = *(*int64)(unsafe.Add(a, uint64(dL)))
	if uint64(gS+(dM-G)) < uint64(dN) {
		aY = e6
		goto E
	}
	if !guarded && uint64(G+8)|(m.MemSize.Load()-uint64(G+8+4)) >= 1<<48 {
		panic(oob{})
	}
	jk = *(*int32)(unsafe.Add(a, uint64(G+8)))
	if jk == 1 {
		goto dv
	}
	gT = dN
	dO = dM
	gU = gS
dw:
	dP = G + (gT+7)&-8
	if uint64(dO) < uint64(dP-gU+16) {
		goto D
	}
	if dP != 0 {
		G = dP
		dM = dO
		goto du
	}
D:
	aY = 0
E:
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = aY
	if aY != 0 {
		w = g
		goto b
	}
	goto aD
dv:
	m.StepsLeft = b - 1
	e7 = Fn12002(m, d, G, c+40)
	a = m.M
	b = m.StepsLeft
	if e7 != 0 {
		aY = e7
		goto E
	}
	lz = *(*int64)(unsafe.Add(a, uint64(dL)))
	lA = *(*int64)(unsafe.Add(a, uint64(l1+72)))
	lB = *(*int64)(unsafe.Add(a, uint64(G)))
	gT = lB
	dO = lA
	gU = lz
	goto dw
t:
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = dq
	w = g
	goto b
aE:
	m.StepsLeft = b - 1
	Fn8702(m, aK, gW)
	a = m.M
	b = m.StepsLeft
	dq = -14
	goto t
aF:
	jn = int32(*(*uint16)(unsafe.Add(a, uint64(c)+26)))
	c8 = jn
	goto L
aG:
	al = cu
	goto aH
aL:
	*(*int64)(unsafe.Add(a, uint64(l1+40))) = cu - al
	goto i
aK:
	m.StepsLeft = b - 1
	Fn8701(m, aK, al)
	a = m.M
	b = m.StepsLeft
	goto i
aJ:
	m.StepsLeft = b - 1
	Fn8700(m, aK, al)
	a = m.M
	b = m.StepsLeft
	goto i
aI:
	m.StepsLeft = b - 1
	Fn8699(m, aK, al)
	a = m.M
	b = m.StepsLeft
	goto i
M:
	*(*int64)(unsafe.Add(a, uint64(l1+40))) = cu - al
	gY = l1 + 24
	lC = *(*int64)(unsafe.Add(a, uint64(gY)))
	*(*int64)(unsafe.Add(a, uint64(gY))) = lC + al
	goto i
q:
	if h == 0 {
		goto F
	}
	bz = h + 212
	if !guarded && uint64(bz)|(m.MemSize.Load()-uint64(bz+4)) >= 1<<48 {
		panic(oob{})
	}
	kf = *(*int32)(unsafe.Add(a, uint64(bz)))
	if kf == 1 {
		goto al
	}
	fy = 1
	fz = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(bz))), base.Ui32(fy)))
	if fz == fy {
		goto al
	}
	if 0 < fz {
		goto F
	}
	m.StepsLeft = b - 1
	Fn8760(m, bz, 3)
	a = m.M
	b = m.StepsLeft
dx:
	w = g
	goto b
d:
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = af
	goto q
am:
	if guarded && uint64(bx) >= m.MaxMem || !guarded && uint64(bx)|(m.MemSize.Load()-uint64(bx+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(bx))) = uint16(ft)
	if jq == 0 {
		goto dy
	}
dz:
	if bH&255 != 0 {
		goto dA
	}
	m.StepsLeft = b - 1
	Fn14924(m, h, l0)
	a = m.M
	b = m.StepsLeft
	aP = r
r:
	m.StepsLeft = b - 1
	a0 = Fn14926(m, d, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = a0
	if a0 != 0 {
		goto dB
	}
dC:
	fw = m.G2
	m.G2 = 0
	cz = m.G1
	if guarded && uint64(cz+12) >= m.MaxMem || !guarded && uint64(cz+12)|(m.MemSize.Load()-uint64(cz+12+4)) >= 1<<48 {
		panic(oob{})
	}
	cA = int64(*(*uint32)(unsafe.Add(a, uint64(cz+12))))
	if guarded && uint64(cA<<3+12018992) >= m.MaxMem || !guarded && uint64(cA<<3+12018992)|(m.MemSize.Load()-uint64(cA<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	lT = *(*int64)(unsafe.Add(a, uint64(cA<<3+12018992)))
	if !guarded && uint64(g+1224)|(m.MemSize.Load()-uint64(g+1224+8)) >= 1<<48 {
		panic(oob{})
	}
	lU = *(*int64)(unsafe.Add(a, uint64(g+1224)))
	by = lT + lU
	if guarded && uint64(by) >= m.MaxMem || !guarded && uint64(by)|(m.MemSize.Load()-uint64(by+4)) >= 1<<48 {
		panic(oob{})
	}
	kd = *(*int32)(unsafe.Add(a, uint64(by)))
	fx = 1
	*(*int32)(unsafe.Add(a, uint64(by))) = kd - fx
	if fw != fx {
		goto an
	}
	cB = m.G3
	if guarded && uint64(cB) >= m.MaxMem || !guarded && uint64(cB)|(m.MemSize.Load()-uint64(cB+4)) >= 1<<48 {
		panic(oob{})
	}
	ke = *(*int32)(unsafe.Add(a, uint64(cB)))
	if ke == 0 {
		goto an
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
	dW = c
	dr = base.I32_wrap_i64(aP)
	goto u
ao:
	if guarded && uint64(aO) >= m.MaxMem || !guarded && uint64(aO)|(m.MemSize.Load()-uint64(aO+2)) >= 1<<48 {
		panic(oob{})
	}
	j7 = int32(*(*uint16)(unsafe.Add(a, uint64(aO))))
	bx = aO
	ft = j7 & -4
	goto am
aN:
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = -93
	w = g
	goto b
aM:
	c9 = 0
	goto aO
aP:
	ad = aZ
	goto aQ
aR:
	if guarded && uint64(g+56) >= m.MaxMem || !guarded && uint64(g+56)|(m.MemSize.Load()-uint64(g+56+4)) >= 1<<48 {
		panic(oob{})
	}
	jt = *(*int32)(unsafe.Add(a, uint64(g+56)))
	if uint64(base.I64_extend_i32_u(jt+(ad+c9)+4)) < uint64(r) {
		w = g
		goto b
	}
	goto aS
aT:
	da = N
	goto aU
aV:
	db = da
	goto aW
aX:
	g1 = base.I64_extend_i32_u(db)
	goto aY
aZ:
	dR = g1
	goto a0
a1:
	cv = r - 557056
	goto a2
dD:
	fd = base.I32_wrap_i64(g2)
	*(*int32)(unsafe.Add(a, uint64(h+116))) = fd
	g4 = h + 112
	jC = *(*int32)(unsafe.Add(a, uint64(g4)))
	*(*int32)(unsafe.Add(a, uint64(g4))) = jC + fd
	g5 = *(*int64)(unsafe.Add(a, uint64(aL)))
	g6 = *(*int64)(unsafe.Add(a, uint64(h+192)))
	lF = g5 - g6
	*(*uint16)(unsafe.Add(a, uint64(h+172))) = uint16(lF)
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = -22
	jD = int32(*(*uint16)(unsafe.Add(a, uint64(l0+4))))
	if jD == 2 {
		goto dE
	}
	if ad == 0 {
		goto dF
	}
	bI = 0
	g8 = g5 + base.I64_extend_i32_s(bI-ad)
	*(*int64)(unsafe.Add(a, uint64(h+200))) = g8
	g9 = h + 180
	jE = *(*int32)(unsafe.Add(a, uint64(g9)))
	*(*int32)(unsafe.Add(a, uint64(g9))) = jE - ad
	if uint64(base.I64_extend_i32_u(ad+40)) <= uint64(r) {
		Q = bI
		goto f
	}
	if !guarded && uint64(g+514)|(m.MemSize.Load()-uint64(g+514+1)) >= 1<<48 {
		panic(oob{})
	}
	jF = int32(*(*uint8)(unsafe.Add(a, uint64(g+514))))
	if aZ == jF {
		Q = bI
		goto f
	}
	lG = g8 - g6
	*(*uint16)(unsafe.Add(a, uint64(h+172))) = uint16(lG)
	Q = bI
f:
	dS = l1 + 16
	jG = *(*int32)(unsafe.Add(a, uint64(h+112)))
	jH = *(*int32)(unsafe.Add(a, uint64(h+116)))
	de = jG - jH
	df = de - Q
	if 0 < df {
		goto dG
	}
	dg = Q
	dh = N
dH:
	hc = h + 192
	lJ = *(*int64)(unsafe.Add(a, uint64(hc)))
	hd = h + 184
	lK = int64(*(*uint32)(unsafe.Add(a, uint64(hd))))
	aM = lJ + lK
	if guarded && uint64(aM+2) >= m.MaxMem || !guarded && uint64(aM+2)|(m.MemSize.Load()-uint64(aM+2+1)) >= 1<<48 {
		panic(oob{})
	}
	jK = int32(*(*uint8)(unsafe.Add(a, uint64(aM+2))))
	if jK == 0 {
		goto dI
	}
	dT = 60
	aq = dg
	ar = dh
	bK = de
	he = aM
	hf = 0
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aq+ar < bK {
		goto dK
	}
dL:
	I = dT + he
	if guarded && uint64(I-4) >= m.MaxMem || !guarded && uint64(I-4)|(m.MemSize.Load()-uint64(I-4+4)) >= 1<<48 {
		panic(oob{})
	}
	jL = *(*int32)(unsafe.Add(a, uint64(I-4)))
	di = jL + bK
	dj = di - aq
	if 0 < dj {
		goto dM
	}
	dk = aq
	dl = ar
dN:
	hl = hf + 1
	lM = *(*int64)(unsafe.Add(a, uint64(hc)))
	lN = int64(*(*uint32)(unsafe.Add(a, uint64(hd))))
	aN = lM + lN
	if guarded && uint64(aN+2) >= m.MaxMem || !guarded && uint64(aN+2)|(m.MemSize.Load()-uint64(aN+2+1)) >= 1<<48 {
		panic(oob{})
	}
	lO = int64(*(*uint8)(unsafe.Add(a, uint64(aN+2))))
	if uint64(hl) < uint64(lO) {
		dT = dT + 16
		aq = dk
		ar = dl
		bK = di
		he = aN
		hf = hl
		goto dJ
	}
	fj = dk
	dm = dl
	fk = di
	bs = aN
dO:
	if guarded && uint64(bs+8) >= m.MaxMem || !guarded && uint64(bs+8)|(m.MemSize.Load()-uint64(bs+8+8)) >= 1<<48 {
		panic(oob{})
	}
	hm = *(*int64)(unsafe.Add(a, uint64(bs+8)))
	if hm != 0 {
		goto dP
	}
	fo = dm
dQ:
	if fo != 0 {
		goto g
	}
G:
	dp = 0
dR:
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = dp
	if dp != 0 {
		goto q
	}
	jP = int32(*(*uint16)(unsafe.Add(a, uint64(l0+4))))
	if jP != 3 {
		goto ap
	}
	jQ = int32(*(*uint16)(unsafe.Add(a, uint64(g+164))))
	if jQ <= N {
		goto ap
	}
	bO = -22
	if !guarded && uint64(g+514)|(m.MemSize.Load()-uint64(g+514+1)) >= 1<<48 {
		panic(oob{})
	}
	jR = int32(*(*uint8)(unsafe.Add(a, uint64(g+514))))
	if N < jR {
		af = bO
		goto d
	}
	if guarded && uint64(g+16) >= m.MaxMem || !guarded && uint64(g+16)|(m.MemSize.Load()-uint64(g+16+8)) >= 1<<48 {
		panic(oob{})
	}
	bt = *(*int64)(unsafe.Add(a, uint64(g+16)))
	if bt == 0 {
		af = bO
		goto d
	}
	if guarded && uint64(bt+32) >= m.MaxMem || !guarded && uint64(bt+32)|(m.MemSize.Load()-uint64(bt+32+8)) >= 1<<48 {
		panic(oob{})
	}
	hp = *(*int64)(unsafe.Add(a, uint64(bt+32)))
	if hp == 0 {
		af = bO
		goto d
	}
	lP = *(*int64)(unsafe.Add(a, uint64(h+200)))
	m.StepsLeft = b - 1
	jS = m.T0[hp].(func(*base.Module, int64, int32) int32)(m, lP, N)
	a = m.M
	b = m.StepsLeft
	if jS == 0 {
		af = bO
		goto d
	}
ap:
	jT = *(*int32)(unsafe.Add(a, uint64(h+112)))
	if jT == 0 {
		goto dS
	}
	ae = *(*int32)(unsafe.Add(a, uint64(c)+52))
	if ae == 0 {
		goto s
	}
	if guarded && uint64(h+24) >= m.MaxMem || !guarded && uint64(h+24)|(m.MemSize.Load()-uint64(h+24+8)) >= 1<<48 {
		panic(oob{})
	}
	cw = *(*int64)(unsafe.Add(a, uint64(h+24)))
	lQ = *(*int64)(unsafe.Add(a, uint64(h+192)))
	lR = int64(*(*uint32)(unsafe.Add(a, uint64(h+184))))
	hq = lQ + lR
	bu = hq + 3
	if guarded && uint64(bu) >= m.MaxMem || !guarded && uint64(bu)|(m.MemSize.Load()-uint64(bu+1)) >= 1<<48 {
		panic(oob{})
	}
	jU = int32(*(*uint8)(unsafe.Add(a, uint64(bu))))
	jV = jU | (int32(uint32(ae)>>15)&8 | (ae&3 | int32(uint32(ae)>>2)&64))
	*(*uint8)(unsafe.Add(a, uint64(bu))) = uint8(jV)
	if ae&262915 == 0 {
		goto s
	}
	if ae&128 == 0 {
		goto s
	}
	cx = hq + 28
	if cx == 0 {
		goto s
	}
	if ae < 0 {
		goto dT
	}
	if guarded && uint64(cw+444) >= m.MaxMem || !guarded && uint64(cw+444)|(m.MemSize.Load()-uint64(cw+444+4)) >= 1<<48 {
		panic(oob{})
	}
	jX = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(cw+444))), base.Ui32(int32(1))))
	fp = jX
dU:
	if !guarded && uint64(cx)|(m.MemSize.Load()-uint64(cx+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(cx))) = fp
s:
	jY = int32(*(*uint8)(unsafe.Add(a, uint64(c)+25)))
	if jY != 0 {
		goto aq
	}
	if guarded && uint64(g+56) >= m.MaxMem || !guarded && uint64(g+56)|(m.MemSize.Load()-uint64(g+56+4)) >= 1<<48 {
		panic(oob{})
	}
	jZ = *(*int32)(unsafe.Add(a, uint64(g+56)))
	if uint64(r) <= uint64(base.I64_extend_i32_u(jZ+(ad+c9))) {
		goto aq
	}
	fq = -90
	if !guarded && uint64(g+512)|(m.MemSize.Load()-uint64(g+512+2)) >= 1<<48 {
		panic(oob{})
	}
	j0 = int32(*(*uint16)(unsafe.Add(a, uint64(g+512))))
	if j0 != 1 {
		af = fq
		goto d
	}
	lS = *(*int64)(unsafe.Add(a, uint64(h+200)))
	bv = *(*int64)(unsafe.Add(a, uint64(h+192)))
	bw = lS - bv
	*(*uint16)(unsafe.Add(a, uint64(h+174))) = uint16(bw)
	if guarded && uint64(bv+bw&65535+12) >= m.MaxMem || !guarded && uint64(bv+bw&65535+12)|(m.MemSize.Load()-uint64(bv+bw&65535+12+2)) >= 1<<48 {
		panic(oob{})
	}
	j1 = int32(*(*uint16)(unsafe.Add(a, uint64(bv+bw&65535+12))))
	if j1 != 129 {
		af = fq
		goto d
	}
aq:
	if ap&65535 != 768 {
		goto dV
	}
dW:
	if guarded && uint64(h+16) >= m.MaxMem || !guarded && uint64(h+16)|(m.MemSize.Load()-uint64(h+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+16))) = g
	j2 = *(*int32)(unsafe.Add(a, uint64(c)+60))
	*(*int32)(unsafe.Add(a, uint64(h+136))) = j2
	j3 = *(*int32)(unsafe.Add(a, uint64(c)+48))
	*(*int32)(unsafe.Add(a, uint64(h+156))) = j3
	hr = *(*int64)(unsafe.Add(a, uint64(c)+40))
	fr = int32(*(*uint8)(unsafe.Add(a, uint64(d+613))))
	switch fr {
	case 0, 1:
		fs = fr
		goto ar
	default:
	case 11:
		goto dX
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[103]) {
		panic(oob{})
	}
	j4 = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if j4 == 0 {
		goto dY
	}
dZ:
	*(*int64)(unsafe.Add(a, uint64(h+32))) = 0
	aO = h + 129
	goto ao
d0:
	m.StepsLeft = b - 1
	Fn12058(m, h, dd, 839748)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	g3 = h + 180
	jz = *(*int32)(unsafe.Add(a, uint64(g3)))
	fc = jz + dd
	*(*int32)(unsafe.Add(a, uint64(g3))) = fc
	bq = h + 112
	if guarded && uint64(bq) >= m.MaxMem || !guarded && uint64(bq)|(m.MemSize.Load()-uint64(bq+4)) >= 1<<48 {
		panic(oob{})
	}
	jA = *(*int32)(unsafe.Add(a, uint64(bq)))
	*(*int32)(unsafe.Add(a, uint64(bq))) = jA + dd
	jB = *(*int32)(unsafe.Add(a, uint64(h+184)))
	if uint32(jB) < uint32(fc) {
		goto d0
	}
	m.G0 = H + 32
	goto dD
dE:
	fe = 0
	if guarded && uint64(g+16) >= m.MaxMem || !guarded && uint64(g+16)|(m.MemSize.Load()-uint64(g+16+8)) >= 1<<48 {
		panic(oob{})
	}
	br = *(*int64)(unsafe.Add(a, uint64(g+16)))
	if br == 0 {
		Q = fe
		goto f
	}
	if guarded && uint64(br) >= m.MaxMem || !guarded && uint64(br)|(m.MemSize.Load()-uint64(br+8)) >= 1<<48 {
		panic(oob{})
	}
	g7 = *(*int64)(unsafe.Add(a, uint64(br)))
	if g7 == 0 {
		Q = fe
		goto f
	}
	ff = 8
	m.StepsLeft = b - 1
	fg = m.T0[g7].(func(*base.Module, int64, int64, int32, int64, int64, int32) int32)(m, h, g, (ap<<(uint(ff)%32)|int32(uint32(ap&65280)>>(uint(ff)%32)))&65535, dJ, 0, N)
	a = m.M
	b = m.StepsLeft
	if 0 <= fg {
		Q = fg
		goto f
	}
	goto q
dF:
	Q = 0
	goto f
g:
	dp = -14
	goto dR
dG:
	if N < 0 {
		goto d1
	}
	lH = *(*int64)(unsafe.Add(a, uint64(h+200)))
	if df < N {
		goto d2
	}
	bJ = N
d3:
	hb = base.I64_extend_i32_u(bJ)
	m.StepsLeft = b - 1
	lI = Fn8693(m, lH+base.I64_extend_i32_s(Q), hb, dS)
	a = m.M
	b = m.StepsLeft
	if lI != hb {
		goto g
	}
	fh = N - bJ
	if fh == 0 {
		goto G
	}
	dg = Q + bJ
	dh = fh
	goto dH
d1:
	if !guarded && m.MemSize.Load() < uint64(_consts[112]) {
		panic(oob{})
	}
	jI = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if jI != 0 {
		goto g
	}
	jJ = 1
	*(*uint8)(unsafe.Add(a, _consts[113])) = uint8(jJ)
	ha = 0
	m.StepsLeft = b - 1
	Fn427(m, 840108, 57, ha, ha)
	a = m.M
	b = m.StepsLeft
	goto g
d2:
	bJ = df
	goto d3
dI:
	fj = dg
	dm = dh
	fk = de
	bs = aM
	goto dO
dK:
	hg = 0
	m.StepsLeft = b - 1
	Fn427(m, 840088, 573, hg, hg)
	a = m.M
	b = m.StepsLeft
	goto dL
dM:
	if guarded && uint64(I-12) >= m.MaxMem || !guarded && uint64(I-12)|(m.MemSize.Load()-uint64(I-12+8)) >= 1<<48 {
		panic(oob{})
	}
	hh = *(*int64)(unsafe.Add(a, uint64(I-12)))
	hi = 0
	if hh&1 == hi {
		goto d4
	}
	hj = hi
d5:
	if guarded && uint64(I) >= m.MaxMem || !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+4)) >= 1<<48 {
		panic(oob{})
	}
	jM = *(*int32)(unsafe.Add(a, uint64(I)))
	if dj < ar {
		goto d6
	}
	bL = ar
d7:
	hk = base.I64_extend_i32_s(bL)
	m.StepsLeft = b - 1
	lL = Fn8695(m, hj, base.I64_extend_i32_u(jM+(aq-bK)), hk, dS)
	a = m.M
	b = m.StepsLeft
	if lL != hk {
		goto g
	}
	fi = ar - bL
	if fi == 0 {
		goto G
	}
	dk = aq + bL
	dl = fi
	goto dN
d4:
	hj = hh
	goto d5
d6:
	bL = dj
	goto d7
dP:
	S = hm
	as = fj
	at = dm
	bM = fk
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if as+at < bM {
		goto d9
	}
ea:
	if guarded && uint64(S+112) >= m.MaxMem || !guarded && uint64(S+112)|(m.MemSize.Load()-uint64(S+112+4)) >= 1<<48 {
		panic(oob{})
	}
	jN = *(*int32)(unsafe.Add(a, uint64(S+112)))
	fl = jN + bM
	dn = fl - as
	if 0 < dn {
		goto eb
	}
	fn = as
	do = at
ec:
	if guarded && uint64(S) >= m.MaxMem || !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+8)) >= 1<<48 {
		panic(oob{})
	}
	ho = *(*int64)(unsafe.Add(a, uint64(S)))
	if ho != 0 {
		S = ho
		as = fn
		at = do
		bM = fl
		goto d8
	}
	fo = do
	goto dQ
d9:
	hn = 0
	m.StepsLeft = b - 1
	Fn427(m, 840088, 597, hn, hn)
	a = m.M
	b = m.StepsLeft
	goto ea
eb:
	if dn < at {
		goto ed
	}
	bN = at
ee:
	m.StepsLeft = b - 1
	jO = Fn12149(m, S, as-bM, dS, bN)
	a = m.M
	b = m.StepsLeft
	if jO != 0 {
		goto g
	}
	fm = at - bN
	if fm == 0 {
		goto G
	}
	fn = as + bN
	do = fm
	goto ec
ed:
	bN = dn
	goto ee
dS:
	af = -22
	goto d
dT:
	jW = *(*int32)(unsafe.Add(a, uint64(c)+56))
	fp = jW
	goto dU
dV:
	*(*uint16)(unsafe.Add(a, uint64(h+168))) = uint16(ap)
	goto dW
ar:
	*(*int64)(unsafe.Add(a, uint64(h+32))) = hr
	dU = h + 129
	if hr == 0 {
		aO = dU
		goto ao
	}
	j6 = int32(*(*uint16)(unsafe.Add(a, uint64(dU))))
	bx = dU
	ft = j6&-4 | fs
	goto am
dX:
	fs = 2
	goto ar
dY:
	j5 = 1
	*(*uint8)(unsafe.Add(a, _consts[104])) = uint8(j5)
	hs = 0
	m.StepsLeft = b - 1
	Fn427(m, 979208, 4501, hs, hs)
	a = m.M
	b = m.StepsLeft
	goto dZ
dy:
	ht = h + 129
	j8 = int32(*(*uint16)(unsafe.Add(a, uint64(ht))))
	j9 = j8 | 512
	*(*uint16)(unsafe.Add(a, uint64(ht))) = uint16(j9)
	goto dz
dA:
	m.StepsLeft = b - 1
	fu = Fn14923(m, h, c+24)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = fu
	if fu != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn14924(m, h, l0)
	a = m.M
	b = m.StepsLeft
	cy = r + ct
	ka = int32(*(*uint16)(unsafe.Add(a, uint64(h+168))))
	if ka != 0 {
		aP = cy
		goto r
	}
	kb = int32(*(*uint8)(unsafe.Add(a, uint64(c)+25)))
	au = kb&127 - 1
	if 4 < uint32(au) {
		aP = cy
		goto r
	}
	if int32(base.Ui32(int32(29))>>(uint(au)%32))&1 == 0 {
		aP = cy
		goto r
	}
	if guarded && uint64(base.I64_extend_i32_s(au)<<1) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(au)<<1)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(au)<<1+int64(_consts[110]))) >= 1<<48 {
		panic(oob{})
	}
	kc = int32(*(*uint16)(unsafe.Add(a, uint64(base.I64_extend_i32_s(au)<<1)+uint64(_consts[111]))))
	*(*uint16)(unsafe.Add(a, uint64(h+168))) = uint16(kc)
	aP = cy
	goto r
dB:
	if a0 <= 0 {
		w = g
		goto b
	}
	if a0 != 2 {
		goto ef
	}
	fv = 0
eg:
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = fv
	if a0 != 2 {
		w = g
		goto b
	}
	goto dC
ef:
	fv = -105
	goto eg
an:
	m.G2 = fw
	dW = c
	dr = base.I32_wrap_i64(aP)
	goto u
F:
	goto dx
al:
	m.StepsLeft = b - 1
	Fn12064(m, h)
	a = m.M
	b = m.StepsLeft
	goto F
ah:
	m.G2 = fA
	K = c
	goto c
eh:
	if aQ == 0 {
		goto H
	}
	aR = aQ + 212
	if guarded && uint64(aR) >= m.MaxMem || !guarded && uint64(aR)|(m.MemSize.Load()-uint64(aR+4)) >= 1<<48 {
		panic(oob{})
	}
	ki = *(*int32)(unsafe.Add(a, uint64(aR)))
	if ki == 1 {
		goto as
	}
	fC = 1
	fD = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(aR))), base.Ui32(fC)))
	if fD == fC {
		goto as
	}
	if 0 < fD {
		goto H
	}
	m.StepsLeft = b - 1
	Fn8760(m, aR, 3)
	a = m.M
	b = m.StepsLeft
ei:
	V = i
	goto e
I:
	m.StepsLeft = b - 1
	Fn265(m, dV)
	a = m.M
	b = m.StepsLeft
	m.G0 = J + 32
	goto eh
ej:
	if !guarded && m.MemSize.Load() < uint64(_consts[105]) {
		panic(oob{})
	}
	l3 = *(*int64)(unsafe.Add(a, _consts[48]))
	dV = l3 + int64(uint64(e)>>6)&288230376151711680
	goto I
a8:
	switch base.I32_wrap_i64(hu) - 1 {
	case 0:
		goto ek
	case 1:
		goto el
	default:
	}
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e))) = base.I64_extend_i32_s(av)
	goto ej
el:
	bB = e + 20
	if guarded && uint64(bB) >= m.MaxMem || !guarded && uint64(bB)|(m.MemSize.Load()-uint64(bB+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(bB))) = av
	if !guarded && m.MemSize.Load() < uint64(_consts[105]) {
		panic(oob{})
	}
	lZ = *(*int64)(unsafe.Add(a, _consts[48]))
	dV = lZ + int64(uint64(bB)>>6)&288230376151711680
	goto I
ek:
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e))) = av
	if !guarded && m.MemSize.Load() < uint64(_consts[105]) {
		panic(oob{})
	}
	lY = *(*int64)(unsafe.Add(a, _consts[48]))
	dV = lY + int64(uint64(e)>>6)&288230376151711680
	goto I
H:
	goto ei
as:
	m.StepsLeft = b - 1
	Fn12064(m, aQ)
	a = m.M
	b = m.StepsLeft
	goto H
N:
	m.G2 = fE
	goto l
a6:
	m.StepsLeft = b - 1
	Fn1492(m, X)
	a = m.M
	b = m.StepsLeft
	goto a7
a4:
	m.StepsLeft = b - 1
	Fn1492(m, X)
	a = m.M
	b = m.StepsLeft
	goto a5
}
func Fn17723(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int64, l5 int64, l6 int64, l7 int64, l8 int64) {
	J := m.StepsLeft
	a := m.M
	var L, aJ, y, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var gz, gA, aX, gB, w, z, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var gC, gD, a8, a9, ba, bb, bc, bd, gE, be, bf, i, bg, bh, bi, bj int32
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, gF int32
	var gG, bz, gH, bA, gI, bB, bC, l, gJ, gK, bD, gL, gM, gN, bE, gO int32
	var gP, gQ, bF, gR, x, O, A, bG, gS, bH, gT, bI, bJ, bK, bL, bM int32
	var gU, gV, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, b, B, bX, gW int32
	var bY, gX, bZ, b0, b1, b2, b3, gY, gZ, b4, b5, b6, b7, b8, b9, ca int32
	var cb, cc, cd, c, T, U, V, C, ce, g0, cf, g1, cg, ch, ci, cj int32
	var ck, g2, g3, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, d, D, cv int32
	var g4, cw, g5, cx, cy, cz, cA, cB, g6, g7, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, cK, cL, e, E, cM, g8, cN, g9, cO, cP, cQ, cR, cS, ha int32
	var hb, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, g, F, c3, hc, c4 int32
	var hd, c5, c6, c7, c8, c9, he, hf, da, db, dc, dd, de, df, dg, dh int32
	var di, dj, h, G, dk, hg, dl, dm, dn, do, dp, dq, hh, hi, dr, ds int32
	var dt, du, dv, dw, dx, dy, dz, dA, hj, p, q, r, s, t, u, v int32
	var Q, R int32
	var hk, H, hl, j, I, dB, dC, dD, dE, dF, W, X, dG, dH, dI, dJ int64
	var Y, Z, dK, dL, hm, hn, ho, hp, N, dM, dN, dO, dP, dQ, aa, ab int64
	var dR, dS, dT, dU, ac, ad, dV, P, hq, k, S, K, dW, dX, dY, dZ int64
	var d0, ae, af, d1, d2, d3, d4, ag, ah, d5, d6, d7, ai, aj, d8, hr int64
	var hs, ht, hu, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int64
	var em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, ak, al int64
	var eA, eB, eC, eD, f, eE, eF, eG, eH, am, an, eI, eJ, eK, eL, eM int64
	var eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2 int64
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, ao, fe, ap, aq, ff int64
	var fg, fh, fi, fj, fk, fl, ar, fm, fn, fo, fp, as, fq, at, au, fr int64
	var fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, av, fD, aw, ax, fE int64
	var fF, fG, fH, fI, fJ, fK, fL, fM, ay, fN, az, aA, fO, fP, fQ, fR int64
	var fS, fT, fU, fV, fW, fX, fY, fZ, aB, f0, aC, aD, f1, f2, f3, f4 int64
	var f5, f6, f7, f8, f9, ga, gb, gc, aE, gd, aF, aG, ge, gf, gg, gh int64
	var gi, gj, gk, gl, gm, gn, aH, gp, gq, aI, gr, gs, gt, gu, gv, gw int64
	var gx, gy, n, o int64
	L = 0
	hk = m.G0
	H = hk - 32
	m.G0 = H
	switch base.I32_wrap_i64(base.I64_extend_i32_u(l1)&3) - 1 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
	hl = m.G0
	j = hl - 48
	m.G0 = j
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(j)+24)) = l6
	*(*int64)(unsafe.Add(a, uint64(j)+16)) = l5
	*(*int64)(unsafe.Add(a, uint64(j)+8)) = l4
	*(*int64)(unsafe.Add(a, uint64(j))) = l3
	I = 0
u:
	J--
	if J < 0 {
		J = base.StepsOut(m, J)
	}
	if uint64(l7) <= uint64(I) {
		w = 0
		goto e
	}
	if guarded && uint64(j+16+I) >= m.MaxMem || !guarded && uint64(j+16+I)|(m.MemSize.Load()-uint64(j+16+I+1)) >= 1<<48 {
		panic(oob{})
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint64(j+16+I))))
	if guarded && uint64(I+j) >= m.MaxMem || !guarded && uint64(I+j)|(m.MemSize.Load()-uint64(I+j+1)) >= 1<<48 {
		panic(oob{})
	}
	y = int32(*(*int8)(unsafe.Add(a, uint64(I+j))))
	switch base.I32_wrap_i64(base.I64_extend_i32_u(l2)&31) - 1 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	case 5:
		goto A
	case 6:
		goto B
	case 7:
		goto C
	case 8:
		goto D
	case 9:
		goto E
	case 10:
		goto F
	case 11:
		goto G
	case 12:
		goto H
	case 13:
		goto I
	case 14:
		goto J
	default:
	}
	w = (base.I32_clz((int32(uint32(y)>>1)^y)&255) - 25) & 15
e:
	if guarded && uint64(j+32+I) >= m.MaxMem || !guarded && uint64(j+32+I)|(m.MemSize.Load()-uint64(j+32+I+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(j+32+I))) = uint8(w)
	dL = I + 1
	if dL != 16 {
		I = dL
		goto u
	}
	if !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+48)) >= 1<<48 {
		panic(oob{})
	}
	hm = *(*int64)(unsafe.Add(a, uint64(j)+40))
	if guarded && uint64(H) >= m.MaxMem || !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(H)+8)) = hm
	hn = *(*int64)(unsafe.Add(a, uint64(j)+32))
	*(*int64)(unsafe.Add(a, uint64(H))) = hn
	m.G0 = j + 48
	ho = *(*int64)(unsafe.Add(a, uint64(H)+8))
	hp = *(*int64)(unsafe.Add(a, uint64(H)))
	n = ho
	o = hp
a:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0))) = o
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = n
	m.G0 = H + 32
	m.StepsLeft = J
	return
d:
	O = 0
	if uint64(l7) < 2 {
		goto K
	}
	e9 = 16
	fa = l6<<48 | int64(uint64(l5)>>(uint(e9)%64))
	fb = int64(uint64(l3) >> (uint(e9) % 64))
	A = base.I32_extend16_s(base.I32_wrap_i64(fb))
	switch base.I32_wrap_i64(N&31) - 1 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	case 4:
		goto P
	case 5:
		goto Q
	case 6:
		goto R
	case 7:
		goto S
	case 8:
		goto T
	case 9:
		goto U
	case 10:
		goto V
	case 11:
		goto W
	case 12:
		goto X
	case 13:
		goto Y
	case 14:
		goto Z
	default:
	}
	b = (base.I32_clz((int32(uint32(A)>>1)^A)&65535) - 17) & 31
f:
	if l7 == 2 {
		goto aa
	}
	ar = 32
	fm = l6<<(uint(ar)%64) | int64(uint64(l5)>>(uint(ar)%64))
	fn = int64(uint64(l3) >> (uint(ar) % 64))
	B = base.I32_extend16_s(base.I32_wrap_i64(fn))
	switch base.I32_wrap_i64(N&31) - 1 {
	case 0:
		goto ab
	case 1:
		goto ac
	case 2:
		goto ad
	case 3:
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
	default:
	}
	c = (base.I32_clz((int32(uint32(B)>>1)^B)&65535) - 17) & 31
g:
	if 4 <= uint64(l7) {
		goto aq
	}
	T = c
	U = b
	V = 0
p:
	p = O
	q = V
	r = L
	s = L
	t = T
	u = U
	v = L
c:
	Q = 65535
	R = 16
	gy = 32
	n = base.I64_extend_i32_u(r&Q|s<<(uint(R)%32)) | base.I64_extend_i32_u(q&Q|p<<(uint(R)%32))<<(uint(gy)%64)
	o = base.I64_extend_i32_u(x&Q|u<<(uint(R)%32)) | base.I64_extend_i32_u(t&Q|v<<(uint(R)%32))<<(uint(gy)%64)
	goto a
q:
	gR = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(gR)
	x = bF
	goto d
t:
	d9 = base.I64_extend_i32_u(l2)
	switch base.I32_wrap_i64(d9&31) - 1 {
	case 0:
		goto ar
	case 1:
		goto as
	case 2:
		goto at
	case 3:
		goto au
	case 4:
		goto av
	case 5:
		goto aw
	case 6:
		goto ax
	case 7:
		goto ay
	case 8:
		goto az
	case 9:
		goto aA
	case 10:
		goto aB
	case 11:
		goto aC
	case 12:
		goto aD
	case 13:
		goto aE
	case 14:
		goto aF
	default:
	}
	ea = 1
	f = (base.I64_clz(l3>>(uint(ea)%64)^l3) - ea) & 127
h:
	if uint64(l7) < 2 {
		n = 0
		o = f
		goto a
	}
	switch base.I32_wrap_i64(d9&31) - 1 {
	case 0:
		goto aG
	case 1:
		goto aH
	case 2:
		goto aI
	case 3:
		goto aJ
	case 4:
		goto aK
	case 5:
		goto aL
	case 6:
		goto aM
	case 7:
		goto aN
	case 8:
		goto aO
	case 9:
		goto aP
	case 10:
		goto aQ
	case 11:
		goto aR
	case 12:
		goto aS
	case 13:
		goto aT
	case 14:
		goto aU
	default:
	}
	e8 = 1
	n = (base.I64_clz(l4>>(uint(e8)%64)^l4) - e8) & 127
	o = f
	goto a
s:
	P = H + 16
	hq = m.G0
	k = hq - 48
	m.G0 = k
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(k)+24)) = l6
	*(*int64)(unsafe.Add(a, uint64(k)+16)) = l5
	*(*int64)(unsafe.Add(a, uint64(k)+8)) = l4
	*(*int64)(unsafe.Add(a, uint64(k))) = l3
	S = 0
aV:
	J--
	if J < 0 {
		J = base.StepsOut(m, J)
	}
	K = S << 2
	if uint64(l7) <= uint64(S) {
		l = 0
		goto b
	}
	if guarded && uint64(k+16+K) >= m.MaxMem || !guarded && uint64(k+16+K)|(m.MemSize.Load()-uint64(k+16+K+4)) >= 1<<48 {
		panic(oob{})
	}
	bf = *(*int32)(unsafe.Add(a, uint64(k+16+K)))
	if guarded && uint64(K+k) >= m.MaxMem || !guarded && uint64(K+k)|(m.MemSize.Load()-uint64(K+k+4)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int32)(unsafe.Add(a, uint64(K+k)))
	switch base.I32_wrap_i64(base.I64_extend_i32_u(l2)&31) - 1 {
	case 0:
		goto aW
	case 1:
		goto aX
	case 2:
		goto aY
	case 3:
		goto aZ
	case 4:
		goto a0
	case 5:
		goto a1
	case 6:
		goto a2
	case 7:
		goto a3
	case 8:
		goto a4
	case 9:
		goto a5
	case 10:
		goto a6
	case 11:
		goto a7
	case 12:
		goto a8
	case 13:
		goto a9
	case 14:
		goto ba
	case 15:
		goto bb
	case 16:
		goto bc
	default:
	}
	bg = 1
	l = (base.I32_clz(i>>(uint(bg)%32)^i) - bg) & 63
b:
	if guarded && uint64(K+(k+32)) >= m.MaxMem || !guarded && uint64(K+(k+32))|(m.MemSize.Load()-uint64(K+(k+32)+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(K+(k+32)))) = l
	d8 = S + 1
	if d8 != 4 {
		S = d8
		goto aV
	}
	if !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+48)) >= 1<<48 {
		panic(oob{})
	}
	hr = *(*int64)(unsafe.Add(a, uint64(k)+40))
	if guarded && uint64(P) >= m.MaxMem || !guarded && uint64(P)|(m.MemSize.Load()-uint64(P+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(P)+8)) = hr
	hs = *(*int64)(unsafe.Add(a, uint64(k)+32))
	*(*int64)(unsafe.Add(a, uint64(P))) = hs
	m.G0 = k + 48
	if guarded && uint64(H) >= m.MaxMem || !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+32)) >= 1<<48 {
		panic(oob{})
	}
	ht = *(*int64)(unsafe.Add(a, uint64(H)+24))
	hu = *(*int64)(unsafe.Add(a, uint64(H)+16))
	n = ht
	o = hu
	goto a
r:
	z = base.I32_extend16_s(base.I32_wrap_i64(l3))
	N = base.I64_extend_i32_u(l2)
	switch base.I32_wrap_i64(N&31) - 1 {
	case 0:
		goto bd
	case 1:
		goto be
	case 2:
		goto bf
	case 3:
		goto bg
	case 4:
		goto bh
	case 5:
		goto bi
	case 6:
		goto bj
	case 7:
		goto bk
	case 8:
		goto bl
	case 9:
		goto bm
	case 10:
		goto bn
	case 11:
		goto bo
	case 12:
		goto bp
	case 13:
		goto bq
	case 14:
		goto br
	default:
	}
	x = (base.I32_clz((int32(uint32(z)>>1)^z)&65535) - 17) & 31
	goto d
J:
	dI = base.I64_extend_i32_s(y)
	dJ = base.I64_extend_i32_u(aJ) & 255
	Y = dJ + dI
	Z = dI>>63 + base.I64_extend_i32_u(base.B2i32(uint64(Y) < uint64(dJ)))
	if Z < 0 {
		goto bs
	}
	dK = 0
	if Z == dK {
		goto bt
	}
	aX = base.B2i32(Z != dK)
bu:
	if aX == 0 {
		w = base.I32_wrap_i64(Y)
		goto e
	}
	gB = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(gB)
	w = 255
	goto e
m:
	gz = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(gz)
	w = 127
	goto e
I:
	W = base.I64_extend8_s(base.I64_extend_i32_u(aJ))
	X = W + base.I64_extend_i32_u(y)&255
	dG = base.I64_extend_i32_u(base.B2i32(uint64(X) < uint64(W))) + W>>63
	dH = 0
	if dG == dH {
		goto bv
	}
	aW = base.B2i32(dG < dH)
bw:
	if aW == 0 {
		goto m
	}
	w = base.I32_wrap_i64(X)
	goto e
H:
	w = y >> 7
	goto e
G:
	aU = 0
	if y <= aU {
		goto bx
	}
	aV = aU
by:
	w = aV
	goto e
F:
	if y != 0 {
		goto bz
	}
	aT = -1
bA:
	w = aT
	goto e
E:
	w = y>>7 ^ -1
	goto e
D:
	aR = 0
	if aR < y {
		goto bB
	}
	aS = aR
bC:
	w = aS
	goto e
C:
	w = 0 - y
	goto e
B:
	dE = base.I64_extend_i32_s(y)
	dF = dE >> 63
	w = base.I32_wrap_i64(dE ^ dF - dF)
	goto e
A:
	if y == -128 {
		goto m
	}
	w = 0 - y
	goto e
z:
	dB = base.I64_extend_i32_s(y)
	dC = dB >> 63
	dD = dB ^ dC - dC
	if 128 <= uint64(dD) {
		goto m
	}
	w = base.I32_wrap_i64(dD)
	goto e
y:
	aK = 4
	aL = y&15<<(uint(aK)%32) | int32(uint32(y&240)>>(uint(aK)%32))
	aM = 2
	aN = 51
	aO = int32(uint32(aL)>>(uint(aM)%32))&aN | aL&aN<<(uint(aM)%32)
	aP = 1
	aQ = 85
	w = int32(uint32(aO)>>(uint(aP)%32))&aQ | aO&aQ<<(uint(aP)%32)
	goto e
x:
	w = y ^ -1
	goto e
w:
	w = base.I32_popcnt(y & 255)
	goto e
v:
	w = base.I32_clz(y&255) - 24
	goto e
bB:
	aS = -1
	goto bC
bz:
	aT = 0
	goto bA
bx:
	aV = -1
	goto by
bv:
	aW = base.B2i32(uint64(X) < 128)
	goto bw
bs:
	gA = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(gA)
	w = 0
	goto e
bt:
	aX = base.B2i32(255 < uint64(Y))
	goto bu
br:
	dT = base.I64_extend_i32_s(z)
	dU = l5 & 65535
	ac = dU + dT
	ad = dT>>63 + base.I64_extend_i32_u(base.B2i32(uint64(ac) < uint64(dU)))
	if ad < 0 {
		goto bD
	}
	dV = 0
	if ad == dV {
		goto bE
	}
	be = base.B2i32(ad != dV)
bF:
	if be == 0 {
		goto bG
	}
	bF = 65535
	goto q
bq:
	aa = base.I64_extend16_s(l5)
	ab = aa + l3&65535
	dR = base.I64_extend_i32_u(base.B2i32(uint64(ab) < uint64(aa))) + aa>>63
	dS = 0
	if dR == dS {
		goto bH
	}
	bd = base.B2i32(dR < dS)
bI:
	if bd != 0 {
		goto bJ
	}
	gE = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(gE)
	x = 32767
	goto d
bp:
	x = z >> 15
	goto d
bo:
	bb = 0
	if z <= bb {
		goto bK
	}
	bc = bb
bL:
	x = bc
	goto d
bn:
	if z != 0 {
		goto bM
	}
	ba = -1
bN:
	x = ba
	goto d
bm:
	x = z>>15 ^ -1
	goto d
bl:
	a8 = 0
	if a8 < z {
		goto bO
	}
	a9 = a8
bP:
	x = a9
	goto d
bk:
	x = 0 - z
	goto d
bj:
	dP = base.I64_extend_i32_s(z)
	dQ = dP >> 63
	x = base.I32_wrap_i64(dP ^ dQ - dQ)
	goto d
bi:
	if z != -32768 {
		goto bQ
	}
	gD = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(gD)
	x = 32767
	goto d
bh:
	dM = base.I64_extend_i32_s(z)
	dN = dM >> 63
	dO = dM ^ dN - dN
	if uint64(dO) < 32768 {
		goto bR
	}
	gC = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(gC)
	x = 32767
	goto d
bg:
	aY = 8
	aZ = z<<(uint(aY)%32) | int32(uint32(z&65280)>>(uint(aY)%32))
	a0 = 4
	a1 = 3855
	a2 = int32(uint32(aZ)>>(uint(a0)%32))&a1 | aZ&a1<<(uint(a0)%32)
	a3 = 2
	a4 = 13107
	a5 = int32(uint32(a2)>>(uint(a3)%32))&a4 | a2&a4<<(uint(a3)%32)
	a6 = 1
	a7 = 21845
	x = int32(uint32(a5)>>(uint(a6)%32))&a7 | a5&a7<<(uint(a6)%32)
	goto d
bf:
	x = z ^ -1
	goto d
be:
	x = base.I32_popcnt(z & 65535)
	goto d
bd:
	x = base.I32_clz(z&65535) - 16
	goto d
bR:
	x = base.I32_wrap_i64(dO)
	goto d
bQ:
	x = 0 - z
	goto d
bO:
	a9 = -1
	goto bP
bM:
	ba = 0
	goto bN
bK:
	bc = -1
	goto bL
bH:
	bd = base.B2i32(uint64(ab) < 32768)
	goto bI
bJ:
	x = base.I32_wrap_i64(ab)
	goto d
bD:
	bF = 0
	goto q
bE:
	be = base.B2i32(65535 < uint64(ac))
	goto bF
bG:
	x = base.I32_wrap_i64(ac)
	goto d
bc:
	if uint32(i) < 1073741824 {
		l = -1
		goto b
	}
	if i < 0 {
		goto bS
	}
	d6 = 1
bT:
	d7 = base.I64_extend_i32_u(int32(uint32(i)>>22)&1022) | d6
	ai = 511
	aj = d7 * 513
	bB = -2147483648
bU:
	J--
	if J < 0 {
		J = base.StepsOut(m, J)
	}
	bC = bB + 4194304
	if uint64(aj*(ai+2)) < 268435456 {
		ai = ai + 1
		aj = aj + d7
		bB = bC
		goto bU
	}
	l = bC & -8388608
	goto b
bb:
	if 0 <= i {
		l = -1
		goto b
	}
	bA = 22
	gI = base.I32_div_u_s(int32(524288), int32(uint32(i)>>(uint(bA)%32))|1)
	l = (gI<<(uint(bA)%32) + 4194304) & -8388608
	goto b
ba:
	d3 = base.I64_extend_i32_s(i)
	d4 = base.I64_extend_i32_u(bf)
	ag = d4 + d3
	ah = d3>>63 + base.I64_extend_i32_u(base.B2i32(uint64(ag) < uint64(d4)))
	if ah < 0 {
		goto bV
	}
	d5 = 0
	if ah == d5 {
		goto bW
	}
	bz = base.B2i32(ah != d5)
bX:
	if bz == 0 {
		l = base.I32_wrap_i64(ag)
		goto b
	}
	gH = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(gH)
	l = -1
	goto b
n:
	gF = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(gF)
	l = 2147483647
	goto b
a9:
	ae = base.I64_extend_i32_s(bf)
	af = ae + base.I64_extend_i32_u(i)
	d1 = base.I64_extend_i32_u(base.B2i32(uint64(af) < uint64(ae))) + ae>>63
	d2 = 0
	if d1 == d2 {
		goto bY
	}
	by = base.B2i32(d1 < d2)
bZ:
	if by == 0 {
		goto n
	}
	l = base.I32_wrap_i64(af)
	goto b
a8:
	l = i >> 31
	goto b
a7:
	bw = 0
	if i <= bw {
		goto b0
	}
	bx = bw
b1:
	l = bx
	goto b
a6:
	if i != 0 {
		goto b2
	}
	bv = -1
b3:
	l = bv
	goto b
a5:
	l = (i ^ -1) >> 31
	goto b
a4:
	bt = 0
	if bt < i {
		goto b4
	}
	bu = bt
b5:
	l = bu
	goto b
a3:
	l = 0 - i
	goto b
a2:
	dZ = base.I64_extend_i32_s(i)
	d0 = dZ >> 63
	l = base.I32_wrap_i64(dZ ^ d0 - d0)
	goto b
a1:
	if i == -2147483648 {
		goto n
	}
	l = 0 - i
	goto b
a0:
	dW = base.I64_extend_i32_s(i)
	dX = dW >> 63
	dY = dW ^ dX - dX
	if 2147483648 <= uint64(dY) {
		goto n
	}
	l = base.I32_wrap_i64(dY)
	goto b
aZ:
	bh = 24
	bi = 65280
	bj = 8
	bk = i<<(uint(bh)%32) | i&bi<<(uint(bj)%32) | (int32(uint32(i)>>(uint(bj)%32))&bi | int32(uint32(i)>>(uint(bh)%32)))
	bl = 4
	bm = 252645135
	bn = int32(uint32(bk)>>(uint(bl)%32))&bm | bk&bm<<(uint(bl)%32)
	bo = 2
	bp = 858993459
	bq = int32(uint32(bn)>>(uint(bo)%32))&bp | bn&bp<<(uint(bo)%32)
	br = 1
	bs = 1431655765
	l = int32(uint32(bq)>>(uint(br)%32))&bs | bq&bs<<(uint(br)%32)
	goto b
aY:
	l = i ^ -1
	goto b
aX:
	l = base.I32_popcnt(i)
	goto b
aW:
	l = base.I32_clz(i)
	goto b
b4:
	bu = -1
	goto b5
b2:
	bv = 0
	goto b3
b0:
	bx = -1
	goto b1
bY:
	by = base.B2i32(uint64(af) < 2147483648)
	goto bZ
bV:
	gG = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(gG)
	l = 0
	goto b
bW:
	bz = base.B2i32(4294967295 < uint64(ag))
	goto bX
bS:
	d6 = 2
	goto bT
aF:
	eB = l3 + l5
	eC = base.I64_extend_i32_u(base.B2i32(uint64(eB) < uint64(l5))) + l3>>63
	if eC < 0 {
		goto b6
	}
	if eC == 0 {
		f = eB
		goto h
	}
	eD = -1
b7:
	gM = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(gM)
	f = eD
	goto h
aE:
	ak = l3 + l5
	al = 0
	eA = base.I64_extend_i32_u(base.B2i32(uint64(ak) < uint64(l5))) + l5>>63
	if eA == al {
		goto b8
	}
	bD = base.B2i32(eA < al)
b9:
	if bD != 0 {
		f = ak
		goto h
	}
	gL = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(gL)
	f = 9223372036854775807
	goto h
aD:
	f = l3 >> 63
	goto h
aC:
	ey = 0
	if l3 <= ey {
		goto ca
	}
	ez = ey
cb:
	f = ez
	goto h
aB:
	ew = 0
	if l3 == ew {
		goto cc
	}
	ex = ew
cd:
	f = ex
	goto h
aA:
	f = (l3 ^ -1) >> 63
	goto h
az:
	eu = 0
	if eu < l3 {
		goto ce
	}
	ev = eu
cf:
	f = ev
	goto h
ay:
	f = 0 - l3
	goto h
ax:
	et = l3 >> 63
	f = l3 ^ et - et
	goto h
aw:
	if l3 != int64(-9223372036854775807-1) {
		goto cg
	}
	gK = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(gK)
	f = 9223372036854775807
	goto h
av:
	er = l3 >> 63
	es = l3 ^ er - er
	if 0 <= es {
		f = es
		goto h
	}
	gJ = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(gJ)
	f = 9223372036854775807
	goto h
au:
	eb = 56
	ec = 65280
	ed = 40
	ee = 16711680
	ef = 24
	eg = 4278190080
	eh = 8
	ei = l3<<(uint(eb)%64) | l3&ec<<(uint(ed)%64) | (l3&ee<<(uint(ef)%64) | l3&eg<<(uint(eh)%64)) | (int64(uint64(l3)>>(uint(eh)%64))&eg | int64(uint64(l3)>>(uint(ef)%64))&ee | (int64(uint64(l3)>>(uint(ed)%64))&ec | int64(uint64(l3)>>(uint(eb)%64))))
	ej = 4
	ek = 1085102592571150095
	el = int64(uint64(ei)>>(uint(ej)%64))&ek | ei&ek<<(uint(ej)%64)
	em = 2
	en = 3689348814741910323
	eo = int64(uint64(el)>>(uint(em)%64))&en | el&en<<(uint(em)%64)
	ep = 1
	eq = 6148914691236517205
	f = int64(uint64(eo)>>(uint(ep)%64))&eq | eo&eq<<(uint(ep)%64)
	goto h
at:
	f = l3 ^ -1
	goto h
as:
	f = base.I64_popcnt(l3)
	goto h
ar:
	f = base.I64_clz(l3)
	goto h
cg:
	f = 0 - l3
	goto h
ce:
	ev = -1
	goto cf
cc:
	ex = -1
	goto cd
ca:
	ez = -1
	goto cb
b8:
	bD = base.B2i32(al <= ak)
	goto b9
b6:
	eD = 0
	goto b7
aS:
	n = l4 >> 63
	o = f
	goto a
aG:
	n = base.I64_clz(l4)
	o = f
	goto a
aH:
	n = base.I64_popcnt(l4)
	o = f
	goto a
aI:
	n = l4 ^ -1
	o = f
	goto a
aJ:
	eS = 56
	eT = 65280
	eU = 40
	eV = 16711680
	eW = 24
	eX = 4278190080
	eY = 8
	eZ = l4<<(uint(eS)%64) | l4&eT<<(uint(eU)%64) | (l4&eV<<(uint(eW)%64) | l4&eX<<(uint(eY)%64)) | (int64(uint64(l4)>>(uint(eY)%64))&eX | int64(uint64(l4)>>(uint(eW)%64))&eV | (int64(uint64(l4)>>(uint(eU)%64))&eT | int64(uint64(l4)>>(uint(eS)%64))))
	e0 = 4
	e1 = 1085102592571150095
	e2 = int64(uint64(eZ)>>(uint(e0)%64))&e1 | eZ&e1<<(uint(e0)%64)
	e3 = 2
	e4 = 3689348814741910323
	e5 = int64(uint64(e2)>>(uint(e3)%64))&e4 | e2&e4<<(uint(e3)%64)
	e6 = 1
	e7 = 6148914691236517205
	n = int64(uint64(e5)>>(uint(e6)%64))&e7 | e5&e7<<(uint(e6)%64)
	o = f
	goto a
aK:
	eQ = l4 >> 63
	eR = l4 ^ eQ - eQ
	if 0 <= eR {
		n = eR
		o = f
		goto a
	}
	gQ = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(gQ)
	n = 9223372036854775807
	o = f
	goto a
aL:
	if l4 != int64(-9223372036854775807-1) {
		goto ch
	}
	gP = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(gP)
	n = 9223372036854775807
	o = f
	goto a
aM:
	eP = l4 >> 63
	n = l4 ^ eP - eP
	o = f
	goto a
aN:
	n = 0 - l4
	o = f
	goto a
aO:
	eN = 0
	if eN < l4 {
		goto ci
	}
	eO = eN
cj:
	n = eO
	o = f
	goto a
aP:
	n = l4>>63 ^ -1
	o = f
	goto a
aQ:
	eL = 0
	if l4 == eL {
		goto ck
	}
	eM = eL
cl:
	n = eM
	o = f
	goto a
aR:
	eJ = 0
	if l4 <= eJ {
		goto cm
	}
	eK = eJ
cn:
	n = eK
	o = f
	goto a
aT:
	am = l4 + l6
	an = 0
	eI = base.I64_extend_i32_u(base.B2i32(uint64(am) < uint64(l6))) + l6>>63
	if eI == an {
		goto co
	}
	bE = base.B2i32(eI < an)
cp:
	if bE != 0 {
		n = am
		o = f
		goto a
	}
	gO = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(gO)
	n = 9223372036854775807
	o = f
	goto a
aU:
	eE = 0
	eF = l4 + l6
	eG = base.I64_extend_i32_u(base.B2i32(uint64(eF) < uint64(l6))) + l4>>63
	if eE <= eG {
		goto cq
	}
	eH = eE
cr:
	gN = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(gN)
	n = eH
	o = f
	goto a
cq:
	if eG == 0 {
		n = eF
		o = f
		goto a
	}
	eH = -1
	goto cr
co:
	bE = base.B2i32(an <= am)
	goto cp
cm:
	eK = -1
	goto cn
ck:
	eM = -1
	goto cl
ci:
	eO = -1
	goto cj
ch:
	n = 0 - l4
	o = f
	goto a
aq:
	fy = 48
	fz = l6<<16 | int64(uint64(l5)>>(uint(fy)%64))
	fA = int64(uint64(l3) >> (uint(fy) % 64))
	C = base.I32_extend16_s(base.I32_wrap_i64(fA))
	switch base.I32_wrap_i64(N&31) - 1 {
	case 0:
		goto cs
	case 1:
		goto ct
	case 2:
		goto cu
	case 3:
		goto cv
	case 4:
		goto cw
	case 5:
		goto cx
	case 6:
		goto cy
	case 7:
		goto cz
	case 8:
		goto cA
	case 9:
		goto cB
	case 10:
		goto cC
	case 11:
		goto cD
	case 12:
		goto cE
	case 13:
		goto cF
	case 14:
		goto cG
	default:
	}
	d = (base.I32_clz((int32(uint32(C)>>1)^C)&65535) - 17) & 31
i:
	if l7 == 4 {
		goto cH
	}
	D = base.I32_extend16_s(base.I32_wrap_i64(l4))
	switch base.I32_wrap_i64(N&31) - 1 {
	case 0:
		goto cI
	case 1:
		goto cJ
	case 2:
		goto cK
	case 3:
		goto cL
	case 4:
		goto cM
	case 5:
		goto cN
	case 6:
		goto cO
	case 7:
		goto cP
	case 8:
		goto cQ
	case 9:
		goto cR
	case 10:
		goto cS
	case 11:
		goto cT
	case 12:
		goto cU
	case 13:
		goto cV
	case 14:
		goto cW
	default:
	}
	e = (base.I32_clz((int32(uint32(D)>>1)^D)&65535) - 17) & 31
j:
	if uint64(l7) < 6 {
		goto cX
	}
	fV = 16
	fW = int64(uint64(l6) >> (uint(fV) % 64))
	fX = int64(uint64(l4) >> (uint(fV) % 64))
	E = base.I32_extend16_s(base.I32_wrap_i64(fX))
	switch base.I32_wrap_i64(N&31) - 1 {
	case 0:
		goto cY
	case 1:
		goto cZ
	case 2:
		goto c0
	case 3:
		goto c1
	case 4:
		goto c2
	case 5:
		goto c3
	case 6:
		goto c4
	case 7:
		goto c5
	case 8:
		goto c6
	case 9:
		goto c7
	case 10:
		goto c8
	case 11:
		goto c9
	case 12:
		goto da
	case 13:
		goto db
	case 14:
		goto dc
	default:
	}
	g = (base.I32_clz((int32(uint32(E)>>1)^E)&65535) - 17) & 31
k:
	if l7 == 6 {
		goto dd
	}
	f8 = 32
	f9 = int64(uint64(l6) >> (uint(f8) % 64))
	ga = int64(uint64(l4) >> (uint(f8) % 64))
	F = base.I32_extend16_s(base.I32_wrap_i64(ga))
	switch base.I32_wrap_i64(N&31) - 1 {
	case 0:
		goto de
	case 1:
		goto df
	case 2:
		goto dg
	case 3:
		goto dh
	case 4:
		goto di
	case 5:
		goto dj
	case 6:
		goto dk
	case 7:
		goto dl
	case 8:
		goto dm
	case 9:
		goto dn
	case 10:
		goto do
	case 11:
		goto dp
	case 12:
		goto dq
	case 13:
		goto dr
	case 14:
		goto ds
	default:
	}
	h = (base.I32_clz((int32(uint32(F)>>1)^F)&65535) - 17) & 31
l:
	if uint64(l7) < 8 {
		p = O
		q = h
		r = e
		s = g
		t = c
		u = b
		v = d
		goto c
	}
	gl = int64(uint64(l4) >> 48)
	G = base.I32_extend16_s(base.I32_wrap_i64(gl))
	switch base.I32_wrap_i64(N&31) - 1 {
	case 0:
		goto dt
	case 1:
		goto du
	case 2:
		goto dv
	case 3:
		goto dw
	case 4:
		goto dx
	case 5:
		goto dy
	case 6:
		goto dz
	case 7:
		goto dA
	case 8:
		goto dB
	case 9:
		goto dC
	case 10:
		goto dD
	case 11:
		goto dE
	case 12:
		goto dF
	case 13:
		goto dG
	case 14:
		goto dH
	default:
	}
	p = (base.I32_clz((int32(uint32(G)>>1)^G)&65535) - 17) & 31
	q = h
	r = e
	s = g
	t = c
	u = b
	v = d
	goto c
K:
	T = L
	U = L
	V = 0
	goto p
L:
	b = base.I32_clz(A&65535) - 16
	goto f
M:
	b = base.I32_popcnt(A & 65535)
	goto f
N:
	b = A ^ -1
	goto f
O:
	bN = 8
	bO = A<<(uint(bN)%32) | int32(uint32(A&65280)>>(uint(bN)%32))
	bP = 4
	bQ = 3855
	bR = int32(uint32(bO)>>(uint(bP)%32))&bQ | bO&bQ<<(uint(bP)%32)
	bS = 2
	bT = 13107
	bU = int32(uint32(bR)>>(uint(bS)%32))&bT | bR&bT<<(uint(bS)%32)
	bV = 1
	bW = 21845
	b = int32(uint32(bU)>>(uint(bV)%32))&bW | bU&bW<<(uint(bV)%32)
	goto f
P:
	fj = base.I64_extend_i32_s(A)
	fk = fj >> 63
	fl = fj ^ fk - fk
	if uint64(fl) < 32768 {
		goto dI
	}
	gV = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(gV)
	b = 32767
	goto f
Q:
	if A != -32768 {
		goto dJ
	}
	gU = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(gU)
	b = 32767
	goto f
R:
	fh = base.I64_extend_i32_s(A)
	fi = fh >> 63
	b = base.I32_wrap_i64(fh ^ fi - fi)
	goto f
S:
	b = 0 - A
	goto f
T:
	bL = 0
	if bL < A {
		goto dK
	}
	bM = bL
dL:
	b = bM
	goto f
U:
	b = A>>15 ^ -1
	goto f
V:
	if A != 0 {
		goto dM
	}
	bK = -1
dN:
	b = bK
	goto f
W:
	bI = 0
	if A <= bI {
		goto dO
	}
	bJ = bI
dP:
	b = bJ
	goto f
X:
	b = A >> 15
	goto f
Y:
	ap = base.I64_extend16_s(fa)
	aq = ap + (fb|l4<<48)&65535
	ff = base.I64_extend_i32_u(base.B2i32(uint64(aq) < uint64(ap))) + ap>>63
	fg = 0
	if ff == fg {
		goto dQ
	}
	bH = base.B2i32(ff < fg)
dR:
	if bH != 0 {
		goto dS
	}
	gT = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(gT)
	b = 32767
	goto f
Z:
	fc = base.I64_extend_i32_s(A)
	fd = fa & 65535
	ao = fd + fc
	fe = fc>>63 + base.I64_extend_i32_u(base.B2i32(uint64(ao) < uint64(fd)))
	if fe < 0 {
		goto dT
	}
	if base.B2i32(fe == 0)&base.B2i32(uint64(ao) < 65536) != 0 {
		goto dU
	}
	bG = 65535
dV:
	gS = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(gS)
	b = bG
	goto f
dT:
	bG = 0
	goto dV
dU:
	b = base.I32_wrap_i64(ao)
	goto f
dQ:
	bH = base.B2i32(uint64(aq) < 32768)
	goto dR
dS:
	b = base.I32_wrap_i64(aq)
	goto f
dO:
	bJ = -1
	goto dP
dM:
	bK = 0
	goto dN
dK:
	bM = -1
	goto dL
dJ:
	b = 0 - A
	goto f
dI:
	b = base.I32_wrap_i64(fl)
	goto f
aa:
	T = L
	U = b
	V = 0
	goto p
ab:
	c = base.I32_clz(B&65535) - 16
	goto g
ac:
	c = base.I32_popcnt(B & 65535)
	goto g
ad:
	c = B ^ -1
	goto g
ae:
	b4 = 8
	b5 = B<<(uint(b4)%32) | int32(uint32(B&65280)>>(uint(b4)%32))
	b6 = 4
	b7 = 3855
	b8 = int32(uint32(b5)>>(uint(b6)%32))&b7 | b5&b7<<(uint(b6)%32)
	b9 = 2
	ca = 13107
	cb = int32(uint32(b8)>>(uint(b9)%32))&ca | b8&ca<<(uint(b9)%32)
	cc = 1
	cd = 21845
	c = int32(uint32(cb)>>(uint(cc)%32))&cd | cb&cd<<(uint(cc)%32)
	goto g
af:
	fv = base.I64_extend_i32_s(B)
	fw = fv >> 63
	fx = fv ^ fw - fw
	if uint64(fx) < 32768 {
		goto dW
	}
	gZ = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(gZ)
	c = 32767
	goto g
ag:
	if B != -32768 {
		goto dX
	}
	gY = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(gY)
	c = 32767
	goto g
ah:
	ft = base.I64_extend_i32_s(B)
	fu = ft >> 63
	c = base.I32_wrap_i64(ft ^ fu - fu)
	goto g
ai:
	c = 0 - B
	goto g
aj:
	b2 = 0
	if b2 < B {
		goto dY
	}
	b3 = b2
dZ:
	c = b3
	goto g
ak:
	c = B>>15 ^ -1
	goto g
al:
	if B != 0 {
		goto d0
	}
	b1 = -1
d1:
	c = b1
	goto g
am:
	bZ = 0
	if B <= bZ {
		goto d2
	}
	b0 = bZ
d3:
	c = b0
	goto g
an:
	c = B >> 15
	goto g
ao:
	at = base.I64_extend16_s(fm)
	au = at + (fn|l4<<32)&65535
	fr = base.I64_extend_i32_u(base.B2i32(uint64(au) < uint64(at))) + at>>63
	fs = 0
	if fr == fs {
		goto d4
	}
	bY = base.B2i32(fr < fs)
d5:
	if bY != 0 {
		goto d6
	}
	gX = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(gX)
	c = 32767
	goto g
ap:
	fo = base.I64_extend_i32_s(B)
	fp = fm & 65535
	as = fp + fo
	fq = fo>>63 + base.I64_extend_i32_u(base.B2i32(uint64(as) < uint64(fp)))
	if fq < 0 {
		goto d7
	}
	if base.B2i32(fq == 0)&base.B2i32(uint64(as) < 65536) != 0 {
		goto d8
	}
	bX = 65535
d9:
	gW = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(gW)
	c = bX
	goto g
d7:
	bX = 0
	goto d9
d8:
	c = base.I32_wrap_i64(as)
	goto g
d4:
	bY = base.B2i32(uint64(au) < 32768)
	goto d5
d6:
	c = base.I32_wrap_i64(au)
	goto g
d2:
	b0 = -1
	goto d3
d0:
	b1 = 0
	goto d1
dY:
	b3 = -1
	goto dZ
dX:
	c = 0 - B
	goto g
dW:
	c = base.I32_wrap_i64(fx)
	goto g
cs:
	d = base.I32_clz(C&65535) - 16
	goto i
ct:
	d = base.I32_popcnt(C & 65535)
	goto i
cu:
	d = C ^ -1
	goto i
cv:
	cl = 8
	cm = C<<(uint(cl)%32) | int32(uint32(C&65280)>>(uint(cl)%32))
	cn = 4
	co = 3855
	cp = int32(uint32(cm)>>(uint(cn)%32))&co | cm&co<<(uint(cn)%32)
	cq = 2
	cr = 13107
	cs = int32(uint32(cp)>>(uint(cq)%32))&cr | cp&cr<<(uint(cq)%32)
	ct = 1
	cu = 21845
	d = int32(uint32(cs)>>(uint(ct)%32))&cu | cs&cu<<(uint(ct)%32)
	goto i
cw:
	fI = base.I64_extend_i32_s(C)
	fJ = fI >> 63
	fK = fI ^ fJ - fJ
	if uint64(fK) < 32768 {
		goto ea
	}
	g3 = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(g3)
	d = 32767
	goto i
cx:
	if C != -32768 {
		goto eb
	}
	g2 = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(g2)
	d = 32767
	goto i
cy:
	fG = base.I64_extend_i32_s(C)
	fH = fG >> 63
	d = base.I32_wrap_i64(fG ^ fH - fH)
	goto i
cz:
	d = 0 - C
	goto i
cA:
	cj = 0
	if cj < C {
		goto ec
	}
	ck = cj
ed:
	d = ck
	goto i
cB:
	d = C>>15 ^ -1
	goto i
cC:
	if C != 0 {
		goto ee
	}
	ci = -1
ef:
	d = ci
	goto i
cD:
	cg = 0
	if C <= cg {
		goto eg
	}
	ch = cg
eh:
	d = ch
	goto i
cE:
	d = C >> 15
	goto i
cF:
	aw = base.I64_extend16_s(fz)
	ax = aw + (fA|l4<<16)&65535
	fE = base.I64_extend_i32_u(base.B2i32(uint64(ax) < uint64(aw))) + aw>>63
	fF = 0
	if fE == fF {
		goto ei
	}
	cf = base.B2i32(fE < fF)
ej:
	if cf != 0 {
		goto ek
	}
	g1 = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(g1)
	d = 32767
	goto i
cG:
	fB = base.I64_extend_i32_s(C)
	fC = fz & 65535
	av = fC + fB
	fD = fB>>63 + base.I64_extend_i32_u(base.B2i32(uint64(av) < uint64(fC)))
	if fD < 0 {
		goto el
	}
	if base.B2i32(fD == 0)&base.B2i32(uint64(av) < 65536) != 0 {
		goto em
	}
	ce = 65535
en:
	g0 = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(g0)
	d = ce
	goto i
el:
	ce = 0
	goto en
em:
	d = base.I32_wrap_i64(av)
	goto i
ei:
	cf = base.B2i32(uint64(ax) < 32768)
	goto ej
ek:
	d = base.I32_wrap_i64(ax)
	goto i
eg:
	ch = -1
	goto eh
ee:
	ci = 0
	goto ef
ec:
	ck = -1
	goto ed
eb:
	d = 0 - C
	goto i
ea:
	d = base.I32_wrap_i64(fK)
	goto i
cH:
	p = O
	q = 0
	r = L
	s = L
	t = c
	u = b
	v = d
	goto c
cI:
	e = base.I32_clz(D&65535) - 16
	goto j
cJ:
	e = base.I32_popcnt(D & 65535)
	goto j
cK:
	e = D ^ -1
	goto j
cL:
	cC = 8
	cD = D<<(uint(cC)%32) | int32(uint32(D&65280)>>(uint(cC)%32))
	cE = 4
	cF = 3855
	cG = int32(uint32(cD)>>(uint(cE)%32))&cF | cD&cF<<(uint(cE)%32)
	cH = 2
	cI = 13107
	cJ = int32(uint32(cG)>>(uint(cH)%32))&cI | cG&cI<<(uint(cH)%32)
	cK = 1
	cL = 21845
	e = int32(uint32(cJ)>>(uint(cK)%32))&cL | cJ&cL<<(uint(cK)%32)
	goto j
cM:
	fS = base.I64_extend_i32_s(D)
	fT = fS >> 63
	fU = fS ^ fT - fT
	if uint64(fU) < 32768 {
		goto eo
	}
	g7 = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(g7)
	e = 32767
	goto j
cN:
	if D != -32768 {
		goto ep
	}
	g6 = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(g6)
	e = 32767
	goto j
cO:
	fQ = base.I64_extend_i32_s(D)
	fR = fQ >> 63
	e = base.I32_wrap_i64(fQ ^ fR - fR)
	goto j
cP:
	e = 0 - D
	goto j
cQ:
	cA = 0
	if cA < D {
		goto eq
	}
	cB = cA
er:
	e = cB
	goto j
cR:
	e = D>>15 ^ -1
	goto j
cS:
	if D != 0 {
		goto es
	}
	cz = -1
et:
	e = cz
	goto j
cT:
	cx = 0
	if D <= cx {
		goto eu
	}
	cy = cx
ev:
	e = cy
	goto j
cU:
	e = D >> 15
	goto j
cV:
	az = base.I64_extend16_s(l6)
	aA = az + l4&65535
	fO = base.I64_extend_i32_u(base.B2i32(uint64(aA) < uint64(az))) + az>>63
	fP = 0
	if fO == fP {
		goto ew
	}
	cw = base.B2i32(fO < fP)
ex:
	if cw != 0 {
		goto ey
	}
	g5 = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(g5)
	e = 32767
	goto j
cW:
	fL = base.I64_extend_i32_s(D)
	fM = l6 & 65535
	ay = fM + fL
	fN = fL>>63 + base.I64_extend_i32_u(base.B2i32(uint64(ay) < uint64(fM)))
	if fN < 0 {
		goto ez
	}
	if base.B2i32(fN == 0)&base.B2i32(uint64(ay) < 65536) != 0 {
		goto eA
	}
	cv = 65535
eB:
	g4 = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(g4)
	e = cv
	goto j
ez:
	cv = 0
	goto eB
eA:
	e = base.I32_wrap_i64(ay)
	goto j
ew:
	cw = base.B2i32(uint64(aA) < 32768)
	goto ex
ey:
	e = base.I32_wrap_i64(aA)
	goto j
eu:
	cy = -1
	goto ev
es:
	cz = 0
	goto et
eq:
	cB = -1
	goto er
ep:
	e = 0 - D
	goto j
eo:
	e = base.I32_wrap_i64(fU)
	goto j
cX:
	p = O
	q = 0
	r = e
	s = L
	t = c
	u = b
	v = d
	goto c
cY:
	g = base.I32_clz(E&65535) - 16
	goto k
cZ:
	g = base.I32_popcnt(E & 65535)
	goto k
c0:
	g = E ^ -1
	goto k
c1:
	cT = 8
	cU = E<<(uint(cT)%32) | int32(uint32(E&65280)>>(uint(cT)%32))
	cV = 4
	cW = 3855
	cX = int32(uint32(cU)>>(uint(cV)%32))&cW | cU&cW<<(uint(cV)%32)
	cY = 2
	cZ = 13107
	c0 = int32(uint32(cX)>>(uint(cY)%32))&cZ | cX&cZ<<(uint(cY)%32)
	c1 = 1
	c2 = 21845
	g = int32(uint32(c0)>>(uint(c1)%32))&c2 | c0&c2<<(uint(c1)%32)
	goto k
c2:
	f5 = base.I64_extend_i32_s(E)
	f6 = f5 >> 63
	f7 = f5 ^ f6 - f6
	if uint64(f7) < 32768 {
		goto eC
	}
	hb = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(hb)
	g = 32767
	goto k
c3:
	if E != -32768 {
		goto eD
	}
	ha = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(ha)
	g = 32767
	goto k
c4:
	f3 = base.I64_extend_i32_s(E)
	f4 = f3 >> 63
	g = base.I32_wrap_i64(f3 ^ f4 - f4)
	goto k
c5:
	g = 0 - E
	goto k
c6:
	cR = 0
	if cR < E {
		goto eE
	}
	cS = cR
eF:
	g = cS
	goto k
c7:
	g = E>>15 ^ -1
	goto k
c8:
	if E != 0 {
		goto eG
	}
	cQ = -1
eH:
	g = cQ
	goto k
c9:
	cO = 0
	if E <= cO {
		goto eI
	}
	cP = cO
eJ:
	g = cP
	goto k
da:
	g = E >> 15
	goto k
db:
	aC = base.I64_extend16_s(fW)
	aD = aC + fX&65535
	f1 = base.I64_extend_i32_u(base.B2i32(uint64(aD) < uint64(aC))) + aC>>63
	f2 = 0
	if f1 == f2 {
		goto eK
	}
	cN = base.B2i32(f1 < f2)
eL:
	if cN != 0 {
		goto eM
	}
	g9 = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(g9)
	g = 32767
	goto k
dc:
	fY = base.I64_extend_i32_s(E)
	fZ = fW & 65535
	aB = fZ + fY
	f0 = fY>>63 + base.I64_extend_i32_u(base.B2i32(uint64(aB) < uint64(fZ)))
	if f0 < 0 {
		goto eN
	}
	if base.B2i32(f0 == 0)&base.B2i32(uint64(aB) < 65536) != 0 {
		goto eO
	}
	cM = 65535
eP:
	g8 = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(g8)
	g = cM
	goto k
eN:
	cM = 0
	goto eP
eO:
	g = base.I32_wrap_i64(aB)
	goto k
eK:
	cN = base.B2i32(uint64(aD) < 32768)
	goto eL
eM:
	g = base.I32_wrap_i64(aD)
	goto k
eI:
	cP = -1
	goto eJ
eG:
	cQ = 0
	goto eH
eE:
	cS = -1
	goto eF
eD:
	g = 0 - E
	goto k
eC:
	g = base.I32_wrap_i64(f7)
	goto k
dd:
	p = O
	q = 0
	r = e
	s = g
	t = c
	u = b
	v = d
	goto c
de:
	h = base.I32_clz(F&65535) - 16
	goto l
df:
	h = base.I32_popcnt(F & 65535)
	goto l
dg:
	h = F ^ -1
	goto l
dh:
	da = 8
	db = F<<(uint(da)%32) | int32(uint32(F&65280)>>(uint(da)%32))
	dc = 4
	dd = 3855
	de = int32(uint32(db)>>(uint(dc)%32))&dd | db&dd<<(uint(dc)%32)
	df = 2
	dg = 13107
	dh = int32(uint32(de)>>(uint(df)%32))&dg | de&dg<<(uint(df)%32)
	di = 1
	dj = 21845
	h = int32(uint32(dh)>>(uint(di)%32))&dj | dh&dj<<(uint(di)%32)
	goto l
di:
	gi = base.I64_extend_i32_s(F)
	gj = gi >> 63
	gk = gi ^ gj - gj
	if uint64(gk) < 32768 {
		goto eQ
	}
	hf = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(hf)
	h = 32767
	goto l
dj:
	if F != -32768 {
		goto eR
	}
	he = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(he)
	h = 32767
	goto l
dk:
	gg = base.I64_extend_i32_s(F)
	gh = gg >> 63
	h = base.I32_wrap_i64(gg ^ gh - gh)
	goto l
dl:
	h = 0 - F
	goto l
dm:
	c8 = 0
	if c8 < F {
		goto eS
	}
	c9 = c8
eT:
	h = c9
	goto l
dn:
	h = F>>15 ^ -1
	goto l
do:
	if F != 0 {
		goto eU
	}
	c7 = -1
eV:
	h = c7
	goto l
dp:
	c5 = 0
	if F <= c5 {
		goto eW
	}
	c6 = c5
eX:
	h = c6
	goto l
dq:
	h = F >> 15
	goto l
dr:
	aF = base.I64_extend16_s(f9)
	aG = aF + ga&65535
	ge = base.I64_extend_i32_u(base.B2i32(uint64(aG) < uint64(aF))) + aF>>63
	gf = 0
	if ge == gf {
		goto eY
	}
	c4 = base.B2i32(ge < gf)
eZ:
	if c4 != 0 {
		goto e0
	}
	hd = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(hd)
	h = 32767
	goto l
ds:
	gb = base.I64_extend_i32_s(F)
	gc = f9 & 65535
	aE = gc + gb
	gd = gb>>63 + base.I64_extend_i32_u(base.B2i32(uint64(aE) < uint64(gc)))
	if gd < 0 {
		goto e1
	}
	if base.B2i32(gd == 0)&base.B2i32(uint64(aE) < 65536) != 0 {
		goto e2
	}
	c3 = 65535
e3:
	hc = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(hc)
	h = c3
	goto l
e1:
	c3 = 0
	goto e3
e2:
	h = base.I32_wrap_i64(aE)
	goto l
eY:
	c4 = base.B2i32(uint64(aG) < 32768)
	goto eZ
e0:
	h = base.I32_wrap_i64(aG)
	goto l
eW:
	c6 = -1
	goto eX
eU:
	c7 = 0
	goto eV
eS:
	c9 = -1
	goto eT
eR:
	h = 0 - F
	goto l
eQ:
	h = base.I32_wrap_i64(gk)
	goto l
o:
	p = 32767
	q = h
	r = e
	s = g
	t = c
	u = b
	v = d
	goto c
e4:
	hj = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(hj)
	goto o
dt:
	p = base.I32_clz(G&65535) - 16
	q = h
	r = e
	s = g
	t = c
	u = b
	v = d
	goto c
du:
	p = base.I32_popcnt(G & 65535)
	q = h
	r = e
	s = g
	t = c
	u = b
	v = d
	goto c
dv:
	p = G ^ -1
	q = h
	r = e
	s = g
	t = c
	u = b
	v = d
	goto c
dw:
	dr = 8
	ds = G<<(uint(dr)%32) | int32(uint32(G&65280)>>(uint(dr)%32))
	dt = 4
	du = 3855
	dv = int32(uint32(ds)>>(uint(dt)%32))&du | ds&du<<(uint(dt)%32)
	dw = 2
	dx = 13107
	dy = int32(uint32(dv)>>(uint(dw)%32))&dx | dv&dx<<(uint(dw)%32)
	dz = 1
	dA = 21845
	p = int32(uint32(dy)>>(uint(dz)%32))&dA | dy&dA<<(uint(dz)%32)
	q = h
	r = e
	s = g
	t = c
	u = b
	v = d
	goto c
dx:
	gv = base.I64_extend_i32_s(G)
	gw = gv >> 63
	gx = gv ^ gw - gw
	if uint64(gx) < 32768 {
		goto e5
	}
	hi = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(hi)
	goto o
dy:
	if G != -32768 {
		goto e6
	}
	hh = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(hh)
	goto o
dz:
	gt = base.I64_extend_i32_s(G)
	gu = gt >> 63
	p = base.I32_wrap_i64(gt ^ gu - gu)
	q = h
	r = e
	s = g
	t = c
	u = b
	v = d
	goto c
dA:
	p = 0 - G
	q = h
	r = e
	s = g
	t = c
	u = b
	v = d
	goto c
dB:
	dp = 0
	if dp < G {
		goto e7
	}
	dq = dp
e8:
	p = dq
	q = h
	r = e
	s = g
	t = c
	u = b
	v = d
	goto c
dC:
	p = base.I32_wrap_i64(l4>>63) ^ -1
	q = h
	r = e
	s = g
	t = c
	u = b
	v = d
	goto c
dD:
	if G != 0 {
		goto e9
	}
	do = -1
fa:
	p = do
	q = h
	r = e
	s = g
	t = c
	u = b
	v = d
	goto c
dE:
	dm = 0
	if G <= dm {
		goto fb
	}
	dn = dm
fc:
	p = dn
	q = h
	r = e
	s = g
	t = c
	u = b
	v = d
	goto c
dF:
	p = G >> 15
	q = h
	r = e
	s = g
	t = c
	u = b
	v = d
	goto c
dG:
	gq = l6 >> 48
	aI = gq + gl
	gr = base.I64_extend_i32_u(base.B2i32(uint64(aI) < uint64(gq))) + l6>>63
	gs = 0
	if gr == gs {
		goto fd
	}
	dl = base.B2i32(gr < gs)
fe:
	if dl == 0 {
		goto e4
	}
	p = base.I32_wrap_i64(aI)
	q = h
	r = e
	s = g
	t = c
	u = b
	v = d
	goto c
dH:
	gm = base.I64_extend_i32_s(G)
	gn = int64(uint64(l6) >> 48)
	aH = gn + gm
	gp = gm>>63 + base.I64_extend_i32_u(base.B2i32(uint64(aH) < uint64(gn)))
	if gp < 0 {
		goto ff
	}
	if base.B2i32(gp == 0)&base.B2i32(uint64(aH) < 65536) != 0 {
		goto fg
	}
	dk = 65535
fh:
	hg = 1
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l8))) = uint8(hg)
	p = dk
	q = h
	r = e
	s = g
	t = c
	u = b
	v = d
	goto c
ff:
	dk = 0
	goto fh
fg:
	p = base.I32_wrap_i64(aH)
	q = h
	r = e
	s = g
	t = c
	u = b
	v = d
	goto c
fd:
	dl = base.B2i32(uint64(aI) < 32768)
	goto fe
fb:
	dn = -1
	goto fc
e9:
	do = 0
	goto fa
e7:
	dq = -1
	goto e8
e6:
	p = 0 - G
	q = h
	r = e
	s = g
	t = c
	u = b
	v = d
	goto c
e5:
	p = base.I32_wrap_i64(gx)
	q = h
	r = e
	s = g
	t = c
	u = b
	v = d
	goto c
}
func Fn17924(m *base.Module, l0 int64, l1 int32) {
	a := m.M
	var fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7 int32
	var f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn int32
	var gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE int32
	var gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU int32
	var gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha int32
	var hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq int32
	var hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG int32
	var hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW int32
	var hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic int32
	var id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, it int32
	var iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ int32
	var iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW int32
	var D, bB, dE, E, bC, iX, dF, dG, c, bD, dH, F, bE, dI, G, bF int64
	var iY, dJ, dA, d, bG, dK, H, bH, iZ, dL, dM, e, bI, dN, I, dO int64
	var bJ, dP, J, dQ, bK, dR, K, f, dS, L, bL, dT, N, dU, O, bM int64
	var dV, P, dW, Q, bN, dX, R, dY, S, bO, dZ, T, bP, d0, U, bQ int64
	var i0, d1, d2, V, d3, W, g, b, bR, d4, X, bS, i1, d5, d6, h int64
	var bT, d7, Y, bU, d8, Z, bV, d9, aa, bW, ea, ab, bX, i2, eb, bn int64
	var i, bY, ec, ac, bZ, i3, ed, ee, j, b0, ef, ad, b1, eg, ae, b2 int64
	var eh, af, b3, b4, ei, ag, b5, ej, ah, b6, ek, ai, b7, el, aj, b8 int64
	var em, ak, b9, i4, en, al, k, ca, eo, am, cb, i5, ep, eq, l, cc int64
	var er, an, cd, es, ao, ce, et, ap, cf, eu, aq, cg, i6, ev, bo, n int64
	var ch, ew, ar, ci, i7, ex, ey, o, cj, ez, as, ck, i8, eA, eB, p int64
	var cl, eC, at, cm, eD, au, cn, eE, av, co, eF, aw, cp, eG, ax, cq int64
	var i9, eH, ay, q, cr, eI, az, cs, ja, eJ, eK, r, ct, eL, aA, cu int64
	var eM, aB, cv, jb, eN, dB, aC, cw, eO, bp, cx, eP, bq, cy, eQ, br int64
	var cz, eR, bs, cA, eS, bt, cB, eT, bu, cC, eU, bv, cD, jc, eV, jd int64
	var s, cE, eW, aD, cF, je, eX, eY, t, cG, eZ, aE, cH, jf, e0, e1 int64
	var u, cI, e2, aF, cJ, e3, aG, cK, jg, e4, dC, v, cL, e5, aH, cM int64
	var e6, aI, dD, cN, e7, aJ, cO, e8, aK, cP, e9, aL, cQ, fa, aM, cR int64
	var fb, aN, cS, fc, aO, cT, fd, aP, cU, fe, aQ, cV, ff, aR, cW, fg int64
	var aS, cX, jh, fh, aT, aU, w, cY, fi, aV, cZ, fj, aW, c0, fk, aX int64
	var c1, fl, aY, c2, fm, aZ, c3, ji, fn, a0, x, c4, fo, a1, c5, fp int64
	var a2, c6, fq, a3, c7, fr, a4, c8, fs, a5, c9, jj, ft, a6, y, da int64
	var fu, a7, db, jk, fv, fw, z, dc, fx, a8, dd, fy, a9, de, fz, ba int64
	var df, jl, fA, dg, A, dh, fB, bb, di, fC, bc, dj, fD, bd, dk, fE int64
	var be, dl, jm, fF, bw, B, dm, fG, bf, dn, fH, bg, do, fI, bh, dp int64
	var jn, fJ, dq, C, dr, fK, bi, ds, fL, bj, dt, fM, bk, du, fN, bl int64
	var dv, jo, fO, bx, bm, dw, fP, by, dx, fQ, bz, dy, fR, bA, dz, jp int64
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[114]))) >= 1<<48 {
		panic(oob{})
	}
	fS = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115])))
	if uint32(fS) < 13 {
		goto F
	}
G:
	D = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if 32767 < uint64(D) {
		dG = D
		goto s
	}
	bB = *(*int64)(unsafe.Add(a, uint64(l0)))
	fT = 32
	if guarded && uint64(bB+D) >= m.MaxMem || !guarded && uint64(bB+D)|(m.MemSize.Load()-uint64(bB+D+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bB+D))) = uint8(fT)
	dE = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	E = dE + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = E
	if 32766 < uint64(dE) {
		dG = E
		goto s
	}
	bC = *(*int64)(unsafe.Add(a, uint64(l0)))
	fU = 13
	if guarded && uint64(bC+E) >= m.MaxMem || !guarded && uint64(bC+E)|(m.MemSize.Load()-uint64(bC+E+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bC+E))) = uint8(fU)
	iX = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	dF = iX + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = dF
	c = dF
H:
	fW = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115])))
	if uint32(fW) < 14 {
		goto I
	}
J:
	if 32768 <= uint64(c) {
		goto K
	}
	bD = *(*int64)(unsafe.Add(a, uint64(l0)))
	fY = 32
	if guarded && uint64(bD+c) >= m.MaxMem || !guarded && uint64(bD+c)|(m.MemSize.Load()-uint64(bD+c+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bD+c))) = uint8(fY)
	dH = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	F = dH + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = F
	if 32767 <= uint64(dH) {
		dA = F
		goto o
	}
	bE = *(*int64)(unsafe.Add(a, uint64(l0)))
	fZ = 14
	if guarded && uint64(bE+F) >= m.MaxMem || !guarded && uint64(bE+F)|(m.MemSize.Load()-uint64(bE+F+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bE+F))) = uint8(fZ)
	dI = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	G = dI + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = G
	if 32766 < uint64(dI) {
		dA = G
		goto o
	}
	bF = *(*int64)(unsafe.Add(a, uint64(l0)))
	f0 = 126
	if guarded && uint64(bF+G) >= m.MaxMem || !guarded && uint64(bF+G)|(m.MemSize.Load()-uint64(bF+G+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bF+G))) = uint8(f0)
	iY = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	dJ = iY + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = dJ
	d = dJ
L:
	f2 = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115])))
	if uint32(f2) < 23 {
		goto M
	}
N:
	if 32767 < uint64(d) {
		dM = d
		goto t
	}
	bG = *(*int64)(unsafe.Add(a, uint64(l0)))
	f3 = 33
	if guarded && uint64(bG+d) >= m.MaxMem || !guarded && uint64(bG+d)|(m.MemSize.Load()-uint64(bG+d+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bG+d))) = uint8(f3)
	dK = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	H = dK + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = H
	if 32766 < uint64(dK) {
		dM = H
		goto t
	}
	bH = *(*int64)(unsafe.Add(a, uint64(l0)))
	f4 = 23
	if guarded && uint64(bH+H) >= m.MaxMem || !guarded && uint64(bH+H)|(m.MemSize.Load()-uint64(bH+H+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bH+H))) = uint8(f4)
	iZ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	dL = iZ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = dL
	e = dL
O:
	f6 = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115])))
	if uint32(f6) < 13 {
		goto P
	}
Q:
	if uint64(e) <= 32767 {
		goto R
	}
	dO = e
S:
	f8 = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[116]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[117]))) = uint8(f8)
	dQ = dO
T:
	dS = dQ
	L = l0 + 4660
U:
	gb = 0
	if guarded && uint64(L) >= m.MaxMem || !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(L))) = uint8(gb)
	dU = dS
	O = L
V:
	gd = 0
	if guarded && uint64(O) >= m.MaxMem || !guarded && uint64(O)|(m.MemSize.Load()-uint64(O+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(O))) = uint8(gd)
	dW = dU
	Q = O
W:
	gf = 0
	if guarded && uint64(Q) >= m.MaxMem || !guarded && uint64(Q)|(m.MemSize.Load()-uint64(Q+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Q))) = uint8(gf)
	dY = dW
	S = Q
X:
	gh = 0
	if guarded && uint64(S) >= m.MaxMem || !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(S))) = uint8(gh)
	d2 = dY
	V = S
Y:
	gl = 0
	if guarded && uint64(V) >= m.MaxMem || !guarded && uint64(V)|(m.MemSize.Load()-uint64(V+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(V))) = uint8(gl)
	d3 = d2
	W = V
Z:
	gm = 0
	if guarded && uint64(W) >= m.MaxMem || !guarded && uint64(W)|(m.MemSize.Load()-uint64(W+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(W))) = uint8(gm)
	g = d3
	b = W
aa:
	gn = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115])))
	if uint32(gn) < 15 {
		goto ab
	}
ac:
	if 32767 < uint64(g) {
		d6 = g
		goto u
	}
	bR = *(*int64)(unsafe.Add(a, uint64(l0)))
	gp = 33
	if guarded && uint64(bR+g) >= m.MaxMem || !guarded && uint64(bR+g)|(m.MemSize.Load()-uint64(bR+g+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bR+g))) = uint8(gp)
	d4 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	X = d4 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = X
	if 32766 < uint64(d4) {
		d6 = X
		goto u
	}
	bS = *(*int64)(unsafe.Add(a, uint64(l0)))
	gq = 15
	if guarded && uint64(bS+X) >= m.MaxMem || !guarded && uint64(bS+X)|(m.MemSize.Load()-uint64(bS+X+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bS+X))) = uint8(gq)
	i1 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	d5 = i1 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = d5
	h = d5
ad:
	gs = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115])))
	if uint32(gs) < 13 {
		goto ae
	}
af:
	if 32767 < uint64(h) {
		bn = h
		goto d
	}
	bT = *(*int64)(unsafe.Add(a, uint64(l0)))
	gt = 32
	if guarded && uint64(bT+h) >= m.MaxMem || !guarded && uint64(bT+h)|(m.MemSize.Load()-uint64(bT+h+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bT+h))) = uint8(gt)
	d7 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	Y = d7 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = Y
	if 32767 <= uint64(d7) {
		bn = Y
		goto d
	}
	bU = *(*int64)(unsafe.Add(a, uint64(l0)))
	gu = 13
	if guarded && uint64(bU+Y) >= m.MaxMem || !guarded && uint64(bU+Y)|(m.MemSize.Load()-uint64(bU+Y+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bU+Y))) = uint8(gu)
	d8 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	Z = d8 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = Z
	if 32766 < uint64(d8) {
		bn = Z
		goto d
	}
	bV = *(*int64)(unsafe.Add(a, uint64(l0)))
	gv = 66
	if guarded && uint64(bV+Z) >= m.MaxMem || !guarded && uint64(bV+Z)|(m.MemSize.Load()-uint64(bV+Z+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bV+Z))) = uint8(gv)
	d9 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aa = d9 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aa
	if 32766 < uint64(d9) {
		bn = aa
		goto d
	}
	bW = *(*int64)(unsafe.Add(a, uint64(l0)))
	gw = 32
	if guarded && uint64(bW+aa) >= m.MaxMem || !guarded && uint64(bW+aa)|(m.MemSize.Load()-uint64(bW+aa+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bW+aa))) = uint8(gw)
	ea = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ab = ea + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ab
	if 32766 < uint64(ea) {
		bn = ab
		goto d
	}
	bX = *(*int64)(unsafe.Add(a, uint64(l0)))
	gx = 136
	if guarded && uint64(bX+ab) >= m.MaxMem || !guarded && uint64(bX+ab)|(m.MemSize.Load()-uint64(bX+ab+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bX+ab))) = uint8(gx)
	i2 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	eb = i2 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = eb
	i = eb
ag:
	gz = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115])))
	if uint32(gz) < 16 {
		goto ah
	}
ai:
	if 32767 < uint64(i) {
		ee = i
		goto v
	}
	bY = *(*int64)(unsafe.Add(a, uint64(l0)))
	gA = 33
	if guarded && uint64(bY+i) >= m.MaxMem || !guarded && uint64(bY+i)|(m.MemSize.Load()-uint64(bY+i+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bY+i))) = uint8(gA)
	ec = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ac = ec + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ac
	if 32766 < uint64(ec) {
		ee = ac
		goto v
	}
	bZ = *(*int64)(unsafe.Add(a, uint64(l0)))
	gB = 16
	if guarded && uint64(bZ+ac) >= m.MaxMem || !guarded && uint64(bZ+ac)|(m.MemSize.Load()-uint64(bZ+ac+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bZ+ac))) = uint8(gB)
	i3 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ed = i3 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ed
	j = ed
aj:
	gD = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115])))
	if uint32(gD) < 14 {
		goto ak
	}
al:
	if 32767 < uint64(j) {
		b3 = j
		goto p
	}
	b0 = *(*int64)(unsafe.Add(a, uint64(l0)))
	gE = 32
	if guarded && uint64(b0+j) >= m.MaxMem || !guarded && uint64(b0+j)|(m.MemSize.Load()-uint64(b0+j+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b0+j))) = uint8(gE)
	ef = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ad = ef + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ad
	if 32767 <= uint64(ef) {
		b3 = ad
		goto p
	}
	b1 = *(*int64)(unsafe.Add(a, uint64(l0)))
	gF = 14
	if guarded && uint64(b1+ad) >= m.MaxMem || !guarded && uint64(b1+ad)|(m.MemSize.Load()-uint64(b1+ad+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b1+ad))) = uint8(gF)
	eg = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ae = eg + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ae
	if 32766 < uint64(eg) {
		b3 = ae
		goto p
	}
	b2 = *(*int64)(unsafe.Add(a, uint64(l0)))
	gG = 66
	if guarded && uint64(b2+ae) >= m.MaxMem || !guarded && uint64(b2+ae)|(m.MemSize.Load()-uint64(b2+ae+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b2+ae))) = uint8(gG)
	eh = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	af = eh + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = af
	if uint64(eh) < 32767 {
		goto am
	}
	b3 = af
p:
	gH = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(gH)
	al = b3
e:
	gO = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(gO)
	k = al
an:
	gP = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115])))
	if uint32(gP) < 17 {
		goto ao
	}
ap:
	if 32767 < uint64(k) {
		eq = k
		goto w
	}
	ca = *(*int64)(unsafe.Add(a, uint64(l0)))
	gQ = 33
	if guarded && uint64(ca+k) >= m.MaxMem || !guarded && uint64(ca+k)|(m.MemSize.Load()-uint64(ca+k+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ca+k))) = uint8(gQ)
	eo = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	am = eo + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = am
	if 32766 < uint64(eo) {
		eq = am
		goto w
	}
	cb = *(*int64)(unsafe.Add(a, uint64(l0)))
	gR = 17
	if guarded && uint64(cb+am) >= m.MaxMem || !guarded && uint64(cb+am)|(m.MemSize.Load()-uint64(cb+am+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cb+am))) = uint8(gR)
	i5 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ep = i5 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ep
	l = ep
aq:
	gT = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115])))
	if uint32(gT) < 14 {
		goto ar
	}
as:
	if 32767 < uint64(l) {
		bo = l
		goto f
	}
	cc = *(*int64)(unsafe.Add(a, uint64(l0)))
	gU = 32
	if guarded && uint64(cc+l) >= m.MaxMem || !guarded && uint64(cc+l)|(m.MemSize.Load()-uint64(cc+l+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cc+l))) = uint8(gU)
	er = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	an = er + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = an
	if 32767 <= uint64(er) {
		bo = an
		goto f
	}
	cd = *(*int64)(unsafe.Add(a, uint64(l0)))
	gV = 14
	if guarded && uint64(cd+an) >= m.MaxMem || !guarded && uint64(cd+an)|(m.MemSize.Load()-uint64(cd+an+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cd+an))) = uint8(gV)
	es = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ao = es + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ao
	if 32766 < uint64(es) {
		bo = ao
		goto f
	}
	ce = *(*int64)(unsafe.Add(a, uint64(l0)))
	gW = 66
	if guarded && uint64(ce+ao) >= m.MaxMem || !guarded && uint64(ce+ao)|(m.MemSize.Load()-uint64(ce+ao+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ce+ao))) = uint8(gW)
	et = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ap = et + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ap
	if 32766 < uint64(et) {
		bo = ap
		goto f
	}
	cf = *(*int64)(unsafe.Add(a, uint64(l0)))
	gX = 32
	if guarded && uint64(cf+ap) >= m.MaxMem || !guarded && uint64(cf+ap)|(m.MemSize.Load()-uint64(cf+ap+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cf+ap))) = uint8(gX)
	eu = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aq = eu + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aq
	if 32766 < uint64(eu) {
		bo = aq
		goto f
	}
	cg = *(*int64)(unsafe.Add(a, uint64(l0)))
	gY = 136
	if guarded && uint64(cg+aq) >= m.MaxMem || !guarded && uint64(cg+aq)|(m.MemSize.Load()-uint64(cg+aq+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cg+aq))) = uint8(gY)
	i6 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ev = i6 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ev
	n = ev
at:
	g0 = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115])))
	if uint32(g0) < 18 {
		goto au
	}
av:
	if 32767 < uint64(n) {
		ey = n
		goto x
	}
	ch = *(*int64)(unsafe.Add(a, uint64(l0)))
	g1 = 33
	if guarded && uint64(ch+n) >= m.MaxMem || !guarded && uint64(ch+n)|(m.MemSize.Load()-uint64(ch+n+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ch+n))) = uint8(g1)
	ew = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ar = ew + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ar
	if 32766 < uint64(ew) {
		ey = ar
		goto x
	}
	ci = *(*int64)(unsafe.Add(a, uint64(l0)))
	g2 = 18
	if guarded && uint64(ci+ar) >= m.MaxMem || !guarded && uint64(ci+ar)|(m.MemSize.Load()-uint64(ci+ar+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ci+ar))) = uint8(g2)
	i7 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ex = i7 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ex
	o = ex
aw:
	g4 = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115])))
	if uint32(g4) < 15 {
		goto ax
	}
ay:
	if 32767 < uint64(o) {
		eB = o
		goto y
	}
	cj = *(*int64)(unsafe.Add(a, uint64(l0)))
	g5 = 32
	if guarded && uint64(cj+o) >= m.MaxMem || !guarded && uint64(cj+o)|(m.MemSize.Load()-uint64(cj+o+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cj+o))) = uint8(g5)
	ez = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	as = ez + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = as
	if 32766 < uint64(ez) {
		eB = as
		goto y
	}
	ck = *(*int64)(unsafe.Add(a, uint64(l0)))
	g6 = 15
	if guarded && uint64(ck+as) >= m.MaxMem || !guarded && uint64(ck+as)|(m.MemSize.Load()-uint64(ck+as+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ck+as))) = uint8(g6)
	i8 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	eA = i8 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = eA
	p = eA
az:
	g8 = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115])))
	if uint32(g8) < 17 {
		goto aA
	}
aB:
	if 32768 <= uint64(p) {
		goto aC
	}
	cl = *(*int64)(unsafe.Add(a, uint64(l0)))
	ha = 32
	if guarded && uint64(cl+p) >= m.MaxMem || !guarded && uint64(cl+p)|(m.MemSize.Load()-uint64(cl+p+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cl+p))) = uint8(ha)
	eC = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	at = eC + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = at
	if 32767 <= uint64(eC) {
		ay = at
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint64(l0)))
	hb = 17
	if guarded && uint64(cm+at) >= m.MaxMem || !guarded && uint64(cm+at)|(m.MemSize.Load()-uint64(cm+at+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cm+at))) = uint8(hb)
	eD = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	au = eD + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = au
	if 32766 < uint64(eD) {
		ay = au
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint64(l0)))
	hc = 126
	if guarded && uint64(cn+au) >= m.MaxMem || !guarded && uint64(cn+au)|(m.MemSize.Load()-uint64(cn+au+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cn+au))) = uint8(hc)
	eE = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	av = eE + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = av
	if 32766 < uint64(eE) {
		ay = av
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint64(l0)))
	hd = 66
	if guarded && uint64(co+av) >= m.MaxMem || !guarded && uint64(co+av)|(m.MemSize.Load()-uint64(co+av+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(co+av))) = uint8(hd)
	eF = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aw = eF + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aw
	if 32766 < uint64(eF) {
		ay = aw
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint64(l0)))
	he = 32
	if guarded && uint64(cp+aw) >= m.MaxMem || !guarded && uint64(cp+aw)|(m.MemSize.Load()-uint64(cp+aw+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cp+aw))) = uint8(he)
	eG = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ax = eG + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ax
	if 32766 < uint64(eG) {
		ay = ax
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint64(l0)))
	hf = 136
	if guarded && uint64(cq+ax) >= m.MaxMem || !guarded && uint64(cq+ax)|(m.MemSize.Load()-uint64(cq+ax+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cq+ax))) = uint8(hf)
	i9 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	eH = i9 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = eH
	q = eH
aD:
	hh = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115])))
	if uint32(hh) < 15 {
		goto aE
	}
aF:
	if 32767 < uint64(q) {
		eK = q
		goto z
	}
	cr = *(*int64)(unsafe.Add(a, uint64(l0)))
	hi = 32
	if guarded && uint64(cr+q) >= m.MaxMem || !guarded && uint64(cr+q)|(m.MemSize.Load()-uint64(cr+q+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cr+q))) = uint8(hi)
	eI = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	az = eI + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = az
	if 32766 < uint64(eI) {
		eK = az
		goto z
	}
	cs = *(*int64)(unsafe.Add(a, uint64(l0)))
	hj = 15
	if guarded && uint64(cs+az) >= m.MaxMem || !guarded && uint64(cs+az)|(m.MemSize.Load()-uint64(cs+az+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cs+az))) = uint8(hj)
	ja = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	eJ = ja + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = eJ
	r = eJ
aG:
	hl = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115])))
	if uint32(hl) < 18 {
		goto aH
	}
aI:
	if 32767 < uint64(r) {
		dB = r
		goto q
	}
	ct = *(*int64)(unsafe.Add(a, uint64(l0)))
	hm = 32
	if guarded && uint64(ct+r) >= m.MaxMem || !guarded && uint64(ct+r)|(m.MemSize.Load()-uint64(ct+r+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ct+r))) = uint8(hm)
	eL = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aA = eL + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aA
	if 32767 <= uint64(eL) {
		dB = aA
		goto q
	}
	cu = *(*int64)(unsafe.Add(a, uint64(l0)))
	hn = 18
	if guarded && uint64(cu+aA) >= m.MaxMem || !guarded && uint64(cu+aA)|(m.MemSize.Load()-uint64(cu+aA+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cu+aA))) = uint8(hn)
	eM = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aB = eM + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aB
	if 32766 < uint64(eM) {
		dB = aB
		goto q
	}
	cv = *(*int64)(unsafe.Add(a, uint64(l0)))
	ho = 126
	if guarded && uint64(cv+aB) >= m.MaxMem || !guarded && uint64(cv+aB)|(m.MemSize.Load()-uint64(cv+aB+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cv+aB))) = uint8(ho)
	jb = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	eN = jb + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = eN
	aC = eN
aJ:
	hq = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115])))
	if uint32(hq) < 25 {
		goto aK
	}
aL:
	if 32767 < uint64(aC) {
		goto A
	}
	cw = *(*int64)(unsafe.Add(a, uint64(l0)))
	hr = 34
	if guarded && uint64(cw+aC) >= m.MaxMem || !guarded && uint64(cw+aC)|(m.MemSize.Load()-uint64(cw+aC+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cw+aC))) = uint8(hr)
	eO = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bp = eO + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bp
	if 32767 <= uint64(eO) {
		goto A
	}
	cx = *(*int64)(unsafe.Add(a, uint64(l0)))
	hs = 25
	if guarded && uint64(cx+bp) >= m.MaxMem || !guarded && uint64(cx+bp)|(m.MemSize.Load()-uint64(cx+bp+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cx+bp))) = uint8(hs)
	eP = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bq = eP + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bq
	if uint64(eP) < 32767 {
		goto aM
	}
A:
	ht = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(ht)
g:
	hA = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[116]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[117]))) = uint8(hA)
	jd = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	s = jd
aN:
	if 32767 < uint64(s) {
		eY = s
		goto B
	}
	cE = *(*int64)(unsafe.Add(a, uint64(l0)))
	hB = 131
	if guarded && uint64(cE+s) >= m.MaxMem || !guarded && uint64(cE+s)|(m.MemSize.Load()-uint64(cE+s+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cE+s))) = uint8(hB)
	eW = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aD = eW + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aD
	if 32766 < uint64(eW) {
		eY = aD
		goto B
	}
	cF = *(*int64)(unsafe.Add(a, uint64(l0)))
	hC = 124
	if guarded && uint64(cF+aD) >= m.MaxMem || !guarded && uint64(cF+aD)|(m.MemSize.Load()-uint64(cF+aD+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cF+aD))) = uint8(hC)
	je = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	eX = je + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = eX
	t = eX
aO:
	hE = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115])))
	if uint32(hE) < 16 {
		goto aP
	}
aQ:
	if 32767 < uint64(t) {
		e1 = t
		goto C
	}
	cG = *(*int64)(unsafe.Add(a, uint64(l0)))
	hF = 32
	if guarded && uint64(cG+t) >= m.MaxMem || !guarded && uint64(cG+t)|(m.MemSize.Load()-uint64(cG+t+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cG+t))) = uint8(hF)
	eZ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aE = eZ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aE
	if 32766 < uint64(eZ) {
		e1 = aE
		goto C
	}
	cH = *(*int64)(unsafe.Add(a, uint64(l0)))
	hG = 16
	if guarded && uint64(cH+aE) >= m.MaxMem || !guarded && uint64(cH+aE)|(m.MemSize.Load()-uint64(cH+aE+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cH+aE))) = uint8(hG)
	jf = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	e0 = jf + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = e0
	u = e0
aR:
	hI = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115])))
	if uint32(hI) < 17 {
		goto aS
	}
aT:
	if 32767 < uint64(u) {
		dC = u
		goto r
	}
	cI = *(*int64)(unsafe.Add(a, uint64(l0)))
	hJ = 32
	if guarded && uint64(cI+u) >= m.MaxMem || !guarded && uint64(cI+u)|(m.MemSize.Load()-uint64(cI+u+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cI+u))) = uint8(hJ)
	e2 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aF = e2 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aF
	if 32767 <= uint64(e2) {
		dC = aF
		goto r
	}
	cJ = *(*int64)(unsafe.Add(a, uint64(l0)))
	hK = 17
	if guarded && uint64(cJ+aF) >= m.MaxMem || !guarded && uint64(cJ+aF)|(m.MemSize.Load()-uint64(cJ+aF+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cJ+aF))) = uint8(hK)
	e3 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aG = e3 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aG
	if 32766 < uint64(e3) {
		dC = aG
		goto r
	}
	cK = *(*int64)(unsafe.Add(a, uint64(l0)))
	hL = 126
	if guarded && uint64(cK+aG) >= m.MaxMem || !guarded && uint64(cK+aG)|(m.MemSize.Load()-uint64(cK+aG+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cK+aG))) = uint8(hL)
	jg = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	e4 = jg + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = e4
	v = e4
aU:
	hN = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115])))
	if uint32(hN) < 24 {
		goto aV
	}
aW:
	if 32767 < uint64(v) {
		dD = v
		goto D
	}
	cL = *(*int64)(unsafe.Add(a, uint64(l0)))
	hO = 34
	if guarded && uint64(cL+v) >= m.MaxMem || !guarded && uint64(cL+v)|(m.MemSize.Load()-uint64(cL+v+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cL+v))) = uint8(hO)
	e5 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aH = e5 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aH
	if 32767 <= uint64(e5) {
		dD = aH
		goto D
	}
	cM = *(*int64)(unsafe.Add(a, uint64(l0)))
	hP = 24
	if guarded && uint64(cM+aH) >= m.MaxMem || !guarded && uint64(cM+aH)|(m.MemSize.Load()-uint64(cM+aH+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cM+aH))) = uint8(hP)
	e6 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aI = e6 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aI
	if uint64(e6) < 32767 {
		goto aX
	}
	dD = aI
D:
	hQ = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(hQ)
	aT = dD
h:
	h2 = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(h2)
	aU = aT
i:
	h3 = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(h3)
	w = aU
aY:
	h4 = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115])))
	if uint32(h4) < 25 {
		goto aZ
	}
a0:
	if 32768 <= uint64(w) {
		goto a1
	}
	cY = *(*int64)(unsafe.Add(a, uint64(l0)))
	h6 = 32
	if guarded && uint64(cY+w) >= m.MaxMem || !guarded && uint64(cY+w)|(m.MemSize.Load()-uint64(cY+w+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cY+w))) = uint8(h6)
	fi = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aV = fi + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aV
	if 32767 <= uint64(fi) {
		a0 = aV
		goto b
	}
	cZ = *(*int64)(unsafe.Add(a, uint64(l0)))
	h7 = 25
	if guarded && uint64(cZ+aV) >= m.MaxMem || !guarded && uint64(cZ+aV)|(m.MemSize.Load()-uint64(cZ+aV+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cZ+aV))) = uint8(h7)
	fj = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aW = fj + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aW
	if 32766 < uint64(fj) {
		a0 = aW
		goto b
	}
	c0 = *(*int64)(unsafe.Add(a, uint64(l0)))
	h8 = 66
	if guarded && uint64(c0+aW) >= m.MaxMem || !guarded && uint64(c0+aW)|(m.MemSize.Load()-uint64(c0+aW+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c0+aW))) = uint8(h8)
	fk = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aX = fk + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aX
	if 32766 < uint64(fk) {
		a0 = aX
		goto b
	}
	c1 = *(*int64)(unsafe.Add(a, uint64(l0)))
	h9 = 32
	if guarded && uint64(c1+aX) >= m.MaxMem || !guarded && uint64(c1+aX)|(m.MemSize.Load()-uint64(c1+aX+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c1+aX))) = uint8(h9)
	fl = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aY = fl + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aY
	if 32766 < uint64(fl) {
		a0 = aY
		goto b
	}
	c2 = *(*int64)(unsafe.Add(a, uint64(l0)))
	ia = 136
	if guarded && uint64(c2+aY) >= m.MaxMem || !guarded && uint64(c2+aY)|(m.MemSize.Load()-uint64(c2+aY+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c2+aY))) = uint8(ia)
	fm = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aZ = fm + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aZ
	if 32766 < uint64(fm) {
		a0 = aZ
		goto b
	}
	c3 = *(*int64)(unsafe.Add(a, uint64(l0)))
	ib = 124
	if guarded && uint64(c3+aZ) >= m.MaxMem || !guarded && uint64(c3+aZ)|(m.MemSize.Load()-uint64(c3+aZ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c3+aZ))) = uint8(ib)
	ji = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	fn = ji + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = fn
	x = fn
a2:
	id = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115])))
	if uint32(id) < 24 {
		goto a3
	}
a4:
	if 32768 <= uint64(x) {
		goto a5
	}
	c4 = *(*int64)(unsafe.Add(a, uint64(l0)))
	ig = 32
	if guarded && uint64(c4+x) >= m.MaxMem || !guarded && uint64(c4+x)|(m.MemSize.Load()-uint64(c4+x+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c4+x))) = uint8(ig)
	fo = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a1 = fo + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a1
	if 32767 <= uint64(fo) {
		a6 = a1
		goto c
	}
	c5 = *(*int64)(unsafe.Add(a, uint64(l0)))
	ih = 24
	if guarded && uint64(c5+a1) >= m.MaxMem || !guarded && uint64(c5+a1)|(m.MemSize.Load()-uint64(c5+a1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c5+a1))) = uint8(ih)
	fp = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a2 = fp + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a2
	if 32766 < uint64(fp) {
		a6 = a2
		goto c
	}
	c6 = *(*int64)(unsafe.Add(a, uint64(l0)))
	ii = 66
	if guarded && uint64(c6+a2) >= m.MaxMem || !guarded && uint64(c6+a2)|(m.MemSize.Load()-uint64(c6+a2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c6+a2))) = uint8(ii)
	fq = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a3 = fq + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a3
	if 32766 < uint64(fq) {
		a6 = a3
		goto c
	}
	c7 = *(*int64)(unsafe.Add(a, uint64(l0)))
	ij = 32
	if guarded && uint64(c7+a3) >= m.MaxMem || !guarded && uint64(c7+a3)|(m.MemSize.Load()-uint64(c7+a3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c7+a3))) = uint8(ij)
	fr = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a4 = fr + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a4
	if 32766 < uint64(fr) {
		a6 = a4
		goto c
	}
	c8 = *(*int64)(unsafe.Add(a, uint64(l0)))
	ik = 136
	if guarded && uint64(c8+a4) >= m.MaxMem || !guarded && uint64(c8+a4)|(m.MemSize.Load()-uint64(c8+a4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c8+a4))) = uint8(ik)
	fs = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a5 = fs + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a5
	if 32766 < uint64(fs) {
		a6 = a5
		goto c
	}
	c9 = *(*int64)(unsafe.Add(a, uint64(l0)))
	il = 124
	if guarded && uint64(c9+a5) >= m.MaxMem || !guarded && uint64(c9+a5)|(m.MemSize.Load()-uint64(c9+a5+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c9+a5))) = uint8(il)
	jj = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ft = jj + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ft
	y = ft
a6:
	in = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115])))
	if uint32(in) < 16 {
		goto a7
	}
a8:
	if 32767 < uint64(y) {
		fw = y
		goto E
	}
	da = *(*int64)(unsafe.Add(a, uint64(l0)))
	io = 32
	if guarded && uint64(da+y) >= m.MaxMem || !guarded && uint64(da+y)|(m.MemSize.Load()-uint64(da+y+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(da+y))) = uint8(io)
	fu = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a7 = fu + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a7
	if 32766 < uint64(fu) {
		fw = a7
		goto E
	}
	db = *(*int64)(unsafe.Add(a, uint64(l0)))
	ip = 16
	if guarded && uint64(db+a7) >= m.MaxMem || !guarded && uint64(db+a7)|(m.MemSize.Load()-uint64(db+a7+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(db+a7))) = uint8(ip)
	jk = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	fv = jk + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = fv
	z = fv
a9:
	ir = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115])))
	if uint32(ir) < 18 {
		goto ba
	}
bb:
	if 32767 < uint64(z) {
		dg = z
		goto l
	}
	dc = *(*int64)(unsafe.Add(a, uint64(l0)))
	is = 32
	if guarded && uint64(dc+z) >= m.MaxMem || !guarded && uint64(dc+z)|(m.MemSize.Load()-uint64(dc+z+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dc+z))) = uint8(is)
	fx = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a8 = fx + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a8
	if 32767 <= uint64(fx) {
		dg = a8
		goto l
	}
	dd = *(*int64)(unsafe.Add(a, uint64(l0)))
	it = 18
	if guarded && uint64(dd+a8) >= m.MaxMem || !guarded && uint64(dd+a8)|(m.MemSize.Load()-uint64(dd+a8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dd+a8))) = uint8(it)
	fy = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a9 = fy + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a9
	if 32766 < uint64(fy) {
		dg = a9
		goto l
	}
	de = *(*int64)(unsafe.Add(a, uint64(l0)))
	iu = 126
	if guarded && uint64(de+a9) >= m.MaxMem || !guarded && uint64(de+a9)|(m.MemSize.Load()-uint64(de+a9+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(de+a9))) = uint8(iu)
	fz = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ba = fz + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ba
	if 32766 < uint64(fz) {
		dg = ba
		goto l
	}
	df = *(*int64)(unsafe.Add(a, uint64(l0)))
	iv = 124
	if guarded && uint64(df+ba) >= m.MaxMem || !guarded && uint64(df+ba)|(m.MemSize.Load()-uint64(df+ba+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(df+ba))) = uint8(iv)
	jl = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	fA = jl + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = fA
	A = fA
bc:
	if l1&1 != 0 {
		goto bd
	}
be:
	return
F:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115]))) = 13
	goto G
s:
	fV = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[116]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[117]))) = uint8(fV)
	c = dG
	goto H
I:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115]))) = 14
	goto J
o:
	f1 = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[116]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[117]))) = uint8(f1)
	d = dA
	goto L
K:
	fX = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[116]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[117]))) = uint8(fX)
	dA = c
	goto o
M:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115]))) = 23
	goto N
t:
	f5 = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[116]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[117]))) = uint8(f5)
	e = dM
	goto O
P:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115]))) = 13
	goto Q
bf:
	bO = *(*int64)(unsafe.Add(a, uint64(l0)))
	gi = 255
	if guarded && uint64(bO+R) >= m.MaxMem || !guarded && uint64(bO+R)|(m.MemSize.Load()-uint64(bO+R+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bO+R))) = uint8(gi)
	dZ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	T = dZ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = T
	if 32766 < uint64(dZ) {
		d2 = T
		V = f
		goto Y
	}
	bP = *(*int64)(unsafe.Add(a, uint64(l0)))
	gj = 15
	if guarded && uint64(bP+T) >= m.MaxMem || !guarded && uint64(bP+T)|(m.MemSize.Load()-uint64(bP+T+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bP+T))) = uint8(gj)
	d0 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	U = d0 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = U
	if 32766 < uint64(d0) {
		d3 = U
		W = f
		goto Z
	}
	bQ = *(*int64)(unsafe.Add(a, uint64(l0)))
	gk = 131
	if guarded && uint64(bQ+U) >= m.MaxMem || !guarded && uint64(bQ+U)|(m.MemSize.Load()-uint64(bQ+U+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bQ+U))) = uint8(gk)
	i0 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	d1 = i0 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = d1
	g = d1
	b = f
	goto aa
bg:
	bN = *(*int64)(unsafe.Add(a, uint64(l0)))
	gg = 255
	if guarded && uint64(bN+P) >= m.MaxMem || !guarded && uint64(bN+P)|(m.MemSize.Load()-uint64(bN+P+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bN+P))) = uint8(gg)
	dX = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	R = dX + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = R
	if uint64(dX) < 32767 {
		goto bf
	}
	dY = R
	S = f
	goto X
bh:
	bM = *(*int64)(unsafe.Add(a, uint64(l0)))
	ge = 255
	if guarded && uint64(bM+N) >= m.MaxMem || !guarded && uint64(bM+N)|(m.MemSize.Load()-uint64(bM+N+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bM+N))) = uint8(ge)
	dV = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	P = dV + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = P
	if uint64(dV) < 32767 {
		goto bg
	}
	dW = P
	Q = f
	goto W
bi:
	bL = *(*int64)(unsafe.Add(a, uint64(l0)))
	gc = 255
	if guarded && uint64(bL+K) >= m.MaxMem || !guarded && uint64(bL+K)|(m.MemSize.Load()-uint64(bL+K+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bL+K))) = uint8(gc)
	dT = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	N = dT + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = N
	if uint64(dT) < 32767 {
		goto bh
	}
	dU = N
	O = f
	goto V
bj:
	bK = *(*int64)(unsafe.Add(a, uint64(l0)))
	ga = 66
	if guarded && uint64(bK+J) >= m.MaxMem || !guarded && uint64(bK+J)|(m.MemSize.Load()-uint64(bK+J+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bK+J))) = uint8(ga)
	dR = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	K = dR + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = K
	f = l0 + 4660
	if uint64(dR) < 32767 {
		goto bi
	}
	dS = K
	L = f
	goto U
bk:
	bJ = *(*int64)(unsafe.Add(a, uint64(l0)))
	f9 = 13
	if guarded && uint64(bJ+I) >= m.MaxMem || !guarded && uint64(bJ+I)|(m.MemSize.Load()-uint64(bJ+I+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bJ+I))) = uint8(f9)
	dP = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	J = dP + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = J
	if uint64(dP) < 32767 {
		goto bj
	}
	dQ = J
	goto T
R:
	bI = *(*int64)(unsafe.Add(a, uint64(l0)))
	f7 = 32
	if guarded && uint64(bI+e) >= m.MaxMem || !guarded && uint64(bI+e)|(m.MemSize.Load()-uint64(bI+e+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bI+e))) = uint8(f7)
	dN = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	I = dN + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = I
	if uint64(dN) < 32767 {
		goto bk
	}
	dO = I
	goto S
ab:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115]))) = 15
	goto ac
u:
	gr = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(gr)
	h = d6
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115]))) = 13
	goto af
d:
	gy = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(gy)
	i = bn
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115]))) = 16
	goto ai
v:
	gC = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(gC)
	j = ee
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115]))) = 14
	goto al
am:
	b4 = *(*int64)(unsafe.Add(a, uint64(l0)))
	gI = 255
	if guarded && uint64(b4+af) >= m.MaxMem || !guarded && uint64(b4+af)|(m.MemSize.Load()-uint64(b4+af+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b4+af))) = uint8(gI)
	ei = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ag = ei + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ag
	if 32766 < uint64(ei) {
		al = ag
		goto e
	}
	b5 = *(*int64)(unsafe.Add(a, uint64(l0)))
	gJ = 255
	if guarded && uint64(b5+ag) >= m.MaxMem || !guarded && uint64(b5+ag)|(m.MemSize.Load()-uint64(b5+ag+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b5+ag))) = uint8(gJ)
	ej = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ah = ej + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ah
	if 32766 < uint64(ej) {
		al = ah
		goto e
	}
	b6 = *(*int64)(unsafe.Add(a, uint64(l0)))
	gK = 255
	if guarded && uint64(b6+ah) >= m.MaxMem || !guarded && uint64(b6+ah)|(m.MemSize.Load()-uint64(b6+ah+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b6+ah))) = uint8(gK)
	ek = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ai = ek + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ai
	if 32766 < uint64(ek) {
		al = ai
		goto e
	}
	b7 = *(*int64)(unsafe.Add(a, uint64(l0)))
	gL = 255
	if guarded && uint64(b7+ai) >= m.MaxMem || !guarded && uint64(b7+ai)|(m.MemSize.Load()-uint64(b7+ai+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b7+ai))) = uint8(gL)
	el = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aj = el + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aj
	if 32766 < uint64(el) {
		al = aj
		goto e
	}
	b8 = *(*int64)(unsafe.Add(a, uint64(l0)))
	gM = 15
	if guarded && uint64(b8+aj) >= m.MaxMem || !guarded && uint64(b8+aj)|(m.MemSize.Load()-uint64(b8+aj+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b8+aj))) = uint8(gM)
	em = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ak = em + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ak
	if 32766 < uint64(em) {
		al = ak
		goto e
	}
	b9 = *(*int64)(unsafe.Add(a, uint64(l0)))
	gN = 131
	if guarded && uint64(b9+ak) >= m.MaxMem || !guarded && uint64(b9+ak)|(m.MemSize.Load()-uint64(b9+ak+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b9+ak))) = uint8(gN)
	i4 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	en = i4 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = en
	k = en
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115]))) = 17
	goto ap
w:
	gS = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(gS)
	l = eq
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115]))) = 14
	goto as
f:
	gZ = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(gZ)
	n = bo
	goto at
au:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115]))) = 18
	goto av
x:
	g3 = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(g3)
	o = ey
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115]))) = 15
	goto ay
y:
	g7 = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(g7)
	p = eB
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115]))) = 17
	goto aB
a:
	hg = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(hg)
	q = ay
	goto aD
aC:
	g9 = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(g9)
	ay = p
	goto a
aE:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115]))) = 15
	goto aF
z:
	hk = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(hk)
	r = eK
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115]))) = 18
	goto aI
q:
	hp = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(hp)
	aC = dB
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115]))) = 25
	goto aL
aM:
	cy = *(*int64)(unsafe.Add(a, uint64(l0)))
	hu = 66
	if guarded && uint64(cy+bq) >= m.MaxMem || !guarded && uint64(cy+bq)|(m.MemSize.Load()-uint64(cy+bq+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cy+bq))) = uint8(hu)
	eQ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	br = eQ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = br
	if 32767 <= uint64(eQ) {
		goto g
	}
	cz = *(*int64)(unsafe.Add(a, uint64(l0)))
	hv = 255
	if guarded && uint64(cz+br) >= m.MaxMem || !guarded && uint64(cz+br)|(m.MemSize.Load()-uint64(cz+br+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cz+br))) = uint8(hv)
	eR = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bs = eR + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bs
	if 32766 < uint64(eR) {
		goto g
	}
	cA = *(*int64)(unsafe.Add(a, uint64(l0)))
	hw = 255
	if guarded && uint64(cA+bs) >= m.MaxMem || !guarded && uint64(cA+bs)|(m.MemSize.Load()-uint64(cA+bs+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cA+bs))) = uint8(hw)
	eS = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bt = eS + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bt
	if 32766 < uint64(eS) {
		goto g
	}
	cB = *(*int64)(unsafe.Add(a, uint64(l0)))
	hx = 255
	if guarded && uint64(cB+bt) >= m.MaxMem || !guarded && uint64(cB+bt)|(m.MemSize.Load()-uint64(cB+bt+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cB+bt))) = uint8(hx)
	eT = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bu = eT + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bu
	if 32766 < uint64(eT) {
		goto g
	}
	cC = *(*int64)(unsafe.Add(a, uint64(l0)))
	hy = 255
	if guarded && uint64(cC+bu) >= m.MaxMem || !guarded && uint64(cC+bu)|(m.MemSize.Load()-uint64(cC+bu+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cC+bu))) = uint8(hy)
	eU = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bv = eU + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bv
	if 32767 <= uint64(eU) {
		goto g
	}
	cD = *(*int64)(unsafe.Add(a, uint64(l0)))
	hz = 15
	if guarded && uint64(cD+bv) >= m.MaxMem || !guarded && uint64(cD+bv)|(m.MemSize.Load()-uint64(cD+bv+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cD+bv))) = uint8(hz)
	jc = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	eV = jc + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = eV
	s = eV
	goto aN
B:
	hD = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(hD)
	t = eY
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115]))) = 16
	goto aQ
C:
	hH = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(hH)
	u = e1
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115]))) = 17
	goto aT
r:
	hM = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(hM)
	v = dC
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115]))) = 24
	goto aW
aX:
	cN = *(*int64)(unsafe.Add(a, uint64(l0)))
	hR = 66
	if guarded && uint64(cN+aI) >= m.MaxMem || !guarded && uint64(cN+aI)|(m.MemSize.Load()-uint64(cN+aI+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cN+aI))) = uint8(hR)
	e7 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aJ = e7 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aJ
	if 32767 <= uint64(e7) {
		aT = aJ
		goto h
	}
	cO = *(*int64)(unsafe.Add(a, uint64(l0)))
	hS = 255
	if guarded && uint64(cO+aJ) >= m.MaxMem || !guarded && uint64(cO+aJ)|(m.MemSize.Load()-uint64(cO+aJ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cO+aJ))) = uint8(hS)
	e8 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aK = e8 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aK
	if 32766 < uint64(e8) {
		aT = aK
		goto h
	}
	cP = *(*int64)(unsafe.Add(a, uint64(l0)))
	hT = 255
	if guarded && uint64(cP+aK) >= m.MaxMem || !guarded && uint64(cP+aK)|(m.MemSize.Load()-uint64(cP+aK+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cP+aK))) = uint8(hT)
	e9 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aL = e9 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aL
	if 32766 < uint64(e9) {
		aT = aL
		goto h
	}
	cQ = *(*int64)(unsafe.Add(a, uint64(l0)))
	hU = 255
	if guarded && uint64(cQ+aL) >= m.MaxMem || !guarded && uint64(cQ+aL)|(m.MemSize.Load()-uint64(cQ+aL+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cQ+aL))) = uint8(hU)
	fa = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aM = fa + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aM
	if 32766 < uint64(fa) {
		aT = aM
		goto h
	}
	cR = *(*int64)(unsafe.Add(a, uint64(l0)))
	hV = 255
	if guarded && uint64(cR+aM) >= m.MaxMem || !guarded && uint64(cR+aM)|(m.MemSize.Load()-uint64(cR+aM+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cR+aM))) = uint8(hV)
	fb = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aN = fb + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aN
	if 32766 < uint64(fb) {
		aT = aN
		goto h
	}
	cS = *(*int64)(unsafe.Add(a, uint64(l0)))
	hW = 15
	if guarded && uint64(cS+aN) >= m.MaxMem || !guarded && uint64(cS+aN)|(m.MemSize.Load()-uint64(cS+aN+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cS+aN))) = uint8(hW)
	fc = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aO = fc + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aO
	if 32766 < uint64(fc) {
		aU = aO
		goto i
	}
	cT = *(*int64)(unsafe.Add(a, uint64(l0)))
	hX = 131
	if guarded && uint64(cT+aO) >= m.MaxMem || !guarded && uint64(cT+aO)|(m.MemSize.Load()-uint64(cT+aO+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cT+aO))) = uint8(hX)
	fd = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aP = fd + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aP
	if 32766 < uint64(fd) {
		aU = aP
		goto i
	}
	cU = *(*int64)(unsafe.Add(a, uint64(l0)))
	hY = 124
	if guarded && uint64(cU+aP) >= m.MaxMem || !guarded && uint64(cU+aP)|(m.MemSize.Load()-uint64(cU+aP+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cU+aP))) = uint8(hY)
	fe = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aQ = fe + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aQ
	if 32766 < uint64(fe) {
		aU = aQ
		goto i
	}
	cV = *(*int64)(unsafe.Add(a, uint64(l0)))
	hZ = 66
	if guarded && uint64(cV+aQ) >= m.MaxMem || !guarded && uint64(cV+aQ)|(m.MemSize.Load()-uint64(cV+aQ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cV+aQ))) = uint8(hZ)
	ff = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aR = ff + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aR
	if 32766 < uint64(ff) {
		aU = aR
		goto i
	}
	cW = *(*int64)(unsafe.Add(a, uint64(l0)))
	h0 = 32
	if guarded && uint64(cW+aR) >= m.MaxMem || !guarded && uint64(cW+aR)|(m.MemSize.Load()-uint64(cW+aR+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cW+aR))) = uint8(h0)
	fg = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aS = fg + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aS
	if 32766 < uint64(fg) {
		aU = aS
		goto i
	}
	cX = *(*int64)(unsafe.Add(a, uint64(l0)))
	h1 = 136
	if guarded && uint64(cX+aS) >= m.MaxMem || !guarded && uint64(cX+aS)|(m.MemSize.Load()-uint64(cX+aS+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cX+aS))) = uint8(h1)
	jh = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	fh = jh + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = fh
	w = fh
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115]))) = 25
	goto a0
b:
	ic = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(ic)
	x = a0
	goto a2
a1:
	h5 = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(h5)
	a0 = w
	goto b
a3:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115]))) = 24
	goto a4
c:
	im = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(im)
	y = a6
	goto a6
a5:
	ie = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(ie)
	a6 = x
	goto c
a7:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115]))) = 16
	goto a8
E:
	iq = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(iq)
	z = fw
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115]))) = 18
	goto bb
l:
	iw = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(iw)
	A = dg
	goto bc
bd:
	ix = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115])))
	if uint32(ix) < 13 {
		goto bl
	}
bm:
	if 32767 < uint64(A) {
		bw = A
		goto j
	}
	dh = *(*int64)(unsafe.Add(a, uint64(l0)))
	iy = 32
	if guarded && uint64(dh+A) >= m.MaxMem || !guarded && uint64(dh+A)|(m.MemSize.Load()-uint64(dh+A+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dh+A))) = uint8(iy)
	fB = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bb = fB + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bb
	if 32767 <= uint64(fB) {
		bw = bb
		goto j
	}
	di = *(*int64)(unsafe.Add(a, uint64(l0)))
	iz = 13
	if guarded && uint64(di+bb) >= m.MaxMem || !guarded && uint64(di+bb)|(m.MemSize.Load()-uint64(di+bb+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(di+bb))) = uint8(iz)
	fC = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bc = fC + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bc
	if 32766 < uint64(fC) {
		bw = bc
		goto j
	}
	dj = *(*int64)(unsafe.Add(a, uint64(l0)))
	iA = 66
	if guarded && uint64(dj+bc) >= m.MaxMem || !guarded && uint64(dj+bc)|(m.MemSize.Load()-uint64(dj+bc+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dj+bc))) = uint8(iA)
	fD = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bd = fD + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bd
	if 32766 < uint64(fD) {
		bw = bd
		goto j
	}
	dk = *(*int64)(unsafe.Add(a, uint64(l0)))
	iB = 63
	if guarded && uint64(dk+bd) >= m.MaxMem || !guarded && uint64(dk+bd)|(m.MemSize.Load()-uint64(dk+bd+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dk+bd))) = uint8(iB)
	fE = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	be = fE + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = be
	if 32766 < uint64(fE) {
		bw = be
		goto j
	}
	dl = *(*int64)(unsafe.Add(a, uint64(l0)))
	iC = 135
	if guarded && uint64(dl+be) >= m.MaxMem || !guarded && uint64(dl+be)|(m.MemSize.Load()-uint64(dl+be+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dl+be))) = uint8(iC)
	jm = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	fF = jm + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = fF
	B = fF
bn:
	iE = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115])))
	if uint32(iE) < 14 {
		goto bo
	}
bp:
	if 32767 < uint64(B) {
		dq = B
		goto m
	}
	dm = *(*int64)(unsafe.Add(a, uint64(l0)))
	iF = 32
	if guarded && uint64(dm+B) >= m.MaxMem || !guarded && uint64(dm+B)|(m.MemSize.Load()-uint64(dm+B+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dm+B))) = uint8(iF)
	fG = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bf = fG + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bf
	if 32767 <= uint64(fG) {
		dq = bf
		goto m
	}
	dn = *(*int64)(unsafe.Add(a, uint64(l0)))
	iG = 14
	if guarded && uint64(dn+bf) >= m.MaxMem || !guarded && uint64(dn+bf)|(m.MemSize.Load()-uint64(dn+bf+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dn+bf))) = uint8(iG)
	fH = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bg = fH + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bg
	if 32766 < uint64(fH) {
		dq = bg
		goto m
	}
	do = *(*int64)(unsafe.Add(a, uint64(l0)))
	iH = 131
	if guarded && uint64(do+bg) >= m.MaxMem || !guarded && uint64(do+bg)|(m.MemSize.Load()-uint64(do+bg+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(do+bg))) = uint8(iH)
	fI = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bh = fI + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bh
	if 32766 < uint64(fI) {
		dq = bh
		goto m
	}
	dp = *(*int64)(unsafe.Add(a, uint64(l0)))
	iI = 125
	if guarded && uint64(dp+bh) >= m.MaxMem || !guarded && uint64(dp+bh)|(m.MemSize.Load()-uint64(dp+bh+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dp+bh))) = uint8(iI)
	jn = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	fJ = jn + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = fJ
	C = fJ
bq:
	iK = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115])))
	if uint32(iK) < 14 {
		goto br
	}
bs:
	if 32767 < uint64(C) {
		bx = C
		goto k
	}
	dr = *(*int64)(unsafe.Add(a, uint64(l0)))
	iL = 32
	if guarded && uint64(dr+C) >= m.MaxMem || !guarded && uint64(dr+C)|(m.MemSize.Load()-uint64(dr+C+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dr+C))) = uint8(iL)
	fK = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bi = fK + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bi
	if 32767 <= uint64(fK) {
		bx = bi
		goto k
	}
	ds = *(*int64)(unsafe.Add(a, uint64(l0)))
	iM = 14
	if guarded && uint64(ds+bi) >= m.MaxMem || !guarded && uint64(ds+bi)|(m.MemSize.Load()-uint64(ds+bi+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ds+bi))) = uint8(iM)
	fL = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bj = fL + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bj
	if 32766 < uint64(fL) {
		bx = bj
		goto k
	}
	dt = *(*int64)(unsafe.Add(a, uint64(l0)))
	iN = 66
	if guarded && uint64(dt+bj) >= m.MaxMem || !guarded && uint64(dt+bj)|(m.MemSize.Load()-uint64(dt+bj+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dt+bj))) = uint8(iN)
	fM = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bk = fM + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bk
	if 32766 < uint64(fM) {
		bx = bk
		goto k
	}
	du = *(*int64)(unsafe.Add(a, uint64(l0)))
	iO = 63
	if guarded && uint64(du+bk) >= m.MaxMem || !guarded && uint64(du+bk)|(m.MemSize.Load()-uint64(du+bk+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(du+bk))) = uint8(iO)
	fN = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bl = fN + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bl
	if 32766 < uint64(fN) {
		bx = bl
		goto k
	}
	dv = *(*int64)(unsafe.Add(a, uint64(l0)))
	iP = 135
	if guarded && uint64(dv+bl) >= m.MaxMem || !guarded && uint64(dv+bl)|(m.MemSize.Load()-uint64(dv+bl+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dv+bl))) = uint8(iP)
	jo = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	fO = jo + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = fO
	bm = fO
bt:
	iR = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115])))
	if uint32(iR) < 13 {
		goto bu
	}
bv:
	if 32767 < uint64(bm) {
		goto n
	}
	dw = *(*int64)(unsafe.Add(a, uint64(l0)))
	iS = 32
	if guarded && uint64(dw+bm) >= m.MaxMem || !guarded && uint64(dw+bm)|(m.MemSize.Load()-uint64(dw+bm+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dw+bm))) = uint8(iS)
	fP = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	by = fP + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = by
	if 32767 <= uint64(fP) {
		goto n
	}
	dx = *(*int64)(unsafe.Add(a, uint64(l0)))
	iT = 13
	if guarded && uint64(dx+by) >= m.MaxMem || !guarded && uint64(dx+by)|(m.MemSize.Load()-uint64(dx+by+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dx+by))) = uint8(iT)
	fQ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bz = fQ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bz
	if 32766 < uint64(fQ) {
		goto n
	}
	dy = *(*int64)(unsafe.Add(a, uint64(l0)))
	iU = 131
	if guarded && uint64(dy+bz) >= m.MaxMem || !guarded && uint64(dy+bz)|(m.MemSize.Load()-uint64(dy+bz+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dy+bz))) = uint8(iU)
	fR = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bA = fR + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bA
	if 32766 < uint64(fR) {
		goto n
	}
	dz = *(*int64)(unsafe.Add(a, uint64(l0)))
	iV = 125
	if guarded && uint64(dz+bA) >= m.MaxMem || !guarded && uint64(dz+bA)|(m.MemSize.Load()-uint64(dz+bA+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dz+bA))) = uint8(iV)
	jp = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jp + 1
	return
bl:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115]))) = 13
	goto bm
j:
	iD = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(iD)
	B = bw
	goto bn
bo:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115]))) = 14
	goto bp
m:
	iJ = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(iJ)
	C = dq
	goto bq
br:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115]))) = 14
	goto bs
k:
	iQ = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(iQ)
	bm = bx
	goto bt
bu:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[115]))) = 13
	goto bv
n:
	iW = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(iW)
	goto be
}
