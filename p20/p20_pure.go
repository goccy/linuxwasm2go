//go:build !(linux || darwin) || !arm64 && !amd64

package p20

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "github.com/goccy/linuxwasm2go/p19"
	"sync/atomic"
	"unsafe"
)

func Fn949(m *base.Module, l0 int32) {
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
	hU = 1131200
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
	if df != 1131200 {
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
	E = j + 2248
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
	if guarded && uint64(bs+155792) >= m.MaxMem || !guarded && uint64(bs+155792)|(m.MemSize.Load()-uint64(bs+155792+1)) >= 1<<48 {
		panic(oob{})
	}
	ll = int32(*(*uint8)(unsafe.Add(a, uint64(bs+155792))))
	if !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+44)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(n)+40)) = ll
	m.StepsLeft = b - 1
	Fn1400(m, 155195, n+32)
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
	Fn1400(m, 155241, n)
	a = m.M
	b = m.StepsLeft
	cw = 155318
	m.StepsLeft = b - 1
	Fn620(m, cw, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2367(m, cw, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn195(m, j, cw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn269(m, j)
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
	Fn8312(m, E, 0)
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
	Fn1400(m, 155220, 0)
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
	bt = Fn1785(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bu = Fn1978(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bv = Fn1978(m)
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
	Fn163(m)
	a = m.M
	b = m.StepsLeft
T:
	cx = 2269059
	dg = 160327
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
	*(*int64)(unsafe.Add(a, uint64(g+208))) = 2269059
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+204)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(g)+200)) = base.I32_wrap_i64(cz - cx)
	*(*int64)(unsafe.Add(a, uint64(g)+192)) = 2268994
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
	Fn1424(m, 160540, dj)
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
	*(*int64)(unsafe.Add(a, uint64(g)+160)) = 160597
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
	Fn1424(m, 160603, dn)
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
	*(*int64)(unsafe.Add(a, uint64(g)+128)) = 160623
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
	Fn1424(m, 160603, dr)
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
	*(*int64)(unsafe.Add(a, uint64(g)+96)) = 160633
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
	Fn1424(m, 160603, dv)
	a = m.M
	b = m.StepsLeft
	m.G0 = K + dw
	*(*int64)(unsafe.Add(a, uint64(g)+80)) = 160653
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
	Fn1424(m, 160661, dx)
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
	Fn1424(m, 158049, dz)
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
	Fn1424(m, 160689, dB)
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
	*(*int64)(unsafe.Add(a, uint64(g)+48)) = 160726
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
	Fn1424(m, 160750, dD)
	a = m.M
	b = m.StepsLeft
	m.G0 = P + dE
	*(*int64)(unsafe.Add(a, uint64(g)+32)) = 160788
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
	Fn1424(m, 160810, dF)
	a = m.M
	b = m.StepsLeft
	m.G0 = Q + dG
	cD = 16
	b5 = *(*int32)(unsafe.Add(a, _consts[8]))
	if guarded && uint64(base.I64_extend_i32_u(b5)<<3+160880) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(b5)<<3+160880)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(b5)<<3+160880+8)) >= 1<<48 {
		panic(oob{})
	}
	in = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(b5)<<3+160880)))
	*(*int64)(unsafe.Add(a, uint64(g+cD))) = in
	*(*int64)(unsafe.Add(a, uint64(g))) = 160846
	*(*int32)(unsafe.Add(a, uint64(g)+8)) = b5
	io = m.G0
	R = io - cD
	m.G0 = R
	if guarded && uint64(R) >= m.MaxMem || !guarded && uint64(R)|(m.MemSize.Load()-uint64(R+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(R)+8)) = g
	m.StepsLeft = b - 1
	Fn1424(m, 160904, g)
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
	Fn1424(m, 158049, dH)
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
	if guarded && uint64(base.I64_extend_i32_s(h)<<3+11969776) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(h)<<3+11969776)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(h)<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(h)<<3+11969776)))
	t = i + 118912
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
	Fn1424(m, 160957, dM)
	a = m.M
	b = m.StepsLeft
	m.G0 = W + dN
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+4)) >= 1<<48 {
		panic(oob{})
	}
	lt = *(*int32)(unsafe.Add(a, uint64(t)))
	*(*int32)(unsafe.Add(a, uint64(e)+632)) = lt
	*(*int64)(unsafe.Add(a, uint64(e)+624)) = 160967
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
	Fn1424(m, 158384, dO)
	a = m.M
	b = m.StepsLeft
	m.G0 = X + dP
	if guarded && uint64(t - -64) >= m.MaxMem || !guarded && uint64(t - -64)|(m.MemSize.Load()-uint64(t - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	it = *(*int64)(unsafe.Add(a, uint64(t - -64)))
	*(*int64)(unsafe.Add(a, uint64(e)+616)) = it
	*(*int64)(unsafe.Add(a, uint64(e)+608)) = 159128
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
	Fn1424(m, 160993, dQ)
	a = m.M
	b = m.StepsLeft
	m.G0 = Y + dR
	if !guarded && uint64(i+121680)|(m.MemSize.Load()-uint64(i+121680+8)) >= 1<<48 {
		panic(oob{})
	}
	iv = *(*int64)(unsafe.Add(a, uint64(i+121680)))
	*(*int64)(unsafe.Add(a, uint64(e)+600)) = iv
	*(*int64)(unsafe.Add(a, uint64(e)+592)) = 161010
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
	Fn1424(m, 160993, dS)
	a = m.M
	b = m.StepsLeft
	m.G0 = Z + dT
	if !guarded && uint64(i+121712)|(m.MemSize.Load()-uint64(i+121712+8)) >= 1<<48 {
		panic(oob{})
	}
	bw = *(*int64)(unsafe.Add(a, uint64(i+121712)))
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
	*(*int64)(unsafe.Add(a, uint64(e)+560)) = 161029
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
	Fn1424(m, 158124, dX)
	a = m.M
	b = m.StepsLeft
	m.G0 = aa + dY
	dZ = 16
	cd = *(*int64)(unsafe.Add(a, uint64(i+118928)))
	if guarded && uint64(cd+1104) >= m.MaxMem || !guarded && uint64(cd+1104)|(m.MemSize.Load()-uint64(cd+1104+4)) >= 1<<48 {
		panic(oob{})
	}
	iB = int64(*(*int32)(unsafe.Add(a, uint64(cd+1104))))
	*(*int64)(unsafe.Add(a, uint64(e)+552)) = iB
	*(*int64)(unsafe.Add(a, uint64(e)+544)) = 161042
	d0 = e + 544
	iC = m.G0
	ab = iC - dZ
	m.G0 = ab
	if guarded && uint64(ab) >= m.MaxMem || !guarded && uint64(ab)|(m.MemSize.Load()-uint64(ab+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ab)+8)) = d0
	m.StepsLeft = b - 1
	Fn1424(m, 158456, d0)
	a = m.M
	b = m.StepsLeft
	m.G0 = ab + dZ
	if !guarded && uint64(i+121744)|(m.MemSize.Load()-uint64(i+121744+8)) >= 1<<48 {
		panic(oob{})
	}
	bx = *(*int64)(unsafe.Add(a, uint64(i+121744)))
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
	*(*int64)(unsafe.Add(a, uint64(e)+512)) = 161052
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
	Fn1424(m, 158124, d4)
	a = m.M
	b = m.StepsLeft
	m.G0 = ac + d5
	by = *(*int64)(unsafe.Add(a, uint64(i+121728)))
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
	*(*int64)(unsafe.Add(a, uint64(e)+480)) = 161058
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
	Fn1424(m, 158124, d9)
	a = m.M
	b = m.StepsLeft
	m.G0 = ad + ea
	if !guarded && uint64(i+122056)|(m.MemSize.Load()-uint64(i+122056+8)) >= 1<<48 {
		panic(oob{})
	}
	iL = *(*int64)(unsafe.Add(a, uint64(i+122056)))
	*(*int64)(unsafe.Add(a, uint64(e)+472)) = iL
	*(*int64)(unsafe.Add(a, uint64(e)+464)) = 161069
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
	Fn1424(m, 160993, eb)
	a = m.M
	b = m.StepsLeft
	m.G0 = ae + ec
	if !guarded && uint64(i+122064)|(m.MemSize.Load()-uint64(i+122064+8)) >= 1<<48 {
		panic(oob{})
	}
	iN = *(*int64)(unsafe.Add(a, uint64(i+122064)))
	*(*int64)(unsafe.Add(a, uint64(e)+456)) = iN
	*(*int64)(unsafe.Add(a, uint64(e)+448)) = 161078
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
	Fn1424(m, 160993, ed)
	a = m.M
	b = m.StepsLeft
	m.G0 = af + ee
	bz = base.I64_extend_i32_s(h)<<3 + 11969776
	if guarded && uint64(bz) >= m.MaxMem || !guarded && uint64(bz)|(m.MemSize.Load()-uint64(bz+8)) >= 1<<48 {
		panic(oob{})
	}
	iP = *(*int64)(unsafe.Add(a, uint64(bz)))
	bA = iP + 121648
	if guarded && uint64(bA) >= m.MaxMem || !guarded && uint64(bA)|(m.MemSize.Load()-uint64(bA+8)) >= 1<<48 {
		panic(oob{})
	}
	ef = *(*int64)(unsafe.Add(a, uint64(bA)))
	if ef != bA {
		goto ax
	}
ay:
	if guarded && uint64(base.I64_extend_i32_s(h)<<3+11969776) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(h)<<3+11969776)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(h)<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	bQ = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(h)<<3+11969776)))
	if bQ+119552 != 0 {
		goto az
	}
aA:
	if guarded && uint64(base.I64_extend_i32_s(h)<<3+11969776) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(h)<<3+11969776)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(h)<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	cn = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(h)<<3+11969776)))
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
	Fn1424(m, 158049, gm)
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
	Fn1424(m, 158721, gp)
	a = m.M
	b = m.StepsLeft
	m.G0 = a8 + gq
	gr = 16
	if guarded && uint64(cn+121240) >= m.MaxMem || !guarded && uint64(cn+121240)|(m.MemSize.Load()-uint64(cn+121240+4)) >= 1<<48 {
		panic(oob{})
	}
	kx = int64(*(*uint32)(unsafe.Add(a, uint64(cn+121240))))
	*(*int64)(unsafe.Add(a, uint64(l)+40)) = kx
	*(*int64)(unsafe.Add(a, uint64(l)+32)) = 158735
	gs = l + 32
	ky = m.G0
	a9 = ky - gr
	m.G0 = a9
	if guarded && uint64(a9) >= m.MaxMem || !guarded && uint64(a9)|(m.MemSize.Load()-uint64(a9+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a9)+8)) = gs
	m.StepsLeft = b - 1
	Fn1424(m, 158497, gs)
	a = m.M
	b = m.StepsLeft
	m.G0 = a9 + gr
	if guarded && uint64(base.I64_extend_i32_s(h)<<3+11969776) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(h)<<3+11969776)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(h)<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	co = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(h)<<3+11969776)))
	if guarded && uint64(co+121800) >= m.MaxMem || !guarded && uint64(co+121800)|(m.MemSize.Load()-uint64(co+121800+8)) >= 1<<48 {
		panic(oob{})
	}
	C = *(*int64)(unsafe.Add(a, uint64(co+121800)))
	if guarded && uint64(C+72) >= m.MaxMem || !guarded && uint64(C+72)|(m.MemSize.Load()-uint64(C+72+8)) >= 1<<48 {
		panic(oob{})
	}
	kz = *(*int64)(unsafe.Add(a, uint64(C+72)))
	*(*int64)(unsafe.Add(a, uint64(l)+24)) = kz
	*(*int64)(unsafe.Add(a, uint64(l)+16)) = 158765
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
	Fn1424(m, 158775, gt)
	a = m.M
	b = m.StepsLeft
	m.G0 = ba + cO
	if !guarded && uint64(C+80)|(m.MemSize.Load()-uint64(C+80+8)) >= 1<<48 {
		panic(oob{})
	}
	kB = *(*int64)(unsafe.Add(a, uint64(C+80)))
	*(*int64)(unsafe.Add(a, uint64(l)+8)) = kB
	*(*int64)(unsafe.Add(a, uint64(l))) = 158793
	kC = m.G0
	gu = 16
	bb = kC - gu
	m.G0 = bb
	if guarded && uint64(bb) >= m.MaxMem || !guarded && uint64(bb)|(m.MemSize.Load()-uint64(bb+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bb)+8)) = l
	m.StepsLeft = b - 1
	Fn1424(m, 158775, l)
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
	Fn1424(m, 158049, gv)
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
	Fn1424(m, 161117, gx)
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
	Fn1424(m, 161330, gz)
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
	Fn1424(m, 161705, gB)
	a = m.M
	b = m.StepsLeft
	m.G0 = bf + gC
	kH = 1131200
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
	Fn1424(m, 158049, hj)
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
	bB = base.I64_extend_i32_s(h)<<3 + 11969776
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
	Fn1424(m, 158049, ej)
	a = m.M
	b = m.StepsLeft
	m.G0 = ah + ek
	iR = 11819112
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
	iV = Fn1371(m, et)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	lB = Fn5413(m, v, cG, cF, er)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1374(m, et, iV)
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
	if !guarded && uint64(158085+w)|(m.MemSize.Load()-uint64(158085+w+1)) >= 1<<48 {
		panic(oob{})
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint64(158085+w))))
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
	Fn1424(m, 158068, eu)
	a = m.M
	b = m.StepsLeft
	m.G0 = aj + ev
aM:
	hG = m.G2
	m.G2 = 0
	m.StepsLeft = b - 1
	Fn1364(m, ei+118984)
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
	bJ = ei + 118984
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
	Fn163(m)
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
	*(*int64)(unsafe.Add(a, uint64(c)+832)) = 158110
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
	Fn1424(m, 158124, eR)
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
	*(*int64)(unsafe.Add(a, uint64(c)+800)) = 158147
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
	Fn1424(m, 158124, eV)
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
	*(*int64)(unsafe.Add(a, uint64(c)+768)) = 158161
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
	Fn1424(m, 158124, eZ)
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
	*(*int64)(unsafe.Add(a, uint64(c)+736)) = 158200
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
	Fn1424(m, 158215, e3)
	a = m.M
	b = m.StepsLeft
	m.G0 = ay + e4
	*(*int64)(unsafe.Add(a, uint64(c)+728)) = i0
	*(*int64)(unsafe.Add(a, uint64(c)+720)) = 158257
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
	Fn1424(m, 158268, e5)
	a = m.M
	b = m.StepsLeft
	m.G0 = az + e6
	*(*int32)(unsafe.Add(a, uint64(c)+712)) = lD
	*(*int64)(unsafe.Add(a, uint64(c)+704)) = 158299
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
	Fn1424(m, 158309, e7)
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
	*(*int64)(unsafe.Add(a, uint64(c)+672)) = 158325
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
	Fn1424(m, 158124, fb)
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
	*(*int64)(unsafe.Add(a, uint64(c)+640)) = 158338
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
	Fn1424(m, 158124, ff)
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
	*(*int64)(unsafe.Add(a, uint64(c)+608)) = 158353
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
	Fn1424(m, 158124, fk)
	a = m.M
	b = m.StepsLeft
	m.G0 = aD + fl
	aE = 16
	if guarded && uint64(d+aE) >= m.MaxMem || !guarded && uint64(d+aE)|(m.MemSize.Load()-uint64(d+aE+4)) >= 1<<48 {
		panic(oob{})
	}
	lM = *(*int32)(unsafe.Add(a, uint64(d+aE)))
	*(*int32)(unsafe.Add(a, uint64(c)+600)) = lM
	*(*int64)(unsafe.Add(a, uint64(c)+592)) = 158374
	fm = c + 592
	jB = m.G0
	aF = jB - aE
	m.G0 = aF
	if guarded && uint64(aF) >= m.MaxMem || !guarded && uint64(aF)|(m.MemSize.Load()-uint64(aF+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aF)+8)) = fm
	m.StepsLeft = b - 1
	Fn1424(m, 158384, fm)
	a = m.M
	b = m.StepsLeft
	m.G0 = aF + aE
	lN = *(*int32)(unsafe.Add(a, uint64(d+24)))
	*(*int32)(unsafe.Add(a, uint64(c)+584)) = lN
	*(*int64)(unsafe.Add(a, uint64(c)+576)) = 158400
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
	Fn1424(m, 158384, fn)
	a = m.M
	b = m.StepsLeft
	m.G0 = aG + fo
	lO = *(*int32)(unsafe.Add(a, uint64(d+20)))
	*(*int32)(unsafe.Add(a, uint64(c)+568)) = lO
	*(*int64)(unsafe.Add(a, uint64(c)+560)) = 158414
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
	Fn1424(m, 158384, fp)
	a = m.M
	b = m.StepsLeft
	m.G0 = aH + fq
	lP = *(*int32)(unsafe.Add(a, uint64(d+28)))
	*(*int32)(unsafe.Add(a, uint64(c)+552)) = lP
	*(*int64)(unsafe.Add(a, uint64(c)+544)) = 158426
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
	Fn1424(m, 158384, fr)
	a = m.M
	b = m.StepsLeft
	m.G0 = aI + fs
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	jF = *(*int64)(unsafe.Add(a, uint64(d)))
	*(*int64)(unsafe.Add(a, uint64(c)+536)) = jF
	*(*int64)(unsafe.Add(a, uint64(c)+528)) = 158451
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
	Fn1424(m, 158456, ft)
	a = m.M
	b = m.StepsLeft
	m.G0 = aJ + fu
	if !guarded && uint64(d+160)|(m.MemSize.Load()-uint64(d+160+8)) >= 1<<48 {
		panic(oob{})
	}
	jH = *(*int64)(unsafe.Add(a, uint64(d+160)))
	*(*int64)(unsafe.Add(a, uint64(c)+520)) = jH
	*(*int64)(unsafe.Add(a, uint64(c)+512)) = 158488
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
	Fn1424(m, 158497, fv)
	a = m.M
	b = m.StepsLeft
	m.G0 = aK + fw
	if !guarded && uint64(d+168)|(m.MemSize.Load()-uint64(d+168+8)) >= 1<<48 {
		panic(oob{})
	}
	jJ = *(*int64)(unsafe.Add(a, uint64(d+168)))
	*(*int64)(unsafe.Add(a, uint64(c)+504)) = jJ
	*(*int64)(unsafe.Add(a, uint64(c)+496)) = 158514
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
	Fn1424(m, 158497, fx)
	a = m.M
	b = m.StepsLeft
	m.G0 = aL + fy
	if !guarded && uint64(d+176)|(m.MemSize.Load()-uint64(d+176+8)) >= 1<<48 {
		panic(oob{})
	}
	jL = *(*int64)(unsafe.Add(a, uint64(d+176)))
	*(*int64)(unsafe.Add(a, uint64(c)+488)) = jL
	*(*int64)(unsafe.Add(a, uint64(c)+480)) = 158527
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
	Fn1424(m, 158497, fz)
	a = m.M
	b = m.StepsLeft
	m.G0 = aM + fA
	if !guarded && uint64(d+184)|(m.MemSize.Load()-uint64(d+184+4)) >= 1<<48 {
		panic(oob{})
	}
	lQ = *(*int32)(unsafe.Add(a, uint64(d+184)))
	*(*int32)(unsafe.Add(a, uint64(c)+472)) = lQ
	*(*int64)(unsafe.Add(a, uint64(c)+464)) = 158536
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
	Fn1424(m, 158309, fB)
	a = m.M
	b = m.StepsLeft
	m.G0 = aN + fC
	if !guarded && uint64(d+200)|(m.MemSize.Load()-uint64(d+200+8)) >= 1<<48 {
		panic(oob{})
	}
	jO = *(*int64)(unsafe.Add(a, uint64(d+200)))
	*(*int64)(unsafe.Add(a, uint64(c)+456)) = jO
	*(*int64)(unsafe.Add(a, uint64(c)+448)) = 158545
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
	Fn1424(m, 158456, fD)
	a = m.M
	b = m.StepsLeft
	m.G0 = aO + fE
	if !guarded && uint64(d+208)|(m.MemSize.Load()-uint64(d+208+8)) >= 1<<48 {
		panic(oob{})
	}
	jQ = *(*int64)(unsafe.Add(a, uint64(d+208)))
	*(*int64)(unsafe.Add(a, uint64(c)+440)) = jQ
	*(*int64)(unsafe.Add(a, uint64(c)+432)) = 158562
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
	Fn1424(m, 158456, fF)
	a = m.M
	b = m.StepsLeft
	m.G0 = aP + fG
	if !guarded && uint64(d+216)|(m.MemSize.Load()-uint64(d+216+8)) >= 1<<48 {
		panic(oob{})
	}
	jS = *(*int64)(unsafe.Add(a, uint64(d+216)))
	*(*int64)(unsafe.Add(a, uint64(c)+424)) = jS
	*(*int64)(unsafe.Add(a, uint64(c)+416)) = 158579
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
	Fn1424(m, 158456, fH)
	a = m.M
	b = m.StepsLeft
	m.G0 = aQ + fI
	if !guarded && uint64(d+264)|(m.MemSize.Load()-uint64(d+264+8)) >= 1<<48 {
		panic(oob{})
	}
	jU = *(*int64)(unsafe.Add(a, uint64(d+264)))
	*(*int64)(unsafe.Add(a, uint64(c)+408)) = jU
	*(*int64)(unsafe.Add(a, uint64(c)+400)) = 158600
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
	Fn1424(m, 158497, fJ)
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
	*(*int64)(unsafe.Add(a, uint64(c)+384)) = 158620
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
	Fn1424(m, 158456, fL)
	a = m.M
	b = m.StepsLeft
	m.G0 = aS + fM
	jY = *(*int64)(unsafe.Add(a, uint64(d+296)))
	*(*int64)(unsafe.Add(a, uint64(c)+376)) = jY
	*(*int64)(unsafe.Add(a, uint64(c)+368)) = 158632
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
	Fn1424(m, 158497, fN)
	a = m.M
	b = m.StepsLeft
	m.G0 = aT + fO
	if !guarded && uint64(d+360)|(m.MemSize.Load()-uint64(d+360+4)) >= 1<<48 {
		panic(oob{})
	}
	lR = *(*int32)(unsafe.Add(a, uint64(d+360)))
	*(*int32)(unsafe.Add(a, uint64(c)+360)) = lR
	*(*int64)(unsafe.Add(a, uint64(c)+352)) = 158639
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
	Fn1424(m, 158384, fP)
	a = m.M
	b = m.StepsLeft
	m.G0 = aU + fQ
	if !guarded && uint64(d+424)|(m.MemSize.Load()-uint64(d+424+1)) >= 1<<48 {
		panic(oob{})
	}
	lS = int32(*(*uint8)(unsafe.Add(a, uint64(d+424))))
	*(*int64)(unsafe.Add(a, uint64(c)+336)) = 158644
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
	Fn1424(m, 158384, fR)
	a = m.M
	b = m.StepsLeft
	m.G0 = aV + fS
	if !guarded && uint64(d+428)|(m.MemSize.Load()-uint64(d+428+4)) >= 1<<48 {
		panic(oob{})
	}
	lT = *(*int32)(unsafe.Add(a, uint64(d+428)))
	*(*int32)(unsafe.Add(a, uint64(c)+328)) = lT
	*(*int64)(unsafe.Add(a, uint64(c)+320)) = 158654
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
	Fn1424(m, 158384, fT)
	a = m.M
	b = m.StepsLeft
	m.G0 = aW + fU
	bM = *(*int64)(unsafe.Add(a, uint64(d+352)))
	if bM == 11818176 {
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
	*(*int64)(unsafe.Add(a, uint64(c)+128)) = 160359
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
	Fn1424(m, 160374, fY)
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
	*(*int64)(unsafe.Add(a, uint64(c)+96)) = 160398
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
	Fn1424(m, 160374, f3)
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
	*(*int64)(unsafe.Add(a, uint64(c)+64)) = 160411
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
	Fn1424(m, 160374, f8)
	a = m.M
	b = m.StepsLeft
	m.G0 = aZ + f9
	if guarded && uint64(k+512) >= m.MaxMem || !guarded && uint64(k+512)|(m.MemSize.Load()-uint64(k+512+8)) >= 1<<48 {
		panic(oob{})
	}
	kh = *(*int64)(unsafe.Add(a, uint64(k+512)))
	*(*int64)(unsafe.Add(a, uint64(c)+56)) = kh
	*(*int64)(unsafe.Add(a, uint64(c)+48)) = 160432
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
	Fn1424(m, 158775, ga)
	a = m.M
	b = m.StepsLeft
	m.G0 = a0 + gb
	if !guarded && uint64(k+800)|(m.MemSize.Load()-uint64(k+800+8)) >= 1<<48 {
		panic(oob{})
	}
	kj = *(*int64)(unsafe.Add(a, uint64(k+800)))
	*(*int64)(unsafe.Add(a, uint64(c)+40)) = kj
	*(*int64)(unsafe.Add(a, uint64(c)+32)) = 160448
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
	Fn1424(m, 158775, gc)
	a = m.M
	b = m.StepsLeft
	m.G0 = a1 + gd
	if !guarded && uint64(k+816)|(m.MemSize.Load()-uint64(k+816+8)) >= 1<<48 {
		panic(oob{})
	}
	kl = *(*int64)(unsafe.Add(a, uint64(k+816)))
	*(*int64)(unsafe.Add(a, uint64(c)+24)) = kl
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = 160465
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
	Fn1424(m, 158775, ge)
	a = m.M
	b = m.StepsLeft
	m.G0 = a2 + cN
	kn = *(*int64)(unsafe.Add(a, uint64(k+808)))
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = kn
	*(*int64)(unsafe.Add(a, uint64(c))) = 160482
	ko = m.G0
	gf = 16
	a3 = ko - gf
	m.G0 = a3
	if guarded && uint64(a3) >= m.MaxMem || !guarded && uint64(a3)|(m.MemSize.Load()-uint64(a3+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a3)+8)) = c
	m.StepsLeft = b - 1
	Fn1424(m, 158775, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = a3 + gf
j:
	m.G0 = c + 1600
	kp = *(*int64)(unsafe.Add(a, uint64(bz)))
	if eg != kp+121648 {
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
	el = 11819120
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
	iS = Fn1371(m, eo)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	lw = Fn5413(m, u, cE, el, em)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1374(m, eo, iS)
	a = m.M
	b = m.StepsLeft
bn:
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+1456)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+1448)) = 11819120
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
	Fn1424(m, 158068, ep)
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
	lx = Fn5413(m, u, cE, el, em)
	a = m.M
	b = m.StepsLeft
	goto bn
bl:
	bC = u
	goto bm
bo:
	m.StepsLeft = b - 1
	Fn218(m, 11819112)
	a = m.M
	b = m.StepsLeft
	goto bp
g:
	m.StepsLeft = b - 1
	lC = Fn5413(m, v, cG, cF, er)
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
	Fn218(m, bJ)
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
	Fn1424(m, 158049, gh)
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
	Fn1424(m, 158681, gk)
	a = m.M
	b = m.StepsLeft
	m.G0 = a5 + gj
	if guarded && uint64(bQ+121168) >= m.MaxMem || !guarded && uint64(bQ+121168)|(m.MemSize.Load()-uint64(bQ+121168+4)) >= 1<<48 {
		panic(oob{})
	}
	ks = int64(*(*uint32)(unsafe.Add(a, uint64(bQ+121168))))
	*(*int64)(unsafe.Add(a, uint64(r)+8)) = ks
	*(*int64)(unsafe.Add(a, uint64(r))) = 158695
	kt = m.G0
	gl = 16
	a6 = kt - gl
	m.G0 = a6
	if guarded && uint64(a6) >= m.MaxMem || !guarded && uint64(a6)|(m.MemSize.Load()-uint64(a6+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a6)+8)) = r
	m.StepsLeft = b - 1
	Fn1424(m, 158497, r)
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
	if hi != 1131200 {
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
	kJ = *(*int64)(unsafe.Add(a, uint64(i+118928)))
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
	Fn1424(m, 161889, gH)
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
	cP = *(*int64)(unsafe.Add(a, uint64(i+119080)))
	cQ = *(*int64)(unsafe.Add(a, uint64(i+119072)))
	if guarded && uint64(f-1144+136) >= m.MaxMem || !guarded && uint64(f-1144+136)|(m.MemSize.Load()-uint64(f-1144+136+8)) >= 1<<48 {
		panic(oob{})
	}
	kR = *(*int64)(unsafe.Add(a, uint64(f-1144+136)))
	p = *(*int64)(unsafe.Add(a, uint64(i+119120)))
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
	gO = int64(*(*uint32)(unsafe.Add(a, uint64(i+119096))))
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
	kT = *(*int64)(unsafe.Add(a, uint64(i+119088)))
	cp = cP + cR
	cS = cR*(kS-kT) + cQ
l:
	kU = *(*int64)(unsafe.Add(a, uint64(i+119088)))
	cT = kR - kU
	cU = 63
	m.StepsLeft = b - 1
	Fn15935(m, s, cT, cT>>(uint(cU)%64), cp, cp>>(uint(cU)%64))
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
	Fn1424(m, 161986, g1)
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
	Fn1424(m, 162106, g3)
	a = m.M
	b = m.StepsLeft
	m.G0 = bl + g4
	k9 = 11819112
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
	ld = Fn1371(m, hd)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	mb = Fn5413(m, y, cX, cW, hb)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1374(m, hd, ld)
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
	if !guarded && uint64(158085+z)|(m.MemSize.Load()-uint64(158085+z+1)) >= 1<<48 {
		panic(oob{})
	}
	hS = int32(*(*uint8)(unsafe.Add(a, uint64(158085+z))))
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
	Fn1424(m, 162155, e)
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
	Fn1424(m, 158049, hf)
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
	if guarded && uint64(bT+162168) >= m.MaxMem || !guarded && uint64(bT+162168)|(m.MemSize.Load()-uint64(bT+162168+1)) >= 1<<48 {
		panic(oob{})
	}
	lY = int32(*(*uint8)(unsafe.Add(a, uint64(bT+162168))))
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
	Fn1424(m, 161898, gF)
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
	g5 = 11819120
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
	la = Fn1371(m, g8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	l6 = Fn5413(m, x, cV, g5, g6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1374(m, g8, la)
	a = m.M
	b = m.StepsLeft
cF:
	*(*int64)(unsafe.Add(a, uint64(e)+32)) = 11819120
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
	Fn1424(m, 162155, g9)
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
	l7 = Fn5413(m, x, cV, g5, g6)
	a = m.M
	b = m.StepsLeft
	goto cF
cD:
	bY = x
	goto cE
cG:
	m.StepsLeft = b - 1
	Fn218(m, 11819112)
	a = m.M
	b = m.StepsLeft
	goto cH
m:
	m.StepsLeft = b - 1
	mc = Fn5413(m, y, cX, cW, hb)
	a = m.M
	b = m.StepsLeft
	goto cn
cl:
	b0 = y
	goto cm
}
func Fn2096(m *base.Module, l0 int64, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bp, c, af, as, at, x, au, av, aw, y, e, o, Z, bq, ax, J int64
	var ay, az, br, aA, ag, p, K, aa, aB, z, aC, aD, aE, ah, d, f int64
	var L, g, ab, bs, q, aF, bt, ai, aG, aj, aH, s, N, aI, aJ, t int64
	var u, aK, O, bu, aL, aM, i, bv, aN, aO, j, bw, bx, ak, al, A int64
	var am, an, ao, P, aP, aQ, Q, R, aR, S, T, B, C, aS, D, U int64
	var by, bz, aT, aU, aV, V, W, aW, bA, ac, v, aX, w, aY, bB, bC int64
	var aZ, E, a0, h, a1, a2, X, bD, a3, r, F, a4, k, a5, a6, G int64
	var a7, H, a8, l, a9, ba, bE, n int64
	var ap, bF, bb, bG, bc, bd, ad, bH, bI, be, bJ, aq, bK, bL, bf, bg int32
	var bM, bh, bi, Y, bN, bj, bk, I, bl, ar, bm, bO, bP, bQ, bn, bR int32
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, bo, b3, b4, b5, b6 int32
	var ae int32
	_, _, _, _, _ = br, bA, bF, bJ, bO
	bp = m.G0
	c = bp - 48
	m.G0 = c
	af = l0 + 4224
	as = base.I64_extend_i32_u(l1 & 15)
	ap = 0
	at = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int64(-1) << (uint(at) % 64) & as
	if x != 0 {
		goto j
	}
	ad = ap
k:
	if ad != 0 {
		goto l
	}
m:
	ag = l0 + 4936
	p = l0 + 4864
	K = l0 + 8
	aa = l0 + 4848
	aB = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int64(-1) << (uint(aB) % 64) & as
	if z != 0 {
		goto o
	}
p:
	if guarded && uint64(l0+4520) >= m.MaxMem || !guarded && uint64(l0+4520)|(m.MemSize.Load()-uint64(l0+4520+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(l0+4520)))
	a1 = 0
	if guarded && uint64(h+8) >= m.MaxMem || !guarded && uint64(h+8)|(m.MemSize.Load()-uint64(h+8+8)) >= 1<<48 {
		panic(oob{})
	}
	a2 = *(*int64)(unsafe.Add(a, uint64(h+8)))
	if a2 == a1 {
		goto q
	}
	X = a2
r:
	if guarded && uint64(X+80) >= m.MaxMem || !guarded && uint64(X+80)|(m.MemSize.Load()-uint64(X+80+8)) >= 1<<48 {
		panic(oob{})
	}
	bD = *(*int64)(unsafe.Add(a, uint64(X+80)))
	a3 = bD + 104
	m.StepsLeft = b - 1
	Fn1345(m, a3)
	a = m.M
	b = m.StepsLeft
	r = a1
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto t
	}
	if h == r {
		goto e
	}
	m.StepsLeft = b - 1
	G = Fn15838(m, r+24)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		goto u
	}
	if guarded && uint64(r+8) >= m.MaxMem || !guarded && uint64(r+8)|(m.MemSize.Load()-uint64(r+8+8)) >= 1<<48 {
		panic(oob{})
	}
	bE = *(*int64)(unsafe.Add(a, uint64(r+8)))
	n = bE
b:
	if n == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5427(m, n)
	a = m.M
	b = m.StepsLeft
	r = n
	goto s
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return ae
j:
	bF = base.B2i32(x&3 == 0)
	if x&3 == 0 {
		goto v
	}
	au = x
w:
	if x&3 == 0 {
		goto x
	}
	av = 0
y:
	aw = au&1 | av
	y = aw ^ 1
	if guarded && uint64(y<<3+2154832) >= m.MaxMem || !guarded && uint64(y<<3+2154832)|(m.MemSize.Load()-uint64(y<<3+2154832+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, uint64(y<<3+2154832)))
	if guarded && uint64(e+176) >= m.MaxMem || !guarded && uint64(e+176)|(m.MemSize.Load()-uint64(e+176+8)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(a, uint64(e+176)))
	if e == 0 {
		goto z
	}
	if guarded && uint64(e+156) >= m.MaxMem || !guarded && uint64(e+156)|(m.MemSize.Load()-uint64(e+156+4)) >= 1<<48 {
		panic(oob{})
	}
	Z = int64(*(*int32)(unsafe.Add(a, uint64(e+156))))
	if guarded && uint64(o+Z<<3+4864) >= m.MaxMem || !guarded && uint64(o+Z<<3+4864)|(m.MemSize.Load()-uint64(o+Z<<3+4864+8)) >= 1<<48 {
		panic(oob{})
	}
	bq = *(*int64)(unsafe.Add(a, uint64(o+Z<<3+4864)))
	ax = bq
A:
	J = ax + 56
	if guarded && uint64(J) >= m.MaxMem || !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+8)) >= 1<<48 {
		panic(oob{})
	}
	ay = *(*int64)(unsafe.Add(a, uint64(J)))
	if ay == J {
		goto f
	}
	if ay == 40 {
		goto f
	}
	bb = -16
	if guarded && uint64(e+152) >= m.MaxMem || !guarded && uint64(e+152)|(m.MemSize.Load()-uint64(e+152+1)) >= 1<<48 {
		panic(oob{})
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint64(e+152))))
	if bG&2 == 0 {
		ae = bb
		goto c
	}
	az = 2154944
	if base.B2i32(l0 != az)&base.B2i32(o != az) != 0 {
		ae = bb
		goto c
	}
g:
	if o == 2154944 {
		goto B
	}
	bc = 0
C:
	bd = bc | ap
	if aw != 2 {
		ap = bd
		at = y + 1
		goto i
	}
	ad = bd
	goto k
v:
	au = int64(uint64(x) >> 2)
	goto w
x:
	av = 2
	goto y
f:
	if l0 == 2154944 {
		goto g
	}
	if o == 2154944 {
		goto g
	}
	ae = -16
	goto c
z:
	ax = o + 4224
	goto A
B:
	bc = int32(1) << (uint(base.I32_wrap_i64(y)) % 32)
	goto C
l:
	if !guarded && m.MemSize.Load() < uint64(_consts[16]) {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = ad
	br = 2154952
	bH = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = bH & (ad ^ -1)
	m.StepsLeft = b - 1
	bI = Fn2097(m, 2159168)
	a = m.M
	b = m.StepsLeft
	if bI != 0 {
		goto D
	}
E:
	be = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = be
	m.StepsLeft = b - 1
	Fn2098(m, 2159168, be)
	a = m.M
	b = m.StepsLeft
	goto m
D:
	aA = 0
	m.StepsLeft = b - 1
	Fn322(m, 190480, 1894, aA, aA)
	a = m.M
	b = m.StepsLeft
	goto E
o:
	bJ = base.B2i32(z&3 == 0)
	if z&3 == 0 {
		goto F
	}
	aC = z
G:
	if z&3 == 0 {
		goto H
	}
	aD = 0
I:
	aE = aC&1 | aD
	ah = aE ^ 1
	d = ah << 3
	if guarded && uint64(d+2154832) >= m.MaxMem || !guarded && uint64(d+2154832)|(m.MemSize.Load()-uint64(d+2154832+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(a, uint64(d+2154832)))
	L = f + 176
	if guarded && uint64(L) >= m.MaxMem || !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(a, uint64(L)))
	ab = g + 4224
	if f == 0 {
		goto J
	}
	if guarded && uint64(f+156) >= m.MaxMem || !guarded && uint64(f+156)|(m.MemSize.Load()-uint64(f+156+4)) >= 1<<48 {
		panic(oob{})
	}
	bs = int64(*(*int32)(unsafe.Add(a, uint64(f+156))))
	q = bs << 3
	if guarded && uint64(g+q+4864) >= m.MaxMem || !guarded && uint64(g+q+4864)|(m.MemSize.Load()-uint64(g+q+4864+8)) >= 1<<48 {
		panic(oob{})
	}
	aF = *(*int64)(unsafe.Add(a, uint64(g+q+4864)))
	if aF == 0 {
		goto K
	}
	if guarded && uint64(q+p) >= m.MaxMem || !guarded && uint64(q+p)|(m.MemSize.Load()-uint64(q+p+8)) >= 1<<48 {
		panic(oob{})
	}
	bt = *(*int64)(unsafe.Add(a, uint64(q+p)))
	ai = aF
	aG = bt
L:
	if aG == 0 {
		s = ai
		goto M
	}
	aj = ai
h:
	aH = 0
	m.StepsLeft = b - 1
	Fn322(m, 190480, 1906, aH, aH)
	a = m.M
	b = m.StepsLeft
	s = aj
M:
	aq = base.I32_wrap_i64(ah)
	if g != 2154944 {
		goto N
	}
O:
	if guarded && uint64(g+d+4864) >= m.MaxMem || !guarded && uint64(g+d+4864)|(m.MemSize.Load()-uint64(g+d+4864+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+d+4864))) = 0
	if guarded && uint64(d+p) >= m.MaxMem || !guarded && uint64(d+p)|(m.MemSize.Load()-uint64(d+p+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+p))) = s
	*(*int64)(unsafe.Add(a, uint64(L))) = l0
	aJ = 11965408
	bg = 0
	m.G2 = bg
	if !guarded && m.MemSize.Load() < uint64(_consts[19]) {
		panic(oob{})
	}
	bM = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if bM == bg {
		goto P
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[21]) {
		panic(oob{})
	}
	Y = *(*int32)(unsafe.Add(a, _consts[22]))
	if int32(uint32(Y)>>16) == Y&65535 {
		goto Q
	}
R:
	m.StepsLeft = b - 1
	Fn219(m, aJ)
	a = m.M
	b = m.StepsLeft
d:
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(s))) = af
	t = g + 4936
	u = f + 156
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+4)) >= 1<<48 {
		panic(oob{})
	}
	bj = *(*int32)(unsafe.Add(a, uint64(u)))
	aK = base.I64_extend_i32_s(bj)
	O = ag + aK<<4
	if guarded && uint64(O) >= m.MaxMem || !guarded && uint64(O)|(m.MemSize.Load()-uint64(O+8)) >= 1<<48 {
		panic(oob{})
	}
	bu = *(*int64)(unsafe.Add(a, uint64(O)))
	if bu != O {
		goto S
	}
	I = bj
	aM = aK
T:
	i = aM << 4
	if guarded && uint64(t+i) >= m.MaxMem || !guarded && uint64(t+i)|(m.MemSize.Load()-uint64(t+i+8)) >= 1<<48 {
		panic(oob{})
	}
	bv = *(*int64)(unsafe.Add(a, uint64(t+i)))
	aN = -128 - i
	aO = bv + aN
	j = aO + 128
	if j != t {
		goto U
	}
V:
	bA = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[23]) {
		panic(oob{})
	}
	bO = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[22]), 65535, base.Ui32(int32(1))))
	bP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if bP != 0 {
		goto W
	}
X:
	ac = m.G3
	if guarded && uint64(ac) >= m.MaxMem || !guarded && uint64(ac)|(m.MemSize.Load()-uint64(ac+4)) >= 1<<48 {
		panic(oob{})
	}
	bQ = *(*int32)(unsafe.Add(a, uint64(ac)))
	if bQ != 0 {
		goto Y
	}
	m.G2 = 1
Z:
	bn = int32(1) << (uint(aq) % 32)
	if guarded && uint64(K) >= m.MaxMem || !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+4)) >= 1<<48 {
		panic(oob{})
	}
	bR = *(*int32)(unsafe.Add(a, uint64(K)))
	*(*int32)(unsafe.Add(a, uint64(K))) = int32(int64(bn) | int64(bR))
	if l0 == 2154944 {
		goto aa
	}
	if !guarded && uint64(aa)|(m.MemSize.Load()-uint64(aa+4)) >= 1<<48 {
		panic(oob{})
	}
	bX = *(*int32)(unsafe.Add(a, uint64(aa)))
	*(*int32)(unsafe.Add(a, uint64(aa))) = int32(int64(bX) | int64(bn))
	if guarded && uint64(d+190592) >= m.MaxMem || !guarded && uint64(d+190592)|(m.MemSize.Load()-uint64(d+190592+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, uint64(d+190592)))
	bY = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if bY == 0 {
		goto ab
	}
ac:
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+4)) >= 1<<48 {
		panic(oob{})
	}
	bZ = *(*int32)(unsafe.Add(a, uint64(w)))
	if bZ != 1 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint64(w))) = 0
a:
	m.StepsLeft = b - 1
	bo = Fn2097(m, af)
	a = m.M
	b = m.StepsLeft
	if bo != 0 {
		goto ae
	}
af:
	if guarded && uint64(f+144) >= m.MaxMem || !guarded && uint64(f+144)|(m.MemSize.Load()-uint64(f+144+8)) >= 1<<48 {
		panic(oob{})
	}
	a0 = *(*int64)(unsafe.Add(a, uint64(f+144)))
	if a0 != 0 {
		goto ag
	}
ah:
	if aE != 2 {
		aB = ah + 1
		goto n
	}
	goto p
F:
	aC = int64(uint64(z) >> 2)
	goto G
H:
	aD = 2
	goto I
J:
	if ab != 0 {
		ai = ab
		aG = af
		goto L
	}
	aj = 0
	goto h
K:
	aj = 0
	goto h
N:
	N = g + 8
	if guarded && uint64(N) >= m.MaxMem || !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+4)) >= 1<<48 {
		panic(oob{})
	}
	bK = *(*int32)(unsafe.Add(a, uint64(N)))
	*(*int32)(unsafe.Add(a, uint64(N))) = bK & base.I32_rotl(int32(-2), aq)
	if !guarded && m.MemSize.Load() < uint64(_consts[16]) {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = int32(1) << (uint(aq) % 32)
	m.StepsLeft = b - 1
	bL = Fn2097(m, ab)
	a = m.M
	b = m.StepsLeft
	if bL != 0 {
		goto ai
	}
aj:
	bf = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = bf
	m.StepsLeft = b - 1
	Fn2098(m, ab, bf)
	a = m.M
	b = m.StepsLeft
	goto O
ai:
	aI = 0
	m.StepsLeft = b - 1
	Fn322(m, 190480, 1915, aI, aI)
	a = m.M
	b = m.StepsLeft
	goto aj
P:
	if !guarded && m.MemSize.Load() < uint64(_consts[21]) {
		panic(oob{})
	}
	bh = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[22])), base.Ui32(int32(65536))))
	bi = int32(uint32(bh) >> 16)
	if bi == bh&65535 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn217(m, aJ, bi)
	a = m.M
	b = m.StepsLeft
	goto d
Q:
	bN = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[22])), base.Ui32(Y), base.Ui32(Y+65536)))
	if bN == Y {
		goto d
	}
	goto R
S:
	aL = 0
	m.StepsLeft = b - 1
	Fn322(m, 190480, 1927, aL, aL)
	a = m.M
	b = m.StepsLeft
	bk = *(*int32)(unsafe.Add(a, uint64(u)))
	I = bk
	aM = base.I64_extend_i32_s(bk)
	goto T
U:
	if guarded && uint64(i+j) >= m.MaxMem || !guarded && uint64(i+j)|(m.MemSize.Load()-uint64(i+j+8)) >= 1<<48 {
		panic(oob{})
	}
	bw = *(*int64)(unsafe.Add(a, uint64(i+j)))
	if guarded && uint64(j+base.I64_extend_i32_s(I)<<4) >= m.MaxMem || !guarded && uint64(j+base.I64_extend_i32_s(I)<<4)|(m.MemSize.Load()-uint64(j+base.I64_extend_i32_s(I)<<4+8)) >= 1<<48 {
		panic(oob{})
	}
	bx = *(*int64)(unsafe.Add(a, uint64(j+base.I64_extend_i32_s(I)<<4)))
	ar = I
	al = aO
	am = bx
	ao = bw + aN
	bl = ar
	ak = al
	A = am
	an = ao
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = 8
	aP = base.I64_extend_i32_s(bl) << 4
	aQ = ak + aP
	Q = aQ + 136
	if guarded && uint64(Q) >= m.MaxMem || !guarded && uint64(Q)|(m.MemSize.Load()-uint64(Q+8)) >= 1<<48 {
		panic(oob{})
	}
	R = *(*int64)(unsafe.Add(a, uint64(Q)))
	if guarded && uint64(A+P) >= m.MaxMem || !guarded && uint64(A+P)|(m.MemSize.Load()-uint64(A+P+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(A+P))) = R
	if guarded && uint64(R) >= m.MaxMem || !guarded && uint64(R)|(m.MemSize.Load()-uint64(R+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(R))) = A
	aR = aP + ag
	S = aR + P
	if guarded && uint64(S) >= m.MaxMem || !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+8)) >= 1<<48 {
		panic(oob{})
	}
	T = *(*int64)(unsafe.Add(a, uint64(S)))
	B = aQ + 128
	*(*int64)(unsafe.Add(a, uint64(S))) = B
	*(*int64)(unsafe.Add(a, uint64(Q))) = T
	if guarded && uint64(B) >= m.MaxMem || !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(B))) = aR
	if guarded && uint64(T) >= m.MaxMem || !guarded && uint64(T)|(m.MemSize.Load()-uint64(T+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(T))) = B
	C = ak + 112
	if guarded && uint64(C) >= m.MaxMem || !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+8)) >= 1<<48 {
		panic(oob{})
	}
	aS = *(*int64)(unsafe.Add(a, uint64(C)))
	if aS != C {
		goto al
	}
am:
	aV = 128
	V = an + aV
	bm = *(*int32)(unsafe.Add(a, uint64(u)))
	W = base.I64_extend_i32_s(bm) << 4
	if guarded && uint64(V+W) >= m.MaxMem || !guarded && uint64(V+W)|(m.MemSize.Load()-uint64(V+W+8)) >= 1<<48 {
		panic(oob{})
	}
	aW = *(*int64)(unsafe.Add(a, uint64(V+W)))
	if V != t {
		ar = bm
		al = an
		am = aW
		ao = aW - W - aV
		bl = ar
		ak = al
		A = am
		an = ao
		goto ak
	}
	goto V
al:
	D = aS
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = D + -64
	if guarded && uint64(U) >= m.MaxMem || !guarded && uint64(U)|(m.MemSize.Load()-uint64(U+8)) >= 1<<48 {
		panic(oob{})
	}
	by = *(*int64)(unsafe.Add(a, uint64(U)))
	bz = int64(*(*int32)(unsafe.Add(a, uint64(u))))
	aT = bz << 4
	if by == t+aT {
		goto ao
	}
ap:
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+8)) >= 1<<48 {
		panic(oob{})
	}
	aU = *(*int64)(unsafe.Add(a, uint64(D)))
	if aU != C {
		D = aU
		goto an
	}
	goto am
ao:
	*(*int64)(unsafe.Add(a, uint64(U))) = aT + ag
	goto ap
W:
	m.StepsLeft = b - 1
	Fn218(m, 11965408)
	a = m.M
	b = m.StepsLeft
	goto X
Y:
	m.StepsLeft = b - 1
	Fn163(m)
	a = m.M
	b = m.StepsLeft
	goto Z
aa:
	if guarded && uint64(d+190592) >= m.MaxMem || !guarded && uint64(d+190592)|(m.MemSize.Load()-uint64(d+190592+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, uint64(d+190592)))
	bS = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if bS == 0 {
		goto aq
	}
ar:
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+4)) >= 1<<48 {
		panic(oob{})
	}
	bT = *(*int32)(unsafe.Add(a, uint64(v)))
	if bT != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint64(v))) = 1
	goto a
aq:
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+24)) = v
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = 191200
	m.StepsLeft = b - 1
	Fn322(m, 191112, 309, 191139, c+16)
	a = m.M
	b = m.StepsLeft
	goto ar
as:
	bU = *(*int32)(unsafe.Add(a, uint64(v)))
	if bU == 1 {
		goto a
	}
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if bV != 0 {
		goto a
	}
	bW = 1
	*(*uint8)(unsafe.Add(a, _consts[25])) = uint8(bW)
	aX = 0
	m.StepsLeft = b - 1
	Fn322(m, 191112, 312, aX, aX)
	a = m.M
	b = m.StepsLeft
	goto a
ab:
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+40)) = w
	*(*int64)(unsafe.Add(a, uint64(c)+32)) = 191218
	m.StepsLeft = b - 1
	Fn322(m, 191112, 320, 191139, c+32)
	a = m.M
	b = m.StepsLeft
	goto ac
ad:
	b0 = *(*int32)(unsafe.Add(a, uint64(w)))
	if b0 == 0 {
		goto a
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if b1 != 0 {
		goto a
	}
	b2 = 1
	*(*uint8)(unsafe.Add(a, _consts[26])) = uint8(b2)
	aY = 0
	m.StepsLeft = b - 1
	Fn322(m, 191112, 323, aY, aY)
	a = m.M
	b = m.StepsLeft
	goto a
ae:
	bB = *(*int64)(unsafe.Add(a, uint64(f+160)))
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+8)) = bo
	*(*int64)(unsafe.Add(a, uint64(c))) = bB
	bC = m.G0
	aZ = 16
	E = bC - aZ
	m.G0 = E
	if guarded && uint64(E) >= m.MaxMem || !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(E)+8)) = c
	m.StepsLeft = b - 1
	Fn1424(m, 190624, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = E + aZ
	goto af
ag:
	m.StepsLeft = b - 1
	m.T0[a0].(func(*base.Module, int64))(m, s)
	a = m.M
	b = m.StepsLeft
	goto ah
at:
	ae = 0
	goto c
q:
	X = h
	goto r
au:
	m.StepsLeft = b - 1
	Fn1351(m, a3)
	a = m.M
	b = m.StepsLeft
	goto at
e:
	goto au
t:
	if !guarded && uint64(h+60)|(m.MemSize.Load()-uint64(h+60+2)) >= 1<<48 {
		panic(oob{})
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint64(h+60))))
	if b3&15 != 1 {
		n = h
		goto b
	}
	F = h
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(F+72) >= m.MaxMem || !guarded && uint64(F+72)|(m.MemSize.Load()-uint64(F+72+8)) >= 1<<48 {
		panic(oob{})
	}
	a4 = *(*int64)(unsafe.Add(a, uint64(F+72)))
	if a4 == 0 {
		n = F
		goto b
	}
	k = a4
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(k+16) >= m.MaxMem || !guarded && uint64(k+16)|(m.MemSize.Load()-uint64(k+16+8)) >= 1<<48 {
		panic(oob{})
	}
	a5 = *(*int64)(unsafe.Add(a, uint64(k+16)))
	if a5 != 0 {
		k = a5
		goto aw
	}
	a6 = k - 24
	if !guarded && uint64(k+36)|(m.MemSize.Load()-uint64(k+36+2)) >= 1<<48 {
		panic(oob{})
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint64(k+36))))
	if b4&15 == 1 {
		F = a6
		goto av
	}
	n = a6
	goto b
u:
	a7 = G - 24
	if guarded && uint64(G+36) >= m.MaxMem || !guarded && uint64(G+36)|(m.MemSize.Load()-uint64(G+36+2)) >= 1<<48 {
		panic(oob{})
	}
	b5 = int32(*(*uint16)(unsafe.Add(a, uint64(G+36))))
	if b5&15 != 1 {
		n = a7
		goto b
	}
	H = a7
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(H+72) >= m.MaxMem || !guarded && uint64(H+72)|(m.MemSize.Load()-uint64(H+72+8)) >= 1<<48 {
		panic(oob{})
	}
	a8 = *(*int64)(unsafe.Add(a, uint64(H+72)))
	if a8 == 0 {
		n = H
		goto b
	}
	l = a8
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(l+16) >= m.MaxMem || !guarded && uint64(l+16)|(m.MemSize.Load()-uint64(l+16+8)) >= 1<<48 {
		panic(oob{})
	}
	a9 = *(*int64)(unsafe.Add(a, uint64(l+16)))
	if a9 != 0 {
		l = a9
		goto ay
	}
	ba = l - 24
	if !guarded && uint64(l+36)|(m.MemSize.Load()-uint64(l+36+2)) >= 1<<48 {
		panic(oob{})
	}
	b6 = int32(*(*uint16)(unsafe.Add(a, uint64(l+36))))
	if b6&15 == 1 {
		H = ba
		goto ax
	}
	n = ba
	goto b
}
func Fn3414(m *base.Module, l0 int64) int64 {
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
	mt = Fn7521(m, nH, 1672448, 21, ms)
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
	*(*int64)(unsafe.Add(a, uint64(p+cF))) = 251918
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(p)+8)) = 3103
	*(*int64)(unsafe.Add(a, uint64(p))) = 251799
	sr = m.G0
	cG = sr - cF
	m.G0 = cG
	if guarded && uint64(cG) >= m.MaxMem || !guarded && uint64(cG)|(m.MemSize.Load()-uint64(cG+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cG)+8)) = p
	m.StepsLeft = b - 1
	Fn1424(m, 251813, p)
	a = m.M
	b = m.StepsLeft
	m.G0 = cG + cF
	m.StepsLeft = b - 1
	Fn319(m, 251858, 0)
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
	if !guarded && m.MemSize.Load() < uint64(_consts[27]) {
		panic(oob{})
	}
	nJ = *(*int64)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	x = Fn3251(m, nJ, 3264)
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
	nK = Fn8478(m, i2, i0, 168)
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
	mu = Fn3881(m, x, i0)
	a = m.M
	b = m.StepsLeft
	if 0 <= mu {
		goto C
	}
	iD = mu
D:
	nL = *(*int64)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	Fn3274(m, nL, x)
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
	mv = Fn3675(m, q, q+24)
	a = m.M
	b = m.StepsLeft
	if mv != 0 {
		goto aU
	}
	m.StepsLeft = b - 1
	nN = Fn3941(m, -100, ag, q+24)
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
	Fn1364(m, 11974924)
	a = m.M
	b = m.StepsLeft
	nO = 2176384
	if !guarded && m.MemSize.Load() < uint64(_consts[29]) {
		panic(oob{})
	}
	i6 = *(*int64)(unsafe.Add(a, _consts[30]))
	if i6 != nO {
		goto aX
	}
aY:
	nQ = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[31]) {
		panic(oob{})
	}
	st = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[32]), 65535, base.Ui32(int32(1))))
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
	vr = Fn3682(m, d7, 0)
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
	sq = *(*int64)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	Fn3274(m, sq, A)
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
	sx = Fn7524(m, nS, nT)
	a = m.M
	b = m.StepsLeft
	if sx == 0 {
		goto a7
	}
	rD = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[31]) {
		panic(oob{})
	}
	uA = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[32]), 65535, base.Ui32(int32(1))))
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
	if i8 != 2176384 {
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
	Fn218(m, 11974924)
	a = m.M
	b = m.StepsLeft
	goto a0
a6:
	nR = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[31]) {
		panic(oob{})
	}
	sv = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[32]), 65535, base.Ui32(int32(1))))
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
	Fn218(m, 11974924)
	a = m.M
	b = m.StepsLeft
	goto be
bf:
	ln = 0
	m.StepsLeft = b - 1
	Fn8285(m, w, ln)
	a = m.M
	b = m.StepsLeft
	uC = *(*int32)(unsafe.Add(a, _consts[33]))
	if uC != 0 {
		goto bg
	}
	uE = *(*int32)(unsafe.Add(a, _consts[34]))
	if uE != 0 {
		goto bh
	}
	lo = ln
bi:
	ip = *(*int64)(unsafe.Add(a, _consts[35]))
	if ip&3 != 0 {
		fM = ip
		goto n
	}
	rF = 2150792
	lp = 1
	*(*int64)(unsafe.Add(a, _consts[35])) = ip | lp
	iq = *(*int64)(unsafe.Add(a, _consts[35]))
	if iq&3 == lp {
		fM = iq
		goto n
	}
	uF = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if uF != 0 {
		fM = iq
		goto n
	}
	uG = 1
	*(*uint8)(unsafe.Add(a, _consts[36])) = uint8(uG)
	lq = 0
	m.StepsLeft = b - 1
	Fn322(m, 178838, 107, lq, lq)
	a = m.M
	b = m.StepsLeft
	rG = *(*int64)(unsafe.Add(a, _consts[35]))
	fM = rG
n:
	*(*int64)(unsafe.Add(a, _consts[37])) = fM
	uH = *(*int32)(unsafe.Add(a, _consts[34]))
	if uH != 0 {
		goto bj
	}
bk:
	m.StepsLeft = b - 1
	Fn1597(m, 2150800)
	a = m.M
	b = m.StepsLeft
	nA = m.G2
	m.G2 = 0
	uI = *(*int32)(unsafe.Add(a, _consts[38]))
	if uint32(uI) < 2 {
		goto F
	}
	uJ = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if uJ != 0 {
		goto F
	}
	uK = 1
	*(*uint8)(unsafe.Add(a, _consts[39])) = uint8(uK)
	lr = 0
	m.StepsLeft = b - 1
	Fn322(m, 176481, 3453, lr, lr)
	a = m.M
	b = m.StepsLeft
F:
	rH = 2150720
	rI = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, _consts[40])) = rI + 4
	fN = m.G1
	if guarded && uint64(fN+12) >= m.MaxMem || !guarded && uint64(fN+12)|(m.MemSize.Load()-uint64(fN+12+4)) >= 1<<48 {
		panic(oob{})
	}
	fO = int64(*(*uint32)(unsafe.Add(a, uint64(fN+12))))
	if guarded && uint64(fO<<3+11969776) >= m.MaxMem || !guarded && uint64(fO<<3+11969776)|(m.MemSize.Load()-uint64(fO<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	fP = *(*int64)(unsafe.Add(a, uint64(fO<<3+11969776)))
	if guarded && uint64(fP+122272) >= m.MaxMem || !guarded && uint64(fP+122272)|(m.MemSize.Load()-uint64(fP+122272+8)) >= 1<<48 {
		panic(oob{})
	}
	ls = *(*int64)(unsafe.Add(a, uint64(fP+122272)))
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
	Fn163(m)
	a = m.M
	b = m.StepsLeft
o:
	m.StepsLeft = b - 1
	rJ = Fn1205(m, s+152, 9223372036854775807, 2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	uM = Fn589(m, s+192, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	uN = Fn589(m, s+224, 0)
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
	rK = int64(*(*uint16)(unsafe.Add(a, _consts[41])))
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
	r1 = 11975216
	lT = 0
	r2 = m.G1
	if !guarded && m.MemSize.Load() < uint64(_consts[42]) {
		panic(oob{})
	}
	r3 = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[43])), base.Ui64(lT), base.Ui64(r2)))
	if r3 != lT {
		goto bu
	}
bv:
	m.StepsLeft = b - 1
	Fn1364(m, 11974924)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1364(m, ci)
	a = m.M
	b = m.StepsLeft
	nD = *(*int32)(unsafe.Add(a, _consts[44]))
	if nD != 0 {
		goto bw
	}
bx:
	m.StepsLeft = b - 1
	Fn1364(m, 1097792)
	a = m.M
	b = m.StepsLeft
	r5 = 2174896
	lV = *(*int64)(unsafe.Add(a, _consts[45]))
	if lV != r5 {
		goto by
	}
bz:
	r6 = 0
	uZ = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[46]), 65535, base.Ui32(int32(1))))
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
	u3 = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[32]), 65535, base.Ui32(int32(1))))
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
	d1 = lZ<<3 + 11975488
	if guarded && uint64(d1) >= m.MaxMem || !guarded && uint64(d1)|(m.MemSize.Load()-uint64(d1+8)) >= 1<<48 {
		panic(oob{})
	}
	f1 = *(*int64)(unsafe.Add(a, uint64(d1)))
	if f1 != lY {
		goto bF
	}
bG:
	sb = 11975216
	sc = 0
	l4 = m.G1
	sd = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[43])), base.Ui64(l4), base.Ui64(sc)))
	if sd != l4 {
		goto bH
	}
bI:
	l5 = s + 112
	se = *(*int64)(unsafe.Add(a, uint64(l5)))
	m.StepsLeft = b - 1
	Fn3244(m, se)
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
	sn = Fn1346(m, bD, 2)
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
	vm = Fn3682(m, r7, mk)
	a = m.M
	b = m.StepsLeft
	sp = 11974924
	m.StepsLeft = b - 1
	Fn1364(m, sp)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(U)|(m.MemSize.Load()-uint64(U+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(U))) = mk
	vn = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[32]), 65535, base.Ui32(int32(1))))
	vo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if vo != 0 {
		goto bP
	}
bQ:
	ml = 0
	iX = 1
	vp = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[47])), base.Ui32(iX)))
	m.StepsLeft = b - 1
	vq = Fn1226(m, 2176400, iX, iX, ml)
	a = m.M
	b = m.StepsLeft
	d6 = ch
	d7 = cj
	d8 = ck
	d9 = ml
	goto h
a7:
	i9 = 11968832
	nU = int64(*(*uint32)(unsafe.Add(a, uint64(bi))))
	ja = 0 - nU
	sy = *(*int32)(unsafe.Add(a, _consts[48]))
	mw = 0
	mx = m.G2
	m.G2 = mw
	nV = m.G1
	bI = nV + 12
	if guarded && uint64(bI) >= m.MaxMem || !guarded && uint64(bI)|(m.MemSize.Load()-uint64(bI+4)) >= 1<<48 {
		panic(oob{})
	}
	el = int64(*(*uint32)(unsafe.Add(a, uint64(bI))))
	if guarded && uint64(el<<3+11969776) >= m.MaxMem || !guarded && uint64(el<<3+11969776)|(m.MemSize.Load()-uint64(el<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	em = *(*int64)(unsafe.Add(a, uint64(el<<3+11969776)))
	nW = 11968848
	if !guarded && m.MemSize.Load() < uint64(_consts[49]) {
		panic(oob{})
	}
	en = *(*int64)(unsafe.Add(a, _consts[50]))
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
	if guarded && uint64(ep<<3+11969776) >= m.MaxMem || !guarded && uint64(ep<<3+11969776)|(m.MemSize.Load()-uint64(ep<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	n2 = *(*int64)(unsafe.Add(a, uint64(ep<<3+11969776)))
	n3 = *(*int64)(unsafe.Add(a, _consts[50]))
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
	Fn163(m)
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
	Fn163(m)
	a = m.M
	b = m.StepsLeft
bS:
	bj = n + 184
	m.StepsLeft = b - 1
	Fn1364(m, bj)
	a = m.M
	b = m.StepsLeft
	Y = n - 56
	m.StepsLeft = b - 1
	Fn1364(m, 11975196)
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
	Fn15821(m, Y+328, 2176368)
	a = m.M
	b = m.StepsLeft
	n6 = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[51]) {
		panic(oob{})
	}
	sF = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[52]), 65535, base.Ui32(int32(1))))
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
	oa = int64(base.AtomicRmwSubU64((*uint64)(unsafe.Add(a, _consts[53])), base.Ui64(n9)))
	ob = 11975176
	oc = *(*int64)(unsafe.Add(a, _consts[54]))
	od = int64(*(*uint32)(unsafe.Add(a, uint64(bi))))
	*(*int64)(unsafe.Add(a, _consts[54])) = oc - od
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
	sJ = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[32]), 65535, base.Ui32(int32(1))))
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
	*(*int64)(unsafe.Add(a, uint64(C+bM))) = 251935
	if guarded && uint64(C) >= m.MaxMem || !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(C)+8)) = 3039
	*(*int64)(unsafe.Add(a, uint64(C))) = 251799
	oi = m.G0
	bN = oi - bM
	m.G0 = bN
	if guarded && uint64(bN) >= m.MaxMem || !guarded && uint64(bN)|(m.MemSize.Load()-uint64(bN+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bN)+8)) = C
	m.StepsLeft = b - 1
	Fn1424(m, 251813, C)
	a = m.M
	b = m.StepsLeft
	m.G0 = bN + bM
	m.StepsLeft = b - 1
	Fn319(m, 251858, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	m.StepsLeft = b - 1
	Fn1364(m, i9)
	a = m.M
	b = m.StepsLeft
	nX = 11968840
	nY = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, _consts[55])) = nY + f9
	eo = int64(*(*uint32)(unsafe.Add(a, uint64(bI))))
	if guarded && uint64(eo<<3+11969776) >= m.MaxMem || !guarded && uint64(eo<<3+11969776)|(m.MemSize.Load()-uint64(eo<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	nZ = *(*int64)(unsafe.Add(a, uint64(eo<<3+11969776)))
	n0 = *(*int64)(unsafe.Add(a, _consts[50]))
	cM = nZ + n0
	if guarded && uint64(cM) >= m.MaxMem || !guarded && uint64(cM)|(m.MemSize.Load()-uint64(cM+4)) >= 1<<48 {
		panic(oob{})
	}
	sz = *(*int32)(unsafe.Add(a, uint64(cM)))
	*(*int32)(unsafe.Add(a, uint64(cM))) = sz - my
	n1 = 0
	sA = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[56]), 65535, base.Ui32(int32(1))))
	sB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if sB != 0 {
		goto b2
	}
b3:
	goto K
b2:
	m.StepsLeft = b - 1
	Fn218(m, i9)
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
	Fn218(m, 11975196)
	a = m.M
	b = m.StepsLeft
	goto bU
bV:
	if !guarded && uint64(aC+24)|(m.MemSize.Load()-uint64(aC+24+8)) >= 1<<48 {
		panic(oob{})
	}
	bJ = *(*int64)(unsafe.Add(a, uint64(aC+24)))
	if 2176384 == bJ {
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
	Fn218(m, bj)
	a = m.M
	b = m.StepsLeft
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn218(m, 11974924)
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
	if guarded && uint64(cU<<3+11974944) >= m.MaxMem || !guarded && uint64(cU<<3+11974944)|(m.MemSize.Load()-uint64(cU<<3+11974944+8)) >= 1<<48 {
		panic(oob{})
	}
	gb = *(*int64)(unsafe.Add(a, uint64(cU<<3+11974944)))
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
	om = 2173584
	on = *(*int64)(unsafe.Add(a, _consts[57]))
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
	s9 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[58])), base.Ui32(int32(1))))
	m.StepsLeft = b - 1
	Fn1364(m, 1097792)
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
	O = 2174720
	y = eQ
	aJ = eR
	aK = eS
	c6 = 2174896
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
	t8 = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[46]), 65535, base.Ui32(int32(1))))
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
	if guarded && uint64(int64(uint64(cc)>>55)&504+11974944) >= m.MaxMem || !guarded && uint64(int64(uint64(cc)>>55)&504+11974944)|(m.MemSize.Load()-uint64(int64(uint64(cc)>>55)&504+11974944+8)) >= 1<<48 {
		panic(oob{})
	}
	fE = *(*int64)(unsafe.Add(a, uint64(int64(uint64(cc)>>55)&504+11974944)))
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
	qT = *(*int64)(unsafe.Add(a, _consts[59]))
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
	qU = *(*int64)(unsafe.Add(a, _consts[59]))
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
	Fn2595(m, dB)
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
	uh = Fn2479(m, d, nr, 2, nr)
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
	if guarded && uint64(int64(uint64(ad)>>55)&504+11974944) >= m.MaxMem || !guarded && uint64(int64(uint64(ad)>>55)&504+11974944)|(m.MemSize.Load()-uint64(int64(uint64(ad)>>55)&504+11974944+8)) >= 1<<48 {
		panic(oob{})
	}
	fF = *(*int64)(unsafe.Add(a, uint64(int64(uint64(ad)>>55)&504+11974944)))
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
	if guarded && uint64(int64(uint64(cg)>>55)&504+11974944) >= m.MaxMem || !guarded && uint64(int64(uint64(cg)>>55)&504+11974944)|(m.MemSize.Load()-uint64(int64(uint64(cg)>>55)&504+11974944+8)) >= 1<<48 {
		panic(oob{})
	}
	fI = *(*int64)(unsafe.Add(a, uint64(int64(uint64(cg)>>55)&504+11974944)))
	if guarded && uint64(fI+80) >= m.MaxMem || !guarded && uint64(fI+80)|(m.MemSize.Load()-uint64(fI+80+8)) >= 1<<48 {
		panic(oob{})
	}
	q5 = *(*int64)(unsafe.Add(a, uint64(fI+80)))
	bw = q5 + int64(uint64(cg)>>8)&1125899906842623*48
	m.StepsLeft = b - 1
	Fn1364(m, bw)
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
	Fn2782(m, 2269760, 19, la)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3486(m, d, 41, base.I32_wrap_i64(la))
	a = m.M
	b = m.StepsLeft
	q8 = 0
	m.StepsLeft = b - 1
	Fn3382(m, bw, d, cg, q8)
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
	Fn2596(m, d, T+8, T)
	a = m.M
	b = m.StepsLeft
	lc = *(*int64)(unsafe.Add(a, uint64(T)+8))
	if lc != io {
		goto cL
	}
cM:
	uq = *(*int32)(unsafe.Add(a, _consts[60]))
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
	Fn3165(m, d, nw)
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
	rp = 11974924
	m.StepsLeft = b - 1
	Fn1364(m, rp)
	a = m.M
	b = m.StepsLeft
	dG = w + 240
	m.StepsLeft = b - 1
	Fn1364(m, dG)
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
	rs = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, _consts[53])), base.Ui64(rr)))
	rt = 11975176
	ru = *(*int64)(unsafe.Add(a, _consts[54]))
	rv = int64(*(*uint32)(unsafe.Add(a, uint64(dH))))
	*(*int64)(unsafe.Add(a, _consts[54])) = ru + rv
	iT = *(*int32)(unsafe.Add(a, _consts[32]))
	if guarded && uint64(ae) >= m.MaxMem || !guarded && uint64(ae)|(m.MemSize.Load()-uint64(ae+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(ae)+28)) = iT
	if iT&65535 != int32(uint32(iT)>>16) {
		goto cR
	}
	*(*int64)(unsafe.Add(a, uint64(ae+16))) = 251955
	*(*int32)(unsafe.Add(a, uint64(ae)+8)) = 2998
	*(*int64)(unsafe.Add(a, uint64(ae))) = 251799
	m.StepsLeft = b - 1
	Fn1400(m, 251813, ae)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn319(m, 251858, 0)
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
	Fn1364(m, bL)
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
	Fn218(m, bL)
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
	Fn1364(m, 11968740)
	a = m.M
	b = m.StepsLeft
	oo = 2173584
	jg = *(*int64)(unsafe.Add(a, _consts[57]))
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
	sS = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[61]), 65535, base.Ui32(mC)))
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
	jj = Fn15918(m, f+504, -1)
	a = m.M
	b = m.StepsLeft
	if jj != cY {
		goto c6
	}
c7:
	cH = 0
l:
	m.StepsLeft = b - 1
	Fn161(m)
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
	Fn942(m, 1)
	a = m.M
	b = m.StepsLeft
	oS = *(*int64)(unsafe.Add(a, uint64(ak)))
	if oS&16 != 0 {
		goto c8
	}
c9:
	m.StepsLeft = b - 1
	Fn1364(m, 11968740)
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
	if gz != 2173584 {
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
	s7 = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[61]), 65535, base.Ui32(int32(1))))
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
	Fn218(m, 11968740)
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
	mH = Fn2675(m, j - -64, oE, f+504, 2, sY, js, js)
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
	Fn161(m)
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
	Fn942(m, 1)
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
	Fn1629(m)
	a = m.M
	b = m.StepsLeft
	goto dr
b:
	m.StepsLeft = b - 1
	oC = Fn15918(m, f+504, -1)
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
	gw = jt + 1116800
	m.StepsLeft = b - 1
	oI = Fn1365(m, gw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1238(m, gw, aj)
	a = m.M
	b = m.StepsLeft
	c1 = jt + 1116808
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
	Fn1368(m, gw, oI)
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
	Fn2596(m, r, N+8, N)
	a = m.M
	b = m.StepsLeft
	ju = *(*int64)(unsafe.Add(a, uint64(N)+8))
	if ju != gx {
		goto dz
	}
dA:
	s1 = *(*int32)(unsafe.Add(a, _consts[60]))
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
	Fn3165(m, r, mJ)
	a = m.M
	b = m.StepsLeft
	m.G0 = N + 16
	goto dv
dz:
	oM = *(*int64)(unsafe.Add(a, uint64(N)))
	m.StepsLeft = b - 1
	Fn1368(m, ju+80, oM)
	a = m.M
	b = m.StepsLeft
	goto dA
dB:
	m.StepsLeft = b - 1
	Fn3541(m, r)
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
	Fn1629(m)
	a = m.M
	b = m.StepsLeft
	goto c9
da:
	m.StepsLeft = b - 1
	Fn1231(m, bO)
	a = m.M
	b = m.StepsLeft
	goto db
dd:
	oT = 2173584
	jw = *(*int64)(unsafe.Add(a, _consts[57]))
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
	Fn218(m, 11968740)
	a = m.M
	b = m.StepsLeft
	goto dh
ca:
	aX = eP
	at = 2174720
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
	if E == 2174896 {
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
	tc = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[46]), 65535, base.Ui32(int32(1))))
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
	tf = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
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
	o6 = Fn1341(m, aa, gV, 2)
	a = m.M
	b = m.StepsLeft
dS:
	if guarded && uint64(E+816) >= m.MaxMem || !guarded && uint64(E+816)|(m.MemSize.Load()-uint64(E+816+8)) >= 1<<48 {
		panic(oob{})
	}
	o7 = *(*int64)(unsafe.Add(a, uint64(E+816)))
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
	jR = Fn15808(m, y, -1)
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
	Fn161(m)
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
	Fn942(m, 1)
	a = m.M
	b = m.StepsLeft
	qG = *(*int64)(unsafe.Add(a, uint64(ar)))
	if qG&16 != 0 {
		goto dW
	}
dX:
	m.StepsLeft = b - 1
	kN = Fn15808(m, fB, -1)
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
	Fn161(m)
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
	Fn942(m, 1)
	a = m.M
	b = m.StepsLeft
	qJ = *(*int64)(unsafe.Add(a, uint64(as)))
	if qJ&16 != 0 {
		goto d0
	}
d1:
	m.StepsLeft = b - 1
	Fn1364(m, 1097792)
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
	Fn218(m, 1097792)
	a = m.M
	b = m.StepsLeft
	goto dL
dM:
	m.StepsLeft = b - 1
	Fn279(m, O)
	a = m.M
	b = m.StepsLeft
	goto dN
dO:
	tg = 1
	*(*uint8)(unsafe.Add(a, _consts[62])) = uint8(tg)
	jP = 0
	m.StepsLeft = b - 1
	Fn322(m, 164375, 253, jP, jP)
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
	Fn161(m)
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
	Fn942(m, 1)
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
	*(*int64)(unsafe.Add(a, uint64(u))) = 241994
	m.StepsLeft = b - 1
	Fn1400(m, 242015, u)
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
	Fn1629(m)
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
	if guarded && uint64(int64(uint64(k)>>55)&504+11974944) >= m.MaxMem || !guarded && uint64(int64(uint64(k)>>55)&504+11974944)|(m.MemSize.Load()-uint64(int64(uint64(k)>>55)&504+11974944+8)) >= 1<<48 {
		panic(oob{})
	}
	e6 = *(*int64)(unsafe.Add(a, uint64(int64(uint64(k)>>55)&504+11974944)))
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
	pr = *(*int64)(unsafe.Add(a, _consts[59]))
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
	ps = *(*int64)(unsafe.Add(a, _consts[59]))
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
	Fn2595(m, df)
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
	kh = Fn3391(m, k, g+88)
	a = m.M
	b = m.StepsLeft
	if kh != P {
		c = kh
		goto aj
	}
	e7 = 0
	if guarded && uint64(dc<<3+11974944) >= m.MaxMem || !guarded && uint64(dc<<3+11974944)|(m.MemSize.Load()-uint64(dc<<3+11974944+8)) >= 1<<48 {
		panic(oob{})
	}
	e8 = *(*int64)(unsafe.Add(a, uint64(dc<<3+11974944)))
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
	*(*int64)(unsafe.Add(a, uint64(I))) = 241994
	m.StepsLeft = b - 1
	Fn1400(m, 242041, I)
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
	tm = Fn2479(m, c, mT, 2, mT)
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
	pJ = *(*int64)(unsafe.Add(a, _consts[59]))
	bs = pJ + int64(uint64(bW)>>4)&1125899906842560 + 40
	m.StepsLeft = b - 1
	Fn1364(m, bs)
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
	if guarded && uint64(int64(uint64(ac)>>55)&504+11974944) >= m.MaxMem || !guarded && uint64(int64(uint64(ac)>>55)&504+11974944)|(m.MemSize.Load()-uint64(int64(uint64(ac)>>55)&504+11974944+8)) >= 1<<48 {
		panic(oob{})
	}
	fx = *(*int64)(unsafe.Add(a, uint64(int64(uint64(ac)>>55)&504+11974944)))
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
	if guarded && uint64(int64(uint64(b9)>>55)&504+11974944) >= m.MaxMem || !guarded && uint64(int64(uint64(b9)>>55)&504+11974944)|(m.MemSize.Load()-uint64(int64(uint64(b9)>>55)&504+11974944+8)) >= 1<<48 {
		panic(oob{})
	}
	fA = *(*int64)(unsafe.Add(a, uint64(int64(uint64(b9)>>55)&504+11974944)))
	if guarded && uint64(fA+80) >= m.MaxMem || !guarded && uint64(fA+80)|(m.MemSize.Load()-uint64(fA+80+8)) >= 1<<48 {
		panic(oob{})
	}
	qq = *(*int64)(unsafe.Add(a, uint64(fA+80)))
	bt = qq + int64(uint64(b9)>>8)&1125899906842623*48
	m.StepsLeft = b - 1
	Fn1364(m, bt)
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
	Fn2782(m, 2269760, 19, kI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3486(m, c, 41, base.I32_wrap_i64(kI))
	a = m.M
	b = m.StepsLeft
	qt = 0
	m.StepsLeft = b - 1
	Fn3382(m, bt, c, b9, qt)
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
	Fn2596(m, c, Q+8, Q)
	a = m.M
	b = m.StepsLeft
	kL = *(*int64)(unsafe.Add(a, uint64(Q)+8))
	if kL != hx {
		goto e7
	}
e8:
	t2 = *(*int32)(unsafe.Add(a, _consts[60]))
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
	Fn3165(m, c, nk)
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
	py = Fn2756(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2478(m, c, 1)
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
	*(*int64)(unsafe.Add(a, uint64(z))) = 241994
	m.StepsLeft = b - 1
	Fn1400(m, 242041, z)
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
	Fn218(m, bs)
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
	bX = ho + 928
	ks = -1
	tp = *(*int32)(unsafe.Add(a, _consts[63]))
	mU = 0
	mV = m.G2
	m.G2 = mU
	pM = m.G1
	bY = pM + 12
	if guarded && uint64(bY) >= m.MaxMem || !guarded && uint64(bY)|(m.MemSize.Load()-uint64(bY+4)) >= 1<<48 {
		panic(oob{})
	}
	fb = int64(*(*uint32)(unsafe.Add(a, uint64(bY))))
	if guarded && uint64(fb<<3+11969776) >= m.MaxMem || !guarded && uint64(fb<<3+11969776)|(m.MemSize.Load()-uint64(fb<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	fc = *(*int64)(unsafe.Add(a, uint64(fb<<3+11969776)))
	bZ = ho + 944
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
	if guarded && uint64(ff<<3+11969776) >= m.MaxMem || !guarded && uint64(ff<<3+11969776)|(m.MemSize.Load()-uint64(ff<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	pR = *(*int64)(unsafe.Add(a, uint64(ff<<3+11969776)))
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
	Fn163(m)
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
	Fn163(m)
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
	if guarded && uint64(int64(uint64(du)>>55)&504+11974944) >= m.MaxMem || !guarded && uint64(int64(uint64(du)>>55)&504+11974944)|(m.MemSize.Load()-uint64(int64(uint64(du)>>55)&504+11974944+8)) >= 1<<48 {
		panic(oob{})
	}
	qj = *(*int64)(unsafe.Add(a, uint64(int64(uint64(du)>>55)&504+11974944)))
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
	Fn3406(m, qj, (kD+du)&288230376151711743, nf, 0)
	a = m.M
	b = m.StepsLeft
	goto eS
fe:
	hq = c + km<<6
	if guarded && uint64(an) >= m.MaxMem || !guarded && uint64(an)|(m.MemSize.Load()-uint64(an+8)) >= 1<<48 {
		panic(oob{})
	}
	hr = *(*int64)(unsafe.Add(a, uint64(an)))
	b0 = hr + 928
	ku = -1
	tw = *(*int32)(unsafe.Add(a, _consts[63]))
	mY = 0
	mZ = m.G2
	m.G2 = mY
	pT = m.G1
	b1 = pT + 12
	if guarded && uint64(b1) >= m.MaxMem || !guarded && uint64(b1)|(m.MemSize.Load()-uint64(b1+4)) >= 1<<48 {
		panic(oob{})
	}
	fi = int64(*(*uint32)(unsafe.Add(a, uint64(b1))))
	if guarded && uint64(fi<<3+11969776) >= m.MaxMem || !guarded && uint64(fi<<3+11969776)|(m.MemSize.Load()-uint64(fi<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	fj = *(*int64)(unsafe.Add(a, uint64(fi<<3+11969776)))
	b2 = hr + 944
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
	if guarded && uint64(fm<<3+11969776) >= m.MaxMem || !guarded && uint64(fm<<3+11969776)|(m.MemSize.Load()-uint64(fm<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	pY = *(*int64)(unsafe.Add(a, uint64(fm<<3+11969776)))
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
	Fn163(m)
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
	Fn163(m)
	a = m.M
	b = m.StepsLeft
fs:
	ht = *(*int64)(unsafe.Add(a, uint64(an)))
	b3 = ht + 904
	kw = 1
	tD = *(*int32)(unsafe.Add(a, _consts[63]))
	m2 = 0
	m3 = m.G2
	m.G2 = m2
	p0 = m.G1
	b4 = p0 + 12
	if guarded && uint64(b4) >= m.MaxMem || !guarded && uint64(b4)|(m.MemSize.Load()-uint64(b4+4)) >= 1<<48 {
		panic(oob{})
	}
	fp = int64(*(*uint32)(unsafe.Add(a, uint64(b4))))
	if guarded && uint64(fp<<3+11969776) >= m.MaxMem || !guarded && uint64(fp<<3+11969776)|(m.MemSize.Load()-uint64(fp<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	fq = *(*int64)(unsafe.Add(a, uint64(fp<<3+11969776)))
	b5 = ht + 920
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
	if guarded && uint64(ft<<3+11969776) >= m.MaxMem || !guarded && uint64(ft<<3+11969776)|(m.MemSize.Load()-uint64(ft<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	p5 = *(*int64)(unsafe.Add(a, uint64(ft<<3+11969776)))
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
	Fn163(m)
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
	Fn163(m)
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
	Fn3009(m, c)
	a = m.M
	b = m.StepsLeft
w:
	if guarded && uint64(ab+24) >= m.MaxMem || !guarded && uint64(ab+24)|(m.MemSize.Load()-uint64(ab+24+8)) >= 1<<48 {
		panic(oob{})
	}
	qe = *(*int64)(unsafe.Add(a, uint64(ab+24)))
	qf = *(*int64)(unsafe.Add(a, _consts[59]))
	kB = (qe | (hq-qf)<<4) & -65
	goto fi
fd:
	hn = 0
	goto ff
fg:
	m.StepsLeft = b - 1
	Fn1364(m, bX)
	a = m.M
	b = m.StepsLeft
	dk = ho + 936
	if guarded && uint64(dk) >= m.MaxMem || !guarded && uint64(dk)|(m.MemSize.Load()-uint64(dk+8)) >= 1<<48 {
		panic(oob{})
	}
	pN = *(*int64)(unsafe.Add(a, uint64(dk)))
	*(*int64)(unsafe.Add(a, uint64(dk))) = pN + hp
	fe = int64(*(*uint32)(unsafe.Add(a, uint64(bY))))
	if guarded && uint64(fe<<3+11969776) >= m.MaxMem || !guarded && uint64(fe<<3+11969776)|(m.MemSize.Load()-uint64(fe<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	pO = *(*int64)(unsafe.Add(a, uint64(fe<<3+11969776)))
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
	Fn218(m, bX)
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
	Fn1364(m, b0)
	a = m.M
	b = m.StepsLeft
	dn = hr + 936
	if guarded && uint64(dn) >= m.MaxMem || !guarded && uint64(dn)|(m.MemSize.Load()-uint64(dn+8)) >= 1<<48 {
		panic(oob{})
	}
	pU = *(*int64)(unsafe.Add(a, uint64(dn)))
	*(*int64)(unsafe.Add(a, uint64(dn))) = pU + hs
	fl = int64(*(*uint32)(unsafe.Add(a, uint64(b1))))
	if guarded && uint64(fl<<3+11969776) >= m.MaxMem || !guarded && uint64(fl<<3+11969776)|(m.MemSize.Load()-uint64(fl<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	pV = *(*int64)(unsafe.Add(a, uint64(fl<<3+11969776)))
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
	Fn218(m, b0)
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
	Fn1364(m, b3)
	a = m.M
	b = m.StepsLeft
	dq = ht + 912
	if guarded && uint64(dq) >= m.MaxMem || !guarded && uint64(dq)|(m.MemSize.Load()-uint64(dq+8)) >= 1<<48 {
		panic(oob{})
	}
	p1 = *(*int64)(unsafe.Add(a, uint64(dq)))
	*(*int64)(unsafe.Add(a, uint64(dq))) = p1 + hu
	fs = int64(*(*uint32)(unsafe.Add(a, uint64(b4))))
	if guarded && uint64(fs<<3+11969776) >= m.MaxMem || !guarded && uint64(fs<<3+11969776)|(m.MemSize.Load()-uint64(fs<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	p2 = *(*int64)(unsafe.Add(a, uint64(fs<<3+11969776)))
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
	Fn218(m, b3)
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
	Fn3097(m, c, ab, bq, m6)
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
	Fn3486(m, c, nd, iM)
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
	Fn218(m, dv)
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
	Fn218(m, bt)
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
	hw = kJ + 1116800
	m.StepsLeft = b - 1
	qz = Fn1365(m, hw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1238(m, hw, aq)
	a = m.M
	b = m.StepsLeft
	dw = kJ + 1116808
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
	Fn1368(m, hw, qz)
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
	Fn1368(m, kL+80, qD)
	a = m.M
	b = m.StepsLeft
	goto e8
e9:
	m.StepsLeft = b - 1
	Fn3541(m, c)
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
	Fn1629(m)
	a = m.M
	b = m.StepsLeft
	goto dX
dY:
	m.StepsLeft = b - 1
	Fn1350(m, bu)
	a = m.M
	b = m.StepsLeft
	goto dZ
t:
	m.StepsLeft = b - 1
	Fn1629(m)
	a = m.M
	b = m.StepsLeft
	goto d1
cc:
	m.StepsLeft = b - 1
	Fn218(m, 1097792)
	a = m.M
	b = m.StepsLeft
	goto cd
ce:
	m.StepsLeft = b - 1
	Fn279(m, at)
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
	Fn161(m)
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
	Fn942(m, 1)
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
	Fn1629(m)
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
	qZ = Fn2756(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2478(m, d, 1)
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
	Fn218(m, bw)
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
	in = lb + 1116800
	m.StepsLeft = b - 1
	re = Fn1365(m, in)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1238(m, in, aw)
	a = m.M
	b = m.StepsLeft
	dE = lb + 1116808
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
	Fn1368(m, in, re)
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
	Fn1368(m, lc+80, ri)
	a = m.M
	b = m.StepsLeft
	goto cM
cN:
	m.StepsLeft = b - 1
	Fn3541(m, d)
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
	Fn1350(m, bR)
	a = m.M
	b = m.StepsLeft
	goto cY
cZ:
	m.StepsLeft = b - 1
	Fn279(m, bP)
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
	uy = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[32]), 65535, base.Ui32(int32(1))))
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
	Fn15820(m, w+32, 2176384)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1364(m, 11975196)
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
	Fn15820(m, w+328, 2176368)
	a = m.M
	b = m.StepsLeft
aw:
	rA = 0
	uu = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[52]), 65535, base.Ui32(int32(1))))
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
	Fn218(m, 11975196)
	a = m.M
	b = m.StepsLeft
	goto f7
f0:
	m.StepsLeft = b - 1
	Fn218(m, dG)
	a = m.M
	b = m.StepsLeft
	goto f1
f2:
	m.StepsLeft = b - 1
	Fn218(m, 11974924)
	a = m.M
	b = m.StepsLeft
	goto f3
a8:
	m.StepsLeft = b - 1
	Fn218(m, 11974924)
	a = m.M
	b = m.StepsLeft
	goto a9
bg:
	m.StepsLeft = b - 1
	uD = Fn1556(m)
	a = m.M
	b = m.StepsLeft
	if uD == 0 {
		m.StepsLeft = b - 1
		Fn1596(m)
		a = m.M
		b = m.StepsLeft
		goto o
	}
	m.StepsLeft = b - 1
	Fn1595(m)
	a = m.M
	b = m.StepsLeft
	goto o
bh:
	m.StepsLeft = b - 1
	rE = Fn1365(m, 2150016)
	a = m.M
	b = m.StepsLeft
	lo = rE
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn1368(m, 2150016, lo)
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
	lt = *(*int64)(unsafe.Add(a, _consts[40]))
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
	if guarded && uint64(dJ<<3+11969776) >= m.MaxMem || !guarded && uint64(dJ<<3+11969776)|(m.MemSize.Load()-uint64(dJ<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	fR = *(*int64)(unsafe.Add(a, uint64(dJ<<3+11969776)))
	rL = 0
	if guarded && uint64(fR+110392) >= m.MaxMem || !guarded && uint64(fR+110392)|(m.MemSize.Load()-uint64(fR+110392+8)) >= 1<<48 {
		panic(oob{})
	}
	rM = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(fR+110392))), base.Ui64(w), base.Ui64(rL)))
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
	Fn3244(m, i)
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
	uY = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, _consts[64])), base.Ui32(int32(1))))
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn1321(m, r1)
	a = m.M
	b = m.StepsLeft
	goto bv
bw:
	if guarded {
		if uint64(_consts[65]) >= m.MaxMem {
			panic(oob{})
		}
	}
	dX = 0
gS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(dX+11974944)|(m.MemSize.Load()-uint64(dX+11974944+8)) >= 1<<48 {
		panic(oob{})
	}
	fZ = *(*int64)(unsafe.Add(a, uint64(dX+11974944)))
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
	if bB != 2174896 {
		aB = bB
		goto gT
	}
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn218(m, 1097792)
	a = m.M
	b = m.StepsLeft
	goto I
bB:
	m.StepsLeft = b - 1
	Fn218(m, ci)
	a = m.M
	b = m.StepsLeft
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn218(m, 11974924)
	a = m.M
	b = m.StepsLeft
	goto bE
bF:
	cC = lZ<<2 + 11975376
	if guarded && uint64(cC) >= m.MaxMem || !guarded && uint64(cC)|(m.MemSize.Load()-uint64(cC+4)) >= 1<<48 {
		panic(oob{})
	}
	nE = *(*int32)(unsafe.Add(a, uint64(cC)))
	if nE != 0 {
		goto gU
	}
gV:
	m.StepsLeft = b - 1
	Fn3244(m, f1)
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
	u6 = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if u6 != 0 {
		f6 = iW
		goto aE
	}
	u7 = 1
	*(*uint8)(unsafe.Add(a, _consts[66])) = uint8(u7)
	l2 = 0
	m.StepsLeft = b - 1
	Fn322(m, 252903, 1693, l2, l2)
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
	Fn1324(m, sb)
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
	Fn3244(m, iA)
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
	Fn1364(m, F)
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
	vc = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if vc != 0 {
		goto B
	}
	vd = 1
	*(*uint8)(unsafe.Add(a, _consts[67])) = uint8(vd)
	mb = 0
	m.StepsLeft = b - 1
	Fn322(m, 251799, 515, mb, mb)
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
	vf = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if vf != 0 {
		goto aH
	}
	vg = 1
	*(*uint8)(unsafe.Add(a, _consts[68])) = uint8(vg)
	md = 0
	m.StepsLeft = b - 1
	Fn322(m, 251799, 518, md, md)
	a = m.M
	b = m.StepsLeft
aH:
	sh = *(*int64)(unsafe.Add(a, uint64(F+16)))
	if sh == 0 {
		goto aI
	}
	vh = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if vh != 0 {
		goto aI
	}
	vi = 1
	*(*uint8)(unsafe.Add(a, _consts[69])) = uint8(vi)
	me = 0
	m.StepsLeft = b - 1
	Fn322(m, 251799, 519, me, me)
	a = m.M
	b = m.StepsLeft
aI:
	si = *(*int64)(unsafe.Add(a, uint64(d3)))
	m.StepsLeft = b - 1
	Fn3244(m, si)
	a = m.M
	b = m.StepsLeft
	mf = 0
	*(*int64)(unsafe.Add(a, uint64(d3))) = mf
	mg = *(*int64)(unsafe.Add(a, uint64(bC)))
	if mg == mf {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint64(bC))) = 0
	sj = *(*int64)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = b - 1
	Fn3274(m, sj, mg)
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
	u9 = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if u9 != 0 {
		ei = eh
		goto A
	}
	va = 1
	*(*uint8)(unsafe.Add(a, _consts[71])) = uint8(va)
	ma = 0
	m.StepsLeft = b - 1
	Fn322(m, 251799, 514, ma, ma)
	a = m.M
	b = m.StepsLeft
	ei = eh
	goto A
g1:
	m.StepsLeft = b - 1
	Fn218(m, F)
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
	Fn1350(m, bD)
	a = m.M
	b = m.StepsLeft
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn218(m, 11974924)
	a = m.M
	b = m.StepsLeft
	goto bQ
a2:
	if iY != 0 {
		*(*int32)(unsafe.Add(a, uint64(A+8))) = iY - 1
		goto d
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[72]) {
		panic(oob{})
	}
	vs = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if vs != 0 {
		goto d
	}
	vt = 1
	*(*uint8)(unsafe.Add(a, _consts[73])) = uint8(vt)
	mo = 0
	m.StepsLeft = b - 1
	Fn322(m, 263236, 302, mo, mo)
	a = m.M
	b = m.StepsLeft
	goto d
a3:
	m.StepsLeft = b - 1
	Fn3244(m, mp)
	a = m.M
	b = m.StepsLeft
	goto a4
}
func Fn4970(m *base.Module, l0 int64) int32 {
	var es uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, lf, c, Z, lg, e, f4, c4, c5, f5, C, f6, f7, et, eu, ev int64
	var ew, c6, ex, ey, ez, f8, eA, f9, eB, ga, gb, bM, gc, gd, eC, ge int64
	var gf, gg, gh, gi, gj, gk, gl, eD, gm, gn, gp, aZ, c7, c8, gq, au int64
	var gr, gs, av, eE, eF, eG, eH, c9, eI, eJ, eK, gt, eL, gu, eM, gv int64
	var gw, bN, gx, gy, eN, gz, gA, gB, gC, gD, gE, gF, gG, eO, gH, gI int64
	var gJ, aa, a0, lh, bO, li, gK, gL, gM, d, da, bP, af, k, lj, lk int64
	var db, gN, dc, ag, aw, dd, ll, a1, bi, ax, lm, gO, de, ah, ay, df int64
	var ln, a2, bj, az, lo, gP, dg, ai, aA, dh, lp, a3, di, bk, aB, lq int64
	var gQ, dj, aj, aC, dk, lr, a4, dl, bl, aD, ls, aE, dm, dn, bQ, q int64
	var bR, lt, lu, bS, gR, gS, gT, gU, gV, aF, gW, gX, w, gY, gZ, lv int64
	var lw, g0, g1, lx, g2, g3, eP, g4, g5, g6, g7, g8, g9, ha, hb, x int64
	var hc, hd, ly, lz, he, hf, lA, hg, hh, do, eQ, bm, bT, eR, hi, hj int64
	var hk, hl, hm, hn, eS, eT, lB, lC, ho, bU, eU, hp, hq, hr, hs, ht int64
	var hu, eV, eW, lD, lE, bV, hv, bW, eX, hw, hx, hy, hz, hA, hB, eY int64
	var eZ, lF, lG, hC, e0, hD, hE, hF, hG, hH, hI, e1, e2, lH, lI, hJ int64
	var hK, dp, bX, e3, hL, hM, hN, hO, hP, hQ, e4, e5, lJ, lK, hR, dq int64
	var bY, e6, hS, hT, hU, hV, hW, hX, e7, e8, lL, lM, lN, ab, hY, hZ int64
	var lO, ac, h0, e9, fa, lP, h1, fb, h2, h3, dr, bZ, h4, lQ, b0, h5 int64
	var lR, fc, h6, lS, h, bn, h7, h8, lT, h9, lU, lV, lW, ad, ia, ib int64
	var lX, fd, b1, lY, ic, id, fe, b2, b3, ie, ig, b4, ih, aG, lZ, ak int64
	var ii, b5, ij, l1, ik, l2, il, n, b6, a5, bo, ff, l3, L, im, in int64
	var bp, io, ip, iq, fg, ds, dt, du, dv, dw, fh, fi, bq, ir, is, it int64
	var dx, iu, dy, al, aH, dz, l4, a6, br, aI, l5, iv, dA, am, aJ, dB int64
	var l6, a7, bs, aK, l7, iw, dC, an, aL, dD, l8, a8, dE, bt, aM, l9 int64
	var ix, dF, ao, aN, dG, ma, a9, dH, bu, aO, mb, b7, bv, bw, bx, iy int64
	var b8, mc, iz, by, b9, i, md, ap, me, mf, H, j, mg, aq, mh, mi int64
	var I, l, N, iA, fj, fk, r, ca, fl, iB, iC, iD, fm, iE, fn, iF int64
	var ar, fo, ae, iG, iH, iI, bz, iJ, dI, cb, iK, mj, o, mk, ml, mm int64
	var mn, mo, mp, dJ, cc, iL, mq, mr, cd, iM, ms, dK, ce, iN, mt, cf int64
	var D, cg, fp, aP, iO, E, mu, y, iP, ch, fq, mv, ci, mw, mx, dL int64
	var fr, iQ, dM, iR, iS, iT, dN, my, cj, iU, mz, mA, iV, bA, iW, mB int64
	var g, iX, iY, dO, iZ, fs, mC, mD, s, ba, F, mE, aQ, i0, bB, mF int64
	var mG, ck, mH, dP, mI, mJ, mK, i1, mL, i2, mM, mN, aR, i3, bC, mO int64
	var mP, cl, mQ, dQ, mR, mS, mT, i4, mU, i5, mV, cm, ft, fu, i6, mW int64
	var aS, A, cn, mX, aT, i7, mY, mZ, i8, m0, i9, m1, aU, ja, bD, m2 int64
	var m3, co, m4, dR, m5, m6, m7, jb, m8, jc, m9, jd, na, je, jf, nb int64
	var B, cp, nc, R, nd, ne, nf, ng, nh, ni, S, nj, nk, nl, nm, nn int64
	var no, T, np, nq, nr, ns, nt, nu, U, nv, nw, nx, ny, nz, nA, nB int64
	var V, nC, nD, nE, nF, nG, J, jg, nH, nI, W, nJ, nK, nL, nM, nN int64
	var jh, ji, nO, cq, fv, jj, nP, aV, fw, nQ, nR, f, jk, dS, jl, fx int64
	var jm, dT, dU, fy, cr, nS, jn, nT, fz, jo, dV, nU, cs, jp, dW, nV int64
	var nW, nX, jq, nY, as, dX, ct, X, bE, nZ, jr, n0, fA, js, dY, n1 int64
	var cu, jt, dZ, n2, n3, n4, ju, n5, n6, jv, n7, d0, jw, jx, fB, n8 int64
	var jy, aW, d1, n9, cv, oa, ob, bF, jz, K, bG, oc, d2, od, oe, jA int64
	var of, fC, og, jB, jC, jD, jE, cw, oh, oi, d3, oj, jF, ok, ol, om int64
	var d4, fD, on, fE, oo, bH, jG, bb, op, oq, d5, or, os, ot, jH, ou int64
	var jI, ov, ow, ox, bI, d6, oy, cx, oz, jJ, bc, jK, oA, oB, oC, oD int64
	var jL, oE, jM, jN, p, fF, oF, Y, jO, oG, oH, oI, aX, oJ, oK, oL int64
	var cy, oM, at, oN, oO, jP, d7, oP, cz, oQ, jQ, oR, oS, aY, jR, bJ int64
	var oT, oU, cA, oV, d8, oW, oX, oY, jS, oZ, jT, o0, t, u, jU, O int64
	var jV, jW, jX, cB, jY, o1, jZ, o2, fG, fH, o3, o4 int64
	var fI, o5, j0, j1, j2, d9, fJ, j3, bK, j4, fK, o6, j5, o7, fL, ea int32
	var j6, o8, o9, pa, pb, pc, pd, j7, eb, j8, pe, pf, cC, ec, j9, pg int32
	var ph, cD, ed, ka, pi, pj, cE, ee, kb, pk, pl, cF, pm, kc, kd, fM int32
	var pn, po, pp, pq, pr, ps, pt, ke, pu, pv, kf, kg, pw, px, kh, py int32
	var pz, pA, bd, ef, pB, pC, pD, pE, ki, fN, cG, pF, pG, pH, pI, fO int32
	var kj, kk, kl, pJ, km, pK, pL, kn, pM, eg, ko, kp, eh, kq, pN, pO int32
	var pP, pQ, pR, pS, pT, pU, pV, pW, kr, ei, ks, pX, pY, cH, ej, kt int32
	var pZ, p0, cI, ek, ku, p1, p2, cJ, el, kv, p3, p4, cK, kw, p5, p6 int32
	var p7, p8, p9, fP, fQ, fR, kx, ky, kz, cL, qa, fS, qb, qc, P, be int32
	var kA, qd, kB, kC, qe, kD, qf, kE, qg, kF, qh, qi, qj, qk, ql, kG int32
	var kH, kI, Q, bf, kJ, qm, kK, kL, qn, kM, qo, kN, qp, kO, qq, qr int32
	var qs, qt, qu, kP, kQ, kR, kS, qv, qw, qx, kT, qy, qz, kU, qA, bL int32
	var kV, kW, qB, kX, qC, fT, fU, qD, kY, kZ, k0, fV, k1, cM, em, fW int32
	var qE, fX, en, k2, fY, eo, qF, k3, qG, k4, qH, qI, G, qJ, ep, qK int32
	var cN, eq, qL, cO, qM, qN, fZ, k5, k6, er, qO, cP, k7, cQ, qP, qQ int32
	var qR, qS, qT, qU, qV, cR, cS, qW, qX, qY, qZ, q0, q1, q2, cT, cU int32
	var q3, q4, q5, q6, q7, q8, q9, cV, cW, ra, rb, rc, rd, re, rf, rg int32
	var cX, cY, rh, ri, rj, rk, rl, rm, rn, cZ, k8, k9, c0, ro, rp, rq int32
	var rr, rs, rt, ru, c1, rv, f0, rw, rx, ry, rz, la, rA, rB, rC, lb int32
	var rD, rE, rF, rG, bg, rH, bh, f1, rI, c2, rJ, lc, ld, rK, rL, rM int32
	var le, rN, rO, rP, c3, rQ, f2, rR, v, rS, f3 int32
	_, _, _, _, _, _, _, _, _ = lu, pc, pd, pz, pB, p6, p7, p8, p9
	z = 0
	fI = 0
	lf = m.G0
	c = lf - 432
	m.G0 = c
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+416)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+408)) = z
	*(*int64)(unsafe.Add(a, uint64(c)+400)) = z
	*(*int64)(unsafe.Add(a, uint64(c)+392)) = z
	*(*int64)(unsafe.Add(a, uint64(c)+384)) = z
	*(*int64)(unsafe.Add(a, uint64(c)+376)) = z
	*(*int64)(unsafe.Add(a, uint64(c)+368)) = z
	*(*int64)(unsafe.Add(a, uint64(c)+360)) = z
	*(*int64)(unsafe.Add(a, uint64(c)+352)) = z
	base.MemoryFill64(m, c+104, fI, int64(248))
	if guarded && uint64(l0 - -64) >= m.MaxMem || !guarded && uint64(l0 - -64)|(m.MemSize.Load()-uint64(l0 - -64 + 4)) >= 1<<48 {
		panic(oob{})
	}
	o5 = *(*int32)(unsafe.Add(a, uint64(l0 - -64)))
	Z = m.G1
	if !guarded && m.MemSize.Load() < uint64(_consts[74]) {
		panic(oob{})
	}
	lg = *(*int64)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	e = Fn3269(m, lg, 3264, 136)
	a = m.M
	b = m.StepsLeft
	if e == z {
		t = z
		u = z
		v = fI
		goto a
	}
	*(*int64)(unsafe.Add(a, uint64(c)+128)) = e
	*(*int64)(unsafe.Add(a, uint64(c)+120)) = 584115552259
	*(*int64)(unsafe.Add(a, uint64(c)+112)) = 292084
	j0 = 0
	*(*int32)(unsafe.Add(a, uint64(c)+344)) = j0
	j1 = *(*int32)(unsafe.Add(a, _consts[76]))
	if j1 == j0 {
		goto K
	}
	j2 = 65535
	d9 = o5 + 1
	if j2 <= d9 {
		goto ap
	}
	fJ = d9
aq:
	j3 = fJ & 65535
	f4 = c + 112
	bK = 0
	j4 = j1
	fK = fI
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = *(*int64)(unsafe.Add(a, _consts[77]))
	if guarded && uint64(c4+base.I64_extend_i32_s(bK)<<6+48) >= m.MaxMem || !guarded && uint64(c4+base.I64_extend_i32_s(bK)<<6+48)|(m.MemSize.Load()-uint64(c4+base.I64_extend_i32_s(bK)<<6+48+4)) >= 1<<48 {
		panic(oob{})
	}
	o6 = *(*int32)(unsafe.Add(a, uint64(c4+base.I64_extend_i32_s(bK)<<6+48)))
	if o6 != 0 {
		goto as
	}
	fL = j4
	ea = fK
at:
	j6 = bK + 1
	if uint32(j6) < uint32(fL) {
		bK = j6
		j4 = fL
		fK = ea
		goto ar
	}
	if ea == 0 {
		goto K
	}
	c5 = *(*int64)(unsafe.Add(a, _consts[77]))
	if guarded && uint64(c5+48) >= m.MaxMem || !guarded && uint64(c5+48)|(m.MemSize.Load()-uint64(c5+48+4)) >= 1<<48 {
		panic(oob{})
	}
	o8 = *(*int32)(unsafe.Add(a, uint64(c5+48)))
	if o8 == 1 {
		goto au
	}
K:
	f5 = 0
	m.StepsLeft = b - 1
	Fn322(m, 292089, 1846, f5, f5)
	a = m.M
	b = m.StepsLeft
av:
	t = z
	u = z
	v = 0
a:
	jU = *(*int64)(unsafe.Add(a, uint64(c)+104))
	if jU == 0 {
		fG = t
		fH = u
		f3 = v
		goto L
	}
	O = jU
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(O) >= m.MaxMem || !guarded && uint64(O)|(m.MemSize.Load()-uint64(O+8)) >= 1<<48 {
		panic(oob{})
	}
	jV = *(*int64)(unsafe.Add(a, uint64(O)))
	if !guarded && uint64(O+424)|(m.MemSize.Load()-uint64(O+424+8)) >= 1<<48 {
		panic(oob{})
	}
	jW = *(*int64)(unsafe.Add(a, uint64(O+424)))
	if jW == 0 {
		goto M
	}
	if jW == O+16 {
		goto M
	}
	jX = 0
	m.StepsLeft = b - 1
	Fn322(m, 292089, 1958, jX, jX)
	a = m.M
	b = m.StepsLeft
M:
	rS = *(*int32)(unsafe.Add(a, uint64(c)+344))
	if 2 <= uint32(rS) {
		goto ax
	}
N:
	m.StepsLeft = b - 1
	Fn3244(m, O)
	a = m.M
	b = m.StepsLeft
	if jV != 0 {
		O = jV
		goto aw
	}
	fG = t
	fH = u
	f3 = v
L:
	o3 = *(*int64)(unsafe.Add(a, uint64(c)+128))
	m.StepsLeft = b - 1
	Fn3244(m, o3)
	a = m.M
	b = m.StepsLeft
	o4 = *(*int64)(unsafe.Add(a, uint64(c)+200))
	m.StepsLeft = b - 1
	Fn3244(m, o4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3244(m, fH)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3244(m, fG)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 432
	m.StepsLeft = b
	return f3
au:
	o9 = int32(*(*uint16)(unsafe.Add(a, _consts[78])))
	pa = *(*int32)(unsafe.Add(a, _consts[79]))
	C = 0
	*(*int64)(unsafe.Add(a, uint64(c)+408)) = C
	*(*int64)(unsafe.Add(a, uint64(c)+400)) = C
	*(*int64)(unsafe.Add(a, uint64(c)+368)) = C
	*(*int64)(unsafe.Add(a, uint64(c)+392)) = C
	*(*int64)(unsafe.Add(a, uint64(c)+376)) = C
	*(*int64)(unsafe.Add(a, uint64(c)+360)) = C
	*(*int64)(unsafe.Add(a, uint64(c)+384)) = 64
	*(*int64)(unsafe.Add(a, uint64(c)+352)) = 282584257676671
	*(*uint16)(unsafe.Add(a, uint64(c)+408)) = uint16(fJ)
	*(*int32)(unsafe.Add(a, uint64(c)+404)) = 3670080
	*(*int32)(unsafe.Add(a, uint64(c)+400)) = pa
	*(*int32)(unsafe.Add(a, uint64(c)+372)) = 1
	*(*uint16)(unsafe.Add(a, uint64(c)+370)) = uint16(o9)
	pb = 4
	*(*uint16)(unsafe.Add(a, uint64(c)+368)) = uint16(pb)
	f6 = c + 32
	f7 = base.I64_extend_i32_s(ea)
	if f7|C == C {
		goto ay
	}
	eu = f7
	ew = C
	ex = 24
	ez = C
	eA = C
	eB = C
	et = eu
	ev = ew
	c6 = ex
	ey = ez
	f8 = eA
	f9 = eB
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ga = 63
	gb = 0
	bM = 1
	gc = gb - et&bM
	gd = c6 & gc
	eC = gd + f9
	ge = f8 + gc&ey + base.I64_extend_i32_u(base.B2i32(uint64(eC) < uint64(gd)))
	gf = ev<<(uint(ga)%64) | int64(uint64(et)>>(uint(bM)%64))
	gg = int64(uint64(ev) >> (uint(bM) % 64))
	if gf|gg != gb {
		eu = gf
		ew = gg
		ex = c6 << (uint(bM) % 64)
		ez = int64(uint64(c6)>>(uint(ga)%64)) | ey<<(uint(bM)%64)
		eA = ge
		eB = eC
		et = eu
		ev = ew
		c6 = ex
		ey = ez
		f8 = eA
		f9 = eB
		goto az
	}
	gh = ge
	gi = eC
aA:
	*(*int64)(unsafe.Add(a, uint64(f6))) = gi
	*(*int64)(unsafe.Add(a, uint64(f6)+8)) = gh
	gj = -1
	gk = *(*int64)(unsafe.Add(a, uint64(c)+32))
	gl = gk + 408
	eD = *(*int64)(unsafe.Add(a, uint64(c)+40))
	pc = base.B2i32(eD != 0)
	if eD != 0 {
		goto aB
	}
	gm = gl
aC:
	if uint64(gl) < uint64(gk) {
		goto aD
	}
	gn = gm
aE:
	if eD != 0 {
		goto aF
	}
	gp = gn
aG:
	m.StepsLeft = b - 1
	aZ = Fn3267(m, gp, 3520)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(c)+104)) = aZ
	if aZ == 0 {
		goto aH
	}
	if guarded && uint64(aZ+8) >= m.MaxMem || !guarded && uint64(aZ+8)|(m.MemSize.Load()-uint64(aZ+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aZ+8))) = Z
	if guarded && uint64(Z+1608) >= m.MaxMem || !guarded && uint64(Z+1608)|(m.MemSize.Load()-uint64(Z+1608+8)) >= 1<<48 {
		panic(oob{})
	}
	c7 = *(*int64)(unsafe.Add(a, uint64(Z+1608)))
	if guarded && uint64(c7+120) >= m.MaxMem || !guarded && uint64(c7+120)|(m.MemSize.Load()-uint64(c7+120+8)) >= 1<<48 {
		panic(oob{})
	}
	c8 = *(*int64)(unsafe.Add(a, uint64(c7+120)))
	if guarded && uint64(c8+16) >= m.MaxMem || !guarded && uint64(c8+16)|(m.MemSize.Load()-uint64(c8+16+8)) >= 1<<48 {
		panic(oob{})
	}
	gq = *(*int64)(unsafe.Add(a, uint64(c8+16)))
	if gq != 0 {
		goto aI
	}
	gM = aZ
aJ:
	if guarded {
		if uint64(l0) >= m.MaxMem {
			panic(oob{})
		}
	}
	d = gM
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	da = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(da) >= m.MaxMem || !guarded && uint64(da)|(m.MemSize.Load()-uint64(da+4)) >= 1<<48 {
		panic(oob{})
	}
	j7 = *(*int32)(unsafe.Add(a, uint64(da)))
	if guarded && uint64(d+28) >= m.MaxMem || !guarded && uint64(d+28)|(m.MemSize.Load()-uint64(d+28+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(d+28))) = uint16(j7)
	bP = d + 16
	if guarded && uint64(bP) >= m.MaxMem || !guarded && uint64(bP)|(m.MemSize.Load()-uint64(bP+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(bP))) = base.I32_extend16_s(j7)
	af = d + 8
	if guarded && uint64(af) >= m.MaxMem || !guarded && uint64(af)|(m.MemSize.Load()-uint64(af+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, uint64(af)))
	if guarded && uint64(k+1664) >= m.MaxMem || !guarded && uint64(k+1664)|(m.MemSize.Load()-uint64(k+1664+8)) >= 1<<48 {
		panic(oob{})
	}
	lj = *(*int64)(unsafe.Add(a, uint64(k+1664)))
	if !guarded && uint64(d+32)|(m.MemSize.Load()-uint64(d+32+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+32))) = lj
	if guarded && uint64(k+1624) >= m.MaxMem || !guarded && uint64(k+1624)|(m.MemSize.Load()-uint64(k+1624+8)) >= 1<<48 {
		panic(oob{})
	}
	lk = *(*int64)(unsafe.Add(a, uint64(k+1624)))
	if !guarded && uint64(d+40)|(m.MemSize.Load()-uint64(d+40+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+40))) = lk
	if guarded && uint64(k+1112) >= m.MaxMem || !guarded && uint64(k+1112)|(m.MemSize.Load()-uint64(k+1112+8)) >= 1<<48 {
		panic(oob{})
	}
	db = *(*int64)(unsafe.Add(a, uint64(k+1112)))
	gN = 0
	dc = m.G1
	if guarded && uint64(dc+1200) >= m.MaxMem || !guarded && uint64(dc+1200)|(m.MemSize.Load()-uint64(dc+1200+8)) >= 1<<48 {
		panic(oob{})
	}
	ag = *(*int64)(unsafe.Add(a, uint64(dc+1200)))
	if ag == gN {
		a1 = gN
		goto aL
	}
	aw = 4
	if guarded && uint64(ag+aw) >= m.MaxMem || !guarded && uint64(ag+aw)|(m.MemSize.Load()-uint64(ag+aw+4)) >= 1<<48 {
		panic(oob{})
	}
	dd = int64(*(*uint32)(unsafe.Add(a, uint64(ag+aw))))
	if guarded && uint64(ag+dd<<(uint(aw)%64)+136) >= m.MaxMem || !guarded && uint64(ag+dd<<(uint(aw)%64)+136)|(m.MemSize.Load()-uint64(ag+dd<<(uint(aw)%64)+136+8)) >= 1<<48 {
		panic(oob{})
	}
	ll = *(*int64)(unsafe.Add(a, uint64(ag+dd<<(uint(aw)%64)+136)))
	a1 = ll
aL:
	if guarded && uint64(db+1200) >= m.MaxMem || !guarded && uint64(db+1200)|(m.MemSize.Load()-uint64(db+1200+8)) >= 1<<48 {
		panic(oob{})
	}
	bi = *(*int64)(unsafe.Add(a, uint64(db+1200)))
	eb = 0
	if a1 == 0 {
		cC = eb
		goto g
	}
	if bi == 0 {
		cC = eb
		goto g
	}
	if guarded && uint64(a1+176) >= m.MaxMem || !guarded && uint64(a1+176)|(m.MemSize.Load()-uint64(a1+176+4)) >= 1<<48 {
		panic(oob{})
	}
	j8 = *(*int32)(unsafe.Add(a, uint64(a1+176)))
	if guarded && uint64(bi+4) >= m.MaxMem || !guarded && uint64(bi+4)|(m.MemSize.Load()-uint64(bi+4+4)) >= 1<<48 {
		panic(oob{})
	}
	pe = *(*int32)(unsafe.Add(a, uint64(bi+4)))
	if uint32(pe) < uint32(j8) {
		cC = eb
		goto g
	}
	ax = bi + base.I64_extend_i32_u(j8)<<4
	if guarded && uint64(ax+136) >= m.MaxMem || !guarded && uint64(ax+136)|(m.MemSize.Load()-uint64(ax+136+8)) >= 1<<48 {
		panic(oob{})
	}
	lm = *(*int64)(unsafe.Add(a, uint64(ax+136)))
	if lm != a1 {
		cC = eb
		goto g
	}
	if guarded && uint64(ax+128) >= m.MaxMem || !guarded && uint64(ax+128)|(m.MemSize.Load()-uint64(ax+128+4)) >= 1<<48 {
		panic(oob{})
	}
	pf = *(*int32)(unsafe.Add(a, uint64(ax+128)))
	cC = pf
g:
	if !guarded && uint64(d+52)|(m.MemSize.Load()-uint64(d+52+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+52))) = cC
	gO = 0
	de = m.G1
	if guarded && uint64(de+1200) >= m.MaxMem || !guarded && uint64(de+1200)|(m.MemSize.Load()-uint64(de+1200+8)) >= 1<<48 {
		panic(oob{})
	}
	ah = *(*int64)(unsafe.Add(a, uint64(de+1200)))
	if ah == gO {
		a2 = gO
		goto aM
	}
	ay = 4
	if guarded && uint64(ah+ay) >= m.MaxMem || !guarded && uint64(ah+ay)|(m.MemSize.Load()-uint64(ah+ay+4)) >= 1<<48 {
		panic(oob{})
	}
	df = int64(*(*uint32)(unsafe.Add(a, uint64(ah+ay))))
	if guarded && uint64(ah+df<<(uint(ay)%64)+136) >= m.MaxMem || !guarded && uint64(ah+df<<(uint(ay)%64)+136)|(m.MemSize.Load()-uint64(ah+df<<(uint(ay)%64)+136+8)) >= 1<<48 {
		panic(oob{})
	}
	ln = *(*int64)(unsafe.Add(a, uint64(ah+df<<(uint(ay)%64)+136)))
	a2 = ln
aM:
	bj = *(*int64)(unsafe.Add(a, uint64(k+1200)))
	ec = 0
	if a2 == 0 {
		cD = ec
		goto h
	}
	if bj == 0 {
		cD = ec
		goto h
	}
	if guarded && uint64(a2+176) >= m.MaxMem || !guarded && uint64(a2+176)|(m.MemSize.Load()-uint64(a2+176+4)) >= 1<<48 {
		panic(oob{})
	}
	j9 = *(*int32)(unsafe.Add(a, uint64(a2+176)))
	if guarded && uint64(bj+4) >= m.MaxMem || !guarded && uint64(bj+4)|(m.MemSize.Load()-uint64(bj+4+4)) >= 1<<48 {
		panic(oob{})
	}
	pg = *(*int32)(unsafe.Add(a, uint64(bj+4)))
	if uint32(pg) < uint32(j9) {
		cD = ec
		goto h
	}
	az = bj + base.I64_extend_i32_u(j9)<<4
	if guarded && uint64(az+136) >= m.MaxMem || !guarded && uint64(az+136)|(m.MemSize.Load()-uint64(az+136+8)) >= 1<<48 {
		panic(oob{})
	}
	lo = *(*int64)(unsafe.Add(a, uint64(az+136)))
	if lo != a2 {
		cD = ec
		goto h
	}
	if guarded && uint64(az+128) >= m.MaxMem || !guarded && uint64(az+128)|(m.MemSize.Load()-uint64(az+128+4)) >= 1<<48 {
		panic(oob{})
	}
	ph = *(*int32)(unsafe.Add(a, uint64(az+128)))
	cD = ph
h:
	*(*int32)(unsafe.Add(a, uint64(d+48))) = cD
	gP = 0
	dg = m.G1
	if guarded && uint64(dg+1200) >= m.MaxMem || !guarded && uint64(dg+1200)|(m.MemSize.Load()-uint64(dg+1200+8)) >= 1<<48 {
		panic(oob{})
	}
	ai = *(*int64)(unsafe.Add(a, uint64(dg+1200)))
	if ai == gP {
		a3 = gP
		goto aN
	}
	aA = 4
	if guarded && uint64(ai+aA) >= m.MaxMem || !guarded && uint64(ai+aA)|(m.MemSize.Load()-uint64(ai+aA+4)) >= 1<<48 {
		panic(oob{})
	}
	dh = int64(*(*uint32)(unsafe.Add(a, uint64(ai+aA))))
	if guarded && uint64(ai+dh<<(uint(aA)%64)+136) >= m.MaxMem || !guarded && uint64(ai+dh<<(uint(aA)%64)+136)|(m.MemSize.Load()-uint64(ai+dh<<(uint(aA)%64)+136+8)) >= 1<<48 {
		panic(oob{})
	}
	lp = *(*int64)(unsafe.Add(a, uint64(ai+dh<<(uint(aA)%64)+136)))
	a3 = lp
aN:
	di = *(*int64)(unsafe.Add(a, uint64(k+1608)))
	if guarded && uint64(di+base.I64_extend_i32_u(int32(2))<<3+376) >= m.MaxMem || !guarded && uint64(di+base.I64_extend_i32_u(int32(2))<<3+376)|(m.MemSize.Load()-uint64(di+base.I64_extend_i32_u(int32(2))<<3+376+8)) >= 1<<48 {
		panic(oob{})
	}
	bk = *(*int64)(unsafe.Add(a, uint64(di+base.I64_extend_i32_u(int32(2))<<3+376)))
	ed = 0
	if a3 == 0 {
		cE = ed
		goto i
	}
	if bk == 0 {
		cE = ed
		goto i
	}
	if guarded && uint64(a3+176) >= m.MaxMem || !guarded && uint64(a3+176)|(m.MemSize.Load()-uint64(a3+176+4)) >= 1<<48 {
		panic(oob{})
	}
	ka = *(*int32)(unsafe.Add(a, uint64(a3+176)))
	if guarded && uint64(bk+4) >= m.MaxMem || !guarded && uint64(bk+4)|(m.MemSize.Load()-uint64(bk+4+4)) >= 1<<48 {
		panic(oob{})
	}
	pi = *(*int32)(unsafe.Add(a, uint64(bk+4)))
	if uint32(pi) < uint32(ka) {
		cE = ed
		goto i
	}
	aB = bk + base.I64_extend_i32_u(ka)<<4
	if guarded && uint64(aB+136) >= m.MaxMem || !guarded && uint64(aB+136)|(m.MemSize.Load()-uint64(aB+136+8)) >= 1<<48 {
		panic(oob{})
	}
	lq = *(*int64)(unsafe.Add(a, uint64(aB+136)))
	if lq != a3 {
		cE = ed
		goto i
	}
	if guarded && uint64(aB+128) >= m.MaxMem || !guarded && uint64(aB+128)|(m.MemSize.Load()-uint64(aB+128+4)) >= 1<<48 {
		panic(oob{})
	}
	pj = *(*int32)(unsafe.Add(a, uint64(aB+128)))
	cE = pj
i:
	if !guarded && uint64(d+56)|(m.MemSize.Load()-uint64(d+56+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+56))) = cE
	gQ = 0
	dj = m.G1
	if guarded && uint64(dj+1200) >= m.MaxMem || !guarded && uint64(dj+1200)|(m.MemSize.Load()-uint64(dj+1200+8)) >= 1<<48 {
		panic(oob{})
	}
	aj = *(*int64)(unsafe.Add(a, uint64(dj+1200)))
	if aj == gQ {
		a4 = gQ
		goto aO
	}
	aC = 4
	if guarded && uint64(aj+aC) >= m.MaxMem || !guarded && uint64(aj+aC)|(m.MemSize.Load()-uint64(aj+aC+4)) >= 1<<48 {
		panic(oob{})
	}
	dk = int64(*(*uint32)(unsafe.Add(a, uint64(aj+aC))))
	if guarded && uint64(aj+dk<<(uint(aC)%64)+136) >= m.MaxMem || !guarded && uint64(aj+dk<<(uint(aC)%64)+136)|(m.MemSize.Load()-uint64(aj+dk<<(uint(aC)%64)+136+8)) >= 1<<48 {
		panic(oob{})
	}
	lr = *(*int64)(unsafe.Add(a, uint64(aj+dk<<(uint(aC)%64)+136)))
	a4 = lr
aO:
	dl = *(*int64)(unsafe.Add(a, uint64(k+1608)))
	if guarded && uint64(dl+base.I64_extend_i32_u(int32(3))<<3+376) >= m.MaxMem || !guarded && uint64(dl+base.I64_extend_i32_u(int32(3))<<3+376)|(m.MemSize.Load()-uint64(dl+base.I64_extend_i32_u(int32(3))<<3+376+8)) >= 1<<48 {
		panic(oob{})
	}
	bl = *(*int64)(unsafe.Add(a, uint64(dl+base.I64_extend_i32_u(int32(3))<<3+376)))
	ee = 0
	if a4 == 0 {
		cF = ee
		goto j
	}
	if bl == 0 {
		cF = ee
		goto j
	}
	if guarded && uint64(a4+176) >= m.MaxMem || !guarded && uint64(a4+176)|(m.MemSize.Load()-uint64(a4+176+4)) >= 1<<48 {
		panic(oob{})
	}
	kb = *(*int32)(unsafe.Add(a, uint64(a4+176)))
	if guarded && uint64(bl+4) >= m.MaxMem || !guarded && uint64(bl+4)|(m.MemSize.Load()-uint64(bl+4+4)) >= 1<<48 {
		panic(oob{})
	}
	pk = *(*int32)(unsafe.Add(a, uint64(bl+4)))
	if uint32(pk) < uint32(kb) {
		cF = ee
		goto j
	}
	aD = bl + base.I64_extend_i32_u(kb)<<4
	if guarded && uint64(aD+136) >= m.MaxMem || !guarded && uint64(aD+136)|(m.MemSize.Load()-uint64(aD+136+8)) >= 1<<48 {
		panic(oob{})
	}
	ls = *(*int64)(unsafe.Add(a, uint64(aD+136)))
	if ls != a4 {
		cF = ee
		goto j
	}
	if guarded && uint64(aD+128) >= m.MaxMem || !guarded && uint64(aD+128)|(m.MemSize.Load()-uint64(aD+128+4)) >= 1<<48 {
		panic(oob{})
	}
	pl = *(*int32)(unsafe.Add(a, uint64(aD+128)))
	cF = pl
j:
	if !guarded && uint64(d+60)|(m.MemSize.Load()-uint64(d+60+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+60))) = cF
	aE = d + 80
	if guarded && uint64(k+1008) >= m.MaxMem || !guarded && uint64(k+1008)|(m.MemSize.Load()-uint64(k+1008+4)) >= 1<<48 {
		panic(oob{})
	}
	pm = *(*int32)(unsafe.Add(a, uint64(k+1008)))
	if 0 <= pm {
		goto aP
	}
	bV = *(*int64)(unsafe.Add(a, uint64(k+1328)))
	hv = c + 48
	bW = *(*int64)(unsafe.Add(a, uint64(k+1320)))
	eX = 0
	if eX < bW {
		goto aQ
	}
	if 0 <= bW {
		eY = eX
		eZ = eX
		goto O
	}
	hy = -1
	hz = bW ^ hy
	hA = 1000000000
	hB = base.I64_div_u_s(hz, hA)
	eY = hB ^ hy
	eZ = hB*hA - hz + 999999999
O:
	*(*int64)(unsafe.Add(a, uint64(hv))) = eY
	pq = base.I32_div_u_s(base.I32_wrap_i64(eZ), int32(1000))
	*(*int64)(unsafe.Add(a, uint64(hv)+8)) = base.I64_extend_i32_u(pq)
	lF = *(*int64)(unsafe.Add(a, uint64(c)+56))
	if !guarded && uint64(d+72)|(m.MemSize.Load()-uint64(d+72+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+72))) = lF
	lG = *(*int64)(unsafe.Add(a, uint64(c)+48))
	if guarded && uint64(d - -64) >= m.MaxMem || !guarded && uint64(d - -64)|(m.MemSize.Load()-uint64(d - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d - -64))) = lG
	hC = c + 48
	e0 = 0
	if e0 < bV {
		goto aR
	}
	if 0 <= bV {
		e1 = e0
		e2 = e0
		goto P
	}
	hF = -1
	hG = bV ^ hF
	hH = 1000000000
	hI = base.I64_div_u_s(hG, hH)
	e1 = hI ^ hF
	e2 = hI*hH - hG + 999999999
P:
	*(*int64)(unsafe.Add(a, uint64(hC))) = e1
	pr = base.I32_div_u_s(base.I32_wrap_i64(e2), int32(1000))
	*(*int64)(unsafe.Add(a, uint64(hC)+8)) = base.I64_extend_i32_u(pr)
	lH = *(*int64)(unsafe.Add(a, uint64(c)+56))
	if !guarded && uint64(aE)|(m.MemSize.Load()-uint64(aE+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aE)+8)) = lH
	lI = *(*int64)(unsafe.Add(a, uint64(c)+48))
	*(*int64)(unsafe.Add(a, uint64(aE))) = lI
aS:
	hJ = c + 48
	hK = k + 1608
	dp = *(*int64)(unsafe.Add(a, uint64(hK)))
	if guarded && uint64(dp+456) >= m.MaxMem || !guarded && uint64(dp+456)|(m.MemSize.Load()-uint64(dp+456+8)) >= 1<<48 {
		panic(oob{})
	}
	bX = *(*int64)(unsafe.Add(a, uint64(dp+456)))
	e3 = 0
	if e3 < bX {
		goto aT
	}
	if 0 <= bX {
		e4 = e3
		e5 = e3
		goto Q
	}
	hN = -1
	hO = bX ^ hN
	hP = 1000000000
	hQ = base.I64_div_u_s(hO, hP)
	e4 = hQ ^ hN
	e5 = hQ*hP - hO + 999999999
Q:
	*(*int64)(unsafe.Add(a, uint64(hJ))) = e4
	ps = base.I32_div_u_s(base.I32_wrap_i64(e5), int32(1000))
	*(*int64)(unsafe.Add(a, uint64(hJ)+8)) = base.I64_extend_i32_u(ps)
	lJ = *(*int64)(unsafe.Add(a, uint64(c)+56))
	if !guarded && uint64(d+104)|(m.MemSize.Load()-uint64(d+104+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+104))) = lJ
	lK = *(*int64)(unsafe.Add(a, uint64(c)+48))
	*(*int64)(unsafe.Add(a, uint64(d+96))) = lK
	hR = c + 48
	dq = *(*int64)(unsafe.Add(a, uint64(hK)))
	if guarded && uint64(dq+464) >= m.MaxMem || !guarded && uint64(dq+464)|(m.MemSize.Load()-uint64(dq+464+8)) >= 1<<48 {
		panic(oob{})
	}
	bY = *(*int64)(unsafe.Add(a, uint64(dq+464)))
	e6 = 0
	if e6 < bY {
		goto aU
	}
	if 0 <= bY {
		e7 = e6
		e8 = e6
		goto R
	}
	hU = -1
	hV = bY ^ hU
	hW = 1000000000
	hX = base.I64_div_u_s(hV, hW)
	e7 = hX ^ hU
	e8 = hX*hW - hV + 999999999
R:
	*(*int64)(unsafe.Add(a, uint64(hR))) = e7
	pt = base.I32_div_u_s(base.I32_wrap_i64(e8), int32(1000))
	*(*int64)(unsafe.Add(a, uint64(hR)+8)) = base.I64_extend_i32_u(pt)
	lL = *(*int64)(unsafe.Add(a, uint64(c)+56))
	if !guarded && uint64(d+120)|(m.MemSize.Load()-uint64(d+120+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+120))) = lL
	lM = *(*int64)(unsafe.Add(a, uint64(c)+48))
	*(*int64)(unsafe.Add(a, uint64(d+112))) = lM
	lN = *(*int64)(unsafe.Add(a, uint64(af)))
	ab = *(*int64)(unsafe.Add(a, _consts[77]))
	hY = d + 128
	hZ = 0
	lO = m.G0
	ac = lO - 32
	m.G0 = ac
	if guarded && uint64(ab) >= m.MaxMem || !guarded && uint64(ab)|(m.MemSize.Load()-uint64(ab+8)) >= 1<<48 {
		panic(oob{})
	}
	h0 = *(*int64)(unsafe.Add(a, uint64(ab)))
	if h0 == hZ {
		goto A
	}
	ke = 272
	if !guarded && uint64(ab+36)|(m.MemSize.Load()-uint64(ab+36+4)) >= 1<<48 {
		panic(oob{})
	}
	pu = *(*int32)(unsafe.Add(a, uint64(ab+36)))
	pv = *(*int32)(unsafe.Add(a, uint64(ab+32)))
	kf = pu * pv
	if uint32(ke) < uint32(kf) {
		goto aV
	}
	kg = kf
aW:
	e9 = base.I64_extend_i32_u(kg)
	if hY == 0 {
		goto aX
	}
	h1 = hZ
	fb = hY
	h2 = h0
aY:
	if guarded && uint64(ac) >= m.MaxMem || !guarded && uint64(ac)|(m.MemSize.Load()-uint64(ac+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ac)+24)) = e9
	*(*int64)(unsafe.Add(a, uint64(ac)+16)) = fb
	*(*int64)(unsafe.Add(a, uint64(ac))) = fb
	*(*int64)(unsafe.Add(a, uint64(ac)+8)) = e9
	m.StepsLeft = b - 1
	pw = m.T0[h2].(func(*base.Module, int64, int64, int64) int32)(m, lN, ab, ac)
	a = m.M
	b = m.StepsLeft
	if pw < 0 {
		goto aZ
	}
A:
	m.G0 = ac + 32
	if !guarded && uint64(d+424)|(m.MemSize.Load()-uint64(d+424+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+424))) = bP
	*(*int64)(unsafe.Add(a, uint64(d+416))) = 1683627180033
	h3 = d + 408
	dr = 292084
	*(*int64)(unsafe.Add(a, uint64(h3))) = dr
	if guarded {
		if uint64(_consts[80]) >= m.MaxMem {
			panic(oob{})
		}
	}
	bZ = 0
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h4 = bZ + 1
	if !guarded && uint64(dr+bZ)|(m.MemSize.Load()-uint64(dr+bZ+1)) >= 1<<48 {
		panic(oob{})
	}
	px = int32(*(*uint8)(unsafe.Add(a, uint64(dr+bZ))))
	if px != 0 {
		bZ = h4
		goto a0
	}
	lQ = *(*int64)(unsafe.Add(a, uint64(c)+336))
	kh = -4
	py = *(*int32)(unsafe.Add(a, uint64(d+420)))
	*(*int64)(unsafe.Add(a, uint64(c)+336)) = lQ + base.I64_extend_i32_s(base.I32_wrap_i64(h4-1)&kh+(py+3)&kh+16)
	b0 = *(*int64)(unsafe.Add(a, _consts[77]))
	if guarded && uint64(b0+24) >= m.MaxMem || !guarded && uint64(b0+24)|(m.MemSize.Load()-uint64(b0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	h5 = *(*int64)(unsafe.Add(a, uint64(b0+24)))
	if h5 != 0 {
		goto a1
	}
a2:
	pA = *(*int32)(unsafe.Add(a, _consts[76]))
	if uint32(pA) < 2 {
		goto B
	}
	fc = 64
	h6 = 1
	bd = 1
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lS = *(*int64)(unsafe.Add(a, _consts[77]))
	h = lS + fc
	if guarded && uint64(h+56) >= m.MaxMem || !guarded && uint64(h+56)|(m.MemSize.Load()-uint64(h+56+8)) >= 1<<48 {
		panic(oob{})
	}
	bn = *(*int64)(unsafe.Add(a, uint64(h+56)))
	if guarded && uint64(h+48) >= m.MaxMem || !guarded && uint64(h+48)|(m.MemSize.Load()-uint64(h+48+4)) >= 1<<48 {
		panic(oob{})
	}
	ef = *(*int32)(unsafe.Add(a, uint64(h+48)))
	h7 = 0
	*(*int64)(unsafe.Add(a, uint64(c)+48)) = h7
	if guarded && uint64(h+24) >= m.MaxMem || !guarded && uint64(h+24)|(m.MemSize.Load()-uint64(h+24+8)) >= 1<<48 {
		panic(oob{})
	}
	h8 = *(*int64)(unsafe.Add(a, uint64(h+24)))
	if h8 != h7 {
		goto a4
	}
a5:
	if ef == 0 {
		eg = bd
		goto C
	}
	if guarded && uint64(h+16) >= m.MaxMem || !guarded && uint64(h+16)|(m.MemSize.Load()-uint64(h+16+8)) >= 1<<48 {
		panic(oob{})
	}
	h9 = *(*int64)(unsafe.Add(a, uint64(h+16)))
	if h9 != 0 {
		goto a6
	}
a7:
	lV = *(*int64)(unsafe.Add(a, uint64(af)))
	lW = m.G0
	ad = lW - 32
	m.G0 = ad
	ia = c + 48
	ib = 0
	*(*int64)(unsafe.Add(a, uint64(ia))) = ib
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	lX = *(*int64)(unsafe.Add(a, uint64(h)))
	if lX == ib {
		goto a8
	}
	pD = *(*int32)(unsafe.Add(a, uint64(h+36)))
	pE = *(*int32)(unsafe.Add(a, uint64(h+32)))
	ki = pD * pE
	fd = base.I64_extend_i32_u(ki)
	m.StepsLeft = b - 1
	b1 = Fn3277(m, fd, 3520, -1)
	a = m.M
	b = m.StepsLeft
	if b1 == 0 {
		goto a9
	}
	if guarded && uint64(ad) >= m.MaxMem || !guarded && uint64(ad)|(m.MemSize.Load()-uint64(ad+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ad)+24)) = fd
	*(*int64)(unsafe.Add(a, uint64(ad)+16)) = b1
	lY = *(*int64)(unsafe.Add(a, uint64(h)))
	*(*int64)(unsafe.Add(a, uint64(ad))) = b1
	*(*int64)(unsafe.Add(a, uint64(ad)+8)) = fd
	m.StepsLeft = b - 1
	fN = m.T0[lY].(func(*base.Module, int64, int64, int64) int32)(m, lV, h, ad)
	a = m.M
	b = m.StepsLeft
	if fN < 0 {
		goto ba
	}
	*(*int64)(unsafe.Add(a, uint64(ia))) = b1
	cG = ki - fN
D:
	m.G0 = ad + 32
	if cG < 0 {
		eg = bd
		goto C
	}
	pF = *(*int32)(unsafe.Add(a, uint64(c)+344))
	if uint32(pF) <= uint32(bd) {
		goto bb
	}
	if ef == 2 {
		goto bc
	}
bd:
	if bn == 0 {
		goto be
	}
	if ef == 2 {
		goto bf
	}
	fe = 292105
bg:
	if guarded {
		if uint64(bn) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(fe) >= m.MaxMem {
			panic(oob{})
		}
	}
	b2 = bn
	b3 = fe
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(b2)|(m.MemSize.Load()-uint64(b2+1)) >= 1<<48 {
		panic(oob{})
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint64(b2))))
	if !guarded && uint64(b3)|(m.MemSize.Load()-uint64(b3+1)) >= 1<<48 {
		panic(oob{})
	}
	kj = int32(*(*uint8)(unsafe.Add(a, uint64(b3))))
	if fO != kj {
		goto bi
	}
	ie = 1
	if fO != 0 {
		b2 = b2 + ie
		b3 = b3 + ie
		goto bh
	}
	kl = 0
bj:
	if kl == 0 {
		aG = bn
		goto E
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[81]) {
		panic(oob{})
	}
	pJ = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if pJ != 0 {
		aG = bn
		goto E
	}
	ig = bn
	km = 1773
	b4 = 2274794
bk:
	pK = 1
	if guarded && uint64(b4) >= m.MaxMem || !guarded && uint64(b4)|(m.MemSize.Load()-uint64(b4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b4))) = uint8(pK)
	ih = 0
	m.StepsLeft = b - 1
	Fn322(m, 292089, km, ih, ih)
	a = m.M
	b = m.StepsLeft
	aG = ig
E:
	lZ = *(*int64)(unsafe.Add(a, uint64(c)+48))
	ak = h3 + base.I64_extend_i32_u(bd)*24
	if guarded && uint64(ak) >= m.MaxMem || !guarded && uint64(ak)|(m.MemSize.Load()-uint64(ak+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ak))) = aG
	if !guarded && uint64(ak+16)|(m.MemSize.Load()-uint64(ak+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ak+16))) = lZ
	ii = ak + 12
	*(*int32)(unsafe.Add(a, uint64(ii))) = cG
	*(*int32)(unsafe.Add(a, uint64(ak+8))) = ef
	if guarded {
		if uint64(aG) >= m.MaxMem {
			panic(oob{})
		}
	}
	b5 = 0
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ij = b5 + 1
	if !guarded && uint64(aG+b5)|(m.MemSize.Load()-uint64(aG+b5+1)) >= 1<<48 {
		panic(oob{})
	}
	pL = int32(*(*uint8)(unsafe.Add(a, uint64(aG+b5))))
	if pL != 0 {
		b5 = ij
		goto bl
	}
	l1 = *(*int64)(unsafe.Add(a, uint64(c)+336))
	kn = -4
	pM = *(*int32)(unsafe.Add(a, uint64(ii)))
	*(*int64)(unsafe.Add(a, uint64(c)+336)) = l1 + base.I64_extend_i32_s(base.I32_wrap_i64(ij-1)&kn+(pM+3)&kn+16)
	eg = bd + 1
C:
	ik = h6 + 1
	l2 = int64(*(*uint32)(unsafe.Add(a, _consts[76])))
	if uint64(ik) < uint64(l2) {
		fc = fc - -64
		h6 = ik
		bd = eg
		goto a3
	}
B:
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	il = *(*int64)(unsafe.Add(a, uint64(d)))
	if il != 0 {
		d = il
		goto aK
	}
bm:
	if guarded && uint64(Z+1160) >= m.MaxMem || !guarded && uint64(Z+1160)|(m.MemSize.Load()-uint64(Z+1160+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, uint64(Z+1160)))
	b6 = Z + 976
	if guarded && uint64(b6) >= m.MaxMem || !guarded && uint64(b6)|(m.MemSize.Load()-uint64(b6+8)) >= 1<<48 {
		panic(oob{})
	}
	a5 = *(*int64)(unsafe.Add(a, uint64(b6)))
	ko = 0
	base.MemoryFill64(m, e, ko, int64(136))
	bo = e + 56
	if guarded && uint64(a5+416) >= m.MaxMem || !guarded && uint64(a5+416)|(m.MemSize.Load()-uint64(a5+416+8)) >= 1<<48 {
		panic(oob{})
	}
	ff = *(*int64)(unsafe.Add(a, uint64(a5+416)))
	kp = 79
	if !guarded && uint64(a5+424)|(m.MemSize.Load()-uint64(a5+424+8)) >= 1<<48 {
		panic(oob{})
	}
	l3 = *(*int64)(unsafe.Add(a, uint64(a5+424)))
	eh = base.I32_wrap_i64(l3 - ff)
	if uint32(kp) <= uint32(eh) {
		goto bn
	}
	kq = eh
bo:
	L = base.I64_extend_i32_u(kq)
	if 281474976710656 < uint64(L) {
		bp = L
		goto S
	}
	if uint64(281474976710656-L) < uint64(ff) {
		bp = L
		goto S
	}
	im = 0
	m.StepsLeft = b - 1
	in = Fn254(m, bo, ff, L)
	a = m.M
	b = m.StepsLeft
	if in == im {
		io = im
		goto bp
	}
	bp = in
S:
	if bp != 0 {
		goto bq
	}
br:
	io = bp
bp:
	if io != 0 {
		goto F
	}
	if eh == 0 {
		goto T
	}
	ip = L & 3
	iq = 0
	if 4 <= uint32(eh) {
		goto bs
	}
	fi = iq
bt:
	if guarded {
		if uint64(e+fi+56) >= m.MaxMem {
			panic(oob{})
		}
	}
	bq = e + fi + 56
	ir = 0 - ip
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(bq)|(m.MemSize.Load()-uint64(bq+1)) >= 1<<48 {
		panic(oob{})
	}
	pV = int32(*(*uint8)(unsafe.Add(a, uint64(bq))))
	if pV == 0 {
		goto bv
	}
bw:
	is = 1
	it = ir + is
	if it != 0 {
		bq = bq + is
		ir = it
		goto bu
	}
T:
	kr = 0
	if guarded && uint64(L+bo) >= m.MaxMem || !guarded && uint64(L+bo)|(m.MemSize.Load()-uint64(L+bo+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(L+bo))) = uint8(kr)
	if guarded && uint64(n+1112) >= m.MaxMem || !guarded && uint64(n+1112)|(m.MemSize.Load()-uint64(n+1112+8)) >= 1<<48 {
		panic(oob{})
	}
	dx = *(*int64)(unsafe.Add(a, uint64(n+1112)))
	iu = 0
	dy = m.G1
	if guarded && uint64(dy+1200) >= m.MaxMem || !guarded && uint64(dy+1200)|(m.MemSize.Load()-uint64(dy+1200+8)) >= 1<<48 {
		panic(oob{})
	}
	al = *(*int64)(unsafe.Add(a, uint64(dy+1200)))
	if al == iu {
		a6 = iu
		goto bx
	}
	aH = 4
	if guarded && uint64(al+aH) >= m.MaxMem || !guarded && uint64(al+aH)|(m.MemSize.Load()-uint64(al+aH+4)) >= 1<<48 {
		panic(oob{})
	}
	dz = int64(*(*uint32)(unsafe.Add(a, uint64(al+aH))))
	if guarded && uint64(al+dz<<(uint(aH)%64)+136) >= m.MaxMem || !guarded && uint64(al+dz<<(uint(aH)%64)+136)|(m.MemSize.Load()-uint64(al+dz<<(uint(aH)%64)+136+8)) >= 1<<48 {
		panic(oob{})
	}
	l4 = *(*int64)(unsafe.Add(a, uint64(al+dz<<(uint(aH)%64)+136)))
	a6 = l4
bx:
	if guarded && uint64(dx+1200) >= m.MaxMem || !guarded && uint64(dx+1200)|(m.MemSize.Load()-uint64(dx+1200+8)) >= 1<<48 {
		panic(oob{})
	}
	br = *(*int64)(unsafe.Add(a, uint64(dx+1200)))
	ei = 0
	if a6 == 0 {
		cH = ei
		goto k
	}
	if br == 0 {
		cH = ei
		goto k
	}
	if guarded && uint64(a6+176) >= m.MaxMem || !guarded && uint64(a6+176)|(m.MemSize.Load()-uint64(a6+176+4)) >= 1<<48 {
		panic(oob{})
	}
	ks = *(*int32)(unsafe.Add(a, uint64(a6+176)))
	if guarded && uint64(br+4) >= m.MaxMem || !guarded && uint64(br+4)|(m.MemSize.Load()-uint64(br+4+4)) >= 1<<48 {
		panic(oob{})
	}
	pX = *(*int32)(unsafe.Add(a, uint64(br+4)))
	if uint32(pX) < uint32(ks) {
		cH = ei
		goto k
	}
	aI = br + base.I64_extend_i32_u(ks)<<4
	if guarded && uint64(aI+136) >= m.MaxMem || !guarded && uint64(aI+136)|(m.MemSize.Load()-uint64(aI+136+8)) >= 1<<48 {
		panic(oob{})
	}
	l5 = *(*int64)(unsafe.Add(a, uint64(aI+136)))
	if l5 != a6 {
		cH = ei
		goto k
	}
	if guarded && uint64(aI+128) >= m.MaxMem || !guarded && uint64(aI+128)|(m.MemSize.Load()-uint64(aI+128+4)) >= 1<<48 {
		panic(oob{})
	}
	pY = *(*int32)(unsafe.Add(a, uint64(aI+128)))
	cH = pY
k:
	if guarded && uint64(e+28) >= m.MaxMem || !guarded && uint64(e+28)|(m.MemSize.Load()-uint64(e+28+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e+28))) = cH
	iv = 0
	dA = m.G1
	if guarded && uint64(dA+1200) >= m.MaxMem || !guarded && uint64(dA+1200)|(m.MemSize.Load()-uint64(dA+1200+8)) >= 1<<48 {
		panic(oob{})
	}
	am = *(*int64)(unsafe.Add(a, uint64(dA+1200)))
	if am == iv {
		a7 = iv
		goto by
	}
	aJ = 4
	if guarded && uint64(am+aJ) >= m.MaxMem || !guarded && uint64(am+aJ)|(m.MemSize.Load()-uint64(am+aJ+4)) >= 1<<48 {
		panic(oob{})
	}
	dB = int64(*(*uint32)(unsafe.Add(a, uint64(am+aJ))))
	if guarded && uint64(am+dB<<(uint(aJ)%64)+136) >= m.MaxMem || !guarded && uint64(am+dB<<(uint(aJ)%64)+136)|(m.MemSize.Load()-uint64(am+dB<<(uint(aJ)%64)+136+8)) >= 1<<48 {
		panic(oob{})
	}
	l6 = *(*int64)(unsafe.Add(a, uint64(am+dB<<(uint(aJ)%64)+136)))
	a7 = l6
by:
	if !guarded && uint64(n+1200)|(m.MemSize.Load()-uint64(n+1200+8)) >= 1<<48 {
		panic(oob{})
	}
	bs = *(*int64)(unsafe.Add(a, uint64(n+1200)))
	ej = 0
	if a7 == 0 {
		cI = ej
		goto l
	}
	if bs == 0 {
		cI = ej
		goto l
	}
	if guarded && uint64(a7+176) >= m.MaxMem || !guarded && uint64(a7+176)|(m.MemSize.Load()-uint64(a7+176+4)) >= 1<<48 {
		panic(oob{})
	}
	kt = *(*int32)(unsafe.Add(a, uint64(a7+176)))
	if guarded && uint64(bs+4) >= m.MaxMem || !guarded && uint64(bs+4)|(m.MemSize.Load()-uint64(bs+4+4)) >= 1<<48 {
		panic(oob{})
	}
	pZ = *(*int32)(unsafe.Add(a, uint64(bs+4)))
	if uint32(pZ) < uint32(kt) {
		cI = ej
		goto l
	}
	aK = bs + base.I64_extend_i32_u(kt)<<4
	if guarded && uint64(aK+136) >= m.MaxMem || !guarded && uint64(aK+136)|(m.MemSize.Load()-uint64(aK+136+8)) >= 1<<48 {
		panic(oob{})
	}
	l7 = *(*int64)(unsafe.Add(a, uint64(aK+136)))
	if l7 != a7 {
		cI = ej
		goto l
	}
	if guarded && uint64(aK+128) >= m.MaxMem || !guarded && uint64(aK+128)|(m.MemSize.Load()-uint64(aK+128+4)) >= 1<<48 {
		panic(oob{})
	}
	p0 = *(*int32)(unsafe.Add(a, uint64(aK+128)))
	cI = p0
l:
	if guarded && uint64(e+24) >= m.MaxMem || !guarded && uint64(e+24)|(m.MemSize.Load()-uint64(e+24+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e+24))) = cI
	iw = 0
	dC = m.G1
	if guarded && uint64(dC+1200) >= m.MaxMem || !guarded && uint64(dC+1200)|(m.MemSize.Load()-uint64(dC+1200+8)) >= 1<<48 {
		panic(oob{})
	}
	an = *(*int64)(unsafe.Add(a, uint64(dC+1200)))
	if an == iw {
		a8 = iw
		goto bz
	}
	aL = 4
	if guarded && uint64(an+aL) >= m.MaxMem || !guarded && uint64(an+aL)|(m.MemSize.Load()-uint64(an+aL+4)) >= 1<<48 {
		panic(oob{})
	}
	dD = int64(*(*uint32)(unsafe.Add(a, uint64(an+aL))))
	if guarded && uint64(an+dD<<(uint(aL)%64)+136) >= m.MaxMem || !guarded && uint64(an+dD<<(uint(aL)%64)+136)|(m.MemSize.Load()-uint64(an+dD<<(uint(aL)%64)+136+8)) >= 1<<48 {
		panic(oob{})
	}
	l8 = *(*int64)(unsafe.Add(a, uint64(an+dD<<(uint(aL)%64)+136)))
	a8 = l8
bz:
	if !guarded && uint64(n+1608)|(m.MemSize.Load()-uint64(n+1608+8)) >= 1<<48 {
		panic(oob{})
	}
	dE = *(*int64)(unsafe.Add(a, uint64(n+1608)))
	if guarded && uint64(dE+base.I64_extend_i32_u(int32(2))<<3+376) >= m.MaxMem || !guarded && uint64(dE+base.I64_extend_i32_u(int32(2))<<3+376)|(m.MemSize.Load()-uint64(dE+base.I64_extend_i32_u(int32(2))<<3+376+8)) >= 1<<48 {
		panic(oob{})
	}
	bt = *(*int64)(unsafe.Add(a, uint64(dE+base.I64_extend_i32_u(int32(2))<<3+376)))
	ek = 0
	if a8 == 0 {
		cJ = ek
		goto m
	}
	if bt == 0 {
		cJ = ek
		goto m
	}
	if guarded && uint64(a8+176) >= m.MaxMem || !guarded && uint64(a8+176)|(m.MemSize.Load()-uint64(a8+176+4)) >= 1<<48 {
		panic(oob{})
	}
	ku = *(*int32)(unsafe.Add(a, uint64(a8+176)))
	if guarded && uint64(bt+4) >= m.MaxMem || !guarded && uint64(bt+4)|(m.MemSize.Load()-uint64(bt+4+4)) >= 1<<48 {
		panic(oob{})
	}
	p1 = *(*int32)(unsafe.Add(a, uint64(bt+4)))
	if uint32(p1) < uint32(ku) {
		cJ = ek
		goto m
	}
	aM = bt + base.I64_extend_i32_u(ku)<<4
	if guarded && uint64(aM+136) >= m.MaxMem || !guarded && uint64(aM+136)|(m.MemSize.Load()-uint64(aM+136+8)) >= 1<<48 {
		panic(oob{})
	}
	l9 = *(*int64)(unsafe.Add(a, uint64(aM+136)))
	if l9 != a8 {
		cJ = ek
		goto m
	}
	if guarded && uint64(aM+128) >= m.MaxMem || !guarded && uint64(aM+128)|(m.MemSize.Load()-uint64(aM+128+4)) >= 1<<48 {
		panic(oob{})
	}
	p2 = *(*int32)(unsafe.Add(a, uint64(aM+128)))
	cJ = p2
m:
	if !guarded && uint64(e+32)|(m.MemSize.Load()-uint64(e+32+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e+32))) = cJ
	ix = 0
	dF = m.G1
	if guarded && uint64(dF+1200) >= m.MaxMem || !guarded && uint64(dF+1200)|(m.MemSize.Load()-uint64(dF+1200+8)) >= 1<<48 {
		panic(oob{})
	}
	ao = *(*int64)(unsafe.Add(a, uint64(dF+1200)))
	if ao == ix {
		a9 = ix
		goto bA
	}
	aN = 4
	if guarded && uint64(ao+aN) >= m.MaxMem || !guarded && uint64(ao+aN)|(m.MemSize.Load()-uint64(ao+aN+4)) >= 1<<48 {
		panic(oob{})
	}
	dG = int64(*(*uint32)(unsafe.Add(a, uint64(ao+aN))))
	if guarded && uint64(ao+dG<<(uint(aN)%64)+136) >= m.MaxMem || !guarded && uint64(ao+dG<<(uint(aN)%64)+136)|(m.MemSize.Load()-uint64(ao+dG<<(uint(aN)%64)+136+8)) >= 1<<48 {
		panic(oob{})
	}
	ma = *(*int64)(unsafe.Add(a, uint64(ao+dG<<(uint(aN)%64)+136)))
	a9 = ma
bA:
	dH = *(*int64)(unsafe.Add(a, uint64(n+1608)))
	if guarded && uint64(dH+base.I64_extend_i32_u(int32(3))<<3+376) >= m.MaxMem || !guarded && uint64(dH+base.I64_extend_i32_u(int32(3))<<3+376)|(m.MemSize.Load()-uint64(dH+base.I64_extend_i32_u(int32(3))<<3+376+8)) >= 1<<48 {
		panic(oob{})
	}
	bu = *(*int64)(unsafe.Add(a, uint64(dH+base.I64_extend_i32_u(int32(3))<<3+376)))
	el = 0
	if a9 == 0 {
		cK = el
		goto n
	}
	if bu == 0 {
		cK = el
		goto n
	}
	if guarded && uint64(a9+176) >= m.MaxMem || !guarded && uint64(a9+176)|(m.MemSize.Load()-uint64(a9+176+4)) >= 1<<48 {
		panic(oob{})
	}
	kv = *(*int32)(unsafe.Add(a, uint64(a9+176)))
	if guarded && uint64(bu+4) >= m.MaxMem || !guarded && uint64(bu+4)|(m.MemSize.Load()-uint64(bu+4+4)) >= 1<<48 {
		panic(oob{})
	}
	p3 = *(*int32)(unsafe.Add(a, uint64(bu+4)))
	if uint32(p3) < uint32(kv) {
		cK = el
		goto n
	}
	aO = bu + base.I64_extend_i32_u(kv)<<4
	if guarded && uint64(aO+136) >= m.MaxMem || !guarded && uint64(aO+136)|(m.MemSize.Load()-uint64(aO+136+8)) >= 1<<48 {
		panic(oob{})
	}
	mb = *(*int64)(unsafe.Add(a, uint64(aO+136)))
	if mb != a9 {
		cK = el
		goto n
	}
	if guarded && uint64(aO+128) >= m.MaxMem || !guarded && uint64(aO+128)|(m.MemSize.Load()-uint64(aO+128+4)) >= 1<<48 {
		panic(oob{})
	}
	p4 = *(*int32)(unsafe.Add(a, uint64(aO+128)))
	cK = p4
n:
	if !guarded && uint64(e+36)|(m.MemSize.Load()-uint64(e+36+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e+36))) = cK
	if guarded && uint64(n+24) >= m.MaxMem || !guarded && uint64(n+24)|(m.MemSize.Load()-uint64(n+24+4)) >= 1<<48 {
		panic(oob{})
	}
	kw = *(*int32)(unsafe.Add(a, uint64(n+24)))
	if kw == 0 {
		goto bB
	}
	b7 = base.I64_extend_i32_u(kw)
	p6 = base.B2i32(b7&65535 == 0)
	if b7&65535 == 0 {
		goto bC
	}
	bv = b7
bD:
	p7 = base.B2i32(bv&255 == 0)
	if bv&255 == 0 {
		goto bE
	}
	bw = bv
bF:
	p8 = base.B2i32(bw&15 == 0)
	if bw&15 == 0 {
		goto bG
	}
	bx = bw
bH:
	p9 = base.B2i32(bx&3 == 0)
	if bx&3 == 0 {
		goto bI
	}
	iy = bx
bJ:
	if b7&65535 == 0 {
		goto bK
	}
	fP = 0
bL:
	if bv&255 == 0 {
		goto bM
	}
	fQ = fP
bN:
	if bw&15 == 0 {
		goto bO
	}
	fR = fQ
bP:
	if bx&3 == 0 {
		goto bQ
	}
	kx = fR
bR:
	ky = (base.I32_wrap_i64(iy)^-1)&1 + kx
	kz = ky + 1
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e))) = uint8(kz)
	if 4 < uint32(ky) {
		fS = 46
		goto bS
	}
	cL = kz
bT:
	if guarded && uint64(base.I64_extend_i32_u(cL)+292111) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(cL)+292111)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(cL)+292111+1)) >= 1<<48 {
		panic(oob{})
	}
	qa = int32(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(cL)+292111))))
	fS = qa
bS:
	if guarded && uint64(e+1) >= m.MaxMem || !guarded && uint64(e+1)|(m.MemSize.Load()-uint64(e+1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e+1))) = uint8(fS)
	*(*uint8)(unsafe.Add(a, uint64(e+2))) = uint8(base.B2i32(fS&255 == 90))
	qb = int32(*(*uint8)(unsafe.Add(a, uint64(n+112))))
	qc = qb - 120
	*(*uint8)(unsafe.Add(a, uint64(e+3))) = uint8(qc)
	b8 = 8
	mc = int64(*(*uint32)(unsafe.Add(a, uint64(n+44))))
	*(*int64)(unsafe.Add(a, uint64(e+b8))) = mc
	iz = 16
	by = *(*int64)(unsafe.Add(a, uint64(n+1504)))
	b9 = by + 144
	if guarded && uint64(b9) >= m.MaxMem || !guarded && uint64(b9)|(m.MemSize.Load()-uint64(b9+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(a, uint64(b9)))
	if guarded && uint64(by+b8) >= m.MaxMem || !guarded && uint64(by+b8)|(m.MemSize.Load()-uint64(by+b8+4)) >= 1<<48 {
		panic(oob{})
	}
	P = *(*int32)(unsafe.Add(a, uint64(by+b8)))
	md = m.G0
	ap = md - iz
	m.G0 = ap
	if guarded && uint64(i+60) >= m.MaxMem || !guarded && uint64(i+60)|(m.MemSize.Load()-uint64(i+60+4)) >= 1<<48 {
		panic(oob{})
	}
	be = *(*int32)(unsafe.Add(a, uint64(i+60)))
	if uint32(be) <= 5 {
		goto bU
	}
	kB = 1
	if guarded && uint64(ap) >= m.MaxMem || !guarded && uint64(ap)|(m.MemSize.Load()-uint64(ap+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(ap)+12)) = kB
	*(*int32)(unsafe.Add(a, uint64(ap)+4)) = kB
	*(*int32)(unsafe.Add(a, uint64(ap)+8)) = P
	if guarded && uint64(i+8) >= m.MaxMem || !guarded && uint64(i+8)|(m.MemSize.Load()-uint64(i+8+8)) >= 1<<48 {
		panic(oob{})
	}
	me = *(*int64)(unsafe.Add(a, uint64(i+8)))
	m.StepsLeft = b - 1
	mf = Fn8270(m, ap+4, me, base.I64_extend_i32_u(be), 12, 1261)
	a = m.M
	b = m.StepsLeft
	H = mf
e:
	if H != 0 {
		goto bV
	}
b:
	if !guarded && m.MemSize.Load() < uint64(_consts[83]) {
		panic(oob{})
	}
	qi = *(*int32)(unsafe.Add(a, _consts[84]))
	kI = qi
bW:
	m.G0 = ap + 16
	*(*int32)(unsafe.Add(a, uint64(e+iz))) = kI
	j = *(*int64)(unsafe.Add(a, uint64(b9)))
	Q = *(*int32)(unsafe.Add(a, uint64(by+12)))
	mg = m.G0
	aq = mg - 16
	m.G0 = aq
	if guarded && uint64(j+124) >= m.MaxMem || !guarded && uint64(j+124)|(m.MemSize.Load()-uint64(j+124+4)) >= 1<<48 {
		panic(oob{})
	}
	bf = *(*int32)(unsafe.Add(a, uint64(j+124)))
	if uint32(bf) <= 5 {
		goto bX
	}
	kK = 1
	if guarded && uint64(aq) >= m.MaxMem || !guarded && uint64(aq)|(m.MemSize.Load()-uint64(aq+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aq)+12)) = kK
	*(*int32)(unsafe.Add(a, uint64(aq)+4)) = kK
	*(*int32)(unsafe.Add(a, uint64(aq)+8)) = Q
	if guarded && uint64(j+72) >= m.MaxMem || !guarded && uint64(j+72)|(m.MemSize.Load()-uint64(j+72+8)) >= 1<<48 {
		panic(oob{})
	}
	mh = *(*int64)(unsafe.Add(a, uint64(j+72)))
	m.StepsLeft = b - 1
	mi = Fn8270(m, aq+4, mh, base.I64_extend_i32_u(bf), 12, 1261)
	a = m.M
	b = m.StepsLeft
	I = mi
f:
	if I != 0 {
		goto bY
	}
c:
	if !guarded && m.MemSize.Load() < uint64(_consts[85]) {
		panic(oob{})
	}
	qr = *(*int32)(unsafe.Add(a, _consts[83]))
	kR = qr
bZ:
	m.G0 = aq + 16
	*(*int32)(unsafe.Add(a, uint64(e+20))) = kR
	l = e + 40
	N = n + 1528
	iA = 16
	fj = 0
	if (l|N)&7 != fj {
		iE = iA
		fn = fj
		goto b0
	}
	if guarded {
		if uint64(n)+1528 >= m.MaxMem {
			panic(oob{})
		}
	}
	fk = iA
	r = fj
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(N+r)|(m.MemSize.Load()-uint64(N+r+8)) >= 1<<48 {
		panic(oob{})
	}
	ca = *(*int64)(unsafe.Add(a, uint64(N+r)))
	fl = (ca ^ -1) & (ca - 72340172838076673) & -9187201950435737472
	if fl != 0 {
		goto b2
	}
	if fk == 8 {
		goto b3
	}
	if guarded && uint64(l+r) >= m.MaxMem || !guarded && uint64(l+r)|(m.MemSize.Load()-uint64(l+r+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l+r))) = ca
	iC = 8
	iD = r + iC
	fm = fk - iC
	if 7 < uint64(fm) {
		fk = fm
		r = iD
		goto b1
	}
	iE = fm
	fn = iD
b0:
	iF = iE - 1
	ar = iF + fn
	fo = iF
	ae = fn
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fo == 0 {
		goto b5
	}
	if guarded && uint64(N+ae) >= m.MaxMem || !guarded && uint64(N+ae)|(m.MemSize.Load()-uint64(N+ae+1)) >= 1<<48 {
		panic(oob{})
	}
	kS = int32(*(*uint8)(unsafe.Add(a, uint64(N+ae))))
	if guarded && uint64(l+ae) >= m.MaxMem || !guarded && uint64(l+ae)|(m.MemSize.Load()-uint64(l+ae+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l+ae))) = uint8(kS)
	iG = 1
	iH = ae + iG
	if kS != 0 {
		fo = fo - iG
		ae = iH
		goto b4
	}
	bz = iH - 1
G:
	if 15 < uint64(bz) {
		goto F
	}
	iJ = 15 - bz
	if iJ == 0 {
		goto F
	}
	base.MemoryFill64(m, bz+l+1, int32(0), iJ)
F:
	dI = *(*int64)(unsafe.Add(a, uint64(c)+112))
	if guarded {
		if uint64(dI) >= m.MaxMem {
			panic(oob{})
		}
	}
	cb = 0
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iK = cb + 1
	if !guarded && uint64(dI+cb)|(m.MemSize.Load()-uint64(dI+cb+1)) >= 1<<48 {
		panic(oob{})
	}
	qx = int32(*(*uint8)(unsafe.Add(a, uint64(dI+cb))))
	if qx != 0 {
		cb = iK
		goto b6
	}
	mj = *(*int64)(unsafe.Add(a, uint64(c)+336))
	kT = -4
	qy = *(*int32)(unsafe.Add(a, uint64(c)+124))
	*(*int64)(unsafe.Add(a, uint64(c)+336)) = mj + base.I64_extend_i32_s(base.I32_wrap_i64(iK-1)&kT+(qy+3)&kT+16)
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+8)) >= 1<<48 {
		panic(oob{})
	}
	mk = *(*int64)(unsafe.Add(a, uint64(o)))
	*(*int64)(unsafe.Add(a, uint64(c)+208)) = mk
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+16)) >= 1<<48 {
		panic(oob{})
	}
	ml = *(*int64)(unsafe.Add(a, uint64(o)+8))
	*(*int64)(unsafe.Add(a, uint64(c)+216)) = ml
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+24)) >= 1<<48 {
		panic(oob{})
	}
	mm = *(*int64)(unsafe.Add(a, uint64(o)+16))
	*(*int64)(unsafe.Add(a, uint64(c)+224)) = mm
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+32)) >= 1<<48 {
		panic(oob{})
	}
	mn = *(*int64)(unsafe.Add(a, uint64(o)+24))
	*(*int64)(unsafe.Add(a, uint64(c)+232)) = mn
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+40)) >= 1<<48 {
		panic(oob{})
	}
	mo = *(*int64)(unsafe.Add(a, uint64(o)+32))
	*(*int64)(unsafe.Add(a, uint64(c)+240)) = mo
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+48)) >= 1<<48 {
		panic(oob{})
	}
	mp = *(*int64)(unsafe.Add(a, uint64(o)+40))
	*(*int64)(unsafe.Add(a, uint64(c)+248)) = mp
	base.MemoryFill64(m, c+256, int32(0), int64(80))
	*(*int64)(unsafe.Add(a, uint64(c)+152)) = c + 208
	*(*int64)(unsafe.Add(a, uint64(c)+144)) = 551153125193
	dJ = 292084
	*(*int64)(unsafe.Add(a, uint64(c)+136)) = dJ
	if guarded {
		if uint64(_consts[80]) >= m.MaxMem {
			panic(oob{})
		}
	}
	cc = 0
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iL = cc + 1
	if !guarded && uint64(dJ+cc)|(m.MemSize.Load()-uint64(dJ+cc+1)) >= 1<<48 {
		panic(oob{})
	}
	qz = int32(*(*uint8)(unsafe.Add(a, uint64(dJ+cc))))
	if qz != 0 {
		cc = iL
		goto b7
	}
	mq = *(*int64)(unsafe.Add(a, uint64(c)+336))
	kU = -4
	qA = *(*int32)(unsafe.Add(a, uint64(c)+148))
	*(*int64)(unsafe.Add(a, uint64(c)+336)) = mq + base.I64_extend_i32_s(base.I32_wrap_i64(iL-1)&kU+(qA+3)&kU+16)
	mr = *(*int64)(unsafe.Add(a, uint64(b6)))
	cd = mr + 448
	iM = c + 136
	bL = ko
	kV = 0
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kW = kV + 16
	if guarded && uint64(cd+base.I64_extend_i32_s(bL)<<3) >= m.MaxMem || !guarded && uint64(cd+base.I64_extend_i32_s(bL)<<3)|(m.MemSize.Load()-uint64(cd+base.I64_extend_i32_s(bL)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	ms = *(*int64)(unsafe.Add(a, uint64(cd+base.I64_extend_i32_s(bL)<<3)))
	if ms != 0 {
		bL = bL + 2
		kV = kW
		goto b8
	}
	*(*int64)(unsafe.Add(a, uint64(c)+176)) = cd
	*(*int32)(unsafe.Add(a, uint64(c)+172)) = kW
	*(*int32)(unsafe.Add(a, uint64(c)+168)) = 6
	dK = 292084
	*(*int64)(unsafe.Add(a, uint64(c)+160)) = dK
	if guarded {
		if uint64(_consts[80]) >= m.MaxMem {
			panic(oob{})
		}
	}
	ce = 0
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iN = ce + 1
	if !guarded && uint64(dK+ce)|(m.MemSize.Load()-uint64(dK+ce+1)) >= 1<<48 {
		panic(oob{})
	}
	qB = int32(*(*uint8)(unsafe.Add(a, uint64(dK+ce))))
	if qB != 0 {
		ce = iN
		goto b9
	}
	mt = *(*int64)(unsafe.Add(a, uint64(c)+336))
	kX = -4
	qC = *(*int32)(unsafe.Add(a, uint64(c)+172))
	*(*int64)(unsafe.Add(a, uint64(c)+336)) = mt + base.I64_extend_i32_s(base.I32_wrap_i64(iN-1)&kX+(qC+3)&kX+16)
	if guarded && uint64(l0 - -64) >= m.MaxMem || !guarded && uint64(l0 - -64)|(m.MemSize.Load()-uint64(l0 - -64 + 4)) >= 1<<48 {
		panic(oob{})
	}
	fT = *(*int32)(unsafe.Add(a, uint64(l0 - -64)))
	if 67108863 < uint32(fT) {
		goto o
	}
	fU = fT << 6
	if !guarded && m.MemSize.Load() < uint64(_consts[86]) {
		panic(oob{})
	}
	qD = *(*int32)(unsafe.Add(a, _consts[87]))
	if uint32(qD) <= uint32(fU) {
		k4 = fU
		goto U
	}
	kY = fT*24 + 16
	cf = l0 - -64
	kZ = fU
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k0 = 1
	fV = kZ - k0 | 4095 + k0
	m.StepsLeft = b - 1
	D = Fn3277(m, base.I64_extend_i32_u(fV), 3264, -1)
	a = m.M
	b = m.StepsLeft
	if uint64(D) < 17 {
		goto o
	}
	cg = D + base.I64_extend_i32_u(kY)
	if guarded && uint64(cf) >= m.MaxMem || !guarded && uint64(cf)|(m.MemSize.Load()-uint64(cf+4)) >= 1<<48 {
		panic(oob{})
	}
	k1 = *(*int32)(unsafe.Add(a, uint64(cf)))
	if k1 <= 0 {
		goto cb
	}
	fp = 32
	aP = cg
	iO = 0
	E = D + 16
	cM = fV - kY
	em = 0
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(l0+80)|(m.MemSize.Load()-uint64(l0+80+8)) >= 1<<48 {
		panic(oob{})
	}
	mu = *(*int64)(unsafe.Add(a, uint64(l0+80)))
	y = mu + fp
	if guarded && uint64(y+8) >= m.MaxMem || !guarded && uint64(y+8)|(m.MemSize.Load()-uint64(y+8+8)) >= 1<<48 {
		panic(oob{})
	}
	iP = *(*int64)(unsafe.Add(a, uint64(y+8)))
	if iP == 0 {
		dL = aP
		fr = E
		fX = cM
		en = em
		goto V
	}
	m.StepsLeft = b - 1
	ch = Fn4512(m, iP - -64, aP, cM)
	a = m.M
	b = m.StepsLeft
	if 18446744073709547521 <= uint64(ch) {
		goto cd
	}
	fq = (aP + base.I64_extend_i32_u(cM) - ch) & 4294967295
	if fq != 0 {
		goto ce
	}
cf:
	if guarded && uint64(y-32) >= m.MaxMem || !guarded && uint64(y-32)|(m.MemSize.Load()-uint64(y-32+8)) >= 1<<48 {
		panic(oob{})
	}
	mv = *(*int64)(unsafe.Add(a, uint64(y-32)))
	if guarded && uint64(E) >= m.MaxMem || !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(E))) = mv
	ci = 24
	if guarded && uint64(y-ci) >= m.MaxMem || !guarded && uint64(y-ci)|(m.MemSize.Load()-uint64(y-ci+8)) >= 1<<48 {
		panic(oob{})
	}
	mw = *(*int64)(unsafe.Add(a, uint64(y-ci)))
	if !guarded && uint64(E+8)|(m.MemSize.Load()-uint64(E+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(E+8))) = mw
	if guarded && uint64(y) >= m.MaxMem || !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+8)) >= 1<<48 {
		panic(oob{})
	}
	mx = *(*int64)(unsafe.Add(a, uint64(y)))
	if !guarded && uint64(E+16)|(m.MemSize.Load()-uint64(E+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(E+16))) = mx
	dL = aP + fq
	fr = E + ci
	fX = base.I32_wrap_i64(ch - aP)
	en = em + 1
V:
	iQ = iO + 1
	k2 = *(*int32)(unsafe.Add(a, uint64(cf)))
	if iQ < base.I64_extend_i32_s(k2) {
		fp = fp + 48
		aP = dL
		iO = iQ
		E = fr
		cM = fX
		em = en
		goto cc
	}
	dM = dL
	fY = k2
	eo = en
cg:
	if guarded && uint64(D+8) >= m.MaxMem || !guarded && uint64(D+8)|(m.MemSize.Load()-uint64(D+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(D+8))) = 4096
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(D))) = base.I64_extend_i32_u(eo)
	if fY != eo {
		goto ch
	}
	iT = dM
ci:
	*(*int32)(unsafe.Add(a, uint64(c)+192)) = 1179208773
	dN = 292084
	*(*int64)(unsafe.Add(a, uint64(c)+184)) = dN
	*(*int64)(unsafe.Add(a, uint64(c)+200)) = D
	my = iT - D
	*(*uint32)(unsafe.Add(a, uint64(c)+196)) = uint32(my)
	if guarded {
		if uint64(_consts[80]) >= m.MaxMem {
			panic(oob{})
		}
	}
	cj = 0
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iU = cj + 1
	if !guarded && uint64(dN+cj)|(m.MemSize.Load()-uint64(dN+cj+1)) >= 1<<48 {
		panic(oob{})
	}
	qF = int32(*(*uint8)(unsafe.Add(a, uint64(dN+cj))))
	if qF != 0 {
		cj = iU
		goto cj
	}
	mz = *(*int64)(unsafe.Add(a, uint64(c)+336))
	k3 = -4
	qG = *(*int32)(unsafe.Add(a, uint64(c)+196))
	*(*int64)(unsafe.Add(a, uint64(c)+336)) = mz + base.I64_extend_i32_s(base.I32_wrap_i64(iU-1)&k3+(qG+3)&k3+16)
o:
	iW = *(*int64)(unsafe.Add(a, uint64(c)+336))
	G = 1
	if !guarded && m.MemSize.Load() < uint64(_consts[88]) {
		panic(oob{})
	}
	mB = *(*int64)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	g = Fn3269(m, mB, 3264, 56)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto ck
	}
	iY = 4
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g))) = iY
	dO = 0
	if !guarded && uint64(g+40)|(m.MemSize.Load()-uint64(g+40+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+40))) = dO
	*(*int64)(unsafe.Add(a, uint64(g+32))) = base.I64_extend32_s(iW)
	*(*int64)(unsafe.Add(a, uint64(g+24))) = dO
	*(*int64)(unsafe.Add(a, uint64(g+16))) = dO
	if !guarded && uint64(g+48)|(m.MemSize.Load()-uint64(g+48+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+48))) = iY
	iZ = base.I64_extend_i32_s(d9) * 56
	*(*int64)(unsafe.Add(a, uint64(g+8))) = iZ - -64
	fs = (iW + iZ + 4159) & -4096
	if j3 == 65535 {
		goto cl
	}
	F = dO
cm:
	ep = 0
	mE = m.G0
	aQ = mE - 16
	m.G0 = aQ
	if !guarded && uint64(l0+56)|(m.MemSize.Load()-uint64(l0+56+8)) >= 1<<48 {
		panic(oob{})
	}
	i0 = *(*int64)(unsafe.Add(a, uint64(l0+56)))
	if i0 != 0 {
		goto cn
	}
co:
	bB = *(*int64)(unsafe.Add(a, uint64(l0+8)))
	if guarded && uint64(bB+104) >= m.MaxMem || !guarded && uint64(bB+104)|(m.MemSize.Load()-uint64(bB+104+8)) >= 1<<48 {
		panic(oob{})
	}
	mF = *(*int64)(unsafe.Add(a, uint64(bB+104)))
	if guarded && uint64(aQ) >= m.MaxMem || !guarded && uint64(aQ)|(m.MemSize.Load()-uint64(aQ+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aQ)+8)) = mF
	mG = *(*int64)(unsafe.Add(a, uint64(l0+16)))
	ck = base.I64_extend_i32_s(int32(64))
	mH = *(*int64)(unsafe.Add(a, uint64(l0+40)))
	if uint64(mG) < uint64(ck+mH) {
		cN = ep
		goto p
	}
	dP = m.G1
	if guarded && uint64(dP) >= m.MaxMem || !guarded && uint64(dP)|(m.MemSize.Load()-uint64(dP+8)) >= 1<<48 {
		panic(oob{})
	}
	mI = *(*int64)(unsafe.Add(a, uint64(dP)))
	if mI&2 != 0 {
		cN = ep
		goto p
	}
	m.StepsLeft = b - 1
	mJ = Fn3703(m, bB, c+352, ck, aQ+8)
	a = m.M
	b = m.StepsLeft
	if mJ != ck {
		cN = ep
		goto p
	}
	mK = *(*int64)(unsafe.Add(a, uint64(aQ)+8))
	*(*int64)(unsafe.Add(a, uint64(bB+104))) = mK
	i1 = l0 + 40
	mL = *(*int64)(unsafe.Add(a, uint64(i1)))
	*(*int64)(unsafe.Add(a, uint64(i1))) = mL + ck
	i2 = l0 + 48
	mM = *(*int64)(unsafe.Add(a, uint64(i2)))
	*(*int64)(unsafe.Add(a, uint64(i2))) = mM + ck
	cN = 1
p:
	m.G0 = aQ + 16
	if cN == 0 {
		t = g
		u = F
		v = G
		goto a
	}
	eq = 0
	mN = m.G0
	aR = mN - 16
	m.G0 = aR
	i3 = *(*int64)(unsafe.Add(a, uint64(l0+56)))
	if i3 != 0 {
		goto cp
	}
cq:
	bC = *(*int64)(unsafe.Add(a, uint64(l0+8)))
	if guarded && uint64(bC+104) >= m.MaxMem || !guarded && uint64(bC+104)|(m.MemSize.Load()-uint64(bC+104+8)) >= 1<<48 {
		panic(oob{})
	}
	mO = *(*int64)(unsafe.Add(a, uint64(bC+104)))
	if guarded && uint64(aR) >= m.MaxMem || !guarded && uint64(aR)|(m.MemSize.Load()-uint64(aR+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aR)+8)) = mO
	mP = *(*int64)(unsafe.Add(a, uint64(l0+16)))
	cl = base.I64_extend_i32_s(int32(56))
	mQ = *(*int64)(unsafe.Add(a, uint64(l0+40)))
	if uint64(mP) < uint64(cl+mQ) {
		cO = eq
		goto q
	}
	dQ = m.G1
	if guarded && uint64(dQ) >= m.MaxMem || !guarded && uint64(dQ)|(m.MemSize.Load()-uint64(dQ+8)) >= 1<<48 {
		panic(oob{})
	}
	mR = *(*int64)(unsafe.Add(a, uint64(dQ)))
	if mR&2 != 0 {
		cO = eq
		goto q
	}
	m.StepsLeft = b - 1
	mS = Fn3703(m, bC, g, cl, aR+8)
	a = m.M
	b = m.StepsLeft
	if mS != cl {
		cO = eq
		goto q
	}
	mT = *(*int64)(unsafe.Add(a, uint64(aR)+8))
	*(*int64)(unsafe.Add(a, uint64(bC+104))) = mT
	i4 = l0 + 40
	mU = *(*int64)(unsafe.Add(a, uint64(i4)))
	*(*int64)(unsafe.Add(a, uint64(i4))) = mU + cl
	i5 = l0 + 48
	mV = *(*int64)(unsafe.Add(a, uint64(i5)))
	*(*int64)(unsafe.Add(a, uint64(i5))) = mV + cl
	cO = 1
q:
	m.G0 = aR + 16
	if cO == 0 {
		t = g
		u = F
		v = G
		goto a
	}
	cm = l0 - -64
	if guarded && uint64(cm) >= m.MaxMem || !guarded && uint64(cm)|(m.MemSize.Load()-uint64(cm+4)) >= 1<<48 {
		panic(oob{})
	}
	qM = *(*int32)(unsafe.Add(a, uint64(cm)))
	if qM <= 0 {
		goto W
	}
	ft = 16
	fu = fs
	i6 = 0
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(l0+80)|(m.MemSize.Load()-uint64(l0+80+8)) >= 1<<48 {
		panic(oob{})
	}
	mW = *(*int64)(unsafe.Add(a, uint64(l0+80)))
	aS = 0
	*(*int64)(unsafe.Add(a, uint64(c)+48)) = aS
	*(*int64)(unsafe.Add(a, uint64(c)+96)) = aS
	*(*int64)(unsafe.Add(a, uint64(c)+88)) = aS
	*(*int64)(unsafe.Add(a, uint64(c)+80)) = aS
	*(*int64)(unsafe.Add(a, uint64(c)+72)) = aS
	*(*int64)(unsafe.Add(a, uint64(c)+64)) = aS
	*(*int32)(unsafe.Add(a, uint64(c)+48)) = 1
	*(*int64)(unsafe.Add(a, uint64(c)+56)) = fu
	A = mW + ft
	cn = A - 16
	if guarded && uint64(cn) >= m.MaxMem || !guarded && uint64(cn)|(m.MemSize.Load()-uint64(cn+8)) >= 1<<48 {
		panic(oob{})
	}
	mX = *(*int64)(unsafe.Add(a, uint64(cn)))
	*(*int64)(unsafe.Add(a, uint64(c)+72)) = aS
	*(*int64)(unsafe.Add(a, uint64(c)+64)) = mX
	aT = 8
	if guarded && uint64(A+aT) >= m.MaxMem || !guarded && uint64(A+aT)|(m.MemSize.Load()-uint64(A+aT+8)) >= 1<<48 {
		panic(oob{})
	}
	i7 = *(*int64)(unsafe.Add(a, uint64(A+aT)))
	*(*int64)(unsafe.Add(a, uint64(c)+80)) = i7
	mY = *(*int64)(unsafe.Add(a, uint64(cn)))
	if guarded && uint64(A-aT) >= m.MaxMem || !guarded && uint64(A-aT)|(m.MemSize.Load()-uint64(A-aT+8)) >= 1<<48 {
		panic(oob{})
	}
	mZ = *(*int64)(unsafe.Add(a, uint64(A-aT)))
	*(*int32)(unsafe.Add(a, uint64(c)+52)) = 0
	*(*int64)(unsafe.Add(a, uint64(c)+88)) = mZ - mY
	if guarded && uint64(A) >= m.MaxMem || !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+4)) >= 1<<48 {
		panic(oob{})
	}
	qN = *(*int32)(unsafe.Add(a, uint64(A)))
	fZ = qN << 2 & 4
	*(*int32)(unsafe.Add(a, uint64(c)+52)) = fZ
	i8 = *(*int64)(unsafe.Add(a, uint64(A)))
	if i8&2 != aS {
		goto cs
	}
	k6 = fZ
	i9 = i8
ct:
	if i9&4 != 0 {
		goto cu
	}
cv:
	*(*int64)(unsafe.Add(a, uint64(c)+96)) = 4096
	er = 0
	m1 = m.G0
	aU = m1 - 16
	m.G0 = aU
	ja = *(*int64)(unsafe.Add(a, uint64(l0+56)))
	if ja != 0 {
		goto cw
	}
cx:
	bD = *(*int64)(unsafe.Add(a, uint64(l0+8)))
	if guarded && uint64(bD+104) >= m.MaxMem || !guarded && uint64(bD+104)|(m.MemSize.Load()-uint64(bD+104+8)) >= 1<<48 {
		panic(oob{})
	}
	m2 = *(*int64)(unsafe.Add(a, uint64(bD+104)))
	if guarded && uint64(aU) >= m.MaxMem || !guarded && uint64(aU)|(m.MemSize.Load()-uint64(aU+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aU)+8)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint64(l0+16)))
	co = base.I64_extend_i32_s(int32(56))
	m4 = *(*int64)(unsafe.Add(a, uint64(l0+40)))
	if uint64(m3) < uint64(co+m4) {
		cP = er
		goto r
	}
	dR = m.G1
	if guarded && uint64(dR) >= m.MaxMem || !guarded && uint64(dR)|(m.MemSize.Load()-uint64(dR+8)) >= 1<<48 {
		panic(oob{})
	}
	m5 = *(*int64)(unsafe.Add(a, uint64(dR)))
	if m5&2 != 0 {
		cP = er
		goto r
	}
	m.StepsLeft = b - 1
	m6 = Fn3703(m, bD, c+48, co, aU+8)
	a = m.M
	b = m.StepsLeft
	if m6 != co {
		cP = er
		goto r
	}
	m7 = *(*int64)(unsafe.Add(a, uint64(aU)+8))
	*(*int64)(unsafe.Add(a, uint64(bD+104))) = m7
	jb = l0 + 40
	m8 = *(*int64)(unsafe.Add(a, uint64(jb)))
	*(*int64)(unsafe.Add(a, uint64(jb))) = m8 + co
	jc = l0 + 48
	m9 = *(*int64)(unsafe.Add(a, uint64(jc)))
	*(*int64)(unsafe.Add(a, uint64(jc))) = m9 + co
	cP = 1
r:
	m.G0 = aU + 16
	if cP != 0 {
		goto cy
	}
	t = g
	u = F
	v = G
	goto a
ap:
	fJ = j2
	goto aq
as:
	j5 = fK + 1
	*(*int32)(unsafe.Add(a, uint64(c)+344)) = j5
	o7 = *(*int32)(unsafe.Add(a, _consts[76]))
	fL = o7
	ea = j5
	goto at
ay:
	gh = C
	gi = C
	goto aA
aB:
	gm = 407
	goto aC
aD:
	gn = gj
	goto aE
aF:
	gp = gj
	goto aG
aH:
	fG = z
	fH = z
	f3 = 0
	goto L
aI:
	au = gq
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = c + 16
	gs = int64(*(*int32)(unsafe.Add(a, uint64(c)+344)))
	av = 0
	if gs|av == av {
		goto cA
	}
	eF = gs
	eH = av
	eI = 24
	eK = av
	eL = av
	eM = av
	eE = eF
	eG = eH
	c9 = eI
	eJ = eK
	gt = eL
	gu = eM
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gv = 63
	gw = 0
	bN = 1
	gx = gw - eE&bN
	gy = c9 & gx
	eN = gy + gu
	gz = gt + gx&eJ + base.I64_extend_i32_u(base.B2i32(uint64(eN) < uint64(gy)))
	gA = eG<<(uint(gv)%64) | int64(uint64(eE)>>(uint(bN)%64))
	gB = int64(uint64(eG) >> (uint(bN) % 64))
	if gA|gB != gw {
		eF = gA
		eH = gB
		eI = c9 << (uint(bN) % 64)
		eK = int64(uint64(c9)>>(uint(gv)%64)) | eJ<<(uint(bN)%64)
		eL = gz
		eM = eN
		eE = eF
		eG = eH
		c9 = eI
		eJ = eK
		gt = eL
		gu = eM
		goto cB
	}
	gC = gz
	gD = eN
cC:
	*(*int64)(unsafe.Add(a, uint64(gr))) = gD
	*(*int64)(unsafe.Add(a, uint64(gr)+8)) = gC
	gE = -1
	gF = *(*int64)(unsafe.Add(a, uint64(c)+16))
	gG = gF + 408
	eO = *(*int64)(unsafe.Add(a, uint64(c)+24))
	pd = base.B2i32(eO != 0)
	if eO != 0 {
		goto cD
	}
	gH = gG
cE:
	if uint64(gG) < uint64(gF) {
		goto cF
	}
	gI = gH
cG:
	if eO != 0 {
		goto cH
	}
	gJ = gI
cI:
	m.StepsLeft = b - 1
	aa = Fn3267(m, gJ, 3520)
	a = m.M
	b = m.StepsLeft
	if aa == 0 {
		goto av
	}
	a0 = 8
	if guarded && uint64(au) >= m.MaxMem || !guarded && uint64(au)|(m.MemSize.Load()-uint64(au+8)) >= 1<<48 {
		panic(oob{})
	}
	lh = *(*int64)(unsafe.Add(a, uint64(au)))
	if guarded && uint64(aa+a0) >= m.MaxMem || !guarded && uint64(aa+a0)|(m.MemSize.Load()-uint64(aa+a0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aa+a0))) = lh
	bO = *(*int64)(unsafe.Add(a, uint64(c)+104))
	if guarded && uint64(bO) >= m.MaxMem || !guarded && uint64(bO)|(m.MemSize.Load()-uint64(bO+8)) >= 1<<48 {
		panic(oob{})
	}
	li = *(*int64)(unsafe.Add(a, uint64(bO)))
	if guarded && uint64(aa) >= m.MaxMem || !guarded && uint64(aa)|(m.MemSize.Load()-uint64(aa+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aa))) = li
	*(*int64)(unsafe.Add(a, uint64(bO))) = aa
	if !guarded && uint64(au+a0)|(m.MemSize.Load()-uint64(au+a0+8)) >= 1<<48 {
		panic(oob{})
	}
	gK = *(*int64)(unsafe.Add(a, uint64(au+a0)))
	if gK != 0 {
		au = gK
		goto cz
	}
	gL = *(*int64)(unsafe.Add(a, uint64(c)+104))
	if gL == 0 {
		goto bm
	}
	gM = gL
	goto aJ
cA:
	gC = av
	gD = av
	goto cC
cD:
	gH = 407
	goto cE
cF:
	gI = gE
	goto cG
cH:
	gJ = gE
	goto cI
aP:
	dm = 0
	*(*int64)(unsafe.Add(a, uint64(c)+64)) = dm
	*(*int64)(unsafe.Add(a, uint64(c)+56)) = dm
	*(*int64)(unsafe.Add(a, uint64(c)+48)) = dm
	dn = c + 48
	bQ = 1608
	q = *(*int64)(unsafe.Add(a, uint64(k+bQ)))
	bR = m.G1
	if guarded && uint64(bR+bQ) >= m.MaxMem || !guarded && uint64(bR+bQ)|(m.MemSize.Load()-uint64(bR+bQ+8)) >= 1<<48 {
		panic(oob{})
	}
	lt = *(*int64)(unsafe.Add(a, uint64(bR+bQ)))
	if q == lt {
		goto cJ
	}
cK:
	bS = q + 432
	if guarded && uint64(bS) >= m.MaxMem || !guarded && uint64(bS)|(m.MemSize.Load()-uint64(bS+4)) >= 1<<48 {
		panic(oob{})
	}
	kc = *(*int32)(unsafe.Add(a, uint64(bS)))
	if kc&1 != 0 {
		goto X
	}
	fM = kc
cL:
	gR = c + 56
	if !guarded && uint64(q+440)|(m.MemSize.Load()-uint64(q+440+8)) >= 1<<48 {
		panic(oob{})
	}
	gS = *(*int64)(unsafe.Add(a, uint64(q+440)))
	*(*int64)(unsafe.Add(a, uint64(gR))) = gS
	if !guarded && uint64(q+448)|(m.MemSize.Load()-uint64(q+448+8)) >= 1<<48 {
		panic(oob{})
	}
	gT = *(*int64)(unsafe.Add(a, uint64(q+448)))
	*(*int64)(unsafe.Add(a, uint64(dn))) = gT
	gU = c + 64
	if !guarded && uint64(q+680)|(m.MemSize.Load()-uint64(q+680+8)) >= 1<<48 {
		panic(oob{})
	}
	gV = *(*int64)(unsafe.Add(a, uint64(q+680)))
	*(*int64)(unsafe.Add(a, uint64(gU))) = gV
	aF = q + 16
	if guarded && uint64(aF) >= m.MaxMem || !guarded && uint64(aF)|(m.MemSize.Load()-uint64(aF+8)) >= 1<<48 {
		panic(oob{})
	}
	gW = *(*int64)(unsafe.Add(a, uint64(aF)))
	if gW != aF {
		goto cM
	}
cN:
	pn = *(*int32)(unsafe.Add(a, uint64(q+432)))
	if fM == pn {
		goto cO
	}
	eP = q + 436
	m.StepsLeft = b - 1
	g4 = Fn1365(m, eP)
	a = m.M
	b = m.StepsLeft
	g5 = c + 56
	g6 = *(*int64)(unsafe.Add(a, uint64(q+440)))
	*(*int64)(unsafe.Add(a, uint64(g5))) = g6
	g7 = *(*int64)(unsafe.Add(a, uint64(q+448)))
	*(*int64)(unsafe.Add(a, uint64(dn))) = g7
	g8 = c + 64
	g9 = *(*int64)(unsafe.Add(a, uint64(q+680)))
	*(*int64)(unsafe.Add(a, uint64(g8))) = g9
	ha = *(*int64)(unsafe.Add(a, uint64(q+16)))
	if ha == aF {
		do = eP
		eQ = g4
		goto Y
	}
	hb = g6
	x = ha
	hc = g7
	hd = g9
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(x+48) >= m.MaxMem || !guarded && uint64(x+48)|(m.MemSize.Load()-uint64(x+48+8)) >= 1<<48 {
		panic(oob{})
	}
	ly = *(*int64)(unsafe.Add(a, uint64(x+48)))
	if !guarded && uint64(x+56)|(m.MemSize.Load()-uint64(x+56+8)) >= 1<<48 {
		panic(oob{})
	}
	lz = *(*int64)(unsafe.Add(a, uint64(x+56)))
	he = hc + lz
	*(*int64)(unsafe.Add(a, uint64(dn))) = he
	hf = hb + ly
	*(*int64)(unsafe.Add(a, uint64(g5))) = hf
	if guarded && uint64(x-1024) >= m.MaxMem || !guarded && uint64(x-1024)|(m.MemSize.Load()-uint64(x-1024+8)) >= 1<<48 {
		panic(oob{})
	}
	lA = *(*int64)(unsafe.Add(a, uint64(x-1024)))
	hg = hd + lA
	*(*int64)(unsafe.Add(a, uint64(g8))) = hg
	if guarded && uint64(x) >= m.MaxMem || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+8)) >= 1<<48 {
		panic(oob{})
	}
	hh = *(*int64)(unsafe.Add(a, uint64(x)))
	if hh != aF {
		hb = hf
		x = hh
		hc = he
		hd = hg
		goto cP
	}
	do = eP
	eQ = g4
Y:
	if do != 0 {
		goto cQ
	}
cR:
	bm = c + 416
	bT = *(*int64)(unsafe.Add(a, uint64(c)+56))
	eR = 0
	if eR < bT {
		goto cS
	}
	if 0 <= bT {
		eS = eR
		eT = eR
		goto Z
	}
	hk = -1
	hl = bT ^ hk
	hm = 1000000000
	hn = base.I64_div_u_s(hl, hm)
	eS = hn ^ hk
	eT = hn*hm - hl + 999999999
Z:
	if !guarded && uint64(bm)|(m.MemSize.Load()-uint64(bm+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bm))) = eS
	po = base.I32_div_u_s(base.I32_wrap_i64(eT), int32(1000))
	if !guarded && uint64(bm)|(m.MemSize.Load()-uint64(bm+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bm)+8)) = base.I64_extend_i32_u(po)
	lB = *(*int64)(unsafe.Add(a, uint64(c)+424))
	if !guarded && uint64(d+72)|(m.MemSize.Load()-uint64(d+72+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+72))) = lB
	lC = *(*int64)(unsafe.Add(a, uint64(c)+416))
	if guarded && uint64(d - -64) >= m.MaxMem || !guarded && uint64(d - -64)|(m.MemSize.Load()-uint64(d - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d - -64))) = lC
	ho = c + 416
	bU = *(*int64)(unsafe.Add(a, uint64(c)+48))
	eU = 0
	if eU < bU {
		goto cT
	}
	if 0 <= bU {
		eV = eU
		eW = eU
		goto aa
	}
	hr = -1
	hs = bU ^ hr
	ht = 1000000000
	hu = base.I64_div_u_s(hs, ht)
	eV = hu ^ hr
	eW = hu*ht - hs + 999999999
aa:
	*(*int64)(unsafe.Add(a, uint64(ho))) = eV
	pp = base.I32_div_u_s(base.I32_wrap_i64(eW), int32(1000))
	*(*int64)(unsafe.Add(a, uint64(ho)+8)) = base.I64_extend_i32_u(pp)
	lD = *(*int64)(unsafe.Add(a, uint64(c)+424))
	if !guarded && uint64(aE)|(m.MemSize.Load()-uint64(aE+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aE)+8)) = lD
	lE = *(*int64)(unsafe.Add(a, uint64(c)+416))
	*(*int64)(unsafe.Add(a, uint64(aE))) = lE
	goto aS
cJ:
	m.StepsLeft = b - 1
	lu = Fn940(m, bR)
	a = m.M
	b = m.StepsLeft
	goto cK
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn164(m)
	a = m.M
	b = m.StepsLeft
	kd = *(*int32)(unsafe.Add(a, uint64(bS)))
	if kd&1 != 0 {
		goto X
	}
	fM = kd
	goto cL
cM:
	gX = gS
	w = gW
	gY = gT
	gZ = gV
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(w+48) >= m.MaxMem || !guarded && uint64(w+48)|(m.MemSize.Load()-uint64(w+48+8)) >= 1<<48 {
		panic(oob{})
	}
	lv = *(*int64)(unsafe.Add(a, uint64(w+48)))
	if !guarded && uint64(w+56)|(m.MemSize.Load()-uint64(w+56+8)) >= 1<<48 {
		panic(oob{})
	}
	lw = *(*int64)(unsafe.Add(a, uint64(w+56)))
	g0 = gY + lw
	*(*int64)(unsafe.Add(a, uint64(dn))) = g0
	g1 = gX + lv
	*(*int64)(unsafe.Add(a, uint64(gR))) = g1
	if guarded && uint64(w-1024) >= m.MaxMem || !guarded && uint64(w-1024)|(m.MemSize.Load()-uint64(w-1024+8)) >= 1<<48 {
		panic(oob{})
	}
	lx = *(*int64)(unsafe.Add(a, uint64(w-1024)))
	g2 = gZ + lx
	*(*int64)(unsafe.Add(a, uint64(gU))) = g2
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+8)) >= 1<<48 {
		panic(oob{})
	}
	g3 = *(*int64)(unsafe.Add(a, uint64(w)))
	if g3 != aF {
		gX = g1
		w = g3
		gY = g0
		gZ = g2
		goto cU
	}
	goto cN
cO:
	do = dm
	eQ = base.I64_extend_i32_u(fM)
	goto Y
cQ:
	m.StepsLeft = b - 1
	Fn1368(m, do, eQ)
	a = m.M
	b = m.StepsLeft
	goto cR
cS:
	hi = 1000000000
	hj = base.I64_div_u_s(bT, hi)
	eS = hj
	eT = bT - hj*hi
	goto Z
cT:
	hp = 1000000000
	hq = base.I64_div_u_s(bU, hp)
	eV = hq
	eW = bU - hq*hp
	goto aa
aQ:
	hw = 1000000000
	hx = base.I64_div_u_s(bW, hw)
	eY = hx
	eZ = bW - hx*hw
	goto O
aR:
	hD = 1000000000
	hE = base.I64_div_u_s(bV, hD)
	e1 = hE
	e2 = bV - hE*hD
	goto P
aT:
	hL = 1000000000
	hM = base.I64_div_u_s(bX, hL)
	e4 = hM
	e5 = bX - hM*hL
	goto Q
aU:
	hS = 1000000000
	hT = base.I64_div_u_s(bY, hS)
	e7 = hT
	e8 = bY - hT*hS
	goto R
aV:
	kg = ke
	goto aW
aX:
	m.StepsLeft = b - 1
	fa = Fn3277(m, e9, 3520, -1)
	a = m.M
	b = m.StepsLeft
	if fa == 0 {
		goto A
	}
	lP = *(*int64)(unsafe.Add(a, uint64(ab)))
	h1 = fa
	fb = fa
	h2 = lP
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn3244(m, h1)
	a = m.M
	b = m.StepsLeft
	goto A
a1:
	lR = *(*int64)(unsafe.Add(a, uint64(af)))
	m.StepsLeft = b - 1
	pz = m.T0[h5].(func(*base.Module, int64, int64, int32) int32)(m, lR, b0, 1)
	a = m.M
	b = m.StepsLeft
	goto a2
a4:
	lT = *(*int64)(unsafe.Add(a, uint64(af)))
	m.StepsLeft = b - 1
	pB = m.T0[h8].(func(*base.Module, int64, int64, int32) int32)(m, lT, h, 1)
	a = m.M
	b = m.StepsLeft
	goto a5
a6:
	lU = *(*int64)(unsafe.Add(a, uint64(af)))
	m.StepsLeft = b - 1
	pC = m.T0[h9].(func(*base.Module, int64, int64) int32)(m, lU, h)
	a = m.M
	b = m.StepsLeft
	if pC <= 0 {
		eg = bd
		goto C
	}
	goto a7
a8:
	cG = -95
	goto D
a9:
	cG = -12
	goto D
ba:
	m.StepsLeft = b - 1
	Fn3244(m, b1)
	a = m.M
	b = m.StepsLeft
	cG = fN
	goto D
bb:
	if !guarded && m.MemSize.Load() < uint64(_consts[90]) {
		panic(oob{})
	}
	pG = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if pG != 0 {
		goto B
	}
	pH = 1
	*(*uint8)(unsafe.Add(a, _consts[91])) = uint8(pH)
	ic = 0
	m.StepsLeft = b - 1
	Fn322(m, 292089, 1761, ic, ic)
	a = m.M
	b = m.StepsLeft
	goto B
bc:
	*(*int32)(unsafe.Add(a, uint64(d+400))) = 1
	goto bd
be:
	id = 292105
	if !guarded && m.MemSize.Load() < uint64(_consts[82]) {
		panic(oob{})
	}
	pI = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	if pI != 0 {
		aG = id
		goto E
	}
	ig = id
	km = 1768
	b4 = 2274793
	goto bk
bf:
	fe = 292084
	goto bg
bi:
	if uint32(fO) < uint32(kj) {
		goto cV
	}
	kk = 1
cW:
	kl = kk
	goto bj
cV:
	kk = -1
	goto cW
bn:
	kq = kp
	goto bo
bq:
	base.MemoryFill64(m, bo+(L-bp), int32(0), bp)
	goto br
bs:
	if guarded {
		if uint64(e)+56 >= m.MaxMem {
			panic(oob{})
		}
	}
	fg = iq
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = e + fg
	dt = ds + 56
	if !guarded && uint64(dt)|(m.MemSize.Load()-uint64(dt+1)) >= 1<<48 {
		panic(oob{})
	}
	pN = int32(*(*uint8)(unsafe.Add(a, uint64(dt))))
	if pN == 0 {
		goto cY
	}
cZ:
	du = ds + 57
	if !guarded && uint64(du)|(m.MemSize.Load()-uint64(du+1)) >= 1<<48 {
		panic(oob{})
	}
	pP = int32(*(*uint8)(unsafe.Add(a, uint64(du))))
	if pP == 0 {
		goto c0
	}
c1:
	dv = ds + 58
	if !guarded && uint64(dv)|(m.MemSize.Load()-uint64(dv+1)) >= 1<<48 {
		panic(oob{})
	}
	pR = int32(*(*uint8)(unsafe.Add(a, uint64(dv))))
	if pR == 0 {
		goto c2
	}
c3:
	dw = ds + 59
	if !guarded && uint64(dw)|(m.MemSize.Load()-uint64(dw+1)) >= 1<<48 {
		panic(oob{})
	}
	pT = int32(*(*uint8)(unsafe.Add(a, uint64(dw))))
	if pT == 0 {
		goto c4
	}
c5:
	fh = fg + 4
	if L&124 != fh {
		fg = fh
		goto cX
	}
	if ip == 0 {
		goto T
	}
	fi = fh
	goto bt
cY:
	pO = 32
	*(*uint8)(unsafe.Add(a, uint64(dt))) = uint8(pO)
	goto cZ
c0:
	pQ = 32
	*(*uint8)(unsafe.Add(a, uint64(du))) = uint8(pQ)
	goto c1
c2:
	pS = 32
	*(*uint8)(unsafe.Add(a, uint64(dv))) = uint8(pS)
	goto c3
c4:
	pU = 32
	*(*uint8)(unsafe.Add(a, uint64(dw))) = uint8(pU)
	goto c5
bv:
	pW = 32
	*(*uint8)(unsafe.Add(a, uint64(bq))) = uint8(pW)
	goto bw
bB:
	p5 = 0
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e))) = uint8(p5)
	cL = kr
	goto bT
bC:
	bv = int64(uint64(b7) >> 16)
	goto bD
bE:
	bw = int64(uint64(bv) >> 8)
	goto bF
bG:
	bx = int64(uint64(bw) >> 4)
	goto bH
bI:
	iy = int64(uint64(bx) >> 2)
	goto bJ
bK:
	fP = 16
	goto bL
bM:
	fQ = fP | 8
	goto bN
bO:
	fR = fQ | 4
	goto bP
bQ:
	kx = fR | 2
	goto bR
bV:
	if !guarded && m.MemSize.Load() < uint64(_consts[83]) {
		panic(oob{})
	}
	qj = *(*int32)(unsafe.Add(a, _consts[84]))
	if guarded && uint64(H) >= m.MaxMem || !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+4)) >= 1<<48 {
		panic(oob{})
	}
	qk = *(*int32)(unsafe.Add(a, uint64(H)))
	if !guarded && uint64(H+4)|(m.MemSize.Load()-uint64(H+4+4)) >= 1<<48 {
		panic(oob{})
	}
	ql = *(*int32)(unsafe.Add(a, uint64(H+4)))
	kG = qk + (P - ql)
	if kG == -1 {
		goto c6
	}
	kH = kG
c7:
	kI = kH
	goto bW
ab:
	if be == 1 {
		goto b
	}
	kC = *(*int32)(unsafe.Add(a, uint64(i+16)))
	if uint32(P) < uint32(kC) {
		goto ac
	}
	qe = *(*int32)(unsafe.Add(a, uint64(i+20)))
	if uint32(kC+qe-1) < uint32(P) {
		goto ac
	}
	H = i + 12
	goto e
bU:
	if be == 0 {
		goto b
	}
	if guarded && uint64(i+4) >= m.MaxMem || !guarded && uint64(i+4)|(m.MemSize.Load()-uint64(i+4+4)) >= 1<<48 {
		panic(oob{})
	}
	kA = *(*int32)(unsafe.Add(a, uint64(i+4)))
	if uint32(P) < uint32(kA) {
		goto ab
	}
	qd = *(*int32)(unsafe.Add(a, uint64(i+8)))
	if uint32(kA+qd-1) < uint32(P) {
		goto ab
	}
	H = i
	goto e
ac:
	if be == 2 {
		goto b
	}
	kD = *(*int32)(unsafe.Add(a, uint64(i+28)))
	if uint32(P) < uint32(kD) {
		goto c8
	}
	qf = *(*int32)(unsafe.Add(a, uint64(i+32)))
	if !(uint32(kD+qf-1) < uint32(P)) {
		H = i + 24
		goto e
	}
c8:
	if be == 3 {
		goto b
	}
	kE = *(*int32)(unsafe.Add(a, uint64(i+40)))
	if uint32(P) < uint32(kE) {
		goto c9
	}
	qg = *(*int32)(unsafe.Add(a, uint64(i+44)))
	if !(uint32(kE+qg-1) < uint32(P)) {
		H = i + 36
		goto e
	}
c9:
	if be == 4 {
		goto b
	}
	kF = *(*int32)(unsafe.Add(a, uint64(i+52)))
	if uint32(P) < uint32(kF) {
		goto b
	}
	qh = *(*int32)(unsafe.Add(a, uint64(i+56)))
	if uint32(kF+qh-1) < uint32(P) {
		goto b
	}
	H = i + 48
	goto e
c6:
	kH = qj
	goto c7
bY:
	if !guarded && m.MemSize.Load() < uint64(_consts[85]) {
		panic(oob{})
	}
	qs = *(*int32)(unsafe.Add(a, _consts[83]))
	if guarded && uint64(I) >= m.MaxMem || !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+4)) >= 1<<48 {
		panic(oob{})
	}
	qt = *(*int32)(unsafe.Add(a, uint64(I)))
	if !guarded && uint64(I+4)|(m.MemSize.Load()-uint64(I+4+4)) >= 1<<48 {
		panic(oob{})
	}
	qu = *(*int32)(unsafe.Add(a, uint64(I+4)))
	kP = qt + (Q - qu)
	if kP == -1 {
		goto da
	}
	kQ = kP
db:
	kR = kQ
	goto bZ
ad:
	if bf == 1 {
		goto c
	}
	kL = *(*int32)(unsafe.Add(a, uint64(j+80)))
	if uint32(Q) < uint32(kL) {
		goto ae
	}
	qn = *(*int32)(unsafe.Add(a, uint64(j+84)))
	if uint32(kL+qn-1) < uint32(Q) {
		goto ae
	}
	I = j + 76
	goto f
bX:
	if bf == 0 {
		goto c
	}
	if guarded && uint64(j+68) >= m.MaxMem || !guarded && uint64(j+68)|(m.MemSize.Load()-uint64(j+68+4)) >= 1<<48 {
		panic(oob{})
	}
	kJ = *(*int32)(unsafe.Add(a, uint64(j+68)))
	if uint32(Q) < uint32(kJ) {
		goto ad
	}
	qm = *(*int32)(unsafe.Add(a, uint64(j+72)))
	if uint32(kJ+qm-1) < uint32(Q) {
		goto ad
	}
	I = j - -64
	goto f
ae:
	if bf == 2 {
		goto c
	}
	kM = *(*int32)(unsafe.Add(a, uint64(j+92)))
	if uint32(Q) < uint32(kM) {
		goto dc
	}
	qo = *(*int32)(unsafe.Add(a, uint64(j+96)))
	if !(uint32(kM+qo-1) < uint32(Q)) {
		I = j + 88
		goto f
	}
dc:
	if bf == 3 {
		goto c
	}
	kN = *(*int32)(unsafe.Add(a, uint64(j+104)))
	if uint32(Q) < uint32(kN) {
		goto dd
	}
	qp = *(*int32)(unsafe.Add(a, uint64(j+108)))
	if !(uint32(kN+qp-1) < uint32(Q)) {
		I = j + 100
		goto f
	}
dd:
	if bf == 4 {
		goto c
	}
	kO = *(*int32)(unsafe.Add(a, uint64(j+116)))
	if uint32(Q) < uint32(kO) {
		goto c
	}
	qq = *(*int32)(unsafe.Add(a, uint64(j+120)))
	if uint32(kO+qq-1) < uint32(Q) {
		goto c
	}
	I = j + 112
	goto f
da:
	kQ = qs
	goto db
b5:
	qv = 0
	if guarded && uint64(l+ar) >= m.MaxMem || !guarded && uint64(l+ar)|(m.MemSize.Load()-uint64(l+ar+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l+ar))) = uint8(qv)
	if guarded && uint64(N+ar) >= m.MaxMem || !guarded && uint64(N+ar)|(m.MemSize.Load()-uint64(N+ar+1)) >= 1<<48 {
		panic(oob{})
	}
	qw = int32(*(*uint8)(unsafe.Add(a, uint64(N+ar))))
	if qw != 0 {
		goto de
	}
	iI = ar
df:
	bz = iI
	goto G
b2:
	iB = int64(uint64((fl-1)&(fl^-1)) >> 7)
	if guarded && uint64(l+r) >= m.MaxMem || !guarded && uint64(l+r)|(m.MemSize.Load()-uint64(l+r+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l+r))) = iB & ca
	bz = int64(uint64(iB*283686952306184)>>56) + r
	goto G
b3:
	if guarded && uint64(l+r) >= m.MaxMem || !guarded && uint64(l+r)|(m.MemSize.Load()-uint64(l+r+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l+r))) = ca & 72057594037927935
	bz = -7
	goto G
de:
	iI = -7
	goto df
U:
	if !guarded && m.MemSize.Load() < uint64(_consts[92]) {
		panic(oob{})
	}
	qH = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if qH != 0 {
		goto o
	}
	qI = 1
	*(*uint8)(unsafe.Add(a, _consts[81])) = uint8(qI)
	*(*int32)(unsafe.Add(a, uint64(c))) = k4
	mA = m.G0
	iV = 16
	bA = mA - iV
	m.G0 = bA
	if guarded && uint64(bA) >= m.MaxMem || !guarded && uint64(bA)|(m.MemSize.Load()-uint64(bA+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bA)+8)) = c
	m.StepsLeft = b - 1
	Fn1424(m, 292118, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = bA + iV
	goto o
cb:
	dM = cg
	fY = k1
	eo = 0
	goto cg
cd:
	if ch != -36 {
		dL = aP
		fr = E
		fX = cM
		en = em
		goto V
	}
	m.StepsLeft = b - 1
	Fn3244(m, D)
	a = m.M
	b = m.StepsLeft
	fW = int32(uint32(fV*5) >> 2)
	qE = *(*int32)(unsafe.Add(a, _consts[87]))
	if uint32(fW) < uint32(qE) {
		kZ = fW
		goto ca
	}
	k4 = fW
	goto U
ce:
	base.MemoryCopy64(m, aP, ch, fq)
	goto cf
ch:
	iR = base.I64_extend_i32_u((fY - eo) * 24)
	iS = dM - cg
	if iS != 0 {
		goto dg
	}
dh:
	iT = dM - iR
	goto ci
dg:
	base.MemoryCopy64(m, cg-iR, cg, iS)
	goto dh
ck:
	iX = 0
	t = iX
	u = iX
	v = G
	goto a
cl:
	if !guarded && uint64(l0+72)|(m.MemSize.Load()-uint64(l0+72+8)) >= 1<<48 {
		panic(oob{})
	}
	mC = *(*int64)(unsafe.Add(a, uint64(l0+72)))
	mD = *(*int64)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	s = Fn3269(m, mD, 3264, 64)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		ba = 0
		if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+48)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(s)+40)) = ba
		*(*int64)(unsafe.Add(a, uint64(s))) = ba
		*(*int64)(unsafe.Add(a, uint64(s)+8)) = ba
		*(*int64)(unsafe.Add(a, uint64(s)+16)) = ba
		*(*int64)(unsafe.Add(a, uint64(s)+24)) = ba
		if !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+56)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(s)+48)) = ba
		if !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+64)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(s)+56)) = ba
		*(*int32)(unsafe.Add(a, uint64(s+44))) = d9
		*(*int64)(unsafe.Add(a, uint64(s+32))) = 1
		qJ = 0
		*(*uint16)(unsafe.Add(a, uint64(c)+414)) = uint16(qJ)
		*(*int32)(unsafe.Add(a, uint64(c)+410)) = 65600
		*(*int64)(unsafe.Add(a, uint64(c)+392)) = mC + fs
		F = s
		goto cm
	}
	t = g
	u = 0
	v = G
	goto a
cn:
	m.StepsLeft = b - 1
	qK = Fn5022(m, l0, i0)
	a = m.M
	b = m.StepsLeft
	if qK != 0 {
		*(*int64)(unsafe.Add(a, uint64(l0+56))) = 0
		goto co
	}
	cN = ep
	goto p
cp:
	m.StepsLeft = b - 1
	qL = Fn5022(m, l0, i3)
	a = m.M
	b = m.StepsLeft
	if qL != 0 {
		*(*int64)(unsafe.Add(a, uint64(l0+56))) = 0
		goto cq
	}
	cO = eq
	goto q
W:
	je = c + 184
	jf = c + 160
	nb = *(*int64)(unsafe.Add(a, uint64(c)+104))
	B = nb
	k7 = 1
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = B + 408
	cQ = 0
	nc = m.G0
	R = nc - 16
	m.G0 = R
	if guarded && uint64(cp) >= m.MaxMem || !guarded && uint64(cp)|(m.MemSize.Load()-uint64(cp+8)) >= 1<<48 {
		panic(oob{})
	}
	nd = *(*int64)(unsafe.Add(a, uint64(cp)))
	m.StepsLeft = b - 1
	ne = Fn15858(m, nd)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(R) >= m.MaxMem || !guarded && uint64(R)|(m.MemSize.Load()-uint64(R+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(R)+4)) = base.I32_wrap_i64(ne) + 1
	if !guarded && uint64(B+416)|(m.MemSize.Load()-uint64(B+416+8)) >= 1<<48 {
		panic(oob{})
	}
	nf = *(*int64)(unsafe.Add(a, uint64(B+416)))
	if !guarded && uint64(R)|(m.MemSize.Load()-uint64(R+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(R)+8)) = base.I64_rotl(nf, int64(32))
	m.StepsLeft = b - 1
	qP = Fn5021(m, l0, R+4, 12)
	a = m.M
	b = m.StepsLeft
	if qP == cQ {
		cR = cQ
		goto s
	}
	ng = *(*int64)(unsafe.Add(a, uint64(cp)))
	qQ = *(*int32)(unsafe.Add(a, uint64(R)+4))
	m.StepsLeft = b - 1
	qR = Fn5021(m, l0, ng, qQ)
	a = m.M
	b = m.StepsLeft
	if qR == 0 {
		cR = cQ
		goto s
	}
	m.StepsLeft = b - 1
	qS = Fn5023(m, l0)
	a = m.M
	b = m.StepsLeft
	if qS == 0 {
		cR = cQ
		goto s
	}
	if !guarded && uint64(B+424)|(m.MemSize.Load()-uint64(B+424+8)) >= 1<<48 {
		panic(oob{})
	}
	nh = *(*int64)(unsafe.Add(a, uint64(B+424)))
	qT = *(*int32)(unsafe.Add(a, uint64(B+420)))
	m.StepsLeft = b - 1
	qU = Fn5021(m, l0, nh, qT)
	a = m.M
	b = m.StepsLeft
	if qU == 0 {
		cR = cQ
		goto s
	}
	m.StepsLeft = b - 1
	qV = Fn5023(m, l0)
	a = m.M
	b = m.StepsLeft
	cR = base.B2i32(qV != 0)
s:
	m.G0 = R + 16
	if cR == 0 {
		t = g
		u = F
		v = G
		goto a
	}
	if k7&1 == 0 {
		goto af
	}
	cS = 0
	ni = m.G0
	S = ni - 16
	m.G0 = S
	nj = *(*int64)(unsafe.Add(a, uint64(f4)))
	m.StepsLeft = b - 1
	nk = Fn15858(m, nj)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(S) >= m.MaxMem || !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(S)+4)) = base.I32_wrap_i64(nk) + 1
	nl = *(*int64)(unsafe.Add(a, uint64(c+120)))
	if !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(S)+8)) = base.I64_rotl(nl, int64(32))
	m.StepsLeft = b - 1
	qW = Fn5021(m, l0, S+4, 12)
	a = m.M
	b = m.StepsLeft
	if qW == cS {
		cT = cS
		goto t
	}
	nm = *(*int64)(unsafe.Add(a, uint64(f4)))
	qX = *(*int32)(unsafe.Add(a, uint64(S)+4))
	m.StepsLeft = b - 1
	qY = Fn5021(m, l0, nm, qX)
	a = m.M
	b = m.StepsLeft
	if qY == 0 {
		cT = cS
		goto t
	}
	m.StepsLeft = b - 1
	qZ = Fn5023(m, l0)
	a = m.M
	b = m.StepsLeft
	if qZ == 0 {
		cT = cS
		goto t
	}
	nn = *(*int64)(unsafe.Add(a, uint64(c+128)))
	q0 = *(*int32)(unsafe.Add(a, uint64(c+124)))
	m.StepsLeft = b - 1
	q1 = Fn5021(m, l0, nn, q0)
	a = m.M
	b = m.StepsLeft
	if q1 == 0 {
		cT = cS
		goto t
	}
	m.StepsLeft = b - 1
	q2 = Fn5023(m, l0)
	a = m.M
	b = m.StepsLeft
	cT = base.B2i32(q2 != 0)
t:
	m.G0 = S + 16
	if cT == 0 {
		t = g
		u = F
		v = G
		goto a
	}
	cU = 0
	no = m.G0
	T = no - 16
	m.G0 = T
	np = *(*int64)(unsafe.Add(a, uint64(iM)))
	m.StepsLeft = b - 1
	nq = Fn15858(m, np)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(T) >= m.MaxMem || !guarded && uint64(T)|(m.MemSize.Load()-uint64(T+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(T)+4)) = base.I32_wrap_i64(nq) + 1
	nr = *(*int64)(unsafe.Add(a, uint64(c+144)))
	if !guarded && uint64(T)|(m.MemSize.Load()-uint64(T+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(T)+8)) = base.I64_rotl(nr, int64(32))
	m.StepsLeft = b - 1
	q3 = Fn5021(m, l0, T+4, 12)
	a = m.M
	b = m.StepsLeft
	if q3 == cU {
		cV = cU
		goto u
	}
	ns = *(*int64)(unsafe.Add(a, uint64(iM)))
	q4 = *(*int32)(unsafe.Add(a, uint64(T)+4))
	m.StepsLeft = b - 1
	q5 = Fn5021(m, l0, ns, q4)
	a = m.M
	b = m.StepsLeft
	if q5 == 0 {
		cV = cU
		goto u
	}
	m.StepsLeft = b - 1
	q6 = Fn5023(m, l0)
	a = m.M
	b = m.StepsLeft
	if q6 == 0 {
		cV = cU
		goto u
	}
	nt = *(*int64)(unsafe.Add(a, uint64(c+152)))
	q7 = *(*int32)(unsafe.Add(a, uint64(c+148)))
	m.StepsLeft = b - 1
	q8 = Fn5021(m, l0, nt, q7)
	a = m.M
	b = m.StepsLeft
	if q8 == 0 {
		cV = cU
		goto u
	}
	m.StepsLeft = b - 1
	q9 = Fn5023(m, l0)
	a = m.M
	b = m.StepsLeft
	cV = base.B2i32(q9 != 0)
u:
	m.G0 = T + 16
	if cV == 0 {
		t = g
		u = F
		v = G
		goto a
	}
	cW = 0
	nu = m.G0
	U = nu - 16
	m.G0 = U
	nv = *(*int64)(unsafe.Add(a, uint64(jf)))
	m.StepsLeft = b - 1
	nw = Fn15858(m, nv)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(U) >= m.MaxMem || !guarded && uint64(U)|(m.MemSize.Load()-uint64(U+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(U)+4)) = base.I32_wrap_i64(nw) + 1
	nx = *(*int64)(unsafe.Add(a, uint64(c+168)))
	if !guarded && uint64(U)|(m.MemSize.Load()-uint64(U+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(U)+8)) = base.I64_rotl(nx, int64(32))
	m.StepsLeft = b - 1
	ra = Fn5021(m, l0, U+4, 12)
	a = m.M
	b = m.StepsLeft
	if ra == cW {
		cX = cW
		goto v
	}
	ny = *(*int64)(unsafe.Add(a, uint64(jf)))
	rb = *(*int32)(unsafe.Add(a, uint64(U)+4))
	m.StepsLeft = b - 1
	rc = Fn5021(m, l0, ny, rb)
	a = m.M
	b = m.StepsLeft
	if rc == 0 {
		cX = cW
		goto v
	}
	m.StepsLeft = b - 1
	rd = Fn5023(m, l0)
	a = m.M
	b = m.StepsLeft
	if rd == 0 {
		cX = cW
		goto v
	}
	nz = *(*int64)(unsafe.Add(a, uint64(c+176)))
	re = *(*int32)(unsafe.Add(a, uint64(c+172)))
	m.StepsLeft = b - 1
	rf = Fn5021(m, l0, nz, re)
	a = m.M
	b = m.StepsLeft
	if rf == 0 {
		cX = cW
		goto v
	}
	m.StepsLeft = b - 1
	rg = Fn5023(m, l0)
	a = m.M
	b = m.StepsLeft
	cX = base.B2i32(rg != 0)
v:
	m.G0 = U + 16
	if cX == 0 {
		t = g
		u = F
		v = G
		goto a
	}
	nA = *(*int64)(unsafe.Add(a, uint64(c)+200))
	if nA == 0 {
		goto af
	}
	cY = 0
	nB = m.G0
	V = nB - 16
	m.G0 = V
	nC = *(*int64)(unsafe.Add(a, uint64(je)))
	m.StepsLeft = b - 1
	nD = Fn15858(m, nC)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(V) >= m.MaxMem || !guarded && uint64(V)|(m.MemSize.Load()-uint64(V+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(V)+4)) = base.I32_wrap_i64(nD) + 1
	nE = *(*int64)(unsafe.Add(a, uint64(c+192)))
	if !guarded && uint64(V)|(m.MemSize.Load()-uint64(V+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(V)+8)) = base.I64_rotl(nE, int64(32))
	m.StepsLeft = b - 1
	rh = Fn5021(m, l0, V+4, 12)
	a = m.M
	b = m.StepsLeft
	if rh == cY {
		cZ = cY
		goto w
	}
	nF = *(*int64)(unsafe.Add(a, uint64(je)))
	ri = *(*int32)(unsafe.Add(a, uint64(V)+4))
	m.StepsLeft = b - 1
	rj = Fn5021(m, l0, nF, ri)
	a = m.M
	b = m.StepsLeft
	if rj == 0 {
		cZ = cY
		goto w
	}
	m.StepsLeft = b - 1
	rk = Fn5023(m, l0)
	a = m.M
	b = m.StepsLeft
	if rk == 0 {
		cZ = cY
		goto w
	}
	nG = *(*int64)(unsafe.Add(a, uint64(c+200)))
	rl = *(*int32)(unsafe.Add(a, uint64(c+196)))
	m.StepsLeft = b - 1
	rm = Fn5021(m, l0, nG, rl)
	a = m.M
	b = m.StepsLeft
	if rm == 0 {
		cZ = cY
		goto w
	}
	m.StepsLeft = b - 1
	rn = Fn5023(m, l0)
	a = m.M
	b = m.StepsLeft
	cZ = base.B2i32(rn != 0)
w:
	m.G0 = V + 16
	if cZ == 0 {
		t = g
		u = F
		v = G
		goto a
	}
af:
	k8 = *(*int32)(unsafe.Add(a, uint64(c)+344))
	if 2 <= k8 {
		goto dj
	}
dk:
	if guarded && uint64(B) >= m.MaxMem || !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+8)) >= 1<<48 {
		panic(oob{})
	}
	ji = *(*int64)(unsafe.Add(a, uint64(B)))
	if ji != 0 {
		B = ji
		k7 = 0
		goto di
	}
	nO = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	*(*int64)(unsafe.Add(a, uint64(l0+56))) = fs - nO
	cq = l0 - -64
	if guarded && uint64(cq) >= m.MaxMem || !guarded && uint64(cq)|(m.MemSize.Load()-uint64(cq+4)) >= 1<<48 {
		panic(oob{})
	}
	rw = *(*int32)(unsafe.Add(a, uint64(cq)))
	if 0 < rw {
		goto dl
	}
dm:
	if j3 != 65535 {
		t = g
		u = F
		v = G
		goto a
	}
	oS = m.G0
	aY = oS - 16
	m.G0 = aY
	jR = *(*int64)(unsafe.Add(a, uint64(l0+56)))
	if jR != 0 {
		goto dn
	}
do:
	bJ = *(*int64)(unsafe.Add(a, uint64(l0+8)))
	if guarded && uint64(bJ+104) >= m.MaxMem || !guarded && uint64(bJ+104)|(m.MemSize.Load()-uint64(bJ+104+8)) >= 1<<48 {
		panic(oob{})
	}
	oT = *(*int64)(unsafe.Add(a, uint64(bJ+104)))
	if guarded && uint64(aY) >= m.MaxMem || !guarded && uint64(aY)|(m.MemSize.Load()-uint64(aY+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aY)+8)) = oT
	oU = *(*int64)(unsafe.Add(a, uint64(l0+16)))
	cA = base.I64_extend_i32_s(int32(64))
	oV = *(*int64)(unsafe.Add(a, uint64(l0+40)))
	if uint64(oU) < uint64(cA+oV) {
		goto x
	}
	d8 = m.G1
	if guarded && uint64(d8) >= m.MaxMem || !guarded && uint64(d8)|(m.MemSize.Load()-uint64(d8+8)) >= 1<<48 {
		panic(oob{})
	}
	oW = *(*int64)(unsafe.Add(a, uint64(d8)))
	if oW&2 != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	oX = Fn3703(m, bJ, F, cA, aY+8)
	a = m.M
	b = m.StepsLeft
	if oX != cA {
		goto x
	}
	oY = *(*int64)(unsafe.Add(a, uint64(aY)+8))
	*(*int64)(unsafe.Add(a, uint64(bJ+104))) = oY
	jS = l0 + 40
	oZ = *(*int64)(unsafe.Add(a, uint64(jS)))
	*(*int64)(unsafe.Add(a, uint64(jS))) = oZ + cA
	jT = l0 + 48
	o0 = *(*int64)(unsafe.Add(a, uint64(jT)))
	*(*int64)(unsafe.Add(a, uint64(jT))) = o0 + cA
x:
	m.G0 = aY + 16
	t = g
	u = F
	v = G
	goto a
cs:
	k5 = fZ | 2
	*(*int32)(unsafe.Add(a, uint64(c)+52)) = k5
	m0 = *(*int64)(unsafe.Add(a, uint64(A)))
	k6 = k5
	i9 = m0
	goto ct
cu:
	*(*int32)(unsafe.Add(a, uint64(c)+52)) = k6 | 1
	goto cv
cw:
	m.StepsLeft = b - 1
	qO = Fn5022(m, l0, ja)
	a = m.M
	b = m.StepsLeft
	if qO != 0 {
		*(*int64)(unsafe.Add(a, uint64(l0+56))) = 0
		goto cx
	}
	cP = er
	goto r
cy:
	jd = i6 + 1
	na = int64(*(*int32)(unsafe.Add(a, uint64(cm))))
	if na <= jd {
		goto W
	}
	ft = ft + 48
	fu = fu + i7
	i6 = jd
	goto cr
dj:
	if guarded {
		if uint64(B+432)+16 >= m.MaxMem {
			panic(oob{})
		}
	}
	J = B + 432
	jg = 1
	k9 = k8
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(J+16)|(m.MemSize.Load()-uint64(J+16+8)) >= 1<<48 {
		panic(oob{})
	}
	nH = *(*int64)(unsafe.Add(a, uint64(J+16)))
	if nH != 0 {
		goto dq
	}
	f0 = k9
dr:
	jh = jg + 1
	if jh < base.I64_extend_i32_s(f0) {
		J = J + 24
		jg = jh
		k9 = f0
		goto dp
	}
	goto dk
dq:
	c0 = 0
	nI = m.G0
	W = nI - 16
	m.G0 = W
	if guarded && uint64(J) >= m.MaxMem || !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+8)) >= 1<<48 {
		panic(oob{})
	}
	nJ = *(*int64)(unsafe.Add(a, uint64(J)))
	m.StepsLeft = b - 1
	nK = Fn15858(m, nJ)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(W) >= m.MaxMem || !guarded && uint64(W)|(m.MemSize.Load()-uint64(W+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(W)+4)) = base.I32_wrap_i64(nK) + 1
	nL = *(*int64)(unsafe.Add(a, uint64(J+8)))
	if !guarded && uint64(W)|(m.MemSize.Load()-uint64(W+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(W)+8)) = base.I64_rotl(nL, int64(32))
	m.StepsLeft = b - 1
	ro = Fn5021(m, l0, W+4, 12)
	a = m.M
	b = m.StepsLeft
	if ro == c0 {
		c1 = c0
		goto y
	}
	nM = *(*int64)(unsafe.Add(a, uint64(J)))
	rp = *(*int32)(unsafe.Add(a, uint64(W)+4))
	m.StepsLeft = b - 1
	rq = Fn5021(m, l0, nM, rp)
	a = m.M
	b = m.StepsLeft
	if rq == 0 {
		c1 = c0
		goto y
	}
	m.StepsLeft = b - 1
	rr = Fn5023(m, l0)
	a = m.M
	b = m.StepsLeft
	if rr == 0 {
		c1 = c0
		goto y
	}
	nN = *(*int64)(unsafe.Add(a, uint64(J+16)))
	rs = *(*int32)(unsafe.Add(a, uint64(J+12)))
	m.StepsLeft = b - 1
	rt = Fn5021(m, l0, nN, rs)
	a = m.M
	b = m.StepsLeft
	if rt == 0 {
		c1 = c0
		goto y
	}
	m.StepsLeft = b - 1
	ru = Fn5023(m, l0)
	a = m.M
	b = m.StepsLeft
	c1 = base.B2i32(ru != 0)
y:
	m.G0 = W + 16
	if c1 == 0 {
		t = g
		u = F
		v = G
		goto a
	}
	rv = *(*int32)(unsafe.Add(a, uint64(c)+344))
	f0 = rv
	goto dr
dl:
	fv = 24
	jj = 0
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(l0+80)|(m.MemSize.Load()-uint64(l0+80+8)) >= 1<<48 {
		panic(oob{})
	}
	nP = *(*int64)(unsafe.Add(a, uint64(l0+80)))
	aV = nP + fv
	if guarded && uint64(aV-24) >= m.MaxMem || !guarded && uint64(aV-24)|(m.MemSize.Load()-uint64(aV-24+8)) >= 1<<48 {
		panic(oob{})
	}
	fw = *(*int64)(unsafe.Add(a, uint64(aV-24)))
	if guarded && uint64(aV) >= m.MaxMem || !guarded && uint64(aV)|(m.MemSize.Load()-uint64(aV+8)) >= 1<<48 {
		panic(oob{})
	}
	nQ = *(*int64)(unsafe.Add(a, uint64(aV)))
	nR = m.G0
	f = nR - 80
	m.G0 = f
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(f)+12)) = 0
	jk = nQ + fw
	if uint64(jk) <= uint64(fw) {
		f2 = 1
		goto ag
	}
	dS = l0 + 56
	jl = l0 + 8
	fx = l0 + 40
	jm = l0 + 48
	dT = fw
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rx = *(*int32)(unsafe.Add(a, uint64(f)+12))
	if rx == 0 {
		goto du
	}
dv:
	jq = 0
	nY = m.G0
	as = nY - 16
	m.G0 = as
	if guarded && uint64(as) >= m.MaxMem || !guarded && uint64(as)|(m.MemSize.Load()-uint64(as+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(as)+8)) = jq
	dX = m.G1
	if guarded && uint64(dX+976) >= m.MaxMem || !guarded && uint64(dX+976)|(m.MemSize.Load()-uint64(dX+976+8)) >= 1<<48 {
		panic(oob{})
	}
	ct = *(*int64)(unsafe.Add(a, uint64(dX+976)))
	X = ct + 144
	bE = f + 12
	rA = *(*int32)(unsafe.Add(a, uint64(bE)))
	if rA == 0 {
		goto dw
	}
	if guarded && uint64(X) >= m.MaxMem || !guarded && uint64(X)|(m.MemSize.Load()-uint64(X+8)) >= 1<<48 {
		panic(oob{})
	}
	n6 = *(*int64)(unsafe.Add(a, uint64(X)))
	if n6 == 0 {
		goto dx
	}
dy:
	m.StepsLeft = b - 1
	n7 = Fn2948(m, ct, dT, 1, 14, as+8, bE)
	a = m.M
	b = m.StepsLeft
	d0 = n7
ah:
	if d0 != 0 {
		fB = d0
		goto ai
	}
	jw = -14
	if !guarded && m.MemSize.Load() < uint64(_consts[93]) {
		panic(oob{})
	}
	rE = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if rE != 0 {
		fB = jw
		goto ai
	}
	rF = 1
	*(*uint8)(unsafe.Add(a, _consts[94])) = uint8(rF)
	jx = 0
	m.StepsLeft = b - 1
	Fn322(m, 239418, 1801, jx, jx)
	a = m.M
	b = m.StepsLeft
	fB = jw
ai:
	n8 = *(*int64)(unsafe.Add(a, uint64(as)+8))
	if base.I32_wrap_i64(fB) == 1 {
		goto dz
	}
	jy = 0
dA:
	aW = jy
dB:
	m.G0 = as + 16
	if aW != 0 {
		goto dC
	}
	oI = *(*int64)(unsafe.Add(a, uint64(dS)))
	*(*int64)(unsafe.Add(a, uint64(dS))) = oI + 4096
dD:
	aX = m.G1
	if guarded && uint64(aX) >= m.MaxMem || !guarded && uint64(aX)|(m.MemSize.Load()-uint64(aX+8)) >= 1<<48 {
		panic(oob{})
	}
	oJ = *(*int64)(unsafe.Add(a, uint64(aX)))
	if oJ&2 != 0 {
		c3 = 0
		goto H
	}
	oK = *(*int64)(unsafe.Add(a, uint64(aX)))
	if oK&16 != 0 {
		goto dE
	}
dF:
	jP = dT + 4096
	if uint64(jP) < uint64(jk) {
		dT = jP
		goto dt
	}
	c3 = 1
H:
	rQ = *(*int32)(unsafe.Add(a, uint64(f)+12))
	if rQ == 0 {
		f2 = c3
		goto ag
	}
	d7 = m.G1
	if guarded && uint64(d7+976) >= m.MaxMem || !guarded && uint64(d7+976)|(m.MemSize.Load()-uint64(d7+976+8)) >= 1<<48 {
		panic(oob{})
	}
	oP = *(*int64)(unsafe.Add(a, uint64(d7+976)))
	cz = oP + 144
	if guarded && uint64(cz) >= m.MaxMem || !guarded && uint64(cz)|(m.MemSize.Load()-uint64(cz+8)) >= 1<<48 {
		panic(oob{})
	}
	oQ = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(cz))), base.Ui64(int64(-256))))
	if oQ&-253 == 258 {
		goto dG
	}
dH:
	f2 = c3
ag:
	m.G0 = f + 80
	if f2 == 0 {
		t = g
		u = F
		v = G
		goto a
	}
	jQ = jj + 1
	oR = int64(*(*int32)(unsafe.Add(a, uint64(cq))))
	if jQ < oR {
		fv = fv + 48
		jj = jQ
		goto ds
	}
	goto dm
du:
	dU = m.G1
	if guarded && uint64(dU+976) >= m.MaxMem || !guarded && uint64(dU+976)|(m.MemSize.Load()-uint64(dU+976+8)) >= 1<<48 {
		panic(oob{})
	}
	fy = *(*int64)(unsafe.Add(a, uint64(dU+976)))
	cr = fy + 144
	nS = 0
	jn = 256
	if guarded && uint64(cr) >= m.MaxMem || !guarded && uint64(cr)|(m.MemSize.Load()-uint64(cr+8)) >= 1<<48 {
		panic(oob{})
	}
	nT = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(cr))), base.Ui64(jn)))
	fz = nT + jn
	if nS <= fz {
		goto aj
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[95]) {
		panic(oob{})
	}
	ry = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if ry == 0 {
		goto dI
	}
dJ:
	dV = fy + 152
	if !guarded && uint64(dV)|(m.MemSize.Load()-uint64(dV+8)) >= 1<<48 {
		panic(oob{})
	}
	nU = *(*int64)(unsafe.Add(a, uint64(dV)))
	cs = nU
dK:
	es++
	if es&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cs&3 != 1 {
		goto aj
	}
	jp = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(dV))), base.Ui64(cs), base.Ui64(cs|2)))
	if cs != jp {
		cs = jp
		goto dK
	}
aj:
	if fz&-9223372036854775801 == 0 {
		goto dL
	}
	m.StepsLeft = b - 1
	nX = Fn1341(m, cr, fz, 258)
	a = m.M
	b = m.StepsLeft
	if uint64(nX) < 18446744073709547521 {
		goto ak
	}
	la = -4
dM:
	if la != 0 {
		c3 = 0
		goto H
	}
	*(*int32)(unsafe.Add(a, uint64(f)+12)) = 1
	goto dv
dI:
	rz = 1
	*(*uint8)(unsafe.Add(a, _consts[62])) = uint8(rz)
	jo = 0
	m.StepsLeft = b - 1
	Fn322(m, 164375, 253, jo, jo)
	a = m.M
	b = m.StepsLeft
	goto dJ
ak:
	la = 0
	goto dM
dL:
	dW = fy + 152
	nV = m.G1
	if !guarded && uint64(dW)|(m.MemSize.Load()-uint64(dW+8)) >= 1<<48 {
		panic(oob{})
	}
	nW = *(*int64)(unsafe.Add(a, uint64(dW)))
	*(*int64)(unsafe.Add(a, uint64(dW))) = nV | nW&2 | 1
	goto ak
dw:
	nZ = 0
	jr = 256
	if guarded && uint64(X) >= m.MaxMem || !guarded && uint64(X)|(m.MemSize.Load()-uint64(X+8)) >= 1<<48 {
		panic(oob{})
	}
	n0 = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(X))), base.Ui64(jr)))
	fA = n0 + jr
	if nZ <= fA {
		goto al
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[95]) {
		panic(oob{})
	}
	rB = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if rB == 0 {
		goto dN
	}
dO:
	dY = ct + 152
	if !guarded && uint64(dY)|(m.MemSize.Load()-uint64(dY+8)) >= 1<<48 {
		panic(oob{})
	}
	n1 = *(*int64)(unsafe.Add(a, uint64(dY)))
	cu = n1
dP:
	es++
	if es&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cu&3 != 1 {
		goto al
	}
	jt = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(dY))), base.Ui64(cu), base.Ui64(cu|2)))
	if cu != jt {
		cu = jt
		goto dP
	}
al:
	if fA&-9223372036854775801 == 0 {
		goto dQ
	}
	m.StepsLeft = b - 1
	n4 = Fn1341(m, X, fA, 258)
	a = m.M
	b = m.StepsLeft
	if uint64(n4) < 18446744073709547521 {
		goto am
	}
	lb = -4
dR:
	if lb != 0 {
		aW = jq
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint64(bE))) = 1
	m.StepsLeft = b - 1
	ju = Fn2948(m, ct, dT, 1, 14, as+8, bE)
	a = m.M
	b = m.StepsLeft
	rD = *(*int32)(unsafe.Add(a, uint64(bE)))
	if rD == 0 {
		d0 = ju
		goto ah
	}
	n5 = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(X))), base.Ui64(int64(-256))))
	if n5&-253 == 258 {
		goto dS
	}
dT:
	*(*int32)(unsafe.Add(a, uint64(bE))) = 0
	d0 = ju
	goto ah
dN:
	rC = 1
	*(*uint8)(unsafe.Add(a, _consts[62])) = uint8(rC)
	js = 0
	m.StepsLeft = b - 1
	Fn322(m, 164375, 253, js, js)
	a = m.M
	b = m.StepsLeft
	goto dO
am:
	lb = 0
	goto dR
dQ:
	dZ = ct + 152
	n2 = m.G1
	if !guarded && uint64(dZ)|(m.MemSize.Load()-uint64(dZ+8)) >= 1<<48 {
		panic(oob{})
	}
	n3 = *(*int64)(unsafe.Add(a, uint64(dZ)))
	*(*int64)(unsafe.Add(a, uint64(dZ))) = n2 | n3&2 | 1
	goto am
dS:
	m.StepsLeft = b - 1
	Fn1350(m, X)
	a = m.M
	b = m.StepsLeft
	goto dT
dx:
	jv = 0
	m.StepsLeft = b - 1
	Fn322(m, 239478, 81, jv, jv)
	a = m.M
	b = m.StepsLeft
	goto dy
dz:
	jy = n8
	goto dA
dC:
	rG = *(*int32)(unsafe.Add(a, uint64(f)+12))
	if rG != 0 {
		goto dU
	}
dV:
	ob = *(*int64)(unsafe.Add(a, uint64(jl)))
	bF = *(*int64)(unsafe.Add(a, uint64(dS)))
	if bF != 0 {
		goto dW
	}
dX:
	f1 = 1
	ow = *(*int64)(unsafe.Add(a, uint64(l0+16)))
	ox = *(*int64)(unsafe.Add(a, uint64(fx)))
	if uint64(ow) < uint64(ox+4096) {
		c2 = f1
		goto z
	}
	bI = 0
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+64)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f)+56)) = bI
	*(*int64)(unsafe.Add(a, uint64(f)+48)) = bI
	*(*int64)(unsafe.Add(a, uint64(f)+40)) = bI
	*(*int64)(unsafe.Add(a, uint64(f)+32)) = bI
	*(*int64)(unsafe.Add(a, uint64(f)+24)) = bI
	d6 = m.G1
	if guarded && uint64(d6) >= m.MaxMem || !guarded && uint64(d6)|(m.MemSize.Load()-uint64(d6+8)) >= 1<<48 {
		panic(oob{})
	}
	oy = *(*int64)(unsafe.Add(a, uint64(d6)))
	if oy&2 != bI {
		c2 = f1
		goto z
	}
	cx = ob + 104
	if guarded && uint64(cx) >= m.MaxMem || !guarded && uint64(cx)|(m.MemSize.Load()-uint64(cx+8)) >= 1<<48 {
		panic(oob{})
	}
	oz = *(*int64)(unsafe.Add(a, uint64(cx)))
	jJ = 4096
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+80)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f)+72)) = jJ
	*(*int64)(unsafe.Add(a, uint64(f)+64)) = aW
	*(*int64)(unsafe.Add(a, uint64(f)+16)) = oz
	bc = f + 24
	jK = 0
	*(*int64)(unsafe.Add(a, uint64(bc)+3)) = jK
	rI = 2
	*(*uint16)(unsafe.Add(a, uint64(bc))) = uint16(rI)
	*(*int64)(unsafe.Add(a, uint64(bc)+8)) = jK
	*(*int64)(unsafe.Add(a, uint64(bc)+32)) = 1
	*(*int64)(unsafe.Add(a, uint64(bc)+24)) = jJ
	*(*int64)(unsafe.Add(a, uint64(bc)+16)) = f - -64
	*(*uint8)(unsafe.Add(a, uint64(bc)+2)) = uint8(int32(1))
	oA = *(*int64)(unsafe.Add(a, uint64(jl)))
	m.StepsLeft = b - 1
	oB = Fn3702(m, oA, f+24, f+16)
	a = m.M
	b = m.StepsLeft
	if oB != 4096 {
		c2 = f1
		goto z
	}
	oC = *(*int64)(unsafe.Add(a, uint64(f)+16))
	*(*int64)(unsafe.Add(a, uint64(cx))) = oC
	oD = *(*int64)(unsafe.Add(a, uint64(fx)))
	jL = 4096
	*(*int64)(unsafe.Add(a, uint64(fx))) = oD + jL
	oE = *(*int64)(unsafe.Add(a, uint64(jm)))
	*(*int64)(unsafe.Add(a, uint64(jm))) = oE + jL
	c2 = 0
z:
	if guarded && uint64(aW+8) >= m.MaxMem || !guarded && uint64(aW+8)|(m.MemSize.Load()-uint64(aW+8+8)) >= 1<<48 {
		panic(oob{})
	}
	jM = *(*int64)(unsafe.Add(a, uint64(aW+8)))
	jN = 1
	if jM&jN == 0 {
		goto dY
	}
	p = jM - jN
dZ:
	if guarded && uint64(p+51) >= m.MaxMem || !guarded && uint64(p+51)|(m.MemSize.Load()-uint64(p+51+1)) >= 1<<48 {
		panic(oob{})
	}
	rJ = int32(*(*uint8)(unsafe.Add(a, uint64(p+51))))
	lc = rJ << 24
	if lc == -184549376 {
		goto I
	}
	if lc == -134217728 {
		goto I
	}
	ld = 1
	if !guarded && uint64(p+52)|(m.MemSize.Load()-uint64(p+52+4)) >= 1<<48 {
		panic(oob{})
	}
	rK = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(p+52))), base.Ui32(ld)))
	if rK != ld {
		goto I
	}
	fF = 0
	oF = m.G0
	Y = oF - 16
	m.G0 = Y
	if guarded && uint64(Y) >= m.MaxMem || !guarded && uint64(Y)|(m.MemSize.Load()-uint64(Y+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(Y)+8)) = fF
	*(*int64)(unsafe.Add(a, uint64(Y))) = fF
	m.StepsLeft = b - 1
	Fn2596(m, p, Y+8, Y)
	a = m.M
	b = m.StepsLeft
	jO = *(*int64)(unsafe.Add(a, uint64(Y)+8))
	if jO != fF {
		goto d0
	}
d1:
	if !guarded && m.MemSize.Load() < uint64(_consts[96]) {
		panic(oob{})
	}
	rL = *(*int32)(unsafe.Add(a, _consts[60]))
	if 0 < rL {
		goto d2
	}
d3:
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+8)) >= 1<<48 {
		panic(oob{})
	}
	oH = *(*int64)(unsafe.Add(a, uint64(p)))
	if oH&64 != 0 {
		goto d4
	}
	le = 0
d5:
	m.StepsLeft = b - 1
	Fn3165(m, p, le)
	a = m.M
	b = m.StepsLeft
	m.G0 = Y + 16
I:
	if c2 == 0 {
		goto dD
	}
	c3 = 0
	goto H
dU:
	d1 = m.G1
	if guarded && uint64(d1+976) >= m.MaxMem || !guarded && uint64(d1+976)|(m.MemSize.Load()-uint64(d1+976+8)) >= 1<<48 {
		panic(oob{})
	}
	n9 = *(*int64)(unsafe.Add(a, uint64(d1+976)))
	cv = n9 + 144
	if guarded && uint64(cv) >= m.MaxMem || !guarded && uint64(cv)|(m.MemSize.Load()-uint64(cv+8)) >= 1<<48 {
		panic(oob{})
	}
	oa = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(cv))), base.Ui64(int64(-256))))
	if oa&-253 == 258 {
		goto d6
	}
d7:
	*(*int32)(unsafe.Add(a, uint64(f)+12)) = 0
	goto dV
d6:
	m.StepsLeft = b - 1
	Fn1350(m, cv)
	a = m.M
	b = m.StepsLeft
	goto d7
dW:
	bg = 0
	jz = m.G0
	K = jz - 16
	m.G0 = K
	bG = *(*int64)(unsafe.Add(a, uint64(l0+8)))
	if guarded && uint64(bG+4) >= m.MaxMem || !guarded && uint64(bG+4)|(m.MemSize.Load()-uint64(bG+4+1)) >= 1<<48 {
		panic(oob{})
	}
	rH = int32(*(*uint8)(unsafe.Add(a, uint64(bG+4))))
	if rH&4 == bg {
		goto d8
	}
	d2 = m.G1
	if guarded && uint64(d2) >= m.MaxMem || !guarded && uint64(d2)|(m.MemSize.Load()-uint64(d2+8)) >= 1<<48 {
		panic(oob{})
	}
	od = *(*int64)(unsafe.Add(a, uint64(d2)))
	if od&2 != 0 {
		bh = bg
		goto d
	}
	m.StepsLeft = b - 1
	oe = Fn3694(m, bG, bF, 1)
	a = m.M
	b = m.StepsLeft
	if oe < 0 {
		bh = bg
		goto d
	}
	jA = l0 + 48
	of = *(*int64)(unsafe.Add(a, uint64(jA)))
	*(*int64)(unsafe.Add(a, uint64(jA))) = of + bF
d9:
	bh = 1
d:
	m.G0 = K + 16
	if bh == 0 {
		goto ea
	}
	*(*int64)(unsafe.Add(a, uint64(dS))) = 0
	goto dX
an:
	if guarded && uint64(bb+104) >= m.MaxMem || !guarded && uint64(bb+104)|(m.MemSize.Load()-uint64(bb+104+8)) >= 1<<48 {
		panic(oob{})
	}
	op = *(*int64)(unsafe.Add(a, uint64(bb+104)))
	if guarded && uint64(K) >= m.MaxMem || !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(K)+8)) = op
	oq = *(*int64)(unsafe.Add(a, uint64(l0+16)))
	if uint64(oq) < uint64(bH+jG) {
		bh = bg
		goto d
	}
	d5 = m.G1
	if guarded && uint64(d5) >= m.MaxMem || !guarded && uint64(d5)|(m.MemSize.Load()-uint64(d5+8)) >= 1<<48 {
		panic(oob{})
	}
	or = *(*int64)(unsafe.Add(a, uint64(d5)))
	if or&2 != 0 {
		bh = bg
		goto d
	}
	m.StepsLeft = b - 1
	os = Fn3703(m, bb, 11995040, bH, K+8)
	a = m.M
	b = m.StepsLeft
	if os != bH {
		bh = bg
		goto d
	}
	ot = *(*int64)(unsafe.Add(a, uint64(K)+8))
	*(*int64)(unsafe.Add(a, uint64(bb+104))) = ot
	jH = l0 + 40
	ou = *(*int64)(unsafe.Add(a, uint64(jH)))
	*(*int64)(unsafe.Add(a, uint64(jH))) = ou + bH
	jI = l0 + 48
	ov = *(*int64)(unsafe.Add(a, uint64(jI)))
	*(*int64)(unsafe.Add(a, uint64(jI))) = ov + bH
	goto d9
eb:
	fC = l0 + 40
	og = *(*int64)(unsafe.Add(a, uint64(fC)))
	jB = l0 + 48
	if guarded {
		if uint64(jz)+uint64(_consts[97]) >= m.MaxMem {
			panic(oob{})
		}
	}
	jC = bF
	jD = og
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jE = *(*int64)(unsafe.Add(a, uint64(l0+8)))
	cw = jE + 104
	if guarded && uint64(cw) >= m.MaxMem || !guarded && uint64(cw)|(m.MemSize.Load()-uint64(cw+8)) >= 1<<48 {
		panic(oob{})
	}
	oh = *(*int64)(unsafe.Add(a, uint64(cw)))
	if !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(K)+8)) = oh
	oi = *(*int64)(unsafe.Add(a, uint64(l0+16)))
	if uint64(oi) < uint64(jD+4096) {
		goto ao
	}
	d3 = m.G1
	if guarded && uint64(d3) >= m.MaxMem || !guarded && uint64(d3)|(m.MemSize.Load()-uint64(d3+8)) >= 1<<48 {
		panic(oob{})
	}
	oj = *(*int64)(unsafe.Add(a, uint64(d3)))
	if oj&2 != 0 {
		goto ao
	}
	jF = 4096
	m.StepsLeft = b - 1
	ok = Fn3703(m, jE, 11995040, jF, K+8)
	a = m.M
	b = m.StepsLeft
	if ok == jF {
		goto ed
	}
ao:
	bh = bg
	goto d
d8:
	if 4096 < uint64(bF) {
		goto eb
	}
	oc = *(*int64)(unsafe.Add(a, uint64(l0+40)))
	bH = bF
	jG = oc
	bb = bG
	goto an
ee:
	oo = *(*int64)(unsafe.Add(a, uint64(l0+8)))
	bH = fE
	jG = fD
	bb = oo
	goto an
ed:
	ol = *(*int64)(unsafe.Add(a, uint64(K)+8))
	*(*int64)(unsafe.Add(a, uint64(cw))) = ol
	om = *(*int64)(unsafe.Add(a, uint64(fC)))
	d4 = 4096
	fD = om + d4
	*(*int64)(unsafe.Add(a, uint64(fC))) = fD
	on = *(*int64)(unsafe.Add(a, uint64(jB)))
	*(*int64)(unsafe.Add(a, uint64(jB))) = on + d4
	fE = jC - d4
	if uint64(d4) < uint64(fE) {
		jC = fE
		jD = fD
		goto ec
	}
	goto ee
ea:
	c2 = 1
	goto z
dY:
	p = aW
	goto dZ
d0:
	oG = *(*int64)(unsafe.Add(a, uint64(Y)))
	m.StepsLeft = b - 1
	Fn1368(m, jO+80, oG)
	a = m.M
	b = m.StepsLeft
	goto d1
d2:
	m.StepsLeft = b - 1
	Fn3541(m, p)
	a = m.M
	b = m.StepsLeft
	goto d3
d4:
	if guarded && uint64(p - -64) >= m.MaxMem || !guarded && uint64(p - -64)|(m.MemSize.Load()-uint64(p - -64 + 1)) >= 1<<48 {
		panic(oob{})
	}
	rM = int32(*(*uint8)(unsafe.Add(a, uint64(p - -64))))
	le = rM
	goto d5
dE:
	rN = *(*int32)(unsafe.Add(a, uint64(f)+12))
	if rN != 0 {
		goto ef
	}
eg:
	m.StepsLeft = b - 1
	Fn161(m)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if guarded && uint64(at+8) >= m.MaxMem || !guarded && uint64(at+8)|(m.MemSize.Load()-uint64(at+8+4)) >= 1<<48 {
		panic(oob{})
	}
	rO = *(*int32)(unsafe.Add(a, uint64(at+8)))
	if rO != 0 {
		goto J
	}
	if guarded && uint64(at) >= m.MaxMem || !guarded && uint64(at)|(m.MemSize.Load()-uint64(at+8)) >= 1<<48 {
		panic(oob{})
	}
	oN = *(*int64)(unsafe.Add(a, uint64(at)))
	if oN&16 == 0 {
		goto J
	}
	rP = m.G2
	if rP == 0 {
		goto J
	}
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn942(m, 1)
	a = m.M
	b = m.StepsLeft
	oO = *(*int64)(unsafe.Add(a, uint64(at)))
	if oO&16 != 0 {
		goto eh
	}
ei:
	goto dF
ef:
	if !guarded && uint64(aX+976)|(m.MemSize.Load()-uint64(aX+976+8)) >= 1<<48 {
		panic(oob{})
	}
	oL = *(*int64)(unsafe.Add(a, uint64(aX+976)))
	cy = oL + 144
	if guarded && uint64(cy) >= m.MaxMem || !guarded && uint64(cy)|(m.MemSize.Load()-uint64(cy+8)) >= 1<<48 {
		panic(oob{})
	}
	oM = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(cy))), base.Ui64(int64(-256))))
	if oM&-253 == 258 {
		goto ej
	}
ek:
	*(*int32)(unsafe.Add(a, uint64(f)+12)) = 0
	goto eg
ej:
	m.StepsLeft = b - 1
	Fn1350(m, cy)
	a = m.M
	b = m.StepsLeft
	goto ek
J:
	m.StepsLeft = b - 1
	Fn1629(m)
	a = m.M
	b = m.StepsLeft
	goto ei
dG:
	m.StepsLeft = b - 1
	Fn1350(m, cz)
	a = m.M
	b = m.StepsLeft
	goto dH
dn:
	m.StepsLeft = b - 1
	rR = Fn5022(m, l0, jR)
	a = m.M
	b = m.StepsLeft
	if rR == 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint64(l0+56))) = 0
	goto do
ax:
	if guarded {
		if uint64(O+448) >= m.MaxMem {
			panic(oob{})
		}
	}
	cB = O + 448
	jY = 1
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(cB)|(m.MemSize.Load()-uint64(cB+8)) >= 1<<48 {
		panic(oob{})
	}
	o1 = *(*int64)(unsafe.Add(a, uint64(cB)))
	m.StepsLeft = b - 1
	Fn3244(m, o1)
	a = m.M
	b = m.StepsLeft
	jZ = jY + 1
	o2 = int64(*(*uint32)(unsafe.Add(a, uint64(c)+344)))
	if uint64(jZ) < uint64(o2) {
		cB = cB + 24
		jY = jZ
		goto el
	}
	goto N
	goto N
}
func Fn7735(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) {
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
	Fn7732(m, Y, t, l4)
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
	Fn7732(m, l0, P, l4)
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
	Fn7732(m, l2, c+240, l4)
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
	Fn7732(m, l1, c+240, l4)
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
	Fn7732(m, l2, z, l4)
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
	Fn7732(m, l3, c+240, l4)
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
	Fn7732(m, d3, K, bi)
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
	Fn7732(m, j+80, j+240, aU)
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
	Fn7732(m, F, e+240, p)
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
	Fn7732(m, e, G, p)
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
	Fn7732(m, l2, B, l4)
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
	Fn7732(m, l1, c+240, l4)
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
	Fn7732(m, l2, A, l4)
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
func Fn8665(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c3, bT, g, j, l, n, F, c4, c5, bd, aA, c6, c7, eN, be, bf int64
	var eO, e, G, bg, eP, eQ, aM, c8, eR, eS, eT, eU, eV, c9, eW, bU int64
	var da, aN, c, cF, eX, eY, eZ, bh, cG, bV, e0, q, P, Q, bW, R int64
	var e1, db, bi, e2, aO, bX, e3, aP, bY, e4, cH, bZ, e5, aB, aQ, b0 int64
	var e6, S, T, b1, U, e7, dc, bj, e8, dd, bk, cI, b2, e9, fa, o int64
	var V, W, b3, X, fb, de, bl, fc, aR, b4, fd, aS, b5, fe, cJ, b6 int64
	var bm, ff, fg, aT, r, Y, Z, b7, aa, fh, df, bn, fi, aU, b8, fj int64
	var aV, b9, fk, dg, fl, ab, H, dh, fm, fn, cK, di, dj, dk, dl, fo int64
	var fp, fq, dm, fr, ca, dn, fs, do, ft, aW, cb, fu, ac, I, dp, fv int64
	var fw, cL, dq, dr, ds, dt, fx, fy, fz, du, fA, cc, dv, fB, dw, fC int64
	var h, bo, dx, fD, fE, bp, fF, fG, dy, s, fH, bq, dz, dA, br, dB int64
	var fI, fJ, bs, fK, fL, dC, t, fM, bt, dD, dE, fN, fO, ad, aC, cd int64
	var ae, fP, dF, bu, fQ, u, af, ag, ce, ah, fR, dG, bv, fS, aX, cf int64
	var fT, aY, cg, fU, bw, i, bx, dH, fV, fW, by, fX, dI, fY, dJ, v int64
	var fZ, bz, dK, dL, d, w, ch, aD, E, bA, cM, aE, dM, x, bB, cN int64
	var ci, f0, y, ai, aj, cj, ak, f1, dN, bC, f2, aZ, ck, f3, a0, cl int64
	var f4, J, f5, a1, dO, bD, al, f6, bE, f7, cm, bF, am, f8, bG, f9 int64
	var dP, dQ, z, an, ao, cn, ap, ga, dR, bH, gb, a2, co, gc, a3, cp int64
	var gd, aF, K, cq, A, ge, dS, bI, gf, bJ, gg, gh, L, cr, B, gi int64
	var cO, bK, gj, bL, gk, dT, bM, C, aq, gl, cP, bN, gm, bO, gn, gp int64
	var gq, cs, ct, bP, cQ, cu, gr, ar, N, dU, gs, gt, cR, dV, dW, dX int64
	var dY, gu, gv, gw, dZ, gx, cv, d0, gy, d1, gz, a4, cw, gA, a5, cx int64
	var gB, gC, gD, as, bQ, cy, at, gE, d2, bR, gF, D, au, av, cz, aw int64
	var gG, d3, bS, gH, a6, cA, gI, a7, cB, gJ, ax, O, d4, gK, gL, cS int64
	var d5, d6, d7, d8, gM, gN, gO, d9, gP, cC, ea, gQ, eb, gR, gS, a8 int64
	var aG, ec, ed int64
	var ee, gT, a9, ba, gU, gV, gW, ef, ay, gX, gY, cT, cU, az, cV, gZ int32
	var p, g0, g1, eg, bb, g2, g3, g4, g5, g6, g7, eh, ei, ej, g8, ek int32
	var k, el, g9, f, cW, ha, hb, hc, hd, em, en, he, hf, hg, hh, aH int32
	var eo, hi, hj, hk, hl, hm, hn, ho, ep, hp, eq, hq, hr, hs, ht, er int32
	var hu, hv, hw, hx, es, hy, hz, hA, hB, et, hC, hD, hE, hF, aI, eu int32
	var hG, hH, hI, hJ, hK, hL, hM, hN, ev, hO, hP, hQ, hR, hS, ew, hT int32
	var hU, hV, cD, hW, ex, hX, hY, ey, hZ, h0, h1, h2, h3, h4, h5, ez int32
	var h6, cX, cE, h7, aJ, h8, cY, bc, h9, ia, ib, ic, eA, id, ie, ig int32
	var eB, eC, ih, ii, aK, eD, ij, ik, cZ, aL, il, im, eE, eF, eG, eH int32
	var c0, in, io, eI, ip, eJ, iq, ir, eK, is, it, iu, iv, iw, ix, c1 int32
	var iy, iz, iA, c2, iB, iC, iD, eL, iE, iF, iG, eM, iH, iI int32
	_, _, _, _, _, _ = fE, fJ, fW, hO, hT, h6
	c3 = l0 + 480
	bT = l0 + 448
	g = l0 + 560
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(a, uint64(g)))
	l = l0 + 224
	n = l0 + 236
	F = l0 + 237
	c4 = l0 + 243
	c5 = l0 + 244
	if guarded {
		if uint64(l1) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(j)+93 >= m.MaxMem {
			panic(oob{})
		}
	}
	bd = l1
	aA = l2
	c6 = l3
	ee = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aA != 0 {
		goto N
	}
	a9 = ee
	c7 = 0
O:
	if !guarded && uint64(bd)|(m.MemSize.Load()-uint64(bd+1)) >= 1<<48 {
		panic(oob{})
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint64(bd))))
	if !guarded && uint64(j+93)|(m.MemSize.Load()-uint64(j+93+1)) >= 1<<48 {
		panic(oob{})
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint64(j+93))))
	if gU&1 != 0 {
		goto P
	}
	if a9 != 0 {
		goto Q
	}
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+4)) >= 1<<48 {
		panic(oob{})
	}
	cU = *(*int32)(unsafe.Add(a, uint64(l)))
	if cU&32 != 0 {
		goto R
	}
	az = ba
S:
	cV = *(*int32)(unsafe.Add(a, uint64(n)))
	if cU&512 == 0 {
		p = az
		goto q
	}
	if cV&32768 == 0 {
		p = az
		goto q
	}
	if guarded && uint64(base.I64_extend_i32_u(az)&255+1009328) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(az)&255+1009328)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(az)&255+1009328+1)) >= 1<<48 {
		panic(oob{})
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(az)&255+1009328))))
	p = gZ<<5&32 + az
q:
	if cV&65536 != 0 {
		goto T
	}
	if guarded && uint64(j+48+base.I64_extend_i32_u(int32(uint32(p)>>3))&24) >= m.MaxMem || !guarded && uint64(j+48+base.I64_extend_i32_u(int32(uint32(p)>>3))&24)|(m.MemSize.Load()-uint64(j+48+base.I64_extend_i32_u(int32(uint32(p)>>3))&24+8)) >= 1<<48 {
		panic(oob{})
	}
	eO = *(*int64)(unsafe.Add(a, uint64(j+48+base.I64_extend_i32_u(int32(uint32(p)>>3))&24)))
	if base.I32_wrap_i64(int64(uint64(eO)>>(uint(base.I64_extend_i32_u(p))%64))&1) != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn8666(m, l0, p&255)
	a = m.M
	b = m.StepsLeft
a:
	ec = 1
	ed = c6 - ec
	if ed != 0 {
		bd = bd + ec
		aA = c7
		c6 = ed
		ee = a9
		goto M
	}
	m.StepsLeft = b
	return
N:
	if guarded && uint64(aA) >= m.MaxMem || !guarded && uint64(aA)|(m.MemSize.Load()-uint64(aA+1)) >= 1<<48 {
		panic(oob{})
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint64(aA))))
	a9 = gT
	c7 = aA + 1
	goto O
P:
	eN = *(*int64)(unsafe.Add(a, uint64(g)))
	be = eN + 93
	if guarded && uint64(be) >= m.MaxMem || !guarded && uint64(be)|(m.MemSize.Load()-uint64(be+1)) >= 1<<48 {
		panic(oob{})
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint64(be))))
	gW = gV & 254
	*(*uint8)(unsafe.Add(a, uint64(be))) = uint8(gW)
	if a9 != 0 {
		m.StepsLeft = b - 1
		Fn8663(m, l0, ba&255, a9)
		a = m.M
		b = m.StepsLeft
		goto a
	}
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+4)) >= 1<<48 {
		panic(oob{})
	}
	ef = *(*int32)(unsafe.Add(a, uint64(l)))
	if ef&32 != 0 {
		goto V
	}
	ay = ba
W:
	if ef&512 == 0 {
		cT = ay
		goto r
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint64(F))))
	if gX&128 == 0 {
		cT = ay
		goto r
	}
	if guarded && uint64(base.I64_extend_i32_u(ay)&255+1009328) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(ay)&255+1009328)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(ay)&255+1009328+1)) >= 1<<48 {
		panic(oob{})
	}
	gY = int32(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(ay)&255+1009328))))
	cT = gY<<5&32 + ay
r:
	m.StepsLeft = b - 1
	Fn8666(m, l0, cT&255)
	a = m.M
	b = m.StepsLeft
	goto a
V:
	ay = ba & 127
	goto W
Q:
	m.StepsLeft = b - 1
	Fn8663(m, l0, ba&255, a9)
	a = m.M
	b = m.StepsLeft
	goto a
R:
	az = ba & 127
	goto S
T:
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	bf = *(*int64)(unsafe.Add(a, uint64(j)))
	*(*int64)(unsafe.Add(a, uint64(j))) = bf + 1
	if guarded && uint64(j+94+bf&4095) >= m.MaxMem || !guarded && uint64(j+94+bf&4095)|(m.MemSize.Load()-uint64(j+94+bf&4095+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(j+94+bf&4095))) = uint8(p)
	goto a
g:
	if c1&8 == 0 {
		goto e
	}
	if el&2 != 0 {
		goto X
	}
Y:
	c2 = k & 255
	if c2 == 10 {
		goto Z
	}
	if guarded && uint64(e+16) >= m.MaxMem || !guarded && uint64(e+16)|(m.MemSize.Load()-uint64(e+16+8)) >= 1<<48 {
		panic(oob{})
	}
	gC = *(*int64)(unsafe.Add(a, uint64(e+16)))
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	gD = *(*int64)(unsafe.Add(a, uint64(e)))
	if gC == gD {
		goto aa
	}
ab:
	D = *(*int64)(unsafe.Add(a, uint64(g)))
	if c2 == 255 {
		goto ac
	}
	iE = int32(*(*uint8)(unsafe.Add(a, uint64(F))))
	if iE&2 == 0 {
		goto h
	}
	if c2 == 9 {
		goto h
	}
	if guarded && uint64(base.I64_extend_i32_u(k)&255+1009328) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(k)&255+1009328)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(k)&255+1009328+1)) >= 1<<48 {
		panic(oob{})
	}
	iF = int32(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(k)&255+1009328))))
	if iF&8 == 0 {
		goto h
	}
	a6 = D + 24
	if guarded && uint64(a6) >= m.MaxMem || !guarded && uint64(a6)|(m.MemSize.Load()-uint64(a6+8)) >= 1<<48 {
		panic(oob{})
	}
	cA = *(*int64)(unsafe.Add(a, uint64(a6)))
	iG = 255
	if guarded && uint64(D+cA&4095+4704) >= m.MaxMem || !guarded && uint64(D+cA&4095+4704)|(m.MemSize.Load()-uint64(D+cA&4095+4704+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(D+cA&4095+4704))) = uint8(iG)
	gI = *(*int64)(unsafe.Add(a, uint64(a6)))
	*(*int64)(unsafe.Add(a, uint64(a6))) = gI + 1
h:
	a7 = D + 24
	if guarded && uint64(a7) >= m.MaxMem || !guarded && uint64(a7)|(m.MemSize.Load()-uint64(a7+8)) >= 1<<48 {
		panic(oob{})
	}
	cB = *(*int64)(unsafe.Add(a, uint64(a7)))
	if guarded && uint64(D+cB&4095+4704) >= m.MaxMem || !guarded && uint64(D+cB&4095+4704)|(m.MemSize.Load()-uint64(D+cB&4095+4704+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(D+cB&4095+4704))) = uint8(k)
	gJ = *(*int64)(unsafe.Add(a, uint64(a7)))
	*(*int64)(unsafe.Add(a, uint64(a7))) = gJ + 1
s:
	ax = *(*int64)(unsafe.Add(a, uint64(g)))
	O = ax + 8864
	d4 = 0
	gK = m.G1
	if guarded && uint64(O) >= m.MaxMem || !guarded && uint64(O)|(m.MemSize.Load()-uint64(O+8)) >= 1<<48 {
		panic(oob{})
	}
	gL = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(O))), base.Ui64(d4), base.Ui64(gK)))
	if gL != d4 {
		goto ad
	}
ae:
	if guarded && uint64(ax+24) >= m.MaxMem || !guarded && uint64(ax+24)|(m.MemSize.Load()-uint64(ax+24+8)) >= 1<<48 {
		panic(oob{})
	}
	cS = *(*int64)(unsafe.Add(a, uint64(ax+24)))
	*(*int64)(unsafe.Add(a, uint64(ax+40))) = cS
	d5 = *(*int64)(unsafe.Add(a, uint64(ax+8832)))
	d6 = cS - d5
	if uint64(d6) < 256 {
		goto t
	}
	d7 = 255
	d8 = ax + 32
	gM = *(*int64)(unsafe.Add(a, uint64(d8)))
	if uint64((gM-d5)&d7) < uint64(d6&d7) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint64(d8))) = cS
	m.StepsLeft = b - 1
	gN = Fn8653(m, l0)
	a = m.M
	b = m.StepsLeft
	gO = 0
	d9 = m.G1
	gP = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(O))), base.Ui64(d9), base.Ui64(gO)))
	if gP != d9 {
		goto af
	}
ag:
	if gN == 0 {
		goto e
	}
	if guarded && uint64(l0+32) >= m.MaxMem || !guarded && uint64(l0+32)|(m.MemSize.Load()-uint64(l0+32+8)) >= 1<<48 {
		panic(oob{})
	}
	cC = *(*int64)(unsafe.Add(a, uint64(l0+32)))
	if guarded && uint64(cC+72) >= m.MaxMem || !guarded && uint64(cC+72)|(m.MemSize.Load()-uint64(cC+72+8)) >= 1<<48 {
		panic(oob{})
	}
	ea = *(*int64)(unsafe.Add(a, uint64(cC+72)))
	if ea == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	m.T0[ea].(func(*base.Module, int64))(m, l0)
	a = m.M
	b = m.StepsLeft
e:
	eM = 255
	if k&eM != eM {
		goto ah
	}
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	a8 = *(*int64)(unsafe.Add(a, uint64(e)))
	iH = int32(*(*uint8)(unsafe.Add(a, uint64(l))))
	if iH&8 == 0 {
		aG = a8
		goto u
	}
	iI = 255
	if guarded && uint64(e+a8&4095+94) >= m.MaxMem || !guarded && uint64(e+a8&4095+94)|(m.MemSize.Load()-uint64(e+a8&4095+94+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e+a8&4095+94))) = uint8(iI)
	aG = a8 + 1
u:
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e))) = aG + 1
	if guarded && uint64(e+aG&4095+94) >= m.MaxMem || !guarded && uint64(e+aG&4095+94)|(m.MemSize.Load()-uint64(e+aG&4095+94+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e+aG&4095+94))) = uint8(k)
	goto a
b:
	ar = *(*int64)(unsafe.Add(a, uint64(g)))
	N = ar + 8864
	dU = 0
	gs = m.G1
	if guarded && uint64(N) >= m.MaxMem || !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+8)) >= 1<<48 {
		panic(oob{})
	}
	gt = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(N))), base.Ui64(dU), base.Ui64(gs)))
	if gt != dU {
		goto ai
	}
aj:
	if guarded && uint64(ar+24) >= m.MaxMem || !guarded && uint64(ar+24)|(m.MemSize.Load()-uint64(ar+24+8)) >= 1<<48 {
		panic(oob{})
	}
	cR = *(*int64)(unsafe.Add(a, uint64(ar+24)))
	*(*int64)(unsafe.Add(a, uint64(ar+40))) = cR
	dV = *(*int64)(unsafe.Add(a, uint64(ar+8832)))
	dW = cR - dV
	if uint64(dW) < 256 {
		goto v
	}
	dX = 255
	dY = ar + 32
	gu = *(*int64)(unsafe.Add(a, uint64(dY)))
	if uint64((gu-dV)&dX) < uint64(dW&dX) {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint64(dY))) = cR
	m.StepsLeft = b - 1
	gv = Fn8653(m, l0)
	a = m.M
	b = m.StepsLeft
	gw = 0
	dZ = m.G1
	gx = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(N))), base.Ui64(dZ), base.Ui64(gw)))
	if gx != dZ {
		goto ak
	}
al:
	if gv == 0 {
		goto a
	}
	if guarded && uint64(l0+32) >= m.MaxMem || !guarded && uint64(l0+32)|(m.MemSize.Load()-uint64(l0+32+8)) >= 1<<48 {
		panic(oob{})
	}
	cv = *(*int64)(unsafe.Add(a, uint64(l0+32)))
	if guarded && uint64(cv+72) >= m.MaxMem || !guarded && uint64(cv+72)|(m.MemSize.Load()-uint64(cv+72+8)) >= 1<<48 {
		panic(oob{})
	}
	d0 = *(*int64)(unsafe.Add(a, uint64(cv+72)))
	if d0 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m.T0[d0].(func(*base.Module, int64))(m, l0)
	a = m.M
	b = m.StepsLeft
	goto a
i:
	d = c + 4704
	w = c + 94
	if guarded {
		if uint64(c)+16 >= m.MaxMem {
			panic(oob{})
		}
		if uint64(c) >= m.MaxMem {
			panic(oob{})
		}
	}
	cE = 0
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = c + 16
	if !guarded && uint64(ch)|(m.MemSize.Load()-uint64(ch+8)) >= 1<<48 {
		panic(oob{})
	}
	aD = *(*int64)(unsafe.Add(a, uint64(ch)))
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	E = *(*int64)(unsafe.Add(a, uint64(c)))
	if (aD^E)&4095 == 0 {
		cs = E
		ct = aD
		goto j
	}
	h7 = *(*int32)(unsafe.Add(a, uint64(l)))
	bA = 0
	cM = E - 2
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = bA + E - 1
	if guarded && uint64(w+aE&4095) >= m.MaxMem || !guarded && uint64(w+aE&4095)|(m.MemSize.Load()-uint64(w+aE&4095+1)) >= 1<<48 {
		panic(oob{})
	}
	aJ = int32(*(*int8)(unsafe.Add(a, uint64(w+aE&4095))))
	if h7&16384 == 0 {
		goto w
	}
	if -65 < aJ {
		goto w
	}
	dM = 1
	if (aE^aD)&4095 != 0 {
		bA = bA - dM
		cM = cM - dM
		goto an
	}
	cs = E
	ct = aD
j:
	if cs != ct {
		goto b
	}
	it = int32(*(*uint8)(unsafe.Add(a, uint64(n))))
	if it&8 == 0 {
		goto b
	}
	bP = c + 93
	if !guarded && uint64(bP)|(m.MemSize.Load()-uint64(bP+1)) >= 1<<48 {
		panic(oob{})
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint64(bP))))
	if iu&2 == 0 {
		goto b
	}
	cQ = c + 24
	cu = *(*int64)(unsafe.Add(a, uint64(cQ)))
	iv = 47
	if guarded && uint64(d+cu&4095) >= m.MaxMem || !guarded && uint64(d+cu&4095)|(m.MemSize.Load()-uint64(d+cu&4095+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+cu&4095))) = uint8(iv)
	gr = *(*int64)(unsafe.Add(a, uint64(cQ)))
	*(*int64)(unsafe.Add(a, uint64(cQ))) = gr + 1
	iw = int32(*(*uint8)(unsafe.Add(a, uint64(bP))))
	ix = iw & 253
	*(*uint8)(unsafe.Add(a, uint64(bP))) = uint8(ix)
	goto b
U:
	e = *(*int64)(unsafe.Add(a, uint64(g)))
	if cU&1024 != 0 {
		goto ao
	}
	eg = cV
ap:
	if eg&1 == 0 {
		goto aq
	}
	bb = p & 255
	g2 = int32(*(*uint8)(unsafe.Add(a, uint64(l0+241))))
	if bb == g2 {
		goto ar
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint64(l0+242))))
	if g3 == bb {
		goto as
	}
	g4 = int32(*(*uint8)(unsafe.Add(a, uint64(l0+251))))
	if bb == g4 {
		m.StepsLeft = b - 1
		Fn8667(m, l0, 20, bb)
		a = m.M
		b = m.StepsLeft
		goto a
	}
aq:
	g5 = int32(*(*uint8)(unsafe.Add(a, uint64(l0+404))))
	if g5 != 1 {
		goto d
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint64(l0+405))))
	if g6 != 0 {
		goto d
	}
	g7 = *(*int32)(unsafe.Add(a, uint64(l)))
	eh = 3072
	if g7&eh != eh {
		goto d
	}
	m.StepsLeft = b - 1
	Fn8610(m, l0)
	a = m.M
	b = m.StepsLeft
	G = *(*int64)(unsafe.Add(a, uint64(g)))
	bg = G + 40
	if guarded && uint64(bg) >= m.MaxMem || !guarded && uint64(bg)|(m.MemSize.Load()-uint64(bg+8)) >= 1<<48 {
		panic(oob{})
	}
	eP = *(*int64)(unsafe.Add(a, uint64(bg)))
	if !guarded && uint64(G+8832)|(m.MemSize.Load()-uint64(G+8832+8)) >= 1<<48 {
		panic(oob{})
	}
	eQ = *(*int64)(unsafe.Add(a, uint64(G+8832)))
	if eP == eQ {
		goto d
	}
	aM = G + 8864
	c8 = 0
	eR = m.G1
	if !guarded && uint64(aM)|(m.MemSize.Load()-uint64(aM+8)) >= 1<<48 {
		panic(oob{})
	}
	eS = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(aM))), base.Ui64(c8), base.Ui64(eR)))
	if eS != c8 {
		goto at
	}
au:
	eT = *(*int64)(unsafe.Add(a, uint64(bg)))
	if guarded && uint64(G+32) >= m.MaxMem || !guarded && uint64(G+32)|(m.MemSize.Load()-uint64(G+32+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(G+32))) = eT
	m.StepsLeft = b - 1
	eU = Fn8653(m, l0)
	a = m.M
	b = m.StepsLeft
	eV = 0
	c9 = m.G1
	eW = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(aM))), base.Ui64(c9), base.Ui64(eV)))
	if eW != c9 {
		goto av
	}
aw:
	if eU == 0 {
		goto d
	}
	if guarded && uint64(l0+32) >= m.MaxMem || !guarded && uint64(l0+32)|(m.MemSize.Load()-uint64(l0+32+8)) >= 1<<48 {
		panic(oob{})
	}
	bU = *(*int64)(unsafe.Add(a, uint64(l0+32)))
	if guarded && uint64(bU+72) >= m.MaxMem || !guarded && uint64(bU+72)|(m.MemSize.Load()-uint64(bU+72+8)) >= 1<<48 {
		panic(oob{})
	}
	da = *(*int64)(unsafe.Add(a, uint64(bU+72)))
	if da == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	m.T0[da].(func(*base.Module, int64))(m, l0)
	a = m.M
	b = m.StepsLeft
d:
	switch p&255 - 10 {
	case 0:
		goto ax
	default:
		k = p
	case 3:
		goto ay
	}
x:
	aN = e + 93
	if guarded && uint64(aN) >= m.MaxMem || !guarded && uint64(aN)|(m.MemSize.Load()-uint64(aN+1)) >= 1<<48 {
		panic(oob{})
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint64(aN))))
	if el&16 == 0 {
		goto az
	}
	c = *(*int64)(unsafe.Add(a, uint64(g)))
	f = k & 255
	cW = int32(*(*uint8)(unsafe.Add(a, uint64(c4))))
	if f != cW {
		goto aA
	}
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	eY = *(*int64)(unsafe.Add(a, uint64(c)))
	if !guarded && uint64(c+16)|(m.MemSize.Load()-uint64(c+16+8)) >= 1<<48 {
		panic(oob{})
	}
	eZ = *(*int64)(unsafe.Add(a, uint64(c+16)))
	if eY == eZ {
		goto b
	}
	cX = 0
	goto i
ao:
	m.StepsLeft = b - 1
	g0 = Fn8662(m, l0, p&255, l4)
	a = m.M
	b = m.StepsLeft
	if g0 != 0 {
		goto a
	}
	g1 = *(*int32)(unsafe.Add(a, uint64(n)))
	eg = g1
	goto ap
ar:
	m.StepsLeft = b - 1
	Fn8667(m, l0, 2, bb)
	a = m.M
	b = m.StepsLeft
	goto a
as:
	m.StepsLeft = b - 1
	Fn8667(m, l0, 3, bb)
	a = m.M
	b = m.StepsLeft
	goto a
at:
	m.StepsLeft = b - 1
	Fn1321(m, aM)
	a = m.M
	b = m.StepsLeft
	goto au
av:
	m.StepsLeft = b - 1
	Fn1324(m, aM)
	a = m.M
	b = m.StepsLeft
	goto aw
ax:
	g8 = int32(*(*uint8)(unsafe.Add(a, uint64(l))))
	if g8&64 != 0 {
		goto aB
	}
	ek = 10
aC:
	k = ek
	goto x
ay:
	ei = *(*int32)(unsafe.Add(a, uint64(l)))
	if ei&128 != 0 {
		goto a
	}
	if ei&256 != 0 {
		goto aD
	}
	ej = 13
aE:
	k = ej
	goto x
aD:
	ej = 10
	goto aE
aB:
	ek = 13
	goto aC
az:
	g9 = *(*int32)(unsafe.Add(a, uint64(n)))
	c1 = g9
	goto g
y:
	hn = int32(*(*uint8)(unsafe.Add(a, uint64(l0+256))))
	if f != hn {
		goto z
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint64(F))))
	if ho&128 == 0 {
		goto z
	}
	aB = c + 93
	if guarded && uint64(aB) >= m.MaxMem || !guarded && uint64(aB)|(m.MemSize.Load()-uint64(aB+1)) >= 1<<48 {
		panic(oob{})
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint64(aB))))
	hp = ep | 1
	*(*uint8)(unsafe.Add(a, uint64(aB))) = uint8(hp)
	eq = *(*int32)(unsafe.Add(a, uint64(n)))
	if eq&8 == 0 {
		goto a
	}
	if ep&2 != 0 {
		goto aF
	}
	er = eq
aG:
	if er&512 == 0 {
		goto a
	}
	S = c + 4704
	T = c + 24
	if guarded && uint64(T) >= m.MaxMem || !guarded && uint64(T)|(m.MemSize.Load()-uint64(T+8)) >= 1<<48 {
		panic(oob{})
	}
	b1 = *(*int64)(unsafe.Add(a, uint64(T)))
	U = 4095
	hu = 94
	if guarded && uint64(S+b1&U) >= m.MaxMem || !guarded && uint64(S+b1&U)|(m.MemSize.Load()-uint64(S+b1&U+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(S+b1&U))) = uint8(hu)
	e7 = *(*int64)(unsafe.Add(a, uint64(T)))
	dc = 1
	bj = e7 + dc
	*(*int64)(unsafe.Add(a, uint64(T))) = bj
	hv = 8
	if guarded && uint64(S+bj&U) >= m.MaxMem || !guarded && uint64(S+bj&U)|(m.MemSize.Load()-uint64(S+bj&U+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(S+bj&U))) = uint8(hv)
	e8 = *(*int64)(unsafe.Add(a, uint64(T)))
	*(*int64)(unsafe.Add(a, uint64(T))) = e8 + dc
	m.StepsLeft = b - 1
	Fn8668(m, l0)
	a = m.M
	b = m.StepsLeft
	goto a
aH:
	em = *(*int32)(unsafe.Add(a, uint64(n)))
	if em&8 == 0 {
		goto aI
	}
	en = 2096
	if em&en == en {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint64(c))) = cF
	bh = c + 93
	if !guarded && uint64(bh)|(m.MemSize.Load()-uint64(bh+1)) >= 1<<48 {
		panic(oob{})
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint64(bh))))
	if he&2 != 0 {
		goto aK
	}
aL:
	q = *(*int64)(unsafe.Add(a, uint64(g)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint64(c5))))
	if aH == 255 {
		goto aM
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint64(F))))
	if hi&2 == 0 {
		goto k
	}
	if aH == 9 {
		goto k
	}
	if guarded && uint64(base.I64_extend_i32_u(aH)+1009328) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(aH)+1009328)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(aH)+1009328+1)) >= 1<<48 {
		panic(oob{})
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(aH)+1009328))))
	if hj&8 == 0 {
		goto k
	}
	aO = q + 24
	if guarded && uint64(aO) >= m.MaxMem || !guarded && uint64(aO)|(m.MemSize.Load()-uint64(aO+8)) >= 1<<48 {
		panic(oob{})
	}
	bX = *(*int64)(unsafe.Add(a, uint64(aO)))
	hk = 255
	if guarded && uint64(q+bX&4095+4704) >= m.MaxMem || !guarded && uint64(q+bX&4095+4704)|(m.MemSize.Load()-uint64(q+bX&4095+4704+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(q+bX&4095+4704))) = uint8(hk)
	e3 = *(*int64)(unsafe.Add(a, uint64(aO)))
	*(*int64)(unsafe.Add(a, uint64(aO))) = e3 + 1
k:
	aP = q + 24
	if guarded && uint64(aP) >= m.MaxMem || !guarded && uint64(aP)|(m.MemSize.Load()-uint64(aP+8)) >= 1<<48 {
		panic(oob{})
	}
	bY = *(*int64)(unsafe.Add(a, uint64(aP)))
	if guarded && uint64(q+bY&4095+4704) >= m.MaxMem || !guarded && uint64(q+bY&4095+4704)|(m.MemSize.Load()-uint64(q+bY&4095+4704+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(q+bY&4095+4704))) = uint8(aH)
	e4 = *(*int64)(unsafe.Add(a, uint64(aP)))
	*(*int64)(unsafe.Add(a, uint64(aP))) = e4 + 1
aN:
	hl = int32(*(*uint8)(unsafe.Add(a, uint64(n))))
	if hl&32 == 0 {
		goto b
	}
	cH = c + 24
	bZ = *(*int64)(unsafe.Add(a, uint64(cH)))
	hm = 10
	if guarded && uint64(c+bZ&4095+4704) >= m.MaxMem || !guarded && uint64(c+bZ&4095+4704)|(m.MemSize.Load()-uint64(c+bZ&4095+4704+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c+bZ&4095+4704))) = uint8(hm)
	e5 = *(*int64)(unsafe.Add(a, uint64(cH)))
	*(*int64)(unsafe.Add(a, uint64(cH))) = e5 + 1
	goto b
aA:
	ha = int32(*(*uint8)(unsafe.Add(a, uint64(c5))))
	if ha != f {
		goto aO
	}
aP:
	if guarded && uint64(c+16) >= m.MaxMem || !guarded && uint64(c+16)|(m.MemSize.Load()-uint64(c+16+8)) >= 1<<48 {
		panic(oob{})
	}
	cF = *(*int64)(unsafe.Add(a, uint64(c+16)))
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	eX = *(*int64)(unsafe.Add(a, uint64(c)))
	if cF == eX {
		goto b
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint64(l0+255))))
	if f != hd {
		goto aH
	}
	cX = 1
	goto i
aO:
	hb = int32(*(*uint8)(unsafe.Add(a, uint64(l0+255))))
	if f != hb {
		goto y
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint64(F))))
	if hc&128 == 0 {
		goto y
	}
	goto aP
aI:
	*(*int64)(unsafe.Add(a, uint64(c))) = cF
	goto b
aJ:
	cX = 0
	goto i
aK:
	cG = c + 24
	bV = *(*int64)(unsafe.Add(a, uint64(cG)))
	hf = 47
	if guarded && uint64(c+bV&4095+4704) >= m.MaxMem || !guarded && uint64(c+bV&4095+4704)|(m.MemSize.Load()-uint64(c+bV&4095+4704+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c+bV&4095+4704))) = uint8(hf)
	e0 = *(*int64)(unsafe.Add(a, uint64(cG)))
	*(*int64)(unsafe.Add(a, uint64(cG))) = e0 + 1
	hg = int32(*(*uint8)(unsafe.Add(a, uint64(bh))))
	hh = hg & 253
	*(*uint8)(unsafe.Add(a, uint64(bh))) = uint8(hh)
	goto aL
aM:
	P = q + 4704
	Q = q + 24
	if guarded && uint64(Q) >= m.MaxMem || !guarded && uint64(Q)|(m.MemSize.Load()-uint64(Q+8)) >= 1<<48 {
		panic(oob{})
	}
	bW = *(*int64)(unsafe.Add(a, uint64(Q)))
	R = 4095
	eo = 255
	if guarded && uint64(P+bW&R) >= m.MaxMem || !guarded && uint64(P+bW&R)|(m.MemSize.Load()-uint64(P+bW&R+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(P+bW&R))) = uint8(eo)
	e1 = *(*int64)(unsafe.Add(a, uint64(Q)))
	db = 1
	bi = e1 + db
	*(*int64)(unsafe.Add(a, uint64(Q))) = bi
	if guarded && uint64(P+bi&R) >= m.MaxMem || !guarded && uint64(P+bi&R)|(m.MemSize.Load()-uint64(P+bi&R+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(P+bi&R))) = uint8(eo)
	e2 = *(*int64)(unsafe.Add(a, uint64(Q)))
	*(*int64)(unsafe.Add(a, uint64(Q))) = e2 + db
	goto aN
z:
	hw = int32(*(*uint8)(unsafe.Add(a, uint64(l0+253))))
	if f != hw {
		goto A
	}
	hx = *(*int32)(unsafe.Add(a, uint64(n)))
	es = 32776
	if hx&es != es {
		goto A
	}
	if guarded && uint64(c+16) >= m.MaxMem || !guarded && uint64(c+16)|(m.MemSize.Load()-uint64(c+16+8)) >= 1<<48 {
		panic(oob{})
	}
	dd = *(*int64)(unsafe.Add(a, uint64(c+16)))
	bk = c + 93
	if !guarded && uint64(bk)|(m.MemSize.Load()-uint64(bk+1)) >= 1<<48 {
		panic(oob{})
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint64(bk))))
	if hy&2 != 0 {
		goto aQ
	}
	o = c
aR:
	if f == 255 {
		goto aS
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint64(F))))
	if hC&2 == 0 {
		goto l
	}
	if f == 9 {
		goto l
	}
	if guarded && uint64(base.I64_extend_i32_u(k)&255+1009328) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(k)&255+1009328)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(k)&255+1009328+1)) >= 1<<48 {
		panic(oob{})
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(k)&255+1009328))))
	if hD&8 == 0 {
		goto l
	}
	aR = o + 24
	if guarded && uint64(aR) >= m.MaxMem || !guarded && uint64(aR)|(m.MemSize.Load()-uint64(aR+8)) >= 1<<48 {
		panic(oob{})
	}
	b4 = *(*int64)(unsafe.Add(a, uint64(aR)))
	hE = 255
	if guarded && uint64(o+b4&4095+4704) >= m.MaxMem || !guarded && uint64(o+b4&4095+4704)|(m.MemSize.Load()-uint64(o+b4&4095+4704+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(o+b4&4095+4704))) = uint8(hE)
	fd = *(*int64)(unsafe.Add(a, uint64(aR)))
	*(*int64)(unsafe.Add(a, uint64(aR))) = fd + 1
l:
	aS = o + 24
	if guarded && uint64(aS) >= m.MaxMem || !guarded && uint64(aS)|(m.MemSize.Load()-uint64(aS+8)) >= 1<<48 {
		panic(oob{})
	}
	b5 = *(*int64)(unsafe.Add(a, uint64(aS)))
	if guarded && uint64(o+b5&4095+4704) >= m.MaxMem || !guarded && uint64(o+b5&4095+4704)|(m.MemSize.Load()-uint64(o+b5&4095+4704+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(o+b5&4095+4704))) = uint8(k)
	fe = *(*int64)(unsafe.Add(a, uint64(aS)))
	*(*int64)(unsafe.Add(a, uint64(aS))) = fe + 1
aT:
	cJ = c + 24
	b6 = *(*int64)(unsafe.Add(a, uint64(cJ)))
	bm = 4095
	hF = 10
	if guarded && uint64(c+b6&bm+4704) >= m.MaxMem || !guarded && uint64(c+b6&bm+4704)|(m.MemSize.Load()-uint64(c+b6&bm+4704+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c+b6&bm+4704))) = uint8(hF)
	ff = *(*int64)(unsafe.Add(a, uint64(cJ)))
	*(*int64)(unsafe.Add(a, uint64(cJ))) = ff + 1
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	fg = *(*int64)(unsafe.Add(a, uint64(c)))
	if (fg^dd)&bm != 0 {
		goto aU
	}
aV:
	ab = *(*int64)(unsafe.Add(a, uint64(g)))
	H = ab + 8864
	dh = 0
	fm = m.G1
	if guarded && uint64(H) >= m.MaxMem || !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+8)) >= 1<<48 {
		panic(oob{})
	}
	fn = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(H))), base.Ui64(dh), base.Ui64(fm)))
	if fn != dh {
		goto aW
	}
aX:
	if guarded && uint64(ab+24) >= m.MaxMem || !guarded && uint64(ab+24)|(m.MemSize.Load()-uint64(ab+24+8)) >= 1<<48 {
		panic(oob{})
	}
	cK = *(*int64)(unsafe.Add(a, uint64(ab+24)))
	*(*int64)(unsafe.Add(a, uint64(ab+40))) = cK
	di = *(*int64)(unsafe.Add(a, uint64(ab+8832)))
	dj = cK - di
	if uint64(dj) < 256 {
		goto B
	}
	dk = 255
	dl = ab + 32
	fo = *(*int64)(unsafe.Add(a, uint64(dl)))
	if uint64((fo-di)&dk) < uint64(dj&dk) {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint64(dl))) = cK
	m.StepsLeft = b - 1
	fp = Fn8653(m, l0)
	a = m.M
	b = m.StepsLeft
	fq = 0
	dm = m.G1
	fr = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(H))), base.Ui64(dm), base.Ui64(fq)))
	if fr != dm {
		goto aY
	}
aZ:
	if fp == 0 {
		goto a
	}
	if guarded && uint64(l0+32) >= m.MaxMem || !guarded && uint64(l0+32)|(m.MemSize.Load()-uint64(l0+32+8)) >= 1<<48 {
		panic(oob{})
	}
	ca = *(*int64)(unsafe.Add(a, uint64(l0+32)))
	if guarded && uint64(ca+72) >= m.MaxMem || !guarded && uint64(ca+72)|(m.MemSize.Load()-uint64(ca+72+8)) >= 1<<48 {
		panic(oob{})
	}
	dn = *(*int64)(unsafe.Add(a, uint64(ca+72)))
	if dn == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m.T0[dn].(func(*base.Module, int64))(m, l0)
	a = m.M
	b = m.StepsLeft
	goto a
aF:
	aQ = c + 24
	if guarded && uint64(aQ) >= m.MaxMem || !guarded && uint64(aQ)|(m.MemSize.Load()-uint64(aQ+8)) >= 1<<48 {
		panic(oob{})
	}
	b0 = *(*int64)(unsafe.Add(a, uint64(aQ)))
	hq = 47
	if guarded && uint64(c+b0&4095+4704) >= m.MaxMem || !guarded && uint64(c+b0&4095+4704)|(m.MemSize.Load()-uint64(c+b0&4095+4704+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c+b0&4095+4704))) = uint8(hq)
	e6 = *(*int64)(unsafe.Add(a, uint64(aQ)))
	*(*int64)(unsafe.Add(a, uint64(aQ))) = e6 + 1
	hr = int32(*(*uint8)(unsafe.Add(a, uint64(aB))))
	hs = hr & 253
	*(*uint8)(unsafe.Add(a, uint64(aB))) = uint8(hs)
	ht = *(*int32)(unsafe.Add(a, uint64(n)))
	er = ht
	goto aG
A:
	if f == 10 {
		goto a0
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint64(l0+245))))
	if hP == f {
		goto a1
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint64(l0+252))))
	if hU == f {
		goto a2
	}
	cD = *(*int32)(unsafe.Add(a, uint64(n)))
	hW = int32(*(*uint8)(unsafe.Add(a, uint64(l0+257))))
	if f != hW {
		c1 = cD
		goto g
	}
	if cD&32768 == 0 {
		c1 = cD
		goto g
	}
	ex = cD
a3:
	if ex&8 != 0 {
		goto a4
	}
a5:
	if f != 255 {
		goto C
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, uint64(l))))
	if h2&8 == 0 {
		goto C
	}
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	bw = *(*int64)(unsafe.Add(a, uint64(c)))
	*(*int64)(unsafe.Add(a, uint64(c))) = bw + 1
	h3 = 255
	if guarded && uint64(c+bw&4095+94) >= m.MaxMem || !guarded && uint64(c+bw&4095+94)|(m.MemSize.Load()-uint64(c+bw&4095+94+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c+bw&4095+94))) = uint8(h3)
C:
	i = *(*int64)(unsafe.Add(a, uint64(l0+560)))
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
		panic(oob{})
	}
	bx = *(*int64)(unsafe.Add(a, uint64(i)))
	dH = 1
	fV = 0
	if guarded && uint64(i+int64(uint64(bx)>>3)&504+4192) >= m.MaxMem || !guarded && uint64(i+int64(uint64(bx)>>3)&504+4192)|(m.MemSize.Load()-uint64(i+int64(uint64(bx)>>3)&504+4192+8)) >= 1<<48 {
		panic(oob{})
	}
	fW = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(i+int64(uint64(bx)>>3)&504+4192))), base.Ui64(dH<<(uint(bx)%64))))
	by = *(*int64)(unsafe.Add(a, uint64(i)))
	*(*int64)(unsafe.Add(a, uint64(i))) = by + dH
	if guarded && uint64(i+by&4095+94) >= m.MaxMem || !guarded && uint64(i+by&4095+94)|(m.MemSize.Load()-uint64(i+by&4095+94+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(i+by&4095+94))) = uint8(f)
	fX = *(*int64)(unsafe.Add(a, uint64(i)))
	if !guarded && uint64(i+16)|(m.MemSize.Load()-uint64(i+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(i+16))) = fX
	dI = l0 + 448
	fY = *(*int64)(unsafe.Add(a, uint64(dI)))
	if fY != fV {
		goto a6
	}
a7:
	ez = 1
	m.StepsLeft = b - 1
	h6 = Fn1226(m, l0+480, ez, ez, 65)
	a = m.M
	b = m.StepsLeft
	goto a
aQ:
	cI = c + 24
	b2 = *(*int64)(unsafe.Add(a, uint64(cI)))
	hz = 47
	if guarded && uint64(c+b2&4095+4704) >= m.MaxMem || !guarded && uint64(c+b2&4095+4704)|(m.MemSize.Load()-uint64(c+b2&4095+4704+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c+b2&4095+4704))) = uint8(hz)
	e9 = *(*int64)(unsafe.Add(a, uint64(cI)))
	*(*int64)(unsafe.Add(a, uint64(cI))) = e9 + 1
	hA = int32(*(*uint8)(unsafe.Add(a, uint64(bk))))
	hB = hA & 253
	*(*uint8)(unsafe.Add(a, uint64(bk))) = uint8(hB)
	fa = *(*int64)(unsafe.Add(a, uint64(g)))
	o = fa
	goto aR
aS:
	V = o + 4704
	W = o + 24
	if guarded && uint64(W) >= m.MaxMem || !guarded && uint64(W)|(m.MemSize.Load()-uint64(W+8)) >= 1<<48 {
		panic(oob{})
	}
	b3 = *(*int64)(unsafe.Add(a, uint64(W)))
	X = 4095
	et = 255
	if guarded && uint64(V+b3&X) >= m.MaxMem || !guarded && uint64(V+b3&X)|(m.MemSize.Load()-uint64(V+b3&X+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(V+b3&X))) = uint8(et)
	fb = *(*int64)(unsafe.Add(a, uint64(W)))
	de = 1
	bl = fb + de
	*(*int64)(unsafe.Add(a, uint64(W))) = bl
	if guarded && uint64(V+bl&X) >= m.MaxMem || !guarded && uint64(V+bl&X)|(m.MemSize.Load()-uint64(V+bl&X+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(V+bl&X))) = uint8(et)
	fc = *(*int64)(unsafe.Add(a, uint64(W)))
	*(*int64)(unsafe.Add(a, uint64(W))) = fc + de
	goto aT
aU:
	aT = dd
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int64)(unsafe.Add(a, uint64(g)))
	if guarded && uint64(c+94+aT&4095) >= m.MaxMem || !guarded && uint64(c+94+aT&4095)|(m.MemSize.Load()-uint64(c+94+aT&4095+1)) >= 1<<48 {
		panic(oob{})
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint64(c+94+aT&4095))))
	if aI == 255 {
		goto a9
	}
	hG = int32(*(*uint8)(unsafe.Add(a, uint64(F))))
	if hG&2 == 0 {
		goto m
	}
	if aI == 9 {
		goto m
	}
	if guarded && uint64(base.I64_extend_i32_u(aI)+1009328) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(aI)+1009328)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(aI)+1009328+1)) >= 1<<48 {
		panic(oob{})
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(aI)+1009328))))
	if hH&8 == 0 {
		goto m
	}
	aU = r + 24
	if guarded && uint64(aU) >= m.MaxMem || !guarded && uint64(aU)|(m.MemSize.Load()-uint64(aU+8)) >= 1<<48 {
		panic(oob{})
	}
	b8 = *(*int64)(unsafe.Add(a, uint64(aU)))
	hI = 255
	if guarded && uint64(r+b8&4095+4704) >= m.MaxMem || !guarded && uint64(r+b8&4095+4704)|(m.MemSize.Load()-uint64(r+b8&4095+4704+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(r+b8&4095+4704))) = uint8(hI)
	fj = *(*int64)(unsafe.Add(a, uint64(aU)))
	*(*int64)(unsafe.Add(a, uint64(aU))) = fj + 1
m:
	aV = r + 24
	if guarded && uint64(aV) >= m.MaxMem || !guarded && uint64(aV)|(m.MemSize.Load()-uint64(aV+8)) >= 1<<48 {
		panic(oob{})
	}
	b9 = *(*int64)(unsafe.Add(a, uint64(aV)))
	if guarded && uint64(r+b9&4095+4704) >= m.MaxMem || !guarded && uint64(r+b9&4095+4704)|(m.MemSize.Load()-uint64(r+b9&4095+4704+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(r+b9&4095+4704))) = uint8(aI)
	fk = *(*int64)(unsafe.Add(a, uint64(aV)))
	*(*int64)(unsafe.Add(a, uint64(aV))) = fk + 1
ba:
	dg = aT + 1
	fl = *(*int64)(unsafe.Add(a, uint64(c)))
	if (dg^fl)&4095 != 0 {
		aT = dg
		goto a8
	}
	goto aV
a9:
	Y = r + 4704
	Z = r + 24
	if guarded && uint64(Z) >= m.MaxMem || !guarded && uint64(Z)|(m.MemSize.Load()-uint64(Z+8)) >= 1<<48 {
		panic(oob{})
	}
	b7 = *(*int64)(unsafe.Add(a, uint64(Z)))
	aa = 4095
	eu = 255
	if guarded && uint64(Y+b7&aa) >= m.MaxMem || !guarded && uint64(Y+b7&aa)|(m.MemSize.Load()-uint64(Y+b7&aa+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Y+b7&aa))) = uint8(eu)
	fh = *(*int64)(unsafe.Add(a, uint64(Z)))
	df = 1
	bn = fh + df
	*(*int64)(unsafe.Add(a, uint64(Z))) = bn
	if guarded && uint64(Y+bn&aa) >= m.MaxMem || !guarded && uint64(Y+bn&aa)|(m.MemSize.Load()-uint64(Y+bn&aa+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Y+bn&aa))) = uint8(eu)
	fi = *(*int64)(unsafe.Add(a, uint64(Z)))
	*(*int64)(unsafe.Add(a, uint64(Z))) = fi + df
	goto ba
aW:
	m.StepsLeft = b - 1
	Fn1321(m, H)
	a = m.M
	b = m.StepsLeft
	goto aX
B:
	fs = 0
	do = m.G1
	ft = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(H))), base.Ui64(do), base.Ui64(fs)))
	if ft != do {
		goto bb
	}
bc:
	goto a
aY:
	m.StepsLeft = b - 1
	Fn1324(m, H)
	a = m.M
	b = m.StepsLeft
	goto aZ
bb:
	m.StepsLeft = b - 1
	Fn1324(m, H)
	a = m.M
	b = m.StepsLeft
	goto bc
a0:
	hJ = int32(*(*uint8)(unsafe.Add(a, uint64(n))))
	if hJ&72 == 0 {
		goto f
	}
	aW = c + 24
	if guarded && uint64(aW) >= m.MaxMem || !guarded && uint64(aW)|(m.MemSize.Load()-uint64(aW+8)) >= 1<<48 {
		panic(oob{})
	}
	cb = *(*int64)(unsafe.Add(a, uint64(aW)))
	hK = 10
	if guarded && uint64(c+cb&4095+4704) >= m.MaxMem || !guarded && uint64(c+cb&4095+4704)|(m.MemSize.Load()-uint64(c+cb&4095+4704+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c+cb&4095+4704))) = uint8(hK)
	fu = *(*int64)(unsafe.Add(a, uint64(aW)))
	*(*int64)(unsafe.Add(a, uint64(aW))) = fu + 1
	ac = *(*int64)(unsafe.Add(a, uint64(g)))
	I = ac + 8864
	dp = 0
	fv = m.G1
	if guarded && uint64(I) >= m.MaxMem || !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+8)) >= 1<<48 {
		panic(oob{})
	}
	fw = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(I))), base.Ui64(dp), base.Ui64(fv)))
	if fw != dp {
		goto bd
	}
be:
	if guarded && uint64(ac+24) >= m.MaxMem || !guarded && uint64(ac+24)|(m.MemSize.Load()-uint64(ac+24+8)) >= 1<<48 {
		panic(oob{})
	}
	cL = *(*int64)(unsafe.Add(a, uint64(ac+24)))
	*(*int64)(unsafe.Add(a, uint64(ac+40))) = cL
	dq = *(*int64)(unsafe.Add(a, uint64(ac+8832)))
	dr = cL - dq
	if uint64(dr) < 256 {
		goto D
	}
	ds = 255
	dt = ac + 32
	fx = *(*int64)(unsafe.Add(a, uint64(dt)))
	if uint64((fx-dq)&ds) < uint64(dr&ds) {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint64(dt))) = cL
	m.StepsLeft = b - 1
	fy = Fn8653(m, l0)
	a = m.M
	b = m.StepsLeft
	fz = 0
	du = m.G1
	fA = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(I))), base.Ui64(du), base.Ui64(fz)))
	if fA != du {
		goto bf
	}
bg:
	if fy == 0 {
		goto f
	}
	if guarded && uint64(l0+32) >= m.MaxMem || !guarded && uint64(l0+32)|(m.MemSize.Load()-uint64(l0+32+8)) >= 1<<48 {
		panic(oob{})
	}
	cc = *(*int64)(unsafe.Add(a, uint64(l0+32)))
	if guarded && uint64(cc+72) >= m.MaxMem || !guarded && uint64(cc+72)|(m.MemSize.Load()-uint64(cc+72+8)) >= 1<<48 {
		panic(oob{})
	}
	dv = *(*int64)(unsafe.Add(a, uint64(cc+72)))
	if dv == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	m.T0[dv].(func(*base.Module, int64))(m, l0)
	a = m.M
	b = m.StepsLeft
f:
	h = *(*int64)(unsafe.Add(a, uint64(g)))
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	bo = *(*int64)(unsafe.Add(a, uint64(h)))
	dx = 1
	fD = 0
	if guarded && uint64(h+int64(uint64(bo)>>3)&504+4192) >= m.MaxMem || !guarded && uint64(h+int64(uint64(bo)>>3)&504+4192)|(m.MemSize.Load()-uint64(h+int64(uint64(bo)>>3)&504+4192+8)) >= 1<<48 {
		panic(oob{})
	}
	fE = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(h+int64(uint64(bo)>>3)&504+4192))), base.Ui64(dx<<(uint(bo)%64))))
	bp = *(*int64)(unsafe.Add(a, uint64(h)))
	*(*int64)(unsafe.Add(a, uint64(h))) = bp + dx
	hL = 10
	if guarded && uint64(h+bp&4095+94) >= m.MaxMem || !guarded && uint64(h+bp&4095+94)|(m.MemSize.Load()-uint64(h+bp&4095+94+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(h+bp&4095+94))) = uint8(hL)
	fF = *(*int64)(unsafe.Add(a, uint64(h)))
	if !guarded && uint64(h+16)|(m.MemSize.Load()-uint64(h+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+16))) = fF
	fG = *(*int64)(unsafe.Add(a, uint64(bT)))
	if fG != fD {
		goto bh
	}
bi:
	ev = 1
	m.StepsLeft = b - 1
	hO = Fn1226(m, c3, ev, ev, 65)
	a = m.M
	b = m.StepsLeft
	goto a
bd:
	m.StepsLeft = b - 1
	Fn1321(m, I)
	a = m.M
	b = m.StepsLeft
	goto be
D:
	fB = 0
	dw = m.G1
	fC = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(I))), base.Ui64(dw), base.Ui64(fB)))
	if fC != dw {
		goto bj
	}
bk:
	goto f
bf:
	m.StepsLeft = b - 1
	Fn1324(m, I)
	a = m.M
	b = m.StepsLeft
	goto bg
bj:
	m.StepsLeft = b - 1
	Fn1324(m, I)
	a = m.M
	b = m.StepsLeft
	goto bk
bh:
	dy = *(*int64)(unsafe.Add(a, uint64(bT)))
	if dy == 0 {
		goto E
	}
	s = dy
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(s+8) >= m.MaxMem || !guarded && uint64(s+8)|(m.MemSize.Load()-uint64(s+8+4)) >= 1<<48 {
		panic(oob{})
	}
	hM = *(*int32)(unsafe.Add(a, uint64(s+8)))
	if hM != 17921 {
		goto bm
	}
	m.StepsLeft = b - 1
	fH = Fn1371(m, s)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(s+24)|(m.MemSize.Load()-uint64(s+24+8)) >= 1<<48 {
		panic(oob{})
	}
	bq = *(*int64)(unsafe.Add(a, uint64(s+24)))
	if bq == 0 {
		goto F
	}
	if guarded && uint64(bq+56) >= m.MaxMem || !guarded && uint64(bq+56)|(m.MemSize.Load()-uint64(bq+56+8)) >= 1<<48 {
		panic(oob{})
	}
	dz = *(*int64)(unsafe.Add(a, uint64(bq+56)))
	if dz == 0 {
		goto F
	}
	hN = *(*int32)(unsafe.Add(a, uint64(s+12)))
	m.StepsLeft = b - 1
	Fn3986(m, dz, hN, 1)
	a = m.M
	b = m.StepsLeft
F:
	m.StepsLeft = b - 1
	Fn1374(m, s, fH)
	a = m.M
	b = m.StepsLeft
	dA = *(*int64)(unsafe.Add(a, uint64(s+16)))
	if dA != 0 {
		s = dA
		goto bl
	}
E:
	goto bi
bm:
	m.StepsLeft = b - 1
	Fn1400(m, 264264, 0)
	a = m.M
	b = m.StepsLeft
	goto E
a1:
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	br = *(*int64)(unsafe.Add(a, uint64(c)))
	dB = 1
	fI = 0
	if guarded && uint64(c+int64(uint64(br)>>3)&504+4192) >= m.MaxMem || !guarded && uint64(c+int64(uint64(br)>>3)&504+4192)|(m.MemSize.Load()-uint64(c+int64(uint64(br)>>3)&504+4192+8)) >= 1<<48 {
		panic(oob{})
	}
	fJ = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(c+int64(uint64(br)>>3)&504+4192))), base.Ui64(dB<<(uint(br)%64))))
	bs = *(*int64)(unsafe.Add(a, uint64(c)))
	*(*int64)(unsafe.Add(a, uint64(c))) = bs + dB
	hQ = 0
	if guarded && uint64(c+bs&4095+94) >= m.MaxMem || !guarded && uint64(c+bs&4095+94)|(m.MemSize.Load()-uint64(c+bs&4095+94+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c+bs&4095+94))) = uint8(hQ)
	fK = *(*int64)(unsafe.Add(a, uint64(c)))
	if !guarded && uint64(c+16)|(m.MemSize.Load()-uint64(c+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+16))) = fK
	fL = *(*int64)(unsafe.Add(a, uint64(bT)))
	if fL != fI {
		goto bn
	}
bo:
	ew = 1
	m.StepsLeft = b - 1
	hT = Fn1226(m, c3, ew, ew, 65)
	a = m.M
	b = m.StepsLeft
	goto a
bn:
	dC = *(*int64)(unsafe.Add(a, uint64(bT)))
	if dC == 0 {
		goto G
	}
	t = dC
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(t+8) >= m.MaxMem || !guarded && uint64(t+8)|(m.MemSize.Load()-uint64(t+8+4)) >= 1<<48 {
		panic(oob{})
	}
	hR = *(*int32)(unsafe.Add(a, uint64(t+8)))
	if hR != 17921 {
		goto bq
	}
	m.StepsLeft = b - 1
	fM = Fn1371(m, t)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(t+24)|(m.MemSize.Load()-uint64(t+24+8)) >= 1<<48 {
		panic(oob{})
	}
	bt = *(*int64)(unsafe.Add(a, uint64(t+24)))
	if bt == 0 {
		goto H
	}
	if guarded && uint64(bt+56) >= m.MaxMem || !guarded && uint64(bt+56)|(m.MemSize.Load()-uint64(bt+56+8)) >= 1<<48 {
		panic(oob{})
	}
	dD = *(*int64)(unsafe.Add(a, uint64(bt+56)))
	if dD == 0 {
		goto H
	}
	hS = *(*int32)(unsafe.Add(a, uint64(t+12)))
	m.StepsLeft = b - 1
	Fn3986(m, dD, hS, 1)
	a = m.M
	b = m.StepsLeft
H:
	m.StepsLeft = b - 1
	Fn1374(m, t, fM)
	a = m.M
	b = m.StepsLeft
	dE = *(*int64)(unsafe.Add(a, uint64(t+16)))
	if dE != 0 {
		t = dE
		goto bp
	}
G:
	goto bo
bq:
	m.StepsLeft = b - 1
	Fn1400(m, 264264, 0)
	a = m.M
	b = m.StepsLeft
	goto G
a2:
	hV = *(*int32)(unsafe.Add(a, uint64(n)))
	ex = hV
	goto a3
a4:
	if guarded && uint64(c+16) >= m.MaxMem || !guarded && uint64(c+16)|(m.MemSize.Load()-uint64(c+16+8)) >= 1<<48 {
		panic(oob{})
	}
	fN = *(*int64)(unsafe.Add(a, uint64(c+16)))
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	fO = *(*int64)(unsafe.Add(a, uint64(c)))
	if fN == fO {
		goto br
	}
bs:
	u = *(*int64)(unsafe.Add(a, uint64(l0+560)))
	if f == 255 {
		goto bt
	}
	hZ = int32(*(*uint8)(unsafe.Add(a, uint64(l0+237))))
	if hZ&2 == 0 {
		goto n
	}
	if f == 9 {
		goto n
	}
	if guarded && uint64(base.I64_extend_i32_u(f)+1009328) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(f)+1009328)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(f)+1009328+1)) >= 1<<48 {
		panic(oob{})
	}
	h0 = int32(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(f)+1009328))))
	if h0&8 == 0 {
		goto n
	}
	aX = u + 24
	if guarded && uint64(aX) >= m.MaxMem || !guarded && uint64(aX)|(m.MemSize.Load()-uint64(aX+8)) >= 1<<48 {
		panic(oob{})
	}
	cf = *(*int64)(unsafe.Add(a, uint64(aX)))
	h1 = 255
	if guarded && uint64(u+cf&4095+4704) >= m.MaxMem || !guarded && uint64(u+cf&4095+4704)|(m.MemSize.Load()-uint64(u+cf&4095+4704+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(u+cf&4095+4704))) = uint8(h1)
	fT = *(*int64)(unsafe.Add(a, uint64(aX)))
	*(*int64)(unsafe.Add(a, uint64(aX))) = fT + 1
n:
	aY = u + 24
	if guarded && uint64(aY) >= m.MaxMem || !guarded && uint64(aY)|(m.MemSize.Load()-uint64(aY+8)) >= 1<<48 {
		panic(oob{})
	}
	cg = *(*int64)(unsafe.Add(a, uint64(aY)))
	if guarded && uint64(u+cg&4095+4704) >= m.MaxMem || !guarded && uint64(u+cg&4095+4704)|(m.MemSize.Load()-uint64(u+cg&4095+4704+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(u+cg&4095+4704))) = uint8(f)
	fU = *(*int64)(unsafe.Add(a, uint64(aY)))
	*(*int64)(unsafe.Add(a, uint64(aY))) = fU + 1
bu:
	m.StepsLeft = b - 1
	Fn8668(m, l0)
	a = m.M
	b = m.StepsLeft
	goto a5
br:
	ad = c + 4704
	aC = c + 24
	if !guarded && uint64(aC)|(m.MemSize.Load()-uint64(aC+8)) >= 1<<48 {
		panic(oob{})
	}
	cd = *(*int64)(unsafe.Add(a, uint64(aC)))
	ae = 4095
	hX = 255
	if guarded && uint64(ad+cd&ae) >= m.MaxMem || !guarded && uint64(ad+cd&ae)|(m.MemSize.Load()-uint64(ad+cd&ae+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ad+cd&ae))) = uint8(hX)
	fP = *(*int64)(unsafe.Add(a, uint64(aC)))
	dF = 1
	bu = fP + dF
	*(*int64)(unsafe.Add(a, uint64(aC))) = bu
	hY = 129
	if guarded && uint64(ad+bu&ae) >= m.MaxMem || !guarded && uint64(ad+bu&ae)|(m.MemSize.Load()-uint64(ad+bu&ae+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ad+bu&ae))) = uint8(hY)
	fQ = *(*int64)(unsafe.Add(a, uint64(aC)))
	*(*int64)(unsafe.Add(a, uint64(aC))) = fQ + dF
	goto bs
bt:
	af = u + 4704
	ag = u + 24
	if guarded && uint64(ag) >= m.MaxMem || !guarded && uint64(ag)|(m.MemSize.Load()-uint64(ag+8)) >= 1<<48 {
		panic(oob{})
	}
	ce = *(*int64)(unsafe.Add(a, uint64(ag)))
	ah = 4095
	ey = 255
	if guarded && uint64(af+ce&ah) >= m.MaxMem || !guarded && uint64(af+ce&ah)|(m.MemSize.Load()-uint64(af+ce&ah+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(af+ce&ah))) = uint8(ey)
	fR = *(*int64)(unsafe.Add(a, uint64(ag)))
	dG = 1
	bv = fR + dG
	*(*int64)(unsafe.Add(a, uint64(ag))) = bv
	if guarded && uint64(af+bv&ah) >= m.MaxMem || !guarded && uint64(af+bv&ah)|(m.MemSize.Load()-uint64(af+bv&ah+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(af+bv&ah))) = uint8(ey)
	fS = *(*int64)(unsafe.Add(a, uint64(ag)))
	*(*int64)(unsafe.Add(a, uint64(ag))) = fS + dG
	goto bu
a6:
	dJ = *(*int64)(unsafe.Add(a, uint64(dI)))
	if dJ == 0 {
		goto I
	}
	v = dJ
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(v+8) >= m.MaxMem || !guarded && uint64(v+8)|(m.MemSize.Load()-uint64(v+8+4)) >= 1<<48 {
		panic(oob{})
	}
	h4 = *(*int32)(unsafe.Add(a, uint64(v+8)))
	if h4 != 17921 {
		goto bw
	}
	m.StepsLeft = b - 1
	fZ = Fn1371(m, v)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(v+24)|(m.MemSize.Load()-uint64(v+24+8)) >= 1<<48 {
		panic(oob{})
	}
	bz = *(*int64)(unsafe.Add(a, uint64(v+24)))
	if bz == 0 {
		goto J
	}
	if guarded && uint64(bz+56) >= m.MaxMem || !guarded && uint64(bz+56)|(m.MemSize.Load()-uint64(bz+56+8)) >= 1<<48 {
		panic(oob{})
	}
	dK = *(*int64)(unsafe.Add(a, uint64(bz+56)))
	if dK == 0 {
		goto J
	}
	h5 = *(*int32)(unsafe.Add(a, uint64(v+12)))
	m.StepsLeft = b - 1
	Fn3986(m, dK, h5, 1)
	a = m.M
	b = m.StepsLeft
J:
	m.StepsLeft = b - 1
	Fn1374(m, v, fZ)
	a = m.M
	b = m.StepsLeft
	dL = *(*int64)(unsafe.Add(a, uint64(v+16)))
	if dL != 0 {
		v = dL
		goto bv
	}
I:
	goto a7
bw:
	m.StepsLeft = b - 1
	Fn1400(m, 264264, 0)
	a = m.M
	b = m.StepsLeft
	goto I
bx:
	gp = *(*int64)(unsafe.Add(a, uint64(ch)))
	gq = *(*int64)(unsafe.Add(a, uint64(c)))
	cs = gq
	ct = gp
	goto j
by:
	x = base.I64_extend_i32_u(aJ) & 255
	if cX == 0 {
		goto bz
	}
	if aJ != 95 {
		goto bA
	}
bB:
	cY = cE + 1
K:
	*(*int64)(unsafe.Add(a, uint64(c))) = aE
	bc = *(*int32)(unsafe.Add(a, uint64(n)))
	if bc&8 == 0 {
		goto c
	}
	if bc&1024 != 0 {
		goto bC
	}
	if f != cW {
		goto L
	}
	if bc&16 != 0 {
		goto L
	}
	z = *(*int64)(unsafe.Add(a, uint64(g)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint64(c4))))
	if aK == 255 {
		goto bD
	}
	if bc&512 == 0 {
		goto o
	}
	if aK == 9 {
		goto o
	}
	if guarded && uint64(base.I64_extend_i32_u(aK)+1009328) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(aK)+1009328)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(aK)+1009328+1)) >= 1<<48 {
		panic(oob{})
	}
	ij = int32(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(aK)+1009328))))
	if ij&8 == 0 {
		goto o
	}
	a2 = z + 24
	if guarded && uint64(a2) >= m.MaxMem || !guarded && uint64(a2)|(m.MemSize.Load()-uint64(a2+8)) >= 1<<48 {
		panic(oob{})
	}
	co = *(*int64)(unsafe.Add(a, uint64(a2)))
	ik = 255
	if guarded && uint64(z+co&4095+4704) >= m.MaxMem || !guarded && uint64(z+co&4095+4704)|(m.MemSize.Load()-uint64(z+co&4095+4704+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(z+co&4095+4704))) = uint8(ik)
	gc = *(*int64)(unsafe.Add(a, uint64(a2)))
	*(*int64)(unsafe.Add(a, uint64(a2))) = gc + 1
o:
	a3 = z + 24
	if guarded && uint64(a3) >= m.MaxMem || !guarded && uint64(a3)|(m.MemSize.Load()-uint64(a3+8)) >= 1<<48 {
		panic(oob{})
	}
	cp = *(*int64)(unsafe.Add(a, uint64(a3)))
	if guarded && uint64(z+cp&4095+4704) >= m.MaxMem || !guarded && uint64(z+cp&4095+4704)|(m.MemSize.Load()-uint64(z+cp&4095+4704+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(z+cp&4095+4704))) = uint8(aK)
	gd = *(*int64)(unsafe.Add(a, uint64(a3)))
	*(*int64)(unsafe.Add(a, uint64(a3))) = gd + 1
c:
	if f != cW {
		cE = cY
		goto am
	}
	goto bx
w:
	goto by
bz:
	cY = cE
	goto K
bE:
	if cE != 0 {
		cs = E
		ct = aD
		goto j
	}
	cY = 0
	goto K
bA:
	if guarded && uint64(x+1009328) >= m.MaxMem || !guarded && uint64(x+1009328)|(m.MemSize.Load()-uint64(x+1009328+1)) >= 1<<48 {
		panic(oob{})
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint64(x+1009328))))
	if h8&7 == 0 {
		goto bE
	}
	goto bB
bC:
	bB = c + 93
	if !guarded && uint64(bB)|(m.MemSize.Load()-uint64(bB+1)) >= 1<<48 {
		panic(oob{})
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint64(bB))))
	if h9&2 == 0 {
		goto bF
	}
bG:
	y = *(*int64)(unsafe.Add(a, uint64(g)))
	if aJ == -1 {
		goto bH
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint64(F))))
	if id&2 == 0 {
		goto p
	}
	if aJ == 9 {
		goto p
	}
	if guarded && uint64(x+1009328) >= m.MaxMem || !guarded && uint64(x+1009328)|(m.MemSize.Load()-uint64(x+1009328+1)) >= 1<<48 {
		panic(oob{})
	}
	ie = int32(*(*uint8)(unsafe.Add(a, uint64(x+1009328))))
	if ie&8 == 0 {
		goto p
	}
	aZ = y + 24
	if guarded && uint64(aZ) >= m.MaxMem || !guarded && uint64(aZ)|(m.MemSize.Load()-uint64(aZ+8)) >= 1<<48 {
		panic(oob{})
	}
	ck = *(*int64)(unsafe.Add(a, uint64(aZ)))
	ig = 255
	if guarded && uint64(y+ck&4095+4704) >= m.MaxMem || !guarded && uint64(y+ck&4095+4704)|(m.MemSize.Load()-uint64(y+ck&4095+4704+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(y+ck&4095+4704))) = uint8(ig)
	f3 = *(*int64)(unsafe.Add(a, uint64(aZ)))
	*(*int64)(unsafe.Add(a, uint64(aZ))) = f3 + 1
p:
	a0 = y + 24
	if guarded && uint64(a0) >= m.MaxMem || !guarded && uint64(a0)|(m.MemSize.Load()-uint64(a0+8)) >= 1<<48 {
		panic(oob{})
	}
	cl = *(*int64)(unsafe.Add(a, uint64(a0)))
	if guarded && uint64(y+cl&4095+4704) >= m.MaxMem || !guarded && uint64(y+cl&4095+4704)|(m.MemSize.Load()-uint64(y+cl&4095+4704+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(y+cl&4095+4704))) = uint8(aJ)
	f4 = *(*int64)(unsafe.Add(a, uint64(a0)))
	*(*int64)(unsafe.Add(a, uint64(a0))) = f4 + 1
bI:
	if bA == 0 {
		goto c
	}
	J = c + 24
	f5 = *(*int64)(unsafe.Add(a, uint64(J)))
	a1 = bA
	dO = f5
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = 4095
	al = d + dO&bD
	if guarded && uint64(w+(a1+E)&bD) >= m.MaxMem || !guarded && uint64(w+(a1+E)&bD)|(m.MemSize.Load()-uint64(w+(a1+E)&bD+1)) >= 1<<48 {
		panic(oob{})
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint64(w+(a1+E)&bD))))
	if eB == 255 {
		goto bK
	}
	if guarded && uint64(al) >= m.MaxMem || !guarded && uint64(al)|(m.MemSize.Load()-uint64(al+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(al))) = uint8(eB)
bL:
	f7 = *(*int64)(unsafe.Add(a, uint64(J)))
	cm = 1
	bF = f7 + cm
	*(*int64)(unsafe.Add(a, uint64(J))) = bF
	am = 4095
	ih = 255
	if guarded && uint64(d+bF&am) >= m.MaxMem || !guarded && uint64(d+bF&am)|(m.MemSize.Load()-uint64(d+bF&am+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+bF&am))) = uint8(ih)
	f8 = *(*int64)(unsafe.Add(a, uint64(J)))
	bG = f8 + cm
	*(*int64)(unsafe.Add(a, uint64(J))) = bG
	ii = 128
	if guarded && uint64(d+bG&am) >= m.MaxMem || !guarded && uint64(d+bG&am)|(m.MemSize.Load()-uint64(d+bG&am+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+bG&am))) = uint8(ii)
	f9 = *(*int64)(unsafe.Add(a, uint64(J)))
	dP = f9 + cm
	*(*int64)(unsafe.Add(a, uint64(J))) = dP
	dQ = a1 + cm
	if dQ != 0 {
		a1 = dQ
		dO = dP
		goto bJ
	}
	goto c
bF:
	cN = c + 24
	ci = *(*int64)(unsafe.Add(a, uint64(cN)))
	ia = 92
	if guarded && uint64(d+ci&4095) >= m.MaxMem || !guarded && uint64(d+ci&4095)|(m.MemSize.Load()-uint64(d+ci&4095+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+ci&4095))) = uint8(ia)
	f0 = *(*int64)(unsafe.Add(a, uint64(cN)))
	*(*int64)(unsafe.Add(a, uint64(cN))) = f0 + 1
	ib = int32(*(*uint8)(unsafe.Add(a, uint64(bB))))
	ic = ib | 2
	*(*uint8)(unsafe.Add(a, uint64(bB))) = uint8(ic)
	goto bG
bH:
	ai = y + 4704
	aj = y + 24
	if guarded && uint64(aj) >= m.MaxMem || !guarded && uint64(aj)|(m.MemSize.Load()-uint64(aj+8)) >= 1<<48 {
		panic(oob{})
	}
	cj = *(*int64)(unsafe.Add(a, uint64(aj)))
	ak = 4095
	eA = 255
	if guarded && uint64(ai+cj&ak) >= m.MaxMem || !guarded && uint64(ai+cj&ak)|(m.MemSize.Load()-uint64(ai+cj&ak+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ai+cj&ak))) = uint8(eA)
	f1 = *(*int64)(unsafe.Add(a, uint64(aj)))
	dN = 1
	bC = f1 + dN
	*(*int64)(unsafe.Add(a, uint64(aj))) = bC
	if guarded && uint64(ai+bC&ak) >= m.MaxMem || !guarded && uint64(ai+bC&ak)|(m.MemSize.Load()-uint64(ai+bC&ak+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ai+bC&ak))) = uint8(eA)
	f2 = *(*int64)(unsafe.Add(a, uint64(aj)))
	*(*int64)(unsafe.Add(a, uint64(aj))) = f2 + dN
	goto bI
bK:
	eC = 255
	if guarded && uint64(al) >= m.MaxMem || !guarded && uint64(al)|(m.MemSize.Load()-uint64(al+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(al))) = uint8(eC)
	f6 = *(*int64)(unsafe.Add(a, uint64(J)))
	bE = f6 + 1
	*(*int64)(unsafe.Add(a, uint64(J))) = bE
	if guarded && uint64(d+bE&4095) >= m.MaxMem || !guarded && uint64(d+bE&4095)|(m.MemSize.Load()-uint64(d+bE&4095+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+bE&4095))) = uint8(eC)
	goto bL
L:
	if aJ == 9 {
		goto bM
	}
	if guarded && uint64(x+1009328) >= m.MaxMem || !guarded && uint64(x+1009328)|(m.MemSize.Load()-uint64(x+1009328+1)) >= 1<<48 {
		panic(oob{})
	}
	ip = int32(*(*uint8)(unsafe.Add(a, uint64(x+1009328))))
	if ip&8 == 0 {
		goto bN
	}
	if bc&512 == 0 {
		goto c
	}
	L = c + 24
	if !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+8)) >= 1<<48 {
		panic(oob{})
	}
	cr = *(*int64)(unsafe.Add(a, uint64(L)))
	B = 4095
	eJ = 8
	if guarded && uint64(d+cr&B) >= m.MaxMem || !guarded && uint64(d+cr&B)|(m.MemSize.Load()-uint64(d+cr&B+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+cr&B))) = uint8(eJ)
	gi = *(*int64)(unsafe.Add(a, uint64(L)))
	cO = 1
	bK = gi + cO
	*(*int64)(unsafe.Add(a, uint64(L))) = bK
	iq = 32
	if guarded && uint64(d+bK&B) >= m.MaxMem || !guarded && uint64(d+bK&B)|(m.MemSize.Load()-uint64(d+bK&B+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+bK&B))) = uint8(iq)
	gj = *(*int64)(unsafe.Add(a, uint64(L)))
	bL = gj + cO
	*(*int64)(unsafe.Add(a, uint64(L))) = bL
	if guarded && uint64(d+bL&B) >= m.MaxMem || !guarded && uint64(d+bL&B)|(m.MemSize.Load()-uint64(d+bL&B+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+bL&B))) = uint8(eJ)
	gk = *(*int64)(unsafe.Add(a, uint64(L)))
	dT = gk + cO
	*(*int64)(unsafe.Add(a, uint64(L))) = dT
	ir = int32(*(*uint8)(unsafe.Add(a, uint64(F))))
	if ir&2 == 0 {
		goto c
	}
	bM = dT
bO:
	C = 4095
	eK = 8
	if guarded && uint64(d+bM&C) >= m.MaxMem || !guarded && uint64(d+bM&C)|(m.MemSize.Load()-uint64(d+bM&C+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+bM&C))) = uint8(eK)
	aq = c + 24
	if !guarded && uint64(aq)|(m.MemSize.Load()-uint64(aq+8)) >= 1<<48 {
		panic(oob{})
	}
	gl = *(*int64)(unsafe.Add(a, uint64(aq)))
	cP = 1
	bN = gl + cP
	*(*int64)(unsafe.Add(a, uint64(aq))) = bN
	is = 32
	if guarded && uint64(d+bN&C) >= m.MaxMem || !guarded && uint64(d+bN&C)|(m.MemSize.Load()-uint64(d+bN&C+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+bN&C))) = uint8(is)
	gm = *(*int64)(unsafe.Add(a, uint64(aq)))
	bO = gm + cP
	*(*int64)(unsafe.Add(a, uint64(aq))) = bO
	if guarded && uint64(d+bO&C) >= m.MaxMem || !guarded && uint64(d+bO&C)|(m.MemSize.Load()-uint64(d+bO&C+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+bO&C))) = uint8(eK)
	gn = *(*int64)(unsafe.Add(a, uint64(aq)))
	*(*int64)(unsafe.Add(a, uint64(aq))) = gn + cP
	goto c
bD:
	an = z + 4704
	ao = z + 24
	if guarded && uint64(ao) >= m.MaxMem || !guarded && uint64(ao)|(m.MemSize.Load()-uint64(ao+8)) >= 1<<48 {
		panic(oob{})
	}
	cn = *(*int64)(unsafe.Add(a, uint64(ao)))
	ap = 4095
	eD = 255
	if guarded && uint64(an+cn&ap) >= m.MaxMem || !guarded && uint64(an+cn&ap)|(m.MemSize.Load()-uint64(an+cn&ap+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(an+cn&ap))) = uint8(eD)
	ga = *(*int64)(unsafe.Add(a, uint64(ao)))
	dR = 1
	bH = ga + dR
	*(*int64)(unsafe.Add(a, uint64(ao))) = bH
	if guarded && uint64(an+bH&ap) >= m.MaxMem || !guarded && uint64(an+bH&ap)|(m.MemSize.Load()-uint64(an+bH&ap+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(an+bH&ap))) = uint8(eD)
	gb = *(*int64)(unsafe.Add(a, uint64(ao)))
	*(*int64)(unsafe.Add(a, uint64(ao))) = gb + dR
	goto c
bM:
	if (aE^aD)&4095 == 0 {
		goto bP
	}
	aF = cM
	cZ = 0
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(w+aF&4095) >= m.MaxMem || !guarded && uint64(w+aF&4095)|(m.MemSize.Load()-uint64(w+aF&4095+1)) >= 1<<48 {
		panic(oob{})
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint64(w+aF&4095))))
	if aL != 9 {
		goto bR
	}
	eG = cZ
bS:
	eH = base.B2i32(aL != 9)
	c0 = eG & 7
bT:
	K = c + 24
	if !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+8)) >= 1<<48 {
		panic(oob{})
	}
	cq = *(*int64)(unsafe.Add(a, uint64(K)))
	A = 4095
	in = 255
	if guarded && uint64(d+cq&A) >= m.MaxMem || !guarded && uint64(d+cq&A)|(m.MemSize.Load()-uint64(d+cq&A+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+cq&A))) = uint8(in)
	ge = *(*int64)(unsafe.Add(a, uint64(K)))
	dS = 1
	bI = ge + dS
	*(*int64)(unsafe.Add(a, uint64(K))) = bI
	io = 130
	if guarded && uint64(d+bI&A) >= m.MaxMem || !guarded && uint64(d+bI&A)|(m.MemSize.Load()-uint64(d+bI&A+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+bI&A))) = uint8(io)
	gf = *(*int64)(unsafe.Add(a, uint64(K)))
	bJ = gf + dS
	*(*int64)(unsafe.Add(a, uint64(K))) = bJ
	if eH != 0 {
		goto bU
	}
	eI = c0 | 128
bV:
	if guarded && uint64(d+bJ&A) >= m.MaxMem || !guarded && uint64(d+bJ&A)|(m.MemSize.Load()-uint64(d+bJ&A+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+bJ&A))) = uint8(eI)
	gg = *(*int64)(unsafe.Add(a, uint64(K)))
	*(*int64)(unsafe.Add(a, uint64(K))) = gg + 1
	goto c
bP:
	eH = 1
	c0 = 0
	goto bT
bR:
	if guarded && uint64(base.I64_extend_i32_u(aL)+1009328) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(aL)+1009328)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(aL)+1009328+1)) >= 1<<48 {
		panic(oob{})
	}
	il = int32(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(aL)+1009328))))
	if il&8 != 0 {
		goto bW
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint64(l0+225))))
	eE = base.B2i32(im&64 == 0) | base.B2i32(-65 < base.I32_extend8_s(aL))
bX:
	eF = eE + cZ
	if (aF^aD)&4095 != 0 {
		aF = aF - 1
		cZ = eF
		goto bQ
	}
	eG = eF
	goto bS
bW:
	eE = int32(uint32(bc)>>8) & 2
	goto bX
bU:
	eI = c0
	goto bV
bN:
	if !guarded && uint64(c+24)|(m.MemSize.Load()-uint64(c+24+8)) >= 1<<48 {
		panic(oob{})
	}
	gh = *(*int64)(unsafe.Add(a, uint64(c+24)))
	bM = gh
	goto bO
ai:
	m.StepsLeft = b - 1
	Fn1321(m, N)
	a = m.M
	b = m.StepsLeft
	goto aj
v:
	gy = 0
	d1 = m.G1
	gz = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(N))), base.Ui64(d1), base.Ui64(gy)))
	if gz != d1 {
		goto bY
	}
bZ:
	goto a
ak:
	m.StepsLeft = b - 1
	Fn1324(m, N)
	a = m.M
	b = m.StepsLeft
	goto al
bY:
	m.StepsLeft = b - 1
	Fn1324(m, N)
	a = m.M
	b = m.StepsLeft
	goto bZ
X:
	a4 = e + 24
	if guarded && uint64(a4) >= m.MaxMem || !guarded && uint64(a4)|(m.MemSize.Load()-uint64(a4+8)) >= 1<<48 {
		panic(oob{})
	}
	cw = *(*int64)(unsafe.Add(a, uint64(a4)))
	iy = 47
	if guarded && uint64(e+cw&4095+4704) >= m.MaxMem || !guarded && uint64(e+cw&4095+4704)|(m.MemSize.Load()-uint64(e+cw&4095+4704+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e+cw&4095+4704))) = uint8(iy)
	gA = *(*int64)(unsafe.Add(a, uint64(a4)))
	*(*int64)(unsafe.Add(a, uint64(a4))) = gA + 1
	iz = int32(*(*uint8)(unsafe.Add(a, uint64(aN))))
	iA = iz & 253
	*(*uint8)(unsafe.Add(a, uint64(aN))) = uint8(iA)
	goto Y
Z:
	a5 = e + 24
	if guarded && uint64(a5) >= m.MaxMem || !guarded && uint64(a5)|(m.MemSize.Load()-uint64(a5+8)) >= 1<<48 {
		panic(oob{})
	}
	cx = *(*int64)(unsafe.Add(a, uint64(a5)))
	iB = 10
	if guarded && uint64(e+cx&4095+4704) >= m.MaxMem || !guarded && uint64(e+cx&4095+4704)|(m.MemSize.Load()-uint64(e+cx&4095+4704+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e+cx&4095+4704))) = uint8(iB)
	gB = *(*int64)(unsafe.Add(a, uint64(a5)))
	*(*int64)(unsafe.Add(a, uint64(a5))) = gB + 1
	goto s
aa:
	as = e + 4704
	bQ = e + 24
	cy = *(*int64)(unsafe.Add(a, uint64(bQ)))
	at = 4095
	iC = 255
	if guarded && uint64(as+cy&at) >= m.MaxMem || !guarded && uint64(as+cy&at)|(m.MemSize.Load()-uint64(as+cy&at+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(as+cy&at))) = uint8(iC)
	gE = *(*int64)(unsafe.Add(a, uint64(bQ)))
	d2 = 1
	bR = gE + d2
	*(*int64)(unsafe.Add(a, uint64(bQ))) = bR
	iD = 129
	if guarded && uint64(as+bR&at) >= m.MaxMem || !guarded && uint64(as+bR&at)|(m.MemSize.Load()-uint64(as+bR&at+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(as+bR&at))) = uint8(iD)
	gF = *(*int64)(unsafe.Add(a, uint64(bQ)))
	*(*int64)(unsafe.Add(a, uint64(bQ))) = gF + d2
	goto ab
ac:
	au = D + 4704
	av = D + 24
	if guarded && uint64(av) >= m.MaxMem || !guarded && uint64(av)|(m.MemSize.Load()-uint64(av+8)) >= 1<<48 {
		panic(oob{})
	}
	cz = *(*int64)(unsafe.Add(a, uint64(av)))
	aw = 4095
	eL = 255
	if guarded && uint64(au+cz&aw) >= m.MaxMem || !guarded && uint64(au+cz&aw)|(m.MemSize.Load()-uint64(au+cz&aw+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(au+cz&aw))) = uint8(eL)
	gG = *(*int64)(unsafe.Add(a, uint64(av)))
	d3 = 1
	bS = gG + d3
	*(*int64)(unsafe.Add(a, uint64(av))) = bS
	if guarded && uint64(au+bS&aw) >= m.MaxMem || !guarded && uint64(au+bS&aw)|(m.MemSize.Load()-uint64(au+bS&aw+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(au+bS&aw))) = uint8(eL)
	gH = *(*int64)(unsafe.Add(a, uint64(av)))
	*(*int64)(unsafe.Add(a, uint64(av))) = gH + d3
	goto s
ad:
	m.StepsLeft = b - 1
	Fn1321(m, O)
	a = m.M
	b = m.StepsLeft
	goto ae
t:
	gQ = 0
	eb = m.G1
	gR = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(O))), base.Ui64(eb), base.Ui64(gQ)))
	if gR != eb {
		goto b0
	}
b1:
	goto e
af:
	m.StepsLeft = b - 1
	Fn1324(m, O)
	a = m.M
	b = m.StepsLeft
	goto ag
b0:
	m.StepsLeft = b - 1
	Fn1324(m, O)
	a = m.M
	b = m.StepsLeft
	goto b1
ah:
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	gS = *(*int64)(unsafe.Add(a, uint64(e)))
	aG = gS
	goto u
}
func Fn10963(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64, l6 int64) int64 {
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
	cL = Fn10987(m, l2)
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
	b = Fn3277(m, base.I64_extend_i32_u(ay+bf+bh+bj)+248, 3520, -1)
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
	*(*int64)(unsafe.Add(a, uint64(b - -64))) = 779776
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
	Fn1320(m, cR)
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
	Fn1323(m, cS)
	a = m.M
	d = m.StepsLeft
	bW = y
cs:
	if bW != 0 {
		goto q
	}
	G = 0
	m.StepsLeft = d - 1
	cT = Fn10963(m, l0, G, aA, G, G, G, G)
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
	l = Fn3267(m, 64, 3520)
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
	Fn1321(m, T)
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
	Fn3244(m, l)
	a = m.M
	d = m.StepsLeft
	goto R
cZ:
	m.StepsLeft = d - 1
	Fn1324(m, aa)
	a = m.M
	d = m.StepsLeft
	goto c0
ct:
	c2 = *(*int64)(unsafe.Add(a, uint64(b+184)))
	m.StepsLeft = d - 1
	Fn3244(m, c2)
	a = m.M
	d = m.StepsLeft
	m.StepsLeft = d - 1
	Fn3244(m, b)
	a = m.M
	d = m.StepsLeft
	A = 0
	goto j
cu:
	m.StepsLeft = d - 1
	Fn1321(m, ac)
	a = m.M
	d = m.StepsLeft
	goto cv
cw:
	m.StepsLeft = d - 1
	Fn1324(m, ae)
	a = m.M
	d = m.StepsLeft
	goto cx
}
func Fn10987(m *base.Module, l0 int32) int64 {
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
	return 795939
t:
	return 794200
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
	return 795985
r:
	return 795960
q:
	return 795924
p:
	return 795903
o:
	return 795882
n:
	return 795858
v:
	return 795834
w:
	return 795809
x:
	return 795784
y:
	return 795768
z:
	return 795751
A:
	return 795728
B:
	return 795708
C:
	return 795686
D:
	return 795659
E:
	return 795631
F:
	return 795603
G:
	return 795577
H:
	return 795548
I:
	return 795526
J:
	return 795503
K:
	return 795482
L:
	if l0 != 10750308 {
		goto a
	}
	return 795456
M:
	return 795433
N:
	return 795411
O:
	return 795382
P:
	return 795362
Q:
	return 795335
R:
	return 795307
S:
	return 795291
T:
	return 795274
U:
	return 795234
V:
	return 795216
W:
	return 795196
X:
	return 795174
Y:
	return 795155
Z:
	return 795146
aa:
	return 795136
ab:
	return 795120
ac:
	return 795112
ad:
	return 795098
ae:
	return 795087
af:
	return 795070
ag:
	return 795061
ah:
	return 795046
ai:
	return 795038
aj:
	if l0 != 10616833 {
		goto a
	}
	return 795020
ak:
	return 795006
al:
	return 794994
am:
	if l0 != 10551297 {
		goto a
	}
	return 794967
an:
	return 794948
ao:
	return 794922
ap:
	return 794908
aq:
	return 794889
ar:
	return 794863
as:
	return 794849
at:
	return 794836
au:
	return 794820
av:
	return 794804
aw:
	if l0 != 10485761 {
		goto a
	}
	return 794781
ax:
	return 794768
ay:
	return 794749
az:
	return 794736
aA:
	return 794725
aB:
	return 794710
aC:
	return 794671
aD:
	return 794646
aE:
	return 794629
aF:
	return 794605
aG:
	return 794589
aH:
	return 794575
aI:
	return 794555
aJ:
	return 794537
aK:
	return 794515
aL:
	return 794500
aM:
	return 794480
aN:
	return 794463
aO:
	return 794444
aP:
	if l0 != 10289153 {
		goto a
	}
	return 794418
aQ:
	return 794397
aR:
	return 794381
aS:
	return 794365
aT:
	return 794358
aU:
	return 794351
aV:
	return 794330
aW:
	return 794308
aX:
	return 794286
aY:
	return 794271
aZ:
	return 794257
a0:
	return 794245
a1:
	return 794238
a2:
	return 794224
a3:
	return 794215
a4:
	return 794177
a5:
	return 794160
a6:
	return 794147
a7:
	return 794126
a8:
	return 794105
a9:
	return 794078
ba:
	return 794047
bb:
	return 794017
bc:
	return 793989
bd:
	return 793966
be:
	return 793940
bf:
	return 793916
bg:
	return 793889
bh:
	return 793859
bi:
	return 793833
bj:
	return 793806
c:
	return 793796
d:
	return 793776
e:
	return 793751
bk:
	return 793735
bl:
	return 793720
bm:
	return 793700
bn:
	return 793689
f:
	return 793674
g:
	return 793662
h:
	return 793645
bo:
	return 793630
bp:
	return 793609
bq:
	return 793565
br:
	return 793542
bs:
	return 793523
bt:
	return 793508
bu:
	return 793496
bv:
	return 793485
bw:
	return 793467
bx:
	return 793448
by:
	return 793431
bz:
	return 793413
bA:
	return 793405
bB:
	return 793394
bC:
	return 793370
bD:
	return 793348
bE:
	return 793332
bF:
	return 793312
bG:
	return 793293
bH:
	return 793264
bI:
	return 793244
bJ:
	return 793229
bK:
	return 793214
bL:
	return 793206
bM:
	return 793189
bN:
	return 793174
bO:
	return 793159
bP:
	return 793131
bQ:
	return 793115
bR:
	return 793099
bS:
	return 793084
bT:
	return 793070
bU:
	return 793058
bV:
	return 793047
bW:
	return 793032
bX:
	return 793018
bY:
	return 792990
bZ:
	return 792966
b0:
	return 792952
b1:
	return 792936
b2:
	return 792926
b3:
	return 792914
b4:
	return 792887
b5:
	return 792856
b6:
	return 792830
b7:
	return 792803
b8:
	return 792774
b9:
	return 792744
ca:
	return 792717
cb:
	return 792687
cc:
	return 792667
cd:
	return 792647
ce:
	return 792619
cf:
	return 792602
cg:
	return 792586
ch:
	return 792554
ci:
	return 792522
cj:
	return 792490
ck:
	return 792458
cl:
	return 792426
cm:
	return 792394
cn:
	return 792362
co:
	return 792333
cp:
	return 792304
cq:
	return 792275
cr:
	return 792246
cs:
	return 792217
ct:
	return 792188
cu:
	return 792159
cv:
	return 792128
cw:
	return 792098
cx:
	return 792083
cy:
	return 792066
cz:
	return 792051
cA:
	return 792028
cB:
	return 791997
cC:
	return 791979
cD:
	return 791948
cE:
	return 791921
cF:
	return 791911
cG:
	return 791900
cH:
	return 791887
cI:
	return 791857
cJ:
	return 791827
cK:
	return 791797
cL:
	return 791767
cM:
	return 791737
cN:
	return 791707
cO:
	return 791685
cP:
	return 791663
cQ:
	return 791641
cR:
	return 791619
cS:
	return 791597
cT:
	return 791587
cU:
	return 791575
cV:
	return 791563
cW:
	return 791542
cX:
	return 791521
cY:
	return 791500
cZ:
	return 791479
c0:
	return 791452
c1:
	return 791420
c2:
	return 791390
c3:
	return 791362
c4:
	return 791334
c5:
	return 791302
c6:
	return 791277
c7:
	return 791255
c8:
	return 791233
c9:
	return 791216
da:
	return 791201
db:
	return 791185
dc:
	return 791175
dd:
	return 791152
de:
	return 791136
df:
	return 791113
dg:
	return 791088
dh:
	return 791061
di:
	return 791031
dj:
	return 791003
dk:
	return 790977
dl:
	return 790959
dm:
	return 790943
dn:
	return 790917
do:
	return 790892
dp:
	return 790867
dq:
	return 790839
dr:
	return 790825
ds:
	return 790813
dt:
	return 790790
du:
	return 790767
dv:
	return 790744
dw:
	return 790721
dx:
	return 790698
dy:
	return 790684
dz:
	return 790672
dA:
	return 790640
dB:
	return 790608
dC:
	return 790576
dD:
	return 790544
dE:
	return 790512
dF:
	return 790480
dG:
	return 790448
dH:
	return 790418
dI:
	return 790388
dJ:
	return 790358
dK:
	return 790328
dL:
	return 790298
dM:
	return 790268
dN:
	return 790240
dO:
	return 790212
dP:
	return 790180
dQ:
	return 790155
dR:
	return 790125
dS:
	return 790093
dT:
	return 790072
dU:
	return 790042
dV:
	return 790010
dW:
	return 789979
dX:
	return 789950
dY:
	return 789918
dZ:
	return 789896
d0:
	return 789870
d1:
	return 789845
d2:
	return 789814
d3:
	return 789784
d4:
	return 789763
d5:
	return 789739
d6:
	return 789716
d7:
	return 789695
d8:
	return 789682
d9:
	return 789660
ea:
	return 789631
eb:
	return 789601
ec:
	return 789590
ed:
	return 789570
ee:
	return 789552
ef:
	return 789531
eg:
	return 789505
eh:
	return 789483
ei:
	return 789461
ej:
	return 789439
ek:
	return 789417
el:
	return 789395
em:
	return 789373
en:
	return 789351
eo:
	return 789329
ep:
	return 789307
eq:
	return 789285
er:
	return 789264
es:
	return 789232
et:
	return 789211
eu:
	return 789197
ev:
	return 789181
ew:
	return 789152
ex:
	return 789131
ey:
	return 789104
ez:
	return 789072
eA:
	return 789051
eB:
	return 789025
eC:
	return 788997
eD:
	return 788972
eE:
	return 788948
eF:
	return 788933
eG:
	return 788922
eH:
	return 788896
eI:
	return 788877
eJ:
	return 788863
eK:
	return 782450
eL:
	return 788844
eM:
	return 788829
eN:
	return 788811
eO:
	return 788796
eP:
	return 788781
eQ:
	return 788768
eR:
	return 788753
eS:
	return 788725
eT:
	return 788710
eU:
	return 788691
eV:
	return 788673
eW:
	return 788662
eX:
	return 788652
eY:
	return 788637
eZ:
	return 788609
e0:
	return 788591
e1:
	return 788567
e2:
	return 788544
e3:
	return 788522
e4:
	return 788507
e5:
	return 788482
e6:
	return 788464
e7:
	return 788444
e8:
	return 788424
e9:
	return 788402
fa:
	return 788378
fb:
	return 788354
fc:
	return 788332
fd:
	return 788320
fe:
	return 788286
ff:
	return 788266
fg:
	return 788250
fh:
	return 788221
fi:
	return 788191
fj:
	return 788177
fk:
	return 788163
fl:
	return 788151
fm:
	return 788134
fn:
	return 788127
fo:
	return 788110
fp:
	return 788088
fq:
	return 788074
fr:
	return 788061
fs:
	return 788050
ft:
	return 788027
fu:
	return 788017
fv:
	return 787991
fw:
	return 787976
fx:
	return 787955
fy:
	return 787941
fz:
	return 787925
fA:
	return 787920
fB:
	return 787904
fC:
	return 787895
fD:
	return 787889
fE:
	return 787876
fF:
	return 787864
fG:
	return 787847
fH:
	return 787822
fI:
	return 787810
fJ:
	return 787801
fK:
	return 787796
fL:
	return 787789
fM:
	return 787784
fN:
	return 787776
fO:
	return 787769
fP:
	return 787765
fQ:
	return 787754
fR:
	return 787745
fS:
	return 787734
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
		a = 787720
		goto b
	}
	if l0 != 10027009 {
		goto a
	}
	return 788305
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
	return 793581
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
	return 794684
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
	return 795249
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
func Fn12001(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int32 {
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
	dF = Fn11983(m, l0, l4, l3)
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
	dO = Fn11720(m, l0, e+144)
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
	bT = Fn3267(m, z+17, 3264)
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
	cL = 12042144
	m.StepsLeft = b - 1
	Fn1320(m, cL)
	a = m.M
	b = m.StepsLeft
	cM = l0 + 280
	bU = *(*int64)(unsafe.Add(a, uint64(cM)))
	*(*int64)(unsafe.Add(a, uint64(cM))) = cK
	m.StepsLeft = b - 1
	Fn1323(m, cL)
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
	b4 = Fn11817(m, l0, dR, l3)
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
	jg = Fn15832(m, 2234792, 843636)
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
		Fn1424(m, 838932, e)
		a = m.M
		b = m.StepsLeft
		m.G0 = ai + dy
	}
s:
	m.StepsLeft = b - 1
	Fn1367(m, 12044508)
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
	if guarded && uint64(bt<<3+11969776) >= m.MaxMem || !guarded && uint64(bt<<3+11969776)|(m.MemSize.Load()-uint64(bt<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	hl = *(*int64)(unsafe.Add(a, uint64(bt<<3+11969776)))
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
	Fn163(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1369(m, 12044508)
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
	dI = Fn11850(m, l0, l1, cC, dH, l3)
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
	Fn1321(m, a7)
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
	en = Fn8458(m, t+4, el, 13, 839088, em, 0, e+16, em)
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
	e4 = Fn8458(m, A+8, e2, 7, 839312, e3, 0, e+16, e3)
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
	fb = Fn8458(m, v+4, e9, 7, 839312, fa, 0, e+16, fa)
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
	aN = 2234680
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(aN) >= m.MaxMem || !guarded && uint64(aN)|(m.MemSize.Load()-uint64(aN+8)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(a, uint64(aN)))
	if o == 2234680 {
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
	if guarded && uint64(bi<<3+11969776) >= m.MaxMem || !guarded && uint64(bi<<3+11969776)|(m.MemSize.Load()-uint64(bi<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	gO = *(*int64)(unsafe.Add(a, uint64(bi<<3+11969776)))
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
	Fn163(m)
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
	if !guarded && m.MemSize.Load() < uint64(_consts[98]) {
		panic(oob{})
	}
	iM = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if iM != 0 {
		goto B
	}
	iN = 1
	*(*uint8)(unsafe.Add(a, _consts[99])) = uint8(iN)
	dh = 0
	m.StepsLeft = b - 1
	Fn322(m, 838522, 540, dh, dh)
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
	if guarded && uint64(bl<<3+11969776) >= m.MaxMem || !guarded && uint64(bl<<3+11969776)|(m.MemSize.Load()-uint64(bl<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	gS = *(*int64)(unsafe.Add(a, uint64(bl<<3+11969776)))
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
	Fn163(m)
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
	bP = Fn8458(m, ae+4, (iY-4)&65535, 8, 839616, cu, 0, dl, cu)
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
	if !guarded && m.MemSize.Load() < uint64(_consts[100]) {
		panic(oob{})
	}
	g0 = *(*int64)(unsafe.Add(a, _consts[101]))
	if 7 < uint64(g0) {
		goto E
	}
	i1 = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if i1 != 0 {
		goto E
	}
	i2 = 1
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(i2)
	dn = 826456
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
	Fn322(m, dn, fI, 826504, l+16)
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
	g1 = *(*int64)(unsafe.Add(a, _consts[101]))
	if 7 < uint64(g1) {
		goto F
	}
	i3 = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if i3 != 0 {
		goto F
	}
	i4 = 1
	*(*uint8)(unsafe.Add(a, _consts[103])) = uint8(i4)
	do = 826456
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
	Fn322(m, do, fQ, 826504, l)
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
	*(*int64)(unsafe.Add(a, uint64(l3))) = 831712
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
	gy = 12039784
	cT = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[104]) {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, _consts[105])) = cT
	gz = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, _consts[106])), base.Ui64(int64(-1))))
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
	gl = 12039784
	cG = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[105]) {
		panic(oob{})
	}
	gm = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[106])), base.Ui64(cG), base.Ui64(int64(1))))
	if gm == cG {
		goto cf
	}
	m.StepsLeft = b - 1
	gp = Fn1346(m, gl, 2)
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
	dL = Fn11824(m, l0, e+16, l3)
	a = m.M
	b = m.StepsLeft
	if dL != 0 {
		goto b9
	}
	gu = 12039784
	cJ = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[104]) {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, _consts[105])) = cJ
	gv = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, _consts[106])), base.Ui64(int64(-1))))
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
	Fn1324(m, a9)
	a = m.M
	b = m.StepsLeft
	goto I
cf:
	gn = m.G1
	if !guarded && m.MemSize.Load() < uint64(_consts[104]) {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, _consts[105])) = gn
	goto cg
ch:
	gq = *(*int64)(unsafe.Add(a, uint64(l0+1800)))
	if gq == 0 {
		goto J
	}
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn1321(m, ba)
	a = m.M
	b = m.StepsLeft
	goto J
ck:
	gt = *(*int64)(unsafe.Add(a, uint64(l4+8)))
	base.MemoryCopy64(m, e+16|2, gt+4, cI)
	goto cl
cm:
	m.StepsLeft = b - 1
	Fn1350(m, gu)
	a = m.M
	b = m.StepsLeft
	goto cn
ag:
	if guarded && uint64(at+4) >= m.MaxMem || !guarded && uint64(at+4)|(m.MemSize.Load()-uint64(at+4+4)) >= 1<<48 {
		panic(oob{})
	}
	hC = *(*int32)(unsafe.Add(a, uint64(at+4)))
	m.StepsLeft = b - 1
	dM = Fn11819(m, l0, hC, l3)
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
	Fn2876(m, bU, bU)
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
	hK = Fn1318(m, 12043336)
	a = m.M
	b = m.StepsLeft
	if hK != 0 {
		goto L
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[107]) {
		panic(oob{})
	}
	hL = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if hL != 0 {
		goto L
	}
	hM = 1
	*(*uint8)(unsafe.Add(a, _consts[108])) = uint8(hM)
	cQ = 826456
	*(*int64)(unsafe.Add(a, uint64(s))) = cQ
	dP = 2268
	*(*int32)(unsafe.Add(a, uint64(s)+8)) = dP
	m.StepsLeft = b - 1
	Fn322(m, cQ, dP, 826504, s)
	a = m.M
	b = m.StepsLeft
L:
	m.StepsLeft = b - 1
	hN = Fn811(m, gx+704, cP, s+16)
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
	hO = Fn811(m, 12039752, cP, s+16)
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
	Fn11814(m, l0, dS, hS^dS|(hT^hR), 0, 0)
	a = m.M
	b = m.StepsLeft
	goto aA
ca:
	m.StepsLeft = b - 1
	Fn1350(m, gy)
	a = m.M
	b = m.StepsLeft
	goto cb
aY:
	if guarded && uint64(aw+4) >= m.MaxMem || !guarded && uint64(aw+4)|(m.MemSize.Load()-uint64(aw+4+4)) >= 1<<48 {
		panic(oob{})
	}
	hU = *(*int32)(unsafe.Add(a, uint64(aw+4)))
	m.StepsLeft = b - 1
	dT = Fn12028(m, l0, hU, l3)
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
	dU = Fn11826(m, l0, base.B2i32(hV != 0))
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
	dV = Fn11821(m, l0, gA)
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
	h5 = Fn1318(m, 12043336)
	a = m.M
	b = m.StepsLeft
	if h5 != 0 {
		goto g
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[109]) {
		panic(oob{})
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if h6 != 0 {
		goto g
	}
	h7 = 1
	*(*uint8)(unsafe.Add(a, _consts[110])) = uint8(h7)
	c0 = 830351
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
	Fn322(m, c0, ec, 826504, bb+-48)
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
	h9 = Fn1318(m, 12043336)
	a = m.M
	b = m.StepsLeft
	if h9 != 0 {
		goto M
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[107]) {
		panic(oob{})
	}
	ia = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if ia != 0 {
		goto M
	}
	ib = 1
	*(*uint8)(unsafe.Add(a, _consts[108])) = uint8(ib)
	c2 = 826456
	*(*int64)(unsafe.Add(a, uint64(k))) = c2
	ed = 2268
	*(*int32)(unsafe.Add(a, uint64(k)+8)) = ed
	m.StepsLeft = b - 1
	Fn322(m, c2, ed, 826504, k)
	a = m.M
	b = m.StepsLeft
M:
	m.StepsLeft = b - 1
	ic = Fn811(m, gE+704, 4, bb+-24)
	a = m.M
	b = m.StepsLeft
	if ic&32768 == 0 {
		goto cN
	}
cO:
	ee = 0
	m.StepsLeft = b - 1
	Fn11987(m, l0, ee, 3264, ee, 0)
	a = m.M
	b = m.StepsLeft
	goto cA
cN:
	m.StepsLeft = b - 1
	id = Fn811(m, 12039752, 4, bb+-24)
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
	fh = Fn8458(m, X+4, (iH-4)&65535, 7, 839312, fg, F, e+16, fg)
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
	*(*int64)(unsafe.Add(a, uint64(l3))) = 839440
	B = fs
	goto c
db:
	if guarded && uint64(Q) >= m.MaxMem || !guarded && uint64(Q)|(m.MemSize.Load()-uint64(Q+2)) >= 1<<48 {
		panic(oob{})
	}
	iR = int32(*(*uint16)(unsafe.Add(a, uint64(Q))))
	ft = 0
	m.StepsLeft = b - 1
	fu = Fn8458(m, Q+4, (iR-4)&65535, 2, 839568, ft, 0, x, ft)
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
	*(*int64)(unsafe.Add(a, uint64(l3))) = 839488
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
	*(*int64)(unsafe.Add(a, uint64(l3))) = 839520
	B = fA
	goto c
P:
	m.StepsLeft = b - 1
	fB = Fn11830(m, l0, base.B2i32(fz != 0))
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
	*(*int64)(unsafe.Add(a, uint64(l3))) = 831664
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
	*(*int64)(unsafe.Add(a, uint64(l3))) = 831824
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
	*(*int64)(unsafe.Add(a, uint64(l3))) = 831776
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
	*(*int64)(unsafe.Add(a, uint64(l3))) = 831888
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
	*(*int64)(unsafe.Add(a, uint64(l3))) = 831936
	p = cw
	goto b
T:
	m.StepsLeft = b - 1
	fZ = Fn11833(m, l0, ao, dt, l3, O)
	a = m.M
	b = m.StepsLeft
	if fZ != 0 {
		p = fZ
		goto b
	}
	goto dO
dP:
	dt = 5894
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
	i7 = Fn1318(m, 12043336)
	a = m.M
	b = m.StepsLeft
	if i7 != 0 {
		goto h
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[109]) {
		panic(oob{})
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if i8 != 0 {
		goto h
	}
	i9 = 1
	*(*uint8)(unsafe.Add(a, _consts[110])) = uint8(i9)
	dv = 830351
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
	Fn322(m, dv, f2, 826504, br+-48)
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
	jb = Fn1318(m, 12043336)
	a = m.M
	b = m.StepsLeft
	if jb != 0 {
		goto U
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[107]) {
		panic(oob{})
	}
	jc = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if jc != 0 {
		goto U
	}
	jd = 1
	*(*uint8)(unsafe.Add(a, _consts[108])) = uint8(jd)
	dx = 826456
	*(*int64)(unsafe.Add(a, uint64(n))) = dx
	f3 = 2268
	*(*int32)(unsafe.Add(a, uint64(n)+8)) = f3
	m.StepsLeft = b - 1
	Fn322(m, dx, f3, 826504, n)
	a = m.M
	b = m.StepsLeft
U:
	m.StepsLeft = b - 1
	je = Fn811(m, hh+704, 4, br+-24)
	a = m.M
	b = m.StepsLeft
	if je&32768 == 0 {
		goto dS
	}
dT:
	f4 = 0
	m.StepsLeft = b - 1
	Fn11987(m, l0, f4, 3264, f4, 0)
	a = m.M
	b = m.StepsLeft
	goto dR
dS:
	m.StepsLeft = b - 1
	jf = Fn811(m, 12039752, 4, br+-24)
	a = m.M
	b = m.StepsLeft
	goto dT
e:
	m.StepsLeft = b - 1
	Fn1369(m, 12044508)
	a = m.M
	b = m.StepsLeft
	goto aD
t:
	m.G2 = f5
	goto e
aE:
	m.StepsLeft = b - 1
	Fn11890(m, l0)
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
	Fn1324(m, bv)
	a = m.M
	b = m.StepsLeft
	goto aJ
}
func Fn13754(m *base.Module, l0 int64, l1 int64) int32 {
	var nq uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dS, nr, ah, dT, ns, nt, nu, nv, nw, nx, ny, dU, nz, nA, dV, nB int32
	var dW, aG, c5, bz, nC, dX, nD, nE, dY, nF, nG, dZ, d0, d1, ab, nH int32
	var nI, d2, nJ, nK, nL, c6, nM, aH, c7, d3, nN, c8, d4, nO, d5, nP int32
	var d6, d7, nQ, nR, c9, nS, nT, d8, da, nU, nV, nW, d9, nX, nY, nZ int32
	var aI, bA, bB, n0, n1, n2, n3, n4, n5, ea, n6, eb, n7, n8, n9, oa int32
	var ob, ec, ed, aJ, aK, oc, od, oe, of, og, oh, oi, oj, ok, ol, db int32
	var ee, om, on, ef, oo, eg, op, dc, oq, or, os, ot, dd, de, eh, ei int32
	var ou, df, ov, ow, ox, ej, oy, dg, dh, ek, oz, aL, bC, el, oA, em int32
	var oB, en, eo, di, ep, eq, er, dj, es, et, ac, eu, dk, aM, oC, ai int32
	var ev, ew, oD, dl, ex, ey, ez, dm, eA, bD, aj, oE, ak, oF, al, oG int32
	var am, oH, eB, dn, do, eC, eD, dp, eE, eF, dq, eG, eH, eI, oI, oJ int32
	var oK, eJ, oL, oM, eK, aN, dr, oN, eL, eM, eN, eO, eP, eQ, eR, aO int32
	var oO, oP, oQ, oR, oS, oT, eS, oU, oV, eT, oW, oX, oY, oZ, o0, eU int32
	var o1, o2, eV, eW, ds, o3, o4, o5, eX, o6, o7, o8, o9, pa, pb, eY int32
	var pc, pd, pe, eZ, e0, pf, pg, ph, pi, e1, pj, pk, pl, e2, e3, e4 int32
	var pm, e5, bE, pn, po, e6, pp, pq, e7, e8, e9, fa, dt, fb, fc, pr int32
	var fd, du, fe, ps, ff, pt, pu, dv, pv, pw, fg, px, py, fh, pz, pA int32
	var pB, fi, pC, pD, pE, pF, pG, pH, pI, pJ, pK, fj, fk, fl, fm, fn int32
	var fo, pL, pM, fp, fq, fr, fs, ft, fu, pN, pO, fv, pP, pQ, fw, pR int32
	var fx, pS, dw, pT, pU, pV, pW, dx, dy, fy, fz, pX, dz, pY, fA, fB int32
	var pZ, p0 int32
	var bF, p1, f, p2, p3, p4, G, dA, D, aP, p5, p6, bG, bH, p7, aQ int64
	var p8, bI, dB, p9, an, bJ, qa, bK, bL, qb, aR, qc, bM, fC, qd, g int64
	var dC, qe, aS, H, qf, fD, qg, I, c, aT, fE, qh, bN, dD, bO, bP int64
	var fF, bQ, bR, bS, bT, qi, aU, qj, d, qk, bU, bV, bW, aV, fG, e int64
	var ql, fH, qm, qn, qo, aW, F, bX, j, bY, bZ, b0, b1, b2, J, b3 int64
	var b4, b5, fI, fJ, b6, b7, aX, fK, b8, qp, qq, fL, qr, ao, ap, aq int64
	var fM, aY, qs, qt, aZ, a0, qu, qv, fN, qw, a1, K, qx, qy, b9, ca int64
	var qz, cb, cc, dE, fO, cd, ce, fP, fQ, fR, cf, a2, dF, v, cg, qA int64
	var fS, h, fT, ch, qB, qC, qD, E, ci, qE, cj, ck, qF, a3, qG, cl int64
	var cm, z, qH, qI, cn, qJ, co, cp, qK, a4, qL, qM, qN, fU, qO, a5 int64
	var cq, cr, fV, cs, fW, q, ct, qP, qQ, k, ad, a6, fX, fY, dG, a7 int64
	var fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, cu int64
	var ge, gf, gg, gh, gi, gj, gk, dH, gl, gm, gn, gp, gq, gr, gs, L int64
	var w, qR, gt, qS, gu, qT, gv, qU, qV, gw, qW, qX, a8, gx, ar, gy int64
	var gz, as, gA, A, gB, gC, at, gD, gE, gF, gG, au, gH, gI, gJ, gK int64
	var gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0 int64
	var g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg int64
	var hh, hi, hj, N, hk, O, hl, hm, hn, ho, P, hp, r, hq, hr, Q int64
	var hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH int64
	var hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX int64
	var hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id int64
	var ie, ig, ih, ii, ij, qY, qZ, q0, ik, cv, il, o, cw, q1, q2, l int64
	var ae, dI, im, in, dJ, a9, io, ip, iq, ir, is, it, iu, iv, iw, ix int64
	var iy, iz, iA, iB, iC, cx, iD, iE, iF, iG, iH, iI, iJ, dK, iK, iL int64
	var iM, iN, iO, iP, iQ, R, x, q3, iR, q4, iS, q5, iT, q6, q7, iU int64
	var q8, q9, ba, iV, av, iW, iX, aw, iY, B, iZ, i0, ax, i1, i2, i3 int64
	var i4, ay, i5, i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji int64
	var jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy int64
	var jz, jA, jB, jC, jD, jE, jF, jG, jH, S, jI, T, jJ, jK, jL, jM int64
	var U, jN, s, jO, jP, V, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ int64
	var j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf int64
	var kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv int64
	var kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, bb, bc, kH, dL, kI int64
	var kJ, p, dM, cy, ra, rb, n, af, bd, kK, kL, dN, be, kM, kN, kO int64
	var kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, cz, k1, k2, k3 int64
	var k4, k5, k6, k7, dO, k8, k9, la, lb, lc, ld, le, W, y, rc, lf int64
	var rd, lg, re, lh, rf, rg, li, rh, ri, bf, lj, az, lk, ll, aA, lm int64
	var C, ln, lo, aB, lp, lq, lr, ls, aC, lt, lu, lv, lw, lx, ly, lz int64
	var lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP int64
	var lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l2, l3, l4, l5, l6, l7 int64
	var X, l8, Y, l9, ma, mb, mc, Z, md, t, me, mf, aa, mg, mh, mi int64
	var mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, my int64
	var mz, mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN, mO int64
	var mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4 int64
	var m5, m6, bg, bh, m7, dP, m8, m9, rj, cA, rk, cB, cC, rl, bi, rm int64
	var cD, cE, cF, rn, i, dQ, na, ro, nb, cG, cH, rp, bj, nc, rq, rr int64
	var rs, cI, rt, cJ, cK, ru, bk, rv, cL, cM, rw, cN, cO, rx, bl, ry int64
	var cP, nd, cQ, rz, cR, cS, rA, bm, rB, cT, rC, rD, rE, u, rF, dR int64
	var ne, nf, rG, cU, ng, nh, rH, bn, rI, bo, cV, ni, rJ, bp, rK, bq int64
	var cW, rL, ag, nj, cX, rM, rN, rO, br, nk, cY, rP, rQ, nl, rR, aD int64
	var aE, aF, nm, bs, rS, rT, bt, bu, rU, rV, rW, nn, no, bv, cZ, rX int64
	var c0, c1, rY, bw, rZ, np, bx, c2, r0, c3, c4, r1, by, r2 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = or, os, ot, oE, oF, oG, oH, oX, o1, pp, pE, pH, pJ, pL, pO, pP
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = pQ, pU, pV, pW, pY, pZ, p0, qM, qO, ro, rH, rI, rK, rO
	dS = 0
	if guarded && uint64(l1+88) >= m.MaxMem || !guarded && uint64(l1+88)|(m.MemSize.Load()-uint64(l1+88+8)) >= 1<<48 {
		panic(oob{})
	}
	bF = *(*int64)(unsafe.Add(a, uint64(l1+88)))
	if guarded && uint64(bF&-2+143) >= m.MaxMem || !guarded && uint64(bF&-2+143)|(m.MemSize.Load()-uint64(bF&-2+143+1)) >= 1<<48 {
		panic(oob{})
	}
	nr = int32(*(*uint8)(unsafe.Add(a, uint64(bF&-2+143))))
	if nr&48 == dS {
		goto ab
	}
	if guarded && uint64(l0+680) >= m.MaxMem || !guarded && uint64(l0+680)|(m.MemSize.Load()-uint64(l0+680+8)) >= 1<<48 {
		panic(oob{})
	}
	np = *(*int64)(unsafe.Add(a, uint64(l0+680)))
	if np == 0 {
		goto ac
	}
	bx = np
ad:
	if guarded && uint64(bx) >= m.MaxMem || !guarded && uint64(bx)|(m.MemSize.Load()-uint64(bx+4)) >= 1<<48 {
		panic(oob{})
	}
	p0 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(bx))), base.Ui32(int32(1))))
	if guarded && uint64(l0+48) >= m.MaxMem || !guarded && uint64(l0+48)|(m.MemSize.Load()-uint64(l0+48+8)) >= 1<<48 {
		panic(oob{})
	}
	c2 = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if guarded && uint64(c2+800) >= m.MaxMem || !guarded && uint64(c2+800)|(m.MemSize.Load()-uint64(c2+800+8)) >= 1<<48 {
		panic(oob{})
	}
	r0 = *(*int64)(unsafe.Add(a, uint64(c2+800)))
	c3 = m.G1
	if guarded && uint64(c3+12) >= m.MaxMem || !guarded && uint64(c3+12)|(m.MemSize.Load()-uint64(c3+12+4)) >= 1<<48 {
		panic(oob{})
	}
	c4 = int64(*(*uint32)(unsafe.Add(a, uint64(c3+12))))
	if guarded && uint64(c4<<3+11969776) >= m.MaxMem || !guarded && uint64(c4<<3+11969776)|(m.MemSize.Load()-uint64(c4<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	r1 = *(*int64)(unsafe.Add(a, uint64(c4<<3+11969776)))
	by = r0 + r1 + 192
	if guarded && uint64(by) >= m.MaxMem || !guarded && uint64(by)|(m.MemSize.Load()-uint64(by+8)) >= 1<<48 {
		panic(oob{})
	}
	r2 = *(*int64)(unsafe.Add(a, uint64(by)))
	*(*int64)(unsafe.Add(a, uint64(by))) = r2 + 1
	m.StepsLeft = b
	return 0
ab:
	p1 = m.G0
	f = p1 - 176
	m.G0 = f
	if !guarded && m.MemSize.Load() < uint64(_consts[111]) {
		panic(oob{})
	}
	p2 = *(*int64)(unsafe.Add(a, _consts[112]))
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+176)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f)+168)) = p2
	p3 = *(*int64)(unsafe.Add(a, _consts[113]))
	*(*int64)(unsafe.Add(a, uint64(f)+160)) = p3
	p4 = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint64(f)+152)) = p4
	G = 48
	if guarded && uint64(l1+G) >= m.MaxMem || !guarded && uint64(l1+G)|(m.MemSize.Load()-uint64(l1+G+4)) >= 1<<48 {
		panic(oob{})
	}
	ah = *(*int32)(unsafe.Add(a, uint64(l1+G)))
	dA = 0
	*(*int64)(unsafe.Add(a, uint64(f)+144)) = dA
	*(*int64)(unsafe.Add(a, uint64(f)+136)) = dA
	*(*int64)(unsafe.Add(a, uint64(f)+128)) = dA
	if guarded && uint64(l0+G) >= m.MaxMem || !guarded && uint64(l0+G)|(m.MemSize.Load()-uint64(l0+G+8)) >= 1<<48 {
		panic(oob{})
	}
	D = *(*int64)(unsafe.Add(a, uint64(l0+G)))
	base.MemoryFill64(m, f+40, int32(0), int64(88))
	if ah != 0 {
		dU = dS
		goto w
	}
	aP = D + 1535
	if guarded && uint64(aP) >= m.MaxMem || !guarded && uint64(aP)|(m.MemSize.Load()-uint64(aP+1)) >= 1<<48 {
		panic(oob{})
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint64(aP))))
	if dT != 2 {
		goto ae
	}
af:
	if !guarded && m.MemSize.Load() < uint64(_consts[115]) {
		panic(oob{})
	}
	p5 = *(*int64)(unsafe.Add(a, _consts[116]))
	nu = int32(*(*uint8)(unsafe.Add(a, uint64(aP))))
	if guarded && uint64(D+800) >= m.MaxMem || !guarded && uint64(D+800)|(m.MemSize.Load()-uint64(D+800+8)) >= 1<<48 {
		panic(oob{})
	}
	p6 = *(*int64)(unsafe.Add(a, uint64(D+800)))
	bG = m.G1
	if guarded && uint64(bG+12) >= m.MaxMem || !guarded && uint64(bG+12)|(m.MemSize.Load()-uint64(bG+12+4)) >= 1<<48 {
		panic(oob{})
	}
	bH = int64(*(*uint32)(unsafe.Add(a, uint64(bG+12))))
	if guarded && uint64(bH<<3+11969776) >= m.MaxMem || !guarded && uint64(bH<<3+11969776)|(m.MemSize.Load()-uint64(bH<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	p7 = *(*int64)(unsafe.Add(a, uint64(bH<<3+11969776)))
	aQ = p6 + p7 + 632
	if guarded && uint64(aQ) >= m.MaxMem || !guarded && uint64(aQ)|(m.MemSize.Load()-uint64(aQ+8)) >= 1<<48 {
		panic(oob{})
	}
	p8 = *(*int64)(unsafe.Add(a, uint64(aQ)))
	*(*int64)(unsafe.Add(a, uint64(aQ))) = p8 + 1
	if nu == 2 {
		goto a
	}
	bI = l0 + 941
	if !guarded && uint64(bI)|(m.MemSize.Load()-uint64(bI+1)) >= 1<<48 {
		panic(oob{})
	}
	nv = int32(*(*uint8)(unsafe.Add(a, uint64(bI))))
	if nv != 0 {
		goto a
	}
	nw = 1
	*(*uint8)(unsafe.Add(a, uint64(bI))) = uint8(nw)
	m.StepsLeft = b - 1
	nx = Fn15832(m, 2234792, 843636)
	a = m.M
	b = m.StepsLeft
	if nx != 0 {
		if guarded && uint64(l0+14) >= m.MaxMem || !guarded && uint64(l0+14)|(m.MemSize.Load()-uint64(l0+14+2)) >= 1<<48 {
			panic(oob{})
		}
		ny = int32(*(*uint16)(unsafe.Add(a, uint64(l0+14))))
		*(*int64)(unsafe.Add(a, uint64(f+24))) = 922884
		dB = 16
		*(*int32)(unsafe.Add(a, uint64(f+dB))) = ny
		*(*int64)(unsafe.Add(a, uint64(f)+8)) = l0 + 4
		*(*int64)(unsafe.Add(a, uint64(f))) = p5
		p9 = m.G0
		an = p9 - dB
		m.G0 = an
		if guarded && uint64(an) >= m.MaxMem || !guarded && uint64(an)|(m.MemSize.Load()-uint64(an+16)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(an)+8)) = f
		m.StepsLeft = b - 1
		Fn1424(m, 922901, f)
		a = m.M
		b = m.StepsLeft
		m.G0 = an + dB
	}
a:
	if !guarded && uint64(l0+680)|(m.MemSize.Load()-uint64(l0+680+8)) >= 1<<48 {
		panic(oob{})
	}
	no = *(*int64)(unsafe.Add(a, uint64(l0+680)))
	if no == 0 {
		goto ag
	}
	bv = no
ah:
	if guarded && uint64(bv) >= m.MaxMem || !guarded && uint64(bv)|(m.MemSize.Load()-uint64(bv+4)) >= 1<<48 {
		panic(oob{})
	}
	pZ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(bv))), base.Ui32(int32(1))))
	cZ = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if guarded && uint64(cZ+800) >= m.MaxMem || !guarded && uint64(cZ+800)|(m.MemSize.Load()-uint64(cZ+800+8)) >= 1<<48 {
		panic(oob{})
	}
	rX = *(*int64)(unsafe.Add(a, uint64(cZ+800)))
	c0 = m.G1
	if guarded && uint64(c0+12) >= m.MaxMem || !guarded && uint64(c0+12)|(m.MemSize.Load()-uint64(c0+12+4)) >= 1<<48 {
		panic(oob{})
	}
	c1 = int64(*(*uint32)(unsafe.Add(a, uint64(c0+12))))
	if guarded && uint64(c1<<3+11969776) >= m.MaxMem || !guarded && uint64(c1<<3+11969776)|(m.MemSize.Load()-uint64(c1<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	rY = *(*int64)(unsafe.Add(a, uint64(c1<<3+11969776)))
	bw = rX + rY + 192
	if guarded && uint64(bw) >= m.MaxMem || !guarded && uint64(bw)|(m.MemSize.Load()-uint64(bw+8)) >= 1<<48 {
		panic(oob{})
	}
	rZ = *(*int64)(unsafe.Add(a, uint64(bw)))
	*(*int64)(unsafe.Add(a, uint64(bw))) = rZ + 1
d:
	m.G0 = f + 176
	m.StepsLeft = b
	return 0
w:
	if !guarded && uint64(l0+560)|(m.MemSize.Load()-uint64(l0+560+4)) >= 1<<48 {
		panic(oob{})
	}
	nz = *(*int32)(unsafe.Add(a, uint64(l0+560)))
	if !guarded && uint64(l0+564)|(m.MemSize.Load()-uint64(l0+564+4)) >= 1<<48 {
		panic(oob{})
	}
	nA = *(*int32)(unsafe.Add(a, uint64(l0+564)))
	if uint32(nA) < uint32(nz) {
		goto ai
	}
	fC = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[116]) {
		panic(oob{})
	}
	qd = *(*int64)(unsafe.Add(a, _consts[117]))
	m.StepsLeft = b - 1
	g = Fn3251(m, qd, 10272)
	a = m.M
	b = m.StepsLeft
	if g == fC {
		c = fC
		goto x
	}
	if guarded && uint64(g - -64) >= m.MaxMem || !guarded && uint64(g - -64)|(m.MemSize.Load()-uint64(g - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g - -64))) = 0
	dC = l0 + 96
	dW = *(*int32)(unsafe.Add(a, uint64(dC)))
	if dW != 0 {
		goto aj
	}
ak:
	bz = 0
al:
	if bz+1|bz < 0 {
		goto am
	}
an:
	if bz == 0 {
		goto ao
	}
	if guarded && uint64(g - -64) >= m.MaxMem || !guarded && uint64(g - -64)|(m.MemSize.Load()-uint64(g - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g - -64))) = l0
	nC = 65535
	if guarded && uint64(g+88) >= m.MaxMem || !guarded && uint64(g+88)|(m.MemSize.Load()-uint64(g+88+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(g+88))) = uint16(nC)
	aS = 0
	if !guarded && uint64(g+176)|(m.MemSize.Load()-uint64(g+176+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+176))) = aS
	dX = 0
	*(*int32)(unsafe.Add(a, uint64(g+96))) = dX
	if guarded && uint64(g+56) >= m.MaxMem || !guarded && uint64(g+56)|(m.MemSize.Load()-uint64(g+56+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+56))) = aS
	*(*int64)(unsafe.Add(a, uint64(g+160))) = 2249200
	*(*int64)(unsafe.Add(a, uint64(g+80))) = aS
	*(*int64)(unsafe.Add(a, uint64(g+168))) = aS
	*(*uint16)(unsafe.Add(a, uint64(g+114))) = uint16(dX)
	if !guarded && uint64(g+208)|(m.MemSize.Load()-uint64(g+208+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+208))) = aS
	H = 40
	if guarded && uint64(l0+H) >= m.MaxMem || !guarded && uint64(l0+H)|(m.MemSize.Load()-uint64(l0+H+8)) >= 1<<48 {
		panic(oob{})
	}
	qf = *(*int64)(unsafe.Add(a, uint64(l0+H)))
	if guarded && uint64(g+H) >= m.MaxMem || !guarded && uint64(g+H)|(m.MemSize.Load()-uint64(g+H+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+H))) = qf
	nD = 12
	if guarded && uint64(g+18) >= m.MaxMem || !guarded && uint64(g+18)|(m.MemSize.Load()-uint64(g+18+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(g+18))) = uint8(nD)
	fD = 48
	qg = *(*int64)(unsafe.Add(a, uint64(l0+fD)))
	*(*int64)(unsafe.Add(a, uint64(g+fD))) = qg
	I = 16
	if guarded && uint64(l0+I) >= m.MaxMem || !guarded && uint64(l0+I)|(m.MemSize.Load()-uint64(l0+I+2)) >= 1<<48 {
		panic(oob{})
	}
	nE = int32(*(*uint16)(unsafe.Add(a, uint64(l0+I))))
	if guarded && uint64(g+I) >= m.MaxMem || !guarded && uint64(g+I)|(m.MemSize.Load()-uint64(g+I+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(g+I))) = uint16(nE)
	c = g
x:
	if c == 0 {
		goto a
	}
	dY = 0
	if guarded && uint64(c+248) >= m.MaxMem || !guarded && uint64(c+248)|(m.MemSize.Load()-uint64(c+248+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c+248))) = dY
	if guarded && uint64(c+216) >= m.MaxMem || !guarded && uint64(c+216)|(m.MemSize.Load()-uint64(c+216+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+216))) = 923456
	*(*uint8)(unsafe.Add(a, uint64(c+234))) = uint8(dY)
	aT = c + 115
	if guarded && uint64(aT) >= m.MaxMem || !guarded && uint64(aT)|(m.MemSize.Load()-uint64(aT+1)) >= 1<<48 {
		panic(oob{})
	}
	nF = int32(*(*uint8)(unsafe.Add(a, uint64(aT))))
	nG = nF & 254
	*(*uint8)(unsafe.Add(a, uint64(aT))) = uint8(nG)
	dZ = 1
	m.StepsLeft = b - 1
	d0 = Fn8921(m)
	a = m.M
	b = m.StepsLeft
	if uint32(d0) <= uint32(dZ) {
		goto ap
	}
	d1 = d0
aq:
	*(*int32)(unsafe.Add(a, uint64(c+236))) = d1
	ab = 0
	*(*uint16)(unsafe.Add(a, uint64(f)+144)) = uint16(ab)
	nH = int32(*(*uint16)(unsafe.Add(a, _consts[118])))
	*(*uint16)(unsafe.Add(a, uint64(f)+150)) = uint16(nH)
	if !guarded && uint64(l0+1720)|(m.MemSize.Load()-uint64(l0+1720+2)) >= 1<<48 {
		panic(oob{})
	}
	nI = int32(*(*uint16)(unsafe.Add(a, uint64(l0+1720))))
	*(*uint16)(unsafe.Add(a, uint64(f)+148)) = uint16(nI)
	fE = l0 + 48
	qh = *(*int64)(unsafe.Add(a, uint64(fE)))
	m.StepsLeft = b - 1
	Fn13639(m, qh, l1, f+128, ab, f+152)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(c+92) >= m.MaxMem || !guarded && uint64(c+92)|(m.MemSize.Load()-uint64(c+92+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c+92))) = ab
	if guarded && uint64(l1+40) >= m.MaxMem || !guarded && uint64(l1+40)|(m.MemSize.Load()-uint64(l1+40+4)) >= 1<<48 {
		panic(oob{})
	}
	d2 = *(*int32)(unsafe.Add(a, uint64(l1+40)))
	*(*int32)(unsafe.Add(a, uint64(c+240))) = d2
	*(*int64)(unsafe.Add(a, uint64(c+224))) = 0
	if !guarded && uint64(c+252)|(m.MemSize.Load()-uint64(c+252+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c+252))) = ab
	if !guarded && uint64(c+260)|(m.MemSize.Load()-uint64(c+260+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c+260))) = ab
	nJ = int32(*(*uint16)(unsafe.Add(a, uint64(f)+150)))
	*(*uint16)(unsafe.Add(a, uint64(c+112))) = uint16(nJ)
	bN = c + 270
	if !guarded && uint64(bN)|(m.MemSize.Load()-uint64(bN+2)) >= 1<<48 {
		panic(oob{})
	}
	nK = int32(*(*uint16)(unsafe.Add(a, uint64(bN))))
	nL = nK & 64512
	*(*uint16)(unsafe.Add(a, uint64(bN))) = uint16(nL)
	*(*uint8)(unsafe.Add(a, uint64(c+269))) = uint8(ab)
	c6 = 1
	*(*int32)(unsafe.Add(a, uint64(c+264))) = d2 + c6
	nM = *(*int32)(unsafe.Add(a, uint64(f)+136))
	aH = int32(*(*uint16)(unsafe.Add(a, uint64(f)+144)))
	*(*int32)(unsafe.Add(a, uint64(c+116))) = nM & (ab - aH&c6)
	c7 = aH << (uint(c6) % 32) & 2
	d3 = c7 | aH&65533
	*(*uint16)(unsafe.Add(a, uint64(f)+144)) = uint16(d3)
	dD = c + 200
	nN = int32(*(*uint16)(unsafe.Add(a, uint64(dD))))
	c8 = 8
	d4 = nN&-7952 | ((aH<<5|int32(uint32(aH)>>(uint(c8)%32)))&527 | d3<<7&1280)
	*(*uint16)(unsafe.Add(a, uint64(dD))) = uint16(d4)
	bO = l1 + 192
	if !guarded && uint64(bO)|(m.MemSize.Load()-uint64(bO+8)) >= 1<<48 {
		panic(oob{})
	}
	bP = *(*int64)(unsafe.Add(a, uint64(bO)))
	fF = l1 + 170
	bQ = int64(*(*uint16)(unsafe.Add(a, uint64(fF))))
	if guarded && uint64(bP+bQ) >= m.MaxMem || !guarded && uint64(bP+bQ)|(m.MemSize.Load()-uint64(bP+bQ+2)) >= 1<<48 {
		panic(oob{})
	}
	nO = int32(*(*uint16)(unsafe.Add(a, uint64(bP+bQ))))
	if guarded && uint64(c+12) >= m.MaxMem || !guarded && uint64(c+12)|(m.MemSize.Load()-uint64(c+12+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(c+12))) = uint16(nO)
	bR = *(*int64)(unsafe.Add(a, uint64(bO)))
	bS = int64(*(*uint16)(unsafe.Add(a, uint64(fF))))
	if guarded && uint64(bR+bS+2) >= m.MaxMem || !guarded && uint64(bR+bS+2)|(m.MemSize.Load()-uint64(bR+bS+2+2)) >= 1<<48 {
		panic(oob{})
	}
	d5 = int32(*(*uint16)(unsafe.Add(a, uint64(bR+bS+2))))
	nP = d5<<(uint(c8)%32) | int32(uint32(d5)>>(uint(c8)%32))
	*(*uint16)(unsafe.Add(a, uint64(c+14))) = uint16(nP)
	d6 = *(*int32)(unsafe.Add(a, uint64(l0+484)))
	if d6 != 0 {
		c9 = d6
		goto y
	}
	d7 = 0
	bT = *(*int64)(unsafe.Add(a, uint64(fE)))
	if guarded && uint64(bT+1503) >= m.MaxMem || !guarded && uint64(bT+1503)|(m.MemSize.Load()-uint64(bT+1503+1)) >= 1<<48 {
		panic(oob{})
	}
	nQ = int32(*(*uint8)(unsafe.Add(a, uint64(bT+1503))))
	if nQ == d7 {
		c9 = d7
		goto y
	}
	nR = *(*int32)(unsafe.Add(a, uint64(l1+156)))
	c9 = nR
y:
	*(*int32)(unsafe.Add(a, uint64(c+204))) = c9
	qi = *(*int64)(unsafe.Add(a, uint64(l0+720)))
	nS = int32(uint32(base.I32_wrap_i64(qi))>>2)&8192 | d4&51199
	*(*uint16)(unsafe.Add(a, uint64(dD))) = uint16(nS)
	aU = 20
	if guarded && uint64(l0+aU) >= m.MaxMem || !guarded && uint64(l0+aU)|(m.MemSize.Load()-uint64(l0+aU+4)) >= 1<<48 {
		panic(oob{})
	}
	nT = *(*int32)(unsafe.Add(a, uint64(l0+aU)))
	*(*int32)(unsafe.Add(a, uint64(c+aU))) = nT
	qj = *(*int64)(unsafe.Add(a, _consts[119]))
	m.StepsLeft = b - 1
	d = m.T0[qj].(func(*base.Module, int64, int64, int64, int64, int32) int64)(m, l0, l1, f+40, c, ah)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto k
	}
	if c7 != 0 {
		goto ar
	}
	d8 = ah
as:
	if d8 != 0 {
		aJ = ah
		goto e
	}
	qk = *(*int64)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	m.T0[qk].(func(*base.Module, int64, int64, int64))(m, f+32, D, l1)
	a = m.M
	b = m.StepsLeft
	da = *(*int32)(unsafe.Add(a, uint64(f)+32))
	if c7 != 0 {
		goto at
	}
au:
	if ah != 0 {
		aJ = ah
		goto e
	}
	if guarded && uint64(D+1632) >= m.MaxMem || !guarded && uint64(D+1632)|(m.MemSize.Load()-uint64(D+1632+4)) >= 1<<48 {
		panic(oob{})
	}
	d9 = *(*int32)(unsafe.Add(a, uint64(D+1632)))
	if dU != 0 {
		goto av
	}
	nX = *(*int32)(unsafe.Add(a, uint64(l0+944)))
	if d9>>2 <= d9-nX {
		goto aw
	}
	if d == 0 {
		goto ax
	}
	bV = *(*int64)(unsafe.Add(a, uint64(c+160)))
	if guarded && uint64(bV) >= m.MaxMem || !guarded && uint64(bV)|(m.MemSize.Load()-uint64(bV+2)) >= 1<<48 {
		panic(oob{})
	}
	nY = int32(*(*uint16)(unsafe.Add(a, uint64(bV))))
	if nY != 2 {
		goto l
	}
	if guarded && uint64(c+4) >= m.MaxMem || !guarded && uint64(c+4)|(m.MemSize.Load()-uint64(c+4+4)) >= 1<<48 {
		panic(oob{})
	}
	nZ = *(*int32)(unsafe.Add(a, uint64(c+4)))
	if !guarded && m.MemSize.Load() < uint64(_consts[121]) {
		panic(oob{})
	}
	bW = *(*int64)(unsafe.Add(a, _consts[122]))
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+4)) >= 1<<48 {
		panic(oob{})
	}
	aI = *(*int32)(unsafe.Add(a, uint64(c)))
	aV = *(*int64)(unsafe.Add(a, uint64(c+48)))
	if guarded && uint64(aV+712) >= m.MaxMem || !guarded && uint64(aV+712)|(m.MemSize.Load()-uint64(aV+712+4)) >= 1<<48 {
		panic(oob{})
	}
	bA = *(*int32)(unsafe.Add(a, uint64(aV+712)))
	bB = *(*int32)(unsafe.Add(a, _consts[123]))
	if guarded && uint64(bW+base.I64_extend_i32_u(int32(uint32((aI^bA)*1640531527)>>(uint(32-bB)%32)))<<3) >= m.MaxMem || !guarded && uint64(bW+base.I64_extend_i32_u(int32(uint32((aI^bA)*1640531527)>>(uint(32-bB)%32)))<<3)|(m.MemSize.Load()-uint64(bW+base.I64_extend_i32_u(int32(uint32((aI^bA)*1640531527)>>(uint(32-bB)%32)))<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	fG = *(*int64)(unsafe.Add(a, uint64(bW+base.I64_extend_i32_u(int32(uint32((aI^bA)*1640531527)>>(uint(32-bB)%32)))<<3)))
	if fG == 0 {
		goto l
	}
	e = fG
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(e+32) >= m.MaxMem || !guarded && uint64(e+32)|(m.MemSize.Load()-uint64(e+32+2)) >= 1<<48 {
		panic(oob{})
	}
	n0 = int32(*(*uint16)(unsafe.Add(a, uint64(e+32))))
	if n0 != 2 {
		goto c
	}
	if guarded && uint64(e+16) >= m.MaxMem || !guarded && uint64(e+16)|(m.MemSize.Load()-uint64(e+16+4)) >= 1<<48 {
		panic(oob{})
	}
	n1 = *(*int32)(unsafe.Add(a, uint64(e+16)))
	if n1 != nZ {
		goto c
	}
	n2 = *(*int32)(unsafe.Add(a, uint64(e+20)))
	if n2 != 0 {
		goto c
	}
	if !guarded && uint64(e+52)|(m.MemSize.Load()-uint64(e+52+2)) >= 1<<48 {
		panic(oob{})
	}
	n3 = int32(*(*uint16)(unsafe.Add(a, uint64(e+52))))
	if n3 != 2 {
		goto c
	}
	n4 = *(*int32)(unsafe.Add(a, uint64(e+36)))
	if n4 != aI {
		goto c
	}
	n5 = *(*int32)(unsafe.Add(a, uint64(e+40)))
	if n5 != 0 {
		goto c
	}
	if guarded && uint64(e+8) >= m.MaxMem || !guarded && uint64(e+8)|(m.MemSize.Load()-uint64(e+8+8)) >= 1<<48 {
		panic(oob{})
	}
	ql = *(*int64)(unsafe.Add(a, uint64(e+8)))
	if ql == aV {
		goto az
	}
c:
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	fH = *(*int64)(unsafe.Add(a, uint64(e)))
	if fH != 0 {
		e = fH
		goto ay
	}
l:
	ec = 0
aA:
	ed = ec
aB:
	if ed == 0 {
		goto aC
	}
	aJ = da
e:
	J = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	b3 = *(*int64)(unsafe.Add(a, uint64(l1+192)))
	b4 = int64(*(*uint16)(unsafe.Add(a, uint64(l1+170))))
	if guarded && uint64(b3+b4+12) >= m.MaxMem || !guarded && uint64(b3+b4+12)|(m.MemSize.Load()-uint64(b3+b4+12+2)) >= 1<<48 {
		panic(oob{})
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint64(b3+b4+12))))
	switch (aK<<2 | int32(uint32(aK)>>14)) & 7 {
	case 0, 3:
		goto z
	default:
	}
	if guarded && uint64(J+1484) >= m.MaxMem || !guarded && uint64(J+1484)|(m.MemSize.Load()-uint64(J+1484+1)) >= 1<<48 {
		panic(oob{})
	}
	oc = int32(*(*uint8)(unsafe.Add(a, uint64(J+1484))))
	if uint32(oc) <= 2 {
		goto aD
	}
aE:
	oe = 1
	*(*uint8)(unsafe.Add(a, uint64(c+269))) = uint8(oe)
	fI = c + 200
	of = int32(*(*uint16)(unsafe.Add(a, uint64(fI))))
	og = of | 2048
	*(*uint16)(unsafe.Add(a, uint64(fI))) = uint16(og)
	fJ = c + 270
	oh = int32(*(*uint16)(unsafe.Add(a, uint64(fJ))))
	oi = int32(*(*uint8)(unsafe.Add(a, uint64(l1+55))))
	oj = oh&65523 | oi<<2&12
	*(*uint16)(unsafe.Add(a, uint64(fJ))) = uint16(oj)
m:
	*(*int32)(unsafe.Add(a, uint64(c+244))) = aJ
	ox = int32(*(*uint8)(unsafe.Add(a, uint64(l1+55))))
	*(*uint8)(unsafe.Add(a, uint64(c+268))) = uint8(ox)
	qw = m.G0
	a1 = 16
	K = qw - a1
	m.G0 = K
	qx = int64(*(*uint8)(unsafe.Add(a, uint64(l0+1382))))
	qy = int64(*(*int32)(unsafe.Add(a, uint64(l0+212))))
	if guarded && uint64(d+a1) >= m.MaxMem || !guarded && uint64(d+a1)|(m.MemSize.Load()-uint64(d+a1+8)) >= 1<<48 {
		panic(oob{})
	}
	b9 = *(*int64)(unsafe.Add(a, uint64(d+a1)))
	if guarded && uint64(b9&-4+28) >= m.MaxMem || !guarded && uint64(b9&-4+28)|(m.MemSize.Load()-uint64(b9&-4+28+4)) >= 1<<48 {
		panic(oob{})
	}
	ej = *(*int32)(unsafe.Add(a, uint64(b9&-4+28)))
	if ej == 0 {
		goto aF
	}
	dg = ej
aG:
	dh = int32(*(*uint16)(unsafe.Add(a, uint64(l0+1720))))
	ek = *(*int32)(unsafe.Add(a, uint64(l0+1652)))
	if ek == 0 {
		goto aH
	}
	aL = ek
aI:
	cc = c + 100
	*(*int32)(unsafe.Add(a, uint64(cc))) = aL
	bC = base.I32_wrap_i64(int64(uint64(qx*qy) >> 8))
	if uint32(aL-1) < uint32(bC) {
		goto aJ
	}
	el = bC
aK:
	oA = int32(*(*uint8)(unsafe.Add(a, uint64(l0+211))))
	if oA&2 != 0 {
		goto aL
	}
	em = aL
aM:
	*(*int32)(unsafe.Add(a, uint64(cc))) = em
	oB = 0
	if guarded && uint64(K) >= m.MaxMem || !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(K)+15)) = uint8(oB)
	dE = c + 200
	en = int32(*(*uint16)(unsafe.Add(a, uint64(dE))))
	eo = 88
	if uint32(dg) <= uint32(eo) {
		goto aN
	}
	di = dg
aO:
	ep = di & 65535
	if uint32(dh) < uint32(ep) {
		goto aP
	}
	eq = ep
aQ:
	if dh != 0 {
		goto aR
	}
	er = di
aS:
	dj = en<<23>>31&-12 + er&65535
	fO = K + 15
	cd = *(*int64)(unsafe.Add(a, uint64(d+16)))
	if guarded && uint64(cd&-4+52) >= m.MaxMem || !guarded && uint64(cd&-4+52)|(m.MemSize.Load()-uint64(cd&-4+52+4)) >= 1<<48 {
		panic(oob{})
	}
	es = *(*int32)(unsafe.Add(a, uint64(cd&-4+52)))
	et = *(*int32)(unsafe.Add(a, uint64(cc)))
	if et != 0 {
		goto aT
	}
	ac = 1073725440
aU:
	eu = 0
	if eu < bC {
		goto aV
	}
	dk = eu
aW:
	if uint32(ac) < uint32(dk) {
		goto aX
	}
	aM = dk
aY:
	if uint32(dj) < uint32(aM) {
		goto aZ
	}
	ai = aM
a0:
	ev = 32767
	if uint32(ev) <= uint32(ai) {
		goto a1
	}
	ew = ai
a2:
	ce = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if guarded && uint64(ce+1585) >= m.MaxMem || !guarded && uint64(ce+1585)|(m.MemSize.Load()-uint64(ce+1585+1)) >= 1<<48 {
		panic(oob{})
	}
	oD = int32(*(*uint8)(unsafe.Add(a, uint64(ce+1585))))
	if oD != 0 {
		goto a3
	}
	dl = ai
a4:
	if es != 0 {
		goto a5
	}
	ex = dl
a6:
	*(*int32)(unsafe.Add(a, uint64(c+92))) = ex
	ey = 0
	*(*uint8)(unsafe.Add(a, uint64(fO))) = uint8(ey)
	if int32(uint32(en)>>10)&1 != 0 {
		goto a7
	}
	eG = ey
a8:
	eH = int32(65535) << (uint(eG) % 32)
	if uint32(eH) < uint32(ac) {
		goto a9
	}
	eI = ac
ba:
	*(*int32)(unsafe.Add(a, uint64(cc))) = eI
	oI = int32(*(*uint16)(unsafe.Add(a, uint64(dE))))
	oJ = int32(*(*uint8)(unsafe.Add(a, uint64(K)+15)))
	oK = oI&65295 | oJ<<4&240
	*(*uint16)(unsafe.Add(a, uint64(dE))) = uint16(oK)
	m.G0 = K + 16
	eJ = int32(*(*uint16)(unsafe.Add(a, uint64(l1+124))))
	if eJ != 0 {
		goto bb
	}
bc:
	if !guarded && uint64(l0+1860)|(m.MemSize.Load()-uint64(l0+1860+1)) >= 1<<48 {
		panic(oob{})
	}
	oM = int32(*(*uint8)(unsafe.Add(a, uint64(l0+1860))))
	eK = oM & 3
	if eK == 0 {
		goto A
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint64(l1+170))))
	dr = int32(*(*uint16)(unsafe.Add(a, uint64(l1+172))))
	a2 = *(*int64)(unsafe.Add(a, uint64(l1+192)))
	if guarded && uint64(a2+base.I64_extend_i32_u(aN)+12) >= m.MaxMem || !guarded && uint64(a2+base.I64_extend_i32_u(aN)+12)|(m.MemSize.Load()-uint64(a2+base.I64_extend_i32_u(aN)+12+2)) >= 1<<48 {
		panic(oob{})
	}
	oN = int32(*(*uint16)(unsafe.Add(a, uint64(a2+base.I64_extend_i32_u(aN)+12))))
	eL = 2
	eM = aN - dr + int32(uint32(oN)>>(uint(eL)%32))&60
	if eK != eL {
		goto bd
	}
	eN = int32(*(*uint16)(unsafe.Add(a, uint64(l1+174))))
	eO = dr - eN
	eP = eO + eM
	eQ = eO
	eR = eN
be:
	dF = base.I64_extend_i32_u(eP)
	m.StepsLeft = b - 1
	v = Fn3267(m, dF+32, 2080)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto A
	}
	if guarded && uint64(v+16) >= m.MaxMem || !guarded && uint64(v+16)|(m.MemSize.Load()-uint64(v+16+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(v+16))) = eQ
	aO = int32(*(*uint16)(unsafe.Add(a, uint64(l1+170))))
	oO = int32(*(*uint16)(unsafe.Add(a, uint64(l1+172))))
	if !guarded && uint64(v+20)|(m.MemSize.Load()-uint64(v+20+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(v+20))) = aO - oO
	cg = *(*int64)(unsafe.Add(a, uint64(l1+192)))
	if guarded && uint64(cg+base.I64_extend_i32_u(aO)+12) >= m.MaxMem || !guarded && uint64(cg+base.I64_extend_i32_u(aO)+12)|(m.MemSize.Load()-uint64(cg+base.I64_extend_i32_u(aO)+12+2)) >= 1<<48 {
		panic(oob{})
	}
	oP = int32(*(*uint16)(unsafe.Add(a, uint64(cg+base.I64_extend_i32_u(aO)+12))))
	if !guarded && uint64(v+24)|(m.MemSize.Load()-uint64(v+24+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(v+24))) = int32(uint32(oP)>>2) & 60
	if dF != 0 {
		goto bf
	}
bg:
	*(*int64)(unsafe.Add(a, uint64(c+176))) = v
A:
	qA = m.G0
	fS = 48
	h = qA - fS
	m.G0 = h
	oQ = *(*int32)(unsafe.Add(a, uint64(l1+44)))
	oR = *(*int32)(unsafe.Add(a, uint64(l1+40)))
	fT = l0 + fS
	ch = *(*int64)(unsafe.Add(a, uint64(fT)))
	if guarded && uint64(ch+1636) >= m.MaxMem || !guarded && uint64(ch+1636)|(m.MemSize.Load()-uint64(ch+1636+4)) >= 1<<48 {
		panic(oob{})
	}
	oS = *(*int32)(unsafe.Add(a, uint64(ch+1636)))
	qB = *(*int64)(unsafe.Add(a, _consts[124]))
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h)+16)) = qB
	qC = *(*int64)(unsafe.Add(a, _consts[125]))
	*(*int64)(unsafe.Add(a, uint64(h)+8)) = qC
	qD = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint64(h))) = qD
	E = f + 152
	oT = int32(*(*uint8)(unsafe.Add(a, uint64(f+168))))
	if oT != 0 {
		goto B
	}
	eS = m.G2
	m.G2 = 0
	ci = *(*int64)(unsafe.Add(a, uint64(fT)))
	if guarded && uint64(ci+800) >= m.MaxMem || !guarded && uint64(ci+800)|(m.MemSize.Load()-uint64(ci+800+8)) >= 1<<48 {
		panic(oob{})
	}
	qE = *(*int64)(unsafe.Add(a, uint64(ci+800)))
	cj = m.G1
	if guarded && uint64(cj+12) >= m.MaxMem || !guarded && uint64(cj+12)|(m.MemSize.Load()-uint64(cj+12+4)) >= 1<<48 {
		panic(oob{})
	}
	ck = int64(*(*uint32)(unsafe.Add(a, uint64(cj+12))))
	if guarded && uint64(ck<<3+11969776) >= m.MaxMem || !guarded && uint64(ck<<3+11969776)|(m.MemSize.Load()-uint64(ck<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	qF = *(*int64)(unsafe.Add(a, uint64(ck<<3+11969776)))
	a3 = qE + qF + 744
	if guarded && uint64(a3) >= m.MaxMem || !guarded && uint64(a3)|(m.MemSize.Load()-uint64(a3+8)) >= 1<<48 {
		panic(oob{})
	}
	qG = *(*int64)(unsafe.Add(a, uint64(a3)))
	*(*int64)(unsafe.Add(a, uint64(a3))) = qG + 1
	if eS != 1 {
		goto C
	}
	cl = m.G3
	if guarded && uint64(cl) >= m.MaxMem || !guarded && uint64(cl)|(m.MemSize.Load()-uint64(cl+4)) >= 1<<48 {
		panic(oob{})
	}
	oU = *(*int32)(unsafe.Add(a, uint64(cl)))
	if oU == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn163(m)
	a = m.M
	b = m.StepsLeft
B:
	if oS&2 == 0 {
		goto f
	}
	if oR+1 == oQ {
		goto bh
	}
bi:
	eT = *(*int32)(unsafe.Add(a, uint64(l0+992)))
	if eT == 0 {
		goto f
	}
	oW = *(*int32)(unsafe.Add(a, uint64(l0+988)))
	if oW < eT {
		goto g
	}
	cm = l0 + 984
	m.StepsLeft = b - 1
	Fn1364(m, cm)
	a = m.M
	b = m.StepsLeft
	z = *(*int64)(unsafe.Add(a, uint64(l0+968)))
	if z != 0 {
		goto bj
	}
bk:
	cn = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if guarded && uint64(cn+800) >= m.MaxMem || !guarded && uint64(cn+800)|(m.MemSize.Load()-uint64(cn+800+8)) >= 1<<48 {
		panic(oob{})
	}
	qJ = *(*int64)(unsafe.Add(a, uint64(cn+800)))
	co = m.G1
	if guarded && uint64(co+12) >= m.MaxMem || !guarded && uint64(co+12)|(m.MemSize.Load()-uint64(co+12+4)) >= 1<<48 {
		panic(oob{})
	}
	cp = int64(*(*uint32)(unsafe.Add(a, uint64(co+12))))
	if guarded && uint64(cp<<3+11969776) >= m.MaxMem || !guarded && uint64(cp<<3+11969776)|(m.MemSize.Load()-uint64(cp<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	qK = *(*int64)(unsafe.Add(a, uint64(cp<<3+11969776)))
	a4 = qJ + qK + 736
	if guarded && uint64(a4) >= m.MaxMem || !guarded && uint64(a4)|(m.MemSize.Load()-uint64(a4+8)) >= 1<<48 {
		panic(oob{})
	}
	qL = *(*int64)(unsafe.Add(a, uint64(a4)))
	*(*int64)(unsafe.Add(a, uint64(a4))) = qL + 1
	qM = 0
	oX = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(cm)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[127]) {
		panic(oob{})
	}
	oY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if oY != 0 {
		goto bl
	}
f:
	oZ = 255
	*(*uint8)(unsafe.Add(a, uint64(f+168))) = uint8(oZ)
bm:
	u = 0
bn:
	m.G0 = h + 48
	if u != 0 {
		goto bo
	}
	ft = 0
	*(*uint8)(unsafe.Add(a, uint64(c+232))) = uint8(ft)
	rL = m.G0
	ag = rL - 16
	m.G0 = ag
	if guarded && uint64(ag) >= m.MaxMem || !guarded && uint64(ag)|(m.MemSize.Load()-uint64(ag+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ag)+15)) = uint8(ft)
	m.StepsLeft = b - 1
	fu = Fn13542(m, c, 0, ag+15)
	a = m.M
	b = m.StepsLeft
	if fu != 0 {
		goto bp
	}
bq:
	m.G0 = ag + 16
	if fu == 0 {
		goto br
	}
	rW = *(*int64)(unsafe.Add(a, _consts[128]))
	m.StepsLeft = b - 1
	pY = m.T0[rW].(func(*base.Module, int64, int64, int64, int64, int64, int32, int64) int32)(m, l0, d, f+40, c, f+152, 0, l1)
	a = m.M
	b = m.StepsLeft
n:
	nn = c + 96
	fA = 1
	fB = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(nn))), base.Ui32(fA)))
	if fB != fA {
		goto bs
	}
	m.StepsLeft = b - 1
	Fn13569(m, c)
	a = m.M
	b = m.StepsLeft
	goto d
ae:
	if !guarded && uint64(l0+944)|(m.MemSize.Load()-uint64(l0+944+4)) >= 1<<48 {
		panic(oob{})
	}
	ns = *(*int32)(unsafe.Add(a, uint64(l0+944)))
	nt = *(*int32)(unsafe.Add(a, uint64(l0+564)))
	if uint32(ns) <= uint32(nt) {
		dU = dT
		goto w
	}
	goto af
ai:
	dV = m.G2
	m.G2 = 0
	bJ = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if guarded && uint64(bJ+800) >= m.MaxMem || !guarded && uint64(bJ+800)|(m.MemSize.Load()-uint64(bJ+800+8)) >= 1<<48 {
		panic(oob{})
	}
	qa = *(*int64)(unsafe.Add(a, uint64(bJ+800)))
	bK = m.G1
	if guarded && uint64(bK+12) >= m.MaxMem || !guarded && uint64(bK+12)|(m.MemSize.Load()-uint64(bK+12+4)) >= 1<<48 {
		panic(oob{})
	}
	bL = int64(*(*uint32)(unsafe.Add(a, uint64(bK+12))))
	if guarded && uint64(bL<<3+11969776) >= m.MaxMem || !guarded && uint64(bL<<3+11969776)|(m.MemSize.Load()-uint64(bL<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	qb = *(*int64)(unsafe.Add(a, uint64(bL<<3+11969776)))
	aR = qa + qb + 184
	if guarded && uint64(aR) >= m.MaxMem || !guarded && uint64(aR)|(m.MemSize.Load()-uint64(aR+8)) >= 1<<48 {
		panic(oob{})
	}
	qc = *(*int64)(unsafe.Add(a, uint64(aR)))
	*(*int64)(unsafe.Add(a, uint64(aR))) = qc + 1
	if dV != 1 {
		goto bt
	}
	bM = m.G3
	if guarded && uint64(bM) >= m.MaxMem || !guarded && uint64(bM)|(m.MemSize.Load()-uint64(bM+4)) >= 1<<48 {
		panic(oob{})
	}
	nB = *(*int32)(unsafe.Add(a, uint64(bM)))
	if nB != 0 {
		m.StepsLeft = b - 1
		Fn163(m)
		a = m.M
		b = m.StepsLeft
		goto a
	}
bt:
	m.G2 = dV
	goto a
aj:
	aG = dW
bu:
	nq++
	if nq&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint64(dC))), base.Ui32(aG), base.Ui32(aG+1)))
	if c5 == aG {
		bz = aG
		goto al
	}
	if c5 != 0 {
		aG = c5
		goto bu
	}
	goto ak
am:
	m.StepsLeft = b - 1
	Fn8312(m, dC, 0)
	a = m.M
	b = m.StepsLeft
	goto an
ao:
	qe = *(*int64)(unsafe.Add(a, _consts[117]))
	m.StepsLeft = b - 1
	Fn3274(m, qe, g)
	a = m.M
	b = m.StepsLeft
	c = 0
	goto x
ap:
	d1 = dZ
	goto aq
k:
	m.StepsLeft = b - 1
	Fn13569(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
h:
	fN = c + 200
	ov = int32(*(*uint16)(unsafe.Add(a, uint64(fN))))
	ow = ov | 2048
	*(*uint16)(unsafe.Add(a, uint64(fN))) = uint16(ow)
	goto m
aC:
	if d == 0 {
		goto o
	}
	aX = d - -64
	ef = 1
	if guarded && uint64(aX) >= m.MaxMem || !guarded && uint64(aX)|(m.MemSize.Load()-uint64(aX+4)) >= 1<<48 {
		panic(oob{})
	}
	oo = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(aX))), base.Ui32(ef)))
	eg = oo - ef
	if 0 <= eg {
		goto o
	}
	m.StepsLeft = b - 1
	op = Fn8317(m, aX, eg)
	a = m.M
	b = m.StepsLeft
	if op == 0 {
		goto o
	}
	if guarded && uint64(d+56) >= m.MaxMem || !guarded && uint64(d+56)|(m.MemSize.Load()-uint64(d+56+2)) >= 1<<48 {
		panic(oob{})
	}
	dc = int32(*(*uint16)(unsafe.Add(a, uint64(d+56))))
	if dc&128 == 0 {
		df = dc
		goto D
	}
	if !guarded && uint64(d+136)|(m.MemSize.Load()-uint64(d+136+4)) >= 1<<48 {
		panic(oob{})
	}
	oq = *(*int32)(unsafe.Add(a, uint64(d+136)))
	if oq != 0 {
		df = dc
		goto D
	}
	fK = 0
	b8 = d + 216
	if !guarded && uint64(b8)|(m.MemSize.Load()-uint64(b8+8)) >= 1<<48 {
		panic(oob{})
	}
	qp = *(*int64)(unsafe.Add(a, uint64(b8)))
	if qp == fK {
		goto E
	}
	qq = *(*int64)(unsafe.Add(a, _consts[5]))
	if !guarded && uint64(d+224)|(m.MemSize.Load()-uint64(d+224+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+224))) = qq
	fL = fK
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qr = int64(*(*uint16)(unsafe.Add(a, _consts[41])))
	ao = qr & (int64(-1) << (uint(fL) % 64))
	if ao == 0 {
		goto E
	}
	or = base.B2i32(ao&255 == 0)
	if ao&255 == 0 {
		goto bw
	}
	ap = ao
bx:
	os = base.B2i32(ap&15 == 0)
	if ap&15 == 0 {
		goto by
	}
	aq = ap
bz:
	ot = base.B2i32(aq&3 == 0)
	if aq&3 == 0 {
		goto bA
	}
	fM = aq
bB:
	if ao&255 == 0 {
		goto bC
	}
	dd = 0
bD:
	if ap&15 == 0 {
		goto bE
	}
	de = dd
bF:
	if aq&3 == 0 {
		goto bG
	}
	eh = de
bH:
	ei = base.I32_wrap_i64(fM)&1 | eh ^ 1
	aY = base.I64_extend_i32_u(ei)
	if guarded && uint64(aY<<3+11969776) >= m.MaxMem || !guarded && uint64(aY<<3+11969776)|(m.MemSize.Load()-uint64(aY<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	qs = *(*int64)(unsafe.Add(a, uint64(aY<<3+11969776)))
	qt = *(*int64)(unsafe.Add(a, uint64(b8)))
	aZ = qs + qt
	if guarded && uint64(aZ+16) >= m.MaxMem || !guarded && uint64(aZ+16)|(m.MemSize.Load()-uint64(aZ+16+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aZ+16))) = 0
	a0 = aZ + 8
	if guarded && uint64(a0) >= m.MaxMem || !guarded && uint64(a0)|(m.MemSize.Load()-uint64(a0+8)) >= 1<<48 {
		panic(oob{})
	}
	qu = *(*int64)(unsafe.Add(a, uint64(a0)))
	*(*int64)(unsafe.Add(a, uint64(a0))) = 0
	m.StepsLeft = b - 1
	Fn11898(m, qu)
	a = m.M
	b = m.StepsLeft
	if uint32(ei) < 15 {
		fL = aY + 1
		goto bv
	}
E:
	ou = int32(*(*uint16)(unsafe.Add(a, uint64(d+56))))
	df = ou
D:
	if df&8 == 0 {
		goto bI
	}
bJ:
	m.StepsLeft = b - 1
	Fn1591(m, d+80, 5914)
	a = m.M
	b = m.StepsLeft
o:
	goto k
ar:
	d8 = 0
	goto as
at:
	if guarded && uint64(d+16) >= m.MaxMem || !guarded && uint64(d+16)|(m.MemSize.Load()-uint64(d+16+8)) >= 1<<48 {
		panic(oob{})
	}
	bU = *(*int64)(unsafe.Add(a, uint64(d+16)))
	if guarded && uint64(bU&-4+44) >= m.MaxMem || !guarded && uint64(bU&-4+44)|(m.MemSize.Load()-uint64(bU&-4+44+1)) >= 1<<48 {
		panic(oob{})
	}
	nU = int32(*(*uint8)(unsafe.Add(a, uint64(bU&-4+44))))
	nV = *(*int32)(unsafe.Add(a, uint64(f)+36))
	*(*int32)(unsafe.Add(a, uint64(c+248))) = nV
	nW = int32(uint32(nU)>>4) & 1
	*(*uint8)(unsafe.Add(a, uint64(c+234))) = uint8(nW)
	goto au
av:
	aJ = da
	goto e
aw:
	aJ = da
	goto e
ax:
	ed = 0
	goto aB
az:
	if !guarded && uint64(e+56)|(m.MemSize.Load()-uint64(e+56+8)) >= 1<<48 {
		panic(oob{})
	}
	qm = *(*int64)(unsafe.Add(a, uint64(e+56)))
	qn = *(*int64)(unsafe.Add(a, _consts[5]))
	if qm-qn+360000 < 0 {
		goto bK
	}
bL:
	if !guarded && uint64(e+68)|(m.MemSize.Load()-uint64(e+68+4)) >= 1<<48 {
		panic(oob{})
	}
	ob = *(*int32)(unsafe.Add(a, uint64(e+68)))
	if ob != 0 {
		ec = 1
		goto aA
	}
	goto l
bK:
	qo = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint64(e+56))) = qo
	aW = 16
	F = d + aW
	if guarded && uint64(F) >= m.MaxMem || !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+8)) >= 1<<48 {
		panic(oob{})
	}
	bX = *(*int64)(unsafe.Add(a, uint64(F)))
	j = -4
	if guarded && uint64(bX&j) >= m.MaxMem || !guarded && uint64(bX&j)|(m.MemSize.Load()-uint64(bX&j+4)) >= 1<<48 {
		panic(oob{})
	}
	ea = *(*int32)(unsafe.Add(a, uint64(bX&j)))
	if guarded && uint64(e - -64) >= m.MaxMem || !guarded && uint64(e - -64)|(m.MemSize.Load()-uint64(e - -64 + 4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e - -64))) = int32(uint32(ea)>>4)&15 | int32(uint32(ea)>>5)&16
	bY = *(*int64)(unsafe.Add(a, uint64(F)))
	if guarded && uint64(bY&j+12) >= m.MaxMem || !guarded && uint64(bY&j+12)|(m.MemSize.Load()-uint64(bY&j+12+4)) >= 1<<48 {
		panic(oob{})
	}
	n6 = *(*int32)(unsafe.Add(a, uint64(bY&j+12)))
	eb = 1000
	if !guarded && uint64(e+68)|(m.MemSize.Load()-uint64(e+68+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e+68))) = n6 * eb
	bZ = *(*int64)(unsafe.Add(a, uint64(F)))
	if guarded && uint64(bZ&j+aW) >= m.MaxMem || !guarded && uint64(bZ&j+aW)|(m.MemSize.Load()-uint64(bZ&j+aW+4)) >= 1<<48 {
		panic(oob{})
	}
	n7 = *(*int32)(unsafe.Add(a, uint64(bZ&j+aW)))
	if !guarded && uint64(e+72)|(m.MemSize.Load()-uint64(e+72+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e+72))) = n7 * eb
	b0 = *(*int64)(unsafe.Add(a, uint64(F)))
	if guarded && uint64(b0&j+20) >= m.MaxMem || !guarded && uint64(b0&j+20)|(m.MemSize.Load()-uint64(b0&j+20+4)) >= 1<<48 {
		panic(oob{})
	}
	n8 = *(*int32)(unsafe.Add(a, uint64(b0&j+20)))
	if !guarded && uint64(e+76)|(m.MemSize.Load()-uint64(e+76+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e+76))) = n8
	b1 = *(*int64)(unsafe.Add(a, uint64(F)))
	if guarded && uint64(b1&j+24) >= m.MaxMem || !guarded && uint64(b1&j+24)|(m.MemSize.Load()-uint64(b1&j+24+4)) >= 1<<48 {
		panic(oob{})
	}
	n9 = *(*int32)(unsafe.Add(a, uint64(b1&j+24)))
	if !guarded && uint64(e+80)|(m.MemSize.Load()-uint64(e+80+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e+80))) = n9
	b2 = *(*int64)(unsafe.Add(a, uint64(F)))
	if guarded && uint64(b2&j+32) >= m.MaxMem || !guarded && uint64(b2&j+32)|(m.MemSize.Load()-uint64(b2&j+32+4)) >= 1<<48 {
		panic(oob{})
	}
	oa = *(*int32)(unsafe.Add(a, uint64(b2&j+32)))
	if !guarded && uint64(e+84)|(m.MemSize.Load()-uint64(e+84+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e+84))) = oa
	goto bL
z:
	if uint32(aK) < 49152 {
		goto m
	}
	ok = int32(*(*uint8)(unsafe.Add(a, uint64(l1+55))))
	if guarded && uint64(d+16) >= m.MaxMem || !guarded && uint64(d+16)|(m.MemSize.Load()-uint64(d+16+8)) >= 1<<48 {
		panic(oob{})
	}
	b6 = *(*int64)(unsafe.Add(a, uint64(d+16)))
	if guarded && uint64(b6&-4+44) >= m.MaxMem || !guarded && uint64(b6&-4+44)|(m.MemSize.Load()-uint64(b6&-4+44+4)) >= 1<<48 {
		panic(oob{})
	}
	ol = *(*int32)(unsafe.Add(a, uint64(b6&-4+44)))
	db = ol & -2147483647
	if guarded && uint64(J+1484) >= m.MaxMem || !guarded && uint64(J+1484)|(m.MemSize.Load()-uint64(J+1484+1)) >= 1<<48 {
		panic(oob{})
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint64(J+1484))))
	om = base.B2i32(db|ee != 0)
	if aK&14 != 0 {
		goto F
	}
	if ok&3 == 0 {
		goto F
	}
	if om&aK&1 == 0 {
		goto G
	}
	goto h
aD:
	b5 = *(*int64)(unsafe.Add(a, uint64(l0+1128)))
	if guarded && uint64(b5+140) >= m.MaxMem || !guarded && uint64(b5+140)|(m.MemSize.Load()-uint64(b5+140+1)) >= 1<<48 {
		panic(oob{})
	}
	od = int32(*(*uint8)(unsafe.Add(a, uint64(b5+140))))
	if od&4 == 0 {
		goto z
	}
	goto aE
G:
	b7 = *(*int64)(unsafe.Add(a, uint64(l0+1128)))
	if guarded && uint64(b7+140) >= m.MaxMem || !guarded && uint64(b7+140)|(m.MemSize.Load()-uint64(b7+140+1)) >= 1<<48 {
		panic(oob{})
	}
	on = int32(*(*uint8)(unsafe.Add(a, uint64(b7+140))))
	if on&2 != 0 {
		goto h
	}
	if db < -2147483646 {
		goto h
	}
	goto m
F:
	if db|ee != 0 {
		goto h
	}
	goto G
bw:
	ap = int64(uint64(ao) >> 8)
	goto bx
by:
	aq = int64(uint64(ap) >> 4)
	goto bz
bA:
	fM = int64(uint64(aq) >> 2)
	goto bB
bC:
	dd = 8
	goto bD
bE:
	de = dd | 4
	goto bF
bG:
	eh = de | 2
	goto bH
bI:
	if guarded && uint64(d+8) >= m.MaxMem || !guarded && uint64(d+8)|(m.MemSize.Load()-uint64(d+8+8)) >= 1<<48 {
		panic(oob{})
	}
	qv = *(*int64)(unsafe.Add(a, uint64(d+8)))
	m.StepsLeft = b - 1
	Fn8448(m, qv+128, -1, 32)
	a = m.M
	b = m.StepsLeft
	goto bJ
aF:
	if guarded && uint64(d+8) >= m.MaxMem || !guarded && uint64(d+8)|(m.MemSize.Load()-uint64(d+8+8)) >= 1<<48 {
		panic(oob{})
	}
	ca = *(*int64)(unsafe.Add(a, uint64(d+8)))
	if guarded && uint64(ca+24) >= m.MaxMem || !guarded && uint64(ca+24)|(m.MemSize.Load()-uint64(ca+24+8)) >= 1<<48 {
		panic(oob{})
	}
	qz = *(*int64)(unsafe.Add(a, uint64(ca+24)))
	m.StepsLeft = b - 1
	oy = m.T0[qz].(func(*base.Module, int64) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	dg = oy
	goto aG
aH:
	cb = *(*int64)(unsafe.Add(a, uint64(d+16)))
	if guarded && uint64(cb&-4+8) >= m.MaxMem || !guarded && uint64(cb&-4+8)|(m.MemSize.Load()-uint64(cb&-4+8+4)) >= 1<<48 {
		panic(oob{})
	}
	oz = *(*int32)(unsafe.Add(a, uint64(cb&-4+8)))
	aL = oz
	goto aI
aJ:
	el = aL
	goto aK
aL:
	em = el
	goto aM
aN:
	di = eo
	goto aO
aP:
	eq = dh
	goto aQ
aR:
	er = eq
	goto aS
aT:
	ac = et
	goto aU
aV:
	dk = bC
	goto aW
aX:
	aM = ac
	goto aY
aZ:
	oC = base.I32_rem_u_s(aM, dj)
	ai = aM - oC
	goto a0
a1:
	ew = ev
	goto a2
a3:
	dl = ew
	goto a4
a5:
	fP = base.I64_extend_i32_u(es) * base.I64_extend_i32_u(dj)
	fQ = base.I64_extend_i32_u(dl)
	if uint64(fP) < uint64(fQ) {
		goto bM
	}
	fR = fQ
bN:
	ex = base.I32_wrap_i64(fR)
	goto a6
bM:
	fR = fP
	goto bN
a7:
	cf = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if guarded && uint64(cf+1012) >= m.MaxMem || !guarded && uint64(cf+1012)|(m.MemSize.Load()-uint64(cf+1012+4)) >= 1<<48 {
		panic(oob{})
	}
	ez = *(*int32)(unsafe.Add(a, uint64(cf+1012)))
	if uint32(ez) < uint32(ai) {
		goto bO
	}
	dm = ez
bP:
	eA = *(*int32)(unsafe.Add(a, _consts[129]))
	if uint32(eA) < uint32(dm) {
		goto bQ
	}
	bD = eA
bR:
	if bD != 0 {
		goto bS
	}
	dq = 0
bT:
	*(*uint8)(unsafe.Add(a, uint64(fO))) = uint8(dq)
	eG = dq & 255
	goto a8
bO:
	dm = ai
	goto bP
bQ:
	bD = dm
	goto bR
bS:
	if uint32(bD) < uint32(ac) {
		goto bU
	}
	aj = ac
bV:
	oE = base.B2i32(65535 < uint32(aj))
	if 65535 < uint32(aj) {
		goto bW
	}
	ak = aj << 16
bX:
	oF = base.B2i32(uint32(ak) < 16777216)
	if uint32(ak) < 16777216 {
		goto bY
	}
	al = ak
bZ:
	oG = base.B2i32(uint32(al) < 268435456)
	if uint32(al) < 268435456 {
		goto b0
	}
	am = al
b1:
	oH = base.B2i32(uint32(am) < 1073741824)
	if uint32(am) < 1073741824 {
		goto b2
	}
	eB = -1
b3:
	if 65535 < uint32(aj) {
		goto b4
	}
	dn = 16
b5:
	if uint32(ak) < 16777216 {
		goto b6
	}
	do = dn
b7:
	if uint32(al) < 268435456 {
		goto b8
	}
	eC = do
b9:
	if uint32(am) < 1073741824 {
		goto ca
	}
	eD = am
cb:
	dp = eB + eC + (eD^-1)>>31
	if dp <= 15 {
		goto cc
	}
	eE = dp
cd:
	if 28 < dp {
		goto ce
	}
	eF = eE - 15
cf:
	dq = eF
	goto bT
bU:
	aj = bD
	goto bV
bW:
	ak = aj
	goto bX
bY:
	al = ak << 8
	goto bZ
b0:
	am = al << 4
	goto b1
b2:
	eB = -3
	goto b3
b4:
	dn = 32
	goto b5
b6:
	do = dn - 8
	goto b7
b8:
	eC = do - 4
	goto b9
ca:
	eD = am << 2
	goto cb
cc:
	eE = 15
	goto cd
ce:
	eF = 14
	goto cf
a9:
	eI = eH
	goto ba
bb:
	oL = eJ - 1
	*(*uint16)(unsafe.Add(a, uint64(c+90))) = uint16(oL)
	goto bc
bd:
	eP = eM
	eQ = 0
	eR = dr
	goto be
bf:
	base.MemoryCopy64(m, v+28, a2+base.I64_extend_i32_u(eR), dF)
	goto bg
C:
	m.G2 = eS
	goto B
g:
	ds = 0
	cq = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if guarded && uint64(cq+1636) >= m.MaxMem || !guarded && uint64(cq+1636)|(m.MemSize.Load()-uint64(cq+1636+4)) >= 1<<48 {
		panic(oob{})
	}
	o3 = *(*int32)(unsafe.Add(a, uint64(cq+1636)))
	if o3&512 != 0 {
		bE = ds
		goto p
	}
	o4 = int32(*(*uint8)(unsafe.Add(a, uint64(l0+1858))))
	if o4&2 != 0 {
		bE = ds
		goto p
	}
	if d != 0 {
		goto cg
	}
ch:
	eX = int32(*(*int8)(unsafe.Add(a, uint64(f+168))))
	if eX == 0 {
		goto ci
	}
	if eX <= 0 {
		goto b
	}
	qY = *(*int64)(unsafe.Add(a, _consts[124]))
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h)+40)) = qY
	qZ = *(*int64)(unsafe.Add(a, _consts[125]))
	*(*int64)(unsafe.Add(a, uint64(h)+32)) = qZ
	q0 = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint64(h)+24)) = q0
	ik = *(*int64)(unsafe.Add(a, uint64(l0+1000)))
	if ik == 0 {
		goto cj
	}
	o = ik
ck:
	if guarded && uint64(o+32) >= m.MaxMem || !guarded && uint64(o+32)|(m.MemSize.Load()-uint64(o+32+4)) >= 1<<48 {
		panic(oob{})
	}
	o8 = *(*int32)(unsafe.Add(a, uint64(o+32)))
	if o8 <= 0 {
		goto i
	}
	cw = *(*int64)(unsafe.Add(a, uint64(c+160)))
	if guarded && uint64(cw) >= m.MaxMem || !guarded && uint64(cw)|(m.MemSize.Load()-uint64(cw+4)) >= 1<<48 {
		panic(oob{})
	}
	o9 = *(*int32)(unsafe.Add(a, uint64(cw)))
	if o9 != 2 {
		goto cl
	}
	q1 = *(*int64)(unsafe.Add(a, uint64(l1+192)))
	q2 = int64(*(*uint16)(unsafe.Add(a, uint64(l1+172))))
	l = q1 + q2
	ae = l + 12
	if ae&7 != 0 {
		goto cm
	}
	if guarded && uint64(ae) >= m.MaxMem || !guarded && uint64(ae)|(m.MemSize.Load()-uint64(ae+8)) >= 1<<48 {
		panic(oob{})
	}
	jD = *(*int64)(unsafe.Add(a, uint64(ae)))
	if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+8)) >= 1<<48 {
		panic(oob{})
	}
	jE = *(*int64)(unsafe.Add(a, uint64(o)))
	jF = *(*int64)(unsafe.Add(a, uint64(o+8)))
	jG = jF ^ 7237128888997146477
	jH = jE ^ 8317987319222330741 + jG
	S = 13
	jI = jH ^ base.I64_rotl(jG, S)
	T = 17
	jJ = jD ^ jF ^ 8387220255154660723
	jK = jJ + (jE ^ 7816392313619706465)
	jL = jI + jK
	jM = base.I64_rotl(jI, T) ^ jL
	U = 16
	jN = jK ^ base.I64_rotl(jJ, U)
	s = 32
	jO = jN + base.I64_rotl(jH, s)
	jP = jM + jO
	V = 21
	jQ = base.I64_rotl(jN, V) ^ jO
	jR = base.I64_rotl(jL, s) + jQ
	jS = base.I64_rotl(jQ, U) ^ jR
	jT = base.I64_rotl(jP, s) + jS
	jU = 576460752303423488
	jV = jT ^ base.I64_rotl(jS, V) ^ jU
	jW = base.I64_rotl(jM, S) ^ jP
	jX = jW + jR
	jY = jV + base.I64_rotl(jX, s)
	jZ = base.I64_rotl(jV, U) ^ jY
	j0 = base.I64_rotl(jW, T) ^ jX
	j1 = j0 + (jD ^ jT)
	j2 = jZ + base.I64_rotl(j1, s)
	j3 = base.I64_rotl(jZ, V) ^ j2
	j4 = base.I64_rotl(j0, S) ^ j1
	j5 = jY + j4
	j6 = j3 + base.I64_rotl(j5, s)
	j7 = base.I64_rotl(j3, U) ^ j6
	j8 = base.I64_rotl(j4, T) ^ j5
	j9 = j2 + j8
	ka = j7 + base.I64_rotl(j9, s)
	kb = base.I64_rotl(j8, S) ^ j9
	kc = kb + j6
	kd = base.I64_rotl(kb, T) ^ kc
	ke = ka ^ jU + kd
	kf = ke ^ base.I64_rotl(kd, S)
	kg = base.I64_rotl(j7, V) ^ ka
	kh = base.I64_rotl(kc, s) ^ 255 + kg
	ki = kf + kh
	kj = base.I64_rotl(kf, T) ^ ki
	kk = base.I64_rotl(kg, U) ^ kh
	kl = kk + base.I64_rotl(ke, s)
	km = kj + kl
	kn = base.I64_rotl(kj, S) ^ km
	ko = base.I64_rotl(kk, V) ^ kl
	kp = ko + base.I64_rotl(ki, s)
	kq = kn + kp
	kr = base.I64_rotl(kn, T) ^ kq
	ks = base.I64_rotl(ko, U) ^ kp
	kt = ks + base.I64_rotl(km, s)
	ku = kr + kt
	kv = base.I64_rotl(kr, S) ^ ku
	kw = base.I64_rotl(ks, V) ^ kt
	kx = kw + base.I64_rotl(kq, s)
	ky = kv + kx
	kz = base.I64_rotl(kv, T) ^ ky
	kA = base.I64_rotl(kw, U) ^ kx
	kB = kA + base.I64_rotl(ku, s)
	kC = base.I64_rotl(kz, S) ^ (kz + kB)
	kD = base.I64_rotl(kA, V) ^ kB
	kE = base.I64_rotl(ky, s) + kD
	kF = kE + kC
	kG = base.I64_rotl(kC, T) ^ base.I64_rotl(base.I64_rotl(kD, U)^kE, V) ^ base.I64_rotl(kF, s) ^ kF
cn:
	pb = 8
	*(*uint8)(unsafe.Add(a, uint64(h)+16)) = uint8(pb)
	*(*int64)(unsafe.Add(a, uint64(h))) = kG
	eY = 1
co:
	pc = int32(*(*uint8)(unsafe.Add(a, uint64(f+168))))
	if pc != 8 {
		goto q
	}
	if eY == 0 {
		goto q
	}
	if guarded {
		if uint64(E) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(h) >= m.MaxMem {
			panic(oob{})
		}
	}
	bb = E
	bc = h
	kH = 8
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(bb)|(m.MemSize.Load()-uint64(bb+1)) >= 1<<48 {
		panic(oob{})
	}
	pd = int32(*(*uint8)(unsafe.Add(a, uint64(bb))))
	if !guarded && uint64(bc)|(m.MemSize.Load()-uint64(bc+1)) >= 1<<48 {
		panic(oob{})
	}
	pe = int32(*(*uint8)(unsafe.Add(a, uint64(bc))))
	eZ = pd - pe
	if eZ != 0 {
		e0 = eZ
		goto cq
	}
	dL = 1
	kI = kH - dL
	if kI != 0 {
		bb = bb + dL
		bc = bc + dL
		kH = kI
		goto cp
	}
	e0 = 0
cq:
	if e0 != 0 {
		goto q
	}
	e5 = 0
cr:
	bE = e5
p:
	pn = 0
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(h)+24)) = uint8(pn)
	cE = 0
	cF = *(*int64)(unsafe.Add(a, uint64(l0+1136)))
	if guarded && uint64(cF+40) >= m.MaxMem || !guarded && uint64(cF+40)|(m.MemSize.Load()-uint64(cF+40+8)) >= 1<<48 {
		panic(oob{})
	}
	rn = *(*int64)(unsafe.Add(a, uint64(cF+40)))
	m.StepsLeft = b - 1
	i = m.T0[rn].(func(*base.Module, int64, int64, int64, int64, int64, int64, int64) int64)(m, l0, l1, c, cE, cE, h+24, cE)
	a = m.M
	b = m.StepsLeft
	if i != cE {
		goto cs
	}
	fi = m.G2
	m.G2 = 0
	cQ = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if guarded && uint64(cQ+800) >= m.MaxMem || !guarded && uint64(cQ+800)|(m.MemSize.Load()-uint64(cQ+800+8)) >= 1<<48 {
		panic(oob{})
	}
	rz = *(*int64)(unsafe.Add(a, uint64(cQ+800)))
	cR = m.G1
	if guarded && uint64(cR+12) >= m.MaxMem || !guarded && uint64(cR+12)|(m.MemSize.Load()-uint64(cR+12+4)) >= 1<<48 {
		panic(oob{})
	}
	cS = int64(*(*uint32)(unsafe.Add(a, uint64(cR+12))))
	if guarded && uint64(cS<<3+11969776) >= m.MaxMem || !guarded && uint64(cS<<3+11969776)|(m.MemSize.Load()-uint64(cS<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	rA = *(*int64)(unsafe.Add(a, uint64(cS<<3+11969776)))
	bm = rz + rA + 728
	if guarded && uint64(bm) >= m.MaxMem || !guarded && uint64(bm)|(m.MemSize.Load()-uint64(bm+8)) >= 1<<48 {
		panic(oob{})
	}
	rB = *(*int64)(unsafe.Add(a, uint64(bm)))
	*(*int64)(unsafe.Add(a, uint64(bm))) = rB + 1
	if fi != 1 {
		goto H
	}
	cT = m.G3
	if guarded && uint64(cT) >= m.MaxMem || !guarded && uint64(cT)|(m.MemSize.Load()-uint64(cT+4)) >= 1<<48 {
		panic(oob{})
	}
	pC = *(*int32)(unsafe.Add(a, uint64(cT)))
	if pC == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn163(m)
	a = m.M
	b = m.StepsLeft
b:
	rC = *(*int64)(unsafe.Add(a, uint64(h)))
	*(*int64)(unsafe.Add(a, uint64(E))) = rC
	rD = *(*int64)(unsafe.Add(a, uint64(h)+8))
	*(*int64)(unsafe.Add(a, uint64(E)+8)) = rD
	pD = int32(*(*uint8)(unsafe.Add(a, uint64(f+169))))
	*(*uint8)(unsafe.Add(a, uint64(h)+17)) = uint8(pD)
	rE = *(*int64)(unsafe.Add(a, uint64(h)+16))
	*(*int64)(unsafe.Add(a, uint64(E)+16)) = rE
	goto bm
ct:
	if guarded && uint64(z+104) >= m.MaxMem || !guarded && uint64(z+104)|(m.MemSize.Load()-uint64(z+104+8)) >= 1<<48 {
		panic(oob{})
	}
	qN = *(*int64)(unsafe.Add(a, uint64(z+104)))
	*(*int64)(unsafe.Add(a, uint64(l0+968))) = qN
	fU = l0 + 988
	o0 = *(*int32)(unsafe.Add(a, uint64(fU)))
	eU = 1
	*(*int32)(unsafe.Add(a, uint64(fU))) = o0 - eU
	qO = 0
	o1 = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(l0+984)), 65535, base.Ui32(eU)))
	if !guarded && m.MemSize.Load() < uint64(_consts[127]) {
		panic(oob{})
	}
	o2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if o2 != 0 {
		goto cu
	}
cv:
	a5 = z + 96
	eV = 1
	if guarded && uint64(a5) >= m.MaxMem || !guarded && uint64(a5)|(m.MemSize.Load()-uint64(a5+4)) >= 1<<48 {
		panic(oob{})
	}
	eW = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(a5))), base.Ui32(eV)))
	if eW != eV {
		goto cw
	}
	m.StepsLeft = b - 1
	Fn13569(m, z)
	a = m.M
	b = m.StepsLeft
	goto g
bh:
	oV = int32(*(*int8)(unsafe.Add(a, uint64(f+168))))
	if oV < 0 {
		goto f
	}
	goto bi
bj:
	qH = *(*int64)(unsafe.Add(a, _consts[5]))
	if guarded && uint64(z+136) >= m.MaxMem || !guarded && uint64(z+136)|(m.MemSize.Load()-uint64(z+136+8)) >= 1<<48 {
		panic(oob{})
	}
	qI = *(*int64)(unsafe.Add(a, uint64(z+136)))
	if 0 <= qH-qI {
		goto ct
	}
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn218(m, cm)
	a = m.M
	b = m.StepsLeft
	goto f
cu:
	m.StepsLeft = b - 1
	Fn218(m, cm)
	a = m.M
	b = m.StepsLeft
	goto cv
cw:
	if 0 < eW {
		goto g
	}
	m.StepsLeft = b - 1
	Fn8312(m, a5, 3)
	a = m.M
	b = m.StepsLeft
	goto g
cg:
	cr = *(*int64)(unsafe.Add(a, uint64(d+16)))
	if guarded && uint64(cr&-4 - -64) >= m.MaxMem || !guarded && uint64(cr&-4 - -64)|(m.MemSize.Load()-uint64(cr&-4 - -64 + 4)) >= 1<<48 {
		panic(oob{})
	}
	o5 = *(*int32)(unsafe.Add(a, uint64(cr&-4 - -64)))
	if o5 != 0 {
		bE = ds
		goto p
	}
	goto ch
ci:
	fV = *(*int64)(unsafe.Add(a, uint64(l0+1000)))
	if fV == 0 {
		goto cx
	}
	q = fV
cy:
	ct = *(*int64)(unsafe.Add(a, uint64(c+160)))
	if guarded && uint64(ct) >= m.MaxMem || !guarded && uint64(ct)|(m.MemSize.Load()-uint64(ct+4)) >= 1<<48 {
		panic(oob{})
	}
	o6 = *(*int32)(unsafe.Add(a, uint64(ct)))
	if o6 != 2 {
		goto b
	}
	qP = *(*int64)(unsafe.Add(a, uint64(l1+192)))
	qQ = int64(*(*uint16)(unsafe.Add(a, uint64(l1+172))))
	k = qP + qQ
	ad = k + 12
	if ad&7 != 0 {
		goto cz
	}
	if guarded && uint64(ad) >= m.MaxMem || !guarded && uint64(ad)|(m.MemSize.Load()-uint64(ad+8)) >= 1<<48 {
		panic(oob{})
	}
	hf = *(*int64)(unsafe.Add(a, uint64(ad)))
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+8)) >= 1<<48 {
		panic(oob{})
	}
	hg = *(*int64)(unsafe.Add(a, uint64(q)))
	if !guarded && uint64(q+8)|(m.MemSize.Load()-uint64(q+8+8)) >= 1<<48 {
		panic(oob{})
	}
	hh = *(*int64)(unsafe.Add(a, uint64(q+8)))
	hi = hh ^ 7237128888997146477
	hj = hg ^ 8317987319222330741 + hi
	N = 13
	hk = hj ^ base.I64_rotl(hi, N)
	O = 17
	hl = hf ^ hh ^ 8387220255154660723
	hm = hl + (hg ^ 7816392313619706465)
	hn = hk + hm
	ho = base.I64_rotl(hk, O) ^ hn
	P = 16
	hp = hm ^ base.I64_rotl(hl, P)
	r = 32
	hq = hp + base.I64_rotl(hj, r)
	hr = ho + hq
	Q = 21
	hs = base.I64_rotl(hp, Q) ^ hq
	ht = base.I64_rotl(hn, r) + hs
	hu = base.I64_rotl(hs, P) ^ ht
	hv = base.I64_rotl(hr, r) + hu
	hw = 576460752303423488
	hx = hv ^ base.I64_rotl(hu, Q) ^ hw
	hy = base.I64_rotl(ho, N) ^ hr
	hz = hy + ht
	hA = hx + base.I64_rotl(hz, r)
	hB = base.I64_rotl(hx, P) ^ hA
	hC = base.I64_rotl(hy, O) ^ hz
	hD = hC + (hf ^ hv)
	hE = hB + base.I64_rotl(hD, r)
	hF = base.I64_rotl(hB, Q) ^ hE
	hG = base.I64_rotl(hC, N) ^ hD
	hH = hA + hG
	hI = hF + base.I64_rotl(hH, r)
	hJ = base.I64_rotl(hF, P) ^ hI
	hK = base.I64_rotl(hG, O) ^ hH
	hL = hE + hK
	hM = hJ + base.I64_rotl(hL, r)
	hN = base.I64_rotl(hK, N) ^ hL
	hO = hN + hI
	hP = base.I64_rotl(hN, O) ^ hO
	hQ = hM ^ hw + hP
	hR = hQ ^ base.I64_rotl(hP, N)
	hS = base.I64_rotl(hJ, Q) ^ hM
	hT = base.I64_rotl(hO, r) ^ 255 + hS
	hU = hR + hT
	hV = base.I64_rotl(hR, O) ^ hU
	hW = base.I64_rotl(hS, P) ^ hT
	hX = hW + base.I64_rotl(hQ, r)
	hY = hV + hX
	hZ = base.I64_rotl(hV, N) ^ hY
	h0 = base.I64_rotl(hW, Q) ^ hX
	h1 = h0 + base.I64_rotl(hU, r)
	h2 = hZ + h1
	h3 = base.I64_rotl(hZ, O) ^ h2
	h4 = base.I64_rotl(h0, P) ^ h1
	h5 = h4 + base.I64_rotl(hY, r)
	h6 = h3 + h5
	h7 = base.I64_rotl(h3, N) ^ h6
	h8 = base.I64_rotl(h4, Q) ^ h5
	h9 = h8 + base.I64_rotl(h2, r)
	ia = h7 + h9
	ib = base.I64_rotl(h7, O) ^ ia
	ic = base.I64_rotl(h8, P) ^ h9
	id = ic + base.I64_rotl(h6, r)
	ie = base.I64_rotl(ib, N) ^ (ib + id)
	ig = base.I64_rotl(ic, Q) ^ id
	ih = base.I64_rotl(ia, r) + ig
	ii = ih + ie
	ij = base.I64_rotl(ie, O) ^ base.I64_rotl(base.I64_rotl(ig, P)^ih, Q) ^ base.I64_rotl(ii, r) ^ ii
cA:
	o7 = 8
	*(*uint8)(unsafe.Add(a, uint64(h)+16)) = uint8(o7)
	*(*int64)(unsafe.Add(a, uint64(h))) = ij
	goto b
cx:
	cs = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if guarded && uint64(cs+1648) >= m.MaxMem || !guarded && uint64(cs+1648)|(m.MemSize.Load()-uint64(cs+1648+8)) >= 1<<48 {
		panic(oob{})
	}
	fW = *(*int64)(unsafe.Add(a, uint64(cs+1648)))
	if fW == 0 {
		goto b
	}
	q = fW
	goto cy
cz:
	a6 = 8
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+8)) >= 1<<48 {
		panic(oob{})
	}
	fX = *(*int64)(unsafe.Add(a, uint64(q)))
	if !guarded && uint64(q+a6)|(m.MemSize.Load()-uint64(q+a6+8)) >= 1<<48 {
		panic(oob{})
	}
	fY = *(*int64)(unsafe.Add(a, uint64(q+a6)))
	if guarded {
		if uint64(ad) >= m.MaxMem {
			panic(oob{})
		}
	}
	dG = fY ^ 7237128888997146477
	a7 = ad
	fZ = fX ^ 8317987319222330741
	f0 = fY ^ 8387220255154660723
	f1 = fX ^ 7816392313619706465
	f2 = a6
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(a7)|(m.MemSize.Load()-uint64(a7+8)) >= 1<<48 {
		panic(oob{})
	}
	f3 = *(*int64)(unsafe.Add(a, uint64(a7)))
	f4 = f3 ^ f0
	f5 = f4 + f1
	f6 = 13
	f7 = dG + fZ
	f8 = base.I64_rotl(dG, f6) ^ f7
	f9 = f5 + f8
	ga = 17
	gb = f9 ^ base.I64_rotl(f8, ga)
	gc = 16
	gd = base.I64_rotl(f4, gc) ^ f5
	cu = 32
	ge = gd + base.I64_rotl(f7, cu)
	gf = ge + gb
	gg = base.I64_rotl(gb, f6) ^ gf
	gh = 21
	gi = base.I64_rotl(gd, gh) ^ ge
	gj = gi + base.I64_rotl(f9, cu)
	gk = gj + gg
	dH = base.I64_rotl(gg, ga) ^ gk
	gl = base.I64_rotl(gi, gc) ^ gj
	gm = gl + base.I64_rotl(gf, cu)
	gn = base.I64_rotl(gl, gh) ^ gm
	gp = base.I64_rotl(gk, cu)
	gq = gm ^ f3
	gr = 8
	gs = f2 - gr
	if gs != 0 {
		dG = dH
		a7 = a7 + gr
		fZ = gq
		f0 = gn
		f1 = gp
		f2 = gs
		goto cB
	}
	L = 576460752303423488
	w = k + 20
	switch base.I32_wrap_i64(a6)&7 - 1 {
	case 0:
		goto cC
	case 1:
		gw = L
		goto I
	case 2:
		goto cD
	case 3:
		gv = L
		goto J
	case 4:
		gu = L
		goto K
	case 5:
		gt = L
		goto L
	case 6:
		goto cE
	default:
		a8 = L
	}
r:
	gx = a8 ^ gn
	ar = 16
	gy = gx + gp
	gz = base.I64_rotl(gx, ar) ^ gy
	as = 21
	gA = dH + gq
	A = 32
	gB = gz + base.I64_rotl(gA, A)
	gC = base.I64_rotl(gz, as) ^ gB
	at = 13
	gD = base.I64_rotl(dH, at) ^ gA
	gE = gy + gD
	gF = gC + base.I64_rotl(gE, A)
	gG = base.I64_rotl(gC, ar) ^ gF
	au = 17
	gH = gE ^ base.I64_rotl(gD, au)
	gI = gB + gH
	gJ = gG + base.I64_rotl(gI, A)
	gK = base.I64_rotl(gH, at) ^ gI
	gL = gK + gF
	gM = base.I64_rotl(gK, au) ^ gL
	gN = gJ ^ a8 + gM
	gO = gN ^ base.I64_rotl(gM, at)
	gP = base.I64_rotl(gG, as) ^ gJ
	gQ = base.I64_rotl(gL, A) ^ 255 + gP
	gR = gO + gQ
	gS = base.I64_rotl(gO, au) ^ gR
	gT = base.I64_rotl(gP, ar) ^ gQ
	gU = gT + base.I64_rotl(gN, A)
	gV = gS + gU
	gW = base.I64_rotl(gS, at) ^ gV
	gX = base.I64_rotl(gT, as) ^ gU
	gY = gX + base.I64_rotl(gR, A)
	gZ = gW + gY
	g0 = base.I64_rotl(gW, au) ^ gZ
	g1 = base.I64_rotl(gX, ar) ^ gY
	g2 = g1 + base.I64_rotl(gV, A)
	g3 = g0 + g2
	g4 = base.I64_rotl(g0, at) ^ g3
	g5 = base.I64_rotl(g1, as) ^ g2
	g6 = g5 + base.I64_rotl(gZ, A)
	g7 = g4 + g6
	g8 = base.I64_rotl(g4, au) ^ g7
	g9 = base.I64_rotl(g5, ar) ^ g6
	ha = g9 + base.I64_rotl(g3, A)
	hb = base.I64_rotl(g8, at) ^ (g8 + ha)
	hc = base.I64_rotl(g9, as) ^ ha
	hd = base.I64_rotl(g7, A) + hc
	he = hd + hb
	ij = base.I64_rotl(hb, au) ^ base.I64_rotl(base.I64_rotl(hc, ar)^hd, as) ^ base.I64_rotl(he, A) ^ he
	goto cA
cC:
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+1)) >= 1<<48 {
		panic(oob{})
	}
	qX = int64(*(*uint8)(unsafe.Add(a, uint64(w))))
	a8 = L | qX
	goto r
I:
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+2)) >= 1<<48 {
		panic(oob{})
	}
	qW = int64(*(*uint16)(unsafe.Add(a, uint64(w))))
	a8 = gw | qW
	goto r
cD:
	if guarded && uint64(k+22) >= m.MaxMem || !guarded && uint64(k+22)|(m.MemSize.Load()-uint64(k+22+1)) >= 1<<48 {
		panic(oob{})
	}
	qV = int64(*(*uint8)(unsafe.Add(a, uint64(k+22))))
	gw = qV<<16 | L
	goto I
J:
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+4)) >= 1<<48 {
		panic(oob{})
	}
	qU = int64(*(*uint32)(unsafe.Add(a, uint64(w))))
	a8 = gv | qU
	goto r
K:
	if guarded && uint64(k+24) >= m.MaxMem || !guarded && uint64(k+24)|(m.MemSize.Load()-uint64(k+24+1)) >= 1<<48 {
		panic(oob{})
	}
	qT = int64(*(*uint8)(unsafe.Add(a, uint64(k+24))))
	gv = qT<<32 | gu
	goto J
L:
	if guarded && uint64(k+25) >= m.MaxMem || !guarded && uint64(k+25)|(m.MemSize.Load()-uint64(k+25+1)) >= 1<<48 {
		panic(oob{})
	}
	qS = int64(*(*uint8)(unsafe.Add(a, uint64(k+25))))
	gu = qS<<40 | gt
	goto K
cE:
	if guarded && uint64(k+26) >= m.MaxMem || !guarded && uint64(k+26)|(m.MemSize.Load()-uint64(k+26+1)) >= 1<<48 {
		panic(oob{})
	}
	qR = int64(*(*uint8)(unsafe.Add(a, uint64(k+26))))
	gt = qR<<48 | L
	goto L
i:
	e4 = m.G2
	m.G2 = 0
	cA = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if guarded && uint64(cA+800) >= m.MaxMem || !guarded && uint64(cA+800)|(m.MemSize.Load()-uint64(cA+800+8)) >= 1<<48 {
		panic(oob{})
	}
	rk = *(*int64)(unsafe.Add(a, uint64(cA+800)))
	cB = m.G1
	if guarded && uint64(cB+12) >= m.MaxMem || !guarded && uint64(cB+12)|(m.MemSize.Load()-uint64(cB+12+4)) >= 1<<48 {
		panic(oob{})
	}
	cC = int64(*(*uint32)(unsafe.Add(a, uint64(cB+12))))
	if guarded && uint64(cC<<3+11969776) >= m.MaxMem || !guarded && uint64(cC<<3+11969776)|(m.MemSize.Load()-uint64(cC<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	rl = *(*int64)(unsafe.Add(a, uint64(cC<<3+11969776)))
	bi = rk + rl + 728
	if guarded && uint64(bi) >= m.MaxMem || !guarded && uint64(bi)|(m.MemSize.Load()-uint64(bi+8)) >= 1<<48 {
		panic(oob{})
	}
	rm = *(*int64)(unsafe.Add(a, uint64(bi)))
	*(*int64)(unsafe.Add(a, uint64(bi))) = rm + 1
	if e4 != 1 {
		goto M
	}
	cD = m.G3
	if guarded && uint64(cD) >= m.MaxMem || !guarded && uint64(cD)|(m.MemSize.Load()-uint64(cD+4)) >= 1<<48 {
		panic(oob{})
	}
	pm = *(*int32)(unsafe.Add(a, uint64(cD)))
	if pm == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn163(m)
	a = m.M
	b = m.StepsLeft
	goto b
cj:
	cv = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if guarded && uint64(cv+1648) >= m.MaxMem || !guarded && uint64(cv+1648)|(m.MemSize.Load()-uint64(cv+1648+8)) >= 1<<48 {
		panic(oob{})
	}
	il = *(*int64)(unsafe.Add(a, uint64(cv+1648)))
	if il == 0 {
		goto i
	}
	o = il
	goto ck
cl:
	pa = int32(*(*uint8)(unsafe.Add(a, uint64(h)+16)))
	eY = base.B2i32(pa == 8)
	goto co
cm:
	dI = 8
	if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+8)) >= 1<<48 {
		panic(oob{})
	}
	im = *(*int64)(unsafe.Add(a, uint64(o)))
	in = *(*int64)(unsafe.Add(a, uint64(o+dI)))
	if guarded {
		if uint64(ae) >= m.MaxMem {
			panic(oob{})
		}
	}
	dJ = in ^ 7237128888997146477
	a9 = ae
	io = im ^ 8317987319222330741
	ip = in ^ 8387220255154660723
	iq = im ^ 7816392313619706465
	ir = dI
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(a9)|(m.MemSize.Load()-uint64(a9+8)) >= 1<<48 {
		panic(oob{})
	}
	is = *(*int64)(unsafe.Add(a, uint64(a9)))
	it = is ^ ip
	iu = it + iq
	iv = 13
	iw = dJ + io
	ix = base.I64_rotl(dJ, iv) ^ iw
	iy = iu + ix
	iz = 17
	iA = iy ^ base.I64_rotl(ix, iz)
	iB = 16
	iC = base.I64_rotl(it, iB) ^ iu
	cx = 32
	iD = iC + base.I64_rotl(iw, cx)
	iE = iD + iA
	iF = base.I64_rotl(iA, iv) ^ iE
	iG = 21
	iH = base.I64_rotl(iC, iG) ^ iD
	iI = iH + base.I64_rotl(iy, cx)
	iJ = iI + iF
	dK = base.I64_rotl(iF, iz) ^ iJ
	iK = base.I64_rotl(iH, iB) ^ iI
	iL = iK + base.I64_rotl(iE, cx)
	iM = base.I64_rotl(iK, iG) ^ iL
	iN = base.I64_rotl(iJ, cx)
	iO = iL ^ is
	iP = 8
	iQ = ir - iP
	if iQ != 0 {
		dJ = dK
		a9 = a9 + iP
		io = iO
		ip = iM
		iq = iN
		ir = iQ
		goto cF
	}
	R = 576460752303423488
	x = l + 20
	switch base.I32_wrap_i64(dI)&7 - 1 {
	case 0:
		goto cG
	case 1:
		iU = R
		goto N
	case 2:
		goto cH
	case 3:
		iT = R
		goto O
	case 4:
		iS = R
		goto P
	case 5:
		iR = R
		goto Q
	case 6:
		goto cI
	default:
		ba = R
	}
s:
	iV = ba ^ iM
	av = 16
	iW = iV + iN
	iX = base.I64_rotl(iV, av) ^ iW
	aw = 21
	iY = dK + iO
	B = 32
	iZ = iX + base.I64_rotl(iY, B)
	i0 = base.I64_rotl(iX, aw) ^ iZ
	ax = 13
	i1 = base.I64_rotl(dK, ax) ^ iY
	i2 = iW + i1
	i3 = i0 + base.I64_rotl(i2, B)
	i4 = base.I64_rotl(i0, av) ^ i3
	ay = 17
	i5 = i2 ^ base.I64_rotl(i1, ay)
	i6 = iZ + i5
	i7 = i4 + base.I64_rotl(i6, B)
	i8 = base.I64_rotl(i5, ax) ^ i6
	i9 = i8 + i3
	ja = base.I64_rotl(i8, ay) ^ i9
	jb = i7 ^ ba + ja
	jc = jb ^ base.I64_rotl(ja, ax)
	jd = base.I64_rotl(i4, aw) ^ i7
	je = base.I64_rotl(i9, B) ^ 255 + jd
	jf = jc + je
	jg = base.I64_rotl(jc, ay) ^ jf
	jh = base.I64_rotl(jd, av) ^ je
	ji = jh + base.I64_rotl(jb, B)
	jj = jg + ji
	jk = base.I64_rotl(jg, ax) ^ jj
	jl = base.I64_rotl(jh, aw) ^ ji
	jm = jl + base.I64_rotl(jf, B)
	jn = jk + jm
	jo = base.I64_rotl(jk, ay) ^ jn
	jp = base.I64_rotl(jl, av) ^ jm
	jq = jp + base.I64_rotl(jj, B)
	jr = jo + jq
	js = base.I64_rotl(jo, ax) ^ jr
	jt = base.I64_rotl(jp, aw) ^ jq
	ju = jt + base.I64_rotl(jn, B)
	jv = js + ju
	jw = base.I64_rotl(js, ay) ^ jv
	jx = base.I64_rotl(jt, av) ^ ju
	jy = jx + base.I64_rotl(jr, B)
	jz = base.I64_rotl(jw, ax) ^ (jw + jy)
	jA = base.I64_rotl(jx, aw) ^ jy
	jB = base.I64_rotl(jv, B) + jA
	jC = jB + jz
	kG = base.I64_rotl(jz, ay) ^ base.I64_rotl(base.I64_rotl(jA, av)^jB, aw) ^ base.I64_rotl(jC, B) ^ jC
	goto cn
cG:
	if guarded && uint64(x) >= m.MaxMem || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+1)) >= 1<<48 {
		panic(oob{})
	}
	q9 = int64(*(*uint8)(unsafe.Add(a, uint64(x))))
	ba = R | q9
	goto s
N:
	if guarded && uint64(x) >= m.MaxMem || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+2)) >= 1<<48 {
		panic(oob{})
	}
	q8 = int64(*(*uint16)(unsafe.Add(a, uint64(x))))
	ba = iU | q8
	goto s
cH:
	if guarded && uint64(l+22) >= m.MaxMem || !guarded && uint64(l+22)|(m.MemSize.Load()-uint64(l+22+1)) >= 1<<48 {
		panic(oob{})
	}
	q7 = int64(*(*uint8)(unsafe.Add(a, uint64(l+22))))
	iU = q7<<16 | R
	goto N
O:
	if guarded && uint64(x) >= m.MaxMem || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+4)) >= 1<<48 {
		panic(oob{})
	}
	q6 = int64(*(*uint32)(unsafe.Add(a, uint64(x))))
	ba = iT | q6
	goto s
P:
	if guarded && uint64(l+24) >= m.MaxMem || !guarded && uint64(l+24)|(m.MemSize.Load()-uint64(l+24+1)) >= 1<<48 {
		panic(oob{})
	}
	q5 = int64(*(*uint8)(unsafe.Add(a, uint64(l+24))))
	iT = q5<<32 | iS
	goto O
Q:
	if guarded && uint64(l+25) >= m.MaxMem || !guarded && uint64(l+25)|(m.MemSize.Load()-uint64(l+25+1)) >= 1<<48 {
		panic(oob{})
	}
	q4 = int64(*(*uint8)(unsafe.Add(a, uint64(l+25))))
	iS = q4<<40 | iR
	goto P
cI:
	if guarded && uint64(l+26) >= m.MaxMem || !guarded && uint64(l+26)|(m.MemSize.Load()-uint64(l+26+1)) >= 1<<48 {
		panic(oob{})
	}
	q3 = int64(*(*uint8)(unsafe.Add(a, uint64(l+26))))
	iR = q3<<48 | R
	goto Q
q:
	kJ = o + 32
	pf = *(*int32)(unsafe.Add(a, uint64(kJ)))
	if pf < 2 {
		goto i
	}
	p = o + 16
	dM = 1
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = *(*int64)(unsafe.Add(a, uint64(c+160)))
	if guarded && uint64(cy) >= m.MaxMem || !guarded && uint64(cy)|(m.MemSize.Load()-uint64(cy+4)) >= 1<<48 {
		panic(oob{})
	}
	pg = *(*int32)(unsafe.Add(a, uint64(cy)))
	if pg != 2 {
		goto cK
	}
	ra = *(*int64)(unsafe.Add(a, uint64(l1+192)))
	rb = int64(*(*uint16)(unsafe.Add(a, uint64(l1+172))))
	n = ra + rb
	af = n + 12
	if af&7 != 0 {
		goto cL
	}
	if guarded && uint64(af) >= m.MaxMem || !guarded && uint64(af)|(m.MemSize.Load()-uint64(af+8)) >= 1<<48 {
		panic(oob{})
	}
	l3 = *(*int64)(unsafe.Add(a, uint64(af)))
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+8)) >= 1<<48 {
		panic(oob{})
	}
	l4 = *(*int64)(unsafe.Add(a, uint64(p)))
	if !guarded && uint64(p+8)|(m.MemSize.Load()-uint64(p+8+8)) >= 1<<48 {
		panic(oob{})
	}
	l5 = *(*int64)(unsafe.Add(a, uint64(p+8)))
	l6 = l5 ^ 7237128888997146477
	l7 = l4 ^ 8317987319222330741 + l6
	X = 13
	l8 = l7 ^ base.I64_rotl(l6, X)
	Y = 17
	l9 = l3 ^ l5 ^ 8387220255154660723
	ma = l9 + (l4 ^ 7816392313619706465)
	mb = l8 + ma
	mc = base.I64_rotl(l8, Y) ^ mb
	Z = 16
	md = ma ^ base.I64_rotl(l9, Z)
	t = 32
	me = md + base.I64_rotl(l7, t)
	mf = mc + me
	aa = 21
	mg = base.I64_rotl(md, aa) ^ me
	mh = base.I64_rotl(mb, t) + mg
	mi = base.I64_rotl(mg, Z) ^ mh
	mj = base.I64_rotl(mf, t) + mi
	mk = 576460752303423488
	ml = mj ^ base.I64_rotl(mi, aa) ^ mk
	mm = base.I64_rotl(mc, X) ^ mf
	mn = mm + mh
	mo = ml + base.I64_rotl(mn, t)
	mp = base.I64_rotl(ml, Z) ^ mo
	mq = base.I64_rotl(mm, Y) ^ mn
	mr = mq + (l3 ^ mj)
	ms = mp + base.I64_rotl(mr, t)
	mt = base.I64_rotl(mp, aa) ^ ms
	mu = base.I64_rotl(mq, X) ^ mr
	mv = mo + mu
	mw = mt + base.I64_rotl(mv, t)
	mx = base.I64_rotl(mt, Z) ^ mw
	my = base.I64_rotl(mu, Y) ^ mv
	mz = ms + my
	mA = mx + base.I64_rotl(mz, t)
	mB = base.I64_rotl(my, X) ^ mz
	mC = mB + mw
	mD = base.I64_rotl(mB, Y) ^ mC
	mE = mA ^ mk + mD
	mF = mE ^ base.I64_rotl(mD, X)
	mG = base.I64_rotl(mx, aa) ^ mA
	mH = base.I64_rotl(mC, t) ^ 255 + mG
	mI = mF + mH
	mJ = base.I64_rotl(mF, Y) ^ mI
	mK = base.I64_rotl(mG, Z) ^ mH
	mL = mK + base.I64_rotl(mE, t)
	mM = mJ + mL
	mN = base.I64_rotl(mJ, X) ^ mM
	mO = base.I64_rotl(mK, aa) ^ mL
	mP = mO + base.I64_rotl(mI, t)
	mQ = mN + mP
	mR = base.I64_rotl(mN, Y) ^ mQ
	mS = base.I64_rotl(mO, Z) ^ mP
	mT = mS + base.I64_rotl(mM, t)
	mU = mR + mT
	mV = base.I64_rotl(mR, X) ^ mU
	mW = base.I64_rotl(mS, aa) ^ mT
	mX = mW + base.I64_rotl(mQ, t)
	mY = mV + mX
	mZ = base.I64_rotl(mV, Y) ^ mY
	m0 = base.I64_rotl(mW, Z) ^ mX
	m1 = m0 + base.I64_rotl(mU, t)
	m2 = base.I64_rotl(mZ, X) ^ (mZ + m1)
	m3 = base.I64_rotl(m0, aa) ^ m1
	m4 = base.I64_rotl(mY, t) + m3
	m5 = m4 + m2
	m6 = base.I64_rotl(m2, Y) ^ base.I64_rotl(base.I64_rotl(m3, Z)^m4, aa) ^ base.I64_rotl(m5, t) ^ m5
cM:
	pi = 8
	*(*uint8)(unsafe.Add(a, uint64(h)+40)) = uint8(pi)
	*(*int64)(unsafe.Add(a, uint64(h)+24)) = m6
	e1 = 1
cN:
	pj = int32(*(*uint8)(unsafe.Add(a, uint64(f+168))))
	if pj != 8 {
		goto t
	}
	if e1 == 0 {
		goto t
	}
	if guarded {
		if uint64(E) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(h+24) >= m.MaxMem {
			panic(oob{})
		}
	}
	bg = E
	bh = h + 24
	m7 = 8
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(bg)|(m.MemSize.Load()-uint64(bg+1)) >= 1<<48 {
		panic(oob{})
	}
	pk = int32(*(*uint8)(unsafe.Add(a, uint64(bg))))
	if !guarded && uint64(bh)|(m.MemSize.Load()-uint64(bh+1)) >= 1<<48 {
		panic(oob{})
	}
	pl = int32(*(*uint8)(unsafe.Add(a, uint64(bh))))
	e2 = pk - pl
	if e2 != 0 {
		e3 = e2
		goto cP
	}
	dP = 1
	m8 = m7 - dP
	if m8 != 0 {
		bg = bg + dP
		bh = bh + dP
		m7 = m8
		goto cO
	}
	e3 = 0
cP:
	if e3 != 0 {
		goto t
	}
	e5 = base.B2i32(dM == 1)
	goto cr
cK:
	ph = int32(*(*uint8)(unsafe.Add(a, uint64(h)+40)))
	e1 = base.B2i32(ph == 8)
	goto cN
cL:
	bd = 8
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+8)) >= 1<<48 {
		panic(oob{})
	}
	kK = *(*int64)(unsafe.Add(a, uint64(p)))
	if !guarded && uint64(p+bd)|(m.MemSize.Load()-uint64(p+bd+8)) >= 1<<48 {
		panic(oob{})
	}
	kL = *(*int64)(unsafe.Add(a, uint64(p+bd)))
	if guarded {
		if uint64(af) >= m.MaxMem {
			panic(oob{})
		}
	}
	dN = kL ^ 7237128888997146477
	be = af
	kM = kK ^ 8317987319222330741
	kN = kL ^ 8387220255154660723
	kO = kK ^ 7816392313619706465
	kP = bd
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(be)|(m.MemSize.Load()-uint64(be+8)) >= 1<<48 {
		panic(oob{})
	}
	kQ = *(*int64)(unsafe.Add(a, uint64(be)))
	kR = kQ ^ kN
	kS = kR + kO
	kT = 13
	kU = dN + kM
	kV = base.I64_rotl(dN, kT) ^ kU
	kW = kS + kV
	kX = 17
	kY = kW ^ base.I64_rotl(kV, kX)
	kZ = 16
	k0 = base.I64_rotl(kR, kZ) ^ kS
	cz = 32
	k1 = k0 + base.I64_rotl(kU, cz)
	k2 = k1 + kY
	k3 = base.I64_rotl(kY, kT) ^ k2
	k4 = 21
	k5 = base.I64_rotl(k0, k4) ^ k1
	k6 = k5 + base.I64_rotl(kW, cz)
	k7 = k6 + k3
	dO = base.I64_rotl(k3, kX) ^ k7
	k8 = base.I64_rotl(k5, kZ) ^ k6
	k9 = k8 + base.I64_rotl(k2, cz)
	la = base.I64_rotl(k8, k4) ^ k9
	lb = base.I64_rotl(k7, cz)
	lc = k9 ^ kQ
	ld = 8
	le = kP - ld
	if le != 0 {
		dN = dO
		be = be + ld
		kM = lc
		kN = la
		kO = lb
		kP = le
		goto cQ
	}
	W = 576460752303423488
	y = n + 20
	switch base.I32_wrap_i64(bd)&7 - 1 {
	case 0:
		goto cR
	case 1:
		li = W
		goto R
	case 2:
		goto cS
	case 3:
		lh = W
		goto S
	case 4:
		lg = W
		goto T
	case 5:
		lf = W
		goto U
	case 6:
		goto cT
	default:
		bf = W
	}
u:
	lj = bf ^ la
	az = 16
	lk = lj + lb
	ll = base.I64_rotl(lj, az) ^ lk
	aA = 21
	lm = dO + lc
	C = 32
	ln = ll + base.I64_rotl(lm, C)
	lo = base.I64_rotl(ll, aA) ^ ln
	aB = 13
	lp = base.I64_rotl(dO, aB) ^ lm
	lq = lk + lp
	lr = lo + base.I64_rotl(lq, C)
	ls = base.I64_rotl(lo, az) ^ lr
	aC = 17
	lt = lq ^ base.I64_rotl(lp, aC)
	lu = ln + lt
	lv = ls + base.I64_rotl(lu, C)
	lw = base.I64_rotl(lt, aB) ^ lu
	lx = lw + lr
	ly = base.I64_rotl(lw, aC) ^ lx
	lz = lv ^ bf + ly
	lA = lz ^ base.I64_rotl(ly, aB)
	lB = base.I64_rotl(ls, aA) ^ lv
	lC = base.I64_rotl(lx, C) ^ 255 + lB
	lD = lA + lC
	lE = base.I64_rotl(lA, aC) ^ lD
	lF = base.I64_rotl(lB, az) ^ lC
	lG = lF + base.I64_rotl(lz, C)
	lH = lE + lG
	lI = base.I64_rotl(lE, aB) ^ lH
	lJ = base.I64_rotl(lF, aA) ^ lG
	lK = lJ + base.I64_rotl(lD, C)
	lL = lI + lK
	lM = base.I64_rotl(lI, aC) ^ lL
	lN = base.I64_rotl(lJ, az) ^ lK
	lO = lN + base.I64_rotl(lH, C)
	lP = lM + lO
	lQ = base.I64_rotl(lM, aB) ^ lP
	lR = base.I64_rotl(lN, aA) ^ lO
	lS = lR + base.I64_rotl(lL, C)
	lT = lQ + lS
	lU = base.I64_rotl(lQ, aC) ^ lT
	lV = base.I64_rotl(lR, az) ^ lS
	lW = lV + base.I64_rotl(lP, C)
	lX = base.I64_rotl(lU, aB) ^ (lU + lW)
	lY = base.I64_rotl(lV, aA) ^ lW
	lZ = base.I64_rotl(lT, C) + lY
	l2 = lZ + lX
	m6 = base.I64_rotl(lX, aC) ^ base.I64_rotl(base.I64_rotl(lY, az)^lZ, aA) ^ base.I64_rotl(l2, C) ^ l2
	goto cM
cR:
	if guarded && uint64(y) >= m.MaxMem || !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+1)) >= 1<<48 {
		panic(oob{})
	}
	ri = int64(*(*uint8)(unsafe.Add(a, uint64(y))))
	bf = W | ri
	goto u
R:
	if guarded && uint64(y) >= m.MaxMem || !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+2)) >= 1<<48 {
		panic(oob{})
	}
	rh = int64(*(*uint16)(unsafe.Add(a, uint64(y))))
	bf = li | rh
	goto u
cS:
	if guarded && uint64(n+22) >= m.MaxMem || !guarded && uint64(n+22)|(m.MemSize.Load()-uint64(n+22+1)) >= 1<<48 {
		panic(oob{})
	}
	rg = int64(*(*uint8)(unsafe.Add(a, uint64(n+22))))
	li = rg<<16 | W
	goto R
S:
	if guarded && uint64(y) >= m.MaxMem || !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+4)) >= 1<<48 {
		panic(oob{})
	}
	rf = int64(*(*uint32)(unsafe.Add(a, uint64(y))))
	bf = lh | rf
	goto u
T:
	if guarded && uint64(n+24) >= m.MaxMem || !guarded && uint64(n+24)|(m.MemSize.Load()-uint64(n+24+1)) >= 1<<48 {
		panic(oob{})
	}
	re = int64(*(*uint8)(unsafe.Add(a, uint64(n+24))))
	lh = re<<32 | lg
	goto S
U:
	if guarded && uint64(n+25) >= m.MaxMem || !guarded && uint64(n+25)|(m.MemSize.Load()-uint64(n+25+1)) >= 1<<48 {
		panic(oob{})
	}
	rd = int64(*(*uint8)(unsafe.Add(a, uint64(n+25))))
	lg = rd<<40 | lf
	goto T
cT:
	if guarded && uint64(n+26) >= m.MaxMem || !guarded && uint64(n+26)|(m.MemSize.Load()-uint64(n+26+1)) >= 1<<48 {
		panic(oob{})
	}
	rc = int64(*(*uint8)(unsafe.Add(a, uint64(n+26))))
	lf = rc<<48 | W
	goto U
t:
	m9 = dM + 1
	rj = int64(*(*int32)(unsafe.Add(a, uint64(kJ))))
	if m9 < rj {
		p = p + 16
		dM = m9
		goto cJ
	}
	goto i
M:
	m.G2 = e4
	goto b
cs:
	dQ = l0 + 984
	m.StepsLeft = b - 1
	Fn1364(m, dQ)
	a = m.M
	b = m.StepsLeft
	na = l0 + 988
	po = *(*int32)(unsafe.Add(a, uint64(na)))
	e6 = 1
	*(*int32)(unsafe.Add(a, uint64(na))) = po + e6
	ro = 0
	pp = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(dQ)), 65535, base.Ui32(e6)))
	if !guarded && m.MemSize.Load() < uint64(_consts[127]) {
		panic(oob{})
	}
	pq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if pq != 0 {
		goto cU
	}
cV:
	if guarded && uint64(i+2240) >= m.MaxMem || !guarded && uint64(i+2240)|(m.MemSize.Load()-uint64(i+2240+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(i+2240))) = c
	e7 = 1
	*(*uint8)(unsafe.Add(a, uint64(c+232))) = uint8(e7)
	nb = 192
	cG = *(*int64)(unsafe.Add(a, uint64(l1+nb)))
	cH = int64(*(*uint16)(unsafe.Add(a, uint64(l1+170))))
	if guarded && uint64(cG+cH+14) >= m.MaxMem || !guarded && uint64(cG+cH+14)|(m.MemSize.Load()-uint64(cG+cH+14+2)) >= 1<<48 {
		panic(oob{})
	}
	e8 = int32(*(*uint16)(unsafe.Add(a, uint64(cG+cH+14))))
	e9 = 8
	fa = (e8<<(uint(e9)%32) | int32(uint32(e8)>>(uint(e9)%32))) & 65535
	if guarded && uint64(i+1320) >= m.MaxMem || !guarded && uint64(i+1320)|(m.MemSize.Load()-uint64(i+1320+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(i+1320))) = fa
	*(*int32)(unsafe.Add(a, uint64(i+1356))) = fa
	dt = 100
	*(*int32)(unsafe.Add(a, uint64(c+nb))) = dt
	if guarded && uint64(i+1112) >= m.MaxMem || !guarded && uint64(i+1112)|(m.MemSize.Load()-uint64(i+1112+4)) >= 1<<48 {
		panic(oob{})
	}
	fb = *(*int32)(unsafe.Add(a, uint64(i+1112)))
	rp = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint64(i+1170))) = uint8(e7)
	if uint32(dt) <= uint32(fb) {
		goto cW
	}
	fc = fb
cX:
	m.StepsLeft = b - 1
	pr = Fn1721(m, i+392, rp+base.I64_extend_i32_u(fc))
	a = m.M
	b = m.StepsLeft
	if pr != 0 {
		goto V
	}
	fd = 1
	bj = i + 96
	if guarded && uint64(bj) >= m.MaxMem || !guarded && uint64(bj)|(m.MemSize.Load()-uint64(bj+4)) >= 1<<48 {
		panic(oob{})
	}
	du = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(bj))), base.Ui32(fd)))
	if du == 0 {
		goto cY
	}
	if 0 <= du+1|du {
		goto V
	}
	fe = fd
cZ:
	m.StepsLeft = b - 1
	Fn8312(m, bj, fe)
	a = m.M
	b = m.StepsLeft
V:
	*(*int32)(unsafe.Add(a, uint64(c+96))) = 2
	ps = *(*int32)(unsafe.Add(a, uint64(l1+152)))
	if guarded && uint64(i+204) >= m.MaxMem || !guarded && uint64(i+204)|(m.MemSize.Load()-uint64(i+204+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(i+204))) = ps
	ff = int32(*(*uint16)(unsafe.Add(a, uint64(l1+124))))
	if ff != 0 {
		goto c0
	}
c1:
	m.StepsLeft = b - 1
	Fn13675(m, i)
	a = m.M
	b = m.StepsLeft
	nc = i + 1640
	pu = *(*int32)(unsafe.Add(a, uint64(l1+40)))
	*(*int32)(unsafe.Add(a, uint64(nc))) = pu + 1
	m.StepsLeft = b - 1
	Fn13805(m, i, l1)
	a = m.M
	b = m.StepsLeft
	dv = *(*int32)(unsafe.Add(a, uint64(nc)))
	*(*int32)(unsafe.Add(a, uint64(c+264))) = dv
	*(*int32)(unsafe.Add(a, uint64(i+1748))) = dv
	pv = *(*int32)(unsafe.Add(a, uint64(i+1688)))
	*(*int32)(unsafe.Add(a, uint64(i+1692))) = dv + pv
	if bE != 0 {
		goto c2
	}
	py = 255
	*(*uint8)(unsafe.Add(a, uint64(f+168))) = uint8(py)
W:
	fh = m.G2
	m.G2 = 0
	cM = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if guarded && uint64(cM+800) >= m.MaxMem || !guarded && uint64(cM+800)|(m.MemSize.Load()-uint64(cM+800+8)) >= 1<<48 {
		panic(oob{})
	}
	rw = *(*int64)(unsafe.Add(a, uint64(cM+800)))
	cN = m.G1
	if guarded && uint64(cN+12) >= m.MaxMem || !guarded && uint64(cN+12)|(m.MemSize.Load()-uint64(cN+12+4)) >= 1<<48 {
		panic(oob{})
	}
	cO = int64(*(*uint32)(unsafe.Add(a, uint64(cN+12))))
	if guarded && uint64(cO<<3+11969776) >= m.MaxMem || !guarded && uint64(cO<<3+11969776)|(m.MemSize.Load()-uint64(cO<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	rx = *(*int64)(unsafe.Add(a, uint64(cO<<3+11969776)))
	bl = rw + rx + 720
	if guarded && uint64(bl) >= m.MaxMem || !guarded && uint64(bl)|(m.MemSize.Load()-uint64(bl+8)) >= 1<<48 {
		panic(oob{})
	}
	ry = *(*int64)(unsafe.Add(a, uint64(bl)))
	*(*int64)(unsafe.Add(a, uint64(bl))) = ry + 1
	if fh != 1 {
		goto X
	}
	cP = m.G3
	if guarded && uint64(cP) >= m.MaxMem || !guarded && uint64(cP)|(m.MemSize.Load()-uint64(cP+4)) >= 1<<48 {
		panic(oob{})
	}
	pz = *(*int32)(unsafe.Add(a, uint64(cP)))
	if pz == 0 {
		goto X
	}
	m.StepsLeft = b - 1
	Fn163(m)
	a = m.M
	b = m.StepsLeft
c3:
	nd = i + 1860
	pA = int32(*(*uint8)(unsafe.Add(a, uint64(nd))))
	pB = pA | 128
	*(*uint8)(unsafe.Add(a, uint64(nd))) = uint8(pB)
	u = i
	goto bn
cU:
	m.StepsLeft = b - 1
	Fn218(m, dQ)
	a = m.M
	b = m.StepsLeft
	goto cV
cW:
	fc = dt
	goto cX
cY:
	fe = 2
	goto cZ
c0:
	pt = ff - 1
	if guarded && uint64(i+90) >= m.MaxMem || !guarded && uint64(i+90)|(m.MemSize.Load()-uint64(i+90+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(i+90))) = uint16(pt)
	goto c1
c2:
	rq = *(*int64)(unsafe.Add(a, uint64(h)))
	*(*int64)(unsafe.Add(a, uint64(E))) = rq
	rr = *(*int64)(unsafe.Add(a, uint64(h)+8))
	*(*int64)(unsafe.Add(a, uint64(E)+8)) = rr
	pw = int32(*(*uint8)(unsafe.Add(a, uint64(f+169))))
	*(*uint8)(unsafe.Add(a, uint64(h)+17)) = uint8(pw)
	rs = *(*int64)(unsafe.Add(a, uint64(h)+16))
	*(*int64)(unsafe.Add(a, uint64(E)+16)) = rs
	fg = m.G2
	m.G2 = 0
	cI = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if guarded && uint64(cI+800) >= m.MaxMem || !guarded && uint64(cI+800)|(m.MemSize.Load()-uint64(cI+800+8)) >= 1<<48 {
		panic(oob{})
	}
	rt = *(*int64)(unsafe.Add(a, uint64(cI+800)))
	cJ = m.G1
	if guarded && uint64(cJ+12) >= m.MaxMem || !guarded && uint64(cJ+12)|(m.MemSize.Load()-uint64(cJ+12+4)) >= 1<<48 {
		panic(oob{})
	}
	cK = int64(*(*uint32)(unsafe.Add(a, uint64(cJ+12))))
	if guarded && uint64(cK<<3+11969776) >= m.MaxMem || !guarded && uint64(cK<<3+11969776)|(m.MemSize.Load()-uint64(cK<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	ru = *(*int64)(unsafe.Add(a, uint64(cK<<3+11969776)))
	bk = rt + ru + 984
	if guarded && uint64(bk) >= m.MaxMem || !guarded && uint64(bk)|(m.MemSize.Load()-uint64(bk+8)) >= 1<<48 {
		panic(oob{})
	}
	rv = *(*int64)(unsafe.Add(a, uint64(bk)))
	*(*int64)(unsafe.Add(a, uint64(bk))) = rv + 1
	if fg != 1 {
		goto c4
	}
	cL = m.G3
	if guarded && uint64(cL) >= m.MaxMem || !guarded && uint64(cL)|(m.MemSize.Load()-uint64(cL+4)) >= 1<<48 {
		panic(oob{})
	}
	px = *(*int32)(unsafe.Add(a, uint64(cL)))
	if px != 0 {
		m.StepsLeft = b - 1
		Fn163(m)
		a = m.M
		b = m.StepsLeft
		goto W
	}
c4:
	m.G2 = fg
	goto W
X:
	m.G2 = fh
	goto c3
H:
	m.G2 = fi
	goto b
bo:
	rF = *(*int64)(unsafe.Add(a, _consts[128]))
	m.StepsLeft = b - 1
	pE = m.T0[rF].(func(*base.Module, int64, int64, int64, int64, int64, int32, int64) int32)(m, u, d, f+40, c, f+152, 1, l1)
	a = m.M
	b = m.StepsLeft
	dR = l0 + 936
	m.StepsLeft = b - 1
	Fn1364(m, dR)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(l0+18) >= m.MaxMem || !guarded && uint64(l0+18)|(m.MemSize.Load()-uint64(l0+18+1)) >= 1<<48 {
		panic(oob{})
	}
	pF = int32(*(*uint8)(unsafe.Add(a, uint64(l0+18))))
	if pF != 10 {
		goto c5
	}
	ne = 0
	*(*int64)(unsafe.Add(a, uint64(c+104))) = ne
	*(*int64)(unsafe.Add(a, uint64(c+168))) = u
	nf = l0 + 952
	rG = *(*int64)(unsafe.Add(a, uint64(nf)))
	if rG == ne {
		goto c6
	}
	cU = *(*int64)(unsafe.Add(a, uint64(l0+960)))
	if guarded && uint64(cU+104) >= m.MaxMem || !guarded && uint64(cU+104)|(m.MemSize.Load()-uint64(cU+104+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cU+104))) = c
c7:
	*(*int64)(unsafe.Add(a, uint64(l0+960))) = c
	ng = l0 + 560
	pG = *(*int32)(unsafe.Add(a, uint64(ng)))
	*(*int32)(unsafe.Add(a, uint64(ng))) = pG + 1
	nh = u
c8:
	rH = 0
	pH = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(dR)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[127]) {
		panic(oob{})
	}
	pI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if pI != 0 {
		goto c9
	}
da:
	if nh == 0 {
		goto db
	}
	rJ = *(*int64)(unsafe.Add(a, uint64(l0+232)))
	m.StepsLeft = b - 1
	m.T0[rJ].(func(*base.Module, int64))(m, l0)
	a = m.M
	b = m.StepsLeft
	bp = u + 276
	rK = 0
	if guarded && uint64(bp) >= m.MaxMem || !guarded && uint64(bp)|(m.MemSize.Load()-uint64(bp+2)) >= 1<<48 {
		panic(oob{})
	}
	pL = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(bp)), 65535, base.Ui32(int32(1))))
	pM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if pM != 0 {
		goto dc
	}
dd:
	bq = u + 96
	fp = 1
	if guarded && uint64(bq) >= m.MaxMem || !guarded && uint64(bq)|(m.MemSize.Load()-uint64(bq+4)) >= 1<<48 {
		panic(oob{})
	}
	fq = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(bq))), base.Ui32(fp)))
	if fq != fp {
		goto de
	}
	cW = u + 332
	fr = 1
	if !guarded && uint64(cW)|(m.MemSize.Load()-uint64(cW+4)) >= 1<<48 {
		panic(oob{})
	}
	fs = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(cW))), base.Ui32(fr)))
	if fs != fr {
		goto df
	}
	m.StepsLeft = b - 1
	Fn11453(m, u)
	a = m.M
	b = m.StepsLeft
Y:
	goto n
c5:
	m.StepsLeft = b - 1
	Fn13575(m, l0, c, u)
	a = m.M
	b = m.StepsLeft
	nh = 0
	goto c8
c6:
	*(*int64)(unsafe.Add(a, uint64(nf))) = c
	goto c7
c9:
	m.StepsLeft = b - 1
	Fn218(m, dR)
	a = m.M
	b = m.StepsLeft
	goto da
db:
	bn = u + 276
	rI = 0
	if guarded && uint64(bn) >= m.MaxMem || !guarded && uint64(bn)|(m.MemSize.Load()-uint64(bn+2)) >= 1<<48 {
		panic(oob{})
	}
	pJ = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(bn)), 65535, base.Ui32(int32(1))))
	pK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if pK != 0 {
		goto dg
	}
dh:
	bo = u + 96
	fj = 1
	if guarded && uint64(bo) >= m.MaxMem || !guarded && uint64(bo)|(m.MemSize.Load()-uint64(bo+4)) >= 1<<48 {
		panic(oob{})
	}
	fk = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(bo))), base.Ui32(fj)))
	if fk != fj {
		goto di
	}
	cV = u + 332
	fl = 1
	if !guarded && uint64(cV)|(m.MemSize.Load()-uint64(cV+4)) >= 1<<48 {
		panic(oob{})
	}
	fm = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(cV))), base.Ui32(fl)))
	if fm != fl {
		goto dj
	}
	m.StepsLeft = b - 1
	Fn11453(m, u)
	a = m.M
	b = m.StepsLeft
j:
	ni = c + 96
	fn = 1
	fo = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(ni))), base.Ui32(fn)))
	if fo != fn {
		goto dk
	}
	goto k
dg:
	m.StepsLeft = b - 1
	Fn218(m, bn)
	a = m.M
	b = m.StepsLeft
	goto dh
di:
	if 0 < fk {
		goto j
	}
	m.StepsLeft = b - 1
	Fn8312(m, bo, 3)
	a = m.M
	b = m.StepsLeft
	goto j
dj:
	if 0 < fm {
		goto j
	}
	m.StepsLeft = b - 1
	Fn8312(m, cV, 3)
	a = m.M
	b = m.StepsLeft
	goto j
dk:
	if 0 < fo {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8312(m, ni, 3)
	a = m.M
	b = m.StepsLeft
	goto a
dc:
	m.StepsLeft = b - 1
	Fn218(m, bp)
	a = m.M
	b = m.StepsLeft
	goto dd
de:
	if 0 < fq {
		goto n
	}
	m.StepsLeft = b - 1
	Fn8312(m, bq, 3)
	a = m.M
	b = m.StepsLeft
	goto n
df:
	if 0 < fs {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn8312(m, cW, 3)
	a = m.M
	b = m.StepsLeft
	goto Y
bp:
	nj = c + 192
	*(*int32)(unsafe.Add(a, uint64(nj))) = 100
	*(*int64)(unsafe.Add(a, uint64(c+144))) = 7022
	*(*int64)(unsafe.Add(a, uint64(c+128))) = 0
	cX = m.G1
	if guarded && uint64(cX+12) >= m.MaxMem || !guarded && uint64(cX+12)|(m.MemSize.Load()-uint64(cX+12+4)) >= 1<<48 {
		panic(oob{})
	}
	pN = *(*int32)(unsafe.Add(a, uint64(cX+12)))
	*(*int32)(unsafe.Add(a, uint64(c+152))) = pN | 1048576
	rM = *(*int64)(unsafe.Add(a, _consts[5]))
	rN = int64(*(*uint32)(unsafe.Add(a, uint64(nj))))
	m.StepsLeft = b - 1
	pO = Fn1718(m, c+120, rM+rN, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint64(c+96))) = 3
	fv = 1
	rO = 0
	pP = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(l0+948))), base.Ui32(fv)))
	pQ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(l0+944))), base.Ui32(fv)))
	goto bq
br:
	m.StepsLeft = b - 1
	Fn13569(m, c)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto v
	}
	br = d - -64
	fw = 1
	if guarded && uint64(br) >= m.MaxMem || !guarded && uint64(br)|(m.MemSize.Load()-uint64(br+4)) >= 1<<48 {
		panic(oob{})
	}
	pR = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(br))), base.Ui32(fw)))
	fx = pR - fw
	if 0 <= fx {
		goto v
	}
	m.StepsLeft = b - 1
	pS = Fn8317(m, br, fx)
	a = m.M
	b = m.StepsLeft
	if pS == 0 {
		goto v
	}
	if !guarded && uint64(d+56)|(m.MemSize.Load()-uint64(d+56+2)) >= 1<<48 {
		panic(oob{})
	}
	dw = int32(*(*uint16)(unsafe.Add(a, uint64(d+56))))
	if dw&128 == 0 {
		dz = dw
		goto Z
	}
	if !guarded && uint64(d+136)|(m.MemSize.Load()-uint64(d+136+4)) >= 1<<48 {
		panic(oob{})
	}
	pT = *(*int32)(unsafe.Add(a, uint64(d+136)))
	if pT != 0 {
		dz = dw
		goto Z
	}
	nk = 0
	cY = d + 216
	if !guarded && uint64(cY)|(m.MemSize.Load()-uint64(cY+8)) >= 1<<48 {
		panic(oob{})
	}
	rP = *(*int64)(unsafe.Add(a, uint64(cY)))
	if rP == nk {
		goto aa
	}
	rQ = *(*int64)(unsafe.Add(a, _consts[5]))
	if !guarded && uint64(d+224)|(m.MemSize.Load()-uint64(d+224+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+224))) = rQ
	nl = nk
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rR = int64(*(*uint16)(unsafe.Add(a, _consts[41])))
	aD = rR & (int64(-1) << (uint(nl) % 64))
	if aD == 0 {
		goto aa
	}
	pU = base.B2i32(aD&255 == 0)
	if aD&255 == 0 {
		goto dm
	}
	aE = aD
dn:
	pV = base.B2i32(aE&15 == 0)
	if aE&15 == 0 {
		goto do
	}
	aF = aE
dp:
	pW = base.B2i32(aF&3 == 0)
	if aF&3 == 0 {
		goto dq
	}
	nm = aF
dr:
	if aD&255 == 0 {
		goto ds
	}
	dx = 0
dt:
	if aE&15 == 0 {
		goto du
	}
	dy = dx
dv:
	if aF&3 == 0 {
		goto dw
	}
	fy = dy
dx:
	fz = base.I32_wrap_i64(nm)&1 | fy ^ 1
	bs = base.I64_extend_i32_u(fz)
	if guarded && uint64(bs<<3+11969776) >= m.MaxMem || !guarded && uint64(bs<<3+11969776)|(m.MemSize.Load()-uint64(bs<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	rS = *(*int64)(unsafe.Add(a, uint64(bs<<3+11969776)))
	rT = *(*int64)(unsafe.Add(a, uint64(cY)))
	bt = rS + rT
	if guarded && uint64(bt+16) >= m.MaxMem || !guarded && uint64(bt+16)|(m.MemSize.Load()-uint64(bt+16+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(bt+16))) = 0
	bu = bt + 8
	if guarded && uint64(bu) >= m.MaxMem || !guarded && uint64(bu)|(m.MemSize.Load()-uint64(bu+8)) >= 1<<48 {
		panic(oob{})
	}
	rU = *(*int64)(unsafe.Add(a, uint64(bu)))
	*(*int64)(unsafe.Add(a, uint64(bu))) = 0
	m.StepsLeft = b - 1
	Fn11898(m, rU)
	a = m.M
	b = m.StepsLeft
	if uint32(fz) < 15 {
		nl = bs + 1
		goto dl
	}
aa:
	pX = int32(*(*uint16)(unsafe.Add(a, uint64(d+56))))
	dz = pX
Z:
	if dz&8 == 0 {
		goto dy
	}
dz:
	m.StepsLeft = b - 1
	Fn1591(m, d+80, 5914)
	a = m.M
	b = m.StepsLeft
v:
	goto d
dm:
	aE = int64(uint64(aD) >> 8)
	goto dn
do:
	aF = int64(uint64(aE) >> 4)
	goto dp
dq:
	nm = int64(uint64(aF) >> 2)
	goto dr
ds:
	dx = 8
	goto dt
du:
	dy = dx | 4
	goto dv
dw:
	fy = dy | 2
	goto dx
dy:
	if guarded && uint64(d+8) >= m.MaxMem || !guarded && uint64(d+8)|(m.MemSize.Load()-uint64(d+8+8)) >= 1<<48 {
		panic(oob{})
	}
	rV = *(*int64)(unsafe.Add(a, uint64(d+8)))
	m.StepsLeft = b - 1
	Fn8448(m, rV+128, -1, 32)
	a = m.M
	b = m.StepsLeft
	goto dz
bs:
	if 0 < fB {
		goto d
	}
	m.StepsLeft = b - 1
	Fn8312(m, nn, 3)
	a = m.M
	b = m.StepsLeft
	goto d
ag:
	bv = l0 + 104
	goto ah
ac:
	bx = l0 + 104
	goto ad
}
func Fn14388(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cB, hp, hq, aR, dN, hr, dO, hs, ht, dP, dQ, aS, hu, dR, hv, dS int32
	var hw, hx, am, hy, hz, hA, hB, dT, hC, dU, aT, dV, dW, hD, cC, W int32
	var hE, cD, hF, dX, dY, hG, cE, dZ, cF, T, x, y, d0, d1, aU, hH int32
	var hI, cG, d2, cH, hJ, hK, hL, cI, cJ, d3, d4, hM, d5, d6, d7, d8 int32
	var Z, hN, d9, hO, hP, aa, hQ, ea, eb, hR, hS, hT, cK, hU, ec, hV int32
	var hW, ed, cL, hX, hY, hZ, h0, cM, ee, cN, ef, cO, L, p, k, by int32
	var cP, eg, h1, h2, eh, h3, h4, ei, h5, h6, ej, ab, h7, h8, h9, ia int32
	var ek, ib, ic, id, ie, ig, ih, el, ii, ij, ac, em, ik, bz, il, im int32
	var q, en, in, io, ip, cQ, eo, ep, eq, bA, cR, er, cS, es, cT, et int32
	var iq, eu, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, ev, bB, ew int32
	var iC, aV, iD, iE, iF, cU, cV, iG, iH, iI, an, iJ, ex, ey, ez, iK int32
	var eA, cW, eB, eC, iL, iM, iN, cX, eD, iO, eE, iP, ao, iQ, eF, iR int32
	var iS, cY, eG, iT, eH, eI, eJ, eK, iU, l, n, o, cZ, eL, iV, eM int32
	var iW, eN, eO, iX, eP, bC, eQ, iY, eR, iZ, i0, eS, eT, aW, i1, eU int32
	var i2, eV, i3, i4, ap, i5, i6, i7, i8, eW, i9, eX, aX, aY, ja, eY int32
	var jb, jc, jd, je, c0, eZ, c1, e0, jf, jg, c2, ad, jh, ji, N, c3 int32
	var e1, c4, jj, c5, jk, jl, jm, c6, jn, jo, e2, jp, jq, e3, jr, js int32
	var e4, e5, e6, bD, jt, ju, Q, jv, jw, c7, c8, jx, jy, bE, e7, c9 int32
	var da, jz, aq, ar, bF, jA, db, dc, jB, bG, e8, dd, de, e9, df, fa int32
	var as, at, bH, jC, fb, dg, bI, jD, fc, fd, dh, fe, di, jE, jF, bJ int32
	var jG, jH, jI, ae, jJ, jK, jL, jM, ff, jN, jO, fg, jP, jQ, jR, jS int32
	var fh, jT, jU, fi, jV, jW, fj, jX, jY, fk, jZ, j0, au, j1, aZ, fl int32
	var fm, j2, fn, j3, af, j4, fo, fp, dj, fq, j5, fr, j6, av, j7, fs int32
	var ft, fu, j8, fv, j9, ka, dk int32
	var fw, kb, c, d, a0, kc, ag, O, X, kd, ke, kf, kg, fx, kh, aw int64
	var bK, bL, ki, kj, a1, bM, kk, bN, bO, fy, fz, s, fA, fB, bP, bQ int64
	var kl, km, a2, bR, t, bS, kn, ko, i, dl, dm, kp, fC, dn, fD, z int64
	var do, dp, fE, kq, kr, ks, fF, dq, fG, dr, bT, bU, bV, ah, bW, a3 int64
	var kt, fH, bX, bY, a4, fI, fJ, ds, bZ, ku, e, kv, A, fK, kw, fL int64
	var fM, a5, kx, fN, ax, ay, az, fO, a6, b0, dt, fP, fQ, ky, fR, aA int64
	var aB, kz, fS, aC, kA, fT, fU, fV, fW, fX, a7, du, ai, fY, aj, fZ int64
	var f, f0, b1, f1, f2, f3, a8, aD, R, b2, kB, kC, f4, a9, b3, aE int64
	var kD, f5, f6, kE, kF, ba, f7, f8, kG, f9, ga, kH, kI, B, gb, gc int64
	var bb, gd, kJ, ak, ge, dv, gf, kK, aF, dw, b4, gg, gh, dx, dy, b5 int64
	var b6, kL, bc, bd, gi, gj, Y, gk, gl, kM, kN, U, gm, gn, be, b7 int64
	var b8, kO, bf, bg, dz, kP, gp, kQ, kR, C, gq, gr, b9, ca, kS, kT int64
	var bh, kU, D, gs, gt, gu, cb, cc, kV, kW, bi, cd, kX, E, gv, kY int64
	var gw, gx, gy, j, kZ, k0, F, gz, gA, gB, aG, P, aH, aI, ce, cf int64
	var k1, k2, bj, cg, k3, ch, ci, gC, gD, u, gE, gF, cj, ck, k4, k5 int64
	var bk, cl, v, k6, k7, g, dA, dB, k8, gG, dC, gH, G, dD, dE, gI int64
	var k9, la, lb, gJ, dF, gK, dG, cm, gL, aJ, gM, dH, gN, cn, al, gO int64
	var lc, r, gP, gQ, gR, dI, co, gS, h, aK, ld, bl, le, H, gT, bm int64
	var gU, gV, gW, lf, bn, gX, gY, gZ, lg, dJ, g0, lh, g1, li, g2, lj int64
	var g3, lk, aL, dK, g4, g5, g6, I, g7, g8, g9, ha, ll, hb, lm, ln int64
	var aM, lo, bo, hc, S, hd, he, bp, hf, lp, cp, lq, lr, hg, bq, cq int64
	var ls, br, bs, hh, hi, dL, aN, bt, hj, cr, aO, cs, ct, lt, lu, bu int64
	var cu, bv, w, cv, cw, lv, lw, bw, cx, aP, lx, J, hk, hl, hm, aQ int64
	var V, cy, cz, ly, lz, bx, cA, lA, hn, lB, lC, ho, lD, K, dM int64
	_, _, _, _, _, _, _ = hJ, hK, hL, hR, hS, iv, iQ
	cB = 0
	fw = 0
	kb = m.G0
	c = kb - 80
	m.G0 = c
	if guarded && uint64(l0+24) >= m.MaxMem || !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(a, uint64(l0+24)))
	a0 = d + 984
	if guarded && uint64(a0) >= m.MaxMem || !guarded && uint64(a0)|(m.MemSize.Load()-uint64(a0+8)) >= 1<<48 {
		panic(oob{})
	}
	kc = *(*int64)(unsafe.Add(a, uint64(a0)))
	if kc != fw {
		goto at
	}
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	P = *(*int64)(unsafe.Add(a, uint64(l1)))
	eP = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+80)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = eP
	aH = 0
	*(*int64)(unsafe.Add(a, uint64(c)+64)) = aH
	*(*int64)(unsafe.Add(a, uint64(c)+56)) = aH
	*(*int64)(unsafe.Add(a, uint64(c)+48)) = aH
	*(*int64)(unsafe.Add(a, uint64(c)+40)) = aH
	*(*uint16)(unsafe.Add(a, uint64(c)+32)) = uint16(eP)
	*(*int64)(unsafe.Add(a, uint64(c)+24)) = aH
	if !guarded && uint64(d+1268)|(m.MemSize.Load()-uint64(d+1268+1)) >= 1<<48 {
		panic(oob{})
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint64(d+1268))))
	if P == aH {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = -22
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+4)) >= 1<<48 {
		panic(oob{})
	}
	eS = *(*int32)(unsafe.Add(a, uint64(l1+8)))
	if uint32(eS) < 20 {
		K = c
		goto c
	}
	if guarded && uint64(P+11) >= m.MaxMem || !guarded && uint64(P+11)|(m.MemSize.Load()-uint64(P+11+1)) >= 1<<48 {
		panic(oob{})
	}
	k3 = int64(*(*uint8)(unsafe.Add(a, uint64(P+11))))
	if uint64(base.I64_extend_i32_s(eS)) < uint64(k3+12) {
		K = c
		goto c
	}
	if guarded && uint64(P+2) >= m.MaxMem || !guarded && uint64(P+2)|(m.MemSize.Load()-uint64(P+2+2)) >= 1<<48 {
		panic(oob{})
	}
	eT = int32(*(*uint16)(unsafe.Add(a, uint64(P+2))))
	if guarded && uint64(d+48) >= m.MaxMem || !guarded && uint64(d+48)|(m.MemSize.Load()-uint64(d+48+8)) >= 1<<48 {
		panic(oob{})
	}
	ch = *(*int64)(unsafe.Add(a, uint64(d+48)))
	aW = *(*int32)(unsafe.Add(a, uint64(P+4)))
	if guarded && uint64(ch+680) >= m.MaxMem || !guarded && uint64(ch+680)|(m.MemSize.Load()-uint64(ch+680+8)) >= 1<<48 {
		panic(oob{})
	}
	ci = *(*int64)(unsafe.Add(a, uint64(ch+680)))
	if guarded && uint64(ci+base.I64_extend_i32_u(aW&255)<<3) >= m.MaxMem || !guarded && uint64(ci+base.I64_extend_i32_u(aW&255)<<3)|(m.MemSize.Load()-uint64(ci+base.I64_extend_i32_u(aW&255)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	gC = *(*int64)(unsafe.Add(a, uint64(ci+base.I64_extend_i32_u(aW&255)<<3)))
	if gC == 0 {
		goto av
	}
	gD = gC - 1104
	if gD == 0 {
		goto aw
	}
	u = gD
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(u+208) >= m.MaxMem || !guarded && uint64(u+208)|(m.MemSize.Load()-uint64(u+208+4)) >= 1<<48 {
		panic(oob{})
	}
	i1 = *(*int32)(unsafe.Add(a, uint64(u+208)))
	if i1 == aW {
		goto ay
	}
	if !guarded && uint64(u+1104)|(m.MemSize.Load()-uint64(u+1104+8)) >= 1<<48 {
		panic(oob{})
	}
	gE = *(*int64)(unsafe.Add(a, uint64(u+1104)))
	if gE == 0 {
		goto az
	}
	gF = gE - 1104
	if gF != 0 {
		u = gF
		goto ax
	}
	v = 0
h:
	if guarded && uint64(l0+4) >= m.MaxMem || !guarded && uint64(l0+4)|(m.MemSize.Load()-uint64(l0+4+2)) >= 1<<48 {
		panic(oob{})
	}
	i4 = int32(*(*uint16)(unsafe.Add(a, uint64(l0+4))))
	if i4 != 2 {
		ap = eT
		g = v
		dA = 0
		goto J
	}
	if v != 0 {
		goto aA
	}
aB:
	ap = eT
	g = v
	dA = P + 12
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
	i5 = int32(*(*uint8)(unsafe.Add(a, uint64(g+160))))
	if i5&1 == 0 {
		w = g
		goto b
	}
	if guarded && uint64(d+484) >= m.MaxMem || !guarded && uint64(d+484)|(m.MemSize.Load()-uint64(d+484+4)) >= 1<<48 {
		panic(oob{})
	}
	i6 = *(*int32)(unsafe.Add(a, uint64(d+484)))
	if guarded && uint64(d+312) >= m.MaxMem || !guarded && uint64(d+312)|(m.MemSize.Load()-uint64(d+312+4)) >= 1<<48 {
		panic(oob{})
	}
	i7 = *(*int32)(unsafe.Add(a, uint64(d+312)))
	i8 = *(*int32)(unsafe.Add(a, uint64(d+480)))
	dB = 0
	*(*int64)(unsafe.Add(a, uint64(c)+64)) = dB
	*(*int32)(unsafe.Add(a, uint64(c)+60)) = i8
	*(*int32)(unsafe.Add(a, uint64(c)+56)) = 0
	*(*int32)(unsafe.Add(a, uint64(c)+52)) = i7
	*(*int32)(unsafe.Add(a, uint64(c)+48)) = i6
	*(*int64)(unsafe.Add(a, uint64(c)+40)) = dB
	if !guarded && uint64(l1+72)|(m.MemSize.Load()-uint64(l1+72+8)) >= 1<<48 {
		panic(oob{})
	}
	k8 = *(*int64)(unsafe.Add(a, uint64(l1+72)))
	if k8 != dB {
		goto aC
	}
aD:
	cm = base.I64_extend_i32_u(bC) & 255
	if !guarded && uint64(g+164)|(m.MemSize.Load()-uint64(g+164+2)) >= 1<<48 {
		panic(oob{})
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint64(g+164))))
	if guarded && uint64(l0+4) >= m.MaxMem || !guarded && uint64(l0+4)|(m.MemSize.Load()-uint64(l0+4+2)) >= 1<<48 {
		panic(oob{})
	}
	ja = int32(*(*uint16)(unsafe.Add(a, uint64(l0+4))))
	if bC&255 == 0 {
		r = l2
		goto K
	}
	eY = -22
	if uint64(l2) < uint64(cm) {
		dj = eY
		goto t
	}
	gL = 10
	aJ = l1 + 16
	m.StepsLeft = b - 1
	gM = Fn8247(m, c+24, gL, aJ)
	a = m.M
	b = m.StepsLeft
	if gM != gL {
		goto aE
	}
	dH = l2 - cm
	jb = int32(*(*uint8)(unsafe.Add(a, uint64(c)+24)))
	if jb&1 == 0 {
		goto aF
	}
	jd = int32(*(*uint16)(unsafe.Add(a, uint64(c)+30)))
	je = int32(*(*uint16)(unsafe.Add(a, uint64(c)+32)))
	c0 = jd + je + 2
	eZ = int32(*(*uint16)(unsafe.Add(a, uint64(c)+26)))
	if uint32(c0) <= uint32(eZ) {
		c1 = eZ
		goto L
	}
	*(*uint16)(unsafe.Add(a, uint64(c)+26)) = uint16(c0)
	c1 = c0
L:
	if uint64(dH) < uint64(base.I64_extend_i32_u(c1)&65535) {
		dj = eY
		goto t
	}
	if bC&255 == 10 {
		r = dH
		goto K
	}
	gN = cm - 10
	cn = *(*int64)(unsafe.Add(a, uint64(l1+40)))
	if uint64(cn) < uint64(gN) {
		goto aG
	}
	al = gN
aH:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint64(aJ))))
	if e0 == 0 {
		goto M
	}
	switch e0 - 1 {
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
	r = dH
K:
	if guarded && uint64(d - -64) >= m.MaxMem || !guarded && uint64(d - -64)|(m.MemSize.Load()-uint64(d - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	gP = *(*int64)(unsafe.Add(a, uint64(d - -64)))
	jf = base.B2i32(gP&1048576 == 0)
	if gP&1048576 == 0 {
		goto aM
	}
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+2)) >= 1<<48 {
		panic(oob{})
	}
	jg = int32(*(*uint8)(unsafe.Add(a, uint64(g)+1)))
	if jg&64 == 0 {
		goto aN
	}
	c2 = 4
aO:
	if ja == 3 {
		goto aP
	}
	ad = 0
aQ:
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = -90
	jh = int32(*(*uint8)(unsafe.Add(a, uint64(c)+25)))
	if jh == 0 {
		goto aR
	}
aS:
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = -105
	N = base.I32_wrap_i64(r)
	if N < aY {
		goto aT
	}
	c3 = aY
aU:
	e1 = int32(*(*uint16)(unsafe.Add(a, uint64(c)+26)))
	if e1 < c3 {
		goto aV
	}
	c4 = e1
aW:
	if guarded && uint64(g+60) >= m.MaxMem || !guarded && uint64(g+60)|(m.MemSize.Load()-uint64(g+60+2)) >= 1<<48 {
		panic(oob{})
	}
	jj = int32(*(*uint16)(unsafe.Add(a, uint64(g+60))))
	c5 = (jj+aY)&131056 + 16
	if !guarded && uint64(g+450)|(m.MemSize.Load()-uint64(g+450+2)) >= 1<<48 {
		panic(oob{})
	}
	jk = int32(*(*uint16)(unsafe.Add(a, uint64(g+450))))
	gQ = base.I64_extend_i32_u(c5 + jk)
	if 4095 < uint64(r+gQ) {
		goto aX
	}
	gR = r
aY:
	if c4 != 0 {
		goto aZ
	}
	dI = r
a0:
	if 557056 < uint64(r-dI) {
		goto a1
	}
	co = dI
a2:
	gS = r - co
	jl = *(*int32)(unsafe.Add(a, uint64(l1+68)))
	m.StepsLeft = b - 1
	h = Fn11482(m, d, co+gQ, gS, jl&64, c+76, 3)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		w = g
		goto b
	}
	aK = h + 200
	if guarded && uint64(aK) >= m.MaxMem || !guarded && uint64(aK)|(m.MemSize.Load()-uint64(aK+8)) >= 1<<48 {
		panic(oob{})
	}
	ld = *(*int64)(unsafe.Add(a, uint64(aK)))
	*(*int64)(unsafe.Add(a, uint64(aK))) = ld + base.I64_extend_i32_u(c5)
	bl = h + 180
	if guarded && uint64(bl) >= m.MaxMem || !guarded && uint64(bl)|(m.MemSize.Load()-uint64(bl+4)) >= 1<<48 {
		panic(oob{})
	}
	jm = *(*int32)(unsafe.Add(a, uint64(bl)))
	*(*int32)(unsafe.Add(a, uint64(bl))) = jm + c5
	c6 = base.I32_wrap_i64(co)
	le = m.G0
	H = le - 32
	m.G0 = H
	if guarded && uint64(h+116) >= m.MaxMem || !guarded && uint64(h+116)|(m.MemSize.Load()-uint64(h+116+4)) >= 1<<48 {
		panic(oob{})
	}
	jn = *(*int32)(unsafe.Add(a, uint64(h+116)))
	if jn == 0 {
		goto a3
	}
	if guarded && uint64(H+16) >= m.MaxMem || !guarded && uint64(H+16)|(m.MemSize.Load()-uint64(H+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(H+16))) = 819456
	if guarded && uint64(H) >= m.MaxMem || !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(H)+8)) = 2649
	*(*int64)(unsafe.Add(a, uint64(H))) = 818672
	m.StepsLeft = b - 1
	Fn1400(m, 819320, H)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn319(m, 819358, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.G0 = dM + 80
	m.StepsLeft = b
	return dk
c:
	if guarded && uint64(K) >= m.MaxMem || !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+80)) >= 1<<48 {
		panic(oob{})
	}
	ka = *(*int32)(unsafe.Add(a, uint64(K)+76))
	dM = K
	dk = ka
	goto u
l:
	lC = 0
	ho = m.G1
	lD = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(X))), base.Ui64(ho), base.Ui64(lC)))
	if lD != ho {
		goto a4
	}
a5:
	K = c
	goto c
e:
	fu = m.G2
	m.G2 = 0
	cy = m.G1
	if guarded && uint64(cy+12) >= m.MaxMem || !guarded && uint64(cy+12)|(m.MemSize.Load()-uint64(cy+12+4)) >= 1<<48 {
		panic(oob{})
	}
	cz = int64(*(*uint32)(unsafe.Add(a, uint64(cy+12))))
	if guarded && uint64(cz<<3+11969776) >= m.MaxMem || !guarded && uint64(cz<<3+11969776)|(m.MemSize.Load()-uint64(cz<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	ly = *(*int64)(unsafe.Add(a, uint64(cz<<3+11969776)))
	if guarded && uint64(V+1224) >= m.MaxMem || !guarded && uint64(V+1224)|(m.MemSize.Load()-uint64(V+1224+8)) >= 1<<48 {
		panic(oob{})
	}
	lz = *(*int64)(unsafe.Add(a, uint64(V+1224)))
	bx = ly + lz
	if guarded && uint64(bx) >= m.MaxMem || !guarded && uint64(bx)|(m.MemSize.Load()-uint64(bx+4)) >= 1<<48 {
		panic(oob{})
	}
	j8 = *(*int32)(unsafe.Add(a, uint64(bx)))
	fv = 1
	*(*int32)(unsafe.Add(a, uint64(bx))) = j8 - fv
	if fu != fv {
		goto N
	}
	cA = m.G3
	if guarded && uint64(cA) >= m.MaxMem || !guarded && uint64(cA)|(m.MemSize.Load()-uint64(cA+4)) >= 1<<48 {
		panic(oob{})
	}
	j9 = *(*int32)(unsafe.Add(a, uint64(cA)))
	if j9 == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn163(m)
	a = m.M
	b = m.StepsLeft
	lA = 0
	hn = m.G1
	lB = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(X))), base.Ui64(hn), base.Ui64(lA)))
	if lB != hn {
		goto a6
	}
a7:
	K = c
	goto c
m:
	lx = m.G0
	J = lx - 32
	m.G0 = J
	hk = int64(*(*uint32)(unsafe.Add(a, uint64(d+1296))))
	if uint64(hk) <= 2 {
		goto a8
	}
	hl = 961773
	hm = 0
	m.StepsLeft = b - 1
	Fn322(m, hl, 422, 962348, hm)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(J+16) >= m.MaxMem || !guarded && uint64(J+16)|(m.MemSize.Load()-uint64(J+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(J+16))) = 962514
	if guarded && uint64(J) >= m.MaxMem || !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(J)+8)) = 423
	*(*int64)(unsafe.Add(a, uint64(J))) = hl
	m.StepsLeft = b - 1
	Fn1400(m, 961744, J)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn319(m, 961812, hm)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
at:
	hp = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+34)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(c)+32)) = uint16(hp)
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
	hq = *(*int32)(unsafe.Add(a, uint64(l1+68)))
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	O = *(*int64)(unsafe.Add(a, uint64(l1)))
	if !guarded && uint64(d+1268)|(m.MemSize.Load()-uint64(d+1268+1)) >= 1<<48 {
		panic(oob{})
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint64(d+1268))))
	X = d + 1232
	kd = m.G1
	ke = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(X))), base.Ui64(ag), base.Ui64(kd)))
	if ke != ag {
		goto a9
	}
ba:
	kf = *(*int64)(unsafe.Add(a, uint64(a0)))
	if kf == 0 {
		goto bb
	}
	if O == 0 {
		goto bc
	}
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+80)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = -22
	dP = *(*int32)(unsafe.Add(a, uint64(l1+8)))
	if uint32(dP) < 20 {
		goto l
	}
	if guarded && uint64(O+11) >= m.MaxMem || !guarded && uint64(O+11)|(m.MemSize.Load()-uint64(O+11+1)) >= 1<<48 {
		panic(oob{})
	}
	kk = int64(*(*uint8)(unsafe.Add(a, uint64(O+11))))
	if uint64(base.I64_extend_i32_s(dP)) < uint64(kk+12) {
		goto l
	}
	if guarded && uint64(O+2) >= m.MaxMem || !guarded && uint64(O+2)|(m.MemSize.Load()-uint64(O+2+2)) >= 1<<48 {
		panic(oob{})
	}
	dQ = int32(*(*uint16)(unsafe.Add(a, uint64(O+2))))
	if guarded && uint64(d+48) >= m.MaxMem || !guarded && uint64(d+48)|(m.MemSize.Load()-uint64(d+48+8)) >= 1<<48 {
		panic(oob{})
	}
	bN = *(*int64)(unsafe.Add(a, uint64(d+48)))
	aS = *(*int32)(unsafe.Add(a, uint64(O+4)))
	if guarded && uint64(bN+680) >= m.MaxMem || !guarded && uint64(bN+680)|(m.MemSize.Load()-uint64(bN+680+8)) >= 1<<48 {
		panic(oob{})
	}
	bO = *(*int64)(unsafe.Add(a, uint64(bN+680)))
	if guarded && uint64(bO+base.I64_extend_i32_u(aS&255)<<3) >= m.MaxMem || !guarded && uint64(bO+base.I64_extend_i32_u(aS&255)<<3)|(m.MemSize.Load()-uint64(bO+base.I64_extend_i32_u(aS&255)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	fy = *(*int64)(unsafe.Add(a, uint64(bO+base.I64_extend_i32_u(aS&255)<<3)))
	if fy == 0 {
		goto bd
	}
	fz = fy - 1104
	if fz == 0 {
		goto be
	}
	s = fz
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(s+208) >= m.MaxMem || !guarded && uint64(s+208)|(m.MemSize.Load()-uint64(s+208+4)) >= 1<<48 {
		panic(oob{})
	}
	hu = *(*int32)(unsafe.Add(a, uint64(s+208)))
	if hu == aS {
		goto bg
	}
	if !guarded && uint64(s+1104)|(m.MemSize.Load()-uint64(s+1104+8)) >= 1<<48 {
		panic(oob{})
	}
	fA = *(*int64)(unsafe.Add(a, uint64(s+1104)))
	if fA == 0 {
		goto bh
	}
	fB = fA - 1104
	if fB != 0 {
		s = fB
		goto bf
	}
	t = 0
j:
	bS = *(*int64)(unsafe.Add(a, uint64(d+256)))
	if guarded && uint64(bS+4) >= m.MaxMem || !guarded && uint64(bS+4)|(m.MemSize.Load()-uint64(bS+4+2)) >= 1<<48 {
		panic(oob{})
	}
	hx = int32(*(*uint16)(unsafe.Add(a, uint64(bS+4))))
	if hx != 2 {
		am = dQ
		i = t
		dl = 0
		goto O
	}
	if t != 0 {
		goto bi
	}
bj:
	am = dQ
	i = t
	dl = O + 12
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
	hy = int32(*(*uint8)(unsafe.Add(a, uint64(i+160))))
	if hy&1 == 0 {
		V = i
		goto e
	}
	if guarded && uint64(d+484) >= m.MaxMem || !guarded && uint64(d+484)|(m.MemSize.Load()-uint64(d+484+4)) >= 1<<48 {
		panic(oob{})
	}
	hz = *(*int32)(unsafe.Add(a, uint64(d+484)))
	if guarded && uint64(d+312) >= m.MaxMem || !guarded && uint64(d+312)|(m.MemSize.Load()-uint64(d+312+4)) >= 1<<48 {
		panic(oob{})
	}
	hA = *(*int32)(unsafe.Add(a, uint64(d+312)))
	hB = *(*int32)(unsafe.Add(a, uint64(d+480)))
	dm = 0
	*(*int64)(unsafe.Add(a, uint64(c)+64)) = dm
	*(*int32)(unsafe.Add(a, uint64(c)+60)) = hB
	*(*int32)(unsafe.Add(a, uint64(c)+56)) = 0
	*(*int32)(unsafe.Add(a, uint64(c)+52)) = hA
	*(*int32)(unsafe.Add(a, uint64(c)+48)) = hz
	*(*int64)(unsafe.Add(a, uint64(c)+40)) = dm
	if !guarded && uint64(l1+72)|(m.MemSize.Load()-uint64(l1+72+8)) >= 1<<48 {
		panic(oob{})
	}
	kp = *(*int64)(unsafe.Add(a, uint64(l1+72)))
	if kp != dm {
		goto bk
	}
bl:
	dV = hq & 64
	bT = d + 1000
	dW = *(*int32)(unsafe.Add(a, uint64(bT)))
	bU = d + 1300
	if !guarded && uint64(bU)|(m.MemSize.Load()-uint64(bU+4)) >= 1<<48 {
		panic(oob{})
	}
	hD = *(*int32)(unsafe.Add(a, uint64(bU)))
	cC = dW - hD + 20
	bV = i + 164
	if !guarded && uint64(bV)|(m.MemSize.Load()-uint64(bV+2)) >= 1<<48 {
		panic(oob{})
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint64(bV))))
	ah = d + 256
	if guarded && uint64(ah) >= m.MaxMem || !guarded && uint64(ah)|(m.MemSize.Load()-uint64(ah+8)) >= 1<<48 {
		panic(oob{})
	}
	bW = *(*int64)(unsafe.Add(a, uint64(ah)))
	if guarded && uint64(bW+4) >= m.MaxMem || !guarded && uint64(bW+4)|(m.MemSize.Load()-uint64(bW+4+2)) >= 1<<48 {
		panic(oob{})
	}
	hE = int32(*(*uint16)(unsafe.Add(a, uint64(bW+4))))
	if hE == 3 {
		goto bm
	}
	cD = 0
bn:
	a3 = i + 56
	if guarded && uint64(a3) >= m.MaxMem || !guarded && uint64(a3)|(m.MemSize.Load()-uint64(a3+4)) >= 1<<48 {
		panic(oob{})
	}
	hF = *(*int32)(unsafe.Add(a, uint64(a3)))
	dX = cD + hF + 4
	if aR&255 != 0 {
		goto bo
	}
	dY = dX
bp:
	hG = int32(*(*uint8)(unsafe.Add(a, uint64(l1+68))))
	if hG&64 == 0 {
		goto bq
	}
	fH = fw
br:
	if uint32(cC) <= uint32(dX) {
		goto bs
	}
	cE = dY
bt:
	bX = d + 1312
	if !guarded && uint64(bX)|(m.MemSize.Load()-uint64(bX+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(bX))) = 0
	bY = d + 332
	a4 = d + 992
	fI = d + 1256
	dZ = 8
	fJ = d + 1004
	cF = dW
	T = cB
	x = cB
	y = cB
	ds = fH
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*int64)(unsafe.Add(a, uint64(d+984)))
	d0 = *(*int32)(unsafe.Add(a, uint64(a4)))
	d1 = *(*int32)(unsafe.Add(a, uint64(d+996)))
	aU = base.I32_div_u_s(d0, d1)
	if guarded && uint64(bZ+base.I64_extend_i32_u(aU)<<3) >= m.MaxMem || !guarded && uint64(bZ+base.I64_extend_i32_u(aU)<<3)|(m.MemSize.Load()-uint64(bZ+base.I64_extend_i32_u(aU)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	ku = *(*int64)(unsafe.Add(a, uint64(bZ+base.I64_extend_i32_u(aU)<<3)))
	e = ku + base.I64_extend_i32_u((d0-d1*aU)*cF)
	kv = m.G0
	A = kv - 32
	m.G0 = A
	fK = int64(*(*uint32)(unsafe.Add(a, uint64(d+1296))))
	if uint64(fK) <= 2 {
		goto bu
	}
	fL = 961773
	fM = 0
	m.StepsLeft = b - 1
	Fn322(m, fL, 449, 962348, fM)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(A+16) >= m.MaxMem || !guarded && uint64(A+16)|(m.MemSize.Load()-uint64(A+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(A+16))) = 962380
	if guarded && uint64(A) >= m.MaxMem || !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(A)+8)) = 450
	*(*int64)(unsafe.Add(a, uint64(A))) = fL
	m.StepsLeft = b - 1
	Fn1400(m, 961744, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn319(m, 961812, fM)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	m.StepsLeft = b - 1
	Fn1321(m, X)
	a = m.M
	b = m.StepsLeft
	goto ba
bb:
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+80)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = -16
	kg = 0
	fx = m.G1
	kh = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(X))), base.Ui64(fx), base.Ui64(kg)))
	if kh != fx {
		goto bv
	}
bw:
	K = c
	goto c
bv:
	m.StepsLeft = b - 1
	Fn1324(m, X)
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
	dN = m.G2
	m.G2 = 0
	bK = m.G1
	if guarded && uint64(bK+12) >= m.MaxMem || !guarded && uint64(bK+12)|(m.MemSize.Load()-uint64(bK+12+4)) >= 1<<48 {
		panic(oob{})
	}
	bL = int64(*(*uint32)(unsafe.Add(a, uint64(bK+12))))
	if guarded && uint64(bL<<3+11969776) >= m.MaxMem || !guarded && uint64(bL<<3+11969776)|(m.MemSize.Load()-uint64(bL<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	ki = *(*int64)(unsafe.Add(a, uint64(bL<<3+11969776)))
	if guarded && uint64(aw+1224) >= m.MaxMem || !guarded && uint64(aw+1224)|(m.MemSize.Load()-uint64(aw+1224+8)) >= 1<<48 {
		panic(oob{})
	}
	kj = *(*int64)(unsafe.Add(a, uint64(aw+1224)))
	a1 = ki + kj
	if guarded && uint64(a1) >= m.MaxMem || !guarded && uint64(a1)|(m.MemSize.Load()-uint64(a1+4)) >= 1<<48 {
		panic(oob{})
	}
	hr = *(*int32)(unsafe.Add(a, uint64(a1)))
	dO = 1
	*(*int32)(unsafe.Add(a, uint64(a1))) = hr + dO
	if dN != dO {
		goto R
	}
	bM = m.G3
	if guarded && uint64(bM) >= m.MaxMem || !guarded && uint64(bM)|(m.MemSize.Load()-uint64(bM+4)) >= 1<<48 {
		panic(oob{})
	}
	hs = *(*int32)(unsafe.Add(a, uint64(bM)))
	if hs == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn163(m)
	a = m.M
	b = m.StepsLeft
Q:
	ht = int32(*(*uint16)(unsafe.Add(a, uint64(d+1270))))
	am = ht
	i = aw
	dl = 0
	goto O
R:
	m.G2 = dN
	goto Q
bd:
	t = 0
	goto j
be:
	t = 0
	goto j
bg:
	dR = m.G2
	m.G2 = 0
	bP = m.G1
	if guarded && uint64(bP+12) >= m.MaxMem || !guarded && uint64(bP+12)|(m.MemSize.Load()-uint64(bP+12+4)) >= 1<<48 {
		panic(oob{})
	}
	bQ = int64(*(*uint32)(unsafe.Add(a, uint64(bP+12))))
	if guarded && uint64(bQ<<3+11969776) >= m.MaxMem || !guarded && uint64(bQ<<3+11969776)|(m.MemSize.Load()-uint64(bQ<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	kl = *(*int64)(unsafe.Add(a, uint64(bQ<<3+11969776)))
	if !guarded && uint64(s+1224)|(m.MemSize.Load()-uint64(s+1224+8)) >= 1<<48 {
		panic(oob{})
	}
	km = *(*int64)(unsafe.Add(a, uint64(s+1224)))
	a2 = kl + km
	if guarded && uint64(a2) >= m.MaxMem || !guarded && uint64(a2)|(m.MemSize.Load()-uint64(a2+4)) >= 1<<48 {
		panic(oob{})
	}
	hv = *(*int32)(unsafe.Add(a, uint64(a2)))
	dS = 1
	*(*int32)(unsafe.Add(a, uint64(a2))) = hv + dS
	if dR != dS {
		goto S
	}
	bR = m.G3
	if guarded && uint64(bR) >= m.MaxMem || !guarded && uint64(bR)|(m.MemSize.Load()-uint64(bR+4)) >= 1<<48 {
		panic(oob{})
	}
	hw = *(*int32)(unsafe.Add(a, uint64(bR)))
	if hw == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn163(m)
	a = m.M
	b = m.StepsLeft
	t = s
	goto j
bh:
	t = 0
	goto j
S:
	m.G2 = dR
	t = s
	goto j
bi:
	kn = int64(*(*int32)(unsafe.Add(a, uint64(l1+8))))
	if guarded && uint64(t+768) >= m.MaxMem || !guarded && uint64(t+768)|(m.MemSize.Load()-uint64(t+768+1)) >= 1<<48 {
		panic(oob{})
	}
	ko = int64(*(*uint8)(unsafe.Add(a, uint64(t+768))))
	if uint64(kn) < uint64(ko+12) {
		V = t
		goto e
	}
	goto bj
bk:
	fC = *(*int64)(unsafe.Add(a, uint64(l1+72)))
	if uint64(fC) < 16 {
		goto v
	}
	dn = l1 + 56
	fD = *(*int64)(unsafe.Add(a, uint64(dn)))
	if fD == 0 {
		goto v
	}
	z = fD
	do = fC
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = -22
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+8)) >= 1<<48 {
		panic(oob{})
	}
	dp = *(*int64)(unsafe.Add(a, uint64(z)))
	if uint64(dp) < 16 {
		aT = dT
		goto w
	}
	fE = *(*int64)(unsafe.Add(a, uint64(dn)))
	if uint64(fE+(do-z)) < uint64(dp) {
		aT = dT
		goto w
	}
	if !guarded && uint64(z+8)|(m.MemSize.Load()-uint64(z+8+4)) >= 1<<48 {
		panic(oob{})
	}
	hC = *(*int32)(unsafe.Add(a, uint64(z+8)))
	if hC == 1 {
		goto by
	}
	fF = dp
	dq = do
	fG = fE
bz:
	dr = z + (fF+7)&-8
	if uint64(dq) < uint64(dr-fG+16) {
		goto v
	}
	if dr != 0 {
		z = dr
		do = dq
		goto bx
	}
v:
	aT = 0
w:
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = aT
	if aT != 0 {
		V = i
		goto e
	}
	goto bl
by:
	m.StepsLeft = b - 1
	dU = Fn11483(m, d, z, c+40)
	a = m.M
	b = m.StepsLeft
	if dU != 0 {
		aT = dU
		goto w
	}
	kq = *(*int64)(unsafe.Add(a, uint64(dn)))
	kr = *(*int64)(unsafe.Add(a, uint64(l1+72)))
	ks = *(*int64)(unsafe.Add(a, uint64(z)))
	fF = ks
	dq = kr
	fG = kq
	goto bz
bm:
	cD = W
	goto bn
bo:
	dY = cC
	goto bp
bq:
	kt = *(*int64)(unsafe.Add(a, uint64(d+472)))
	fH = kt
	goto br
bs:
	cE = cC
	goto bt
a:
	kZ = *(*int64)(unsafe.Add(a, uint64(fI)))
	if kZ&8 == 0 {
		goto bA
	}
	cZ = 0
	k0 = m.G0
	F = k0 - 32
	m.G0 = F
	gz = int64(*(*uint32)(unsafe.Add(a, uint64(d+1296))))
	if uint64(gz) <= 2 {
		goto bB
	}
	gA = 961773
	gB = 0
	m.StepsLeft = b - 1
	Fn322(m, gA, 422, 962348, gB)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(F+16) >= m.MaxMem || !guarded && uint64(F+16)|(m.MemSize.Load()-uint64(F+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(F+16))) = 962514
	if guarded && uint64(F) >= m.MaxMem || !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(F)+8)) = 423
	*(*int64)(unsafe.Add(a, uint64(F))) = gA
	m.StepsLeft = b - 1
	Fn1400(m, 961744, F)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn319(m, 961812, gB)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
T:
	iU = *(*int32)(unsafe.Add(a, uint64(bT)))
	cF = iU
	T = eI
	x = eJ
	y = eK
	ds = gy
	goto P
bC:
	if guarded && uint64(C) >= m.MaxMem || !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(C))) = 962576
	if !guarded && uint64(C+24)|(m.MemSize.Load()-uint64(C+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(C+24))) = e
	*(*int64)(unsafe.Add(a, uint64(C+16))) = d
	gr = C + 12
	iK = 3
	*(*uint8)(unsafe.Add(a, uint64(gr))) = uint8(iK)
	eA = 1
	*(*int32)(unsafe.Add(a, uint64(C+8))) = eA
	cW = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(bY))), base.Ui32(eA)))
	if cW == 0 {
		goto bD
	}
	eB = 1
	if 0 <= cW+eB|cW {
		goto bE
	}
	eC = eB
bF:
	m.StepsLeft = b - 1
	Fn8312(m, bY, eC)
	a = m.M
	b = m.StepsLeft
bE:
	b9 = *(*int64)(unsafe.Add(a, uint64(R)))
	ca = int64(*(*uint32)(unsafe.Add(a, uint64(aD))))
	if guarded && uint64(b9+ca+40) >= m.MaxMem || !guarded && uint64(b9+ca+40)|(m.MemSize.Load()-uint64(b9+ca+40+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b9+ca+40))) = C
	kS = *(*int64)(unsafe.Add(a, uint64(R)))
	kT = int64(*(*uint32)(unsafe.Add(a, uint64(aD))))
	bh = kS + kT
	if guarded && uint64(bh) >= m.MaxMem || !guarded && uint64(bh)|(m.MemSize.Load()-uint64(bh+1)) >= 1<<48 {
		panic(oob{})
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint64(bh))))
	iM = int32(*(*uint8)(unsafe.Add(a, uint64(gr))))
	iN = iL | iM
	*(*uint8)(unsafe.Add(a, uint64(bh))) = uint8(iN)
	cX = 2
	kU = m.G0
	D = kU - 32
	m.G0 = D
	gs = int64(*(*uint32)(unsafe.Add(a, uint64(d+1296))))
	if uint64(gs) <= 2 {
		goto bG
	}
	gt = 961773
	gu = 0
	m.StepsLeft = b - 1
	Fn322(m, gt, 422, 962348, gu)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(D+16) >= m.MaxMem || !guarded && uint64(D+16)|(m.MemSize.Load()-uint64(D+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(D+16))) = 962514
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(D)+8)) = 423
	*(*int64)(unsafe.Add(a, uint64(D))) = gt
	m.StepsLeft = b - 1
	Fn1400(m, 961744, D)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn319(m, 961812, gu)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
U:
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = ey
	av = ez
	aP = gq
	goto m
x:
	if p != 0 {
		goto bH
	}
	kQ = *(*int64)(unsafe.Add(a, uint64(ah)))
	m.StepsLeft = b - 1
	Fn14390(m, f, kQ)
	a = m.M
	b = m.StepsLeft
n:
	if !guarded && m.MemSize.Load() < uint64(_consts[89]) {
		panic(oob{})
	}
	kR = *(*int64)(unsafe.Add(a, _consts[130]))
	m.StepsLeft = b - 1
	C = Fn3269(m, kR, 3264, 32)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		goto bC
	}
	if T <= 0 {
		goto bI
	}
	ex = T
bJ:
	ey = ex
	gq = f
	ez = 1
	goto U
y:
	l = -90
	n = cU
	o = cV
	j = dz
	goto a
V:
	*(*uint16)(unsafe.Add(a, uint64(f+129))) = uint16(ej)
	aD = f + 184
	R = f + 192
	ab = *(*int32)(unsafe.Add(a, uint64(c)+52))
	if ab == 0 {
		goto o
	}
	b2 = *(*int64)(unsafe.Add(a, uint64(f+24)))
	if !guarded && uint64(R)|(m.MemSize.Load()-uint64(R+8)) >= 1<<48 {
		panic(oob{})
	}
	kB = *(*int64)(unsafe.Add(a, uint64(R)))
	kC = int64(*(*uint32)(unsafe.Add(a, uint64(aD))))
	f4 = kB + kC
	a9 = f4 + 3
	if guarded && uint64(a9) >= m.MaxMem || !guarded && uint64(a9)|(m.MemSize.Load()-uint64(a9+1)) >= 1<<48 {
		panic(oob{})
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint64(a9))))
	h8 = h7 | (int32(uint32(ab)>>15)&8 | (ab&3 | int32(uint32(ab)>>2)&64))
	*(*uint8)(unsafe.Add(a, uint64(a9))) = uint8(h8)
	if ab&262915 == 0 {
		goto o
	}
	if ab&128 == 0 {
		goto o
	}
	b3 = f4 + 28
	if b3 == 0 {
		goto o
	}
	if ab < 0 {
		goto bK
	}
	if guarded && uint64(b2+444) >= m.MaxMem || !guarded && uint64(b2+444)|(m.MemSize.Load()-uint64(b2+444+4)) >= 1<<48 {
		panic(oob{})
	}
	ia = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(b2+444))), base.Ui32(int32(1))))
	ek = ia
bL:
	if !guarded && uint64(b3)|(m.MemSize.Load()-uint64(b3+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b3))) = ek
o:
	aE = f + 200
	if !guarded && uint64(aE)|(m.MemSize.Load()-uint64(aE+8)) >= 1<<48 {
		panic(oob{})
	}
	kD = *(*int64)(unsafe.Add(a, uint64(aE)))
	f5 = kD + base.I64_extend_i32_u(cP)
	*(*int64)(unsafe.Add(a, uint64(aE))) = f5
	f6 = f + 180
	ib = *(*int32)(unsafe.Add(a, uint64(f6)))
	*(*int32)(unsafe.Add(a, uint64(f6))) = ib + cP
	kE = *(*int64)(unsafe.Add(a, uint64(R)))
	kF = f5 - kE
	*(*uint16)(unsafe.Add(a, uint64(f+172))) = uint16(kF)
	if guarded && uint64(b1+4) >= m.MaxMem || !guarded && uint64(b1+4)|(m.MemSize.Load()-uint64(b1+4+2)) >= 1<<48 {
		panic(oob{})
	}
	ic = int32(*(*uint16)(unsafe.Add(a, uint64(b1+4))))
	if ic == 2 {
		goto bM
	}
	if k == 0 {
		goto bN
	}
	f8 = f + 200
	kG = *(*int64)(unsafe.Add(a, uint64(f8)))
	f9 = kG - base.I64_extend_i32_u(W)
	*(*int64)(unsafe.Add(a, uint64(f8))) = f9
	ga = f + 112
	ie = *(*int32)(unsafe.Add(a, uint64(ga)))
	*(*int32)(unsafe.Add(a, uint64(ga))) = ie + W
	kH = *(*int64)(unsafe.Add(a, uint64(f+192)))
	if uint64(f9) < uint64(kH) {
		goto bO
	}
	kI = m.G0
	B = kI - 32
	m.G0 = B
	ig = *(*int32)(unsafe.Add(a, uint64(f+116)))
	if ig == 0 {
		goto bP
	}
	if guarded && uint64(B+16) >= m.MaxMem || !guarded && uint64(B+16)|(m.MemSize.Load()-uint64(B+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(B+16))) = 819456
	if guarded && uint64(B) >= m.MaxMem || !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(B)+8)) = 2649
	*(*int64)(unsafe.Add(a, uint64(B))) = 818672
	m.StepsLeft = b - 1
	Fn1400(m, 819320, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn319(m, 819358, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if guarded && uint64(a8) >= m.MaxMem || !guarded && uint64(a8)|(m.MemSize.Load()-uint64(a8+2)) >= 1<<48 {
		panic(oob{})
	}
	h6 = int32(*(*uint16)(unsafe.Add(a, uint64(a8))))
	ej = h6 & -4
	goto V
z:
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = T
	V = i
	goto e
bQ:
	if base.B2i32(cG == 1)&base.B2i32(e != 0) == 0 {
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
	if uint32(cE) < uint32(aa) {
		goto bT
	}
	hQ = *(*int32)(unsafe.Add(a, uint64(bU)))
	ea = hQ - 20
	kA = *(*int64)(unsafe.Add(a, uint64(fI)))
	if kA&4 == 0 {
		goto bU
	}
	fT = 0
	eb = -22
	hR = base.B2i32(Z == 1)
	if Z == 1 {
		goto bV
	}
	fU = 18
bW:
	hS = base.B2i32(Z == 2)
	if Z == 2 {
		goto bX
	}
	fV = fU
bY:
	if Z == 1 {
		goto bZ
	}
	fW = 16
b0:
	if Z == 2 {
		goto b1
	}
	fX = fW
b2:
	hT = int32(*(*uint16)(unsafe.Add(a, uint64(d+494))))
	if hT == 2 {
		goto b3
	}
	a7 = fX
b4:
	if guarded && uint64(e+a7) >= m.MaxMem || !guarded && uint64(e+a7)|(m.MemSize.Load()-uint64(e+a7+2)) >= 1<<48 {
		panic(oob{})
	}
	cK = int32(*(*uint16)(unsafe.Add(a, uint64(e+a7))))
	if cK < ea {
		l = eb
		n = x
		o = y
		j = fT
		goto a
	}
	hU = *(*int32)(unsafe.Add(a, uint64(bT)))
	if hU-aa < cK {
		l = eb
		n = x
		o = y
		j = fT
		goto a
	}
	ec = cK
b5:
	du = 0
	if aa < 0 {
		goto b6
	}
	ai = e + base.I64_extend_i32_s(ec)
	hV = int32(*(*uint16)(unsafe.Add(a, uint64(i+60))))
	if !guarded && uint64(i+450)|(m.MemSize.Load()-uint64(i+450+2)) >= 1<<48 {
		panic(oob{})
	}
	hW = int32(*(*uint16)(unsafe.Add(a, uint64(i+450))))
	if aR == 0 {
		goto b7
	}
	ed = -22
	cL = aa - aR
	if cL < 0 {
		l = ed
		n = x
		o = y
		j = du
		goto a
	}
	if guarded && uint64(ai) >= m.MaxMem || !guarded && uint64(ai)|(m.MemSize.Load()-uint64(ai+10)) >= 1<<48 {
		panic(oob{})
	}
	hX = int32(*(*uint16)(unsafe.Add(a, uint64(ai)+8)))
	*(*uint16)(unsafe.Add(a, uint64(c)+32)) = uint16(hX)
	fY = *(*int64)(unsafe.Add(a, uint64(ai)))
	*(*int64)(unsafe.Add(a, uint64(c)+24)) = fY
	if base.I32_wrap_i64(fY)&1 == 0 {
		goto b8
	}
	hZ = int32(*(*uint16)(unsafe.Add(a, uint64(c)+30)))
	h0 = int32(*(*uint16)(unsafe.Add(a, uint64(c)+32)))
	cM = hZ + h0 + 2
	ee = int32(*(*uint16)(unsafe.Add(a, uint64(c)+26)))
	if uint32(cM) <= uint32(ee) {
		cN = ee
		goto Y
	}
	*(*uint16)(unsafe.Add(a, uint64(c)+26)) = uint16(cM)
	cN = cM
Y:
	ef = cN & 65535
	if uint32(cL) < uint32(ef) {
		l = ed
		n = x
		o = y
		j = du
		goto a
	}
	aj = ai + base.I64_extend_i32_u(aR)
	cO = ef
	L = cL
	p = 1
b9:
	if T^2147483647 < L {
		goto z
	}
	if W < cO {
		goto ca
	}
	k = W
cb:
	by = k - W
	cP = (hV+W)&131056 + 16
	fZ = 0
	m.StepsLeft = b - 1
	f = Fn11482(m, d, base.I64_extend_i32_s(by)+base.I64_extend_i32_u(hW+cP+20), fZ, int32(uint32(dV)>>6), c+76, 0)
	a = m.M
	b = m.StepsLeft
	if f == fZ {
		goto cc
	}
	b1 = *(*int64)(unsafe.Add(a, uint64(ah)))
	if am != 768 {
		goto cd
	}
ce:
	if guarded && uint64(f+16) >= m.MaxMem || !guarded && uint64(f+16)|(m.MemSize.Load()-uint64(f+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f+16))) = i
	h1 = *(*int32)(unsafe.Add(a, uint64(c)+60))
	if !guarded && uint64(f+136)|(m.MemSize.Load()-uint64(f+136+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(f+136))) = h1
	h2 = *(*int32)(unsafe.Add(a, uint64(c)+48))
	if !guarded && uint64(f+156)|(m.MemSize.Load()-uint64(f+156+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(f+156))) = h2
	f1 = *(*int64)(unsafe.Add(a, uint64(c)+40))
	eh = int32(*(*uint8)(unsafe.Add(a, uint64(d+613))))
	switch eh {
	case 0, 1:
		ei = eh
		goto Z
	default:
	case 11:
		goto cf
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[131]) {
		panic(oob{})
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if h3 == 0 {
		goto cg
	}
ch:
	*(*int64)(unsafe.Add(a, uint64(f+32))) = 0
	a8 = f + 129
	goto W
bu:
	switch base.I32_wrap_i64(fK) - 1 {
	case 0:
		goto ci
	case 1:
		goto cj
	default:
	}
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	kw = *(*int64)(unsafe.Add(a, uint64(e)))
	cG = base.I32_wrap_i64(kw)
aa:
	m.G0 = A + 32
	goto bQ
cj:
	if guarded && uint64(e+20) >= m.MaxMem || !guarded && uint64(e+20)|(m.MemSize.Load()-uint64(e+20+4)) >= 1<<48 {
		panic(oob{})
	}
	hI = *(*int32)(unsafe.Add(a, uint64(e+20)))
	cG = hI
	goto aa
ci:
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+4)) >= 1<<48 {
		panic(oob{})
	}
	hH = *(*int32)(unsafe.Add(a, uint64(e)))
	cG = hH
	goto aa
bR:
	if dV != 0 {
		goto z
	}
	d2 = 0
	a5 = *(*int64)(unsafe.Add(a, uint64(d+1024)))
	if a5 == 0 {
		d7 = d2
		goto ck
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[133]) {
		panic(oob{})
	}
	kx = int64(*(*uint16)(unsafe.Add(a, _consts[41])))
	fN = 0
	cH = d2
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int64(-1) << (uint(fN) % 64) & kx
	if ax != 0 {
		goto cm
	}
	d6 = cH
cn:
	d7 = d6
ck:
	if d7 == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	dt = Fn1205(m, bX, ds, 1)
	a = m.M
	b = m.StepsLeft
	if 0 < dt {
		eI = T
		eJ = x
		eK = y
		gy = dt
		goto T
	}
	if dt == 0 {
		goto co
	}
	d8 = -512
cp:
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = d8
	V = i
	goto e
cm:
	hJ = base.B2i32(ax&255 == 0)
	if ax&255 == 0 {
		goto cq
	}
	ay = ax
cr:
	hK = base.B2i32(ay&15 == 0)
	if ay&15 == 0 {
		goto cs
	}
	az = ay
ct:
	hL = base.B2i32(az&3 == 0)
	if az&3 == 0 {
		goto cu
	}
	fO = az
cv:
	if ax&255 == 0 {
		goto cw
	}
	cI = 0
cx:
	if ay&15 == 0 {
		goto cy
	}
	cJ = cI
cz:
	if az&3 == 0 {
		goto cA
	}
	d3 = cJ
cB:
	d4 = base.I32_wrap_i64(fO)&1 | d3 ^ 1
	a6 = base.I64_extend_i32_u(d4)
	if guarded && uint64(a6<<3+11969776) >= m.MaxMem || !guarded && uint64(a6<<3+11969776)|(m.MemSize.Load()-uint64(a6<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	b0 = *(*int64)(unsafe.Add(a, uint64(a6<<3+11969776)))
	if guarded && uint64(b0+a5) >= m.MaxMem || !guarded && uint64(b0+a5)|(m.MemSize.Load()-uint64(b0+a5+4)) >= 1<<48 {
		panic(oob{})
	}
	hM = *(*int32)(unsafe.Add(a, uint64(b0+a5)))
	d5 = hM + cH
	if uint32(d4) < 15 {
		fN = a6 + 1
		cH = d5
		goto cl
	}
	d6 = d5
	goto cn
cq:
	ay = int64(uint64(ax) >> 8)
	goto cr
cs:
	az = int64(uint64(ay) >> 4)
	goto ct
cu:
	fO = int64(uint64(az) >> 2)
	goto cv
cw:
	cI = 8
	goto cx
cy:
	cJ = cI | 4
	goto cz
cA:
	d3 = cJ | 2
	goto cB
co:
	d8 = -110
	goto cp
bS:
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+4)) >= 1<<48 {
		panic(oob{})
	}
	hN = *(*int32)(unsafe.Add(a, uint64(e)))
	if hN == 0 {
		goto cC
	}
	fP = 0
	d9 = -22
	if !guarded && m.MemSize.Load() < uint64(_consts[132]) {
		panic(oob{})
	}
	hO = int32(*(*uint8)(unsafe.Add(a, _consts[134])))
	if hO != 0 {
		l = d9
		n = x
		o = y
		j = fP
		goto a
	}
	hP = 1
	*(*uint8)(unsafe.Add(a, _consts[134])) = uint8(hP)
	fQ = 0
	ky = m.G0
	fR = 16
	aA = ky - fR
	m.G0 = aA
	if guarded && uint64(aA) >= m.MaxMem || !guarded && uint64(aA)|(m.MemSize.Load()-uint64(aA+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aA)+8)) = fQ
	m.StepsLeft = b - 1
	Fn1424(m, 962592, fQ)
	a = m.M
	b = m.StepsLeft
	m.G0 = aA + fR
	l = d9
	n = x
	o = y
	j = fP
	goto a
cC:
	aB = 16
	goto X
bT:
	*(*int32)(unsafe.Add(a, uint64(c)+4)) = cE
	*(*int32)(unsafe.Add(a, uint64(c))) = aa
	kz = m.G0
	fS = 16
	aC = kz - fS
	m.G0 = aC
	if guarded && uint64(aC) >= m.MaxMem || !guarded && uint64(aC)|(m.MemSize.Load()-uint64(aC+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aC)+8)) = c
	m.StepsLeft = b - 1
	Fn1424(m, 962639, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = aC + fS
	cU = x
	cV = y
	dz = 0
	goto y
bU:
	ec = ea
	goto b5
bV:
	fU = 14
	goto bW
bX:
	fV = 26
	goto bY
bZ:
	fW = 12
	goto b0
b1:
	fX = 24
	goto b2
b3:
	a7 = fV
	goto b4
b6:
	l = aa
	n = x
	o = y
	j = du
	goto a
b7:
	aj = ai
	cO = x
	L = aa
	p = y
	goto b9
b8:
	hY = int32(*(*uint16)(unsafe.Add(a, uint64(c)+26)))
	cN = hY
	goto Y
ca:
	k = cO
	goto cb
cc:
	f0 = 0
	eg = 1
	if 0 < T {
		ey = T
		gq = f0
		ez = eg
		goto U
	}
	av = eg
	aP = f0
	goto m
cd:
	if guarded && uint64(f+168) >= m.MaxMem || !guarded && uint64(f+168)|(m.MemSize.Load()-uint64(f+168+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(f+168))) = uint16(am)
	goto ce
Z:
	*(*int64)(unsafe.Add(a, uint64(f+32))) = f1
	f3 = f + 129
	if f1 == 0 {
		a8 = f3
		goto W
	}
	h5 = int32(*(*uint16)(unsafe.Add(a, uint64(f3))))
	ej = h5&-4 | ei
	goto V
cf:
	ei = 2
	goto Z
cg:
	h4 = 1
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(h4)
	f2 = 0
	m.StepsLeft = b - 1
	Fn322(m, 962400, 4501, f2, f2)
	a = m.M
	b = m.StepsLeft
	goto ch
bK:
	h9 = *(*int32)(unsafe.Add(a, uint64(c)+56))
	ek = h9
	goto bL
ab:
	if aV < 0 {
		l = aV
		n = k
		o = p
		j = f
		goto a
	}
	iD = *(*int32)(unsafe.Add(a, uint64(a3)))
	if uint32(aV) <= uint32(iD+cD) {
		goto x
	}
	if aR != 0 {
		goto x
	}
	if !guarded && uint64(i+512)|(m.MemSize.Load()-uint64(i+512+2)) >= 1<<48 {
		panic(oob{})
	}
	iE = int32(*(*uint16)(unsafe.Add(a, uint64(i+512))))
	if iE != 1 {
		cU = k
		cV = p
		dz = f
		goto y
	}
	kO = *(*int64)(unsafe.Add(a, uint64(aE)))
	bf = *(*int64)(unsafe.Add(a, uint64(R)))
	bg = kO - bf
	*(*uint16)(unsafe.Add(a, uint64(f+174))) = uint16(bg)
	if guarded && uint64(bf+bg&65535+12) >= m.MaxMem || !guarded && uint64(bf+bg&65535+12)|(m.MemSize.Load()-uint64(bf+bg&65535+12+2)) >= 1<<48 {
		panic(oob{})
	}
	iF = int32(*(*uint16)(unsafe.Add(a, uint64(bf+bg&65535+12))))
	if iF == 129 {
		goto x
	}
	cU = k
	cV = p
	dz = f
	goto y
k:
	ge = ak & 4095
	if uint64(69632-ge) < uint64(base.I64_extend_i32_s(q)) {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint64(f+116))) = q
	dw = f + 112
	io = *(*int32)(unsafe.Add(a, uint64(dw)))
	*(*int32)(unsafe.Add(a, uint64(dw))) = io + q
	b4 = f + 208
	if !guarded && uint64(b4)|(m.MemSize.Load()-uint64(b4+4)) >= 1<<48 {
		panic(oob{})
	}
	ip = *(*int32)(unsafe.Add(a, uint64(b4)))
	*(*int32)(unsafe.Add(a, uint64(b4))) = ip + q
	cQ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(bY))), base.Ui32(q)))
	if cQ != 0 {
		goto cE
	}
	eo = 2
cF:
	m.StepsLeft = b - 1
	Fn8312(m, bY, eo)
	a = m.M
	b = m.StepsLeft
cG:
	if q != 0 {
		goto cH
	}
cI:
	iC = *(*int32)(unsafe.Add(a, uint64(dw)))
	if iC != 0 {
		aV = L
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
	ba = *(*int64)(unsafe.Add(a, uint64(i+16)))
	if ba == 0 {
		goto cJ
	}
	if guarded && uint64(ba) >= m.MaxMem || !guarded && uint64(ba)|(m.MemSize.Load()-uint64(ba+8)) >= 1<<48 {
		panic(oob{})
	}
	f7 = *(*int64)(unsafe.Add(a, uint64(ba)))
	if f7 == 0 {
		goto cK
	}
	m.StepsLeft = b - 1
	id = m.T0[f7].(func(*base.Module, int64, int64, int32, int64, int64, int32) int32)(m, f, i, (am<<(uint(dZ)%32)|int32(uint32(am&65280)>>(uint(dZ)%32)))&65535, dl, 0, L)
	a = m.M
	b = m.StepsLeft
	if 0 <= id {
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
	Fn11539(m, f, W, 823158)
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
	em = Fn11581(m, f, 0, aj, ac)
	a = m.M
	b = m.StepsLeft
	if em != 0 {
		aV = em
		goto ab
	}
	ik = int32(*(*uint16)(unsafe.Add(a, uint64(bV))))
	if uint32(ac) < uint32(ik) {
		goto cO
	}
cP:
	ak = aj + base.I64_extend_i32_u(ac)
	q = L - ac
	goto k
cQ:
	m.StepsLeft = b - 1
	Fn11539(m, f, by, 823044)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	gb = f + 180
	ih = *(*int32)(unsafe.Add(a, uint64(gb)))
	el = ih + by
	*(*int32)(unsafe.Add(a, uint64(gb))) = el
	gc = f + 112
	ii = *(*int32)(unsafe.Add(a, uint64(gc)))
	*(*int32)(unsafe.Add(a, uint64(gc))) = ii + by
	ij = *(*int32)(unsafe.Add(a, uint64(f+184)))
	if uint32(ij) < uint32(el) {
		goto cQ
	}
	m.G0 = B + 32
	goto cL
cM:
	ac = k
	goto cN
cO:
	bz = -22
	if !guarded && uint64(i+514)|(m.MemSize.Load()-uint64(i+514+1)) >= 1<<48 {
		panic(oob{})
	}
	il = int32(*(*uint8)(unsafe.Add(a, uint64(i+514))))
	if uint32(ac) < uint32(il) {
		l = bz
		n = k
		o = p
		j = f
		goto a
	}
	if guarded && uint64(i+16) >= m.MaxMem || !guarded && uint64(i+16)|(m.MemSize.Load()-uint64(i+16+8)) >= 1<<48 {
		panic(oob{})
	}
	bb = *(*int64)(unsafe.Add(a, uint64(i+16)))
	if bb == 0 {
		l = bz
		n = k
		o = p
		j = f
		goto a
	}
	if guarded && uint64(bb+32) >= m.MaxMem || !guarded && uint64(bb+32)|(m.MemSize.Load()-uint64(bb+32+8)) >= 1<<48 {
		panic(oob{})
	}
	gd = *(*int64)(unsafe.Add(a, uint64(bb+32)))
	if gd == 0 {
		l = bz
		n = k
		o = p
		j = f
		goto a
	}
	kJ = *(*int64)(unsafe.Add(a, uint64(aE)))
	m.StepsLeft = b - 1
	im = m.T0[gd].(func(*base.Module, int64, int32) int32)(m, kJ, ac)
	a = m.M
	b = m.StepsLeft
	if im == 0 {
		l = bz
		n = k
		o = p
		j = f
		goto a
	}
	goto cP
cD:
	en = -14
	m.StepsLeft = b - 1
	in = Fn15832(m, 2234792, 843636)
	a = m.M
	b = m.StepsLeft
	if in == 0 {
		l = en
		n = k
		o = p
		j = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint64(c)+16)) = 17
	dv = 16
	gf = c + dv
	kK = m.G0
	aF = kK - dv
	m.G0 = aF
	if guarded && uint64(aF) >= m.MaxMem || !guarded && uint64(aF)|(m.MemSize.Load()-uint64(aF+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aF)+8)) = gf
	m.StepsLeft = b - 1
	Fn1424(m, 962687, gf)
	a = m.M
	b = m.StepsLeft
	m.G0 = aF + dv
	l = en
	n = k
	o = p
	j = f
	goto a
cE:
	if 0 <= cQ+q|cQ {
		goto cG
	}
	eo = 1
	goto cF
cH:
	ep = 4096 - base.I32_wrap_i64(ge)
	if q < ep {
		goto cR
	}
	eq = ep
cS:
	gg = f + 126
	gh = f + 131
	dy = ak
	cR = eq
	cS = q
	cT = base.I32_wrap_i64(ak) & 4095
	dx = dy
	bA = cR
	er = cS
	es = cT
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = *(*int64)(unsafe.Add(a, uint64(R)))
	b6 = int64(*(*uint32)(unsafe.Add(a, uint64(aD))))
	if guarded && uint64(b5+b6+2) >= m.MaxMem || !guarded && uint64(b5+b6+2)|(m.MemSize.Load()-uint64(b5+b6+2+1)) >= 1<<48 {
		panic(oob{})
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint64(b5+b6+2))))
	if !guarded && m.MemSize.Load() < uint64(_consts[135]) {
		panic(oob{})
	}
	kL = *(*int64)(unsafe.Add(a, _consts[59]))
	bc = kL + int64(uint64(dx)>>6)&288230376151711680
	bd = bc + 8
	if guarded && uint64(bd) >= m.MaxMem || !guarded && uint64(bd)|(m.MemSize.Load()-uint64(bd+8)) >= 1<<48 {
		panic(oob{})
	}
	gi = *(*int64)(unsafe.Add(a, uint64(bd)))
	gj = 1
	if gi&gj == 0 {
		goto cU
	}
	Y = gi - gj
cV:
	if guarded && uint64(Y+51) >= m.MaxMem || !guarded && uint64(Y+51)|(m.MemSize.Load()-uint64(Y+51+1)) >= 1<<48 {
		panic(oob{})
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint64(Y+51))))
	eu = iq << 24
	if eu != -184549376 {
		goto cW
	}
	it = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	if it != 0 {
		goto p
	}
	iu = 1
	*(*uint8)(unsafe.Add(a, _consts[131])) = uint8(iu)
	gl = 0
	m.StepsLeft = b - 1
	Fn322(m, 962743, 2177, gl, gl)
	a = m.M
	b = m.StepsLeft
p:
	kM = *(*int64)(unsafe.Add(a, uint64(R)))
	kN = int64(*(*uint32)(unsafe.Add(a, uint64(aD))))
	U = kM + kN + base.I64_extend_i32_u(et)&255<<4
	if guarded && uint64(U+60) >= m.MaxMem || !guarded && uint64(U+60)|(m.MemSize.Load()-uint64(U+60+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(U+60))) = es
	if guarded && uint64(U+48) >= m.MaxMem || !guarded && uint64(U+48)|(m.MemSize.Load()-uint64(U+48+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(U+48))) = bc
	*(*int32)(unsafe.Add(a, uint64(U+56))) = bA
	if base.I32_wrap_i64(bc&1) != 0 {
		goto cX
	}
	gm = *(*int64)(unsafe.Add(a, uint64(bd)))
	gn = 1
	if gm&gn == 0 {
		goto cY
	}
	be = gm - gn
cZ:
	if guarded && uint64(be+8) >= m.MaxMem || !guarded && uint64(be+8)|(m.MemSize.Load()-uint64(be+8+1)) >= 1<<48 {
		panic(oob{})
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint64(be+8))))
	if iy&2 == 0 {
		goto ac
	}
	iz = int32(*(*uint8)(unsafe.Add(a, uint64(gg))))
	iA = iz | 64
	*(*uint8)(unsafe.Add(a, uint64(gg))) = uint8(iA)
ac:
	b7 = *(*int64)(unsafe.Add(a, uint64(R)))
	b8 = int64(*(*uint32)(unsafe.Add(a, uint64(aD))))
	iB = et + 1
	if guarded && uint64(b7+b8+2) >= m.MaxMem || !guarded && uint64(b7+b8+2)|(m.MemSize.Load()-uint64(b7+b8+2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b7+b8+2))) = uint8(iB)
	ev = 4096
	bB = er - bA
	if ev <= bB {
		goto c0
	}
	ew = bB
c1:
	if bB != 0 {
		dy = dx + base.I64_extend_i32_s(bA)
		cR = ew
		cS = bB
		cT = 0
		dx = dy
		bA = cR
		er = cS
		es = cT
		goto cT
	}
	goto cI
cR:
	eq = q
	goto cS
c2:
	if !guarded && uint64(Y+52)|(m.MemSize.Load()-uint64(Y+52+4)) >= 1<<48 {
		panic(oob{})
	}
	iv = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(Y+52))), base.Ui32(int32(1))))
	goto p
cU:
	Y = bc
	goto cV
cW:
	if eu != -134217728 {
		goto c2
	}
	ir = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if ir != 0 {
		goto p
	}
	is = 1
	*(*uint8)(unsafe.Add(a, _consts[136])) = uint8(is)
	gk = 0
	m.StepsLeft = b - 1
	Fn322(m, 962743, 2179, gk, gk)
	a = m.M
	b = m.StepsLeft
	goto p
cX:
	iw = int32(*(*uint8)(unsafe.Add(a, uint64(gh))))
	ix = iw | 1
	*(*uint8)(unsafe.Add(a, uint64(gh))) = uint8(ix)
	goto ac
cY:
	be = bc
	goto cZ
c0:
	ew = ev
	goto c1
bH:
	m.StepsLeft = b - 1
	iG = Fn14389(m, f, c+24)
	a = m.M
	b = m.StepsLeft
	if iG != 0 {
		goto c3
	}
	kP = *(*int64)(unsafe.Add(a, uint64(ah)))
	m.StepsLeft = b - 1
	Fn14390(m, f, kP)
	a = m.M
	b = m.StepsLeft
	gp = f + 168
	iH = int32(*(*uint16)(unsafe.Add(a, uint64(gp))))
	if iH != 0 {
		goto n
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint64(c)+25)))
	an = iI&127 - 1
	if 4 < uint32(an) {
		goto n
	}
	if int32(base.Ui32(int32(29))>>(uint(an)%32))&1 == 0 {
		goto n
	}
	if guarded && uint64(base.I64_extend_i32_s(an)<<1) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(an)<<1)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(an)<<1+int64(_consts[137]))) >= 1<<48 {
		panic(oob{})
	}
	iJ = int32(*(*uint16)(unsafe.Add(a, uint64(base.I64_extend_i32_s(an)<<1)+uint64(_consts[138]))))
	*(*uint16)(unsafe.Add(a, uint64(gp))) = uint16(iJ)
	goto n
c3:
	l = -22
	n = k
	o = 1
	j = f
	goto a
bI:
	ex = -12
	goto bJ
bD:
	eC = 2
	goto bF
c4:
	eD = m.G2
	m.G2 = 0
	cb = m.G1
	if guarded && uint64(cb+12) >= m.MaxMem || !guarded && uint64(cb+12)|(m.MemSize.Load()-uint64(cb+12+4)) >= 1<<48 {
		panic(oob{})
	}
	cc = int64(*(*uint32)(unsafe.Add(a, uint64(cb+12))))
	if guarded && uint64(cc<<3+11969776) >= m.MaxMem || !guarded && uint64(cc<<3+11969776)|(m.MemSize.Load()-uint64(cc<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	kV = *(*int64)(unsafe.Add(a, uint64(cc<<3+11969776)))
	kW = *(*int64)(unsafe.Add(a, uint64(d+1024)))
	bi = kV + kW
	if guarded && uint64(bi) >= m.MaxMem || !guarded && uint64(bi)|(m.MemSize.Load()-uint64(bi+4)) >= 1<<48 {
		panic(oob{})
	}
	iO = *(*int32)(unsafe.Add(a, uint64(bi)))
	eE = 1
	*(*int32)(unsafe.Add(a, uint64(bi))) = iO + eE
	if eD != eE {
		goto ad
	}
	cd = m.G3
	if guarded && uint64(cd) >= m.MaxMem || !guarded && uint64(cd)|(m.MemSize.Load()-uint64(cd+4)) >= 1<<48 {
		panic(oob{})
	}
	iP = *(*int32)(unsafe.Add(a, uint64(cd)))
	if iP == 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn163(m)
	a = m.M
	b = m.StepsLeft
c5:
	m.StepsLeft = b - 1
	ao = Fn14392(m, d, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = ao
	if ao != 0 {
		goto c6
	}
c7:
	eG = *(*int32)(unsafe.Add(a, uint64(a4)))
	iT = *(*int32)(unsafe.Add(a, uint64(fJ)))
	if eG != iT {
		goto c8
	}
	eH = 0
c9:
	*(*int32)(unsafe.Add(a, uint64(a4))) = eH
	eI = aV + T
	eJ = k
	eK = p
	gy = ds
	goto T
A:
	m.G0 = D + 32
	goto c4
da:
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e))) = base.I64_extend_i32_s(cX)
	goto A
bG:
	switch base.I32_wrap_i64(gs) - 1 {
	case 0:
		goto db
	case 1:
	default:
		goto da
	}
	if guarded && uint64(e+20) >= m.MaxMem || !guarded && uint64(e+20)|(m.MemSize.Load()-uint64(e+20+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e+20))) = cX
	goto A
db:
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e))) = cX
	goto A
ad:
	m.G2 = eD
	goto c5
c6:
	if 0 < ao {
		goto dc
	}
dd:
	kX = m.G0
	E = kX - 32
	m.G0 = E
	gv = int64(*(*uint32)(unsafe.Add(a, uint64(d+1296))))
	if uint64(gv) <= 2 {
		goto de
	}
	gw = 961773
	gx = 0
	m.StepsLeft = b - 1
	Fn322(m, gw, 449, 962348, gx)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(E+16) >= m.MaxMem || !guarded && uint64(E+16)|(m.MemSize.Load()-uint64(E+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(E+16))) = 962380
	if guarded && uint64(E) >= m.MaxMem || !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(E)+8)) = 450
	*(*int64)(unsafe.Add(a, uint64(E))) = gw
	m.StepsLeft = b - 1
	Fn1400(m, 961744, E)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn319(m, 961812, gx)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = 0
	goto c7
dc:
	iQ = base.B2i32(ao == 2)
	if ao == 2 {
		goto df
	}
	eF = -105
dg:
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = eF
	if ao == 2 {
		goto ae
	}
	goto dd
df:
	eF = 0
	goto dg
dh:
	if cY != 0 {
		goto ae
	}
	av = 1
	aP = 0
	goto m
de:
	switch base.I32_wrap_i64(gv) - 1 {
	case 0:
		goto di
	case 1:
		goto dj
	default:
	}
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	kY = *(*int64)(unsafe.Add(a, uint64(e)))
	cY = base.I32_wrap_i64(kY)
af:
	m.G0 = E + 32
	goto dh
dj:
	if guarded && uint64(e+20) >= m.MaxMem || !guarded && uint64(e+20)|(m.MemSize.Load()-uint64(e+20+4)) >= 1<<48 {
		panic(oob{})
	}
	iS = *(*int32)(unsafe.Add(a, uint64(e+20)))
	cY = iS
	goto af
di:
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+4)) >= 1<<48 {
		panic(oob{})
	}
	iR = *(*int32)(unsafe.Add(a, uint64(e)))
	cY = iR
	goto af
c8:
	eH = eG + 1
	goto c9
bA:
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = l
	av = 4
	aP = j
	goto m
dk:
	eL = *(*int32)(unsafe.Add(a, uint64(a4)))
	iV = *(*int32)(unsafe.Add(a, uint64(fJ)))
	if eL != iV {
		goto dl
	}
	eM = 0
dm:
	*(*int32)(unsafe.Add(a, uint64(a4))) = eM
	if j == 0 {
		goto B
	}
	aG = j + 212
	if guarded && uint64(aG) >= m.MaxMem || !guarded && uint64(aG)|(m.MemSize.Load()-uint64(aG+4)) >= 1<<48 {
		panic(oob{})
	}
	iW = *(*int32)(unsafe.Add(a, uint64(aG)))
	if iW == 1 {
		goto ag
	}
	eN = 1
	eO = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(aG))), base.Ui32(eN)))
	if eO == eN {
		goto ag
	}
	if 0 < eO {
		goto B
	}
	m.StepsLeft = b - 1
	Fn8312(m, aG, 3)
	a = m.M
	b = m.StepsLeft
dn:
	iX = *(*int32)(unsafe.Add(a, uint64(bT)))
	cF = iX
	x = n
	y = o
	goto P
C:
	m.G0 = F + 32
	goto dk
do:
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e))) = base.I64_extend_i32_s(cZ)
	goto C
bB:
	switch base.I32_wrap_i64(gz) - 1 {
	case 0:
		goto dp
	case 1:
	default:
		goto do
	}
	if guarded && uint64(e+20) >= m.MaxMem || !guarded && uint64(e+20)|(m.MemSize.Load()-uint64(e+20+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e+20))) = cZ
	goto C
dp:
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e))) = cZ
	goto C
dl:
	eM = eL + 1
	goto dm
B:
	goto dn
ag:
	m.StepsLeft = b - 1
	Fn11545(m, j)
	a = m.M
	b = m.StepsLeft
	goto B
b:
	fq = m.G2
	m.G2 = 0
	cv = m.G1
	if guarded && uint64(cv+12) >= m.MaxMem || !guarded && uint64(cv+12)|(m.MemSize.Load()-uint64(cv+12+4)) >= 1<<48 {
		panic(oob{})
	}
	cw = int64(*(*uint32)(unsafe.Add(a, uint64(cv+12))))
	if guarded && uint64(cw<<3+11969776) >= m.MaxMem || !guarded && uint64(cw<<3+11969776)|(m.MemSize.Load()-uint64(cw<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	lv = *(*int64)(unsafe.Add(a, uint64(cw<<3+11969776)))
	if guarded && uint64(w+1224) >= m.MaxMem || !guarded && uint64(w+1224)|(m.MemSize.Load()-uint64(w+1224+8)) >= 1<<48 {
		panic(oob{})
	}
	lw = *(*int64)(unsafe.Add(a, uint64(w+1224)))
	bw = lv + lw
	if guarded && uint64(bw) >= m.MaxMem || !guarded && uint64(bw)|(m.MemSize.Load()-uint64(bw+4)) >= 1<<48 {
		panic(oob{})
	}
	j5 = *(*int32)(unsafe.Add(a, uint64(bw)))
	fr = 1
	*(*int32)(unsafe.Add(a, uint64(bw))) = j5 - fr
	if fq != fr {
		goto ah
	}
	cx = m.G3
	if guarded && uint64(cx) >= m.MaxMem || !guarded && uint64(cx)|(m.MemSize.Load()-uint64(cx+4)) >= 1<<48 {
		panic(oob{})
	}
	j6 = *(*int32)(unsafe.Add(a, uint64(cx)))
	if j6 == 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn163(m)
	a = m.M
	b = m.StepsLeft
	K = c
	goto c
au:
	if !guarded && uint64(d+1344)|(m.MemSize.Load()-uint64(d+1344+8)) >= 1<<48 {
		panic(oob{})
	}
	aI = *(*int64)(unsafe.Add(a, uint64(d+1344)))
	if aI == 0 {
		goto ai
	}
	eQ = m.G2
	m.G2 = 0
	ce = m.G1
	if guarded && uint64(ce+12) >= m.MaxMem || !guarded && uint64(ce+12)|(m.MemSize.Load()-uint64(ce+12+4)) >= 1<<48 {
		panic(oob{})
	}
	cf = int64(*(*uint32)(unsafe.Add(a, uint64(ce+12))))
	if guarded && uint64(cf<<3+11969776) >= m.MaxMem || !guarded && uint64(cf<<3+11969776)|(m.MemSize.Load()-uint64(cf<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	k1 = *(*int64)(unsafe.Add(a, uint64(cf<<3+11969776)))
	if guarded && uint64(aI+1224) >= m.MaxMem || !guarded && uint64(aI+1224)|(m.MemSize.Load()-uint64(aI+1224+8)) >= 1<<48 {
		panic(oob{})
	}
	k2 = *(*int64)(unsafe.Add(a, uint64(aI+1224)))
	bj = k1 + k2
	if guarded && uint64(bj) >= m.MaxMem || !guarded && uint64(bj)|(m.MemSize.Load()-uint64(bj+4)) >= 1<<48 {
		panic(oob{})
	}
	iY = *(*int32)(unsafe.Add(a, uint64(bj)))
	eR = 1
	*(*int32)(unsafe.Add(a, uint64(bj))) = iY + eR
	if eQ != eR {
		goto aj
	}
	cg = m.G3
	if guarded && uint64(cg) >= m.MaxMem || !guarded && uint64(cg)|(m.MemSize.Load()-uint64(cg+4)) >= 1<<48 {
		panic(oob{})
	}
	iZ = *(*int32)(unsafe.Add(a, uint64(cg)))
	if iZ == 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn163(m)
	a = m.M
	b = m.StepsLeft
ai:
	i0 = int32(*(*uint16)(unsafe.Add(a, uint64(d+1270))))
	ap = i0
	g = aI
	dA = 0
	goto J
aj:
	m.G2 = eQ
	goto ai
av:
	v = 0
	goto h
aw:
	v = 0
	goto h
ay:
	eU = m.G2
	m.G2 = 0
	cj = m.G1
	if guarded && uint64(cj+12) >= m.MaxMem || !guarded && uint64(cj+12)|(m.MemSize.Load()-uint64(cj+12+4)) >= 1<<48 {
		panic(oob{})
	}
	ck = int64(*(*uint32)(unsafe.Add(a, uint64(cj+12))))
	if guarded && uint64(ck<<3+11969776) >= m.MaxMem || !guarded && uint64(ck<<3+11969776)|(m.MemSize.Load()-uint64(ck<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	k4 = *(*int64)(unsafe.Add(a, uint64(ck<<3+11969776)))
	if !guarded && uint64(u+1224)|(m.MemSize.Load()-uint64(u+1224+8)) >= 1<<48 {
		panic(oob{})
	}
	k5 = *(*int64)(unsafe.Add(a, uint64(u+1224)))
	bk = k4 + k5
	if guarded && uint64(bk) >= m.MaxMem || !guarded && uint64(bk)|(m.MemSize.Load()-uint64(bk+4)) >= 1<<48 {
		panic(oob{})
	}
	i2 = *(*int32)(unsafe.Add(a, uint64(bk)))
	eV = 1
	*(*int32)(unsafe.Add(a, uint64(bk))) = i2 + eV
	if eU != eV {
		goto ak
	}
	cl = m.G3
	if guarded && uint64(cl) >= m.MaxMem || !guarded && uint64(cl)|(m.MemSize.Load()-uint64(cl+4)) >= 1<<48 {
		panic(oob{})
	}
	i3 = *(*int32)(unsafe.Add(a, uint64(cl)))
	if i3 == 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn163(m)
	a = m.M
	b = m.StepsLeft
	v = u
	goto h
az:
	v = 0
	goto h
ak:
	m.G2 = eU
	v = u
	goto h
aA:
	k6 = int64(*(*int32)(unsafe.Add(a, uint64(l1+8))))
	if guarded && uint64(v+768) >= m.MaxMem || !guarded && uint64(v+768)|(m.MemSize.Load()-uint64(v+768+1)) >= 1<<48 {
		panic(oob{})
	}
	k7 = int64(*(*uint8)(unsafe.Add(a, uint64(v+768))))
	if uint64(k6) < uint64(k7+12) {
		w = v
		goto b
	}
	goto aB
aC:
	gG = *(*int64)(unsafe.Add(a, uint64(l1+72)))
	if uint64(gG) < 16 {
		goto D
	}
	dC = l1 + 56
	gH = *(*int64)(unsafe.Add(a, uint64(dC)))
	if gH == 0 {
		goto D
	}
	G = gH
	dD = gG
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = -22
	if guarded && uint64(G) >= m.MaxMem || !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+8)) >= 1<<48 {
		panic(oob{})
	}
	dE = *(*int64)(unsafe.Add(a, uint64(G)))
	if uint64(dE) < 16 {
		aX = eW
		goto E
	}
	gI = *(*int64)(unsafe.Add(a, uint64(dC)))
	if uint64(gI+(dD-G)) < uint64(dE) {
		aX = eW
		goto E
	}
	if !guarded && uint64(G+8)|(m.MemSize.Load()-uint64(G+8+4)) >= 1<<48 {
		panic(oob{})
	}
	i9 = *(*int32)(unsafe.Add(a, uint64(G+8)))
	if i9 == 1 {
		goto dr
	}
	gJ = dE
	dF = dD
	gK = gI
ds:
	dG = G + (gJ+7)&-8
	if uint64(dF) < uint64(dG-gK+16) {
		goto D
	}
	if dG != 0 {
		G = dG
		dD = dF
		goto dq
	}
D:
	aX = 0
E:
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = aX
	if aX != 0 {
		w = g
		goto b
	}
	goto aD
dr:
	m.StepsLeft = b - 1
	eX = Fn11483(m, d, G, c+40)
	a = m.M
	b = m.StepsLeft
	if eX != 0 {
		aX = eX
		goto E
	}
	k9 = *(*int64)(unsafe.Add(a, uint64(dC)))
	la = *(*int64)(unsafe.Add(a, uint64(l1+72)))
	lb = *(*int64)(unsafe.Add(a, uint64(G)))
	gJ = lb
	dF = la
	gK = k9
	goto ds
t:
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = dj
	w = g
	goto b
aE:
	m.StepsLeft = b - 1
	Fn8256(m, aJ, gM)
	a = m.M
	b = m.StepsLeft
	dj = -14
	goto t
aF:
	jc = int32(*(*uint16)(unsafe.Add(a, uint64(c)+26)))
	c1 = jc
	goto L
aG:
	al = cn
	goto aH
aL:
	*(*int64)(unsafe.Add(a, uint64(l1+40))) = cn - al
	goto i
aK:
	m.StepsLeft = b - 1
	Fn8255(m, aJ, al)
	a = m.M
	b = m.StepsLeft
	goto i
aJ:
	m.StepsLeft = b - 1
	Fn8254(m, aJ, al)
	a = m.M
	b = m.StepsLeft
	goto i
aI:
	m.StepsLeft = b - 1
	Fn8253(m, aJ, al)
	a = m.M
	b = m.StepsLeft
	goto i
M:
	*(*int64)(unsafe.Add(a, uint64(l1+40))) = cn - al
	gO = l1 + 24
	lc = *(*int64)(unsafe.Add(a, uint64(gO)))
	*(*int64)(unsafe.Add(a, uint64(gO))) = lc + al
	goto i
q:
	if h == 0 {
		goto F
	}
	bv = h + 212
	if !guarded && uint64(bv)|(m.MemSize.Load()-uint64(bv+4)) >= 1<<48 {
		panic(oob{})
	}
	j4 = *(*int32)(unsafe.Add(a, uint64(bv)))
	if j4 == 1 {
		goto al
	}
	fo = 1
	fp = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(bv))), base.Ui32(fo)))
	if fp == fo {
		goto al
	}
	if 0 < fp {
		goto F
	}
	m.StepsLeft = b - 1
	Fn8312(m, bv, 3)
	a = m.M
	b = m.StepsLeft
dt:
	w = g
	goto b
d:
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = af
	goto q
am:
	if guarded && uint64(bt) >= m.MaxMem || !guarded && uint64(bt)|(m.MemSize.Load()-uint64(bt+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(bt))) = uint16(fj)
	if jf == 0 {
		goto du
	}
dv:
	if bC&255 != 0 {
		goto dw
	}
	m.StepsLeft = b - 1
	Fn14390(m, h, l0)
	a = m.M
	b = m.StepsLeft
	aO = r
r:
	m.StepsLeft = b - 1
	aZ = Fn14392(m, d, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = aZ
	if aZ != 0 {
		goto dx
	}
dy:
	fm = m.G2
	m.G2 = 0
	cs = m.G1
	if guarded && uint64(cs+12) >= m.MaxMem || !guarded && uint64(cs+12)|(m.MemSize.Load()-uint64(cs+12+4)) >= 1<<48 {
		panic(oob{})
	}
	ct = int64(*(*uint32)(unsafe.Add(a, uint64(cs+12))))
	if guarded && uint64(ct<<3+11969776) >= m.MaxMem || !guarded && uint64(ct<<3+11969776)|(m.MemSize.Load()-uint64(ct<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	lt = *(*int64)(unsafe.Add(a, uint64(ct<<3+11969776)))
	if !guarded && uint64(g+1224)|(m.MemSize.Load()-uint64(g+1224+8)) >= 1<<48 {
		panic(oob{})
	}
	lu = *(*int64)(unsafe.Add(a, uint64(g+1224)))
	bu = lt + lu
	if guarded && uint64(bu) >= m.MaxMem || !guarded && uint64(bu)|(m.MemSize.Load()-uint64(bu+4)) >= 1<<48 {
		panic(oob{})
	}
	j2 = *(*int32)(unsafe.Add(a, uint64(bu)))
	fn = 1
	*(*int32)(unsafe.Add(a, uint64(bu))) = j2 - fn
	if fm != fn {
		goto an
	}
	cu = m.G3
	if guarded && uint64(cu) >= m.MaxMem || !guarded && uint64(cu)|(m.MemSize.Load()-uint64(cu+4)) >= 1<<48 {
		panic(oob{})
	}
	j3 = *(*int32)(unsafe.Add(a, uint64(cu)))
	if j3 == 0 {
		goto an
	}
	m.StepsLeft = b - 1
	Fn163(m)
	a = m.M
	b = m.StepsLeft
	dM = c
	dk = base.I32_wrap_i64(aO)
	goto u
ao:
	if guarded && uint64(aN) >= m.MaxMem || !guarded && uint64(aN)|(m.MemSize.Load()-uint64(aN+2)) >= 1<<48 {
		panic(oob{})
	}
	jW = int32(*(*uint16)(unsafe.Add(a, uint64(aN))))
	bt = aN
	fj = jW & -4
	goto am
aN:
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = -93
	w = g
	goto b
aM:
	c2 = 0
	goto aO
aP:
	ad = aY
	goto aQ
aR:
	if guarded && uint64(g+56) >= m.MaxMem || !guarded && uint64(g+56)|(m.MemSize.Load()-uint64(g+56+4)) >= 1<<48 {
		panic(oob{})
	}
	ji = *(*int32)(unsafe.Add(a, uint64(g+56)))
	if uint64(base.I64_extend_i32_u(ji+(ad+c2)+4)) < uint64(r) {
		w = g
		goto b
	}
	goto aS
aT:
	c3 = N
	goto aU
aV:
	c4 = c3
	goto aW
aX:
	gR = base.I64_extend_i32_u(c4)
	goto aY
aZ:
	dI = gR
	goto a0
a1:
	co = r - 557056
	goto a2
dz:
	e3 = base.I32_wrap_i64(gS)
	*(*int32)(unsafe.Add(a, uint64(h+116))) = e3
	gU = h + 112
	jr = *(*int32)(unsafe.Add(a, uint64(gU)))
	*(*int32)(unsafe.Add(a, uint64(gU))) = jr + e3
	gV = *(*int64)(unsafe.Add(a, uint64(aK)))
	gW = *(*int64)(unsafe.Add(a, uint64(h+192)))
	lf = gV - gW
	*(*uint16)(unsafe.Add(a, uint64(h+172))) = uint16(lf)
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = -22
	js = int32(*(*uint16)(unsafe.Add(a, uint64(l0+4))))
	if js == 2 {
		goto dA
	}
	if ad == 0 {
		goto dB
	}
	bD = 0
	gY = gV + base.I64_extend_i32_s(bD-ad)
	*(*int64)(unsafe.Add(a, uint64(h+200))) = gY
	gZ = h + 180
	jt = *(*int32)(unsafe.Add(a, uint64(gZ)))
	*(*int32)(unsafe.Add(a, uint64(gZ))) = jt - ad
	if uint64(base.I64_extend_i32_u(ad+40)) <= uint64(r) {
		Q = bD
		goto f
	}
	if !guarded && uint64(g+514)|(m.MemSize.Load()-uint64(g+514+1)) >= 1<<48 {
		panic(oob{})
	}
	ju = int32(*(*uint8)(unsafe.Add(a, uint64(g+514))))
	if aY == ju {
		Q = bD
		goto f
	}
	lg = gY - gW
	*(*uint16)(unsafe.Add(a, uint64(h+172))) = uint16(lg)
	Q = bD
f:
	dJ = l1 + 16
	jv = *(*int32)(unsafe.Add(a, uint64(h+112)))
	jw = *(*int32)(unsafe.Add(a, uint64(h+116)))
	c7 = jv - jw
	c8 = c7 - Q
	if 0 < c8 {
		goto dC
	}
	c9 = Q
	da = N
dD:
	g2 = h + 192
	lj = *(*int64)(unsafe.Add(a, uint64(g2)))
	g3 = h + 184
	lk = int64(*(*uint32)(unsafe.Add(a, uint64(g3))))
	aL = lj + lk
	if guarded && uint64(aL+2) >= m.MaxMem || !guarded && uint64(aL+2)|(m.MemSize.Load()-uint64(aL+2+1)) >= 1<<48 {
		panic(oob{})
	}
	jz = int32(*(*uint8)(unsafe.Add(a, uint64(aL+2))))
	if jz == 0 {
		goto dE
	}
	dK = 60
	aq = c9
	ar = da
	bF = c7
	g4 = aL
	g5 = 0
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aq+ar < bF {
		goto dG
	}
dH:
	I = dK + g4
	if guarded && uint64(I-4) >= m.MaxMem || !guarded && uint64(I-4)|(m.MemSize.Load()-uint64(I-4+4)) >= 1<<48 {
		panic(oob{})
	}
	jA = *(*int32)(unsafe.Add(a, uint64(I-4)))
	db = jA + bF
	dc = db - aq
	if 0 < dc {
		goto dI
	}
	dd = aq
	de = ar
dJ:
	hb = g5 + 1
	lm = *(*int64)(unsafe.Add(a, uint64(g2)))
	ln = int64(*(*uint32)(unsafe.Add(a, uint64(g3))))
	aM = lm + ln
	if guarded && uint64(aM+2) >= m.MaxMem || !guarded && uint64(aM+2)|(m.MemSize.Load()-uint64(aM+2+1)) >= 1<<48 {
		panic(oob{})
	}
	lo = int64(*(*uint8)(unsafe.Add(a, uint64(aM+2))))
	if uint64(hb) < uint64(lo) {
		dK = dK + 16
		aq = dd
		ar = de
		bF = db
		g4 = aM
		g5 = hb
		goto dF
	}
	e9 = dd
	df = de
	fa = db
	bo = aM
dK:
	if guarded && uint64(bo+8) >= m.MaxMem || !guarded && uint64(bo+8)|(m.MemSize.Load()-uint64(bo+8+8)) >= 1<<48 {
		panic(oob{})
	}
	hc = *(*int64)(unsafe.Add(a, uint64(bo+8)))
	if hc != 0 {
		goto dL
	}
	fe = df
dM:
	if fe != 0 {
		goto g
	}
G:
	di = 0
dN:
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = di
	if di != 0 {
		goto q
	}
	jE = int32(*(*uint16)(unsafe.Add(a, uint64(l0+4))))
	if jE != 3 {
		goto ap
	}
	jF = int32(*(*uint16)(unsafe.Add(a, uint64(g+164))))
	if jF <= N {
		goto ap
	}
	bJ = -22
	if !guarded && uint64(g+514)|(m.MemSize.Load()-uint64(g+514+1)) >= 1<<48 {
		panic(oob{})
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint64(g+514))))
	if N < jG {
		af = bJ
		goto d
	}
	if guarded && uint64(g+16) >= m.MaxMem || !guarded && uint64(g+16)|(m.MemSize.Load()-uint64(g+16+8)) >= 1<<48 {
		panic(oob{})
	}
	bp = *(*int64)(unsafe.Add(a, uint64(g+16)))
	if bp == 0 {
		af = bJ
		goto d
	}
	if guarded && uint64(bp+32) >= m.MaxMem || !guarded && uint64(bp+32)|(m.MemSize.Load()-uint64(bp+32+8)) >= 1<<48 {
		panic(oob{})
	}
	hf = *(*int64)(unsafe.Add(a, uint64(bp+32)))
	if hf == 0 {
		af = bJ
		goto d
	}
	lp = *(*int64)(unsafe.Add(a, uint64(h+200)))
	m.StepsLeft = b - 1
	jH = m.T0[hf].(func(*base.Module, int64, int32) int32)(m, lp, N)
	a = m.M
	b = m.StepsLeft
	if jH == 0 {
		af = bJ
		goto d
	}
ap:
	jI = *(*int32)(unsafe.Add(a, uint64(h+112)))
	if jI == 0 {
		goto dO
	}
	ae = *(*int32)(unsafe.Add(a, uint64(c)+52))
	if ae == 0 {
		goto s
	}
	if guarded && uint64(h+24) >= m.MaxMem || !guarded && uint64(h+24)|(m.MemSize.Load()-uint64(h+24+8)) >= 1<<48 {
		panic(oob{})
	}
	cp = *(*int64)(unsafe.Add(a, uint64(h+24)))
	lq = *(*int64)(unsafe.Add(a, uint64(h+192)))
	lr = int64(*(*uint32)(unsafe.Add(a, uint64(h+184))))
	hg = lq + lr
	bq = hg + 3
	if guarded && uint64(bq) >= m.MaxMem || !guarded && uint64(bq)|(m.MemSize.Load()-uint64(bq+1)) >= 1<<48 {
		panic(oob{})
	}
	jJ = int32(*(*uint8)(unsafe.Add(a, uint64(bq))))
	jK = jJ | (int32(uint32(ae)>>15)&8 | (ae&3 | int32(uint32(ae)>>2)&64))
	*(*uint8)(unsafe.Add(a, uint64(bq))) = uint8(jK)
	if ae&262915 == 0 {
		goto s
	}
	if ae&128 == 0 {
		goto s
	}
	cq = hg + 28
	if cq == 0 {
		goto s
	}
	if ae < 0 {
		goto dP
	}
	if guarded && uint64(cp+444) >= m.MaxMem || !guarded && uint64(cp+444)|(m.MemSize.Load()-uint64(cp+444+4)) >= 1<<48 {
		panic(oob{})
	}
	jM = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(cp+444))), base.Ui32(int32(1))))
	ff = jM
dQ:
	if !guarded && uint64(cq)|(m.MemSize.Load()-uint64(cq+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(cq))) = ff
s:
	jN = int32(*(*uint8)(unsafe.Add(a, uint64(c)+25)))
	if jN != 0 {
		goto aq
	}
	if guarded && uint64(g+56) >= m.MaxMem || !guarded && uint64(g+56)|(m.MemSize.Load()-uint64(g+56+4)) >= 1<<48 {
		panic(oob{})
	}
	jO = *(*int32)(unsafe.Add(a, uint64(g+56)))
	if uint64(r) <= uint64(base.I64_extend_i32_u(jO+(ad+c2))) {
		goto aq
	}
	fg = -90
	if !guarded && uint64(g+512)|(m.MemSize.Load()-uint64(g+512+2)) >= 1<<48 {
		panic(oob{})
	}
	jP = int32(*(*uint16)(unsafe.Add(a, uint64(g+512))))
	if jP != 1 {
		af = fg
		goto d
	}
	ls = *(*int64)(unsafe.Add(a, uint64(h+200)))
	br = *(*int64)(unsafe.Add(a, uint64(h+192)))
	bs = ls - br
	*(*uint16)(unsafe.Add(a, uint64(h+174))) = uint16(bs)
	if guarded && uint64(br+bs&65535+12) >= m.MaxMem || !guarded && uint64(br+bs&65535+12)|(m.MemSize.Load()-uint64(br+bs&65535+12+2)) >= 1<<48 {
		panic(oob{})
	}
	jQ = int32(*(*uint16)(unsafe.Add(a, uint64(br+bs&65535+12))))
	if jQ != 129 {
		af = fg
		goto d
	}
aq:
	if ap&65535 != 768 {
		goto dR
	}
dS:
	if guarded && uint64(h+16) >= m.MaxMem || !guarded && uint64(h+16)|(m.MemSize.Load()-uint64(h+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+16))) = g
	jR = *(*int32)(unsafe.Add(a, uint64(c)+60))
	*(*int32)(unsafe.Add(a, uint64(h+136))) = jR
	jS = *(*int32)(unsafe.Add(a, uint64(c)+48))
	*(*int32)(unsafe.Add(a, uint64(h+156))) = jS
	hh = *(*int64)(unsafe.Add(a, uint64(c)+40))
	fh = int32(*(*uint8)(unsafe.Add(a, uint64(d+613))))
	switch fh {
	case 0, 1:
		fi = fh
		goto ar
	default:
	case 11:
		goto dT
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[131]) {
		panic(oob{})
	}
	jT = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if jT == 0 {
		goto dU
	}
dV:
	*(*int64)(unsafe.Add(a, uint64(h+32))) = 0
	aN = h + 129
	goto ao
dW:
	m.StepsLeft = b - 1
	Fn11539(m, h, c6, 823044)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	gT = h + 180
	jo = *(*int32)(unsafe.Add(a, uint64(gT)))
	e2 = jo + c6
	*(*int32)(unsafe.Add(a, uint64(gT))) = e2
	bm = h + 112
	if guarded && uint64(bm) >= m.MaxMem || !guarded && uint64(bm)|(m.MemSize.Load()-uint64(bm+4)) >= 1<<48 {
		panic(oob{})
	}
	jp = *(*int32)(unsafe.Add(a, uint64(bm)))
	*(*int32)(unsafe.Add(a, uint64(bm))) = jp + c6
	jq = *(*int32)(unsafe.Add(a, uint64(h+184)))
	if uint32(jq) < uint32(e2) {
		goto dW
	}
	m.G0 = H + 32
	goto dz
dA:
	e4 = 0
	if guarded && uint64(g+16) >= m.MaxMem || !guarded && uint64(g+16)|(m.MemSize.Load()-uint64(g+16+8)) >= 1<<48 {
		panic(oob{})
	}
	bn = *(*int64)(unsafe.Add(a, uint64(g+16)))
	if bn == 0 {
		Q = e4
		goto f
	}
	if guarded && uint64(bn) >= m.MaxMem || !guarded && uint64(bn)|(m.MemSize.Load()-uint64(bn+8)) >= 1<<48 {
		panic(oob{})
	}
	gX = *(*int64)(unsafe.Add(a, uint64(bn)))
	if gX == 0 {
		Q = e4
		goto f
	}
	e5 = 8
	m.StepsLeft = b - 1
	e6 = m.T0[gX].(func(*base.Module, int64, int64, int32, int64, int64, int32) int32)(m, h, g, (ap<<(uint(e5)%32)|int32(uint32(ap&65280)>>(uint(e5)%32)))&65535, dA, 0, N)
	a = m.M
	b = m.StepsLeft
	if 0 <= e6 {
		Q = e6
		goto f
	}
	goto q
dB:
	Q = 0
	goto f
g:
	di = -14
	goto dN
dC:
	if N < 0 {
		goto dX
	}
	lh = *(*int64)(unsafe.Add(a, uint64(h+200)))
	if c8 < N {
		goto dY
	}
	bE = N
dZ:
	g1 = base.I64_extend_i32_u(bE)
	m.StepsLeft = b - 1
	li = Fn8247(m, lh+base.I64_extend_i32_s(Q), g1, dJ)
	a = m.M
	b = m.StepsLeft
	if li != g1 {
		goto g
	}
	e7 = N - bE
	if e7 == 0 {
		goto G
	}
	c9 = Q + bE
	da = e7
	goto dD
dX:
	if !guarded && m.MemSize.Load() < uint64(_consts[139]) {
		panic(oob{})
	}
	jx = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if jx != 0 {
		goto g
	}
	jy = 1
	*(*uint8)(unsafe.Add(a, _consts[140])) = uint8(jy)
	g0 = 0
	m.StepsLeft = b - 1
	Fn322(m, 823404, 57, g0, g0)
	a = m.M
	b = m.StepsLeft
	goto g
dY:
	bE = c8
	goto dZ
dE:
	e9 = c9
	df = da
	fa = c7
	bo = aL
	goto dK
dG:
	g6 = 0
	m.StepsLeft = b - 1
	Fn322(m, 823384, 573, g6, g6)
	a = m.M
	b = m.StepsLeft
	goto dH
dI:
	if guarded && uint64(I-12) >= m.MaxMem || !guarded && uint64(I-12)|(m.MemSize.Load()-uint64(I-12+8)) >= 1<<48 {
		panic(oob{})
	}
	g7 = *(*int64)(unsafe.Add(a, uint64(I-12)))
	g8 = 0
	if g7&1 == g8 {
		goto d0
	}
	g9 = g8
d1:
	if guarded && uint64(I) >= m.MaxMem || !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+4)) >= 1<<48 {
		panic(oob{})
	}
	jB = *(*int32)(unsafe.Add(a, uint64(I)))
	if dc < ar {
		goto d2
	}
	bG = ar
d3:
	ha = base.I64_extend_i32_s(bG)
	m.StepsLeft = b - 1
	ll = Fn8249(m, g9, base.I64_extend_i32_u(jB+(aq-bF)), ha, dJ)
	a = m.M
	b = m.StepsLeft
	if ll != ha {
		goto g
	}
	e8 = ar - bG
	if e8 == 0 {
		goto G
	}
	dd = aq + bG
	de = e8
	goto dJ
d0:
	g9 = g7
	goto d1
d2:
	bG = dc
	goto d3
dL:
	S = hc
	as = e9
	at = df
	bH = fa
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if as+at < bH {
		goto d5
	}
d6:
	if guarded && uint64(S+112) >= m.MaxMem || !guarded && uint64(S+112)|(m.MemSize.Load()-uint64(S+112+4)) >= 1<<48 {
		panic(oob{})
	}
	jC = *(*int32)(unsafe.Add(a, uint64(S+112)))
	fb = jC + bH
	dg = fb - as
	if 0 < dg {
		goto d7
	}
	fd = as
	dh = at
d8:
	if guarded && uint64(S) >= m.MaxMem || !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+8)) >= 1<<48 {
		panic(oob{})
	}
	he = *(*int64)(unsafe.Add(a, uint64(S)))
	if he != 0 {
		S = he
		as = fd
		at = dh
		bH = fb
		goto d4
	}
	fe = dh
	goto dM
d5:
	hd = 0
	m.StepsLeft = b - 1
	Fn322(m, 823384, 597, hd, hd)
	a = m.M
	b = m.StepsLeft
	goto d6
d7:
	if dg < at {
		goto d9
	}
	bI = at
ea:
	m.StepsLeft = b - 1
	jD = Fn11630(m, S, as-bH, dJ, bI)
	a = m.M
	b = m.StepsLeft
	if jD != 0 {
		goto g
	}
	fc = at - bI
	if fc == 0 {
		goto G
	}
	fd = as + bI
	dh = fc
	goto d8
d9:
	bI = dg
	goto ea
dO:
	af = -22
	goto d
dP:
	jL = *(*int32)(unsafe.Add(a, uint64(c)+56))
	ff = jL
	goto dQ
dR:
	*(*uint16)(unsafe.Add(a, uint64(h+168))) = uint16(ap)
	goto dS
ar:
	*(*int64)(unsafe.Add(a, uint64(h+32))) = hh
	dL = h + 129
	if hh == 0 {
		aN = dL
		goto ao
	}
	jV = int32(*(*uint16)(unsafe.Add(a, uint64(dL))))
	bt = dL
	fj = jV&-4 | fi
	goto am
dT:
	fi = 2
	goto ar
dU:
	jU = 1
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(jU)
	hi = 0
	m.StepsLeft = b - 1
	Fn322(m, 962400, 4501, hi, hi)
	a = m.M
	b = m.StepsLeft
	goto dV
du:
	hj = h + 129
	jX = int32(*(*uint16)(unsafe.Add(a, uint64(hj))))
	jY = jX | 512
	*(*uint16)(unsafe.Add(a, uint64(hj))) = uint16(jY)
	goto dv
dw:
	m.StepsLeft = b - 1
	fk = Fn14389(m, h, c+24)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = fk
	if fk != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn14390(m, h, l0)
	a = m.M
	b = m.StepsLeft
	cr = r + cm
	jZ = int32(*(*uint16)(unsafe.Add(a, uint64(h+168))))
	if jZ != 0 {
		aO = cr
		goto r
	}
	j0 = int32(*(*uint8)(unsafe.Add(a, uint64(c)+25)))
	au = j0&127 - 1
	if 4 < uint32(au) {
		aO = cr
		goto r
	}
	if int32(base.Ui32(int32(29))>>(uint(au)%32))&1 == 0 {
		aO = cr
		goto r
	}
	if guarded && uint64(base.I64_extend_i32_s(au)<<1) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(au)<<1)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(au)<<1+int64(_consts[137]))) >= 1<<48 {
		panic(oob{})
	}
	j1 = int32(*(*uint16)(unsafe.Add(a, uint64(base.I64_extend_i32_s(au)<<1)+uint64(_consts[138]))))
	*(*uint16)(unsafe.Add(a, uint64(h+168))) = uint16(j1)
	aO = cr
	goto r
dx:
	if aZ <= 0 {
		w = g
		goto b
	}
	if aZ != 2 {
		goto eb
	}
	fl = 0
ec:
	*(*int32)(unsafe.Add(a, uint64(c)+76)) = fl
	if aZ != 2 {
		w = g
		goto b
	}
	goto dy
eb:
	fl = -105
	goto ec
an:
	m.G2 = fm
	dM = c
	dk = base.I32_wrap_i64(aO)
	goto u
F:
	goto dt
al:
	m.StepsLeft = b - 1
	Fn11545(m, h)
	a = m.M
	b = m.StepsLeft
	goto F
ah:
	m.G2 = fq
	K = c
	goto c
ed:
	if aP == 0 {
		goto H
	}
	aQ = aP + 212
	if guarded && uint64(aQ) >= m.MaxMem || !guarded && uint64(aQ)|(m.MemSize.Load()-uint64(aQ+4)) >= 1<<48 {
		panic(oob{})
	}
	j7 = *(*int32)(unsafe.Add(a, uint64(aQ)))
	if j7 == 1 {
		goto as
	}
	fs = 1
	ft = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(aQ))), base.Ui32(fs)))
	if ft == fs {
		goto as
	}
	if 0 < ft {
		goto H
	}
	m.StepsLeft = b - 1
	Fn8312(m, aQ, 3)
	a = m.M
	b = m.StepsLeft
ee:
	V = i
	goto e
I:
	m.G0 = J + 32
	goto ed
ef:
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e))) = base.I64_extend_i32_s(av)
	goto I
a8:
	switch base.I32_wrap_i64(hk) - 1 {
	case 0:
		goto eg
	case 1:
	default:
		goto ef
	}
	if guarded && uint64(e+20) >= m.MaxMem || !guarded && uint64(e+20)|(m.MemSize.Load()-uint64(e+20+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e+20))) = av
	goto I
eg:
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e))) = av
	goto I
H:
	goto ee
as:
	m.StepsLeft = b - 1
	Fn11545(m, aP)
	a = m.M
	b = m.StepsLeft
	goto H
N:
	m.G2 = fu
	goto l
a6:
	m.StepsLeft = b - 1
	Fn1324(m, X)
	a = m.M
	b = m.StepsLeft
	goto a7
a4:
	m.StepsLeft = b - 1
	Fn1324(m, X)
	a = m.M
	b = m.StepsLeft
	goto a5
}
func Fn16982(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int64, l5 int64, l6 int64, l7 int64, l8 int64) {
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
