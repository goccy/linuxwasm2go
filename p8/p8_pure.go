//go:build !(linux || darwin) || !arm64 && !amd64

package p8

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "github.com/goccy/linuxwasm2go/p7"
	"sync/atomic"
	"unsafe"
)

func Fn5435(m *base.Module, l0 int64, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bO, gd, ge, aY, cP, Y, gf, bP, cQ, cR, gg, cS, cT, aZ, bQ, bR int32
	var bS, a0, cU, gh, a1, a2, cV, cW, cX, cY, gi, cZ, c0, bT, bU, a3 int32
	var gj, gk, c1, gl, gm, n, bV, c2, c3, c4, gn, bW, c5, bX, c6, bY int32
	var c7, a4, gp, c8, bZ, c9, gq, da, b0, db, a5, dc, dd, de, df, b1 int32
	var Z, gr, o, b2, dg, dh, di, gs, b3, dj, b4, dk, b5, dl, a6, gt int32
	var dm, b6, dn, gu, do, b7, dp, a7, dq, dr, ds, dt, b8, aa, b9, gv int32
	var gw, gx, gy, gz, gA, du, gB, gC, gD, dv, gE, gF, gG, gH, gI, gJ int32
	var gK, dw, ca, dx, gL, dy, gM, gN, gO, gP, gQ, cb, cc, gR, gS, gT int32
	var gU, gV, cd, gW, gX, gY, gZ, g0, g1, g2, g3, g4, dz, dA, g5, g6 int32
	var g7, dB, dC, g8, g9, ha, hb, dD, hc, dE, dF, hd, he, hf, dG, hg int32
	var dH, dI, hh, hi, hj, hk, ab, hl, ce, dJ, hm, dK, dL, dM, hn, dN int32
	var cf, cg, dO, dP, ho, dQ, dR, dS, dT, hp, ch, dU, hq, hr, hs, dV int32
	var ht, dW, hu, hv, s, hw, hx, ac, hy, hz, hA, hB, dX, hC, dY, hD int32
	var hE, hF, hG, hH, hI, hJ, dZ, hK, hL, d0, hM, hN, ci, d1, d2, d3 int32
	var d4, cj, d5, d6, d7, a8, hO, d8, d9, ea, hP, hQ, hR, eb, hS, hT int32
	var hU, hV, hW, hX, hY, hZ, h0, h1, ec, h2, h3, h4, h5, h6, h7, h8 int32
	var h9, S, ia, ed, ad, ib, ic, id, ee, ef, a9 int32
	var ie, ig, ck, G, ae, eg, ih, ii, eh, ei, ej, ek, af, ba, bb, ij int64
	var bc, P, ag, el, ah, bd, ai, ik, aj, em, il, ak, al, cl, Q, am int64
	var en, eo, T, an, d, be, im, in, ep, eq, ao, io, t, ap, er, cm int64
	var es, cn, ip, et, eu, ev, A, aq, co, cp, iq, ew, cq, bf, B, ar int64
	var ir, ex, ey, cr, bg, ez, bh, H, eA, cs, eB, is, eC, it, iu, eD int64
	var bi, iv, iw, eE, eF, as, ix, u, at, eG, ct, eH, cu, iy, eI, eJ int64
	var eK, C, au, cv, cw, iz, eL, cx, bj, D, av, iA, eM, eN, cy, bk int64
	var eO, bl, I, eP, cz, eQ, iB, eR, iC, iD, eS, aw, eT, eU, iE, c int64
	var iF, iG, eV, bm, bn, e, eW, ax, i, eX, eY, bo, bp, eZ, e0, e1 int64
	var R, e2, bq, e3, ay, U, V, e4, cA, iH, y, iI, v, e5, e6, e7 int64
	var iJ, J, e8, e9, iK, cB, fa, fb, z, fc, fd, iL, iM, fe, cC, cD int64
	var cE, br, bs, ff, iN, fg, fh, bt, fi, bu, fj, fk, fl, fm, cF, iO int64
	var fn, fo, fp, az, iP, aA, fq, fr, f, iQ, cG, iR, w, fs, iS, iT int64
	var ft, fu, fv, cH, fw, g, cI, bv, iU, fx, aB, iV, aC, fy, fz, K int64
	var fA, iW, iX, W, cJ, fB, fC, h, fD, aD, fE, fF, fG, L, fH, iY int64
	var cK, p, aE, fI, fJ, fK, fL, cL, iZ, x, fM, i0, i1, bw, fN, bx int64
	var by, bz, i2, i3, cM, i4, fO, i5, i6, fP, fQ, fR, fS, fT, fU, i7 int64
	var aF, i8, bA, i9, ja, aG, E, aH, jb, aI, aJ, fV, fW, fX, aK, aL int64
	var jc, fY, jd, bB, je, aM, jf, bC, bD, bE, jg, aN, jh, bF, j, aO int64
	var ji, q, bG, aP, bH, jj, bI, N, jk, k, aQ, jl, fZ, aR, jm, f0 int64
	var jn, r, bJ, aS, bK, jo, bL, O, jp, l, aT, jq, f1, aU, jr, f2 int64
	var aV, aW, f3, js, f4, f5, bM, jt, aX, X, ju, F, bN, jv, jw, cN int64
	var f6, cO, jx, jy, f7, f8, f9, ga, gb, gc int64
	_, _, _, _, _, _ = gI, gJ, gK, gL, g0, hD
	bO = 0
	if guarded && uint64(l0+56) >= m.MaxMem || !guarded && uint64(l0+56)|(m.MemSize.Load()-uint64(l0+56+8)) >= 1<<48 {
		panic(oob{})
	}
	ie = *(*int64)(unsafe.Add(a, uint64(l0+56)))
	if guarded && uint64(l0+48) >= m.MaxMem || !guarded && uint64(l0+48)|(m.MemSize.Load()-uint64(l0+48+8)) >= 1<<48 {
		panic(oob{})
	}
	ig = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	ck = ie + ig
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	G = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(G+134) >= m.MaxMem || !guarded && uint64(G+134)|(m.MemSize.Load()-uint64(G+134+1)) >= 1<<48 {
		panic(oob{})
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint64(G+134))))
	ae = *(*int64)(unsafe.Add(a, uint64(l0+8)))
	eg = *(*int64)(unsafe.Add(a, uint64(l0+16)))
	if !guarded && uint64(l0+136)|(m.MemSize.Load()-uint64(l0+136+2)) >= 1<<48 {
		panic(oob{})
	}
	ge = int32(*(*uint16)(unsafe.Add(a, uint64(l0+136))))
	if ge != 0 {
		goto K
	}
	ej = ck
L:
	ek = ej - ae
	if uint64(eg) < uint64(ek) {
		goto M
	}
	af = ek
N:
	aY = int32(1) << (uint(gd) % 32)
	cP = -22
	if guarded && uint64(l1+36) >= m.MaxMem || !guarded && uint64(l1+36)|(m.MemSize.Load()-uint64(l1+36+4)) >= 1<<48 {
		panic(oob{})
	}
	Y = *(*int32)(unsafe.Add(a, uint64(l1+36)))
	if Y&8 == 0 {
		goto O
	}
	bP = aY
P:
	cQ = bP - 1
	if base.I64_extend_i32_u(cQ)&(af|ae) != 0 {
		a9 = cP
		goto f
	}
	if Y&1073741824 != 0 {
		goto Q
	}
	bU = bO
	a3 = 34816
R:
	ag = l1 - -64
	if guarded && uint64(ag) >= m.MaxMem || !guarded && uint64(ag)|(m.MemSize.Load()-uint64(ag+8)) >= 1<<48 {
		panic(oob{})
	}
	el = *(*int64)(unsafe.Add(a, uint64(ag)))
	ah = el + 24
	if guarded && uint64(ah) >= m.MaxMem || !guarded && uint64(ah)|(m.MemSize.Load()-uint64(ah+8)) >= 1<<48 {
		panic(oob{})
	}
	bd = *(*int64)(unsafe.Add(a, uint64(ah)))
	if uint64(af) < uint64(bd) {
		goto S
	}
	aj = el
	em = bd
T:
	if em == 0 {
		goto U
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint64(l1+39))))
	if gj&8 != 0 {
		goto V
	}
W:
	if bU&1 != 0 {
		goto X
	}
Y:
	al = base.I64_extend_i32_u(bP)
	cl = l1 + 36
	Q = l1 - -64
	am = l1 + 8
	en = l0 + 66
	eo = l0 + 48
	T = ae
	an = 0
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(l1+40)|(m.MemSize.Load()-uint64(l1+40+4)) >= 1<<48 {
		panic(oob{})
	}
	gl = *(*int32)(unsafe.Add(a, uint64(l1+40)))
	if gl != 0 {
		goto aa
	}
	if guarded && uint64(Q) >= m.MaxMem || !guarded && uint64(Q)|(m.MemSize.Load()-uint64(Q+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(a, uint64(Q)))
	gm = int32(*(*uint8)(unsafe.Add(a, uint64(cl))))
	if gm&16 != 0 {
		goto ab
	}
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+1)) >= 1<<48 {
		panic(oob{})
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint64(d))))
	if gr == 2 {
		b9 = 0
		goto r
	}
ac:
	o = 256
	b2 = 0
	if guarded && uint64(d+24) >= m.MaxMem || !guarded && uint64(d+24)|(m.MemSize.Load()-uint64(d+24+8)) >= 1<<48 {
		panic(oob{})
	}
	bi = *(*int64)(unsafe.Add(a, uint64(d+24)))
	if bi == 0 {
		b8 = b2
		goto g
	}
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+1)) >= 1<<48 {
		panic(oob{})
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint64(d))))
	if dg != 0 {
		goto ad
	}
	iv = *(*int64)(unsafe.Add(a, uint64(d+16)))
	iw = *(*int64)(unsafe.Add(a, uint64(d+8)))
	eE = 4095
	dh = base.I32_wrap_i64(int64(uint64(bi+(iv+iw)&eE+eE) >> 12))
	if o < dh {
		goto ae
	}
	di = dh
af:
	aa = di
b:
	b9 = aa
r:
	if guarded && uint64(am) >= m.MaxMem || !guarded && uint64(am)|(m.MemSize.Load()-uint64(am+8)) >= 1<<48 {
		panic(oob{})
	}
	aw = *(*int64)(unsafe.Add(a, uint64(am)))
	if aw != 0 {
		goto ag
	}
ah:
	eU = 12065904
ai:
	iE = *(*int64)(unsafe.Add(a, uint64(l0+72)))
	m.StepsLeft = b - 1
	c = Fn8248(m, iE, b9&65535, a3, 3264, eU)
	a = m.M
	b = m.StepsLeft
	gv = int32(*(*uint8)(unsafe.Add(a, uint64(en))))
	if gv&128 != 0 {
		goto aj
	}
	iF = *(*int64)(unsafe.Add(a, uint64(l0+40)))
	iG = *(*int64)(unsafe.Add(a, uint64(eo)))
	eV = int64(uint64(iF+T-iG) >> 9)
ak:
	if guarded && uint64(c+40) >= m.MaxMem || !guarded && uint64(c+40)|(m.MemSize.Load()-uint64(c+40+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+40))) = eV
	bm = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(bm+135) >= m.MaxMem || !guarded && uint64(bm+135)|(m.MemSize.Load()-uint64(bm+135+1)) >= 1<<48 {
		panic(oob{})
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint64(bm+135))))
	if guarded && uint64(c+24) >= m.MaxMem || !guarded && uint64(c+24)|(m.MemSize.Load()-uint64(c+24+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c+24))) = uint8(gw)
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	bn = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(bn+36) >= m.MaxMem || !guarded && uint64(bn+36)|(m.MemSize.Load()-uint64(bn+36+2)) >= 1<<48 {
		panic(oob{})
	}
	gx = int32(*(*uint16)(unsafe.Add(a, uint64(bn+36))))
	if !guarded && uint64(c+72)|(m.MemSize.Load()-uint64(c+72+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+72))) = l1
	if guarded && uint64(c+22) >= m.MaxMem || !guarded && uint64(c+22)|(m.MemSize.Load()-uint64(c+22+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(c+22))) = uint16(gx)
	if guarded && uint64(c - -64) >= m.MaxMem || !guarded && uint64(c - -64)|(m.MemSize.Load()-uint64(c - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c - -64))) = 2399
	e = *(*int64)(unsafe.Add(a, uint64(Q)))
	gy = int32(*(*uint8)(unsafe.Add(a, uint64(cl))))
	if gy&16 != 0 {
		goto al
	}
	if guarded && uint64(c+8) >= m.MaxMem || !guarded && uint64(c+8)|(m.MemSize.Load()-uint64(c+8+8)) >= 1<<48 {
		panic(oob{})
	}
	bx = *(*int64)(unsafe.Add(a, uint64(c+8)))
	if guarded && uint64(bx+24) >= m.MaxMem || !guarded && uint64(bx+24)|(m.MemSize.Load()-uint64(bx+24+8)) >= 1<<48 {
		panic(oob{})
	}
	by = *(*int64)(unsafe.Add(a, uint64(bx+24)))
	if guarded && uint64(by+288) >= m.MaxMem || !guarded && uint64(by+288)|(m.MemSize.Load()-uint64(by+288+4)) >= 1<<48 {
		panic(oob{})
	}
	hw = *(*int32)(unsafe.Add(a, uint64(by+288)))
	m.StepsLeft = b - 1
	hx = Fn8258(m, c, e, hw, cQ)
	a = m.M
	b = m.StepsLeft
	ac = hx
am:
	if ac == 0 {
		goto an
	}
	jn = m.G0
	r = jn - 32
	m.G0 = r
	if guarded && uint64(c+20) >= m.MaxMem || !guarded && uint64(c+20)|(m.MemSize.Load()-uint64(c+20+1)) >= 1<<48 {
		panic(oob{})
	}
	h0 = int32(*(*uint8)(unsafe.Add(a, uint64(c+20))))
	if h0&16 != 0 {
		goto ao
	}
ap:
	if guarded && uint64(c+18) >= m.MaxMem || !guarded && uint64(c+18)|(m.MemSize.Load()-uint64(c+18+1)) >= 1<<48 {
		panic(oob{})
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint64(c+18))))
	if h3&128 != 0 {
		goto aq
	}
ar:
	m.StepsLeft = b - 1
	Fn8252(m, c)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = r + 32
	if ac < 0 {
		aX = T
		X = an
		S = ac
		goto s
	}
	aV = base.I64_extend_i32_u(ac)
t:
	aW = 24
	f3 = l1 + aW
	js = *(*int64)(unsafe.Add(a, uint64(f3)))
	*(*int64)(unsafe.Add(a, uint64(f3))) = js + aV
	f4 = aV + T
	f5 = aV + an
	bM = *(*int64)(unsafe.Add(a, uint64(Q)))
	if guarded && uint64(bM+aW) >= m.MaxMem || !guarded && uint64(bM+aW)|(m.MemSize.Load()-uint64(bM+aW+8)) >= 1<<48 {
		panic(oob{})
	}
	jt = *(*int64)(unsafe.Add(a, uint64(bM+aW)))
	if jt != 0 {
		T = f4
		an = f5
		goto Z
	}
	aX = f4
	X = f5
	S = 0
s:
	if bU&1 == 0 {
		goto as
	}
at:
	ed = base.I32_wrap_i64(aX) & (aY - 1)
	if ed == 0 {
		F = X
		ad = S
		goto c
	}
	m.StepsLeft = b - 1
	Fn5441(m, l0, l1, aX, aY-ed)
	a = m.M
	b = m.StepsLeft
	F = X
	ad = S
c:
	if guarded && uint64(l1 - -64) >= m.MaxMem || !guarded && uint64(l1 - -64)|(m.MemSize.Load()-uint64(l1 - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	bN = *(*int64)(unsafe.Add(a, uint64(l1 - -64)))
	if guarded && uint64(bN+24) >= m.MaxMem || !guarded && uint64(bN+24)|(m.MemSize.Load()-uint64(bN+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bN+24))) = bd - F
	if F == 0 {
		a9 = ad
		goto f
	}
	jv = *(*int64)(unsafe.Add(a, uint64(l0+56)))
	jw = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	cN = jv + jw
	f6 = *(*int64)(unsafe.Add(a, uint64(l0+8)))
	cO = *(*int64)(unsafe.Add(a, uint64(l0+16)))
	ib = int32(*(*uint16)(unsafe.Add(a, uint64(l0+136))))
	if ib != 0 {
		goto au
	}
	f9 = cN
av:
	ga = f9 - f6
	if uint64(cO) < uint64(ga) {
		goto aw
	}
	gb = ga
ax:
	if uint64(gb) < uint64(F) {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = cO - F
	*(*int64)(unsafe.Add(a, uint64(l0+8))) = F + f6
	ee = 0
az:
	ef = ee
aA:
	a9 = ef
f:
	m.StepsLeft = b
	return a9
K:
	ih = *(*int64)(unsafe.Add(a, uint64(l0+128)))
	ii = *(*int64)(unsafe.Add(a, uint64(l0+120)))
	eh = ih + ii
	if uint64(ck) < uint64(eh) {
		goto aB
	}
	ei = eh
aC:
	ej = ei
	goto L
aB:
	ei = ck
	goto aC
M:
	af = eg
	goto N
O:
	ba = *(*int64)(unsafe.Add(a, uint64(l0+72)))
	if guarded && uint64(ba+24) >= m.MaxMem || !guarded && uint64(ba+24)|(m.MemSize.Load()-uint64(ba+24+8)) >= 1<<48 {
		panic(oob{})
	}
	bb = *(*int64)(unsafe.Add(a, uint64(ba+24)))
	if guarded && uint64(bb+168) >= m.MaxMem || !guarded && uint64(bb+168)|(m.MemSize.Load()-uint64(bb+168+4)) >= 1<<48 {
		panic(oob{})
	}
	gf = *(*int32)(unsafe.Add(a, uint64(bb+168)))
	bP = gf
	goto P
Q:
	cR = 1
	if guarded && uint64(l0 - -64) >= m.MaxMem || !guarded && uint64(l0 - -64)|(m.MemSize.Load()-uint64(l0 - -64 + 2)) >= 1<<48 {
		panic(oob{})
	}
	gg = int32(*(*uint16)(unsafe.Add(a, uint64(l0 - -64))))
	switch gg - 2 {
	case 0:
		goto aD
	case 1:
		goto aE
	default:
		aZ = Y
		bQ = cR
		bR = bO
	}
u:
	bS = int32(*(*uint16)(unsafe.Add(a, uint64(l0+66))))
	if bS&256 != 0 {
		goto aF
	}
	a0 = 34816
aG:
	if bS&4 != 0 {
		goto aH
	}
	a1 = aZ
	a2 = bS
	cV = bQ
aI:
	cW = cV | a2
	if a1&268435456 != 0 {
		goto aJ
	}
	c0 = a1
aK:
	if cW&1 == 0 {
		bT = a0
		goto v
	}
	*(*int32)(unsafe.Add(a, uint64(l1+36))) = c0 | 134217728
	bT = a0
v:
	bU = a2 | bR
	a3 = bT | 1
	goto R
aE:
	cS = 1
	cT = Y | cS
	*(*int32)(unsafe.Add(a, uint64(l1+36))) = cT
	aZ = cT
	bQ = cR
	bR = cS
	goto u
aD:
	aZ = Y
	bQ = 0
	bR = bO
	goto u
aF:
	ij = *(*int64)(unsafe.Add(a, uint64(l0+16)))
	if af != ij {
		a9 = cP
		goto f
	}
	a0 = 134252544
	goto aG
aH:
	cU = aZ | 2
	*(*int32)(unsafe.Add(a, uint64(l1+36))) = cU
	gh = int32(*(*uint16)(unsafe.Add(a, uint64(l0+66))))
	a1 = cU
	a2 = gh
	cV = 1
	goto aI
aJ:
	cX = 1
	if (cW|int32(uint32(a2)>>(uint(cX)%32)))&cX != 0 {
		goto w
	}
	bc = *(*int64)(unsafe.Add(a, uint64(l0+72)))
	if guarded && uint64(bc+24) >= m.MaxMem || !guarded && uint64(bc+24)|(m.MemSize.Load()-uint64(bc+24+8)) >= 1<<48 {
		panic(oob{})
	}
	P = *(*int64)(unsafe.Add(a, uint64(bc+24)))
	if guarded && uint64(P+112) >= m.MaxMem || !guarded && uint64(P+112)|(m.MemSize.Load()-uint64(P+112+4)) >= 1<<48 {
		panic(oob{})
	}
	cY = *(*int32)(unsafe.Add(a, uint64(P+112)))
	if cY&1 != 0 {
		goto aL
	}
aM:
	bT = a0 | 131072
	goto v
w:
	cZ = a1 & -268435457
	*(*int32)(unsafe.Add(a, uint64(l1+36))) = cZ
	c0 = cZ
	goto aK
aL:
	if !guarded && uint64(P+116)|(m.MemSize.Load()-uint64(P+116+4)) >= 1<<48 {
		panic(oob{})
	}
	gi = *(*int32)(unsafe.Add(a, uint64(P+116)))
	if gi&1|cY&2 == 0 {
		goto w
	}
	goto aM
S:
	*(*int64)(unsafe.Add(a, uint64(ah))) = af
	ai = *(*int64)(unsafe.Add(a, uint64(ag)))
	if guarded && uint64(ai+24) >= m.MaxMem || !guarded && uint64(ai+24)|(m.MemSize.Load()-uint64(ai+24+8)) >= 1<<48 {
		panic(oob{})
	}
	ik = *(*int64)(unsafe.Add(a, uint64(ai+24)))
	aj = ai
	em = ik
	goto T
U:
	if guarded && uint64(aj+24) >= m.MaxMem || !guarded && uint64(aj+24)|(m.MemSize.Load()-uint64(aj+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aj+24))) = bd
	m.StepsLeft = b
	return 0
V:
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	il = *(*int64)(unsafe.Add(a, uint64(l1)))
	ak = il + 32
	if guarded && uint64(ak) >= m.MaxMem || !guarded && uint64(ak)|(m.MemSize.Load()-uint64(ak+4)) >= 1<<48 {
		panic(oob{})
	}
	gk = *(*int32)(unsafe.Add(a, uint64(ak)))
	*(*int32)(unsafe.Add(a, uint64(ak))) = gk & -2
	goto W
X:
	c1 = base.I32_wrap_i64(ae) & (aY - 1)
	m.StepsLeft = b - 1
	Fn5441(m, l0, l1, ae-base.I64_extend_i32_u(c1), c1)
	a = m.M
	b = m.StepsLeft
	goto Y
aa:
	F = an
	ad = 0
	goto c
ab:
	if a3&1 != 0 {
		goto ac
	}
	n = 255
	bV = 0
	if guarded && uint64(d+24) >= m.MaxMem || !guarded && uint64(d+24)|(m.MemSize.Load()-uint64(d+24+8)) >= 1<<48 {
		panic(oob{})
	}
	be = *(*int64)(unsafe.Add(a, uint64(d+24)))
	if be == 0 {
		b1 = bV
		goto i
	}
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+1)) >= 1<<48 {
		panic(oob{})
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint64(d))))
	if c2 != 0 {
		goto aN
	}
	im = *(*int64)(unsafe.Add(a, uint64(d+16)))
	in = *(*int64)(unsafe.Add(a, uint64(d+8)))
	ep = 4095
	c3 = base.I32_wrap_i64(int64(uint64(be+(im+in)&ep+ep) >> 12))
	if n < c3 {
		goto aO
	}
	c4 = c3
aP:
	Z = c4
d:
	b9 = Z + 1
	goto r
i:
	Z = b1
	goto d
aQ:
	it = *(*int64)(unsafe.Add(a, uint64(d+8)))
	if !guarded && uint64(d+32)|(m.MemSize.Load()-uint64(d+32+8)) >= 1<<48 {
		panic(oob{})
	}
	iu = *(*int64)(unsafe.Add(a, uint64(d+32)))
	eD = 4095
	de = base.I32_wrap_i64(int64(uint64(be+(it+iu)&eD+eD) >> 12))
	if n < de {
		goto aR
	}
	df = de
aS:
	b1 = df
	goto i
aT:
	is = *(*int64)(unsafe.Add(a, uint64(d+8)))
	eC = 4095
	dc = base.I32_wrap_i64(int64(uint64(be+is&eC+eC) >> 12))
	if n < dc {
		goto aU
	}
	dd = dc
aV:
	Z = dd
	goto d
aW:
	bf = *(*int64)(unsafe.Add(a, uint64(d+24)))
	if bf == 0 {
		a5 = 0
		goto j
	}
	B = *(*int64)(unsafe.Add(a, uint64(d+16)))
	ar = 8
	if guarded && uint64(B+ar) >= m.MaxMem || !guarded && uint64(B+ar)|(m.MemSize.Load()-uint64(B+ar+4)) >= 1<<48 {
		panic(oob{})
	}
	ir = int64(*(*uint32)(unsafe.Add(a, uint64(B+ar))))
	ex = *(*int64)(unsafe.Add(a, uint64(d+ar)))
	ey = ir - ex
	if uint64(ey) < uint64(bf) {
		goto aX
	}
	cr = bf
aY:
	bg = 12
	if !guarded && uint64(B+bg)|(m.MemSize.Load()-uint64(B+bg+4)) >= 1<<48 {
		panic(oob{})
	}
	gp = *(*int32)(unsafe.Add(a, uint64(B+bg)))
	c8 = 4095
	bZ = base.I32_wrap_i64(int64(uint64(cr+base.I64_extend_i32_u((gp+base.I32_wrap_i64(ex))&c8+c8)) >> (uint(bg) % 64)))
	if n < bZ {
		a5 = n
		goto j
	}
	ez = bf - cr
	if ez != 0 {
		goto aZ
	}
	db = bZ
a0:
	a5 = db
j:
	Z = a5
	goto d
a1:
	eq = d + 16
	ao = *(*int64)(unsafe.Add(a, uint64(d+24)))
	gn = int32(*(*uint8)(unsafe.Add(a, uint64(d))))
	if gn != 0 {
		goto a2
	}
	t = eq
a3:
	if ao == 0 {
		a4 = 0
		goto k
	}
	ap = 8
	if guarded && uint64(t+ap) >= m.MaxMem || !guarded && uint64(t+ap)|(m.MemSize.Load()-uint64(t+ap+8)) >= 1<<48 {
		panic(oob{})
	}
	er = *(*int64)(unsafe.Add(a, uint64(t+ap)))
	cm = *(*int64)(unsafe.Add(a, uint64(d+ap)))
	if er != cm {
		goto a4
	}
	ev = ao
	c5 = bV
a5:
	if guarded {
		if uint64(t+24) >= m.MaxMem {
			panic(oob{})
		}
	}
	A = t + 24
	aq = ev
	bX = c5
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+8)) >= 1<<48 {
		panic(oob{})
	}
	co = *(*int64)(unsafe.Add(a, uint64(A)))
	if co != 0 {
		goto a7
	}
	cq = aq
	bY = bX
a8:
	if cq != 0 {
		A = A + 16
		aq = cq
		bX = bY
		goto a6
	}
	c7 = bY
a9:
	a4 = c7
k:
	Z = a4
	goto d
aN:
	switch c2 - 1 {
	case 0, 2:
		goto a1
	case 1:
		goto aW
	case 3:
		goto aT
	case 4:
		goto aQ
	default:
		b1 = bV
		goto i
	}
aO:
	c4 = n
	goto aP
a2:
	io = *(*int64)(unsafe.Add(a, uint64(eq)))
	t = io
	goto a3
a4:
	es = er - cm
	if uint64(es) < uint64(ao) {
		goto ba
	}
	cn = ao
bb:
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+8)) >= 1<<48 {
		panic(oob{})
	}
	ip = *(*int64)(unsafe.Add(a, uint64(t)))
	et = 4095
	bW = base.I32_wrap_i64(int64(uint64(cn+(ip+cm)&et+et) >> 12))
	if n < bW {
		a4 = n
		goto k
	}
	eu = ao - cn
	if eu == 0 {
		c7 = bW
		goto a9
	}
	ev = eu
	c5 = bW
	goto a5
ba:
	cn = es
	goto bb
a7:
	if uint64(co) < uint64(aq) {
		goto bc
	}
	cp = aq
bd:
	if guarded && uint64(A-8) >= m.MaxMem || !guarded && uint64(A-8)|(m.MemSize.Load()-uint64(A-8+8)) >= 1<<48 {
		panic(oob{})
	}
	iq = *(*int64)(unsafe.Add(a, uint64(A-8)))
	ew = 4095
	c6 = bX + base.I32_wrap_i64(int64(uint64(cp+iq&ew+ew)>>12))
	if n < c6 {
		a4 = n
		goto k
	}
	cq = aq - cp
	bY = c6
	goto a8
bc:
	cp = co
	goto bd
aX:
	cr = ey
	goto aY
aZ:
	if guarded {
		if uint64(B+24) >= m.MaxMem {
			panic(oob{})
		}
	}
	bh = ez
	H = B + 24
	c9 = bZ
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+4)) >= 1<<48 {
		panic(oob{})
	}
	eA = int64(*(*uint32)(unsafe.Add(a, uint64(H))))
	if uint64(eA) < uint64(bh) {
		goto bf
	}
	cs = bh
bg:
	if !guarded && uint64(H+4)|(m.MemSize.Load()-uint64(H+4+4)) >= 1<<48 {
		panic(oob{})
	}
	gq = *(*int32)(unsafe.Add(a, uint64(H+4)))
	da = 4095
	b0 = c9 + base.I32_wrap_i64(int64(uint64(cs+base.I64_extend_i32_u(gq&da+da))>>12))
	if n < b0 {
		a5 = n
		goto j
	}
	eB = bh - cs
	if eB != 0 {
		bh = eB
		H = H + 16
		c9 = b0
		goto be
	}
	db = b0
	goto a0
bf:
	cs = eA
	goto bg
aU:
	dd = n
	goto aV
aR:
	df = n
	goto aS
g:
	aa = b8
	goto b
bh:
	iC = *(*int64)(unsafe.Add(a, uint64(d+8)))
	if !guarded && uint64(d+32)|(m.MemSize.Load()-uint64(d+32+8)) >= 1<<48 {
		panic(oob{})
	}
	iD = *(*int64)(unsafe.Add(a, uint64(d+32)))
	eS = 4095
	ds = base.I32_wrap_i64(int64(uint64(bi+(iC+iD)&eS+eS) >> 12))
	if o < ds {
		goto bi
	}
	dt = ds
bj:
	b8 = dt
	goto g
bk:
	iB = *(*int64)(unsafe.Add(a, uint64(d+8)))
	eR = 4095
	dq = base.I32_wrap_i64(int64(uint64(bi+iB&eR+eR) >> 12))
	if o < dq {
		goto bl
	}
	dr = dq
bm:
	aa = dr
	goto b
bn:
	bj = *(*int64)(unsafe.Add(a, uint64(d+24)))
	if bj == 0 {
		a7 = 0
		goto l
	}
	D = *(*int64)(unsafe.Add(a, uint64(d+16)))
	av = 8
	if guarded && uint64(D+av) >= m.MaxMem || !guarded && uint64(D+av)|(m.MemSize.Load()-uint64(D+av+4)) >= 1<<48 {
		panic(oob{})
	}
	iA = int64(*(*uint32)(unsafe.Add(a, uint64(D+av))))
	eM = *(*int64)(unsafe.Add(a, uint64(d+av)))
	eN = iA - eM
	if uint64(eN) < uint64(bj) {
		goto bo
	}
	cy = bj
bp:
	bk = 12
	if !guarded && uint64(D+bk)|(m.MemSize.Load()-uint64(D+bk+4)) >= 1<<48 {
		panic(oob{})
	}
	gt = *(*int32)(unsafe.Add(a, uint64(D+bk)))
	dm = 4095
	b6 = base.I32_wrap_i64(int64(uint64(cy+base.I64_extend_i32_u((gt+base.I32_wrap_i64(eM))&dm+dm)) >> (uint(bk) % 64)))
	if o < b6 {
		a7 = o
		goto l
	}
	eO = bj - cy
	if eO != 0 {
		goto bq
	}
	dp = b6
br:
	a7 = dp
l:
	aa = a7
	goto b
bs:
	eF = d + 16
	as = *(*int64)(unsafe.Add(a, uint64(d+24)))
	gs = int32(*(*uint8)(unsafe.Add(a, uint64(d))))
	if gs != 0 {
		goto bt
	}
	u = eF
bu:
	if as == 0 {
		a6 = 0
		goto m
	}
	at = 8
	if guarded && uint64(u+at) >= m.MaxMem || !guarded && uint64(u+at)|(m.MemSize.Load()-uint64(u+at+8)) >= 1<<48 {
		panic(oob{})
	}
	eG = *(*int64)(unsafe.Add(a, uint64(u+at)))
	ct = *(*int64)(unsafe.Add(a, uint64(d+at)))
	if eG != ct {
		goto bv
	}
	eK = as
	dj = b2
bw:
	if guarded {
		if uint64(u+24) >= m.MaxMem {
			panic(oob{})
		}
	}
	C = u + 24
	au = eK
	b4 = dj
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+8)) >= 1<<48 {
		panic(oob{})
	}
	cv = *(*int64)(unsafe.Add(a, uint64(C)))
	if cv != 0 {
		goto by
	}
	cx = au
	b5 = b4
bz:
	if cx != 0 {
		C = C + 16
		au = cx
		b4 = b5
		goto bx
	}
	dl = b5
bA:
	a6 = dl
m:
	aa = a6
	goto b
ad:
	switch dg - 1 {
	case 0, 2:
		goto bs
	case 1:
		goto bn
	case 3:
		goto bk
	case 4:
		goto bh
	default:
		b8 = b2
		goto g
	}
ae:
	di = o
	goto af
bt:
	ix = *(*int64)(unsafe.Add(a, uint64(eF)))
	u = ix
	goto bu
bv:
	eH = eG - ct
	if uint64(eH) < uint64(as) {
		goto bB
	}
	cu = as
bC:
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+8)) >= 1<<48 {
		panic(oob{})
	}
	iy = *(*int64)(unsafe.Add(a, uint64(u)))
	eI = 4095
	b3 = base.I32_wrap_i64(int64(uint64(cu+(iy+ct)&eI+eI) >> 12))
	if o < b3 {
		a6 = o
		goto m
	}
	eJ = as - cu
	if eJ == 0 {
		dl = b3
		goto bA
	}
	eK = eJ
	dj = b3
	goto bw
bB:
	cu = eH
	goto bC
by:
	if uint64(cv) < uint64(au) {
		goto bD
	}
	cw = au
bE:
	if guarded && uint64(C-8) >= m.MaxMem || !guarded && uint64(C-8)|(m.MemSize.Load()-uint64(C-8+8)) >= 1<<48 {
		panic(oob{})
	}
	iz = *(*int64)(unsafe.Add(a, uint64(C-8)))
	eL = 4095
	dk = b4 + base.I32_wrap_i64(int64(uint64(cw+iz&eL+eL)>>12))
	if o < dk {
		a6 = o
		goto m
	}
	cx = au - cw
	b5 = dk
	goto bz
bD:
	cw = cv
	goto bE
bo:
	cy = eN
	goto bp
bq:
	if guarded {
		if uint64(D+24) >= m.MaxMem {
			panic(oob{})
		}
	}
	bl = eO
	I = D + 24
	dn = b6
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+4)) >= 1<<48 {
		panic(oob{})
	}
	eP = int64(*(*uint32)(unsafe.Add(a, uint64(I))))
	if uint64(eP) < uint64(bl) {
		goto bG
	}
	cz = bl
bH:
	if !guarded && uint64(I+4)|(m.MemSize.Load()-uint64(I+4+4)) >= 1<<48 {
		panic(oob{})
	}
	gu = *(*int32)(unsafe.Add(a, uint64(I+4)))
	do = 4095
	b7 = dn + base.I32_wrap_i64(int64(uint64(cz+base.I64_extend_i32_u(gu&do+do))>>12))
	if o < b7 {
		a7 = o
		goto l
	}
	eQ = bl - cz
	if eQ != 0 {
		bl = eQ
		I = I + 16
		dn = b7
		goto bF
	}
	dp = b7
	goto br
bG:
	cz = eP
	goto bH
bl:
	dr = o
	goto bm
bi:
	dt = o
	goto bj
ag:
	if guarded && uint64(aw+16) >= m.MaxMem || !guarded && uint64(aw+16)|(m.MemSize.Load()-uint64(aw+16+8)) >= 1<<48 {
		panic(oob{})
	}
	eT = *(*int64)(unsafe.Add(a, uint64(aw+16)))
	if eT != 0 {
		eU = eT
		goto ai
	}
	goto ah
aj:
	eV = -1
	goto ak
al:
	eW = m.G0
	ax = 16
	i = eW - ax
	m.G0 = i
	if guarded && uint64(c+ax) >= m.MaxMem || !guarded && uint64(c+ax)|(m.MemSize.Load()-uint64(c+ax+1)) >= 1<<48 {
		panic(oob{})
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint64(c+ax))))
	if gz&1 != 0 {
		goto bI
	}
	fu = 4294967295
	if guarded && uint64(e+24) >= m.MaxMem || !guarded && uint64(e+24)|(m.MemSize.Load()-uint64(e+24+8)) >= 1<<48 {
		panic(oob{})
	}
	fv = *(*int64)(unsafe.Add(a, uint64(e+24)))
	if uint64(fu) < uint64(fv) {
		goto bJ
	}
	cH = fv
bK:
	if 1048576 <= uint64(cH) {
		goto bL
	}
	fw = cH
bM:
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(i)+8)) = fw
	m.StepsLeft = b - 1
	g = Fn8260(m, i+8, al)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto bN
	}
	cI = c + 80
	bv = c + 82
	if !guarded && uint64(bv)|(m.MemSize.Load()-uint64(bv+2)) >= 1<<48 {
		panic(oob{})
	}
	hc = int32(*(*uint16)(unsafe.Add(a, uint64(bv))))
	iU = *(*int64)(unsafe.Add(a, uint64(i)+8))
	fx = c + 48
	aB = iU
	dE = hc
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iV = *(*int64)(unsafe.Add(a, uint64(c+32)))
	dF = 0
	m.StepsLeft = b - 1
	aC = Fn8717(m, e, iV+16, aB, cI, (dE-1)&65535, dF, dF)
	a = m.M
	b = m.StepsLeft
	if aC <= 0 {
		goto bP
	}
	hf = *(*int32)(unsafe.Add(a, uint64(fx)))
	dG = hf + base.I32_wrap_i64(aC)
	*(*int32)(unsafe.Add(a, uint64(fx))) = dG
	fy = aB - aC
	if aC != aB {
		goto bQ
	}
bR:
	*(*int64)(unsafe.Add(a, uint64(i)+8)) = fy
	dI = dG
bS:
	fz = c + 32
	K = *(*int64)(unsafe.Add(a, uint64(fz)))
	if guarded && uint64(K) >= m.MaxMem || !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(K))) = g
	if !guarded && uint64(K+12)|(m.MemSize.Load()-uint64(K+12+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(K+12))) = 0
	*(*int32)(unsafe.Add(a, uint64(K+8))) = dI
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+1)) >= 1<<48 {
		panic(oob{})
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint64(e))))
	if uint32(hh) <= 1 {
		goto bT
	}
bU:
	iW = *(*int64)(unsafe.Add(a, uint64(fz)))
	iX = int64(*(*uint16)(unsafe.Add(a, uint64(c+80))))
	W = iW + iX<<4
	cJ = c + 48
	hk = *(*int32)(unsafe.Add(a, uint64(cJ)))
	ab = hk & (base.I32_wrap_i64(al) - 1)
	if ab == 0 {
		goto n
	}
	fB = base.I64_extend_i32_u(ab)
	m.StepsLeft = b - 1
	Fn8702(m, e, fB)
	a = m.M
	b = m.StepsLeft
	hl = *(*int32)(unsafe.Add(a, uint64(cJ)))
	*(*int32)(unsafe.Add(a, uint64(cJ))) = hl - ab
	if guarded && uint64(W+8) >= m.MaxMem || !guarded && uint64(W+8)|(m.MemSize.Load()-uint64(W+8+4)) >= 1<<48 {
		panic(oob{})
	}
	ce = *(*int32)(unsafe.Add(a, uint64(W+8)))
	if uint32(ce) <= uint32(ab) {
		goto bV
	}
	p = W
	cg = ce
	dO = ab
bW:
	dP = cg - dO
	if guarded && uint64(p+8) >= m.MaxMem || !guarded && uint64(p+8)|(m.MemSize.Load()-uint64(p+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(p+8))) = dP
	if !guarded && uint64(p+12)|(m.MemSize.Load()-uint64(p+12+4)) >= 1<<48 {
		panic(oob{})
	}
	ho = *(*int32)(unsafe.Add(a, uint64(p+12)))
	dQ = ho - 1
	dR = 12
	dS = int32(uint32(dQ+cg) >> (uint(dR) % 32))
	dT = int32(uint32(dP+dQ) >> (uint(dR) % 32))
	if dS == dT {
		goto n
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint64(c+20))))
	if hp&1 == 0 {
		goto n
	}
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+8)) >= 1<<48 {
		panic(oob{})
	}
	aE = *(*int64)(unsafe.Add(a, uint64(p)))
	if guarded && uint64(aE+8) >= m.MaxMem || !guarded && uint64(aE+8)|(m.MemSize.Load()-uint64(aE+8+8)) >= 1<<48 {
		panic(oob{})
	}
	fI = *(*int64)(unsafe.Add(a, uint64(aE+8)))
	fJ = 1
	if fI&fJ == 0 {
		goto bX
	}
	fK = fI - fJ
bY:
	m.StepsLeft = b - 1
	Fn3176(m, fK, base.I64_extend_i32_u(dS-dT))
	a = m.M
	b = m.StepsLeft
n:
	ch = 0
bZ:
	if ch == 0 {
		goto b0
	}
	fL = base.I64_extend_i32_u(ch)
b1:
	dU = 1
	if guarded && uint64(g+52) >= m.MaxMem || !guarded && uint64(g+52)|(m.MemSize.Load()-uint64(g+52+4)) >= 1<<48 {
		panic(oob{})
	}
	hq = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(g+52))), base.Ui32(dU)))
	if hq == dU {
		goto b2
	}
b3:
	s = base.I32_wrap_i64(fL)
a:
	m.G0 = i + 16
	ac = s
	goto am
b4:
	dW = -22
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	hu = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if hu != 0 {
		s = dW
		goto a
	}
	hv = 1
	*(*uint8)(unsafe.Add(a, _consts[1])) = uint8(hv)
	fN = 0
	m.StepsLeft = b - 1
	Fn427(m, 497288, 1404, fN, fN)
	a = m.M
	b = m.StepsLeft
	s = dW
	goto a
bI:
	gA = int32(*(*uint8)(unsafe.Add(a, uint64(c+20))))
	if gA&2 != 0 {
		goto b5
	}
	gD = *(*int32)(unsafe.Add(a, uint64(c+48)))
	if gD != 0 {
		goto b6
	}
	bo = c + 80
	if !guarded && uint64(bo)|(m.MemSize.Load()-uint64(bo+2)) >= 1<<48 {
		panic(oob{})
	}
	gG = int32(*(*uint16)(unsafe.Add(a, uint64(bo))))
	bp = c + 82
	if !guarded && uint64(bp)|(m.MemSize.Load()-uint64(bp+2)) >= 1<<48 {
		panic(oob{})
	}
	gH = int32(*(*uint16)(unsafe.Add(a, uint64(bp))))
	if uint32(gH) <= uint32(gG) {
		goto b4
	}
	eZ = 4294967295
	if guarded && uint64(e+24) >= m.MaxMem || !guarded && uint64(e+24)|(m.MemSize.Load()-uint64(e+24+8)) >= 1<<48 {
		panic(oob{})
	}
	e0 = *(*int64)(unsafe.Add(a, uint64(e+24)))
	if uint64(eZ) < uint64(e0) {
		goto b7
	}
	e1 = e0
b8:
	if guarded {
		if uint64(eW)+uint64(_consts[2]) >= m.MaxMem {
			panic(oob{})
		}
	}
	R = e1
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = 1048576
	if uint64(e2) <= uint64(R) {
		goto ca
	}
	bq = R
cb:
	if uint64(al<<1) < uint64(bq) {
		goto cc
	}
	cA = bq
cd:
	if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(i)+8)) = cA
	iH = int64(*(*uint32)(unsafe.Add(a, uint64(c+48))))
	if uint64(4294967295-cA) < uint64(iH) {
		goto o
	}
	m.StepsLeft = b - 1
	y = Fn8260(m, i+8, al)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto o
	}
	iI = *(*int64)(unsafe.Add(a, uint64(i)+8))
	v = iI & (0 - al)
	*(*int64)(unsafe.Add(a, uint64(i)+8)) = v
	if uint64(v) < 4294967296 {
		goto x
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[3]) {
		panic(oob{})
	}
	gM = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if gM != 0 {
		goto x
	}
	gN = 1
	*(*uint8)(unsafe.Add(a, _consts[4])) = uint8(gN)
	e5 = 0
	m.StepsLeft = b - 1
	Fn427(m, 497288, 1081, e5, e5)
	a = m.M
	b = m.StepsLeft
x:
	gO = int32(*(*uint8)(unsafe.Add(a, uint64(c+20))))
	if gO&2 == 0 {
		goto y
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[5]) {
		panic(oob{})
	}
	gP = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if gP != 0 {
		goto y
	}
	gQ = 1
	*(*uint8)(unsafe.Add(a, _consts[6])) = uint8(gQ)
	e6 = 0
	m.StepsLeft = b - 1
	Fn427(m, 497288, 1009, e6, e6)
	a = m.M
	b = m.StepsLeft
y:
	cb = base.I32_wrap_i64(v)
	cc = int32(*(*uint16)(unsafe.Add(a, uint64(c+80))))
	gR = int32(*(*uint16)(unsafe.Add(a, uint64(c+82))))
	if uint32(cc) < uint32(gR) {
		goto ce
	}
cf:
	if !guarded && m.MemSize.Load() < uint64(_consts[7]) {
		panic(oob{})
	}
	gT = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if gT != 0 {
		cd = cc
		goto z
	}
	gU = 1
	*(*uint8)(unsafe.Add(a, _consts[5])) = uint8(gU)
	e7 = 0
	m.StepsLeft = b - 1
	Fn427(m, 497288, 1010, e7, e7)
	a = m.M
	b = m.StepsLeft
	gV = int32(*(*uint16)(unsafe.Add(a, uint64(c+80))))
	cd = gV
z:
	iJ = *(*int64)(unsafe.Add(a, uint64(c+32)))
	J = iJ + base.I64_extend_i32_u(cd)&65535<<4
	if guarded && uint64(J) >= m.MaxMem || !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(J))) = y + 0
	if !guarded && uint64(J+12)|(m.MemSize.Load()-uint64(J+12+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(J+12))) = base.I32_wrap_i64(int64(0)) & 4095
	*(*int32)(unsafe.Add(a, uint64(J+8))) = cb
	e8 = c + 48
	gW = *(*int32)(unsafe.Add(a, uint64(e8)))
	*(*int32)(unsafe.Add(a, uint64(e8))) = gW + cb
	e9 = c + 80
	gX = int32(*(*uint16)(unsafe.Add(a, uint64(e9))))
	gY = gX + 1
	*(*uint16)(unsafe.Add(a, uint64(e9))) = uint16(gY)
	if guarded && uint64(e+1) >= m.MaxMem || !guarded && uint64(e+1)|(m.MemSize.Load()-uint64(e+1+1)) >= 1<<48 {
		panic(oob{})
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint64(e+1))))
	if gZ == 1 {
		goto cg
	}
	cB = 0 + v
	if base.B2i32(uint64(v) <= uint64(cB))&base.B2i32(uint64(cB) < 4097) != 0 {
		goto A
	}
	if guarded && uint64(y+8) >= m.MaxMem || !guarded && uint64(y+8)|(m.MemSize.Load()-uint64(y+8+8)) >= 1<<48 {
		panic(oob{})
	}
	fa = *(*int64)(unsafe.Add(a, uint64(y+8)))
	fb = 1
	if fa&fb == 0 {
		goto ch
	}
	z = fa - fb
ci:
	fc = (y-z)<<6 + cB
	if uint64(v) <= uint64(fc) {
		goto cj
	}
ck:
	cC = 0
	m.StepsLeft = b - 1
	Fn427(m, 511936, 356, cC, cC)
	a = m.M
	b = m.StepsLeft
	fm = cC
cl:
	cF = fm
cm:
	if uint64(cF) < uint64(v) {
		goto cn
	}
	ft = R - v
	if ft == 0 {
		goto o
	}
	g9 = int32(*(*uint16)(unsafe.Add(a, uint64(bo))))
	ha = int32(*(*uint16)(unsafe.Add(a, uint64(bp))))
	if uint32(g9) < uint32(ha) {
		R = ft
		goto b9
	}
o:
	hb = *(*int32)(unsafe.Add(a, uint64(c+48)))
	if hb != 0 {
		goto co
	}
	dD = -12
cp:
	s = dD
	goto a
b5:
	du = -22
	if !guarded && m.MemSize.Load() < uint64(_consts[8]) {
		panic(oob{})
	}
	gB = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if gB != 0 {
		s = du
		goto a
	}
	gC = 1
	*(*uint8)(unsafe.Add(a, _consts[9])) = uint8(gC)
	eX = 0
	m.StepsLeft = b - 1
	Fn427(m, 497288, 1400, eX, eX)
	a = m.M
	b = m.StepsLeft
	s = du
	goto a
b6:
	dv = -22
	if !guarded && m.MemSize.Load() < uint64(_consts[1]) {
		panic(oob{})
	}
	gE = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if gE != 0 {
		s = dv
		goto a
	}
	gF = 1
	*(*uint8)(unsafe.Add(a, _consts[8])) = uint8(gF)
	eY = 0
	m.StepsLeft = b - 1
	Fn427(m, 497288, 1402, eY, eY)
	a = m.M
	b = m.StepsLeft
	s = dv
	goto a
b7:
	e1 = eZ
	goto b8
ca:
	bq = e2
	goto cb
cc:
	gI = base.B2i32(uint64(R) < 65536)
	if uint64(R) < 65536 {
		goto cq
	}
	e3 = 32
cr:
	ay = bq << (uint(e3) % 64)
	gJ = base.B2i32(uint64(ay) < 72057594037927936)
	if uint64(ay) < 72057594037927936 {
		goto cs
	}
	U = ay
ct:
	gK = base.B2i32(uint64(U) < 1152921504606846976)
	if uint64(U) < 1152921504606846976 {
		goto cu
	}
	dw = -1
cv:
	if uint64(R) < 65536 {
		goto cw
	}
	ca = 31
cx:
	if uint64(ay) < 72057594037927936 {
		goto cy
	}
	dx = ca
cz:
	if uint64(U) < 1152921504606846976 {
		goto cA
	}
	V = U
cB:
	gL = base.B2i32(uint64(V) < 4611686018427387904)
	if uint64(V) < 4611686018427387904 {
		goto cC
	}
	dy = 1
cD:
	if uint64(V) < 4611686018427387904 {
		goto cE
	}
	e4 = V
cF:
	cA = int64(1) << (uint(base.I64_extend_i32_u(dw+dx+dy-base.B2i32(0 <= e4))) % 64)
	goto cd
cq:
	e3 = 48
	goto cr
cs:
	U = ay << 8
	goto ct
cu:
	dw = -5
	goto cv
cw:
	ca = 15
	goto cx
cy:
	dx = ca - 8
	goto cz
cA:
	V = U << 4
	goto cB
cC:
	dy = -1
	goto cD
cE:
	e4 = V << 2
	goto cF
ce:
	gS = *(*int32)(unsafe.Add(a, uint64(c+48)))
	if uint32(gS) <= uint32(cb^-1) {
		cd = cc
		goto z
	}
	goto cf
cg:
	m.StepsLeft = b - 1
	iK = Fn8697(m, y, 0, v, e)
	a = m.M
	b = m.StepsLeft
	cF = iK
	goto cm
A:
	cD = 0
	cE = y + cD
	br = v
	bs = cD
	ff = cD
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[10]) {
		panic(oob{})
	}
	iN = *(*int64)(unsafe.Add(a, _consts[11]))
	fg = 4096 - bs
	if uint64(br) < uint64(fg) {
		goto cH
	}
	fh = fg
cI:
	m.StepsLeft = b - 1
	bt = Fn8693(m, (cE-iN)<<6+bs, fh, e)
	a = m.M
	b = m.StepsLeft
	fi = bt + ff
	if bt == 0 {
		goto cJ
	}
	bu = bt + bs
	g0 = base.B2i32(bu == 4096)
	if bu == 4096 {
		goto cK
	}
	fj = bu
cL:
	if bu == 4096 {
		goto cM
	}
	fk = 0
cN:
	fl = br - bt
	if fl != 0 {
		cE = cE + fk
		br = fl
		bs = fj
		ff = fi
		goto cG
	}
cJ:
	fm = fi
	goto cl
ch:
	z = y
	goto ci
cj:
	fd = 0
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+8)) >= 1<<48 {
		panic(oob{})
	}
	iL = *(*int64)(unsafe.Add(a, uint64(z)))
	if iL&64 != fd {
		goto cO
	}
	fe = fd
cP:
	if uint64(fc) <= uint64(int64(4096)<<(uint(fe)%64)) {
		goto A
	}
	goto ck
cO:
	if guarded && uint64(z - -64) >= m.MaxMem || !guarded && uint64(z - -64)|(m.MemSize.Load()-uint64(z - -64 + 1)) >= 1<<48 {
		panic(oob{})
	}
	iM = int64(*(*uint8)(unsafe.Add(a, uint64(z - -64))))
	fe = iM
	goto cP
cH:
	fh = br
	goto cI
cK:
	fj = 0
	goto cL
cM:
	fk = 64
	goto cN
cn:
	iO = int64(*(*uint32)(unsafe.Add(a, uint64(c+48))))
	m.StepsLeft = b - 1
	Fn8702(m, e, iO+(cF-v))
	a = m.M
	b = m.StepsLeft
	g1 = int32(*(*uint8)(unsafe.Add(a, uint64(c+20))))
	if g1&2 == 0 {
		goto B
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[9]) {
		panic(oob{})
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if g2 != 0 {
		goto B
	}
	g3 = 1
	*(*uint8)(unsafe.Add(a, _consts[12])) = uint8(g3)
	fn = 0
	m.StepsLeft = b - 1
	Fn427(m, 497429, 245, fn, fn)
	a = m.M
	b = m.StepsLeft
B:
	fo = c + 80
	g4 = int32(*(*uint16)(unsafe.Add(a, uint64(fo))))
	if g4 != 0 {
		goto cQ
	}
cR:
	s = -14
	goto a
cQ:
	fp = *(*int64)(unsafe.Add(a, uint64(c+32)))
	if guarded {
		if uint64(fp) >= m.MaxMem {
			panic(oob{})
		}
	}
	az = fp
	dz = 0
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[13]) {
		panic(oob{})
	}
	iP = *(*int64)(unsafe.Add(a, _consts[14]))
	if !guarded && uint64(az)|(m.MemSize.Load()-uint64(az+8)) >= 1<<48 {
		panic(oob{})
	}
	aA = *(*int64)(unsafe.Add(a, uint64(az)))
	if guarded && uint64(aA+8) >= m.MaxMem || !guarded && uint64(aA+8)|(m.MemSize.Load()-uint64(aA+8+8)) >= 1<<48 {
		panic(oob{})
	}
	fq = *(*int64)(unsafe.Add(a, uint64(aA+8)))
	fr = 1
	if fq&fr == 0 {
		goto cT
	}
	f = fq - fr
cU:
	if !guarded && m.MemSize.Load() < uint64(_consts[10]) {
		panic(oob{})
	}
	iQ = *(*int64)(unsafe.Add(a, _consts[11]))
	if iP == (f-iQ)>>6 {
		goto C
	}
	dA = 1
	if guarded && uint64(f+52) >= m.MaxMem || !guarded && uint64(f+52)|(m.MemSize.Load()-uint64(f+52+4)) >= 1<<48 {
		panic(oob{})
	}
	g5 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(f+52))), base.Ui32(dA)))
	if g5 != dA {
		goto C
	}
	cG = 0
	iR = m.G0
	w = iR - 16
	m.G0 = w
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(w)+8)) = cG
	*(*int64)(unsafe.Add(a, uint64(w))) = cG
	m.StepsLeft = b - 1
	Fn2825(m, f, w+8, w)
	a = m.M
	b = m.StepsLeft
	fs = *(*int64)(unsafe.Add(a, uint64(w)+8))
	if fs != cG {
		goto cV
	}
cW:
	g6 = *(*int32)(unsafe.Add(a, _consts[15]))
	if 0 < g6 {
		goto cX
	}
cY:
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	iT = *(*int64)(unsafe.Add(a, uint64(f)))
	if iT&64 != 0 {
		goto cZ
	}
	dB = 0
c0:
	m.StepsLeft = b - 1
	Fn3404(m, f, dB)
	a = m.M
	b = m.StepsLeft
	m.G0 = w + 16
C:
	dC = dz + 1
	g8 = int32(*(*uint16)(unsafe.Add(a, uint64(fo))))
	if uint32(dC) < uint32(g8) {
		az = az + 16
		dz = dC
		goto cS
	}
	goto cR
cT:
	f = aA
	goto cU
cV:
	iS = *(*int64)(unsafe.Add(a, uint64(w)))
	m.StepsLeft = b - 1
	Fn1536(m, fs+80, iS)
	a = m.M
	b = m.StepsLeft
	goto cW
cX:
	m.StepsLeft = b - 1
	Fn3780(m, f)
	a = m.M
	b = m.StepsLeft
	goto cY
cZ:
	if guarded && uint64(f - -64) >= m.MaxMem || !guarded && uint64(f - -64)|(m.MemSize.Load()-uint64(f - -64 + 1)) >= 1<<48 {
		panic(oob{})
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint64(f - -64))))
	dB = g7
	goto c0
co:
	dD = 0
	goto cp
bJ:
	cH = fu
	goto bK
bL:
	fw = 1048576
	goto bM
bN:
	s = -12
	goto a
b0:
	bw = *(*int64)(unsafe.Add(a, uint64(c+32)))
	ht = *(*int32)(unsafe.Add(a, uint64(c+48)))
	if guarded && uint64(bw+8) >= m.MaxMem || !guarded && uint64(bw+8)|(m.MemSize.Load()-uint64(bw+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(bw+8))) = ht
	s = 0
	goto a
bP:
	*(*int64)(unsafe.Add(a, uint64(i)+8)) = aB
	hd = int32(*(*uint16)(unsafe.Add(a, uint64(cI))))
	if hd == 0 {
		fL = aC
		goto b1
	}
	he = *(*int32)(unsafe.Add(a, uint64(c+48)))
	dI = he
	goto bS
bQ:
	hg = int32(*(*uint16)(unsafe.Add(a, uint64(cI))))
	dH = int32(*(*uint16)(unsafe.Add(a, uint64(bv))))
	if hg < dH-1 {
		aB = fy
		dE = dH
		goto bO
	}
	goto bR
bT:
	fA = c + 20
	hi = int32(*(*uint16)(unsafe.Add(a, uint64(fA))))
	hj = hi | 1
	*(*uint16)(unsafe.Add(a, uint64(fA))) = uint16(hj)
	goto bU
bV:
	fC = c + 80
	h = W
	dJ = ce
	fD = fB
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint64(c+20))))
	if hm&1 != 0 {
		goto c2
	}
c3:
	hn = int32(*(*uint16)(unsafe.Add(a, uint64(fC))))
	dN = hn - 1
	*(*uint16)(unsafe.Add(a, uint64(fC))) = uint16(dN)
	if dN&65535 == 0 {
		goto c4
	}
	L = 8
	fH = h - 16
	if guarded && uint64(h+L) >= m.MaxMem || !guarded && uint64(h+L)|(m.MemSize.Load()-uint64(h+L+4)) >= 1<<48 {
		panic(oob{})
	}
	iY = int64(*(*uint32)(unsafe.Add(a, uint64(h+L))))
	cK = fD - iY
	if guarded && uint64(h-L) >= m.MaxMem || !guarded && uint64(h-L)|(m.MemSize.Load()-uint64(h-L+4)) >= 1<<48 {
		panic(oob{})
	}
	cf = *(*int32)(unsafe.Add(a, uint64(h-L)))
	if uint64(base.I64_extend_i32_u(cf)) <= uint64(cK) {
		h = fH
		dJ = cf
		fD = cK
		goto c1
	}
	p = fH
	cg = cf
	dO = base.I32_wrap_i64(cK)
	goto bW
c2:
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	aD = *(*int64)(unsafe.Add(a, uint64(h)))
	if guarded && uint64(aD+8) >= m.MaxMem || !guarded && uint64(aD+8)|(m.MemSize.Load()-uint64(aD+8+8)) >= 1<<48 {
		panic(oob{})
	}
	fE = *(*int64)(unsafe.Add(a, uint64(aD+8)))
	fF = 1
	if fE&fF == 0 {
		goto c5
	}
	fG = fE - fF
c6:
	if !guarded && uint64(h+12)|(m.MemSize.Load()-uint64(h+12+4)) >= 1<<48 {
		panic(oob{})
	}
	dK = *(*int32)(unsafe.Add(a, uint64(h+12)))
	dL = 1
	dM = 12
	m.StepsLeft = b - 1
	Fn3176(m, fG, base.I64_extend_i32_u(int32(uint32(dJ+dK-dL)>>(uint(dM)%32))-int32(uint32(dK)>>(uint(dM)%32))+dL))
	a = m.M
	b = m.StepsLeft
	goto c3
c5:
	fG = aD
	goto c6
c4:
	ch = -14
	goto bZ
bX:
	fK = aE
	goto bY
b2:
	cL = 0
	iZ = m.G0
	x = iZ - 16
	m.G0 = x
	if guarded && uint64(x) >= m.MaxMem || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(x)+8)) = cL
	*(*int64)(unsafe.Add(a, uint64(x))) = cL
	m.StepsLeft = b - 1
	Fn2825(m, g, x+8, x)
	a = m.M
	b = m.StepsLeft
	fM = *(*int64)(unsafe.Add(a, uint64(x)+8))
	if fM != cL {
		goto c7
	}
c8:
	if !guarded && m.MemSize.Load() < uint64(_consts[16]) {
		panic(oob{})
	}
	hr = *(*int32)(unsafe.Add(a, _consts[15]))
	if 0 < hr {
		goto c9
	}
da:
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	i1 = *(*int64)(unsafe.Add(a, uint64(g)))
	if i1&64 != 0 {
		goto db
	}
	dV = 0
dc:
	m.StepsLeft = b - 1
	Fn3404(m, g, dV)
	a = m.M
	b = m.StepsLeft
	m.G0 = x + 16
	goto b3
c7:
	i0 = *(*int64)(unsafe.Add(a, uint64(x)))
	m.StepsLeft = b - 1
	Fn1536(m, fM+80, i0)
	a = m.M
	b = m.StepsLeft
	goto c8
c9:
	m.StepsLeft = b - 1
	Fn3780(m, g)
	a = m.M
	b = m.StepsLeft
	goto da
db:
	if guarded && uint64(g - -64) >= m.MaxMem || !guarded && uint64(g - -64)|(m.MemSize.Load()-uint64(g - -64 + 1)) >= 1<<48 {
		panic(oob{})
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint64(g - -64))))
	dV = hs
	goto dc
an:
	bz = int64(*(*uint32)(unsafe.Add(a, uint64(c+48))))
	if a3&134217728 == 0 {
		goto D
	}
	i2 = *(*int64)(unsafe.Add(a, uint64(l0+56)))
	i3 = *(*int64)(unsafe.Add(a, uint64(eo)))
	cM = i2 + i3
	i4 = *(*int64)(unsafe.Add(a, uint64(l0+8)))
	fO = *(*int64)(unsafe.Add(a, uint64(l0+16)))
	hy = int32(*(*uint16)(unsafe.Add(a, uint64(l0+136))))
	if hy != 0 {
		goto dd
	}
	fR = cM
de:
	fS = fR - i4
	if uint64(fO) < uint64(fS) {
		goto df
	}
	fT = fS
dg:
	if fT == bz {
		goto D
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[17]) {
		panic(oob{})
	}
	hz = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if hz == 0 {
		goto dh
	}
di:
	hB = int32(*(*uint8)(unsafe.Add(a, uint64(l1+36))))
	if hB&16 == 0 {
		goto dj
	}
	m.StepsLeft = b - 1
	Fn8261(m, c, 1, 0)
	a = m.M
	b = m.StepsLeft
E:
	ji = m.G0
	q = ji - 32
	m.G0 = q
	if guarded && uint64(c+20) >= m.MaxMem || !guarded && uint64(c+20)|(m.MemSize.Load()-uint64(c+20+1)) >= 1<<48 {
		panic(oob{})
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint64(c+20))))
	if hQ&16 != 0 {
		goto dk
	}
dl:
	if guarded && uint64(c+18) >= m.MaxMem || !guarded && uint64(c+18)|(m.MemSize.Load()-uint64(c+18+1)) >= 1<<48 {
		panic(oob{})
	}
	hT = int32(*(*uint8)(unsafe.Add(a, uint64(c+18))))
	if hT&128 != 0 {
		goto dm
	}
dn:
	m.StepsLeft = b - 1
	Fn8252(m, c)
	a = m.M
	b = m.StepsLeft
p:
	m.G0 = q + 32
	aX = T
	X = an
	S = -22
	goto s
dj:
	if guarded && uint64(c+20) >= m.MaxMem || !guarded && uint64(c+20)|(m.MemSize.Load()-uint64(c+20+1)) >= 1<<48 {
		panic(oob{})
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint64(c+20))))
	if hP&1 == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn8257(m, c, 0)
	a = m.M
	b = m.StepsLeft
	goto E
D:
	dX = *(*int32)(unsafe.Add(a, uint64(cl)))
	if dX&1073741824 != 0 {
		goto do
	}
	if dX&-2147483632 != -2147483648 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn8267(m, c)
	a = m.M
	b = m.StepsLeft
F:
	bA = *(*int64)(unsafe.Add(a, uint64(Q)))
	if guarded && uint64(bA+24) >= m.MaxMem || !guarded && uint64(bA+24)|(m.MemSize.Load()-uint64(bA+24+8)) >= 1<<48 {
		panic(oob{})
	}
	i9 = *(*int64)(unsafe.Add(a, uint64(bA+24)))
	if i9 != 0 {
		goto dp
	}
dq:
	E = *(*int64)(unsafe.Add(a, uint64(l1)))
	aH = 32
	dY = 1
	hD = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(l1+aH))), base.Ui32(dY)))
	if guarded && uint64(E+aH) >= m.MaxMem || !guarded && uint64(E+aH)|(m.MemSize.Load()-uint64(E+aH+1)) >= 1<<48 {
		panic(oob{})
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint64(E+aH))))
	if hE&dY == 0 {
		goto G
	}
	if guarded && uint64(E+16) >= m.MaxMem || !guarded && uint64(E+16)|(m.MemSize.Load()-uint64(E+16+8)) >= 1<<48 {
		panic(oob{})
	}
	jb = *(*int64)(unsafe.Add(a, uint64(E+16)))
	if jb == 0 {
		goto G
	}
	aI = c + 16
	if guarded && uint64(aI) >= m.MaxMem || !guarded && uint64(aI)|(m.MemSize.Load()-uint64(aI+4)) >= 1<<48 {
		panic(oob{})
	}
	hF = *(*int32)(unsafe.Add(a, uint64(aI)))
	*(*int32)(unsafe.Add(a, uint64(aI))) = hF | 4194304
	*(*int64)(unsafe.Add(a, uint64(E+24))) = c
G:
	aJ = *(*int64)(unsafe.Add(a, uint64(am)))
	if aJ == 0 {
		goto H
	}
	if guarded && uint64(aJ+8) >= m.MaxMem || !guarded && uint64(aJ+8)|(m.MemSize.Load()-uint64(aJ+8+8)) >= 1<<48 {
		panic(oob{})
	}
	fV = *(*int64)(unsafe.Add(a, uint64(aJ+8)))
	if fV == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	m.T0[fV].(func(*base.Module, int64, int64, int64))(m, l0, c, T)
	a = m.M
	b = m.StepsLeft
	aV = bz
	goto t
dd:
	i5 = *(*int64)(unsafe.Add(a, uint64(l0+128)))
	i6 = *(*int64)(unsafe.Add(a, uint64(l0+120)))
	fP = i5 + i6
	if uint64(cM) < uint64(fP) {
		goto dr
	}
	fQ = fP
ds:
	fR = fQ
	goto de
dr:
	fQ = cM
	goto ds
df:
	fT = fO
	goto dg
dh:
	hA = 1
	*(*uint8)(unsafe.Add(a, _consts[18])) = uint8(hA)
	fU = 0
	m.StepsLeft = b - 1
	Fn427(m, 307782, 370, fU, fU)
	a = m.M
	b = m.StepsLeft
	goto di
do:
	i7 = m.G1
	aF = i7 + 1912
	if guarded && uint64(aF) >= m.MaxMem || !guarded && uint64(aF)|(m.MemSize.Load()-uint64(aF+8)) >= 1<<48 {
		panic(oob{})
	}
	i8 = *(*int64)(unsafe.Add(a, uint64(aF)))
	*(*int64)(unsafe.Add(a, uint64(aF))) = i8 + bz
	goto F
dp:
	ja = *(*int64)(unsafe.Add(a, uint64(l1)))
	aG = ja + 32
	if guarded && uint64(aG) >= m.MaxMem || !guarded && uint64(aG)|(m.MemSize.Load()-uint64(aG+4)) >= 1<<48 {
		panic(oob{})
	}
	hC = *(*int32)(unsafe.Add(a, uint64(aG)))
	*(*int32)(unsafe.Add(a, uint64(aG))) = hC & -2
	goto dq
H:
	hG = int32(*(*uint8)(unsafe.Add(a, uint64(en))))
	if hG&128 == 0 {
		goto I
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[18]) {
		panic(oob{})
	}
	hH = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if hH != 0 {
		goto I
	}
	hI = 1
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(hI)
	fW = 0
	m.StepsLeft = b - 1
	Fn427(m, 307782, 80, fW, fW)
	a = m.M
	b = m.StepsLeft
I:
	if guarded && uint64(c+16) >= m.MaxMem || !guarded && uint64(c+16)|(m.MemSize.Load()-uint64(c+16+1)) >= 1<<48 {
		panic(oob{})
	}
	fX = int64(*(*uint8)(unsafe.Add(a, uint64(c+16))))
	if 1 < uint64(fX) {
		goto e
	}
	if base.I32_wrap_i64(fX) != 1 {
		goto dt
	}
	hL = *(*int32)(unsafe.Add(a, uint64(c+48)))
	d0 = m.G2
	m.G2 = 0
	bD = m.G1
	if guarded && uint64(bD+12) >= m.MaxMem || !guarded && uint64(bD+12)|(m.MemSize.Load()-uint64(bD+12+4)) >= 1<<48 {
		panic(oob{})
	}
	bE = int64(*(*uint32)(unsafe.Add(a, uint64(bD+12))))
	if guarded && uint64(bE<<3+12018992) >= m.MaxMem || !guarded && uint64(bE<<3+12018992)|(m.MemSize.Load()-uint64(bE<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	jg = *(*int64)(unsafe.Add(a, uint64(bE<<3+12018992)))
	aN = jg + 108592
	if guarded && uint64(aN) >= m.MaxMem || !guarded && uint64(aN)|(m.MemSize.Load()-uint64(aN+8)) >= 1<<48 {
		panic(oob{})
	}
	jh = *(*int64)(unsafe.Add(a, uint64(aN)))
	*(*int64)(unsafe.Add(a, uint64(aN))) = jh + base.I64_extend_i32_u(int32(uint32(hL)>>9))
	if d0 != 1 {
		goto J
	}
	bF = m.G3
	if guarded && uint64(bF) >= m.MaxMem || !guarded && uint64(bF)|(m.MemSize.Load()-uint64(bF+4)) >= 1<<48 {
		panic(oob{})
	}
	hM = *(*int32)(unsafe.Add(a, uint64(bF)))
	if hM == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
e:
	hN = int32(*(*uint16)(unsafe.Add(a, uint64(c+22))))
	if uint32(hN) <= 8191 {
		goto du
	}
dv:
	m.StepsLeft = b - 1
	Fn8312(m, c)
	a = m.M
	b = m.StepsLeft
	aV = bz
	goto t
dt:
	aK = m.G1
	aL = aK + 1904
	if guarded && uint64(aL) >= m.MaxMem || !guarded && uint64(aL)|(m.MemSize.Load()-uint64(aL+8)) >= 1<<48 {
		panic(oob{})
	}
	jc = *(*int64)(unsafe.Add(a, uint64(aL)))
	fY = c + 48
	jd = int64(*(*uint32)(unsafe.Add(a, uint64(fY))))
	*(*int64)(unsafe.Add(a, uint64(aL))) = jc + jd
	hJ = *(*int32)(unsafe.Add(a, uint64(fY)))
	dZ = m.G2
	m.G2 = 0
	if guarded && uint64(aK+12) >= m.MaxMem || !guarded && uint64(aK+12)|(m.MemSize.Load()-uint64(aK+12+4)) >= 1<<48 {
		panic(oob{})
	}
	bB = int64(*(*uint32)(unsafe.Add(a, uint64(aK+12))))
	if guarded && uint64(bB<<3+12018992) >= m.MaxMem || !guarded && uint64(bB<<3+12018992)|(m.MemSize.Load()-uint64(bB<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	je = *(*int64)(unsafe.Add(a, uint64(bB<<3+12018992)))
	aM = je + 108584
	if guarded && uint64(aM) >= m.MaxMem || !guarded && uint64(aM)|(m.MemSize.Load()-uint64(aM+8)) >= 1<<48 {
		panic(oob{})
	}
	jf = *(*int64)(unsafe.Add(a, uint64(aM)))
	*(*int64)(unsafe.Add(a, uint64(aM))) = jf + base.I64_extend_i32_u(int32(uint32(hJ)>>9))
	if dZ != 1 {
		goto dw
	}
	bC = m.G3
	if guarded && uint64(bC) >= m.MaxMem || !guarded && uint64(bC)|(m.MemSize.Load()-uint64(bC+4)) >= 1<<48 {
		panic(oob{})
	}
	hK = *(*int32)(unsafe.Add(a, uint64(bC)))
	if hK != 0 {
		m.StepsLeft = b - 1
		Fn166(m)
		a = m.M
		b = m.StepsLeft
		goto e
	}
dw:
	m.G2 = dZ
	goto e
J:
	m.G2 = d0
	goto e
du:
	j = m.G1
	if guarded && uint64(j+1840) >= m.MaxMem || !guarded && uint64(j+1840)|(m.MemSize.Load()-uint64(j+1840+8)) >= 1<<48 {
		panic(oob{})
	}
	aO = *(*int64)(unsafe.Add(a, uint64(j+1840)))
	if aO == 0 {
		goto dx
	}
	if guarded && uint64(aO+12) >= m.MaxMem || !guarded && uint64(aO+12)|(m.MemSize.Load()-uint64(aO+12+2)) >= 1<<48 {
		panic(oob{})
	}
	d4 = int32(*(*uint16)(unsafe.Add(a, uint64(aO+12))))
	if 8191 < uint32(d4) {
		ea = d4
		goto dy
	}
	if guarded && uint64(j+832) >= m.MaxMem || !guarded && uint64(j+832)|(m.MemSize.Load()-uint64(j+832+4)) >= 1<<48 {
		panic(oob{})
	}
	cj = *(*int32)(unsafe.Add(a, uint64(j+832)))
	if cj == 5 {
		a8 = 24576
		goto q
	}
	d5 = 8192
	if uint32(cj-1) < 2 {
		goto dz
	}
	d6 = 16384
dA:
	if cj == 6 {
		goto dB
	}
	d7 = d6
dC:
	a8 = d7
q:
	if guarded && uint64(j+112) >= m.MaxMem || !guarded && uint64(j+112)|(m.MemSize.Load()-uint64(j+112+4)) >= 1<<48 {
		panic(oob{})
	}
	hO = *(*int32)(unsafe.Add(a, uint64(j+112)))
	d8 = base.I32_div_s(hO-100, int32(5))
	if 7 < uint32(d8) {
		goto dD
	}
	d9 = a8 | d8
dE:
	ea = d9
dy:
	*(*uint16)(unsafe.Add(a, uint64(c+22))) = uint16(ea)
	goto dv
dx:
	if guarded && uint64(j+832) >= m.MaxMem || !guarded && uint64(j+832)|(m.MemSize.Load()-uint64(j+832+4)) >= 1<<48 {
		panic(oob{})
	}
	ci = *(*int32)(unsafe.Add(a, uint64(j+832)))
	if ci == 5 {
		a8 = 24576
		goto q
	}
	d1 = 8192
	if uint32(ci-1) < 2 {
		goto dF
	}
	d2 = 16384
dG:
	if ci == 6 {
		goto dH
	}
	d3 = d2
dI:
	a8 = d3
	goto q
dF:
	d2 = d1
	goto dG
dH:
	d3 = d1
	goto dI
dz:
	d6 = d5
	goto dA
dB:
	d7 = d5
	goto dC
dD:
	d9 = -8192
	goto dE
dJ:
	if guarded && uint64(q+16) >= m.MaxMem || !guarded && uint64(q+16)|(m.MemSize.Load()-uint64(q+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(q+16))) = 497344
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(q)+8)) = 845
	*(*int64)(unsafe.Add(a, uint64(q))) = 497288
	m.StepsLeft = b - 1
	Fn1568(m, 497300, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn424(m, 497339, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	bG = c + 84
	if !guarded && uint64(bG)|(m.MemSize.Load()-uint64(bG+4)) >= 1<<48 {
		panic(oob{})
	}
	hR = *(*int32)(unsafe.Add(a, uint64(bG)))
	if hR == 0 {
		goto dJ
	}
	eb = 1
	hS = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(bG))), base.Ui32(eb)))
	if hS != eb {
		goto p
	}
	goto dl
dm:
	aP = m.G1
	if guarded && uint64(aP+12) >= m.MaxMem || !guarded && uint64(aP+12)|(m.MemSize.Load()-uint64(aP+12+4)) >= 1<<48 {
		panic(oob{})
	}
	bH = int64(*(*uint32)(unsafe.Add(a, uint64(aP+12))))
	if guarded && uint64(bH<<3+12018992) >= m.MaxMem || !guarded && uint64(bH<<3+12018992)|(m.MemSize.Load()-uint64(bH<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	jj = *(*int64)(unsafe.Add(a, uint64(bH<<3+12018992)))
	if !guarded && uint64(c+88)|(m.MemSize.Load()-uint64(c+88+8)) >= 1<<48 {
		panic(oob{})
	}
	bI = *(*int64)(unsafe.Add(a, uint64(c+88)))
	N = 16
	if guarded && uint64(bI+N) >= m.MaxMem || !guarded && uint64(bI+N)|(m.MemSize.Load()-uint64(bI+N+8)) >= 1<<48 {
		panic(oob{})
	}
	jk = *(*int64)(unsafe.Add(a, uint64(bI+N)))
	k = jj + jk
	if guarded && uint64(k+20) >= m.MaxMem || !guarded && uint64(k+20)|(m.MemSize.Load()-uint64(k+20+4)) >= 1<<48 {
		panic(oob{})
	}
	hU = *(*int32)(unsafe.Add(a, uint64(k+20)))
	if guarded && uint64(k+N) >= m.MaxMem || !guarded && uint64(k+N)|(m.MemSize.Load()-uint64(k+N+4)) >= 1<<48 {
		panic(oob{})
	}
	hV = *(*int32)(unsafe.Add(a, uint64(k+N)))
	if 256 < uint32(hU+hV) {
		goto dK
	}
	aQ = aP + 8
	if guarded && uint64(aQ) >= m.MaxMem || !guarded && uint64(aQ)|(m.MemSize.Load()-uint64(aQ+4)) >= 1<<48 {
		panic(oob{})
	}
	hW = *(*int32)(unsafe.Add(a, uint64(aQ)))
	if hW&520093952 == 0 {
		goto dL
	}
	hY = *(*int32)(unsafe.Add(a, uint64(aQ)))
	if hY&251658240 != 0 {
		aR = k + 8
		if guarded && uint64(aR) >= m.MaxMem || !guarded && uint64(aR)|(m.MemSize.Load()-uint64(aR+8)) >= 1<<48 {
			panic(oob{})
		}
		jm = *(*int64)(unsafe.Add(a, uint64(aR)))
		if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(c))) = jm
		*(*int64)(unsafe.Add(a, uint64(aR))) = c
		f0 = k + 20
		hZ = *(*int32)(unsafe.Add(a, uint64(f0)))
		*(*int32)(unsafe.Add(a, uint64(f0))) = hZ + 1
		goto p
	}
dK:
	goto dn
dL:
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+8)) >= 1<<48 {
		panic(oob{})
	}
	jl = *(*int64)(unsafe.Add(a, uint64(k)))
	if guarded && uint64(c+8) >= m.MaxMem || !guarded && uint64(c+8)|(m.MemSize.Load()-uint64(c+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+8))) = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c))) = jl
	*(*int64)(unsafe.Add(a, uint64(k))) = c
	fZ = k + 16
	hX = *(*int32)(unsafe.Add(a, uint64(fZ)))
	*(*int32)(unsafe.Add(a, uint64(fZ))) = hX + 1
	goto p
dM:
	if guarded && uint64(r+16) >= m.MaxMem || !guarded && uint64(r+16)|(m.MemSize.Load()-uint64(r+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(r+16))) = 497344
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(r)+8)) = 845
	*(*int64)(unsafe.Add(a, uint64(r))) = 497288
	m.StepsLeft = b - 1
	Fn1568(m, 497300, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn424(m, 497339, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	bJ = c + 84
	if !guarded && uint64(bJ)|(m.MemSize.Load()-uint64(bJ+4)) >= 1<<48 {
		panic(oob{})
	}
	h1 = *(*int32)(unsafe.Add(a, uint64(bJ)))
	if h1 == 0 {
		goto dM
	}
	ec = 1
	h2 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(bJ))), base.Ui32(ec)))
	if h2 != ec {
		goto h
	}
	goto ap
aq:
	aS = m.G1
	if guarded && uint64(aS+12) >= m.MaxMem || !guarded && uint64(aS+12)|(m.MemSize.Load()-uint64(aS+12+4)) >= 1<<48 {
		panic(oob{})
	}
	bK = int64(*(*uint32)(unsafe.Add(a, uint64(aS+12))))
	if guarded && uint64(bK<<3+12018992) >= m.MaxMem || !guarded && uint64(bK<<3+12018992)|(m.MemSize.Load()-uint64(bK<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	jo = *(*int64)(unsafe.Add(a, uint64(bK<<3+12018992)))
	if !guarded && uint64(c+88)|(m.MemSize.Load()-uint64(c+88+8)) >= 1<<48 {
		panic(oob{})
	}
	bL = *(*int64)(unsafe.Add(a, uint64(c+88)))
	O = 16
	if guarded && uint64(bL+O) >= m.MaxMem || !guarded && uint64(bL+O)|(m.MemSize.Load()-uint64(bL+O+8)) >= 1<<48 {
		panic(oob{})
	}
	jp = *(*int64)(unsafe.Add(a, uint64(bL+O)))
	l = jo + jp
	if guarded && uint64(l+20) >= m.MaxMem || !guarded && uint64(l+20)|(m.MemSize.Load()-uint64(l+20+4)) >= 1<<48 {
		panic(oob{})
	}
	h4 = *(*int32)(unsafe.Add(a, uint64(l+20)))
	if guarded && uint64(l+O) >= m.MaxMem || !guarded && uint64(l+O)|(m.MemSize.Load()-uint64(l+O+4)) >= 1<<48 {
		panic(oob{})
	}
	h5 = *(*int32)(unsafe.Add(a, uint64(l+O)))
	if 256 < uint32(h4+h5) {
		goto dN
	}
	aT = aS + 8
	if guarded && uint64(aT) >= m.MaxMem || !guarded && uint64(aT)|(m.MemSize.Load()-uint64(aT+4)) >= 1<<48 {
		panic(oob{})
	}
	h6 = *(*int32)(unsafe.Add(a, uint64(aT)))
	if h6&520093952 == 0 {
		goto dO
	}
	h8 = *(*int32)(unsafe.Add(a, uint64(aT)))
	if h8&251658240 != 0 {
		aU = l + 8
		if guarded && uint64(aU) >= m.MaxMem || !guarded && uint64(aU)|(m.MemSize.Load()-uint64(aU+8)) >= 1<<48 {
			panic(oob{})
		}
		jr = *(*int64)(unsafe.Add(a, uint64(aU)))
		if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(c))) = jr
		*(*int64)(unsafe.Add(a, uint64(aU))) = c
		f2 = l + 20
		h9 = *(*int32)(unsafe.Add(a, uint64(f2)))
		*(*int32)(unsafe.Add(a, uint64(f2))) = h9 + 1
		goto h
	}
dN:
	goto ar
dO:
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+8)) >= 1<<48 {
		panic(oob{})
	}
	jq = *(*int64)(unsafe.Add(a, uint64(l)))
	if guarded && uint64(c+8) >= m.MaxMem || !guarded && uint64(c+8)|(m.MemSize.Load()-uint64(c+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+8))) = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c))) = jq
	*(*int64)(unsafe.Add(a, uint64(l))) = c
	f1 = l + 16
	h7 = *(*int32)(unsafe.Add(a, uint64(f1)))
	*(*int32)(unsafe.Add(a, uint64(f1))) = h7 + 1
	goto h
as:
	ia = int32(*(*uint8)(unsafe.Add(a, uint64(l1+39))))
	if ia&64 == 0 {
		F = X
		ad = S
		goto c
	}
	if guarded && uint64(G+80) >= m.MaxMem || !guarded && uint64(G+80)|(m.MemSize.Load()-uint64(G+80+8)) >= 1<<48 {
		panic(oob{})
	}
	ju = *(*int64)(unsafe.Add(a, uint64(G+80)))
	if aX < ju {
		F = X
		ad = S
		goto c
	}
	goto at
au:
	jx = *(*int64)(unsafe.Add(a, uint64(l0+128)))
	jy = *(*int64)(unsafe.Add(a, uint64(l0+120)))
	f7 = jx + jy
	if uint64(cN) < uint64(f7) {
		goto dP
	}
	f8 = f7
dQ:
	f9 = f8
	goto av
dP:
	f8 = cN
	goto dQ
aw:
	gb = cO
	goto ax
ay:
	if !guarded && m.MemSize.Load() < uint64(_consts[20]) {
		panic(oob{})
	}
	ic = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if ic != 0 {
		ee = -5
		goto az
	}
	id = 1
	*(*uint8)(unsafe.Add(a, _consts[21])) = uint8(id)
	gc = 0
	m.StepsLeft = b - 1
	Fn427(m, 307624, 28, gc, gc)
	a = m.M
	b = m.StepsLeft
	ef = -5
	goto aA
}
func Fn17692(m *base.Module, l0 int64, l1 int64) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var dT, C, b, a3, h, jc, e, qp, a5, qq, d, qr, dU, p, g, f int64
	var s, fi, r, qs, qt, t, v, D, R, Q, w, jd, gS, gT, qu, qv int64
	var qw, qx, qy, a6, qz, fj, qA, dV, qB, je, jf, jg, gU, gV, qC, qD int64
	var qE, qF, qG, a7, qH, fk, qI, dW, qJ, jh, ji, gW, gX, qK, qL, qM int64
	var qN, qO, a8, dX, qP, jj, fl, qQ, jk, qR, jl, S, qS, qT, ck, jm int64
	var qU, qV, dY, cl, cm, qW, cn, qX, a9, qY, qZ, jn, T, q0, q1, co int64
	var jo, q2, q3, jp, jq, gY, gZ, q4, q5, q6, q7, q8, ba, q9, fm, ra int64
	var dZ, rb, jr, js, g0, g1, rc, rd, re, rf, rg, bb, d0, rh, jt, fn int64
	var ri, ju, rj, jv, U, rk, rl, cp, jw, rm, rn, d1, cq, cr, ro, cs int64
	var rp, bc, rq, rr, jx, V, rs, rt, ct, jy, ru, rv, jz, g2, g3, rw int64
	var rx, ry, rz, rA, bd, d2, rB, fo, rC, jA, rD, jB, W, rE, rF, cu int64
	var jC, rG, rH, jD, g4, g5, rI, rJ, rK, rL, rM, be, d3, rN, fp, rO int64
	var jE, rP, jF, X, rQ, rR, cv, jG, rS, rT, jH, g6, g7, rU, rV, rW int64
	var rX, rY, bf, d4, rZ, fq, r0, jI, r1, jJ, Y, r2, r3, cw, jK, r4 int64
	var r5, d5, cx, cy, r6, cz, r7, jL, bg, r8, r9, jM, jN, Z, sa, sb int64
	var cA, jO, sc, sd, jP, g8, g9, se, sf, sg, sh, si, bh, d6, sj, fr int64
	var sk, jQ, sl, jR, aa, sm, sn, cB, jS, so, sp, jT, ha, hb, sq, sr int64
	var ss, st, su, bi, d7, sv, fs, sw, jU, sx, jV, ab, sy, sz, cC, jW int64
	var sA, sB, jX, hc, hd, sC, sD, sE, sF, sG, bj, d8, sH, ft, sI, jY int64
	var sJ, jZ, ac, sK, sL, cD, j0, sM, sN, d9, cE, cF, sO, cG, sP, j1 int64
	var bk, sQ, sR, j2, j3, ad, sS, sT, cH, j4, sU, sV, j5, he, hf, sW int64
	var sX, sY, sZ, s0, bl, ea, s1, fu, s2, s3, j6, ae, s4, s5, cI, j7 int64
	var s6, s7, j8, hg, hh, s8, s9, ta, tb, tc, bm, eb, td, fv, te, tf int64
	var j9, af, tg, th, cJ, ka, ti, tj, kb, hi, hj, tk, tl, tm, tn, to int64
	var bn, ec, tp, fw, tq, kc, tr, kd, ag, ts, tt, cK, ke, tu, tv, kf int64
	var hk, hl, tw, tx, ty, tz, tA, bo, ed, tB, fx, tC, kg, tD, kh, ah int64
	var tE, tF, cL, ki, tG, tH, kj, hm, hn, tI, tJ, tK, tL, tM, bp, ee int64
	var tN, fy, tO, kk, tP, kl, ai, tQ, tR, cM, km, tS, tT, kn, ho, hp int64
	var tU, tV, tW, tX, tY, bq, ef, tZ, fz, t0, ko, t1, kp, aj, t2, t3 int64
	var cN, kq, t4, t5, kr, hq, hr, t6, t7, t8, t9, ua, br, eg, ub, fA int64
	var uc, ud, ks, ak, ue, uf, cO, kt, ug, uh, ku, hs, ht, ui, uj, uk int64
	var ul, um, bs, eh, un, fB, uo, up, kv, al, uq, ur, cP, kw, us, ut int64
	var kx, hu, hv, uu, uv, uw, ux, uy, bt, ei, uz, fC, uA, uB, ky, am int64
	var uC, uD, cQ, kz, uE, uF, kA, hw, hx, uG, uH, uI, uJ, uK, bu, ej int64
	var uL, fD, uM, uN, kB, an, uO, uP, cR, kC, uQ, uR, kD, hy, cS, uS int64
	var uT, uU, kE, fE, fF, kF, hz, cf, uV, uW, kG, uX, hA, cT, uY, uZ int64
	var u0, u1, kH, ek, u2, kI, u3, kJ, hB, hC, kK, u4, u5, kL, kM, el int64
	var u6, hD, cU, u7, u8, u9, va, kN, hE, em, vb, kO, ao, vc, vd, cV int64
	var kP, ve, vf, kQ, en, aU, kR, cW, kS, hF, kT, hG, kU, ap, vg, vh int64
	var cX, kV, vi, vj, kW, kX, kY, hH, hI, vk, vl, eo, vm, hJ, ep, vn int64
	var kZ, aq, vo, vp, cY, k0, vq, vr, k1, k2, k3, hK, hL, vs, vt, eq int64
	var vu, hM, er, vv, k4, ar, vw, vx, cZ, k5, vy, vz, k6, hN, hO, vA int64
	var vB, vC, vD, vE, bv, es, vF, k7, fG, vG, k8, vH, k9, as, vI, vJ int64
	var c0, la, vK, vL, c1, hP, E, bJ, fH, lb, vM, vN, aV, vO, vP, lc int64
	var c2, x, vQ, bw, B, bK, k, bL, bM, bN, bO, bP, vR, vS, vT, vU int64
	var aW, vV, vW, ld, c3, y, hQ, bx, u, bQ, l, bR, bS, bT, bU, bV int64
	var bW, fI, le, vX, vY, aX, vZ, v0, lf, c4, z, bX, n, bY, bZ, b0 int64
	var b1, b2, b3, at, hR, hS, hT, lg, aY, v1, v2, lh, c5, A, b4, o int64
	var b5, b6, b7, b8, b9, ca, au, hU, hV, hW, li, aZ, v3, v4, lj, by int64
	var lk, ll, c6, hX, et, lm, ln, av, v5, v6, c7, lo, v7, v8, eu, lp int64
	var lq, aw, v9, wa, c8, lr, wb, wc, ls, lt, hY, hZ, ev, wd, lu, fJ int64
	var lv, lw, ax, we, wf, c9, lx, wg, wh, ly, lz, h0, h1, ew, wi, fK int64
	var lA, lB, ay, wj, wk, da, lC, wl, wm, fL, az, lD, wn, H, a4, wo int64
	var wp, wq, lE, wr, h2, lF, ws, cb, wt, lG, lH, wu, wv, cc, ww, lI int64
	var wx, wy, fM, h3, aA, fN, lJ, h4, I, aB, J, wz, wA, wB, wC, wD int64
	var wE, wF, wG, wH, wI, aC, wJ, wK, db, lK, wL, wM, lL, ex, dc, dd int64
	var fO, fP, fQ, wN, wO, wP, wQ, wR, ey, ez, wS, lM, eA, wT, lN, lO int64
	var lP, fR, fS, fT, wU, wV, wW, wX, wY, eB, eC, wZ, lQ, lR, eD, w0 int64
	var lS, lT, w1, w2, lU, lV, aD, de, lW, w3, w4, lX, lY, lZ, fU, df int64
	var cg, w5, w6, w7, w8, w9, xa, l2, fV, l3, l4, l5, l6, fW, fX, fY int64
	var fZ, l7, eE, ch, xb, xc, xd, l8, xe, aE, xf, xg, dg, l9, xh, xi int64
	var ma, h5, h6, xj, xk, xl, xm, xn, mb, bz, eF, xo, f0, xp, mc, xq int64
	var md, aF, xr, xs, dh, me, xt, xu, mf, h7, h8, xv, xw, xx, xy, xz int64
	var mg, bA, eG, xA, f1, xB, mh, xC, mi, aG, xD, xE, di, mj, xF, xG int64
	var mk, h9, ia, xH, xI, xJ, xK, xL, bB, eH, xM, f2, xN, ml, xO, mm int64
	var aH, xP, xQ, dj, mn, xR, xS, eI, dk, dl, xT, dm, xU, bC, xV, xW int64
	var mo, aI, xX, xY, dn, mp, xZ, x0, eJ, do, dp, x1, dq, x2, bD, x3 int64
	var x4, mq, aJ, x5, x6, dr, mr, x7, x8, eK, ds, dt, x9, du, ya, ms int64
	var bE, yb, yc, mt, aK, yd, ye, dv, mu, yf, yg, eL, dw, dx, yh, dy int64
	var yi, bF, yj, yk, mv, aL, yl, ym, dz, mw, yn, yo, yp, yq, yr, ys int64
	var yt, yu, yv, ci, a0, yw, mx, yx, yy, yz, my, mz, mA, mB, mC, ib int64
	var f3, ic, mD, f4, f5, f6, mE, f7, f8, id, mF, yA, yB, mG, mH, mI int64
	var mJ, f9, ie, mK, ga, gb, mL, gc, gd, ig, mM, aM, yC, yD, dA, mN int64
	var yE, yF, bG, dB, ih, aN, dC, mO, yG, yH, mP, ii, ij, mQ, mR, mS int64
	var yI, mT, yJ, F, yK, yL, yM, yN, yO, eM, yP, mU, eN, mV, yQ, mW int64
	var mX, P, yR, yS, yT, yU, yV, yW, yX, mY, aO, yY, yZ, dD, mZ, y0 int64
	var y1, dE, m0, eO, eP, y2, y3, ge, ik, gf, m1, eQ, y4, y5, gg, m2 int64
	var m3, cj, eR, y6, y7, K, m4, il, im, y8, y9, za, zb, zc, bH, zd int64
	var gh, ze, eS, zf, m5, m6, in, io, zg, zh, zi, zj, zk, bI, eT, zl int64
	var gi, zm, m7, zn, m8, aP, zo, zp, dF, m9, zq, zr, gj, na, nb, nc int64
	var nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np, nq, nr, ns int64
	var nt, nu, nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG int64
	var nH, G, i, ip, j, q, eU, nI, nJ, nK, nL, iq, nM, gk, nN, nO int32
	var nP, nQ, nR, nS, nT, ir, nU, gl, nV, nW, nX, nY, nZ, n0, n1, is int32
	var n2, n3, n4, n5, n6, n7, n8, n9, oa, ob, oc, od, oe, of, og, oh int32
	var oi, oj, ok, ol, om, on, oo, op, oq, or, os, ot, ou, ov, ow, ox int32
	var oy, oz, oA, oB, oC, oD, oE, oF, oG, it, oH, oI, oJ, zs, iu, zt int32
	var oK, iv, oL, oM, iw, ix, zu, oN, iy, oO, oP, iz, cd, oQ, iA, oR int32
	var oS, eV, aQ, oT, a1, aR, iB, oU, eW, oV, iC, oW, iD, oX, iE, oY int32
	var iF, gm, oZ, iG, o0, iH, gn, o1, iI, gp, gq, iJ, zv, zw, zx, zy int32
	var zz, zA, zB, zC, zD, zE, zF, zG, zH, zI, zJ, zK, zL, zM, zN, zO int32
	var zP, zQ, zR, zS, zT, zU, zV, zW, zX, zY, zZ, z0, ce, o2, iK, o3 int32
	var o4, eX, aS, o5, a2, aT, iL, o6, eY, o7, iM, o8, iN, o9, iO, pa int32
	var iP, gr, pb, iQ, pc, iR, gs, pd, iS, gt, gu, iT, z1, z2, z3, z4 int32
	var z5, z6, z7, z8, z9, Aa, Ab, Ac, Ad, Ae, Af, Ag, eZ, e0, e1, e2 int32
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, Ah, Ai, Aj, fc, O, L, N int32
	var pe, fd, fe, pf, iU, pg, ph, pi, pj, pk, pl, pm, pn, po, pp, pq int32
	var pr, ps, pt, pu, gv, gw, Ak, Al, Am, An, gx, pv, pw, px, iV, py int32
	var pz, pA, pB, pC, iW, pD, pE, pF, gy, pG, dG, gz, dH, dI, pH, gA int32
	var iX, pI, pJ, gB, pK, dJ, gC, dK, dL, pL, gD, iY, pM, pN, pO, pP int32
	var iZ, pQ, pR, pS, pT, pU, i0, pV, pW, pX, gE, pY, dM, gF, dN, dO int32
	var pZ, gG, i1, p0, p1, gH, p2, dP, gI, dQ, dR, p3, gJ, i2, p4, i3 int32
	var gK, gL, i4, gM, p5, gN, i5, gO, gP, p6, i6, gQ, i7, gR, dS, ff int32
	var p7, p8, p9, i8, i9, qa, ja, qb, qc, qd, fg, fh, qe, qf, qg, qh int32
	var qi, jb, qj, qk, ql, qm, qn, qo int32
	_, _, _ = zs, zt, zu
	dT = 0
	C = m.G0
	b = C - 2432
	m.G0 = b
	a3 = 16
	h = l0 + 448
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+3)) >= 1<<48 {
		panic(oob{})
	}
	nH = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+2)))
	jc = 5
	e = h + base.I64_extend_i32_u(int32(uint32(nH)>>4))<<(uint(jc)%64)
	if guarded && uint64(e+a3) >= m.MaxMem || !guarded && uint64(e+a3)|(m.MemSize.Load()-uint64(e+a3+8)) >= 1<<48 {
		panic(oob{})
	}
	qp = *(*int64)(unsafe.Add(a, uint64(e+a3)))
	if guarded && uint64(b+a3) >= m.MaxMem || !guarded && uint64(b+a3)|(m.MemSize.Load()-uint64(b+a3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+a3))) = qp
	a5 = 24
	if !guarded && uint64(e+a5)|(m.MemSize.Load()-uint64(e+a5+8)) >= 1<<48 {
		panic(oob{})
	}
	qq = *(*int64)(unsafe.Add(a, uint64(e+a5)))
	if !guarded && uint64(b+a5)|(m.MemSize.Load()-uint64(b+a5+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+a5))) = qq
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(a, uint64(e)))
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b))) = d
	qr = *(*int64)(unsafe.Add(a, uint64(e)+8))
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = qr
	dU = base.I64_extend_i32_u(nH & 15)
	p = h + dU<<(uint(jc)%64)
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+16)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(a, uint64(p)+8))
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+40)) = g
	f = *(*int64)(unsafe.Add(a, uint64(p)))
	*(*int64)(unsafe.Add(a, uint64(b)+32)) = f
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+16)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	G = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+5)))
	i = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+1)))
	ip = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+3)))
	fi = b + 72
	if !guarded && uint64(fi)|(m.MemSize.Load()-uint64(fi+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(fi))) = dT
	r = b + 80
	if !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(r))) = dT
	if !guarded && uint64(b+88)|(m.MemSize.Load()-uint64(b+88+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+88))) = dT
	if !guarded && uint64(p+a5)|(m.MemSize.Load()-uint64(p+a5+8)) >= 1<<48 {
		panic(oob{})
	}
	qs = *(*int64)(unsafe.Add(a, uint64(p+a5)))
	*(*int64)(unsafe.Add(a, uint64(b+56))) = qs
	*(*int64)(unsafe.Add(a, uint64(b)+64)) = dT
	qt = *(*int64)(unsafe.Add(a, uint64(p)+16))
	*(*int64)(unsafe.Add(a, uint64(b)+48)) = qt
	t = p + a3
	v = e + 8
	j = ip & 64
	if j != 0 {
		goto l
	}
	D = a3
m:
	if j != 0 {
		goto n
	}
	R = 2
o:
	if j != 0 {
		goto p
	}
	Q = 4
q:
	q = base.I32_extend8_s(ip)
	eU = ip & 63
	switch eU - 1 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	case 6:
		goto x
	case 7:
		goto y
	case 8:
		goto z
	case 9:
		goto A
	case 10:
		goto B
	case 11:
		goto C
	case 12:
		goto D
	case 13:
		goto E
	case 14:
		goto F
	case 15:
		goto G
	case 16:
		goto H
	case 17:
		goto I
	case 18:
		goto J
	case 19:
		goto K
	case 20:
		goto L
	case 21:
		goto M
	case 22:
		goto N
	case 23:
		goto O
	case 24:
		goto P
	case 25:
		goto Q
	case 26:
		goto R
	case 27:
		goto S
	case 28:
		goto T
	case 29:
		goto U
	case 30:
		goto V
	case 31:
		goto W
	case 32:
		goto X
	case 33:
		goto Y
	case 34, 35, 36:
		goto Z
	case 37, 38, 39:
		goto aa
	case 40, 41:
		goto ab
	case 42:
		goto ac
	case 43:
		goto ad
	case 44:
		goto ae
	case 45:
		goto af
	case 46:
		goto ag
	case 47:
		goto ah
	case 48:
		goto ai
	case 49:
		goto aj
	case 50:
		goto ak
	case 51:
		goto al
	case 52:
		goto am
	case 53:
		goto an
	case 54:
		goto ao
	case 55:
		goto ap
	case 56:
		goto aq
	case 57:
		goto ar
	case 58:
		goto as
	case 59:
		goto at
	case 60:
		goto au
	case 61:
		goto av
	case 62:
		goto aw
	default:
	}
	aN = h + base.I64_extend_i32_u(i)&15<<5
	if guarded && uint64(aN) >= m.MaxMem || !guarded && uint64(aN)|(m.MemSize.Load()-uint64(aN+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aN)+8)) = g
	*(*int64)(unsafe.Add(a, uint64(aN))) = f
	if 0 <= q {
		goto a
	}
	dC = aN + 16
	if j == 0 {
		goto ax
	}
	yG = *(*int64)(unsafe.Add(a, uint64(t)))
	if !guarded && uint64(dC)|(m.MemSize.Load()-uint64(dC+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dC))) = yG
	gj = 24
	yH = *(*int64)(unsafe.Add(a, uint64(p+gj)))
	if !guarded && uint64(aN+gj)|(m.MemSize.Load()-uint64(aN+gj+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aN+gj))) = yH
a:
	m.G0 = b + 2432
	m.StepsLeft = c
	return
l:
	D = 32
	goto m
n:
	R = 4
	goto o
p:
	Q = 8
	goto q
A:
	if G != 0 {
		goto ay
	}
	m6 = 0
	in = m6
	io = m6
az:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	zg = *(*int64)(unsafe.Add(a, uint64(t)))
	if !guarded && uint64(b+464)|(m.MemSize.Load()-uint64(b+464+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+464))) = zg
	nG = 24
	zh = *(*int64)(unsafe.Add(a, uint64(p+nG)))
	if !guarded && uint64(b+472)|(m.MemSize.Load()-uint64(b+472+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+472))) = zh
	zi = *(*int64)(unsafe.Add(a, uint64(v)))
	*(*int64)(unsafe.Add(a, uint64(b+424))) = zi
	zj = *(*int64)(unsafe.Add(a, uint64(e+16)))
	*(*int64)(unsafe.Add(a, uint64(b+432))) = zj
	zk = *(*int64)(unsafe.Add(a, uint64(e+nG)))
	*(*int64)(unsafe.Add(a, uint64(b+440))) = zk
	*(*int64)(unsafe.Add(a, uint64(b)+456)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+448)) = f
	*(*int64)(unsafe.Add(a, uint64(b)+416)) = d
	bI = in & -8
	eT = bI + (b - -64)
	if guarded && uint64(b+416+bI) >= m.MaxMem || !guarded && uint64(b+416+bI)|(m.MemSize.Load()-uint64(b+416+bI+8)) >= 1<<48 {
		panic(oob{})
	}
	zl = *(*int64)(unsafe.Add(a, uint64(b+416+bI)))
	gi = io & 56
	if guarded && uint64(b+448+bI) >= m.MaxMem || !guarded && uint64(b+448+bI)|(m.MemSize.Load()-uint64(b+448+bI+8)) >= 1<<48 {
		panic(oob{})
	}
	zm = *(*int64)(unsafe.Add(a, uint64(b+448+bI)))
	m7 = 255
	if guarded && uint64(eT) >= m.MaxMem || !guarded && uint64(eT)|(m.MemSize.Load()-uint64(eT+8)) >= 1<<48 {
		panic(oob{})
	}
	zn = *(*int64)(unsafe.Add(a, uint64(eT)))
	*(*int64)(unsafe.Add(a, uint64(eT))) = (int64(uint64(zl)>>(uint(gi)%64))-int64(uint64(zm)>>(uint(gi)%64)))&m7<<(uint(gi)%64) | zn&(m7<<(uint(gi)%64)^-1)
	m8 = in + 1
	if D != m8 {
		in = m8
		io = io + 8
		goto az
	}
aA:
	aP = h + base.I64_extend_i32_u(i)&15<<5
	zo = *(*int64)(unsafe.Add(a, uint64(b)+72))
	if guarded && uint64(aP) >= m.MaxMem || !guarded && uint64(aP)|(m.MemSize.Load()-uint64(aP+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aP)+8)) = zo
	zp = *(*int64)(unsafe.Add(a, uint64(b)+64))
	*(*int64)(unsafe.Add(a, uint64(aP))) = zp
	if 0 <= q {
		goto a
	}
	dF = aP + 16
	if j == 0 {
		goto aB
	}
	zq = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(dF)|(m.MemSize.Load()-uint64(dF+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dF))) = zq
	zr = *(*int64)(unsafe.Add(a, uint64(b+88)))
	if !guarded && uint64(aP+24)|(m.MemSize.Load()-uint64(aP+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aP+24))) = zr
	goto a
ah:
	K = l0 + base.I64_extend_i32_u(i)&15<<3
	switch G - 8 {
	case 0:
		goto aC
	default:
	case 8:
		goto aD
	case 24:
		goto aE
	}
	if guarded && uint64(K) >= m.MaxMem || !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(K))) = f
	goto a
an:
	gg = b + 2064
	m2 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	m3 = *(*int64)(unsafe.Add(a, uint64(h)))
	gR = base.I32_wrap_i64(g)
	cj = 32
	dS = base.I32_wrap_i64(int64(uint64(g) >> (uint(cj) % 64)))
	ff = base.I32_wrap_i64(int64(uint64(f) >> (uint(cj) % 64)))
	p7 = 26
	p8 = 21
	p9 = 7
	i8 = base.I32_wrap_i64(f)
	i9 = base.I32_wrap_i64(int64(uint64(d) >> (uint(cj) % 64)))
	qa = base.I32_wrap_i64(m3) + (base.I32_wrap_i64(d) + (base.I32_rotl(ff, p7) ^ base.I32_rotl(ff, p8) ^ base.I32_rotl(ff, p9)) + ((i8^i9)&ff ^ i9))
	ja = base.I32_wrap_i64(int64(uint64(m2) >> (uint(cj) % 64)))
	qb = 30
	qc = 19
	qd = 10
	fg = qa + ((ja^gR)&dS ^ gR&ja + (base.I32_rotl(dS, qb) ^ base.I32_rotl(dS, qc) ^ base.I32_rotl(dS, qd)))
	fh = qa + base.I32_wrap_i64(m2)
	qe = base.I32_wrap_i64(int64(uint64(m3)>>(uint(cj)%64))) + (base.I32_rotl(fh, p7) ^ base.I32_rotl(fh, p8) ^ base.I32_rotl(fh, p9) + i9 + ((ff^i8)&fh ^ i8))
	if !guarded && uint64(gg)|(m.MemSize.Load()-uint64(gg+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(gg)+8)) = base.I64_extend_i32_u((gR^dS)&fg^dS&gR+(base.I32_rotl(fg, qb)^base.I32_rotl(fg, qc)^base.I32_rotl(fg, qd))+qe)<<(uint(cj)%64) | base.I64_extend_i32_u(fg)
	*(*int64)(unsafe.Add(a, uint64(gg))) = base.I64_extend_i32_u(fh) | base.I64_extend_i32_u(qe+ja)<<(uint(cj)%64)
	eR = h + base.I64_extend_i32_u(i)&15<<5
	y6 = *(*int64)(unsafe.Add(a, uint64(b)+2072))
	if guarded && uint64(eR) >= m.MaxMem || !guarded && uint64(eR)|(m.MemSize.Load()-uint64(eR+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(eR)+8)) = y6
	y7 = *(*int64)(unsafe.Add(a, uint64(b)+2064))
	*(*int64)(unsafe.Add(a, uint64(eR))) = y7
	goto a
ao:
	ge = b + 2080
	ik = *(*int64)(unsafe.Add(a, uint64(b)+8))
	i5 = base.I32_wrap_i64(f)
	gO = 25
	gP = 14
	p6 = 3
	gf = 32
	i6 = base.I32_wrap_i64(int64(uint64(ik) >> (uint(gf) % 64)))
	m1 = 35
	gQ = base.I32_wrap_i64(ik)
	if !guarded && uint64(ge)|(m.MemSize.Load()-uint64(ge+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ge)+8)) = base.I64_extend_i32_u(base.I32_rotl(i5, gO)^base.I32_rotl(i5, gP)^int32(uint32(i5)>>(uint(p6)%32))+i6)<<(uint(gf)%64) | base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(ik)>>(uint(m1)%64)))^(base.I32_rotl(i6, gO)^base.I32_rotl(i6, gP))+gQ)
	i7 = base.I32_wrap_i64(int64(uint64(d) >> (uint(gf) % 64)))
	*(*int64)(unsafe.Add(a, uint64(ge))) = base.I64_extend_i32_u(base.I32_rotl(gQ, gO)^base.I32_rotl(gQ, gP)^int32(uint32(gQ)>>(uint(p6)%32))+i7)<<(uint(gf)%64) | base.I64_extend_i32_u(base.I32_wrap_i64(d)+(base.I32_wrap_i64(int64(uint64(d)>>(uint(m1)%64)))^(base.I32_rotl(i7, gO)^base.I32_rotl(i7, gP))))
	eQ = h + base.I64_extend_i32_u(i)&15<<5
	y4 = *(*int64)(unsafe.Add(a, uint64(b)+2088))
	if guarded && uint64(eQ) >= m.MaxMem || !guarded && uint64(eQ)|(m.MemSize.Load()-uint64(eQ+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(eQ)+8)) = y4
	y5 = *(*int64)(unsafe.Add(a, uint64(b)+2080))
	*(*int64)(unsafe.Add(a, uint64(eQ))) = y5
	goto a
ap:
	dE = b + 2096
	m0 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	i3 = base.I32_wrap_i64(g)
	gK = 15
	gL = 13
	i4 = 10
	gM = base.I32_wrap_i64(d) + (base.I32_rotl(i3, gK) ^ base.I32_rotl(i3, gL) ^ int32(uint32(i3)>>(uint(i4)%32)))
	eO = 32
	p5 = base.I32_wrap_i64(int64(uint64(g) >> (uint(eO) % 64)))
	gN = base.I32_wrap_i64(int64(uint64(d)>>(uint(eO)%64))) + (base.I32_wrap_i64(int64(uint64(g)>>42)) ^ (base.I32_rotl(p5, gK) ^ base.I32_rotl(p5, gL)))
	if !guarded && uint64(dE)|(m.MemSize.Load()-uint64(dE+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dE))) = base.I64_extend_i32_u(gM) | base.I64_extend_i32_u(gN)<<(uint(eO)%64)
	if !guarded && uint64(dE)|(m.MemSize.Load()-uint64(dE+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dE)+8)) = base.I64_extend_i32_u(base.I32_wrap_i64(m0)+(base.I32_rotl(gM, gK)^base.I32_rotl(gM, gL)^int32(uint32(gM)>>(uint(i4)%32)))) | base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(m0)>>(uint(eO)%64)))+(base.I32_rotl(gN, gK)^base.I32_rotl(gN, gL)^int32(uint32(gN)>>(uint(i4)%32))))<<(uint(eO)%64)
	eP = h + base.I64_extend_i32_u(i)&15<<5
	y2 = *(*int64)(unsafe.Add(a, uint64(b)+2104))
	if guarded && uint64(eP) >= m.MaxMem || !guarded && uint64(eP)|(m.MemSize.Load()-uint64(eP+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(eP)+8)) = y2
	y3 = *(*int64)(unsafe.Add(a, uint64(b)+2096))
	*(*int64)(unsafe.Add(a, uint64(eP))) = y3
	goto a
aw:
	if G != 0 {
		goto aF
	}
	mX = R
	P = 0
aG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yR = *(*int64)(unsafe.Add(a, uint64(v)))
	if !guarded && uint64(b+2184)|(m.MemSize.Load()-uint64(b+2184+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+2184))) = yR
	yS = *(*int64)(unsafe.Add(a, uint64(e+16)))
	if !guarded && uint64(b+2192)|(m.MemSize.Load()-uint64(b+2192+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+2192))) = yS
	nE = 24
	yT = *(*int64)(unsafe.Add(a, uint64(e+nE)))
	if !guarded && uint64(b+2200)|(m.MemSize.Load()-uint64(b+2200+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+2200))) = yT
	yU = *(*int64)(unsafe.Add(a, uint64(t)))
	if !guarded && uint64(b+2224)|(m.MemSize.Load()-uint64(b+2224+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+2224))) = yU
	yV = *(*int64)(unsafe.Add(a, uint64(p+nE)))
	if !guarded && uint64(b+2232)|(m.MemSize.Load()-uint64(b+2232+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+2232))) = yV
	*(*int64)(unsafe.Add(a, uint64(b)+2176)) = d
	*(*int64)(unsafe.Add(a, uint64(b)+2216)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+2208)) = f
	if guarded && uint64(b+2208+P) >= m.MaxMem || !guarded && uint64(b+2208+P)|(m.MemSize.Load()-uint64(b+2208+P+4)) >= 1<<48 {
		panic(oob{})
	}
	yW = int64(*(*uint32)(unsafe.Add(a, uint64(b+2208+P))))
	if guarded && uint64(b+2176+P) >= m.MaxMem || !guarded && uint64(b+2176+P)|(m.MemSize.Load()-uint64(b+2176+P+4)) >= 1<<48 {
		panic(oob{})
	}
	yX = int64(*(*uint32)(unsafe.Add(a, uint64(b+2176+P))))
	if guarded && uint64(b - -64 + P) >= m.MaxMem || !guarded && uint64(b - -64 + P)|(m.MemSize.Load()-uint64(b - -64 + P + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b - -64 + P))) = yW * yX
	mY = mX - 1
	if mY != 0 {
		mX = mY
		P = P + 8
		goto aG
	}
aH:
	aO = h + base.I64_extend_i32_u(i)&15<<5
	yY = *(*int64)(unsafe.Add(a, uint64(b)+72))
	if guarded && uint64(aO) >= m.MaxMem || !guarded && uint64(aO)|(m.MemSize.Load()-uint64(aO+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aO)+8)) = yY
	yZ = *(*int64)(unsafe.Add(a, uint64(b)+64))
	*(*int64)(unsafe.Add(a, uint64(aO))) = yZ
	if 0 <= q {
		goto a
	}
	dD = aO + 16
	if j == 0 {
		goto aI
	}
	y0 = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(dD)|(m.MemSize.Load()-uint64(dD+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dD))) = y0
	y1 = *(*int64)(unsafe.Add(a, uint64(b+88)))
	if !guarded && uint64(aO+24)|(m.MemSize.Load()-uint64(aO+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aO+24))) = y1
	goto a
at:
	bG = h + base.I64_extend_i32_u(i)&15<<5
	if guarded && uint64(bG) >= m.MaxMem || !guarded && uint64(bG)|(m.MemSize.Load()-uint64(bG+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bG))) = f
	dB = bG + 8
	if q < 0 {
		goto aJ
	}
	if !guarded && uint64(dB)|(m.MemSize.Load()-uint64(dB+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dB))) = 0
	goto a
b:
	aM = h + base.I64_extend_i32_u(i)&15<<5
	yC = *(*int64)(unsafe.Add(a, uint64(b)+72))
	if guarded && uint64(aM) >= m.MaxMem || !guarded && uint64(aM)|(m.MemSize.Load()-uint64(aM+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aM)+8)) = yC
	yD = *(*int64)(unsafe.Add(a, uint64(b)+64))
	*(*int64)(unsafe.Add(a, uint64(aM))) = yD
	if 0 <= q {
		goto a
	}
	dA = aM + 16
	if j == 0 {
		goto aK
	}
	yE = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(dA)|(m.MemSize.Load()-uint64(dA+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dA))) = yE
	yF = *(*int64)(unsafe.Add(a, uint64(b+88)))
	if !guarded && uint64(aM+24)|(m.MemSize.Load()-uint64(aM+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aM+24))) = yF
	goto a
aL:
	gb = 32
	pX = base.I32_wrap_i64(int64(uint64(d) >> (uint(gb) % 64)))
	gE = 255
	pY = base.I32_wrap_i64(int64(uint64(f) >> (uint(gb) % 64)))
	dM = 8
	gF = 65535
	dN = 65280
	dO = 16
	mL = 48
	pZ = base.I32_wrap_i64(int64(uint64(f) >> (uint(mL) % 64)))
	*(*int64)(unsafe.Add(a, uint64(b)+72)) = base.I64_extend_i32_u((pX&gE|pY<<(uint(dM)%32))&gF|(pY&dN|int32(uint32(pX&dN)>>(uint(dM)%32)))<<(uint(dO)%32)) | base.I64_extend_i32_u((base.I32_wrap_i64(int64(uint64(d)>>(uint(mL)%64)))&gE|pZ<<(uint(dM)%32))&gF|(base.I32_wrap_i64(int64(uint64(d)>>56))|pZ&dN)<<(uint(dO)%32))<<(uint(gb)%64)
	gG = base.I32_wrap_i64(d)
	i1 = base.I32_wrap_i64(f)
	p0 = int32(uint32(i1) >> (uint(dO) % 32))
	*(*int64)(unsafe.Add(a, uint64(b)+64)) = base.I64_extend_i32_u((gG&gE|i1<<(uint(dM)%32))&gF|(i1&dN|int32(uint32(gG&dN)>>(uint(dM)%32)))<<(uint(dO)%32)) | base.I64_extend_i32_u((int32(uint32(gG)>>(uint(dO)%32))&gE|p0<<(uint(dM)%32))&gF|(p0&dN|int32(uint32(gG)>>24))<<(uint(dO)%32))<<(uint(gb)%64)
	if j == 0 {
		goto b
	}
	gc = *(*int64)(unsafe.Add(a, uint64(b)+16))
	gd = 32
	p1 = base.I32_wrap_i64(int64(uint64(gc) >> (uint(gd) % 64)))
	gH = 255
	ig = *(*int64)(unsafe.Add(a, uint64(b)+48))
	p2 = base.I32_wrap_i64(int64(uint64(ig) >> (uint(gd) % 64)))
	dP = 8
	gI = 65535
	dQ = 65280
	dR = 16
	mM = 48
	p3 = base.I32_wrap_i64(int64(uint64(ig) >> (uint(mM) % 64)))
	*(*int64)(unsafe.Add(a, uint64(b)+88)) = base.I64_extend_i32_u((p1&gH|p2<<(uint(dP)%32))&gI|(p2&dQ|int32(uint32(p1&dQ)>>(uint(dP)%32)))<<(uint(dR)%32)) | base.I64_extend_i32_u((base.I32_wrap_i64(int64(uint64(gc)>>(uint(mM)%64)))&gH|p3<<(uint(dP)%32))&gI|(base.I32_wrap_i64(int64(uint64(gc)>>56))|p3&dQ)<<(uint(dR)%32))<<(uint(gd)%64)
	gJ = base.I32_wrap_i64(gc)
	i2 = base.I32_wrap_i64(ig)
	p4 = int32(uint32(i2) >> (uint(dR) % 32))
	*(*int64)(unsafe.Add(a, uint64(b)+80)) = base.I64_extend_i32_u((gJ&gH|i2<<(uint(dP)%32))&gI|(i2&dQ|int32(uint32(gJ&dQ)>>(uint(dP)%32)))<<(uint(dR)%32)) | base.I64_extend_i32_u((int32(uint32(gJ)>>(uint(dR)%32))&gH|p4<<(uint(dP)%32))&gI|(p4&dQ|int32(uint32(gJ)>>24))<<(uint(dR)%32))<<(uint(gd)%64)
	goto b
aM:
	pN = base.I32_wrap_i64(d)
	pO = 65535
	pP = base.I32_wrap_i64(f)
	iZ = 16
	pQ = -65536
	f9 = 32
	*(*int64)(unsafe.Add(a, uint64(b)+64)) = base.I64_extend_i32_u(pN&pO|pP<<(uint(iZ)%32)) | base.I64_extend_i32_u(pP&pQ|int32(uint32(pN)>>(uint(iZ)%32)))<<(uint(f9)%64)
	pR = base.I32_wrap_i64(int64(uint64(f) >> (uint(f9) % 64)))
	*(*int64)(unsafe.Add(a, uint64(b)+72)) = base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(d)>>(uint(f9)%64)))&pO|pR<<(uint(iZ)%32)) | base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(d)>>48))|pR&pQ)<<(uint(f9)%64)
	if j == 0 {
		goto b
	}
	ie = *(*int64)(unsafe.Add(a, uint64(b)+16))
	pS = base.I32_wrap_i64(ie)
	pT = 65535
	mK = *(*int64)(unsafe.Add(a, uint64(b)+48))
	pU = base.I32_wrap_i64(mK)
	i0 = 16
	pV = -65536
	ga = 32
	*(*int64)(unsafe.Add(a, uint64(b)+80)) = base.I64_extend_i32_u(pS&pT|pU<<(uint(i0)%32)) | base.I64_extend_i32_u(pU&pV|int32(uint32(pS)>>(uint(i0)%32)))<<(uint(ga)%64)
	pW = base.I32_wrap_i64(int64(uint64(mK) >> (uint(ga) % 64)))
	*(*int64)(unsafe.Add(a, uint64(b)+88)) = base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(ie)>>(uint(ga)%64)))&pT|pW<<(uint(i0)%32)) | base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(ie)>>48))|pW&pV)<<(uint(ga)%64)
	goto b
aN:
	mG = 32
	*(*int64)(unsafe.Add(a, uint64(b)+72)) = f&-4294967296 | int64(uint64(d)>>(uint(mG)%64))
	*(*int64)(unsafe.Add(a, uint64(b)+64)) = d&4294967295 | f<<(uint(mG)%64)
	if j == 0 {
		goto b
	}
	mH = *(*int64)(unsafe.Add(a, uint64(b)+48))
	mI = *(*int64)(unsafe.Add(a, uint64(b)+16))
	mJ = 32
	*(*int64)(unsafe.Add(a, uint64(b)+88)) = mH&-4294967296 | int64(uint64(mI)>>(uint(mJ)%64))
	*(*int64)(unsafe.Add(a, uint64(b)+80)) = mI&4294967295 | mH<<(uint(mJ)%64)
	goto b
aO:
	*(*int64)(unsafe.Add(a, uint64(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint64(b)+64)) = d
	if j == 0 {
		goto b
	}
	yA = *(*int64)(unsafe.Add(a, uint64(b)+48))
	*(*int64)(unsafe.Add(a, uint64(b)+88)) = yA
	yB = *(*int64)(unsafe.Add(a, uint64(b)+16))
	*(*int64)(unsafe.Add(a, uint64(b)+80)) = yB
	goto b
aP:
	f5 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	f6 = 32
	pF = base.I32_wrap_i64(int64(uint64(f5) >> (uint(f6) % 64)))
	gy = 255
	pG = base.I32_wrap_i64(int64(uint64(g) >> (uint(f6) % 64)))
	dG = 8
	gz = 65535
	dH = 65280
	dI = 16
	mE = 48
	pH = base.I32_wrap_i64(int64(uint64(g) >> (uint(mE) % 64)))
	*(*int64)(unsafe.Add(a, uint64(b)+72)) = base.I64_extend_i32_u((pF&gy|pG<<(uint(dG)%32))&gz|(pG&dH|int32(uint32(pF&dH)>>(uint(dG)%32)))<<(uint(dI)%32)) | base.I64_extend_i32_u((base.I32_wrap_i64(int64(uint64(f5)>>(uint(mE)%64)))&gy|pH<<(uint(dG)%32))&gz|(base.I32_wrap_i64(int64(uint64(f5)>>56))|pH&dH)<<(uint(dI)%32))<<(uint(f6)%64)
	gA = base.I32_wrap_i64(f5)
	iX = base.I32_wrap_i64(g)
	pI = int32(uint32(iX) >> (uint(dI) % 32))
	*(*int64)(unsafe.Add(a, uint64(b)+64)) = base.I64_extend_i32_u((gA&gy|iX<<(uint(dG)%32))&gz|(iX&dH|int32(uint32(gA&dH)>>(uint(dG)%32)))<<(uint(dI)%32)) | base.I64_extend_i32_u((int32(uint32(gA)>>(uint(dI)%32))&gy|pI<<(uint(dG)%32))&gz|(pI&dH|int32(uint32(gA)>>24))<<(uint(dI)%32))<<(uint(f6)%64)
	if j == 0 {
		goto b
	}
	f7 = *(*int64)(unsafe.Add(a, uint64(b)+24))
	f8 = 32
	pJ = base.I32_wrap_i64(int64(uint64(f7) >> (uint(f8) % 64)))
	gB = 255
	id = *(*int64)(unsafe.Add(a, uint64(b)+56))
	pK = base.I32_wrap_i64(int64(uint64(id) >> (uint(f8) % 64)))
	dJ = 8
	gC = 65535
	dK = 65280
	dL = 16
	mF = 48
	pL = base.I32_wrap_i64(int64(uint64(id) >> (uint(mF) % 64)))
	*(*int64)(unsafe.Add(a, uint64(b)+88)) = base.I64_extend_i32_u((pJ&gB|pK<<(uint(dJ)%32))&gC|(pK&dK|int32(uint32(pJ&dK)>>(uint(dJ)%32)))<<(uint(dL)%32)) | base.I64_extend_i32_u((base.I32_wrap_i64(int64(uint64(f7)>>(uint(mF)%64)))&gB|pL<<(uint(dJ)%32))&gC|(base.I32_wrap_i64(int64(uint64(f7)>>56))|pL&dK)<<(uint(dL)%32))<<(uint(f8)%64)
	gD = base.I32_wrap_i64(f7)
	iY = base.I32_wrap_i64(id)
	pM = int32(uint32(iY) >> (uint(dL) % 32))
	*(*int64)(unsafe.Add(a, uint64(b)+80)) = base.I64_extend_i32_u((gD&gB|iY<<(uint(dJ)%32))&gC|(iY&dK|int32(uint32(gD&dK)>>(uint(dJ)%32)))<<(uint(dL)%32)) | base.I64_extend_i32_u((int32(uint32(gD)>>(uint(dL)%32))&gB|pM<<(uint(dJ)%32))&gC|(pM&dK|int32(uint32(gD)>>24))<<(uint(dL)%32))<<(uint(f8)%64)
	goto b
aQ:
	ib = *(*int64)(unsafe.Add(a, uint64(b)+8))
	pv = base.I32_wrap_i64(ib)
	pw = 65535
	px = base.I32_wrap_i64(g)
	iV = 16
	py = -65536
	f3 = 32
	*(*int64)(unsafe.Add(a, uint64(b)+64)) = base.I64_extend_i32_u(pv&pw|px<<(uint(iV)%32)) | base.I64_extend_i32_u(px&py|int32(uint32(pv)>>(uint(iV)%32)))<<(uint(f3)%64)
	pz = base.I32_wrap_i64(int64(uint64(g) >> (uint(f3) % 64)))
	*(*int64)(unsafe.Add(a, uint64(b)+72)) = base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(ib)>>(uint(f3)%64)))&pw|pz<<(uint(iV)%32)) | base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(ib)>>48))|pz&py)<<(uint(f3)%64)
	if j == 0 {
		goto b
	}
	ic = *(*int64)(unsafe.Add(a, uint64(b)+24))
	pA = base.I32_wrap_i64(ic)
	pB = 65535
	mD = *(*int64)(unsafe.Add(a, uint64(b)+56))
	pC = base.I32_wrap_i64(mD)
	iW = 16
	pD = -65536
	f4 = 32
	*(*int64)(unsafe.Add(a, uint64(b)+80)) = base.I64_extend_i32_u(pA&pB|pC<<(uint(iW)%32)) | base.I64_extend_i32_u(pC&pD|int32(uint32(pA)>>(uint(iW)%32)))<<(uint(f4)%64)
	pE = base.I32_wrap_i64(int64(uint64(mD) >> (uint(f4) % 64)))
	*(*int64)(unsafe.Add(a, uint64(b)+88)) = base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(ic)>>(uint(f4)%64)))&pB|pE<<(uint(iW)%32)) | base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(ic)>>48))|pE&pD)<<(uint(f4)%64)
	goto b
aR:
	my = *(*int64)(unsafe.Add(a, uint64(b)+8))
	mz = 32
	*(*int64)(unsafe.Add(a, uint64(b)+72)) = g&-4294967296 | int64(uint64(my)>>(uint(mz)%64))
	*(*int64)(unsafe.Add(a, uint64(b)+64)) = my&4294967295 | g<<(uint(mz)%64)
	if j == 0 {
		goto b
	}
	mA = *(*int64)(unsafe.Add(a, uint64(b)+56))
	mB = *(*int64)(unsafe.Add(a, uint64(b)+24))
	mC = 32
	*(*int64)(unsafe.Add(a, uint64(b)+88)) = mA&-4294967296 | int64(uint64(mB)>>(uint(mC)%64))
	*(*int64)(unsafe.Add(a, uint64(b)+80)) = mB&4294967295 | mA<<(uint(mC)%64)
	goto b
aS:
	*(*int64)(unsafe.Add(a, uint64(b)+72)) = g
	yx = *(*int64)(unsafe.Add(a, uint64(b)+8))
	*(*int64)(unsafe.Add(a, uint64(b)+64)) = yx
	if j == 0 {
		goto b
	}
	yy = *(*int64)(unsafe.Add(a, uint64(b)+56))
	*(*int64)(unsafe.Add(a, uint64(b)+88)) = yy
	yz = *(*int64)(unsafe.Add(a, uint64(b)+24))
	*(*int64)(unsafe.Add(a, uint64(b)+80)) = yz
	goto b
ar:
	yp = *(*int64)(unsafe.Add(a, uint64(v)))
	*(*int64)(unsafe.Add(a, uint64(fi))) = yp
	yq = *(*int64)(unsafe.Add(a, uint64(e+24)))
	*(*int64)(unsafe.Add(a, uint64(b+88))) = yq
	yr = *(*int64)(unsafe.Add(a, uint64(e+16)))
	*(*int64)(unsafe.Add(a, uint64(b+80))) = yr
	pu = G & 4
	if G&8 != 0 {
		goto aT
	}
	if pu != 0 {
		goto aU
	}
	gv = base.I32_wrap_i64(f)
	gw = base.I32_wrap_i64(d)
	switch base.I32_wrap_i64(base.I64_extend_i32_u(G)&3) - 1 {
	case 0:
		goto aV
	case 1:
		goto aW
	case 2:
		goto aX
	default:
	}
	m.StepsLeft = c - 1
	Ak = Fn16533(m, l0, gw, gv)
	a = m.M
	c = m.StepsLeft
	gx = Ak
d:
	ci = base.I64_extend_i32_u(gx) | d&-4294967296
c:
	a0 = h + base.I64_extend_i32_u(i)&15<<5
	yw = *(*int64)(unsafe.Add(a, uint64(b)+72))
	if guarded && uint64(a0) >= m.MaxMem || !guarded && uint64(a0)|(m.MemSize.Load()-uint64(a0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a0)+8)) = yw
	*(*int64)(unsafe.Add(a, uint64(a0))) = ci
	if 0 <= q {
		goto a
	}
	mx = 0
	if !guarded && uint64(a0)|(m.MemSize.Load()-uint64(a0+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a0)+16)) = mx
	if !guarded && uint64(a0+24)|(m.MemSize.Load()-uint64(a0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a0+24))) = mx
	goto a
s:
	if guarded {
		if uint64(C)+uint64(_consts[22]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(C)+uint64(_consts[23]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(C)+uint64(_consts[24]) >= m.MaxMem {
			panic(oob{})
		}
	}
	eL = 0
aY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dw = b - -64 + eL
	dx = b + 32 + eL
	if !guarded && uint64(dx)|(m.MemSize.Load()-uint64(dx+8)) >= 1<<48 {
		panic(oob{})
	}
	yh = *(*int64)(unsafe.Add(a, uint64(dx)))
	dy = eL + b
	if !guarded && uint64(dy)|(m.MemSize.Load()-uint64(dy+8)) >= 1<<48 {
		panic(oob{})
	}
	yi = *(*int64)(unsafe.Add(a, uint64(dy)))
	if !guarded && uint64(dw)|(m.MemSize.Load()-uint64(dw+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dw))) = yh & yi
	bF = 8
	if !guarded && uint64(dx+bF)|(m.MemSize.Load()-uint64(dx+bF+8)) >= 1<<48 {
		panic(oob{})
	}
	yj = *(*int64)(unsafe.Add(a, uint64(dx+bF)))
	if !guarded && uint64(dy+bF)|(m.MemSize.Load()-uint64(dy+bF+8)) >= 1<<48 {
		panic(oob{})
	}
	yk = *(*int64)(unsafe.Add(a, uint64(dy+bF)))
	if !guarded && uint64(dw+bF)|(m.MemSize.Load()-uint64(dw+bF+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dw+bF))) = yj & yk
	mv = eL + 16
	if R<<3 != mv {
		eL = mv
		goto aY
	}
	aL = h + base.I64_extend_i32_u(i)&15<<5
	yl = *(*int64)(unsafe.Add(a, uint64(b)+72))
	if guarded && uint64(aL) >= m.MaxMem || !guarded && uint64(aL)|(m.MemSize.Load()-uint64(aL+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aL)+8)) = yl
	ym = *(*int64)(unsafe.Add(a, uint64(b)+64))
	*(*int64)(unsafe.Add(a, uint64(aL))) = ym
	if 0 <= q {
		goto a
	}
	dz = aL + 16
	if j == 0 {
		goto aZ
	}
	yn = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(dz)|(m.MemSize.Load()-uint64(dz+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dz))) = yn
	yo = *(*int64)(unsafe.Add(a, uint64(b+88)))
	if !guarded && uint64(aL+24)|(m.MemSize.Load()-uint64(aL+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aL+24))) = yo
	goto a
t:
	if guarded {
		if uint64(C)+uint64(_consts[22]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(C)+uint64(_consts[23]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(C)+uint64(_consts[24]) >= m.MaxMem {
			panic(oob{})
		}
	}
	eK = 0
a0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ds = b - -64 + eK
	dt = b + 32 + eK
	if !guarded && uint64(dt)|(m.MemSize.Load()-uint64(dt+8)) >= 1<<48 {
		panic(oob{})
	}
	x9 = *(*int64)(unsafe.Add(a, uint64(dt)))
	du = eK + b
	if !guarded && uint64(du)|(m.MemSize.Load()-uint64(du+8)) >= 1<<48 {
		panic(oob{})
	}
	ya = *(*int64)(unsafe.Add(a, uint64(du)))
	ms = -1
	if !guarded && uint64(ds)|(m.MemSize.Load()-uint64(ds+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ds))) = x9 & (ya ^ ms)
	bE = 8
	if !guarded && uint64(dt+bE)|(m.MemSize.Load()-uint64(dt+bE+8)) >= 1<<48 {
		panic(oob{})
	}
	yb = *(*int64)(unsafe.Add(a, uint64(dt+bE)))
	if !guarded && uint64(du+bE)|(m.MemSize.Load()-uint64(du+bE+8)) >= 1<<48 {
		panic(oob{})
	}
	yc = *(*int64)(unsafe.Add(a, uint64(du+bE)))
	if !guarded && uint64(ds+bE)|(m.MemSize.Load()-uint64(ds+bE+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ds+bE))) = yb & (yc ^ ms)
	mt = eK + 16
	if R<<3 != mt {
		eK = mt
		goto a0
	}
	aK = h + base.I64_extend_i32_u(i)&15<<5
	yd = *(*int64)(unsafe.Add(a, uint64(b)+72))
	if guarded && uint64(aK) >= m.MaxMem || !guarded && uint64(aK)|(m.MemSize.Load()-uint64(aK+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aK)+8)) = yd
	ye = *(*int64)(unsafe.Add(a, uint64(b)+64))
	*(*int64)(unsafe.Add(a, uint64(aK))) = ye
	if 0 <= q {
		goto a
	}
	dv = aK + 16
	if j == 0 {
		goto a1
	}
	yf = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(dv)|(m.MemSize.Load()-uint64(dv+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dv))) = yf
	yg = *(*int64)(unsafe.Add(a, uint64(b+88)))
	if !guarded && uint64(aK+24)|(m.MemSize.Load()-uint64(aK+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aK+24))) = yg
	goto a
u:
	if guarded {
		if uint64(C)+uint64(_consts[22]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(C)+uint64(_consts[23]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(C)+uint64(_consts[24]) >= m.MaxMem {
			panic(oob{})
		}
	}
	eJ = 0
a2:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	do = b - -64 + eJ
	dp = b + 32 + eJ
	if !guarded && uint64(dp)|(m.MemSize.Load()-uint64(dp+8)) >= 1<<48 {
		panic(oob{})
	}
	x1 = *(*int64)(unsafe.Add(a, uint64(dp)))
	dq = eJ + b
	if !guarded && uint64(dq)|(m.MemSize.Load()-uint64(dq+8)) >= 1<<48 {
		panic(oob{})
	}
	x2 = *(*int64)(unsafe.Add(a, uint64(dq)))
	if !guarded && uint64(do)|(m.MemSize.Load()-uint64(do+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(do))) = x1 | x2
	bD = 8
	if !guarded && uint64(dp+bD)|(m.MemSize.Load()-uint64(dp+bD+8)) >= 1<<48 {
		panic(oob{})
	}
	x3 = *(*int64)(unsafe.Add(a, uint64(dp+bD)))
	if !guarded && uint64(dq+bD)|(m.MemSize.Load()-uint64(dq+bD+8)) >= 1<<48 {
		panic(oob{})
	}
	x4 = *(*int64)(unsafe.Add(a, uint64(dq+bD)))
	if !guarded && uint64(do+bD)|(m.MemSize.Load()-uint64(do+bD+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(do+bD))) = x3 | x4
	mq = eJ + 16
	if R<<3 != mq {
		eJ = mq
		goto a2
	}
	aJ = h + base.I64_extend_i32_u(i)&15<<5
	x5 = *(*int64)(unsafe.Add(a, uint64(b)+72))
	if guarded && uint64(aJ) >= m.MaxMem || !guarded && uint64(aJ)|(m.MemSize.Load()-uint64(aJ+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aJ)+8)) = x5
	x6 = *(*int64)(unsafe.Add(a, uint64(b)+64))
	*(*int64)(unsafe.Add(a, uint64(aJ))) = x6
	if 0 <= q {
		goto a
	}
	dr = aJ + 16
	if j == 0 {
		goto a3
	}
	x7 = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(dr)|(m.MemSize.Load()-uint64(dr+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dr))) = x7
	x8 = *(*int64)(unsafe.Add(a, uint64(b+88)))
	if !guarded && uint64(aJ+24)|(m.MemSize.Load()-uint64(aJ+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aJ+24))) = x8
	goto a
v:
	if guarded {
		if uint64(C)+uint64(_consts[22]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(C)+uint64(_consts[23]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(C)+uint64(_consts[24]) >= m.MaxMem {
			panic(oob{})
		}
	}
	eI = 0
a4:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dk = b - -64 + eI
	dl = b + 32 + eI
	if !guarded && uint64(dl)|(m.MemSize.Load()-uint64(dl+8)) >= 1<<48 {
		panic(oob{})
	}
	xT = *(*int64)(unsafe.Add(a, uint64(dl)))
	dm = eI + b
	if !guarded && uint64(dm)|(m.MemSize.Load()-uint64(dm+8)) >= 1<<48 {
		panic(oob{})
	}
	xU = *(*int64)(unsafe.Add(a, uint64(dm)))
	if !guarded && uint64(dk)|(m.MemSize.Load()-uint64(dk+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dk))) = xT ^ xU
	bC = 8
	if !guarded && uint64(dl+bC)|(m.MemSize.Load()-uint64(dl+bC+8)) >= 1<<48 {
		panic(oob{})
	}
	xV = *(*int64)(unsafe.Add(a, uint64(dl+bC)))
	if !guarded && uint64(dm+bC)|(m.MemSize.Load()-uint64(dm+bC+8)) >= 1<<48 {
		panic(oob{})
	}
	xW = *(*int64)(unsafe.Add(a, uint64(dm+bC)))
	if !guarded && uint64(dk+bC)|(m.MemSize.Load()-uint64(dk+bC+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dk+bC))) = xV ^ xW
	mo = eI + 16
	if R<<3 != mo {
		eI = mo
		goto a4
	}
	aI = h + base.I64_extend_i32_u(i)&15<<5
	xX = *(*int64)(unsafe.Add(a, uint64(b)+72))
	if guarded && uint64(aI) >= m.MaxMem || !guarded && uint64(aI)|(m.MemSize.Load()-uint64(aI+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aI)+8)) = xX
	xY = *(*int64)(unsafe.Add(a, uint64(b)+64))
	*(*int64)(unsafe.Add(a, uint64(aI))) = xY
	if 0 <= q {
		goto a
	}
	dn = aI + 16
	if j == 0 {
		goto a5
	}
	xZ = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(dn)|(m.MemSize.Load()-uint64(dn+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dn))) = xZ
	x0 = *(*int64)(unsafe.Add(a, uint64(b+88)))
	if !guarded && uint64(aI+24)|(m.MemSize.Load()-uint64(aI+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aI+24))) = x0
	goto a
e:
	aH = h + base.I64_extend_i32_u(i)&15<<5
	xP = *(*int64)(unsafe.Add(a, uint64(b)+72))
	if guarded && uint64(aH) >= m.MaxMem || !guarded && uint64(aH)|(m.MemSize.Load()-uint64(aH+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aH)+8)) = xP
	xQ = *(*int64)(unsafe.Add(a, uint64(b)+64))
	*(*int64)(unsafe.Add(a, uint64(aH))) = xQ
	if 0 <= q {
		goto a
	}
	dj = aH + 16
	if j == 0 {
		goto a6
	}
	xR = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(dj)|(m.MemSize.Load()-uint64(dj+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dj))) = xR
	xS = *(*int64)(unsafe.Add(a, uint64(b+88)))
	if !guarded && uint64(aH+24)|(m.MemSize.Load()-uint64(aH+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aH+24))) = xS
	goto a
a7:
	mk = 0
	h9 = mk
	ia = mk
a8:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	xH = *(*int64)(unsafe.Add(a, uint64(v)))
	if !guarded && uint64(b+104)|(m.MemSize.Load()-uint64(b+104+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+104))) = xH
	xI = *(*int64)(unsafe.Add(a, uint64(e+16)))
	if !guarded && uint64(b+112)|(m.MemSize.Load()-uint64(b+112+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+112))) = xI
	nB = 24
	xJ = *(*int64)(unsafe.Add(a, uint64(e+nB)))
	if !guarded && uint64(b+120)|(m.MemSize.Load()-uint64(b+120+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+120))) = xJ
	xK = *(*int64)(unsafe.Add(a, uint64(t)))
	if !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144))) = xK
	xL = *(*int64)(unsafe.Add(a, uint64(p+nB)))
	if !guarded && uint64(b+152)|(m.MemSize.Load()-uint64(b+152+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+152))) = xL
	*(*int64)(unsafe.Add(a, uint64(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint64(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+128)) = f
	bB = h9 & -8
	eH = bB + (b - -64)
	if guarded && uint64(b+128+bB) >= m.MaxMem || !guarded && uint64(b+128+bB)|(m.MemSize.Load()-uint64(b+128+bB+8)) >= 1<<48 {
		panic(oob{})
	}
	xM = *(*int64)(unsafe.Add(a, uint64(b+128+bB)))
	f2 = ia & 56
	if guarded && uint64(b+96+bB) >= m.MaxMem || !guarded && uint64(b+96+bB)|(m.MemSize.Load()-uint64(b+96+bB+8)) >= 1<<48 {
		panic(oob{})
	}
	xN = *(*int64)(unsafe.Add(a, uint64(b+96+bB)))
	ml = 255
	if guarded && uint64(eH) >= m.MaxMem || !guarded && uint64(eH)|(m.MemSize.Load()-uint64(eH+8)) >= 1<<48 {
		panic(oob{})
	}
	xO = *(*int64)(unsafe.Add(a, uint64(eH)))
	*(*int64)(unsafe.Add(a, uint64(eH))) = (int64(uint64(xM)>>(uint(f2)%64))+int64(uint64(xN)>>(uint(f2)%64)))&ml<<(uint(f2)%64) | xO&(ml<<(uint(f2)%64)^-1)
	mm = h9 + 1
	if D != mm {
		h9 = mm
		ia = ia + 8
		goto a8
	}
	goto e
f:
	aG = h + base.I64_extend_i32_u(i)&15<<5
	xD = *(*int64)(unsafe.Add(a, uint64(b)+72))
	if guarded && uint64(aG) >= m.MaxMem || !guarded && uint64(aG)|(m.MemSize.Load()-uint64(aG+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aG)+8)) = xD
	xE = *(*int64)(unsafe.Add(a, uint64(b)+64))
	*(*int64)(unsafe.Add(a, uint64(aG))) = xE
	if 0 <= q {
		goto a
	}
	di = aG + 16
	if j == 0 {
		goto a9
	}
	xF = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(di)|(m.MemSize.Load()-uint64(di+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(di))) = xF
	xG = *(*int64)(unsafe.Add(a, uint64(b+88)))
	if !guarded && uint64(aG+24)|(m.MemSize.Load()-uint64(aG+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aG+24))) = xG
	goto a
ba:
	mf = 0
	h7 = mf
	h8 = mf
bb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	xv = *(*int64)(unsafe.Add(a, uint64(v)))
	if !guarded && uint64(b+232)|(m.MemSize.Load()-uint64(b+232+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+232))) = xv
	nz = 16
	xw = *(*int64)(unsafe.Add(a, uint64(e+nz)))
	if !guarded && uint64(b+240)|(m.MemSize.Load()-uint64(b+240+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+240))) = xw
	nA = 24
	xx = *(*int64)(unsafe.Add(a, uint64(e+nA)))
	if !guarded && uint64(b+248)|(m.MemSize.Load()-uint64(b+248+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+248))) = xx
	xy = *(*int64)(unsafe.Add(a, uint64(t)))
	if !guarded && uint64(b+272)|(m.MemSize.Load()-uint64(b+272+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+272))) = xy
	xz = *(*int64)(unsafe.Add(a, uint64(p+nA)))
	if !guarded && uint64(b+280)|(m.MemSize.Load()-uint64(b+280+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+280))) = xz
	*(*int64)(unsafe.Add(a, uint64(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint64(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+256)) = f
	mg = 1
	bA = h8 << (uint(mg) % 64) & -8
	eG = bA + (b - -64)
	if guarded && uint64(b+256+bA) >= m.MaxMem || !guarded && uint64(b+256+bA)|(m.MemSize.Load()-uint64(b+256+bA+8)) >= 1<<48 {
		panic(oob{})
	}
	xA = *(*int64)(unsafe.Add(a, uint64(b+256+bA)))
	f1 = h7 & 48
	if guarded && uint64(b+224+bA) >= m.MaxMem || !guarded && uint64(b+224+bA)|(m.MemSize.Load()-uint64(b+224+bA+8)) >= 1<<48 {
		panic(oob{})
	}
	xB = *(*int64)(unsafe.Add(a, uint64(b+224+bA)))
	mh = 65535
	if guarded && uint64(eG) >= m.MaxMem || !guarded && uint64(eG)|(m.MemSize.Load()-uint64(eG+8)) >= 1<<48 {
		panic(oob{})
	}
	xC = *(*int64)(unsafe.Add(a, uint64(eG)))
	*(*int64)(unsafe.Add(a, uint64(eG))) = (int64(uint64(xA)>>(uint(f1)%64))+int64(uint64(xB)>>(uint(f1)%64)))&mh<<(uint(f1)%64) | xC&(mh<<(uint(f1)%64)^-1)
	mi = h8 + mg
	if jf != mi {
		h7 = h7 + nz
		h8 = mi
		goto bb
	}
	goto f
g:
	aF = h + base.I64_extend_i32_u(i)&15<<5
	xr = *(*int64)(unsafe.Add(a, uint64(b)+72))
	if guarded && uint64(aF) >= m.MaxMem || !guarded && uint64(aF)|(m.MemSize.Load()-uint64(aF+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aF)+8)) = xr
	xs = *(*int64)(unsafe.Add(a, uint64(b)+64))
	*(*int64)(unsafe.Add(a, uint64(aF))) = xs
	if 0 <= q {
		goto a
	}
	dh = aF + 16
	if j == 0 {
		goto bc
	}
	xt = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(dh)|(m.MemSize.Load()-uint64(dh+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dh))) = xt
	xu = *(*int64)(unsafe.Add(a, uint64(b+88)))
	if !guarded && uint64(aF+24)|(m.MemSize.Load()-uint64(aF+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aF+24))) = xu
	goto a
bd:
	ma = 0
	h5 = ma
	h6 = ma
be:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	xj = *(*int64)(unsafe.Add(a, uint64(t)))
	if !guarded && uint64(b+592)|(m.MemSize.Load()-uint64(b+592+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+592))) = xj
	nx = 24
	xk = *(*int64)(unsafe.Add(a, uint64(p+nx)))
	if !guarded && uint64(b+600)|(m.MemSize.Load()-uint64(b+600+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+600))) = xk
	xl = *(*int64)(unsafe.Add(a, uint64(v)))
	*(*int64)(unsafe.Add(a, uint64(b+552))) = xl
	ny = 16
	xm = *(*int64)(unsafe.Add(a, uint64(e+ny)))
	*(*int64)(unsafe.Add(a, uint64(b+560))) = xm
	xn = *(*int64)(unsafe.Add(a, uint64(e+nx)))
	*(*int64)(unsafe.Add(a, uint64(b+568))) = xn
	*(*int64)(unsafe.Add(a, uint64(b)+584)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+576)) = f
	*(*int64)(unsafe.Add(a, uint64(b)+544)) = d
	mb = 1
	bz = h6 << (uint(mb) % 64) & -8
	eF = bz + (b - -64)
	if guarded && uint64(b+544+bz) >= m.MaxMem || !guarded && uint64(b+544+bz)|(m.MemSize.Load()-uint64(b+544+bz+8)) >= 1<<48 {
		panic(oob{})
	}
	xo = *(*int64)(unsafe.Add(a, uint64(b+544+bz)))
	f0 = h5 & 48
	if guarded && uint64(b+576+bz) >= m.MaxMem || !guarded && uint64(b+576+bz)|(m.MemSize.Load()-uint64(b+576+bz+8)) >= 1<<48 {
		panic(oob{})
	}
	xp = *(*int64)(unsafe.Add(a, uint64(b+576+bz)))
	mc = 65535
	if guarded && uint64(eF) >= m.MaxMem || !guarded && uint64(eF)|(m.MemSize.Load()-uint64(eF+8)) >= 1<<48 {
		panic(oob{})
	}
	xq = *(*int64)(unsafe.Add(a, uint64(eF)))
	*(*int64)(unsafe.Add(a, uint64(eF))) = (int64(uint64(xo)>>(uint(f0)%64))-int64(uint64(xp)>>(uint(f0)%64)))&mc<<(uint(f0)%64) | xq&(mc<<(uint(f0)%64)^-1)
	md = h6 + mb
	if jp != md {
		h5 = h5 + ny
		h6 = md
		goto be
	}
	goto g
au:
	lX = *(*int64)(unsafe.Add(a, uint64(t)))
	*(*int64)(unsafe.Add(a, uint64(r))) = lX
	lY = p + 24
	lZ = *(*int64)(unsafe.Add(a, uint64(lY)))
	*(*int64)(unsafe.Add(a, uint64(b+88))) = lZ
	fU = b + 1880
	if !guarded && uint64(fU)|(m.MemSize.Load()-uint64(fU+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(fU))) = lZ
	*(*int64)(unsafe.Add(a, uint64(b)+1864)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+1856)) = f
	df = int64(uint64(s)>>8) & 1 << 3
	cg = df + (b + 1856)
	if guarded && uint64(cg) >= m.MaxMem || !guarded && uint64(cg)|(m.MemSize.Load()-uint64(cg+8)) >= 1<<48 {
		panic(oob{})
	}
	w5 = *(*int64)(unsafe.Add(a, uint64(cg)))
	*(*int64)(unsafe.Add(a, uint64(b)+1864)) = g
	w6 = *(*int64)(unsafe.Add(a, uint64(cg)))
	*(*int64)(unsafe.Add(a, uint64(b)+1856)) = f
	*(*int64)(unsafe.Add(a, uint64(b)+1864)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint64(b)+1872)) = lX
	w7 = *(*int64)(unsafe.Add(a, uint64(cg)))
	*(*int64)(unsafe.Add(a, uint64(b)+1864)) = g
	w8 = *(*int64)(unsafe.Add(a, uint64(lY)))
	*(*int64)(unsafe.Add(a, uint64(fU))) = w8
	w9 = *(*int64)(unsafe.Add(a, uint64(t)))
	*(*int64)(unsafe.Add(a, uint64(b)+1872)) = w9
	xa = *(*int64)(unsafe.Add(a, uint64(cg)))
	l2 = 2
	fV = 48
	l3 = int64(uint64(s)>>(uint(l2)%64)) & fV
	l4 = s & fV
	l5 = s << (uint(l2) % 64) & fV
	l6 = s << 4
	if guarded && uint64(b - -64 + df) >= m.MaxMem || !guarded && uint64(b - -64 + df)|(m.MemSize.Load()-uint64(b - -64 + df + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b - -64 + df))) = int64(uint64(xa)>>(uint(l3)%64))<<(uint(fV)%64) | (int64(uint64(w7)>>(uint(l4)%64))<<32&281470681743360 | (int64(uint64(w6)>>(uint(l5)%64))<<16&4294901760 | int64(uint64(w5)>>(uint(l6)%64))&65535))
	if j != 0 {
		goto bf
	}
bg:
	aE = h + base.I64_extend_i32_u(i)&15<<5
	xf = *(*int64)(unsafe.Add(a, uint64(b)+72))
	if guarded && uint64(aE) >= m.MaxMem || !guarded && uint64(aE)|(m.MemSize.Load()-uint64(aE+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aE)+8)) = xf
	xg = *(*int64)(unsafe.Add(a, uint64(b)+64))
	*(*int64)(unsafe.Add(a, uint64(aE))) = xg
	if 0 <= q {
		goto a
	}
	dg = aE + 16
	if j == 0 {
		goto bh
	}
	xh = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(dg)|(m.MemSize.Load()-uint64(dg+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dg))) = xh
	xi = *(*int64)(unsafe.Add(a, uint64(b+88)))
	if !guarded && uint64(aE+24)|(m.MemSize.Load()-uint64(aE+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aE+24))) = xi
	goto a
av:
	lL = 0
	ex = s & 255
	if uint64(ex) < 32 {
		goto bi
	}
	lU = lL
	lV = dT
bj:
	aD = h + base.I64_extend_i32_u(i)&15<<5
	if guarded && uint64(aD) >= m.MaxMem || !guarded && uint64(aD)|(m.MemSize.Load()-uint64(aD+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aD)+8)) = lV
	*(*int64)(unsafe.Add(a, uint64(aD))) = lU
	if 0 <= q {
		goto a
	}
	de = aD + 16
	if j == 0 {
		goto bk
	}
	w3 = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(de)|(m.MemSize.Load()-uint64(de+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(de))) = w3
	w4 = *(*int64)(unsafe.Add(a, uint64(b+88)))
	if !guarded && uint64(aD+24)|(m.MemSize.Load()-uint64(aD+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aD+24))) = w4
	goto a
Y:
	fL = b + 1976
	az = 8
	lD = p + 24
	wn = *(*int64)(unsafe.Add(a, uint64(lD)))
	if !guarded && uint64(fL)|(m.MemSize.Load()-uint64(fL+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(fL))) = wn
	*(*int64)(unsafe.Add(a, uint64(b)+1960)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+1952)) = f
	H = b + 1952
	a4 = 2
	if guarded && uint64(H+s<<(uint(a4)%64)&az) >= m.MaxMem || !guarded && uint64(H+s<<(uint(a4)%64)&az)|(m.MemSize.Load()-uint64(H+s<<(uint(a4)%64)&az+8)) >= 1<<48 {
		panic(oob{})
	}
	wo = *(*int64)(unsafe.Add(a, uint64(H+s<<(uint(a4)%64)&az)))
	*(*int64)(unsafe.Add(a, uint64(b)+1960)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+1952)) = f
	if guarded && uint64(H+s&az) >= m.MaxMem || !guarded && uint64(H+s&az)|(m.MemSize.Load()-uint64(H+s&az+8)) >= 1<<48 {
		panic(oob{})
	}
	wp = *(*int64)(unsafe.Add(a, uint64(H+s&az)))
	*(*int64)(unsafe.Add(a, uint64(b)+1960)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+1952)) = f
	wq = *(*int64)(unsafe.Add(a, uint64(t)))
	*(*int64)(unsafe.Add(a, uint64(b)+1968)) = wq
	lE = s << 5
	wr = int64(uint64(wo) >> (uint(lE) % 64))
	*(*uint32)(unsafe.Add(a, uint64(b)+64)) = uint32(wr)
	h2 = 32
	lF = s << 3 & h2
	ws = int64(uint64(wp) >> (uint(lF) % 64))
	*(*uint32)(unsafe.Add(a, uint64(b)+68)) = uint32(ws)
	cb = int64(uint64(s) >> (uint(a4) % 64))
	if guarded && uint64(H+cb&az) >= m.MaxMem || !guarded && uint64(H+cb&az)|(m.MemSize.Load()-uint64(H+cb&az+8)) >= 1<<48 {
		panic(oob{})
	}
	wt = *(*int64)(unsafe.Add(a, uint64(H+cb&az)))
	*(*int64)(unsafe.Add(a, uint64(b)+1960)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+1952)) = f
	lG = 1
	lH = s << (uint(lG) % 64) & h2
	wu = int64(uint64(wt) >> (uint(lH) % 64))
	*(*uint32)(unsafe.Add(a, uint64(b)+72)) = uint32(wu)
	wv = *(*int64)(unsafe.Add(a, uint64(lD)))
	*(*int64)(unsafe.Add(a, uint64(fL))) = wv
	cc = int64(uint64(s)>>6) & a4
	if guarded && uint64(H+cc<<(uint(a4)%64)) >= m.MaxMem || !guarded && uint64(H+cc<<(uint(a4)%64))|(m.MemSize.Load()-uint64(H+cc<<(uint(a4)%64)+8)) >= 1<<48 {
		panic(oob{})
	}
	ww = *(*int64)(unsafe.Add(a, uint64(H+cc<<(uint(a4)%64))))
	lI = int64(uint64(s)>>(uint(lG)%64)) & h2
	wx = int64(uint64(ww) >> (uint(lI) % 64))
	*(*uint32)(unsafe.Add(a, uint64(b+76))) = uint32(wx)
	wy = *(*int64)(unsafe.Add(a, uint64(t)))
	*(*int64)(unsafe.Add(a, uint64(b)+1968)) = wy
	if j != 0 {
		goto bl
	}
bm:
	aC = h + base.I64_extend_i32_u(i)&15<<5
	wJ = *(*int64)(unsafe.Add(a, uint64(b)+72))
	if guarded && uint64(aC) >= m.MaxMem || !guarded && uint64(aC)|(m.MemSize.Load()-uint64(aC+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aC)+8)) = wJ
	wK = *(*int64)(unsafe.Add(a, uint64(b)+64))
	*(*int64)(unsafe.Add(a, uint64(aC))) = wK
	if 0 <= q {
		goto a
	}
	db = aC + 16
	if j == 0 {
		goto bn
	}
	wL = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(db)|(m.MemSize.Load()-uint64(db+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(db))) = wL
	wM = *(*int64)(unsafe.Add(a, uint64(b+88)))
	if !guarded && uint64(aC+24)|(m.MemSize.Load()-uint64(aC+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aC+24))) = wM
	goto a
ac:
	ly = f & 255
	lz = 0
	h0 = lz
	h1 = lz
bo:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ew = b - -64 + h1&-8
	if guarded && uint64(ew) >= m.MaxMem || !guarded && uint64(ew)|(m.MemSize.Load()-uint64(ew+8)) >= 1<<48 {
		panic(oob{})
	}
	wi = *(*int64)(unsafe.Add(a, uint64(ew)))
	fK = h0 & 48
	lA = -1
	*(*int64)(unsafe.Add(a, uint64(ew))) = (wi&(int64(255)<<(uint(fK)%64)^lA)|ly<<(uint(fK)%64))&(int64(65280)<<(uint(fK)%64)^lA) | ly<<(uint(fK|8)%64)
	lB = h1 + 2
	if D != lB {
		h0 = h0 + 16
		h1 = lB
		goto bo
	}
	ay = h + base.I64_extend_i32_u(i)&15<<5
	wj = *(*int64)(unsafe.Add(a, uint64(b)+72))
	if guarded && uint64(ay) >= m.MaxMem || !guarded && uint64(ay)|(m.MemSize.Load()-uint64(ay+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ay)+8)) = wj
	wk = *(*int64)(unsafe.Add(a, uint64(b)+64))
	*(*int64)(unsafe.Add(a, uint64(ay))) = wk
	da = ay + 16
	if j == 0 {
		goto bp
	}
	wl = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(da)|(m.MemSize.Load()-uint64(da+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(da))) = wl
	wm = *(*int64)(unsafe.Add(a, uint64(b+88)))
	if !guarded && uint64(ay+24)|(m.MemSize.Load()-uint64(ay+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ay+24))) = wm
	goto a
ad:
	ls = f & 65535
	lt = 0
	hY = lt
	hZ = lt
bq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ev = b - -64 + hZ<<1&-8
	if guarded && uint64(ev) >= m.MaxMem || !guarded && uint64(ev)|(m.MemSize.Load()-uint64(ev+8)) >= 1<<48 {
		panic(oob{})
	}
	wd = *(*int64)(unsafe.Add(a, uint64(ev)))
	lu = 32
	fJ = hY & lu
	lv = -1
	*(*int64)(unsafe.Add(a, uint64(ev))) = (wd&(int64(65535)<<(uint(fJ)%64)^lv)|ls<<(uint(fJ)%64))&(int64(4294901760)<<(uint(fJ)%64)^lv) | ls<<(uint(fJ|16)%64)
	lw = hZ + 2
	if int64(uint64(D)>>1) != lw {
		hY = hY + lu
		hZ = lw
		goto bq
	}
	ax = h + base.I64_extend_i32_u(i)&15<<5
	we = *(*int64)(unsafe.Add(a, uint64(b)+72))
	if guarded && uint64(ax) >= m.MaxMem || !guarded && uint64(ax)|(m.MemSize.Load()-uint64(ax+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ax)+8)) = we
	wf = *(*int64)(unsafe.Add(a, uint64(b)+64))
	*(*int64)(unsafe.Add(a, uint64(ax))) = wf
	c9 = ax + 16
	if j == 0 {
		goto br
	}
	wg = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(c9)|(m.MemSize.Load()-uint64(c9+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c9))) = wg
	wh = *(*int64)(unsafe.Add(a, uint64(b+88)))
	if !guarded && uint64(ax+24)|(m.MemSize.Load()-uint64(ax+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ax+24))) = wh
	goto a
ae:
	if guarded {
		if uint64(b - -64) >= m.MaxMem {
			panic(oob{})
		}
	}
	eu = b - -64
	lp = Q
bs:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !guarded && uint64(eu)|(m.MemSize.Load()-uint64(eu+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(eu))) = f&4294967295 | f<<32
	lq = lp - 2
	if lq != 0 {
		eu = eu + 8
		lp = lq
		goto bs
	}
	aw = h + base.I64_extend_i32_u(i)&15<<5
	v9 = *(*int64)(unsafe.Add(a, uint64(b)+72))
	if guarded && uint64(aw) >= m.MaxMem || !guarded && uint64(aw)|(m.MemSize.Load()-uint64(aw+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aw)+8)) = v9
	wa = *(*int64)(unsafe.Add(a, uint64(b)+64))
	*(*int64)(unsafe.Add(a, uint64(aw))) = wa
	c8 = aw + 16
	if j == 0 {
		goto bt
	}
	wb = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(c8)|(m.MemSize.Load()-uint64(c8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c8))) = wb
	wc = *(*int64)(unsafe.Add(a, uint64(b+88)))
	if !guarded && uint64(aw+24)|(m.MemSize.Load()-uint64(aw+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aw+24))) = wc
	goto a
af:
	if guarded {
		if uint64(b - -64) >= m.MaxMem {
			panic(oob{})
		}
	}
	et = b - -64
	lm = R
bu:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !guarded && uint64(et)|(m.MemSize.Load()-uint64(et+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(et))) = f
	ln = lm - 1
	if ln != 0 {
		et = et + 8
		lm = ln
		goto bu
	}
	av = h + base.I64_extend_i32_u(i)&15<<5
	v5 = *(*int64)(unsafe.Add(a, uint64(b)+72))
	if guarded && uint64(av) >= m.MaxMem || !guarded && uint64(av)|(m.MemSize.Load()-uint64(av+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(av)+8)) = v5
	v6 = *(*int64)(unsafe.Add(a, uint64(b)+64))
	*(*int64)(unsafe.Add(a, uint64(av))) = v6
	c7 = av + 16
	if j == 0 {
		goto bv
	}
	v7 = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(c7)|(m.MemSize.Load()-uint64(c7+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c7))) = v7
	v8 = *(*int64)(unsafe.Add(a, uint64(b+88)))
	if !guarded && uint64(av+24)|(m.MemSize.Load()-uint64(av+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(av+24))) = v8
	goto a
ag:
	by = h + base.I64_extend_i32_u(i)&15<<5
	if guarded && uint64(l0+dU<<3) >= m.MaxMem || !guarded && uint64(l0+dU<<3)|(m.MemSize.Load()-uint64(l0+dU<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	lk = *(*int64)(unsafe.Add(a, uint64(l0+dU<<3)))
	if G == 64 {
		goto bw
	}
	ll = lk & 4294967295
bx:
	if guarded && uint64(by) >= m.MaxMem || !guarded && uint64(by)|(m.MemSize.Load()-uint64(by+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(by))) = ll
	c6 = by + 8
	if q < 0 {
		goto by
	}
	if !guarded && uint64(c6)|(m.MemSize.Load()-uint64(c6+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c6))) = 0
	goto a
ai:
	c5 = b + 1984
	A = *(*int64)(unsafe.Add(a, uint64(b)+8))
	b4 = 24
	o = 255
	if guarded && uint64(int64(uint64(A)>>(uint(b4)%64))&o) >= m.MaxMem || !guarded && uint64(int64(uint64(A)>>(uint(b4)%64))&o)|(m.MemSize.Load()-uint64(int64(uint64(A)>>(uint(b4)%64))&o+int64(_consts[25]))) >= 1<<48 {
		panic(oob{})
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint64(int64(uint64(A)>>(uint(b4)%64))&o)+uint64(_consts[26]))))
	b5 = 56
	if guarded && uint64(int64(uint64(d)>>(uint(b5)%64))) >= m.MaxMem || !guarded && uint64(int64(uint64(d)>>(uint(b5)%64)))|(m.MemSize.Load()-uint64(int64(uint64(d)>>(uint(b5)%64))+int64(_consts[25]))) >= 1<<48 {
		panic(oob{})
	}
	e0 = int32(*(*int8)(unsafe.Add(a, uint64(int64(uint64(d)>>(uint(b5)%64)))+uint64(_consts[26]))))
	if guarded && uint64(A&o) >= m.MaxMem || !guarded && uint64(A&o)|(m.MemSize.Load()-uint64(A&o+int64(_consts[25]))) >= 1<<48 {
		panic(oob{})
	}
	e1 = int32(*(*int8)(unsafe.Add(a, uint64(A&o)+uint64(_consts[26]))))
	if guarded && uint64(int64(uint64(A)>>(uint(b5)%64))) >= m.MaxMem || !guarded && uint64(int64(uint64(A)>>(uint(b5)%64)))|(m.MemSize.Load()-uint64(int64(uint64(A)>>(uint(b5)%64))+int64(_consts[25]))) >= 1<<48 {
		panic(oob{})
	}
	e2 = int32(*(*int8)(unsafe.Add(a, uint64(int64(uint64(A)>>(uint(b5)%64)))+uint64(_consts[26]))))
	if guarded && uint64(d&o) >= m.MaxMem || !guarded && uint64(d&o)|(m.MemSize.Load()-uint64(d&o+int64(_consts[25]))) >= 1<<48 {
		panic(oob{})
	}
	e3 = int32(*(*int8)(unsafe.Add(a, uint64(d&o)+uint64(_consts[26]))))
	b6 = 16
	if guarded && uint64(int64(uint64(d)>>(uint(b6)%64))&o) >= m.MaxMem || !guarded && uint64(int64(uint64(d)>>(uint(b6)%64))&o)|(m.MemSize.Load()-uint64(int64(uint64(d)>>(uint(b6)%64))&o+int64(_consts[25]))) >= 1<<48 {
		panic(oob{})
	}
	e4 = int32(*(*int8)(unsafe.Add(a, uint64(int64(uint64(d)>>(uint(b6)%64))&o)+uint64(_consts[26]))))
	b7 = 40
	if guarded && uint64(int64(uint64(A)>>(uint(b7)%64))&o) >= m.MaxMem || !guarded && uint64(int64(uint64(A)>>(uint(b7)%64))&o)|(m.MemSize.Load()-uint64(int64(uint64(A)>>(uint(b7)%64))&o+int64(_consts[25]))) >= 1<<48 {
		panic(oob{})
	}
	e5 = int32(*(*int8)(unsafe.Add(a, uint64(int64(uint64(A)>>(uint(b7)%64))&o)+uint64(_consts[26]))))
	if guarded && uint64(int64(uint64(d)>>(uint(b4)%64))&o) >= m.MaxMem || !guarded && uint64(int64(uint64(d)>>(uint(b4)%64))&o)|(m.MemSize.Load()-uint64(int64(uint64(d)>>(uint(b4)%64))&o+int64(_consts[25]))) >= 1<<48 {
		panic(oob{})
	}
	e6 = int32(*(*int8)(unsafe.Add(a, uint64(int64(uint64(d)>>(uint(b4)%64))&o)+uint64(_consts[26]))))
	b8 = 48
	if guarded && uint64(int64(uint64(A)>>(uint(b8)%64))&o) >= m.MaxMem || !guarded && uint64(int64(uint64(A)>>(uint(b8)%64))&o)|(m.MemSize.Load()-uint64(int64(uint64(A)>>(uint(b8)%64))&o+int64(_consts[25]))) >= 1<<48 {
		panic(oob{})
	}
	e7 = int32(*(*int8)(unsafe.Add(a, uint64(int64(uint64(A)>>(uint(b8)%64))&o)+uint64(_consts[26]))))
	b9 = 8
	if guarded && uint64(int64(uint64(A)>>(uint(b9)%64))&o) >= m.MaxMem || !guarded && uint64(int64(uint64(A)>>(uint(b9)%64))&o)|(m.MemSize.Load()-uint64(int64(uint64(A)>>(uint(b9)%64))&o+int64(_consts[25]))) >= 1<<48 {
		panic(oob{})
	}
	e8 = int32(*(*int8)(unsafe.Add(a, uint64(int64(uint64(A)>>(uint(b9)%64))&o)+uint64(_consts[26]))))
	ca = 32
	if guarded && uint64(int64(uint64(d)>>(uint(ca)%64))&o) >= m.MaxMem || !guarded && uint64(int64(uint64(d)>>(uint(ca)%64))&o)|(m.MemSize.Load()-uint64(int64(uint64(d)>>(uint(ca)%64))&o+int64(_consts[25]))) >= 1<<48 {
		panic(oob{})
	}
	e9 = int32(*(*int8)(unsafe.Add(a, uint64(int64(uint64(d)>>(uint(ca)%64))&o)+uint64(_consts[26]))))
	if guarded && uint64(int64(uint64(A)>>(uint(b6)%64))&o) >= m.MaxMem || !guarded && uint64(int64(uint64(A)>>(uint(b6)%64))&o)|(m.MemSize.Load()-uint64(int64(uint64(A)>>(uint(b6)%64))&o+int64(_consts[25]))) >= 1<<48 {
		panic(oob{})
	}
	fa = int32(*(*int8)(unsafe.Add(a, uint64(int64(uint64(A)>>(uint(b6)%64))&o)+uint64(_consts[26]))))
	if guarded && uint64(int64(uint64(d)>>(uint(b7)%64))&o) >= m.MaxMem || !guarded && uint64(int64(uint64(d)>>(uint(b7)%64))&o)|(m.MemSize.Load()-uint64(int64(uint64(d)>>(uint(b7)%64))&o+int64(_consts[25]))) >= 1<<48 {
		panic(oob{})
	}
	fb = int32(*(*int8)(unsafe.Add(a, uint64(int64(uint64(d)>>(uint(b7)%64))&o)+uint64(_consts[26]))))
	if guarded && uint64(int64(uint64(d)>>(uint(b8)%64))&o) >= m.MaxMem || !guarded && uint64(int64(uint64(d)>>(uint(b8)%64))&o)|(m.MemSize.Load()-uint64(int64(uint64(d)>>(uint(b8)%64))&o+int64(_consts[25]))) >= 1<<48 {
		panic(oob{})
	}
	Ah = int32(*(*uint8)(unsafe.Add(a, uint64(int64(uint64(d)>>(uint(b8)%64))&o)+uint64(_consts[26]))))
	if guarded && uint64(int64(uint64(d)>>(uint(b9)%64))&o) >= m.MaxMem || !guarded && uint64(int64(uint64(d)>>(uint(b9)%64))&o)|(m.MemSize.Load()-uint64(int64(uint64(d)>>(uint(b9)%64))&o+int64(_consts[25]))) >= 1<<48 {
		panic(oob{})
	}
	Ai = int32(*(*uint8)(unsafe.Add(a, uint64(int64(uint64(d)>>(uint(b9)%64))&o)+uint64(_consts[26]))))
	if guarded && uint64(int64(uint64(A)>>(uint(ca)%64))&o) >= m.MaxMem || !guarded && uint64(int64(uint64(A)>>(uint(ca)%64))&o)|(m.MemSize.Load()-uint64(int64(uint64(A)>>(uint(ca)%64))&o+int64(_consts[25]))) >= 1<<48 {
		panic(oob{})
	}
	Aj = int32(*(*uint8)(unsafe.Add(a, uint64(int64(uint64(A)>>(uint(ca)%64))&o)+uint64(_consts[26]))))
	fc = base.I32_extend8_s(Ai)
	O = 7
	L = 27
	N = 1
	pe = int32(uint32(fc)>>(uint(O)%32))&L ^ fc<<(uint(N)%32)
	fd = base.I32_extend8_s(Ah)
	fe = base.I32_extend8_s(Aj)
	pf = int32(uint32(fd)>>(uint(O)%32))&L ^ fd<<(uint(N)%32)
	iU = 255
	pg = int32(uint32(fe)>>(uint(O)%32))&L ^ fe<<(uint(N)%32)
	ph = eZ<<24>>31&L ^ eZ<<(uint(N)%32)
	pi = int32(uint32(e5)>>(uint(O)%32))&L ^ e5<<(uint(N)%32)
	pj = int32(uint32(e4)>>(uint(O)%32))&L ^ e4<<(uint(N)%32)
	au = 255
	hU = 8
	pk = int32(uint32(e1)>>(uint(O)%32))&L ^ e1<<(uint(N)%32)
	pl = int32(uint32(e0)>>(uint(O)%32))&L ^ e0<<(uint(N)%32)
	hV = 16
	hW = 24
	pm = int32(uint32(e8)>>(uint(O)%32))&L ^ e8<<(uint(N)%32)
	pn = int32(uint32(e7)>>(uint(O)%32))&L ^ e7<<(uint(N)%32)
	po = int32(uint32(e9)>>(uint(O)%32))&L ^ e9<<(uint(N)%32)
	pp = int32(uint32(e6)>>(uint(O)%32))&L ^ e6<<(uint(N)%32)
	pq = int32(uint32(fb)>>(uint(O)%32))&L ^ fb<<(uint(N)%32)
	pr = int32(uint32(fa)>>(uint(O)%32))&L ^ fa<<(uint(N)%32)
	ps = int32(uint32(e3)>>(uint(O)%32))&L ^ e3<<(uint(N)%32)
	pt = int32(uint32(e2)>>(uint(O)%32))&L ^ e2<<(uint(N)%32)
	li = 32
	if !guarded && uint64(c5)|(m.MemSize.Load()-uint64(c5+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c5))) = base.I64_extend_i32_u(pq^(pr^(e3^fa^e2)))&au<<(uint(hU)%64) | base.I64_extend_i32_u(ps^(fa^fb^e2)^pq)&au | base.I64_extend_i32_u(pt^(e2^e3^fb)^pr)&au<<(uint(hV)%64) | base.I64_extend_i32_u(e3^fb^fa^ps^pt)&au<<(uint(hW)%64) | (base.I64_extend_i32_u(pm^(pn^(e7^e9^e6)))&au<<(uint(hU)%64)|base.I64_extend_i32_u(po^(e7^e8^e6)^pm)&au|base.I64_extend_i32_u(pp^(e6^e9^e8)^pn)&au<<(uint(hV)%64)|base.I64_extend_i32_u(e8^e9^e7^po^pp)&au<<(uint(hW)%64))<<(uint(li)%64) ^ f
	if !guarded && uint64(c5)|(m.MemSize.Load()-uint64(c5+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c5)+8)) = base.I64_extend_i32_u((pe^(fd^fe^eZ^pf))&iU<<8|(pe^(pg^(fd^fc^eZ)))&iU|(eZ^fe^fc^ph^pf)&iU<<16|(fe^fc^fd^pg^ph)<<24)<<(uint(li)%64) | (base.I64_extend_i32_u(pi^(pj^(e1^e4^e0)))&au<<(uint(hU)%64) | base.I64_extend_i32_u(pk^(e4^e5^e0)^pi)&au | base.I64_extend_i32_u(e1^e0^e5^pl^pj)&au<<(uint(hV)%64) | base.I64_extend_i32_u(e1^e5^e4^pk^pl)&au<<(uint(hW)%64)) ^ g
	aZ = h + base.I64_extend_i32_u(i)&15<<5
	v3 = *(*int64)(unsafe.Add(a, uint64(b)+1992))
	if guarded && uint64(aZ) >= m.MaxMem || !guarded && uint64(aZ)|(m.MemSize.Load()-uint64(aZ+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aZ)+8)) = v3
	v4 = *(*int64)(unsafe.Add(a, uint64(b)+1984))
	*(*int64)(unsafe.Add(a, uint64(aZ))) = v4
	if 0 <= q {
		goto a
	}
	lj = 0
	if !guarded && uint64(aZ)|(m.MemSize.Load()-uint64(aZ+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aZ)+16)) = lj
	if !guarded && uint64(aZ+24)|(m.MemSize.Load()-uint64(aZ+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aZ+24))) = lj
	goto a
aj:
	c4 = b + 2000
	z = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bX = 24
	n = 255
	if guarded && uint64(int64(uint64(z)>>(uint(bX)%64))&n) >= m.MaxMem || !guarded && uint64(int64(uint64(z)>>(uint(bX)%64))&n)|(m.MemSize.Load()-uint64(int64(uint64(z)>>(uint(bX)%64))&n+int64(_consts[25]))) >= 1<<48 {
		panic(oob{})
	}
	z1 = int32(*(*uint8)(unsafe.Add(a, uint64(int64(uint64(z)>>(uint(bX)%64))&n)+uint64(_consts[26]))))
	bY = 56
	if guarded && uint64(int64(uint64(d)>>(uint(bY)%64))) >= m.MaxMem || !guarded && uint64(int64(uint64(d)>>(uint(bY)%64)))|(m.MemSize.Load()-uint64(int64(uint64(d)>>(uint(bY)%64))+int64(_consts[25]))) >= 1<<48 {
		panic(oob{})
	}
	z2 = int32(*(*int8)(unsafe.Add(a, uint64(int64(uint64(d)>>(uint(bY)%64)))+uint64(_consts[26]))))
	if guarded && uint64(z&n) >= m.MaxMem || !guarded && uint64(z&n)|(m.MemSize.Load()-uint64(z&n+int64(_consts[25]))) >= 1<<48 {
		panic(oob{})
	}
	z3 = int32(*(*int8)(unsafe.Add(a, uint64(z&n)+uint64(_consts[26]))))
	if guarded && uint64(int64(uint64(z)>>(uint(bY)%64))) >= m.MaxMem || !guarded && uint64(int64(uint64(z)>>(uint(bY)%64)))|(m.MemSize.Load()-uint64(int64(uint64(z)>>(uint(bY)%64))+int64(_consts[25]))) >= 1<<48 {
		panic(oob{})
	}
	z4 = int32(*(*int8)(unsafe.Add(a, uint64(int64(uint64(z)>>(uint(bY)%64)))+uint64(_consts[26]))))
	if guarded && uint64(d&n) >= m.MaxMem || !guarded && uint64(d&n)|(m.MemSize.Load()-uint64(d&n+int64(_consts[25]))) >= 1<<48 {
		panic(oob{})
	}
	z5 = int32(*(*int8)(unsafe.Add(a, uint64(d&n)+uint64(_consts[26]))))
	bZ = 16
	if guarded && uint64(int64(uint64(d)>>(uint(bZ)%64))&n) >= m.MaxMem || !guarded && uint64(int64(uint64(d)>>(uint(bZ)%64))&n)|(m.MemSize.Load()-uint64(int64(uint64(d)>>(uint(bZ)%64))&n+int64(_consts[25]))) >= 1<<48 {
		panic(oob{})
	}
	z6 = int32(*(*int8)(unsafe.Add(a, uint64(int64(uint64(d)>>(uint(bZ)%64))&n)+uint64(_consts[26]))))
	b0 = 40
	if guarded && uint64(int64(uint64(z)>>(uint(b0)%64))&n) >= m.MaxMem || !guarded && uint64(int64(uint64(z)>>(uint(b0)%64))&n)|(m.MemSize.Load()-uint64(int64(uint64(z)>>(uint(b0)%64))&n+int64(_consts[25]))) >= 1<<48 {
		panic(oob{})
	}
	z7 = int32(*(*int8)(unsafe.Add(a, uint64(int64(uint64(z)>>(uint(b0)%64))&n)+uint64(_consts[26]))))
	if guarded && uint64(int64(uint64(d)>>(uint(bX)%64))&n) >= m.MaxMem || !guarded && uint64(int64(uint64(d)>>(uint(bX)%64))&n)|(m.MemSize.Load()-uint64(int64(uint64(d)>>(uint(bX)%64))&n+int64(_consts[25]))) >= 1<<48 {
		panic(oob{})
	}
	z8 = int32(*(*int8)(unsafe.Add(a, uint64(int64(uint64(d)>>(uint(bX)%64))&n)+uint64(_consts[26]))))
	b1 = 48
	if guarded && uint64(int64(uint64(z)>>(uint(b1)%64))&n) >= m.MaxMem || !guarded && uint64(int64(uint64(z)>>(uint(b1)%64))&n)|(m.MemSize.Load()-uint64(int64(uint64(z)>>(uint(b1)%64))&n+int64(_consts[25]))) >= 1<<48 {
		panic(oob{})
	}
	z9 = int32(*(*int8)(unsafe.Add(a, uint64(int64(uint64(z)>>(uint(b1)%64))&n)+uint64(_consts[26]))))
	b2 = 8
	if guarded && uint64(int64(uint64(z)>>(uint(b2)%64))&n) >= m.MaxMem || !guarded && uint64(int64(uint64(z)>>(uint(b2)%64))&n)|(m.MemSize.Load()-uint64(int64(uint64(z)>>(uint(b2)%64))&n+int64(_consts[25]))) >= 1<<48 {
		panic(oob{})
	}
	Aa = int32(*(*int8)(unsafe.Add(a, uint64(int64(uint64(z)>>(uint(b2)%64))&n)+uint64(_consts[26]))))
	b3 = 32
	if guarded && uint64(int64(uint64(d)>>(uint(b3)%64))&n) >= m.MaxMem || !guarded && uint64(int64(uint64(d)>>(uint(b3)%64))&n)|(m.MemSize.Load()-uint64(int64(uint64(d)>>(uint(b3)%64))&n+int64(_consts[25]))) >= 1<<48 {
		panic(oob{})
	}
	Ab = int32(*(*int8)(unsafe.Add(a, uint64(int64(uint64(d)>>(uint(b3)%64))&n)+uint64(_consts[26]))))
	if guarded && uint64(int64(uint64(z)>>(uint(bZ)%64))&n) >= m.MaxMem || !guarded && uint64(int64(uint64(z)>>(uint(bZ)%64))&n)|(m.MemSize.Load()-uint64(int64(uint64(z)>>(uint(bZ)%64))&n+int64(_consts[25]))) >= 1<<48 {
		panic(oob{})
	}
	Ac = int32(*(*int8)(unsafe.Add(a, uint64(int64(uint64(z)>>(uint(bZ)%64))&n)+uint64(_consts[26]))))
	if guarded && uint64(int64(uint64(d)>>(uint(b0)%64))&n) >= m.MaxMem || !guarded && uint64(int64(uint64(d)>>(uint(b0)%64))&n)|(m.MemSize.Load()-uint64(int64(uint64(d)>>(uint(b0)%64))&n+int64(_consts[25]))) >= 1<<48 {
		panic(oob{})
	}
	Ad = int32(*(*int8)(unsafe.Add(a, uint64(int64(uint64(d)>>(uint(b0)%64))&n)+uint64(_consts[26]))))
	if guarded && uint64(int64(uint64(d)>>(uint(b1)%64))&n) >= m.MaxMem || !guarded && uint64(int64(uint64(d)>>(uint(b1)%64))&n)|(m.MemSize.Load()-uint64(int64(uint64(d)>>(uint(b1)%64))&n+int64(_consts[25]))) >= 1<<48 {
		panic(oob{})
	}
	Ae = int32(*(*uint8)(unsafe.Add(a, uint64(int64(uint64(d)>>(uint(b1)%64))&n)+uint64(_consts[26]))))
	if guarded && uint64(int64(uint64(d)>>(uint(b2)%64))&n) >= m.MaxMem || !guarded && uint64(int64(uint64(d)>>(uint(b2)%64))&n)|(m.MemSize.Load()-uint64(int64(uint64(d)>>(uint(b2)%64))&n+int64(_consts[25]))) >= 1<<48 {
		panic(oob{})
	}
	Af = int32(*(*uint8)(unsafe.Add(a, uint64(int64(uint64(d)>>(uint(b2)%64))&n)+uint64(_consts[26]))))
	if guarded && uint64(int64(uint64(z)>>(uint(b3)%64))&n) >= m.MaxMem || !guarded && uint64(int64(uint64(z)>>(uint(b3)%64))&n)|(m.MemSize.Load()-uint64(int64(uint64(z)>>(uint(b3)%64))&n+int64(_consts[25]))) >= 1<<48 {
		panic(oob{})
	}
	Ag = int32(*(*uint8)(unsafe.Add(a, uint64(int64(uint64(z)>>(uint(b3)%64))&n)+uint64(_consts[26]))))
	at = 255
	hR = 24
	hS = 16
	hT = 8
	lg = 32
	if !guarded && uint64(c4)|(m.MemSize.Load()-uint64(c4+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c4))) = base.I64_extend_i32_u(z5)&at | (base.I64_extend_i32_u(z4)&at<<(uint(hR)%64) | base.I64_extend_i32_u(Ac)&at<<(uint(hS)%64) | base.I64_extend_i32_u(Ad)&at<<(uint(hT)%64)) | (base.I64_extend_i32_u(Ab)&at|(base.I64_extend_i32_u(z8)&at<<(uint(hR)%64)|base.I64_extend_i32_u(z9)&at<<(uint(hS)%64)|base.I64_extend_i32_u(Aa)&at<<(uint(hT)%64)))<<(uint(lg)%64) ^ f
	if !guarded && uint64(c4)|(m.MemSize.Load()-uint64(c4+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c4)+8)) = base.I64_extend_i32_u(Af<<8|Ag|Ae<<16|z1<<24)<<(uint(lg)%64) | (base.I64_extend_i32_u(z3)&at | (base.I64_extend_i32_u(z2)&at<<(uint(hR)%64) | base.I64_extend_i32_u(z6)&at<<(uint(hS)%64) | base.I64_extend_i32_u(z7)&at<<(uint(hT)%64))) ^ g
	aY = h + base.I64_extend_i32_u(i)&15<<5
	v1 = *(*int64)(unsafe.Add(a, uint64(b)+2008))
	if guarded && uint64(aY) >= m.MaxMem || !guarded && uint64(aY)|(m.MemSize.Load()-uint64(aY+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aY)+8)) = v1
	v2 = *(*int64)(unsafe.Add(a, uint64(b)+2000))
	*(*int64)(unsafe.Add(a, uint64(aY))) = v2
	if 0 <= q {
		goto a
	}
	lh = 0
	if !guarded && uint64(aY)|(m.MemSize.Load()-uint64(aY+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aY)+16)) = lh
	if !guarded && uint64(aY+24)|(m.MemSize.Load()-uint64(aY+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aY+24))) = lh
	goto a
ak:
	c3 = b + 2016
	y = *(*int64)(unsafe.Add(a, uint64(b)+8))
	hQ = m.G0
	bx = 32
	u = hQ - bx
	m.G0 = u
	bQ = 56
	if guarded && uint64(int64(uint64(y)>>(uint(bQ)%64))) >= m.MaxMem || !guarded && uint64(int64(uint64(y)>>(uint(bQ)%64)))|(m.MemSize.Load()-uint64(int64(uint64(y)>>(uint(bQ)%64))+int64(_consts[27]))) >= 1<<48 {
		panic(oob{})
	}
	zL = int32(*(*uint8)(unsafe.Add(a, uint64(int64(uint64(y)>>(uint(bQ)%64)))+uint64(_consts[28]))))
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(u)+11)) = uint8(zL)
	l = 255
	if guarded && uint64(y&l) >= m.MaxMem || !guarded && uint64(y&l)|(m.MemSize.Load()-uint64(y&l+int64(_consts[27]))) >= 1<<48 {
		panic(oob{})
	}
	zM = int32(*(*uint8)(unsafe.Add(a, uint64(y&l)+uint64(_consts[28]))))
	*(*uint8)(unsafe.Add(a, uint64(u)+8)) = uint8(zM)
	if guarded && uint64(int64(uint64(d)>>(uint(bQ)%64))) >= m.MaxMem || !guarded && uint64(int64(uint64(d)>>(uint(bQ)%64)))|(m.MemSize.Load()-uint64(int64(uint64(d)>>(uint(bQ)%64))+int64(_consts[27]))) >= 1<<48 {
		panic(oob{})
	}
	zN = int32(*(*uint8)(unsafe.Add(a, uint64(int64(uint64(d)>>(uint(bQ)%64)))+uint64(_consts[28]))))
	*(*uint8)(unsafe.Add(a, uint64(u)+3)) = uint8(zN)
	if guarded && uint64(d&l) >= m.MaxMem || !guarded && uint64(d&l)|(m.MemSize.Load()-uint64(d&l+int64(_consts[27]))) >= 1<<48 {
		panic(oob{})
	}
	zO = int32(*(*uint8)(unsafe.Add(a, uint64(d&l)+uint64(_consts[28]))))
	*(*uint8)(unsafe.Add(a, uint64(u))) = uint8(zO)
	bR = 24
	if guarded && uint64(int64(uint64(d)>>(uint(bR)%64))&l) >= m.MaxMem || !guarded && uint64(int64(uint64(d)>>(uint(bR)%64))&l)|(m.MemSize.Load()-uint64(int64(uint64(d)>>(uint(bR)%64))&l+int64(_consts[27]))) >= 1<<48 {
		panic(oob{})
	}
	zP = int32(*(*uint8)(unsafe.Add(a, uint64(int64(uint64(d)>>(uint(bR)%64))&l)+uint64(_consts[28]))))
	if !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(u)+15)) = uint8(zP)
	bS = 48
	if guarded && uint64(int64(uint64(d)>>(uint(bS)%64))&l) >= m.MaxMem || !guarded && uint64(int64(uint64(d)>>(uint(bS)%64))&l)|(m.MemSize.Load()-uint64(int64(uint64(d)>>(uint(bS)%64))&l+int64(_consts[27]))) >= 1<<48 {
		panic(oob{})
	}
	zQ = int32(*(*uint8)(unsafe.Add(a, uint64(int64(uint64(d)>>(uint(bS)%64))&l)+uint64(_consts[28]))))
	*(*uint8)(unsafe.Add(a, uint64(u)+14)) = uint8(zQ)
	bT = 8
	if guarded && uint64(int64(uint64(y)>>(uint(bT)%64))&l) >= m.MaxMem || !guarded && uint64(int64(uint64(y)>>(uint(bT)%64))&l)|(m.MemSize.Load()-uint64(int64(uint64(y)>>(uint(bT)%64))&l+int64(_consts[27]))) >= 1<<48 {
		panic(oob{})
	}
	zR = int32(*(*uint8)(unsafe.Add(a, uint64(int64(uint64(y)>>(uint(bT)%64))&l)+uint64(_consts[28]))))
	*(*uint8)(unsafe.Add(a, uint64(u)+13)) = uint8(zR)
	if guarded && uint64(int64(uint64(y)>>(uint(bx)%64))&l) >= m.MaxMem || !guarded && uint64(int64(uint64(y)>>(uint(bx)%64))&l)|(m.MemSize.Load()-uint64(int64(uint64(y)>>(uint(bx)%64))&l+int64(_consts[27]))) >= 1<<48 {
		panic(oob{})
	}
	zS = int32(*(*uint8)(unsafe.Add(a, uint64(int64(uint64(y)>>(uint(bx)%64))&l)+uint64(_consts[28]))))
	*(*uint8)(unsafe.Add(a, uint64(u)+12)) = uint8(zS)
	bU = 16
	if guarded && uint64(int64(uint64(d)>>(uint(bU)%64))&l) >= m.MaxMem || !guarded && uint64(int64(uint64(d)>>(uint(bU)%64))&l)|(m.MemSize.Load()-uint64(int64(uint64(d)>>(uint(bU)%64))&l+int64(_consts[27]))) >= 1<<48 {
		panic(oob{})
	}
	zT = int32(*(*uint8)(unsafe.Add(a, uint64(int64(uint64(d)>>(uint(bU)%64))&l)+uint64(_consts[28]))))
	*(*uint8)(unsafe.Add(a, uint64(u)+10)) = uint8(zT)
	bV = 40
	if guarded && uint64(int64(uint64(d)>>(uint(bV)%64))&l) >= m.MaxMem || !guarded && uint64(int64(uint64(d)>>(uint(bV)%64))&l)|(m.MemSize.Load()-uint64(int64(uint64(d)>>(uint(bV)%64))&l+int64(_consts[27]))) >= 1<<48 {
		panic(oob{})
	}
	zU = int32(*(*uint8)(unsafe.Add(a, uint64(int64(uint64(d)>>(uint(bV)%64))&l)+uint64(_consts[28]))))
	*(*uint8)(unsafe.Add(a, uint64(u)+9)) = uint8(zU)
	if guarded && uint64(int64(uint64(y)>>(uint(bR)%64))&l) >= m.MaxMem || !guarded && uint64(int64(uint64(y)>>(uint(bR)%64))&l)|(m.MemSize.Load()-uint64(int64(uint64(y)>>(uint(bR)%64))&l+int64(_consts[27]))) >= 1<<48 {
		panic(oob{})
	}
	zV = int32(*(*uint8)(unsafe.Add(a, uint64(int64(uint64(y)>>(uint(bR)%64))&l)+uint64(_consts[28]))))
	*(*uint8)(unsafe.Add(a, uint64(u)+7)) = uint8(zV)
	if guarded && uint64(int64(uint64(y)>>(uint(bS)%64))&l) >= m.MaxMem || !guarded && uint64(int64(uint64(y)>>(uint(bS)%64))&l)|(m.MemSize.Load()-uint64(int64(uint64(y)>>(uint(bS)%64))&l+int64(_consts[27]))) >= 1<<48 {
		panic(oob{})
	}
	zW = int32(*(*uint8)(unsafe.Add(a, uint64(int64(uint64(y)>>(uint(bS)%64))&l)+uint64(_consts[28]))))
	*(*uint8)(unsafe.Add(a, uint64(u)+6)) = uint8(zW)
	if guarded && uint64(int64(uint64(d)>>(uint(bT)%64))&l) >= m.MaxMem || !guarded && uint64(int64(uint64(d)>>(uint(bT)%64))&l)|(m.MemSize.Load()-uint64(int64(uint64(d)>>(uint(bT)%64))&l+int64(_consts[27]))) >= 1<<48 {
		panic(oob{})
	}
	zX = int32(*(*uint8)(unsafe.Add(a, uint64(int64(uint64(d)>>(uint(bT)%64))&l)+uint64(_consts[28]))))
	*(*uint8)(unsafe.Add(a, uint64(u)+5)) = uint8(zX)
	if guarded && uint64(int64(uint64(d)>>(uint(bx)%64))&l) >= m.MaxMem || !guarded && uint64(int64(uint64(d)>>(uint(bx)%64))&l)|(m.MemSize.Load()-uint64(int64(uint64(d)>>(uint(bx)%64))&l+int64(_consts[27]))) >= 1<<48 {
		panic(oob{})
	}
	zY = int32(*(*uint8)(unsafe.Add(a, uint64(int64(uint64(d)>>(uint(bx)%64))&l)+uint64(_consts[28]))))
	*(*uint8)(unsafe.Add(a, uint64(u)+4)) = uint8(zY)
	if guarded && uint64(int64(uint64(y)>>(uint(bU)%64))&l) >= m.MaxMem || !guarded && uint64(int64(uint64(y)>>(uint(bU)%64))&l)|(m.MemSize.Load()-uint64(int64(uint64(y)>>(uint(bU)%64))&l+int64(_consts[27]))) >= 1<<48 {
		panic(oob{})
	}
	zZ = int32(*(*uint8)(unsafe.Add(a, uint64(int64(uint64(y)>>(uint(bU)%64))&l)+uint64(_consts[28]))))
	*(*uint8)(unsafe.Add(a, uint64(u)+2)) = uint8(zZ)
	if guarded && uint64(int64(uint64(y)>>(uint(bV)%64))&l) >= m.MaxMem || !guarded && uint64(int64(uint64(y)>>(uint(bV)%64))&l)|(m.MemSize.Load()-uint64(int64(uint64(y)>>(uint(bV)%64))&l+int64(_consts[27]))) >= 1<<48 {
		panic(oob{})
	}
	z0 = int32(*(*uint8)(unsafe.Add(a, uint64(int64(uint64(y)>>(uint(bV)%64))&l)+uint64(_consts[28]))))
	*(*uint8)(unsafe.Add(a, uint64(u)+1)) = uint8(z0)
	if guarded {
		if uint64(hQ)+uint64(_consts[29]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(hQ)+uint64(_consts[2]) >= m.MaxMem {
			panic(oob{})
		}
	}
	bW = 0
bz:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fI = 16
	if !guarded && uint64(bW+u)|(m.MemSize.Load()-uint64(bW+u+4)) >= 1<<48 {
		panic(oob{})
	}
	ce = *(*int32)(unsafe.Add(a, uint64(bW+u)))
	o2 = 24
	iK = int32(uint32(ce) >> (uint(o2) % 32))
	o3 = iK ^ ce
	o4 = 16
	eX = int32(uint32(ce) >> (uint(o4) % 32))
	aS = 1
	o5 = eX << (uint(aS) % 32)
	a2 = 7
	aT = 27
	iL = o5 ^ int32(uint32(base.I32_extend8_s(eX))>>(uint(a2)%32))&aT
	o6 = 8
	eY = int32(uint32(ce) >> (uint(o6) % 32))
	o7 = eY << (uint(aS) % 32)
	iM = int32(uint32(base.I32_extend8_s(eY))>>(uint(a2)%32))&aT ^ o7
	o8 = iK << (uint(aS) % 32)
	iN = o8 ^ ce>>31&aT
	o9 = iN << (uint(aS) % 32)
	iO = o9 ^ int32(uint32(base.I32_extend8_s(o8))>>(uint(a2)%32))&aT
	pa = iM << (uint(aS) % 32)
	iP = pa ^ int32(uint32(base.I32_extend8_s(o7))>>(uint(a2)%32))&aT
	gr = int32(uint32(base.I32_extend8_s(o9))>>(uint(a2)%32))&aT ^ iO<<(uint(aS)%32)
	pb = ce << (uint(aS) % 32)
	iQ = pb ^ int32(uint32(base.I32_extend8_s(ce))>>(uint(a2)%32))&aT
	pc = iQ << (uint(aS) % 32)
	iR = pc ^ int32(uint32(base.I32_extend8_s(pb))>>(uint(a2)%32))&aT
	gs = iR<<(uint(aS)%32) ^ int32(uint32(base.I32_extend8_s(pc))>>(uint(a2)%32))&aT
	pd = iL << (uint(aS) % 32)
	iS = pd ^ int32(uint32(base.I32_extend8_s(o5))>>(uint(a2)%32))&aT
	gt = iS<<(uint(aS)%32) ^ int32(uint32(base.I32_extend8_s(pd))>>(uint(a2)%32))&aT
	gu = int32(uint32(base.I32_extend8_s(pa))>>(uint(a2)%32))&aT ^ iP<<(uint(aS)%32)
	iT = 255
	if !guarded && uint64(u+fI+bW)|(m.MemSize.Load()-uint64(u+fI+bW+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(u+fI+bW))) = (o3^eX^iL^iM^iO^iP^gr^gs^gt^gu)&iT<<(uint(o6)%32) | (eX^iK^eY^iQ^iM^iR^iS^gr^gs^gt^gu)&iT | (eY^o3^iN^iL^iR^iS^gr^gs^gt^gu)&iT<<(uint(o4)%32) | (ce^eX^eY^iN^iQ^iO^iP^gr^gs^gt^gu)<<(uint(o2)%32)
	le = bW + 4
	if le != fI {
		bW = le
		goto bz
	}
	if !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+24)) >= 1<<48 {
		panic(oob{})
	}
	vX = *(*int64)(unsafe.Add(a, uint64(u)+16))
	if !guarded && uint64(c3)|(m.MemSize.Load()-uint64(c3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c3))) = vX ^ f
	if !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+32)) >= 1<<48 {
		panic(oob{})
	}
	vY = *(*int64)(unsafe.Add(a, uint64(u)+24))
	if !guarded && uint64(c3)|(m.MemSize.Load()-uint64(c3+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c3)+8)) = vY ^ g
	m.G0 = u + 32
	aX = h + base.I64_extend_i32_u(i)&15<<5
	vZ = *(*int64)(unsafe.Add(a, uint64(b)+2024))
	if guarded && uint64(aX) >= m.MaxMem || !guarded && uint64(aX)|(m.MemSize.Load()-uint64(aX+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aX)+8)) = vZ
	v0 = *(*int64)(unsafe.Add(a, uint64(b)+2016))
	*(*int64)(unsafe.Add(a, uint64(aX))) = v0
	if 0 <= q {
		goto a
	}
	lf = 0
	if !guarded && uint64(aX)|(m.MemSize.Load()-uint64(aX+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aX)+16)) = lf
	if !guarded && uint64(aX+24)|(m.MemSize.Load()-uint64(aX+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aX+24))) = lf
	goto a
al:
	c2 = b + 2032
	x = *(*int64)(unsafe.Add(a, uint64(b)+8))
	vQ = m.G0
	bw = 32
	B = vQ - bw
	m.G0 = B
	bK = 56
	if guarded && uint64(int64(uint64(x)>>(uint(bK)%64))) >= m.MaxMem || !guarded && uint64(int64(uint64(x)>>(uint(bK)%64)))|(m.MemSize.Load()-uint64(int64(uint64(x)>>(uint(bK)%64))+int64(_consts[27]))) >= 1<<48 {
		panic(oob{})
	}
	zv = int32(*(*uint8)(unsafe.Add(a, uint64(int64(uint64(x)>>(uint(bK)%64)))+uint64(_consts[28]))))
	if guarded && uint64(B) >= m.MaxMem || !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(B)+11)) = uint8(zv)
	k = 255
	if guarded && uint64(x&k) >= m.MaxMem || !guarded && uint64(x&k)|(m.MemSize.Load()-uint64(x&k+int64(_consts[27]))) >= 1<<48 {
		panic(oob{})
	}
	zw = int32(*(*uint8)(unsafe.Add(a, uint64(x&k)+uint64(_consts[28]))))
	*(*uint8)(unsafe.Add(a, uint64(B)+8)) = uint8(zw)
	if guarded && uint64(int64(uint64(d)>>(uint(bK)%64))) >= m.MaxMem || !guarded && uint64(int64(uint64(d)>>(uint(bK)%64)))|(m.MemSize.Load()-uint64(int64(uint64(d)>>(uint(bK)%64))+int64(_consts[27]))) >= 1<<48 {
		panic(oob{})
	}
	zx = int32(*(*uint8)(unsafe.Add(a, uint64(int64(uint64(d)>>(uint(bK)%64)))+uint64(_consts[28]))))
	*(*uint8)(unsafe.Add(a, uint64(B)+3)) = uint8(zx)
	if guarded && uint64(d&k) >= m.MaxMem || !guarded && uint64(d&k)|(m.MemSize.Load()-uint64(d&k+int64(_consts[27]))) >= 1<<48 {
		panic(oob{})
	}
	zy = int32(*(*uint8)(unsafe.Add(a, uint64(d&k)+uint64(_consts[28]))))
	*(*uint8)(unsafe.Add(a, uint64(B))) = uint8(zy)
	bL = 24
	if guarded && uint64(int64(uint64(d)>>(uint(bL)%64))&k) >= m.MaxMem || !guarded && uint64(int64(uint64(d)>>(uint(bL)%64))&k)|(m.MemSize.Load()-uint64(int64(uint64(d)>>(uint(bL)%64))&k+int64(_consts[27]))) >= 1<<48 {
		panic(oob{})
	}
	zz = int32(*(*uint8)(unsafe.Add(a, uint64(int64(uint64(d)>>(uint(bL)%64))&k)+uint64(_consts[28]))))
	if !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(B)+15)) = uint8(zz)
	bM = 48
	if guarded && uint64(int64(uint64(d)>>(uint(bM)%64))&k) >= m.MaxMem || !guarded && uint64(int64(uint64(d)>>(uint(bM)%64))&k)|(m.MemSize.Load()-uint64(int64(uint64(d)>>(uint(bM)%64))&k+int64(_consts[27]))) >= 1<<48 {
		panic(oob{})
	}
	zA = int32(*(*uint8)(unsafe.Add(a, uint64(int64(uint64(d)>>(uint(bM)%64))&k)+uint64(_consts[28]))))
	*(*uint8)(unsafe.Add(a, uint64(B)+14)) = uint8(zA)
	bN = 8
	if guarded && uint64(int64(uint64(x)>>(uint(bN)%64))&k) >= m.MaxMem || !guarded && uint64(int64(uint64(x)>>(uint(bN)%64))&k)|(m.MemSize.Load()-uint64(int64(uint64(x)>>(uint(bN)%64))&k+int64(_consts[27]))) >= 1<<48 {
		panic(oob{})
	}
	zB = int32(*(*uint8)(unsafe.Add(a, uint64(int64(uint64(x)>>(uint(bN)%64))&k)+uint64(_consts[28]))))
	*(*uint8)(unsafe.Add(a, uint64(B)+13)) = uint8(zB)
	if guarded && uint64(int64(uint64(x)>>(uint(bw)%64))&k) >= m.MaxMem || !guarded && uint64(int64(uint64(x)>>(uint(bw)%64))&k)|(m.MemSize.Load()-uint64(int64(uint64(x)>>(uint(bw)%64))&k+int64(_consts[27]))) >= 1<<48 {
		panic(oob{})
	}
	zC = int32(*(*uint8)(unsafe.Add(a, uint64(int64(uint64(x)>>(uint(bw)%64))&k)+uint64(_consts[28]))))
	*(*uint8)(unsafe.Add(a, uint64(B)+12)) = uint8(zC)
	bO = 16
	if guarded && uint64(int64(uint64(d)>>(uint(bO)%64))&k) >= m.MaxMem || !guarded && uint64(int64(uint64(d)>>(uint(bO)%64))&k)|(m.MemSize.Load()-uint64(int64(uint64(d)>>(uint(bO)%64))&k+int64(_consts[27]))) >= 1<<48 {
		panic(oob{})
	}
	zD = int32(*(*uint8)(unsafe.Add(a, uint64(int64(uint64(d)>>(uint(bO)%64))&k)+uint64(_consts[28]))))
	*(*uint8)(unsafe.Add(a, uint64(B)+10)) = uint8(zD)
	bP = 40
	if guarded && uint64(int64(uint64(d)>>(uint(bP)%64))&k) >= m.MaxMem || !guarded && uint64(int64(uint64(d)>>(uint(bP)%64))&k)|(m.MemSize.Load()-uint64(int64(uint64(d)>>(uint(bP)%64))&k+int64(_consts[27]))) >= 1<<48 {
		panic(oob{})
	}
	zE = int32(*(*uint8)(unsafe.Add(a, uint64(int64(uint64(d)>>(uint(bP)%64))&k)+uint64(_consts[28]))))
	*(*uint8)(unsafe.Add(a, uint64(B)+9)) = uint8(zE)
	if guarded && uint64(int64(uint64(x)>>(uint(bL)%64))&k) >= m.MaxMem || !guarded && uint64(int64(uint64(x)>>(uint(bL)%64))&k)|(m.MemSize.Load()-uint64(int64(uint64(x)>>(uint(bL)%64))&k+int64(_consts[27]))) >= 1<<48 {
		panic(oob{})
	}
	zF = int32(*(*uint8)(unsafe.Add(a, uint64(int64(uint64(x)>>(uint(bL)%64))&k)+uint64(_consts[28]))))
	*(*uint8)(unsafe.Add(a, uint64(B)+7)) = uint8(zF)
	if guarded && uint64(int64(uint64(x)>>(uint(bM)%64))&k) >= m.MaxMem || !guarded && uint64(int64(uint64(x)>>(uint(bM)%64))&k)|(m.MemSize.Load()-uint64(int64(uint64(x)>>(uint(bM)%64))&k+int64(_consts[27]))) >= 1<<48 {
		panic(oob{})
	}
	zG = int32(*(*uint8)(unsafe.Add(a, uint64(int64(uint64(x)>>(uint(bM)%64))&k)+uint64(_consts[28]))))
	*(*uint8)(unsafe.Add(a, uint64(B)+6)) = uint8(zG)
	if guarded && uint64(int64(uint64(d)>>(uint(bN)%64))&k) >= m.MaxMem || !guarded && uint64(int64(uint64(d)>>(uint(bN)%64))&k)|(m.MemSize.Load()-uint64(int64(uint64(d)>>(uint(bN)%64))&k+int64(_consts[27]))) >= 1<<48 {
		panic(oob{})
	}
	zH = int32(*(*uint8)(unsafe.Add(a, uint64(int64(uint64(d)>>(uint(bN)%64))&k)+uint64(_consts[28]))))
	*(*uint8)(unsafe.Add(a, uint64(B)+5)) = uint8(zH)
	if guarded && uint64(int64(uint64(d)>>(uint(bw)%64))&k) >= m.MaxMem || !guarded && uint64(int64(uint64(d)>>(uint(bw)%64))&k)|(m.MemSize.Load()-uint64(int64(uint64(d)>>(uint(bw)%64))&k+int64(_consts[27]))) >= 1<<48 {
		panic(oob{})
	}
	zI = int32(*(*uint8)(unsafe.Add(a, uint64(int64(uint64(d)>>(uint(bw)%64))&k)+uint64(_consts[28]))))
	*(*uint8)(unsafe.Add(a, uint64(B)+4)) = uint8(zI)
	if guarded && uint64(int64(uint64(x)>>(uint(bO)%64))&k) >= m.MaxMem || !guarded && uint64(int64(uint64(x)>>(uint(bO)%64))&k)|(m.MemSize.Load()-uint64(int64(uint64(x)>>(uint(bO)%64))&k+int64(_consts[27]))) >= 1<<48 {
		panic(oob{})
	}
	zJ = int32(*(*uint8)(unsafe.Add(a, uint64(int64(uint64(x)>>(uint(bO)%64))&k)+uint64(_consts[28]))))
	*(*uint8)(unsafe.Add(a, uint64(B)+2)) = uint8(zJ)
	if guarded && uint64(int64(uint64(x)>>(uint(bP)%64))&k) >= m.MaxMem || !guarded && uint64(int64(uint64(x)>>(uint(bP)%64))&k)|(m.MemSize.Load()-uint64(int64(uint64(x)>>(uint(bP)%64))&k+int64(_consts[27]))) >= 1<<48 {
		panic(oob{})
	}
	zK = int32(*(*uint8)(unsafe.Add(a, uint64(int64(uint64(x)>>(uint(bP)%64))&k)+uint64(_consts[28]))))
	*(*uint8)(unsafe.Add(a, uint64(B)+1)) = uint8(zK)
	vR = *(*int64)(unsafe.Add(a, uint64(B+8)))
	if !guarded && uint64(B+24)|(m.MemSize.Load()-uint64(B+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(B+24))) = vR
	vS = *(*int64)(unsafe.Add(a, uint64(B)))
	*(*int64)(unsafe.Add(a, uint64(B)+16)) = vS
	vT = *(*int64)(unsafe.Add(a, uint64(B)+16))
	if !guarded && uint64(c2)|(m.MemSize.Load()-uint64(c2+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c2))) = vT ^ f
	vU = *(*int64)(unsafe.Add(a, uint64(B)+24))
	if !guarded && uint64(c2)|(m.MemSize.Load()-uint64(c2+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c2)+8)) = vU ^ g
	m.G0 = B + 32
	aW = h + base.I64_extend_i32_u(i)&15<<5
	vV = *(*int64)(unsafe.Add(a, uint64(b)+2040))
	if guarded && uint64(aW) >= m.MaxMem || !guarded && uint64(aW)|(m.MemSize.Load()-uint64(aW+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aW)+8)) = vV
	vW = *(*int64)(unsafe.Add(a, uint64(b)+2032))
	*(*int64)(unsafe.Add(a, uint64(aW))) = vW
	if 0 <= q {
		goto a
	}
	ld = 0
	if !guarded && uint64(aW)|(m.MemSize.Load()-uint64(aW+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aW)+16)) = ld
	if !guarded && uint64(aW+24)|(m.MemSize.Load()-uint64(aW+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aW+24))) = ld
	goto a
am:
	c1 = b + 2048
	hP = m.G0
	E = hP - 32
	m.G0 = E
	if guarded && uint64(E) >= m.MaxMem || !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(E)+8)) = g
	*(*int64)(unsafe.Add(a, uint64(E))) = f
	if guarded {
		if uint64(hP)+uint64(_consts[29]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(hP)+uint64(_consts[2]) >= m.MaxMem {
			panic(oob{})
		}
	}
	bJ = 0
bA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fH = 16
	if !guarded && uint64(bJ+E)|(m.MemSize.Load()-uint64(bJ+E+4)) >= 1<<48 {
		panic(oob{})
	}
	cd = *(*int32)(unsafe.Add(a, uint64(bJ+E)))
	oQ = 24
	iA = int32(uint32(cd) >> (uint(oQ) % 32))
	oR = iA ^ cd
	oS = 16
	eV = int32(uint32(cd) >> (uint(oS) % 32))
	aQ = 1
	oT = eV << (uint(aQ) % 32)
	a1 = 7
	aR = 27
	iB = oT ^ int32(uint32(base.I32_extend8_s(eV))>>(uint(a1)%32))&aR
	oU = 8
	eW = int32(uint32(cd) >> (uint(oU) % 32))
	oV = eW << (uint(aQ) % 32)
	iC = int32(uint32(base.I32_extend8_s(eW))>>(uint(a1)%32))&aR ^ oV
	oW = iA << (uint(aQ) % 32)
	iD = oW ^ cd>>31&aR
	oX = iD << (uint(aQ) % 32)
	iE = oX ^ int32(uint32(base.I32_extend8_s(oW))>>(uint(a1)%32))&aR
	oY = iC << (uint(aQ) % 32)
	iF = oY ^ int32(uint32(base.I32_extend8_s(oV))>>(uint(a1)%32))&aR
	gm = int32(uint32(base.I32_extend8_s(oX))>>(uint(a1)%32))&aR ^ iE<<(uint(aQ)%32)
	oZ = cd << (uint(aQ) % 32)
	iG = oZ ^ int32(uint32(base.I32_extend8_s(cd))>>(uint(a1)%32))&aR
	o0 = iG << (uint(aQ) % 32)
	iH = o0 ^ int32(uint32(base.I32_extend8_s(oZ))>>(uint(a1)%32))&aR
	gn = iH<<(uint(aQ)%32) ^ int32(uint32(base.I32_extend8_s(o0))>>(uint(a1)%32))&aR
	o1 = iB << (uint(aQ) % 32)
	iI = o1 ^ int32(uint32(base.I32_extend8_s(oT))>>(uint(a1)%32))&aR
	gp = iI<<(uint(aQ)%32) ^ int32(uint32(base.I32_extend8_s(o1))>>(uint(a1)%32))&aR
	gq = int32(uint32(base.I32_extend8_s(oY))>>(uint(a1)%32))&aR ^ iF<<(uint(aQ)%32)
	iJ = 255
	if !guarded && uint64(E+fH+bJ)|(m.MemSize.Load()-uint64(E+fH+bJ+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(E+fH+bJ))) = (oR^eV^iB^iC^iE^iF^gm^gn^gp^gq)&iJ<<(uint(oU)%32) | (eV^iA^eW^iG^iC^iH^iI^gm^gn^gp^gq)&iJ | (eW^oR^iD^iB^iH^iI^gm^gn^gp^gq)&iJ<<(uint(oS)%32) | (cd^eV^eW^iD^iG^iE^iF^gm^gn^gp^gq)<<(uint(oQ)%32)
	lb = bJ + 4
	if lb != fH {
		bJ = lb
		goto bA
	}
	if !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+24)) >= 1<<48 {
		panic(oob{})
	}
	vM = *(*int64)(unsafe.Add(a, uint64(E)+16))
	if !guarded && uint64(c1)|(m.MemSize.Load()-uint64(c1+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c1))) = vM
	if !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+32)) >= 1<<48 {
		panic(oob{})
	}
	vN = *(*int64)(unsafe.Add(a, uint64(E)+24))
	if !guarded && uint64(c1)|(m.MemSize.Load()-uint64(c1+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c1)+8)) = vN
	m.G0 = E + 32
	aV = h + base.I64_extend_i32_u(i)&15<<5
	vO = *(*int64)(unsafe.Add(a, uint64(b)+2056))
	if guarded && uint64(aV) >= m.MaxMem || !guarded && uint64(aV)|(m.MemSize.Load()-uint64(aV+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aV)+8)) = vO
	vP = *(*int64)(unsafe.Add(a, uint64(b)+2048))
	*(*int64)(unsafe.Add(a, uint64(aV))) = vP
	if 0 <= q {
		goto a
	}
	lc = 0
	if !guarded && uint64(aV)|(m.MemSize.Load()-uint64(aV+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aV)+16)) = lc
	if !guarded && uint64(aV+24)|(m.MemSize.Load()-uint64(aV+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aV+24))) = lc
	goto a
aq:
	k6 = 0
	hN = k6
	hO = k6
bB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	vA = *(*int64)(unsafe.Add(a, uint64(v)))
	if !guarded && uint64(b+2120)|(m.MemSize.Load()-uint64(b+2120+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+2120))) = vA
	vB = *(*int64)(unsafe.Add(a, uint64(e+16)))
	if !guarded && uint64(b+2128)|(m.MemSize.Load()-uint64(b+2128+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+2128))) = vB
	nv = 24
	vC = *(*int64)(unsafe.Add(a, uint64(e+nv)))
	if !guarded && uint64(b+2136)|(m.MemSize.Load()-uint64(b+2136+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+2136))) = vC
	vD = *(*int64)(unsafe.Add(a, uint64(t)))
	if !guarded && uint64(b+2160)|(m.MemSize.Load()-uint64(b+2160+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+2160))) = vD
	vE = *(*int64)(unsafe.Add(a, uint64(p+nv)))
	if !guarded && uint64(b+2168)|(m.MemSize.Load()-uint64(b+2168+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+2168))) = vE
	*(*int64)(unsafe.Add(a, uint64(b)+2112)) = d
	*(*int64)(unsafe.Add(a, uint64(b)+2152)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+2144)) = f
	bv = hN << 2 & -8
	es = bv + (b - -64)
	if guarded && uint64(b+2144+bv) >= m.MaxMem || !guarded && uint64(b+2144+bv)|(m.MemSize.Load()-uint64(b+2144+bv+8)) >= 1<<48 {
		panic(oob{})
	}
	vF = *(*int64)(unsafe.Add(a, uint64(b+2144+bv)))
	k7 = 32
	fG = hO & k7
	if guarded && uint64(b+2112+bv) >= m.MaxMem || !guarded && uint64(b+2112+bv)|(m.MemSize.Load()-uint64(b+2112+bv+8)) >= 1<<48 {
		panic(oob{})
	}
	vG = *(*int64)(unsafe.Add(a, uint64(b+2112+bv)))
	k8 = 4294967295
	if guarded && uint64(es) >= m.MaxMem || !guarded && uint64(es)|(m.MemSize.Load()-uint64(es+8)) >= 1<<48 {
		panic(oob{})
	}
	vH = *(*int64)(unsafe.Add(a, uint64(es)))
	*(*int64)(unsafe.Add(a, uint64(es))) = int64(uint64(vF)>>(uint(fG)%64))*int64(uint64(vG)>>(uint(fG)%64))&k8<<(uint(fG)%64) | vH&(k8<<(uint(fG)%64)^-1)
	k9 = hN + 1
	if Q != k9 {
		hN = k9
		hO = hO + k7
		goto bB
	}
	as = h + base.I64_extend_i32_u(i)&15<<5
	vI = *(*int64)(unsafe.Add(a, uint64(b)+72))
	if guarded && uint64(as) >= m.MaxMem || !guarded && uint64(as)|(m.MemSize.Load()-uint64(as+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(as)+8)) = vI
	vJ = *(*int64)(unsafe.Add(a, uint64(b)+64))
	*(*int64)(unsafe.Add(a, uint64(as))) = vJ
	if 0 <= q {
		goto a
	}
	c0 = as + 16
	if j == 0 {
		goto bC
	}
	vK = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(c0)|(m.MemSize.Load()-uint64(c0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c0))) = vK
	vL = *(*int64)(unsafe.Add(a, uint64(b+88)))
	if !guarded && uint64(as+24)|(m.MemSize.Load()-uint64(as+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(as+24))) = vL
	goto a
Z:
	k1 = 16
	if uint64(k1) <= uint64(s) {
		goto bD
	}
	k2 = s
bE:
	ix = base.I32_wrap_i64(k2) & 15
	zu = base.B2i32(15 < uint64(s))
	if 15 < uint64(s) {
		goto bF
	}
	oN = ix
bG:
	k3 = 0
	hK = k3
	hL = k3
bH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	vs = *(*int64)(unsafe.Add(a, uint64(t)))
	if !guarded && uint64(b+2384)|(m.MemSize.Load()-uint64(b+2384+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+2384))) = vs
	vt = *(*int64)(unsafe.Add(a, uint64(p+24)))
	if !guarded && uint64(b+2392)|(m.MemSize.Load()-uint64(b+2392+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+2392))) = vt
	*(*int64)(unsafe.Add(a, uint64(b)+2376)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+2368)) = f
	eq = int64(uint64(hL)>>2) << 3
	if guarded && uint64(eq+(b+2368)) >= m.MaxMem || !guarded && uint64(eq+(b+2368))|(m.MemSize.Load()-uint64(eq+(b+2368)+8)) >= 1<<48 {
		panic(oob{})
	}
	vu = *(*int64)(unsafe.Add(a, uint64(eq+(b+2368))))
	hM = hK & 48
	iy = base.I32_wrap_i64(int64(uint64(vu) >> (uint(hM) % 64)))
	er = b - -64 + eq
	if guarded && uint64(er) >= m.MaxMem || !guarded && uint64(er)|(m.MemSize.Load()-uint64(er+8)) >= 1<<48 {
		panic(oob{})
	}
	vv = *(*int64)(unsafe.Add(a, uint64(er)))
	switch eU - 36 {
	case 0:
		goto bI
	case 1:
		goto bJ
	default:
	}
	if 15 < uint64(s) {
		goto bK
	}
	oP = iy << (uint(ix) % 32)
bL:
	iz = oP
h:
	*(*int64)(unsafe.Add(a, uint64(er))) = vv&(int64(65535)<<(uint(hM)%64)^-1) | base.I64_extend_i32_u(iz)&65535<<(uint(hM)%64)
	k4 = hL + 1
	if int64(uint64(D)>>1) != k4 {
		hK = hK + 16
		hL = k4
		goto bH
	}
	ar = h + base.I64_extend_i32_u(i)&15<<5
	vw = *(*int64)(unsafe.Add(a, uint64(b)+72))
	if guarded && uint64(ar) >= m.MaxMem || !guarded && uint64(ar)|(m.MemSize.Load()-uint64(ar+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ar)+8)) = vw
	vx = *(*int64)(unsafe.Add(a, uint64(b)+64))
	*(*int64)(unsafe.Add(a, uint64(ar))) = vx
	if 0 <= q {
		goto a
	}
	cZ = ar + 16
	if j == 0 {
		goto bM
	}
	vy = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(cZ)|(m.MemSize.Load()-uint64(cZ+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cZ))) = vy
	vz = *(*int64)(unsafe.Add(a, uint64(b+88)))
	if !guarded && uint64(ar+24)|(m.MemSize.Load()-uint64(ar+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ar+24))) = vz
	goto a
aa:
	kW = 32
	if uint64(kW) <= uint64(s) {
		goto bN
	}
	kX = s
bO:
	iu = base.I32_wrap_i64(kX) & 31
	zt = base.B2i32(31 < uint64(s))
	if 31 < uint64(s) {
		goto bP
	}
	oK = iu
bQ:
	kY = 0
	hH = kY
	hI = kY
bR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	vk = *(*int64)(unsafe.Add(a, uint64(t)))
	if !guarded && uint64(b+2416)|(m.MemSize.Load()-uint64(b+2416+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+2416))) = vk
	vl = *(*int64)(unsafe.Add(a, uint64(p+24)))
	if !guarded && uint64(b+2424)|(m.MemSize.Load()-uint64(b+2424+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+2424))) = vl
	*(*int64)(unsafe.Add(a, uint64(b)+2408)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+2400)) = f
	eo = int64(uint64(hI)>>1) << 3
	if guarded && uint64(eo+(b+2400)) >= m.MaxMem || !guarded && uint64(eo+(b+2400))|(m.MemSize.Load()-uint64(eo+(b+2400)+8)) >= 1<<48 {
		panic(oob{})
	}
	vm = *(*int64)(unsafe.Add(a, uint64(eo+(b+2400))))
	hJ = hH & 32
	iv = base.I32_wrap_i64(int64(uint64(vm) >> (uint(hJ) % 64)))
	ep = b - -64 + eo
	if guarded && uint64(ep) >= m.MaxMem || !guarded && uint64(ep)|(m.MemSize.Load()-uint64(ep+8)) >= 1<<48 {
		panic(oob{})
	}
	vn = *(*int64)(unsafe.Add(a, uint64(ep)))
	switch eU - 39 {
	case 0:
		goto bS
	case 1:
		goto bT
	default:
	}
	if 31 < uint64(s) {
		goto bU
	}
	oM = iv << (uint(iu) % 32)
bV:
	iw = oM
i:
	*(*int64)(unsafe.Add(a, uint64(ep))) = vn&(int64(4294967295)<<(uint(hJ)%64)^-1) | base.I64_extend_i32_u(iw)<<(uint(hJ)%64)
	kZ = hI + 1
	if Q != kZ {
		hH = hH + 32
		hI = kZ
		goto bR
	}
	aq = h + base.I64_extend_i32_u(i)&15<<5
	vo = *(*int64)(unsafe.Add(a, uint64(b)+72))
	if guarded && uint64(aq) >= m.MaxMem || !guarded && uint64(aq)|(m.MemSize.Load()-uint64(aq+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aq)+8)) = vo
	vp = *(*int64)(unsafe.Add(a, uint64(b)+64))
	*(*int64)(unsafe.Add(a, uint64(aq))) = vp
	if 0 <= q {
		goto a
	}
	cY = aq + 16
	if j == 0 {
		goto bW
	}
	vq = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(cY)|(m.MemSize.Load()-uint64(cY+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cY))) = vq
	vr = *(*int64)(unsafe.Add(a, uint64(b+88)))
	if !guarded && uint64(aq+24)|(m.MemSize.Load()-uint64(aq+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aq+24))) = vr
	goto a
ab:
	kQ = 63
	if uint64(kQ) <= uint64(s) {
		goto bX
	}
	en = s
bY:
	if guarded {
		if uint64(C)+uint64(_consts[24]) >= m.MaxMem {
			panic(oob{})
		}
	}
	aU = 0
	kR = R
bZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cW = b - -64 + aU
	zs = base.B2i32(63 < uint64(s))
	if 63 < uint64(s) {
		hF = 0
		goto j
	}
	if guarded && uint64(b+32+aU) >= m.MaxMem || !guarded && uint64(b+32+aU)|(m.MemSize.Load()-uint64(b+32+aU+8)) >= 1<<48 {
		panic(oob{})
	}
	kS = *(*int64)(unsafe.Add(a, uint64(b+32+aU)))
	if eU == 42 {
		hF = int64(uint64(kS) >> (uint(en) % 64))
		goto j
	}
	hF = kS << (uint(en) % 64)
j:
	if !guarded && uint64(cW)|(m.MemSize.Load()-uint64(cW+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cW))) = hF
	if 63 < uint64(s) {
		hG = 0
		goto k
	}
	if guarded && uint64(aU+b+40) >= m.MaxMem || !guarded && uint64(aU+b+40)|(m.MemSize.Load()-uint64(aU+b+40+8)) >= 1<<48 {
		panic(oob{})
	}
	kT = *(*int64)(unsafe.Add(a, uint64(aU+b+40)))
	if base.B2i32(eU == 42) == 0 {
		hG = kT << (uint(en) % 64)
		goto k
	}
	hG = int64(uint64(kT) >> (uint(en) % 64))
k:
	if !guarded && uint64(cW+8)|(m.MemSize.Load()-uint64(cW+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cW+8))) = hG
	kU = kR - 2
	if kU != 0 {
		aU = aU + 16
		kR = kU
		goto bZ
	}
	ap = h + base.I64_extend_i32_u(i)&15<<5
	vg = *(*int64)(unsafe.Add(a, uint64(b)+72))
	if guarded && uint64(ap) >= m.MaxMem || !guarded && uint64(ap)|(m.MemSize.Load()-uint64(ap+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ap)+8)) = vg
	vh = *(*int64)(unsafe.Add(a, uint64(b)+64))
	*(*int64)(unsafe.Add(a, uint64(ap))) = vh
	if 0 <= q {
		goto a
	}
	cX = ap + 16
	if j == 0 {
		goto b0
	}
	vi = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(cX)|(m.MemSize.Load()-uint64(cX+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cX))) = vi
	vj = *(*int64)(unsafe.Add(a, uint64(b+88)))
	if !guarded && uint64(ap+24)|(m.MemSize.Load()-uint64(ap+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ap+24))) = vj
	goto a
X:
	fE = b + 1832
	fF = b + 1808
	kF = 0
	hz = kF
	cf = kF
b1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	uV = *(*int64)(unsafe.Add(a, uint64(t)))
	if !guarded && uint64(fF)|(m.MemSize.Load()-uint64(fF+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(fF))) = uV
	uW = *(*int64)(unsafe.Add(a, uint64(p+24)))
	if !guarded && uint64(b+1816)|(m.MemSize.Load()-uint64(b+1816+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1816))) = uW
	*(*int64)(unsafe.Add(a, uint64(b)+1800)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+1792)) = f
	kG = 0
	if guarded && uint64(b+1792+cf&-8) >= m.MaxMem || !guarded && uint64(b+1792+cf&-8)|(m.MemSize.Load()-uint64(b+1792+cf&-8+8)) >= 1<<48 {
		panic(oob{})
	}
	uX = *(*int64)(unsafe.Add(a, uint64(b+1792+cf&-8)))
	hA = hz & 56
	cT = int64(uint64(uX) >> (uint(hA) % 64))
	if cT&128 == kG {
		goto b2
	}
	kH = kG
b3:
	ek = b - -64 + cf&-8
	if guarded && uint64(ek) >= m.MaxMem || !guarded && uint64(ek)|(m.MemSize.Load()-uint64(ek+8)) >= 1<<48 {
		panic(oob{})
	}
	u2 = *(*int64)(unsafe.Add(a, uint64(ek)))
	*(*int64)(unsafe.Add(a, uint64(ek))) = u2&(int64(255)<<(uint(hA)%64)^-1) | kH<<(uint(hA)%64)
	kI = cf + 1
	if kI != 16 {
		hz = hz + 8
		cf = kI
		goto b1
	}
	if j != 0 {
		goto b4
	}
b5:
	ao = h + base.I64_extend_i32_u(i)&15<<5
	vc = *(*int64)(unsafe.Add(a, uint64(b)+72))
	if guarded && uint64(ao) >= m.MaxMem || !guarded && uint64(ao)|(m.MemSize.Load()-uint64(ao+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ao)+8)) = vc
	vd = *(*int64)(unsafe.Add(a, uint64(b)+64))
	*(*int64)(unsafe.Add(a, uint64(ao))) = vd
	if 0 <= q {
		goto a
	}
	cV = ao + 16
	if j == 0 {
		goto b6
	}
	ve = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(cV)|(m.MemSize.Load()-uint64(cV+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cV))) = ve
	vf = *(*int64)(unsafe.Add(a, uint64(b+88)))
	if !guarded && uint64(ao+24)|(m.MemSize.Load()-uint64(ao+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ao+24))) = vf
	goto a
W:
	kD = 0
	oG = 0
	hy = kD
	cS = kD
	it = oG
	oH = oG
b7:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	uS = *(*int64)(unsafe.Add(a, uint64(t)))
	if !guarded && uint64(b+1776)|(m.MemSize.Load()-uint64(b+1776+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1776))) = uS
	uT = *(*int64)(unsafe.Add(a, uint64(p+24)))
	if !guarded && uint64(b+1784)|(m.MemSize.Load()-uint64(b+1784+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1784))) = uT
	*(*int64)(unsafe.Add(a, uint64(b)+1768)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+1760)) = f
	if guarded && uint64(b+1760+cS&-8) >= m.MaxMem || !guarded && uint64(b+1760+cS&-8)|(m.MemSize.Load()-uint64(b+1760+cS&-8+8)) >= 1<<48 {
		panic(oob{})
	}
	uU = *(*int64)(unsafe.Add(a, uint64(b+1760+cS&-8)))
	if int64(uint64(uU)>>(uint(hy&56)%64))&128 == 0 {
		goto b8
	}
	oI = int32(1) << (uint(it) % 32)
b9:
	oJ = oI | oH
	kE = cS + 1
	if D != kE {
		hy = hy + 8
		cS = kE
		it = it + 1
		oH = oJ
		goto b7
	}
	if guarded && uint64(l0+base.I64_extend_i32_u(i)&15<<3) >= m.MaxMem || !guarded && uint64(l0+base.I64_extend_i32_u(i)&15<<3)|(m.MemSize.Load()-uint64(l0+base.I64_extend_i32_u(i)&15<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+base.I64_extend_i32_u(i)&15<<3))) = base.I64_extend_i32_u(oJ)
	goto a
V:
	kA = 0
	hw = kA
	hx = kA
ca:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	uG = *(*int64)(unsafe.Add(a, uint64(t)))
	if !guarded && uint64(b+1744)|(m.MemSize.Load()-uint64(b+1744+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1744))) = uG
	nu = 24
	uH = *(*int64)(unsafe.Add(a, uint64(p+nu)))
	if !guarded && uint64(b+1752)|(m.MemSize.Load()-uint64(b+1752+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1752))) = uH
	uI = *(*int64)(unsafe.Add(a, uint64(v)))
	*(*int64)(unsafe.Add(a, uint64(b+1704))) = uI
	uJ = *(*int64)(unsafe.Add(a, uint64(e+16)))
	*(*int64)(unsafe.Add(a, uint64(b+1712))) = uJ
	uK = *(*int64)(unsafe.Add(a, uint64(e+nu)))
	*(*int64)(unsafe.Add(a, uint64(b+1720))) = uK
	*(*int64)(unsafe.Add(a, uint64(b)+1736)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+1728)) = f
	*(*int64)(unsafe.Add(a, uint64(b)+1696)) = d
	bu = hw << 2 & -8
	ej = bu + (b - -64)
	if guarded && uint64(b+1696+bu) >= m.MaxMem || !guarded && uint64(b+1696+bu)|(m.MemSize.Load()-uint64(b+1696+bu+8)) >= 1<<48 {
		panic(oob{})
	}
	uL = *(*int64)(unsafe.Add(a, uint64(b+1696+bu)))
	fD = hx & 32
	oD = base.I32_wrap_i64(int64(uint64(uL) >> (uint(fD) % 64)))
	if guarded && uint64(b+1728+bu) >= m.MaxMem || !guarded && uint64(b+1728+bu)|(m.MemSize.Load()-uint64(b+1728+bu+8)) >= 1<<48 {
		panic(oob{})
	}
	uM = *(*int64)(unsafe.Add(a, uint64(b+1728+bu)))
	oE = base.I32_wrap_i64(int64(uint64(uM) >> (uint(fD) % 64)))
	if oE < oD {
		goto cb
	}
	oF = oE
cc:
	if guarded && uint64(ej) >= m.MaxMem || !guarded && uint64(ej)|(m.MemSize.Load()-uint64(ej+8)) >= 1<<48 {
		panic(oob{})
	}
	uN = *(*int64)(unsafe.Add(a, uint64(ej)))
	*(*int64)(unsafe.Add(a, uint64(ej))) = base.I64_extend_i32_u(oF)<<(uint(fD)%64) | uN&(int64(4294967295)<<(uint(fD)%64)^-1)
	kB = hw + 1
	if Q != kB {
		hw = kB
		hx = hx + 32
		goto ca
	}
	an = h + base.I64_extend_i32_u(i)&15<<5
	uO = *(*int64)(unsafe.Add(a, uint64(b)+72))
	if guarded && uint64(an) >= m.MaxMem || !guarded && uint64(an)|(m.MemSize.Load()-uint64(an+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(an)+8)) = uO
	uP = *(*int64)(unsafe.Add(a, uint64(b)+64))
	*(*int64)(unsafe.Add(a, uint64(an))) = uP
	if 0 <= q {
		goto a
	}
	cR = an + 16
	if j == 0 {
		goto cd
	}
	uQ = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(cR)|(m.MemSize.Load()-uint64(cR+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cR))) = uQ
	uR = *(*int64)(unsafe.Add(a, uint64(b+88)))
	if !guarded && uint64(an+24)|(m.MemSize.Load()-uint64(an+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(an+24))) = uR
	goto a
U:
	kx = 0
	hu = kx
	hv = kx
ce:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	uu = *(*int64)(unsafe.Add(a, uint64(t)))
	if !guarded && uint64(b+1680)|(m.MemSize.Load()-uint64(b+1680+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1680))) = uu
	nt = 24
	uv = *(*int64)(unsafe.Add(a, uint64(p+nt)))
	if !guarded && uint64(b+1688)|(m.MemSize.Load()-uint64(b+1688+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1688))) = uv
	uw = *(*int64)(unsafe.Add(a, uint64(v)))
	*(*int64)(unsafe.Add(a, uint64(b+1640))) = uw
	ux = *(*int64)(unsafe.Add(a, uint64(e+16)))
	*(*int64)(unsafe.Add(a, uint64(b+1648))) = ux
	uy = *(*int64)(unsafe.Add(a, uint64(e+nt)))
	*(*int64)(unsafe.Add(a, uint64(b+1656))) = uy
	*(*int64)(unsafe.Add(a, uint64(b)+1672)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+1664)) = f
	*(*int64)(unsafe.Add(a, uint64(b)+1632)) = d
	bt = hu << 2 & -8
	ei = bt + (b - -64)
	if guarded && uint64(b+1632+bt) >= m.MaxMem || !guarded && uint64(b+1632+bt)|(m.MemSize.Load()-uint64(b+1632+bt+8)) >= 1<<48 {
		panic(oob{})
	}
	uz = *(*int64)(unsafe.Add(a, uint64(b+1632+bt)))
	fC = hv & 32
	oA = base.I32_wrap_i64(int64(uint64(uz) >> (uint(fC) % 64)))
	if guarded && uint64(b+1664+bt) >= m.MaxMem || !guarded && uint64(b+1664+bt)|(m.MemSize.Load()-uint64(b+1664+bt+8)) >= 1<<48 {
		panic(oob{})
	}
	uA = *(*int64)(unsafe.Add(a, uint64(b+1664+bt)))
	oB = base.I32_wrap_i64(int64(uint64(uA) >> (uint(fC) % 64)))
	if oA < oB {
		goto cf
	}
	oC = oB
cg:
	if guarded && uint64(ei) >= m.MaxMem || !guarded && uint64(ei)|(m.MemSize.Load()-uint64(ei+8)) >= 1<<48 {
		panic(oob{})
	}
	uB = *(*int64)(unsafe.Add(a, uint64(ei)))
	*(*int64)(unsafe.Add(a, uint64(ei))) = base.I64_extend_i32_u(oC)<<(uint(fC)%64) | uB&(int64(4294967295)<<(uint(fC)%64)^-1)
	ky = hu + 1
	if Q != ky {
		hu = ky
		hv = hv + 32
		goto ce
	}
	am = h + base.I64_extend_i32_u(i)&15<<5
	uC = *(*int64)(unsafe.Add(a, uint64(b)+72))
	if guarded && uint64(am) >= m.MaxMem || !guarded && uint64(am)|(m.MemSize.Load()-uint64(am+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(am)+8)) = uC
	uD = *(*int64)(unsafe.Add(a, uint64(b)+64))
	*(*int64)(unsafe.Add(a, uint64(am))) = uD
	if 0 <= q {
		goto a
	}
	cQ = am + 16
	if j == 0 {
		goto ch
	}
	uE = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(cQ)|(m.MemSize.Load()-uint64(cQ+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cQ))) = uE
	uF = *(*int64)(unsafe.Add(a, uint64(b+88)))
	if !guarded && uint64(am+24)|(m.MemSize.Load()-uint64(am+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(am+24))) = uF
	goto a
T:
	ku = 0
	hs = ku
	ht = ku
ci:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ui = *(*int64)(unsafe.Add(a, uint64(t)))
	if !guarded && uint64(b+1616)|(m.MemSize.Load()-uint64(b+1616+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1616))) = ui
	ns = 24
	uj = *(*int64)(unsafe.Add(a, uint64(p+ns)))
	if !guarded && uint64(b+1624)|(m.MemSize.Load()-uint64(b+1624+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1624))) = uj
	uk = *(*int64)(unsafe.Add(a, uint64(v)))
	*(*int64)(unsafe.Add(a, uint64(b+1576))) = uk
	ul = *(*int64)(unsafe.Add(a, uint64(e+16)))
	*(*int64)(unsafe.Add(a, uint64(b+1584))) = ul
	um = *(*int64)(unsafe.Add(a, uint64(e+ns)))
	*(*int64)(unsafe.Add(a, uint64(b+1592))) = um
	*(*int64)(unsafe.Add(a, uint64(b)+1608)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+1600)) = f
	*(*int64)(unsafe.Add(a, uint64(b)+1568)) = d
	bs = hs << 2 & -8
	eh = bs + (b - -64)
	if guarded && uint64(b+1568+bs) >= m.MaxMem || !guarded && uint64(b+1568+bs)|(m.MemSize.Load()-uint64(b+1568+bs+8)) >= 1<<48 {
		panic(oob{})
	}
	un = *(*int64)(unsafe.Add(a, uint64(b+1568+bs)))
	fB = ht & 32
	ox = base.I32_wrap_i64(int64(uint64(un) >> (uint(fB) % 64)))
	if guarded && uint64(b+1600+bs) >= m.MaxMem || !guarded && uint64(b+1600+bs)|(m.MemSize.Load()-uint64(b+1600+bs+8)) >= 1<<48 {
		panic(oob{})
	}
	uo = *(*int64)(unsafe.Add(a, uint64(b+1600+bs)))
	oy = base.I32_wrap_i64(int64(uint64(uo) >> (uint(fB) % 64)))
	if uint32(oy) < uint32(ox) {
		goto cj
	}
	oz = oy
ck:
	if guarded && uint64(eh) >= m.MaxMem || !guarded && uint64(eh)|(m.MemSize.Load()-uint64(eh+8)) >= 1<<48 {
		panic(oob{})
	}
	up = *(*int64)(unsafe.Add(a, uint64(eh)))
	*(*int64)(unsafe.Add(a, uint64(eh))) = base.I64_extend_i32_u(oz)<<(uint(fB)%64) | up&(int64(4294967295)<<(uint(fB)%64)^-1)
	kv = hs + 1
	if Q != kv {
		hs = kv
		ht = ht + 32
		goto ci
	}
	al = h + base.I64_extend_i32_u(i)&15<<5
	uq = *(*int64)(unsafe.Add(a, uint64(b)+72))
	if guarded && uint64(al) >= m.MaxMem || !guarded && uint64(al)|(m.MemSize.Load()-uint64(al+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(al)+8)) = uq
	ur = *(*int64)(unsafe.Add(a, uint64(b)+64))
	*(*int64)(unsafe.Add(a, uint64(al))) = ur
	if 0 <= q {
		goto a
	}
	cP = al + 16
	if j == 0 {
		goto cl
	}
	us = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(cP)|(m.MemSize.Load()-uint64(cP+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cP))) = us
	ut = *(*int64)(unsafe.Add(a, uint64(b+88)))
	if !guarded && uint64(al+24)|(m.MemSize.Load()-uint64(al+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(al+24))) = ut
	goto a
S:
	kr = 0
	hq = kr
	hr = kr
cm:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	t6 = *(*int64)(unsafe.Add(a, uint64(t)))
	if !guarded && uint64(b+1552)|(m.MemSize.Load()-uint64(b+1552+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1552))) = t6
	nr = 24
	t7 = *(*int64)(unsafe.Add(a, uint64(p+nr)))
	if !guarded && uint64(b+1560)|(m.MemSize.Load()-uint64(b+1560+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1560))) = t7
	t8 = *(*int64)(unsafe.Add(a, uint64(v)))
	*(*int64)(unsafe.Add(a, uint64(b+1512))) = t8
	t9 = *(*int64)(unsafe.Add(a, uint64(e+16)))
	*(*int64)(unsafe.Add(a, uint64(b+1520))) = t9
	ua = *(*int64)(unsafe.Add(a, uint64(e+nr)))
	*(*int64)(unsafe.Add(a, uint64(b+1528))) = ua
	*(*int64)(unsafe.Add(a, uint64(b)+1544)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+1536)) = f
	*(*int64)(unsafe.Add(a, uint64(b)+1504)) = d
	br = hq << 2 & -8
	eg = br + (b - -64)
	if guarded && uint64(b+1504+br) >= m.MaxMem || !guarded && uint64(b+1504+br)|(m.MemSize.Load()-uint64(b+1504+br+8)) >= 1<<48 {
		panic(oob{})
	}
	ub = *(*int64)(unsafe.Add(a, uint64(b+1504+br)))
	fA = hr & 32
	ou = base.I32_wrap_i64(int64(uint64(ub) >> (uint(fA) % 64)))
	if guarded && uint64(b+1536+br) >= m.MaxMem || !guarded && uint64(b+1536+br)|(m.MemSize.Load()-uint64(b+1536+br+8)) >= 1<<48 {
		panic(oob{})
	}
	uc = *(*int64)(unsafe.Add(a, uint64(b+1536+br)))
	ov = base.I32_wrap_i64(int64(uint64(uc) >> (uint(fA) % 64)))
	if uint32(ou) < uint32(ov) {
		goto cn
	}
	ow = ov
co:
	if guarded && uint64(eg) >= m.MaxMem || !guarded && uint64(eg)|(m.MemSize.Load()-uint64(eg+8)) >= 1<<48 {
		panic(oob{})
	}
	ud = *(*int64)(unsafe.Add(a, uint64(eg)))
	*(*int64)(unsafe.Add(a, uint64(eg))) = base.I64_extend_i32_u(ow)<<(uint(fA)%64) | ud&(int64(4294967295)<<(uint(fA)%64)^-1)
	ks = hq + 1
	if Q != ks {
		hq = ks
		hr = hr + 32
		goto cm
	}
	ak = h + base.I64_extend_i32_u(i)&15<<5
	ue = *(*int64)(unsafe.Add(a, uint64(b)+72))
	if guarded && uint64(ak) >= m.MaxMem || !guarded && uint64(ak)|(m.MemSize.Load()-uint64(ak+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ak)+8)) = ue
	uf = *(*int64)(unsafe.Add(a, uint64(b)+64))
	*(*int64)(unsafe.Add(a, uint64(ak))) = uf
	if 0 <= q {
		goto a
	}
	cO = ak + 16
	if j == 0 {
		goto cp
	}
	ug = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(cO)|(m.MemSize.Load()-uint64(cO+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cO))) = ug
	uh = *(*int64)(unsafe.Add(a, uint64(b+88)))
	if !guarded && uint64(ak+24)|(m.MemSize.Load()-uint64(ak+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ak+24))) = uh
	goto a
R:
	kn = 0
	ho = kn
	hp = kn
cq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	tU = *(*int64)(unsafe.Add(a, uint64(t)))
	if !guarded && uint64(b+1488)|(m.MemSize.Load()-uint64(b+1488+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1488))) = tU
	nq = 24
	tV = *(*int64)(unsafe.Add(a, uint64(p+nq)))
	if !guarded && uint64(b+1496)|(m.MemSize.Load()-uint64(b+1496+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1496))) = tV
	tW = *(*int64)(unsafe.Add(a, uint64(v)))
	*(*int64)(unsafe.Add(a, uint64(b+1448))) = tW
	tX = *(*int64)(unsafe.Add(a, uint64(e+16)))
	*(*int64)(unsafe.Add(a, uint64(b+1456))) = tX
	tY = *(*int64)(unsafe.Add(a, uint64(e+nq)))
	*(*int64)(unsafe.Add(a, uint64(b+1464))) = tY
	*(*int64)(unsafe.Add(a, uint64(b)+1480)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+1472)) = f
	*(*int64)(unsafe.Add(a, uint64(b)+1440)) = d
	bq = hp << 1 & -8
	ef = bq + (b - -64)
	if guarded && uint64(b+1440+bq) >= m.MaxMem || !guarded && uint64(b+1440+bq)|(m.MemSize.Load()-uint64(b+1440+bq+8)) >= 1<<48 {
		panic(oob{})
	}
	tZ = *(*int64)(unsafe.Add(a, uint64(b+1440+bq)))
	fz = ho & 48
	or = base.I32_extend16_s(base.I32_wrap_i64(int64(uint64(tZ) >> (uint(fz) % 64))))
	if guarded && uint64(b+1472+bq) >= m.MaxMem || !guarded && uint64(b+1472+bq)|(m.MemSize.Load()-uint64(b+1472+bq+8)) >= 1<<48 {
		panic(oob{})
	}
	t0 = *(*int64)(unsafe.Add(a, uint64(b+1472+bq)))
	os = base.I32_extend16_s(base.I32_wrap_i64(int64(uint64(t0) >> (uint(fz) % 64))))
	if os < or {
		goto cr
	}
	ot = os
cs:
	ko = 65535
	if guarded && uint64(ef) >= m.MaxMem || !guarded && uint64(ef)|(m.MemSize.Load()-uint64(ef+8)) >= 1<<48 {
		panic(oob{})
	}
	t1 = *(*int64)(unsafe.Add(a, uint64(ef)))
	*(*int64)(unsafe.Add(a, uint64(ef))) = base.I64_extend_i32_u(ot)&ko<<(uint(fz)%64) | t1&(ko<<(uint(fz)%64)^-1)
	kp = hp + 1
	if int64(uint64(D)>>1) != kp {
		ho = ho + 16
		hp = kp
		goto cq
	}
	aj = h + base.I64_extend_i32_u(i)&15<<5
	t2 = *(*int64)(unsafe.Add(a, uint64(b)+72))
	if guarded && uint64(aj) >= m.MaxMem || !guarded && uint64(aj)|(m.MemSize.Load()-uint64(aj+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aj)+8)) = t2
	t3 = *(*int64)(unsafe.Add(a, uint64(b)+64))
	*(*int64)(unsafe.Add(a, uint64(aj))) = t3
	if 0 <= q {
		goto a
	}
	cN = aj + 16
	if j == 0 {
		goto ct
	}
	t4 = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(cN)|(m.MemSize.Load()-uint64(cN+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cN))) = t4
	t5 = *(*int64)(unsafe.Add(a, uint64(b+88)))
	if !guarded && uint64(aj+24)|(m.MemSize.Load()-uint64(aj+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aj+24))) = t5
	goto a
Q:
	kj = 0
	hm = kj
	hn = kj
cu:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	tI = *(*int64)(unsafe.Add(a, uint64(t)))
	if !guarded && uint64(b+1424)|(m.MemSize.Load()-uint64(b+1424+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1424))) = tI
	np = 24
	tJ = *(*int64)(unsafe.Add(a, uint64(p+np)))
	if !guarded && uint64(b+1432)|(m.MemSize.Load()-uint64(b+1432+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1432))) = tJ
	tK = *(*int64)(unsafe.Add(a, uint64(v)))
	*(*int64)(unsafe.Add(a, uint64(b+1384))) = tK
	tL = *(*int64)(unsafe.Add(a, uint64(e+16)))
	*(*int64)(unsafe.Add(a, uint64(b+1392))) = tL
	tM = *(*int64)(unsafe.Add(a, uint64(e+np)))
	*(*int64)(unsafe.Add(a, uint64(b+1400))) = tM
	*(*int64)(unsafe.Add(a, uint64(b)+1416)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+1408)) = f
	*(*int64)(unsafe.Add(a, uint64(b)+1376)) = d
	bp = hn << 1 & -8
	ee = bp + (b - -64)
	if guarded && uint64(b+1376+bp) >= m.MaxMem || !guarded && uint64(b+1376+bp)|(m.MemSize.Load()-uint64(b+1376+bp+8)) >= 1<<48 {
		panic(oob{})
	}
	tN = *(*int64)(unsafe.Add(a, uint64(b+1376+bp)))
	fy = hm & 48
	oo = base.I32_extend16_s(base.I32_wrap_i64(int64(uint64(tN) >> (uint(fy) % 64))))
	if guarded && uint64(b+1408+bp) >= m.MaxMem || !guarded && uint64(b+1408+bp)|(m.MemSize.Load()-uint64(b+1408+bp+8)) >= 1<<48 {
		panic(oob{})
	}
	tO = *(*int64)(unsafe.Add(a, uint64(b+1408+bp)))
	op = base.I32_extend16_s(base.I32_wrap_i64(int64(uint64(tO) >> (uint(fy) % 64))))
	if oo < op {
		goto cv
	}
	oq = op
cw:
	kk = 65535
	if guarded && uint64(ee) >= m.MaxMem || !guarded && uint64(ee)|(m.MemSize.Load()-uint64(ee+8)) >= 1<<48 {
		panic(oob{})
	}
	tP = *(*int64)(unsafe.Add(a, uint64(ee)))
	*(*int64)(unsafe.Add(a, uint64(ee))) = base.I64_extend_i32_u(oq)&kk<<(uint(fy)%64) | tP&(kk<<(uint(fy)%64)^-1)
	kl = hn + 1
	if int64(uint64(D)>>1) != kl {
		hm = hm + 16
		hn = kl
		goto cu
	}
	ai = h + base.I64_extend_i32_u(i)&15<<5
	tQ = *(*int64)(unsafe.Add(a, uint64(b)+72))
	if guarded && uint64(ai) >= m.MaxMem || !guarded && uint64(ai)|(m.MemSize.Load()-uint64(ai+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ai)+8)) = tQ
	tR = *(*int64)(unsafe.Add(a, uint64(b)+64))
	*(*int64)(unsafe.Add(a, uint64(ai))) = tR
	if 0 <= q {
		goto a
	}
	cM = ai + 16
	if j == 0 {
		goto cx
	}
	tS = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(cM)|(m.MemSize.Load()-uint64(cM+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cM))) = tS
	tT = *(*int64)(unsafe.Add(a, uint64(b+88)))
	if !guarded && uint64(ai+24)|(m.MemSize.Load()-uint64(ai+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ai+24))) = tT
	goto a
P:
	kf = 0
	hk = kf
	hl = kf
cy:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	tw = *(*int64)(unsafe.Add(a, uint64(t)))
	if !guarded && uint64(b+1360)|(m.MemSize.Load()-uint64(b+1360+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1360))) = tw
	no = 24
	tx = *(*int64)(unsafe.Add(a, uint64(p+no)))
	if !guarded && uint64(b+1368)|(m.MemSize.Load()-uint64(b+1368+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1368))) = tx
	ty = *(*int64)(unsafe.Add(a, uint64(v)))
	*(*int64)(unsafe.Add(a, uint64(b+1320))) = ty
	tz = *(*int64)(unsafe.Add(a, uint64(e+16)))
	*(*int64)(unsafe.Add(a, uint64(b+1328))) = tz
	tA = *(*int64)(unsafe.Add(a, uint64(e+no)))
	*(*int64)(unsafe.Add(a, uint64(b+1336))) = tA
	*(*int64)(unsafe.Add(a, uint64(b)+1352)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+1344)) = f
	*(*int64)(unsafe.Add(a, uint64(b)+1312)) = d
	bo = hk & -8
	ed = bo + (b - -64)
	if guarded && uint64(b+1312+bo) >= m.MaxMem || !guarded && uint64(b+1312+bo)|(m.MemSize.Load()-uint64(b+1312+bo+8)) >= 1<<48 {
		panic(oob{})
	}
	tB = *(*int64)(unsafe.Add(a, uint64(b+1312+bo)))
	fx = hl & 56
	ol = base.I32_extend8_s(base.I32_wrap_i64(int64(uint64(tB) >> (uint(fx) % 64))))
	if guarded && uint64(b+1344+bo) >= m.MaxMem || !guarded && uint64(b+1344+bo)|(m.MemSize.Load()-uint64(b+1344+bo+8)) >= 1<<48 {
		panic(oob{})
	}
	tC = *(*int64)(unsafe.Add(a, uint64(b+1344+bo)))
	om = base.I32_extend8_s(base.I32_wrap_i64(int64(uint64(tC) >> (uint(fx) % 64))))
	if om < ol {
		goto cz
	}
	on = om
cA:
	kg = 255
	if guarded && uint64(ed) >= m.MaxMem || !guarded && uint64(ed)|(m.MemSize.Load()-uint64(ed+8)) >= 1<<48 {
		panic(oob{})
	}
	tD = *(*int64)(unsafe.Add(a, uint64(ed)))
	*(*int64)(unsafe.Add(a, uint64(ed))) = base.I64_extend_i32_u(on)&kg<<(uint(fx)%64) | tD&(kg<<(uint(fx)%64)^-1)
	kh = hk + 1
	if D != kh {
		hk = kh
		hl = hl + 8
		goto cy
	}
	ah = h + base.I64_extend_i32_u(i)&15<<5
	tE = *(*int64)(unsafe.Add(a, uint64(b)+72))
	if guarded && uint64(ah) >= m.MaxMem || !guarded && uint64(ah)|(m.MemSize.Load()-uint64(ah+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ah)+8)) = tE
	tF = *(*int64)(unsafe.Add(a, uint64(b)+64))
	*(*int64)(unsafe.Add(a, uint64(ah))) = tF
	if 0 <= q {
		goto a
	}
	cL = ah + 16
	if j == 0 {
		goto cB
	}
	tG = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(cL)|(m.MemSize.Load()-uint64(cL+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cL))) = tG
	tH = *(*int64)(unsafe.Add(a, uint64(b+88)))
	if !guarded && uint64(ah+24)|(m.MemSize.Load()-uint64(ah+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ah+24))) = tH
	goto a
O:
	kb = 0
	hi = kb
	hj = kb
cC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	tk = *(*int64)(unsafe.Add(a, uint64(t)))
	if !guarded && uint64(b+1296)|(m.MemSize.Load()-uint64(b+1296+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1296))) = tk
	nn = 24
	tl = *(*int64)(unsafe.Add(a, uint64(p+nn)))
	if !guarded && uint64(b+1304)|(m.MemSize.Load()-uint64(b+1304+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1304))) = tl
	tm = *(*int64)(unsafe.Add(a, uint64(v)))
	*(*int64)(unsafe.Add(a, uint64(b+1256))) = tm
	tn = *(*int64)(unsafe.Add(a, uint64(e+16)))
	*(*int64)(unsafe.Add(a, uint64(b+1264))) = tn
	to = *(*int64)(unsafe.Add(a, uint64(e+nn)))
	*(*int64)(unsafe.Add(a, uint64(b+1272))) = to
	*(*int64)(unsafe.Add(a, uint64(b)+1288)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+1280)) = f
	*(*int64)(unsafe.Add(a, uint64(b)+1248)) = d
	bn = hi & -8
	ec = bn + (b - -64)
	if guarded && uint64(b+1248+bn) >= m.MaxMem || !guarded && uint64(b+1248+bn)|(m.MemSize.Load()-uint64(b+1248+bn+8)) >= 1<<48 {
		panic(oob{})
	}
	tp = *(*int64)(unsafe.Add(a, uint64(b+1248+bn)))
	fw = hj & 56
	oi = base.I32_extend8_s(base.I32_wrap_i64(int64(uint64(tp) >> (uint(fw) % 64))))
	if guarded && uint64(b+1280+bn) >= m.MaxMem || !guarded && uint64(b+1280+bn)|(m.MemSize.Load()-uint64(b+1280+bn+8)) >= 1<<48 {
		panic(oob{})
	}
	tq = *(*int64)(unsafe.Add(a, uint64(b+1280+bn)))
	oj = base.I32_extend8_s(base.I32_wrap_i64(int64(uint64(tq) >> (uint(fw) % 64))))
	if oi < oj {
		goto cD
	}
	ok = oj
cE:
	kc = 255
	if guarded && uint64(ec) >= m.MaxMem || !guarded && uint64(ec)|(m.MemSize.Load()-uint64(ec+8)) >= 1<<48 {
		panic(oob{})
	}
	tr = *(*int64)(unsafe.Add(a, uint64(ec)))
	*(*int64)(unsafe.Add(a, uint64(ec))) = base.I64_extend_i32_u(ok)&kc<<(uint(fw)%64) | tr&(kc<<(uint(fw)%64)^-1)
	kd = hi + 1
	if D != kd {
		hi = kd
		hj = hj + 8
		goto cC
	}
	ag = h + base.I64_extend_i32_u(i)&15<<5
	ts = *(*int64)(unsafe.Add(a, uint64(b)+72))
	if guarded && uint64(ag) >= m.MaxMem || !guarded && uint64(ag)|(m.MemSize.Load()-uint64(ag+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ag)+8)) = ts
	tt = *(*int64)(unsafe.Add(a, uint64(b)+64))
	*(*int64)(unsafe.Add(a, uint64(ag))) = tt
	if 0 <= q {
		goto a
	}
	cK = ag + 16
	if j == 0 {
		goto cF
	}
	tu = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(cK)|(m.MemSize.Load()-uint64(cK+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cK))) = tu
	tv = *(*int64)(unsafe.Add(a, uint64(b+88)))
	if !guarded && uint64(ag+24)|(m.MemSize.Load()-uint64(ag+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ag+24))) = tv
	goto a
N:
	j8 = 0
	hg = j8
	hh = j8
cG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	s8 = *(*int64)(unsafe.Add(a, uint64(t)))
	if !guarded && uint64(b+1232)|(m.MemSize.Load()-uint64(b+1232+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1232))) = s8
	nm = 24
	s9 = *(*int64)(unsafe.Add(a, uint64(p+nm)))
	if !guarded && uint64(b+1240)|(m.MemSize.Load()-uint64(b+1240+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1240))) = s9
	ta = *(*int64)(unsafe.Add(a, uint64(v)))
	*(*int64)(unsafe.Add(a, uint64(b+1192))) = ta
	tb = *(*int64)(unsafe.Add(a, uint64(e+16)))
	*(*int64)(unsafe.Add(a, uint64(b+1200))) = tb
	tc = *(*int64)(unsafe.Add(a, uint64(e+nm)))
	*(*int64)(unsafe.Add(a, uint64(b+1208))) = tc
	*(*int64)(unsafe.Add(a, uint64(b)+1224)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+1216)) = f
	*(*int64)(unsafe.Add(a, uint64(b)+1184)) = d
	bm = hg & -8
	eb = bm + (b - -64)
	if guarded && uint64(b+1184+bm) >= m.MaxMem || !guarded && uint64(b+1184+bm)|(m.MemSize.Load()-uint64(b+1184+bm+8)) >= 1<<48 {
		panic(oob{})
	}
	td = *(*int64)(unsafe.Add(a, uint64(b+1184+bm)))
	fv = hh & 56
	oe = 255
	of = base.I32_wrap_i64(int64(uint64(td)>>(uint(fv)%64))) & oe
	if guarded && uint64(b+1216+bm) >= m.MaxMem || !guarded && uint64(b+1216+bm)|(m.MemSize.Load()-uint64(b+1216+bm+8)) >= 1<<48 {
		panic(oob{})
	}
	te = *(*int64)(unsafe.Add(a, uint64(b+1216+bm)))
	og = base.I32_wrap_i64(int64(uint64(te)>>(uint(fv)%64))) & oe
	if uint32(og) < uint32(of) {
		goto cH
	}
	oh = og
cI:
	if guarded && uint64(eb) >= m.MaxMem || !guarded && uint64(eb)|(m.MemSize.Load()-uint64(eb+8)) >= 1<<48 {
		panic(oob{})
	}
	tf = *(*int64)(unsafe.Add(a, uint64(eb)))
	*(*int64)(unsafe.Add(a, uint64(eb))) = base.I64_extend_i32_u(oh)<<(uint(fv)%64) | tf&(int64(255)<<(uint(fv)%64)^-1)
	j9 = hg + 1
	if D != j9 {
		hg = j9
		hh = hh + 8
		goto cG
	}
	af = h + base.I64_extend_i32_u(i)&15<<5
	tg = *(*int64)(unsafe.Add(a, uint64(b)+72))
	if guarded && uint64(af) >= m.MaxMem || !guarded && uint64(af)|(m.MemSize.Load()-uint64(af+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(af)+8)) = tg
	th = *(*int64)(unsafe.Add(a, uint64(b)+64))
	*(*int64)(unsafe.Add(a, uint64(af))) = th
	if 0 <= q {
		goto a
	}
	cJ = af + 16
	if j == 0 {
		goto cJ
	}
	ti = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(cJ)|(m.MemSize.Load()-uint64(cJ+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cJ))) = ti
	tj = *(*int64)(unsafe.Add(a, uint64(b+88)))
	if !guarded && uint64(af+24)|(m.MemSize.Load()-uint64(af+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(af+24))) = tj
	goto a
M:
	j5 = 0
	he = j5
	hf = j5
cK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	sW = *(*int64)(unsafe.Add(a, uint64(t)))
	if !guarded && uint64(b+1168)|(m.MemSize.Load()-uint64(b+1168+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1168))) = sW
	nl = 24
	sX = *(*int64)(unsafe.Add(a, uint64(p+nl)))
	if !guarded && uint64(b+1176)|(m.MemSize.Load()-uint64(b+1176+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1176))) = sX
	sY = *(*int64)(unsafe.Add(a, uint64(v)))
	*(*int64)(unsafe.Add(a, uint64(b+1128))) = sY
	sZ = *(*int64)(unsafe.Add(a, uint64(e+16)))
	*(*int64)(unsafe.Add(a, uint64(b+1136))) = sZ
	s0 = *(*int64)(unsafe.Add(a, uint64(e+nl)))
	*(*int64)(unsafe.Add(a, uint64(b+1144))) = s0
	*(*int64)(unsafe.Add(a, uint64(b)+1160)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+1152)) = f
	*(*int64)(unsafe.Add(a, uint64(b)+1120)) = d
	bl = he & -8
	ea = bl + (b - -64)
	if guarded && uint64(b+1120+bl) >= m.MaxMem || !guarded && uint64(b+1120+bl)|(m.MemSize.Load()-uint64(b+1120+bl+8)) >= 1<<48 {
		panic(oob{})
	}
	s1 = *(*int64)(unsafe.Add(a, uint64(b+1120+bl)))
	fu = hf & 56
	oa = 255
	ob = base.I32_wrap_i64(int64(uint64(s1)>>(uint(fu)%64))) & oa
	if guarded && uint64(b+1152+bl) >= m.MaxMem || !guarded && uint64(b+1152+bl)|(m.MemSize.Load()-uint64(b+1152+bl+8)) >= 1<<48 {
		panic(oob{})
	}
	s2 = *(*int64)(unsafe.Add(a, uint64(b+1152+bl)))
	oc = base.I32_wrap_i64(int64(uint64(s2)>>(uint(fu)%64))) & oa
	if uint32(ob) < uint32(oc) {
		goto cL
	}
	od = oc
cM:
	if guarded && uint64(ea) >= m.MaxMem || !guarded && uint64(ea)|(m.MemSize.Load()-uint64(ea+8)) >= 1<<48 {
		panic(oob{})
	}
	s3 = *(*int64)(unsafe.Add(a, uint64(ea)))
	*(*int64)(unsafe.Add(a, uint64(ea))) = base.I64_extend_i32_u(od)<<(uint(fu)%64) | s3&(int64(255)<<(uint(fu)%64)^-1)
	j6 = he + 1
	if D != j6 {
		he = j6
		hf = hf + 8
		goto cK
	}
	ae = h + base.I64_extend_i32_u(i)&15<<5
	s4 = *(*int64)(unsafe.Add(a, uint64(b)+72))
	if guarded && uint64(ae) >= m.MaxMem || !guarded && uint64(ae)|(m.MemSize.Load()-uint64(ae+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ae)+8)) = s4
	s5 = *(*int64)(unsafe.Add(a, uint64(b)+64))
	*(*int64)(unsafe.Add(a, uint64(ae))) = s5
	if 0 <= q {
		goto a
	}
	cI = ae + 16
	if j == 0 {
		goto cN
	}
	s6 = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(cI)|(m.MemSize.Load()-uint64(cI+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cI))) = s6
	s7 = *(*int64)(unsafe.Add(a, uint64(b+88)))
	if !guarded && uint64(ae+24)|(m.MemSize.Load()-uint64(ae+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ae+24))) = s7
	goto a
L:
	if guarded {
		if uint64(C)+uint64(_consts[23]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(C)+uint64(_consts[22]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(C)+uint64(_consts[24]) >= m.MaxMem {
			panic(oob{})
		}
	}
	d9 = 0
cO:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cE = b - -64 + d9
	cF = d9 + b
	if !guarded && uint64(cF)|(m.MemSize.Load()-uint64(cF+8)) >= 1<<48 {
		panic(oob{})
	}
	sO = *(*int64)(unsafe.Add(a, uint64(cF)))
	cG = b + 32 + d9
	if !guarded && uint64(cG)|(m.MemSize.Load()-uint64(cG+8)) >= 1<<48 {
		panic(oob{})
	}
	sP = *(*int64)(unsafe.Add(a, uint64(cG)))
	if sP < sO {
		goto cP
	}
	j1 = 0
cQ:
	if !guarded && uint64(cE)|(m.MemSize.Load()-uint64(cE+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cE))) = j1
	bk = 8
	if !guarded && uint64(cF+bk)|(m.MemSize.Load()-uint64(cF+bk+8)) >= 1<<48 {
		panic(oob{})
	}
	sQ = *(*int64)(unsafe.Add(a, uint64(cF+bk)))
	if !guarded && uint64(cG+bk)|(m.MemSize.Load()-uint64(cG+bk+8)) >= 1<<48 {
		panic(oob{})
	}
	sR = *(*int64)(unsafe.Add(a, uint64(cG+bk)))
	if sR < sQ {
		goto cR
	}
	j2 = 0
cS:
	if !guarded && uint64(cE+bk)|(m.MemSize.Load()-uint64(cE+bk+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cE+bk))) = j2
	j3 = d9 + 16
	if R<<3 != j3 {
		d9 = j3
		goto cO
	}
	ad = h + base.I64_extend_i32_u(i)&15<<5
	sS = *(*int64)(unsafe.Add(a, uint64(b)+72))
	if guarded && uint64(ad) >= m.MaxMem || !guarded && uint64(ad)|(m.MemSize.Load()-uint64(ad+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ad)+8)) = sS
	sT = *(*int64)(unsafe.Add(a, uint64(b)+64))
	*(*int64)(unsafe.Add(a, uint64(ad))) = sT
	if 0 <= q {
		goto a
	}
	cH = ad + 16
	if j == 0 {
		goto cT
	}
	sU = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(cH)|(m.MemSize.Load()-uint64(cH+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cH))) = sU
	sV = *(*int64)(unsafe.Add(a, uint64(b+88)))
	if !guarded && uint64(ad+24)|(m.MemSize.Load()-uint64(ad+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ad+24))) = sV
	goto a
K:
	jX = 0
	hc = jX
	hd = jX
cU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	sC = *(*int64)(unsafe.Add(a, uint64(t)))
	if !guarded && uint64(b+1104)|(m.MemSize.Load()-uint64(b+1104+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1104))) = sC
	nk = 24
	sD = *(*int64)(unsafe.Add(a, uint64(p+nk)))
	if !guarded && uint64(b+1112)|(m.MemSize.Load()-uint64(b+1112+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1112))) = sD
	sE = *(*int64)(unsafe.Add(a, uint64(v)))
	*(*int64)(unsafe.Add(a, uint64(b+1064))) = sE
	sF = *(*int64)(unsafe.Add(a, uint64(e+16)))
	*(*int64)(unsafe.Add(a, uint64(b+1072))) = sF
	sG = *(*int64)(unsafe.Add(a, uint64(e+nk)))
	*(*int64)(unsafe.Add(a, uint64(b+1080))) = sG
	*(*int64)(unsafe.Add(a, uint64(b)+1096)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+1088)) = f
	*(*int64)(unsafe.Add(a, uint64(b)+1056)) = d
	bj = hc << 2 & -8
	d8 = bj + (b - -64)
	if guarded && uint64(b+1056+bj) >= m.MaxMem || !guarded && uint64(b+1056+bj)|(m.MemSize.Load()-uint64(b+1056+bj+8)) >= 1<<48 {
		panic(oob{})
	}
	sH = *(*int64)(unsafe.Add(a, uint64(b+1056+bj)))
	ft = hd & 32
	if guarded && uint64(b+1088+bj) >= m.MaxMem || !guarded && uint64(b+1088+bj)|(m.MemSize.Load()-uint64(b+1088+bj+8)) >= 1<<48 {
		panic(oob{})
	}
	sI = *(*int64)(unsafe.Add(a, uint64(b+1088+bj)))
	if base.I32_wrap_i64(int64(uint64(sI)>>(uint(ft)%64))) < base.I32_wrap_i64(int64(uint64(sH)>>(uint(ft)%64))) {
		goto cV
	}
	jY = 0
cW:
	if guarded && uint64(d8) >= m.MaxMem || !guarded && uint64(d8)|(m.MemSize.Load()-uint64(d8+8)) >= 1<<48 {
		panic(oob{})
	}
	sJ = *(*int64)(unsafe.Add(a, uint64(d8)))
	*(*int64)(unsafe.Add(a, uint64(d8))) = jY<<(uint(ft)%64) | sJ&(int64(4294967295)<<(uint(ft)%64)^-1)
	jZ = hc + 1
	if Q != jZ {
		hc = jZ
		hd = hd + 32
		goto cU
	}
	ac = h + base.I64_extend_i32_u(i)&15<<5
	sK = *(*int64)(unsafe.Add(a, uint64(b)+72))
	if guarded && uint64(ac) >= m.MaxMem || !guarded && uint64(ac)|(m.MemSize.Load()-uint64(ac+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ac)+8)) = sK
	sL = *(*int64)(unsafe.Add(a, uint64(b)+64))
	*(*int64)(unsafe.Add(a, uint64(ac))) = sL
	if 0 <= q {
		goto a
	}
	cD = ac + 16
	if j == 0 {
		goto cX
	}
	sM = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(cD)|(m.MemSize.Load()-uint64(cD+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cD))) = sM
	sN = *(*int64)(unsafe.Add(a, uint64(b+88)))
	if !guarded && uint64(ac+24)|(m.MemSize.Load()-uint64(ac+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ac+24))) = sN
	goto a
J:
	jT = 0
	ha = jT
	hb = jT
cY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	sq = *(*int64)(unsafe.Add(a, uint64(t)))
	if !guarded && uint64(b+1040)|(m.MemSize.Load()-uint64(b+1040+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1040))) = sq
	nj = 24
	sr = *(*int64)(unsafe.Add(a, uint64(p+nj)))
	if !guarded && uint64(b+1048)|(m.MemSize.Load()-uint64(b+1048+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1048))) = sr
	ss = *(*int64)(unsafe.Add(a, uint64(v)))
	*(*int64)(unsafe.Add(a, uint64(b+1000))) = ss
	st = *(*int64)(unsafe.Add(a, uint64(e+16)))
	*(*int64)(unsafe.Add(a, uint64(b+1008))) = st
	su = *(*int64)(unsafe.Add(a, uint64(e+nj)))
	*(*int64)(unsafe.Add(a, uint64(b+1016))) = su
	*(*int64)(unsafe.Add(a, uint64(b)+1032)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+1024)) = f
	*(*int64)(unsafe.Add(a, uint64(b)+992)) = d
	bi = hb << 1 & -8
	d7 = bi + (b - -64)
	if guarded && uint64(b+992+bi) >= m.MaxMem || !guarded && uint64(b+992+bi)|(m.MemSize.Load()-uint64(b+992+bi+8)) >= 1<<48 {
		panic(oob{})
	}
	sv = *(*int64)(unsafe.Add(a, uint64(b+992+bi)))
	fs = ha & 48
	if guarded && uint64(b+1024+bi) >= m.MaxMem || !guarded && uint64(b+1024+bi)|(m.MemSize.Load()-uint64(b+1024+bi+8)) >= 1<<48 {
		panic(oob{})
	}
	sw = *(*int64)(unsafe.Add(a, uint64(b+1024+bi)))
	if base.I32_extend16_s(base.I32_wrap_i64(int64(uint64(sw)>>(uint(fs)%64)))) < base.I32_extend16_s(base.I32_wrap_i64(int64(uint64(sv)>>(uint(fs)%64)))) {
		goto cZ
	}
	jU = 0
c0:
	if guarded && uint64(d7) >= m.MaxMem || !guarded && uint64(d7)|(m.MemSize.Load()-uint64(d7+8)) >= 1<<48 {
		panic(oob{})
	}
	sx = *(*int64)(unsafe.Add(a, uint64(d7)))
	*(*int64)(unsafe.Add(a, uint64(d7))) = jU<<(uint(fs)%64) | sx&(int64(65535)<<(uint(fs)%64)^-1)
	jV = hb + 1
	if int64(uint64(D)>>1) != jV {
		ha = ha + 16
		hb = jV
		goto cY
	}
	ab = h + base.I64_extend_i32_u(i)&15<<5
	sy = *(*int64)(unsafe.Add(a, uint64(b)+72))
	if guarded && uint64(ab) >= m.MaxMem || !guarded && uint64(ab)|(m.MemSize.Load()-uint64(ab+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ab)+8)) = sy
	sz = *(*int64)(unsafe.Add(a, uint64(b)+64))
	*(*int64)(unsafe.Add(a, uint64(ab))) = sz
	if 0 <= q {
		goto a
	}
	cC = ab + 16
	if j == 0 {
		goto c1
	}
	sA = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(cC)|(m.MemSize.Load()-uint64(cC+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cC))) = sA
	sB = *(*int64)(unsafe.Add(a, uint64(b+88)))
	if !guarded && uint64(ab+24)|(m.MemSize.Load()-uint64(ab+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ab+24))) = sB
	goto a
I:
	jP = 0
	g8 = jP
	g9 = jP
c2:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	se = *(*int64)(unsafe.Add(a, uint64(t)))
	if !guarded && uint64(b+976)|(m.MemSize.Load()-uint64(b+976+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+976))) = se
	ni = 24
	sf = *(*int64)(unsafe.Add(a, uint64(p+ni)))
	if !guarded && uint64(b+984)|(m.MemSize.Load()-uint64(b+984+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+984))) = sf
	sg = *(*int64)(unsafe.Add(a, uint64(v)))
	*(*int64)(unsafe.Add(a, uint64(b+936))) = sg
	sh = *(*int64)(unsafe.Add(a, uint64(e+16)))
	*(*int64)(unsafe.Add(a, uint64(b+944))) = sh
	si = *(*int64)(unsafe.Add(a, uint64(e+ni)))
	*(*int64)(unsafe.Add(a, uint64(b+952))) = si
	*(*int64)(unsafe.Add(a, uint64(b)+968)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+960)) = f
	*(*int64)(unsafe.Add(a, uint64(b)+928)) = d
	bh = g8 & -8
	d6 = bh + (b - -64)
	if guarded && uint64(b+928+bh) >= m.MaxMem || !guarded && uint64(b+928+bh)|(m.MemSize.Load()-uint64(b+928+bh+8)) >= 1<<48 {
		panic(oob{})
	}
	sj = *(*int64)(unsafe.Add(a, uint64(b+928+bh)))
	fr = g9 & 56
	if guarded && uint64(b+960+bh) >= m.MaxMem || !guarded && uint64(b+960+bh)|(m.MemSize.Load()-uint64(b+960+bh+8)) >= 1<<48 {
		panic(oob{})
	}
	sk = *(*int64)(unsafe.Add(a, uint64(b+960+bh)))
	if base.I32_extend8_s(base.I32_wrap_i64(int64(uint64(sk)>>(uint(fr)%64)))) < base.I32_extend8_s(base.I32_wrap_i64(int64(uint64(sj)>>(uint(fr)%64)))) {
		goto c3
	}
	jQ = 0
c4:
	if guarded && uint64(d6) >= m.MaxMem || !guarded && uint64(d6)|(m.MemSize.Load()-uint64(d6+8)) >= 1<<48 {
		panic(oob{})
	}
	sl = *(*int64)(unsafe.Add(a, uint64(d6)))
	*(*int64)(unsafe.Add(a, uint64(d6))) = jQ<<(uint(fr)%64) | sl&(int64(255)<<(uint(fr)%64)^-1)
	jR = g8 + 1
	if D != jR {
		g8 = jR
		g9 = g9 + 8
		goto c2
	}
	aa = h + base.I64_extend_i32_u(i)&15<<5
	sm = *(*int64)(unsafe.Add(a, uint64(b)+72))
	if guarded && uint64(aa) >= m.MaxMem || !guarded && uint64(aa)|(m.MemSize.Load()-uint64(aa+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aa)+8)) = sm
	sn = *(*int64)(unsafe.Add(a, uint64(b)+64))
	*(*int64)(unsafe.Add(a, uint64(aa))) = sn
	if 0 <= q {
		goto a
	}
	cB = aa + 16
	if j == 0 {
		goto c5
	}
	so = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(cB)|(m.MemSize.Load()-uint64(cB+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cB))) = so
	sp = *(*int64)(unsafe.Add(a, uint64(b+88)))
	if !guarded && uint64(aa+24)|(m.MemSize.Load()-uint64(aa+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aa+24))) = sp
	goto a
H:
	if guarded {
		if uint64(C)+uint64(_consts[23]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(C)+uint64(_consts[22]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(C)+uint64(_consts[24]) >= m.MaxMem {
			panic(oob{})
		}
	}
	d5 = 0
c6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cx = b - -64 + d5
	cy = d5 + b
	if !guarded && uint64(cy)|(m.MemSize.Load()-uint64(cy+8)) >= 1<<48 {
		panic(oob{})
	}
	r6 = *(*int64)(unsafe.Add(a, uint64(cy)))
	cz = b + 32 + d5
	if !guarded && uint64(cz)|(m.MemSize.Load()-uint64(cz+8)) >= 1<<48 {
		panic(oob{})
	}
	r7 = *(*int64)(unsafe.Add(a, uint64(cz)))
	if r6 == r7 {
		goto c7
	}
	jL = 0
c8:
	if !guarded && uint64(cx)|(m.MemSize.Load()-uint64(cx+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cx))) = jL
	bg = 8
	if !guarded && uint64(cy+bg)|(m.MemSize.Load()-uint64(cy+bg+8)) >= 1<<48 {
		panic(oob{})
	}
	r8 = *(*int64)(unsafe.Add(a, uint64(cy+bg)))
	if !guarded && uint64(cz+bg)|(m.MemSize.Load()-uint64(cz+bg+8)) >= 1<<48 {
		panic(oob{})
	}
	r9 = *(*int64)(unsafe.Add(a, uint64(cz+bg)))
	if r8 == r9 {
		goto c9
	}
	jM = 0
da:
	if !guarded && uint64(cx+bg)|(m.MemSize.Load()-uint64(cx+bg+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cx+bg))) = jM
	jN = d5 + 16
	if R<<3 != jN {
		d5 = jN
		goto c6
	}
	Z = h + base.I64_extend_i32_u(i)&15<<5
	sa = *(*int64)(unsafe.Add(a, uint64(b)+72))
	if guarded && uint64(Z) >= m.MaxMem || !guarded && uint64(Z)|(m.MemSize.Load()-uint64(Z+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(Z)+8)) = sa
	sb = *(*int64)(unsafe.Add(a, uint64(b)+64))
	*(*int64)(unsafe.Add(a, uint64(Z))) = sb
	if 0 <= q {
		goto a
	}
	cA = Z + 16
	if j == 0 {
		goto db
	}
	sc = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(cA)|(m.MemSize.Load()-uint64(cA+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cA))) = sc
	sd = *(*int64)(unsafe.Add(a, uint64(b+88)))
	if !guarded && uint64(Z+24)|(m.MemSize.Load()-uint64(Z+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(Z+24))) = sd
	goto a
G:
	jH = 0
	g6 = jH
	g7 = jH
dc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	rU = *(*int64)(unsafe.Add(a, uint64(t)))
	if !guarded && uint64(b+912)|(m.MemSize.Load()-uint64(b+912+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+912))) = rU
	nh = 24
	rV = *(*int64)(unsafe.Add(a, uint64(p+nh)))
	if !guarded && uint64(b+920)|(m.MemSize.Load()-uint64(b+920+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+920))) = rV
	rW = *(*int64)(unsafe.Add(a, uint64(v)))
	*(*int64)(unsafe.Add(a, uint64(b+872))) = rW
	rX = *(*int64)(unsafe.Add(a, uint64(e+16)))
	*(*int64)(unsafe.Add(a, uint64(b+880))) = rX
	rY = *(*int64)(unsafe.Add(a, uint64(e+nh)))
	*(*int64)(unsafe.Add(a, uint64(b+888))) = rY
	*(*int64)(unsafe.Add(a, uint64(b)+904)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+896)) = f
	*(*int64)(unsafe.Add(a, uint64(b)+864)) = d
	bf = g6 << 2 & -8
	d4 = bf + (b - -64)
	if guarded && uint64(b+864+bf) >= m.MaxMem || !guarded && uint64(b+864+bf)|(m.MemSize.Load()-uint64(b+864+bf+8)) >= 1<<48 {
		panic(oob{})
	}
	rZ = *(*int64)(unsafe.Add(a, uint64(b+864+bf)))
	fq = g7 & 32
	if guarded && uint64(b+896+bf) >= m.MaxMem || !guarded && uint64(b+896+bf)|(m.MemSize.Load()-uint64(b+896+bf+8)) >= 1<<48 {
		panic(oob{})
	}
	r0 = *(*int64)(unsafe.Add(a, uint64(b+896+bf)))
	if base.I32_wrap_i64(int64(uint64(rZ)>>(uint(fq)%64))) == base.I32_wrap_i64(int64(uint64(r0)>>(uint(fq)%64))) {
		goto dd
	}
	jI = 0
de:
	if guarded && uint64(d4) >= m.MaxMem || !guarded && uint64(d4)|(m.MemSize.Load()-uint64(d4+8)) >= 1<<48 {
		panic(oob{})
	}
	r1 = *(*int64)(unsafe.Add(a, uint64(d4)))
	*(*int64)(unsafe.Add(a, uint64(d4))) = jI<<(uint(fq)%64) | r1&(int64(4294967295)<<(uint(fq)%64)^-1)
	jJ = g6 + 1
	if Q != jJ {
		g6 = jJ
		g7 = g7 + 32
		goto dc
	}
	Y = h + base.I64_extend_i32_u(i)&15<<5
	r2 = *(*int64)(unsafe.Add(a, uint64(b)+72))
	if guarded && uint64(Y) >= m.MaxMem || !guarded && uint64(Y)|(m.MemSize.Load()-uint64(Y+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(Y)+8)) = r2
	r3 = *(*int64)(unsafe.Add(a, uint64(b)+64))
	*(*int64)(unsafe.Add(a, uint64(Y))) = r3
	if 0 <= q {
		goto a
	}
	cw = Y + 16
	if j == 0 {
		goto df
	}
	r4 = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(cw)|(m.MemSize.Load()-uint64(cw+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cw))) = r4
	r5 = *(*int64)(unsafe.Add(a, uint64(b+88)))
	if !guarded && uint64(Y+24)|(m.MemSize.Load()-uint64(Y+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(Y+24))) = r5
	goto a
F:
	jD = 0
	g4 = jD
	g5 = jD
dg:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	rI = *(*int64)(unsafe.Add(a, uint64(t)))
	if !guarded && uint64(b+848)|(m.MemSize.Load()-uint64(b+848+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+848))) = rI
	ng = 24
	rJ = *(*int64)(unsafe.Add(a, uint64(p+ng)))
	if !guarded && uint64(b+856)|(m.MemSize.Load()-uint64(b+856+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+856))) = rJ
	rK = *(*int64)(unsafe.Add(a, uint64(v)))
	*(*int64)(unsafe.Add(a, uint64(b+808))) = rK
	rL = *(*int64)(unsafe.Add(a, uint64(e+16)))
	*(*int64)(unsafe.Add(a, uint64(b+816))) = rL
	rM = *(*int64)(unsafe.Add(a, uint64(e+ng)))
	*(*int64)(unsafe.Add(a, uint64(b+824))) = rM
	*(*int64)(unsafe.Add(a, uint64(b)+840)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+832)) = f
	*(*int64)(unsafe.Add(a, uint64(b)+800)) = d
	be = g5 << 1 & -8
	d3 = be + (b - -64)
	if guarded && uint64(b+800+be) >= m.MaxMem || !guarded && uint64(b+800+be)|(m.MemSize.Load()-uint64(b+800+be+8)) >= 1<<48 {
		panic(oob{})
	}
	rN = *(*int64)(unsafe.Add(a, uint64(b+800+be)))
	fp = g4 & 48
	n9 = 65535
	if guarded && uint64(b+832+be) >= m.MaxMem || !guarded && uint64(b+832+be)|(m.MemSize.Load()-uint64(b+832+be+8)) >= 1<<48 {
		panic(oob{})
	}
	rO = *(*int64)(unsafe.Add(a, uint64(b+832+be)))
	if base.I32_wrap_i64(int64(uint64(rN)>>(uint(fp)%64)))&n9 == base.I32_wrap_i64(int64(uint64(rO)>>(uint(fp)%64)))&n9 {
		goto dh
	}
	jE = 0
di:
	if guarded && uint64(d3) >= m.MaxMem || !guarded && uint64(d3)|(m.MemSize.Load()-uint64(d3+8)) >= 1<<48 {
		panic(oob{})
	}
	rP = *(*int64)(unsafe.Add(a, uint64(d3)))
	*(*int64)(unsafe.Add(a, uint64(d3))) = jE<<(uint(fp)%64) | rP&(int64(65535)<<(uint(fp)%64)^-1)
	jF = g5 + 1
	if int64(uint64(D)>>1) != jF {
		g4 = g4 + 16
		g5 = jF
		goto dg
	}
	X = h + base.I64_extend_i32_u(i)&15<<5
	rQ = *(*int64)(unsafe.Add(a, uint64(b)+72))
	if guarded && uint64(X) >= m.MaxMem || !guarded && uint64(X)|(m.MemSize.Load()-uint64(X+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(X)+8)) = rQ
	rR = *(*int64)(unsafe.Add(a, uint64(b)+64))
	*(*int64)(unsafe.Add(a, uint64(X))) = rR
	if 0 <= q {
		goto a
	}
	cv = X + 16
	if j == 0 {
		goto dj
	}
	rS = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(cv)|(m.MemSize.Load()-uint64(cv+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cv))) = rS
	rT = *(*int64)(unsafe.Add(a, uint64(b+88)))
	if !guarded && uint64(X+24)|(m.MemSize.Load()-uint64(X+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(X+24))) = rT
	goto a
E:
	jz = 0
	g2 = jz
	g3 = jz
dk:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	rw = *(*int64)(unsafe.Add(a, uint64(t)))
	if !guarded && uint64(b+784)|(m.MemSize.Load()-uint64(b+784+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+784))) = rw
	nf = 24
	rx = *(*int64)(unsafe.Add(a, uint64(p+nf)))
	if !guarded && uint64(b+792)|(m.MemSize.Load()-uint64(b+792+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+792))) = rx
	ry = *(*int64)(unsafe.Add(a, uint64(v)))
	*(*int64)(unsafe.Add(a, uint64(b+744))) = ry
	rz = *(*int64)(unsafe.Add(a, uint64(e+16)))
	*(*int64)(unsafe.Add(a, uint64(b+752))) = rz
	rA = *(*int64)(unsafe.Add(a, uint64(e+nf)))
	*(*int64)(unsafe.Add(a, uint64(b+760))) = rA
	*(*int64)(unsafe.Add(a, uint64(b)+776)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+768)) = f
	*(*int64)(unsafe.Add(a, uint64(b)+736)) = d
	bd = g2 & -8
	d2 = bd + (b - -64)
	if guarded && uint64(b+736+bd) >= m.MaxMem || !guarded && uint64(b+736+bd)|(m.MemSize.Load()-uint64(b+736+bd+8)) >= 1<<48 {
		panic(oob{})
	}
	rB = *(*int64)(unsafe.Add(a, uint64(b+736+bd)))
	fo = g3 & 56
	n8 = 255
	if guarded && uint64(b+768+bd) >= m.MaxMem || !guarded && uint64(b+768+bd)|(m.MemSize.Load()-uint64(b+768+bd+8)) >= 1<<48 {
		panic(oob{})
	}
	rC = *(*int64)(unsafe.Add(a, uint64(b+768+bd)))
	if base.I32_wrap_i64(int64(uint64(rB)>>(uint(fo)%64)))&n8 == base.I32_wrap_i64(int64(uint64(rC)>>(uint(fo)%64)))&n8 {
		goto dl
	}
	jA = 0
dm:
	if guarded && uint64(d2) >= m.MaxMem || !guarded && uint64(d2)|(m.MemSize.Load()-uint64(d2+8)) >= 1<<48 {
		panic(oob{})
	}
	rD = *(*int64)(unsafe.Add(a, uint64(d2)))
	*(*int64)(unsafe.Add(a, uint64(d2))) = jA<<(uint(fo)%64) | rD&(int64(255)<<(uint(fo)%64)^-1)
	jB = g2 + 1
	if D != jB {
		g2 = jB
		g3 = g3 + 8
		goto dk
	}
	W = h + base.I64_extend_i32_u(i)&15<<5
	rE = *(*int64)(unsafe.Add(a, uint64(b)+72))
	if guarded && uint64(W) >= m.MaxMem || !guarded && uint64(W)|(m.MemSize.Load()-uint64(W+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(W)+8)) = rE
	rF = *(*int64)(unsafe.Add(a, uint64(b)+64))
	*(*int64)(unsafe.Add(a, uint64(W))) = rF
	if 0 <= q {
		goto a
	}
	cu = W + 16
	if j == 0 {
		goto dn
	}
	rG = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(cu)|(m.MemSize.Load()-uint64(cu+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cu))) = rG
	rH = *(*int64)(unsafe.Add(a, uint64(b+88)))
	if !guarded && uint64(W+24)|(m.MemSize.Load()-uint64(W+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(W+24))) = rH
	goto a
D:
	if guarded {
		if uint64(C)+uint64(_consts[23]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(C)+uint64(_consts[22]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(C)+uint64(_consts[24]) >= m.MaxMem {
			panic(oob{})
		}
	}
	d1 = 0
do:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cq = b - -64 + d1
	cr = d1 + b
	if !guarded && uint64(cr)|(m.MemSize.Load()-uint64(cr+8)) >= 1<<48 {
		panic(oob{})
	}
	ro = *(*int64)(unsafe.Add(a, uint64(cr)))
	cs = b + 32 + d1
	if !guarded && uint64(cs)|(m.MemSize.Load()-uint64(cs+8)) >= 1<<48 {
		panic(oob{})
	}
	rp = *(*int64)(unsafe.Add(a, uint64(cs)))
	if !guarded && uint64(cq)|(m.MemSize.Load()-uint64(cq+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cq))) = ro - rp
	bc = 8
	if !guarded && uint64(cr+bc)|(m.MemSize.Load()-uint64(cr+bc+8)) >= 1<<48 {
		panic(oob{})
	}
	rq = *(*int64)(unsafe.Add(a, uint64(cr+bc)))
	if !guarded && uint64(cs+bc)|(m.MemSize.Load()-uint64(cs+bc+8)) >= 1<<48 {
		panic(oob{})
	}
	rr = *(*int64)(unsafe.Add(a, uint64(cs+bc)))
	if !guarded && uint64(cq+bc)|(m.MemSize.Load()-uint64(cq+bc+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cq+bc))) = rq - rr
	jx = d1 + 16
	if R<<3 != jx {
		d1 = jx
		goto do
	}
	V = h + base.I64_extend_i32_u(i)&15<<5
	rs = *(*int64)(unsafe.Add(a, uint64(b)+72))
	if guarded && uint64(V) >= m.MaxMem || !guarded && uint64(V)|(m.MemSize.Load()-uint64(V+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(V)+8)) = rs
	rt = *(*int64)(unsafe.Add(a, uint64(b)+64))
	*(*int64)(unsafe.Add(a, uint64(V))) = rt
	if 0 <= q {
		goto a
	}
	ct = V + 16
	if j == 0 {
		goto dp
	}
	ru = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(ct)|(m.MemSize.Load()-uint64(ct+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ct))) = ru
	rv = *(*int64)(unsafe.Add(a, uint64(b+88)))
	if !guarded && uint64(V+24)|(m.MemSize.Load()-uint64(V+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(V+24))) = rv
	goto a
C:
	js = 0
	g0 = js
	g1 = js
dq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	rc = *(*int64)(unsafe.Add(a, uint64(t)))
	if !guarded && uint64(b+720)|(m.MemSize.Load()-uint64(b+720+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+720))) = rc
	ne = 24
	rd = *(*int64)(unsafe.Add(a, uint64(p+ne)))
	if !guarded && uint64(b+728)|(m.MemSize.Load()-uint64(b+728+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+728))) = rd
	re = *(*int64)(unsafe.Add(a, uint64(v)))
	*(*int64)(unsafe.Add(a, uint64(b+680))) = re
	rf = *(*int64)(unsafe.Add(a, uint64(e+16)))
	*(*int64)(unsafe.Add(a, uint64(b+688))) = rf
	rg = *(*int64)(unsafe.Add(a, uint64(e+ne)))
	*(*int64)(unsafe.Add(a, uint64(b+696))) = rg
	*(*int64)(unsafe.Add(a, uint64(b)+712)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+704)) = f
	*(*int64)(unsafe.Add(a, uint64(b)+672)) = d
	bb = g0 << 2 & -8
	d0 = bb + (b - -64)
	if guarded && uint64(b+672+bb) >= m.MaxMem || !guarded && uint64(b+672+bb)|(m.MemSize.Load()-uint64(b+672+bb+8)) >= 1<<48 {
		panic(oob{})
	}
	rh = *(*int64)(unsafe.Add(a, uint64(b+672+bb)))
	jt = 32
	fn = g1 & jt
	if guarded && uint64(b+704+bb) >= m.MaxMem || !guarded && uint64(b+704+bb)|(m.MemSize.Load()-uint64(b+704+bb+8)) >= 1<<48 {
		panic(oob{})
	}
	ri = *(*int64)(unsafe.Add(a, uint64(b+704+bb)))
	ju = 4294967295
	if guarded && uint64(d0) >= m.MaxMem || !guarded && uint64(d0)|(m.MemSize.Load()-uint64(d0+8)) >= 1<<48 {
		panic(oob{})
	}
	rj = *(*int64)(unsafe.Add(a, uint64(d0)))
	*(*int64)(unsafe.Add(a, uint64(d0))) = (int64(uint64(rh)>>(uint(fn)%64))-int64(uint64(ri)>>(uint(fn)%64)))&ju<<(uint(fn)%64) | rj&(ju<<(uint(fn)%64)^-1)
	jv = g0 + 1
	if Q != jv {
		g0 = jv
		g1 = g1 + jt
		goto dq
	}
	U = h + base.I64_extend_i32_u(i)&15<<5
	rk = *(*int64)(unsafe.Add(a, uint64(b)+72))
	if guarded && uint64(U) >= m.MaxMem || !guarded && uint64(U)|(m.MemSize.Load()-uint64(U+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(U)+8)) = rk
	rl = *(*int64)(unsafe.Add(a, uint64(b)+64))
	*(*int64)(unsafe.Add(a, uint64(U))) = rl
	if 0 <= q {
		goto a
	}
	cp = U + 16
	if j == 0 {
		goto dr
	}
	rm = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(cp)|(m.MemSize.Load()-uint64(cp+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cp))) = rm
	rn = *(*int64)(unsafe.Add(a, uint64(b+88)))
	if !guarded && uint64(U+24)|(m.MemSize.Load()-uint64(U+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(U+24))) = rn
	goto a
B:
	jp = int64(uint64(D) >> 1)
	if G == 0 {
		goto bd
	}
	jq = 0
	gY = jq
	gZ = jq
ds:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	q4 = *(*int64)(unsafe.Add(a, uint64(t)))
	if !guarded && uint64(b+656)|(m.MemSize.Load()-uint64(b+656+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+656))) = q4
	nd = 24
	q5 = *(*int64)(unsafe.Add(a, uint64(p+nd)))
	if !guarded && uint64(b+664)|(m.MemSize.Load()-uint64(b+664+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+664))) = q5
	q6 = *(*int64)(unsafe.Add(a, uint64(v)))
	*(*int64)(unsafe.Add(a, uint64(b+616))) = q6
	q7 = *(*int64)(unsafe.Add(a, uint64(e+16)))
	*(*int64)(unsafe.Add(a, uint64(b+624))) = q7
	q8 = *(*int64)(unsafe.Add(a, uint64(e+nd)))
	*(*int64)(unsafe.Add(a, uint64(b+632))) = q8
	*(*int64)(unsafe.Add(a, uint64(b)+648)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+640)) = f
	*(*int64)(unsafe.Add(a, uint64(b)+608)) = d
	ba = int64(uint64(gZ)>>2) << 3
	if guarded && uint64(ba+(b+640)) >= m.MaxMem || !guarded && uint64(ba+(b+640))|(m.MemSize.Load()-uint64(ba+(b+640)+8)) >= 1<<48 {
		panic(oob{})
	}
	q9 = *(*int64)(unsafe.Add(a, uint64(ba+(b+640))))
	fm = gY & 48
	nY = base.I32_wrap_i64(int64(uint64(q9) >> (uint(fm) % 64)))
	if guarded && uint64(b+608+ba) >= m.MaxMem || !guarded && uint64(b+608+ba)|(m.MemSize.Load()-uint64(b+608+ba+8)) >= 1<<48 {
		panic(oob{})
	}
	ra = *(*int64)(unsafe.Add(a, uint64(b+608+ba)))
	nZ = base.I32_wrap_i64(int64(uint64(ra) >> (uint(fm) % 64)))
	dZ = b - -64 + ba
	if guarded && uint64(dZ) >= m.MaxMem || !guarded && uint64(dZ)|(m.MemSize.Load()-uint64(dZ+8)) >= 1<<48 {
		panic(oob{})
	}
	rb = *(*int64)(unsafe.Add(a, uint64(dZ)))
	if G == 2 {
		goto dt
	}
	n3 = 65535
	n4 = nZ & n3
	n5 = n4 - nY&n3
	if uint32(n5) <= uint32(n4) {
		goto du
	}
	n6 = 0
dv:
	n7 = n6
dw:
	*(*int64)(unsafe.Add(a, uint64(dZ))) = rb&(int64(65535)<<(uint(fm)%64)^-1) | base.I64_extend_i32_u(n7)&65535<<(uint(fm)%64)
	jr = gZ + 1
	if jp != jr {
		gY = gY + 16
		gZ = jr
		goto ds
	}
	goto g
z:
	if guarded {
		if uint64(C)+uint64(_consts[22]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(C)+uint64(_consts[23]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(C)+uint64(_consts[24]) >= m.MaxMem {
			panic(oob{})
		}
	}
	dY = 0
dx:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cl = b - -64 + dY
	cm = b + 32 + dY
	if !guarded && uint64(cm)|(m.MemSize.Load()-uint64(cm+8)) >= 1<<48 {
		panic(oob{})
	}
	qW = *(*int64)(unsafe.Add(a, uint64(cm)))
	cn = dY + b
	if !guarded && uint64(cn)|(m.MemSize.Load()-uint64(cn+8)) >= 1<<48 {
		panic(oob{})
	}
	qX = *(*int64)(unsafe.Add(a, uint64(cn)))
	if !guarded && uint64(cl)|(m.MemSize.Load()-uint64(cl+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cl))) = qW + qX
	a9 = 8
	if !guarded && uint64(cm+a9)|(m.MemSize.Load()-uint64(cm+a9+8)) >= 1<<48 {
		panic(oob{})
	}
	qY = *(*int64)(unsafe.Add(a, uint64(cm+a9)))
	if !guarded && uint64(cn+a9)|(m.MemSize.Load()-uint64(cn+a9+8)) >= 1<<48 {
		panic(oob{})
	}
	qZ = *(*int64)(unsafe.Add(a, uint64(cn+a9)))
	if !guarded && uint64(cl+a9)|(m.MemSize.Load()-uint64(cl+a9+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cl+a9))) = qY + qZ
	jn = dY + 16
	if R<<3 != jn {
		dY = jn
		goto dx
	}
	T = h + base.I64_extend_i32_u(i)&15<<5
	q0 = *(*int64)(unsafe.Add(a, uint64(b)+72))
	if guarded && uint64(T) >= m.MaxMem || !guarded && uint64(T)|(m.MemSize.Load()-uint64(T+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(T)+8)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint64(b)+64))
	*(*int64)(unsafe.Add(a, uint64(T))) = q1
	if 0 <= q {
		goto a
	}
	co = T + 16
	if j == 0 {
		goto dy
	}
	q2 = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(co)|(m.MemSize.Load()-uint64(co+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(co))) = q2
	q3 = *(*int64)(unsafe.Add(a, uint64(b+88)))
	if !guarded && uint64(T+24)|(m.MemSize.Load()-uint64(T+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(T+24))) = q3
	goto a
y:
	ji = 0
	gW = ji
	gX = ji
dz:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	qK = *(*int64)(unsafe.Add(a, uint64(v)))
	if !guarded && uint64(b+360)|(m.MemSize.Load()-uint64(b+360+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+360))) = qK
	qL = *(*int64)(unsafe.Add(a, uint64(e+16)))
	if !guarded && uint64(b+368)|(m.MemSize.Load()-uint64(b+368+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+368))) = qL
	nc = 24
	qM = *(*int64)(unsafe.Add(a, uint64(e+nc)))
	if !guarded && uint64(b+376)|(m.MemSize.Load()-uint64(b+376+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+376))) = qM
	qN = *(*int64)(unsafe.Add(a, uint64(t)))
	if !guarded && uint64(b+400)|(m.MemSize.Load()-uint64(b+400+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+400))) = qN
	qO = *(*int64)(unsafe.Add(a, uint64(p+nc)))
	if !guarded && uint64(b+408)|(m.MemSize.Load()-uint64(b+408+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+408))) = qO
	*(*int64)(unsafe.Add(a, uint64(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint64(b)+392)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+384)) = f
	a8 = gW << 2 & -8
	dX = a8 + (b - -64)
	if guarded && uint64(b+384+a8) >= m.MaxMem || !guarded && uint64(b+384+a8)|(m.MemSize.Load()-uint64(b+384+a8+8)) >= 1<<48 {
		panic(oob{})
	}
	qP = *(*int64)(unsafe.Add(a, uint64(b+384+a8)))
	jj = 32
	fl = gX & jj
	if guarded && uint64(b+352+a8) >= m.MaxMem || !guarded && uint64(b+352+a8)|(m.MemSize.Load()-uint64(b+352+a8+8)) >= 1<<48 {
		panic(oob{})
	}
	qQ = *(*int64)(unsafe.Add(a, uint64(b+352+a8)))
	jk = 4294967295
	if guarded && uint64(dX) >= m.MaxMem || !guarded && uint64(dX)|(m.MemSize.Load()-uint64(dX+8)) >= 1<<48 {
		panic(oob{})
	}
	qR = *(*int64)(unsafe.Add(a, uint64(dX)))
	*(*int64)(unsafe.Add(a, uint64(dX))) = (int64(uint64(qP)>>(uint(fl)%64))+int64(uint64(qQ)>>(uint(fl)%64)))&jk<<(uint(fl)%64) | qR&(jk<<(uint(fl)%64)^-1)
	jl = gW + 1
	if Q != jl {
		gW = jl
		gX = gX + jj
		goto dz
	}
	S = h + base.I64_extend_i32_u(i)&15<<5
	qS = *(*int64)(unsafe.Add(a, uint64(b)+72))
	if guarded && uint64(S) >= m.MaxMem || !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(S)+8)) = qS
	qT = *(*int64)(unsafe.Add(a, uint64(b)+64))
	*(*int64)(unsafe.Add(a, uint64(S))) = qT
	if 0 <= q {
		goto a
	}
	ck = S + 16
	if j == 0 {
		goto dA
	}
	qU = *(*int64)(unsafe.Add(a, uint64(r)))
	if !guarded && uint64(ck)|(m.MemSize.Load()-uint64(ck+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ck))) = qU
	qV = *(*int64)(unsafe.Add(a, uint64(b+88)))
	if !guarded && uint64(S+24)|(m.MemSize.Load()-uint64(S+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(S+24))) = qV
	goto a
x:
	jf = int64(uint64(D) >> 1)
	if G == 0 {
		goto ba
	}
	jg = 0
	gU = jg
	gV = jg
dB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	qC = *(*int64)(unsafe.Add(a, uint64(t)))
	if !guarded && uint64(b+336)|(m.MemSize.Load()-uint64(b+336+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+336))) = qC
	nb = 24
	qD = *(*int64)(unsafe.Add(a, uint64(p+nb)))
	if !guarded && uint64(b+344)|(m.MemSize.Load()-uint64(b+344+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+344))) = qD
	qE = *(*int64)(unsafe.Add(a, uint64(v)))
	*(*int64)(unsafe.Add(a, uint64(b+296))) = qE
	qF = *(*int64)(unsafe.Add(a, uint64(e+16)))
	*(*int64)(unsafe.Add(a, uint64(b+304))) = qF
	qG = *(*int64)(unsafe.Add(a, uint64(e+nb)))
	*(*int64)(unsafe.Add(a, uint64(b+312))) = qG
	*(*int64)(unsafe.Add(a, uint64(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint64(b)+288)) = d
	a7 = int64(uint64(gV)>>2) << 3
	if guarded && uint64(a7+(b+320)) >= m.MaxMem || !guarded && uint64(a7+(b+320))|(m.MemSize.Load()-uint64(a7+(b+320)+8)) >= 1<<48 {
		panic(oob{})
	}
	qH = *(*int64)(unsafe.Add(a, uint64(a7+(b+320))))
	fk = gU & 48
	nQ = base.I32_wrap_i64(int64(uint64(qH) >> (uint(fk) % 64)))
	if guarded && uint64(b+288+a7) >= m.MaxMem || !guarded && uint64(b+288+a7)|(m.MemSize.Load()-uint64(b+288+a7+8)) >= 1<<48 {
		panic(oob{})
	}
	qI = *(*int64)(unsafe.Add(a, uint64(b+288+a7)))
	nR = base.I32_wrap_i64(int64(uint64(qI) >> (uint(fk) % 64)))
	dW = b - -64 + a7
	if guarded && uint64(dW) >= m.MaxMem || !guarded && uint64(dW)|(m.MemSize.Load()-uint64(dW+8)) >= 1<<48 {
		panic(oob{})
	}
	qJ = *(*int64)(unsafe.Add(a, uint64(dW)))
	if G == 2 {
		goto dC
	}
	gl = 65535
	nV = nR&gl + nQ&gl
	if uint32(gl) <= uint32(nV) {
		goto dD
	}
	nW = nV
dE:
	nX = nW
dF:
	*(*int64)(unsafe.Add(a, uint64(dW))) = qJ&(int64(65535)<<(uint(fk)%64)^-1) | base.I64_extend_i32_u(nX)&65535<<(uint(fk)%64)
	jh = gV + 1
	if jf != jh {
		gU = gU + 16
		gV = jh
		goto dB
	}
	goto f
w:
	if G == 0 {
		goto a7
	}
	jd = 0
	gS = jd
	gT = jd
dG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	qu = *(*int64)(unsafe.Add(a, uint64(t)))
	if !guarded && uint64(b+208)|(m.MemSize.Load()-uint64(b+208+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+208))) = qu
	na = 24
	qv = *(*int64)(unsafe.Add(a, uint64(p+na)))
	if !guarded && uint64(b+216)|(m.MemSize.Load()-uint64(b+216+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+216))) = qv
	qw = *(*int64)(unsafe.Add(a, uint64(v)))
	*(*int64)(unsafe.Add(a, uint64(b+168))) = qw
	qx = *(*int64)(unsafe.Add(a, uint64(e+16)))
	*(*int64)(unsafe.Add(a, uint64(b+176))) = qx
	qy = *(*int64)(unsafe.Add(a, uint64(e+na)))
	*(*int64)(unsafe.Add(a, uint64(b+184))) = qy
	*(*int64)(unsafe.Add(a, uint64(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint64(b)+160)) = d
	a6 = gT & -8
	if guarded && uint64(a6+(b+192)) >= m.MaxMem || !guarded && uint64(a6+(b+192))|(m.MemSize.Load()-uint64(a6+(b+192)+8)) >= 1<<48 {
		panic(oob{})
	}
	qz = *(*int64)(unsafe.Add(a, uint64(a6+(b+192))))
	fj = gS & 56
	nI = base.I32_wrap_i64(int64(uint64(qz) >> (uint(fj) % 64)))
	if guarded && uint64(b+160+a6) >= m.MaxMem || !guarded && uint64(b+160+a6)|(m.MemSize.Load()-uint64(b+160+a6+8)) >= 1<<48 {
		panic(oob{})
	}
	qA = *(*int64)(unsafe.Add(a, uint64(b+160+a6)))
	nJ = base.I32_wrap_i64(int64(uint64(qA) >> (uint(fj) % 64)))
	dV = b - -64 + a6
	if guarded && uint64(dV) >= m.MaxMem || !guarded && uint64(dV)|(m.MemSize.Load()-uint64(dV+8)) >= 1<<48 {
		panic(oob{})
	}
	qB = *(*int64)(unsafe.Add(a, uint64(dV)))
	if G == 2 {
		goto dH
	}
	gk = 255
	nN = nJ&gk + nI&gk
	if uint32(gk) <= uint32(nN) {
		goto dI
	}
	nO = nN
dJ:
	nP = nO
dK:
	*(*int64)(unsafe.Add(a, uint64(dV))) = qB&(int64(255)<<(uint(fj)%64)^-1) | base.I64_extend_i32_u(nP)&255<<(uint(fj)%64)
	je = gT + 1
	if D != je {
		gS = gS + 8
		gT = je
		goto dG
	}
	goto e
r:
	if G != 0 {
		goto dL
	}
	w = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+472)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+464)) = w
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+504)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+496)) = w
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+536)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+528)) = w
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+568)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+560)) = w
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+600)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+592)) = w
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+632)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+624)) = w
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+664)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+656)) = w
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+696)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+688)) = w
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+728)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+720)) = w
	*(*int64)(unsafe.Add(a, uint64(l0+472))) = w
	*(*int64)(unsafe.Add(a, uint64(l0+504))) = w
	*(*int64)(unsafe.Add(a, uint64(l0+536))) = w
	*(*int64)(unsafe.Add(a, uint64(l0+568))) = w
	*(*int64)(unsafe.Add(a, uint64(l0+600))) = w
	*(*int64)(unsafe.Add(a, uint64(l0+632))) = w
	*(*int64)(unsafe.Add(a, uint64(l0+664))) = w
	*(*int64)(unsafe.Add(a, uint64(l0+696))) = w
	if !guarded && uint64(l0+728)|(m.MemSize.Load()-uint64(l0+728+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+728))) = w
	if !guarded && uint64(l0+760)|(m.MemSize.Load()-uint64(l0+760+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+760))) = w
	*(*int64)(unsafe.Add(a, uint64(l0)+752)) = w
	if !guarded && uint64(l0+792)|(m.MemSize.Load()-uint64(l0+792+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+792))) = w
	*(*int64)(unsafe.Add(a, uint64(l0)+784)) = w
	if !guarded && uint64(l0+824)|(m.MemSize.Load()-uint64(l0+824+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+824))) = w
	*(*int64)(unsafe.Add(a, uint64(l0)+816)) = w
	if !guarded && uint64(l0+856)|(m.MemSize.Load()-uint64(l0+856+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+856))) = w
	*(*int64)(unsafe.Add(a, uint64(l0)+848)) = w
	if !guarded && uint64(l0+888)|(m.MemSize.Load()-uint64(l0+888+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+888))) = w
	*(*int64)(unsafe.Add(a, uint64(l0)+880)) = w
	if !guarded && uint64(l0+920)|(m.MemSize.Load()-uint64(l0+920+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+920))) = w
	*(*int64)(unsafe.Add(a, uint64(l0)+912)) = w
	if !guarded && uint64(l0+952)|(m.MemSize.Load()-uint64(l0+952+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+952))) = w
	*(*int64)(unsafe.Add(a, uint64(l0)+944)) = w
	goto a
as:
	switch base.I32_wrap_i64(base.I64_extend_i32_u(G)&7) - 1 {
	case 0:
		goto aM
	case 1:
		goto aN
	case 2:
		goto aO
	case 3:
		goto aP
	case 4:
		goto aQ
	case 5:
		goto aR
	case 6:
		goto aS
	default:
		goto aL
	}
dL:
	base.MemoryFill64(m, h, int32(0), int64(512))
	goto a
dH:
	nK = 127
	nL = base.I32_extend8_s(nJ) + base.I32_extend8_s(nI)
	if nK <= nL {
		goto dM
	}
	iq = nL
dN:
	if iq <= -128 {
		goto dO
	}
	nM = iq
dP:
	nP = nM
	goto dK
dM:
	iq = nK
	goto dN
dO:
	nM = -128
	goto dP
dI:
	nO = gk
	goto dJ
dC:
	nS = 32767
	nT = base.I32_extend16_s(nR) + base.I32_extend16_s(nQ)
	if nS <= nT {
		goto dQ
	}
	ir = nT
dR:
	if ir <= -32768 {
		goto dS
	}
	nU = ir
dT:
	nX = nU
	goto dF
dQ:
	ir = nS
	goto dR
dS:
	nU = -32768
	goto dT
dD:
	nW = gl
	goto dE
dA:
	jm = 0
	if !guarded && uint64(ck)|(m.MemSize.Load()-uint64(ck+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ck))) = jm
	if !guarded && uint64(S+24)|(m.MemSize.Load()-uint64(S+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(S+24))) = jm
	goto a
dy:
	jo = 0
	if !guarded && uint64(co)|(m.MemSize.Load()-uint64(co+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(co))) = jo
	if !guarded && uint64(T+24)|(m.MemSize.Load()-uint64(T+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(T+24))) = jo
	goto a
dt:
	n0 = 32767
	n1 = base.I32_extend16_s(nZ) - base.I32_extend16_s(nY)
	if n0 <= n1 {
		goto dU
	}
	is = n1
dV:
	if is <= -32768 {
		goto dW
	}
	n2 = is
dX:
	n7 = n2
	goto dw
dU:
	is = n0
	goto dV
dW:
	n2 = -32768
	goto dX
du:
	n6 = n5
	goto dv
dr:
	jw = 0
	if !guarded && uint64(cp)|(m.MemSize.Load()-uint64(cp+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cp))) = jw
	if !guarded && uint64(U+24)|(m.MemSize.Load()-uint64(U+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(U+24))) = jw
	goto a
dp:
	jy = 0
	if !guarded && uint64(ct)|(m.MemSize.Load()-uint64(ct+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ct))) = jy
	if !guarded && uint64(V+24)|(m.MemSize.Load()-uint64(V+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(V+24))) = jy
	goto a
dl:
	jA = 255
	goto dm
dn:
	jC = 0
	if !guarded && uint64(cu)|(m.MemSize.Load()-uint64(cu+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cu))) = jC
	if !guarded && uint64(W+24)|(m.MemSize.Load()-uint64(W+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(W+24))) = jC
	goto a
dh:
	jE = 65535
	goto di
dj:
	jG = 0
	if !guarded && uint64(cv)|(m.MemSize.Load()-uint64(cv+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cv))) = jG
	if !guarded && uint64(X+24)|(m.MemSize.Load()-uint64(X+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(X+24))) = jG
	goto a
dd:
	jI = 4294967295
	goto de
df:
	jK = 0
	if !guarded && uint64(cw)|(m.MemSize.Load()-uint64(cw+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cw))) = jK
	if !guarded && uint64(Y+24)|(m.MemSize.Load()-uint64(Y+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(Y+24))) = jK
	goto a
c7:
	jL = -1
	goto c8
c9:
	jM = -1
	goto da
db:
	jO = 0
	if !guarded && uint64(cA)|(m.MemSize.Load()-uint64(cA+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cA))) = jO
	if !guarded && uint64(Z+24)|(m.MemSize.Load()-uint64(Z+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(Z+24))) = jO
	goto a
c3:
	jQ = 255
	goto c4
c5:
	jS = 0
	if !guarded && uint64(cB)|(m.MemSize.Load()-uint64(cB+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cB))) = jS
	if !guarded && uint64(aa+24)|(m.MemSize.Load()-uint64(aa+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aa+24))) = jS
	goto a
cZ:
	jU = 65535
	goto c0
c1:
	jW = 0
	if !guarded && uint64(cC)|(m.MemSize.Load()-uint64(cC+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cC))) = jW
	if !guarded && uint64(ab+24)|(m.MemSize.Load()-uint64(ab+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ab+24))) = jW
	goto a
cV:
	jY = 4294967295
	goto cW
cX:
	j0 = 0
	if !guarded && uint64(cD)|(m.MemSize.Load()-uint64(cD+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cD))) = j0
	if !guarded && uint64(ac+24)|(m.MemSize.Load()-uint64(ac+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ac+24))) = j0
	goto a
cP:
	j1 = -1
	goto cQ
cR:
	j2 = -1
	goto cS
cT:
	j4 = 0
	if !guarded && uint64(cH)|(m.MemSize.Load()-uint64(cH+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cH))) = j4
	if !guarded && uint64(ad+24)|(m.MemSize.Load()-uint64(ad+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ad+24))) = j4
	goto a
cL:
	od = ob
	goto cM
cN:
	j7 = 0
	if !guarded && uint64(cI)|(m.MemSize.Load()-uint64(cI+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cI))) = j7
	if !guarded && uint64(ae+24)|(m.MemSize.Load()-uint64(ae+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ae+24))) = j7
	goto a
cH:
	oh = of
	goto cI
cJ:
	ka = 0
	if !guarded && uint64(cJ)|(m.MemSize.Load()-uint64(cJ+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cJ))) = ka
	if !guarded && uint64(af+24)|(m.MemSize.Load()-uint64(af+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(af+24))) = ka
	goto a
cD:
	ok = oi
	goto cE
cF:
	ke = 0
	if !guarded && uint64(cK)|(m.MemSize.Load()-uint64(cK+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cK))) = ke
	if !guarded && uint64(ag+24)|(m.MemSize.Load()-uint64(ag+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ag+24))) = ke
	goto a
cz:
	on = ol
	goto cA
cB:
	ki = 0
	if !guarded && uint64(cL)|(m.MemSize.Load()-uint64(cL+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cL))) = ki
	if !guarded && uint64(ah+24)|(m.MemSize.Load()-uint64(ah+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ah+24))) = ki
	goto a
cv:
	oq = oo
	goto cw
cx:
	km = 0
	if !guarded && uint64(cM)|(m.MemSize.Load()-uint64(cM+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cM))) = km
	if !guarded && uint64(ai+24)|(m.MemSize.Load()-uint64(ai+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ai+24))) = km
	goto a
cr:
	ot = or
	goto cs
ct:
	kq = 0
	if !guarded && uint64(cN)|(m.MemSize.Load()-uint64(cN+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cN))) = kq
	if !guarded && uint64(aj+24)|(m.MemSize.Load()-uint64(aj+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aj+24))) = kq
	goto a
cn:
	ow = ou
	goto co
cp:
	kt = 0
	if !guarded && uint64(cO)|(m.MemSize.Load()-uint64(cO+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cO))) = kt
	if !guarded && uint64(ak+24)|(m.MemSize.Load()-uint64(ak+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ak+24))) = kt
	goto a
cj:
	oz = ox
	goto ck
cl:
	kw = 0
	if !guarded && uint64(cP)|(m.MemSize.Load()-uint64(cP+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cP))) = kw
	if !guarded && uint64(al+24)|(m.MemSize.Load()-uint64(al+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(al+24))) = kw
	goto a
cf:
	oC = oA
	goto cg
ch:
	kz = 0
	if !guarded && uint64(cQ)|(m.MemSize.Load()-uint64(cQ+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cQ))) = kz
	if !guarded && uint64(am+24)|(m.MemSize.Load()-uint64(am+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(am+24))) = kz
	goto a
cb:
	oF = oD
	goto cc
cd:
	kC = 0
	if !guarded && uint64(cR)|(m.MemSize.Load()-uint64(cR+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cR))) = kC
	if !guarded && uint64(an+24)|(m.MemSize.Load()-uint64(an+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(an+24))) = kC
	goto a
b8:
	oI = 0
	goto b9
b2:
	uY = *(*int64)(unsafe.Add(a, uint64(v)))
	if !guarded && uint64(fE)|(m.MemSize.Load()-uint64(fE+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(fE))) = uY
	uZ = *(*int64)(unsafe.Add(a, uint64(e+24)))
	if !guarded && uint64(b+1848)|(m.MemSize.Load()-uint64(b+1848+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1848))) = uZ
	u0 = *(*int64)(unsafe.Add(a, uint64(e+16)))
	*(*int64)(unsafe.Add(a, uint64(b+1840))) = u0
	*(*int64)(unsafe.Add(a, uint64(b)+1824)) = d
	if guarded && uint64(b+1824+cT&8) >= m.MaxMem || !guarded && uint64(b+1824+cT&8)|(m.MemSize.Load()-uint64(b+1824+cT&8+8)) >= 1<<48 {
		panic(oob{})
	}
	u1 = *(*int64)(unsafe.Add(a, uint64(b+1824+cT&8)))
	kH = int64(uint64(u1)>>(uint(cT<<3)%64)) & 255
	goto b3
b4:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1832)) >= 1<<48 {
		panic(oob{})
	}
	u3 = *(*int64)(unsafe.Add(a, uint64(b)+1824))
	kJ = 0
	hB = kJ
	hC = kJ
	kK = u3
dY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	u4 = *(*int64)(unsafe.Add(a, uint64(t)))
	*(*int64)(unsafe.Add(a, uint64(fF))) = u4
	u5 = *(*int64)(unsafe.Add(a, uint64(p+24)))
	*(*int64)(unsafe.Add(a, uint64(b+1816))) = u5
	kL = 0
	kM = 3
	el = (int64(uint64(hB)>>(uint(kM)%64)) | 2) << (uint(kM) % 64)
	if guarded && uint64(el+(b+1792)) >= m.MaxMem || !guarded && uint64(el+(b+1792))|(m.MemSize.Load()-uint64(el+(b+1792)+8)) >= 1<<48 {
		panic(oob{})
	}
	u6 = *(*int64)(unsafe.Add(a, uint64(el+(b+1792))))
	hD = hC & 56
	cU = int64(uint64(u6) >> (uint(hD) % 64))
	if cU&128 == kL {
		goto dZ
	}
	kN = kL
	hE = kK
d0:
	em = b - -64 + el
	if guarded && uint64(em) >= m.MaxMem || !guarded && uint64(em)|(m.MemSize.Load()-uint64(em+8)) >= 1<<48 {
		panic(oob{})
	}
	vb = *(*int64)(unsafe.Add(a, uint64(em)))
	*(*int64)(unsafe.Add(a, uint64(em))) = vb&(int64(255)<<(uint(hD)%64)^-1) | kN<<(uint(hD)%64)
	kO = hB + 1
	if kO != 16 {
		hB = kO
		hC = hC + 8
		kK = hE
		goto dY
	}
	*(*int64)(unsafe.Add(a, uint64(b)+1800)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+1792)) = f
	*(*int64)(unsafe.Add(a, uint64(b)+1824)) = hE
	goto b5
dZ:
	u7 = *(*int64)(unsafe.Add(a, uint64(e+24)))
	if !guarded && uint64(b+1848)|(m.MemSize.Load()-uint64(b+1848+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1848))) = u7
	u8 = *(*int64)(unsafe.Add(a, uint64(e+16)))
	*(*int64)(unsafe.Add(a, uint64(b+1840))) = u8
	u9 = *(*int64)(unsafe.Add(a, uint64(v)))
	*(*int64)(unsafe.Add(a, uint64(fE))) = u9
	if guarded && uint64(b+1840+cU&8) >= m.MaxMem || !guarded && uint64(b+1840+cU&8)|(m.MemSize.Load()-uint64(b+1840+cU&8+8)) >= 1<<48 {
		panic(oob{})
	}
	va = *(*int64)(unsafe.Add(a, uint64(b+1840+cU&8)))
	kN = int64(uint64(va)>>(uint(cU<<3)%64)) & 255
	hE = d
	goto d0
b6:
	kP = 0
	if !guarded && uint64(cV)|(m.MemSize.Load()-uint64(cV+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cV))) = kP
	if !guarded && uint64(ao+24)|(m.MemSize.Load()-uint64(ao+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ao+24))) = kP
	goto a
bX:
	en = kQ
	goto bY
b0:
	kV = 0
	if !guarded && uint64(cX)|(m.MemSize.Load()-uint64(cX+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cX))) = kV
	if !guarded && uint64(ap+24)|(m.MemSize.Load()-uint64(ap+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ap+24))) = kV
	goto a
bN:
	kX = kW
	goto bO
bP:
	oK = 31
	goto bQ
bT:
	iw = iv >> (uint(oK) % 32)
	goto i
bS:
	if 31 < uint64(s) {
		goto d1
	}
	oL = int32(uint32(iv) >> (uint(iu) % 32))
d2:
	iw = oL
	goto i
d1:
	oL = 0
	goto d2
bU:
	oM = 0
	goto bV
bW:
	k0 = 0
	if !guarded && uint64(cY)|(m.MemSize.Load()-uint64(cY+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cY))) = k0
	if !guarded && uint64(aq+24)|(m.MemSize.Load()-uint64(aq+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aq+24))) = k0
	goto a
bD:
	k2 = k1
	goto bE
bF:
	oN = 15
	goto bG
bJ:
	iz = base.I32_extend16_s(iy) >> (uint(oN) % 32)
	goto h
bI:
	if 15 < uint64(s) {
		goto d3
	}
	oO = int32(uint32(iy&65535) >> (uint(ix) % 32))
d4:
	iz = oO
	goto h
d3:
	oO = 0
	goto d4
bK:
	oP = 0
	goto bL
bM:
	k5 = 0
	if !guarded && uint64(cZ)|(m.MemSize.Load()-uint64(cZ+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cZ))) = k5
	if !guarded && uint64(ar+24)|(m.MemSize.Load()-uint64(ar+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ar+24))) = k5
	goto a
bC:
	la = 0
	if !guarded && uint64(c0)|(m.MemSize.Load()-uint64(c0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c0))) = la
	if !guarded && uint64(as+24)|(m.MemSize.Load()-uint64(as+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(as+24))) = la
	goto a
bw:
	ll = lk
	goto bx
by:
	hX = 0
	if !guarded && uint64(c6)|(m.MemSize.Load()-uint64(c6+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c6))) = hX
	if !guarded && uint64(by+24)|(m.MemSize.Load()-uint64(by+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(by+24))) = hX
	*(*int64)(unsafe.Add(a, uint64(by+16))) = hX
	goto a
bv:
	lo = 0
	if !guarded && uint64(c7)|(m.MemSize.Load()-uint64(c7+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c7))) = lo
	if !guarded && uint64(av+24)|(m.MemSize.Load()-uint64(av+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(av+24))) = lo
	goto a
bt:
	lr = 0
	if !guarded && uint64(c8)|(m.MemSize.Load()-uint64(c8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c8))) = lr
	if !guarded && uint64(aw+24)|(m.MemSize.Load()-uint64(aw+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aw+24))) = lr
	goto a
br:
	lx = 0
	if !guarded && uint64(c9)|(m.MemSize.Load()-uint64(c9+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c9))) = lx
	if !guarded && uint64(ax+24)|(m.MemSize.Load()-uint64(ax+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ax+24))) = lx
	goto a
bp:
	lC = 0
	if !guarded && uint64(da)|(m.MemSize.Load()-uint64(da+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(da))) = lC
	if !guarded && uint64(ay+24)|(m.MemSize.Load()-uint64(ay+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ay+24))) = lC
	goto a
bl:
	fM = b + 1968
	h3 = *(*int64)(unsafe.Add(a, uint64(t)))
	*(*int64)(unsafe.Add(a, uint64(fM))) = h3
	aA = 8
	fN = b + 1976
	lJ = p + 24
	h4 = *(*int64)(unsafe.Add(a, uint64(lJ)))
	*(*int64)(unsafe.Add(a, uint64(fN))) = h4
	I = b + 1952
	aB = 3
	J = 2
	if guarded && uint64(I+s&aB<<(uint(J)%64)&aA) >= m.MaxMem || !guarded && uint64(I+s&aB<<(uint(J)%64)&aA)|(m.MemSize.Load()-uint64(I+s&aB<<(uint(J)%64)&aA+24)) >= 1<<48 {
		panic(oob{})
	}
	wz = *(*int64)(unsafe.Add(a, uint64(I+s&aB<<(uint(J)%64)&aA)+16))
	*(*int64)(unsafe.Add(a, uint64(fM))) = h3
	*(*int64)(unsafe.Add(a, uint64(fN))) = h4
	if guarded && uint64(I+cb&aB<<(uint(J)%64)&aA) >= m.MaxMem || !guarded && uint64(I+cb&aB<<(uint(J)%64)&aA)|(m.MemSize.Load()-uint64(I+cb&aB<<(uint(J)%64)&aA+24)) >= 1<<48 {
		panic(oob{})
	}
	wA = *(*int64)(unsafe.Add(a, uint64(I+cb&aB<<(uint(J)%64)&aA)+16))
	*(*int64)(unsafe.Add(a, uint64(fN))) = h4
	*(*int64)(unsafe.Add(a, uint64(fM))) = h3
	wB = int64(uint64(wA) >> (uint(lF) % 64))
	*(*uint32)(unsafe.Add(a, uint64(b+84))) = uint32(wB)
	*(*int64)(unsafe.Add(a, uint64(b)+1960)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+1952)) = f
	wC = int64(uint64(wz) >> (uint(lE&32) % 64))
	*(*uint32)(unsafe.Add(a, uint64(b)+80)) = uint32(wC)
	if guarded && uint64(I+int64(uint64(s)>>4)&aB<<(uint(J)%64)&aA) >= m.MaxMem || !guarded && uint64(I+int64(uint64(s)>>4)&aB<<(uint(J)%64)&aA)|(m.MemSize.Load()-uint64(I+int64(uint64(s)>>4)&aB<<(uint(J)%64)&aA+24)) >= 1<<48 {
		panic(oob{})
	}
	wD = *(*int64)(unsafe.Add(a, uint64(I+int64(uint64(s)>>4)&aB<<(uint(J)%64)&aA)+16))
	wE = int64(uint64(wD) >> (uint(lH) % 64))
	*(*uint32)(unsafe.Add(a, uint64(b)+88)) = uint32(wE)
	wF = *(*int64)(unsafe.Add(a, uint64(t)))
	*(*int64)(unsafe.Add(a, uint64(fM))) = wF
	wG = *(*int64)(unsafe.Add(a, uint64(lJ)))
	*(*int64)(unsafe.Add(a, uint64(fN))) = wG
	if guarded && uint64(I+cc<<(uint(J)%64)) >= m.MaxMem || !guarded && uint64(I+cc<<(uint(J)%64))|(m.MemSize.Load()-uint64(I+cc<<(uint(J)%64)+24)) >= 1<<48 {
		panic(oob{})
	}
	wH = *(*int64)(unsafe.Add(a, uint64(I+cc<<(uint(J)%64))+16))
	wI = int64(uint64(wH) >> (uint(lI) % 64))
	*(*uint32)(unsafe.Add(a, uint64(b+92))) = uint32(wI)
	goto bm
bn:
	lK = 0
	if !guarded && uint64(db)|(m.MemSize.Load()-uint64(db+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(db))) = lK
	if !guarded && uint64(aC+24)|(m.MemSize.Load()-uint64(aC+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aC+24))) = lK
	goto a
bi:
	dc = b + 1904
	dd = b + 1928
	fO = lL
	fP = 0
d5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fQ = ex + fO
	if uint64(fQ) < 16 {
		goto d6
	}
	if 31 < uint64(fQ) {
		lM = 0
		goto d7
	}
	wP = *(*int64)(unsafe.Add(a, uint64(v)))
	if !guarded && uint64(dd)|(m.MemSize.Load()-uint64(dd+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dd))) = wP
	nw = 16
	wQ = *(*int64)(unsafe.Add(a, uint64(e+nw)))
	if !guarded && uint64(b+1936)|(m.MemSize.Load()-uint64(b+1936+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1936))) = wQ
	wR = *(*int64)(unsafe.Add(a, uint64(e+24)))
	if !guarded && uint64(b+1944)|(m.MemSize.Load()-uint64(b+1944+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1944))) = wR
	*(*int64)(unsafe.Add(a, uint64(b)+1920)) = d
	ey = fQ - nw
	ez = b + 1920
d8:
	if guarded && uint64(ez+ey&-8) >= m.MaxMem || !guarded && uint64(ez+ey&-8)|(m.MemSize.Load()-uint64(ez+ey&-8+8)) >= 1<<48 {
		panic(oob{})
	}
	wS = *(*int64)(unsafe.Add(a, uint64(ez+ey&-8)))
	lM = int64(uint64(wS)>>(uint((fP+ex<<3)&56)%64)) & 255
d7:
	eA = b - -64 + fO&-8
	if guarded && uint64(eA) >= m.MaxMem || !guarded && uint64(eA)|(m.MemSize.Load()-uint64(eA+8)) >= 1<<48 {
		panic(oob{})
	}
	wT = *(*int64)(unsafe.Add(a, uint64(eA)))
	lN = fP & 56
	*(*int64)(unsafe.Add(a, uint64(eA))) = wT&(int64(255)<<(uint(lN)%64)^-1) | lM<<(uint(lN)%64)
	lO = fO + 1
	if lO != 16 {
		fO = lO
		fP = fP + 8
		goto d5
	}
	if j != 0 {
		goto d9
	}
ea:
	w1 = *(*int64)(unsafe.Add(a, uint64(b)+72))
	w2 = *(*int64)(unsafe.Add(a, uint64(b)+64))
	lU = w2
	lV = w1
	goto bj
d6:
	wN = *(*int64)(unsafe.Add(a, uint64(t)))
	if !guarded && uint64(dc)|(m.MemSize.Load()-uint64(dc+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dc))) = wN
	wO = *(*int64)(unsafe.Add(a, uint64(p+24)))
	if !guarded && uint64(b+1912)|(m.MemSize.Load()-uint64(b+1912+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1912))) = wO
	*(*int64)(unsafe.Add(a, uint64(b)+1896)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+1888)) = f
	ey = fQ
	ez = b + 1888
	goto d8
d9:
	lP = 0
	fR = lP
	fS = lP
eb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fT = ex + fR
	if 16 <= uint64(fT) {
		goto ec
	}
	wX = *(*int64)(unsafe.Add(a, uint64(t)))
	if !guarded && uint64(dc)|(m.MemSize.Load()-uint64(dc+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dc))) = wX
	wY = *(*int64)(unsafe.Add(a, uint64(p+24)))
	if !guarded && uint64(b+1912)|(m.MemSize.Load()-uint64(b+1912+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1912))) = wY
	*(*int64)(unsafe.Add(a, uint64(b)+1896)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+1888)) = f
	eB = fT | 16
	eC = b + 1888
ed:
	if guarded && uint64(eC+eB&-8) >= m.MaxMem || !guarded && uint64(eC+eB&-8)|(m.MemSize.Load()-uint64(eC+eB&-8+8)) >= 1<<48 {
		panic(oob{})
	}
	wZ = *(*int64)(unsafe.Add(a, uint64(eC+eB&-8)))
	lQ = int64(uint64(wZ)>>(uint((fS+ex<<3)&56)%64)) & 255
ee:
	lR = 16
	eD = b - -64 + (fR|lR)&-8
	if guarded && uint64(eD) >= m.MaxMem || !guarded && uint64(eD)|(m.MemSize.Load()-uint64(eD+8)) >= 1<<48 {
		panic(oob{})
	}
	w0 = *(*int64)(unsafe.Add(a, uint64(eD)))
	lS = fS & 56
	*(*int64)(unsafe.Add(a, uint64(eD))) = w0&(int64(255)<<(uint(lS)%64)^-1) | lQ<<(uint(lS)%64)
	lT = fR + 1
	if lT != lR {
		fR = lT
		fS = fS + 8
		goto eb
	}
	goto ea
ec:
	if 31 < uint64(fT) {
		lQ = 0
		goto ee
	}
	wU = *(*int64)(unsafe.Add(a, uint64(v)))
	if !guarded && uint64(dd)|(m.MemSize.Load()-uint64(dd+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dd))) = wU
	wV = *(*int64)(unsafe.Add(a, uint64(e+16)))
	if !guarded && uint64(b+1936)|(m.MemSize.Load()-uint64(b+1936+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1936))) = wV
	wW = *(*int64)(unsafe.Add(a, uint64(e+24)))
	if !guarded && uint64(b+1944)|(m.MemSize.Load()-uint64(b+1944+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1944))) = wW
	*(*int64)(unsafe.Add(a, uint64(b)+1920)) = d
	eB = fT
	eC = b + 1920
	goto ed
bk:
	lW = 0
	if !guarded && uint64(de)|(m.MemSize.Load()-uint64(de+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(de))) = lW
	if !guarded && uint64(aD+24)|(m.MemSize.Load()-uint64(aD+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aD+24))) = lW
	goto a
bf:
	fW = b + 1872
	fX = *(*int64)(unsafe.Add(a, uint64(t)))
	*(*int64)(unsafe.Add(a, uint64(fW))) = fX
	fY = b + 1880
	fZ = *(*int64)(unsafe.Add(a, uint64(p+24)))
	*(*int64)(unsafe.Add(a, uint64(fY))) = fZ
	l7 = 16
	eE = df | l7
	ch = eE + (b + 1856)
	if guarded && uint64(ch) >= m.MaxMem || !guarded && uint64(ch)|(m.MemSize.Load()-uint64(ch+8)) >= 1<<48 {
		panic(oob{})
	}
	xb = *(*int64)(unsafe.Add(a, uint64(ch)))
	*(*int64)(unsafe.Add(a, uint64(fW))) = fX
	*(*int64)(unsafe.Add(a, uint64(fY))) = fZ
	xc = *(*int64)(unsafe.Add(a, uint64(ch)))
	*(*int64)(unsafe.Add(a, uint64(fW))) = fX
	*(*int64)(unsafe.Add(a, uint64(fY))) = fZ
	xd = *(*int64)(unsafe.Add(a, uint64(ch)))
	*(*int64)(unsafe.Add(a, uint64(fW))) = fX
	*(*int64)(unsafe.Add(a, uint64(fY))) = fZ
	*(*int64)(unsafe.Add(a, uint64(b)+1864)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+1856)) = f
	l8 = 48
	xe = *(*int64)(unsafe.Add(a, uint64(ch)))
	if guarded && uint64(b - -64 + eE) >= m.MaxMem || !guarded && uint64(b - -64 + eE)|(m.MemSize.Load()-uint64(b - -64 + eE + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b - -64 + eE))) = int64(uint64(xd)>>(uint(l4)%64))<<32&281470681743360 | (int64(uint64(xc)>>(uint(l5)%64))<<(uint(l7)%64)&4294901760 | int64(uint64(xb)>>(uint(l6&l8)%64))&65535) | int64(uint64(xe)>>(uint(l3)%64))<<(uint(l8)%64)
	goto bg
bh:
	l9 = 0
	if !guarded && uint64(dg)|(m.MemSize.Load()-uint64(dg+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dg))) = l9
	if !guarded && uint64(aE+24)|(m.MemSize.Load()-uint64(aE+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aE+24))) = l9
	goto a
bc:
	me = 0
	if !guarded && uint64(dh)|(m.MemSize.Load()-uint64(dh+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dh))) = me
	if !guarded && uint64(aF+24)|(m.MemSize.Load()-uint64(aF+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aF+24))) = me
	goto a
a9:
	mj = 0
	if !guarded && uint64(di)|(m.MemSize.Load()-uint64(di+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(di))) = mj
	if !guarded && uint64(aG+24)|(m.MemSize.Load()-uint64(aG+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aG+24))) = mj
	goto a
a6:
	mn = 0
	if !guarded && uint64(dj)|(m.MemSize.Load()-uint64(dj+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dj))) = mn
	if !guarded && uint64(aH+24)|(m.MemSize.Load()-uint64(aH+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aH+24))) = mn
	goto a
a5:
	mp = 0
	if !guarded && uint64(dn)|(m.MemSize.Load()-uint64(dn+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dn))) = mp
	if !guarded && uint64(aI+24)|(m.MemSize.Load()-uint64(aI+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aI+24))) = mp
	goto a
a3:
	mr = 0
	if !guarded && uint64(dr)|(m.MemSize.Load()-uint64(dr+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dr))) = mr
	if !guarded && uint64(aJ+24)|(m.MemSize.Load()-uint64(aJ+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aJ+24))) = mr
	goto a
a1:
	mu = 0
	if !guarded && uint64(dv)|(m.MemSize.Load()-uint64(dv+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dv))) = mu
	if !guarded && uint64(aK+24)|(m.MemSize.Load()-uint64(aK+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aK+24))) = mu
	goto a
aZ:
	mw = 0
	if !guarded && uint64(dz)|(m.MemSize.Load()-uint64(dz+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dz))) = mw
	if !guarded && uint64(aL+24)|(m.MemSize.Load()-uint64(aL+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aL+24))) = mw
	goto a
aT:
	if pu != 0 {
		ci = f
		goto c
	}
	ci = f&4294967295 | d&-4294967296
	goto c
aX:
	m.StepsLeft = c - 1
	An = Fn16535(m, l0, gw, gv)
	a = m.M
	c = m.StepsLeft
	gx = An
	goto d
aW:
	m.StepsLeft = c - 1
	Am = Fn16534(m, l0, gw, gv)
	a = m.M
	c = m.StepsLeft
	gx = Am
	goto d
aV:
	m.StepsLeft = c - 1
	Al = Fn16532(m, l0, gw, gv)
	a = m.M
	c = m.StepsLeft
	gx = Al
	goto d
ef:
	m.StepsLeft = c - 1
	yv = Fn16537(m, l0, d, f)
	a = m.M
	c = m.StepsLeft
	ci = yv
	goto c
eg:
	m.StepsLeft = c - 1
	yu = Fn16536(m, l0, d, f)
	a = m.M
	c = m.StepsLeft
	ci = yu
	goto c
eh:
	m.StepsLeft = c - 1
	yt = Fn16530(m, l0, d, f)
	a = m.M
	c = m.StepsLeft
	ci = yt
	goto c
ei:
	m.StepsLeft = c - 1
	ys = Fn16531(m, l0, d, f)
	a = m.M
	c = m.StepsLeft
	ci = ys
	goto c
aU:
	switch base.I32_wrap_i64(base.I64_extend_i32_u(G)&3) - 1 {
	case 0:
		goto eh
	case 1:
		goto eg
	case 2:
		goto ef
	default:
		goto ei
	}
aK:
	mN = 0
	if !guarded && uint64(dA)|(m.MemSize.Load()-uint64(dA+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dA))) = mN
	if !guarded && uint64(aM+24)|(m.MemSize.Load()-uint64(aM+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aM+24))) = mN
	goto a
aJ:
	ih = 0
	if !guarded && uint64(dB)|(m.MemSize.Load()-uint64(dB+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dB))) = ih
	if !guarded && uint64(bG+24)|(m.MemSize.Load()-uint64(bG+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bG+24))) = ih
	*(*int64)(unsafe.Add(a, uint64(bG+16))) = ih
	goto a
ax:
	mO = 0
	if !guarded && uint64(dC)|(m.MemSize.Load()-uint64(dC+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dC))) = mO
	if !guarded && uint64(aN+24)|(m.MemSize.Load()-uint64(aN+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aN+24))) = mO
	goto a
aF:
	mP = 0
	ii = mP
	ij = mP
ej:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	mQ = *(*int64)(unsafe.Add(a, uint64(v)))
	if !guarded && uint64(b+2280)|(m.MemSize.Load()-uint64(b+2280+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+2280))) = mQ
	nC = 16
	mR = *(*int64)(unsafe.Add(a, uint64(e+nC)))
	if !guarded && uint64(b+2288)|(m.MemSize.Load()-uint64(b+2288+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+2288))) = mR
	nD = 24
	mS = *(*int64)(unsafe.Add(a, uint64(e+nD)))
	if !guarded && uint64(b+2296)|(m.MemSize.Load()-uint64(b+2296+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+2296))) = mS
	yI = *(*int64)(unsafe.Add(a, uint64(t)))
	if !guarded && uint64(b+2320)|(m.MemSize.Load()-uint64(b+2320+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+2320))) = yI
	mT = p + nD
	yJ = *(*int64)(unsafe.Add(a, uint64(mT)))
	if !guarded && uint64(b+2328)|(m.MemSize.Load()-uint64(b+2328+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+2328))) = yJ
	*(*int64)(unsafe.Add(a, uint64(b+2248))) = mQ
	*(*int64)(unsafe.Add(a, uint64(b+2256))) = mR
	*(*int64)(unsafe.Add(a, uint64(b+2264))) = mS
	*(*int64)(unsafe.Add(a, uint64(b)+2272)) = d
	*(*int64)(unsafe.Add(a, uint64(b)+2312)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+2304)) = f
	*(*int64)(unsafe.Add(a, uint64(b)+2240)) = d
	F = ij << 2 & -8
	if guarded && uint64(F+(b+2272)) >= m.MaxMem || !guarded && uint64(F+(b+2272))|(m.MemSize.Load()-uint64(F+(b+2272)+8)) >= 1<<48 {
		panic(oob{})
	}
	yK = *(*int64)(unsafe.Add(a, uint64(F+(b+2272))))
	if guarded && uint64(b+2304+F) >= m.MaxMem || !guarded && uint64(b+2304+F)|(m.MemSize.Load()-uint64(b+2304+F+8)) >= 1<<48 {
		panic(oob{})
	}
	yL = *(*int64)(unsafe.Add(a, uint64(b+2304+F)))
	if guarded && uint64(b+2240+F) >= m.MaxMem || !guarded && uint64(b+2240+F)|(m.MemSize.Load()-uint64(b+2240+F+8)) >= 1<<48 {
		panic(oob{})
	}
	yM = *(*int64)(unsafe.Add(a, uint64(b+2240+F)))
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+2352)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+2344)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+2336)) = f
	yN = *(*int64)(unsafe.Add(a, uint64(mT)))
	if !guarded && uint64(b+2360)|(m.MemSize.Load()-uint64(b+2360+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+2360))) = yN
	yO = *(*int64)(unsafe.Add(a, uint64(t)))
	*(*int64)(unsafe.Add(a, uint64(b+2352))) = yO
	eM = b - -64 + F
	if guarded && uint64(b+2336+F) >= m.MaxMem || !guarded && uint64(b+2336+F)|(m.MemSize.Load()-uint64(b+2336+F+8)) >= 1<<48 {
		panic(oob{})
	}
	yP = *(*int64)(unsafe.Add(a, uint64(b+2336+F)))
	mU = 32
	eN = ii & mU
	mV = eN | nC
	if guarded && uint64(eM) >= m.MaxMem || !guarded && uint64(eM)|(m.MemSize.Load()-uint64(eM+8)) >= 1<<48 {
		panic(oob{})
	}
	yQ = *(*int64)(unsafe.Add(a, uint64(eM)))
	*(*int64)(unsafe.Add(a, uint64(eM))) = base.I64_extend_i32_u(base.I32_extend16_s(base.I32_wrap_i64(int64(uint64(yP)>>(uint(mV)%64))))*base.I32_extend16_s(base.I32_wrap_i64(int64(uint64(yK)>>(uint(mV)%64))))+base.I32_extend16_s(base.I32_wrap_i64(int64(uint64(yL)>>(uint(eN)%64))))*base.I32_extend16_s(base.I32_wrap_i64(int64(uint64(yM)>>(uint(eN)%64)))))<<(uint(eN)%64) | yQ&(int64(4294967295)<<(uint(eN)%64)^-1)
	mW = ij + 1
	if Q != mW {
		ii = ii + mU
		ij = mW
		goto ej
	}
	goto aH
aI:
	mZ = 0
	if !guarded && uint64(dD)|(m.MemSize.Load()-uint64(dD+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dD))) = mZ
	if !guarded && uint64(aO+24)|(m.MemSize.Load()-uint64(aO+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aO+24))) = mZ
	goto a
aE:
	if guarded && uint64(K) >= m.MaxMem || !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(K))) = f & 4294967295
	goto a
aD:
	if guarded && uint64(K) >= m.MaxMem || !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(K))) = uint16(f)
	goto a
aC:
	if guarded && uint64(K) >= m.MaxMem || !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(K))) = uint8(f)
	goto a
ay:
	m4 = 0
	il = m4
	im = m4
ek:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	y8 = *(*int64)(unsafe.Add(a, uint64(t)))
	if !guarded && uint64(b+528)|(m.MemSize.Load()-uint64(b+528+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+528))) = y8
	nF = 24
	y9 = *(*int64)(unsafe.Add(a, uint64(p+nF)))
	if !guarded && uint64(b+536)|(m.MemSize.Load()-uint64(b+536+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+536))) = y9
	za = *(*int64)(unsafe.Add(a, uint64(v)))
	*(*int64)(unsafe.Add(a, uint64(b+488))) = za
	zb = *(*int64)(unsafe.Add(a, uint64(e+16)))
	*(*int64)(unsafe.Add(a, uint64(b+496))) = zb
	zc = *(*int64)(unsafe.Add(a, uint64(e+nF)))
	*(*int64)(unsafe.Add(a, uint64(b+504))) = zc
	*(*int64)(unsafe.Add(a, uint64(b)+520)) = g
	*(*int64)(unsafe.Add(a, uint64(b)+512)) = f
	*(*int64)(unsafe.Add(a, uint64(b)+480)) = d
	bH = im & -8
	if guarded && uint64(bH+(b+512)) >= m.MaxMem || !guarded && uint64(bH+(b+512))|(m.MemSize.Load()-uint64(bH+(b+512)+8)) >= 1<<48 {
		panic(oob{})
	}
	zd = *(*int64)(unsafe.Add(a, uint64(bH+(b+512))))
	gh = il & 56
	qf = base.I32_wrap_i64(int64(uint64(zd) >> (uint(gh) % 64)))
	if guarded && uint64(b+480+bH) >= m.MaxMem || !guarded && uint64(b+480+bH)|(m.MemSize.Load()-uint64(b+480+bH+8)) >= 1<<48 {
		panic(oob{})
	}
	ze = *(*int64)(unsafe.Add(a, uint64(b+480+bH)))
	qg = base.I32_wrap_i64(int64(uint64(ze) >> (uint(gh) % 64)))
	eS = b - -64 + bH
	if guarded && uint64(eS) >= m.MaxMem || !guarded && uint64(eS)|(m.MemSize.Load()-uint64(eS+8)) >= 1<<48 {
		panic(oob{})
	}
	zf = *(*int64)(unsafe.Add(a, uint64(eS)))
	if G == 2 {
		goto el
	}
	qk = 255
	ql = qg & qk
	qm = ql - qf&qk
	if uint32(qm) <= uint32(ql) {
		goto em
	}
	qn = 0
en:
	qo = qn
eo:
	*(*int64)(unsafe.Add(a, uint64(eS))) = zf&(int64(255)<<(uint(gh)%64)^-1) | base.I64_extend_i32_u(qo)&255<<(uint(gh)%64)
	m5 = im + 1
	if D != m5 {
		il = il + 8
		im = m5
		goto ek
	}
	goto aA
el:
	qh = 127
	qi = base.I32_extend8_s(qg) - base.I32_extend8_s(qf)
	if qh <= qi {
		goto ep
	}
	jb = qi
eq:
	if jb <= -128 {
		goto er
	}
	qj = jb
es:
	qo = qj
	goto eo
ep:
	jb = qh
	goto eq
er:
	qj = -128
	goto es
em:
	qn = qm
	goto en
aB:
	m9 = 0
	if !guarded && uint64(dF)|(m.MemSize.Load()-uint64(dF+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dF))) = m9
	if !guarded && uint64(aP+24)|(m.MemSize.Load()-uint64(aP+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aP+24))) = m9
	goto a
}
func Fn17705(m *base.Module, l0 int64, l1 int64, l2 int32) {
	var dr uint32
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var c, K, CU, wv, CV, CW, bt, jc, bC, CX, bD, ac1, ac2, jd, CY, CZ int32
	var C0, C1, C2, C3, C4, ww, C5, C6, C7, hD, C8, C9, Da, Db, Dc, Dd int32
	var De, Df, Dg, ac3, wx, Dh, hE, Di, Dj, Dk, Dl, ac4, Dm, Dn, Do, wy int32
	var Dp, Dq, wz, ds, Dr, qD, wA, Ds, Dt, Du, qE, Dv, Dw, Dx, wB, qF int32
	var wC, ac5, Dy, wD, Dz, DA, wE, DB, wF, DC, DD, ac6, DE, je, bU, DF int32
	var wG, DG, DH, qG, jf, DI, ac7, wH, DJ, DK, jg, DL, jh, ac8, DM, DN int32
	var DO, ji, wI, jj, hF, wJ, DP, wK, DQ, DR, wL, wM, DS, fy, DT, DU int32
	var a2, DV, DW, qH, DX, qI, qJ, qK, wN, ac9, ada, adb, adc, add, ade, adf int32
	var adg, adh, adi, adj, hG, wO, adk, adl, adm, adn, ado, adp, adq, adr, DY, jk int32
	var wP, wQ, T, DZ, wR, bu, af, D0, bI, ads, adt, D1, adu, adv, D2, D3 int32
	var adw, D4, D5, adx, D6, D7, ady, D8, D9, adz, Ea, adA, adB, cC, adC, adD int32
	var adE, adF, Eb, adG, Ec, Ed, Ee, adH, adI, Ef, Eg, Eh, Ei, Ej, Ek, adJ int32
	var El, Em, adK, En, Eo, adL, Ep, Eq, adM, Er, wS, eh, adN, adO, Es, Et int32
	var adP, Eu, Ev, Ew, adQ, Ex, Ey, adR, Ez, EA, EB, adS, EC, ED, adT, adU int32
	var EE, adV, EF, adW, EG, adX, EH, adY, EI, adZ, EJ, ad0, ad1, EK, EL, EM int32
	var ad2, ad3, ad4, ad5, ad6, EN, ad7, EO, ad8, EP, EQ, ER, ad9, ES, ET, aea int32
	var aeb, EU, EV, EW, aec, aed, aee, aef, aeg, EX, aeh, aei, wT, aej, aek, EY int32
	var EZ, hH, ael, aem, qL, aen, aeo, E0, qM, E1, wU, wV, aep, aeq, wW, fz int32
	var hI, E2, E3, bV, a3, E4, aer, aes, E5, aet, E6, aeu, E7, aev, E8, aew int32
	var E9, Fa, aex, aey, Fb, aez, Fc, aeA, Fd, aeB, Fe, aeC, Ff, Fg, Fh, Fi int32
	var aeD, aeE, Fj, aeF, Fk, aeG, Fl, aeH, Fm, aeI, Fn, Fo, aeJ, aeK, Fp, aeL int32
	var Fq, aeM, Fr, aeN, Fs, aeO, Ft, Fu, Fv, Fw, Fx, hJ, Fy, Fz, FA, FB int32
	var jl, FC, FD, FE, FF, FG, FH, FI, qN, dt, FJ, FK, FL, FM, FN, FO int32
	var FP, qO, ei, wX, FQ, FR, aeP, FS, FT, FU, FV, FW, aeQ, FX, FY, aeR int32
	var FZ, F0, aeS, F1, F2, aeT, F3, F4, jm, aeU, wY, aeV, aeW, wZ, aeX, F5 int32
	var du, F6, F7, w0, F8, F9, jn, Ga, aeY, Gb, aeZ, ae0, w1, ae1, ae2, ae3 int32
	var ae4, w2, Gc, ae5, ae6, w3, bW, qP, Gd, ae7, ae8, qQ, Ge, Gf, hK, fA int32
	var ej, w4, Gg, Gh, ae9, Gi, Gj, Gk, afa, Gl, Gm, jo, afb, afc, afd, Gn int32
	var Go, w5, afe, Gp, aff, afg, afh, afi, afj, afk, afl, Gq, Gr, Gs, Gt, Gu int32
	var Gv, afm, afn, afo, qR, afp, qS, afq, qT, afr, afs, aft, afu, afv, afw, afx int32
	var afy, afz, afA, afB, afC, Gw, afD, afE, Gx, Gy, Gz, GA, jp, afF, afG, afH int32
	var afI, GB, GC, jq, GD, GE, GF, jr, GG, GH, js, GI, GJ, jt, qU, hL int32
	var w6, GK, w7, GL, w8, w9, GM, fB, GN, GO, ju, qV, hM, xa, GP, xb int32
	var GQ, xc, xd, GR, fC, GS, GT, jv, GU, jw, GV, cY, xe, GW, GX, afJ int32
	var GY, afK, afL, afM, qW, afN, qX, afO, qY, afP, afQ, afR, afS, afT, afU, afV int32
	var afW, afX, afY, afZ, af0, af1, af2, GZ, qZ, q0, G1, G2, G3, dv, G4, G5 int32
	var G6, af3, G7, af4, af5, af6, af7, af8, af9, aga, agb, agc, agd, age, agf, q1 int32
	var agg, q2, agh, q3, agi, agj, agk, agl, agm, agn, ago, agp, agq, agr, ags, agt int32
	var G8, G9, agu, agv, agw, agx, agy, agz, agA, agB, agC, agD, Ha, xf, Hb, agE int32
	var agF, agG, agH, agI, agJ, agK, agL, agM, agN, agO, agP, agQ, agR, agS, Hc, Hd int32
	var He, agT, jx, dw, agU, jy, agV, agW, agX, agY, agZ, ag0, ag1, ag2, ag3, ag4 int32
	var ag5, q4, ag6, q5, ag7, q6, ag8, ag9, aha, ahb, Hf, xg, Hg, jz, dx, Hh int32
	var xh, Hi, xi, Hj, Hk, xj, Hl, xk, Hm, Hn, xl, Ho, xm, Hp, Hq, xn int32
	var Hr, xo, Hs, Ht, xp, Hu, xq, Hv, Hw, xr, Hx, xs, Hy, Hz, HA, HB int32
	var xt, HC, HD, xu, HE, xv, HF, HG, xw, HH, xx, HI, HJ, ahc, ahd, HK int32
	var HL, xy, HM, ahe, xz, xA, q7, xB, bJ, HN, a4, xC, ek, HO, HP, HQ int32
	var q8, xD, HR, HS, q9, ahf, ahg, ahh, ahi, ahj, ahk, ahl, ahm, jA, HT, ra int32
	var xE, xF, xG, xH, ahn, HU, HV, HW, rb, jB, HX, aho, xI, jC, xJ, rc int32
	var HY, HZ, rd, xK, jD, H0, H1, H2, H3, re, H4, xL, xM, H5, H6, xN int32
	var H7, H8, rf, H9, Ia, xO, rg, xP, Ib, Ic, Id, jE, rh, xQ, xR, Ie int32
	var If, Ig, Ih, Ii, Ij, Ik, Il, Im, In, ahp, Io, Ip, Iq, Ir, Is, It int32
	var ri, ahq, Iu, Iv, ahr, Iw, Ix, ahs, aht, Iy, ahu, ahv, Iz, IA, el, IB int32
	var IC, ID, IE, IF, IG, hN, xS, bK, IH, cZ, xT, fD, II, IJ, IK, IL int32
	var jF, IM, IN, IO, rj, IP, IQ, IR, xU, ahw, IS, IT, IU, xV, ahx, IV int32
	var IW, IX, ahy, ahz, ahA, ahB, hO, ahC, ahD, jG, IY, rk, xW, xX, xY, xZ int32
	var ahE, IZ, I0, I1, rl, jH, I2, ahF, x0, jI, x1, rm, I3, I4, rn, x2 int32
	var jJ, I5, I6, I7, I8, ro, I9, x3, x4, Ja, Jb, x5, Jc, Jd, rp, Je int32
	var Jf, x6, rq, x7, Jg, Jh, Ji, jK, rr, x8, x9, Jj, Jk, Jl, Jm, Jn int32
	var Jo, Jp, Jq, Jr, Js, ahG, Jt, Ju, Jv, Jw, Jx, Jy, ahH, Jz, JA, ahI int32
	var JB, JC, ahJ, ahK, JD, ahL, ahM, ya, JE, JF, JG, ahN, JH, JI, JJ, JK int32
	var ahO, JL, yb, ahP, ahQ, JM, ahR, ahS, JN, ahT, ahU, JO, JP, em, JQ, JR int32
	var JS, JT, JU, JV, hP, rs, rt, ru, rv, JW, JX, rw, rx, ry, rz, rA int32
	var rB, JY, JZ, rC, J0, J1, rD, J2, J3, yc, en, J4, bX, bY, bZ, b0 int32
	var b1, J5, rE, rF, rG, J6, J7, yd, J8, J9, rH, Ka, Kb, ye, Kc, Kd int32
	var rI, Ke, Kf, yf, Kg, Kh, rJ, Ki, Kj, Kk, yg, yh, Kl, rK, rL, yi int32
	var yj, rM, rN, yk, yl, Km, ym, Kn, Ko, rO, yn, yo, rP, Kp, yp, yq int32
	var Kq, Kr, yr, Ks, ys, rQ, rR, Kt, rS, rT, rU, rV, rW, yt, yu, Ku int32
	var eo, rX, yv, rY, rZ, r0, Kv, fE, Kw, Kx, jL, Ky, r1, r2, ep, r3 int32
	var r4, r5, dy, eq, hQ, er, r6, yw, r7, r8, r9, es, hR, jM, yx, sa int32
	var sb, yy, sc, Kz, sd, yz, yA, ahV, ahW, se, KA, ahX, yB, yC, sf, sg int32
	var KB, yD, sh, KC, KD, yE, ahY, KE, ahZ, si, KF, ah0, yF, KG, KH, ah1 int32
	var jN, ah2, ah3, ah4, ah5, ah6, ah7, ah8, ah9, aia, aib, aic, aid, aie, aif, aig int32
	var aih, KI, KJ, KK, KL, KM, KN, KO, KP, KQ, KR, KS, KT, KU, KV, KW int32
	var KX, a5, aii, KY, aij, KZ, aik, K0, ail, K1, aim, K2, ain, K3, aio, K4 int32
	var aip, K5, aiq, K6, air, K7, ais, K8, ait, K9, aiu, La, aiv, Lb, aiw, Lc int32
	var aix, Ld, sj, sk, sl, jO, Le, Lf, aiy, aiz, sm, aiA, sn, aiB, so, aiC int32
	var aiD, aiE, aiF, aiG, aiH, aiI, aiJ, aiK, aiL, aiM, aiN, Lg, sp, Lh, jP, aiO int32
	var yG, yH, Li, Lj, Lk, sq, Ll, jQ, aiP, yI, yJ, Lm, Ln, Lo, Lp, c0 int32
	var aiQ, hS, Lq, aiR, Lr, yK, sr, Ls, Lt, aiS, aiT, hT, f, fF, Lu, bv int32
	var Lv, Q, Lw, o, Lx, Ly, Lz, LA, LB, LC, LD, LE, LF, LG, LH, LI int32
	var LJ, LK, LL, LM, LN, LO, LP, LQ, LR, LS, LT, LU, LV, LW, LX, LY int32
	var LZ, L0, Ma, Mb, Mc, Md, Me, Mf, Mg, Mh, Mi, Mj, Mk, Ml, Mm, Mn int32
	var Mo, Mp, Mq, Mr, ss, Ms, Mt, Mu, Mv, Mw, Mx, My, Mz, MA, MB, MC int32
	var MD, fG, ME, MF, MG, ag, fH, MH, bw, MI, R, MJ, p, MK, ML, MM int32
	var MN, MO, MP, MQ, MR, MS, MT, MU, MV, MW, MX, MY, MZ, M0, M1, M2 int32
	var M3, M4, M5, M6, M7, M8, M9, Na, Nb, Nc, Nd, Ne, Nf, Ng, Nh, Ni int32
	var Nj, Nk, Nl, Nm, Nn, No, Np, st, Nq, Nr, Ns, Nt, Nu, Nv, Nw, Nx int32
	var Ny, Nz, NA, NB, NC, su, ND, NE, NF, NG, et, NH, NI, NJ, au, eu int32
	var NK, NL, jR, aiU, NM, NN, jS, NO, NP, sv, NQ, NR, NS, NT, NU, NV int32
	var NW, NX, NY, NZ, N0, N1, sw, N2, N3, N4, N5, N6, jT, N7, jU, N8 int32
	var jV, aiV, N9, Oa, Ob, Oc, Od, Oe, Of, Og, yL, Oh, yM, Oi, hU, Oj int32
	var Ok, Ol, Om, On, Oo, jW, Op, Oq, jX, Or, Os, jY, Ot, hV, Ou, Ov int32
	var Ow, Ox, Oy, Oz, OA, yN, OB, OC, OD, hW, OE, OF, OG, OH, OI, OJ int32
	var OK, OL, OM, aiW, yO, ON, hX, OO, OP, OQ, OR, aiX, yP, av, aiY, OS int32
	var jZ, OT, OU, j0, OV, OW, OX, j1, j2, OY, OZ, O0, O1, O2, O3, O4 int32
	var yQ, O5, O6, O7, hY, O8, O9, Pa, Pb, Pc, Pd, Pe, Pf, Pg, aiZ, yR int32
	var Ph, hZ, Pi, Pj, Pk, Pl, ai0, Pm, Pn, j3, sx, Po, yS, sy, sz, Pp int32
	var j4, Pq, Pr, Ps, Pt, Pu, Pv, Pw, yT, Px, Py, Pz, h0, PA, PB, PC int32
	var PD, PE, PF, PG, PH, PI, ai1, yU, PJ, h1, PK, PL, PM, PN, ai2, PO int32
	var PP, PQ, PR, j5, PS, j6, ai3, sA, PT, yV, sB, sC, PU, sD, ai4, yW int32
	var PV, PW, PX, j7, h2, h3, yX, PY, yY, j8, fI, PZ, P0, ai5, ai6, P1 int32
	var ai7, P2, ai8, P3, ai9, P4, aja, P5, P6, j9, P7, P8, P9, Qa, Qb, Qc int32
	var Qd, Qe, Qf, Qg, sE, dz, Qh, ka, yZ, ajb, ajc, sF, ajd, sG, aje, sH int32
	var ajf, ajg, ajh, aji, ajj, ajk, ajl, ajm, ajn, ajo, ajp, ajq, Qi, Qj, dA, y0 int32
	var Qk, y1, Ql, Qm, y2, Qn, y3, Qo, Qp, y4, Qq, y5, Qr, Qs, y6, Qt int32
	var y7, Qu, Qv, ajr, kb, y8, ajs, y9, fJ, za, ajt, Qw, Qx, Qy, zb, aju int32
	var ajv, ajw, Qz, ajx, kc, QA, sI, ajy, QB, QC, kd, ajz, b2, zc, QD, QE int32
	var QF, QG, ke, QH, QI, QJ, QK, QL, QM, QN, sJ, ev, zd, sK, QO, ajA int32
	var ajB, QP, ajC, QQ, ajD, QR, ajE, QS, ajF, QT, QU, QV, ajG, QW, QX, ajH int32
	var ajI, QY, ajJ, QZ, ajK, Q0, ajL, Q1, ajM, Q2, Q3, Q4, Q5, Q6, Q7, Q8 int32
	var Q9, Ra, sL, dB, ajN, ajO, h4, ajP, ew, Rb, Rc, Rd, kf, Re, ajQ, bL int32
	var ajR, ajS, ajT, ajU, ajV, b3, Rf, Rg, Rh, Ri, Rj, Rk, Rl, Rm, Rn, Ro int32
	var Rp, Rq, Rr, Rs, ex, ze, Rt, Ru, ajW, bE, Rv, ajX, ajY, ajZ, aj0, aj1 int32
	var b4, Rw, Rx, Ry, Rz, RA, RB, RC, RD, RE, RF, RG, RH, RI, RJ, RK int32
	var dC, zf, RL, RM, aj2, aR, RN, aj3, aj4, aj5, aj6, aj7, aX, RO, RP, RQ int32
	var RR, RS, dD, zg, RT, aj8, RU, RV, aj9, h5, aka, h6, akb, RW, RX, kg int32
	var sM, RY, zh, zi, akc, akd, RZ, zj, zk, ake, akf, R0, R1, akg, R2, R3 int32
	var R4, R5, R6, R7, R8, R9, sN, dE, Sa, Sb, Sc, Sd, Se, Sf, Sg, sO int32
	var dF, bM, akh, aki, akj, Sh, zl, zm, akk, akl, Si, akm, Sj, zn, zo, akn int32
	var Sk, Sl, Sm, Sn, So, Sp, kh, ki, ako, Sq, akp, Sr, Ss, akq, St, Su int32
	var akr, aks, Sv, Sw, zp, akt, aku, sP, Sx, zq, zr, akv, Sy, akw, Sz, akx int32
	var SA, aky, SB, akz, akA, akB, SC, aS, akC, cD, c1, akD, akE, akF, akG, SD int32
	var akH, akI, SE, SF, SG, SH, SI, SJ, SK, SL, SM, cE, SN, SO, sQ, zs int32
	var akJ, SP, sR, akK, h7, akL, akM, sS, akN, akO, akP, SQ, zt, akQ, SR, kj int32
	var kk, SS, ST, SU, SV, zu, SW, SX, SY, zv, dG, SZ, zw, S0, S1, S2 int32
	var sT, S3, S4, S5, zx, sU, zy, akR, S6, zz, S7, S8, zA, S9, zB, Ta int32
	var Tb, akS, zC, c2, kl, akT, km, Tc, h8, akU, zD, Td, Te, kn, ko, kp int32
	var aM, akV, Tf, akW, l, aT, akX, akY int32
	var N, sV, b, e, kq, kr, Tg, dH, Th, ks, akZ, F, zE, Ti, h9, zF int64
	var Tj, ia, Tk, ib, fK, ak0, ak1, Tl, ak2, kt, aN, ak3, cF, zG, zH, zI int64
	var zJ, sW, zK, Tm, zL, zM, zN, sX, Tn, To, Tp, zO, Tq, Tr, Ts, zP int64
	var Tt, zQ, ak4, ku, Tu, sY, Tv, Tw, Tx, Ty, Tz, TA, TB, TC, TD, kv int64
	var ak5, TE, TF, kw, kx, ky, kz, TG, TH, TI, TJ, TK, TL, kA, ak6, TM int64
	var ak7, TN, kB, ak8, ak9, TO, aU, n, aY, ala, alb, alc, ald, ale, kC, sZ int64
	var dI, TP, TQ, TR, s0, alf, TS, kD, alg, kE, c3, alh, zR, ali, alj, kF int64
	var TT, kG, kH, kI, a6, TU, kJ, az, alk, q, s1, kK, kL, b5, s2, all int64
	var alm, TV, aln, alo, alp, TW, alq, alr, als, TX, alt, alu, alv, kM, alw, c4 int64
	var alx, aly, ad, TY, kN, alz, kO, b6, c5, TZ, cG, T0, kP, zS, T1, T2 int64
	var fL, alA, alB, alC, kQ, zT, kR, kS, bF, s3, aZ, kT, aA, alD, r, s4 int64
	var kU, kV, b7, s5, alE, alF, T3, alG, alH, alI, T4, alJ, alK, alL, T5, alM int64
	var alN, alO, kW, alP, c6, alQ, alR, fM, kX, T6, U, alS, u, s6, alT, T7 int64
	var j, kY, dJ, T8, fN, alU, an, alV, aB, T9, c7, Ua, Ub, zU, alW, alX int64
	var kZ, alY, alZ, al0, dK, ic, fO, al1, al2, al3, Uc, ey, ez, k0, al4, k1 int64
	var al5, k2, al6, k3, al7, k4, al8, k5, al9, k6, ama, k7, amb, amc, k8, amd int64
	var Ud, b8, fP, ame, ao, amf, aC, Ue, c8, Uf, Ug, zV, amg, amh, k9, ami int64
	var amj, amk, dL, id, fQ, aml, amm, amn, Uh, eA, eB, la, amo, lb, amp, lc int64
	var amq, ld, amr, le, ams, lf, amt, lg, amu, lh, amv, aj, amw, v, li, lj int64
	var b9, s7, s8, Ui, amx, lk, amy, Uj, amz, ll, amA, Uk, amB, lm, amC, c9 int64
	var amD, ie, amE, amF, amG, ln, amH, Ul, Um, amI, lo, lp, fR, amJ, ap, amK int64
	var aD, Un, da, Uo, Up, zW, amL, amM, lq, amN, amO, lr, ig, fS, amP, amQ int64
	var amR, Uq, s9, ta, ls, lt, lu, lv, tb, lw, amS, lx, fT, amT, aq, amU int64
	var aE, Ur, db, Us, Ut, zX, amV, amW, ly, amX, amY, amZ, dM, ih, fU, am0 int64
	var am1, am2, Uu, eC, eD, lz, am3, lA, am4, lB, am5, lC, am6, lD, am7, lE int64
	var am8, lF, am9, lG, ana, tc, anb, lH, anc, lI, fV, and, ar, ane, aF, Uv int64
	var dc, Uw, Ux, zY, anf, ang, lJ, anh, ani, lK, ii, fW, anj, ank, anl, Uy int64
	var td, te, lL, lM, lN, lO, tf, lP, anm, zZ, tg, lQ, lR, lS, a7, Uz int64
	var z0, th, h, ij, aG, ann, w, lT, lU, ca, ti, tj, UA, ano, lV, anp int64
	var UB, anq, lW, anr, UC, ans, lX, ant, dd, anu, anv, UD, lY, a8, anw, x int64
	var lZ, l3, cb, tk, tl, UE, anx, l4, anz, UF, anA, l5, anB, UG, anC, l6 int64
	var anD, de, anE, anF, UH, z1, eE, anG, fX, anH, aH, anI, y, l7, l8, cc int64
	var tm, tn, UI, anJ, l9, anK, UJ, anL, ma, anM, UK, anN, mb, anO, df, anP int64
	var anQ, anR, mc, a9, anS, z, md, me, cd, to, tp, UL, anT, mf, anU, UM int64
	var anV, mg, anW, UN, anX, mh, anY, dg, anZ, an0, an1, tq, an2, fY, fZ, UO int64
	var UP, mi, UQ, an3, ce, ik, eF, an4, eG, an5, an6, tr, UR, il, f0, an7 int64
	var ts, mj, cf, an8, f1, US, UT, an9, cg, im, eH, aoa, eI, aob, aoc, tt int64
	var UU, in, f2, aod, tu, UV, f3, aoe, UW, f4, aof, UX, f5, aog, UY, f6 int64
	var aoh, tv, tw, tx, ty, V, tz, mk, UZ, f7, aoi, U0, f8, aoj, U1, f9 int64
	var aok, U2, ga, aol, tA, tB, tC, tD, tE, aom, ba, tF, z2, aon, bN, U3 int64
	var gb, aoo, aop, ml, aoq, U4, z3, gc, aor, U5, aos, mm, aot, bb, U6, mn int64
	var aI, aou, s, tG, mo, mp, ch, tH, aov, aow, U7, aox, aoy, aoz, U8, aoA int64
	var aoB, aoC, U9, aoD, aoE, aoF, mq, aoG, dh, aoH, aoI, bc, aoJ, mr, ms, mt int64
	var mu, mv, mw, mx, my, E, z4, g, mz, mA, mB, ci, cj, Va, gd, z5 int64
	var mC, bO, ge, aoK, as, aoL, aJ, Vb, di, Vc, Vd, z6, aoM, aoN, mD, aoO int64
	var aoP, aoQ, dN, io, gf, aoR, aoS, aoT, Ve, eJ, eK, mE, aoU, mF, aoV, mG int64
	var aoW, mH, aoX, mI, aoY, mJ, aoZ, mK, ao0, mL, ao1, ao2, mM, ao3, Vf, eL int64
	var ao4, Vg, eM, Vh, Vi, aK, eN, ck, eO, z7, gg, eP, Vj, ao5, bd, ao6 int64
	var mN, O, z8, gh, ip, Vk, mO, mP, ao7, mQ, Vl, ao8, ao9, mR, apa, apb int64
	var apc, mS, apd, ape, apf, mT, apg, aph, api, mU, apj, apk, apl, mV, Vm, apm int64
	var apn, mW, apo, app, mX, apq, apr, mY, eQ, aw, Vn, Vo, aL, eR, cl, eS int64
	var z9, gi, mZ, eT, gj, eU, be, aps, apt, m0, P, apu, apv, apw, apx, apy int64
	var gk, iq, Vp, gl, apz, apA, gm, apB, apC, gn, apD, apE, gp, apF, apG, apH int64
	var apI, apJ, apK, Aa, eV, apL, Vq, Vr, gq, apM, dO, m1, Ab, Vs, Vt, gr int64
	var apN, tI, Vu, Vv, eW, apO, Vw, m2, m3, m4, m5, apP, m6, m7, apQ, m8 int64
	var apR, m9, na, nb, apS, nc, nd, Vx, ne, tJ, tK, bf, apT, apU, apV, apW int64
	var apX, tL, nf, ng, Vy, Vz, L, nh, tM, tN, bg, bh, eX, apY, apZ, VA int64
	var eY, eZ, ap0, ap1, ap2, ap3, e0, e1, ap4, ap5, ap6, ap7, e2, e3, ap8, ap9 int64
	var aqa, aqb, aqc, tO, tP, ni, ir, gs, nj, aqd, aqe, nk, aqf, aqg, nl, aqh int64
	var aqi, nm, aqj, aqk, nn, aO, cm, no, Ac, VB, np, tQ, tR, nq, tS, tT int64
	var Ad, is, VC, nr, it, e4, VD, VE, VF, ns, nt, iu, VG, nu, cn, iv int64
	var gt, dP, VH, VI, Ae, e5, dQ, Af, co, dR, nv, VJ, VK, VL, nw, Ag int64
	var tU, ac, nx, VM, tV, VN, VO, VP, tW, tX, tY, iw, VQ, ny, tZ, nz int64
	var nA, VR, VS, Ah, nB, cp, ix, gu, dS, VT, VU, VV, Ai, dT, e6, Aj int64
	var cq, dU, nC, VW, aql, aqm, aqn, aqo, nD, t0, Ak, D, dV, nE, VX, VY int64
	var VZ, Al, V0, nF, cr, iy, t1, gv, dW, V1, V2, Am, V3, gw, e7, V4 int64
	var V5, V6, An, Ao, dX, e8, V7, cs, dY, nG, V8, V9, Ap, gx, e9, Wa int64
	var Wb, Aq, Ar, fa, t2, Wc, Wd, We, nH, nI, nJ, Wf, Wg, aqp, aqq, aqr int64
	var aqs, t3, t4, fb, Wh, Wi, fc, t5, As, At, Wj, Wk, Wl, nK, aqt, nL int64
	var nM, aqu, Wm, Au, iz, iA, Av, nN, aqv, fd, aqw, aqx, Aw, aqy, aqz, t6 int64
	var t7, nO, Wn, nP, Ax, Wo, gy, aqA, aqB, gz, aqC, aqD, Ay, Wp, iB, nQ int64
	var Wq, gA, Wr, Ws, nR, fe, aqE, k, Wt, bx, Az, Wu, AA, Wv, AB, Ww int64
	var AC, Wx, AD, Wy, AE, Wz, WA, AF, WB, WC, WD, WE, WF, WG, WH, WI int64
	var WJ, AG, WK, AH, WL, WM, WN, WO, by, gB, aqF, aqG, t8, AI, AJ, nS int64
	var WP, WQ, WR, nT, WS, aqH, AK, AL, gC, t9, ua, nU, dZ, d0, nV, d1 int64
	var d2, WT, WU, ff, fg, WV, nW, ub, nX, WW, WX, nY, aqI, nZ, aqJ, AM int64
	var iC, aqK, aqL, AN, uc, AO, WY, WZ, W0, AP, W1, W2, W3, AQ, W4, W5 int64
	var W6, n0, AR, AS, AT, n1, W7, fh, fi, fj, W8, W9, Xa, Xb, Xc, Xd int64
	var Xe, Xf, Xg, Xh, Xi, AU, Xj, Xk, Xl, AV, Xm, Xn, Xo, Xp, Xq, AW int64
	var AX, aqM, aqN, Xr, Xs, n2, aqO, n3, aqP, AY, aqQ, aqR, AZ, iD, ud, A0 int64
	var Xt, Xu, Xv, A1, Xw, Xx, Xy, A2, Xz, XA, XB, gD, A3, A4, A5, n4 int64
	var XC, dj, fk, A6, XD, fl, XE, XF, XG, XH, XI, XJ, XK, XL, XM, XN int64
	var A7, XO, XP, XQ, A8, XR, XS, XT, XU, XV, A9, Ba, aqS, aqT, d3, XW int64
	var d4, XX, ue, uf, n5, n6, n7, ug, aqU, XY, n8, Bb, Bc, gE, bG, bP int64
	var n9, bH, ct, oa, iE, d5, iF, iG, iH, gF, gG, aqV, aqW, fm, gH, gI int64
	var gJ, ob, uh, gK, Bd, oc, ui, od, oe, uj, d6, XZ, X0, uk, X1, of int64
	var ul, d7, Be, X2, Bf, X3, og, um, aqX, X4, oh, Bg, Bh, gL, Bi, Bj int64
	var oi, d8, fn, oj, iI, fo, X5, X6, X7, X8, un, X9, Ya, Yb, Yc, Yd int64
	var ok, Ye, Yf, Yg, Yh, uo, up, uq, ol, ur, om, aqY, us, Bk, on, Yi int64
	var Yj, oo, Yk, Yl, op, Ym, Yn, Yo, Yp, Yq, oq, ut, or, aqZ, Bl, Bm int64
	var os, ot, aq0, ou, aq1, Yr, aq2, aq3, ov, ow, ox, oy, Bn, d9, aq4, uu int64
	var Ys, Yt, Yu, oz, aq5, aq6, uv, aq7, aq8, aq9, uw, ux, Yv, uy, ara, arb int64
	var arc, ard, are, oA, aP, Bo, Bp, Bq, Br, oB, Yw, oC, oD, Yx, oE, oF int64
	var oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP, gM, Yy, Yz, oQ, oR, uz int64
	var uA, bi, arf, arg, arh, ari, uB, oS, iJ, arj, oT, YA, uC, uD, bj, YB int64
	var ark, arl, YC, YD, oU, oV, oW, Bs, Bt, cu, arm, arn, aro, Bu, YE, YF int64
	var YG, oX, arp, Bv, YH, YI, Bw, YJ, uE, oY, YK, oZ, YL, o0, uF, uG int64
	var bk, arq, arr, ars, art, o1, YM, YN, Bx, YO, uH, o2, YP, cv, aru, ea int64
	var uI, YQ, arv, YR, arw, YS, uJ, o3, uK, o4, arx, uL, YT, YU, a0, YV int64
	var YW, YX, G, By, YY, YZ, o5, o6, Y0, Y1, Y2, Y3, Y4, Y5, Y6, Y7 int64
	var Y8, Y9, Za, Zb, Zc, Zd, Ze, Zf, Zg, Zh, Zi, Zj, Zk, Zl, Zm, Zn int64
	var Zo, Zp, Zq, Zr, Zs, Zt, cH, Zu, Zv, Zw, ary, o7, arz, Bz, Zx, BA int64
	var BB, iK, BC, Zy, Zz, uM, ZA, BD, o8, arA, BE, ZB, iL, ZC, ZD, ZE int64
	var BF, eb, arB, BG, ZF, o9, arC, H, BH, ZG, iM, BI, ZH, iN, ZI, iO int64
	var gN, arD, arE, ak, al, dk, arF, dl, arG, BJ, ZJ, ZK, pa, pb, pc, pd int64
	var ZL, BK, ZM, iP, ZN, uN, ZO, ZP, ZQ, ZR, ZS, iQ, ZT, ZU, ZV, uO int64
	var ZW, ZX, ZY, ZZ, pe, Z0, fp, gO, Z1, ec, uP, arH, I, BL, Z2, iR int64
	var BM, Z3, iS, Z4, iT, gP, arI, arJ, Z5, arK, pf, Z6, gQ, uQ, fq, arL int64
	var BN, ed, arM, J, BO, Z7, iU, BP, Z8, iV, Z9, iW, gR, arN, arO, aaa int64
	var arP, pg, aab, BQ, arQ, gS, aac, uR, ph, uS, uT, BR, BS, aad, pi, uU int64
	var aae, uV, pj, cw, cx, BT, BU, iX, pk, bl, arR, A, pl, pm, cy, uW int64
	var uX, aaf, arS, pn, arT, aag, arU, po, arV, aah, arW, pp, arX, dm, arY, arZ int64
	var ar0, aai, uY, pq, uZ, u0, u1, bm, bn, aaj, bo, bp, u2, fr, ar1, ar2 int64
	var ar3, ar4, ar5, u3, pr, u4, u5, ar6, ar7, ar8, ar9, u6, ps, u7, u8, asa int64
	var asb, asc, asd, u9, pt, va, vb, ase, asf, asg, ash, BV, fs, asi, gT, asj int64
	var BW, pu, W, pv, aak, gU, ask, aal, gV, asl, aam, gW, asm, aan, gX, asn int64
	var vc, vd, ve, vf, aao, ft, aso, aap, aaq, bq, pw, px, aar, asp, iY, aas int64
	var vg, vh, vi, aat, asq, asr, ass, ast, asu, asv, vj, vk, aau, aav, asw, py int64
	var aaw, aax, asx, pz, aay, aaz, asy, pA, aaA, aaB, asz, pB, aaC, aaD, asA, aaE int64
	var vl, aaF, BX, aaG, BY, asB, pC, aaH, asC, aaI, BZ, aaJ, B0, asD, pD, aaK int64
	var asE, aaL, B1, aaM, B2, asF, pE, aaN, asG, aaO, B3, aaP, B4, asH, pF, aaQ int64
	var pG, pH, pI, pJ, pK, pL, br, aaR, asI, asJ, iZ, pM, aaS, B5, vm, i int64
	var gY, gZ, vn, pN, aaT, asK, cz, i0, fu, asL, fv, asM, asN, vo, aaU, i1 int64
	var g0, asO, vp, aaV, g1, asP, aaW, g2, asQ, aaX, g3, asR, aaY, g4, asS, vq int64
	var vr, vs, vt, asT, bz, asU, B, pO, pP, cA, vu, vv, aaZ, asV, pQ, asW int64
	var aa0, asX, pR, asY, aa1, asZ, pS, as0, dn, as1, as2, as3, pT, B6, as4, bQ int64
	var aa2, g5, as5, as6, pU, as7, aa3, B7, g6, as8, aa4, as9, pV, ata, atb, atc int64
	var aa5, aa6, vw, atd, pW, pX, ate, C, pY, pZ, cB, vx, vy, aa7, atf, p0 int64
	var atg, aa8, ath, p1, ati, aa9, atj, p2, atk, do, atl, atm, B8, aba, abb, B9 int64
	var vz, vA, i2, abc, g7, atn, abd, g8, ato, abe, g9, atp, abf, ha, atq, vB int64
	var vC, vD, vE, vF, p3, ae, abg, p4, atr, at, p5, cI, abh, Ca, ats, att int64
	var atu, abi, atv, vG, X, abj, p6, cJ, abk, Cb, atw, atx, aty, abl, atz, vH int64
	var Y, p7, cK, abm, Cc, atA, atB, atC, abn, atD, vI, Z, p8, cL, abo, Cd int64
	var atE, atF, atG, abp, atH, vJ, aa, atI, atJ, atK, atL, atM, a1, abq, abr, abs int64
	var abt, ee, Ce, atN, bR, vK, vL, abu, atO, atP, p9, Cf, i3, atQ, bS, abv int64
	var hb, atR, atS, qa, atT, abw, Cg, hc, atU, abx, atV, qb, atW, atX, atY, aby int64
	var abz, abA, abB, vM, atZ, abC, qc, at0, qd, i4, abD, hd, at1, abE, he, at2 int64
	var abF, hf, at3, abG, hg, at4, vN, vO, vP, vQ, ab, vR, at5, i5, abH, hh int64
	var at6, abI, hi, at7, abJ, hj, at8, abK, hk, at9, vS, vT, vU, vV, vW, abL int64
	var abM, aua, vX, aub, auc, i6, Ch, vY, abN, hl, aud, aue, auf, qe, abO, abP int64
	var abQ, qf, hm, aug, auh, aui, qg, auj, abR, Ci, abS, qh, qi, vZ, v0, v1 int64
	var auk, Cj, aul, dp, qj, Ck, qk, cM, abT, Cl, aum, aun, auo, abU, aup, v2 int64
	var cN, abV, abW, auq, v3, v4, ql, Cm, qm, cO, abX, Cn, aur, aus, aut, abY int64
	var auu, v5, v6, Co, qn, cP, abZ, Cp, auv, auw, aux, ab0, auy, v7, v8, Cq int64
	var qo, cQ, ab1, Cr, auz, auA, auB, ab2, auC, v9, wa, Cs, qp, cR, ab3, Ct int64
	var auD, auE, auF, ab4, auG, wb, hn, qq, cS, ah, t, ab5, auH, auI, auJ, ab6 int64
	var ho, bT, i7, dq, aQ, ab7, qr, auK, ab8, i8, wc, qs, ab9, hp, auL, wd int64
	var aca, qt, acb, hq, auM, we, qu, acc, hr, auN, wf, qv, acd, hs, auO, wg int64
	var qw, ace, ht, auP, wh, qx, acf, hu, auQ, wi, qy, acg, hv, auR, wj, ach int64
	var bA, auS, auT, auU, aci, auV, auW, auX, acj, S, auY, hw, wk, ack, fw, auZ int64
	var au0, qz, au1, hx, au2, acl, ef, wl, acm, hy, acn, aco, acp, acq, au3, Cu int64
	var cT, am, au4, fx, au5, au6, au7, au8, au9, ava, avb, cU, avc, Cv, i9, wm int64
	var avd, acr, ave, avf, acs, act, acu, Cw, aV, ja, acv, Cx, acw, acx, eg, acy int64
	var acz, hz, Cy, acA, hA, Cz, CA, qA, acB, hB, CB, bs, acC, avg, CC, acD int64
	var avh, acE, CD, avi, CE, CF, acF, CG, acG, acH, acI, bB, avj, cV, CH, CI int64
	var CJ, wn, CK, acJ, CL, CM, CN, wo, acK, acL, acM, CO, acN, acO, acP, CP int64
	var acQ, CQ, qB, avk, jb, avl, CR, acR, avm, avn, acS, wp, acT, CS, acU, acV int64
	var CT, wq, acW, wr, acX, ws, acY, wt, wu, acZ, qC, ac0, ax, ay, cW, cX int64
	var avo, ai, aW, hC int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ac8, adf, adF, adG, af3, agS, agT, agU, aiO, aiP, aiQ, ai3, ai4, akQ, akT, akU
	_ = auq
	c = l2
	N = 0
	K = 0
	sV = m.G0
	b = sV - 240
	m.G0 = b
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, uint64(l1)))
	switch int32(uint32(c)>>25)&15 - 4 {
	case 0, 2, 8, 10:
		goto dp
	case 1, 9:
		goto dq
	case 3, 11:
		goto dr
	case 4, 5:
		goto ds
	case 6, 7:
		goto dt
	default:
	}
du:
	ac1 = 2
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(ac1)
	ac2 = 0
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(ac2)
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	kr = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(kr) >= m.MaxMem || !guarded && uint64(kr)|(m.MemSize.Load()-uint64(kr+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(kr)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(kr)+8)) = 3
	hC = b
J:
	m.G0 = hC + 240
	m.StepsLeft = d
	return
c:
	akX = 0
	if guarded && uint64(ai) >= m.MaxMem || !guarded && uint64(ai)|(m.MemSize.Load()-uint64(ai+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(ai))) = uint16(akX)
	akY = aT & 3
	if !guarded && uint64(ai)|(m.MemSize.Load()-uint64(ai+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ai)+2)) = uint8(akY)
	hC = aW
	goto J
j:
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+264)) >= 1<<48 {
		panic(oob{})
	}
	avo = *(*int64)(unsafe.Add(a, uint64(e)+256))
	*(*int64)(unsafe.Add(a, uint64(e)+256)) = avo + 4
	ai = cW
	aW = cX
	aT = 0
	goto c
a:
	if l&3 != 0 {
		ai = l0
		aW = b
		aT = l
		goto c
	}
	cW = l0
	cX = b
	goto j
bR:
	m.StepsLeft = d - 1
	Fn17721(m, b+86, l1, c)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+88)) >= 1<<48 {
		panic(oob{})
	}
	Tf = int32(*(*uint16)(unsafe.Add(a, uint64(b)+86)))
	if Tf != 0 {
		goto dv
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+89)) >= 1<<48 {
		panic(oob{})
	}
	akW = int32(*(*uint8)(unsafe.Add(a, uint64(b)+88)))
	l = akW
	goto a
d:
	akV = 0
	if guarded && uint64(ax) >= m.MaxMem || !guarded && uint64(ax)|(m.MemSize.Load()-uint64(ax+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(ax))) = uint16(akV)
	if guarded && uint64(ay) >= m.MaxMem || !guarded && uint64(ay)|(m.MemSize.Load()-uint64(ay+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ay))) = uint8(aM)
	l = aM
	goto a
bS:
	ax = b + 144
	ay = b + 224
	aM = 0
	goto d
bT:
	if c < 0 {
		goto dw
	}
	ac0 = Tl & 4294967295
dx:
	if guarded && uint64(qC+base.I64_extend_i32_u(kp)<<3) >= m.MaxMem || !guarded && uint64(qC+base.I64_extend_i32_u(kp)<<3)|(m.MemSize.Load()-uint64(qC+base.I64_extend_i32_u(kp)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(qC+base.I64_extend_i32_u(kp)<<3))) = ac0
	goto bS
W:
	ax = b + 144
	ay = b + 224
	aM = ko
	goto d
bU:
	wq = *(*int64)(unsafe.Add(a, uint64(b)+144))
	acW = CT & 4294967295
	if 0 <= c {
		goto dy
	}
	wr = CT
dz:
	Tc = int32(uint32(c)>>29) & 3
	switch Tc - 1 {
	case 0:
		goto dA
	case 1:
		goto dB
	default:
	}
	acX = wr & wq
	if Tc != 3 {
		wu = acX
		goto aW
	}
	h8 = 0
	akU = base.B2i32(h8 <= c)
	if h8 <= c {
		goto dC
	}
	ws = acX
dD:
	if h8 <= c {
		goto dE
	}
	acY = int64(-9223372036854775807 - 1)
dF:
	if ws&acY == 0 {
		goto dG
	}
	zD = -2147483648
dH:
	if ws == 0 {
		goto dI
	}
	Td = zD
dJ:
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+268)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e)+264)) = Td
	Te = 31
	kn = c & Te
	if kn == Te {
		ko = h8
		goto W
	}
	wt = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(wt+base.I64_extend_i32_u(kn)<<3) >= m.MaxMem || !guarded && uint64(wt+base.I64_extend_i32_u(kn)<<3)|(m.MemSize.Load()-uint64(wt+base.I64_extend_i32_u(kn)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(wt+base.I64_extend_i32_u(kn)<<3))) = ws
	ko = h8
	goto W
X:
	ax = b + 144
	ay = b + 224
	aM = km
	goto d
bV:
	bB = b + 144
	SW = 0
	avj = m.G0
	cV = avj - 16
	m.G0 = cV
	if base.B2i32(DG != SW)&1 != 0 {
		goto dK
	}
	SX = SW
dL:
	SY = (qG^-1)&63 | SX
	if uint32(SY) < 2 {
		goto dM
	}
	zv = base.I32_clz(SY << 25)
	dG = int32(1) << (uint((6-zv)&7) % 32)
	SZ = 127
	if uint32(zu&SZ) < uint32(dG&SZ) {
		goto dN
	}
	zw = int32(int64(dG) + int64(int32(63)))
	S0 = zw & qG
	CJ = -1
	S1 = S0&63 + 1
	S2 = 25
	if S1<<(uint(S2)%32)>>(uint(S2)%32) < 0 {
		goto dO
	}
	wn = CJ<<(uint(base.I64_extend_i32_u(S1))%64) ^ CJ
dP:
	sT = jf & zw
	if sT&63 != 0 {
		goto dQ
	}
	CL = wn
dR:
	S3 = 1
	if guarded && uint64(bB) >= m.MaxMem || !guarded && uint64(bB)|(m.MemSize.Load()-uint64(bB+17)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bB)+16)) = uint8(S3)
	CM = -1
	S4 = (S0-sT)&zw&63 + S3
	S5 = 25
	if S4<<(uint(S5)%32)>>(uint(S5)%32) < 0 {
		goto dS
	}
	CN = CM<<(uint(base.I64_extend_i32_u(S4))%64) ^ CM
dT:
	if zu&127 == 64 {
		goto dU
	}
	wo = 4294967295
dV:
	if zv&7 != 0 {
		goto dW
	}
	*(*int64)(unsafe.Add(a, uint64(bB))) = CL & wo
	CQ = CN
bW:
	*(*int64)(unsafe.Add(a, uint64(bB)+8)) = CQ & wo
bX:
	m.G0 = cV + 16
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+161)) >= 1<<48 {
		panic(oob{})
	}
	akS = int32(*(*uint8)(unsafe.Add(a, uint64(b)+160)))
	if akS != 0 {
		goto dX
	}
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	qB = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(qB) >= m.MaxMem || !guarded && uint64(qB)|(m.MemSize.Load()-uint64(qB+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(qB)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(qB)+8)) = 3
	km = 2
	goto X
bY:
	akQ = base.B2i32(c < 0)
	SR = 31
	kj = int32(uint32(c)>>16) & SR
	if kj != SR {
		goto dY
	}
	CE = 0
dZ:
	if c < 0 {
		goto d0
	}
	CF = CE & 4294967295
d1:
	kk = c & 31
	SS = wH & 63
	if SS != 0 {
		goto d2
	}
	CG = CF
d3:
	SV = 0
	acG = b + 144
	acH = b + 224
	if kk == 31 {
		ax = acG
		ay = acH
		aM = SV
		goto d
	}
	if c < 0 {
		goto d4
	}
	acI = CG & 4294967295
d5:
	if guarded && uint64(e+base.I64_extend_i32_u(kk)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(kk)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(kk)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(kk)<<3))) = acI
	ax = acG
	ay = acH
	aM = SV
	goto d
bZ:
	zt = 0
	if c < zt {
		goto d6
	}
	acD = CC & 4294967295
d7:
	if base.B2i32(c&16777216 == zt)^base.B2i32(acD == 0) != 0 {
		l = zt
		goto a
	}
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+264)) >= 1<<48 {
		panic(oob{})
	}
	avh = *(*int64)(unsafe.Add(a, uint64(e)+256))
	acE = 43
	*(*int64)(unsafe.Add(a, uint64(e)+256)) = avh + base.I64_extend_i32_u(int32(uint32(c)>>3)&2097148)<<(uint(acE)%64)>>(uint(acE)%64)
	l = 1
	goto a
b0:
	SQ = 1
	if (base.I32_wrap_i64(int64(uint64(acC)>>(uint(base.I64_extend_i32_u(int32(uint32(c)>>26)&32|int32(uint32(c)>>19)&wI))%64)))^int32(uint32(c)>>24))&SQ != 0 {
		goto d8
	}
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+264)) >= 1<<48 {
		panic(oob{})
	}
	avg = *(*int64)(unsafe.Add(a, uint64(e)+256))
	*(*int64)(unsafe.Add(a, uint64(e)+256)) = avg + base.I64_extend16_s(base.I64_extend_i32_u(int32(uint32(c)>>3)&65532))
	l = SQ
	goto a
b1:
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	switch qI - 4 {
	case 0:
		goto d9
	case 1:
		goto ea
	default:
	case 6, 7, 10:
		goto eb
	}
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(n)+8)) = 3
	if !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(n)+16)) = base.I64_extend_i32_u(c)
	akH = 2
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+225)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(akH)
	akI = int32(*(*uint8)(unsafe.Add(a, uint64(b)+224)))
	l = akI
	goto a
K:
	if !guarded && m.MemSize.Load() < uint64(_consts[30]) {
		panic(oob{})
	}
	akF = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+225)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(akF)
	akG = int32(*(*uint8)(unsafe.Add(a, uint64(b)+224)))
	l = akG
	goto a
k:
	if a2 == 31 {
		goto K
	}
	if guarded && uint64(e+base.I64_extend_i32_u(a2)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(a2)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(a2)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(a2)<<3))) = cS
	goto K
b2:
	switch base.I32_wrap_i64(base.I64_extend_i32_u(wO) & 15) {
	case 0:
		goto ec
	case 1:
		goto ed
	case 2:
		goto ee
	case 3:
		goto ef
	default:
	}
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(n)+8)) = 3
	if !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(n)+16)) = base.I64_extend_i32_u(c)
	akD = 2
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+225)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(akD)
	akE = int32(*(*uint8)(unsafe.Add(a, uint64(b)+224)))
	l = akE
	goto a
m:
	if cD&65535 == 0 {
		l = c1
		goto a
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(cD)
	hC = b
	goto J
e:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+91)) >= 1<<48 {
		panic(oob{})
	}
	akC = int32(*(*uint8)(unsafe.Add(a, uint64(b)+90)))
	cD = aS
	c1 = akC
	goto m
b3:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+91)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+90)) = uint8(SC)
	aS = 0
	goto e
b4:
	if !guarded && m.MemSize.Load() < uint64(_consts[30]) {
		panic(oob{})
	}
	akB = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	SC = akB
	goto b3
b5:
	switch bu - 1 {
	case 0:
		goto eg
	case 1:
		goto eh
	case 2:
		goto ei
	default:
	}
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	Cm = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	qm = Cm + int64(uint64(ad)>>8)&262128
	cO = qm + 263944
	if guarded && uint64(qm) >= m.MaxMem || !guarded && uint64(qm)|(m.MemSize.Load()-uint64(qm+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	abX = *(*int64)(unsafe.Add(a, uint64(qm)+uint64(_consts[33])))
	Cn = int64(uint64(ad) >> 12)
	if abX == Cn {
		goto ej
	}
	if Cn|int64(-9223372036854775807-1) == abX {
		goto ek
	}
	m.StepsLeft = d - 1
	Fn16485(m, b+144, Cm, ad, 1)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+154)) >= 1<<48 {
		panic(oob{})
	}
	Sy = int32(*(*uint16)(unsafe.Add(a, uint64(b)+152)))
	if Sy != 0 {
		goto el
	}
	if !guarded && uint64(cO)|(m.MemSize.Load()-uint64(cO+16)) >= 1<<48 {
		panic(oob{})
	}
	aut = *(*int64)(unsafe.Add(a, uint64(cO)+8))
	abY = aut + ad
	auu = *(*int64)(unsafe.Add(a, uint64(cO)))
	if 0 <= auu {
		v6 = abY
		goto aX
	}
	v5 = abY
em:
	m.StepsLeft = d - 1
	akw = Fn16494(m, Cm, v5, 1)
	a = m.M
	d = m.StepsLeft
	if akw&1 != 0 {
		v6 = v5
		goto aX
	}
	*(*int64)(unsafe.Add(a, uint64(cO))) = Cn
	v6 = v5
aX:
	base.AtomicStore64_8_m64(m, v6, int64(0), ql)
aY:
	if !guarded && m.MemSize.Load() < uint64(_consts[30]) {
		panic(oob{})
	}
	akA = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+91)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+90)) = uint8(akA)
	aS = 0
	goto e
aZ:
	akv = int32(uint32(zr) >> 16)
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+91)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+90)) = uint8(akv)
	aS = zq
	goto e
b6:
	if cC != 31 {
		goto en
	}
	Cj = N
eo:
	Sq = 0
	if guarded && uint64(b6) >= m.MaxMem || !guarded && uint64(b6)|(m.MemSize.Load()-uint64(b6+8)) >= 1<<48 {
		panic(oob{})
	}
	aul = *(*int64)(unsafe.Add(a, uint64(b6)))
	if aul != c5 {
		sP = Sq
		goto ag
	}
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	dp = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	if guarded && uint64(dp) >= m.MaxMem || !guarded && uint64(dp)|(m.MemSize.Load()-uint64(dp+int64(_consts[34]))) >= 1<<48 {
		panic(oob{})
	}
	akp = *(*int32)(unsafe.Add(a, uint64(dp)+uint64(_consts[35])))
	if bu == 3 {
		goto ep
	}
	Sr = 8
eq:
	if akp != Sr {
		sP = Sq
		goto ag
	}
	if !guarded && uint64(b6)|(m.MemSize.Load()-uint64(b6+32)) >= 1<<48 {
		panic(oob{})
	}
	qj = *(*int64)(unsafe.Add(a, uint64(b6)+24))
	if bu == 3 {
		goto er
	}
	m.StepsLeft = d - 1
	Fn17720(m, b+144, l1, 3, c5, qj, v1&4294967295|Cj<<32)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+146)) >= 1<<48 {
		panic(oob{})
	}
	Sv = int32(*(*uint16)(unsafe.Add(a, uint64(b)+144)))
	if Sv == 0 {
		goto es
	}
	Sw = Sv
et:
	zq = Sw
	zr = 0
	goto aZ
Y:
	ako = int32(uint32(ki) >> 16)
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+91)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+90)) = uint8(ako)
	aS = kh
	goto e
b7:
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	qh = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	qi = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(qi) >= m.MaxMem || !guarded && uint64(qi)|(m.MemSize.Load()-uint64(qi+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(qi)+24)) = abR
	*(*int64)(unsafe.Add(a, uint64(qi))) = cG
	if guarded && uint64(qh) >= m.MaxMem || !guarded && uint64(qh)|(m.MemSize.Load()-uint64(qh+int64(_consts[36]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(qh)+uint64(_consts[37]))) = Ci
	*(*int32)(unsafe.Add(a, uint64(qh)+uint64(_consts[35]))) = So
	if T != 31 {
		goto eu
	}
ev:
	if cC != 31 {
		goto ew
	}
ex:
	if !guarded && m.MemSize.Load() < uint64(_consts[38]) {
		panic(oob{})
	}
	Sp = *(*int32)(unsafe.Add(a, _consts[39]))
	kh = Sp
	ki = Sp & -65536
	goto Y
ey:
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	abN = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	hl = abN + T1<<4
	if guarded && uint64(hl) >= m.MaxMem || !guarded && uint64(hl)|(m.MemSize.Load()-uint64(hl+1808)) >= 1<<48 {
		panic(oob{})
	}
	aud = *(*int64)(unsafe.Add(a, uint64(hl)+1800))
	if zS == aud {
		goto ez
	}
	Sk = 0
	m.StepsLeft = d - 1
	Fn16485(m, b+144, abN, cG, Sk)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+154)) >= 1<<48 {
		panic(oob{})
	}
	Sl = int32(*(*uint16)(unsafe.Add(a, uint64(b)+152)))
	if Sl != 0 {
		kh = Sl
		ki = Sk
		goto Y
	}
	auf = *(*int64)(unsafe.Add(a, uint64(b)+144))
	qe = auf + cG&4095
eA:
	if guarded && uint64(qe) >= m.MaxMem || !guarded && uint64(qe)|(m.MemSize.Load()-uint64(qe+8)) >= 1<<48 {
		panic(oob{})
	}
	abO = int64(atomic.LoadUint64((*uint64)(unsafe.Add(a, uint64(qe)))))
	abP = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	abQ = 8
	qf = cG + abQ
	hm = abP + int64(uint64(qf)>>(uint(abQ)%64))&262128
	if guarded && uint64(hm) >= m.MaxMem || !guarded && uint64(hm)|(m.MemSize.Load()-uint64(hm+1808)) >= 1<<48 {
		panic(oob{})
	}
	aug = *(*int64)(unsafe.Add(a, uint64(hm)+1800))
	if aug == int64(uint64(qf)>>12) {
		goto eB
	}
	Sm = 0
	m.StepsLeft = d - 1
	Fn16485(m, b+144, abP, qf, Sm)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+154)) >= 1<<48 {
		panic(oob{})
	}
	Sn = int32(*(*uint16)(unsafe.Add(a, uint64(b)+152)))
	if Sn != 0 {
		kh = Sn
		ki = Sm
		goto Y
	}
	aui = *(*int64)(unsafe.Add(a, uint64(b)+144))
	qg = aui + qf&4095
eC:
	if guarded && uint64(qg) >= m.MaxMem || !guarded && uint64(qg)|(m.MemSize.Load()-uint64(qg+8)) >= 1<<48 {
		panic(oob{})
	}
	auj = int64(atomic.LoadUint64((*uint64)(unsafe.Add(a, uint64(qg)))))
	abR = abO
	Ci = auj
	abS = abO
	So = 16
	goto b7
a0:
	akn = int32(uint32(zo) >> 16)
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+91)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+90)) = uint8(akn)
	aS = zn
	goto e
b8:
	abM = 1
	if guarded && uint64(bF) >= m.MaxMem || !guarded && uint64(bF)|(m.MemSize.Load()-uint64(bF+8)) >= 1<<48 {
		panic(oob{})
	}
	aua = *(*int64)(unsafe.Add(a, uint64(bF)))
	if aua != s3 {
		i6 = bF
		Ch = abM
		goto b9
	}
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	vX = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	if guarded && uint64(vX) >= m.MaxMem || !guarded && uint64(vX)|(m.MemSize.Load()-uint64(vX+int64(_consts[34]))) >= 1<<48 {
		panic(oob{})
	}
	akl = *(*int32)(unsafe.Add(a, uint64(vX)+uint64(_consts[35])))
	if akl != Ef {
		i6 = bF
		Ch = abM
		goto b9
	}
	if !guarded && uint64(bF)|(m.MemSize.Load()-uint64(bF+32)) >= 1<<48 {
		panic(oob{})
	}
	aub = *(*int64)(unsafe.Add(a, uint64(bF)+24))
	m.StepsLeft = d - 1
	Fn17720(m, b+144, l1, bu, s3, aub, abL)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+146)) >= 1<<48 {
		panic(oob{})
	}
	Si = int32(*(*uint16)(unsafe.Add(a, uint64(b)+144)))
	if Si != 0 {
		zn = Si
		zo = 0
		goto a0
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+147)) >= 1<<48 {
		panic(oob{})
	}
	akm = int32(*(*uint8)(unsafe.Add(a, uint64(b)+146)))
	auc = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	i6 = auc
	Ch = base.I64_extend_i32_u(akm^-1) & 1
b9:
	if guarded && uint64(i6) >= m.MaxMem || !guarded && uint64(i6)|(m.MemSize.Load()-uint64(i6+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(i6))) = -1
	if bI != 31 {
		goto eD
	}
eE:
	if !guarded && m.MemSize.Load() < uint64(_consts[38]) {
		panic(oob{})
	}
	Sj = *(*int32)(unsafe.Add(a, _consts[39]))
	zn = Sj
	zo = Sj & -65536
	goto a0
a1:
	akk = int32(uint32(zm) >> 16)
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+91)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+90)) = uint8(akk)
	aS = zl
	goto e
ca:
	if !guarded && m.MemSize.Load() < uint64(_consts[38]) {
		panic(oob{})
	}
	Sh = *(*int32)(unsafe.Add(a, _consts[39]))
	zl = Sh
	zm = Sh & -65536
	goto a1
Z:
	if !guarded && m.MemSize.Load() < uint64(_consts[30]) {
		panic(oob{})
	}
	aki = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+95)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+94)) = uint8(aki)
	akj = int32(*(*uint8)(unsafe.Add(a, uint64(b)+94)))
	cD = 0
	c1 = akj
	goto m
g:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+95)) >= 1<<48 {
		panic(oob{})
	}
	akh = int32(*(*uint8)(unsafe.Add(a, uint64(b)+94)))
	cD = bM
	c1 = akh
	goto m
cb:
	switch hH - 1 {
	case 0, 2:
		goto eF
	default:
		goto Z
	}
cc:
	switch base.I32_wrap_i64(base.I64_extend_i32_u(hI)&3) - 1 {
	case 0:
		goto eG
	case 1:
		goto eH
	case 2:
		goto eI
	default:
	}
	R3 = base.I32_wrap_i64(i4)
	abD = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	hd = abD + int64(uint64(h)>>8)&262128
	if guarded && uint64(hd) >= m.MaxMem || !guarded && uint64(hd)|(m.MemSize.Load()-uint64(hd+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	at1 = *(*int64)(unsafe.Add(a, uint64(hd)+uint64(_consts[33])))
	if at1 == int64(uint64(h)>>12) {
		goto eJ
	}
	m.StepsLeft = d - 1
	R4 = Fn16489(m, abD, h, R3)
	a = m.M
	d = m.StepsLeft
	if R4&65535 != 0 {
		sN = R4
		goto ah
	}
	dE = 0
w:
	if dE&65535 != 0 {
		bM = dE
		goto g
	}
	ab = h + ij
	if a3 != 31 {
		goto eK
	}
	i5 = 0
eL:
	switch base.I32_wrap_i64(base.I64_extend_i32_u(hI)&3) - 1 {
	case 0:
		goto eM
	case 1:
		goto eN
	case 2:
		goto eO
	default:
	}
	Sa = base.I32_wrap_i64(i5)
	abH = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	hh = abH + int64(uint64(ab)>>8)&262128
	if guarded && uint64(hh) >= m.MaxMem || !guarded && uint64(hh)|(m.MemSize.Load()-uint64(hh+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	at6 = *(*int64)(unsafe.Add(a, uint64(hh)+uint64(_consts[33])))
	if at6 == int64(uint64(ab)>>12) {
		goto eP
	}
	m.StepsLeft = d - 1
	Sb = Fn16489(m, abH, ab, Sa)
	a = m.M
	d = m.StepsLeft
	if Sb&65535 != 0 {
		sO = Sb
		goto ai
	}
	dF = 0
x:
	if dF&65535 != 0 {
		bM = dF
		goto g
	}
	goto cb
cd:
	switch hH - 1 {
	case 0, 2:
		goto eQ
	default:
	}
eR:
	atZ = *(*int64)(unsafe.Add(a, uint64(l1)))
	abC = 4
	qc = atZ + base.I64_extend_i32_u(bV)<<(uint(abC)%64)
	if guarded && uint64(qc) >= m.MaxMem || !guarded && uint64(qc)|(m.MemSize.Load()-uint64(qc+304)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(qc)+296)) = abA
	*(*int64)(unsafe.Add(a, uint64(qc)+288)) = aby
	at0 = *(*int64)(unsafe.Add(a, uint64(l1)))
	qd = at0 + base.I64_extend_i32_u(a3)<<(uint(abC)%64)
	if guarded && uint64(qd) >= m.MaxMem || !guarded && uint64(qd)|(m.MemSize.Load()-uint64(qd+304)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(qd)+296)) = abz
	*(*int64)(unsafe.Add(a, uint64(qd)+288)) = abB
	goto Z
eS:
	atO = *(*int64)(unsafe.Add(a, uint64(b)+152))
	atP = *(*int64)(unsafe.Add(a, uint64(b)+144))
	p9 = b + 144
	Cf = *(*int64)(unsafe.Add(a, uint64(tF)))
	i3 = h + ij
	atQ = m.G0
	bS = atQ - 32
	m.G0 = bS
	abv = Cf + 1800
	hb = abv + int64(uint64(i3)>>8)&262128
	if guarded && uint64(hb) >= m.MaxMem || !guarded && uint64(hb)|(m.MemSize.Load()-uint64(hb+8)) >= 1<<48 {
		panic(oob{})
	}
	atR = *(*int64)(unsafe.Add(a, uint64(hb)))
	if atR != int64(uint64(i3+7)>>12) {
		goto eT
	}
	if !guarded && uint64(hb)|(m.MemSize.Load()-uint64(hb+16)) >= 1<<48 {
		panic(oob{})
	}
	atS = *(*int64)(unsafe.Add(a, uint64(hb)+8))
	qa = atS + i3
eU:
	if guarded && uint64(qa) >= m.MaxMem || !guarded && uint64(qa)|(m.MemSize.Load()-uint64(qa+8)) >= 1<<48 {
		panic(oob{})
	}
	atT = *(*int64)(unsafe.Add(a, uint64(qa)))
	abw = 8
	Cg = i3 + abw
	hc = abv + int64(uint64(Cg)>>(uint(abw)%64))&262128
	if guarded && uint64(hc) >= m.MaxMem || !guarded && uint64(hc)|(m.MemSize.Load()-uint64(hc+8)) >= 1<<48 {
		panic(oob{})
	}
	atU = *(*int64)(unsafe.Add(a, uint64(hc)))
	if atU != int64(uint64(i3+15)>>12) {
		goto eV
	}
	if !guarded && uint64(hc)|(m.MemSize.Load()-uint64(hc+16)) >= 1<<48 {
		panic(oob{})
	}
	atV = *(*int64)(unsafe.Add(a, uint64(hc)+8))
	qb = atV + Cg
eW:
	*(*int64)(unsafe.Add(a, uint64(p9))) = atT
	akg = 0
	*(*uint16)(unsafe.Add(a, uint64(p9)+16)) = uint16(akg)
	if guarded && uint64(qb) >= m.MaxMem || !guarded && uint64(qb)|(m.MemSize.Load()-uint64(qb+8)) >= 1<<48 {
		panic(oob{})
	}
	atW = *(*int64)(unsafe.Add(a, uint64(qb)))
	*(*int64)(unsafe.Add(a, uint64(p9)+8)) = atW
ce:
	m.G0 = bS + 32
	R2 = int32(*(*uint16)(unsafe.Add(a, uint64(b)+160)))
	if R2 != 0 {
		bM = R2
		goto g
	}
	atX = *(*int64)(unsafe.Add(a, uint64(b)+152))
	atY = *(*int64)(unsafe.Add(a, uint64(b)+144))
	aby = atP
	abz = atX
	abA = atO
	abB = atY
	goto cd
cf:
	if a3 == 31 {
		goto Z
	}
	vL = *(*int64)(unsafe.Add(a, uint64(l1)))
	if wU != 0 {
		goto eX
	}
	abu = UH
eY:
	if guarded && uint64(vL+base.I64_extend_i32_u(a3)<<3) >= m.MaxMem || !guarded && uint64(vL+base.I64_extend_i32_u(a3)<<3)|(m.MemSize.Load()-uint64(vL+base.I64_extend_i32_u(a3)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(vL+base.I64_extend_i32_u(a3)<<3))) = abu
	goto Z
a2:
	ake = int32(uint32(zk) >> 16)
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+97)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+96)) = uint8(ake)
	akf = int32(*(*uint8)(unsafe.Add(a, uint64(b)+96)))
	cD = zj
	c1 = akf
	goto m
cg:
	if !guarded && m.MemSize.Load() < uint64(_consts[38]) {
		panic(oob{})
	}
	RZ = *(*int32)(unsafe.Add(a, _consts[39]))
	zj = RZ
	zk = RZ & -65536
	goto a2
ch:
	if guarded && uint64(e+base.I64_extend_i32_u(int32(uint32(c)>>5)&31)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(int32(uint32(c)>>5)&31)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(int32(uint32(c)>>5)&31)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	ae = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(int32(uint32(c)>>5)&31)<<3)))
	abg = -1
	Rb = int32(uint32(c) >> 30)
	if ae&(abg<<(uint(base.I64_extend_i32_u(Rb))%64)^abg) != 0 {
		goto eZ
	}
	Rd = 31
	kf = int32(uint32(c)>>16) & Rd
	if kf != Rd {
		goto e0
	}
	at = N
e1:
	switch Rb - 1 {
	case 0:
		goto e2
	case 1:
		goto e3
	case 2:
		goto e4
	default:
	}
	p5 = bc + int64(uint64(ae)>>8)&262128
	cI = p5 + 263944
	if guarded && uint64(p5) >= m.MaxMem || !guarded && uint64(p5)|(m.MemSize.Load()-uint64(p5+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	abh = *(*int64)(unsafe.Add(a, uint64(p5)+uint64(_consts[33])))
	Ca = int64(uint64(ae) >> 12)
	if abh == Ca {
		goto e5
	}
	if Ca|int64(-9223372036854775807-1) == abh {
		goto e6
	}
	m.StepsLeft = d - 1
	Fn16485(m, b+144, bc, ae, 1)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+154)) >= 1<<48 {
		panic(oob{})
	}
	Re = int32(*(*uint16)(unsafe.Add(a, uint64(b)+152)))
	if Re != 0 {
		sM = Re
		goto aj
	}
	if !guarded && uint64(cI)|(m.MemSize.Load()-uint64(cI+16)) >= 1<<48 {
		panic(oob{})
	}
	atu = *(*int64)(unsafe.Add(a, uint64(cI)+8))
	abi = atu + ae
	atv = *(*int64)(unsafe.Add(a, uint64(cI)))
	if 0 <= atv {
		X = abi
		goto a3
	}
	vG = abi
e7:
	m.StepsLeft = d - 1
	ajQ = Fn16494(m, bc, vG, 1)
	a = m.M
	d = m.StepsLeft
	if ajQ&1 != 0 {
		X = vG
		goto a3
	}
	*(*int64)(unsafe.Add(a, uint64(cI))) = Ca
	X = vG
a3:
	bL = base.I32_wrap_i64(at)
	abj = base.I64_extend_i32_u(ew)
	switch base.I32_wrap_i64(abj & 15) {
	case 0:
		goto e8
	case 1:
		goto e9
	case 2:
		goto fa
	case 3:
		goto fb
	default:
	case 8:
		goto fc
	}
	ajV = base.AtomicLoad32_8u_m64(m, X, int64(0))
	b3 = ajV
fd:
	dr++
	if dr&4095 == 0 {
		base.SpinRelax()
	}
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	switch base.I32_wrap_i64(abj&7) - 1 {
	case 0:
		goto fe
	case 1:
		goto ff
	case 2:
		goto fg
	case 3:
		goto fh
	case 4:
		goto fi
	case 5:
		goto fj
	case 6:
		goto fk
	default:
	}
	ex = b3 + bL
y:
	if guarded && uint64(X) >= m.MaxMem || !guarded && uint64(X)|(m.MemSize.Load()-uint64(X+1)) >= 1<<48 {
		panic(oob{})
	}
	ze = int32(base.AtomicRmwCmpxchgLane(unsafe.Add(a, uint64(X)), 255, base.Ui32(b3), base.Ui32(ex)))
	Rt = b3 & 255
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+145)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+144)) = uint8(base.B2i32(ze != Rt))
	if ze == Rt {
		h5 = b3
		goto L
	}
	b3 = ze
	goto fd
fl:
	ew = int32(uint32(c) >> 12)
	goto ch
M:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+97)) >= 1<<48 {
		panic(oob{})
	}
	ajP = int32(*(*uint8)(unsafe.Add(a, uint64(b)+96)))
	cD = h4
	c1 = ajP
	goto m
n:
	h4 = 0
	goto M
a4:
	if c&33554432 != 0 {
		goto fm
	}
	Qw = int32(uint32(c) >> 30)
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+113)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+112)) = uint8(Qw)
	Qx = int32(uint32(c) >> 22)
	Qy = Qx & 3
	zb = c & 67108864
	if zb != 0 {
		goto fn
	}
	switch Qy - 1 {
	case 0:
		goto fo
	case 1:
		goto fp
	case 2:
		goto fq
	default:
		kc = 0
	}
ak:
	QA = 7
	sI = kc & QA
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+209)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+208)) = uint8(sI)
	if 2 < uint32((fJ+6)&QA) {
		goto ci
	}
	if sI != 4 {
		goto ci
	}
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	pL = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(pL) >= m.MaxMem || !guarded && uint64(pL)|(m.MemSize.Load()-uint64(pL+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(pL)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(pL)+8)) = 3
	ajy = 2
	*(*uint8)(unsafe.Add(a, uint64(b)+96)) = uint8(ajy)
	goto n
cj:
	if y8&65535 != 0 {
		goto fr
	}
	if guarded && uint64(pG) >= m.MaxMem || !guarded && uint64(pG)|(m.MemSize.Load()-uint64(pG+1)) >= 1<<48 {
		panic(oob{})
	}
	ajs = int32(*(*uint8)(unsafe.Add(a, uint64(pG))))
	l = ajs
	goto a
aa:
	y8 = kb
	pG = b + 224
	goto cj
ab:
	kb = 0
	goto aa
ac:
	uV = 0
	if guarded && uint64(b+152) >= m.MaxMem || !guarded && uint64(b+152)|(m.MemSize.Load()-uint64(b+152+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+152))) = uV
	if !guarded && uint64(b+160)|(m.MemSize.Load()-uint64(b+160+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+160))) = uV
	if !guarded && uint64(b+168)|(m.MemSize.Load()-uint64(b+168+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+168))) = uV
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+152)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+144)) = uV
	h3 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+94)))
	pj = base.I64_extend_i32_u(h3 & 3)
	cw = base.I64_extend_i32_u(int32(uint32(c)>>5) & 31)
	if guarded && uint64(e+cw<<3) >= m.MaxMem || !guarded && uint64(e+cw<<3)|(m.MemSize.Load()-uint64(e+cw<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	cx = *(*int64)(unsafe.Add(a, uint64(e+cw<<3)))
	yX = F8 & 2
	PY = 1
	yY = int32(uint32(c)>>21) & PY
	j8 = yX | yY
	fI = j8 + PY
	BT = base.I64_extend_i32_u(fI)
	if F5 != 0 {
		goto fs
	}
	uY = e + 288
	pq = uY + base.I64_extend_i32_u(c&31)<<4
	if guarded && uint64(pq) >= m.MaxMem || !guarded && uint64(pq)|(m.MemSize.Load()-uint64(pq+16)) >= 1<<48 {
		panic(oob{})
	}
	uZ = *(*int64)(unsafe.Add(a, uint64(pq)+8))
	u0 = *(*int64)(unsafe.Add(a, uint64(pq)))
	u1 = base.I64_extend_i32_u(h2)
	bm = b + 128 + u1<<1
	bn = b + 208 + u1<<2
	aaj = 3
	bo = b + 224 + u1<<(uint(aaj)%64)
	bp = b + 112 | u1
	u2 = base.I64_extend_i32_u(h3)
	switch base.I32_wrap_i64(u2&aaj) - 1 {
	case 0:
		goto ft
	case 1:
		goto fu
	case 2:
		goto fv
	default:
	}
	*(*int64)(unsafe.Add(a, uint64(b)+112)) = u0
	*(*int64)(unsafe.Add(a, uint64(b)+120)) = uZ
	if guarded && uint64(bp) >= m.MaxMem || !guarded && uint64(bp)|(m.MemSize.Load()-uint64(bp+1)) >= 1<<48 {
		panic(oob{})
	}
	ar2 = int64(*(*uint8)(unsafe.Add(a, uint64(bp))))
	u3 = ar2
a5:
	*(*int64)(unsafe.Add(a, uint64(b)+144)) = u3
	if j8 == 0 {
		goto al
	}
	P7 = 1
	pr = uY + base.I64_extend_i32_u((c+P7)&31)<<4
	if guarded && uint64(pr) >= m.MaxMem || !guarded && uint64(pr)|(m.MemSize.Load()-uint64(pr+16)) >= 1<<48 {
		panic(oob{})
	}
	u4 = *(*int64)(unsafe.Add(a, uint64(pr)+8))
	u5 = *(*int64)(unsafe.Add(a, uint64(pr)))
	switch base.I32_wrap_i64(u2&3) - P7 {
	case 0:
		goto fw
	case 1:
		goto fx
	case 2:
		goto fy
	default:
	}
	*(*int64)(unsafe.Add(a, uint64(b)+112)) = u5
	*(*int64)(unsafe.Add(a, uint64(b)+120)) = u4
	if guarded && uint64(bp) >= m.MaxMem || !guarded && uint64(bp)|(m.MemSize.Load()-uint64(bp+1)) >= 1<<48 {
		panic(oob{})
	}
	ar9 = int64(*(*uint8)(unsafe.Add(a, uint64(bp))))
	u6 = ar9
a6:
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = u6
	if fI == 2 {
		goto ad
	}
	ps = uY + base.I64_extend_i32_u((c+2)&31)<<4
	if guarded && uint64(ps) >= m.MaxMem || !guarded && uint64(ps)|(m.MemSize.Load()-uint64(ps+16)) >= 1<<48 {
		panic(oob{})
	}
	u7 = *(*int64)(unsafe.Add(a, uint64(ps)+8))
	u8 = *(*int64)(unsafe.Add(a, uint64(ps)))
	switch base.I32_wrap_i64(u2&3) - 1 {
	case 0:
		goto fz
	case 1:
		goto fA
	case 2:
		goto fB
	default:
	}
	*(*int64)(unsafe.Add(a, uint64(b)+112)) = u8
	*(*int64)(unsafe.Add(a, uint64(b)+120)) = u7
	if guarded && uint64(bp) >= m.MaxMem || !guarded && uint64(bp)|(m.MemSize.Load()-uint64(bp+1)) >= 1<<48 {
		panic(oob{})
	}
	asd = int64(*(*uint8)(unsafe.Add(a, uint64(bp))))
	u9 = asd
a7:
	*(*int64)(unsafe.Add(a, uint64(b)+160)) = u9
	if fI == 3 {
		goto ad
	}
	pt = uY + base.I64_extend_i32_u((c+3)&31)<<4
	if guarded && uint64(pt) >= m.MaxMem || !guarded && uint64(pt)|(m.MemSize.Load()-uint64(pt+16)) >= 1<<48 {
		panic(oob{})
	}
	va = *(*int64)(unsafe.Add(a, uint64(pt)+8))
	vb = *(*int64)(unsafe.Add(a, uint64(pt)))
	switch base.I32_wrap_i64(u2&3) - 1 {
	case 0:
		goto fC
	case 1:
		goto fD
	case 2:
		goto fE
	default:
	}
	*(*int64)(unsafe.Add(a, uint64(b)+112)) = vb
	*(*int64)(unsafe.Add(a, uint64(b)+120)) = va
	if guarded && uint64(bp) >= m.MaxMem || !guarded && uint64(bp)|(m.MemSize.Load()-uint64(bp+1)) >= 1<<48 {
		panic(oob{})
	}
	asg = int64(*(*uint8)(unsafe.Add(a, uint64(bp))))
	*(*int64)(unsafe.Add(a, uint64(b)+168)) = asg
ad:
	if j8 == 0 {
		goto al
	}
	if !guarded && uint64(l1+16)|(m.MemSize.Load()-uint64(l1+16+8)) >= 1<<48 {
		panic(oob{})
	}
	BV = *(*int64)(unsafe.Add(a, uint64(l1+16)))
	fs = BV + 263944
	if guarded && uint64(fs+int64(uint64(cx)>>8)&262128) >= m.MaxMem || !guarded && uint64(fs+int64(uint64(cx)>>8)&262128)|(m.MemSize.Load()-uint64(fs+int64(uint64(cx)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	asi = *(*int64)(unsafe.Add(a, uint64(fs+int64(uint64(cx)>>8)&262128)))
	if asi&9223372036854775807 != int64(uint64(cx)>>12) {
		goto fF
	}
fG:
	gT = cx + BT<<(uint(pj)%64) - 1
	if uint64(gT^cx) < 4096 {
		goto al
	}
	if guarded && uint64(fs+int64(uint64(gT)>>8)&262128) >= m.MaxMem || !guarded && uint64(fs+int64(uint64(gT)>>8)&262128)|(m.MemSize.Load()-uint64(fs+int64(uint64(gT)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	asj = *(*int64)(unsafe.Add(a, uint64(fs+int64(uint64(gT)>>8)&262128)))
	if asj&9223372036854775807 == int64(uint64(gT)>>12) {
		goto al
	}
	m.StepsLeft = d - 1
	Fn16485(m, b+224, BV, gT, 1)
	a = m.M
	d = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+234)) >= 1<<48 {
		panic(oob{})
	}
	P9 = int32(*(*uint16)(unsafe.Add(a, uint64(b)+232)))
	if P9 != 0 {
		kb = P9
		goto aa
	}
al:
	if guarded {
		if uint64(b+144) >= m.MaxMem {
			panic(oob{})
		}
	}
	BW = 0
	pu = b + 144
fH:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	W = BW<<(uint(pj)%64) + cx
	if !guarded && uint64(pu)|(m.MemSize.Load()-uint64(pu+8)) >= 1<<48 {
		panic(oob{})
	}
	pv = *(*int64)(unsafe.Add(a, uint64(pu)))
	switch base.I32_wrap_i64(base.I64_extend_i32_u(h3)&3) - 1 {
	case 0:
		goto fI
	case 1:
		goto fJ
	case 2:
		goto fK
	default:
	}
	Qa = base.I32_wrap_i64(pv)
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	aak = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	gU = aak + int64(uint64(W)>>8)&262128
	if guarded && uint64(gU) >= m.MaxMem || !guarded && uint64(gU)|(m.MemSize.Load()-uint64(gU+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	ask = *(*int64)(unsafe.Add(a, uint64(gU)+uint64(_consts[33])))
	if ask == int64(uint64(W)>>12) {
		goto fL
	}
	m.StepsLeft = d - 1
	Qb = Fn16489(m, aak, W, Qa)
	a = m.M
	d = m.StepsLeft
	if Qb&65535 != 0 {
		sE = Qb
		goto am
	}
	dz = 0
z:
	if dz&65535 != 0 {
		kb = dz
		goto aa
	}
	aao = BW + 1
	if base.I64_extend_i32_u(yX+yY+1) != aao {
		BW = aao
		pu = pu + 8
		goto fH
	}
	if wZ == 0 {
		goto o
	}
	ft = *(*int64)(unsafe.Add(a, uint64(l1)))
	Qh = 31
	ka = int32(uint32(c)>>16) & Qh
	if ka == Qh {
		goto fM
	}
	if guarded && uint64(ft+base.I64_extend_i32_u(ka)<<3) >= m.MaxMem || !guarded && uint64(ft+base.I64_extend_i32_u(ka)<<3)|(m.MemSize.Load()-uint64(ft+base.I64_extend_i32_u(ka)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	aso = *(*int64)(unsafe.Add(a, uint64(ft+base.I64_extend_i32_u(ka)<<3)))
	aap = aso
fN:
	if guarded && uint64(ft+cw<<3) >= m.MaxMem || !guarded && uint64(ft+cw<<3)|(m.MemSize.Load()-uint64(ft+cw<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ft+cw<<3))) = aap + cx
o:
	if !guarded && m.MemSize.Load() < uint64(_consts[30]) {
		panic(oob{})
	}
	ajr = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+225)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(ajr)
	goto ab
ck:
	PS = 31
	j6 = int32(uint32(c)>>16) & PS
	if j6 != PS {
		goto fO
	}
	gS = N
fP:
	ai3 = base.B2i32(c < 0)
	aac = BQ & 4294967295
	sA = int32(uint32(c) >> 10)
	PT = int32(uint32(c) >> 22)
	if c < 0 {
		goto fQ
	}
	yV = sA & 31
	sB = base.I32_wrap_i64(gS)
	switch base.I32_wrap_i64(base.I64_extend_i32_u(PT)&3) - 1 {
	case 0:
		goto fR
	case 1:
		goto fS
	case 2:
		goto fT
	default:
	}
	sC = sB << (uint(yV) % 32)
a8:
	ph = base.I64_extend_i32_u(sC)
an:
	if c < 0 {
		goto fU
	}
	uS = aac
fV:
	uT = ph ^ base.I64_extend_i32_s(c<<10>>31)
	PU = int32(uint32(c)>>29) & 3
	switch PU - 1 {
	case 0:
		goto fW
	case 1:
		goto fX
	default:
	}
	BR = uT & uS
	if PU != 3 {
		pi = BR
		goto a9
	}
	sD = 0
	ai4 = base.B2i32(c < sD)
	if c < sD {
		goto fY
	}
	BS = uT & aac
fZ:
	if c < sD {
		goto f0
	}
	aad = 2147483648
f1:
	if BS&aad == 0 {
		goto f2
	}
	yW = -2147483648
f3:
	if BS == 0 {
		goto f4
	}
	PV = yW
f5:
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+268)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e)+264)) = PV
	pi = BR
a9:
	PW = 0
	PX = 31
	j7 = c & PX
	if j7 == PX {
		l = PW
		goto a
	}
	uU = *(*int64)(unsafe.Add(a, uint64(l1)))
	if c < 0 {
		goto f6
	}
	aae = pi & 4294967295
f7:
	if guarded && uint64(uU+base.I64_extend_i32_u(j7)<<3) >= m.MaxMem || !guarded && uint64(uU+base.I64_extend_i32_u(j7)<<3)|(m.MemSize.Load()-uint64(uU+base.I64_extend_i32_u(j7)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(uU+base.I64_extend_i32_u(j7)<<3))) = aae
	l = PW
	goto a
cl:
	sx = int32(uint32(c) >> 10)
	Po = int32(uint32(c) >> 22)
	if c < 0 {
		goto f8
	}
	yS = sx & 31
	sy = base.I32_wrap_i64(gQ)
	switch base.I32_wrap_i64(base.I64_extend_i32_u(Po)&3) - 1 {
	case 0:
		goto f9
	case 1:
		goto ga
	case 2:
		goto gb
	default:
	}
	sz = sy << (uint(yS) % 32)
ba:
	fq = base.I64_extend_i32_u(sz)
ao:
	Pp = 31
	j4 = int32(uint32(c)>>5) & Pp
	if j4 != Pp {
		goto gc
	}
	BN = 0
gd:
	Pq = int32(uint32(c) >> 31)
	if c < 0 {
		goto ge
	}
	ed = BN & 4294967295
gf:
	arM = m.G0
	J = arM - 48
	m.G0 = J
	if int32(uint32(c&1073741824)>>30)&1 != 0 {
		goto gg
	}
	if Pq&1 != 0 {
		goto gh
	}
	ai1 = 0
	if guarded && uint64(J) >= m.MaxMem || !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+41)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(J)+40)) = uint8(ai1)
	yU = base.I32_wrap_i64(ed)
	PJ = base.I32_wrap_i64(fq)
	h1 = yU + PJ
	PK = base.B2i32(uint32(h1) < uint32(yU))
	*(*uint8)(unsafe.Add(a, uint64(J)+32)) = uint8(PK)
	if h1 != 0 {
		goto gi
	}
	PL = 1073741824
gj:
	Z9 = base.I64_extend_i32_u(h1)
	PM = int32(uint32((h1^yU)&(h1^PJ))>>3)&268435456 | (PK<<29 | PL)
gk:
	if guarded && uint64(J) >= m.MaxMem || !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(J)+16)) = Z9
	PN = PM
	iW = J + 16
gl:
	gR = iW + 8
	if guarded && uint64(gR) >= m.MaxMem || !guarded && uint64(gR)|(m.MemSize.Load()-uint64(gR+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(gR))) = PN
	if guarded && uint64(iW) >= m.MaxMem || !guarded && uint64(iW)|(m.MemSize.Load()-uint64(iW+8)) >= 1<<48 {
		panic(oob{})
	}
	arN = *(*int64)(unsafe.Add(a, uint64(iW)))
	if guarded && uint64(b+144) >= m.MaxMem || !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144))) = arN
	if !guarded && uint64(gR)|(m.MemSize.Load()-uint64(gR+8)) >= 1<<48 {
		panic(oob{})
	}
	arO = *(*int64)(unsafe.Add(a, uint64(gR)))
	if !guarded && uint64(b+152)|(m.MemSize.Load()-uint64(b+152+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+152))) = arO
	m.G0 = J + 48
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+152)) >= 1<<48 {
		panic(oob{})
	}
	aaa = *(*int64)(unsafe.Add(a, uint64(b)+144))
	if c&536870912 != 0 {
		goto gm
	}
	PQ = 31
	PR = c & PQ
	if PR == PQ {
		goto cm
	}
	pg = e
	j5 = PR
gn:
	if c < 0 {
		goto gp
	}
	aab = aaa & 4294967295
gq:
	if guarded && uint64(pg+base.I64_extend_i32_u(j5)<<3) >= m.MaxMem || !guarded && uint64(pg+base.I64_extend_i32_u(j5)<<3)|(m.MemSize.Load()-uint64(pg+base.I64_extend_i32_u(j5)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(pg+base.I64_extend_i32_u(j5)<<3))) = aab
cm:
	l = 0
	goto a
cn:
	switch base.I32_wrap_i64(base.I64_extend_i32_u(int32(uint32(c)>>13))&7) - 1 {
	case 0:
		goto gr
	case 1:
		goto gs
	case 2, 6:
		gO = fp
		goto N
	case 3:
		goto gt
	case 4:
		goto gu
	case 5:
		goto gv
	default:
	}
	gO = fp & 255
N:
	j2 = 31
	OY = int32(uint32(c) >> (uint(j2) % 32))
	if guarded && uint64(e+base.I64_extend_i32_u(int32(uint32(c)>>5)&j2)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(int32(uint32(c)>>5)&j2)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(int32(uint32(c)>>5)&j2)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	Z1 = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(int32(uint32(c)>>5)&j2)<<3)))
	if c < 0 {
		goto gw
	}
	ec = Z1 & 4294967295
gx:
	uP = gO << (uint(base.I64_extend_i32_u(int32(uint32(c)>>10)&7)) % 64)
	arH = m.G0
	I = arH - 48
	m.G0 = I
	if int32(uint32(c&1073741824)>>30)&1 != 0 {
		goto gy
	}
	if OY&1 != 0 {
		goto gz
	}
	aiZ = 0
	if guarded && uint64(I) >= m.MaxMem || !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+41)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(I)+40)) = uint8(aiZ)
	yR = base.I32_wrap_i64(ec)
	Ph = base.I32_wrap_i64(uP)
	hZ = yR + Ph
	Pi = base.B2i32(uint32(hZ) < uint32(yR))
	*(*uint8)(unsafe.Add(a, uint64(I)+32)) = uint8(Pi)
	if hZ != 0 {
		goto gA
	}
	Pj = 1073741824
gB:
	Z4 = base.I64_extend_i32_u(hZ)
	Pk = int32(uint32((hZ^yR)&(hZ^Ph))>>3)&268435456 | (Pi<<29 | Pj)
gC:
	if guarded && uint64(I) >= m.MaxMem || !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(I)+16)) = Z4
	Pl = Pk
	iT = I + 16
gD:
	gP = iT + 8
	if guarded && uint64(gP) >= m.MaxMem || !guarded && uint64(gP)|(m.MemSize.Load()-uint64(gP+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(gP))) = Pl
	if guarded && uint64(iT) >= m.MaxMem || !guarded && uint64(iT)|(m.MemSize.Load()-uint64(iT+8)) >= 1<<48 {
		panic(oob{})
	}
	arI = *(*int64)(unsafe.Add(a, uint64(iT)))
	if guarded && uint64(b+144) >= m.MaxMem || !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144))) = arI
	if !guarded && uint64(gP)|(m.MemSize.Load()-uint64(gP+8)) >= 1<<48 {
		panic(oob{})
	}
	arJ = *(*int64)(unsafe.Add(a, uint64(gP)))
	if !guarded && uint64(b+152)|(m.MemSize.Load()-uint64(b+152+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+152))) = arJ
	m.G0 = I + 48
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+152)) >= 1<<48 {
		panic(oob{})
	}
	Z5 = *(*int64)(unsafe.Add(a, uint64(b)+144))
	if c&536870912 != 0 {
		goto gE
	}
	j3 = c & 31
	pf = e
gF:
	if c < 0 {
		goto gG
	}
	Z6 = Z5 & 4294967295
gH:
	if guarded && uint64(pf+base.I64_extend_i32_u(j3)<<3) >= m.MaxMem || !guarded && uint64(pf+base.I64_extend_i32_u(j3)<<3)|(m.MemSize.Load()-uint64(pf+base.I64_extend_i32_u(j3)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(pf+base.I64_extend_i32_u(j3)<<3))) = Z6
gI:
	l = 0
	goto a
co:
	OS = 31
	jZ = int32(uint32(c)>>16) & OS
	if jZ != OS {
		goto gJ
	}
	dl = N
gK:
	OT = GI & 7
	OU = 31
	j0 = int32(uint32(c)>>10) & OU
	if j0 != OU {
		goto gL
	}
	BJ = N
gM:
	OV = c & 32768
	switch OT {
	case 0:
		goto gN
	case 1, 5:
		goto gO
	case 2:
		goto gP
	default:
	case 6:
		goto gQ
	}
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	pa = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(pa) >= m.MaxMem || !guarded && uint64(pa)|(m.MemSize.Load()-uint64(pa+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(pa)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(pa)+8)) = 3
	l = 2
	goto a
b:
	if guarded && uint64(al) >= m.MaxMem || !guarded && uint64(al)|(m.MemSize.Load()-uint64(al+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(al))) = uint8(av)
	aiY = 0
	if guarded && uint64(ak) >= m.MaxMem || !guarded && uint64(ak)|(m.MemSize.Load()-uint64(ak+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(ak))) = uint16(aiY)
	l = av
	goto a
bb:
	ak = b + 144
	al = b + 224
	av = yP
	goto b
cp:
	*(*int32)(unsafe.Add(a, uint64(e)+264)) = c << 28
	yP = 0
	goto bb
cq:
	Ot = 31
	hV = int32(uint32(c)>>16) & Ot
	Ou = int32(uint32(c) >> (uint(Ot) % 32))
	if c < 0 {
		goto gR
	}
	eb = BF & 4294967295
gS:
	if c&2048 != 0 {
		goto gT
	}
	if hV != 31 {
		goto gU
	}
	BG = N
gV:
	if c < 0 {
		goto gW
	}
	ZF = BG & 4294967295
gX:
	o9 = ZF
gY:
	arC = m.G0
	H = arC - 48
	m.G0 = H
	if int32(uint32(c&1073741824)>>30)&1 != 0 {
		goto gZ
	}
	if Ou&1 != 0 {
		goto g0
	}
	aiW = 0
	if guarded && uint64(H) >= m.MaxMem || !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+41)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(H)+40)) = uint8(aiW)
	yO = base.I32_wrap_i64(eb)
	ON = base.I32_wrap_i64(o9)
	hX = yO + ON
	OO = base.B2i32(uint32(hX) < uint32(yO))
	*(*uint8)(unsafe.Add(a, uint64(H)+32)) = uint8(OO)
	if hX != 0 {
		goto g1
	}
	OP = 1073741824
g2:
	ZI = base.I64_extend_i32_u(hX)
	OQ = int32(uint32((hX^yO)&(hX^ON))>>3)&268435456 | (OO<<29 | OP)
g3:
	if guarded && uint64(H) >= m.MaxMem || !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(H)+16)) = ZI
	OR = OQ
	iO = H + 16
g4:
	gN = iO + 8
	if guarded && uint64(gN) >= m.MaxMem || !guarded && uint64(gN)|(m.MemSize.Load()-uint64(gN+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(gN))) = OR
	if guarded && uint64(iO) >= m.MaxMem || !guarded && uint64(iO)|(m.MemSize.Load()-uint64(iO+8)) >= 1<<48 {
		panic(oob{})
	}
	arD = *(*int64)(unsafe.Add(a, uint64(iO)))
	if guarded && uint64(b+144) >= m.MaxMem || !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144))) = arD
	if !guarded && uint64(gN)|(m.MemSize.Load()-uint64(gN+8)) >= 1<<48 {
		panic(oob{})
	}
	arE = *(*int64)(unsafe.Add(a, uint64(gN)))
	if !guarded && uint64(b+152)|(m.MemSize.Load()-uint64(b+152+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+152))) = arE
	m.G0 = H + 48
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+156)) >= 1<<48 {
		panic(oob{})
	}
	aiX = *(*int32)(unsafe.Add(a, uint64(b)+152))
	*(*int32)(unsafe.Add(a, uint64(e)+264)) = aiX
	yP = 0
	goto bb
ae:
	Or = 0
	ZC = b + 144
	ZD = b + 224
	Os = 31
	jY = c & Os
	if jY == Os {
		ak = ZC
		al = ZD
		av = Or
		goto b
	}
	if 0 <= c {
		goto g5
	}
	ZE = iL
g6:
	if guarded && uint64(e+base.I64_extend_i32_u(jY)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(jY)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(jY)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(jY)<<3))) = ZE
	ak = ZC
	al = ZD
	av = Or
	goto b
bc:
	Oq = 31
	jX = int32(uint32(c)>>5) & Oq
	if jX != Oq {
		goto g7
	}
	BE = 0
g8:
	if 0 <= c {
		goto g9
	}
	ZB = BE
ha:
	iL = ZB
	goto ae
cr:
	if 0 <= c {
		goto hb
	}
	o8 = BD
hc:
	Op = 1
	switch int32(uint32(c)>>29)&2 | int32(uint32(c)>>10)&Op - Op {
	case 0:
		goto hd
	case 1:
		goto he
	case 2:
		goto hf
	default:
		iL = o8
		goto ae
	}
hg:
	N7 = 31
	jU = int32(uint32(c)>>5) & N7
	if jU != N7 {
		goto hh
	}
	o7 = N
hi:
	N8 = 31
	jV = int32(uint32(c)>>16) & N8
	if jV != N8 {
		goto hj
	}
	Bz = N
hk:
	if c < 0 {
		goto hl
	}
	Zx = Bz & 4294967295
hm:
	BA = base.I64_extend_i32_s(c<<1>>31) ^ Zx
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+268)) >= 1<<48 {
		panic(oob{})
	}
	aiV = *(*int32)(unsafe.Add(a, uint64(e)+264))
	N9 = aiV & 536870912
	if c < 0 {
		goto hn
	}
	yL = base.I32_wrap_i64(o7)
	Oh = base.I32_wrap_i64(BA)
	yM = yL + Oh
	Oi = 29
	hU = yM + int32(uint32(N9)>>(uint(Oi)%32))
	Oj = base.B2i32(uint32(hU) < uint32(yM))
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+145)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+144)) = uint8(Oj)
	Ok = base.B2i32(uint32(yM) < uint32(yL))
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+225)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(Ok)
	if hU != 0 {
		goto ho
	}
	Ol = 1073741824
hp:
	BC = base.I64_extend_i32_u(hU)
	Om = int32(uint32((yL^hU)&(hU^Oh))>>3)&268435456 | ((Ok|Oj)&1<<(uint(Oi)%32) | Ol)
hq:
	if c&536870912 != 0 {
		goto hr
	}
hs:
	Zy = b + 144
	Zz = b + 224
	On = 0
	Oo = 31
	jW = c & Oo
	if jW == Oo {
		ak = Zy
		al = Zz
		av = On
		goto b
	}
	uM = *(*int64)(unsafe.Add(a, uint64(l1)))
	if c < 0 {
		goto ht
	}
	ZA = BC & 4294967295
hu:
	if guarded && uint64(uM+base.I64_extend_i32_u(jW)<<3) >= m.MaxMem || !guarded && uint64(uM+base.I64_extend_i32_u(jW)<<3)|(m.MemSize.Load()-uint64(uM+base.I64_extend_i32_u(jW)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(uM+base.I64_extend_i32_u(jW)<<3))) = ZA
	ak = Zy
	al = Zz
	av = On
	goto b
cs:
	switch int32(uint32(c)>>10) & 63 {
	case 0:
		goto hv
	case 1:
		goto hw
	case 2:
		goto hx
	case 3:
		goto hy
	case 4:
		goto hz
	case 5:
		goto hA
	default:
	}
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	o5 = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(o5) >= m.MaxMem || !guarded && uint64(o5)|(m.MemSize.Load()-uint64(o5+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(o5)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(o5)+8)) = 3
	ak = b + 144
	al = b + 224
	av = 2
	goto b
ct:
	Lp = 31
	c0 = int32(uint32(c)>>16) & Lp
	if c0 != Lp {
		goto hB
	}
	ea = N
hC:
	aiQ = base.B2i32(c < 0)
	if c < 0 {
		goto hD
	}
	uI = ea & 4294967295
hE:
	hS = int32(uint32(c) >> 10)
	switch hS&63 - 2 {
	case 0:
		goto hF
	case 1:
		goto hG
	default:
	case 6, 7, 8, 9:
		goto hH
	}
	if c&57344 != 16384 {
		goto hI
	}
	Ls = 3
	Lt = 0
	if base.B2i32(hS&Ls == Ls)^base.B2i32(c < Lt) == Lt {
		goto hJ
	}
hK:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	o4 = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(o4) >= m.MaxMem || !guarded && uint64(o4)|(m.MemSize.Load()-uint64(o4+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(o4)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(o4)+8)) = 3
	ak = b + 144
	al = b + 224
	av = 2
	goto b
hL:
	if 1073741823 < uint32(c) {
		goto cu
	}
	if bt != 3 {
		goto cu
	}
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	oZ = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(oZ) >= m.MaxMem || !guarded && uint64(oZ)|(m.MemSize.Load()-uint64(oZ+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(oZ)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(oZ)+8)) = 3
	l = 2
	goto a
hM:
	if 1073741823 < uint32(c) {
		goto cv
	}
	if bt != 3 {
		goto cv
	}
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	oX = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(oX) >= m.MaxMem || !guarded && uint64(oX)|(m.MemSize.Load()-uint64(oX+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(oX)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(oX)+8)) = 3
	l = 2
	goto a
hN:
	if bt != 3 {
		goto hO
	}
hP:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	oV = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(oV) >= m.MaxMem || !guarded && uint64(oV)|(m.MemSize.Load()-uint64(oV+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(oV)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(oV)+8)) = 3
	l = 2
	goto a
hQ:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	oU = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(oU) >= m.MaxMem || !guarded && uint64(oU)|(m.MemSize.Load()-uint64(oU+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(oU)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(oU)+8)) = 3
	l = 2
	goto a
hR:
	if uint32(c) <= 1073741823 {
		goto hS
	}
	iJ = e + base.I64_extend_i32_u(bC)<<4
	if bD != 31 {
		goto hT
	}
	oT = N
hU:
	YA = iJ + 288
	if guarded && uint64(iJ) >= m.MaxMem || !guarded && uint64(iJ)|(m.MemSize.Load()-uint64(iJ+304)) >= 1<<48 {
		panic(oob{})
	}
	uC = *(*int64)(unsafe.Add(a, uint64(iJ)+296))
	uD = *(*int64)(unsafe.Add(a, uint64(iJ)+288))
	bj = base.I64_extend_i32_u(jc)
	switch bt - 1 {
	case 0:
		goto hV
	case 1:
		goto hW
	case 2:
		goto hX
	default:
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+152)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+144)) = uD
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+160)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = uC
	if guarded && uint64(b+144+bj) >= m.MaxMem || !guarded && uint64(b+144+bj)|(m.MemSize.Load()-uint64(b+144+bj+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b+144+bj))) = uint8(oT)
	aiy = int32(*(*uint8)(unsafe.Add(a, uint64(b)+144)))
	aiz = int32(*(*uint8)(unsafe.Add(a, uint64(b)+145)))
	sm = 8
	aiA = int32(*(*uint8)(unsafe.Add(a, uint64(b)+147)))
	sn = 24
	aiB = int32(*(*uint8)(unsafe.Add(a, uint64(b)+146)))
	so = 16
	aiC = int32(*(*uint8)(unsafe.Add(a, uint64(b)+148)))
	aiD = int32(*(*uint8)(unsafe.Add(a, uint64(b)+149)))
	aiE = int32(*(*uint8)(unsafe.Add(a, uint64(b)+151)))
	aiF = int32(*(*uint8)(unsafe.Add(a, uint64(b)+150)))
	YB = 32
	aiG = int32(*(*uint8)(unsafe.Add(a, uint64(b)+152)))
	aiH = int32(*(*uint8)(unsafe.Add(a, uint64(b)+153)))
	aiI = int32(*(*uint8)(unsafe.Add(a, uint64(b)+155)))
	aiJ = int32(*(*uint8)(unsafe.Add(a, uint64(b)+154)))
	aiK = int32(*(*uint8)(unsafe.Add(a, uint64(b)+156)))
	aiL = int32(*(*uint8)(unsafe.Add(a, uint64(b)+157)))
	aiM = int32(*(*uint8)(unsafe.Add(a, uint64(b)+159)))
	aiN = int32(*(*uint8)(unsafe.Add(a, uint64(b)+158)))
	YC = base.I64_extend_i32_u(aiy|aiz<<(uint(sm)%32)|(aiA<<(uint(sn)%32)|aiB<<(uint(so)%32))) | base.I64_extend_i32_u(aiC|aiD<<(uint(sm)%32)|(aiE<<(uint(sn)%32)|aiF<<(uint(so)%32)))<<(uint(YB)%64)
	YD = base.I64_extend_i32_u(aiG|aiH<<(uint(sm)%32)|(aiI<<(uint(sn)%32)|aiJ<<(uint(so)%32))) | base.I64_extend_i32_u(aiK|aiL<<(uint(sm)%32)|(aiM<<(uint(sn)%32)|aiN<<(uint(so)%32)))<<(uint(YB)%64)
hY:
	*(*int64)(unsafe.Add(a, uint64(YA)+8)) = YD
	*(*int64)(unsafe.Add(a, uint64(YA))) = YC
	l = 0
	goto a
hZ:
	if base.B2i32(bt != 3)^base.B2i32(1073741823 < uint32(c)) == 0 {
		goto h0
	}
	oR = e + base.I64_extend_i32_u(bD)<<4
	if guarded && uint64(oR) >= m.MaxMem || !guarded && uint64(oR)|(m.MemSize.Load()-uint64(oR+304)) >= 1<<48 {
		panic(oob{})
	}
	uz = *(*int64)(unsafe.Add(a, uint64(oR)+296))
	uA = *(*int64)(unsafe.Add(a, uint64(oR)+288))
	bi = base.I64_extend_i32_u(jc)
	switch bt - 1 {
	case 0:
		goto h1
	case 1:
		goto h2
	case 2:
		goto h3
	default:
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+152)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+144)) = uA
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+160)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = uz
	if guarded && uint64(b+144+bi) >= m.MaxMem || !guarded && uint64(b+144+bi)|(m.MemSize.Load()-uint64(b+144+bi+1)) >= 1<<48 {
		panic(oob{})
	}
	arf = int64(*(*uint8)(unsafe.Add(a, uint64(b+144+bi))))
	uB = arf
bd:
	Lf = 0
	if bC == 31 {
		l = Lf
		goto a
	}
	if guarded && uint64(e+base.I64_extend_i32_u(bC)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(bC)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(bC)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(bC)<<3))) = uB
	l = Lf
	goto a
cw:
	oC = aO<<56 | int64(uint64(cm)>>8)
	a5 = q0<<4 + 16
	if uint32(base.I32_wrap_i64(cm)&255) < uint32(a5) {
		goto h4
	}
	KY = KX
h5:
	oD = aO<<48 | int64(uint64(cm)>>16)
	if uint32(base.I32_wrap_i64(oC)&255) < uint32(a5) {
		goto h6
	}
	KZ = KW
h7:
	Yx = 32
	oE = aO<<40 | int64(uint64(cm)>>24)
	if uint32(base.I32_wrap_i64(oD)&255) < uint32(a5) {
		goto h8
	}
	K0 = KV
h9:
	oF = aO<<(uint(Yx)%64) | int64(uint64(cm)>>(uint(Yx)%64))
	if uint32(base.I32_wrap_i64(oE)&255) < uint32(a5) {
		goto ia
	}
	K1 = KU
ib:
	oG = aO<<24 | int64(uint64(cm)>>40)
	if uint32(base.I32_wrap_i64(oF)&255) < uint32(a5) {
		goto ic
	}
	K2 = KT
id:
	oH = aO<<16 | int64(uint64(cm)>>48)
	if uint32(base.I32_wrap_i64(oG)&255) < uint32(a5) {
		goto ie
	}
	K3 = KS
ig:
	oI = aO<<8 | int64(uint64(cm)>>56)
	if uint32(base.I32_wrap_i64(oH)&255) < uint32(a5) {
		goto ih
	}
	K4 = KR
ii:
	if uint32(base.I32_wrap_i64(oI)&255) < uint32(a5) {
		goto ij
	}
	K5 = KQ
ik:
	oJ = int64(uint64(aO) >> 8)
	if uint32(base.I32_wrap_i64(aO)&255) < uint32(a5) {
		goto il
	}
	K6 = KP
im:
	oK = int64(uint64(aO) >> 16)
	if uint32(base.I32_wrap_i64(oJ)&255) < uint32(a5) {
		goto in
	}
	K7 = KO
io:
	oL = int64(uint64(aO) >> 24)
	if uint32(base.I32_wrap_i64(oK)&255) < uint32(a5) {
		goto ip
	}
	K8 = KN
iq:
	oM = int64(uint64(aO) >> 32)
	if uint32(base.I32_wrap_i64(oL)&255) < uint32(a5) {
		goto ir
	}
	K9 = KM
is:
	oN = int64(uint64(aO) >> 40)
	if uint32(base.I32_wrap_i64(oM)&255) < uint32(a5) {
		goto it
	}
	La = KL
iu:
	oO = int64(uint64(aO) >> 48)
	if uint32(base.I32_wrap_i64(oN)&255) < uint32(a5) {
		goto iv
	}
	Lb = KJ
iw:
	oP = int64(uint64(aO) >> 56)
	if uint32(base.I32_wrap_i64(oO)&255) < uint32(a5) {
		goto ix
	}
	Lc = KK
iy:
	if uint32(base.I32_wrap_i64(oP)) < uint32(a5) {
		goto iz
	}
	Ld = KI
iA:
	gM = gs + base.I64_extend_i32_u(G3)<<4
	sj = 8
	sk = 24
	sl = 16
	jO = 255
	Yy = 32
	if guarded && uint64(gM) >= m.MaxMem || !guarded && uint64(gM)|(m.MemSize.Load()-uint64(gM+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(gM))) = base.I64_extend_i32_u(KZ<<(uint(sj)%32)|KY|(K1<<(uint(sk)%32)|K0<<(uint(sl)%32))) | base.I64_extend_i32_u(K3<<(uint(sj)%32)|K2|(K5<<(uint(sk)%32)|K4&jO<<(uint(sl)%32)))<<(uint(Yy)%64)
	Le = 65535
	if 1073741824 <= uint32(c) {
		goto iB
	}
	Yz = 0
iC:
	if !guarded && uint64(gM)|(m.MemSize.Load()-uint64(gM+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(gM)+8)) = Yz
	l = 0
	goto a
be:
	oB = Bo + Bp<<4
	if 1073741823 < uint32(c) {
		goto iD
	}
	Yw = 0
iE:
	if guarded && uint64(oB) >= m.MaxMem || !guarded && uint64(oB)|(m.MemSize.Load()-uint64(oB+304)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(oB)+296)) = Yw
	*(*int64)(unsafe.Add(a, uint64(oB)+288)) = Bq
	l = 0
	goto a
iF:
	aP = gs + base.I64_extend_i32_u(G3)<<4
	if guarded && uint64(aP) >= m.MaxMem || !guarded && uint64(aP)|(m.MemSize.Load()-uint64(aP+16)) >= 1<<48 {
		panic(oob{})
	}
	ah2 = int32(*(*uint8)(unsafe.Add(a, uint64(aP)+15)))
	ah3 = int32(*(*uint8)(unsafe.Add(a, uint64(aP)+14)))
	ah4 = int32(*(*uint8)(unsafe.Add(a, uint64(aP)+13)))
	ah5 = int32(*(*uint8)(unsafe.Add(a, uint64(aP)+12)))
	ah6 = int32(*(*uint8)(unsafe.Add(a, uint64(aP)+11)))
	ah7 = int32(*(*uint8)(unsafe.Add(a, uint64(aP)+10)))
	ah8 = int32(*(*uint8)(unsafe.Add(a, uint64(aP)+9)))
	ah9 = int32(*(*uint8)(unsafe.Add(a, uint64(aP)+8)))
	aia = int32(*(*uint8)(unsafe.Add(a, uint64(aP)+7)))
	aib = int32(*(*uint8)(unsafe.Add(a, uint64(aP)+6)))
	aic = int32(*(*uint8)(unsafe.Add(a, uint64(aP)+5)))
	aid = int32(*(*uint8)(unsafe.Add(a, uint64(aP)+4)))
	aie = int32(*(*uint8)(unsafe.Add(a, uint64(aP)+3)))
	aif = int32(*(*uint8)(unsafe.Add(a, uint64(aP)+2)))
	aig = int32(*(*uint8)(unsafe.Add(a, uint64(aP)+1)))
	aih = int32(*(*uint8)(unsafe.Add(a, uint64(aP))))
	KI = ah2
	KJ = ah4
	KK = ah3
	KL = ah5
	KM = ah6
	KN = ah7
	KO = ah8
	KP = ah9
	KQ = aia
	KR = aib
	KS = aic
	KT = aid
	KU = aie
	KV = aif
	KW = aig
	KX = aih
	goto cw
iG:
	switch CX {
	case 0:
		goto hL
	case 1:
		goto hM
	default:
		goto hQ
	case 3:
		goto hR
	case 5:
		goto hN
	case 7:
		goto hZ
	}
iH:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	oA = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(oA) >= m.MaxMem || !guarded && uint64(oA)|(m.MemSize.Load()-uint64(oA+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(oA)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(oA)+8)) = 3
	l = 2
	goto a
iI:
	if guarded && uint64(e+base.I64_extend_i32_u(cY)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(cY)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(cY)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	are = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(cY)<<3)))
	cv = are
	goto ct
iJ:
	if guarded && uint64(e+base.I64_extend_i32_u(jt)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(jt)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(jt)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	ard = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(jt)<<3)))
	dk = ard
	goto co
iK:
	if guarded && uint64(e+base.I64_extend_i32_u(jr)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(jr)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(jr)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	arc = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(jr)<<3)))
	gQ = arc
	goto cl
iL:
	if guarded && uint64(e+base.I64_extend_i32_u(jq)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(jq)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(jq)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	arb = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(jq)<<3)))
	BQ = arb
	goto ck
iM:
	uy = *(*int64)(unsafe.Add(a, uint64(l1)))
	ara = *(*int64)(unsafe.Add(a, uint64(b)+144))
	if guarded && uint64(uy+base.I64_extend_i32_u(jm)<<3) >= m.MaxMem || !guarded && uint64(uy+base.I64_extend_i32_u(jm)<<3)|(m.MemSize.Load()-uint64(uy+base.I64_extend_i32_u(jm)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(uy+base.I64_extend_i32_u(jm)<<3))) = ara
	goto cg
iN:
	ux = *(*int64)(unsafe.Add(a, uint64(l1)))
	if wU != 0 {
		goto iO
	}
	Yv = UD
iP:
	if guarded && uint64(ux+base.I64_extend_i32_u(bV)<<3) >= m.MaxMem || !guarded && uint64(ux+base.I64_extend_i32_u(bV)<<3)|(m.MemSize.Load()-uint64(ux+base.I64_extend_i32_u(bV)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ux+base.I64_extend_i32_u(bV)<<3))) = Yv
	goto cf
iQ:
	uw = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(uw+base.I64_extend_i32_u(T)<<3) >= m.MaxMem || !guarded && uint64(uw+base.I64_extend_i32_u(T)<<3)|(m.MemSize.Load()-uint64(uw+base.I64_extend_i32_u(T)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(uw+base.I64_extend_i32_u(T)<<3))) = T6
	goto ca
iR:
	if guarded && uint64(e+base.I64_extend_i32_u(T)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(T)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(T)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	aq9 = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(T)<<3)))
	abL = aq9
	goto b8
iS:
	if guarded && uint64(e+base.I64_extend_i32_u(T)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(T)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(T)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	aq8 = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(T)<<3)))
	v1 = aq8
	goto b6
iT:
	uv = *(*int64)(unsafe.Add(a, uint64(l1)))
	aq7 = *(*int64)(unsafe.Add(a, uint64(b)+144))
	if guarded && uint64(uv+base.I64_extend_i32_u(T)<<3) >= m.MaxMem || !guarded && uint64(uv+base.I64_extend_i32_u(T)<<3)|(m.MemSize.Load()-uint64(uv+base.I64_extend_i32_u(T)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(uv+base.I64_extend_i32_u(T)<<3))) = aq7
	goto b4
iU:
	if guarded && uint64(e+base.I64_extend_i32_u(ji)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(ji)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(ji)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	aq6 = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(ji)<<3)))
	CC = aq6
	goto bZ
iV:
	if guarded && uint64(e+base.I64_extend_i32_u(jg)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(jg)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(jg)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	aq5 = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(jg)<<3)))
	CD = aq5
	goto bY
iW:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	oz = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(oz) >= m.MaxMem || !guarded && uint64(oz)|(m.MemSize.Load()-uint64(oz+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(oz)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(oz)+8)) = 3
	ko = 2
	goto W
iX:
	qC = e
	kp = c & 31
	goto bT
iY:
	ox = e + 288
	jN = 31
	oy = 4
	if guarded && uint64(ox+base.I64_extend_i32_u(int32(uint32(c)>>5)&jN)<<(uint(oy)%64)) >= m.MaxMem || !guarded && uint64(ox+base.I64_extend_i32_u(int32(uint32(c)>>5)&jN)<<(uint(oy)%64))|(m.MemSize.Load()-uint64(ox+base.I64_extend_i32_u(int32(uint32(c)>>5)&jN)<<(uint(oy)%64)+8)) >= 1<<48 {
		panic(oob{})
	}
	Bn = *(*int64)(unsafe.Add(a, uint64(ox+base.I64_extend_i32_u(int32(uint32(c)>>5)&jN)<<(uint(oy)%64))))
	d9 = ox + base.I64_extend_i32_u(c&jN)<<(uint(oy)%64)
	if guarded && uint64(d9) >= m.MaxMem || !guarded && uint64(d9)|(m.MemSize.Load()-uint64(d9+8)) >= 1<<48 {
		panic(oob{})
	}
	aq4 = *(*int64)(unsafe.Add(a, uint64(d9)))
	if !guarded && uint64(d9)|(m.MemSize.Load()-uint64(d9+16)) >= 1<<48 {
		panic(oob{})
	}
	uu = *(*int64)(unsafe.Add(a, uint64(d9)+8))
	Ys = 63
	Yt = 56
	Yu = 7
	*(*int64)(unsafe.Add(a, uint64(d9))) = aq4 + (base.I64_rotl(uu, Ys) ^ base.I64_rotl(uu, Yt) ^ int64(uint64(uu)>>(uint(Yu)%64)))
	*(*int64)(unsafe.Add(a, uint64(d9)+8)) = uu + (base.I64_rotl(Bn, Ys) ^ base.I64_rotl(Bn, Yt) ^ int64(uint64(Bn)>>(uint(Yu)%64)))
	cW = l0
	cX = b
	goto j
iZ:
	m.StepsLeft = d - 1
	Fn17719(m, b+82, l1, c)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+84)) >= 1<<48 {
		panic(oob{})
	}
	KH = int32(*(*uint16)(unsafe.Add(a, uint64(b)+82)))
	if KH != 0 {
		goto i0
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+85)) >= 1<<48 {
		panic(oob{})
	}
	ah1 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+84)))
	l = ah1
	goto a
i1:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	ow = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(ow) >= m.MaxMem || !guarded && uint64(ow)|(m.MemSize.Load()-uint64(ow+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ow)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(ow)+8)) = 3
	ax = b + 144
	ay = b + 224
	aM = 2
	goto d
bf:
	HM = c & -12710912
	if HM == 1311246336 {
		goto i2
	}
	if c&-14644224 == 1577058304 {
		goto i3
	}
	if HM == 1579681792 {
		goto i4
	}
	if c&-2052096 == -832536576 {
		goto i5
	}
	if c&-4096 == -826245120 {
		goto i6
	}
	if c&-8355840 == -838860800 {
		goto i7
	}
	if c&-2097152 == -830472192 {
		goto i8
	}
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	ov = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(ov) >= m.MaxMem || !guarded && uint64(ov)|(m.MemSize.Load()-uint64(ov+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ov)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(ov)+8)) = 3
	ai = l0
	aW = b
	aT = 2
	goto c
i9:
	GZ = c & 790662144
	if GZ != 234883072 {
		goto ja
	}
	dv = int32(uint32(c) >> 12)
	if dv&3 != 0 {
		goto jb
	}
jc:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	no = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(no) >= m.MaxMem || !guarded && uint64(no)|(m.MemSize.Load()-uint64(no+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(no)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(no)+8)) = 3
	ai = l0
	aW = b
	aT = 2
	goto c
jd:
	Vy = e + 288
	Vz = 4
	L = Vy + base.I64_extend_i32_u(bC)<<(uint(Vz)%64)
	nh = Vy + base.I64_extend_i32_u(bD)<<(uint(Vz)%64)
	if guarded && uint64(nh) >= m.MaxMem || !guarded && uint64(nh)|(m.MemSize.Load()-uint64(nh+16)) >= 1<<48 {
		panic(oob{})
	}
	tM = *(*int64)(unsafe.Add(a, uint64(nh)+8))
	tN = *(*int64)(unsafe.Add(a, uint64(nh)))
	bg = base.I64_extend_i32_u(int32(uint32(CX) >> (uint(bt) % 32)))
	bh = base.I64_extend_i32_u(jc)
	switch bt - 1 {
	case 0:
		goto je
	case 1:
		goto jf
	case 2:
		goto jg
	default:
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+136)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+128)) = tN
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+144)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+136)) = tM
	eX = b + 128
	if guarded && uint64(eX|bg) >= m.MaxMem || !guarded && uint64(eX|bg)|(m.MemSize.Load()-uint64(eX|bg+1)) >= 1<<48 {
		panic(oob{})
	}
	afK = int32(*(*uint8)(unsafe.Add(a, uint64(eX|bg))))
	if guarded && uint64(L) >= m.MaxMem || !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+8)) >= 1<<48 {
		panic(oob{})
	}
	apY = *(*int64)(unsafe.Add(a, uint64(L)))
	if !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+16)) >= 1<<48 {
		panic(oob{})
	}
	apZ = *(*int64)(unsafe.Add(a, uint64(L)+8))
	*(*int64)(unsafe.Add(a, uint64(b)+136)) = apZ
	*(*int64)(unsafe.Add(a, uint64(b)+128)) = apY
	if guarded && uint64(eX+bh) >= m.MaxMem || !guarded && uint64(eX+bh)|(m.MemSize.Load()-uint64(eX+bh+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eX+bh))) = uint8(afK)
	afL = int32(*(*uint8)(unsafe.Add(a, uint64(b)+136)))
	afM = int32(*(*uint8)(unsafe.Add(a, uint64(b)+137)))
	qW = 8
	afN = int32(*(*uint8)(unsafe.Add(a, uint64(b)+139)))
	qX = 24
	afO = int32(*(*uint8)(unsafe.Add(a, uint64(b)+138)))
	qY = 16
	afP = int32(*(*uint8)(unsafe.Add(a, uint64(b)+140)))
	afQ = int32(*(*uint8)(unsafe.Add(a, uint64(b)+141)))
	afR = int32(*(*uint8)(unsafe.Add(a, uint64(b)+143)))
	afS = int32(*(*uint8)(unsafe.Add(a, uint64(b)+142)))
	VA = 32
	afT = int32(*(*uint8)(unsafe.Add(a, uint64(b)+128)))
	afU = int32(*(*uint8)(unsafe.Add(a, uint64(b)+129)))
	afV = int32(*(*uint8)(unsafe.Add(a, uint64(b)+131)))
	afW = int32(*(*uint8)(unsafe.Add(a, uint64(b)+130)))
	afX = int32(*(*uint8)(unsafe.Add(a, uint64(b)+132)))
	afY = int32(*(*uint8)(unsafe.Add(a, uint64(b)+133)))
	afZ = int32(*(*uint8)(unsafe.Add(a, uint64(b)+135)))
	af0 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+134)))
	tO = base.I64_extend_i32_u(afL|afM<<(uint(qW)%32)|(afN<<(uint(qX)%32)|afO<<(uint(qY)%32))) | base.I64_extend_i32_u(afP|afQ<<(uint(qW)%32)|(afR<<(uint(qX)%32)|afS<<(uint(qY)%32)))<<(uint(VA)%64)
	tP = base.I64_extend_i32_u(afT|afU<<(uint(qW)%32)|(afV<<(uint(qX)%32)|afW<<(uint(qY)%32))) | base.I64_extend_i32_u(afX|afY<<(uint(qW)%32)|(afZ<<(uint(qX)%32)|af0<<(uint(qY)%32)))<<(uint(VA)%64)
bg:
	if guarded && uint64(L) >= m.MaxMem || !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(L)+8)) = tO
	*(*int64)(unsafe.Add(a, uint64(L))) = tP
	l = 0
	goto a
jh:
	if c&536901632 != 0 {
		goto ji
	}
	if c&983040 != 0 {
		goto jj
	}
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	ng = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(ng) >= m.MaxMem || !guarded && uint64(ng)|(m.MemSize.Load()-uint64(ng+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ng)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(ng)+8)) = 3
	l = 2
	goto a
dq:
	GB = c & 16777216
	if c&268435456 == 0 {
		goto jk
	}
	GI = int32(uint32(c) >> 21)
	if GB != 0 {
		goto jl
	}
	switch GI & 15 {
	case 0:
		goto jm
	default:
	case 2:
		goto jn
	case 4:
		goto jo
	case 6:
		goto jp
	}
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	m9 = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(m9) >= m.MaxMem || !guarded && uint64(m9)|(m.MemSize.Load()-uint64(m9+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(m9)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(m9)+8)) = 3
	ak = b + 144
	al = b + 224
	av = 2
	goto b
dp:
	if c&-1107296256 != 201326592 {
		goto jq
	}
	if c&16777216 != 0 {
		goto jr
	}
	E = b + 90
	z4 = m.G0
	g = z4 - 96
	m.G0 = g
	w2 = c & 8388608
	if w2 != 0 {
		goto js
	}
	Gc = 4128768
jt:
	if c&Gc != 0 {
		goto ju
	}
	w3 = int32(uint32(c) >> 10)
	bW = c & 1073741824
	qP = 1
	Gd = 4
	switch int32(uint32(c)>>12) & 15 {
	case 0:
		qQ = Gd
		goto bh
	default:
	case 2:
		hK = Gd
		fA = K
		ej = qP
		goto O
	case 4:
		goto jv
	case 6:
		goto jw
	case 7:
		goto jx
	case 8:
		goto jy
	case 10:
		goto jz
	}
	ae7 = 2
	if guarded && uint64(E) >= m.MaxMem || !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(E)+2)) = uint8(ae7)
	ae8 = 0
	*(*uint16)(unsafe.Add(a, uint64(E))) = uint16(ae8)
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	mA = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(mA) >= m.MaxMem || !guarded && uint64(mA)|(m.MemSize.Load()-uint64(mA+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(mA)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(mA)+8)) = 3
A:
	m.G0 = g + 96
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+92)) >= 1<<48 {
		panic(oob{})
	}
	afI = int32(*(*uint16)(unsafe.Add(a, uint64(b)+90)))
	y8 = afI
	pG = b + 92
	goto cj
dt:
	if c&2080374784 == 335544320 {
		goto jA
	}
	DN = c & 2113929216
	if DN != 905969664 {
		goto jB
	}
	wI = 31
	jj = c & wI
	if jj == wI {
		acC = 0
		goto b0
	}
	if guarded && uint64(e+base.I64_extend_i32_u(jj)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(jj)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(jj)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	ak8 = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(jj)<<3)))
	acC = ak8
	goto b0
ds:
	switch int32(uint32(c)>>23)&7 - 2 {
	case 0:
		goto jC
	case 1:
		goto jD
	case 2:
		goto jE
	case 3:
		goto jF
	case 4:
		goto jG
	case 5:
		goto jH
	default:
	}
	TG = b + 144
	TH = b + 224
	DL = 31
	jh = c & DL
	if jh == DL {
		ax = TG
		ay = TH
		aM = K
		goto d
	}
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+264)) >= 1<<48 {
		panic(oob{})
	}
	TI = *(*int64)(unsafe.Add(a, uint64(e)+256))
	ac8 = base.B2i32(0 <= c)
	if 0 <= c {
		goto jI
	}
	TJ = TI & -4096
jJ:
	DM = 3
	TK = 43
	if 0 <= c {
		goto jK
	}
	TL = 31
jL:
	if guarded && uint64(e+base.I64_extend_i32_u(jh)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(jh)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(jh)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(jh)<<3))) = TJ + base.I64_extend_i32_u(int32(uint32(c)>>(uint(DM)%32))&2097148|int32(uint32(c)>>29)&DM)<<(uint(TK)%64)>>(uint(TL)%64)
	ax = TG
	ay = TH
	aM = K
	goto d
dr:
	if c&1342177280 == 268435456 {
		goto iZ
	}
	if c&-268435456 == -1073741824 {
		goto bf
	}
	if c < 0 {
		goto du
	}
	if c&1866337280 == 1311246336 {
		goto bf
	}
	if c&2132839424 == 1577058304 {
		goto bf
	}
	if c&268435456 != 0 {
		goto jM
	}
	CU = c & 266372096
	if c&253819904 == 236985344 {
		goto bi
	}
	if c&267912192 == 251659264 {
		goto bi
	}
	if CU == 234882048 {
		goto bi
	}
	if c&253789184 != 234881024 {
		goto bR
	}
bi:
	if CU != 234882048 {
		goto i9
	}
	if c&983040 == 0 {
		goto iH
	}
	wv = 31
	CV = int32(uint32(c)>>16) & wv
	CW = base.I32_ctz(CV)
	bt = CW & 3
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+113)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+112)) = uint8(bt)
	jc = int32(uint32(CV) >> (uint(CW+1) % 32))
	bC = c & wv
	CX = int32(uint32(c)>>11) & 15
	bD = int32(uint32(c)>>5) & wv
	if c&536870912 == 0 {
		goto iG
	}
	if 1073741823 < uint32(c) {
		goto jd
	}
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	kq = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(kq) >= m.MaxMem || !guarded && uint64(kq)|(m.MemSize.Load()-uint64(kq+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(kq)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(kq)+8)) = 3
	l = 2
	goto a
jM:
	if c&1608549376 == 1577059328 {
		goto jh
	}
	goto bR
jD:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	kA = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(kA) >= m.MaxMem || !guarded && uint64(kA)|(m.MemSize.Load()-uint64(kA+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(kA)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(kA)+8)) = 3
	ax = b + 144
	ay = b + 224
	aM = 2
	goto d
jH:
	if c&1612709888 == 0 {
		goto jN
	}
jO:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	ky = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(ky) >= m.MaxMem || !guarded && uint64(ky)|(m.MemSize.Load()-uint64(ky+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ky)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(ky)+8)) = 3
	ax = b + 144
	ay = b + 224
	aM = 2
	goto d
jG:
	DF = 3
	wG = int32(uint32(c)>>29) & DF
	if wG != DF {
		goto jP
	}
jQ:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	kw = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(kw) >= m.MaxMem || !guarded && uint64(kw)|(m.MemSize.Load()-uint64(kw+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(kw)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(kw)+8)) = 3
	km = 2
	goto X
jF:
	if c&-2143289344 == 4194304 {
		goto jR
	}
	Tu = base.I64_extend_i32_u(int32(uint32(c)>>17) & 48)
	sY = base.I64_extend_i32_u(int32(uint32(c)>>5)&65535) << (uint(Tu) % 64)
	bU = c & 31
	switch int32(uint32(c)>>29)&3 - 1 {
	case 0:
		goto i1
	case 1:
		goto jS
	case 2:
		goto jT
	default:
	}
	Tv = b + 144
	Tw = b + 224
	if bU == 31 {
		ax = Tv
		ay = Tw
		aM = K
		goto d
	}
	Tx = sY ^ -1
	if 0 <= c {
		goto jU
	}
	Ty = Tx
jV:
	if guarded && uint64(e+base.I64_extend_i32_u(bU)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(bU)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(bU)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(bU)<<3))) = Ty
	ax = Tv
	ay = Tw
	aM = K
	goto d
jE:
	if c&-2143289344 == 4194304 {
		goto jW
	}
	aN = b + 144
	Do = int32(uint32(c) >> 10)
	if 0 <= c {
		goto jX
	}
	wy = -64
jY:
	ak3 = m.G0
	cF = ak3 - 16
	m.G0 = cF
	if int32(uint32(c&4194304)>>22)&1 != 0 {
		goto jZ
	}
	Dp = 0
j0:
	Dq = (Do^-1)&63 | Dp
	if uint32(Dq) < 2 {
		goto j1
	}
	wz = base.I32_clz(Dq << 25)
	ds = int32(1) << (uint((6-wz)&7) % 32)
	Dr = 127
	if uint32(wy&Dr) < uint32(ds&Dr) {
		goto j2
	}
	qD = int32(int64(ds) + int64(int32(63)))
	wA = qD & Do
	Ds = 63
	if wA&Ds != qD&Ds {
		goto j3
	}
	zI = 0
	if guarded && uint64(aN) >= m.MaxMem || !guarded && uint64(aN)|(m.MemSize.Load()-uint64(aN+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aN))) = zI
	if !guarded && uint64(b+160)|(m.MemSize.Load()-uint64(b+160+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+160))) = zI
	*(*int64)(unsafe.Add(a, uint64(b+152))) = zI
bj:
	m.G0 = cF + 16
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+161)) >= 1<<48 {
		panic(oob{})
	}
	ac6 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+160)))
	if ac6 == 0 {
		goto iW
	}
	DE = 31
	je = int32(uint32(c)>>5) & DE
	if je == DE {
		CT = N
		goto bU
	}
	if guarded && uint64(e+base.I64_extend_i32_u(je)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(je)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(je)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	ak4 = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(je)<<3)))
	CT = ak4
	goto bU
jC:
	jd = 31
	CY = int32(uint32(c) >> (uint(jd) % 32))
	if guarded && uint64(e+base.I64_extend_i32_u(int32(uint32(c)>>5)&jd)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(int32(uint32(c)>>5)&jd)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(int32(uint32(c)>>5)&jd)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	Tg = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(int32(uint32(c)>>5)&jd)<<3)))
	if c < 0 {
		goto j4
	}
	dH = Tg & 4294967295
j5:
	Th = base.I64_extend_i32_u(int32(uint32(c)>>10) & 4095)
	if c&4194304 != 0 {
		goto j6
	}
	ks = Th
j7:
	akZ = m.G0
	F = akZ - 48
	m.G0 = F
	if int32(uint32(c&1073741824)>>30)&1 != 0 {
		goto j8
	}
	if CY&1 != 0 {
		goto j9
	}
	ac3 = 0
	if guarded && uint64(F) >= m.MaxMem || !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+41)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(F)+40)) = uint8(ac3)
	wx = base.I32_wrap_i64(dH)
	Dh = base.I32_wrap_i64(ks)
	hE = wx + Dh
	Di = base.B2i32(uint32(hE) < uint32(wx))
	*(*uint8)(unsafe.Add(a, uint64(F)+32)) = uint8(Di)
	if hE != 0 {
		goto ka
	}
	Dj = 1073741824
kb:
	Tk = base.I64_extend_i32_u(hE)
	Dk = int32(uint32((hE^wx)&(hE^Dh))>>3)&268435456 | (Di<<29 | Dj)
kc:
	if guarded && uint64(F) >= m.MaxMem || !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(F)+16)) = Tk
	Dl = Dk
	ib = F + 16
kd:
	fK = ib + 8
	if guarded && uint64(fK) >= m.MaxMem || !guarded && uint64(fK)|(m.MemSize.Load()-uint64(fK+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(fK))) = Dl
	if guarded && uint64(ib) >= m.MaxMem || !guarded && uint64(ib)|(m.MemSize.Load()-uint64(ib+8)) >= 1<<48 {
		panic(oob{})
	}
	ak0 = *(*int64)(unsafe.Add(a, uint64(ib)))
	if guarded && uint64(b+144) >= m.MaxMem || !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144))) = ak0
	if !guarded && uint64(fK)|(m.MemSize.Load()-uint64(fK+8)) >= 1<<48 {
		panic(oob{})
	}
	ak1 = *(*int64)(unsafe.Add(a, uint64(fK)))
	if !guarded && uint64(b+152)|(m.MemSize.Load()-uint64(b+152+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+152))) = ak1
	m.G0 = F + 48
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+152)) >= 1<<48 {
		panic(oob{})
	}
	Tl = *(*int64)(unsafe.Add(a, uint64(b)+144))
	if c&536870912 == 0 {
		goto iX
	}
	ac4 = *(*int32)(unsafe.Add(a, uint64(b)+152))
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+268)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e)+264)) = ac4
	Dm = 31
	Dn = c & Dm
	if Dn == Dm {
		goto bS
	}
	ak2 = *(*int64)(unsafe.Add(a, uint64(l1)))
	qC = ak2
	kp = Dn
	goto bT
j4:
	dH = Tg
	goto j5
j6:
	ks = Th << 12
	goto j7
j8:
	zE = ks ^ -1
	if CY&1 != 0 {
		goto ke
	}
	ww = base.I32_wrap_i64(dH)
	C5 = base.I32_wrap_i64(zE)
	C6 = ww + C5
	C7 = base.B2i32(uint32(C6) < uint32(ww))
	if guarded && uint64(F) >= m.MaxMem || !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(F)+32)) = uint8(C7)
	hD = C6 + 1
	C8 = base.B2i32(hD == 0)
	if !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+41)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(F)+40)) = uint8(C8)
	if hD != 0 {
		goto kf
	}
	C9 = 1073741824
kg:
	Tj = base.I64_extend_i32_u(hD)
	Da = int32(uint32((hD^ww)&(hD^C5))>>3)&268435456 | ((C7|C8)<<29 | C9)
kh:
	if guarded && uint64(F) >= m.MaxMem || !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(F))) = Tj
	Dl = Da
	ib = F
	goto kd
ke:
	Ti = dH + zE
	h9 = Ti + 1
	zF = 0
	CZ = base.B2i32(h9 == zF)
	if guarded && uint64(F) >= m.MaxMem || !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+41)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(F)+40)) = uint8(CZ)
	C0 = base.B2i32(uint64(Ti) < uint64(dH))
	*(*uint8)(unsafe.Add(a, uint64(F)+32)) = uint8(C0)
	if h9 < zF {
		goto ki
	}
	C1 = 0
kj:
	if h9 == zF {
		goto kk
	}
	C2 = C1
kl:
	C3 = (C0|CZ)&1<<29 | C2
	if (dH^h9)&(h9^zE) < 0 {
		goto km
	}
	C4 = C3
kn:
	Tj = h9
	Da = C4
	goto kh
ki:
	C1 = -2147483648
	goto kj
kk:
	C2 = 1073741824
	goto kl
km:
	C4 = C3 | 268435456
	goto kn
kf:
	C9 = hD & -2147483648
	goto kg
j9:
	Db = 0
	if guarded && uint64(F) >= m.MaxMem || !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+41)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(F)+40)) = uint8(Db)
	ia = dH + ks
	Dc = base.B2i32(uint64(ia) < uint64(dH))
	*(*uint8)(unsafe.Add(a, uint64(F)+32)) = uint8(Dc)
	if ia < 0 {
		goto ko
	}
	Dd = Db
kp:
	if ia == 0 {
		goto kq
	}
	De = Dd
kr:
	Df = Dc<<29 | De
	if (dH^ia)&(ks^ia) < 0 {
		goto ks
	}
	Dg = Df
kt:
	Tk = ia
	Dk = Dg
	goto kc
ko:
	Dd = -2147483648
	goto kp
kq:
	De = 1073741824
	goto kr
ks:
	Dg = Df | 268435456
	goto kt
ka:
	Dj = hE & -2147483648
	goto kb
jW:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	kt = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(kt) >= m.MaxMem || !guarded && uint64(kt)|(m.MemSize.Load()-uint64(kt+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(kt)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(kt)+8)) = 3
	ko = 2
	goto W
jX:
	wy = 32
	goto jY
jZ:
	Dp = 64
	goto j0
j1:
	zG = 0
	if guarded && uint64(aN) >= m.MaxMem || !guarded && uint64(aN)|(m.MemSize.Load()-uint64(aN+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aN))) = zG
	if !guarded && uint64(b+160)|(m.MemSize.Load()-uint64(b+160+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+160))) = zG
	*(*int64)(unsafe.Add(a, uint64(b+152))) = zG
	goto bj
j2:
	zH = 0
	if guarded && uint64(aN) >= m.MaxMem || !guarded && uint64(aN)|(m.MemSize.Load()-uint64(aN+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aN))) = zH
	if !guarded && uint64(b+160)|(m.MemSize.Load()-uint64(b+160+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+160))) = zH
	*(*int64)(unsafe.Add(a, uint64(b+152))) = zH
	goto bj
j3:
	zJ = -1
	Dt = wA&63 + 1
	Du = 25
	if Dt<<(uint(Du)%32)>>(uint(Du)%32) < 0 {
		goto ku
	}
	sW = zJ<<(uint(base.I64_extend_i32_u(Dt))%64) ^ zJ
kv:
	qE = int32(uint32(c)>>16) & qD
	if qE&63 != 0 {
		goto kw
	}
	zL = sW
kx:
	Dv = 1
	if guarded && uint64(aN) >= m.MaxMem || !guarded && uint64(aN)|(m.MemSize.Load()-uint64(aN+17)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aN)+16)) = uint8(Dv)
	zM = -1
	Dw = (wA-qE)&qD&63 + Dv
	Dx = 25
	if Dw<<(uint(Dx)%32)>>(uint(Dx)%32) < 0 {
		goto ky
	}
	zN = zM<<(uint(base.I64_extend_i32_u(Dw))%64) ^ zM
kz:
	if wy&127 == 64 {
		goto kA
	}
	sX = 4294967295
kB:
	if wz&7 != 0 {
		goto kC
	}
	*(*int64)(unsafe.Add(a, uint64(aN))) = zL & sX
	zQ = zN
cx:
	*(*int64)(unsafe.Add(a, uint64(aN)+8)) = zQ & sX
	goto bj
ku:
	sW = zJ
	goto kv
kw:
	zK = -1
	if wz&7 != 0 {
		goto kD
	}
	Tm = zK
kE:
	zL = (sW<<(uint(base.I64_extend_i32_u(ds-qE))%64) | int64(uint64(sW)>>(uint(base.I64_extend_i32_u(qE))%64))) & Tm
	goto kx
kD:
	Tm = zK<<(uint(base.I64_extend_i32_u(ds))%64) ^ zK
	goto kE
ky:
	zN = zM
	goto kz
kA:
	sX = -1
	goto kB
kC:
	wB = ds & 127
	if guarded && uint64(cF) >= m.MaxMem || !guarded && uint64(cF)|(m.MemSize.Load()-uint64(cF+15)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cF)+14)) = uint8(wB)
	Tn = -1
	To = Tn<<(uint(base.I64_extend_i32_u(ds))%64) ^ Tn
	Tp = zL & To
	qF = 25
	wC = 0
	ac5 = base.B2i32(ds<<(uint(qF)%32)>>(uint(qF)%32) < wC)
	if ac5 == wC {
		goto kF
	}
	Tr = Tp
kG:
	*(*int64)(unsafe.Add(a, uint64(aN))) = Tr & sX
	wE = ds & 127
	if !guarded && uint64(cF)|(m.MemSize.Load()-uint64(cF+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cF)+15)) = uint8(wE)
	Ts = zN & To
	if ds<<(uint(qF)%32)>>(uint(qF)%32) < wC {
		zQ = Ts
		goto cx
	}
	DB = wE
	wF = wE
	zP = Ts
kH:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	DC = wF << 1 & 126
	*(*uint8)(unsafe.Add(a, uint64(cF)+15)) = uint8(DC)
	Tt = zP<<(uint(base.I64_extend_i32_u(DB))%64) | zP
	DD = wF << 26 >> 25
	if 0 <= DD {
		DB = DC
		wF = DD
		zP = Tt
		goto kH
	}
	zQ = Tt
	goto cx
kF:
	Dy = wB
	wD = wB
	zO = Tp
kI:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Dz = wD << 1 & 126
	*(*uint8)(unsafe.Add(a, uint64(cF)+14)) = uint8(Dz)
	Tq = zO<<(uint(base.I64_extend_i32_u(Dy))%64) | zO
	DA = wD << 26 >> 25
	if 0 <= DA {
		Dy = Dz
		wD = DA
		zO = Tq
		goto kI
	}
	Tr = Tq
	goto kG
jR:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	ku = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(ku) >= m.MaxMem || !guarded && uint64(ku)|(m.MemSize.Load()-uint64(ku+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ku)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(ku)+8)) = 3
	ax = b + 144
	ay = b + 224
	aM = 2
	goto d
jT:
	TC = b + 144
	TD = b + 224
	if bU == 31 {
		ax = TC
		ay = TD
		aM = K
		goto d
	}
	kv = e + base.I64_extend_i32_u(bU)<<3
	if guarded && uint64(kv) >= m.MaxMem || !guarded && uint64(kv)|(m.MemSize.Load()-uint64(kv+8)) >= 1<<48 {
		panic(oob{})
	}
	ak5 = *(*int64)(unsafe.Add(a, uint64(kv)))
	TE = ak5&(int64(65535)<<(uint(Tu)%64)^-1) | sY
	if 0 <= c {
		goto kJ
	}
	TF = TE
kK:
	*(*int64)(unsafe.Add(a, uint64(kv))) = TF
	ax = TC
	ay = TD
	aM = K
	goto d
jS:
	Tz = b + 144
	TA = b + 224
	if bU == 31 {
		ax = Tz
		ay = TA
		aM = K
		goto d
	}
	if 0 <= c {
		goto kL
	}
	TB = sY
kM:
	if guarded && uint64(e+base.I64_extend_i32_u(bU)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(bU)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(bU)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(bU)<<3))) = TB
	ax = Tz
	ay = TA
	aM = K
	goto d
jU:
	Ty = Tx & 4294967295
	goto jV
kL:
	TB = sY & 4294967295
	goto kM
kJ:
	TF = TE & 4294967295
	goto kK
kN:
	qG = int32(uint32(c) >> 10)
	jf = int32(uint32(c) >> 16)
	if c < 0 {
		goto kO
	}
	DI = 32
	if (qG|jf)&DI == 0 {
		zu = DI
		goto bV
	}
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	kx = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(kx) >= m.MaxMem || !guarded && uint64(kx)|(m.MemSize.Load()-uint64(kx+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(kx)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(kx)+8)) = 3
	km = 2
	goto X
jP:
	DG = c & 4194304
	DH = 0
	if int32(uint32(DG)>>22)^base.B2i32(c < DH) == DH {
		goto kN
	}
	goto jQ
kO:
	zu = 64
	goto bV
kP:
	wH = int32(uint32(c) >> 10)
	if c < 0 {
		goto cy
	}
	DJ = 26
	if 0 <= wH<<(uint(DJ)%32)>>(uint(DJ)%32) {
		goto cy
	}
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	kz = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(kz) >= m.MaxMem || !guarded && uint64(kz)|(m.MemSize.Load()-uint64(kz+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(kz)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(kz)+8)) = 3
	ax = b + 144
	ay = b + 224
	aM = 2
	goto d
jN:
	ac7 = base.B2i32(c < 0)
	if ac7 == int32(uint32(c&4194304)>>22) {
		goto kP
	}
	goto jO
cy:
	DK = 31
	jg = int32(uint32(c)>>5) & DK
	if jg != DK {
		goto iV
	}
	CD = N
	goto bY
jI:
	TJ = TI
	goto jJ
jK:
	TL = TK
	goto jL
jA:
	if 0 <= c {
		goto kQ
	}
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+264)) >= 1<<48 {
		panic(oob{})
	}
	TM = *(*int64)(unsafe.Add(a, uint64(e)+256))
	*(*int64)(unsafe.Add(a, uint64(e)+240)) = TM + 4
	ak7 = *(*int64)(unsafe.Add(a, uint64(l1)))
	TN = TM
	kB = ak7
kR:
	if guarded && uint64(kB) >= m.MaxMem || !guarded && uint64(kB)|(m.MemSize.Load()-uint64(kB+264)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(kB)+256)) = TN + base.I64_extend_i32_u(c)<<38>>36
	l = 1
	goto a
kQ:
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+264)) >= 1<<48 {
		panic(oob{})
	}
	ak6 = *(*int64)(unsafe.Add(a, uint64(e)+256))
	TN = ak6
	kB = e
	goto kR
kS:
	if c&-16777200 == 1409286144 {
		goto kT
	}
	if c&-16777216 == -738197504 {
		goto kU
	}
	if c&-4194304 == -721420288 {
		goto kV
	}
	if c&-33554432 == -704643072 {
		goto kW
	}
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	kH = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(kH) >= m.MaxMem || !guarded && uint64(kH)|(m.MemSize.Load()-uint64(kH+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(kH)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(kH)+8)) = 3
	l = 2
	goto a
jB:
	if DN != 872415232 {
		goto kS
	}
	DO = 31
	ji = c & DO
	if ji != DO {
		goto iU
	}
	CC = 0
	goto bZ
kT:
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+268)) >= 1<<48 {
		panic(oob{})
	}
	hF = *(*int32)(unsafe.Add(a, uint64(e)+264))
	wJ = hF & 268435456
	DP = hF & 536870912
	wK = hF & 1073741824
	DQ = 1
	switch base.I32_wrap_i64(base.I64_extend_i32_u(int32(uint32(c)>>(uint(DQ)%32)))&7) - DQ {
	case 0:
		goto kX
	case 1:
		goto kY
	case 2:
		goto kZ
	case 3:
		goto k0
	case 4:
		goto k1
	case 5:
		goto k2
	case 6:
		goto k3
	default:
		fy = int32(uint32(wK) >> 30)
	}
P:
	DT = 15
	if base.B2i32(c&DT != DT)&c == fy {
		l = 0
		goto a
	}
cz:
	ak9 = *(*int64)(unsafe.Add(a, uint64(e)+256))
	TO = 43
	*(*int64)(unsafe.Add(a, uint64(e)+256)) = ak9 + base.I64_extend_i32_u(int32(uint32(c)>>3)&2097148)<<(uint(TO)%64)>>(uint(TO)%64)
	l = 1
	goto a
kX:
	fy = int32(uint32(DP) >> 29)
	goto P
k3:
	DS = 15
	if c&DS == DS {
		goto cz
	}
	if c&1 == 0 {
		goto cz
	}
	l = 0
	goto a
k2:
	wM = 0
	fy = base.B2i32(base.B2i32(wJ != wM)^base.B2i32(hF < wM)|wK == wM)
	goto P
k1:
	wL = 0
	fy = base.B2i32(base.B2i32(wJ != wL)^base.B2i32(hF < wL) == wL)
	goto P
k0:
	DR = 0
	fy = base.B2i32(wK == DR) & base.B2i32(DP != DR)
	goto P
kZ:
	fy = int32(uint32(wJ) >> 28)
	goto P
kY:
	fy = int32(uint32(hF) >> 31)
	goto P
kU:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	aU = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	DU = c & 14680095
	if DU != 2097152 {
		goto k4
	}
	if guarded && uint64(aU) >= m.MaxMem || !guarded && uint64(aU)|(m.MemSize.Load()-uint64(aU+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aU)+8)) = 4
	if !guarded && uint64(aU)|(m.MemSize.Load()-uint64(aU+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aU)+16)) = base.I64_extend_i32_u(c)
	l = 2
	goto a
k5:
	if guarded && uint64(aU) >= m.MaxMem || !guarded && uint64(aU)|(m.MemSize.Load()-uint64(aU+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aU)+8)) = 3
	if !guarded && uint64(aU)|(m.MemSize.Load()-uint64(aU+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aU)+16)) = base.I64_extend_i32_u(c)
	l = 2
	goto a
k4:
	if DU != 1 {
		goto k5
	}
	if guarded && uint64(aU) >= m.MaxMem || !guarded && uint64(aU)|(m.MemSize.Load()-uint64(aU+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aU)+8)) = 1
	l = 2
	goto a
kV:
	a2 = c & 31
	DV = c & 2097152
	DW = 7
	qH = int32(uint32(c)>>5) & DW
	DX = 15
	qI = int32(uint32(c)>>8) & DX
	qJ = int32(uint32(c)>>12) & DX
	qK = int32(uint32(c)>>16) & DW
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+16)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	wN = int32(uint32(c)>>19) & 3
	switch wN {
	case 0:
		goto k6
	case 1:
		goto k7
	default:
	}
	if wN != 3 {
		goto bk
	}
	if qJ|qK != 0 {
		goto bk
	}
	if uint32(qI) <= 1 {
		goto bk
	}
	aY = 1042772
h:
	if guarded && uint64(aY) >= m.MaxMem || !guarded && uint64(aY)|(m.MemSize.Load()-uint64(aY+2)) >= 1<<48 {
		panic(oob{})
	}
	wO = int32(*(*uint16)(unsafe.Add(a, uint64(aY))))
	if uint32(wO) < 256 {
		goto k8
	}
	if DV == 0 {
		goto k9
	}
	switch base.I32_wrap_i64(base.I64_extend_i32_u(wO)&15) - 1 {
	case 0:
		goto la
	case 1:
		goto lb
	case 2:
		goto lc
	case 3, 10:
		cS = 0
		goto k
	case 4:
		goto ld
	case 5:
		goto le
	case 6:
		goto lf
	case 7:
		goto lg
	case 8:
		goto lh
	case 9:
		goto li
	case 11:
		goto lj
	default:
	}
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+288)) >= 1<<48 {
		panic(oob{})
	}
	alb = *(*int64)(unsafe.Add(a, uint64(e)+280))
	cS = alb
	goto k
k9:
	if a2 == 31 {
		qq = 0
		goto b2
	}
	if guarded && uint64(e+base.I64_extend_i32_u(a2)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(a2)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(a2)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	alg = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(a2)<<3)))
	qq = alg
	goto b2
lj:
	switch qI<<3 | qH - 32 {
	case 0:
		TS = 17
		goto cA
	default:
	case 8:
		goto lk
	case 16:
		goto ll
	case 17:
		goto lm
	case 24:
		goto ln
	}
	kD = 0
ap:
	cS = kD
	goto k
li:
	cS = 2147483648
	goto k
lh:
	cS = 983040
	goto k
lf:
	cS = 1000000000
	goto k
le:
	cS = 2219098116
	goto k
ld:
	cS = 4
	goto k
lc:
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+276)) >= 1<<48 {
		panic(oob{})
	}
	ale = int64(*(*uint32)(unsafe.Add(a, uint64(e)+272)))
	cS = ale
	goto k
lb:
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+272)) >= 1<<48 {
		panic(oob{})
	}
	ald = int64(*(*uint32)(unsafe.Add(a, uint64(e)+268)))
	cS = ald
	goto k
la:
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+268)) >= 1<<48 {
		panic(oob{})
	}
	alc = int64(*(*uint32)(unsafe.Add(a, uint64(e)+264)))
	cS = alc
	goto k
lg:
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(n)+8)) = 256
	if !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(n)+16)) = base.I64_extend_i32_u(a2)
	if !guarded && m.MemSize.Load() < uint64(_consts[40]) {
		panic(oob{})
	}
	adq = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+225)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(adq)
	adr = int32(*(*uint8)(unsafe.Add(a, uint64(b)+224)))
	l = adr
	goto a
k8:
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(n)+8)) = 3
	if !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(n)+16)) = base.I64_extend_i32_u(c)
	ado = 2
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+225)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(ado)
	adp = int32(*(*uint8)(unsafe.Add(a, uint64(b)+224)))
	l = adp
	goto a
k7:
	if DV != 0 {
		goto lo
	}
	if qH != 1 {
		goto cB
	}
	if qK != 3 {
		goto cB
	}
	if qJ == 7 {
		goto lp
	}
cB:
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(n)+8)) = 3
	if !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(n)+16)) = base.I64_extend_i32_u(c)
	adm = 2
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+225)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(adm)
	adn = int32(*(*uint8)(unsafe.Add(a, uint64(b)+224)))
	l = adn
	goto a
k6:
	if base.B2i32(c&2097183 == 31)&base.B2i32(qK == 3) == 0 {
		goto lq
	}
	switch qJ - 2 {
	case 0:
		goto lr
	case 1:
		goto ls
	default:
	}
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(n)+8)) = 3
	if !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(n)+16)) = base.I64_extend_i32_u(c)
	add = 2
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+225)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(add)
	ade = int32(*(*uint8)(unsafe.Add(a, uint64(b)+224)))
	l = ade
	goto a
lq:
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(n)+8)) = 3
	if !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(n)+16)) = base.I64_extend_i32_u(c)
	ac9 = 2
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+225)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(ac9)
	ada = int32(*(*uint8)(unsafe.Add(a, uint64(b)+224)))
	l = ada
	goto a
lt:
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(n)+8)) = 3
	if !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(n)+16)) = base.I64_extend_i32_u(c)
	adi = 2
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+225)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(adi)
	adj = int32(*(*uint8)(unsafe.Add(a, uint64(b)+224)))
	l = adj
	goto a
bl:
	if !guarded && m.MemSize.Load() < uint64(_consts[30]) {
		panic(oob{})
	}
	adg = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+225)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(adg)
	adh = int32(*(*uint8)(unsafe.Add(a, uint64(b)+224)))
	l = adh
	goto a
lu:
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+36)) >= 1<<48 {
		panic(oob{})
	}
	adf = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint64(n)+32)), base.Ui32(int32(0))))
	goto bl
lv:
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(n))) = -1
	goto bl
ls:
	switch qH - 2 {
	case 0:
		goto lv
	default:
		goto lt
	case 2, 3:
		goto lu
	case 4:
		goto bl
	}
lr:
	if !guarded && m.MemSize.Load() < uint64(_consts[30]) {
		panic(oob{})
	}
	adb = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+225)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(adb)
	adc = int32(*(*uint8)(unsafe.Add(a, uint64(b)+224)))
	l = adc
	goto a
bk:
	hG = qK<<11 | wN<<14 | qJ<<7 | qI<<3 | qH
	if hG <= 55823 {
		goto lw
	}
	switch hG - 55824 {
	case 0:
		goto lx
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto bm
	case 16:
		goto ly
	case 17:
		goto lz
	default:
	}
	switch hG - 56962 {
	case 0:
		aY = 1042774
		goto h
	case 1:
		goto lA
	default:
	}
	switch hG - 57088 {
	case 0:
		goto lB
	default:
	case 2:
		goto lC
	}
bm:
	aY = 1042798
	goto h
lD:
	aY = 1042796
	goto h
lE:
	aY = 1042794
	goto h
lF:
	aY = 1042792
	goto h
lC:
	aY = 1042790
	goto h
lB:
	aY = 1042788
	goto h
lG:
	aY = 1042786
	goto h
lH:
	aY = 1042784
	goto h
lw:
	switch hG - 49152 {
	case 0:
		goto lF
	case 1, 2, 3, 4:
		goto bm
	case 5:
		goto lE
	case 6:
		goto lD
	default:
	}
	switch hG - 55297 {
	case 0:
		goto lG
	default:
		goto bm
	case 6:
		goto lH
	}
lz:
	aY = 1042782
	goto h
ly:
	aY = 1042780
	goto h
lx:
	aY = 1042778
	goto h
lA:
	aY = 1042776
	goto h
lo:
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(n)+8)) = 3
	if !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(n)+16)) = base.I64_extend_i32_u(c)
	adk = 2
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+225)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(adk)
	adl = int32(*(*uint8)(unsafe.Add(a, uint64(b)+224)))
	l = adl
	goto a
lp:
	if a2 == 31 {
		ah = N
		goto b1
	}
	if guarded && uint64(e+base.I64_extend_i32_u(a2)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(a2)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(a2)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	ala = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(a2)<<3)))
	ah = ala
	goto b1
cA:
	kD = TS
	goto ap
ln:
	TS = 1176804261888
	goto cA
lm:
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	s0 = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	if guarded && uint64(s0) >= m.MaxMem || !guarded && uint64(s0)|(m.MemSize.Load()-uint64(s0+int64(_consts[35]))) >= 1<<48 {
		panic(oob{})
	}
	alf = *(*int64)(unsafe.Add(a, uint64(s0)+uint64(_consts[42])))
	kD = alf << 4 & 4096
	goto ap
ll:
	kC = 16
	if !guarded && uint64(l1+kC)|(m.MemSize.Load()-uint64(l1+kC+8)) >= 1<<48 {
		panic(oob{})
	}
	sZ = *(*int64)(unsafe.Add(a, uint64(l1+kC)))
	if guarded && uint64(sZ+9419360) >= m.MaxMem || !guarded && uint64(sZ+9419360)|(m.MemSize.Load()-uint64(sZ+9419360+8)) >= 1<<48 {
		panic(oob{})
	}
	dI = *(*int64)(unsafe.Add(a, uint64(sZ+9419360)))
	TP = 0
	if dI&2 == TP {
		goto lI
	}
	TQ = 32
lJ:
	if dI&64 == 0 {
		goto lK
	}
	TR = 8192
lL:
	kD = dI<<12&65536 | dI<<6&256 | dI<<(uint(kC)%64)&2097152 | dI<<25&4294967296 | dI<<35&17592186044416 | (TP-dI&1)&TQ | dI<<60>>63&TR
	goto ap
lk:
	kD = 6
	goto ap
lI:
	TQ = kC
	goto lJ
lK:
	TR = 4096
	goto lL
kW:
	if c&2096159 != 2031616 {
		goto lM
	}
	c3 = *(*int64)(unsafe.Add(a, uint64(l1)))
	DY = 31
	jk = int32(uint32(c)>>5) & DY
	if jk != DY {
		goto lN
	}
	zR = N
lO:
	switch int32(uint32(c)>>21) & 15 {
	case 0, 2:
		kF = c3
		goto cC
	case 1:
		goto lP
	default:
	}
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	kG = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(kG) >= m.MaxMem || !guarded && uint64(kG)|(m.MemSize.Load()-uint64(kG+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(kG)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(kG)+8)) = 3
	wP = 2
cD:
	l = wP
	goto a
lM:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	kE = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(kE) >= m.MaxMem || !guarded && uint64(kE)|(m.MemSize.Load()-uint64(kE+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(kE)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(kE)+8)) = 3
	wP = 2
	goto cD
lN:
	if guarded && uint64(c3+base.I64_extend_i32_u(jk)<<3) >= m.MaxMem || !guarded && uint64(c3+base.I64_extend_i32_u(jk)<<3)|(m.MemSize.Load()-uint64(c3+base.I64_extend_i32_u(jk)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	alh = *(*int64)(unsafe.Add(a, uint64(c3+base.I64_extend_i32_u(jk)<<3)))
	zR = alh
	goto lO
cC:
	TT = 8
	if guarded && uint64(kF) >= m.MaxMem || !guarded && uint64(kF)|(m.MemSize.Load()-uint64(kF+264)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(kF)+256)) = zR << (uint(TT) % 64) >> (uint(TT) % 64) & zR
	wP = 1
	goto cD
lP:
	if guarded && uint64(c3) >= m.MaxMem || !guarded && uint64(c3)|(m.MemSize.Load()-uint64(c3+264)) >= 1<<48 {
		panic(oob{})
	}
	ali = *(*int64)(unsafe.Add(a, uint64(c3)+256))
	*(*int64)(unsafe.Add(a, uint64(c3)+240)) = ali + 4
	alj = *(*int64)(unsafe.Add(a, uint64(l1)))
	kF = alj
	goto cC
jq:
	if c&1056964608 == 134217728 {
		goto lQ
	}
	if c&989855744 == 402653184 {
		goto lR
	}
	EY = 939524096
	EZ = c & EY
	if EZ != EY {
		goto lS
	}
	if c&18877440 == 2097152 {
		goto lT
	}
	if c&16777216 != 0 {
		y9 = K
		fJ = 0
		za = K
		goto a4
	}
	if c&2097152 == 0 {
		goto lU
	}
	if c&3072 == 2048 {
		goto lV
	}
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	ms = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(ms) >= m.MaxMem || !guarded && uint64(ms)|(m.MemSize.Load()-uint64(ms+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ms)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(ms)+8)) = 3
	aeV = 2
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+97)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+96)) = uint8(aeV)
	goto n
lQ:
	wQ = 31
	T = c & wQ
	DZ = c & 2097152
	wR = c & 4194304
	bu = int32(uint32(c) >> 30)
	af = int32(uint32(c)>>5) & wQ
	D0 = int32(uint32(c) >> 10)
	bI = int32(uint32(c)>>16) & wQ
	if c&8388608 != 0 {
		goto lW
	}
	cC = D0 & 31
	if DZ != 0 {
		goto lX
	}
	if cC != 31 {
		goto lY
	}
	if wR != 0 {
		goto lZ
	}
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+16)) >= 1<<48 {
		panic(oob{})
	}
	bF = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	if guarded && uint64(e+base.I64_extend_i32_u(af)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(af)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(af)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	s3 = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(af)<<3)))
	Ef = int32(1) << (uint(bu) % 32)
	if s3&(base.I64_extend_i32_u(Ef)-1) != 0 {
		goto l0
	}
	if T != 31 {
		goto iR
	}
	abL = N
	goto b8
lW:
	if DZ != 0 {
		goto l1
	}
	if D0&bI == 31 {
		goto l2
	}
	D1 = 0
l3:
	if D1 == 0 {
		goto l4
	}
	if wR != 0 {
		goto l5
	}
	if guarded && uint64(e+base.I64_extend_i32_u(af)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(af)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(af)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	ad = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(af)<<3)))
	TY = -1
	if ad&(TY<<(uint(base.I64_extend_i32_u(bu))%64)^TY) != 0 {
		goto l6
	}
	if T == 31 {
		ql = N
		goto b5
	}
	if guarded && uint64(e+base.I64_extend_i32_u(T)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(T)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(T)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	alz = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(T)<<3)))
	ql = alz
	goto b5
l1:
	m.StepsLeft = d - 1
	Fn17708(m, b+208, l1, c)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+211)) >= 1<<48 {
		panic(oob{})
	}
	ads = int32(*(*uint8)(unsafe.Add(a, uint64(b)+210)))
	*(*uint8)(unsafe.Add(a, uint64(b)+90)) = uint8(ads)
	adt = int32(*(*uint16)(unsafe.Add(a, uint64(b)+208)))
	aS = adt
	goto e
l2:
	D1 = c & 32768
	goto l3
l4:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	kI = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(kI) >= m.MaxMem || !guarded && uint64(kI)|(m.MemSize.Load()-uint64(kI+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(kI)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(kI)+8)) = 3
	adu = 2
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+91)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+90)) = uint8(adu)
	aS = 0
	goto e
l5:
	if guarded && uint64(e+base.I64_extend_i32_u(af)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(af)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(af)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	a6 = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(af)<<3)))
	TU = -1
	if a6&(TU<<(uint(base.I64_extend_i32_u(bu))%64)^TU) != 0 {
		goto l7
	}
	az = b + 144
	alk = m.G0
	q = alk - 128
	m.G0 = q
	s1 = int64(uint64(a6) >> 12)
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	kK = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	kL = kK + int64(uint64(a6)>>8)&262128
	b5 = kL + 1800
	if guarded && uint64(kL) >= m.MaxMem || !guarded && uint64(kL)|(m.MemSize.Load()-uint64(kL+1808)) >= 1<<48 {
		panic(oob{})
	}
	s2 = *(*int64)(unsafe.Add(a, uint64(kL)+1800))
	switch base.I32_wrap_i64(base.I64_extend_i32_u(bu)&3) - 1 {
	case 0:
		goto l8
	case 1:
		goto l9
	case 2:
		goto ma
	default:
	}
	if s2 != s1 {
		goto mb
	}
	if !guarded && uint64(b5)|(m.MemSize.Load()-uint64(b5+16)) >= 1<<48 {
		panic(oob{})
	}
	alm = *(*int64)(unsafe.Add(a, uint64(b5)+8))
	TV = alm + a6
mc:
	aln = base.AtomicLoad64_8u_m64(m, TV, int64(0))
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(q)+16)) = aln
	adw = 0
	if !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+26)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(q)+24)) = uint16(adw)
	c4 = q + 16
bn:
	if guarded && uint64(c4) >= m.MaxMem || !guarded && uint64(c4)|(m.MemSize.Load()-uint64(c4+8)) >= 1<<48 {
		panic(oob{})
	}
	alx = *(*int64)(unsafe.Add(a, uint64(c4)))
	if guarded && uint64(az) >= m.MaxMem || !guarded && uint64(az)|(m.MemSize.Load()-uint64(az+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(az))) = alx
	if !guarded && uint64(c4+8)|(m.MemSize.Load()-uint64(c4+8+8)) >= 1<<48 {
		panic(oob{})
	}
	aly = *(*int64)(unsafe.Add(a, uint64(c4+8)))
	if !guarded && uint64(b+152)|(m.MemSize.Load()-uint64(b+152+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+152))) = aly
aq:
	m.G0 = q + 128
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+154)) >= 1<<48 {
		panic(oob{})
	}
	Ea = int32(*(*uint16)(unsafe.Add(a, uint64(b)+152)))
	if Ea != 0 {
		goto md
	}
	if T != 31 {
		goto iT
	}
	goto b4
l7:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	kJ = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(kJ) >= m.MaxMem || !guarded && uint64(kJ)|(m.MemSize.Load()-uint64(kJ+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(kJ)+16)) = a6
	*(*int32)(unsafe.Add(a, uint64(kJ)+8)) = 5
	if !guarded && m.MemSize.Load() < uint64(_consts[40]) {
		panic(oob{})
	}
	adv = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	SC = adv
	goto b3
ma:
	if s2 != s1 {
		goto me
	}
	if !guarded && uint64(b5)|(m.MemSize.Load()-uint64(b5+16)) >= 1<<48 {
		panic(oob{})
	}
	alv = *(*int64)(unsafe.Add(a, uint64(b5)+8))
	kM = alv + a6
mf:
	if guarded && uint64(kM) >= m.MaxMem || !guarded && uint64(kM)|(m.MemSize.Load()-uint64(kM+8)) >= 1<<48 {
		panic(oob{})
	}
	alw = int64(atomic.LoadUint64((*uint64)(unsafe.Add(a, uint64(kM)))))
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+120)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(q)+112)) = alw
	adz = 0
	if !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+122)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(q)+120)) = uint16(adz)
	c4 = q + 112
	goto bn
l9:
	if s2 != s1 {
		goto mg
	}
	if !guarded && uint64(b5)|(m.MemSize.Load()-uint64(b5+16)) >= 1<<48 {
		panic(oob{})
	}
	als = *(*int64)(unsafe.Add(a, uint64(b5)+8))
	TX = als + a6
mh:
	alt = base.AtomicLoad64_32u_m64(m, TX, int64(0))
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+88)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(q)+80)) = alt
	ady = 0
	if !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+90)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(q)+88)) = uint16(ady)
	c4 = q + 80
	goto bn
l8:
	if s2 != s1 {
		goto mi
	}
	if !guarded && uint64(b5)|(m.MemSize.Load()-uint64(b5+16)) >= 1<<48 {
		panic(oob{})
	}
	alp = *(*int64)(unsafe.Add(a, uint64(b5)+8))
	TW = alp + a6
mj:
	alq = base.AtomicLoad64_16u_m64(m, TW, int64(0))
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+56)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(q)+48)) = alq
	adx = 0
	if !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+58)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(q)+56)) = uint16(adx)
	c4 = q + 48
	goto bn
mb:
	D2 = 0
	m.StepsLeft = d - 1
	Fn16485(m, q, kK, a6, D2)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+10)) >= 1<<48 {
		panic(oob{})
	}
	D3 = int32(*(*uint16)(unsafe.Add(a, uint64(q)+8)))
	if D3 != D2 {
		if guarded && uint64(az) >= m.MaxMem || !guarded && uint64(az)|(m.MemSize.Load()-uint64(az+10)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint16)(unsafe.Add(a, uint64(az)+8)) = uint16(D3)
		goto aq
	}
	all = *(*int64)(unsafe.Add(a, uint64(q)))
	TV = all + a6&4095
	goto mc
mi:
	D4 = 0
	m.StepsLeft = d - 1
	Fn16485(m, q+32, kK, a6, D4)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+42)) >= 1<<48 {
		panic(oob{})
	}
	D5 = int32(*(*uint16)(unsafe.Add(a, uint64(q)+40)))
	if D5 != D4 {
		if guarded && uint64(az) >= m.MaxMem || !guarded && uint64(az)|(m.MemSize.Load()-uint64(az+10)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint16)(unsafe.Add(a, uint64(az)+8)) = uint16(D5)
		goto aq
	}
	alo = *(*int64)(unsafe.Add(a, uint64(q)+32))
	TW = alo + a6&4095
	goto mj
mg:
	D6 = 0
	m.StepsLeft = d - 1
	Fn16485(m, q - -64, kK, a6, D6)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+74)) >= 1<<48 {
		panic(oob{})
	}
	D7 = int32(*(*uint16)(unsafe.Add(a, uint64(q)+72)))
	if D7 != D6 {
		if guarded && uint64(az) >= m.MaxMem || !guarded && uint64(az)|(m.MemSize.Load()-uint64(az+10)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint16)(unsafe.Add(a, uint64(az)+8)) = uint16(D7)
		goto aq
	}
	alr = *(*int64)(unsafe.Add(a, uint64(q)+64))
	TX = alr + a6&4095
	goto mh
me:
	D8 = 0
	m.StepsLeft = d - 1
	Fn16485(m, q+96, kK, a6, D8)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+106)) >= 1<<48 {
		panic(oob{})
	}
	D9 = int32(*(*uint16)(unsafe.Add(a, uint64(q)+104)))
	if D9 != D8 {
		if guarded && uint64(az) >= m.MaxMem || !guarded && uint64(az)|(m.MemSize.Load()-uint64(az+10)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint16)(unsafe.Add(a, uint64(az)+8)) = uint16(D9)
		goto aq
	}
	alu = *(*int64)(unsafe.Add(a, uint64(q)+96))
	kM = alu + a6&4095
	goto mf
md:
	adA = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+90)) = uint8(adA)
	aS = Ea
	goto e
l6:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	kN = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(kN) >= m.MaxMem || !guarded && uint64(kN)|(m.MemSize.Load()-uint64(kN+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(kN)+16)) = ad
	*(*int32)(unsafe.Add(a, uint64(kN)+8)) = 5
	if !guarded && m.MemSize.Load() < uint64(_consts[40]) {
		panic(oob{})
	}
	adB = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+91)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+90)) = uint8(adB)
	aS = 0
	goto e
lX:
	if 0 <= c {
		goto mk
	}
	if wR != 0 {
		goto ml
	}
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+16)) >= 1<<48 {
		panic(oob{})
	}
	b6 = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	if guarded && uint64(e+base.I64_extend_i32_u(af)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(af)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(af)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	c5 = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(af)<<3)))
	adF = base.B2i32(bu == 3)
	if bu == 3 {
		goto mm
	}
	TZ = 7
mn:
	if c5&TZ != 0 {
		goto mo
	}
	if T != 31 {
		goto iS
	}
	v1 = N
	goto b6
mk:
	m.StepsLeft = d - 1
	Fn17708(m, b+224, l1, c)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+227)) >= 1<<48 {
		panic(oob{})
	}
	adC = int32(*(*uint8)(unsafe.Add(a, uint64(b)+226)))
	*(*uint8)(unsafe.Add(a, uint64(b)+90)) = uint8(adC)
	adD = int32(*(*uint16)(unsafe.Add(a, uint64(b)+224)))
	aS = adD
	goto e
mp:
	if guarded && uint64(e+base.I64_extend_i32_u(af)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(af)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(af)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	cG = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(af)<<3)))
	adG = base.B2i32(bu == 3)
	if bu == 3 {
		goto mq
	}
	T0 = 7
mr:
	if cG&T0 != 0 {
		goto ms
	}
	zS = int64(uint64(cG) >> 12)
	T1 = zS & 16383
	if bu == 3 {
		goto ey
	}
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	T2 = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	fL = T2 + T1<<4
	if guarded && uint64(fL) >= m.MaxMem || !guarded && uint64(fL)|(m.MemSize.Load()-uint64(fL+1808)) >= 1<<48 {
		panic(oob{})
	}
	alA = *(*int64)(unsafe.Add(a, uint64(fL)+1800))
	if zS == alA {
		goto mt
	}
	Ed = 0
	m.StepsLeft = d - 1
	Fn16485(m, b+144, T2, cG, Ed)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+154)) >= 1<<48 {
		panic(oob{})
	}
	Ee = int32(*(*uint16)(unsafe.Add(a, uint64(b)+152)))
	if Ee != 0 {
		kh = Ee
		ki = Ed
		goto Y
	}
	alC = *(*int64)(unsafe.Add(a, uint64(b)+144))
	kQ = alC + cG&4095
mu:
	if guarded && uint64(kQ) >= m.MaxMem || !guarded && uint64(kQ)|(m.MemSize.Load()-uint64(kQ+8)) >= 1<<48 {
		panic(oob{})
	}
	zT = int64(atomic.LoadUint64((*uint64)(unsafe.Add(a, uint64(kQ)))))
	abR = zT
	Ci = int64(uint64(zT) >> 32)
	abS = zT & 4294967295
	So = 8
	goto b7
ml:
	if bI == 31 {
		goto mp
	}
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	kO = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(kO) >= m.MaxMem || !guarded && uint64(kO)|(m.MemSize.Load()-uint64(kO+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(kO)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(kO)+8)) = 3
	adE = 2
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+91)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+90)) = uint8(adE)
	aS = 0
	goto e
mm:
	TZ = 15
	goto mn
mo:
	if guarded && uint64(b6) >= m.MaxMem || !guarded && uint64(b6)|(m.MemSize.Load()-uint64(b6+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b6)+16)) = c5
	*(*int32)(unsafe.Add(a, uint64(b6)+8)) = 5
	if !guarded && m.MemSize.Load() < uint64(_consts[43]) {
		panic(oob{})
	}
	Eb = *(*int32)(unsafe.Add(a, _consts[44]))
	zq = Eb
	zr = Eb & -65536
	goto aZ
mq:
	T0 = 15
	goto mr
ms:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	kP = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(kP) >= m.MaxMem || !guarded && uint64(kP)|(m.MemSize.Load()-uint64(kP+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(kP)+16)) = cG
	*(*int32)(unsafe.Add(a, uint64(kP)+8)) = 5
	if !guarded && m.MemSize.Load() < uint64(_consts[43]) {
		panic(oob{})
	}
	Ec = *(*int32)(unsafe.Add(a, _consts[44]))
	kh = Ec
	ki = Ec & -65536
	goto Y
mt:
	if !guarded && uint64(fL+1800)|(m.MemSize.Load()-uint64(fL+1800+16)) >= 1<<48 {
		panic(oob{})
	}
	alB = *(*int64)(unsafe.Add(a, uint64(fL+1800)+8))
	kQ = alB + cG
	goto mu
lY:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	kR = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(kR) >= m.MaxMem || !guarded && uint64(kR)|(m.MemSize.Load()-uint64(kR+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(kR)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(kR)+8)) = 3
	adH = 2
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+91)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+90)) = uint8(adH)
	aS = 0
	goto e
mv:
	if guarded && uint64(e+base.I64_extend_i32_u(af)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(af)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(af)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	aZ = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(af)<<3)))
	Eh = int32(1) << (uint(bu) % 32)
	if aZ&(base.I64_extend_i32_u(Eh)-1) != 0 {
		goto mw
	}
	aA = b + 144
	alD = m.G0
	r = alD - 128
	m.G0 = r
	s4 = int64(uint64(aZ) >> 12)
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	kU = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	kV = kU + int64(uint64(aZ)>>8)&262128
	b7 = kV + 1800
	if guarded && uint64(kV) >= m.MaxMem || !guarded && uint64(kV)|(m.MemSize.Load()-uint64(kV+1808)) >= 1<<48 {
		panic(oob{})
	}
	s5 = *(*int64)(unsafe.Add(a, uint64(kV)+1800))
	switch base.I32_wrap_i64(base.I64_extend_i32_u(bu)&3) - 1 {
	case 0:
		goto mx
	case 1:
		goto my
	case 2:
		goto mz
	default:
	}
	if s5 != s4 {
		goto mA
	}
	if !guarded && uint64(b7)|(m.MemSize.Load()-uint64(b7+16)) >= 1<<48 {
		panic(oob{})
	}
	alF = *(*int64)(unsafe.Add(a, uint64(b7)+8))
	T3 = alF + aZ
mB:
	alG = base.AtomicLoad64_8u_m64(m, T3, int64(0))
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(r)+16)) = alG
	adJ = 0
	if !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+26)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(r)+24)) = uint16(adJ)
	c6 = r + 16
bo:
	if guarded && uint64(c6) >= m.MaxMem || !guarded && uint64(c6)|(m.MemSize.Load()-uint64(c6+8)) >= 1<<48 {
		panic(oob{})
	}
	alQ = *(*int64)(unsafe.Add(a, uint64(c6)))
	if guarded && uint64(aA) >= m.MaxMem || !guarded && uint64(aA)|(m.MemSize.Load()-uint64(aA+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aA))) = alQ
	if !guarded && uint64(c6+8)|(m.MemSize.Load()-uint64(c6+8+8)) >= 1<<48 {
		panic(oob{})
	}
	alR = *(*int64)(unsafe.Add(a, uint64(c6+8)))
	if !guarded && uint64(b+152)|(m.MemSize.Load()-uint64(b+152+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+152))) = alR
ar:
	m.G0 = r + 128
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+154)) >= 1<<48 {
		panic(oob{})
	}
	Er = int32(*(*uint16)(unsafe.Add(a, uint64(b)+152)))
	if Er != 0 {
		zl = Er
		zm = 0
		goto a1
	}
	fM = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	kX = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	T6 = *(*int64)(unsafe.Add(a, uint64(b)+144))
	if guarded && uint64(kX) >= m.MaxMem || !guarded && uint64(kX)|(m.MemSize.Load()-uint64(kX+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(kX)+24)) = T6
	*(*int64)(unsafe.Add(a, uint64(kX))) = aZ
	if guarded && uint64(fM) >= m.MaxMem || !guarded && uint64(fM)|(m.MemSize.Load()-uint64(fM+int64(_consts[34]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(fM)+uint64(_consts[35]))) = Eh
	if !guarded && uint64(fM)|(m.MemSize.Load()-uint64(fM+int64(_consts[36]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(fM)+uint64(_consts[37]))) = 0
	if T != 31 {
		goto iQ
	}
	goto ca
lZ:
	if bI == 31 {
		goto mv
	}
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	kS = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(kS) >= m.MaxMem || !guarded && uint64(kS)|(m.MemSize.Load()-uint64(kS+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(kS)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(kS)+8)) = 3
	adI = 2
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+91)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+90)) = uint8(adI)
	aS = 0
	goto e
l0:
	if guarded && uint64(bF) >= m.MaxMem || !guarded && uint64(bF)|(m.MemSize.Load()-uint64(bF+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bF)+16)) = s3
	*(*int32)(unsafe.Add(a, uint64(bF)+8)) = 5
	if !guarded && m.MemSize.Load() < uint64(_consts[43]) {
		panic(oob{})
	}
	Eg = *(*int32)(unsafe.Add(a, _consts[44]))
	zn = Eg
	zo = Eg & -65536
	goto a0
mw:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	kT = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(kT) >= m.MaxMem || !guarded && uint64(kT)|(m.MemSize.Load()-uint64(kT+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(kT)+16)) = aZ
	*(*int32)(unsafe.Add(a, uint64(kT)+8)) = 5
	if !guarded && m.MemSize.Load() < uint64(_consts[43]) {
		panic(oob{})
	}
	Ei = *(*int32)(unsafe.Add(a, _consts[44]))
	zl = Ei
	zm = Ei & -65536
	goto a1
mz:
	if s5 != s4 {
		goto mC
	}
	if !guarded && uint64(b7)|(m.MemSize.Load()-uint64(b7+16)) >= 1<<48 {
		panic(oob{})
	}
	alO = *(*int64)(unsafe.Add(a, uint64(b7)+8))
	kW = alO + aZ
mD:
	if guarded && uint64(kW) >= m.MaxMem || !guarded && uint64(kW)|(m.MemSize.Load()-uint64(kW+8)) >= 1<<48 {
		panic(oob{})
	}
	alP = int64(atomic.LoadUint64((*uint64)(unsafe.Add(a, uint64(kW)))))
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+120)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(r)+112)) = alP
	adM = 0
	if !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+122)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(r)+120)) = uint16(adM)
	c6 = r + 112
	goto bo
my:
	if s5 != s4 {
		goto mE
	}
	if !guarded && uint64(b7)|(m.MemSize.Load()-uint64(b7+16)) >= 1<<48 {
		panic(oob{})
	}
	alL = *(*int64)(unsafe.Add(a, uint64(b7)+8))
	T5 = alL + aZ
mF:
	alM = base.AtomicLoad64_32u_m64(m, T5, int64(0))
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+88)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(r)+80)) = alM
	adL = 0
	if !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+90)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(r)+88)) = uint16(adL)
	c6 = r + 80
	goto bo
mx:
	if s5 != s4 {
		goto mG
	}
	if !guarded && uint64(b7)|(m.MemSize.Load()-uint64(b7+16)) >= 1<<48 {
		panic(oob{})
	}
	alI = *(*int64)(unsafe.Add(a, uint64(b7)+8))
	T4 = alI + aZ
mH:
	alJ = base.AtomicLoad64_16u_m64(m, T4, int64(0))
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+56)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(r)+48)) = alJ
	adK = 0
	if !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+58)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(r)+56)) = uint16(adK)
	c6 = r + 48
	goto bo
mA:
	Ej = 0
	m.StepsLeft = d - 1
	Fn16485(m, r, kU, aZ, Ej)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+10)) >= 1<<48 {
		panic(oob{})
	}
	Ek = int32(*(*uint16)(unsafe.Add(a, uint64(r)+8)))
	if Ek != Ej {
		if guarded && uint64(aA) >= m.MaxMem || !guarded && uint64(aA)|(m.MemSize.Load()-uint64(aA+10)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint16)(unsafe.Add(a, uint64(aA)+8)) = uint16(Ek)
		goto ar
	}
	alE = *(*int64)(unsafe.Add(a, uint64(r)))
	T3 = alE + aZ&4095
	goto mB
mG:
	El = 0
	m.StepsLeft = d - 1
	Fn16485(m, r+32, kU, aZ, El)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+42)) >= 1<<48 {
		panic(oob{})
	}
	Em = int32(*(*uint16)(unsafe.Add(a, uint64(r)+40)))
	if Em != El {
		if guarded && uint64(aA) >= m.MaxMem || !guarded && uint64(aA)|(m.MemSize.Load()-uint64(aA+10)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint16)(unsafe.Add(a, uint64(aA)+8)) = uint16(Em)
		goto ar
	}
	alH = *(*int64)(unsafe.Add(a, uint64(r)+32))
	T4 = alH + aZ&4095
	goto mH
mE:
	En = 0
	m.StepsLeft = d - 1
	Fn16485(m, r - -64, kU, aZ, En)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+74)) >= 1<<48 {
		panic(oob{})
	}
	Eo = int32(*(*uint16)(unsafe.Add(a, uint64(r)+72)))
	if Eo != En {
		if guarded && uint64(aA) >= m.MaxMem || !guarded && uint64(aA)|(m.MemSize.Load()-uint64(aA+10)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint16)(unsafe.Add(a, uint64(aA)+8)) = uint16(Eo)
		goto ar
	}
	alK = *(*int64)(unsafe.Add(a, uint64(r)+64))
	T5 = alK + aZ&4095
	goto mF
mC:
	Ep = 0
	m.StepsLeft = d - 1
	Fn16485(m, r+96, kU, aZ, Ep)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+106)) >= 1<<48 {
		panic(oob{})
	}
	Eq = int32(*(*uint16)(unsafe.Add(a, uint64(r)+104)))
	if Eq != Ep {
		if guarded && uint64(aA) >= m.MaxMem || !guarded && uint64(aA)|(m.MemSize.Load()-uint64(aA+10)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint16)(unsafe.Add(a, uint64(aA)+8)) = uint16(Eq)
		goto ar
	}
	alN = *(*int64)(unsafe.Add(a, uint64(r)+96))
	kW = alN + aZ&4095
	goto mD
lR:
	U = b + 128
	alS = m.G0
	u = alS - 112
	m.G0 = u
	wS = int32(uint32(c) >> 30)
	eh = c & 31
	s6 = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(s6) >= m.MaxMem || !guarded && uint64(s6)|(m.MemSize.Load()-uint64(s6+264)) >= 1<<48 {
		panic(oob{})
	}
	alT = *(*int64)(unsafe.Add(a, uint64(s6)+256))
	T7 = 43
	j = alT + base.I64_extend_i32_u(int32(uint32(c)>>3)&2097148)<<(uint(T7)%64)>>(uint(T7)%64)
	if c&67108864 != 0 {
		goto mI
	}
	switch wS - 1 {
	case 0:
		goto mJ
	case 1:
		goto mK
	case 2:
		goto as
	default:
	}
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	lp = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	fR = lp + int64(uint64(j)>>8)&262128
	if guarded && uint64(fR) >= m.MaxMem || !guarded && uint64(fR)|(m.MemSize.Load()-uint64(fR+1808)) >= 1<<48 {
		panic(oob{})
	}
	amJ = *(*int64)(unsafe.Add(a, uint64(fR)+1800))
	if amJ != int64(uint64(j+3)>>12) {
		goto mL
	}
	if !guarded && uint64(fR+1800)|(m.MemSize.Load()-uint64(fR+1800+16)) >= 1<<48 {
		panic(oob{})
	}
	tb = *(*int64)(unsafe.Add(a, uint64(fR+1800)+8))
	if guarded && uint64(tb+j) >= m.MaxMem || !guarded && uint64(tb+j)|(m.MemSize.Load()-uint64(tb+j+4)) >= 1<<48 {
		panic(oob{})
	}
	ad7 = *(*int32)(unsafe.Add(a, uint64(tb+j)))
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(u)+12)) = ad7
	lw = u + 12
mM:
	if eh == 31 {
		goto as
	}
	if guarded && uint64(lw) >= m.MaxMem || !guarded && uint64(lw)|(m.MemSize.Load()-uint64(lw+4)) >= 1<<48 {
		panic(oob{})
	}
	amS = int64(*(*uint32)(unsafe.Add(a, uint64(lw))))
	zZ = amS
cE:
	tg = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(tg+base.I64_extend_i32_u(eh)<<3) >= m.MaxMem || !guarded && uint64(tg+base.I64_extend_i32_u(eh)<<3)|(m.MemSize.Load()-uint64(tg+base.I64_extend_i32_u(eh)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(tg+base.I64_extend_i32_u(eh)<<3))) = zZ
as:
	if !guarded && m.MemSize.Load() < uint64(_consts[38]) {
		panic(oob{})
	}
	aei = *(*int32)(unsafe.Add(a, _consts[39]))
	if guarded && uint64(U) >= m.MaxMem || !guarded && uint64(U)|(m.MemSize.Load()-uint64(U+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(U))) = aei
Q:
	m.G0 = u + 112
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+130)) >= 1<<48 {
		panic(oob{})
	}
	aej = int32(*(*uint16)(unsafe.Add(a, uint64(b)+128)))
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+131)) >= 1<<48 {
		panic(oob{})
	}
	aek = int32(*(*uint8)(unsafe.Add(a, uint64(b)+130)))
	cD = aej
	c1 = aek
	goto m
bp:
	if guarded && uint64(U) >= m.MaxMem || !guarded && uint64(U)|(m.MemSize.Load()-uint64(U+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(U))) = uint16(wT)
	goto Q
mK:
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	lI = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	fV = lI + int64(uint64(j)>>8)&262128
	if guarded && uint64(fV) >= m.MaxMem || !guarded && uint64(fV)|(m.MemSize.Load()-uint64(fV+1808)) >= 1<<48 {
		panic(oob{})
	}
	and = *(*int64)(unsafe.Add(a, uint64(fV)+1800))
	if and != int64(uint64(j+3)>>12) {
		goto mN
	}
	if !guarded && uint64(fV+1800)|(m.MemSize.Load()-uint64(fV+1800+16)) >= 1<<48 {
		panic(oob{})
	}
	tf = *(*int64)(unsafe.Add(a, uint64(fV+1800)+8))
	if guarded && uint64(tf+j) >= m.MaxMem || !guarded && uint64(tf+j)|(m.MemSize.Load()-uint64(tf+j+4)) >= 1<<48 {
		panic(oob{})
	}
	aeh = *(*int32)(unsafe.Add(a, uint64(tf+j)))
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+56)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(u)+52)) = aeh
	lP = u + 52
mO:
	if eh == 31 {
		goto as
	}
	if guarded && uint64(lP) >= m.MaxMem || !guarded && uint64(lP)|(m.MemSize.Load()-uint64(lP+4)) >= 1<<48 {
		panic(oob{})
	}
	anm = int64(*(*int32)(unsafe.Add(a, uint64(lP))))
	zZ = anm
	goto cE
mJ:
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	lx = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	fT = lx + int64(uint64(j)>>8)&262128
	if guarded && uint64(fT) >= m.MaxMem || !guarded && uint64(fT)|(m.MemSize.Load()-uint64(fT+1808)) >= 1<<48 {
		panic(oob{})
	}
	amT = *(*int64)(unsafe.Add(a, uint64(fT)+1800))
	if amT != int64(uint64(j+7)>>12) {
		goto mP
	}
	if !guarded && uint64(fT+1800)|(m.MemSize.Load()-uint64(fT+1800+16)) >= 1<<48 {
		panic(oob{})
	}
	tc = *(*int64)(unsafe.Add(a, uint64(fT+1800)+8))
	if guarded && uint64(tc+j) >= m.MaxMem || !guarded && uint64(tc+j)|(m.MemSize.Load()-uint64(tc+j+8)) >= 1<<48 {
		panic(oob{})
	}
	anb = *(*int64)(unsafe.Add(a, uint64(tc+j)))
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(u)+24)) = anb
	lH = u + 24
mQ:
	if eh == 31 {
		goto as
	}
	if guarded && uint64(lH) >= m.MaxMem || !guarded && uint64(lH)|(m.MemSize.Load()-uint64(lH+8)) >= 1<<48 {
		panic(oob{})
	}
	anc = *(*int64)(unsafe.Add(a, uint64(lH)))
	zZ = anc
	goto cE
mR:
	Es = wS + 2
	if Es == 4 {
		goto mS
	}
	aj = u - -64
	amw = m.G0
	v = amw - 112
	m.G0 = v
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	li = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	lj = li + int64(uint64(j)>>8)&262128
	b9 = lj + 1800
	if guarded && uint64(lj) >= m.MaxMem || !guarded && uint64(lj)|(m.MemSize.Load()-uint64(lj+1808)) >= 1<<48 {
		panic(oob{})
	}
	s7 = *(*int64)(unsafe.Add(a, uint64(lj)+1800))
	switch base.I32_wrap_i64(base.I64_extend_i32_u(Es)&3) - 1 {
	case 0:
		goto mT
	case 1:
		goto mU
	case 2:
		goto mV
	default:
	}
	if int64(uint64(j)>>12) != s7 {
		goto mW
	}
	if !guarded && uint64(b9)|(m.MemSize.Load()-uint64(b9+16)) >= 1<<48 {
		panic(oob{})
	}
	s8 = *(*int64)(unsafe.Add(a, uint64(b9)+8))
	if guarded && uint64(s8+j) >= m.MaxMem || !guarded && uint64(s8+j)|(m.MemSize.Load()-uint64(s8+j+1)) >= 1<<48 {
		panic(oob{})
	}
	adU = int32(*(*uint8)(unsafe.Add(a, uint64(s8+j))))
	EE = adU
mX:
	adV = 0
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+26)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(v)+24)) = uint16(adV)
	*(*int64)(unsafe.Add(a, uint64(v)+16)) = base.I64_extend_i32_u(EE) & 255
	c9 = v + 16
bq:
	if guarded && uint64(c9) >= m.MaxMem || !guarded && uint64(c9)|(m.MemSize.Load()-uint64(c9+8)) >= 1<<48 {
		panic(oob{})
	}
	amD = *(*int64)(unsafe.Add(a, uint64(c9)))
	if guarded && uint64(aj) >= m.MaxMem || !guarded && uint64(aj)|(m.MemSize.Load()-uint64(aj+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aj))) = amD
	ie = 8
	if !guarded && uint64(c9+ie)|(m.MemSize.Load()-uint64(c9+ie+8)) >= 1<<48 {
		panic(oob{})
	}
	amE = *(*int64)(unsafe.Add(a, uint64(c9+ie)))
	if !guarded && uint64(aj+ie)|(m.MemSize.Load()-uint64(aj+ie+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aj+ie))) = amE
at:
	m.G0 = v + 112
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+74)) >= 1<<48 {
		panic(oob{})
	}
	EI = int32(*(*uint16)(unsafe.Add(a, uint64(u)+72)))
	if EI != 0 {
		wT = EI
		goto bp
	}
	amF = *(*int64)(unsafe.Add(a, uint64(u)+64))
	Ul = amF
	Um = 0
mY:
	if !guarded && m.MemSize.Load() < uint64(_consts[38]) {
		panic(oob{})
	}
	adZ = *(*int32)(unsafe.Add(a, _consts[39]))
	if guarded && uint64(U) >= m.MaxMem || !guarded && uint64(U)|(m.MemSize.Load()-uint64(U+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(U))) = adZ
	amI = *(*int64)(unsafe.Add(a, uint64(l1)))
	lo = amI + base.I64_extend_i32_u(eh)<<4
	if guarded && uint64(lo) >= m.MaxMem || !guarded && uint64(lo)|(m.MemSize.Load()-uint64(lo+304)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(lo)+296)) = Um
	*(*int64)(unsafe.Add(a, uint64(lo)+288)) = Ul
	goto Q
mI:
	if wS != 3 {
		goto mR
	}
	adN = 2
	if guarded && uint64(U) >= m.MaxMem || !guarded && uint64(U)|(m.MemSize.Load()-uint64(U+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(U)+2)) = uint8(adN)
	adO = 0
	*(*uint16)(unsafe.Add(a, uint64(U))) = uint16(adO)
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	kY = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(kY) >= m.MaxMem || !guarded && uint64(kY)|(m.MemSize.Load()-uint64(kY+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(kY)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(kY)+8)) = 3
	goto Q
cF:
	if guarded && uint64(ln) >= m.MaxMem || !guarded && uint64(ln)|(m.MemSize.Load()-uint64(ln+8)) >= 1<<48 {
		panic(oob{})
	}
	amH = *(*int64)(unsafe.Add(a, uint64(ln)))
	Ul = amd
	Um = amH
	goto mY
mZ:
	if !guarded && uint64(fP)|(m.MemSize.Load()-uint64(fP+16)) >= 1<<48 {
		panic(oob{})
	}
	amG = *(*int64)(unsafe.Add(a, uint64(fP)+8))
	ln = amG + b8
	goto cF
mS:
	if !guarded && uint64(l1+16)|(m.MemSize.Load()-uint64(l1+16+8)) >= 1<<48 {
		panic(oob{})
	}
	dJ = *(*int64)(unsafe.Add(a, uint64(l1+16)))
	T8 = dJ + 1800
	fN = T8 + int64(uint64(j)>>8)&262128
	if guarded && uint64(fN) >= m.MaxMem || !guarded && uint64(fN)|(m.MemSize.Load()-uint64(fN+8)) >= 1<<48 {
		panic(oob{})
	}
	alU = *(*int64)(unsafe.Add(a, uint64(fN)))
	if alU != int64(uint64(j+7)>>12) {
		goto m0
	}
	if !guarded && uint64(fN)|(m.MemSize.Load()-uint64(fN+16)) >= 1<<48 {
		panic(oob{})
	}
	amc = *(*int64)(unsafe.Add(a, uint64(fN)+8))
	k8 = amc + j
m1:
	if guarded && uint64(k8) >= m.MaxMem || !guarded && uint64(k8)|(m.MemSize.Load()-uint64(k8+8)) >= 1<<48 {
		panic(oob{})
	}
	amd = *(*int64)(unsafe.Add(a, uint64(k8)))
	Ud = 8
	b8 = j + Ud
	fP = T8 + int64(uint64(b8)>>(uint(Ud)%64))&262128
	if guarded && uint64(fP) >= m.MaxMem || !guarded && uint64(fP)|(m.MemSize.Load()-uint64(fP+8)) >= 1<<48 {
		panic(oob{})
	}
	ame = *(*int64)(unsafe.Add(a, uint64(fP)))
	if ame == int64(uint64(j+15)>>12) {
		goto mZ
	}
	ao = u + 96
	amf = m.G0
	aC = amf - 48
	m.G0 = aC
	Ue = dJ + 1800
	c8 = Ue + int64(uint64(b8)>>8)&262128
	if guarded && uint64(c8) >= m.MaxMem || !guarded && uint64(c8)|(m.MemSize.Load()-uint64(c8+8)) >= 1<<48 {
		panic(oob{})
	}
	Uf = *(*int64)(unsafe.Add(a, uint64(c8)))
	Ug = int64(uint64(b8) >> 12)
	zV = b8 & 4095
	if uint64(zV) <= 4088 {
		goto m2
	}
	if Ug != Uf {
		goto m3
	}
	if !guarded && uint64(c8)|(m.MemSize.Load()-uint64(c8+16)) >= 1<<48 {
		panic(oob{})
	}
	amk = *(*int64)(unsafe.Add(a, uint64(c8)+8))
	dL = amk + b8
m4:
	id = b8 | 4095 + 1
	fQ = Ue + int64(uint64(id)>>8)&262128
	if guarded && uint64(fQ) >= m.MaxMem || !guarded && uint64(fQ)|(m.MemSize.Load()-uint64(fQ+8)) >= 1<<48 {
		panic(oob{})
	}
	aml = *(*int64)(unsafe.Add(a, uint64(fQ)))
	if aml == int64(uint64(id)>>12) {
		goto m5
	}
	m.StepsLeft = d - 1
	Fn16485(m, aC+32, dJ, id, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(aC) >= m.MaxMem || !guarded && uint64(aC)|(m.MemSize.Load()-uint64(aC+42)) >= 1<<48 {
		panic(oob{})
	}
	EB = int32(*(*uint16)(unsafe.Add(a, uint64(aC)+40)))
	if EB != 0 {
		goto m6
	}
	amn = *(*int64)(unsafe.Add(a, uint64(aC)+32))
	Uh = amn
m7:
	adS = 0
	if guarded && uint64(ao) >= m.MaxMem || !guarded && uint64(ao)|(m.MemSize.Load()-uint64(ao+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(ao)+8)) = uint16(adS)
	eA = id - b8
	eB = Uh - eA
	if 7 < uint64(eA) {
		goto m8
	}
	la = eB
m9:
	if guarded && uint64(la+7) >= m.MaxMem || !guarded && uint64(la+7)|(m.MemSize.Load()-uint64(la+7+1)) >= 1<<48 {
		panic(oob{})
	}
	amo = int64(*(*uint8)(unsafe.Add(a, uint64(la+7))))
	if 6 < uint64(eA) {
		goto na
	}
	lb = eB
nb:
	if guarded && uint64(lb+6) >= m.MaxMem || !guarded && uint64(lb+6)|(m.MemSize.Load()-uint64(lb+6+1)) >= 1<<48 {
		panic(oob{})
	}
	amp = int64(*(*uint8)(unsafe.Add(a, uint64(lb+6))))
	if 5 < uint64(eA) {
		goto nc
	}
	lc = eB
nd:
	if guarded && uint64(lc+5) >= m.MaxMem || !guarded && uint64(lc+5)|(m.MemSize.Load()-uint64(lc+5+1)) >= 1<<48 {
		panic(oob{})
	}
	amq = int64(*(*uint8)(unsafe.Add(a, uint64(lc+5))))
	if 4 < uint64(eA) {
		goto ne
	}
	ld = eB
nf:
	if guarded && uint64(ld+4) >= m.MaxMem || !guarded && uint64(ld+4)|(m.MemSize.Load()-uint64(ld+4+1)) >= 1<<48 {
		panic(oob{})
	}
	amr = int64(*(*uint8)(unsafe.Add(a, uint64(ld+4))))
	if 3 < uint64(eA) {
		goto ng
	}
	le = eB
nh:
	if guarded && uint64(le+3) >= m.MaxMem || !guarded && uint64(le+3)|(m.MemSize.Load()-uint64(le+3+1)) >= 1<<48 {
		panic(oob{})
	}
	ams = int64(*(*uint8)(unsafe.Add(a, uint64(le+3))))
	if 2 < uint64(eA) {
		goto ni
	}
	lf = eB
nj:
	if guarded && uint64(lf+2) >= m.MaxMem || !guarded && uint64(lf+2)|(m.MemSize.Load()-uint64(lf+2+1)) >= 1<<48 {
		panic(oob{})
	}
	amt = int64(*(*uint8)(unsafe.Add(a, uint64(lf+2))))
	if 1 < uint64(eA) {
		goto nk
	}
	lg = eB
nl:
	if guarded && uint64(lg+1) >= m.MaxMem || !guarded && uint64(lg+1)|(m.MemSize.Load()-uint64(lg+1+1)) >= 1<<48 {
		panic(oob{})
	}
	amu = int64(*(*uint8)(unsafe.Add(a, uint64(lg+1))))
	if b8 == id {
		goto nm
	}
	lh = dL
nn:
	if guarded && uint64(lh) >= m.MaxMem || !guarded && uint64(lh)|(m.MemSize.Load()-uint64(lh+1)) >= 1<<48 {
		panic(oob{})
	}
	amv = int64(*(*uint8)(unsafe.Add(a, uint64(lh))))
	*(*int64)(unsafe.Add(a, uint64(ao))) = amo<<56 | amp<<48 | amq<<40 | amr<<32 | ams<<24 | amt<<16 | amu<<8 | amv
au:
	m.G0 = aC + 48
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+106)) >= 1<<48 {
		panic(oob{})
	}
	EC = int32(*(*uint16)(unsafe.Add(a, uint64(u)+104)))
	if EC != 0 {
		wT = EC
		goto bp
	}
	ln = u + 96
	goto cF
m0:
	an = u + 80
	alV = m.G0
	aB = alV - 48
	m.G0 = aB
	T9 = dJ + 1800
	c7 = T9 + int64(uint64(j)>>8)&262128
	if guarded && uint64(c7) >= m.MaxMem || !guarded && uint64(c7)|(m.MemSize.Load()-uint64(c7+8)) >= 1<<48 {
		panic(oob{})
	}
	Ua = *(*int64)(unsafe.Add(a, uint64(c7)))
	Ub = int64(uint64(j) >> 12)
	zU = j & 4095
	if uint64(zU) <= 4088 {
		goto no
	}
	if Ub != Ua {
		goto np
	}
	if !guarded && uint64(c7)|(m.MemSize.Load()-uint64(c7+16)) >= 1<<48 {
		panic(oob{})
	}
	al0 = *(*int64)(unsafe.Add(a, uint64(c7)+8))
	dK = al0 + j
nq:
	ic = j | 4095 + 1
	fO = T9 + int64(uint64(ic)>>8)&262128
	if guarded && uint64(fO) >= m.MaxMem || !guarded && uint64(fO)|(m.MemSize.Load()-uint64(fO+8)) >= 1<<48 {
		panic(oob{})
	}
	al1 = *(*int64)(unsafe.Add(a, uint64(fO)))
	if al1 == int64(uint64(ic)>>12) {
		goto nr
	}
	m.StepsLeft = d - 1
	Fn16485(m, aB+32, dJ, ic, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(aB) >= m.MaxMem || !guarded && uint64(aB)|(m.MemSize.Load()-uint64(aB+42)) >= 1<<48 {
		panic(oob{})
	}
	Ew = int32(*(*uint16)(unsafe.Add(a, uint64(aB)+40)))
	if Ew != 0 {
		goto ns
	}
	al3 = *(*int64)(unsafe.Add(a, uint64(aB)+32))
	Uc = al3
nt:
	adQ = 0
	if guarded && uint64(an) >= m.MaxMem || !guarded && uint64(an)|(m.MemSize.Load()-uint64(an+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(an)+8)) = uint16(adQ)
	ey = ic - j
	ez = Uc - ey
	if 7 < uint64(ey) {
		goto nu
	}
	k0 = ez
nv:
	if guarded && uint64(k0+7) >= m.MaxMem || !guarded && uint64(k0+7)|(m.MemSize.Load()-uint64(k0+7+1)) >= 1<<48 {
		panic(oob{})
	}
	al4 = int64(*(*uint8)(unsafe.Add(a, uint64(k0+7))))
	if 6 < uint64(ey) {
		goto nw
	}
	k1 = ez
nx:
	if guarded && uint64(k1+6) >= m.MaxMem || !guarded && uint64(k1+6)|(m.MemSize.Load()-uint64(k1+6+1)) >= 1<<48 {
		panic(oob{})
	}
	al5 = int64(*(*uint8)(unsafe.Add(a, uint64(k1+6))))
	if 5 < uint64(ey) {
		goto ny
	}
	k2 = ez
nz:
	if guarded && uint64(k2+5) >= m.MaxMem || !guarded && uint64(k2+5)|(m.MemSize.Load()-uint64(k2+5+1)) >= 1<<48 {
		panic(oob{})
	}
	al6 = int64(*(*uint8)(unsafe.Add(a, uint64(k2+5))))
	if 4 < uint64(ey) {
		goto nA
	}
	k3 = ez
nB:
	if guarded && uint64(k3+4) >= m.MaxMem || !guarded && uint64(k3+4)|(m.MemSize.Load()-uint64(k3+4+1)) >= 1<<48 {
		panic(oob{})
	}
	al7 = int64(*(*uint8)(unsafe.Add(a, uint64(k3+4))))
	if 3 < uint64(ey) {
		goto nC
	}
	k4 = ez
nD:
	if guarded && uint64(k4+3) >= m.MaxMem || !guarded && uint64(k4+3)|(m.MemSize.Load()-uint64(k4+3+1)) >= 1<<48 {
		panic(oob{})
	}
	al8 = int64(*(*uint8)(unsafe.Add(a, uint64(k4+3))))
	if 2 < uint64(ey) {
		goto nE
	}
	k5 = ez
nF:
	if guarded && uint64(k5+2) >= m.MaxMem || !guarded && uint64(k5+2)|(m.MemSize.Load()-uint64(k5+2+1)) >= 1<<48 {
		panic(oob{})
	}
	al9 = int64(*(*uint8)(unsafe.Add(a, uint64(k5+2))))
	if 1 < uint64(ey) {
		goto nG
	}
	k6 = ez
nH:
	if guarded && uint64(k6+1) >= m.MaxMem || !guarded && uint64(k6+1)|(m.MemSize.Load()-uint64(k6+1+1)) >= 1<<48 {
		panic(oob{})
	}
	ama = int64(*(*uint8)(unsafe.Add(a, uint64(k6+1))))
	if j == ic {
		goto nI
	}
	k7 = dK
nJ:
	if guarded && uint64(k7) >= m.MaxMem || !guarded && uint64(k7)|(m.MemSize.Load()-uint64(k7+1)) >= 1<<48 {
		panic(oob{})
	}
	amb = int64(*(*uint8)(unsafe.Add(a, uint64(k7))))
	*(*int64)(unsafe.Add(a, uint64(an))) = al4<<56 | al5<<48 | al6<<40 | al7<<32 | al8<<24 | al9<<16 | ama<<8 | amb
av:
	m.G0 = aB + 48
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+90)) >= 1<<48 {
		panic(oob{})
	}
	Ex = int32(*(*uint16)(unsafe.Add(a, uint64(u)+88)))
	if Ex == 0 {
		k8 = u + 80
		goto m1
	}
	wT = Ex
	goto bp
ns:
	if guarded && uint64(an) >= m.MaxMem || !guarded && uint64(an)|(m.MemSize.Load()-uint64(an+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(an)+8)) = uint16(Ew)
	goto av
nK:
	if guarded && uint64(an) >= m.MaxMem || !guarded && uint64(an)|(m.MemSize.Load()-uint64(an+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(an)+8)) = uint16(Et)
	goto av
no:
	if Ub == Ua {
		goto nL
	}
	m.StepsLeft = d - 1
	Fn16485(m, aB, dJ, j, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(aB) >= m.MaxMem || !guarded && uint64(aB)|(m.MemSize.Load()-uint64(aB+10)) >= 1<<48 {
		panic(oob{})
	}
	Et = int32(*(*uint16)(unsafe.Add(a, uint64(aB)+8)))
	if Et != 0 {
		goto nK
	}
	alX = *(*int64)(unsafe.Add(a, uint64(aB)))
	kZ = alX + zU
nM:
	adP = 0
	if guarded && uint64(an) >= m.MaxMem || !guarded && uint64(an)|(m.MemSize.Load()-uint64(an+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(an)+8)) = uint16(adP)
	if guarded && uint64(kZ) >= m.MaxMem || !guarded && uint64(kZ)|(m.MemSize.Load()-uint64(kZ+8)) >= 1<<48 {
		panic(oob{})
	}
	alY = *(*int64)(unsafe.Add(a, uint64(kZ)))
	*(*int64)(unsafe.Add(a, uint64(an))) = alY
	goto av
nL:
	if !guarded && uint64(c7)|(m.MemSize.Load()-uint64(c7+16)) >= 1<<48 {
		panic(oob{})
	}
	alW = *(*int64)(unsafe.Add(a, uint64(c7)+8))
	kZ = alW + j
	goto nM
np:
	Eu = 0
	m.StepsLeft = d - 1
	Fn16485(m, aB+16, dJ, j, Eu)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(aB) >= m.MaxMem || !guarded && uint64(aB)|(m.MemSize.Load()-uint64(aB+26)) >= 1<<48 {
		panic(oob{})
	}
	Ev = int32(*(*uint16)(unsafe.Add(a, uint64(aB)+24)))
	if Ev != Eu {
		if guarded && uint64(an) >= m.MaxMem || !guarded && uint64(an)|(m.MemSize.Load()-uint64(an+10)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint16)(unsafe.Add(a, uint64(an)+8)) = uint16(Ev)
		goto av
	}
	alZ = *(*int64)(unsafe.Add(a, uint64(aB)+16))
	dK = alZ + zU
	goto nq
nr:
	if !guarded && uint64(fO)|(m.MemSize.Load()-uint64(fO+16)) >= 1<<48 {
		panic(oob{})
	}
	al2 = *(*int64)(unsafe.Add(a, uint64(fO)+8))
	Uc = al2 + ic
	goto nt
nu:
	k0 = dK
	goto nv
nw:
	k1 = dK
	goto nx
ny:
	k2 = dK
	goto nz
nA:
	k3 = dK
	goto nB
nC:
	k4 = dK
	goto nD
nE:
	k5 = dK
	goto nF
nG:
	k6 = dK
	goto nH
nI:
	k7 = ez
	goto nJ
m6:
	if guarded && uint64(ao) >= m.MaxMem || !guarded && uint64(ao)|(m.MemSize.Load()-uint64(ao+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(ao)+8)) = uint16(EB)
	goto au
nN:
	if guarded && uint64(ao) >= m.MaxMem || !guarded && uint64(ao)|(m.MemSize.Load()-uint64(ao+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(ao)+8)) = uint16(Ey)
	goto au
m2:
	if Ug == Uf {
		goto nO
	}
	m.StepsLeft = d - 1
	Fn16485(m, aC, dJ, b8, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(aC) >= m.MaxMem || !guarded && uint64(aC)|(m.MemSize.Load()-uint64(aC+10)) >= 1<<48 {
		panic(oob{})
	}
	Ey = int32(*(*uint16)(unsafe.Add(a, uint64(aC)+8)))
	if Ey != 0 {
		goto nN
	}
	amh = *(*int64)(unsafe.Add(a, uint64(aC)))
	k9 = amh + zV
nP:
	adR = 0
	if guarded && uint64(ao) >= m.MaxMem || !guarded && uint64(ao)|(m.MemSize.Load()-uint64(ao+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(ao)+8)) = uint16(adR)
	if guarded && uint64(k9) >= m.MaxMem || !guarded && uint64(k9)|(m.MemSize.Load()-uint64(k9+8)) >= 1<<48 {
		panic(oob{})
	}
	ami = *(*int64)(unsafe.Add(a, uint64(k9)))
	*(*int64)(unsafe.Add(a, uint64(ao))) = ami
	goto au
nO:
	if !guarded && uint64(c8)|(m.MemSize.Load()-uint64(c8+16)) >= 1<<48 {
		panic(oob{})
	}
	amg = *(*int64)(unsafe.Add(a, uint64(c8)+8))
	k9 = amg + b8
	goto nP
m3:
	Ez = 0
	m.StepsLeft = d - 1
	Fn16485(m, aC+16, dJ, b8, Ez)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(aC) >= m.MaxMem || !guarded && uint64(aC)|(m.MemSize.Load()-uint64(aC+26)) >= 1<<48 {
		panic(oob{})
	}
	EA = int32(*(*uint16)(unsafe.Add(a, uint64(aC)+24)))
	if EA != Ez {
		if guarded && uint64(ao) >= m.MaxMem || !guarded && uint64(ao)|(m.MemSize.Load()-uint64(ao+10)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint16)(unsafe.Add(a, uint64(ao)+8)) = uint16(EA)
		goto au
	}
	amj = *(*int64)(unsafe.Add(a, uint64(aC)+16))
	dL = amj + zV
	goto m4
m5:
	if !guarded && uint64(fQ)|(m.MemSize.Load()-uint64(fQ+16)) >= 1<<48 {
		panic(oob{})
	}
	amm = *(*int64)(unsafe.Add(a, uint64(fQ)+8))
	Uh = amm + id
	goto m7
m8:
	la = dL
	goto m9
na:
	lb = dL
	goto nb
nc:
	lc = dL
	goto nd
ne:
	ld = dL
	goto nf
ng:
	le = dL
	goto nh
ni:
	lf = dL
	goto nj
nk:
	lg = dL
	goto nl
nm:
	lh = eB
	goto nn
mV:
	if int64(uint64(j+7)>>12) != s7 {
		goto nQ
	}
	if !guarded && uint64(b9)|(m.MemSize.Load()-uint64(b9+16)) >= 1<<48 {
		panic(oob{})
	}
	amB = *(*int64)(unsafe.Add(a, uint64(b9)+8))
	lm = amB + j
nR:
	adY = 0
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+106)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(v)+104)) = uint16(adY)
	if guarded && uint64(lm) >= m.MaxMem || !guarded && uint64(lm)|(m.MemSize.Load()-uint64(lm+8)) >= 1<<48 {
		panic(oob{})
	}
	amC = *(*int64)(unsafe.Add(a, uint64(lm)))
	*(*int64)(unsafe.Add(a, uint64(v)+96)) = amC
	c9 = v + 96
	goto bq
mU:
	if int64(uint64(j+3)>>12) != s7 {
		goto nS
	}
	if !guarded && uint64(b9)|(m.MemSize.Load()-uint64(b9+16)) >= 1<<48 {
		panic(oob{})
	}
	amz = *(*int64)(unsafe.Add(a, uint64(b9)+8))
	ll = amz + j
nT:
	adX = 0
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(v)+72)) = uint16(adX)
	if guarded && uint64(ll) >= m.MaxMem || !guarded && uint64(ll)|(m.MemSize.Load()-uint64(ll+4)) >= 1<<48 {
		panic(oob{})
	}
	amA = int64(*(*uint32)(unsafe.Add(a, uint64(ll))))
	*(*int64)(unsafe.Add(a, uint64(v)+64)) = amA
	c9 = v - -64
	goto bq
mT:
	if int64(uint64(j+1)>>12) != s7 {
		goto nU
	}
	if !guarded && uint64(b9)|(m.MemSize.Load()-uint64(b9+16)) >= 1<<48 {
		panic(oob{})
	}
	amx = *(*int64)(unsafe.Add(a, uint64(b9)+8))
	lk = amx + j
nV:
	adW = 0
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+50)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(v)+48)) = uint16(adW)
	if guarded && uint64(lk) >= m.MaxMem || !guarded && uint64(lk)|(m.MemSize.Load()-uint64(lk+2)) >= 1<<48 {
		panic(oob{})
	}
	amy = int64(*(*uint16)(unsafe.Add(a, uint64(lk))))
	*(*int64)(unsafe.Add(a, uint64(v)+40)) = amy
	c9 = v + 40
	goto bq
mW:
	m.StepsLeft = d - 1
	Fn16493(m, v+12, li, j)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+14)) >= 1<<48 {
		panic(oob{})
	}
	ED = int32(*(*uint16)(unsafe.Add(a, uint64(v)+12)))
	if ED != 0 {
		if guarded && uint64(aj) >= m.MaxMem || !guarded && uint64(aj)|(m.MemSize.Load()-uint64(aj+10)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint16)(unsafe.Add(a, uint64(aj)+8)) = uint16(ED)
		goto at
	}
	if !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+15)) >= 1<<48 {
		panic(oob{})
	}
	adT = int32(*(*uint8)(unsafe.Add(a, uint64(v)+14)))
	EE = adT
	goto mX
nU:
	Ui = v + 36
	m.StepsLeft = d - 1
	Fn16492(m, Ui, li, j)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+40)) >= 1<<48 {
		panic(oob{})
	}
	EF = int32(*(*uint16)(unsafe.Add(a, uint64(v)+38)))
	if EF == 0 {
		lk = Ui
		goto nV
	}
	if guarded && uint64(aj) >= m.MaxMem || !guarded && uint64(aj)|(m.MemSize.Load()-uint64(aj+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(aj)+8)) = uint16(EF)
	goto at
nS:
	Uj = v + 56
	m.StepsLeft = d - 1
	Fn16491(m, Uj, li, j)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+62)) >= 1<<48 {
		panic(oob{})
	}
	EG = int32(*(*uint16)(unsafe.Add(a, uint64(v)+60)))
	if EG == 0 {
		ll = Uj
		goto nT
	}
	if guarded && uint64(aj) >= m.MaxMem || !guarded && uint64(aj)|(m.MemSize.Load()-uint64(aj+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(aj)+8)) = uint16(EG)
	goto at
nQ:
	Uk = v + 80
	m.StepsLeft = d - 1
	Fn16490(m, Uk, li, j)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+90)) >= 1<<48 {
		panic(oob{})
	}
	EH = int32(*(*uint16)(unsafe.Add(a, uint64(v)+88)))
	if EH == 0 {
		lm = Uk
		goto nR
	}
	if guarded && uint64(aj) >= m.MaxMem || !guarded && uint64(aj)|(m.MemSize.Load()-uint64(aj+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(aj)+8)) = uint16(EH)
	goto at
mL:
	ap = u + 16
	amK = m.G0
	aD = amK - 48
	m.G0 = aD
	Un = lp + 1800
	da = Un + int64(uint64(j)>>8)&262128
	if guarded && uint64(da) >= m.MaxMem || !guarded && uint64(da)|(m.MemSize.Load()-uint64(da+8)) >= 1<<48 {
		panic(oob{})
	}
	Uo = *(*int64)(unsafe.Add(a, uint64(da)))
	Up = int64(uint64(j) >> 12)
	zW = j & 4095
	if uint64(zW) <= 4092 {
		goto nW
	}
	if Uo != Up {
		goto nX
	}
	if !guarded && uint64(da)|(m.MemSize.Load()-uint64(da+16)) >= 1<<48 {
		panic(oob{})
	}
	amO = *(*int64)(unsafe.Add(a, uint64(da)+8))
	lr = amO + j
nY:
	ig = j | 4095 + 1
	fS = Un + int64(uint64(ig)>>8)&262128
	if guarded && uint64(fS) >= m.MaxMem || !guarded && uint64(fS)|(m.MemSize.Load()-uint64(fS+8)) >= 1<<48 {
		panic(oob{})
	}
	amP = *(*int64)(unsafe.Add(a, uint64(fS)))
	if amP == int64(uint64(ig)>>12) {
		goto nZ
	}
	m.StepsLeft = d - 1
	Fn16485(m, aD+32, lp, ig, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(aD) >= m.MaxMem || !guarded && uint64(aD)|(m.MemSize.Load()-uint64(aD+42)) >= 1<<48 {
		panic(oob{})
	}
	EM = int32(*(*uint16)(unsafe.Add(a, uint64(aD)+40)))
	if EM != 0 {
		goto n0
	}
	amR = *(*int64)(unsafe.Add(a, uint64(aD)+32))
	Uq = amR
n1:
	ad2 = 0
	if guarded && uint64(ap) >= m.MaxMem || !guarded && uint64(ap)|(m.MemSize.Load()-uint64(ap+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(ap)+4)) = uint16(ad2)
	s9 = ig - j
	ta = Uq - s9
	if 3 < uint64(s9) {
		goto n2
	}
	ls = ta
n3:
	if guarded && uint64(ls+3) >= m.MaxMem || !guarded && uint64(ls+3)|(m.MemSize.Load()-uint64(ls+3+1)) >= 1<<48 {
		panic(oob{})
	}
	ad3 = int32(*(*uint8)(unsafe.Add(a, uint64(ls+3))))
	if 2 < uint64(s9) {
		goto n4
	}
	lt = ta
n5:
	if guarded && uint64(lt+2) >= m.MaxMem || !guarded && uint64(lt+2)|(m.MemSize.Load()-uint64(lt+2+1)) >= 1<<48 {
		panic(oob{})
	}
	ad4 = int32(*(*uint8)(unsafe.Add(a, uint64(lt+2))))
	if 1 < uint64(s9) {
		goto n6
	}
	lu = ta
n7:
	if guarded && uint64(lu+1) >= m.MaxMem || !guarded && uint64(lu+1)|(m.MemSize.Load()-uint64(lu+1+1)) >= 1<<48 {
		panic(oob{})
	}
	ad5 = int32(*(*uint8)(unsafe.Add(a, uint64(lu+1))))
	if j == ig {
		goto n8
	}
	lv = lr
n9:
	if guarded && uint64(lv) >= m.MaxMem || !guarded && uint64(lv)|(m.MemSize.Load()-uint64(lv+1)) >= 1<<48 {
		panic(oob{})
	}
	ad6 = int32(*(*uint8)(unsafe.Add(a, uint64(lv))))
	*(*int32)(unsafe.Add(a, uint64(ap))) = ad3<<24 | ad4<<16 | ad5<<8 | ad6
aw:
	m.G0 = aD + 48
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+22)) >= 1<<48 {
		panic(oob{})
	}
	EN = int32(*(*uint16)(unsafe.Add(a, uint64(u)+20)))
	if EN == 0 {
		lw = u + 16
		goto mM
	}
	if guarded && uint64(U) >= m.MaxMem || !guarded && uint64(U)|(m.MemSize.Load()-uint64(U+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(U))) = uint16(EN)
	goto Q
n0:
	if guarded && uint64(ap) >= m.MaxMem || !guarded && uint64(ap)|(m.MemSize.Load()-uint64(ap+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(ap)+4)) = uint16(EM)
	goto aw
oa:
	if guarded && uint64(ap) >= m.MaxMem || !guarded && uint64(ap)|(m.MemSize.Load()-uint64(ap+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(ap)+4)) = uint16(EJ)
	goto aw
nW:
	if Uo == Up {
		goto ob
	}
	m.StepsLeft = d - 1
	Fn16485(m, aD, lp, j, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(aD) >= m.MaxMem || !guarded && uint64(aD)|(m.MemSize.Load()-uint64(aD+10)) >= 1<<48 {
		panic(oob{})
	}
	EJ = int32(*(*uint16)(unsafe.Add(a, uint64(aD)+8)))
	if EJ != 0 {
		goto oa
	}
	amM = *(*int64)(unsafe.Add(a, uint64(aD)))
	lq = amM + zW
oc:
	ad0 = 0
	if guarded && uint64(ap) >= m.MaxMem || !guarded && uint64(ap)|(m.MemSize.Load()-uint64(ap+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(ap)+4)) = uint16(ad0)
	if guarded && uint64(lq) >= m.MaxMem || !guarded && uint64(lq)|(m.MemSize.Load()-uint64(lq+4)) >= 1<<48 {
		panic(oob{})
	}
	ad1 = *(*int32)(unsafe.Add(a, uint64(lq)))
	*(*int32)(unsafe.Add(a, uint64(ap))) = ad1
	goto aw
ob:
	if !guarded && uint64(da)|(m.MemSize.Load()-uint64(da+16)) >= 1<<48 {
		panic(oob{})
	}
	amL = *(*int64)(unsafe.Add(a, uint64(da)+8))
	lq = amL + j
	goto oc
nX:
	EK = 0
	m.StepsLeft = d - 1
	Fn16485(m, aD+16, lp, j, EK)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(aD) >= m.MaxMem || !guarded && uint64(aD)|(m.MemSize.Load()-uint64(aD+26)) >= 1<<48 {
		panic(oob{})
	}
	EL = int32(*(*uint16)(unsafe.Add(a, uint64(aD)+24)))
	if EL != EK {
		if guarded && uint64(ap) >= m.MaxMem || !guarded && uint64(ap)|(m.MemSize.Load()-uint64(ap+6)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint16)(unsafe.Add(a, uint64(ap)+4)) = uint16(EL)
		goto aw
	}
	amN = *(*int64)(unsafe.Add(a, uint64(aD)+16))
	lr = amN + zW
	goto nY
nZ:
	if !guarded && uint64(fS)|(m.MemSize.Load()-uint64(fS+16)) >= 1<<48 {
		panic(oob{})
	}
	amQ = *(*int64)(unsafe.Add(a, uint64(fS)+8))
	Uq = amQ + ig
	goto n1
n2:
	ls = lr
	goto n3
n4:
	lt = lr
	goto n5
n6:
	lu = lr
	goto n7
n8:
	lv = ta
	goto n9
mP:
	aq = u + 32
	amU = m.G0
	aE = amU - 48
	m.G0 = aE
	Ur = lx + 1800
	db = Ur + int64(uint64(j)>>8)&262128
	if guarded && uint64(db) >= m.MaxMem || !guarded && uint64(db)|(m.MemSize.Load()-uint64(db+8)) >= 1<<48 {
		panic(oob{})
	}
	Us = *(*int64)(unsafe.Add(a, uint64(db)))
	Ut = int64(uint64(j) >> 12)
	zX = j & 4095
	if uint64(zX) <= 4088 {
		goto od
	}
	if Ut != Us {
		goto oe
	}
	if !guarded && uint64(db)|(m.MemSize.Load()-uint64(db+16)) >= 1<<48 {
		panic(oob{})
	}
	amZ = *(*int64)(unsafe.Add(a, uint64(db)+8))
	dM = amZ + j
of:
	ih = j | 4095 + 1
	fU = Ur + int64(uint64(ih)>>8)&262128
	if guarded && uint64(fU) >= m.MaxMem || !guarded && uint64(fU)|(m.MemSize.Load()-uint64(fU+8)) >= 1<<48 {
		panic(oob{})
	}
	am0 = *(*int64)(unsafe.Add(a, uint64(fU)))
	if am0 == int64(uint64(ih)>>12) {
		goto og
	}
	m.StepsLeft = d - 1
	Fn16485(m, aE+32, lx, ih, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(aE) >= m.MaxMem || !guarded && uint64(aE)|(m.MemSize.Load()-uint64(aE+42)) >= 1<<48 {
		panic(oob{})
	}
	ER = int32(*(*uint16)(unsafe.Add(a, uint64(aE)+40)))
	if ER != 0 {
		goto oh
	}
	am2 = *(*int64)(unsafe.Add(a, uint64(aE)+32))
	Uu = am2
oi:
	ad9 = 0
	if guarded && uint64(aq) >= m.MaxMem || !guarded && uint64(aq)|(m.MemSize.Load()-uint64(aq+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(aq)+8)) = uint16(ad9)
	eC = ih - j
	eD = Uu - eC
	if 7 < uint64(eC) {
		goto oj
	}
	lz = eD
ok:
	if guarded && uint64(lz+7) >= m.MaxMem || !guarded && uint64(lz+7)|(m.MemSize.Load()-uint64(lz+7+1)) >= 1<<48 {
		panic(oob{})
	}
	am3 = int64(*(*uint8)(unsafe.Add(a, uint64(lz+7))))
	if 6 < uint64(eC) {
		goto ol
	}
	lA = eD
om:
	if guarded && uint64(lA+6) >= m.MaxMem || !guarded && uint64(lA+6)|(m.MemSize.Load()-uint64(lA+6+1)) >= 1<<48 {
		panic(oob{})
	}
	am4 = int64(*(*uint8)(unsafe.Add(a, uint64(lA+6))))
	if 5 < uint64(eC) {
		goto on
	}
	lB = eD
oo:
	if guarded && uint64(lB+5) >= m.MaxMem || !guarded && uint64(lB+5)|(m.MemSize.Load()-uint64(lB+5+1)) >= 1<<48 {
		panic(oob{})
	}
	am5 = int64(*(*uint8)(unsafe.Add(a, uint64(lB+5))))
	if 4 < uint64(eC) {
		goto op
	}
	lC = eD
oq:
	if guarded && uint64(lC+4) >= m.MaxMem || !guarded && uint64(lC+4)|(m.MemSize.Load()-uint64(lC+4+1)) >= 1<<48 {
		panic(oob{})
	}
	am6 = int64(*(*uint8)(unsafe.Add(a, uint64(lC+4))))
	if 3 < uint64(eC) {
		goto or
	}
	lD = eD
os:
	if guarded && uint64(lD+3) >= m.MaxMem || !guarded && uint64(lD+3)|(m.MemSize.Load()-uint64(lD+3+1)) >= 1<<48 {
		panic(oob{})
	}
	am7 = int64(*(*uint8)(unsafe.Add(a, uint64(lD+3))))
	if 2 < uint64(eC) {
		goto ot
	}
	lE = eD
ou:
	if guarded && uint64(lE+2) >= m.MaxMem || !guarded && uint64(lE+2)|(m.MemSize.Load()-uint64(lE+2+1)) >= 1<<48 {
		panic(oob{})
	}
	am8 = int64(*(*uint8)(unsafe.Add(a, uint64(lE+2))))
	if 1 < uint64(eC) {
		goto ov
	}
	lF = eD
ow:
	if guarded && uint64(lF+1) >= m.MaxMem || !guarded && uint64(lF+1)|(m.MemSize.Load()-uint64(lF+1+1)) >= 1<<48 {
		panic(oob{})
	}
	am9 = int64(*(*uint8)(unsafe.Add(a, uint64(lF+1))))
	if j == ih {
		goto ox
	}
	lG = dM
oy:
	if guarded && uint64(lG) >= m.MaxMem || !guarded && uint64(lG)|(m.MemSize.Load()-uint64(lG+1)) >= 1<<48 {
		panic(oob{})
	}
	ana = int64(*(*uint8)(unsafe.Add(a, uint64(lG))))
	*(*int64)(unsafe.Add(a, uint64(aq))) = am3<<56 | am4<<48 | am5<<40 | am6<<32 | am7<<24 | am8<<16 | am9<<8 | ana
ax:
	m.G0 = aE + 48
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+42)) >= 1<<48 {
		panic(oob{})
	}
	ES = int32(*(*uint16)(unsafe.Add(a, uint64(u)+40)))
	if ES == 0 {
		lH = u + 32
		goto mQ
	}
	if guarded && uint64(U) >= m.MaxMem || !guarded && uint64(U)|(m.MemSize.Load()-uint64(U+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(U))) = uint16(ES)
	goto Q
oh:
	if guarded && uint64(aq) >= m.MaxMem || !guarded && uint64(aq)|(m.MemSize.Load()-uint64(aq+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(aq)+8)) = uint16(ER)
	goto ax
oz:
	if guarded && uint64(aq) >= m.MaxMem || !guarded && uint64(aq)|(m.MemSize.Load()-uint64(aq+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(aq)+8)) = uint16(EO)
	goto ax
od:
	if Ut == Us {
		goto oA
	}
	m.StepsLeft = d - 1
	Fn16485(m, aE, lx, j, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(aE) >= m.MaxMem || !guarded && uint64(aE)|(m.MemSize.Load()-uint64(aE+10)) >= 1<<48 {
		panic(oob{})
	}
	EO = int32(*(*uint16)(unsafe.Add(a, uint64(aE)+8)))
	if EO != 0 {
		goto oz
	}
	amW = *(*int64)(unsafe.Add(a, uint64(aE)))
	ly = amW + zX
oB:
	ad8 = 0
	if guarded && uint64(aq) >= m.MaxMem || !guarded && uint64(aq)|(m.MemSize.Load()-uint64(aq+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(aq)+8)) = uint16(ad8)
	if guarded && uint64(ly) >= m.MaxMem || !guarded && uint64(ly)|(m.MemSize.Load()-uint64(ly+8)) >= 1<<48 {
		panic(oob{})
	}
	amX = *(*int64)(unsafe.Add(a, uint64(ly)))
	*(*int64)(unsafe.Add(a, uint64(aq))) = amX
	goto ax
oA:
	if !guarded && uint64(db)|(m.MemSize.Load()-uint64(db+16)) >= 1<<48 {
		panic(oob{})
	}
	amV = *(*int64)(unsafe.Add(a, uint64(db)+8))
	ly = amV + j
	goto oB
oe:
	EP = 0
	m.StepsLeft = d - 1
	Fn16485(m, aE+16, lx, j, EP)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(aE) >= m.MaxMem || !guarded && uint64(aE)|(m.MemSize.Load()-uint64(aE+26)) >= 1<<48 {
		panic(oob{})
	}
	EQ = int32(*(*uint16)(unsafe.Add(a, uint64(aE)+24)))
	if EQ != EP {
		if guarded && uint64(aq) >= m.MaxMem || !guarded && uint64(aq)|(m.MemSize.Load()-uint64(aq+10)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint16)(unsafe.Add(a, uint64(aq)+8)) = uint16(EQ)
		goto ax
	}
	amY = *(*int64)(unsafe.Add(a, uint64(aE)+16))
	dM = amY + zX
	goto of
og:
	if !guarded && uint64(fU)|(m.MemSize.Load()-uint64(fU+16)) >= 1<<48 {
		panic(oob{})
	}
	am1 = *(*int64)(unsafe.Add(a, uint64(fU)+8))
	Uu = am1 + ih
	goto oi
oj:
	lz = dM
	goto ok
ol:
	lA = dM
	goto om
on:
	lB = dM
	goto oo
op:
	lC = dM
	goto oq
or:
	lD = dM
	goto os
ot:
	lE = dM
	goto ou
ov:
	lF = dM
	goto ow
ox:
	lG = eD
	goto oy
mN:
	ar = u + 56
	ane = m.G0
	aF = ane - 48
	m.G0 = aF
	Uv = lI + 1800
	dc = Uv + int64(uint64(j)>>8)&262128
	if guarded && uint64(dc) >= m.MaxMem || !guarded && uint64(dc)|(m.MemSize.Load()-uint64(dc+8)) >= 1<<48 {
		panic(oob{})
	}
	Uw = *(*int64)(unsafe.Add(a, uint64(dc)))
	Ux = int64(uint64(j) >> 12)
	zY = j & 4095
	if uint64(zY) <= 4092 {
		goto oC
	}
	if Uw != Ux {
		goto oD
	}
	if !guarded && uint64(dc)|(m.MemSize.Load()-uint64(dc+16)) >= 1<<48 {
		panic(oob{})
	}
	ani = *(*int64)(unsafe.Add(a, uint64(dc)+8))
	lK = ani + j
oE:
	ii = j | 4095 + 1
	fW = Uv + int64(uint64(ii)>>8)&262128
	if guarded && uint64(fW) >= m.MaxMem || !guarded && uint64(fW)|(m.MemSize.Load()-uint64(fW+8)) >= 1<<48 {
		panic(oob{})
	}
	anj = *(*int64)(unsafe.Add(a, uint64(fW)))
	if anj == int64(uint64(ii)>>12) {
		goto oF
	}
	m.StepsLeft = d - 1
	Fn16485(m, aF+32, lI, ii, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(aF) >= m.MaxMem || !guarded && uint64(aF)|(m.MemSize.Load()-uint64(aF+42)) >= 1<<48 {
		panic(oob{})
	}
	EW = int32(*(*uint16)(unsafe.Add(a, uint64(aF)+40)))
	if EW != 0 {
		goto oG
	}
	anl = *(*int64)(unsafe.Add(a, uint64(aF)+32))
	Uy = anl
oH:
	aec = 0
	if guarded && uint64(ar) >= m.MaxMem || !guarded && uint64(ar)|(m.MemSize.Load()-uint64(ar+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(ar)+4)) = uint16(aec)
	td = ii - j
	te = Uy - td
	if 3 < uint64(td) {
		goto oI
	}
	lL = te
oJ:
	if guarded && uint64(lL+3) >= m.MaxMem || !guarded && uint64(lL+3)|(m.MemSize.Load()-uint64(lL+3+1)) >= 1<<48 {
		panic(oob{})
	}
	aed = int32(*(*uint8)(unsafe.Add(a, uint64(lL+3))))
	if 2 < uint64(td) {
		goto oK
	}
	lM = te
oL:
	if guarded && uint64(lM+2) >= m.MaxMem || !guarded && uint64(lM+2)|(m.MemSize.Load()-uint64(lM+2+1)) >= 1<<48 {
		panic(oob{})
	}
	aee = int32(*(*uint8)(unsafe.Add(a, uint64(lM+2))))
	if 1 < uint64(td) {
		goto oM
	}
	lN = te
oN:
	if guarded && uint64(lN+1) >= m.MaxMem || !guarded && uint64(lN+1)|(m.MemSize.Load()-uint64(lN+1+1)) >= 1<<48 {
		panic(oob{})
	}
	aef = int32(*(*uint8)(unsafe.Add(a, uint64(lN+1))))
	if j == ii {
		goto oO
	}
	lO = lK
oP:
	if guarded && uint64(lO) >= m.MaxMem || !guarded && uint64(lO)|(m.MemSize.Load()-uint64(lO+1)) >= 1<<48 {
		panic(oob{})
	}
	aeg = int32(*(*uint8)(unsafe.Add(a, uint64(lO))))
	*(*int32)(unsafe.Add(a, uint64(ar))) = aed<<24 | aee<<16 | aef<<8 | aeg
ay:
	m.G0 = aF + 48
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+62)) >= 1<<48 {
		panic(oob{})
	}
	EX = int32(*(*uint16)(unsafe.Add(a, uint64(u)+60)))
	if EX == 0 {
		lP = u + 56
		goto mO
	}
	if guarded && uint64(U) >= m.MaxMem || !guarded && uint64(U)|(m.MemSize.Load()-uint64(U+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(U))) = uint16(EX)
	goto Q
oG:
	if guarded && uint64(ar) >= m.MaxMem || !guarded && uint64(ar)|(m.MemSize.Load()-uint64(ar+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(ar)+4)) = uint16(EW)
	goto ay
oQ:
	if guarded && uint64(ar) >= m.MaxMem || !guarded && uint64(ar)|(m.MemSize.Load()-uint64(ar+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(ar)+4)) = uint16(ET)
	goto ay
oC:
	if Uw == Ux {
		goto oR
	}
	m.StepsLeft = d - 1
	Fn16485(m, aF, lI, j, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(aF) >= m.MaxMem || !guarded && uint64(aF)|(m.MemSize.Load()-uint64(aF+10)) >= 1<<48 {
		panic(oob{})
	}
	ET = int32(*(*uint16)(unsafe.Add(a, uint64(aF)+8)))
	if ET != 0 {
		goto oQ
	}
	ang = *(*int64)(unsafe.Add(a, uint64(aF)))
	lJ = ang + zY
oS:
	aea = 0
	if guarded && uint64(ar) >= m.MaxMem || !guarded && uint64(ar)|(m.MemSize.Load()-uint64(ar+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(ar)+4)) = uint16(aea)
	if guarded && uint64(lJ) >= m.MaxMem || !guarded && uint64(lJ)|(m.MemSize.Load()-uint64(lJ+4)) >= 1<<48 {
		panic(oob{})
	}
	aeb = *(*int32)(unsafe.Add(a, uint64(lJ)))
	*(*int32)(unsafe.Add(a, uint64(ar))) = aeb
	goto ay
oR:
	if !guarded && uint64(dc)|(m.MemSize.Load()-uint64(dc+16)) >= 1<<48 {
		panic(oob{})
	}
	anf = *(*int64)(unsafe.Add(a, uint64(dc)+8))
	lJ = anf + j
	goto oS
oD:
	EU = 0
	m.StepsLeft = d - 1
	Fn16485(m, aF+16, lI, j, EU)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(aF) >= m.MaxMem || !guarded && uint64(aF)|(m.MemSize.Load()-uint64(aF+26)) >= 1<<48 {
		panic(oob{})
	}
	EV = int32(*(*uint16)(unsafe.Add(a, uint64(aF)+24)))
	if EV != EU {
		if guarded && uint64(ar) >= m.MaxMem || !guarded && uint64(ar)|(m.MemSize.Load()-uint64(ar+6)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint16)(unsafe.Add(a, uint64(ar)+4)) = uint16(EV)
		goto ay
	}
	anh = *(*int64)(unsafe.Add(a, uint64(aF)+16))
	lK = anh + zY
	goto oE
oF:
	if !guarded && uint64(fW)|(m.MemSize.Load()-uint64(fW+16)) >= 1<<48 {
		panic(oob{})
	}
	ank = *(*int64)(unsafe.Add(a, uint64(fW)+8))
	Uy = ank + ii
	goto oH
oI:
	lL = lK
	goto oJ
oK:
	lM = lK
	goto oL
oM:
	lN = lK
	goto oN
oO:
	lO = te
	goto oP
oT:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	mu = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(mu) >= m.MaxMem || !guarded && uint64(mu)|(m.MemSize.Load()-uint64(mu+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(mu)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(mu)+8)) = 3
	ai = l0
	aW = b
	aT = 2
	goto c
lS:
	if EZ != 671088640 {
		goto oT
	}
	hH = int32(uint32(c)>>23) & 7
	if 4 <= uint32(hH) {
		goto oU
	}
	qL = int32(uint32(c) >> 30)
	if qL == 3 {
		goto oV
	}
	E0 = c & 4194304
	qM = c & 67108864
	E1 = 0
	wU = base.B2i32(qM == E1) & base.B2i32(qL == 1)
	if wU == E1 {
		goto cG
	}
	wV = 0
	if base.B2i32(E0 == wV)|base.B2i32(hH == wV) == wV {
		goto cG
	}
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	lS = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(lS) >= m.MaxMem || !guarded && uint64(lS)|(m.MemSize.Load()-uint64(lS+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(lS)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(lS)+8)) = 3
	aep = 2
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+95)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+94)) = uint8(aep)
	aeq = int32(*(*uint8)(unsafe.Add(a, uint64(b)+94)))
	cD = 0
	c1 = aeq
	goto m
oU:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	lQ = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(lQ) >= m.MaxMem || !guarded && uint64(lQ)|(m.MemSize.Load()-uint64(lQ+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(lQ)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(lQ)+8)) = 3
	ael = 2
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+95)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+94)) = uint8(ael)
	aem = int32(*(*uint8)(unsafe.Add(a, uint64(b)+94)))
	cD = K
	c1 = aem
	goto m
oV:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	lR = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(lR) >= m.MaxMem || !guarded && uint64(lR)|(m.MemSize.Load()-uint64(lR+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(lR)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(lR)+8)) = 3
	aen = 2
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+95)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+94)) = uint8(aen)
	aeo = int32(*(*uint8)(unsafe.Add(a, uint64(b)+94)))
	cD = 0
	c1 = aeo
	goto m
cG:
	a7 = base.I64_extend_i32_u(int32(uint32(c)>>5) & 31)
	if guarded && uint64(e+a7<<3) >= m.MaxMem || !guarded && uint64(e+a7<<3)|(m.MemSize.Load()-uint64(e+a7<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	Uz = *(*int64)(unsafe.Add(a, uint64(e+a7<<3)))
	wW = 2
	fz = qL + wW
	if qL == wW {
		goto oW
	}
	hI = wW
oX:
	if qM != 0 {
		goto oY
	}
	E2 = hI
oZ:
	z0 = base.I64_extend_i32_u(E2)
	th = Uz + base.I64_extend_i32_u(c)<<42>>57<<(uint(z0)%64)
	if hH == 1 {
		goto o0
	}
	h = th
o1:
	ij = int64(1) << (uint(z0) % 64)
	E3 = 31
	bV = c & E3
	a3 = int32(uint32(c)>>10) & E3
	if E0 != 0 {
		goto o2
	}
	if !guarded && uint64(l1+16)|(m.MemSize.Load()-uint64(l1+16+8)) >= 1<<48 {
		panic(oob{})
	}
	z1 = *(*int64)(unsafe.Add(a, uint64(l1+16)))
	eE = z1 + 263944
	if guarded && uint64(eE+int64(uint64(h)>>8)&262128) >= m.MaxMem || !guarded && uint64(eE+int64(uint64(h)>>8)&262128)|(m.MemSize.Load()-uint64(eE+int64(uint64(h)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	anG = *(*int64)(unsafe.Add(a, uint64(eE+int64(uint64(h)>>8)&262128)))
	if anG&9223372036854775807 != int64(uint64(h)>>12) {
		goto o3
	}
o4:
	fX = int64(2)<<(uint(z0)%64) + h - 1
	if uint64(fX^h) < 4096 {
		goto cH
	}
	if guarded && uint64(eE+int64(uint64(fX)>>8)&262128) >= m.MaxMem || !guarded && uint64(eE+int64(uint64(fX)>>8)&262128)|(m.MemSize.Load()-uint64(eE+int64(uint64(fX)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	anH = *(*int64)(unsafe.Add(a, uint64(eE+int64(uint64(fX)>>8)&262128)))
	if anH&9223372036854775807 == int64(uint64(fX)>>12) {
		goto cH
	}
	m.StepsLeft = d - 1
	Fn16485(m, b+144, z1, fX, 1)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+154)) >= 1<<48 {
		panic(oob{})
	}
	Fh = int32(*(*uint16)(unsafe.Add(a, uint64(b)+152)))
	if Fh != 0 {
		bM = Fh
		goto g
	}
cH:
	if qM != 0 {
		goto o5
	}
	if bV != 31 {
		goto o6
	}
	i4 = 0
	goto cc
oW:
	hI = 3
	goto oX
oY:
	E2 = fz
	goto oZ
o0:
	h = Uz
	goto o1
o7:
	ba = b + 144
	tF = l1 + 16
	if !guarded && uint64(tF)|(m.MemSize.Load()-uint64(tF+8)) >= 1<<48 {
		panic(oob{})
	}
	z2 = *(*int64)(unsafe.Add(a, uint64(tF)))
	aon = m.G0
	bN = aon - 32
	m.G0 = bN
	U3 = z2 + 1800
	gb = U3 + int64(uint64(h)>>8)&262128
	if guarded && uint64(gb) >= m.MaxMem || !guarded && uint64(gb)|(m.MemSize.Load()-uint64(gb+8)) >= 1<<48 {
		panic(oob{})
	}
	aoo = *(*int64)(unsafe.Add(a, uint64(gb)))
	if aoo != int64(uint64(h+7)>>12) {
		goto o8
	}
	if !guarded && uint64(gb)|(m.MemSize.Load()-uint64(gb+16)) >= 1<<48 {
		panic(oob{})
	}
	aop = *(*int64)(unsafe.Add(a, uint64(gb)+8))
	ml = aop + h
o9:
	if guarded && uint64(ml) >= m.MaxMem || !guarded && uint64(ml)|(m.MemSize.Load()-uint64(ml+8)) >= 1<<48 {
		panic(oob{})
	}
	aoq = *(*int64)(unsafe.Add(a, uint64(ml)))
	U4 = 8
	z3 = h + U4
	gc = U3 + int64(uint64(z3)>>(uint(U4)%64))&262128
	if guarded && uint64(gc) >= m.MaxMem || !guarded && uint64(gc)|(m.MemSize.Load()-uint64(gc+8)) >= 1<<48 {
		panic(oob{})
	}
	aor = *(*int64)(unsafe.Add(a, uint64(gc)))
	if aor != int64(uint64(h+15)>>12) {
		goto pa
	}
	if !guarded && uint64(gc)|(m.MemSize.Load()-uint64(gc+16)) >= 1<<48 {
		panic(oob{})
	}
	aos = *(*int64)(unsafe.Add(a, uint64(gc)+8))
	mm = aos + z3
pb:
	if guarded && uint64(ba) >= m.MaxMem || !guarded && uint64(ba)|(m.MemSize.Load()-uint64(ba+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ba))) = aoq
	aeP = 0
	if !guarded && uint64(ba)|(m.MemSize.Load()-uint64(ba+18)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(ba)+16)) = uint16(aeP)
	if guarded && uint64(mm) >= m.MaxMem || !guarded && uint64(mm)|(m.MemSize.Load()-uint64(mm+8)) >= 1<<48 {
		panic(oob{})
	}
	aot = *(*int64)(unsafe.Add(a, uint64(mm)))
	*(*int64)(unsafe.Add(a, uint64(ba)+8)) = aot
cI:
	m.G0 = bN + 32
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+162)) >= 1<<48 {
		panic(oob{})
	}
	FS = int32(*(*uint16)(unsafe.Add(a, uint64(b)+160)))
	if FS == 0 {
		goto eS
	}
	bM = FS
	goto g
o6:
	tE = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(tE+base.I64_extend_i32_u(bV)<<3) >= m.MaxMem || !guarded && uint64(tE+base.I64_extend_i32_u(bV)<<3)|(m.MemSize.Load()-uint64(tE+base.I64_extend_i32_u(bV)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	aom = *(*int64)(unsafe.Add(a, uint64(tE+base.I64_extend_i32_u(bV)<<3)))
	i4 = aom
	goto cc
o5:
	an2 = *(*int64)(unsafe.Add(a, uint64(l1)))
	fY = an2 + base.I64_extend_i32_u(bV)<<4
	if guarded && uint64(fY) >= m.MaxMem || !guarded && uint64(fY)|(m.MemSize.Load()-uint64(fY+296)) >= 1<<48 {
		panic(oob{})
	}
	fZ = *(*int64)(unsafe.Add(a, uint64(fY)+288))
	if fz == 4 {
		goto pc
	}
	switch base.I32_wrap_i64(base.I64_extend_i32_u(fz)&3) - 1 {
	case 0:
		goto pd
	case 1:
		goto pe
	case 2:
		goto pf
	default:
	}
	FC = base.I32_wrap_i64(fZ)
	UV = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	f3 = UV + int64(uint64(h)>>8)&262128
	if guarded && uint64(f3) >= m.MaxMem || !guarded && uint64(f3)|(m.MemSize.Load()-uint64(f3+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	aoe = *(*int64)(unsafe.Add(a, uint64(f3)+uint64(_consts[33])))
	if aoe == int64(uint64(h)>>12) {
		goto pg
	}
	m.StepsLeft = d - 1
	FD = Fn16489(m, UV, h, FC)
	a = m.M
	d = m.StepsLeft
	if FD&65535 != 0 {
		qN = FD
		goto az
	}
	dt = 0
B:
	if dt&65535 != 0 {
		bM = dt
		goto g
	}
	V = h + ij
	tz = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(tz+base.I64_extend_i32_u(a3)<<4) >= m.MaxMem || !guarded && uint64(tz+base.I64_extend_i32_u(a3)<<4)|(m.MemSize.Load()-uint64(tz+base.I64_extend_i32_u(a3)<<4+296)) >= 1<<48 {
		panic(oob{})
	}
	mk = *(*int64)(unsafe.Add(a, uint64(tz+base.I64_extend_i32_u(a3)<<4)+288))
	switch base.I32_wrap_i64(base.I64_extend_i32_u(fz)&3) - 1 {
	case 0:
		goto ph
	case 1:
		goto pi
	case 2:
		goto pj
	default:
	}
	FJ = base.I32_wrap_i64(mk)
	UZ = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	f7 = UZ + int64(uint64(V)>>8)&262128
	if guarded && uint64(f7) >= m.MaxMem || !guarded && uint64(f7)|(m.MemSize.Load()-uint64(f7+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	aoi = *(*int64)(unsafe.Add(a, uint64(f7)+uint64(_consts[33])))
	if aoi == int64(uint64(V)>>12) {
		goto pk
	}
	m.StepsLeft = d - 1
	FK = Fn16489(m, UZ, V, FJ)
	a = m.M
	d = m.StepsLeft
	if FK&65535 != 0 {
		qO = FK
		goto aA
	}
	ei = 0
C:
	wX = ei
pl:
	if wX&65535 != 0 {
		bM = wX
		goto g
	}
	goto cb
cJ:
	if bV != 31 {
		goto iN
	}
	goto cf
pm:
	tq = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(tq+a7<<3) >= m.MaxMem || !guarded && uint64(tq+a7<<3)|(m.MemSize.Load()-uint64(tq+a7<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(tq+a7<<3))) = th
	goto cJ
pn:
	if fz == 4 {
		goto o7
	}
	aH = b + 224
	anI = m.G0
	y = anI - 112
	m.G0 = y
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	l7 = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	l8 = l7 + int64(uint64(h)>>8)&262128
	cc = l8 + 1800
	if guarded && uint64(l8) >= m.MaxMem || !guarded && uint64(l8)|(m.MemSize.Load()-uint64(l8+1808)) >= 1<<48 {
		panic(oob{})
	}
	tm = *(*int64)(unsafe.Add(a, uint64(l8)+1800))
	switch base.I32_wrap_i64(base.I64_extend_i32_u(fz)&3) - 1 {
	case 0:
		goto po
	case 1:
		goto pp
	case 2:
		goto pq
	default:
	}
	if int64(uint64(h)>>12) != tm {
		goto pr
	}
	if !guarded && uint64(cc)|(m.MemSize.Load()-uint64(cc+16)) >= 1<<48 {
		panic(oob{})
	}
	tn = *(*int64)(unsafe.Add(a, uint64(cc)+8))
	if guarded && uint64(tn+h) >= m.MaxMem || !guarded && uint64(tn+h)|(m.MemSize.Load()-uint64(tn+h+1)) >= 1<<48 {
		panic(oob{})
	}
	aeE = int32(*(*uint8)(unsafe.Add(a, uint64(tn+h))))
	Fj = aeE
ps:
	aeF = 0
	if guarded && uint64(y) >= m.MaxMem || !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+26)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(y)+24)) = uint16(aeF)
	*(*int64)(unsafe.Add(a, uint64(y)+16)) = base.I64_extend_i32_u(Fj) & 255
	df = y + 16
br:
	if guarded && uint64(df) >= m.MaxMem || !guarded && uint64(df)|(m.MemSize.Load()-uint64(df+8)) >= 1<<48 {
		panic(oob{})
	}
	anP = *(*int64)(unsafe.Add(a, uint64(df)))
	if guarded && uint64(aH) >= m.MaxMem || !guarded && uint64(aH)|(m.MemSize.Load()-uint64(aH+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aH))) = anP
	if !guarded && uint64(df+8)|(m.MemSize.Load()-uint64(df+8+8)) >= 1<<48 {
		panic(oob{})
	}
	anQ = *(*int64)(unsafe.Add(a, uint64(df+8)))
	if !guarded && uint64(b+232)|(m.MemSize.Load()-uint64(b+232+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+232))) = anQ
aB:
	m.G0 = y + 112
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+234)) >= 1<<48 {
		panic(oob{})
	}
	Fn = int32(*(*uint16)(unsafe.Add(a, uint64(b)+232)))
	if Fn != 0 {
		bM = Fn
		goto g
	}
	anR = *(*int64)(unsafe.Add(a, uint64(b)+224))
	mc = b + 224
	a9 = h + ij
	anS = m.G0
	z = anS - 112
	m.G0 = z
	md = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	me = md + int64(uint64(a9)>>8)&262128
	cd = me + 1800
	if guarded && uint64(me) >= m.MaxMem || !guarded && uint64(me)|(m.MemSize.Load()-uint64(me+1808)) >= 1<<48 {
		panic(oob{})
	}
	to = *(*int64)(unsafe.Add(a, uint64(me)+1800))
	switch base.I32_wrap_i64(base.I64_extend_i32_u(fz)&3) - 1 {
	case 0:
		goto pt
	case 1:
		goto pu
	case 2:
		goto pv
	default:
	}
	if int64(uint64(a9)>>12) != to {
		goto pw
	}
	if !guarded && uint64(cd)|(m.MemSize.Load()-uint64(cd+16)) >= 1<<48 {
		panic(oob{})
	}
	tp = *(*int64)(unsafe.Add(a, uint64(cd)+8))
	if guarded && uint64(tp+a9) >= m.MaxMem || !guarded && uint64(tp+a9)|(m.MemSize.Load()-uint64(tp+a9+1)) >= 1<<48 {
		panic(oob{})
	}
	aeK = int32(*(*uint8)(unsafe.Add(a, uint64(tp+a9))))
	Fp = aeK
px:
	aeL = 0
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+26)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(z)+24)) = uint16(aeL)
	*(*int64)(unsafe.Add(a, uint64(z)+16)) = base.I64_extend_i32_u(Fp) & 255
	dg = z + 16
bs:
	if guarded && uint64(dg) >= m.MaxMem || !guarded && uint64(dg)|(m.MemSize.Load()-uint64(dg+8)) >= 1<<48 {
		panic(oob{})
	}
	anZ = *(*int64)(unsafe.Add(a, uint64(dg)))
	*(*int64)(unsafe.Add(a, uint64(mc))) = anZ
	if !guarded && uint64(dg+8)|(m.MemSize.Load()-uint64(dg+8+8)) >= 1<<48 {
		panic(oob{})
	}
	an0 = *(*int64)(unsafe.Add(a, uint64(dg+8)))
	if !guarded && uint64(b+232)|(m.MemSize.Load()-uint64(b+232+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+232))) = an0
aC:
	m.G0 = z + 112
	Ft = int32(*(*uint16)(unsafe.Add(a, uint64(b)+232)))
	if Ft != 0 {
		bM = Ft
		goto g
	}
	an1 = *(*int64)(unsafe.Add(a, uint64(b)+224))
	aby = anR
	abz = 0
	abA = N
	abB = an1
	goto cd
o2:
	if qM != 0 {
		goto pn
	}
	aG = b + 224
	ann = m.G0
	w = ann - 112
	m.G0 = w
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	lT = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	lU = lT + int64(uint64(h)>>8)&262128
	ca = lU + 1800
	if guarded && uint64(lU) >= m.MaxMem || !guarded && uint64(lU)|(m.MemSize.Load()-uint64(lU+1808)) >= 1<<48 {
		panic(oob{})
	}
	ti = *(*int64)(unsafe.Add(a, uint64(lU)+1800))
	switch base.I32_wrap_i64(base.I64_extend_i32_u(hI)&3) - 1 {
	case 0:
		goto py
	case 1:
		goto pz
	case 2:
		goto pA
	default:
	}
	if int64(uint64(h)>>12) != ti {
		goto pB
	}
	if !guarded && uint64(ca)|(m.MemSize.Load()-uint64(ca+16)) >= 1<<48 {
		panic(oob{})
	}
	tj = *(*int64)(unsafe.Add(a, uint64(ca)+8))
	if guarded && uint64(tj+h) >= m.MaxMem || !guarded && uint64(tj+h)|(m.MemSize.Load()-uint64(tj+h+1)) >= 1<<48 {
		panic(oob{})
	}
	aes = int32(*(*uint8)(unsafe.Add(a, uint64(tj+h))))
	E5 = aes
pC:
	aet = 0
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+26)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(w)+24)) = uint16(aet)
	*(*int64)(unsafe.Add(a, uint64(w)+16)) = base.I64_extend_i32_u(E5) & 255
	dd = w + 16
bt:
	if guarded && uint64(dd) >= m.MaxMem || !guarded && uint64(dd)|(m.MemSize.Load()-uint64(dd+8)) >= 1<<48 {
		panic(oob{})
	}
	anu = *(*int64)(unsafe.Add(a, uint64(dd)))
	if guarded && uint64(aG) >= m.MaxMem || !guarded && uint64(aG)|(m.MemSize.Load()-uint64(aG+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aG))) = anu
	if !guarded && uint64(dd+8)|(m.MemSize.Load()-uint64(dd+8+8)) >= 1<<48 {
		panic(oob{})
	}
	anv = *(*int64)(unsafe.Add(a, uint64(dd+8)))
	if !guarded && uint64(b+232)|(m.MemSize.Load()-uint64(b+232+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+232))) = anv
aD:
	m.G0 = w + 112
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+234)) >= 1<<48 {
		panic(oob{})
	}
	E9 = int32(*(*uint16)(unsafe.Add(a, uint64(b)+232)))
	if E9 != 0 {
		bM = E9
		goto g
	}
	UD = *(*int64)(unsafe.Add(a, uint64(b)+224))
	lY = b + 144
	a8 = h + ij
	anw = m.G0
	x = anw - 112
	m.G0 = x
	lZ = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	l3 = lZ + int64(uint64(a8)>>8)&262128
	cb = l3 + 1800
	if guarded && uint64(l3) >= m.MaxMem || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+1808)) >= 1<<48 {
		panic(oob{})
	}
	tk = *(*int64)(unsafe.Add(a, uint64(l3)+1800))
	switch base.I32_wrap_i64(base.I64_extend_i32_u(hI)&3) - 1 {
	case 0:
		goto pD
	case 1:
		goto pE
	case 2:
		goto pF
	default:
	}
	if int64(uint64(a8)>>12) != tk {
		goto pG
	}
	if !guarded && uint64(cb)|(m.MemSize.Load()-uint64(cb+16)) >= 1<<48 {
		panic(oob{})
	}
	tl = *(*int64)(unsafe.Add(a, uint64(cb)+8))
	if guarded && uint64(tl+a8) >= m.MaxMem || !guarded && uint64(tl+a8)|(m.MemSize.Load()-uint64(tl+a8+1)) >= 1<<48 {
		panic(oob{})
	}
	aey = int32(*(*uint8)(unsafe.Add(a, uint64(tl+a8))))
	Fb = aey
pH:
	aez = 0
	if guarded && uint64(x) >= m.MaxMem || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+26)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(x)+24)) = uint16(aez)
	*(*int64)(unsafe.Add(a, uint64(x)+16)) = base.I64_extend_i32_u(Fb) & 255
	de = x + 16
bu:
	if guarded && uint64(de) >= m.MaxMem || !guarded && uint64(de)|(m.MemSize.Load()-uint64(de+8)) >= 1<<48 {
		panic(oob{})
	}
	anE = *(*int64)(unsafe.Add(a, uint64(de)))
	*(*int64)(unsafe.Add(a, uint64(lY))) = anE
	if !guarded && uint64(de+8)|(m.MemSize.Load()-uint64(de+8+8)) >= 1<<48 {
		panic(oob{})
	}
	anF = *(*int64)(unsafe.Add(a, uint64(de+8)))
	*(*int64)(unsafe.Add(a, uint64(b+152))) = anF
aE:
	m.G0 = x + 112
	Ff = int32(*(*uint16)(unsafe.Add(a, uint64(b)+152)))
	if Ff != 0 {
		bM = Ff
		goto g
	}
	UH = *(*int64)(unsafe.Add(a, uint64(b)+144))
	switch hH - 1 {
	case 0, 2:
		goto pm
	default:
		goto cJ
	}
pA:
	if int64(uint64(h+7)>>12) != ti {
		goto pI
	}
	if !guarded && uint64(ca)|(m.MemSize.Load()-uint64(ca+16)) >= 1<<48 {
		panic(oob{})
	}
	ans = *(*int64)(unsafe.Add(a, uint64(ca)+8))
	lX = ans + h
pJ:
	aew = 0
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+106)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(w)+104)) = uint16(aew)
	if guarded && uint64(lX) >= m.MaxMem || !guarded && uint64(lX)|(m.MemSize.Load()-uint64(lX+8)) >= 1<<48 {
		panic(oob{})
	}
	ant = *(*int64)(unsafe.Add(a, uint64(lX)))
	*(*int64)(unsafe.Add(a, uint64(w)+96)) = ant
	dd = w + 96
	goto bt
pz:
	if int64(uint64(h+3)>>12) != ti {
		goto pK
	}
	if !guarded && uint64(ca)|(m.MemSize.Load()-uint64(ca+16)) >= 1<<48 {
		panic(oob{})
	}
	anq = *(*int64)(unsafe.Add(a, uint64(ca)+8))
	lW = anq + h
pL:
	aev = 0
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(w)+72)) = uint16(aev)
	if guarded && uint64(lW) >= m.MaxMem || !guarded && uint64(lW)|(m.MemSize.Load()-uint64(lW+4)) >= 1<<48 {
		panic(oob{})
	}
	anr = int64(*(*uint32)(unsafe.Add(a, uint64(lW))))
	*(*int64)(unsafe.Add(a, uint64(w)+64)) = anr
	dd = w - -64
	goto bt
py:
	if int64(uint64(h+1)>>12) != ti {
		goto pM
	}
	if !guarded && uint64(ca)|(m.MemSize.Load()-uint64(ca+16)) >= 1<<48 {
		panic(oob{})
	}
	ano = *(*int64)(unsafe.Add(a, uint64(ca)+8))
	lV = ano + h
pN:
	aeu = 0
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+50)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(w)+48)) = uint16(aeu)
	if guarded && uint64(lV) >= m.MaxMem || !guarded && uint64(lV)|(m.MemSize.Load()-uint64(lV+2)) >= 1<<48 {
		panic(oob{})
	}
	anp = int64(*(*uint16)(unsafe.Add(a, uint64(lV))))
	*(*int64)(unsafe.Add(a, uint64(w)+40)) = anp
	dd = w + 40
	goto bt
pB:
	m.StepsLeft = d - 1
	Fn16493(m, w+12, lT, h)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+14)) >= 1<<48 {
		panic(oob{})
	}
	E4 = int32(*(*uint16)(unsafe.Add(a, uint64(w)+12)))
	if E4 != 0 {
		if guarded && uint64(aG) >= m.MaxMem || !guarded && uint64(aG)|(m.MemSize.Load()-uint64(aG+10)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint16)(unsafe.Add(a, uint64(aG)+8)) = uint16(E4)
		goto aD
	}
	if !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+15)) >= 1<<48 {
		panic(oob{})
	}
	aer = int32(*(*uint8)(unsafe.Add(a, uint64(w)+14)))
	E5 = aer
	goto pC
pM:
	UA = w + 36
	m.StepsLeft = d - 1
	Fn16492(m, UA, lT, h)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+40)) >= 1<<48 {
		panic(oob{})
	}
	E6 = int32(*(*uint16)(unsafe.Add(a, uint64(w)+38)))
	if E6 == 0 {
		lV = UA
		goto pN
	}
	if guarded && uint64(aG) >= m.MaxMem || !guarded && uint64(aG)|(m.MemSize.Load()-uint64(aG+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(aG)+8)) = uint16(E6)
	goto aD
pK:
	UB = w + 56
	m.StepsLeft = d - 1
	Fn16491(m, UB, lT, h)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+62)) >= 1<<48 {
		panic(oob{})
	}
	E7 = int32(*(*uint16)(unsafe.Add(a, uint64(w)+60)))
	if E7 == 0 {
		lW = UB
		goto pL
	}
	if guarded && uint64(aG) >= m.MaxMem || !guarded && uint64(aG)|(m.MemSize.Load()-uint64(aG+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(aG)+8)) = uint16(E7)
	goto aD
pI:
	UC = w + 80
	m.StepsLeft = d - 1
	Fn16490(m, UC, lT, h)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+90)) >= 1<<48 {
		panic(oob{})
	}
	E8 = int32(*(*uint16)(unsafe.Add(a, uint64(w)+88)))
	if E8 == 0 {
		lX = UC
		goto pJ
	}
	if guarded && uint64(aG) >= m.MaxMem || !guarded && uint64(aG)|(m.MemSize.Load()-uint64(aG+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(aG)+8)) = uint16(E8)
	goto aD
pF:
	if int64(uint64(a8+7)>>12) != tk {
		goto pO
	}
	if !guarded && uint64(cb)|(m.MemSize.Load()-uint64(cb+16)) >= 1<<48 {
		panic(oob{})
	}
	anC = *(*int64)(unsafe.Add(a, uint64(cb)+8))
	l6 = anC + a8
pP:
	aeC = 0
	if guarded && uint64(x) >= m.MaxMem || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+106)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(x)+104)) = uint16(aeC)
	if guarded && uint64(l6) >= m.MaxMem || !guarded && uint64(l6)|(m.MemSize.Load()-uint64(l6+8)) >= 1<<48 {
		panic(oob{})
	}
	anD = *(*int64)(unsafe.Add(a, uint64(l6)))
	*(*int64)(unsafe.Add(a, uint64(x)+96)) = anD
	de = x + 96
	goto bu
pE:
	if int64(uint64(a8+3)>>12) != tk {
		goto pQ
	}
	if !guarded && uint64(cb)|(m.MemSize.Load()-uint64(cb+16)) >= 1<<48 {
		panic(oob{})
	}
	anA = *(*int64)(unsafe.Add(a, uint64(cb)+8))
	l5 = anA + a8
pR:
	aeB = 0
	if guarded && uint64(x) >= m.MaxMem || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(x)+72)) = uint16(aeB)
	if guarded && uint64(l5) >= m.MaxMem || !guarded && uint64(l5)|(m.MemSize.Load()-uint64(l5+4)) >= 1<<48 {
		panic(oob{})
	}
	anB = int64(*(*uint32)(unsafe.Add(a, uint64(l5))))
	*(*int64)(unsafe.Add(a, uint64(x)+64)) = anB
	de = x - -64
	goto bu
pD:
	if int64(uint64(a8+1)>>12) != tk {
		goto pS
	}
	if !guarded && uint64(cb)|(m.MemSize.Load()-uint64(cb+16)) >= 1<<48 {
		panic(oob{})
	}
	anx = *(*int64)(unsafe.Add(a, uint64(cb)+8))
	l4 = anx + a8
pT:
	aeA = 0
	if guarded && uint64(x) >= m.MaxMem || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+50)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(x)+48)) = uint16(aeA)
	if guarded && uint64(l4) >= m.MaxMem || !guarded && uint64(l4)|(m.MemSize.Load()-uint64(l4+2)) >= 1<<48 {
		panic(oob{})
	}
	anz = int64(*(*uint16)(unsafe.Add(a, uint64(l4))))
	*(*int64)(unsafe.Add(a, uint64(x)+40)) = anz
	de = x + 40
	goto bu
pG:
	m.StepsLeft = d - 1
	Fn16493(m, x+12, lZ, a8)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(x) >= m.MaxMem || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+14)) >= 1<<48 {
		panic(oob{})
	}
	Fa = int32(*(*uint16)(unsafe.Add(a, uint64(x)+12)))
	if Fa != 0 {
		*(*uint16)(unsafe.Add(a, uint64(lY)+8)) = uint16(Fa)
		goto aE
	}
	if !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+15)) >= 1<<48 {
		panic(oob{})
	}
	aex = int32(*(*uint8)(unsafe.Add(a, uint64(x)+14)))
	Fb = aex
	goto pH
pS:
	UE = x + 36
	m.StepsLeft = d - 1
	Fn16492(m, UE, lZ, a8)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(x) >= m.MaxMem || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+40)) >= 1<<48 {
		panic(oob{})
	}
	Fc = int32(*(*uint16)(unsafe.Add(a, uint64(x)+38)))
	if Fc == 0 {
		l4 = UE
		goto pT
	}
	*(*uint16)(unsafe.Add(a, uint64(lY)+8)) = uint16(Fc)
	goto aE
pQ:
	UF = x + 56
	m.StepsLeft = d - 1
	Fn16491(m, UF, lZ, a8)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(x) >= m.MaxMem || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+62)) >= 1<<48 {
		panic(oob{})
	}
	Fd = int32(*(*uint16)(unsafe.Add(a, uint64(x)+60)))
	if Fd == 0 {
		l5 = UF
		goto pR
	}
	*(*uint16)(unsafe.Add(a, uint64(lY)+8)) = uint16(Fd)
	goto aE
pO:
	UG = x + 80
	m.StepsLeft = d - 1
	Fn16490(m, UG, lZ, a8)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(x) >= m.MaxMem || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+90)) >= 1<<48 {
		panic(oob{})
	}
	Fe = int32(*(*uint16)(unsafe.Add(a, uint64(x)+88)))
	if Fe == 0 {
		l6 = UG
		goto pP
	}
	*(*uint16)(unsafe.Add(a, uint64(lY)+8)) = uint16(Fe)
	goto aE
o3:
	m.StepsLeft = d - 1
	Fn16485(m, b+144, z1, h, 1)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+154)) >= 1<<48 {
		panic(oob{})
	}
	Fg = int32(*(*uint16)(unsafe.Add(a, uint64(b)+152)))
	if Fg != 0 {
		bM = Fg
		goto g
	}
	goto o4
pq:
	if int64(uint64(h+7)>>12) != tm {
		goto pU
	}
	if !guarded && uint64(cc)|(m.MemSize.Load()-uint64(cc+16)) >= 1<<48 {
		panic(oob{})
	}
	anN = *(*int64)(unsafe.Add(a, uint64(cc)+8))
	mb = anN + h
pV:
	aeI = 0
	if guarded && uint64(y) >= m.MaxMem || !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+106)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(y)+104)) = uint16(aeI)
	if guarded && uint64(mb) >= m.MaxMem || !guarded && uint64(mb)|(m.MemSize.Load()-uint64(mb+8)) >= 1<<48 {
		panic(oob{})
	}
	anO = *(*int64)(unsafe.Add(a, uint64(mb)))
	*(*int64)(unsafe.Add(a, uint64(y)+96)) = anO
	df = y + 96
	goto br
pp:
	if int64(uint64(h+3)>>12) != tm {
		goto pW
	}
	if !guarded && uint64(cc)|(m.MemSize.Load()-uint64(cc+16)) >= 1<<48 {
		panic(oob{})
	}
	anL = *(*int64)(unsafe.Add(a, uint64(cc)+8))
	ma = anL + h
pX:
	aeH = 0
	if guarded && uint64(y) >= m.MaxMem || !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(y)+72)) = uint16(aeH)
	if guarded && uint64(ma) >= m.MaxMem || !guarded && uint64(ma)|(m.MemSize.Load()-uint64(ma+4)) >= 1<<48 {
		panic(oob{})
	}
	anM = int64(*(*uint32)(unsafe.Add(a, uint64(ma))))
	*(*int64)(unsafe.Add(a, uint64(y)+64)) = anM
	df = y - -64
	goto br
po:
	if int64(uint64(h+1)>>12) != tm {
		goto pY
	}
	if !guarded && uint64(cc)|(m.MemSize.Load()-uint64(cc+16)) >= 1<<48 {
		panic(oob{})
	}
	anJ = *(*int64)(unsafe.Add(a, uint64(cc)+8))
	l9 = anJ + h
pZ:
	aeG = 0
	if guarded && uint64(y) >= m.MaxMem || !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+50)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(y)+48)) = uint16(aeG)
	if guarded && uint64(l9) >= m.MaxMem || !guarded && uint64(l9)|(m.MemSize.Load()-uint64(l9+2)) >= 1<<48 {
		panic(oob{})
	}
	anK = int64(*(*uint16)(unsafe.Add(a, uint64(l9))))
	*(*int64)(unsafe.Add(a, uint64(y)+40)) = anK
	df = y + 40
	goto br
pr:
	m.StepsLeft = d - 1
	Fn16493(m, y+12, l7, h)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(y) >= m.MaxMem || !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+14)) >= 1<<48 {
		panic(oob{})
	}
	Fi = int32(*(*uint16)(unsafe.Add(a, uint64(y)+12)))
	if Fi != 0 {
		if guarded && uint64(aH) >= m.MaxMem || !guarded && uint64(aH)|(m.MemSize.Load()-uint64(aH+10)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint16)(unsafe.Add(a, uint64(aH)+8)) = uint16(Fi)
		goto aB
	}
	if !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+15)) >= 1<<48 {
		panic(oob{})
	}
	aeD = int32(*(*uint8)(unsafe.Add(a, uint64(y)+14)))
	Fj = aeD
	goto ps
pY:
	UI = y + 36
	m.StepsLeft = d - 1
	Fn16492(m, UI, l7, h)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(y) >= m.MaxMem || !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+40)) >= 1<<48 {
		panic(oob{})
	}
	Fk = int32(*(*uint16)(unsafe.Add(a, uint64(y)+38)))
	if Fk == 0 {
		l9 = UI
		goto pZ
	}
	if guarded && uint64(aH) >= m.MaxMem || !guarded && uint64(aH)|(m.MemSize.Load()-uint64(aH+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(aH)+8)) = uint16(Fk)
	goto aB
pW:
	UJ = y + 56
	m.StepsLeft = d - 1
	Fn16491(m, UJ, l7, h)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(y) >= m.MaxMem || !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+62)) >= 1<<48 {
		panic(oob{})
	}
	Fl = int32(*(*uint16)(unsafe.Add(a, uint64(y)+60)))
	if Fl == 0 {
		ma = UJ
		goto pX
	}
	if guarded && uint64(aH) >= m.MaxMem || !guarded && uint64(aH)|(m.MemSize.Load()-uint64(aH+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(aH)+8)) = uint16(Fl)
	goto aB
pU:
	UK = y + 80
	m.StepsLeft = d - 1
	Fn16490(m, UK, l7, h)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(y) >= m.MaxMem || !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+90)) >= 1<<48 {
		panic(oob{})
	}
	Fm = int32(*(*uint16)(unsafe.Add(a, uint64(y)+88)))
	if Fm == 0 {
		mb = UK
		goto pV
	}
	if guarded && uint64(aH) >= m.MaxMem || !guarded && uint64(aH)|(m.MemSize.Load()-uint64(aH+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(aH)+8)) = uint16(Fm)
	goto aB
pv:
	if int64(uint64(a9+7)>>12) != to {
		goto p0
	}
	if !guarded && uint64(cd)|(m.MemSize.Load()-uint64(cd+16)) >= 1<<48 {
		panic(oob{})
	}
	anX = *(*int64)(unsafe.Add(a, uint64(cd)+8))
	mh = anX + a9
p1:
	aeO = 0
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+106)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(z)+104)) = uint16(aeO)
	if guarded && uint64(mh) >= m.MaxMem || !guarded && uint64(mh)|(m.MemSize.Load()-uint64(mh+8)) >= 1<<48 {
		panic(oob{})
	}
	anY = *(*int64)(unsafe.Add(a, uint64(mh)))
	*(*int64)(unsafe.Add(a, uint64(z)+96)) = anY
	dg = z + 96
	goto bs
pu:
	if int64(uint64(a9+3)>>12) != to {
		goto p2
	}
	if !guarded && uint64(cd)|(m.MemSize.Load()-uint64(cd+16)) >= 1<<48 {
		panic(oob{})
	}
	anV = *(*int64)(unsafe.Add(a, uint64(cd)+8))
	mg = anV + a9
p3:
	aeN = 0
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(z)+72)) = uint16(aeN)
	if guarded && uint64(mg) >= m.MaxMem || !guarded && uint64(mg)|(m.MemSize.Load()-uint64(mg+4)) >= 1<<48 {
		panic(oob{})
	}
	anW = int64(*(*uint32)(unsafe.Add(a, uint64(mg))))
	*(*int64)(unsafe.Add(a, uint64(z)+64)) = anW
	dg = z - -64
	goto bs
pt:
	if int64(uint64(a9+1)>>12) != to {
		goto p4
	}
	if !guarded && uint64(cd)|(m.MemSize.Load()-uint64(cd+16)) >= 1<<48 {
		panic(oob{})
	}
	anT = *(*int64)(unsafe.Add(a, uint64(cd)+8))
	mf = anT + a9
p5:
	aeM = 0
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+50)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(z)+48)) = uint16(aeM)
	if guarded && uint64(mf) >= m.MaxMem || !guarded && uint64(mf)|(m.MemSize.Load()-uint64(mf+2)) >= 1<<48 {
		panic(oob{})
	}
	anU = int64(*(*uint16)(unsafe.Add(a, uint64(mf))))
	*(*int64)(unsafe.Add(a, uint64(z)+40)) = anU
	dg = z + 40
	goto bs
pw:
	m.StepsLeft = d - 1
	Fn16493(m, z+12, md, a9)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+14)) >= 1<<48 {
		panic(oob{})
	}
	Fo = int32(*(*uint16)(unsafe.Add(a, uint64(z)+12)))
	if Fo != 0 {
		*(*uint16)(unsafe.Add(a, uint64(mc)+8)) = uint16(Fo)
		goto aC
	}
	if !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+15)) >= 1<<48 {
		panic(oob{})
	}
	aeJ = int32(*(*uint8)(unsafe.Add(a, uint64(z)+14)))
	Fp = aeJ
	goto px
p4:
	UL = z + 36
	m.StepsLeft = d - 1
	Fn16492(m, UL, md, a9)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+40)) >= 1<<48 {
		panic(oob{})
	}
	Fq = int32(*(*uint16)(unsafe.Add(a, uint64(z)+38)))
	if Fq == 0 {
		mf = UL
		goto p5
	}
	*(*uint16)(unsafe.Add(a, uint64(mc)+8)) = uint16(Fq)
	goto aC
p2:
	UM = z + 56
	m.StepsLeft = d - 1
	Fn16491(m, UM, md, a9)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+62)) >= 1<<48 {
		panic(oob{})
	}
	Fr = int32(*(*uint16)(unsafe.Add(a, uint64(z)+60)))
	if Fr == 0 {
		mg = UM
		goto p3
	}
	*(*uint16)(unsafe.Add(a, uint64(mc)+8)) = uint16(Fr)
	goto aC
p0:
	UN = z + 80
	m.StepsLeft = d - 1
	Fn16490(m, UN, md, a9)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+90)) >= 1<<48 {
		panic(oob{})
	}
	Fs = int32(*(*uint16)(unsafe.Add(a, uint64(z)+88)))
	if Fs == 0 {
		mh = UN
		goto p1
	}
	*(*uint16)(unsafe.Add(a, uint64(mc)+8)) = uint16(Fs)
	goto aC
pc:
	UO = 16
	UP = l1 + UO
	mi = *(*int64)(unsafe.Add(a, uint64(UP)))
	if !guarded && uint64(fY)|(m.MemSize.Load()-uint64(fY+304)) >= 1<<48 {
		panic(oob{})
	}
	UQ = *(*int64)(unsafe.Add(a, uint64(fY)+296))
	an3 = m.G0
	ce = an3 - UO
	m.G0 = ce
	ik = mi + 263944
	eF = ik + int64(uint64(h)>>8)&262128
	if guarded && uint64(eF) >= m.MaxMem || !guarded && uint64(eF)|(m.MemSize.Load()-uint64(eF+8)) >= 1<<48 {
		panic(oob{})
	}
	an4 = *(*int64)(unsafe.Add(a, uint64(eF)))
	if an4&9223372036854775807 != int64(uint64(h)>>12) {
		goto p6
	}
p7:
	eG = h + 15
	if uint64(eG^h) < 4096 {
		goto cK
	}
	if guarded && uint64(ik+int64(uint64(eG)>>8)&262128) >= m.MaxMem || !guarded && uint64(ik+int64(uint64(eG)>>8)&262128)|(m.MemSize.Load()-uint64(ik+int64(uint64(eG)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	an5 = *(*int64)(unsafe.Add(a, uint64(ik+int64(uint64(eG)>>8)&262128)))
	if an5&9223372036854775807 == int64(uint64(eG)>>12) {
		goto cK
	}
	m.StepsLeft = d - 1
	Fn16485(m, ce, mi, eG, 1)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(ce) >= m.MaxMem || !guarded && uint64(ce)|(m.MemSize.Load()-uint64(ce+10)) >= 1<<48 {
		panic(oob{})
	}
	Fv = int32(*(*uint16)(unsafe.Add(a, uint64(ce)+8)))
	if Fv != 0 {
		hJ = Fv
		goto aF
	}
cK:
	an6 = *(*int64)(unsafe.Add(a, uint64(eF)))
	if an6 == int64(uint64(h+7)>>12) {
		goto p8
	}
	m.StepsLeft = d - 1
	Fw = Fn16486(m, mi, h, fZ)
	a = m.M
	d = m.StepsLeft
	if Fw&65535 != 0 {
		hJ = Fw
		goto aF
	}
p9:
	UR = 8
	il = h + UR
	f0 = ik + int64(uint64(il)>>(uint(UR)%64))&262128
	if guarded && uint64(f0) >= m.MaxMem || !guarded && uint64(f0)|(m.MemSize.Load()-uint64(f0+8)) >= 1<<48 {
		panic(oob{})
	}
	an7 = *(*int64)(unsafe.Add(a, uint64(f0)))
	if an7 == int64(uint64(eG)>>12) {
		goto qa
	}
	m.StepsLeft = d - 1
	Fx = Fn16486(m, mi, il, UQ)
	a = m.M
	d = m.StepsLeft
	if Fx&65535 != 0 {
		hJ = Fx
		goto aF
	}
qb:
	hJ = 0
aF:
	m.G0 = ce + 16
	if hJ&65535 != 0 {
		bM = hJ
		goto g
	}
	mj = *(*int64)(unsafe.Add(a, uint64(UP)))
	cf = h + ij
	an8 = *(*int64)(unsafe.Add(a, uint64(l1)))
	f1 = an8 + base.I64_extend_i32_u(a3)<<4
	if guarded && uint64(f1) >= m.MaxMem || !guarded && uint64(f1)|(m.MemSize.Load()-uint64(f1+296)) >= 1<<48 {
		panic(oob{})
	}
	US = *(*int64)(unsafe.Add(a, uint64(f1)+288))
	if !guarded && uint64(f1)|(m.MemSize.Load()-uint64(f1+304)) >= 1<<48 {
		panic(oob{})
	}
	UT = *(*int64)(unsafe.Add(a, uint64(f1)+296))
	an9 = m.G0
	cg = an9 - 16
	m.G0 = cg
	im = mj + 263944
	eH = im + int64(uint64(cf)>>8)&262128
	if guarded && uint64(eH) >= m.MaxMem || !guarded && uint64(eH)|(m.MemSize.Load()-uint64(eH+8)) >= 1<<48 {
		panic(oob{})
	}
	aoa = *(*int64)(unsafe.Add(a, uint64(eH)))
	if aoa&9223372036854775807 != int64(uint64(cf)>>12) {
		goto qc
	}
qd:
	eI = cf + 15
	if uint64(eI^cf) < 4096 {
		goto cL
	}
	if guarded && uint64(im+int64(uint64(eI)>>8)&262128) >= m.MaxMem || !guarded && uint64(im+int64(uint64(eI)>>8)&262128)|(m.MemSize.Load()-uint64(im+int64(uint64(eI)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	aob = *(*int64)(unsafe.Add(a, uint64(im+int64(uint64(eI)>>8)&262128)))
	if aob&9223372036854775807 == int64(uint64(eI)>>12) {
		goto cL
	}
	m.StepsLeft = d - 1
	Fn16485(m, cg, mj, eI, 1)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(cg) >= m.MaxMem || !guarded && uint64(cg)|(m.MemSize.Load()-uint64(cg+10)) >= 1<<48 {
		panic(oob{})
	}
	Fz = int32(*(*uint16)(unsafe.Add(a, uint64(cg)+8)))
	if Fz != 0 {
		jl = Fz
		goto aG
	}
cL:
	aoc = *(*int64)(unsafe.Add(a, uint64(eH)))
	if aoc == int64(uint64(cf+7)>>12) {
		goto qe
	}
	m.StepsLeft = d - 1
	FA = Fn16486(m, mj, cf, US)
	a = m.M
	d = m.StepsLeft
	if FA&65535 != 0 {
		jl = FA
		goto aG
	}
qf:
	UU = 8
	in = cf + UU
	f2 = im + int64(uint64(in)>>(uint(UU)%64))&262128
	if guarded && uint64(f2) >= m.MaxMem || !guarded && uint64(f2)|(m.MemSize.Load()-uint64(f2+8)) >= 1<<48 {
		panic(oob{})
	}
	aod = *(*int64)(unsafe.Add(a, uint64(f2)))
	if aod == int64(uint64(eI)>>12) {
		goto qg
	}
	m.StepsLeft = d - 1
	FB = Fn16486(m, mj, in, UT)
	a = m.M
	d = m.StepsLeft
	if FB&65535 != 0 {
		jl = FB
		goto aG
	}
qh:
	jl = 0
aG:
	m.G0 = cg + 16
	wX = jl
	goto pl
p6:
	m.StepsLeft = d - 1
	Fn16485(m, ce, mi, h, 1)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(ce) >= m.MaxMem || !guarded && uint64(ce)|(m.MemSize.Load()-uint64(ce+10)) >= 1<<48 {
		panic(oob{})
	}
	Fu = int32(*(*uint16)(unsafe.Add(a, uint64(ce)+8)))
	if Fu != 0 {
		hJ = Fu
		goto aF
	}
	goto p7
p8:
	if !guarded && uint64(eF)|(m.MemSize.Load()-uint64(eF+16)) >= 1<<48 {
		panic(oob{})
	}
	tr = *(*int64)(unsafe.Add(a, uint64(eF)+8))
	if guarded && uint64(tr+h) >= m.MaxMem || !guarded && uint64(tr+h)|(m.MemSize.Load()-uint64(tr+h+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(tr+h))) = fZ
	goto p9
qa:
	if !guarded && uint64(f0)|(m.MemSize.Load()-uint64(f0+16)) >= 1<<48 {
		panic(oob{})
	}
	ts = *(*int64)(unsafe.Add(a, uint64(f0)+8))
	if guarded && uint64(ts+il) >= m.MaxMem || !guarded && uint64(ts+il)|(m.MemSize.Load()-uint64(ts+il+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ts+il))) = UQ
	goto qb
qc:
	m.StepsLeft = d - 1
	Fn16485(m, cg, mj, cf, 1)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(cg) >= m.MaxMem || !guarded && uint64(cg)|(m.MemSize.Load()-uint64(cg+10)) >= 1<<48 {
		panic(oob{})
	}
	Fy = int32(*(*uint16)(unsafe.Add(a, uint64(cg)+8)))
	if Fy != 0 {
		jl = Fy
		goto aG
	}
	goto qd
qe:
	if !guarded && uint64(eH)|(m.MemSize.Load()-uint64(eH+16)) >= 1<<48 {
		panic(oob{})
	}
	tt = *(*int64)(unsafe.Add(a, uint64(eH)+8))
	if guarded && uint64(tt+cf) >= m.MaxMem || !guarded && uint64(tt+cf)|(m.MemSize.Load()-uint64(tt+cf+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(tt+cf))) = US
	goto qf
qg:
	if !guarded && uint64(f2)|(m.MemSize.Load()-uint64(f2+16)) >= 1<<48 {
		panic(oob{})
	}
	tu = *(*int64)(unsafe.Add(a, uint64(f2)+8))
	if guarded && uint64(tu+in) >= m.MaxMem || !guarded && uint64(tu+in)|(m.MemSize.Load()-uint64(tu+in+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(tu+in))) = UT
	goto qh
pg:
	if !guarded && uint64(f3+263944)|(m.MemSize.Load()-uint64(f3+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	ty = *(*int64)(unsafe.Add(a, uint64(f3+263944)+8))
	if guarded && uint64(ty+h) >= m.MaxMem || !guarded && uint64(ty+h)|(m.MemSize.Load()-uint64(ty+h+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ty+h))) = uint8(FC)
	dt = 0
	goto B
qi:
	if !guarded && uint64(f4+263944)|(m.MemSize.Load()-uint64(f4+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	tx = *(*int64)(unsafe.Add(a, uint64(f4+263944)+8))
	if guarded && uint64(tx+h) >= m.MaxMem || !guarded && uint64(tx+h)|(m.MemSize.Load()-uint64(tx+h+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(tx+h))) = uint16(FE)
	dt = 0
	goto B
qj:
	if !guarded && uint64(f5+263944)|(m.MemSize.Load()-uint64(f5+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	tw = *(*int64)(unsafe.Add(a, uint64(f5+263944)+8))
	if guarded && uint64(tw+h) >= m.MaxMem || !guarded && uint64(tw+h)|(m.MemSize.Load()-uint64(tw+h+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(tw+h))) = FG
	dt = 0
	goto B
cM:
	dt = 0
	goto B
qk:
	if !guarded && uint64(f6+263944)|(m.MemSize.Load()-uint64(f6+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	tv = *(*int64)(unsafe.Add(a, uint64(f6+263944)+8))
	if guarded && uint64(tv+h) >= m.MaxMem || !guarded && uint64(tv+h)|(m.MemSize.Load()-uint64(tv+h+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(tv+h))) = fZ
	goto cM
az:
	dt = qN
	goto B
pf:
	UY = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	f6 = UY + int64(uint64(h)>>8)&262128
	if guarded && uint64(f6) >= m.MaxMem || !guarded && uint64(f6)|(m.MemSize.Load()-uint64(f6+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	aoh = *(*int64)(unsafe.Add(a, uint64(f6)+uint64(_consts[33])))
	if aoh == int64(uint64(h+7)>>12) {
		goto qk
	}
	m.StepsLeft = d - 1
	FI = Fn16486(m, UY, h, fZ)
	a = m.M
	d = m.StepsLeft
	if FI&65535 == 0 {
		goto cM
	}
	qN = FI
	goto az
pe:
	FG = base.I32_wrap_i64(fZ)
	UX = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	f5 = UX + int64(uint64(h)>>8)&262128
	if guarded && uint64(f5) >= m.MaxMem || !guarded && uint64(f5)|(m.MemSize.Load()-uint64(f5+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	aog = *(*int64)(unsafe.Add(a, uint64(f5)+uint64(_consts[33])))
	if aog == int64(uint64(h+3)>>12) {
		goto qj
	}
	m.StepsLeft = d - 1
	FH = Fn16487(m, UX, h, FG)
	a = m.M
	d = m.StepsLeft
	if FH&65535 != 0 {
		qN = FH
		goto az
	}
	dt = 0
	goto B
pd:
	FE = base.I32_wrap_i64(fZ)
	UW = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	f4 = UW + int64(uint64(h)>>8)&262128
	if guarded && uint64(f4) >= m.MaxMem || !guarded && uint64(f4)|(m.MemSize.Load()-uint64(f4+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	aof = *(*int64)(unsafe.Add(a, uint64(f4)+uint64(_consts[33])))
	if aof == int64(uint64(h+1)>>12) {
		goto qi
	}
	m.StepsLeft = d - 1
	FF = Fn16488(m, UW, h, FE)
	a = m.M
	d = m.StepsLeft
	if FF&65535 != 0 {
		qN = FF
		goto az
	}
	dt = 0
	goto B
pk:
	if !guarded && uint64(f7+263944)|(m.MemSize.Load()-uint64(f7+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	tD = *(*int64)(unsafe.Add(a, uint64(f7+263944)+8))
	if guarded && uint64(tD+V) >= m.MaxMem || !guarded && uint64(tD+V)|(m.MemSize.Load()-uint64(tD+V+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(tD+V))) = uint8(FJ)
	ei = 0
	goto C
ql:
	if !guarded && uint64(f8+263944)|(m.MemSize.Load()-uint64(f8+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	tC = *(*int64)(unsafe.Add(a, uint64(f8+263944)+8))
	if guarded && uint64(tC+V) >= m.MaxMem || !guarded && uint64(tC+V)|(m.MemSize.Load()-uint64(tC+V+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(tC+V))) = uint16(FL)
	ei = 0
	goto C
qm:
	if !guarded && uint64(f9+263944)|(m.MemSize.Load()-uint64(f9+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	tB = *(*int64)(unsafe.Add(a, uint64(f9+263944)+8))
	if guarded && uint64(tB+V) >= m.MaxMem || !guarded && uint64(tB+V)|(m.MemSize.Load()-uint64(tB+V+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(tB+V))) = FN
	ei = 0
	goto C
cN:
	ei = 0
	goto C
qn:
	if !guarded && uint64(ga+263944)|(m.MemSize.Load()-uint64(ga+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	tA = *(*int64)(unsafe.Add(a, uint64(ga+263944)+8))
	if guarded && uint64(tA+V) >= m.MaxMem || !guarded && uint64(tA+V)|(m.MemSize.Load()-uint64(tA+V+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(tA+V))) = mk
	goto cN
aA:
	ei = qO
	goto C
pj:
	U2 = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	ga = U2 + int64(uint64(V)>>8)&262128
	if guarded && uint64(ga) >= m.MaxMem || !guarded && uint64(ga)|(m.MemSize.Load()-uint64(ga+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	aol = *(*int64)(unsafe.Add(a, uint64(ga)+uint64(_consts[33])))
	if aol == int64(uint64(V+7)>>12) {
		goto qn
	}
	m.StepsLeft = d - 1
	FP = Fn16486(m, U2, V, mk)
	a = m.M
	d = m.StepsLeft
	if FP&65535 == 0 {
		goto cN
	}
	qO = FP
	goto aA
pi:
	FN = base.I32_wrap_i64(mk)
	U1 = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	f9 = U1 + int64(uint64(V)>>8)&262128
	if guarded && uint64(f9) >= m.MaxMem || !guarded && uint64(f9)|(m.MemSize.Load()-uint64(f9+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	aok = *(*int64)(unsafe.Add(a, uint64(f9)+uint64(_consts[33])))
	if aok == int64(uint64(V+3)>>12) {
		goto qm
	}
	m.StepsLeft = d - 1
	FO = Fn16487(m, U1, V, FN)
	a = m.M
	d = m.StepsLeft
	if FO&65535 != 0 {
		qO = FO
		goto aA
	}
	ei = 0
	goto C
ph:
	FL = base.I32_wrap_i64(mk)
	U0 = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	f8 = U0 + int64(uint64(V)>>8)&262128
	if guarded && uint64(f8) >= m.MaxMem || !guarded && uint64(f8)|(m.MemSize.Load()-uint64(f8+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	aoj = *(*int64)(unsafe.Add(a, uint64(f8)+uint64(_consts[33])))
	if aoj == int64(uint64(V+1)>>12) {
		goto ql
	}
	m.StepsLeft = d - 1
	FM = Fn16488(m, U0, V, FL)
	a = m.M
	d = m.StepsLeft
	if FM&65535 != 0 {
		qO = FM
		goto aA
	}
	ei = 0
	goto C
o8:
	m.StepsLeft = d - 1
	Fn16490(m, bN, z2, h)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(bN) >= m.MaxMem || !guarded && uint64(bN)|(m.MemSize.Load()-uint64(bN+10)) >= 1<<48 {
		panic(oob{})
	}
	FQ = int32(*(*uint16)(unsafe.Add(a, uint64(bN)+8)))
	if FQ == 0 {
		ml = bN
		goto o9
	}
	if guarded && uint64(ba) >= m.MaxMem || !guarded && uint64(ba)|(m.MemSize.Load()-uint64(ba+18)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(ba)+16)) = uint16(FQ)
	goto cI
pa:
	U5 = bN + 16
	m.StepsLeft = d - 1
	Fn16490(m, U5, z2, z3)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(bN) >= m.MaxMem || !guarded && uint64(bN)|(m.MemSize.Load()-uint64(bN+26)) >= 1<<48 {
		panic(oob{})
	}
	FR = int32(*(*uint16)(unsafe.Add(a, uint64(bN)+24)))
	if FR == 0 {
		mm = U5
		goto pb
	}
	if guarded && uint64(ba) >= m.MaxMem || !guarded && uint64(ba)|(m.MemSize.Load()-uint64(ba+18)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(ba)+16)) = uint16(FR)
	goto cI
qo:
	mt = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(mt) >= m.MaxMem || !guarded && uint64(mt)|(m.MemSize.Load()-uint64(mt+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(mt)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(mt)+8)) = 3
	aeW = 2
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+97)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+96)) = uint8(aeW)
	goto n
lT:
	if c&1056960512 == 952090624 {
		goto qp
	}
	if c&100663296 == 0 {
		goto qq
	}
qr:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	mr = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(mr) >= m.MaxMem || !guarded && uint64(mr)|(m.MemSize.Load()-uint64(mr+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(mr)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(mr)+8)) = 3
	aeU = 2
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+97)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+96)) = uint8(aeU)
	goto n
qp:
	if guarded && uint64(e+base.I64_extend_i32_u(int32(uint32(c)>>5)&31)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(int32(uint32(c)>>5)&31)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(int32(uint32(c)>>5)&31)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	bb = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(int32(uint32(c)>>5)&31)<<3)))
	U6 = -1
	FT = int32(uint32(c) >> 30)
	if bb&(U6<<(uint(base.I64_extend_i32_u(FT))%64)^U6) != 0 {
		goto qs
	}
	aI = b + 144
	aou = m.G0
	s = aou - 128
	m.G0 = s
	tG = int64(uint64(bb) >> 12)
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	mo = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	mp = mo + int64(uint64(bb)>>8)&262128
	ch = mp + 1800
	if guarded && uint64(mp) >= m.MaxMem || !guarded && uint64(mp)|(m.MemSize.Load()-uint64(mp+1808)) >= 1<<48 {
		panic(oob{})
	}
	tH = *(*int64)(unsafe.Add(a, uint64(mp)+1800))
	switch base.I32_wrap_i64(base.I64_extend_i32_u(FT)&3) - 1 {
	case 0:
		goto qt
	case 1:
		goto qu
	case 2:
		goto qv
	default:
	}
	if tH != tG {
		goto qw
	}
	if !guarded && uint64(ch)|(m.MemSize.Load()-uint64(ch+16)) >= 1<<48 {
		panic(oob{})
	}
	aow = *(*int64)(unsafe.Add(a, uint64(ch)+8))
	U7 = aow + bb
qx:
	aox = base.AtomicLoad64_8u_m64(m, U7, int64(0))
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(s)+16)) = aox
	aeQ = 0
	if !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+26)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(s)+24)) = uint16(aeQ)
	dh = s + 16
bv:
	if guarded && uint64(dh) >= m.MaxMem || !guarded && uint64(dh)|(m.MemSize.Load()-uint64(dh+8)) >= 1<<48 {
		panic(oob{})
	}
	aoH = *(*int64)(unsafe.Add(a, uint64(dh)))
	if guarded && uint64(aI) >= m.MaxMem || !guarded && uint64(aI)|(m.MemSize.Load()-uint64(aI+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aI))) = aoH
	if !guarded && uint64(dh+8)|(m.MemSize.Load()-uint64(dh+8+8)) >= 1<<48 {
		panic(oob{})
	}
	aoI = *(*int64)(unsafe.Add(a, uint64(dh+8)))
	if !guarded && uint64(b+152)|(m.MemSize.Load()-uint64(b+152+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+152))) = aoI
aH:
	m.G0 = s + 128
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+154)) >= 1<<48 {
		panic(oob{})
	}
	F3 = int32(*(*uint16)(unsafe.Add(a, uint64(b)+152)))
	if F3 != 0 {
		zj = F3
		zk = 0
		goto a2
	}
	F4 = 31
	jm = c & F4
	if jm != F4 {
		goto iM
	}
	goto cg
qs:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	mn = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(mn) >= m.MaxMem || !guarded && uint64(mn)|(m.MemSize.Load()-uint64(mn+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(mn)+16)) = bb
	*(*int32)(unsafe.Add(a, uint64(mn)+8)) = 5
	if !guarded && m.MemSize.Load() < uint64(_consts[43]) {
		panic(oob{})
	}
	FU = *(*int32)(unsafe.Add(a, _consts[44]))
	zj = FU
	zk = FU & -65536
	goto a2
qv:
	if tH != tG {
		goto qy
	}
	if !guarded && uint64(ch)|(m.MemSize.Load()-uint64(ch+16)) >= 1<<48 {
		panic(oob{})
	}
	aoF = *(*int64)(unsafe.Add(a, uint64(ch)+8))
	mq = aoF + bb
qz:
	if guarded && uint64(mq) >= m.MaxMem || !guarded && uint64(mq)|(m.MemSize.Load()-uint64(mq+8)) >= 1<<48 {
		panic(oob{})
	}
	aoG = int64(atomic.LoadUint64((*uint64)(unsafe.Add(a, uint64(mq)))))
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+120)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(s)+112)) = aoG
	aeT = 0
	if !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+122)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(s)+120)) = uint16(aeT)
	dh = s + 112
	goto bv
qu:
	if tH != tG {
		goto qA
	}
	if !guarded && uint64(ch)|(m.MemSize.Load()-uint64(ch+16)) >= 1<<48 {
		panic(oob{})
	}
	aoC = *(*int64)(unsafe.Add(a, uint64(ch)+8))
	U9 = aoC + bb
qB:
	aoD = base.AtomicLoad64_32u_m64(m, U9, int64(0))
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+88)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(s)+80)) = aoD
	aeS = 0
	if !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+90)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(s)+88)) = uint16(aeS)
	dh = s + 80
	goto bv
qt:
	if tH != tG {
		goto qC
	}
	if !guarded && uint64(ch)|(m.MemSize.Load()-uint64(ch+16)) >= 1<<48 {
		panic(oob{})
	}
	aoz = *(*int64)(unsafe.Add(a, uint64(ch)+8))
	U8 = aoz + bb
qD:
	aoA = base.AtomicLoad64_16u_m64(m, U8, int64(0))
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+56)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(s)+48)) = aoA
	aeR = 0
	if !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+58)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(s)+56)) = uint16(aeR)
	dh = s + 48
	goto bv
qw:
	FV = 0
	m.StepsLeft = d - 1
	Fn16485(m, s, mo, bb, FV)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+10)) >= 1<<48 {
		panic(oob{})
	}
	FW = int32(*(*uint16)(unsafe.Add(a, uint64(s)+8)))
	if FW != FV {
		if guarded && uint64(aI) >= m.MaxMem || !guarded && uint64(aI)|(m.MemSize.Load()-uint64(aI+10)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint16)(unsafe.Add(a, uint64(aI)+8)) = uint16(FW)
		goto aH
	}
	aov = *(*int64)(unsafe.Add(a, uint64(s)))
	U7 = aov + bb&4095
	goto qx
qC:
	FX = 0
	m.StepsLeft = d - 1
	Fn16485(m, s+32, mo, bb, FX)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+42)) >= 1<<48 {
		panic(oob{})
	}
	FY = int32(*(*uint16)(unsafe.Add(a, uint64(s)+40)))
	if FY != FX {
		if guarded && uint64(aI) >= m.MaxMem || !guarded && uint64(aI)|(m.MemSize.Load()-uint64(aI+10)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint16)(unsafe.Add(a, uint64(aI)+8)) = uint16(FY)
		goto aH
	}
	aoy = *(*int64)(unsafe.Add(a, uint64(s)+32))
	U8 = aoy + bb&4095
	goto qD
qA:
	FZ = 0
	m.StepsLeft = d - 1
	Fn16485(m, s - -64, mo, bb, FZ)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+74)) >= 1<<48 {
		panic(oob{})
	}
	F0 = int32(*(*uint16)(unsafe.Add(a, uint64(s)+72)))
	if F0 != FZ {
		if guarded && uint64(aI) >= m.MaxMem || !guarded && uint64(aI)|(m.MemSize.Load()-uint64(aI+10)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint16)(unsafe.Add(a, uint64(aI)+8)) = uint16(F0)
		goto aH
	}
	aoB = *(*int64)(unsafe.Add(a, uint64(s)+64))
	U9 = aoB + bb&4095
	goto qB
qy:
	F1 = 0
	m.StepsLeft = d - 1
	Fn16485(m, s+96, mo, bb, F1)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+106)) >= 1<<48 {
		panic(oob{})
	}
	F2 = int32(*(*uint16)(unsafe.Add(a, uint64(s)+104)))
	if F2 != F1 {
		if guarded && uint64(aI) >= m.MaxMem || !guarded && uint64(aI)|(m.MemSize.Load()-uint64(aI+10)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint16)(unsafe.Add(a, uint64(aI)+8)) = uint16(F2)
		goto aH
	}
	aoE = *(*int64)(unsafe.Add(a, uint64(s)+96))
	mq = aoE + bb&4095
	goto qz
qE:
	if c&32768 == 0 {
		goto fl
	}
	if c&28672 != 0 {
		goto qo
	}
	ew = 8
	goto ch
qq:
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	bc = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	if guarded && uint64(bc) >= m.MaxMem || !guarded && uint64(bc)|(m.MemSize.Load()-uint64(bc+int64(_consts[35]))) >= 1<<48 {
		panic(oob{})
	}
	aoJ = *(*int64)(unsafe.Add(a, uint64(bc)+uint64(_consts[42])))
	if aoJ&32 != 0 {
		goto qE
	}
	goto qr
lU:
	wY = int32(uint32(c)>>10) & 3
	y9 = int32(base.Ui32(int32(4)) >> (uint(wY) % 32))
	fJ = wY + 1
	za = int32(base.Ui32(int32(2)) >> (uint(wY) % 32))
	goto a4
lV:
	y9 = K
	fJ = 5
	za = K
	goto a4
jr:
	wZ = c & 8388608
	if wZ != 0 {
		goto qF
	}
	if c&2031616 != 0 {
		if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
			panic(oob{})
		}
		mv = *(*int64)(unsafe.Add(a, uint64(l1+8)))
		if guarded && uint64(mv) >= m.MaxMem || !guarded && uint64(mv)|(m.MemSize.Load()-uint64(mv+24)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(mv)+16)) = base.I64_extend_i32_u(c)
		*(*int32)(unsafe.Add(a, uint64(mv)+8)) = 3
		aeX = 2
		if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+225)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(aeX)
		goto ab
	}
qF:
	F5 = c & 4194304
	du = c & 1073741824
	F6 = int32(uint32(c) >> 10)
	F7 = 3
	w0 = F6 & F7
	F8 = int32(uint32(c) >> 12)
	F9 = 1
	jn = F8 & F9
	Ga = int32(uint32(c)>>14) & F7
	switch Ga - F9 {
	case 0:
		goto qG
	case 1:
		goto qH
	case 2:
		goto qI
	default:
	}
	aeY = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+95)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+94)) = uint8(aeY)
	h2 = jn<<2 | int32(uint32(du)>>27) | w0
	goto ac
qJ:
	ae4 = F6 & 3
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+95)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+94)) = uint8(ae4)
	h2 = K
	goto ac
qK:
	ae3 = 3
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+95)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+94)) = uint8(ae3)
	h2 = int32(uint32(c) >> 30)
	goto ac
cO:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	my = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(my) >= m.MaxMem || !guarded && uint64(my)|(m.MemSize.Load()-uint64(my+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(my)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(my)+8)) = 3
	ae2 = 2
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+225)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(ae2)
	goto ab
qL:
	if jn == 0 {
		goto qK
	}
	goto cO
qM:
	ae1 = 2
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+95)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+94)) = uint8(ae1)
	h2 = jn | int32(uint32(c)>>29)
	goto ac
qG:
	if c&1024 != 0 {
		goto qN
	}
	w1 = 1
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+95)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+94)) = uint8(w1)
	h2 = jn<<(uint(w1)%32) | int32(uint32(c)>>28) | int32(uint32(w0)>>(uint(w1)%32))
	goto ac
qI:
	if jn != 0 {
		goto qO
	}
	Gb = F5
qP:
	if Gb != 0 {
		goto qJ
	}
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	mw = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(mw) >= m.MaxMem || !guarded && uint64(mw)|(m.MemSize.Load()-uint64(mw+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(mw)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(mw)+8)) = 3
	aeZ = 2
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+225)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(aeZ)
	goto ab
qH:
	switch w0 {
	case 0:
		goto qM
	case 1:
		goto qL
	default:
		goto cO
	}
qO:
	Gb = 0
	goto qP
qN:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	mx = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(mx) >= m.MaxMem || !guarded && uint64(mx)|(m.MemSize.Load()-uint64(mx+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(mx)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(mx)+8)) = 3
	ae0 = 2
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+225)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(ae0)
	goto ab
js:
	Gc = 2097152
	goto jt
ju:
	ae5 = 2
	if guarded && uint64(E) >= m.MaxMem || !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(E)+2)) = uint8(ae5)
	ae6 = 0
	*(*uint16)(unsafe.Add(a, uint64(E))) = uint16(ae6)
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	mz = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(mz) >= m.MaxMem || !guarded && uint64(mz)|(m.MemSize.Load()-uint64(mz+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(mz)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(mz)+8)) = 3
	goto A
qQ:
	afG = 2
	if guarded && uint64(E) >= m.MaxMem || !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(E)+2)) = uint8(afG)
	afH = 0
	*(*uint16)(unsafe.Add(a, uint64(E))) = uint16(afH)
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	m2 = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(m2) >= m.MaxMem || !guarded && uint64(m2)|(m.MemSize.Load()-uint64(m2+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(m2)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(m2)+8)) = 3
	goto A
O:
	w4 = hK * ej
	Gg = w4 << (uint(int32(uint32(bW)>>30)) % 32)
	mB = *(*int64)(unsafe.Add(a, uint64(l1)))
	ci = base.I64_extend_i32_u(int32(uint32(c)>>5) & 31)
	if guarded && uint64(mB+ci<<3) >= m.MaxMem || !guarded && uint64(mB+ci<<3)|(m.MemSize.Load()-uint64(mB+ci<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	cj = *(*int64)(unsafe.Add(a, uint64(mB+ci<<3)))
	if c&4194304 != 0 {
		goto qR
	}
	eQ = base.I64_extend_i32_u(w4) - 1
	aw = mB + 288
	if fA != 0 {
		goto qS
	}
	if bW != 0 {
		goto qT
	}
	if guarded && uint64(aw+base.I64_extend_i32_u(c&31)<<4) >= m.MaxMem || !guarded && uint64(aw+base.I64_extend_i32_u(c&31)<<4)|(m.MemSize.Load()-uint64(aw+base.I64_extend_i32_u(c&31)<<4+8)) >= 1<<48 {
		panic(oob{})
	}
	apH = *(*int64)(unsafe.Add(a, uint64(aw+base.I64_extend_i32_u(c&31)<<4)))
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g))) = apH
	if eQ == 0 {
		goto s
	}
	if guarded && uint64(aw+base.I64_extend_i32_u((c+1)&31)<<4) >= m.MaxMem || !guarded && uint64(aw+base.I64_extend_i32_u((c+1)&31)<<4)|(m.MemSize.Load()-uint64(aw+base.I64_extend_i32_u((c+1)&31)<<4+8)) >= 1<<48 {
		panic(oob{})
	}
	apI = *(*int64)(unsafe.Add(a, uint64(aw+base.I64_extend_i32_u((c+1)&31)<<4)))
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g)+8)) = apI
	if eQ == 1 {
		goto s
	}
	if guarded && uint64(aw+base.I64_extend_i32_u((c+2)&31)<<4) >= m.MaxMem || !guarded && uint64(aw+base.I64_extend_i32_u((c+2)&31)<<4)|(m.MemSize.Load()-uint64(aw+base.I64_extend_i32_u((c+2)&31)<<4+8)) >= 1<<48 {
		panic(oob{})
	}
	apJ = *(*int64)(unsafe.Add(a, uint64(aw+base.I64_extend_i32_u((c+2)&31)<<4)))
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g)+16)) = apJ
	if eQ == 2 {
		goto s
	}
	if guarded && uint64(aw+base.I64_extend_i32_u((c+3)&31)<<4) >= m.MaxMem || !guarded && uint64(aw+base.I64_extend_i32_u((c+3)&31)<<4)|(m.MemSize.Load()-uint64(aw+base.I64_extend_i32_u((c+3)&31)<<4+8)) >= 1<<48 {
		panic(oob{})
	}
	apK = *(*int64)(unsafe.Add(a, uint64(aw+base.I64_extend_i32_u((c+3)&31)<<4)))
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g)+24)) = apK
s:
	if !guarded && uint64(l1+16)|(m.MemSize.Load()-uint64(l1+16+8)) >= 1<<48 {
		panic(oob{})
	}
	Aa = *(*int64)(unsafe.Add(a, uint64(l1+16)))
	eV = Aa + 263944
	if guarded && uint64(eV+int64(uint64(cj)>>8)&262128) >= m.MaxMem || !guarded && uint64(eV+int64(uint64(cj)>>8)&262128)|(m.MemSize.Load()-uint64(eV+int64(uint64(cj)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	apL = *(*int64)(unsafe.Add(a, uint64(eV+int64(uint64(cj)>>8)&262128)))
	if apL&9223372036854775807 == int64(uint64(cj)>>12) {
		goto cP
	}
	m.StepsLeft = d - 1
	Fn16485(m, g+80, Aa, cj, 1)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+90)) >= 1<<48 {
		panic(oob{})
	}
	Gx = int32(*(*uint16)(unsafe.Add(a, uint64(g)+88)))
	if Gx == 0 {
		goto cP
	}
	if guarded && uint64(E) >= m.MaxMem || !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(E))) = uint16(Gx)
	goto A
bh:
	Ge = 1
	if bW != 0 {
		goto qU
	}
	Gf = 3
	if w3&Gf == Gf {
		goto qQ
	}
	hK = Ge
	fA = 1
	ej = qQ
	goto O
jz:
	hK = 2
	fA = K
	ej = qP
	goto O
jy:
	qQ = 2
	goto bh
jx:
	hK = 1
	fA = K
	ej = qP
	goto O
jw:
	hK = 3
	fA = K
	ej = qP
	goto O
jv:
	qQ = 3
	goto bh
qU:
	hK = Ge
	fA = 1
	ej = qQ
	goto O
l:
	if !guarded && m.MemSize.Load() < uint64(_consts[38]) {
		panic(oob{})
	}
	afF = *(*int32)(unsafe.Add(a, _consts[39]))
	if guarded && uint64(E) >= m.MaxMem || !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(E))) = afF
	goto A
qR:
	Va = base.I64_extend_i32_u(Gg)
	gd = 0
	z5 = N
qV:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	mC = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	bO = gd + cj
	ge = mC + int64(uint64(bO)>>8)&262128
	if guarded && uint64(ge) >= m.MaxMem || !guarded && uint64(ge)|(m.MemSize.Load()-uint64(ge+1808)) >= 1<<48 {
		panic(oob{})
	}
	aoK = *(*int64)(unsafe.Add(a, uint64(ge)+1800))
	if aoK != int64(uint64(bO+7)>>12) {
		goto qW
	}
	if !guarded && uint64(ge+1800)|(m.MemSize.Load()-uint64(ge+1800+16)) >= 1<<48 {
		panic(oob{})
	}
	ao2 = *(*int64)(unsafe.Add(a, uint64(ge+1800)+8))
	mM = bO + ao2
qX:
	if guarded && uint64(mM) >= m.MaxMem || !guarded && uint64(mM)|(m.MemSize.Load()-uint64(mM+8)) >= 1<<48 {
		panic(oob{})
	}
	ao3 = *(*int64)(unsafe.Add(a, uint64(mM)))
	if guarded && uint64(gd+g) >= m.MaxMem || !guarded && uint64(gd+g)|(m.MemSize.Load()-uint64(gd+g+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(gd+g))) = ao3
	if uint64(z5) <= 6 {
		goto qY
	}
qZ:
	if w2 != 0 {
		goto q0
	}
q1:
	eM = base.I64_extend_i32_u(w4) - 1
	if fA != 0 {
		goto q2
	}
	if bW != 0 {
		goto q3
	}
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	apk = *(*int64)(unsafe.Add(a, uint64(g)))
	apl = *(*int64)(unsafe.Add(a, uint64(l1)))
	mV = apl + base.I64_extend_i32_u(c&31)<<4
	Vm = 0
	if guarded && uint64(mV) >= m.MaxMem || !guarded && uint64(mV)|(m.MemSize.Load()-uint64(mV+304)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(mV)+296)) = Vm
	*(*int64)(unsafe.Add(a, uint64(mV)+288)) = apk
	if eM == Vm {
		goto l
	}
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+16)) >= 1<<48 {
		panic(oob{})
	}
	apm = *(*int64)(unsafe.Add(a, uint64(g)+8))
	apn = *(*int64)(unsafe.Add(a, uint64(l1)))
	mW = apn + base.I64_extend_i32_u((c+1)&31)<<4
	if guarded && uint64(mW) >= m.MaxMem || !guarded && uint64(mW)|(m.MemSize.Load()-uint64(mW+304)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(mW)+296)) = 0
	*(*int64)(unsafe.Add(a, uint64(mW)+288)) = apm
	if eM == 1 {
		goto l
	}
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+24)) >= 1<<48 {
		panic(oob{})
	}
	apo = *(*int64)(unsafe.Add(a, uint64(g)+16))
	app = *(*int64)(unsafe.Add(a, uint64(l1)))
	mX = app + base.I64_extend_i32_u((c+2)&31)<<4
	if guarded && uint64(mX) >= m.MaxMem || !guarded && uint64(mX)|(m.MemSize.Load()-uint64(mX+304)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(mX)+296)) = 0
	*(*int64)(unsafe.Add(a, uint64(mX)+288)) = apo
	if eM == 2 {
		goto l
	}
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+32)) >= 1<<48 {
		panic(oob{})
	}
	apq = *(*int64)(unsafe.Add(a, uint64(g)+24))
	apr = *(*int64)(unsafe.Add(a, uint64(l1)))
	mY = apr + base.I64_extend_i32_u((c+3)&31)<<4
	if guarded && uint64(mY) >= m.MaxMem || !guarded && uint64(mY)|(m.MemSize.Load()-uint64(mY+304)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(mY)+296)) = 0
	*(*int64)(unsafe.Add(a, uint64(mY)+288)) = apq
	goto l
qW:
	as = g - -64
	aoL = m.G0
	aJ = aoL - 48
	m.G0 = aJ
	Vb = mC + 1800
	di = Vb + int64(uint64(bO)>>8)&262128
	if guarded && uint64(di) >= m.MaxMem || !guarded && uint64(di)|(m.MemSize.Load()-uint64(di+8)) >= 1<<48 {
		panic(oob{})
	}
	Vc = *(*int64)(unsafe.Add(a, uint64(di)))
	Vd = int64(uint64(bO) >> 12)
	z6 = bO & 4095
	if uint64(z6) <= 4088 {
		goto q4
	}
	if Vd != Vc {
		goto q5
	}
	if !guarded && uint64(di)|(m.MemSize.Load()-uint64(di+16)) >= 1<<48 {
		panic(oob{})
	}
	aoQ = *(*int64)(unsafe.Add(a, uint64(di)+8))
	dN = aoQ + bO
q6:
	io = bO | 4095 + 1
	gf = Vb + int64(uint64(io)>>8)&262128
	if guarded && uint64(gf) >= m.MaxMem || !guarded && uint64(gf)|(m.MemSize.Load()-uint64(gf+8)) >= 1<<48 {
		panic(oob{})
	}
	aoR = *(*int64)(unsafe.Add(a, uint64(gf)))
	if aoR == int64(uint64(io)>>12) {
		goto q7
	}
	m.StepsLeft = d - 1
	Fn16485(m, aJ+32, mC, io, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(aJ) >= m.MaxMem || !guarded && uint64(aJ)|(m.MemSize.Load()-uint64(aJ+42)) >= 1<<48 {
		panic(oob{})
	}
	Gk = int32(*(*uint16)(unsafe.Add(a, uint64(aJ)+40)))
	if Gk != 0 {
		goto q8
	}
	aoT = *(*int64)(unsafe.Add(a, uint64(aJ)+32))
	Ve = aoT
q9:
	afa = 0
	if guarded && uint64(as) >= m.MaxMem || !guarded && uint64(as)|(m.MemSize.Load()-uint64(as+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(as)+8)) = uint16(afa)
	eJ = io - bO
	eK = Ve - eJ
	if 7 < uint64(eJ) {
		goto ra
	}
	mE = eK
rb:
	if guarded && uint64(mE+7) >= m.MaxMem || !guarded && uint64(mE+7)|(m.MemSize.Load()-uint64(mE+7+1)) >= 1<<48 {
		panic(oob{})
	}
	aoU = int64(*(*uint8)(unsafe.Add(a, uint64(mE+7))))
	if 6 < uint64(eJ) {
		goto rc
	}
	mF = eK
rd:
	if guarded && uint64(mF+6) >= m.MaxMem || !guarded && uint64(mF+6)|(m.MemSize.Load()-uint64(mF+6+1)) >= 1<<48 {
		panic(oob{})
	}
	aoV = int64(*(*uint8)(unsafe.Add(a, uint64(mF+6))))
	if 5 < uint64(eJ) {
		goto re
	}
	mG = eK
rf:
	if guarded && uint64(mG+5) >= m.MaxMem || !guarded && uint64(mG+5)|(m.MemSize.Load()-uint64(mG+5+1)) >= 1<<48 {
		panic(oob{})
	}
	aoW = int64(*(*uint8)(unsafe.Add(a, uint64(mG+5))))
	if 4 < uint64(eJ) {
		goto rg
	}
	mH = eK
rh:
	if guarded && uint64(mH+4) >= m.MaxMem || !guarded && uint64(mH+4)|(m.MemSize.Load()-uint64(mH+4+1)) >= 1<<48 {
		panic(oob{})
	}
	aoX = int64(*(*uint8)(unsafe.Add(a, uint64(mH+4))))
	if 3 < uint64(eJ) {
		goto ri
	}
	mI = eK
rj:
	if guarded && uint64(mI+3) >= m.MaxMem || !guarded && uint64(mI+3)|(m.MemSize.Load()-uint64(mI+3+1)) >= 1<<48 {
		panic(oob{})
	}
	aoY = int64(*(*uint8)(unsafe.Add(a, uint64(mI+3))))
	if 2 < uint64(eJ) {
		goto rk
	}
	mJ = eK
rl:
	if guarded && uint64(mJ+2) >= m.MaxMem || !guarded && uint64(mJ+2)|(m.MemSize.Load()-uint64(mJ+2+1)) >= 1<<48 {
		panic(oob{})
	}
	aoZ = int64(*(*uint8)(unsafe.Add(a, uint64(mJ+2))))
	if 1 < uint64(eJ) {
		goto rm
	}
	mK = eK
rn:
	if guarded && uint64(mK+1) >= m.MaxMem || !guarded && uint64(mK+1)|(m.MemSize.Load()-uint64(mK+1+1)) >= 1<<48 {
		panic(oob{})
	}
	ao0 = int64(*(*uint8)(unsafe.Add(a, uint64(mK+1))))
	if bO == io {
		goto ro
	}
	mL = dN
rp:
	if guarded && uint64(mL) >= m.MaxMem || !guarded && uint64(mL)|(m.MemSize.Load()-uint64(mL+1)) >= 1<<48 {
		panic(oob{})
	}
	ao1 = int64(*(*uint8)(unsafe.Add(a, uint64(mL))))
	*(*int64)(unsafe.Add(a, uint64(as))) = aoU<<56 | aoV<<48 | aoW<<40 | aoX<<32 | aoY<<24 | aoZ<<16 | ao0<<8 | ao1
aI:
	m.G0 = aJ + 48
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+74)) >= 1<<48 {
		panic(oob{})
	}
	Gl = int32(*(*uint16)(unsafe.Add(a, uint64(g)+72)))
	if Gl == 0 {
		mM = g - -64
		goto qX
	}
	if guarded && uint64(E) >= m.MaxMem || !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(E))) = uint16(Gl)
	goto A
q8:
	if guarded && uint64(as) >= m.MaxMem || !guarded && uint64(as)|(m.MemSize.Load()-uint64(as+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(as)+8)) = uint16(Gk)
	goto aI
rq:
	if guarded && uint64(as) >= m.MaxMem || !guarded && uint64(as)|(m.MemSize.Load()-uint64(as+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(as)+8)) = uint16(Gh)
	goto aI
q4:
	if Vd == Vc {
		goto rr
	}
	m.StepsLeft = d - 1
	Fn16485(m, aJ, mC, bO, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(aJ) >= m.MaxMem || !guarded && uint64(aJ)|(m.MemSize.Load()-uint64(aJ+10)) >= 1<<48 {
		panic(oob{})
	}
	Gh = int32(*(*uint16)(unsafe.Add(a, uint64(aJ)+8)))
	if Gh != 0 {
		goto rq
	}
	aoN = *(*int64)(unsafe.Add(a, uint64(aJ)))
	mD = aoN + z6
rs:
	ae9 = 0
	if guarded && uint64(as) >= m.MaxMem || !guarded && uint64(as)|(m.MemSize.Load()-uint64(as+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(as)+8)) = uint16(ae9)
	if guarded && uint64(mD) >= m.MaxMem || !guarded && uint64(mD)|(m.MemSize.Load()-uint64(mD+8)) >= 1<<48 {
		panic(oob{})
	}
	aoO = *(*int64)(unsafe.Add(a, uint64(mD)))
	*(*int64)(unsafe.Add(a, uint64(as))) = aoO
	goto aI
rr:
	if !guarded && uint64(di)|(m.MemSize.Load()-uint64(di+16)) >= 1<<48 {
		panic(oob{})
	}
	aoM = *(*int64)(unsafe.Add(a, uint64(di)+8))
	mD = aoM + bO
	goto rs
q5:
	Gi = 0
	m.StepsLeft = d - 1
	Fn16485(m, aJ+16, mC, bO, Gi)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(aJ) >= m.MaxMem || !guarded && uint64(aJ)|(m.MemSize.Load()-uint64(aJ+26)) >= 1<<48 {
		panic(oob{})
	}
	Gj = int32(*(*uint16)(unsafe.Add(a, uint64(aJ)+24)))
	if Gj != Gi {
		if guarded && uint64(as) >= m.MaxMem || !guarded && uint64(as)|(m.MemSize.Load()-uint64(as+10)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint16)(unsafe.Add(a, uint64(as)+8)) = uint16(Gj)
		goto aI
	}
	aoP = *(*int64)(unsafe.Add(a, uint64(aJ)+16))
	dN = aoP + z6
	goto q6
q7:
	if !guarded && uint64(gf)|(m.MemSize.Load()-uint64(gf+16)) >= 1<<48 {
		panic(oob{})
	}
	aoS = *(*int64)(unsafe.Add(a, uint64(gf)+8))
	Ve = aoS + io
	goto q9
ra:
	mE = dN
	goto rb
rc:
	mF = dN
	goto rd
re:
	mG = dN
	goto rf
rg:
	mH = dN
	goto rh
ri:
	mI = dN
	goto rj
rk:
	mJ = dN
	goto rl
rm:
	mK = dN
	goto rn
ro:
	mL = eK
	goto rp
qY:
	Vf = z5 + 1
	if uint64(Vf) < uint64(Va) {
		gd = gd + 8
		z5 = Vf
		goto qV
	}
	goto qZ
q0:
	eL = *(*int64)(unsafe.Add(a, uint64(l1)))
	Gm = 31
	jo = int32(uint32(c)>>16) & Gm
	if jo == Gm {
		goto rt
	}
	if guarded && uint64(eL+base.I64_extend_i32_u(jo)<<3) >= m.MaxMem || !guarded && uint64(eL+base.I64_extend_i32_u(jo)<<3)|(m.MemSize.Load()-uint64(eL+base.I64_extend_i32_u(jo)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	ao4 = *(*int64)(unsafe.Add(a, uint64(eL+base.I64_extend_i32_u(jo)<<3)))
	Vg = ao4
ru:
	if guarded && uint64(eL+ci<<3) >= m.MaxMem || !guarded && uint64(eL+ci<<3)|(m.MemSize.Load()-uint64(eL+ci<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(eL+ci<<3))) = Vg + cj
	goto q1
rt:
	Vg = Va << 3
	goto ru
q2:
	Vh = 3
	if uint64(Vh) <= uint64(eM) {
		goto rv
	}
	Vi = eM
rw:
	aK = base.I64_extend_i32_u(ej)
	eN = aK * 12
	ck = aK << 3
	eO = aK << 2
	z7 = g
	gg = 0
rx:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	switch base.I32_wrap_i64(base.I64_extend_i32_u(w3)&3) - 1 {
	case 0:
		goto ry
	case 1:
		goto rz
	case 2:
		goto rA
	default:
	}
	z8 = 0
	if guarded && uint64(g+88) >= m.MaxMem || !guarded && uint64(g+88)|(m.MemSize.Load()-uint64(g+88+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+88))) = z8
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+88)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g)+80)) = z8
	if guarded {
		if uint64(z4)+uint64(_consts[2]) >= m.MaxMem {
			panic(oob{})
		}
	}
	gh = z8
	ip = z7
rB:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if guarded && uint64(ip) >= m.MaxMem || !guarded && uint64(ip)|(m.MemSize.Load()-uint64(ip+1)) >= 1<<48 {
		panic(oob{})
	}
	afm = int32(*(*uint8)(unsafe.Add(a, uint64(ip))))
	if !guarded && uint64(g+80+gh)|(m.MemSize.Load()-uint64(g+80+gh+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(g+80+gh))) = uint8(afm)
	if 14 < uint64(gh) {
		goto rC
	}
	if base.B2i32(uint64(gh) < 7)|base.B2i32(bW != 0) != 0 {
		gh = gh + 1
		ip = ip + aK
		goto rB
	}
rC:
	afn = int32(*(*uint8)(unsafe.Add(a, uint64(g)+80)))
	afo = int32(*(*uint8)(unsafe.Add(a, uint64(g)+81)))
	qR = 8
	afp = int32(*(*uint8)(unsafe.Add(a, uint64(g)+83)))
	qS = 24
	afq = int32(*(*uint8)(unsafe.Add(a, uint64(g)+82)))
	qT = 16
	afr = int32(*(*uint8)(unsafe.Add(a, uint64(g)+84)))
	afs = int32(*(*uint8)(unsafe.Add(a, uint64(g)+85)))
	aft = int32(*(*uint8)(unsafe.Add(a, uint64(g)+87)))
	afu = int32(*(*uint8)(unsafe.Add(a, uint64(g)+86)))
	Vk = 32
	afv = int32(*(*uint8)(unsafe.Add(a, uint64(g)+88)))
	afw = int32(*(*uint8)(unsafe.Add(a, uint64(g)+89)))
	afx = int32(*(*uint8)(unsafe.Add(a, uint64(g)+91)))
	afy = int32(*(*uint8)(unsafe.Add(a, uint64(g)+90)))
	afz = int32(*(*uint8)(unsafe.Add(a, uint64(g)+92)))
	afA = int32(*(*uint8)(unsafe.Add(a, uint64(g)+93)))
	afB = int32(*(*uint8)(unsafe.Add(a, uint64(g)+95)))
	afC = int32(*(*uint8)(unsafe.Add(a, uint64(g)+94)))
	mO = base.I64_extend_i32_u(afn|afo<<(uint(qR)%32)|(afp<<(uint(qS)%32)|afq<<(uint(qT)%32))) | base.I64_extend_i32_u(afr|afs<<(uint(qR)%32)|(aft<<(uint(qS)%32)|afu<<(uint(qT)%32)))<<(uint(Vk)%64)
	mP = base.I64_extend_i32_u(afv|afw<<(uint(qR)%32)|(afx<<(uint(qS)%32)|afy<<(uint(qT)%32))) | base.I64_extend_i32_u(afz|afA<<(uint(qR)%32)|(afB<<(uint(qS)%32)|afC<<(uint(qT)%32)))<<(uint(Vk)%64)
aJ:
	ao7 = *(*int64)(unsafe.Add(a, uint64(l1)))
	mQ = ao7 + base.I64_extend_i32_u((c+base.I32_wrap_i64(gg))&31)<<4
	if guarded && uint64(mQ) >= m.MaxMem || !guarded && uint64(mQ)|(m.MemSize.Load()-uint64(mQ+304)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(mQ)+296)) = mP
	*(*int64)(unsafe.Add(a, uint64(mQ)+288)) = mO
	Vl = 1
	if base.B2i32(Vi == gg) == 0 {
		z7 = z7 + Vl
		gg = gg + Vl
		goto rx
	}
	goto l
rv:
	Vi = Vh
	goto rw
ry:
	w5 = 0
	mN = 1
	O = g + gg<<(uint(mN)%64)
	if guarded && uint64(O+aK<<(uint(mN)%64)) >= m.MaxMem || !guarded && uint64(O+aK<<(uint(mN)%64))|(m.MemSize.Load()-uint64(O+aK<<(uint(mN)%64)+2)) >= 1<<48 {
		panic(oob{})
	}
	afe = int32(*(*uint16)(unsafe.Add(a, uint64(O+aK<<(uint(mN)%64)))))
	Gp = 16
	if guarded && uint64(O) >= m.MaxMem || !guarded && uint64(O)|(m.MemSize.Load()-uint64(O+2)) >= 1<<48 {
		panic(oob{})
	}
	aff = int32(*(*uint16)(unsafe.Add(a, uint64(O))))
	if guarded && uint64(O+eO) >= m.MaxMem || !guarded && uint64(O+eO)|(m.MemSize.Load()-uint64(O+eO+2)) >= 1<<48 {
		panic(oob{})
	}
	afg = int32(*(*uint16)(unsafe.Add(a, uint64(O+eO))))
	if guarded && uint64(O+aK*6) >= m.MaxMem || !guarded && uint64(O+aK*6)|(m.MemSize.Load()-uint64(O+aK*6+2)) >= 1<<48 {
		panic(oob{})
	}
	afh = int32(*(*uint16)(unsafe.Add(a, uint64(O+aK*6))))
	if bW != 0 {
		goto rD
	}
	Gq = w5
	Gr = w5
	Gs = w5
	Gt = 0
rE:
	Gu = 65535
	Gv = 16
	mO = base.I64_extend_i32_u(afe<<(uint(Gp)%32)|aff) | base.I64_extend_i32_u(afg|afh<<(uint(Gp)%32))<<32
	mP = base.I64_extend_i32_u(Gt&Gu|Gr<<(uint(Gv)%32)) | base.I64_extend_i32_u(Gq&Gu|Gs<<(uint(Gv)%32))<<32
	goto aJ
rz:
	bd = g + gg<<2
	if guarded && uint64(bd+eO) >= m.MaxMem || !guarded && uint64(bd+eO)|(m.MemSize.Load()-uint64(bd+eO+4)) >= 1<<48 {
		panic(oob{})
	}
	afb = *(*int32)(unsafe.Add(a, uint64(bd+eO)))
	if guarded && uint64(bd) >= m.MaxMem || !guarded && uint64(bd)|(m.MemSize.Load()-uint64(bd+4)) >= 1<<48 {
		panic(oob{})
	}
	ao6 = int64(*(*uint32)(unsafe.Add(a, uint64(bd))))
	if bW != 0 {
		goto rF
	}
	Gn = 0
	Go = 0
rG:
	mO = ao6 | base.I64_extend_i32_u(afb)<<32
	mP = base.I64_extend_i32_u(Go) | base.I64_extend_i32_u(Gn)<<32
	goto aJ
rA:
	eP = g + gg<<3
	if guarded && uint64(eP) >= m.MaxMem || !guarded && uint64(eP)|(m.MemSize.Load()-uint64(eP+8)) >= 1<<48 {
		panic(oob{})
	}
	Vj = *(*int64)(unsafe.Add(a, uint64(eP)))
	if bW == 0 {
		mO = Vj
		mP = 0
		goto aJ
	}
	if guarded && uint64(eP+ck) >= m.MaxMem || !guarded && uint64(eP+ck)|(m.MemSize.Load()-uint64(eP+ck+8)) >= 1<<48 {
		panic(oob{})
	}
	ao5 = *(*int64)(unsafe.Add(a, uint64(eP+ck)))
	mO = Vj
	mP = ao5
	goto aJ
rF:
	if guarded && uint64(bd+eN) >= m.MaxMem || !guarded && uint64(bd+eN)|(m.MemSize.Load()-uint64(bd+eN+4)) >= 1<<48 {
		panic(oob{})
	}
	afc = *(*int32)(unsafe.Add(a, uint64(bd+eN)))
	if guarded && uint64(bd+ck) >= m.MaxMem || !guarded && uint64(bd+ck)|(m.MemSize.Load()-uint64(bd+ck+4)) >= 1<<48 {
		panic(oob{})
	}
	afd = *(*int32)(unsafe.Add(a, uint64(bd+ck)))
	Gn = afc
	Go = afd
	goto rG
rD:
	if guarded && uint64(O+aK*14) >= m.MaxMem || !guarded && uint64(O+aK*14)|(m.MemSize.Load()-uint64(O+aK*14+2)) >= 1<<48 {
		panic(oob{})
	}
	afi = int32(*(*uint16)(unsafe.Add(a, uint64(O+aK*14))))
	if guarded && uint64(O+eN) >= m.MaxMem || !guarded && uint64(O+eN)|(m.MemSize.Load()-uint64(O+eN+2)) >= 1<<48 {
		panic(oob{})
	}
	afj = int32(*(*uint16)(unsafe.Add(a, uint64(O+eN))))
	if guarded && uint64(O+aK*10) >= m.MaxMem || !guarded && uint64(O+aK*10)|(m.MemSize.Load()-uint64(O+aK*10+2)) >= 1<<48 {
		panic(oob{})
	}
	afk = int32(*(*uint16)(unsafe.Add(a, uint64(O+aK*10))))
	if guarded && uint64(O+ck) >= m.MaxMem || !guarded && uint64(O+ck)|(m.MemSize.Load()-uint64(O+ck+2)) >= 1<<48 {
		panic(oob{})
	}
	afl = int32(*(*uint16)(unsafe.Add(a, uint64(O+ck))))
	Gq = afj
	Gr = afk
	Gs = afi
	Gt = afl
	goto rE
q3:
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	ao8 = *(*int64)(unsafe.Add(a, uint64(g)))
	ao9 = *(*int64)(unsafe.Add(a, uint64(l1)))
	mR = ao9 + base.I64_extend_i32_u(c&31)<<4
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+16)) >= 1<<48 {
		panic(oob{})
	}
	apa = *(*int64)(unsafe.Add(a, uint64(g)+8))
	if guarded && uint64(mR) >= m.MaxMem || !guarded && uint64(mR)|(m.MemSize.Load()-uint64(mR+304)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(mR)+296)) = apa
	*(*int64)(unsafe.Add(a, uint64(mR)+288)) = ao8
	if eM == 0 {
		goto l
	}
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+24)) >= 1<<48 {
		panic(oob{})
	}
	apb = *(*int64)(unsafe.Add(a, uint64(g)+16))
	apc = *(*int64)(unsafe.Add(a, uint64(l1)))
	mS = apc + base.I64_extend_i32_u((c+1)&31)<<4
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+32)) >= 1<<48 {
		panic(oob{})
	}
	apd = *(*int64)(unsafe.Add(a, uint64(g)+24))
	if guarded && uint64(mS) >= m.MaxMem || !guarded && uint64(mS)|(m.MemSize.Load()-uint64(mS+304)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(mS)+296)) = apd
	*(*int64)(unsafe.Add(a, uint64(mS)+288)) = apb
	if eM == 1 {
		goto l
	}
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+40)) >= 1<<48 {
		panic(oob{})
	}
	ape = *(*int64)(unsafe.Add(a, uint64(g)+32))
	apf = *(*int64)(unsafe.Add(a, uint64(l1)))
	mT = apf + base.I64_extend_i32_u((c+2)&31)<<4
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+48)) >= 1<<48 {
		panic(oob{})
	}
	apg = *(*int64)(unsafe.Add(a, uint64(g)+40))
	if guarded && uint64(mT) >= m.MaxMem || !guarded && uint64(mT)|(m.MemSize.Load()-uint64(mT+304)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(mT)+296)) = apg
	*(*int64)(unsafe.Add(a, uint64(mT)+288)) = ape
	if eM == 2 {
		goto l
	}
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+56)) >= 1<<48 {
		panic(oob{})
	}
	aph = *(*int64)(unsafe.Add(a, uint64(g)+48))
	api = *(*int64)(unsafe.Add(a, uint64(l1)))
	mU = api + base.I64_extend_i32_u((c+3)&31)<<4
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+64)) >= 1<<48 {
		panic(oob{})
	}
	apj = *(*int64)(unsafe.Add(a, uint64(g)+56))
	if guarded && uint64(mU) >= m.MaxMem || !guarded && uint64(mU)|(m.MemSize.Load()-uint64(mU+304)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(mU)+296)) = apj
	*(*int64)(unsafe.Add(a, uint64(mU)+288)) = aph
	goto l
qS:
	Vn = 3
	if uint64(Vn) <= uint64(eQ) {
		goto rH
	}
	Vo = eQ
rI:
	aL = base.I64_extend_i32_u(ej)
	eR = aL * 12
	cl = aL << 3
	eS = aL << 2
	z9 = g
	gi = 0
rJ:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	mZ = aw + base.I64_extend_i32_u((c+base.I32_wrap_i64(gi))&31)<<4
	if guarded && uint64(mZ) >= m.MaxMem || !guarded && uint64(mZ)|(m.MemSize.Load()-uint64(mZ+16)) >= 1<<48 {
		panic(oob{})
	}
	eT = *(*int64)(unsafe.Add(a, uint64(mZ)+8))
	gj = *(*int64)(unsafe.Add(a, uint64(mZ)))
	switch base.I32_wrap_i64(base.I64_extend_i32_u(w3)&3) - 1 {
	case 0:
		goto rK
	case 1:
		goto rL
	case 2:
		goto rM
	default:
	}
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+88)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g)+80)) = gj
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+96)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g)+88)) = eT
	if guarded {
		if uint64(z4)+uint64(_consts[2]) >= m.MaxMem {
			panic(oob{})
		}
	}
	gk = 0
	iq = z9
rN:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(g+80+gk)|(m.MemSize.Load()-uint64(g+80+gk+1)) >= 1<<48 {
		panic(oob{})
	}
	afE = int32(*(*uint8)(unsafe.Add(a, uint64(g+80+gk))))
	if guarded && uint64(iq) >= m.MaxMem || !guarded && uint64(iq)|(m.MemSize.Load()-uint64(iq+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(iq))) = uint8(afE)
	if 14 < uint64(gk) {
		goto D
	}
	if base.B2i32(uint64(gk) < 7)|base.B2i32(bW != 0) != 0 {
		gk = gk + 1
		iq = iq + aL
		goto rN
	}
D:
	Vp = 1
	if gi != Vo {
		z9 = z9 + Vp
		gi = gi + Vp
		goto rJ
	}
	goto s
rH:
	Vo = Vn
	goto rI
rK:
	m0 = 1
	P = g + gi<<(uint(m0)%64)
	Gw = base.I32_wrap_i64(gj)
	if guarded && uint64(P) >= m.MaxMem || !guarded && uint64(P)|(m.MemSize.Load()-uint64(P+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(P))) = uint16(Gw)
	afD = int32(uint32(Gw) >> 16)
	if guarded && uint64(P+aL<<(uint(m0)%64)) >= m.MaxMem || !guarded && uint64(P+aL<<(uint(m0)%64))|(m.MemSize.Load()-uint64(P+aL<<(uint(m0)%64)+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(P+aL<<(uint(m0)%64)))) = uint16(afD)
	apu = int64(uint64(gj) >> 32)
	if guarded && uint64(P+eS) >= m.MaxMem || !guarded && uint64(P+eS)|(m.MemSize.Load()-uint64(P+eS+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(P+eS))) = uint16(apu)
	apv = int64(uint64(gj) >> 48)
	if guarded && uint64(P+aL*6) >= m.MaxMem || !guarded && uint64(P+aL*6)|(m.MemSize.Load()-uint64(P+aL*6+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(P+aL*6))) = uint16(apv)
	if bW == 0 {
		goto D
	}
	apw = int64(uint64(eT) >> 16)
	if guarded && uint64(P+aL*10) >= m.MaxMem || !guarded && uint64(P+aL*10)|(m.MemSize.Load()-uint64(P+aL*10+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(P+aL*10))) = uint16(apw)
	if guarded && uint64(P+cl) >= m.MaxMem || !guarded && uint64(P+cl)|(m.MemSize.Load()-uint64(P+cl+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(P+cl))) = uint16(eT)
	apx = int64(uint64(eT) >> 32)
	if guarded && uint64(P+eR) >= m.MaxMem || !guarded && uint64(P+eR)|(m.MemSize.Load()-uint64(P+eR+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(P+eR))) = uint16(apx)
	apy = int64(uint64(eT) >> 48)
	if guarded && uint64(P+aL*14) >= m.MaxMem || !guarded && uint64(P+aL*14)|(m.MemSize.Load()-uint64(P+aL*14+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(P+aL*14))) = uint16(apy)
	goto D
rL:
	be = g + gi<<2
	if guarded && uint64(be) >= m.MaxMem || !guarded && uint64(be)|(m.MemSize.Load()-uint64(be+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint32)(unsafe.Add(a, uint64(be))) = uint32(gj)
	aps = int64(uint64(gj) >> 32)
	if guarded && uint64(be+eS) >= m.MaxMem || !guarded && uint64(be+eS)|(m.MemSize.Load()-uint64(be+eS+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint32)(unsafe.Add(a, uint64(be+eS))) = uint32(aps)
	if bW == 0 {
		goto D
	}
	apt = int64(uint64(eT) >> 32)
	if guarded && uint64(be+eR) >= m.MaxMem || !guarded && uint64(be+eR)|(m.MemSize.Load()-uint64(be+eR+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint32)(unsafe.Add(a, uint64(be+eR))) = uint32(apt)
	if guarded && uint64(be+cl) >= m.MaxMem || !guarded && uint64(be+cl)|(m.MemSize.Load()-uint64(be+cl+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint32)(unsafe.Add(a, uint64(be+cl))) = uint32(eT)
	goto D
rM:
	eU = g + gi<<3
	if guarded && uint64(eU) >= m.MaxMem || !guarded && uint64(eU)|(m.MemSize.Load()-uint64(eU+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(eU))) = gj
	if bW == 0 {
		goto D
	}
	if guarded && uint64(eU+cl) >= m.MaxMem || !guarded && uint64(eU+cl)|(m.MemSize.Load()-uint64(eU+cl+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(eU+cl))) = eT
	goto D
qT:
	gl = aw + base.I64_extend_i32_u(c&31)<<4
	if guarded && uint64(gl) >= m.MaxMem || !guarded && uint64(gl)|(m.MemSize.Load()-uint64(gl+8)) >= 1<<48 {
		panic(oob{})
	}
	apz = *(*int64)(unsafe.Add(a, uint64(gl)))
	if !guarded && uint64(gl)|(m.MemSize.Load()-uint64(gl+16)) >= 1<<48 {
		panic(oob{})
	}
	apA = *(*int64)(unsafe.Add(a, uint64(gl)+8))
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g)+8)) = apA
	*(*int64)(unsafe.Add(a, uint64(g))) = apz
	if eQ == 0 {
		goto s
	}
	gm = aw + base.I64_extend_i32_u((c+1)&31)<<4
	if guarded && uint64(gm) >= m.MaxMem || !guarded && uint64(gm)|(m.MemSize.Load()-uint64(gm+8)) >= 1<<48 {
		panic(oob{})
	}
	apB = *(*int64)(unsafe.Add(a, uint64(gm)))
	if !guarded && uint64(gm)|(m.MemSize.Load()-uint64(gm+16)) >= 1<<48 {
		panic(oob{})
	}
	apC = *(*int64)(unsafe.Add(a, uint64(gm)+8))
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g)+24)) = apC
	*(*int64)(unsafe.Add(a, uint64(g)+16)) = apB
	if eQ == 1 {
		goto s
	}
	gn = aw + base.I64_extend_i32_u((c+2)&31)<<4
	if guarded && uint64(gn) >= m.MaxMem || !guarded && uint64(gn)|(m.MemSize.Load()-uint64(gn+8)) >= 1<<48 {
		panic(oob{})
	}
	apD = *(*int64)(unsafe.Add(a, uint64(gn)))
	if !guarded && uint64(gn)|(m.MemSize.Load()-uint64(gn+16)) >= 1<<48 {
		panic(oob{})
	}
	apE = *(*int64)(unsafe.Add(a, uint64(gn)+8))
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g)+40)) = apE
	*(*int64)(unsafe.Add(a, uint64(g)+32)) = apD
	if eQ == 2 {
		goto s
	}
	gp = aw + base.I64_extend_i32_u((c+3)&31)<<4
	if guarded && uint64(gp) >= m.MaxMem || !guarded && uint64(gp)|(m.MemSize.Load()-uint64(gp+8)) >= 1<<48 {
		panic(oob{})
	}
	apF = *(*int64)(unsafe.Add(a, uint64(gp)))
	if !guarded && uint64(gp)|(m.MemSize.Load()-uint64(gp+16)) >= 1<<48 {
		panic(oob{})
	}
	apG = *(*int64)(unsafe.Add(a, uint64(gp)+8))
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+64)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g)+56)) = apG
	*(*int64)(unsafe.Add(a, uint64(g)+48)) = apF
	goto s
cP:
	Vq = base.I64_extend_i32_u(Gg)
	Vr = Vq << 3
	gq = cj + Vr - 1
	if uint64(gq^cj) < 4096 {
		goto cQ
	}
	if guarded && uint64(eV+int64(uint64(gq)>>8)&262128) >= m.MaxMem || !guarded && uint64(eV+int64(uint64(gq)>>8)&262128)|(m.MemSize.Load()-uint64(eV+int64(uint64(gq)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	apM = *(*int64)(unsafe.Add(a, uint64(eV+int64(uint64(gq)>>8)&262128)))
	if apM&9223372036854775807 == int64(uint64(gq)>>12) {
		goto cQ
	}
	m.StepsLeft = d - 1
	Fn16485(m, g+80, Aa, gq, 1)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+90)) >= 1<<48 {
		panic(oob{})
	}
	Gy = int32(*(*uint16)(unsafe.Add(a, uint64(g)+88)))
	if Gy != 0 {
		goto rO
	}
cQ:
	if guarded {
		if uint64(g) >= m.MaxMem {
			panic(oob{})
		}
	}
	dO = cj
	m1 = g
	Ab = 0
rP:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(m1)|(m.MemSize.Load()-uint64(m1+8)) >= 1<<48 {
		panic(oob{})
	}
	Vs = *(*int64)(unsafe.Add(a, uint64(m1)))
	Vt = *(*int64)(unsafe.Add(a, uint64(l1+16)))
	gr = Vt + int64(uint64(dO)>>8)&262128
	if guarded && uint64(gr) >= m.MaxMem || !guarded && uint64(gr)|(m.MemSize.Load()-uint64(gr+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	apN = *(*int64)(unsafe.Add(a, uint64(gr)+uint64(_consts[33])))
	if apN == int64(uint64(dO+7)>>12) {
		goto rQ
	}
	m.StepsLeft = d - 1
	Gz = Fn16486(m, Vt, dO, Vs)
	a = m.M
	d = m.StepsLeft
	if Gz&65535 == 0 {
		goto cR
	}
	if guarded && uint64(E) >= m.MaxMem || !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(E))) = uint16(Gz)
	goto A
cS:
	if guarded && uint64(eW+ci<<3) >= m.MaxMem || !guarded && uint64(eW+ci<<3)|(m.MemSize.Load()-uint64(eW+ci<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(eW+ci<<3))) = cj + Vw
	goto l
rO:
	if guarded && uint64(E) >= m.MaxMem || !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(E))) = uint16(Gy)
	goto A
rR:
	if w2 == 0 {
		goto l
	}
	eW = *(*int64)(unsafe.Add(a, uint64(l1)))
	GA = 31
	jp = int32(uint32(c)>>16) & GA
	if jp == GA {
		Vw = Vr
		goto cS
	}
	if guarded && uint64(eW+base.I64_extend_i32_u(jp)<<3) >= m.MaxMem || !guarded && uint64(eW+base.I64_extend_i32_u(jp)<<3)|(m.MemSize.Load()-uint64(eW+base.I64_extend_i32_u(jp)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	apO = *(*int64)(unsafe.Add(a, uint64(eW+base.I64_extend_i32_u(jp)<<3)))
	Vw = apO
	goto cS
cR:
	if uint64(Ab) <= 6 {
		goto rS
	}
rT:
	goto rR
rQ:
	if !guarded && uint64(gr+263944)|(m.MemSize.Load()-uint64(gr+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	tI = *(*int64)(unsafe.Add(a, uint64(gr+263944)+8))
	if guarded && uint64(dO+tI) >= m.MaxMem || !guarded && uint64(dO+tI)|(m.MemSize.Load()-uint64(dO+tI+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dO+tI))) = Vs
	goto cR
rS:
	Vu = 8
	Vv = Ab + 1
	if uint64(Vv) < uint64(Vq) {
		dO = dO + Vu
		m1 = m1 + Vu
		Ab = Vv
		goto rP
	}
	goto rT
jk:
	if GB == 0 {
		goto rU
	}
	if c&2097152 == 0 {
		goto rV
	}
	GG = 0
	if base.B2i32(c&12582912 == GG)&base.B2i32(uint32(c&7168) < 4097) == GG {
		goto rW
	}
	GH = 31
	js = int32(uint32(c)>>16) & GH
	if js == GH {
		fp = N
		goto cn
	}
	if guarded && uint64(e+base.I64_extend_i32_u(js)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(js)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(js)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	apP = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(js)<<3)))
	fp = apP
	goto cn
rU:
	if c < 0 {
		goto rX
	}
	if !(0 <= c<<16>>26) {
		if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
			panic(oob{})
		}
		m3 = *(*int64)(unsafe.Add(a, uint64(l1+8)))
		if guarded && uint64(m3) >= m.MaxMem || !guarded && uint64(m3)|(m.MemSize.Load()-uint64(m3+24)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(m3)+16)) = base.I64_extend_i32_u(c)
		*(*int32)(unsafe.Add(a, uint64(m3)+8)) = 3
		l = 2
		goto a
	}
rX:
	GC = 31
	jq = int32(uint32(c)>>5) & GC
	if jq != GC {
		goto iL
	}
	BQ = N
	goto ck
rV:
	GD = 12582912
	if c&GD != GD {
		goto rY
	}
rZ:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	m4 = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(m4) >= m.MaxMem || !guarded && uint64(m4)|(m.MemSize.Load()-uint64(m4+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(m4)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(m4)+8)) = 3
	l = 2
	goto a
r0:
	GF = 31
	jr = int32(uint32(c)>>16) & GF
	if jr != GF {
		goto iK
	}
	gQ = N
	goto cl
rY:
	GE = 0
	if base.B2i32(c < GE)|base.B2i32(GE <= c<<16>>26) != 0 {
		goto r0
	}
	goto rZ
rW:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	m5 = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(m5) >= m.MaxMem || !guarded && uint64(m5)|(m.MemSize.Load()-uint64(m5+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(m5)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(m5)+8)) = 3
	l = 2
	goto a
jl:
	if c&1610612736 != 0 {
		goto r1
	}
	GJ = 31
	jt = int32(uint32(c)>>5) & GJ
	if jt != GJ {
		goto iJ
	}
	dk = N
	goto co
r1:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	m6 = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(m6) >= m.MaxMem || !guarded && uint64(m6)|(m.MemSize.Load()-uint64(m6+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(m6)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(m6)+8)) = 3
	l = 2
	goto a
jp:
	if c&1073741824 != 0 {
		goto r2
	}
	if c&536870912 != 0 {
		goto r3
	}
	GV = 31
	cY = int32(uint32(c)>>5) & GV
	if cY != GV {
		goto iI
	}
	cv = N
	goto ct
jm:
	if c&64512 == 0 {
		goto hg
	}
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	na = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(na) >= m.MaxMem || !guarded && uint64(na)|(m.MemSize.Load()-uint64(na+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(na)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(na)+8)) = 3
	ak = b + 144
	al = b + 224
	av = 2
	goto b
jo:
	if c&536872960 != 0 {
		goto r4
	}
	qV = int32(uint32(c) >> 12)
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+268)) >= 1<<48 {
		panic(oob{})
	}
	hM = *(*int32)(unsafe.Add(a, uint64(e)+264))
	xa = hM & 268435456
	GP = hM & 536870912
	xb = hM & 1073741824
	switch base.I32_wrap_i64(base.I64_extend_i32_u(int32(uint32(c)>>13))&7) - 1 {
	case 0:
		goto r5
	case 1:
		goto r6
	case 2:
		goto r7
	case 3:
		goto r8
	case 4:
		goto r9
	case 5:
		goto sa
	case 6:
		goto sb
	default:
		fC = int32(uint32(xb) >> 30)
	}
R:
	GS = 15
	if base.B2i32(qV&GS != GS)&qV != fC {
		goto bc
	}
sc:
	GT = 31
	jv = int32(uint32(c)>>16) & GT
	if jv == GT {
		BD = 0
		goto cr
	}
	if guarded && uint64(e+base.I64_extend_i32_u(jv)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(jv)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(jv)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	apR = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(jv)<<3)))
	BD = apR
	goto cr
jn:
	if c&536871952 != 536870912 {
		goto sd
	}
	qU = int32(uint32(c) >> 12)
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+268)) >= 1<<48 {
		panic(oob{})
	}
	hL = *(*int32)(unsafe.Add(a, uint64(e)+264))
	w6 = hL & 268435456
	GK = hL & 536870912
	w7 = hL & 1073741824
	switch base.I32_wrap_i64(base.I64_extend_i32_u(int32(uint32(c)>>13))&7) - 1 {
	case 0:
		goto se
	case 1:
		goto sf
	case 2:
		goto sg
	case 3:
		goto sh
	case 4:
		goto si
	case 5:
		goto sj
	case 6:
		goto sk
	default:
		fB = int32(uint32(w7) >> 30)
	}
S:
	GN = 15
	if base.B2i32(qU&GN != GN)&qU == fB {
		goto cp
	}
cT:
	GO = 31
	ju = int32(uint32(c)>>5) & GO
	if ju == GO {
		BF = 0
		goto cq
	}
	if guarded && uint64(e+base.I64_extend_i32_u(ju)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(ju)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(ju)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	apQ = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(ju)<<3)))
	BF = apQ
	goto cq
sd:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	m7 = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(m7) >= m.MaxMem || !guarded && uint64(m7)|(m.MemSize.Load()-uint64(m7+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(m7)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(m7)+8)) = 3
	yP = 2
	goto bb
se:
	fB = int32(uint32(GK) >> 29)
	goto S
sk:
	GM = 15
	if qU&GM == GM {
		goto cT
	}
	if qU&1 == 0 {
		goto cT
	}
	goto cp
sj:
	w9 = 0
	fB = base.B2i32(base.B2i32(w6 != w9)^base.B2i32(hL < w9)|w7 == w9)
	goto S
si:
	w8 = 0
	fB = base.B2i32(base.B2i32(w6 != w8)^base.B2i32(hL < w8) == w8)
	goto S
sh:
	GL = 0
	fB = base.B2i32(w7 == GL) & base.B2i32(GK != GL)
	goto S
sg:
	fB = int32(uint32(w6) >> 28)
	goto S
sf:
	fB = int32(uint32(hL) >> 31)
	goto S
r4:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	m8 = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(m8) >= m.MaxMem || !guarded && uint64(m8)|(m.MemSize.Load()-uint64(m8+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(m8)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(m8)+8)) = 3
	ak = b + 144
	al = b + 224
	av = 2
	goto b
r5:
	fC = int32(uint32(GP) >> 29)
	goto R
sb:
	GR = 15
	if qV&GR == GR {
		goto bc
	}
	if qV&1 != 0 {
		goto sc
	}
	goto bc
sa:
	xd = 0
	fC = base.B2i32(base.B2i32(xa != xd)^base.B2i32(hM < xd)|xb == xd)
	goto R
r9:
	xc = 0
	fC = base.B2i32(base.B2i32(xa != xc)^base.B2i32(hM < xc) == xc)
	goto R
r8:
	GQ = 0
	fC = base.B2i32(xb == GQ) & base.B2i32(GP != GQ)
	goto R
r7:
	fC = int32(uint32(xa) >> 28)
	goto R
r6:
	fC = int32(uint32(hM) >> 31)
	goto R
r2:
	if c&538902528 != 0 {
		goto sl
	}
	GU = 31
	jw = int32(uint32(c)>>5) & GU
	if jw == GU {
		G = N
		goto cs
	}
	if guarded && uint64(e+base.I64_extend_i32_u(jw)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(jw)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(jw)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	apS = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(jw)<<3)))
	G = apS
	goto cs
sl:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	nb = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(nb) >= m.MaxMem || !guarded && uint64(nb)|(m.MemSize.Load()-uint64(nb+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(nb)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(nb)+8)) = 3
	ak = b + 144
	al = b + 224
	av = 2
	goto b
r3:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	nc = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(nc) >= m.MaxMem || !guarded && uint64(nc)|(m.MemSize.Load()-uint64(nc+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(nc)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(nc)+8)) = 3
	ak = b + 144
	al = b + 224
	av = 2
	goto b
ji:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	nd = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(nd) >= m.MaxMem || !guarded && uint64(nd)|(m.MemSize.Load()-uint64(nd+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(nd)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(nd)+8)) = 3
	l = 2
	goto a
jj:
	xe = 31
	GW = int32(uint32(c)>>16) & xe
	GX = base.I32_ctz(GW)
	afJ = GX & 3
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+225)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(afJ)
	Vx = e + 288
	ne = Vx + base.I64_extend_i32_u(int32(uint32(c)>>5)&xe)<<4
	if guarded && uint64(ne) >= m.MaxMem || !guarded && uint64(ne)|(m.MemSize.Load()-uint64(ne+16)) >= 1<<48 {
		panic(oob{})
	}
	tJ = *(*int64)(unsafe.Add(a, uint64(ne)+8))
	tK = *(*int64)(unsafe.Add(a, uint64(ne)))
	GY = 1
	bf = base.I64_extend_i32_u(int32(uint32(GW) >> (uint(GX+GY) % 32)))
	apT = int64(*(*uint8)(unsafe.Add(a, uint64(b)+224)))
	switch base.I32_wrap_i64(apT&3) - GY {
	case 0:
		goto sm
	case 1:
		goto sn
	case 2:
		goto so
	default:
	}
	*(*int64)(unsafe.Add(a, uint64(b)+144)) = tK
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = tJ
	if guarded && uint64(b+144+bf) >= m.MaxMem || !guarded && uint64(b+144+bf)|(m.MemSize.Load()-uint64(b+144+bf+1)) >= 1<<48 {
		panic(oob{})
	}
	apU = int64(*(*uint8)(unsafe.Add(a, uint64(b+144+bf))))
	tL = apU
bw:
	nf = Vx + base.I64_extend_i32_u(c&xe)<<4
	if guarded && uint64(nf) >= m.MaxMem || !guarded && uint64(nf)|(m.MemSize.Load()-uint64(nf+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(nf)+8)) = 0
	*(*int64)(unsafe.Add(a, uint64(nf))) = tL
	l = 0
	goto a
so:
	*(*int64)(unsafe.Add(a, uint64(b)+144)) = tK
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = tJ
	if guarded && uint64(b+144+bf<<3) >= m.MaxMem || !guarded && uint64(b+144+bf<<3)|(m.MemSize.Load()-uint64(b+144+bf<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	apX = *(*int64)(unsafe.Add(a, uint64(b+144+bf<<3)))
	tL = apX
	goto bw
sn:
	*(*int64)(unsafe.Add(a, uint64(b)+144)) = tK
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = tJ
	if guarded && uint64(b+144+bf<<2) >= m.MaxMem || !guarded && uint64(b+144+bf<<2)|(m.MemSize.Load()-uint64(b+144+bf<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	apW = int64(*(*uint32)(unsafe.Add(a, uint64(b+144+bf<<2))))
	tL = apW
	goto bw
sm:
	*(*int64)(unsafe.Add(a, uint64(b)+144)) = tK
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = tJ
	if guarded && uint64(b+144+bf<<1) >= m.MaxMem || !guarded && uint64(b+144+bf<<1)|(m.MemSize.Load()-uint64(b+144+bf<<1+2)) >= 1<<48 {
		panic(oob{})
	}
	apV = int64(*(*uint16)(unsafe.Add(a, uint64(b+144+bf<<1))))
	tL = apV
	goto bw
jg:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+152)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+144)) = tN
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+160)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = tM
	e2 = b + 144
	e3 = 3
	if guarded && uint64(e2+bg<<(uint(e3)%64)) >= m.MaxMem || !guarded && uint64(e2+bg<<(uint(e3)%64))|(m.MemSize.Load()-uint64(e2+bg<<(uint(e3)%64)+8)) >= 1<<48 {
		panic(oob{})
	}
	ap8 = *(*int64)(unsafe.Add(a, uint64(e2+bg<<(uint(e3)%64))))
	if guarded && uint64(L) >= m.MaxMem || !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+8)) >= 1<<48 {
		panic(oob{})
	}
	ap9 = *(*int64)(unsafe.Add(a, uint64(L)))
	if !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+16)) >= 1<<48 {
		panic(oob{})
	}
	aqa = *(*int64)(unsafe.Add(a, uint64(L)+8))
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = aqa
	*(*int64)(unsafe.Add(a, uint64(b)+144)) = ap9
	if guarded && uint64(e2+bh<<(uint(e3)%64)) >= m.MaxMem || !guarded && uint64(e2+bh<<(uint(e3)%64))|(m.MemSize.Load()-uint64(e2+bh<<(uint(e3)%64)+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e2+bh<<(uint(e3)%64)))) = ap8
	aqb = *(*int64)(unsafe.Add(a, uint64(b)+152))
	aqc = *(*int64)(unsafe.Add(a, uint64(b)+144))
	tO = aqb
	tP = aqc
	goto bg
jf:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+232)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+224)) = tN
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+240)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+232)) = tM
	e0 = b + 224
	e1 = 2
	if guarded && uint64(e0+bg<<(uint(e1)%64)) >= m.MaxMem || !guarded && uint64(e0+bg<<(uint(e1)%64))|(m.MemSize.Load()-uint64(e0+bg<<(uint(e1)%64)+4)) >= 1<<48 {
		panic(oob{})
	}
	af2 = *(*int32)(unsafe.Add(a, uint64(e0+bg<<(uint(e1)%64))))
	if guarded && uint64(L) >= m.MaxMem || !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+8)) >= 1<<48 {
		panic(oob{})
	}
	ap4 = *(*int64)(unsafe.Add(a, uint64(L)))
	if !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+16)) >= 1<<48 {
		panic(oob{})
	}
	ap5 = *(*int64)(unsafe.Add(a, uint64(L)+8))
	*(*int64)(unsafe.Add(a, uint64(b)+232)) = ap5
	*(*int64)(unsafe.Add(a, uint64(b)+224)) = ap4
	if guarded && uint64(e0+bh<<(uint(e1)%64)) >= m.MaxMem || !guarded && uint64(e0+bh<<(uint(e1)%64))|(m.MemSize.Load()-uint64(e0+bh<<(uint(e1)%64)+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e0+bh<<(uint(e1)%64)))) = af2
	ap6 = *(*int64)(unsafe.Add(a, uint64(b)+232))
	ap7 = *(*int64)(unsafe.Add(a, uint64(b)+224))
	tO = ap6
	tP = ap7
	goto bg
je:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+216)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+208)) = tN
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+224)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+216)) = tM
	eY = b + 208
	eZ = 1
	if guarded && uint64(eY+bg<<(uint(eZ)%64)) >= m.MaxMem || !guarded && uint64(eY+bg<<(uint(eZ)%64))|(m.MemSize.Load()-uint64(eY+bg<<(uint(eZ)%64)+2)) >= 1<<48 {
		panic(oob{})
	}
	af1 = int32(*(*uint16)(unsafe.Add(a, uint64(eY+bg<<(uint(eZ)%64)))))
	if guarded && uint64(L) >= m.MaxMem || !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+8)) >= 1<<48 {
		panic(oob{})
	}
	ap0 = *(*int64)(unsafe.Add(a, uint64(L)))
	if !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+16)) >= 1<<48 {
		panic(oob{})
	}
	ap1 = *(*int64)(unsafe.Add(a, uint64(L)+8))
	*(*int64)(unsafe.Add(a, uint64(b)+216)) = ap1
	*(*int64)(unsafe.Add(a, uint64(b)+208)) = ap0
	if guarded && uint64(eY+bh<<(uint(eZ)%64)) >= m.MaxMem || !guarded && uint64(eY+bh<<(uint(eZ)%64))|(m.MemSize.Load()-uint64(eY+bh<<(uint(eZ)%64)+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(eY+bh<<(uint(eZ)%64)))) = uint16(af1)
	ap2 = *(*int64)(unsafe.Add(a, uint64(b)+216))
	ap3 = *(*int64)(unsafe.Add(a, uint64(b)+208))
	tO = ap2
	tP = ap3
	goto bg
sp:
	if c&790660096 == 771751936 {
		goto sq
	}
	if c&267912192 == 251659264 {
		goto sr
	}
	if c&253819904 == 236985344 {
		goto ss
	}
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	nW = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(nW) >= m.MaxMem || !guarded && uint64(nW)|(m.MemSize.Load()-uint64(nW+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(nW)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(nW)+8)) = 3
	ai = l0
	aW = b
	aT = 2
	goto c
ja:
	if GZ != 234881024 {
		goto sp
	}
	if c&12582912 != 0 {
		goto st
	}
	ir = 0
	if guarded && uint64(b+200) >= m.MaxMem || !guarded && uint64(b+200)|(m.MemSize.Load()-uint64(b+200+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+200))) = ir
	if guarded && uint64(b+192) >= m.MaxMem || !guarded && uint64(b+192)|(m.MemSize.Load()-uint64(b+192+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+192))) = ir
	if guarded && uint64(b+184) >= m.MaxMem || !guarded && uint64(b+184)|(m.MemSize.Load()-uint64(b+184+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+184))) = ir
	if guarded && uint64(b+176) >= m.MaxMem || !guarded && uint64(b+176)|(m.MemSize.Load()-uint64(b+176+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+176))) = ir
	if guarded && uint64(b+168) >= m.MaxMem || !guarded && uint64(b+168)|(m.MemSize.Load()-uint64(b+168+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+168))) = ir
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+168)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+160)) = ir
	gs = e + 288
	qZ = int32(uint32(c) >> 5)
	nj = gs + base.I64_extend_i32_u(qZ&31)<<4
	if guarded && uint64(nj) >= m.MaxMem || !guarded && uint64(nj)|(m.MemSize.Load()-uint64(nj+16)) >= 1<<48 {
		panic(oob{})
	}
	aqd = *(*int64)(unsafe.Add(a, uint64(nj)+8))
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = aqd
	aqe = *(*int64)(unsafe.Add(a, uint64(nj)))
	*(*int64)(unsafe.Add(a, uint64(b)+144)) = aqe
	q0 = int32(uint32(c)>>13) & 3
	if q0 == 0 {
		goto bx
	}
	G1 = 1
	nk = gs + base.I64_extend_i32_u((qZ+G1)&31)<<4
	if guarded && uint64(nk) >= m.MaxMem || !guarded && uint64(nk)|(m.MemSize.Load()-uint64(nk+16)) >= 1<<48 {
		panic(oob{})
	}
	aqf = *(*int64)(unsafe.Add(a, uint64(nk)+8))
	*(*int64)(unsafe.Add(a, uint64(b)+168)) = aqf
	aqg = *(*int64)(unsafe.Add(a, uint64(nk)))
	*(*int64)(unsafe.Add(a, uint64(b)+160)) = aqg
	if q0 == G1 {
		goto bx
	}
	nl = gs + base.I64_extend_i32_u((qZ+2)&31)<<4
	if guarded && uint64(nl) >= m.MaxMem || !guarded && uint64(nl)|(m.MemSize.Load()-uint64(nl+16)) >= 1<<48 {
		panic(oob{})
	}
	aqh = *(*int64)(unsafe.Add(a, uint64(nl)+8))
	*(*int64)(unsafe.Add(a, uint64(b)+184)) = aqh
	aqi = *(*int64)(unsafe.Add(a, uint64(nl)))
	*(*int64)(unsafe.Add(a, uint64(b)+176)) = aqi
	if q0 != 3 {
		goto bx
	}
	nm = gs + base.I64_extend_i32_u((qZ+3)&31)<<4
	if guarded && uint64(nm) >= m.MaxMem || !guarded && uint64(nm)|(m.MemSize.Load()-uint64(nm+16)) >= 1<<48 {
		panic(oob{})
	}
	aqj = *(*int64)(unsafe.Add(a, uint64(nm)+8))
	*(*int64)(unsafe.Add(a, uint64(b)+200)) = aqj
	aqk = *(*int64)(unsafe.Add(a, uint64(nm)))
	*(*int64)(unsafe.Add(a, uint64(b)+192)) = aqk
bx:
	G2 = 31
	nn = gs + base.I64_extend_i32_u(int32(uint32(c)>>16)&G2)<<4
	if guarded && uint64(nn) >= m.MaxMem || !guarded && uint64(nn)|(m.MemSize.Load()-uint64(nn+16)) >= 1<<48 {
		panic(oob{})
	}
	aO = *(*int64)(unsafe.Add(a, uint64(nn)+8))
	cm = *(*int64)(unsafe.Add(a, uint64(nn)))
	G3 = c & G2
	if c&4096 != 0 {
		goto iF
	}
	KI = 0
	KJ = K
	KK = K
	KL = K
	KM = K
	KN = K
	KO = K
	KP = K
	KQ = K
	KR = K
	KS = K
	KT = K
	KU = K
	KV = K
	KW = K
	KX = K
	goto cw
st:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	ni = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(ni) >= m.MaxMem || !guarded && uint64(ni)|(m.MemSize.Load()-uint64(ni+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ni)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(ni)+8)) = 3
	l = 2
	goto a
su:
	Ac = e + 288
	G6 = 31
	VB = 4
	np = Ac + base.I64_extend_i32_u(int32(uint32(c)>>16)&G6)<<(uint(VB)%64)
	if guarded && uint64(np) >= m.MaxMem || !guarded && uint64(np)|(m.MemSize.Load()-uint64(np+16)) >= 1<<48 {
		panic(oob{})
	}
	tQ = *(*int64)(unsafe.Add(a, uint64(np)+8))
	tR = *(*int64)(unsafe.Add(a, uint64(np)))
	nq = Ac + base.I64_extend_i32_u(int32(uint32(c)>>5)&G6)<<(uint(VB)%64)
	if guarded && uint64(nq) >= m.MaxMem || !guarded && uint64(nq)|(m.MemSize.Load()-uint64(nq+16)) >= 1<<48 {
		panic(oob{})
	}
	tS = *(*int64)(unsafe.Add(a, uint64(nq)+8))
	tT = *(*int64)(unsafe.Add(a, uint64(nq)))
	switch base.I32_wrap_i64(base.I64_extend_i32_u(G4)&3) - 1 {
	case 0:
		goto sv
	case 1:
		goto sw
	case 2:
		goto sx
	default:
	}
	Ad = 0
	if guarded && uint64(b+152) >= m.MaxMem || !guarded && uint64(b+152)|(m.MemSize.Load()-uint64(b+152+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+152))) = Ad
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+152)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+144)) = Ad
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+240)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+232)) = tQ
	*(*int64)(unsafe.Add(a, uint64(b)+224)) = tR
	*(*int64)(unsafe.Add(a, uint64(b)+216)) = tS
	*(*int64)(unsafe.Add(a, uint64(b)+208)) = tT
	af3 = base.B2i32(1073741823 < uint32(c))
	if 1073741823 < uint32(c) {
		goto sy
	}
	is = 8
sz:
	VC = int64(uint64(is) >> 1)
	G7 = 2
	nr = base.I64_extend_i32_u(int32(uint32(dv&4) >> (uint(G7) % 32)))
	switch dv&3 - G7 {
	case 0:
		goto sA
	case 1:
		goto sB
	default:
	}
	if guarded {
		if uint64(b+144) >= m.MaxMem {
			panic(oob{})
		}
	}
	it = nr
	e4 = b + 144
	VD = is
sC:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	VE = b + 208 + it
	VF = it + (b + 224 - is)
	if uint64(it) < uint64(is) {
		goto sD
	}
	ns = VF
sE:
	if guarded && uint64(ns) >= m.MaxMem || !guarded && uint64(ns)|(m.MemSize.Load()-uint64(ns+1)) >= 1<<48 {
		panic(oob{})
	}
	af4 = int32(*(*uint8)(unsafe.Add(a, uint64(ns))))
	if !guarded && uint64(e4)|(m.MemSize.Load()-uint64(e4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e4))) = uint8(af4)
	if uint64(it+2) < uint64(is) {
		goto sF
	}
	nt = VF
sG:
	iu = 2
	if guarded && uint64(nt+iu) >= m.MaxMem || !guarded && uint64(nt+iu)|(m.MemSize.Load()-uint64(nt+iu+1)) >= 1<<48 {
		panic(oob{})
	}
	af5 = int32(*(*uint8)(unsafe.Add(a, uint64(nt+iu))))
	if !guarded && uint64(e4+1)|(m.MemSize.Load()-uint64(e4+1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e4+1))) = uint8(af5)
	VG = VD - iu
	if VG != 0 {
		it = it + 4
		e4 = e4 + iu
		VD = VG
		goto sC
	}
cU:
	age = int32(*(*uint8)(unsafe.Add(a, uint64(b)+144)))
	agf = int32(*(*uint8)(unsafe.Add(a, uint64(b)+145)))
	q1 = 8
	agg = int32(*(*uint8)(unsafe.Add(a, uint64(b)+147)))
	q2 = 24
	agh = int32(*(*uint8)(unsafe.Add(a, uint64(b)+146)))
	q3 = 16
	agi = int32(*(*uint8)(unsafe.Add(a, uint64(b)+148)))
	agj = int32(*(*uint8)(unsafe.Add(a, uint64(b)+149)))
	agk = int32(*(*uint8)(unsafe.Add(a, uint64(b)+151)))
	agl = int32(*(*uint8)(unsafe.Add(a, uint64(b)+150)))
	VK = 32
	agm = int32(*(*uint8)(unsafe.Add(a, uint64(b)+152)))
	agn = int32(*(*uint8)(unsafe.Add(a, uint64(b)+153)))
	ago = int32(*(*uint8)(unsafe.Add(a, uint64(b)+155)))
	agp = int32(*(*uint8)(unsafe.Add(a, uint64(b)+154)))
	agq = int32(*(*uint8)(unsafe.Add(a, uint64(b)+156)))
	agr = int32(*(*uint8)(unsafe.Add(a, uint64(b)+157)))
	ags = int32(*(*uint8)(unsafe.Add(a, uint64(b)+159)))
	agt = int32(*(*uint8)(unsafe.Add(a, uint64(b)+158)))
	t6 = base.I64_extend_i32_u(age|agf<<(uint(q1)%32)|(agg<<(uint(q2)%32)|agh<<(uint(q3)%32))) | base.I64_extend_i32_u(agi|agj<<(uint(q1)%32)|(agk<<(uint(q2)%32)|agl<<(uint(q3)%32)))<<(uint(VK)%64)
	t7 = base.I64_extend_i32_u(agm|agn<<(uint(q1)%32)|(ago<<(uint(q2)%32)|agp<<(uint(q3)%32))) | base.I64_extend_i32_u(agq|agr<<(uint(q1)%32)|(ags<<(uint(q2)%32)|agt<<(uint(q3)%32)))<<(uint(VK)%64)
by:
	nO = Ac + base.I64_extend_i32_u(c&31)<<4
	if 1073741823 < uint32(c) {
		goto sH
	}
	Wn = 0
sI:
	if guarded && uint64(nO) >= m.MaxMem || !guarded && uint64(nO)|(m.MemSize.Load()-uint64(nO+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(nO)+8)) = Wn
	*(*int64)(unsafe.Add(a, uint64(nO))) = t6
	cW = l0
	cX = b
	goto j
jb:
	G4 = int32(uint32(c) >> 22)
	G5 = 3
	if base.B2i32(G4&G5 != G5)|base.B2i32(1073741823 < uint32(c)) != 0 {
		goto su
	}
	goto jc
sx:
	t3 = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+152)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+144)) = t3
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+160)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = t3
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+240)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+232)) = tQ
	*(*int64)(unsafe.Add(a, uint64(b)+224)) = tR
	*(*int64)(unsafe.Add(a, uint64(b)+216)) = tS
	*(*int64)(unsafe.Add(a, uint64(b)+208)) = tT
	agS = base.B2i32(1073741823 < uint32(c))
	Hc = 2
	t4 = base.I64_extend_i32_u(int32(uint32(dv&4) >> (uint(Hc) % 32)))
	switch dv&3 - Hc {
	case 0:
		goto sJ
	case 1:
		goto sK
	default:
	}
	if 1073741823 < uint32(c) {
		goto sL
	}
	fb = 1
sM:
	if 1073741824 <= uint32(c) {
		goto sN
	}
	iz = N
sO:
	if fb&1 == 0 {
		goto cV
	}
	iA = 3
	Av = iz<<1 | t4
	if uint64(Av) < uint64(fb) {
		goto sP
	}
	nN = b + 224 + (Av-fb)<<(uint(iA)%64)
sQ:
	if guarded && uint64(nN) >= m.MaxMem || !guarded && uint64(nN)|(m.MemSize.Load()-uint64(nN+8)) >= 1<<48 {
		panic(oob{})
	}
	aqv = *(*int64)(unsafe.Add(a, uint64(nN)))
	if guarded && uint64(b+144+iz<<(uint(iA)%64)) >= m.MaxMem || !guarded && uint64(b+144+iz<<(uint(iA)%64))|(m.MemSize.Load()-uint64(b+144+iz<<(uint(iA)%64)+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144+iz<<(uint(iA)%64)))) = aqv
cV:
	aqy = *(*int64)(unsafe.Add(a, uint64(b)+144))
	aqz = *(*int64)(unsafe.Add(a, uint64(b)+152))
	t6 = aqy
	t7 = aqz
	goto by
sw:
	nD = b - -64
	Ha = base.B2i32(1073741823 < uint32(c))
	t0 = 0
	Ak = m.G0
	D = Ak - 48
	m.G0 = D
	if guarded && uint64(D+40) >= m.MaxMem || !guarded && uint64(D+40)|(m.MemSize.Load()-uint64(D+40+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(D+40))) = t0
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(D)+24)) = tQ
	*(*int64)(unsafe.Add(a, uint64(D)+16)) = tR
	*(*int64)(unsafe.Add(a, uint64(D)+8)) = tS
	*(*int64)(unsafe.Add(a, uint64(D))) = tT
	*(*int64)(unsafe.Add(a, uint64(D)+32)) = t0
	xf = Ha & 1
	if xf != 0 {
		goto sR
	}
	dV = 2
sS:
	Hb = 2
	nE = base.I64_extend_i32_u(int32(uint32(dv&4) >> (uint(Hb) % 32)))
	switch dv&3 - Hb {
	case 0:
		goto sT
	case 1:
		goto sU
	default:
	}
	Wa = 2
	Wb = nE << (uint(Wa) % 64)
	if guarded {
		if uint64(D+32) >= m.MaxMem {
			panic(oob{})
		}
	}
	Aq = D
	Ar = D + 16 - dV<<(uint(Wa)%64)
	fa = D + 32
	t2 = nE
	Wc = dV
sV:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Wd = Aq + Wb
	We = Ar + Wb
	if uint64(t2) < uint64(dV) {
		goto sW
	}
	nH = We
sX:
	if guarded && uint64(nH) >= m.MaxMem || !guarded && uint64(nH)|(m.MemSize.Load()-uint64(nH+4)) >= 1<<48 {
		panic(oob{})
	}
	agQ = *(*int32)(unsafe.Add(a, uint64(nH)))
	if !guarded && uint64(fa)|(m.MemSize.Load()-uint64(fa+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(fa))) = agQ
	if uint64(t2+2) < uint64(dV) {
		goto sY
	}
	nI = We
sZ:
	nJ = 8
	if guarded && uint64(nI+nJ) >= m.MaxMem || !guarded && uint64(nI+nJ)|(m.MemSize.Load()-uint64(nI+nJ+4)) >= 1<<48 {
		panic(oob{})
	}
	agR = *(*int32)(unsafe.Add(a, uint64(nI+nJ)))
	if !guarded && uint64(fa+4)|(m.MemSize.Load()-uint64(fa+4+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(fa+4))) = agR
	Wf = 16
	Wg = Wc - 2
	if Wg != 0 {
		Aq = Aq + Wf
		Ar = Ar + Wf
		fa = fa + nJ
		t2 = t2 + 4
		Wc = Wg
		goto sV
	}
aK:
	aqp = *(*int64)(unsafe.Add(a, uint64(D)+40))
	if guarded && uint64(nD) >= m.MaxMem || !guarded && uint64(nD)|(m.MemSize.Load()-uint64(nD+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(nD)+8)) = aqp
	aqq = *(*int64)(unsafe.Add(a, uint64(D)+32))
	*(*int64)(unsafe.Add(a, uint64(nD))) = aqq
	m.G0 = D + 48
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+72)) >= 1<<48 {
		panic(oob{})
	}
	aqr = *(*int64)(unsafe.Add(a, uint64(b)+64))
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+80)) >= 1<<48 {
		panic(oob{})
	}
	aqs = *(*int64)(unsafe.Add(a, uint64(b)+72))
	t6 = aqr
	t7 = aqs
	goto by
sv:
	VL = 48
	nw = b + VL
	Ag = 0
	tU = m.G0
	ac = tU - VL
	m.G0 = ac
	if guarded && uint64(ac+40) >= m.MaxMem || !guarded && uint64(ac+40)|(m.MemSize.Load()-uint64(ac+40+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ac+40))) = Ag
	if guarded && uint64(ac) >= m.MaxMem || !guarded && uint64(ac)|(m.MemSize.Load()-uint64(ac+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ac)+24)) = tQ
	*(*int64)(unsafe.Add(a, uint64(ac)+16)) = tR
	*(*int64)(unsafe.Add(a, uint64(ac)+8)) = tS
	*(*int64)(unsafe.Add(a, uint64(ac))) = tT
	*(*int64)(unsafe.Add(a, uint64(ac)+32)) = Ag
	G8 = base.B2i32(1073741823 < uint32(c)) & 1
	if G8 != 0 {
		goto s0
	}
	nx = 4
s1:
	VM = int64(uint64(nx) >> 1)
	G9 = 2
	tV = base.I64_extend_i32_u(int32(uint32(dv&4) >> (uint(G9) % 32)))
	switch dv&3 - G9 {
	case 0:
		goto s2
	case 1:
		goto s3
	default:
	}
	VN = 1
	VO = tV << (uint(VN) % 64)
	VP = nx << (uint(VN) % 64)
	if guarded {
		if uint64(tU)+uint64(_consts[2]) >= m.MaxMem {
			panic(oob{})
		}
	}
	tW = 0
	tX = VO | ac
	tY = ac + 16 + (VO - VP)
s4:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	iw = ac + 32 + tW
	VQ = tW + tV
	if uint64(VQ) < uint64(nx) {
		goto s5
	}
	ny = tY
s6:
	if guarded && uint64(ny) >= m.MaxMem || !guarded && uint64(ny)|(m.MemSize.Load()-uint64(ny+2)) >= 1<<48 {
		panic(oob{})
	}
	agu = int32(*(*uint16)(unsafe.Add(a, uint64(ny))))
	if !guarded && uint64(iw)|(m.MemSize.Load()-uint64(iw+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(iw))) = uint16(agu)
	tZ = 2
	if uint64(VQ+tZ) < uint64(nx) {
		goto s7
	}
	nz = tY
s8:
	nA = 4
	if guarded && uint64(nz+nA) >= m.MaxMem || !guarded && uint64(nz+nA)|(m.MemSize.Load()-uint64(nz+nA+2)) >= 1<<48 {
		panic(oob{})
	}
	agv = int32(*(*uint16)(unsafe.Add(a, uint64(nz+nA))))
	if !guarded && uint64(iw+tZ)|(m.MemSize.Load()-uint64(iw+tZ+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(iw+tZ))) = uint16(agv)
	VR = 8
	VS = tW + nA
	if VP != VS {
		tW = VS
		tX = tX + VR
		tY = tY + VR
		goto s4
	}
cW:
	aql = *(*int64)(unsafe.Add(a, uint64(ac)+40))
	if guarded && uint64(nw) >= m.MaxMem || !guarded && uint64(nw)|(m.MemSize.Load()-uint64(nw+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(nw)+8)) = aql
	aqm = *(*int64)(unsafe.Add(a, uint64(ac)+32))
	*(*int64)(unsafe.Add(a, uint64(nw))) = aqm
	m.G0 = ac + 48
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+56)) >= 1<<48 {
		panic(oob{})
	}
	aqn = *(*int64)(unsafe.Add(a, uint64(b)+48))
	aqo = *(*int64)(unsafe.Add(a, uint64(b)+56))
	t6 = aqn
	t7 = aqo
	goto by
sy:
	is = 16
	goto sz
sB:
	if 1073741823 < uint32(c) {
		goto s9
	}
	VI = 2
ta:
	Ae = nr << (uint(VI) % 64)
	if guarded {
		if uint64(Ae|(b+208)) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(sV)+uint64(_consts[45]) >= m.MaxMem {
			panic(oob{})
		}
	}
	e5 = Ae | (b + 208)
	dQ = b + 224 | Ae
	Af = Ad
tb:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	co = b + 144 + Af
	if !guarded && uint64(e5)|(m.MemSize.Load()-uint64(e5+1)) >= 1<<48 {
		panic(oob{})
	}
	aga = int32(*(*uint8)(unsafe.Add(a, uint64(e5))))
	if !guarded && uint64(co)|(m.MemSize.Load()-uint64(co+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(co))) = uint8(aga)
	dR = 1
	if guarded && uint64(dQ) >= m.MaxMem || !guarded && uint64(dQ)|(m.MemSize.Load()-uint64(dQ+1)) >= 1<<48 {
		panic(oob{})
	}
	agb = int32(*(*uint8)(unsafe.Add(a, uint64(dQ))))
	if !guarded && uint64(co+dR)|(m.MemSize.Load()-uint64(co+dR+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(co+dR))) = uint8(agb)
	nv = 2
	if !guarded && uint64(e5+dR)|(m.MemSize.Load()-uint64(e5+dR+1)) >= 1<<48 {
		panic(oob{})
	}
	agc = int32(*(*uint8)(unsafe.Add(a, uint64(e5+dR))))
	if !guarded && uint64(co+nv)|(m.MemSize.Load()-uint64(co+nv+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(co+nv))) = uint8(agc)
	if !guarded && uint64(dQ+dR)|(m.MemSize.Load()-uint64(dQ+dR+1)) >= 1<<48 {
		panic(oob{})
	}
	agd = int32(*(*uint8)(unsafe.Add(a, uint64(dQ+dR))))
	if !guarded && uint64(co+3)|(m.MemSize.Load()-uint64(co+3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(co+3))) = uint8(agd)
	VJ = Af + 4
	if VC<<1 != VJ {
		e5 = e5 + nv
		dQ = dQ + nv
		Af = VJ
		goto tb
	}
	goto cU
sA:
	if guarded {
		if uint64(b+208|nr) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(sV)+uint64(_consts[45]) >= m.MaxMem {
			panic(oob{})
		}
	}
	nu = 0
tc:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	cn = b + 144 + nu
	iv = nu + (b + 208 | nr)
	if !guarded && uint64(iv)|(m.MemSize.Load()-uint64(iv+1)) >= 1<<48 {
		panic(oob{})
	}
	af6 = int32(*(*uint8)(unsafe.Add(a, uint64(iv))))
	if !guarded && uint64(cn)|(m.MemSize.Load()-uint64(cn+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cn))) = uint8(af6)
	gt = nu + (b + 224 | nr)
	if guarded && uint64(gt) >= m.MaxMem || !guarded && uint64(gt)|(m.MemSize.Load()-uint64(gt+1)) >= 1<<48 {
		panic(oob{})
	}
	af7 = int32(*(*uint8)(unsafe.Add(a, uint64(gt))))
	if !guarded && uint64(cn+1)|(m.MemSize.Load()-uint64(cn+1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cn+1))) = uint8(af7)
	dP = 2
	if !guarded && uint64(iv+dP)|(m.MemSize.Load()-uint64(iv+dP+1)) >= 1<<48 {
		panic(oob{})
	}
	af8 = int32(*(*uint8)(unsafe.Add(a, uint64(iv+dP))))
	if !guarded && uint64(cn+dP)|(m.MemSize.Load()-uint64(cn+dP+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cn+dP))) = uint8(af8)
	if !guarded && uint64(gt+dP)|(m.MemSize.Load()-uint64(gt+dP+1)) >= 1<<48 {
		panic(oob{})
	}
	af9 = int32(*(*uint8)(unsafe.Add(a, uint64(gt+dP))))
	if !guarded && uint64(cn+3)|(m.MemSize.Load()-uint64(cn+3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cn+3))) = uint8(af9)
	VH = nu + 4
	if VC<<1 != VH {
		nu = VH
		goto tc
	}
	goto cU
sD:
	ns = VE
	goto sE
sF:
	nt = VE
	goto sG
s9:
	VI = 3
	goto ta
s0:
	nx = 8
	goto s1
s3:
	VU = 2
	if G8 != 0 {
		goto td
	}
	VV = 1
te:
	Ai = tV << (uint(VV) % 64) << 1
	if guarded {
		if uint64(ac+Ai) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(tU)+uint64(_consts[2]) >= m.MaxMem {
			panic(oob{})
		}
	}
	dT = ac + 16 + Ai
	e6 = ac + Ai
	Aj = Ag
tf:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	cq = ac + 32 + Aj
	if !guarded && uint64(e6)|(m.MemSize.Load()-uint64(e6+2)) >= 1<<48 {
		panic(oob{})
	}
	agA = int32(*(*uint16)(unsafe.Add(a, uint64(e6))))
	if !guarded && uint64(cq)|(m.MemSize.Load()-uint64(cq+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(cq))) = uint16(agA)
	dU = 2
	if guarded && uint64(dT) >= m.MaxMem || !guarded && uint64(dT)|(m.MemSize.Load()-uint64(dT+2)) >= 1<<48 {
		panic(oob{})
	}
	agB = int32(*(*uint16)(unsafe.Add(a, uint64(dT))))
	if !guarded && uint64(cq+dU)|(m.MemSize.Load()-uint64(cq+dU+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(cq+dU))) = uint16(agB)
	nC = 4
	if !guarded && uint64(e6+dU)|(m.MemSize.Load()-uint64(e6+dU+2)) >= 1<<48 {
		panic(oob{})
	}
	agC = int32(*(*uint16)(unsafe.Add(a, uint64(e6+dU))))
	if !guarded && uint64(cq+nC)|(m.MemSize.Load()-uint64(cq+nC+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(cq+nC))) = uint16(agC)
	if !guarded && uint64(dT+dU)|(m.MemSize.Load()-uint64(dT+dU+2)) >= 1<<48 {
		panic(oob{})
	}
	agD = int32(*(*uint16)(unsafe.Add(a, uint64(dT+dU))))
	if !guarded && uint64(cq+6)|(m.MemSize.Load()-uint64(cq+6+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(cq+6))) = uint16(agD)
	VW = Aj + 8
	if VM<<(uint(VU)%64) != VW {
		dT = dT + nC
		e6 = e6 + nC
		Aj = VW
		goto tf
	}
	goto cW
s2:
	Ah = tV << 1
	if guarded {
		if uint64(Ah|ac) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(tU)+uint64(_consts[2]) >= m.MaxMem {
			panic(oob{})
		}
	}
	nB = 0
tg:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	cp = ac + 32 + nB
	ix = nB + (Ah | ac)
	if !guarded && uint64(ix)|(m.MemSize.Load()-uint64(ix+2)) >= 1<<48 {
		panic(oob{})
	}
	agw = int32(*(*uint16)(unsafe.Add(a, uint64(ix))))
	if !guarded && uint64(cp)|(m.MemSize.Load()-uint64(cp+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(cp))) = uint16(agw)
	gu = nB + (Ah | (ac + 16))
	if guarded && uint64(gu) >= m.MaxMem || !guarded && uint64(gu)|(m.MemSize.Load()-uint64(gu+2)) >= 1<<48 {
		panic(oob{})
	}
	agx = int32(*(*uint16)(unsafe.Add(a, uint64(gu))))
	if !guarded && uint64(cp+2)|(m.MemSize.Load()-uint64(cp+2+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(cp+2))) = uint16(agx)
	dS = 4
	if !guarded && uint64(ix+dS)|(m.MemSize.Load()-uint64(ix+dS+2)) >= 1<<48 {
		panic(oob{})
	}
	agy = int32(*(*uint16)(unsafe.Add(a, uint64(ix+dS))))
	if !guarded && uint64(cp+dS)|(m.MemSize.Load()-uint64(cp+dS+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(cp+dS))) = uint16(agy)
	if !guarded && uint64(gu+dS)|(m.MemSize.Load()-uint64(gu+dS+2)) >= 1<<48 {
		panic(oob{})
	}
	agz = int32(*(*uint16)(unsafe.Add(a, uint64(gu+dS))))
	if !guarded && uint64(cp+6)|(m.MemSize.Load()-uint64(cp+6+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(cp+6))) = uint16(agz)
	VT = nB + 8
	if VM<<2 != VT {
		nB = VT
		goto tg
	}
	goto cW
s5:
	ny = tX
	goto s6
s7:
	nz = tX
	goto s8
td:
	VV = VU
	goto te
sR:
	dV = 4
	goto sS
sU:
	V4 = nE << (uint(base.I64_extend_i32_u(Ha)&1) % 64)
	if xf != 0 {
		goto th
	}
	Ap = t0
ti:
	if dV&2 == 0 {
		goto aK
	}
	gx = D + 32 + Ap<<3
	e9 = (Ap + V4) << 2
	if guarded && uint64(D+e9) >= m.MaxMem || !guarded && uint64(D+e9)|(m.MemSize.Load()-uint64(D+e9+4)) >= 1<<48 {
		panic(oob{})
	}
	agO = *(*int32)(unsafe.Add(a, uint64(D+e9)))
	if guarded && uint64(gx) >= m.MaxMem || !guarded && uint64(gx)|(m.MemSize.Load()-uint64(gx+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(gx))) = agO
	if guarded && uint64(D+16+e9) >= m.MaxMem || !guarded && uint64(D+16+e9)|(m.MemSize.Load()-uint64(D+16+e9+4)) >= 1<<48 {
		panic(oob{})
	}
	agP = *(*int32)(unsafe.Add(a, uint64(D+16+e9)))
	if !guarded && uint64(gx)|(m.MemSize.Load()-uint64(gx+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(gx)+4)) = agP
	goto aK
sT:
	VX = 0
	if xf != 0 {
		goto tj
	}
	Am = VX
tk:
	if dV&2 == 0 {
		goto aK
	}
	V3 = 2
	gw = D + 32 + Am<<(uint(V3)%64)
	e7 = (Am | nE) << (uint(V3) % 64)
	if guarded && uint64(D+e7) >= m.MaxMem || !guarded && uint64(D+e7)|(m.MemSize.Load()-uint64(D+e7+4)) >= 1<<48 {
		panic(oob{})
	}
	agI = *(*int32)(unsafe.Add(a, uint64(D+e7)))
	if guarded && uint64(gw) >= m.MaxMem || !guarded && uint64(gw)|(m.MemSize.Load()-uint64(gw+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(gw))) = agI
	if guarded && uint64(D+16+e7) >= m.MaxMem || !guarded && uint64(D+16+e7)|(m.MemSize.Load()-uint64(D+16+e7+4)) >= 1<<48 {
		panic(oob{})
	}
	agJ = *(*int32)(unsafe.Add(a, uint64(D+16+e7)))
	if !guarded && uint64(gw)|(m.MemSize.Load()-uint64(gw+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(gw)+4)) = agJ
	goto aK
tj:
	VY = 2
	VZ = 16
	Al = nE << (uint(VY) % 64)
	if guarded {
		if uint64(Al|D) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(Ak)+uint64(_consts[2]) >= m.MaxMem {
			panic(oob{})
		}
	}
	V0 = VX
	nF = 0
tl:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	cr = D + 32 + nF
	iy = nF + (Al | D)
	if !guarded && uint64(iy)|(m.MemSize.Load()-uint64(iy+4)) >= 1<<48 {
		panic(oob{})
	}
	agE = *(*int32)(unsafe.Add(a, uint64(iy)))
	if !guarded && uint64(cr)|(m.MemSize.Load()-uint64(cr+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(cr))) = agE
	t1 = 4
	gv = nF + (Al | (D + VZ))
	if guarded && uint64(gv) >= m.MaxMem || !guarded && uint64(gv)|(m.MemSize.Load()-uint64(gv+4)) >= 1<<48 {
		panic(oob{})
	}
	agF = *(*int32)(unsafe.Add(a, uint64(gv)))
	if !guarded && uint64(cr+t1)|(m.MemSize.Load()-uint64(cr+t1+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(cr+t1))) = agF
	dW = 8
	if !guarded && uint64(iy+dW)|(m.MemSize.Load()-uint64(iy+dW+4)) >= 1<<48 {
		panic(oob{})
	}
	agG = *(*int32)(unsafe.Add(a, uint64(iy+dW)))
	if !guarded && uint64(cr+dW)|(m.MemSize.Load()-uint64(cr+dW+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(cr+dW))) = agG
	if !guarded && uint64(gv+dW)|(m.MemSize.Load()-uint64(gv+dW+4)) >= 1<<48 {
		panic(oob{})
	}
	agH = *(*int32)(unsafe.Add(a, uint64(gv+dW)))
	if !guarded && uint64(cr+12)|(m.MemSize.Load()-uint64(cr+12+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(cr+12))) = agH
	V1 = V0 + t1
	V2 = nF + 16
	if dV<<(uint(VY)%64)&VZ != V2 {
		V0 = V1
		nF = V2
		goto tl
	}
	Am = V1
	goto tk
th:
	V5 = 2
	V6 = 16
	An = V4 << (uint(V5) % 64)
	if guarded {
		if uint64(D|An) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(Ak)+uint64(_consts[2]) >= m.MaxMem {
			panic(oob{})
		}
	}
	Ao = 0
	dX = D + V6 | An
	e8 = D | An
	V7 = t0
tm:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	cs = D + 32 + Ao
	if !guarded && uint64(e8)|(m.MemSize.Load()-uint64(e8+4)) >= 1<<48 {
		panic(oob{})
	}
	agK = *(*int32)(unsafe.Add(a, uint64(e8)))
	if !guarded && uint64(cs)|(m.MemSize.Load()-uint64(cs+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(cs))) = agK
	dY = 4
	if guarded && uint64(dX) >= m.MaxMem || !guarded && uint64(dX)|(m.MemSize.Load()-uint64(dX+4)) >= 1<<48 {
		panic(oob{})
	}
	agL = *(*int32)(unsafe.Add(a, uint64(dX)))
	if !guarded && uint64(cs+dY)|(m.MemSize.Load()-uint64(cs+dY+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(cs+dY))) = agL
	nG = 8
	if !guarded && uint64(e8+dY)|(m.MemSize.Load()-uint64(e8+dY+4)) >= 1<<48 {
		panic(oob{})
	}
	agM = *(*int32)(unsafe.Add(a, uint64(e8+dY)))
	if !guarded && uint64(cs+nG)|(m.MemSize.Load()-uint64(cs+nG+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(cs+nG))) = agM
	if !guarded && uint64(dX+dY)|(m.MemSize.Load()-uint64(dX+dY+4)) >= 1<<48 {
		panic(oob{})
	}
	agN = *(*int32)(unsafe.Add(a, uint64(dX+dY)))
	if !guarded && uint64(cs+12)|(m.MemSize.Load()-uint64(cs+12+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(cs+12))) = agN
	V8 = V7 + 2
	V9 = Ao + 16
	if dV<<(uint(V5)%64)&V6 != V9 {
		Ao = V9
		dX = dX + nG
		e8 = e8 + nG
		V7 = V8
		goto tm
	}
	Ap = V8
	goto ti
sW:
	nH = Wd
	goto sX
sY:
	nI = Wd
	goto sZ
bz:
	*(*int64)(unsafe.Add(a, uint64(b)+144)) = Aw
	goto cV
cX:
	fd = t4 << 3
	if guarded && uint64(fd|(b+224)) >= m.MaxMem || !guarded && uint64(fd|(b+224))|(m.MemSize.Load()-uint64(fd|(b+224)+8)) >= 1<<48 {
		panic(oob{})
	}
	aqw = *(*int64)(unsafe.Add(a, uint64(fd|(b+224))))
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = aqw
	if guarded && uint64(b+208|fd) >= m.MaxMem || !guarded && uint64(b+208|fd)|(m.MemSize.Load()-uint64(b+208|fd+8)) >= 1<<48 {
		panic(oob{})
	}
	aqx = *(*int64)(unsafe.Add(a, uint64(b+208|fd)))
	Aw = aqx
	goto bz
sJ:
	if uint32(c) < 1073741824 {
		Aw = t3
		goto bz
	}
	goto cX
sK:
	if 1073741823 < uint32(c) {
		goto cX
	}
	Aw = t3
	goto bz
sL:
	fb = 2
	goto sM
sN:
	Wh = 3
	Wi = t4 << (uint(Wh) % 64)
	if guarded {
		if uint64(b+144) >= m.MaxMem {
			panic(oob{})
		}
	}
	fc = b + 144
	t5 = t4
	As = b + 224 - fb<<(uint(Wh)%64)
	At = b + 208
	Wj = N
tn:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Wk = At + Wi
	Wl = As + Wi
	if uint64(t5) < uint64(fb) {
		goto to
	}
	nK = Wl
tp:
	if guarded && uint64(nK) >= m.MaxMem || !guarded && uint64(nK)|(m.MemSize.Load()-uint64(nK+8)) >= 1<<48 {
		panic(oob{})
	}
	aqt = *(*int64)(unsafe.Add(a, uint64(nK)))
	if !guarded && uint64(fc)|(m.MemSize.Load()-uint64(fc+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(fc))) = aqt
	if uint64(t5+2) < uint64(fb) {
		goto tq
	}
	nL = Wl
tr:
	nM = 16
	if guarded && uint64(nL+nM) >= m.MaxMem || !guarded && uint64(nL+nM)|(m.MemSize.Load()-uint64(nL+nM+8)) >= 1<<48 {
		panic(oob{})
	}
	aqu = *(*int64)(unsafe.Add(a, uint64(nL+nM)))
	if !guarded && uint64(fc+8)|(m.MemSize.Load()-uint64(fc+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(fc+8))) = aqu
	Wm = 32
	Au = Wj + 2
	if fb&2 != Au {
		fc = fc + nM
		t5 = t5 + 4
		As = As + Wm
		At = At + Wm
		Wj = Au
		goto tn
	}
	iz = Au
	goto sO
to:
	nK = Wk
	goto tp
tq:
	nL = Wk
	goto tr
sP:
	nN = b + 208 + Av<<(uint(iA)%64)
	goto sQ
sH:
	Wn = t7
	goto sI
sq:
	if c&12582912 == 0 {
		goto ts
	}
tt:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	nP = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(nP) >= m.MaxMem || !guarded && uint64(nP)|(m.MemSize.Load()-uint64(nP+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(nP)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(nP)+8)) = 3
	ai = l0
	aW = b
	aT = 2
	goto c
tu:
	Ax = e + 288
	He = 31
	Wo = 4
	gy = Ax + base.I64_extend_i32_u(int32(uint32(c)>>5)&He)<<(uint(Wo)%64)
	if guarded && uint64(gy) >= m.MaxMem || !guarded && uint64(gy)|(m.MemSize.Load()-uint64(gy+8)) >= 1<<48 {
		panic(oob{})
	}
	aqA = *(*int64)(unsafe.Add(a, uint64(gy)))
	if !guarded && uint64(gy)|(m.MemSize.Load()-uint64(gy+16)) >= 1<<48 {
		panic(oob{})
	}
	aqB = *(*int64)(unsafe.Add(a, uint64(gy)+8))
	gz = Ax + base.I64_extend_i32_u(int32(uint32(c)>>16)&He)<<(uint(Wo)%64)
	if guarded && uint64(gz) >= m.MaxMem || !guarded && uint64(gz)|(m.MemSize.Load()-uint64(gz+8)) >= 1<<48 {
		panic(oob{})
	}
	aqC = *(*int64)(unsafe.Add(a, uint64(gz)))
	if !guarded && uint64(gz)|(m.MemSize.Load()-uint64(gz+16)) >= 1<<48 {
		panic(oob{})
	}
	aqD = *(*int64)(unsafe.Add(a, uint64(gz)+8))
	Ay = 0
	if guarded && uint64(b+152) >= m.MaxMem || !guarded && uint64(b+152)|(m.MemSize.Load()-uint64(b+152+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+152))) = Ay
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+152)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+144)) = Ay
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+240)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+232)) = aqD
	*(*int64)(unsafe.Add(a, uint64(b)+224)) = aqC
	*(*int64)(unsafe.Add(a, uint64(b)+216)) = aqB
	*(*int64)(unsafe.Add(a, uint64(b)+208)) = aqA
	agT = base.B2i32(1073741823 < uint32(c))
	if 1073741823 < uint32(c) {
		goto tv
	}
	Wp = 8
tw:
	if 1073741823 < uint32(c) {
		goto tx
	}
	jx = 8
ty:
	if guarded {
		if uint64(sV)+uint64(_consts[45]) >= m.MaxMem {
			panic(oob{})
		}
	}
	iB = Ay
	dw = Hd
tz:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	agU = base.B2i32(uint32(dw) < uint32(jx))
	if uint32(dw) < uint32(jx) {
		goto tA
	}
	nQ = b + 224
tB:
	if uint32(dw) < uint32(jx) {
		goto tC
	}
	jy = jx
tD:
	if guarded && uint64(nQ+base.I64_extend_i32_u(dw-jy)) >= m.MaxMem || !guarded && uint64(nQ+base.I64_extend_i32_u(dw-jy))|(m.MemSize.Load()-uint64(nQ+base.I64_extend_i32_u(dw-jy)+1)) >= 1<<48 {
		panic(oob{})
	}
	agV = int32(*(*uint8)(unsafe.Add(a, uint64(nQ+base.I64_extend_i32_u(dw-jy)))))
	if !guarded && uint64(b+144+iB)|(m.MemSize.Load()-uint64(b+144+iB+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b+144+iB))) = uint8(agV)
	if 14 < uint64(iB) {
		goto tE
	}
	Wq = iB + 1
	if uint64(Wq) < uint64(Wp) {
		iB = Wq
		dw = dw + 1
		goto tz
	}
tE:
	agW = int32(*(*uint8)(unsafe.Add(a, uint64(b)+152)))
	agX = int32(*(*uint8)(unsafe.Add(a, uint64(b)+153)))
	agY = int32(*(*uint8)(unsafe.Add(a, uint64(b)+155)))
	agZ = int32(*(*uint8)(unsafe.Add(a, uint64(b)+154)))
	ag0 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+156)))
	ag1 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+157)))
	ag2 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+159)))
	ag3 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+158)))
	gA = Ax + base.I64_extend_i32_u(c&31)<<4
	ag4 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+144)))
	ag5 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+145)))
	q4 = 8
	ag6 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+147)))
	q5 = 24
	ag7 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+146)))
	q6 = 16
	ag8 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+148)))
	ag9 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+149)))
	aha = int32(*(*uint8)(unsafe.Add(a, uint64(b)+151)))
	ahb = int32(*(*uint8)(unsafe.Add(a, uint64(b)+150)))
	Wr = 32
	if guarded && uint64(gA) >= m.MaxMem || !guarded && uint64(gA)|(m.MemSize.Load()-uint64(gA+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(gA))) = base.I64_extend_i32_u(ag4|ag5<<(uint(q4)%32)|(ag6<<(uint(q5)%32)|ag7<<(uint(q6)%32))) | base.I64_extend_i32_u(ag8|ag9<<(uint(q4)%32)|(aha<<(uint(q5)%32)|ahb<<(uint(q6)%32)))<<(uint(Wr)%64)
	Hf = 65535
	if 1073741823 < uint32(c) {
		goto tF
	}
	Ws = 0
tG:
	if !guarded && uint64(gA)|(m.MemSize.Load()-uint64(gA+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(gA)+8)) = Ws
	cW = l0
	cX = b
	goto j
ts:
	Hd = int32(uint32(c)>>11) & 15
	if base.B2i32(uint32(Hd) < 8)|base.B2i32(1073741823 < uint32(c)) != 0 {
		goto tu
	}
	goto tt
tv:
	Wp = 16
	goto tw
tx:
	jx = 16
	goto ty
tA:
	nQ = b + 208
	goto tB
tC:
	jy = 0
	goto tD
tF:
	Ws = base.I64_extend_i32_u((agW|agX<<(uint(q4)%32))&Hf|(agY<<(uint(q5)%32)|agZ<<(uint(q6)%32))) | base.I64_extend_i32_u((ag0|ag1<<(uint(q4)%32))&Hf|(ag2<<(uint(q5)%32)|ag3<<(uint(q6)%32)))<<(uint(Wr)%64)
	goto tG
sr:
	if c&2048 != 0 {
		goto tH
	}
	fe = b + 144
	xg = c & 536870912
	Hg = int32(uint32(xg) >> 29)
	jz = int32(uint32(c) >> 12)
	dx = int32(uint32(c)>>11)&224 | int32(uint32(c)>>5)&31
	aqE = m.G0
	k = aqE - 192
	m.G0 = k
	Wt = base.I64_extend_i32_u(dx)
	bx = Wt & 255
	Hh = 1
	switch int32(uint32(jz&14)>>(uint(Hh)%32)) - Hh {
	case 0:
		goto tI
	case 1:
		goto tJ
	case 2:
		goto tK
	case 3:
		goto tL
	case 4:
		goto tM
	case 5:
		goto tN
	case 6:
		goto tO
	default:
	}
	xh = 32
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+192)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(k)+191)) = uint8(xh)
	Hi = xh
	xi = xh
	Az = bx
tP:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Hj = xi << 1 & 126
	*(*uint8)(unsafe.Add(a, uint64(k)+191)) = uint8(Hj)
	Wu = Az<<(uint(base.I64_extend_i32_u(Hi))%64) | Az
	Hk = xi << 26 >> 25
	if 0 <= Hk {
		Hi = Hj
		xi = Hk
		Az = Wu
		goto tP
	}
	*(*int64)(unsafe.Add(a, uint64(k)+8)) = Wu
	by = k + 8
p:
	gB = by + 8
	ahc = 1
	if guarded && uint64(gB) >= m.MaxMem || !guarded && uint64(gB)|(m.MemSize.Load()-uint64(gB+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(gB))) = uint8(ahc)
	if guarded && uint64(by) >= m.MaxMem || !guarded && uint64(by)|(m.MemSize.Load()-uint64(by+8)) >= 1<<48 {
		panic(oob{})
	}
	aqF = *(*int64)(unsafe.Add(a, uint64(by)))
	if guarded && uint64(fe) >= m.MaxMem || !guarded && uint64(fe)|(m.MemSize.Load()-uint64(fe+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(fe))) = aqF
	if !guarded && uint64(gB)|(m.MemSize.Load()-uint64(gB+8)) >= 1<<48 {
		panic(oob{})
	}
	aqG = *(*int64)(unsafe.Add(a, uint64(gB)))
	if !guarded && uint64(b+152)|(m.MemSize.Load()-uint64(b+152+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+152))) = aqG
tQ:
	m.G0 = k + 192
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+153)) >= 1<<48 {
		panic(oob{})
	}
	ahd = int32(*(*uint8)(unsafe.Add(a, uint64(b)+152)))
	if ahd != 0 {
		goto tR
	}
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	nT = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(nT) >= m.MaxMem || !guarded && uint64(nT)|(m.MemSize.Load()-uint64(nT+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(nT)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(nT)+8)) = 3
	l = 2
	goto a
tH:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	nR = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(nR) >= m.MaxMem || !guarded && uint64(nR)|(m.MemSize.Load()-uint64(nR+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(nR)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(nR)+8)) = 3
	l = 2
	goto a
tO:
	if jz&1 == 0 {
		goto tS
	}
	if Hg&1 == 0 {
		goto tT
	}
	if base.B2i32(1073741823 < uint32(c))&1 == 0 {
		goto tU
	}
	WN = 56
	WO = 4611686018427387904
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+176)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(k)+168)) = bx<<48&17732923532771328 | ((0-int64(uint64(bx)>>6)&1)&4593671619917905920 | (bx<<(uint(WN)%64)&WO | Wt<<(uint(WN)%64)&int64(-9223372036854775807-1))) ^ WO
	by = k + 168
	goto p
tN:
	HA = 32
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+192)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(k)+191)) = uint8(HA)
	if jz&1 != 0 {
		goto tV
	}
	WA = bx<<8 | 255
tW:
	HB = 32
	xt = HA
	AF = WA
tX:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	HC = xt << 1 & 126
	*(*uint8)(unsafe.Add(a, uint64(k)+191)) = uint8(HC)
	WB = AF<<(uint(base.I64_extend_i32_u(HB))%64) | AF
	HD = xt << 26 >> 25
	if 0 <= HD {
		HB = HC
		xt = HD
		AF = WB
		goto tX
	}
	*(*int64)(unsafe.Add(a, uint64(k)+104)) = WB
	by = k + 104
	goto p
tM:
	xr = 16
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+192)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(k)+191)) = uint8(xr)
	Hx = xr
	xs = xr
	AE = bx << 8
tY:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Hy = xs << 1 & 126
	*(*uint8)(unsafe.Add(a, uint64(k)+191)) = uint8(Hy)
	Wz = AE<<(uint(base.I64_extend_i32_u(Hx))%64) | AE
	Hz = xs << 26 >> 25
	if 0 <= Hz {
		Hx = Hy
		xs = Hz
		AE = Wz
		goto tY
	}
	*(*int64)(unsafe.Add(a, uint64(k)+88)) = Wz
	by = k + 88
	goto p
tL:
	xp = 16
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+192)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(k)+191)) = uint8(xp)
	Hu = xp
	xq = xp
	AD = bx
tZ:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Hv = xq << 1 & 126
	*(*uint8)(unsafe.Add(a, uint64(k)+191)) = uint8(Hv)
	Wy = AD<<(uint(base.I64_extend_i32_u(Hu))%64) | AD
	Hw = xq << 26 >> 25
	if 0 <= Hw {
		Hu = Hv
		xq = Hw
		AD = Wy
		goto tZ
	}
	*(*int64)(unsafe.Add(a, uint64(k)+72)) = Wy
	by = k + 72
	goto p
tK:
	xn = 32
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+192)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(k)+191)) = uint8(xn)
	Hr = xn
	xo = xn
	AC = bx << 24
t0:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Hs = xo << 1 & 126
	*(*uint8)(unsafe.Add(a, uint64(k)+191)) = uint8(Hs)
	Wx = AC<<(uint(base.I64_extend_i32_u(Hr))%64) | AC
	Ht = xo << 26 >> 25
	if 0 <= Ht {
		Hr = Hs
		xo = Ht
		AC = Wx
		goto t0
	}
	*(*int64)(unsafe.Add(a, uint64(k)+56)) = Wx
	by = k + 56
	goto p
tJ:
	xl = 32
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+192)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(k)+191)) = uint8(xl)
	Ho = xl
	xm = xl
	AB = bx << 16
t1:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Hp = xm << 1 & 126
	*(*uint8)(unsafe.Add(a, uint64(k)+191)) = uint8(Hp)
	Ww = AB<<(uint(base.I64_extend_i32_u(Ho))%64) | AB
	Hq = xm << 26 >> 25
	if 0 <= Hq {
		Ho = Hp
		xm = Hq
		AB = Ww
		goto t1
	}
	*(*int64)(unsafe.Add(a, uint64(k)+40)) = Ww
	by = k + 40
	goto p
tI:
	xj = 32
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+192)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(k)+191)) = uint8(xj)
	Hl = xj
	xk = xj
	AA = bx << 8
t2:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Hm = xk << 1 & 126
	*(*uint8)(unsafe.Add(a, uint64(k)+191)) = uint8(Hm)
	Wv = AA<<(uint(base.I64_extend_i32_u(Hl))%64) | AA
	Hn = xk << 26 >> 25
	if 0 <= Hn {
		Hl = Hm
		xk = Hn
		AA = Wv
		goto t2
	}
	*(*int64)(unsafe.Add(a, uint64(k)+24)) = Wv
	by = k + 24
	goto p
tV:
	WA = bx<<16 | 65535
	goto tW
tS:
	if Hg&1 != 0 {
		goto t3
	}
	xu = 8
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+192)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(k)+191)) = uint8(xu)
	HE = xu
	xv = xu
	AG = bx
t4:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	HF = xv << 1 & 126
	*(*uint8)(unsafe.Add(a, uint64(k)+191)) = uint8(HF)
	WK = AG<<(uint(base.I64_extend_i32_u(HE))%64) | AG
	HG = xv << 26 >> 25
	if 0 <= HG {
		HE = HF
		xv = HG
		AG = WK
		goto t4
	}
	*(*int64)(unsafe.Add(a, uint64(k)+120)) = WK
	by = k + 120
	goto p
t3:
	if dx&2 != 0 {
		goto t5
	}
	WC = 0
t6:
	if dx&1 != 0 {
		goto t7
	}
	WD = 0
t8:
	if dx&4 != 0 {
		goto t9
	}
	WE = 0
ua:
	if dx&8 != 0 {
		goto ub
	}
	WF = 0
uc:
	if dx&16 != 0 {
		goto ud
	}
	WG = 0
ue:
	if dx&32 != 0 {
		goto uf
	}
	WH = 0
ug:
	if dx&64 != 0 {
		goto uh
	}
	WI = 0
ui:
	if base.I32_extend8_s(dx) < 0 {
		goto uj
	}
	WJ = 0
uk:
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+144)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(k)+136)) = WC | WD | WE | WF | WG | WH | WI | WJ
	by = k + 136
	goto p
t5:
	WC = 65280
	goto t6
t7:
	WD = 255
	goto t8
t9:
	WE = 16711680
	goto ua
ub:
	WF = 4278190080
	goto uc
ud:
	WG = 1095216660480
	goto ue
uf:
	WH = 280375465082880
	goto ug
uh:
	WI = 71776119061217280
	goto ui
uj:
	WJ = -72057594037927936
	goto uk
tT:
	xw = 32
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+192)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(k)+191)) = uint8(xw)
	HH = xw
	xx = xw
	AH = bx<<57>>63&1040187392 | (bx<<19&33030144 | bx<<24&3221225472) ^ 1073741824
ul:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	HI = xx << 1 & 126
	*(*uint8)(unsafe.Add(a, uint64(k)+191)) = uint8(HI)
	WL = AH<<(uint(base.I64_extend_i32_u(HH))%64) | AH
	HJ = xx << 26 >> 25
	if 0 <= HJ {
		HH = HI
		xx = HJ
		AH = WL
		goto ul
	}
	*(*int64)(unsafe.Add(a, uint64(k)+152)) = WL
	by = k + 152
	goto p
tU:
	WM = 0
	if guarded && uint64(fe) >= m.MaxMem || !guarded && uint64(fe)|(m.MemSize.Load()-uint64(fe+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(fe))) = WM
	if !guarded && uint64(b+152)|(m.MemSize.Load()-uint64(b+152+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+152))) = WM
	goto tQ
um:
	Bo = AI
	Bp = AJ
	Bq = t8 | WQ
	Br = t8 | WP
	goto be
cY:
	WS = t8 ^ (0 - base.I64_extend_i32_u(base.B2i32(xg != 0)&base.B2i32(uint32(HL) < 14)))
	aqH = *(*int64)(unsafe.Add(a, uint64(l1)))
	Bo = aqH
	Bp = base.I64_extend_i32_u(HK)
	Bq = WS
	Br = WS
	goto be
tR:
	HK = c & 31
	t8 = *(*int64)(unsafe.Add(a, uint64(b)+144))
	HL = jz & 15
	if 11 < uint32(HL) {
		goto cY
	}
	if jz&1 == 0 {
		goto cY
	}
	AI = *(*int64)(unsafe.Add(a, uint64(l1)))
	AJ = base.I64_extend_i32_u(HK)
	nS = AI + AJ<<4
	if guarded && uint64(nS) >= m.MaxMem || !guarded && uint64(nS)|(m.MemSize.Load()-uint64(nS+304)) >= 1<<48 {
		panic(oob{})
	}
	WP = *(*int64)(unsafe.Add(a, uint64(nS)+296))
	WQ = *(*int64)(unsafe.Add(a, uint64(nS)+288))
	if xg == 0 {
		goto um
	}
	WR = t8 ^ -1
	Bo = AI
	Bp = AJ
	Bq = WQ & WR
	Br = WR & WP
	goto be
ss:
	AK = e + 288
	xy = 31
	AL = 4
	gC = AK + base.I64_extend_i32_u(c&xy)<<(uint(AL)%64)
	if guarded && uint64(gC) >= m.MaxMem || !guarded && uint64(gC)|(m.MemSize.Load()-uint64(gC+16)) >= 1<<48 {
		panic(oob{})
	}
	t9 = *(*int64)(unsafe.Add(a, uint64(gC)+8))
	ua = *(*int64)(unsafe.Add(a, uint64(gC)))
	nU = AK + base.I64_extend_i32_u(int32(uint32(c)>>16)&xy)<<(uint(AL)%64)
	if guarded && uint64(nU) >= m.MaxMem || !guarded && uint64(nU)|(m.MemSize.Load()-uint64(nU+16)) >= 1<<48 {
		panic(oob{})
	}
	dZ = *(*int64)(unsafe.Add(a, uint64(nU)+8))
	d0 = *(*int64)(unsafe.Add(a, uint64(nU)))
	nV = AK + base.I64_extend_i32_u(int32(uint32(c)>>5)&xy)<<(uint(AL)%64)
	if guarded && uint64(nV) >= m.MaxMem || !guarded && uint64(nV)|(m.MemSize.Load()-uint64(nV+16)) >= 1<<48 {
		panic(oob{})
	}
	d1 = *(*int64)(unsafe.Add(a, uint64(nV)+8))
	d2 = *(*int64)(unsafe.Add(a, uint64(nV)))
	switch int32(uint32(c)>>27)&4 | int32(uint32(c)>>22)&3 - 1 {
	case 0:
		goto un
	case 1:
		goto uo
	case 2:
		goto up
	case 3:
		goto uq
	case 4:
		goto ur
	case 5:
		goto us
	case 6:
		goto ut
	default:
	}
	ff = d2 & d0
	fg = d1 & dZ
E:
	*(*int64)(unsafe.Add(a, uint64(gC))) = ff
	if c&1073741824 != 0 {
		goto uu
	}
	WV = 0
uv:
	*(*int64)(unsafe.Add(a, uint64(gC)+8)) = WV
	cW = l0
	cX = b
	goto j
ut:
	ff = (d2^ua)&d0 ^ d2
	fg = (d1^t9)&dZ ^ d1
	goto E
us:
	ff = (d2^ua)&d0 ^ ua
	fg = (d1^t9)&dZ ^ t9
	goto E
ur:
	ff = (d2^d0)&ua ^ d0
	fg = (d1^dZ)&t9 ^ dZ
	goto E
uq:
	ff = d2 ^ d0
	fg = d1 ^ dZ
	goto E
up:
	WU = -1
	ff = d2 | (d0 ^ WU)
	fg = d1 | (dZ ^ WU)
	goto E
uo:
	ff = d2 | d0
	fg = d1 | dZ
	goto E
un:
	WT = -1
	ff = d2 & (d0 ^ WT)
	fg = d1 & (dZ ^ WT)
	goto E
uu:
	WV = fg
	goto uv
i2:
	if c&12582912 == 0 {
		goto uw
	}
ux:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	nX = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(nX) >= m.MaxMem || !guarded && uint64(nX)|(m.MemSize.Load()-uint64(nX+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(nX)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(nX)+8)) = 3
	ai = l0
	aW = b
	aT = 2
	goto c
uy:
	xz = 31
	xA = c & xz
	q7 = int32(uint32(c)>>5) & xz
	switch int32(uint32(c)>>12)&xz - 4 {
	case 0:
		goto uz
	case 1:
		goto uA
	case 2:
		goto uB
	case 3:
		goto uC
	default:
	}
	n6 = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(n6) >= m.MaxMem || !guarded && uint64(n6)|(m.MemSize.Load()-uint64(n6+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(n6)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(n6)+8)) = 3
	ai = l0
	aW = b
	aT = 2
	goto c
uw:
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	ub = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	if guarded && uint64(ub) >= m.MaxMem || !guarded && uint64(ub)|(m.MemSize.Load()-uint64(ub+int64(_consts[46]))) >= 1<<48 {
		panic(oob{})
	}
	ahe = int32(*(*uint8)(unsafe.Add(a, uint64(ub)+uint64(_consts[42]))))
	if ahe&1 != 0 {
		goto uy
	}
	goto ux
aL:
	n5 = e + base.I64_extend_i32_u(xA)<<4
	if guarded && uint64(n5) >= m.MaxMem || !guarded && uint64(n5)|(m.MemSize.Load()-uint64(n5+304)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(n5)+296)) = ue
	*(*int64)(unsafe.Add(a, uint64(n5)+288)) = uf
	cW = l0
	cX = b
	goto j
uC:
	d4 = e + base.I64_extend_i32_u(q7)<<4
	if guarded && uint64(d4) >= m.MaxMem || !guarded && uint64(d4)|(m.MemSize.Load()-uint64(d4+300)) >= 1<<48 {
		panic(oob{})
	}
	yc = *(*int32)(unsafe.Add(a, uint64(d4)+296))
	en = 16
	J4 = base.I32_rotl(yc, en) ^ yc
	bX = 7
	bY = 16843009
	bZ = 27
	b0 = 1
	b1 = -16843010
	J5 = int32(uint32(J4)>>(uint(bX)%32))&bY*bZ ^ J4<<(uint(b0)%32)&b1
	rE = J5<<(uint(b0)%32)&b1 ^ int32(uint32(J5)>>(uint(bX)%32))&bY*bZ ^ yc
	rF = 8
	rG = 24
	J6 = base.I32_rotl(rE, rG)
	J7 = J6 ^ rE
	if !guarded && uint64(d4)|(m.MemSize.Load()-uint64(d4+304)) >= 1<<48 {
		panic(oob{})
	}
	yd = *(*int32)(unsafe.Add(a, uint64(d4)+300))
	J8 = base.I32_rotl(yd, en) ^ yd
	J9 = int32(uint32(J8)>>(uint(bX)%32))&bY*bZ ^ J8<<(uint(b0)%32)&b1
	rH = J9<<(uint(b0)%32)&b1 ^ int32(uint32(J9)>>(uint(bX)%32))&bY*bZ ^ yd
	Ka = base.I32_rotl(rH, rG)
	Kb = Ka ^ rH
	XX = 32
	ye = *(*int32)(unsafe.Add(a, uint64(d4)+288))
	Kc = base.I32_rotl(ye, en) ^ ye
	Kd = int32(uint32(Kc)>>(uint(bX)%32))&bY*bZ ^ Kc<<(uint(b0)%32)&b1
	rI = Kd<<(uint(b0)%32)&b1 ^ int32(uint32(Kd)>>(uint(bX)%32))&bY*bZ ^ ye
	Ke = base.I32_rotl(rI, rG)
	Kf = Ke ^ rI
	yf = *(*int32)(unsafe.Add(a, uint64(d4)+292))
	Kg = base.I32_rotl(yf, en) ^ yf
	Kh = int32(uint32(Kg)>>(uint(bX)%32))&bY*bZ ^ Kg<<(uint(b0)%32)&b1
	rJ = Kh<<(uint(b0)%32)&b1 ^ int32(uint32(Kh)>>(uint(bX)%32))&bY*bZ ^ yf
	Ki = base.I32_rotl(rJ, rG)
	Kj = Ki ^ rJ
	ue = base.I64_extend_i32_u(base.I32_rotl(rE, rF)^base.I32_rotl(rE, en)^J7<<(uint(b0)%32)&b1^int32(uint32(J7)>>(uint(bX)%32))&bY*bZ^J6) | base.I64_extend_i32_u(base.I32_rotl(rH, rF)^base.I32_rotl(rH, en)^Kb<<(uint(b0)%32)&b1^int32(uint32(Kb)>>(uint(bX)%32))&bY*bZ^Ka)<<(uint(XX)%64)
	uf = base.I64_extend_i32_u(base.I32_rotl(rI, rF)^base.I32_rotl(rI, en)^Kf<<(uint(b0)%32)&b1^int32(uint32(Kf)>>(uint(bX)%32))&bY*bZ^Ke) | base.I64_extend_i32_u(base.I32_rotl(rJ, rF)^base.I32_rotl(rJ, en)^Kj<<(uint(b0)%32)&b1^int32(uint32(Kj)>>(uint(bX)%32))&bY*bZ^Ki)<<(uint(XX)%64)
	goto aL
uB:
	d3 = e + base.I64_extend_i32_u(q7)<<4
	if guarded && uint64(d3) >= m.MaxMem || !guarded && uint64(d3)|(m.MemSize.Load()-uint64(d3+300)) >= 1<<48 {
		panic(oob{})
	}
	rs = *(*int32)(unsafe.Add(a, uint64(d3)+296))
	rt = 8
	ru = 16
	rv = 24
	JW = base.I32_rotl(rs, rv)
	JX = JW ^ rs
	rw = 1
	rx = -16843010
	ry = 7
	rz = 16843009
	rA = 27
	if !guarded && uint64(d3)|(m.MemSize.Load()-uint64(d3+304)) >= 1<<48 {
		panic(oob{})
	}
	rB = *(*int32)(unsafe.Add(a, uint64(d3)+300))
	JY = base.I32_rotl(rB, rv)
	JZ = JY ^ rB
	XW = 32
	rC = *(*int32)(unsafe.Add(a, uint64(d3)+288))
	J0 = base.I32_rotl(rC, rv)
	J1 = J0 ^ rC
	rD = *(*int32)(unsafe.Add(a, uint64(d3)+292))
	J2 = base.I32_rotl(rD, rv)
	J3 = J2 ^ rD
	ue = base.I64_extend_i32_u(base.I32_rotl(rs, rt)^base.I32_rotl(rs, ru)^JX<<(uint(rw)%32)&rx^int32(uint32(JX)>>(uint(ry)%32))&rz*rA^JW) | base.I64_extend_i32_u(base.I32_rotl(rB, rt)^base.I32_rotl(rB, ru)^JZ<<(uint(rw)%32)&rx^int32(uint32(JZ)>>(uint(ry)%32))&rz*rA^JY)<<(uint(XW)%64)
	uf = base.I64_extend_i32_u(base.I32_rotl(rC, rt)^base.I32_rotl(rC, ru)^J1<<(uint(rw)%32)&rx^int32(uint32(J1)>>(uint(ry)%32))&rz*rA^J0) | base.I64_extend_i32_u(base.I32_rotl(rD, rt)^base.I32_rotl(rD, ru)^J3<<(uint(rw)%32)&rx^int32(uint32(J3)>>(uint(ry)%32))&rz*rA^J2)<<(uint(XW)%64)
	goto aL
uA:
	Xr = e + 288
	Xs = 4
	n2 = Xr + base.I64_extend_i32_u(q7)<<(uint(Xs)%64)
	if guarded && uint64(n2) >= m.MaxMem || !guarded && uint64(n2)|(m.MemSize.Load()-uint64(n2+16)) >= 1<<48 {
		panic(oob{})
	}
	aqO = *(*int64)(unsafe.Add(a, uint64(n2)+8))
	n3 = Xr + base.I64_extend_i32_u(xA)<<(uint(Xs)%64)
	if guarded && uint64(n3) >= m.MaxMem || !guarded && uint64(n3)|(m.MemSize.Load()-uint64(n3+16)) >= 1<<48 {
		panic(oob{})
	}
	aqP = *(*int64)(unsafe.Add(a, uint64(n3)+8))
	AY = aqO ^ aqP
	xS = base.I32_wrap_i64(AY)
	bK = 255
	aqQ = *(*int64)(unsafe.Add(a, uint64(n2)))
	aqR = *(*int64)(unsafe.Add(a, uint64(n3)))
	AZ = aqQ ^ aqR
	iD = 32
	IH = base.I32_wrap_i64(int64(uint64(AZ) >> (uint(iD) % 64)))
	cZ = 65280
	xT = base.I32_wrap_i64(AZ)
	fD = 16
	II = int32(uint32(xT) >> (uint(fD) % 32))
	ud = 48
	IJ = base.I32_wrap_i64(int64(uint64(AY) >> (uint(ud) % 64)))
	IK = base.I32_wrap_i64(int64(uint64(AY) >> (uint(iD) % 64)))
	IL = base.I32_wrap_i64(int64(uint64(AZ) >> (uint(ud) % 64)))
	A0 = base.I64_extend_i32_u(xS&bK|IH&cZ|(II&bK|IJ&cZ)<<(uint(fD)%32)) | base.I64_extend_i32_u(IK&bK|xS&cZ|(IL&bK|II&cZ)<<(uint(fD)%32))<<(uint(iD)%64)
	Xt = 7
	Xu = 47851476196393130
	Xv = 129
	A1 = (int64(uint64(A0)>>(uint(Xt)%64))^A0)&Xu*Xv ^ A0
	Xw = 14
	Xx = 225176545447116
	Xy = 16385
	A2 = (int64(uint64(A1)>>(uint(Xw)%64))^A1)&Xx*Xy ^ A1
	Xz = 28
	XA = 4042322160
	XB = 268435457
	gD = (int64(uint64(A2)>>(uint(Xz)%64))^A2)&XA*XB ^ A2
	jF = -256
	IM = int32(uint32(xS) >> (uint(fD) % 32))
	A3 = base.I64_extend_i32_u(xT&bK|IK&cZ|(IM&bK|IL&cZ)<<(uint(fD)%32)) | base.I64_extend_i32_u(IH&bK|xT&cZ|(IJ&bK|IM&cZ)<<(uint(fD)%32))<<(uint(iD)%64)
	A4 = (int64(uint64(A3)>>(uint(Xt)%64))^A3)&Xu*Xv ^ A3
	A5 = (int64(uint64(A4)>>(uint(Xw)%64))^A4)&Xx*Xy ^ A4
	n4 = (int64(uint64(A5)>>(uint(Xz)%64))^A5)&XA*XB ^ A5
	IN = base.I32_wrap_i64(int64(uint64(gD)>>24))&jF | base.I32_wrap_i64(int64(uint64(n4)>>(uint(iD)%64)))&bK
	IO = base.I32_wrap_i64(gD)
	rj = base.I32_wrap_i64(n4)
	IP = 8
	IQ = IO&jF | int32(uint32(rj&cZ)>>(uint(IP)%32))
	IR = IN ^ IQ
	XC = 40
	xU = base.I32_wrap_i64(int64(uint64(gD)>>(uint(XC)%64)))&16776960 | base.I32_wrap_i64(int64(uint64(n4)>>(uint(ud)%64)))&bK
	ahw = IR ^ xU
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+224)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(b)+222)) = uint16(ahw)
	IS = base.I32_wrap_i64(int64(uint64(gD)>>16))&jF | int32(uint32(rj)>>24)
	IT = rj&bK | IO<<(uint(IP)%32)
	IU = IS ^ IT
	xV = base.I32_wrap_i64(int64(uint64(gD)>>(uint(iD)%64)))&jF | base.I32_wrap_i64(int64(uint64(n4)>>(uint(XC)%64)))&bK
	ahx = IU ^ xV
	*(*uint16)(unsafe.Add(a, uint64(b)+220)) = uint16(ahx)
	IV = base.I32_wrap_i64(int64(uint64(n4)>>56)) | base.I32_wrap_i64(int64(uint64(gD)>>(uint(ud)%64)))&cZ
	IW = base.I32_wrap_i64(int64(uint64(gD)>>8))&jF | int32(uint32(rj)>>(uint(fD)%32))&bK
	IX = IV ^ IW
	ahy = IX ^ IN
	*(*uint16)(unsafe.Add(a, uint64(b)+218)) = uint16(ahy)
	ahz = xU ^ IQ ^ IS
	*(*uint16)(unsafe.Add(a, uint64(b)+216)) = uint16(ahz)
	ahA = xV ^ IT ^ IW
	*(*uint16)(unsafe.Add(a, uint64(b)+214)) = uint16(ahA)
	ahB = xU ^ IU
	*(*uint16)(unsafe.Add(a, uint64(b)+210)) = uint16(ahB)
	hO = -1
	ahC = IR ^ IV ^ hO
	*(*uint16)(unsafe.Add(a, uint64(b)+212)) = uint16(ahC)
	ahD = xV ^ IX ^ hO
	*(*uint16)(unsafe.Add(a, uint64(b)+208)) = uint16(ahD)
	dj = b + 224
	fk = b + 208
	jG = int32(*(*uint16)(unsafe.Add(a, uint64(fk)+14)))
	IY = int32(*(*uint16)(unsafe.Add(a, uint64(fk)+2)))
	rk = jG ^ IY
	xW = int32(*(*uint16)(unsafe.Add(a, uint64(fk)+8)))
	xX = int32(*(*uint16)(unsafe.Add(a, uint64(fk)+4)))
	xY = xW ^ xX
	xZ = rk ^ xY
	ahE = int32(*(*uint16)(unsafe.Add(a, uint64(fk)+6)))
	IZ = xZ ^ ahE
	I0 = int32(*(*uint16)(unsafe.Add(a, uint64(fk)+12)))
	I1 = IZ ^ I0
	rl = IZ ^ xX
	jH = int32(*(*uint16)(unsafe.Add(a, uint64(fk))))
	I2 = rl ^ jH
	ahF = int32(*(*uint16)(unsafe.Add(a, uint64(fk)+10)))
	x0 = I0 ^ ahF
	jI = x0 ^ jH
	x1 = jI ^ IY
	rm = jG ^ xX
	I3 = x1 ^ rm
	I4 = xZ & rl
	rn = x0 ^ rl
	x2 = jG ^ xW
	jJ = I1 ^ x2
	I5 = rn ^ jJ
	I6 = jJ & x2
	I7 = I5&xY ^ I6
	I8 = I1 ^ I2&I3 ^ I4 ^ I7
	ro = x0 ^ jJ
	I9 = ro & rk
	x3 = ro ^ jI&x1 ^ I9 ^ rk ^ I7
	x4 = I8 & x3
	Ja = xW ^ jI
	Jb = rm&rn ^ I6
	x5 = Ja&jH ^ rm ^ rn ^ I4 ^ Jb
	Jc = jH ^ jJ
	Jd = jG ^ jI
	rp = ro ^ Jc&Jd ^ I9 ^ jG ^ Jb
	Je = (x4 ^ x5) & (rp ^ x3)
	Jf = (Je ^ x4) & rp
	x6 = Jf ^ x3
	rq = rp ^ Je
	x7 = x6 ^ rq
	Jg = x7 & I3
	Jh = rp ^ x4
	Ji = x5 ^ I8
	jK = Jh&Ji ^ x5
	rr = (Jf^Jh)&jK ^ Ji
	x8 = rr ^ x7
	x9 = jK ^ rq
	Jj = x8 ^ x9
	Jk = Jj & xY
	Jl = Jk ^ x9&x2
	Jm = rr & jI
	Jn = Jl ^ Jm
	Jo = x6&xZ ^ Jg ^ Jn
	Jp = jK ^ rr
	Jq = Jp & ro
	Jr = Jj & I5
	Js = Jq ^ jJ&x9 ^ Jr
	ahG = Jo ^ Js
	if !guarded && uint64(dj)|(m.MemSize.Load()-uint64(dj+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(dj)+14)) = uint16(ahG)
	Jt = jK & Jc
	Ju = rr&x1 ^ Jt
	Jv = Jq ^ x6&rl
	Jw = rk & Jp
	Jx = rq & jH
	Jy = Jv ^ (Jw ^ Jx)
	ahH = Ju ^ Jy ^ Jl ^ hO
	*(*uint16)(unsafe.Add(a, uint64(dj))) = uint16(ahH)
	Jz = Jo ^ x7&I2
	JA = Jz ^ Jv
	*(*uint16)(unsafe.Add(a, uint64(dj)+8)) = uint16(JA)
	ahI = Jt ^ Jx ^ Jz
	*(*uint16)(unsafe.Add(a, uint64(dj)+6)) = uint16(ahI)
	JB = Jr ^ x8&rn ^ Jn
	JC = Jy ^ jK&Jd ^ JB
	ahJ = JC ^ (Jg ^ rq&Ja)
	*(*uint16)(unsafe.Add(a, uint64(dj)+4)) = uint16(ahJ)
	ahK = Jw ^ Ju ^ JB ^ hO
	*(*uint16)(unsafe.Add(a, uint64(dj)+2)) = uint16(ahK)
	JD = Js ^ Jm
	ahL = JD ^ rm&x8 ^ Jk ^ JC ^ hO
	*(*uint16)(unsafe.Add(a, uint64(dj)+10)) = uint16(ahL)
	ahM = JD ^ JA ^ hO
	*(*uint16)(unsafe.Add(a, uint64(dj)+12)) = uint16(ahM)
	ya = int32(*(*uint16)(unsafe.Add(a, uint64(b)+236)))
	JE = int32(*(*uint16)(unsafe.Add(a, uint64(b)+232)))
	JF = int32(*(*uint16)(unsafe.Add(a, uint64(b)+226)))
	JG = JE ^ JF
	ahN = ya ^ JG
	*(*uint16)(unsafe.Add(a, uint64(b)+158)) = uint16(ahN)
	JH = int32(*(*uint16)(unsafe.Add(a, uint64(b)+234)))
	JI = int32(*(*uint16)(unsafe.Add(a, uint64(b)+230)))
	JJ = int32(*(*uint16)(unsafe.Add(a, uint64(b)+224)))
	JK = JI ^ JJ
	ahO = JH ^ JK
	*(*uint16)(unsafe.Add(a, uint64(b)+156)) = uint16(ahO)
	JL = int32(*(*uint16)(unsafe.Add(a, uint64(b)+228)))
	yb = int32(*(*uint16)(unsafe.Add(a, uint64(b)+238)))
	ahP = JE ^ JL ^ yb
	*(*uint16)(unsafe.Add(a, uint64(b)+154)) = uint16(ahP)
	ahQ = ya ^ (JF ^ JI)
	*(*uint16)(unsafe.Add(a, uint64(b)+152)) = uint16(ahQ)
	JM = JH ^ JL
	ahR = JJ ^ JM
	*(*uint16)(unsafe.Add(a, uint64(b)+150)) = uint16(ahR)
	ahS = ya ^ JK
	*(*uint16)(unsafe.Add(a, uint64(b)+146)) = uint16(ahS)
	JN = -1
	ahT = yb ^ JG ^ JN
	*(*uint16)(unsafe.Add(a, uint64(b)+148)) = uint16(ahT)
	ahU = yb ^ JM ^ JN
	*(*uint16)(unsafe.Add(a, uint64(b)+144)) = uint16(ahU)
	A6 = 16
	XD = b + A6
	fl = b + 144
	JO = int32(*(*uint16)(unsafe.Add(a, uint64(fl)+2)))
	JP = int32(*(*uint16)(unsafe.Add(a, uint64(fl))))
	em = 8
	JQ = int32(*(*uint16)(unsafe.Add(a, uint64(fl)+4)))
	JR = int32(*(*uint16)(unsafe.Add(a, uint64(fl)+6)))
	XE = 24
	JS = int32(*(*uint16)(unsafe.Add(a, uint64(fl)+8)))
	XF = 32
	JT = int32(*(*uint16)(unsafe.Add(a, uint64(fl)+10)))
	XG = 40
	JU = int32(*(*uint16)(unsafe.Add(a, uint64(fl)+12)))
	XH = 48
	XI = base.I64_extend_i32_u(JO&65280|int32(uint32(JP)>>(uint(em)%32))) | base.I64_extend_i32_u(int32(uint32(JQ)>>(uint(em)%32)))<<(uint(A6)%64) | base.I64_extend_i32_u(int32(uint32(JR)>>(uint(em)%32)))<<(uint(XE)%64) | base.I64_extend_i32_u(int32(uint32(JS)>>(uint(em)%32)))<<(uint(XF)%64) | base.I64_extend_i32_u(int32(uint32(JT)>>(uint(em)%32)))<<(uint(XG)%64) | base.I64_extend_i32_u(int32(uint32(JU)>>(uint(em)%32)))<<(uint(XH)%64)
	JV = int32(*(*uint16)(unsafe.Add(a, uint64(fl)+14)))
	XJ = 56
	XK = XI | base.I64_extend_i32_u(int32(uint32(JV)>>(uint(em)%32)))<<(uint(XJ)%64)
	XL = 7
	XM = 47851476196393130
	XN = 129
	A7 = (int64(uint64(XK)>>(uint(XL)%64))^XI)&XM*XN ^ XK
	XO = 14
	XP = 225176545447116
	XQ = 16385
	A8 = (int64(uint64(A7)>>(uint(XO)%64))^A7)&XP*XQ ^ A7
	XR = 28
	XS = 4042322160
	XT = 268435457
	*(*int64)(unsafe.Add(a, uint64(XD)+8)) = (int64(uint64(A8)>>(uint(XR)%64))^A8)&XS*XT ^ A8
	hP = 255
	XU = base.I64_extend_i32_u(JP&hP|JO<<(uint(em)%32))&65535 | base.I64_extend_i32_u(JQ&hP)<<(uint(A6)%64) | base.I64_extend_i32_u(JR&hP)<<(uint(XE)%64) | base.I64_extend_i32_u(JS&hP)<<(uint(XF)%64) | base.I64_extend_i32_u(JT&hP)<<(uint(XG)%64) | base.I64_extend_i32_u(JU&hP)<<(uint(XH)%64)
	XV = XU | base.I64_extend_i32_u(JV)<<(uint(XJ)%64)
	A9 = (int64(uint64(XV)>>(uint(XL)%64))^XU)&XM*XN ^ XV
	Ba = (int64(uint64(A9)>>(uint(XO)%64))^A9)&XP*XQ ^ A9
	*(*int64)(unsafe.Add(a, uint64(XD))) = (int64(uint64(Ba)>>(uint(XR)%64))^Ba)&XS*XT ^ Ba
	aqS = *(*int64)(unsafe.Add(a, uint64(b)+24))
	aqT = *(*int64)(unsafe.Add(a, uint64(b)+16))
	ue = aqS
	uf = aqT
	goto aL
uz:
	WW = e + 288
	WX = 4
	nY = WW + base.I64_extend_i32_u(q7)<<(uint(WX)%64)
	if guarded && uint64(nY) >= m.MaxMem || !guarded && uint64(nY)|(m.MemSize.Load()-uint64(nY+16)) >= 1<<48 {
		panic(oob{})
	}
	aqI = *(*int64)(unsafe.Add(a, uint64(nY)+8))
	nZ = WW + base.I64_extend_i32_u(xA)<<(uint(WX)%64)
	if guarded && uint64(nZ) >= m.MaxMem || !guarded && uint64(nZ)|(m.MemSize.Load()-uint64(nZ+16)) >= 1<<48 {
		panic(oob{})
	}
	aqJ = *(*int64)(unsafe.Add(a, uint64(nZ)+8))
	AM = aqI ^ aqJ
	xB = base.I32_wrap_i64(AM)
	bJ = 255
	iC = 32
	HN = base.I32_wrap_i64(int64(uint64(AM) >> (uint(iC) % 64)))
	a4 = 65280
	aqK = *(*int64)(unsafe.Add(a, uint64(nY)))
	aqL = *(*int64)(unsafe.Add(a, uint64(nZ)))
	AN = aqK ^ aqL
	xC = base.I32_wrap_i64(AN)
	ek = 16
	HO = int32(uint32(xC) >> (uint(ek) % 32))
	uc = 48
	HP = base.I32_wrap_i64(int64(uint64(AN) >> (uint(uc) % 64)))
	HQ = int32(uint32(xB) >> (uint(ek) % 32))
	AO = base.I64_extend_i32_u(xB&bJ|HN&a4|(HO&bJ|HP&a4)<<(uint(ek)%32)) | base.I64_extend_i32_u(HN&bJ|xC&a4|(HP&bJ|HQ&a4)<<(uint(ek)%32))<<(uint(iC)%64)
	WY = 7
	WZ = 47851476196393130
	W0 = 129
	AP = (int64(uint64(AO)>>(uint(WY)%64))^AO)&WZ*W0 ^ AO
	W1 = 14
	W2 = 225176545447116
	W3 = 16385
	AQ = (int64(uint64(AP)>>(uint(W1)%64))^AP)&W2*W3 ^ AP
	W4 = 28
	W5 = 4042322160
	W6 = 268435457
	n0 = (int64(uint64(AQ)>>(uint(W4)%64))^AQ)&W5*W6 ^ AQ
	q8 = base.I32_wrap_i64(n0)
	xD = 8
	HR = base.I32_wrap_i64(int64(uint64(AN) >> (uint(iC) % 64)))
	HS = base.I32_wrap_i64(int64(uint64(AM) >> (uint(uc) % 64)))
	AR = base.I64_extend_i32_u(xC&bJ|HR&a4|(HQ&bJ|HS&a4)<<(uint(ek)%32)) | base.I64_extend_i32_u(HR&bJ|xB&a4|(HS&bJ|HO&a4)<<(uint(ek)%32))<<(uint(iC)%64)
	AS = (int64(uint64(AR)>>(uint(WY)%64))^AR)&WZ*W0 ^ AR
	AT = (int64(uint64(AS)>>(uint(W1)%64))^AS)&W2*W3 ^ AS
	n1 = (int64(uint64(AT)>>(uint(W4)%64))^AT)&W5*W6 ^ AT
	q9 = base.I32_wrap_i64(n1)
	ahf = q8<<(uint(xD)%32) | q9&bJ
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+226)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(b)+224)) = uint16(ahf)
	ahg = base.I32_wrap_i64(int64(uint64(n1)>>56)) | base.I32_wrap_i64(int64(uint64(n0)>>(uint(uc)%64)))&a4
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+240)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(b)+238)) = uint16(ahg)
	W7 = 40
	ahh = base.I32_wrap_i64(int64(uint64(n0)>>(uint(W7)%64)))&a4 | base.I32_wrap_i64(int64(uint64(n1)>>(uint(uc)%64)))&bJ
	*(*uint16)(unsafe.Add(a, uint64(b)+236)) = uint16(ahh)
	ahi = base.I32_wrap_i64(int64(uint64(n0)>>(uint(iC)%64)))&a4 | base.I32_wrap_i64(int64(uint64(n1)>>(uint(W7)%64)))&bJ
	*(*uint16)(unsafe.Add(a, uint64(b)+234)) = uint16(ahi)
	ahj = base.I32_wrap_i64(int64(uint64(n0)>>24))&a4 | base.I32_wrap_i64(int64(uint64(n1)>>(uint(iC)%64)))&bJ
	*(*uint16)(unsafe.Add(a, uint64(b)+232)) = uint16(ahj)
	ahk = int32(uint32(q8)>>(uint(ek)%32))&a4 | int32(uint32(q9)>>24)
	*(*uint16)(unsafe.Add(a, uint64(b)+230)) = uint16(ahk)
	ahl = int32(uint32(q8)>>(uint(xD)%32))&a4 | int32(uint32(q9)>>(uint(ek)%32))&bJ
	*(*uint16)(unsafe.Add(a, uint64(b)+228)) = uint16(ahl)
	ahm = q8&a4 | int32(uint32(q9&a4)>>(uint(xD)%32))
	*(*uint16)(unsafe.Add(a, uint64(b)+226)) = uint16(ahm)
	fh = b + 144
	fi = b + 224
	jA = int32(*(*uint16)(unsafe.Add(a, uint64(fi)+14)))
	HT = int32(*(*uint16)(unsafe.Add(a, uint64(fi)+2)))
	ra = jA ^ HT
	xE = int32(*(*uint16)(unsafe.Add(a, uint64(fi)+8)))
	xF = int32(*(*uint16)(unsafe.Add(a, uint64(fi)+4)))
	xG = xE ^ xF
	xH = ra ^ xG
	ahn = int32(*(*uint16)(unsafe.Add(a, uint64(fi)+6)))
	HU = xH ^ ahn
	HV = int32(*(*uint16)(unsafe.Add(a, uint64(fi)+12)))
	HW = HU ^ HV
	rb = HU ^ xF
	jB = int32(*(*uint16)(unsafe.Add(a, uint64(fi))))
	HX = rb ^ jB
	aho = int32(*(*uint16)(unsafe.Add(a, uint64(fi)+10)))
	xI = HV ^ aho
	jC = xI ^ jB
	xJ = jC ^ HT
	rc = jA ^ xF
	HY = xJ ^ rc
	HZ = xH & rb
	rd = xI ^ rb
	xK = jA ^ xE
	jD = HW ^ xK
	H0 = rd ^ jD
	H1 = jD & xK
	H2 = H0&xG ^ H1
	H3 = HW ^ HX&HY ^ HZ ^ H2
	re = xI ^ jD
	H4 = re & ra
	xL = re ^ jC&xJ ^ H4 ^ ra ^ H2
	xM = H3 & xL
	H5 = xE ^ jC
	H6 = rc&rd ^ H1
	xN = H5&jB ^ rc ^ rd ^ HZ ^ H6
	H7 = jB ^ jD
	H8 = jA ^ jC
	rf = re ^ H7&H8 ^ H4 ^ jA ^ H6
	H9 = (xM ^ xN) & (rf ^ xL)
	Ia = (H9 ^ xM) & rf
	xO = Ia ^ xL
	rg = rf ^ H9
	xP = xO ^ rg
	Ib = xP & HY
	Ic = rf ^ xM
	Id = xN ^ H3
	jE = Ic&Id ^ xN
	rh = (Ia^Ic)&jE ^ Id
	xQ = rh ^ xP
	xR = jE ^ rg
	Ie = xQ ^ xR
	If = Ie & xG
	Ig = If ^ xR&xK
	Ih = rh & jC
	Ii = Ig ^ Ih
	Ij = xO&xH ^ Ib ^ Ii
	Ik = jE ^ rh
	Il = Ik & re
	Im = Ie & H0
	In = Il ^ jD&xR ^ Im
	ahp = Ij ^ In
	*(*uint16)(unsafe.Add(a, uint64(fh)+14)) = uint16(ahp)
	Io = jE & H7
	Ip = rh&xJ ^ Io
	Iq = Il ^ xO&rb
	Ir = ra & Ik
	Is = rg & jB
	It = Iq ^ (Ir ^ Is)
	ri = -1
	ahq = Ip ^ It ^ Ig ^ ri
	*(*uint16)(unsafe.Add(a, uint64(fh))) = uint16(ahq)
	Iu = Ij ^ xP&HX
	Iv = Iu ^ Iq
	*(*uint16)(unsafe.Add(a, uint64(fh)+8)) = uint16(Iv)
	ahr = Io ^ Is ^ Iu
	*(*uint16)(unsafe.Add(a, uint64(fh)+6)) = uint16(ahr)
	Iw = Im ^ xQ&rd ^ Ii
	Ix = It ^ jE&H8 ^ Iw
	ahs = Ix ^ (Ib ^ rg&H5)
	*(*uint16)(unsafe.Add(a, uint64(fh)+4)) = uint16(ahs)
	aht = Ir ^ Ip ^ Iw ^ ri
	*(*uint16)(unsafe.Add(a, uint64(fh)+2)) = uint16(aht)
	Iy = In ^ Ih
	ahu = Iy ^ rc&xQ ^ If ^ Ix ^ ri
	*(*uint16)(unsafe.Add(a, uint64(fh)+10)) = uint16(ahu)
	ahv = Iy ^ Iv ^ ri
	*(*uint16)(unsafe.Add(a, uint64(fh)+12)) = uint16(ahv)
	fj = b + 144
	Iz = int32(*(*uint16)(unsafe.Add(a, uint64(fj)+2)))
	IA = int32(*(*uint16)(unsafe.Add(a, uint64(fj))))
	el = 8
	IB = int32(*(*uint16)(unsafe.Add(a, uint64(fj)+4)))
	W8 = 16
	IC = int32(*(*uint16)(unsafe.Add(a, uint64(fj)+6)))
	W9 = 24
	ID = int32(*(*uint16)(unsafe.Add(a, uint64(fj)+8)))
	Xa = 32
	IE = int32(*(*uint16)(unsafe.Add(a, uint64(fj)+10)))
	Xb = 40
	IF = int32(*(*uint16)(unsafe.Add(a, uint64(fj)+12)))
	Xc = 48
	Xd = base.I64_extend_i32_u(Iz&65280|int32(uint32(IA)>>(uint(el)%32))) | base.I64_extend_i32_u(int32(uint32(IB)>>(uint(el)%32)))<<(uint(W8)%64) | base.I64_extend_i32_u(int32(uint32(IC)>>(uint(el)%32)))<<(uint(W9)%64) | base.I64_extend_i32_u(int32(uint32(ID)>>(uint(el)%32)))<<(uint(Xa)%64) | base.I64_extend_i32_u(int32(uint32(IE)>>(uint(el)%32)))<<(uint(Xb)%64) | base.I64_extend_i32_u(int32(uint32(IF)>>(uint(el)%32)))<<(uint(Xc)%64)
	IG = int32(*(*uint16)(unsafe.Add(a, uint64(fj)+14)))
	Xe = 56
	Xf = Xd | base.I64_extend_i32_u(int32(uint32(IG)>>(uint(el)%32)))<<(uint(Xe)%64)
	Xg = 7
	Xh = 47851476196393130
	Xi = 129
	AU = (int64(uint64(Xf)>>(uint(Xg)%64))^Xd)&Xh*Xi ^ Xf
	Xj = 14
	Xk = 225176545447116
	Xl = 16385
	AV = (int64(uint64(AU)>>(uint(Xj)%64))^AU)&Xk*Xl ^ AU
	Xm = 28
	Xn = 4042322160
	Xo = 268435457
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = (int64(uint64(AV)>>(uint(Xm)%64))^AV)&Xn*Xo ^ AV
	hN = 255
	Xp = base.I64_extend_i32_u(IA&hN|Iz<<(uint(el)%32))&65535 | base.I64_extend_i32_u(IB&hN)<<(uint(W8)%64) | base.I64_extend_i32_u(IC&hN)<<(uint(W9)%64) | base.I64_extend_i32_u(ID&hN)<<(uint(Xa)%64) | base.I64_extend_i32_u(IE&hN)<<(uint(Xb)%64) | base.I64_extend_i32_u(IF&hN)<<(uint(Xc)%64)
	Xq = Xp | base.I64_extend_i32_u(IG)<<(uint(Xe)%64)
	AW = (int64(uint64(Xq)>>(uint(Xg)%64))^Xp)&Xh*Xi ^ Xq
	AX = (int64(uint64(AW)>>(uint(Xj)%64))^AW)&Xk*Xl ^ AW
	*(*int64)(unsafe.Add(a, uint64(b))) = (int64(uint64(AX)>>(uint(Xm)%64))^AX)&Xn*Xo ^ AX
	aqM = *(*int64)(unsafe.Add(a, uint64(b)+8))
	aqN = *(*int64)(unsafe.Add(a, uint64(b)))
	ue = aqM
	uf = aqN
	goto aL
i3:
	if c&12582912 != 0 {
		goto uD
	}
	Kk = 7
	yg = int32(uint32(c)>>12) & Kk
	if yg != Kk {
		goto uE
	}
uF:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	n8 = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(n8) >= m.MaxMem || !guarded && uint64(n8)|(m.MemSize.Load()-uint64(n8+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(n8)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(n8)+8)) = 3
	ai = l0
	aW = b
	aT = 2
	goto c
uD:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	n7 = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(n7) >= m.MaxMem || !guarded && uint64(n7)|(m.MemSize.Load()-uint64(n7+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(n7)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(n7)+8)) = 3
	ai = l0
	aW = b
	aT = 2
	goto c
uG:
	Bb = e + 288
	yh = 31
	Bc = 4
	gE = Bb + base.I64_extend_i32_u(c&yh)<<(uint(Bc)%64)
	if guarded && uint64(gE) >= m.MaxMem || !guarded && uint64(gE)|(m.MemSize.Load()-uint64(gE+16)) >= 1<<48 {
		panic(oob{})
	}
	bG = *(*int64)(unsafe.Add(a, uint64(gE)+8))
	bP = *(*int64)(unsafe.Add(a, uint64(gE)))
	n9 = Bb + base.I64_extend_i32_u(int32(uint32(c)>>16)&yh)<<(uint(Bc)%64)
	if guarded && uint64(n9) >= m.MaxMem || !guarded && uint64(n9)|(m.MemSize.Load()-uint64(n9+16)) >= 1<<48 {
		panic(oob{})
	}
	bH = *(*int64)(unsafe.Add(a, uint64(n9)+8))
	ct = *(*int64)(unsafe.Add(a, uint64(n9)))
	oa = Bb + base.I64_extend_i32_u(int32(uint32(c)>>5)&yh)<<(uint(Bc)%64)
	if guarded && uint64(oa) >= m.MaxMem || !guarded && uint64(oa)|(m.MemSize.Load()-uint64(oa+16)) >= 1<<48 {
		panic(oob{})
	}
	iE = *(*int64)(unsafe.Add(a, uint64(oa)+8))
	d5 = *(*int64)(unsafe.Add(a, uint64(oa)))
	switch yg - 1 {
	case 0:
		goto uH
	case 1:
		goto uI
	case 2:
		goto uJ
	case 3:
		goto uK
	case 4:
		goto uL
	case 5:
		goto uM
	default:
	}
	iF = 32
	Kl = base.I32_wrap_i64(int64(uint64(bP) >> (uint(iF) % 64)))
	rK = 30
	rL = base.I32_rotl(Kl, rK)
	yi = base.I32_wrap_i64(int64(uint64(bG) >> (uint(iF) % 64)))
	yj = base.I32_wrap_i64(bP)
	rM = base.I32_wrap_i64(bG)
	rN = 5
	yk = base.I32_wrap_i64(ct) + (base.I32_wrap_i64(d5) + base.I32_rotl(yj, rN)) + ((yi^rM)&Kl ^ yi)
	yl = yi + base.I32_wrap_i64(int64(uint64(ct)>>(uint(iF)%64))) + (yj&(rL^rM) ^ rM) + base.I32_rotl(yk, rN)
	Km = base.I32_rotl(yk, rK)
	ym = base.I32_rotl(yj, rK)
	Kn = base.I32_wrap_i64(bH) + rM + (yk&(rL^ym) ^ rL) + base.I32_rotl(yl, rN)
	gI = base.I64_extend_i32_u(rL+base.I32_wrap_i64(int64(uint64(bH)>>(uint(iF)%64)))+(yl&(Km^ym)^ym)+base.I32_rotl(Kn, rN)) | base.I64_extend_i32_u(Kn)<<(uint(iF)%64)
	gJ = base.I64_extend_i32_u(base.I32_rotl(yl, rK)) | base.I64_extend_i32_u(Km)<<(uint(iF)%64)
T:
	*(*int64)(unsafe.Add(a, uint64(gE))) = gI
	*(*int64)(unsafe.Add(a, uint64(gE)+8)) = gJ
	cW = l0
	cX = b
	goto j
uE:
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	ug = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	if guarded && uint64(ug) >= m.MaxMem || !guarded && uint64(ug)|(m.MemSize.Load()-uint64(ug+int64(_consts[35]))) >= 1<<48 {
		panic(oob{})
	}
	aqU = *(*int64)(unsafe.Add(a, uint64(ug)+uint64(_consts[42])))
	if uint32(yg) < 4 {
		goto uN
	}
	XY = 8
uO:
	if aqU&XY != 0 {
		goto uG
	}
	goto uF
uN:
	XY = 4
	goto uO
uM:
	gH = 32
	yx = base.I32_wrap_i64(bH)
	sa = 15
	sb = 13
	yy = 10
	sc = base.I32_wrap_i64(int64(uint64(d5)>>(uint(gH)%64))) + base.I32_wrap_i64(bP) + (base.I32_rotl(yx, sa) ^ base.I32_rotl(yx, sb) ^ int32(uint32(yx)>>(uint(yy)%32)))
	Kz = base.I32_wrap_i64(int64(uint64(bH) >> (uint(gH) % 64)))
	sd = base.I32_wrap_i64(iE) + base.I32_wrap_i64(int64(uint64(bP)>>(uint(gH)%64))) + (base.I32_wrap_i64(int64(uint64(bH)>>42)) ^ (base.I32_rotl(Kz, sa) ^ base.I32_rotl(Kz, sb)))
	gI = base.I64_extend_i32_u(sc) | base.I64_extend_i32_u(sd)<<(uint(gH)%64)
	gJ = base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(iE)>>(uint(gH)%64)))+base.I32_wrap_i64(bG)+(base.I32_rotl(sc, sa)^base.I32_rotl(sc, sb)^int32(uint32(sc)>>(uint(yy)%32)))) | base.I64_extend_i32_u(base.I32_wrap_i64(ct)+base.I32_wrap_i64(int64(uint64(bG)>>(uint(gH)%64)))+(base.I32_rotl(sd, sa)^base.I32_rotl(sd, sb)^int32(uint32(sd)>>(uint(yy)%32))))<<(uint(gH)%64)
	goto T
uL:
	fm = 32
	er = base.I32_wrap_i64(bP)
	r6 = base.I32_wrap_i64(int64(uint64(bP) >> (uint(fm) % 64)))
	yw = base.I32_wrap_i64(bG)
	r7 = 26
	r8 = 21
	r9 = 7
	es = base.I32_wrap_i64(int64(uint64(iE)>>(uint(fm)%64))) + (base.I32_wrap_i64(ct) + base.I32_wrap_i64(int64(uint64(bG)>>(uint(fm)%64)))) + (base.I32_rotl(er, r7) ^ base.I32_rotl(er, r8) ^ base.I32_rotl(er, r9)) + ((r6^yw)&er ^ yw)
	hR = base.I32_wrap_i64(int64(uint64(ct)>>(uint(fm)%64))) + (yw + base.I32_wrap_i64(iE)) + (es&(er^r6) ^ r6) + (base.I32_rotl(es, r7) ^ base.I32_rotl(es, r8) ^ base.I32_rotl(es, r9))
	jM = base.I32_wrap_i64(bH) + (r6 + base.I32_wrap_i64(int64(uint64(d5)>>(uint(fm)%64)))) + (hR&(er^es) ^ er) + (base.I32_rotl(hR, r7) ^ base.I32_rotl(hR, r8) ^ base.I32_rotl(hR, r9))
	gI = base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(bH)>>(uint(fm)%64)))+(er+base.I32_wrap_i64(d5))+(jM&(hR^es)^es)+(base.I32_rotl(jM, r7)^base.I32_rotl(jM, r8)^base.I32_rotl(jM, r9))) | base.I64_extend_i32_u(jM)<<(uint(fm)%64)
	gJ = base.I64_extend_i32_u(hR) | base.I64_extend_i32_u(es)<<(uint(fm)%64)
	goto T
uK:
	eo = base.I32_wrap_i64(d5)
	gF = 32
	rX = base.I32_wrap_i64(int64(uint64(d5) >> (uint(gF) % 64)))
	yv = base.I32_wrap_i64(iE)
	rY = 26
	rZ = 21
	r0 = 7
	Kv = base.I32_wrap_i64(ct) + base.I32_wrap_i64(int64(uint64(iE)>>(uint(gF)%64))) + (base.I32_rotl(eo, rY) ^ base.I32_rotl(eo, rZ) ^ base.I32_rotl(eo, r0)) + ((yv^rX)&eo ^ yv)
	fE = Kv + base.I32_wrap_i64(int64(uint64(bG)>>(uint(gF)%64)))
	Kw = yv + base.I32_wrap_i64(int64(uint64(ct)>>(uint(gF)%64))) + (fE&(eo^rX) ^ rX) + (base.I32_rotl(fE, rY) ^ base.I32_rotl(fE, rZ) ^ base.I32_rotl(fE, r0))
	Kx = base.I32_wrap_i64(bG)
	jL = Kw + Kx
	Ky = rX + base.I32_wrap_i64(bH) + (jL&(fE^eo) ^ eo) + (base.I32_rotl(jL, rY) ^ base.I32_rotl(jL, rZ) ^ base.I32_rotl(jL, r0))
	r1 = base.I32_wrap_i64(int64(uint64(bP) >> (uint(gF) % 64)))
	r2 = Ky + r1
	ep = base.I32_wrap_i64(bP)
	r3 = 30
	r4 = 19
	r5 = 10
	dy = (ep|r1)&Kx | ep&r1 + (base.I32_rotl(ep, r3) ^ base.I32_rotl(ep, r4) ^ base.I32_rotl(ep, r5)) + Kv
	eq = (dy|ep)&r1 | dy&ep + (base.I32_rotl(dy, r3) ^ base.I32_rotl(dy, r4) ^ base.I32_rotl(dy, r5)) + Kw
	hQ = Ky + (ep&(eq|dy) | dy&eq + (base.I32_rotl(eq, r3) ^ base.I32_rotl(eq, r4) ^ base.I32_rotl(eq, r5)))
	gG = b + gF
	if guarded && uint64(gG) >= m.MaxMem || !guarded && uint64(gG)|(m.MemSize.Load()-uint64(gG+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(gG)+12)) = dy
	*(*int32)(unsafe.Add(a, uint64(gG)+8)) = eq
	*(*int32)(unsafe.Add(a, uint64(gG)+4)) = hQ
	*(*int32)(unsafe.Add(a, uint64(gG))) = eo + base.I32_wrap_i64(int64(uint64(bH)>>(uint(gF)%64))) + (r2&(fE^jL) ^ fE) + (base.I32_rotl(r2, rY) ^ base.I32_rotl(r2, rZ) ^ base.I32_rotl(r2, r0)) + ((hQ|eq)&dy | hQ&eq + (base.I32_rotl(hQ, r3) ^ base.I32_rotl(hQ, r4) ^ base.I32_rotl(hQ, r5)))
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+48)) >= 1<<48 {
		panic(oob{})
	}
	aqV = *(*int64)(unsafe.Add(a, uint64(b)+40))
	aqW = *(*int64)(unsafe.Add(a, uint64(b)+32))
	gI = aqW
	gJ = aqV
	goto T
uJ:
	gI = bG ^ bP ^ ct
	gJ = d5 ^ bG ^ bH
	goto T
uI:
	iH = 32
	ys = base.I32_wrap_i64(int64(uint64(bP) >> (uint(iH) % 64)))
	rQ = 30
	rR = base.I32_rotl(ys, rQ)
	Kt = base.I32_wrap_i64(int64(uint64(bG) >> (uint(iH) % 64)))
	rS = base.I32_wrap_i64(bG)
	rT = base.I32_wrap_i64(bP)
	rU = 5
	rV = base.I32_wrap_i64(ct) + (base.I32_wrap_i64(d5) + base.I32_rotl(rT, rU)) + ((rS|ys)&Kt | rS&ys)
	rW = Kt + base.I32_wrap_i64(int64(uint64(ct)>>(uint(iH)%64))) + (rS&(rR|rT) | rR&rT) + base.I32_rotl(rV, rU)
	yt = base.I32_rotl(rV, rQ)
	yu = base.I32_rotl(rT, rQ)
	Ku = base.I32_wrap_i64(bH) + rS + ((yu|rV)&rR | yu&rV) + base.I32_rotl(rW, rU)
	gI = base.I64_extend_i32_u(rR+base.I32_wrap_i64(int64(uint64(bH)>>(uint(iH)%64)))+((rW|yt)&yu|rW&yt)+base.I32_rotl(Ku, rU)) | base.I64_extend_i32_u(Ku)<<(uint(iH)%64)
	gJ = base.I64_extend_i32_u(base.I32_rotl(rW, rQ)) | base.I64_extend_i32_u(yt)<<(uint(iH)%64)
	goto T
uH:
	iG = 32
	Ko = base.I32_wrap_i64(int64(uint64(bP) >> (uint(iG) % 64)))
	rO = 30
	yn = base.I32_rotl(Ko, rO)
	yo = base.I32_wrap_i64(bP)
	rP = 5
	Kp = base.I32_wrap_i64(int64(uint64(bG) >> (uint(iG) % 64)))
	yp = base.I32_wrap_i64(bG)
	yq = base.I32_wrap_i64(ct) + (base.I32_wrap_i64(d5) + base.I32_rotl(yo, rP)) + (Kp ^ (Ko ^ yp))
	Kq = base.I32_rotl(yq, rO)
	Kr = base.I32_rotl(yo, rO)
	yr = base.I32_wrap_i64(int64(uint64(ct)>>(uint(iG)%64))) + Kp + (yp ^ yo ^ yn) + base.I32_rotl(yq, rP)
	Ks = base.I32_wrap_i64(bH) + yp + (yn ^ Kr ^ yq) + base.I32_rotl(yr, rP)
	gI = base.I64_extend_i32_u(yn+base.I32_wrap_i64(int64(uint64(bH)>>(uint(iG)%64)))+(Kq^Kr^yr)+base.I32_rotl(Ks, rP)) | base.I64_extend_i32_u(Ks)<<(uint(iG)%64)
	gJ = base.I64_extend_i32_u(base.I32_rotl(yr, rO)) | base.I64_extend_i32_u(Kq)<<(uint(iG)%64)
	goto T
i4:
	if c&12582912 != 0 {
		goto uP
	}
	uh = e + 288
	yz = 31
	gK = uh + base.I64_extend_i32_u(int32(uint32(c)>>5)&yz)<<4
	if guarded && uint64(gK) >= m.MaxMem || !guarded && uint64(gK)|(m.MemSize.Load()-uint64(gK+8)) >= 1<<48 {
		panic(oob{})
	}
	Bd = *(*int64)(unsafe.Add(a, uint64(gK)))
	yA = c & yz
	switch int32(uint32(c)>>12) & yz {
	case 0:
		goto uQ
	case 1:
		goto uR
	case 2:
		goto uS
	default:
	}
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	oc = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(oc) >= m.MaxMem || !guarded && uint64(oc)|(m.MemSize.Load()-uint64(oc+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(oc)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(oc)+8)) = 3
	ai = l0
	aW = b
	aT = 2
	goto c
uP:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	ob = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(ob) >= m.MaxMem || !guarded && uint64(ob)|(m.MemSize.Load()-uint64(ob+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ob)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(ob)+8)) = 3
	ai = l0
	aW = b
	aT = 2
	goto c
uS:
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	ul = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	if guarded && uint64(ul) >= m.MaxMem || !guarded && uint64(ul)|(m.MemSize.Load()-uint64(ul+int64(_consts[46]))) >= 1<<48 {
		panic(oob{})
	}
	ahX = int32(*(*uint8)(unsafe.Add(a, uint64(ul)+uint64(_consts[42]))))
	if ahX&8 != 0 {
		goto uT
	}
	og = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(og) >= m.MaxMem || !guarded && uint64(og)|(m.MemSize.Load()-uint64(og+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(og)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(og)+8)) = 3
	ai = l0
	aW = b
	aT = 2
	goto c
uR:
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	uj = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	if guarded && uint64(uj) >= m.MaxMem || !guarded && uint64(uj)|(m.MemSize.Load()-uint64(uj+int64(_consts[46]))) >= 1<<48 {
		panic(oob{})
	}
	ahW = int32(*(*uint8)(unsafe.Add(a, uint64(uj)+uint64(_consts[42]))))
	if ahW&4 != 0 {
		goto uU
	}
	of = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(of) >= m.MaxMem || !guarded && uint64(of)|(m.MemSize.Load()-uint64(of+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(of)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(of)+8)) = 3
	ai = l0
	aW = b
	aT = 2
	goto c
uQ:
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	ui = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	if guarded && uint64(ui) >= m.MaxMem || !guarded && uint64(ui)|(m.MemSize.Load()-uint64(ui+int64(_consts[46]))) >= 1<<48 {
		panic(oob{})
	}
	ahV = int32(*(*uint8)(unsafe.Add(a, uint64(ui)+uint64(_consts[42]))))
	if ahV&4 == 0 {
		oe = *(*int64)(unsafe.Add(a, uint64(l1+8)))
		if guarded && uint64(oe) >= m.MaxMem || !guarded && uint64(oe)|(m.MemSize.Load()-uint64(oe+24)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(oe)+16)) = base.I64_extend_i32_u(c)
		*(*int32)(unsafe.Add(a, uint64(oe)+8)) = 3
		ai = l0
		aW = b
		aT = 2
		goto c
	}
	od = uh + base.I64_extend_i32_u(yA)<<4
	if guarded && uint64(od) >= m.MaxMem || !guarded && uint64(od)|(m.MemSize.Load()-uint64(od+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(od)+8)) = 0
	*(*int64)(unsafe.Add(a, uint64(od))) = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Bd), int32(30)))
	cW = l0
	cX = b
	goto j
uU:
	d6 = uh + base.I64_extend_i32_u(yA)<<4
	if guarded && uint64(d6) >= m.MaxMem || !guarded && uint64(d6)|(m.MemSize.Load()-uint64(d6+16)) >= 1<<48 {
		panic(oob{})
	}
	XZ = *(*int64)(unsafe.Add(a, uint64(d6)+8))
	if !guarded && uint64(gK)|(m.MemSize.Load()-uint64(gK+16)) >= 1<<48 {
		panic(oob{})
	}
	X0 = *(*int64)(unsafe.Add(a, uint64(gK)+8))
	uk = 32
	se = 1
	*(*int32)(unsafe.Add(a, uint64(d6)+8)) = base.I32_rotl(base.I32_wrap_i64(XZ^int64(uint64(X0)>>(uint(uk)%64))), se)
	X1 = *(*int64)(unsafe.Add(a, uint64(d6)))
	KA = base.I32_wrap_i64(X1 ^ int64(uint64(Bd)>>(uint(uk)%64)))
	*(*int32)(unsafe.Add(a, uint64(d6))) = base.I32_rotl(KA, se)
	*(*int32)(unsafe.Add(a, uint64(d6)+12)) = base.I32_rotl(KA, int32(2)) ^ base.I32_rotl(base.I32_wrap_i64(int64(uint64(XZ)>>(uint(uk)%64))), se)
	*(*int32)(unsafe.Add(a, uint64(d6)+4)) = base.I32_rotl(base.I32_wrap_i64(X0^int64(uint64(X1)>>(uint(uk)%64))), se)
	cW = l0
	cX = b
	goto j
uT:
	d7 = uh + base.I64_extend_i32_u(yA)<<4
	if guarded && uint64(d7) >= m.MaxMem || !guarded && uint64(d7)|(m.MemSize.Load()-uint64(d7+16)) >= 1<<48 {
		panic(oob{})
	}
	Be = *(*int64)(unsafe.Add(a, uint64(d7)+8))
	X2 = 32
	yB = base.I32_wrap_i64(int64(uint64(Be) >> (uint(X2) % 64)))
	yC = base.I32_wrap_i64(Bd)
	sf = 25
	sg = 14
	KB = 3
	*(*int32)(unsafe.Add(a, uint64(d7)+12)) = yB + (base.I32_rotl(yC, sf) ^ base.I32_rotl(yC, sg) ^ int32(uint32(yC)>>(uint(KB)%32)))
	Bf = *(*int64)(unsafe.Add(a, uint64(d7)))
	yD = base.I32_wrap_i64(int64(uint64(Bf) >> (uint(X2) % 64)))
	sh = base.I32_wrap_i64(Be)
	*(*int32)(unsafe.Add(a, uint64(d7)+4)) = yD + (base.I32_rotl(sh, sf) ^ base.I32_rotl(sh, sg) ^ int32(uint32(sh)>>(uint(KB)%32)))
	X3 = 35
	*(*int32)(unsafe.Add(a, uint64(d7)+8)) = base.I32_wrap_i64(int64(uint64(Be)>>(uint(X3)%64))) ^ (base.I32_rotl(yB, sf) ^ base.I32_rotl(yB, sg)) + sh
	*(*int32)(unsafe.Add(a, uint64(d7))) = base.I32_wrap_i64(Bf) + (base.I32_wrap_i64(int64(uint64(Bf)>>(uint(X3)%64))) ^ (base.I32_rotl(yD, sf) ^ base.I32_rotl(yD, sg)))
	cW = l0
	cX = b
	goto j
i5:
	if c&16384 == 0 {
		goto uV
	}
uW:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	oh = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(oh) >= m.MaxMem || !guarded && uint64(oh)|(m.MemSize.Load()-uint64(oh+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(oh)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(oh)+8)) = 3
	ai = l0
	aW = b
	aT = 2
	goto c
uX:
	Bg = e + 288
	yE = 31
	Bh = 4
	gL = Bg + base.I64_extend_i32_u(c&yE)<<(uint(Bh)%64)
	if guarded && uint64(gL) >= m.MaxMem || !guarded && uint64(gL)|(m.MemSize.Load()-uint64(gL+16)) >= 1<<48 {
		panic(oob{})
	}
	Bi = *(*int64)(unsafe.Add(a, uint64(gL)+8))
	Bj = *(*int64)(unsafe.Add(a, uint64(gL)))
	oi = Bg + base.I64_extend_i32_u(int32(uint32(c)>>16)&yE)<<(uint(Bh)%64)
	if guarded && uint64(oi) >= m.MaxMem || !guarded && uint64(oi)|(m.MemSize.Load()-uint64(oi+16)) >= 1<<48 {
		panic(oob{})
	}
	d8 = *(*int64)(unsafe.Add(a, uint64(oi)+8))
	fn = *(*int64)(unsafe.Add(a, uint64(oi)))
	oj = Bg + base.I64_extend_i32_u(int32(uint32(c)>>5)&yE)<<(uint(Bh)%64)
	if guarded && uint64(oj) >= m.MaxMem || !guarded && uint64(oj)|(m.MemSize.Load()-uint64(oj+16)) >= 1<<48 {
		panic(oob{})
	}
	iI = *(*int64)(unsafe.Add(a, uint64(oj)+8))
	fo = *(*int64)(unsafe.Add(a, uint64(oj)))
	switch KD - 1 {
	case 0:
		goto uY
	case 1:
		goto uZ
	case 2:
		goto u0
	default:
	}
	X5 = 50
	X6 = 46
	X7 = 23
	X8 = (fo^iI)&d8 ^ iI + Bi + (base.I64_rotl(d8, X5) ^ base.I64_rotl(d8, X6) ^ base.I64_rotl(d8, X7))
	un = X8 + fn
	uo = X8
	up = (d8^fo)&un ^ fo + Bj + (base.I64_rotl(un, X5) ^ base.I64_rotl(un, X6) ^ base.I64_rotl(un, X7))
bA:
	*(*int64)(unsafe.Add(a, uint64(gL)+8)) = uo
	*(*int64)(unsafe.Add(a, uint64(gL))) = up
	cW = l0
	cX = b
	goto j
uV:
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	um = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	if guarded && uint64(um) >= m.MaxMem || !guarded && uint64(um)|(m.MemSize.Load()-uint64(um+int64(_consts[35]))) >= 1<<48 {
		panic(oob{})
	}
	aqX = *(*int64)(unsafe.Add(a, uint64(um)+uint64(_consts[42])))
	KC = 3
	KD = int32(uint32(c)>>10) & KC
	if KD == KC {
		goto u1
	}
	X4 = 64
u2:
	if aqX&X4 != 0 {
		goto uX
	}
	goto uW
u1:
	X4 = 128
	goto u2
u0:
	Yh = 1
	uo = base.I64_rotl(d8, Yh) ^ iI
	up = base.I64_rotl(fn, Yh) ^ fo
	goto bA
uZ:
	Ye = 45
	Yf = 3
	Yg = 6
	uo = d8 + Bi + (base.I64_rotl(iI, Ye) ^ base.I64_rotl(iI, Yf) ^ int64(uint64(iI)>>(uint(Yg)%64)))
	up = fn + Bj + (base.I64_rotl(fo, Ye) ^ base.I64_rotl(fo, Yf) ^ int64(uint64(fo)>>(uint(Yg)%64)))
	goto bA
uY:
	X9 = 36
	Ya = 30
	Yb = 25
	Yc = d8 ^ fn
	Yd = d8 & fn
	ok = base.I64_rotl(fn, X9) ^ base.I64_rotl(fn, Ya) ^ base.I64_rotl(fn, Yb) + Bi + (Yc&fo ^ Yd)
	uo = ok
	up = ok&Yc ^ Yd + Bj + (base.I64_rotl(ok, X9) ^ base.I64_rotl(ok, Ya) ^ base.I64_rotl(ok, Yb))
	goto bA
i6:
	if c&3072 == 0 {
		goto u3
	}
u4:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	ol = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(ol) >= m.MaxMem || !guarded && uint64(ol)|(m.MemSize.Load()-uint64(ol+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ol)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(ol)+8)) = 3
	ai = l0
	aW = b
	aT = 2
	goto c
u3:
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	uq = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	if guarded && uint64(uq) >= m.MaxMem || !guarded && uint64(uq)|(m.MemSize.Load()-uint64(uq+int64(_consts[46]))) >= 1<<48 {
		panic(oob{})
	}
	ahY = int32(*(*uint8)(unsafe.Add(a, uint64(uq)+uint64(_consts[42]))))
	if ahY&64 != 0 {
		goto iY
	}
	goto u4
i7:
	KE = int32(uint32(c)>>21) & 3
	if uint32(KE) <= 1 {
		goto u5
	}
u6:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	om = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(om) >= m.MaxMem || !guarded && uint64(om)|(m.MemSize.Load()-uint64(om+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(om)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(om)+8)) = 3
	KF = 2
u7:
	l = KF
	goto a
u8:
	aqY = *(*int64)(unsafe.Add(a, uint64(l1)))
	us = aqY + 288
	si = 31
	Bk = 4
	on = us + base.I64_extend_i32_u(int32(uint32(c)>>10)&si)<<(uint(Bk)%64)
	if guarded && uint64(on) >= m.MaxMem || !guarded && uint64(on)|(m.MemSize.Load()-uint64(on+16)) >= 1<<48 {
		panic(oob{})
	}
	Yi = *(*int64)(unsafe.Add(a, uint64(on)+8))
	Yj = *(*int64)(unsafe.Add(a, uint64(on)))
	oo = us + base.I64_extend_i32_u(int32(uint32(c)>>16)&si)<<(uint(Bk)%64)
	if guarded && uint64(oo) >= m.MaxMem || !guarded && uint64(oo)|(m.MemSize.Load()-uint64(oo+16)) >= 1<<48 {
		panic(oob{})
	}
	Yk = *(*int64)(unsafe.Add(a, uint64(oo)+8))
	Yl = *(*int64)(unsafe.Add(a, uint64(oo)))
	op = us + base.I64_extend_i32_u(int32(uint32(c)>>5)&si)<<(uint(Bk)%64)
	if guarded && uint64(op) >= m.MaxMem || !guarded && uint64(op)|(m.MemSize.Load()-uint64(op+16)) >= 1<<48 {
		panic(oob{})
	}
	Ym = *(*int64)(unsafe.Add(a, uint64(op)+8))
	Yn = *(*int64)(unsafe.Add(a, uint64(op)))
	if KE != 0 {
		goto u9
	}
	Yp = Ym ^ Yk ^ Yi
	Yq = Yn ^ Yl ^ Yj
va:
	oq = us + base.I64_extend_i32_u(c&si)<<4
	if guarded && uint64(oq) >= m.MaxMem || !guarded && uint64(oq)|(m.MemSize.Load()-uint64(oq+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(oq)+8)) = Yp
	*(*int64)(unsafe.Add(a, uint64(oq))) = Yq
	KF = 0
	goto u7
u5:
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	ur = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	if guarded && uint64(ur) >= m.MaxMem || !guarded && uint64(ur)|(m.MemSize.Load()-uint64(ur+int64(_consts[46]))) >= 1<<48 {
		panic(oob{})
	}
	ahZ = int32(*(*uint8)(unsafe.Add(a, uint64(ur)+uint64(_consts[42]))))
	if ahZ&128 != 0 {
		goto u8
	}
	goto u6
u9:
	Yo = -1
	Yp = Yk&(Yi^Yo) ^ Ym
	Yq = Yl&(Yj^Yo) ^ Yn
	goto va
i8:
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	ut = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	if guarded && uint64(ut) >= m.MaxMem || !guarded && uint64(ut)|(m.MemSize.Load()-uint64(ut+int64(_consts[46]))) >= 1<<48 {
		panic(oob{})
	}
	ah0 = int32(*(*uint8)(unsafe.Add(a, uint64(ut)+uint64(_consts[42]))))
	if ah0&128 == 0 {
		goto vb
	}
	aqZ = *(*int64)(unsafe.Add(a, uint64(l1)))
	Bl = aqZ + 288
	yF = 31
	Bm = 4
	os = Bl + base.I64_extend_i32_u(c&yF)<<(uint(Bm)%64)
	ot = Bl + base.I64_extend_i32_u(int32(uint32(c)>>16)&yF)<<(uint(Bm)%64)
	if guarded && uint64(ot) >= m.MaxMem || !guarded && uint64(ot)|(m.MemSize.Load()-uint64(ot+16)) >= 1<<48 {
		panic(oob{})
	}
	aq0 = *(*int64)(unsafe.Add(a, uint64(ot)+8))
	ou = Bl + base.I64_extend_i32_u(int32(uint32(c)>>5)&yF)<<(uint(Bm)%64)
	if guarded && uint64(ou) >= m.MaxMem || !guarded && uint64(ou)|(m.MemSize.Load()-uint64(ou+16)) >= 1<<48 {
		panic(oob{})
	}
	aq1 = *(*int64)(unsafe.Add(a, uint64(ou)+8))
	Yr = base.I64_extend_i32_u(int32(uint32(c) >> 10))
	if guarded && uint64(os) >= m.MaxMem || !guarded && uint64(os)|(m.MemSize.Load()-uint64(os+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(os)+8)) = base.I64_rotr(aq0^aq1, Yr)
	aq2 = *(*int64)(unsafe.Add(a, uint64(ot)))
	aq3 = *(*int64)(unsafe.Add(a, uint64(ou)))
	*(*int64)(unsafe.Add(a, uint64(os))) = base.I64_rotr(aq2^aq3, Yr)
	KG = 0
vc:
	l = KG
	goto a
vb:
	or = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(or) >= m.MaxMem || !guarded && uint64(or)|(m.MemSize.Load()-uint64(or+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(or)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(or)+8)) = 3
	KG = 2
	goto vc
i0:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(KH)
	hC = b
	goto J
iO:
	Yv = base.I64_extend32_s(UD)
	goto iP
iD:
	Yw = Br
	goto iE
h4:
	if guarded && uint64(b+144+cm&255) >= m.MaxMem || !guarded && uint64(b+144+cm&255)|(m.MemSize.Load()-uint64(b+144+cm&255+1)) >= 1<<48 {
		panic(oob{})
	}
	aii = int32(*(*uint8)(unsafe.Add(a, uint64(b+144+cm&255))))
	KY = aii
	goto h5
h6:
	if guarded && uint64(b+144+oC&255) >= m.MaxMem || !guarded && uint64(b+144+oC&255)|(m.MemSize.Load()-uint64(b+144+oC&255+1)) >= 1<<48 {
		panic(oob{})
	}
	aij = int32(*(*uint8)(unsafe.Add(a, uint64(b+144+oC&255))))
	KZ = aij
	goto h7
h8:
	if guarded && uint64(b+144+oD&255) >= m.MaxMem || !guarded && uint64(b+144+oD&255)|(m.MemSize.Load()-uint64(b+144+oD&255+1)) >= 1<<48 {
		panic(oob{})
	}
	aik = int32(*(*uint8)(unsafe.Add(a, uint64(b+144+oD&255))))
	K0 = aik
	goto h9
ia:
	if guarded && uint64(b+144+oE&255) >= m.MaxMem || !guarded && uint64(b+144+oE&255)|(m.MemSize.Load()-uint64(b+144+oE&255+1)) >= 1<<48 {
		panic(oob{})
	}
	ail = int32(*(*uint8)(unsafe.Add(a, uint64(b+144+oE&255))))
	K1 = ail
	goto ib
ic:
	if guarded && uint64(b+144+oF&255) >= m.MaxMem || !guarded && uint64(b+144+oF&255)|(m.MemSize.Load()-uint64(b+144+oF&255+1)) >= 1<<48 {
		panic(oob{})
	}
	aim = int32(*(*uint8)(unsafe.Add(a, uint64(b+144+oF&255))))
	K2 = aim
	goto id
ie:
	if guarded && uint64(b+144+oG&255) >= m.MaxMem || !guarded && uint64(b+144+oG&255)|(m.MemSize.Load()-uint64(b+144+oG&255+1)) >= 1<<48 {
		panic(oob{})
	}
	ain = int32(*(*uint8)(unsafe.Add(a, uint64(b+144+oG&255))))
	K3 = ain
	goto ig
ih:
	if guarded && uint64(b+144+oH&255) >= m.MaxMem || !guarded && uint64(b+144+oH&255)|(m.MemSize.Load()-uint64(b+144+oH&255+1)) >= 1<<48 {
		panic(oob{})
	}
	aio = int32(*(*uint8)(unsafe.Add(a, uint64(b+144+oH&255))))
	K4 = aio
	goto ii
ij:
	if guarded && uint64(b+144+oI&255) >= m.MaxMem || !guarded && uint64(b+144+oI&255)|(m.MemSize.Load()-uint64(b+144+oI&255+1)) >= 1<<48 {
		panic(oob{})
	}
	aip = int32(*(*uint8)(unsafe.Add(a, uint64(b+144+oI&255))))
	K5 = aip
	goto ik
il:
	if guarded && uint64(b+144+aO&255) >= m.MaxMem || !guarded && uint64(b+144+aO&255)|(m.MemSize.Load()-uint64(b+144+aO&255+1)) >= 1<<48 {
		panic(oob{})
	}
	aiq = int32(*(*uint8)(unsafe.Add(a, uint64(b+144+aO&255))))
	K6 = aiq
	goto im
in:
	if guarded && uint64(b+144+oJ&255) >= m.MaxMem || !guarded && uint64(b+144+oJ&255)|(m.MemSize.Load()-uint64(b+144+oJ&255+1)) >= 1<<48 {
		panic(oob{})
	}
	air = int32(*(*uint8)(unsafe.Add(a, uint64(b+144+oJ&255))))
	K7 = air
	goto io
ip:
	if guarded && uint64(b+144+oK&255) >= m.MaxMem || !guarded && uint64(b+144+oK&255)|(m.MemSize.Load()-uint64(b+144+oK&255+1)) >= 1<<48 {
		panic(oob{})
	}
	ais = int32(*(*uint8)(unsafe.Add(a, uint64(b+144+oK&255))))
	K8 = ais
	goto iq
ir:
	if guarded && uint64(b+144+oL&255) >= m.MaxMem || !guarded && uint64(b+144+oL&255)|(m.MemSize.Load()-uint64(b+144+oL&255+1)) >= 1<<48 {
		panic(oob{})
	}
	ait = int32(*(*uint8)(unsafe.Add(a, uint64(b+144+oL&255))))
	K9 = ait
	goto is
it:
	if guarded && uint64(b+144+oM&255) >= m.MaxMem || !guarded && uint64(b+144+oM&255)|(m.MemSize.Load()-uint64(b+144+oM&255+1)) >= 1<<48 {
		panic(oob{})
	}
	aiu = int32(*(*uint8)(unsafe.Add(a, uint64(b+144+oM&255))))
	La = aiu
	goto iu
iv:
	if guarded && uint64(b+144+oN&255) >= m.MaxMem || !guarded && uint64(b+144+oN&255)|(m.MemSize.Load()-uint64(b+144+oN&255+1)) >= 1<<48 {
		panic(oob{})
	}
	aiv = int32(*(*uint8)(unsafe.Add(a, uint64(b+144+oN&255))))
	Lb = aiv
	goto iw
ix:
	if guarded && uint64(b+144+oO&255) >= m.MaxMem || !guarded && uint64(b+144+oO&255)|(m.MemSize.Load()-uint64(b+144+oO&255+1)) >= 1<<48 {
		panic(oob{})
	}
	aiw = int32(*(*uint8)(unsafe.Add(a, uint64(b+144+oO&255))))
	Lc = aiw
	goto iy
iz:
	if guarded && uint64(b+144+oP) >= m.MaxMem || !guarded && uint64(b+144+oP)|(m.MemSize.Load()-uint64(b+144+oP+1)) >= 1<<48 {
		panic(oob{})
	}
	aix = int32(*(*uint8)(unsafe.Add(a, uint64(b+144+oP))))
	Ld = aix
	goto iA
iB:
	Yz = base.I64_extend_i32_u((K6&jO|K7<<(uint(sj)%32))&Le|(K9<<(uint(sk)%32)|K8&jO<<(uint(sl)%32))) | base.I64_extend_i32_u((La&jO|Lb<<(uint(sj)%32))&Le|(Ld<<(uint(sk)%32)|Lc&jO<<(uint(sl)%32)))<<(uint(Yy)%64)
	goto iC
h0:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	oQ = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(oQ) >= m.MaxMem || !guarded && uint64(oQ)|(m.MemSize.Load()-uint64(oQ+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(oQ)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(oQ)+8)) = 3
	l = 2
	goto a
h3:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+152)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+144)) = uA
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+160)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = uz
	if guarded && uint64(b+144+bi<<3) >= m.MaxMem || !guarded && uint64(b+144+bi<<3)|(m.MemSize.Load()-uint64(b+144+bi<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	ari = *(*int64)(unsafe.Add(a, uint64(b+144+bi<<3)))
	uB = ari
	goto bd
h2:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+152)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+144)) = uA
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+160)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = uz
	if guarded && uint64(b+144+bi<<2) >= m.MaxMem || !guarded && uint64(b+144+bi<<2)|(m.MemSize.Load()-uint64(b+144+bi<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	arh = int64(*(*uint32)(unsafe.Add(a, uint64(b+144+bi<<2))))
	uB = arh
	goto bd
h1:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+152)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+144)) = uA
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+160)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = uz
	if guarded && uint64(b+144+bi<<1) >= m.MaxMem || !guarded && uint64(b+144+bi<<1)|(m.MemSize.Load()-uint64(b+144+bi<<1+2)) >= 1<<48 {
		panic(oob{})
	}
	arg = int64(*(*uint16)(unsafe.Add(a, uint64(b+144+bi<<1))))
	uB = arg
	goto bd
hS:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	oS = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(oS) >= m.MaxMem || !guarded && uint64(oS)|(m.MemSize.Load()-uint64(oS+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(oS)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(oS)+8)) = 3
	l = 2
	goto a
hT:
	if guarded && uint64(e+base.I64_extend_i32_u(bD)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(bD)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(bD)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	arj = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(bD)<<3)))
	oT = arj
	goto hU
bB:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+152)) >= 1<<48 {
		panic(oob{})
	}
	ark = *(*int64)(unsafe.Add(a, uint64(b)+144))
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+160)) >= 1<<48 {
		panic(oob{})
	}
	arl = *(*int64)(unsafe.Add(a, uint64(b)+152))
	YC = ark
	YD = arl
	goto hY
hX:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+152)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+144)) = uD
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+160)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = uC
	if guarded && uint64(b+144+bj<<3) >= m.MaxMem || !guarded && uint64(b+144+bj<<3)|(m.MemSize.Load()-uint64(b+144+bj<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144+bj<<3))) = oT
	goto bB
hW:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+152)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+144)) = uD
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+160)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = uC
	if guarded && uint64(b+144+bj<<2) >= m.MaxMem || !guarded && uint64(b+144+bj<<2)|(m.MemSize.Load()-uint64(b+144+bj<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint32)(unsafe.Add(a, uint64(b+144+bj<<2))) = uint32(oT)
	goto bB
hV:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+152)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+144)) = uD
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+160)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = uC
	if guarded && uint64(b+144+bj<<1) >= m.MaxMem || !guarded && uint64(b+144+bj<<1)|(m.MemSize.Load()-uint64(b+144+bj<<1+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(b+144+bj<<1))) = uint16(oT)
	goto bB
vd:
	oW = e + base.I64_extend_i32_u(bD)<<4
	if guarded && uint64(oW) >= m.MaxMem || !guarded && uint64(oW)|(m.MemSize.Load()-uint64(oW+304)) >= 1<<48 {
		panic(oob{})
	}
	Bs = *(*int64)(unsafe.Add(a, uint64(oW)+296))
	Bt = *(*int64)(unsafe.Add(a, uint64(oW)+288))
	cu = base.I64_extend_i32_u(jc)
	switch bt - 1 {
	case 0:
		goto ve
	case 1:
		goto vf
	default:
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+152)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+144)) = Bt
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+160)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = Bs
	if guarded && uint64(b+144+cu) >= m.MaxMem || !guarded && uint64(b+144+cu)|(m.MemSize.Load()-uint64(b+144+cu+1)) >= 1<<48 {
		panic(oob{})
	}
	arm = int64(*(*uint8)(unsafe.Add(a, uint64(b+144+cu))))
	Bu = arm
cZ:
	Lg = 0
	if bC == 31 {
		l = Lg
		goto a
	}
	YE = base.I64_extend_i32_u(int32(56) << (uint(bt) % 32))
	YF = Bu << (uint(YE) % 64) >> (uint(YE) % 64)
	if 1073741823 < uint32(c) {
		goto vg
	}
	YG = YF & 4294967295
vh:
	if guarded && uint64(e+base.I64_extend_i32_u(bC)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(bC)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(bC)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(bC)<<3))) = YG
	l = Lg
	goto a
hO:
	if base.B2i32(bt != 2)|base.B2i32(1073741823 < uint32(c)) != 0 {
		goto vd
	}
	goto hP
vf:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+152)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+144)) = Bt
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+160)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = Bs
	if guarded && uint64(b+144+cu<<2) >= m.MaxMem || !guarded && uint64(b+144+cu<<2)|(m.MemSize.Load()-uint64(b+144+cu<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	aro = int64(*(*uint32)(unsafe.Add(a, uint64(b+144+cu<<2))))
	Bu = aro
	goto cZ
ve:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+152)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+144)) = Bt
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+160)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = Bs
	if guarded && uint64(b+144+cu<<1) >= m.MaxMem || !guarded && uint64(b+144+cu<<1)|(m.MemSize.Load()-uint64(b+144+cu<<1+2)) >= 1<<48 {
		panic(oob{})
	}
	arn = int64(*(*uint16)(unsafe.Add(a, uint64(b+144+cu<<1))))
	Bu = arn
	goto cZ
vg:
	YG = YF
	goto vh
cv:
	if bD != 31 {
		goto vi
	}
	Bv = 0
vj:
	sp = 0
	Lh = 25
	jP = int32(8) << (uint(bt) % 32) << (uint(Lh) % 32) >> (uint(Lh) % 32)
	aiO = base.B2i32(jP < sp)
	if jP < sp {
		uE = Bv
		goto c0
	}
	yG = jP & 127
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+145)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+144)) = uint8(yG)
	YH = -1
	YI = Bv & (YH<<(uint(base.I64_extend_i32_s(jP))%64) ^ YH)
	if jP < sp {
		uE = YI
		goto c0
	}
	Bw = YI
	yH = yG
	Li = yG
vk:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Lj = yH << 1 & 126
	*(*uint8)(unsafe.Add(a, uint64(b)+144)) = uint8(Lj)
	YJ = Bw<<(uint(base.I64_extend_i32_u(Li))%64) | Bw
	Lk = yH << 26 >> 25
	if 0 <= Lk {
		Bw = YJ
		yH = Lk
		Li = Lj
		goto vk
	}
	uE = YJ
c0:
	oY = e + base.I64_extend_i32_u(bC)<<4
	if 1073741823 < uint32(c) {
		goto vl
	}
	YK = 0
vm:
	if guarded && uint64(oY) >= m.MaxMem || !guarded && uint64(oY)|(m.MemSize.Load()-uint64(oY+304)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(oY)+296)) = YK
	*(*int64)(unsafe.Add(a, uint64(oY)+288)) = uE
	l = sp
	goto a
vi:
	if guarded && uint64(e+base.I64_extend_i32_u(bD)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(bD)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(bD)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	arp = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(bD)<<3)))
	Bv = arp
	goto vj
vl:
	YK = uE
	goto vm
cu:
	YL = e + 288
	o0 = YL + base.I64_extend_i32_u(bD)<<4
	if guarded && uint64(o0) >= m.MaxMem || !guarded && uint64(o0)|(m.MemSize.Load()-uint64(o0+16)) >= 1<<48 {
		panic(oob{})
	}
	uF = *(*int64)(unsafe.Add(a, uint64(o0)+8))
	uG = *(*int64)(unsafe.Add(a, uint64(o0)))
	bk = base.I64_extend_i32_u(jc)
	switch bt - 1 {
	case 0:
		goto vn
	case 1:
		goto vo
	case 2:
		goto vp
	default:
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+152)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+144)) = uG
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+160)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = uF
	if guarded && uint64(b+144+bk) >= m.MaxMem || !guarded && uint64(b+144+bk)|(m.MemSize.Load()-uint64(b+144+bk+1)) >= 1<<48 {
		panic(oob{})
	}
	arq = int64(*(*uint8)(unsafe.Add(a, uint64(b+144+bk))))
	o1 = arq
bC:
	sq = 0
	Ll = 25
	jQ = int32(8) << (uint(bt) % 32) << (uint(Ll) % 32) >> (uint(Ll) % 32)
	aiP = base.B2i32(jQ < sq)
	if jQ < sq {
		uH = o1
		goto c1
	}
	yI = jQ & 127
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+145)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+144)) = uint8(yI)
	YM = -1
	YN = o1 & (YM<<(uint(base.I64_extend_i32_s(jQ))%64) ^ YM)
	if jQ < sq {
		uH = YN
		goto c1
	}
	Bx = YN
	yJ = yI
	Lm = yI
vq:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Ln = yJ << 1 & 126
	*(*uint8)(unsafe.Add(a, uint64(b)+144)) = uint8(Ln)
	YO = Bx<<(uint(base.I64_extend_i32_u(Lm))%64) | Bx
	Lo = yJ << 26 >> 25
	if 0 <= Lo {
		Bx = YO
		yJ = Lo
		Lm = Ln
		goto vq
	}
	uH = YO
c1:
	o2 = YL + base.I64_extend_i32_u(bC)<<4
	if 1073741823 < uint32(c) {
		goto vr
	}
	YP = 0
vs:
	if guarded && uint64(o2) >= m.MaxMem || !guarded && uint64(o2)|(m.MemSize.Load()-uint64(o2+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(o2)+8)) = YP
	*(*int64)(unsafe.Add(a, uint64(o2))) = uH
	l = sq
	goto a
vp:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+152)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+144)) = uG
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+160)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = uF
	if guarded && uint64(b+144+bk<<3) >= m.MaxMem || !guarded && uint64(b+144+bk<<3)|(m.MemSize.Load()-uint64(b+144+bk<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	art = *(*int64)(unsafe.Add(a, uint64(b+144+bk<<3)))
	o1 = art
	goto bC
vo:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+152)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+144)) = uG
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+160)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = uF
	if guarded && uint64(b+144+bk<<2) >= m.MaxMem || !guarded && uint64(b+144+bk<<2)|(m.MemSize.Load()-uint64(b+144+bk<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	ars = int64(*(*uint32)(unsafe.Add(a, uint64(b+144+bk<<2))))
	o1 = ars
	goto bC
vn:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+152)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+144)) = uG
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+160)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = uF
	if guarded && uint64(b+144+bk<<1) >= m.MaxMem || !guarded && uint64(b+144+bk<<1)|(m.MemSize.Load()-uint64(b+144+bk<<1+2)) >= 1<<48 {
		panic(oob{})
	}
	arr = int64(*(*uint16)(unsafe.Add(a, uint64(b+144+bk<<1))))
	o1 = arr
	goto bC
vr:
	YP = uH
	goto vs
hB:
	if guarded && uint64(e+base.I64_extend_i32_u(c0)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(c0)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(c0)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	aru = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(c0)<<3)))
	ea = aru
	goto hC
hD:
	uI = ea
	goto hE
f:
	YV = b + 144
	YW = b + 224
	NM = 0
	NN = 31
	jS = c & NN
	if jS == NN {
		ak = YV
		al = YW
		av = NM
		goto b
	}
	if c < 0 {
		goto vt
	}
	YX = a0 & 4294967295
vu:
	if guarded && uint64(e+base.I64_extend_i32_u(jS)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(jS)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(jS)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(jS)<<3))) = YX
	ak = YV
	al = YW
	av = NM
	goto b
vv:
	aiU = base.I32_div_u_s(base.I32_wrap_i64(cv), base.I32_wrap_i64(ea))
	a0 = base.I64_extend_i32_u(aiU)
	goto f
vw:
	a0 = (0 - cv) & 4294967295
	goto f
hH:
	if c < 0 {
		goto vx
	}
	Lr = base.I32_wrap_i64(ea)
	yK = Lr & 31
	sr = base.I32_wrap_i64(cv)
	switch base.I32_wrap_i64(base.I64_extend_i32_u(hS)&3) - 1 {
	case 0:
		goto vy
	case 1:
		goto vz
	case 2:
		goto vA
	default:
	}
	a0 = base.I64_extend_i32_u(sr << (uint(yK) % 32))
	goto f
hG:
	YR = 0
	if uI == YR {
		a0 = YR
		goto f
	}
	if c < 0 {
		goto vB
	}
	Lq = base.I32_wrap_i64(ea)
	if Lq == -1 {
		goto vw
	}
	aiR = base.I32_div_s(base.I32_wrap_i64(cv), Lq)
	a0 = base.I64_extend_i32_u(aiR)
	goto f
hF:
	YQ = 0
	if uI == YQ {
		a0 = YQ
		goto f
	}
	if 0 <= c {
		goto vv
	}
	arv = base.I64_div_u_s(cv, ea)
	a0 = arv
	goto f
vB:
	if ea == -1 {
		a0 = 0 - cv
		goto f
	}
	arw = base.I64_div_s(cv, ea)
	a0 = arw
	goto f
vx:
	if c < 0 {
		goto vC
	}
	YS = 31
vD:
	uJ = uI & YS
	switch base.I32_wrap_i64(base.I64_extend_i32_u(hS)&3) - 1 {
	case 0:
		goto vE
	case 1:
		goto vF
	case 2:
		goto vG
	default:
	}
	a0 = cv << (uint(uJ) % 64)
	goto f
vC:
	YS = 63
	goto vD
vG:
	a0 = base.I64_rotr(cv, uJ)
	goto f
vF:
	a0 = cv >> (uint(uJ) % 64)
	goto f
vE:
	a0 = int64(uint64(cv) >> (uint(uJ) % 64))
	goto f
vA:
	a0 = base.I64_extend_i32_u(base.I32_rotr(sr, Lr))
	goto f
vz:
	a0 = base.I64_extend_i32_u(sr >> (uint(yK) % 32))
	goto f
vy:
	a0 = base.I64_extend_i32_u(int32(uint32(sr) >> (uint(yK) % 32)))
	goto f
hI:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	o3 = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(o3) >= m.MaxMem || !guarded && uint64(o3)|(m.MemSize.Load()-uint64(o3+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(o3)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(o3)+8)) = 3
	ak = b + 144
	al = b + 224
	av = 2
	goto b
vH:
	if cY != 31 {
		goto vI
	}
	hT = 0
vJ:
	if c0 != 31 {
		goto vK
	}
	uL = 0
vL:
	f = hT ^ base.I32_wrap_i64(uL)
	if c&4096 != 0 {
		goto vM
	}
	switch base.I32_wrap_i64(base.I64_extend_i32_u(hS)&3) - 1 {
	case 0:
		goto vN
	case 1:
		goto vO
	case 2:
		goto vP
	default:
	}
	fH = 31
	eu = f<<24>>(uint(fH)%32)&-306674912 ^ (f<<25>>(uint(fH)%32)&1994146192 ^ (f<<26>>(uint(fH)%32)&997073096 ^ (f<<27>>(uint(fH)%32)&498536548 ^ (f<<28>>(uint(fH)%32)&249268274 ^ (f<<29>>(uint(fH)%32)&124634137 ^ (f<<30>>(uint(fH)%32)&-301047508 ^ ((0-f&1)&1996959894 ^ int32(uint32(hT)>>8))))))))
F:
	NK = 0
	YT = b + 144
	YU = b + 224
	NL = 31
	jR = c & NL
	if jR == NL {
		ak = YT
		al = YU
		av = NK
		goto b
	}
	if guarded && uint64(e+base.I64_extend_i32_u(jR)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(jR)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(jR)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(jR)<<3))) = base.I64_extend_i32_u(eu)
	ak = YT
	al = YU
	av = NK
	goto b
hJ:
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	uK = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	if guarded && uint64(uK) >= m.MaxMem || !guarded && uint64(uK)|(m.MemSize.Load()-uint64(uK+int64(_consts[46]))) >= 1<<48 {
		panic(oob{})
	}
	aiS = int32(*(*uint8)(unsafe.Add(a, uint64(uK)+uint64(_consts[42]))))
	if aiS&16 != 0 {
		goto vH
	}
	goto hK
vI:
	if guarded && uint64(e+base.I64_extend_i32_u(cY)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(cY)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(cY)<<3+4)) >= 1<<48 {
		panic(oob{})
	}
	aiT = *(*int32)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(cY)<<3)))
	hT = aiT
	goto vJ
vK:
	if guarded && uint64(e+base.I64_extend_i32_u(c0)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(c0)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(c0)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	arx = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(c0)<<3)))
	uL = arx
	goto vL
vM:
	switch base.I32_wrap_i64(base.I64_extend_i32_u(hS)&3) - 1 {
	case 0:
		goto vQ
	case 1:
		goto vR
	case 2:
		goto vS
	default:
	}
	fF = 31
	eu = f<<24>>(uint(fF)%32)&-2097792136 ^ (f<<25>>(uint(fF)%32)&1098587580 ^ (f<<26>>(uint(fF)%32)&549293790 ^ (f<<27>>(uint(fF)%32)&274646895 ^ (f<<28>>(uint(fF)%32)&-1965467441 ^ (f<<29>>(uint(fF)%32)&-946170081 ^ (f<<30>>(uint(fF)%32)&-516198153 ^ ((0-f&1)&-227835133 ^ int32(uint32(hT)>>8))))))))
	goto F
vS:
	Lw = 6
	o = 31
	Lx = -516198153
	Ly = 7
	Lz = -227835133
	LA = 8
	LB = -71042311
	LC = 9
	LD = -15219196
	LE = 10
	LF = 2139874050
	LG = 11
	LH = 1069937025
	LI = 12
	LJ = -1659583560
	LK = 13
	LL = 1317691868
	LM = 14
	LN = 658845934
	LO = 15
	LP = 329422967
	LQ = 16
	LR = -1960347837
	LS = 17
	LT = -949649191
	LU = 18
	LV = -515572972
	LW = 19
	LX = 1889697162
	LY = 20
	LZ = 944848581
	L0 = 21
	Ma = -1629576166
	Mb = 22
	Mc = 1332695565
	Md = 23
	Me = -1522429314
	Mf = 24
	Mg = 1386268991
	Mh = 25
	Mi = -1415159833
	Mj = 26
	Mk = -685435765
	Ml = 27
	Mm = -379276995
	Mn = 28
	Mo = -163290138
	Mp = 29
	Mq = 2065838579
	Mr = 0
	ss = 1
	Ms = -582636872
	Mt = 30
	Mu = -1083759743
	Mv = -2097792136
	Mw = f<<(uint(Lw)%32)>>(uint(o)%32)&Lx ^ (f<<(uint(Ly)%32)>>(uint(o)%32)&Lz ^ (f<<(uint(LA)%32)>>(uint(o)%32)&LB ^ (f<<(uint(LC)%32)>>(uint(o)%32)&LD ^ (f<<(uint(LE)%32)>>(uint(o)%32)&LF ^ (f<<(uint(LG)%32)>>(uint(o)%32)&LH ^ (f<<(uint(LI)%32)>>(uint(o)%32)&LJ ^ (f<<(uint(LK)%32)>>(uint(o)%32)&LL ^ (f<<(uint(LM)%32)>>(uint(o)%32)&LN ^ (f<<(uint(LO)%32)>>(uint(o)%32)&LP ^ (f<<(uint(LQ)%32)>>(uint(o)%32)&LR ^ (f<<(uint(LS)%32)>>(uint(o)%32)&LT ^ (f<<(uint(LU)%32)>>(uint(o)%32)&LV ^ (f<<(uint(LW)%32)>>(uint(o)%32)&LX ^ (f<<(uint(LY)%32)>>(uint(o)%32)&LZ ^ (f<<(uint(L0)%32)>>(uint(o)%32)&Ma ^ (f<<(uint(Mb)%32)>>(uint(o)%32)&Mc ^ (f<<(uint(Md)%32)>>(uint(o)%32)&Me ^ (f<<(uint(Mf)%32)>>(uint(o)%32)&Mg ^ (f<<(uint(Mh)%32)>>(uint(o)%32)&Mi ^ (f<<(uint(Mj)%32)>>(uint(o)%32)&Mk ^ (f<<(uint(Ml)%32)>>(uint(o)%32)&Mm ^ (f<<(uint(Mn)%32)>>(uint(o)%32)&Mo ^ (f<<(uint(Mp)%32)>>(uint(o)%32)&Mq ^ ((Mr-f&ss)&Ms ^ (f<<(uint(Mt)%32)>>(uint(o)%32)&Mu ^ (base.I32_wrap_i64(int64(uint64(uL)>>32)) ^ f>>(uint(o)%32)&Mv))))))))))))))))))))))))))
	Mx = 5
	My = -946170081
	Mz = Mw ^ f<<(uint(Mx)%32)>>(uint(o)%32)&My
	MA = 4
	MB = -1965467441
	MC = 3
	MD = 274646895
	fG = Mz ^ (f<<(uint(MA)%32)>>(uint(o)%32)&MB ^ f<<(uint(MC)%32)>>(uint(o)%32)&MD)
	ME = 2
	MF = 549293790
	MG = 1098587580
	ag = f<<(uint(ME)%32)>>(uint(o)%32)&MF ^ f<<(uint(ss)%32)>>(uint(o)%32)&MG ^ fG
	eu = fG>>(uint(o)%32)&Mv ^ Mw<<(uint(LU)%32)>>(uint(o)%32)&LV ^ Mz<<(uint(Mx)%32)>>(uint(o)%32)&My ^ (Mr-fG&ss)&Ms ^ fG<<(uint(LS)%32)>>(uint(o)%32)&LT ^ fG<<(uint(Lw)%32)>>(uint(o)%32)&Lx ^ fG<<(uint(MA)%32)>>(uint(o)%32)&MB ^ fG<<(uint(MC)%32)>>(uint(o)%32)&MD ^ ag<<(uint(Mt)%32)>>(uint(o)%32)&Mu ^ ag<<(uint(Mp)%32)>>(uint(o)%32)&Mq ^ ag<<(uint(Mn)%32)>>(uint(o)%32)&Mo ^ ag<<(uint(Ml)%32)>>(uint(o)%32)&Mm ^ ag<<(uint(Mj)%32)>>(uint(o)%32)&Mk ^ ag<<(uint(Mh)%32)>>(uint(o)%32)&Mi ^ ag<<(uint(Mf)%32)>>(uint(o)%32)&Mg ^ ag<<(uint(Md)%32)>>(uint(o)%32)&Me ^ ag<<(uint(Mb)%32)>>(uint(o)%32)&Mc ^ ag<<(uint(L0)%32)>>(uint(o)%32)&Ma ^ ag<<(uint(LY)%32)>>(uint(o)%32)&LZ ^ ag<<(uint(LW)%32)>>(uint(o)%32)&LX ^ ag<<(uint(LQ)%32)>>(uint(o)%32)&LR ^ ag<<(uint(LO)%32)>>(uint(o)%32)&LP ^ ag<<(uint(LM)%32)>>(uint(o)%32)&LN ^ ag<<(uint(LK)%32)>>(uint(o)%32)&LL ^ ag<<(uint(LI)%32)>>(uint(o)%32)&LJ ^ ag<<(uint(LG)%32)>>(uint(o)%32)&LH ^ ag<<(uint(LE)%32)>>(uint(o)%32)&LF ^ ag<<(uint(LC)%32)>>(uint(o)%32)&LD ^ ag<<(uint(LA)%32)>>(uint(o)%32)&LB ^ ag<<(uint(Ly)%32)>>(uint(o)%32)&Lz ^ ag<<(uint(ME)%32)>>(uint(o)%32)&MF ^ ag<<(uint(ss)%32)>>(uint(o)%32)&MG
	goto F
vR:
	Lv = 1
	Q = 31
	eu = f<<(uint(Lv)%32)>>(uint(Q)%32)&1098587580 ^ (f<<2>>(uint(Q)%32)&549293790 ^ (f<<3>>(uint(Q)%32)&274646895 ^ (f<<4>>(uint(Q)%32)&-1965467441 ^ (f<<5>>(uint(Q)%32)&-946170081 ^ (f<<6>>(uint(Q)%32)&-516198153 ^ (f<<7>>(uint(Q)%32)&-227835133 ^ (f<<8>>(uint(Q)%32)&-71042311 ^ (f<<9>>(uint(Q)%32)&-15219196 ^ (f<<10>>(uint(Q)%32)&2139874050 ^ (f<<11>>(uint(Q)%32)&1069937025 ^ (f<<12>>(uint(Q)%32)&-1659583560 ^ (f<<13>>(uint(Q)%32)&1317691868 ^ (f<<14>>(uint(Q)%32)&658845934 ^ (f<<15>>(uint(Q)%32)&329422967 ^ (f<<16>>(uint(Q)%32)&-1960347837 ^ (f<<17>>(uint(Q)%32)&-949649191 ^ (f<<18>>(uint(Q)%32)&-515572972 ^ (f<<19>>(uint(Q)%32)&1889697162 ^ (f<<20>>(uint(Q)%32)&944848581 ^ (f<<21>>(uint(Q)%32)&-1629576166 ^ (f<<22>>(uint(Q)%32)&1332695565 ^ (f<<23>>(uint(Q)%32)&-1522429314 ^ (f<<24>>(uint(Q)%32)&1386268991 ^ (f<<25>>(uint(Q)%32)&-1415159833 ^ (f<<26>>(uint(Q)%32)&-685435765 ^ (f<<27>>(uint(Q)%32)&-379276995 ^ (f<<28>>(uint(Q)%32)&-163290138 ^ (f<<29>>(uint(Q)%32)&2065838579 ^ ((0-f&Lv)&-582636872 ^ (f<<30>>(uint(Q)%32)&-1083759743 ^ f>>(uint(Q)%32)&-2097792136))))))))))))))))))))))))))))))
	goto F
vQ:
	Lu = 16
	bv = 31
	eu = f<<(uint(Lu)%32)>>(uint(bv)%32)&-2097792136 ^ (f<<17>>(uint(bv)%32)&1098587580 ^ (f<<18>>(uint(bv)%32)&549293790 ^ (f<<19>>(uint(bv)%32)&274646895 ^ (f<<20>>(uint(bv)%32)&-1965467441 ^ (f<<21>>(uint(bv)%32)&-946170081 ^ (f<<22>>(uint(bv)%32)&-516198153 ^ (f<<23>>(uint(bv)%32)&-227835133 ^ (f<<24>>(uint(bv)%32)&-71042311 ^ (f<<25>>(uint(bv)%32)&-15219196 ^ (f<<26>>(uint(bv)%32)&2139874050 ^ (f<<27>>(uint(bv)%32)&1069937025 ^ (f<<28>>(uint(bv)%32)&-1659583560 ^ (f<<29>>(uint(bv)%32)&1317691868 ^ (f<<30>>(uint(bv)%32)&658845934 ^ ((0-f&1)&329422967 ^ int32(uint32(hT)>>(uint(Lu)%32)))))))))))))))))
	goto F
vP:
	MJ = 9
	p = 31
	MK = -260485371
	ML = 10
	MM = -1786501982
	MN = 11
	MO = 1254232657
	MP = 12
	MQ = -925267448
	MR = 13
	MS = 1684849924
	MT = 14
	MU = 842424962
	MV = 15
	MW = 421212481
	MX = 16
	MY = -516613248
	MZ = 17
	M0 = 1889177024
	M1 = 18
	M2 = 944588512
	M3 = 19
	M4 = 472294256
	M5 = 20
	M6 = 236147128
	M7 = 21
	M8 = 118073564
	M9 = 22
	Na = 59036782
	Nb = 23
	Nc = 29518391
	Nd = 24
	Ne = -312887749
	Nf = 25
	Ng = -1693165507
	Nh = 26
	Ni = -1607291074
	Nj = 27
	Nk = 1343838111
	Nl = 28
	Nm = -978048785
	Nn = 29
	No = -1889364137
	Np = 0
	st = 1
	Nq = -1195612315
	Nr = 30
	Ns = -1442199413
	Nt = -306674912
	Nu = f<<(uint(MJ)%32)>>(uint(p)%32)&MK ^ (f<<(uint(ML)%32)>>(uint(p)%32)&MM ^ (f<<(uint(MN)%32)>>(uint(p)%32)&MO ^ (f<<(uint(MP)%32)>>(uint(p)%32)&MQ ^ (f<<(uint(MR)%32)>>(uint(p)%32)&MS ^ (f<<(uint(MT)%32)>>(uint(p)%32)&MU ^ (f<<(uint(MV)%32)>>(uint(p)%32)&MW ^ (f<<(uint(MX)%32)>>(uint(p)%32)&MY ^ (f<<(uint(MZ)%32)>>(uint(p)%32)&M0 ^ (f<<(uint(M1)%32)>>(uint(p)%32)&M2 ^ (f<<(uint(M3)%32)>>(uint(p)%32)&M4 ^ (f<<(uint(M5)%32)>>(uint(p)%32)&M6 ^ (f<<(uint(M7)%32)>>(uint(p)%32)&M8 ^ (f<<(uint(M9)%32)>>(uint(p)%32)&Na ^ (f<<(uint(Nb)%32)>>(uint(p)%32)&Nc ^ (f<<(uint(Nd)%32)>>(uint(p)%32)&Ne ^ (f<<(uint(Nf)%32)>>(uint(p)%32)&Ng ^ (f<<(uint(Nh)%32)>>(uint(p)%32)&Ni ^ (f<<(uint(Nj)%32)>>(uint(p)%32)&Nk ^ (f<<(uint(Nl)%32)>>(uint(p)%32)&Nm ^ (f<<(uint(Nn)%32)>>(uint(p)%32)&No ^ ((Np-f&st)&Nq ^ (f<<(uint(Nr)%32)>>(uint(p)%32)&Ns ^ (base.I32_wrap_i64(int64(uint64(uL)>>32)) ^ f>>(uint(p)%32)&Nt)))))))))))))))))))))))
	Nv = 8
	Nw = 998479947
	Nx = 7
	Ny = 1996959894
	Nz = 6
	NA = -301047508
	NB = 5
	NC = 124634137
	su = f<<(uint(Nv)%32)>>(uint(p)%32)&Nw ^ (f<<(uint(Nx)%32)>>(uint(p)%32)&Ny ^ (f<<(uint(Nz)%32)>>(uint(p)%32)&NA ^ f<<(uint(NB)%32)>>(uint(p)%32)&NC)) ^ Nu
	ND = 4
	NE = 249268274
	NF = 3
	NG = 498536548
	et = f<<(uint(ND)%32)>>(uint(p)%32)&NE ^ f<<(uint(NF)%32)>>(uint(p)%32)&NG ^ su
	NH = 2
	NI = 997073096
	NJ = 1994146192
	au = f<<(uint(NH)%32)>>(uint(p)%32)&NI ^ f<<(uint(st)%32)>>(uint(p)%32)&NJ ^ et
	eu = Nu<<(uint(M9)%32)>>(uint(p)%32)&Na ^ su>>(uint(p)%32)&Nt ^ (Np-su&st)&Nq ^ su<<(uint(M7)%32)>>(uint(p)%32)&M8 ^ et<<(uint(Nr)%32)>>(uint(p)%32)&Ns ^ et<<(uint(Nn)%32)>>(uint(p)%32)&No ^ et<<(uint(Nh)%32)>>(uint(p)%32)&Ni ^ et<<(uint(M5)%32)>>(uint(p)%32)&M6 ^ et<<(uint(M3)%32)>>(uint(p)%32)&M4 ^ et<<(uint(MX)%32)>>(uint(p)%32)&MY ^ et<<(uint(MV)%32)>>(uint(p)%32)&MW ^ au<<(uint(Nl)%32)>>(uint(p)%32)&Nm ^ au<<(uint(Nj)%32)>>(uint(p)%32)&Nk ^ au<<(uint(Nf)%32)>>(uint(p)%32)&Ng ^ au<<(uint(Nd)%32)>>(uint(p)%32)&Ne ^ au<<(uint(Nb)%32)>>(uint(p)%32)&Nc ^ au<<(uint(M1)%32)>>(uint(p)%32)&M2 ^ au<<(uint(MZ)%32)>>(uint(p)%32)&M0 ^ au<<(uint(MT)%32)>>(uint(p)%32)&MU ^ au<<(uint(MR)%32)>>(uint(p)%32)&MS ^ au<<(uint(MP)%32)>>(uint(p)%32)&MQ ^ au<<(uint(MN)%32)>>(uint(p)%32)&MO ^ au<<(uint(ML)%32)>>(uint(p)%32)&MM ^ au<<(uint(MJ)%32)>>(uint(p)%32)&MK ^ au<<(uint(Nv)%32)>>(uint(p)%32)&Nw ^ au<<(uint(Nx)%32)>>(uint(p)%32)&Ny ^ au<<(uint(Nz)%32)>>(uint(p)%32)&NA ^ au<<(uint(NB)%32)>>(uint(p)%32)&NC ^ au<<(uint(ND)%32)>>(uint(p)%32)&NE ^ au<<(uint(NF)%32)>>(uint(p)%32)&NG ^ au<<(uint(NH)%32)>>(uint(p)%32)&NI ^ au<<(uint(st)%32)>>(uint(p)%32)&NJ
	goto F
vO:
	MI = 1
	R = 31
	eu = f<<(uint(MI)%32)>>(uint(R)%32)&1994146192 ^ (f<<2>>(uint(R)%32)&997073096 ^ (f<<3>>(uint(R)%32)&498536548 ^ (f<<4>>(uint(R)%32)&249268274 ^ (f<<5>>(uint(R)%32)&124634137 ^ (f<<6>>(uint(R)%32)&-301047508 ^ (f<<7>>(uint(R)%32)&1996959894 ^ (f<<8>>(uint(R)%32)&998479947 ^ (f<<9>>(uint(R)%32)&-260485371 ^ (f<<10>>(uint(R)%32)&-1786501982 ^ (f<<11>>(uint(R)%32)&1254232657 ^ (f<<12>>(uint(R)%32)&-925267448 ^ (f<<13>>(uint(R)%32)&1684849924 ^ (f<<14>>(uint(R)%32)&842424962 ^ (f<<15>>(uint(R)%32)&421212481 ^ (f<<16>>(uint(R)%32)&-516613248 ^ (f<<17>>(uint(R)%32)&1889177024 ^ (f<<18>>(uint(R)%32)&944588512 ^ (f<<19>>(uint(R)%32)&472294256 ^ (f<<20>>(uint(R)%32)&236147128 ^ (f<<21>>(uint(R)%32)&118073564 ^ (f<<22>>(uint(R)%32)&59036782 ^ (f<<23>>(uint(R)%32)&29518391 ^ (f<<24>>(uint(R)%32)&-312887749 ^ (f<<25>>(uint(R)%32)&-1693165507 ^ (f<<26>>(uint(R)%32)&-1607291074 ^ (f<<27>>(uint(R)%32)&1343838111 ^ (f<<28>>(uint(R)%32)&-978048785 ^ (f<<29>>(uint(R)%32)&-1889364137 ^ ((0-f&MI)&-1195612315 ^ (f<<30>>(uint(R)%32)&-1442199413 ^ f>>(uint(R)%32)&-306674912))))))))))))))))))))))))))))))
	goto F
vN:
	MH = 16
	bw = 31
	eu = f<<(uint(MH)%32)>>(uint(bw)%32)&-306674912 ^ (f<<17>>(uint(bw)%32)&1994146192 ^ (f<<18>>(uint(bw)%32)&997073096 ^ (f<<19>>(uint(bw)%32)&498536548 ^ (f<<20>>(uint(bw)%32)&249268274 ^ (f<<21>>(uint(bw)%32)&124634137 ^ (f<<22>>(uint(bw)%32)&-301047508 ^ (f<<23>>(uint(bw)%32)&1996959894 ^ (f<<24>>(uint(bw)%32)&998479947 ^ (f<<25>>(uint(bw)%32)&-260485371 ^ (f<<26>>(uint(bw)%32)&-1786501982 ^ (f<<27>>(uint(bw)%32)&1254232657 ^ (f<<28>>(uint(bw)%32)&-925267448 ^ (f<<29>>(uint(bw)%32)&1684849924 ^ (f<<30>>(uint(bw)%32)&842424962 ^ ((0-f&1)&421212481 ^ int32(uint32(hT)>>(uint(MH)%32)))))))))))))))))
	goto F
vt:
	YX = a0
	goto vu
q:
	Zu = b + 144
	Zv = b + 224
	N5 = 0
	N6 = 31
	jT = c & N6
	if jT == N6 {
		ak = Zu
		al = Zv
		av = N5
		goto b
	}
	if c < 0 {
		goto vT
	}
	Zw = cH & 4294967295
vU:
	if guarded && uint64(e+base.I64_extend_i32_u(jT)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(jT)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(jT)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(jT)<<3))) = Zw
	ak = Zu
	al = Zv
	av = N5
	goto b
vV:
	Ze = 56
	Zf = 65280
	Zg = 40
	Zh = 16711680
	Zi = 24
	Zj = 4278190080
	Zk = 8
	Zl = G<<(uint(Ze)%64) | G&Zf<<(uint(Zg)%64) | (G&Zh<<(uint(Zi)%64) | G&Zj<<(uint(Zk)%64)) | (int64(uint64(G)>>(uint(Zk)%64))&Zj | int64(uint64(G)>>(uint(Zi)%64))&Zh | (int64(uint64(G)>>(uint(Zg)%64))&Zf | int64(uint64(G)>>(uint(Ze)%64))))
	Zm = 4
	Zn = 1085102592571150095
	Zo = int64(uint64(Zl)>>(uint(Zm)%64))&Zn | Zl&Zn<<(uint(Zm)%64)
	Zp = 2
	Zq = 3689348814741910323
	Zr = int64(uint64(Zo)>>(uint(Zp)%64))&Zq | Zo&Zq<<(uint(Zp)%64)
	Zs = 1
	Zt = 6148914691236517205
	cH = int64(uint64(Zr)>>(uint(Zs)%64))&Zt | Zr&Zt<<(uint(Zs)%64)
	goto q
vW:
	Y7 = 56
	Y8 = 65280
	Y9 = 40
	Za = 16711680
	Zb = 24
	Zc = 4278190080
	Zd = 8
	cH = base.I64_rotl(G<<(uint(Y7)%64)|G&Y8<<(uint(Y9)%64)|(G&Za<<(uint(Zb)%64)|G&Zc<<(uint(Zd)%64))|(int64(uint64(G)>>(uint(Zd)%64))&Zc|int64(uint64(G)>>(uint(Zb)%64))&Za|(int64(uint64(G)>>(uint(Y9)%64))&Y8|int64(uint64(G)>>(uint(Y7)%64)))), int64(32))
	goto q
vX:
	Y0 = 56
	Y1 = 65280
	Y2 = 40
	Y3 = 16711680
	Y4 = 24
	Y5 = 4278190080
	Y6 = 8
	cH = G<<(uint(Y0)%64) | G&Y1<<(uint(Y2)%64) | (G&Y3<<(uint(Y4)%64) | G&Y5<<(uint(Y6)%64)) | (int64(uint64(G)>>(uint(Y6)%64))&Y5 | int64(uint64(G)>>(uint(Y4)%64))&Y3 | (int64(uint64(G)>>(uint(Y2)%64))&Y1 | int64(uint64(G)>>(uint(Y0)%64))))
	goto q
hz:
	if 0 <= c {
		cH = base.I64_extend_i32_u(base.I32_clz(base.I32_wrap_i64(G)))
		goto q
	}
	cH = base.I64_clz(G)
	goto q
hy:
	if c < 0 {
		goto vX
	}
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	o6 = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(o6) >= m.MaxMem || !guarded && uint64(o6)|(m.MemSize.Load()-uint64(o6+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(o6)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(o6)+8)) = 3
	ak = b + 144
	al = b + 224
	av = 2
	goto b
hx:
	if c < 0 {
		goto vW
	}
	sw = base.I32_wrap_i64(G)
	N2 = 24
	N3 = 65280
	N4 = 8
	cH = base.I64_extend_i32_u(sw<<(uint(N2)%32) | sw&N3<<(uint(N4)%32) | (int32(uint32(sw)>>(uint(N4)%32))&N3 | int32(uint32(sw)>>(uint(N2)%32))))
	goto q
hv:
	if c < 0 {
		goto vV
	}
	sv = base.I32_wrap_i64(G)
	NQ = 24
	NR = 65280
	NS = 8
	NT = sv<<(uint(NQ)%32) | sv&NR<<(uint(NS)%32) | (int32(uint32(sv)>>(uint(NS)%32))&NR | int32(uint32(sv)>>(uint(NQ)%32)))
	NU = 4
	NV = 252645135
	NW = int32(uint32(NT)>>(uint(NU)%32))&NV | NT&NV<<(uint(NU)%32)
	NX = 2
	NY = 858993459
	NZ = int32(uint32(NW)>>(uint(NX)%32))&NY | NW&NY<<(uint(NX)%32)
	N0 = 1
	N1 = 1431655765
	cH = base.I64_extend_i32_u(int32(uint32(NZ)>>(uint(N0)%32))&N1 | NZ&N1<<(uint(N0)%32))
	goto q
hA:
	YZ = 1
	if c < 0 {
		cH = base.I64_clz(G<<(uint(YZ)%64) ^ G | YZ)
		goto q
	}
	NO = base.I32_wrap_i64(G)
	NP = 1
	cH = base.I64_extend_i32_u(base.I32_clz(NO<<(uint(NP)%32) ^ NO | NP))
	goto q
hw:
	if c < 0 {
		goto vY
	}
	By = G & 4294967295
vZ:
	YY = 8
	cH = int64(uint64(By)>>(uint(YY)%64))&71777214294589695 | By<<(uint(YY)%64)&-71777214294589696
	goto q
vY:
	By = G
	goto vZ
vT:
	Zw = cH
	goto vU
hh:
	if guarded && uint64(e+base.I64_extend_i32_u(jU)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(jU)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(jU)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	ary = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(jU)<<3)))
	o7 = ary
	goto hi
hj:
	if guarded && uint64(e+base.I64_extend_i32_u(jV)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(jV)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(jV)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	arz = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(jV)<<3)))
	Bz = arz
	goto hk
hl:
	Zx = Bz
	goto hm
hn:
	BB = BA + o7
	Oa = 29
	iK = BB + base.I64_extend_i32_u(int32(uint32(N9)>>(uint(Oa)%32)))
	Ob = base.B2i32(uint64(iK) < uint64(BB))
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+145)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+144)) = uint8(Ob)
	Oc = base.B2i32(uint64(BB) < uint64(o7))
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+225)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(Oc)
	if iK < 0 {
		goto v0
	}
	Od = 0
v1:
	if iK == 0 {
		goto v2
	}
	Oe = Od
v3:
	Of = (Oc|Ob)&1<<(uint(Oa)%32) | Oe
	if (o7^iK)&(BA^iK) < 0 {
		goto v4
	}
	Og = Of
v5:
	BC = iK
	Om = Og
	goto hq
v0:
	Od = -2147483648
	goto v1
v2:
	Oe = 1073741824
	goto v3
v4:
	Og = Of | 268435456
	goto v5
ho:
	Ol = hU & -2147483648
	goto hp
hr:
	*(*int32)(unsafe.Add(a, uint64(e)+264)) = Om
	goto hs
ht:
	ZA = BC
	goto hu
hb:
	o8 = BD & 4294967295
	goto hc
hf:
	iL = 0 - o8
	goto ae
he:
	iL = o8 ^ -1
	goto ae
hd:
	iL = o8 + 1
	goto ae
g7:
	if guarded && uint64(e+base.I64_extend_i32_u(jX)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(jX)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(jX)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	arA = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(jX)<<3)))
	BE = arA
	goto g8
g9:
	ZB = BE & 4294967295
	goto ha
g5:
	ZE = iL & 4294967295
	goto g6
gR:
	eb = BF
	goto gS
gT:
	o9 = base.I64_extend_i32_u(hV)
	goto gY
gU:
	if guarded && uint64(e+base.I64_extend_i32_u(hV)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(hV)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(hV)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	arB = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(hV)<<3)))
	BG = arB
	goto gV
gW:
	ZF = BG
	goto gX
gZ:
	BH = o9 ^ -1
	if Ou&1 != 0 {
		goto v6
	}
	yN = base.I32_wrap_i64(eb)
	OB = base.I32_wrap_i64(BH)
	OC = yN + OB
	OD = base.B2i32(uint32(OC) < uint32(yN))
	if guarded && uint64(H) >= m.MaxMem || !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(H)+32)) = uint8(OD)
	hW = OC + 1
	OE = base.B2i32(hW == 0)
	if !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+41)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(H)+40)) = uint8(OE)
	if hW != 0 {
		goto v7
	}
	OF = 1073741824
v8:
	ZH = base.I64_extend_i32_u(hW)
	OG = int32(uint32((hW^yN)&(hW^OB))>>3)&268435456 | ((OD|OE)<<29 | OF)
v9:
	if guarded && uint64(H) >= m.MaxMem || !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(H))) = ZH
	OR = OG
	iO = H
	goto g4
v6:
	ZG = eb + BH
	iM = ZG + 1
	BI = 0
	Ov = base.B2i32(iM == BI)
	if guarded && uint64(H) >= m.MaxMem || !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+41)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(H)+40)) = uint8(Ov)
	Ow = base.B2i32(uint64(ZG) < uint64(eb))
	*(*uint8)(unsafe.Add(a, uint64(H)+32)) = uint8(Ow)
	if iM < BI {
		goto wa
	}
	Ox = 0
wb:
	if iM == BI {
		goto wc
	}
	Oy = Ox
wd:
	Oz = (Ow|Ov)&1<<29 | Oy
	if (eb^iM)&(iM^BH) < 0 {
		goto we
	}
	OA = Oz
wf:
	ZH = iM
	OG = OA
	goto v9
wa:
	Ox = -2147483648
	goto wb
wc:
	Oy = 1073741824
	goto wd
we:
	OA = Oz | 268435456
	goto wf
v7:
	OF = hW & -2147483648
	goto v8
g0:
	OH = 0
	if guarded && uint64(H) >= m.MaxMem || !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+41)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(H)+40)) = uint8(OH)
	iN = eb + o9
	OI = base.B2i32(uint64(iN) < uint64(eb))
	*(*uint8)(unsafe.Add(a, uint64(H)+32)) = uint8(OI)
	if iN < 0 {
		goto wg
	}
	OJ = OH
wh:
	if iN == 0 {
		goto wi
	}
	OK = OJ
wj:
	OL = OI<<29 | OK
	if (eb^iN)&(o9^iN) < 0 {
		goto wk
	}
	OM = OL
wl:
	ZI = iN
	OQ = OM
	goto g3
wg:
	OJ = -2147483648
	goto wh
wi:
	OK = 1073741824
	goto wj
wk:
	OM = OL | 268435456
	goto wl
g1:
	OP = hX & -2147483648
	goto g2
gJ:
	if guarded && uint64(e+base.I64_extend_i32_u(jZ)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(jZ)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(jZ)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	arF = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(jZ)<<3)))
	dl = arF
	goto gK
gL:
	if guarded && uint64(e+base.I64_extend_i32_u(j0)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(j0)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(j0)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	arG = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(j0)<<3)))
	BJ = arG
	goto gM
aM:
	OW = 0
	OX = 31
	j1 = c & OX
	if j1 == OX {
		l = OW
		goto a
	}
	if c < 0 {
		goto wm
	}
	Z0 = pe & 4294967295
wn:
	if guarded && uint64(e+base.I64_extend_i32_u(j1)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(j1)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(j1)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(j1)<<3))) = Z0
	l = OW
	goto a
wo:
	iQ = 32
	ZT = int64(uint64(dl) >> (uint(iQ) % 64))
	ZU = int64(uint64(dk) >> (uint(iQ) % 64))
	ZV = 63
	uO = 4294967295
	ZW = dk & uO
	ZX = ZT * ZW
	ZY = dl & uO
	ZZ = ZY * ZU
	pe = ZT*ZU - (dl>>(uint(ZV)%64)&dk + dk>>(uint(ZV)%64)&dl) + int64(uint64(ZX)>>(uint(iQ)%64)) + int64(uint64(ZZ)>>(uint(iQ)%64)) + int64(uint64(ZX&uO+int64(uint64(ZY*ZW)>>(uint(iQ)%64))+ZZ&uO)>>(uint(iQ)%64))
	goto aM
wp:
	iP = 32
	ZN = int64(uint64(dl) >> (uint(iP) % 64))
	uN = 4294967295
	ZO = dk & uN
	ZP = ZN * ZO
	ZQ = int64(uint64(dk) >> (uint(iP) % 64))
	ZR = dl & uN
	ZS = ZR * ZQ
	pe = int64(uint64(ZP)>>(uint(iP)%64)) + ZN*ZQ + int64(uint64(ZS)>>(uint(iP)%64)) + int64(uint64(ZP&uN+int64(uint64(ZR*ZO)>>(uint(iP)%64))+ZS&uN)>>(uint(iP)%64))
	goto aM
gO:
	if 0 <= c {
		goto wq
	}
	if OT != 1 {
		goto wr
	}
	BK = base.I64_extend32_s(dl) * base.I64_extend32_s(dk)
ws:
	if OV != 0 {
		goto wt
	}
	ZM = BK
wu:
	pe = ZM + BJ
	goto aM
gQ:
	if c&-2147450880 == -2147483648 {
		goto wp
	}
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	pc = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(pc) >= m.MaxMem || !guarded && uint64(pc)|(m.MemSize.Load()-uint64(pc+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(pc)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(pc)+8)) = 3
	l = 2
	goto a
gP:
	if c&-2147450880 == -2147483648 {
		goto wo
	}
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	pb = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(pb) >= m.MaxMem || !guarded && uint64(pb)|(m.MemSize.Load()-uint64(pb+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(pb)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(pb)+8)) = 3
	l = 2
	goto a
gN:
	ZJ = dl * dk
	if OV != 0 {
		goto wv
	}
	ZK = ZJ
ww:
	pe = BJ + ZK
	goto aM
wv:
	ZK = 0 - ZJ
	goto ww
wq:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	pd = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(pd) >= m.MaxMem || !guarded && uint64(pd)|(m.MemSize.Load()-uint64(pd+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(pd)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(pd)+8)) = 3
	l = 2
	goto a
wr:
	ZL = 4294967295
	BK = dl & ZL * (dk & ZL)
	goto ws
wt:
	ZM = 0 - BK
	goto wu
wm:
	Z0 = pe
	goto wn
gv:
	gO = base.I64_extend32_s(fp)
	goto N
gu:
	gO = base.I64_extend16_s(fp)
	goto N
gt:
	gO = base.I64_extend8_s(fp)
	goto N
gs:
	gO = fp & 4294967295
	goto N
gr:
	gO = fp & 65535
	goto N
gw:
	ec = Z1
	goto gx
gy:
	BL = uP ^ -1
	if OY&1 != 0 {
		goto wx
	}
	yQ = base.I32_wrap_i64(ec)
	O5 = base.I32_wrap_i64(BL)
	O6 = yQ + O5
	O7 = base.B2i32(uint32(O6) < uint32(yQ))
	if guarded && uint64(I) >= m.MaxMem || !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(I)+32)) = uint8(O7)
	hY = O6 + 1
	O8 = base.B2i32(hY == 0)
	if !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+41)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(I)+40)) = uint8(O8)
	if hY != 0 {
		goto wy
	}
	O9 = 1073741824
wz:
	Z3 = base.I64_extend_i32_u(hY)
	Pa = int32(uint32((hY^yQ)&(hY^O5))>>3)&268435456 | ((O7|O8)<<29 | O9)
wA:
	if guarded && uint64(I) >= m.MaxMem || !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(I))) = Z3
	Pl = Pa
	iT = I
	goto gD
wx:
	Z2 = ec + BL
	iR = Z2 + 1
	BM = 0
	OZ = base.B2i32(iR == BM)
	if guarded && uint64(I) >= m.MaxMem || !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+41)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(I)+40)) = uint8(OZ)
	O0 = base.B2i32(uint64(Z2) < uint64(ec))
	*(*uint8)(unsafe.Add(a, uint64(I)+32)) = uint8(O0)
	if iR < BM {
		goto wB
	}
	O1 = 0
wC:
	if iR == BM {
		goto wD
	}
	O2 = O1
wE:
	O3 = (O0|OZ)&1<<29 | O2
	if (ec^iR)&(iR^BL) < 0 {
		goto wF
	}
	O4 = O3
wG:
	Z3 = iR
	Pa = O4
	goto wA
wB:
	O1 = -2147483648
	goto wC
wD:
	O2 = 1073741824
	goto wE
wF:
	O4 = O3 | 268435456
	goto wG
wy:
	O9 = hY & -2147483648
	goto wz
gz:
	Pb = 0
	if guarded && uint64(I) >= m.MaxMem || !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+41)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(I)+40)) = uint8(Pb)
	iS = ec + uP
	Pc = base.B2i32(uint64(iS) < uint64(ec))
	*(*uint8)(unsafe.Add(a, uint64(I)+32)) = uint8(Pc)
	if iS < 0 {
		goto wH
	}
	Pd = Pb
wI:
	if iS == 0 {
		goto wJ
	}
	Pe = Pd
wK:
	Pf = Pc<<29 | Pe
	if (ec^iS)&(uP^iS) < 0 {
		goto wL
	}
	Pg = Pf
wM:
	Z4 = iS
	Pk = Pg
	goto gC
wH:
	Pd = -2147483648
	goto wI
wJ:
	Pe = 1073741824
	goto wK
wL:
	Pg = Pf | 268435456
	goto wM
gA:
	Pj = hZ & -2147483648
	goto gB
gE:
	ai0 = *(*int32)(unsafe.Add(a, uint64(b)+152))
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+268)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e)+264)) = ai0
	Pm = 31
	Pn = c & Pm
	if Pn == Pm {
		goto gI
	}
	arK = *(*int64)(unsafe.Add(a, uint64(l1)))
	j3 = Pn
	pf = arK
	goto gF
gG:
	Z6 = Z5
	goto gH
f8:
	uQ = base.I64_extend_i32_u(sx & 63)
	switch base.I32_wrap_i64(base.I64_extend_i32_u(Po)&3) - 1 {
	case 0:
		goto wN
	case 1:
		goto wO
	case 2:
		goto wP
	default:
	}
	fq = gQ << (uint(uQ) % 64)
	goto ao
wP:
	fq = gQ<<(uint(base.I64_extend_i32_u(0-sx))%64) | int64(uint64(gQ)>>(uint(uQ)%64))
	goto ao
wO:
	fq = gQ >> (uint(uQ) % 64)
	goto ao
wN:
	fq = int64(uint64(gQ) >> (uint(uQ) % 64))
	goto ao
gb:
	sz = base.I32_rotr(sy, sx)
	goto ba
ga:
	sz = sy >> (uint(yS) % 32)
	goto ba
f9:
	sz = int32(uint32(sy) >> (uint(yS) % 32))
	goto ba
gc:
	if guarded && uint64(e+base.I64_extend_i32_u(j4)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(j4)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(j4)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	arL = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(j4)<<3)))
	BN = arL
	goto gd
ge:
	ed = BN
	goto gf
gg:
	BO = fq ^ -1
	if Pq&1 != 0 {
		goto wQ
	}
	yT = base.I32_wrap_i64(ed)
	Px = base.I32_wrap_i64(BO)
	Py = yT + Px
	Pz = base.B2i32(uint32(Py) < uint32(yT))
	if guarded && uint64(J) >= m.MaxMem || !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(J)+32)) = uint8(Pz)
	h0 = Py + 1
	PA = base.B2i32(h0 == 0)
	if !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+41)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(J)+40)) = uint8(PA)
	if h0 != 0 {
		goto wR
	}
	PB = 1073741824
wS:
	Z8 = base.I64_extend_i32_u(h0)
	PC = int32(uint32((h0^yT)&(h0^Px))>>3)&268435456 | ((Pz|PA)<<29 | PB)
wT:
	if guarded && uint64(J) >= m.MaxMem || !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(J))) = Z8
	PN = PC
	iW = J
	goto gl
wQ:
	Z7 = ed + BO
	iU = Z7 + 1
	BP = 0
	Pr = base.B2i32(iU == BP)
	if guarded && uint64(J) >= m.MaxMem || !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+41)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(J)+40)) = uint8(Pr)
	Ps = base.B2i32(uint64(Z7) < uint64(ed))
	*(*uint8)(unsafe.Add(a, uint64(J)+32)) = uint8(Ps)
	if iU < BP {
		goto wU
	}
	Pt = 0
wV:
	if iU == BP {
		goto wW
	}
	Pu = Pt
wX:
	Pv = (Ps|Pr)&1<<29 | Pu
	if (ed^iU)&(iU^BO) < 0 {
		goto wY
	}
	Pw = Pv
wZ:
	Z8 = iU
	PC = Pw
	goto wT
wU:
	Pt = -2147483648
	goto wV
wW:
	Pu = 1073741824
	goto wX
wY:
	Pw = Pv | 268435456
	goto wZ
wR:
	PB = h0 & -2147483648
	goto wS
gh:
	PD = 0
	if guarded && uint64(J) >= m.MaxMem || !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+41)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(J)+40)) = uint8(PD)
	iV = ed + fq
	PE = base.B2i32(uint64(iV) < uint64(ed))
	*(*uint8)(unsafe.Add(a, uint64(J)+32)) = uint8(PE)
	if iV < 0 {
		goto w0
	}
	PF = PD
w1:
	if iV == 0 {
		goto w2
	}
	PG = PF
w3:
	PH = PE<<29 | PG
	if (ed^iV)&(fq^iV) < 0 {
		goto w4
	}
	PI = PH
w5:
	Z9 = iV
	PM = PI
	goto gk
w0:
	PF = -2147483648
	goto w1
w2:
	PG = 1073741824
	goto w3
w4:
	PI = PH | 268435456
	goto w5
gi:
	PL = h1 & -2147483648
	goto gj
gm:
	ai2 = *(*int32)(unsafe.Add(a, uint64(b)+152))
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+268)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e)+264)) = ai2
	PO = 31
	PP = c & PO
	if PP == PO {
		goto cm
	}
	arP = *(*int64)(unsafe.Add(a, uint64(l1)))
	pg = arP
	j5 = PP
	goto gn
gp:
	aab = aaa
	goto gq
fO:
	if guarded && uint64(e+base.I64_extend_i32_u(j6)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(j6)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(j6)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	arQ = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(j6)<<3)))
	gS = arQ
	goto fP
fQ:
	uR = base.I64_extend_i32_u(sA & 63)
	switch base.I32_wrap_i64(base.I64_extend_i32_u(PT)&3) - 1 {
	case 0:
		goto w6
	case 1:
		goto w7
	case 2:
		goto w8
	default:
	}
	ph = gS << (uint(uR) % 64)
	goto an
w8:
	ph = gS<<(uint(base.I64_extend_i32_u(0-sA))%64) | int64(uint64(gS)>>(uint(uR)%64))
	goto an
w7:
	ph = gS >> (uint(uR) % 64)
	goto an
w6:
	ph = int64(uint64(gS) >> (uint(uR) % 64))
	goto an
fT:
	sC = base.I32_rotr(sB, sA)
	goto a8
fS:
	sC = sB >> (uint(yV) % 32)
	goto a8
fR:
	sC = int32(uint32(sB) >> (uint(yV) % 32))
	goto a8
fU:
	uS = BQ
	goto fV
fX:
	pi = uT ^ uS
	goto a9
fW:
	pi = uT | uS
	goto a9
fY:
	BS = BR
	goto fZ
f0:
	aad = int64(-9223372036854775807 - 1)
	goto f1
f2:
	yW = sD
	goto f3
f4:
	PV = yW | 1073741824
	goto f5
f6:
	aae = pi
	goto f7
c2:
	if Ga != 3 {
		goto w9
	}
	Qi = int32(8) << (uint(h3&3) % 32)
	Qj = 25
	dA = Qi << (uint(Qj) % 32) >> (uint(Qj) % 32)
	if dA < 0 {
		goto xa
	}
	asA = *(*int64)(unsafe.Add(a, uint64(b)+144))
	y0 = dA & 127
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+225)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(y0)
	aaE = -1
	vl = aaE<<(uint(base.I64_extend_i32_u(Qi))%64) ^ aaE
	aaF = asA & vl
	if 0 <= dA {
		goto xb
	}
	BY = aaF
xc:
	asB = *(*int64)(unsafe.Add(a, uint64(l1)))
	pC = asB + base.I64_extend_i32_u(c&31)<<4
	if du != 0 {
		goto xd
	}
	aaH = 0
xe:
	if guarded && uint64(pC) >= m.MaxMem || !guarded && uint64(pC)|(m.MemSize.Load()-uint64(pC+304)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(pC)+296)) = aaH
	*(*int64)(unsafe.Add(a, uint64(pC)+288)) = BY
	if j8 == 0 {
		goto o
	}
	asC = *(*int64)(unsafe.Add(a, uint64(b)+152))
	y2 = dA & 127
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(y2)
	aaI = asC & vl
	if 0 <= dA {
		goto xf
	}
	B0 = aaI
xg:
	asD = *(*int64)(unsafe.Add(a, uint64(l1)))
	pD = asD + base.I64_extend_i32_u((c+1)&31)<<4
	if du != 0 {
		goto xh
	}
	aaK = 0
xi:
	if guarded && uint64(pD) >= m.MaxMem || !guarded && uint64(pD)|(m.MemSize.Load()-uint64(pD+304)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(pD)+296)) = aaK
	*(*int64)(unsafe.Add(a, uint64(pD)+288)) = B0
	if fI == 2 {
		goto o
	}
	asE = *(*int64)(unsafe.Add(a, uint64(b)+160))
	y4 = dA & 127
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(y4)
	aaL = asE & vl
	if 0 <= dA {
		goto xj
	}
	B2 = aaL
xk:
	asF = *(*int64)(unsafe.Add(a, uint64(l1)))
	pE = asF + base.I64_extend_i32_u((c+2)&31)<<4
	if du != 0 {
		goto xl
	}
	aaN = 0
xm:
	if guarded && uint64(pE) >= m.MaxMem || !guarded && uint64(pE)|(m.MemSize.Load()-uint64(pE+304)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(pE)+296)) = aaN
	*(*int64)(unsafe.Add(a, uint64(pE)+288)) = B2
	if fI == 3 {
		goto o
	}
	asG = *(*int64)(unsafe.Add(a, uint64(b)+168))
	y6 = dA & 127
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(y6)
	aaO = asG & vl
	if 0 <= dA {
		goto xn
	}
	B4 = aaO
xo:
	asH = *(*int64)(unsafe.Add(a, uint64(l1)))
	pF = asH + base.I64_extend_i32_u((c+3)&31)<<4
	if du != 0 {
		goto xp
	}
	aaQ = 0
xq:
	if guarded && uint64(pF) >= m.MaxMem || !guarded && uint64(pF)|(m.MemSize.Load()-uint64(pF+304)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(pF)+296)) = aaQ
	*(*int64)(unsafe.Add(a, uint64(pF)+288)) = B4
	goto o
c3:
	if guarded && uint64(fr+cw<<3) >= m.MaxMem || !guarded && uint64(fr+cw<<3)|(m.MemSize.Load()-uint64(fr+cw<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(fr+cw<<3))) = aaq + cx
	goto c2
fv:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+232)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+224)) = u0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+240)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+232)) = uZ
	if guarded && uint64(bo) >= m.MaxMem || !guarded && uint64(bo)|(m.MemSize.Load()-uint64(bo+8)) >= 1<<48 {
		panic(oob{})
	}
	ar5 = *(*int64)(unsafe.Add(a, uint64(bo)))
	u3 = ar5
	goto a5
fu:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+216)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+208)) = u0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+224)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+216)) = uZ
	if guarded && uint64(bn) >= m.MaxMem || !guarded && uint64(bn)|(m.MemSize.Load()-uint64(bn+4)) >= 1<<48 {
		panic(oob{})
	}
	ar4 = int64(*(*uint32)(unsafe.Add(a, uint64(bn))))
	u3 = ar4
	goto a5
ft:
	*(*int64)(unsafe.Add(a, uint64(b)+128)) = u0
	*(*int64)(unsafe.Add(a, uint64(b)+136)) = uZ
	if guarded && uint64(bm) >= m.MaxMem || !guarded && uint64(bm)|(m.MemSize.Load()-uint64(bm+2)) >= 1<<48 {
		panic(oob{})
	}
	ar3 = int64(*(*uint16)(unsafe.Add(a, uint64(bm))))
	u3 = ar3
	goto a5
xr:
	fr = *(*int64)(unsafe.Add(a, uint64(l1)))
	P6 = 31
	j9 = int32(uint32(c)>>16) & P6
	if j9 == P6 {
		goto xs
	}
	if guarded && uint64(fr+base.I64_extend_i32_u(j9)<<3) >= m.MaxMem || !guarded && uint64(fr+base.I64_extend_i32_u(j9)<<3)|(m.MemSize.Load()-uint64(fr+base.I64_extend_i32_u(j9)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	ar1 = *(*int64)(unsafe.Add(a, uint64(fr+base.I64_extend_i32_u(j9)<<3)))
	aaq = ar1
	goto c3
fs:
	PZ = yX + yY
	BU = N
	iX = b + 144
xt:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	pk = b + 96
	bl = BU<<(uint(pj)%64) + cx
	arR = m.G0
	A = arR - 112
	m.G0 = A
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	pl = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	pm = pl + int64(uint64(bl)>>8)&262128
	cy = pm + 1800
	if guarded && uint64(pm) >= m.MaxMem || !guarded && uint64(pm)|(m.MemSize.Load()-uint64(pm+1808)) >= 1<<48 {
		panic(oob{})
	}
	uW = *(*int64)(unsafe.Add(a, uint64(pm)+1800))
	switch base.I32_wrap_i64(base.I64_extend_i32_u(h3)&3) - 1 {
	case 0:
		goto xu
	case 1:
		goto xv
	case 2:
		goto xw
	default:
	}
	if int64(uint64(bl)>>12) != uW {
		goto xx
	}
	if !guarded && uint64(cy)|(m.MemSize.Load()-uint64(cy+16)) >= 1<<48 {
		panic(oob{})
	}
	uX = *(*int64)(unsafe.Add(a, uint64(cy)+8))
	if guarded && uint64(uX+bl) >= m.MaxMem || !guarded && uint64(uX+bl)|(m.MemSize.Load()-uint64(uX+bl+1)) >= 1<<48 {
		panic(oob{})
	}
	ai6 = int32(*(*uint8)(unsafe.Add(a, uint64(uX+bl))))
	P1 = ai6
xy:
	ai7 = 0
	if guarded && uint64(A) >= m.MaxMem || !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+26)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(A)+24)) = uint16(ai7)
	*(*int64)(unsafe.Add(a, uint64(A)+16)) = base.I64_extend_i32_u(P1) & 255
	dm = A + 16
bD:
	if guarded && uint64(dm) >= m.MaxMem || !guarded && uint64(dm)|(m.MemSize.Load()-uint64(dm+8)) >= 1<<48 {
		panic(oob{})
	}
	arY = *(*int64)(unsafe.Add(a, uint64(dm)))
	*(*int64)(unsafe.Add(a, uint64(pk))) = arY
	if !guarded && uint64(dm+8)|(m.MemSize.Load()-uint64(dm+8+8)) >= 1<<48 {
		panic(oob{})
	}
	arZ = *(*int64)(unsafe.Add(a, uint64(dm+8)))
	*(*int64)(unsafe.Add(a, uint64(b+104))) = arZ
aN:
	m.G0 = A + 112
	P5 = int32(*(*uint16)(unsafe.Add(a, uint64(b)+104)))
	if P5 != 0 {
		kb = P5
		goto aa
	}
	ar0 = *(*int64)(unsafe.Add(a, uint64(b)+96))
	if guarded && uint64(iX) >= m.MaxMem || !guarded && uint64(iX)|(m.MemSize.Load()-uint64(iX+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(iX))) = ar0
	aai = BU + 1
	if base.I64_extend_i32_u(PZ+1) != aai {
		BU = aai
		iX = iX + 8
		goto xt
	}
	if wZ != 0 {
		goto xr
	}
	goto c2
xw:
	if int64(uint64(bl+7)>>12) != uW {
		goto xz
	}
	if !guarded && uint64(cy)|(m.MemSize.Load()-uint64(cy+16)) >= 1<<48 {
		panic(oob{})
	}
	arW = *(*int64)(unsafe.Add(a, uint64(cy)+8))
	pp = arW + bl
xA:
	aja = 0
	if guarded && uint64(A) >= m.MaxMem || !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+106)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(A)+104)) = uint16(aja)
	if guarded && uint64(pp) >= m.MaxMem || !guarded && uint64(pp)|(m.MemSize.Load()-uint64(pp+8)) >= 1<<48 {
		panic(oob{})
	}
	arX = *(*int64)(unsafe.Add(a, uint64(pp)))
	*(*int64)(unsafe.Add(a, uint64(A)+96)) = arX
	dm = A + 96
	goto bD
xv:
	if int64(uint64(bl+3)>>12) != uW {
		goto xB
	}
	if !guarded && uint64(cy)|(m.MemSize.Load()-uint64(cy+16)) >= 1<<48 {
		panic(oob{})
	}
	arU = *(*int64)(unsafe.Add(a, uint64(cy)+8))
	po = arU + bl
xC:
	ai9 = 0
	if guarded && uint64(A) >= m.MaxMem || !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(A)+72)) = uint16(ai9)
	if guarded && uint64(po) >= m.MaxMem || !guarded && uint64(po)|(m.MemSize.Load()-uint64(po+4)) >= 1<<48 {
		panic(oob{})
	}
	arV = int64(*(*uint32)(unsafe.Add(a, uint64(po))))
	*(*int64)(unsafe.Add(a, uint64(A)+64)) = arV
	dm = A - -64
	goto bD
xu:
	if int64(uint64(bl+1)>>12) != uW {
		goto xD
	}
	if !guarded && uint64(cy)|(m.MemSize.Load()-uint64(cy+16)) >= 1<<48 {
		panic(oob{})
	}
	arS = *(*int64)(unsafe.Add(a, uint64(cy)+8))
	pn = arS + bl
xE:
	ai8 = 0
	if guarded && uint64(A) >= m.MaxMem || !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+50)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(A)+48)) = uint16(ai8)
	if guarded && uint64(pn) >= m.MaxMem || !guarded && uint64(pn)|(m.MemSize.Load()-uint64(pn+2)) >= 1<<48 {
		panic(oob{})
	}
	arT = int64(*(*uint16)(unsafe.Add(a, uint64(pn))))
	*(*int64)(unsafe.Add(a, uint64(A)+40)) = arT
	dm = A + 40
	goto bD
xx:
	m.StepsLeft = d - 1
	Fn16493(m, A+12, pl, bl)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(A) >= m.MaxMem || !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+14)) >= 1<<48 {
		panic(oob{})
	}
	P0 = int32(*(*uint16)(unsafe.Add(a, uint64(A)+12)))
	if P0 != 0 {
		*(*uint16)(unsafe.Add(a, uint64(pk)+8)) = uint16(P0)
		goto aN
	}
	if !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+15)) >= 1<<48 {
		panic(oob{})
	}
	ai5 = int32(*(*uint8)(unsafe.Add(a, uint64(A)+14)))
	P1 = ai5
	goto xy
xD:
	aaf = A + 36
	m.StepsLeft = d - 1
	Fn16492(m, aaf, pl, bl)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(A) >= m.MaxMem || !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+40)) >= 1<<48 {
		panic(oob{})
	}
	P2 = int32(*(*uint16)(unsafe.Add(a, uint64(A)+38)))
	if P2 == 0 {
		pn = aaf
		goto xE
	}
	*(*uint16)(unsafe.Add(a, uint64(pk)+8)) = uint16(P2)
	goto aN
xB:
	aag = A + 56
	m.StepsLeft = d - 1
	Fn16491(m, aag, pl, bl)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(A) >= m.MaxMem || !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+62)) >= 1<<48 {
		panic(oob{})
	}
	P3 = int32(*(*uint16)(unsafe.Add(a, uint64(A)+60)))
	if P3 == 0 {
		po = aag
		goto xC
	}
	*(*uint16)(unsafe.Add(a, uint64(pk)+8)) = uint16(P3)
	goto aN
xz:
	aah = A + 80
	m.StepsLeft = d - 1
	Fn16490(m, aah, pl, bl)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(A) >= m.MaxMem || !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+90)) >= 1<<48 {
		panic(oob{})
	}
	P4 = int32(*(*uint16)(unsafe.Add(a, uint64(A)+88)))
	if P4 == 0 {
		pp = aah
		goto xA
	}
	*(*uint16)(unsafe.Add(a, uint64(pk)+8)) = uint16(P4)
	goto aN
xs:
	aaq = BT << (uint(pj) % 64)
	goto c3
fw:
	*(*int64)(unsafe.Add(a, uint64(b)+128)) = u5
	*(*int64)(unsafe.Add(a, uint64(b)+136)) = u4
	if guarded && uint64(bm) >= m.MaxMem || !guarded && uint64(bm)|(m.MemSize.Load()-uint64(bm+2)) >= 1<<48 {
		panic(oob{})
	}
	ar8 = int64(*(*uint16)(unsafe.Add(a, uint64(bm))))
	u6 = ar8
	goto a6
fx:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+216)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+208)) = u5
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+224)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+216)) = u4
	if guarded && uint64(bn) >= m.MaxMem || !guarded && uint64(bn)|(m.MemSize.Load()-uint64(bn+4)) >= 1<<48 {
		panic(oob{})
	}
	ar7 = int64(*(*uint32)(unsafe.Add(a, uint64(bn))))
	u6 = ar7
	goto a6
fy:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+232)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+224)) = u5
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+240)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+232)) = u4
	if guarded && uint64(bo) >= m.MaxMem || !guarded && uint64(bo)|(m.MemSize.Load()-uint64(bo+8)) >= 1<<48 {
		panic(oob{})
	}
	ar6 = *(*int64)(unsafe.Add(a, uint64(bo)))
	u6 = ar6
	goto a6
fz:
	*(*int64)(unsafe.Add(a, uint64(b)+128)) = u8
	*(*int64)(unsafe.Add(a, uint64(b)+136)) = u7
	if guarded && uint64(bm) >= m.MaxMem || !guarded && uint64(bm)|(m.MemSize.Load()-uint64(bm+2)) >= 1<<48 {
		panic(oob{})
	}
	asc = int64(*(*uint16)(unsafe.Add(a, uint64(bm))))
	u9 = asc
	goto a7
fA:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+216)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+208)) = u8
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+224)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+216)) = u7
	if guarded && uint64(bn) >= m.MaxMem || !guarded && uint64(bn)|(m.MemSize.Load()-uint64(bn+4)) >= 1<<48 {
		panic(oob{})
	}
	asb = int64(*(*uint32)(unsafe.Add(a, uint64(bn))))
	u9 = asb
	goto a7
fB:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+232)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+224)) = u8
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+240)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+232)) = u7
	if guarded && uint64(bo) >= m.MaxMem || !guarded && uint64(bo)|(m.MemSize.Load()-uint64(bo+8)) >= 1<<48 {
		panic(oob{})
	}
	asa = *(*int64)(unsafe.Add(a, uint64(bo)))
	u9 = asa
	goto a7
fE:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+232)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+224)) = vb
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+240)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+232)) = va
	if guarded && uint64(bo) >= m.MaxMem || !guarded && uint64(bo)|(m.MemSize.Load()-uint64(bo+8)) >= 1<<48 {
		panic(oob{})
	}
	ash = *(*int64)(unsafe.Add(a, uint64(bo)))
	*(*int64)(unsafe.Add(a, uint64(b)+168)) = ash
	goto ad
fC:
	*(*int64)(unsafe.Add(a, uint64(b)+128)) = vb
	*(*int64)(unsafe.Add(a, uint64(b)+136)) = va
	if guarded && uint64(bm) >= m.MaxMem || !guarded && uint64(bm)|(m.MemSize.Load()-uint64(bm+2)) >= 1<<48 {
		panic(oob{})
	}
	asf = int64(*(*uint16)(unsafe.Add(a, uint64(bm))))
	*(*int64)(unsafe.Add(a, uint64(b)+168)) = asf
	goto ad
fD:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+216)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+208)) = vb
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+224)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+216)) = va
	if guarded && uint64(bn) >= m.MaxMem || !guarded && uint64(bn)|(m.MemSize.Load()-uint64(bn+4)) >= 1<<48 {
		panic(oob{})
	}
	ase = int64(*(*uint32)(unsafe.Add(a, uint64(bn))))
	*(*int64)(unsafe.Add(a, uint64(b)+168)) = ase
	goto ad
fF:
	m.StepsLeft = d - 1
	Fn16485(m, b+224, BV, cx, 1)
	a = m.M
	d = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+234)) >= 1<<48 {
		panic(oob{})
	}
	P8 = int32(*(*uint16)(unsafe.Add(a, uint64(b)+232)))
	if P8 != 0 {
		kb = P8
		goto aa
	}
	goto fG
fL:
	if !guarded && uint64(gU+263944)|(m.MemSize.Load()-uint64(gU+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	vf = *(*int64)(unsafe.Add(a, uint64(gU+263944)+8))
	if guarded && uint64(vf+W) >= m.MaxMem || !guarded && uint64(vf+W)|(m.MemSize.Load()-uint64(vf+W+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vf+W))) = uint8(Qa)
	dz = 0
	goto z
xF:
	if !guarded && uint64(gV+263944)|(m.MemSize.Load()-uint64(gV+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	ve = *(*int64)(unsafe.Add(a, uint64(gV+263944)+8))
	if guarded && uint64(ve+W) >= m.MaxMem || !guarded && uint64(ve+W)|(m.MemSize.Load()-uint64(ve+W+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(ve+W))) = uint16(Qc)
	dz = 0
	goto z
xG:
	if !guarded && uint64(gW+263944)|(m.MemSize.Load()-uint64(gW+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	vd = *(*int64)(unsafe.Add(a, uint64(gW+263944)+8))
	if guarded && uint64(vd+W) >= m.MaxMem || !guarded && uint64(vd+W)|(m.MemSize.Load()-uint64(vd+W+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(vd+W))) = Qe
	dz = 0
	goto z
c4:
	dz = 0
	goto z
xH:
	if !guarded && uint64(gX+263944)|(m.MemSize.Load()-uint64(gX+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	vc = *(*int64)(unsafe.Add(a, uint64(gX+263944)+8))
	if guarded && uint64(vc+W) >= m.MaxMem || !guarded && uint64(vc+W)|(m.MemSize.Load()-uint64(vc+W+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(vc+W))) = pv
	goto c4
am:
	dz = sE
	goto z
fK:
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	aan = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	gX = aan + int64(uint64(W)>>8)&262128
	if guarded && uint64(gX) >= m.MaxMem || !guarded && uint64(gX)|(m.MemSize.Load()-uint64(gX+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	asn = *(*int64)(unsafe.Add(a, uint64(gX)+uint64(_consts[33])))
	if asn == int64(uint64(W+7)>>12) {
		goto xH
	}
	m.StepsLeft = d - 1
	Qg = Fn16486(m, aan, W, pv)
	a = m.M
	d = m.StepsLeft
	if Qg&65535 == 0 {
		goto c4
	}
	sE = Qg
	goto am
fJ:
	Qe = base.I32_wrap_i64(pv)
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	aam = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	gW = aam + int64(uint64(W)>>8)&262128
	if guarded && uint64(gW) >= m.MaxMem || !guarded && uint64(gW)|(m.MemSize.Load()-uint64(gW+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	asm = *(*int64)(unsafe.Add(a, uint64(gW)+uint64(_consts[33])))
	if asm == int64(uint64(W+3)>>12) {
		goto xG
	}
	m.StepsLeft = d - 1
	Qf = Fn16487(m, aam, W, Qe)
	a = m.M
	d = m.StepsLeft
	if Qf&65535 != 0 {
		sE = Qf
		goto am
	}
	dz = 0
	goto z
fI:
	Qc = base.I32_wrap_i64(pv)
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	aal = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	gV = aal + int64(uint64(W)>>8)&262128
	if guarded && uint64(gV) >= m.MaxMem || !guarded && uint64(gV)|(m.MemSize.Load()-uint64(gV+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	asl = *(*int64)(unsafe.Add(a, uint64(gV)+uint64(_consts[33])))
	if asl == int64(uint64(W+1)>>12) {
		goto xF
	}
	m.StepsLeft = d - 1
	Qd = Fn16488(m, aal, W, Qc)
	a = m.M
	d = m.StepsLeft
	if Qd&65535 != 0 {
		sE = Qd
		goto am
	}
	dz = 0
	goto z
fM:
	aap = BT << (uint(pj) % 64)
	goto fN
w9:
	bq = base.I64_extend_i32_u(h2)
	pw = 3
	if guarded {
		if uint64(b+144) >= m.MaxMem {
			panic(oob{})
		}
	}
	yZ = c
	px = b + 144
	aar = base.I64_extend_i32_u(PZ+1) << (uint(pw) % 64)
xI:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	asp = *(*int64)(unsafe.Add(a, uint64(l1)))
	iY = asp + base.I64_extend_i32_u(yZ&31)<<4
	aas = iY + 288
	if guarded && uint64(iY) >= m.MaxMem || !guarded && uint64(iY)|(m.MemSize.Load()-uint64(iY+304)) >= 1<<48 {
		panic(oob{})
	}
	vg = *(*int64)(unsafe.Add(a, uint64(iY)+296))
	vh = *(*int64)(unsafe.Add(a, uint64(iY)+288))
	if !guarded && uint64(px)|(m.MemSize.Load()-uint64(px+8)) >= 1<<48 {
		panic(oob{})
	}
	vi = *(*int64)(unsafe.Add(a, uint64(px)))
	switch base.I32_wrap_i64(base.I64_extend_i32_u(h3)&3) - 1 {
	case 0:
		goto xJ
	case 1:
		goto xK
	case 2:
		goto xL
	default:
	}
	*(*int64)(unsafe.Add(a, uint64(b)+112)) = vh
	*(*int64)(unsafe.Add(a, uint64(b)+120)) = vg
	if guarded && uint64(b+112|bq) >= m.MaxMem || !guarded && uint64(b+112|bq)|(m.MemSize.Load()-uint64(b+112|bq+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b+112|bq))) = uint8(vi)
	ajb = int32(*(*uint8)(unsafe.Add(a, uint64(b)+112)))
	ajc = int32(*(*uint8)(unsafe.Add(a, uint64(b)+113)))
	sF = 8
	ajd = int32(*(*uint8)(unsafe.Add(a, uint64(b)+115)))
	sG = 24
	aje = int32(*(*uint8)(unsafe.Add(a, uint64(b)+114)))
	sH = 16
	ajf = int32(*(*uint8)(unsafe.Add(a, uint64(b)+116)))
	ajg = int32(*(*uint8)(unsafe.Add(a, uint64(b)+117)))
	ajh = int32(*(*uint8)(unsafe.Add(a, uint64(b)+119)))
	aji = int32(*(*uint8)(unsafe.Add(a, uint64(b)+118)))
	aat = 32
	ajj = int32(*(*uint8)(unsafe.Add(a, uint64(b)+120)))
	ajk = int32(*(*uint8)(unsafe.Add(a, uint64(b)+121)))
	ajl = int32(*(*uint8)(unsafe.Add(a, uint64(b)+123)))
	ajm = int32(*(*uint8)(unsafe.Add(a, uint64(b)+122)))
	ajn = int32(*(*uint8)(unsafe.Add(a, uint64(b)+124)))
	ajo = int32(*(*uint8)(unsafe.Add(a, uint64(b)+125)))
	ajp = int32(*(*uint8)(unsafe.Add(a, uint64(b)+127)))
	ajq = int32(*(*uint8)(unsafe.Add(a, uint64(b)+126)))
	vj = base.I64_extend_i32_u(ajb|ajc<<(uint(sF)%32)|(ajd<<(uint(sG)%32)|aje<<(uint(sH)%32))) | base.I64_extend_i32_u(ajf|ajg<<(uint(sF)%32)|(ajh<<(uint(sG)%32)|aji<<(uint(sH)%32)))<<(uint(aat)%64)
	vk = base.I64_extend_i32_u(ajj|ajk<<(uint(sF)%32)|(ajl<<(uint(sG)%32)|ajm<<(uint(sH)%32))) | base.I64_extend_i32_u(ajn|ajo<<(uint(sF)%32)|(ajp<<(uint(sG)%32)|ajq<<(uint(sH)%32)))<<(uint(aat)%64)
bE:
	*(*int64)(unsafe.Add(a, uint64(aas)+8)) = vk
	*(*int64)(unsafe.Add(a, uint64(aas))) = vj
	aau = 8
	aav = aar - aau
	if aav != 0 {
		yZ = yZ + 1
		px = px + aau
		aar = aav
		goto xI
	}
	goto o
xL:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+232)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+224)) = vh
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+240)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+232)) = vg
	if guarded && uint64(b+224+bq<<(uint(pw)%64)) >= m.MaxMem || !guarded && uint64(b+224+bq<<(uint(pw)%64))|(m.MemSize.Load()-uint64(b+224+bq<<(uint(pw)%64)+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+224+bq<<(uint(pw)%64)))) = vi
	asu = *(*int64)(unsafe.Add(a, uint64(b)+224))
	asv = *(*int64)(unsafe.Add(a, uint64(b)+232))
	vj = asu
	vk = asv
	goto bE
xK:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+216)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+208)) = vh
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+224)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+216)) = vg
	if guarded && uint64(b+208+bq<<2) >= m.MaxMem || !guarded && uint64(b+208+bq<<2)|(m.MemSize.Load()-uint64(b+208+bq<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint32)(unsafe.Add(a, uint64(b+208+bq<<2))) = uint32(vi)
	ass = *(*int64)(unsafe.Add(a, uint64(b)+208))
	ast = *(*int64)(unsafe.Add(a, uint64(b)+216))
	vj = ass
	vk = ast
	goto bE
xJ:
	*(*int64)(unsafe.Add(a, uint64(b)+128)) = vh
	*(*int64)(unsafe.Add(a, uint64(b)+136)) = vg
	if guarded && uint64(b+128+bq<<1) >= m.MaxMem || !guarded && uint64(b+128+bq<<1)|(m.MemSize.Load()-uint64(b+128+bq<<1+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(b+128+bq<<1))) = uint16(vi)
	asq = *(*int64)(unsafe.Add(a, uint64(b)+128))
	asr = *(*int64)(unsafe.Add(a, uint64(b)+136))
	vj = asq
	vk = asr
	goto bE
xa:
	asw = *(*int64)(unsafe.Add(a, uint64(l1)))
	py = asw + base.I64_extend_i32_u(c&31)<<4
	aaw = *(*int64)(unsafe.Add(a, uint64(b)+144))
	if du != 0 {
		goto xM
	}
	aax = 0
xN:
	if guarded && uint64(py) >= m.MaxMem || !guarded && uint64(py)|(m.MemSize.Load()-uint64(py+304)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(py)+296)) = aax
	*(*int64)(unsafe.Add(a, uint64(py)+288)) = aaw
	if j8 == 0 {
		goto o
	}
	asx = *(*int64)(unsafe.Add(a, uint64(l1)))
	pz = asx + base.I64_extend_i32_u((c+1)&31)<<4
	aay = *(*int64)(unsafe.Add(a, uint64(b)+152))
	if du != 0 {
		goto xO
	}
	aaz = 0
xP:
	if guarded && uint64(pz) >= m.MaxMem || !guarded && uint64(pz)|(m.MemSize.Load()-uint64(pz+304)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(pz)+296)) = aaz
	*(*int64)(unsafe.Add(a, uint64(pz)+288)) = aay
	if fI == 2 {
		goto o
	}
	asy = *(*int64)(unsafe.Add(a, uint64(l1)))
	pA = asy + base.I64_extend_i32_u((c+2)&31)<<4
	aaA = *(*int64)(unsafe.Add(a, uint64(b)+160))
	if du != 0 {
		goto xQ
	}
	aaB = 0
xR:
	if guarded && uint64(pA) >= m.MaxMem || !guarded && uint64(pA)|(m.MemSize.Load()-uint64(pA+304)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(pA)+296)) = aaB
	*(*int64)(unsafe.Add(a, uint64(pA)+288)) = aaA
	if fI == 3 {
		goto o
	}
	asz = *(*int64)(unsafe.Add(a, uint64(l1)))
	pB = asz + base.I64_extend_i32_u((c+3)&31)<<4
	aaC = *(*int64)(unsafe.Add(a, uint64(b)+168))
	if du != 0 {
		goto xS
	}
	aaD = 0
xT:
	if guarded && uint64(pB) >= m.MaxMem || !guarded && uint64(pB)|(m.MemSize.Load()-uint64(pB+304)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(pB)+296)) = aaD
	*(*int64)(unsafe.Add(a, uint64(pB)+288)) = aaC
	goto o
xM:
	aax = aaw
	goto xN
xO:
	aaz = aay
	goto xP
xQ:
	aaB = aaA
	goto xR
xS:
	aaD = aaC
	goto xT
xb:
	BX = aaF
	Qk = y0
	y1 = y0
xU:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Ql = y1 << 1 & 126
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(Ql)
	aaG = BX<<(uint(base.I64_extend_i32_u(Qk))%64) | BX
	Qm = y1 << 26 >> 25
	if 0 <= Qm {
		BX = aaG
		Qk = Ql
		y1 = Qm
		goto xU
	}
	BY = aaG
	goto xc
xd:
	aaH = BY
	goto xe
xf:
	BZ = aaI
	Qn = y2
	y3 = y2
xV:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Qo = y3 << 1 & 126
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(Qo)
	aaJ = BZ<<(uint(base.I64_extend_i32_u(Qn))%64) | BZ
	Qp = y3 << 26 >> 25
	if 0 <= Qp {
		BZ = aaJ
		Qn = Qo
		y3 = Qp
		goto xV
	}
	B0 = aaJ
	goto xg
xh:
	aaK = B0
	goto xi
xj:
	B1 = aaL
	Qq = y4
	y5 = y4
xW:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Qr = y5 << 1 & 126
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(Qr)
	aaM = B1<<(uint(base.I64_extend_i32_u(Qq))%64) | B1
	Qs = y5 << 26 >> 25
	if 0 <= Qs {
		B1 = aaM
		Qq = Qr
		y5 = Qs
		goto xW
	}
	B2 = aaM
	goto xk
xl:
	aaN = B2
	goto xm
xn:
	Qt = y6
	B3 = aaO
	y7 = y6
xX:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Qu = y7 << 1 & 126
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(Qu)
	aaP = B3<<(uint(base.I64_extend_i32_u(Qt))%64) | B3
	Qv = y7 << 26 >> 25
	if 0 <= Qv {
		Qt = Qu
		B3 = aaP
		y7 = Qv
		goto xX
	}
	B4 = aaP
	goto xo
xp:
	aaQ = B4
	goto xq
fr:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(y8)
	hC = b
	goto J
fm:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	pH = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(pH) >= m.MaxMem || !guarded && uint64(pH)|(m.MemSize.Load()-uint64(pH+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(pH)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(pH)+8)) = 3
	ajt = 2
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+97)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+96)) = uint8(ajt)
	goto n
c5:
	if y9&1 != 0 {
		goto xY
	}
	kc = Qx & 1
	goto ak
fn:
	if uint32(Qy) <= 1 {
		goto c5
	}
	if !(1073741824 <= uint32(c)) {
		ajv = 4
		*(*uint8)(unsafe.Add(a, uint64(b)+112)) = uint8(ajv)
		goto c5
	}
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	pI = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(pI) >= m.MaxMem || !guarded && uint64(pI)|(m.MemSize.Load()-uint64(pI+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(pI)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(pI)+8)) = 3
	aju = 2
	*(*uint8)(unsafe.Add(a, uint64(b)+96)) = uint8(aju)
	goto n
fo:
	kc = 1
	goto ak
fp:
	if Qw == 3 {
		goto xZ
	}
	Qz = 2
x0:
	kc = Qz
	goto ak
fq:
	if !(0 <= c) {
		if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
			panic(oob{})
		}
		pJ = *(*int64)(unsafe.Add(a, uint64(l1+8)))
		if guarded && uint64(pJ) >= m.MaxMem || !guarded && uint64(pJ)|(m.MemSize.Load()-uint64(pJ+24)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(pJ)+16)) = base.I64_extend_i32_u(c)
		*(*int32)(unsafe.Add(a, uint64(pJ)+8)) = 3
		ajw = 2
		*(*uint8)(unsafe.Add(a, uint64(b)+96)) = uint8(ajw)
		goto n
	}
	kc = 3
	goto ak
xZ:
	Qz = -4
	goto x0
xY:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	pK = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(pK) >= m.MaxMem || !guarded && uint64(pK)|(m.MemSize.Load()-uint64(pK+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(pK)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(pK)+8)) = 3
	ajx = 2
	*(*uint8)(unsafe.Add(a, uint64(b)+96)) = uint8(ajx)
	goto n
ci:
	br = base.I64_extend_i32_u(int32(uint32(c)>>5) & 31)
	if guarded && uint64(e+br<<3) >= m.MaxMem || !guarded && uint64(e+br<<3)|(m.MemSize.Load()-uint64(e+br<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	aaR = *(*int64)(unsafe.Add(a, uint64(e+br<<3)))
	switch fJ {
	case 0:
		goto x1
	default:
	case 5:
		goto x2
	}
	B5 = base.I64_extend_i32_u(c) << 43 >> 55
c6:
	vm = B5 + aaR
	if za&1 != 0 {
		goto x3
	}
	i = vm
x4:
	b2 = c & 31
	switch sI {
	case 0:
		goto x5
	default:
	case 4:
		goto af
	}
	sK = int32(*(*uint8)(unsafe.Add(a, uint64(b)+112)))
	if zb != 0 {
		goto x6
	}
	pX = b + 144
	ate = m.G0
	C = ate - 112
	m.G0 = C
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	pY = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	pZ = pY + int64(uint64(i)>>8)&262128
	cB = pZ + 1800
	if guarded && uint64(pZ) >= m.MaxMem || !guarded && uint64(pZ)|(m.MemSize.Load()-uint64(pZ+1808)) >= 1<<48 {
		panic(oob{})
	}
	vx = *(*int64)(unsafe.Add(a, uint64(pZ)+1800))
	switch base.I32_wrap_i64(base.I64_extend_i32_u(sK)&3) - 1 {
	case 0:
		goto x7
	case 1:
		goto x8
	case 2:
		goto x9
	default:
	}
	if int64(uint64(i)>>12) != vx {
		goto ya
	}
	if !guarded && uint64(cB)|(m.MemSize.Load()-uint64(cB+16)) >= 1<<48 {
		panic(oob{})
	}
	vy = *(*int64)(unsafe.Add(a, uint64(cB)+8))
	if guarded && uint64(vy+i) >= m.MaxMem || !guarded && uint64(vy+i)|(m.MemSize.Load()-uint64(vy+i+1)) >= 1<<48 {
		panic(oob{})
	}
	ajI = int32(*(*uint8)(unsafe.Add(a, uint64(vy+i))))
	QY = ajI
yb:
	ajJ = 0
	if guarded && uint64(C) >= m.MaxMem || !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+26)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(C)+24)) = uint16(ajJ)
	*(*int64)(unsafe.Add(a, uint64(C)+16)) = base.I64_extend_i32_u(QY) & 255
	do = C + 16
bF:
	if guarded && uint64(do) >= m.MaxMem || !guarded && uint64(do)|(m.MemSize.Load()-uint64(do+8)) >= 1<<48 {
		panic(oob{})
	}
	atl = *(*int64)(unsafe.Add(a, uint64(do)))
	*(*int64)(unsafe.Add(a, uint64(pX))) = atl
	if !guarded && uint64(do+8)|(m.MemSize.Load()-uint64(do+8+8)) >= 1<<48 {
		panic(oob{})
	}
	atm = *(*int64)(unsafe.Add(a, uint64(do+8)))
	*(*int64)(unsafe.Add(a, uint64(b+152))) = atm
aO:
	m.G0 = C + 112
	Q2 = int32(*(*uint16)(unsafe.Add(a, uint64(b)+152)))
	if Q2 != 0 {
		h4 = Q2
		goto M
	}
	Q3 = int32(8) << (uint(sK&3) % 32)
	B8 = *(*int64)(unsafe.Add(a, uint64(b)+144))
	switch sI - 2 {
	case 0:
		goto yc
	case 1:
		goto yd
	default:
		B9 = B8
	}
c7:
	switch fJ - 2 {
	case 0, 2:
		goto ye
	default:
	}
yf:
	if b2 == 31 {
		goto af
	}
	vA = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(vA+base.I64_extend_i32_u(b2)<<3) >= m.MaxMem || !guarded && uint64(vA+base.I64_extend_i32_u(b2)<<3)|(m.MemSize.Load()-uint64(vA+base.I64_extend_i32_u(b2)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(vA+base.I64_extend_i32_u(b2)<<3))) = B9
af:
	if !guarded && m.MemSize.Load() < uint64(_consts[30]) {
		panic(oob{})
	}
	ajN = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	*(*uint8)(unsafe.Add(a, uint64(b)+96)) = uint8(ajN)
	goto n
yg:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	p3 = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(p3) >= m.MaxMem || !guarded && uint64(p3)|(m.MemSize.Load()-uint64(p3+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(p3)+16)) = base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint64(p3)+8)) = 3
	ajO = 2
	*(*uint8)(unsafe.Add(a, uint64(b)+96)) = uint8(ajO)
	goto n
x2:
	QB = int32(uint32(c) >> 13)
	if QB&2 == 0 {
		goto yg
	}
	QC = 31
	kd = int32(uint32(c)>>16) & QC
	if kd != QC {
		goto yh
	}
	iZ = N
yi:
	ajz = int32(*(*uint8)(unsafe.Add(a, uint64(b)+112)))
	switch QB&7 - 3 {
	case 0, 4:
		pM = iZ
		goto aP
	case 1:
		goto yj
	case 2:
		goto yk
	case 3:
		goto yl
	default:
	}
	pM = iZ & 4294967295
aP:
	if c&4096 != 0 {
		goto ym
	}
	aaS = 0
yn:
	B5 = pM << (uint(aaS) % 64)
	goto c6
x1:
	asI = int64(*(*uint8)(unsafe.Add(a, uint64(b)+112)))
	B5 = base.I64_extend_i32_u(int32(uint32(c)>>10)&4095) << (uint(asI&7) % 64)
	goto c6
yh:
	if guarded && uint64(e+base.I64_extend_i32_u(kd)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(kd)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(kd)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	asJ = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(kd)<<3)))
	iZ = asJ
	goto yi
yl:
	pM = base.I64_extend32_s(iZ)
	goto aP
yk:
	pM = base.I64_extend16_s(iZ)
	goto aP
yj:
	pM = base.I64_extend8_s(iZ)
	goto aP
ym:
	aaS = base.I64_extend_i32_u(ajz) & 7
	goto yn
x3:
	i = aaR
	goto x4
c8:
	switch fJ - 2 {
	case 0, 2:
		goto yo
	default:
		goto af
	}
c9:
	switch base.I32_wrap_i64(base.I64_extend_i32_u(zc)&3) - 1 {
	case 0:
		goto yp
	case 1:
		goto yq
	case 2:
		goto yr
	default:
	}
	Q4 = base.I32_wrap_i64(i2)
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	abc = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	g7 = abc + int64(uint64(i)>>8)&262128
	if guarded && uint64(g7) >= m.MaxMem || !guarded && uint64(g7)|(m.MemSize.Load()-uint64(g7+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	atn = *(*int64)(unsafe.Add(a, uint64(g7)+uint64(_consts[33])))
	if atn == int64(uint64(i)>>12) {
		goto ys
	}
	m.StepsLeft = d - 1
	Q5 = Fn16489(m, abc, i, Q4)
	a = m.M
	d = m.StepsLeft
	if Q5&65535 != 0 {
		sL = Q5
		goto aQ
	}
	dB = 0
G:
	if dB&65535 != 0 {
		h4 = dB
		goto M
	}
	goto c8
x5:
	zc = int32(*(*uint8)(unsafe.Add(a, uint64(b)+112)))
	if zb != 0 {
		goto yt
	}
	if b2 == 31 {
		i2 = N
		goto c9
	}
	if guarded && uint64(e+base.I64_extend_i32_u(b2)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(b2)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(b2)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	asT = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(b2)<<3)))
	i2 = asT
	goto c9
yt:
	gY = e + base.I64_extend_i32_u(b2)<<4
	if guarded && uint64(gY) >= m.MaxMem || !guarded && uint64(gY)|(m.MemSize.Load()-uint64(gY+296)) >= 1<<48 {
		panic(oob{})
	}
	gZ = *(*int64)(unsafe.Add(a, uint64(gY)+288))
	if zc&7 == 4 {
		goto yu
	}
	switch base.I32_wrap_i64(base.I64_extend_i32_u(zc)&3) - 1 {
	case 0:
		goto yv
	case 1:
		goto yw
	case 2:
		goto yx
	default:
	}
	QH = base.I32_wrap_i64(gZ)
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	aaV = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	g1 = aaV + int64(uint64(i)>>8)&262128
	if guarded && uint64(g1) >= m.MaxMem || !guarded && uint64(g1)|(m.MemSize.Load()-uint64(g1+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	asP = *(*int64)(unsafe.Add(a, uint64(g1)+uint64(_consts[33])))
	if asP == int64(uint64(i)>>12) {
		goto yy
	}
	m.StepsLeft = d - 1
	QI = Fn16489(m, aaV, i, QH)
	a = m.M
	d = m.StepsLeft
	if QI&65535 != 0 {
		sJ = QI
		goto aR
	}
	ev = 0
H:
	zd = ev
yz:
	if zd&65535 != 0 {
		h4 = zd
		goto M
	}
	goto c8
yu:
	vn = 16
	if !guarded && uint64(l1+vn)|(m.MemSize.Load()-uint64(l1+vn+8)) >= 1<<48 {
		panic(oob{})
	}
	pN = *(*int64)(unsafe.Add(a, uint64(l1+vn)))
	if !guarded && uint64(gY)|(m.MemSize.Load()-uint64(gY+304)) >= 1<<48 {
		panic(oob{})
	}
	aaT = *(*int64)(unsafe.Add(a, uint64(gY)+296))
	asK = m.G0
	cz = asK - vn
	m.G0 = cz
	i0 = pN + 263944
	fu = i0 + int64(uint64(i)>>8)&262128
	if guarded && uint64(fu) >= m.MaxMem || !guarded && uint64(fu)|(m.MemSize.Load()-uint64(fu+8)) >= 1<<48 {
		panic(oob{})
	}
	asL = *(*int64)(unsafe.Add(a, uint64(fu)))
	if asL&9223372036854775807 != int64(uint64(i)>>12) {
		goto yA
	}
yB:
	fv = i + 15
	if uint64(fv^i) < 4096 {
		goto da
	}
	if guarded && uint64(i0+int64(uint64(fv)>>8)&262128) >= m.MaxMem || !guarded && uint64(i0+int64(uint64(fv)>>8)&262128)|(m.MemSize.Load()-uint64(i0+int64(uint64(fv)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	asM = *(*int64)(unsafe.Add(a, uint64(i0+int64(uint64(fv)>>8)&262128)))
	if asM&9223372036854775807 == int64(uint64(fv)>>12) {
		goto da
	}
	m.StepsLeft = d - 1
	Fn16485(m, cz, pN, fv, 1)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(cz) >= m.MaxMem || !guarded && uint64(cz)|(m.MemSize.Load()-uint64(cz+10)) >= 1<<48 {
		panic(oob{})
	}
	QE = int32(*(*uint16)(unsafe.Add(a, uint64(cz)+8)))
	if QE != 0 {
		ke = QE
		goto aS
	}
da:
	asN = *(*int64)(unsafe.Add(a, uint64(fu)))
	if asN == int64(uint64(i+7)>>12) {
		goto yC
	}
	m.StepsLeft = d - 1
	QF = Fn16486(m, pN, i, gZ)
	a = m.M
	d = m.StepsLeft
	if QF&65535 != 0 {
		ke = QF
		goto aS
	}
yD:
	aaU = 8
	i1 = i + aaU
	g0 = i0 + int64(uint64(i1)>>(uint(aaU)%64))&262128
	if guarded && uint64(g0) >= m.MaxMem || !guarded && uint64(g0)|(m.MemSize.Load()-uint64(g0+8)) >= 1<<48 {
		panic(oob{})
	}
	asO = *(*int64)(unsafe.Add(a, uint64(g0)))
	if asO == int64(uint64(fv)>>12) {
		goto yE
	}
	m.StepsLeft = d - 1
	QG = Fn16486(m, pN, i1, aaT)
	a = m.M
	d = m.StepsLeft
	if QG&65535 != 0 {
		ke = QG
		goto aS
	}
yF:
	ke = 0
aS:
	m.G0 = cz + 16
	zd = ke
	goto yz
yA:
	m.StepsLeft = d - 1
	Fn16485(m, cz, pN, i, 1)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(cz) >= m.MaxMem || !guarded && uint64(cz)|(m.MemSize.Load()-uint64(cz+10)) >= 1<<48 {
		panic(oob{})
	}
	QD = int32(*(*uint16)(unsafe.Add(a, uint64(cz)+8)))
	if QD != 0 {
		ke = QD
		goto aS
	}
	goto yB
yC:
	if !guarded && uint64(fu)|(m.MemSize.Load()-uint64(fu+16)) >= 1<<48 {
		panic(oob{})
	}
	vo = *(*int64)(unsafe.Add(a, uint64(fu)+8))
	if guarded && uint64(vo+i) >= m.MaxMem || !guarded && uint64(vo+i)|(m.MemSize.Load()-uint64(vo+i+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(vo+i))) = gZ
	goto yD
yE:
	if !guarded && uint64(g0)|(m.MemSize.Load()-uint64(g0+16)) >= 1<<48 {
		panic(oob{})
	}
	vp = *(*int64)(unsafe.Add(a, uint64(g0)+8))
	if guarded && uint64(vp+i1) >= m.MaxMem || !guarded && uint64(vp+i1)|(m.MemSize.Load()-uint64(vp+i1+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(vp+i1))) = aaT
	goto yF
yy:
	if !guarded && uint64(g1+263944)|(m.MemSize.Load()-uint64(g1+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	vt = *(*int64)(unsafe.Add(a, uint64(g1+263944)+8))
	if guarded && uint64(vt+i) >= m.MaxMem || !guarded && uint64(vt+i)|(m.MemSize.Load()-uint64(vt+i+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vt+i))) = uint8(QH)
	ev = 0
	goto H
yG:
	if !guarded && uint64(g2+263944)|(m.MemSize.Load()-uint64(g2+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	vs = *(*int64)(unsafe.Add(a, uint64(g2+263944)+8))
	if guarded && uint64(vs+i) >= m.MaxMem || !guarded && uint64(vs+i)|(m.MemSize.Load()-uint64(vs+i+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(vs+i))) = uint16(QJ)
	ev = 0
	goto H
yH:
	if !guarded && uint64(g3+263944)|(m.MemSize.Load()-uint64(g3+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	vr = *(*int64)(unsafe.Add(a, uint64(g3+263944)+8))
	if guarded && uint64(vr+i) >= m.MaxMem || !guarded && uint64(vr+i)|(m.MemSize.Load()-uint64(vr+i+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(vr+i))) = QL
	ev = 0
	goto H
db:
	ev = 0
	goto H
yI:
	if !guarded && uint64(g4+263944)|(m.MemSize.Load()-uint64(g4+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	vq = *(*int64)(unsafe.Add(a, uint64(g4+263944)+8))
	if guarded && uint64(vq+i) >= m.MaxMem || !guarded && uint64(vq+i)|(m.MemSize.Load()-uint64(vq+i+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(vq+i))) = gZ
	goto db
aR:
	ev = sJ
	goto H
yx:
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	aaY = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	g4 = aaY + int64(uint64(i)>>8)&262128
	if guarded && uint64(g4) >= m.MaxMem || !guarded && uint64(g4)|(m.MemSize.Load()-uint64(g4+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	asS = *(*int64)(unsafe.Add(a, uint64(g4)+uint64(_consts[33])))
	if asS == int64(uint64(i+7)>>12) {
		goto yI
	}
	m.StepsLeft = d - 1
	QN = Fn16486(m, aaY, i, gZ)
	a = m.M
	d = m.StepsLeft
	if QN&65535 == 0 {
		goto db
	}
	sJ = QN
	goto aR
yw:
	QL = base.I32_wrap_i64(gZ)
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	aaX = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	g3 = aaX + int64(uint64(i)>>8)&262128
	if guarded && uint64(g3) >= m.MaxMem || !guarded && uint64(g3)|(m.MemSize.Load()-uint64(g3+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	asR = *(*int64)(unsafe.Add(a, uint64(g3)+uint64(_consts[33])))
	if asR == int64(uint64(i+3)>>12) {
		goto yH
	}
	m.StepsLeft = d - 1
	QM = Fn16487(m, aaX, i, QL)
	a = m.M
	d = m.StepsLeft
	if QM&65535 != 0 {
		sJ = QM
		goto aR
	}
	ev = 0
	goto H
yv:
	QJ = base.I32_wrap_i64(gZ)
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	aaW = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	g2 = aaW + int64(uint64(i)>>8)&262128
	if guarded && uint64(g2) >= m.MaxMem || !guarded && uint64(g2)|(m.MemSize.Load()-uint64(g2+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	asQ = *(*int64)(unsafe.Add(a, uint64(g2)+uint64(_consts[33])))
	if asQ == int64(uint64(i+1)>>12) {
		goto yG
	}
	m.StepsLeft = d - 1
	QK = Fn16488(m, aaW, i, QJ)
	a = m.M
	d = m.StepsLeft
	if QK&65535 != 0 {
		sJ = QK
		goto aR
	}
	ev = 0
	goto H
x6:
	if sK&7 != 4 {
		goto yJ
	}
	pT = b + 144
	if !guarded && uint64(l1+16)|(m.MemSize.Load()-uint64(l1+16+8)) >= 1<<48 {
		panic(oob{})
	}
	B6 = *(*int64)(unsafe.Add(a, uint64(l1+16)))
	as4 = m.G0
	bQ = as4 - 32
	m.G0 = bQ
	aa2 = B6 + 1800
	g5 = aa2 + int64(uint64(i)>>8)&262128
	if guarded && uint64(g5) >= m.MaxMem || !guarded && uint64(g5)|(m.MemSize.Load()-uint64(g5+8)) >= 1<<48 {
		panic(oob{})
	}
	as5 = *(*int64)(unsafe.Add(a, uint64(g5)))
	if as5 != int64(uint64(i+7)>>12) {
		goto yK
	}
	if !guarded && uint64(g5)|(m.MemSize.Load()-uint64(g5+16)) >= 1<<48 {
		panic(oob{})
	}
	as6 = *(*int64)(unsafe.Add(a, uint64(g5)+8))
	pU = as6 + i
yL:
	if guarded && uint64(pU) >= m.MaxMem || !guarded && uint64(pU)|(m.MemSize.Load()-uint64(pU+8)) >= 1<<48 {
		panic(oob{})
	}
	as7 = *(*int64)(unsafe.Add(a, uint64(pU)))
	aa3 = 8
	B7 = i + aa3
	g6 = aa2 + int64(uint64(B7)>>(uint(aa3)%64))&262128
	if guarded && uint64(g6) >= m.MaxMem || !guarded && uint64(g6)|(m.MemSize.Load()-uint64(g6+8)) >= 1<<48 {
		panic(oob{})
	}
	as8 = *(*int64)(unsafe.Add(a, uint64(g6)))
	if as8 != int64(uint64(i+15)>>12) {
		goto yM
	}
	if !guarded && uint64(g6)|(m.MemSize.Load()-uint64(g6+16)) >= 1<<48 {
		panic(oob{})
	}
	as9 = *(*int64)(unsafe.Add(a, uint64(g6)+8))
	pV = as9 + B7
yN:
	*(*int64)(unsafe.Add(a, uint64(pT))) = as7
	ajG = 0
	*(*uint16)(unsafe.Add(a, uint64(pT)+16)) = uint16(ajG)
	if guarded && uint64(pV) >= m.MaxMem || !guarded && uint64(pV)|(m.MemSize.Load()-uint64(pV+8)) >= 1<<48 {
		panic(oob{})
	}
	ata = *(*int64)(unsafe.Add(a, uint64(pV)))
	*(*int64)(unsafe.Add(a, uint64(pT)+8)) = ata
dc:
	m.G0 = bQ + 32
	QW = int32(*(*uint16)(unsafe.Add(a, uint64(b)+160)))
	if QW != 0 {
		h4 = QW
		goto M
	}
	atb = *(*int64)(unsafe.Add(a, uint64(b)+152))
	atc = *(*int64)(unsafe.Add(a, uint64(b)+144))
	aa5 = atb
	aa6 = atc
yO:
	switch fJ - 2 {
	case 0, 2:
		goto yP
	default:
	}
yQ:
	atd = *(*int64)(unsafe.Add(a, uint64(l1)))
	pW = atd + base.I64_extend_i32_u(b2)<<4
	if guarded && uint64(pW) >= m.MaxMem || !guarded && uint64(pW)|(m.MemSize.Load()-uint64(pW+304)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(pW)+296)) = aa5
	*(*int64)(unsafe.Add(a, uint64(pW)+288)) = aa6
	goto af
yJ:
	bz = b + 224
	asU = m.G0
	B = asU - 112
	m.G0 = B
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	pO = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	pP = pO + int64(uint64(i)>>8)&262128
	cA = pP + 1800
	if guarded && uint64(pP) >= m.MaxMem || !guarded && uint64(pP)|(m.MemSize.Load()-uint64(pP+1808)) >= 1<<48 {
		panic(oob{})
	}
	vu = *(*int64)(unsafe.Add(a, uint64(pP)+1800))
	switch base.I32_wrap_i64(base.I64_extend_i32_u(sK)&3) - 1 {
	case 0:
		goto yR
	case 1:
		goto yS
	case 2:
		goto yT
	default:
	}
	if int64(uint64(i)>>12) != vu {
		goto yU
	}
	if !guarded && uint64(cA)|(m.MemSize.Load()-uint64(cA+16)) >= 1<<48 {
		panic(oob{})
	}
	vv = *(*int64)(unsafe.Add(a, uint64(cA)+8))
	if guarded && uint64(vv+i) >= m.MaxMem || !guarded && uint64(vv+i)|(m.MemSize.Load()-uint64(vv+i+1)) >= 1<<48 {
		panic(oob{})
	}
	ajB = int32(*(*uint8)(unsafe.Add(a, uint64(vv+i))))
	QP = ajB
yV:
	ajC = 0
	if guarded && uint64(B) >= m.MaxMem || !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+26)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(B)+24)) = uint16(ajC)
	*(*int64)(unsafe.Add(a, uint64(B)+16)) = base.I64_extend_i32_u(QP) & 255
	dn = B + 16
bG:
	if guarded && uint64(dn) >= m.MaxMem || !guarded && uint64(dn)|(m.MemSize.Load()-uint64(dn+8)) >= 1<<48 {
		panic(oob{})
	}
	as1 = *(*int64)(unsafe.Add(a, uint64(dn)))
	if !guarded && uint64(bz)|(m.MemSize.Load()-uint64(bz+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bz))) = as1
	if !guarded && uint64(dn+8)|(m.MemSize.Load()-uint64(dn+8+8)) >= 1<<48 {
		panic(oob{})
	}
	as2 = *(*int64)(unsafe.Add(a, uint64(dn+8)))
	if !guarded && uint64(b+232)|(m.MemSize.Load()-uint64(b+232+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+232))) = as2
aT:
	m.G0 = B + 112
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+234)) >= 1<<48 {
		panic(oob{})
	}
	QT = int32(*(*uint16)(unsafe.Add(a, uint64(b)+232)))
	if QT != 0 {
		h4 = QT
		goto M
	}
	as3 = *(*int64)(unsafe.Add(a, uint64(b)+224))
	aa5 = N
	aa6 = as3
	goto yO
yT:
	if int64(uint64(i+7)>>12) != vu {
		goto yW
	}
	if !guarded && uint64(cA)|(m.MemSize.Load()-uint64(cA+16)) >= 1<<48 {
		panic(oob{})
	}
	asZ = *(*int64)(unsafe.Add(a, uint64(cA)+8))
	pS = asZ + i
yX:
	ajF = 0
	if guarded && uint64(B) >= m.MaxMem || !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+106)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(B)+104)) = uint16(ajF)
	if guarded && uint64(pS) >= m.MaxMem || !guarded && uint64(pS)|(m.MemSize.Load()-uint64(pS+8)) >= 1<<48 {
		panic(oob{})
	}
	as0 = *(*int64)(unsafe.Add(a, uint64(pS)))
	*(*int64)(unsafe.Add(a, uint64(B)+96)) = as0
	dn = B + 96
	goto bG
yS:
	if int64(uint64(i+3)>>12) != vu {
		goto yY
	}
	if !guarded && uint64(cA)|(m.MemSize.Load()-uint64(cA+16)) >= 1<<48 {
		panic(oob{})
	}
	asX = *(*int64)(unsafe.Add(a, uint64(cA)+8))
	pR = asX + i
yZ:
	ajE = 0
	if guarded && uint64(B) >= m.MaxMem || !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(B)+72)) = uint16(ajE)
	if guarded && uint64(pR) >= m.MaxMem || !guarded && uint64(pR)|(m.MemSize.Load()-uint64(pR+4)) >= 1<<48 {
		panic(oob{})
	}
	asY = int64(*(*uint32)(unsafe.Add(a, uint64(pR))))
	*(*int64)(unsafe.Add(a, uint64(B)+64)) = asY
	dn = B - -64
	goto bG
yR:
	if int64(uint64(i+1)>>12) != vu {
		goto y0
	}
	if !guarded && uint64(cA)|(m.MemSize.Load()-uint64(cA+16)) >= 1<<48 {
		panic(oob{})
	}
	asV = *(*int64)(unsafe.Add(a, uint64(cA)+8))
	pQ = asV + i
y1:
	ajD = 0
	if guarded && uint64(B) >= m.MaxMem || !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+50)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(B)+48)) = uint16(ajD)
	if guarded && uint64(pQ) >= m.MaxMem || !guarded && uint64(pQ)|(m.MemSize.Load()-uint64(pQ+2)) >= 1<<48 {
		panic(oob{})
	}
	asW = int64(*(*uint16)(unsafe.Add(a, uint64(pQ))))
	*(*int64)(unsafe.Add(a, uint64(B)+40)) = asW
	dn = B + 40
	goto bG
yU:
	m.StepsLeft = d - 1
	Fn16493(m, B+12, pO, i)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(B) >= m.MaxMem || !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+14)) >= 1<<48 {
		panic(oob{})
	}
	QO = int32(*(*uint16)(unsafe.Add(a, uint64(B)+12)))
	if QO != 0 {
		if !guarded && uint64(bz)|(m.MemSize.Load()-uint64(bz+10)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint16)(unsafe.Add(a, uint64(bz)+8)) = uint16(QO)
		goto aT
	}
	if !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+15)) >= 1<<48 {
		panic(oob{})
	}
	ajA = int32(*(*uint8)(unsafe.Add(a, uint64(B)+14)))
	QP = ajA
	goto yV
y0:
	aaZ = B + 36
	m.StepsLeft = d - 1
	Fn16492(m, aaZ, pO, i)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(B) >= m.MaxMem || !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+40)) >= 1<<48 {
		panic(oob{})
	}
	QQ = int32(*(*uint16)(unsafe.Add(a, uint64(B)+38)))
	if QQ == 0 {
		pQ = aaZ
		goto y1
	}
	if !guarded && uint64(bz)|(m.MemSize.Load()-uint64(bz+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(bz)+8)) = uint16(QQ)
	goto aT
yY:
	aa0 = B + 56
	m.StepsLeft = d - 1
	Fn16491(m, aa0, pO, i)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(B) >= m.MaxMem || !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+62)) >= 1<<48 {
		panic(oob{})
	}
	QR = int32(*(*uint16)(unsafe.Add(a, uint64(B)+60)))
	if QR == 0 {
		pR = aa0
		goto yZ
	}
	if !guarded && uint64(bz)|(m.MemSize.Load()-uint64(bz+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(bz)+8)) = uint16(QR)
	goto aT
yW:
	aa1 = B + 80
	m.StepsLeft = d - 1
	Fn16490(m, aa1, pO, i)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(B) >= m.MaxMem || !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+90)) >= 1<<48 {
		panic(oob{})
	}
	QS = int32(*(*uint16)(unsafe.Add(a, uint64(B)+88)))
	if QS == 0 {
		pS = aa1
		goto yX
	}
	if !guarded && uint64(bz)|(m.MemSize.Load()-uint64(bz+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(bz)+8)) = uint16(QS)
	goto aT
yK:
	m.StepsLeft = d - 1
	Fn16490(m, bQ, B6, i)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(bQ) >= m.MaxMem || !guarded && uint64(bQ)|(m.MemSize.Load()-uint64(bQ+10)) >= 1<<48 {
		panic(oob{})
	}
	QU = int32(*(*uint16)(unsafe.Add(a, uint64(bQ)+8)))
	if QU == 0 {
		pU = bQ
		goto yL
	}
	*(*uint16)(unsafe.Add(a, uint64(pT)+16)) = uint16(QU)
	goto dc
yM:
	aa4 = bQ + 16
	m.StepsLeft = d - 1
	Fn16490(m, aa4, B6, B7)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(bQ) >= m.MaxMem || !guarded && uint64(bQ)|(m.MemSize.Load()-uint64(bQ+26)) >= 1<<48 {
		panic(oob{})
	}
	QV = int32(*(*uint16)(unsafe.Add(a, uint64(bQ)+24)))
	if QV == 0 {
		pV = aa4
		goto yN
	}
	*(*uint16)(unsafe.Add(a, uint64(pT)+16)) = uint16(QV)
	goto dc
yP:
	vw = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(vw+br<<3) >= m.MaxMem || !guarded && uint64(vw+br<<3)|(m.MemSize.Load()-uint64(vw+br<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(vw+br<<3))) = vm
	goto yQ
x9:
	if int64(uint64(i+7)>>12) != vx {
		goto y2
	}
	if !guarded && uint64(cB)|(m.MemSize.Load()-uint64(cB+16)) >= 1<<48 {
		panic(oob{})
	}
	atj = *(*int64)(unsafe.Add(a, uint64(cB)+8))
	p2 = atj + i
y3:
	ajM = 0
	if guarded && uint64(C) >= m.MaxMem || !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+106)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(C)+104)) = uint16(ajM)
	if guarded && uint64(p2) >= m.MaxMem || !guarded && uint64(p2)|(m.MemSize.Load()-uint64(p2+8)) >= 1<<48 {
		panic(oob{})
	}
	atk = *(*int64)(unsafe.Add(a, uint64(p2)))
	*(*int64)(unsafe.Add(a, uint64(C)+96)) = atk
	do = C + 96
	goto bF
x8:
	if int64(uint64(i+3)>>12) != vx {
		goto y4
	}
	if !guarded && uint64(cB)|(m.MemSize.Load()-uint64(cB+16)) >= 1<<48 {
		panic(oob{})
	}
	ath = *(*int64)(unsafe.Add(a, uint64(cB)+8))
	p1 = ath + i
y5:
	ajL = 0
	if guarded && uint64(C) >= m.MaxMem || !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(C)+72)) = uint16(ajL)
	if guarded && uint64(p1) >= m.MaxMem || !guarded && uint64(p1)|(m.MemSize.Load()-uint64(p1+4)) >= 1<<48 {
		panic(oob{})
	}
	ati = int64(*(*uint32)(unsafe.Add(a, uint64(p1))))
	*(*int64)(unsafe.Add(a, uint64(C)+64)) = ati
	do = C - -64
	goto bF
x7:
	if int64(uint64(i+1)>>12) != vx {
		goto y6
	}
	if !guarded && uint64(cB)|(m.MemSize.Load()-uint64(cB+16)) >= 1<<48 {
		panic(oob{})
	}
	atf = *(*int64)(unsafe.Add(a, uint64(cB)+8))
	p0 = atf + i
y7:
	ajK = 0
	if guarded && uint64(C) >= m.MaxMem || !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+50)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(C)+48)) = uint16(ajK)
	if guarded && uint64(p0) >= m.MaxMem || !guarded && uint64(p0)|(m.MemSize.Load()-uint64(p0+2)) >= 1<<48 {
		panic(oob{})
	}
	atg = int64(*(*uint16)(unsafe.Add(a, uint64(p0))))
	*(*int64)(unsafe.Add(a, uint64(C)+40)) = atg
	do = C + 40
	goto bF
ya:
	m.StepsLeft = d - 1
	Fn16493(m, C+12, pY, i)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(C) >= m.MaxMem || !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+14)) >= 1<<48 {
		panic(oob{})
	}
	QX = int32(*(*uint16)(unsafe.Add(a, uint64(C)+12)))
	if QX != 0 {
		*(*uint16)(unsafe.Add(a, uint64(pX)+8)) = uint16(QX)
		goto aO
	}
	if !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+15)) >= 1<<48 {
		panic(oob{})
	}
	ajH = int32(*(*uint8)(unsafe.Add(a, uint64(C)+14)))
	QY = ajH
	goto yb
y6:
	aa7 = C + 36
	m.StepsLeft = d - 1
	Fn16492(m, aa7, pY, i)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(C) >= m.MaxMem || !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+40)) >= 1<<48 {
		panic(oob{})
	}
	QZ = int32(*(*uint16)(unsafe.Add(a, uint64(C)+38)))
	if QZ == 0 {
		p0 = aa7
		goto y7
	}
	*(*uint16)(unsafe.Add(a, uint64(pX)+8)) = uint16(QZ)
	goto aO
y4:
	aa8 = C + 56
	m.StepsLeft = d - 1
	Fn16491(m, aa8, pY, i)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(C) >= m.MaxMem || !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+62)) >= 1<<48 {
		panic(oob{})
	}
	Q0 = int32(*(*uint16)(unsafe.Add(a, uint64(C)+60)))
	if Q0 == 0 {
		p1 = aa8
		goto y5
	}
	*(*uint16)(unsafe.Add(a, uint64(pX)+8)) = uint16(Q0)
	goto aO
y2:
	aa9 = C + 80
	m.StepsLeft = d - 1
	Fn16490(m, aa9, pY, i)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(C) >= m.MaxMem || !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+90)) >= 1<<48 {
		panic(oob{})
	}
	Q1 = int32(*(*uint16)(unsafe.Add(a, uint64(C)+88)))
	if Q1 == 0 {
		p2 = aa9
		goto y3
	}
	*(*uint16)(unsafe.Add(a, uint64(pX)+8)) = uint16(Q1)
	goto aO
yd:
	abb = base.I64_extend_i32_u(64-Q3) & 127
	B9 = B8 << (uint(abb) % 64) >> (uint(abb) % 64) & 4294967295
	goto c7
yc:
	aba = base.I64_extend_i32_u(64-Q3) & 127
	B9 = B8 << (uint(aba) % 64) >> (uint(aba) % 64)
	goto c7
ye:
	vz = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(vz+br<<3) >= m.MaxMem || !guarded && uint64(vz+br<<3)|(m.MemSize.Load()-uint64(vz+br<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(vz+br<<3))) = vm
	goto yf
ys:
	if !guarded && uint64(g7+263944)|(m.MemSize.Load()-uint64(g7+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	vE = *(*int64)(unsafe.Add(a, uint64(g7+263944)+8))
	if guarded && uint64(vE+i) >= m.MaxMem || !guarded && uint64(vE+i)|(m.MemSize.Load()-uint64(vE+i+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vE+i))) = uint8(Q4)
	dB = 0
	goto G
y8:
	if !guarded && uint64(g8+263944)|(m.MemSize.Load()-uint64(g8+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	vD = *(*int64)(unsafe.Add(a, uint64(g8+263944)+8))
	if guarded && uint64(vD+i) >= m.MaxMem || !guarded && uint64(vD+i)|(m.MemSize.Load()-uint64(vD+i+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(vD+i))) = uint16(Q6)
	dB = 0
	goto G
y9:
	if !guarded && uint64(g9+263944)|(m.MemSize.Load()-uint64(g9+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	vC = *(*int64)(unsafe.Add(a, uint64(g9+263944)+8))
	if guarded && uint64(vC+i) >= m.MaxMem || !guarded && uint64(vC+i)|(m.MemSize.Load()-uint64(vC+i+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(vC+i))) = Q8
	dB = 0
	goto G
dd:
	dB = 0
	goto G
za:
	if !guarded && uint64(ha+263944)|(m.MemSize.Load()-uint64(ha+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	vB = *(*int64)(unsafe.Add(a, uint64(ha+263944)+8))
	if guarded && uint64(vB+i) >= m.MaxMem || !guarded && uint64(vB+i)|(m.MemSize.Load()-uint64(vB+i+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(vB+i))) = i2
	goto dd
aQ:
	dB = sL
	goto G
yr:
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	abf = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	ha = abf + int64(uint64(i)>>8)&262128
	if guarded && uint64(ha) >= m.MaxMem || !guarded && uint64(ha)|(m.MemSize.Load()-uint64(ha+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	atq = *(*int64)(unsafe.Add(a, uint64(ha)+uint64(_consts[33])))
	if atq == int64(uint64(i+7)>>12) {
		goto za
	}
	m.StepsLeft = d - 1
	Ra = Fn16486(m, abf, i, i2)
	a = m.M
	d = m.StepsLeft
	if Ra&65535 == 0 {
		goto dd
	}
	sL = Ra
	goto aQ
yq:
	Q8 = base.I32_wrap_i64(i2)
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	abe = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	g9 = abe + int64(uint64(i)>>8)&262128
	if guarded && uint64(g9) >= m.MaxMem || !guarded && uint64(g9)|(m.MemSize.Load()-uint64(g9+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	atp = *(*int64)(unsafe.Add(a, uint64(g9)+uint64(_consts[33])))
	if atp == int64(uint64(i+3)>>12) {
		goto y9
	}
	m.StepsLeft = d - 1
	Q9 = Fn16487(m, abe, i, Q8)
	a = m.M
	d = m.StepsLeft
	if Q9&65535 != 0 {
		sL = Q9
		goto aQ
	}
	dB = 0
	goto G
yp:
	Q6 = base.I32_wrap_i64(i2)
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	abd = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	g8 = abd + int64(uint64(i)>>8)&262128
	if guarded && uint64(g8) >= m.MaxMem || !guarded && uint64(g8)|(m.MemSize.Load()-uint64(g8+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	ato = *(*int64)(unsafe.Add(a, uint64(g8)+uint64(_consts[33])))
	if ato == int64(uint64(i+1)>>12) {
		goto y8
	}
	m.StepsLeft = d - 1
	Q7 = Fn16488(m, abd, i, Q6)
	a = m.M
	d = m.StepsLeft
	if Q7&65535 != 0 {
		sL = Q7
		goto aQ
	}
	dB = 0
	goto G
yo:
	vF = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(vF+br<<3) >= m.MaxMem || !guarded && uint64(vF+br<<3)|(m.MemSize.Load()-uint64(vF+br<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(vF+br<<3))) = vm
	goto af
bH:
	akc = int32(uint32(zi) >> 16)
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+97)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+96)) = uint8(akc)
	akd = int32(*(*uint8)(unsafe.Add(a, uint64(b)+96)))
	cD = zh
	c1 = akd
	goto m
eZ:
	p4 = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(p4) >= m.MaxMem || !guarded && uint64(p4)|(m.MemSize.Load()-uint64(p4+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(p4)+16)) = ae
	*(*int32)(unsafe.Add(a, uint64(p4)+8)) = 5
	if !guarded && m.MemSize.Load() < uint64(_consts[43]) {
		panic(oob{})
	}
	Rc = *(*int32)(unsafe.Add(a, _consts[44]))
	zh = Rc
	zi = Rc & -65536
	goto bH
e0:
	if guarded && uint64(e+base.I64_extend_i32_u(kf)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(kf)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(kf)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	atr = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(kf)<<3)))
	at = atr
	goto e1
de:
	if !guarded && m.MemSize.Load() < uint64(_consts[38]) {
		panic(oob{})
	}
	RY = *(*int32)(unsafe.Add(a, _consts[39]))
	zh = RY
	zi = RY & -65536
	goto bH
aj:
	zh = sM
	zi = 0
	goto bH
i:
	RX = 31
	kg = c & RX
	if kg == RX {
		goto de
	}
	vK = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(vK+base.I64_extend_i32_u(kg)<<3) >= m.MaxMem || !guarded && uint64(vK+base.I64_extend_i32_u(kg)<<3)|(m.MemSize.Load()-uint64(vK+base.I64_extend_i32_u(kg)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(vK+base.I64_extend_i32_u(kg)<<3))) = bR
	goto de
zb:
	if guarded && uint64(aa) >= m.MaxMem || !guarded && uint64(aa)|(m.MemSize.Load()-uint64(aa+8)) >= 1<<48 {
		panic(oob{})
	}
	atN = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(aa))), base.Ui64(at)))
	bR = atN
	goto i
df:
	bR = base.I64_extend_i32_u(RW)
	goto i
zc:
	if guarded && uint64(Z) >= m.MaxMem || !guarded && uint64(Z)|(m.MemSize.Load()-uint64(Z+4)) >= 1<<48 {
		panic(oob{})
	}
	akb = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(Z))), base.Ui32(aR)))
	RW = akb
	goto df
U:
	bR = base.I64_extend_i32_u(h6) & 65535
	goto i
zd:
	if guarded && uint64(Y) >= m.MaxMem || !guarded && uint64(Y)|(m.MemSize.Load()-uint64(Y+2)) >= 1<<48 {
		panic(oob{})
	}
	aka = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(Y)), 65535, base.Ui32(bE)))
	h6 = aka
	goto U
L:
	bR = base.I64_extend_i32_u(h5) & 255
	goto i
e8:
	if guarded && uint64(X) >= m.MaxMem || !guarded && uint64(X)|(m.MemSize.Load()-uint64(X+1)) >= 1<<48 {
		panic(oob{})
	}
	aj9 = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(X)), 255, base.Ui32(bL)))
	h5 = aj9
	goto L
e4:
	p8 = bc + int64(uint64(ae)>>8)&262128
	cL = p8 + 263944
	if guarded && uint64(p8) >= m.MaxMem || !guarded && uint64(p8)|(m.MemSize.Load()-uint64(p8+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	abo = *(*int64)(unsafe.Add(a, uint64(p8)+uint64(_consts[33])))
	Cd = int64(uint64(ae) >> 12)
	if abo == Cd {
		goto ze
	}
	if Cd|int64(-9223372036854775807-1) == abo {
		goto zf
	}
	m.StepsLeft = d - 1
	Fn16485(m, b+144, bc, ae, 1)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+154)) >= 1<<48 {
		panic(oob{})
	}
	RT = int32(*(*uint16)(unsafe.Add(a, uint64(b)+152)))
	if RT != 0 {
		sM = RT
		goto aj
	}
	if !guarded && uint64(cL)|(m.MemSize.Load()-uint64(cL+16)) >= 1<<48 {
		panic(oob{})
	}
	atG = *(*int64)(unsafe.Add(a, uint64(cL)+8))
	abp = atG + ae
	atH = *(*int64)(unsafe.Add(a, uint64(cL)))
	if 0 <= atH {
		aa = abp
		goto bI
	}
	vJ = abp
zg:
	m.StepsLeft = d - 1
	aj8 = Fn16494(m, bc, vJ, 8)
	a = m.M
	d = m.StepsLeft
	if aj8&1 != 0 {
		aa = vJ
		goto bI
	}
	*(*int64)(unsafe.Add(a, uint64(cL))) = Cd
	aa = vJ
bI:
	RU = base.I32_wrap_i64(base.I64_extend_i32_u(ew) & 15)
	switch RU {
	case 0:
		goto zb
	case 1:
		goto zh
	case 2:
		goto zi
	case 3:
		goto zj
	default:
	case 8:
		goto zk
	}
	if guarded && uint64(aa) >= m.MaxMem || !guarded && uint64(aa)|(m.MemSize.Load()-uint64(aa+8)) >= 1<<48 {
		panic(oob{})
	}
	atM = int64(atomic.LoadUint64((*uint64)(unsafe.Add(a, uint64(aa)))))
	a1 = atM
zl:
	dr++
	if dr&8191 == 0 {
		base.SpinRelax()
	}
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	RV = 28
	if ew<<(uint(RV)%32)>>(uint(RV)%32) < 0 {
		ee = at
		goto t
	}
	switch RU - 1 {
	case 0:
		goto zm
	case 1:
		goto zn
	case 2:
		goto zo
	case 3:
		goto zp
	case 4:
		goto zq
	case 5:
		goto zr
	case 6:
		goto zs
	default:
	}
	ee = a1 + at
t:
	Ce = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(aa))), base.Ui64(a1), base.Ui64(ee)))
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+145)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+144)) = uint8(base.B2i32(Ce != a1))
	if a1 == Ce {
		bR = a1
		goto i
	}
	a1 = Ce
	goto zl
e3:
	p7 = bc + int64(uint64(ae)>>8)&262128
	cK = p7 + 263944
	if guarded && uint64(p7) >= m.MaxMem || !guarded && uint64(p7)|(m.MemSize.Load()-uint64(p7+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	abm = *(*int64)(unsafe.Add(a, uint64(p7)+uint64(_consts[33])))
	Cc = int64(uint64(ae) >> 12)
	if abm == Cc {
		goto zt
	}
	if Cc|int64(-9223372036854775807-1) == abm {
		goto zu
	}
	m.StepsLeft = d - 1
	Fn16485(m, b+144, bc, ae, 1)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+154)) >= 1<<48 {
		panic(oob{})
	}
	RM = int32(*(*uint16)(unsafe.Add(a, uint64(b)+152)))
	if RM != 0 {
		sM = RM
		goto aj
	}
	if !guarded && uint64(cK)|(m.MemSize.Load()-uint64(cK+16)) >= 1<<48 {
		panic(oob{})
	}
	atC = *(*int64)(unsafe.Add(a, uint64(cK)+8))
	abn = atC + ae
	atD = *(*int64)(unsafe.Add(a, uint64(cK)))
	if 0 <= atD {
		Z = abn
		goto bJ
	}
	vI = abn
zv:
	m.StepsLeft = d - 1
	aj2 = Fn16494(m, bc, vI, 4)
	a = m.M
	d = m.StepsLeft
	if aj2&1 != 0 {
		Z = vI
		goto bJ
	}
	*(*int64)(unsafe.Add(a, uint64(cK))) = Cc
	Z = vI
bJ:
	aR = base.I32_wrap_i64(at)
	RN = base.I32_wrap_i64(base.I64_extend_i32_u(ew) & 15)
	switch RN {
	case 0:
		goto zc
	case 1:
		goto zw
	case 2:
		goto zx
	case 3:
		goto zy
	default:
	case 8:
		goto zz
	}
	if guarded && uint64(Z) >= m.MaxMem || !guarded && uint64(Z)|(m.MemSize.Load()-uint64(Z+4)) >= 1<<48 {
		panic(oob{})
	}
	aj7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint64(Z)))))
	aX = aj7
zA:
	dr++
	if dr&8191 == 0 {
		base.SpinRelax()
	}
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	RO = 28
	if ew<<(uint(RO)%32)>>(uint(RO)%32) < 0 {
		dD = aR
		goto u
	}
	switch RN - 1 {
	case 0:
		goto zB
	case 1:
		goto zC
	case 2:
		goto zD
	case 3:
		goto zE
	case 4:
		goto zF
	case 5:
		goto zG
	case 6:
		goto zH
	default:
	}
	dD = aX + aR
u:
	zg = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint64(Z))), base.Ui32(aX), base.Ui32(dD)))
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+145)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+144)) = uint8(base.B2i32(zg != aX))
	if aX == zg {
		RW = aX
		goto df
	}
	aX = zg
	goto zA
e2:
	p6 = bc + int64(uint64(ae)>>8)&262128
	cJ = p6 + 263944
	if guarded && uint64(p6) >= m.MaxMem || !guarded && uint64(p6)|(m.MemSize.Load()-uint64(p6+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	abk = *(*int64)(unsafe.Add(a, uint64(p6)+uint64(_consts[33])))
	Cb = int64(uint64(ae) >> 12)
	if abk == Cb {
		goto zI
	}
	if Cb|int64(-9223372036854775807-1) == abk {
		goto zJ
	}
	m.StepsLeft = d - 1
	Fn16485(m, b+144, bc, ae, 1)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+154)) >= 1<<48 {
		panic(oob{})
	}
	Ru = int32(*(*uint16)(unsafe.Add(a, uint64(b)+152)))
	if Ru != 0 {
		sM = Ru
		goto aj
	}
	if !guarded && uint64(cJ)|(m.MemSize.Load()-uint64(cJ+16)) >= 1<<48 {
		panic(oob{})
	}
	aty = *(*int64)(unsafe.Add(a, uint64(cJ)+8))
	abl = aty + ae
	atz = *(*int64)(unsafe.Add(a, uint64(cJ)))
	if 0 <= atz {
		Y = abl
		goto bK
	}
	vH = abl
zK:
	m.StepsLeft = d - 1
	ajW = Fn16494(m, bc, vH, 2)
	a = m.M
	d = m.StepsLeft
	if ajW&1 != 0 {
		Y = vH
		goto bK
	}
	*(*int64)(unsafe.Add(a, uint64(cJ))) = Cb
	Y = vH
bK:
	bE = base.I32_wrap_i64(at)
	Rv = base.I32_wrap_i64(base.I64_extend_i32_u(ew) & 15)
	switch Rv {
	case 0:
		goto zd
	case 1:
		goto zL
	case 2:
		goto zM
	case 3:
		goto zN
	default:
	case 8:
		goto zO
	}
	aj1 = base.AtomicLoad32_16u_m64(m, Y, int64(0))
	b4 = aj1
zP:
	dr++
	if dr&4095 == 0 {
		base.SpinRelax()
	}
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Rw = 28
	if ew<<(uint(Rw)%32)>>(uint(Rw)%32) < 0 {
		dC = bE
		goto v
	}
	switch Rv - 1 {
	case 0:
		goto zQ
	case 1:
		goto zR
	case 2:
		goto zS
	case 3:
		goto zT
	case 4:
		goto zU
	case 5:
		goto zV
	case 6:
		goto zW
	default:
	}
	dC = b4 + bE
v:
	if guarded && uint64(Y) >= m.MaxMem || !guarded && uint64(Y)|(m.MemSize.Load()-uint64(Y+2)) >= 1<<48 {
		panic(oob{})
	}
	zf = int32(base.AtomicRmwCmpxchgLane(unsafe.Add(a, uint64(Y)), 65535, base.Ui32(b4), base.Ui32(dC)))
	RL = b4 & 65535
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+145)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+144)) = uint8(base.B2i32(zf != RL))
	if zf == RL {
		h6 = b4
		goto U
	}
	b4 = zf
	goto zP
e5:
	if !guarded && uint64(cI)|(m.MemSize.Load()-uint64(cI+16)) >= 1<<48 {
		panic(oob{})
	}
	ats = *(*int64)(unsafe.Add(a, uint64(cI)+8))
	X = ats + ae
	goto a3
e6:
	if !guarded && uint64(cI)|(m.MemSize.Load()-uint64(cI+16)) >= 1<<48 {
		panic(oob{})
	}
	att = *(*int64)(unsafe.Add(a, uint64(cI)+8))
	vG = att + ae
	goto e7
fc:
	if guarded && uint64(X) >= m.MaxMem || !guarded && uint64(X)|(m.MemSize.Load()-uint64(X+1)) >= 1<<48 {
		panic(oob{})
	}
	ajU = int32(base.AtomicRmwXchgLane(unsafe.Add(a, uint64(X)), 255, base.Ui32(bL)))
	h5 = ajU
	goto L
fb:
	if guarded && uint64(X) >= m.MaxMem || !guarded && uint64(X)|(m.MemSize.Load()-uint64(X+1)) >= 1<<48 {
		panic(oob{})
	}
	ajT = int32(base.AtomicRmwOrLane(unsafe.Add(a, uint64(X)), 255, base.Ui32(bL)))
	h5 = ajT
	goto L
fa:
	if guarded && uint64(X) >= m.MaxMem || !guarded && uint64(X)|(m.MemSize.Load()-uint64(X+1)) >= 1<<48 {
		panic(oob{})
	}
	ajS = int32(base.AtomicRmwXorLane(unsafe.Add(a, uint64(X)), 255, base.Ui32(bL)))
	h5 = ajS
	goto L
e9:
	if guarded && uint64(X) >= m.MaxMem || !guarded && uint64(X)|(m.MemSize.Load()-uint64(X+1)) >= 1<<48 {
		panic(oob{})
	}
	ajR = int32(base.AtomicRmwAndLane(unsafe.Add(a, uint64(X)), 255, base.Ui32(bL^-1)))
	h5 = ajR
	goto L
fk:
	Rp = 255
	Rq = b3 & Rp
	Rr = bL & Rp
	if uint32(Rq) < uint32(Rr) {
		goto zX
	}
	Rs = Rr
zY:
	ex = Rs
	goto y
fj:
	Rl = 255
	Rm = b3 & Rl
	Rn = bL & Rl
	if uint32(Rn) < uint32(Rm) {
		goto zZ
	}
	Ro = Rn
z0:
	ex = Ro
	goto y
fi:
	Ri = base.I32_extend8_s(b3)
	Rj = base.I32_extend8_s(bL)
	if Ri < Rj {
		goto z1
	}
	Rk = Rj
z2:
	ex = Rk
	goto y
fh:
	Rf = base.I32_extend8_s(b3)
	Rg = base.I32_extend8_s(bL)
	if Rg < Rf {
		goto z3
	}
	Rh = Rg
z4:
	ex = Rh
	goto y
fg:
	ex = b3 | bL
	goto y
ff:
	ex = b3 ^ bL
	goto y
fe:
	ex = b3 & (bL ^ -1)
	goto y
z3:
	Rh = Rf
	goto z4
z1:
	Rk = Ri
	goto z2
zZ:
	Ro = Rm
	goto z0
zX:
	Rs = Rq
	goto zY
zI:
	if !guarded && uint64(cJ)|(m.MemSize.Load()-uint64(cJ+16)) >= 1<<48 {
		panic(oob{})
	}
	atw = *(*int64)(unsafe.Add(a, uint64(cJ)+8))
	Y = atw + ae
	goto bK
zJ:
	if !guarded && uint64(cJ)|(m.MemSize.Load()-uint64(cJ+16)) >= 1<<48 {
		panic(oob{})
	}
	atx = *(*int64)(unsafe.Add(a, uint64(cJ)+8))
	vH = atx + ae
	goto zK
zO:
	if guarded && uint64(Y) >= m.MaxMem || !guarded && uint64(Y)|(m.MemSize.Load()-uint64(Y+2)) >= 1<<48 {
		panic(oob{})
	}
	aj0 = int32(base.AtomicRmwXchgLane(unsafe.Add(a, uint64(Y)), 65535, base.Ui32(bE)))
	h6 = aj0
	goto U
zN:
	if guarded && uint64(Y) >= m.MaxMem || !guarded && uint64(Y)|(m.MemSize.Load()-uint64(Y+2)) >= 1<<48 {
		panic(oob{})
	}
	ajZ = int32(base.AtomicRmwOrLane(unsafe.Add(a, uint64(Y)), 65535, base.Ui32(bE)))
	h6 = ajZ
	goto U
zM:
	if guarded && uint64(Y) >= m.MaxMem || !guarded && uint64(Y)|(m.MemSize.Load()-uint64(Y+2)) >= 1<<48 {
		panic(oob{})
	}
	ajY = int32(base.AtomicRmwXorLane(unsafe.Add(a, uint64(Y)), 65535, base.Ui32(bE)))
	h6 = ajY
	goto U
zL:
	if guarded && uint64(Y) >= m.MaxMem || !guarded && uint64(Y)|(m.MemSize.Load()-uint64(Y+2)) >= 1<<48 {
		panic(oob{})
	}
	ajX = int32(base.AtomicRmwAndLane(unsafe.Add(a, uint64(Y)), 65535, base.Ui32(bE^-1)))
	h6 = ajX
	goto U
zW:
	RH = 65535
	RI = b4 & RH
	RJ = bE & RH
	if uint32(RI) < uint32(RJ) {
		goto z5
	}
	RK = RJ
z6:
	dC = RK
	goto v
zV:
	RD = 65535
	RE = b4 & RD
	RF = bE & RD
	if uint32(RF) < uint32(RE) {
		goto z7
	}
	RG = RF
z8:
	dC = RG
	goto v
zU:
	RA = base.I32_extend16_s(b4)
	RB = base.I32_extend16_s(bE)
	if RA < RB {
		goto z9
	}
	RC = RB
Aa:
	dC = RC
	goto v
zT:
	Rx = base.I32_extend16_s(b4)
	Ry = base.I32_extend16_s(bE)
	if Ry < Rx {
		goto Ab
	}
	Rz = Ry
Ac:
	dC = Rz
	goto v
zS:
	dC = b4 | bE
	goto v
zR:
	dC = b4 ^ bE
	goto v
zQ:
	dC = b4 & (bE ^ -1)
	goto v
Ab:
	Rz = Rx
	goto Ac
z9:
	RC = RA
	goto Aa
z7:
	RG = RE
	goto z8
z5:
	RK = RI
	goto z6
zt:
	if !guarded && uint64(cK)|(m.MemSize.Load()-uint64(cK+16)) >= 1<<48 {
		panic(oob{})
	}
	atA = *(*int64)(unsafe.Add(a, uint64(cK)+8))
	Z = atA + ae
	goto bJ
zu:
	if !guarded && uint64(cK)|(m.MemSize.Load()-uint64(cK+16)) >= 1<<48 {
		panic(oob{})
	}
	atB = *(*int64)(unsafe.Add(a, uint64(cK)+8))
	vI = atB + ae
	goto zv
zz:
	if guarded && uint64(Z) >= m.MaxMem || !guarded && uint64(Z)|(m.MemSize.Load()-uint64(Z+4)) >= 1<<48 {
		panic(oob{})
	}
	aj6 = int32(base.AtomicRmwXchgU32((*uint32)(unsafe.Add(a, uint64(Z))), base.Ui32(aR)))
	bR = base.I64_extend_i32_u(aj6)
	goto i
zy:
	if guarded && uint64(Z) >= m.MaxMem || !guarded && uint64(Z)|(m.MemSize.Load()-uint64(Z+4)) >= 1<<48 {
		panic(oob{})
	}
	aj5 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint64(Z))), base.Ui32(aR)))
	bR = base.I64_extend_i32_u(aj5)
	goto i
zx:
	if guarded && uint64(Z) >= m.MaxMem || !guarded && uint64(Z)|(m.MemSize.Load()-uint64(Z+4)) >= 1<<48 {
		panic(oob{})
	}
	aj4 = int32(base.AtomicRmwXorU32((*uint32)(unsafe.Add(a, uint64(Z))), base.Ui32(aR)))
	bR = base.I64_extend_i32_u(aj4)
	goto i
zw:
	if guarded && uint64(Z) >= m.MaxMem || !guarded && uint64(Z)|(m.MemSize.Load()-uint64(Z+4)) >= 1<<48 {
		panic(oob{})
	}
	aj3 = int32(base.AtomicRmwAndU32((*uint32)(unsafe.Add(a, uint64(Z))), base.Ui32(aR^-1)))
	bR = base.I64_extend_i32_u(aj3)
	goto i
zH:
	if uint32(aX) < uint32(aR) {
		goto Ad
	}
	RS = aR
Ae:
	dD = RS
	goto u
zG:
	if uint32(aR) < uint32(aX) {
		goto Af
	}
	RR = aR
Ag:
	dD = RR
	goto u
zF:
	if aX < aR {
		goto Ah
	}
	RQ = aR
Ai:
	dD = RQ
	goto u
zE:
	if aR < aX {
		goto Aj
	}
	RP = aR
Ak:
	dD = RP
	goto u
zD:
	dD = aX | aR
	goto u
zC:
	dD = aX ^ aR
	goto u
zB:
	dD = aX & (aR ^ -1)
	goto u
Aj:
	RP = aX
	goto Ak
Ah:
	RQ = aX
	goto Ai
Af:
	RR = aX
	goto Ag
Ad:
	RS = aX
	goto Ae
ze:
	if !guarded && uint64(cL)|(m.MemSize.Load()-uint64(cL+16)) >= 1<<48 {
		panic(oob{})
	}
	atE = *(*int64)(unsafe.Add(a, uint64(cL)+8))
	aa = atE + ae
	goto bI
zf:
	if !guarded && uint64(cL)|(m.MemSize.Load()-uint64(cL+16)) >= 1<<48 {
		panic(oob{})
	}
	atF = *(*int64)(unsafe.Add(a, uint64(cL)+8))
	vJ = atF + ae
	goto zg
zk:
	if guarded && uint64(aa) >= m.MaxMem || !guarded && uint64(aa)|(m.MemSize.Load()-uint64(aa+8)) >= 1<<48 {
		panic(oob{})
	}
	atL = int64(base.AtomicRmwXchgU64((*uint64)(unsafe.Add(a, uint64(aa))), base.Ui64(at)))
	bR = atL
	goto i
zj:
	if guarded && uint64(aa) >= m.MaxMem || !guarded && uint64(aa)|(m.MemSize.Load()-uint64(aa+8)) >= 1<<48 {
		panic(oob{})
	}
	atK = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(aa))), base.Ui64(at)))
	bR = atK
	goto i
zi:
	if guarded && uint64(aa) >= m.MaxMem || !guarded && uint64(aa)|(m.MemSize.Load()-uint64(aa+8)) >= 1<<48 {
		panic(oob{})
	}
	atJ = int64(base.AtomicRmwXorU64((*uint64)(unsafe.Add(a, uint64(aa))), base.Ui64(at)))
	bR = atJ
	goto i
zh:
	if guarded && uint64(aa) >= m.MaxMem || !guarded && uint64(aa)|(m.MemSize.Load()-uint64(aa+8)) >= 1<<48 {
		panic(oob{})
	}
	atI = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(aa))), base.Ui64(at^-1)))
	bR = atI
	goto i
zs:
	if uint64(a1) < uint64(at) {
		goto Al
	}
	abt = at
Am:
	ee = abt
	goto t
zr:
	if uint64(at) < uint64(a1) {
		goto An
	}
	abs = at
Ao:
	ee = abs
	goto t
zq:
	if a1 < at {
		goto Ap
	}
	abr = at
Aq:
	ee = abr
	goto t
zp:
	if at < a1 {
		goto Ar
	}
	abq = at
As:
	ee = abq
	goto t
zo:
	ee = a1 | at
	goto t
zn:
	ee = a1 ^ at
	goto t
zm:
	ee = a1 & (at ^ -1)
	goto t
Ar:
	abq = a1
	goto As
Ap:
	abr = a1
	goto Aq
An:
	abs = a1
	goto Ao
Al:
	abt = a1
	goto Am
eX:
	abu = base.I64_extend32_s(UH)
	goto eY
eT:
	m.StepsLeft = d - 1
	Fn16490(m, bS, Cf, i3)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(bS) >= m.MaxMem || !guarded && uint64(bS)|(m.MemSize.Load()-uint64(bS+10)) >= 1<<48 {
		panic(oob{})
	}
	R0 = int32(*(*uint16)(unsafe.Add(a, uint64(bS)+8)))
	if R0 == 0 {
		qa = bS
		goto eU
	}
	*(*uint16)(unsafe.Add(a, uint64(p9)+16)) = uint16(R0)
	goto ce
eV:
	abx = bS + 16
	m.StepsLeft = d - 1
	Fn16490(m, abx, Cf, Cg)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(bS) >= m.MaxMem || !guarded && uint64(bS)|(m.MemSize.Load()-uint64(bS+26)) >= 1<<48 {
		panic(oob{})
	}
	R1 = int32(*(*uint16)(unsafe.Add(a, uint64(bS)+24)))
	if R1 == 0 {
		qb = abx
		goto eW
	}
	*(*uint16)(unsafe.Add(a, uint64(p9)+16)) = uint16(R1)
	goto ce
eQ:
	vM = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(vM+a7<<3) >= m.MaxMem || !guarded && uint64(vM+a7<<3)|(m.MemSize.Load()-uint64(vM+a7<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(vM+a7<<3))) = th
	goto eR
eJ:
	if !guarded && uint64(hd+263944)|(m.MemSize.Load()-uint64(hd+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	vQ = *(*int64)(unsafe.Add(a, uint64(hd+263944)+8))
	if guarded && uint64(vQ+h) >= m.MaxMem || !guarded && uint64(vQ+h)|(m.MemSize.Load()-uint64(vQ+h+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vQ+h))) = uint8(R3)
	dE = 0
	goto w
At:
	if !guarded && uint64(he+263944)|(m.MemSize.Load()-uint64(he+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	vP = *(*int64)(unsafe.Add(a, uint64(he+263944)+8))
	if guarded && uint64(vP+h) >= m.MaxMem || !guarded && uint64(vP+h)|(m.MemSize.Load()-uint64(vP+h+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(vP+h))) = uint16(R5)
	dE = 0
	goto w
Au:
	if !guarded && uint64(hf+263944)|(m.MemSize.Load()-uint64(hf+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	vO = *(*int64)(unsafe.Add(a, uint64(hf+263944)+8))
	if guarded && uint64(vO+h) >= m.MaxMem || !guarded && uint64(vO+h)|(m.MemSize.Load()-uint64(vO+h+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(vO+h))) = R7
	dE = 0
	goto w
dg:
	dE = 0
	goto w
Av:
	if !guarded && uint64(hg+263944)|(m.MemSize.Load()-uint64(hg+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	vN = *(*int64)(unsafe.Add(a, uint64(hg+263944)+8))
	if guarded && uint64(vN+h) >= m.MaxMem || !guarded && uint64(vN+h)|(m.MemSize.Load()-uint64(vN+h+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(vN+h))) = i4
	goto dg
ah:
	dE = sN
	goto w
eI:
	abG = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	hg = abG + int64(uint64(h)>>8)&262128
	if guarded && uint64(hg) >= m.MaxMem || !guarded && uint64(hg)|(m.MemSize.Load()-uint64(hg+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	at4 = *(*int64)(unsafe.Add(a, uint64(hg)+uint64(_consts[33])))
	if at4 == int64(uint64(h+7)>>12) {
		goto Av
	}
	m.StepsLeft = d - 1
	R9 = Fn16486(m, abG, h, i4)
	a = m.M
	d = m.StepsLeft
	if R9&65535 == 0 {
		goto dg
	}
	sN = R9
	goto ah
eH:
	R7 = base.I32_wrap_i64(i4)
	abF = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	hf = abF + int64(uint64(h)>>8)&262128
	if guarded && uint64(hf) >= m.MaxMem || !guarded && uint64(hf)|(m.MemSize.Load()-uint64(hf+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	at3 = *(*int64)(unsafe.Add(a, uint64(hf)+uint64(_consts[33])))
	if at3 == int64(uint64(h+3)>>12) {
		goto Au
	}
	m.StepsLeft = d - 1
	R8 = Fn16487(m, abF, h, R7)
	a = m.M
	d = m.StepsLeft
	if R8&65535 != 0 {
		sN = R8
		goto ah
	}
	dE = 0
	goto w
eG:
	R5 = base.I32_wrap_i64(i4)
	abE = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	he = abE + int64(uint64(h)>>8)&262128
	if guarded && uint64(he) >= m.MaxMem || !guarded && uint64(he)|(m.MemSize.Load()-uint64(he+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	at2 = *(*int64)(unsafe.Add(a, uint64(he)+uint64(_consts[33])))
	if at2 == int64(uint64(h+1)>>12) {
		goto At
	}
	m.StepsLeft = d - 1
	R6 = Fn16488(m, abE, h, R5)
	a = m.M
	d = m.StepsLeft
	if R6&65535 != 0 {
		sN = R6
		goto ah
	}
	dE = 0
	goto w
eK:
	vR = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(vR+base.I64_extend_i32_u(a3)<<3) >= m.MaxMem || !guarded && uint64(vR+base.I64_extend_i32_u(a3)<<3)|(m.MemSize.Load()-uint64(vR+base.I64_extend_i32_u(a3)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	at5 = *(*int64)(unsafe.Add(a, uint64(vR+base.I64_extend_i32_u(a3)<<3)))
	i5 = at5
	goto eL
eP:
	if !guarded && uint64(hh+263944)|(m.MemSize.Load()-uint64(hh+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	vV = *(*int64)(unsafe.Add(a, uint64(hh+263944)+8))
	if guarded && uint64(vV+ab) >= m.MaxMem || !guarded && uint64(vV+ab)|(m.MemSize.Load()-uint64(vV+ab+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vV+ab))) = uint8(Sa)
	dF = 0
	goto x
Aw:
	if !guarded && uint64(hi+263944)|(m.MemSize.Load()-uint64(hi+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	vU = *(*int64)(unsafe.Add(a, uint64(hi+263944)+8))
	if guarded && uint64(vU+ab) >= m.MaxMem || !guarded && uint64(vU+ab)|(m.MemSize.Load()-uint64(vU+ab+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(vU+ab))) = uint16(Sc)
	dF = 0
	goto x
Ax:
	if !guarded && uint64(hj+263944)|(m.MemSize.Load()-uint64(hj+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	vT = *(*int64)(unsafe.Add(a, uint64(hj+263944)+8))
	if guarded && uint64(vT+ab) >= m.MaxMem || !guarded && uint64(vT+ab)|(m.MemSize.Load()-uint64(vT+ab+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(vT+ab))) = Se
	dF = 0
	goto x
dh:
	dF = 0
	goto x
Ay:
	if !guarded && uint64(hk+263944)|(m.MemSize.Load()-uint64(hk+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	vS = *(*int64)(unsafe.Add(a, uint64(hk+263944)+8))
	if guarded && uint64(vS+ab) >= m.MaxMem || !guarded && uint64(vS+ab)|(m.MemSize.Load()-uint64(vS+ab+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(vS+ab))) = i5
	goto dh
ai:
	dF = sO
	goto x
eO:
	abK = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	hk = abK + int64(uint64(ab)>>8)&262128
	if guarded && uint64(hk) >= m.MaxMem || !guarded && uint64(hk)|(m.MemSize.Load()-uint64(hk+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	at9 = *(*int64)(unsafe.Add(a, uint64(hk)+uint64(_consts[33])))
	if at9 == int64(uint64(ab+7)>>12) {
		goto Ay
	}
	m.StepsLeft = d - 1
	Sg = Fn16486(m, abK, ab, i5)
	a = m.M
	d = m.StepsLeft
	if Sg&65535 == 0 {
		goto dh
	}
	sO = Sg
	goto ai
eN:
	Se = base.I32_wrap_i64(i5)
	abJ = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	hj = abJ + int64(uint64(ab)>>8)&262128
	if guarded && uint64(hj) >= m.MaxMem || !guarded && uint64(hj)|(m.MemSize.Load()-uint64(hj+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	at8 = *(*int64)(unsafe.Add(a, uint64(hj)+uint64(_consts[33])))
	if at8 == int64(uint64(ab+3)>>12) {
		goto Ax
	}
	m.StepsLeft = d - 1
	Sf = Fn16487(m, abJ, ab, Se)
	a = m.M
	d = m.StepsLeft
	if Sf&65535 != 0 {
		sO = Sf
		goto ai
	}
	dF = 0
	goto x
eM:
	Sc = base.I32_wrap_i64(i5)
	abI = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	hi = abI + int64(uint64(ab)>>8)&262128
	if guarded && uint64(hi) >= m.MaxMem || !guarded && uint64(hi)|(m.MemSize.Load()-uint64(hi+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	at7 = *(*int64)(unsafe.Add(a, uint64(hi)+uint64(_consts[33])))
	if at7 == int64(uint64(ab+1)>>12) {
		goto Aw
	}
	m.StepsLeft = d - 1
	Sd = Fn16488(m, abI, ab, Sc)
	a = m.M
	d = m.StepsLeft
	if Sd&65535 != 0 {
		sO = Sd
		goto ai
	}
	dF = 0
	goto x
eF:
	vW = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(vW+a7<<3) >= m.MaxMem || !guarded && uint64(vW+a7<<3)|(m.MemSize.Load()-uint64(vW+a7<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(vW+a7<<3))) = th
	goto Z
eD:
	vY = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(vY+base.I64_extend_i32_u(bI)<<3) >= m.MaxMem || !guarded && uint64(vY+base.I64_extend_i32_u(bI)<<3)|(m.MemSize.Load()-uint64(vY+base.I64_extend_i32_u(bI)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(vY+base.I64_extend_i32_u(bI)<<3))) = Ch
	goto eE
ez:
	if !guarded && uint64(hl+1800)|(m.MemSize.Load()-uint64(hl+1800+16)) >= 1<<48 {
		panic(oob{})
	}
	aue = *(*int64)(unsafe.Add(a, uint64(hl+1800)+8))
	qe = aue + cG
	goto eA
eB:
	if !guarded && uint64(hm+1800)|(m.MemSize.Load()-uint64(hm+1800+16)) >= 1<<48 {
		panic(oob{})
	}
	auh = *(*int64)(unsafe.Add(a, uint64(hm+1800)+8))
	qg = auh + qf
	goto eC
eu:
	vZ = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(vZ+base.I64_extend_i32_u(T)<<3) >= m.MaxMem || !guarded && uint64(vZ+base.I64_extend_i32_u(T)<<3)|(m.MemSize.Load()-uint64(vZ+base.I64_extend_i32_u(T)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(vZ+base.I64_extend_i32_u(T)<<3))) = abS
	goto ev
ew:
	v0 = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(v0+base.I64_extend_i32_u(cC)<<3) >= m.MaxMem || !guarded && uint64(v0+base.I64_extend_i32_u(cC)<<3)|(m.MemSize.Load()-uint64(v0+base.I64_extend_i32_u(cC)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(v0+base.I64_extend_i32_u(cC)<<3))) = Ci
	goto ex
en:
	if guarded && uint64(e+base.I64_extend_i32_u(cC)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(cC)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(cC)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	auk = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(cC)<<3)))
	Cj = auk
	goto eo
ag:
	v3 = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	if guarded && uint64(v3) >= m.MaxMem || !guarded && uint64(v3)|(m.MemSize.Load()-uint64(v3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(v3))) = -1
	if bI != 31 {
		goto Az
	}
AA:
	if !guarded && m.MemSize.Load() < uint64(_consts[38]) {
		panic(oob{})
	}
	Sx = *(*int32)(unsafe.Add(a, _consts[39]))
	zq = Sx
	zr = Sx & -65536
	goto aZ
ep:
	Sr = 16
	goto eq
es:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+147)) >= 1<<48 {
		panic(oob{})
	}
	aku = int32(*(*uint8)(unsafe.Add(a, uint64(b)+146)))
	sP = aku
	goto ag
bL:
	akt = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, _consts[47])), uint32(akt))
	sP = zp
	goto ag
AB:
	auq = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(cN))), base.Ui64(v1), base.Ui64(qj)))
	zp = 0
	goto bL
er:
	if !guarded && uint64(dp)|(m.MemSize.Load()-uint64(dp+int64(_consts[36]))) >= 1<<48 {
		panic(oob{})
	}
	Ck = *(*int64)(unsafe.Add(a, uint64(dp)+uint64(_consts[37])))
	qk = dp + int64(uint64(c5)>>8)&262128
	cM = qk + 263944
	if guarded && uint64(qk) >= m.MaxMem || !guarded && uint64(qk)|(m.MemSize.Load()-uint64(qk+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	abT = *(*int64)(unsafe.Add(a, uint64(qk)+uint64(_consts[33])))
	Cl = int64(uint64(c5) >> 12)
	if abT == Cl {
		goto AC
	}
	if Cl|int64(-9223372036854775807-1) == abT {
		goto AD
	}
	m.StepsLeft = d - 1
	Fn16485(m, b+144, dp, c5, 1)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+154)) >= 1<<48 {
		panic(oob{})
	}
	Ss = int32(*(*uint16)(unsafe.Add(a, uint64(b)+152)))
	if Ss != 0 {
		Sw = Ss
		goto et
	}
	if !guarded && uint64(cM)|(m.MemSize.Load()-uint64(cM+16)) >= 1<<48 {
		panic(oob{})
	}
	auo = *(*int64)(unsafe.Add(a, uint64(cM)+8))
	abU = auo + c5
	aup = *(*int64)(unsafe.Add(a, uint64(cM)))
	if 0 <= aup {
		cN = abU
		goto aU
	}
	v2 = abU
AE:
	m.StepsLeft = d - 1
	akq = Fn16494(m, dp, v2, 16)
	a = m.M
	d = m.StepsLeft
	if akq&1 != 0 {
		cN = v2
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint64(cM))) = Cl
	cN = v2
aU:
	dr++
	if dr&16383 == 0 {
		base.SpinRelax()
	}
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	St = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[48]) {
		panic(oob{})
	}
	Su = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[47])), base.Ui32(St), base.Ui32(int32(1))))
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+145)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+144)) = uint8(base.B2i32(Su != St))
	if Su != 0 {
		goto aU
	}
	if guarded && uint64(cN) >= m.MaxMem || !guarded && uint64(cN)|(m.MemSize.Load()-uint64(cN+8)) >= 1<<48 {
		panic(oob{})
	}
	abV = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(cN))), base.Ui64(qj), base.Ui64(v1)))
	akr = base.B2i32(abV != qj)
	*(*uint8)(unsafe.Add(a, uint64(b)+112)) = uint8(akr)
	if abV != qj {
		zp = 0
		goto bL
	}
	if !guarded && uint64(cN)|(m.MemSize.Load()-uint64(cN+16)) >= 1<<48 {
		panic(oob{})
	}
	abW = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(cN)+8)), base.Ui64(Ck), base.Ui64(Cj)))
	aks = base.B2i32(abW != Ck)
	*(*uint8)(unsafe.Add(a, uint64(b)+144)) = uint8(aks)
	if abW != Ck {
		goto AB
	}
	zp = 1
	goto bL
AC:
	if !guarded && uint64(cM)|(m.MemSize.Load()-uint64(cM+16)) >= 1<<48 {
		panic(oob{})
	}
	aum = *(*int64)(unsafe.Add(a, uint64(cM)+8))
	cN = aum + c5
	goto aU
AD:
	if !guarded && uint64(cM)|(m.MemSize.Load()-uint64(cM+16)) >= 1<<48 {
		panic(oob{})
	}
	aun = *(*int64)(unsafe.Add(a, uint64(cM)+8))
	v2 = aun + c5
	goto AE
Az:
	v4 = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(v4+base.I64_extend_i32_u(bI)<<3) >= m.MaxMem || !guarded && uint64(v4+base.I64_extend_i32_u(bI)<<3)|(m.MemSize.Load()-uint64(v4+base.I64_extend_i32_u(bI)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(v4+base.I64_extend_i32_u(bI)<<3))) = base.I64_extend_i32_u(sP^-1) & 1
	goto AA
el:
	*(*uint8)(unsafe.Add(a, uint64(b)+90)) = uint8(c)
	aS = Sy
	goto e
AF:
	*(*uint8)(unsafe.Add(a, uint64(b)+90)) = uint8(c)
	aS = SB
	goto e
AG:
	*(*uint8)(unsafe.Add(a, uint64(b)+90)) = uint8(c)
	aS = SA
	goto e
AH:
	*(*uint8)(unsafe.Add(a, uint64(b)+90)) = uint8(c)
	aS = Sz
	goto e
ei:
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	Cs = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	qp = Cs + int64(uint64(ad)>>8)&262128
	cR = qp + 263944
	if guarded && uint64(qp) >= m.MaxMem || !guarded && uint64(qp)|(m.MemSize.Load()-uint64(qp+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	ab3 = *(*int64)(unsafe.Add(a, uint64(qp)+uint64(_consts[33])))
	Ct = int64(uint64(ad) >> 12)
	if ab3 == Ct {
		goto AI
	}
	if Ct|int64(-9223372036854775807-1) == ab3 {
		goto AJ
	}
	m.StepsLeft = d - 1
	Fn16485(m, b+144, Cs, ad, 1)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+154)) >= 1<<48 {
		panic(oob{})
	}
	SB = int32(*(*uint16)(unsafe.Add(a, uint64(b)+152)))
	if SB != 0 {
		goto AF
	}
	if !guarded && uint64(cR)|(m.MemSize.Load()-uint64(cR+16)) >= 1<<48 {
		panic(oob{})
	}
	auF = *(*int64)(unsafe.Add(a, uint64(cR)+8))
	ab4 = auF + ad
	auG = *(*int64)(unsafe.Add(a, uint64(cR)))
	if 0 <= auG {
		hn = ab4
		goto bM
	}
	wb = ab4
AK:
	m.StepsLeft = d - 1
	akz = Fn16494(m, Cs, wb, 8)
	a = m.M
	d = m.StepsLeft
	if akz&1 != 0 {
		hn = wb
		goto bM
	}
	*(*int64)(unsafe.Add(a, uint64(cR))) = Ct
	hn = wb
bM:
	if guarded && uint64(hn) >= m.MaxMem || !guarded && uint64(hn)|(m.MemSize.Load()-uint64(hn+8)) >= 1<<48 {
		panic(oob{})
	}
	atomic.StoreUint64((*uint64)(unsafe.Add(a, uint64(hn))), uint64(ql))
	goto aY
eh:
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	Cq = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	qo = Cq + int64(uint64(ad)>>8)&262128
	cQ = qo + 263944
	if guarded && uint64(qo) >= m.MaxMem || !guarded && uint64(qo)|(m.MemSize.Load()-uint64(qo+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	ab1 = *(*int64)(unsafe.Add(a, uint64(qo)+uint64(_consts[33])))
	Cr = int64(uint64(ad) >> 12)
	if ab1 == Cr {
		goto AL
	}
	if Cr|int64(-9223372036854775807-1) == ab1 {
		goto AM
	}
	m.StepsLeft = d - 1
	Fn16485(m, b+144, Cq, ad, 1)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+154)) >= 1<<48 {
		panic(oob{})
	}
	SA = int32(*(*uint16)(unsafe.Add(a, uint64(b)+152)))
	if SA != 0 {
		goto AG
	}
	if !guarded && uint64(cQ)|(m.MemSize.Load()-uint64(cQ+16)) >= 1<<48 {
		panic(oob{})
	}
	auB = *(*int64)(unsafe.Add(a, uint64(cQ)+8))
	ab2 = auB + ad
	auC = *(*int64)(unsafe.Add(a, uint64(cQ)))
	if 0 <= auC {
		wa = ab2
		goto bN
	}
	v9 = ab2
AN:
	m.StepsLeft = d - 1
	aky = Fn16494(m, Cq, v9, 4)
	a = m.M
	d = m.StepsLeft
	if aky&1 != 0 {
		wa = v9
		goto bN
	}
	*(*int64)(unsafe.Add(a, uint64(cQ))) = Cr
	wa = v9
bN:
	base.AtomicStore64_32_m64(m, wa, int64(0), ql)
	goto aY
eg:
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	Co = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	qn = Co + int64(uint64(ad)>>8)&262128
	cP = qn + 263944
	if guarded && uint64(qn) >= m.MaxMem || !guarded && uint64(qn)|(m.MemSize.Load()-uint64(qn+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	abZ = *(*int64)(unsafe.Add(a, uint64(qn)+uint64(_consts[33])))
	Cp = int64(uint64(ad) >> 12)
	if abZ == Cp {
		goto AO
	}
	if Cp|int64(-9223372036854775807-1) == abZ {
		goto AP
	}
	m.StepsLeft = d - 1
	Fn16485(m, b+144, Co, ad, 1)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+154)) >= 1<<48 {
		panic(oob{})
	}
	Sz = int32(*(*uint16)(unsafe.Add(a, uint64(b)+152)))
	if Sz != 0 {
		goto AH
	}
	if !guarded && uint64(cP)|(m.MemSize.Load()-uint64(cP+16)) >= 1<<48 {
		panic(oob{})
	}
	aux = *(*int64)(unsafe.Add(a, uint64(cP)+8))
	ab0 = aux + ad
	auy = *(*int64)(unsafe.Add(a, uint64(cP)))
	if 0 <= auy {
		v8 = ab0
		goto bO
	}
	v7 = ab0
AQ:
	m.StepsLeft = d - 1
	akx = Fn16494(m, Co, v7, 2)
	a = m.M
	d = m.StepsLeft
	if akx&1 != 0 {
		v8 = v7
		goto bO
	}
	*(*int64)(unsafe.Add(a, uint64(cP))) = Cp
	v8 = v7
bO:
	base.AtomicStore64_16_m64(m, v8, int64(0), ql)
	goto aY
ej:
	if !guarded && uint64(cO)|(m.MemSize.Load()-uint64(cO+16)) >= 1<<48 {
		panic(oob{})
	}
	aur = *(*int64)(unsafe.Add(a, uint64(cO)+8))
	v6 = aur + ad
	goto aX
ek:
	if !guarded && uint64(cO)|(m.MemSize.Load()-uint64(cO+16)) >= 1<<48 {
		panic(oob{})
	}
	aus = *(*int64)(unsafe.Add(a, uint64(cO)+8))
	v5 = aus + ad
	goto em
AO:
	if !guarded && uint64(cP)|(m.MemSize.Load()-uint64(cP+16)) >= 1<<48 {
		panic(oob{})
	}
	auv = *(*int64)(unsafe.Add(a, uint64(cP)+8))
	v8 = auv + ad
	goto bO
AP:
	if !guarded && uint64(cP)|(m.MemSize.Load()-uint64(cP+16)) >= 1<<48 {
		panic(oob{})
	}
	auw = *(*int64)(unsafe.Add(a, uint64(cP)+8))
	v7 = auw + ad
	goto AQ
AL:
	if !guarded && uint64(cQ)|(m.MemSize.Load()-uint64(cQ+16)) >= 1<<48 {
		panic(oob{})
	}
	auz = *(*int64)(unsafe.Add(a, uint64(cQ)+8))
	wa = auz + ad
	goto bN
AM:
	if !guarded && uint64(cQ)|(m.MemSize.Load()-uint64(cQ+16)) >= 1<<48 {
		panic(oob{})
	}
	auA = *(*int64)(unsafe.Add(a, uint64(cQ)+8))
	v9 = auA + ad
	goto AN
AI:
	if !guarded && uint64(cR)|(m.MemSize.Load()-uint64(cR+16)) >= 1<<48 {
		panic(oob{})
	}
	auD = *(*int64)(unsafe.Add(a, uint64(cR)+8))
	hn = auD + ad
	goto bM
AJ:
	if !guarded && uint64(cR)|(m.MemSize.Load()-uint64(cR+16)) >= 1<<48 {
		panic(oob{})
	}
	auE = *(*int64)(unsafe.Add(a, uint64(cR)+8))
	wb = auE + ad
	goto AK
ef:
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+276)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e)+272)) = base.I32_wrap_i64(qq) & 134217887
	goto K
ee:
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+272)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e)+268)) = base.I32_wrap_i64(qq) & 130023424
	goto K
ed:
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+268)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e)+264)) = base.I32_wrap_i64(qq) & -268435456
	goto K
ec:
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+288)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+280)) = qq
	goto K
aV:
	if !guarded && m.MemSize.Load() < uint64(_consts[30]) {
		panic(oob{})
	}
	akO = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+225)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+224)) = uint8(akO)
	akP = int32(*(*uint8)(unsafe.Add(a, uint64(b)+224)))
	l = akP
	goto a
di:
	SO = 0
	ach = int64(uint64(ah) >> 12)
	bA = t + int64(uint64(ah)>>6)&16320 + 592144
	if guarded && uint64(bA) >= m.MaxMem || !guarded && uint64(bA)|(m.MemSize.Load()-uint64(bA+8)) >= 1<<48 {
		panic(oob{})
	}
	auS = *(*int64)(unsafe.Add(a, uint64(bA)))
	if ach != auS {
		sQ = SO
		goto dj
	}
	if !guarded && uint64(bA)|(m.MemSize.Load()-uint64(bA+24)) >= 1<<48 {
		panic(oob{})
	}
	auT = *(*int64)(unsafe.Add(a, uint64(bA)+16))
	if auT == 0 {
		sQ = SO
		goto dj
	}
	auU = *(*int64)(unsafe.Add(a, uint64(t)+128))
	aci = auU + 1
	*(*int64)(unsafe.Add(a, uint64(bA)+16)) = aci
	*(*int64)(unsafe.Add(a, uint64(t)+128)) = aci
	sQ = 1
dj:
	if !guarded && uint64(bA)|(m.MemSize.Load()-uint64(bA+40)) >= 1<<48 {
		panic(oob{})
	}
	auV = *(*int64)(unsafe.Add(a, uint64(bA)+32))
	if auV != ach {
		zs = sQ
		goto dk
	}
	if !guarded && uint64(bA)|(m.MemSize.Load()-uint64(bA+56)) >= 1<<48 {
		panic(oob{})
	}
	auW = *(*int64)(unsafe.Add(a, uint64(bA)+48))
	if auW == 0 {
		zs = sQ
		goto dk
	}
	auX = *(*int64)(unsafe.Add(a, uint64(t)+128))
	acj = auX + 1
	*(*int64)(unsafe.Add(a, uint64(bA)+48)) = acj
	*(*int64)(unsafe.Add(a, uint64(t)+128)) = acj
	zs = 1
dk:
	S = b + 144
	auY = m.G0
	hw = auY - 16
	m.G0 = hw
	wk = int64(uint64(ah) >> 12)
	ack = t + int64(uint64(ah)>>6)&16320
	fw = ack + 592144
	if guarded && uint64(fw) >= m.MaxMem || !guarded && uint64(fw)|(m.MemSize.Load()-uint64(fw+8)) >= 1<<48 {
		panic(oob{})
	}
	auZ = *(*int64)(unsafe.Add(a, uint64(fw)))
	if wk != auZ {
		goto AR
	}
	qz = fw
AS:
	akJ = 1
	if guarded && uint64(S) >= m.MaxMem || !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+9)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(S)+8)) = uint8(akJ)
	if guarded && uint64(qz) >= m.MaxMem || !guarded && uint64(qz)|(m.MemSize.Load()-uint64(qz+16)) >= 1<<48 {
		panic(oob{})
	}
	au1 = *(*int64)(unsafe.Add(a, uint64(qz)+8))
	*(*int64)(unsafe.Add(a, uint64(S))) = au1 + ah&-4096
V:
	m.G0 = hw + 16
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+153)) >= 1<<48 {
		panic(oob{})
	}
	akM = int32(*(*uint8)(unsafe.Add(a, uint64(b)+152)))
	if akM == 0 {
		goto bP
	}
	Cu = *(*int64)(unsafe.Add(a, uint64(b)+144))
	cT = t + int64(uint64(Cu)>>5)&65408
	am = cT + 608528
	if guarded && uint64(cT) >= m.MaxMem || !guarded && uint64(cT)|(m.MemSize.Load()-uint64(cT+int64(_consts[49]))) >= 1<<48 {
		panic(oob{})
	}
	au4 = *(*int64)(unsafe.Add(a, uint64(cT)+uint64(_consts[50])))
	fx = Cu&-4096 | 1
	if au4&-4083 == fx {
		cU = am
		goto I
	}
	if !guarded && uint64(am)|(m.MemSize.Load()-uint64(am+24)) >= 1<<48 {
		panic(oob{})
	}
	au5 = *(*int64)(unsafe.Add(a, uint64(am)+16))
	if fx == au5&-4083 {
		goto AT
	}
	if !guarded && uint64(am)|(m.MemSize.Load()-uint64(am+40)) >= 1<<48 {
		panic(oob{})
	}
	au6 = *(*int64)(unsafe.Add(a, uint64(am)+32))
	if fx == au6&-4083 {
		goto AU
	}
	if !guarded && uint64(am)|(m.MemSize.Load()-uint64(am+56)) >= 1<<48 {
		panic(oob{})
	}
	au7 = *(*int64)(unsafe.Add(a, uint64(am)+48))
	if fx == au7&-4083 {
		goto AV
	}
	if !guarded && uint64(am)|(m.MemSize.Load()-uint64(am+72)) >= 1<<48 {
		panic(oob{})
	}
	au8 = *(*int64)(unsafe.Add(a, uint64(am)+64))
	if fx == au8&-4083 {
		goto AW
	}
	if !guarded && uint64(am)|(m.MemSize.Load()-uint64(am+88)) >= 1<<48 {
		panic(oob{})
	}
	au9 = *(*int64)(unsafe.Add(a, uint64(am)+80))
	if fx == au9&-4083 {
		goto AX
	}
	if !guarded && uint64(am)|(m.MemSize.Load()-uint64(am+104)) >= 1<<48 {
		panic(oob{})
	}
	ava = *(*int64)(unsafe.Add(a, uint64(am)+96))
	if fx == ava&-4083 {
		goto AY
	}
	if !guarded && uint64(am)|(m.MemSize.Load()-uint64(am+120)) >= 1<<48 {
		panic(oob{})
	}
	avb = *(*int64)(unsafe.Add(a, uint64(am)+112))
	if avb&-4083 != fx {
		goto bP
	}
	cU = cT + 608640
I:
	if guarded && uint64(cU) >= m.MaxMem || !guarded && uint64(cU)|(m.MemSize.Load()-uint64(cU+16)) >= 1<<48 {
		panic(oob{})
	}
	avc = *(*int64)(unsafe.Add(a, uint64(cU)+8))
	if avc == 0 {
		goto bP
	}
	if guarded {
		if uint64(t)+uint64(_consts[51]) >= m.MaxMem {
			panic(oob{})
		}
	}
	Cv = 0
AZ:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	i9 = Cv + t
	wm = i9 + 592160
	if !guarded && uint64(wm)|(m.MemSize.Load()-uint64(wm+8)) >= 1<<48 {
		panic(oob{})
	}
	avd = *(*int64)(unsafe.Add(a, uint64(wm)))
	if avd == 0 {
		goto bQ
	}
	if guarded && uint64(i9+592144) >= m.MaxMem || !guarded && uint64(i9+592144)|(m.MemSize.Load()-uint64(i9+592144+8)) >= 1<<48 {
		panic(oob{})
	}
	acr = *(*int64)(unsafe.Add(a, uint64(i9+592144)))
	if acr == -1 {
		goto bQ
	}
	ave = *(*int64)(unsafe.Add(a, uint64(i9+592152)))
	if ave+acr<<12 != Cu {
		goto bQ
	}
	avf = *(*int64)(unsafe.Add(a, uint64(t)+128))
	acs = avf + 1
	*(*int64)(unsafe.Add(a, uint64(wm))) = acs
	*(*int64)(unsafe.Add(a, uint64(t)+128)) = acs
bQ:
	act = Cv + 32
	if act != 16384 {
		Cv = act
		goto AZ
	}
A0:
	sS = *(*int32)(unsafe.Add(a, uint64(t)+uint64(_consts[52])))
	if sS == 0 {
		goto dl
	}
	if 257 <= uint32(sS) {
		goto A1
	}
	Cx = t + 9252736
	acw = base.I64_extend_i32_u(sS)
	acx = 0
	if sS != 1 {
		goto A2
	}
	qA = acx
A3:
	if acw&1 == 0 {
		goto dm
	}
	if guarded && uint64(t+9252222+qA<<1) >= m.MaxMem || !guarded && uint64(t+9252222+qA<<1)|(m.MemSize.Load()-uint64(t+9252222+qA<<1+2)) >= 1<<48 {
		panic(oob{})
	}
	acB = int64(*(*uint16)(unsafe.Add(a, uint64(t+9252222+qA<<1))))
	hB = Cx + acB<<5
	if acB == 0 {
		goto A4
	}
	CB = -1
A5:
	if guarded && uint64(hB) >= m.MaxMem || !guarded && uint64(hB)|(m.MemSize.Load()-uint64(hB+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(hB))) = CB
	if !guarded && uint64(hB)|(m.MemSize.Load()-uint64(hB+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(hB)+16)) = CB
dm:
	bs = 0
	*(*int64)(unsafe.Add(a, uint64(t)+uint64(_consts[53]))) = bs
	*(*int64)(unsafe.Add(a, uint64(t)+uint64(_consts[54]))) = bs
	*(*int64)(unsafe.Add(a, uint64(t)+uint64(_consts[55]))) = bs
	*(*int64)(unsafe.Add(a, uint64(t)+uint64(_consts[56]))) = bs
	*(*int64)(unsafe.Add(a, uint64(t)+uint64(_consts[57]))) = bs
	*(*int64)(unsafe.Add(a, uint64(t)+uint64(_consts[58]))) = bs
	*(*int64)(unsafe.Add(a, uint64(t)+uint64(_consts[59]))) = bs
	*(*int64)(unsafe.Add(a, uint64(t)+uint64(_consts[60]))) = bs
	*(*int64)(unsafe.Add(a, uint64(t)+uint64(_consts[61]))) = bs
	*(*int64)(unsafe.Add(a, uint64(t)+uint64(_consts[62]))) = bs
	*(*int64)(unsafe.Add(a, uint64(t)+uint64(_consts[63]))) = bs
	*(*int64)(unsafe.Add(a, uint64(t)+uint64(_consts[64]))) = bs
	*(*int64)(unsafe.Add(a, uint64(t)+uint64(_consts[65]))) = bs
	*(*int64)(unsafe.Add(a, uint64(t)+uint64(_consts[66]))) = bs
	*(*int64)(unsafe.Add(a, uint64(t)+uint64(_consts[67]))) = bs
	*(*int32)(unsafe.Add(a, uint64(t)+uint64(_consts[52]))) = 0
	*(*int64)(unsafe.Add(a, uint64(t)+uint64(_consts[68]))) = bs
dl:
	akN = *(*int32)(unsafe.Add(a, uint64(t)+124))
	*(*int32)(unsafe.Add(a, uint64(t)+124)) = akN | 1
	goto aV
dn:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(SN)
	hC = b
	goto J
d9:
	auJ = m.G0
	ab6 = 16
	ho = auJ - ab6
	m.G0 = ho
	bT = ah & -64
	i7 = *(*int64)(unsafe.Add(a, uint64(l1+ab6)))
	dq = int64(uint64(ah) >> 12)
	aQ = dq & 16383
	if guarded && uint64(i7+aQ<<4) >= m.MaxMem || !guarded && uint64(i7+aQ<<4)|(m.MemSize.Load()-uint64(i7+aQ<<4+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	ab7 = *(*int64)(unsafe.Add(a, uint64(i7+aQ<<4)+uint64(_consts[33])))
	if ab7&9223372036854775807 != dq {
		goto A6
	}
	ab8 = ab7
	i8 = i7
A7:
	if ab8 == dq {
		goto A8
	}
	m.StepsLeft = d - 1
	SF = Fn16486(m, i8, bT, 0)
	a = m.M
	d = m.StepsLeft
	if SF&65535 != 0 {
		cE = SF
		goto r
	}
A9:
	qs = bT | 8
	ab9 = *(*int64)(unsafe.Add(a, uint64(l1+16)))
	hp = ab9 + aQ<<4
	if guarded && uint64(hp) >= m.MaxMem || !guarded && uint64(hp)|(m.MemSize.Load()-uint64(hp+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	auL = *(*int64)(unsafe.Add(a, uint64(hp)+uint64(_consts[33])))
	if dq != auL {
		goto Ba
	}
	if !guarded && uint64(hp+263944)|(m.MemSize.Load()-uint64(hp+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	wd = *(*int64)(unsafe.Add(a, uint64(hp+263944)+8))
	if guarded && uint64(wd+qs) >= m.MaxMem || !guarded && uint64(wd+qs)|(m.MemSize.Load()-uint64(wd+qs+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(wd+qs))) = 0
Bb:
	aca = 16
	qt = bT | aca
	acb = *(*int64)(unsafe.Add(a, uint64(l1+aca)))
	hq = acb + aQ<<4
	if guarded && uint64(hq) >= m.MaxMem || !guarded && uint64(hq)|(m.MemSize.Load()-uint64(hq+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	auM = *(*int64)(unsafe.Add(a, uint64(hq)+uint64(_consts[33])))
	if dq != auM {
		goto Bc
	}
	if !guarded && uint64(hq+263944)|(m.MemSize.Load()-uint64(hq+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	we = *(*int64)(unsafe.Add(a, uint64(hq+263944)+8))
	if guarded && uint64(we+qt) >= m.MaxMem || !guarded && uint64(we+qt)|(m.MemSize.Load()-uint64(we+qt+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(we+qt))) = 0
Bd:
	qu = bT | 24
	acc = *(*int64)(unsafe.Add(a, uint64(l1+16)))
	hr = acc + aQ<<4
	if guarded && uint64(hr) >= m.MaxMem || !guarded && uint64(hr)|(m.MemSize.Load()-uint64(hr+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	auN = *(*int64)(unsafe.Add(a, uint64(hr)+uint64(_consts[33])))
	if dq != auN {
		goto Be
	}
	if !guarded && uint64(hr+263944)|(m.MemSize.Load()-uint64(hr+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	wf = *(*int64)(unsafe.Add(a, uint64(hr+263944)+8))
	if guarded && uint64(wf+qu) >= m.MaxMem || !guarded && uint64(wf+qu)|(m.MemSize.Load()-uint64(wf+qu+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(wf+qu))) = 0
Bf:
	qv = bT | 32
	acd = *(*int64)(unsafe.Add(a, uint64(l1+16)))
	hs = acd + aQ<<4
	if guarded && uint64(hs) >= m.MaxMem || !guarded && uint64(hs)|(m.MemSize.Load()-uint64(hs+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	auO = *(*int64)(unsafe.Add(a, uint64(hs)+uint64(_consts[33])))
	if dq != auO {
		goto Bg
	}
	if !guarded && uint64(hs+263944)|(m.MemSize.Load()-uint64(hs+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	wg = *(*int64)(unsafe.Add(a, uint64(hs+263944)+8))
	if guarded && uint64(wg+qv) >= m.MaxMem || !guarded && uint64(wg+qv)|(m.MemSize.Load()-uint64(wg+qv+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(wg+qv))) = 0
Bh:
	qw = bT | 40
	ace = *(*int64)(unsafe.Add(a, uint64(l1+16)))
	ht = ace + aQ<<4
	if guarded && uint64(ht) >= m.MaxMem || !guarded && uint64(ht)|(m.MemSize.Load()-uint64(ht+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	auP = *(*int64)(unsafe.Add(a, uint64(ht)+uint64(_consts[33])))
	if dq != auP {
		goto Bi
	}
	if !guarded && uint64(ht+263944)|(m.MemSize.Load()-uint64(ht+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	wh = *(*int64)(unsafe.Add(a, uint64(ht+263944)+8))
	if guarded && uint64(wh+qw) >= m.MaxMem || !guarded && uint64(wh+qw)|(m.MemSize.Load()-uint64(wh+qw+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(wh+qw))) = 0
Bj:
	qx = bT | 48
	acf = *(*int64)(unsafe.Add(a, uint64(l1+16)))
	hu = acf + aQ<<4
	if guarded && uint64(hu) >= m.MaxMem || !guarded && uint64(hu)|(m.MemSize.Load()-uint64(hu+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	auQ = *(*int64)(unsafe.Add(a, uint64(hu)+uint64(_consts[33])))
	if dq != auQ {
		goto Bk
	}
	if !guarded && uint64(hu+263944)|(m.MemSize.Load()-uint64(hu+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	wi = *(*int64)(unsafe.Add(a, uint64(hu+263944)+8))
	if guarded && uint64(wi+qx) >= m.MaxMem || !guarded && uint64(wi+qx)|(m.MemSize.Load()-uint64(wi+qx+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(wi+qx))) = 0
Bl:
	qy = bT | 56
	acg = *(*int64)(unsafe.Add(a, uint64(l1+16)))
	hv = acg + aQ<<4
	if guarded && uint64(hv) >= m.MaxMem || !guarded && uint64(hv)|(m.MemSize.Load()-uint64(hv+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	auR = *(*int64)(unsafe.Add(a, uint64(hv)+uint64(_consts[33])))
	if dq != auR {
		goto Bm
	}
	if !guarded && uint64(hv+263944)|(m.MemSize.Load()-uint64(hv+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	wj = *(*int64)(unsafe.Add(a, uint64(hv+263944)+8))
	if guarded && uint64(wj+qy) >= m.MaxMem || !guarded && uint64(wj+qy)|(m.MemSize.Load()-uint64(wj+qy+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(wj+qy))) = 0
Bn:
	cE = 0
r:
	m.G0 = ho + 16
	if cE&65535 == 0 {
		goto aV
	}
	SN = cE
	goto dn
eb:
	if guarded && uint64(t+int64(uint64(ah)>>8)&262128) >= m.MaxMem || !guarded && uint64(t+int64(uint64(ah)>>8)&262128)|(m.MemSize.Load()-uint64(t+int64(uint64(ah)>>8)&262128+1808)) >= 1<<48 {
		panic(oob{})
	}
	auI = *(*int64)(unsafe.Add(a, uint64(t+int64(uint64(ah)>>8)&262128)+1800))
	if auI == int64(uint64(ah)>>12) {
		goto aV
	}
	m.StepsLeft = d - 1
	Fn16485(m, b+144, t, ah, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+154)) >= 1<<48 {
		panic(oob{})
	}
	SD = int32(*(*uint16)(unsafe.Add(a, uint64(b)+152)))
	if SD != 0 {
		SN = SD
		goto dn
	}
	goto aV
ea:
	if !guarded && m.MemSize.Load() < uint64(_consts[69]) {
		panic(oob{})
	}
	ab5 = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, _consts[70])), base.Ui64(int64(1))))
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+int64(_consts[71]))) >= 1<<48 {
		panic(oob{})
	}
	auH = *(*int64)(unsafe.Add(a, uint64(t)+uint64(_consts[36])))
	if ab5 != auH {
		goto di
	}
	*(*int64)(unsafe.Add(a, uint64(t)+uint64(_consts[36]))) = ab5 + 1
	goto di
A6:
	m.StepsLeft = d - 1
	Fn16485(m, ho, i7, bT, 1)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(ho) >= m.MaxMem || !guarded && uint64(ho)|(m.MemSize.Load()-uint64(ho+10)) >= 1<<48 {
		panic(oob{})
	}
	SE = int32(*(*uint16)(unsafe.Add(a, uint64(ho)+8)))
	if SE != 0 {
		cE = SE
		goto r
	}
	qr = *(*int64)(unsafe.Add(a, uint64(l1+16)))
	if guarded && uint64(qr+aQ<<4) >= m.MaxMem || !guarded && uint64(qr+aQ<<4)|(m.MemSize.Load()-uint64(qr+aQ<<4+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	auK = *(*int64)(unsafe.Add(a, uint64(qr+aQ<<4)+uint64(_consts[33])))
	ab8 = auK
	i8 = qr
	goto A7
A8:
	if guarded && uint64(i8+aQ<<4+263952) >= m.MaxMem || !guarded && uint64(i8+aQ<<4+263952)|(m.MemSize.Load()-uint64(i8+aQ<<4+263952+8)) >= 1<<48 {
		panic(oob{})
	}
	wc = *(*int64)(unsafe.Add(a, uint64(i8+aQ<<4+263952)))
	if guarded && uint64(wc+bT) >= m.MaxMem || !guarded && uint64(wc+bT)|(m.MemSize.Load()-uint64(wc+bT+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(wc+bT))) = 0
	goto A9
Ba:
	m.StepsLeft = d - 1
	SG = Fn16486(m, ab9, qs, 0)
	a = m.M
	d = m.StepsLeft
	if SG&65535 == 0 {
		goto Bb
	}
	cE = SG
	goto r
Bc:
	m.StepsLeft = d - 1
	SH = Fn16486(m, acb, qt, 0)
	a = m.M
	d = m.StepsLeft
	if SH&65535 != 0 {
		cE = SH
		goto r
	}
	goto Bd
Be:
	m.StepsLeft = d - 1
	SI = Fn16486(m, acc, qu, 0)
	a = m.M
	d = m.StepsLeft
	if SI&65535 != 0 {
		cE = SI
		goto r
	}
	goto Bf
Bg:
	m.StepsLeft = d - 1
	SJ = Fn16486(m, acd, qv, 0)
	a = m.M
	d = m.StepsLeft
	if SJ&65535 != 0 {
		cE = SJ
		goto r
	}
	goto Bh
Bi:
	m.StepsLeft = d - 1
	SK = Fn16486(m, ace, qw, 0)
	a = m.M
	d = m.StepsLeft
	if SK&65535 != 0 {
		cE = SK
		goto r
	}
	goto Bj
Bk:
	m.StepsLeft = d - 1
	SL = Fn16486(m, acf, qx, 0)
	a = m.M
	d = m.StepsLeft
	if SL&65535 != 0 {
		cE = SL
		goto r
	}
	goto Bl
Bm:
	m.StepsLeft = d - 1
	SM = Fn16486(m, acg, qy, 0)
	a = m.M
	d = m.StepsLeft
	if SM&65535 != 0 {
		cE = SM
		goto r
	}
	goto Bn
Bo:
	hx = t + wk&16383<<4
	if guarded && uint64(hx) >= m.MaxMem || !guarded && uint64(hx)|(m.MemSize.Load()-uint64(hx+1808)) >= 1<<48 {
		panic(oob{})
	}
	au2 = *(*int64)(unsafe.Add(a, uint64(hx)+1800))
	if wk != au2 {
		goto Bp
	}
	akL = 1
	if guarded && uint64(S) >= m.MaxMem || !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+9)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(S)+8)) = uint8(akL)
	if !guarded && uint64(hx+1800)|(m.MemSize.Load()-uint64(hx+1800+16)) >= 1<<48 {
		panic(oob{})
	}
	au3 = *(*int64)(unsafe.Add(a, uint64(hx+1800)+8))
	*(*int64)(unsafe.Add(a, uint64(S))) = au3 + ah&-4096
	goto V
AR:
	if !guarded && uint64(fw)|(m.MemSize.Load()-uint64(fw+40)) >= 1<<48 {
		panic(oob{})
	}
	au0 = *(*int64)(unsafe.Add(a, uint64(fw)+32))
	if au0 != wk {
		goto Bo
	}
	qz = ack + 592176
	goto AS
Bp:
	if 281474976710656 <= uint64(ah) {
		goto Bq
	}
	SP = 3
	if guarded && uint64(hw) >= m.MaxMem || !guarded && uint64(hw)|(m.MemSize.Load()-uint64(hw+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(hw)+15)) = uint8(SP)
	ef = *(*int64)(unsafe.Add(a, uint64(t)))
	wl = *(*int64)(unsafe.Add(a, uint64(t)+8))
	if guarded && uint64(ef+wl+int64(uint64(ah)>>39)<<3&4088) >= m.MaxMem || !guarded && uint64(ef+wl+int64(uint64(ah)>>39)<<3&4088)|(m.MemSize.Load()-uint64(ef+wl+int64(uint64(ah)>>39)<<3&4088+8)) >= 1<<48 {
		panic(oob{})
	}
	acm = *(*int64)(unsafe.Add(a, uint64(ef+wl+int64(uint64(ah)>>39)<<3&4088)))
	if base.I32_wrap_i64(acm&1) != 0 {
		goto Br
	}
Bs:
	acp = 0
	if guarded && uint64(S) >= m.MaxMem || !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(S))) = acp
	if !guarded && uint64(b+152)|(m.MemSize.Load()-uint64(b+152+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+152))) = acp
	goto V
Bq:
	acl = 0
	if guarded && uint64(S) >= m.MaxMem || !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(S))) = acl
	if !guarded && uint64(b+152)|(m.MemSize.Load()-uint64(b+152+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+152))) = acl
	goto V
Bt:
	acq = 0
	if guarded && uint64(S) >= m.MaxMem || !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(S))) = acq
	if !guarded && uint64(b+152)|(m.MemSize.Load()-uint64(b+152+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+152))) = acq
	goto V
Br:
	hy = acm
	sR = SP
Bu:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if hy&14 != 0 {
		goto Bv
	}
	if sR == 0 {
		goto Bt
	}
	h7 = (sR - 1) & 63
	*(*uint8)(unsafe.Add(a, uint64(hw)+15)) = uint8(h7)
	if guarded && uint64(ef+hy<<2&72057594037923840+int64(uint64(ah)>>(uint(base.I64_extend_i32_u(h7)*9+12)%64))<<3&4088) >= m.MaxMem || !guarded && uint64(ef+hy<<2&72057594037923840+int64(uint64(ah)>>(uint(base.I64_extend_i32_u(h7)*9+12)%64))<<3&4088)|(m.MemSize.Load()-uint64(ef+hy<<2&72057594037923840+int64(uint64(ah)>>(uint(base.I64_extend_i32_u(h7)*9+12)%64))<<3&4088+8)) >= 1<<48 {
		panic(oob{})
	}
	aco = *(*int64)(unsafe.Add(a, uint64(ef+hy<<2&72057594037923840+int64(uint64(ah)>>(uint(base.I64_extend_i32_u(h7)*9+12)%64))<<3&4088)))
	if base.I32_wrap_i64(aco&1) != 0 {
		hy = aco
		sR = h7
		goto Bu
	}
	goto Bs
Bv:
	if sR == 0 {
		akK = 1
		if guarded && uint64(S) >= m.MaxMem || !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+9)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint8)(unsafe.Add(a, uint64(S)+8)) = uint8(akK)
		*(*int64)(unsafe.Add(a, uint64(S))) = hy<<2&72057594037923840 + ef
		goto V
	}
	acn = 0
	if guarded && uint64(S) >= m.MaxMem || !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(S))) = acn
	if !guarded && uint64(b+152)|(m.MemSize.Load()-uint64(b+152+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+152))) = acn
	goto V
bP:
	if zs == 0 {
		goto dl
	}
	goto A0
AT:
	cU = cT + 608544
	goto I
AU:
	cU = cT + 608560
	goto I
AV:
	cU = cT + 608576
	goto I
AW:
	cU = am - -64
	goto I
AX:
	cU = cT + 608608
	goto I
AY:
	cU = cT + 608624
	goto I
A1:
	acu = -5
	*(*int64)(unsafe.Add(a, uint64(t)+uint64(_consts[72]))) = acu
	*(*int64)(unsafe.Add(a, uint64(t)+uint64(_consts[73]))) = acu
	if guarded {
		if uint64(t)+uint64(_consts[74]) >= m.MaxMem {
			panic(oob{})
		}
	}
	Cw = -32736
Bw:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aV = Cw + t
	ja = -1
	if !guarded && uint64(aV+9285504)|(m.MemSize.Load()-uint64(aV+9285504+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aV+9285504))) = ja
	if !guarded && uint64(aV+9285520)|(m.MemSize.Load()-uint64(aV+9285520+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aV+9285520))) = ja
	if !guarded && uint64(aV+9285536)|(m.MemSize.Load()-uint64(aV+9285536+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aV+9285536))) = ja
	if !guarded && uint64(aV+9285552)|(m.MemSize.Load()-uint64(aV+9285552+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aV+9285552))) = ja
	if !guarded && uint64(aV+9285568)|(m.MemSize.Load()-uint64(aV+9285568+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aV+9285568))) = ja
	if !guarded && uint64(aV+9285584)|(m.MemSize.Load()-uint64(aV+9285584+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aV+9285584))) = ja
	acv = Cw + 96
	if acv != 0 {
		Cw = acv
		goto Bw
	}
	goto dm
A2:
	if guarded {
		if uint64(t+9252224)+uint64(_consts[75]) >= m.MaxMem {
			panic(oob{})
		}
	}
	eg = t + 9252224
	acy = acx
Bx:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(eg-2)|(m.MemSize.Load()-uint64(eg-2+2)) >= 1<<48 {
		panic(oob{})
	}
	acz = int64(*(*uint16)(unsafe.Add(a, uint64(eg-2))))
	hz = Cx + acz<<5
	if acz == 0 {
		goto By
	}
	Cy = -1
Bz:
	if guarded && uint64(hz) >= m.MaxMem || !guarded && uint64(hz)|(m.MemSize.Load()-uint64(hz+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(hz))) = Cy
	if !guarded && uint64(hz)|(m.MemSize.Load()-uint64(hz+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(hz)+16)) = Cy
	if guarded && uint64(eg) >= m.MaxMem || !guarded && uint64(eg)|(m.MemSize.Load()-uint64(eg+2)) >= 1<<48 {
		panic(oob{})
	}
	acA = int64(*(*uint16)(unsafe.Add(a, uint64(eg))))
	hA = Cx + acA<<5
	if acA == 0 {
		goto BA
	}
	Cz = -1
BB:
	if guarded && uint64(hA) >= m.MaxMem || !guarded && uint64(hA)|(m.MemSize.Load()-uint64(hA+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(hA))) = Cz
	if !guarded && uint64(hA)|(m.MemSize.Load()-uint64(hA+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(hA)+16)) = Cz
	CA = acy + 2
	if acw&4294967294 != CA {
		eg = eg + 4
		acy = CA
		goto Bx
	}
	qA = CA
	goto A3
By:
	Cy = -5
	goto Bz
BA:
	Cz = -5
	goto BB
A4:
	CB = -5
	goto A5
d8:
	l = 0
	goto a
d6:
	acD = CC
	goto d7
dY:
	if guarded && uint64(e+base.I64_extend_i32_u(kj)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(kj)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(kj)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	avi = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(kj)<<3)))
	CE = avi
	goto dZ
d0:
	CF = CE
	goto d1
d2:
	if c < 0 {
		goto BC
	}
	acF = CD & 4294967295
BD:
	ST = 0
	if ST <= c {
		goto BE
	}
	SU = ST
BF:
	CG = acF<<(uint(base.I64_extend_i32_u(SU-wH))%64) | int64(uint64(CF)>>(uint(base.I64_extend_i32_u(SS))%64))
	goto d3
BC:
	acF = CD
	goto BD
BE:
	SU = 32
	goto BF
d4:
	acI = CG
	goto d5
dK:
	SX = 64
	goto dL
dM:
	CH = 0
	if guarded && uint64(bB) >= m.MaxMem || !guarded && uint64(bB)|(m.MemSize.Load()-uint64(bB+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bB))) = CH
	if !guarded && uint64(b+160)|(m.MemSize.Load()-uint64(b+160+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+160))) = CH
	*(*int64)(unsafe.Add(a, uint64(b+152))) = CH
	goto bX
dN:
	CI = 0
	if guarded && uint64(bB) >= m.MaxMem || !guarded && uint64(bB)|(m.MemSize.Load()-uint64(bB+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bB))) = CI
	if !guarded && uint64(b+160)|(m.MemSize.Load()-uint64(b+160+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+160))) = CI
	*(*int64)(unsafe.Add(a, uint64(b+152))) = CI
	goto bX
dO:
	wn = CJ
	goto dP
dQ:
	CK = -1
	if zv&7 != 0 {
		goto BG
	}
	acJ = CK
BH:
	CL = (wn<<(uint(base.I64_extend_i32_u(dG-sT))%64) | int64(uint64(wn)>>(uint(base.I64_extend_i32_u(sT))%64))) & acJ
	goto dR
BG:
	acJ = CK<<(uint(base.I64_extend_i32_u(dG))%64) ^ CK
	goto BH
dS:
	CN = CM
	goto dT
dU:
	wo = -1
	goto dV
dW:
	zx = dG & 127
	if guarded && uint64(cV) >= m.MaxMem || !guarded && uint64(cV)|(m.MemSize.Load()-uint64(cV+15)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cV)+14)) = uint8(zx)
	acK = -1
	acL = acK<<(uint(base.I64_extend_i32_u(dG))%64) ^ acK
	acM = CL & acL
	sU = 25
	zy = 0
	akR = base.B2i32(dG<<(uint(sU)%32)>>(uint(sU)%32) < zy)
	if akR == zy {
		goto BI
	}
	acO = acM
BJ:
	*(*int64)(unsafe.Add(a, uint64(bB))) = acO & wo
	zA = dG & 127
	if !guarded && uint64(cV)|(m.MemSize.Load()-uint64(cV+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cV)+15)) = uint8(zA)
	acP = CN & acL
	if dG<<(uint(sU)%32)>>(uint(sU)%32) < zy {
		CQ = acP
		goto bW
	}
	S9 = zA
	zB = zA
	CP = acP
BK:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Ta = zB << 1 & 126
	*(*uint8)(unsafe.Add(a, uint64(cV)+15)) = uint8(Ta)
	acQ = CP<<(uint(base.I64_extend_i32_u(S9))%64) | CP
	Tb = zB << 26 >> 25
	if 0 <= Tb {
		S9 = Ta
		zB = Tb
		CP = acQ
		goto BK
	}
	CQ = acQ
	goto bW
BI:
	S6 = zx
	zz = zx
	CO = acM
BL:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	S7 = zz << 1 & 126
	*(*uint8)(unsafe.Add(a, uint64(cV)+14)) = uint8(S7)
	acN = CO<<(uint(base.I64_extend_i32_u(S6))%64) | CO
	S8 = zz << 26 >> 25
	if 0 <= S8 {
		S6 = S7
		zz = S8
		CO = acN
		goto BL
	}
	acO = acN
	goto BJ
do:
	if c2 != 31 {
		goto BM
	}
	CR = N
BN:
	if c < 0 {
		goto BO
	}
	acR = base.I64_extend_i32_u(base.I32_rotr(base.I32_wrap_i64(jb), jf))
BP:
	if c2 == 31 {
		km = 0
		goto X
	}
	avm = *(*int64)(unsafe.Add(a, uint64(b)+152))
	avn = *(*int64)(unsafe.Add(a, uint64(b)+144))
	akT = base.B2i32(c < 0)
	if c < 0 {
		goto BQ
	}
	acS = CR & 4294967295
BR:
	if wG == 1 {
		goto BS
	}
	wp = 0
BT:
	if c < 0 {
		goto BU
	}
	acT = jb & 4294967295
BV:
	if wG != 0 {
		goto BW
	}
	CS = 0 - int64(uint64(acT)>>(uint(base.I64_extend_i32_u(qG&63))%64))&1
BX:
	acU = avm&(avn&(acR^wp)^wp^CS) ^ CS
	if c < 0 {
		goto BY
	}
	acV = acU & 4294967295
BZ:
	if guarded && uint64(e+base.I64_extend_i32_u(c2)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(c2)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(c2)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(c2)<<3))) = acV
	km = 0
	goto X
B0:
	if guarded && uint64(e+base.I64_extend_i32_u(kl)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(kl)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(kl)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	avk = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(kl)<<3)))
	jb = avk
	goto do
dX:
	zC = 31
	c2 = c & zC
	kl = int32(uint32(c)>>5) & zC
	if kl != zC {
		goto B0
	}
	jb = 0
	goto do
BM:
	if guarded && uint64(e+base.I64_extend_i32_u(c2)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(c2)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(c2)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	avl = *(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(c2)<<3)))
	CR = avl
	goto BN
BO:
	acR = jb<<(uint(base.I64_extend_i32_u(0-jf))%64) | int64(uint64(jb)>>(uint(base.I64_extend_i32_u(jf&63))%64))
	goto BP
BQ:
	acS = CR
	goto BR
BS:
	wp = acS
	goto BT
BU:
	acT = jb
	goto BV
BW:
	CS = wp
	goto BX
BY:
	acV = acU
	goto BZ
dy:
	wr = acW
	goto dz
aW:
	if 0 <= c {
		goto B1
	}
	acZ = wu
B2:
	if guarded && uint64(e+base.I64_extend_i32_u(c&31)<<3) >= m.MaxMem || !guarded && uint64(e+base.I64_extend_i32_u(c&31)<<3)|(m.MemSize.Load()-uint64(e+base.I64_extend_i32_u(c&31)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e+base.I64_extend_i32_u(c&31)<<3))) = acZ
	ko = 0
	goto W
dB:
	wu = wr ^ wq
	goto aW
dA:
	wu = wr | wq
	goto aW
dC:
	ws = wq & acW
	goto dD
dE:
	acY = 2147483648
	goto dF
dG:
	zD = h8
	goto dH
dI:
	Td = zD | 1073741824
	goto dJ
B1:
	acZ = wu & 4294967295
	goto B2
dw:
	ac0 = Tl
	goto dx
dv:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(Tf)
	hC = b
	goto J
}
