//go:build !(linux || darwin) || !arm64 && !amd64

package p30

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "github.com/goccy/linuxwasm2go/p29"
	"sync/atomic"
	"unsafe"
)

func Fn1809(m *base.Module, l0 int64) int32 {
	var jW uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var jX, k, fC, cC, fD, fE, jY, bj, bk, jZ, j0, bl, i, j1, am, r int64
	var t, bm, j2, cD, bn, fF, j3, bo, j4, j5, cE, fG, fH, j6, s, j7 int64
	var bp, cF, j8, fI, j9, bq, br, ka, kb, bs, fJ, cG, an, kc, kd, ke int64
	var bt, fK, bu, kf, fL, kg, cH, kh, fM, ki, kj, cI, ec, fN, kk, ed int64
	var kl, km, kn, ko, aA, aB, kp, cJ, fO, kq, fP, kr, ks, fQ, kt, fR int64
	var ee, ku, fS, ef, fT, kv, cK, kw, cL, aC, cM, bv, eg, kx, fU, bw int64
	var ky, kz, fV, f, kA, ao, kB, fW, cN, cO, kC, P, bx, kD, kE, kF int64
	var aD, fX, ap, kG, fY, cP, cQ, kH, Q, by, kI, kJ, kK, aE, bz, fZ int64
	var eh, kL, kM, cR, R, S, kN, bA, f0, kO, cS, kP, kQ, cT, f1, f2 int64
	var bB, kR, kS, cU, kT, f3, d, bC, kU, kV, cV, kW, ei, cW, cX, bD int64
	var aF, kX, f4, f5, bE, kY, kZ, k0, f6, k1, bF, k2, ej, f7, f8, ek int64
	var F, aG, cY, G, el, bG, k3, f9, k4, em, ga, k5, cZ, k6, c0, bH int64
	var en, gb, aH, eo, k7, gc, k8, gd, ge, bI, k9, la, ep, eq, lb, c1 int64
	var T, lc, ld, le, gf, gg, gh, bJ, c2, c3, c4, c5, c6, gi, c7, c8 int64
	var c9, H, gj, lf, lg, da, ae, db, p, bK, lh, I, dc, gk, u, er int64
	var bL, li, lj, gl, lk, gm, gn, ll, gp, gq, lm, ln, gr, lo, lp, j int64
	var gs, lq, dd, gt, gu, lr, gv, aq, ls, lt, lu, lv, lw, gw, lx, gx int64
	var ly, bM, bN, lz, lA, bO, es, gy, aI, gz, n, gA, ar, de, lB, lC int64
	var lD, et, gB, lE, gC, gD, gE, eu, gF, lF, bP, bQ, lG, lH, bR, gG int64
	var df, as, lI, lJ, lK, bS, gH, bT, lL, lM, lN, lO, lP, lQ, gI, lR int64
	var lS, gJ, lT, gK, c, U, lU, lV, at, lW, lX, gL, aJ, gM, lY, dg int64
	var gN, dh, gO, ev, ew, gP, di, gQ, aK, aL, aM, aN, gR, O, dj, dk int64
	var dl, o, lZ, l1, bU, au, l2, dm, aO, aP, aQ, aR, gS, l3, ex, gT int64
	var gU, ey, J, aS, dn, K, ez, bV, l4, gV, l5, eA, gW, l6, do, l7 int64
	var dp, bW, eB, gX, aT, eC, l8, gY, l9, gZ, g0, bX, ma, mb, eD, eE int64
	var g1, mc, dq, aU, g2, aV, aW, aX, aY, g3, af, ag, aZ, bY, md, dr int64
	var av, ds, me, mf, dt, du, a0, a1, a2, a3, g4, g5, g6, mg, g7, mh int64
	var mi, dv, V, mj, mk, ml, mm, W, mn, mo, mp, ah, mq, mr, g8, g9 int64
	var ms, mt, mu, ha, mv, l, mw, hb, hc, mx, hd, my, he, mz, eF, hf int64
	var mA, eG, hg, mB, dw, mC, hh, hi, mD, hj, e, mE, hk, bZ, mF, dx int64
	var dy, b0, mG, hl, hm, mH, hn, b1, a4, a5, a6, a7, ho, hp, dz, ai int64
	var mI, hq, eH, eI, dA, a8, a9, ba, bb, hr, mJ, dB, X, mK, mL, mM int64
	var b2, mN, mO, dC, mP, hs, ht, hu, eJ, hv, mQ, eK, b3, dD, dE, g int64
	var mR, mS, dF, mT, hw, mU, hx, hy, mV, bc, hz, E, b4, mW, hA, mX int64
	var mY, mZ, m0, m1, dG, b5, dH, m2, hB, eL, b6, hC, b7, m3, hD, b8 int64
	var hE, b9, m4, ca, hF, m5, aw, m6, m7, m8, m9, na, eM, cb, h, bd int64
	var nb, ax, nc, nd, ne, nf, ng, nh, hG, ni, nj, nk, nl, hH, hI, nm int64
	var nn, no, np, nq, dI, q, hJ, L, v, dJ, hK, nr, dK, w, Y, ns int64
	var cc, dL, cd, nt, hL, nu, hM, hN, x, dM, hO, nv, dN, y, Z, nw int64
	var ce, dO, cf, nx, hP, ny, hQ, hR, z, dP, hS, nz, dQ, A, aa, nA int64
	var cg, dR, ch, nB, hT, nC, hU, hV, B, dS, hW, nD, dT, C, ab, nE int64
	var ci, dU, cj, nF, hX, nG, hY, hZ, aj, dV, h0, nH, dW, D, ac, nI int64
	var ck, dX, cl, nJ, h1, nK, h2, h3, nL, ay, be, dY, nM, nN, nO, h4 int64
	var nP, N, nQ, eN, nR, nS, dZ, ad, nT, nU, nV, ak, nW, nX, h5 int64
	var nY, nZ, n0, n1, n2, h6, n3, n4, n5, n6, h7, n7, n8, n9, oa, ob int32
	var oc, od, oe, of, og, oh, oi, oj, h8, ok, ol, om, on, oo, op, oq int32
	var or, os, ot, h9, ou, ia, ib, cm, ov, ow, ox, oy, oz, oA, oB, oC int32
	var oD, oE, oF, ic, eO, eP, id, eQ, ie, oG, ig, oH, ih, oI, ii, oJ int32
	var ij, oK, oL, oM, cn, oN, oO, oP, oQ, oR, oS, oT, ik, oU, oV, oW int32
	var oX, oY, oZ, d0, il, im, o0, in, d1, o1, d2, o2, io, o3, o4, o5 int32
	var o6, eR, o7, ip, o8, o9, pa, pb, pc, co, pd, d3, pe, iq, pf, pg int32
	var ph, ir, eS, pi, is, pj, pk, pl, pm, cp, pn, po, it, iu, pp, pq int32
	var pr, ps, pt, pu, pv, pw, px, py, pz, pA, pB, pC, pD, pE, iv, cq int32
	var eT, pF, iw, pG, cr, pH, ix, eU, pI, iy, iz, iA, pJ, iB, iC, cs int32
	var pK, pL, pM, pN, pO, pP, pQ, pR, pS, pT, pU, pV, pW, pX, pY, pZ int32
	var p0, p1, p2, p3, p4, iD, p5, iE, iF, p6, p7, p8, p9, qa, qb, qc int32
	var qd, qe, qf, qg, qh, qi, qj, qk, ql, iG, eV, iH, iI, iJ, eW, eX int32
	var eY, eZ, qm, iK, bf, bg, qn, ct, cu, qo, e0, qp, qq, iL, e1, e2 int32
	var iM, qr, qs, d4, qt, qu, iN, iO, qv, iP, iQ, cv, qw, qx, qy, qz int32
	var qA, qB, qC, qD, qE, qF, qG, iR, iS, iT, qH, qI, qJ, qK, e3, e4 int32
	var e5, e6, iU, iV, iW, iX, qL, bh, iY, iZ, i0, i1, i2, i3, qM, qN int32
	var qO, qP, e7, e8, e9, fa, i4, fb, i5, qQ, qR, qS, qT, qU, qV, qW int32
	var qX, qY, qZ, q0, q1, q2, q3, q4, q5, q6, i6, q7, q8, q9, ra, fc int32
	var fd, fe, ff, i7, i8, rb, i9, rc, al, ja, jb, rd, re, rf, jc, rg int32
	var rh, ri, jd, je, jf, jg, rj, rk, rl, rm, fg, fh, fi, fj, jh, fk int32
	var ji, rn, ro, jj, rp, jk, jl, cw, rq, rr, rs, rt, ru, rv, rw, rx int32
	var ry, jm, jn, jo, rz, rA, rB, rC, rD, rE, d5, rF, jp, jq, cx, rG int32
	var rH, rI, rJ, rK, rL, rM, rN, fl, jr, rO, js, jt, cy, rP, rQ, rR int32
	var rS, ju, fm, rT, rU, fn, jv, rV, rW, rX, rY, fo, fp, fq, fr, jw int32
	var jx, jy, jz, bi, jA, jB, jC, rZ, r0, r1, r2, fs, ft, fu, fv, jD int32
	var fw, jE, r3, r4, r5, r6, r7, fx, r8, jF, d6, r9, d7, jG, jH, sa int32
	var jI, jJ, cz, sb, sc, sd, d8, fy, se, jK, d9, sf, sg, sh, jL, ea int32
	var jM, eb, az, fz, si, sj, sk, sl, cA, cB, sm, sn, jN, jO, so, sp int32
	var sq, sr, ss, st, su, sv, jP, sw, sx, sy, sz, jQ, sA, sB, sC, sD int32
	var jR, sE, sF, sG, sH, jS, sI, sJ, sK, sL, jT, sM, sN, sO, sP, sQ int32
	var jU, sR, fA, jV, sS, fB, sT, sU, sV, sW, sX, sY int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = j0, j2, j5, kb, kg, kj, kr, ku, kw, kD, kI, kL, kM, kO, kP, kQ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kT, kW, k8, lb, lu, lA, lB, lH, lP, lS, lW, lY, l9, mc, me, mf
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mh, mi, ms, mB, mJ, mP, nh, nj, nn, np, nq, nN, ob, og, ox, oD
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = oR, o4, o5, o8, o9, pb, pg, ph, pj, pk, pm, pq, ps, pw, pA, pC
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pN, p0, qn, qz, qH, qI, qJ, qK, qM, qN, qO, qP, q0, q7, q8, q9
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ra, rg, rj, rk, rl, rm, rt, rJ, rV, rW, rX, rY, rZ, r0, r1, r2
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = r3, si, sm, sr, sw, sz, sA, sB, sE, sF, sI, sJ, sM, sN, sR, sU
	jX = m.G0
	k = jX - 32
	m.G0 = k
	fC = k + 16
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	nY = int32(*(*uint16)(unsafe.Add(a, _consts[1])))
	if nY&1 != 0 {
		goto s
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[3]) {
		panic(oob{})
	}
	nZ = *(*int32)(unsafe.Add(a, _consts[4]))
	if nZ == 0 {
		goto s
	}
	cC = m.G1
	if guarded && uint64(cC+44) >= m.MaxMem || !guarded && uint64(cC+44)|(m.MemSize.Load()-uint64(cC+44+4)) >= 1<<48 {
		panic(oob{})
	}
	n0 = *(*int32)(unsafe.Add(a, uint64(cC+44)))
	if n0&2097152 != 0 {
		goto a7
	}
	n1 = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if n1 != 0 {
		goto V
	}
	n2 = 1
	*(*uint8)(unsafe.Add(a, _consts[15])) = uint8(n2)
	fD = 0
	m.StepsLeft = b - 1
	Fn427(m, 132085, 318, fD, fD)
	a = m.M
	b = m.StepsLeft
s:
	h6 = 1
	if !guarded && m.MemSize.Load() < uint64(_consts[2]) {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, _consts[0])) = uint16(h6)
	n3 = int32(*(*uint16)(unsafe.Add(a, _consts[1])))
	if n3&h6 != 0 {
		goto t
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[3]) {
		panic(oob{})
	}
	n4 = *(*int32)(unsafe.Add(a, _consts[4]))
	if n4 != 0 {
		goto t
	}
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(k)+16)) = fC
	if !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(k)+24)) = fC
	*(*int64)(unsafe.Add(a, uint64(k)+8)) = 0
	fE = 2199896
	m.StepsLeft = b - 1
	jY = Fn1533(m, fE)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	*(*int64)(unsafe.Add(a, uint64(k+8))) = bj
	bk = k + 16
	jZ = *(*int64)(unsafe.Add(a, uint64(bk)))
	if jZ == bk {
		goto a8
	}
a9:
	if guarded && uint64(bj+24) >= m.MaxMem || !guarded && uint64(bj+24)|(m.MemSize.Load()-uint64(bj+24+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(bj+24))) = 1026
	m.StepsLeft = b - 1
	Fn1536(m, fE, jY)
	a = m.M
	b = m.StepsLeft
	n5 = int32(*(*uint16)(unsafe.Add(a, _consts[1])))
	if n5&1 != 0 {
		goto W
	}
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n6 = *(*int32)(unsafe.Add(a, _consts[4]))
	if n6 != 0 {
		goto W
	}
	i = m.G1
	if guarded && uint64(i+24) >= m.MaxMem || !guarded && uint64(i+24)|(m.MemSize.Load()-uint64(i+24+4)) >= 1<<48 {
		panic(oob{})
	}
	h7 = *(*int32)(unsafe.Add(a, uint64(i+24)))
	if h7 == 0 {
		goto u
	}
	if !guarded && uint64(i+44)|(m.MemSize.Load()-uint64(i+44+1)) >= 1<<48 {
		panic(oob{})
	}
	n7 = int32(*(*uint8)(unsafe.Add(a, uint64(i+44))))
	if n7&32 != 0 {
		goto bb
	}
	h8 = h7
bc:
	if h8&4096 == 0 {
		goto X
	}
	ok = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if ok != 0 {
		goto X
	}
	ol = 1
	*(*uint8)(unsafe.Add(a, _consts[16])) = uint8(ol)
	fG = 0
	m.StepsLeft = b - 1
	Fn427(m, 165685, 7596, fG, fG)
	a = m.M
	b = m.StepsLeft
X:
	if !guarded && uint64(i+1824)|(m.MemSize.Load()-uint64(i+1824+8)) >= 1<<48 {
		panic(oob{})
	}
	fH = *(*int64)(unsafe.Add(a, uint64(i+1824)))
	if fH == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn8314(m, fH, 1)
	a = m.M
	b = m.StepsLeft
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1106(m, 0)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
		panic(oob{})
	}
	j6 = *(*int64)(unsafe.Add(a, uint64(i)))
	if j6&16 != 0 {
		goto u
	}
	if !guarded && uint64(i+44)|(m.MemSize.Load()-uint64(i+44+1)) >= 1<<48 {
		panic(oob{})
	}
	om = int32(*(*uint8)(unsafe.Add(a, uint64(i+44))))
	if om&32 != 0 {
		goto bd
	}
be:
	fI = 2199896
	m.StepsLeft = b - 1
	j9 = Fn1533(m, fI)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	*(*int64)(unsafe.Add(a, uint64(k+8))) = bq
	br = k + 16
	ka = *(*int64)(unsafe.Add(a, uint64(br)))
	if ka == br {
		goto bf
	}
bg:
	if guarded && uint64(bq+24) >= m.MaxMem || !guarded && uint64(bq+24)|(m.MemSize.Load()-uint64(bq+24+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(bq+24))) = 1026
	m.StepsLeft = b - 1
	Fn1536(m, fI, j9)
	a = m.M
	b = m.StepsLeft
	oq = int32(*(*uint16)(unsafe.Add(a, _consts[1])))
	if oq&1 == 0 {
		goto ba
	}
W:
	fJ = 2199896
	cG = m.G1
	if guarded && uint64(cG+24) >= m.MaxMem || !guarded && uint64(cG+24)|(m.MemSize.Load()-uint64(cG+24+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(cG+24))) = 0
	an = k + 16
	kc = *(*int64)(unsafe.Add(a, uint64(an)))
	if an == kc {
		goto bh
	}
bi:
	m.StepsLeft = b - 1
	ke = Fn1533(m, fJ)
	a = m.M
	b = m.StepsLeft
	bt = *(*int64)(unsafe.Add(a, uint64(an)))
	fK = k + 24
	bu = *(*int64)(unsafe.Add(a, uint64(fK)))
	if guarded && uint64(bt+8) >= m.MaxMem || !guarded && uint64(bt+8)|(m.MemSize.Load()-uint64(bt+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bt+8))) = bu
	if guarded && uint64(bu) >= m.MaxMem || !guarded && uint64(bu)|(m.MemSize.Load()-uint64(bu+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bu))) = bt
	*(*int64)(unsafe.Add(a, uint64(an))) = an
	*(*int64)(unsafe.Add(a, uint64(fK))) = an
	m.StepsLeft = b - 1
	Fn1536(m, fJ, ke)
	a = m.M
	b = m.StepsLeft
t:
	if !guarded && m.MemSize.Load() < uint64(_consts[3]) {
		panic(oob{})
	}
	or = *(*int32)(unsafe.Add(a, _consts[4]))
	if or != 0 {
		goto bj
	}
bk:
	ot = 2
	*(*uint16)(unsafe.Add(a, _consts[0])) = uint16(ot)
	kf = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, _consts[6])) = kf
	fL = 2199168
	h9 = 0
	m.G2 = h9
	ou = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if ou == h9 {
		goto bl
	}
	cm = *(*int32)(unsafe.Add(a, _consts[8]))
	if int32(uint32(cm)>>16) == cm&65535 {
		goto bm
	}
bn:
	m.StepsLeft = b - 1
	Fn228(m, fL)
	a = m.M
	b = m.StepsLeft
v:
	ow = int32(*(*uint16)(unsafe.Add(a, _consts[1])))
	if ow == 0 {
		goto bo
	}
	oA = 0
	*(*uint16)(unsafe.Add(a, _consts[1])) = uint16(oA)
	kh = *(*int64)(unsafe.Add(a, _consts[17]))
	if kh&3 != 0 {
		goto bp
	}
	ec = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, _consts[18])) = ec
	ic = 3
	eO = *(*int32)(unsafe.Add(a, _consts[19]))
	if ic <= eO {
		goto bq
	}
	eP = ic
br:
	*(*int32)(unsafe.Add(a, _consts[19])) = eP
	id = eP
bs:
	eQ = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = eQ
	fN = base.I64_extend_i32_u(id * 100)
	*(*int64)(unsafe.Add(a, _consts[21])) = ec + fN
	*(*int64)(unsafe.Add(a, _consts[22])) = int64(uint64(fN)>>1) + ec
	kk = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, _consts[24])) = kk
	ed = *(*int64)(unsafe.Add(a, _consts[25]))
	if ed == 0 {
		cn = eQ
		goto j
	}
	if base.B2i32(uint64(ed) <= 2200360)&base.B2i32(2200296 <= uint64(ed)) != 0 {
		cn = eQ
		goto j
	}
	kl = 2200288
	ie = 0
	oG = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[26])), base.Ui32(ie), base.Ui32(int32(1))))
	if oG == ie {
		aA = kl
		goto k
	}
	km = 2200304
	ig = 0
	oH = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[27])), base.Ui32(ig), base.Ui32(int32(1))))
	if oH == ig {
		aA = km
		goto k
	}
	kn = 2200320
	ih = 0
	oI = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[28])), base.Ui32(ih), base.Ui32(int32(1))))
	if oI == ih {
		aA = kn
		goto k
	}
	ko = 2200336
	ii = 0
	oJ = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[29])), base.Ui32(ii), base.Ui32(int32(1))))
	if oJ == ii {
		aA = ko
		goto k
	}
	ij = 1
	oK = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[30])), base.Ui32(int32(0)), base.Ui32(ij)))
	if oK != 0 {
		cn = ij
		goto j
	}
	aA = 2200352
k:
	aB = aA + 8
	if aB == 0 {
		cn = 1
		goto j
	}
	kp = *(*int64)(unsafe.Add(a, _consts[25]))
	if guarded {
		if uint64(aA)+8 >= m.MaxMem {
			panic(oob{})
		}
	}
	cJ = kp
bt:
	jW++
	if jW&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(aB)|(m.MemSize.Load()-uint64(aB+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aB))) = cJ
	fO = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[25])), base.Ui64(cJ), base.Ui64(aB)))
	if cJ != fO {
		cJ = fO
		goto bt
	}
	kq = *(*int64)(unsafe.Add(a, _consts[31]))
	if kq == 0 {
		goto Y
	}
	oL = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if oL != 0 {
		goto Y
	}
	oM = 1
	*(*uint8)(unsafe.Add(a, _consts[32])) = uint8(oM)
	fP = 0
	m.StepsLeft = b - 1
	Fn427(m, 187553, 1799, fP, fP)
	a = m.M
	b = m.StepsLeft
Y:
	*(*int64)(unsafe.Add(a, _consts[31])) = aB
	cn = 0
j:
	kr = 2199872
	ks = *(*int64)(unsafe.Add(a, _consts[17]))
	fQ = 1
	*(*int64)(unsafe.Add(a, _consts[17])) = ks + fQ
	kt = *(*int64)(unsafe.Add(a, _consts[17]))
	if kt&3 == fQ {
		goto Z
	}
	oN = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if oN != 0 {
		goto Z
	}
	oO = 1
	*(*uint8)(unsafe.Add(a, _consts[33])) = uint8(oO)
	fR = 0
	m.StepsLeft = b - 1
	Fn427(m, 189910, 107, fR, fR)
	a = m.M
	b = m.StepsLeft
Z:
	ee = *(*int64)(unsafe.Add(a, _consts[34]))
	if ee&3 != 0 {
		cK = ee
		goto w
	}
	ku = 2199944
	fS = 1
	*(*int64)(unsafe.Add(a, _consts[34])) = ee | fS
	ef = *(*int64)(unsafe.Add(a, _consts[34]))
	if ef&3 == fS {
		cK = ef
		goto w
	}
	oP = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if oP != 0 {
		cK = ef
		goto w
	}
	oQ = 1
	*(*uint8)(unsafe.Add(a, _consts[33])) = uint8(oQ)
	fT = 0
	m.StepsLeft = b - 1
	Fn427(m, 189910, 107, fT, fT)
	a = m.M
	b = m.StepsLeft
	kv = *(*int64)(unsafe.Add(a, _consts[34]))
	cK = kv
w:
	*(*int64)(unsafe.Add(a, _consts[35])) = cK
	kw = 0
	oR = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[8]), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[9]) {
		panic(oob{})
	}
	oS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[10]))))
	if oS != 0 {
		goto bu
	}
bv:
	cL = m.G3
	if guarded && uint64(cL) >= m.MaxMem || !guarded && uint64(cL)|(m.MemSize.Load()-uint64(cL+4)) >= 1<<48 {
		panic(oob{})
	}
	oT = *(*int32)(unsafe.Add(a, uint64(cL)))
	if oT != 0 {
		goto bw
	}
	m.G2 = 1
bx:
	if cn != 0 {
		goto by
	}
bz:
	oZ = 3
	*(*uint16)(unsafe.Add(a, _consts[0])) = uint16(oZ)
	d0 = *(*int32)(unsafe.Add(a, _consts[36]))
	if guarded && uint64(base.I64_extend_i32_s(d0-1)<<3+2199808) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(d0-1)<<3+2199808)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(d0-1)<<3+2199808+8)) >= 1<<48 {
		panic(oob{})
	}
	fV = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(d0-1)<<3+2199808)))
	il = *(*int32)(unsafe.Add(a, _consts[37]))
	if uint64(fV) < uint64(base.I64_extend_i32_s(il)*640+2199168) {
		goto bA
	}
	cq = il
bB:
	if !guarded && m.MemSize.Load() < uint64(_consts[38]) {
		panic(oob{})
	}
	eT = *(*int32)(unsafe.Add(a, _consts[39]))
	if !guarded && m.MemSize.Load() < uint64(_consts[40]) {
		panic(oob{})
	}
	bB = *(*int64)(unsafe.Add(a, _consts[41]))
	if bB == 0 {
		goto bC
	}
	if guarded && uint64(bB) >= m.MaxMem || !guarded && uint64(bB)|(m.MemSize.Load()-uint64(bB+4)) >= 1<<48 {
		panic(oob{})
	}
	pF = *(*int32)(unsafe.Add(a, uint64(bB)))
	iw = base.B2i32(pF != 0)
bD:
	if eT <= 0 {
		cr = cq
		goto x
	}
	if iw != 0 {
		cr = cq
		goto x
	}
	kR = *(*int64)(unsafe.Add(a, _consts[17]))
	kS = base.I64_rem_u_s(int64(uint64(kR)>>2), base.I64_extend_i32_s(eT*cq*3))
	if kS != 0 {
		cr = cq
		goto x
	}
	cU = m.G1
	if guarded && uint64(cU+24) >= m.MaxMem || !guarded && uint64(cU+24)|(m.MemSize.Load()-uint64(cU+24+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(cU+24))) = 1026
	m.StepsLeft = b - 1
	kT = Fn1949(m, base.I64_extend_i32_u(eT))
	a = m.M
	b = m.StepsLeft
	pG = *(*int32)(unsafe.Add(a, _consts[37]))
	cr = pG
x:
	pH = 4
	*(*uint16)(unsafe.Add(a, _consts[0])) = uint16(pH)
	f3 = 2199168
	if uint64(f3) < uint64(base.I64_extend_i32_s(cr)*640+f3) {
		goto bE
	}
bF:
	gh = m.G1
	bJ = gh + 12
	if guarded && uint64(bJ) >= m.MaxMem || !guarded && uint64(bJ)|(m.MemSize.Load()-uint64(bJ+4)) >= 1<<48 {
		panic(oob{})
	}
	c2 = int64(*(*uint32)(unsafe.Add(a, uint64(bJ))))
	if guarded && uint64(c2<<3+12018992) >= m.MaxMem || !guarded && uint64(c2<<3+12018992)|(m.MemSize.Load()-uint64(c2<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	c3 = *(*int64)(unsafe.Add(a, uint64(c2<<3+12018992)))
	if guarded && uint64(c3+122320) >= m.MaxMem || !guarded && uint64(c3+122320)|(m.MemSize.Load()-uint64(c3+122320+2)) >= 1<<48 {
		panic(oob{})
	}
	p5 = int32(*(*uint16)(unsafe.Add(a, uint64(c3+122320))))
	if p5 == 0 {
		goto aa
	}
	iE = m.G2
	iF = 0
	m.G2 = iF
	c4 = int64(*(*uint32)(unsafe.Add(a, uint64(bJ))))
	if guarded && uint64(c4<<3+12018992) >= m.MaxMem || !guarded && uint64(c4<<3+12018992)|(m.MemSize.Load()-uint64(c4<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	c5 = *(*int64)(unsafe.Add(a, uint64(c4<<3+12018992)))
	if guarded && uint64(c5+122320) >= m.MaxMem || !guarded && uint64(c5+122320)|(m.MemSize.Load()-uint64(c5+122320+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c5+122320))) = uint8(iF)
	if iE != 1 {
		goto ab
	}
	c6 = m.G3
	if guarded && uint64(c6) >= m.MaxMem || !guarded && uint64(c6)|(m.MemSize.Load()-uint64(c6+4)) >= 1<<48 {
		panic(oob{})
	}
	p6 = *(*int32)(unsafe.Add(a, uint64(c6)))
	if p6 == 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
bG:
	gi = gh + 12
	c7 = int64(*(*uint32)(unsafe.Add(a, uint64(gi))))
	if guarded && uint64(c7<<3+12018992) >= m.MaxMem || !guarded && uint64(c7<<3+12018992)|(m.MemSize.Load()-uint64(c7<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	c8 = *(*int64)(unsafe.Add(a, uint64(c7<<3+12018992)))
	if guarded && uint64(c8+122321) >= m.MaxMem || !guarded && uint64(c8+122321)|(m.MemSize.Load()-uint64(c8+122321+1)) >= 1<<48 {
		panic(oob{})
	}
	p7 = int32(*(*uint8)(unsafe.Add(a, uint64(c8+122321))))
	if p7 == 0 {
		goto aa
	}
	c9 = int64(*(*uint32)(unsafe.Add(a, uint64(gi))))
	if guarded && uint64(c9<<3+12018992) >= m.MaxMem || !guarded && uint64(c9<<3+12018992)|(m.MemSize.Load()-uint64(c9<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	H = *(*int64)(unsafe.Add(a, uint64(c9<<3+12018992)))
	if guarded && uint64(H+122336) >= m.MaxMem || !guarded && uint64(H+122336)|(m.MemSize.Load()-uint64(H+122336+8)) >= 1<<48 {
		panic(oob{})
	}
	gj = *(*int64)(unsafe.Add(a, uint64(H+122336)))
	m.StepsLeft = b - 1
	lf = Fn1533(m, gj)
	a = m.M
	b = m.StepsLeft
	p8 = 0
	if guarded && uint64(H+122321) >= m.MaxMem || !guarded && uint64(H+122321)|(m.MemSize.Load()-uint64(H+122321+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(H+122321))) = uint8(p8)
	if !guarded && uint64(H+122344)|(m.MemSize.Load()-uint64(H+122344+8)) >= 1<<48 {
		panic(oob{})
	}
	lg = *(*int64)(unsafe.Add(a, uint64(H+122344)))
	m.StepsLeft = b - 1
	Fn1754(m, gj, lf, lg, 1)
	a = m.M
	b = m.StepsLeft
aa:
	da = m.G1
	ae = 12
	if guarded && uint64(da+ae) >= m.MaxMem || !guarded && uint64(da+ae)|(m.MemSize.Load()-uint64(da+ae+4)) >= 1<<48 {
		panic(oob{})
	}
	db = int64(*(*uint32)(unsafe.Add(a, uint64(da+ae))))
	if guarded && uint64(db<<3+12018992) >= m.MaxMem || !guarded && uint64(db<<3+12018992)|(m.MemSize.Load()-uint64(db<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, uint64(db<<3+12018992)))
	bK = p + 122304
	lh = m.G0
	I = lh - 16
	m.G0 = I
	if guarded && uint64(p+122856) >= m.MaxMem || !guarded && uint64(p+122856)|(m.MemSize.Load()-uint64(p+122856+4)) >= 1<<48 {
		panic(oob{})
	}
	p9 = *(*int32)(unsafe.Add(a, uint64(p+122856)))
	dc = m.G1
	if guarded && uint64(dc+ae) >= m.MaxMem || !guarded && uint64(dc+ae)|(m.MemSize.Load()-uint64(dc+ae+4)) >= 1<<48 {
		panic(oob{})
	}
	qa = *(*int32)(unsafe.Add(a, uint64(dc+ae)))
	if p9 == qa {
		goto ac
	}
	qb = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if qb != 0 {
		goto ac
	}
	qc = 1
	*(*uint8)(unsafe.Add(a, _consts[42])) = uint8(qc)
	gk = 0
	m.StepsLeft = b - 1
	Fn427(m, 187553, 2504, gk, gk)
	a = m.M
	b = m.StepsLeft
ac:
	if guarded && uint64(p+122336) >= m.MaxMem || !guarded && uint64(p+122336)|(m.MemSize.Load()-uint64(p+122336+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(a, uint64(p+122336)))
	m.StepsLeft = b - 1
	er = Fn1533(m, u)
	a = m.M
	b = m.StepsLeft
	bL = p + 122320
	if guarded && uint64(bL) >= m.MaxMem || !guarded && uint64(bL)|(m.MemSize.Load()-uint64(bL+1)) >= 1<<48 {
		panic(oob{})
	}
	qd = int32(*(*uint8)(unsafe.Add(a, uint64(bL))))
	if qd != 0 {
		goto ad
	}
	if guarded && uint64(bK) >= m.MaxMem || !guarded && uint64(bK)|(m.MemSize.Load()-uint64(bK+8)) >= 1<<48 {
		panic(oob{})
	}
	li = *(*int64)(unsafe.Add(a, uint64(bK)))
	if guarded && uint64(u+8) >= m.MaxMem || !guarded && uint64(u+8)|(m.MemSize.Load()-uint64(u+8+8)) >= 1<<48 {
		panic(oob{})
	}
	lj = *(*int64)(unsafe.Add(a, uint64(u+8)))
	if li != lj {
		goto ad
	}
	qe = int32(*(*uint8)(unsafe.Add(a, uint64(p+122324))))
	if qe != 1 {
		goto bH
	}
ad:
	qf = 1
	*(*uint8)(unsafe.Add(a, uint64(bL))) = uint8(qf)
	m.StepsLeft = b - 1
	Fn1536(m, u, er)
	a = m.M
	b = m.StepsLeft
ae:
	m.G0 = I + 16
	eV = 1
af:
	if eV != 0 {
		goto bI
	}
	m.StepsLeft = b - 1
	Fn164(m)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if guarded && uint64(ad+8) >= m.MaxMem || !guarded && uint64(ad+8)|(m.MemSize.Load()-uint64(ad+8+4)) >= 1<<48 {
		panic(oob{})
	}
	sW = *(*int32)(unsafe.Add(a, uint64(ad+8)))
	if sW != 0 {
		goto y
	}
	if guarded && uint64(ad) >= m.MaxMem || !guarded && uint64(ad)|(m.MemSize.Load()-uint64(ad+8)) >= 1<<48 {
		panic(oob{})
	}
	nT = *(*int64)(unsafe.Add(a, uint64(ad)))
	if nT&16 == 0 {
		goto y
	}
	sX = m.G2
	if sX == 0 {
		goto y
	}
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1106(m, 1)
	a = m.M
	b = m.StepsLeft
	nU = *(*int64)(unsafe.Add(a, uint64(ad)))
	if nU&16 != 0 {
		goto bJ
	}
bK:
	nV = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, _consts[6])) = nV
	ak = m.G1
	if guarded && uint64(ak) >= m.MaxMem || !guarded && uint64(ak)|(m.MemSize.Load()-uint64(ak+8)) >= 1<<48 {
		panic(oob{})
	}
	nW = *(*int64)(unsafe.Add(a, uint64(ak)))
	if nW&4 != 0 {
		goto bL
	}
ag:
	nX = *(*int64)(unsafe.Add(a, uint64(ak)))
	if nX&2 == 0 {
		goto i
	}
bM:
	h5 = 0
	m.StepsLeft = b - 1
	Fn427(m, 187553, 2337, h5, h5)
	a = m.M
	b = m.StepsLeft
	goto i
V:
	goto s
a7:
	m.StepsLeft = b - 1
	Fn171(m, 1177, 0)
	a = m.M
	b = m.StepsLeft
	goto V
a8:
	j0 = 2199912
	bl = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, _consts[43])) = bk
	*(*int64)(unsafe.Add(a, uint64(k+24))) = bl
	*(*int64)(unsafe.Add(a, uint64(bk))) = 2199904
	if guarded && uint64(bl) >= m.MaxMem || !guarded && uint64(bl)|(m.MemSize.Load()-uint64(bl+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bl))) = bk
	goto a9
bb:
	j1 = m.G0
	am = j1 - 16
	m.G0 = am
	m.StepsLeft = b - 1
	r = Fn916(m, i)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(r+128) >= m.MaxMem || !guarded && uint64(r+128)|(m.MemSize.Load()-uint64(r+128+2)) >= 1<<48 {
		panic(oob{})
	}
	n8 = int32(*(*uint16)(unsafe.Add(a, uint64(r+128))))
	if n8&456 != 0 {
		goto c
	}
	if guarded && uint64(r+96) >= m.MaxMem || !guarded && uint64(r+96)|(m.MemSize.Load()-uint64(r+96+8)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(a, uint64(r+96)))
	bm = r + 60
	if guarded && uint64(bm) >= m.MaxMem || !guarded && uint64(bm)|(m.MemSize.Load()-uint64(bm+4)) >= 1<<48 {
		panic(oob{})
	}
	n9 = *(*int32)(unsafe.Add(a, uint64(bm)))
	if n9 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint64(bm))) = 1
	m.StepsLeft = b - 1
	Fn1534(m, t)
	a = m.M
	b = m.StepsLeft
	oa = int32(*(*uint16)(unsafe.Add(a, uint64(r+128))))
	if oa&456 != 0 {
		goto bN
	}
	bn = t + 36
	if guarded && uint64(bn) >= m.MaxMem || !guarded && uint64(bn)|(m.MemSize.Load()-uint64(bn+4)) >= 1<<48 {
		panic(oob{})
	}
	oe = *(*int32)(unsafe.Add(a, uint64(bn)))
	*(*int32)(unsafe.Add(a, uint64(bn))) = oe - 1
	m.StepsLeft = b - 1
	of = Fn723(m, t, am+8)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(am) >= m.MaxMem || !guarded && uint64(am)|(m.MemSize.Load()-uint64(am+16)) >= 1<<48 {
		panic(oob{})
	}
	fF = *(*int64)(unsafe.Add(a, uint64(am)+8))
	if fF != 0 {
		goto bO
	}
bP:
	if of != 0 {
		goto bQ
	}
bR:
	j5 = 0
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+2)) >= 1<<48 {
		panic(oob{})
	}
	og = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(t)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[9]) {
		panic(oob{})
	}
	oh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[10]))))
	if oh != 0 {
		goto bS
	}
bT:
	cE = m.G3
	if guarded && uint64(cE) >= m.MaxMem || !guarded && uint64(cE)|(m.MemSize.Load()-uint64(cE+4)) >= 1<<48 {
		panic(oob{})
	}
	oi = *(*int32)(unsafe.Add(a, uint64(cE)))
	if oi != 0 {
		goto bU
	}
	m.G2 = 1
c:
	m.G0 = am + 16
	oj = *(*int32)(unsafe.Add(a, uint64(i+24)))
	h8 = oj
	goto bc
bN:
	j2 = 0
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+2)) >= 1<<48 {
		panic(oob{})
	}
	ob = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(t)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[9]) {
		panic(oob{})
	}
	oc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[10]))))
	if oc != 0 {
		goto bV
	}
bW:
	cD = m.G3
	if guarded && uint64(cD) >= m.MaxMem || !guarded && uint64(cD)|(m.MemSize.Load()-uint64(cD+4)) >= 1<<48 {
		panic(oob{})
	}
	od = *(*int32)(unsafe.Add(a, uint64(cD)))
	if od != 0 {
		goto bX
	}
	m.G2 = 1
	goto c
bV:
	m.StepsLeft = b - 1
	Fn227(m, t)
	a = m.M
	b = m.StepsLeft
	goto bW
bX:
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
	goto c
bO:
	m.StepsLeft = b - 1
	Fn1059(m, fF)
	a = m.M
	b = m.StepsLeft
	goto bP
bQ:
	if guarded && uint64(r+32) >= m.MaxMem || !guarded && uint64(r+32)|(m.MemSize.Load()-uint64(r+32+8)) >= 1<<48 {
		panic(oob{})
	}
	j3 = *(*int64)(unsafe.Add(a, uint64(r+32)))
	bo = j3 + 232
	if guarded && uint64(bo) >= m.MaxMem || !guarded && uint64(bo)|(m.MemSize.Load()-uint64(bo+8)) >= 1<<48 {
		panic(oob{})
	}
	j4 = *(*int64)(unsafe.Add(a, uint64(bo)))
	*(*int64)(unsafe.Add(a, uint64(bo))) = j4 + 1
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn227(m, t)
	a = m.M
	b = m.StepsLeft
	goto bT
bU:
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
	goto c
bd:
	m.StepsLeft = b - 1
	s = Fn916(m, i)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(s+60) >= m.MaxMem || !guarded && uint64(s+60)|(m.MemSize.Load()-uint64(s+60+4)) >= 1<<48 {
		panic(oob{})
	}
	on = *(*int32)(unsafe.Add(a, uint64(s+60)))
	if on != 0 {
		goto bY
	}
bZ:
	goto be
bY:
	if !guarded && uint64(s+128)|(m.MemSize.Load()-uint64(s+128+2)) >= 1<<48 {
		panic(oob{})
	}
	oo = int32(*(*uint16)(unsafe.Add(a, uint64(s+128))))
	if oo&456 == 0 {
		goto b0
	}
b1:
	cF = *(*int64)(unsafe.Add(a, uint64(s+88)))
	if guarded && uint64(cF+248) >= m.MaxMem || !guarded && uint64(cF+248)|(m.MemSize.Load()-uint64(cF+248+8)) >= 1<<48 {
		panic(oob{})
	}
	j8 = *(*int64)(unsafe.Add(a, uint64(cF+248)))
	*(*int32)(unsafe.Add(a, uint64(s+60))) = 0
	if guarded && uint64(s+40) >= m.MaxMem || !guarded && uint64(s+40)|(m.MemSize.Load()-uint64(s+40+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(s+40))) = j8
	goto bZ
b0:
	j7 = *(*int64)(unsafe.Add(a, uint64(s+96)))
	bp = j7 + 36
	if guarded && uint64(bp) >= m.MaxMem || !guarded && uint64(bp)|(m.MemSize.Load()-uint64(bp+4)) >= 1<<48 {
		panic(oob{})
	}
	op = *(*int32)(unsafe.Add(a, uint64(bp)))
	*(*int32)(unsafe.Add(a, uint64(bp))) = op + 1
	goto b1
bf:
	kb = 2199912
	bs = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, _consts[43])) = br
	*(*int64)(unsafe.Add(a, uint64(k+24))) = bs
	*(*int64)(unsafe.Add(a, uint64(br))) = 2199904
	if guarded && uint64(bs) >= m.MaxMem || !guarded && uint64(bs)|(m.MemSize.Load()-uint64(bs+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bs))) = br
	goto bg
bh:
	kd = *(*int64)(unsafe.Add(a, uint64(k+24)))
	if an == kd {
		goto t
	}
	goto bi
bj:
	os = int32(*(*uint16)(unsafe.Add(a, _consts[1])))
	if os&1 == 0 {
		goto i
	}
	goto bk
bl:
	ia = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[8])), base.Ui32(int32(65536))))
	ib = int32(uint32(ia) >> 16)
	if ib == ia&65535 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn226(m, fL, ib)
	a = m.M
	b = m.StepsLeft
	goto v
bm:
	ov = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[8])), base.Ui32(cm), base.Ui32(cm+65536)))
	if ov == cm {
		goto v
	}
	goto bn
bo:
	kg = 0
	ox = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[8]), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[9]) {
		panic(oob{})
	}
	oy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[10]))))
	if oy != 0 {
		goto b2
	}
b3:
	cH = m.G3
	if guarded && uint64(cH) >= m.MaxMem || !guarded && uint64(cH)|(m.MemSize.Load()-uint64(cH+4)) >= 1<<48 {
		panic(oob{})
	}
	oz = *(*int32)(unsafe.Add(a, uint64(cH)))
	if oz != 0 {
		goto b4
	}
	m.G2 = 1
b5:
	eV = 0
	goto af
b2:
	m.StepsLeft = b - 1
	Fn227(m, 2199168)
	a = m.M
	b = m.StepsLeft
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
	goto b5
bp:
	oB = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if oB == 0 {
		goto b6
	}
b7:
	ki = 2199168
	kj = 0
	oD = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[8]), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[9]) {
		panic(oob{})
	}
	oE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[10]))))
	if oE != 0 {
		goto b8
	}
b9:
	cI = m.G3
	if guarded && uint64(cI) >= m.MaxMem || !guarded && uint64(cI)|(m.MemSize.Load()-uint64(cI+4)) >= 1<<48 {
		panic(oob{})
	}
	oF = *(*int32)(unsafe.Add(a, uint64(cI)))
	if oF != 0 {
		goto ca
	}
	m.G2 = 1
cb:
	eV = 0
	goto af
b6:
	oC = 1
	*(*uint8)(unsafe.Add(a, _consts[44])) = uint8(oC)
	fM = 0
	m.StepsLeft = b - 1
	Fn427(m, 187553, 1851, fM, fM)
	a = m.M
	b = m.StepsLeft
	goto b7
b8:
	m.StepsLeft = b - 1
	Fn227(m, ki)
	a = m.M
	b = m.StepsLeft
	goto b9
ca:
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
	goto cb
bq:
	if uint32(eO) < 301 {
		id = eO
		goto bs
	}
	eP = 300
	goto br
bu:
	m.StepsLeft = b - 1
	Fn227(m, 2199168)
	a = m.M
	b = m.StepsLeft
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
	goto bx
by:
	ik = 0
	oU = m.G2
	m.G2 = ik
	aC = m.G1
	if guarded && uint64(aC+12) >= m.MaxMem || !guarded && uint64(aC+12)|(m.MemSize.Load()-uint64(aC+12+4)) >= 1<<48 {
		panic(oob{})
	}
	cM = int64(*(*uint32)(unsafe.Add(a, uint64(aC+12))))
	if guarded && uint64(cM<<3+12018992) >= m.MaxMem || !guarded && uint64(cM<<3+12018992)|(m.MemSize.Load()-uint64(cM<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	bv = *(*int64)(unsafe.Add(a, uint64(cM<<3+12018992)))
	if guarded && uint64(bv+122336) >= m.MaxMem || !guarded && uint64(bv+122336)|(m.MemSize.Load()-uint64(bv+122336+8)) >= 1<<48 {
		panic(oob{})
	}
	eg = *(*int64)(unsafe.Add(a, uint64(bv+122336)))
	m.StepsLeft = b - 1
	Fn1532(m, eg)
	a = m.M
	b = m.StepsLeft
	kx = *(*int64)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	oV = Fn1772(m, eg, bv+122304, (kx+7)&-4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1536(m, eg, base.I64_extend_i32_u(oU))
	a = m.M
	b = m.StepsLeft
	if oV == ik {
		goto l
	}
	fU = *(*int64)(unsafe.Add(a, _consts[45]))
	if aC != fU {
		goto ah
	}
	bw = aC + 8
	if guarded && uint64(bw) >= m.MaxMem || !guarded && uint64(bw)|(m.MemSize.Load()-uint64(bw+4)) >= 1<<48 {
		panic(oob{})
	}
	oW = *(*int32)(unsafe.Add(a, uint64(bw)))
	if oW&251658240 != 0 {
		goto ah
	}
	oX = *(*int32)(unsafe.Add(a, uint64(bw)))
	if oX&256 == 0 {
		goto l
	}
ah:
	oY = int32(*(*uint16)(unsafe.Add(a, _consts[1])))
	if fU == 0 {
		goto l
	}
	if oY&65535 == 0 {
		goto l
	}
	ky = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, _consts[46])) = ky
	kz = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, _consts[47])) = kz
	m.StepsLeft = b - 1
	Fn1383(m, 2199896)
	a = m.M
	b = m.StepsLeft
l:
	goto bz
bA:
	f = fV
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	im = 0
	m.G2 = im
	o0 = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if o0 == im {
		goto cd
	}
	co = *(*int32)(unsafe.Add(a, _consts[48]))
	if int32(uint32(co)>>16) == co&65535 {
		goto ce
	}
cf:
	fX = 2200256
	d3 = 1
	ap = 0
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn167(m)
	a = m.M
	b = m.StepsLeft
	if d3&255 != 0 {
		aE = ap
		goto d
	}
	pe = m.G2
	if pe != 1 {
		goto ai
	}
	m.StepsLeft = b - 1
	kG = Fn160(m)
	a = m.M
	b = m.StepsLeft
	if kG != 0 {
		goto ai
	}
	m.G2 = 0
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
ai:
	m.StepsLeft = b - 1
	fY = Fn256(m)
	a = m.M
	b = m.StepsLeft
	if d3 == 256 {
		goto ch
	}
	iq = *(*int32)(unsafe.Add(a, _consts[49]))
	if iq == 0 {
		aE = ap
		goto d
	}
	if uint64(fY-ap) < uint64(base.I64_extend_i32_u(iq)*1000) {
		aE = ap
		goto d
	}
	cP = m.G1
	if guarded && uint64(cP+12) >= m.MaxMem || !guarded && uint64(cP+12)|(m.MemSize.Load()-uint64(cP+12+4)) >= 1<<48 {
		panic(oob{})
	}
	cQ = int64(*(*uint32)(unsafe.Add(a, uint64(cP+12))))
	if guarded && uint64(cQ<<3+12018992) >= m.MaxMem || !guarded && uint64(cQ<<3+12018992)|(m.MemSize.Load()-uint64(cQ<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	kH = *(*int64)(unsafe.Add(a, uint64(cQ<<3+12018992)))
	Q = m.G3
	if guarded && uint64(Q) >= m.MaxMem || !guarded && uint64(Q)|(m.MemSize.Load()-uint64(Q+4)) >= 1<<48 {
		panic(oob{})
	}
	pf = *(*int32)(unsafe.Add(a, uint64(Q)))
	if pf&134217728 != 0 {
		goto ci
	}
cj:
	by = kH + 90576
	kI = 0
	if guarded && uint64(by) >= m.MaxMem || !guarded && uint64(by)|(m.MemSize.Load()-uint64(by+8)) >= 1<<48 {
		panic(oob{})
	}
	atomic.StoreUint64((*uint64)(unsafe.Add(a, uint64(by))), uint64(fX))
	ph = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[10])), base.Ui32(int32(1))))
	ir = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[48]))))
	if int32(uint32(ir)>>16) == ir&65535 {
		goto z
	}
	eS = *(*int32)(unsafe.Add(a, uint64(Q)))
	if eS&201326592 != 0 {
		goto z
	}
	pi = m.G2
	if pi == 1 {
		goto ck
	}
	is = 0
cl:
	if is != 0 {
		goto z
	}
	kJ = int64(*(*uint32)(unsafe.Add(a, _consts[50])))
	pj = base.AtomicWait32_m64(m, Q, int64(0), eS, kJ*1000)
z:
	kK = 0
	pk = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, _consts[10])), base.Ui32(int32(1))))
	atomic.StoreUint64((*uint64)(unsafe.Add(a, uint64(by))), uint64(kK))
	pl = *(*int32)(unsafe.Add(a, uint64(Q)))
	if pl&134217728 == 0 {
		aE = ap
		goto d
	}
	pm = int32(base.AtomicRmwAndU32((*uint32)(unsafe.Add(a, uint64(Q))), base.Ui32(int32(-134217729))))
	aE = ap
d:
	cp = *(*int32)(unsafe.Add(a, _consts[48]))
	if int32(uint32(cp)>>16) == cp&65535 {
		goto cm
	}
cn:
	po = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if po != 0 {
		d3 = d3 + 1
		ap = aE
		goto cg
	}
	it = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[48])), base.Ui32(int32(65536))))
	iu = int32(uint32(it) >> 16)
	if iu == it&65535 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn226(m, fX, iu)
	a = m.M
	b = m.StepsLeft
e:
	m.StepsLeft = b - 1
	Fn1532(m, f)
	a = m.M
	b = m.StepsLeft
	bz = f + 48
	if guarded && uint64(bz) >= m.MaxMem || !guarded && uint64(bz)|(m.MemSize.Load()-uint64(bz+8)) >= 1<<48 {
		panic(oob{})
	}
	fZ = *(*int64)(unsafe.Add(a, uint64(bz)))
	if !guarded && uint64(f+56)|(m.MemSize.Load()-uint64(f+56+8)) >= 1<<48 {
		panic(oob{})
	}
	eh = *(*int64)(unsafe.Add(a, uint64(f+56)))
	if fZ != eh {
		goto aj
	}
	if !guarded && uint64(f+130)|(m.MemSize.Load()-uint64(f+130+1)) >= 1<<48 {
		panic(oob{})
	}
	pp = int32(*(*uint8)(unsafe.Add(a, uint64(f+130))))
	if pp != 0 {
		goto aj
	}
	kL = 0
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+2)) >= 1<<48 {
		panic(oob{})
	}
	pq = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(f)), 65535, base.Ui32(int32(1))))
	pr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[10]))))
	if pr != 0 {
		goto co
	}
cp:
	kM = 0
	ps = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[48]), 65535, base.Ui32(int32(1))))
	pt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[10]))))
	if pt != 0 {
		goto cq
	}
cr:
	cR = m.G3
	if guarded && uint64(cR) >= m.MaxMem || !guarded && uint64(cR)|(m.MemSize.Load()-uint64(cR+4)) >= 1<<48 {
		panic(oob{})
	}
	pu = *(*int32)(unsafe.Add(a, uint64(cR)))
	if pu != 0 {
		goto cs
	}
	m.G2 = 1
A:
	f1 = 640
	f2 = f + f1
	iv = *(*int32)(unsafe.Add(a, _consts[37]))
	if uint64(f2) < uint64(base.I64_extend_i32_s(iv)*f1+2199168) {
		f = f2
		goto cc
	}
	cq = iv
	goto bB
cd:
	in = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[48])), base.Ui32(int32(65536))))
	d1 = int32(uint32(in) >> 16)
	if d1 == in&65535 {
		goto e
	}
	kA = 2200256
	o1 = *(*int32)(unsafe.Add(a, _consts[48]))
	if o1&65535 != d1 {
		goto ct
	}
cu:
	goto e
ct:
	ao = 0
	d2 = 1
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn167(m)
	a = m.M
	b = m.StepsLeft
	if d2&255 != 0 {
		aD = ao
		goto f
	}
	o2 = m.G2
	if o2 != 1 {
		goto ak
	}
	m.StepsLeft = b - 1
	kB = Fn160(m)
	a = m.M
	b = m.StepsLeft
	if kB != 0 {
		goto ak
	}
	m.G2 = 0
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
ak:
	m.StepsLeft = b - 1
	fW = Fn256(m)
	a = m.M
	b = m.StepsLeft
	if d2 == 256 {
		goto cw
	}
	io = *(*int32)(unsafe.Add(a, _consts[49]))
	if io == 0 {
		aD = ao
		goto f
	}
	if uint64(fW-ao) < uint64(base.I64_extend_i32_u(io)*1000) {
		aD = ao
		goto f
	}
	cN = m.G1
	if guarded && uint64(cN+12) >= m.MaxMem || !guarded && uint64(cN+12)|(m.MemSize.Load()-uint64(cN+12+4)) >= 1<<48 {
		panic(oob{})
	}
	cO = int64(*(*uint32)(unsafe.Add(a, uint64(cN+12))))
	if guarded && uint64(cO<<3+12018992) >= m.MaxMem || !guarded && uint64(cO<<3+12018992)|(m.MemSize.Load()-uint64(cO<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	kC = *(*int64)(unsafe.Add(a, uint64(cO<<3+12018992)))
	P = m.G3
	if guarded && uint64(P) >= m.MaxMem || !guarded && uint64(P)|(m.MemSize.Load()-uint64(P+4)) >= 1<<48 {
		panic(oob{})
	}
	o3 = *(*int32)(unsafe.Add(a, uint64(P)))
	if o3&134217728 != 0 {
		goto cx
	}
cy:
	bx = kC + 90576
	kD = 0
	if guarded && uint64(bx) >= m.MaxMem || !guarded && uint64(bx)|(m.MemSize.Load()-uint64(bx+8)) >= 1<<48 {
		panic(oob{})
	}
	atomic.StoreUint64((*uint64)(unsafe.Add(a, uint64(bx))), uint64(kA))
	o5 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[10])), base.Ui32(int32(1))))
	o6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[48]))))
	if d1 == o6&65535 {
		goto B
	}
	eR = *(*int32)(unsafe.Add(a, uint64(P)))
	if eR&201326592 != 0 {
		goto B
	}
	o7 = m.G2
	if o7 == 1 {
		goto cz
	}
	ip = 0
cA:
	if ip != 0 {
		goto B
	}
	kE = int64(*(*uint32)(unsafe.Add(a, _consts[50])))
	o8 = base.AtomicWait32_m64(m, P, int64(0), eR, kE*1000)
B:
	kF = 0
	o9 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, _consts[10])), base.Ui32(int32(1))))
	atomic.StoreUint64((*uint64)(unsafe.Add(a, uint64(bx))), uint64(kF))
	pa = *(*int32)(unsafe.Add(a, uint64(P)))
	if pa&134217728 == 0 {
		aD = ao
		goto f
	}
	pb = int32(base.AtomicRmwAndU32((*uint32)(unsafe.Add(a, uint64(P))), base.Ui32(int32(-134217729))))
	aD = ao
f:
	pc = *(*int32)(unsafe.Add(a, _consts[48]))
	if d1 != pc&65535 {
		ao = aD
		d2 = d2 + 1
		goto cv
	}
	goto cu
cw:
	aD = fW
	goto f
cx:
	o4 = int32(base.AtomicRmwAndU32((*uint32)(unsafe.Add(a, uint64(P))), base.Ui32(int32(-134217729))))
	goto cy
cz:
	ip = eR
	goto cA
ce:
	pd = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[48])), base.Ui32(co), base.Ui32(co+65536)))
	if pd == co {
		goto e
	}
	goto cf
ch:
	aE = fY
	goto d
ci:
	pg = int32(base.AtomicRmwAndU32((*uint32)(unsafe.Add(a, uint64(Q))), base.Ui32(int32(-134217729))))
	goto cj
ck:
	is = eS
	goto cl
cm:
	pn = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[48])), base.Ui32(cp), base.Ui32(cp+65536)))
	if pn == cp {
		goto e
	}
	goto cn
aj:
	*(*int64)(unsafe.Add(a, uint64(bz))) = eh
	if fZ != 0 {
		goto m
	}
	if eh == 0 {
		goto m
	}
	if !guarded && uint64(f+130)|(m.MemSize.Load()-uint64(f+130+1)) >= 1<<48 {
		panic(oob{})
	}
	pv = int32(*(*uint8)(unsafe.Add(a, uint64(f+130))))
	if pv != 0 {
		goto m
	}
	R = f
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(R+136) >= m.MaxMem || !guarded && uint64(R+136)|(m.MemSize.Load()-uint64(R+136+8)) >= 1<<48 {
		panic(oob{})
	}
	S = *(*int64)(unsafe.Add(a, uint64(R+136)))
	if S == 0 {
		goto m
	}
	if guarded && uint64(R+112) >= m.MaxMem || !guarded && uint64(R+112)|(m.MemSize.Load()-uint64(R+112+8)) >= 1<<48 {
		panic(oob{})
	}
	kN = *(*int64)(unsafe.Add(a, uint64(R+112)))
	m.StepsLeft = b - 1
	Fn1532(m, S)
	a = m.M
	b = m.StepsLeft
	bA = S + 48
	if guarded && uint64(bA) >= m.MaxMem || !guarded && uint64(bA)|(m.MemSize.Load()-uint64(bA+8)) >= 1<<48 {
		panic(oob{})
	}
	f0 = *(*int64)(unsafe.Add(a, uint64(bA)))
	*(*int64)(unsafe.Add(a, uint64(bA))) = kN | f0
	kO = 0
	if guarded && uint64(S) >= m.MaxMem || !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+2)) >= 1<<48 {
		panic(oob{})
	}
	pw = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(S)), 65535, base.Ui32(int32(1))))
	px = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[10]))))
	if px != 0 {
		goto cC
	}
cD:
	if f0 == 0 {
		R = S
		goto cB
	}
m:
	cS = f + 130
	if !guarded && uint64(cS)|(m.MemSize.Load()-uint64(cS+1)) >= 1<<48 {
		panic(oob{})
	}
	py = int32(*(*uint8)(unsafe.Add(a, uint64(cS))))
	if py == 1 {
		goto cE
	}
cF:
	kP = 0
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+2)) >= 1<<48 {
		panic(oob{})
	}
	pA = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(f)), 65535, base.Ui32(int32(1))))
	pB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[10]))))
	if pB != 0 {
		goto cG
	}
cH:
	kQ = 0
	pC = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[48]), 65535, base.Ui32(int32(1))))
	pD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[10]))))
	if pD != 0 {
		goto cI
	}
cJ:
	cT = m.G3
	if guarded && uint64(cT) >= m.MaxMem || !guarded && uint64(cT)|(m.MemSize.Load()-uint64(cT+4)) >= 1<<48 {
		panic(oob{})
	}
	pE = *(*int32)(unsafe.Add(a, uint64(cT)))
	if pE != 0 {
		goto cK
	}
	m.G2 = 1
	goto A
co:
	m.StepsLeft = b - 1
	Fn227(m, f)
	a = m.M
	b = m.StepsLeft
	goto cp
cq:
	m.StepsLeft = b - 1
	Fn227(m, 2200256)
	a = m.M
	b = m.StepsLeft
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
	goto A
cC:
	m.StepsLeft = b - 1
	Fn227(m, S)
	a = m.M
	b = m.StepsLeft
	goto cD
cE:
	pz = 0
	*(*uint8)(unsafe.Add(a, uint64(cS))) = uint8(pz)
	goto cF
cG:
	m.StepsLeft = b - 1
	Fn227(m, f)
	a = m.M
	b = m.StepsLeft
	goto cH
cI:
	m.StepsLeft = b - 1
	Fn227(m, 2200256)
	a = m.M
	b = m.StepsLeft
	goto cJ
cK:
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
	goto A
bC:
	iw = 0
	goto bD
bE:
	d = 2199168
	ix = cr
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = *(*int32)(unsafe.Add(a, _consts[38]))
	bC = *(*int64)(unsafe.Add(a, _consts[41]))
	if bC != 0 {
		goto cM
	}
	iy = 0
cN:
	if eU <= 0 {
		goto al
	}
	if iy != 0 {
		goto al
	}
	kU = *(*int64)(unsafe.Add(a, _consts[17]))
	kV = base.I64_rem_u_s(int64(uint64(kU)>>2), base.I64_extend_i32_s(eU*ix*3))
	if kV == 0 {
		cV = m.G1
		if guarded && uint64(cV+24) >= m.MaxMem || !guarded && uint64(cV+24)|(m.MemSize.Load()-uint64(cV+24+4)) >= 1<<48 {
			panic(oob{})
		}
		*(*int32)(unsafe.Add(a, uint64(cV+24))) = 1026
		m.StepsLeft = b - 1
		kW = Fn1949(m, base.I64_extend_i32_u(eU))
		a = m.M
		b = m.StepsLeft
	}
al:
	iz = 0
	iA = m.G2
	m.G2 = iz
	pJ = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if pJ == iz {
		goto cO
	}
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+4)) >= 1<<48 {
		panic(oob{})
	}
	cs = *(*int32)(unsafe.Add(a, uint64(d)))
	if int32(uint32(cs)>>16) == cs&65535 {
		goto cP
	}
cQ:
	m.StepsLeft = b - 1
	Fn228(m, d)
	a = m.M
	b = m.StepsLeft
am:
	ei = base.I64_extend_i32_u(iA)
cR:
	cW = m.G1
	if guarded && uint64(cW+12) >= m.MaxMem || !guarded && uint64(cW+12)|(m.MemSize.Load()-uint64(cW+12+4)) >= 1<<48 {
		panic(oob{})
	}
	cX = int64(*(*uint32)(unsafe.Add(a, uint64(cW+12))))
	if guarded && uint64(cX<<3+12018992) >= m.MaxMem || !guarded && uint64(cX<<3+12018992)|(m.MemSize.Load()-uint64(cX<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	bD = *(*int64)(unsafe.Add(a, uint64(cX<<3+12018992)))
	aF = d + 32
	if guarded && uint64(aF) >= m.MaxMem || !guarded && uint64(aF)|(m.MemSize.Load()-uint64(aF+8)) >= 1<<48 {
		panic(oob{})
	}
	kX = *(*int64)(unsafe.Add(a, uint64(aF)))
	if kX == 0 {
		goto an
	}
	pL = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if pL != 0 {
		goto an
	}
	pM = 1
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(pM)
	f4 = 0
	m.StepsLeft = b - 1
	Fn427(m, 190150, 1085, f4, f4)
	a = m.M
	b = m.StepsLeft
an:
	if !guarded && uint64(d+48)|(m.MemSize.Load()-uint64(d+48+8)) >= 1<<48 {
		panic(oob{})
	}
	f5 = *(*int64)(unsafe.Add(a, uint64(d+48)))
	*(*int64)(unsafe.Add(a, uint64(aF))) = f5
	bE = d + 8
	kY = *(*int64)(unsafe.Add(a, _consts[17]))
	if guarded && uint64(bE) >= m.MaxMem || !guarded && uint64(bE)|(m.MemSize.Load()-uint64(bE+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bE))) = kY
	if guarded && uint64(bD+122336) >= m.MaxMem || !guarded && uint64(bD+122336)|(m.MemSize.Load()-uint64(bD+122336+8)) >= 1<<48 {
		panic(oob{})
	}
	kZ = *(*int64)(unsafe.Add(a, uint64(bD+122336)))
	if kZ == d {
		goto cS
	}
	f6 = f5
cT:
	if !guarded && uint64(d+56)|(m.MemSize.Load()-uint64(d+56+8)) >= 1<<48 {
		panic(oob{})
	}
	k1 = *(*int64)(unsafe.Add(a, uint64(d+56)))
	bF = f6 & (k1 ^ -1)
	*(*int64)(unsafe.Add(a, uint64(d+40))) = bF
	if bF == 0 {
		goto cU
	}
cV:
	if !guarded && uint64(d+129)|(m.MemSize.Load()-uint64(d+129+1)) >= 1<<48 {
		panic(oob{})
	}
	pP = int32(*(*uint8)(unsafe.Add(a, uint64(d+129))))
	pQ = *(*int32)(unsafe.Add(a, _consts[36]))
	if pP != pQ-1 {
		goto ao
	}
	k2 = *(*int64)(unsafe.Add(a, uint64(bE)))
	ej = 0
	f7 = d + 32
	f8 = *(*int64)(unsafe.Add(a, uint64(f7)))
	if base.B2i32(f8&bF == ej)&base.B2i32(bF != ej) != 0 {
		ep = d
		eq = ei
		goto C
	}
	ek = bF
	F = d
	aG = ei
	cY = f8
	G = f7
	el = ej
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = F + 8
	if guarded && uint64(bG) >= m.MaxMem || !guarded && uint64(bG)|(m.MemSize.Load()-uint64(bG+8)) >= 1<<48 {
		panic(oob{})
	}
	k3 = *(*int64)(unsafe.Add(a, uint64(bG)))
	if k3 != k2 {
		ep = F
		eq = aG
		goto C
	}
	if el == 0 {
		em = cY
		goto aq
	}
	pR = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if pR != 0 {
		em = cY
		goto aq
	}
	pS = 1
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(pS)
	f9 = 0
	m.StepsLeft = b - 1
	Fn427(m, 187553, 2414, f9, f9)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(G) >= m.MaxMem || !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+8)) >= 1<<48 {
		panic(oob{})
	}
	k4 = *(*int64)(unsafe.Add(a, uint64(G)))
	em = k4
aq:
	ga = em & (ek ^ -1)
	if guarded && uint64(G) >= m.MaxMem || !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(G))) = ga
	if ga != 0 {
		goto cW
	}
	k5 = *(*int64)(unsafe.Add(a, uint64(bG)))
	if !guarded && uint64(F+24)|(m.MemSize.Load()-uint64(F+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(F+24))) = k5
	cZ = F + 136
	if !guarded && uint64(cZ)|(m.MemSize.Load()-uint64(cZ+8)) >= 1<<48 {
		panic(oob{})
	}
	k6 = *(*int64)(unsafe.Add(a, uint64(cZ)))
	if k6 != 0 {
		goto cX
	}
	k7 = *(*int64)(unsafe.Add(a, _consts[17]))
	if k7&3 != 0 {
		goto ar
	}
	pT = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if pT != 0 {
		goto ar
	}
	pU = 1
	*(*uint8)(unsafe.Add(a, _consts[53])) = uint8(pU)
	gc = 0
	m.StepsLeft = b - 1
	Fn427(m, 187553, 2374, gc, gc)
	a = m.M
	b = m.StepsLeft
ar:
	k8 = 2199920
	pV = int32(*(*uint16)(unsafe.Add(a, _consts[1])))
	pW = pV | 2
	*(*uint16)(unsafe.Add(a, _consts[1])) = uint16(pW)
	m.StepsLeft = b - 1
	Fn1536(m, 2199168, aG)
	a = m.M
	b = m.StepsLeft
	gd = *(*int64)(unsafe.Add(a, _consts[45]))
	ge = m.G1
	if gd != ge {
		goto as
	}
	bI = ge + 8
	if guarded && uint64(bI) >= m.MaxMem || !guarded && uint64(bI)|(m.MemSize.Load()-uint64(bI+4)) >= 1<<48 {
		panic(oob{})
	}
	pX = *(*int32)(unsafe.Add(a, uint64(bI)))
	if pX&251658240 != 0 {
		goto as
	}
	pY = *(*int32)(unsafe.Add(a, uint64(bI)))
	if pY&256 == 0 {
		goto b
	}
as:
	pZ = int32(*(*uint16)(unsafe.Add(a, _consts[1])))
	if pZ == 0 {
		goto b
	}
	if gd == 0 {
		goto b
	}
	k9 = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, _consts[46])) = k9
	la = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, _consts[47])) = la
	m.StepsLeft = b - 1
	Fn1383(m, 2199896)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b - 1
	Fn164(m)
	a = m.M
	b = m.StepsLeft
	T = m.G1
	if guarded && uint64(T+8) >= m.MaxMem || !guarded && uint64(T+8)|(m.MemSize.Load()-uint64(T+8+4)) >= 1<<48 {
		panic(oob{})
	}
	p3 = *(*int32)(unsafe.Add(a, uint64(T+8)))
	if p3 != 0 {
		goto D
	}
	if guarded && uint64(T) >= m.MaxMem || !guarded && uint64(T)|(m.MemSize.Load()-uint64(T+8)) >= 1<<48 {
		panic(oob{})
	}
	lc = *(*int64)(unsafe.Add(a, uint64(T)))
	if lc&16 == 0 {
		goto D
	}
	p4 = m.G2
	if p4 == 0 {
		goto D
	}
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1106(m, 1)
	a = m.M
	b = m.StepsLeft
	ld = *(*int64)(unsafe.Add(a, uint64(T)))
	if ld&16 != 0 {
		goto cY
	}
cZ:
	le = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, _consts[6])) = le
	gf = 640
	gg = d + gf
	iD = *(*int32)(unsafe.Add(a, _consts[37]))
	if uint64(gg) < uint64(base.I64_extend_i32_s(iD)*gf+2199168) {
		d = gg
		ix = iD
		goto cL
	}
	goto bF
cM:
	if guarded && uint64(bC) >= m.MaxMem || !guarded && uint64(bC)|(m.MemSize.Load()-uint64(bC+4)) >= 1<<48 {
		panic(oob{})
	}
	pI = *(*int32)(unsafe.Add(a, uint64(bC)))
	iy = base.B2i32(pI != 0)
	goto cN
cO:
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+4)) >= 1<<48 {
		panic(oob{})
	}
	iB = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(d))), base.Ui32(int32(65536))))
	iC = int32(uint32(iB) >> 16)
	if iC == iB&65535 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn226(m, d, iC)
	a = m.M
	b = m.StepsLeft
	ei = base.I64_extend_i32_u(iA)
	goto cR
cP:
	pK = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint64(d))), base.Ui32(cs), base.Ui32(cs+65536)))
	if pK == cs {
		goto am
	}
	goto cQ
cS:
	m.StepsLeft = b - 1
	pN = Fn1801(m, d, bD+122304)
	a = m.M
	b = m.StepsLeft
	k0 = *(*int64)(unsafe.Add(a, uint64(aF)))
	f6 = k0
	goto cT
ao:
	lb = 0
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+2)) >= 1<<48 {
		panic(oob{})
	}
	p0 = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(d)), 65535, base.Ui32(int32(1))))
	p1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[10]))))
	if p1 != 0 {
		goto c0
	}
c1:
	c1 = m.G3
	if guarded && uint64(c1) >= m.MaxMem || !guarded && uint64(c1)|(m.MemSize.Load()-uint64(c1+4)) >= 1<<48 {
		panic(oob{})
	}
	p2 = *(*int32)(unsafe.Add(a, uint64(c1)))
	if p2 != 0 {
		goto c2
	}
	m.G2 = 1
c3:
	goto b
cU:
	if !guarded && uint64(d+130)|(m.MemSize.Load()-uint64(d+130+1)) >= 1<<48 {
		panic(oob{})
	}
	pO = int32(*(*uint8)(unsafe.Add(a, uint64(d+130))))
	if pO != 1 {
		goto ao
	}
	goto cV
C:
	m.StepsLeft = b - 1
	Fn1536(m, ep, eq)
	a = m.M
	b = m.StepsLeft
	goto b
cW:
	m.StepsLeft = b - 1
	Fn1536(m, F, aG)
	a = m.M
	b = m.StepsLeft
	goto b
cX:
	c0 = *(*int64)(unsafe.Add(a, uint64(F+112)))
	m.StepsLeft = b - 1
	Fn1536(m, F, aG)
	a = m.M
	b = m.StepsLeft
	bH = *(*int64)(unsafe.Add(a, uint64(cZ)))
	m.StepsLeft = b - 1
	en = Fn1533(m, bH)
	a = m.M
	b = m.StepsLeft
	gb = *(*int64)(unsafe.Add(a, uint64(G)))
	aH = bH + 32
	if guarded && uint64(aH) >= m.MaxMem || !guarded && uint64(aH)|(m.MemSize.Load()-uint64(aH+8)) >= 1<<48 {
		panic(oob{})
	}
	eo = *(*int64)(unsafe.Add(a, uint64(aH)))
	if c0 == 0 {
		ek = c0
		F = bH
		aG = en
		cY = eo
		G = aH
		el = gb
		goto ap
	}
	if c0&eo != 0 {
		ek = c0
		F = bH
		aG = en
		cY = eo
		G = aH
		el = gb
		goto ap
	}
	ep = bH
	eq = en
	goto C
c0:
	m.StepsLeft = b - 1
	Fn227(m, d)
	a = m.M
	b = m.StepsLeft
	goto c1
c2:
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
	goto c3
D:
	m.StepsLeft = b - 1
	Fn1797(m)
	a = m.M
	b = m.StepsLeft
	goto cZ
ab:
	m.G2 = iE
	goto bG
bH:
	qg = 0
	*(*uint8)(unsafe.Add(a, uint64(p+122322))) = uint8(qg)
	gl = *(*int64)(unsafe.Add(a, uint64(p+122344)))
	if !guarded && uint64(u+32)|(m.MemSize.Load()-uint64(u+32+8)) >= 1<<48 {
		panic(oob{})
	}
	lk = *(*int64)(unsafe.Add(a, uint64(u+32)))
	if gl&lk == 0 {
		goto c4
	}
	gm = p + 122432
	m.StepsLeft = b - 1
	qh = Fn1825(m, gm)
	a = m.M
	b = m.StepsLeft
	if qh == 0 {
		goto n
	}
	gn = 0
	if guarded && uint64(I) >= m.MaxMem || !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(I)+8)) = gn
	*(*int64)(unsafe.Add(a, uint64(I))) = gn
	ll = *(*int64)(unsafe.Add(a, _consts[17]))
	gp = 7
	gq = -4
	*(*int64)(unsafe.Add(a, uint64(I))) = (ll + gp) & gq
	lm = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint64(I)+8)) = (lm + gp) & gq
	m.StepsLeft = b - 1
	qi = Fn1830(m, gm, I)
	a = m.M
	b = m.StepsLeft
	if qi == 0 {
		goto n
	}
	ln = *(*int64)(unsafe.Add(a, uint64(I)))
	m.StepsLeft = b - 1
	qj = Fn1772(m, u, bK, ln)
	a = m.M
	b = m.StepsLeft
	if qj == 0 {
		goto n
	}
	qk = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if qk != 0 {
		goto n
	}
	ql = 1
	*(*uint8)(unsafe.Add(a, _consts[55])) = uint8(ql)
	gr = 0
	m.StepsLeft = b - 1
	Fn427(m, 187553, 2537, gr, gr)
	a = m.M
	b = m.StepsLeft
n:
	iG = 0
	*(*uint8)(unsafe.Add(a, uint64(p+122621))) = uint8(iG)
	*(*uint8)(unsafe.Add(a, uint64(p+122620))) = uint8(iG)
	lo = *(*int64)(unsafe.Add(a, uint64(u+8)))
	m.StepsLeft = b - 1
	Fn1784(m, gl, u, lo, er)
	a = m.M
	b = m.StepsLeft
	goto ae
c4:
	m.StepsLeft = b - 1
	Fn1536(m, u, er)
	a = m.M
	b = m.StepsLeft
	goto ae
bI:
	iH = 0
	lp = m.G0
	j = lp - 32
	m.G0 = j
	iI = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if iI != 0 {
		goto c5
	}
	iJ = iH
c6:
	gs = j + 16
	lq = *(*int64)(unsafe.Add(a, _consts[12]))
	dd = lq
	eW = iJ
	eX = iI
	eY = iH
	eZ = 1
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eX&255 != 0 {
		goto c7
	}
	aq = dd
c8:
	if eY != 0 {
		goto c9
	}
da:
	lu = 1165696
	lv = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, _consts[13])) = lv + aq
	lw = *(*int64)(unsafe.Add(a, _consts[5]))
	if aq == 0 {
		goto db
	}
	gw = aq * 3
dc:
	*(*int64)(unsafe.Add(a, _consts[56])) = lw + gw
dd:
	qm = 5
	*(*uint16)(unsafe.Add(a, _consts[0])) = uint16(qm)
	iK = 4
	if eW&iK != 0 {
		cu = iK
		goto o
	}
	bf = int32(*(*uint16)(unsafe.Add(a, _consts[1])))
	if bf&2 != 0 {
		cu = bf
		goto o
	}
	lx = *(*int64)(unsafe.Add(a, _consts[14]))
	if lx == 0 {
		cu = bf
		goto o
	}
	if aq == 0 {
		cu = bf
		goto o
	}
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(j)+16)) = gs
	*(*int64)(unsafe.Add(a, uint64(j)+8)) = 0
	if !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(j)+24)) = gs
	gx = 2199896
	m.StepsLeft = b - 1
	ly = Fn1533(m, gx)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	*(*int64)(unsafe.Add(a, uint64(j+8))) = bM
	bN = j + 16
	lz = *(*int64)(unsafe.Add(a, uint64(bN)))
	if lz == bN {
		goto de
	}
df:
	if guarded && uint64(bM+24) >= m.MaxMem || !guarded && uint64(bM+24)|(m.MemSize.Load()-uint64(bM+24+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(bM+24))) = 1026
	m.StepsLeft = b - 1
	Fn1536(m, gx, ly)
	a = m.M
	b = m.StepsLeft
	if bf&4 != 0 {
		ct = bf
		goto p
	}
	es = aq
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = int32(*(*uint16)(unsafe.Add(a, _consts[1])))
	if bg&2 != 0 {
		ct = bg
		goto p
	}
	gy = *(*int64)(unsafe.Add(a, _consts[14]))
	if gy == 0 {
		ct = bg
		goto p
	}
	if es|gy == 0 {
		goto dh
	}
	aI = es
di:
	if aI == 0 {
		ct = bg
		goto p
	}
	gz = m.G0
	n = gz + -64
	m.G0 = n
	gA = 9223372036854775807
	if aI == gA {
		goto dj
	}
	ar = 0
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+56)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(n)+48)) = ar
	*(*int64)(unsafe.Add(a, uint64(n)+40)) = ar
	*(*int64)(unsafe.Add(a, uint64(n)+32)) = ar
	*(*int64)(unsafe.Add(a, uint64(n)+24)) = ar
	*(*int64)(unsafe.Add(a, uint64(n)+16)) = ar
	if aI < ar {
		goto dk
	}
	lB = 1165696
	lC = *(*int64)(unsafe.Add(a, _consts[5]))
	lD = m.G1
	if !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+64)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(n)+56)) = lD
	et = gz + -48
	m.StepsLeft = b - 1
	Fn1894(m, et, 1213, 0)
	a = m.M
	b = m.StepsLeft
	gB = aI + lC
	*(*int64)(unsafe.Add(a, uint64(n)+32)) = gB
	m.StepsLeft = b - 1
	Fn1901(m, et)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1085(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	qn = Fn1905(m, et)
	a = m.M
	b = m.StepsLeft
	lE = *(*int64)(unsafe.Add(a, _consts[5]))
	gC = gB - lE
	gD = 0
	if gD < gC {
		goto dl
	}
	gE = gD
dm:
	eu = gE
au:
	m.G0 = n - -64
	gF = 2199896
	m.StepsLeft = b - 1
	lF = Fn1533(m, gF)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	*(*int64)(unsafe.Add(a, uint64(j+8))) = bP
	bQ = j + 16
	lG = *(*int64)(unsafe.Add(a, uint64(bQ)))
	if lG == bQ {
		goto dn
	}
do:
	if guarded && uint64(bP+24) >= m.MaxMem || !guarded && uint64(bP+24)|(m.MemSize.Load()-uint64(bP+24+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(bP+24))) = 1026
	m.StepsLeft = b - 1
	Fn1536(m, gF, lF)
	a = m.M
	b = m.StepsLeft
	if bg&4 == 0 {
		es = eu
		goto dg
	}
	ct = bg
p:
	gG = 2199896
	df = m.G1
	if guarded && uint64(df+24) >= m.MaxMem || !guarded && uint64(df+24)|(m.MemSize.Load()-uint64(df+24+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(df+24))) = 0
	as = j + 16
	lI = *(*int64)(unsafe.Add(a, uint64(as)))
	if as == lI {
		goto dp
	}
dq:
	m.StepsLeft = b - 1
	lK = Fn1533(m, gG)
	a = m.M
	b = m.StepsLeft
	bS = *(*int64)(unsafe.Add(a, uint64(as)))
	gH = j + 24
	bT = *(*int64)(unsafe.Add(a, uint64(gH)))
	if guarded && uint64(bS+8) >= m.MaxMem || !guarded && uint64(bS+8)|(m.MemSize.Load()-uint64(bS+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bS+8))) = bT
	if guarded && uint64(bT) >= m.MaxMem || !guarded && uint64(bT)|(m.MemSize.Load()-uint64(bT+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bT))) = bS
	*(*int64)(unsafe.Add(a, uint64(as))) = as
	*(*int64)(unsafe.Add(a, uint64(gH))) = as
	m.StepsLeft = b - 1
	Fn1536(m, gG, lK)
	a = m.M
	b = m.StepsLeft
dr:
	cu = ct
o:
	qo = 6
	*(*uint16)(unsafe.Add(a, _consts[0])) = uint16(qo)
	lL = *(*int64)(unsafe.Add(a, _consts[14]))
	if lL != 0 {
		goto ds
	}
	m.G0 = j + 32
	rE = 7
	*(*uint16)(unsafe.Add(a, _consts[0])) = uint16(rE)
	d5 = 0
	mv = m.G0
	l = mv - 32
	m.G0 = l
	mw = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, _consts[6])) = mw
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l)+8)) = 0
	hb = 2199168
	m.G2 = d5
	rF = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if rF == d5 {
		goto dt
	}
	cx = *(*int32)(unsafe.Add(a, _consts[8]))
	if int32(uint32(cx)>>16) == cx&65535 {
		goto du
	}
dv:
	m.StepsLeft = b - 1
	Fn228(m, hb)
	a = m.M
	b = m.StepsLeft
E:
	hc = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, _consts[57])) = hc
	mx = *(*int64)(unsafe.Add(a, _consts[18]))
	hd = hc - mx
	my = *(*int64)(unsafe.Add(a, _consts[58]))
	if uint64(my) < uint64(hd) {
		goto dw
	}
dx:
	he = *(*int64)(unsafe.Add(a, _consts[35]))
	if he == 0 {
		goto av
	}
	mz = *(*int64)(unsafe.Add(a, _consts[34]))
	if he != mz {
		goto av
	}
	eF = *(*int64)(unsafe.Add(a, _consts[34]))
	if eF&3 != 0 {
		eG = eF
		goto aw
	}
	rH = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if rH != 0 {
		eG = eF
		goto aw
	}
	rI = 1
	*(*uint8)(unsafe.Add(a, _consts[59])) = uint8(rI)
	hf = 0
	m.StepsLeft = b - 1
	Fn427(m, 189910, 120, hf, hf)
	a = m.M
	b = m.StepsLeft
	mA = *(*int64)(unsafe.Add(a, _consts[34]))
	eG = mA
aw:
	*(*int64)(unsafe.Add(a, _consts[34])) = eG | 3 + 1
	hg = 0
	*(*int64)(unsafe.Add(a, _consts[60])) = hg
	*(*int64)(unsafe.Add(a, _consts[35])) = hg
dy:
	mB = 0
	rJ = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[8]), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[9]) {
		panic(oob{})
	}
	rK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[10]))))
	if rK != 0 {
		goto dz
	}
dA:
	dw = m.G3
	if guarded && uint64(dw) >= m.MaxMem || !guarded && uint64(dw)|(m.MemSize.Load()-uint64(dw+4)) >= 1<<48 {
		panic(oob{})
	}
	rL = *(*int32)(unsafe.Add(a, uint64(dw)))
	if rL != 0 {
		goto dB
	}
	m.G2 = 1
dC:
	mC = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint64(l)+8)) = mC
	hh = *(*int64)(unsafe.Add(a, uint64(l)+8))
	if hh&3 != 0 {
		goto ax
	}
	rM = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if rM != 0 {
		goto ax
	}
	rN = 1
	*(*uint8)(unsafe.Add(a, _consts[59])) = uint8(rN)
	hi = 0
	m.StepsLeft = b - 1
	Fn427(m, 189910, 120, hi, hi)
	a = m.M
	b = m.StepsLeft
ax:
	*(*int64)(unsafe.Add(a, uint64(l)+8)) = hh | 3 + 1
	mD = int64(*(*int32)(unsafe.Add(a, _consts[37])))
	hj = 2199168
	if uint64(hj) < uint64(mD*640+hj) {
		goto dD
	}
	jG = d5
dE:
	hu = 2199168
	jH = 0
	m.G2 = jH
	sa = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if sa == jH {
		goto dF
	}
	cz = *(*int32)(unsafe.Add(a, _consts[8]))
	if int32(uint32(cz)>>16) == cz&65535 {
		goto dG
	}
dH:
	m.StepsLeft = b - 1
	Fn228(m, hu)
	a = m.M
	b = m.StepsLeft
F:
	eJ = *(*int64)(unsafe.Add(a, _consts[17]))
	if eJ&3 != 0 {
		eK = eJ
		goto ay
	}
	sc = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if sc != 0 {
		eK = eJ
		goto ay
	}
	sd = 1
	*(*uint8)(unsafe.Add(a, _consts[59])) = uint8(sd)
	hv = 0
	m.StepsLeft = b - 1
	Fn427(m, 189910, 120, hv, hv)
	a = m.M
	b = m.StepsLeft
	mQ = *(*int64)(unsafe.Add(a, _consts[17]))
	eK = mQ
ay:
	b3 = 3
	*(*int64)(unsafe.Add(a, _consts[17])) = eK | b3 + 1
	d8 = 0
	*(*uint16)(unsafe.Add(a, _consts[0])) = uint16(d8)
	dD = m.G1
	if guarded && uint64(dD+12) >= m.MaxMem || !guarded && uint64(dD+12)|(m.MemSize.Load()-uint64(dD+12+4)) >= 1<<48 {
		panic(oob{})
	}
	dE = int64(*(*uint32)(unsafe.Add(a, uint64(dD+12))))
	if guarded && uint64(dE<<(uint(b3)%64)+12018992) >= m.MaxMem || !guarded && uint64(dE<<(uint(b3)%64)+12018992)|(m.MemSize.Load()-uint64(dE<<(uint(b3)%64)+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(a, uint64(dE<<(uint(b3)%64)+12018992)))
	if jG&1 != 0 {
		fy = d8
		goto az
	}
	mR = *(*int64)(unsafe.Add(a, _consts[61]))
	mS = *(*int64)(unsafe.Add(a, _consts[62]))
	if 0 <= mR-mS {
		fy = 1
		goto az
	}
	fy = 0
az:
	if guarded && uint64(g+122576) >= m.MaxMem || !guarded && uint64(g+122576)|(m.MemSize.Load()-uint64(g+122576+1)) >= 1<<48 {
		panic(oob{})
	}
	se = int32(*(*uint8)(unsafe.Add(a, uint64(g+122576))))
	if se&1 != 0 {
		goto dI
	}
	jK = 0
dJ:
	if jK != 0 {
		goto dK
	}
	jO = d8
dL:
	if jO|fy == 0 {
		goto dM
	}
	np = 2199920
	sp = int32(*(*uint16)(unsafe.Add(a, _consts[1])))
	sq = sp & 1
	*(*uint16)(unsafe.Add(a, _consts[1])) = uint16(sq)
dN:
	nq = 0
	sr = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[8]), 65535, base.Ui32(int32(1))))
	ss = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[10]))))
	if ss != 0 {
		goto dO
	}
dP:
	dI = m.G3
	if guarded && uint64(dI) >= m.MaxMem || !guarded && uint64(dI)|(m.MemSize.Load()-uint64(dI+4)) >= 1<<48 {
		panic(oob{})
	}
	st = *(*int32)(unsafe.Add(a, uint64(dI)))
	if st != 0 {
		goto dQ
	}
	m.G2 = 1
dR:
	q = *(*int64)(unsafe.Add(a, _consts[31]))
	if q == 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, _consts[31])) = 0
	if base.B2i32(uint64(q) <= 2200360)&base.B2i32(2200296 <= uint64(q)) != 0 {
		goto aA
	}
	su = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if su != 0 {
		goto aA
	}
	sv = 1
	*(*uint8)(unsafe.Add(a, _consts[63])) = uint8(sv)
	hJ = 0
	m.StepsLeft = b - 1
	Fn427(m, 187553, 1724, hJ, hJ)
	a = m.M
	b = m.StepsLeft
aA:
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+8)) >= 1<<48 {
		panic(oob{})
	}
	L = *(*int64)(unsafe.Add(a, uint64(q)))
	if L == 0 {
		goto a
	}
	if guarded && uint64(L) >= m.MaxMem || !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, uint64(L)))
	if uint64(L) < 2200296 {
		goto aB
	}
	if 2200360 < uint64(L) {
		goto aB
	}
	ay = L
	be = v
g:
	if be != 0 {
		goto a
	}
	if uint64(ay) < 2200296 {
		goto a
	}
	if 2200360 < uint64(ay) {
		goto a
	}
	sQ = *(*int32)(unsafe.Add(a, _consts[64]))
	if sQ != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(a, uint64(q)))
	if guarded && uint64(dY-8) >= m.MaxMem || !guarded && uint64(dY-8)|(m.MemSize.Load()-uint64(dY-8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(dY-8))) = 0
	*(*int64)(unsafe.Add(a, uint64(q))) = 0
a:
	*(*int64)(unsafe.Add(a, _consts[65])) = q
	nM = *(*int64)(unsafe.Add(a, uint64(q)))
	if nM == 0 {
		goto G
	}
	nN = 0
	jU = 1
	sR = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[64])), base.Ui32(jU)))
	if !guarded && m.MemSize.Load() < uint64(_consts[66]) {
		panic(oob{})
	}
	nO = *(*int64)(unsafe.Add(a, _consts[67]))
	h4 = 2200368
	fA = 0
	nP = m.G0
	N = nP - 16
	m.G0 = N
	jV = m.G2
	m.G2 = fA
	nQ = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, _consts[68])), base.Ui64(int64(1))))
	if base.I32_wrap_i64(nQ)&jU != 0 {
		fB = fA
		goto aC
	}
	eN = *(*int64)(unsafe.Add(a, _consts[68]))
	if eN&4 != 0 {
		goto aD
	}
	if eN&2097120 == 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn725(m, N+4, eN)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(N) >= m.MaxMem || !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+8)) >= 1<<48 {
		panic(oob{})
	}
	sS = *(*int32)(unsafe.Add(a, uint64(N)+4))
	if !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+16)) >= 1<<48 {
		panic(oob{})
	}
	nR = int64(*(*uint32)(unsafe.Add(a, uint64(N)+12)))
	nS = int64(*(*uint32)(unsafe.Add(a, uint64(N)+8)))
	m.StepsLeft = b - 1
	Fn726(m, h4, sS, nR|nS<<5)
	a = m.M
	b = m.StepsLeft
	fB = fA
aC:
	if jV != 1 {
		goto aE
	}
	dZ = m.G3
	if guarded && uint64(dZ) >= m.MaxMem || !guarded && uint64(dZ)|(m.MemSize.Load()-uint64(dZ+4)) >= 1<<48 {
		panic(oob{})
	}
	sT = *(*int32)(unsafe.Add(a, uint64(dZ)))
	if sT == 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
dS:
	m.G0 = N + 16
	if fB != 0 {
		goto G
	}
	sU = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, _consts[64])), base.Ui32(int32(1))))
G:
	m.G0 = l + 32
	sV = 8
	*(*uint16)(unsafe.Add(a, _consts[0])) = uint16(sV)
	goto i
c5:
	iJ = 4
	goto c6
c7:
	gt = dd + 2
	gu = 3
	lr = base.I64_div_u_s(gt, gu)
	if uint64(gt) < uint64(gu) {
		goto dT
	}
	gv = lr
dU:
	aq = gv
	goto c8
dT:
	gv = 1
	goto dU
c9:
	ls = *(*int64)(unsafe.Add(a, _consts[5]))
	lt = *(*int64)(unsafe.Add(a, _consts[13]))
	if 0 <= ls+aq-lt {
		goto dd
	}
	goto da
db:
	gw = 2
	goto dc
de:
	lA = 2199912
	bO = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, _consts[43])) = bN
	*(*int64)(unsafe.Add(a, uint64(j+24))) = bO
	*(*int64)(unsafe.Add(a, uint64(bN))) = 2199904
	if guarded && uint64(bO) >= m.MaxMem || !guarded && uint64(bO)|(m.MemSize.Load()-uint64(bO+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bO))) = bN
	goto df
dh:
	aI = 1
	goto di
dj:
	m.StepsLeft = b - 1
	Fn1085(m)
	a = m.M
	b = m.StepsLeft
	eu = gA
	goto au
dk:
	*(*int64)(unsafe.Add(a, uint64(n)+8)) = aI
	*(*int64)(unsafe.Add(a, uint64(n))) = 194156
	m.StepsLeft = b - 1
	Fn1568(m, 194125, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn16254(m, 1026780)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if guarded && uint64(de+24) >= m.MaxMem || !guarded && uint64(de+24)|(m.MemSize.Load()-uint64(de+24+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(de+24))) = 0
	eu = ar
	goto au
dl:
	gE = gC
	goto dm
dn:
	lH = 2199912
	bR = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, _consts[43])) = bQ
	*(*int64)(unsafe.Add(a, uint64(j+24))) = bR
	*(*int64)(unsafe.Add(a, uint64(bQ))) = 2199904
	if guarded && uint64(bR) >= m.MaxMem || !guarded && uint64(bR)|(m.MemSize.Load()-uint64(bR+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bR))) = bQ
	goto do
dp:
	lJ = *(*int64)(unsafe.Add(a, uint64(j+24)))
	if as == lJ {
		goto dr
	}
	goto dq
dV:
	m.StepsLeft = b - 1
	Fn164(m)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if guarded && uint64(W+8) >= m.MaxMem || !guarded && uint64(W+8)|(m.MemSize.Load()-uint64(W+8+4)) >= 1<<48 {
		panic(oob{})
	}
	rA = *(*int32)(unsafe.Add(a, uint64(W+8)))
	if rA != 0 {
		goto H
	}
	if guarded && uint64(W) >= m.MaxMem || !guarded && uint64(W)|(m.MemSize.Load()-uint64(W+8)) >= 1<<48 {
		panic(oob{})
	}
	mn = *(*int64)(unsafe.Add(a, uint64(W)))
	if mn&16 == 0 {
		goto H
	}
	rB = m.G2
	if rB == 0 {
		goto H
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
	mo = *(*int64)(unsafe.Add(a, uint64(W)))
	if mo&16 != 0 {
		goto dW
	}
dX:
	mp = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, _consts[6])) = mp
	ah = m.G1
	if guarded && uint64(ah) >= m.MaxMem || !guarded && uint64(ah)|(m.MemSize.Load()-uint64(ah+8)) >= 1<<48 {
		panic(oob{})
	}
	mq = *(*int64)(unsafe.Add(a, uint64(ah)))
	if mq&4 != 0 {
		goto dY
	}
dZ:
	mr = *(*int64)(unsafe.Add(a, uint64(ah)))
	if mr&2 == 0 {
		goto d0
	}
d1:
	g8 = 0
	m.StepsLeft = b - 1
	Fn427(m, 187553, 2161, g8, g8)
	a = m.M
	b = m.StepsLeft
d0:
	g9 = *(*int64)(unsafe.Add(a, _consts[13]))
	ms = 1165696
	mt = *(*int64)(unsafe.Add(a, _consts[5]))
	mu = *(*int64)(unsafe.Add(a, _consts[5]))
	if g9-mu < 0 {
		goto d2
	}
	ha = g9 - mt
d3:
	rD = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	dd = ha
	eW = 0
	eX = rD
	eY = 1
	goto at
ds:
	lM = *(*int64)(unsafe.Add(a, _consts[5]))
	lN = *(*int64)(unsafe.Add(a, _consts[13]))
	if base.B2i32(cu&6 == 0)&base.B2i32(lM-lN < 0) != 0 {
		goto dV
	}
	e0 = *(*int32)(unsafe.Add(a, _consts[20]))
	lO = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, _consts[6])) = lO
	lP = 2200152
	lQ = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, _consts[23])) = lQ + 1
	if e0 < 4 {
		goto aF
	}
	qp = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if qp != 0 {
		goto aF
	}
	qq = 1
	*(*uint8)(unsafe.Add(a, _consts[69])) = uint8(qq)
	gI = 0
	m.StepsLeft = b - 1
	Fn427(m, 187553, 2064, gI, gI)
	a = m.M
	b = m.StepsLeft
aF:
	switch e0 {
	case 0:
		goto d4
	case 1:
		goto d5
	default:
	}
d6:
	*(*int32)(unsafe.Add(a, _consts[20])) = e0 - 1
d4:
	lS = 2200133
	qr = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	qs = 0
	*(*uint8)(unsafe.Add(a, _consts[70])) = uint8(qs)
	*(*uint8)(unsafe.Add(a, _consts[11])) = uint8(qr)
	d4 = *(*int32)(unsafe.Add(a, _consts[36]))
	if guarded && uint64(base.I64_extend_i32_s(d4-1)<<3+2199808) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(d4-1)<<3+2199808)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(d4-1)<<3+2199808+8)) >= 1<<48 {
		panic(oob{})
	}
	gJ = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(d4-1)<<3+2199808)))
	lT = int64(*(*int32)(unsafe.Add(a, _consts[37])))
	if uint64(gJ) < uint64(lT*640+2199168) {
		goto d7
	}
d8:
	ro = int32(*(*uint16)(unsafe.Add(a, _consts[1])))
	if ro&2 != 0 {
		goto d9
	}
ea:
	rw = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	m.StepsLeft = b - 1
	Fn164(m)
	a = m.M
	b = m.StepsLeft
	V = m.G1
	if guarded && uint64(V+8) >= m.MaxMem || !guarded && uint64(V+8)|(m.MemSize.Load()-uint64(V+8+4)) >= 1<<48 {
		panic(oob{})
	}
	rx = *(*int32)(unsafe.Add(a, uint64(V+8)))
	if rx != 0 {
		goto I
	}
	if guarded && uint64(V) >= m.MaxMem || !guarded && uint64(V)|(m.MemSize.Load()-uint64(V+8)) >= 1<<48 {
		panic(oob{})
	}
	mj = *(*int64)(unsafe.Add(a, uint64(V)))
	if mj&16 == 0 {
		goto I
	}
	ry = m.G2
	if ry == 0 {
		goto I
	}
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1106(m, 1)
	a = m.M
	b = m.StepsLeft
	mk = *(*int64)(unsafe.Add(a, uint64(V)))
	if mk&16 != 0 {
		goto eb
	}
ec:
	ml = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, _consts[6])) = ml
	jm = 0
	if rw != 0 {
		goto ed
	}
	jn = jm
ee:
	if eZ != 0 {
		goto ef
	}
	jo = 0
eg:
	mm = *(*int64)(unsafe.Add(a, _consts[71]))
	rz = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	dd = mm
	eW = jo
	eX = rz
	eY = jm
	eZ = 0
	goto at
d5:
	lR = *(*int64)(unsafe.Add(a, _consts[5]))
	iL = 3
	e1 = *(*int32)(unsafe.Add(a, _consts[19]))
	if iL <= e1 {
		goto eh
	}
	e2 = iL
ei:
	*(*int32)(unsafe.Add(a, _consts[19])) = e2
	iM = e2
ej:
	*(*int64)(unsafe.Add(a, _consts[21])) = lR + base.I64_extend_i32_u(iM*100)
	goto d6
eh:
	if uint32(e1) < 301 {
		iM = e1
		goto ej
	}
	e2 = 300
	goto ei
d7:
	if eZ != 0 {
		goto ek
	}
	gK = 1179
el:
	c = gJ
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn164(m)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if guarded && uint64(U+8) >= m.MaxMem || !guarded && uint64(U+8)|(m.MemSize.Load()-uint64(U+8+4)) >= 1<<48 {
		panic(oob{})
	}
	qt = *(*int32)(unsafe.Add(a, uint64(U+8)))
	if qt != 0 {
		goto J
	}
	if guarded && uint64(U) >= m.MaxMem || !guarded && uint64(U)|(m.MemSize.Load()-uint64(U+8)) >= 1<<48 {
		panic(oob{})
	}
	lU = *(*int64)(unsafe.Add(a, uint64(U)))
	if lU&16 == 0 {
		goto J
	}
	qu = m.G2
	if qu == 0 {
		goto J
	}
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1106(m, 1)
	a = m.M
	b = m.StepsLeft
	lV = *(*int64)(unsafe.Add(a, uint64(U)))
	if lV&16 != 0 {
		goto en
	}
eo:
	iN = 0
	iO = m.G2
	m.G2 = iN
	qv = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if qv == iN {
		goto ep
	}
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+4)) >= 1<<48 {
		panic(oob{})
	}
	cv = *(*int32)(unsafe.Add(a, uint64(c)))
	if int32(uint32(cv)>>16) == cv&65535 {
		goto eq
	}
er:
	m.StepsLeft = b - 1
	Fn228(m, c)
	a = m.M
	b = m.StepsLeft
aG:
	at = base.I64_extend_i32_u(iO)
es:
	lW = 2200133
	qx = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if guarded && uint64(c+96) >= m.MaxMem || !guarded && uint64(c+96)|(m.MemSize.Load()-uint64(c+96+8)) >= 1<<48 {
		panic(oob{})
	}
	lX = *(*int64)(unsafe.Add(a, uint64(c+96)))
	gL = 0
	qy = qx | base.B2i32(lX != gL)
	*(*uint8)(unsafe.Add(a, _consts[70])) = uint8(qy)
	aJ = c + 32
	if guarded && uint64(aJ) >= m.MaxMem || !guarded && uint64(aJ)|(m.MemSize.Load()-uint64(aJ+8)) >= 1<<48 {
		panic(oob{})
	}
	gM = *(*int64)(unsafe.Add(a, uint64(aJ)))
	if gM == gL {
		goto et
	}
	gN = 0
	dh = c + 129
	if !guarded && uint64(dh)|(m.MemSize.Load()-uint64(dh+1)) >= 1<<48 {
		panic(oob{})
	}
	qC = int32(*(*uint8)(unsafe.Add(a, uint64(dh))))
	qD = *(*int32)(unsafe.Add(a, _consts[36]))
	if qC != qD-1 {
		goto eu
	}
ev:
	gO = c + 120
	qF = *(*int32)(unsafe.Add(a, uint64(gO)))
	di = gM
	gQ = gO
	iS = qF
ew:
	iT = base.I32_wrap_i64(di)
	if iT != 0 {
		goto ex
	}
	aK = int64(uint64(di) >> 32)
ey:
	qH = base.B2i32(aK&65535 == 0)
	if aK&65535 == 0 {
		goto ez
	}
	aL = aK
eA:
	qI = base.B2i32(aL&255 == 0)
	if aL&255 == 0 {
		goto eB
	}
	aM = aL
eC:
	qJ = base.B2i32(aM&15 == 0)
	if aM&15 == 0 {
		goto eD
	}
	aN = aM
eE:
	qK = base.B2i32(aN&3 == 0)
	if aN&3 == 0 {
		goto eF
	}
	gR = aN
eG:
	if iT != 0 {
		goto eH
	}
	e3 = 32
eI:
	if aK&65535 == 0 {
		goto eJ
	}
	e4 = e3
eK:
	if aL&255 == 0 {
		goto eL
	}
	e5 = e4
eM:
	if aM&15 == 0 {
		goto eN
	}
	e6 = e5
eO:
	if aN&3 == 0 {
		goto eP
	}
	iU = e6
eQ:
	O = gQ
	iV = iS
	iW = (base.I32_wrap_i64(gR)^-1)&1 + iU
eR:
	iX = iW + iV
	dj = c + 124
	qL = *(*int32)(unsafe.Add(a, uint64(dj)))
	if qL < iX {
		g1 = gN
		goto aH
	}
	dk = gN
	dl = 0
	bh = iX
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(base.I64_extend_i32_s(bh)<<3+12018992) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(bh)<<3+12018992)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(bh)<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(bh)<<3+12018992)))
	m.StepsLeft = b - 1
	iY = m.T0[gK].(func(*base.Module, int64) int32)(m, o+122304)
	a = m.M
	b = m.StepsLeft
	if 0 < iY {
		goto eT
	}
	if 0 <= iY {
		bU = dk
		au = dl
		goto aI
	}
	if guarded && uint64(o+122344) >= m.MaxMem || !guarded && uint64(o+122344)|(m.MemSize.Load()-uint64(o+122344+8)) >= 1<<48 {
		panic(oob{})
	}
	l1 = *(*int64)(unsafe.Add(a, uint64(o+122344)))
	bU = l1 | dk
	au = dl
aI:
	i0 = 64
	if guarded && uint64(O) >= m.MaxMem || !guarded && uint64(O)|(m.MemSize.Load()-uint64(O+4)) >= 1<<48 {
		panic(oob{})
	}
	i1 = *(*int32)(unsafe.Add(a, uint64(O)))
	i2 = bh - i1 + 1
	if 63 < uint32(i2) {
		fb = i0
		goto aJ
	}
	l2 = *(*int64)(unsafe.Add(a, uint64(aJ)))
	dm = l2 & (int64(-1) << (uint(base.I64_extend_i32_u(i2)) % 64))
	if dm == 0 {
		fb = i0
		goto aJ
	}
	i3 = base.I32_wrap_i64(dm)
	if i3 != 0 {
		goto eU
	}
	aO = int64(uint64(dm) >> 32)
eV:
	qM = base.B2i32(aO&65535 == 0)
	if aO&65535 == 0 {
		goto eW
	}
	aP = aO
eX:
	qN = base.B2i32(aP&255 == 0)
	if aP&255 == 0 {
		goto eY
	}
	aQ = aP
eZ:
	qO = base.B2i32(aQ&15 == 0)
	if aQ&15 == 0 {
		goto e0
	}
	aR = aQ
e1:
	qP = base.B2i32(aR&3 == 0)
	if aR&3 == 0 {
		goto e2
	}
	gS = aR
e3:
	if i3 != 0 {
		goto e4
	}
	e7 = 32
e5:
	if aO&65535 == 0 {
		goto e6
	}
	e8 = e7
e7:
	if aP&255 == 0 {
		goto e8
	}
	e9 = e8
e9:
	if aQ&15 == 0 {
		goto fa
	}
	fa = e9
fb:
	if aR&3 == 0 {
		goto fc
	}
	i4 = fa
fd:
	fb = (base.I32_wrap_i64(gS)^-1)&1 + i4
aJ:
	i5 = fb + i1
	qQ = *(*int32)(unsafe.Add(a, uint64(dj)))
	if i5 <= qQ {
		dk = bU
		dl = au
		bh = i5
		goto eS
	}
	if au == 0 {
		g1 = bU
		goto aH
	}
	if guarded && uint64(c+8) >= m.MaxMem || !guarded && uint64(c+8)|(m.MemSize.Load()-uint64(c+8+8)) >= 1<<48 {
		panic(oob{})
	}
	l3 = *(*int64)(unsafe.Add(a, uint64(c+8)))
	ex = 0
	gT = c + 32
	gU = *(*int64)(unsafe.Add(a, uint64(gT)))
	if base.B2i32(gU&au == ex)&base.B2i32(au != ex) != 0 {
		eD = c
		eE = at
		goto K
	}
	ey = au
	J = c
	aS = at
	dn = gU
	K = gT
	ez = ex
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = J + 8
	if guarded && uint64(bV) >= m.MaxMem || !guarded && uint64(bV)|(m.MemSize.Load()-uint64(bV+8)) >= 1<<48 {
		panic(oob{})
	}
	l4 = *(*int64)(unsafe.Add(a, uint64(bV)))
	if l4 != l3 {
		eD = J
		eE = aS
		goto K
	}
	if ez == 0 {
		eA = dn
		goto aL
	}
	qR = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if qR != 0 {
		eA = dn
		goto aL
	}
	qS = 1
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(qS)
	gV = 0
	m.StepsLeft = b - 1
	Fn427(m, 187553, 2414, gV, gV)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(K) >= m.MaxMem || !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+8)) >= 1<<48 {
		panic(oob{})
	}
	l5 = *(*int64)(unsafe.Add(a, uint64(K)))
	eA = l5
aL:
	gW = eA & (ey ^ -1)
	if guarded && uint64(K) >= m.MaxMem || !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(K))) = gW
	if gW != 0 {
		goto fe
	}
	l6 = *(*int64)(unsafe.Add(a, uint64(bV)))
	if !guarded && uint64(J+24)|(m.MemSize.Load()-uint64(J+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(J+24))) = l6
	do = J + 136
	if !guarded && uint64(do)|(m.MemSize.Load()-uint64(do+8)) >= 1<<48 {
		panic(oob{})
	}
	l7 = *(*int64)(unsafe.Add(a, uint64(do)))
	if l7 != 0 {
		goto ff
	}
	l8 = *(*int64)(unsafe.Add(a, _consts[17]))
	if l8&3 != 0 {
		goto aM
	}
	qT = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if qT != 0 {
		goto aM
	}
	qU = 1
	*(*uint8)(unsafe.Add(a, _consts[53])) = uint8(qU)
	gY = 0
	m.StepsLeft = b - 1
	Fn427(m, 187553, 2374, gY, gY)
	a = m.M
	b = m.StepsLeft
aM:
	l9 = 2199920
	qV = int32(*(*uint16)(unsafe.Add(a, _consts[1])))
	qW = qV | 2
	*(*uint16)(unsafe.Add(a, _consts[1])) = uint16(qW)
	m.StepsLeft = b - 1
	Fn1536(m, 2199168, aS)
	a = m.M
	b = m.StepsLeft
	gZ = *(*int64)(unsafe.Add(a, _consts[45]))
	g0 = m.G1
	if gZ != g0 {
		goto aN
	}
	bX = g0 + 8
	if guarded && uint64(bX) >= m.MaxMem || !guarded && uint64(bX)|(m.MemSize.Load()-uint64(bX+4)) >= 1<<48 {
		panic(oob{})
	}
	qX = *(*int32)(unsafe.Add(a, uint64(bX)))
	if qX&251658240 != 0 {
		goto aN
	}
	qY = *(*int32)(unsafe.Add(a, uint64(bX)))
	if qY&256 == 0 {
		goto h
	}
aN:
	qZ = int32(*(*uint16)(unsafe.Add(a, _consts[1])))
	if qZ == 0 {
		goto h
	}
	if gZ == 0 {
		goto h
	}
	ma = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, _consts[46])) = ma
	mb = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, _consts[47])) = mb
	m.StepsLeft = b - 1
	Fn1383(m, 2199896)
	a = m.M
	b = m.StepsLeft
h:
	aU = bU
fg:
	q3 = int32(*(*uint8)(unsafe.Add(a, uint64(dh))))
	q4 = *(*int32)(unsafe.Add(a, _consts[36]))
	if q3 == q4-1 {
		goto aO
	}
	q5 = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if q5 != 0 {
		goto aO
	}
	q6 = 1
	*(*uint8)(unsafe.Add(a, _consts[72])) = uint8(q6)
	g2 = 0
	m.StepsLeft = b - 1
	Fn427(m, 187553, 2837, g2, g2)
	a = m.M
	b = m.StepsLeft
aO:
	if aU == 0 {
		goto fh
	}
	i6 = base.I32_wrap_i64(aU)
	if i6 != 0 {
		goto fi
	}
	aV = int64(uint64(aU) >> 32)
fj:
	q7 = base.B2i32(aV&65535 == 0)
	if aV&65535 == 0 {
		goto fk
	}
	aW = aV
fl:
	q8 = base.B2i32(aW&255 == 0)
	if aW&255 == 0 {
		goto fm
	}
	aX = aW
fn:
	q9 = base.B2i32(aX&15 == 0)
	if aX&15 == 0 {
		goto fo
	}
	aY = aX
fp:
	ra = base.B2i32(aY&3 == 0)
	if aY&3 == 0 {
		goto fq
	}
	g3 = aY
fr:
	if i6 != 0 {
		goto fs
	}
	fc = 32
ft:
	if aV&65535 == 0 {
		goto fu
	}
	fd = fc
fv:
	if aW&255 == 0 {
		goto fw
	}
	fe = fd
fx:
	if aX&15 == 0 {
		goto fy
	}
	ff = fe
fz:
	if aY&3 == 0 {
		goto fA
	}
	i7 = ff
fB:
	i8 = (base.I32_wrap_i64(g3)^-1)&1 + i7
fC:
	if guarded && uint64(O) >= m.MaxMem || !guarded && uint64(O)|(m.MemSize.Load()-uint64(O+4)) >= 1<<48 {
		panic(oob{})
	}
	rb = *(*int32)(unsafe.Add(a, uint64(O)))
	i9 = i8 + rb
	rc = *(*int32)(unsafe.Add(a, uint64(dj)))
	if rc < i9 {
		goto aP
	}
	al = i9
fD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 3
	if guarded && uint64(base.I64_extend_i32_s(al)<<(uint(af)%64)+12018992) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(al)<<(uint(af)%64)+12018992)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(al)<<(uint(af)%64)+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	ag = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(al)<<(uint(af)%64)+12018992)))
	ja = m.G2
	jb = 0
	m.G2 = jb
	aZ = ag + 119048
	m.StepsLeft = b - 1
	Fn1532(m, aZ)
	a = m.M
	b = m.StepsLeft
	bY = base.I64_extend_i32_u(al)
	if guarded && uint64(int64(uint64(bY)>>(uint(af)%64))&536870904+11864280) >= m.MaxMem || !guarded && uint64(int64(uint64(bY)>>(uint(af)%64))&536870904+11864280)|(m.MemSize.Load()-uint64(int64(uint64(bY)>>(uint(af)%64))&536870904+11864280+8)) >= 1<<48 {
		panic(oob{})
	}
	md = *(*int64)(unsafe.Add(a, uint64(int64(uint64(bY)>>(uint(af)%64))&536870904+11864280)))
	if base.I32_wrap_i64(int64(uint64(md)>>(uint(bY)%64)))&1 == jb {
		goto fE
	}
fF:
	if guarded && uint64(ag+118992) >= m.MaxMem || !guarded && uint64(ag+118992)|(m.MemSize.Load()-uint64(ag+118992+8)) >= 1<<48 {
		panic(oob{})
	}
	av = *(*int64)(unsafe.Add(a, uint64(ag+118992)))
	if guarded && uint64(av) >= m.MaxMem || !guarded && uint64(av)|(m.MemSize.Load()-uint64(av+1)) >= 1<<48 {
		panic(oob{})
	}
	re = int32(*(*uint8)(unsafe.Add(a, uint64(av))))
	if re&16 != 0 {
		goto aQ
	}
	ds = m.G1
	if guarded && uint64(ds+12) >= m.MaxMem || !guarded && uint64(ds+12)|(m.MemSize.Load()-uint64(ds+12+4)) >= 1<<48 {
		panic(oob{})
	}
	rf = *(*int32)(unsafe.Add(a, uint64(ds+12)))
	if !guarded && uint64(ag+121960)|(m.MemSize.Load()-uint64(ag+121960+4)) >= 1<<48 {
		panic(oob{})
	}
	jc = *(*int32)(unsafe.Add(a, uint64(ag+121960)))
	if !guarded && uint64(av)|(m.MemSize.Load()-uint64(av+8)) >= 1<<48 {
		panic(oob{})
	}
	me = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(av))), base.Ui64(int64(16))))
	if jc != rf {
		m.StepsLeft = b - 1
		Fn159(m, jc, 16777216)
		a = m.M
		b = m.StepsLeft
	}
aQ:
	mf = 0
	if guarded && uint64(aZ) >= m.MaxMem || !guarded && uint64(aZ)|(m.MemSize.Load()-uint64(aZ+2)) >= 1<<48 {
		panic(oob{})
	}
	rg = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(aZ)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[9]) {
		panic(oob{})
	}
	rh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[10]))))
	if rh != 0 {
		goto fG
	}
fH:
	if ja != 1 {
		goto aR
	}
	dt = m.G3
	if guarded && uint64(dt) >= m.MaxMem || !guarded && uint64(dt)|(m.MemSize.Load()-uint64(dt+4)) >= 1<<48 {
		panic(oob{})
	}
	ri = *(*int32)(unsafe.Add(a, uint64(dt)))
	if ri == 0 {
		goto aR
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
fI:
	jd = 64
	je = *(*int32)(unsafe.Add(a, uint64(O)))
	jf = al - je + 1
	if 63 < uint32(jf) {
		fk = jd
		goto aS
	}
	du = int64(-1) << (uint(base.I64_extend_i32_u(jf)) % 64) & aU
	if du == 0 {
		fk = jd
		goto aS
	}
	jg = base.I32_wrap_i64(du)
	if jg != 0 {
		goto fJ
	}
	a0 = int64(uint64(du) >> 32)
fK:
	rj = base.B2i32(a0&65535 == 0)
	if a0&65535 == 0 {
		goto fL
	}
	a1 = a0
fM:
	rk = base.B2i32(a1&255 == 0)
	if a1&255 == 0 {
		goto fN
	}
	a2 = a1
fO:
	rl = base.B2i32(a2&15 == 0)
	if a2&15 == 0 {
		goto fP
	}
	a3 = a2
fQ:
	rm = base.B2i32(a3&3 == 0)
	if a3&3 == 0 {
		goto fR
	}
	g4 = a3
fS:
	if jg != 0 {
		goto fT
	}
	fg = 32
fU:
	if a0&65535 == 0 {
		goto fV
	}
	fh = fg
fW:
	if a1&255 == 0 {
		goto fX
	}
	fi = fh
fY:
	if a2&15 == 0 {
		goto fZ
	}
	fj = fi
f0:
	if a3&3 == 0 {
		goto f1
	}
	jh = fj
f2:
	fk = (base.I32_wrap_i64(g4)^-1)&1 + jh
aS:
	ji = fk + je
	rn = *(*int32)(unsafe.Add(a, uint64(dj)))
	if ji <= rn {
		al = ji
		goto fD
	}
aP:
	g5 = 640
	g6 = c + g5
	mg = int64(*(*int32)(unsafe.Add(a, _consts[37])))
	if uint64(g6) < uint64(mg*g5+2199168) {
		c = g6
		goto em
	}
	goto d8
ek:
	gK = 1178
	goto el
J:
	m.StepsLeft = b - 1
	Fn1797(m)
	a = m.M
	b = m.StepsLeft
	goto eo
ep:
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+4)) >= 1<<48 {
		panic(oob{})
	}
	iP = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(c))), base.Ui32(int32(65536))))
	iQ = int32(uint32(iP) >> 16)
	if iQ == iP&65535 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn226(m, c, iQ)
	a = m.M
	b = m.StepsLeft
	at = base.I64_extend_i32_u(iO)
	goto es
eq:
	qw = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint64(c))), base.Ui32(cv), base.Ui32(cv+65536)))
	if qw == cv {
		goto aG
	}
	goto er
et:
	lY = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+2)) >= 1<<48 {
		panic(oob{})
	}
	qz = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(c)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[9]) {
		panic(oob{})
	}
	qA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[10]))))
	if qA != 0 {
		goto f3
	}
f4:
	if at != 1 {
		goto aT
	}
	dg = m.G3
	if guarded && uint64(dg) >= m.MaxMem || !guarded && uint64(dg)|(m.MemSize.Load()-uint64(dg+4)) >= 1<<48 {
		panic(oob{})
	}
	qB = *(*int32)(unsafe.Add(a, uint64(dg)))
	if qB == 0 {
		goto aT
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
f5:
	goto aP
f3:
	m.StepsLeft = b - 1
	Fn227(m, c)
	a = m.M
	b = m.StepsLeft
	goto f4
aT:
	m.G2 = base.I32_wrap_i64(at)
	goto f5
aH:
	mc = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+2)) >= 1<<48 {
		panic(oob{})
	}
	q0 = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(c)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[9]) {
		panic(oob{})
	}
	q1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[10]))))
	if q1 != 0 {
		goto f6
	}
f7:
	if at != 1 {
		goto aU
	}
	dq = m.G3
	if guarded && uint64(dq) >= m.MaxMem || !guarded && uint64(dq)|(m.MemSize.Load()-uint64(dq+4)) >= 1<<48 {
		panic(oob{})
	}
	q2 = *(*int32)(unsafe.Add(a, uint64(dq)))
	if q2 == 0 {
		goto aU
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
f8:
	aU = g1
	goto fg
f9:
	qG = 1
	*(*uint8)(unsafe.Add(a, _consts[73])) = uint8(qG)
	ev = 0
	m.StepsLeft = b - 1
	Fn427(m, 187553, 2816, ev, ev)
	a = m.M
	b = m.StepsLeft
	ew = c + 120
	iR = *(*int32)(unsafe.Add(a, uint64(ew)))
	gP = *(*int64)(unsafe.Add(a, uint64(aJ)))
	if gP != ev {
		di = gP
		gQ = ew
		iS = iR
		goto ew
	}
	O = ew
	iV = iR
	iW = 64
	goto eR
eu:
	qE = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if qE == 0 {
		goto f9
	}
	goto ev
ex:
	aK = di
	goto ey
ez:
	aL = int64(uint64(aK) >> 16)
	goto eA
eB:
	aM = int64(uint64(aL) >> 8)
	goto eC
eD:
	aN = int64(uint64(aM) >> 4)
	goto eE
eF:
	gR = int64(uint64(aN) >> 2)
	goto eG
eH:
	e3 = 0
	goto eI
eJ:
	e4 = e3 | 16
	goto eK
eL:
	e5 = e4 | 8
	goto eM
eN:
	e6 = e5 | 4
	goto eO
eP:
	iU = e6 + 2
	goto eQ
eT:
	iZ = 0
	if guarded && uint64(o+122621) >= m.MaxMem || !guarded && uint64(o+122621)|(m.MemSize.Load()-uint64(o+122621+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(o+122621))) = uint8(iZ)
	if guarded && uint64(o+122620) >= m.MaxMem || !guarded && uint64(o+122620)|(m.MemSize.Load()-uint64(o+122620+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(o+122620))) = uint8(iZ)
	if guarded && uint64(o+122344) >= m.MaxMem || !guarded && uint64(o+122344)|(m.MemSize.Load()-uint64(o+122344+8)) >= 1<<48 {
		panic(oob{})
	}
	lZ = *(*int64)(unsafe.Add(a, uint64(o+122344)))
	bU = dk
	au = lZ | dl
	goto aI
eU:
	aO = dm
	goto eV
eW:
	aP = int64(uint64(aO) >> 16)
	goto eX
eY:
	aQ = int64(uint64(aP) >> 8)
	goto eZ
e0:
	aR = int64(uint64(aQ) >> 4)
	goto e1
e2:
	gS = int64(uint64(aR) >> 2)
	goto e3
e4:
	e7 = 0
	goto e5
e6:
	e8 = e7 | 16
	goto e7
e8:
	e9 = e8 | 8
	goto e9
fa:
	fa = e9 | 4
	goto fb
fc:
	i4 = fa + 2
	goto fd
K:
	m.StepsLeft = b - 1
	Fn1536(m, eD, eE)
	a = m.M
	b = m.StepsLeft
	goto h
fe:
	m.StepsLeft = b - 1
	Fn1536(m, J, aS)
	a = m.M
	b = m.StepsLeft
	goto h
ff:
	dp = *(*int64)(unsafe.Add(a, uint64(J+112)))
	m.StepsLeft = b - 1
	Fn1536(m, J, aS)
	a = m.M
	b = m.StepsLeft
	bW = *(*int64)(unsafe.Add(a, uint64(do)))
	m.StepsLeft = b - 1
	eB = Fn1533(m, bW)
	a = m.M
	b = m.StepsLeft
	gX = *(*int64)(unsafe.Add(a, uint64(K)))
	aT = bW + 32
	if guarded && uint64(aT) >= m.MaxMem || !guarded && uint64(aT)|(m.MemSize.Load()-uint64(aT+8)) >= 1<<48 {
		panic(oob{})
	}
	eC = *(*int64)(unsafe.Add(a, uint64(aT)))
	if dp == 0 {
		ey = dp
		J = bW
		aS = eB
		dn = eC
		K = aT
		ez = gX
		goto aK
	}
	if dp&eC != 0 {
		ey = dp
		J = bW
		aS = eB
		dn = eC
		K = aT
		ez = gX
		goto aK
	}
	eD = bW
	eE = eB
	goto K
f6:
	m.StepsLeft = b - 1
	Fn227(m, c)
	a = m.M
	b = m.StepsLeft
	goto f7
aU:
	m.G2 = base.I32_wrap_i64(at)
	goto f8
fh:
	i8 = 64
	goto fC
fi:
	aV = aU
	goto fj
fk:
	aW = int64(uint64(aV) >> 16)
	goto fl
fm:
	aX = int64(uint64(aW) >> 8)
	goto fn
fo:
	aY = int64(uint64(aX) >> 4)
	goto fp
fq:
	g3 = int64(uint64(aY) >> 2)
	goto fr
fs:
	fc = 0
	goto ft
fu:
	fd = fc | 16
	goto fv
fw:
	fe = fd | 8
	goto fx
fy:
	ff = fe | 4
	goto fz
fA:
	i7 = ff + 2
	goto fB
fE:
	dr = m.G1
	if guarded && uint64(dr+12) >= m.MaxMem || !guarded && uint64(dr+12)|(m.MemSize.Load()-uint64(dr+12+4)) >= 1<<48 {
		panic(oob{})
	}
	rd = *(*int32)(unsafe.Add(a, uint64(dr+12)))
	if al != rd {
		goto aQ
	}
	goto fF
fG:
	m.StepsLeft = b - 1
	Fn227(m, aZ)
	a = m.M
	b = m.StepsLeft
	goto fH
aR:
	m.G2 = ja
	goto fI
fJ:
	a0 = du
	goto fK
fL:
	a1 = int64(uint64(a0) >> 16)
	goto fM
fN:
	a2 = int64(uint64(a1) >> 8)
	goto fO
fP:
	a3 = int64(uint64(a2) >> 4)
	goto fQ
fR:
	g4 = int64(uint64(a3) >> 2)
	goto fS
fT:
	fg = 0
	goto fU
fV:
	fh = fg | 16
	goto fW
fX:
	fi = fh | 8
	goto fY
fZ:
	fj = fi | 4
	goto f0
f1:
	jh = fj + 2
	goto f2
d9:
	g7 = 2199168
	jj = 0
	m.G2 = jj
	rp = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if rp == jj {
		goto ga
	}
	cw = *(*int32)(unsafe.Add(a, _consts[8]))
	if int32(uint32(cw)>>16) == cw&65535 {
		goto gb
	}
gc:
	m.StepsLeft = b - 1
	Fn228(m, g7)
	a = m.M
	b = m.StepsLeft
L:
	mh = 2199920
	rr = int32(*(*uint16)(unsafe.Add(a, _consts[1])))
	rs = rr & 65533
	*(*uint16)(unsafe.Add(a, _consts[1])) = uint16(rs)
	mi = 0
	rt = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[8]), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[9]) {
		panic(oob{})
	}
	ru = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[10]))))
	if ru != 0 {
		goto gd
	}
ge:
	dv = m.G3
	if guarded && uint64(dv) >= m.MaxMem || !guarded && uint64(dv)|(m.MemSize.Load()-uint64(dv+4)) >= 1<<48 {
		panic(oob{})
	}
	rv = *(*int32)(unsafe.Add(a, uint64(dv)))
	if rv != 0 {
		goto gf
	}
	m.G2 = 1
gg:
	goto ea
ga:
	jk = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[8])), base.Ui32(int32(65536))))
	jl = int32(uint32(jk) >> 16)
	if jl == jk&65535 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn226(m, g7, jl)
	a = m.M
	b = m.StepsLeft
	goto L
gb:
	rq = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[8])), base.Ui32(cw), base.Ui32(cw+65536)))
	if rq == cw {
		goto L
	}
	goto gc
gd:
	m.StepsLeft = b - 1
	Fn227(m, 2199168)
	a = m.M
	b = m.StepsLeft
	goto ge
gf:
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
	goto gg
I:
	m.StepsLeft = b - 1
	Fn1797(m)
	a = m.M
	b = m.StepsLeft
	goto ec
ed:
	jn = 4
	goto ee
ef:
	jo = jn
	goto eg
H:
	m.StepsLeft = b - 1
	Fn1797(m)
	a = m.M
	b = m.StepsLeft
	goto dX
dY:
	if !guarded && uint64(ah+44)|(m.MemSize.Load()-uint64(ah+44+4)) >= 1<<48 {
		panic(oob{})
	}
	rC = *(*int32)(unsafe.Add(a, uint64(ah+44)))
	if rC&8388608 == 0 {
		goto d1
	}
	goto dZ
d2:
	ha = 1
	goto d3
dt:
	jp = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[8])), base.Ui32(int32(65536))))
	jq = int32(uint32(jp) >> 16)
	if jq == jp&65535 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn226(m, hb, jq)
	a = m.M
	b = m.StepsLeft
	goto E
du:
	rG = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[8])), base.Ui32(cx), base.Ui32(cx+65536)))
	if rG == cx {
		goto E
	}
	goto dv
dw:
	*(*int64)(unsafe.Add(a, _consts[58])) = hd
	goto dx
av:
	*(*int64)(unsafe.Add(a, _consts[35])) = 0
	goto dy
dz:
	m.StepsLeft = b - 1
	Fn227(m, 2199168)
	a = m.M
	b = m.StepsLeft
	goto dA
dB:
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
	goto dC
dD:
	e = 2199168
	fl = d5
gh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jr = 0
	m.G2 = jr
	rO = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if rO == jr {
		goto gi
	}
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+4)) >= 1<<48 {
		panic(oob{})
	}
	cy = *(*int32)(unsafe.Add(a, uint64(e)))
	if int32(uint32(cy)>>16) == cy&65535 {
		goto gj
	}
gk:
	m.StepsLeft = b - 1
	Fn228(m, e)
	a = m.M
	b = m.StepsLeft
M:
	if guarded && uint64(e+32) >= m.MaxMem || !guarded && uint64(e+32)|(m.MemSize.Load()-uint64(e+32+8)) >= 1<<48 {
		panic(oob{})
	}
	mE = *(*int64)(unsafe.Add(a, uint64(e+32)))
	if mE == 0 {
		goto aV
	}
	rQ = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if rQ != 0 {
		goto aV
	}
	rR = 1
	*(*uint8)(unsafe.Add(a, _consts[74])) = uint8(rR)
	hk = 0
	m.StepsLeft = b - 1
	Fn427(m, 187553, 2222, hk, hk)
	a = m.M
	b = m.StepsLeft
aV:
	bZ = e + 8
	mF = *(*int64)(unsafe.Add(a, uint64(l)+8))
	if guarded && uint64(bZ) >= m.MaxMem || !guarded && uint64(bZ)|(m.MemSize.Load()-uint64(bZ+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bZ))) = mF
	dx = m.G1
	if guarded && uint64(dx+12) >= m.MaxMem || !guarded && uint64(dx+12)|(m.MemSize.Load()-uint64(dx+12+4)) >= 1<<48 {
		panic(oob{})
	}
	dy = int64(*(*uint32)(unsafe.Add(a, uint64(dx+12))))
	if guarded && uint64(dy<<3+12018992) >= m.MaxMem || !guarded && uint64(dy<<3+12018992)|(m.MemSize.Load()-uint64(dy<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	b0 = *(*int64)(unsafe.Add(a, uint64(dy<<3+12018992)))
	if guarded && uint64(b0+122336) >= m.MaxMem || !guarded && uint64(b0+122336)|(m.MemSize.Load()-uint64(b0+122336+8)) >= 1<<48 {
		panic(oob{})
	}
	mG = *(*int64)(unsafe.Add(a, uint64(b0+122336)))
	if mG == e {
		goto gl
	}
	ju = fl
gm:
	hl = *(*int64)(unsafe.Add(a, uint64(bZ)))
	hm = e + 16
	mH = *(*int64)(unsafe.Add(a, uint64(hm)))
	if hl-mH < 0 {
		goto gn
	}
	*(*int64)(unsafe.Add(a, uint64(hm))) = hl
	fm = ju
gp:
	if !guarded && uint64(e+129)|(m.MemSize.Load()-uint64(e+129+1)) >= 1<<48 {
		panic(oob{})
	}
	rT = int32(*(*uint8)(unsafe.Add(a, uint64(e+129))))
	rU = *(*int32)(unsafe.Add(a, _consts[36]))
	if rT != rU-1 {
		goto aW
	}
	fn = *(*int32)(unsafe.Add(a, uint64(e+120)))
	hn = e + 96
	b1 = *(*int64)(unsafe.Add(a, uint64(hn)))
	if b1 == 0 {
		goto gq
	}
	jv = base.I32_wrap_i64(b1)
	if jv != 0 {
		goto gr
	}
	a4 = int64(uint64(b1) >> 32)
gs:
	rV = base.B2i32(a4&65535 == 0)
	if a4&65535 == 0 {
		goto gt
	}
	a5 = a4
gu:
	rW = base.B2i32(a5&255 == 0)
	if a5&255 == 0 {
		goto gv
	}
	a6 = a5
gw:
	rX = base.B2i32(a6&15 == 0)
	if a6&15 == 0 {
		goto gx
	}
	a7 = a6
gy:
	rY = base.B2i32(a7&3 == 0)
	if a7&3 == 0 {
		goto gz
	}
	ho = a7
gA:
	if jv != 0 {
		goto gB
	}
	fo = 32
gC:
	if a4&65535 == 0 {
		goto gD
	}
	fp = fo
gE:
	if a5&255 == 0 {
		goto gF
	}
	fq = fp
gG:
	if a6&15 == 0 {
		goto gH
	}
	fr = fq
gI:
	if a7&3 == 0 {
		goto gJ
	}
	jw = fr
gK:
	jx = (base.I32_wrap_i64(ho)^-1)&1 + jw
gL:
	jy = jx + fn
	jz = *(*int32)(unsafe.Add(a, uint64(e+124)))
	if jz < jy {
		goto aW
	}
	hp = *(*int64)(unsafe.Add(a, _consts[75]))
	dz = b1
	bi = jy
gM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < hp {
		goto gN
	}
	eI = dz
gO:
	jA = 64
	jB = bi - fn + 1
	if 63 < uint32(jB) {
		fw = jA
		goto aX
	}
	dA = eI & (int64(-1) << (uint(base.I64_extend_i32_u(jB)) % 64))
	if dA == 0 {
		fw = jA
		goto aX
	}
	jC = base.I32_wrap_i64(dA)
	if jC != 0 {
		goto gP
	}
	a8 = int64(uint64(dA) >> 32)
gQ:
	rZ = base.B2i32(a8&65535 == 0)
	if a8&65535 == 0 {
		goto gR
	}
	a9 = a8
gS:
	r0 = base.B2i32(a9&255 == 0)
	if a9&255 == 0 {
		goto gT
	}
	ba = a9
gU:
	r1 = base.B2i32(ba&15 == 0)
	if ba&15 == 0 {
		goto gV
	}
	bb = ba
gW:
	r2 = base.B2i32(bb&3 == 0)
	if bb&3 == 0 {
		goto gX
	}
	hr = bb
gY:
	if jC != 0 {
		goto gZ
	}
	fs = 32
g0:
	if a8&65535 == 0 {
		goto g1
	}
	ft = fs
g2:
	if a9&255 == 0 {
		goto g3
	}
	fu = ft
g4:
	if ba&15 == 0 {
		goto g5
	}
	fv = fu
g6:
	if bb&3 == 0 {
		goto g7
	}
	jD = fv
g8:
	fw = (base.I32_wrap_i64(hr)^-1)&1 + jD
aX:
	jE = fw + fn
	if jE <= jz {
		dz = eI
		bi = jE
		goto gM
	}
aW:
	mJ = 0
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	r3 = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(e)), 65535, base.Ui32(int32(1))))
	r4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[10]))))
	if r4 != 0 {
		goto g9
	}
ha:
	dB = m.G3
	if guarded && uint64(dB) >= m.MaxMem || !guarded && uint64(dB)|(m.MemSize.Load()-uint64(dB+4)) >= 1<<48 {
		panic(oob{})
	}
	r5 = *(*int32)(unsafe.Add(a, uint64(dB)))
	if r5 != 0 {
		goto hb
	}
	m.G2 = 1
hc:
	m.StepsLeft = b - 1
	Fn164(m)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if guarded && uint64(X+8) >= m.MaxMem || !guarded && uint64(X+8)|(m.MemSize.Load()-uint64(X+8+4)) >= 1<<48 {
		panic(oob{})
	}
	r6 = *(*int32)(unsafe.Add(a, uint64(X+8)))
	if r6 != 0 {
		goto N
	}
	if guarded && uint64(X) >= m.MaxMem || !guarded && uint64(X)|(m.MemSize.Load()-uint64(X+8)) >= 1<<48 {
		panic(oob{})
	}
	mK = *(*int64)(unsafe.Add(a, uint64(X)))
	if mK&16 == 0 {
		goto N
	}
	r7 = m.G2
	if r7 == 0 {
		goto N
	}
hd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1106(m, 1)
	a = m.M
	b = m.StepsLeft
	mL = *(*int64)(unsafe.Add(a, uint64(X)))
	if mL&16 != 0 {
		goto hd
	}
he:
	mM = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, _consts[6])) = mM
	if !guarded && m.MemSize.Load() < uint64(_consts[76]) {
		panic(oob{})
	}
	fx = *(*int32)(unsafe.Add(a, _consts[77]))
	if !guarded && m.MemSize.Load() < uint64(_consts[40]) {
		panic(oob{})
	}
	b2 = *(*int64)(unsafe.Add(a, _consts[41]))
	if b2 == 0 {
		goto hf
	}
	if guarded && uint64(b2) >= m.MaxMem || !guarded && uint64(b2)|(m.MemSize.Load()-uint64(b2+4)) >= 1<<48 {
		panic(oob{})
	}
	r8 = *(*int32)(unsafe.Add(a, uint64(b2)))
	jF = base.B2i32(r8 != 0)
hg:
	d6 = *(*int32)(unsafe.Add(a, _consts[37]))
	if fx <= 0 {
		d7 = d6
		goto O
	}
	if jF != 0 {
		d7 = d6
		goto O
	}
	mN = *(*int64)(unsafe.Add(a, _consts[17]))
	mO = base.I64_rem_u_s(int64(uint64(mN)>>2), base.I64_extend_i32_s(fx*d6*3))
	if mO != 0 {
		d7 = d6
		goto O
	}
	dC = m.G1
	if guarded && uint64(dC+24) >= m.MaxMem || !guarded && uint64(dC+24)|(m.MemSize.Load()-uint64(dC+24+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(dC+24))) = 1026
	m.StepsLeft = b - 1
	mP = Fn1949(m, base.I64_extend_i32_u(fx))
	a = m.M
	b = m.StepsLeft
	r9 = *(*int32)(unsafe.Add(a, _consts[37]))
	d7 = r9
O:
	hs = 640
	ht = e + hs
	if uint64(ht) < uint64(base.I64_extend_i32_s(d7)*hs+2199168) {
		e = ht
		fl = fm
		goto gh
	}
	jG = fm
	goto dE
gi:
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+4)) >= 1<<48 {
		panic(oob{})
	}
	js = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(e))), base.Ui32(int32(65536))))
	jt = int32(uint32(js) >> 16)
	if jt == js&65535 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn226(m, e, jt)
	a = m.M
	b = m.StepsLeft
	goto M
gj:
	rP = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint64(e))), base.Ui32(cy), base.Ui32(cy+65536)))
	if rP == cy {
		goto M
	}
	goto gk
gl:
	m.StepsLeft = b - 1
	rS = Fn1801(m, e, b0+122304)
	a = m.M
	b = m.StepsLeft
	ju = rS | fl
	goto gm
gn:
	fm = 1
	goto gp
gq:
	jx = 64
	goto gL
gr:
	a4 = b1
	goto gs
gt:
	a5 = int64(uint64(a4) >> 16)
	goto gu
gv:
	a6 = int64(uint64(a5) >> 8)
	goto gw
gx:
	a7 = int64(uint64(a6) >> 4)
	goto gy
gz:
	ho = int64(uint64(a7) >> 2)
	goto gA
gB:
	fo = 0
	goto gC
gD:
	fp = fo | 16
	goto gE
gF:
	fq = fp | 8
	goto gG
gH:
	fr = fq | 4
	goto gI
gJ:
	jw = fr + 2
	goto gK
gN:
	if guarded && uint64(base.I64_extend_i32_s(bi)<<3+12018992) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(bi)<<3+12018992)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(bi)<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	ai = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(bi)<<3+12018992)))
	if guarded && uint64(ai+122536) >= m.MaxMem || !guarded && uint64(ai+122536)|(m.MemSize.Load()-uint64(ai+122536+8)) >= 1<<48 {
		panic(oob{})
	}
	mI = *(*int64)(unsafe.Add(a, uint64(ai+122536)))
	if guarded && uint64(ai+122344) >= m.MaxMem || !guarded && uint64(ai+122344)|(m.MemSize.Load()-uint64(ai+122344+8)) >= 1<<48 {
		panic(oob{})
	}
	hq = *(*int64)(unsafe.Add(a, uint64(ai+122344)))
	if mI < hp {
		goto hh
	}
	eH = hq | dz
hi:
	*(*int64)(unsafe.Add(a, uint64(hn))) = eH
	eI = eH
	goto gO
hh:
	eH = dz & (hq ^ -1)
	goto hi
gP:
	a8 = dA
	goto gQ
gR:
	a9 = int64(uint64(a8) >> 16)
	goto gS
gT:
	ba = int64(uint64(a9) >> 8)
	goto gU
gV:
	bb = int64(uint64(ba) >> 4)
	goto gW
gX:
	hr = int64(uint64(bb) >> 2)
	goto gY
gZ:
	fs = 0
	goto g0
g1:
	ft = fs | 16
	goto g2
g3:
	fu = ft | 8
	goto g4
g5:
	fv = fu | 4
	goto g6
g7:
	jD = fv + 2
	goto g8
g9:
	m.StepsLeft = b - 1
	Fn227(m, e)
	a = m.M
	b = m.StepsLeft
	goto ha
hb:
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
	goto hc
N:
	m.StepsLeft = b - 1
	Fn1797(m)
	a = m.M
	b = m.StepsLeft
	goto he
hf:
	jF = 0
	goto hg
dF:
	jI = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[8])), base.Ui32(int32(65536))))
	jJ = int32(uint32(jI) >> 16)
	if jJ == jI&65535 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn226(m, hu, jJ)
	a = m.M
	b = m.StepsLeft
	goto F
dG:
	sb = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[8])), base.Ui32(cz), base.Ui32(cz+65536)))
	if sb == cz {
		goto F
	}
	goto dH
dI:
	if guarded && uint64(g+122440) >= m.MaxMem || !guarded && uint64(g+122440)|(m.MemSize.Load()-uint64(g+122440+8)) >= 1<<48 {
		panic(oob{})
	}
	dF = *(*int64)(unsafe.Add(a, uint64(g+122440)))
	if guarded && uint64(dF) >= m.MaxMem || !guarded && uint64(dF)|(m.MemSize.Load()-uint64(dF+8)) >= 1<<48 {
		panic(oob{})
	}
	mT = *(*int64)(unsafe.Add(a, uint64(dF)))
	jK = base.B2i32(mT != 0)
	goto dJ
dK:
	hw = 0
	if !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l)+24)) = hw
	*(*int64)(unsafe.Add(a, uint64(l)+16)) = hw
	mU = *(*int64)(unsafe.Add(a, _consts[17]))
	hx = 7
	hy = -4
	*(*int64)(unsafe.Add(a, uint64(l)+16)) = (mU + hx) & hy
	mV = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint64(l)+24)) = (mV + hx) & hy
	bc = l + 16
	d9 = 0
	sf = int32(*(*uint8)(unsafe.Add(a, uint64(g+122576))))
	if sf&1 != 0 {
		goto aY
	}
	sg = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if sg != 0 {
		goto aY
	}
	sh = 1
	*(*uint8)(unsafe.Add(a, _consts[78])) = uint8(sh)
	hz = 0
	m.StepsLeft = b - 1
	Fn427(m, 192970, 548, hz, hz)
	a = m.M
	b = m.StepsLeft
aY:
	E = g + 122440
	if guarded && uint64(E) >= m.MaxMem || !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+8)) >= 1<<48 {
		panic(oob{})
	}
	b4 = *(*int64)(unsafe.Add(a, uint64(E)))
	if guarded && uint64(b4) >= m.MaxMem || !guarded && uint64(b4)|(m.MemSize.Load()-uint64(b4+8)) >= 1<<48 {
		panic(oob{})
	}
	mW = *(*int64)(unsafe.Add(a, uint64(b4)))
	if mW == 0 {
		ea = d9
		goto q
	}
	hA = *(*int64)(unsafe.Add(a, uint64(g+122448)))
	mX = *(*int64)(unsafe.Add(a, uint64(g+122456)))
	if hA != mX {
		goto hj
	}
hk:
	if hA == b4 {
		goto aZ
	}
	m0 = *(*int64)(unsafe.Add(a, uint64(g+122488)))
	m1 = *(*int64)(unsafe.Add(a, uint64(bc)))
	if 0 <= m0-m1 {
		goto aZ
	}
	jL = d9
	dG = 1
hl:
	b5 = dG << 3
	if guarded && uint64(E+b5) >= m.MaxMem || !guarded && uint64(E+b5)|(m.MemSize.Load()-uint64(E+b5+8)) >= 1<<48 {
		panic(oob{})
	}
	dH = *(*int64)(unsafe.Add(a, uint64(E+b5)))
	if guarded && uint64(dH) >= m.MaxMem || !guarded && uint64(dH)|(m.MemSize.Load()-uint64(dH+8)) >= 1<<48 {
		panic(oob{})
	}
	m2 = *(*int64)(unsafe.Add(a, uint64(dH)))
	if m2 == 0 {
		ea = d9
		goto q
	}
	hB = g + 122544
	eL = hB + b5
	b6 = eL + 16
	if guarded && uint64(b6) >= m.MaxMem || !guarded && uint64(b6)|(m.MemSize.Load()-uint64(b6+8)) >= 1<<48 {
		panic(oob{})
	}
	hC = *(*int64)(unsafe.Add(a, uint64(b6)))
	if hC != 0 {
		goto hm
	}
hn:
	hD = dG + 3
	if hD == 4 {
		goto a0
	}
	b8 = hB + hD<<3
	if guarded && uint64(b8) >= m.MaxMem || !guarded && uint64(b8)|(m.MemSize.Load()-uint64(b8+8)) >= 1<<48 {
		panic(oob{})
	}
	hE = *(*int64)(unsafe.Add(a, uint64(b8)))
	if hE == 0 {
		goto a0
	}
	b9 = eL + 8
	if guarded && uint64(b9) >= m.MaxMem || !guarded && uint64(b9)|(m.MemSize.Load()-uint64(b9+8)) >= 1<<48 {
		panic(oob{})
	}
	m4 = *(*int64)(unsafe.Add(a, uint64(b9)))
	*(*int64)(unsafe.Add(a, uint64(b9))) = m4 + hE
	*(*int64)(unsafe.Add(a, uint64(b8))) = 0
a0:
	ca = dG + 1
	hF = g + 122464
	m5 = *(*int64)(unsafe.Add(a, uint64(hF)))
	if guarded && uint64(E+ca<<3) >= m.MaxMem || !guarded && uint64(E+ca<<3)|(m.MemSize.Load()-uint64(E+ca<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(E+ca<<3))) = m5
	aw = g + 122472 + ca<<4
	m6 = *(*int64)(unsafe.Add(a, uint64(bc)))
	if guarded && uint64(aw) >= m.MaxMem || !guarded && uint64(aw)|(m.MemSize.Load()-uint64(aw+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aw))) = m6
	m7 = *(*int64)(unsafe.Add(a, uint64(bc)+8))
	if !guarded && uint64(aw)|(m.MemSize.Load()-uint64(aw+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aw)+8)) = m7
	if jL == 0 {
		ea = 1
		goto q
	}
	m8 = *(*int64)(unsafe.Add(a, uint64(hF)))
	*(*int64)(unsafe.Add(a, uint64(g+122456))) = m8
	m9 = *(*int64)(unsafe.Add(a, uint64(bc)))
	*(*int64)(unsafe.Add(a, uint64(g+122504))) = m9
	na = *(*int64)(unsafe.Add(a, uint64(bc)+8))
	*(*int64)(unsafe.Add(a, uint64(g+122512))) = na
	jM = 1
ho:
	if jM != 0 {
		goto hp
	}
	jN = d8
hq:
	jO = jN
	goto dL
q:
	jM = ea
	goto ho
hr:
	ea = d9
	goto q
hj:
	mY = *(*int64)(unsafe.Add(a, uint64(g+122504)))
	mZ = *(*int64)(unsafe.Add(a, uint64(bc)))
	if mY-mZ < 0 {
		goto hr
	}
	goto hk
aZ:
	jL = 1
	dG = 0
	goto hl
hm:
	b7 = eL + 8
	if guarded && uint64(b7) >= m.MaxMem || !guarded && uint64(b7)|(m.MemSize.Load()-uint64(b7+8)) >= 1<<48 {
		panic(oob{})
	}
	m3 = *(*int64)(unsafe.Add(a, uint64(b7)))
	*(*int64)(unsafe.Add(a, uint64(b7))) = m3 + hC
	*(*int64)(unsafe.Add(a, uint64(b6))) = 0
	goto hn
hp:
	eM = 2199168
	cb = *(*int64)(unsafe.Add(a, uint64(l)+16))
	eb = 0
	h = eM
hs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = base.B2i32(h == eM)
	if az == 0 {
		goto ht
	}
hu:
	bd = h + 16
	if guarded && uint64(bd) >= m.MaxMem || !guarded && uint64(bd)|(m.MemSize.Load()-uint64(bd+8)) >= 1<<48 {
		panic(oob{})
	}
	nb = *(*int64)(unsafe.Add(a, uint64(bd)))
	if 0 <= nb-cb {
		fz = az
		goto a1
	}
	ax = h + 8
	if guarded && uint64(ax) >= m.MaxMem || !guarded && uint64(ax)|(m.MemSize.Load()-uint64(ax+8)) >= 1<<48 {
		panic(oob{})
	}
	nc = *(*int64)(unsafe.Add(a, uint64(ax)))
	if (cb-1)&-4-nc < 0 {
		fz = az
		goto a1
	}
	if eM == h {
		goto hv
	}
	nd = *(*int64)(unsafe.Add(a, uint64(ax)))
	if nd&3 == 0 {
		goto hw
	}
	fz = 0
a1:
	cA = eb
	cB = fz
r:
	hH = h + 16
	hI = *(*int64)(unsafe.Add(a, uint64(hH)))
	if cb-hI < 0 {
		goto hx
	}
hy:
	if cB == 0 {
		goto hz
	}
hA:
	jN = cA
	goto hq
hB:
	ni = *(*int64)(unsafe.Add(a, _consts[17]))
	if ni&3 != 0 {
		cA = eb
		cB = az
		goto r
	}
	nj = 2199920
	sk = int32(*(*uint16)(unsafe.Add(a, _consts[1])))
	sl = sk | 1
	*(*uint16)(unsafe.Add(a, _consts[1])) = uint16(sl)
	nk = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, _consts[79])) = nk
	nl = *(*int64)(unsafe.Add(a, _consts[45]))
	if nl != 0 {
		goto hC
	}
	cA = eb
	cB = az
	goto r
ht:
	m.StepsLeft = b - 1
	Fn1532(m, h)
	a = m.M
	b = m.StepsLeft
	goto hu
P:
	if !guarded && uint64(h+136)|(m.MemSize.Load()-uint64(h+136+8)) >= 1<<48 {
		panic(oob{})
	}
	hG = *(*int64)(unsafe.Add(a, uint64(h+136)))
	if hG != 0 {
		h = hG
		goto hs
	}
	goto hB
hD:
	if !guarded && uint64(h+136)|(m.MemSize.Load()-uint64(h+136+8)) >= 1<<48 {
		panic(oob{})
	}
	ng = *(*int64)(unsafe.Add(a, uint64(h+136)))
	if ng == 0 {
		goto P
	}
	nh = 0
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+2)) >= 1<<48 {
		panic(oob{})
	}
	si = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(h)), 65535, base.Ui32(int32(1))))
	sj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[10]))))
	if sj != 0 {
		goto hE
	}
hF:
	goto P
a2:
	cA = eb
	cB = az
	goto r
hw:
	*(*int64)(unsafe.Add(a, uint64(bd))) = cb
	nf = *(*int64)(unsafe.Add(a, uint64(ax)))
	if nf&3 == 0 {
		goto hD
	}
	goto a2
hv:
	*(*int64)(unsafe.Add(a, uint64(bd))) = cb
	ne = *(*int64)(unsafe.Add(a, uint64(ax)))
	if ne&3 != 0 {
		goto a2
	}
	goto P
hE:
	m.StepsLeft = b - 1
	Fn227(m, h)
	a = m.M
	b = m.StepsLeft
	goto hF
hC:
	cA = 1
	cB = az
	goto r
hx:
	*(*int64)(unsafe.Add(a, _consts[62])) = hI
	nm = *(*int64)(unsafe.Add(a, uint64(hH)))
	if guarded && uint64(g+122312) >= m.MaxMem || !guarded && uint64(g+122312)|(m.MemSize.Load()-uint64(g+122312+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+122312))) = nm
	goto hy
hz:
	nn = 0
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+2)) >= 1<<48 {
		panic(oob{})
	}
	sm = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(h)), 65535, base.Ui32(int32(1))))
	sn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[10]))))
	if sn != 0 {
		goto hG
	}
hH:
	goto hA
hG:
	m.StepsLeft = b - 1
	Fn227(m, h)
	a = m.M
	b = m.StepsLeft
	goto hH
dM:
	so = 1
	*(*uint16)(unsafe.Add(a, _consts[1])) = uint16(so)
	no = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, _consts[79])) = no
	goto dN
dO:
	m.StepsLeft = b - 1
	Fn227(m, 2199168)
	a = m.M
	b = m.StepsLeft
	goto dP
dQ:
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
	goto dR
aB:
	dJ = L + 16
	hK = L + 24
	m.StepsLeft = b - 1
	nr = Fn1533(m, hK)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(dJ)|(m.MemSize.Load()-uint64(dJ+4)) >= 1<<48 {
		panic(oob{})
	}
	jP = *(*int32)(unsafe.Add(a, uint64(dJ)))
	if jP != -1 {
		goto hI
	}
hJ:
	dK = L + 32
	if !guarded && uint64(dK)|(m.MemSize.Load()-uint64(dK+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, uint64(dK)))
	if w != dK {
		goto hK
	}
hL:
	m.StepsLeft = b - 1
	Fn1536(m, hK, nr)
	a = m.M
	b = m.StepsLeft
	nt = 0
	hL = 1
	if !guarded && m.MemSize.Load() < uint64(_consts[80]) {
		panic(oob{})
	}
	nu = int64(base.AtomicRmwSubU64((*uint64)(unsafe.Add(a, _consts[81])), base.Ui64(hL)))
	hM = nu - hL
	if hM < nt {
		goto hM
	}
	if hM != 0 {
		goto Q
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[82]) {
		panic(oob{})
	}
	sz = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[80])), base.Ui32(int32(1)), base.Ui32(int32(0))))
Q:
	*(*int64)(unsafe.Add(a, uint64(q))) = v
	if v == 0 {
		goto a
	}
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, uint64(v)))
	if uint64(v) < 2200296 {
		goto a3
	}
	if 2200360 < uint64(v) {
		goto a3
	}
	ay = v
	be = x
	goto g
hI:
	*(*int32)(unsafe.Add(a, uint64(dJ))) = jP + 1
	goto hJ
hK:
	Y = 8
	if guarded && uint64(w-Y) >= m.MaxMem || !guarded && uint64(w-Y)|(m.MemSize.Load()-uint64(w-Y+8)) >= 1<<48 {
		panic(oob{})
	}
	ns = *(*int64)(unsafe.Add(a, uint64(w-Y)))
	m.StepsLeft = b - 1
	sw = Fn1058(m, ns, 3, 0)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+8)) >= 1<<48 {
		panic(oob{})
	}
	cc = *(*int64)(unsafe.Add(a, uint64(w)))
	dL = w + Y
	if !guarded && uint64(dL)|(m.MemSize.Load()-uint64(dL+8)) >= 1<<48 {
		panic(oob{})
	}
	cd = *(*int64)(unsafe.Add(a, uint64(dL)))
	if guarded && uint64(cc+Y) >= m.MaxMem || !guarded && uint64(cc+Y)|(m.MemSize.Load()-uint64(cc+Y+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cc+Y))) = cd
	if guarded && uint64(cd) >= m.MaxMem || !guarded && uint64(cd)|(m.MemSize.Load()-uint64(cd+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cd))) = cc
	*(*int64)(unsafe.Add(a, uint64(w))) = w
	*(*int64)(unsafe.Add(a, uint64(dL))) = w
	goto hL
hM:
	sx = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if sx != 0 {
		goto Q
	}
	sy = 1
	*(*uint8)(unsafe.Add(a, _consts[83])) = uint8(sy)
	hN = 0
	m.StepsLeft = b - 1
	Fn427(m, 187553, 1655, hN, hN)
	a = m.M
	b = m.StepsLeft
	goto Q
a3:
	dM = v + 16
	hO = v + 24
	m.StepsLeft = b - 1
	nv = Fn1533(m, hO)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(dM)|(m.MemSize.Load()-uint64(dM+4)) >= 1<<48 {
		panic(oob{})
	}
	jQ = *(*int32)(unsafe.Add(a, uint64(dM)))
	if jQ != -1 {
		goto hN
	}
hO:
	dN = v + 32
	if !guarded && uint64(dN)|(m.MemSize.Load()-uint64(dN+8)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(a, uint64(dN)))
	if y != dN {
		goto hP
	}
hQ:
	m.StepsLeft = b - 1
	Fn1536(m, hO, nv)
	a = m.M
	b = m.StepsLeft
	nx = 0
	hP = 1
	ny = int64(base.AtomicRmwSubU64((*uint64)(unsafe.Add(a, _consts[81])), base.Ui64(hP)))
	hQ = ny - hP
	if nx <= hQ {
		goto hR
	}
	sC = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if sC != 0 {
		goto R
	}
	sD = 1
	*(*uint8)(unsafe.Add(a, _consts[83])) = uint8(sD)
	hR = 0
	m.StepsLeft = b - 1
	Fn427(m, 187553, 1655, hR, hR)
	a = m.M
	b = m.StepsLeft
R:
	*(*int64)(unsafe.Add(a, uint64(q))) = x
	if x == 0 {
		goto a
	}
	if guarded && uint64(x) >= m.MaxMem || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+8)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int64)(unsafe.Add(a, uint64(x)))
	if uint64(x) < 2200296 {
		goto a4
	}
	if 2200360 < uint64(x) {
		goto a4
	}
	ay = x
	be = z
	goto g
hN:
	*(*int32)(unsafe.Add(a, uint64(dM))) = jQ + 1
	goto hO
hP:
	Z = 8
	if guarded && uint64(y-Z) >= m.MaxMem || !guarded && uint64(y-Z)|(m.MemSize.Load()-uint64(y-Z+8)) >= 1<<48 {
		panic(oob{})
	}
	nw = *(*int64)(unsafe.Add(a, uint64(y-Z)))
	m.StepsLeft = b - 1
	sA = Fn1058(m, nw, 3, 0)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(y) >= m.MaxMem || !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+8)) >= 1<<48 {
		panic(oob{})
	}
	ce = *(*int64)(unsafe.Add(a, uint64(y)))
	dO = y + Z
	if !guarded && uint64(dO)|(m.MemSize.Load()-uint64(dO+8)) >= 1<<48 {
		panic(oob{})
	}
	cf = *(*int64)(unsafe.Add(a, uint64(dO)))
	if guarded && uint64(ce+Z) >= m.MaxMem || !guarded && uint64(ce+Z)|(m.MemSize.Load()-uint64(ce+Z+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ce+Z))) = cf
	if guarded && uint64(cf) >= m.MaxMem || !guarded && uint64(cf)|(m.MemSize.Load()-uint64(cf+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cf))) = ce
	*(*int64)(unsafe.Add(a, uint64(y))) = y
	*(*int64)(unsafe.Add(a, uint64(dO))) = y
	goto hQ
hR:
	if hQ != 0 {
		goto R
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[82]) {
		panic(oob{})
	}
	sB = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[80])), base.Ui32(int32(1)), base.Ui32(int32(0))))
	goto R
a4:
	dP = x + 16
	hS = x + 24
	m.StepsLeft = b - 1
	nz = Fn1533(m, hS)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(dP)|(m.MemSize.Load()-uint64(dP+4)) >= 1<<48 {
		panic(oob{})
	}
	jR = *(*int32)(unsafe.Add(a, uint64(dP)))
	if jR != -1 {
		goto hS
	}
hT:
	dQ = x + 32
	if !guarded && uint64(dQ)|(m.MemSize.Load()-uint64(dQ+8)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int64)(unsafe.Add(a, uint64(dQ)))
	if A != dQ {
		goto hU
	}
hV:
	m.StepsLeft = b - 1
	Fn1536(m, hS, nz)
	a = m.M
	b = m.StepsLeft
	nB = 0
	hT = 1
	nC = int64(base.AtomicRmwSubU64((*uint64)(unsafe.Add(a, _consts[81])), base.Ui64(hT)))
	hU = nC - hT
	if nB <= hU {
		goto hW
	}
	sG = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if sG != 0 {
		goto S
	}
	sH = 1
	*(*uint8)(unsafe.Add(a, _consts[83])) = uint8(sH)
	hV = 0
	m.StepsLeft = b - 1
	Fn427(m, 187553, 1655, hV, hV)
	a = m.M
	b = m.StepsLeft
S:
	*(*int64)(unsafe.Add(a, uint64(q))) = z
	if z == 0 {
		goto a
	}
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+8)) >= 1<<48 {
		panic(oob{})
	}
	B = *(*int64)(unsafe.Add(a, uint64(z)))
	if uint64(z) < 2200296 {
		goto a5
	}
	if 2200360 < uint64(z) {
		goto a5
	}
	ay = z
	be = B
	goto g
hS:
	*(*int32)(unsafe.Add(a, uint64(dP))) = jR + 1
	goto hT
hU:
	aa = 8
	if guarded && uint64(A-aa) >= m.MaxMem || !guarded && uint64(A-aa)|(m.MemSize.Load()-uint64(A-aa+8)) >= 1<<48 {
		panic(oob{})
	}
	nA = *(*int64)(unsafe.Add(a, uint64(A-aa)))
	m.StepsLeft = b - 1
	sE = Fn1058(m, nA, 3, 0)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(A) >= m.MaxMem || !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+8)) >= 1<<48 {
		panic(oob{})
	}
	cg = *(*int64)(unsafe.Add(a, uint64(A)))
	dR = A + aa
	if !guarded && uint64(dR)|(m.MemSize.Load()-uint64(dR+8)) >= 1<<48 {
		panic(oob{})
	}
	ch = *(*int64)(unsafe.Add(a, uint64(dR)))
	if guarded && uint64(cg+aa) >= m.MaxMem || !guarded && uint64(cg+aa)|(m.MemSize.Load()-uint64(cg+aa+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cg+aa))) = ch
	if guarded && uint64(ch) >= m.MaxMem || !guarded && uint64(ch)|(m.MemSize.Load()-uint64(ch+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ch))) = cg
	*(*int64)(unsafe.Add(a, uint64(A))) = A
	*(*int64)(unsafe.Add(a, uint64(dR))) = A
	goto hV
hW:
	if hU != 0 {
		goto S
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[82]) {
		panic(oob{})
	}
	sF = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[80])), base.Ui32(int32(1)), base.Ui32(int32(0))))
	goto S
a5:
	dS = z + 16
	hW = z + 24
	m.StepsLeft = b - 1
	nD = Fn1533(m, hW)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(dS)|(m.MemSize.Load()-uint64(dS+4)) >= 1<<48 {
		panic(oob{})
	}
	jS = *(*int32)(unsafe.Add(a, uint64(dS)))
	if jS != -1 {
		goto hX
	}
hY:
	dT = z + 32
	if !guarded && uint64(dT)|(m.MemSize.Load()-uint64(dT+8)) >= 1<<48 {
		panic(oob{})
	}
	C = *(*int64)(unsafe.Add(a, uint64(dT)))
	if C != dT {
		goto hZ
	}
h0:
	m.StepsLeft = b - 1
	Fn1536(m, hW, nD)
	a = m.M
	b = m.StepsLeft
	nF = 0
	hX = 1
	nG = int64(base.AtomicRmwSubU64((*uint64)(unsafe.Add(a, _consts[81])), base.Ui64(hX)))
	hY = nG - hX
	if nF <= hY {
		goto h1
	}
	sK = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if sK != 0 {
		goto T
	}
	sL = 1
	*(*uint8)(unsafe.Add(a, _consts[83])) = uint8(sL)
	hZ = 0
	m.StepsLeft = b - 1
	Fn427(m, 187553, 1655, hZ, hZ)
	a = m.M
	b = m.StepsLeft
T:
	*(*int64)(unsafe.Add(a, uint64(q))) = B
	if B == 0 {
		goto a
	}
	if guarded && uint64(B) >= m.MaxMem || !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+8)) >= 1<<48 {
		panic(oob{})
	}
	aj = *(*int64)(unsafe.Add(a, uint64(B)))
	if uint64(B) < 2200296 {
		goto a6
	}
	if 2200360 < uint64(B) {
		goto a6
	}
	ay = B
	be = aj
	goto g
hX:
	*(*int32)(unsafe.Add(a, uint64(dS))) = jS + 1
	goto hY
hZ:
	ab = 8
	if guarded && uint64(C-ab) >= m.MaxMem || !guarded && uint64(C-ab)|(m.MemSize.Load()-uint64(C-ab+8)) >= 1<<48 {
		panic(oob{})
	}
	nE = *(*int64)(unsafe.Add(a, uint64(C-ab)))
	m.StepsLeft = b - 1
	sI = Fn1058(m, nE, 3, 0)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(C) >= m.MaxMem || !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+8)) >= 1<<48 {
		panic(oob{})
	}
	ci = *(*int64)(unsafe.Add(a, uint64(C)))
	dU = C + ab
	if !guarded && uint64(dU)|(m.MemSize.Load()-uint64(dU+8)) >= 1<<48 {
		panic(oob{})
	}
	cj = *(*int64)(unsafe.Add(a, uint64(dU)))
	if guarded && uint64(ci+ab) >= m.MaxMem || !guarded && uint64(ci+ab)|(m.MemSize.Load()-uint64(ci+ab+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ci+ab))) = cj
	if guarded && uint64(cj) >= m.MaxMem || !guarded && uint64(cj)|(m.MemSize.Load()-uint64(cj+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cj))) = ci
	*(*int64)(unsafe.Add(a, uint64(C))) = C
	*(*int64)(unsafe.Add(a, uint64(dU))) = C
	goto h0
h1:
	if hY != 0 {
		goto T
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[82]) {
		panic(oob{})
	}
	sJ = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[80])), base.Ui32(int32(1)), base.Ui32(int32(0))))
	goto T
a6:
	dV = B + 16
	h0 = B + 24
	m.StepsLeft = b - 1
	nH = Fn1533(m, h0)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(dV)|(m.MemSize.Load()-uint64(dV+4)) >= 1<<48 {
		panic(oob{})
	}
	jT = *(*int32)(unsafe.Add(a, uint64(dV)))
	if jT != -1 {
		goto h2
	}
h3:
	dW = B + 32
	if !guarded && uint64(dW)|(m.MemSize.Load()-uint64(dW+8)) >= 1<<48 {
		panic(oob{})
	}
	D = *(*int64)(unsafe.Add(a, uint64(dW)))
	if D != dW {
		goto h4
	}
h5:
	m.StepsLeft = b - 1
	Fn1536(m, h0, nH)
	a = m.M
	b = m.StepsLeft
	nJ = 0
	h1 = 1
	nK = int64(base.AtomicRmwSubU64((*uint64)(unsafe.Add(a, _consts[81])), base.Ui64(h1)))
	h2 = nK - h1
	if nJ <= h2 {
		goto h6
	}
	sO = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if sO != 0 {
		goto U
	}
	sP = 1
	*(*uint8)(unsafe.Add(a, _consts[83])) = uint8(sP)
	h3 = 0
	m.StepsLeft = b - 1
	Fn427(m, 187553, 1655, h3, h3)
	a = m.M
	b = m.StepsLeft
U:
	*(*int64)(unsafe.Add(a, uint64(q))) = aj
	if aj == 0 {
		goto a
	}
	if guarded && uint64(aj) >= m.MaxMem || !guarded && uint64(aj)|(m.MemSize.Load()-uint64(aj+8)) >= 1<<48 {
		panic(oob{})
	}
	nL = *(*int64)(unsafe.Add(a, uint64(aj)))
	ay = aj
	be = nL
	goto g
h2:
	*(*int32)(unsafe.Add(a, uint64(dV))) = jT + 1
	goto h3
h4:
	ac = 8
	if guarded && uint64(D-ac) >= m.MaxMem || !guarded && uint64(D-ac)|(m.MemSize.Load()-uint64(D-ac+8)) >= 1<<48 {
		panic(oob{})
	}
	nI = *(*int64)(unsafe.Add(a, uint64(D-ac)))
	m.StepsLeft = b - 1
	sM = Fn1058(m, nI, 3, 0)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+8)) >= 1<<48 {
		panic(oob{})
	}
	ck = *(*int64)(unsafe.Add(a, uint64(D)))
	dX = D + ac
	if !guarded && uint64(dX)|(m.MemSize.Load()-uint64(dX+8)) >= 1<<48 {
		panic(oob{})
	}
	cl = *(*int64)(unsafe.Add(a, uint64(dX)))
	if guarded && uint64(ck+ac) >= m.MaxMem || !guarded && uint64(ck+ac)|(m.MemSize.Load()-uint64(ck+ac+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ck+ac))) = cl
	if guarded && uint64(cl) >= m.MaxMem || !guarded && uint64(cl)|(m.MemSize.Load()-uint64(cl+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cl))) = ck
	*(*int64)(unsafe.Add(a, uint64(D))) = D
	*(*int64)(unsafe.Add(a, uint64(dX))) = D
	goto h5
h6:
	if h2 != 0 {
		goto U
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[82]) {
		panic(oob{})
	}
	sN = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[80])), base.Ui32(int32(1)), base.Ui32(int32(0))))
	goto U
aD:
	m.StepsLeft = b - 1
	Fn727(m, 16, nO, h4)
	a = m.M
	b = m.StepsLeft
	fB = 1
	goto aC
aE:
	m.G2 = jV
	goto dS
y:
	m.StepsLeft = b - 1
	Fn1797(m)
	a = m.M
	b = m.StepsLeft
	goto bK
bL:
	if !guarded && uint64(ak+44)|(m.MemSize.Load()-uint64(ak+44+4)) >= 1<<48 {
		panic(oob{})
	}
	sY = *(*int32)(unsafe.Add(a, uint64(ak+44)))
	if sY&8388608 == 0 {
		goto bM
	}
	goto ag
	goto ag
}
func Fn3079(m *base.Module, l0 int32, l1 int32) int64 {
	var l6 uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var eM, dm, l7, eN, eO, l8, l9, d, gP, gQ, ma, mb, eP, gR, gS, mc int64
	var md, eQ, me, gT, eR, mf, mg, eS, gU, gV, mh, mi, eT, dn, gW, gX int64
	var gY, N, gZ, mj, O, g0, aZ, a0, a1, a2, g1, mk, a3, g2, ax, g3 int64
	var a4, a5, a6, a7, g4, g5, ml, bT, g6, do, mm, eU, bU, g7, a8, g8 int64
	var eV, eW, eX, bV, eY, eZ, e0, bW, dp, E, e1, bX, e2, g9, ha, hb int64
	var hc, ad, ae, af, U, f, F, ag, ay, D, az, r, aA, a9, P, mn int64
	var g, dq, mo, mp, o, mq, hd, mr, ms, mt, mu, dr, he, hf, V, mv int64
	var hg, hh, bY, mw, mx, hi, hj, hk, bZ, my, hl, hm, b0, mz, mA, hn int64
	var mB, ds, e3, c, aB, ba, bb, bc, bd, ho, dt, mC, G, J, aC, hp int64
	var hq, du, hr, hs, mD, mE, be, dv, e4, e5, dw, ht, e6, e7, e8, e9 int64
	var dx, hu, hv, hw, hx, hy, hz, K, mF, ah, mG, fa, fb, hA, mH, b1 int64
	var fc, hB, hC, hD, bf, mI, dy, mJ, hE, mK, b2, mL, hF, mM, hG, hH int64
	var hI, hJ, hK, hL, bg, fd, mN, hM, dz, hN, bh, dA, b3, hO, fe, hP int64
	var hQ, hR, hS, hT, hU, dB, l, hV, mO, aD, dC, mP, b4, mQ, hW, mR int64
	var ff, hX, mS, mT, hY, hZ, h0, x, mU, mV, h1, mW, mX, fg, mY, mZ int64
	var m0, b5, m1, h2, m2, h3, m3, q, m4, fh, h4, m5, m6, h5, h6, h7 int64
	var y, m7, m8, h8, m9, na, fi, nb, nc, nd, b6, ne, nf, h9, bi, ng int64
	var nh, ni, fj, ia, b7, ib, ic, id, ie, bj, dD, dE, bk, nj, dF, b8 int64
	var ig, b9, bl, nk, ih, nl, ii, ca, ij, nm, nn, ik, no, np, j, cb int64
	var il, z, im, ai, in, io, cc, nq, nr, ns, nt, nu, cd, W, dG, ce int64
	var cf, nv, aE, aF, nw, bm, cg, ch, aj, ak, nx, ci, dH, cj, ck, ip int64
	var iq, cl, ny, cm, ir, nz, cn, al, nA, nB, nC, dI, nD, is, co, dJ int64
	var am, it, nE, cp, dK, cq, cr, iu, iv, cs, nF, ct, iw, nG, cu, an int64
	var nH, nI, nJ, dL, nK, ix, cv, dM, ao, nL, cw, dN, cx, cy, iy, iz int64
	var cz, nM, cA, iA, nN, cB, ap, nO, nP, nQ, dO, nR, iB, cC, dP, iC int64
	var bn, bo, bp, bq, iD, H, dQ, iE, br, aG, iF, u, nS, nT, bs, cD int64
	var fk, dR, dS, dT, iG, iH, fl, fm, iI, iJ, iK, iL, iM, iN, iO, dU int64
	var aH, iP, nU, aI, dV, nV, cE, nW, iQ, nX, nY, iR, iS, fn, iT, nZ int64
	var n0, iU, iV, cF, iW, n1, w, fo, n2, dW, aq, fp, iX, n3, dX, iY int64
	var bt, aJ, fq, fr, fs, bu, ft, fu, fv, fw, fx, fy, fz, iZ, dY, i0 int64
	var i1, i2, aK, i3, fA, dZ, i4, fB, cG, d0, cH, n4, d1, cI, i5, cJ int64
	var bv, n5, i6, n6, i7, cK, i8, i9, fC, d2, cL, ja, L, aL, bw, d3 int64
	var cM, s, n7, jb, fD, jc, jd, je, Q, X, n8, jf, aM, bx, aN, cN int64
	var jg, jh, ji, v, Y, jj, n9, jk, fE, jl, jm, jn, R, Z, jo, S int64
	var aa, jp, jq, jr, h, fF, js, fG, cO, jt, ju, jv, jw, d4, d5, oa int64
	var cP, ob, d6, d7, oc, cQ, cR, d8, cS, jx, p, jy, ar, cT, cU, by int64
	var cV, fH, cW, fI, fJ, jz, I, jA, jB, cX, jC, jD, fK, d9, fL, aO int64
	var ea, cY, od, jE, jF, jG, jH, eb, cZ, jI, fM, ec, fN, aP, ed, c0 int64
	var oe, jJ, jK, jL, jM, ee, c1, jN, jO, of, fO, e, jP, og, oh, oi int64
	var oj, ok, jQ, jR, ol, jS, jT, jU, om, jV, on, jW, oo, A, fP, fQ int64
	var op, oq, or, os, ot, jX, jY, jZ, bz, fR, ou, j0, ef, j1, c2, eg int64
	var bA, j2, fS, j3, j4, j5, j6, j7, j8, eh, n, j9, ov, aQ, ei, ow int64
	var c3, ox, ka, oy, fT, kb, oz, oA, kc, kd, ke, B, oB, oC, kf, oD int64
	var oE, fU, oF, oG, oH, c4, oI, kg, oJ, kh, bB, bC, bD, bE, c5, bF int64
	var bG, bH, bI, aR, bJ, bK, ab, c6, ki, kj, ej, ek, el, em, en, ac int64
	var eo, fV, aS, fW, oK, ep, c7, kk, bL, kl, km, c8, fX, as, aT, fY int64
	var fZ, oL, f0, f1, bM, kn, eq, ko, kp, kq, t, kr, oM, er, es, et int64
	var eu, ks, f2, c9, aU, k, da, kt, ku, kv, i, kw, f3, f4, db, kx int64
	var ky, oN, kz, f5, kA, kB, aV, oO, f6, dc, kC, kD, aW, f7, oP, ev int64
	var oQ, oR, ew, oS, oT, oU, oV, ex, f8, C, oW, oX, oY, oZ, o0, o1 int64
	var o2, ey int64
	var o3, o4, o5, T, kE, o6, o7, o8, f9, o9, pa, pb, kF, pc, pd, pe int32
	var pf, pg, ph, pi, pj, kG, kH, kI, ez, kJ, kK, pk, ga, pl, gb, pm int32
	var gc, pn, gd, po, kL, kM, pp, ge, pq, gf, pr, gg, ps, gh, pt, kN int32
	var gi, kO, gj, pu, pv, gk, gl, kP, kQ, pw, kR, kS, dd, px, at, au int32
	var eA, kT, kU, py, eB, pz, pA, bN, bO, pB, pC, pD, kV, pE, gm, pF int32
	var gn, pG, gp, pH, gq, pI, kW, eC, pJ, pK, eD, kX, gr, kY, bP, kZ int32
	var k0, k1, k2, gs, pL, pM, pN, gt, k3, k4, pO, pP, de, pQ, pR, pS int32
	var pT, pU, pV, pW, pX, k5, pY, pZ, df, p0, p1, p2, p3, p4, p5, p6 int32
	var p7, dg, p8, k6, p9, k7, k8, qa, qb, qc, k9, qd, gu, la, lb, lc int32
	var qe, qf, ld, le, lf, qg, lg, qh, lh, qi, li, qj, qk, lj, ql, lk int32
	var gv, qm, eE, qn, ll, gw, lm, ln, lo, qo, qp, qq, qr, gx, gy, gz int32
	var gA, lp, eF, qs, lq, lr, qt, qu, ls, lt, lu, gB, gC, gD, lv, qv int32
	var lw, lx, dh, qw, qx, qy, ly, lz, qz, qA, qB, eG, qC, qD, bQ, qE int32
	var qF, gE, lA, lB, lC, lD, av, lE, gF, qG, eH, lF, lG, lH, gG, di int32
	var qH, qI, lI, lJ, lK, lL, lM, aw, lN, qJ, gH, lO, gI, qK, lP, qL int32
	var lQ, qM, qN, lR, lS, qO, qP, qQ, qR, qS, qT, qU, qV, lT, aX, lU int32
	var qW, qX, dj, qY, qZ, q0, q1, q2, q3, q4, q5, gJ, lV, lW, q6, lX int32
	var lY, dk, q7, bR, bS, eI, eJ, q8, q9, ra, rb, rc, gK, gL, eK, rd int32
	var re, lZ, l2, rf, l3, l4, dl, rg, gM, aY, eL, gN, l5, gO, rh, ri int32
	var rj, rk, rl, rm, rn int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mB, mW, m9, nu, nB, nC, nI, nJ, nP, nQ, n3, oc, oD, oK, oM, oQ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = oT, oV, pk, pl, pm, pn, po, pp, pq, pr, ps, pt, pB, pE, pF, pG
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pH, pI, p9, qm, qn, qo, qp, qq, qr, qz, qC, qN, qP, q8, rl
	eM = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[84]) {
		panic(oob{})
	}
	dm = *(*int64)(unsafe.Add(a, _consts[85]))
	if guarded && uint64(dm) >= m.MaxMem || !guarded && uint64(dm)|(m.MemSize.Load()-uint64(dm+8)) >= 1<<48 {
		panic(oob{})
	}
	l7 = *(*int64)(unsafe.Add(a, uint64(dm)))
	if !guarded && m.MemSize.Load() < uint64(_consts[86]) {
		panic(oob{})
	}
	eN = *(*int64)(unsafe.Add(a, _consts[87]))
	if !guarded && m.MemSize.Load() < uint64(_consts[88]) {
		panic(oob{})
	}
	o3 = *(*int32)(unsafe.Add(a, _consts[89]))
	if base.B2i32(1 < uint32(o3)) == 0 {
		goto aq
	}
	T = l0 | 256
	if uint64(eN) <= 4096 {
		goto ar
	}
	m.StepsLeft = b - 1
	l9 = Fn3506(m, eN, T&-262147|262144)
	a = m.M
	b = m.StepsLeft
	d = l9
as:
	if d == 0 {
		f8 = eM
		goto D
	}
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d))) = d
	if !guarded && uint64(d+8)|(m.MemSize.Load()-uint64(d+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+8))) = d
	kE = *(*int32)(unsafe.Add(a, _consts[90]))
	if !guarded && uint64(d+108)|(m.MemSize.Load()-uint64(d+108+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+108))) = kE
	o6 = *(*int32)(unsafe.Add(a, _consts[89]))
	if base.B2i32(1 < uint32(o6)) == 0 {
		goto at
	}
	f9 = kE << 10
	gQ = int64(uint64(base.I64_extend_i32_s(f9)) >> 3)
	if uint32(f9) <= 32775 {
		goto au
	}
	m.StepsLeft = b - 1
	mb = Fn3506(m, gQ, T&-262147|262144)
	a = m.M
	b = m.StepsLeft
	eP = mb
av:
	*(*int64)(unsafe.Add(a, uint64(d+72))) = eP
	if eP == 0 {
		ey = d
		goto i
	}
	o9 = *(*int32)(unsafe.Add(a, _consts[89]))
	if base.B2i32(1 < uint32(o9)) == 0 {
		goto aw
	}
	kF = f9 | 64
	gS = int64(uint64(base.I64_extend_i32_s(kF)) >> 3)
	if uint32(kF) <= 32775 {
		goto ax
	}
	m.StepsLeft = b - 1
	md = Fn3506(m, gS, T&-262147|262144)
	a = m.M
	b = m.StepsLeft
	eQ = md
ay:
	*(*int64)(unsafe.Add(a, uint64(d+56))) = eQ
	if eQ == 0 {
		goto r
	}
	me = int64(*(*int32)(unsafe.Add(a, uint64(d+108))))
	pc = *(*int32)(unsafe.Add(a, _consts[89]))
	if base.B2i32(1 < uint32(pc)) == 0 {
		goto az
	}
	eR = me << 5
	if uint64(eR) <= 4096 {
		goto aA
	}
	m.StepsLeft = b - 1
	mg = Fn3506(m, eR, T&-262147|262144)
	a = m.M
	b = m.StepsLeft
	eS = mg
aB:
	*(*int64)(unsafe.Add(a, uint64(d+80))) = eS
	if eS == 0 {
		goto s
	}
	pf = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if pf == 0 {
		goto aC
	}
aD:
	dn = int64(uint64(l7) >> 12)
	kH = 0
	*(*int32)(unsafe.Add(a, uint64(d+44))) = kH
	*(*int32)(unsafe.Add(a, uint64(d+20))) = kH
	gW = d + 108
	kI = *(*int32)(unsafe.Add(a, uint64(gW)))
	ez = kI << 10
	*(*int32)(unsafe.Add(a, uint64(d+48))) = ez
	*(*int32)(unsafe.Add(a, uint64(d+40))) = ez
	*(*int32)(unsafe.Add(a, uint64(d+36))) = ez
	*(*int32)(unsafe.Add(a, uint64(d+28))) = ez
	if kI != 0 {
		goto aE
	}
	kK = 0
aF:
	*(*int32)(unsafe.Add(a, uint64(d+16))) = kK
	O = base.I64_extend32_s(dn)
	if l1 == 0 {
		goto aG
	}
	if 2 <= uint64(O) {
		goto aH
	}
	g5 = 0
aI:
	gi = base.B2i32(l1 != 2)
	if gi == 0 {
		goto aJ
	}
	gj = -1
aK:
	g6 = m.G1
	do = int64(1) << (uint(g5) % 64)
	mm = m.G0
	eU = mm - 16
	m.G0 = eU
	pu = *(*int32)(unsafe.Add(a, _consts[92]))
	if pu != 0 {
		goto aL
	}
	a8 = 2322112
aM:
	if guarded && uint64(a8) >= m.MaxMem || !guarded && uint64(a8)|(m.MemSize.Load()-uint64(a8+8)) >= 1<<48 {
		panic(oob{})
	}
	g8 = *(*int64)(unsafe.Add(a, uint64(a8)))
	if g8 == 0 {
		gK = gi
		c8 = eM
		fX = g6
		as = d
		aT = do
		fY = dn
		fZ = eU
		gL = gj
		goto E
	}
	gk = gi
	eV = g6
	eW = d
	eX = do
	bV = g8
	eY = dn
	eZ = a8
	e0 = eU
	bW = do - 1
	dp = 0 - do
	gl = gj
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = bV + 1168
	kP = 0
	kQ = m.G2
	m.G2 = kP
	pw = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if pw == kP {
		goto aO
	}
	if guarded && uint64(E) >= m.MaxMem || !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+4)) >= 1<<48 {
		panic(oob{})
	}
	dd = *(*int32)(unsafe.Add(a, uint64(E)))
	if int32(uint32(dd)>>16) == dd&65535 {
		goto aP
	}
aQ:
	m.StepsLeft = b - 1
	Fn228(m, E)
	a = m.M
	b = m.StepsLeft
F:
	e1 = base.I64_extend_i32_u(kQ)
aR:
	bX = bV + 120
	if guarded && uint64(bX) >= m.MaxMem || !guarded && uint64(bX)|(m.MemSize.Load()-uint64(bX+8)) >= 1<<48 {
		panic(oob{})
	}
	e2 = *(*int64)(unsafe.Add(a, uint64(bX)))
	g9 = (e2 + bW) & dp
	ha = bW + g9
	if uint64(ha) < uint64(e2) {
		eI = gk
		ej = eV
		ek = e1
		el = eW
		em = eX
		en = eY
		ac = eZ
		eo = e0
		fV = bW
		aS = E
		fW = dp
		eJ = gl
		goto G
	}
	at = gk
	hb = e2
	hc = ha
	ad = eV
	ae = e1
	af = eW
	U = eX
	f = g9
	F = bV
	ag = eY
	ay = eZ
	D = e0
	az = bW
	r = E
	aA = dp
	a9 = bX
	P = bV + 136
	au = gl
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(P) >= m.MaxMem || !guarded && uint64(P)|(m.MemSize.Load()-uint64(P+8)) >= 1<<48 {
		panic(oob{})
	}
	mn = *(*int64)(unsafe.Add(a, uint64(P)))
	if uint64(mn+hb) <= uint64(hc) {
		eI = at
		ej = ad
		ek = ae
		el = af
		em = U
		en = ag
		ac = ay
		eo = D
		fV = az
		aS = r
		fW = aA
		eJ = au
		goto G
	}
	g = U + f
	if uint64(f) < uint64(g) {
		goto aT
	}
aU:
	mB = 0
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+2)) >= 1<<48 {
		panic(oob{})
	}
	pB = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(r)), 65535, base.Ui32(int32(1))))
	pC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[10]))))
	if pC != 0 {
		goto aV
	}
aW:
	if ae != 1 {
		goto H
	}
	ds = m.G3
	if guarded && uint64(ds) >= m.MaxMem || !guarded && uint64(ds)|(m.MemSize.Load()-uint64(ds+4)) >= 1<<48 {
		panic(oob{})
	}
	pD = *(*int32)(unsafe.Add(a, uint64(ds)))
	if pD == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
aX:
	kV = 0
	e3 = m.G0
	c = e3 - 352
	m.G0 = c
	aB = g - f
	if g != f {
		goto aY
	}
	eC = -1
aZ:
	base.MemoryFill64(m, c+40, int32(0), int64(288))
	dt = *(*int64)(unsafe.Add(a, _consts[93]))
	if guarded && uint64(dt+f<<6) >= m.MaxMem || !guarded && uint64(dt+f<<6)|(m.MemSize.Load()-uint64(dt+f<<6+8)) >= 1<<48 {
		panic(oob{})
	}
	mC = *(*int64)(unsafe.Add(a, uint64(dt+f<<6)))
	G = c + 216
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+224)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+216)) = G
	pJ = 257
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+318)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(c)+316)) = uint16(pJ)
	*(*int32)(unsafe.Add(a, uint64(c)+296)) = -1
	*(*int64)(unsafe.Add(a, uint64(c)+224)) = G
	*(*int64)(unsafe.Add(a, uint64(c)+264)) = int64(uint64(mC)>>63)*1408 + 2319296
	pK = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+325)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+324)) = uint8(pK)
	*(*int32)(unsafe.Add(a, uint64(c)+312)) = 2
	J = m.G1
	if guarded && uint64(J+44) >= m.MaxMem || !guarded && uint64(J+44)|(m.MemSize.Load()-uint64(J+44+4)) >= 1<<48 {
		panic(oob{})
	}
	eD = *(*int32)(unsafe.Add(a, uint64(J+44)))
	if eD&269221888 != 0 {
		goto a0
	}
	bP = 11456
a1:
	if bP&-11828704 != 0 {
		gJ = -22
		goto I
	}
	*(*int32)(unsafe.Add(a, uint64(c)+292)) = bP&11456 | 16392
	aC = f & -64
	kZ = 0
	m.StepsLeft = b - 1
	k0 = Fn3831(m, aC, kZ, kZ)
	a = m.M
	b = m.StepsLeft
	if k0 != 0 {
		dg = k0
		goto t
	}
	hp = -64
	hq = (g + 63) & hp
	du = hq + hp
	m.StepsLeft = b - 1
	k1 = Fn3831(m, hq, 1, base.B2i32(aC == du))
	a = m.M
	b = m.StepsLeft
	if k1 == 0 {
		goto a2
	}
	m3 = *(*int64)(unsafe.Add(a, _consts[93]))
	k5 = k1
	q = m3 + aC<<6
a3:
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+8)) >= 1<<48 {
		panic(oob{})
	}
	m4 = *(*int64)(unsafe.Add(a, uint64(q)))
	fh = int64(uint64(m4)>>63) * 1408
	h4 = fh + 2320464
	m.StepsLeft = b - 1
	m5 = Fn1533(m, h4)
	a = m.M
	b = m.StepsLeft
	m6 = *(*int64)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	pY = Fn3383(m, q, (q-m6)>>6)
	a = m.M
	b = m.StepsLeft
	if pY == 4 {
		goto a4
	}
a5:
	m.StepsLeft = b - 1
	Fn1536(m, h4, m5)
	a = m.M
	b = m.StepsLeft
	dg = k5
t:
	if dg != 0 {
		gJ = dg
		goto I
	}
	nf = *(*int64)(unsafe.Add(a, uint64(c)+264))
	m.StepsLeft = b - 1
	Fn3403(m, nf)
	a = m.M
	b = m.StepsLeft
	h9 = 0
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+344)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+336)) = h9
	*(*int64)(unsafe.Add(a, uint64(c)+328)) = h9
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+352)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+348)) = 6
	p8 = *(*int32)(unsafe.Add(a, uint64(c)+292))
	*(*int32)(unsafe.Add(a, uint64(c)+344)) = p8
	k6 = 1
	p9 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[94])), base.Ui32(k6)))
	m.StepsLeft = b - 1
	Fn1763(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2840(m, k6)
	a = m.M
	b = m.StepsLeft
	k7 = 0
	bi = f
	k8 = kV
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(g) <= uint64(bi) {
		goto a7
	}
a8:
	if guarded && uint64(J) >= m.MaxMem || !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+8)) >= 1<<48 {
		panic(oob{})
	}
	nh = *(*int64)(unsafe.Add(a, uint64(J)))
	if nh&2 == 0 {
		goto J
	}
	if !guarded && uint64(J+1665)|(m.MemSize.Load()-uint64(J+1665+1)) >= 1<<48 {
		panic(oob{})
	}
	qa = int32(*(*uint8)(unsafe.Add(a, uint64(J+1665))))
	if qa&1 == 0 {
		goto J
	}
	gv = -4
K:
	qm = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, _consts[94])), base.Ui32(int32(1))))
	ll = gv
a9:
	m.StepsLeft = b - 1
	Fn3693(m, G)
	a = m.M
	b = m.StepsLeft
	gw = ll
ba:
	lm = gw >> 31 & gw
	switch lm + 16 {
	case 0, 16:
		goto bb
	default:
		aX = lm
	}
d:
	jX = -64
	jY = f & jX
	jZ = (g + 63) & jX
	if uint64(jY) < uint64(jZ) {
		goto bc
	}
bd:
	gJ = aX
I:
	m.G0 = c + 352
	if gJ == 0 {
		goto be
	}
	lV = 0
	lW = m.G2
	m.G2 = lV
	q6 = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if q6 == lV {
		goto bf
	}
	if !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+4)) >= 1<<48 {
		panic(oob{})
	}
	dk = *(*int32)(unsafe.Add(a, uint64(r)))
	if int32(uint32(dk)>>16) == dk&65535 {
		goto bg
	}
bh:
	m.StepsLeft = b - 1
	Fn228(m, r)
	a = m.M
	b = m.StepsLeft
L:
	kh = base.I64_extend_i32_u(lW)
bi:
	bR = at
	bB = ad
	bC = kh
	bD = af
	bE = U
	c5 = F
	bF = ag
	bG = g
	bH = ay
	bI = D
	aR = az
	bJ = r
	bK = aA
	ab = a9
	c6 = P
	bS = au
j:
	if guarded && uint64(ab) >= m.MaxMem || !guarded && uint64(ab)|(m.MemSize.Load()-uint64(ab+8)) >= 1<<48 {
		panic(oob{})
	}
	ki = *(*int64)(unsafe.Add(a, uint64(ab)))
	kj = bG + aR
	if uint64(ki) <= uint64(kj) {
		at = bR
		hb = ki
		hc = kj
		ad = bB
		ae = bC
		af = bD
		U = bE
		f = bG
		F = c5
		ag = bF
		ay = bH
		D = bI
		az = aR
		r = bJ
		aA = bK
		a9 = ab
		P = c6
		au = bS
		goto aS
	}
	eI = bR
	ej = bB
	ek = bC
	el = bD
	em = bE
	en = bF
	ac = bH
	eo = bI
	fV = aR
	aS = bJ
	fW = bK
	eJ = bS
G:
	oK = 0
	if guarded && uint64(aS) >= m.MaxMem || !guarded && uint64(aS)|(m.MemSize.Load()-uint64(aS+2)) >= 1<<48 {
		panic(oob{})
	}
	q8 = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(aS)), 65535, base.Ui32(int32(1))))
	q9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[10]))))
	if q9 != 0 {
		goto bj
	}
bk:
	if ek != 1 {
		goto M
	}
	ep = m.G3
	if guarded && uint64(ep) >= m.MaxMem || !guarded && uint64(ep)|(m.MemSize.Load()-uint64(ep+4)) >= 1<<48 {
		panic(oob{})
	}
	ra = *(*int32)(unsafe.Add(a, uint64(ep)))
	if ra == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
bl:
	if guarded && uint64(ac+24) >= m.MaxMem || !guarded && uint64(ac+24)|(m.MemSize.Load()-uint64(ac+24+4)) >= 1<<48 {
		panic(oob{})
	}
	rb = *(*int32)(unsafe.Add(a, uint64(ac+24)))
	if rb != 0 {
		goto bm
	}
	bL = ac + 16
bn:
	kl = 0
	if guarded && uint64(bL) >= m.MaxMem || !guarded && uint64(bL)|(m.MemSize.Load()-uint64(bL+8)) >= 1<<48 {
		panic(oob{})
	}
	km = *(*int64)(unsafe.Add(a, uint64(bL)))
	if km != kl {
		gk = eI
		eV = ej
		eW = el
		eX = em
		bV = km
		eY = en
		eZ = bL
		e0 = eo
		bW = fV
		dp = fW
		gl = eJ
		goto aN
	}
	gK = eI
	c8 = kl
	fX = ej
	as = el
	aT = em
	fY = en
	fZ = eo
	gL = eJ
E:
	m.G0 = fZ + 16
	if c8 == 0 {
		goto bo
	}
	if aT == 0 {
		goto N
	}
	oL = *(*int64)(unsafe.Add(a, _consts[93]))
	f0 = (c8 - oL) >> 6
	f1 = aT & 3
	if f1 == 0 {
		goto bp
	}
	bM = f0<<6 | 52
	kn = f1
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = *(*int64)(unsafe.Add(a, _consts[93]))
	if guarded && uint64(eq+bM) >= m.MaxMem || !guarded && uint64(eq+bM)|(m.MemSize.Load()-uint64(eq+bM+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(eq+bM))) = 1
	ko = kn - 1
	if ko != 0 {
		bM = bM - -64
		kn = ko
		goto bq
	}
	kp = f0 + f1
	kq = aT & -4
br:
	if uint64(aT) < 4 {
		goto N
	}
	t = kp<<6 + 244
	kr = kq
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oM = 12018920
	er = *(*int64)(unsafe.Add(a, _consts[93]))
	eK = 1
	if guarded && uint64(er+t-192) >= m.MaxMem || !guarded && uint64(er+t-192)|(m.MemSize.Load()-uint64(er+t-192+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(er+t-192))) = eK
	es = *(*int64)(unsafe.Add(a, _consts[93]))
	if guarded && uint64(es+t-128) >= m.MaxMem || !guarded && uint64(es+t-128)|(m.MemSize.Load()-uint64(es+t-128+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(es+t-128))) = eK
	et = *(*int64)(unsafe.Add(a, _consts[93]))
	if guarded && uint64(et+t+-64) >= m.MaxMem || !guarded && uint64(et+t+-64)|(m.MemSize.Load()-uint64(et+t+-64+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(et+t+-64))) = eK
	eu = *(*int64)(unsafe.Add(a, _consts[93]))
	if guarded && uint64(eu+t) >= m.MaxMem || !guarded && uint64(eu+t)|(m.MemSize.Load()-uint64(eu+t+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(eu+t))) = eK
	ks = kr - 4
	if ks != 0 {
		t = t + 256
		kr = ks
		goto bs
	}
N:
	f2 = c8
bt:
	if gK == 0 {
		goto bu
	}
bv:
	if f2 == 0 {
		C = as
		goto O
	}
	re = 1
	if guarded && uint64(as+98) >= m.MaxMem || !guarded && uint64(as+98)|(m.MemSize.Load()-uint64(as+98+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(as+98))) = uint8(re)
	aU = f2
	k = as
	da = fY
bw:
	if base.I32_wrap_i64(da) <= 0 {
		goto P
	}
	kt = 7
	ku = da & kt
	kv = 0
	if uint64(kt) <= uint64(da&2147483647-1) {
		goto bx
	}
	f4 = kv
by:
	if guarded {
		if uint64(f4<<6+aU+40) >= m.MaxMem {
			panic(oob{})
		}
	}
	db = f4<<6 + aU + 40
	kx = ku
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(db)|(m.MemSize.Load()-uint64(db+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(db))) = k
	ky = kx - 1
	if ky != 0 {
		db = db - -64
		kx = ky
		goto bz
	}
P:
	if guarded && uint64(k+88) >= m.MaxMem || !guarded && uint64(k+88)|(m.MemSize.Load()-uint64(k+88+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(k+88))) = aU
	oN = *(*int64)(unsafe.Add(a, _consts[93]))
	if guarded && uint64(k - -64) >= m.MaxMem || !guarded && uint64(k - -64)|(m.MemSize.Load()-uint64(k - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(k - -64))) = (aU - oN) << 6
	kz = 12018972
	lZ = 0
	l2 = m.G2
	m.G2 = lZ
	rf = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if rf == lZ {
		goto bA
	}
	dl = *(*int32)(unsafe.Add(a, _consts[95]))
	if int32(uint32(dl)>>16) == dl&65535 {
		goto bB
	}
bC:
	m.StepsLeft = b - 1
	Fn228(m, kz)
	a = m.M
	b = m.StepsLeft
Q:
	f5 = base.I64_extend_i32_u(l2)
bD:
	gM = 0
	if !guarded && uint64(k+108)|(m.MemSize.Load()-uint64(k+108+4)) >= 1<<48 {
		panic(oob{})
	}
	aY = *(*int32)(unsafe.Add(a, uint64(k+108)))
	kA = base.I64_extend_i32_u(gM)
	kB = int64(-1) << (uint(kA) % 64)
	aV = k + 128 + kA<<3
	eL = -64 + aY
	if eL < gM {
		goto bE
	}
	if guarded && uint64(aV) >= m.MaxMem || !guarded && uint64(aV)|(m.MemSize.Load()-uint64(aV+8)) >= 1<<48 {
		panic(oob{})
	}
	oO = *(*int64)(unsafe.Add(a, uint64(aV)))
	*(*int64)(unsafe.Add(a, uint64(aV))) = oO | kB
	f6 = aV + 8
	if uint32(eL) < 64 {
		goto bF
	}
	if guarded {
		if uint64(f6) >= m.MaxMem {
			panic(oob{})
		}
	}
	dc = f6
	gN = eL
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kC = -1
	if !guarded && uint64(dc)|(m.MemSize.Load()-uint64(dc+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dc))) = kC
	kD = dc + 8
	l5 = gN + -64
	if 127 < uint32(gN) {
		dc = kD
		gN = l5
		goto bG
	}
	aW = kD
	gO = l5
	f7 = kC
R:
	if gO != 0 {
		goto bH
	}
bI:
	ev = k + 112
	if !guarded && uint64(ev)|(m.MemSize.Load()-uint64(ev+4)) >= 1<<48 {
		panic(oob{})
	}
	rh = *(*int32)(unsafe.Add(a, uint64(ev)))
	*(*int32)(unsafe.Add(a, uint64(ev))) = aY + rh
	oQ = 12019120
	oR = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, _consts[96])) = oR + base.I64_extend_i32_s(aY)
	ew = k + 116
	if !guarded && uint64(ew)|(m.MemSize.Load()-uint64(ew+4)) >= 1<<48 {
		panic(oob{})
	}
	ri = *(*int32)(unsafe.Add(a, uint64(ew)))
	*(*int32)(unsafe.Add(a, uint64(ew))) = aY + ri
	oS = *(*int64)(unsafe.Add(a, _consts[97]))
	if k == oS {
		goto S
	}
	rj = int32(*(*uint8)(unsafe.Add(a, uint64(k+97))))
	if rj != 0 {
		goto S
	}
	oT = 12018976
	rk = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[98])) = rk + aY
S:
	oU = 12018972
	oV = 0
	rl = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[95]), 65535, base.Ui32(int32(1))))
	rm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[10]))))
	if rm != 0 {
		goto bJ
	}
bK:
	if f5 != 1 {
		goto T
	}
	ex = m.G3
	if guarded && uint64(ex) >= m.MaxMem || !guarded && uint64(ex)|(m.MemSize.Load()-uint64(ex+4)) >= 1<<48 {
		panic(oob{})
	}
	rn = *(*int32)(unsafe.Add(a, uint64(ex)))
	if rn == 0 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
bL:
	f8 = k
D:
	m.StepsLeft = b
	return f8
i:
	m.StepsLeft = b - 1
	Fn3483(m, ey)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
r:
	o2 = *(*int64)(unsafe.Add(a, uint64(d+72)))
	m.StepsLeft = b - 1
	Fn3483(m, o2)
	a = m.M
	b = m.StepsLeft
	ey = d
	goto i
s:
	o1 = *(*int64)(unsafe.Add(a, uint64(d+56)))
	m.StepsLeft = b - 1
	Fn3483(m, o1)
	a = m.M
	b = m.StepsLeft
	goto r
U:
	o0 = *(*int64)(unsafe.Add(a, uint64(d+80)))
	m.StepsLeft = b - 1
	Fn3483(m, o0)
	a = m.M
	b = m.StepsLeft
	goto s
O:
	if guarded && uint64(C+120) >= m.MaxMem || !guarded && uint64(C+120)|(m.MemSize.Load()-uint64(C+120+8)) >= 1<<48 {
		panic(oob{})
	}
	oW = *(*int64)(unsafe.Add(a, uint64(C+120)))
	m.StepsLeft = b - 1
	Fn3483(m, oW)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(C+80) >= m.MaxMem || !guarded && uint64(C+80)|(m.MemSize.Load()-uint64(C+80+8)) >= 1<<48 {
		panic(oob{})
	}
	oX = *(*int64)(unsafe.Add(a, uint64(C+80)))
	m.StepsLeft = b - 1
	Fn3483(m, oX)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(C+56) >= m.MaxMem || !guarded && uint64(C+56)|(m.MemSize.Load()-uint64(C+56+8)) >= 1<<48 {
		panic(oob{})
	}
	oY = *(*int64)(unsafe.Add(a, uint64(C+56)))
	m.StepsLeft = b - 1
	Fn3483(m, oY)
	a = m.M
	b = m.StepsLeft
	oZ = *(*int64)(unsafe.Add(a, uint64(C+72)))
	m.StepsLeft = b - 1
	Fn3483(m, oZ)
	a = m.M
	b = m.StepsLeft
	ey = C
	goto i
aq:
	o4 = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if o4 != 0 {
		f8 = eM
		goto D
	}
	o5 = 1
	*(*uint8)(unsafe.Add(a, _consts[99])) = uint8(o5)
	eO = 0
	m.StepsLeft = b - 1
	Fn427(m, 242726, 506, eO, eO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return eO
ar:
	m.StepsLeft = b - 1
	l8 = Fn3506(m, eN, T)
	a = m.M
	b = m.StepsLeft
	d = l8
	goto as
at:
	o7 = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if o7 == 0 {
		goto bM
	}
bN:
	*(*int64)(unsafe.Add(a, uint64(d+72))) = 0
	ey = d
	goto i
bM:
	o8 = 1
	*(*uint8)(unsafe.Add(a, _consts[99])) = uint8(o8)
	gP = 0
	m.StepsLeft = b - 1
	Fn427(m, 242726, 506, gP, gP)
	a = m.M
	b = m.StepsLeft
	goto bN
au:
	m.StepsLeft = b - 1
	ma = Fn3506(m, gQ, T)
	a = m.M
	b = m.StepsLeft
	eP = ma
	goto av
aw:
	pa = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if pa == 0 {
		goto bO
	}
bP:
	*(*int64)(unsafe.Add(a, uint64(d+56))) = 0
	goto r
bO:
	pb = 1
	*(*uint8)(unsafe.Add(a, _consts[99])) = uint8(pb)
	gR = 0
	m.StepsLeft = b - 1
	Fn427(m, 242726, 506, gR, gR)
	a = m.M
	b = m.StepsLeft
	goto bP
ax:
	m.StepsLeft = b - 1
	mc = Fn3506(m, gS, T)
	a = m.M
	b = m.StepsLeft
	eQ = mc
	goto ay
az:
	pd = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if pd == 0 {
		goto bQ
	}
bR:
	*(*int64)(unsafe.Add(a, uint64(d+80))) = 0
	goto s
bQ:
	pe = 1
	*(*uint8)(unsafe.Add(a, _consts[99])) = uint8(pe)
	gT = 0
	m.StepsLeft = b - 1
	Fn427(m, 242726, 506, gT, gT)
	a = m.M
	b = m.StepsLeft
	goto bR
aA:
	m.StepsLeft = b - 1
	mf = Fn3506(m, eR, T)
	a = m.M
	b = m.StepsLeft
	eS = mf
	goto aB
aC:
	pg = *(*int32)(unsafe.Add(a, uint64(d+108)))
	ph = *(*int32)(unsafe.Add(a, _consts[89]))
	if base.B2i32(1 < uint32(ph)) == 0 {
		goto bS
	}
	kG = pg << 10
	gV = base.I64_extend_i32_s(kG) << 3
	if kG == 0 {
		goto bT
	}
	m.StepsLeft = b - 1
	mi = Fn3506(m, gV, T&-262147|262144)
	a = m.M
	b = m.StepsLeft
	eT = mi
bU:
	if !guarded && uint64(d+120)|(m.MemSize.Load()-uint64(d+120+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+120))) = eT
	if eT == 0 {
		goto U
	}
	goto aD
bS:
	pi = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if pi == 0 {
		goto bV
	}
bW:
	if !guarded && uint64(d+120)|(m.MemSize.Load()-uint64(d+120+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+120))) = 0
	goto U
bV:
	pj = 1
	*(*uint8)(unsafe.Add(a, _consts[99])) = uint8(pj)
	gU = 0
	m.StepsLeft = b - 1
	Fn427(m, 242726, 506, gU, gU)
	a = m.M
	b = m.StepsLeft
	goto bW
bT:
	m.StepsLeft = b - 1
	mh = Fn3506(m, gV, T)
	a = m.M
	b = m.StepsLeft
	eT = mh
	goto bU
aE:
	gX = d + 80
	gY = *(*int64)(unsafe.Add(a, uint64(gX)))
	if guarded {
		if uint64(gY) >= m.MaxMem {
			panic(oob{})
		}
	}
	N = gY
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(N))) = 0
	if !guarded && uint64(N+24)|(m.MemSize.Load()-uint64(N+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(N+24))) = 4398046511104
	*(*int64)(unsafe.Add(a, uint64(N+16))) = 4398046512128
	*(*int32)(unsafe.Add(a, uint64(N+8))) = 1024
	gZ = N + 32
	mj = *(*int64)(unsafe.Add(a, uint64(gX)))
	kJ = *(*int32)(unsafe.Add(a, uint64(gW)))
	if gZ != mj+base.I64_extend_i32_s(kJ)<<5 {
		N = gZ
		goto bX
	}
	kK = kJ << 12
	goto aF
aG:
	if 2 <= uint64(O) {
		goto bY
	}
	kM = 0
bZ:
	mk = m.G0
	a3 = mk - 32
	m.G0 = a3
	if guarded && uint64(a3) >= m.MaxMem || !guarded && uint64(a3)|(m.MemSize.Load()-uint64(a3+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(a3)+28)) = l0
	g2 = 0
	m.StepsLeft = b - 1
	ax = Fn3415(m, l0, kM, g2, 0)
	a = m.M
	b = m.StepsLeft
	if ax != g2 {
		goto b0
	}
b1:
	m.G0 = a3 + 32
	if ax != 0 {
		aU = ax
		k = d
		da = dn
		goto bw
	}
	C = d
	goto O
bY:
	pk = base.B2i32(uint64(O) < 4294967297)
	if uint64(O) < 4294967297 {
		goto b2
	}
	ga = 63
b3:
	g0 = O - 1
	if uint64(O) < 4294967297 {
		goto b4
	}
	aZ = g0
b5:
	pl = base.B2i32(uint64(aZ) < 281474976710656)
	if uint64(aZ) < 281474976710656 {
		goto b6
	}
	gb = ga
b7:
	if uint64(aZ) < 281474976710656 {
		goto b8
	}
	a0 = aZ
b9:
	pm = base.B2i32(uint64(a0) < 72057594037927936)
	if uint64(a0) < 72057594037927936 {
		goto ca
	}
	gc = gb
cb:
	if uint64(a0) < 72057594037927936 {
		goto cc
	}
	a1 = a0
cd:
	pn = base.B2i32(uint64(a1) < 1152921504606846976)
	if uint64(a1) < 1152921504606846976 {
		goto ce
	}
	gd = gc
cf:
	if uint64(a1) < 1152921504606846976 {
		goto cg
	}
	a2 = a1
ch:
	po = base.B2i32(uint64(a2) < 4611686018427387904)
	if uint64(a2) < 4611686018427387904 {
		goto ci
	}
	kL = gd
cj:
	if uint64(a2) < 4611686018427387904 {
		goto ck
	}
	g1 = a2
cl:
	kM = kL - base.B2i32(0 <= g1) + 1
	goto bZ
b2:
	ga = 31
	goto b3
b4:
	aZ = g0 << 32
	goto b5
b6:
	gb = ga - 16
	goto b7
b8:
	a0 = aZ << 16
	goto b9
ca:
	gc = gb - 8
	goto cb
cc:
	a1 = a0 << 8
	goto cd
ce:
	gd = gc - 4
	goto cf
cg:
	a2 = a1 << 4
	goto ch
ci:
	kL = gd - 2
	goto cj
ck:
	g1 = a2 << 2
	goto cl
b0:
	if guarded && uint64(ax+52) >= m.MaxMem || !guarded && uint64(ax+52)|(m.MemSize.Load()-uint64(ax+52+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(ax+52))) = 1
	goto b1
aH:
	pp = base.B2i32(uint64(O) < 4294967297)
	if uint64(O) < 4294967297 {
		goto cm
	}
	ge = 63
cn:
	g3 = O - 1
	if uint64(O) < 4294967297 {
		goto co
	}
	a4 = g3
cp:
	pq = base.B2i32(uint64(a4) < 281474976710656)
	if uint64(a4) < 281474976710656 {
		goto cq
	}
	gf = ge
cr:
	if uint64(a4) < 281474976710656 {
		goto cs
	}
	a5 = a4
ct:
	pr = base.B2i32(uint64(a5) < 72057594037927936)
	if uint64(a5) < 72057594037927936 {
		goto cu
	}
	gg = gf
cv:
	if uint64(a5) < 72057594037927936 {
		goto cw
	}
	a6 = a5
cx:
	ps = base.B2i32(uint64(a6) < 1152921504606846976)
	if uint64(a6) < 1152921504606846976 {
		goto cy
	}
	gh = gg
cz:
	if uint64(a6) < 1152921504606846976 {
		goto cA
	}
	a7 = a6
cB:
	pt = base.B2i32(uint64(a7) < 4611686018427387904)
	if uint64(a7) < 4611686018427387904 {
		goto cC
	}
	kN = gh
cD:
	if uint64(a7) < 4611686018427387904 {
		goto cE
	}
	g4 = a7
cF:
	g5 = base.I64_extend_i32_u(kN - base.B2i32(0 <= g4) + 1)
	goto aI
cm:
	ge = 31
	goto cn
co:
	a4 = g3 << 32
	goto cp
cq:
	gf = ge - 16
	goto cr
cs:
	a5 = a4 << 16
	goto ct
cu:
	gg = gf - 8
	goto cv
cw:
	a6 = a5 << 8
	goto cx
cy:
	gh = gg - 4
	goto cz
cA:
	a7 = a6 << 4
	goto cB
cC:
	kN = gh - 2
	goto cD
cE:
	g4 = a7 << 2
	goto cF
aJ:
	ml = m.G1
	bT = ml + 44
	if guarded && uint64(bT) >= m.MaxMem || !guarded && uint64(bT)|(m.MemSize.Load()-uint64(bT+4)) >= 1<<48 {
		panic(oob{})
	}
	kO = *(*int32)(unsafe.Add(a, uint64(bT)))
	*(*int32)(unsafe.Add(a, uint64(bT))) = kO | 2048
	gj = kO | -2049
	goto aK
aL:
	if guarded {
		if uint64(_consts[92]) >= m.MaxMem {
			panic(oob{})
		}
	}
	bU = 2322120
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(bU)|(m.MemSize.Load()-uint64(bU+4)) >= 1<<48 {
		panic(oob{})
	}
	pv = *(*int32)(unsafe.Add(a, uint64(bU)))
	g7 = bU + 16
	if 0 < uint32(pv) {
		bU = g7
		goto cG
	}
	a8 = g7 - 24
	goto aM
aO:
	if guarded && uint64(E) >= m.MaxMem || !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+4)) >= 1<<48 {
		panic(oob{})
	}
	kR = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(E))), base.Ui32(int32(65536))))
	kS = int32(uint32(kR) >> 16)
	if kS == kR&65535 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn226(m, E, kS)
	a = m.M
	b = m.StepsLeft
	e1 = base.I64_extend_i32_u(kQ)
	goto aR
aP:
	px = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint64(E))), base.Ui32(dd), base.Ui32(dd+65536)))
	if px == dd {
		goto F
	}
	goto aQ
aT:
	if guarded {
		if uint64(D) >= m.MaxMem {
			panic(oob{})
		}
	}
	dq = f
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(D)+8)) = 1
	mo = *(*int64)(unsafe.Add(a, _consts[100]))
	if uint64(mo) <= uint64(dq) {
		bR = at
		bB = ad
		bC = ae
		bD = af
		bE = U
		c5 = F
		bF = ag
		bG = g
		bH = ay
		bI = D
		aR = az
		bJ = r
		bK = aA
		ab = a9
		c6 = P
		bS = au
		goto j
	}
	mp = *(*int64)(unsafe.Add(a, _consts[93]))
	o = mp + dq<<6
	if o == 0 {
		bR = at
		bB = ad
		bC = ae
		bD = af
		bE = U
		c5 = F
		bF = ag
		bG = g
		bH = ay
		bI = D
		aR = az
		bJ = r
		bK = aA
		ab = a9
		c6 = P
		bS = au
		goto j
	}
	if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+8)) >= 1<<48 {
		panic(oob{})
	}
	mq = *(*int64)(unsafe.Add(a, uint64(o)))
	if int64(uint64(mq)>>63)*1408+2319296 != F {
		bR = at
		bB = ad
		bC = ae
		bD = af
		bE = U
		c5 = F
		bF = ag
		bG = g
		bH = ay
		bI = D
		aR = az
		bJ = r
		bK = aA
		ab = a9
		c6 = P
		bS = au
		goto j
	}
	hd = D + 8
	eA = 0
	mr = *(*int64)(unsafe.Add(a, uint64(o)))
	if mr&8192 != 0 {
		goto cI
	}
	if guarded && uint64(F+72) >= m.MaxMem || !guarded && uint64(F+72)|(m.MemSize.Load()-uint64(F+72+8)) >= 1<<48 {
		panic(oob{})
	}
	ms = *(*int64)(unsafe.Add(a, uint64(F+72)))
	if F-ms == 1408 {
		bN = eA
		goto e
	}
	mt = *(*int64)(unsafe.Add(a, uint64(o)))
	if mt&64 == 0 {
		goto cJ
	}
cK:
	dr = o + 8
	if !guarded && uint64(dr)|(m.MemSize.Load()-uint64(dr+8)) >= 1<<48 {
		panic(oob{})
	}
	he = *(*int64)(unsafe.Add(a, uint64(dr)))
	hf = 1
	if he&hf == 0 {
		goto cL
	}
	V = he - hf
cM:
	if guarded && uint64(V) >= m.MaxMem || !guarded && uint64(V)|(m.MemSize.Load()-uint64(V+8)) >= 1<<48 {
		panic(oob{})
	}
	mv = *(*int64)(unsafe.Add(a, uint64(V)))
	if mv&64 == 0 {
		kU = eA
		goto V
	}
	if guarded && uint64(V - -64) >= m.MaxMem || !guarded && uint64(V - -64)|(m.MemSize.Load()-uint64(V - -64 + 1)) >= 1<<48 {
		panic(oob{})
	}
	kT = int32(*(*uint8)(unsafe.Add(a, uint64(V - -64))))
	if uint32(kT) <= 10 {
		kU = kT
		goto V
	}
	bO = 1
f:
	if bO != 0 {
		bR = at
		bB = ad
		bC = ae
		bD = af
		bE = U
		c5 = F
		bF = ag
		bG = g
		bH = ay
		bI = D
		aR = az
		bJ = r
		bK = aA
		ab = a9
		c6 = P
		bS = au
		goto j
	}
	mA = *(*int64)(unsafe.Add(a, uint64(D)+8))
	hn = mA + dq
	if uint64(hn) < uint64(g) {
		dq = hn
		goto cH
	}
	goto aU
cI:
	bO = 1
	goto f
e:
	bO = bN
	goto f
cN:
	if !guarded && uint64(o+51)|(m.MemSize.Load()-uint64(o+51+1)) >= 1<<48 {
		panic(oob{})
	}
	py = int32(*(*uint8)(unsafe.Add(a, uint64(o+51))))
	eB = py << 24
	if eB == -184549376 {
		goto cO
	}
	if !guarded && uint64(o+52)|(m.MemSize.Load()-uint64(o+52+4)) >= 1<<48 {
		panic(oob{})
	}
	pz = *(*int32)(unsafe.Add(a, uint64(o+52)))
	if pz == 0 {
		goto cP
	}
	hi = o + 8
	hj = *(*int64)(unsafe.Add(a, uint64(hi)))
	hk = 1
	if hj&hk == 0 {
		goto cQ
	}
	bZ = hj - hk
cR:
	if guarded && uint64(bZ) >= m.MaxMem || !guarded && uint64(bZ)|(m.MemSize.Load()-uint64(bZ+8)) >= 1<<48 {
		panic(oob{})
	}
	my = *(*int64)(unsafe.Add(a, uint64(bZ)))
	if my&32 != 0 {
		bN = eA
		goto e
	}
	hl = *(*int64)(unsafe.Add(a, uint64(hi)))
	hm = 1
	if hl&hm == 0 {
		goto cS
	}
	b0 = hl - hm
cT:
	if guarded && uint64(b0) >= m.MaxMem || !guarded && uint64(b0)|(m.MemSize.Load()-uint64(b0+8)) >= 1<<48 {
		panic(oob{})
	}
	mz = *(*int64)(unsafe.Add(a, uint64(b0)))
	if mz&8 == 0 {
		bN = 1
		goto e
	}
	bN = base.B2i32(eB != -251658240) & base.B2i32(eB != -167772160)
	goto e
cJ:
	if !guarded && uint64(o+8)|(m.MemSize.Load()-uint64(o+8+8)) >= 1<<48 {
		panic(oob{})
	}
	mu = *(*int64)(unsafe.Add(a, uint64(o+8)))
	if mu&1 == 0 {
		goto cN
	}
	goto cK
V:
	hg = *(*int64)(unsafe.Add(a, uint64(dr)))
	hh = 1
	if hg&hh == 0 {
		goto cU
	}
	bY = hg - hh
cV:
	if guarded && uint64(bY) >= m.MaxMem || !guarded && uint64(bY)|(m.MemSize.Load()-uint64(bY+8)) >= 1<<48 {
		panic(oob{})
	}
	mw = *(*int64)(unsafe.Add(a, uint64(bY)))
	if mw&32 == 0 {
		bN = 1
		goto e
	}
	mx = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint64(hd))) = 0 - (int64(-1)<<(uint(base.I64_extend_i32_u(kU))%64) | (o-mx)>>6)
	bO = 0
	goto f
cL:
	V = o
	goto cM
cU:
	bY = o
	goto cV
cO:
	bO = 1
	goto f
cP:
	if eB != -268435456 {
		bN = eA
		goto e
	}
	pA = *(*int32)(unsafe.Add(a, uint64(o+40)))
	*(*int64)(unsafe.Add(a, uint64(hd))) = base.I64_extend_i32_s(int32(1) << (uint(pA) % 32))
	bO = 0
	goto f
cQ:
	bZ = o
	goto cR
cS:
	b0 = o
	goto cT
aV:
	m.StepsLeft = b - 1
	Fn227(m, r)
	a = m.M
	b = m.StepsLeft
	goto aW
H:
	m.G2 = base.I32_wrap_i64(ae)
	goto aX
aY:
	pE = base.B2i32(4294967295 < uint64(aB))
	if 4294967295 < uint64(aB) {
		goto cW
	}
	gm = 31
cX:
	if 4294967295 < uint64(aB) {
		goto cY
	}
	ba = aB << 32
cZ:
	pF = base.B2i32(uint64(ba) < 281474976710656)
	if uint64(ba) < 281474976710656 {
		goto c0
	}
	gn = gm
c1:
	if uint64(ba) < 281474976710656 {
		goto c2
	}
	bb = ba
c3:
	pG = base.B2i32(uint64(bb) < 72057594037927936)
	if uint64(bb) < 72057594037927936 {
		goto c4
	}
	gp = gn
c5:
	if uint64(bb) < 72057594037927936 {
		goto c6
	}
	bc = bb
c7:
	pH = base.B2i32(uint64(bc) < 1152921504606846976)
	if uint64(bc) < 1152921504606846976 {
		goto c8
	}
	gq = gp
c9:
	if uint64(bc) < 1152921504606846976 {
		goto da
	}
	bd = bc
db:
	pI = base.B2i32(uint64(bd) < 4611686018427387904)
	if uint64(bd) < 4611686018427387904 {
		goto dc
	}
	kW = gq
dd:
	if uint64(bd) < 4611686018427387904 {
		goto de
	}
	ho = bd
df:
	eC = kW - base.B2i32(0 <= ho)
	goto aZ
cW:
	gm = 63
	goto cX
cY:
	ba = aB
	goto cZ
c0:
	gn = gm - 16
	goto c1
c2:
	bb = ba << 16
	goto c3
c4:
	gp = gn - 8
	goto c5
c6:
	bc = bb << 8
	goto c7
c8:
	gq = gp - 4
	goto c9
da:
	bd = bc << 4
	goto db
dc:
	kW = gq - 2
	goto dd
de:
	ho = bd << 2
	goto df
a0:
	if eD&524288 != 0 {
		goto dg
	}
	if eD&262144 != 0 {
		goto dh
	}
	kX = 11456
di:
	gr = kX
dj:
	if eD&268435456 != 0 {
		goto dk
	}
	kY = gr
dl:
	bP = kY
	goto a1
dg:
	gr = 11264
	goto dj
dh:
	kX = 11328
	goto di
dk:
	kY = gr & -9
	goto dl
a2:
	k2 = 0
	hr = aC - -64
	if uint64(du) <= uint64(hr) {
		dg = k2
		goto t
	}
	hs = f << 6 & -4096
	mD = *(*int64)(unsafe.Add(a, _consts[93]))
	mE = *(*int64)(unsafe.Add(a, _consts[100]))
	be = mE
	dv = aC
	e4 = hs
	e5 = hs + 4288
	dw = mD
	ht = hr
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = e4
	e7 = e5
	e8 = 0
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = e6 + dw
	dx = dv + e8
	if uint64(dx - -64) < uint64(be) {
		goto do
	}
dp:
	if uint64(dx+65) < uint64(be) {
		goto dq
	}
dr:
	if uint64(dx+66) < uint64(be) {
		goto ds
	}
dt:
	if uint64(dx+67) < uint64(be) {
		goto du
	}
dv:
	hy = 256
	hz = e8 + 4
	if hz != 64 {
		e6 = e6 + hy
		e7 = e7 + hy
		e8 = hz
		goto dn
	}
	hG = be
	hH = dw
dw:
	hI = 4096
	hJ = -64
	hK = ht - hJ
	if uint64(hK) < uint64(du) {
		be = hG
		dv = dv - hJ
		e4 = e4 + hI
		e5 = e5 + hI
		dw = hH
		ht = hK
		goto dm
	}
	dg = k2
	goto t
dx:
	hL = (dv + 127) & -64
	if uint64(aC) < uint64(hL) {
		goto dy
	}
	h3 = hF
dz:
	k5 = -16
	q = h3 + du<<6
	goto a3
dA:
	mF = m.G0
	ah = mF - 16
	m.G0 = ah
	if guarded && uint64(K) >= m.MaxMem || !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+8)) >= 1<<48 {
		panic(oob{})
	}
	mG = *(*int64)(unsafe.Add(a, uint64(K)))
	fa = int64(uint64(mG)>>63) * 1408
	fb = fa + 2320464
	m.StepsLeft = b - 1
	hA = Fn1533(m, fb)
	a = m.M
	b = m.StepsLeft
	gs = -16
	mH = *(*int64)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	pL = Fn3383(m, K, (K-mH)>>6)
	a = m.M
	b = m.StepsLeft
	if pL == 4 {
		gt = gs
		goto W
	}
	b1 = *(*int64)(unsafe.Add(a, _consts[93]))
	fc = (K - b1) >> 6
	hB = -64
	hC = fc&hB - hB
	if uint64(hC) < uint64(g) {
		goto dB
	}
	hD = g
dC:
	if uint64(f) < uint64(fc) {
		goto dD
	}
	bf = f
dE:
	if guarded && uint64(b1+bf<<6) >= m.MaxMem || !guarded && uint64(b1+bf<<6)|(m.MemSize.Load()-uint64(b1+bf<<6+8)) >= 1<<48 {
		panic(oob{})
	}
	mI = *(*int64)(unsafe.Add(a, uint64(b1+bf<<6)))
	dy = bf
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(hD) <= uint64(dy) {
		goto dG
	}
	if guarded && uint64(ah) >= m.MaxMem || !guarded && uint64(ah)|(m.MemSize.Load()-uint64(ah+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ah)+8)) = 1
	mJ = *(*int64)(unsafe.Add(a, _consts[93]))
	hE = mJ + dy<<6
	m.StepsLeft = b - 1
	pM = Fn3830(m, int64(uint64(mI)>>63)*1408+2319296, hE, ah+8)
	a = m.M
	b = m.StepsLeft
	mK = *(*int64)(unsafe.Add(a, uint64(ah)+8))
	if pM == 0 {
		dy = mK + dy
		goto dF
	}
	if hE != 0 {
		goto dH
	}
dG:
	m.StepsLeft = b - 1
	pN = Fn3396(m, fa+2319296, K, 1)
	a = m.M
	b = m.StepsLeft
	if pN == 0 {
		gt = gs
		goto W
	}
	b2 = fa + 2319456
	if guarded && uint64(b2) >= m.MaxMem || !guarded && uint64(b2)|(m.MemSize.Load()-uint64(b2+8)) >= 1<<48 {
		panic(oob{})
	}
	mL = *(*int64)(unsafe.Add(a, uint64(b2)))
	*(*int64)(unsafe.Add(a, uint64(b2))) = mL + 1
	gt = 0
W:
	m.StepsLeft = b - 1
	Fn1536(m, fb, hA)
	a = m.M
	b = m.StepsLeft
	k3 = gt
dI:
	m.G0 = ah + 16
	hF = *(*int64)(unsafe.Add(a, _consts[93]))
	if k3 != 0 {
		goto dx
	}
	mM = *(*int64)(unsafe.Add(a, _consts[100]))
	hG = mM
	hH = hF
	goto dw
k:
	goto dA
do:
	hu = e9 + 4096
	if hu != 0 {
		K = hu
		goto k
	}
	goto dp
dq:
	hv = e9 + 4160
	if hv != 0 {
		K = hv
		goto k
	}
	goto dr
ds:
	hw = e9 + 4224
	if hw != 0 {
		K = hw
		goto k
	}
	goto dt
du:
	hx = e7 + dw
	if hx != 0 {
		K = hx
		goto k
	}
	goto dv
dH:
	m.StepsLeft = b - 1
	Fn1536(m, fb, hA)
	a = m.M
	b = m.StepsLeft
	k3 = gs
	goto dI
dB:
	hD = hC
	goto dC
dD:
	bf = fc
	goto dE
dy:
	bg = aC
	fd = f << 6 & -4096
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mN = *(*int64)(unsafe.Add(a, _consts[93]))
	hM = mN + fd
	dz = *(*int64)(unsafe.Add(a, _consts[100]))
	hN = 0
	bh = bg
	dA = hN
	b3 = hN
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(bh) < uint64(dz) {
		goto dL
	}
dM:
	fe = dA + hM
	if uint64(bh+1) < uint64(dz) {
		goto dN
	}
dO:
	if uint64(bh+2) < uint64(dz) {
		goto dP
	}
dQ:
	hR = bh + 3
	if uint64(hR) < uint64(dz) {
		goto dR
	}
dS:
	hT = 4
	hU = dA + 256
	if hU != 4096 {
		bh = bh + hT
		dA = hU
		b3 = b3 + hT
		goto dK
	}
X:
	h2 = bg - -64
	if uint64(h2) < uint64(hL) {
		bg = h2
		fd = fd + 4096
		goto dJ
	}
	m2 = *(*int64)(unsafe.Add(a, _consts[93]))
	h3 = m2
	goto dz
l:
	hV = 6
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+8)) >= 1<<48 {
		panic(oob{})
	}
	mO = *(*int64)(unsafe.Add(a, uint64(l)))
	aD = int64(uint64(mO)>>63) * 1408
	if guarded && uint64(aD+2319408) >= m.MaxMem || !guarded && uint64(aD+2319408)|(m.MemSize.Load()-uint64(aD+2319408+8)) >= 1<<48 {
		panic(oob{})
	}
	dC = *(*int64)(unsafe.Add(a, uint64(aD+2319408)))
	if !guarded && uint64(aD+2319416)|(m.MemSize.Load()-uint64(aD+2319416+8)) >= 1<<48 {
		panic(oob{})
	}
	mP = *(*int64)(unsafe.Add(a, uint64(aD+2319416)))
	b4 = (dB<<(uint(hV)%64)>>(uint(hV)%64) - mP&34359738304) << 29 >> 32
	if guarded && uint64(dC+int64(uint64(b4)>>3)&2305843009213693944) >= m.MaxMem || !guarded && uint64(dC+int64(uint64(b4)>>3)&2305843009213693944)|(m.MemSize.Load()-uint64(dC+int64(uint64(b4)>>3)&2305843009213693944+8)) >= 1<<48 {
		panic(oob{})
	}
	mQ = *(*int64)(unsafe.Add(a, uint64(dC+int64(uint64(b4)>>3)&2305843009213693944)))
	hW = int64(uint64(mQ) >> (uint(b4&56) % 64))
	if hW&16 == 0 {
		goto dT
	}
	k4 = 4
dU:
	if k4 != 4 {
		goto X
	}
	mR = *(*int64)(unsafe.Add(a, uint64(l)))
	ff = int64(uint64(mR)>>63) * 1408
	hX = ff + 2320464
	m.StepsLeft = b - 1
	mS = Fn1533(m, hX)
	a = m.M
	b = m.StepsLeft
	mT = *(*int64)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	pO = Fn3383(m, l, (l-mT)>>6)
	a = m.M
	b = m.StepsLeft
	if pO == 4 {
		goto dV
	}
dW:
	m.StepsLeft = b - 1
	Fn1536(m, hX, mS)
	a = m.M
	b = m.StepsLeft
	goto X
dX:
	dB = b3 | (bg | 2)
	l = hQ
	goto l
dY:
	dB = b3 | (bg | 1)
	l = hP
	goto l
dZ:
	dB = bg | b3
	l = hO
	goto l
dL:
	hO = dA + hM
	if hO != 0 {
		goto dZ
	}
	goto dM
dN:
	hP = fe - -64
	if hP != 0 {
		goto dY
	}
	goto dO
dP:
	hQ = fe + 128
	if hQ != 0 {
		goto dX
	}
	goto dQ
dR:
	hS = fe + 192
	if hS != 0 {
		dB = hR
		l = hS
		goto l
	}
	goto dS
dT:
	k4 = base.I32_wrap_i64(hW) & 7
	goto dU
dV:
	if !guarded && uint64(l+51)|(m.MemSize.Load()-uint64(l+51+1)) >= 1<<48 {
		panic(oob{})
	}
	pP = int32(*(*uint8)(unsafe.Add(a, uint64(l+51))))
	if pP<<24 != -268435456 {
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint64(l+40)))
	if 3 < uint32(de-6) {
		goto a
	}
	hY = *(*int64)(unsafe.Add(a, _consts[93]))
	hZ = 6
	h0 = (l - hY) >> (uint(hZ) % 64)
	x = l + (h0^base.I64_extend_i32_u(int32(1)<<(uint(de)%32))-h0)<<(uint(hZ)%64)
	if guarded && uint64(x+51) >= m.MaxMem || !guarded && uint64(x+51)|(m.MemSize.Load()-uint64(x+51+1)) >= 1<<48 {
		panic(oob{})
	}
	pQ = int32(*(*uint8)(unsafe.Add(a, uint64(x+51))))
	if pQ<<24 != -268435456 {
		goto a
	}
	if guarded && uint64(x+40) >= m.MaxMem || !guarded && uint64(x+40)|(m.MemSize.Load()-uint64(x+40+4)) >= 1<<48 {
		panic(oob{})
	}
	pR = *(*int32)(unsafe.Add(a, uint64(x+40)))
	if de != pR {
		goto a
	}
	if x == 0 {
		goto a
	}
	if guarded && uint64(x) >= m.MaxMem || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+8)) >= 1<<48 {
		panic(oob{})
	}
	mU = *(*int64)(unsafe.Add(a, uint64(x)))
	mV = *(*int64)(unsafe.Add(a, uint64(l)))
	if mU^mV < 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pS = Fn3383(m, x, (x-hY)>>6)
	a = m.M
	b = m.StepsLeft
	if pS == 4 {
		goto a
	}
	m.StepsLeft = b - 1
	pT = Fn3408(m, l, de)
	a = m.M
	b = m.StepsLeft
	if pT != 0 {
		goto d0
	}
a:
	m.StepsLeft = b - 1
	pU = Fn3396(m, ff+2319296, l, 0)
	a = m.M
	b = m.StepsLeft
	if pU != 0 {
		goto u
	}
	pV = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	if pV != 0 {
		goto u
	}
	pW = 1
	*(*uint8)(unsafe.Add(a, _consts[101])) = uint8(pW)
	h1 = 0
	m.StepsLeft = b - 1
	Fn427(m, 269608, 282, h1, h1)
	a = m.M
	b = m.StepsLeft
u:
	b5 = ff + 2319456
	if guarded && uint64(b5) >= m.MaxMem || !guarded && uint64(b5)|(m.MemSize.Load()-uint64(b5+8)) >= 1<<48 {
		panic(oob{})
	}
	m1 = *(*int64)(unsafe.Add(a, uint64(b5)))
	*(*int64)(unsafe.Add(a, uint64(b5))) = m1 - 1
	goto dW
d0:
	mW = 12018920
	mX = *(*int64)(unsafe.Add(a, _consts[93]))
	fg = 6
	m.StepsLeft = b - 1
	Fn3385(m, l, (l-mX)>>(uint(fg)%64), 4)
	a = m.M
	b = m.StepsLeft
	mY = *(*int64)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	pX = Fn3383(m, l, (l-mY)>>(uint(fg)%64))
	a = m.M
	b = m.StepsLeft
	mZ = *(*int64)(unsafe.Add(a, _consts[93]))
	m0 = *(*int64)(unsafe.Add(a, uint64(l)))
	m.StepsLeft = b - 1
	Fn3398(m, l, (l-mZ)>>(uint(fg)%64), int64(uint64(m0)>>63)*1408+2319296, de, pX, 3)
	a = m.M
	b = m.StepsLeft
	goto u
a4:
	if !guarded && uint64(q+51)|(m.MemSize.Load()-uint64(q+51+1)) >= 1<<48 {
		panic(oob{})
	}
	pZ = int32(*(*uint8)(unsafe.Add(a, uint64(q+51))))
	if pZ<<24 != -268435456 {
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint64(q+40)))
	if 3 < uint32(df-6) {
		goto b
	}
	h5 = *(*int64)(unsafe.Add(a, _consts[93]))
	h6 = 6
	h7 = (q - h5) >> (uint(h6) % 64)
	y = q + (h7^base.I64_extend_i32_u(int32(1)<<(uint(df)%32))-h7)<<(uint(h6)%64)
	if guarded && uint64(y+51) >= m.MaxMem || !guarded && uint64(y+51)|(m.MemSize.Load()-uint64(y+51+1)) >= 1<<48 {
		panic(oob{})
	}
	p0 = int32(*(*uint8)(unsafe.Add(a, uint64(y+51))))
	if p0<<24 != -268435456 {
		goto b
	}
	if guarded && uint64(y+40) >= m.MaxMem || !guarded && uint64(y+40)|(m.MemSize.Load()-uint64(y+40+4)) >= 1<<48 {
		panic(oob{})
	}
	p1 = *(*int32)(unsafe.Add(a, uint64(y+40)))
	if df != p1 {
		goto b
	}
	if y == 0 {
		goto b
	}
	if guarded && uint64(y) >= m.MaxMem || !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+8)) >= 1<<48 {
		panic(oob{})
	}
	m7 = *(*int64)(unsafe.Add(a, uint64(y)))
	m8 = *(*int64)(unsafe.Add(a, uint64(q)))
	if m7^m8 < 0 {
		goto b
	}
	m.StepsLeft = b - 1
	p2 = Fn3383(m, y, (y-h5)>>6)
	a = m.M
	b = m.StepsLeft
	if p2 == 4 {
		goto b
	}
	m.StepsLeft = b - 1
	p3 = Fn3408(m, q, df)
	a = m.M
	b = m.StepsLeft
	if p3 != 0 {
		goto d1
	}
b:
	m.StepsLeft = b - 1
	p4 = Fn3396(m, fh+2319296, q, 0)
	a = m.M
	b = m.StepsLeft
	if p4 != 0 {
		goto v
	}
	p5 = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	if p5 != 0 {
		goto v
	}
	p6 = 1
	*(*uint8)(unsafe.Add(a, _consts[101])) = uint8(p6)
	h8 = 0
	m.StepsLeft = b - 1
	Fn427(m, 269608, 282, h8, h8)
	a = m.M
	b = m.StepsLeft
v:
	b6 = fh + 2319456
	if guarded && uint64(b6) >= m.MaxMem || !guarded && uint64(b6)|(m.MemSize.Load()-uint64(b6+8)) >= 1<<48 {
		panic(oob{})
	}
	ne = *(*int64)(unsafe.Add(a, uint64(b6)))
	*(*int64)(unsafe.Add(a, uint64(b6))) = ne - 1
	goto a5
d1:
	m9 = 12018920
	na = *(*int64)(unsafe.Add(a, _consts[93]))
	fi = 6
	m.StepsLeft = b - 1
	Fn3385(m, q, (q-na)>>(uint(fi)%64), 4)
	a = m.M
	b = m.StepsLeft
	nb = *(*int64)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	p7 = Fn3383(m, q, (q-nb)>>(uint(fi)%64))
	a = m.M
	b = m.StepsLeft
	nc = *(*int64)(unsafe.Add(a, _consts[93]))
	nd = *(*int64)(unsafe.Add(a, uint64(q)))
	m.StepsLeft = b - 1
	Fn3398(m, q, (q-nc)>>(uint(fi)%64), int64(uint64(nd)>>63)*1408+2319296, df, p7, 3)
	a = m.M
	b = m.StepsLeft
	goto v
Y:
	qn = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, _consts[94])), base.Ui32(int32(1))))
	if 0 <= eE {
		gw = eE
		goto ba
	}
	ll = eE
	goto a9
a7:
	ng = *(*int64)(unsafe.Add(a, uint64(c)+216))
	if ng == G {
		eE = k7
		goto Y
	}
	goto a8
J:
	ni = *(*int64)(unsafe.Add(a, uint64(c)+216))
	if G == ni {
		goto d2
	}
	la = k8 + 1
	if la != 5 {
		ik = bi
		lb = la
		goto Z
	}
	gv = -16
	goto K
Z:
	no = *(*int64)(unsafe.Add(a, uint64(c)+264))
	np = m.G0
	j = np - 176
	m.G0 = j
	lc = 0
	base.MemoryFill64(m, j - -64, lc, int64(112))
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+124)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(j)+120)) = 3264
	qe = 32
	*(*uint8)(unsafe.Add(a, uint64(j)+112)) = uint8(qe)
	*(*int32)(unsafe.Add(a, uint64(j)+56)) = lc
	cb = 0
	*(*int64)(unsafe.Add(a, uint64(j)+48)) = cb
	*(*int64)(unsafe.Add(a, uint64(j)+40)) = cb
	*(*int64)(unsafe.Add(a, uint64(j)+32)) = cb
	*(*int64)(unsafe.Add(a, uint64(j)+24)) = cb
	*(*int64)(unsafe.Add(a, uint64(j)+16)) = cb
	il = *(*int64)(unsafe.Add(a, uint64(G)))
	*(*int64)(unsafe.Add(a, uint64(j)+8)) = j
	*(*int64)(unsafe.Add(a, uint64(j))) = j
	if il != G {
		goto d3
	}
d4:
	nv = m.G1
	aE = nv + 44
	if guarded && uint64(aE) >= m.MaxMem || !guarded && uint64(aE)|(m.MemSize.Load()-uint64(aE+4)) >= 1<<48 {
		panic(oob{})
	}
	le = *(*int32)(unsafe.Add(a, uint64(aE)))
	*(*int32)(unsafe.Add(a, uint64(aE))) = le | 2048
	aF = no + 72
	if guarded && uint64(aF) >= m.MaxMem || !guarded && uint64(aF)|(m.MemSize.Load()-uint64(aF+8)) >= 1<<48 {
		panic(oob{})
	}
	nw = *(*int64)(unsafe.Add(a, uint64(aF)))
	m.StepsLeft = b - 1
	lf = Fn2868(m, j, nw, j - -64, j+16, 1, 0)
	a = m.M
	b = m.StepsLeft
	qg = *(*int32)(unsafe.Add(a, uint64(aE)))
	*(*int32)(unsafe.Add(a, uint64(aE))) = qg & (le | -2049)
	bm = *(*int64)(unsafe.Add(a, uint64(j)))
	if j != bm {
		goto d5
	}
d6:
	ak = *(*int64)(unsafe.Add(a, uint64(aF)))
	lg = m.G2
	m.G2 = 0
	nx = m.G1
	ci = nx + 12
	if guarded && uint64(ci) >= m.MaxMem || !guarded && uint64(ci)|(m.MemSize.Load()-uint64(ci+4)) >= 1<<48 {
		panic(oob{})
	}
	dH = int64(*(*uint32)(unsafe.Add(a, uint64(ci))))
	if guarded && uint64(dH<<3+12018992) >= m.MaxMem || !guarded && uint64(dH<<3+12018992)|(m.MemSize.Load()-uint64(dH<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	cj = *(*int64)(unsafe.Add(a, uint64(dH<<3+12018992)))
	if guarded && uint64(ak+3456) >= m.MaxMem || !guarded && uint64(ak+3456)|(m.MemSize.Load()-uint64(ak+3456+8)) >= 1<<48 {
		panic(oob{})
	}
	ck = *(*int64)(unsafe.Add(a, uint64(ak+3456)))
	ip = base.I64_extend_i32_u(int32(8))
	iq = ck + ip + 1
	cl = cj + iq
	if guarded && uint64(cl) >= m.MaxMem || !guarded && uint64(cl)|(m.MemSize.Load()-uint64(cl+1)) >= 1<<48 {
		panic(oob{})
	}
	ny = int64(*(*int8)(unsafe.Add(a, uint64(cl))))
	cm = ny + (0 - base.I64_extend_i32_u(lf))
	ir = cm >> 63
	if guarded && uint64(cj+ck) >= m.MaxMem || !guarded && uint64(cj+ck)|(m.MemSize.Load()-uint64(cj+ck+1)) >= 1<<48 {
		panic(oob{})
	}
	nz = int64(*(*int8)(unsafe.Add(a, uint64(cj+ck))))
	if nz < cm^ir-ir {
		goto d7
	}
	is = cm
	co = cl
d8:
	if guarded && uint64(co) >= m.MaxMem || !guarded && uint64(co)|(m.MemSize.Load()-uint64(co+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(co))) = uint8(is)
	if lg != 1 {
		goto aa
	}
	dJ = m.G3
	if guarded && uint64(dJ) >= m.MaxMem || !guarded && uint64(dJ)|(m.MemSize.Load()-uint64(dJ+4)) >= 1<<48 {
		panic(oob{})
	}
	qh = *(*int32)(unsafe.Add(a, uint64(dJ)))
	if qh == 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
d9:
	am = *(*int64)(unsafe.Add(a, uint64(aF)))
	it = int64(*(*uint32)(unsafe.Add(a, uint64(j)+52)))
	lh = m.G2
	m.G2 = 0
	nE = m.G1
	cp = nE + 12
	if guarded && uint64(cp) >= m.MaxMem || !guarded && uint64(cp)|(m.MemSize.Load()-uint64(cp+4)) >= 1<<48 {
		panic(oob{})
	}
	dK = int64(*(*uint32)(unsafe.Add(a, uint64(cp))))
	if guarded && uint64(dK<<3+12018992) >= m.MaxMem || !guarded && uint64(dK<<3+12018992)|(m.MemSize.Load()-uint64(dK<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	cq = *(*int64)(unsafe.Add(a, uint64(dK<<3+12018992)))
	if guarded && uint64(am+3456) >= m.MaxMem || !guarded && uint64(am+3456)|(m.MemSize.Load()-uint64(am+3456+8)) >= 1<<48 {
		panic(oob{})
	}
	cr = *(*int64)(unsafe.Add(a, uint64(am+3456)))
	iu = base.I64_extend_i32_u(int32(7))
	iv = cr + iu + 1
	cs = cq + iv
	if guarded && uint64(cs) >= m.MaxMem || !guarded && uint64(cs)|(m.MemSize.Load()-uint64(cs+1)) >= 1<<48 {
		panic(oob{})
	}
	nF = int64(*(*int8)(unsafe.Add(a, uint64(cs))))
	ct = nF + it
	iw = ct >> 63
	if guarded && uint64(cq+cr) >= m.MaxMem || !guarded && uint64(cq+cr)|(m.MemSize.Load()-uint64(cq+cr+1)) >= 1<<48 {
		panic(oob{})
	}
	nG = int64(*(*int8)(unsafe.Add(a, uint64(cq+cr))))
	if nG < ct^iw-iw {
		goto ea
	}
	ix = ct
	cv = cs
eb:
	if guarded && uint64(cv) >= m.MaxMem || !guarded && uint64(cv)|(m.MemSize.Load()-uint64(cv+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cv))) = uint8(ix)
	if lh != 1 {
		goto ab
	}
	dM = m.G3
	if guarded && uint64(dM) >= m.MaxMem || !guarded && uint64(dM)|(m.MemSize.Load()-uint64(dM+4)) >= 1<<48 {
		panic(oob{})
	}
	qi = *(*int32)(unsafe.Add(a, uint64(dM)))
	if qi == 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
ec:
	ao = *(*int64)(unsafe.Add(a, uint64(aF)))
	li = m.G2
	m.G2 = 0
	nL = m.G1
	cw = nL + 12
	if guarded && uint64(cw) >= m.MaxMem || !guarded && uint64(cw)|(m.MemSize.Load()-uint64(cw+4)) >= 1<<48 {
		panic(oob{})
	}
	dN = int64(*(*uint32)(unsafe.Add(a, uint64(cw))))
	if guarded && uint64(dN<<3+12018992) >= m.MaxMem || !guarded && uint64(dN<<3+12018992)|(m.MemSize.Load()-uint64(dN<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	cx = *(*int64)(unsafe.Add(a, uint64(dN<<3+12018992)))
	if guarded && uint64(ao+3456) >= m.MaxMem || !guarded && uint64(ao+3456)|(m.MemSize.Load()-uint64(ao+3456+8)) >= 1<<48 {
		panic(oob{})
	}
	cy = *(*int64)(unsafe.Add(a, uint64(ao+3456)))
	iy = base.I64_extend_i32_u(int32(8))
	iz = cy + iy + 1
	cz = cx + iz
	if guarded && uint64(cz) >= m.MaxMem || !guarded && uint64(cz)|(m.MemSize.Load()-uint64(cz+1)) >= 1<<48 {
		panic(oob{})
	}
	nM = int64(*(*int8)(unsafe.Add(a, uint64(cz))))
	cA = nM + (0 - it)
	iA = cA >> 63
	if guarded && uint64(cx+cy) >= m.MaxMem || !guarded && uint64(cx+cy)|(m.MemSize.Load()-uint64(cx+cy+1)) >= 1<<48 {
		panic(oob{})
	}
	nN = int64(*(*int8)(unsafe.Add(a, uint64(cx+cy))))
	if nN < cA^iA-iA {
		goto ed
	}
	iB = cA
	cC = cz
ee:
	if guarded && uint64(cC) >= m.MaxMem || !guarded && uint64(cC)|(m.MemSize.Load()-uint64(cC+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cC))) = uint8(iB)
	if li != 1 {
		goto ac
	}
	dP = m.G3
	if guarded && uint64(dP) >= m.MaxMem || !guarded && uint64(dP)|(m.MemSize.Load()-uint64(dP+4)) >= 1<<48 {
		panic(oob{})
	}
	qj = *(*int32)(unsafe.Add(a, uint64(dP)))
	if qj == 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
ef:
	m.G0 = j + 176
	qk = *(*int32)(unsafe.Add(a, uint64(c)+236))
	*(*int32)(unsafe.Add(a, uint64(c)+236)) = qk - lf
	lj = -12
	iC = 0
	ql = *(*int32)(unsafe.Add(a, uint64(c)+312))
	m.StepsLeft = b - 1
	lk = Fn3704(m, G, 1794, iC, c+328, ql, 6, iC)
	a = m.M
	b = m.StepsLeft
	if lk != lj {
		k7 = lk
		bi = ik
		k8 = lb
		goto a6
	}
	gv = lj
	goto K
eg:
	nn = *(*int64)(unsafe.Add(a, uint64(c)+248))
	ik = nn
	lb = 0
	goto Z
d2:
	*(*int32)(unsafe.Add(a, uint64(c)+236)) = 0
	if uint64(g) <= uint64(bi) {
		goto m
	}
	fj = bi & -64
	ia = c + 264
	b7 = *(*int64)(unsafe.Add(a, uint64(ia)))
	if guarded && uint64(b7+120) >= m.MaxMem || !guarded && uint64(b7+120)|(m.MemSize.Load()-uint64(b7+120+8)) >= 1<<48 {
		panic(oob{})
	}
	ib = *(*int64)(unsafe.Add(a, uint64(b7+120)))
	if uint64(ib) < uint64(fj) {
		goto eh
	}
	ic = ib
ei:
	id = fj
	ie = bi
	bj = b7
	dD = ic
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = id - -64
	qb = base.B2i32(uint64(dE) < uint64(g))
	if uint64(dE) < uint64(g) {
		goto ek
	}
	bk = g
el:
	if guarded && uint64(bj+1277) >= m.MaxMem || !guarded && uint64(bj+1277)|(m.MemSize.Load()-uint64(bj+1277+1)) >= 1<<48 {
		panic(oob{})
	}
	qc = int32(*(*uint8)(unsafe.Add(a, uint64(bj+1277))))
	if qc == 1 {
		goto em
	}
	dF = 0
	b8 = bk - 1
	ig = *(*int64)(unsafe.Add(a, _consts[100]))
	if uint64(ig) <= uint64(b8) {
		ca = dF
		goto n
	}
	if uint64(ig) <= uint64(dD) {
		ca = dF
		goto n
	}
	b9 = *(*int64)(unsafe.Add(a, _consts[93]))
	bl = b9 + dD<<6
	if bl == 0 {
		ca = dF
		goto n
	}
	if guarded && uint64(bl) >= m.MaxMem || !guarded && uint64(bl)|(m.MemSize.Load()-uint64(bl+8)) >= 1<<48 {
		panic(oob{})
	}
	nk = *(*int64)(unsafe.Add(a, uint64(bl)))
	ih = int64(uint64(nk) >> 63)
	if ih*1408+2319296 != bj {
		ca = dF
		goto n
	}
	if guarded && uint64(b9+b8<<6) >= m.MaxMem || !guarded && uint64(b9+b8<<6)|(m.MemSize.Load()-uint64(b9+b8<<6+8)) >= 1<<48 {
		panic(oob{})
	}
	nl = *(*int64)(unsafe.Add(a, uint64(b9+b8<<6)))
	if ih == int64(uint64(nl)>>63) {
		goto en
	}
	ii = 0
eo:
	ca = ii
n:
	ij = ca
ep:
	if ij != 0 {
		goto eq
	}
	if uint64(g) <= uint64(dE) {
		goto m
	}
er:
	nm = *(*int64)(unsafe.Add(a, uint64(ia)))
	id = bk
	ie = bk
	bj = nm
	dD = bk
	goto ej
ad:
	switch gu + 11 {
	case 0, 11:
		goto eg
	default:
		eE = gu
		goto Y
	}
m:
	gu = 0
	goto ad
eh:
	ic = fj
	goto ei
ek:
	bk = dE
	goto el
em:
	nj = *(*int64)(unsafe.Add(a, _consts[93]))
	ij = nj + dD<<6
	goto ep
en:
	ii = bl
	goto eo
eq:
	m.StepsLeft = b - 1
	k9 = Fn3126(m, c+40, ie, bk, 8)
	a = m.M
	b = m.StepsLeft
	if k9 != 0 {
		gu = k9
		goto ad
	}
	qd = *(*int32)(unsafe.Add(a, uint64(c+236)))
	if 31 < uint32(qd) {
		goto m
	}
	if qb == 0 {
		goto m
	}
	goto er
d3:
	z = il
es:
	l6++
	if l6&4095 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+8)) >= 1<<48 {
		panic(oob{})
	}
	im = *(*int64)(unsafe.Add(a, uint64(z)))
	ai = z - 8
	in = *(*int64)(unsafe.Add(a, uint64(z)))
	io = 1
	if in&io == 0 {
		goto et
	}
	cc = in - io
eu:
	if guarded && uint64(cc) >= m.MaxMem || !guarded && uint64(cc)|(m.MemSize.Load()-uint64(cc+8)) >= 1<<48 {
		panic(oob{})
	}
	nq = *(*int64)(unsafe.Add(a, uint64(cc)))
	if nq&8 != 0 {
		goto ev
	}
ew:
	if guarded && uint64(ai) >= m.MaxMem || !guarded && uint64(ai)|(m.MemSize.Load()-uint64(ai+8)) >= 1<<48 {
		panic(oob{})
	}
	nr = *(*int64)(unsafe.Add(a, uint64(ai)))
	if nr&131072 != 0 {
		goto g
	}
	ns = *(*int64)(unsafe.Add(a, uint64(ai)))
	if ns&16 != 0 {
		goto g
	}
	nt = *(*int64)(unsafe.Add(a, uint64(ai)))
	if nt&262144 != 0 {
		goto g
	}
	nu = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(ai))), base.Ui64(int64(-257))))
	cd = *(*int64)(unsafe.Add(a, uint64(z)))
	W = 8
	dG = z + W
	if !guarded && uint64(dG)|(m.MemSize.Load()-uint64(dG+8)) >= 1<<48 {
		panic(oob{})
	}
	ce = *(*int64)(unsafe.Add(a, uint64(dG)))
	if guarded && uint64(cd+W) >= m.MaxMem || !guarded && uint64(cd+W)|(m.MemSize.Load()-uint64(cd+W+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cd+W))) = ce
	if guarded && uint64(ce) >= m.MaxMem || !guarded && uint64(ce)|(m.MemSize.Load()-uint64(ce+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ce))) = cd
	cf = *(*int64)(unsafe.Add(a, uint64(j)))
	if guarded && uint64(cf+W) >= m.MaxMem || !guarded && uint64(cf+W)|(m.MemSize.Load()-uint64(cf+W+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cf+W))) = z
	*(*int64)(unsafe.Add(a, uint64(z))) = cf
	*(*int64)(unsafe.Add(a, uint64(dG))) = j
	*(*int64)(unsafe.Add(a, uint64(j))) = z
g:
	if im != G {
		z = im
		goto es
	}
	goto d4
et:
	cc = ai
	goto eu
ev:
	if !guarded && uint64(z+43)|(m.MemSize.Load()-uint64(z+43+1)) >= 1<<48 {
		panic(oob{})
	}
	qf = int32(*(*uint8)(unsafe.Add(a, uint64(z+43))))
	ld = qf << 24
	if ld == -251658240 {
		goto g
	}
	if ld == -167772160 {
		goto g
	}
	goto ew
d5:
	cg = *(*int64)(unsafe.Add(a, uint64(G)))
	ch = *(*int64)(unsafe.Add(a, uint64(j)+8))
	aj = 8
	if guarded && uint64(bm+aj) >= m.MaxMem || !guarded && uint64(bm+aj)|(m.MemSize.Load()-uint64(bm+aj+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bm+aj))) = G
	*(*int64)(unsafe.Add(a, uint64(G))) = bm
	if guarded && uint64(ch) >= m.MaxMem || !guarded && uint64(ch)|(m.MemSize.Load()-uint64(ch+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ch))) = cg
	if guarded && uint64(cg+aj) >= m.MaxMem || !guarded && uint64(cg+aj)|(m.MemSize.Load()-uint64(cg+aj+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cg+aj))) = ch
	goto d6
d7:
	cn = 3
	al = ip << (uint(cn) % 64)
	nA = 0
	if guarded && uint64(ak+al+3464) >= m.MaxMem || !guarded && uint64(ak+al+3464)|(m.MemSize.Load()-uint64(ak+al+3464+8)) >= 1<<48 {
		panic(oob{})
	}
	nB = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(ak+al+3464))), base.Ui64(cm)))
	if guarded && uint64(al+1172224) >= m.MaxMem || !guarded && uint64(al+1172224)|(m.MemSize.Load()-uint64(al+1172224+8)) >= 1<<48 {
		panic(oob{})
	}
	nC = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(al+1172224))), base.Ui64(cm)))
	dI = int64(*(*uint32)(unsafe.Add(a, uint64(ci))))
	if guarded && uint64(dI<<(uint(cn)%64)+12018992) >= m.MaxMem || !guarded && uint64(dI<<(uint(cn)%64)+12018992)|(m.MemSize.Load()-uint64(dI<<(uint(cn)%64)+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	nD = *(*int64)(unsafe.Add(a, uint64(dI<<(uint(cn)%64)+12018992)))
	is = nA
	co = nD + iq
	goto d8
aa:
	m.G2 = lg
	goto d9
ea:
	cu = 3
	an = iu << (uint(cu) % 64)
	nH = 0
	if guarded && uint64(am+an+3464) >= m.MaxMem || !guarded && uint64(am+an+3464)|(m.MemSize.Load()-uint64(am+an+3464+8)) >= 1<<48 {
		panic(oob{})
	}
	nI = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(am+an+3464))), base.Ui64(ct)))
	if guarded && uint64(an+1172224) >= m.MaxMem || !guarded && uint64(an+1172224)|(m.MemSize.Load()-uint64(an+1172224+8)) >= 1<<48 {
		panic(oob{})
	}
	nJ = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(an+1172224))), base.Ui64(ct)))
	dL = int64(*(*uint32)(unsafe.Add(a, uint64(cp))))
	if guarded && uint64(dL<<(uint(cu)%64)+12018992) >= m.MaxMem || !guarded && uint64(dL<<(uint(cu)%64)+12018992)|(m.MemSize.Load()-uint64(dL<<(uint(cu)%64)+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	nK = *(*int64)(unsafe.Add(a, uint64(dL<<(uint(cu)%64)+12018992)))
	ix = nH
	cv = nK + iv
	goto eb
ab:
	m.G2 = lh
	goto ec
ed:
	cB = 3
	ap = iy << (uint(cB) % 64)
	nO = 0
	if guarded && uint64(ao+ap+3464) >= m.MaxMem || !guarded && uint64(ao+ap+3464)|(m.MemSize.Load()-uint64(ao+ap+3464+8)) >= 1<<48 {
		panic(oob{})
	}
	nP = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(ao+ap+3464))), base.Ui64(cA)))
	if guarded && uint64(ap+1172224) >= m.MaxMem || !guarded && uint64(ap+1172224)|(m.MemSize.Load()-uint64(ap+1172224+8)) >= 1<<48 {
		panic(oob{})
	}
	nQ = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(ap+1172224))), base.Ui64(cA)))
	dO = int64(*(*uint32)(unsafe.Add(a, uint64(cw))))
	if guarded && uint64(dO<<(uint(cB)%64)+12018992) >= m.MaxMem || !guarded && uint64(dO<<(uint(cB)%64)+12018992)|(m.MemSize.Load()-uint64(dO<<(uint(cB)%64)+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	nR = *(*int64)(unsafe.Add(a, uint64(dO<<(uint(cB)%64)+12018992)))
	iB = nO
	cC = nR + iz
	goto ee
ac:
	m.G2 = li
	goto ef
bb:
	ln = -16
	if f == 0 {
		goto ex
	}
	lo = base.I32_wrap_i64(f)
	if lo != 0 {
		goto ey
	}
	bn = int64(uint64(f) >> 32)
ez:
	qo = base.B2i32(bn&65535 == 0)
	if bn&65535 == 0 {
		goto eA
	}
	bo = bn
eB:
	qp = base.B2i32(bo&255 == 0)
	if bo&255 == 0 {
		goto eC
	}
	bp = bo
eD:
	qq = base.B2i32(bp&15 == 0)
	if bp&15 == 0 {
		goto eE
	}
	bq = bp
eF:
	qr = base.B2i32(bq&3 == 0)
	if bq&3 == 0 {
		goto eG
	}
	iD = bq
eH:
	if lo != 0 {
		goto eI
	}
	gx = 32
eJ:
	if bn&65535 == 0 {
		goto eK
	}
	gy = gx
eL:
	if bo&255 == 0 {
		goto eM
	}
	gz = gy
eN:
	if bp&15 == 0 {
		goto eO
	}
	gA = gz
eP:
	if bq&3 == 0 {
		goto eQ
	}
	lp = gA
eR:
	eF = (base.I32_wrap_i64(iD)^-1)&1 + lp
eS:
	H = *(*int64)(unsafe.Add(a, _consts[93]))
	if guarded && uint64(H+f<<6+51) >= m.MaxMem || !guarded && uint64(H+f<<6+51)|(m.MemSize.Load()-uint64(H+f<<6+51+1)) >= 1<<48 {
		panic(oob{})
	}
	qs = int32(*(*uint8)(unsafe.Add(a, uint64(H+f<<6+51))))
	if qs<<24 != -268435456 {
		goto eT
	}
	aG = f
eU:
	if guarded && uint64(H+aG<<6+40) >= m.MaxMem || !guarded && uint64(H+aG<<6+40)|(m.MemSize.Load()-uint64(H+aG<<6+40+4)) >= 1<<48 {
		panic(oob{})
	}
	qu = *(*int32)(unsafe.Add(a, uint64(H+aG<<6+40)))
	if uint64(f) < uint64(aG+base.I64_extend_i32_s(int32(1)<<(uint(qu)%32))) {
		goto eV
	}
	iF = f
eW:
	u = iF
eX:
	ls = base.B2i32(uint64(g) <= uint64(u))
	if ls == 0 {
		goto eY
	}
	lu = kV
eZ:
	gB = -16
	if u == g {
		eG = gB
		goto w
	}
	nZ = *(*int64)(unsafe.Add(a, _consts[93]))
	n0 = *(*int64)(unsafe.Add(a, _consts[100]))
	iU = 0
	gC = 1
e0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iV = u + iU
	if uint64(iV) < uint64(n0) {
		goto e1
	}
e2:
	iW = base.I64_extend_i32_s(gC)
	if uint64(iW) < uint64(g-u) {
		iU = iW
		gC = gC + 1
		goto e0
	}
	eG = gB
w:
	if eG != 0 {
		aX = ln
		goto d
	}
	iY = m.G0
	bt = iY - 16
	m.G0 = bt
	aJ = c + 40
	*(*int64)(unsafe.Add(a, uint64(aJ))) = aJ
	*(*int64)(unsafe.Add(a, uint64(c+48))) = aJ
	fq = c + 56
	*(*int64)(unsafe.Add(a, uint64(fq))) = fq
	*(*int64)(unsafe.Add(a, uint64(c+64))) = fq
	fr = c + 72
	*(*int64)(unsafe.Add(a, uint64(fr))) = fr
	*(*int64)(unsafe.Add(a, uint64(c+80))) = fr
	fs = c + 88
	*(*int64)(unsafe.Add(a, uint64(fs))) = fs
	*(*int64)(unsafe.Add(a, uint64(c+96))) = fs
	bu = aJ - -64
	if guarded && uint64(bu) >= m.MaxMem || !guarded && uint64(bu)|(m.MemSize.Load()-uint64(bu+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bu))) = bu
	*(*int64)(unsafe.Add(a, uint64(c+112))) = bu
	ft = c + 120
	*(*int64)(unsafe.Add(a, uint64(ft))) = ft
	*(*int64)(unsafe.Add(a, uint64(c+128))) = ft
	fu = c + 136
	*(*int64)(unsafe.Add(a, uint64(fu))) = fu
	*(*int64)(unsafe.Add(a, uint64(c+144))) = fu
	fv = c + 152
	*(*int64)(unsafe.Add(a, uint64(fv))) = fv
	*(*int64)(unsafe.Add(a, uint64(c+160))) = fv
	fw = c + 168
	*(*int64)(unsafe.Add(a, uint64(fw))) = fw
	*(*int64)(unsafe.Add(a, uint64(c+176))) = fw
	fx = c + 184
	*(*int64)(unsafe.Add(a, uint64(fx))) = fx
	*(*int64)(unsafe.Add(a, uint64(c+192))) = fx
	fy = c + 200
	*(*int64)(unsafe.Add(a, uint64(fy))) = fy
	*(*int64)(unsafe.Add(a, uint64(c+208))) = fy
	if uint64(g) <= uint64(u) {
		aM = u
		goto ae
	}
	fz = u & -64
	iZ = c + 264
	dY = *(*int64)(unsafe.Add(a, uint64(iZ)))
	if guarded && uint64(dY+120) >= m.MaxMem || !guarded && uint64(dY+120)|(m.MemSize.Load()-uint64(dY+120+8)) >= 1<<48 {
		panic(oob{})
	}
	i0 = *(*int64)(unsafe.Add(a, uint64(dY+120)))
	if uint64(i0) < uint64(fz) {
		goto e3
	}
	i1 = i0
e4:
	if guarded {
		if uint64(iY)+uint64(_consts[102]) >= m.MaxMem {
			panic(oob{})
		}
	}
	i2 = fz
	aK = u
	i3 = i1
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(bt)|(m.MemSize.Load()-uint64(bt+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bt)+8)) = aK
	fA = -64
	dZ = i2 - fA
	i4 = aK & fA
	qC = base.B2i32(uint64(aK) < uint64(dZ))
	if uint64(aK) < uint64(dZ) {
		goto e6
	}
	fB = i4 - fA
e7:
	if uint64(fB) < uint64(g) {
		goto e8
	}
	cG = g
e9:
	if uint64(aK) < uint64(dZ) {
		goto fa
	}
	d0 = i4
fb:
	cH = *(*int64)(unsafe.Add(a, uint64(iZ)))
	if guarded && uint64(cH+1277) >= m.MaxMem || !guarded && uint64(cH+1277)|(m.MemSize.Load()-uint64(cH+1277+1)) >= 1<<48 {
		panic(oob{})
	}
	qD = int32(*(*uint8)(unsafe.Add(a, uint64(cH+1277))))
	if qD == 1 {
		goto fc
	}
	d1 = 0
	cI = cG - 1
	i5 = *(*int64)(unsafe.Add(a, _consts[100]))
	if uint64(i5) <= uint64(cI) {
		cK = d1
		goto o
	}
	if uint64(i5) <= uint64(d0) {
		cK = d1
		goto o
	}
	cJ = *(*int64)(unsafe.Add(a, _consts[93]))
	bv = cJ + d0<<6
	if bv == 0 {
		cK = d1
		goto o
	}
	if guarded && uint64(bv) >= m.MaxMem || !guarded && uint64(bv)|(m.MemSize.Load()-uint64(bv+8)) >= 1<<48 {
		panic(oob{})
	}
	n5 = *(*int64)(unsafe.Add(a, uint64(bv)))
	i6 = int64(uint64(n5) >> 63)
	if i6*1408+2319296 != cH {
		cK = d1
		goto o
	}
	if guarded && uint64(cJ+cI<<6) >= m.MaxMem || !guarded && uint64(cJ+cI<<6)|(m.MemSize.Load()-uint64(cJ+cI<<6+8)) >= 1<<48 {
		panic(oob{})
	}
	n6 = *(*int64)(unsafe.Add(a, uint64(cJ+cI<<6)))
	if i6 == int64(uint64(n6)>>63) {
		goto fd
	}
	i7 = 0
fe:
	cK = i7
o:
	i8 = cK
ff:
	if i8 == 0 {
		goto af
	}
	m.StepsLeft = b - 1
	i9 = Fn3125(m, aJ, bt+8, cG, aJ, 0, 1)
	a = m.M
	b = m.StepsLeft
	if i9 == 0 {
		goto af
	}
	fC = aK + i9
	if uint64(fC) < uint64(g) {
		i2 = cG
		aK = fC
		i3 = cG
		goto e5
	}
	aM = fC
ae:
	m.G0 = bt + 16
	if aM == 0 {
		aX = ln
		goto d
	}
	if bP&262144 == 0 {
		goto fg
	}
	if u != f {
		goto x
	}
	if g != aM {
		goto x
	}
	jO = aB - 1
	if uint64(jO^aB) <= uint64(jO) {
		goto x
	}
	of = *(*int64)(unsafe.Add(a, _consts[93]))
	fO = of + f<<6
	qQ = *(*int32)(unsafe.Add(a, _consts[103]))
	if qQ <= 0 {
		goto y
	}
	if eC == 31 {
		goto y
	}
	if guarded {
		if uint64(fO)+48 >= m.MaxMem {
			panic(oob{})
		}
	}
	e = fO
	jP = base.I64_extend_i32_u(int32(1) << (uint(eC) % 32))
fh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(e+48)|(m.MemSize.Load()-uint64(e+48+4)) >= 1<<48 {
		panic(oob{})
	}
	qR = *(*int32)(unsafe.Add(a, uint64(e+48)))
	if qR != -1 {
		goto ag
	}
	if guarded && uint64(e+8) >= m.MaxMem || !guarded && uint64(e+8)|(m.MemSize.Load()-uint64(e+8+8)) >= 1<<48 {
		panic(oob{})
	}
	og = *(*int64)(unsafe.Add(a, uint64(e+8)))
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	oh = *(*int64)(unsafe.Add(a, uint64(e)))
	if !guarded && uint64(e+56)|(m.MemSize.Load()-uint64(e+56+8)) >= 1<<48 {
		panic(oob{})
	}
	oi = *(*int64)(unsafe.Add(a, uint64(e+56)))
	oj = *(*int64)(unsafe.Add(a, uint64(e+24)))
	ok = int64(*(*int32)(unsafe.Add(a, uint64(e+52))))
	if base.I64_extend_i32_u(base.B2i32(og&-4 == 64))|(oh&2097151|(oi|(oj|ok))) != 0 {
		goto ag
	}
	jQ = jP - 1
	if jQ != 0 {
		e = e - -64
		jP = jQ
		goto fh
	}
y:
	lT = 0
	m.StepsLeft = b - 1
	Fn3417(m, fO, eC, bP, lT)
	a = m.M
	b = m.StepsLeft
	aX = lT
	goto d
ex:
	eF = 10
	goto eS
ey:
	bn = f
	goto ez
eA:
	bo = int64(uint64(bn) >> 16)
	goto eB
eC:
	bp = int64(uint64(bo) >> 8)
	goto eD
eE:
	bq = int64(uint64(bp) >> 4)
	goto eF
eG:
	iD = int64(uint64(bq) >> 2)
	goto eH
eI:
	gx = 0
	goto eJ
eK:
	gy = gx | 16
	goto eL
eM:
	gz = gy | 8
	goto eN
eO:
	gA = gz | 4
	goto eP
eQ:
	lp = gA + 2
	goto eR
eT:
	lq = 10
	if uint32(eF) <= uint32(lq) {
		goto fi
	}
	lr = eF
fj:
	dQ = base.I64_extend_i32_u(eF)
	iE = f
fk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dQ == base.I64_extend_i32_u(lr) {
		u = f
		goto eX
	}
	br = iE & (int64(-2) << (uint(dQ) % 64))
	if guarded && uint64(H+br<<6+51) >= m.MaxMem || !guarded && uint64(H+br<<6+51)|(m.MemSize.Load()-uint64(H+br<<6+51+1)) >= 1<<48 {
		panic(oob{})
	}
	qt = int32(*(*uint8)(unsafe.Add(a, uint64(H+br<<6+51))))
	if qt<<24 != -268435456 {
		dQ = dQ + 1
		iE = br
		goto fk
	}
	aG = br
	goto eU
fi:
	lr = lq
	goto fj
eV:
	iF = aG
	goto eW
eY:
	nS = *(*int64)(unsafe.Add(a, _consts[93]))
	nT = *(*int64)(unsafe.Add(a, _consts[100]))
	bs = nT
	cD = u
	fk = u << 6
	dR = nS
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = fk
	dT = 0
fm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iG = cD + dT
	if uint64(iG) < uint64(bs) {
		goto fn
	}
fo:
	fl = dS + dR
	fm = cD + dT
	iI = fm + 1
	if uint64(iI) < uint64(bs) {
		goto fp
	}
fq:
	iK = fm + 2
	if uint64(iK) < uint64(bs) {
		goto fr
	}
fs:
	iM = fm + 3
	if uint64(iM) < uint64(bs) {
		goto ft
	}
fu:
	iO = dT + 4
	if iO != 64 {
		dS = dS + 256
		dT = iO
		goto fm
	}
	iR = bs
	iS = dR
fv:
	fn = cD - -64
	if uint64(fn) < uint64(g) {
		bs = iR
		cD = fn
		fk = fk + 4096
		dR = iS
		goto fl
	}
	iT = fn
fw:
	lu = base.B2i32(uint64(iT) < uint64(g))
	goto eZ
fx:
	iP = 6
	if guarded && uint64(aH) >= m.MaxMem || !guarded && uint64(aH)|(m.MemSize.Load()-uint64(aH+8)) >= 1<<48 {
		panic(oob{})
	}
	nU = *(*int64)(unsafe.Add(a, uint64(aH)))
	aI = int64(uint64(nU)>>63) * 1408
	if guarded && uint64(aI+2319408) >= m.MaxMem || !guarded && uint64(aI+2319408)|(m.MemSize.Load()-uint64(aI+2319408+8)) >= 1<<48 {
		panic(oob{})
	}
	dV = *(*int64)(unsafe.Add(a, uint64(aI+2319408)))
	if !guarded && uint64(aI+2319416)|(m.MemSize.Load()-uint64(aI+2319416+8)) >= 1<<48 {
		panic(oob{})
	}
	nV = *(*int64)(unsafe.Add(a, uint64(aI+2319416)))
	cE = (dU<<(uint(iP)%64)>>(uint(iP)%64) - nV&34359738304) << 29 >> 32
	if guarded && uint64(dV+int64(uint64(cE)>>3)&2305843009213693944) >= m.MaxMem || !guarded && uint64(dV+int64(uint64(cE)>>3)&2305843009213693944)|(m.MemSize.Load()-uint64(dV+int64(uint64(cE)>>3)&2305843009213693944+8)) >= 1<<48 {
		panic(oob{})
	}
	nW = *(*int64)(unsafe.Add(a, uint64(dV+int64(uint64(cE)>>3)&2305843009213693944)))
	iQ = int64(uint64(nW) >> (uint(cE&56) % 64))
	if iQ&16 == 0 {
		goto fy
	}
	lt = 4
fz:
	if lt != 4 {
		iT = cD
		goto fw
	}
	nX = *(*int64)(unsafe.Add(a, _consts[93]))
	nY = *(*int64)(unsafe.Add(a, _consts[100]))
	iR = nY
	iS = nX
	goto fv
p:
	goto fx
fn:
	iH = dS + dR
	if iH != 0 {
		dU = iG
		aH = iH
		goto p
	}
	goto fo
fp:
	iJ = fl - -64
	if iJ != 0 {
		dU = iI
		aH = iJ
		goto p
	}
	goto fq
fr:
	iL = fl + 128
	if iL != 0 {
		dU = iK
		aH = iL
		goto p
	}
	goto fs
ft:
	iN = fl + 192
	if iN != 0 {
		dU = iM
		aH = iN
		goto p
	}
	goto fu
fy:
	lt = base.I32_wrap_i64(iQ) & 7
	goto fz
fA:
	if lu != 0 {
		eG = gB
		goto w
	}
	gD = 0
	if guarded && uint64(cF) >= m.MaxMem || !guarded && uint64(cF)|(m.MemSize.Load()-uint64(cF+8)) >= 1<<48 {
		panic(oob{})
	}
	n1 = *(*int64)(unsafe.Add(a, uint64(cF)))
	w = int64(uint64(n1)>>63)*1408 + 2320464
	lv = m.G2
	m.G2 = gD
	qv = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if qv == gD {
		goto fB
	}
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+4)) >= 1<<48 {
		panic(oob{})
	}
	dh = *(*int32)(unsafe.Add(a, uint64(w)))
	if int32(uint32(dh)>>16) == dh&65535 {
		goto fC
	}
fD:
	m.StepsLeft = b - 1
	Fn228(m, w)
	a = m.M
	b = m.StepsLeft
ah:
	fo = base.I64_extend_i32_u(lv)
fE:
	if ls == 0 {
		goto fF
	}
	lz = gD
fG:
	n3 = 0
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+2)) >= 1<<48 {
		panic(oob{})
	}
	qz = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(w)), 65535, base.Ui32(int32(1))))
	qA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[10]))))
	if qA != 0 {
		goto fH
	}
fI:
	if fo != 1 {
		goto ai
	}
	dX = m.G3
	if guarded && uint64(dX) >= m.MaxMem || !guarded && uint64(dX)|(m.MemSize.Load()-uint64(dX+4)) >= 1<<48 {
		panic(oob{})
	}
	qB = *(*int32)(unsafe.Add(a, uint64(dX)))
	if qB == 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
fJ:
	eG = lz
	goto w
e1:
	cF = nZ + iV<<6
	if cF != 0 {
		goto fA
	}
	goto e2
fB:
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+4)) >= 1<<48 {
		panic(oob{})
	}
	lw = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(w))), base.Ui32(int32(65536))))
	lx = int32(uint32(lw) >> 16)
	if lx == lw&65535 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn226(m, w, lx)
	a = m.M
	b = m.StepsLeft
	fo = base.I64_extend_i32_u(lv)
	goto fE
fC:
	qw = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint64(w))), base.Ui32(dh), base.Ui32(dh+65536)))
	if qw == dh {
		goto ah
	}
	goto fD
fF:
	n2 = *(*int64)(unsafe.Add(a, _consts[93]))
	dW = u
fK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = n2 + dW<<6
	if guarded && uint64(aq+51) >= m.MaxMem || !guarded && uint64(aq+51)|(m.MemSize.Load()-uint64(aq+51+1)) >= 1<<48 {
		panic(oob{})
	}
	qx = int32(*(*uint8)(unsafe.Add(a, uint64(aq+51))))
	if qx<<24 == -268435456 {
		goto fL
	}
	iX = dW
fM:
	if uint64(iX) < uint64(g) {
		goto fN
	}
	ly = 0
fO:
	lz = ly
	goto fG
fP:
	fp = dW + base.I64_extend_i32_s(int32(1)<<(uint(qy)%32))
	if uint64(fp) < uint64(g) {
		dW = fp
		goto fK
	}
	iX = fp
	goto fM
fL:
	if guarded && uint64(aq+40) >= m.MaxMem || !guarded && uint64(aq+40)|(m.MemSize.Load()-uint64(aq+40+4)) >= 1<<48 {
		panic(oob{})
	}
	qy = *(*int32)(unsafe.Add(a, uint64(aq+40)))
	goto fP
fN:
	ly = -16
	goto fO
fH:
	m.StepsLeft = b - 1
	Fn227(m, w)
	a = m.M
	b = m.StepsLeft
	goto fI
ai:
	m.G2 = base.I32_wrap_i64(fo)
	goto fJ
e3:
	i1 = fz
	goto e4
fQ:
	if guarded {
		if uint64(e3)+uint64(_consts[104]) >= m.MaxMem {
			panic(oob{})
		}
	}
	d2 = 0
fR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = aJ + d2<<4
	if !guarded && uint64(cL)|(m.MemSize.Load()-uint64(cL+8)) >= 1<<48 {
		panic(oob{})
	}
	ja = *(*int64)(unsafe.Add(a, uint64(cL)))
	if ja != cL {
		goto fS
	}
fT:
	jf = d2 + 1
	if jf != 11 {
		d2 = jf
		goto fR
	}
	aM = 0
	goto ae
e6:
	fB = dZ
	goto e7
e8:
	cG = fB
	goto e9
fa:
	d0 = i3
	goto fb
af:
	goto fQ
fc:
	n4 = *(*int64)(unsafe.Add(a, _consts[93]))
	i8 = n4 + d0<<6
	goto ff
fd:
	i7 = bv
	goto fe
fS:
	bQ = base.I32_wrap_i64(d2)
	L = ja
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(L) >= m.MaxMem || !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+8)) >= 1<<48 {
		panic(oob{})
	}
	aL = *(*int64)(unsafe.Add(a, uint64(L)))
	bw = 8
	d3 = L + bw
	if !guarded && uint64(d3)|(m.MemSize.Load()-uint64(d3+8)) >= 1<<48 {
		panic(oob{})
	}
	cM = *(*int64)(unsafe.Add(a, uint64(d3)))
	if guarded && uint64(aL+bw) >= m.MaxMem || !guarded && uint64(aL+bw)|(m.MemSize.Load()-uint64(aL+bw+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aL+bw))) = cM
	if guarded && uint64(cM) >= m.MaxMem || !guarded && uint64(cM)|(m.MemSize.Load()-uint64(cM+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cM))) = aL
	*(*int64)(unsafe.Add(a, uint64(d3))) = 290
	*(*int64)(unsafe.Add(a, uint64(L))) = 256
	s = L - bw
	qE = *(*int32)(unsafe.Add(a, _consts[105]))
	if 0 < qE {
		goto fV
	}
	qF = *(*int32)(unsafe.Add(a, _consts[106]))
	if guarded && uint64(s+40) >= m.MaxMem || !guarded && uint64(s+40)|(m.MemSize.Load()-uint64(s+40+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(s+40))) = 0
	if qF <= 0 {
		goto z
	}
	gE = int32(1) << (uint(bQ) % 32)
	n7 = *(*int64)(unsafe.Add(a, _consts[93]))
	jb = (s - n7) << 6
	if uint32(bQ) <= 2 {
		goto fW
	}
	je = jb
	lC = gE
fX:
	if uint32(bQ) < 3 {
		goto z
	}
	Q = je
	lD = lC
fY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = 0
	X = 4096
	base.MemoryFill64(m, Q, av, X)
	base.MemoryFill64(m, Q+X, av, X)
	base.MemoryFill64(m, Q - -8192, av, X)
	base.MemoryFill64(m, Q+12288, av, X)
	base.MemoryFill64(m, Q+16384, av, X)
	base.MemoryFill64(m, Q+20480, av, X)
	base.MemoryFill64(m, Q+24576, av, X)
	base.MemoryFill64(m, Q+28672, av, X)
	lE = lD - 8
	if lE != 0 {
		Q = Q + 32768
		lD = lE
		goto fY
	}
z:
	gF = 1
	if !guarded && uint64(L+44)|(m.MemSize.Load()-uint64(L+44+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(L+44))) = gF
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+8)) >= 1<<48 {
		panic(oob{})
	}
	n8 = *(*int64)(unsafe.Add(a, uint64(s)))
	if !guarded && uint64(s+52)|(m.MemSize.Load()-uint64(s+52+4)) >= 1<<48 {
		panic(oob{})
	}
	qG = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(s+52))), base.Ui32(gF)))
	if qG == gF {
		goto fZ
	}
	if bQ == 0 {
		goto A
	}
	if n8&64 != 0 {
		goto A
	}
	eH = bQ - 1
f0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lF = 1
	m.StepsLeft = b - 1
	Fn3405(m, s+base.I64_extend_i32_s(lF<<(uint(eH)%32))<<6, eH, 0)
	a = m.M
	b = m.StepsLeft
	lG = eH - lF
	if lG != -1 {
		eH = lG
		goto f0
	}
A:
	if aL != cL {
		L = aL
		goto fU
	}
	goto fT
fV:
	if guarded && uint64(s+40) >= m.MaxMem || !guarded && uint64(s+40)|(m.MemSize.Load()-uint64(s+40+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(s+40))) = 0
	goto z
fW:
	fD = jb
	lA = gE & 7
f1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jc = 4096
	base.MemoryFill64(m, fD, int32(0), jc)
	jd = fD + jc
	lB = lA - 1
	if lB != 0 {
		fD = jd
		lA = lB
		goto f1
	}
	je = jd
	lC = gE & -8
	goto fX
fZ:
	m.StepsLeft = b - 1
	Fn3405(m, s, bQ, 0)
	a = m.M
	b = m.StepsLeft
	goto A
fg:
	bx = c + 40
	if guarded {
		if uint64(e3)+uint64(_consts[104]) >= m.MaxMem {
			panic(oob{})
		}
	}
	aN = 0
f2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = bx + aN<<4
	if !guarded && uint64(cN)|(m.MemSize.Load()-uint64(cN+8)) >= 1<<48 {
		panic(oob{})
	}
	jg = *(*int64)(unsafe.Add(a, uint64(cN)))
	if jg != cN {
		goto f3
	}
f4:
	jD = aN + 1
	if jD != 11 {
		aN = jD
		goto f2
	}
	if u != f {
		goto f5
	}
f6:
	lR = 0
	if g == aM {
		aX = lR
		goto d
	}
	fM = aM - g
	ec = 0
	if fM == ec {
		goto aj
	}
	fN = g << 6
	aP = ec
	ed = ec
	c0 = ec
f7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oe = *(*int64)(unsafe.Add(a, _consts[93]))
	jJ = oe + fN
	lS = 0
	m.StepsLeft = b - 1
	qO = Fn3386(m, jJ, lS)
	a = m.M
	b = m.StepsLeft
	if qO == lS {
		goto f8
	}
	qP = base.B2i32(aP == 0)
	if aP == 0 {
		goto f9
	}
	jL = c0
ga:
	if aP == 0 {
		goto gb
	}
	jM = aP
gc:
	ee = jL
	c1 = jM
ak:
	jN = ed + 1
	if fM != jN {
		fN = fN - -64
		aP = c1
		ed = jN
		c0 = ee
		goto f7
	}
	if c1 == 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn3419(m, c1, fM-ee)
	a = m.M
	b = m.StepsLeft
aj:
	aX = lR
	goto d
f3:
	lH = 1
	gG = base.I32_wrap_i64(aN)
	di = lH << (uint(gG) % 32)
	jh = base.I64_extend_i32_u(di)
	ji = jh & 3
	v = jg
gd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = v - 8
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+8)) >= 1<<48 {
		panic(oob{})
	}
	jj = *(*int64)(unsafe.Add(a, uint64(v)))
	qH = *(*int32)(unsafe.Add(a, _consts[105]))
	if 0 < qH {
		goto ge
	}
	qI = *(*int32)(unsafe.Add(a, _consts[106]))
	if !guarded && uint64(v+32)|(m.MemSize.Load()-uint64(v+32+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(v+32))) = 0
	lI = 0
	if base.B2i32(bP&256 == lI)&base.B2i32(qI <= lI) != 0 {
		goto B
	}
	n9 = *(*int64)(unsafe.Add(a, _consts[93]))
	jk = (Y - n9) << 6
	if 2 < uint64(aN) {
		goto gf
	}
	lJ = di & 7
	fE = jk
gg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jl = 4096
	base.MemoryFill64(m, fE, int32(0), jl)
	jm = fE + jl
	lK = lJ - 1
	if lK != 0 {
		lJ = lK
		fE = jm
		goto gg
	}
	jn = jm
	lL = di & -8
gh:
	if uint64(aN) < 3 {
		goto B
	}
	lM = lL
	R = jn
gi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = 0
	Z = 4096
	base.MemoryFill64(m, R, aw, Z)
	base.MemoryFill64(m, R+Z, aw, Z)
	base.MemoryFill64(m, R - -8192, aw, Z)
	base.MemoryFill64(m, R+12288, aw, Z)
	base.MemoryFill64(m, R+16384, aw, Z)
	base.MemoryFill64(m, R+20480, aw, Z)
	base.MemoryFill64(m, R+24576, aw, Z)
	base.MemoryFill64(m, R+28672, aw, Z)
	lN = lM - 8
	if lN != 0 {
		lM = lN
		R = R + 32768
		goto gi
	}
B:
	if aN == 0 {
		goto al
	}
	if guarded && uint64(Y+56) >= m.MaxMem || !guarded && uint64(Y+56)|(m.MemSize.Load()-uint64(Y+56+8)) >= 1<<48 {
		panic(oob{})
	}
	jo = *(*int64)(unsafe.Add(a, uint64(Y+56)))
	qJ = *(*int32)(unsafe.Add(a, _consts[107]))
	if qJ <= 0 {
		goto h
	}
	if jo&-3 == 0 {
		goto h
	}
	gH = int32(1) << (uint(gG) % 32)
	S = jo - 2
	if gG == 0 {
		goto am
	}
	aa = S | 2
	lO = 2
	if uint32(gH) <= uint32(lO) {
		goto gj
	}
	gI = gH
gk:
	jp = 1
	jq = base.I64_extend_i32_u(gI) - jp
	jr = jq & 7
	if 7 <= uint32(gI-2) {
		goto gl
	}
	fG = jp
gm:
	if guarded {
		if uint64(fG<<6+Y+56) >= m.MaxMem {
			panic(oob{})
		}
	}
	cO = fG<<6 + Y + 56
	jt = jr
gn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(cO)|(m.MemSize.Load()-uint64(cO+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cO))) = aa
	ju = jt - 1
	if ju != 0 {
		cO = cO - -64
		jt = ju
		goto gn
	}
am:
	if guarded && uint64(S+48) >= m.MaxMem || !guarded && uint64(S+48)|(m.MemSize.Load()-uint64(S+48+1)) >= 1<<48 {
		panic(oob{})
	}
	qK = int32(*(*uint8)(unsafe.Add(a, uint64(S+48))))
	if qK != 0 {
		goto h
	}
	jv = base.I64_extend_i32_u(gH - 1)
	if guarded && uint64(S) >= m.MaxMem || !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+8)) >= 1<<48 {
		panic(oob{})
	}
	jw = *(*int64)(unsafe.Add(a, uint64(S)))
	if jw&3 == 0 {
		goto gp
	}
	d7 = *(*int64)(unsafe.Add(a, uint64(S+8)))
	if guarded && uint64(d7) >= m.MaxMem || !guarded && uint64(d7)|(m.MemSize.Load()-uint64(d7+8)) >= 1<<48 {
		panic(oob{})
	}
	oc = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(d7))), base.Ui64(jv)))
h:
	cQ = *(*int64)(unsafe.Add(a, uint64(v)))
	cR = 8
	d8 = v + cR
	if !guarded && uint64(d8)|(m.MemSize.Load()-uint64(d8+8)) >= 1<<48 {
		panic(oob{})
	}
	cS = *(*int64)(unsafe.Add(a, uint64(d8)))
	if guarded && uint64(cQ+cR) >= m.MaxMem || !guarded && uint64(cQ+cR)|(m.MemSize.Load()-uint64(cQ+cR+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cQ+cR))) = cS
	if guarded && uint64(cS) >= m.MaxMem || !guarded && uint64(cS)|(m.MemSize.Load()-uint64(cS+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cS))) = cQ
	*(*int64)(unsafe.Add(a, uint64(d8))) = 290
	*(*int64)(unsafe.Add(a, uint64(v))) = 256
	jx = 0
	if base.B2i32(uint32(di-lH) < 3) == 0 {
		goto gq
	}
	jz = jx
gr:
	I = v + jz<<6
	jA = ji
gs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jB = c + 48
	cX = *(*int64)(unsafe.Add(a, uint64(jB)))
	*(*int64)(unsafe.Add(a, uint64(jB))) = I
	if guarded && uint64(I+8) >= m.MaxMem || !guarded && uint64(I+8)|(m.MemSize.Load()-uint64(I+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(I+8))) = cX
	if guarded && uint64(I) >= m.MaxMem || !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(I))) = bx
	if guarded && uint64(cX) >= m.MaxMem || !guarded && uint64(cX)|(m.MemSize.Load()-uint64(cX+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cX))) = I
	jC = jA - 1
	if jC != 0 {
		I = I - -64
		jA = jC
		goto gs
	}
al:
	if jj != cN {
		v = jj
		goto gd
	}
	goto f4
ge:
	if !guarded && uint64(v+32)|(m.MemSize.Load()-uint64(v+32+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(v+32))) = 0
	goto B
gf:
	jn = jk
	lL = di
	goto gh
gj:
	gI = lO
	goto gk
gl:
	if guarded {
		if uint64(Y)+568 >= m.MaxMem {
			panic(oob{})
		}
	}
	h = Y
	fF = 0
gt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(h+568)|(m.MemSize.Load()-uint64(h+568+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+568))) = aa
	if guarded && uint64(h+504) >= m.MaxMem || !guarded && uint64(h+504)|(m.MemSize.Load()-uint64(h+504+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+504))) = aa
	if guarded && uint64(h+440) >= m.MaxMem || !guarded && uint64(h+440)|(m.MemSize.Load()-uint64(h+440+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+440))) = aa
	if guarded && uint64(h+376) >= m.MaxMem || !guarded && uint64(h+376)|(m.MemSize.Load()-uint64(h+376+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+376))) = aa
	if guarded && uint64(h+312) >= m.MaxMem || !guarded && uint64(h+312)|(m.MemSize.Load()-uint64(h+312+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+312))) = aa
	if guarded && uint64(h+248) >= m.MaxMem || !guarded && uint64(h+248)|(m.MemSize.Load()-uint64(h+248+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+248))) = aa
	if guarded && uint64(h+184) >= m.MaxMem || !guarded && uint64(h+184)|(m.MemSize.Load()-uint64(h+184+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+184))) = aa
	if guarded && uint64(h+120) >= m.MaxMem || !guarded && uint64(h+120)|(m.MemSize.Load()-uint64(h+120+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+120))) = aa
	js = fF + 8
	if jq&-8 != js {
		h = h + 512
		fF = js
		goto gt
	}
	if jr == 0 {
		goto am
	}
	fG = fF + 9
	goto gm
gp:
	lP = m.G2
	m.G2 = 0
	d4 = m.G1
	if guarded && uint64(d4+12) >= m.MaxMem || !guarded && uint64(d4+12)|(m.MemSize.Load()-uint64(d4+12+4)) >= 1<<48 {
		panic(oob{})
	}
	d5 = int64(*(*uint32)(unsafe.Add(a, uint64(d4+12))))
	if guarded && uint64(d5<<3+12018992) >= m.MaxMem || !guarded && uint64(d5<<3+12018992)|(m.MemSize.Load()-uint64(d5<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	oa = *(*int64)(unsafe.Add(a, uint64(d5<<3+12018992)))
	cP = oa + jw
	if guarded && uint64(cP) >= m.MaxMem || !guarded && uint64(cP)|(m.MemSize.Load()-uint64(cP+8)) >= 1<<48 {
		panic(oob{})
	}
	ob = *(*int64)(unsafe.Add(a, uint64(cP)))
	*(*int64)(unsafe.Add(a, uint64(cP))) = ob + jv
	if lP != 1 {
		goto gu
	}
	d6 = m.G3
	if guarded && uint64(d6) >= m.MaxMem || !guarded && uint64(d6)|(m.MemSize.Load()-uint64(d6+4)) >= 1<<48 {
		panic(oob{})
	}
	qL = *(*int32)(unsafe.Add(a, uint64(d6)))
	if qL != 0 {
		m.StepsLeft = b - 1
		Fn166(m)
		a = m.M
		b = m.StepsLeft
		goto h
	}
gu:
	m.G2 = lP
	goto h
gq:
	p = v
	jy = jx
gv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = c + 48
	cT = *(*int64)(unsafe.Add(a, uint64(ar)))
	*(*int64)(unsafe.Add(a, uint64(ar))) = p
	if guarded && uint64(p+8) >= m.MaxMem || !guarded && uint64(p+8)|(m.MemSize.Load()-uint64(p+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(p+8))) = cT
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(p))) = bx
	if guarded && uint64(cT) >= m.MaxMem || !guarded && uint64(cT)|(m.MemSize.Load()-uint64(cT+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cT))) = p
	cU = *(*int64)(unsafe.Add(a, uint64(ar)))
	by = p - -64
	*(*int64)(unsafe.Add(a, uint64(ar))) = by
	if !guarded && uint64(p+72)|(m.MemSize.Load()-uint64(p+72+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(p+72))) = cU
	if guarded && uint64(by) >= m.MaxMem || !guarded && uint64(by)|(m.MemSize.Load()-uint64(by+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(by))) = bx
	if guarded && uint64(cU) >= m.MaxMem || !guarded && uint64(cU)|(m.MemSize.Load()-uint64(cU+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cU))) = by
	cV = *(*int64)(unsafe.Add(a, uint64(ar)))
	fH = p + 128
	*(*int64)(unsafe.Add(a, uint64(ar))) = fH
	if !guarded && uint64(p+136)|(m.MemSize.Load()-uint64(p+136+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(p+136))) = cV
	*(*int64)(unsafe.Add(a, uint64(fH))) = bx
	if guarded && uint64(cV) >= m.MaxMem || !guarded && uint64(cV)|(m.MemSize.Load()-uint64(cV+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cV))) = fH
	cW = *(*int64)(unsafe.Add(a, uint64(ar)))
	fI = p + 192
	*(*int64)(unsafe.Add(a, uint64(ar))) = fI
	if !guarded && uint64(p+200)|(m.MemSize.Load()-uint64(p+200+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(p+200))) = cW
	*(*int64)(unsafe.Add(a, uint64(fI))) = bx
	if guarded && uint64(cW) >= m.MaxMem || !guarded && uint64(cW)|(m.MemSize.Load()-uint64(cW+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cW))) = fI
	fJ = jy + 4
	if jh&4294967292 != fJ {
		p = p + 256
		jy = fJ
		goto gv
	}
	if ji == 0 {
		goto al
	}
	jz = fJ
	goto gr
f5:
	fK = f - u
	d9 = 0
	if fK == d9 {
		goto an
	}
	fL = u << 6
	aO = d9
	ea = d9
	cY = d9
gw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	od = *(*int64)(unsafe.Add(a, _consts[93]))
	jE = od + fL
	lQ = 0
	m.StepsLeft = b - 1
	qM = Fn3386(m, jE, lQ)
	a = m.M
	b = m.StepsLeft
	if qM == lQ {
		goto gx
	}
	qN = base.B2i32(aO == 0)
	if aO == 0 {
		goto gy
	}
	jG = cY
gz:
	if aO == 0 {
		goto gA
	}
	jH = aO
gB:
	eb = jG
	cZ = jH
ao:
	jI = ea + 1
	if fK != jI {
		fL = fL - -64
		aO = cZ
		ea = jI
		cY = eb
		goto gw
	}
	if cZ == 0 {
		goto an
	}
	m.StepsLeft = b - 1
	Fn3419(m, cZ, fK-eb)
	a = m.M
	b = m.StepsLeft
an:
	goto f6
gx:
	jF = 0
	if aO == jF {
		eb = cY
		cZ = jF
		goto ao
	}
	m.StepsLeft = b - 1
	Fn3419(m, aO, ea-cY)
	a = m.M
	b = m.StepsLeft
	eb = cY
	cZ = 0
	goto ao
gy:
	jG = ea
	goto gz
gA:
	jH = jE
	goto gB
f8:
	jK = 0
	if aP == jK {
		ee = c0
		c1 = jK
		goto ak
	}
	m.StepsLeft = b - 1
	Fn3419(m, aP, ed-c0)
	a = m.M
	b = m.StepsLeft
	ee = c0
	c1 = 0
	goto ak
f9:
	jL = ed
	goto ga
gb:
	jM = jJ
	goto gc
x:
	*(*int64)(unsafe.Add(a, uint64(c+24))) = aM
	*(*int64)(unsafe.Add(a, uint64(c+16))) = u
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint64(c))) = f
	m.StepsLeft = b - 1
	Fn427(m, 255240, 7517, 255562, c)
	a = m.M
	b = m.StepsLeft
	aX = -22
	goto d
gC:
	qS = *(*int32)(unsafe.Add(a, uint64(e+48)))
	if qS != -1 {
		goto gD
	}
	jR = 0
gE:
	if guarded && uint64(e+24) >= m.MaxMem || !guarded && uint64(e+24)|(m.MemSize.Load()-uint64(e+24+8)) >= 1<<48 {
		panic(oob{})
	}
	ol = *(*int64)(unsafe.Add(a, uint64(e+24)))
	if ol != 0 {
		goto gF
	}
	jS = jR
gG:
	if !guarded && uint64(e+52)|(m.MemSize.Load()-uint64(e+52+4)) >= 1<<48 {
		panic(oob{})
	}
	qT = *(*int32)(unsafe.Add(a, uint64(e+52)))
	if qT != 0 {
		goto gH
	}
	jT = jS
gI:
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+4)) >= 1<<48 {
		panic(oob{})
	}
	qU = *(*int32)(unsafe.Add(a, uint64(e)))
	if qU&2097151 != 0 {
		goto gJ
	}
	jU = jT
gK:
	if !guarded && uint64(e+56)|(m.MemSize.Load()-uint64(e+56+8)) >= 1<<48 {
		panic(oob{})
	}
	om = *(*int64)(unsafe.Add(a, uint64(e+56)))
	if om != 0 {
		goto gL
	}
	jV = jU
gM:
	on = *(*int64)(unsafe.Add(a, uint64(e+8)))
	if on&-4 == 64 {
		goto gN
	}
	jW = jV
gO:
	oo = m.G0
	A = oo - 32
	m.G0 = A
	if !guarded && m.MemSize.Load() < uint64(_consts[108]) {
		panic(oob{})
	}
	fP = *(*int64)(unsafe.Add(a, _consts[109]))
	if fP == 60 {
		goto gP
	}
	*(*int64)(unsafe.Add(a, _consts[109])) = fP + 1
	if fP != 0 {
		goto gQ
	}
gR:
	or = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, _consts[110])) = or + 6000
gQ:
	os = m.G1
	if guarded && uint64(A) >= m.MaxMem || !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(A))) = os + 1528
	ot = *(*int64)(unsafe.Add(a, _consts[93]))
	if !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(A)+8)) = (e - ot) >> 6
	m.StepsLeft = b - 1
	Fn1568(m, 256047, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3171(m, e, jW)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn16254(m, 1026780)
	a = m.M
	b = m.StepsLeft
gS:
	qV = int32(*(*uint8)(unsafe.Add(a, uint64(e+51))))
	if qV<<24 == -268435456 {
		goto gT
	}
gU:
	m.StepsLeft = b - 1
	Fn428(m, 5, 1)
	a = m.M
	b = m.StepsLeft
	m.G0 = A + 32
	goto y
ag:
	goto gC
gD:
	jR = 255829
	goto gE
gF:
	jS = 255846
	goto gG
gH:
	jT = 255863
	goto gI
gJ:
	jU = 255881
	goto gK
gL:
	jV = 255955
	goto gM
gN:
	jW = 255984
	goto gO
gP:
	if !guarded && m.MemSize.Load() < uint64(_consts[111]) {
		panic(oob{})
	}
	fQ = *(*int64)(unsafe.Add(a, _consts[108]))
	op = *(*int64)(unsafe.Add(a, _consts[5]))
	oq = *(*int64)(unsafe.Add(a, _consts[110]))
	if op-oq < 0 {
		goto gV
	}
	if fQ != 0 {
		goto gW
	}
gX:
	*(*int64)(unsafe.Add(a, _consts[109])) = 1
	goto gR
gV:
	*(*int64)(unsafe.Add(a, _consts[108])) = fQ + 1
	goto gS
gW:
	if guarded && uint64(A) >= m.MaxMem || !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(A)+16)) = fQ
	m.StepsLeft = b - 1
	Fn1568(m, 255999, A+16)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, _consts[108])) = 0
	goto gX
gT:
	*(*int32)(unsafe.Add(a, uint64(e+48))) = -1
	goto gU
bc:
	bz = jY
	fR = f << 6 & -4096
gY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ou = *(*int64)(unsafe.Add(a, _consts[93]))
	j0 = ou + fR
	ef = *(*int64)(unsafe.Add(a, _consts[100]))
	j1 = 0
	c2 = j1
	eg = j1
	bA = bz
gZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(bA) < uint64(ef) {
		goto g0
	}
g1:
	fS = eg + j0
	if uint64(bA+1) < uint64(ef) {
		goto g2
	}
g3:
	if uint64(bA+2) < uint64(ef) {
		goto g4
	}
g5:
	j5 = bA + 3
	if uint64(j5) < uint64(ef) {
		goto g6
	}
g7:
	j7 = 4
	j8 = eg + 256
	if j8 != 4096 {
		c2 = c2 + j7
		eg = j8
		bA = bA + j7
		goto gZ
	}
ap:
	kg = bz - -64
	if uint64(kg) < uint64(jZ) {
		bz = kg
		fR = fR + 4096
		goto gY
	}
	goto bd
q:
	j9 = 6
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+8)) >= 1<<48 {
		panic(oob{})
	}
	ov = *(*int64)(unsafe.Add(a, uint64(n)))
	aQ = int64(uint64(ov)>>63) * 1408
	if guarded && uint64(aQ+2319408) >= m.MaxMem || !guarded && uint64(aQ+2319408)|(m.MemSize.Load()-uint64(aQ+2319408+8)) >= 1<<48 {
		panic(oob{})
	}
	ei = *(*int64)(unsafe.Add(a, uint64(aQ+2319408)))
	if !guarded && uint64(aQ+2319416)|(m.MemSize.Load()-uint64(aQ+2319416+8)) >= 1<<48 {
		panic(oob{})
	}
	ow = *(*int64)(unsafe.Add(a, uint64(aQ+2319416)))
	c3 = (eh<<(uint(j9)%64)>>(uint(j9)%64) - ow&34359738304) << 29 >> 32
	if guarded && uint64(ei+int64(uint64(c3)>>3)&2305843009213693944) >= m.MaxMem || !guarded && uint64(ei+int64(uint64(c3)>>3)&2305843009213693944)|(m.MemSize.Load()-uint64(ei+int64(uint64(c3)>>3)&2305843009213693944+8)) >= 1<<48 {
		panic(oob{})
	}
	ox = *(*int64)(unsafe.Add(a, uint64(ei+int64(uint64(c3)>>3)&2305843009213693944)))
	ka = int64(uint64(ox) >> (uint(c3&56) % 64))
	if ka&16 == 0 {
		goto g8
	}
	lU = 4
g9:
	if lU != 4 {
		goto ap
	}
	oy = *(*int64)(unsafe.Add(a, uint64(n)))
	fT = int64(uint64(oy)>>63) * 1408
	kb = fT + 2320464
	m.StepsLeft = b - 1
	oz = Fn1533(m, kb)
	a = m.M
	b = m.StepsLeft
	oA = *(*int64)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	qW = Fn3383(m, n, (n-oA)>>6)
	a = m.M
	b = m.StepsLeft
	if qW == 4 {
		goto ha
	}
hb:
	m.StepsLeft = b - 1
	Fn1536(m, kb, oz)
	a = m.M
	b = m.StepsLeft
	goto ap
hc:
	eh = c2 | (bz | 2)
	n = j4
	goto q
hd:
	eh = c2 | (bz | 1)
	n = j3
	goto q
he:
	eh = bz | c2
	n = j2
	goto q
g0:
	j2 = eg + j0
	if j2 != 0 {
		goto he
	}
	goto g1
g2:
	j3 = fS - -64
	if j3 != 0 {
		goto hd
	}
	goto g3
g4:
	j4 = fS + 128
	if j4 != 0 {
		goto hc
	}
	goto g5
g6:
	j6 = fS + 192
	if j6 != 0 {
		eh = j5
		n = j6
		goto q
	}
	goto g7
g8:
	lU = base.I32_wrap_i64(ka) & 7
	goto g9
ha:
	if !guarded && uint64(n+51)|(m.MemSize.Load()-uint64(n+51+1)) >= 1<<48 {
		panic(oob{})
	}
	qX = int32(*(*uint8)(unsafe.Add(a, uint64(n+51))))
	if qX<<24 != -268435456 {
		goto c
	}
	dj = *(*int32)(unsafe.Add(a, uint64(n+40)))
	if 3 < uint32(dj-6) {
		goto c
	}
	kc = *(*int64)(unsafe.Add(a, _consts[93]))
	kd = 6
	ke = (n - kc) >> (uint(kd) % 64)
	B = n + (ke^base.I64_extend_i32_u(int32(1)<<(uint(dj)%32))-ke)<<(uint(kd)%64)
	if guarded && uint64(B+51) >= m.MaxMem || !guarded && uint64(B+51)|(m.MemSize.Load()-uint64(B+51+1)) >= 1<<48 {
		panic(oob{})
	}
	qY = int32(*(*uint8)(unsafe.Add(a, uint64(B+51))))
	if qY<<24 != -268435456 {
		goto c
	}
	if guarded && uint64(B+40) >= m.MaxMem || !guarded && uint64(B+40)|(m.MemSize.Load()-uint64(B+40+4)) >= 1<<48 {
		panic(oob{})
	}
	qZ = *(*int32)(unsafe.Add(a, uint64(B+40)))
	if dj != qZ {
		goto c
	}
	if B == 0 {
		goto c
	}
	if guarded && uint64(B) >= m.MaxMem || !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+8)) >= 1<<48 {
		panic(oob{})
	}
	oB = *(*int64)(unsafe.Add(a, uint64(B)))
	oC = *(*int64)(unsafe.Add(a, uint64(n)))
	if oB^oC < 0 {
		goto c
	}
	m.StepsLeft = b - 1
	q0 = Fn3383(m, B, (B-kc)>>6)
	a = m.M
	b = m.StepsLeft
	if q0 == 4 {
		goto c
	}
	m.StepsLeft = b - 1
	q1 = Fn3408(m, n, dj)
	a = m.M
	b = m.StepsLeft
	if q1 != 0 {
		goto hf
	}
c:
	m.StepsLeft = b - 1
	q2 = Fn3396(m, fT+2319296, n, 0)
	a = m.M
	b = m.StepsLeft
	if q2 != 0 {
		goto C
	}
	q3 = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	if q3 != 0 {
		goto C
	}
	q4 = 1
	*(*uint8)(unsafe.Add(a, _consts[101])) = uint8(q4)
	kf = 0
	m.StepsLeft = b - 1
	Fn427(m, 269608, 282, kf, kf)
	a = m.M
	b = m.StepsLeft
C:
	c4 = fT + 2319456
	if guarded && uint64(c4) >= m.MaxMem || !guarded && uint64(c4)|(m.MemSize.Load()-uint64(c4+8)) >= 1<<48 {
		panic(oob{})
	}
	oI = *(*int64)(unsafe.Add(a, uint64(c4)))
	*(*int64)(unsafe.Add(a, uint64(c4))) = oI - 1
	goto hb
hf:
	oD = 12018920
	oE = *(*int64)(unsafe.Add(a, _consts[93]))
	fU = 6
	m.StepsLeft = b - 1
	Fn3385(m, n, (n-oE)>>(uint(fU)%64), 4)
	a = m.M
	b = m.StepsLeft
	oF = *(*int64)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	q5 = Fn3383(m, n, (n-oF)>>(uint(fU)%64))
	a = m.M
	b = m.StepsLeft
	oG = *(*int64)(unsafe.Add(a, _consts[93]))
	oH = *(*int64)(unsafe.Add(a, uint64(n)))
	m.StepsLeft = b - 1
	Fn3398(m, n, (n-oG)>>(uint(fU)%64), int64(uint64(oH)>>63)*1408+2319296, dj, q5, 3)
	a = m.M
	b = m.StepsLeft
	goto C
be:
	oJ = *(*int64)(unsafe.Add(a, _consts[93]))
	gK = at
	c8 = oJ + f<<6
	fX = ad
	as = af
	aT = U
	fY = ag
	fZ = D
	gL = au
	goto E
bf:
	if !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+4)) >= 1<<48 {
		panic(oob{})
	}
	lX = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(r))), base.Ui32(int32(65536))))
	lY = int32(uint32(lX) >> 16)
	if lY == lX&65535 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn226(m, r, lY)
	a = m.M
	b = m.StepsLeft
	kh = base.I64_extend_i32_u(lW)
	goto bi
bg:
	q7 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint64(r))), base.Ui32(dk), base.Ui32(dk+65536)))
	if q7 == dk {
		goto L
	}
	goto bh
bj:
	m.StepsLeft = b - 1
	Fn227(m, aS)
	a = m.M
	b = m.StepsLeft
	goto bk
M:
	m.G2 = base.I32_wrap_i64(ek)
	goto bl
bm:
	if guarded {
		if uint64(ac+24) >= m.MaxMem {
			panic(oob{})
		}
	}
	c7 = ac + 24
hg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(c7)|(m.MemSize.Load()-uint64(c7+4)) >= 1<<48 {
		panic(oob{})
	}
	rc = *(*int32)(unsafe.Add(a, uint64(c7)))
	kk = c7 + 16
	if 0 < uint32(rc) {
		c7 = kk
		goto hg
	}
	bL = kk - 24
	goto bn
bo:
	f2 = 0
	goto bt
bp:
	kp = f0
	kq = aT
	goto br
bu:
	c9 = fX + 44
	if guarded && uint64(c9) >= m.MaxMem || !guarded && uint64(c9)|(m.MemSize.Load()-uint64(c9+4)) >= 1<<48 {
		panic(oob{})
	}
	rd = *(*int32)(unsafe.Add(a, uint64(c9)))
	*(*int32)(unsafe.Add(a, uint64(c9))) = rd & gL
	goto bv
bx:
	if guarded {
		if uint64(aU)+488 >= m.MaxMem {
			panic(oob{})
		}
	}
	i = aU
	kw = kv
hh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(i+488)|(m.MemSize.Load()-uint64(i+488+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(i+488))) = k
	if guarded && uint64(i+424) >= m.MaxMem || !guarded && uint64(i+424)|(m.MemSize.Load()-uint64(i+424+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(i+424))) = k
	if guarded && uint64(i+360) >= m.MaxMem || !guarded && uint64(i+360)|(m.MemSize.Load()-uint64(i+360+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(i+360))) = k
	if guarded && uint64(i+296) >= m.MaxMem || !guarded && uint64(i+296)|(m.MemSize.Load()-uint64(i+296+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(i+296))) = k
	if guarded && uint64(i+232) >= m.MaxMem || !guarded && uint64(i+232)|(m.MemSize.Load()-uint64(i+232+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(i+232))) = k
	if guarded && uint64(i+168) >= m.MaxMem || !guarded && uint64(i+168)|(m.MemSize.Load()-uint64(i+168+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(i+168))) = k
	if guarded && uint64(i+104) >= m.MaxMem || !guarded && uint64(i+104)|(m.MemSize.Load()-uint64(i+104+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(i+104))) = k
	if guarded && uint64(i+40) >= m.MaxMem || !guarded && uint64(i+40)|(m.MemSize.Load()-uint64(i+40+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(i+40))) = k
	f3 = kw + 8
	if da&2147483640 != f3 {
		i = i + 512
		kw = f3
		goto hh
	}
	if ku == 0 {
		goto P
	}
	f4 = f3
	goto by
bA:
	l3 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[95])), base.Ui32(int32(65536))))
	l4 = int32(uint32(l3) >> 16)
	if l4 == l3&65535 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn226(m, kz, l4)
	a = m.M
	b = m.StepsLeft
	f5 = base.I64_extend_i32_u(l2)
	goto bD
bB:
	rg = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[95])), base.Ui32(dl), base.Ui32(dl+65536)))
	if rg == dl {
		goto Q
	}
	goto bC
bE:
	aW = aV
	gO = aY
	f7 = kB
	goto R
bF:
	aW = f6
	gO = eL
	f7 = -1
	goto R
bH:
	if guarded && uint64(aW) >= m.MaxMem || !guarded && uint64(aW)|(m.MemSize.Load()-uint64(aW+8)) >= 1<<48 {
		panic(oob{})
	}
	oP = *(*int64)(unsafe.Add(a, uint64(aW)))
	*(*int64)(unsafe.Add(a, uint64(aW))) = oP | f7&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(0-(gM+aY)))%64))
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn227(m, oU)
	a = m.M
	b = m.StepsLeft
	goto bK
T:
	m.G2 = base.I32_wrap_i64(f5)
	goto bL
}
func Fn3843(m *base.Module, l0 int64, l1 int64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bg, c, d, H, v, Z, e, aa, ab, bh, bi, bj, aA, aB, at, aC int64
	var aD, aE, au, ac, I, aF, J, bk, bl, bm, aG, o, bn, j, aH, ad int64
	var aI, h, bo, bp, aJ, aK, aL, K, f, av, y, g, i, L, ae, z int64
	var N, A, O, k, aM, aN, aw, P, Q, aO, n, p, aP, aQ, R, q int64
	var bq, aR, aS, S, br, bs, bt, bu, bv, bw, bx, w, T, U, by, B int64
	var af, r, s, bz, V, ag, ah, aT, bA, bB, bC, ai, aj, ak, bD, x int64
	var W, X, bE, C, al, t, u, bF, Y, am, an, aU, bG, bH, bI, ao int64
	var ap, aq, aV, bJ, ax, bK, l, aW, bL, bM, aX, bN, aY, D, aZ, bO int64
	var a0, E, ay, bP, F int64
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, a1, G, a2, ar, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, az, b9, a3, a4, ca, a5, a6, a7, a8 int32
	var cb, a9, cc, ba, bb, bc, bd, cd, ce, be, cf, cg, ch, bf, as int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bh, bi, bp, br, bs, bt, bA, bB, bC, bG, bH, bI, bJ, bT, bV, b5
	_, _ = b7, b9
	bg = m.G0
	c = bg - 160
	m.G0 = c
	if guarded && uint64(l1+40) >= m.MaxMem || !guarded && uint64(l1+40)|(m.MemSize.Load()-uint64(l1+40+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(a, uint64(l1+40)))
	if d == 0 {
		goto f
	}
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+4)) >= 1<<48 {
		panic(oob{})
	}
	bQ = *(*int32)(unsafe.Add(a, uint64(d)))
	if bQ&4177920 != 1441792 {
		goto g
	}
	if !guarded && uint64(d+40)|(m.MemSize.Load()-uint64(d+40+8)) >= 1<<48 {
		panic(oob{})
	}
	H = *(*int64)(unsafe.Add(a, uint64(d+40)))
	v = H + 2104
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+4)) >= 1<<48 {
		panic(oob{})
	}
	bR = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint64(v))), base.Ui32(int32(0)), base.Ui32(int32(255))))
	if bR != 0 {
		goto h
	}
i:
	Z = int64(*(*uint32)(unsafe.Add(a, uint64(d))))
	if guarded && uint64(H+int64(uint64(Z)>>2)&4088+8) >= m.MaxMem || !guarded && uint64(H+int64(uint64(Z)>>2)&4088+8)|(m.MemSize.Load()-uint64(H+int64(uint64(Z)>>2)&4088+8+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, uint64(H+int64(uint64(Z)>>2)&4088+8)))
	m.StepsLeft = b - 1
	Fn1532(m, e)
	a = m.M
	b = m.StepsLeft
	aa = d + 48
	m.StepsLeft = b - 1
	Fn1532(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = d + 52
	if !guarded && uint64(ab)|(m.MemSize.Load()-uint64(ab+4)) >= 1<<48 {
		panic(oob{})
	}
	bS = *(*int32)(unsafe.Add(a, uint64(ab)))
	if bS != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint64(ab))) = -1
	if guarded && uint64(l0+51) >= m.MaxMem || !guarded && uint64(l0+51)|(m.MemSize.Load()-uint64(l0+51+1)) >= 1<<48 {
		panic(oob{})
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint64(l0+51))))
	if bY<<24 != -167772160 {
		goto k
	}
l:
	if !guarded && uint64(l1+48)|(m.MemSize.Load()-uint64(l1+48+4)) >= 1<<48 {
		panic(oob{})
	}
	bj = int64(*(*uint32)(unsafe.Add(a, uint64(l1+48))))
	if !guarded && m.MemSize.Load() < uint64(_consts[106]) {
		panic(oob{})
	}
	aA = *(*int64)(unsafe.Add(a, _consts[93]))
	aB = 6
	at = (l1 - aA) << (uint(aB) % 64)
	aC = 4096
	base.MemoryCopy64(m, (l0-aA)<<(uint(aB)%64), at, aC)
	aD = at + bj&16777215
	aE = at + aC
	if uint64(aD) < uint64(aE) {
		goto m
	}
n:
	o = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+160)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+152)) = o
	*(*int64)(unsafe.Add(a, uint64(c)+144)) = o
	*(*int64)(unsafe.Add(a, uint64(c)+136)) = o
	*(*int64)(unsafe.Add(a, uint64(c)+128)) = o
	*(*int64)(unsafe.Add(a, uint64(c)+120)) = o
	*(*int64)(unsafe.Add(a, uint64(c)+112)) = o
	*(*int64)(unsafe.Add(a, uint64(c)+104)) = o
	*(*int64)(unsafe.Add(a, uint64(c)+96)) = o
	bn = *(*int64)(unsafe.Add(a, uint64(d+16)))
	G = 0
	j = bn
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l1 == j {
		goto p
	}
	aH = j
q:
	if guarded && uint64(c+96+base.I64_extend_i32_s(G)<<3) >= m.MaxMem || !guarded && uint64(c+96+base.I64_extend_i32_s(G)<<3)|(m.MemSize.Load()-uint64(c+96+base.I64_extend_i32_s(G)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+96+base.I64_extend_i32_s(G)<<3))) = aH
	if guarded && uint64(j+40) >= m.MaxMem || !guarded && uint64(j+40)|(m.MemSize.Load()-uint64(j+40+8)) >= 1<<48 {
		panic(oob{})
	}
	ad = *(*int64)(unsafe.Add(a, uint64(j+40)))
	if guarded && uint64(ad) >= m.MaxMem || !guarded && uint64(ad)|(m.MemSize.Load()-uint64(ad+4)) >= 1<<48 {
		panic(oob{})
	}
	a2 = *(*int32)(unsafe.Add(a, uint64(ad)))
	if a2&4177920 != 1441792 {
		goto r
	}
	if a2&1 == 0 {
		goto s
	}
t:
	if guarded && uint64(e+208) >= m.MaxMem || !guarded && uint64(e+208)|(m.MemSize.Load()-uint64(e+208+4)) >= 1<<48 {
		panic(oob{})
	}
	ar = *(*int32)(unsafe.Add(a, uint64(e+208)))
	if ar <= 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint64(c)+96))
	if guarded && uint64(h+40) >= m.MaxMem || !guarded && uint64(h+40)|(m.MemSize.Load()-uint64(h+40+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+40))) = d
	bo = 0
	if guarded && uint64(h+32) >= m.MaxMem || !guarded && uint64(h+32)|(m.MemSize.Load()-uint64(h+32+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+32))) = bo
	*(*int64)(unsafe.Add(a, uint64(d+16))) = h
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	bp = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(h))), base.Ui64(int64(16384))))
	if guarded && uint64(e+204) >= m.MaxMem || !guarded && uint64(e+204)|(m.MemSize.Load()-uint64(e+204+4)) >= 1<<48 {
		panic(oob{})
	}
	bZ = *(*int32)(unsafe.Add(a, uint64(e+204)))
	if bZ != 1 {
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint64(e+208)))
	if b0 != 1 {
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint64(d)))
	*(*int32)(unsafe.Add(a, uint64(d))) = b1 | 1
c:
	if ar == 1 {
		goto a
	}
	aJ = 1
	aK = base.I64_extend_i32_u(ar) - aJ
	aL = aK & 3
	if 3 <= uint32(ar-2) {
		goto u
	}
	aN = h
	aw = aJ
v:
	if guarded {
		if uint64(c+96+aw<<3) >= m.MaxMem {
			panic(oob{})
		}
	}
	P = aN
	Q = c + 96 + aw<<3
	aO = aL
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(Q)|(m.MemSize.Load()-uint64(Q+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, uint64(Q)))
	if guarded && uint64(n+40) >= m.MaxMem || !guarded && uint64(n+40)|(m.MemSize.Load()-uint64(n+40+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(n+40))) = d
	p = 32
	aP = 0
	if guarded && uint64(n+p) >= m.MaxMem || !guarded && uint64(n+p)|(m.MemSize.Load()-uint64(n+p+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(n+p))) = aP
	if guarded && uint64(P+p) >= m.MaxMem || !guarded && uint64(P+p)|(m.MemSize.Load()-uint64(P+p+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(P+p))) = n
	aQ = aO - 1
	if aQ != aP {
		P = n
		Q = Q + 8
		aO = aQ
		goto w
	}
a:
	R = 48
	b2 = *(*int32)(unsafe.Add(a, uint64(l1+R)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint64(l0+51))))
	if guarded && uint64(l0+R) >= m.MaxMem || !guarded && uint64(l0+R)|(m.MemSize.Load()-uint64(l0+R+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0+R))) = b2&16777215 | b3<<24
	b4 = int32(*(*uint8)(unsafe.Add(a, uint64(d))))
	if b4&1 != 0 {
		goto x
	}
y:
	if guarded && uint64(l0+8) >= m.MaxMem || !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
		panic(oob{})
	}
	aR = *(*int64)(unsafe.Add(a, uint64(l0+8)))
	aS = 1
	if aR&aS == 0 {
		goto z
	}
	S = aR - aS
A:
	br = 0
	if guarded && uint64(S) >= m.MaxMem || !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+8)) >= 1<<48 {
		panic(oob{})
	}
	bs = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(S))), base.Ui64(int64(8))))
	*(*int32)(unsafe.Add(a, uint64(d+52))) = 0
	b5 = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(d+48)), 65535, base.Ui32(int32(1))))
	b6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[10]))))
	if b6 != 0 {
		goto B
	}
C:
	bt = 0
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	b7 = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(e)), 65535, base.Ui32(int32(1))))
	b8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[10]))))
	if b8 != 0 {
		goto D
	}
E:
	az = 0
	*(*uint8)(unsafe.Add(a, uint64(v))) = uint8(az)
	bu = 0
	if !guarded && uint64(l0+52)|(m.MemSize.Load()-uint64(l0+52+4)) >= 1<<48 {
		panic(oob{})
	}
	b9 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(l0+52))), base.Ui32(int32(1))))
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	bv = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	bw = *(*int64)(unsafe.Add(a, uint64(l0)))
	if bv^bw < bu {
		goto F
	}
G:
	aV = 0
	bJ = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(l1))), base.Ui64(int64(-16385))))
	*(*int64)(unsafe.Add(a, uint64(l1+32))) = aV
	*(*int64)(unsafe.Add(a, uint64(l1+40))) = aV
	be = 1
	if !guarded && uint64(l1+52)|(m.MemSize.Load()-uint64(l1+52+4)) >= 1<<48 {
		panic(oob{})
	}
	cf = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(l1+52))), base.Ui32(be)))
	if cf != be {
		as = az
		goto b
	}
	ax = 0
	bK = m.G0
	l = bK - 16
	m.G0 = l
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l)+8)) = ax
	*(*int64)(unsafe.Add(a, uint64(l))) = ax
	m.StepsLeft = b - 1
	Fn2825(m, l1, l+8, l)
	a = m.M
	b = m.StepsLeft
	aW = *(*int64)(unsafe.Add(a, uint64(l)+8))
	if aW != ax {
		goto H
	}
I:
	cg = *(*int32)(unsafe.Add(a, _consts[107]))
	if 0 < cg {
		goto J
	}
K:
	bM = *(*int64)(unsafe.Add(a, uint64(l1)))
	if bM&64 != 0 {
		goto L
	}
	bf = 0
M:
	m.StepsLeft = b - 1
	Fn3404(m, l1, bf)
	a = m.M
	b = m.StepsLeft
	m.G0 = l + 16
	as = az
b:
	m.G0 = c + 160
	m.StepsLeft = b
	return as
r:
	ay = 16
	*(*int64)(unsafe.Add(a, uint64(c+ay))) = 269768
	*(*int32)(unsafe.Add(a, uint64(c)+8)) = 779
	*(*int64)(unsafe.Add(a, uint64(c))) = 269754
	bP = m.G0
	F = bP - ay
	m.G0 = F
	if guarded && uint64(F) >= m.MaxMem || !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(F)+8)) = c
	m.StepsLeft = b - 1
	Fn1592(m, 269725, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = F + ay
	m.StepsLeft = b - 1
	Fn424(m, 269779, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if guarded && uint64(c+48) >= m.MaxMem || !guarded && uint64(c+48)|(m.MemSize.Load()-uint64(c+48+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+48))) = 269768
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+44)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+40)) = 779
	*(*int64)(unsafe.Add(a, uint64(c)+32)) = 269754
	aZ = c + 32
	bO = m.G0
	a0 = 16
	E = bO - a0
	m.G0 = E
	if guarded && uint64(E) >= m.MaxMem || !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(E)+8)) = aZ
	m.StepsLeft = b - 1
	Fn1592(m, 269725, aZ)
	a = m.M
	b = m.StepsLeft
	m.G0 = E + a0
	m.StepsLeft = b - 1
	Fn424(m, 269779, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if guarded && uint64(c+80) >= m.MaxMem || !guarded && uint64(c+80)|(m.MemSize.Load()-uint64(c+80+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+80))) = 269768
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+76)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+72)) = 779
	*(*int64)(unsafe.Add(a, uint64(c)+64)) = 269754
	aX = c - -64
	bN = m.G0
	aY = 16
	D = bN - aY
	m.G0 = D
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(D)+8)) = aX
	m.StepsLeft = b - 1
	Fn1592(m, 269725, aX)
	a = m.M
	b = m.StepsLeft
	m.G0 = D + aY
	m.StepsLeft = b - 1
	Fn424(m, 269779, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	as = 0
	goto b
h:
	m.StepsLeft = b - 1
	Fn1562(m, v)
	a = m.M
	b = m.StepsLeft
	goto i
j:
	bh = 0
	bT = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(aa)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[9]) {
		panic(oob{})
	}
	bU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[10]))))
	if bU != 0 {
		goto O
	}
P:
	bi = 0
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	bV = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(e)), 65535, base.Ui32(int32(1))))
	bW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[10]))))
	if bW != 0 {
		goto Q
	}
R:
	bX = 0
	*(*uint8)(unsafe.Add(a, uint64(v))) = uint8(bX)
	as = -16
	goto b
O:
	m.StepsLeft = b - 1
	Fn227(m, aa)
	a = m.M
	b = m.StepsLeft
	goto P
Q:
	m.StepsLeft = b - 1
	Fn227(m, e)
	a = m.M
	b = m.StepsLeft
	goto R
k:
	if guarded && uint64(l0+48) >= m.MaxMem || !guarded && uint64(l0+48)|(m.MemSize.Load()-uint64(l0+48+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0+48))) = -167772160
	goto l
m:
	au = aD
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int64)(unsafe.Add(a, uint64(l1+40)))
	if guarded && uint64(ac) >= m.MaxMem || !guarded && uint64(ac)|(m.MemSize.Load()-uint64(ac+4)) >= 1<<48 {
		panic(oob{})
	}
	a1 = *(*int32)(unsafe.Add(a, uint64(ac)))
	if a1&4177920 != 1441792 {
		goto N
	}
	if a1&1 != 0 {
		goto T
	}
	I = au
U:
	if guarded && uint64(I) >= m.MaxMem || !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+8)) >= 1<<48 {
		panic(oob{})
	}
	aF = *(*int64)(unsafe.Add(a, uint64(I)))
	if base.I32_wrap_i64(aF&1) != 0 {
		goto V
	}
W:
	if guarded && uint64(e+200) >= m.MaxMem || !guarded && uint64(e+200)|(m.MemSize.Load()-uint64(e+200+4)) >= 1<<48 {
		panic(oob{})
	}
	bm = int64(*(*int32)(unsafe.Add(a, uint64(e+200))))
	aG = au + bm
	if uint64(aG) < uint64(aE) {
		au = aG
		goto S
	}
	goto n
T:
	I = l1 + 32
	goto U
V:
	J = aF & -2
	if guarded && uint64(J) >= m.MaxMem || !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+8)) >= 1<<48 {
		panic(oob{})
	}
	bk = *(*int64)(unsafe.Add(a, uint64(J)))
	bl = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint64(J))) = bk&4095 + (l0-bl)<<6
	goto W
p:
	aH = l0
	goto q
s:
	if guarded && uint64(j+32) >= m.MaxMem || !guarded && uint64(j+32)|(m.MemSize.Load()-uint64(j+32+8)) >= 1<<48 {
		panic(oob{})
	}
	aI = *(*int64)(unsafe.Add(a, uint64(j+32)))
	if aI != 0 {
		G = G + 1
		j = aI
		goto o
	}
	goto t
u:
	if guarded {
		if uint64(c+128)+uint64(_consts[112]) >= m.MaxMem {
			panic(oob{})
		}
	}
	K = h
	f = c + 128
	av = 0
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(f-24)|(m.MemSize.Load()-uint64(f-24+8)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(a, uint64(f-24)))
	g = 40
	if guarded && uint64(y+g) >= m.MaxMem || !guarded && uint64(y+g)|(m.MemSize.Load()-uint64(y+g+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(y+g))) = d
	i = 32
	L = y + i
	ae = 0
	if guarded && uint64(L) >= m.MaxMem || !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(L))) = ae
	if guarded && uint64(K+i) >= m.MaxMem || !guarded && uint64(K+i)|(m.MemSize.Load()-uint64(K+i+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(K+i))) = y
	if guarded && uint64(f-16) >= m.MaxMem || !guarded && uint64(f-16)|(m.MemSize.Load()-uint64(f-16+8)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int64)(unsafe.Add(a, uint64(f-16)))
	if guarded && uint64(z+g) >= m.MaxMem || !guarded && uint64(z+g)|(m.MemSize.Load()-uint64(z+g+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(z+g))) = d
	N = z + i
	if guarded && uint64(N) >= m.MaxMem || !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(N))) = ae
	*(*int64)(unsafe.Add(a, uint64(L))) = z
	if guarded && uint64(f-8) >= m.MaxMem || !guarded && uint64(f-8)|(m.MemSize.Load()-uint64(f-8+8)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int64)(unsafe.Add(a, uint64(f-8)))
	if guarded && uint64(A+g) >= m.MaxMem || !guarded && uint64(A+g)|(m.MemSize.Load()-uint64(A+g+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(A+g))) = d
	O = A + i
	if guarded && uint64(O) >= m.MaxMem || !guarded && uint64(O)|(m.MemSize.Load()-uint64(O+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(O))) = ae
	*(*int64)(unsafe.Add(a, uint64(N))) = A
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, uint64(f)))
	if guarded && uint64(k+g) >= m.MaxMem || !guarded && uint64(k+g)|(m.MemSize.Load()-uint64(k+g+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(k+g))) = d
	if guarded && uint64(k+i) >= m.MaxMem || !guarded && uint64(k+i)|(m.MemSize.Load()-uint64(k+i+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(k+i))) = ae
	*(*int64)(unsafe.Add(a, uint64(O))) = k
	aM = av + 4
	if aK&-4 != aM {
		K = k
		f = f + i
		av = aM
		goto X
	}
	if aL == 0 {
		goto a
	}
	aN = k
	aw = av + 5
	goto v
x:
	q = 32
	if guarded && uint64(l1+q) >= m.MaxMem || !guarded && uint64(l1+q)|(m.MemSize.Load()-uint64(l1+q+8)) >= 1<<48 {
		panic(oob{})
	}
	bq = *(*int64)(unsafe.Add(a, uint64(l1+q)))
	if guarded && uint64(l0+q) >= m.MaxMem || !guarded && uint64(l0+q)|(m.MemSize.Load()-uint64(l0+q+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+q))) = bq
	goto y
z:
	S = l0
	goto A
B:
	m.StepsLeft = b - 1
	Fn227(m, aa)
	a = m.M
	b = m.StepsLeft
	goto C
D:
	m.StepsLeft = b - 1
	Fn227(m, e)
	a = m.M
	b = m.StepsLeft
	goto E
F:
	a3 = 0
	a4 = m.G2
	m.G2 = a3
	bx = *(*int64)(unsafe.Add(a, uint64(l1)))
	w = int64(uint64(bx)>>63) * 1408
	if guarded && uint64(w+2319384) >= m.MaxMem || !guarded && uint64(w+2319384)|(m.MemSize.Load()-uint64(w+2319384+8)) >= 1<<48 {
		panic(oob{})
	}
	T = *(*int64)(unsafe.Add(a, uint64(w+2319384)))
	U = T + 9
	by = m.G1
	B = by + 12
	if guarded && uint64(B) >= m.MaxMem || !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+4)) >= 1<<48 {
		panic(oob{})
	}
	af = int64(*(*uint32)(unsafe.Add(a, uint64(B))))
	r = 3
	s = 12018992
	if guarded && uint64(af<<(uint(r)%64)+s) >= m.MaxMem || !guarded && uint64(af<<(uint(r)%64)+s)|(m.MemSize.Load()-uint64(af<<(uint(r)%64)+s+8)) >= 1<<48 {
		panic(oob{})
	}
	bz = *(*int64)(unsafe.Add(a, uint64(af<<(uint(r)%64)+s)))
	V = U + bz
	if guarded && uint64(V) >= m.MaxMem || !guarded && uint64(V)|(m.MemSize.Load()-uint64(V+1)) >= 1<<48 {
		panic(oob{})
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint64(V))))
	a5 = ca - 1
	*(*uint8)(unsafe.Add(a, uint64(V))) = uint8(a5)
	a6 = base.I32_extend8_s(a5)
	ag = int64(*(*uint32)(unsafe.Add(a, uint64(B))))
	if guarded && uint64(ag<<(uint(r)%64)+s) >= m.MaxMem || !guarded && uint64(ag<<(uint(r)%64)+s)|(m.MemSize.Load()-uint64(ag<<(uint(r)%64)+s+8)) >= 1<<48 {
		panic(oob{})
	}
	ah = *(*int64)(unsafe.Add(a, uint64(ag<<(uint(r)%64)+s)))
	if guarded && uint64(T+ah+11) >= m.MaxMem || !guarded && uint64(T+ah+11)|(m.MemSize.Load()-uint64(T+ah+11+1)) >= 1<<48 {
		panic(oob{})
	}
	a7 = int32(*(*int8)(unsafe.Add(a, uint64(T+ah+11))))
	if a6 < a3-a7 {
		goto Y
	}
Z:
	if a4 != 1 {
		goto d
	}
	ak = m.G3
	if guarded && uint64(ak) >= m.MaxMem || !guarded && uint64(ak)|(m.MemSize.Load()-uint64(ak+4)) >= 1<<48 {
		panic(oob{})
	}
	cb = *(*int32)(unsafe.Add(a, uint64(ak)))
	if cb == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
aa:
	bD = *(*int64)(unsafe.Add(a, uint64(l0)))
	a9 = m.G2
	m.G2 = 0
	x = int64(uint64(bD)>>63) * 1408
	if guarded && uint64(x+2319384) >= m.MaxMem || !guarded && uint64(x+2319384)|(m.MemSize.Load()-uint64(x+2319384+8)) >= 1<<48 {
		panic(oob{})
	}
	W = *(*int64)(unsafe.Add(a, uint64(x+2319384)))
	X = W + 9
	bE = m.G1
	C = bE + 12
	if guarded && uint64(C) >= m.MaxMem || !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+4)) >= 1<<48 {
		panic(oob{})
	}
	al = int64(*(*uint32)(unsafe.Add(a, uint64(C))))
	t = 3
	u = 12018992
	if guarded && uint64(al<<(uint(t)%64)+u) >= m.MaxMem || !guarded && uint64(al<<(uint(t)%64)+u)|(m.MemSize.Load()-uint64(al<<(uint(t)%64)+u+8)) >= 1<<48 {
		panic(oob{})
	}
	bF = *(*int64)(unsafe.Add(a, uint64(al<<(uint(t)%64)+u)))
	Y = X + bF
	if guarded && uint64(Y) >= m.MaxMem || !guarded && uint64(Y)|(m.MemSize.Load()-uint64(Y+1)) >= 1<<48 {
		panic(oob{})
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint64(Y))))
	ba = cc + 1
	*(*uint8)(unsafe.Add(a, uint64(Y))) = uint8(ba)
	bb = base.I32_extend8_s(ba)
	am = int64(*(*uint32)(unsafe.Add(a, uint64(C))))
	if guarded && uint64(am<<(uint(t)%64)+u) >= m.MaxMem || !guarded && uint64(am<<(uint(t)%64)+u)|(m.MemSize.Load()-uint64(am<<(uint(t)%64)+u+8)) >= 1<<48 {
		panic(oob{})
	}
	an = *(*int64)(unsafe.Add(a, uint64(am<<(uint(t)%64)+u)))
	if guarded && uint64(W+an+11) >= m.MaxMem || !guarded && uint64(W+an+11)|(m.MemSize.Load()-uint64(W+an+11+1)) >= 1<<48 {
		panic(oob{})
	}
	bc = int32(*(*int8)(unsafe.Add(a, uint64(W+an+11))))
	if bc < bb {
		goto ab
	}
ac:
	if a9 != 1 {
		goto e
	}
	aq = m.G3
	if guarded && uint64(aq) >= m.MaxMem || !guarded && uint64(aq)|(m.MemSize.Load()-uint64(aq+4)) >= 1<<48 {
		panic(oob{})
	}
	ce = *(*int32)(unsafe.Add(a, uint64(aq)))
	if ce == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
ad:
	goto G
Y:
	a8 = a7 >> 1
	aT = base.I64_extend_i32_s(a6 - a8)
	bA = 0
	if !guarded && uint64(w+2320648)|(m.MemSize.Load()-uint64(w+2320648+8)) >= 1<<48 {
		panic(oob{})
	}
	bB = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(w+2320648))), base.Ui64(aT)))
	bC = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, _consts[113])), base.Ui64(aT)))
	ai = int64(*(*uint32)(unsafe.Add(a, uint64(B))))
	if guarded && uint64(ai<<3+12018992) >= m.MaxMem || !guarded && uint64(ai<<3+12018992)|(m.MemSize.Load()-uint64(ai<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	aj = *(*int64)(unsafe.Add(a, uint64(ai<<3+12018992)))
	if guarded && uint64(aj+U) >= m.MaxMem || !guarded && uint64(aj+U)|(m.MemSize.Load()-uint64(aj+U+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aj+U))) = uint8(a8)
	goto Z
d:
	m.G2 = a4
	goto aa
ab:
	bd = bc >> 1
	aU = base.I64_extend_i32_s(bd) + base.I64_extend_i32_s(bb)
	bG = 0
	if !guarded && uint64(x+2320648)|(m.MemSize.Load()-uint64(x+2320648+8)) >= 1<<48 {
		panic(oob{})
	}
	bH = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(x+2320648))), base.Ui64(aU)))
	bI = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, _consts[113])), base.Ui64(aU)))
	ao = int64(*(*uint32)(unsafe.Add(a, uint64(C))))
	if guarded && uint64(ao<<3+12018992) >= m.MaxMem || !guarded && uint64(ao<<3+12018992)|(m.MemSize.Load()-uint64(ao<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	ap = *(*int64)(unsafe.Add(a, uint64(ao<<3+12018992)))
	cd = 0 - bd
	if guarded && uint64(ap+X) >= m.MaxMem || !guarded && uint64(ap+X)|(m.MemSize.Load()-uint64(ap+X+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ap+X))) = uint8(cd)
	goto ac
e:
	m.G2 = a9
	goto ad
H:
	bL = *(*int64)(unsafe.Add(a, uint64(l)))
	m.StepsLeft = b - 1
	Fn1536(m, aW+80, bL)
	a = m.M
	b = m.StepsLeft
	goto I
J:
	m.StepsLeft = b - 1
	Fn3780(m, l1)
	a = m.M
	b = m.StepsLeft
	goto K
L:
	if guarded && uint64(l1 - -64) >= m.MaxMem || !guarded && uint64(l1 - -64)|(m.MemSize.Load()-uint64(l1 - -64 + 1)) >= 1<<48 {
		panic(oob{})
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint64(l1 - -64))))
	bf = ch
	goto M
}
func Fn8574(m *base.Module, l0 int64, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var kC, as, cJ, kD, fj, at, n, ah, N, au, bS, R, aI, dX, bT, kE int64
	var cK, bU, kF, kG, fk, cL, fl, u, kH, cM, fm, kI, o, fn, fo, bV int64
	var kJ, kK, kL, fp, aJ, kM, bW, fq, O, kN, kO, dY, fr, aK, fs, s int64
	var kP, ft, dZ, fu, kQ, cN, kR, kS, fv, kT, bX, kU, cO, kV, kW, kX int64
	var d, aL, fw, bY, p, kY, a1, kZ, bZ, d0, i, fx, d1, d2, t, b0 int64
	var d3, fy, fz, d4, fA, a2, b1, d5, ai, fB, fC, k0, a3, cP, fD, fE int64
	var k1, cQ, cR, d6, k2, k3, fF, fG, fH, fI, fJ, b2, b3, fK, k4, fL int64
	var a4, k5, fM, k6, b4, k7, c, J, cS, cT, k8, k9, cU, la, q, d7 int64
	var fN, cV, aM, lb, lc, d8, S, ld, le, lf, fO, fP, d9, v, ea, lg int64
	var T, fQ, lh, li, cW, lj, a5, fR, lk, j, k, b5, ll, b6, lm, fS int64
	var ln, fT, a6, lo, lp, fU, lq, fV, a7, lr, ls, fW, lt, fX, a8, lu int64
	var lv, fY, lw, fZ, a9, f0, cX, lx, cY, ly, f1, lz, f2, ba, lA, lB int64
	var f3, lC, f4, bb, f5, cZ, lD, c0, lE, f6, lF, f7, bc, lG, lH, f8 int64
	var lI, f9, bd, av, lJ, be, lK, lL, lM, b7, b8, ga, eb, gb, gc, lN int64
	var gd, bf, bg, ge, lO, gf, bh, bi, gg, lP, gh, bj, bk, gi, lQ, gj int64
	var bl, gk, lR, lS, gl, lT, gm, bm, lU, gn, lV, gp, bn, lW, gq, lX int64
	var gr, bo, lY, gs, lZ, gt, bp, gu, l2, gv, bq, gw, l3, l4, l5, gx int64
	var gy, gz, gA, l6, gB, br, bs, aN, b9, aw, gC, gD, c1, ax, c2, l7 int64
	var c3, l8, aj, ca, l9, cb, gE, gF, ma, mb, cc, cd, gG, ec, gH, gI int64
	var mc, gJ, gK, ay, gL, c4, c5, ce, gM, gN, md, bt, cf, gO, gP, me int64
	var c6, c7, ed, mf, mg, gQ, gR, gS, gT, gU, mh, mi, cg, ch, gV, ee int64
	var gW, c8, ci, ef, gX, gY, eg, cj, az, mj, bu, ck, cl, gZ, c9, aO int64
	var g0, g1, cm, g2, g3, mk, eh, da, g4, ei, ml, mm, g5, mn, db, mo int64
	var mp, mq, g6, ej, ek, mr, g7, ms, mt, h, el, dc, cn, dd, g8, de int64
	var aP, mu, mv, em, U, mw, mx, my, g9, ha, e, hb, hc, df, aQ, mz int64
	var mA, en, V, mB, mC, mD, hd, he, w, x, eo, mE, W, hf, mF, mG int64
	var y, ep, mH, X, hg, mI, mJ, aR, hh, hi, co, hj, hk, mK, eq, dg int64
	var hl, er, mL, mM, hm, z, es, mN, Y, hn, mO, mP, et, aS, ho, hp int64
	var cp, hq, hr, mQ, eu, dh, hs, ev, mR, mS, ht, A, ew, mT, Z, hu int64
	var mU, mV, aT, hv, P, ex, ey, f, di, Q, ak, al, mW, bv, mX, bw int64
	var hw, aU, aA, dj, dk, hx, hy, mY, bx, cq, hz, hA, mZ, dl, dm, ez int64
	var m0, m1, hB, hC, hD, hE, hF, hG, hH, cr, hI, hJ, m2, eA, dn, hK int64
	var eB, m3, m4, hL, do, dp, dq, cs, hM, hN, dr, aV, m5, m6, hO, aa int64
	var m7, m8, m9, hP, hQ, ab, l, hR, ct, eC, na, hS, eD, aB, ds, dt int64
	var cu, hT, nb, by, hU, hV, hW, nc, du, hX, eE, nd, ne, hY, hZ, h0 int64
	var h1, h2, nf, cv, cw, h3, ng, h4, bz, dv, dw, dx, h5, h6, h7, h8 int64
	var B, nh, ni, C, eF, nj, ac, h9, nk, nl, D, eG, nm, ad, ia, nn int64
	var no, aC, dy, dz, cx, ib, ic, np, bA, cy, id, ie, nq, dA, dB, eH int64
	var nr, ns, ig, ih, ii, ij, ik, nt, ar, cz, nu, il, bB, dC, dD, im int64
	var in, cA, io, ip, nv, eI, dE, iq, eJ, nw, nx, ir, eK, is, cB, it int64
	var iu, ny, eL, dF, iv, eM, nz, nA, iw, ix, iy, iz, cC, iA, iB, nB int64
	var eN, dG, iC, eO, nC, nD, iD, iE, am, nE, nF, iF, an, nG, nH, iG int64
	var ao, nI, nJ, iH, ap, nK, nL, E, eP, nM, ae, iI, nN, nO, F, eQ int64
	var nP, af, iJ, nQ, nR, G, eR, nS, ag, iK, nT, nU, aW, iL, aD, bC int64
	var nV, iM, iN, nW, iO, bD, nX, iP, iQ, iR, iS, iT, nY, eS, iU, iV int64
	var eT, nZ, n0, iW, aX, iX, aE, bE, n1, iY, iZ, n2, i0, bF, n3, n4 int64
	var r, H, g, aF, aY, aq, i1, i2, i3, bG, n5, i4, bH, i5, n6, i6 int64
	var bI, n7, cD, i7, dH, dI, i8, aG, dJ, cE, dK, i9, ja, n8, jb, bJ int64
	var dL, n9, jc, oa, ob, jd, oc, je, bK, jf, od, jg, bL, dM, oe, jh int64
	var of, og, ji, oh, jj, bM, oi, dN, oj, jk, jl, cF, eU, eV, jm, ok int64
	var bN, jn, ol, jo, om, jp, bO, dO, on, oo, op, oq, K int64
	var dP, eW, or, os, ot, ou, ov, ow, ox, oy, oz, jq, oA, bP, oB, oC int32
	var jr, oD, oE, oF, oG, oH, js, oI, oJ, jt, oK, oL, oM, ju, oN, oO int32
	var oP, oQ, oR, oS, oT, oU, oV, eX, oW, dQ, eY, oX, oY, cG, eZ, oZ int32
	var o0, aZ, e0, e1, e2, e3, o1, o2, jv, jw, e4, jx, jy, e5, jz, jA int32
	var jB, jC, jD, jE, o3, cH, o4, o5, o6, jF, jG, cI, o7, o8, o9, pa int32
	var jH, jI, pb, pc, pd, bQ, pe, jJ, jK, pf, jL, pg, dR, ph, pi, pj int32
	var pk, pl, pm, e6, jM, jN, e7, jO, jP, e8, jQ, jR, e9, jS, jT, pn int32
	var po, pp, pq, pr, dS, jU, ps, pt, pu, jV, jW, pv, pw, px, jX, py int32
	var pz, jY, jZ, pA, pB, pC, j0, pD, j1, pE, pF, j2, dT, pG, pH, pI int32
	var j3, pJ, j4, pK, j5, pL, j6, pM, pN, pO, pP, j7, j8, pQ, pR, j9 int32
	var pS, pT, pU, pV, pW, fa, a0, ka, dU, pX, pY, pZ, fb, p0, p1, p2 int32
	var p3, p4, kb, p5, aH, kc, p6, kd, p7, ke, p8, kf, p9, kg, kh, qa int32
	var qb, qc, ki, kj, kk, qd, qe, qf, kl, km, qg, kn, qh, qi, qj, ko int32
	var qk, fc, ql, kp, fd, fe, ff, fg, dV, qm, qn, qo, kq, kr, ks, qp int32
	var qq, qr, kt, ku, kv, qs, qt, qu, kw, I, qv, qw, kx, qx, fh, qy int32
	var qz, ky, kz, qA, qB, qC, qD, kA, qE, bR, qF, dW, fi, kB, L int32
	_, _, _, _, _, _, _, _, _, _, _, _ = kG, kK, kN, kR, os, ow, oA, oH, pb, p0, qh, qD
	kC = m.G0
	as = kC - 176
	m.G0 = as
	if guarded && uint64(l0 - -64) >= m.MaxMem || !guarded && uint64(l0 - -64)|(m.MemSize.Load()-uint64(l0 - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	cJ = *(*int64)(unsafe.Add(a, uint64(l0 - -64)))
	if guarded && uint64(cJ+856) >= m.MaxMem || !guarded && uint64(cJ+856)|(m.MemSize.Load()-uint64(cJ+856+8)) >= 1<<48 {
		panic(oob{})
	}
	kD = *(*int64)(unsafe.Add(a, uint64(cJ+856)))
	if base.B2i32(kD != 0) == 0 {
		goto aa
	}
	if guarded && uint64(as) >= m.MaxMem || !guarded && uint64(as)|(m.MemSize.Load()-uint64(as+176)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(as)+168)) = 0
	fj = -64
	at = l0
	dP = l1
	n = as
	ah = l0 - fj
	N = l0 + 12
	au = l0 + 352
	bS = l0 + 48
	R = l0 + 344
	aI = l0 + 384
	dX = as - fj
	eW = 0
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(aI) >= m.MaxMem || !guarded && uint64(aI)|(m.MemSize.Load()-uint64(aI+4)) >= 1<<48 {
		panic(oob{})
	}
	or = *(*int32)(unsafe.Add(a, uint64(aI)))
	if or != 0 {
		goto ac
	}
	if guarded && uint64(ah) >= m.MaxMem || !guarded && uint64(ah)|(m.MemSize.Load()-uint64(ah+8)) >= 1<<48 {
		panic(oob{})
	}
	bT = *(*int64)(unsafe.Add(a, uint64(ah)))
	if bT == 0 {
		goto ad
	}
	if guarded && uint64(bT+56) >= m.MaxMem || !guarded && uint64(bT+56)|(m.MemSize.Load()-uint64(bT+56+8)) >= 1<<48 {
		panic(oob{})
	}
	kE = *(*int64)(unsafe.Add(a, uint64(bT+56)))
	m.StepsLeft = b - 1
	os = Fn2701(m, kE, 0, 9223372036854775807)
	a = m.M
	b = m.StepsLeft
ad:
	cK = *(*int64)(unsafe.Add(a, uint64(ah)))
	if guarded && uint64(cK+56) >= m.MaxMem || !guarded && uint64(cK+56)|(m.MemSize.Load()-uint64(cK+56+8)) >= 1<<48 {
		panic(oob{})
	}
	bU = *(*int64)(unsafe.Add(a, uint64(cK+56)))
	if guarded && uint64(bU+80) >= m.MaxMem || !guarded && uint64(bU+80)|(m.MemSize.Load()-uint64(bU+80+8)) >= 1<<48 {
		panic(oob{})
	}
	kF = *(*int64)(unsafe.Add(a, uint64(bU+80)))
	if kF != 0 {
		goto ae
	}
af:
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+176)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(n)+168)) = 1
	fk = n + 168
	cL = 0
	fl = m.G0
	u = fl + -64
	m.G0 = u
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(u)+8)) = bS
	if !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+64)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(u)+56)) = cL
	*(*int64)(unsafe.Add(a, uint64(u)+48)) = cL
	*(*int64)(unsafe.Add(a, uint64(u)+40)) = cL
	*(*int64)(unsafe.Add(a, uint64(u)+32)) = 3
	*(*int64)(unsafe.Add(a, uint64(u)+24)) = cL
	kH = *(*int64)(unsafe.Add(a, uint64(fk)))
	*(*int64)(unsafe.Add(a, uint64(u)+16)) = kH
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cM = Fn16456(m, fl+-56, -1)
	a = m.M
	b = m.StepsLeft
	fm = cM - 1026
	if 4 < uint64(fm) {
		goto F
	}
	switch base.I32_wrap_i64(fm) - 1 {
	case 0, 1, 2:
		goto F
	case 3:
		goto E
	default:
	}
	*(*int64)(unsafe.Add(a, uint64(u)+32)) = 3
	goto E
b:
	m.G0 = K + 176
	m.StepsLeft = b
	return L
aa:
	K = as
	L = -6
	goto b
ag:
	if guarded && uint64(d - -64) >= m.MaxMem || !guarded && uint64(d - -64)|(m.MemSize.Load()-uint64(d - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	op = *(*int64)(unsafe.Add(a, uint64(d - -64)))
	m.StepsLeft = b - 1
	Fn3483(m, op)
	a = m.M
	b = m.StepsLeft
	oq = *(*int64)(unsafe.Add(a, uint64(d+40)))
	m.StepsLeft = b - 1
	Fn3483(m, oq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3483(m, d)
	a = m.M
	b = m.StepsLeft
	K = n
	L = bP
	goto b
ac:
	K = n
	L = -16
	goto b
ae:
	m.StepsLeft = b - 1
	Fn5018(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2840(m, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	kG = Fn2855(m, bU, 0, -1)
	a = m.M
	b = m.StepsLeft
	goto af
ah:
	if cM != 0 {
		goto ai
	}
aj:
	if guarded && uint64(au) >= m.MaxMem || !guarded && uint64(au)|(m.MemSize.Load()-uint64(au+8)) >= 1<<48 {
		panic(oob{})
	}
	kR = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(au))), base.Ui64(int64(-2))))
	if dP != 0 {
		goto ak
	}
	cO = *(*int64)(unsafe.Add(a, uint64(ah)))
	if guarded && uint64(cO+8) >= m.MaxMem || !guarded && uint64(cO+8)|(m.MemSize.Load()-uint64(cO+8+8)) >= 1<<48 {
		panic(oob{})
	}
	kV = *(*int64)(unsafe.Add(a, uint64(cO+8)))
	if kV == 0 {
		K = n
		L = eW
		goto b
	}
al:
	bP = 0
	if guarded && uint64(R) >= m.MaxMem || !guarded && uint64(R)|(m.MemSize.Load()-uint64(R+1)) >= 1<<48 {
		panic(oob{})
	}
	oB = int32(*(*uint8)(unsafe.Add(a, uint64(R))))
	if oB&6 != 0 {
		K = n
		L = bP
		goto b
	}
	kW = *(*int64)(unsafe.Add(a, uint64(au)))
	if kW&32 != 0 {
		K = n
		L = bP
		goto b
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[114]) {
		panic(oob{})
	}
	kX = *(*int64)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = b - 1
	d = Fn3508(m, kX, 3520, 88)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		K = n
		L = bP
		goto b
	}
	aL = d + 40
	m.StepsLeft = b - 1
	fw = Fn3506(m, 32768, 265664)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(aL) >= m.MaxMem || !guarded && uint64(aL)|(m.MemSize.Load()-uint64(aL+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aL))) = fw
	if fw == 0 {
		goto am
	}
	bY = d + 52
	if !guarded && uint64(bY)|(m.MemSize.Load()-uint64(bY+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(bY))) = 256
	p = d - -64
	if !guarded && m.MemSize.Load() < uint64(_consts[116]) {
		panic(oob{})
	}
	kY = *(*int64)(unsafe.Add(a, _consts[117]))
	m.StepsLeft = b - 1
	a1 = Fn3508(m, kY, 3264, 4096)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(p))) = a1
	if a1 == 0 {
		goto an
	}
	oC = 0
	if guarded && uint64(a1) >= m.MaxMem || !guarded && uint64(a1)|(m.MemSize.Load()-uint64(a1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(a1))) = uint8(oC)
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d))) = at
	bZ = d + 80
	if !guarded && uint64(bZ)|(m.MemSize.Load()-uint64(bZ+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bZ))) = 0
	d0 = d + 72
	*(*int64)(unsafe.Add(a, uint64(d0))) = 4096
	i = d + 8
	fx = 32
	d1 = 0
	if (i|N)&7 != d1 {
		fA = fx
		a2 = d1
		goto ao
	}
	if guarded {
		if uint64(N) >= m.MaxMem {
			panic(oob{})
		}
	}
	d2 = fx
	t = d1
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(N+t)|(m.MemSize.Load()-uint64(N+t+8)) >= 1<<48 {
		panic(oob{})
	}
	b0 = *(*int64)(unsafe.Add(a, uint64(N+t)))
	d3 = (b0 ^ -1) & (b0 - 72340172838076673) & -9187201950435737472
	if d3 != 0 {
		goto aq
	}
	if d2 == 8 {
		goto ar
	}
	if guarded && uint64(i+t) >= m.MaxMem || !guarded && uint64(i+t)|(m.MemSize.Load()-uint64(i+t+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(i+t))) = b0
	fy = 8
	fz = t + fy
	d4 = d2 - fy
	if 7 < uint64(d4) {
		d2 = d4
		t = fz
		goto ap
	}
	fA = d4
	a2 = fz
ao:
	b1 = fA - 1
	d5 = b1
	ai = a2
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d5 == 0 {
		goto at
	}
	if guarded && uint64(N+ai) >= m.MaxMem || !guarded && uint64(N+ai)|(m.MemSize.Load()-uint64(N+ai+1)) >= 1<<48 {
		panic(oob{})
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint64(N+ai))))
	if guarded && uint64(i+ai) >= m.MaxMem || !guarded && uint64(i+ai)|(m.MemSize.Load()-uint64(i+ai+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(i+ai))) = uint8(jr)
	fB = 1
	if jr != 0 {
		d5 = d5 - fB
		ai = ai + fB
		goto as
	}
q:
	*(*int64)(unsafe.Add(a, uint64(n)+160)) = i
	fC = n + 160
	k0 = m.G0
	a3 = k0 - 16
	m.G0 = a3
	if guarded && uint64(a3) >= m.MaxMem || !guarded && uint64(a3)|(m.MemSize.Load()-uint64(a3+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a3)+8)) = fC
	cP = p + 8
	if !guarded && uint64(cP)|(m.MemSize.Load()-uint64(cP+8)) >= 1<<48 {
		panic(oob{})
	}
	fD = *(*int64)(unsafe.Add(a, uint64(cP)))
	if fD == 0 {
		goto au
	}
	cQ = fD
av:
	cR = p + 16
	if !guarded && uint64(cR)|(m.MemSize.Load()-uint64(cR+8)) >= 1<<48 {
		panic(oob{})
	}
	d6 = *(*int64)(unsafe.Add(a, uint64(cR)))
	if uint64(d6) < uint64(cQ) {
		goto aw
	}
	fH = cQ
ax:
	fI = fH + 1
ay:
	fJ = 16
	*(*int64)(unsafe.Add(a, uint64(p+fJ))) = fI
	m.G0 = a3 + fJ
	if guarded {
		if uint64(d)+8 >= m.MaxMem {
			panic(oob{})
		}
	}
	b2 = 0
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = b2 + 1
	if !guarded && uint64(i+b2)|(m.MemSize.Load()-uint64(i+b2+1)) >= 1<<48 {
		panic(oob{})
	}
	oF = int32(*(*uint8)(unsafe.Add(a, uint64(i+b2))))
	if oF != 0 {
		b2 = b3
		goto az
	}
	if guarded && uint64(b3-1+i-1) >= m.MaxMem || !guarded && uint64(b3-1+i-1)|(m.MemSize.Load()-uint64(b3-1+i-1+1)) >= 1<<48 {
		panic(oob{})
	}
	oG = int32(*(*uint8)(unsafe.Add(a, uint64(b3-1+i-1))))
	if 246 <= uint32((oG-58)&255) {
		goto aA
	}
aB:
	k5 = int64(*(*int32)(unsafe.Add(a, uint64(bY))))
	fM = k5 << 7
	if fM != 0 {
		goto aC
	}
aD:
	b4 = 0
	k7 = m.G0
	c = k7 - 240
	m.G0 = c
	J = *(*int64)(unsafe.Add(a, uint64(d)))
	if guarded && uint64(J+80) >= m.MaxMem || !guarded && uint64(J+80)|(m.MemSize.Load()-uint64(J+80+8)) >= 1<<48 {
		panic(oob{})
	}
	cS = *(*int64)(unsafe.Add(a, uint64(J+80)))
	if guarded && uint64(cS+168) >= m.MaxMem || !guarded && uint64(cS+168)|(m.MemSize.Load()-uint64(cS+168+4)) >= 1<<48 {
		panic(oob{})
	}
	js = *(*int32)(unsafe.Add(a, uint64(cS+168)))
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+208)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+200)) = b4
	*(*int64)(unsafe.Add(a, uint64(c)+192)) = b4
	*(*int64)(unsafe.Add(a, uint64(c)+184)) = b4
	*(*int64)(unsafe.Add(a, uint64(c)+176)) = b4
	if guarded && uint64(J - -64) >= m.MaxMem || !guarded && uint64(J - -64)|(m.MemSize.Load()-uint64(J - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	cT = *(*int64)(unsafe.Add(a, uint64(J - -64)))
	if guarded && uint64(cT+8) >= m.MaxMem || !guarded && uint64(cT+8)|(m.MemSize.Load()-uint64(cT+8+8)) >= 1<<48 {
		panic(oob{})
	}
	k8 = *(*int64)(unsafe.Add(a, uint64(cT+8)))
	k9 = base.I64_div_u_s(k8<<9, base.I64_extend_i32_u(js))
	if guarded && uint64(J+72) >= m.MaxMem || !guarded && uint64(J+72)|(m.MemSize.Load()-uint64(J+72+8)) >= 1<<48 {
		panic(oob{})
	}
	cU = *(*int64)(unsafe.Add(a, uint64(J+72)))
	if !guarded && m.MemSize.Load() < uint64(_consts[118]) {
		panic(oob{})
	}
	oI = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if oI == 0 {
		goto aE
	}
aF:
	m.StepsLeft = b - 1
	eX = Fn8585(m, d, 1, c+200, c+184)
	a = m.M
	b = m.StepsLeft
	if eX != 0 {
		goto aG
	}
	dQ = 0
aH:
	a5 = k9 - 1
	eY = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if dQ != 0 {
		cG = dQ
		eZ = eY
		goto G
	}
	if eY&1 == 0 {
		cG = dQ
		eZ = eY
		goto G
	}
	m.StepsLeft = b - 1
	oX = Fn8585(m, d, a5, c+192, c+176)
	a = m.M
	b = m.StepsLeft
	oY = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	cG = oX
	eZ = oY
G:
	if cG != 0 {
		aZ = cG
		goto l
	}
	if eZ&1 == 0 {
		aZ = cG
		goto l
	}
	if guarded && uint64(cU+136) >= m.MaxMem || !guarded && uint64(cU+136)|(m.MemSize.Load()-uint64(cU+136+8)) >= 1<<48 {
		panic(oob{})
	}
	fR = *(*int64)(unsafe.Add(a, uint64(cU+136)))
	if fR == 0 {
		goto aI
	}
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+232)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+224)) = 0
	m.StepsLeft = b - 1
	oZ = m.T0[fR].(func(*base.Module, int64, int64) int32)(m, J, c+224)
	a = m.M
	b = m.StepsLeft
	if oZ != 0 {
		aZ = 0
		goto l
	}
	lk = *(*int64)(unsafe.Add(a, uint64(c)+224))
	m.StepsLeft = b - 1
	o0 = Fn8585(m, d, lk, c+192, c+176)
	a = m.M
	b = m.StepsLeft
	aZ = o0
l:
	j = *(*int64)(unsafe.Add(a, uint64(c)+200))
	if aZ|eX == 0 {
		db = j
		goto m
	}
	k = *(*int64)(unsafe.Add(a, uint64(c)+192))
	if j == 0 {
		goto r
	}
	if k == 0 {
		goto r
	}
	b5 = j + 24
	if guarded && uint64(b5) >= m.MaxMem || !guarded && uint64(b5)|(m.MemSize.Load()-uint64(b5+8)) >= 1<<48 {
		panic(oob{})
	}
	ll = *(*int64)(unsafe.Add(a, uint64(b5)))
	b6 = k + 32
	if guarded && uint64(b6) >= m.MaxMem || !guarded && uint64(b6)|(m.MemSize.Load()-uint64(b6+8)) >= 1<<48 {
		panic(oob{})
	}
	lm = *(*int64)(unsafe.Add(a, uint64(b6)))
	if ll != lm {
		goto aJ
	}
	e0 = 0
aK:
	if !guarded && uint64(j+32)|(m.MemSize.Load()-uint64(j+32+8)) >= 1<<48 {
		panic(oob{})
	}
	lr = *(*int64)(unsafe.Add(a, uint64(j+32)))
	if guarded && uint64(k+24) >= m.MaxMem || !guarded && uint64(k+24)|(m.MemSize.Load()-uint64(k+24+8)) >= 1<<48 {
		panic(oob{})
	}
	ls = *(*int64)(unsafe.Add(a, uint64(k+24)))
	if lr != ls {
		goto aL
	}
	e1 = e0
aM:
	f0 = 40
	cX = j + f0
	if !guarded && uint64(cX)|(m.MemSize.Load()-uint64(cX+8)) >= 1<<48 {
		panic(oob{})
	}
	lx = *(*int64)(unsafe.Add(a, uint64(cX)))
	cY = k + f0
	if !guarded && uint64(cY)|(m.MemSize.Load()-uint64(cY+8)) >= 1<<48 {
		panic(oob{})
	}
	ly = *(*int64)(unsafe.Add(a, uint64(cY)))
	if lx != ly {
		goto aN
	}
	e2 = e1
aO:
	f5 = 48
	cZ = j + f5
	if !guarded && uint64(cZ)|(m.MemSize.Load()-uint64(cZ+8)) >= 1<<48 {
		panic(oob{})
	}
	lD = *(*int64)(unsafe.Add(a, uint64(cZ)))
	c0 = k + f5
	if !guarded && uint64(c0)|(m.MemSize.Load()-uint64(c0+8)) >= 1<<48 {
		panic(oob{})
	}
	lE = *(*int64)(unsafe.Add(a, uint64(c0)))
	if lD != lE {
		goto aP
	}
	e3 = e2
aQ:
	av = -64
	if guarded && uint64(k-av) >= m.MaxMem || !guarded && uint64(k-av)|(m.MemSize.Load()-uint64(k-av+8)) >= 1<<48 {
		panic(oob{})
	}
	lJ = *(*int64)(unsafe.Add(a, uint64(k-av)))
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+240)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+232)) = lJ
	be = 56
	if !guarded && uint64(k+be)|(m.MemSize.Load()-uint64(k+be+8)) >= 1<<48 {
		panic(oob{})
	}
	lK = *(*int64)(unsafe.Add(a, uint64(k+be)))
	*(*int64)(unsafe.Add(a, uint64(c)+224)) = lK
	if !guarded && uint64(j+be)|(m.MemSize.Load()-uint64(j+be+8)) >= 1<<48 {
		panic(oob{})
	}
	lL = *(*int64)(unsafe.Add(a, uint64(j+be)))
	*(*int64)(unsafe.Add(a, uint64(c)+208)) = lL
	if guarded && uint64(j-av) >= m.MaxMem || !guarded && uint64(j-av)|(m.MemSize.Load()-uint64(j-av+8)) >= 1<<48 {
		panic(oob{})
	}
	lM = *(*int64)(unsafe.Add(a, uint64(j-av)))
	*(*int64)(unsafe.Add(a, uint64(c)+216)) = lM
	if guarded {
		if uint64(c+208) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(c+224) >= m.MaxMem {
			panic(oob{})
		}
	}
	b7 = c + 208
	b8 = c + 224
	ga = 16
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(b7)|(m.MemSize.Load()-uint64(b7+1)) >= 1<<48 {
		panic(oob{})
	}
	o1 = int32(*(*uint8)(unsafe.Add(a, uint64(b7))))
	if !guarded && uint64(b8)|(m.MemSize.Load()-uint64(b8+1)) >= 1<<48 {
		panic(oob{})
	}
	o2 = int32(*(*uint8)(unsafe.Add(a, uint64(b8))))
	jv = o1 - o2
	if jv != 0 {
		jw = jv
		goto aS
	}
	eb = 1
	gb = ga - eb
	if gb != 0 {
		b7 = b7 + eb
		b8 = b8 + eb
		ga = gb
		goto aR
	}
	jw = 0
aS:
	if jw != 0 {
		goto aT
	}
	e4 = e3
aU:
	bg = 80
	if !guarded && uint64(j+bg)|(m.MemSize.Load()-uint64(j+bg+4)) >= 1<<48 {
		panic(oob{})
	}
	jx = *(*int32)(unsafe.Add(a, uint64(j+bg)))
	if !guarded && uint64(k+bg)|(m.MemSize.Load()-uint64(k+bg+4)) >= 1<<48 {
		panic(oob{})
	}
	jy = *(*int32)(unsafe.Add(a, uint64(k+bg)))
	if jx != jy {
		goto aV
	}
	e5 = e4
aW:
	bi = 84
	if !guarded && uint64(j+bi)|(m.MemSize.Load()-uint64(j+bi+4)) >= 1<<48 {
		panic(oob{})
	}
	jz = *(*int32)(unsafe.Add(a, uint64(j+bi)))
	if !guarded && uint64(k+bi)|(m.MemSize.Load()-uint64(k+bi+4)) >= 1<<48 {
		panic(oob{})
	}
	jA = *(*int32)(unsafe.Add(a, uint64(k+bi)))
	if jz != jA {
		goto aX
	}
	jB = e5
aY:
	bk = 88
	if !guarded && uint64(j+bk)|(m.MemSize.Load()-uint64(j+bk+4)) >= 1<<48 {
		panic(oob{})
	}
	jC = *(*int32)(unsafe.Add(a, uint64(j+bk)))
	if !guarded && uint64(k+bk)|(m.MemSize.Load()-uint64(k+bk+4)) >= 1<<48 {
		panic(oob{})
	}
	jD = *(*int32)(unsafe.Add(a, uint64(k+bk)))
	if jC != jD {
		goto aZ
	}
	jE = jB
a0:
	gk = j + 32
	lR = *(*int64)(unsafe.Add(a, uint64(gk)))
	if a5 == lR {
		goto a1
	}
	gl = 0
	lT = m.G0
	gm = 16
	bm = lT - gm
	m.G0 = bm
	if guarded && uint64(bm) >= m.MaxMem || !guarded && uint64(bm)|(m.MemSize.Load()-uint64(bm+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bm)+8)) = gl
	m.StepsLeft = b - 1
	Fn1592(m, 509723, gl)
	a = m.M
	b = m.StepsLeft
	m.G0 = bm + gm
	lU = *(*int64)(unsafe.Add(a, uint64(gk)))
	*(*int64)(unsafe.Add(a, uint64(c)+48)) = lU
	*(*int64)(unsafe.Add(a, uint64(c)+56)) = a5
	gn = c + 48
	lV = m.G0
	gp = 16
	bn = lV - gp
	m.G0 = bn
	if guarded && uint64(bn) >= m.MaxMem || !guarded && uint64(bn)|(m.MemSize.Load()-uint64(bn+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bn)+8)) = gn
	m.StepsLeft = b - 1
	Fn1592(m, 509353, gn)
	a = m.M
	b = m.StepsLeft
	m.G0 = bn + gp
	lW = *(*int64)(unsafe.Add(a, uint64(k+24)))
	if lW == a5 {
		goto H
	}
a2:
	gq = 0
	lX = m.G0
	gr = 16
	bo = lX - gr
	m.G0 = bo
	if guarded && uint64(bo) >= m.MaxMem || !guarded && uint64(bo)|(m.MemSize.Load()-uint64(bo+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bo)+8)) = gq
	m.StepsLeft = b - 1
	Fn1592(m, 509795, gq)
	a = m.M
	b = m.StepsLeft
	m.G0 = bo + gr
	lY = *(*int64)(unsafe.Add(a, uint64(k+24)))
	*(*int64)(unsafe.Add(a, uint64(c)+40)) = a5
	*(*int64)(unsafe.Add(a, uint64(c)+32)) = lY
	gs = c + 32
	lZ = m.G0
	gt = 16
	bp = lZ - gt
	m.G0 = bp
	if guarded && uint64(bp) >= m.MaxMem || !guarded && uint64(bp)|(m.MemSize.Load()-uint64(bp+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bp)+8)) = gs
	m.StepsLeft = b - 1
	Fn1592(m, 509353, gs)
	a = m.M
	b = m.StepsLeft
	m.G0 = bp + gt
H:
	gu = 0
	l2 = m.G0
	gv = 16
	bq = l2 - gv
	m.G0 = bq
	if guarded && uint64(bq) >= m.MaxMem || !guarded && uint64(bq)|(m.MemSize.Load()-uint64(bq+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bq)+8)) = gu
	m.StepsLeft = b - 1
	Fn1592(m, 509851, gu)
	a = m.M
	b = m.StepsLeft
	m.G0 = bq + gv
r:
	if eX != 0 {
		goto a3
	}
	if aZ == 0 {
		db = j
		goto m
	}
	l4 = *(*int64)(unsafe.Add(a, uint64(c)+176))
	m.StepsLeft = b - 1
	Fn3483(m, j)
	a = m.M
	b = m.StepsLeft
	l5 = *(*int64)(unsafe.Add(a, uint64(c)+184))
	m.StepsLeft = b - 1
	Fn3483(m, l5)
	a = m.M
	b = m.StepsLeft
	gx = k
	gy = l4
	gz = 509250
a4:
	gA = 0
	l6 = m.G0
	gB = 16
	br = l6 - gB
	m.G0 = br
	if guarded && uint64(br) >= m.MaxMem || !guarded && uint64(br)|(m.MemSize.Load()-uint64(br+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(br)+8)) = gA
	m.StepsLeft = b - 1
	Fn1592(m, gz, gA)
	a = m.M
	b = m.StepsLeft
	m.G0 = br + gB
	bs = gx
	aN = gy
a5:
	if bs == 0 {
		ej = bs
		ek = aN
		goto s
	}
	if aN == 0 {
		ej = bs
		ek = aN
		goto s
	}
	b9 = bs + 80
	if guarded && uint64(b9) >= m.MaxMem || !guarded && uint64(b9)|(m.MemSize.Load()-uint64(b9+4)) >= 1<<48 {
		panic(oob{})
	}
	o3 = *(*int32)(unsafe.Add(a, uint64(b9)))
	if o3 == 0 {
		goto I
	}
	aw = d - -64
	gC = base.I64_extend_i32_u(int32(uint32(js) >> 9))
	gD = d + 52
	c1 = aN + 56
	cH = 0
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o4 = *(*int32)(unsafe.Add(a, uint64(gD)))
	if uint32(o4-1) <= uint32(cH) {
		goto I
	}
	ax = *(*int64)(unsafe.Add(a, uint64(d)))
	if guarded && uint64(ax+80) >= m.MaxMem || !guarded && uint64(ax+80)|(m.MemSize.Load()-uint64(ax+80+8)) >= 1<<48 {
		panic(oob{})
	}
	c2 = *(*int64)(unsafe.Add(a, uint64(ax+80)))
	if guarded && uint64(c2+168) >= m.MaxMem || !guarded && uint64(c2+168)|(m.MemSize.Load()-uint64(c2+168+4)) >= 1<<48 {
		panic(oob{})
	}
	l7 = int64(*(*uint32)(unsafe.Add(a, uint64(c2+168))))
	if guarded && uint64(ax - -64) >= m.MaxMem || !guarded && uint64(ax - -64)|(m.MemSize.Load()-uint64(ax - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	c3 = *(*int64)(unsafe.Add(a, uint64(ax - -64)))
	if guarded && uint64(c3+8) >= m.MaxMem || !guarded && uint64(c3+8)|(m.MemSize.Load()-uint64(c3+8+8)) >= 1<<48 {
		panic(oob{})
	}
	l8 = *(*int64)(unsafe.Add(a, uint64(c3+8)))
	aj = aN + base.I64_extend_i32_u(cH)<<7
	ca = aj + 40
	if guarded && uint64(ca) >= m.MaxMem || !guarded && uint64(ca)|(m.MemSize.Load()-uint64(ca+8)) >= 1<<48 {
		panic(oob{})
	}
	l9 = *(*int64)(unsafe.Add(a, uint64(ca)))
	cb = aj + 32
	if guarded && uint64(cb) >= m.MaxMem || !guarded && uint64(cb)|(m.MemSize.Load()-uint64(cb+8)) >= 1<<48 {
		panic(oob{})
	}
	gE = *(*int64)(unsafe.Add(a, uint64(cb)))
	gF = 0
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+240)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+232)) = gF
	*(*int64)(unsafe.Add(a, uint64(c)+224)) = gF
	if guarded && uint64(aj) >= m.MaxMem || !guarded && uint64(aj)|(m.MemSize.Load()-uint64(aj+8)) >= 1<<48 {
		panic(oob{})
	}
	ma = *(*int64)(unsafe.Add(a, uint64(aj)))
	*(*int64)(unsafe.Add(a, uint64(c)+208)) = ma
	mb = *(*int64)(unsafe.Add(a, uint64(aj)+8))
	*(*int64)(unsafe.Add(a, uint64(c)+216)) = mb
	if guarded {
		if uint64(c+208) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(c+224) >= m.MaxMem {
			panic(oob{})
		}
	}
	cc = c + 208
	cd = c + 224
	gG = 16
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(cc)|(m.MemSize.Load()-uint64(cc+1)) >= 1<<48 {
		panic(oob{})
	}
	o5 = int32(*(*uint8)(unsafe.Add(a, uint64(cc))))
	if !guarded && uint64(cd)|(m.MemSize.Load()-uint64(cd+1)) >= 1<<48 {
		panic(oob{})
	}
	o6 = int32(*(*uint8)(unsafe.Add(a, uint64(cd))))
	jF = o5 - o6
	if jF != 0 {
		jG = jF
		goto a8
	}
	ec = 1
	gH = gG - ec
	if gH != 0 {
		cc = cc + ec
		cd = cd + ec
		gG = gH
		goto a7
	}
	jG = 0
a8:
	if jG == 0 {
		goto n
	}
	gI = *(*int64)(unsafe.Add(a, uint64(ca)))
	mc = base.I64_div_u_s(l8<<9, l7)
	gJ = mc - 1
	if uint64(gJ) < uint64(gI) {
		goto n
	}
	gK = *(*int64)(unsafe.Add(a, uint64(cb)))
	if uint64(gJ) < uint64(gK) {
		goto n
	}
	if uint64(gI) < uint64(gK) {
		goto n
	}
	cI = cH + 1
	o7 = *(*int32)(unsafe.Add(a, uint64(gD)))
	if cI < o7 {
		goto a9
	}
ba:
	*(*int64)(unsafe.Add(a, uint64(c)+232)) = 2202686893784827552
	*(*int64)(unsafe.Add(a, uint64(c)+224)) = 5565048347147733007
	mh = *(*int64)(unsafe.Add(a, uint64(aj)))
	*(*int64)(unsafe.Add(a, uint64(c)+208)) = mh
	mi = *(*int64)(unsafe.Add(a, uint64(aj)+8))
	*(*int64)(unsafe.Add(a, uint64(c)+216)) = mi
	if guarded {
		if uint64(c+208) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(c+224) >= m.MaxMem {
			panic(oob{})
		}
	}
	cg = c + 208
	ch = c + 224
	gV = 16
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(cg)|(m.MemSize.Load()-uint64(cg+1)) >= 1<<48 {
		panic(oob{})
	}
	o9 = int32(*(*uint8)(unsafe.Add(a, uint64(cg))))
	if !guarded && uint64(ch)|(m.MemSize.Load()-uint64(ch+1)) >= 1<<48 {
		panic(oob{})
	}
	pa = int32(*(*uint8)(unsafe.Add(a, uint64(ch))))
	jH = o9 - pa
	if jH != 0 {
		jI = jH
		goto bc
	}
	ee = 1
	gW = gV - ee
	if gW != 0 {
		cg = cg + ee
		ch = ch + ee
		gV = gW
		goto bb
	}
	jI = 0
bc:
	if jI != 0 {
		goto bd
	}
	c8 = *(*int64)(unsafe.Add(a, uint64(d+40)))
	ci = base.I64_extend_i32_u(cI)
	if guarded && uint64(c8+ci<<7+16) >= m.MaxMem || !guarded && uint64(c8+ci<<7+16)|(m.MemSize.Load()-uint64(c8+ci<<7+16+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c8+ci<<7+16))) = 1
	ef = ci
be:
	gX = d + 40
	gY = *(*int64)(unsafe.Add(a, uint64(gX)))
	eg = 16
	*(*int64)(unsafe.Add(a, uint64(c))) = aj + eg
	cj = ef << 7
	az = gY + cj
	mj = m.G0
	bu = mj - eg
	m.G0 = bu
	if guarded && uint64(bu) >= m.MaxMem || !guarded && uint64(bu)|(m.MemSize.Load()-uint64(bu+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bu)+8)) = c
	m.StepsLeft = b - 1
	pb = Fn16426(m, az+21, 2147483647, 509903, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = bu + eg
	pc = 0
	if guarded && uint64(az+94) >= m.MaxMem || !guarded && uint64(az+94)|(m.MemSize.Load()-uint64(az+94+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(az+94))) = uint8(pc)
	if guarded {
		if uint64(c1) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(gY)+uint64(ef)*128+58 >= m.MaxMem {
			panic(oob{})
		}
	}
	ck = 0
	cl = c1
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(cl)|(m.MemSize.Load()-uint64(cl+2)) >= 1<<48 {
		panic(oob{})
	}
	pd = int32(*(*uint16)(unsafe.Add(a, uint64(cl))))
	bQ = pd & 127
	if bQ != 0 {
		goto bg
	}
	jK = 0
bh:
	if !guarded && uint64(ck+(az+58))|(m.MemSize.Load()-uint64(ck+(az+58)+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ck+(az+58)))) = uint8(jK)
	gZ = ck + 1
	if gZ != 36 {
		ck = gZ
		cl = cl + 2
		goto bf
	}
	c9 = *(*int64)(unsafe.Add(a, uint64(gX)))
	pf = 1
	if guarded && uint64(c9+cj+20) >= m.MaxMem || !guarded && uint64(c9+cj+20)|(m.MemSize.Load()-uint64(c9+cj+20+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c9+cj+20))) = uint8(pf)
n:
	jL = cH + 1
	pg = *(*int32)(unsafe.Add(a, uint64(b9)))
	if uint32(jL) < uint32(pg) {
		c1 = c1 + 128
		cH = jL
		goto a6
	}
I:
	m.StepsLeft = b - 1
	Fn3483(m, aN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3483(m, bs)
	a = m.M
	b = m.StepsLeft
	aO = d - -64
	g0 = 509200
	m.StepsLeft = b - 1
	g1 = Fn16396(m, g0)
	a = m.M
	b = m.StepsLeft
	cm = aO + 8
	if guarded && uint64(cm) >= m.MaxMem || !guarded && uint64(cm)|(m.MemSize.Load()-uint64(cm+8)) >= 1<<48 {
		panic(oob{})
	}
	g2 = *(*int64)(unsafe.Add(a, uint64(cm)))
	if g2 == 0 {
		goto bi
	}
	eh = g2
bj:
	da = aO + 16
	if !guarded && uint64(da)|(m.MemSize.Load()-uint64(da+8)) >= 1<<48 {
		panic(oob{})
	}
	g4 = *(*int64)(unsafe.Add(a, uint64(da)))
	ei = g1 + 1
	if uint64(g4+ei) <= uint64(eh) {
		goto bk
	}
	g5 = eh + 1
bl:
	*(*int64)(unsafe.Add(a, uint64(da))) = g5
	dR = 1
bm:
	m.G0 = c + 240
	if dR <= 0 {
		goto bn
	}
bo:
	aW = *(*int64)(unsafe.Add(a, uint64(d0)))
	if aW == 0 {
		goto bp
	}
	aD = *(*int64)(unsafe.Add(a, uint64(p)))
	bC = *(*int64)(unsafe.Add(a, uint64(bZ)))
	if uint64(aW) < uint64(bC) {
		goto J
	}
	if (aW-bC)&4294967295 == 0 {
		goto J
	}
	qv = 0
	if guarded && uint64(bC+aD) >= m.MaxMem || !guarded && uint64(bC+aD)|(m.MemSize.Load()-uint64(bC+aD+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bC+aD))) = uint8(qv)
bq:
	nV = *(*int64)(unsafe.Add(a, uint64(p)))
	iM = nV
br:
	*(*int64)(unsafe.Add(a, uint64(n)+128)) = iM
	iN = n + 128
	nW = m.G0
	iO = 16
	bD = nW - iO
	m.G0 = bD
	if guarded && uint64(bD) >= m.MaxMem || !guarded && uint64(bD)|(m.MemSize.Load()-uint64(bD+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bD)+8)) = iN
	m.StepsLeft = b - 1
	Fn1592(m, 508807, iN)
	a = m.M
	b = m.StepsLeft
	m.G0 = bD + iO
	nX = *(*int64)(unsafe.Add(a, uint64(p)))
	m.StepsLeft = b - 1
	Fn3483(m, nX)
	a = m.M
	b = m.StepsLeft
	r = at
	ky = dP
	H = d
	g = n
	aF = ah
	aY = N
	aq = au
	i1 = bS
	i2 = R
	i3 = aI
	bG = dX
bs:
	if 18446744073709547521 <= uint64(H) {
		goto bt
	}
	if guarded && uint64(H+56) >= m.MaxMem || !guarded && uint64(H+56)|(m.MemSize.Load()-uint64(H+56+1)) >= 1<<48 {
		panic(oob{})
	}
	qB = int32(*(*uint8)(unsafe.Add(a, uint64(H+56))))
	if qB == 1 {
		goto bu
	}
bv:
	if guarded && uint64(aF) >= m.MaxMem || !guarded && uint64(aF)|(m.MemSize.Load()-uint64(aF+8)) >= 1<<48 {
		panic(oob{})
	}
	n7 = *(*int64)(unsafe.Add(a, uint64(aF)))
	m.StepsLeft = b - 1
	qD = Fn16304(m, n7+192, 2, 0)
	a = m.M
	b = m.StepsLeft
	kA = 0
	cD = H + 52
	if guarded && uint64(cD) >= m.MaxMem || !guarded && uint64(cD)|(m.MemSize.Load()-uint64(cD+4)) >= 1<<48 {
		panic(oob{})
	}
	qE = *(*int32)(unsafe.Add(a, uint64(cD)))
	if qE < 2 {
		dW = kA
		goto t
	}
	if guarded {
		if uint64(H)+40 >= m.MaxMem {
			panic(oob{})
		}
	}
	i7 = 1
	dH = 149
	bR = 1
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = H + 40
	if !guarded && uint64(dI)|(m.MemSize.Load()-uint64(dI+8)) >= 1<<48 {
		panic(oob{})
	}
	i8 = *(*int64)(unsafe.Add(a, uint64(dI)))
	aG = i8 + dH
	if guarded && uint64(aG-13) >= m.MaxMem || !guarded && uint64(aG-13)|(m.MemSize.Load()-uint64(aG-13+8)) >= 1<<48 {
		panic(oob{})
	}
	dJ = *(*int64)(unsafe.Add(a, uint64(aG-13)))
	if dJ == 0 {
		goto u
	}
	if guarded && uint64(aG-21) >= m.MaxMem || !guarded && uint64(aG-21)|(m.MemSize.Load()-uint64(aG-21+8)) >= 1<<48 {
		panic(oob{})
	}
	cE = *(*int64)(unsafe.Add(a, uint64(aG-21)))
	dK = *(*int64)(unsafe.Add(a, uint64(aF)))
	if guarded && uint64(dK+8) >= m.MaxMem || !guarded && uint64(dK+8)|(m.MemSize.Load()-uint64(dK+8+8)) >= 1<<48 {
		panic(oob{})
	}
	i9 = *(*int64)(unsafe.Add(a, uint64(dK+8)))
	if uint64(i9) <= uint64(cE) {
		goto bx
	}
	if uint64(i9) < uint64(dJ+cE) {
		goto by
	}
	jk = i8
	jl = dJ
bz:
	cF = dH + jk
	if guarded && uint64(cF-5) >= m.MaxMem || !guarded && uint64(cF-5)|(m.MemSize.Load()-uint64(cF-5+4)) >= 1<<48 {
		panic(oob{})
	}
	qF = *(*int32)(unsafe.Add(a, uint64(cF-5)))
	m.StepsLeft = b - 1
	eU = Fn8573(m, r, bR, cE, jl, qF, cF)
	a = m.M
	b = m.StepsLeft
	if uint64(eU) < 18446744073709547521 {
		goto u
	}
	if eU != -6 {
		if guarded && uint64(g+32) >= m.MaxMem || !guarded && uint64(g+32)|(m.MemSize.Load()-uint64(g+32+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(g+32))) = eU
		if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+28)) >= 1<<48 {
			panic(oob{})
		}
		*(*int32)(unsafe.Add(a, uint64(g)+24)) = bR
		*(*int64)(unsafe.Add(a, uint64(g)+16)) = aY
		eV = 16
		jm = g + eV
		ok = m.G0
		bN = ok - eV
		m.G0 = bN
		if guarded && uint64(bN) >= m.MaxMem || !guarded && uint64(bN)|(m.MemSize.Load()-uint64(bN+16)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(bN)+8)) = jm
		m.StepsLeft = b - 1
		Fn1592(m, 508989, jm)
		a = m.M
		b = m.StepsLeft
		m.G0 = bN + eV
	}
u:
	jn = i7 + 1
	ol = int64(*(*int32)(unsafe.Add(a, uint64(cD))))
	if jn < ol {
		i7 = jn
		dH = dH + 128
		bR = bR + 1
		goto bw
	}
	dW = kA
t:
	if guarded && uint64(H+40) >= m.MaxMem || !guarded && uint64(H+40)|(m.MemSize.Load()-uint64(H+40+8)) >= 1<<48 {
		panic(oob{})
	}
	oo = *(*int64)(unsafe.Add(a, uint64(H+40)))
	m.StepsLeft = b - 1
	Fn3483(m, oo)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3483(m, H)
	a = m.M
	b = m.StepsLeft
	fi = dW
bA:
	kB = -11
	if fi == kB {
		at = r
		dP = ky
		n = g
		ah = aF
		N = aY
		au = aq
		bS = i1
		R = i2
		aI = i3
		dX = bG
		eW = kB
		goto ab
	}
	K = g
	L = fi
	goto b
bB:
	if cM != 0 {
		goto bC
	}
bD:
	m.G0 = u - -64
	goto ah
F:
	goto bB
bC:
	kI = *(*int64)(unsafe.Add(a, uint64(u)+16))
	*(*int64)(unsafe.Add(a, uint64(fk))) = kI
	goto bD
ai:
	o = cM
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(o+856) >= m.MaxMem || !guarded && uint64(o+856)|(m.MemSize.Load()-uint64(o+856+8)) >= 1<<48 {
		panic(oob{})
	}
	fn = *(*int64)(unsafe.Add(a, uint64(o+856)))
	if fn == 0 {
		goto K
	}
	if fn == o+848 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn4410(m, o+648)
	a = m.M
	b = m.StepsLeft
K:
	if guarded && uint64(o - -64) >= m.MaxMem || !guarded && uint64(o - -64)|(m.MemSize.Load()-uint64(o - -64 + 4)) >= 1<<48 {
		panic(oob{})
	}
	ot = *(*int32)(unsafe.Add(a, uint64(o - -64)))
	if ot == 0 {
		goto L
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[120]) {
		panic(oob{})
	}
	ou = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if ou != 0 {
		goto L
	}
	ov = 1
	*(*uint8)(unsafe.Add(a, _consts[121])) = uint8(ov)
	fo = 0
	m.StepsLeft = b - 1
	Fn427(m, 508472, 674, fo, fo)
	a = m.M
	b = m.StepsLeft
L:
	if guarded && uint64(o+56) >= m.MaxMem || !guarded && uint64(o+56)|(m.MemSize.Load()-uint64(o+56+8)) >= 1<<48 {
		panic(oob{})
	}
	bV = *(*int64)(unsafe.Add(a, uint64(o+56)))
	if guarded && uint64(bV+80) >= m.MaxMem || !guarded && uint64(bV+80)|(m.MemSize.Load()-uint64(bV+80+8)) >= 1<<48 {
		panic(oob{})
	}
	kJ = *(*int64)(unsafe.Add(a, uint64(bV+80)))
	if kJ != 0 {
		goto bF
	}
bG:
	if guarded && uint64(o+16) >= m.MaxMem || !guarded && uint64(o+16)|(m.MemSize.Load()-uint64(o+16+8)) >= 1<<48 {
		panic(oob{})
	}
	kL = *(*int64)(unsafe.Add(a, uint64(o+16)))
	fp = 48
	aJ = kL + fp
	kM = int64(*(*uint32)(unsafe.Add(a, uint64(o+fp))))
	bW = 0
	fq = m.G0
	O = fq + -64
	m.G0 = O
	m.StepsLeft = b - 1
	Fn1532(m, aJ)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(O) >= m.MaxMem || !guarded && uint64(O)|(m.MemSize.Load()-uint64(O+64)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(O)+56)) = bW
	*(*int64)(unsafe.Add(a, uint64(O)+48)) = bW
	*(*int64)(unsafe.Add(a, uint64(O)+40)) = bW
	*(*int64)(unsafe.Add(a, uint64(O)+32)) = 3
	*(*int64)(unsafe.Add(a, uint64(O)+24)) = bW
	*(*int64)(unsafe.Add(a, uint64(O)+16)) = kM & 255
	*(*int64)(unsafe.Add(a, uint64(O)+8)) = aJ
	m.StepsLeft = b - 1
	kN = Fn16449(m, fq+-56, bW)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(aJ) >= m.MaxMem || !guarded && uint64(aJ)|(m.MemSize.Load()-uint64(aJ+2)) >= 1<<48 {
		panic(oob{})
	}
	ow = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(aJ)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[9]) {
		panic(oob{})
	}
	ox = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[10]))))
	if ox != 0 {
		goto bH
	}
bI:
	m.G0 = O - -64
	kO = *(*int64)(unsafe.Add(a, uint64(o+128)))
	m.StepsLeft = b - 1
	Fn16290(m, kO)
	a = m.M
	b = m.StepsLeft
	dY = o + 192
	m.StepsLeft = b - 1
	Fn10035(m, dY)
	a = m.M
	b = m.StepsLeft
	if dY != 0 {
		goto bJ
	}
bK:
	fr = n + 168
	aK = 0
	fs = m.G0
	s = fs + -64
	m.G0 = s
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(s)+8)) = bS
	if !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+64)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(s)+56)) = aK
	*(*int64)(unsafe.Add(a, uint64(s)+48)) = aK
	*(*int64)(unsafe.Add(a, uint64(s)+40)) = aK
	*(*int64)(unsafe.Add(a, uint64(s)+32)) = 3
	*(*int64)(unsafe.Add(a, uint64(s)+24)) = aK
	kP = *(*int64)(unsafe.Add(a, uint64(fr)))
	ft = kP + 1
	*(*int64)(unsafe.Add(a, uint64(s)+16)) = ft
	if ft == aK {
		cN = aK
		goto v
	}
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dZ = Fn16456(m, fs+-56, -1)
	a = m.M
	b = m.StepsLeft
	oy = int32(*(*uint8)(unsafe.Add(a, uint64(s)+32)))
	if oy&3 != 0 {
		goto w
	}
	fu = dZ - 1026
	if 4 < uint64(fu) {
		goto w
	}
	switch base.I32_wrap_i64(fu) - 1 {
	case 0, 1, 2:
		goto w
	case 3:
		goto M
	default:
	}
	*(*int64)(unsafe.Add(a, uint64(s)+32)) = 3
	goto M
bF:
	m.StepsLeft = b - 1
	Fn5018(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2840(m, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	kK = Fn2855(m, bV, 0, -1)
	a = m.M
	b = m.StepsLeft
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn227(m, aJ)
	a = m.M
	b = m.StepsLeft
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn16290(m, dY)
	a = m.M
	b = m.StepsLeft
	goto bK
bL:
	if cN != 0 {
		o = cN
		goto bE
	}
	goto aj
v:
	m.G0 = s - -64
	goto bL
bM:
	if dZ == 0 {
		cN = aK
		goto v
	}
	kQ = *(*int64)(unsafe.Add(a, uint64(s)+16))
	*(*int64)(unsafe.Add(a, uint64(fr))) = kQ
	cN = dZ
	goto v
w:
	goto bM
ak:
	if guarded && uint64(R) >= m.MaxMem || !guarded && uint64(R)|(m.MemSize.Load()-uint64(R+4)) >= 1<<48 {
		panic(oob{})
	}
	oz = *(*int32)(unsafe.Add(a, uint64(R)))
	jq = 5
	if oz&jq != jq {
		goto bN
	}
bO:
	bX = *(*int64)(unsafe.Add(a, uint64(ah)))
	if guarded && uint64(bX+8) >= m.MaxMem || !guarded && uint64(bX+8)|(m.MemSize.Load()-uint64(bX+8+8)) >= 1<<48 {
		panic(oob{})
	}
	kU = *(*int64)(unsafe.Add(a, uint64(bX+8)))
	if kU != 0 {
		goto al
	}
	m.StepsLeft = b - 1
	oA = Fn16304(m, bX+192, 2, 0)
	a = m.M
	b = m.StepsLeft
	K = n
	L = eW
	goto b
bN:
	kS = m.G0
	fv = kS - 32
	m.G0 = fv
	if guarded && uint64(at - -64) >= m.MaxMem || !guarded && uint64(at - -64)|(m.MemSize.Load()-uint64(at - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	kT = *(*int64)(unsafe.Add(a, uint64(at - -64)))
	m.StepsLeft = b - 1
	Fn8204(m, kT, 0)
	a = m.M
	b = m.StepsLeft
	m.G0 = fv + 32
	goto bO
am:
	m.StepsLeft = b - 1
	Fn3483(m, d)
	a = m.M
	b = m.StepsLeft
	K = n
	L = bP
	goto b
an:
	kZ = *(*int64)(unsafe.Add(a, uint64(d+40)))
	m.StepsLeft = b - 1
	Fn3483(m, kZ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3483(m, d)
	a = m.M
	b = m.StepsLeft
	K = n
	L = bP
	goto b
at:
	oD = 0
	if guarded && uint64(i+(b1+a2)) >= m.MaxMem || !guarded && uint64(i+(b1+a2))|(m.MemSize.Load()-uint64(i+(b1+a2)+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(i+(b1+a2)))) = uint8(oD)
	goto q
aq:
	if guarded && uint64(i+t) >= m.MaxMem || !guarded && uint64(i+t)|(m.MemSize.Load()-uint64(i+t+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(i+t))) = int64(uint64((d3-1)&(d3^-1))>>7) & b0
	goto q
ar:
	if guarded && uint64(i+t) >= m.MaxMem || !guarded && uint64(i+t)|(m.MemSize.Load()-uint64(i+t+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(i+t))) = b0 & 72057594037927935
	goto q
au:
	fE = 0
	m.StepsLeft = b - 1
	Fn427(m, 1029524, 71, fE, fE)
	a = m.M
	b = m.StepsLeft
	k1 = *(*int64)(unsafe.Add(a, uint64(cP)))
	cQ = k1
	goto av
aw:
	k2 = *(*int64)(unsafe.Add(a, uint64(p)))
	m.StepsLeft = b - 1
	oE = Fn16426(m, k2+d6, cQ-d6, 508800, fC)
	a = m.M
	b = m.StepsLeft
	k3 = *(*int64)(unsafe.Add(a, uint64(cR)))
	fF = k3 + base.I64_extend_i32_s(oE)
	fG = *(*int64)(unsafe.Add(a, uint64(p+8)))
	if uint64(fF) < uint64(fG) {
		fI = fF
		goto ay
	}
	fH = fG
	goto ax
aA:
	fK = 0
	k4 = m.G0
	fL = 16
	a4 = k4 - fL
	m.G0 = a4
	if guarded && uint64(a4) >= m.MaxMem || !guarded && uint64(a4)|(m.MemSize.Load()-uint64(a4+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a4)+8)) = fK
	m.StepsLeft = b - 1
	oH = Fn16426(m, i, 2147483647, 508805, fK)
	a = m.M
	b = m.StepsLeft
	m.G0 = a4 + fL
	goto aB
aC:
	k6 = *(*int64)(unsafe.Add(a, uint64(aL)))
	base.MemoryFill64(m, k6, int32(0), fM)
	goto aD
s:
	m.StepsLeft = b - 1
	Fn3483(m, ej)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3483(m, ek)
	a = m.M
	b = m.StepsLeft
	dR = 0
	goto bm
m:
	m.StepsLeft = b - 1
	Fn3483(m, db)
	a = m.M
	b = m.StepsLeft
	mo = *(*int64)(unsafe.Add(a, uint64(c)+192))
	m.StepsLeft = b - 1
	Fn3483(m, mo)
	a = m.M
	b = m.StepsLeft
	mp = *(*int64)(unsafe.Add(a, uint64(c)+184))
	m.StepsLeft = b - 1
	Fn3483(m, mp)
	a = m.M
	b = m.StepsLeft
	mq = *(*int64)(unsafe.Add(a, uint64(c)+176))
	m.StepsLeft = b - 1
	Fn3483(m, mq)
	a = m.M
	b = m.StepsLeft
	g6 = 0
	ej = g6
	ek = g6
	goto s
x:
	m.StepsLeft = b - 1
	Fn3483(m, q)
	a = m.M
	b = m.StepsLeft
	mn = *(*int64)(unsafe.Add(a, uint64(c)+200))
	db = mn
	goto m
aE:
	la = *(*int64)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	q = Fn3508(m, la, 3520, 512)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		db = b4
		goto m
	}
	d7 = 0
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+232)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+224)) = d7
	fN = c + 224
	cV = *(*int64)(unsafe.Add(a, uint64(d)))
	if guarded && uint64(cV - -64) >= m.MaxMem || !guarded && uint64(cV - -64)|(m.MemSize.Load()-uint64(cV - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	aM = *(*int64)(unsafe.Add(a, uint64(cV - -64)))
	if guarded && uint64(aM+8) >= m.MaxMem || !guarded && uint64(aM+8)|(m.MemSize.Load()-uint64(aM+8+8)) >= 1<<48 {
		panic(oob{})
	}
	lb = *(*int64)(unsafe.Add(a, uint64(aM+8)))
	if uint64(lb) <= uint64(d7) {
		goto bP
	}
	if !guarded && uint64(aM+56)|(m.MemSize.Load()-uint64(aM+56+8)) >= 1<<48 {
		panic(oob{})
	}
	lc = *(*int64)(unsafe.Add(a, uint64(aM+56)))
	d8 = 0
	m.StepsLeft = b - 1
	S = Fn2736(m, lc, d8, d8, d8)
	a = m.M
	b = m.StepsLeft
	if 18446744073709547520 < uint64(S) {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint64(fN))) = S
	ld = *(*int64)(unsafe.Add(a, _consts[93]))
	if guarded && uint64(S) >= m.MaxMem || !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+8)) >= 1<<48 {
		panic(oob{})
	}
	le = *(*int64)(unsafe.Add(a, uint64(S)))
	if le&64 != 0 {
		goto bQ
	}
	fO = d7
bR:
	d9 = (S-ld)<<6 + (int64(4096)<<(uint(fO)%64)-1)&0
bS:
	if d9 == 0 {
		goto O
	}
	base.MemoryCopy64(m, q, d9, int64(512))
	v = *(*int64)(unsafe.Add(a, uint64(c)+224))
	jt = 1
	if guarded && uint64(v+52) >= m.MaxMem || !guarded && uint64(v+52)|(m.MemSize.Load()-uint64(v+52+4)) >= 1<<48 {
		panic(oob{})
	}
	oK = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(v+52))), base.Ui32(jt)))
	if oK != jt {
		goto O
	}
	ea = 0
	lg = m.G0
	T = lg - 16
	m.G0 = T
	if guarded && uint64(T) >= m.MaxMem || !guarded && uint64(T)|(m.MemSize.Load()-uint64(T+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(T)+8)) = ea
	*(*int64)(unsafe.Add(a, uint64(T))) = ea
	m.StepsLeft = b - 1
	Fn2825(m, v, T+8, T)
	a = m.M
	b = m.StepsLeft
	fQ = *(*int64)(unsafe.Add(a, uint64(T)+8))
	if fQ != ea {
		goto bT
	}
bU:
	oL = *(*int32)(unsafe.Add(a, _consts[107]))
	if 0 < oL {
		goto bV
	}
bW:
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+8)) >= 1<<48 {
		panic(oob{})
	}
	li = *(*int64)(unsafe.Add(a, uint64(v)))
	if li&64 != 0 {
		goto bX
	}
	ju = 0
bY:
	m.StepsLeft = b - 1
	Fn3404(m, v, ju)
	a = m.M
	b = m.StepsLeft
	m.G0 = T + 16
O:
	if guarded && uint64(q+510) >= m.MaxMem || !guarded && uint64(q+510)|(m.MemSize.Load()-uint64(q+510+2)) >= 1<<48 {
		panic(oob{})
	}
	oN = int32(*(*uint16)(unsafe.Add(a, uint64(q+510))))
	if oN != 43605 {
		goto x
	}
	if guarded && uint64(q+450) >= m.MaxMem || !guarded && uint64(q+450)|(m.MemSize.Load()-uint64(q+450+1)) >= 1<<48 {
		panic(oob{})
	}
	oO = int32(*(*uint8)(unsafe.Add(a, uint64(q+450))))
	if oO == 238 {
		goto bZ
	}
b0:
	oQ = int32(*(*uint8)(unsafe.Add(a, uint64(q+466))))
	if oQ == 238 {
		goto b1
	}
b2:
	oS = int32(*(*uint8)(unsafe.Add(a, uint64(q+482))))
	if oS == 238 {
		goto b3
	}
b4:
	oU = int32(*(*uint8)(unsafe.Add(a, uint64(q+498))))
	if oU != 238 {
		goto x
	}
	oV = *(*int32)(unsafe.Add(a, uint64(q+502)))
	if oV != 1 {
		goto x
	}
y:
	m.StepsLeft = b - 1
	Fn3483(m, q)
	a = m.M
	b = m.StepsLeft
	goto aF
N:
	fP = 0
	*(*int64)(unsafe.Add(a, uint64(fN))) = fP
	d9 = fP
	goto bS
bP:
	oJ = 1
	*(*uint8)(unsafe.Add(a, uint64(d+56))) = uint8(oJ)
	goto N
bQ:
	if guarded && uint64(S - -64) >= m.MaxMem || !guarded && uint64(S - -64)|(m.MemSize.Load()-uint64(S - -64 + 1)) >= 1<<48 {
		panic(oob{})
	}
	lf = int64(*(*uint8)(unsafe.Add(a, uint64(S - -64))))
	fO = lf
	goto bR
bT:
	lh = *(*int64)(unsafe.Add(a, uint64(T)))
	m.StepsLeft = b - 1
	Fn1536(m, fQ+80, lh)
	a = m.M
	b = m.StepsLeft
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn3780(m, v)
	a = m.M
	b = m.StepsLeft
	goto bW
bX:
	if guarded && uint64(v - -64) >= m.MaxMem || !guarded && uint64(v - -64)|(m.MemSize.Load()-uint64(v - -64 + 1)) >= 1<<48 {
		panic(oob{})
	}
	oM = int32(*(*uint8)(unsafe.Add(a, uint64(v - -64))))
	ju = oM
	goto bY
bZ:
	oP = *(*int32)(unsafe.Add(a, uint64(q+454)))
	if oP == 1 {
		goto y
	}
	goto b0
b1:
	oR = *(*int32)(unsafe.Add(a, uint64(q+470)))
	if oR == 1 {
		goto y
	}
	goto b2
b3:
	oT = *(*int32)(unsafe.Add(a, uint64(q+486)))
	if oT == 1 {
		goto y
	}
	goto b4
aG:
	cW = *(*int64)(unsafe.Add(a, uint64(c)+200))
	if guarded && uint64(cW+32) >= m.MaxMem || !guarded && uint64(cW+32)|(m.MemSize.Load()-uint64(cW+32+8)) >= 1<<48 {
		panic(oob{})
	}
	lj = *(*int64)(unsafe.Add(a, uint64(cW+32)))
	m.StepsLeft = b - 1
	oW = Fn8585(m, d, lj, c+192, c+176)
	a = m.M
	b = m.StepsLeft
	dQ = oW
	goto aH
aI:
	aZ = 0
	goto l
aJ:
	fS = 0
	ln = m.G0
	fT = 16
	a6 = ln - fT
	m.G0 = a6
	if guarded && uint64(a6) >= m.MaxMem || !guarded && uint64(a6)|(m.MemSize.Load()-uint64(a6+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a6)+8)) = fS
	m.StepsLeft = b - 1
	Fn1592(m, 509298, fS)
	a = m.M
	b = m.StepsLeft
	m.G0 = a6 + fT
	lo = *(*int64)(unsafe.Add(a, uint64(b5)))
	lp = *(*int64)(unsafe.Add(a, uint64(b6)))
	*(*int64)(unsafe.Add(a, uint64(c)+168)) = lp
	*(*int64)(unsafe.Add(a, uint64(c)+160)) = lo
	fU = c + 160
	lq = m.G0
	fV = 16
	a7 = lq - fV
	m.G0 = a7
	if guarded && uint64(a7) >= m.MaxMem || !guarded && uint64(a7)|(m.MemSize.Load()-uint64(a7+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a7)+8)) = fU
	m.StepsLeft = b - 1
	Fn1592(m, 509353, fU)
	a = m.M
	b = m.StepsLeft
	m.G0 = a7 + fV
	e0 = 1
	goto aK
aL:
	fW = 0
	lt = m.G0
	fX = 16
	a8 = lt - fX
	m.G0 = a8
	if guarded && uint64(a8) >= m.MaxMem || !guarded && uint64(a8)|(m.MemSize.Load()-uint64(a8+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a8)+8)) = fW
	m.StepsLeft = b - 1
	Fn1592(m, 509373, fW)
	a = m.M
	b = m.StepsLeft
	m.G0 = a8 + fX
	lu = *(*int64)(unsafe.Add(a, uint64(j+32)))
	lv = *(*int64)(unsafe.Add(a, uint64(k+24)))
	*(*int64)(unsafe.Add(a, uint64(c)+152)) = lv
	*(*int64)(unsafe.Add(a, uint64(c)+144)) = lu
	fY = c + 144
	lw = m.G0
	fZ = 16
	a9 = lw - fZ
	m.G0 = a9
	if guarded && uint64(a9) >= m.MaxMem || !guarded && uint64(a9)|(m.MemSize.Load()-uint64(a9+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a9)+8)) = fY
	m.StepsLeft = b - 1
	Fn1592(m, 509353, fY)
	a = m.M
	b = m.StepsLeft
	m.G0 = a9 + fZ
	e1 = e0 + 1
	goto aM
aN:
	f1 = 0
	lz = m.G0
	f2 = 16
	ba = lz - f2
	m.G0 = ba
	if guarded && uint64(ba) >= m.MaxMem || !guarded && uint64(ba)|(m.MemSize.Load()-uint64(ba+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ba)+8)) = f1
	m.StepsLeft = b - 1
	Fn1592(m, 509431, f1)
	a = m.M
	b = m.StepsLeft
	m.G0 = ba + f2
	lA = *(*int64)(unsafe.Add(a, uint64(cX)))
	lB = *(*int64)(unsafe.Add(a, uint64(cY)))
	*(*int64)(unsafe.Add(a, uint64(c)+136)) = lB
	*(*int64)(unsafe.Add(a, uint64(c)+128)) = lA
	f3 = c + 128
	lC = m.G0
	f4 = 16
	bb = lC - f4
	m.G0 = bb
	if guarded && uint64(bb) >= m.MaxMem || !guarded && uint64(bb)|(m.MemSize.Load()-uint64(bb+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bb)+8)) = f3
	m.StepsLeft = b - 1
	Fn1592(m, 509353, f3)
	a = m.M
	b = m.StepsLeft
	m.G0 = bb + f4
	e2 = e1 + 1
	goto aO
aP:
	f6 = 0
	lF = m.G0
	f7 = 16
	bc = lF - f7
	m.G0 = bc
	if guarded && uint64(bc) >= m.MaxMem || !guarded && uint64(bc)|(m.MemSize.Load()-uint64(bc+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bc)+8)) = f6
	m.StepsLeft = b - 1
	Fn1592(m, 509469, f6)
	a = m.M
	b = m.StepsLeft
	m.G0 = bc + f7
	lG = *(*int64)(unsafe.Add(a, uint64(cZ)))
	lH = *(*int64)(unsafe.Add(a, uint64(c0)))
	*(*int64)(unsafe.Add(a, uint64(c)+120)) = lH
	*(*int64)(unsafe.Add(a, uint64(c)+112)) = lG
	f8 = c + 112
	lI = m.G0
	f9 = 16
	bd = lI - f9
	m.G0 = bd
	if guarded && uint64(bd) >= m.MaxMem || !guarded && uint64(bd)|(m.MemSize.Load()-uint64(bd+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bd)+8)) = f8
	m.StepsLeft = b - 1
	Fn1592(m, 509353, f8)
	a = m.M
	b = m.StepsLeft
	m.G0 = bd + f9
	e3 = e2 + 1
	goto aQ
aT:
	gc = 0
	lN = m.G0
	gd = 16
	bf = lN - gd
	m.G0 = bf
	if guarded && uint64(bf) >= m.MaxMem || !guarded && uint64(bf)|(m.MemSize.Load()-uint64(bf+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bf)+8)) = gc
	m.StepsLeft = b - 1
	Fn1592(m, 509506, gc)
	a = m.M
	b = m.StepsLeft
	m.G0 = bf + gd
	e4 = e3 + 1
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint64(c)+100)) = jy
	*(*int32)(unsafe.Add(a, uint64(c)+96)) = jx
	ge = c + 96
	lO = m.G0
	gf = 16
	bh = lO - gf
	m.G0 = bh
	if guarded && uint64(bh) >= m.MaxMem || !guarded && uint64(bh)|(m.MemSize.Load()-uint64(bh+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bh)+8)) = ge
	m.StepsLeft = b - 1
	Fn1592(m, 509537, ge)
	a = m.M
	b = m.StepsLeft
	m.G0 = bh + gf
	e5 = e4 + 1
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint64(c)+84)) = jA
	*(*int32)(unsafe.Add(a, uint64(c)+80)) = jz
	gg = c + 80
	lP = m.G0
	gh = 16
	bj = lP - gh
	m.G0 = bj
	if guarded && uint64(bj) >= m.MaxMem || !guarded && uint64(bj)|(m.MemSize.Load()-uint64(bj+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bj)+8)) = gg
	m.StepsLeft = b - 1
	Fn1592(m, 509592, gg)
	a = m.M
	b = m.StepsLeft
	m.G0 = bj + gh
	jB = e5 + 1
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint64(c)+68)) = jD
	*(*int32)(unsafe.Add(a, uint64(c)+64)) = jC
	gi = c - -64
	lQ = m.G0
	gj = 16
	bl = lQ - gj
	m.G0 = bl
	if guarded && uint64(bl) >= m.MaxMem || !guarded && uint64(bl)|(m.MemSize.Load()-uint64(bl+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bl)+8)) = gi
	m.StepsLeft = b - 1
	Fn1592(m, 509655, gi)
	a = m.M
	b = m.StepsLeft
	m.G0 = bl + gj
	jE = 1
	goto a0
a1:
	lS = *(*int64)(unsafe.Add(a, uint64(k+24)))
	if lS != a5 {
		goto a2
	}
	if jE != 0 {
		goto H
	}
	goto r
a3:
	gw = *(*int64)(unsafe.Add(a, uint64(c)+184))
	m.StepsLeft = b - 1
	Fn3483(m, k)
	a = m.M
	b = m.StepsLeft
	l3 = *(*int64)(unsafe.Add(a, uint64(c)+176))
	m.StepsLeft = b - 1
	Fn3483(m, l3)
	a = m.M
	b = m.StepsLeft
	if aZ != 0 {
		bs = j
		aN = gw
		goto a5
	}
	gx = j
	gy = gw
	gz = 509202
	goto a4
a9:
	ay = base.I64_extend_i32_s(cI) << 7
	gL = d + 40
	c4 = *(*int64)(unsafe.Add(a, uint64(gL)))
	if guarded && uint64(ay+c4) >= m.MaxMem || !guarded && uint64(ay+c4)|(m.MemSize.Load()-uint64(ay+c4+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ay+c4))) = gC * gE
	c5 = *(*int64)(unsafe.Add(a, uint64(gL)))
	ce = 8
	if guarded && uint64(c5+ay+ce) >= m.MaxMem || !guarded && uint64(c5+ay+ce)|(m.MemSize.Load()-uint64(c5+ay+ce+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c5+ay+ce))) = (l9 - gE + 1) * gC
	*(*int32)(unsafe.Add(a, uint64(c)+24)) = cI
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = d + 8
	gM = 16
	gN = c + gM
	md = m.G0
	bt = md - gM
	m.G0 = bt
	if guarded && uint64(bt) >= m.MaxMem || !guarded && uint64(bt)|(m.MemSize.Load()-uint64(bt+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bt)+8)) = gN
	cf = aw + ce
	if guarded && uint64(cf) >= m.MaxMem || !guarded && uint64(cf)|(m.MemSize.Load()-uint64(cf+8)) >= 1<<48 {
		panic(oob{})
	}
	gO = *(*int64)(unsafe.Add(a, uint64(cf)))
	if gO == 0 {
		goto b5
	}
	c6 = gO
b6:
	c7 = aw + 16
	if !guarded && uint64(c7)|(m.MemSize.Load()-uint64(c7+8)) >= 1<<48 {
		panic(oob{})
	}
	ed = *(*int64)(unsafe.Add(a, uint64(c7)))
	if uint64(ed) < uint64(c6) {
		goto b7
	}
	gS = c6
b8:
	gT = gS + 1
b9:
	gU = 16
	*(*int64)(unsafe.Add(a, uint64(aw+gU))) = gT
	m.G0 = bt + gU
	goto ba
b5:
	gP = 0
	m.StepsLeft = b - 1
	Fn427(m, 1029524, 71, gP, gP)
	a = m.M
	b = m.StepsLeft
	me = *(*int64)(unsafe.Add(a, uint64(cf)))
	c6 = me
	goto b6
b7:
	if guarded && uint64(aw) >= m.MaxMem || !guarded && uint64(aw)|(m.MemSize.Load()-uint64(aw+8)) >= 1<<48 {
		panic(oob{})
	}
	mf = *(*int64)(unsafe.Add(a, uint64(aw)))
	m.StepsLeft = b - 1
	o8 = Fn16426(m, mf+ed, c6-ed, 509897, gN)
	a = m.M
	b = m.StepsLeft
	mg = *(*int64)(unsafe.Add(a, uint64(c7)))
	gQ = mg + base.I64_extend_i32_s(o8)
	gR = *(*int64)(unsafe.Add(a, uint64(aw+8)))
	if uint64(gQ) < uint64(gR) {
		gT = gQ
		goto b9
	}
	gS = gR
	goto b8
bd:
	ef = base.I64_extend_i32_u(cI)
	goto be
bg:
	if guarded && uint64(base.I64_extend_i32_u(bQ)+1026192) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(bQ)+1026192)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(bQ)+1026192+1)) >= 1<<48 {
		panic(oob{})
	}
	pe = int32(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(bQ)+1026192))))
	if pe&151 != 0 {
		goto ca
	}
	jJ = 33
cb:
	jK = jJ
	goto bh
ca:
	jJ = bQ
	goto cb
bi:
	g3 = 0
	m.StepsLeft = b - 1
	Fn427(m, 1029524, 186, g3, g3)
	a = m.M
	b = m.StepsLeft
	mk = *(*int64)(unsafe.Add(a, uint64(cm)))
	eh = mk
	goto bj
bk:
	if ei != 0 {
		goto cc
	}
cd:
	mm = *(*int64)(unsafe.Add(a, uint64(aO+16)))
	g5 = mm + g1
	goto bl
cc:
	if guarded && uint64(aO) >= m.MaxMem || !guarded && uint64(aO)|(m.MemSize.Load()-uint64(aO+8)) >= 1<<48 {
		panic(oob{})
	}
	ml = *(*int64)(unsafe.Add(a, uint64(aO)))
	base.MemoryCopy64(m, ml+g4, g0, ei)
	goto cd
ce:
	if I < 0 {
		goto cf
	}
	kx = dR >> 31 & dR
cg:
	qx = int32(*(*uint8)(unsafe.Add(a, uint64(d+56))))
	if qx != 0 {
		goto ch
	}
	fh = kx
ci:
	if fh == 0 {
		goto ag
	}
	iP = 508812
	m.StepsLeft = b - 1
	iQ = Fn16396(m, iP)
	a = m.M
	b = m.StepsLeft
	iR = p + 8
	iS = *(*int64)(unsafe.Add(a, uint64(iR)))
	if iS == 0 {
		goto cj
	}
	eS = iS
ck:
	iU = p + 16
	iV = *(*int64)(unsafe.Add(a, uint64(iU)))
	eT = iQ + 1
	if uint64(iV+eT) <= uint64(eS) {
		goto cl
	}
	iW = eS + 1
cm:
	*(*int64)(unsafe.Add(a, uint64(iU))) = iW
	aX = *(*int64)(unsafe.Add(a, uint64(d0)))
	if aX == 0 {
		goto cn
	}
	aE = *(*int64)(unsafe.Add(a, uint64(p)))
	bE = *(*int64)(unsafe.Add(a, uint64(bZ)))
	if uint64(aX) < uint64(bE) {
		goto P
	}
	if (aX-bE)&4294967295 == 0 {
		goto P
	}
	qy = 0
	if guarded && uint64(bE+aE) >= m.MaxMem || !guarded && uint64(bE+aE)|(m.MemSize.Load()-uint64(bE+aE+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bE+aE))) = uint8(qy)
co:
	n1 = *(*int64)(unsafe.Add(a, uint64(p)))
	iY = n1
cp:
	*(*int64)(unsafe.Add(a, uint64(n)+144)) = iY
	iZ = n + 144
	n2 = m.G0
	i0 = 16
	bF = n2 - i0
	m.G0 = bF
	if guarded && uint64(bF) >= m.MaxMem || !guarded && uint64(bF)|(m.MemSize.Load()-uint64(bF+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bF)+8)) = iZ
	m.StepsLeft = b - 1
	Fn1592(m, 508807, iZ)
	a = m.M
	b = m.StepsLeft
	m.G0 = bF + i0
	n3 = *(*int64)(unsafe.Add(a, uint64(p)))
	m.StepsLeft = b - 1
	Fn3483(m, n3)
	a = m.M
	b = m.StepsLeft
	n4 = *(*int64)(unsafe.Add(a, uint64(aL)))
	m.StepsLeft = b - 1
	Fn3483(m, n4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3483(m, d)
	a = m.M
	b = m.StepsLeft
	r = at
	ky = dP
	H = base.I64_extend_i32_s(fh)
	g = n
	aF = ah
	aY = N
	aq = au
	i1 = bS
	i2 = R
	i3 = aI
	bG = dX
	goto bs
bn:
	mr = int64(*(*int32)(unsafe.Add(a, uint64(bY))))
	g7 = mr << 7
	if g7 != 0 {
		goto cq
	}
cr:
	mt = m.G0
	h = mt - 96
	m.G0 = h
	el = 0
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+88)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h)+80)) = el
	dc = *(*int64)(unsafe.Add(a, uint64(d)))
	cn = 80
	if guarded && uint64(dc+cn) >= m.MaxMem || !guarded && uint64(dc+cn)|(m.MemSize.Load()-uint64(dc+cn+8)) >= 1<<48 {
		panic(oob{})
	}
	dd = *(*int64)(unsafe.Add(a, uint64(dc+cn)))
	if guarded && uint64(dd+168) >= m.MaxMem || !guarded && uint64(dd+168)|(m.MemSize.Load()-uint64(dd+168+4)) >= 1<<48 {
		panic(oob{})
	}
	ph = *(*int32)(unsafe.Add(a, uint64(dd+168)))
	g8 = h + cn
	de = *(*int64)(unsafe.Add(a, uint64(d)))
	if guarded && uint64(de - -64) >= m.MaxMem || !guarded && uint64(de - -64)|(m.MemSize.Load()-uint64(de - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	aP = *(*int64)(unsafe.Add(a, uint64(de - -64)))
	if guarded && uint64(aP+8) >= m.MaxMem || !guarded && uint64(aP+8)|(m.MemSize.Load()-uint64(aP+8+8)) >= 1<<48 {
		panic(oob{})
	}
	mu = *(*int64)(unsafe.Add(a, uint64(aP+8)))
	if uint64(mu) <= uint64(el) {
		goto cs
	}
	if !guarded && uint64(aP+56)|(m.MemSize.Load()-uint64(aP+56+8)) >= 1<<48 {
		panic(oob{})
	}
	mv = *(*int64)(unsafe.Add(a, uint64(aP+56)))
	em = 0
	m.StepsLeft = b - 1
	U = Fn2736(m, mv, em, em, em)
	a = m.M
	b = m.StepsLeft
	if 18446744073709547520 < uint64(U) {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint64(g8))) = U
	mw = *(*int64)(unsafe.Add(a, _consts[93]))
	if guarded && uint64(U) >= m.MaxMem || !guarded && uint64(U)|(m.MemSize.Load()-uint64(U+8)) >= 1<<48 {
		panic(oob{})
	}
	mx = *(*int64)(unsafe.Add(a, uint64(U)))
	if mx&64 != 0 {
		goto ct
	}
	g9 = el
cu:
	e = (U-mw)<<6 + (int64(4096)<<(uint(g9)%64)-1)&0
cv:
	if e == 0 {
		goto cw
	}
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+1)) >= 1<<48 {
		panic(oob{})
	}
	pj = int32(*(*uint8)(unsafe.Add(a, uint64(e))))
	if pj != 201 {
		goto a
	}
	if !guarded && uint64(e+1)|(m.MemSize.Load()-uint64(e+1+1)) >= 1<<48 {
		panic(oob{})
	}
	pk = int32(*(*uint8)(unsafe.Add(a, uint64(e+1))))
	if pk != 194 {
		goto a
	}
	if !guarded && uint64(e+2)|(m.MemSize.Load()-uint64(e+2+1)) >= 1<<48 {
		panic(oob{})
	}
	pl = int32(*(*uint8)(unsafe.Add(a, uint64(e+2))))
	if pl != 212 {
		goto a
	}
	if !guarded && uint64(e+3)|(m.MemSize.Load()-uint64(e+3+1)) >= 1<<48 {
		panic(oob{})
	}
	pm = int32(*(*uint8)(unsafe.Add(a, uint64(e+3))))
	if pm != 193 {
		goto a
	}
	if !guarded && uint64(e+450)|(m.MemSize.Load()-uint64(e+450+1)) >= 1<<48 {
		panic(oob{})
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint64(e+450))))
	jM = e6 - 130
	if int32(1)<<(uint(jM)%32)&4107 != 0 {
		goto cx
	}
	jN = 0
cy:
	if jN != 0 {
		goto a
	}
	switch e6 - 5 {
	case 0, 10:
		goto a
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto cz
	default:
	}
	if e6 == 253 {
		goto a
	}
cz:
	if !guarded && uint64(e+466)|(m.MemSize.Load()-uint64(e+466+1)) >= 1<<48 {
		panic(oob{})
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint64(e+466))))
	jO = e7 - 130
	if int32(1)<<(uint(jO)%32)&4107 != 0 {
		goto cA
	}
	jP = 0
cB:
	if jP != 0 {
		goto a
	}
	switch e7 - 5 {
	case 0, 10:
		goto a
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto cC
	default:
	}
	if e7 == 253 {
		goto a
	}
cC:
	if !guarded && uint64(e+482)|(m.MemSize.Load()-uint64(e+482+1)) >= 1<<48 {
		panic(oob{})
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint64(e+482))))
	jQ = e8 - 130
	if int32(1)<<(uint(jQ)%32)&4107 != 0 {
		goto cD
	}
	jR = 0
cE:
	if jR != 0 {
		goto a
	}
	switch e8 - 5 {
	case 0, 10:
		goto a
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto cF
	default:
	}
	if e8 == 253 {
		goto a
	}
cF:
	if !guarded && uint64(e+498)|(m.MemSize.Load()-uint64(e+498+1)) >= 1<<48 {
		panic(oob{})
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint64(e+498))))
	jS = e9 - 130
	if int32(1)<<(uint(jS)%32)&4107 != 0 {
		goto cG
	}
	jT = 0
cH:
	if jT != 0 {
		goto a
	}
	switch e9 - 5 {
	case 0, 10:
		goto a
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto cI
	default:
	}
	if e9 == 253 {
		goto a
	}
cI:
	hb = 0
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+96)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h)+88)) = hb
	hc = h + 88
	df = *(*int64)(unsafe.Add(a, uint64(d)))
	if guarded && uint64(df - -64) >= m.MaxMem || !guarded && uint64(df - -64)|(m.MemSize.Load()-uint64(df - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	aQ = *(*int64)(unsafe.Add(a, uint64(df - -64)))
	if guarded && uint64(aQ+8) >= m.MaxMem || !guarded && uint64(aQ+8)|(m.MemSize.Load()-uint64(aQ+8+8)) >= 1<<48 {
		panic(oob{})
	}
	mz = *(*int64)(unsafe.Add(a, uint64(aQ+8)))
	if uint64(mz) <= 7 {
		goto cJ
	}
	if !guarded && uint64(aQ+56)|(m.MemSize.Load()-uint64(aQ+56+8)) >= 1<<48 {
		panic(oob{})
	}
	mA = *(*int64)(unsafe.Add(a, uint64(aQ+56)))
	en = 0
	m.StepsLeft = b - 1
	V = Fn2736(m, mA, en, en, en)
	a = m.M
	b = m.StepsLeft
	if 18446744073709547520 < uint64(V) {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint64(hc))) = V
	mB = *(*int64)(unsafe.Add(a, _consts[93]))
	if guarded && uint64(V) >= m.MaxMem || !guarded && uint64(V)|(m.MemSize.Load()-uint64(V+8)) >= 1<<48 {
		panic(oob{})
	}
	mC = *(*int64)(unsafe.Add(a, uint64(V)))
	if mC&64 != 0 {
		goto cK
	}
	hd = hb
cL:
	w = (V-mB)<<6 + (int64(4096)<<(uint(hd)%64)-1)&3584
cM:
	if w == 0 {
		goto a
	}
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+1)) >= 1<<48 {
		panic(oob{})
	}
	po = int32(*(*uint8)(unsafe.Add(a, uint64(w))))
	if po != 95 {
		dS = 1
		goto z
	}
	if !guarded && uint64(w+1)|(m.MemSize.Load()-uint64(w+1+1)) >= 1<<48 {
		panic(oob{})
	}
	pp = int32(*(*uint8)(unsafe.Add(a, uint64(w+1))))
	if pp != 76 {
		dS = 1
		goto z
	}
	if !guarded && uint64(w+2)|(m.MemSize.Load()-uint64(w+2+1)) >= 1<<48 {
		panic(oob{})
	}
	pq = int32(*(*uint8)(unsafe.Add(a, uint64(w+2))))
	if pq != 86 {
		dS = 1
		goto z
	}
	if !guarded && uint64(w+3)|(m.MemSize.Load()-uint64(w+3+1)) >= 1<<48 {
		panic(oob{})
	}
	pr = int32(*(*uint8)(unsafe.Add(a, uint64(w+3))))
	dS = base.B2i32(pr != 77)
z:
	x = *(*int64)(unsafe.Add(a, uint64(h)+88))
	jU = 1
	if guarded && uint64(x+52) >= m.MaxMem || !guarded && uint64(x+52)|(m.MemSize.Load()-uint64(x+52+4)) >= 1<<48 {
		panic(oob{})
	}
	ps = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(x+52))), base.Ui32(jU)))
	if ps == jU {
		goto cN
	}
cO:
	if dS != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint64(h)+80))
	jW = 1
	if guarded && uint64(y+52) >= m.MaxMem || !guarded && uint64(y+52)|(m.MemSize.Load()-uint64(y+52+4)) >= 1<<48 {
		panic(oob{})
	}
	pv = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(y+52))), base.Ui32(jW)))
	if pv == jW {
		goto cP
	}
cQ:
	aR = d - -64
	hh = 509025
	m.StepsLeft = b - 1
	hi = Fn16396(m, hh)
	a = m.M
	b = m.StepsLeft
	co = aR + 8
	if guarded && uint64(co) >= m.MaxMem || !guarded && uint64(co)|(m.MemSize.Load()-uint64(co+8)) >= 1<<48 {
		panic(oob{})
	}
	hj = *(*int64)(unsafe.Add(a, uint64(co)))
	if hj == 0 {
		goto cR
	}
	eq = hj
cS:
	dg = aR + 16
	if !guarded && uint64(dg)|(m.MemSize.Load()-uint64(dg+8)) >= 1<<48 {
		panic(oob{})
	}
	hl = *(*int64)(unsafe.Add(a, uint64(dg)))
	er = hi + 1
	if uint64(hl+er) <= uint64(eq) {
		goto cT
	}
	hm = eq + 1
cU:
	*(*int64)(unsafe.Add(a, uint64(dg))) = hm
	I = 0
c:
	m.G0 = h + 96
	if I <= 0 {
		goto ce
	}
	goto bo
cq:
	ms = *(*int64)(unsafe.Add(a, uint64(aL)))
	base.MemoryFill64(m, ms, int32(0), g7)
	goto cr
Q:
	ha = 0
	*(*int64)(unsafe.Add(a, uint64(g8))) = ha
	e = ha
	goto cv
cs:
	pi = 1
	*(*uint8)(unsafe.Add(a, uint64(d+56))) = uint8(pi)
	goto Q
ct:
	if guarded && uint64(U - -64) >= m.MaxMem || !guarded && uint64(U - -64)|(m.MemSize.Load()-uint64(U - -64 + 1)) >= 1<<48 {
		panic(oob{})
	}
	my = int64(*(*uint8)(unsafe.Add(a, uint64(U - -64))))
	g9 = my
	goto cu
cw:
	I = -1
	goto c
a:
	if !guarded && uint64(e+510)|(m.MemSize.Load()-uint64(e+510+1)) >= 1<<48 {
		panic(oob{})
	}
	py = int32(*(*uint8)(unsafe.Add(a, uint64(e+510))))
	if py == 85 {
		goto cV
	}
cW:
	jY = 0
	z = *(*int64)(unsafe.Add(a, uint64(h)+80))
	jZ = 1
	if guarded && uint64(z+52) >= m.MaxMem || !guarded && uint64(z+52)|(m.MemSize.Load()-uint64(z+52+4)) >= 1<<48 {
		panic(oob{})
	}
	pA = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(z+52))), base.Ui32(jZ)))
	if pA != jZ {
		I = jY
		goto c
	}
	es = 0
	mN = m.G0
	Y = mN - 16
	m.G0 = Y
	if guarded && uint64(Y) >= m.MaxMem || !guarded && uint64(Y)|(m.MemSize.Load()-uint64(Y+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(Y)+8)) = es
	*(*int64)(unsafe.Add(a, uint64(Y))) = es
	m.StepsLeft = b - 1
	Fn2825(m, z, Y+8, Y)
	a = m.M
	b = m.StepsLeft
	hn = *(*int64)(unsafe.Add(a, uint64(Y)+8))
	if hn != es {
		goto cX
	}
cY:
	pB = *(*int32)(unsafe.Add(a, _consts[107]))
	if 0 < pB {
		goto cZ
	}
c0:
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+8)) >= 1<<48 {
		panic(oob{})
	}
	mP = *(*int64)(unsafe.Add(a, uint64(z)))
	if mP&64 != 0 {
		goto c1
	}
	j0 = 0
c2:
	m.StepsLeft = b - 1
	Fn3404(m, z, j0)
	a = m.M
	b = m.StepsLeft
	m.G0 = Y + 16
	I = jY
	goto c
cx:
	jN = base.B2i32(uint32(jM) <= 12)
	goto cy
cA:
	jP = base.B2i32(uint32(jO) <= 12)
	goto cB
cD:
	jR = base.B2i32(uint32(jQ) <= 12)
	goto cE
cG:
	jT = base.B2i32(uint32(jS) <= 12)
	goto cH
R:
	he = 0
	*(*int64)(unsafe.Add(a, uint64(hc))) = he
	w = he
	goto cM
cJ:
	pn = 1
	*(*uint8)(unsafe.Add(a, uint64(d+56))) = uint8(pn)
	goto R
cK:
	if guarded && uint64(V - -64) >= m.MaxMem || !guarded && uint64(V - -64)|(m.MemSize.Load()-uint64(V - -64 + 1)) >= 1<<48 {
		panic(oob{})
	}
	mD = int64(*(*uint8)(unsafe.Add(a, uint64(V - -64))))
	hd = mD
	goto cL
cN:
	eo = 0
	mE = m.G0
	W = mE - 16
	m.G0 = W
	if guarded && uint64(W) >= m.MaxMem || !guarded && uint64(W)|(m.MemSize.Load()-uint64(W+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(W)+8)) = eo
	*(*int64)(unsafe.Add(a, uint64(W))) = eo
	m.StepsLeft = b - 1
	Fn2825(m, x, W+8, W)
	a = m.M
	b = m.StepsLeft
	hf = *(*int64)(unsafe.Add(a, uint64(W)+8))
	if hf != eo {
		goto c3
	}
c4:
	pt = *(*int32)(unsafe.Add(a, _consts[107]))
	if 0 < pt {
		goto c5
	}
c6:
	if guarded && uint64(x) >= m.MaxMem || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+8)) >= 1<<48 {
		panic(oob{})
	}
	mG = *(*int64)(unsafe.Add(a, uint64(x)))
	if mG&64 != 0 {
		goto c7
	}
	jV = 0
c8:
	m.StepsLeft = b - 1
	Fn3404(m, x, jV)
	a = m.M
	b = m.StepsLeft
	m.G0 = W + 16
	goto cO
c3:
	mF = *(*int64)(unsafe.Add(a, uint64(W)))
	m.StepsLeft = b - 1
	Fn1536(m, hf+80, mF)
	a = m.M
	b = m.StepsLeft
	goto c4
c5:
	m.StepsLeft = b - 1
	Fn3780(m, x)
	a = m.M
	b = m.StepsLeft
	goto c6
c7:
	if guarded && uint64(x - -64) >= m.MaxMem || !guarded && uint64(x - -64)|(m.MemSize.Load()-uint64(x - -64 + 1)) >= 1<<48 {
		panic(oob{})
	}
	pu = int32(*(*uint8)(unsafe.Add(a, uint64(x - -64))))
	jV = pu
	goto c8
cP:
	ep = 0
	mH = m.G0
	X = mH - 16
	m.G0 = X
	if guarded && uint64(X) >= m.MaxMem || !guarded && uint64(X)|(m.MemSize.Load()-uint64(X+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(X)+8)) = ep
	*(*int64)(unsafe.Add(a, uint64(X))) = ep
	m.StepsLeft = b - 1
	Fn2825(m, y, X+8, X)
	a = m.M
	b = m.StepsLeft
	hg = *(*int64)(unsafe.Add(a, uint64(X)+8))
	if hg != ep {
		goto c9
	}
da:
	pw = *(*int32)(unsafe.Add(a, _consts[107]))
	if 0 < pw {
		goto db
	}
dc:
	if guarded && uint64(y) >= m.MaxMem || !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+8)) >= 1<<48 {
		panic(oob{})
	}
	mJ = *(*int64)(unsafe.Add(a, uint64(y)))
	if mJ&64 != 0 {
		goto dd
	}
	jX = 0
de:
	m.StepsLeft = b - 1
	Fn3404(m, y, jX)
	a = m.M
	b = m.StepsLeft
	m.G0 = X + 16
	goto cQ
c9:
	mI = *(*int64)(unsafe.Add(a, uint64(X)))
	m.StepsLeft = b - 1
	Fn1536(m, hg+80, mI)
	a = m.M
	b = m.StepsLeft
	goto da
db:
	m.StepsLeft = b - 1
	Fn3780(m, y)
	a = m.M
	b = m.StepsLeft
	goto dc
dd:
	if guarded && uint64(y - -64) >= m.MaxMem || !guarded && uint64(y - -64)|(m.MemSize.Load()-uint64(y - -64 + 1)) >= 1<<48 {
		panic(oob{})
	}
	px = int32(*(*uint8)(unsafe.Add(a, uint64(y - -64))))
	jX = px
	goto de
cR:
	hk = 0
	m.StepsLeft = b - 1
	Fn427(m, 1029524, 186, hk, hk)
	a = m.M
	b = m.StepsLeft
	mK = *(*int64)(unsafe.Add(a, uint64(co)))
	eq = mK
	goto cS
cT:
	if er != 0 {
		goto df
	}
dg:
	mM = *(*int64)(unsafe.Add(a, uint64(aR+16)))
	hm = mM + hi
	goto cU
df:
	if guarded && uint64(aR) >= m.MaxMem || !guarded && uint64(aR)|(m.MemSize.Load()-uint64(aR+8)) >= 1<<48 {
		panic(oob{})
	}
	mL = *(*int64)(unsafe.Add(a, uint64(aR)))
	base.MemoryCopy64(m, mL+hl, hh, er)
	goto dg
dh:
	et = e + 446
	pD = int32(*(*uint8)(unsafe.Add(a, uint64(et))))
	j1 = 128
	if pD|j1 != j1 {
		goto di
	}
	pJ = int32(*(*uint8)(unsafe.Add(a, uint64(e+462))))
	j4 = 128
	if pJ|j4 != j4 {
		goto e
	}
	pK = int32(*(*uint8)(unsafe.Add(a, uint64(e+478))))
	j5 = 128
	if pK|j5 != j5 {
		goto e
	}
	pL = int32(*(*uint8)(unsafe.Add(a, uint64(e+494))))
	j6 = 128
	if pL|j6 != j6 {
		goto e
	}
	pM = int32(*(*uint8)(unsafe.Add(a, uint64(e+450))))
	if pM == 238 {
		goto o
	}
	pN = int32(*(*uint8)(unsafe.Add(a, uint64(e+466))))
	if pN == 238 {
		goto o
	}
	pO = int32(*(*uint8)(unsafe.Add(a, uint64(e+482))))
	if pO == 238 {
		goto o
	}
	pP = int32(*(*uint8)(unsafe.Add(a, uint64(e+498))))
	if pP == 238 {
		goto o
	}
	j7 = *(*int32)(unsafe.Add(a, uint64(e+440)))
	aT = d + 48
	*(*int32)(unsafe.Add(a, uint64(aT))) = 5
	hv = 2
	P = base.I64_extend_i32_u(int32(uint32(ph) >> 9))
	if uint64(P) <= uint64(hv) {
		goto dj
	}
	ex = P
dk:
	ey = d + 8
	f = d - -64
	di = d + 52
	Q = d + 40
	if guarded {
		if uint64(et)+12 >= m.MaxMem {
			panic(oob{})
		}
	}
	ak = 1
	al = et
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(al+12)|(m.MemSize.Load()-uint64(al+12+4)) >= 1<<48 {
		panic(oob{})
	}
	mW = int64(*(*uint32)(unsafe.Add(a, uint64(al+12))))
	bv = mW * P
	if bv == 0 {
		goto S
	}
	if guarded && uint64(al+8) >= m.MaxMem || !guarded && uint64(al+8)|(m.MemSize.Load()-uint64(al+8+4)) >= 1<<48 {
		panic(oob{})
	}
	mX = int64(*(*uint32)(unsafe.Add(a, uint64(al+8))))
	bw = mX * P
	hw = int64(*(*int32)(unsafe.Add(a, uint64(di))))
	aU = al + 4
	if guarded && uint64(aU) >= m.MaxMem || !guarded && uint64(aU)|(m.MemSize.Load()-uint64(aU+1)) >= 1<<48 {
		panic(oob{})
	}
	j8 = int32(*(*uint8)(unsafe.Add(a, uint64(aU))))
	switch j8 - 5 {
	case 0, 10:
		goto dm
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto T
	default:
	}
	if j8 != 133 {
		goto T
	}
dm:
	if ak < hw {
		goto dn
	}
do:
	hG = 509034
	m.StepsLeft = b - 1
	hH = Fn16396(m, hG)
	a = m.M
	b = m.StepsLeft
	cr = f + 8
	if guarded && uint64(cr) >= m.MaxMem || !guarded && uint64(cr)|(m.MemSize.Load()-uint64(cr+8)) >= 1<<48 {
		panic(oob{})
	}
	hI = *(*int64)(unsafe.Add(a, uint64(cr)))
	if hI == 0 {
		goto dp
	}
	eA = hI
dq:
	dn = f + 16
	if !guarded && uint64(dn)|(m.MemSize.Load()-uint64(dn+8)) >= 1<<48 {
		panic(oob{})
	}
	hK = *(*int64)(unsafe.Add(a, uint64(dn)))
	eB = hH + 1
	if uint64(hK+eB) <= uint64(eA) {
		goto dr
	}
	hL = eA + 1
ds:
	*(*int64)(unsafe.Add(a, uint64(dn))) = hL
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+96)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h)+88)) = 0
	do = *(*int64)(unsafe.Add(a, uint64(d)))
	if guarded && uint64(do+80) >= m.MaxMem || !guarded && uint64(do+80)|(m.MemSize.Load()-uint64(do+80+8)) >= 1<<48 {
		panic(oob{})
	}
	dp = *(*int64)(unsafe.Add(a, uint64(do+80)))
	if guarded && uint64(dp+168) >= m.MaxMem || !guarded && uint64(dp+168)|(m.MemSize.Load()-uint64(dp+168+4)) >= 1<<48 {
		panic(oob{})
	}
	pR = *(*int32)(unsafe.Add(a, uint64(dp+168)))
	dq = base.I64_extend_i32_u(int32(uint32(pR) >> 9))
	cs = bw
	hM = bv
	j9 = 1
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pS = *(*int32)(unsafe.Add(a, uint64(aT)))
	pT = *(*int32)(unsafe.Add(a, uint64(di)))
	if pS == pT {
		goto p
	}
	hN = h + 88
	dr = *(*int64)(unsafe.Add(a, uint64(d)))
	if guarded && uint64(dr - -64) >= m.MaxMem || !guarded && uint64(dr - -64)|(m.MemSize.Load()-uint64(dr - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	aV = *(*int64)(unsafe.Add(a, uint64(dr - -64)))
	if guarded && uint64(aV+8) >= m.MaxMem || !guarded && uint64(aV+8)|(m.MemSize.Load()-uint64(aV+8+8)) >= 1<<48 {
		panic(oob{})
	}
	m5 = *(*int64)(unsafe.Add(a, uint64(aV+8)))
	if uint64(m5) <= uint64(cs) {
		goto du
	}
	if !guarded && uint64(aV+56)|(m.MemSize.Load()-uint64(aV+56+8)) >= 1<<48 {
		panic(oob{})
	}
	m6 = *(*int64)(unsafe.Add(a, uint64(aV+56)))
	hO = 0
	m.StepsLeft = b - 1
	aa = Fn2736(m, m6, int64(uint64(cs)>>3), hO, hO)
	a = m.M
	b = m.StepsLeft
	if 18446744073709547520 < uint64(aa) {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint64(hN))) = aa
	m7 = *(*int64)(unsafe.Add(a, _consts[93]))
	if guarded && uint64(aa) >= m.MaxMem || !guarded && uint64(aa)|(m.MemSize.Load()-uint64(aa+8)) >= 1<<48 {
		panic(oob{})
	}
	m8 = *(*int64)(unsafe.Add(a, uint64(aa)))
	if m8&64 != 0 {
		goto dv
	}
	hP = 0
dw:
	ab = (aa-m7)<<6 + (int64(4096)<<(uint(hP)%64)-1)&(cs<<9)
dx:
	if ab == 0 {
		goto p
	}
	if guarded && uint64(ab+510) >= m.MaxMem || !guarded && uint64(ab+510)|(m.MemSize.Load()-uint64(ab+510+1)) >= 1<<48 {
		panic(oob{})
	}
	pV = int32(*(*uint8)(unsafe.Add(a, uint64(ab+510))))
	if pV != 85 {
		goto f
	}
	if !guarded && uint64(ab+511)|(m.MemSize.Load()-uint64(ab+511+1)) >= 1<<48 {
		panic(oob{})
	}
	pW = int32(*(*uint8)(unsafe.Add(a, uint64(ab+511))))
	if pW != 170 {
		goto f
	}
	if guarded {
		if uint64(ab)+458 >= m.MaxMem {
			panic(oob{})
		}
	}
	l = ab
	fa = 0
	a0 = j9
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(l+458)|(m.MemSize.Load()-uint64(l+458+4)) >= 1<<48 {
		panic(oob{})
	}
	hR = int64(*(*uint32)(unsafe.Add(a, uint64(l+458))))
	if hR == 0 {
		aH = a0
		goto g
	}
	ct = l + 450
	if guarded && uint64(ct) >= m.MaxMem || !guarded && uint64(ct)|(m.MemSize.Load()-uint64(ct+1)) >= 1<<48 {
		panic(oob{})
	}
	ka = int32(*(*uint8)(unsafe.Add(a, uint64(ct))))
	switch ka - 5 {
	case 0, 10:
		aH = a0
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto dz
	default:
	}
	if ka == 133 {
		aH = a0
		goto g
	}
dz:
	eC = hR * dq
	na = int64(*(*uint32)(unsafe.Add(a, uint64(l+454))))
	hS = na * dq
	eD = hS + cs
	if 2 <= uint32(fa) {
		goto dA
	}
dB:
	dU = *(*int32)(unsafe.Add(a, uint64(aT)))
	pX = *(*int32)(unsafe.Add(a, uint64(di)))
	if dU < pX {
		goto dC
	}
	fb = dU
dD:
	nf = *(*int64)(unsafe.Add(a, uint64(Q)))
	*(*int32)(unsafe.Add(a, uint64(h)+32)) = j7
	*(*int32)(unsafe.Add(a, uint64(h)+36)) = fb
	cv = base.I64_extend_i32_s(fb) << 7
	cw = nf + cv
	h3 = h + 32
	ng = m.G0
	h4 = 16
	bz = ng - h4
	m.G0 = bz
	if guarded && uint64(bz) >= m.MaxMem || !guarded && uint64(bz)|(m.MemSize.Load()-uint64(bz+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bz)+8)) = h3
	m.StepsLeft = b - 1
	p0 = Fn16426(m, cw+21, 37, 509057, h3)
	a = m.M
	b = m.StepsLeft
	m.G0 = bz + h4
	p1 = 0
	if guarded && uint64(cw+58) >= m.MaxMem || !guarded && uint64(cw+58)|(m.MemSize.Load()-uint64(cw+58+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cw+58))) = uint8(p1)
	dv = *(*int64)(unsafe.Add(a, uint64(Q)))
	p2 = 1
	if guarded && uint64(dv+cv+20) >= m.MaxMem || !guarded && uint64(dv+cv+20)|(m.MemSize.Load()-uint64(dv+cv+20+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dv+cv+20))) = uint8(p2)
	p3 = int32(*(*uint8)(unsafe.Add(a, uint64(ct))))
	if p3 == 253 {
		goto dE
	}
dF:
	p4 = *(*int32)(unsafe.Add(a, uint64(aT)))
	kb = p4 + 1
	*(*int32)(unsafe.Add(a, uint64(aT))) = kb
	p5 = *(*int32)(unsafe.Add(a, uint64(di)))
	if kb == p5 {
		goto f
	}
	aH = 0
g:
	kc = fa + 1
	if kc != 4 {
		l = l + 16
		fa = kc
		a0 = aH
		goto dy
	}
	if guarded && uint64(l+410) >= m.MaxMem || !guarded && uint64(l+410)|(m.MemSize.Load()-uint64(l+410+4)) >= 1<<48 {
		panic(oob{})
	}
	p6 = *(*int32)(unsafe.Add(a, uint64(l+410)))
	if p6 == 0 {
		goto V
	}
	h5 = l + 398
	if guarded && uint64(l+402) >= m.MaxMem || !guarded && uint64(l+402)|(m.MemSize.Load()-uint64(l+402+1)) >= 1<<48 {
		panic(oob{})
	}
	kd = int32(*(*uint8)(unsafe.Add(a, uint64(l+402))))
	switch kd - 5 {
	case 0, 10:
		B = h5
		goto d
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto V
	default:
	}
	if kd == 133 {
		B = h5
		goto d
	}
V:
	p7 = *(*int32)(unsafe.Add(a, uint64(l+426)))
	if p7 == 0 {
		goto W
	}
	h6 = l + 414
	ke = int32(*(*uint8)(unsafe.Add(a, uint64(l+418))))
	switch ke - 5 {
	case 0, 10:
		B = h6
		goto d
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto W
	default:
	}
	if ke == 133 {
		B = h6
		goto d
	}
W:
	p8 = *(*int32)(unsafe.Add(a, uint64(l+442)))
	if p8 == 0 {
		goto X
	}
	h7 = l + 430
	kf = int32(*(*uint8)(unsafe.Add(a, uint64(l+434))))
	switch kf - 5 {
	case 0, 10:
		B = h7
		goto d
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto X
	default:
	}
	if kf == 133 {
		B = h7
		goto d
	}
X:
	p9 = *(*int32)(unsafe.Add(a, uint64(l+458)))
	if p9 == 0 {
		goto f
	}
	h8 = l + 446
	kg = int32(*(*uint8)(unsafe.Add(a, uint64(l+450))))
	switch kg - 5 {
	case 0, 10:
		B = h8
		goto d
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto f
	default:
	}
	if kg != 133 {
		goto f
	}
	B = h8
d:
	if guarded && uint64(B+12) >= m.MaxMem || !guarded && uint64(B+12)|(m.MemSize.Load()-uint64(B+12+4)) >= 1<<48 {
		panic(oob{})
	}
	nh = int64(*(*uint32)(unsafe.Add(a, uint64(B+12))))
	if guarded && uint64(B+8) >= m.MaxMem || !guarded && uint64(B+8)|(m.MemSize.Load()-uint64(B+8+4)) >= 1<<48 {
		panic(oob{})
	}
	ni = int64(*(*uint32)(unsafe.Add(a, uint64(B+8))))
	C = *(*int64)(unsafe.Add(a, uint64(h)+88))
	kh = 1
	if guarded && uint64(C+52) >= m.MaxMem || !guarded && uint64(C+52)|(m.MemSize.Load()-uint64(C+52+4)) >= 1<<48 {
		panic(oob{})
	}
	qa = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(C+52))), base.Ui32(kh)))
	if qa == kh {
		goto dG
	}
dH:
	kj = aH + 1
	if kj <= 100 {
		cs = bw + ni*dq
		hM = nh * dq
		j9 = kj
		goto dt
	}
p:
	eK = 509037
dI:
	m.StepsLeft = b - 1
	is = Fn16396(m, eK)
	a = m.M
	b = m.StepsLeft
	cB = f + 8
	if guarded && uint64(cB) >= m.MaxMem || !guarded && uint64(cB)|(m.MemSize.Load()-uint64(cB+8)) >= 1<<48 {
		panic(oob{})
	}
	it = *(*int64)(unsafe.Add(a, uint64(cB)))
	if it == 0 {
		goto dJ
	}
	eL = it
dK:
	dF = f + 16
	if !guarded && uint64(dF)|(m.MemSize.Load()-uint64(dF+8)) >= 1<<48 {
		panic(oob{})
	}
	iv = *(*int64)(unsafe.Add(a, uint64(dF)))
	eM = is + 1
	if uint64(iv+eM) <= uint64(eL) {
		goto dL
	}
	iw = eL + 1
dM:
	*(*int64)(unsafe.Add(a, uint64(dF))) = iw
S:
	ix = ak + 1
	if ix != 5 {
		ak = ix
		al = al + 16
		goto dl
	}
	iy = 509032
	m.StepsLeft = b - 1
	iz = Fn16396(m, iy)
	a = m.M
	b = m.StepsLeft
	cC = f + 8
	if guarded && uint64(cC) >= m.MaxMem || !guarded && uint64(cC)|(m.MemSize.Load()-uint64(cC+8)) >= 1<<48 {
		panic(oob{})
	}
	iA = *(*int64)(unsafe.Add(a, uint64(cC)))
	if iA == 0 {
		goto dN
	}
	eN = iA
dO:
	dG = f + 16
	if !guarded && uint64(dG)|(m.MemSize.Load()-uint64(dG+8)) >= 1<<48 {
		panic(oob{})
	}
	iC = *(*int64)(unsafe.Add(a, uint64(dG)))
	eO = iz + 1
	if uint64(iC+eO) <= uint64(eN) {
		goto dP
	}
	iD = eN + 1
dQ:
	*(*int64)(unsafe.Add(a, uint64(dG))) = iD
	iE = int64(*(*uint32)(unsafe.Add(a, uint64(e+458))))
	if iE == 0 {
		goto A
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint64(e+450))))
	switch fd - 129 {
	case 0:
		goto dR
	case 1:
		goto dS
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 38, 39:
		goto A
	case 36:
		am = 509072
		goto h
	case 37:
		goto dT
	case 40:
		goto dU
	default:
	}
	if fd == 99 {
		goto dV
	}
	if fd != 191 {
		goto A
	}
	am = 509168
h:
	nE = int64(*(*uint32)(unsafe.Add(a, uint64(e+454))))
	if guarded && uint64(am+8) >= m.MaxMem || !guarded && uint64(am+8)|(m.MemSize.Load()-uint64(am+8+8)) >= 1<<48 {
		panic(oob{})
	}
	nF = *(*int64)(unsafe.Add(a, uint64(am+8)))
	m.StepsLeft = b - 1
	m.T0[nF].(func(*base.Module, int64, int64, int64, int32))(m, d, nE*P, iE*P, 1)
	a = m.M
	b = m.StepsLeft
A:
	iF = int64(*(*uint32)(unsafe.Add(a, uint64(e+474))))
	if iF == 0 {
		goto B
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint64(e+466))))
	switch fe - 129 {
	case 0:
		goto dW
	case 1:
		goto dX
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 38, 39:
		goto B
	case 36:
		an = 509072
		goto i
	case 37:
		goto dY
	case 40:
		goto dZ
	default:
	}
	if fe == 99 {
		goto d0
	}
	if fe != 191 {
		goto B
	}
	an = 509168
i:
	nG = int64(*(*uint32)(unsafe.Add(a, uint64(e+470))))
	if guarded && uint64(an+8) >= m.MaxMem || !guarded && uint64(an+8)|(m.MemSize.Load()-uint64(an+8+8)) >= 1<<48 {
		panic(oob{})
	}
	nH = *(*int64)(unsafe.Add(a, uint64(an+8)))
	m.StepsLeft = b - 1
	m.T0[nH].(func(*base.Module, int64, int64, int64, int32))(m, d, nG*P, iF*P, 2)
	a = m.M
	b = m.StepsLeft
B:
	iG = int64(*(*uint32)(unsafe.Add(a, uint64(e+490))))
	if iG == 0 {
		goto C
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint64(e+482))))
	switch ff - 129 {
	case 0:
		goto d1
	case 1:
		goto d2
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 38, 39:
		goto C
	case 36:
		ao = 509072
		goto j
	case 37:
		goto d3
	case 40:
		goto d4
	default:
	}
	if ff == 99 {
		goto d5
	}
	if ff != 191 {
		goto C
	}
	ao = 509168
j:
	nI = int64(*(*uint32)(unsafe.Add(a, uint64(e+486))))
	if guarded && uint64(ao+8) >= m.MaxMem || !guarded && uint64(ao+8)|(m.MemSize.Load()-uint64(ao+8+8)) >= 1<<48 {
		panic(oob{})
	}
	nJ = *(*int64)(unsafe.Add(a, uint64(ao+8)))
	m.StepsLeft = b - 1
	m.T0[nJ].(func(*base.Module, int64, int64, int64, int32))(m, d, nI*P, iG*P, 3)
	a = m.M
	b = m.StepsLeft
C:
	iH = int64(*(*uint32)(unsafe.Add(a, uint64(e+506))))
	if iH == 0 {
		goto D
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint64(e+498))))
	switch fg - 129 {
	case 0:
		goto d6
	case 1:
		goto d7
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 38, 39:
		goto D
	case 36:
		ap = 509072
		goto k
	case 37:
		goto d8
	case 40:
		goto d9
	default:
	}
	if fg == 99 {
		goto ea
	}
	if fg != 191 {
		goto D
	}
	ap = 509168
k:
	nK = int64(*(*uint32)(unsafe.Add(a, uint64(e+502))))
	if guarded && uint64(ap+8) >= m.MaxMem || !guarded && uint64(ap+8)|(m.MemSize.Load()-uint64(ap+8+8)) >= 1<<48 {
		panic(oob{})
	}
	nL = *(*int64)(unsafe.Add(a, uint64(ap+8)))
	m.StepsLeft = b - 1
	m.T0[nL].(func(*base.Module, int64, int64, int64, int32))(m, d, nK*P, iH*P, 4)
	a = m.M
	b = m.StepsLeft
D:
	dV = 1
	E = *(*int64)(unsafe.Add(a, uint64(h)+80))
	if guarded && uint64(E+52) >= m.MaxMem || !guarded && uint64(E+52)|(m.MemSize.Load()-uint64(E+52+4)) >= 1<<48 {
		panic(oob{})
	}
	qm = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(E+52))), base.Ui32(dV)))
	if qm != dV {
		I = dV
		goto c
	}
	eP = 0
	nM = m.G0
	ae = nM - 16
	m.G0 = ae
	if guarded && uint64(ae) >= m.MaxMem || !guarded && uint64(ae)|(m.MemSize.Load()-uint64(ae+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ae)+8)) = eP
	*(*int64)(unsafe.Add(a, uint64(ae))) = eP
	m.StepsLeft = b - 1
	Fn2825(m, E, ae+8, ae)
	a = m.M
	b = m.StepsLeft
	iI = *(*int64)(unsafe.Add(a, uint64(ae)+8))
	if iI != eP {
		goto eb
	}
ec:
	qn = *(*int32)(unsafe.Add(a, _consts[107]))
	if 0 < qn {
		goto ed
	}
ee:
	if guarded && uint64(E) >= m.MaxMem || !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+8)) >= 1<<48 {
		panic(oob{})
	}
	nO = *(*int64)(unsafe.Add(a, uint64(E)))
	if nO&64 != 0 {
		goto ef
	}
	kq = 0
eg:
	m.StepsLeft = b - 1
	Fn3404(m, E, kq)
	a = m.M
	b = m.StepsLeft
	m.G0 = ae + 16
	I = dV
	goto c
cV:
	if !guarded && uint64(e+511)|(m.MemSize.Load()-uint64(e+511+1)) >= 1<<48 {
		panic(oob{})
	}
	pz = int32(*(*uint8)(unsafe.Add(a, uint64(e+511))))
	if pz == 170 {
		goto dh
	}
	goto cW
cX:
	mO = *(*int64)(unsafe.Add(a, uint64(Y)))
	m.StepsLeft = b - 1
	Fn1536(m, hn+80, mO)
	a = m.M
	b = m.StepsLeft
	goto cY
cZ:
	m.StepsLeft = b - 1
	Fn3780(m, z)
	a = m.M
	b = m.StepsLeft
	goto c0
c1:
	if guarded && uint64(z - -64) >= m.MaxMem || !guarded && uint64(z - -64)|(m.MemSize.Load()-uint64(z - -64 + 1)) >= 1<<48 {
		panic(oob{})
	}
	pC = int32(*(*uint8)(unsafe.Add(a, uint64(z - -64))))
	j0 = pC
	goto c2
e:
	ku = 0
	G = *(*int64)(unsafe.Add(a, uint64(h)+80))
	kv = 1
	if guarded && uint64(G+52) >= m.MaxMem || !guarded && uint64(G+52)|(m.MemSize.Load()-uint64(G+52+4)) >= 1<<48 {
		panic(oob{})
	}
	qs = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(G+52))), base.Ui32(kv)))
	if qs != kv {
		I = ku
		goto c
	}
	eR = 0
	nS = m.G0
	ag = nS - 16
	m.G0 = ag
	if guarded && uint64(ag) >= m.MaxMem || !guarded && uint64(ag)|(m.MemSize.Load()-uint64(ag+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ag)+8)) = eR
	*(*int64)(unsafe.Add(a, uint64(ag))) = eR
	m.StepsLeft = b - 1
	Fn2825(m, G, ag+8, ag)
	a = m.M
	b = m.StepsLeft
	iK = *(*int64)(unsafe.Add(a, uint64(ag)+8))
	if iK != eR {
		goto eh
	}
ei:
	qt = *(*int32)(unsafe.Add(a, _consts[107]))
	if 0 < qt {
		goto ej
	}
ek:
	if guarded && uint64(G) >= m.MaxMem || !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+8)) >= 1<<48 {
		panic(oob{})
	}
	nU = *(*int64)(unsafe.Add(a, uint64(G)))
	if nU&64 != 0 {
		goto el
	}
	kw = 0
em:
	m.StepsLeft = b - 1
	Fn3404(m, G, kw)
	a = m.M
	b = m.StepsLeft
	m.G0 = ag + 16
	I = ku
	goto c
di:
	pE = int32(*(*uint16)(unsafe.Add(a, uint64(e+14))))
	if pE == 0 {
		goto e
	}
	pF = int32(*(*uint8)(unsafe.Add(a, uint64(e+16))))
	if pF == 0 {
		goto e
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint64(e+21))))
	if base.B2i32(8 <= uint32(j2-248))&base.B2i32(j2 != 240) != 0 {
		goto e
	}
	aS = d - -64
	ho = 509032
	m.StepsLeft = b - 1
	hp = Fn16396(m, ho)
	a = m.M
	b = m.StepsLeft
	cp = aS + 8
	if guarded && uint64(cp) >= m.MaxMem || !guarded && uint64(cp)|(m.MemSize.Load()-uint64(cp+8)) >= 1<<48 {
		panic(oob{})
	}
	hq = *(*int64)(unsafe.Add(a, uint64(cp)))
	if hq == 0 {
		goto en
	}
	eu = hq
eo:
	dh = aS + 16
	if !guarded && uint64(dh)|(m.MemSize.Load()-uint64(dh+8)) >= 1<<48 {
		panic(oob{})
	}
	hs = *(*int64)(unsafe.Add(a, uint64(dh)))
	ev = hp + 1
	if uint64(hs+ev) <= uint64(eu) {
		goto ep
	}
	ht = eu + 1
eq:
	*(*int64)(unsafe.Add(a, uint64(dh))) = ht
	dT = 1
	A = *(*int64)(unsafe.Add(a, uint64(h)+80))
	if guarded && uint64(A+52) >= m.MaxMem || !guarded && uint64(A+52)|(m.MemSize.Load()-uint64(A+52+4)) >= 1<<48 {
		panic(oob{})
	}
	pG = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(A+52))), base.Ui32(dT)))
	if pG != dT {
		I = dT
		goto c
	}
	ew = 0
	mT = m.G0
	Z = mT - 16
	m.G0 = Z
	if guarded && uint64(Z) >= m.MaxMem || !guarded && uint64(Z)|(m.MemSize.Load()-uint64(Z+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(Z)+8)) = ew
	*(*int64)(unsafe.Add(a, uint64(Z))) = ew
	m.StepsLeft = b - 1
	Fn2825(m, A, Z+8, Z)
	a = m.M
	b = m.StepsLeft
	hu = *(*int64)(unsafe.Add(a, uint64(Z)+8))
	if hu != ew {
		goto er
	}
es:
	pH = *(*int32)(unsafe.Add(a, _consts[107]))
	if 0 < pH {
		goto et
	}
eu:
	if guarded && uint64(A) >= m.MaxMem || !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+8)) >= 1<<48 {
		panic(oob{})
	}
	mV = *(*int64)(unsafe.Add(a, uint64(A)))
	if mV&64 != 0 {
		goto ev
	}
	j3 = 0
ew:
	m.StepsLeft = b - 1
	Fn3404(m, A, j3)
	a = m.M
	b = m.StepsLeft
	m.G0 = Z + 16
	I = dT
	goto c
en:
	hr = 0
	m.StepsLeft = b - 1
	Fn427(m, 1029524, 186, hr, hr)
	a = m.M
	b = m.StepsLeft
	mQ = *(*int64)(unsafe.Add(a, uint64(cp)))
	eu = mQ
	goto eo
ep:
	if ev != 0 {
		goto ex
	}
ey:
	mS = *(*int64)(unsafe.Add(a, uint64(aS+16)))
	ht = mS + hp
	goto eq
ex:
	if guarded && uint64(aS) >= m.MaxMem || !guarded && uint64(aS)|(m.MemSize.Load()-uint64(aS+8)) >= 1<<48 {
		panic(oob{})
	}
	mR = *(*int64)(unsafe.Add(a, uint64(aS)))
	base.MemoryCopy64(m, mR+hs, ho, ev)
	goto ey
er:
	mU = *(*int64)(unsafe.Add(a, uint64(Z)))
	m.StepsLeft = b - 1
	Fn1536(m, hu+80, mU)
	a = m.M
	b = m.StepsLeft
	goto es
et:
	m.StepsLeft = b - 1
	Fn3780(m, A)
	a = m.M
	b = m.StepsLeft
	goto eu
ev:
	if guarded && uint64(A - -64) >= m.MaxMem || !guarded && uint64(A - -64)|(m.MemSize.Load()-uint64(A - -64 + 1)) >= 1<<48 {
		panic(oob{})
	}
	pI = int32(*(*uint8)(unsafe.Add(a, uint64(A - -64))))
	j3 = pI
	goto ew
o:
	kr = 0
	F = *(*int64)(unsafe.Add(a, uint64(h)+80))
	ks = 1
	if guarded && uint64(F+52) >= m.MaxMem || !guarded && uint64(F+52)|(m.MemSize.Load()-uint64(F+52+4)) >= 1<<48 {
		panic(oob{})
	}
	qp = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(F+52))), base.Ui32(ks)))
	if qp != ks {
		I = kr
		goto c
	}
	eQ = 0
	nP = m.G0
	af = nP - 16
	m.G0 = af
	if guarded && uint64(af) >= m.MaxMem || !guarded && uint64(af)|(m.MemSize.Load()-uint64(af+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(af)+8)) = eQ
	*(*int64)(unsafe.Add(a, uint64(af))) = eQ
	m.StepsLeft = b - 1
	Fn2825(m, F, af+8, af)
	a = m.M
	b = m.StepsLeft
	iJ = *(*int64)(unsafe.Add(a, uint64(af)+8))
	if iJ != eQ {
		goto ez
	}
eA:
	qq = *(*int32)(unsafe.Add(a, _consts[107]))
	if 0 < qq {
		goto eB
	}
eC:
	if guarded && uint64(F) >= m.MaxMem || !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+8)) >= 1<<48 {
		panic(oob{})
	}
	nR = *(*int64)(unsafe.Add(a, uint64(F)))
	if nR&64 != 0 {
		goto eD
	}
	kt = 0
eE:
	m.StepsLeft = b - 1
	Fn3404(m, F, kt)
	a = m.M
	b = m.StepsLeft
	m.G0 = af + 16
	I = kr
	goto c
dj:
	ex = hv
	goto dk
T:
	if hw <= ak {
		goto eF
	}
	aC = ak << 7
	dy = *(*int64)(unsafe.Add(a, uint64(Q)))
	if guarded && uint64(aC+dy) >= m.MaxMem || !guarded && uint64(aC+dy)|(m.MemSize.Load()-uint64(aC+dy+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aC+dy))) = bw
	dz = *(*int64)(unsafe.Add(a, uint64(Q)))
	cx = 8
	if guarded && uint64(dz+aC+cx) >= m.MaxMem || !guarded && uint64(dz+aC+cx)|(m.MemSize.Load()-uint64(dz+aC+cx+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dz+aC+cx))) = bv
	km = base.I32_wrap_i64(ak)
	*(*int32)(unsafe.Add(a, uint64(h)+24)) = km
	*(*int64)(unsafe.Add(a, uint64(h)+16)) = ey
	ib = 16
	ic = h + ib
	np = m.G0
	bA = np - ib
	m.G0 = bA
	if guarded && uint64(bA) >= m.MaxMem || !guarded && uint64(bA)|(m.MemSize.Load()-uint64(bA+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bA)+8)) = ic
	cy = f + cx
	if guarded && uint64(cy) >= m.MaxMem || !guarded && uint64(cy)|(m.MemSize.Load()-uint64(cy+8)) >= 1<<48 {
		panic(oob{})
	}
	id = *(*int64)(unsafe.Add(a, uint64(cy)))
	if id == 0 {
		goto eG
	}
	dA = id
eH:
	dB = f + 16
	if !guarded && uint64(dB)|(m.MemSize.Load()-uint64(dB+8)) >= 1<<48 {
		panic(oob{})
	}
	eH = *(*int64)(unsafe.Add(a, uint64(dB)))
	if uint64(eH) < uint64(dA) {
		goto eI
	}
	ii = dA
eJ:
	ij = ii + 1
eK:
	ik = 16
	*(*int64)(unsafe.Add(a, uint64(f+ik))) = ij
	m.G0 = bA + ik
	kn = km
eL:
	nt = *(*int64)(unsafe.Add(a, uint64(Q)))
	*(*int32)(unsafe.Add(a, uint64(h)+4)) = kn
	*(*int32)(unsafe.Add(a, uint64(h))) = j7
	ar = ak << 7
	cz = nt + ar
	nu = m.G0
	il = 16
	bB = nu - il
	m.G0 = bB
	if guarded && uint64(bB) >= m.MaxMem || !guarded && uint64(bB)|(m.MemSize.Load()-uint64(bB+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bB)+8)) = h
	m.StepsLeft = b - 1
	qh = Fn16426(m, cz+21, 37, 509057, h)
	a = m.M
	b = m.StepsLeft
	m.G0 = bB + il
	qi = 0
	if guarded && uint64(cz+58) >= m.MaxMem || !guarded && uint64(cz+58)|(m.MemSize.Load()-uint64(cz+58+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cz+58))) = uint8(qi)
	dC = *(*int64)(unsafe.Add(a, uint64(Q)))
	qj = 1
	if guarded && uint64(dC+ar+20) >= m.MaxMem || !guarded && uint64(dC+ar+20)|(m.MemSize.Load()-uint64(dC+ar+20+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dC+ar+20))) = uint8(qj)
	ko = int32(*(*uint8)(unsafe.Add(a, uint64(aU))))
	if ko == 253 {
		goto eM
	}
	fc = ko
eN:
	if fc&255 == 84 {
		goto eO
	}
	kp = fc
eP:
	if kp&255 != 85 {
		goto S
	}
	eK = 509045
	goto dI
dn:
	aA = ak << 7
	dj = *(*int64)(unsafe.Add(a, uint64(Q)))
	if guarded && uint64(aA+dj) >= m.MaxMem || !guarded && uint64(aA+dj)|(m.MemSize.Load()-uint64(aA+dj+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aA+dj))) = bw
	dk = *(*int64)(unsafe.Add(a, uint64(Q)))
	if uint64(bv) < uint64(ex) {
		goto eQ
	}
	hx = ex
eR:
	if guarded && uint64(dk+aA+8) >= m.MaxMem || !guarded && uint64(dk+aA+8)|(m.MemSize.Load()-uint64(dk+aA+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dk+aA+8))) = hx
	*(*uint32)(unsafe.Add(a, uint64(h)+72)) = uint32(ak)
	*(*int64)(unsafe.Add(a, uint64(h)+64)) = ey
	hy = h - -64
	mY = m.G0
	bx = mY - 16
	m.G0 = bx
	if guarded && uint64(bx) >= m.MaxMem || !guarded && uint64(bx)|(m.MemSize.Load()-uint64(bx+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bx)+8)) = hy
	cq = f + 8
	if guarded && uint64(cq) >= m.MaxMem || !guarded && uint64(cq)|(m.MemSize.Load()-uint64(cq+8)) >= 1<<48 {
		panic(oob{})
	}
	hz = *(*int64)(unsafe.Add(a, uint64(cq)))
	if hz == 0 {
		goto eS
	}
	dl = hz
eT:
	dm = f + 16
	if !guarded && uint64(dm)|(m.MemSize.Load()-uint64(dm+8)) >= 1<<48 {
		panic(oob{})
	}
	ez = *(*int64)(unsafe.Add(a, uint64(dm)))
	if uint64(ez) < uint64(dl) {
		goto eU
	}
	hD = dl
eV:
	hE = hD + 1
eW:
	hF = 16
	*(*int64)(unsafe.Add(a, uint64(f+hF))) = hE
	m.G0 = bx + hF
	goto do
eQ:
	hx = bv
	goto eR
eS:
	hA = 0
	m.StepsLeft = b - 1
	Fn427(m, 1029524, 71, hA, hA)
	a = m.M
	b = m.StepsLeft
	mZ = *(*int64)(unsafe.Add(a, uint64(cq)))
	dl = mZ
	goto eT
eU:
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	m0 = *(*int64)(unsafe.Add(a, uint64(f)))
	m.StepsLeft = b - 1
	pQ = Fn16426(m, m0+ez, dl-ez, 509051, hy)
	a = m.M
	b = m.StepsLeft
	m1 = *(*int64)(unsafe.Add(a, uint64(dm)))
	hB = m1 + base.I64_extend_i32_s(pQ)
	hC = *(*int64)(unsafe.Add(a, uint64(f+8)))
	if uint64(hB) < uint64(hC) {
		hE = hB
		goto eW
	}
	hD = hC
	goto eV
dp:
	hJ = 0
	m.StepsLeft = b - 1
	Fn427(m, 1029524, 186, hJ, hJ)
	a = m.M
	b = m.StepsLeft
	m2 = *(*int64)(unsafe.Add(a, uint64(cr)))
	eA = m2
	goto dq
dr:
	if eB != 0 {
		goto eX
	}
eY:
	m4 = *(*int64)(unsafe.Add(a, uint64(f+16)))
	hL = m4 + hH
	goto ds
eX:
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	m3 = *(*int64)(unsafe.Add(a, uint64(f)))
	base.MemoryCopy64(m, m3+hK, hG, eB)
	goto eY
eZ:
	D = *(*int64)(unsafe.Add(a, uint64(h)+88))
	kk = 1
	if guarded && uint64(D+52) >= m.MaxMem || !guarded && uint64(D+52)|(m.MemSize.Load()-uint64(D+52+4)) >= 1<<48 {
		panic(oob{})
	}
	qd = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(D+52))), base.Ui32(kk)))
	if qd != kk {
		goto p
	}
	eG = 0
	nm = m.G0
	ad = nm - 16
	m.G0 = ad
	if guarded && uint64(ad) >= m.MaxMem || !guarded && uint64(ad)|(m.MemSize.Load()-uint64(ad+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ad)+8)) = eG
	*(*int64)(unsafe.Add(a, uint64(ad))) = eG
	m.StepsLeft = b - 1
	Fn2825(m, D, ad+8, ad)
	a = m.M
	b = m.StepsLeft
	ia = *(*int64)(unsafe.Add(a, uint64(ad)+8))
	if ia != eG {
		goto e0
	}
e1:
	qe = *(*int32)(unsafe.Add(a, _consts[107]))
	if 0 < qe {
		goto e2
	}
e3:
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+8)) >= 1<<48 {
		panic(oob{})
	}
	no = *(*int64)(unsafe.Add(a, uint64(D)))
	if no&64 != 0 {
		goto e4
	}
	kl = 0
e5:
	m.StepsLeft = b - 1
	Fn3404(m, D, kl)
	a = m.M
	b = m.StepsLeft
	m.G0 = ad + 16
	goto p
U:
	hQ = 0
	*(*int64)(unsafe.Add(a, uint64(hN))) = hQ
	ab = hQ
	goto dx
du:
	pU = 1
	*(*uint8)(unsafe.Add(a, uint64(d+56))) = uint8(pU)
	goto U
dv:
	if guarded && uint64(aa - -64) >= m.MaxMem || !guarded && uint64(aa - -64)|(m.MemSize.Load()-uint64(aa - -64 + 1)) >= 1<<48 {
		panic(oob{})
	}
	m9 = int64(*(*uint8)(unsafe.Add(a, uint64(aa - -64))))
	hP = m9
	goto dw
f:
	goto eZ
dA:
	if uint64(hM) < uint64(eC+hS) {
		aH = a0
		goto g
	}
	if uint64(eD) < uint64(bw) {
		aH = a0
		goto g
	}
	if uint64(bw+bv) < uint64(eC+eD) {
		aH = a0
		goto g
	}
	goto dB
dC:
	aB = base.I64_extend_i32_s(dU) << 7
	ds = *(*int64)(unsafe.Add(a, uint64(Q)))
	if guarded && uint64(aB+ds) >= m.MaxMem || !guarded && uint64(aB+ds)|(m.MemSize.Load()-uint64(aB+ds+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aB+ds))) = eD
	dt = *(*int64)(unsafe.Add(a, uint64(Q)))
	cu = 8
	if guarded && uint64(dt+aB+cu) >= m.MaxMem || !guarded && uint64(dt+aB+cu)|(m.MemSize.Load()-uint64(dt+aB+cu+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dt+aB+cu))) = eC
	*(*int32)(unsafe.Add(a, uint64(h)+56)) = dU
	*(*int64)(unsafe.Add(a, uint64(h)+48)) = ey
	hT = h + 48
	nb = m.G0
	by = nb - 16
	m.G0 = by
	if guarded && uint64(by) >= m.MaxMem || !guarded && uint64(by)|(m.MemSize.Load()-uint64(by+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(by)+8)) = hT
	hU = f + cu
	hV = *(*int64)(unsafe.Add(a, uint64(hU)))
	if hV == 0 {
		goto e6
	}
	du = hV
e7:
	hX = f + 16
	eE = *(*int64)(unsafe.Add(a, uint64(hX)))
	if uint64(eE) < uint64(du) {
		goto e8
	}
	h0 = du
e9:
	h1 = h0 + 1
fa:
	h2 = 16
	*(*int64)(unsafe.Add(a, uint64(f+h2))) = h1
	m.G0 = by + h2
	pZ = *(*int32)(unsafe.Add(a, uint64(aT)))
	fb = pZ
	goto dD
e6:
	hW = 0
	m.StepsLeft = b - 1
	Fn427(m, 1029524, 71, hW, hW)
	a = m.M
	b = m.StepsLeft
	nc = *(*int64)(unsafe.Add(a, uint64(hU)))
	du = nc
	goto e7
e8:
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	nd = *(*int64)(unsafe.Add(a, uint64(f)))
	m.StepsLeft = b - 1
	pY = Fn16426(m, nd+eE, du-eE, 509051, hT)
	a = m.M
	b = m.StepsLeft
	ne = *(*int64)(unsafe.Add(a, uint64(hX)))
	hY = ne + base.I64_extend_i32_s(pY)
	hZ = *(*int64)(unsafe.Add(a, uint64(f+8)))
	if uint64(hY) < uint64(hZ) {
		h1 = hY
		goto fa
	}
	h0 = hZ
	goto e9
dE:
	dw = *(*int64)(unsafe.Add(a, uint64(Q)))
	dx = int64(*(*int32)(unsafe.Add(a, uint64(aT))))
	if guarded && uint64(dw+dx<<7+16) >= m.MaxMem || !guarded && uint64(dw+dx<<7+16)|(m.MemSize.Load()-uint64(dw+dx<<7+16+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(dw+dx<<7+16))) = 1
	goto dF
dG:
	eF = 0
	nj = m.G0
	ac = nj - 16
	m.G0 = ac
	if guarded && uint64(ac) >= m.MaxMem || !guarded && uint64(ac)|(m.MemSize.Load()-uint64(ac+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ac)+8)) = eF
	*(*int64)(unsafe.Add(a, uint64(ac))) = eF
	m.StepsLeft = b - 1
	Fn2825(m, C, ac+8, ac)
	a = m.M
	b = m.StepsLeft
	h9 = *(*int64)(unsafe.Add(a, uint64(ac)+8))
	if h9 != eF {
		goto fb
	}
fc:
	qb = *(*int32)(unsafe.Add(a, _consts[107]))
	if 0 < qb {
		goto fd
	}
fe:
	if guarded && uint64(C) >= m.MaxMem || !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+8)) >= 1<<48 {
		panic(oob{})
	}
	nl = *(*int64)(unsafe.Add(a, uint64(C)))
	if nl&64 != 0 {
		goto ff
	}
	ki = 0
fg:
	m.StepsLeft = b - 1
	Fn3404(m, C, ki)
	a = m.M
	b = m.StepsLeft
	m.G0 = ac + 16
	goto dH
fb:
	nk = *(*int64)(unsafe.Add(a, uint64(ac)))
	m.StepsLeft = b - 1
	Fn1536(m, h9+80, nk)
	a = m.M
	b = m.StepsLeft
	goto fc
fd:
	m.StepsLeft = b - 1
	Fn3780(m, C)
	a = m.M
	b = m.StepsLeft
	goto fe
ff:
	if guarded && uint64(C - -64) >= m.MaxMem || !guarded && uint64(C - -64)|(m.MemSize.Load()-uint64(C - -64 + 1)) >= 1<<48 {
		panic(oob{})
	}
	qc = int32(*(*uint8)(unsafe.Add(a, uint64(C - -64))))
	ki = qc
	goto fg
e0:
	nn = *(*int64)(unsafe.Add(a, uint64(ad)))
	m.StepsLeft = b - 1
	Fn1536(m, ia+80, nn)
	a = m.M
	b = m.StepsLeft
	goto e1
e2:
	m.StepsLeft = b - 1
	Fn3780(m, D)
	a = m.M
	b = m.StepsLeft
	goto e3
e4:
	if guarded && uint64(D - -64) >= m.MaxMem || !guarded && uint64(D - -64)|(m.MemSize.Load()-uint64(D - -64 + 1)) >= 1<<48 {
		panic(oob{})
	}
	qf = int32(*(*uint8)(unsafe.Add(a, uint64(D - -64))))
	kl = qf
	goto e5
eF:
	kn = base.I32_wrap_i64(ak)
	goto eL
eG:
	ie = 0
	m.StepsLeft = b - 1
	Fn427(m, 1029524, 71, ie, ie)
	a = m.M
	b = m.StepsLeft
	nq = *(*int64)(unsafe.Add(a, uint64(cy)))
	dA = nq
	goto eH
eI:
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	nr = *(*int64)(unsafe.Add(a, uint64(f)))
	m.StepsLeft = b - 1
	qg = Fn16426(m, nr+eH, dA-eH, 509051, ic)
	a = m.M
	b = m.StepsLeft
	ns = *(*int64)(unsafe.Add(a, uint64(dB)))
	ig = ns + base.I64_extend_i32_s(qg)
	ih = *(*int64)(unsafe.Add(a, uint64(f+8)))
	if uint64(ig) < uint64(ih) {
		ij = ig
		goto eK
	}
	ii = ih
	goto eJ
eM:
	dD = *(*int64)(unsafe.Add(a, uint64(Q)))
	if guarded && uint64(dD+ar+16) >= m.MaxMem || !guarded && uint64(dD+ar+16)|(m.MemSize.Load()-uint64(dD+ar+16+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(dD+ar+16))) = 1
	qk = int32(*(*uint8)(unsafe.Add(a, uint64(aU))))
	fc = qk
	goto eN
eO:
	im = 509040
	m.StepsLeft = b - 1
	in = Fn16396(m, im)
	a = m.M
	b = m.StepsLeft
	cA = f + 8
	if guarded && uint64(cA) >= m.MaxMem || !guarded && uint64(cA)|(m.MemSize.Load()-uint64(cA+8)) >= 1<<48 {
		panic(oob{})
	}
	io = *(*int64)(unsafe.Add(a, uint64(cA)))
	if io == 0 {
		goto fh
	}
	eI = io
fi:
	dE = f + 16
	if !guarded && uint64(dE)|(m.MemSize.Load()-uint64(dE+8)) >= 1<<48 {
		panic(oob{})
	}
	iq = *(*int64)(unsafe.Add(a, uint64(dE)))
	eJ = in + 1
	if uint64(iq+eJ) <= uint64(eI) {
		goto fj
	}
	ir = eI + 1
fk:
	*(*int64)(unsafe.Add(a, uint64(dE))) = ir
	ql = int32(*(*uint8)(unsafe.Add(a, uint64(aU))))
	kp = ql
	goto eP
fh:
	ip = 0
	m.StepsLeft = b - 1
	Fn427(m, 1029524, 186, ip, ip)
	a = m.M
	b = m.StepsLeft
	nv = *(*int64)(unsafe.Add(a, uint64(cA)))
	eI = nv
	goto fi
fj:
	if eJ != 0 {
		goto fl
	}
fm:
	nx = *(*int64)(unsafe.Add(a, uint64(f+16)))
	ir = nx + in
	goto fk
fl:
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	nw = *(*int64)(unsafe.Add(a, uint64(f)))
	base.MemoryCopy64(m, nw+iq, im, eJ)
	goto fm
dJ:
	iu = 0
	m.StepsLeft = b - 1
	Fn427(m, 1029524, 186, iu, iu)
	a = m.M
	b = m.StepsLeft
	ny = *(*int64)(unsafe.Add(a, uint64(cB)))
	eL = ny
	goto dK
dL:
	if eM != 0 {
		goto fn
	}
fo:
	nA = *(*int64)(unsafe.Add(a, uint64(f+16)))
	iw = nA + is
	goto dM
fn:
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	nz = *(*int64)(unsafe.Add(a, uint64(f)))
	base.MemoryCopy64(m, nz+iv, eK, eM)
	goto fo
dN:
	iB = 0
	m.StepsLeft = b - 1
	Fn427(m, 1029524, 186, iB, iB)
	a = m.M
	b = m.StepsLeft
	nB = *(*int64)(unsafe.Add(a, uint64(cC)))
	eN = nB
	goto dO
dP:
	if eO != 0 {
		goto fp
	}
fq:
	nD = *(*int64)(unsafe.Add(a, uint64(f+16)))
	iD = nD + iz
	goto dQ
fp:
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	nC = *(*int64)(unsafe.Add(a, uint64(f)))
	base.MemoryCopy64(m, nC+iC, iy, eO)
	goto fq
dS:
	am = 509152
	goto h
dV:
	am = 509136
	goto h
dR:
	am = 509120
	goto h
dT:
	am = 509104
	goto h
dU:
	am = 509088
	goto h
dX:
	an = 509152
	goto i
d0:
	an = 509136
	goto i
dW:
	an = 509120
	goto i
dY:
	an = 509104
	goto i
dZ:
	an = 509088
	goto i
d2:
	ao = 509152
	goto j
d5:
	ao = 509136
	goto j
d1:
	ao = 509120
	goto j
d3:
	ao = 509104
	goto j
d4:
	ao = 509088
	goto j
d7:
	ap = 509152
	goto k
ea:
	ap = 509136
	goto k
d6:
	ap = 509120
	goto k
d8:
	ap = 509104
	goto k
d9:
	ap = 509088
	goto k
eb:
	nN = *(*int64)(unsafe.Add(a, uint64(ae)))
	m.StepsLeft = b - 1
	Fn1536(m, iI+80, nN)
	a = m.M
	b = m.StepsLeft
	goto ec
ed:
	m.StepsLeft = b - 1
	Fn3780(m, E)
	a = m.M
	b = m.StepsLeft
	goto ee
ef:
	if guarded && uint64(E - -64) >= m.MaxMem || !guarded && uint64(E - -64)|(m.MemSize.Load()-uint64(E - -64 + 1)) >= 1<<48 {
		panic(oob{})
	}
	qo = int32(*(*uint8)(unsafe.Add(a, uint64(E - -64))))
	kq = qo
	goto eg
ez:
	nQ = *(*int64)(unsafe.Add(a, uint64(af)))
	m.StepsLeft = b - 1
	Fn1536(m, iJ+80, nQ)
	a = m.M
	b = m.StepsLeft
	goto eA
eB:
	m.StepsLeft = b - 1
	Fn3780(m, F)
	a = m.M
	b = m.StepsLeft
	goto eC
eD:
	if guarded && uint64(F - -64) >= m.MaxMem || !guarded && uint64(F - -64)|(m.MemSize.Load()-uint64(F - -64 + 1)) >= 1<<48 {
		panic(oob{})
	}
	qr = int32(*(*uint8)(unsafe.Add(a, uint64(F - -64))))
	kt = qr
	goto eE
eh:
	nT = *(*int64)(unsafe.Add(a, uint64(ag)))
	m.StepsLeft = b - 1
	Fn1536(m, iK+80, nT)
	a = m.M
	b = m.StepsLeft
	goto ei
ej:
	m.StepsLeft = b - 1
	Fn3780(m, G)
	a = m.M
	b = m.StepsLeft
	goto ek
el:
	if guarded && uint64(G - -64) >= m.MaxMem || !guarded && uint64(G - -64)|(m.MemSize.Load()-uint64(G - -64 + 1)) >= 1<<48 {
		panic(oob{})
	}
	qu = int32(*(*uint8)(unsafe.Add(a, uint64(G - -64))))
	kw = qu
	goto em
bp:
	iL = 0
	m.StepsLeft = b - 1
	Fn427(m, 508845, 100, iL, iL)
	a = m.M
	b = m.StepsLeft
	iM = 508869
	goto br
J:
	qw = 0
	if guarded && uint64(aW+aD-1) >= m.MaxMem || !guarded && uint64(aW+aD-1)|(m.MemSize.Load()-uint64(aW+aD-1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aW+aD-1))) = uint8(qw)
	goto bq
cf:
	kx = I
	goto cg
ch:
	fh = -28
	goto ci
cj:
	iT = 0
	m.StepsLeft = b - 1
	Fn427(m, 1029524, 186, iT, iT)
	a = m.M
	b = m.StepsLeft
	nY = *(*int64)(unsafe.Add(a, uint64(iR)))
	eS = nY
	goto ck
cl:
	if eT != 0 {
		goto fr
	}
fs:
	n0 = *(*int64)(unsafe.Add(a, uint64(p+16)))
	iW = n0 + iQ
	goto cm
fr:
	nZ = *(*int64)(unsafe.Add(a, uint64(p)))
	base.MemoryCopy64(m, nZ+iV, iP, eT)
	goto fs
cn:
	iX = 0
	m.StepsLeft = b - 1
	Fn427(m, 508845, 100, iX, iX)
	a = m.M
	b = m.StepsLeft
	iY = 508869
	goto cp
P:
	qz = 0
	if guarded && uint64(aX+aE-1) >= m.MaxMem || !guarded && uint64(aX+aE-1)|(m.MemSize.Load()-uint64(aX+aE-1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aX+aE-1))) = uint8(qz)
	goto co
bt:
	kz = -5
	if H != -28 {
		K = g
		L = kz
		goto b
	}
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g))) = aY
	n5 = m.G0
	i4 = 16
	bH = n5 - i4
	m.G0 = bH
	if guarded && uint64(bH) >= m.MaxMem || !guarded && uint64(bH)|(m.MemSize.Load()-uint64(bH+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bH)+8)) = g
	m.StepsLeft = b - 1
	Fn1592(m, 508720, g)
	a = m.M
	b = m.StepsLeft
	m.G0 = bH + i4
	m.StepsLeft = b - 1
	qA = Fn8575(m, r)
	a = m.M
	b = m.StepsLeft
	if qA != 0 {
		fi = -11
		goto bA
	}
	K = g
	L = kz
	goto b
bu:
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+120)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g)+112)) = aY
	i5 = g + 112
	n6 = m.G0
	i6 = 16
	bI = n6 - i6
	m.G0 = bI
	if guarded && uint64(bI) >= m.MaxMem || !guarded && uint64(bI)|(m.MemSize.Load()-uint64(bI+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bI)+8)) = i5
	m.StepsLeft = b - 1
	Fn1592(m, 508755, i5)
	a = m.M
	b = m.StepsLeft
	m.G0 = bI + i6
	m.StepsLeft = b - 1
	qC = Fn8575(m, r)
	a = m.M
	b = m.StepsLeft
	if qC != 0 {
		dW = -11
		goto t
	}
	goto bv
ft:
	jo = 0
	om = m.G0
	jp = 16
	bO = om - jp
	m.G0 = bO
	if guarded && uint64(bO) >= m.MaxMem || !guarded && uint64(bO)|(m.MemSize.Load()-uint64(bO+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bO)+8)) = jo
	m.StepsLeft = b - 1
	Fn1592(m, 508883, jo)
	a = m.M
	b = m.StepsLeft
	m.G0 = bO + jp
	if guarded && uint64(r+72) >= m.MaxMem || !guarded && uint64(r+72)|(m.MemSize.Load()-uint64(r+72+8)) >= 1<<48 {
		panic(oob{})
	}
	dO = *(*int64)(unsafe.Add(a, uint64(r+72)))
	if guarded && uint64(dO+56) >= m.MaxMem || !guarded && uint64(dO+56)|(m.MemSize.Load()-uint64(dO+56+8)) >= 1<<48 {
		panic(oob{})
	}
	on = *(*int64)(unsafe.Add(a, uint64(dO+56)))
	m.StepsLeft = b - 1
	m.T0[on].(func(*base.Module, int64))(m, r)
	a = m.M
	b = m.StepsLeft
	dW = -11
	goto t
Y:
	goto ft
bx:
	if guarded && uint64(g+96) >= m.MaxMem || !guarded && uint64(g+96)|(m.MemSize.Load()-uint64(g+96+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+96))) = cE
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+92)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(g)+88)) = bR
	*(*int64)(unsafe.Add(a, uint64(g)+80)) = aY
	ja = g + 80
	n8 = m.G0
	jb = 16
	bJ = n8 - jb
	m.G0 = bJ
	if guarded && uint64(bJ) >= m.MaxMem || !guarded && uint64(bJ)|(m.MemSize.Load()-uint64(bJ+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bJ)+8)) = ja
	m.StepsLeft = b - 1
	Fn1592(m, 508911, ja)
	a = m.M
	b = m.StepsLeft
	m.G0 = bJ + jb
	if guarded && uint64(r+72) >= m.MaxMem || !guarded && uint64(r+72)|(m.MemSize.Load()-uint64(r+72+8)) >= 1<<48 {
		panic(oob{})
	}
	dL = *(*int64)(unsafe.Add(a, uint64(r+72)))
	if guarded && uint64(dL+56) >= m.MaxMem || !guarded && uint64(dL+56)|(m.MemSize.Load()-uint64(dL+56+8)) >= 1<<48 {
		panic(oob{})
	}
	n9 = *(*int64)(unsafe.Add(a, uint64(dL+56)))
	if n9 != 0 {
		goto fu
	}
fv:
	jd = 0
	oc = m.G0
	je = 16
	bK = oc - je
	m.G0 = bK
	if guarded && uint64(bK) >= m.MaxMem || !guarded && uint64(bK)|(m.MemSize.Load()-uint64(bK+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bK)+8)) = jd
	m.StepsLeft = b - 1
	Fn1592(m, 508870, jd)
	a = m.M
	b = m.StepsLeft
	m.G0 = bK + je
	goto u
fu:
	jc = 8
	oa = 0
	if guarded && uint64(aq) >= m.MaxMem || !guarded && uint64(aq)|(m.MemSize.Load()-uint64(aq+8)) >= 1<<48 {
		panic(oob{})
	}
	ob = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(aq))), base.Ui64(jc)))
	if ob&jc == oa {
		goto Y
	}
	goto fv
by:
	if guarded && uint64(bG) >= m.MaxMem || !guarded && uint64(bG)|(m.MemSize.Load()-uint64(bG+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bG))) = dJ
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+60)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(g)+56)) = bR
	*(*int64)(unsafe.Add(a, uint64(g)+48)) = aY
	jf = g + 48
	od = m.G0
	jg = 16
	bL = od - jg
	m.G0 = bL
	if guarded && uint64(bL) >= m.MaxMem || !guarded && uint64(bL)|(m.MemSize.Load()-uint64(bL+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bL)+8)) = jf
	m.StepsLeft = b - 1
	Fn1592(m, 508948, jf)
	a = m.M
	b = m.StepsLeft
	m.G0 = bL + jg
	if guarded && uint64(r+72) >= m.MaxMem || !guarded && uint64(r+72)|(m.MemSize.Load()-uint64(r+72+8)) >= 1<<48 {
		panic(oob{})
	}
	dM = *(*int64)(unsafe.Add(a, uint64(r+72)))
	if guarded && uint64(dM+56) >= m.MaxMem || !guarded && uint64(dM+56)|(m.MemSize.Load()-uint64(dM+56+8)) >= 1<<48 {
		panic(oob{})
	}
	oe = *(*int64)(unsafe.Add(a, uint64(dM+56)))
	if oe != 0 {
		goto fw
	}
Z:
	ji = 0
	oh = m.G0
	jj = 16
	bM = oh - jj
	m.G0 = bM
	if guarded && uint64(bM) >= m.MaxMem || !guarded && uint64(bM)|(m.MemSize.Load()-uint64(bM+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bM)+8)) = ji
	m.StepsLeft = b - 1
	Fn1592(m, 508870, ji)
	a = m.M
	b = m.StepsLeft
	m.G0 = bM + jj
	oi = *(*int64)(unsafe.Add(a, uint64(dI)))
	dN = *(*int64)(unsafe.Add(a, uint64(aF)))
	if guarded && uint64(dN+8) >= m.MaxMem || !guarded && uint64(dN+8)|(m.MemSize.Load()-uint64(dN+8+8)) >= 1<<48 {
		panic(oob{})
	}
	oj = *(*int64)(unsafe.Add(a, uint64(dN+8)))
	jk = oi
	jl = oj - cE
	goto bz
fw:
	jh = 8
	of = 0
	if guarded && uint64(aq) >= m.MaxMem || !guarded && uint64(aq)|(m.MemSize.Load()-uint64(aq+8)) >= 1<<48 {
		panic(oob{})
	}
	og = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(aq))), base.Ui64(jh)))
	if og&jh == of {
		goto Y
	}
	goto Z
	goto Z
}
func Fn10639(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, lw, d, lx, cr, ly, G, fI, av, fJ, dG, dH, lz, fK, fL, aw int64
	var N, lA, lB, fM, lC, B, ax, g, q, lD, Z, lE, lF, lG, lH, H int64
	var fN, ay, fO, dI, dJ, lI, fP, fQ, az, I, fR, aA, fS, dK, dL, lJ int64
	var fT, fU, aB, fV, fW, lK, fX, lL, dM, O, E, cs, fY, lM, u, fZ int64
	var f0, e, dN, P, ct, lN, f1, c, bl, f2, cu, lO, lP, f3, lQ, aC int64
	var aD, aE, f4, bm, lR, lS, bn, bo, lT, lU, cv, cw, cx, cy, f5, t int64
	var Q, f6, f7, J, F, lV, f8, f9, ga, lW, bp, gb, cz, cA, lX, lY int64
	var cB, lZ, bq, cC, R, l5, w, aF, l6, br, bs, S, bt, cD, gc, l7 int64
	var l8, l9, aG, cE, gd, ma, mb, x, mc, md, me, mf, mg, mh, aa, cF int64
	var mi, C, mj, ge, cG, gf, dO, mk, bu, cH, cI, cJ, cK, ml, gg, mm int64
	var dP, mn, gh, mo, mp, mq, mr, aH, cL, cM, ms, mt, gi, gj, mu, gk int64
	var mv, T, gl, mw, mx, cN, my, mz, gm, mA, i, gn, mB, ab, mC, gp int64
	var mD, mE, mF, gq, ac, aI, k, mG, aJ, mH, mI, mJ, o, bv, bw, gr int64
	var cO, mK, mL, gs, mM, aK, aL, aM, gt, bx, mN, mO, by, bz, mP, mQ int64
	var dQ, mR, y, gu, f, gv, aN, bA, mS, gw, gx, gy, gz, gA, bB, mT int64
	var gB, mU, bC, dR, gC, mV, gD, bD, mW, aO, aP, aQ, gE, bE, cP, mX int64
	var mY, gF, r, bF, gG, cQ, mZ, m0, gH, m1, aR, aS, aT, gI, bG, m2 int64
	var m3, bH, bI, m4, m5, gJ, p, bJ, gK, cR, m6, m7, gL, m8, aU, aV int64
	var aW, gM, bK, m9, na, bL, bM, nb, nc, gN, aj, U, ak, bN, gO, cS int64
	var nd, ne, gP, nf, aX, aY, aZ, gQ, bO, ng, nh, bP, bQ, ni, nj, nk int64
	var nl, ad, nm, al, z, gR, a0, gS, dS, dT, nn, gT, gU, a1, cT, cU int64
	var cV, no, np, am, ae, a2, cW, nq, nr, gV, ns, bR, gW, dU, dV, an int64
	var nt, nu, dW, dX, bS, gX, dY, l, K, gY, bT, gZ, nv, nw, cX, cY int64
	var g0, g1, g2, nx, g3, ny, g4, cZ, g5, g6, L, g7, bU, A, c0, g8 int64
	var g9, ha, hb, bV, bW, hc, V, bX, c1, W, bY, bZ, dZ, ao, a3, hd int64
	var he, hf, hg, hh, hi, nz, v, nA, nB, nC, h, c2, a4, c3, b0, c4 int64
	var c5, c6, nD, nE, hj, a5, nF, b1, hk, c7, nG, nH, hl, nI, a6, a7 int64
	var a8, hm, b2, nJ, nK, b3, b4, nL, nM, b5, c8, nN, b6, hn, d0, ho int64
	var nO, hp, nP, ap, hq, hr, c9, hs, nQ, ht, hu, nR, da, nS, hv, hw int64
	var hx, s, db, b7, dc, dd, nT, a9, nU, nV, de, nW, b8, nX, b9, df int64
	var nY, nZ, af, n0, n1, n2, dg, n3, n4, ag, n5, n6, n7, d1, hy, n8 int64
	var ba, hz, hA, n9, oa, ob, oc, dh, od, ca, bb, oe, of, n, cb, hB int64
	var di, og, oh, hC, oi, bc, bd, be, hD, cc, oj, ok, cd, ce, ol, om int64
	var hE, on, cf, dj, dk, dl, dm, hF, oo, cg int64
	var dn, hG, d2, hH, ah, hI, d3, op, d4, oq, or, hJ, hK, d5, do, hL int32
	var os, ot, ou, d6, hM, hN, ov, hO, hP, hQ, d7, hR, d8, hS, ow, hT int32
	var hU, hV, ox, oy, oz, hW, hX, d9, hY, ea, hZ, h0, oA, eb, oB, h1 int32
	var h2, ec, ed, oC, oD, h3, h4, ee, dp, h5, oE, oF, oG, ef, h6, oH int32
	var h7, h8, oI, oJ, h9, bf, ia, eg, eh, oK, oL, ib, ic, ei, dq, id int32
	var oM, oN, oO, ej, ie, oP, ig, ih, oQ, ii, ij, bg, ek, ik, il, im int32
	var oR, in, oS, io, oT, ip, oU, oV, dr, el, em, ds, X, ch, dt, du int32
	var iq, ir, is, en, it, oW, ci, oX, oY, oZ, o0, o1, o2, o3, iu, o4 int32
	var iv, o5, j, o6, iw, o7, ix, o8, iy, o9, iz, pa, iA, iB, pb, iC int32
	var iD, pc, iE, iF, pd, iG, iH, pe, iI, iJ, iK, pf, iL, iM, iN, pg int32
	var iO, dv, iP, ph, iQ, eo, ep, eq, er, iR, iS, iT, es, iU, iV, iW int32
	var pi, et, iX, Y, iY, pj, pk, iZ, pl, i0, pm, eu, pn, po, pp, pq int32
	var ev, ew, i1, i2, pr, ex, i3, ai, ps, pt, pu, pv, aq, pw, px, py int32
	var i4, i5, ey, i6, i7, pz, i8, i9, pA, bh, pB, ja, ar, pC, pD, jb int32
	var pE, pF, ez, pG, cj, jc, jd, je, pH, pI, jf, pJ, pK, pL, pM, jg int32
	var eA, pN, jh, pO, eB, ji, pP, jj, eC, pQ, jk, jl, pR, jm, jn, pS int32
	var eD, pT, dw, pU, jo, jp, jq, jr, eE, pV, eF, js, pW, ck, pX, pY int32
	var jt, ju, jv, eG, jw, eH, pZ, eI, p0, eJ, p1, jx, jy, p2, eK, p3 int32
	var p4, jz, jA, p5, p6, jB, p7, p8, p9, qa, qb, jC, jD, jE, eL, jF int32
	var qc, qd, qe, qf, qg, qh, jG, qi, jH, qj, jI, qk, eM, ql, qm, qn int32
	var qo, eN, eO, jJ, jK, qp, eP, qq, cl, as, qr, qs, eQ, cm, qt, eR int32
	var jL, qu, qv, qw, eS, eT, jM, jN, qx, jO, jP, qy, jQ, qz, eU, qA int32
	var qB, qC, qD, eV, eW, jR, jS, qE, eX, jT, qF, jU, qG, eY, qH, qI int32
	var qJ, qK, eZ, e0, jV, jW, qL, e1, qM, qN, qO, qP, jX, qQ, jY, qR int32
	var e2, qS, qT, qU, qV, e3, e4, jZ, j0, qW, e5, e6, e7, qX, qY, j1 int32
	var j2, e8, dx, j3, qZ, q0, q1, e9, j4, q2, fa, q3, j5, j6, fb, j7 int32
	var j8, j9, q4, ka, q5, fc, at, q6, kb, q7, kc, q8, au, q9, ra, rb int32
	var kd, rc, ke, kf, kg, fd, kh, ki, kj, fe, ff, kk, rd, re, kl, rf int32
	var rg, km, kn, ko, rh, kp, kq, ri, rj, fg, fh, rk, fi, kr, rl, rm int32
	var ks, kt, ku, kv, rn, ro, rp, rq, rr, rs, kw, kx, ky, kz, rt, fj int32
	var kA, ru, rv, fk, kB, rw, bi, rx, ry, rz, cn, rA, kC, kD, rB, rC int32
	var dy, fl, dz, dA, rD, rE, rF, fm, kE, kF, fn, kG, rG, rH, kH, kI int32
	var kJ, rI, kK, kL, co, fo, rJ, kM, rK, rL, cp, dB, rM, bj, fp, kN int32
	var kO, kP, rN, fq, kQ, kR, fr, rO, fs, dC, rP, ft, kS, fu, kT, fv int32
	var kU, kV, kW, kX, kY, kZ, rQ, rR, k0, k1, k2, rS, rT, rU, rV, k3 int32
	var rW, k4, rX, fw, rY, rZ, r0, r1, fx, fy, k5, k6, r2, fz, r3, k7 int32
	var k8, r4, r5, r6, r7, r8, r9, k9, la, lb, sa, fA, fB, lc, sb, fC int32
	var sc, sd, ld, se, sf, le, lf, sg, lg, lh, li, lj, sh, si, sj, fD int32
	var sk, dD, sl, sm, dE, sn, lk, ll, so, sp, dF, lm, sq, sr, ss, st int32
	var su, sv, cq, ln, sw, lo, sx, fE, sy, sz, sA, sB, fF, fG, lp, lq int32
	var sC, fH, sD, lr, ls, lt, sE, sF, bk, sG, lu, lv int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lW, nF, n0, n1, n2, n5, n6, n7, n9, oa, ob, oc, oe, of, on, oo
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = oX, po, pp, pq, pT, qm, qn, qo, qu, qv, qw, qB, qC, qD, qI, qJ
	_, _, _, _, _, _, _, _, _, _, _ = qK, qT, qU, qV, rK, rZ, r0, r1, sz, sA, sB
	D = 0
	dn = 0
	lw = m.G0
	d = lw - 96
	m.G0 = d
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+88)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+80)) = D
	*(*int64)(unsafe.Add(a, uint64(d)+72)) = D
	*(*int64)(unsafe.Add(a, uint64(d)+64)) = D
	*(*int64)(unsafe.Add(a, uint64(d)+56)) = D
	*(*int64)(unsafe.Add(a, uint64(d)+48)) = D
	*(*int64)(unsafe.Add(a, uint64(d)+40)) = D
	*(*int64)(unsafe.Add(a, uint64(d)+32)) = D
	*(*int64)(unsafe.Add(a, uint64(d)+24)) = D
	if guarded && uint64(l0+168) >= m.MaxMem || !guarded && uint64(l0+168)|(m.MemSize.Load()-uint64(l0+168+2)) >= 1<<48 {
		panic(oob{})
	}
	hG = int32(*(*uint16)(unsafe.Add(a, uint64(l0+168))))
	*(*int32)(unsafe.Add(a, uint64(d)+20)) = dn
	d2 = hG & 65535
	if d2 == 22629 {
		goto aT
	}
	hH = dn
aU:
	if guarded && uint64(l1+2476) >= m.MaxMem || !guarded && uint64(l1+2476)|(m.MemSize.Load()-uint64(l1+2476+4)) >= 1<<48 {
		panic(oob{})
	}
	ah = *(*int32)(unsafe.Add(a, uint64(l1+2476)))
	hI = ah & 16384
	if hI != 0 {
		goto aV
	}
	d3 = 14
aW:
	if guarded && uint64(l1+2232) >= m.MaxMem || !guarded && uint64(l1+2232)|(m.MemSize.Load()-uint64(l1+2232+8)) >= 1<<48 {
		panic(oob{})
	}
	lx = *(*int64)(unsafe.Add(a, uint64(l1+2232)))
	if guarded && uint64(l0+112) >= m.MaxMem || !guarded && uint64(l0+112)|(m.MemSize.Load()-uint64(l0+112+4)) >= 1<<48 {
		panic(oob{})
	}
	op = *(*int32)(unsafe.Add(a, uint64(l0+112)))
	if guarded && uint64(l1+2224) >= m.MaxMem || !guarded && uint64(l1+2224)|(m.MemSize.Load()-uint64(l1+2224+8)) >= 1<<48 {
		panic(oob{})
	}
	cr = *(*int64)(unsafe.Add(a, uint64(l1+2224)))
	if guarded && uint64(cr+248) >= m.MaxMem || !guarded && uint64(cr+248)|(m.MemSize.Load()-uint64(cr+248+8)) >= 1<<48 {
		panic(oob{})
	}
	ly = *(*int64)(unsafe.Add(a, uint64(cr+248)))
	if base.B2i32(d2 != 43144)&base.B2i32(d2 != 129) == 0 {
		goto aX
	}
	hO = hG
	hP = d3
aY:
	if hO&65535 == 8 {
		goto aZ
	}
	hQ = 0
a0:
	d7 = hP
	hR = hQ
a1:
	N = l1 + 2176
	d8 = d7 + hR
	hS = *(*int32)(unsafe.Add(a, uint64(l0+112)))
	ow = *(*int32)(unsafe.Add(a, uint64(l0+116)))
	hT = hS - ow
	if uint32(d8) <= uint32(hT) {
		goto J
	}
	hU = 0
	if uint32(hS) < uint32(d8) {
		bk = hU
		goto d
	}
	m.StepsLeft = b - 1
	lA = Fn12081(m, l0, d8-hT)
	a = m.M
	b = m.StepsLeft
	if lA != 0 {
		goto J
	}
	bk = hU
d:
	dj = m.G1
	if guarded && uint64(dj+12) >= m.MaxMem || !guarded && uint64(dj+12)|(m.MemSize.Load()-uint64(dj+12+4)) >= 1<<48 {
		panic(oob{})
	}
	dk = int64(*(*uint32)(unsafe.Add(a, uint64(dj+12))))
	if guarded && uint64(dk<<3+12018992) >= m.MaxMem || !guarded && uint64(dk<<3+12018992)|(m.MemSize.Load()-uint64(dk<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	dl = *(*int64)(unsafe.Add(a, uint64(dk<<3+12018992)))
	if guarded && uint64(l1+144) >= m.MaxMem || !guarded && uint64(l1+144)|(m.MemSize.Load()-uint64(l1+144+8)) >= 1<<48 {
		panic(oob{})
	}
	dm = *(*int64)(unsafe.Add(a, uint64(l1+144)))
	hF = 0
	if guarded && uint64(dl+dm+40) >= m.MaxMem || !guarded && uint64(dl+dm+40)|(m.MemSize.Load()-uint64(dl+dm+40+8)) >= 1<<48 {
		panic(oob{})
	}
	oo = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(dl+dm+40))), base.Ui64(int64(1))))
	m.StepsLeft = b - 1
	Fn10696(m, N, bk, hF, 4, 0)
	a = m.M
	b = m.StepsLeft
	if l0 == hF {
		goto q
	}
	cg = l0 + 212
	if !guarded && uint64(cg)|(m.MemSize.Load()-uint64(cg+4)) >= 1<<48 {
		panic(oob{})
	}
	sG = *(*int32)(unsafe.Add(a, uint64(cg)))
	if sG == 1 {
		goto K
	}
	lu = 1
	lv = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(cg))), base.Ui32(lu)))
	if lv == lu {
		goto K
	}
	if 0 < lv {
		goto q
	}
	m.StepsLeft = b - 1
	Fn8760(m, cg, 3)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 96
	m.StepsLeft = b
	return
aT:
	hH = 14
	goto aU
aV:
	d3 = hH
	goto aW
aX:
	G = d + 92
	fI = m.G0
	av = fI - 16
	m.G0 = av
	d4 = int32(*(*uint16)(unsafe.Add(a, uint64(l0+120))))
	if d4 != 0 {
		goto a2
	}
	dG = 14
a3:
	hJ = 0
	hK = 0 + base.I32_wrap_i64(dG)
	if guarded {
		if uint64(fI)+uint64(_consts[102]) >= m.MaxMem {
			panic(oob{})
		}
	}
	d5 = hJ - hK
	do = hJ
	dH = dG + 4
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(av)|(m.MemSize.Load()-uint64(av+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(av)+12)) = 0
	hL = do + hK
	os = *(*int32)(unsafe.Add(a, uint64(l0+112)))
	ot = *(*int32)(unsafe.Add(a, uint64(l0+116)))
	if 4 <= d5+(os-ot) {
		goto a5
	}
	if l0 == 0 {
		goto L
	}
	fK = av + 12
	m.StepsLeft = b - 1
	ou = Fn12056(m, l0, hL, fK, 4)
	a = m.M
	b = m.StepsLeft
	if 0 <= ou {
		goto a6
	}
	fL = 0
a7:
	aw = fL
a8:
	if aw == 0 {
		goto L
	}
	if do != 28 {
		goto a9
	}
L:
	if !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(G))) = 0
M:
	m.G0 = av + 16
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+94)) >= 1<<48 {
		panic(oob{})
	}
	hN = int32(*(*uint16)(unsafe.Add(a, uint64(d)+92)))
	if hN == 0 {
		d7 = d3
		hR = dn
		goto a1
	}
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+96)) >= 1<<48 {
		panic(oob{})
	}
	ov = int32(*(*uint16)(unsafe.Add(a, uint64(d)+94)))
	hO = hN
	hP = ov
	goto aY
a2:
	if !(uint32(d4) <= 3) {
		dG = (base.I64_extend_i32_u(d4) + 4294967292) & 4294967295
		goto a3
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[123]) {
		panic(oob{})
	}
	oq = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	if oq == 0 {
		goto ba
	}
bb:
	if !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(G))) = 0
	goto M
ba:
	or = 1
	*(*uint8)(unsafe.Add(a, _consts[124])) = uint8(or)
	fJ = 0
	m.StepsLeft = b - 1
	Fn427(m, 835376, 7659, fJ, fJ)
	a = m.M
	b = m.StepsLeft
	goto bb
bc:
	if !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(G)+2)) = uint16(dH)
	*(*uint16)(unsafe.Add(a, uint64(G))) = uint16(d6)
	goto M
a9:
	if guarded && uint64(aw+2) >= m.MaxMem || !guarded && uint64(aw+2)|(m.MemSize.Load()-uint64(aw+2+2)) >= 1<<48 {
		panic(oob{})
	}
	d6 = int32(*(*uint16)(unsafe.Add(a, uint64(aw+2))))
	if base.B2i32(d6 != 43144)&base.B2i32(d6 != 129) == 0 {
		goto bd
	}
	goto bc
a5:
	if !guarded && uint64(l0+200)|(m.MemSize.Load()-uint64(l0+200+8)) >= 1<<48 {
		panic(oob{})
	}
	lz = *(*int64)(unsafe.Add(a, uint64(l0+200)))
	aw = lz + base.I64_extend_i32_s(hL)
	goto a8
a6:
	fL = fK
	goto a7
bd:
	hM = 4
	d5 = d5 - hM
	do = do + hM
	dH = dH + 4
	goto a4
aZ:
	hQ = 20
	goto a0
J:
	if !guarded && uint64(l0+200)|(m.MemSize.Load()-uint64(l0+200+8)) >= 1<<48 {
		panic(oob{})
	}
	lB = *(*int64)(unsafe.Add(a, uint64(l0+200)))
	fM = *(*int64)(unsafe.Add(a, uint64(l0+192)))
	hV = base.I32_wrap_i64(lB-fM) + d7
	*(*uint16)(unsafe.Add(a, uint64(l0+172))) = uint16(hV)
	if guarded && uint64(l0+88) >= m.MaxMem || !guarded && uint64(l0+88)|(m.MemSize.Load()-uint64(l0+88+8)) >= 1<<48 {
		panic(oob{})
	}
	lC = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	B = lC & -2
	if B == 0 {
		g = D
		goto i
	}
	if guarded && uint64(B+56) >= m.MaxMem || !guarded && uint64(B+56)|(m.MemSize.Load()-uint64(B+56+1)) >= 1<<48 {
		panic(oob{})
	}
	ox = int32(*(*uint8)(unsafe.Add(a, uint64(B+56))))
	if ox&128 == 0 {
		goto N
	}
	if !guarded && uint64(B+136)|(m.MemSize.Load()-uint64(B+136+4)) >= 1<<48 {
		panic(oob{})
	}
	oy = *(*int32)(unsafe.Add(a, uint64(B+136)))
	if oy != 0 {
		goto N
	}
	g = B + 144
i:
	q = base.I64_extend_i32_u(hV)&65535 + fM
	hW = 0
	hX = *(*int32)(unsafe.Add(a, uint64(l0+156)))
	if hX == hW {
		goto be
	}
	d9 = hW
bf:
	if l3 != 0 {
		hY = d9
		goto O
	}
	if g != 0 {
		goto bg
	}
bh:
	lt = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[125]) {
		panic(oob{})
	}
	sE = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	if sE != 0 {
		bk = lt
		goto d
	}
	sF = 1
	*(*uint8)(unsafe.Add(a, _consts[126])) = uint8(sF)
	*(*int64)(unsafe.Add(a, uint64(d))) = l1 + 256
	m.StepsLeft = b - 1
	Fn427(m, 678000, 2457, 678031, d)
	a = m.M
	b = m.StepsLeft
	bk = lt
	goto d
N:
	if !guarded && uint64(B+128)|(m.MemSize.Load()-uint64(B+128+8)) >= 1<<48 {
		panic(oob{})
	}
	ax = *(*int64)(unsafe.Add(a, uint64(B+128)))
	if ax == 0 {
		g = D
		goto i
	}
	if guarded && uint64(ax) >= m.MaxMem || !guarded && uint64(ax)|(m.MemSize.Load()-uint64(ax+2)) >= 1<<48 {
		panic(oob{})
	}
	oz = int32(*(*uint16)(unsafe.Add(a, uint64(ax))))
	switch oz - 2 {
	case 0, 2:
	default:
		g = D
		goto i
	}
	g = ax + 48
	goto i
r:
	iq = int32(*(*uint16)(unsafe.Add(a, uint64(l1+2462))))
	ir = int32(*(*uint16)(unsafe.Add(a, uint64(l1+2464))))
	if uint32(ir) <= uint32(iq) {
		goto bi
	}
	en = iq
	it = ir
bj:
	oW = int32(*(*uint16)(unsafe.Add(a, uint64(l0+129))))
	if oW&384 == 0 {
		goto bk
	}
bl:
	iv = *(*int32)(unsafe.Add(a, uint64(l0+144)))
	if iv == 0 {
		goto bm
	}
	es = iv
bn:
	if em != 0 {
		goto bo
	}
bp:
	m.StepsLeft = b - 1
	Fn10696(m, N, X, 0, 3, op)
	a = m.M
	b = m.StepsLeft
	goto b
bg:
	if guarded && uint64(g+60) >= m.MaxMem || !guarded && uint64(g+60)|(m.MemSize.Load()-uint64(g+60+2)) >= 1<<48 {
		panic(oob{})
	}
	im = int32(*(*uint16)(unsafe.Add(a, uint64(g+60))))
	if im == 0 {
		goto bq
	}
	in = im
br:
	if !guarded && uint64(g+89)|(m.MemSize.Load()-uint64(g+89+1)) >= 1<<48 {
		panic(oob{})
	}
	oS = int32(*(*uint8)(unsafe.Add(a, uint64(g+89))))
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	io = *(*int32)(unsafe.Add(a, uint64(g)+4))
	fW = g + 40
	lK = *(*int64)(unsafe.Add(a, uint64(fW)))
	if lK&4096 != 0 {
		goto bs
	}
	fX = d + 20
bt:
	ip = 0
	lL = *(*int64)(unsafe.Add(a, uint64(fW)))
	oU = int32(*(*uint8)(unsafe.Add(a, uint64(g+57))))
	oV = int32(*(*uint8)(unsafe.Add(a, uint64(g+56))))
	dr = ip
	dM = g + 72
	O = fX
	el = d9
	em = base.B2i32(oS&2 == ip)
	ds = oV
	X = io
	ch = in
	dt = oU
	du = base.I32_wrap_i64(lL) & 1
	E = g
	goto r
O:
	Z = 0
	*(*int64)(unsafe.Add(a, uint64(d)+80)) = Z
	*(*int64)(unsafe.Add(a, uint64(d)+72)) = Z
	*(*int64)(unsafe.Add(a, uint64(d)+64)) = Z
	*(*int64)(unsafe.Add(a, uint64(d)+56)) = Z
	*(*int64)(unsafe.Add(a, uint64(d)+48)) = Z
	*(*int64)(unsafe.Add(a, uint64(d)+40)) = Z
	*(*int64)(unsafe.Add(a, uint64(d)+32)) = Z
	*(*int64)(unsafe.Add(a, uint64(d)+24)) = Z
	if guarded && uint64(l3+4) >= m.MaxMem || !guarded && uint64(l3+4)|(m.MemSize.Load()-uint64(l3+4+4)) >= 1<<48 {
		panic(oob{})
	}
	ea = *(*int32)(unsafe.Add(a, uint64(l3+4)))
	if ea == 0 {
		goto bu
	}
	hZ = int32(*(*uint16)(unsafe.Add(a, uint64(l1+2420))))
	if !guarded && uint64(l3+28)|(m.MemSize.Load()-uint64(l3+28+2)) >= 1<<48 {
		panic(oob{})
	}
	h0 = int32(*(*uint16)(unsafe.Add(a, uint64(l3+28))))
	if h0 == 0 {
		goto bv
	}
	eb = h0
bw:
	if hZ&65535 == 2 {
		goto bx
	}
	lE = *(*int64)(unsafe.Add(a, uint64(l1+2436)))
	*(*int64)(unsafe.Add(a, uint64(d)+40)) = lE
	lF = *(*int64)(unsafe.Add(a, uint64(l1+2428)))
	*(*int64)(unsafe.Add(a, uint64(d)+32)) = lF
	lG = *(*int64)(unsafe.Add(a, uint64(l3+8)))
	*(*int64)(unsafe.Add(a, uint64(d)+48)) = lG
	lH = *(*int64)(unsafe.Add(a, uint64(l3+16)))
	*(*int64)(unsafe.Add(a, uint64(d)+56)) = lH
by:
	if !guarded && uint64(l3+32)|(m.MemSize.Load()-uint64(l3+32+4)) >= 1<<48 {
		panic(oob{})
	}
	h1 = *(*int32)(unsafe.Add(a, uint64(l3+32)))
	if !guarded && uint64(l3+36)|(m.MemSize.Load()-uint64(l3+36+4)) >= 1<<48 {
		panic(oob{})
	}
	h2 = *(*int32)(unsafe.Add(a, uint64(l3+36)))
	*(*int32)(unsafe.Add(a, uint64(d)+20)) = hX
	if ah&65536 != 0 {
		goto bz
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint64(l1+2467))))
	if h9 != 0 {
		bf = h9
		goto j
	}
	bf = base.B2i32(ea&240 == 224)
j:
	ia = int32(*(*uint8)(unsafe.Add(a, uint64(l1+2466))))
	if ia != 1 {
		bg = ia
		goto s
	}
	eg = int32(*(*uint16)(unsafe.Add(a, uint64(l0+168))))
	if base.B2i32(eg != 43144)&base.B2i32(eg != 129) != 0 {
		goto bA
	}
	I = d + 92
	fR = m.G0
	aA = fR - 16
	m.G0 = aA
	eh = int32(*(*uint16)(unsafe.Add(a, uint64(l0+120))))
	if eh != 0 {
		goto bB
	}
	dK = 14
bC:
	ib = 0
	ic = 0 + base.I32_wrap_i64(dK)
	if guarded {
		if uint64(fR)+uint64(_consts[102]) >= m.MaxMem {
			panic(oob{})
		}
	}
	ei = ib - ic
	dq = ib
	dL = dK + 4
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(aA)|(m.MemSize.Load()-uint64(aA+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aA)+12)) = 0
	id = dq + ic
	oM = *(*int32)(unsafe.Add(a, uint64(l0+112)))
	oN = *(*int32)(unsafe.Add(a, uint64(l0+116)))
	if 4 <= ei+(oM-oN) {
		goto bE
	}
	if l0 == 0 {
		goto P
	}
	fT = aA + 12
	m.StepsLeft = b - 1
	oO = Fn12056(m, l0, id, fT, 4)
	a = m.M
	b = m.StepsLeft
	if 0 <= oO {
		goto bF
	}
	fU = 0
bG:
	aB = fU
bH:
	if aB == 0 {
		goto P
	}
	if dq != 28 {
		goto bI
	}
P:
	if !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(I))) = 0
Q:
	m.G0 = aA + 16
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+94)) >= 1<<48 {
		panic(oob{})
	}
	oP = int32(*(*uint16)(unsafe.Add(a, uint64(d)+92)))
	ig = oP
bJ:
	ih = ig & 65535
	if ih != 56710 {
		goto bK
	}
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+2)) >= 1<<48 {
		panic(oob{})
	}
	ii = int32(*(*uint16)(unsafe.Add(a, uint64(q))))
	ij = 8
	bg = int32(uint32((ii<<(uint(ij)%32)|int32(uint32(ii)>>(uint(ij)%32)))&65520) >> 4)
s:
	if h1 != 0 {
		goto bL
	}
	ek = l2
bM:
	fV = l3 + 80
	ik = (base.B2i32(bg&255 == 0) | base.B2i32(g != 0)) & hY
	if hZ&65535 == 2 {
		goto bN
	}
	il = 0
	dr = h2
	dM = fV
	O = d + 20
	el = ik
	em = il
	ds = bg
	X = ek
	ch = eb
	dt = bf
	du = base.B2i32(ah&128 == il)
	E = d + 24
	goto r
bO:
	if l3 == 0 {
		goto bh
	}
	hY = 1
	goto O
be:
	if g == 0 {
		goto bO
	}
	if guarded && uint64(g+40) >= m.MaxMem || !guarded && uint64(g+40)|(m.MemSize.Load()-uint64(g+40+8)) >= 1<<48 {
		panic(oob{})
	}
	lD = *(*int64)(unsafe.Add(a, uint64(g+40)))
	d9 = base.B2i32(lD&8192 == 0)
	goto bf
bu:
	if l4 != 0 {
		m.StepsLeft = b - 1
		Fn10640(m, l0, N, N, l2, 1)
		a = m.M
		b = m.StepsLeft
		goto b
	}
	bk = 0
	goto d
bv:
	oA = int32(*(*uint16)(unsafe.Add(a, uint64(l1+2460))))
	eb = oA
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint64(d)+36)) = ea
	oB = *(*int32)(unsafe.Add(a, uint64(l1+2424)))
	*(*int32)(unsafe.Add(a, uint64(d)+32)) = oB
	goto by
bz:
	ec = int32(*(*uint16)(unsafe.Add(a, uint64(l0+168))))
	if base.B2i32(ec != 43144)&base.B2i32(ec != 129) != 0 {
		goto bP
	}
	H = d + 92
	fN = m.G0
	ay = fN - 16
	m.G0 = ay
	ed = int32(*(*uint16)(unsafe.Add(a, uint64(l0+120))))
	if ed != 0 {
		goto bQ
	}
	dI = 14
bR:
	h3 = 0
	h4 = 0 + base.I32_wrap_i64(dI)
	if guarded {
		if uint64(fN)+uint64(_consts[102]) >= m.MaxMem {
			panic(oob{})
		}
	}
	ee = h3 - h4
	dp = h3
	dJ = dI + 4
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(ay)|(m.MemSize.Load()-uint64(ay+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(ay)+12)) = 0
	h5 = dp + h4
	oE = *(*int32)(unsafe.Add(a, uint64(l0+112)))
	oF = *(*int32)(unsafe.Add(a, uint64(l0+116)))
	if 4 <= ee+(oE-oF) {
		goto bT
	}
	if l0 == 0 {
		goto R
	}
	fP = ay + 12
	m.StepsLeft = b - 1
	oG = Fn12056(m, l0, h5, fP, 4)
	a = m.M
	b = m.StepsLeft
	if 0 <= oG {
		goto bU
	}
	fQ = 0
bV:
	az = fQ
bW:
	if az == 0 {
		goto R
	}
	if dp != 28 {
		goto bX
	}
R:
	if !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(H))) = 0
S:
	m.G0 = ay + 16
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+94)) >= 1<<48 {
		panic(oob{})
	}
	oH = int32(*(*uint16)(unsafe.Add(a, uint64(d)+92)))
	h7 = oH
bY:
	h8 = h7 & 65535
	if h8 != 56710 {
		goto bZ
	}
	if guarded && uint64(q+7) >= m.MaxMem || !guarded && uint64(q+7)|(m.MemSize.Load()-uint64(q+7+1)) >= 1<<48 {
		panic(oob{})
	}
	oJ = int32(*(*uint8)(unsafe.Add(a, uint64(q+7))))
	bf = oJ
	goto j
bP:
	h7 = ec
	goto bY
bQ:
	if !(uint32(ed) <= 3) {
		dI = (base.I64_extend_i32_u(ed) + 4294967292) & 4294967295
		goto bR
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[123]) {
		panic(oob{})
	}
	oC = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	if oC == 0 {
		goto b0
	}
b1:
	if !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(H))) = 0
	goto S
b0:
	oD = 1
	*(*uint8)(unsafe.Add(a, _consts[124])) = uint8(oD)
	fO = 0
	m.StepsLeft = b - 1
	Fn427(m, 835376, 7659, fO, fO)
	a = m.M
	b = m.StepsLeft
	goto b1
b2:
	if !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(H)+2)) = uint16(dJ)
	*(*uint16)(unsafe.Add(a, uint64(H))) = uint16(ef)
	goto S
bX:
	if guarded && uint64(az+2) >= m.MaxMem || !guarded && uint64(az+2)|(m.MemSize.Load()-uint64(az+2+2)) >= 1<<48 {
		panic(oob{})
	}
	ef = int32(*(*uint16)(unsafe.Add(a, uint64(az+2))))
	if base.B2i32(ef != 43144)&base.B2i32(ef != 129) == 0 {
		goto b3
	}
	goto b2
bT:
	lI = *(*int64)(unsafe.Add(a, uint64(l0+200)))
	az = lI + base.I64_extend_i32_s(h5)
	goto bW
bU:
	fQ = fP
	goto bV
b3:
	h6 = 4
	ee = ee - h6
	dp = dp + h6
	dJ = dJ + 4
	goto bS
bZ:
	if h8 != 8 {
		bf = dn
		goto j
	}
	if guarded && uint64(q+8) >= m.MaxMem || !guarded && uint64(q+8)|(m.MemSize.Load()-uint64(q+8+1)) >= 1<<48 {
		panic(oob{})
	}
	oI = int32(*(*uint8)(unsafe.Add(a, uint64(q+8))))
	bf = oI
	goto j
bA:
	ig = eg
	goto bJ
bB:
	if !(uint32(eh) <= 3) {
		dK = (base.I64_extend_i32_u(eh) + 4294967292) & 4294967295
		goto bC
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[123]) {
		panic(oob{})
	}
	oK = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	if oK == 0 {
		goto b4
	}
b5:
	if !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(I))) = 0
	goto Q
b4:
	oL = 1
	*(*uint8)(unsafe.Add(a, _consts[124])) = uint8(oL)
	fS = 0
	m.StepsLeft = b - 1
	Fn427(m, 835376, 7659, fS, fS)
	a = m.M
	b = m.StepsLeft
	goto b5
b6:
	if !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(I)+2)) = uint16(dL)
	*(*uint16)(unsafe.Add(a, uint64(I))) = uint16(ej)
	goto Q
bI:
	if guarded && uint64(aB+2) >= m.MaxMem || !guarded && uint64(aB+2)|(m.MemSize.Load()-uint64(aB+2+2)) >= 1<<48 {
		panic(oob{})
	}
	ej = int32(*(*uint16)(unsafe.Add(a, uint64(aB+2))))
	if base.B2i32(ej != 43144)&base.B2i32(ej != 129) == 0 {
		goto b7
	}
	goto b6
bE:
	lJ = *(*int64)(unsafe.Add(a, uint64(l0+200)))
	aB = lJ + base.I64_extend_i32_s(id)
	goto bH
bF:
	fU = fT
	goto bG
b7:
	ie = 4
	ei = ei - ie
	dq = dq + ie
	dL = dL + 4
	goto bD
bK:
	if ih != 8 {
		bg = 0
		goto s
	}
	if guarded && uint64(q+1) >= m.MaxMem || !guarded && uint64(q+1)|(m.MemSize.Load()-uint64(q+1+1)) >= 1<<48 {
		panic(oob{})
	}
	oQ = int32(*(*uint8)(unsafe.Add(a, uint64(q+1))))
	bg = oQ
	goto s
bL:
	ek = h1
	goto bM
bN:
	dr = h2
	dM = fV
	O = d + 20
	el = ik
	em = 1
	ds = bg
	X = ek
	ch = eb
	dt = bf
	du = base.B2i32(ah&64 == 0)
	E = d + 24
	goto r
bq:
	oR = int32(*(*uint16)(unsafe.Add(a, uint64(l1+2460))))
	in = oR
	goto br
bs:
	oT = int32(*(*uint8)(unsafe.Add(a, uint64(g+88))))
	if uint32(oT) < 4 {
		bk = io
		goto d
	}
	fX = g + 96
	goto bt
bi:
	if guarded && uint64(l1+248) >= m.MaxMem || !guarded && uint64(l1+248)|(m.MemSize.Load()-uint64(l1+248+8)) >= 1<<48 {
		panic(oob{})
	}
	cs = *(*int64)(unsafe.Add(a, uint64(l1+248)))
	if guarded && uint64(cs+1476) >= m.MaxMem || !guarded && uint64(cs+1476)|(m.MemSize.Load()-uint64(cs+1476+4)) >= 1<<48 {
		panic(oob{})
	}
	is = *(*int32)(unsafe.Add(a, uint64(cs+1476)))
	en = is & 65535
	it = int32(uint32(is) >> 16)
	goto bj
bk:
	fY = 0
	lM = m.G0
	u = lM - 96
	m.G0 = u
	fZ = u + 8
	ci = 0
	base.MemoryFill64(m, fZ, ci, int64(80))
	m.StepsLeft = b - 1
	oX = Fn12201(m, fY, l0, 12088656, fZ, fY, ci, ci, ci, 2)
	a = m.M
	b = m.StepsLeft
	if !guarded && m.MemSize.Load() < uint64(_consts[127]) {
		panic(oob{})
	}
	oY = *(*int32)(unsafe.Add(a, _consts[128]))
	if oY <= ci {
		goto T
	}
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+96)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(u)+88)) = 0
	m.StepsLeft = b - 1
	oZ = Fn8755(m, 2325442, u+88)
	a = m.M
	b = m.StepsLeft
	if oZ == 0 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn9371(m, 12088560, 16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8756(m, 2325442, 2280796, u+88)
	a = m.M
	b = m.StepsLeft
T:
	m.StepsLeft = b - 1
	o0 = Fn12202(m, u+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint64(l0+144))) = o0
	f0 = l0 + 129
	o1 = int32(*(*uint16)(unsafe.Add(a, uint64(f0))))
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+48)) >= 1<<48 {
		panic(oob{})
	}
	o2 = *(*int32)(unsafe.Add(a, uint64(u)+44))
	o3 = *(*int32)(unsafe.Add(a, uint64(u)+20))
	if o2|o3 != 0 {
		goto b8
	}
	iu = 256
b9:
	o4 = o1&65151 | iu
	*(*uint16)(unsafe.Add(a, uint64(f0))) = uint16(o4)
	m.G0 = u + 96
	goto bl
b8:
	iu = 384
	goto b9
bm:
	e = *(*int64)(unsafe.Add(a, uint64(l0+200)))
	o5 = int32(*(*uint16)(unsafe.Add(a, uint64(l0+168))))
	j = 12 + o5 - 559038737
	switch int32(11) {
	case 0:
		iO = j
		dv = j
		iP = j
		goto U
	case 1:
		iL = j
		iM = j
		iN = j
		goto V
	case 2:
		iI = j
		iJ = j
		iK = j
		goto W
	case 3:
		iG = j
		iH = j
		goto X
	case 4:
		iE = j
		iF = j
		goto Y
	case 5:
		iC = j
		iD = j
		goto Z
	case 6:
		iA = j
		iB = j
		goto aa
	case 7:
		iz = j
		goto ab
	case 8:
		iy = j
		goto ac
	case 9:
		ix = j
		goto ad
	case 10:
		iw = j
		goto ae
	case 11:
		goto ca
	default:
		iT = j
	}
cb:
	es = iT
	goto bn
U:
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+1)) >= 1<<48 {
		panic(oob{})
	}
	ph = int32(*(*uint8)(unsafe.Add(a, uint64(e))))
	iQ = 14
	eo = dv ^ iP - base.I32_rotl(dv, iQ)
	ep = iO + ph ^ eo - base.I32_rotl(eo, int32(11))
	eq = ep ^ dv - base.I32_rotl(ep, int32(25))
	er = eq ^ eo - base.I32_rotl(eq, int32(16))
	iR = er ^ ep - base.I32_rotl(er, int32(4))
	iS = iR ^ eq - base.I32_rotl(iR, iQ)
	iT = iS ^ er - base.I32_rotl(iS, int32(24))
	goto cb
V:
	if guarded && uint64(e+1) >= m.MaxMem || !guarded && uint64(e+1)|(m.MemSize.Load()-uint64(e+1+1)) >= 1<<48 {
		panic(oob{})
	}
	pg = int32(*(*uint8)(unsafe.Add(a, uint64(e+1))))
	iO = pg<<8 + iL
	dv = iM
	iP = iN
	goto U
W:
	if guarded && uint64(e+2) >= m.MaxMem || !guarded && uint64(e+2)|(m.MemSize.Load()-uint64(e+2+1)) >= 1<<48 {
		panic(oob{})
	}
	pf = int32(*(*uint8)(unsafe.Add(a, uint64(e+2))))
	iL = pf<<16 + iI
	iM = iJ
	iN = iK
	goto V
X:
	if guarded && uint64(e+3) >= m.MaxMem || !guarded && uint64(e+3)|(m.MemSize.Load()-uint64(e+3+1)) >= 1<<48 {
		panic(oob{})
	}
	pe = int32(*(*uint8)(unsafe.Add(a, uint64(e+3))))
	iI = pe<<24 + j
	iJ = iG
	iK = iH
	goto W
Y:
	if guarded && uint64(e+4) >= m.MaxMem || !guarded && uint64(e+4)|(m.MemSize.Load()-uint64(e+4+1)) >= 1<<48 {
		panic(oob{})
	}
	pd = int32(*(*uint8)(unsafe.Add(a, uint64(e+4))))
	iG = iE + pd
	iH = iF
	goto X
Z:
	if guarded && uint64(e+5) >= m.MaxMem || !guarded && uint64(e+5)|(m.MemSize.Load()-uint64(e+5+1)) >= 1<<48 {
		panic(oob{})
	}
	pc = int32(*(*uint8)(unsafe.Add(a, uint64(e+5))))
	iE = pc<<8 + iC
	iF = iD
	goto Y
aa:
	if guarded && uint64(e+6) >= m.MaxMem || !guarded && uint64(e+6)|(m.MemSize.Load()-uint64(e+6+1)) >= 1<<48 {
		panic(oob{})
	}
	pb = int32(*(*uint8)(unsafe.Add(a, uint64(e+6))))
	iC = pb<<16 + iA
	iD = iB
	goto Z
ab:
	if guarded && uint64(e+7) >= m.MaxMem || !guarded && uint64(e+7)|(m.MemSize.Load()-uint64(e+7+1)) >= 1<<48 {
		panic(oob{})
	}
	pa = int32(*(*uint8)(unsafe.Add(a, uint64(e+7))))
	iA = pa<<24 + j
	iB = iz
	goto aa
ac:
	if guarded && uint64(e+8) >= m.MaxMem || !guarded && uint64(e+8)|(m.MemSize.Load()-uint64(e+8+1)) >= 1<<48 {
		panic(oob{})
	}
	o9 = int32(*(*uint8)(unsafe.Add(a, uint64(e+8))))
	iz = iy + o9
	goto ab
ad:
	if guarded && uint64(e+9) >= m.MaxMem || !guarded && uint64(e+9)|(m.MemSize.Load()-uint64(e+9+1)) >= 1<<48 {
		panic(oob{})
	}
	o8 = int32(*(*uint8)(unsafe.Add(a, uint64(e+9))))
	iy = o8<<8 + ix
	goto ac
ae:
	if guarded && uint64(e+10) >= m.MaxMem || !guarded && uint64(e+10)|(m.MemSize.Load()-uint64(e+10+1)) >= 1<<48 {
		panic(oob{})
	}
	o7 = int32(*(*uint8)(unsafe.Add(a, uint64(e+10))))
	ix = o7<<16 + iw
	goto ad
ca:
	if guarded && uint64(e+11) >= m.MaxMem || !guarded && uint64(e+11)|(m.MemSize.Load()-uint64(e+11+1)) >= 1<<48 {
		panic(oob{})
	}
	o6 = int32(*(*uint8)(unsafe.Add(a, uint64(e+11))))
	iw = o6<<24 + j
	goto ae
k:
	if n == 0 {
		goto t
	}
	cb = n - -64
	ln = 1
	if guarded && uint64(cb) >= m.MaxMem || !guarded && uint64(cb)|(m.MemSize.Load()-uint64(cb+4)) >= 1<<48 {
		panic(oob{})
	}
	sw = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(cb))), base.Ui32(ln)))
	lo = sw - ln
	if 0 <= lo {
		goto t
	}
	m.StepsLeft = b - 1
	sx = Fn8765(m, cb, lo)
	a = m.M
	b = m.StepsLeft
	if sx == 0 {
		goto t
	}
	if guarded && uint64(n+56) >= m.MaxMem || !guarded && uint64(n+56)|(m.MemSize.Load()-uint64(n+56+2)) >= 1<<48 {
		panic(oob{})
	}
	fE = int32(*(*uint16)(unsafe.Add(a, uint64(n+56))))
	if fE&128 == 0 {
		fH = fE
		goto af
	}
	if !guarded && uint64(n+136)|(m.MemSize.Load()-uint64(n+136+4)) >= 1<<48 {
		panic(oob{})
	}
	sy = *(*int32)(unsafe.Add(a, uint64(n+136)))
	if sy != 0 {
		fH = fE
		goto af
	}
	hB = 0
	di = n + 216
	if !guarded && uint64(di)|(m.MemSize.Load()-uint64(di+8)) >= 1<<48 {
		panic(oob{})
	}
	og = *(*int64)(unsafe.Add(a, uint64(di)))
	if og == hB {
		goto ag
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[129]) {
		panic(oob{})
	}
	oh = *(*int64)(unsafe.Add(a, _consts[5]))
	if !guarded && uint64(n+224)|(m.MemSize.Load()-uint64(n+224+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(n+224))) = oh
	hC = hB
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oi = int64(*(*uint16)(unsafe.Add(a, _consts[130])))
	bc = oi & (int64(-1) << (uint(hC) % 64))
	if bc == 0 {
		goto ag
	}
	sz = base.B2i32(bc&255 == 0)
	if bc&255 == 0 {
		goto cd
	}
	bd = bc
ce:
	sA = base.B2i32(bd&15 == 0)
	if bd&15 == 0 {
		goto cf
	}
	be = bd
cg:
	sB = base.B2i32(be&3 == 0)
	if be&3 == 0 {
		goto ch
	}
	hD = be
ci:
	if bc&255 == 0 {
		goto cj
	}
	fF = 0
ck:
	if bd&15 == 0 {
		goto cl
	}
	fG = fF
cm:
	if be&3 == 0 {
		goto cn
	}
	lp = fG
co:
	lq = base.I32_wrap_i64(hD)&1 | lp ^ 1
	cc = base.I64_extend_i32_u(lq)
	if guarded && uint64(cc<<3+12018992) >= m.MaxMem || !guarded && uint64(cc<<3+12018992)|(m.MemSize.Load()-uint64(cc<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	oj = *(*int64)(unsafe.Add(a, uint64(cc<<3+12018992)))
	ok = *(*int64)(unsafe.Add(a, uint64(di)))
	cd = oj + ok
	if guarded && uint64(cd+16) >= m.MaxMem || !guarded && uint64(cd+16)|(m.MemSize.Load()-uint64(cd+16+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(cd+16))) = 0
	ce = cd + 8
	if guarded && uint64(ce) >= m.MaxMem || !guarded && uint64(ce)|(m.MemSize.Load()-uint64(ce+8)) >= 1<<48 {
		panic(oob{})
	}
	ol = *(*int64)(unsafe.Add(a, uint64(ce)))
	*(*int64)(unsafe.Add(a, uint64(ce))) = 0
	m.StepsLeft = b - 1
	Fn12418(m, ol)
	a = m.M
	b = m.StepsLeft
	if uint32(lq) < 15 {
		hC = cc + 1
		goto cc
	}
ag:
	sC = int32(*(*uint16)(unsafe.Add(a, uint64(n+56))))
	fH = sC
af:
	if fH&8 == 0 {
		goto cp
	}
cq:
	m.StepsLeft = b - 1
	Fn1759(m, n+80, 6198)
	a = m.M
	b = m.StepsLeft
t:
	hE = 0
	if guarded && uint64(l1+560) >= m.MaxMem || !guarded && uint64(l1+560)|(m.MemSize.Load()-uint64(l1+560+8)) >= 1<<48 {
		panic(oob{})
	}
	on = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(l1+560))), base.Ui64(int64(1))))
	m.StepsLeft = b - 1
	Fn10696(m, N, X, hE, 5, 0)
	a = m.M
	b = m.StepsLeft
	if l0 == hE {
		goto u
	}
	cf = l0 + 212
	if !guarded && uint64(cf)|(m.MemSize.Load()-uint64(cf+4)) >= 1<<48 {
		panic(oob{})
	}
	sD = *(*int32)(unsafe.Add(a, uint64(cf)))
	if sD == 1 {
		goto ah
	}
	lr = 1
	ls = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(cf))), base.Ui32(lr)))
	if ls == lr {
		goto ah
	}
	if 0 < ls {
		goto u
	}
	m.StepsLeft = b - 1
	Fn8760(m, cf, 3)
	a = m.M
	b = m.StepsLeft
cr:
	goto b
l:
	if cq != -101 {
		goto cs
	}
	if guarded && uint64(l1+656) >= m.MaxMem || !guarded && uint64(l1+656)|(m.MemSize.Load()-uint64(l1+656+8)) >= 1<<48 {
		panic(oob{})
	}
	of = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(l1+656))), base.Ui64(int64(1))))
	n = bb
	goto k
bo:
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+96)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d)+92)) = 0
	dN = 0
	if guarded && uint64(l1+2216) >= m.MaxMem || !guarded && uint64(l1+2216)|(m.MemSize.Load()-uint64(l1+2216+8)) >= 1<<48 {
		panic(oob{})
	}
	P = *(*int64)(unsafe.Add(a, uint64(l1+2216)))
	if P == dN {
		n = dN
		goto k
	}
	iU = en + base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(es<<16^es)*base.I64_extend_i32_u(it-en+1))>>32))
	iV = 8
	iW = iU<<(uint(iV)%32) | int32(uint32(iU&65280)>>(uint(iV)%32))
	if dr == 0 {
		goto ct
	}
	et = dr
cu:
	lN = *(*int64)(unsafe.Add(a, uint64(l1+2232)))
	iX = 65535
	if el != 0 {
		goto cv
	}
	f1 = 0
cw:
	m.StepsLeft = b - 1
	c = Fn14760(m, l0, l1, lN, et, d+92, E, iW&iX, ch&iX, ds&255, f1)
	a = m.M
	b = m.StepsLeft
	if 18446744073709547521 <= uint64(c) {
		goto cx
	}
	if g == 0 {
		goto cy
	}
	if guarded && uint64(g+40) >= m.MaxMem || !guarded && uint64(g+40)|(m.MemSize.Load()-uint64(g+40+8)) >= 1<<48 {
		panic(oob{})
	}
	lX = *(*int64)(unsafe.Add(a, uint64(g+40)))
	bh = int32(uint32(base.I32_wrap_i64(lX))>>2) & 64
e:
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	lY = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(c+8) >= m.MaxMem || !guarded && uint64(c+8)|(m.MemSize.Load()-uint64(c+8+8)) >= 1<<48 {
		panic(oob{})
	}
	cB = *(*int64)(unsafe.Add(a, uint64(c+8)))
	if guarded && uint64(cB+32) >= m.MaxMem || !guarded && uint64(cB+32)|(m.MemSize.Load()-uint64(cB+32+8)) >= 1<<48 {
		panic(oob{})
	}
	lZ = *(*int64)(unsafe.Add(a, uint64(cB+32)))
	m.StepsLeft = b - 1
	pB = m.T0[lZ].(func(*base.Module, int64) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	if hI != 0 {
		goto cz
	}
	ja = 50
cA:
	ar = pB - ja
	bq = *(*int64)(unsafe.Add(a, uint64(l0+192)))
	cC = int64(*(*uint32)(unsafe.Add(a, uint64(l0+184))))
	if guarded && uint64(bq+cC+4) >= m.MaxMem || !guarded && uint64(bq+cC+4)|(m.MemSize.Load()-uint64(bq+cC+4+2)) >= 1<<48 {
		panic(oob{})
	}
	pC = int32(*(*uint16)(unsafe.Add(a, uint64(bq+cC+4))))
	if pC != 0 {
		goto cB
	}
	gc = bq
cC:
	pK = *(*int32)(unsafe.Add(a, uint64(l0+112)))
	l7 = *(*int64)(unsafe.Add(a, uint64(l0+200)))
	l8 = int64(*(*uint16)(unsafe.Add(a, uint64(l0+172))))
	if uint32(ar) < uint32(pK+base.I32_wrap_i64(l7-(gc+l8))) {
		goto ai
	}
	as = 0
v:
	if as < 0 {
		goto cD
	}
	if as != 0 {
		goto cE
	}
	nk = *(*int64)(unsafe.Add(a, uint64(l0+192)))
	nl = int64(*(*uint16)(unsafe.Add(a, uint64(l0+172))))
	ad = nk + nl
	nm = m.G0
	al = nm - 16
	m.G0 = al
	e6 = int32(*(*uint16)(unsafe.Add(a, uint64(l0+168))))
	if base.B2i32(e6 != 43144)&base.B2i32(e6 != 129) == 0 {
		goto cF
	}
	fa = e6
cG:
	if fa != 56710 {
		goto cH
	}
	if guarded && uint64(ad) >= m.MaxMem || !guarded && uint64(ad)|(m.MemSize.Load()-uint64(ad+2)) >= 1<<48 {
		panic(oob{})
	}
	j5 = int32(*(*uint16)(unsafe.Add(a, uint64(ad))))
	j6 = 8
	fb = int32(uint32((j5<<(uint(j6)%32)|int32(uint32(j5)>>(uint(j6)%32)))&65520) >> 4)
aj:
	m.G0 = al + 16
	j7 = 3
	j8 = fb & j7
	if j8 == j7 {
		goto cI
	}
	j9 = j8
cJ:
	q4 = ds&255&252 | j9
	if dt&255 != 0 {
		fc = dt
		goto ak
	}
	if !guarded && uint64(c+16)|(m.MemSize.Load()-uint64(c+16+8)) >= 1<<48 {
		panic(oob{})
	}
	cT = *(*int64)(unsafe.Add(a, uint64(c+16)))
	if guarded && uint64(cT&-4+36) >= m.MaxMem || !guarded && uint64(cT&-4+36)|(m.MemSize.Load()-uint64(cT&-4+36+4)) >= 1<<48 {
		panic(oob{})
	}
	ka = *(*int32)(unsafe.Add(a, uint64(cT&-4+36)))
	if ka != 0 {
		fc = ka
		goto ak
	}
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	cU = *(*int64)(unsafe.Add(a, uint64(c)))
	if guarded && uint64(cU+248) >= m.MaxMem || !guarded && uint64(cU+248)|(m.MemSize.Load()-uint64(cU+248+8)) >= 1<<48 {
		panic(oob{})
	}
	cV = *(*int64)(unsafe.Add(a, uint64(cU+248)))
	if guarded && uint64(cV+1488) >= m.MaxMem || !guarded && uint64(cV+1488)|(m.MemSize.Load()-uint64(cV+1488+1)) >= 1<<48 {
		panic(oob{})
	}
	q5 = int32(*(*uint8)(unsafe.Add(a, uint64(cV+1488))))
	fc = q5
ak:
	if du != 0 {
		goto cK
	}
	at = 1024
cL:
	if ah&512 == 0 {
		au = at
		goto f
	}
	q6 = int32(*(*uint8)(unsafe.Add(a, uint64(l0+128))))
	kb = 96
	if q6&kb != kb {
		au = at
		goto f
	}
	q7 = int32(*(*uint16)(unsafe.Add(a, uint64(l0+132))))
	no = *(*int64)(unsafe.Add(a, uint64(l0+192)))
	np = *(*int64)(unsafe.Add(a, uint64(l0+200)))
	kc = q7 + base.I32_wrap_i64(no-np)
	if 254 < kc {
		au = at
		goto f
	}
	if kc&1 != 0 {
		au = at
		goto f
	}
	q8 = int32(*(*uint16)(unsafe.Add(a, uint64(l0+134))))
	switch q8 - 6 {
	case 0, 10:
		goto cM
	default:
		au = at
	}
f:
	am = 60
	if !guarded && uint64(c+am)|(m.MemSize.Load()-uint64(c+am+2)) >= 1<<48 {
		panic(oob{})
	}
	q9 = int32(*(*uint16)(unsafe.Add(a, uint64(c+am))))
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	ae = *(*int64)(unsafe.Add(a, uint64(c)))
	if guarded && uint64(ae+164) >= m.MaxMem || !guarded && uint64(ae+164)|(m.MemSize.Load()-uint64(ae+164+2)) >= 1<<48 {
		panic(oob{})
	}
	ra = int32(*(*uint16)(unsafe.Add(a, uint64(ae+164))))
	if guarded && uint64(ae+am) >= m.MaxMem || !guarded && uint64(ae+am)|(m.MemSize.Load()-uint64(ae+am+2)) >= 1<<48 {
		panic(oob{})
	}
	rb = int32(*(*uint16)(unsafe.Add(a, uint64(ae+am))))
	kd = q9 + (ra+rb)&131056 + 52
	a2 = *(*int64)(unsafe.Add(a, uint64(l0+192)))
	rc = int32(*(*uint8)(unsafe.Add(a, uint64(l0+126))))
	if rc&1 != 0 {
		goto cN
	}
	kf = 0
cO:
	nq = *(*int64)(unsafe.Add(a, uint64(l0+200)))
	kg = kd - base.I32_wrap_i64(nq-a2)
	if uint32(kg) <= uint32(kd) {
		goto cP
	}
	fd = 0
cQ:
	if kf|fd != 0 {
		goto cR
	}
	gV = a2
cS:
	ns = int64(*(*uint32)(unsafe.Add(a, uint64(l0+184))))
	bR = gV + ns + 24
	if guarded && uint64(bR) >= m.MaxMem || !guarded && uint64(bR)|(m.MemSize.Load()-uint64(bR+4)) >= 1<<48 {
		panic(oob{})
	}
	ki = *(*int32)(unsafe.Add(a, uint64(bR)))
	kj = ki & 4096
	if kj != 0 {
		goto cT
	}
cU:
	fe = 0
	gW = l0 + 129
	ff = int32(*(*uint16)(unsafe.Add(a, uint64(gW))))
	if ff&1024 == fe {
		goto cV
	}
	kl = ff
cW:
	dU = *(*int64)(unsafe.Add(a, uint64(l0+192)))
	dV = int64(*(*uint32)(unsafe.Add(a, uint64(l0+184))))
	an = dU + dV
	if guarded && uint64(an+4) >= m.MaxMem || !guarded && uint64(an+4)|(m.MemSize.Load()-uint64(an+4+2)) >= 1<<48 {
		panic(oob{})
	}
	rf = int32(*(*uint16)(unsafe.Add(a, uint64(an+4))))
	if rf != 0 {
		goto cX
	}
	gX = l0 + 128
	kp = int32(*(*uint8)(unsafe.Add(a, uint64(gX))))
	kq = 96
	if kp&kq == kq {
		fg = fe
		goto al
	}
	ri = kl & 64511
	*(*uint16)(unsafe.Add(a, uint64(l0+129))) = uint16(ri)
	rj = kp & 159
	*(*uint8)(unsafe.Add(a, uint64(gX))) = uint8(rj)
	fg = fe
al:
	fh = fg
cY:
	if fh != 0 {
		dy = fh
		goto w
	}
	dY = l0 + 200
	l = *(*int64)(unsafe.Add(a, uint64(dY)))
	K = l - 8
	*(*int64)(unsafe.Add(a, uint64(dY))) = K
	gY = l0 + 112
	rk = *(*int32)(unsafe.Add(a, uint64(gY)))
	fi = 8
	*(*int32)(unsafe.Add(a, uint64(gY))) = rk + fi
	bT = l - 4
	kr = int32(uint32(X) >> (uint(fi) % 32))
	if guarded && uint64(bT) >= m.MaxMem || !guarded && uint64(bT)|(m.MemSize.Load()-uint64(bT+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(bT))) = kr
	if guarded && uint64(K) >= m.MaxMem || !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(K))) = fi
	if au&8192 == 0 {
		goto am
	}
	rl = int32(*(*uint16)(unsafe.Add(a, uint64(l0+134))))
	rm = int32(*(*uint16)(unsafe.Add(a, uint64(l0+132))))
	gZ = l0 + 192
	nv = *(*int64)(unsafe.Add(a, uint64(gZ)))
	nw = *(*int64)(unsafe.Add(a, uint64(dY)))
	*(*int32)(unsafe.Add(a, uint64(K))) = 8200
	ks = 8
	kt = int32(uint32(rm+base.I32_wrap_i64(nv-nw)-ks) >> 1)
	ku = base.I32_rotr(kt&16711935, ks) | base.I32_rotr(kt, int32(24))&16711807
	if rl == 6 {
		goto cZ
	}
	kv = ku
c0:
	*(*int32)(unsafe.Add(a, uint64(bT))) = kv | kr
	cX = *(*int64)(unsafe.Add(a, uint64(gZ)))
	cY = int64(*(*uint32)(unsafe.Add(a, uint64(l0+184))))
	if guarded && uint64(cX+cY+4) >= m.MaxMem || !guarded && uint64(cX+cY+4)|(m.MemSize.Load()-uint64(cX+cY+4+2)) >= 1<<48 {
		panic(oob{})
	}
	rn = int32(*(*uint16)(unsafe.Add(a, uint64(cX+cY+4))))
	if rn != 0 {
		goto am
	}
	g0 = l0 + 128
	ro = int32(*(*uint8)(unsafe.Add(a, uint64(g0))))
	rp = ro & 159
	*(*uint8)(unsafe.Add(a, uint64(g0))) = uint8(rp)
	g1 = l0 + 129
	rq = int32(*(*uint16)(unsafe.Add(a, uint64(g1))))
	rr = rq & 64511
	*(*uint16)(unsafe.Add(a, uint64(g1))) = uint16(rr)
am:
	if ah&2048 == 0 {
		goto an
	}
	if guarded && uint64(O) >= m.MaxMem || !guarded && uint64(O)|(m.MemSize.Load()-uint64(O+4)) >= 1<<48 {
		panic(oob{})
	}
	rs = *(*int32)(unsafe.Add(a, uint64(O)))
	if rs == 0 {
		goto an
	}
	kw = *(*int32)(unsafe.Add(a, uint64(K)))
	*(*int32)(unsafe.Add(a, uint64(K))) = kw | 128
	kx = int32(uint32(kw) >> 8)
	ky = *(*int32)(unsafe.Add(a, uint64(O)))
	if ky&4194304 != 0 {
		goto c1
	}
	fj = ky
	kA = kx
c2:
	if fj&524288 != 0 {
		goto c3
	}
	fk = fj
c4:
	kB = 8
	rw = fk<<(uint(kB)%32) | int32(uint32(fk&65280)>>(uint(kB)%32))
	if guarded && uint64(l-6) >= m.MaxMem || !guarded && uint64(l-6)|(m.MemSize.Load()-uint64(l-6+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l-6))) = uint16(rw)
an:
	if ah&16384 != 0 {
		goto c5
	}
	kC = 22629
c6:
	kD = 0
	if kj != 0 {
		dy = kD
		goto w
	}
	*(*uint16)(unsafe.Add(a, uint64(l0+160))) = uint16(kC)
	g2 = l0 + 129
	rB = int32(*(*uint16)(unsafe.Add(a, uint64(g2))))
	rC = rB & 65471
	*(*uint16)(unsafe.Add(a, uint64(g2))) = uint16(rC)
	dy = kD
w:
	fl = dy
c7:
	if fl < 0 {
		goto c8
	}
	if guarded && uint64(P+16) >= m.MaxMem || !guarded && uint64(P+16)|(m.MemSize.Load()-uint64(P+16+8)) >= 1<<48 {
		panic(oob{})
	}
	nx = *(*int64)(unsafe.Add(a, uint64(P+16)))
	dz = *(*int32)(unsafe.Add(a, uint64(d)+92))
	if guarded && uint64(E+12) >= m.MaxMem || !guarded && uint64(E+12)|(m.MemSize.Load()-uint64(E+12+4)) >= 1<<48 {
		panic(oob{})
	}
	dA = *(*int32)(unsafe.Add(a, uint64(E+12)))
	rD = fc & 255
	rE = int32(uint32(ah)>>10) & 1024
	g3 = l0 + 200
	ny = *(*int64)(unsafe.Add(a, uint64(g3)))
	g4 = ny - 8
	*(*int64)(unsafe.Add(a, uint64(g3))) = g4
	cZ = l0 + 112
	rF = *(*int32)(unsafe.Add(a, uint64(cZ)))
	*(*int32)(unsafe.Add(a, uint64(cZ))) = rF + 8
	g5 = *(*int64)(unsafe.Add(a, uint64(l0+192)))
	g6 = g4 - g5
	*(*uint16)(unsafe.Add(a, uint64(l0+170))) = uint16(g6)
	L = g5 + g6&65535
	if guarded && uint64(L) >= m.MaxMem || !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(L))) = uint16(iW)
	if !guarded && uint64(L+2)|(m.MemSize.Load()-uint64(L+2+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(L+2))) = uint16(ch)
	fm = *(*int32)(unsafe.Add(a, uint64(cZ)))
	if uint32(fm) <= 65535 {
		goto c9
	}
	kF = 0
da:
	if !guarded && uint64(L+4)|(m.MemSize.Load()-uint64(L+4+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(L+4))) = uint16(kF)
	g7 = 0
	if guarded && uint64(l0+52) >= m.MaxMem || !guarded && uint64(l0+52)|(m.MemSize.Load()-uint64(l0+52+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+52))) = g7
	if guarded && uint64(l0+44) >= m.MaxMem || !guarded && uint64(l0+44)|(m.MemSize.Load()-uint64(l0+44+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+44))) = g7
	fn = *(*int32)(unsafe.Add(a, uint64(cZ)))
	bU = *(*int64)(unsafe.Add(a, uint64(l0+192)))
	kG = int32(*(*uint16)(unsafe.Add(a, uint64(l0+170))))
	A = bU + base.I64_extend_i32_u(kG)&65535
	if du == 0 {
		goto db
	}
	c0 = int64(*(*uint32)(unsafe.Add(a, uint64(l0+184))))
	if guarded && uint64(bU+c0+4) >= m.MaxMem || !guarded && uint64(bU+c0+4)|(m.MemSize.Load()-uint64(bU+c0+4+2)) >= 1<<48 {
		panic(oob{})
	}
	rH = int32(*(*uint16)(unsafe.Add(a, uint64(bU+c0+4))))
	if rH != 0 {
		goto dc
	}
	hb = l0 + 128
	kK = int32(*(*uint8)(unsafe.Add(a, uint64(hb))))
	kL = 96
	if kK&kL == kL {
		goto dd
	}
	rQ = 6
	*(*uint16)(unsafe.Add(a, uint64(l0+134))) = uint16(rQ)
	*(*uint16)(unsafe.Add(a, uint64(l0+132))) = uint16(kG)
	rR = kK | 96
	*(*uint8)(unsafe.Add(a, uint64(hb))) = uint8(rR)
	hg = base.I64_extend_i32_u((fn+17)<<8) + (base.I64_extend_i32_u(int32(0)) + (base.I64_extend_i32_u(dA) + base.I64_extend_i32_u(dz)))
	hh = 32
	hi = hg&4294967295 + int64(uint64(hg)>>(uint(hh)%64))
	k0 = base.I32_wrap_i64(int64(uint64(hi)>>(uint(hh)%64)) + hi)
	k1 = -1
	k2 = 16
	rS = int32(uint32(k0^k1-base.I32_rotl(k0, k2)^k1) >> (uint(k2) % 32))
	if guarded && uint64(A+6) >= m.MaxMem || !guarded && uint64(A+6)|(m.MemSize.Load()-uint64(A+6+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(A+6))) = uint16(rS)
x:
	nz = m.G0
	v = nz - 32
	m.G0 = v
	nA = int64(*(*uint16)(unsafe.Add(a, uint64(l0+164))))
	nB = *(*int64)(unsafe.Add(a, uint64(l0+192)))
	nC = *(*int64)(unsafe.Add(a, uint64(l0+200)))
	rT = *(*int32)(unsafe.Add(a, uint64(l0+112)))
	if guarded && uint64(l0+16) >= m.MaxMem || !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(l0+16)))
	c2 = *(*int64)(unsafe.Add(a, uint64(c)))
	if guarded && uint64(c2+248) >= m.MaxMem || !guarded && uint64(c2+248)|(m.MemSize.Load()-uint64(c2+248+8)) >= 1<<48 {
		panic(oob{})
	}
	a4 = *(*int64)(unsafe.Add(a, uint64(c2+248)))
	c3 = m.G1
	b0 = c3 + 12
	if guarded && uint64(b0) >= m.MaxMem || !guarded && uint64(b0)|(m.MemSize.Load()-uint64(b0+4)) >= 1<<48 {
		panic(oob{})
	}
	c4 = int64(*(*uint32)(unsafe.Add(a, uint64(b0))))
	if guarded && uint64(c4<<3+12018992) >= m.MaxMem || !guarded && uint64(c4<<3+12018992)|(m.MemSize.Load()-uint64(c4<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	c5 = *(*int64)(unsafe.Add(a, uint64(c4<<3+12018992)))
	if guarded && uint64(c5+123424) >= m.MaxMem || !guarded && uint64(c5+123424)|(m.MemSize.Load()-uint64(c5+123424+2)) >= 1<<48 {
		panic(oob{})
	}
	rU = int32(*(*uint16)(unsafe.Add(a, uint64(c5+123424))))
	if 6 <= uint32(rU) {
		goto de
	}
	c8 = int64(*(*uint32)(unsafe.Add(a, uint64(b0))))
	if guarded && uint64(c8<<3+12018992) >= m.MaxMem || !guarded && uint64(c8<<3+12018992)|(m.MemSize.Load()-uint64(c8<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	nN = *(*int64)(unsafe.Add(a, uint64(c8<<3+12018992)))
	b6 = nN + 123424
	if guarded && uint64(b6) >= m.MaxMem || !guarded && uint64(b6)|(m.MemSize.Load()-uint64(b6+2)) >= 1<<48 {
		panic(oob{})
	}
	r4 = int32(*(*uint16)(unsafe.Add(a, uint64(b6))))
	r5 = r4 + 1
	*(*uint16)(unsafe.Add(a, uint64(b6))) = uint16(r5)
	*(*int32)(unsafe.Add(a, uint64(l0+140))) = 0
	hn = l0 + 128
	r6 = int32(*(*uint8)(unsafe.Add(a, uint64(hn))))
	r7 = r6 & 240
	*(*uint8)(unsafe.Add(a, uint64(hn))) = uint8(r7)
	d0 = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	if d0 != 0 {
		goto df
	}
dg:
	ho = l0 + 127
	r8 = int32(*(*uint8)(unsafe.Add(a, uint64(ho))))
	if r8 != 0 {
		goto dh
	}
di:
	hp = l0 + 104
	nP = *(*int64)(unsafe.Add(a, uint64(hp)))
	ap = nP & -8
	if ap == 0 {
		goto y
	}
	k9 = 1
	if guarded && uint64(ap) >= m.MaxMem || !guarded && uint64(ap)|(m.MemSize.Load()-uint64(ap+4)) >= 1<<48 {
		panic(oob{})
	}
	la = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(ap))), base.Ui32(k9)))
	if la != k9 {
		goto dj
	}
	m.StepsLeft = b - 1
	Fn13210(m, ap)
	a = m.M
	b = m.StepsLeft
y:
	*(*int64)(unsafe.Add(a, uint64(hp))) = 0
	hq = l0 + 129
	lb = int32(*(*uint16)(unsafe.Add(a, uint64(hq))))
	sa = lb & 57343
	*(*uint16)(unsafe.Add(a, uint64(hq))) = uint16(sa)
	if base.B2i32(lx != ly) == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint64(l0+156))) = 0
	if lb&3 != 0 {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint64(l0+32))) = 0
ao:
	hr = l0 + 129
	fA = int32(*(*uint16)(unsafe.Add(a, uint64(hr))))
	if fA&128 == 0 {
		goto dk
	}
	fB = fA
dl:
	c9 = 0
	*(*int64)(unsafe.Add(a, uint64(l0+56))) = c9
	*(*int64)(unsafe.Add(a, uint64(l0+88))) = c
	*(*int64)(unsafe.Add(a, uint64(l0+40))) = c9
	*(*int64)(unsafe.Add(a, uint64(l0+48))) = c9
	*(*uint16)(unsafe.Add(a, uint64(l0+60))) = uint16(rE)
	if c != c9 {
		goto dm
	}
	lc = fB & 32768
dn:
	sb = fB&32767 | lc
	*(*uint16)(unsafe.Add(a, uint64(hr))) = uint16(sb)
	fC = 20
	hs = l0 + 200
	nQ = *(*int64)(unsafe.Add(a, uint64(hs)))
	ht = nQ - base.I64_extend_i32_u(fC)
	*(*int64)(unsafe.Add(a, uint64(hs))) = ht
	hu = l0 + 112
	sc = *(*int32)(unsafe.Add(a, uint64(hu)))
	*(*int32)(unsafe.Add(a, uint64(hu))) = sc + fC
	nR = *(*int64)(unsafe.Add(a, uint64(l0+192)))
	if uint64(ht) < uint64(nR) {
		goto do
	}
	da = 172
	nS = *(*int64)(unsafe.Add(a, uint64(l0+200)))
	hv = l0 + 192
	hw = *(*int64)(unsafe.Add(a, uint64(hv)))
	hx = nS - hw
	*(*uint16)(unsafe.Add(a, uint64(l0+da))) = uint16(hx)
	s = hw + hx&65535
	sd = 69
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(s))) = uint8(sd)
	ld = 0
	if !guarded && uint64(c+da)|(m.MemSize.Load()-uint64(c+da+1)) >= 1<<48 {
		panic(oob{})
	}
	se = int32(*(*uint8)(unsafe.Add(a, uint64(c+da))))
	if se&1 == ld {
		goto dp
	}
	lf = ld
dq:
	sg = 17
	if !guarded && uint64(s+9)|(m.MemSize.Load()-uint64(s+9+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(s+9))) = uint8(sg)
	b7 = 6
	*(*uint16)(unsafe.Add(a, uint64(s+b7))) = uint16(lf)
	if !guarded && uint64(s+16)|(m.MemSize.Load()-uint64(s+16+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(s+16))) = dA
	*(*uint8)(unsafe.Add(a, uint64(s+1))) = uint8(q4)
	*(*int32)(unsafe.Add(a, uint64(s+12))) = dz
	*(*uint8)(unsafe.Add(a, uint64(s+8))) = uint8(rD)
	lg = 1
	dc = *(*int64)(unsafe.Add(a, uint64(hv)))
	dd = int64(*(*uint32)(unsafe.Add(a, uint64(l0+184))))
	if guarded && uint64(dc+dd+b7) >= m.MaxMem || !guarded && uint64(dc+dd+b7)|(m.MemSize.Load()-uint64(dc+dd+b7+2)) >= 1<<48 {
		panic(oob{})
	}
	lh = int32(*(*uint16)(unsafe.Add(a, uint64(dc+dd+b7))))
	if uint32(lh) <= uint32(lg) {
		goto dr
	}
	li = lh
ds:
	lj = 0
	if guarded && uint64(a4+1784) >= m.MaxMem || !guarded && uint64(a4+1784)|(m.MemSize.Load()-uint64(a4+1784+8)) >= 1<<48 {
		panic(oob{})
	}
	nT = *(*int64)(unsafe.Add(a, uint64(a4+1784)))
	a9 = a4 + 1776
	if guarded && uint64(a9) >= m.MaxMem || !guarded && uint64(a9)|(m.MemSize.Load()-uint64(a9+8)) >= 1<<48 {
		panic(oob{})
	}
	nU = *(*int64)(unsafe.Add(a, uint64(a9)))
	if nT|nU == 0 {
		goto dt
	}
du:
	sh = *(*int32)(unsafe.Add(a, uint64(s+16)))
	si = *(*int32)(unsafe.Add(a, uint64(s+12)))
	sj = int32(*(*uint8)(unsafe.Add(a, uint64(s+9))))
	m.StepsLeft = b - 1
	nV = Fn16390(m, sh, si, sj, a9)
	a = m.M
	b = m.StepsLeft
	if !guarded && m.MemSize.Load() < uint64(_consts[131]) {
		panic(oob{})
	}
	de = *(*int64)(unsafe.Add(a, _consts[132]))
	nW = *(*int64)(unsafe.Add(a, _consts[5]))
	fD = base.I32_wrap_i64(nW)
	sk = *(*int32)(unsafe.Add(a, _consts[133]))
	b8 = base.I64_extend_i32_u(sk&base.I32_wrap_i64(nV)) << 2
	if !guarded && m.MemSize.Load() < uint64(_consts[134]) {
		panic(oob{})
	}
	nX = *(*int64)(unsafe.Add(a, _consts[131]))
	b9 = b8 + nX
	if guarded && uint64(b9) >= m.MaxMem || !guarded && uint64(b9)|(m.MemSize.Load()-uint64(b9+4)) >= 1<<48 {
		panic(oob{})
	}
	dD = *(*int32)(unsafe.Add(a, uint64(b9)))
	if fD == dD {
		dE = lj
		goto ap
	}
	sl = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint64(b9))), base.Ui32(dD), base.Ui32(fD)))
	if dD != sl {
		dE = lj
		goto ap
	}
	m.StepsLeft = b - 1
	sm = Fn9377(m, fD-dD)
	a = m.M
	b = m.StepsLeft
	dE = sm
ap:
	if guarded && uint64(b8+de) >= m.MaxMem || !guarded && uint64(b8+de)|(m.MemSize.Load()-uint64(b8+de+4)) >= 1<<48 {
		panic(oob{})
	}
	sn = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(b8+de))), base.Ui32(li+dE)))
	lk = sn + dE
	ll = 8
	so = lk<<(uint(ll)%32) | int32(uint32(lk&65280)>>(uint(ll)%32))
	*(*uint16)(unsafe.Add(a, uint64(s+4))) = uint16(so)
	m.StepsLeft = b - 1
	sp = Fn14025(m, a4, nx, l0)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto c
	}
	if sp&-3 != 0 {
		goto aq
	}
	dF = rT + base.I32_wrap_i64(nC-(nA+nB))
	if 0 < dF {
		goto dv
	}
	if 0 <= dF {
		goto aq
	}
	hA = 1
	n9 = 0
	if guarded && uint64(h+560) >= m.MaxMem || !guarded && uint64(h+560)|(m.MemSize.Load()-uint64(h+560+8)) >= 1<<48 {
		panic(oob{})
	}
	oa = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(h+560))), base.Ui64(hA)))
	if !guarded && uint64(h+648)|(m.MemSize.Load()-uint64(h+648+8)) >= 1<<48 {
		panic(oob{})
	}
	ob = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(h+648))), base.Ui64(hA)))
c:
	dh = int64(*(*uint32)(unsafe.Add(a, uint64(c3+12))))
	if guarded && uint64(dh<<3+12018992) >= m.MaxMem || !guarded && uint64(dh<<3+12018992)|(m.MemSize.Load()-uint64(dh<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	od = *(*int64)(unsafe.Add(a, uint64(dh<<3+12018992)))
	ca = od + 123424
	if guarded && uint64(ca) >= m.MaxMem || !guarded && uint64(ca)|(m.MemSize.Load()-uint64(ca+2)) >= 1<<48 {
		panic(oob{})
	}
	su = int32(*(*uint16)(unsafe.Add(a, uint64(ca))))
	sv = su - 1
	*(*uint16)(unsafe.Add(a, uint64(ca))) = uint16(sv)
dw:
	m.G0 = v + 32
	goto bp
ct:
	if guarded && uint64(P+16) >= m.MaxMem || !guarded && uint64(P+16)|(m.MemSize.Load()-uint64(P+16+8)) >= 1<<48 {
		panic(oob{})
	}
	ct = *(*int64)(unsafe.Add(a, uint64(P+16)))
	if guarded && uint64(ct+20) >= m.MaxMem || !guarded && uint64(ct+20)|(m.MemSize.Load()-uint64(ct+20+4)) >= 1<<48 {
		panic(oob{})
	}
	pi = *(*int32)(unsafe.Add(a, uint64(ct+20)))
	et = pi
	goto cu
cv:
	f1 = dM
	goto cw
cx:
	bb = dN
	cq = base.I32_wrap_i64(c)
	goto l
dx:
	bh = 0
	goto e
cy:
	Y = ch & 65535
	iY = 0
	if guarded && uint64(c+140) >= m.MaxMem || !guarded && uint64(c+140)|(m.MemSize.Load()-uint64(c+140+4)) >= 1<<48 {
		panic(oob{})
	}
	pj = *(*int32)(unsafe.Add(a, uint64(c+140)))
	if pj&-1342177280 != -2147483648 {
		ey = iY
		goto ar
	}
	pk = int32(*(*uint8)(unsafe.Add(a, uint64(l1+2478))))
	if pk&8 == 0 {
		ey = iY
		goto ar
	}
	if c == 0 {
		goto z
	}
	bl = c - -64
	iZ = 1
	if guarded && uint64(bl) >= m.MaxMem || !guarded && uint64(bl)|(m.MemSize.Load()-uint64(bl+4)) >= 1<<48 {
		panic(oob{})
	}
	pl = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(bl))), base.Ui32(iZ)))
	i0 = pl - iZ
	if 0 <= i0 {
		goto z
	}
	m.StepsLeft = b - 1
	pm = Fn8765(m, bl, i0)
	a = m.M
	b = m.StepsLeft
	if pm == 0 {
		goto z
	}
	if guarded && uint64(c+56) >= m.MaxMem || !guarded && uint64(c+56)|(m.MemSize.Load()-uint64(c+56+2)) >= 1<<48 {
		panic(oob{})
	}
	eu = int32(*(*uint16)(unsafe.Add(a, uint64(c+56))))
	if eu&128 == 0 {
		ex = eu
		goto as
	}
	pn = *(*int32)(unsafe.Add(a, uint64(c+136)))
	if pn != 0 {
		ex = eu
		goto as
	}
	f2 = 0
	cu = c + 216
	if !guarded && uint64(cu)|(m.MemSize.Load()-uint64(cu+8)) >= 1<<48 {
		panic(oob{})
	}
	lO = *(*int64)(unsafe.Add(a, uint64(cu)))
	if lO == f2 {
		goto at
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[129]) {
		panic(oob{})
	}
	lP = *(*int64)(unsafe.Add(a, _consts[5]))
	if !guarded && uint64(c+224)|(m.MemSize.Load()-uint64(c+224+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+224))) = lP
	f3 = f2
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lQ = int64(*(*uint16)(unsafe.Add(a, _consts[130])))
	aC = lQ & (int64(-1) << (uint(f3) % 64))
	if aC == 0 {
		goto at
	}
	po = base.B2i32(aC&255 == 0)
	if aC&255 == 0 {
		goto dz
	}
	aD = aC
dA:
	pp = base.B2i32(aD&15 == 0)
	if aD&15 == 0 {
		goto dB
	}
	aE = aD
dC:
	pq = base.B2i32(aE&3 == 0)
	if aE&3 == 0 {
		goto dD
	}
	f4 = aE
dE:
	if aC&255 == 0 {
		goto dF
	}
	ev = 0
dG:
	if aD&15 == 0 {
		goto dH
	}
	ew = ev
dI:
	if aE&3 == 0 {
		goto dJ
	}
	i1 = ew
dK:
	i2 = base.I32_wrap_i64(f4)&1 | i1 ^ 1
	bm = base.I64_extend_i32_u(i2)
	if guarded && uint64(bm<<3+12018992) >= m.MaxMem || !guarded && uint64(bm<<3+12018992)|(m.MemSize.Load()-uint64(bm<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	lR = *(*int64)(unsafe.Add(a, uint64(bm<<3+12018992)))
	lS = *(*int64)(unsafe.Add(a, uint64(cu)))
	bn = lR + lS
	if guarded && uint64(bn+16) >= m.MaxMem || !guarded && uint64(bn+16)|(m.MemSize.Load()-uint64(bn+16+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(bn+16))) = 0
	bo = bn + 8
	if guarded && uint64(bo) >= m.MaxMem || !guarded && uint64(bo)|(m.MemSize.Load()-uint64(bo+8)) >= 1<<48 {
		panic(oob{})
	}
	lT = *(*int64)(unsafe.Add(a, uint64(bo)))
	*(*int64)(unsafe.Add(a, uint64(bo))) = 0
	m.StepsLeft = b - 1
	Fn12418(m, lT)
	a = m.M
	b = m.StepsLeft
	if uint32(i2) < 15 {
		f3 = bm + 1
		goto dy
	}
at:
	pr = int32(*(*uint16)(unsafe.Add(a, uint64(c+56))))
	ex = pr
as:
	if ex&8 == 0 {
		goto dL
	}
dM:
	m.StepsLeft = b - 1
	Fn1759(m, c+80, 6198)
	a = m.M
	b = m.StepsLeft
z:
	i3 = *(*int32)(unsafe.Add(a, uint64(l1+2476)))
	cv = *(*int64)(unsafe.Add(a, uint64(l1+2232)))
	if guarded && uint64(cv+2272) >= m.MaxMem || !guarded && uint64(cv+2272)|(m.MemSize.Load()-uint64(cv+2272+8)) >= 1<<48 {
		panic(oob{})
	}
	cw = *(*int64)(unsafe.Add(a, uint64(cv+2272)))
	if !guarded && m.MemSize.Load() < uint64(_consts[135]) {
		panic(oob{})
	}
	cx = int64(*(*uint32)(unsafe.Add(a, _consts[136])))
	if guarded && uint64(cw+cx<<3) >= m.MaxMem || !guarded && uint64(cw+cx<<3)|(m.MemSize.Load()-uint64(cw+cx<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	cy = *(*int64)(unsafe.Add(a, uint64(cw+cx<<3)))
	ai = 8
	if guarded && uint64(cy+int64(uint64(base.I64_extend_i32_u(Y<<(uint(ai)%32)|int32(uint32(Y)>>(uint(ai)%32)))&65535*1640531527)>>21)&2040+16) >= m.MaxMem || !guarded && uint64(cy+int64(uint64(base.I64_extend_i32_u(Y<<(uint(ai)%32)|int32(uint32(Y)>>(uint(ai)%32)))&65535*1640531527)>>21)&2040+16)|(m.MemSize.Load()-uint64(cy+int64(uint64(base.I64_extend_i32_u(Y<<(uint(ai)%32)|int32(uint32(Y)>>(uint(ai)%32)))&65535*1640531527)>>21)&2040+16+8)) >= 1<<48 {
		panic(oob{})
	}
	f5 = *(*int64)(unsafe.Add(a, uint64(cy+int64(uint64(base.I64_extend_i32_u(Y<<(uint(ai)%32)|int32(uint32(Y)>>(uint(ai)%32)))&65535*1640531527)>>21)&2040+16)))
	if f5 == 0 {
		goto m
	}
	t = f5
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(t+16) >= m.MaxMem || !guarded && uint64(t+16)|(m.MemSize.Load()-uint64(t+16+8)) >= 1<<48 {
		panic(oob{})
	}
	Q = *(*int64)(unsafe.Add(a, uint64(t+16)))
	if guarded && uint64(Q+734) >= m.MaxMem || !guarded && uint64(Q+734)|(m.MemSize.Load()-uint64(Q+734+2)) >= 1<<48 {
		panic(oob{})
	}
	ps = int32(*(*uint16)(unsafe.Add(a, uint64(Q+734))))
	if ps != Y {
		goto A
	}
	if guarded && uint64(Q+16) >= m.MaxMem || !guarded && uint64(Q+16)|(m.MemSize.Load()-uint64(Q+16+2)) >= 1<<48 {
		panic(oob{})
	}
	pt = int32(*(*uint16)(unsafe.Add(a, uint64(Q+16))))
	if pt != 2 {
		goto A
	}
	if !guarded && uint64(t+8236)|(m.MemSize.Load()-uint64(t+8236+4)) >= 1<<48 {
		panic(oob{})
	}
	pu = *(*int32)(unsafe.Add(a, uint64(t+8236)))
	if pu != i3&163072 {
		goto A
	}
	pv = *(*int32)(unsafe.Add(a, uint64(Q+20)))
	if pv == et {
		goto dO
	}
A:
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+8)) >= 1<<48 {
		panic(oob{})
	}
	f6 = *(*int64)(unsafe.Add(a, uint64(t)))
	if f6 != 0 {
		t = f6
		goto dN
	}
m:
	ga = 0
	if guarded && uint64(l1+560) >= m.MaxMem || !guarded && uint64(l1+560)|(m.MemSize.Load()-uint64(l1+560+8)) >= 1<<48 {
		panic(oob{})
	}
	lW = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(l1+560))), base.Ui64(int64(1))))
	m.StepsLeft = b - 1
	Fn10696(m, N, X, ga, 5, 0)
	a = m.M
	b = m.StepsLeft
	if l0 == ga {
		goto B
	}
	bp = l0 + 212
	if !guarded && uint64(bp)|(m.MemSize.Load()-uint64(bp+4)) >= 1<<48 {
		panic(oob{})
	}
	py = *(*int32)(unsafe.Add(a, uint64(bp)))
	if py == 1 {
		goto au
	}
	i4 = 1
	i5 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(bp))), base.Ui32(i4)))
	if i5 == i4 {
		goto au
	}
	if 0 < i5 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn8760(m, bp, 3)
	a = m.M
	b = m.StepsLeft
dP:
	ey = -2
ar:
	i7 = ey
dQ:
	if i7 != 0 {
		goto b
	}
	if !guarded && uint64(l1+2496)|(m.MemSize.Load()-uint64(l1+2496+4)) >= 1<<48 {
		panic(oob{})
	}
	pz = *(*int32)(unsafe.Add(a, uint64(l1+2496)))
	switch pz - 1 {
	case 0:
		bh = 64
		goto e
	case 1:
		goto dR
	default:
		goto dx
	}
av:
	i6 = 1
	m.StepsLeft = b - 1
	Fn10640(m, l0, N, gb, X, i6)
	a = m.M
	b = m.StepsLeft
	i7 = i6
	goto dQ
dz:
	aD = int64(uint64(aC) >> 8)
	goto dA
dB:
	aE = int64(uint64(aD) >> 4)
	goto dC
dD:
	f4 = int64(uint64(aE) >> 2)
	goto dE
dF:
	ev = 8
	goto dG
dH:
	ew = ev | 4
	goto dI
dJ:
	i1 = ew | 2
	goto dK
dL:
	if guarded && uint64(c+8) >= m.MaxMem || !guarded && uint64(c+8)|(m.MemSize.Load()-uint64(c+8+8)) >= 1<<48 {
		panic(oob{})
	}
	lU = *(*int64)(unsafe.Add(a, uint64(c+8)))
	m.StepsLeft = b - 1
	Fn8896(m, lU+128, -1, 32)
	a = m.M
	b = m.StepsLeft
	goto dM
dO:
	if i3&139264 != 8192 {
		goto dS
	}
	aq = 0
dT:
	if guarded && uint64(t+base.I64_extend_i32_u(int32(uint32(aq*1640531527)>>22))<<3+40) >= m.MaxMem || !guarded && uint64(t+base.I64_extend_i32_u(int32(uint32(aq*1640531527)>>22))<<3+40)|(m.MemSize.Load()-uint64(t+base.I64_extend_i32_u(int32(uint32(aq*1640531527)>>22))<<3+40+8)) >= 1<<48 {
		panic(oob{})
	}
	f7 = *(*int64)(unsafe.Add(a, uint64(t+base.I64_extend_i32_u(int32(uint32(aq*1640531527)>>22))<<3+40)))
	if f7 == 0 {
		goto m
	}
	J = f7
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(J+16) >= m.MaxMem || !guarded && uint64(J+16)|(m.MemSize.Load()-uint64(J+16+8)) >= 1<<48 {
		panic(oob{})
	}
	F = *(*int64)(unsafe.Add(a, uint64(J+16)))
	if F == 0 {
		goto aw
	}
	if guarded && uint64(F+302) >= m.MaxMem || !guarded && uint64(F+302)|(m.MemSize.Load()-uint64(F+302+1)) >= 1<<48 {
		panic(oob{})
	}
	pw = int32(*(*uint8)(unsafe.Add(a, uint64(F+302))))
	if pw&2 != 0 {
		goto dV
	}
	if guarded && uint64(F+96) >= m.MaxMem || !guarded && uint64(F+96)|(m.MemSize.Load()-uint64(F+96+4)) >= 1<<48 {
		panic(oob{})
	}
	px = *(*int32)(unsafe.Add(a, uint64(F+96)))
	if px == aq {
		gb = F
		goto av
	}
aw:
	if guarded && uint64(J) >= m.MaxMem || !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+8)) >= 1<<48 {
		panic(oob{})
	}
	f9 = *(*int64)(unsafe.Add(a, uint64(J)))
	if f9 != 0 {
		J = f9
		goto dU
	}
	goto m
dS:
	aq = X
	goto dT
dV:
	m.StepsLeft = b - 1
	lV = Fn10642(m, F, aq)
	a = m.M
	b = m.StepsLeft
	if lV == 0 {
		goto aw
	}
	f8 = *(*int64)(unsafe.Add(a, uint64(J+16)))
	if f8 == 0 {
		goto m
	}
	gb = f8
	goto av
B:
	goto dP
au:
	m.StepsLeft = b - 1
	Fn12064(m, l0)
	a = m.M
	b = m.StepsLeft
	goto B
dR:
	cz = *(*int64)(unsafe.Add(a, uint64(l0+192)))
	cA = int64(*(*uint16)(unsafe.Add(a, uint64(l0+174))))
	if guarded && uint64(cz+cA+12) >= m.MaxMem || !guarded && uint64(cz+cA+12)|(m.MemSize.Load()-uint64(cz+cA+12+2)) >= 1<<48 {
		panic(oob{})
	}
	i8 = int32(*(*uint16)(unsafe.Add(a, uint64(cz+cA+12))))
	if i8 != 56710 {
		goto dW
	}
dX:
	bh = 64
	goto e
dW:
	i9 = 0
	if i8 != 8 {
		bh = i9
		goto e
	}
	if guarded && uint64(q+6) >= m.MaxMem || !guarded && uint64(q+6)|(m.MemSize.Load()-uint64(q+6+1)) >= 1<<48 {
		panic(oob{})
	}
	pA = int32(*(*uint8)(unsafe.Add(a, uint64(q+6))))
	if pA&64 == 0 {
		bh = i9
		goto e
	}
	goto dX
cz:
	ja = 36
	goto cA
ai:
	l9 = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	aG = l9 & -2
	if aG == 0 {
		goto ax
	}
	if guarded && uint64(aG+8) >= m.MaxMem || !guarded && uint64(aG+8)|(m.MemSize.Load()-uint64(aG+8+8)) >= 1<<48 {
		panic(oob{})
	}
	cE = *(*int64)(unsafe.Add(a, uint64(aG+8)))
	if guarded && uint64(cE+80) >= m.MaxMem || !guarded && uint64(cE+80)|(m.MemSize.Load()-uint64(cE+80+8)) >= 1<<48 {
		panic(oob{})
	}
	gd = *(*int64)(unsafe.Add(a, uint64(cE+80)))
	if gd == 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	m.T0[gd].(func(*base.Module, int64, int64, int64, int32, int32))(m, aG, 0, l0, ar, 0)
	a = m.M
	b = m.StepsLeft
ax:
	if base.B2i32(lY&1536 != 0) == 0 {
		goto a
	}
	pL = int32(*(*uint16)(unsafe.Add(a, uint64(l0+168))))
	if pL != 8 {
		goto a
	}
	if ar < 576 {
		goto a
	}
	ma = *(*int64)(unsafe.Add(a, uint64(l0+192)))
	mb = int64(*(*uint16)(unsafe.Add(a, uint64(l0+172))))
	x = ma + mb
	if guarded && uint64(x+6) >= m.MaxMem || !guarded && uint64(x+6)|(m.MemSize.Load()-uint64(x+6+2)) >= 1<<48 {
		panic(oob{})
	}
	pM = int32(*(*uint16)(unsafe.Add(a, uint64(x+6))))
	if pM != 64 {
		goto a
	}
	if !guarded && uint64(x+16)|(m.MemSize.Load()-uint64(x+16+4)) >= 1<<48 {
		panic(oob{})
	}
	jg = *(*int32)(unsafe.Add(a, uint64(x+16)))
	if jg == -1 {
		goto a
	}
	if jg&240 == 224 {
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint64(x+12)))
	if eA&240 == 224 {
		goto a
	}
	if uint32(eA+1) < 2 {
		goto a
	}
	if eA&255 == 127 {
		goto a
	}
	pN = int32(*(*uint8)(unsafe.Add(a, uint64(x+9))))
	if pN != 1 {
		goto C
	}
	jh = 1
	mc = *(*int64)(unsafe.Add(a, uint64(l0+192)))
	md = int64(*(*uint16)(unsafe.Add(a, uint64(l0+172))))
	me = *(*int64)(unsafe.Add(a, uint64(l0+200)))
	if guarded && uint64(x) >= m.MaxMem || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+1)) >= 1<<48 {
		panic(oob{})
	}
	pO = int32(*(*uint8)(unsafe.Add(a, uint64(x))))
	eB = base.I32_wrap_i64(mc+md-me) + (pO<<2&60 | jh)
	ji = *(*int32)(unsafe.Add(a, uint64(l0+112)))
	pP = *(*int32)(unsafe.Add(a, uint64(l0+116)))
	jj = ji - pP
	if uint32(eB) <= uint32(jj) {
		eC = jh
		goto ay
	}
	if uint32(ji) < uint32(eB) {
		eC = 0
		goto ay
	}
	m.StepsLeft = b - 1
	mf = Fn12081(m, l0, eB-jj)
	a = m.M
	b = m.StepsLeft
	eC = base.B2i32(mf != 0)
ay:
	if eC == 0 {
		goto a
	}
	mg = *(*int64)(unsafe.Add(a, uint64(l0+192)))
	mh = int64(*(*uint16)(unsafe.Add(a, uint64(l0+172))))
	aa = mg + mh
	if guarded && uint64(aa) >= m.MaxMem || !guarded && uint64(aa)|(m.MemSize.Load()-uint64(aa+1)) >= 1<<48 {
		panic(oob{})
	}
	cF = int64(*(*uint8)(unsafe.Add(a, uint64(aa))))
	if guarded && uint64(aa+cF<<2&60) >= m.MaxMem || !guarded && uint64(aa+cF<<2&60)|(m.MemSize.Load()-uint64(aa+cF<<2&60+1)) >= 1<<48 {
		panic(oob{})
	}
	pQ = int32(*(*uint8)(unsafe.Add(a, uint64(aa+cF<<2&60))))
	jk = (pQ - 3) & 255
	if 10 <= uint32(jk) {
		goto C
	}
	if int32(base.Ui32(int32(775))>>(uint(jk)%32))&1 == 0 {
		goto C
	}
a:
	as = 0
	goto v
cB:
	R = *(*int64)(unsafe.Add(a, uint64(l0+192)))
	l5 = int64(*(*uint32)(unsafe.Add(a, uint64(l0+184))))
	w = R + l5
	aF = int64(*(*uint16)(unsafe.Add(a, uint64(l0+170))))
	l6 = int64(*(*uint16)(unsafe.Add(a, uint64(l0+172))))
	pD = int32(*(*uint8)(unsafe.Add(a, uint64(l0+130))))
	if pD&4 != 0 {
		goto dY
	}
	if guarded && uint64(w+24) >= m.MaxMem || !guarded && uint64(w+24)|(m.MemSize.Load()-uint64(w+24+4)) >= 1<<48 {
		panic(oob{})
	}
	ez = *(*int32)(unsafe.Add(a, uint64(w+24)))
	if ez&17 != 0 {
		goto dZ
	}
	if ez&16384 != 0 {
		cj = 12
		goto n
	}
	cj = int32(uint32(ez)>>14) & 8
n:
	if guarded && uint64(w+4) >= m.MaxMem || !guarded && uint64(w+4)|(m.MemSize.Load()-uint64(w+4+2)) >= 1<<48 {
		panic(oob{})
	}
	jc = int32(*(*uint16)(unsafe.Add(a, uint64(w+4))))
	jd = base.I32_wrap_i64(aF-l6) + cj + jc
	if jc != 65535 {
		goto d0
	}
	bs = w + 8
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(bs) >= m.MaxMem || !guarded && uint64(bs)|(m.MemSize.Load()-uint64(bs+8)) >= 1<<48 {
		panic(oob{})
	}
	S = *(*int64)(unsafe.Add(a, uint64(bs)))
	je = base.B2i32(S == 0)
	if je == 0 {
		goto d2
	}
d3:
	jf = je
d4:
	if jf != 0 {
		as = 0
		goto v
	}
	bt = *(*int64)(unsafe.Add(a, uint64(l0+192)))
	cD = int64(*(*uint32)(unsafe.Add(a, uint64(l0+184))))
	if guarded && uint64(bt+cD+4) >= m.MaxMem || !guarded && uint64(bt+cD+4)|(m.MemSize.Load()-uint64(bt+cD+4+2)) >= 1<<48 {
		panic(oob{})
	}
	pJ = int32(*(*uint16)(unsafe.Add(a, uint64(bt+cD+4))))
	if pJ != 0 {
		goto ai
	}
	gc = bt
	goto cC
dY:
	br = int64(*(*uint16)(unsafe.Add(a, uint64(l0+162))))
	jb = base.I32_wrap_i64(br - aF)
	if guarded && uint64(w+24) >= m.MaxMem || !guarded && uint64(w+24)|(m.MemSize.Load()-uint64(w+24+1)) >= 1<<48 {
		panic(oob{})
	}
	pE = int32(*(*uint8)(unsafe.Add(a, uint64(w+24))))
	if pE&17 == 0 {
		cj = jb
		goto n
	}
	if guarded && uint64(br+R+12) >= m.MaxMem || !guarded && uint64(br+R+12)|(m.MemSize.Load()-uint64(br+R+12+2)) >= 1<<48 {
		panic(oob{})
	}
	pF = int32(*(*uint16)(unsafe.Add(a, uint64(br+R+12))))
	cj = int32(uint32(pF)>>2)&60 + jb
	goto n
dZ:
	if guarded && uint64(R+aF+12) >= m.MaxMem || !guarded && uint64(R+aF+12)|(m.MemSize.Load()-uint64(R+aF+12+2)) >= 1<<48 {
		panic(oob{})
	}
	pG = int32(*(*uint16)(unsafe.Add(a, uint64(R+aF+12))))
	cj = int32(uint32(pG)>>2) & 60
	goto n
d0:
	jf = base.B2i32(uint32(jd) <= uint32(ar))
	goto d4
d2:
	if guarded && uint64(S+112) >= m.MaxMem || !guarded && uint64(S+112)|(m.MemSize.Load()-uint64(S+112+4)) >= 1<<48 {
		panic(oob{})
	}
	pH = *(*int32)(unsafe.Add(a, uint64(S+112)))
	if !guarded && uint64(S+116)|(m.MemSize.Load()-uint64(S+116+4)) >= 1<<48 {
		panic(oob{})
	}
	pI = *(*int32)(unsafe.Add(a, uint64(S+116)))
	if uint32(jd-65535+pH-pI) <= uint32(ar) {
		bs = S
		goto d1
	}
	goto d3
C:
	mi = m.G0
	C = mi - 16
	m.G0 = C
	jl = *(*int32)(unsafe.Add(a, uint64(l0+112)))
	pR = *(*int32)(unsafe.Add(a, uint64(l0+116)))
	jm = jl - pR
	if uint32(jm) <= 33 {
		goto d5
	}
d6:
	ge = 0
	if guarded && uint64(C) >= m.MaxMem || !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+14)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(C)+6)) = ge
	*(*int64)(unsafe.Add(a, uint64(C))) = ge
	cG = l0 + 192
	gf = *(*int64)(unsafe.Add(a, uint64(cG)))
	dO = l0 + 184
	mk = int64(*(*uint32)(unsafe.Add(a, uint64(dO))))
	bu = gf + mk + 4
	if guarded && uint64(bu) >= m.MaxMem || !guarded && uint64(bu)|(m.MemSize.Load()-uint64(bu+2)) >= 1<<48 {
		panic(oob{})
	}
	pS = int32(*(*uint16)(unsafe.Add(a, uint64(bu))))
	if pS != 0 {
		goto d7
	}
	gg = gf
d8:
	mm = int64(*(*uint16)(unsafe.Add(a, uint64(l0+174))))
	dP = l0 + 200
	mn = *(*int64)(unsafe.Add(a, uint64(dP)))
	m.StepsLeft = b - 1
	pT = Fn12056(m, l0, base.I32_wrap_i64(gg+mm-mn), C, 14)
	a = m.M
	b = m.StepsLeft
	gh = l0 + 112
	dw = *(*int32)(unsafe.Add(a, uint64(gh)))
	pU = *(*int32)(unsafe.Add(a, uint64(l0+116)))
	jo = dw - pU
	if uint32(jo) <= 13 {
		goto d9
	}
	jq = dw
ea:
	jr = jq - 14
	*(*int32)(unsafe.Add(a, uint64(gh))) = jr
	mp = *(*int64)(unsafe.Add(a, uint64(dP)))
	*(*int64)(unsafe.Add(a, uint64(dP))) = mp + 14
	eE = jr
eb:
	if uint32(eE) < 549 {
		ck = eE
		goto D
	}
	pV = *(*int32)(unsafe.Add(a, uint64(l0+116)))
	if pV == 0 {
		goto ec
	}
	m.StepsLeft = b - 1
	js = Fn12078(m, l0, 548)
	a = m.M
	b = m.StepsLeft
	if js != 0 {
		cl = js
		goto o
	}
	pW = *(*int32)(unsafe.Add(a, uint64(l0+112)))
	ck = pW
D:
	aH = *(*int64)(unsafe.Add(a, uint64(l0+192)))
	pX = int32(*(*uint8)(unsafe.Add(a, uint64(l0+126))))
	if pX&1 != 0 {
		goto ed
	}
	jt = 0
ee:
	ju = 42
	cM = l0 + 200
	ms = *(*int64)(unsafe.Add(a, uint64(cM)))
	jv = ju - base.I32_wrap_i64(ms-aH)
	if uint32(jv) <= uint32(ju) {
		goto ef
	}
	eG = 0
eg:
	if jt|eG != 0 {
		goto eh
	}
	gi = aH
ei:
	gj = l0 + 172
	mu = int64(*(*uint16)(unsafe.Add(a, uint64(gj))))
	eH = 8
	gk = l0 + 200
	mv = *(*int64)(unsafe.Add(a, uint64(gk)))
	T = mv - base.I64_extend_i32_u(eH)
	*(*int64)(unsafe.Add(a, uint64(gk))) = T
	gl = l0 + 112
	pZ = *(*int32)(unsafe.Add(a, uint64(gl)))
	*(*int32)(unsafe.Add(a, uint64(gl))) = pZ + eH
	mw = *(*int64)(unsafe.Add(a, uint64(l0+192)))
	if uint64(T) < uint64(mw) {
		goto ej
	}
	eI = 8
	p0 = ar<<(uint(eI)%32) | int32(uint32(ar&65280)>>(uint(eI)%32))
	if guarded && uint64(T) >= m.MaxMem || !guarded && uint64(T)|(m.MemSize.Load()-uint64(T+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(T)+6)) = uint16(p0)
	eJ = 0
	*(*int32)(unsafe.Add(a, uint64(T)+2)) = eJ
	p1 = 1027
	*(*uint16)(unsafe.Add(a, uint64(T))) = uint16(p1)
	m.StepsLeft = b - 1
	jx = Fn12093(m, l0, eJ, ck+eI, eJ)
	a = m.M
	b = m.StepsLeft
	jy = 16
	p2 = int32(uint32(jx^-1-base.I32_rotl(jx, jy)) >> (uint(jy) % 32))
	*(*uint16)(unsafe.Add(a, uint64(T)+2)) = uint16(p2)
	mx = *(*int64)(unsafe.Add(a, uint64(cM)))
	cN = l0 + 192
	my = *(*int64)(unsafe.Add(a, uint64(cN)))
	mz = mx - my
	*(*uint16)(unsafe.Add(a, uint64(l0+170))) = uint16(mz)
	eK = 20
	gm = l0 + 200
	mA = *(*int64)(unsafe.Add(a, uint64(gm)))
	i = mA - base.I64_extend_i32_u(eK)
	*(*int64)(unsafe.Add(a, uint64(gm))) = i
	gn = l0 + 112
	p3 = *(*int32)(unsafe.Add(a, uint64(gn)))
	*(*int32)(unsafe.Add(a, uint64(gn))) = p3 + eK
	mB = *(*int64)(unsafe.Add(a, uint64(cN)))
	if uint64(i) < uint64(mB) {
		goto ek
	}
	ab = gi + mu
	if guarded && uint64(ab+12) >= m.MaxMem || !guarded && uint64(ab+12)|(m.MemSize.Load()-uint64(ab+12+8)) >= 1<<48 {
		panic(oob{})
	}
	mC = *(*int64)(unsafe.Add(a, uint64(ab+12)))
	if guarded && uint64(ab+8) >= m.MaxMem || !guarded && uint64(ab+8)|(m.MemSize.Load()-uint64(ab+8+1)) >= 1<<48 {
		panic(oob{})
	}
	p4 = int32(*(*uint8)(unsafe.Add(a, uint64(ab+8))))
	jz = ck + 28
	jA = 8
	p5 = jz<<(uint(jA)%32) | int32(uint32(jz&65280)>>(uint(jA)%32))
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(i)+2)) = uint16(p5)
	if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(i)+4)) = 4194304
	if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+9)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(i)+8)) = uint8(p4)
	p6 = 1
	if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(i)+9)) = uint8(p6)
	jB = 0
	if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(i)+10)) = uint16(jB)
	p7 = 69
	*(*uint16)(unsafe.Add(a, uint64(i))) = uint16(p7)
	if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+20)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(i)+12)) = base.I64_rotl(mC, int64(32))
	gp = i + 10
	*(*uint16)(unsafe.Add(a, uint64(gp))) = uint16(jB)
	p8 = int32(*(*uint8)(unsafe.Add(a, uint64(i))))
	m.StepsLeft = b - 1
	p9 = Fn8918(m, i, p8&15)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint64(gp))) = uint16(p9)
	mD = *(*int64)(unsafe.Add(a, uint64(cM)))
	mE = *(*int64)(unsafe.Add(a, uint64(cN)))
	mF = mD - mE
	*(*uint16)(unsafe.Add(a, uint64(gj))) = uint16(mF)
	gq = l0 + 128
	qa = int32(*(*uint8)(unsafe.Add(a, uint64(gq))))
	qb = qa & 159
	*(*uint8)(unsafe.Add(a, uint64(gq))) = uint8(qb)
	if guarded && uint64(l0+16) >= m.MaxMem || !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	ac = *(*int64)(unsafe.Add(a, uint64(l0+16)))
	jC = int32(*(*uint16)(unsafe.Add(a, uint64(C)+12)))
	jD = 8
	jE = (jC<<(uint(jD)%32) | int32(uint32(jC)>>(uint(jD)%32))) & 65535
	aI = C | 6
	m.StepsLeft = b - 1
	k = Fn12087(m, l0, 14)
	a = m.M
	b = m.StepsLeft
	switch jE - 1 {
	case 0, 3:
		goto el
	default:
		eL = jE
	}
em:
	jF = 8
	qc = eL<<(uint(jF)%32) | int32(uint32(eL&65280)>>(uint(jF)%32))
	if guarded && uint64(k+12) >= m.MaxMem || !guarded && uint64(k+12)|(m.MemSize.Load()-uint64(k+12+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(k+12))) = uint16(qc)
	if C == 0 {
		goto en
	}
	aJ = C
eo:
	if guarded && uint64(aJ) >= m.MaxMem || !guarded && uint64(aJ)|(m.MemSize.Load()-uint64(aJ+6)) >= 1<<48 {
		panic(oob{})
	}
	qd = int32(*(*uint16)(unsafe.Add(a, uint64(aJ)+4)))
	if guarded && uint64(k+10) >= m.MaxMem || !guarded && uint64(k+10)|(m.MemSize.Load()-uint64(k+10+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(k+10))) = uint16(qd)
	qe = *(*int32)(unsafe.Add(a, uint64(aJ)))
	if guarded && uint64(k+6) >= m.MaxMem || !guarded && uint64(k+6)|(m.MemSize.Load()-uint64(k+6+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(k+6))) = qe
	if aI != 0 {
		goto ep
	}
	if guarded && uint64(ac+160) >= m.MaxMem || !guarded && uint64(ac+160)|(m.MemSize.Load()-uint64(ac+160+1)) >= 1<<48 {
		panic(oob{})
	}
	qh = int32(*(*uint8)(unsafe.Add(a, uint64(ac+160))))
	if qh&136 == 0 {
		goto az
	}
	jG = 0
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(k)+4)) = uint16(jG)
	*(*int32)(unsafe.Add(a, uint64(k))) = jG
az:
	mH = *(*int64)(unsafe.Add(a, uint64(cM)))
	mI = *(*int64)(unsafe.Add(a, uint64(cN)))
	mJ = mH - mI
	*(*uint16)(unsafe.Add(a, uint64(l0+174))) = uint16(mJ)
	o = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	bv = o & -2
	if bv == 0 {
		goto aA
	}
	if guarded && uint64(bv+56) >= m.MaxMem || !guarded && uint64(bv+56)|(m.MemSize.Load()-uint64(bv+56+1)) >= 1<<48 {
		panic(oob{})
	}
	qi = int32(*(*uint8)(unsafe.Add(a, uint64(bv+56))))
	if qi&128 != 0 {
		goto aA
	}
	if base.I32_wrap_i64(o)&1 == 0 {
		goto eq
	}
er:
	*(*int64)(unsafe.Add(a, uint64(l0+88))) = 0
aA:
	qq = *(*int32)(unsafe.Add(a, uint64(l0+112)))
	cl = qq
o:
	m.G0 = C + 16
	as = cl
	goto v
d5:
	jn = -22
	if uint32(jl) < 34 {
		cl = jn
		goto o
	}
	m.StepsLeft = b - 1
	mj = Fn12081(m, l0, 34-jm)
	a = m.M
	b = m.StepsLeft
	if mj == 0 {
		cl = jn
		goto o
	}
	goto d6
d7:
	eD = 0
	*(*uint16)(unsafe.Add(a, uint64(bu))) = uint16(eD)
	cH = *(*int64)(unsafe.Add(a, uint64(cG)))
	cI = int64(*(*uint32)(unsafe.Add(a, uint64(dO))))
	if guarded && uint64(cH+cI+6) >= m.MaxMem || !guarded && uint64(cH+cI+6)|(m.MemSize.Load()-uint64(cH+cI+6+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(cH+cI+6))) = uint16(eD)
	cJ = *(*int64)(unsafe.Add(a, uint64(cG)))
	cK = int64(*(*uint32)(unsafe.Add(a, uint64(dO))))
	if guarded && uint64(cJ+cK+24) >= m.MaxMem || !guarded && uint64(cJ+cK+24)|(m.MemSize.Load()-uint64(cJ+cK+24+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(cJ+cK+24))) = eD
	ml = *(*int64)(unsafe.Add(a, uint64(cG)))
	gg = ml
	goto d8
d9:
	if uint32(dw) < 14 {
		ck = dw
		goto D
	}
	m.StepsLeft = b - 1
	mo = Fn12081(m, l0, 14-jo)
	a = m.M
	b = m.StepsLeft
	jp = *(*int32)(unsafe.Add(a, uint64(l0+112)))
	if mo == 0 {
		eE = jp
		goto eb
	}
	jq = jp
	goto ea
ec:
	eF = 548
	*(*int32)(unsafe.Add(a, uint64(l0+112))) = eF
	mq = *(*int64)(unsafe.Add(a, uint64(l0+200)))
	mr = *(*int64)(unsafe.Add(a, uint64(l0+192)))
	*(*int32)(unsafe.Add(a, uint64(l0+180))) = base.I32_wrap_i64(mq-mr) + eF
	ck = eF
	goto D
ed:
	cL = int64(*(*uint32)(unsafe.Add(a, uint64(l0+184))))
	if guarded && uint64(aH+cL+32) >= m.MaxMem || !guarded && uint64(aH+cL+32)|(m.MemSize.Load()-uint64(aH+cL+32+4)) >= 1<<48 {
		panic(oob{})
	}
	pY = *(*int32)(unsafe.Add(a, uint64(aH+cL+32)))
	jt = base.B2i32(pY&1073741823 != 1)
	goto ee
ef:
	eG = jv
	goto eg
eh:
	m.StepsLeft = b - 1
	jw = Fn12079(m, l0, (eG+63)&64, 0, 2080)
	a = m.M
	b = m.StepsLeft
	if jw != 0 {
		cl = jw
		goto o
	}
	mt = *(*int64)(unsafe.Add(a, uint64(l0+192)))
	gi = mt
	goto ei
ej:
	m.StepsLeft = b - 1
	Fn12058(m, l0, eH, 839862)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ek:
	m.StepsLeft = b - 1
	Fn12058(m, l0, eK, 839862)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
el:
	eL = 0
	goto em
en:
	if guarded && uint64(ac+1040) >= m.MaxMem || !guarded && uint64(ac+1040)|(m.MemSize.Load()-uint64(ac+1040+8)) >= 1<<48 {
		panic(oob{})
	}
	mG = *(*int64)(unsafe.Add(a, uint64(ac+1040)))
	aJ = mG
	goto eo
ep:
	if guarded && uint64(aI) >= m.MaxMem || !guarded && uint64(aI)|(m.MemSize.Load()-uint64(aI+6)) >= 1<<48 {
		panic(oob{})
	}
	qf = int32(*(*uint16)(unsafe.Add(a, uint64(aI)+4)))
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(k)+4)) = uint16(qf)
	qg = *(*int32)(unsafe.Add(a, uint64(aI)))
	*(*int32)(unsafe.Add(a, uint64(k))) = qg
	goto az
eq:
	if o == 0 {
		goto E
	}
	bw = o - -64
	jH = 1
	if guarded && uint64(bw) >= m.MaxMem || !guarded && uint64(bw)|(m.MemSize.Load()-uint64(bw+4)) >= 1<<48 {
		panic(oob{})
	}
	qj = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(bw))), base.Ui32(jH)))
	jI = qj - jH
	if 0 <= jI {
		goto E
	}
	m.StepsLeft = b - 1
	qk = Fn8765(m, bw, jI)
	a = m.M
	b = m.StepsLeft
	if qk == 0 {
		goto E
	}
	if guarded && uint64(o+56) >= m.MaxMem || !guarded && uint64(o+56)|(m.MemSize.Load()-uint64(o+56+2)) >= 1<<48 {
		panic(oob{})
	}
	eM = int32(*(*uint16)(unsafe.Add(a, uint64(o+56))))
	if eM&128 == 0 {
		eP = eM
		goto aB
	}
	if !guarded && uint64(o+136)|(m.MemSize.Load()-uint64(o+136+4)) >= 1<<48 {
		panic(oob{})
	}
	ql = *(*int32)(unsafe.Add(a, uint64(o+136)))
	if ql != 0 {
		eP = eM
		goto aB
	}
	gr = 0
	cO = o + 216
	if !guarded && uint64(cO)|(m.MemSize.Load()-uint64(cO+8)) >= 1<<48 {
		panic(oob{})
	}
	mK = *(*int64)(unsafe.Add(a, uint64(cO)))
	if mK == gr {
		goto aC
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[129]) {
		panic(oob{})
	}
	mL = *(*int64)(unsafe.Add(a, _consts[5]))
	if !guarded && uint64(o+224)|(m.MemSize.Load()-uint64(o+224+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(o+224))) = mL
	gs = gr
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mM = int64(*(*uint16)(unsafe.Add(a, _consts[130])))
	aK = mM & (int64(-1) << (uint(gs) % 64))
	if aK == 0 {
		goto aC
	}
	qm = base.B2i32(aK&255 == 0)
	if aK&255 == 0 {
		goto et
	}
	aL = aK
eu:
	qn = base.B2i32(aL&15 == 0)
	if aL&15 == 0 {
		goto ev
	}
	aM = aL
ew:
	qo = base.B2i32(aM&3 == 0)
	if aM&3 == 0 {
		goto ex
	}
	gt = aM
ey:
	if aK&255 == 0 {
		goto ez
	}
	eN = 0
eA:
	if aL&15 == 0 {
		goto eB
	}
	eO = eN
eC:
	if aM&3 == 0 {
		goto eD
	}
	jJ = eO
eE:
	jK = base.I32_wrap_i64(gt)&1 | jJ ^ 1
	bx = base.I64_extend_i32_u(jK)
	if guarded && uint64(bx<<3+12018992) >= m.MaxMem || !guarded && uint64(bx<<3+12018992)|(m.MemSize.Load()-uint64(bx<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	mN = *(*int64)(unsafe.Add(a, uint64(bx<<3+12018992)))
	mO = *(*int64)(unsafe.Add(a, uint64(cO)))
	by = mN + mO
	if guarded && uint64(by+16) >= m.MaxMem || !guarded && uint64(by+16)|(m.MemSize.Load()-uint64(by+16+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(by+16))) = 0
	bz = by + 8
	if guarded && uint64(bz) >= m.MaxMem || !guarded && uint64(bz)|(m.MemSize.Load()-uint64(bz+8)) >= 1<<48 {
		panic(oob{})
	}
	mP = *(*int64)(unsafe.Add(a, uint64(bz)))
	*(*int64)(unsafe.Add(a, uint64(bz))) = 0
	m.StepsLeft = b - 1
	Fn12418(m, mP)
	a = m.M
	b = m.StepsLeft
	if uint32(jK) < 15 {
		gs = bx + 1
		goto es
	}
aC:
	qp = int32(*(*uint16)(unsafe.Add(a, uint64(o+56))))
	eP = qp
aB:
	if eP&8 == 0 {
		goto eF
	}
eG:
	m.StepsLeft = b - 1
	Fn1759(m, o+80, 6198)
	a = m.M
	b = m.StepsLeft
E:
	goto er
et:
	aL = int64(uint64(aK) >> 8)
	goto eu
ev:
	aM = int64(uint64(aL) >> 4)
	goto ew
ex:
	gt = int64(uint64(aM) >> 2)
	goto ey
ez:
	eN = 8
	goto eA
eB:
	eO = eN | 4
	goto eC
eD:
	jJ = eO | 2
	goto eE
eF:
	if guarded && uint64(o+8) >= m.MaxMem || !guarded && uint64(o+8)|(m.MemSize.Load()-uint64(o+8+8)) >= 1<<48 {
		panic(oob{})
	}
	mQ = *(*int64)(unsafe.Add(a, uint64(o+8)))
	m.StepsLeft = b - 1
	Fn8896(m, mQ+128, -1, 32)
	a = m.M
	b = m.StepsLeft
	goto eG
cD:
	bb = c
	cq = as
	goto l
cE:
	if g != 0 {
		goto eH
	}
eI:
	m.StepsLeft = b - 1
	Fn10640(m, l0, N, N, X, 0)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto F
	}
	bN = c - -64
	jX = 1
	if guarded && uint64(bN) >= m.MaxMem || !guarded && uint64(bN)|(m.MemSize.Load()-uint64(bN+4)) >= 1<<48 {
		panic(oob{})
	}
	qQ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(bN))), base.Ui32(jX)))
	jY = qQ - jX
	if 0 <= jY {
		goto F
	}
	m.StepsLeft = b - 1
	qR = Fn8765(m, bN, jY)
	a = m.M
	b = m.StepsLeft
	if qR == 0 {
		goto F
	}
	if !guarded && uint64(c+56)|(m.MemSize.Load()-uint64(c+56+2)) >= 1<<48 {
		panic(oob{})
	}
	e2 = int32(*(*uint16)(unsafe.Add(a, uint64(c+56))))
	if e2&128 == 0 {
		e5 = e2
		goto aD
	}
	if !guarded && uint64(c+136)|(m.MemSize.Load()-uint64(c+136+4)) >= 1<<48 {
		panic(oob{})
	}
	qS = *(*int32)(unsafe.Add(a, uint64(c+136)))
	if qS != 0 {
		e5 = e2
		goto aD
	}
	gO = 0
	cS = c + 216
	if !guarded && uint64(cS)|(m.MemSize.Load()-uint64(cS+8)) >= 1<<48 {
		panic(oob{})
	}
	nd = *(*int64)(unsafe.Add(a, uint64(cS)))
	if nd == gO {
		goto aE
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[129]) {
		panic(oob{})
	}
	ne = *(*int64)(unsafe.Add(a, _consts[5]))
	if !guarded && uint64(c+224)|(m.MemSize.Load()-uint64(c+224+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+224))) = ne
	gP = gO
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nf = int64(*(*uint16)(unsafe.Add(a, _consts[130])))
	aX = nf & (int64(-1) << (uint(gP) % 64))
	if aX == 0 {
		goto aE
	}
	qT = base.B2i32(aX&255 == 0)
	if aX&255 == 0 {
		goto eK
	}
	aY = aX
eL:
	qU = base.B2i32(aY&15 == 0)
	if aY&15 == 0 {
		goto eM
	}
	aZ = aY
eN:
	qV = base.B2i32(aZ&3 == 0)
	if aZ&3 == 0 {
		goto eO
	}
	gQ = aZ
eP:
	if aX&255 == 0 {
		goto eQ
	}
	e3 = 0
eR:
	if aY&15 == 0 {
		goto eS
	}
	e4 = e3
eT:
	if aZ&3 == 0 {
		goto eU
	}
	jZ = e4
eV:
	j0 = base.I32_wrap_i64(gQ)&1 | jZ ^ 1
	bO = base.I64_extend_i32_u(j0)
	if guarded && uint64(bO<<3+12018992) >= m.MaxMem || !guarded && uint64(bO<<3+12018992)|(m.MemSize.Load()-uint64(bO<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	ng = *(*int64)(unsafe.Add(a, uint64(bO<<3+12018992)))
	nh = *(*int64)(unsafe.Add(a, uint64(cS)))
	bP = ng + nh
	if guarded && uint64(bP+16) >= m.MaxMem || !guarded && uint64(bP+16)|(m.MemSize.Load()-uint64(bP+16+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(bP+16))) = 0
	bQ = bP + 8
	if guarded && uint64(bQ) >= m.MaxMem || !guarded && uint64(bQ)|(m.MemSize.Load()-uint64(bQ+8)) >= 1<<48 {
		panic(oob{})
	}
	ni = *(*int64)(unsafe.Add(a, uint64(bQ)))
	*(*int64)(unsafe.Add(a, uint64(bQ))) = 0
	m.StepsLeft = b - 1
	Fn12418(m, ni)
	a = m.M
	b = m.StepsLeft
	if uint32(j0) < 15 {
		gP = bO + 1
		goto eJ
	}
aE:
	qW = int32(*(*uint16)(unsafe.Add(a, uint64(c+56))))
	e5 = qW
aD:
	if e5&8 == 0 {
		goto eW
	}
eX:
	m.StepsLeft = b - 1
	Fn1759(m, c+80, 6198)
	a = m.M
	b = m.StepsLeft
F:
	goto b
eH:
	dQ = -22
	mR = *(*int64)(unsafe.Add(a, uint64(l0+88)))
	y = mR & -2
	if y == 0 {
		aj = dQ
		goto g
	}
	if guarded && uint64(y+56) >= m.MaxMem || !guarded && uint64(y+56)|(m.MemSize.Load()-uint64(y+56+1)) >= 1<<48 {
		panic(oob{})
	}
	qr = int32(*(*uint8)(unsafe.Add(a, uint64(y+56))))
	if qr&128 == 0 {
		aj = dQ
		goto g
	}
	if !guarded && uint64(y+136)|(m.MemSize.Load()-uint64(y+136+4)) >= 1<<48 {
		panic(oob{})
	}
	qs = *(*int32)(unsafe.Add(a, uint64(y+136)))
	if qs != 0 {
		aj = dQ
		goto g
	}
	if !guarded && uint64(y+232)|(m.MemSize.Load()-uint64(y+232+1)) >= 1<<48 {
		panic(oob{})
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint64(y+232))))
	gu = base.I64_extend_i32_u(eQ)
	m.StepsLeft = b - 1
	f = Fn3506(m, gu+240, 2080)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto eY
	}
eZ:
	if f == 0 {
		goto e0
	}
	gy = 144
	base.MemoryCopy64(m, f+gy, y+gy, int64(96))
	gz = base.I64_extend_i32_u(eQ)
	if gz != 0 {
		goto e1
	}
e2:
	bB = f + 216
	if guarded && uint64(bB) >= m.MaxMem || !guarded && uint64(bB)|(m.MemSize.Load()-uint64(bB+8)) >= 1<<48 {
		panic(oob{})
	}
	mT = *(*int64)(unsafe.Add(a, uint64(bB)))
	if mT == 0 {
		goto aF
	}
	m.StepsLeft = b - 1
	gB = Fn3077(m, 40, 8, 2336)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(bB))) = gB
	if gB == 0 {
		goto e3
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[129]) {
		panic(oob{})
	}
	mU = *(*int64)(unsafe.Add(a, _consts[5]))
	if !guarded && uint64(f+224)|(m.MemSize.Load()-uint64(f+224+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f+224))) = mU
	eR = 0
e4:
	if eR == 0 {
		goto aF
	}
	bC = f + 136
	if guarded && uint64(bC) >= m.MaxMem || !guarded && uint64(bC)|(m.MemSize.Load()-uint64(bC+4)) >= 1<<48 {
		panic(oob{})
	}
	jL = *(*int32)(unsafe.Add(a, uint64(bC)))
	if jL != 0 {
		goto e5
	}
	dR = f + 216
	gC = 0
	mV = *(*int64)(unsafe.Add(a, uint64(dR)))
	if mV != gC {
		goto e6
	}
e7:
	qx = *(*int32)(unsafe.Add(a, uint64(bC)))
	jO = qx
e8:
	if jO == 3 {
		goto e9
	}
fa:
	m.StepsLeft = b - 1
	Fn3483(m, f)
	a = m.M
	b = m.StepsLeft
	aj = base.I64_extend_i32_s(eR)
g:
	if uint64(aj) <= 18446744073709547520 {
		goto fb
	}
	U = 0
fc:
	if U == 0 {
		goto fd
	}
	ak = 12
	if guarded && uint64(E+ak) >= m.MaxMem || !guarded && uint64(E+ak)|(m.MemSize.Load()-uint64(E+ak+4)) >= 1<<48 {
		panic(oob{})
	}
	qO = *(*int32)(unsafe.Add(a, uint64(E+ak)))
	if guarded && uint64(U+8) >= m.MaxMem || !guarded && uint64(U+8)|(m.MemSize.Load()-uint64(U+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(U+8))) = qO
	qP = *(*int32)(unsafe.Add(a, uint64(d)+92))
	if !guarded && uint64(U+ak)|(m.MemSize.Load()-uint64(U+ak+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(U+ak))) = qP
	goto eI
eY:
	cm = 0
	if guarded && uint64(f - -64) >= m.MaxMem || !guarded && uint64(f - -64)|(m.MemSize.Load()-uint64(f - -64 + 4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(f - -64))) = cm
	gv = 104
	aN = f + gv
	if guarded && uint64(aN) >= m.MaxMem || !guarded && uint64(aN)|(m.MemSize.Load()-uint64(aN+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aN))) = aN
	if !guarded && uint64(f+112)|(m.MemSize.Load()-uint64(f+112+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f+112))) = aN
	bA = 0
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f))) = bA
	*(*uint16)(unsafe.Add(a, uint64(f+96))) = uint16(cm)
	*(*int64)(unsafe.Add(a, uint64(f+48))) = 6196
	*(*int64)(unsafe.Add(a, uint64(f+40))) = 6197
	*(*int64)(unsafe.Add(a, uint64(f+24))) = bA
	*(*int64)(unsafe.Add(a, uint64(f+16))) = 849921
	*(*int64)(unsafe.Add(a, uint64(f+8))) = 2282624
	if !guarded && uint64(f+232)|(m.MemSize.Load()-uint64(f+232+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(f+232))) = uint8(eQ)
	*(*int64)(unsafe.Add(a, uint64(f+128))) = bA
	*(*uint16)(unsafe.Add(a, uint64(f+62))) = uint16(cm)
	*(*int32)(unsafe.Add(a, uint64(f+58))) = cm
	*(*int64)(unsafe.Add(a, uint64(f+120))) = bA
	*(*int32)(unsafe.Add(a, uint64(f+68))) = cm
	if !guarded && m.MemSize.Load() < uint64(_consts[129]) {
		panic(oob{})
	}
	mS = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint64(f+72))) = mS
	qt = 136
	*(*uint16)(unsafe.Add(a, uint64(f+56))) = uint16(qt)
	gw = f + 136
	gx = gu + gv
	if gx != bA {
		goto fe
	}
ff:
	*(*int32)(unsafe.Add(a, uint64(gw))) = 0
	goto eZ
fe:
	base.MemoryFill64(m, gw, int32(0), gx)
	goto ff
e0:
	aj = -12
	goto g
e1:
	gA = 240
	base.MemoryCopy64(m, f+gA, y+gA, gz)
	goto e2
aF:
	gJ = l0 + 88
	p = *(*int64)(unsafe.Add(a, uint64(gJ)))
	if p == 0 {
		goto h
	}
	if base.I32_wrap_i64(p&1) != 0 {
		goto h
	}
	if p == 0 {
		goto h
	}
	bJ = p - -64
	jT = 1
	if guarded && uint64(bJ) >= m.MaxMem || !guarded && uint64(bJ)|(m.MemSize.Load()-uint64(bJ+4)) >= 1<<48 {
		panic(oob{})
	}
	qF = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(bJ))), base.Ui32(jT)))
	jU = qF - jT
	if 0 <= jU {
		goto h
	}
	m.StepsLeft = b - 1
	qG = Fn8765(m, bJ, jU)
	a = m.M
	b = m.StepsLeft
	if qG == 0 {
		goto h
	}
	if guarded && uint64(p+56) >= m.MaxMem || !guarded && uint64(p+56)|(m.MemSize.Load()-uint64(p+56+2)) >= 1<<48 {
		panic(oob{})
	}
	eY = int32(*(*uint16)(unsafe.Add(a, uint64(p+56))))
	if eY&128 == 0 {
		e1 = eY
		goto aG
	}
	if !guarded && uint64(p+136)|(m.MemSize.Load()-uint64(p+136+4)) >= 1<<48 {
		panic(oob{})
	}
	qH = *(*int32)(unsafe.Add(a, uint64(p+136)))
	if qH != 0 {
		e1 = eY
		goto aG
	}
	gK = 0
	cR = p + 216
	if !guarded && uint64(cR)|(m.MemSize.Load()-uint64(cR+8)) >= 1<<48 {
		panic(oob{})
	}
	m6 = *(*int64)(unsafe.Add(a, uint64(cR)))
	if m6 == gK {
		goto aH
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[129]) {
		panic(oob{})
	}
	m7 = *(*int64)(unsafe.Add(a, _consts[5]))
	if !guarded && uint64(p+224)|(m.MemSize.Load()-uint64(p+224+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(p+224))) = m7
	gL = gK
fg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m8 = int64(*(*uint16)(unsafe.Add(a, _consts[130])))
	aU = m8 & (int64(-1) << (uint(gL) % 64))
	if aU == 0 {
		goto aH
	}
	qI = base.B2i32(aU&255 == 0)
	if aU&255 == 0 {
		goto fh
	}
	aV = aU
fi:
	qJ = base.B2i32(aV&15 == 0)
	if aV&15 == 0 {
		goto fj
	}
	aW = aV
fk:
	qK = base.B2i32(aW&3 == 0)
	if aW&3 == 0 {
		goto fl
	}
	gM = aW
fm:
	if aU&255 == 0 {
		goto fn
	}
	eZ = 0
fo:
	if aV&15 == 0 {
		goto fp
	}
	e0 = eZ
fq:
	if aW&3 == 0 {
		goto fr
	}
	jV = e0
fs:
	jW = base.I32_wrap_i64(gM)&1 | jV ^ 1
	bK = base.I64_extend_i32_u(jW)
	if guarded && uint64(bK<<3+12018992) >= m.MaxMem || !guarded && uint64(bK<<3+12018992)|(m.MemSize.Load()-uint64(bK<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	m9 = *(*int64)(unsafe.Add(a, uint64(bK<<3+12018992)))
	na = *(*int64)(unsafe.Add(a, uint64(cR)))
	bL = m9 + na
	if guarded && uint64(bL+16) >= m.MaxMem || !guarded && uint64(bL+16)|(m.MemSize.Load()-uint64(bL+16+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(bL+16))) = 0
	bM = bL + 8
	if guarded && uint64(bM) >= m.MaxMem || !guarded && uint64(bM)|(m.MemSize.Load()-uint64(bM+8)) >= 1<<48 {
		panic(oob{})
	}
	nb = *(*int64)(unsafe.Add(a, uint64(bM)))
	*(*int64)(unsafe.Add(a, uint64(bM))) = 0
	m.StepsLeft = b - 1
	Fn12418(m, nb)
	a = m.M
	b = m.StepsLeft
	if uint32(jW) < 15 {
		gL = bK + 1
		goto fg
	}
aH:
	qL = int32(*(*uint16)(unsafe.Add(a, uint64(p+56))))
	e1 = qL
aG:
	if e1&8 == 0 {
		goto ft
	}
fu:
	m.StepsLeft = b - 1
	Fn1759(m, p+80, 6198)
	a = m.M
	b = m.StepsLeft
h:
	*(*int64)(unsafe.Add(a, uint64(gJ))) = f
	gN = l0 + 129
	qM = int32(*(*uint16)(unsafe.Add(a, uint64(gN))))
	qN = qM | 32768
	*(*uint16)(unsafe.Add(a, uint64(gN))) = uint16(qN)
	aj = f
	goto g
e3:
	eR = -12
	goto e4
e5:
	jO = jL
	goto e8
e6:
	gD = gC
fv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = *(*int64)(unsafe.Add(a, uint64(dR)))
	if !guarded && m.MemSize.Load() < uint64(_consts[137]) {
		panic(oob{})
	}
	mW = int64(*(*uint16)(unsafe.Add(a, _consts[130])))
	aO = mW & (int64(-1) << (uint(gD) % 64))
	if aO == 0 {
		gF = bD
		goto fw
	}
	qu = base.B2i32(aO&255 == 0)
	if aO&255 == 0 {
		goto fx
	}
	aP = aO
fy:
	qv = base.B2i32(aP&15 == 0)
	if aP&15 == 0 {
		goto fz
	}
	aQ = aP
fA:
	qw = base.B2i32(aQ&3 == 0)
	if aQ&3 == 0 {
		goto fB
	}
	gE = aQ
fC:
	if aO&255 == 0 {
		goto fD
	}
	eS = 0
fE:
	if aP&15 == 0 {
		goto fF
	}
	eT = eS
fG:
	if aQ&3 == 0 {
		goto fH
	}
	jM = eT
fI:
	jN = base.I32_wrap_i64(gE)&1 | jM ^ 1
	bE = base.I64_extend_i32_u(jN)
	if guarded && uint64(bE<<3+12018992) >= m.MaxMem || !guarded && uint64(bE<<3+12018992)|(m.MemSize.Load()-uint64(bE<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	cP = *(*int64)(unsafe.Add(a, uint64(bE<<3+12018992)))
	if guarded && uint64(cP+bD+8) >= m.MaxMem || !guarded && uint64(cP+bD+8)|(m.MemSize.Load()-uint64(cP+bD+8+8)) >= 1<<48 {
		panic(oob{})
	}
	mX = *(*int64)(unsafe.Add(a, uint64(cP+bD+8)))
	m.StepsLeft = b - 1
	Fn12418(m, mX)
	a = m.M
	b = m.StepsLeft
	if uint32(jN) < 15 {
		gD = bE + 1
		goto fv
	}
	mY = *(*int64)(unsafe.Add(a, uint64(dR)))
	gF = mY
fw:
	m.StepsLeft = b - 1
	Fn3084(m, gF)
	a = m.M
	b = m.StepsLeft
	goto e7
fx:
	aP = int64(uint64(aO) >> 8)
	goto fy
fz:
	aQ = int64(uint64(aP) >> 4)
	goto fA
fB:
	gE = int64(uint64(aQ) >> 2)
	goto fC
fD:
	eS = 8
	goto fE
fF:
	eT = eS | 4
	goto fG
fH:
	jM = eT | 2
	goto fI
e9:
	r = *(*int64)(unsafe.Add(a, uint64(f+152)))
	if r == 0 {
		goto G
	}
	bF = r - -64
	jP = 1
	if guarded && uint64(bF) >= m.MaxMem || !guarded && uint64(bF)|(m.MemSize.Load()-uint64(bF+4)) >= 1<<48 {
		panic(oob{})
	}
	qy = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(bF))), base.Ui32(jP)))
	jQ = qy - jP
	if 0 <= jQ {
		goto G
	}
	m.StepsLeft = b - 1
	qz = Fn8765(m, bF, jQ)
	a = m.M
	b = m.StepsLeft
	if qz == 0 {
		goto G
	}
	if guarded && uint64(r+56) >= m.MaxMem || !guarded && uint64(r+56)|(m.MemSize.Load()-uint64(r+56+2)) >= 1<<48 {
		panic(oob{})
	}
	eU = int32(*(*uint16)(unsafe.Add(a, uint64(r+56))))
	if eU&128 == 0 {
		eX = eU
		goto aI
	}
	if !guarded && uint64(r+136)|(m.MemSize.Load()-uint64(r+136+4)) >= 1<<48 {
		panic(oob{})
	}
	qA = *(*int32)(unsafe.Add(a, uint64(r+136)))
	if qA != 0 {
		eX = eU
		goto aI
	}
	gG = 0
	cQ = r + 216
	if !guarded && uint64(cQ)|(m.MemSize.Load()-uint64(cQ+8)) >= 1<<48 {
		panic(oob{})
	}
	mZ = *(*int64)(unsafe.Add(a, uint64(cQ)))
	if mZ == gG {
		goto aJ
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[129]) {
		panic(oob{})
	}
	m0 = *(*int64)(unsafe.Add(a, _consts[5]))
	if !guarded && uint64(r+224)|(m.MemSize.Load()-uint64(r+224+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(r+224))) = m0
	gH = gG
fJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m1 = int64(*(*uint16)(unsafe.Add(a, _consts[130])))
	aR = m1 & (int64(-1) << (uint(gH) % 64))
	if aR == 0 {
		goto aJ
	}
	qB = base.B2i32(aR&255 == 0)
	if aR&255 == 0 {
		goto fK
	}
	aS = aR
fL:
	qC = base.B2i32(aS&15 == 0)
	if aS&15 == 0 {
		goto fM
	}
	aT = aS
fN:
	qD = base.B2i32(aT&3 == 0)
	if aT&3 == 0 {
		goto fO
	}
	gI = aT
fP:
	if aR&255 == 0 {
		goto fQ
	}
	eV = 0
fR:
	if aS&15 == 0 {
		goto fS
	}
	eW = eV
fT:
	if aT&3 == 0 {
		goto fU
	}
	jR = eW
fV:
	jS = base.I32_wrap_i64(gI)&1 | jR ^ 1
	bG = base.I64_extend_i32_u(jS)
	if guarded && uint64(bG<<3+12018992) >= m.MaxMem || !guarded && uint64(bG<<3+12018992)|(m.MemSize.Load()-uint64(bG<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	m2 = *(*int64)(unsafe.Add(a, uint64(bG<<3+12018992)))
	m3 = *(*int64)(unsafe.Add(a, uint64(cQ)))
	bH = m2 + m3
	if guarded && uint64(bH+16) >= m.MaxMem || !guarded && uint64(bH+16)|(m.MemSize.Load()-uint64(bH+16+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(bH+16))) = 0
	bI = bH + 8
	if guarded && uint64(bI) >= m.MaxMem || !guarded && uint64(bI)|(m.MemSize.Load()-uint64(bI+8)) >= 1<<48 {
		panic(oob{})
	}
	m4 = *(*int64)(unsafe.Add(a, uint64(bI)))
	*(*int64)(unsafe.Add(a, uint64(bI))) = 0
	m.StepsLeft = b - 1
	Fn12418(m, m4)
	a = m.M
	b = m.StepsLeft
	if uint32(jS) < 15 {
		gH = bG + 1
		goto fJ
	}
aJ:
	qE = int32(*(*uint16)(unsafe.Add(a, uint64(r+56))))
	eX = qE
aI:
	if eX&8 == 0 {
		goto fW
	}
fX:
	m.StepsLeft = b - 1
	Fn1759(m, r+80, 6198)
	a = m.M
	b = m.StepsLeft
G:
	goto fa
fK:
	aS = int64(uint64(aR) >> 8)
	goto fL
fM:
	aT = int64(uint64(aS) >> 4)
	goto fN
fO:
	gI = int64(uint64(aT) >> 2)
	goto fP
fQ:
	eV = 8
	goto fR
fS:
	eW = eV | 4
	goto fT
fU:
	jR = eW | 2
	goto fV
fW:
	if guarded && uint64(r+8) >= m.MaxMem || !guarded && uint64(r+8)|(m.MemSize.Load()-uint64(r+8+8)) >= 1<<48 {
		panic(oob{})
	}
	m5 = *(*int64)(unsafe.Add(a, uint64(r+8)))
	m.StepsLeft = b - 1
	Fn8896(m, m5+128, -1, 32)
	a = m.M
	b = m.StepsLeft
	goto fX
fh:
	aV = int64(uint64(aU) >> 8)
	goto fi
fj:
	aW = int64(uint64(aV) >> 4)
	goto fk
fl:
	gM = int64(uint64(aW) >> 2)
	goto fm
fn:
	eZ = 8
	goto fo
fp:
	e0 = eZ | 4
	goto fq
fr:
	jV = e0 | 2
	goto fs
ft:
	if guarded && uint64(p+8) >= m.MaxMem || !guarded && uint64(p+8)|(m.MemSize.Load()-uint64(p+8+8)) >= 1<<48 {
		panic(oob{})
	}
	nc = *(*int64)(unsafe.Add(a, uint64(p+8)))
	m.StepsLeft = b - 1
	Fn8896(m, nc+128, -1, 32)
	a = m.M
	b = m.StepsLeft
	goto fu
fb:
	U = aj + 144
	goto fc
fd:
	bb = c
	cq = as
	goto l
eK:
	aY = int64(uint64(aX) >> 8)
	goto eL
eM:
	aZ = int64(uint64(aY) >> 4)
	goto eN
eO:
	gQ = int64(uint64(aZ) >> 2)
	goto eP
eQ:
	e3 = 8
	goto eR
eS:
	e4 = e3 | 4
	goto eT
eU:
	jZ = e4 | 2
	goto eV
eW:
	nj = *(*int64)(unsafe.Add(a, uint64(c+8)))
	m.StepsLeft = b - 1
	Fn8896(m, nj+128, -1, 32)
	a = m.M
	b = m.StepsLeft
	goto eX
cF:
	z = al + 12
	gR = m.G0
	a0 = gR - 16
	m.G0 = a0
	e7 = int32(*(*uint16)(unsafe.Add(a, uint64(l0+120))))
	if e7 != 0 {
		goto fY
	}
	dS = 14
fZ:
	j1 = 0
	j2 = 0 + base.I32_wrap_i64(dS)
	if guarded {
		if uint64(gR)+uint64(_consts[102]) >= m.MaxMem {
			panic(oob{})
		}
	}
	e8 = j1 - j2
	dx = j1
	dT = dS + 4
f0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(a0)|(m.MemSize.Load()-uint64(a0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(a0)+12)) = 0
	j3 = dx + j2
	qZ = *(*int32)(unsafe.Add(a, uint64(l0+112)))
	q0 = *(*int32)(unsafe.Add(a, uint64(l0+116)))
	if 4 <= e8+(qZ-q0) {
		goto f1
	}
	if l0 == 0 {
		goto aK
	}
	gT = a0 + 12
	m.StepsLeft = b - 1
	q1 = Fn12056(m, l0, j3, gT, 4)
	a = m.M
	b = m.StepsLeft
	if 0 <= q1 {
		goto f2
	}
	gU = 0
f3:
	a1 = gU
f4:
	if a1 == 0 {
		goto aK
	}
	if dx != 28 {
		goto f5
	}
aK:
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(z))) = 0
aL:
	m.G0 = a0 + 16
	if guarded && uint64(al) >= m.MaxMem || !guarded && uint64(al)|(m.MemSize.Load()-uint64(al+14)) >= 1<<48 {
		panic(oob{})
	}
	q2 = int32(*(*uint16)(unsafe.Add(a, uint64(al)+12)))
	fa = q2
	goto cG
fY:
	if !(uint32(e7) <= 3) {
		dS = (base.I64_extend_i32_u(e7) + 4294967292) & 4294967295
		goto fZ
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[123]) {
		panic(oob{})
	}
	qX = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	if qX == 0 {
		goto f6
	}
f7:
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(z))) = 0
	goto aL
f6:
	qY = 1
	*(*uint8)(unsafe.Add(a, _consts[124])) = uint8(qY)
	gS = 0
	m.StepsLeft = b - 1
	Fn427(m, 835376, 7659, gS, gS)
	a = m.M
	b = m.StepsLeft
	goto f7
f8:
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(z)+2)) = uint16(dT)
	*(*uint16)(unsafe.Add(a, uint64(z))) = uint16(e9)
	goto aL
f5:
	if guarded && uint64(a1+2) >= m.MaxMem || !guarded && uint64(a1+2)|(m.MemSize.Load()-uint64(a1+2+2)) >= 1<<48 {
		panic(oob{})
	}
	e9 = int32(*(*uint16)(unsafe.Add(a, uint64(a1+2))))
	if base.B2i32(e9 != 43144)&base.B2i32(e9 != 129) == 0 {
		goto f9
	}
	goto f8
f1:
	nn = *(*int64)(unsafe.Add(a, uint64(l0+200)))
	a1 = nn + base.I64_extend_i32_s(j3)
	goto f4
f2:
	gU = gT
	goto f3
f9:
	j4 = 4
	e8 = e8 - j4
	dx = dx + j4
	dT = dT + 4
	goto f0
cH:
	if fa != 8 {
		fb = 0
		goto aj
	}
	if guarded && uint64(ad+1) >= m.MaxMem || !guarded && uint64(ad+1)|(m.MemSize.Load()-uint64(ad+1+1)) >= 1<<48 {
		panic(oob{})
	}
	q3 = int32(*(*uint8)(unsafe.Add(a, uint64(ad+1))))
	fb = q3
	goto aj
cI:
	j9 = 2
	goto cJ
cK:
	at = 2048
	goto cL
cM:
	au = at | 8192
	goto f
cN:
	cW = int64(*(*uint32)(unsafe.Add(a, uint64(l0+184))))
	if guarded && uint64(a2+cW+32) >= m.MaxMem || !guarded && uint64(a2+cW+32)|(m.MemSize.Load()-uint64(a2+cW+32+4)) >= 1<<48 {
		panic(oob{})
	}
	ke = *(*int32)(unsafe.Add(a, uint64(a2+cW+32)))
	kf = base.B2i32(ke&1073741823-ke>>30 != 1)
	goto cO
cP:
	fd = kg
	goto cQ
cR:
	m.StepsLeft = b - 1
	kh = Fn12079(m, l0, (fd+63)&524224, 0, 2080)
	a = m.M
	b = m.StepsLeft
	if kh != 0 {
		dy = kh
		goto w
	}
	nr = *(*int64)(unsafe.Add(a, uint64(l0+192)))
	gV = nr
	goto cS
cT:
	*(*int32)(unsafe.Add(a, uint64(bR))) = ki & -8129
	goto cU
cV:
	kk = ff | 1024
	*(*uint16)(unsafe.Add(a, uint64(gW))) = uint16(kk)
	rd = int32(*(*uint16)(unsafe.Add(a, uint64(l0+174))))
	*(*uint16)(unsafe.Add(a, uint64(l0+166))) = uint16(rd)
	re = *(*int32)(unsafe.Add(a, uint64(l0+170)))
	*(*int32)(unsafe.Add(a, uint64(l0+162))) = re
	kl = kk
	goto cW
cX:
	rg = int32(*(*uint8)(unsafe.Add(a, uint64(l0+126))))
	if rg&1 == 0 {
		dW = dU
		dX = dV
		goto aM
	}
	if !guarded && uint64(an+32)|(m.MemSize.Load()-uint64(an+32+4)) >= 1<<48 {
		panic(oob{})
	}
	km = *(*int32)(unsafe.Add(a, uint64(an+32)))
	if km&1073741823-km>>30 == 1 {
		dW = dU
		dX = dV
		goto aM
	}
	kn = 0
	m.StepsLeft = b - 1
	ko = Fn12079(m, l0, kn, kn, 2080)
	a = m.M
	b = m.StepsLeft
	if ko != 0 {
		fg = ko
		goto al
	}
	nt = int64(*(*uint32)(unsafe.Add(a, uint64(l0+184))))
	nu = *(*int64)(unsafe.Add(a, uint64(l0+192)))
	dW = nu
	dX = nt
aM:
	bS = dW + dX + 24
	if guarded && uint64(bS) >= m.MaxMem || !guarded && uint64(bS)|(m.MemSize.Load()-uint64(bS+4)) >= 1<<48 {
		panic(oob{})
	}
	rh = *(*int32)(unsafe.Add(a, uint64(bS)))
	*(*int32)(unsafe.Add(a, uint64(bS))) = rh | au
	fh = 0
	goto cY
cZ:
	kv = ku | -2147483648
	goto c0
c1:
	kz = kx | 64
	if guarded && uint64(l-7) >= m.MaxMem || !guarded && uint64(l-7)|(m.MemSize.Load()-uint64(l-7+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l-7))) = uint8(kz)
	rt = *(*int32)(unsafe.Add(a, uint64(O)))
	fj = rt
	kA = kz
	goto c2
c3:
	ru = kA | 8
	if guarded && uint64(l-7) >= m.MaxMem || !guarded && uint64(l-7)|(m.MemSize.Load()-uint64(l-7+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l-7))) = uint8(ru)
	rv = *(*int32)(unsafe.Add(a, uint64(O)))
	fk = rv
	goto c4
c5:
	bi = int32(*(*uint16)(unsafe.Add(a, uint64(l0+168))))
	rx = int32(*(*uint8)(unsafe.Add(a, uint64(K))))
	ry = rx | 4
	*(*uint8)(unsafe.Add(a, uint64(K))) = uint8(ry)
	if bi <= 20360 {
		goto ga
	}
	if bi != 20361 {
		goto gb
	}
	cn = 4
p:
	if guarded && uint64(l-5) >= m.MaxMem || !guarded && uint64(l-5)|(m.MemSize.Load()-uint64(l-5+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l-5))) = uint8(cn)
	rA = int32(*(*uint16)(unsafe.Add(a, uint64(l0+168))))
	kC = rA
	goto c6
gc:
	cn = 3
	goto p
aN:
	rz = 0
	if guarded && uint64(l-5) >= m.MaxMem || !guarded && uint64(l-5)|(m.MemSize.Load()-uint64(l-5+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l-5))) = uint8(rz)
	fl = -96
	goto c7
ga:
	if bi == 8 {
		cn = 1
		goto p
	}
	if bi != 18312 {
		goto aN
	}
	cn = 5
	goto p
gb:
	if bi == 22629 {
		goto gc
	}
	if bi != 56710 {
		goto aN
	}
	cn = 2
	goto p
c8:
	bb = c
	cq = fl
	goto l
c9:
	kE = 8
	kF = fm<<(uint(kE)%32) | int32(uint32(fm&65280)>>(uint(kE)%32))
	goto da
db:
	rG = 0
	if guarded && uint64(A+6) >= m.MaxMem || !guarded && uint64(A+6)|(m.MemSize.Load()-uint64(A+6+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(A+6))) = uint16(rG)
	goto x
dc:
	g8 = base.I64_extend_i32_u((fn+17)<<8) + (base.I64_extend_i32_u(int32(0)) + (base.I64_extend_i32_u(dA) + base.I64_extend_i32_u(dz)))
	g9 = 32
	ha = g8&4294967295 + int64(uint64(g8)>>(uint(g9)%64))
	kH = base.I32_wrap_i64(int64(uint64(ha)>>(uint(g9)%64)) + ha)
	kI = -1
	kJ = 16
	rI = int32(uint32(kH^kI-base.I32_rotl(kH, kJ)^kI) >> (uint(kJ) % 32))
	if guarded && uint64(A+6) >= m.MaxMem || !guarded && uint64(A+6)|(m.MemSize.Load()-uint64(A+6+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(A+6))) = uint16(rI)
	goto x
dd:
	bV = A + 6
	co = 0
	if guarded && uint64(bV) >= m.MaxMem || !guarded && uint64(bV)|(m.MemSize.Load()-uint64(bV+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(bV))) = uint16(co)
	bW = *(*int64)(unsafe.Add(a, uint64(l0+192)))
	hc = int64(*(*uint16)(unsafe.Add(a, uint64(l0+170))))
	V = bW + hc
	bX = int64(*(*uint16)(unsafe.Add(a, uint64(l0+132))))
	fo = base.I32_wrap_i64(bX - hc)
	c1 = int64(*(*uint16)(unsafe.Add(a, uint64(l0+134))))
	if guarded && uint64(c1+(bW+bX)) >= m.MaxMem || !guarded && uint64(c1+(bW+bX))|(m.MemSize.Load()-uint64(c1+(bW+bX)+2)) >= 1<<48 {
		panic(oob{})
	}
	rJ = int32(*(*uint16)(unsafe.Add(a, uint64(c1+(bW+bX)))))
	kM = rJ ^ -1
	if fo <= co {
		fv = co
		goto aO
	}
	rK = base.B2i32(V&1 == 0)
	if V&1 == 0 {
		goto gd
	}
	if guarded && uint64(V) >= m.MaxMem || !guarded && uint64(V)|(m.MemSize.Load()-uint64(V+1)) >= 1<<48 {
		panic(oob{})
	}
	rL = int32(*(*uint8)(unsafe.Add(a, uint64(V))))
	cp = fo - 1
	dB = rL << 8
	W = V + 1
ge:
	if uint32(cp) < 2 {
		fs = cp
		dC = dB
		a3 = W
		goto aP
	}
	if W&2 == 0 {
		goto gf
	}
	if guarded && uint64(W) >= m.MaxMem || !guarded && uint64(W)|(m.MemSize.Load()-uint64(W+2)) >= 1<<48 {
		panic(oob{})
	}
	rM = int32(*(*uint16)(unsafe.Add(a, uint64(W))))
	bj = cp - 2
	fp = dB + rM
	bY = W + 2
gg:
	if 4 <= uint32(bj) {
		goto gh
	}
	ao = bY
	fr = fp
gi:
	if bj&2 == 0 {
		goto gj
	}
	if guarded && uint64(ao) >= m.MaxMem || !guarded && uint64(ao)|(m.MemSize.Load()-uint64(ao+2)) >= 1<<48 {
		panic(oob{})
	}
	rO = int32(*(*uint16)(unsafe.Add(a, uint64(ao))))
	fs = bj
	dC = fr + rO
	a3 = ao + 2
aP:
	if fs&1 != 0 {
		goto gk
	}
	ft = dC
gl:
	kS = 16
	fu = int32(uint32(base.I32_rotl(ft, kS)+ft) >> (uint(kS) % 32))
	if V&1 == 0 {
		fv = fu
		goto aO
	}
	kT = 8
	fv = fu<<(uint(kT)%32) | int32(uint32(fu)>>(uint(kT)%32))
aO:
	kU = kM + fv&65535
	hd = base.I64_extend_i32_u((fn+17)<<8) + (base.I64_extend_i32_u(kU+base.B2i32(uint32(kU) < uint32(kM))) + (base.I64_extend_i32_u(dA) + base.I64_extend_i32_u(dz)))
	he = 32
	hf = hd&4294967295 + int64(uint64(hd)>>(uint(he)%64))
	kV = base.I32_wrap_i64(int64(uint64(hf)>>(uint(he)%64)) + hf)
	kW = -1
	kX = 16
	kY = int32(uint32(kV^kW-base.I32_rotl(kV, kX)) >> (uint(kX) % 32))
	if kY != 0 {
		goto gm
	}
	kZ = kW
gn:
	*(*uint16)(unsafe.Add(a, uint64(bV))) = uint16(kZ)
	goto x
gd:
	cp = fo
	dB = co
	W = V
	goto ge
gf:
	bj = cp
	fp = dB
	bY = W
	goto gg
gh:
	if guarded {
		if uint64(bY) >= m.MaxMem {
			panic(oob{})
		}
	}
	bZ = bY
	kN = fp
	kO = co
gp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kP = kN + kO
	if !guarded && uint64(bZ)|(m.MemSize.Load()-uint64(bZ+4)) >= 1<<48 {
		panic(oob{})
	}
	rN = *(*int32)(unsafe.Add(a, uint64(bZ)))
	fq = kP + rN
	kQ = base.B2i32(uint32(fq) < uint32(kP))
	dZ = bZ + 4
	if uint64(dZ) < uint64(bY+base.I64_extend_i32_u(bj&2147483644)) {
		bZ = dZ
		kN = fq
		kO = kQ
		goto gp
	}
	kR = fq + kQ
	ao = dZ
	fr = kR&65535 + int32(uint32(kR)>>16)
	goto gi
gj:
	fs = bj
	dC = fr
	a3 = ao
	goto aP
gk:
	if guarded && uint64(a3) >= m.MaxMem || !guarded && uint64(a3)|(m.MemSize.Load()-uint64(a3+1)) >= 1<<48 {
		panic(oob{})
	}
	rP = int32(*(*uint8)(unsafe.Add(a, uint64(a3))))
	ft = dC + rP
	goto gl
gm:
	kZ = kY
	goto gn
de:
	if h != 0 {
		goto gq
	}
gr:
	if c == 0 {
		goto H
	}
	b1 = c - -64
	k3 = 1
	if guarded && uint64(b1) >= m.MaxMem || !guarded && uint64(b1)|(m.MemSize.Load()-uint64(b1+4)) >= 1<<48 {
		panic(oob{})
	}
	rW = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(b1))), base.Ui32(k3)))
	k4 = rW - k3
	if 0 <= k4 {
		goto H
	}
	m.StepsLeft = b - 1
	rX = Fn8765(m, b1, k4)
	a = m.M
	b = m.StepsLeft
	if rX == 0 {
		goto H
	}
	fw = int32(*(*uint16)(unsafe.Add(a, uint64(c+56))))
	if fw&128 == 0 {
		fz = fw
		goto aQ
	}
	if !guarded && uint64(c+136)|(m.MemSize.Load()-uint64(c+136+4)) >= 1<<48 {
		panic(oob{})
	}
	rY = *(*int32)(unsafe.Add(a, uint64(c+136)))
	if rY != 0 {
		fz = fw
		goto aQ
	}
	hk = 0
	c7 = c + 216
	if !guarded && uint64(c7)|(m.MemSize.Load()-uint64(c7+8)) >= 1<<48 {
		panic(oob{})
	}
	nG = *(*int64)(unsafe.Add(a, uint64(c7)))
	if nG == hk {
		goto aR
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[129]) {
		panic(oob{})
	}
	nH = *(*int64)(unsafe.Add(a, _consts[5]))
	if !guarded && uint64(c+224)|(m.MemSize.Load()-uint64(c+224+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+224))) = nH
	hl = hk
gs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nI = int64(*(*uint16)(unsafe.Add(a, _consts[130])))
	a6 = nI & (int64(-1) << (uint(hl) % 64))
	if a6 == 0 {
		goto aR
	}
	rZ = base.B2i32(a6&255 == 0)
	if a6&255 == 0 {
		goto gt
	}
	a7 = a6
gu:
	r0 = base.B2i32(a7&15 == 0)
	if a7&15 == 0 {
		goto gv
	}
	a8 = a7
gw:
	r1 = base.B2i32(a8&3 == 0)
	if a8&3 == 0 {
		goto gx
	}
	hm = a8
gy:
	if a6&255 == 0 {
		goto gz
	}
	fx = 0
gA:
	if a7&15 == 0 {
		goto gB
	}
	fy = fx
gC:
	if a8&3 == 0 {
		goto gD
	}
	k5 = fy
gE:
	k6 = base.I32_wrap_i64(hm)&1 | k5 ^ 1
	b2 = base.I64_extend_i32_u(k6)
	if guarded && uint64(b2<<3+12018992) >= m.MaxMem || !guarded && uint64(b2<<3+12018992)|(m.MemSize.Load()-uint64(b2<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	nJ = *(*int64)(unsafe.Add(a, uint64(b2<<3+12018992)))
	nK = *(*int64)(unsafe.Add(a, uint64(c7)))
	b3 = nJ + nK
	if guarded && uint64(b3+16) >= m.MaxMem || !guarded && uint64(b3+16)|(m.MemSize.Load()-uint64(b3+16+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b3+16))) = 0
	b4 = b3 + 8
	if guarded && uint64(b4) >= m.MaxMem || !guarded && uint64(b4)|(m.MemSize.Load()-uint64(b4+8)) >= 1<<48 {
		panic(oob{})
	}
	nL = *(*int64)(unsafe.Add(a, uint64(b4)))
	*(*int64)(unsafe.Add(a, uint64(b4))) = 0
	m.StepsLeft = b - 1
	Fn12418(m, nL)
	a = m.M
	b = m.StepsLeft
	if uint32(k6) < 15 {
		hl = b2 + 1
		goto gs
	}
aR:
	r2 = int32(*(*uint16)(unsafe.Add(a, uint64(c+56))))
	fz = r2
aQ:
	if fz&8 == 0 {
		goto gF
	}
gG:
	m.StepsLeft = b - 1
	Fn1759(m, c+80, 6198)
	a = m.M
	b = m.StepsLeft
H:
	if l0 == 0 {
		goto I
	}
	b5 = l0 + 212
	if !guarded && uint64(b5)|(m.MemSize.Load()-uint64(b5+4)) >= 1<<48 {
		panic(oob{})
	}
	r3 = *(*int32)(unsafe.Add(a, uint64(b5)))
	if r3 == 1 {
		goto aS
	}
	k7 = 1
	k8 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(b5))), base.Ui32(k7)))
	if k8 == k7 {
		goto aS
	}
	if 0 < k8 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn8760(m, b5, 3)
	a = m.M
	b = m.StepsLeft
gH:
	goto dw
gq:
	m.StepsLeft = b - 1
	rV = Fn16370(m, 2284136, 860340)
	a = m.M
	b = m.StepsLeft
	if rV != 0 {
		goto gI
	}
gJ:
	if guarded && uint64(h+560) >= m.MaxMem || !guarded && uint64(h+560)|(m.MemSize.Load()-uint64(h+560+8)) >= 1<<48 {
		panic(oob{})
	}
	nF = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(h+560))), base.Ui64(int64(1))))
	goto gr
gI:
	if guarded && uint64(h+248) >= m.MaxMem || !guarded && uint64(h+248)|(m.MemSize.Load()-uint64(h+248+8)) >= 1<<48 {
		panic(oob{})
	}
	c6 = *(*int64)(unsafe.Add(a, uint64(h+248)))
	if guarded && uint64(c6+2344) >= m.MaxMem || !guarded && uint64(c6+2344)|(m.MemSize.Load()-uint64(c6+2344+8)) >= 1<<48 {
		panic(oob{})
	}
	nD = *(*int64)(unsafe.Add(a, uint64(c6+2344)))
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(v)+8)) = nD
	*(*int64)(unsafe.Add(a, uint64(v))) = h + 256
	nE = m.G0
	hj = 16
	a5 = nE - hj
	m.G0 = a5
	if guarded && uint64(a5) >= m.MaxMem || !guarded && uint64(a5)|(m.MemSize.Load()-uint64(a5+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a5)+8)) = v
	m.StepsLeft = b - 1
	Fn1592(m, 953354, v)
	a = m.M
	b = m.StepsLeft
	m.G0 = a5 + hj
	goto gJ
gt:
	a7 = int64(uint64(a6) >> 8)
	goto gu
gv:
	a8 = int64(uint64(a7) >> 4)
	goto gw
gx:
	hm = int64(uint64(a8) >> 2)
	goto gy
gz:
	fx = 8
	goto gA
gB:
	fy = fx | 4
	goto gC
gD:
	k5 = fy | 2
	goto gE
gF:
	nM = *(*int64)(unsafe.Add(a, uint64(c+8)))
	m.StepsLeft = b - 1
	Fn8896(m, nM+128, -1, 32)
	a = m.M
	b = m.StepsLeft
	goto gG
I:
	goto gH
aS:
	m.StepsLeft = b - 1
	Fn12064(m, l0)
	a = m.M
	b = m.StepsLeft
	goto I
df:
	if base.I32_wrap_i64(d0)&1 == 0 {
		goto gK
	}
gL:
	*(*int64)(unsafe.Add(a, uint64(l0+88))) = 0
	goto dg
gK:
	m.StepsLeft = b - 1
	Fn12418(m, d0)
	a = m.M
	b = m.StepsLeft
	goto gL
dh:
	if !guarded && uint64(l0+216)|(m.MemSize.Load()-uint64(l0+216+8)) >= 1<<48 {
		panic(oob{})
	}
	nO = *(*int64)(unsafe.Add(a, uint64(l0+216)))
	m.StepsLeft = b - 1
	Fn12062(m, nO)
	a = m.M
	b = m.StepsLeft
	r9 = 0
	*(*uint8)(unsafe.Add(a, uint64(ho))) = uint8(r9)
	goto di
dj:
	if 0 < la {
		goto y
	}
	m.StepsLeft = b - 1
	Fn8760(m, ap, 3)
	a = m.M
	b = m.StepsLeft
	goto y
dk:
	*(*int32)(unsafe.Add(a, uint64(l0+144))) = 0
	fB = fA & 65151
	goto dl
dm:
	lc = -32768
	goto dn
do:
	m.StepsLeft = b - 1
	Fn12058(m, l0, fC, 839862)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dp:
	db = *(*int64)(unsafe.Add(a, uint64(c+16)))
	if guarded && uint64(db&-4) >= m.MaxMem || !guarded && uint64(db&-4)|(m.MemSize.Load()-uint64(db&-4+4)) >= 1<<48 {
		panic(oob{})
	}
	sf = *(*int32)(unsafe.Add(a, uint64(db&-4)))
	if sf&4 != 0 {
		goto gM
	}
	le = bh
gN:
	lf = le
	goto dq
gM:
	le = 0
	goto gN
dr:
	li = lg
	goto ds
dt:
	m.StepsLeft = b - 1
	Fn9371(m, a9, 16)
	a = m.M
	b = m.StepsLeft
	goto du
aq:
	if guarded && uint64(h+576) >= m.MaxMem || !guarded && uint64(h+576)|(m.MemSize.Load()-uint64(h+576+8)) >= 1<<48 {
		panic(oob{})
	}
	oc = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(h+576))), base.Ui64(int64(1))))
	goto c
dv:
	if guarded && uint64(h+166) >= m.MaxMem || !guarded && uint64(h+166)|(m.MemSize.Load()-uint64(h+166+1)) >= 1<<48 {
		panic(oob{})
	}
	lm = int32(*(*uint8)(unsafe.Add(a, uint64(h+166))))
	switch lm - 2 {
	case 0:
		goto gO
	case 1:
		goto gP
	default:
	}
	sq = int32(*(*uint8)(unsafe.Add(a, _consts[138])))
	if sq == 0 {
		goto gQ
	}
gR:
	ss = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if ss != 0 {
		goto c
	}
	st = 1
	*(*uint8)(unsafe.Add(a, _consts[139])) = uint8(st)
	hz = 0
	m.StepsLeft = b - 1
	Fn427(m, 953545, 696, hz, hz)
	a = m.M
	b = m.StepsLeft
	goto c
gO:
	dg = int64(*(*uint32)(unsafe.Add(a, uint64(c3+12))))
	if guarded && uint64(dg<<3+12018992) >= m.MaxMem || !guarded && uint64(dg<<3+12018992)|(m.MemSize.Load()-uint64(dg<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	n3 = *(*int64)(unsafe.Add(a, uint64(dg<<3+12018992)))
	if guarded && uint64(h+144) >= m.MaxMem || !guarded && uint64(h+144)|(m.MemSize.Load()-uint64(h+144+8)) >= 1<<48 {
		panic(oob{})
	}
	n4 = *(*int64)(unsafe.Add(a, uint64(h+144)))
	ag = n3 + n4
	n5 = 0
	if guarded && uint64(ag+24) >= m.MaxMem || !guarded && uint64(ag+24)|(m.MemSize.Load()-uint64(ag+24+8)) >= 1<<48 {
		panic(oob{})
	}
	n6 = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(ag+24))), base.Ui64(base.I64_extend_i32_u(dF))))
	if guarded && uint64(ag+16) >= m.MaxMem || !guarded && uint64(ag+16)|(m.MemSize.Load()-uint64(ag+16+8)) >= 1<<48 {
		panic(oob{})
	}
	n7 = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(ag+16))), base.Ui64(int64(1))))
	goto c
gP:
	df = int64(*(*uint32)(unsafe.Add(a, uint64(c3+12))))
	if guarded && uint64(df<<3+12018992) >= m.MaxMem || !guarded && uint64(df<<3+12018992)|(m.MemSize.Load()-uint64(df<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	nY = *(*int64)(unsafe.Add(a, uint64(df<<3+12018992)))
	if guarded && uint64(h+144) >= m.MaxMem || !guarded && uint64(h+144)|(m.MemSize.Load()-uint64(h+144+8)) >= 1<<48 {
		panic(oob{})
	}
	nZ = *(*int64)(unsafe.Add(a, uint64(h+144)))
	af = nY + nZ
	n0 = 0
	if guarded && uint64(af+24) >= m.MaxMem || !guarded && uint64(af+24)|(m.MemSize.Load()-uint64(af+24+8)) >= 1<<48 {
		panic(oob{})
	}
	n1 = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(af+24))), base.Ui64(base.I64_extend_i32_u(dF))))
	if guarded && uint64(af+16) >= m.MaxMem || !guarded && uint64(af+16)|(m.MemSize.Load()-uint64(af+16+8)) >= 1<<48 {
		panic(oob{})
	}
	n2 = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(af+16))), base.Ui64(int64(1))))
	goto c
gQ:
	sr = 1
	*(*uint8)(unsafe.Add(a, _consts[138])) = uint8(sr)
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+20)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(v)+16)) = lm
	d1 = 16
	hy = v + d1
	n8 = m.G0
	ba = n8 - d1
	m.G0 = ba
	if guarded && uint64(ba) >= m.MaxMem || !guarded && uint64(ba)|(m.MemSize.Load()-uint64(ba+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ba)+8)) = hy
	m.StepsLeft = b - 1
	Fn1592(m, 953488, hy)
	a = m.M
	b = m.StepsLeft
	m.G0 = ba + d1
	goto gR
cs:
	if cq != -40 {
		n = bb
		goto k
	}
	if guarded && uint64(l1+592) >= m.MaxMem || !guarded && uint64(l1+592)|(m.MemSize.Load()-uint64(l1+592+8)) >= 1<<48 {
		panic(oob{})
	}
	oe = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(l1+592))), base.Ui64(int64(1))))
	n = bb
	goto k
cd:
	bd = int64(uint64(bc) >> 8)
	goto ce
cf:
	be = int64(uint64(bd) >> 4)
	goto cg
ch:
	hD = int64(uint64(be) >> 2)
	goto ci
cj:
	fF = 8
	goto ck
cl:
	fG = fF | 4
	goto cm
cn:
	lp = fG | 2
	goto co
cp:
	if guarded && uint64(n+8) >= m.MaxMem || !guarded && uint64(n+8)|(m.MemSize.Load()-uint64(n+8+8)) >= 1<<48 {
		panic(oob{})
	}
	om = *(*int64)(unsafe.Add(a, uint64(n+8)))
	m.StepsLeft = b - 1
	Fn8896(m, om+128, -1, 32)
	a = m.M
	b = m.StepsLeft
	goto cq
u:
	goto cr
ah:
	m.StepsLeft = b - 1
	Fn12064(m, l0)
	a = m.M
	b = m.StepsLeft
	goto u
q:
	goto b
K:
	m.StepsLeft = b - 1
	Fn12064(m, l0)
	a = m.M
	b = m.StepsLeft
	goto q
}
func Fn11433(m *base.Module, l0 int64, l1 int64) int32 {
	c := m.StepsLeft
	b := m.M
	var aI, cq, q, y, cr, aJ, aK, cs, aL, aM, ct, aN, aO, cu, aP, aQ int32
	var cv, aR, al, cw, cx, cy, aS, V, cz, r, k, cA, cB, cC, cD, cE int32
	var aT, cF, cG, cH, aU, cI, aV, W, cJ, cK, cL, aW, z, cM, X, aX int32
	var aY, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int32
	var am, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, j, aZ int32
	var v, df, dg, dh, di, a0, dj, dk, dl, dm, dn, do, dp, dq, a1, a2 int32
	var dr, ds, dt, an, a3, Y, du, dv, a4, a5, dw, dx, dy, s, dz, dA int32
	var dB, dC, dD, dE, dF, dG, dH, ao, o, dI, dJ, dK, i, dL, dM, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej int32
	var ek, el, em, en, eo, ep, ap, g, a6, a7, a8, eq, er, es, et, eu int32
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, w, eZ int32
	var a9, Z, e0, e1, e2, e3, t, e4, e5, e6, e7, u, aq, ar, ba, bb int32
	var e8, as, at, au, e9, fa, fb, fc, fd, bc, bd, fe, be, bf, ff, bg int32
	var bh, fg, fh, fi, fj, fk, fl, fm, fn, bi, fo, fp, av, bj, fq, bk int32
	var bl, aa, bm, bn, bo, aw, bp, bq, fr, fs, br, bs, bt, bu, ax, bv int32
	var bw, ay, ft, bx, by, bz, bA, az, bB, bC, aA, fu, bD, bE, ab, bF int32
	var bG, bH, aB, bI, bJ, fv, fw, bK, h int32
	var fx, fy, fz, fA, fB, fC, fD, fE, fF, ac, d, bL, f, p, e, bM int64
	var aC, fG, A, bN, B, aD, bO, bP, bQ, C, bR, ad, ae, bS, bT, fH int64
	var bU, aE, fI, bV, D, bW, aF, fJ, bX, E, bY, aG, fK, F, bZ, G int64
	var x, fL, fM, fN, af, ag, H, I, b0, b1, b2, fO, fP, a, ah, ai int64
	var aj, b3, J, ak, K, b4, b5, L, aH, l, b6, n, N, b7, b8, b9 int64
	var O, ca, cb, cc, P, cd, ce, cf, cg, Q, ch, R, S, ci, cj, fQ int64
	var ck, T, cl, cm, fR, cn, U, co, fS, fT, cp, fU int64
	if guarded && uint64(l0+88) >= m.MaxMem || !guarded && uint64(l0+88)|(m.MemSize.Load()-uint64(l0+88+4)) >= 1<<48 {
		panic(oob{})
	}
	aI = *(*int32)(unsafe.Add(b, uint64(l0+88)))
	switch aI - 256 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
	}
	switch aI - 4 {
	case 0, 2:
		goto y
	default:
	}
d:
	ac = l0 + 128
	if !guarded && uint64(ac)|(m.MemSize.Load()-uint64(ac+4)) >= 1<<48 {
		panic(oob{})
	}
	cq = *(*int32)(unsafe.Add(b, uint64(ac)))
	if cq == 0 {
		goto g
	}
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(b, uint64(l1)))
	bL = l0 + 124
	f = l0 + 152
	p = l0 + 96
	e = 0
	q = 0
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	y = *(*int32)(unsafe.Add(b, uint64(l0+88)))
	switch y - 1 {
	case 0:
		goto A
	case 1:
		goto B
	case 2, 8:
		goto C
	case 3, 5:
		goto D
	case 4:
		goto E
	case 6:
		goto F
	case 7:
		goto G
	default:
	}
	switch y - 256 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	default:
	}
	r = *(*int32)(unsafe.Add(b, uint64(bL)))
	a = d + base.I64_extend_i32_u(r*base.I32_wrap_i64(e))
	k = -22
	switch y - 512 {
	case 0:
		goto K
	case 1:
		goto L
	case 2, 80, 115, 129:
		goto a
	case 3:
		goto M
	case 4:
		goto N
	case 5:
		goto O
	case 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 119, 120, 121, 122, 123, 124, 125, 126, 127:
		h = k
		goto b
	case 32:
		goto P
	case 64:
		goto Q
	case 81:
		goto R
	case 82:
		goto S
	case 96:
		goto T
	case 97:
		goto U
	case 112:
		goto V
	case 113:
		goto W
	case 114:
		goto X
	case 116:
		goto Y
	case 117:
		goto Z
	case 118:
		goto aa
	case 128:
		goto ab
	case 130:
		goto ac
	case 131:
		goto ad
	default:
	}
	switch y - 262 {
	case 0:
		goto ae
	case 1:
		goto af
	default:
		h = k
	case 10:
		goto a
	case 11:
		goto ag
	}
b:
	m.StepsLeft = c
	return h
y:
	if !guarded && uint64(l0+128)|(m.MemSize.Load()-uint64(l0+128+4)) >= 1<<48 {
		panic(oob{})
	}
	fT = int64(*(*uint32)(unsafe.Add(b, uint64(l0+128))))
	cp = fT << 2
	if cp == 0 {
		h = 0
		goto b
	}
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	fU = *(*int64)(unsafe.Add(b, uint64(l1)))
	bK = 0
	base.MemoryFill64(m, fU, bK, cp)
	m.StepsLeft = c
	return bK
g:
	h = 0
	goto b
x:
	if !guarded && uint64(l0+104)|(m.MemSize.Load()-uint64(l0+104+8)) >= 1<<48 {
		panic(oob{})
	}
	fD = *(*int64)(unsafe.Add(b, uint64(l0+104)))
	if fD != 4294967295 {
		goto d
	}
	fE = *(*int64)(unsafe.Add(b, uint64(l0+96)))
	if fE != 0 {
		goto d
	}
	if !guarded && uint64(l0+152)|(m.MemSize.Load()-uint64(l0+152+8)) >= 1<<48 {
		panic(oob{})
	}
	fF = *(*int64)(unsafe.Add(b, uint64(l0+152)))
	if fF == 1 {
		goto g
	}
	goto d
w:
	if !guarded && uint64(l0+104)|(m.MemSize.Load()-uint64(l0+104+8)) >= 1<<48 {
		panic(oob{})
	}
	fA = *(*int64)(unsafe.Add(b, uint64(l0+104)))
	if fA != 65535 {
		goto d
	}
	fB = *(*int64)(unsafe.Add(b, uint64(l0+96)))
	if fB != 0 {
		goto d
	}
	if !guarded && uint64(l0+152)|(m.MemSize.Load()-uint64(l0+152+8)) >= 1<<48 {
		panic(oob{})
	}
	fC = *(*int64)(unsafe.Add(b, uint64(l0+152)))
	if fC != 1 {
		goto d
	}
	goto g
v:
	if !guarded && uint64(l0+104)|(m.MemSize.Load()-uint64(l0+104+8)) >= 1<<48 {
		panic(oob{})
	}
	fx = *(*int64)(unsafe.Add(b, uint64(l0+104)))
	if fx != 255 {
		goto d
	}
	fy = *(*int64)(unsafe.Add(b, uint64(l0+96)))
	if fy != 0 {
		goto d
	}
	if !guarded && uint64(l0+152)|(m.MemSize.Load()-uint64(l0+152+8)) >= 1<<48 {
		panic(oob{})
	}
	fz = *(*int64)(unsafe.Add(b, uint64(l0+152)))
	if fz != 1 {
		goto d
	}
	goto g
a:
	co = e + 1
	fS = int64(*(*uint32)(unsafe.Add(b, uint64(ac))))
	if uint64(co) < uint64(fS) {
		e = co
		q = q + 1
		goto z
	}
	goto g
i:
	U = d + e<<2
	bF = *(*int32)(unsafe.Add(b, uint64(p)))
	if bF < ab {
		goto ah
	}
	bG = bF
ai:
	bH = *(*int32)(unsafe.Add(b, uint64(bM)))
	if ab < bH {
		goto aj
	}
	aB = bH
ak:
	if guarded && uint64(U) >= m.MaxMem || !guarded && uint64(U)|(m.MemSize.Load()-uint64(U+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(U))) = aB
	bI = *(*int32)(unsafe.Add(b, uint64(p)))
	bJ = aB - bI
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+4)) >= 1<<48 {
		panic(oob{})
	}
	fv = *(*int32)(unsafe.Add(b, uint64(f)))
	fw = base.I32_rem_u_s(bJ, fv)
	*(*int32)(unsafe.Add(b, uint64(U))) = bI - fw + bJ
	goto a
j:
	bE = bD + base.I32_wrap_i64(int64(uint64(cn)>>1))
	if guarded && uint64(d+e<<2) >= m.MaxMem || !guarded && uint64(d+e<<2)|(m.MemSize.Load()-uint64(d+e<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(d+e<<2))) = bE
	ab = bE
	goto i
k:
	T = e + d
	bA = int32(*(*uint8)(unsafe.Add(b, uint64(p))))
	az = bz & 255
	if uint32(az) < uint32(bA) {
		goto al
	}
	bB = az
am:
	bC = int32(*(*uint8)(unsafe.Add(b, uint64(bU))))
	if uint32(az) < uint32(bC) {
		goto an
	}
	aA = bC
ao:
	if guarded && uint64(T) >= m.MaxMem || !guarded && uint64(T)|(m.MemSize.Load()-uint64(T+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(T))) = uint8(aA)
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	cl = *(*int64)(unsafe.Add(b, uint64(f)))
	cm = *(*int64)(unsafe.Add(b, uint64(p)))
	fu = base.I32_div_u_s((aA-base.I32_wrap_i64(cm))&255, base.I32_wrap_i64(cl))
	fR = cl*base.I64_extend_i32_u(fu) + cm
	*(*uint8)(unsafe.Add(b, uint64(T))) = uint8(fR)
	goto a
l:
	by = bx + base.I32_wrap_i64(int64(uint64(ck)>>1))
	if guarded && uint64(e+d) >= m.MaxMem || !guarded && uint64(e+d)|(m.MemSize.Load()-uint64(e+d+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(e+d))) = uint8(by)
	bz = by
	goto k
m:
	S = d + e<<1
	bu = int32(*(*uint16)(unsafe.Add(b, uint64(p))))
	ax = bt & 65535
	if uint32(ax) < uint32(bu) {
		goto ap
	}
	bv = ax
aq:
	bw = int32(*(*uint16)(unsafe.Add(b, uint64(bW))))
	if uint32(ax) < uint32(bw) {
		goto ar
	}
	ay = bw
as:
	if guarded && uint64(S) >= m.MaxMem || !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(b, uint64(S))) = uint16(ay)
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	ci = *(*int64)(unsafe.Add(b, uint64(f)))
	cj = *(*int64)(unsafe.Add(b, uint64(p)))
	ft = base.I32_div_u_s((ay-base.I32_wrap_i64(cj))&65535, base.I32_wrap_i64(ci))
	fQ = ci*base.I64_extend_i32_u(ft) + cj
	*(*uint16)(unsafe.Add(b, uint64(S))) = uint16(fQ)
	goto a
n:
	R = 1
	bs = br + base.I32_wrap_i64(int64(uint64(ch)>>(uint(R)%64)))
	if guarded && uint64(d+e<<(uint(R)%64)) >= m.MaxMem || !guarded && uint64(d+e<<(uint(R)%64))|(m.MemSize.Load()-uint64(d+e<<(uint(R)%64)+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(b, uint64(d+e<<(uint(R)%64)))) = uint16(bs)
	bt = bs
	goto m
o:
	Q = d + e<<2
	bm = *(*int32)(unsafe.Add(b, uint64(p)))
	if uint32(bm) < uint32(aa) {
		goto at
	}
	bn = bm
au:
	bo = *(*int32)(unsafe.Add(b, uint64(bY)))
	if uint32(aa) < uint32(bo) {
		goto av
	}
	aw = bo
aw:
	if guarded && uint64(Q) >= m.MaxMem || !guarded && uint64(Q)|(m.MemSize.Load()-uint64(Q+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(Q))) = aw
	bp = *(*int32)(unsafe.Add(b, uint64(p)))
	bq = aw - bp
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+4)) >= 1<<48 {
		panic(oob{})
	}
	fr = *(*int32)(unsafe.Add(b, uint64(f)))
	fs = base.I32_rem_u_s(bq, fr)
	*(*int32)(unsafe.Add(b, uint64(Q))) = bp - fs + bq
	goto a
p:
	bl = bk + base.I32_wrap_i64(int64(uint64(cg)>>1))
	if guarded && uint64(d+e<<2) >= m.MaxMem || !guarded && uint64(d+e<<2)|(m.MemSize.Load()-uint64(d+e<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(d+e<<2))) = bl
	aa = bl
	goto o
F:
	aS = -34
	V = *(*int32)(unsafe.Add(b, uint64(bL)))
	if guarded {
		if uint64(d)+uint64(base.I64_extend_i32_u(V*base.I32_wrap_i64(e))) >= m.MaxMem {
			panic(oob{})
		}
	}
	I = 0
ax:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b0 = I + 1
	if !guarded && uint64(d+base.I64_extend_i32_u(V*base.I32_wrap_i64(e))+I)|(m.MemSize.Load()-uint64(d+base.I64_extend_i32_u(V*base.I32_wrap_i64(e))+I+1)) >= 1<<48 {
		panic(oob{})
	}
	cz = int32(*(*uint8)(unsafe.Add(b, uint64(d+base.I64_extend_i32_u(V*base.I32_wrap_i64(e))+I))))
	if cz != 0 {
		I = b0
		goto ax
	}
	b1 = b0 - 1
	b2 = *(*int64)(unsafe.Add(b, uint64(p)))
	if uint64(b1) < uint64(b2) {
		h = aS
		goto b
	}
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+4)) >= 1<<48 {
		panic(oob{})
	}
	fO = int64(*(*uint32)(unsafe.Add(b, uint64(f))))
	fP = base.I64_rem_u_s(b1-b2&4294967295, fO)
	if fP == 0 {
		goto a
	}
	h = aS
	goto b
D:
	if guarded && uint64(d+e<<2) >= m.MaxMem || !guarded && uint64(d+e<<2)|(m.MemSize.Load()-uint64(d+e<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(d+e<<2))) = 0
	goto a
G:
	H = d + e<<2
	if guarded && uint64(H) >= m.MaxMem || !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+4)) >= 1<<48 {
		panic(oob{})
	}
	cx = *(*int32)(unsafe.Add(b, uint64(H)))
	cy = *(*int32)(unsafe.Add(b, uint64(l0+104)))
	*(*int32)(unsafe.Add(b, uint64(H))) = cx & cy
	goto a
C:
	aR = -34
	if guarded && uint64(d+e<<2) >= m.MaxMem || !guarded && uint64(d+e<<2)|(m.MemSize.Load()-uint64(d+e<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	al = *(*int32)(unsafe.Add(b, uint64(d+e<<2)))
	x = base.I64_extend_i32_s(al)
	fL = *(*int64)(unsafe.Add(b, uint64(p)))
	if x < fL {
		h = aR
		goto b
	}
	fM = *(*int64)(unsafe.Add(b, uint64(l0+104)))
	if fM < x {
		h = aR
		goto b
	}
	if 63 < al {
		goto q
	}
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	fN = *(*int64)(unsafe.Add(b, uint64(f)))
	if base.I32_wrap_i64(int64(uint64(fN)>>(uint(base.I64_extend_i32_u(al))%64)))&1 == 0 {
		goto q
	}
	m.StepsLeft = c
	return -22
B:
	G = d + e<<2
	if guarded && uint64(G) >= m.MaxMem || !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+4)) >= 1<<48 {
		panic(oob{})
	}
	cv = *(*int32)(unsafe.Add(b, uint64(G)))
	*(*int32)(unsafe.Add(b, uint64(G))) = base.B2i32(cv != 0)
	goto a
J:
	bY = l0 + 104
	aG = *(*int64)(unsafe.Add(b, uint64(bY)))
	if aG < 0 {
		goto ay
	}
	F = d + e<<2
	if guarded && uint64(F) >= m.MaxMem || !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+4)) >= 1<<48 {
		panic(oob{})
	}
	aP = *(*int32)(unsafe.Add(b, uint64(F)))
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	bZ = *(*int64)(unsafe.Add(b, uint64(f)))
	if base.I64_extend_i32_u(aP) < aG-bZ<<31>>32 {
		cg = bZ
		bk = aP
		goto p
	}
	aQ = base.I32_wrap_i64(aG)
	*(*int32)(unsafe.Add(b, uint64(F))) = aQ
	aa = aQ
	goto o
I:
	bW = l0 + 104
	aF = *(*int64)(unsafe.Add(b, uint64(bW)))
	if aF < 0 {
		goto az
	}
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	bX = *(*int64)(unsafe.Add(b, uint64(f)))
	E = d + e<<1
	if guarded && uint64(E) >= m.MaxMem || !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+2)) >= 1<<48 {
		panic(oob{})
	}
	aN = int32(*(*uint16)(unsafe.Add(b, uint64(E))))
	if base.I64_extend_i32_u(aN)&65535 < aF-bX<<31>>32 {
		ch = bX
		br = aN
		goto n
	}
	aO = base.I32_wrap_i64(aF)
	*(*uint16)(unsafe.Add(b, uint64(E))) = uint16(aO)
	bt = aO
	goto m
H:
	bU = l0 + 104
	aE = *(*int64)(unsafe.Add(b, uint64(bU)))
	if aE < 0 {
		goto aA
	}
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	bV = *(*int64)(unsafe.Add(b, uint64(f)))
	D = e + d
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+1)) >= 1<<48 {
		panic(oob{})
	}
	aL = int32(*(*uint8)(unsafe.Add(b, uint64(D))))
	if base.I64_extend_i32_u(aL)&255 < aE-bV<<31>>32 {
		ck = bV
		bx = aL
		goto l
	}
	aM = base.I32_wrap_i64(aE)
	*(*uint8)(unsafe.Add(b, uint64(D))) = uint8(aM)
	bz = aM
	goto k
E:
	B = d + e<<3
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	aD = *(*int64)(unsafe.Add(b, uint64(f)))
	bO = int64(uint64(aD) >> 1)
	if guarded && uint64(B) >= m.MaxMem || !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+8)) >= 1<<48 {
		panic(oob{})
	}
	bP = *(*int64)(unsafe.Add(b, uint64(B)))
	bQ = bO + bP
	C = *(*int64)(unsafe.Add(b, uint64(l0+104)))
	if bP < C-bO {
		goto aB
	}
	bR = C
aC:
	if C < 0 {
		goto aD
	}
	ad = bR
aE:
	ae = *(*int64)(unsafe.Add(b, uint64(p)))
	if ae < ad {
		goto aF
	}
	bS = ae
aG:
	if ad < C {
		goto aH
	}
	bT = C
aI:
	fH = base.I64_div_u_s(bT-ae, aD&4294967295)
	*(*int64)(unsafe.Add(b, uint64(B))) = fH*aD + ae
	goto a
A:
	bM = l0 + 104
	aC = *(*int64)(unsafe.Add(b, uint64(bM)))
	if aC < 0 {
		goto aJ
	}
	A = d + e<<2
	if guarded && uint64(A) >= m.MaxMem || !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+4)) >= 1<<48 {
		panic(oob{})
	}
	aJ = *(*int32)(unsafe.Add(b, uint64(A)))
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	bN = *(*int64)(unsafe.Add(b, uint64(f)))
	if base.I64_extend_i32_s(aJ) < aC-bN<<31>>32 {
		cn = bN
		bD = aJ
		goto j
	}
	aK = base.I32_wrap_i64(aC)
	*(*int32)(unsafe.Add(b, uint64(A))) = aK
	ab = aK
	goto i
aJ:
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	fG = *(*int64)(unsafe.Add(b, uint64(f)))
	if guarded && uint64(d+e<<2) >= m.MaxMem || !guarded && uint64(d+e<<2)|(m.MemSize.Load()-uint64(d+e<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	cr = *(*int32)(unsafe.Add(b, uint64(d+e<<2)))
	cn = fG
	bD = cr
	goto j
aB:
	bR = bQ
	goto aC
aD:
	ad = bQ
	goto aE
aF:
	bS = ad
	goto aG
aH:
	bT = bS
	goto aI
aA:
	if guarded && uint64(e+d) >= m.MaxMem || !guarded && uint64(e+d)|(m.MemSize.Load()-uint64(e+d+1)) >= 1<<48 {
		panic(oob{})
	}
	cs = int32(*(*uint8)(unsafe.Add(b, uint64(e+d))))
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	fI = *(*int64)(unsafe.Add(b, uint64(f)))
	ck = fI
	bx = cs
	goto l
az:
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	fJ = *(*int64)(unsafe.Add(b, uint64(f)))
	if guarded && uint64(d+e<<1) >= m.MaxMem || !guarded && uint64(d+e<<1)|(m.MemSize.Load()-uint64(d+e<<1+2)) >= 1<<48 {
		panic(oob{})
	}
	ct = int32(*(*uint16)(unsafe.Add(b, uint64(d+e<<1))))
	ch = fJ
	br = ct
	goto n
ay:
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	fK = *(*int64)(unsafe.Add(b, uint64(f)))
	if guarded && uint64(d+e<<2) >= m.MaxMem || !guarded && uint64(d+e<<2)|(m.MemSize.Load()-uint64(d+e<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	cu = *(*int32)(unsafe.Add(b, uint64(d+e<<2)))
	cg = fK
	bk = cu
	goto p
q:
	if y != 3 {
		goto a
	}
	if !guarded && uint64(l0+160)|(m.MemSize.Load()-uint64(l0+160+8)) >= 1<<48 {
		panic(oob{})
	}
	af = *(*int64)(unsafe.Add(b, uint64(l0+160)))
	if guarded && uint64(af+x<<3) >= m.MaxMem || !guarded && uint64(af+x<<3)|(m.MemSize.Load()-uint64(af+x<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	ag = *(*int64)(unsafe.Add(b, uint64(af+x<<3)))
	if guarded && uint64(ag) >= m.MaxMem || !guarded && uint64(ag)|(m.MemSize.Load()-uint64(ag+1)) >= 1<<48 {
		panic(oob{})
	}
	cw = int32(*(*uint8)(unsafe.Add(b, uint64(ag))))
	if cw != 0 {
		goto a
	}
	m.StepsLeft = c
	return -22
aK:
	fk = int32(*(*uint16)(unsafe.Add(b, uint64(a+2))))
	if uint32((fk+28535)&65535) < 28540 {
		goto aL
	}
	if !guarded && uint64(a+8)|(m.MemSize.Load()-uint64(a+8+2)) >= 1<<48 {
		panic(oob{})
	}
	fl = int32(*(*uint16)(unsafe.Add(b, uint64(a+8))))
	if uint32((fl+23535)&65535) < 23540 {
		goto aM
	}
	fm = int32(*(*uint16)(unsafe.Add(b, uint64(a+4))))
	if uint32((fm+28535)&65535) < 28540 {
		goto aN
	}
	if !guarded && uint64(a+10)|(m.MemSize.Load()-uint64(a+10+2)) >= 1<<48 {
		panic(oob{})
	}
	fn = int32(*(*uint16)(unsafe.Add(b, uint64(a+10))))
	if uint32((fn+23535)&65535) < 23540 {
		goto aO
	}
	if !guarded && uint64(a+12)|(m.MemSize.Load()-uint64(a+12+2)) >= 1<<48 {
		panic(oob{})
	}
	bi = int32(*(*uint16)(unsafe.Add(b, uint64(a+12))))
	if bi != 0 {
		goto aP
	}
	if !guarded && uint64(a+14)|(m.MemSize.Load()-uint64(a+14+2)) >= 1<<48 {
		panic(oob{})
	}
	fp = int32(*(*uint16)(unsafe.Add(b, uint64(a+14))))
	if fp == 0 {
		goto r
	}
	m.StepsLeft = c
	return -22
aQ:
	m.StepsLeft = c
	return -22
af:
	if guarded && uint64(a+8) >= m.MaxMem || !guarded && uint64(a+8)|(m.MemSize.Load()-uint64(a+8+4)) >= 1<<48 {
		panic(oob{})
	}
	fi = *(*int32)(unsafe.Add(b, uint64(a+8)))
	if fi == 0 {
		goto aR
	}
	if !guarded && uint64(a+12)|(m.MemSize.Load()-uint64(a+12+4)) >= 1<<48 {
		panic(oob{})
	}
	fj = *(*int32)(unsafe.Add(b, uint64(a+12)))
	if fj == 0 {
		h = k
		goto b
	}
	goto a
ae:
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+4)) >= 1<<48 {
		panic(oob{})
	}
	fg = *(*int32)(unsafe.Add(b, uint64(a)))
	if fg == 0 {
		goto aS
	}
	if !guarded && uint64(a+4)|(m.MemSize.Load()-uint64(a+4+4)) >= 1<<48 {
		panic(oob{})
	}
	fh = *(*int32)(unsafe.Add(b, uint64(a+4)))
	if fh != 0 {
		goto a
	}
	h = k
	goto b
ad:
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+1)) >= 1<<48 {
		panic(oob{})
	}
	bb = int32(*(*uint8)(unsafe.Add(b, uint64(a))))
	if 31 < uint32(bb) {
		goto aT
	}
	if !guarded && uint64(a+4)|(m.MemSize.Load()-uint64(a+4+1)) >= 1<<48 {
		panic(oob{})
	}
	e8 = int32(*(*uint8)(unsafe.Add(b, uint64(a+4))))
	if 7 < uint32(e8) {
		goto aU
	}
	if !guarded && uint64(a+5)|(m.MemSize.Load()-uint64(a+5+1)) >= 1<<48 {
		panic(oob{})
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint64(a+5))))
	if 14 < uint32(as) {
		goto aV
	}
	if !guarded && uint64(a+38)|(m.MemSize.Load()-uint64(a+38+1)) >= 1<<48 {
		panic(oob{})
	}
	at = int32(*(*uint8)(unsafe.Add(b, uint64(a+38))))
	if 10 < uint32(at) {
		goto aW
	}
	if !guarded && uint64(a+71)|(m.MemSize.Load()-uint64(a+71+1)) >= 1<<48 {
		panic(oob{})
	}
	au = int32(*(*uint8)(unsafe.Add(b, uint64(a+71))))
	if 15 < uint32(au) {
		goto aX
	}
	if !guarded && uint64(a+104)|(m.MemSize.Load()-uint64(a+104+1)) >= 1<<48 {
		panic(oob{})
	}
	e9 = int32(*(*uint8)(unsafe.Add(b, uint64(a+104))))
	if 3 < uint32(e9) {
		goto aY
	}
	if !guarded && uint64(a+105)|(m.MemSize.Load()-uint64(a+105+1)) >= 1<<48 {
		panic(oob{})
	}
	fa = int32(*(*uint8)(unsafe.Add(b, uint64(a+105))))
	if 3 < uint32(fa) {
		goto aZ
	}
	if !guarded && uint64(a+181)|(m.MemSize.Load()-uint64(a+181+1)) >= 1<<48 {
		panic(oob{})
	}
	fb = int32(*(*uint8)(unsafe.Add(b, uint64(a+181))))
	if 3 < uint32(fb) {
		goto a0
	}
	if !guarded && uint64(a+182)|(m.MemSize.Load()-uint64(a+182+1)) >= 1<<48 {
		panic(oob{})
	}
	fc = int32(*(*uint8)(unsafe.Add(b, uint64(a+182))))
	if 3 < uint32(fc) {
		goto a1
	}
	if bb&1 == 0 {
		goto a
	}
	if 2 <= uint32(as) {
		goto a2
	}
a3:
	if 2 <= uint32(at) {
		goto a4
	}
a5:
	if uint32(au) < 2 {
		goto a
	}
	ff = int32(*(*uint8)(unsafe.Add(b, uint64(a+72))))
	if guarded {
		if uint64(d+73+base.I64_extend_i32_u(r*q)) >= m.MaxMem {
			panic(oob{})
		}
	}
	P = d + 73 + base.I64_extend_i32_u(r*q)
	cd = base.I64_extend_i32_u(au) - 1
	bg = ff
a6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !guarded && uint64(P)|(m.MemSize.Load()-uint64(P+1)) >= 1<<48 {
		panic(oob{})
	}
	bh = int32(*(*uint8)(unsafe.Add(b, uint64(P))))
	if uint32(bg&255) < uint32(bh) {
		goto a7
	}
	m.StepsLeft = c
	return -22
ab:
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+4)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int32)(unsafe.Add(b, uint64(a)))
	if 1048575 < uint32(u) {
		goto a8
	}
	if !guarded && uint64(a+4)|(m.MemSize.Load()-uint64(a+4+1)) >= 1<<48 {
		panic(oob{})
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint64(a+4))))
	if 2 < uint32(aq) {
		goto a9
	}
	if u&16384 != 0 {
		goto ba
	}
	if !guarded && uint64(a+6)|(m.MemSize.Load()-uint64(a+6+1)) >= 1<<48 {
		panic(oob{})
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint64(a+6))))
	switch aq - 1 {
	case 0:
		goto bb
	case 1:
		goto bc
	default:
	}
	switch ar - 8 {
	case 0, 2:
		goto bd
	default:
		h = k
		goto b
	}
ac:
	if guarded && uint64(a+2) >= m.MaxMem || !guarded && uint64(a+2)|(m.MemSize.Load()-uint64(a+2+1)) >= 1<<48 {
		panic(oob{})
	}
	a7 = int32(*(*uint8)(unsafe.Add(b, uint64(a+2))))
	if 64 < uint32(a7) {
		goto be
	}
	if !guarded && uint64(a+3)|(m.MemSize.Load()-uint64(a+3+1)) >= 1<<48 {
		panic(oob{})
	}
	a8 = int32(*(*uint8)(unsafe.Add(b, uint64(a+3))))
	if 64 < uint32(a8) {
		goto bf
	}
	if 512 < uint32(a7*a8) {
		goto bg
	}
	if !guarded && uint64(a+1040)|(m.MemSize.Load()-uint64(a+1040+1)) >= 1<<48 {
		panic(oob{})
	}
	eq = int32(*(*uint8)(unsafe.Add(b, uint64(a+1040))))
	if 7 < uint32(eq) {
		goto bh
	}
	if !guarded && uint64(a+1042)|(m.MemSize.Load()-uint64(a+1042+1)) >= 1<<48 {
		panic(oob{})
	}
	er = int32(*(*uint8)(unsafe.Add(b, uint64(a+1042))))
	if 0 <= base.I32_extend8_s(er+-64) {
		goto bi
	}
	if !guarded && uint64(a+1043)|(m.MemSize.Load()-uint64(a+1043+1)) >= 1<<48 {
		panic(oob{})
	}
	es = int32(*(*uint8)(unsafe.Add(b, uint64(a+1043))))
	if 0 <= base.I32_extend8_s(es+-64) {
		goto bj
	}
	if !guarded && uint64(a+1045)|(m.MemSize.Load()-uint64(a+1045+1)) >= 1<<48 {
		panic(oob{})
	}
	et = int32(*(*uint8)(unsafe.Add(b, uint64(a+1045))))
	if 0 <= base.I32_extend8_s(et+-64) {
		goto bk
	}
	eu = int32(*(*uint8)(unsafe.Add(b, uint64(a+1044))))
	if 0 <= base.I32_extend8_s(eu+-64) {
		goto bl
	}
	if !guarded && uint64(a+1046)|(m.MemSize.Load()-uint64(a+1046+1)) >= 1<<48 {
		panic(oob{})
	}
	ev = int32(*(*uint8)(unsafe.Add(b, uint64(a+1046))))
	if 0 <= base.I32_extend8_s(ev+-64) {
		goto bm
	}
	if !guarded && uint64(a+1050)|(m.MemSize.Load()-uint64(a+1050+1)) >= 1<<48 {
		panic(oob{})
	}
	ew = int32(*(*uint8)(unsafe.Add(b, uint64(a+1050))))
	if 3 < uint32(ew) {
		goto bn
	}
	ex = int32(*(*uint8)(unsafe.Add(b, uint64(a+1047))))
	if 15 < uint32(ex) {
		goto bo
	}
	ey = int32(*(*uint8)(unsafe.Add(b, uint64(a+1048))))
	if 15 < uint32(ey) {
		goto bp
	}
	ez = int32(*(*uint8)(unsafe.Add(b, uint64(a+1049))))
	if 15 < uint32(ez) {
		goto bq
	}
	if !guarded && uint64(a+1052)|(m.MemSize.Load()-uint64(a+1052+1)) >= 1<<48 {
		panic(oob{})
	}
	eA = int32(*(*uint8)(unsafe.Add(b, uint64(a+1052))))
	if 31 < uint32(eA) {
		goto br
	}
	if guarded {
		if uint64(d)+uint64(base.I64_extend_i32_u(r*q))+1062 >= m.MaxMem {
			panic(oob{})
		}
	}
	aH = 0
bs:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l = aH + (d + base.I64_extend_i32_u(r*q))
	if !guarded && uint64(l+1062)|(m.MemSize.Load()-uint64(l+1062+2)) >= 1<<48 {
		panic(oob{})
	}
	eB = int32(*(*uint16)(unsafe.Add(b, uint64(l+1062))))
	if uint32((eB-256)&65535) < 65025 {
		goto bt
	}
	if !guarded && uint64(l+1064)|(m.MemSize.Load()-uint64(l+1064+2)) >= 1<<48 {
		panic(oob{})
	}
	eC = int32(*(*uint16)(unsafe.Add(b, uint64(l+1064))))
	if uint32((eC+-64)&65535) < 65409 {
		goto bu
	}
	if !guarded && uint64(l+1066)|(m.MemSize.Load()-uint64(l+1066+2)) >= 1<<48 {
		panic(oob{})
	}
	eD = int32(*(*uint16)(unsafe.Add(b, uint64(l+1066))))
	if uint32((eD+-64)&65535) < 65409 {
		goto bv
	}
	if !guarded && uint64(l+1068)|(m.MemSize.Load()-uint64(l+1068+2)) >= 1<<48 {
		panic(oob{})
	}
	eE = int32(*(*uint16)(unsafe.Add(b, uint64(l+1068))))
	if uint32((eE+-64)&65535) < 65409 {
		goto bw
	}
	if !guarded && uint64(l+1070)|(m.MemSize.Load()-uint64(l+1070+2)) >= 1<<48 {
		panic(oob{})
	}
	eF = int32(*(*uint16)(unsafe.Add(b, uint64(l+1070))))
	if uint32((eF+-64)&65535) < 65409 {
		goto bx
	}
	if !guarded && uint64(l+1072)|(m.MemSize.Load()-uint64(l+1072+2)) >= 1<<48 {
		panic(oob{})
	}
	eG = int32(*(*uint16)(unsafe.Add(b, uint64(l+1072))))
	if 7 < uint32(eG) {
		goto by
	}
	if !guarded && uint64(l+1074)|(m.MemSize.Load()-uint64(l+1074+2)) >= 1<<48 {
		panic(oob{})
	}
	eH = int32(*(*uint16)(unsafe.Add(b, uint64(l+1074))))
	if eH != 0 {
		goto bz
	}
	if !guarded && uint64(l+1076)|(m.MemSize.Load()-uint64(l+1076+2)) >= 1<<48 {
		panic(oob{})
	}
	eI = int32(*(*uint16)(unsafe.Add(b, uint64(l+1076))))
	if eI != 0 {
		goto bA
	}
	b6 = aH + 16
	if b6 != 128 {
		aH = b6
		goto bs
	}
	if !guarded && uint64(a+1190)|(m.MemSize.Load()-uint64(a+1190+1)) >= 1<<48 {
		panic(oob{})
	}
	eJ = int32(*(*uint8)(unsafe.Add(b, uint64(a+1190))))
	if 15 < uint32(eJ) {
		goto bB
	}
	if !guarded && uint64(a+1191)|(m.MemSize.Load()-uint64(a+1191+1)) >= 1<<48 {
		panic(oob{})
	}
	eK = int32(*(*uint8)(unsafe.Add(b, uint64(a+1191))))
	if 63 < uint32(eK) {
		goto bC
	}
	if !guarded && uint64(a+1192)|(m.MemSize.Load()-uint64(a+1192+1)) >= 1<<48 {
		panic(oob{})
	}
	eL = int32(*(*uint8)(unsafe.Add(b, uint64(a+1192))))
	if 63 < uint32(eL) {
		goto bD
	}
	if !guarded && uint64(a+1193)|(m.MemSize.Load()-uint64(a+1193+1)) >= 1<<48 {
		panic(oob{})
	}
	eM = int32(*(*uint8)(unsafe.Add(b, uint64(a+1193))))
	if 63 < uint32(eM) {
		goto bE
	}
	if !guarded && uint64(a+1194)|(m.MemSize.Load()-uint64(a+1194+1)) >= 1<<48 {
		panic(oob{})
	}
	eN = int32(*(*uint8)(unsafe.Add(b, uint64(a+1194))))
	if 63 < uint32(eN) {
		goto bF
	}
	if !guarded && uint64(a+1195)|(m.MemSize.Load()-uint64(a+1195+1)) >= 1<<48 {
		panic(oob{})
	}
	eO = int32(*(*uint8)(unsafe.Add(b, uint64(a+1195))))
	if 7 < uint32(eO) {
		goto bG
	}
	if !guarded && uint64(a+1196)|(m.MemSize.Load()-uint64(a+1196+1)) >= 1<<48 {
		panic(oob{})
	}
	eP = int32(*(*uint8)(unsafe.Add(b, uint64(a+1196))))
	if 0 <= base.I32_extend8_s(eP+-64) {
		goto bH
	}
	if !guarded && uint64(a+1197)|(m.MemSize.Load()-uint64(a+1197+1)) >= 1<<48 {
		panic(oob{})
	}
	eQ = int32(*(*uint8)(unsafe.Add(b, uint64(a+1197))))
	if 0 <= base.I32_extend8_s(eQ+-64) {
		goto bI
	}
	if !guarded && uint64(a+1198)|(m.MemSize.Load()-uint64(a+1198+1)) >= 1<<48 {
		panic(oob{})
	}
	eR = int32(*(*uint8)(unsafe.Add(b, uint64(a+1198))))
	if 0 <= base.I32_extend8_s(eR+-64) {
		goto bJ
	}
	if !guarded && uint64(a+1199)|(m.MemSize.Load()-uint64(a+1199+1)) >= 1<<48 {
		panic(oob{})
	}
	eS = int32(*(*uint8)(unsafe.Add(b, uint64(a+1199))))
	if 0 <= base.I32_extend8_s(eS+-64) {
		goto bK
	}
	if !guarded && uint64(a+1200)|(m.MemSize.Load()-uint64(a+1200+1)) >= 1<<48 {
		panic(oob{})
	}
	eT = int32(*(*uint8)(unsafe.Add(b, uint64(a+1200))))
	if 0 <= base.I32_extend8_s(eT+-64) {
		goto bL
	}
	if !guarded && uint64(a+1201)|(m.MemSize.Load()-uint64(a+1201+1)) >= 1<<48 {
		panic(oob{})
	}
	eU = int32(*(*uint8)(unsafe.Add(b, uint64(a+1201))))
	if 0 <= base.I32_extend8_s(eU+-64) {
		goto bM
	}
	if !guarded && uint64(a+1202)|(m.MemSize.Load()-uint64(a+1202+1)) >= 1<<48 {
		panic(oob{})
	}
	eV = int32(*(*uint8)(unsafe.Add(b, uint64(a+1202))))
	if 0 <= base.I32_extend8_s(eV+-64) {
		goto bN
	}
	if !guarded && uint64(a+1203)|(m.MemSize.Load()-uint64(a+1203+1)) >= 1<<48 {
		panic(oob{})
	}
	eW = int32(*(*uint8)(unsafe.Add(b, uint64(a+1203))))
	if 0 <= base.I32_extend8_s(eW+-64) {
		goto bO
	}
	if !guarded && uint64(a+1204)|(m.MemSize.Load()-uint64(a+1204+1)) >= 1<<48 {
		panic(oob{})
	}
	eX = int32(*(*uint8)(unsafe.Add(b, uint64(a+1204))))
	if 0 <= base.I32_extend8_s(eX+-64) {
		goto bP
	}
	if !guarded && uint64(a+1205)|(m.MemSize.Load()-uint64(a+1205+1)) >= 1<<48 {
		panic(oob{})
	}
	eY = int32(*(*uint8)(unsafe.Add(b, uint64(a+1205))))
	if 0 <= base.I32_extend8_s(eY+-64) {
		goto bQ
	}
	w = -22
	if !guarded && uint64(a+1207)|(m.MemSize.Load()-uint64(a+1207+1)) >= 1<<48 {
		panic(oob{})
	}
	eZ = int32(*(*uint8)(unsafe.Add(b, uint64(a+1207))))
	if 3 < uint32(eZ) {
		t = w
		goto f
	}
	if !guarded && uint64(a+1208)|(m.MemSize.Load()-uint64(a+1208+1)) >= 1<<48 {
		panic(oob{})
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint64(a+1208))))
	if 3 < uint32(a9) {
		t = w
		goto f
	}
	Z = 1
bR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	n = base.I64_extend_i32_u(Z - 1)
	if guarded && uint64(a+1209+n) >= m.MaxMem || !guarded && uint64(a+1209+n)|(m.MemSize.Load()-uint64(a+1209+n+1)) >= 1<<48 {
		panic(oob{})
	}
	e0 = int32(*(*uint8)(unsafe.Add(b, uint64(a+1209+n))))
	if 15 < uint32(e0) {
		t = w
		goto f
	}
	if guarded && uint64(n+(a+1217)) >= m.MaxMem || !guarded && uint64(n+(a+1217))|(m.MemSize.Load()-uint64(n+(a+1217)+1)) >= 1<<48 {
		panic(oob{})
	}
	e1 = int32(*(*uint8)(unsafe.Add(b, uint64(n+(a+1217)))))
	if 4 < uint32(e1) {
		t = w
		goto f
	}
	if guarded && uint64(n+(a+1225)) >= m.MaxMem || !guarded && uint64(n+(a+1225))|(m.MemSize.Load()-uint64(n+(a+1225)+1)) >= 1<<48 {
		panic(oob{})
	}
	e2 = int32(*(*uint8)(unsafe.Add(b, uint64(n+(a+1225)))))
	if 15 < uint32(e2) {
		t = w
		goto f
	}
	if guarded && uint64(n+(a+1233)) >= m.MaxMem || !guarded && uint64(n+(a+1233))|(m.MemSize.Load()-uint64(n+(a+1233)+1)) >= 1<<48 {
		panic(oob{})
	}
	e3 = int32(*(*uint8)(unsafe.Add(b, uint64(n+(a+1233)))))
	if 5 <= uint32(e3) {
		t = w
		goto f
	}
	if int32(uint32(Z)>>(uint(a9)%32)) == 0 {
		Z = Z + 1
		goto bR
	}
	t = 0
f:
	if t != 0 {
		h = t
		goto b
	}
	if !guarded && uint64(a+1245)|(m.MemSize.Load()-uint64(a+1245+1)) >= 1<<48 {
		panic(oob{})
	}
	e4 = int32(*(*uint8)(unsafe.Add(b, uint64(a+1245))))
	if 3 < uint32(e4) {
		goto bS
	}
	if !guarded && uint64(a+1246)|(m.MemSize.Load()-uint64(a+1246+1)) >= 1<<48 {
		panic(oob{})
	}
	e5 = int32(*(*uint8)(unsafe.Add(b, uint64(a+1246))))
	if 1 < uint32(e5) {
		goto bT
	}
	if !guarded && uint64(a+1508)|(m.MemSize.Load()-uint64(a+1508+4)) >= 1<<48 {
		panic(oob{})
	}
	e6 = *(*int32)(unsafe.Add(b, uint64(a+1508)))
	if 1048575 < uint32(e6) {
		goto bU
	}
	e7 = int32(*(*uint8)(unsafe.Add(b, uint64(a+1051))))
	if uint32(e7) <= 16 {
		goto a
	}
	h = -22
	goto b
U:
	if guarded && uint64(a+112) >= m.MaxMem || !guarded && uint64(a+112)|(m.MemSize.Load()-uint64(a+112+4)) >= 1<<48 {
		panic(oob{})
	}
	an = *(*int32)(unsafe.Add(b, uint64(a+112)))
	if 1023 < uint32(an) {
		goto bV
	}
	a3 = 36
	if an&a3 == a3 {
		goto bW
	}
	if !guarded && uint64(a+155)|(m.MemSize.Load()-uint64(a+155+1)) >= 1<<48 {
		panic(oob{})
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint64(a+155))))
	if 3 < uint32(Y) {
		goto bX
	}
	du = int32(*(*uint8)(unsafe.Add(b, uint64(a+153))))
	if 2 < uint32(du) {
		goto bY
	}
	dv = int32(*(*uint8)(unsafe.Add(b, uint64(a+154))))
	if 3 < uint32(dv) {
		goto bZ
	}
	if !guarded && uint64(a+156)|(m.MemSize.Load()-uint64(a+156+1)) >= 1<<48 {
		panic(oob{})
	}
	a4 = int32(*(*uint8)(unsafe.Add(b, uint64(a+156))))
	if uint32(Y) <= 1 {
		goto b0
	}
	switch a4 - 10 {
	case 0, 2:
		goto s
	default:
		h = k
		goto b
	}
T:
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+1)) >= 1<<48 {
		panic(oob{})
	}
	dt = int32(*(*uint8)(unsafe.Add(b, uint64(a))))
	if uint32(dt) <= 4 {
		goto a
	}
	h = k
	goto b
b1:
	if !guarded && uint64(a+6)|(m.MemSize.Load()-uint64(a+6+2)) >= 1<<48 {
		panic(oob{})
	}
	ds = int32(*(*uint16)(unsafe.Add(b, uint64(a+6))))
	if 23540 <= uint32((ds+23535)&65535) {
		goto aK
	}
	m.StepsLeft = c
	return -22
aa:
	if guarded && uint64(a+2) >= m.MaxMem || !guarded && uint64(a+2)|(m.MemSize.Load()-uint64(a+2+2)) >= 1<<48 {
		panic(oob{})
	}
	dr = int32(*(*uint16)(unsafe.Add(b, uint64(a+2))))
	if uint32(dr) <= 1 {
		goto a
	}
	h = k
	goto b
Z:
	if guarded && uint64(a+78) >= m.MaxMem || !guarded && uint64(a+78)|(m.MemSize.Load()-uint64(a+78+2)) >= 1<<48 {
		panic(oob{})
	}
	dq = int32(*(*uint16)(unsafe.Add(b, uint64(a+78))))
	if 1 < uint32(dq) {
		goto b2
	}
	if guarded && uint64(a+2) >= m.MaxMem || !guarded && uint64(a+2)|(m.MemSize.Load()-uint64(a+2+1)) >= 1<<48 {
		panic(oob{})
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint64(a+2))))
	if 16 < uint32(a1) {
		goto b3
	}
	a2 = int32(*(*uint8)(unsafe.Add(b, uint64(a+3))))
	if 16 < uint32(a2) {
		goto b4
	}
	if uint32((a1+a2)&255) <= 16 {
		goto a
	}
	h = k
	goto b
X:
	if guarded && uint64(a+20) >= m.MaxMem || !guarded && uint64(a+20)|(m.MemSize.Load()-uint64(a+20+1)) >= 1<<48 {
		panic(oob{})
	}
	dn = int32(*(*uint8)(unsafe.Add(b, uint64(a+20))))
	if 15 < uint32(dn) {
		goto b5
	}
	if guarded && uint64(a+14) >= m.MaxMem || !guarded && uint64(a+14)|(m.MemSize.Load()-uint64(a+14+1)) >= 1<<48 {
		panic(oob{})
	}
	do = int32(*(*uint8)(unsafe.Add(b, uint64(a+14))))
	if do != 0 {
		goto a
	}
	if !guarded && uint64(a+21)|(m.MemSize.Load()-uint64(a+21+1)) >= 1<<48 {
		panic(oob{})
	}
	dp = int32(*(*uint8)(unsafe.Add(b, uint64(a+21))))
	if uint32(dp) <= 15 {
		goto a
	}
	h = k
	goto b
Y:
	if guarded && uint64(a+8) >= m.MaxMem || !guarded && uint64(a+8)|(m.MemSize.Load()-uint64(a+8+1)) >= 1<<48 {
		panic(oob{})
	}
	dm = int32(*(*uint8)(unsafe.Add(b, uint64(a+8))))
	if uint32(dm) <= 16 {
		goto a
	}
	h = k
	goto b
W:
	J = a + 56
	if guarded && uint64(J) >= m.MaxMem || !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+8)) >= 1<<48 {
		panic(oob{})
	}
	ak = *(*int64)(unsafe.Add(b, uint64(J)))
	if ak&64 == 0 {
		goto b6
	}
b7:
	if ak&2048 == 0 {
		goto b8
	}
	if guarded && uint64(a+8) >= m.MaxMem || !guarded && uint64(a+8)|(m.MemSize.Load()-uint64(a+8+1)) >= 1<<48 {
		panic(oob{})
	}
	dj = int32(*(*uint8)(unsafe.Add(b, uint64(a+8))))
	if 19 < uint32(dj) {
		goto b9
	}
	dk = int32(*(*uint8)(unsafe.Add(b, uint64(a+9))))
	if 21 < uint32(dk) {
		h = k
		goto b
	}
	b5 = ak
ca:
	if b5&65536 == 0 {
		goto a
	}
	dl = 0
	if guarded && uint64(a+52) >= m.MaxMem || !guarded && uint64(a+52)|(m.MemSize.Load()-uint64(a+52+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(b, uint64(a+52))) = uint16(dl)
	goto a
V:
	if guarded && uint64(a+22) >= m.MaxMem || !guarded && uint64(a+22)|(m.MemSize.Load()-uint64(a+22+1)) >= 1<<48 {
		panic(oob{})
	}
	df = int32(*(*uint8)(unsafe.Add(b, uint64(a+22))))
	if 64 < uint32(df) {
		goto cb
	}
	if !guarded && uint64(a+32)|(m.MemSize.Load()-uint64(a+32+8)) >= 1<<48 {
		panic(oob{})
	}
	b3 = *(*int64)(unsafe.Add(b, uint64(a+32)))
	if b3&16 == 0 {
		goto cc
	}
cd:
	if b3&64 == 0 {
		goto ce
	}
	dh = int32(*(*uint8)(unsafe.Add(b, uint64(a+23))))
	if uint32(dh) <= 32 {
		goto a
	}
	h = k
	goto b
Q:
	if guarded && uint64(a+1159) >= m.MaxMem || !guarded && uint64(a+1159)|(m.MemSize.Load()-uint64(a+1159+1)) >= 1<<48 {
		panic(oob{})
	}
	aZ = int32(*(*uint8)(unsafe.Add(b, uint64(a+1159))))
	if base.I32_popcnt(aZ) != 1 {
		goto cf
	}
	if aZ&15 == 0 {
		h = k
		goto b
	}
	v = 0
	if guarded && uint64(a+1141) >= m.MaxMem || !guarded && uint64(a+1141)|(m.MemSize.Load()-uint64(a+1141+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(b, uint64(a+1141))) = uint16(v)
	if guarded && uint64(a+38) >= m.MaxMem || !guarded && uint64(a+38)|(m.MemSize.Load()-uint64(a+38+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(b, uint64(a+38))) = uint16(v)
	if guarded && uint64(a+26) >= m.MaxMem || !guarded && uint64(a+26)|(m.MemSize.Load()-uint64(a+26+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(b, uint64(a+26))) = uint16(v)
	if guarded && uint64(a+11) >= m.MaxMem || !guarded && uint64(a+11)|(m.MemSize.Load()-uint64(a+11+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(a+11))) = uint8(v)
	*(*uint8)(unsafe.Add(b, uint64(a+1143))) = uint8(v)
	*(*uint8)(unsafe.Add(b, uint64(a+1147))) = uint8(v)
	goto a
N:
	if guarded && uint64(a+512) >= m.MaxMem || !guarded && uint64(a+512)|(m.MemSize.Load()-uint64(a+512+2)) >= 1<<48 {
		panic(oob{})
	}
	de = int32(*(*uint16)(unsafe.Add(b, uint64(a+512))))
	if 3 < uint32(de) {
		h = k
		goto b
	}
	j = 0
	if guarded && uint64(a+19) >= m.MaxMem || !guarded && uint64(a+19)|(m.MemSize.Load()-uint64(a+19+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(a+19))) = uint8(j)
	if guarded && uint64(a+15) >= m.MaxMem || !guarded && uint64(a+15)|(m.MemSize.Load()-uint64(a+15+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(a+15))) = j
	*(*int32)(unsafe.Add(b, uint64(a+47))) = j
	*(*uint8)(unsafe.Add(b, uint64(a+51))) = uint8(j)
	*(*int32)(unsafe.Add(b, uint64(a+79))) = j
	*(*uint8)(unsafe.Add(b, uint64(a+83))) = uint8(j)
	*(*int32)(unsafe.Add(b, uint64(a+111))) = j
	*(*uint8)(unsafe.Add(b, uint64(a+115))) = uint8(j)
	*(*int32)(unsafe.Add(b, uint64(a+143))) = j
	*(*uint8)(unsafe.Add(b, uint64(a+147))) = uint8(j)
	*(*int32)(unsafe.Add(b, uint64(a+175))) = j
	*(*uint8)(unsafe.Add(b, uint64(a+179))) = uint8(j)
	*(*int32)(unsafe.Add(b, uint64(a+207))) = j
	*(*uint8)(unsafe.Add(b, uint64(a+211))) = uint8(j)
	*(*uint8)(unsafe.Add(b, uint64(a+243))) = uint8(j)
	*(*int32)(unsafe.Add(b, uint64(a+239))) = j
	*(*uint8)(unsafe.Add(b, uint64(a+275))) = uint8(j)
	*(*int32)(unsafe.Add(b, uint64(a+271))) = j
	*(*uint8)(unsafe.Add(b, uint64(a+307))) = uint8(j)
	*(*int32)(unsafe.Add(b, uint64(a+303))) = j
	*(*int32)(unsafe.Add(b, uint64(a+335))) = j
	*(*uint8)(unsafe.Add(b, uint64(a+339))) = uint8(j)
	*(*int32)(unsafe.Add(b, uint64(a+367))) = j
	*(*uint8)(unsafe.Add(b, uint64(a+371))) = uint8(j)
	*(*int32)(unsafe.Add(b, uint64(a+399))) = j
	*(*uint8)(unsafe.Add(b, uint64(a+403))) = uint8(j)
	*(*int32)(unsafe.Add(b, uint64(a+431))) = j
	*(*uint8)(unsafe.Add(b, uint64(a+435))) = uint8(j)
	*(*int32)(unsafe.Add(b, uint64(a+463))) = j
	*(*uint8)(unsafe.Add(b, uint64(a+467))) = uint8(j)
	*(*int32)(unsafe.Add(b, uint64(a+495))) = j
	*(*uint8)(unsafe.Add(b, uint64(a+499))) = uint8(j)
	if !guarded && uint64(a+552)|(m.MemSize.Load()-uint64(a+552+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(a+552))) = j
	goto a
M:
	if guarded && uint64(a+8) >= m.MaxMem || !guarded && uint64(a+8)|(m.MemSize.Load()-uint64(a+8+1)) >= 1<<48 {
		panic(oob{})
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint64(a+8))))
	c2 = base.B2i32(am == 1)
	if c2 == 0 {
		goto cg
	}
ch:
	if !guarded && uint64(a+9)|(m.MemSize.Load()-uint64(a+9+1)) >= 1<<48 {
		panic(oob{})
	}
	c4 = int32(*(*uint8)(unsafe.Add(b, uint64(a+9))))
	if 2 < uint32(c4) {
		goto ci
	}
	if !guarded && uint64(a+11)|(m.MemSize.Load()-uint64(a+11+1)) >= 1<<48 {
		panic(oob{})
	}
	c5 = int32(*(*uint8)(unsafe.Add(b, uint64(a+11))))
	if 2 < uint32(c5) {
		goto cj
	}
	if !guarded && uint64(a+14)|(m.MemSize.Load()-uint64(a+14+1)) >= 1<<48 {
		panic(oob{})
	}
	c6 = int32(*(*uint8)(unsafe.Add(b, uint64(a+14))))
	if 2 < uint32(c6) {
		goto ck
	}
	if !guarded && uint64(a+15)|(m.MemSize.Load()-uint64(a+15+1)) >= 1<<48 {
		panic(oob{})
	}
	c7 = int32(*(*uint8)(unsafe.Add(b, uint64(a+15))))
	if uint32((c7-7)&255) < 243 {
		goto cl
	}
	if !guarded && uint64(a+16)|(m.MemSize.Load()-uint64(a+16+1)) >= 1<<48 {
		panic(oob{})
	}
	c8 = int32(*(*uint8)(unsafe.Add(b, uint64(a+16))))
	if uint32((c8-7)&255) < 243 {
		goto cm
	}
	switch am - 2 {
	case 0, 2:
		goto cn
	default:
	}
	if am == 1 {
		goto co
	}
cp:
	da = 0
	if !guarded && uint64(a+18)|(m.MemSize.Load()-uint64(a+18+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(a+18))) = uint8(da)
co:
	if !guarded && uint64(a+17)|(m.MemSize.Load()-uint64(a+17+1)) >= 1<<48 {
		panic(oob{})
	}
	db = int32(*(*uint8)(unsafe.Add(b, uint64(a+17))))
	if 31 < uint32(db) {
		goto cq
	}
	if !guarded && uint64(a+18)|(m.MemSize.Load()-uint64(a+18+1)) >= 1<<48 {
		panic(oob{})
	}
	dc = int32(*(*uint8)(unsafe.Add(b, uint64(a+18))))
	if 31 < uint32(dc) {
		h = -22
		goto b
	}
	dd = 0
	if !guarded && uint64(a+19)|(m.MemSize.Load()-uint64(a+19+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(a+19))) = uint8(dd)
	goto a
O:
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+2)) >= 1<<48 {
		panic(oob{})
	}
	c0 = int32(*(*uint16)(unsafe.Add(b, uint64(a))))
	if 7 < uint32(c0) {
		goto cr
	}
	if !guarded && uint64(a+2)|(m.MemSize.Load()-uint64(a+2+2)) >= 1<<48 {
		panic(oob{})
	}
	c1 = int32(*(*uint16)(unsafe.Add(b, uint64(a+2))))
	if uint32(c1) <= 7 {
		goto a
	}
	h = k
	goto b
L:
	if guarded && uint64(a+2) >= m.MaxMem || !guarded && uint64(a+2)|(m.MemSize.Load()-uint64(a+2+1)) >= 1<<48 {
		panic(oob{})
	}
	cS = int32(*(*uint8)(unsafe.Add(b, uint64(a+2))))
	if 7 < uint32(cS) {
		goto cs
	}
	if !guarded && uint64(a+3)|(m.MemSize.Load()-uint64(a+3+1)) >= 1<<48 {
		panic(oob{})
	}
	cT = int32(*(*uint8)(unsafe.Add(b, uint64(a+3))))
	if 31 < uint32(cT) {
		goto ct
	}
	if !guarded && uint64(a+4)|(m.MemSize.Load()-uint64(a+4+1)) >= 1<<48 {
		panic(oob{})
	}
	cU = int32(*(*uint8)(unsafe.Add(b, uint64(a+4))))
	if 31 < uint32(cU) {
		goto cu
	}
	if !guarded && uint64(a+5)|(m.MemSize.Load()-uint64(a+5+1)) >= 1<<48 {
		panic(oob{})
	}
	cV = int32(*(*uint8)(unsafe.Add(b, uint64(a+5))))
	if 2 < uint32(cV) {
		goto cv
	}
	if !guarded && uint64(a+6)|(m.MemSize.Load()-uint64(a+6+1)) >= 1<<48 {
		panic(oob{})
	}
	cW = int32(*(*uint8)(unsafe.Add(b, uint64(a+6))))
	if uint32((cW-26)&255) < 168 {
		goto cw
	}
	if !guarded && uint64(a+7)|(m.MemSize.Load()-uint64(a+7+1)) >= 1<<48 {
		panic(oob{})
	}
	cX = int32(*(*uint8)(unsafe.Add(b, uint64(a+7))))
	if uint32((cX-26)&255) < 204 {
		goto cx
	}
	if !guarded && uint64(a+8)|(m.MemSize.Load()-uint64(a+8+1)) >= 1<<48 {
		panic(oob{})
	}
	cY = int32(*(*uint8)(unsafe.Add(b, uint64(a+8))))
	if uint32((cY-13)&255) < 231 {
		goto cy
	}
	if !guarded && uint64(a+9)|(m.MemSize.Load()-uint64(a+9+1)) >= 1<<48 {
		panic(oob{})
	}
	cZ = int32(*(*uint8)(unsafe.Add(b, uint64(a+9))))
	if 231 <= uint32((cZ-13)&255) {
		goto a
	}
	h = k
	goto b
K:
	if guarded && uint64(a+8) >= m.MaxMem || !guarded && uint64(a+8)|(m.MemSize.Load()-uint64(a+8+1)) >= 1<<48 {
		panic(oob{})
	}
	aU = int32(*(*uint8)(unsafe.Add(b, uint64(a+8))))
	if aU != 0 {
		goto cz
	}
	if !guarded && uint64(a+1032)|(m.MemSize.Load()-uint64(a+1032+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(a+1032))) = 0
	aV = 0
	*(*uint8)(unsafe.Add(b, uint64(a+11))) = uint8(aV)
	base.MemoryFill64(m, a+12, aV, int64(1020))
cA:
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+1)) >= 1<<48 {
		panic(oob{})
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint64(a))))
	switch W - 44 {
	case 0, 39, 42, 56, 66, 74, 78, 84, 90, 91, 94, 95:
		goto t
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 40, 41, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 57, 58, 59, 60, 61, 62, 63, 64, 65, 67, 68, 69, 70, 71, 72, 73, 75, 76, 77, 79, 80, 81, 82, 83, 85, 86, 87, 88, 89, 92, 93:
		goto cB
	default:
	}
	if W == 244 {
		goto t
	}
cB:
	cJ = 0
	*(*uint8)(unsafe.Add(b, uint64(a+6))) = uint8(cJ)
	cK = 1
	*(*uint16)(unsafe.Add(b, uint64(a+4))) = uint16(cK)
	ah = a + 1044
	if !guarded && uint64(ah)|(m.MemSize.Load()-uint64(ah+4)) >= 1<<48 {
		panic(oob{})
	}
	cL = *(*int32)(unsafe.Add(b, uint64(ah)))
	*(*int32)(unsafe.Add(b, uint64(ah))) = cL & -3
t:
	ai = a + 1044
	if !guarded && uint64(ai)|(m.MemSize.Load()-uint64(ai+4)) >= 1<<48 {
		panic(oob{})
	}
	aW = *(*int32)(unsafe.Add(b, uint64(ai)))
	z = int32(*(*uint8)(unsafe.Add(b, uint64(a+4))))
	cM = base.B2i32(uint32(z) < 3)
	if uint32(z) < 3 {
		goto cC
	}
	X = aW
cD:
	aX = X & 16
	if aX|cM != 0 {
		goto cE
	}
cF:
	if uint32(W) <= 121 {
		goto cG
	}
	if uint32(W) <= 243 {
		goto cH
	}
	if uint32(z) <= 3 {
		goto h
	}
	m.StepsLeft = c
	return -22
P:
	if guarded && uint64(a+8) >= m.MaxMem || !guarded && uint64(a+8)|(m.MemSize.Load()-uint64(a+8+4)) >= 1<<48 {
		panic(oob{})
	}
	cF = *(*int32)(unsafe.Add(b, uint64(a+8)))
	if uint32(cF) < 3 {
		goto cI
	}
	if !guarded && uint64(a+12)|(m.MemSize.Load()-uint64(a+12+4)) >= 1<<48 {
		panic(oob{})
	}
	cG = *(*int32)(unsafe.Add(b, uint64(a+12)))
	if cG == 0 {
		goto cJ
	}
	if !guarded && uint64(a+16)|(m.MemSize.Load()-uint64(a+16+4)) >= 1<<48 {
		panic(oob{})
	}
	cH = *(*int32)(unsafe.Add(b, uint64(a+16)))
	if cH != 0 {
		goto a
	}
	h = k
	goto b
S:
	if guarded && uint64(a+26) >= m.MaxMem || !guarded && uint64(a+26)|(m.MemSize.Load()-uint64(a+26+1)) >= 1<<48 {
		panic(oob{})
	}
	cC = int32(*(*uint8)(unsafe.Add(b, uint64(a+26))))
	if 3 < uint32(cC) {
		goto cK
	}
	if guarded && uint64(a+25) >= m.MaxMem || !guarded && uint64(a+25)|(m.MemSize.Load()-uint64(a+25+1)) >= 1<<48 {
		panic(oob{})
	}
	cD = int32(*(*uint8)(unsafe.Add(b, uint64(a+25))))
	if 2 < uint32((cD-1)&255) {
		goto cL
	}
	if guarded && uint64(a+24) >= m.MaxMem || !guarded && uint64(a+24)|(m.MemSize.Load()-uint64(a+24+1)) >= 1<<48 {
		panic(oob{})
	}
	cE = int32(*(*uint8)(unsafe.Add(b, uint64(a+24))))
	if 2 < uint32((cE-1)&255) {
		h = k
		goto b
	}
	aT = 0
	if !guarded && uint64(a+31)|(m.MemSize.Load()-uint64(a+31+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(a+31))) = uint8(aT)
	*(*int32)(unsafe.Add(b, uint64(a+27))) = aT
	goto a
R:
	if guarded && uint64(a+10) >= m.MaxMem || !guarded && uint64(a+10)|(m.MemSize.Load()-uint64(a+10+1)) >= 1<<48 {
		panic(oob{})
	}
	cB = int32(*(*uint8)(unsafe.Add(b, uint64(a+10))))
	if uint32((cB-1)&255) < 3 {
		goto a
	}
	h = k
	goto b
ag:
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+2)) >= 1<<48 {
		panic(oob{})
	}
	cA = int32(*(*uint16)(unsafe.Add(b, uint64(a))))
	if 28540 <= uint32((cA+28535)&65535) {
		goto b1
	}
	m.StepsLeft = c
	return -22
cK:
	m.StepsLeft = c
	return -22
cL:
	m.StepsLeft = c
	return -22
cI:
	m.StepsLeft = c
	return -22
cJ:
	m.StepsLeft = c
	return -22
cz:
	cI = 0
	if !guarded && uint64(a+9)|(m.MemSize.Load()-uint64(a+9+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(a+9))) = uint8(cI)
	goto cA
cC:
	X = aW & -2
	goto cD
cE:
	if aX != 0 {
		goto cM
	}
	aY = X
cN:
	*(*int32)(unsafe.Add(b, uint64(ai))) = aY
	goto cF
cM:
	aY = X & -33
	goto cN
h:
	cN = int32(*(*uint8)(unsafe.Add(b, uint64(a+5))))
	if 6 < uint32(cN) {
		goto cO
	}
	cO = int32(*(*uint8)(unsafe.Add(b, uint64(a+6))))
	if 6 < uint32(cO) {
		goto cP
	}
	if 2 < uint32(aU) {
		goto cQ
	}
	cP = int32(*(*uint8)(unsafe.Add(b, uint64(a+7))))
	if 12 < uint32(cP) {
		goto cR
	}
	cQ = int32(*(*uint8)(unsafe.Add(b, uint64(a+9))))
	if 12 < uint32(cQ) {
		goto cS
	}
	cR = int32(*(*uint8)(unsafe.Add(b, uint64(a+10))))
	if uint32(cR) <= 32 {
		goto a
	}
	h = -22
	goto b
cG:
	if uint32(z) <= 1 {
		goto h
	}
	m.StepsLeft = c
	return -22
cH:
	if uint32(z) <= 2 {
		goto h
	}
	m.StepsLeft = c
	return -22
cO:
	m.StepsLeft = c
	return -22
cP:
	m.StepsLeft = c
	return -22
cQ:
	m.StepsLeft = c
	return -22
cR:
	m.StepsLeft = c
	return -22
cS:
	m.StepsLeft = c
	return -22
cs:
	m.StepsLeft = c
	return -22
ct:
	m.StepsLeft = c
	return -22
cu:
	m.StepsLeft = c
	return -22
cv:
	m.StepsLeft = c
	return -22
cw:
	m.StepsLeft = c
	return -22
cx:
	m.StepsLeft = c
	return -22
cy:
	m.StepsLeft = c
	return -22
cr:
	m.StepsLeft = c
	return -22
cg:
	aj = a + 148
	if !guarded && uint64(aj)|(m.MemSize.Load()-uint64(aj+4)) >= 1<<48 {
		panic(oob{})
	}
	c3 = *(*int32)(unsafe.Add(b, uint64(aj)))
	*(*int32)(unsafe.Add(b, uint64(aj))) = c3 & -2
	goto ch
ci:
	m.StepsLeft = c
	return -22
cj:
	m.StepsLeft = c
	return -22
ck:
	m.StepsLeft = c
	return -22
cl:
	m.StepsLeft = c
	return -22
cm:
	m.StepsLeft = c
	return -22
cn:
	c9 = 0
	if !guarded && uint64(a+17)|(m.MemSize.Load()-uint64(a+17+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(a+17))) = uint8(c9)
	goto cp
cq:
	m.StepsLeft = c
	return -22
cf:
	m.StepsLeft = c
	return -22
cb:
	m.StepsLeft = c
	return -22
cc:
	if guarded && uint64(a+18) >= m.MaxMem || !guarded && uint64(a+18)|(m.MemSize.Load()-uint64(a+18+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(a+18))) = 0
	goto cd
ce:
	dg = 0
	*(*uint8)(unsafe.Add(b, uint64(a+23))) = uint8(dg)
	goto a
b6:
	di = 0
	if guarded && uint64(a+5) >= m.MaxMem || !guarded && uint64(a+5)|(m.MemSize.Load()-uint64(a+5+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(a+5))) = uint8(di)
	goto b7
b8:
	K = 0
	if guarded && uint64(a+10) >= m.MaxMem || !guarded && uint64(a+10)|(m.MemSize.Load()-uint64(a+10+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(a+10))) = K
	a0 = 0
	if guarded && uint64(a+8) >= m.MaxMem || !guarded && uint64(a+8)|(m.MemSize.Load()-uint64(a+8+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(b, uint64(a+8))) = uint16(a0)
	*(*int64)(unsafe.Add(b, uint64(a+18))) = K
	*(*int64)(unsafe.Add(b, uint64(a+26))) = K
	*(*int64)(unsafe.Add(b, uint64(a+34))) = K
	*(*int64)(unsafe.Add(b, uint64(a+42))) = K
	*(*uint16)(unsafe.Add(b, uint64(a+50))) = uint16(a0)
	b4 = ak & -10241
	*(*int64)(unsafe.Add(b, uint64(J))) = b4
	b5 = b4
	goto ca
b9:
	m.StepsLeft = c
	return -22
b5:
	m.StepsLeft = c
	return -22
b2:
	m.StepsLeft = c
	return -22
b3:
	m.StepsLeft = c
	return -22
b4:
	m.StepsLeft = c
	return -22
bV:
	m.StepsLeft = c
	return -22
bW:
	m.StepsLeft = c
	return -22
bX:
	m.StepsLeft = c
	return -22
bY:
	m.StepsLeft = c
	return -22
bZ:
	m.StepsLeft = c
	return -22
s:
	a5 = an & 384
	switch Y - 1 {
	case 0, 2:
		goto cT
	default:
	}
	if a5 != 384 {
		goto cU
	}
	if Y != 1 {
		goto u
	}
	m.StepsLeft = c
	return -22
b0:
	if a4 == 8 {
		goto s
	}
	m.StepsLeft = c
	return -22
u:
	if !guarded && uint64(a+157)|(m.MemSize.Load()-uint64(a+157+1)) >= 1<<48 {
		panic(oob{})
	}
	dw = int32(*(*uint8)(unsafe.Add(b, uint64(a+157))))
	if 4 < uint32(dw) {
		goto cV
	}
	if !guarded && uint64(a+158)|(m.MemSize.Load()-uint64(a+158+1)) >= 1<<48 {
		panic(oob{})
	}
	dx = int32(*(*uint8)(unsafe.Add(b, uint64(a+158))))
	if 6 < uint32(dx) {
		goto cW
	}
	if !guarded && uint64(a+160)|(m.MemSize.Load()-uint64(a+160+1)) >= 1<<48 {
		panic(oob{})
	}
	dy = int32(*(*uint8)(unsafe.Add(b, uint64(a+160))))
	if 2 < uint32(dy) {
		goto cX
	}
	s = -22
	if guarded && uint64(a+8) >= m.MaxMem || !guarded && uint64(a+8)|(m.MemSize.Load()-uint64(a+8+1)) >= 1<<48 {
		panic(oob{})
	}
	dz = int32(*(*uint8)(unsafe.Add(b, uint64(a+8))))
	if 3 < uint32(dz) {
		o = s
		goto e
	}
	if guarded && uint64(a+6) >= m.MaxMem || !guarded && uint64(a+6)|(m.MemSize.Load()-uint64(a+6+1)) >= 1<<48 {
		panic(oob{})
	}
	dA = int32(*(*uint8)(unsafe.Add(b, uint64(a+6))))
	if 63 < uint32(dA) {
		o = s
		goto e
	}
	dB = int32(*(*uint8)(unsafe.Add(b, uint64(a+7))))
	if 7 < uint32(dB) {
		o = s
		goto e
	}
	if guarded && uint64(a) >= m.MaxMem || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+1)) >= 1<<48 {
		panic(oob{})
	}
	dC = int32(*(*uint8)(unsafe.Add(b, uint64(a))))
	if uint32((dC+-64)&255) < 129 {
		o = s
		goto e
	}
	dD = int32(*(*uint8)(unsafe.Add(b, uint64(a+1))))
	if uint32((dD+-64)&255) < 129 {
		o = s
		goto e
	}
	dE = int32(*(*uint8)(unsafe.Add(b, uint64(a+2))))
	if uint32((dE+-64)&255) < 129 {
		o = s
		goto e
	}
	dF = int32(*(*uint8)(unsafe.Add(b, uint64(a+3))))
	if uint32((dF+-64)&255) < 129 {
		o = s
		goto e
	}
	dG = int32(*(*uint8)(unsafe.Add(b, uint64(a+4))))
	if uint32((dG+-64)&255) < 129 {
		o = s
		goto e
	}
	dH = int32(*(*uint8)(unsafe.Add(b, uint64(a+5))))
	if uint32((dH+-64)&255) < 129 {
		o = s
		goto e
	}
	ao = 0
	*(*int32)(unsafe.Add(b, uint64(a+12))) = ao
	*(*int32)(unsafe.Add(b, uint64(a+9))) = ao
	o = ao
e:
	if o != 0 {
		h = o
		goto b
	}
	dI = int32(*(*uint8)(unsafe.Add(b, uint64(a+17))))
	if uint32((dI-16)&255) < 225 {
		goto cY
	}
	dJ = int32(*(*uint8)(unsafe.Add(b, uint64(a+18))))
	if uint32((dJ-16)&255) < 225 {
		goto cZ
	}
	dK = int32(*(*uint8)(unsafe.Add(b, uint64(a+19))))
	if uint32((dK-16)&255) < 225 {
		h = -22
		goto b
	}
	*(*int32)(unsafe.Add(b, uint64(a+20))) = 0
	i = -22
	L = a + 24
	dL = int32(*(*uint8)(unsafe.Add(b, uint64(a+106))))
	if 31 < uint32(dL) {
		g = i
		goto c
	}
	if guarded && uint64(L - -64) >= m.MaxMem || !guarded && uint64(L - -64)|(m.MemSize.Load()-uint64(L - -64 + 1)) >= 1<<48 {
		panic(oob{})
	}
	dM = int32(*(*uint8)(unsafe.Add(b, uint64(L - -64))))
	if 15 < uint32(dM) {
		g = i
		goto c
	}
	dN = int32(*(*uint8)(unsafe.Add(b, uint64(a+89))))
	if 15 < uint32(dN) {
		g = i
		goto c
	}
	dO = int32(*(*uint8)(unsafe.Add(b, uint64(a+90))))
	if 15 < uint32(dO) {
		g = i
		goto c
	}
	dP = int32(*(*uint8)(unsafe.Add(b, uint64(a+91))))
	if 15 < uint32(dP) {
		g = i
		goto c
	}
	dQ = int32(*(*uint8)(unsafe.Add(b, uint64(a+92))))
	if 15 < uint32(dQ) {
		g = i
		goto c
	}
	dR = int32(*(*uint8)(unsafe.Add(b, uint64(a+93))))
	if 15 < uint32(dR) {
		g = i
		goto c
	}
	dS = int32(*(*uint8)(unsafe.Add(b, uint64(a+94))))
	if 15 < uint32(dS) {
		g = i
		goto c
	}
	dT = int32(*(*uint8)(unsafe.Add(b, uint64(a+95))))
	if 15 < uint32(dT) {
		g = i
		goto c
	}
	dU = int32(*(*uint16)(unsafe.Add(b, uint64(L))))
	if uint32((dU-256)&65535) < 65025 {
		g = i
		goto c
	}
	dV = int32(*(*uint16)(unsafe.Add(b, uint64(a+26))))
	if uint32((dV+-64)&65535) < 65409 {
		g = i
		goto c
	}
	dW = int32(*(*uint16)(unsafe.Add(b, uint64(a+28))))
	if uint32((dW-4)&65535) < 65529 {
		g = i
		goto c
	}
	dX = int32(*(*uint16)(unsafe.Add(b, uint64(a+30))))
	if dX != 0 {
		g = i
		goto c
	}
	dY = int32(*(*uint16)(unsafe.Add(b, uint64(a+32))))
	if uint32((dY-256)&65535) < 65025 {
		g = i
		goto c
	}
	dZ = int32(*(*uint16)(unsafe.Add(b, uint64(a+34))))
	if uint32((dZ+-64)&65535) < 65409 {
		g = i
		goto c
	}
	d0 = int32(*(*uint16)(unsafe.Add(b, uint64(a+36))))
	if uint32((d0-4)&65535) < 65529 {
		g = i
		goto c
	}
	d1 = int32(*(*uint16)(unsafe.Add(b, uint64(a+38))))
	if d1 != 0 {
		g = i
		goto c
	}
	d2 = int32(*(*uint16)(unsafe.Add(b, uint64(a+40))))
	if uint32((d2-256)&65535) < 65025 {
		g = i
		goto c
	}
	d3 = int32(*(*uint16)(unsafe.Add(b, uint64(a+42))))
	if uint32((d3+-64)&65535) < 65409 {
		g = i
		goto c
	}
	d4 = int32(*(*uint16)(unsafe.Add(b, uint64(a+44))))
	if uint32((d4-4)&65535) < 65529 {
		g = i
		goto c
	}
	d5 = int32(*(*uint16)(unsafe.Add(b, uint64(a+46))))
	if d5 != 0 {
		g = i
		goto c
	}
	d6 = int32(*(*uint16)(unsafe.Add(b, uint64(a+48))))
	if uint32((d6-256)&65535) < 65025 {
		g = i
		goto c
	}
	d7 = int32(*(*uint16)(unsafe.Add(b, uint64(a+50))))
	if uint32((d7+-64)&65535) < 65409 {
		g = i
		goto c
	}
	d8 = int32(*(*uint16)(unsafe.Add(b, uint64(a+52))))
	if uint32((d8-4)&65535) < 65529 {
		g = i
		goto c
	}
	d9 = int32(*(*uint16)(unsafe.Add(b, uint64(a+54))))
	if d9 != 0 {
		g = i
		goto c
	}
	ea = int32(*(*uint16)(unsafe.Add(b, uint64(a+56))))
	if uint32((ea-256)&65535) < 65025 {
		g = i
		goto c
	}
	eb = int32(*(*uint16)(unsafe.Add(b, uint64(a+58))))
	if uint32((eb+-64)&65535) < 65409 {
		g = i
		goto c
	}
	ec = int32(*(*uint16)(unsafe.Add(b, uint64(a+60))))
	if uint32((ec-4)&65535) < 65529 {
		g = i
		goto c
	}
	ed = int32(*(*uint16)(unsafe.Add(b, uint64(a+62))))
	if ed != 0 {
		g = i
		goto c
	}
	ee = int32(*(*uint16)(unsafe.Add(b, uint64(a+64))))
	if uint32((ee-256)&65535) < 65025 {
		g = i
		goto c
	}
	ef = int32(*(*uint16)(unsafe.Add(b, uint64(a+66))))
	if uint32((ef+-64)&65535) < 65409 {
		g = i
		goto c
	}
	eg = int32(*(*uint16)(unsafe.Add(b, uint64(a+68))))
	if uint32((eg-4)&65535) < 65529 {
		g = i
		goto c
	}
	eh = int32(*(*uint16)(unsafe.Add(b, uint64(a+70))))
	if eh != 0 {
		g = i
		goto c
	}
	ei = int32(*(*uint16)(unsafe.Add(b, uint64(a+72))))
	if uint32((ei-256)&65535) < 65025 {
		g = i
		goto c
	}
	ej = int32(*(*uint16)(unsafe.Add(b, uint64(a+74))))
	if uint32((ej+-64)&65535) < 65409 {
		g = i
		goto c
	}
	ek = int32(*(*uint16)(unsafe.Add(b, uint64(a+76))))
	if uint32((ek-4)&65535) < 65529 {
		g = i
		goto c
	}
	el = int32(*(*uint16)(unsafe.Add(b, uint64(a+78))))
	if el != 0 {
		g = i
		goto c
	}
	em = int32(*(*uint16)(unsafe.Add(b, uint64(a+80))))
	if uint32((em-256)&65535) < 65025 {
		g = i
		goto c
	}
	en = int32(*(*uint16)(unsafe.Add(b, uint64(a+82))))
	if uint32((en+-64)&65535) < 65409 {
		g = i
		goto c
	}
	eo = int32(*(*uint16)(unsafe.Add(b, uint64(a+84))))
	if uint32((eo-4)&65535) < 65529 {
		g = i
		goto c
	}
	ep = int32(*(*uint16)(unsafe.Add(b, uint64(a+86))))
	if ep != 0 {
		g = i
		goto c
	}
	ap = 0
	*(*uint8)(unsafe.Add(b, uint64(a+111))) = uint8(ap)
	*(*int32)(unsafe.Add(b, uint64(a+107))) = ap
	g = ap
c:
	if g != 0 {
		h = g
		goto b
	}
	a6 = 0
	if !guarded && uint64(a+164)|(m.MemSize.Load()-uint64(a+164+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(a+164))) = a6
	*(*int32)(unsafe.Add(b, uint64(a+161))) = a6
	goto a
cT:
	if a5 != 384 {
		goto u
	}
	m.StepsLeft = c
	return -22
cU:
	m.StepsLeft = c
	return -22
cV:
	m.StepsLeft = c
	return -22
cW:
	m.StepsLeft = c
	return -22
cX:
	m.StepsLeft = c
	return -22
cY:
	m.StepsLeft = c
	return -22
cZ:
	m.StepsLeft = c
	return -22
be:
	m.StepsLeft = c
	return -22
bf:
	m.StepsLeft = c
	return -22
bg:
	m.StepsLeft = c
	return -22
bh:
	m.StepsLeft = c
	return -22
bi:
	m.StepsLeft = c
	return -22
bj:
	m.StepsLeft = c
	return -22
bk:
	m.StepsLeft = c
	return -22
bl:
	m.StepsLeft = c
	return -22
bm:
	m.StepsLeft = c
	return -22
bn:
	m.StepsLeft = c
	return -22
bo:
	m.StepsLeft = c
	return -22
bp:
	m.StepsLeft = c
	return -22
bq:
	m.StepsLeft = c
	return -22
br:
	m.StepsLeft = c
	return -22
bt:
	m.StepsLeft = c
	return -22
bu:
	m.StepsLeft = c
	return -22
bv:
	m.StepsLeft = c
	return -22
bw:
	m.StepsLeft = c
	return -22
bx:
	m.StepsLeft = c
	return -22
by:
	m.StepsLeft = c
	return -22
bz:
	m.StepsLeft = c
	return -22
bA:
	m.StepsLeft = c
	return -22
bB:
	m.StepsLeft = c
	return -22
bC:
	m.StepsLeft = c
	return -22
bD:
	m.StepsLeft = c
	return -22
bE:
	m.StepsLeft = c
	return -22
bF:
	m.StepsLeft = c
	return -22
bG:
	m.StepsLeft = c
	return -22
bH:
	m.StepsLeft = c
	return -22
bI:
	m.StepsLeft = c
	return -22
bJ:
	m.StepsLeft = c
	return -22
bK:
	m.StepsLeft = c
	return -22
bL:
	m.StepsLeft = c
	return -22
bM:
	m.StepsLeft = c
	return -22
bN:
	m.StepsLeft = c
	return -22
bO:
	m.StepsLeft = c
	return -22
bP:
	m.StepsLeft = c
	return -22
bQ:
	m.StepsLeft = c
	return -22
bS:
	m.StepsLeft = c
	return -22
bT:
	m.StepsLeft = c
	return -22
bU:
	m.StepsLeft = c
	return -22
a8:
	m.StepsLeft = c
	return -22
a9:
	m.StepsLeft = c
	return -22
ba:
	if u&720896 != 196608 {
		goto c0
	}
	if aq != 1 {
		goto a
	}
	h = k
	goto b
c0:
	m.StepsLeft = c
	return -22
bc:
	switch ar - 8 {
	case 0, 2:
		goto c1
	default:
		h = k
		goto b
	case 4:
		goto c2
	}
bb:
	switch ar - 8 {
	case 0, 2:
		goto c3
	default:
		h = k
		goto b
	}
bd:
	ba = 196608
	if u&ba == ba {
		goto a
	}
	h = k
	goto b
c3:
	if u&196608 == 0 {
		goto a
	}
	h = k
	goto b
c1:
	if u&196608 == 65536 {
		goto a
	}
	h = k
	goto b
c2:
	if u&196608 != 131072 {
		goto a
	}
	h = k
	goto b
aT:
	m.StepsLeft = c
	return -22
aU:
	m.StepsLeft = c
	return -22
aV:
	m.StepsLeft = c
	return -22
aW:
	m.StepsLeft = c
	return -22
aX:
	m.StepsLeft = c
	return -22
aY:
	m.StepsLeft = c
	return -22
aZ:
	m.StepsLeft = c
	return -22
a0:
	m.StepsLeft = c
	return -22
a1:
	m.StepsLeft = c
	return -22
a2:
	fd = int32(*(*uint8)(unsafe.Add(b, uint64(a+6))))
	if guarded {
		if uint64(d+7+base.I64_extend_i32_u(r*q)) >= m.MaxMem {
			panic(oob{})
		}
	}
	N = d + 7 + base.I64_extend_i32_u(r*q)
	b7 = base.I64_extend_i32_u(as) - 1
	bc = fd
c4:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+1)) >= 1<<48 {
		panic(oob{})
	}
	bd = int32(*(*uint8)(unsafe.Add(b, uint64(N))))
	if uint32(bd) <= uint32(bc&255) {
		goto aQ
	}
	b8 = 1
	b9 = b7 - b8
	if b9 != 0 {
		N = N + b8
		b7 = b9
		bc = bd
		goto c4
	}
	goto a3
a4:
	fe = int32(*(*uint8)(unsafe.Add(b, uint64(a+39))))
	if guarded {
		if uint64(d+40+base.I64_extend_i32_u(r*q)) >= m.MaxMem {
			panic(oob{})
		}
	}
	O = d + 40 + base.I64_extend_i32_u(r*q)
	ca = base.I64_extend_i32_u(at) - 1
	be = fe
c5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !guarded && uint64(O)|(m.MemSize.Load()-uint64(O+1)) >= 1<<48 {
		panic(oob{})
	}
	bf = int32(*(*uint8)(unsafe.Add(b, uint64(O))))
	if uint32(bf) <= uint32(be&255) {
		goto c6
	}
	cb = 1
	cc = ca - cb
	if cc != 0 {
		O = O + cb
		ca = cc
		be = bf
		goto c5
	}
	goto a5
c6:
	m.StepsLeft = c
	return -22
a7:
	ce = 1
	cf = cd - ce
	if cf != 0 {
		P = P + ce
		cd = cf
		bg = bh
		goto a6
	}
	goto a
aS:
	m.StepsLeft = c
	return -22
aR:
	m.StepsLeft = c
	return -22
aL:
	m.StepsLeft = c
	return -22
aM:
	m.StepsLeft = c
	return -22
aN:
	m.StepsLeft = c
	return -22
aO:
	m.StepsLeft = c
	return -22
r:
	if !guarded && uint64(a+16)|(m.MemSize.Load()-uint64(a+16+4)) >= 1<<48 {
		panic(oob{})
	}
	av = *(*int32)(unsafe.Add(b, uint64(a+16)))
	if av != 0 {
		goto c7
	}
	if !guarded && uint64(a+20)|(m.MemSize.Load()-uint64(a+20+4)) >= 1<<48 {
		panic(oob{})
	}
	fq = *(*int32)(unsafe.Add(b, uint64(a+20)))
	if uint32(fq) <= 50000 {
		goto a
	}
	h = k
	goto b
aP:
	if uint32((bi+28535)&65535) < 28540 {
		goto c8
	}
	if !guarded && uint64(a+14)|(m.MemSize.Load()-uint64(a+14+2)) >= 1<<48 {
		panic(oob{})
	}
	fo = int32(*(*uint16)(unsafe.Add(b, uint64(a+14))))
	if 23540 <= uint32((fo+23535)&65535) {
		goto r
	}
	m.StepsLeft = c
	return -22
c8:
	m.StepsLeft = c
	return -22
c9:
	if av != 50000 {
		goto a
	}
	if bj != 50000 {
		goto a
	}
	h = k
	goto b
c7:
	if uint32(av-100000001) < 4195017295 {
		goto da
	}
	if !guarded && uint64(a+20)|(m.MemSize.Load()-uint64(a+20+4)) >= 1<<48 {
		panic(oob{})
	}
	bj = *(*int32)(unsafe.Add(b, uint64(a+20)))
	if uint32(bj) <= 50000 {
		goto c9
	}
	m.StepsLeft = c
	return -22
da:
	m.StepsLeft = c
	return -22
at:
	bn = aa
	goto au
av:
	aw = bn
	goto aw
ap:
	bv = bu
	goto aq
ar:
	ay = bv
	goto as
al:
	bB = bA
	goto am
an:
	aA = bB
	goto ao
ah:
	bG = ab
	goto ai
aj:
	aB = bG
	goto ak
}
func Fn14183(m *base.Module, l0 int64, l1 int64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ko, d, d4, d5, am, d6, d7, d8, g, bm, kp, kq, bn, bo, kr int64
	var an, ks, bp, kt, ku, kv, bq, br, kw, bs, bt, kx, ao, ky, bu, d9 int64
	var h, bv, kz, kA, bw, bx, kB, ap, kC, by, kD, kE, kF, bz, bA, kG int64
	var bB, bC, kH, aq, kI, bD, ea, ar, dd, eb, ec, kJ, ed, kK, ee, ef int64
	var kL, bE, kM, bF, bG, kN, as, kO, bH, bI, kP, bJ, bK, kQ, at, kR int64
	var bL, kS, kT, A, au, kU, bM, bN, kV, kW, av, eg, kX, aw, kY, ax int64
	var eh, ei, kZ, bO, bP, ej, ek, bQ, bR, ay, az, k0, el, W, em, en int64
	var eo, bS, ep, eq, er, es, et, eu, ev, ew, ex, c, r, I, aA, X int64
	var aB, Y, bT, bU, ey, bV, ez, bW, bX, k1, aC, k2, eA, k3, eB, eC int64
	var eD, eE, eF, J, K, k4, aD, k5, k6, eG, bY, k7, bZ, eH, eI, eJ int64
	var eK, de, k8, Z, eL, k9, eM, aa, s, t, aE, la, lb, b0, i, aF int64
	var eN, aG, aH, lc, ld, eO, eP, eQ, b1, b2, df, le, lf, eR, ab, lg int64
	var B, lh, ac, eS, ad, li, lj, eT, b3, aI, b4, aJ, eU, ae, eV, b5 int64
	var eW, lk, eX, ll, eY, eZ, lm, ln, e0, e1, aK, lo, aL, f, L, af int64
	var e2, b6, b7, dg, lp, e3, e4, e5, e6, b8, e7, e8, e9, b9, ca, fa int64
	var fb, fc, lq, fd, lr, aM, ls, aN, cb, lt, aO, lu, cc, lv, cd, lw int64
	var aP, lx, ce, ly, lz, fe, lA, ff, fg, lB, fh, fi, fj, cf, fk, aQ int64
	var lC, aR, cg, lD, aS, lE, ch, lF, ci, lG, aT, lH, cj, fl, ag, fm int64
	var fn, fo, fp, lI, lJ, fq, lK, lL, fr, lM, fs, ft, lN, fu, fv, aU int64
	var fw, aV, aW, fx, fy, lO, fz, fA, fB, fC, fD, fE, ck, fF, lP, cl int64
	var lQ, lR, fG, lS, fH, fI, fJ, lT, aX, lU, aY, cm, lV, cn, co, lW int64
	var aZ, lX, cp, fK, fL, fM, fN, a0, cq, cr, cs, lY, ct, cu, lZ, a1 int64
	var l3, cv, fO, fP, ah, cw, cx, cy, cz, l4, cA, l5, a2, l6, cB, a3 int64
	var l7, l8, l9, fQ, fR, fS, cC, fT, C, ma, fU, fV, fW, fX, fY, fZ int64
	var cD, cE, f0, cF, f1, cG, cH, mb, cI, mc, a4, md, N, me, mf, mg int64
	var f2, mh, mi, f3, mj, f4, f5, mk, f6, f7, f8, a5, ml, a6, cJ, mm int64
	var a7, mn, cK, mo, cL, mp, a8, mq, cM, e, mr, f9, ms, dh, ga, gb int64
	var gc, gd, a9, mt, mu, mv, ge, D, gf, gg, cN, gh, mw, gi, cO, mx int64
	var my, mz, cP, ba, mA, gj, mB, di, gk, gl, mC, mD, gm, mE, gn, gp int64
	var mF, gq, gr, gs int64
	var dj, mG, bb, gt, ai, mH, l, j, gu, gv, gw, gx, mI, gy, mJ, dk int32
	var gz, mK, mL, gA, gB, gC, mM, mN, mO, gD, gE, gF, mP, gG, mQ, dl int32
	var gH, mR, mS, gI, gJ, gK, mT, mU, mV, gL, O, dm, gM, mW, dn, do int32
	var mX, mY, mZ, m0, gN, m1, m2, gO, m3, dp, gP, m4, gQ, gR, bc, P int32
	var m5, gS, m6, m7, gT, m8, dq, gU, gV, gW, m9, na, Q, nb, gX, gY int32
	var nc, nd, ne, nf, ng, nh, ni, nj, nk, gZ, nl, g0, g1, g2, nm, nn int32
	var no, np, nq, g3, nr, g4, ns, cQ, nt, g5, cR, nu, g6, g7, cS, dr int32
	var g8, g9, ha, hb, hc, hd, ds, he, cT, nv, nw, nx, hf, hg, hh, hi int32
	var hj, hk, hl, hm, bd, ny, dt, nz, nA, hn, cU, nB, nC, ho, R, du int32
	var nD, nE, nF, S, cV, nG, dv, nH, nI, nJ, nK, cW, nL, be, hp, hq int32
	var nM, u, aj, v, dw, bf, cX, dx, hr, hs, bg, ht, nN, nO, nP, cY int32
	var nQ, nR, nS, hu, nT, nU, hv, hw, nV, hx, hy, hz, hA, hB, nW, hC int32
	var cZ, nX, hD, hE, dy, hF, hG, nY, hH, E, dz, hI, nZ, hJ, n0, n1 int32
	var n2, dA, hK, n3, hL, T, U, hM, n4, n5, n6, n7, n8, hN, hO, hP int32
	var n9, oa, ob, oc, hQ, od, oe, of, F, w, og, oh, oi, oj, ok, ol int32
	var hR, om, on, oo, op, oq, or, os, c0, dB, hS, ot, hT, ou, dC, ov int32
	var ow, dD, bh, ox, oy, oz, hU, hV, oA, hW, hX, hY, hZ, h0, oB, h1 int32
	var h2, oC, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, oD, oE, id, oF int32
	var oG, oH, dE, ie, oI, oJ, oK, ak, V, n, G, H, dF, oL, oM, ig int32
	var oN, q, ih, oO, oP, ii, oQ, oR, ij, oS, oT, oU, oV, oW, oX, oY int32
	var oZ, o0, o1, o2, al, o3, o4, ik, il, o5, o6, im, in, o7, io, o8 int32
	var o9, pa, ip, pb, pc, pd, pe, iq, ir, is, pf, pg, ph, pi, pj, pk int32
	var pl, pm, pn, bi, it, iu, iv, po, pp, iw, ix, pq, pr, iy, iz, ps int32
	var pt, pu, pv, dG, iA, iB, iC, iD, iE, iF, c1, iG, iH, iI, iJ, iK int32
	var iL, dH, iM, dI, pw, px, iN, dJ, iO, iP, py, pz, o, pA, pB, pC int32
	var pD, dK, dL, pE, iQ, iR, iS, pF, pG, pH, pI, iT, bj, pJ, pK, dM int32
	var pL, iU, iV, iW, iX, c2, pM, iY, c3, pN, iZ, i0, c4, dN, i1, i2 int32
	var i3, i4, i5, i6, dO, i7, c5, pO, pP, pQ, i8, i9, ja, jb, jc, jd int32
	var je, jf, jg, pR, c6, pS, c7, jh, ji, dP, pT, pU, pV, jj, dQ, jk int32
	var jl, jm, dR, bk, dS, jn, jo, jp, pW, jq, jr, pX, pY, pZ, p0, js int32
	var p1, jt, c8, ju, p2, jv, jw, jx, p3, jy, p4, dT, p5, jz, dU, p6 int32
	var p7, p8, p9, qa, qb, qc, qd, qe, qf, qg, qh, jA, qi, jB, jC, qj int32
	var jD, c9, qk, ql, jE, qm, jF, jG, qn, qo, qp, qq, qr, qs, x, jH int32
	var jI, qt, qu, jJ, jK, jL, jM, qv, y, qw, da, qx, qy, jN, qz, jO int32
	var qA, qB, dV, jP, db, qC, jQ, jR, jS, jT, qD, bl, jU, qE, qF, jV int32
	var z, qG, qH, jW, jX, qI, qJ, qK, jY, qL, qM, qN, dW, qO, qP, dX int32
	var dY, dZ, qQ, qR, qS, qT, qU, qV, qW, jZ, qX, qY, j0, j1, j2, j3 int32
	var j4, qZ, d0, d1, j5, j6, j7, j8, j9, ka, kb, d2, kc, kd, ke, q0 int32
	var q1, q2, q3, kf, d3, q4, kg, kh, ki, dc, kj, q5, q6, q7, kk, q8 int32
	var q9, ra, rb, kl, km, kn, rc, rd, re, rf, rg, k int32
	p = 0
	dj = 0
	ko = m.G0
	d = ko - 208
	m.G0 = d
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+196)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d)+192)) = l2
	*(*int64)(unsafe.Add(a, uint64(d)+176)) = p
	*(*int64)(unsafe.Add(a, uint64(d)+168)) = p
	*(*int64)(unsafe.Add(a, uint64(d)+160)) = p
	*(*int64)(unsafe.Add(a, uint64(d)+152)) = p
	d4 = 72
	d5 = d + d4
	base.MemoryFill64(m, d5, dj, d4)
	*(*int64)(unsafe.Add(a, uint64(d)+144)) = p
	*(*int64)(unsafe.Add(a, uint64(d)+164)) = p
	if guarded && uint64(l0+1408) >= m.MaxMem || !guarded && uint64(l0+1408)|(m.MemSize.Load()-uint64(l0+1408+4)) >= 1<<48 {
		panic(oob{})
	}
	mG = *(*int32)(unsafe.Add(a, uint64(l0+1408)))
	if !guarded && uint64(l0+1472)|(m.MemSize.Load()-uint64(l0+1472+4)) >= 1<<48 {
		panic(oob{})
	}
	bb = *(*int32)(unsafe.Add(a, uint64(l0+1472)))
	if !guarded && uint64(l0+1660)|(m.MemSize.Load()-uint64(l0+1660+4)) >= 1<<48 {
		panic(oob{})
	}
	gt = *(*int32)(unsafe.Add(a, uint64(l0+1660)))
	if guarded && uint64(l1+40) >= m.MaxMem || !guarded && uint64(l1+40)|(m.MemSize.Load()-uint64(l1+40+4)) >= 1<<48 {
		panic(oob{})
	}
	ai = *(*int32)(unsafe.Add(a, uint64(l1+40)))
	if guarded && uint64(l0+1383) >= m.MaxMem || !guarded && uint64(l0+1383)|(m.MemSize.Load()-uint64(l0+1383+1)) >= 1<<48 {
		panic(oob{})
	}
	mH = int32(*(*uint8)(unsafe.Add(a, uint64(l0+1383))))
	if !guarded && uint64(l1+60)|(m.MemSize.Load()-uint64(l1+60+4)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int32)(unsafe.Add(a, uint64(l1+60)))
	am = l0 + 1648
	j = *(*int32)(unsafe.Add(a, uint64(am)))
	*(*int32)(unsafe.Add(a, uint64(d)+68)) = dj
	*(*int64)(unsafe.Add(a, uint64(d)+184)) = d5
	gu = l - j
	if gu < dj {
		goto aB
	}
	d9 = l0 + 1644
	mO = *(*int32)(unsafe.Add(a, uint64(d9)))
	if mO-l < 0 {
		goto aC
	}
	if j-l < 0 {
		goto aD
	}
	O = l2
aE:
	if guarded && uint64(l0+1376) >= m.MaxMem || !guarded && uint64(l0+1376)|(m.MemSize.Load()-uint64(l0+1376+4)) >= 1<<48 {
		panic(oob{})
	}
	dm = *(*int32)(unsafe.Add(a, uint64(l0+1376)))
	if !guarded && uint64(l0+1716)|(m.MemSize.Load()-uint64(l0+1716+2)) >= 1<<48 {
		panic(oob{})
	}
	gM = int32(*(*uint16)(unsafe.Add(a, uint64(l0+1716))))
	if gM&112 == 0 {
		dn = dm
		do = j
		goto D
	}
	if dm == 0 {
		goto aF
	}
	ea = *(*int64)(unsafe.Add(a, uint64(l0+1608)))
	if ea == 0 {
		goto aG
	}
	ar = ea + 40
aH:
	if guarded && uint64(ar) >= m.MaxMem || !guarded && uint64(ar)|(m.MemSize.Load()-uint64(ar+4)) >= 1<<48 {
		panic(oob{})
	}
	mW = *(*int32)(unsafe.Add(a, uint64(ar)))
	dn = dm
	do = mW
D:
	mX = *(*int32)(unsafe.Add(a, uint64(l0+1400)))
	if guarded && uint64(l0+1372) >= m.MaxMem || !guarded && uint64(l0+1372)|(m.MemSize.Load()-uint64(l0+1372+4)) >= 1<<48 {
		panic(oob{})
	}
	mY = *(*int32)(unsafe.Add(a, uint64(l0+1372)))
	*(*int32)(unsafe.Add(a, uint64(d)+128)) = mX + (gt - (dn + mY))
	if O&16384 != 0 {
		goto aI
	}
	P = O
aJ:
	if P&1280 == 1024 {
		goto aK
	}
	m7 = *(*int32)(unsafe.Add(a, uint64(l1+44)))
	if m7 != ai {
		goto aL
	}
	gT = m.G2
	m.G2 = 0
	if guarded && uint64(l0+48) >= m.MaxMem || !guarded && uint64(l0+48)|(m.MemSize.Load()-uint64(l0+48+8)) >= 1<<48 {
		panic(oob{})
	}
	bI = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if guarded && uint64(bI+800) >= m.MaxMem || !guarded && uint64(bI+800)|(m.MemSize.Load()-uint64(bI+800+8)) >= 1<<48 {
		panic(oob{})
	}
	kP = *(*int64)(unsafe.Add(a, uint64(bI+800)))
	bJ = m.G1
	if guarded && uint64(bJ+12) >= m.MaxMem || !guarded && uint64(bJ+12)|(m.MemSize.Load()-uint64(bJ+12+4)) >= 1<<48 {
		panic(oob{})
	}
	bK = int64(*(*uint32)(unsafe.Add(a, uint64(bJ+12))))
	if guarded && uint64(bK<<3+12018992) >= m.MaxMem || !guarded && uint64(bK<<3+12018992)|(m.MemSize.Load()-uint64(bK<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	kQ = *(*int64)(unsafe.Add(a, uint64(bK<<3+12018992)))
	at = kP + kQ + 208
	if guarded && uint64(at) >= m.MaxMem || !guarded && uint64(at)|(m.MemSize.Load()-uint64(at+8)) >= 1<<48 {
		panic(oob{})
	}
	kR = *(*int64)(unsafe.Add(a, uint64(at)))
	*(*int64)(unsafe.Add(a, uint64(at))) = kR + 1
	if gT != 1 {
		goto E
	}
	bL = m.G3
	if guarded && uint64(bL) >= m.MaxMem || !guarded && uint64(bL)|(m.MemSize.Load()-uint64(bL+4)) >= 1<<48 {
		panic(oob{})
	}
	m8 = *(*int32)(unsafe.Add(a, uint64(bL)))
	if m8 == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
	dq = P
F:
	if !guarded && uint64(l1+192)|(m.MemSize.Load()-uint64(l1+192+8)) >= 1<<48 {
		panic(oob{})
	}
	kS = *(*int64)(unsafe.Add(a, uint64(l1+192)))
	kT = int64(*(*uint16)(unsafe.Add(a, uint64(l1+170))))
	A = kS + kT
	if guarded && uint64(A+14) >= m.MaxMem || !guarded && uint64(A+14)|(m.MemSize.Load()-uint64(A+14+2)) >= 1<<48 {
		panic(oob{})
	}
	gU = int32(*(*uint16)(unsafe.Add(a, uint64(A+14))))
	gV = 8
	gW = (gU<<(uint(gV)%32) | int32(uint32(gU)>>(uint(gV)%32))) & 65535
	if guarded && uint64(A+13) >= m.MaxMem || !guarded && uint64(A+13)|(m.MemSize.Load()-uint64(A+13+1)) >= 1<<48 {
		panic(oob{})
	}
	m9 = int32(*(*uint8)(unsafe.Add(a, uint64(A+13))))
	if m9&2 == 0 {
		goto aM
	}
	Q = gW
aN:
	nb = *(*int32)(unsafe.Add(a, uint64(am)))
	if nb-l < 0 {
		goto G
	}
	gX = *(*int32)(unsafe.Add(a, uint64(l0+1388)))
	if gX-ai < 0 {
		goto G
	}
	gY = 0
	if ai != gX {
		bd = gY
		goto h
	}
	if guarded && uint64(l0+1356) >= m.MaxMem || !guarded && uint64(l0+1356)|(m.MemSize.Load()-uint64(l0+1356+4)) >= 1<<48 {
		panic(oob{})
	}
	nc = *(*int32)(unsafe.Add(a, uint64(l0+1356)))
	if uint32(Q-1) < uint32(nc) {
		bd = gY
		goto h
	}
G:
	*(*int32)(unsafe.Add(a, uint64(l0+1388))) = ai
	au = l0 + 1356
	if guarded && uint64(au) >= m.MaxMem || !guarded && uint64(au)|(m.MemSize.Load()-uint64(au+4)) >= 1<<48 {
		panic(oob{})
	}
	nd = *(*int32)(unsafe.Add(a, uint64(au)))
	if nd == Q {
		bd = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint64(l0+1620))) = 0
	*(*int32)(unsafe.Add(a, uint64(au))) = Q
	kU = *(*int64)(unsafe.Add(a, uint64(l0+1440)))
	if kU != 0 {
		goto i
	}
	ne = *(*int32)(unsafe.Add(a, uint64(l0+1688)))
	if ne == 0 {
		goto i
	}
	if guarded && uint64(l0+212) >= m.MaxMem || !guarded && uint64(l0+212)|(m.MemSize.Load()-uint64(l0+212+4)) >= 1<<48 {
		panic(oob{})
	}
	nf = *(*int32)(unsafe.Add(a, uint64(l0+212)))
	if guarded && uint64(l0+160) >= m.MaxMem || !guarded && uint64(l0+160)|(m.MemSize.Load()-uint64(l0+160+4)) >= 1<<48 {
		panic(oob{})
	}
	ng = *(*int32)(unsafe.Add(a, uint64(l0+160)))
	if nf <= ng {
		goto i
	}
	nh = int32(*(*uint16)(unsafe.Add(a, uint64(l0+1406))))
	if nh != 0 {
		goto i
	}
	ni = int32(*(*uint16)(unsafe.Add(a, uint64(l0+1716))))
	nj = int32(*(*uint8)(unsafe.Add(a, uint64(l0+1616))))
	if nj&17 == 16 {
		goto aO
	}
	gZ = 0
aP:
	nl = int32(*(*uint16)(unsafe.Add(a, uint64(l0+1380))))
	g0 = 8
	g1 = gZ | nl<<26 | int32(uint32(Q)>>(uint(int32(uint32(ni)>>(uint(g0)%32))&15)%32)) | 1048576
	g2 = 16711935
	*(*int32)(unsafe.Add(a, uint64(l0+1620))) = base.I32_rotr(g1&g2, g0) | base.I32_rotr(g1, int32(24))&g2
i:
	nm = *(*int32)(unsafe.Add(a, uint64(l0+1540)))
	nn = *(*int32)(unsafe.Add(a, uint64(l0+1644)))
	if nm == nn {
		goto d
	}
	if guarded && uint64(l0+1128) >= m.MaxMem || !guarded && uint64(l0+1128)|(m.MemSize.Load()-uint64(l0+1128+8)) >= 1<<48 {
		panic(oob{})
	}
	bM = *(*int64)(unsafe.Add(a, uint64(l0+1128)))
	if guarded && uint64(l0+48) >= m.MaxMem || !guarded && uint64(l0+48)|(m.MemSize.Load()-uint64(l0+48+8)) >= 1<<48 {
		panic(oob{})
	}
	bN = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if guarded && uint64(bN+1566) >= m.MaxMem || !guarded && uint64(bN+1566)|(m.MemSize.Load()-uint64(bN+1566+1)) >= 1<<48 {
		panic(oob{})
	}
	no = int32(*(*uint8)(unsafe.Add(a, uint64(bN+1566))))
	if no == 0 {
		goto d
	}
	np = *(*int32)(unsafe.Add(a, uint64(l0+1660)))
	if np != 0 {
		goto d
	}
	if guarded && uint64(bM+8) >= m.MaxMem || !guarded && uint64(bM+8)|(m.MemSize.Load()-uint64(bM+8+8)) >= 1<<48 {
		panic(oob{})
	}
	kV = *(*int64)(unsafe.Add(a, uint64(bM+8)))
	if kV != 0 {
		goto d
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[129]) {
		panic(oob{})
	}
	kW = *(*int64)(unsafe.Add(a, _consts[5]))
	nq = *(*int32)(unsafe.Add(a, uint64(l0+1548)))
	g3 = base.I32_wrap_i64(kW) - nq
	nr = *(*int32)(unsafe.Add(a, uint64(l0+1104)))
	if uint32(g3) <= uint32(nr) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn14220(m, l0, g3)
	a = m.M
	b = m.StepsLeft
d:
	g4 = 2
	av = l0 + 1320
	if guarded && uint64(av) >= m.MaxMem || !guarded && uint64(av)|(m.MemSize.Load()-uint64(av+4)) >= 1<<48 {
		panic(oob{})
	}
	ns = *(*int32)(unsafe.Add(a, uint64(av)))
	if uint32(Q) <= uint32(ns) {
		bd = g4
		goto h
	}
	*(*int32)(unsafe.Add(a, uint64(av))) = Q
	if guarded && uint64(l0+1120) >= m.MaxMem || !guarded && uint64(l0+1120)|(m.MemSize.Load()-uint64(l0+1120+4)) >= 1<<48 {
		panic(oob{})
	}
	cQ = *(*int32)(unsafe.Add(a, uint64(l0+1120)))
	eg = l0 + 1192
	nt = *(*int32)(unsafe.Add(a, uint64(eg)))
	if uint32(cQ) < uint32(nt) {
		goto aQ
	}
aR:
	g5 = int32(*(*uint16)(unsafe.Add(a, uint64(l0+1174))))
	if !guarded && uint64(l0+1722)|(m.MemSize.Load()-uint64(l0+1722+2)) >= 1<<48 {
		panic(oob{})
	}
	cR = int32(*(*uint16)(unsafe.Add(a, uint64(l0+1722))))
	kX = *(*int64)(unsafe.Add(a, uint64(l0+1136)))
	aw = kX + 8
	if guarded && uint64(aw) >= m.MaxMem || !guarded && uint64(aw)|(m.MemSize.Load()-uint64(aw+2)) >= 1<<48 {
		panic(oob{})
	}
	nu = int32(*(*uint16)(unsafe.Add(a, uint64(aw))))
	if guarded && uint64(l0+48) >= m.MaxMem || !guarded && uint64(l0+48)|(m.MemSize.Load()-uint64(l0+48+8)) >= 1<<48 {
		panic(oob{})
	}
	kY = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	ax = kY + 964
	if guarded && uint64(ax) >= m.MaxMem || !guarded && uint64(ax)|(m.MemSize.Load()-uint64(ax+4)) >= 1<<48 {
		panic(oob{})
	}
	g6 = *(*int32)(unsafe.Add(a, uint64(ax)))
	*(*int32)(unsafe.Add(a, uint64(l0+1120))) = cQ
	g7 = *(*int32)(unsafe.Add(a, uint64(l0+1320)))
	cS = int32(uint32(g7) >> (uint(base.B2i32(536 < uint32(g7))) % 32))
	dr = int32(*(*uint16)(unsafe.Add(a, uint64(l0+1380))))
	g8 = 68 - dr
	if g8 < cS {
		goto aS
	}
	g9 = g8
aT:
	ha = cQ - nu - 20
	if ha < cR {
		goto aU
	}
	hb = cR
aV:
	hc = hb - g5
	if g6 < hc {
		goto aW
	}
	hd = g6
aX:
	ds = hd - dr + 20
	if cS < ds {
		goto aY
	}
	he = ds
aZ:
	if cS != 0 {
		goto a0
	}
	cT = ds
a1:
	nv = *(*int32)(unsafe.Add(a, uint64(l0+1200)))
	if nv < 0 {
		goto a2
	}
	hm = cT
a3:
	*(*int32)(unsafe.Add(a, uint64(l0+1360))) = hm
	bd = g4
h:
	eh = l0 + 1648
	ny = *(*int32)(unsafe.Add(a, uint64(eh)))
	*(*int32)(unsafe.Add(a, uint64(eh))) = l
	ei = l0 + 1480
	kZ = *(*int64)(unsafe.Add(a, uint64(ei)))
	*(*int64)(unsafe.Add(a, uint64(ei))) = kZ + base.I64_extend_i32_u(l-ny)
	dt = dq | bd
	*(*int32)(unsafe.Add(a, uint64(d)+192)) = dt
	nz = int32(*(*uint8)(unsafe.Add(a, uint64(l1+54))))
	if nz != 0 {
		goto a4
	}
	cU = dt
a5:
	bO = *(*int64)(unsafe.Add(a, uint64(l1+192)))
	bP = int64(*(*uint16)(unsafe.Add(a, uint64(l1+170))))
	if guarded && uint64(bO+bP+12) >= m.MaxMem || !guarded && uint64(bO+bP+12)|(m.MemSize.Load()-uint64(bO+bP+12+2)) >= 1<<48 {
		panic(oob{})
	}
	nB = int32(*(*uint16)(unsafe.Add(a, uint64(bO+bP+12))))
	if nB&16896 != 16384 {
		R = cU
		goto H
	}
	nC = int32(*(*uint8)(unsafe.Add(a, uint64(l0+1616))))
	if nC&17 != 1 {
		R = cU
		goto H
	}
	ho = cU | 64
	*(*int32)(unsafe.Add(a, uint64(d)+192)) = ho
	R = ho
H:
	du = *(*int32)(unsafe.Add(a, uint64(d)+164))
	if du == 0 {
		S = R
		goto e
	}
	ej = l0 + 1472
	nD = *(*int32)(unsafe.Add(a, uint64(ej)))
	*(*int32)(unsafe.Add(a, uint64(ej))) = nD + du
	if R&64 == 0 {
		S = R
		goto e
	}
	nE = int32(*(*uint8)(unsafe.Add(a, uint64(l0+1616))))
	if nE&17 != 1 {
		S = R
		goto e
	}
	ek = l0 + 1476
	nF = *(*int32)(unsafe.Add(a, uint64(ek)))
	*(*int32)(unsafe.Add(a, uint64(ek))) = nF + du
	S = R
e:
	cV = int32(*(*uint8)(unsafe.Add(a, uint64(l0+1616))))
	if cV&17 != 1 {
		cW = cV
		goto q
	}
	if !guarded && uint64(l1+192)|(m.MemSize.Load()-uint64(l1+192+8)) >= 1<<48 {
		panic(oob{})
	}
	bQ = *(*int64)(unsafe.Add(a, uint64(l1+192)))
	bR = int64(*(*uint16)(unsafe.Add(a, uint64(l1+170))))
	if guarded && uint64(bQ+bR+12) >= m.MaxMem || !guarded && uint64(bQ+bR+12)|(m.MemSize.Load()-uint64(bQ+bR+12+2)) >= 1<<48 {
		panic(oob{})
	}
	nG = int32(*(*int16)(unsafe.Add(a, uint64(bQ+bR+12))))
	if 0 <= nG {
		cW = cV
		goto q
	}
	dv = cV & 235
	*(*uint8)(unsafe.Add(a, uint64(l0+1616))) = uint8(dv)
	nH = *(*int32)(unsafe.Add(a, uint64(l1+40)))
	nI = *(*int32)(unsafe.Add(a, uint64(l1+44)))
	if nH == nI {
		cW = dv
		goto q
	}
	ay = l0 + 1176
	if guarded && uint64(ay) >= m.MaxMem || !guarded && uint64(ay)|(m.MemSize.Load()-uint64(ay+1)) >= 1<<48 {
		panic(oob{})
	}
	nJ = int32(*(*uint8)(unsafe.Add(a, uint64(ay))))
	nK = nJ | 16
	*(*uint8)(unsafe.Add(a, uint64(ay))) = uint8(nK)
	cW = dv
q:
	az = l0 + 324
	if guarded && uint64(az) >= m.MaxMem || !guarded && uint64(az)|(m.MemSize.Load()-uint64(az+4)) >= 1<<48 {
		panic(oob{})
	}
	nL = *(*int32)(unsafe.Add(a, uint64(az)))
	if nL != 0 {
		goto a6
	}
a7:
	be = 0
	*(*uint8)(unsafe.Add(a, uint64(l0+1173))) = uint8(be)
	if !guarded && m.MemSize.Load() < uint64(_consts[129]) {
		panic(oob{})
	}
	k0 = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*uint32)(unsafe.Add(a, uint64(l0+1696))) = uint32(k0)
	if gt == be {
		goto a8
	}
	hp = S & 64
	hq = *(*int32)(unsafe.Add(a, uint64(l0+1644)))
	nM = *(*int32)(unsafe.Add(a, uint64(l0+1376)))
	el = *(*int64)(unsafe.Add(a, uint64(l0+344)))
	if el == 0 {
		goto a9
	}
	W = el
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(W+16) >= m.MaxMem || !guarded && uint64(W+16)|(m.MemSize.Load()-uint64(W+16+8)) >= 1<<48 {
		panic(oob{})
	}
	em = *(*int64)(unsafe.Add(a, uint64(W+16)))
	if em != 0 {
		W = em
		goto ba
	}
	en = l0 + 1472
	eo = l0 + 1476
	bS = l0 + 1853
	ep = l0 + 1832
	eq = l0 + 1844
	er = l0 + 1660
	es = l0 + 1344
	et = l0 + 1608
	eu = l0 + 1496
	ev = l0 + 1372
	ew = l0 + 1376
	ex = l0 + 1400
	c = W
	r = p
	I = p
	u = be
	aj = 0
	v = hq
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = c + 48
	if guarded && uint64(aA) >= m.MaxMem || !guarded && uint64(aA)|(m.MemSize.Load()-uint64(aA+2)) >= 1<<48 {
		panic(oob{})
	}
	dw = int32(*(*uint16)(unsafe.Add(a, uint64(aA))))
	X = c + 54
	if !guarded && uint64(X)|(m.MemSize.Load()-uint64(X+1)) >= 1<<48 {
		panic(oob{})
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint64(X))))
	aB = c + 40
	if guarded && uint64(aB) >= m.MaxMem || !guarded && uint64(aB)|(m.MemSize.Load()-uint64(aB+4)) >= 1<<48 {
		panic(oob{})
	}
	cX = *(*int32)(unsafe.Add(a, uint64(aB)))
	dx = *(*int32)(unsafe.Add(a, uint64(am)))
	Y = c + 44
	hr = *(*int32)(unsafe.Add(a, uint64(Y)))
	hs = dx - hr
	if hs < 0 {
		goto bc
	}
	E = dw
	dz = hr
bd:
	hI = bf & 146
	if hI != 0 {
		goto be
	}
	if bf&1 != 0 {
		hQ = u
		goto I
	}
	if guarded && uint64(c+32) >= m.MaxMem || !guarded && uint64(c+32)|(m.MemSize.Load()-uint64(c+32+8)) >= 1<<48 {
		panic(oob{})
	}
	eC = *(*int64)(unsafe.Add(a, uint64(c+32)))
	eD = base.I64_div_u_s(eC, int64(1000))
	if 999 < uint64(eC) {
		dA = dz
		goto J
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[140]) {
		panic(oob{})
	}
	n0 = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	if n0 != 0 {
		dA = dz
		goto J
	}
	n1 = 1
	*(*uint8)(unsafe.Add(a, _consts[141])) = uint8(n1)
	eE = 0
	m.StepsLeft = b - 1
	Fn427(m, 939015, 3649, eE, eE)
	a = m.M
	b = m.StepsLeft
	n2 = *(*int32)(unsafe.Add(a, uint64(Y)))
	dA = n2
J:
	if r == 0 {
		goto bf
	}
	eF = r
bg:
	if cX-v < 0 {
		goto bh
	}
	hK = v
bi:
	if !guarded && uint64(l0+2148)|(m.MemSize.Load()-uint64(l0+2148+4)) >= 1<<48 {
		panic(oob{})
	}
	n3 = *(*int32)(unsafe.Add(a, uint64(l0+2148)))
	if n3-dA < 0 {
		goto bj
	}
	hL = u | 512
bk:
	J = eF
	K = eD
	T = hK
	U = hL
bl:
	hM = int32(*(*uint16)(unsafe.Add(a, uint64(l0+1716))))
	if hM&112 == 0 {
		s = J
		t = K
		F = U
		w = T
		goto b
	}
	n4 = *(*int32)(unsafe.Add(a, uint64(en)))
	*(*int32)(unsafe.Add(a, uint64(en))) = n4 + E
	if hp == 0 {
		goto K
	}
	n5 = int32(*(*uint8)(unsafe.Add(a, uint64(l0+1616))))
	if n5&17 != 1 {
		goto K
	}
	n6 = *(*int32)(unsafe.Add(a, uint64(eo)))
	*(*int32)(unsafe.Add(a, uint64(eo))) = n6 + E
K:
	n7 = int32(*(*uint8)(unsafe.Add(a, uint64(X))))
	if n7&146 == 0 {
		goto bm
	}
	if guarded && uint64(c+32) >= m.MaxMem || !guarded && uint64(c+32)|(m.MemSize.Load()-uint64(c+32+8)) >= 1<<48 {
		panic(oob{})
	}
	aD = *(*int64)(unsafe.Add(a, uint64(c+32)))
	n8 = int32(*(*uint8)(unsafe.Add(a, uint64(l0+1383))))
	if n8&2 != 0 {
		goto bn
	}
	k6 = base.I64_div_u_s(aD, int64(1000000))
	eG = k6
bo:
	if hM&1 == 0 {
		bY = aD
		goto r
	}
	hN = *(*int32)(unsafe.Add(a, uint64(l0+1712)))
	if hN == 0 {
		bY = aD
		goto r
	}
	if hN-base.I32_wrap_i64(eG) < 0 {
		s = J
		t = K
		F = U
		w = T
		goto b
	}
	bY = aD
r:
	k7 = *(*int64)(unsafe.Add(a, uint64(l0+1632)))
	bZ = base.I64_div_u_s(bY, int64(1000))
	eH = k7 - bZ
	eI = 0
	if eI < eH {
		goto bp
	}
	eJ = eI
bq:
	hO = base.I32_wrap_i64(eJ)
	hP = *(*int32)(unsafe.Add(a, uint64(Y)))
	if hI != 0 {
		goto br
	}
bs:
	if !guarded && uint64(l0+1840)|(m.MemSize.Load()-uint64(l0+1840+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0+1840))) = hO
	if !guarded && uint64(bS)|(m.MemSize.Load()-uint64(bS+1)) >= 1<<48 {
		panic(oob{})
	}
	oa = int32(*(*uint8)(unsafe.Add(a, uint64(bS))))
	ob = oa | 64
	*(*uint8)(unsafe.Add(a, uint64(bS))) = uint8(ob)
	eK = *(*int64)(unsafe.Add(a, uint64(ep)))
	if uint64(bZ) <= uint64(eK) {
		goto bt
	}
bu:
	*(*int32)(unsafe.Add(a, uint64(eq))) = hP
	*(*int64)(unsafe.Add(a, uint64(ep))) = bZ
	s = J
	t = K
	F = U
	w = T
b:
	if bf&4 != 0 {
		goto bv
	}
bw:
	oh = *(*int32)(unsafe.Add(a, uint64(er)))
	*(*int32)(unsafe.Add(a, uint64(er))) = oh - E
	aE = c + 80
	if !guarded && uint64(aE)|(m.MemSize.Load()-uint64(aE+8)) >= 1<<48 {
		panic(oob{})
	}
	la = *(*int64)(unsafe.Add(a, uint64(aE)))
	if la == 0 {
		goto L
	}
	if guarded && uint64(c+32) >= m.MaxMem || !guarded && uint64(c+32)|(m.MemSize.Load()-uint64(c+32+8)) >= 1<<48 {
		panic(oob{})
	}
	lb = *(*int64)(unsafe.Add(a, uint64(c+32)))
	b0 = base.I64_div_u_s(lb, int64(1000))
	i = *(*int64)(unsafe.Add(a, uint64(d)+184))
	aF = i + 8
	if guarded && uint64(aF) >= m.MaxMem || !guarded && uint64(aF)|(m.MemSize.Load()-uint64(aF+4)) >= 1<<48 {
		panic(oob{})
	}
	oi = *(*int32)(unsafe.Add(a, uint64(aF)))
	if oi == 0 {
		goto M
	}
	eN = *(*int64)(unsafe.Add(a, uint64(eu)))
	if uint64(eN) < uint64(b0) {
		goto M
	}
	if b0 != eN {
		goto N
	}
	if !guarded && uint64(i+60)|(m.MemSize.Load()-uint64(i+60+4)) >= 1<<48 {
		panic(oob{})
	}
	oj = *(*int32)(unsafe.Add(a, uint64(i+60)))
	ok = *(*int32)(unsafe.Add(a, uint64(Y)))
	if 0 <= oj-ok {
		goto N
	}
M:
	aG = -64
	aH = c - aG
	if guarded && uint64(aH) >= m.MaxMem || !guarded && uint64(aH)|(m.MemSize.Load()-uint64(aH+4)) >= 1<<48 {
		panic(oob{})
	}
	ol = *(*int32)(unsafe.Add(a, uint64(aH)))
	hR = 1
	if !guarded && uint64(i+12)|(m.MemSize.Load()-uint64(i+12+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(i+12))) = int32(uint32(ol)>>(uint(hR)%32)) & 1048575
	om = *(*int32)(unsafe.Add(a, uint64(c+68)))
	*(*int32)(unsafe.Add(a, uint64(aF))) = om
	lc = *(*int64)(unsafe.Add(a, uint64(aE)))
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(i))) = lc
	on = int32(*(*uint8)(unsafe.Add(a, uint64(aH))))
	oo = on & hR
	if guarded && uint64(i-aG) >= m.MaxMem || !guarded && uint64(i-aG)|(m.MemSize.Load()-uint64(i-aG+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(i-aG))) = uint8(oo)
	op = int32(*(*uint8)(unsafe.Add(a, uint64(X))))
	if !guarded && uint64(i+65)|(m.MemSize.Load()-uint64(i+65+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(i+65))) = uint8(base.B2i32(op&146 != 0))
	oq = *(*int32)(unsafe.Add(a, uint64(Y)))
	*(*int32)(unsafe.Add(a, uint64(i+60))) = oq
	*(*int64)(unsafe.Add(a, uint64(eu))) = b0
	ld = *(*int64)(unsafe.Add(a, uint64(c+72)))
	eO = b0 - ld
	eP = 0
	if eP < eO {
		goto bx
	}
	eQ = eP
by:
	*(*int64)(unsafe.Add(a, uint64(i+24))) = eQ & 4294967295
N:
	or = int32(*(*uint8)(unsafe.Add(a, uint64(X))))
	if or&1 == 0 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint64(aE))) = 0
L:
	os = int32(*(*uint8)(unsafe.Add(a, uint64(c+52))))
	if os&2 != 0 {
		goto bz
	}
	c0 = F | 4
bA:
	dB = E + aj
	hS = 0
	if hs < hS {
		goto bB
	}
	ot = int32(*(*uint8)(unsafe.Add(a, uint64(c+56))))
	if ot&3 == 0 {
		goto s
	}
	if !guarded && uint64(c+192)|(m.MemSize.Load()-uint64(c+192+8)) >= 1<<48 {
		panic(oob{})
	}
	b1 = *(*int64)(unsafe.Add(a, uint64(c+192)))
	b2 = int64(*(*uint32)(unsafe.Add(a, uint64(c+184))))
	if guarded && uint64(b1+b2+28) >= m.MaxMem || !guarded && uint64(b1+b2+28)|(m.MemSize.Load()-uint64(b1+b2+28+4)) >= 1<<48 {
		panic(oob{})
	}
	hT = *(*int32)(unsafe.Add(a, uint64(b1+b2+28)))
	if hT-j < 0 {
		goto s
	}
	ou = *(*int32)(unsafe.Add(a, uint64(am)))
	if 0 <= hT-ou {
		goto s
	}
	df = c + 88
	le = *(*int64)(unsafe.Add(a, uint64(df)))
	*(*int64)(unsafe.Add(a, uint64(df))) = 0
	m.StepsLeft = b - 1
	Fn12124(m, c, l1, l0, 2)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(df))) = le
s:
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	lf = *(*int64)(unsafe.Add(a, uint64(c)))
	if lf == c {
		ad = 0
		goto t
	}
	eR = *(*int64)(unsafe.Add(a, uint64(c+8)))
	if eR == 0 {
		goto bC
	}
	ac = eR
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(ac+16) >= m.MaxMem || !guarded && uint64(ac+16)|(m.MemSize.Load()-uint64(ac+16+8)) >= 1<<48 {
		panic(oob{})
	}
	eS = *(*int64)(unsafe.Add(a, uint64(ac+16)))
	if eS != 0 {
		ac = eS
		goto bD
	}
	ad = ac
t:
	li = *(*int64)(unsafe.Add(a, uint64(es)))
	if li == c {
		goto bE
	}
bF:
	lj = *(*int64)(unsafe.Add(a, uint64(et)))
	if lj == c {
		goto bG
	}
bH:
	dC = 0
	eT = 0
	b3 = c + 88
	if !guarded && uint64(b3)|(m.MemSize.Load()-uint64(b3+8)) >= 1<<48 {
		panic(oob{})
	}
	aI = *(*int64)(unsafe.Add(a, uint64(b3)))
	b4 = c + 96
	if !guarded && uint64(b4)|(m.MemSize.Load()-uint64(b4+8)) >= 1<<48 {
		panic(oob{})
	}
	aJ = *(*int64)(unsafe.Add(a, uint64(b4)))
	if guarded && uint64(aI+8) >= m.MaxMem || !guarded && uint64(aI+8)|(m.MemSize.Load()-uint64(aI+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aI+8))) = aJ
	if guarded && uint64(aJ) >= m.MaxMem || !guarded && uint64(aJ)|(m.MemSize.Load()-uint64(aJ+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aJ))) = aI
	*(*int64)(unsafe.Add(a, uint64(b3))) = eT
	*(*int64)(unsafe.Add(a, uint64(b4))) = eT
	m.StepsLeft = b - 1
	Fn16373(m, c, l0+344)
	a = m.M
	b = m.StepsLeft
	eU = l0 + 328
	ov = *(*int32)(unsafe.Add(a, uint64(eU)))
	if !guarded && uint64(c+208)|(m.MemSize.Load()-uint64(c+208+4)) >= 1<<48 {
		panic(oob{})
	}
	ow = *(*int32)(unsafe.Add(a, uint64(c+208)))
	dD = ov - ow
	*(*int32)(unsafe.Add(a, uint64(eU))) = dD
	if guarded && uint64(l0+40) >= m.MaxMem || !guarded && uint64(l0+40)|(m.MemSize.Load()-uint64(l0+40+8)) >= 1<<48 {
		panic(oob{})
	}
	ae = *(*int64)(unsafe.Add(a, uint64(l0+40)))
	if guarded && uint64(ae+248) >= m.MaxMem || !guarded && uint64(ae+248)|(m.MemSize.Load()-uint64(ae+248+8)) >= 1<<48 {
		panic(oob{})
	}
	eV = *(*int64)(unsafe.Add(a, uint64(ae+248)))
	b5 = *(*int64)(unsafe.Add(a, uint64(c+192)))
	bh = *(*int32)(unsafe.Add(a, uint64(c+184)))
	if guarded && uint64(b5+base.I64_extend_i32_u(bh)) >= m.MaxMem || !guarded && uint64(b5+base.I64_extend_i32_u(bh))|(m.MemSize.Load()-uint64(b5+base.I64_extend_i32_u(bh)+1)) >= 1<<48 {
		panic(oob{})
	}
	ox = int32(*(*uint8)(unsafe.Add(a, uint64(b5+base.I64_extend_i32_u(bh)))))
	if ox&4 == dC {
		goto bI
	}
	if eV == 0 {
		goto c
	}
	eX = l0 + 308
	oB = *(*int32)(unsafe.Add(a, uint64(eX)))
	h1 = bh + oB + 576
	*(*int32)(unsafe.Add(a, uint64(eX))) = h1
	ll = *(*int64)(unsafe.Add(a, uint64(ae+248)))
	if ll == 0 {
		goto c
	}
	h2 = *(*int32)(unsafe.Add(a, uint64(l0+304)))
	if h2 != 0 {
		goto bJ
	}
	h6 = dC
bK:
	h7 = h1 - h6
	if h7 < 4096 {
		goto c
	}
	h8 = h7
bL:
	m.StepsLeft = b - 1
	Fn12010(m, l0, h8)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b - 1
	Fn12064(m, c)
	a = m.M
	b = m.StepsLeft
	if ad != 0 {
		c = ad
		r = s
		I = t
		u = c0
		aj = dB
		v = w
		goto bb
	}
	eY = s
	eZ = t
	h9 = c0
	ia = dB
	ib = w
bM:
	ic = 1
	lm = *(*int64)(unsafe.Add(a, uint64(l0+344)))
	if lm != 0 {
		goto O
	}
	oD = *(*int32)(unsafe.Add(a, uint64(l0+1540)))
	oE = *(*int32)(unsafe.Add(a, uint64(l0+1644)))
	if oD != oE {
		goto O
	}
	ln = *(*int64)(unsafe.Add(a, _consts[5]))
	id = base.I32_wrap_i64(ln)
	e0 = l0 + 1520
	e1 = int64(*(*uint8)(unsafe.Add(a, uint64(e0))))
	if e1 != 0 {
		goto bN
	}
bO:
	*(*int32)(unsafe.Add(a, uint64(l0+1524))) = id
	oH = 0
	*(*uint8)(unsafe.Add(a, uint64(e0))) = uint8(oH)
bP:
	ak = ic
	f = 0
	L = eY
	af = eZ
	V = h9
	n = ia
	G = 0
	H = ib
f:
	dF = *(*int32)(unsafe.Add(a, uint64(l0+1648)))
	e2 = l0 + 1664
	oL = *(*int32)(unsafe.Add(a, uint64(e2)))
	if uint32(oL-j) <= uint32(dF-j) {
		goto bQ
	}
bR:
	if G != 0 {
		goto bS
	}
	q = V
bT:
	if L == 0 {
		goto P
	}
	if q&8 != 0 {
		goto P
	}
	e3 = *(*int64)(unsafe.Add(a, uint64(l0+1632)))
	e4 = e3 - af
	e5 = 0
	if e5 < e4 {
		goto bU
	}
	e6 = e5
bV:
	b8 = e6 & 4294967295
	e7 = e3 - L
	e8 = 0
	if e8 < e7 {
		goto bW
	}
	e9 = e8
bX:
	b9 = e9 & 4294967295
	ih = 1
	if ak^ih|base.B2i32(n != ih) != 0 {
		aV = b8
		aW = b9
		o = q
		goto j
	}
	if nM != 0 {
		aV = b8
		aW = b9
		o = q
		goto j
	}
	oO = *(*int32)(unsafe.Add(a, uint64(l0+1360)))
	oP = *(*int32)(unsafe.Add(a, uint64(l0+1648)))
	if uint32(oO) <= uint32(oP-j) {
		aV = b8
		aW = b9
		o = q
		goto j
	}
	if q&2160 != 0 {
		goto bY
	}
	ii = q | 65536
bZ:
	oQ = *(*int32)(unsafe.Add(a, uint64(l0+1472)))
	ca = *(*int64)(unsafe.Add(a, uint64(d)+184))
	if guarded && uint64(ca+8) >= m.MaxMem || !guarded && uint64(ca+8)|(m.MemSize.Load()-uint64(ca+8+4)) >= 1<<48 {
		panic(oob{})
	}
	oR = *(*int32)(unsafe.Add(a, uint64(ca+8)))
	if oQ == oR+1 {
		goto b0
	}
	ij = q
b1:
	aV = b8
	aW = b9
	o = ij
j:
	fx = *(*int64)(unsafe.Add(a, uint64(d)+144))
	if fx != 0 {
		goto b2
	}
	ck = -1
	fF = aV
b3:
	lP = *(*int64)(unsafe.Add(a, uint64(d)+184))
	m.StepsLeft = b - 1
	pA = Fn14166(m, l0, o, aW, ck, fF, lP)
	a = m.M
	b = m.StepsLeft
	if o&20 != 0 {
		goto b4
	}
	if base.B2i32(0 <= ck)&pA&G == 0 {
		goto b5
	}
	l7 = *(*int64)(unsafe.Add(a, uint64(l0+1632)))
	if guarded && uint64(f+32) >= m.MaxMem || !guarded && uint64(f+32)|(m.MemSize.Load()-uint64(f+32+8)) >= 1<<48 {
		panic(oob{})
	}
	l8 = *(*int64)(unsafe.Add(a, uint64(f+32)))
	l9 = base.I64_div_u_s(l8, int64(1000))
	fQ = l7 - l9
	fR = 0
	if fR < fQ {
		goto b6
	}
	fS = fR
b7:
	if uint64(fS&4294967295) < uint64(ck) {
		goto b8
	}
	jz = o
b9:
	dU = jz
Q:
	cC = *(*int64)(unsafe.Add(a, uint64(l0+1128)))
	if guarded && uint64(cC+56) >= m.MaxMem || !guarded && uint64(cC+56)|(m.MemSize.Load()-uint64(cC+56+8)) >= 1<<48 {
		panic(oob{})
	}
	fT = *(*int64)(unsafe.Add(a, uint64(cC+56)))
	if fT != 0 {
		goto ca
	}
cb:
	p9 = *(*int32)(unsafe.Add(a, uint64(l0+1376)))
	if p9 < 0 {
		goto cc
	}
cd:
	qa = *(*int32)(unsafe.Add(a, uint64(l0+1372)))
	if qa < 0 {
		goto ce
	}
cf:
	qb = *(*int32)(unsafe.Add(a, uint64(l0+1400)))
	if qb < 0 {
		goto cg
	}
ch:
	qc = *(*int32)(unsafe.Add(a, uint64(l0+1660)))
	if qc != 0 {
		goto u
	}
	qd = int32(*(*uint8)(unsafe.Add(a, uint64(l0+1716))))
	if qd&112 == 0 {
		goto u
	}
	fX = l0 + 1372
	qe = *(*int32)(unsafe.Add(a, uint64(fX)))
	if qe != 0 {
		goto ci
	}
cj:
	fY = l0 + 1376
	qf = *(*int32)(unsafe.Add(a, uint64(fY)))
	if qf != 0 {
		goto ck
	}
cl:
	fZ = l0 + 1400
	qg = *(*int32)(unsafe.Add(a, uint64(fZ)))
	if qg == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint64(fZ))) = 0
u:
	qh = *(*int32)(unsafe.Add(a, uint64(d)+192))
	jA = qh | dU
	*(*int32)(unsafe.Add(a, uint64(d)+192)) = jA
	if guarded && uint64(l0+48) >= m.MaxMem || !guarded && uint64(l0+48)|(m.MemSize.Load()-uint64(l0+48+8)) >= 1<<48 {
		panic(oob{})
	}
	cD = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if guarded && uint64(cD+1564) >= m.MaxMem || !guarded && uint64(cD+1564)|(m.MemSize.Load()-uint64(cD+1564+1)) >= 1<<48 {
		panic(oob{})
	}
	qi = int32(*(*uint8)(unsafe.Add(a, uint64(cD+1564))))
	if qi&2 != 0 {
		goto k
	}
	jB = *(*int32)(unsafe.Add(a, uint64(d)+80))
	if jB == 0 {
		goto k
	}
	cE = l0 + 1853
	if !guarded && uint64(cE)|(m.MemSize.Load()-uint64(cE+1)) >= 1<<48 {
		panic(oob{})
	}
	jC = int32(*(*uint8)(unsafe.Add(a, uint64(cE))))
	qj = *(*int32)(unsafe.Add(a, uint64(l0+1848)))
	if jB-qj < 0 {
		goto cm
	}
	c9 = jC
cn:
	if c9&32 != 0 {
		goto co
	}
	if c9&31 != 0 {
		goto k
	}
	qn = 1
	*(*uint8)(unsafe.Add(a, uint64(l0+1852))) = uint8(qn)
k:
	qo = int32(*(*uint8)(unsafe.Add(a, uint64(l0+1616))))
	if qo&17 == 16 {
		goto cp
	}
	x = jA
	jH = 0
cq:
	cF = *(*int64)(unsafe.Add(a, uint64(l0+1128)))
	if guarded && uint64(cF+48) >= m.MaxMem || !guarded && uint64(cF+48)|(m.MemSize.Load()-uint64(cF+48+8)) >= 1<<48 {
		panic(oob{})
	}
	f1 = *(*int64)(unsafe.Add(a, uint64(cF+48)))
	if f1 != 0 {
		goto cr
	}
cs:
	qt = *(*int32)(unsafe.Add(a, uint64(l0+1392)))
	if qt != 0 {
		goto ct
	}
cu:
	if x&1047 == 0 {
		goto R
	}
	if x&2144 != 0 {
		goto R
	}
	qu = int32(*(*uint8)(unsafe.Add(a, uint64(l0+1168))))
	if qu&31 == 0 {
		y = x
		goto cv
	}
R:
	if x&3095 != 0 {
		goto cw
	}
	jJ = 1
	if !guarded && uint64(l1+192)|(m.MemSize.Load()-uint64(l1+192+8)) >= 1<<48 {
		panic(oob{})
	}
	cG = *(*int64)(unsafe.Add(a, uint64(l1+192)))
	cH = int64(*(*uint32)(unsafe.Add(a, uint64(l1+184))))
	if guarded && uint64(cG+cH+6) >= m.MaxMem || !guarded && uint64(cG+cH+6)|(m.MemSize.Load()-uint64(cG+cH+6+2)) >= 1<<48 {
		panic(oob{})
	}
	jK = int32(*(*uint16)(unsafe.Add(a, uint64(cG+cH+6))))
	if uint32(jK) <= uint32(jJ) {
		goto cx
	}
	jL = jK
cy:
	jM = jL
cz:
	m.StepsLeft = b - 1
	Fn14195(m, l0, j, jM, d+192, d+68)
	a = m.M
	b = m.StepsLeft
	qv = *(*int32)(unsafe.Add(a, uint64(d)+192))
	y = qv
cv:
	if y&4096 == 0 {
		goto S
	}
	qw = *(*int32)(unsafe.Add(a, uint64(l0+1660)))
	if qw != 0 {
		goto cA
	}
cB:
	m.StepsLeft = b - 1
	Fn14167(m, l0)
	a = m.M
	b = m.StepsLeft
S:
	if y&1027 != 0 {
		goto cC
	}
	jU = 1
cD:
	if jU == 0 {
		goto T
	}
	f8 = l0 + 456
	qE = *(*int32)(unsafe.Add(a, uint64(f8)))
	if qE != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint64(f8))) = 1
T:
	qF = *(*int32)(unsafe.Add(a, uint64(l0+1472)))
	a5 = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	jV = m.G2
	m.G2 = 0
	if guarded && uint64(a5+800) >= m.MaxMem || !guarded && uint64(a5+800)|(m.MemSize.Load()-uint64(a5+800+8)) >= 1<<48 {
		panic(oob{})
	}
	ml = *(*int64)(unsafe.Add(a, uint64(a5+800)))
	a6 = m.G1
	if guarded && uint64(a6+12) >= m.MaxMem || !guarded && uint64(a6+12)|(m.MemSize.Load()-uint64(a6+12+4)) >= 1<<48 {
		panic(oob{})
	}
	cJ = int64(*(*uint32)(unsafe.Add(a, uint64(a6+12))))
	if guarded && uint64(cJ<<3+12018992) >= m.MaxMem || !guarded && uint64(cJ<<3+12018992)|(m.MemSize.Load()-uint64(cJ<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	mm = *(*int64)(unsafe.Add(a, uint64(cJ<<3+12018992)))
	a7 = ml + mm + 936
	if guarded && uint64(a7) >= m.MaxMem || !guarded && uint64(a7)|(m.MemSize.Load()-uint64(a7+8)) >= 1<<48 {
		panic(oob{})
	}
	mn = *(*int64)(unsafe.Add(a, uint64(a7)))
	z = qF - bb
	*(*int64)(unsafe.Add(a, uint64(a7))) = mn + base.I64_extend_i32_u(z)
	if jV != 1 {
		goto U
	}
	cK = m.G3
	if guarded && uint64(cK) >= m.MaxMem || !guarded && uint64(cK)|(m.MemSize.Load()-uint64(cK+4)) >= 1<<48 {
		panic(oob{})
	}
	qG = *(*int32)(unsafe.Add(a, uint64(cK)))
	if qG == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
cE:
	if y&64 != 0 {
		goto cF
	}
V:
	qJ = int32(uint32(y)>>16) & 1
	*(*uint8)(unsafe.Add(a, uint64(d)+138)) = uint8(qJ)
	qK = *(*int32)(unsafe.Add(a, uint64(l0+1408)))
	jY = *(*int32)(unsafe.Add(a, uint64(l0+1684)))
	if jY == 0 {
		goto W
	}
	qL = *(*int32)(unsafe.Add(a, uint64(l0+1472)))
	if 0 <= jY-qL {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint64(l0+1684))) = 0
W:
	e = *(*int64)(unsafe.Add(a, uint64(d)+184))
	if z != 0 {
		goto cG
	}
cH:
	if guarded && uint64(e+48) >= m.MaxMem || !guarded && uint64(e+48)|(m.MemSize.Load()-uint64(e+48+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e+48))) = qK - mG
	if !guarded && uint64(e+52)|(m.MemSize.Load()-uint64(e+52+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e+52))) = z
	if mH&4 == 0 {
		goto cI
	}
cJ:
	if guarded && uint64(e+24) >= m.MaxMem || !guarded && uint64(e+24)|(m.MemSize.Load()-uint64(e+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e+24))) = -1
	if guarded && uint64(e+16) >= m.MaxMem || !guarded && uint64(e+16)|(m.MemSize.Load()-uint64(e+16+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e+16))) = -1
v:
	D = *(*int64)(unsafe.Add(a, uint64(l0+1128)))
	if guarded && uint64(D+8) >= m.MaxMem || !guarded && uint64(D+8)|(m.MemSize.Load()-uint64(D+8+8)) >= 1<<48 {
		panic(oob{})
	}
	gf = *(*int64)(unsafe.Add(a, uint64(D+8)))
	if gf != 0 {
		goto cK
	}
	qV = int32(*(*uint8)(unsafe.Add(a, uint64(l0+1168))))
	if int32(1)<<(uint(qV)%32)&12 != 0 {
		goto cL
	}
	q2 = *(*int32)(unsafe.Add(a, uint64(l0+1328)))
	cO = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if guarded && uint64(cO+1000) >= m.MaxMem || !guarded && uint64(cO+1000)|(m.MemSize.Load()-uint64(cO+1000+4)) >= 1<<48 {
		panic(oob{})
	}
	q3 = *(*int32)(unsafe.Add(a, uint64(cO+1000)))
	if uint32(q3) < uint32(q2) {
		goto cM
	}
	kf = 4
cN:
	if kf&y == 0 {
		goto X
	}
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+8)) >= 1<<48 {
		panic(oob{})
	}
	mx = *(*int64)(unsafe.Add(a, uint64(D)))
	m.StepsLeft = b - 1
	m.T0[mx].(func(*base.Module, int64, int32, int32))(m, l0, l, z)
	a = m.M
	b = m.StepsLeft
	my = *(*int64)(unsafe.Add(a, _consts[5]))
	if !guarded && uint64(l0+1888)|(m.MemSize.Load()-uint64(l0+1888+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint32)(unsafe.Add(a, uint64(l0+1888))) = uint32(my)
X:
	mz = int64(*(*uint32)(unsafe.Add(a, uint64(l0+1360))))
	cP = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	d3 = *(*int32)(unsafe.Add(a, uint64(l0+1364)))
	q4 = *(*int32)(unsafe.Add(a, uint64(l0+1412)))
	if uint32(d3) < uint32(int32(uint32(q4)>>1)) {
		goto cO
	}
	ba = 1604
cP:
	if guarded && uint64(cP+ba) >= m.MaxMem || !guarded && uint64(cP+ba)|(m.MemSize.Load()-uint64(cP+ba+4)) >= 1<<48 {
		panic(oob{})
	}
	mA = int64(*(*int32)(unsafe.Add(a, uint64(cP+ba))))
	kg = *(*int32)(unsafe.Add(a, uint64(l0+1660)))
	if uint32(kg) < uint32(d3) {
		goto cQ
	}
	kh = kg
cR:
	gj = mz * mA * base.I64_extend_i32_u(kh) * 80000
	ki = *(*int32)(unsafe.Add(a, uint64(l0+1656)))
	if ki != 0 {
		goto cS
	}
	di = gj
cT:
	gk = *(*int64)(unsafe.Add(a, uint64(l0+464)))
	if uint64(di) < uint64(gk) {
		goto cU
	}
	gl = gk
cV:
	*(*int64)(unsafe.Add(a, uint64(l0+432))) = gl
cW:
	dc = 1
	kj = *(*int32)(unsafe.Add(a, uint64(d)+68))
	if kj == 0 {
		k = dc
		goto a
	}
	if guarded && uint64(l0+18) >= m.MaxMem || !guarded && uint64(l0+18)|(m.MemSize.Load()-uint64(l0+18+1)) >= 1<<48 {
		panic(oob{})
	}
	q5 = int32(*(*uint8)(unsafe.Add(a, uint64(l0+18))))
	if q5 == 2 {
		k = dc
		goto a
	}
	if kj == 2 {
		goto cX
	}
cY:
	m.StepsLeft = b - 1
	Fn14225(m, l0)
	a = m.M
	b = m.StepsLeft
	k = dc
a:
	m.G0 = d + 208
	m.StepsLeft = b
	return k
P:
	fw = -1
	aV = fw
	aW = fw
	o = q
	goto j
a8:
	if cW&17 == 16 {
		goto cZ
	}
	bi = S
	it = be
c0:
	cf = *(*int64)(unsafe.Add(a, uint64(l0+1128)))
	if guarded && uint64(cf+48) >= m.MaxMem || !guarded && uint64(cf+48)|(m.MemSize.Load()-uint64(cf+48+8)) >= 1<<48 {
		panic(oob{})
	}
	fk = *(*int64)(unsafe.Add(a, uint64(cf+48)))
	if fk != 0 {
		goto c1
	}
c2:
	if bi&2048 != 0 {
		goto c3
	}
c4:
	fl = l0 + 352
	ag = *(*int64)(unsafe.Add(a, uint64(fl)))
	if ag == fl {
		goto g
	}
	if ag == 0 {
		goto g
	}
	pt = *(*int32)(unsafe.Add(a, uint64(l0+1356)))
	pu = *(*int32)(unsafe.Add(a, uint64(l0+1648)))
	if guarded && uint64(ag+44) >= m.MaxMem || !guarded && uint64(ag+44)|(m.MemSize.Load()-uint64(ag+44+4)) >= 1<<48 {
		panic(oob{})
	}
	pv = *(*int32)(unsafe.Add(a, uint64(ag+44)))
	if 0 <= pt+pu-pv {
		goto c5
	}
	iA = 20
	iB = *(*int32)(unsafe.Add(a, uint64(l0+1104)))
	if uint32(iB) <= uint32(iA) {
		goto c6
	}
	iC = iB
c7:
	iD = 10
	iE = int32(*(*uint8)(unsafe.Add(a, uint64(l0+1171))))
	if uint32(iD) <= uint32(iE) {
		goto c8
	}
	iF = iE
c9:
	fm = base.I64_extend_i32_u(iC) << (uint(base.I64_extend_i32_u(iF)) % 64)
	fn = l0 + 1112
	fo = int64(*(*uint32)(unsafe.Add(a, uint64(fn))))
	if uint64(fm) < uint64(fo) {
		goto da
	}
	fp = fo
db:
	c1 = base.I32_wrap_i64(fp)
	iG = *(*int32)(unsafe.Add(a, uint64(l0+1212)))
	if iG == 0 {
		dI = c1
		goto Y
	}
	iH = *(*int32)(unsafe.Add(a, uint64(l0+1208)))
	if iH == 0 {
		dI = c1
		goto Y
	}
	lI = *(*int64)(unsafe.Add(a, _consts[5]))
	iI = base.I32_wrap_i64(lI) - iH
	if iI < 0 {
		goto dc
	}
	iJ = iI
dd:
	iK = 2
	m.StepsLeft = b - 1
	lJ = Fn1875(m, iG)
	a = m.M
	b = m.StepsLeft
	iL = base.I32_wrap_i64(lJ) - iJ
	if iL <= iK {
		goto de
	}
	dH = iL
df:
	if uint32(dH) < uint32(c1) {
		goto dg
	}
	iM = c1
dh:
	dI = iM
Y:
	fq = 0
	lK = *(*int64)(unsafe.Add(a, uint64(l0+1576)))
	lL = *(*int64)(unsafe.Add(a, uint64(l0+1624)))
	fr = lK - lL
	if fq < fr {
		goto di
	}
	fs = fq
dj:
	ft = int64(*(*uint32)(unsafe.Add(a, uint64(fn))))
	lN = *(*int64)(unsafe.Add(a, _consts[5]))
	pw = 3
	*(*uint8)(unsafe.Add(a, uint64(l0+1170))) = uint8(pw)
	fu = fs + base.I64_extend_i32_u(dI)
	if uint64(fu) < uint64(ft) {
		goto dk
	}
	fv = ft
dl:
	m.StepsLeft = b - 1
	px = Fn1899(m, l0+392, lN+fv)
	a = m.M
	b = m.StepsLeft
	if px != 0 {
		goto g
	}
	iN = 1
	aU = l0 + 96
	if guarded && uint64(aU) >= m.MaxMem || !guarded && uint64(aU)|(m.MemSize.Load()-uint64(aU+4)) >= 1<<48 {
		panic(oob{})
	}
	dJ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(aU))), base.Ui32(iN)))
	if dJ == 0 {
		goto dm
	}
	if 0 <= dJ+1|dJ {
		goto g
	}
	iO = iN
dn:
	m.StepsLeft = b - 1
	Fn8760(m, aU, iO)
	a = m.M
	b = m.StepsLeft
g:
	iP = 1
	py = *(*int32)(unsafe.Add(a, uint64(l0+1392)))
	if py == 0 {
		k = iP
		goto a
	}
	pz = *(*int32)(unsafe.Add(a, uint64(d)+192))
	m.StepsLeft = b - 1
	Fn14198(m, l0, l, pz)
	a = m.M
	b = m.StepsLeft
	k = iP
	goto a
do:
	if l2&16384 == 0 {
		goto l
	}
	if !guarded && uint64(l0+1716)|(m.MemSize.Load()-uint64(l0+1716+1)) >= 1<<48 {
		panic(oob{})
	}
	oS = int32(*(*uint8)(unsafe.Add(a, uint64(l0+1716))))
	if oS&1 == 0 {
		goto l
	}
	if !guarded && uint64(l0+1748)|(m.MemSize.Load()-uint64(l0+1748+4)) >= 1<<48 {
		panic(oob{})
	}
	oT = *(*int32)(unsafe.Add(a, uint64(l0+1748)))
	if oT-ai < 0 {
		goto l
	}
	fa = l0 + 1704
	oU = *(*int32)(unsafe.Add(a, uint64(fa)))
	fb = l0 + 1708
	oV = *(*int32)(unsafe.Add(a, uint64(fb)))
	if oU-oV <= 0 {
		goto Z
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[142]) {
		panic(oob{})
	}
	oW = *(*int32)(unsafe.Add(a, _consts[143]))
	if oW != 0 {
		goto dp
	}
dq:
	lq = *(*int64)(unsafe.Add(a, _consts[144]))
	oX = *(*int32)(unsafe.Add(a, uint64(l0+1700)))
	if 0 <= base.I32_wrap_i64(lq)-oX-2147 {
		goto Z
	}
	oY = *(*int32)(unsafe.Add(a, uint64(l0+1704)))
	if oY != 0 {
		goto l
	}
Z:
	oZ = *(*int32)(unsafe.Add(a, uint64(fb)))
	*(*int32)(unsafe.Add(a, uint64(fa))) = oZ
	if !guarded && m.MemSize.Load() < uint64(_consts[142]) {
		panic(oob{})
	}
	o0 = *(*int32)(unsafe.Add(a, _consts[143]))
	if o0 != 0 {
		goto dr
	}
ds:
	lr = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*uint32)(unsafe.Add(a, uint64(l0+1700))) = uint32(lr)
l:
	o1 = int32(*(*uint8)(unsafe.Add(a, uint64(l1+54))))
	if o1 != 0 {
		goto dt
	}
du:
	k = 0
	goto a
aB:
	d6 = *(*int64)(unsafe.Add(a, uint64(l0+1480)))
	if guarded && uint64(l0+1320) >= m.MaxMem || !guarded && uint64(l0+1320)|(m.MemSize.Load()-uint64(l0+1320+4)) >= 1<<48 {
		panic(oob{})
	}
	d7 = int64(*(*uint32)(unsafe.Add(a, uint64(l0+1320))))
	if uint64(d6) < uint64(d7) {
		goto dv
	}
	d8 = d7
dw:
	if 0 <= gu+base.I32_wrap_i64(d8) {
		goto do
	}
	gv = -50
	if l2&32768 != 0 {
		k = gv
		goto a
	}
	if guarded && uint64(l0+48) >= m.MaxMem || !guarded && uint64(l0+48)|(m.MemSize.Load()-uint64(l0+48+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	bm = l0 + 1900
	if !guarded && uint64(bm)|(m.MemSize.Load()-uint64(bm+4)) >= 1<<48 {
		panic(oob{})
	}
	gw = *(*int32)(unsafe.Add(a, uint64(bm)))
	if gw == 0 {
		goto w
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[129]) {
		panic(oob{})
	}
	kp = *(*int64)(unsafe.Add(a, _consts[5]))
	gx = base.I32_wrap_i64(kp) - gw
	if gx < 0 {
		goto w
	}
	if guarded && uint64(g+1596) >= m.MaxMem || !guarded && uint64(g+1596)|(m.MemSize.Load()-uint64(g+1596+4)) >= 1<<48 {
		panic(oob{})
	}
	mI = *(*int32)(unsafe.Add(a, uint64(g+1596)))
	if mI <= gx {
		goto w
	}
	gy = m.G2
	m.G2 = 0
	if guarded && uint64(g+800) >= m.MaxMem || !guarded && uint64(g+800)|(m.MemSize.Load()-uint64(g+800+8)) >= 1<<48 {
		panic(oob{})
	}
	kq = *(*int64)(unsafe.Add(a, uint64(g+800)))
	bn = m.G1
	if guarded && uint64(bn+12) >= m.MaxMem || !guarded && uint64(bn+12)|(m.MemSize.Load()-uint64(bn+12+4)) >= 1<<48 {
		panic(oob{})
	}
	bo = int64(*(*uint32)(unsafe.Add(a, uint64(bn+12))))
	if guarded && uint64(bo<<3+12018992) >= m.MaxMem || !guarded && uint64(bo<<3+12018992)|(m.MemSize.Load()-uint64(bo<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	kr = *(*int64)(unsafe.Add(a, uint64(bo<<3+12018992)))
	an = kq + kr + 896
	if guarded && uint64(an) >= m.MaxMem || !guarded && uint64(an)|(m.MemSize.Load()-uint64(an+8)) >= 1<<48 {
		panic(oob{})
	}
	ks = *(*int64)(unsafe.Add(a, uint64(an)))
	*(*int64)(unsafe.Add(a, uint64(an))) = ks + 1
	if gy != 1 {
		goto aa
	}
	bp = m.G3
	if guarded && uint64(bp) >= m.MaxMem || !guarded && uint64(bp)|(m.MemSize.Load()-uint64(bp+4)) >= 1<<48 {
		panic(oob{})
	}
	mJ = *(*int32)(unsafe.Add(a, uint64(bp)))
	if mJ == 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
ab:
	k = gv
	goto a
dv:
	d8 = d6
	goto dw
w:
	if !guarded && m.MemSize.Load() < uint64(_consts[129]) {
		panic(oob{})
	}
	kt = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*uint32)(unsafe.Add(a, uint64(bm))) = uint32(kt)
	if guarded && uint64(g+1588) >= m.MaxMem || !guarded && uint64(g+1588)|(m.MemSize.Load()-uint64(g+1588+4)) >= 1<<48 {
		panic(oob{})
	}
	dk = *(*int32)(unsafe.Add(a, uint64(g+1588)))
	if dk != 2147483647 {
		goto dx
	}
dy:
	gC = m.G2
	m.G2 = 0
	if guarded && uint64(g+800) >= m.MaxMem || !guarded && uint64(g+800)|(m.MemSize.Load()-uint64(g+800+8)) >= 1<<48 {
		panic(oob{})
	}
	kw = *(*int64)(unsafe.Add(a, uint64(g+800)))
	bs = m.G1
	if guarded && uint64(bs+12) >= m.MaxMem || !guarded && uint64(bs+12)|(m.MemSize.Load()-uint64(bs+12+4)) >= 1<<48 {
		panic(oob{})
	}
	bt = int64(*(*uint32)(unsafe.Add(a, uint64(bs+12))))
	if guarded && uint64(bt<<3+12018992) >= m.MaxMem || !guarded && uint64(bt<<3+12018992)|(m.MemSize.Load()-uint64(bt<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	kx = *(*int64)(unsafe.Add(a, uint64(bt<<3+12018992)))
	ao = kw + kx + 688
	if guarded && uint64(ao) >= m.MaxMem || !guarded && uint64(ao)|(m.MemSize.Load()-uint64(ao+8)) >= 1<<48 {
		panic(oob{})
	}
	ky = *(*int64)(unsafe.Add(a, uint64(ao)))
	*(*int64)(unsafe.Add(a, uint64(ao))) = ky + 1
	if gC != 1 {
		goto ac
	}
	bu = m.G3
	if guarded && uint64(bu) >= m.MaxMem || !guarded && uint64(bu)|(m.MemSize.Load()-uint64(bu+4)) >= 1<<48 {
		panic(oob{})
	}
	mM = *(*int32)(unsafe.Add(a, uint64(bu)))
	if mM == 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
dz:
	mN = *(*int32)(unsafe.Add(a, uint64(l0+1640)))
	m.StepsLeft = b - 1
	Fn14224(m, l0, mN, 0)
	a = m.M
	b = m.StepsLeft
dA:
	goto ab
aa:
	m.G2 = gy
	goto ab
dx:
	ku = *(*int64)(unsafe.Add(a, _consts[5]))
	kv = base.I64_div_u_s(ku, int64(100))
	gz = base.I32_wrap_i64(kv)
	bq = g + 1672
	if !guarded && uint64(bq)|(m.MemSize.Load()-uint64(bq+4)) >= 1<<48 {
		panic(oob{})
	}
	mK = *(*int32)(unsafe.Add(a, uint64(bq)))
	if gz != mK {
		goto dB
	}
dC:
	br = g + 1676
	if !guarded && uint64(br)|(m.MemSize.Load()-uint64(br+4)) >= 1<<48 {
		panic(oob{})
	}
	gB = *(*int32)(unsafe.Add(a, uint64(br)))
	if gB == 0 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint64(br))) = gB - 1
	goto dy
dB:
	*(*int32)(unsafe.Add(a, uint64(bq))) = gz
	m.StepsLeft = b - 1
	mL = Fn9377(m, dk)
	a = m.M
	b = m.StepsLeft
	gA = 1
	if !guarded && uint64(g+1676)|(m.MemSize.Load()-uint64(g+1676+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(g+1676))) = mL + int32(uint32(dk+gA)>>(uint(gA)%32))
	goto dC
ac:
	m.G2 = gC
	goto dz
aC:
	gD = -51
	if l2&32768 != 0 {
		k = gD
		goto a
	}
	if guarded && uint64(l0+48) >= m.MaxMem || !guarded && uint64(l0+48)|(m.MemSize.Load()-uint64(l0+48+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	bv = l0 + 1900
	if !guarded && uint64(bv)|(m.MemSize.Load()-uint64(bv+4)) >= 1<<48 {
		panic(oob{})
	}
	gE = *(*int32)(unsafe.Add(a, uint64(bv)))
	if gE == 0 {
		goto x
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[129]) {
		panic(oob{})
	}
	kz = *(*int64)(unsafe.Add(a, _consts[5]))
	gF = base.I32_wrap_i64(kz) - gE
	if gF < 0 {
		goto x
	}
	if guarded && uint64(h+1596) >= m.MaxMem || !guarded && uint64(h+1596)|(m.MemSize.Load()-uint64(h+1596+4)) >= 1<<48 {
		panic(oob{})
	}
	mP = *(*int32)(unsafe.Add(a, uint64(h+1596)))
	if mP <= gF {
		goto x
	}
	gG = m.G2
	m.G2 = 0
	if guarded && uint64(h+800) >= m.MaxMem || !guarded && uint64(h+800)|(m.MemSize.Load()-uint64(h+800+8)) >= 1<<48 {
		panic(oob{})
	}
	kA = *(*int64)(unsafe.Add(a, uint64(h+800)))
	bw = m.G1
	if guarded && uint64(bw+12) >= m.MaxMem || !guarded && uint64(bw+12)|(m.MemSize.Load()-uint64(bw+12+4)) >= 1<<48 {
		panic(oob{})
	}
	bx = int64(*(*uint32)(unsafe.Add(a, uint64(bw+12))))
	if guarded && uint64(bx<<3+12018992) >= m.MaxMem || !guarded && uint64(bx<<3+12018992)|(m.MemSize.Load()-uint64(bx<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	kB = *(*int64)(unsafe.Add(a, uint64(bx<<3+12018992)))
	ap = kA + kB + 896
	if guarded && uint64(ap) >= m.MaxMem || !guarded && uint64(ap)|(m.MemSize.Load()-uint64(ap+8)) >= 1<<48 {
		panic(oob{})
	}
	kC = *(*int64)(unsafe.Add(a, uint64(ap)))
	*(*int64)(unsafe.Add(a, uint64(ap))) = kC + 1
	if gG != 1 {
		goto ad
	}
	by = m.G3
	if guarded && uint64(by) >= m.MaxMem || !guarded && uint64(by)|(m.MemSize.Load()-uint64(by+4)) >= 1<<48 {
		panic(oob{})
	}
	mQ = *(*int32)(unsafe.Add(a, uint64(by)))
	if mQ == 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
ae:
	k = gD
	goto a
x:
	if !guarded && m.MemSize.Load() < uint64(_consts[129]) {
		panic(oob{})
	}
	kD = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*uint32)(unsafe.Add(a, uint64(bv))) = uint32(kD)
	if guarded && uint64(h+1588) >= m.MaxMem || !guarded && uint64(h+1588)|(m.MemSize.Load()-uint64(h+1588+4)) >= 1<<48 {
		panic(oob{})
	}
	dl = *(*int32)(unsafe.Add(a, uint64(h+1588)))
	if dl != 2147483647 {
		goto dD
	}
dE:
	gK = m.G2
	m.G2 = 0
	if guarded && uint64(h+800) >= m.MaxMem || !guarded && uint64(h+800)|(m.MemSize.Load()-uint64(h+800+8)) >= 1<<48 {
		panic(oob{})
	}
	kG = *(*int64)(unsafe.Add(a, uint64(h+800)))
	bB = m.G1
	if guarded && uint64(bB+12) >= m.MaxMem || !guarded && uint64(bB+12)|(m.MemSize.Load()-uint64(bB+12+4)) >= 1<<48 {
		panic(oob{})
	}
	bC = int64(*(*uint32)(unsafe.Add(a, uint64(bB+12))))
	if guarded && uint64(bC<<3+12018992) >= m.MaxMem || !guarded && uint64(bC<<3+12018992)|(m.MemSize.Load()-uint64(bC<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	kH = *(*int64)(unsafe.Add(a, uint64(bC<<3+12018992)))
	aq = kG + kH + 688
	if guarded && uint64(aq) >= m.MaxMem || !guarded && uint64(aq)|(m.MemSize.Load()-uint64(aq+8)) >= 1<<48 {
		panic(oob{})
	}
	kI = *(*int64)(unsafe.Add(a, uint64(aq)))
	*(*int64)(unsafe.Add(a, uint64(aq))) = kI + 1
	if gK != 1 {
		goto af
	}
	bD = m.G3
	if guarded && uint64(bD) >= m.MaxMem || !guarded && uint64(bD)|(m.MemSize.Load()-uint64(bD+4)) >= 1<<48 {
		panic(oob{})
	}
	mT = *(*int32)(unsafe.Add(a, uint64(bD)))
	if mT == 0 {
		goto af
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
dF:
	mU = *(*int32)(unsafe.Add(a, uint64(l0+1640)))
	m.StepsLeft = b - 1
	Fn14224(m, l0, mU, 0)
	a = m.M
	b = m.StepsLeft
dG:
	goto ae
ad:
	m.G2 = gG
	goto ae
dD:
	kE = *(*int64)(unsafe.Add(a, _consts[5]))
	kF = base.I64_div_u_s(kE, int64(100))
	gH = base.I32_wrap_i64(kF)
	bz = h + 1672
	if !guarded && uint64(bz)|(m.MemSize.Load()-uint64(bz+4)) >= 1<<48 {
		panic(oob{})
	}
	mR = *(*int32)(unsafe.Add(a, uint64(bz)))
	if gH != mR {
		goto dH
	}
dI:
	bA = h + 1676
	if !guarded && uint64(bA)|(m.MemSize.Load()-uint64(bA+4)) >= 1<<48 {
		panic(oob{})
	}
	gJ = *(*int32)(unsafe.Add(a, uint64(bA)))
	if gJ == 0 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint64(bA))) = gJ - 1
	goto dE
dH:
	*(*int32)(unsafe.Add(a, uint64(bz))) = gH
	m.StepsLeft = b - 1
	mS = Fn9377(m, dl)
	a = m.M
	b = m.StepsLeft
	gI = 1
	if !guarded && uint64(h+1676)|(m.MemSize.Load()-uint64(h+1676+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(h+1676))) = mS + int32(uint32(dl+gI)>>(uint(gI)%32))
	goto dI
af:
	m.G2 = gK
	goto dF
aD:
	mV = 0
	if guarded && uint64(l0+1169) >= m.MaxMem || !guarded && uint64(l0+1169)|(m.MemSize.Load()-uint64(l0+1169+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0+1169))) = uint8(mV)
	gL = l2 | 1024
	*(*int32)(unsafe.Add(a, uint64(d)+192)) = gL
	O = gL
	goto aE
aF:
	dn = 0
	do = j
	goto D
aG:
	ar = d9
	goto aH
aI:
	if gM&1 == 0 {
		bc = O
		goto y
	}
	if !guarded && uint64(l0+1748)|(m.MemSize.Load()-uint64(l0+1748+4)) >= 1<<48 {
		panic(oob{})
	}
	mZ = *(*int32)(unsafe.Add(a, uint64(l0+1748)))
	m0 = *(*int32)(unsafe.Add(a, uint64(l1+40)))
	if mZ-m0 < 0 {
		bc = O
		goto y
	}
	dd = l0 + 1704
	gN = *(*int32)(unsafe.Add(a, uint64(dd)))
	eb = l0 + 1708
	m1 = *(*int32)(unsafe.Add(a, uint64(eb)))
	if gN-m1 <= 0 {
		dp = gN
		goto ag
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[142]) {
		panic(oob{})
	}
	m2 = *(*int32)(unsafe.Add(a, _consts[143]))
	if m2 != 0 {
		goto dJ
	}
dK:
	kJ = *(*int64)(unsafe.Add(a, _consts[144]))
	gO = *(*int32)(unsafe.Add(a, uint64(dd)))
	m3 = *(*int32)(unsafe.Add(a, uint64(l0+1700)))
	if 0 <= base.I32_wrap_i64(kJ)-m3-2147 {
		dp = gO
		goto ag
	}
	if gO != 0 {
		bc = O
		goto y
	}
	dp = 0
ag:
	gP = *(*int32)(unsafe.Add(a, uint64(eb)))
	*(*int32)(unsafe.Add(a, uint64(dd))) = gP
	if !guarded && m.MemSize.Load() < uint64(_consts[142]) {
		panic(oob{})
	}
	m4 = *(*int32)(unsafe.Add(a, _consts[143]))
	if m4 != 0 {
		goto dL
	}
dM:
	kK = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*uint32)(unsafe.Add(a, uint64(l0+1700))) = uint32(kK)
	gQ = 0
	if gQ < gP-dp {
		goto dN
	}
	gR = gQ
dO:
	bc = gR | O
y:
	*(*int32)(unsafe.Add(a, uint64(d)+192)) = bc
	P = bc
	goto aJ
dJ:
	ec = 0
	m.StepsLeft = b - 1
	Fn427(m, 194201, 1172, ec, ec)
	a = m.M
	b = m.StepsLeft
	goto dK
dL:
	ed = 0
	m.StepsLeft = b - 1
	Fn427(m, 194201, 1172, ed, ed)
	a = m.M
	b = m.StepsLeft
	goto dM
dN:
	gR = 262144
	goto dO
aK:
	*(*int32)(unsafe.Add(a, uint64(l0+1388))) = ai
	ee = l0 + 1648
	m5 = *(*int32)(unsafe.Add(a, uint64(ee)))
	*(*int32)(unsafe.Add(a, uint64(ee))) = l
	ef = l0 + 1480
	kL = *(*int64)(unsafe.Add(a, uint64(ef)))
	*(*int64)(unsafe.Add(a, uint64(ef))) = kL + base.I64_extend_i32_u(l-m5)
	gS = m.G2
	m.G2 = 0
	if guarded && uint64(l0+48) >= m.MaxMem || !guarded && uint64(l0+48)|(m.MemSize.Load()-uint64(l0+48+8)) >= 1<<48 {
		panic(oob{})
	}
	bE = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if guarded && uint64(bE+800) >= m.MaxMem || !guarded && uint64(bE+800)|(m.MemSize.Load()-uint64(bE+800+8)) >= 1<<48 {
		panic(oob{})
	}
	kM = *(*int64)(unsafe.Add(a, uint64(bE+800)))
	bF = m.G1
	if guarded && uint64(bF+12) >= m.MaxMem || !guarded && uint64(bF+12)|(m.MemSize.Load()-uint64(bF+12+4)) >= 1<<48 {
		panic(oob{})
	}
	bG = int64(*(*uint32)(unsafe.Add(a, uint64(bF+12))))
	if guarded && uint64(bG<<3+12018992) >= m.MaxMem || !guarded && uint64(bG<<3+12018992)|(m.MemSize.Load()-uint64(bG<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	kN = *(*int64)(unsafe.Add(a, uint64(bG<<3+12018992)))
	as = kM + kN + 216
	if guarded && uint64(as) >= m.MaxMem || !guarded && uint64(as)|(m.MemSize.Load()-uint64(as+8)) >= 1<<48 {
		panic(oob{})
	}
	kO = *(*int64)(unsafe.Add(a, uint64(as)))
	*(*int64)(unsafe.Add(a, uint64(as))) = kO + 1
	if gS != 1 {
		goto dP
	}
	bH = m.G3
	if guarded && uint64(bH) >= m.MaxMem || !guarded && uint64(bH)|(m.MemSize.Load()-uint64(bH+4)) >= 1<<48 {
		panic(oob{})
	}
	m6 = *(*int32)(unsafe.Add(a, uint64(bH)))
	if m6 != 0 {
		m.StepsLeft = b - 1
		Fn166(m)
		a = m.M
		b = m.StepsLeft
		S = P
		goto e
	}
dP:
	m.G2 = gS
	S = P
	goto e
aL:
	dq = P | 1
	goto F
E:
	m.G2 = gT
	dq = P
	goto F
aM:
	na = int32(*(*uint8)(unsafe.Add(a, uint64(l0+1717))))
	Q = gW << (uint(na&15) % 32)
	goto aN
aO:
	nk = *(*int32)(unsafe.Add(a, uint64(l0+1476)))
	gZ = (nk<<22 + 20971520) & 29360128
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint64(eg))) = cQ
	goto aR
aS:
	g9 = cS
	goto aT
aU:
	hb = ha
	goto aV
aW:
	hd = hc
	goto aX
aY:
	he = g9
	goto aZ
a0:
	cT = he
	goto a1
a2:
	nw = *(*int32)(unsafe.Add(a, uint64(l0+1196)))
	nx = int32(*(*uint16)(unsafe.Add(a, uint64(aw))))
	hf = nw - nx - 20
	if hf < cR {
		goto dQ
	}
	hg = cR
dR:
	hh = hg - g5
	hi = *(*int32)(unsafe.Add(a, uint64(ax)))
	if hi < hh {
		goto dS
	}
	hj = hi
dT:
	hk = hj - dr + 20
	if cT < hk {
		goto dU
	}
	hl = hk
dV:
	hm = hl
	goto a3
dQ:
	hg = hf
	goto dR
dS:
	hj = hh
	goto dT
dU:
	hl = cT
	goto dV
a4:
	m.StepsLeft = b - 1
	nA = Fn14193(m, l0, l1, j, d+144)
	a = m.M
	b = m.StepsLeft
	hn = nA | dt
	*(*int32)(unsafe.Add(a, uint64(d)+192)) = hn
	cU = hn
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint64(az))) = 0
	goto a7
a9:
	eY = p
	eZ = p
	h9 = be
	ia = 0
	ib = hq
	goto bM
I:
	od = *(*int32)(unsafe.Add(a, uint64(ew)))
	*(*int32)(unsafe.Add(a, uint64(ew))) = od - E
	oe = *(*int32)(unsafe.Add(a, uint64(d)+168))
	if !guarded && uint64(c+112)|(m.MemSize.Load()-uint64(c+112+4)) >= 1<<48 {
		panic(oob{})
	}
	of = *(*int32)(unsafe.Add(a, uint64(c+112)))
	*(*int32)(unsafe.Add(a, uint64(d)+168)) = oe - of
	s = r
	t = I
	F = hQ
	w = v
	goto b
dW:
	*(*int64)(unsafe.Add(a, uint64(d+48))) = 939429
	*(*int32)(unsafe.Add(a, uint64(d)+40)) = 3575
	*(*int64)(unsafe.Add(a, uint64(d)+32)) = 939015
	eL = d + 32
	k9 = m.G0
	eM = 16
	aa = k9 - eM
	m.G0 = aa
	if guarded && uint64(aa) >= m.MaxMem || !guarded && uint64(aa)|(m.MemSize.Load()-uint64(aa+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aa)+8)) = eL
	m.StepsLeft = b - 1
	Fn1592(m, 939313, eL)
	a = m.M
	b = m.StepsLeft
	m.G0 = aa + eM
	m.StepsLeft = b - 1
	Fn424(m, 939355, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dX:
	de = 16
	*(*int64)(unsafe.Add(a, uint64(d+de))) = 939429
	*(*int32)(unsafe.Add(a, uint64(d)+8)) = 3574
	*(*int64)(unsafe.Add(a, uint64(d))) = 939015
	k8 = m.G0
	Z = k8 - de
	m.G0 = Z
	if guarded && uint64(Z) >= m.MaxMem || !guarded && uint64(Z)|(m.MemSize.Load()-uint64(Z+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(Z)+8)) = d
	m.StepsLeft = b - 1
	Fn1592(m, 939313, d)
	a = m.M
	b = m.StepsLeft
	m.G0 = Z + de
	m.StepsLeft = b - 1
	Fn424(m, 939355, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	bg = 1
	if dw == bg {
		goto dY
	}
	if 0 <= cX-dx {
		goto dZ
	}
	ht = 0
	if !guarded && uint64(c+126)|(m.MemSize.Load()-uint64(c+126+1)) >= 1<<48 {
		panic(oob{})
	}
	nN = int32(*(*uint8)(unsafe.Add(a, uint64(c+126))))
	if nN&1 == ht {
		goto z
	}
	if !guarded && uint64(c+192)|(m.MemSize.Load()-uint64(c+192+8)) >= 1<<48 {
		panic(oob{})
	}
	bT = *(*int64)(unsafe.Add(a, uint64(c+192)))
	bU = int64(*(*uint32)(unsafe.Add(a, uint64(c+184))))
	if guarded && uint64(bT+bU+32) >= m.MaxMem || !guarded && uint64(bT+bU+32)|(m.MemSize.Load()-uint64(bT+bU+32+4)) >= 1<<48 {
		panic(oob{})
	}
	nO = *(*int32)(unsafe.Add(a, uint64(bT+bU+32)))
	if nO&1073741823 == 1 {
		goto z
	}
	m.StepsLeft = b - 1
	nP = Fn12086(m, c)
	a = m.M
	b = m.StepsLeft
	if nP == 0 {
		goto z
	}
	dy = -12
ah:
	if dy != 0 {
		goto d0
	}
	hF = int32(*(*uint16)(unsafe.Add(a, uint64(aA))))
	hG = dw - hF
	if hG == 0 {
		goto d1
	}
	if hF == 0 {
		goto dX
	}
	nY = *(*int32)(unsafe.Add(a, uint64(aB)))
	hH = *(*int32)(unsafe.Add(a, uint64(Y)))
	if 0 <= nY-hH {
		goto dW
	}
	E = hG
	dz = hH
	goto bd
dY:
	ak = 1
	f = c
	L = r
	af = I
	V = u
	n = aj
	G = bg
	H = v
	goto f
dZ:
	ak = 1
	f = c
	L = r
	af = I
	V = u
	n = aj
	G = bg
	H = v
	goto f
z:
	ey = c + 40
	m.StepsLeft = b - 1
	cY = Fn14234(m, c, dx-cX)
	a = m.M
	b = m.StepsLeft
	nQ = *(*int32)(unsafe.Add(a, uint64(ey)))
	*(*int32)(unsafe.Add(a, uint64(ey))) = cY + nQ
	bV = c + 208
	if !guarded && uint64(bV)|(m.MemSize.Load()-uint64(bV+4)) >= 1<<48 {
		panic(oob{})
	}
	nR = *(*int32)(unsafe.Add(a, uint64(bV)))
	*(*int32)(unsafe.Add(a, uint64(bV))) = nR - cY
	ez = l0 + 328
	nS = *(*int32)(unsafe.Add(a, uint64(ez)))
	hu = nS - cY
	*(*int32)(unsafe.Add(a, uint64(ez))) = hu
	bW = *(*int64)(unsafe.Add(a, uint64(c+192)))
	bX = int64(*(*uint32)(unsafe.Add(a, uint64(c+184))))
	if guarded && uint64(bW+bX) >= m.MaxMem || !guarded && uint64(bW+bX)|(m.MemSize.Load()-uint64(bW+bX+1)) >= 1<<48 {
		panic(oob{})
	}
	nT = int32(*(*uint8)(unsafe.Add(a, uint64(bW+bX))))
	if nT&4 != 0 {
		goto m
	}
	if guarded && uint64(l0+40) >= m.MaxMem || !guarded && uint64(l0+40)|(m.MemSize.Load()-uint64(l0+40+8)) >= 1<<48 {
		panic(oob{})
	}
	k1 = *(*int64)(unsafe.Add(a, uint64(l0+40)))
	aC = k1 + 248
	if guarded && uint64(aC) >= m.MaxMem || !guarded && uint64(aC)|(m.MemSize.Load()-uint64(aC+8)) >= 1<<48 {
		panic(oob{})
	}
	k2 = *(*int64)(unsafe.Add(a, uint64(aC)))
	if k2 == 0 {
		goto m
	}
	eA = l0 + 308
	nU = *(*int32)(unsafe.Add(a, uint64(eA)))
	hv = nU + cY
	*(*int32)(unsafe.Add(a, uint64(eA))) = hv
	k3 = *(*int64)(unsafe.Add(a, uint64(aC)))
	if k3 == 0 {
		goto m
	}
	hw = *(*int32)(unsafe.Add(a, uint64(l0+304)))
	if hw != 0 {
		goto d2
	}
	hA = ht
d3:
	hB = hv - hA
	if hB < 4096 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn12010(m, l0, hB)
	a = m.M
	b = m.StepsLeft
m:
	nW = int32(*(*uint16)(unsafe.Add(a, uint64(c+48))))
	if uint32(nW) < 2 {
		goto d4
	}
	hC = *(*int32)(unsafe.Add(a, uint64(c+112)))
	eB = c + 50
	cZ = int32(*(*uint16)(unsafe.Add(a, uint64(eB))))
	if uint32(cZ) < uint32(hC) {
		goto d5
	}
	hD = 0
	hE = 1
d6:
	*(*uint16)(unsafe.Add(a, uint64(c+48))) = uint16(hE)
	*(*uint16)(unsafe.Add(a, uint64(eB))) = uint16(hD)
	dy = 0
	goto ah
d2:
	nV = *(*int32)(unsafe.Add(a, uint64(l0+160)))
	hx = hw - (hu + nV)
	hy = 0
	if hy < hx {
		goto d7
	}
	hz = hy
d8:
	hA = hz
	goto d3
d7:
	hz = hx
	goto d8
d4:
	dy = 0
	goto ah
d5:
	nX = base.I32_div_u_s(cZ+hC-1, cZ)
	hD = cZ
	hE = nX
	goto d6
d0:
	ak = 1
	f = c
	L = r
	af = I
	V = u
	n = aj
	G = bg
	H = v
	goto f
d1:
	ak = 1
	f = c
	L = r
	af = I
	V = u
	n = aj
	G = bg
	H = v
	goto f
be:
	if bf&2 != 0 {
		goto d9
	}
ea:
	hJ = u | 8
	if bf&1 == 0 {
		J = r
		K = I
		T = v
		U = hJ
		goto bl
	}
	hQ = hJ
	goto I
d9:
	nZ = *(*int32)(unsafe.Add(a, uint64(ex)))
	*(*int32)(unsafe.Add(a, uint64(ex))) = nZ - E
	goto ea
bf:
	eF = eD
	goto bg
bh:
	hK = cX
	goto bi
bj:
	hL = u
	goto bk
bm:
	if guarded && uint64(c+32) >= m.MaxMem || !guarded && uint64(c+32)|(m.MemSize.Load()-uint64(c+32+8)) >= 1<<48 {
		panic(oob{})
	}
	k4 = *(*int64)(unsafe.Add(a, uint64(c+32)))
	bY = k4
	goto r
bn:
	k5 = base.I64_div_u_s(aD, int64(1000))
	eG = k5
	goto bo
bp:
	eJ = eH
	goto bq
br:
	n9 = *(*int32)(unsafe.Add(a, uint64(l0+1420)))
	if uint32(hO) < uint32(n9) {
		s = J
		t = K
		F = U
		w = T
		goto b
	}
	goto bs
bt:
	if bZ != eK {
		s = J
		t = K
		F = U
		w = T
		goto b
	}
	oc = *(*int32)(unsafe.Add(a, uint64(eq)))
	if 0 <= oc-hP {
		s = J
		t = K
		F = U
		w = T
		goto b
	}
	goto bu
bv:
	og = *(*int32)(unsafe.Add(a, uint64(ev)))
	*(*int32)(unsafe.Add(a, uint64(ev))) = og - E
	goto bw
bx:
	eQ = eO
	goto by
bz:
	if !guarded && uint64(l0+2152)|(m.MemSize.Load()-uint64(l0+2152+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0+2152))) = 0
	c0 = F | 16
	goto bA
bB:
	ak = hS
	f = c
	L = s
	af = t
	V = c0
	n = dB
	G = 1
	H = w
	goto f
bC:
	ab = c
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(ab) >= m.MaxMem || !guarded && uint64(ab)|(m.MemSize.Load()-uint64(ab+8)) >= 1<<48 {
		panic(oob{})
	}
	lg = *(*int64)(unsafe.Add(a, uint64(ab)))
	B = lg & -4
	if B == 0 {
		ad = B
		goto t
	}
	if guarded && uint64(B+8) >= m.MaxMem || !guarded && uint64(B+8)|(m.MemSize.Load()-uint64(B+8+8)) >= 1<<48 {
		panic(oob{})
	}
	lh = *(*int64)(unsafe.Add(a, uint64(B+8)))
	if ab == lh {
		ab = B
		goto eb
	}
	ad = B
	goto t
bE:
	*(*int64)(unsafe.Add(a, uint64(es))) = 0
	goto bF
bG:
	*(*int64)(unsafe.Add(a, uint64(et))) = ad
	goto bH
bI:
	if eV == 0 {
		goto c
	}
	eW = l0 + 308
	oy = *(*int32)(unsafe.Add(a, uint64(eW)))
	oz = *(*int32)(unsafe.Add(a, uint64(c+208)))
	hU = oy + oz
	*(*int32)(unsafe.Add(a, uint64(eW))) = hU
	lk = *(*int64)(unsafe.Add(a, uint64(ae+248)))
	if lk == 0 {
		goto c
	}
	hV = *(*int32)(unsafe.Add(a, uint64(l0+304)))
	if hV != 0 {
		goto ec
	}
	hZ = dC
ed:
	h0 = hU - hZ
	if 4095 < h0 {
		h8 = h0
		goto bL
	}
	goto c
ec:
	oA = *(*int32)(unsafe.Add(a, uint64(l0+160)))
	hW = hV - (dD + oA)
	hX = 0
	if hX < hW {
		goto ee
	}
	hY = hX
ef:
	hZ = hY
	goto ed
ee:
	hY = hW
	goto ef
bJ:
	oC = *(*int32)(unsafe.Add(a, uint64(l0+160)))
	h3 = h2 - (dD + oC)
	h4 = 0
	if h4 < h3 {
		goto eg
	}
	h5 = h4
eh:
	h6 = h5
	goto bK
eg:
	h5 = h3
	goto eh
O:
	dE = int32(*(*uint8)(unsafe.Add(a, uint64(l0+1520))))
	if dE == ic {
		goto ei
	}
ej:
	goto bP
bN:
	aK = l0 + (e1-1)&4294967295<<2 + 1528
	if guarded && uint64(aK) >= m.MaxMem || !guarded && uint64(aK)|(m.MemSize.Load()-uint64(aK+4)) >= 1<<48 {
		panic(oob{})
	}
	oF = *(*int32)(unsafe.Add(a, uint64(aK)))
	oG = *(*int32)(unsafe.Add(a, uint64(l0+1524)))
	*(*int32)(unsafe.Add(a, uint64(aK))) = oF + id - oG
	goto bO
ei:
	lo = *(*int64)(unsafe.Add(a, _consts[5]))
	ie = base.I32_wrap_i64(lo)
	if dE != 0 {
		goto ek
	}
el:
	*(*int32)(unsafe.Add(a, uint64(l0+1524))) = ie
	oK = 1
	*(*uint8)(unsafe.Add(a, uint64(l0+1520))) = uint8(oK)
	goto ej
ek:
	aL = l0 + (base.I64_extend_i32_u(dE)-1)&4294967295<<2 + 1528
	if guarded && uint64(aL) >= m.MaxMem || !guarded && uint64(aL)|(m.MemSize.Load()-uint64(aL+4)) >= 1<<48 {
		panic(oob{})
	}
	oI = *(*int32)(unsafe.Add(a, uint64(aL)))
	oJ = *(*int32)(unsafe.Add(a, uint64(l0+1524)))
	*(*int32)(unsafe.Add(a, uint64(aL))) = oI + ie - oJ
	goto el
bQ:
	*(*int32)(unsafe.Add(a, uint64(e2))) = dF
	goto bR
bS:
	if guarded && uint64(f+56) >= m.MaxMem || !guarded && uint64(f+56)|(m.MemSize.Load()-uint64(f+56+1)) >= 1<<48 {
		panic(oob{})
	}
	oM = int32(*(*uint8)(unsafe.Add(a, uint64(f+56))))
	if oM&3 == 0 {
		goto A
	}
	if !guarded && uint64(f+192)|(m.MemSize.Load()-uint64(f+192+8)) >= 1<<48 {
		panic(oob{})
	}
	b6 = *(*int64)(unsafe.Add(a, uint64(f+192)))
	b7 = int64(*(*uint32)(unsafe.Add(a, uint64(f+184))))
	if guarded && uint64(b6+b7+28) >= m.MaxMem || !guarded && uint64(b6+b7+28)|(m.MemSize.Load()-uint64(b6+b7+28+4)) >= 1<<48 {
		panic(oob{})
	}
	ig = *(*int32)(unsafe.Add(a, uint64(b6+b7+28)))
	if ig-j < 0 {
		goto A
	}
	if 0 <= ig-dF {
		goto A
	}
	dg = f + 88
	lp = *(*int64)(unsafe.Add(a, uint64(dg)))
	*(*int64)(unsafe.Add(a, uint64(dg))) = 0
	m.StepsLeft = b - 1
	Fn12124(m, f, l1, l0, 2)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(dg))) = lp
A:
	if guarded && uint64(f+54) >= m.MaxMem || !guarded && uint64(f+54)|(m.MemSize.Load()-uint64(f+54+1)) >= 1<<48 {
		panic(oob{})
	}
	oN = int32(*(*uint8)(unsafe.Add(a, uint64(f+54))))
	q = oN&1<<13 | V
	goto bT
bU:
	e6 = e4
	goto bV
bW:
	e9 = e7
	goto bX
bY:
	ii = q
	goto bZ
b0:
	ij = ii
	goto b1
dp:
	fc = 0
	m.StepsLeft = b - 1
	Fn427(m, 194201, 1172, fc, fc)
	a = m.M
	b = m.StepsLeft
	goto dq
dr:
	fd = 0
	m.StepsLeft = b - 1
	Fn427(m, 194201, 1172, fd, fd)
	a = m.M
	b = m.StepsLeft
	goto ds
dt:
	m.StepsLeft = b - 1
	o2 = Fn14193(m, l0, l1, j, d+144)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint64(d)+192)) = o2 | l2
	al = 0
	m.StepsLeft = b - 1
	Fn14195(m, l0, j, al, d+192, d+68)
	a = m.M
	b = m.StepsLeft
	o3 = *(*int32)(unsafe.Add(a, uint64(d)+192))
	o4 = *(*int32)(unsafe.Add(a, uint64(l0+1472)))
	if guarded && uint64(l0+48) >= m.MaxMem || !guarded && uint64(l0+48)|(m.MemSize.Load()-uint64(l0+48+8)) >= 1<<48 {
		panic(oob{})
	}
	aM = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	ik = m.G2
	m.G2 = al
	if guarded && uint64(aM+800) >= m.MaxMem || !guarded && uint64(aM+800)|(m.MemSize.Load()-uint64(aM+800+8)) >= 1<<48 {
		panic(oob{})
	}
	ls = *(*int64)(unsafe.Add(a, uint64(aM+800)))
	aN = m.G1
	if guarded && uint64(aN+12) >= m.MaxMem || !guarded && uint64(aN+12)|(m.MemSize.Load()-uint64(aN+12+4)) >= 1<<48 {
		panic(oob{})
	}
	cb = int64(*(*uint32)(unsafe.Add(a, uint64(aN+12))))
	if guarded && uint64(cb<<3+12018992) >= m.MaxMem || !guarded && uint64(cb<<3+12018992)|(m.MemSize.Load()-uint64(cb<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	lt = *(*int64)(unsafe.Add(a, uint64(cb<<3+12018992)))
	aO = ls + lt + 936
	if guarded && uint64(aO) >= m.MaxMem || !guarded && uint64(aO)|(m.MemSize.Load()-uint64(aO+8)) >= 1<<48 {
		panic(oob{})
	}
	lu = *(*int64)(unsafe.Add(a, uint64(aO)))
	il = o4 - bb
	*(*int64)(unsafe.Add(a, uint64(aO))) = lu + base.I64_extend_i32_u(il)
	if ik != 1 {
		goto ai
	}
	cc = m.G3
	if guarded && uint64(cc) >= m.MaxMem || !guarded && uint64(cc)|(m.MemSize.Load()-uint64(cc+4)) >= 1<<48 {
		panic(oob{})
	}
	o5 = *(*int32)(unsafe.Add(a, uint64(cc)))
	if o5 == 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
em:
	if o3&64 != 0 {
		goto en
	}
aj:
	io = *(*int32)(unsafe.Add(a, uint64(d)+68))
	if io == 0 {
		k = al
		goto a
	}
	if guarded && uint64(l0+18) >= m.MaxMem || !guarded && uint64(l0+18)|(m.MemSize.Load()-uint64(l0+18+1)) >= 1<<48 {
		panic(oob{})
	}
	o8 = int32(*(*uint8)(unsafe.Add(a, uint64(l0+18))))
	if o8 == 2 {
		k = al
		goto a
	}
	if io == 2 {
		goto eo
	}
ep:
	m.StepsLeft = b - 1
	Fn14225(m, l0)
	a = m.M
	b = m.StepsLeft
	goto du
ai:
	m.G2 = ik
	goto em
en:
	o6 = int32(*(*uint8)(unsafe.Add(a, uint64(l0+1616))))
	im = m.G2
	m.G2 = 0
	lv = *(*int64)(unsafe.Add(a, uint64(aM+800)))
	cd = int64(*(*uint32)(unsafe.Add(a, uint64(aN+12))))
	if guarded && uint64(cd<<3+12018992) >= m.MaxMem || !guarded && uint64(cd<<3+12018992)|(m.MemSize.Load()-uint64(cd<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	lw = *(*int64)(unsafe.Add(a, uint64(cd<<3+12018992)))
	aP = lv + lw + 944
	if guarded && uint64(aP) >= m.MaxMem || !guarded && uint64(aP)|(m.MemSize.Load()-uint64(aP+8)) >= 1<<48 {
		panic(oob{})
	}
	lx = *(*int64)(unsafe.Add(a, uint64(aP)))
	if o6&17 == 1 {
		goto eq
	}
	in = al
er:
	*(*int64)(unsafe.Add(a, uint64(aP))) = lx + base.I64_extend_i32_u(in)
	if im != 1 {
		goto ak
	}
	ce = m.G3
	if guarded && uint64(ce) >= m.MaxMem || !guarded && uint64(ce)|(m.MemSize.Load()-uint64(ce+4)) >= 1<<48 {
		panic(oob{})
	}
	o7 = *(*int32)(unsafe.Add(a, uint64(ce)))
	if o7 == 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
	goto aj
eq:
	in = il
	goto er
ak:
	m.G2 = im
	goto aj
eo:
	m.StepsLeft = b - 1
	o9 = Fn14226(m, l0)
	a = m.M
	b = m.StepsLeft
	pa = int32(*(*uint8)(unsafe.Add(a, uint64(l0+18))))
	if pa == 7 {
		goto n
	}
	ip = 0
	pb = *(*int32)(unsafe.Add(a, uint64(l0+520)))
	m.StepsLeft = b - 1
	pc = Fn14227(m, l0, o9, 1, ip, pb&131072|2080)
	a = m.M
	b = m.StepsLeft
	if pc == ip {
		goto n
	}
	pd = *(*int32)(unsafe.Add(a, uint64(l0+1660)))
	if pd != 0 {
		goto n
	}
	pe = int32(*(*uint8)(unsafe.Add(a, uint64(l0+1170))))
	if pe != 0 {
		goto n
	}
	iq = 20
	ir = *(*int32)(unsafe.Add(a, uint64(l0+1104)))
	if uint32(ir) <= uint32(iq) {
		goto es
	}
	is = ir
et:
	ly = *(*int64)(unsafe.Add(a, uint64(l0+1576)))
	lz = *(*int64)(unsafe.Add(a, uint64(l0+1624)))
	fe = ly - lz
	if 0 < fe {
		goto eu
	}
	ff = 0
ev:
	fg = int64(*(*uint32)(unsafe.Add(a, uint64(l0+1112))))
	if !guarded && m.MemSize.Load() < uint64(_consts[129]) {
		panic(oob{})
	}
	lB = *(*int64)(unsafe.Add(a, _consts[5]))
	pf = 3
	*(*uint8)(unsafe.Add(a, uint64(l0+1170))) = uint8(pf)
	fh = ff + base.I64_extend_i32_u(is)
	if uint64(fh) < uint64(fg) {
		goto ew
	}
	fi = fg
ex:
	m.StepsLeft = b - 1
	Fn12018(m, l0, l0+392, lB+fi)
	a = m.M
	b = m.StepsLeft
n:
	if !guarded && uint64(l0+2148)|(m.MemSize.Load()-uint64(l0+2148+4)) >= 1<<48 {
		panic(oob{})
	}
	pg = *(*int32)(unsafe.Add(a, uint64(l0+2148)))
	ph = *(*int32)(unsafe.Add(a, uint64(l0+1644)))
	if pg-ph < 0 {
		k = al
		goto a
	}
	fj = l0 + 1857
	pi = int32(*(*uint16)(unsafe.Add(a, uint64(fj))))
	pj = pi & 61439
	*(*uint16)(unsafe.Add(a, uint64(fj))) = uint16(pj)
	goto ep
es:
	is = iq
	goto et
eu:
	m.StepsLeft = b - 1
	lA = Fn1879(m, fe)
	a = m.M
	b = m.StepsLeft
	ff = lA
	goto ev
ew:
	fi = fh
	goto ex
cZ:
	pk = *(*int32)(unsafe.Add(a, uint64(l0+1472)))
	pl = *(*int32)(unsafe.Add(a, uint64(d)+168))
	m.StepsLeft = b - 1
	pm = Fn14197(m, l0, l1, pk-bb, pl, d+192)
	a = m.M
	b = m.StepsLeft
	pn = *(*int32)(unsafe.Add(a, uint64(d)+192))
	bi = pn
	it = pm
	goto c0
c1:
	if bi&64 != 0 {
		goto ey
	}
	iu = 1
ez:
	m.StepsLeft = b - 1
	m.T0[fk].(func(*base.Module, int64, int32))(m, l0, bi<<23>>31&iu|bi&2)
	a = m.M
	b = m.StepsLeft
	goto c2
ey:
	iu = 5
	goto ez
c3:
	iv = 0
	m.StepsLeft = b - 1
	Fn14195(m, l0, j, iv, d+192, d+68)
	a = m.M
	b = m.StepsLeft
	po = *(*int32)(unsafe.Add(a, uint64(d)+192))
	pp = *(*int32)(unsafe.Add(a, uint64(l0+1472)))
	if guarded && uint64(l0+48) >= m.MaxMem || !guarded && uint64(l0+48)|(m.MemSize.Load()-uint64(l0+48+8)) >= 1<<48 {
		panic(oob{})
	}
	aQ = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	iw = m.G2
	m.G2 = iv
	if guarded && uint64(aQ+800) >= m.MaxMem || !guarded && uint64(aQ+800)|(m.MemSize.Load()-uint64(aQ+800+8)) >= 1<<48 {
		panic(oob{})
	}
	lC = *(*int64)(unsafe.Add(a, uint64(aQ+800)))
	aR = m.G1
	if guarded && uint64(aR+12) >= m.MaxMem || !guarded && uint64(aR+12)|(m.MemSize.Load()-uint64(aR+12+4)) >= 1<<48 {
		panic(oob{})
	}
	cg = int64(*(*uint32)(unsafe.Add(a, uint64(aR+12))))
	if guarded && uint64(cg<<3+12018992) >= m.MaxMem || !guarded && uint64(cg<<3+12018992)|(m.MemSize.Load()-uint64(cg<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	lD = *(*int64)(unsafe.Add(a, uint64(cg<<3+12018992)))
	aS = lC + lD + 936
	if guarded && uint64(aS) >= m.MaxMem || !guarded && uint64(aS)|(m.MemSize.Load()-uint64(aS+8)) >= 1<<48 {
		panic(oob{})
	}
	lE = *(*int64)(unsafe.Add(a, uint64(aS)))
	ix = pp - bb
	*(*int64)(unsafe.Add(a, uint64(aS))) = lE + base.I64_extend_i32_u(ix)
	if iw != 1 {
		goto al
	}
	ch = m.G3
	if guarded && uint64(ch) >= m.MaxMem || !guarded && uint64(ch)|(m.MemSize.Load()-uint64(ch+4)) >= 1<<48 {
		panic(oob{})
	}
	pq = *(*int32)(unsafe.Add(a, uint64(ch)))
	if pq == 0 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
eA:
	if po&64 != 0 {
		goto eB
	}
am:
	goto c4
al:
	m.G2 = iw
	goto eA
eB:
	pr = int32(*(*uint8)(unsafe.Add(a, uint64(l0+1616))))
	iy = m.G2
	m.G2 = 0
	lF = *(*int64)(unsafe.Add(a, uint64(aQ+800)))
	ci = int64(*(*uint32)(unsafe.Add(a, uint64(aR+12))))
	if guarded && uint64(ci<<3+12018992) >= m.MaxMem || !guarded && uint64(ci<<3+12018992)|(m.MemSize.Load()-uint64(ci<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	lG = *(*int64)(unsafe.Add(a, uint64(ci<<3+12018992)))
	aT = lF + lG + 944
	if guarded && uint64(aT) >= m.MaxMem || !guarded && uint64(aT)|(m.MemSize.Load()-uint64(aT+8)) >= 1<<48 {
		panic(oob{})
	}
	lH = *(*int64)(unsafe.Add(a, uint64(aT)))
	if pr&17 == 1 {
		goto eC
	}
	iz = it
eD:
	*(*int64)(unsafe.Add(a, uint64(aT))) = lH + base.I64_extend_i32_u(iz)
	if iy != 1 {
		goto an
	}
	cj = m.G3
	if guarded && uint64(cj) >= m.MaxMem || !guarded && uint64(cj)|(m.MemSize.Load()-uint64(cj+4)) >= 1<<48 {
		panic(oob{})
	}
	ps = *(*int32)(unsafe.Add(a, uint64(cj)))
	if ps == 0 {
		goto an
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
	goto am
eC:
	iz = ix
	goto eD
an:
	m.G2 = iy
	goto am
c5:
	dG = 0
	*(*int32)(unsafe.Add(a, uint64(l0+1208))) = dG
	*(*uint8)(unsafe.Add(a, uint64(l0+1171))) = uint8(dG)
	*(*uint8)(unsafe.Add(a, uint64(l0+1170))) = uint8(dG)
	goto g
c6:
	iC = iA
	goto c7
c8:
	iF = iD
	goto c9
da:
	fp = fm
	goto db
dc:
	iJ = 0
	goto dd
de:
	dH = iK
	goto df
dg:
	iM = dH
	goto dh
di:
	lM = base.I64_div_u_s(fr, int64(10000000))
	fs = lM
	goto dj
dk:
	fv = fu
	goto dl
dm:
	iO = 2
	goto dn
b2:
	fy = *(*int64)(unsafe.Add(a, uint64(l0+1632)))
	lO = *(*int64)(unsafe.Add(a, uint64(d)+152))
	fz = fy - lO
	fA = 0
	if fA < fz {
		goto eE
	}
	fB = fA
eF:
	fC = fy - fx
	fD = 0
	if fD < fC {
		goto eG
	}
	fE = fD
eH:
	ck = fE & 4294967295
	fF = fB & 4294967295
	goto b3
eE:
	fB = fz
	goto eF
eG:
	fE = fC
	goto eH
b4:
	pB = *(*int32)(unsafe.Add(a, uint64(l0+1200)))
	if pB&2147483647 == 0 {
		goto B
	}
	pC = *(*int32)(unsafe.Add(a, uint64(l0+1648)))
	if !guarded && uint64(l0+2220)|(m.MemSize.Load()-uint64(l0+2220+4)) >= 1<<48 {
		panic(oob{})
	}
	pD = *(*int32)(unsafe.Add(a, uint64(l0+2220)))
	if pC-pD < 0 {
		goto B
	}
	dK = *(*int32)(unsafe.Add(a, uint64(l0+1364)))
	dL = *(*int32)(unsafe.Add(a, uint64(l0+1412)))
	pE = int32(*(*uint8)(unsafe.Add(a, uint64(l0+1168))))
	if int32(1)<<(uint(pE)%32)&12 != 0 {
		goto eI
	}
	iQ = int32(uint32(dK)>>1) + int32(uint32(dK)>>2)
	if uint32(iQ) < uint32(dL) {
		goto eJ
	}
	iR = iQ
eK:
	iS = iR
eL:
	*(*int32)(unsafe.Add(a, uint64(l0+2144))) = iS
	pF = *(*int32)(unsafe.Add(a, uint64(l0+1360)))
	cl = *(*int64)(unsafe.Add(a, uint64(l0+1136)))
	if guarded && uint64(cl+8) >= m.MaxMem || !guarded && uint64(cl+8)|(m.MemSize.Load()-uint64(cl+8+2)) >= 1<<48 {
		panic(oob{})
	}
	pG = int32(*(*uint16)(unsafe.Add(a, uint64(cl+8))))
	pH = int32(*(*uint16)(unsafe.Add(a, uint64(l0+1174))))
	pI = int32(*(*uint16)(unsafe.Add(a, uint64(l0+1380))))
	lQ = int64(*(*uint32)(unsafe.Add(a, uint64(l0+1200))))
	lR = base.I64_div_u_s(base.I64_extend_i32_s(pG+(pH+(pF+pI)))*base.I64_extend_i32_u(dK), lQ&2147483647)
	iT = base.I32_wrap_i64(lR)
	if uint32(iT) <= 1 {
		goto eM
	}
	bj = iT
eN:
	if 0 < bj {
		goto ao
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[145]) {
		panic(oob{})
	}
	pJ = int32(*(*uint8)(unsafe.Add(a, _consts[146])))
	if pJ != 0 {
		goto ao
	}
	pK = 1
	*(*uint8)(unsafe.Add(a, _consts[146])) = uint8(pK)
	fG = 0
	m.StepsLeft = b - 1
	Fn427(m, 939160, 1533, fG, fG)
	a = m.M
	b = m.StepsLeft
ao:
	*(*int32)(unsafe.Add(a, uint64(l0+1876))) = 0
	*(*int32)(unsafe.Add(a, uint64(l0+1364))) = bj
	lS = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*uint32)(unsafe.Add(a, uint64(l0+1888))) = uint32(lS)
	fH = l0 + 1412
	dM = *(*int32)(unsafe.Add(a, uint64(fH)))
	pL = int32(*(*uint8)(unsafe.Add(a, uint64(l0+1168))))
	if int32(1)<<(uint(pL)%32)&12 != 0 {
		goto eO
	}
	iU = int32(uint32(bj)>>1) + int32(uint32(bj)>>2)
	if uint32(iU) < uint32(dM) {
		goto eP
	}
	iV = iU
eQ:
	iW = iV
eR:
	*(*int32)(unsafe.Add(a, uint64(fH))) = iW
	fI = l0 + 1200
	iX = *(*int32)(unsafe.Add(a, uint64(fI)))
	*(*int32)(unsafe.Add(a, uint64(fI))) = iX & -2147483648
	*(*int32)(unsafe.Add(a, uint64(l0+1196))) = iX & 2147483647
	c2 = *(*int32)(unsafe.Add(a, uint64(l0+1120)))
	fJ = l0 + 1192
	pM = *(*int32)(unsafe.Add(a, uint64(fJ)))
	if uint32(c2) < uint32(pM) {
		goto eS
	}
eT:
	iY = int32(*(*uint16)(unsafe.Add(a, uint64(l0+1174))))
	c3 = int32(*(*uint16)(unsafe.Add(a, uint64(l0+1722))))
	lT = *(*int64)(unsafe.Add(a, uint64(l0+1136)))
	aX = lT + 8
	if guarded && uint64(aX) >= m.MaxMem || !guarded && uint64(aX)|(m.MemSize.Load()-uint64(aX+2)) >= 1<<48 {
		panic(oob{})
	}
	pN = int32(*(*uint16)(unsafe.Add(a, uint64(aX))))
	if guarded && uint64(l0+48) >= m.MaxMem || !guarded && uint64(l0+48)|(m.MemSize.Load()-uint64(l0+48+8)) >= 1<<48 {
		panic(oob{})
	}
	lU = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	aY = lU + 964
	if guarded && uint64(aY) >= m.MaxMem || !guarded && uint64(aY)|(m.MemSize.Load()-uint64(aY+4)) >= 1<<48 {
		panic(oob{})
	}
	iZ = *(*int32)(unsafe.Add(a, uint64(aY)))
	*(*int32)(unsafe.Add(a, uint64(l0+1120))) = c2
	i0 = *(*int32)(unsafe.Add(a, uint64(l0+1320)))
	c4 = int32(uint32(i0) >> (uint(base.B2i32(536 < uint32(i0))) % 32))
	dN = int32(*(*uint16)(unsafe.Add(a, uint64(l0+1380))))
	i1 = 68 - dN
	if i1 < c4 {
		goto eU
	}
	i2 = i1
eV:
	i3 = c2 - pN - 20
	if i3 < c3 {
		goto eW
	}
	i4 = c3
eX:
	i5 = i4 - iY
	if iZ < i5 {
		goto eY
	}
	i6 = iZ
eZ:
	dO = i6 - dN + 20
	if c4 < dO {
		goto e0
	}
	i7 = dO
e1:
	if c4 != 0 {
		goto e2
	}
	c5 = dO
e3:
	pO = *(*int32)(unsafe.Add(a, uint64(l0+1200)))
	if pO < 0 {
		goto e4
	}
	jf = c5
e5:
	*(*int32)(unsafe.Add(a, uint64(l0+1360))) = jf
	jg = m.G2
	m.G2 = 0
	cm = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if guarded && uint64(cm+800) >= m.MaxMem || !guarded && uint64(cm+800)|(m.MemSize.Load()-uint64(cm+800+8)) >= 1<<48 {
		panic(oob{})
	}
	lV = *(*int64)(unsafe.Add(a, uint64(cm+800)))
	cn = m.G1
	if guarded && uint64(cn+12) >= m.MaxMem || !guarded && uint64(cn+12)|(m.MemSize.Load()-uint64(cn+12+4)) >= 1<<48 {
		panic(oob{})
	}
	co = int64(*(*uint32)(unsafe.Add(a, uint64(cn+12))))
	if guarded && uint64(co<<3+12018992) >= m.MaxMem || !guarded && uint64(co<<3+12018992)|(m.MemSize.Load()-uint64(co<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	lW = *(*int64)(unsafe.Add(a, uint64(co<<3+12018992)))
	aZ = lV + lW + 928
	if guarded && uint64(aZ) >= m.MaxMem || !guarded && uint64(aZ)|(m.MemSize.Load()-uint64(aZ+8)) >= 1<<48 {
		panic(oob{})
	}
	lX = *(*int64)(unsafe.Add(a, uint64(aZ)))
	*(*int64)(unsafe.Add(a, uint64(aZ))) = lX + 1
	if jg != 1 {
		goto ap
	}
	cp = m.G3
	if guarded && uint64(cp) >= m.MaxMem || !guarded && uint64(cp)|(m.MemSize.Load()-uint64(cp+4)) >= 1<<48 {
		panic(oob{})
	}
	pR = *(*int32)(unsafe.Add(a, uint64(cp)))
	if pR == 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
B:
	c6 = o | 4096
	pS = int32(*(*uint8)(unsafe.Add(a, uint64(l0+1716))))
	if pS&112 == 0 {
		goto e6
	}
	if 0 <= H-do {
		dT = c6
		goto aq
	}
	p1 = *(*int32)(unsafe.Add(a, uint64(l0+1376)))
	if p1 == 0 {
		ah = l0 + 1648
		goto ar
	}
	fP = *(*int64)(unsafe.Add(a, uint64(l0+1608)))
	if fP == 0 {
		ah = l0 + 1644
		goto ar
	}
	ah = fP + 40
ar:
	if guarded && uint64(ah) >= m.MaxMem || !guarded && uint64(ah)|(m.MemSize.Load()-uint64(ah+4)) >= 1<<48 {
		panic(oob{})
	}
	jt = *(*int32)(unsafe.Add(a, uint64(ah)))
	if H-jt < 0 {
		goto e7
	}
as:
	dT = c6
aq:
	if G != 0 {
		goto e8
	}
	a3 = am
e9:
	if guarded && uint64(a3) >= m.MaxMem || !guarded && uint64(a3)|(m.MemSize.Load()-uint64(a3+4)) >= 1<<48 {
		panic(oob{})
	}
	p5 = *(*int32)(unsafe.Add(a, uint64(a3)))
	*(*int32)(unsafe.Add(a, uint64(d)+168)) = p5 - j
	dU = dT
	goto Q
eI:
	iS = dL
	goto eL
eJ:
	iR = dL
	goto eK
eM:
	bj = 1
	goto eN
eO:
	iW = dM
	goto eR
eP:
	iV = dM
	goto eQ
eS:
	*(*int32)(unsafe.Add(a, uint64(fJ))) = c2
	goto eT
eU:
	i2 = c4
	goto eV
eW:
	i4 = i3
	goto eX
eY:
	i6 = i5
	goto eZ
e0:
	i7 = i2
	goto e1
e2:
	c5 = i7
	goto e3
e4:
	pP = *(*int32)(unsafe.Add(a, uint64(l0+1196)))
	pQ = int32(*(*uint16)(unsafe.Add(a, uint64(aX))))
	i8 = pP - pQ - 20
	if i8 < c3 {
		goto fa
	}
	i9 = c3
fb:
	ja = i9 - iY
	jb = *(*int32)(unsafe.Add(a, uint64(aY)))
	if jb < ja {
		goto fc
	}
	jc = jb
fd:
	jd = jc - dN + 20
	if c5 < jd {
		goto fe
	}
	je = jd
ff:
	jf = je
	goto e5
fa:
	i9 = i8
	goto fb
fc:
	jc = ja
	goto fd
fe:
	je = c5
	goto ff
ap:
	m.G2 = jg
	goto B
e6:
	c7 = *(*int32)(unsafe.Add(a, uint64(l0+1376)))
	if 0 < n {
		goto fg
	}
	jk = c7
fh:
	jl = 1
	fM = l0 + 1372
	jm = *(*int32)(unsafe.Add(a, uint64(fM)))
	if uint32(jm) <= uint32(jl) {
		goto fi
	}
	dR = jm
fj:
	fN = l0 + 1660
	bk = *(*int32)(unsafe.Add(a, uint64(fN)))
	if uint32(dR) < uint32(bk) {
		goto fk
	}
	dS = bk
fl:
	if uint32(dS+jk) <= uint32(bk) {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint64(l0+1376))) = bk - dS
	jn = bk + n
	a0 = l0 + 48
	if guarded && uint64(a0) >= m.MaxMem || !guarded && uint64(a0)|(m.MemSize.Load()-uint64(a0+8)) >= 1<<48 {
		panic(oob{})
	}
	cq = *(*int64)(unsafe.Add(a, uint64(a0)))
	if guarded && uint64(cq+1572) >= m.MaxMem || !guarded && uint64(cq+1572)|(m.MemSize.Load()-uint64(cq+1572+4)) >= 1<<48 {
		panic(oob{})
	}
	jo = *(*int32)(unsafe.Add(a, uint64(cq+1572)))
	if uint32(jn) < uint32(jo) {
		goto fm
	}
	jp = jo
fn:
	*(*int32)(unsafe.Add(a, uint64(l0+1328))) = jp
	cr = l0 + 1872
	if !guarded && uint64(cr)|(m.MemSize.Load()-uint64(cr+4)) >= 1<<48 {
		panic(oob{})
	}
	pW = *(*int32)(unsafe.Add(a, uint64(cr)))
	jq = 1
	*(*int32)(unsafe.Add(a, uint64(cr))) = pW + jq
	jr = m.G2
	m.G2 = 0
	cs = *(*int64)(unsafe.Add(a, uint64(a0)))
	if guarded && uint64(cs+800) >= m.MaxMem || !guarded && uint64(cs+800)|(m.MemSize.Load()-uint64(cs+800+8)) >= 1<<48 {
		panic(oob{})
	}
	lY = *(*int64)(unsafe.Add(a, uint64(cs+800)))
	ct = m.G1
	if guarded && uint64(ct+12) >= m.MaxMem || !guarded && uint64(ct+12)|(m.MemSize.Load()-uint64(ct+12+4)) >= 1<<48 {
		panic(oob{})
	}
	cu = int64(*(*uint32)(unsafe.Add(a, uint64(ct+12))))
	if guarded && uint64(cu<<3+12018992) >= m.MaxMem || !guarded && uint64(cu<<3+12018992)|(m.MemSize.Load()-uint64(cu<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	lZ = *(*int64)(unsafe.Add(a, uint64(cu<<3+12018992)))
	a1 = lY + lZ + 256
	if guarded && uint64(a1) >= m.MaxMem || !guarded && uint64(a1)|(m.MemSize.Load()-uint64(a1+8)) >= 1<<48 {
		panic(oob{})
	}
	l3 = *(*int64)(unsafe.Add(a, uint64(a1)))
	*(*int64)(unsafe.Add(a, uint64(a1))) = l3 + 1
	if jr != jq {
		goto au
	}
	cv = m.G3
	if guarded && uint64(cv) >= m.MaxMem || !guarded && uint64(cv)|(m.MemSize.Load()-uint64(cv+4)) >= 1<<48 {
		panic(oob{})
	}
	pX = *(*int32)(unsafe.Add(a, uint64(cv)))
	if pX == 0 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
at:
	pY = *(*int32)(unsafe.Add(a, uint64(fN)))
	pZ = *(*int32)(unsafe.Add(a, uint64(fM)))
	p0 = *(*int32)(unsafe.Add(a, uint64(l0+1376)))
	if uint32(pY) < uint32(pZ+p0) {
		goto fo
	}
fp:
	if o&8 != 0 {
		goto fq
	}
	js = c6
fr:
	dT = js
	goto aq
fg:
	fK = l0 + 1472
	jh = 1
	ji = n - c7
	if ji <= jh {
		goto fs
	}
	dP = ji
ft:
	pT = *(*int32)(unsafe.Add(a, uint64(fK)))
	*(*int32)(unsafe.Add(a, uint64(fK))) = dP + pT
	if hp == 0 {
		goto av
	}
	pU = int32(*(*uint8)(unsafe.Add(a, uint64(l0+1616))))
	if pU&17 != 1 {
		goto av
	}
	fL = l0 + 1476
	pV = *(*int32)(unsafe.Add(a, uint64(fL)))
	*(*int32)(unsafe.Add(a, uint64(fL))) = pV + dP
av:
	jj = c7 - n + 1
	if uint32(jj) <= uint32(c7) {
		goto fu
	}
	dQ = 0
fv:
	*(*int32)(unsafe.Add(a, uint64(l0+1376))) = dQ
	jk = dQ
	goto fh
fs:
	dP = jh
	goto ft
fu:
	dQ = jj
	goto fv
fi:
	dR = jl
	goto fj
fk:
	dS = dR
	goto fl
fm:
	jp = jn
	goto fn
au:
	m.G2 = jr
	goto at
fo:
	fO = 0
	m.StepsLeft = b - 1
	Fn427(m, 939015, 2485, fO, fO)
	a = m.M
	b = m.StepsLeft
	goto fp
fq:
	js = c6 & -513
	goto fr
e7:
	c8 = *(*int32)(unsafe.Add(a, uint64(l0+1360)))
	if c8 == 0 {
		goto aw
	}
	ju = jt - H
	p2 = *(*int32)(unsafe.Add(a, uint64(l0+1328)))
	if uint32(ju) <= uint32(p2*c8) {
		goto aw
	}
	jv = base.I32_div_u_s(ju+c8-1, c8)
	if guarded && uint64(l0+48) >= m.MaxMem || !guarded && uint64(l0+48)|(m.MemSize.Load()-uint64(l0+48+8)) >= 1<<48 {
		panic(oob{})
	}
	cw = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if guarded && uint64(cw+1572) >= m.MaxMem || !guarded && uint64(cw+1572)|(m.MemSize.Load()-uint64(cw+1572+4)) >= 1<<48 {
		panic(oob{})
	}
	jw = *(*int32)(unsafe.Add(a, uint64(cw+1572)))
	if uint32(jv) < uint32(jw) {
		goto fw
	}
	jx = jw
fx:
	*(*int32)(unsafe.Add(a, uint64(l0+1328))) = jx
aw:
	cx = l0 + 1872
	if !guarded && uint64(cx)|(m.MemSize.Load()-uint64(cx+4)) >= 1<<48 {
		panic(oob{})
	}
	p3 = *(*int32)(unsafe.Add(a, uint64(cx)))
	*(*int32)(unsafe.Add(a, uint64(cx))) = p3 + 1
	jy = m.G2
	m.G2 = 0
	cy = m.G1
	if guarded && uint64(cy+12) >= m.MaxMem || !guarded && uint64(cy+12)|(m.MemSize.Load()-uint64(cy+12+4)) >= 1<<48 {
		panic(oob{})
	}
	cz = int64(*(*uint32)(unsafe.Add(a, uint64(cy+12))))
	if guarded && uint64(cz<<3+12018992) >= m.MaxMem || !guarded && uint64(cz<<3+12018992)|(m.MemSize.Load()-uint64(cz<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	l4 = *(*int64)(unsafe.Add(a, uint64(cz<<3+12018992)))
	if guarded && uint64(l0+48) >= m.MaxMem || !guarded && uint64(l0+48)|(m.MemSize.Load()-uint64(l0+48+8)) >= 1<<48 {
		panic(oob{})
	}
	cA = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if guarded && uint64(cA+800) >= m.MaxMem || !guarded && uint64(cA+800)|(m.MemSize.Load()-uint64(cA+800+8)) >= 1<<48 {
		panic(oob{})
	}
	l5 = *(*int64)(unsafe.Add(a, uint64(cA+800)))
	a2 = l4 + (l5 + 248)
	if guarded && uint64(a2) >= m.MaxMem || !guarded && uint64(a2)|(m.MemSize.Load()-uint64(a2+8)) >= 1<<48 {
		panic(oob{})
	}
	l6 = *(*int64)(unsafe.Add(a, uint64(a2)))
	*(*int64)(unsafe.Add(a, uint64(a2))) = l6 + 1
	if jy != 1 {
		goto ax
	}
	cB = m.G3
	if guarded && uint64(cB) >= m.MaxMem || !guarded && uint64(cB)|(m.MemSize.Load()-uint64(cB+4)) >= 1<<48 {
		panic(oob{})
	}
	p4 = *(*int32)(unsafe.Add(a, uint64(cB)))
	if p4 == 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
	goto as
fw:
	jx = jv
	goto fx
ax:
	m.G2 = jy
	goto as
e8:
	a3 = f + 40
	goto e9
b5:
	dU = o
	goto Q
b6:
	fS = fQ
	goto b7
b8:
	jz = o | 4096
	goto b9
ca:
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+200)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d)+196)) = n
	C = *(*int64)(unsafe.Add(a, uint64(d)+184))
	if guarded && uint64(C+40) >= m.MaxMem || !guarded && uint64(C+40)|(m.MemSize.Load()-uint64(C+40+8)) >= 1<<48 {
		panic(oob{})
	}
	ma = *(*int64)(unsafe.Add(a, uint64(C+40)))
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+204)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint32)(unsafe.Add(a, uint64(d)+200)) = uint32(ma)
	p6 = *(*int32)(unsafe.Add(a, uint64(l0+1360)))
	p7 = *(*int32)(unsafe.Add(a, uint64(l0+1472)))
	if guarded && uint64(C+8) >= m.MaxMem || !guarded && uint64(C+8)|(m.MemSize.Load()-uint64(C+8+4)) >= 1<<48 {
		panic(oob{})
	}
	p8 = *(*int32)(unsafe.Add(a, uint64(C+8)))
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+208)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d)+204)) = p6 * (p7 - p8)
	m.StepsLeft = b - 1
	m.T0[fT].(func(*base.Module, int64, int64))(m, l0, d+196)
	a = m.M
	b = m.StepsLeft
	goto cb
cc:
	fU = 0
	m.StepsLeft = b - 1
	Fn427(m, 939015, 3783, fU, fU)
	a = m.M
	b = m.StepsLeft
	goto cd
ce:
	fV = 0
	m.StepsLeft = b - 1
	Fn427(m, 939015, 3784, fV, fV)
	a = m.M
	b = m.StepsLeft
	goto cf
cg:
	fW = 0
	m.StepsLeft = b - 1
	Fn427(m, 939015, 3785, fW, fW)
	a = m.M
	b = m.StepsLeft
	goto ch
ci:
	*(*int32)(unsafe.Add(a, uint64(fX))) = 0
	goto cj
ck:
	*(*int32)(unsafe.Add(a, uint64(fY))) = 0
	goto cl
cm:
	jD = jC & 223
	*(*uint8)(unsafe.Add(a, uint64(cE))) = uint8(jD)
	c9 = jD
	goto cn
co:
	qk = c9&192 | 16
	*(*uint8)(unsafe.Add(a, uint64(l0+1853))) = uint8(qk)
	ql = *(*int32)(unsafe.Add(a, uint64(l0+1472)))
	*(*int32)(unsafe.Add(a, uint64(l0+1848))) = ql
	f0 = l0 + 1852
	jE = 255
	qm = int32(*(*uint8)(unsafe.Add(a, uint64(f0))))
	jF = qm + 1
	if uint32(jE) <= uint32(jF) {
		goto fy
	}
	jG = jF
fz:
	*(*uint8)(unsafe.Add(a, uint64(f0))) = uint8(jG)
	goto k
fy:
	jG = jE
	goto fz
cp:
	qp = *(*int32)(unsafe.Add(a, uint64(l0+1472)))
	qq = *(*int32)(unsafe.Add(a, uint64(d)+168))
	m.StepsLeft = b - 1
	qr = Fn14197(m, l0, l1, qp-bb, qq, d+192)
	a = m.M
	b = m.StepsLeft
	qs = *(*int32)(unsafe.Add(a, uint64(d)+192))
	x = qs
	jH = qr
	goto cq
cr:
	if x&64 != 0 {
		goto fA
	}
	jI = 1
fB:
	m.StepsLeft = b - 1
	m.T0[f1].(func(*base.Module, int64, int32))(m, l0, x<<23>>31&jI|x&2)
	a = m.M
	b = m.StepsLeft
	goto cs
fA:
	jI = 5
	goto fB
ct:
	m.StepsLeft = b - 1
	Fn14198(m, l0, l, x)
	a = m.M
	b = m.StepsLeft
	goto cu
cw:
	jM = 0
	goto cz
cx:
	jL = jJ
	goto cy
cA:
	da = 0
	if !guarded && uint64(l0+2240)|(m.MemSize.Load()-uint64(l0+2240+8)) >= 1<<48 {
		panic(oob{})
	}
	mb = *(*int64)(unsafe.Add(a, uint64(l0+2240)))
	if mb != 0 {
		bl = da
		goto o
	}
	cI = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if guarded && uint64(cI+960) >= m.MaxMem || !guarded && uint64(cI+960)|(m.MemSize.Load()-uint64(cI+960+1)) >= 1<<48 {
		panic(oob{})
	}
	qx = int32(*(*uint8)(unsafe.Add(a, uint64(cI+960))))
	if uint32((qx-5)&255) < 254 {
		bl = da
		goto o
	}
	qy = int32(*(*uint8)(unsafe.Add(a, uint64(l0+1716))))
	if qy&112 == 0 {
		bl = da
		goto o
	}
	mc = int64(*(*uint8)(unsafe.Add(a, uint64(l0+1168))))
	switch base.I32_wrap_i64(mc & 31) {
	case 0, 2:
		goto fC
	default:
		bl = da
	}
o:
	if bl != 0 {
		goto S
	}
	goto cB
fC:
	jN = *(*int32)(unsafe.Add(a, uint64(l0+1656)))
	if jN != 0 {
		goto fD
	}
	db = 100
fE:
	qC = *(*int32)(unsafe.Add(a, uint64(l0+1104)))
	jQ = qC * 10000
	if jQ != 0 {
		goto fF
	}
	jT = db
fG:
	f2 = 0
	mh = *(*int64)(unsafe.Add(a, uint64(l0+1576)))
	mi = *(*int64)(unsafe.Add(a, uint64(l0+1624)))
	f3 = mh - mi
	if f2 < f3 {
		goto fH
	}
	f4 = f2
fI:
	f5 = int64(*(*uint32)(unsafe.Add(a, uint64(l0+1112))))
	mk = *(*int64)(unsafe.Add(a, _consts[5]))
	qD = 5
	*(*uint8)(unsafe.Add(a, uint64(l0+1170))) = uint8(qD)
	f6 = base.I64_extend_i32_u(jT) + f4
	if uint64(f6) < uint64(f5) {
		goto fJ
	}
	f7 = f5
fK:
	m.StepsLeft = b - 1
	Fn12018(m, l0, l0+392, mk+f7)
	a = m.M
	b = m.StepsLeft
	bl = 1
	goto o
fD:
	qz = *(*int32)(unsafe.Add(a, uint64(l0+1660)))
	if qz == 1 {
		goto fL
	}
	jP = 2000
fM:
	m.StepsLeft = b - 1
	mf = Fn1876(m, jP+int32(uint32(jN)>>2))
	a = m.M
	b = m.StepsLeft
	db = base.I32_wrap_i64(mf)
	goto fE
fL:
	jO = *(*int32)(unsafe.Add(a, uint64(l0+1108)))
	a4 = *(*int64)(unsafe.Add(a, uint64(l0+496)))
	if a4 == 0 {
		dV = jO
		goto ay
	}
	if guarded && uint64(a4+16) >= m.MaxMem || !guarded && uint64(a4+16)|(m.MemSize.Load()-uint64(a4+16+8)) >= 1<<48 {
		panic(oob{})
	}
	md = *(*int64)(unsafe.Add(a, uint64(a4+16)))
	N = md & -4
	if guarded && uint64(N) >= m.MaxMem || !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+2)) >= 1<<48 {
		panic(oob{})
	}
	qA = int32(*(*uint8)(unsafe.Add(a, uint64(N)+1)))
	if qA&32 == 0 {
		dV = jO
		goto ay
	}
	if !guarded && uint64(N+48)|(m.MemSize.Load()-uint64(N+48+4)) >= 1<<48 {
		panic(oob{})
	}
	qB = *(*int32)(unsafe.Add(a, uint64(N+48)))
	m.StepsLeft = b - 1
	me = Fn1875(m, qB)
	a = m.M
	b = m.StepsLeft
	dV = base.I32_wrap_i64(me)
ay:
	jP = dV * 10000
	goto fM
fF:
	m.StepsLeft = b - 1
	mg = Fn1876(m, jQ)
	a = m.M
	b = m.StepsLeft
	jR = base.I32_wrap_i64(mg)
	if uint32(db) < uint32(jR) {
		goto fN
	}
	jS = jR
fO:
	jT = jS
	goto fG
fN:
	jS = db
	goto fO
fH:
	m.StepsLeft = b - 1
	mj = Fn1879(m, f3)
	a = m.M
	b = m.StepsLeft
	f4 = mj
	goto fI
fJ:
	f7 = f6
	goto fK
cC:
	jU = y & 52
	goto cD
U:
	m.G2 = jV
	goto cE
cF:
	qH = int32(*(*uint8)(unsafe.Add(a, uint64(l0+1616))))
	jW = m.G2
	m.G2 = 0
	mo = *(*int64)(unsafe.Add(a, uint64(a5+800)))
	cL = int64(*(*uint32)(unsafe.Add(a, uint64(a6+12))))
	if guarded && uint64(cL<<3+12018992) >= m.MaxMem || !guarded && uint64(cL<<3+12018992)|(m.MemSize.Load()-uint64(cL<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	mp = *(*int64)(unsafe.Add(a, uint64(cL<<3+12018992)))
	a8 = mo + mp + 944
	if guarded && uint64(a8) >= m.MaxMem || !guarded && uint64(a8)|(m.MemSize.Load()-uint64(a8+8)) >= 1<<48 {
		panic(oob{})
	}
	mq = *(*int64)(unsafe.Add(a, uint64(a8)))
	if qH&17 == 1 {
		goto fP
	}
	jX = jH
fQ:
	*(*int64)(unsafe.Add(a, uint64(a8))) = mq + base.I64_extend_i32_u(jX)
	if jW != 1 {
		goto az
	}
	cM = m.G3
	if guarded && uint64(cM) >= m.MaxMem || !guarded && uint64(cM)|(m.MemSize.Load()-uint64(cM+4)) >= 1<<48 {
		panic(oob{})
	}
	qI = *(*int32)(unsafe.Add(a, uint64(cM)))
	if qI == 0 {
		goto az
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
	goto V
fP:
	jX = z
	goto fQ
az:
	m.G2 = jW
	goto V
cG:
	mr = *(*int64)(unsafe.Add(a, uint64(l0+1632)))
	*(*int64)(unsafe.Add(a, uint64(l0+1504))) = mr
	goto cH
fR:
	qM = *(*int32)(unsafe.Add(a, uint64(l0+1472)))
	qN = *(*int32)(unsafe.Add(a, uint64(e+8)))
	dW = qM - qN
	*(*int32)(unsafe.Add(a, uint64(e+16))) = dW
	qO = *(*int32)(unsafe.Add(a, uint64(l0+1476)))
	qP = *(*int32)(unsafe.Add(a, uint64(e+12)))
	*(*int32)(unsafe.Add(a, uint64(e+20))) = (qO - qP) & 1048575
	ms = *(*int64)(unsafe.Add(a, uint64(l0+1632)))
	dh = e + 24
	dX = *(*int32)(unsafe.Add(a, uint64(dh)))
	*(*int32)(unsafe.Add(a, uint64(e+32))) = dX
	ga = ms - f9
	gb = 0
	if gb < ga {
		goto fS
	}
	gc = gb
fT:
	dY = base.I32_wrap_i64(gc)
	*(*int32)(unsafe.Add(a, uint64(e+36))) = dY
	if uint32(dX) < uint32(dY) {
		goto fU
	}
	dZ = dX
fV:
	gd = base.I64_extend_i32_u(dZ)
	*(*int64)(unsafe.Add(a, uint64(dh))) = gd
	qQ = *(*int32)(unsafe.Add(a, uint64(l0+1420)))
	if uint32(dZ) < uint32(qQ) {
		goto fW
	}
	a9 = e - -64
	if guarded && uint64(a9) >= m.MaxMem || !guarded && uint64(a9)|(m.MemSize.Load()-uint64(a9+1)) >= 1<<48 {
		panic(oob{})
	}
	qR = int32(*(*uint8)(unsafe.Add(a, uint64(a9))))
	if qR == 1 {
		goto fX
	}
fY:
	*(*int32)(unsafe.Add(a, uint64(l0+1568))) = dW
	mv = *(*int64)(unsafe.Add(a, uint64(e+24)))
	*(*uint32)(unsafe.Add(a, uint64(l0+1572))) = uint32(mv)
	ge = l0 + 1617
	qS = int32(*(*uint16)(unsafe.Add(a, uint64(ge))))
	qT = int32(*(*uint8)(unsafe.Add(a, uint64(a9))))
	qU = qS&65519 | qT<<4&16
	*(*uint16)(unsafe.Add(a, uint64(ge))) = uint16(qU)
	goto v
cI:
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	f9 = *(*int64)(unsafe.Add(a, uint64(e)))
	if f9 != 0 {
		goto fR
	}
	goto cJ
fS:
	gc = ga
	goto fT
fU:
	dZ = dY
	goto fV
fW:
	*(*int64)(unsafe.Add(a, uint64(dh))) = -1
	goto v
fX:
	mt = int64(*(*uint32)(unsafe.Add(a, uint64(l0+1572))))
	mu = int64(*(*uint32)(unsafe.Add(a, uint64(l0+1568))))
	if uint64(mt*base.I64_extend_i32_s(dW)) < uint64(mu*gd) {
		goto v
	}
	goto fY
cK:
	m.StepsLeft = b - 1
	m.T0[gf].(func(*base.Module, int64, int32, int32, int64))(m, l0, l, y, e)
	a = m.M
	b = m.StepsLeft
	goto cW
cL:
	qW = *(*int32)(unsafe.Add(a, uint64(e+48)))
	if z <= 0 {
		goto C
	}
	if !guarded && uint64(l0+1892)|(m.MemSize.Load()-uint64(l0+1892+4)) >= 1<<48 {
		panic(oob{})
	}
	jZ = *(*int32)(unsafe.Add(a, uint64(l0+1892)))
	if jZ == 0 {
		goto fZ
	}
	j0 = *(*int32)(unsafe.Add(a, uint64(l0+1660)))
	j1 = *(*int32)(unsafe.Add(a, uint64(l0+1412)))
	j2 = *(*int32)(unsafe.Add(a, uint64(l0+1376)))
	j3 = *(*int32)(unsafe.Add(a, uint64(l0+1372)))
	j4 = *(*int32)(unsafe.Add(a, uint64(l0+1400)))
	cN = l0 + 1896
	if !guarded && uint64(cN)|(m.MemSize.Load()-uint64(cN+4)) >= 1<<48 {
		panic(oob{})
	}
	qZ = *(*int32)(unsafe.Add(a, uint64(cN)))
	d0 = qZ + z
	*(*int32)(unsafe.Add(a, uint64(cN))) = d0
	d1 = j3 + (j2 + (j1 - j0)) - j4
	if d1 < 0 {
		goto f0
	}
	j6 = *(*int32)(unsafe.Add(a, uint64(l0+1368)))
	j7 = d0 - j6
	if z < j7 {
		goto f1
	}
	j8 = z
f2:
	j9 = base.B2i32(qW == 0)&int32(uint32(y&1024)>>10) + j8
	if d1 < j9 {
		goto f3
	}
	ka = j9
f4:
	kb = j6
	d2 = ka
f5:
	kc = base.B2i32(kb == 0)
	if kc < d2 {
		goto f6
	}
	kd = kc
f7:
	ke = j0 - (j2 + j3) + kd + j4
	if 0 < ke {
		goto aA
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[145]) {
		panic(oob{})
	}
	q0 = int32(*(*uint8)(unsafe.Add(a, _consts[146])))
	if q0 != 0 {
		goto aA
	}
	q1 = 1
	*(*uint8)(unsafe.Add(a, _consts[146])) = uint8(q1)
	gi = 0
	m.StepsLeft = b - 1
	Fn427(m, 939160, 1533, gi, gi)
	a = m.M
	b = m.StepsLeft
aA:
	*(*int32)(unsafe.Add(a, uint64(l0+1364))) = ke
C:
	goto X
fZ:
	if !guarded && m.MemSize.Load() < uint64(_consts[147]) {
		panic(oob{})
	}
	qX = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	if qX != 0 {
		goto C
	}
	qY = 1
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(qY)
	gg = 0
	m.StepsLeft = b - 1
	Fn427(m, 939015, 2992, gg, gg)
	a = m.M
	b = m.StepsLeft
	goto C
f0:
	gh = base.I64_extend_i32_u(jZ)
	mw = base.I64_div_u_s(gh+base.I64_extend_i32_u(j1)*base.I64_extend_i32_u(d0)-1, gh)
	j5 = *(*int32)(unsafe.Add(a, uint64(l0+1368)))
	kb = j5
	d2 = base.I32_wrap_i64(mw) - j5
	goto f5
f1:
	j8 = j7
	goto f2
f3:
	ka = d1
	goto f4
f6:
	kd = d2
	goto f7
cM:
	kf = 52
	goto cN
cO:
	ba = 1600
	goto cP
cQ:
	kh = d3
	goto cR
cS:
	mB = base.I64_div_u_s(gj, base.I64_extend_i32_u(ki))
	di = mB
	goto cT
cU:
	gl = di
	goto cV
cX:
	m.StepsLeft = b - 1
	q6 = Fn14226(m, l0)
	a = m.M
	b = m.StepsLeft
	q7 = int32(*(*uint8)(unsafe.Add(a, uint64(l0+18))))
	if q7 == 7 {
		goto p
	}
	kk = 0
	q8 = *(*int32)(unsafe.Add(a, uint64(l0+520)))
	m.StepsLeft = b - 1
	q9 = Fn14227(m, l0, q6, 1, kk, q8&131072|2080)
	a = m.M
	b = m.StepsLeft
	if q9 == kk {
		goto p
	}
	ra = *(*int32)(unsafe.Add(a, uint64(l0+1660)))
	if ra != 0 {
		goto p
	}
	rb = int32(*(*uint8)(unsafe.Add(a, uint64(l0+1170))))
	if rb != 0 {
		goto p
	}
	kl = 20
	km = *(*int32)(unsafe.Add(a, uint64(l0+1104)))
	if uint32(km) <= uint32(kl) {
		goto f8
	}
	kn = km
f9:
	mC = *(*int64)(unsafe.Add(a, uint64(l0+1576)))
	mD = *(*int64)(unsafe.Add(a, uint64(l0+1624)))
	gm = mC - mD
	if 0 < gm {
		goto ga
	}
	gn = 0
gb:
	gp = int64(*(*uint32)(unsafe.Add(a, uint64(l0+1112))))
	mF = *(*int64)(unsafe.Add(a, _consts[5]))
	rc = 3
	*(*uint8)(unsafe.Add(a, uint64(l0+1170))) = uint8(rc)
	gq = gn + base.I64_extend_i32_u(kn)
	if uint64(gq) < uint64(gp) {
		goto gc
	}
	gr = gp
gd:
	m.StepsLeft = b - 1
	Fn12018(m, l0, l0+392, mF+gr)
	a = m.M
	b = m.StepsLeft
p:
	if !guarded && uint64(l0+2148)|(m.MemSize.Load()-uint64(l0+2148+4)) >= 1<<48 {
		panic(oob{})
	}
	rd = *(*int32)(unsafe.Add(a, uint64(l0+2148)))
	re = *(*int32)(unsafe.Add(a, uint64(l0+1644)))
	if rd-re < 0 {
		k = dc
		goto a
	}
	gs = l0 + 1857
	rf = int32(*(*uint16)(unsafe.Add(a, uint64(gs))))
	rg = rf & 61439
	*(*uint16)(unsafe.Add(a, uint64(gs))) = uint16(rg)
	goto cY
f8:
	kn = kl
	goto f9
ga:
	m.StepsLeft = b - 1
	mE = Fn1879(m, gm)
	a = m.M
	b = m.StepsLeft
	gn = mE
	goto gb
gc:
	gr = gq
	goto gd
}
func Fn14285(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64) int64 {
	var cO uint32
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var hC, hD, hE, cP, dZ, hF, hG, hH, hI, d0, cQ, d1, d2, hJ, d3, hK int32
	var d4, cR, d5, d6, B, d7, d8, hL, hM, hN, hO, hP, ao, d9, ea, eb int32
	var ap, cS, bi, ec, hQ, cT, hR, hS, ed, ee, cU, hT, hU, ef, eg, hV int32
	var cV, hW, eh, ei, ej, ek, hX, hY, hZ, el, h0, h1, h2, h3, cW, em int32
	var h4, h5, h6, en, h7, P, h8, h9, ia, Q, ib, aq, cX, ic, bj, id int32
	var ie, ig, ih, eo, ep, ii, eq, ij, ik, er, es, il, cY, cZ, et, im int32
	var in, eu, ev, io, ew, ex, ip, ey, ez, bk, eA, c0, eB, iq, ir, is int32
	var it, iu, iv, iw, eC, c1, ix, eD, iy, iz, iA, iB, iC, eE, iD, iE int32
	var c2, iF, eF, iG, iH, iI, iJ, eG, iK, iL, iM, iN, eH, ar, iO, iP int32
	var iQ, iR, iS, iT, iU, c3, iV, eI, eJ, eK, iW, iX, iY, iZ, i0, c4 int32
	var eL, eM, i1, c5, eN, i2, i3, eO, eP, bl, i4, C, i5, eQ, eR, i6 int32
	var eS, eT, c6, i7, c7, eU, eV, eW, i8, eX, i9, c8, eY, eZ, e0, e1 int32
	var bm, e2, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, e3, jm int32
	var c9, e4, jn, jo, da, jp, e5, jq, e6, jr, js, jt, ju, jv, jw, jx int32
	var jy, jz, jA, jB, jC, e7, e8, jD, jE, jF, e9, jG, jH, jI, fa, fb int32
	var fc, jJ, jK, jL, jM, jN, fd, jO, fe, jP, db, jQ, jR, jS, jT, dc int32
	var dd, ff, fg, jU, de, jV, jW, jX, jY, jZ, df, j0, j1, dg, fh, j2 int32
	var j3, j4, fi, bn, fj, fk, fl, dh, j5, fm, j6, j7, j8, j9, ka, kb int32
	var kc, kd, fn, ke, kf, kg, bo, kh, fo, bp, ki, fp, fq, bq, di, fr int32
	var fs, ft, fu, fv, fw, dj, fx, br, kj, kk, kl, fy, fz, fA, fB, fC int32
	var fD, fE, fF, fG, km, dk, dl, fH, dm, fI, fJ, fK, fL, fM, dn, kn int32
	var fN, do, dp, fO, ko, kp, fP, fQ, D, dq, fR, dr, ds, dt, du, fS int32
	var fT, kq, kr, ks, kt, fU, ku, kv, kw, fV, fW, kx, ky, kz, kA, kB int32
	var kC, dv, kD, kE, kF, kG, kH, kI, kJ, kK, fX, kL, dw, kM, kN, fY int32
	var kO, kP, kQ, kR, kS, kT, kU, kV, kW, dx, fZ, f0, kX, kY, kZ, k0 int32
	var k1, k2, k3, f1, k4, k5, f2, k6, k7, k8, k9, la, lb, lc, ld, le int32
	var lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, bs, dy, f3 int32
	var ls, f4, lt, f5, lu, f6, lv, lw, lx, ly, f7, f8, f9, lz, ga, lA int32
	var gb, lB, dz, lC, lD, lE, lF, dA, dB, gc, gd, lG, dC, lH, lI, ge int32
	var gf, gg, gh, gi, gj, lJ, gk, lK, lL, lM int32
	var lN, E, bt, as, w, dD, R, lO, gl, lP, bu, dE, e, bv, at, lQ int64
	var lR, gm, gn, x, lS, au, bw, bx, by, lT, lU, av, bz, dF, bA, F int64
	var dG, dH, dI, y, dJ, gp, aw, gq, lV, G, p, bB, bC, gr, gs, gt int64
	var gu, bD, bE, bF, z, gv, lW, S, bG, bH, T, bI, dK, gw, ax, lX int64
	var bJ, lY, lZ, ay, l7, bK, l8, l9, az, bL, bM, b, dL, H, bN, bO int64
	var gx, aA, ma, gy, mb, aB, mc, md, me, aC, bP, bQ, aD, dM, mf, mg int64
	var gz, gA, mh, mi, mj, bR, mk, U, aE, gB, aF, bS, bT, gC, gD, ml int64
	var gE, gF, gG, mm, mn, gH, mo, mp, mq, gI, gJ, V, bU, bV, gK, bW int64
	var gL, gM, dN, gN, bX, bY, bZ, dO, gO, aG, gP, b0, gQ, gR, dP, gS int64
	var gT, b1, mr, b2, b3, ms, aH, mt, aI, mu, dQ, W, X, mv, aJ, b4 int64
	var b5, gU, b6, b7, b8, b9, ca, mw, Y, s, aK, mx, gV, gW, my, mz int64
	var dR, gX, aL, I, gY, mA, t, f, cb, aM, gZ, cc, mB, mC, g0, mD int64
	var Z, aa, ab, g1, aN, mE, mF, aO, aP, mG, mH, mI, cd, ce, mJ, aQ int64
	var mK, aR, j, A, aS, g2, cf, cg, ac, g3, dS, g4, ch, mL, g5, mM int64
	var ci, aT, J, dT, cj, g6, g7, ck, aU, g8, cl, g9, ha, cm, mN, cn int64
	var mO, aV, mP, aW, co, cp, mQ, aX, u, l, mR, ad, mS, h, i, K int64
	var ae, mT, mU, L, hb, hc, q, mV, hd, he, mW, o, hf, af, dU, mX int64
	var mY, hg, d, N, hh, hi, n, mZ, hj, hk, m0, g, O, cq, hl, dV int64
	var ag, dW, aY, ah, k, m1, v, m2, cr, m3, m4, hm, cs, hn, aZ, m5 int64
	var ct, ho, cu, dX, dY, ai, aj, m6, m7, hp, a0, a1, ak, hq, r, hr int64
	var hs, m8, m9, cv, cw, cx, cy, na, nb, nc, a2, cz, cA, cB, nd, a3 int64
	var cC, a4, ne, a5, nf, ht, hu, hv, ng, hw, cD, nh, cE, cF, ni, a6 int64
	var nj, cG, a7, hx, cH, nk, nl, hy, nm, al, am, an, hz, a8, nn, no int64
	var a9, ba, np, nq, nr, bb, bc, hA, bd, ns, cI, cJ, nt, be, cK, hB int64
	var bf, nu, cL, nv, cM, cN, nw, bg, nx, bh int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hS, hT, hY, jG, jR, jS, jT, kq, ks, kx, kz, lf, lh, lo, lq, lx
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lD, lE, lF, lH, lM, l7, mf, mT, mU, mX, mY, m6, m7, m8, m9
	hC = 0
	lN = m.G0
	E = lN - 16
	m.G0 = E
	if guarded && uint64(E) >= m.MaxMem || !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(E)+15)) = uint8(hC)
	if guarded && uint64(l0+560) >= m.MaxMem || !guarded && uint64(l0+560)|(m.MemSize.Load()-uint64(l0+560+4)) >= 1<<48 {
		panic(oob{})
	}
	hD = *(*int32)(unsafe.Add(a, uint64(l0+560)))
	if !guarded && uint64(l0+564)|(m.MemSize.Load()-uint64(l0+564+4)) >= 1<<48 {
		panic(oob{})
	}
	hE = *(*int32)(unsafe.Add(a, uint64(l0+564)))
	if uint32(hD) <= uint32(hE) {
		goto ae
	}
	f9 = m.G2
	m.G2 = 0
	if guarded && uint64(l0+48) >= m.MaxMem || !guarded && uint64(l0+48)|(m.MemSize.Load()-uint64(l0+48+8)) >= 1<<48 {
		panic(oob{})
	}
	cD = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if guarded && uint64(cD+800) >= m.MaxMem || !guarded && uint64(cD+800)|(m.MemSize.Load()-uint64(cD+800+8)) >= 1<<48 {
		panic(oob{})
	}
	nh = *(*int64)(unsafe.Add(a, uint64(cD+800)))
	cE = m.G1
	if guarded && uint64(cE+12) >= m.MaxMem || !guarded && uint64(cE+12)|(m.MemSize.Load()-uint64(cE+12+4)) >= 1<<48 {
		panic(oob{})
	}
	cF = int64(*(*uint32)(unsafe.Add(a, uint64(cE+12))))
	if guarded && uint64(cF<<3+12018992) >= m.MaxMem || !guarded && uint64(cF<<3+12018992)|(m.MemSize.Load()-uint64(cF<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	ni = *(*int64)(unsafe.Add(a, uint64(cF<<3+12018992)))
	a6 = nh + ni + 184
	if guarded && uint64(a6) >= m.MaxMem || !guarded && uint64(a6)|(m.MemSize.Load()-uint64(a6+8)) >= 1<<48 {
		panic(oob{})
	}
	nj = *(*int64)(unsafe.Add(a, uint64(a6)))
	*(*int64)(unsafe.Add(a, uint64(a6))) = nj + 1
	if f9 != 1 {
		goto x
	}
	cG = m.G3
	if guarded && uint64(cG) >= m.MaxMem || !guarded && uint64(cG)|(m.MemSize.Load()-uint64(cG+4)) >= 1<<48 {
		panic(oob{})
	}
	lz = *(*int32)(unsafe.Add(a, uint64(cG)))
	if lz == 0 {
		goto x
	}
	m.StepsLeft = c - 1
	Fn166(m)
	a = m.M
	c = m.StepsLeft
y:
	if l3 == 0 {
		goto e
	}
	a7 = l3 - -64
	ga = 1
	if guarded && uint64(a7) >= m.MaxMem || !guarded && uint64(a7)|(m.MemSize.Load()-uint64(a7+4)) >= 1<<48 {
		panic(oob{})
	}
	lA = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(a7))), base.Ui32(ga)))
	gb = lA - ga
	if 0 <= gb {
		goto e
	}
	m.StepsLeft = c - 1
	lB = Fn8765(m, a7, gb)
	a = m.M
	c = m.StepsLeft
	if lB == 0 {
		goto e
	}
	if guarded && uint64(l3+56) >= m.MaxMem || !guarded && uint64(l3+56)|(m.MemSize.Load()-uint64(l3+56+2)) >= 1<<48 {
		panic(oob{})
	}
	dz = int32(*(*uint16)(unsafe.Add(a, uint64(l3+56))))
	if dz&128 == 0 {
		dC = dz
		goto z
	}
	if !guarded && uint64(l3+136)|(m.MemSize.Load()-uint64(l3+136+4)) >= 1<<48 {
		panic(oob{})
	}
	lC = *(*int32)(unsafe.Add(a, uint64(l3+136)))
	if lC != 0 {
		dC = dz
		goto z
	}
	hx = 0
	cH = l3 + 216
	if !guarded && uint64(cH)|(m.MemSize.Load()-uint64(cH+8)) >= 1<<48 {
		panic(oob{})
	}
	nk = *(*int64)(unsafe.Add(a, uint64(cH)))
	if nk == hx {
		goto A
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[129]) {
		panic(oob{})
	}
	nl = *(*int64)(unsafe.Add(a, _consts[5]))
	if !guarded && uint64(l3+224)|(m.MemSize.Load()-uint64(l3+224+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3+224))) = nl
	hy = hx
af:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	nm = int64(*(*uint16)(unsafe.Add(a, _consts[130])))
	al = nm & (int64(-1) << (uint(hy) % 64))
	if al == 0 {
		goto A
	}
	lD = base.B2i32(al&255 == 0)
	if al&255 == 0 {
		goto ag
	}
	am = al
ah:
	lE = base.B2i32(am&15 == 0)
	if am&15 == 0 {
		goto ai
	}
	an = am
aj:
	lF = base.B2i32(an&3 == 0)
	if an&3 == 0 {
		goto ak
	}
	hz = an
al:
	if al&255 == 0 {
		goto am
	}
	dA = 0
an:
	if am&15 == 0 {
		goto ao
	}
	dB = dA
ap:
	if an&3 == 0 {
		goto aq
	}
	gc = dB
ar:
	gd = base.I32_wrap_i64(hz)&1 | gc ^ 1
	a8 = base.I64_extend_i32_u(gd)
	if guarded && uint64(a8<<3+12018992) >= m.MaxMem || !guarded && uint64(a8<<3+12018992)|(m.MemSize.Load()-uint64(a8<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	nn = *(*int64)(unsafe.Add(a, uint64(a8<<3+12018992)))
	no = *(*int64)(unsafe.Add(a, uint64(cH)))
	a9 = nn + no
	if guarded && uint64(a9+16) >= m.MaxMem || !guarded && uint64(a9+16)|(m.MemSize.Load()-uint64(a9+16+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(a9+16))) = 0
	ba = a9 + 8
	if guarded && uint64(ba) >= m.MaxMem || !guarded && uint64(ba)|(m.MemSize.Load()-uint64(ba+8)) >= 1<<48 {
		panic(oob{})
	}
	np = *(*int64)(unsafe.Add(a, uint64(ba)))
	*(*int64)(unsafe.Add(a, uint64(ba))) = 0
	m.StepsLeft = c - 1
	Fn12418(m, np)
	a = m.M
	c = m.StepsLeft
	if uint32(gd) < 15 {
		hy = a8 + 1
		goto af
	}
A:
	lG = int32(*(*uint16)(unsafe.Add(a, uint64(l3+56))))
	dC = lG
z:
	if dC&8 == 0 {
		goto as
	}
at:
	m.StepsLeft = c - 1
	Fn1759(m, l3+80, 6198)
	a = m.M
	c = m.StepsLeft
e:
	if !guarded && uint64(l0+680)|(m.MemSize.Load()-uint64(l0+680+8)) >= 1<<48 {
		panic(oob{})
	}
	hB = *(*int64)(unsafe.Add(a, uint64(l0+680)))
	if hB == 0 {
		goto au
	}
	bf = hB
av:
	nu = 0
	if guarded && uint64(bf) >= m.MaxMem || !guarded && uint64(bf)|(m.MemSize.Load()-uint64(bf+4)) >= 1<<48 {
		panic(oob{})
	}
	lM = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(bf))), base.Ui32(int32(1))))
	if guarded && uint64(l0+48) >= m.MaxMem || !guarded && uint64(l0+48)|(m.MemSize.Load()-uint64(l0+48+8)) >= 1<<48 {
		panic(oob{})
	}
	cL = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if guarded && uint64(cL+800) >= m.MaxMem || !guarded && uint64(cL+800)|(m.MemSize.Load()-uint64(cL+800+8)) >= 1<<48 {
		panic(oob{})
	}
	nv = *(*int64)(unsafe.Add(a, uint64(cL+800)))
	cM = m.G1
	if guarded && uint64(cM+12) >= m.MaxMem || !guarded && uint64(cM+12)|(m.MemSize.Load()-uint64(cM+12+4)) >= 1<<48 {
		panic(oob{})
	}
	cN = int64(*(*uint32)(unsafe.Add(a, uint64(cM+12))))
	if guarded && uint64(cN<<3+12018992) >= m.MaxMem || !guarded && uint64(cN<<3+12018992)|(m.MemSize.Load()-uint64(cN<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	nw = *(*int64)(unsafe.Add(a, uint64(cN<<3+12018992)))
	bg = nv + nw + 192
	if guarded && uint64(bg) >= m.MaxMem || !guarded && uint64(bg)|(m.MemSize.Load()-uint64(bg+8)) >= 1<<48 {
		panic(oob{})
	}
	nx = *(*int64)(unsafe.Add(a, uint64(bg)))
	*(*int64)(unsafe.Add(a, uint64(bg))) = nx + 1
	bh = nu
f:
	m.G0 = E + 16
	m.StepsLeft = c
	return bh
B:
	nr = 0
	*(*int64)(unsafe.Add(a, uint64(b+736))) = nr
	bb = b + 276
	if guarded && uint64(bb) >= m.MaxMem || !guarded && uint64(bb)|(m.MemSize.Load()-uint64(bb+2)) >= 1<<48 {
		panic(oob{})
	}
	lH = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(bb)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[9]) {
		panic(oob{})
	}
	lI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[10]))))
	if lI != 0 {
		goto aw
	}
ax:
	bc = b + 96
	ge = 1
	if guarded && uint64(bc) >= m.MaxMem || !guarded && uint64(bc)|(m.MemSize.Load()-uint64(bc+4)) >= 1<<48 {
		panic(oob{})
	}
	gf = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(bc))), base.Ui32(ge)))
	if gf != ge {
		goto ay
	}
	hA = b + 332
	gg = 1
	gh = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(hA))), base.Ui32(gg)))
	if gh != gg {
		goto az
	}
	m.StepsLeft = c - 1
	Fn11972(m, b)
	a = m.M
	c = m.StepsLeft
g:
	gi = 0
	if !guarded && uint64(b+2208)|(m.MemSize.Load()-uint64(b+2208+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b+2208))) = uint8(gi)
	bd = b - -64
	if guarded && uint64(bd) >= m.MaxMem || !guarded && uint64(bd)|(m.MemSize.Load()-uint64(bd+8)) >= 1<<48 {
		panic(oob{})
	}
	ns = *(*int64)(unsafe.Add(a, uint64(bd)))
	*(*int64)(unsafe.Add(a, uint64(bd))) = ns | 1
	gj = m.G2
	m.G2 = gi
	cI = m.G1
	if guarded && uint64(cI+12) >= m.MaxMem || !guarded && uint64(cI+12)|(m.MemSize.Load()-uint64(cI+12+4)) >= 1<<48 {
		panic(oob{})
	}
	cJ = int64(*(*uint32)(unsafe.Add(a, uint64(cI+12))))
	if guarded && uint64(cJ<<3+12018992) >= m.MaxMem || !guarded && uint64(cJ<<3+12018992)|(m.MemSize.Load()-uint64(cJ<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	nt = *(*int64)(unsafe.Add(a, uint64(cJ<<3+12018992)))
	be = nt + 115480
	if guarded && uint64(be) >= m.MaxMem || !guarded && uint64(be)|(m.MemSize.Load()-uint64(be+4)) >= 1<<48 {
		panic(oob{})
	}
	lJ = *(*int32)(unsafe.Add(a, uint64(be)))
	gk = 1
	*(*int32)(unsafe.Add(a, uint64(be))) = lJ + gk
	if gj != gk {
		goto C
	}
	cK = m.G3
	if guarded && uint64(cK) >= m.MaxMem || !guarded && uint64(cK)|(m.MemSize.Load()-uint64(cK+4)) >= 1<<48 {
		panic(oob{})
	}
	lK = *(*int32)(unsafe.Add(a, uint64(cK)))
	if lK == 0 {
		goto C
	}
	m.StepsLeft = c - 1
	Fn166(m)
	a = m.M
	c = m.StepsLeft
aA:
	lL = 0
	if guarded && uint64(b+14) >= m.MaxMem || !guarded && uint64(b+14)|(m.MemSize.Load()-uint64(b+14+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(b+14))) = uint16(lL)
	m.StepsLeft = c - 1
	Fn14151(m, b)
	a = m.M
	c = m.StepsLeft
	goto e
ae:
	bt = 0
	as = l0 + 40
	if guarded && uint64(as) >= m.MaxMem || !guarded && uint64(as)|(m.MemSize.Load()-uint64(as+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, uint64(as)))
	cP = 2080
	if guarded && uint64(l0+16) >= m.MaxMem || !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+2)) >= 1<<48 {
		panic(oob{})
	}
	dZ = int32(*(*uint16)(unsafe.Add(a, uint64(l0+16))))
	if guarded && uint64(w+320) >= m.MaxMem || !guarded && uint64(w+320)|(m.MemSize.Load()-uint64(w+320+8)) >= 1<<48 {
		panic(oob{})
	}
	dD = *(*int64)(unsafe.Add(a, uint64(w+320)))
	if dD != bt {
		goto aB
	}
	if !guarded && uint64(w+328)|(m.MemSize.Load()-uint64(w+328+4)) >= 1<<48 {
		panic(oob{})
	}
	lP = int64(*(*uint32)(unsafe.Add(a, uint64(w+328))))
	m.StepsLeft = c - 1
	bu = Fn3506(m, lP, cP)
	a = m.M
	c = m.StepsLeft
	if bu == 0 {
		dE = bt
		goto D
	}
	m.StepsLeft = c - 1
	hH = Fn8033(m, bu, dZ, cP)
	a = m.M
	c = m.StepsLeft
	if hH == 0 {
		goto aC
	}
	m.StepsLeft = c - 1
	Fn3483(m, bu)
	a = m.M
	c = m.StepsLeft
	dE = bt
D:
	e = dE
h:
	if e == 0 {
		b = bt
		goto E
	}
	bv = *(*int64)(unsafe.Add(a, uint64(as)))
	at = e + 624
	if guarded && uint64(at) >= m.MaxMem || !guarded && uint64(at)|(m.MemSize.Load()-uint64(at+8)) >= 1<<48 {
		panic(oob{})
	}
	lQ = *(*int64)(unsafe.Add(a, uint64(at)))
	base.MemoryCopy64(m, e, l0, int64(72))
	if guarded && uint64(bv+328) >= m.MaxMem || !guarded && uint64(bv+328)|(m.MemSize.Load()-uint64(bv+328+4)) >= 1<<48 {
		panic(oob{})
	}
	lR = int64(*(*uint32)(unsafe.Add(a, uint64(bv+328))))
	gm = lR - 100
	if gm != 0 {
		goto aD
	}
aE:
	*(*int64)(unsafe.Add(a, uint64(at))) = lQ
	m.StepsLeft = c - 1
	Fn8035(m, l0, e)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(e+544) >= m.MaxMem || !guarded && uint64(e+544)|(m.MemSize.Load()-uint64(e+544+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e+544))) = w
	if guarded && uint64(e+48) >= m.MaxMem || !guarded && uint64(e+48)|(m.MemSize.Load()-uint64(e+48+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, uint64(e+48)))
	if guarded && uint64(e+19) >= m.MaxMem || !guarded && uint64(e+19)|(m.MemSize.Load()-uint64(e+19+1)) >= 1<<48 {
		panic(oob{})
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint64(e+19))))
	if hI&64 != 0 {
		goto aF
	}
	d4 = 1
	if guarded && uint64(x) >= m.MaxMem || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+4)) >= 1<<48 {
		panic(oob{})
	}
	cR = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(x))), base.Ui32(d4)))
	if cR == 0 {
		goto aG
	}
	if 0 <= cR+1|cR {
		goto i
	}
	d5 = d4
aH:
	m.StepsLeft = c - 1
	Fn8760(m, x, d5)
	a = m.M
	c = m.StepsLeft
i:
	*(*int64)(unsafe.Add(a, uint64(e+80))) = 0
	d6 = 0
	*(*int32)(unsafe.Add(a, uint64(e+272))) = d6
	*(*int32)(unsafe.Add(a, uint64(e+280))) = d6
	dF = e + 288
	*(*int64)(unsafe.Add(a, uint64(dF))) = dF
	*(*int64)(unsafe.Add(a, uint64(e+296))) = dF
	bA = e + 276
	B = 0
	*(*int32)(unsafe.Add(a, uint64(bA))) = B
	m.StepsLeft = c - 1
	Fn1532(m, bA)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint64(e+160))) = B
	*(*int32)(unsafe.Add(a, uint64(e+332))) = 1
	F = 0
	*(*int64)(unsafe.Add(a, uint64(e+168))) = F
	*(*int64)(unsafe.Add(a, uint64(e+176))) = F
	*(*int32)(unsafe.Add(a, uint64(e+164))) = B
	*(*int64)(unsafe.Add(a, uint64(e+152))) = F
	dG = e + 136
	*(*int64)(unsafe.Add(a, uint64(e+144))) = dG
	*(*int64)(unsafe.Add(a, uint64(e+368))) = F
	dH = e + 352
	*(*int64)(unsafe.Add(a, uint64(e+360))) = dH
	*(*int64)(unsafe.Add(a, uint64(e+552))) = F
	*(*int64)(unsafe.Add(a, uint64(e+128))) = F
	dI = e + 112
	*(*int64)(unsafe.Add(a, uint64(e+120))) = dI
	*(*int64)(unsafe.Add(a, uint64(e+496))) = F
	*(*int32)(unsafe.Add(a, uint64(e+456))) = B
	*(*int32)(unsafe.Add(a, uint64(e+320))) = B
	*(*int64)(unsafe.Add(a, uint64(dG))) = dG
	*(*int64)(unsafe.Add(a, uint64(dH))) = dH
	*(*int64)(unsafe.Add(a, uint64(dI))) = dI
	*(*int32)(unsafe.Add(a, uint64(e+328))) = B
	*(*int32)(unsafe.Add(a, uint64(e+308))) = B
	*(*int32)(unsafe.Add(a, uint64(e+304))) = B
	if !guarded && uint64(e+680)|(m.MemSize.Load()-uint64(e+680+8)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(a, uint64(e+680)))
	if y != F {
		goto aI
	}
aJ:
	dJ = 0
	*(*int64)(unsafe.Add(a, uint64(e+344))) = dJ
	d8 = 0
	*(*int32)(unsafe.Add(a, uint64(e+104))) = d8
	gp = 211
	hL = int32(*(*uint8)(unsafe.Add(a, uint64(l0+gp))))
	*(*int32)(unsafe.Add(a, uint64(e+440))) = d8
	aw = e - -64
	if guarded && uint64(aw) >= m.MaxMem || !guarded && uint64(aw)|(m.MemSize.Load()-uint64(aw+8)) >= 1<<48 {
		panic(oob{})
	}
	gq = *(*int64)(unsafe.Add(a, uint64(aw)))
	*(*int64)(unsafe.Add(a, uint64(aw))) = gq & -3
	*(*int64)(unsafe.Add(a, uint64(e+264))) = dJ
	hM = hL & 247
	*(*uint8)(unsafe.Add(a, uint64(e+gp))) = uint8(hM)
	*(*int64)(unsafe.Add(a, uint64(e+672))) = dJ
	hN = int32(*(*uint16)(unsafe.Add(a, uint64(l0+16))))
	if uint32(hN) < 2 {
		goto F
	}
	if gq&32896 == 0 {
		goto F
	}
	lV = m.G0
	G = lV - 16
	m.G0 = G
	if !guarded && m.MemSize.Load() < uint64(_consts[149]) {
		panic(oob{})
	}
	hO = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	if hO == 0 {
		goto aK
	}
aL:
	if !guarded && m.MemSize.Load() < uint64(_consts[151]) {
		panic(oob{})
	}
	hP = *(*int32)(unsafe.Add(a, _consts[152]))
	ao = hP
aM:
	cO++
	if cO&16383 == 0 {
		base.SpinRelax()
	}
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ao < 0 {
		goto G
	}
	d9 = ao + 1
	if d9 < 0 {
		goto G
	}
	ea = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[152])), base.Ui32(ao), base.Ui32(d9)))
	if ea != ao {
		ao = ea
		goto aM
	}
G:
	m.G0 = G + 16
F:
	p = *(*int64)(unsafe.Add(a, uint64(l0+216)))
	if p != 0 {
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint64(e+216))) = 0
aO:
	gu = e + 616
	hV = int32(*(*uint8)(unsafe.Add(a, uint64(gu))))
	if hV&1 != 0 {
		goto aP
	}
aQ:
	cV = 0
	*(*int32)(unsafe.Add(a, uint64(e+480))) = cV
	*(*int32)(unsafe.Add(a, uint64(e+324))) = cV
	*(*int32)(unsafe.Add(a, uint64(e+252))) = cV
	bD = m.G1
	if guarded && uint64(bD+12) >= m.MaxMem || !guarded && uint64(bD+12)|(m.MemSize.Load()-uint64(bD+12+4)) >= 1<<48 {
		panic(oob{})
	}
	hW = *(*int32)(unsafe.Add(a, uint64(bD+12)))
	*(*int32)(unsafe.Add(a, uint64(e+92))) = hW
	*(*int32)(unsafe.Add(a, uint64(e+96))) = 2
	bE = 0
	*(*int64)(unsafe.Add(a, uint64(e+256))) = bE
	*(*int64)(unsafe.Add(a, uint64(e+568))) = bE
	eh = 65535
	*(*uint16)(unsafe.Add(a, uint64(e+88))) = uint16(eh)
	*(*uint16)(unsafe.Add(a, uint64(e+90))) = uint16(eh)
	*(*int64)(unsafe.Add(a, uint64(e+224))) = bE
	bF = *(*int64)(unsafe.Add(a, uint64(e+40)))
	if guarded && uint64(bF+264) >= m.MaxMem || !guarded && uint64(bF+264)|(m.MemSize.Load()-uint64(bF+264+8)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int64)(unsafe.Add(a, uint64(bF+264)))
	if z != bE {
		goto aR
	}
aS:
	b = e
E:
	if b != 0 {
		goto aT
	}
aU:
	if b != 0 {
		goto aV
	}
aW:
	if b == 0 {
		goto y
	}
	jl = 1
	if guarded && uint64(b+512) >= m.MaxMem || !guarded && uint64(b+512)|(m.MemSize.Load()-uint64(b+512+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(b+512))) = uint16(jl)
	aI = l1 + 88
	if guarded && uint64(aI) >= m.MaxMem || !guarded && uint64(aI)|(m.MemSize.Load()-uint64(aI+8)) >= 1<<48 {
		panic(oob{})
	}
	mu = *(*int64)(unsafe.Add(a, uint64(aI)))
	dQ = mu & -2
	if dQ == 0 {
		goto H
	}
	W = dQ - -64
	e3 = 1
	if guarded && uint64(W) >= m.MaxMem || !guarded && uint64(W)|(m.MemSize.Load()-uint64(W+4)) >= 1<<48 {
		panic(oob{})
	}
	jm = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(W))), base.Ui32(e3)))
	if jm+e3 < 0 {
		goto aX
	}
aY:
	if guarded && uint64(b+184) >= m.MaxMem || !guarded && uint64(b+184)|(m.MemSize.Load()-uint64(b+184+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+184))) = dQ
	if !guarded && uint64(l1+140)|(m.MemSize.Load()-uint64(l1+140+4)) >= 1<<48 {
		panic(oob{})
	}
	jp = *(*int32)(unsafe.Add(a, uint64(l1+140)))
	*(*int32)(unsafe.Add(a, uint64(b+192))) = jp
H:
	if guarded && uint64(l2+208) >= m.MaxMem || !guarded && uint64(l2+208)|(m.MemSize.Load()-uint64(l2+208+8)) >= 1<<48 {
		panic(oob{})
	}
	X = *(*int64)(unsafe.Add(a, uint64(l2+208)))
	if !guarded && uint64(b+736)|(m.MemSize.Load()-uint64(b+736+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+736))) = X
	mv = *(*int64)(unsafe.Add(a, uint64(aI)))
	aJ = mv & -2
	if aJ != 0 {
		goto aZ
	}
a0:
	if !guarded && uint64(l1+140)|(m.MemSize.Load()-uint64(l1+140+4)) >= 1<<48 {
		panic(oob{})
	}
	jq = *(*int32)(unsafe.Add(a, uint64(l1+140)))
	e6 = jq
a1:
	if !guarded && uint64(b+760)|(m.MemSize.Load()-uint64(b+760+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+760))) = e6
	b4 = l1 + 192
	if !guarded && uint64(b4)|(m.MemSize.Load()-uint64(b4+8)) >= 1<<48 {
		panic(oob{})
	}
	b5 = *(*int64)(unsafe.Add(a, uint64(b4)))
	gU = l1 + 172
	b6 = int64(*(*uint16)(unsafe.Add(a, uint64(gU))))
	if guarded && uint64(b5+b6+8) >= m.MaxMem || !guarded && uint64(b5+b6+8)|(m.MemSize.Load()-uint64(b5+b6+8+1)) >= 1<<48 {
		panic(oob{})
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint64(b5+b6+8))))
	*(*uint8)(unsafe.Add(a, uint64(b+750))) = uint8(jr)
	b7 = *(*int64)(unsafe.Add(a, uint64(b4)))
	b8 = int64(*(*uint16)(unsafe.Add(a, uint64(gU))))
	if guarded && uint64(b7+b8+1) >= m.MaxMem || !guarded && uint64(b7+b8+1)|(m.MemSize.Load()-uint64(b7+b8+1+1)) >= 1<<48 {
		panic(oob{})
	}
	js = int32(*(*uint8)(unsafe.Add(a, uint64(b7+b8+1))))
	b9 = b + 1174
	jt = 0
	if !guarded && uint64(b9)|(m.MemSize.Load()-uint64(b9+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(b9))) = uint16(jt)
	*(*uint8)(unsafe.Add(a, uint64(b+752))) = uint8(js)
	if X != 0 {
		goto a2
	}
a3:
	m.StepsLeft = c - 1
	jv = Fn9374(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint64(b+744))) = jv
	ca = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if guarded && uint64(ca+1593) >= m.MaxMem || !guarded && uint64(ca+1593)|(m.MemSize.Load()-uint64(ca+1593+1)) >= 1<<48 {
		panic(oob{})
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint64(ca+1593))))
	if jw != 0 {
		goto a4
	}
a5:
	if l3 == 0 {
		goto a6
	}
	j = l3
a7:
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int64)(unsafe.Add(a, uint64(j)))
	if guarded && uint64(A+168) >= m.MaxMem || !guarded && uint64(A+168)|(m.MemSize.Load()-uint64(A+168+8)) >= 1<<48 {
		panic(oob{})
	}
	aS = *(*int64)(unsafe.Add(a, uint64(A+168)))
	if guarded && uint64(b+504) >= m.MaxMem || !guarded && uint64(b+504)|(m.MemSize.Load()-uint64(b+504+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+504))) = aS
	if guarded && uint64(b+16) >= m.MaxMem || !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+2)) >= 1<<48 {
		panic(oob{})
	}
	jV = int32(*(*uint16)(unsafe.Add(a, uint64(b+16))))
	if jV&65527 != 2 {
		ac = aS
		goto j
	}
	jW = int32(*(*uint16)(unsafe.Add(a, uint64(b+494))))
	if jW != 1 {
		ac = aS
		goto j
	}
	jX = int32(*(*uint16)(unsafe.Add(a, uint64(b+492))))
	if jX != 6 {
		ac = aS
		goto j
	}
	g2 = aS | 2048
	*(*int64)(unsafe.Add(a, uint64(b+504))) = g2
	cf = b + 1180
	if !guarded && uint64(cf)|(m.MemSize.Load()-uint64(cf+4)) >= 1<<48 {
		panic(oob{})
	}
	jY = *(*int32)(unsafe.Add(a, uint64(cf)))
	if !guarded && uint64(j+16)|(m.MemSize.Load()-uint64(j+16+8)) >= 1<<48 {
		panic(oob{})
	}
	cg = *(*int64)(unsafe.Add(a, uint64(j+16)))
	if guarded && uint64(cg&-4+56) >= m.MaxMem || !guarded && uint64(cg&-4+56)|(m.MemSize.Load()-uint64(cg&-4+56+4)) >= 1<<48 {
		panic(oob{})
	}
	jZ = *(*int32)(unsafe.Add(a, uint64(cg&-4+56)))
	*(*int32)(unsafe.Add(a, uint64(cf))) = jY&-268435457 | jZ<<28&268435456
	ac = g2
j:
	if ac&2048 != 0 {
		goto a8
	}
	dS = ac
a9:
	df = 1
	j0 = int32(*(*uint8)(unsafe.Add(a, uint64(b+534))))
	if j0&df != 0 {
		goto ba
	}
	ch = dS
bb:
	mL = int64(*(*uint16)(unsafe.Add(a, uint64(b+512))))
	g5 = mL << 16
	if g5&ch != g5 {
		dh = df
		goto I
	}
	if !guarded && uint64(j+60)|(m.MemSize.Load()-uint64(j+60+2)) >= 1<<48 {
		panic(oob{})
	}
	j1 = int32(*(*uint16)(unsafe.Add(a, uint64(j+60))))
	if j1 != 0 {
		goto bc
	}
	*(*int64)(unsafe.Add(a, uint64(b+504))) = ch | 9
	if guarded && uint64(A+48) >= m.MaxMem || !guarded && uint64(A+48)|(m.MemSize.Load()-uint64(A+48+4)) >= 1<<48 {
		panic(oob{})
	}
	dg = *(*int32)(unsafe.Add(a, uint64(A+48)))
	if uint32(dg) < 65537 {
		goto bd
	}
	fh = 65536
	j2 = int32(*(*uint16)(unsafe.Add(a, uint64(b+16))))
	if j2&65527 != 2 {
		bn = fh
		goto k
	}
	j3 = int32(*(*uint16)(unsafe.Add(a, uint64(b+494))))
	if j3 != 1 {
		bn = fh
		goto k
	}
	j4 = int32(*(*uint16)(unsafe.Add(a, uint64(b+492))))
	if j4 != 6 {
		goto be
	}
	fi = dg
bf:
	bn = fi
k:
	*(*int32)(unsafe.Add(a, uint64(b+516))) = bn - 193
	fj = 1
	fk = int32(*(*uint16)(unsafe.Add(a, uint64(A+52))))
	if uint32(fk) <= uint32(fj) {
		goto bg
	}
	fl = fk
bh:
	dh = fl
I:
	j5 = 65535
	*(*uint16)(unsafe.Add(a, uint64(b+88))) = uint16(j5)
	*(*uint16)(unsafe.Add(a, uint64(b+514))) = uint16(dh)
	*(*int32)(unsafe.Add(a, uint64(b+456))) = 0
	mM = int64(base.AtomicRmwXchgU64((*uint64)(unsafe.Add(a, uint64(b+496))), base.Ui64(j)))
	m.StepsLeft = c - 1
	Fn12418(m, mM)
	a = m.M
	c = m.StepsLeft
	if !guarded && uint64(j+16)|(m.MemSize.Load()-uint64(j+16+8)) >= 1<<48 {
		panic(oob{})
	}
	ci = *(*int64)(unsafe.Add(a, uint64(j+16)))
	if guarded && uint64(ci&-4+60) >= m.MaxMem || !guarded && uint64(ci&-4+60)|(m.MemSize.Load()-uint64(ci&-4+60+4)) >= 1<<48 {
		panic(oob{})
	}
	fm = *(*int32)(unsafe.Add(a, uint64(ci&-4+60)))
	if fm != 0 {
		goto bi
	}
bj:
	ka = int32(*(*uint8)(unsafe.Add(a, uint64(b+1168))))
	if ka&64 != 0 {
		goto l
	}
	g7 = b + 1128
	ck = *(*int64)(unsafe.Add(a, uint64(b+48)))
	if guarded && uint64(ck+1640) >= m.MaxMem || !guarded && uint64(ck+1640)|(m.MemSize.Load()-uint64(ck+1640+8)) >= 1<<48 {
		panic(oob{})
	}
	aU = *(*int64)(unsafe.Add(a, uint64(ck+1640)))
	*(*int64)(unsafe.Add(a, uint64(g7))) = aU
	base.MemoryFill64(m, b+1216, int32(0), int64(104))
	if guarded && uint64(aU+140) >= m.MaxMem || !guarded && uint64(aU+140)|(m.MemSize.Load()-uint64(aU+140+1)) >= 1<<48 {
		panic(oob{})
	}
	kb = int32(*(*uint8)(unsafe.Add(a, uint64(aU+140))))
	if kb&2 != 0 {
		goto bk
	}
	g9 = b + 748
	kf = int32(*(*uint8)(unsafe.Add(a, uint64(g9))))
	kg = kf & 252
	*(*uint8)(unsafe.Add(a, uint64(g9))) = uint8(kg)
l:
	m.StepsLeft = c - 1
	Fn14309(m, b, 0)
	a = m.M
	c = m.StepsLeft
	ha = j + 8
	cm = *(*int64)(unsafe.Add(a, uint64(ha)))
	if guarded && uint64(cm+32) >= m.MaxMem || !guarded && uint64(cm+32)|(m.MemSize.Load()-uint64(cm+32+8)) >= 1<<48 {
		panic(oob{})
	}
	mN = *(*int64)(unsafe.Add(a, uint64(cm+32)))
	m.StepsLeft = c - 1
	bo = m.T0[mN].(func(*base.Module, int64) int32)(m, j)
	a = m.M
	c = m.StepsLeft
	cn = b + 1192
	if !guarded && uint64(cn)|(m.MemSize.Load()-uint64(cn+4)) >= 1<<48 {
		panic(oob{})
	}
	kh = *(*int32)(unsafe.Add(a, uint64(cn)))
	if uint32(bo) < uint32(kh) {
		goto bl
	}
bm:
	fo = int32(*(*uint16)(unsafe.Add(a, uint64(b+1174))))
	if !guarded && uint64(b+1722)|(m.MemSize.Load()-uint64(b+1722+2)) >= 1<<48 {
		panic(oob{})
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint64(b+1722))))
	mO = *(*int64)(unsafe.Add(a, uint64(b+1136)))
	aV = mO + 8
	if guarded && uint64(aV) >= m.MaxMem || !guarded && uint64(aV)|(m.MemSize.Load()-uint64(aV+2)) >= 1<<48 {
		panic(oob{})
	}
	ki = int32(*(*uint16)(unsafe.Add(a, uint64(aV))))
	mP = *(*int64)(unsafe.Add(a, uint64(b+48)))
	aW = mP + 964
	if guarded && uint64(aW) >= m.MaxMem || !guarded && uint64(aW)|(m.MemSize.Load()-uint64(aW+4)) >= 1<<48 {
		panic(oob{})
	}
	fp = *(*int32)(unsafe.Add(a, uint64(aW)))
	*(*int32)(unsafe.Add(a, uint64(b+1120))) = bo
	fq = *(*int32)(unsafe.Add(a, uint64(b+1320)))
	bq = int32(uint32(fq) >> (uint(base.B2i32(536 < uint32(fq))) % 32))
	di = int32(*(*uint16)(unsafe.Add(a, uint64(b+1380))))
	fr = 68 - di
	if fr < bq {
		goto bn
	}
	fs = fr
bo:
	ft = bo - ki - 20
	if ft < bp {
		goto bp
	}
	fu = bp
bq:
	fv = fu - fo
	if fp < fv {
		goto br
	}
	fw = fp
bs:
	dj = fw - di + 20
	if bq < dj {
		goto bt
	}
	fx = dj
bu:
	if bq != 0 {
		goto bv
	}
	br = dj
bw:
	kj = *(*int32)(unsafe.Add(a, uint64(b+1200)))
	if kj < 0 {
		goto bx
	}
	fF = br
by:
	*(*int32)(unsafe.Add(a, uint64(b+1360))) = fF
	co = *(*int64)(unsafe.Add(a, uint64(j+16)))
	if guarded && uint64(co&-4+28) >= m.MaxMem || !guarded && uint64(co&-4+28)|(m.MemSize.Load()-uint64(co&-4+28+4)) >= 1<<48 {
		panic(oob{})
	}
	fG = *(*int32)(unsafe.Add(a, uint64(co&-4+28)))
	if fG == 0 {
		goto bz
	}
	dk = fG
bA:
	if !guarded && uint64(l0+1720)|(m.MemSize.Load()-uint64(l0+1720+2)) >= 1<<48 {
		panic(oob{})
	}
	dl = int32(*(*uint16)(unsafe.Add(a, uint64(l0+1720))))
	fH = 88
	if uint32(dk) <= uint32(fH) {
		goto bB
	}
	dm = dk
bC:
	fI = dm & 65535
	if uint32(dl) < uint32(fI) {
		goto bD
	}
	fJ = fI
bE:
	if dl != 0 {
		goto bF
	}
	fK = dm
bG:
	*(*uint16)(unsafe.Add(a, uint64(b+1404))) = uint16(fK)
	fL = *(*int32)(unsafe.Add(a, uint64(b+1360)))
	fM = int32(*(*uint16)(unsafe.Add(a, uint64(b+1404))))
	if uint32(fL) < uint32(fM) {
		goto bH
	}
	dn = fM
bI:
	kn = *(*int32)(unsafe.Add(a, uint64(b+1688)))
	fN = int32(uint32(kn) >> 1)
	if uint32(dn) < uint32(fN) {
		goto bJ
	}
	do = fN
bK:
	if uint32(do) <= 88 {
		goto bL
	}
	dp = do
bM:
	if 536 <= uint32(dp) {
		goto bN
	}
	fO = dp
bO:
	*(*uint16)(unsafe.Add(a, uint64(b+1190))) = uint16(fO)
	aX = 48
	u = *(*int64)(unsafe.Add(a, uint64(l0+aX)))
	if guarded && uint64(u+1152) >= m.MaxMem || !guarded && uint64(u+1152)|(m.MemSize.Load()-uint64(u+1152+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, uint64(u+1152)))
	if guarded && uint64(l+aX) >= m.MaxMem || !guarded && uint64(l+aX)|(m.MemSize.Load()-uint64(l+aX+8)) >= 1<<48 {
		panic(oob{})
	}
	mR = *(*int64)(unsafe.Add(a, uint64(l+aX)))
	ad = 4
	if guarded && uint64(b+ad) >= m.MaxMem || !guarded && uint64(b+ad)|(m.MemSize.Load()-uint64(b+ad+4)) >= 1<<48 {
		panic(oob{})
	}
	ko = *(*int32)(unsafe.Add(a, uint64(b+ad)))
	if guarded && uint64(l+32) >= m.MaxMem || !guarded && uint64(l+32)|(m.MemSize.Load()-uint64(l+32+8)) >= 1<<48 {
		panic(oob{})
	}
	mS = *(*int64)(unsafe.Add(a, uint64(l+32)))
	if !guarded && uint64(l+56)|(m.MemSize.Load()-uint64(l+56+4)) >= 1<<48 {
		panic(oob{})
	}
	kp = *(*int32)(unsafe.Add(a, uint64(l+56)))
	fP = kp - 1
	if guarded && uint64(u+712) >= m.MaxMem || !guarded && uint64(u+712)|(m.MemSize.Load()-uint64(u+712+4)) >= 1<<48 {
		panic(oob{})
	}
	fQ = *(*int32)(unsafe.Add(a, uint64(u+712)))
	D = int32(*(*uint16)(unsafe.Add(a, uint64(b+14))))
	h = mS + base.I64_extend_i32_s(fP&(fQ+D))<<(uint(ad)%64)
	m.StepsLeft = c - 1
	Fn1532(m, h)
	a = m.M
	c = m.StepsLeft
	dq = fQ - 559038733
	fR = 14
	dr = 0 - base.I32_rotl(dq, fR)
	ds = ko + dq ^ dr - base.I32_rotl(dr, int32(11))
	dt = ds ^ dq - base.I32_rotl(ds, int32(25))
	du = dt ^ dr - base.I32_rotl(dt, int32(16))
	fS = du ^ ds - base.I32_rotl(du, int32(4))
	fT = fS ^ dt - base.I32_rotl(fS, fR)
	i = mR + base.I64_extend_i32_u(fP&(D^(fT^du-base.I32_rotl(fT, int32(24)))))<<(uint(ad)%64)
	m.StepsLeft = c - 1
	Fn1532(m, i)
	a = m.M
	c = m.StepsLeft
	K = *(*int64)(unsafe.Add(a, uint64(l0+1008)))
	if K != 0 {
		goto bP
	}
bQ:
	mT = 0
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+2)) >= 1<<48 {
		panic(oob{})
	}
	kq = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(i)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[9]) {
		panic(oob{})
	}
	kr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[10]))))
	if kr != 0 {
		goto bR
	}
bS:
	mU = 0
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+2)) >= 1<<48 {
		panic(oob{})
	}
	ks = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(h)), 65535, base.Ui32(int32(1))))
	kt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[10]))))
	if kt != 0 {
		goto bT
	}
bU:
	bs = -2
m:
	if bs < 0 {
		goto B
	}
	m.StepsLeft = c - 1
	dy = Fn14072(m, b, l4, E+15)
	a = m.M
	c = m.StepsLeft
	if dy != 0 {
		goto bV
	}
	f5 = m.G2
	m.G2 = 0
	cA = m.G1
	if guarded && uint64(cA+12) >= m.MaxMem || !guarded && uint64(cA+12)|(m.MemSize.Load()-uint64(cA+12+4)) >= 1<<48 {
		panic(oob{})
	}
	cB = int64(*(*uint32)(unsafe.Add(a, uint64(cA+12))))
	if guarded && uint64(cB<<3+12018992) >= m.MaxMem || !guarded && uint64(cB<<3+12018992)|(m.MemSize.Load()-uint64(cB<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	nd = *(*int64)(unsafe.Add(a, uint64(cB<<3+12018992)))
	a3 = nd + 115480
	if guarded && uint64(a3) >= m.MaxMem || !guarded && uint64(a3)|(m.MemSize.Load()-uint64(a3+4)) >= 1<<48 {
		panic(oob{})
	}
	lu = *(*int32)(unsafe.Add(a, uint64(a3)))
	f6 = 1
	*(*int32)(unsafe.Add(a, uint64(a3))) = lu + f6
	if f5 != f6 {
		goto J
	}
	cC = m.G3
	if guarded && uint64(cC) >= m.MaxMem || !guarded && uint64(cC)|(m.MemSize.Load()-uint64(cC+4)) >= 1<<48 {
		panic(oob{})
	}
	lv = *(*int32)(unsafe.Add(a, uint64(cC)))
	if lv == 0 {
		goto J
	}
	m.StepsLeft = c - 1
	Fn166(m)
	a = m.M
	c = m.StepsLeft
bW:
	m.StepsLeft = c - 1
	Fn14534(m, b, 7)
	a = m.M
	c = m.StepsLeft
	a4 = b - -64
	if guarded && uint64(a4) >= m.MaxMem || !guarded && uint64(a4)|(m.MemSize.Load()-uint64(a4+8)) >= 1<<48 {
		panic(oob{})
	}
	ne = *(*int64)(unsafe.Add(a, uint64(a4)))
	*(*int64)(unsafe.Add(a, uint64(a4))) = ne | 1
	m.StepsLeft = c - 1
	Fn14104(m, b)
	a = m.M
	c = m.StepsLeft
K:
	if guarded && uint64(l5) >= m.MaxMem || !guarded && uint64(l5)|(m.MemSize.Load()-uint64(l5+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l5))) = uint8(dy)
	if dy != 0 {
		goto bX
	}
	hu = 0
	*(*int64)(unsafe.Add(a, uint64(b+736))) = hu
	if l4 != hu {
		goto bY
	}
	lw = int32(*(*uint8)(unsafe.Add(a, uint64(E)+15)))
	if lw&1 == 0 {
		goto bZ
	}
	hv = b + 276
	ng = 0
	lx = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(hv)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[9]) {
		panic(oob{})
	}
	ly = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[10]))))
	if ly != 0 {
		goto b0
	}
b1:
	hw = b + 96
	f7 = 1
	f8 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(hw))), base.Ui32(f7)))
	if f8 != f7 {
		goto b2
	}
	m.StepsLeft = c - 1
	Fn11989(m, b)
	a = m.M
	c = m.StepsLeft
L:
	bh = ng
	goto f
aB:
	m.StepsLeft = c - 1
	R = Fn3490(m, dD, 2080)
	a = m.M
	c = m.StepsLeft
	if R == 0 {
		goto b3
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[105]) {
		panic(oob{})
	}
	hF = *(*int32)(unsafe.Add(a, _consts[106]))
	if 1&base.B2i32(hF <= 0) != 0 {
		goto M
	}
	if !guarded && uint64(w+328)|(m.MemSize.Load()-uint64(w+328+4)) >= 1<<48 {
		panic(oob{})
	}
	lO = int64(*(*int32)(unsafe.Add(a, uint64(w+328))))
	base.MemoryFill64(m, R, int32(0), int64(72))
	gl = lO - 80
	if gl == 0 {
		goto M
	}
	base.MemoryFill64(m, R+80, int32(0), gl)
M:
	m.StepsLeft = c - 1
	hG = Fn8033(m, R, dZ, cP)
	a = m.M
	c = m.StepsLeft
	if hG == 0 {
		dE = R
		goto D
	}
	m.StepsLeft = c - 1
	Fn3513(m, dD, R)
	a = m.M
	c = m.StepsLeft
	e = 0
	goto h
b3:
	e = 0
	goto h
aC:
	e = bu
	goto h
aD:
	gn = 100
	base.MemoryCopy64(m, e+gn, l0+gn, gm)
	goto aE
aF:
	if x == 0 {
		goto n
	}
	if guarded && uint64(x+288) >= m.MaxMem || !guarded && uint64(x+288)|(m.MemSize.Load()-uint64(x+288+8)) >= 1<<48 {
		panic(oob{})
	}
	lS = *(*int64)(unsafe.Add(a, uint64(x+288)))
	if uint64(lS) < 9 {
		goto n
	}
	d0 = 1
	au = x + 192
	if guarded && uint64(au) >= m.MaxMem || !guarded && uint64(au)|(m.MemSize.Load()-uint64(au+4)) >= 1<<48 {
		panic(oob{})
	}
	cQ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(au))), base.Ui32(d0)))
	if cQ == 0 {
		goto b4
	}
	if 0 <= cQ+1|cQ {
		goto n
	}
	d1 = d0
b5:
	m.StepsLeft = c - 1
	Fn8760(m, au, d1)
	a = m.M
	c = m.StepsLeft
n:
	bw = *(*int64)(unsafe.Add(a, uint64(e+48)))
	d2 = m.G2
	m.G2 = 0
	bx = m.G1
	if guarded && uint64(bx+12) >= m.MaxMem || !guarded && uint64(bx+12)|(m.MemSize.Load()-uint64(bx+12+4)) >= 1<<48 {
		panic(oob{})
	}
	by = int64(*(*uint32)(unsafe.Add(a, uint64(bx+12))))
	if guarded && uint64(by<<3+12018992) >= m.MaxMem || !guarded && uint64(by<<3+12018992)|(m.MemSize.Load()-uint64(by<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	lT = *(*int64)(unsafe.Add(a, uint64(by<<3+12018992)))
	if guarded && uint64(bw+768) >= m.MaxMem || !guarded && uint64(bw+768)|(m.MemSize.Load()-uint64(bw+768+8)) >= 1<<48 {
		panic(oob{})
	}
	lU = *(*int64)(unsafe.Add(a, uint64(bw+768)))
	av = lT + lU
	if guarded && uint64(av) >= m.MaxMem || !guarded && uint64(av)|(m.MemSize.Load()-uint64(av+4)) >= 1<<48 {
		panic(oob{})
	}
	hJ = *(*int32)(unsafe.Add(a, uint64(av)))
	d3 = 1
	*(*int32)(unsafe.Add(a, uint64(av))) = hJ + d3
	if d2 != d3 {
		goto N
	}
	bz = m.G3
	if guarded && uint64(bz) >= m.MaxMem || !guarded && uint64(bz)|(m.MemSize.Load()-uint64(bz+4)) >= 1<<48 {
		panic(oob{})
	}
	hK = *(*int32)(unsafe.Add(a, uint64(bz)))
	if hK == 0 {
		goto N
	}
	m.StepsLeft = c - 1
	Fn166(m)
	a = m.M
	c = m.StepsLeft
	goto i
b4:
	d1 = 2
	goto b5
N:
	m.G2 = d2
	goto i
aG:
	d5 = 2
	goto aH
aI:
	d7 = 0
	if guarded && uint64(y) >= m.MaxMem || !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(y))) = d7
	if guarded && uint64(y - -64) >= m.MaxMem || !guarded && uint64(y - -64)|(m.MemSize.Load()-uint64(y - -64 + 4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(y - -64))) = d7
	goto aJ
aK:
	if guarded && uint64(G) >= m.MaxMem || !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(G)+8)) = 12088980
	*(*int64)(unsafe.Add(a, uint64(G))) = 847236
	m.StepsLeft = c - 1
	Fn427(m, 846900, 276, 846927, G)
	a = m.M
	c = m.StepsLeft
	goto aL
aN:
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+4)) >= 1<<48 {
		panic(oob{})
	}
	eb = *(*int32)(unsafe.Add(a, uint64(p)))
	if eb != 0 {
		goto b6
	}
b7:
	bi = 0
b8:
	if bi+1|bi < 0 {
		goto b9
	}
ca:
	if bi == 0 {
		goto o
	}
	bB = *(*int64)(unsafe.Add(a, uint64(e+48)))
	if guarded && uint64(bB+760) >= m.MaxMem || !guarded && uint64(bB+760)|(m.MemSize.Load()-uint64(bB+760+4)) >= 1<<48 {
		panic(oob{})
	}
	ec = *(*int32)(unsafe.Add(a, uint64(bB+760)))
	if !guarded && uint64(p+24)|(m.MemSize.Load()-uint64(p+24+8)) >= 1<<48 {
		panic(oob{})
	}
	bC = *(*int64)(unsafe.Add(a, uint64(p+24)))
	if guarded && uint64(bC+16) >= m.MaxMem || !guarded && uint64(bC+16)|(m.MemSize.Load()-uint64(bC+16+4)) >= 1<<48 {
		panic(oob{})
	}
	hQ = *(*int32)(unsafe.Add(a, uint64(bC+16)))
	cT = hQ<<3 + 96
	if uint32(ec) < uint32(cT) {
		goto O
	}
	gr = e + 320
	hR = *(*int32)(unsafe.Add(a, uint64(gr)))
	if uint32(ec) <= uint32(hR+cT) {
		goto O
	}
	hS = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(gr))), base.Ui32(cT)))
	cU = 1
P:
	*(*int64)(unsafe.Add(a, uint64(e+216))) = p
	if cU != 0 {
		goto aO
	}
	gs = 0
	*(*int64)(unsafe.Add(a, uint64(e+664))) = gs
	*(*int64)(unsafe.Add(a, uint64(e+216))) = gs
	hT = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(bA)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[9]) {
		panic(oob{})
	}
	hU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[10]))))
	if hU != 0 {
		goto cb
	}
cc:
	gt = e + 332
	ef = 1
	eg = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(gt))), base.Ui32(ef)))
	if eg != ef {
		goto cd
	}
	m.StepsLeft = c - 1
	Fn11972(m, e)
	a = m.M
	c = m.StepsLeft
Q:
	b = 0
	goto E
b6:
	ap = eb
ce:
	cO++
	if cO&16383 == 0 {
		base.SpinRelax()
	}
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cS = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint64(p))), base.Ui32(ap), base.Ui32(ap+1)))
	if cS == ap {
		bi = ap
		goto b8
	}
	if cS != 0 {
		ap = cS
		goto ce
	}
	goto b7
b9:
	m.StepsLeft = c - 1
	Fn8760(m, p, 0)
	a = m.M
	c = m.StepsLeft
	goto ca
o:
	cU = 0
	goto P
O:
	ed = 1
	ee = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(p))), base.Ui32(ed)))
	if ee == ed {
		m.StepsLeft = c - 1
		Fn1759(m, p+8, 6265)
		a = m.M
		c = m.StepsLeft
		goto o
	}
	if 0 < ee {
		goto o
	}
	m.StepsLeft = c - 1
	Fn8760(m, p, 3)
	a = m.M
	c = m.StepsLeft
	cU = 0
	goto P
cb:
	m.StepsLeft = c - 1
	Fn227(m, bA)
	a = m.M
	c = m.StepsLeft
	goto cc
cd:
	if 0 < eg {
		goto Q
	}
	m.StepsLeft = c - 1
	Fn8760(m, gt, 3)
	a = m.M
	c = m.StepsLeft
	goto Q
aP:
	*(*int64)(unsafe.Add(a, uint64(gu))) = 0
	goto aQ
aR:
	gv = 1
	ei = 0
	ej = m.G2
	m.G2 = ei
	lW = m.G1
	S = lW + 12
	if guarded && uint64(S) >= m.MaxMem || !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+4)) >= 1<<48 {
		panic(oob{})
	}
	bG = int64(*(*uint32)(unsafe.Add(a, uint64(S))))
	if guarded && uint64(bG<<3+12018992) >= m.MaxMem || !guarded && uint64(bG<<3+12018992)|(m.MemSize.Load()-uint64(bG<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	bH = *(*int64)(unsafe.Add(a, uint64(bG<<3+12018992)))
	T = z + 16
	if guarded && uint64(T) >= m.MaxMem || !guarded && uint64(T)|(m.MemSize.Load()-uint64(T+8)) >= 1<<48 {
		panic(oob{})
	}
	bI = *(*int64)(unsafe.Add(a, uint64(T)))
	if guarded && uint64(bH+bI) >= m.MaxMem || !guarded && uint64(bH+bI)|(m.MemSize.Load()-uint64(bH+bI+4)) >= 1<<48 {
		panic(oob{})
	}
	ek = *(*int32)(unsafe.Add(a, uint64(bH+bI)))
	dK = gv + base.I64_extend_i32_s(ek)
	gw = dK >> 63
	if base.I64_extend_i32_s(int32(16)) <= dK^gw-gw {
		goto cf
	}
	el = m.G2
	m.G2 = ei
	bK = int64(*(*uint32)(unsafe.Add(a, uint64(S))))
	if guarded && uint64(bK<<3+12018992) >= m.MaxMem || !guarded && uint64(bK<<3+12018992)|(m.MemSize.Load()-uint64(bK<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	l8 = *(*int64)(unsafe.Add(a, uint64(bK<<3+12018992)))
	l9 = *(*int64)(unsafe.Add(a, uint64(T)))
	az = l8 + l9
	if guarded && uint64(az) >= m.MaxMem || !guarded && uint64(az)|(m.MemSize.Load()-uint64(az+4)) >= 1<<48 {
		panic(oob{})
	}
	h0 = *(*int32)(unsafe.Add(a, uint64(az)))
	*(*int32)(unsafe.Add(a, uint64(az))) = h0 + base.I32_wrap_i64(gv)
	if el != 1 {
		goto R
	}
	bL = m.G3
	if guarded && uint64(bL) >= m.MaxMem || !guarded && uint64(bL)|(m.MemSize.Load()-uint64(bL+4)) >= 1<<48 {
		panic(oob{})
	}
	h1 = *(*int32)(unsafe.Add(a, uint64(bL)))
	if h1 == 0 {
		goto R
	}
	m.StepsLeft = c - 1
	Fn166(m)
	a = m.M
	c = m.StepsLeft
S:
	if ej != 1 {
		goto T
	}
	bM = m.G3
	if guarded && uint64(bM) >= m.MaxMem || !guarded && uint64(bM)|(m.MemSize.Load()-uint64(bM+4)) >= 1<<48 {
		panic(oob{})
	}
	h2 = *(*int32)(unsafe.Add(a, uint64(bM)))
	if h2 == 0 {
		goto T
	}
	m.StepsLeft = c - 1
	Fn166(m)
	a = m.M
	c = m.StepsLeft
cg:
	goto aS
cf:
	m.StepsLeft = c - 1
	Fn1532(m, z)
	a = m.M
	c = m.StepsLeft
	ax = z + 8
	if guarded && uint64(ax) >= m.MaxMem || !guarded && uint64(ax)|(m.MemSize.Load()-uint64(ax+8)) >= 1<<48 {
		panic(oob{})
	}
	lX = *(*int64)(unsafe.Add(a, uint64(ax)))
	*(*int64)(unsafe.Add(a, uint64(ax))) = lX + dK
	bJ = int64(*(*uint32)(unsafe.Add(a, uint64(S))))
	if guarded && uint64(bJ<<3+12018992) >= m.MaxMem || !guarded && uint64(bJ<<3+12018992)|(m.MemSize.Load()-uint64(bJ<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	lY = *(*int64)(unsafe.Add(a, uint64(bJ<<3+12018992)))
	lZ = *(*int64)(unsafe.Add(a, uint64(T)))
	ay = lY + lZ
	if guarded && uint64(ay) >= m.MaxMem || !guarded && uint64(ay)|(m.MemSize.Load()-uint64(ay+4)) >= 1<<48 {
		panic(oob{})
	}
	hX = *(*int32)(unsafe.Add(a, uint64(ay)))
	*(*int32)(unsafe.Add(a, uint64(ay))) = hX - ek
	l7 = 0
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+2)) >= 1<<48 {
		panic(oob{})
	}
	hY = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(z)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[9]) {
		panic(oob{})
	}
	hZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[10]))))
	if hZ != 0 {
		goto ch
	}
ci:
	goto S
ch:
	m.StepsLeft = c - 1
	Fn227(m, z)
	a = m.M
	c = m.StepsLeft
	goto ci
R:
	m.G2 = el
	goto S
T:
	m.G2 = ej
	goto cg
aT:
	dL = 0
	if guarded && uint64(b+1016) >= m.MaxMem || !guarded && uint64(b+1016)|(m.MemSize.Load()-uint64(b+1016+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1016))) = dL
	if guarded && uint64(b+1008) >= m.MaxMem || !guarded && uint64(b+1008)|(m.MemSize.Load()-uint64(b+1008+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1008))) = dL
	H = 12
	if guarded && uint64(l2+H) >= m.MaxMem || !guarded && uint64(l2+H)|(m.MemSize.Load()-uint64(l2+H+2)) >= 1<<48 {
		panic(oob{})
	}
	h3 = int32(*(*uint16)(unsafe.Add(a, uint64(l2+H))))
	if guarded && uint64(b+H) >= m.MaxMem || !guarded && uint64(b+H)|(m.MemSize.Load()-uint64(b+H+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(b+H))) = uint16(h3)
	bN = 14
	if !guarded && uint64(l2+bN)|(m.MemSize.Load()-uint64(l2+bN+2)) >= 1<<48 {
		panic(oob{})
	}
	cW = int32(*(*uint16)(unsafe.Add(a, uint64(l2+bN))))
	*(*uint16)(unsafe.Add(a, uint64(b+bN))) = uint16(cW)
	em = 8
	h4 = cW<<(uint(em)%32) | int32(uint32(cW)>>(uint(em)%32))
	*(*uint16)(unsafe.Add(a, uint64(b+734))) = uint16(h4)
	bO = 20
	if !guarded && uint64(l2+bO)|(m.MemSize.Load()-uint64(l2+bO+4)) >= 1<<48 {
		panic(oob{})
	}
	h5 = *(*int32)(unsafe.Add(a, uint64(l2+bO)))
	*(*int32)(unsafe.Add(a, uint64(b+bO))) = h5
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+4)) >= 1<<48 {
		panic(oob{})
	}
	h6 = *(*int32)(unsafe.Add(a, uint64(l2)))
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b))) = h6
	gx = 4
	en = *(*int32)(unsafe.Add(a, uint64(l2+gx)))
	*(*int32)(unsafe.Add(a, uint64(b+728))) = en
	*(*int32)(unsafe.Add(a, uint64(b+gx))) = en
	aA = b - -64
	if guarded && uint64(aA) >= m.MaxMem || !guarded && uint64(aA)|(m.MemSize.Load()-uint64(aA+8)) >= 1<<48 {
		panic(oob{})
	}
	ma = *(*int64)(unsafe.Add(a, uint64(aA)))
	*(*int64)(unsafe.Add(a, uint64(aA))) = ma & -8388609
	*(*int64)(unsafe.Add(a, uint64(b+776))) = dL
	if !guarded && uint64(l2+204)|(m.MemSize.Load()-uint64(l2+204+4)) >= 1<<48 {
		panic(oob{})
	}
	h7 = *(*int32)(unsafe.Add(a, uint64(l2+204)))
	*(*int32)(unsafe.Add(a, uint64(b+484))) = h7
	gy = 56
	mb = *(*int64)(unsafe.Add(a, uint64(l2+gy)))
	P = 0
	if !guarded && uint64(b+1208)|(m.MemSize.Load()-uint64(b+1208+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+1208))) = P
	*(*uint8)(unsafe.Add(a, uint64(b+1173))) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint64(b+1171))) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint64(b+1169))) = uint8(P)
	*(*int64)(unsafe.Add(a, uint64(b+gy))) = mb
	base.MemoryFill64(m, b+936, P, int64(72))
	*(*uint8)(unsafe.Add(a, uint64(b+1124))) = uint8(P)
	h8 = 3
	*(*uint8)(unsafe.Add(a, uint64(b+18))) = uint8(h8)
	aB = *(*int64)(unsafe.Add(a, uint64(b+1144)))
	if aB != 0 {
		goto cj
	}
ck:
	if !guarded && m.MemSize.Load() < uint64(_consts[153]) {
		panic(oob{})
	}
	h9 = *(*int32)(unsafe.Add(a, _consts[154]))
	if 0 < h9 {
		goto cl
	}
cm:
	if !guarded && m.MemSize.Load() < uint64(_consts[155]) {
		panic(oob{})
	}
	ia = *(*int32)(unsafe.Add(a, _consts[153]))
	if 0 < ia {
		goto cn
	}
co:
	goto aU
cj:
	if guarded && uint64(aB+56) >= m.MaxMem || !guarded && uint64(aB+56)|(m.MemSize.Load()-uint64(aB+56+8)) >= 1<<48 {
		panic(oob{})
	}
	mc = *(*int64)(unsafe.Add(a, uint64(aB+56)))
	m.StepsLeft = c - 1
	m.T0[mc].(func(*base.Module, int64, int64, int32))(m, l2, b, 2080)
	a = m.M
	c = m.StepsLeft
	goto ck
cl:
	md = *(*int64)(unsafe.Add(a, _consts[156]))
	m.StepsLeft = c - 1
	m.T0[md].(func(*base.Module, int64, int64))(m, b, l2)
	a = m.M
	c = m.StepsLeft
	goto cm
cn:
	me = *(*int64)(unsafe.Add(a, _consts[157]))
	m.StepsLeft = c - 1
	m.T0[me].(func(*base.Module, int64, int64))(m, b, l2)
	a = m.M
	c = m.StepsLeft
	goto co
aV:
	Q = 0
	if guarded && uint64(b+1620) >= m.MaxMem || !guarded && uint64(b+1620)|(m.MemSize.Load()-uint64(b+1620+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+1620))) = Q
	aC = l2 + 240
	if guarded && uint64(aC) >= m.MaxMem || !guarded && uint64(aC)|(m.MemSize.Load()-uint64(aC+4)) >= 1<<48 {
		panic(oob{})
	}
	ib = *(*int32)(unsafe.Add(a, uint64(aC)))
	aq = 1
	cX = ib + aq
	if guarded && uint64(b+1384) >= m.MaxMem || !guarded && uint64(b+1384)|(m.MemSize.Load()-uint64(b+1384+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+1384))) = cX
	if !guarded && uint64(b+1724)|(m.MemSize.Load()-uint64(b+1724+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+1724))) = aq
	bP = b + 1748
	if !guarded && uint64(bP)|(m.MemSize.Load()-uint64(bP+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(bP))) = cX
	*(*int32)(unsafe.Add(a, uint64(b+1640))) = cX
	bQ = l2 + 244
	if !guarded && uint64(bQ)|(m.MemSize.Load()-uint64(bQ+4)) >= 1<<48 {
		panic(oob{})
	}
	ic = *(*int32)(unsafe.Add(a, uint64(bQ)))
	bj = ic + aq
	*(*int32)(unsafe.Add(a, uint64(b+1644))) = bj
	aD = b + 1816
	if !guarded && uint64(aD)|(m.MemSize.Load()-uint64(aD+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aD))) = aD
	if !guarded && uint64(b+1824)|(m.MemSize.Load()-uint64(b+1824+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1824))) = aD
	*(*int32)(unsafe.Add(a, uint64(b+1516))) = bj
	*(*int32)(unsafe.Add(a, uint64(b+1648))) = bj
	*(*int32)(unsafe.Add(a, uint64(b+1664))) = bj
	dM = b + 1592
	*(*int64)(unsafe.Add(a, uint64(dM))) = dM
	*(*int64)(unsafe.Add(a, uint64(b+1600))) = dM
	id = *(*int32)(unsafe.Add(a, uint64(aC)))
	*(*int32)(unsafe.Add(a, uint64(b+1388))) = id
	mf = 1165696
	if !guarded && m.MemSize.Load() < uint64(_consts[129]) {
		panic(oob{})
	}
	mg = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint64(b+1420))) = -1
	gz = b + 1416
	*(*uint32)(unsafe.Add(a, uint64(gz))) = uint32(mg)
	gA = *(*int64)(unsafe.Add(a, uint64(gz)))
	*(*int64)(unsafe.Add(a, uint64(b+1432))) = gA
	*(*int64)(unsafe.Add(a, uint64(b+1424))) = gA
	mh = *(*int64)(unsafe.Add(a, _consts[5]))
	if guarded && uint64(b+1184) >= m.MaxMem || !guarded && uint64(b+1184)|(m.MemSize.Load()-uint64(b+1184+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint32)(unsafe.Add(a, uint64(b+1184))) = uint32(mh)
	mi = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*uint32)(unsafe.Add(a, uint64(b+1548))) = uint32(mi)
	if guarded && uint64(l2+236) >= m.MaxMem || !guarded && uint64(l2+236)|(m.MemSize.Load()-uint64(l2+236+4)) >= 1<<48 {
		panic(oob{})
	}
	ie = *(*int32)(unsafe.Add(a, uint64(l2+236)))
	if guarded && uint64(b+524) >= m.MaxMem || !guarded && uint64(b+524)|(m.MemSize.Load()-uint64(b+524+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+524))) = ie
	if guarded && uint64(l2+114) >= m.MaxMem || !guarded && uint64(l2+114)|(m.MemSize.Load()-uint64(l2+114+1)) >= 1<<48 {
		panic(oob{})
	}
	ig = int32(*(*uint8)(unsafe.Add(a, uint64(l2+114))))
	if !guarded && uint64(b+2176)|(m.MemSize.Load()-uint64(b+2176+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+2176))) = ig
	m.StepsLeft = c - 1
	Fn1894(m, b+392, 7313, Q)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1894(m, b+1024, 7314, Q)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1894(m, b+1064, 7315, Q)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint64(b+1170))) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint64(b+1176))) = uint8(Q)
	m.StepsLeft = c - 1
	Fn1933(m, b+1904, 7316, aq, 6)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1933(m, b+1984, 7317, aq, 7)
	a = m.M
	c = m.StepsLeft
	ih = *(*int32)(unsafe.Add(a, uint64(bQ)))
	eo = ih + 1
	*(*int32)(unsafe.Add(a, uint64(b+1540))) = eo
	*(*int32)(unsafe.Add(a, uint64(b+1544))) = eo
	if guarded && uint64(b - -64) >= m.MaxMem || !guarded && uint64(b - -64)|(m.MemSize.Load()-uint64(b - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	mj = *(*int64)(unsafe.Add(a, uint64(b - -64)))
	if mj&8 != 0 {
		goto cp
	}
cq:
	U = b + 1716
	ij = int32(*(*uint16)(unsafe.Add(a, uint64(U))))
	aE = l2 + 200
	ik = int32(*(*uint16)(unsafe.Add(a, uint64(aE))))
	er = 7
	es = ij&-3 | int32(uint32(ik)>>(uint(er)%32))&2
	*(*uint16)(unsafe.Add(a, uint64(U))) = uint16(es)
	il = int32(*(*uint16)(unsafe.Add(a, uint64(aE))))
	cY = int32(uint32(il)>>5)&16 | es&-113
	*(*uint16)(unsafe.Add(a, uint64(U))) = uint16(cY)
	gB = b + 1652
	if guarded && uint64(l2+100) >= m.MaxMem || !guarded && uint64(l2+100)|(m.MemSize.Load()-uint64(l2+100+4)) >= 1<<48 {
		panic(oob{})
	}
	cZ = *(*int32)(unsafe.Add(a, uint64(l2+100)))
	*(*int32)(unsafe.Add(a, uint64(gB))) = cZ
	aF = l2 + 92
	if guarded && uint64(aF) >= m.MaxMem || !guarded && uint64(aF)|(m.MemSize.Load()-uint64(aF+4)) >= 1<<48 {
		panic(oob{})
	}
	et = *(*int32)(unsafe.Add(a, uint64(aF)))
	*(*int32)(unsafe.Add(a, uint64(b+1688))) = et
	*(*int32)(unsafe.Add(a, uint64(b+1324))) = et
	im = *(*int32)(unsafe.Add(a, uint64(aF)))
	in = *(*int32)(unsafe.Add(a, uint64(bP)))
	*(*int32)(unsafe.Add(a, uint64(b+1692))) = im + in
	eu = int32(*(*uint16)(unsafe.Add(a, uint64(aE))))
	ev = int32(uint32(eu)>>(uint(er)%32))&8 | cY&-105
	*(*uint16)(unsafe.Add(a, uint64(U))) = uint16(ev)
	if eu&1024 != 0 {
		goto cr
	}
	ey = 65535
	if uint32(ey) <= uint32(cZ) {
		goto cs
	}
	ez = cZ
ct:
	*(*int32)(unsafe.Add(a, uint64(gB))) = ez
	bk = cY & 151
cu:
	*(*uint16)(unsafe.Add(a, uint64(U))) = uint16(bk)
	if guarded && uint64(l1+192) >= m.MaxMem || !guarded && uint64(l1+192)|(m.MemSize.Load()-uint64(l1+192+8)) >= 1<<48 {
		panic(oob{})
	}
	bS = *(*int64)(unsafe.Add(a, uint64(l1+192)))
	if guarded && uint64(l1+170) >= m.MaxMem || !guarded && uint64(l1+170)|(m.MemSize.Load()-uint64(l1+170+2)) >= 1<<48 {
		panic(oob{})
	}
	bT = int64(*(*uint16)(unsafe.Add(a, uint64(l1+170))))
	if guarded && uint64(bS+bT+14) >= m.MaxMem || !guarded && uint64(bS+bT+14)|(m.MemSize.Load()-uint64(bS+bT+14+2)) >= 1<<48 {
		panic(oob{})
	}
	eA = int32(*(*uint16)(unsafe.Add(a, uint64(bS+bT+14))))
	c0 = 8
	eB = (eA<<(uint(c0)%32) | int32(uint32(eA)>>(uint(c0)%32))) & 65535 << (uint(int32(uint32(bk)>>(uint(c0)%32))&15) % 32)
	*(*int32)(unsafe.Add(a, uint64(b+1320))) = eB
	*(*int32)(unsafe.Add(a, uint64(b+1356))) = eB
	if bk&2 != 0 {
		goto cv
	}
	gE = b + 1383
	iv = int32(*(*uint8)(unsafe.Add(a, uint64(gE))))
	iw = iv & 253
	*(*uint8)(unsafe.Add(a, uint64(gE))) = uint8(iw)
	eC = 0
	c1 = 20
cw:
	*(*uint16)(unsafe.Add(a, uint64(b+1380))) = uint16(c1)
	*(*int32)(unsafe.Add(a, uint64(b+1700))) = eC
	ix = int32(*(*uint8)(unsafe.Add(a, uint64(l2+115))))
	eD = int32(uint32(ix) >> 1)
	if eD != 0 {
		goto cx
	}
	c2 = c1
cy:
	if !guarded && uint64(l2+248)|(m.MemSize.Load()-uint64(l2+248+4)) >= 1<<48 {
		panic(oob{})
	}
	iF = *(*int32)(unsafe.Add(a, uint64(l2+248)))
	*(*int32)(unsafe.Add(a, uint64(b+1352))) = iF
	if guarded && uint64(l1+112) >= m.MaxMem || !guarded && uint64(l1+112)|(m.MemSize.Load()-uint64(l1+112+4)) >= 1<<48 {
		panic(oob{})
	}
	eF = *(*int32)(unsafe.Add(a, uint64(l1+112)))
	if uint32(c2&65535+536) <= uint32(eF) {
		goto cz
	}
cA:
	iH = int32(*(*uint16)(unsafe.Add(a, uint64(l2+112))))
	*(*uint16)(unsafe.Add(a, uint64(b+1722))) = uint16(iH)
	if !guarded && uint64(l2+269)|(m.MemSize.Load()-uint64(l2+269+1)) >= 1<<48 {
		panic(oob{})
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint64(l2+269))))
	if iI == 1 {
		goto cB
	}
	jd = int32(*(*uint8)(unsafe.Add(a, uint64(l2+201))))
	if jd&8 == 0 {
		goto U
	}
	b0 = *(*int64)(unsafe.Add(a, uint64(b+1128)))
	if guarded && uint64(b0+140) >= m.MaxMem || !guarded && uint64(b0+140)|(m.MemSize.Load()-uint64(b0+140+1)) >= 1<<48 {
		panic(oob{})
	}
	je = int32(*(*uint8)(unsafe.Add(a, uint64(b0+140))))
	if je&16 != 0 {
		goto U
	}
	gQ = b + 1616
	jf = int32(*(*uint8)(unsafe.Add(a, uint64(gQ))))
	jg = jf&238 | 1
	*(*uint8)(unsafe.Add(a, uint64(gQ))) = uint8(jg)
p:
	dP = 0
	if !guarded && uint64(b+2240)|(m.MemSize.Load()-uint64(b+2240+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+2240))) = dP
	*(*int64)(unsafe.Add(a, uint64(b+2232))) = dP
	gS = b + 2209
	jj = int32(*(*uint8)(unsafe.Add(a, uint64(gS))))
	jk = jj & 254
	*(*uint8)(unsafe.Add(a, uint64(gS))) = uint8(jk)
	gT = 48
	b1 = *(*int64)(unsafe.Add(a, uint64(l0+gT)))
	if guarded && uint64(b1+792) >= m.MaxMem || !guarded && uint64(b1+792)|(m.MemSize.Load()-uint64(b1+792+8)) >= 1<<48 {
		panic(oob{})
	}
	mr = *(*int64)(unsafe.Add(a, uint64(b1+792)))
	b2 = m.G1
	if guarded && uint64(b2+12) >= m.MaxMem || !guarded && uint64(b2+12)|(m.MemSize.Load()-uint64(b2+12+4)) >= 1<<48 {
		panic(oob{})
	}
	b3 = int64(*(*uint32)(unsafe.Add(a, uint64(b2+12))))
	if guarded && uint64(b3<<3+12018992) >= m.MaxMem || !guarded && uint64(b3<<3+12018992)|(m.MemSize.Load()-uint64(b3<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	ms = *(*int64)(unsafe.Add(a, uint64(b3<<3+12018992)))
	aH = mr + ms + gT
	if guarded && uint64(aH) >= m.MaxMem || !guarded && uint64(aH)|(m.MemSize.Load()-uint64(aH+8)) >= 1<<48 {
		panic(oob{})
	}
	mt = *(*int64)(unsafe.Add(a, uint64(aH)))
	*(*int64)(unsafe.Add(a, uint64(aH))) = mt + 1
	*(*int64)(unsafe.Add(a, uint64(b+712))) = dP
	*(*int64)(unsafe.Add(a, uint64(b+704))) = 51539607552
	goto aW
cp:
	if !guarded && uint64(b+2196)|(m.MemSize.Load()-uint64(b+2196+4)) >= 1<<48 {
		panic(oob{})
	}
	ep = *(*int32)(unsafe.Add(a, uint64(b+2196)))
	if ep != 0 {
		goto cC
	}
	if guarded && uint64(b+48) >= m.MaxMem || !guarded && uint64(b+48)|(m.MemSize.Load()-uint64(b+48+8)) >= 1<<48 {
		panic(oob{})
	}
	bR = *(*int64)(unsafe.Add(a, uint64(b+48)))
	if guarded && uint64(bR+1524) >= m.MaxMem || !guarded && uint64(bR+1524)|(m.MemSize.Load()-uint64(bR+1524+4)) >= 1<<48 {
		panic(oob{})
	}
	ii = *(*int32)(unsafe.Add(a, uint64(bR+1524)))
	eq = ii
cD:
	mk = *(*int64)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = c - 1
	Fn12018(m, b, b+1064, mk+base.I64_extend_i32_s(eq))
	a = m.M
	c = m.StepsLeft
	goto cq
cC:
	eq = ep
	goto cD
cr:
	io = int32(*(*uint16)(unsafe.Add(a, uint64(aE))))
	ew = 8
	ex = io<<(uint(ew)%32)&3840 | ev&-3937
	*(*uint16)(unsafe.Add(a, uint64(U))) = uint16(ex)
	ip = int32(*(*uint16)(unsafe.Add(a, uint64(aE))))
	bk = ex&3999 | ip<<(uint(ew)%32)&-4096
	goto cu
cs:
	ez = ey
	goto ct
cv:
	gC = b + 1383
	iq = int32(*(*uint8)(unsafe.Add(a, uint64(gC))))
	ir = int32(*(*uint8)(unsafe.Add(a, uint64(l2+234))))
	is = iq&253 | ir<<1
	*(*uint8)(unsafe.Add(a, uint64(gC))) = uint8(is)
	it = *(*int32)(unsafe.Add(a, uint64(l2+116)))
	*(*int32)(unsafe.Add(a, uint64(b+1704))) = it
	if !guarded && m.MemSize.Load() < uint64(_consts[142]) {
		panic(oob{})
	}
	iu = *(*int32)(unsafe.Add(a, _consts[143]))
	if iu != 0 {
		goto cE
	}
cF:
	ml = *(*int64)(unsafe.Add(a, _consts[144]))
	eC = base.I32_wrap_i64(ml)
	c1 = 32
	goto cw
cE:
	gD = 0
	m.StepsLeft = c - 1
	Fn427(m, 194201, 1172, gD, gD)
	a = m.M
	c = m.StepsLeft
	goto cF
cx:
	if !guarded && uint64(b+2184)|(m.MemSize.Load()-uint64(b+2184+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(b+2184))) = uint16(eD)
	iy = *(*int32)(unsafe.Add(a, uint64(l2+244)))
	*(*int32)(unsafe.Add(a, uint64(b+2156))) = iy
	gF = *(*int64)(unsafe.Add(a, uint64(l2+224)))
	iz = int32(*(*uint8)(unsafe.Add(a, uint64(b+1383))))
	if iz&2 != 0 {
		goto cG
	}
	gH = b + 2152
	mo = base.I64_div_u_s(gF, int64(1000))
	*(*uint32)(unsafe.Add(a, uint64(gH))) = uint32(mo)
	m.StepsLeft = c - 1
	mp = Fn1964(m)
	a = m.M
	c = m.StepsLeft
	mq = base.I64_div_u_s(mp, int64(1000000))
	iC = *(*int32)(unsafe.Add(a, uint64(gH)))
	eE = base.I32_wrap_i64(mq) - iC
cH:
	iD = 1
	if !guarded && uint64(b+2186)|(m.MemSize.Load()-uint64(b+2186+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(b+2186))) = uint16(iD)
	if !guarded && uint64(b+2188)|(m.MemSize.Load()-uint64(b+2188+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+2188))) = eE
	iE = int32(*(*uint16)(unsafe.Add(a, uint64(b+1380))))
	c2 = iE
	goto cy
cG:
	gG = b + 2152
	*(*uint32)(unsafe.Add(a, uint64(gG))) = uint32(gF)
	m.StepsLeft = c - 1
	mm = Fn1964(m)
	a = m.M
	c = m.StepsLeft
	mn = base.I64_div_u_s(mm, int64(1000))
	iA = *(*int32)(unsafe.Add(a, uint64(gG)))
	iB = base.I32_div_u_s(base.I32_wrap_i64(mn)-iA, int32(1000))
	eE = iB
	goto cH
cz:
	iG = eF - c2
	*(*uint16)(unsafe.Add(a, uint64(b+1188))) = uint16(iG)
	goto cA
cB:
	gI = b + 1616
	iJ = int32(*(*uint8)(unsafe.Add(a, uint64(gI))))
	eG = iJ & -18
	iK = eG | 16
	*(*uint8)(unsafe.Add(a, uint64(gI))) = uint8(iK)
	gJ = b + 1857
	iL = int32(*(*uint16)(unsafe.Add(a, uint64(gJ))))
	V = l2 + 270
	if !guarded && uint64(V)|(m.MemSize.Load()-uint64(V+2)) >= 1<<48 {
		panic(oob{})
	}
	iM = int32(*(*uint16)(unsafe.Add(a, uint64(V))))
	iN = iL&65511 | iM<<3&24
	*(*uint16)(unsafe.Add(a, uint64(gJ))) = uint16(iN)
	bU = *(*int64)(unsafe.Add(a, uint64(l1+192)))
	bV = int64(*(*uint16)(unsafe.Add(a, uint64(l1+170))))
	if guarded && uint64(bU+bV+12) >= m.MaxMem || !guarded && uint64(bU+bV+12)|(m.MemSize.Load()-uint64(bU+bV+12+2)) >= 1<<48 {
		panic(oob{})
	}
	eH = int32(*(*uint16)(unsafe.Add(a, uint64(bU+bV+12))))
	ar = (eH<<2 | int32(uint32(eH)>>14)) & 7
	switch ar {
	case 0:
		goto cI
	case 1, 5, 7:
		goto a
	default:
	}
	if guarded && uint64(l1+40) >= m.MaxMem || !guarded && uint64(l1+40)|(m.MemSize.Load()-uint64(l1+40+4)) >= 1<<48 {
		panic(oob{})
	}
	iR = *(*int32)(unsafe.Add(a, uint64(l1+40)))
	iS = *(*int32)(unsafe.Add(a, uint64(l1+44)))
	if iR != iS {
		goto a
	}
	iT = int32(*(*uint8)(unsafe.Add(a, uint64(l1+54))))
	if iT != 0 {
		goto a
	}
	iU = int32(*(*uint16)(unsafe.Add(a, uint64(V))))
	if guarded && uint64(base.I64_extend_i32_u(ar)<<2+940960) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(ar)<<2+940960)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(ar)<<2+940960+4)) >= 1<<48 {
		panic(oob{})
	}
	c3 = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(ar)<<2+940960)))
	if guarded && uint64(b+48) >= m.MaxMem || !guarded && uint64(b+48)|(m.MemSize.Load()-uint64(b+48+8)) >= 1<<48 {
		panic(oob{})
	}
	bW = *(*int64)(unsafe.Add(a, uint64(b+48)))
	if guarded && uint64(bW+1487) >= m.MaxMem || !guarded && uint64(bW+1487)|(m.MemSize.Load()-uint64(bW+1487+1)) >= 1<<48 {
		panic(oob{})
	}
	iV = int32(*(*uint8)(unsafe.Add(a, uint64(bW+1487))))
	if iV == 0 {
		goto q
	}
	eI = iU & 3
	if eI == c3&255 {
		goto q
	}
	eJ = 1
	if c3&255 != 0 {
		goto cJ
	}
	eK = 0
cK:
	if eK != 0 {
		goto q
	}
	gL = b + 1862
	iW = int32(*(*uint8)(unsafe.Add(a, uint64(gL))))
	iX = iW | 2
	*(*uint8)(unsafe.Add(a, uint64(gL))) = uint8(iX)
a:
	dN = b + 1862
	iZ = int32(*(*uint16)(unsafe.Add(a, uint64(V))))
	i0 = int32(*(*uint8)(unsafe.Add(a, uint64(dN))))
	c4 = int32(uint32(iZ)>>4)&48 | i0&-49
	*(*uint8)(unsafe.Add(a, uint64(dN))) = uint8(c4)
	eL = int32(*(*uint16)(unsafe.Add(a, uint64(V))))
	if eL&16 != 0 {
		goto cL
	}
	c5 = eL
	eN = c4
cM:
	if c5&32 != 0 {
		goto cN
	}
	eO = c5
cO:
	gN = b + 1619
	eP = int32(*(*uint8)(unsafe.Add(a, uint64(gN))))
	bl = eO<<4&-64 | eP&15 | 16
	*(*uint8)(unsafe.Add(a, uint64(gN))) = uint8(bl)
	if guarded && uint64(l1+55) >= m.MaxMem || !guarded && uint64(l1+55)|(m.MemSize.Load()-uint64(l1+55+1)) >= 1<<48 {
		panic(oob{})
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint64(l1+55))))
	C = i4 & 3
	if C == 0 {
		bm = bl
		goto V
	}
	if !guarded && uint64(l1+200)|(m.MemSize.Load()-uint64(l1+200+8)) >= 1<<48 {
		panic(oob{})
	}
	bX = *(*int64)(unsafe.Add(a, uint64(l1+200)))
	if guarded && uint64(bX+12) >= m.MaxMem || !guarded && uint64(bX+12)|(m.MemSize.Load()-uint64(bX+12+2)) >= 1<<48 {
		panic(oob{})
	}
	i5 = int32(*(*uint16)(unsafe.Add(a, uint64(bX+12))))
	eQ = *(*int32)(unsafe.Add(a, uint64(l1+112)))
	bY = *(*int64)(unsafe.Add(a, uint64(l1+192)))
	bZ = int64(*(*uint32)(unsafe.Add(a, uint64(l1+184))))
	if guarded && uint64(bY+bZ+6) >= m.MaxMem || !guarded && uint64(bY+bZ+6)|(m.MemSize.Load()-uint64(bY+bZ+6+2)) >= 1<<48 {
		panic(oob{})
	}
	eR = int32(*(*uint16)(unsafe.Add(a, uint64(bY+bZ+6))))
	i6 = eG | 24
	*(*uint8)(unsafe.Add(a, uint64(b+1616))) = uint8(i6)
	dO = b + 1668
	eS = 1
	if uint32(eR) <= uint32(eS) {
		goto cP
	}
	eT = eR
cQ:
	if C == 3 {
		goto cR
	}
	c6 = 0
cS:
	i7 = *(*int32)(unsafe.Add(a, uint64(dO)))
	*(*int32)(unsafe.Add(a, uint64(dO))) = c6 + i7
	gO = b + 1617
	c7 = 15
	eU = int32(*(*uint16)(unsafe.Add(a, uint64(gO))))
	eV = c6 + int32(uint32(eU)>>8)&c7
	if uint32(c7) <= uint32(eV) {
		goto cT
	}
	eW = eV
cU:
	i8 = eW<<8 | eU&61695
	*(*uint16)(unsafe.Add(a, uint64(gO))) = uint16(i8)
	eX = int32(uint32(i5)>>2) & 60
	if eQ == eX {
		bm = bl
		goto V
	}
	aG = dO + base.I64_extend_i32_u(C)<<2
	if guarded && uint64(aG) >= m.MaxMem || !guarded && uint64(aG)|(m.MemSize.Load()-uint64(aG+4)) >= 1<<48 {
		panic(oob{})
	}
	i9 = *(*int32)(unsafe.Add(a, uint64(aG)))
	*(*int32)(unsafe.Add(a, uint64(aG))) = i9 + (eQ - eX)
	c8 = 3
	eY = eP & c8
	eZ = int32(base.Ui32(int32(131841))>>(uint((C-1)&255<<(uint(c8)%32))%32)) & c8
	if uint32(eZ) < uint32(eY) {
		goto cV
	}
	e0 = eZ
cW:
	e1 = bl&-36 | e0
	*(*uint8)(unsafe.Add(a, uint64(b+1619))) = uint8(e1)
	bm = e1
V:
	e2 = int32(uint32(bm&192) >> 6)
	if base.B2i32(e2 == C)&base.B2i32(C != 3) != 0 {
		goto p
	}
	if C != e2 {
		goto cX
	}
cY:
	jc = bm&15 | C<<6 | 32
	*(*uint8)(unsafe.Add(a, uint64(b+1619))) = uint8(jc)
	goto p
cI:
	if guarded && uint64(l1+54) >= m.MaxMem || !guarded && uint64(l1+54)|(m.MemSize.Load()-uint64(l1+54+1)) >= 1<<48 {
		panic(oob{})
	}
	iO = int32(*(*uint8)(unsafe.Add(a, uint64(l1+54))))
	if iO != 0 {
		goto a
	}
	gK = b + 1862
	iP = int32(*(*uint8)(unsafe.Add(a, uint64(gK))))
	iQ = iP | 10
	*(*uint8)(unsafe.Add(a, uint64(gK))) = uint8(iQ)
	goto a
q:
	if c3 != 3 {
		goto a
	}
	gM = b + 1476
	iY = *(*int32)(unsafe.Add(a, uint64(gM)))
	if iY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint64(gM))) = 1
	goto a
cJ:
	eK = base.B2i32(uint32(eI-eJ) <= uint32(eJ))
	goto cK
cL:
	eM = c4 | 1
	*(*uint8)(unsafe.Add(a, uint64(dN))) = uint8(eM)
	i1 = int32(*(*uint16)(unsafe.Add(a, uint64(l2+270))))
	c5 = i1
	eN = eM
	goto cM
cN:
	i2 = eN | 2
	*(*uint8)(unsafe.Add(a, uint64(b+1862))) = uint8(i2)
	i3 = int32(*(*uint8)(unsafe.Add(a, uint64(l2+270))))
	eO = i3
	goto cO
cP:
	eT = eS
	goto cQ
cR:
	c6 = eT
	goto cS
cT:
	eW = c7
	goto cU
cV:
	e0 = eY
	goto cW
cX:
	gP = b + 1176
	ja = int32(*(*uint8)(unsafe.Add(a, uint64(gP))))
	jb = ja | 16
	*(*uint8)(unsafe.Add(a, uint64(gP))) = uint8(jb)
	goto cY
U:
	gR = b + 1616
	jh = int32(*(*uint8)(unsafe.Add(a, uint64(gR))))
	ji = jh & 238
	*(*uint8)(unsafe.Add(a, uint64(gR))) = uint8(ji)
	goto p
aX:
	c9 = *(*int32)(unsafe.Add(a, uint64(W)))
	if 3221225471 < uint32(c9) {
		da = -536870912
		goto W
	}
	if 0 <= c9 {
		goto cZ
	}
	e4 = -1610612736
	if !guarded && m.MemSize.Load() < uint64(_consts[158]) {
		panic(oob{})
	}
	jn = int32(*(*uint8)(unsafe.Add(a, _consts[159])))
	if jn != 0 {
		da = e4
		goto W
	}
	jo = 1
	*(*uint8)(unsafe.Add(a, _consts[159])) = uint8(jo)
	m.StepsLeft = c - 1
	Fn427(m, 514056, 214, 514069, 0)
	a = m.M
	c = m.StepsLeft
	da = e4
W:
	*(*int32)(unsafe.Add(a, uint64(W))) = da
cZ:
	if base.B2i32(uint32(c9) < 3221225472) == 0 {
		goto H
	}
	goto aY
aZ:
	if guarded && uint64(aJ+148) >= m.MaxMem || !guarded && uint64(aJ+148)|(m.MemSize.Load()-uint64(aJ+148+4)) >= 1<<48 {
		panic(oob{})
	}
	e5 = *(*int32)(unsafe.Add(a, uint64(aJ+148)))
	if e5 != 0 {
		e6 = e5
		goto a1
	}
	goto a0
a2:
	if guarded && uint64(X+24) >= m.MaxMem || !guarded && uint64(X+24)|(m.MemSize.Load()-uint64(X+24+1)) >= 1<<48 {
		panic(oob{})
	}
	ju = int32(*(*uint8)(unsafe.Add(a, uint64(X+24))))
	*(*uint16)(unsafe.Add(a, uint64(b9))) = uint16(ju)
	goto a3
a4:
	if !guarded && uint64(l2+268)|(m.MemSize.Load()-uint64(l2+268+1)) >= 1<<48 {
		panic(oob{})
	}
	jx = int32(*(*uint8)(unsafe.Add(a, uint64(l2+268))))
	jy = jx & 252
	*(*uint8)(unsafe.Add(a, uint64(b+748))) = uint8(jy)
	goto a5
a6:
	mw = m.G0
	Y = mw - 16
	m.G0 = Y
	s = *(*int64)(unsafe.Add(a, uint64(l2+208)))
	if guarded && uint64(l2+48) >= m.MaxMem || !guarded && uint64(l2+48)|(m.MemSize.Load()-uint64(l2+48+8)) >= 1<<48 {
		panic(oob{})
	}
	aK = *(*int64)(unsafe.Add(a, uint64(l2+48)))
	if guarded && uint64(l2+20) >= m.MaxMem || !guarded && uint64(l2+20)|(m.MemSize.Load()-uint64(l2+20+4)) >= 1<<48 {
		panic(oob{})
	}
	jz = *(*int32)(unsafe.Add(a, uint64(l2+20)))
	jA = *(*int32)(unsafe.Add(a, uint64(l2+204)))
	if !guarded && uint64(l0+748)|(m.MemSize.Load()-uint64(l0+748+1)) >= 1<<48 {
		panic(oob{})
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint64(l0+748))))
	if guarded && uint64(l0 - -64) >= m.MaxMem || !guarded && uint64(l0 - -64)|(m.MemSize.Load()-uint64(l0 - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	mx = *(*int64)(unsafe.Add(a, uint64(l0 - -64)))
	gV = 0
	jC = int32(*(*uint16)(unsafe.Add(a, uint64(l0+492))))
	gW = l0 + 720
	my = *(*int64)(unsafe.Add(a, uint64(gW)))
	if my&32768 == gV {
		goto c0
	}
c1:
	e7 = 1
c2:
	if mx&8192 == gV {
		goto c3
	}
	e8 = -3
c4:
	dR = b + 848
	jD = jB & -4
	if guarded && uint64(l2+4) >= m.MaxMem || !guarded && uint64(l2+4)|(m.MemSize.Load()-uint64(l2+4+4)) >= 1<<48 {
		panic(oob{})
	}
	jE = *(*int32)(unsafe.Add(a, uint64(l2+4)))
	jF = int32(*(*uint16)(unsafe.Add(a, uint64(l2+12))))
	e9 = int32(*(*uint16)(unsafe.Add(a, uint64(l2+14))))
	jG = base.B2i32(s == 0)
	if s == 0 {
		goto c5
	}
	if guarded && uint64(s+25) >= m.MaxMem || !guarded && uint64(s+25)|(m.MemSize.Load()-uint64(s+25+1)) >= 1<<48 {
		panic(oob{})
	}
	jH = int32(*(*uint8)(unsafe.Add(a, uint64(s+25))))
	if jH != 0 {
		goto c6
	}
	gX = l2
c7:
	aL = gX
c8:
	if guarded && uint64(aL) >= m.MaxMem || !guarded && uint64(aL)|(m.MemSize.Load()-uint64(aL+4)) >= 1<<48 {
		panic(oob{})
	}
	jI = *(*int32)(unsafe.Add(a, uint64(aL)))
	fa = *(*int32)(unsafe.Add(a, uint64(l0+488)))
	if guarded && uint64(Y) >= m.MaxMem || !guarded && uint64(Y)|(m.MemSize.Load()-uint64(Y+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(Y)+12)) = fa
	I = 0
	*(*int64)(unsafe.Add(a, uint64(b+880))) = I
	fb = 0
	*(*int32)(unsafe.Add(a, uint64(b+868))) = fb
	*(*uint8)(unsafe.Add(a, uint64(b+867))) = uint8(e7)
	*(*uint8)(unsafe.Add(a, uint64(b+866))) = uint8(jC)
	*(*uint8)(unsafe.Add(a, uint64(b+865))) = uint8(e8)
	*(*uint8)(unsafe.Add(a, uint64(b+864))) = uint8(jD)
	*(*int32)(unsafe.Add(a, uint64(b+860))) = jA
	gY = b + 852
	*(*int64)(unsafe.Add(a, uint64(gY))) = 1
	*(*int32)(unsafe.Add(a, uint64(b+848))) = jz
	*(*int32)(unsafe.Add(a, uint64(b+892))) = jI
	*(*int32)(unsafe.Add(a, uint64(b+872))) = fa
	fc = 8
	jJ = e9<<(uint(fc)%32) | int32(uint32(e9)>>(uint(fc)%32))
	*(*uint16)(unsafe.Add(a, uint64(b+898))) = uint16(jJ)
	*(*uint16)(unsafe.Add(a, uint64(b+896))) = uint16(jF)
	*(*int32)(unsafe.Add(a, uint64(b+888))) = jE
	*(*int32)(unsafe.Add(a, uint64(b+876))) = fb
	m.StepsLeft = c - 1
	Fn8037(m, l2, dR)
	a = m.M
	c = m.StepsLeft
	mA = m.G0
	t = mA - 48
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint64(gY))) = 1
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(t)+40)) = I
	*(*int64)(unsafe.Add(a, uint64(t)+32)) = I
	*(*int64)(unsafe.Add(a, uint64(t)+24)) = I
	*(*int64)(unsafe.Add(a, uint64(t)+16)) = I
	*(*int64)(unsafe.Add(a, uint64(t)+8)) = I
	*(*int64)(unsafe.Add(a, uint64(t))) = I
	m.StepsLeft = c - 1
	f = Fn13943(m, aK, dR, t)
	a = m.M
	c = m.StepsLeft
	if 18446744073709547520 < uint64(f) {
		goto X
	}
	jK = int32(*(*uint8)(unsafe.Add(a, uint64(b+866))))
	if jK == 0 {
		goto X
	}
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	cb = *(*int64)(unsafe.Add(a, uint64(f)))
	if guarded && uint64(cb+208) >= m.MaxMem || !guarded && uint64(cb+208)|(m.MemSize.Load()-uint64(cb+208+4)) >= 1<<48 {
		panic(oob{})
	}
	jL = *(*int32)(unsafe.Add(a, uint64(cb+208)))
	*(*int32)(unsafe.Add(a, uint64(dR))) = jL
X:
	m.G0 = t + 48
	if uint64(f) <= 18446744073709547520 {
		goto c9
	}
da:
	if guarded && uint64(aK+784) >= m.MaxMem || !guarded && uint64(aK+784)|(m.MemSize.Load()-uint64(aK+784+8)) >= 1<<48 {
		panic(oob{})
	}
	mI = *(*int64)(unsafe.Add(a, uint64(aK+784)))
	cd = m.G1
	if guarded && uint64(cd+12) >= m.MaxMem || !guarded && uint64(cd+12)|(m.MemSize.Load()-uint64(cd+12+4)) >= 1<<48 {
		panic(oob{})
	}
	ce = int64(*(*uint32)(unsafe.Add(a, uint64(cd+12))))
	if guarded && uint64(ce<<3+12018992) >= m.MaxMem || !guarded && uint64(ce<<3+12018992)|(m.MemSize.Load()-uint64(ce<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	mJ = *(*int64)(unsafe.Add(a, uint64(ce<<3+12018992)))
	aQ = mI + mJ + 160
	if guarded && uint64(aQ) >= m.MaxMem || !guarded && uint64(aQ)|(m.MemSize.Load()-uint64(aQ+8)) >= 1<<48 {
		panic(oob{})
	}
	mK = *(*int64)(unsafe.Add(a, uint64(aQ)))
	*(*int64)(unsafe.Add(a, uint64(aQ))) = mK + 1
	aR = I
r:
	m.G0 = Y + 16
	if aR == 0 {
		goto B
	}
	j = aR
	goto a7
c0:
	mz = *(*int64)(unsafe.Add(a, uint64(gW)))
	if mz&4096 == 0 {
		e7 = 0
		goto c2
	}
	goto c1
c3:
	e8 = 0
	goto c4
c5:
	aL = l2
	goto c8
c6:
	gX = s + 16
	goto c7
c9:
	if s == 0 {
		goto db
	}
	if guarded && uint64(s+28) >= m.MaxMem || !guarded && uint64(s+28)|(m.MemSize.Load()-uint64(s+28+1)) >= 1<<48 {
		panic(oob{})
	}
	jM = int32(*(*uint8)(unsafe.Add(a, uint64(s+28))))
	if jM&1 == 0 {
		goto dc
	}
	if guarded && uint64(f+147) >= m.MaxMem || !guarded && uint64(f+147)|(m.MemSize.Load()-uint64(f+147+1)) >= 1<<48 {
		panic(oob{})
	}
	jN = int32(*(*uint8)(unsafe.Add(a, uint64(f+147))))
	if jN == 0 {
		goto dd
	}
	if f == 0 {
		goto s
	}
	aM = f - -64
	fd = 1
	if guarded && uint64(aM) >= m.MaxMem || !guarded && uint64(aM)|(m.MemSize.Load()-uint64(aM+4)) >= 1<<48 {
		panic(oob{})
	}
	jO = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(aM))), base.Ui32(fd)))
	fe = jO - fd
	if 0 <= fe {
		goto s
	}
	m.StepsLeft = c - 1
	jP = Fn8765(m, aM, fe)
	a = m.M
	c = m.StepsLeft
	if jP == 0 {
		goto s
	}
	if guarded && uint64(f+56) >= m.MaxMem || !guarded && uint64(f+56)|(m.MemSize.Load()-uint64(f+56+2)) >= 1<<48 {
		panic(oob{})
	}
	db = int32(*(*uint16)(unsafe.Add(a, uint64(f+56))))
	if db&128 == 0 {
		de = db
		goto Y
	}
	jQ = *(*int32)(unsafe.Add(a, uint64(f+136)))
	if jQ != 0 {
		de = db
		goto Y
	}
	gZ = 0
	cc = f + 216
	if !guarded && uint64(cc)|(m.MemSize.Load()-uint64(cc+8)) >= 1<<48 {
		panic(oob{})
	}
	mB = *(*int64)(unsafe.Add(a, uint64(cc)))
	if mB == gZ {
		goto Z
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[129]) {
		panic(oob{})
	}
	mC = *(*int64)(unsafe.Add(a, _consts[5]))
	if !guarded && uint64(f+224)|(m.MemSize.Load()-uint64(f+224+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f+224))) = mC
	g0 = gZ
de:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	mD = int64(*(*uint16)(unsafe.Add(a, _consts[130])))
	Z = mD & (int64(-1) << (uint(g0) % 64))
	if Z == 0 {
		goto Z
	}
	jR = base.B2i32(Z&255 == 0)
	if Z&255 == 0 {
		goto df
	}
	aa = Z
dg:
	jS = base.B2i32(aa&15 == 0)
	if aa&15 == 0 {
		goto dh
	}
	ab = aa
di:
	jT = base.B2i32(ab&3 == 0)
	if ab&3 == 0 {
		goto dj
	}
	g1 = ab
dk:
	if Z&255 == 0 {
		goto dl
	}
	dc = 0
dm:
	if aa&15 == 0 {
		goto dn
	}
	dd = dc
do:
	if ab&3 == 0 {
		goto dp
	}
	ff = dd
dq:
	fg = base.I32_wrap_i64(g1)&1 | ff ^ 1
	aN = base.I64_extend_i32_u(fg)
	if guarded && uint64(aN<<3+12018992) >= m.MaxMem || !guarded && uint64(aN<<3+12018992)|(m.MemSize.Load()-uint64(aN<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	mE = *(*int64)(unsafe.Add(a, uint64(aN<<3+12018992)))
	mF = *(*int64)(unsafe.Add(a, uint64(cc)))
	aO = mE + mF
	if guarded && uint64(aO+16) >= m.MaxMem || !guarded && uint64(aO+16)|(m.MemSize.Load()-uint64(aO+16+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aO+16))) = 0
	aP = aO + 8
	if guarded && uint64(aP) >= m.MaxMem || !guarded && uint64(aP)|(m.MemSize.Load()-uint64(aP+8)) >= 1<<48 {
		panic(oob{})
	}
	mG = *(*int64)(unsafe.Add(a, uint64(aP)))
	*(*int64)(unsafe.Add(a, uint64(aP))) = 0
	m.StepsLeft = c - 1
	Fn12418(m, mG)
	a = m.M
	c = m.StepsLeft
	if uint32(fg) < 15 {
		g0 = aN + 1
		goto de
	}
Z:
	jU = int32(*(*uint16)(unsafe.Add(a, uint64(f+56))))
	de = jU
Y:
	if de&8 == 0 {
		goto dr
	}
ds:
	m.StepsLeft = c - 1
	Fn1759(m, f+80, 6198)
	a = m.M
	c = m.StepsLeft
s:
	goto da
db:
	aR = f
	goto r
dc:
	aR = f
	goto r
dd:
	aR = f
	goto r
df:
	aa = int64(uint64(Z) >> 8)
	goto dg
dh:
	ab = int64(uint64(aa) >> 4)
	goto di
dj:
	g1 = int64(uint64(ab) >> 2)
	goto dk
dl:
	dc = 8
	goto dm
dn:
	dd = dc | 4
	goto do
dp:
	ff = dd | 2
	goto dq
dr:
	if guarded && uint64(f+8) >= m.MaxMem || !guarded && uint64(f+8)|(m.MemSize.Load()-uint64(f+8+8)) >= 1<<48 {
		panic(oob{})
	}
	mH = *(*int64)(unsafe.Add(a, uint64(f+8)))
	m.StepsLeft = c - 1
	Fn8896(m, mH+128, -1, 32)
	a = m.M
	c = m.StepsLeft
	goto ds
a8:
	g3 = ac | 61205184512
	*(*int64)(unsafe.Add(a, uint64(b+504))) = g3
	dS = g3
	goto a9
ba:
	g4 = dS & -68719411201
	*(*int64)(unsafe.Add(a, uint64(b+504))) = g4
	ch = g4
	goto bb
bc:
	*(*int64)(unsafe.Add(a, uint64(b+504))) = ch & -68719411201
	dh = df
	goto I
bd:
	bn = dg
	goto k
be:
	fi = 65536
	goto bf
bg:
	fl = fj
	goto bh
bi:
	aT = 2299208
dt:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if guarded && uint64(aT) >= m.MaxMem || !guarded && uint64(aT)|(m.MemSize.Load()-uint64(aT+8)) >= 1<<48 {
		panic(oob{})
	}
	J = *(*int64)(unsafe.Add(a, uint64(aT)))
	if J == 2299208 {
		goto du
	}
	if guarded && uint64(J+16) >= m.MaxMem || !guarded && uint64(J+16)|(m.MemSize.Load()-uint64(J+16+4)) >= 1<<48 {
		panic(oob{})
	}
	j6 = *(*int32)(unsafe.Add(a, uint64(J+16)))
	if j6 != fm {
		aT = J
		goto dt
	}
	dT = J - 120
dv:
	if dT != 0 {
		goto dw
	}
	goto bj
du:
	dT = 0
	goto dv
dw:
	cj = *(*int64)(unsafe.Add(a, uint64(j+16)))
	if guarded && uint64(cj&-4) >= m.MaxMem || !guarded && uint64(cj&-4)|(m.MemSize.Load()-uint64(cj&-4+4)) >= 1<<48 {
		panic(oob{})
	}
	j7 = *(*int32)(unsafe.Add(a, uint64(cj&-4)))
	*(*int64)(unsafe.Add(a, uint64(b+1128))) = dT
	g6 = b + 1168
	j8 = int32(*(*uint8)(unsafe.Add(a, uint64(g6))))
	j9 = int32(uint32(j7)>>9)&128 | j8&127
	*(*uint8)(unsafe.Add(a, uint64(g6))) = uint8(j9)
	goto l
bk:
	g8 = b + 748
	kc = int32(*(*uint8)(unsafe.Add(a, uint64(g8))))
	cl = *(*int64)(unsafe.Add(a, uint64(g7)))
	if guarded && uint64(cl+140) >= m.MaxMem || !guarded && uint64(cl+140)|(m.MemSize.Load()-uint64(cl+140+4)) >= 1<<48 {
		panic(oob{})
	}
	kd = *(*int32)(unsafe.Add(a, uint64(cl+140)))
	if kd&8 != 0 {
		goto dx
	}
	fn = 2
dy:
	ke = kc&252 | fn
	*(*uint8)(unsafe.Add(a, uint64(g8))) = uint8(ke)
	goto l
dx:
	fn = 1
	goto dy
bl:
	*(*int32)(unsafe.Add(a, uint64(cn))) = bo
	goto bm
bn:
	fs = bq
	goto bo
bp:
	fu = ft
	goto bq
br:
	fw = fv
	goto bs
bt:
	fx = fs
	goto bu
bv:
	br = fx
	goto bw
bx:
	kk = *(*int32)(unsafe.Add(a, uint64(b+1196)))
	kl = int32(*(*uint16)(unsafe.Add(a, uint64(aV))))
	fy = kk - kl - 20
	if fy < bp {
		goto dz
	}
	fz = bp
dA:
	fA = fz - fo
	fB = *(*int32)(unsafe.Add(a, uint64(aW)))
	if fB < fA {
		goto dB
	}
	fC = fB
dC:
	fD = fC - di + 20
	if br < fD {
		goto dD
	}
	fE = fD
dE:
	fF = fE
	goto by
dz:
	fz = fy
	goto dA
dB:
	fC = fA
	goto dC
dD:
	fE = br
	goto dE
bz:
	cp = *(*int64)(unsafe.Add(a, uint64(ha)))
	if guarded && uint64(cp+24) >= m.MaxMem || !guarded && uint64(cp+24)|(m.MemSize.Load()-uint64(cp+24+8)) >= 1<<48 {
		panic(oob{})
	}
	mQ = *(*int64)(unsafe.Add(a, uint64(cp+24)))
	m.StepsLeft = c - 1
	km = m.T0[mQ].(func(*base.Module, int64) int32)(m, j)
	a = m.M
	c = m.StepsLeft
	dk = km
	goto bA
bB:
	dm = fH
	goto bC
bD:
	fJ = dl
	goto bE
bF:
	fK = fJ
	goto bG
bH:
	dn = fL
	goto bI
bJ:
	do = dn
	goto bK
bL:
	dp = 88
	goto bM
bN:
	fO = 536
	goto bO
dF:
	if guarded && uint64(K+12) >= m.MaxMem || !guarded && uint64(K+12)|(m.MemSize.Load()-uint64(K+12+2)) >= 1<<48 {
		panic(oob{})
	}
	fU = int32(*(*uint16)(unsafe.Add(a, uint64(K+12))))
	ku = base.B2i32(fU == D)
	if ku == 0 {
		goto dG
	}
	if guarded && uint64(ae+16) >= m.MaxMem || !guarded && uint64(ae+16)|(m.MemSize.Load()-uint64(ae+16+4)) >= 1<<48 {
		panic(oob{})
	}
	kB = *(*int32)(unsafe.Add(a, uint64(ae+16)))
	kC = *(*int32)(unsafe.Add(a, uint64(b+4)))
	if kB == kC {
		cu = ae
		dX = K
		goto aa
	}
	hg = K
dH:
	d = hg
	dv = 0
ab:
	N = i + 8
	if guarded && uint64(N) >= m.MaxMem || !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+8)) >= 1<<48 {
		panic(oob{})
	}
	hh = *(*int64)(unsafe.Add(a, uint64(N)))
	if hh == 0 {
		goto t
	}
	hi = hh - 24
	if hi == 0 {
		goto t
	}
	n = hi
dI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+8)) >= 1<<48 {
		panic(oob{})
	}
	mZ = *(*int64)(unsafe.Add(a, uint64(n)))
	if mZ != u {
		goto u
	}
	if !guarded && uint64(n+12)|(m.MemSize.Load()-uint64(n+12+2)) >= 1<<48 {
		panic(oob{})
	}
	kD = int32(*(*uint16)(unsafe.Add(a, uint64(n+12))))
	if kD != D {
		goto u
	}
	kE = *(*int32)(unsafe.Add(a, uint64(n+8)))
	if kE != 0 {
		goto u
	}
	if !guarded && uint64(n+16)|(m.MemSize.Load()-uint64(n+16+4)) >= 1<<48 {
		panic(oob{})
	}
	kF = *(*int32)(unsafe.Add(a, uint64(n+16)))
	kG = *(*int32)(unsafe.Add(a, uint64(b+4)))
	if kF == kG {
		k = n
		goto dJ
	}
u:
	if !guarded && uint64(n+24)|(m.MemSize.Load()-uint64(n+24+8)) >= 1<<48 {
		panic(oob{})
	}
	hj = *(*int64)(unsafe.Add(a, uint64(n+24)))
	if hj == 0 {
		goto t
	}
	hk = hj - 24
	if hk != 0 {
		n = hk
		goto dI
	}
t:
	m0 = *(*int64)(unsafe.Add(a, uint64(l+40)))
	m.StepsLeft = c - 1
	g = Fn3490(m, m0, 2080)
	a = m.M
	c = m.StepsLeft
	if g == 0 {
		goto dK
	}
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g))) = u
	O = 8
	if guarded && uint64(d+O) >= m.MaxMem || !guarded && uint64(d+O)|(m.MemSize.Load()-uint64(d+O+4)) >= 1<<48 {
		panic(oob{})
	}
	kH = *(*int32)(unsafe.Add(a, uint64(d+O)))
	if !guarded && uint64(g+O)|(m.MemSize.Load()-uint64(g+O+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(g+O))) = kH
	cq = 12
	if !guarded && uint64(d+cq)|(m.MemSize.Load()-uint64(d+cq+2)) >= 1<<48 {
		panic(oob{})
	}
	kI = int32(*(*uint16)(unsafe.Add(a, uint64(d+cq))))
	kJ = 0
	if guarded && uint64(g - -64) >= m.MaxMem || !guarded && uint64(g - -64)|(m.MemSize.Load()-uint64(g - -64 + 2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(g - -64))) = uint16(kJ)
	kK = *(*int32)(unsafe.Add(a, uint64(b+4)))
	if !guarded && uint64(g+16)|(m.MemSize.Load()-uint64(g+16+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(g+16))) = kK
	*(*uint16)(unsafe.Add(a, uint64(g+cq))) = uint16(kI)
	hl = 0
	if !guarded && uint64(g+56)|(m.MemSize.Load()-uint64(g+56+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+56))) = hl
	dV = g + 24
	ag = *(*int64)(unsafe.Add(a, uint64(N)))
	*(*int64)(unsafe.Add(a, uint64(dV))) = ag
	if ag != hl {
		goto dL
	}
dM:
	*(*int64)(unsafe.Add(a, uint64(N))) = dV
	*(*int64)(unsafe.Add(a, uint64(g+32))) = N
	dW = g + 40
	aY = d + 48
	if !guarded && uint64(aY)|(m.MemSize.Load()-uint64(aY+8)) >= 1<<48 {
		panic(oob{})
	}
	ah = *(*int64)(unsafe.Add(a, uint64(aY)))
	*(*int64)(unsafe.Add(a, uint64(dW))) = ah
	if ah != 0 {
		goto dN
	}
dO:
	*(*int64)(unsafe.Add(a, uint64(aY))) = dW
	*(*int64)(unsafe.Add(a, uint64(g+48))) = aY
	k = g
dJ:
	if fU == D {
		cu = k
		dX = d
		goto aa
	}
	m1 = m.G0
	v = m1 - 16
	fX = int32(*(*uint8)(unsafe.Add(a, uint64(b+19))))
	if fX&15 != 0 {
		goto dP
	}
	dw = 0
dQ:
	if guarded && uint64(k+40) >= m.MaxMem || !guarded && uint64(k+40)|(m.MemSize.Load()-uint64(k+40+8)) >= 1<<48 {
		panic(oob{})
	}
	m2 = *(*int64)(unsafe.Add(a, uint64(k+40)))
	if m2 != 0 {
		goto v
	}
	cr = 48
	if !guarded && uint64(k+cr)|(m.MemSize.Load()-uint64(k+cr+8)) >= 1<<48 {
		panic(oob{})
	}
	m3 = *(*int64)(unsafe.Add(a, uint64(k+cr)))
	if m3 != d+cr {
		goto v
	}
	if !guarded && uint64(k+56)|(m.MemSize.Load()-uint64(k+56+8)) >= 1<<48 {
		panic(oob{})
	}
	m4 = *(*int64)(unsafe.Add(a, uint64(k+56)))
	if m4 != 0 {
		goto v
	}
	if guarded && uint64(d+14) >= m.MaxMem || !guarded && uint64(d+14)|(m.MemSize.Load()-uint64(d+14+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+14))) = uint8(dw)
	hm = b + 19
	kM = int32(*(*uint8)(unsafe.Add(a, uint64(hm))))
	if kM&16 != 0 {
		goto dR
	}
	kU = 0
	if !guarded && uint64(d+15)|(m.MemSize.Load()-uint64(d+15+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+15))) = uint8(kU)
c:
	if guarded && uint64(d+14) >= m.MaxMem || !guarded && uint64(d+14)|(m.MemSize.Load()-uint64(d+14+1)) >= 1<<48 {
		panic(oob{})
	}
	ld = int32(*(*uint8)(unsafe.Add(a, uint64(d+14))))
	if guarded && uint64(k - -64) >= m.MaxMem || !guarded && uint64(k - -64)|(m.MemSize.Load()-uint64(k - -64 + 1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(k - -64))) = uint8(ld)
	if !guarded && uint64(d+15)|(m.MemSize.Load()-uint64(d+15+1)) >= 1<<48 {
		panic(oob{})
	}
	le = int32(*(*uint8)(unsafe.Add(a, uint64(d+15))))
	if !guarded && uint64(k+65)|(m.MemSize.Load()-uint64(k+65+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(k+65))) = uint8(le)
	cu = k
	dX = d
aa:
	*(*int64)(unsafe.Add(a, uint64(b+1016))) = cu
	*(*int64)(unsafe.Add(a, uint64(b+1008))) = dX
	*(*uint16)(unsafe.Add(a, uint64(b+14))) = uint16(D)
	dY = b + 24
	ai = cu + 56
	if guarded && uint64(ai) >= m.MaxMem || !guarded && uint64(ai)|(m.MemSize.Load()-uint64(ai+8)) >= 1<<48 {
		panic(oob{})
	}
	aj = *(*int64)(unsafe.Add(a, uint64(ai)))
	*(*int64)(unsafe.Add(a, uint64(dY))) = aj
	if aj != 0 {
		goto dS
	}
dT:
	*(*int64)(unsafe.Add(a, uint64(ai))) = dY
	*(*int64)(unsafe.Add(a, uint64(b+32))) = ai
	m6 = 0
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+2)) >= 1<<48 {
		panic(oob{})
	}
	lf = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(i)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[9]) {
		panic(oob{})
	}
	lg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[10]))))
	if lg != 0 {
		goto dU
	}
dV:
	m7 = 0
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+2)) >= 1<<48 {
		panic(oob{})
	}
	lh = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(h)), 65535, base.Ui32(int32(1))))
	li = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[10]))))
	if li != 0 {
		goto dW
	}
dX:
	bs = 0
	goto m
bP:
	ae = *(*int64)(unsafe.Add(a, uint64(l0+1016)))
	if ae != 0 {
		goto dF
	}
	goto bQ
bR:
	m.StepsLeft = c - 1
	Fn227(m, i)
	a = m.M
	c = m.StepsLeft
	goto bS
bT:
	m.StepsLeft = c - 1
	Fn227(m, h)
	a = m.M
	c = m.StepsLeft
	goto bU
dK:
	if dv == 0 {
		goto d
	}
	if guarded && uint64(d+48) >= m.MaxMem || !guarded && uint64(d+48)|(m.MemSize.Load()-uint64(d+48+8)) >= 1<<48 {
		panic(oob{})
	}
	hp = *(*int64)(unsafe.Add(a, uint64(d+48)))
	if hp == 0 {
		goto dY
	}
	if guarded && uint64(d+14) >= m.MaxMem || !guarded && uint64(d+14)|(m.MemSize.Load()-uint64(d+14+1)) >= 1<<48 {
		panic(oob{})
	}
	lj = int32(*(*uint8)(unsafe.Add(a, uint64(d+14))))
	if lj == 255 {
		goto dZ
	}
d0:
	hq = hp - 40
	if hq == 0 {
		goto ac
	}
	r = hq
d1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if guarded && uint64(r - -64) >= m.MaxMem || !guarded && uint64(r - -64)|(m.MemSize.Load()-uint64(r - -64 + 1)) >= 1<<48 {
		panic(oob{})
	}
	ll = int32(*(*uint8)(unsafe.Add(a, uint64(r - -64))))
	if ll != 255 {
		goto d
	}
	if guarded && uint64(r+65) >= m.MaxMem || !guarded && uint64(r+65)|(m.MemSize.Load()-uint64(r+65+1)) >= 1<<48 {
		panic(oob{})
	}
	lm = int32(*(*uint8)(unsafe.Add(a, uint64(r+65))))
	if lm != 255 {
		goto d
	}
	if guarded && uint64(r+40) >= m.MaxMem || !guarded && uint64(r+40)|(m.MemSize.Load()-uint64(r+40+8)) >= 1<<48 {
		panic(oob{})
	}
	hr = *(*int64)(unsafe.Add(a, uint64(r+40)))
	if hr == 0 {
		goto ac
	}
	hs = hr - 40
	if hs != 0 {
		r = hs
		goto d1
	}
ac:
	ln = 65535
	*(*uint16)(unsafe.Add(a, uint64(d+14))) = uint16(ln)
d:
	m8 = 0
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+2)) >= 1<<48 {
		panic(oob{})
	}
	lo = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(i)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[9]) {
		panic(oob{})
	}
	lp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[10]))))
	if lp != 0 {
		goto d2
	}
d3:
	m9 = 0
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+2)) >= 1<<48 {
		panic(oob{})
	}
	lq = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(h)), 65535, base.Ui32(int32(1))))
	lr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[10]))))
	if lr != 0 {
		goto d4
	}
d5:
	bs = -12
	goto m
dG:
	L = h + 8
	if guarded && uint64(L) >= m.MaxMem || !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+8)) >= 1<<48 {
		panic(oob{})
	}
	hb = *(*int64)(unsafe.Add(a, uint64(L)))
	if hb == 0 {
		goto w
	}
	hc = hb - 32
	if hc == 0 {
		goto w
	}
	q = hc
d6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+8)) >= 1<<48 {
		panic(oob{})
	}
	mV = *(*int64)(unsafe.Add(a, uint64(q)))
	if mV != u {
		goto ad
	}
	if !guarded && uint64(q+12)|(m.MemSize.Load()-uint64(q+12+2)) >= 1<<48 {
		panic(oob{})
	}
	kv = int32(*(*uint16)(unsafe.Add(a, uint64(q+12))))
	if kv != D {
		goto ad
	}
	kw = *(*int32)(unsafe.Add(a, uint64(q+8)))
	if kw == 0 {
		hg = q
		goto dH
	}
ad:
	if !guarded && uint64(q+32)|(m.MemSize.Load()-uint64(q+32+8)) >= 1<<48 {
		panic(oob{})
	}
	hd = *(*int64)(unsafe.Add(a, uint64(q+32)))
	if hd == 0 {
		goto w
	}
	he = hd - 32
	if he != 0 {
		q = he
		goto d6
	}
w:
	if guarded && uint64(l+24) >= m.MaxMem || !guarded && uint64(l+24)|(m.MemSize.Load()-uint64(l+24+8)) >= 1<<48 {
		panic(oob{})
	}
	mW = *(*int64)(unsafe.Add(a, uint64(l+24)))
	m.StepsLeft = c - 1
	o = Fn3490(m, mW, 2080)
	a = m.M
	c = m.StepsLeft
	if o != 0 {
		goto d7
	}
	mX = 0
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+2)) >= 1<<48 {
		panic(oob{})
	}
	kx = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(i)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[9]) {
		panic(oob{})
	}
	ky = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[10]))))
	if ky != 0 {
		goto d8
	}
d9:
	mY = 0
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+2)) >= 1<<48 {
		panic(oob{})
	}
	kz = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(h)), 65535, base.Ui32(int32(1))))
	kA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[10]))))
	if kA != 0 {
		goto ea
	}
eb:
	bs = -12
	goto m
d7:
	if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(o))) = u
	hf = 0
	if !guarded && uint64(o+48)|(m.MemSize.Load()-uint64(o+48+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(o+48))) = hf
	fV = 0
	*(*uint16)(unsafe.Add(a, uint64(o+14))) = uint16(fV)
	*(*uint16)(unsafe.Add(a, uint64(o+12))) = uint16(D)
	*(*int32)(unsafe.Add(a, uint64(o+8))) = fV
	af = *(*int64)(unsafe.Add(a, uint64(L)))
	*(*int64)(unsafe.Add(a, uint64(o+40))) = L
	dU = o + 32
	*(*int64)(unsafe.Add(a, uint64(dU))) = af
	*(*int64)(unsafe.Add(a, uint64(L))) = dU
	fW = 1
	if af == hf {
		d = o
		dv = fW
		goto ab
	}
	if guarded && uint64(af+8) >= m.MaxMem || !guarded && uint64(af+8)|(m.MemSize.Load()-uint64(af+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(af+8))) = dU
	d = o
	dv = fW
	goto ab
d8:
	m.StepsLeft = c - 1
	Fn227(m, i)
	a = m.M
	c = m.StepsLeft
	goto d9
ea:
	m.StepsLeft = c - 1
	Fn227(m, h)
	a = m.M
	c = m.StepsLeft
	goto eb
dL:
	if guarded && uint64(ag+8) >= m.MaxMem || !guarded && uint64(ag+8)|(m.MemSize.Load()-uint64(ag+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ag+8))) = dV
	goto dM
dN:
	if guarded && uint64(ah+8) >= m.MaxMem || !guarded && uint64(ah+8)|(m.MemSize.Load()-uint64(ah+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ah+8))) = dW
	goto dO
dP:
	kL = int32(*(*uint8)(unsafe.Add(a, uint64(b+18))))
	dw = base.B2i32(kL != 10)
	goto dQ
v:
	if dw == 0 {
		goto ec
	}
	dx = fX
ed:
	if dx&16 != 0 {
		goto ee
	}
	lc = 0
	if guarded && uint64(d+15) >= m.MaxMem || !guarded && uint64(d+15)|(m.MemSize.Load()-uint64(d+15+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+15))) = uint8(lc)
	goto c
dR:
	kN = 1
	if !guarded && uint64(d+15)|(m.MemSize.Load()-uint64(d+15+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+15))) = uint8(kN)
	fY = *(*int32)(unsafe.Add(a, uint64(b+488)))
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(v)+4)) = fY
	cs = 16
	if !guarded && uint64(d+cs)|(m.MemSize.Load()-uint64(d+cs+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+cs))) = fY
	kO = *(*int32)(unsafe.Add(a, uint64(b+4)))
	kP = 0
	if !guarded && uint64(d+26)|(m.MemSize.Load()-uint64(d+26+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+26))) = uint8(kP)
	hn = 20
	*(*int32)(unsafe.Add(a, uint64(d+hn))) = kO
	kQ = int32(*(*uint16)(unsafe.Add(a, uint64(b+cs))))
	*(*uint16)(unsafe.Add(a, uint64(d+24))) = uint16(kQ)
	kR = int32(*(*uint8)(unsafe.Add(a, uint64(hm))))
	kS = kR & 15
	if !guarded && uint64(d+27)|(m.MemSize.Load()-uint64(d+27+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+27))) = uint8(kS)
	kT = *(*int32)(unsafe.Add(a, uint64(b+hn)))
	if !guarded && uint64(d+28)|(m.MemSize.Load()-uint64(d+28+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+28))) = kT
	goto c
ec:
	kV = 0
	if guarded && uint64(d+14) >= m.MaxMem || !guarded && uint64(d+14)|(m.MemSize.Load()-uint64(d+14+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+14))) = uint8(kV)
	kW = int32(*(*uint8)(unsafe.Add(a, uint64(b+19))))
	dx = kW
	goto ed
ee:
	aZ = d + 15
	if guarded && uint64(aZ) >= m.MaxMem || !guarded && uint64(aZ)|(m.MemSize.Load()-uint64(aZ+1)) >= 1<<48 {
		panic(oob{})
	}
	fZ = int32(*(*int8)(unsafe.Add(a, uint64(aZ))))
	if fZ <= 0 {
		goto b
	}
	m5 = *(*int64)(unsafe.Add(a, uint64(b+672)))
	if m5 != 0 {
		goto b
	}
	f0 = *(*int32)(unsafe.Add(a, uint64(b+488)))
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(v)+8)) = f0
	if !guarded && uint64(d+16)|(m.MemSize.Load()-uint64(d+16+4)) >= 1<<48 {
		panic(oob{})
	}
	kX = *(*int32)(unsafe.Add(a, uint64(d+16)))
	if f0 != kX {
		goto b
	}
	if fZ == 1 {
		goto c
	}
	if !guarded && uint64(d+24)|(m.MemSize.Load()-uint64(d+24+2)) >= 1<<48 {
		panic(oob{})
	}
	kY = int32(*(*uint16)(unsafe.Add(a, uint64(d+24))))
	kZ = int32(*(*uint16)(unsafe.Add(a, uint64(b+16))))
	if kY != kZ {
		goto b
	}
	if !guarded && uint64(d+26)|(m.MemSize.Load()-uint64(d+26+1)) >= 1<<48 {
		panic(oob{})
	}
	k0 = int32(*(*uint8)(unsafe.Add(a, uint64(d+26))))
	if k0 != 0 {
		goto b
	}
	if !guarded && uint64(d+28)|(m.MemSize.Load()-uint64(d+28+4)) >= 1<<48 {
		panic(oob{})
	}
	k1 = *(*int32)(unsafe.Add(a, uint64(d+28)))
	k2 = *(*int32)(unsafe.Add(a, uint64(b+20)))
	if k1 != k2 {
		goto b
	}
	k3 = int32(*(*uint8)(unsafe.Add(a, uint64(d+27))))
	if k3 != dx&15 {
		goto b
	}
	f1 = *(*int32)(unsafe.Add(a, uint64(d+20)))
	if f1 == 0 {
		goto c
	}
	k4 = *(*int32)(unsafe.Add(a, uint64(b+4)))
	if f1 == k4 {
		goto c
	}
b:
	k5 = 2
	*(*uint8)(unsafe.Add(a, uint64(aZ))) = uint8(k5)
	f2 = *(*int32)(unsafe.Add(a, uint64(b+488)))
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(v)+12)) = f2
	ct = 16
	if !guarded && uint64(d+ct)|(m.MemSize.Load()-uint64(d+ct+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+ct))) = f2
	k6 = *(*int32)(unsafe.Add(a, uint64(b+4)))
	k7 = 0
	if !guarded && uint64(d+26)|(m.MemSize.Load()-uint64(d+26+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+26))) = uint8(k7)
	ho = 20
	*(*int32)(unsafe.Add(a, uint64(d+ho))) = k6
	k8 = int32(*(*uint16)(unsafe.Add(a, uint64(b+ct))))
	*(*uint16)(unsafe.Add(a, uint64(d+24))) = uint16(k8)
	k9 = int32(*(*uint8)(unsafe.Add(a, uint64(b+19))))
	la = k9 & 15
	if !guarded && uint64(d+27)|(m.MemSize.Load()-uint64(d+27+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+27))) = uint8(la)
	lb = *(*int32)(unsafe.Add(a, uint64(b+ho)))
	if !guarded && uint64(d+28)|(m.MemSize.Load()-uint64(d+28+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+28))) = lb
	goto c
dS:
	if guarded && uint64(aj+8) >= m.MaxMem || !guarded && uint64(aj+8)|(m.MemSize.Load()-uint64(aj+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aj+8))) = dY
	goto dT
dU:
	m.StepsLeft = c - 1
	Fn227(m, i)
	a = m.M
	c = m.StepsLeft
	goto dV
dW:
	m.StepsLeft = c - 1
	Fn227(m, h)
	a = m.M
	c = m.StepsLeft
	goto dX
dY:
	a0 = d + 40
	if guarded && uint64(a0) >= m.MaxMem || !guarded && uint64(a0)|(m.MemSize.Load()-uint64(a0+8)) >= 1<<48 {
		panic(oob{})
	}
	a1 = *(*int64)(unsafe.Add(a, uint64(a0)))
	if guarded && uint64(d+32) >= m.MaxMem || !guarded && uint64(d+32)|(m.MemSize.Load()-uint64(d+32+8)) >= 1<<48 {
		panic(oob{})
	}
	ak = *(*int64)(unsafe.Add(a, uint64(d+32)))
	if guarded && uint64(a1) >= m.MaxMem || !guarded && uint64(a1)|(m.MemSize.Load()-uint64(a1+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a1))) = ak
	if ak != 0 {
		goto ef
	}
eg:
	*(*int64)(unsafe.Add(a, uint64(a0))) = 290
	m.StepsLeft = c - 1
	Fn3108(m, d+56, d)
	a = m.M
	c = m.StepsLeft
	goto d
ef:
	if guarded && uint64(ak+8) >= m.MaxMem || !guarded && uint64(ak+8)|(m.MemSize.Load()-uint64(ak+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ak+8))) = a1
	goto eg
dZ:
	lk = int32(*(*uint8)(unsafe.Add(a, uint64(d+15))))
	if lk == 255 {
		goto d
	}
	goto d0
d2:
	m.StepsLeft = c - 1
	Fn227(m, i)
	a = m.M
	c = m.StepsLeft
	goto d3
d4:
	m.StepsLeft = c - 1
	Fn227(m, h)
	a = m.M
	c = m.StepsLeft
	goto d5
bV:
	cv = *(*int64)(unsafe.Add(a, uint64(b+48)))
	cw = *(*int64)(unsafe.Add(a, uint64(b+40)))
	f3 = m.G2
	m.G2 = 0
	cx = m.G1
	if guarded && uint64(cx+12) >= m.MaxMem || !guarded && uint64(cx+12)|(m.MemSize.Load()-uint64(cx+12+4)) >= 1<<48 {
		panic(oob{})
	}
	cy = int64(*(*uint32)(unsafe.Add(a, uint64(cx+12))))
	if guarded && uint64(cy<<3+12018992) >= m.MaxMem || !guarded && uint64(cy<<3+12018992)|(m.MemSize.Load()-uint64(cy<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	na = *(*int64)(unsafe.Add(a, uint64(cy<<3+12018992)))
	if guarded && uint64(cv+768) >= m.MaxMem || !guarded && uint64(cv+768)|(m.MemSize.Load()-uint64(cv+768+8)) >= 1<<48 {
		panic(oob{})
	}
	nb = *(*int64)(unsafe.Add(a, uint64(cv+768)))
	if guarded && uint64(cw+208) >= m.MaxMem || !guarded && uint64(cw+208)|(m.MemSize.Load()-uint64(cw+208+4)) >= 1<<48 {
		panic(oob{})
	}
	nc = int64(*(*uint32)(unsafe.Add(a, uint64(cw+208))))
	a2 = na + (nb + nc<<2) + 4
	if guarded && uint64(a2) >= m.MaxMem || !guarded && uint64(a2)|(m.MemSize.Load()-uint64(a2+4)) >= 1<<48 {
		panic(oob{})
	}
	ls = *(*int32)(unsafe.Add(a, uint64(a2)))
	f4 = 1
	*(*int32)(unsafe.Add(a, uint64(a2))) = ls + f4
	if f3 != f4 {
		goto eh
	}
	cz = m.G3
	if guarded && uint64(cz) >= m.MaxMem || !guarded && uint64(cz)|(m.MemSize.Load()-uint64(cz+4)) >= 1<<48 {
		panic(oob{})
	}
	lt = *(*int32)(unsafe.Add(a, uint64(cz)))
	if lt != 0 {
		m.StepsLeft = c - 1
		Fn166(m)
		a = m.M
		c = m.StepsLeft
		goto K
	}
eh:
	m.G2 = f3
	goto K
J:
	m.G2 = f5
	goto bW
bX:
	a5 = l2 + 176
	if guarded && uint64(a5) >= m.MaxMem || !guarded && uint64(a5)|(m.MemSize.Load()-uint64(a5+8)) >= 1<<48 {
		panic(oob{})
	}
	nf = *(*int64)(unsafe.Add(a, uint64(a5)))
	if !guarded && uint64(b+2248)|(m.MemSize.Load()-uint64(b+2248+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+2248))) = nf
	ht = 0
	*(*int64)(unsafe.Add(a, uint64(l2+208))) = ht
	*(*int64)(unsafe.Add(a, uint64(a5))) = ht
	bh = b
	goto f
bY:
	bh = b
	goto f
bZ:
	bh = b
	goto f
b0:
	m.StepsLeft = c - 1
	Fn227(m, hv)
	a = m.M
	c = m.StepsLeft
	goto b1
b2:
	if 0 < f8 {
		goto L
	}
	m.StepsLeft = c - 1
	Fn8760(m, hw, 3)
	a = m.M
	c = m.StepsLeft
	goto L
x:
	m.G2 = f9
	goto y
ag:
	am = int64(uint64(al) >> 8)
	goto ah
ai:
	an = int64(uint64(am) >> 4)
	goto aj
ak:
	hz = int64(uint64(an) >> 2)
	goto al
am:
	dA = 8
	goto an
ao:
	dB = dA | 4
	goto ap
aq:
	gc = dB | 2
	goto ar
as:
	if guarded && uint64(l3+8) >= m.MaxMem || !guarded && uint64(l3+8)|(m.MemSize.Load()-uint64(l3+8+8)) >= 1<<48 {
		panic(oob{})
	}
	nq = *(*int64)(unsafe.Add(a, uint64(l3+8)))
	m.StepsLeft = c - 1
	Fn8896(m, nq+128, -1, 32)
	a = m.M
	c = m.StepsLeft
	goto at
aw:
	m.StepsLeft = c - 1
	Fn227(m, bb)
	a = m.M
	c = m.StepsLeft
	goto ax
ay:
	if 0 < gf {
		goto g
	}
	m.StepsLeft = c - 1
	Fn8760(m, bc, 3)
	a = m.M
	c = m.StepsLeft
	goto g
az:
	if 0 < gh {
		goto g
	}
	m.StepsLeft = c - 1
	Fn8760(m, hA, 3)
	a = m.M
	c = m.StepsLeft
	goto g
C:
	m.G2 = gj
	goto aA
au:
	bf = l0 + 104
	goto av
}
func Fn16637(m *base.Module, l0 int64, l1 int64, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var dC, iN, b, Q, e, R, iO, iP, iQ, dD, cM, dn, dE, N, do, dF int64
	var by, aF, iR, dG, aX, iS, aY, iT, iU, dH, h, iV, t, dI, an, dJ int64
	var dK, dL, dM, iW, iX, bz, iY, iZ, bA, cN, aZ, i0, i1, i2, bB, bC int64
	var bD, S, u, T, i3, i4, i5, cO, dp, dN, O, dO, bE, aG, i6, dP int64
	var a0, i7, a1, i8, i9, dQ, i, ja, v, dR, ao, dS, dT, dU, dV, jb int64
	var jc, bF, jd, je, bG, cP, a2, jf, jg, jh, bH, bI, cQ, aH, H, U int64
	var ji, jj, jk, cR, dq, ap, a3, jl, jm, dW, ae, jn, aI, a4, jo, jp int64
	var jq, bJ, bK, bL, g, bM, ay, bN, V, jr, js, jt, cS, dr, dX, P int64
	var dY, bO, aJ, ju, dZ, a5, jv, a6, jw, jx, j, jy, w, d0, aq, d1 int64
	var d2, d3, d4, jz, jA, bP, jB, jC, bQ, cT, a7, jD, jE, jF, bR, bS int64
	var ar, f, x, W, jG, jH, jI, X, jJ, jK, jL, cU, d5, d6, d7, I int64
	var d8, bT, aK, jM, d9, a8, jN, a9, jO, jP, k, jQ, y, ea, as, eb int64
	var ec, ds, jR, jS, bU, jT, jU, bV, br, ba, jV, jW, jX, ed, cV, cW int64
	var bW, bX, bY, bZ, b0, jY, b1, Y, z, Z, jZ, j0, j1, cX, ee, ef int64
	var eg, J, eh, b2, aL, j2, ei, bb, j3, bc, j4, j5, l, j6, A, ej int64
	var at, ek, el, dt, j7, j8, b3, j9, ka, b4, bs, bd, kb, kc, kd, em int64
	var cY, cZ, b5, b6, b7, b8, b9, ke, c0, en, eo, ep, K, eq, ca, aM int64
	var kf, er, be, kg, bf, kh, ki, n, kj, B, es, au, et, eu, du, kk int64
	var kl, cb, km, kn, ko, az, bt, bg, kp, kq, kr, ev, aN, aO, cc, ks int64
	var cd, kt, ce, ku, cf, kv, cg, kw, ch, kx, ci, ky, cj, kz, ck, kA int64
	var cl, aa, C, ab, kB, kC, kD, c1, ew, ex, ey, L, ez, cm, aP, kE int64
	var eA, bh, kF, bi, kG, kH, eB, o, kI, D, eC, av, eD, eE, dv, kJ int64
	var kK, cn, kL, kM, kN, aA, bu, bj, kO, kP, kQ, eF, aQ, aR, co, kR int64
	var cp, kS, cq, kT, cr, kU, cs, kV, ct, kW, cu, kX, cv, kY, cw, kZ int64
	var eG, eH, dw, dx, aB, dy, ac, aC, bv, k0, k1, k2, c2, eI, eJ, eK int64
	var p, aS, k3, eL, bk, k4, bl, k5, k6, q, k7, E, eM, aw, eN, eO int64
	var dz, k8, k9, cx, la, lb, lc, aD, bw, bm, ld, le, lf, eP, aT, aU int64
	var cy, lg, cz, lh, cA, li, cB, lj, cC, lk, cD, ll, cE, lm, cF, ln int64
	var cG, aV, lo, eQ, ad, aE, bx, lp, lq, lr, c3, dA, eR, F, aW, ls int64
	var eS, bn, lt, bo, lu, lv, r, lw, G, eT, ax, eU, eV, eW, eX, lx int64
	var ly, cH, lz, lA, cI, c4, bp, lB, lC, lD, cJ, cK, eY, eZ int64
	var af, c5, c6, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc int32
	var lE, fd, lF, fe, ff, fg, lG, lH, fh, fi, fj, lI, lJ, lK, lL, fk int32
	var lM, ag, c7, c8, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw int32
	var fx, lN, fy, lO, fz, fA, fB, lP, lQ, fC, fD, fE, lR, lS, lT, lU int32
	var fF, lV, ah, c9, da, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ int32
	var fR, fS, lW, lX, fT, lY, lZ, ai, cL, l3, db, fU, fV, fW, fX, fY int32
	var fZ, f0, f1, f2, f3, f4, f5, f6, f7, l4, f8, l5, f9, ga, gb, l6 int32
	var l7, gc, gd, ge, l8, l9, ma, mb, gf, mc, md, bq, gg, s, gh, dc int32
	var gi, gj, gk, gl, dd, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx int32
	var gy, gz, gA, gB, gC, gD, gE, gF, me, gG, mf, gH, gI, gJ, mg, mh int32
	var gK, gL, gM, mi, mj, mk, ml, mm, gN, aj, de, df, gO, gP, gQ, gR int32
	var gS, gT, gU, gV, gW, gX, gY, gZ, g0, mn, g1, mo, g2, g3, g4, mp int32
	var mq, g5, g6, g7, mr, ms, mt, mu, mv, g8, g9, ha, hb, hc, hd, he int32
	var hf, mw, hg, mx, hh, hi, hj, my, hk, hl, hm, mz, hn, ak, dg, dh int32
	var ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, mA, hB, mB int32
	var hC, hD, hE, mC, hF, hG, hH, mD, hI, mE, al, di, dj, hJ, hK, hL int32
	var hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, mF, hW, mG, hX, hY, hZ int32
	var mH, h0, h1, h2, mI, h3, dB, am, dk, dl, h4, h5, h6, h7, h8, h9 int32
	var ia, ib, ic, id, ie, ig, ih, mJ, ii, mK, ij, ik, il, mL, mM, im int32
	var in, io, mN, mO, mP, mQ, ip, iq, ir, is, it, iu, dm, mR, iv, iw int32
	var mS, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL int32
	var iM, c int32
	dC = 0
	iN = m.G0
	b = iN - 112
	m.G0 = b
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+24)) >= 1<<48 {
		panic(oob{})
	}
	Q = *(*int64)(unsafe.Add(a, uint64(l0)+16))
	if guarded && uint64(Q+9419456) >= m.MaxMem || !guarded && uint64(Q+9419456)|(m.MemSize.Load()-uint64(Q+9419456+1)) >= 1<<48 {
		panic(oob{})
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint64(Q+9419456))))
	e = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+184)) >= 1<<48 {
		panic(oob{})
	}
	c5 = *(*int32)(unsafe.Add(a, uint64(e)+180))
	if c5 == 0 {
		goto E
	}
	if af == 0 {
		goto E
	}
	R = base.I64_extend_i32_u(af-1) & 255
	if guarded && uint64(e+R<<2) >= m.MaxMem || !guarded && uint64(e+R<<2)|(m.MemSize.Load()-uint64(e+R<<2+264)) >= 1<<48 {
		panic(oob{})
	}
	c6 = *(*int32)(unsafe.Add(a, uint64(e+R<<2)+260))
	if c6&32768 == 0 {
		goto aj
	}
	if c6&2560 == 2048 {
		goto ak
	}
	switch af - 5 {
	case 0:
		goto al
	case 1:
		goto am
	default:
	}
	if 4 < uint32(af) {
		cM = dC
		goto t
	}
	if guarded && uint64(e+R<<2) >= m.MaxMem || !guarded && uint64(e+R<<2)|(m.MemSize.Load()-uint64(e+R<<2+224)) >= 1<<48 {
		panic(oob{})
	}
	iQ = int64(*(*uint32)(unsafe.Add(a, uint64(e+R<<2)+220)))
	cM = iQ
t:
	dn = (l1 - cM) & 4294967295
	if guarded && uint64(e+R<<2) >= m.MaxMem || !guarded && uint64(e+R<<2)|(m.MemSize.Load()-uint64(e+R<<2+240)) >= 1<<48 {
		panic(oob{})
	}
	fa = *(*int32)(unsafe.Add(a, uint64(e+R<<2)+236))
	if c6&3072 == 1024 {
		goto an
	}
	if uint64(base.I64_extend_i32_u(fa)) <= uint64(dn) {
		goto ao
	}
ap:
	N = l1 & 4294967295
	do = b + 18
F:
	dF = int64(uint64(N) >> 12)
	by = dF & 16383
	lE = int32(*(*uint8)(unsafe.Add(a, uint64(e)+138)))
	if lE&4 == 0 {
		goto G
	}
	if N&1 == 0 {
		goto G
	}
	aF = Q + 1800
	if guarded && uint64(aF+by<<4) >= m.MaxMem || !guarded && uint64(aF+by<<4)|(m.MemSize.Load()-uint64(aF+by<<4+8)) >= 1<<48 {
		panic(oob{})
	}
	iR = *(*int64)(unsafe.Add(a, uint64(aF+by<<4)))
	if dF != iR {
		goto aq
	}
	fe = c5
ar:
	dG = N + 1
	if fe != 0 {
		goto as
	}
	aX = dG
at:
	if guarded && uint64(aF+int64(uint64(aX)>>8)&262128) >= m.MaxMem || !guarded && uint64(aF+int64(uint64(aX)>>8)&262128)|(m.MemSize.Load()-uint64(aF+int64(uint64(aX)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	iS = *(*int64)(unsafe.Add(a, uint64(aF+int64(uint64(aX)>>8)&262128)))
	if iS != int64(uint64(aX)>>12) {
		goto au
	}
av:
	c = 4
a:
	m.G0 = b + 112
	m.StepsLeft = d
	return c
ao:
	iL = 3
	if af == iL {
		goto aw
	}
	iM = 2
ax:
	c = iM
	goto a
ak:
	e8 = 3
	if af == e8 {
		goto ay
	}
	e9 = 2
az:
	c = e9
	goto a
E:
	if c5 != 0 {
		goto H
	}
	if 18446462598732840959 < uint64(l1-140737488355328) {
		goto H
	}
	e2 = 3
	if af == e2 {
		goto aA
	}
	e3 = 2
aB:
	c = e3
	goto a
aj:
	e0 = 3
	if af == e0 {
		goto aC
	}
	e1 = 2
aD:
	c = e1
	goto a
aC:
	e1 = e0
	goto aD
am:
	iP = *(*int64)(unsafe.Add(a, uint64(e)+160))
	cM = iP
	goto t
al:
	iO = *(*int64)(unsafe.Add(a, uint64(e)+152))
	cM = iO
	goto t
H:
	dD = b + 18
	if c5 != 0 {
		goto aE
	}
	if l1 == -1 {
		goto aF
	}
	if 18446462598732840959 < uint64(l1-140737488355327) {
		N = l1
		do = dD
		goto F
	}
	e6 = 3
	if af == e6 {
		goto aG
	}
	e7 = 2
aH:
	c = e7
	goto a
aA:
	e3 = e2
	goto aB
aE:
	N = l1 & 4294967295
	do = dD
	goto F
aF:
	e4 = 3
	if af == e4 {
		goto aI
	}
	e5 = 2
aJ:
	c = e5
	goto a
aI:
	e5 = e4
	goto aJ
aG:
	e7 = e6
	goto aH
ay:
	e9 = e8
	goto az
an:
	if uint64(base.I64_extend_i32_u(fa)) < uint64(dn) {
		goto aK
	}
aL:
	fb = 3
	if af == fb {
		goto aM
	}
	fc = 2
aN:
	c = fc
	goto a
aK:
	if c6&4194304 != 0 {
		goto aO
	}
	dE = 65535
aP:
	if uint64(dn) < uint64(dE) {
		goto ap
	}
	goto aL
aO:
	dE = 4294967295
	goto aP
aM:
	fc = fb
	goto aN
G:
	aY = Q + by<<4
	if guarded && uint64(aY) >= m.MaxMem || !guarded && uint64(aY)|(m.MemSize.Load()-uint64(aY+1808)) >= 1<<48 {
		panic(oob{})
	}
	iT = *(*int64)(unsafe.Add(a, uint64(aY)+1800))
	if iT == int64(uint64(N+1)>>12) {
		goto aQ
	}
	dH = 8
	h = b + dH
	iV = m.G0
	t = iV - 48
	m.G0 = t
	dI = Q + 1800
	an = dI + int64(uint64(N)>>(uint(dH)%64))&262128
	if guarded && uint64(an) >= m.MaxMem || !guarded && uint64(an)|(m.MemSize.Load()-uint64(an+8)) >= 1<<48 {
		panic(oob{})
	}
	dJ = *(*int64)(unsafe.Add(a, uint64(an)))
	dK = int64(uint64(N) >> 12)
	dL = 4095
	dM = N & dL
	if dM != dL {
		goto aR
	}
	if dJ != dK {
		goto aS
	}
	if !guarded && uint64(an)|(m.MemSize.Load()-uint64(an+16)) >= 1<<48 {
		panic(oob{})
	}
	iZ = *(*int64)(unsafe.Add(a, uint64(an)+8))
	bA = iZ + N
aT:
	cN = N + 1
	aZ = dI + int64(uint64(cN)>>8)&262128
	if guarded && uint64(aZ) >= m.MaxMem || !guarded && uint64(aZ)|(m.MemSize.Load()-uint64(aZ+8)) >= 1<<48 {
		panic(oob{})
	}
	i0 = *(*int64)(unsafe.Add(a, uint64(aZ)))
	if i0 == int64(uint64(cN)>>12) {
		goto aU
	}
	m.StepsLeft = d - 1
	Fn16485(m, t+32, Q, cN, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+42)) >= 1<<48 {
		panic(oob{})
	}
	fj = int32(*(*uint16)(unsafe.Add(a, uint64(t)+40)))
	if fj != 0 {
		goto aV
	}
	i2 = *(*int64)(unsafe.Add(a, uint64(t)+32))
	bB = i2
aW:
	lI = 0
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(h)+2)) = uint16(lI)
	if guarded && uint64(bA) >= m.MaxMem || !guarded && uint64(bA)|(m.MemSize.Load()-uint64(bA+1)) >= 1<<48 {
		panic(oob{})
	}
	lJ = int32(*(*uint8)(unsafe.Add(a, uint64(bA))))
	if guarded && uint64(bB) >= m.MaxMem || !guarded && uint64(bB)|(m.MemSize.Load()-uint64(bB+1)) >= 1<<48 {
		panic(oob{})
	}
	lK = int32(*(*uint8)(unsafe.Add(a, uint64(bB))))
	lL = lJ | lK<<8
	*(*uint16)(unsafe.Add(a, uint64(h))) = uint16(lL)
b:
	m.G0 = t + 48
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+12)) >= 1<<48 {
		panic(oob{})
	}
	fk = int32(*(*uint16)(unsafe.Add(a, uint64(b)+10)))
	if fk != 0 {
		c = fk
		goto a
	}
	bC = b + 8
aX:
	if guarded && uint64(bC) >= m.MaxMem || !guarded && uint64(bC)|(m.MemSize.Load()-uint64(bC+2)) >= 1<<48 {
		panic(oob{})
	}
	lM = int32(*(*uint16)(unsafe.Add(a, uint64(bC))))
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+298)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e)+296)) = uint16(lM)
	bD = l1 + 2
	S = *(*int64)(unsafe.Add(a, uint64(l0)+16))
	if guarded && uint64(S+9419456) >= m.MaxMem || !guarded && uint64(S+9419456)|(m.MemSize.Load()-uint64(S+9419456+1)) >= 1<<48 {
		panic(oob{})
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint64(S+9419456))))
	u = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+184)) >= 1<<48 {
		panic(oob{})
	}
	c7 = *(*int32)(unsafe.Add(a, uint64(u)+180))
	if c7 == 0 {
		goto I
	}
	if ag == 0 {
		goto I
	}
	T = base.I64_extend_i32_u(ag-1) & 255
	if guarded && uint64(u+T<<2) >= m.MaxMem || !guarded && uint64(u+T<<2)|(m.MemSize.Load()-uint64(u+T<<2+264)) >= 1<<48 {
		panic(oob{})
	}
	c8 = *(*int32)(unsafe.Add(a, uint64(u+T<<2)+260))
	if c8&32768 == 0 {
		goto aY
	}
	if c8&2560 != 2048 {
		goto aZ
	}
	fn = 3
	if ag == fn {
		goto a0
	}
	fo = 2
a1:
	c = fo
	goto a
aq:
	m.StepsLeft = d - 1
	Fn16485(m, b+96, Q, N, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+106)) >= 1<<48 {
		panic(oob{})
	}
	fd = int32(*(*uint16)(unsafe.Add(a, uint64(b)+104)))
	if fd != 0 {
		c = fd
		goto a
	}
	lF = *(*int32)(unsafe.Add(a, uint64(e)+180))
	fe = lF
	goto ar
as:
	aX = dG & 4294967294
	goto at
au:
	m.StepsLeft = d - 1
	Fn16485(m, b+96, Q, aX, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+106)) >= 1<<48 {
		panic(oob{})
	}
	ff = int32(*(*uint16)(unsafe.Add(a, uint64(b)+104)))
	if ff != 0 {
		c = ff
		goto a
	}
	goto av
aQ:
	if !guarded && uint64(aY+1800)|(m.MemSize.Load()-uint64(aY+1800+16)) >= 1<<48 {
		panic(oob{})
	}
	iU = *(*int64)(unsafe.Add(a, uint64(aY+1800)+8))
	bC = iU + N
	goto aX
aR:
	if dJ == dK {
		goto a2
	}
	m.StepsLeft = d - 1
	Fn16485(m, t, Q, N, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+10)) >= 1<<48 {
		panic(oob{})
	}
	fg = int32(*(*uint16)(unsafe.Add(a, uint64(t)+8)))
	if fg != 0 {
		goto a3
	}
	iX = *(*int64)(unsafe.Add(a, uint64(t)))
	bz = iX + dM
a4:
	lG = 0
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(h)+2)) = uint16(lG)
	if guarded && uint64(bz) >= m.MaxMem || !guarded && uint64(bz)|(m.MemSize.Load()-uint64(bz+2)) >= 1<<48 {
		panic(oob{})
	}
	lH = int32(*(*uint16)(unsafe.Add(a, uint64(bz))))
	*(*uint16)(unsafe.Add(a, uint64(h))) = uint16(lH)
	goto b
a3:
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(h)+2)) = uint16(fg)
	goto b
a2:
	if !guarded && uint64(an)|(m.MemSize.Load()-uint64(an+16)) >= 1<<48 {
		panic(oob{})
	}
	iW = *(*int64)(unsafe.Add(a, uint64(an)+8))
	bz = iW + N
	goto a4
aS:
	fh = 0
	m.StepsLeft = d - 1
	Fn16485(m, t+16, Q, N, fh)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+26)) >= 1<<48 {
		panic(oob{})
	}
	fi = int32(*(*uint16)(unsafe.Add(a, uint64(t)+24)))
	if fi != fh {
		if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+4)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint16)(unsafe.Add(a, uint64(h)+2)) = uint16(fi)
		goto b
	}
	iY = *(*int64)(unsafe.Add(a, uint64(t)+16))
	bA = iY + 4095
	goto aT
aV:
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(h)+2)) = uint16(fj)
	goto b
aU:
	if !guarded && uint64(aZ)|(m.MemSize.Load()-uint64(aZ+16)) >= 1<<48 {
		panic(oob{})
	}
	i1 = *(*int64)(unsafe.Add(a, uint64(aZ)+8))
	bB = i1 + cN
	goto aW
a5:
	iJ = 3
	if ag == iJ {
		goto a6
	}
	iK = 2
a7:
	c = iK
	goto a
u:
	dO = int64(uint64(O) >> 12)
	bE = dO & 16383
	lN = int32(*(*uint8)(unsafe.Add(a, uint64(u)+138)))
	if lN&4 == 0 {
		goto J
	}
	if O&1 == 0 {
		goto J
	}
	aG = S + 1800
	if guarded && uint64(aG+bE<<4) >= m.MaxMem || !guarded && uint64(aG+bE<<4)|(m.MemSize.Load()-uint64(aG+bE<<4+8)) >= 1<<48 {
		panic(oob{})
	}
	i6 = *(*int64)(unsafe.Add(a, uint64(aG+bE<<4)))
	if dO != i6 {
		goto a8
	}
	fz = c7
a9:
	dP = O + 1
	if fz != 0 {
		goto ba
	}
	a0 = dP
bb:
	if guarded && uint64(aG+int64(uint64(a0)>>8)&262128) >= m.MaxMem || !guarded && uint64(aG+int64(uint64(a0)>>8)&262128)|(m.MemSize.Load()-uint64(aG+int64(uint64(a0)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	i7 = *(*int64)(unsafe.Add(a, uint64(aG+int64(uint64(a0)>>8)&262128)))
	if i7 != int64(uint64(a0)>>12) {
		goto bc
	}
bd:
	c = 4
	goto a
c:
	dp = (bD - cO) & 4294967295
	if guarded && uint64(u+T<<2) >= m.MaxMem || !guarded && uint64(u+T<<2)|(m.MemSize.Load()-uint64(u+T<<2+240)) >= 1<<48 {
		panic(oob{})
	}
	fv = *(*int32)(unsafe.Add(a, uint64(u+T<<2)+236))
	if c8&3072 == 1024 {
		goto be
	}
	if uint64(base.I64_extend_i32_u(fv)) <= uint64(dp) {
		goto a5
	}
bf:
	O = bD & 4294967295
	goto u
I:
	if c7 != 0 {
		goto K
	}
	if 18446462598732840959 < uint64(l1-140737488355326) {
		goto K
	}
	fp = 3
	if ag == fp {
		goto bg
	}
	fq = 2
bh:
	c = fq
	goto a
aY:
	fl = 3
	if ag == fl {
		goto bi
	}
	fm = 2
bj:
	c = fm
	goto a
bi:
	fm = fl
	goto bj
bk:
	if 4 < uint32(ag) {
		cO = dC
		goto c
	}
	if guarded && uint64(u+T<<2) >= m.MaxMem || !guarded && uint64(u+T<<2)|(m.MemSize.Load()-uint64(u+T<<2+224)) >= 1<<48 {
		panic(oob{})
	}
	i5 = int64(*(*uint32)(unsafe.Add(a, uint64(u+T<<2)+220)))
	cO = i5
	goto c
bl:
	i4 = *(*int64)(unsafe.Add(a, uint64(u)+160))
	cO = i4
	goto c
bm:
	i3 = *(*int64)(unsafe.Add(a, uint64(u)+152))
	cO = i3
	goto c
aZ:
	switch ag - 5 {
	case 0:
		goto bm
	case 1:
		goto bl
	default:
		goto bk
	}
a0:
	fo = fn
	goto a1
K:
	if c7 != 0 {
		goto bn
	}
	if bD == -1 {
		goto bo
	}
	if 18446462598732840959 < uint64(l1-140737488355325) {
		O = bD
		goto u
	}
	ft = 3
	if ag == ft {
		goto bp
	}
	fu = 2
bq:
	c = fu
	goto a
bg:
	fq = fp
	goto bh
bn:
	O = bD & 4294967295
	goto u
bo:
	fr = 3
	if ag == fr {
		goto br
	}
	fs = 2
bs:
	c = fs
	goto a
br:
	fs = fr
	goto bs
bp:
	fu = ft
	goto bq
be:
	if uint64(base.I64_extend_i32_u(fv)) < uint64(dp) {
		goto bt
	}
bu:
	fw = 3
	if ag == fw {
		goto bv
	}
	fx = 2
bw:
	c = fx
	goto a
bt:
	if c8&4194304 != 0 {
		goto bx
	}
	dN = 65535
by:
	if uint64(dp) < uint64(dN) {
		goto bf
	}
	goto bu
bx:
	dN = 4294967295
	goto by
bv:
	fx = fw
	goto bw
J:
	a1 = S + bE<<4
	if guarded && uint64(a1) >= m.MaxMem || !guarded && uint64(a1)|(m.MemSize.Load()-uint64(a1+1808)) >= 1<<48 {
		panic(oob{})
	}
	i8 = *(*int64)(unsafe.Add(a, uint64(a1)+1800))
	if i8 == int64(uint64(O+1)>>12) {
		goto bz
	}
	dQ = 12
	i = b + dQ
	ja = m.G0
	v = ja - 48
	m.G0 = v
	dR = S + 1800
	ao = dR + int64(uint64(O)>>8)&262128
	if guarded && uint64(ao) >= m.MaxMem || !guarded && uint64(ao)|(m.MemSize.Load()-uint64(ao+8)) >= 1<<48 {
		panic(oob{})
	}
	dS = *(*int64)(unsafe.Add(a, uint64(ao)))
	dT = int64(uint64(O) >> (uint(dQ) % 64))
	dU = 4095
	dV = O & dU
	if dV != dU {
		goto bA
	}
	if dS != dT {
		goto bB
	}
	if !guarded && uint64(ao)|(m.MemSize.Load()-uint64(ao+16)) >= 1<<48 {
		panic(oob{})
	}
	je = *(*int64)(unsafe.Add(a, uint64(ao)+8))
	bG = je + O
bC:
	cP = O + 1
	a2 = dR + int64(uint64(cP)>>8)&262128
	if guarded && uint64(a2) >= m.MaxMem || !guarded && uint64(a2)|(m.MemSize.Load()-uint64(a2+8)) >= 1<<48 {
		panic(oob{})
	}
	jf = *(*int64)(unsafe.Add(a, uint64(a2)))
	if jf == int64(uint64(cP)>>12) {
		goto bD
	}
	m.StepsLeft = d - 1
	Fn16485(m, v+32, S, cP, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+42)) >= 1<<48 {
		panic(oob{})
	}
	fE = int32(*(*uint16)(unsafe.Add(a, uint64(v)+40)))
	if fE != 0 {
		goto bE
	}
	jh = *(*int64)(unsafe.Add(a, uint64(v)+32))
	bH = jh
bF:
	lR = 0
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(i)+2)) = uint16(lR)
	if guarded && uint64(bG) >= m.MaxMem || !guarded && uint64(bG)|(m.MemSize.Load()-uint64(bG+1)) >= 1<<48 {
		panic(oob{})
	}
	lS = int32(*(*uint8)(unsafe.Add(a, uint64(bG))))
	if guarded && uint64(bH) >= m.MaxMem || !guarded && uint64(bH)|(m.MemSize.Load()-uint64(bH+1)) >= 1<<48 {
		panic(oob{})
	}
	lT = int32(*(*uint8)(unsafe.Add(a, uint64(bH))))
	lU = lS | lT<<8
	*(*uint16)(unsafe.Add(a, uint64(i))) = uint16(lU)
d:
	m.G0 = v + 48
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+16)) >= 1<<48 {
		panic(oob{})
	}
	fF = int32(*(*uint16)(unsafe.Add(a, uint64(b)+14)))
	if fF != 0 {
		c = fF
		goto a
	}
	bI = b + 12
bG:
	if guarded && uint64(bI) >= m.MaxMem || !guarded && uint64(bI)|(m.MemSize.Load()-uint64(bI+2)) >= 1<<48 {
		panic(oob{})
	}
	lV = int32(*(*uint16)(unsafe.Add(a, uint64(bI))))
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+300)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e)+298)) = uint16(lV)
	cQ = l1 + 4
	aH = *(*int64)(unsafe.Add(a, uint64(l0)+16))
	if guarded && uint64(aH+9419456) >= m.MaxMem || !guarded && uint64(aH+9419456)|(m.MemSize.Load()-uint64(aH+9419456+1)) >= 1<<48 {
		panic(oob{})
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint64(aH+9419456))))
	H = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(H) >= m.MaxMem || !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+184)) >= 1<<48 {
		panic(oob{})
	}
	c9 = *(*int32)(unsafe.Add(a, uint64(H)+180))
	if c9 == 0 {
		goto L
	}
	if ah == 0 {
		goto L
	}
	U = base.I64_extend_i32_u(ah-1) & 255
	if guarded && uint64(H+U<<2) >= m.MaxMem || !guarded && uint64(H+U<<2)|(m.MemSize.Load()-uint64(H+U<<2+264)) >= 1<<48 {
		panic(oob{})
	}
	da = *(*int32)(unsafe.Add(a, uint64(H+U<<2)+260))
	if da&32768 == 0 {
		goto bH
	}
	if da&2560 != 2048 {
		goto bI
	}
	fI = 3
	if ah == fI {
		goto bJ
	}
	fJ = 2
bK:
	c = fJ
	goto a
a8:
	m.StepsLeft = d - 1
	Fn16485(m, b+96, S, O, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+106)) >= 1<<48 {
		panic(oob{})
	}
	fy = int32(*(*uint16)(unsafe.Add(a, uint64(b)+104)))
	if fy != 0 {
		c = fy
		goto a
	}
	lO = *(*int32)(unsafe.Add(a, uint64(u)+180))
	fz = lO
	goto a9
ba:
	a0 = dP & 4294967294
	goto bb
bc:
	m.StepsLeft = d - 1
	Fn16485(m, b+96, S, a0, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+106)) >= 1<<48 {
		panic(oob{})
	}
	fA = int32(*(*uint16)(unsafe.Add(a, uint64(b)+104)))
	if fA != 0 {
		c = fA
		goto a
	}
	goto bd
bz:
	if !guarded && uint64(a1+1800)|(m.MemSize.Load()-uint64(a1+1800+16)) >= 1<<48 {
		panic(oob{})
	}
	i9 = *(*int64)(unsafe.Add(a, uint64(a1+1800)+8))
	bI = i9 + O
	goto bG
bA:
	if dS == dT {
		goto bL
	}
	m.StepsLeft = d - 1
	Fn16485(m, v, S, O, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+10)) >= 1<<48 {
		panic(oob{})
	}
	fB = int32(*(*uint16)(unsafe.Add(a, uint64(v)+8)))
	if fB != 0 {
		goto bM
	}
	jc = *(*int64)(unsafe.Add(a, uint64(v)))
	bF = jc + dV
bN:
	lP = 0
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(i)+2)) = uint16(lP)
	if guarded && uint64(bF) >= m.MaxMem || !guarded && uint64(bF)|(m.MemSize.Load()-uint64(bF+2)) >= 1<<48 {
		panic(oob{})
	}
	lQ = int32(*(*uint16)(unsafe.Add(a, uint64(bF))))
	*(*uint16)(unsafe.Add(a, uint64(i))) = uint16(lQ)
	goto d
bM:
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(i)+2)) = uint16(fB)
	goto d
bL:
	if !guarded && uint64(ao)|(m.MemSize.Load()-uint64(ao+16)) >= 1<<48 {
		panic(oob{})
	}
	jb = *(*int64)(unsafe.Add(a, uint64(ao)+8))
	bF = jb + O
	goto bN
bB:
	fC = 0
	m.StepsLeft = d - 1
	Fn16485(m, v+16, S, O, fC)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+26)) >= 1<<48 {
		panic(oob{})
	}
	fD = int32(*(*uint16)(unsafe.Add(a, uint64(v)+24)))
	if fD != fC {
		if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+4)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint16)(unsafe.Add(a, uint64(i)+2)) = uint16(fD)
		goto d
	}
	jd = *(*int64)(unsafe.Add(a, uint64(v)+16))
	bG = jd + 4095
	goto bC
bE:
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(i)+2)) = uint16(fE)
	goto d
bD:
	if !guarded && uint64(a2)|(m.MemSize.Load()-uint64(a2+16)) >= 1<<48 {
		panic(oob{})
	}
	jg = *(*int64)(unsafe.Add(a, uint64(a2)+8))
	bH = jg + cP
	goto bF
bO:
	iH = 3
	if ah == iH {
		goto bP
	}
	iI = 2
bQ:
	c = iI
	goto a
v:
	a3 = aH + int64(uint64(ap)>>8)&262128
	if guarded && uint64(a3) >= m.MaxMem || !guarded && uint64(a3)|(m.MemSize.Load()-uint64(a3+1808)) >= 1<<48 {
		panic(oob{})
	}
	jl = *(*int64)(unsafe.Add(a, uint64(a3)+1800))
	if jl == int64(uint64(ap)>>12) {
		goto bR
	}
	dW = 16
	ae = b + dW
	jn = m.G0
	aI = jn - dW
	m.G0 = aI
	a4 = aH + int64(uint64(ap)>>8)&262128
	if guarded && uint64(a4) >= m.MaxMem || !guarded && uint64(a4)|(m.MemSize.Load()-uint64(a4+1808)) >= 1<<48 {
		panic(oob{})
	}
	jo = *(*int64)(unsafe.Add(a, uint64(a4)+1800))
	if jo == int64(uint64(ap)>>12) {
		goto bS
	}
	m.StepsLeft = d - 1
	Fn16485(m, aI, aH, ap, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(aI) >= m.MaxMem || !guarded && uint64(aI)|(m.MemSize.Load()-uint64(aI+10)) >= 1<<48 {
		panic(oob{})
	}
	fS = int32(*(*uint16)(unsafe.Add(a, uint64(aI)+8)))
	if fS != 0 {
		goto bT
	}
	jq = *(*int64)(unsafe.Add(a, uint64(aI)))
	bJ = jq + ap&4095
bU:
	lW = 0
	if guarded && uint64(ae) >= m.MaxMem || !guarded && uint64(ae)|(m.MemSize.Load()-uint64(ae+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(ae))) = uint16(lW)
	if guarded && uint64(bJ) >= m.MaxMem || !guarded && uint64(bJ)|(m.MemSize.Load()-uint64(bJ+1)) >= 1<<48 {
		panic(oob{})
	}
	lX = int32(*(*uint8)(unsafe.Add(a, uint64(bJ))))
	if !guarded && uint64(ae)|(m.MemSize.Load()-uint64(ae+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ae)+2)) = uint8(lX)
bV:
	m.G0 = aI + 16
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+18)) >= 1<<48 {
		panic(oob{})
	}
	fT = int32(*(*uint16)(unsafe.Add(a, uint64(b)+16)))
	if fT != 0 {
		c = fT
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint64(l0)+16))
	if guarded && uint64(bK+9419456) >= m.MaxMem || !guarded && uint64(bK+9419456)|(m.MemSize.Load()-uint64(bK+9419456+1)) >= 1<<48 {
		panic(oob{})
	}
	lY = int32(*(*uint8)(unsafe.Add(a, uint64(bK+9419456))))
	bL = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(bL) >= m.MaxMem || !guarded && uint64(bL)|(m.MemSize.Load()-uint64(bL+184)) >= 1<<48 {
		panic(oob{})
	}
	lZ = *(*int32)(unsafe.Add(a, uint64(bL)+180))
	ai = lY
	cL = lZ
	g = bL
	bM = do
	ay = bK
bW:
	bN = l1 + 6
	if guarded && uint64(bM) >= m.MaxMem || !guarded && uint64(bM)|(m.MemSize.Load()-uint64(bM+1)) >= 1<<48 {
		panic(oob{})
	}
	l3 = int32(*(*uint8)(unsafe.Add(a, uint64(bM))))
	if cL == 0 {
		goto M
	}
	if ai&255 == 0 {
		goto M
	}
	V = base.I64_extend_i32_u(ai-1) & 255
	if guarded && uint64(g+V<<2) >= m.MaxMem || !guarded && uint64(g+V<<2)|(m.MemSize.Load()-uint64(g+V<<2+264)) >= 1<<48 {
		panic(oob{})
	}
	db = *(*int32)(unsafe.Add(a, uint64(g+V<<2)+260))
	if db&32768 == 0 {
		goto bX
	}
	if db&2560 != 2048 {
		goto bY
	}
	fX = 3
	if ai&255 == fX {
		goto bZ
	}
	fY = 2
b0:
	c = fY
	goto a
e:
	dq = (cQ - cR) & 4294967295
	if guarded && uint64(H+U<<2) >= m.MaxMem || !guarded && uint64(H+U<<2)|(m.MemSize.Load()-uint64(H+U<<2+240)) >= 1<<48 {
		panic(oob{})
	}
	fO = *(*int32)(unsafe.Add(a, uint64(H+U<<2)+236))
	if da&3072 == 1024 {
		goto b1
	}
	if uint64(base.I64_extend_i32_u(fO)) < uint64(dq) {
		goto bO
	}
b2:
	ap = cQ & 4294967295
	goto v
L:
	if c9 != 0 {
		goto N
	}
	if 18446462598732840959 < uint64(l1-140737488355324) {
		goto N
	}
	fK = 3
	if ah == fK {
		goto b3
	}
	fL = 2
b4:
	c = fL
	goto a
bH:
	fG = 3
	if ah == fG {
		goto b5
	}
	fH = 2
b6:
	c = fH
	goto a
b5:
	fH = fG
	goto b6
b7:
	if 4 < uint32(ah) {
		cR = 0
		goto e
	}
	if guarded && uint64(H+U<<2) >= m.MaxMem || !guarded && uint64(H+U<<2)|(m.MemSize.Load()-uint64(H+U<<2+224)) >= 1<<48 {
		panic(oob{})
	}
	jk = int64(*(*uint32)(unsafe.Add(a, uint64(H+U<<2)+220)))
	cR = jk
	goto e
b8:
	jj = *(*int64)(unsafe.Add(a, uint64(H)+160))
	cR = jj
	goto e
b9:
	ji = *(*int64)(unsafe.Add(a, uint64(H)+152))
	cR = ji
	goto e
bI:
	switch ah - 5 {
	case 0:
		goto b9
	case 1:
		goto b8
	default:
		goto b7
	}
bJ:
	fJ = fI
	goto bK
N:
	if c9 != 0 {
		goto ca
	}
	if 18446462598732840959 < uint64(l1-140737488355324) {
		ap = cQ
		goto v
	}
	fM = 3
	if ah == fM {
		goto cb
	}
	fN = 2
cc:
	c = fN
	goto a
b3:
	fL = fK
	goto b4
ca:
	ap = cQ & 4294967295
	goto v
cb:
	fN = fM
	goto cc
b1:
	if uint64(base.I64_extend_i32_u(fO)) < uint64(dq) {
		goto cd
	}
ce:
	fQ = 3
	if ah == fQ {
		goto cf
	}
	fR = 2
cg:
	c = fR
	goto a
cd:
	fP = 0
	if base.B2i32(da&4194304 == fP)&base.B2i32(65535 < uint64(dq)) == fP {
		goto b2
	}
	goto ce
cf:
	fR = fQ
	goto cg
bR:
	if !guarded && uint64(a3+1800)|(m.MemSize.Load()-uint64(a3+1800+16)) >= 1<<48 {
		panic(oob{})
	}
	jm = *(*int64)(unsafe.Add(a, uint64(a3+1800)+8))
	ai = ah
	cL = c9
	g = H
	bM = jm + ap
	ay = aH
	goto bW
bT:
	if guarded && uint64(ae) >= m.MaxMem || !guarded && uint64(ae)|(m.MemSize.Load()-uint64(ae+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(ae))) = uint16(fS)
	goto bV
bS:
	if !guarded && uint64(a4+1800)|(m.MemSize.Load()-uint64(a4+1800+16)) >= 1<<48 {
		panic(oob{})
	}
	jp = *(*int64)(unsafe.Add(a, uint64(a4+1800)+8))
	bJ = jp + ap
	goto bU
ch:
	iF = 3
	if ai&255 == iF {
		goto ci
	}
	iG = 2
cj:
	c = iG
	goto a
w:
	dY = int64(uint64(P) >> 12)
	bO = dY & 16383
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+139)) >= 1<<48 {
		panic(oob{})
	}
	l4 = int32(*(*uint8)(unsafe.Add(a, uint64(g)+138)))
	if l4&4 == 0 {
		goto O
	}
	if P&1 == 0 {
		goto O
	}
	aJ = ay + 1800
	if guarded && uint64(aJ+bO<<4) >= m.MaxMem || !guarded && uint64(aJ+bO<<4)|(m.MemSize.Load()-uint64(aJ+bO<<4+8)) >= 1<<48 {
		panic(oob{})
	}
	ju = *(*int64)(unsafe.Add(a, uint64(aJ+bO<<4)))
	if dY != ju {
		goto ck
	}
	f9 = cL
cl:
	dZ = P + 1
	if f9 != 0 {
		goto cm
	}
	a5 = dZ
cn:
	if guarded && uint64(aJ+int64(uint64(a5)>>8)&262128) >= m.MaxMem || !guarded && uint64(aJ+int64(uint64(a5)>>8)&262128)|(m.MemSize.Load()-uint64(aJ+int64(uint64(a5)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	jv = *(*int64)(unsafe.Add(a, uint64(aJ+int64(uint64(a5)>>8)&262128)))
	if jv != int64(uint64(a5)>>12) {
		goto co
	}
cp:
	c = 4
	goto a
f:
	dr = (bN - cS) & 4294967295
	if guarded && uint64(g+V<<2) >= m.MaxMem || !guarded && uint64(g+V<<2)|(m.MemSize.Load()-uint64(g+V<<2+240)) >= 1<<48 {
		panic(oob{})
	}
	f5 = *(*int32)(unsafe.Add(a, uint64(g+V<<2)+236))
	if db&3072 == 1024 {
		goto cq
	}
	if uint64(base.I64_extend_i32_u(f5)) <= uint64(dr) {
		goto ch
	}
cr:
	P = bN & 4294967295
	goto w
M:
	if cL != 0 {
		goto P
	}
	if 18446462598732840959 < uint64(l1-140737488355322) {
		goto P
	}
	fZ = 3
	if ai&255 == fZ {
		goto cs
	}
	f0 = 2
ct:
	c = f0
	goto a
bX:
	fU = 3
	if ai&255 == fU {
		goto cu
	}
	fV = 2
cv:
	c = fV
	goto a
cu:
	fV = fU
	goto cv
cw:
	if 4 < uint32(fW) {
		cS = 0
		goto f
	}
	if guarded && uint64(g+V<<2) >= m.MaxMem || !guarded && uint64(g+V<<2)|(m.MemSize.Load()-uint64(g+V<<2+224)) >= 1<<48 {
		panic(oob{})
	}
	jt = int64(*(*uint32)(unsafe.Add(a, uint64(g+V<<2)+220)))
	cS = jt
	goto f
cx:
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+168)) >= 1<<48 {
		panic(oob{})
	}
	js = *(*int64)(unsafe.Add(a, uint64(g)+160))
	cS = js
	goto f
cy:
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+160)) >= 1<<48 {
		panic(oob{})
	}
	jr = *(*int64)(unsafe.Add(a, uint64(g)+152))
	cS = jr
	goto f
bY:
	fW = ai & 255
	switch fW - 5 {
	case 0:
		goto cy
	case 1:
		goto cx
	default:
		goto cw
	}
bZ:
	fY = fX
	goto b0
P:
	if cL != 0 {
		goto cz
	}
	if bN == -1 {
		goto cA
	}
	if 18446462598732840959 < uint64(l1-140737488355321) {
		P = bN
		goto w
	}
	f3 = 3
	if ai&255 == f3 {
		goto cB
	}
	f4 = 2
cC:
	c = f4
	goto a
cs:
	f0 = fZ
	goto ct
cz:
	P = bN & 4294967295
	goto w
cA:
	f1 = 3
	if ai&255 == f1 {
		goto cD
	}
	f2 = 2
cE:
	c = f2
	goto a
cD:
	f2 = f1
	goto cE
cB:
	f4 = f3
	goto cC
cq:
	if uint64(base.I64_extend_i32_u(f5)) < uint64(dr) {
		goto cF
	}
cG:
	f6 = 3
	if ai&255 == f6 {
		goto cH
	}
	f7 = 2
cI:
	c = f7
	goto a
cF:
	if db&4194304 != 0 {
		goto cJ
	}
	dX = 65535
cK:
	if uint64(dr) < uint64(dX) {
		goto cr
	}
	goto cG
cJ:
	dX = 4294967295
	goto cK
cH:
	f7 = f6
	goto cI
O:
	a6 = ay + bO<<4
	if guarded && uint64(a6) >= m.MaxMem || !guarded && uint64(a6)|(m.MemSize.Load()-uint64(a6+1808)) >= 1<<48 {
		panic(oob{})
	}
	jw = *(*int64)(unsafe.Add(a, uint64(a6)+1800))
	if jw == int64(uint64(P+1)>>12) {
		goto cL
	}
	j = b + 20
	jy = m.G0
	w = jy - 48
	m.G0 = w
	d0 = ay + 1800
	aq = d0 + int64(uint64(P)>>8)&262128
	if guarded && uint64(aq) >= m.MaxMem || !guarded && uint64(aq)|(m.MemSize.Load()-uint64(aq+8)) >= 1<<48 {
		panic(oob{})
	}
	d1 = *(*int64)(unsafe.Add(a, uint64(aq)))
	d2 = int64(uint64(P) >> 12)
	d3 = 4095
	d4 = P & d3
	if d4 != d3 {
		goto cM
	}
	if d1 != d2 {
		goto cN
	}
	if !guarded && uint64(aq)|(m.MemSize.Load()-uint64(aq+16)) >= 1<<48 {
		panic(oob{})
	}
	jC = *(*int64)(unsafe.Add(a, uint64(aq)+8))
	bQ = jC + P
cO:
	cT = P + 1
	a7 = d0 + int64(uint64(cT)>>8)&262128
	if guarded && uint64(a7) >= m.MaxMem || !guarded && uint64(a7)|(m.MemSize.Load()-uint64(a7+8)) >= 1<<48 {
		panic(oob{})
	}
	jD = *(*int64)(unsafe.Add(a, uint64(a7)))
	if jD == int64(uint64(cT)>>12) {
		goto cP
	}
	m.StepsLeft = d - 1
	Fn16485(m, w+32, ay, cT, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+42)) >= 1<<48 {
		panic(oob{})
	}
	ge = int32(*(*uint16)(unsafe.Add(a, uint64(w)+40)))
	if ge != 0 {
		goto cQ
	}
	jF = *(*int64)(unsafe.Add(a, uint64(w)+32))
	bR = jF
cR:
	l8 = 0
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(j)+2)) = uint16(l8)
	if guarded && uint64(bQ) >= m.MaxMem || !guarded && uint64(bQ)|(m.MemSize.Load()-uint64(bQ+1)) >= 1<<48 {
		panic(oob{})
	}
	l9 = int32(*(*uint8)(unsafe.Add(a, uint64(bQ))))
	if guarded && uint64(bR) >= m.MaxMem || !guarded && uint64(bR)|(m.MemSize.Load()-uint64(bR+1)) >= 1<<48 {
		panic(oob{})
	}
	ma = int32(*(*uint8)(unsafe.Add(a, uint64(bR))))
	mb = l9 | ma<<8
	*(*uint16)(unsafe.Add(a, uint64(j))) = uint16(mb)
g:
	m.G0 = w + 48
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+24)) >= 1<<48 {
		panic(oob{})
	}
	gf = int32(*(*uint16)(unsafe.Add(a, uint64(b)+22)))
	if gf != 0 {
		c = gf
		goto a
	}
	bS = b + 20
cS:
	if guarded && uint64(bS) >= m.MaxMem || !guarded && uint64(bS)|(m.MemSize.Load()-uint64(bS+2)) >= 1<<48 {
		panic(oob{})
	}
	mc = int32(*(*uint16)(unsafe.Add(a, uint64(bS))))
	md = mc & 2047
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+304)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e)+302)) = uint16(md)
	ar = l1 + 8
	f = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+184)) >= 1<<48 {
		panic(oob{})
	}
	bq = *(*int32)(unsafe.Add(a, uint64(f)+180))
	gg = 0
	x = *(*int64)(unsafe.Add(a, uint64(l0)+16))
	if guarded && uint64(x+9419456) >= m.MaxMem || !guarded && uint64(x+9419456)|(m.MemSize.Load()-uint64(x+9419456+1)) >= 1<<48 {
		panic(oob{})
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint64(x+9419456))))
	gh = base.B2i32(bq == gg) | base.B2i32(s == gg)
	if l2&1 != 0 {
		goto cT
	}
	if gh != 0 {
		goto cU
	}
	X = base.I64_extend_i32_u(s-1) & 255
	if guarded && uint64(f+X<<2) >= m.MaxMem || !guarded && uint64(f+X<<2)|(m.MemSize.Load()-uint64(f+X<<2+264)) >= 1<<48 {
		panic(oob{})
	}
	dd = *(*int32)(unsafe.Add(a, uint64(f+X<<2)+260))
	if dd&32768 == 0 {
		goto cV
	}
	if dd&2560 != 2048 {
		goto cW
	}
	gp = 3
	if s&255 == gp {
		goto cX
	}
	gq = 2
cY:
	c = gq
	goto a
ck:
	m.StepsLeft = d - 1
	Fn16485(m, b+96, ay, P, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+106)) >= 1<<48 {
		panic(oob{})
	}
	f8 = int32(*(*uint16)(unsafe.Add(a, uint64(b)+104)))
	if f8 != 0 {
		c = f8
		goto a
	}
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+184)) >= 1<<48 {
		panic(oob{})
	}
	l5 = *(*int32)(unsafe.Add(a, uint64(g)+180))
	f9 = l5
	goto cl
cm:
	a5 = dZ & 4294967294
	goto cn
co:
	m.StepsLeft = d - 1
	Fn16485(m, b+96, ay, a5, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+106)) >= 1<<48 {
		panic(oob{})
	}
	ga = int32(*(*uint16)(unsafe.Add(a, uint64(b)+104)))
	if ga != 0 {
		c = ga
		goto a
	}
	goto cp
cL:
	if !guarded && uint64(a6+1800)|(m.MemSize.Load()-uint64(a6+1800+16)) >= 1<<48 {
		panic(oob{})
	}
	jx = *(*int64)(unsafe.Add(a, uint64(a6+1800)+8))
	bS = jx + P
	goto cS
cM:
	if d1 == d2 {
		goto cZ
	}
	m.StepsLeft = d - 1
	Fn16485(m, w, ay, P, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+10)) >= 1<<48 {
		panic(oob{})
	}
	gb = int32(*(*uint16)(unsafe.Add(a, uint64(w)+8)))
	if gb != 0 {
		goto c0
	}
	jA = *(*int64)(unsafe.Add(a, uint64(w)))
	bP = jA + d4
c1:
	l6 = 0
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(j)+2)) = uint16(l6)
	if guarded && uint64(bP) >= m.MaxMem || !guarded && uint64(bP)|(m.MemSize.Load()-uint64(bP+2)) >= 1<<48 {
		panic(oob{})
	}
	l7 = int32(*(*uint16)(unsafe.Add(a, uint64(bP))))
	*(*uint16)(unsafe.Add(a, uint64(j))) = uint16(l7)
	goto g
c0:
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(j)+2)) = uint16(gb)
	goto g
cZ:
	if !guarded && uint64(aq)|(m.MemSize.Load()-uint64(aq+16)) >= 1<<48 {
		panic(oob{})
	}
	jz = *(*int64)(unsafe.Add(a, uint64(aq)+8))
	bP = jz + P
	goto c1
cN:
	gc = 0
	m.StepsLeft = d - 1
	Fn16485(m, w+16, ay, P, gc)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+26)) >= 1<<48 {
		panic(oob{})
	}
	gd = int32(*(*uint16)(unsafe.Add(a, uint64(w)+24)))
	if gd != gc {
		if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+4)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint16)(unsafe.Add(a, uint64(j)+2)) = uint16(gd)
		goto g
	}
	jB = *(*int64)(unsafe.Add(a, uint64(w)+16))
	bQ = jB + 4095
	goto cO
cQ:
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(j)+2)) = uint16(ge)
	goto g
cP:
	if !guarded && uint64(a7)|(m.MemSize.Load()-uint64(a7+16)) >= 1<<48 {
		panic(oob{})
	}
	jE = *(*int64)(unsafe.Add(a, uint64(a7)+8))
	bR = jE + cT
	goto cR
c2:
	iD = 3
	if s&255 == iD {
		goto c3
	}
	iE = 2
c4:
	c = iE
	goto a
c5:
	iB = 3
	if ak == iB {
		goto c6
	}
	iC = 2
c7:
	c = iC
	goto a
Q:
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+320)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+312)) = eG
	eH = 0
	dw = eH
	dx = eH
c8:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aB = l1 + dx
	dy = aB + 32
	mE = int32(*(*uint16)(unsafe.Add(a, uint64(e)+298)))
	ac = *(*int64)(unsafe.Add(a, uint64(l0)+16))
	if guarded && uint64(ac+9419456) >= m.MaxMem || !guarded && uint64(ac+9419456)|(m.MemSize.Load()-uint64(ac+9419456+1)) >= 1<<48 {
		panic(oob{})
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint64(ac+9419456))))
	aC = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(aC) >= m.MaxMem || !guarded && uint64(aC)|(m.MemSize.Load()-uint64(aC+184)) >= 1<<48 {
		panic(oob{})
	}
	di = *(*int32)(unsafe.Add(a, uint64(aC)+180))
	if di == 0 {
		goto R
	}
	if al == 0 {
		goto R
	}
	bv = aC + base.I64_extend_i32_u(al-1)&255<<2
	if guarded && uint64(bv) >= m.MaxMem || !guarded && uint64(bv)|(m.MemSize.Load()-uint64(bv+264)) >= 1<<48 {
		panic(oob{})
	}
	dj = *(*int32)(unsafe.Add(a, uint64(bv)+260))
	if dj&32768 == 0 {
		goto c9
	}
	if dj&2560 != 2048 {
		goto da
	}
	hL = 3
	if al == hL {
		goto db
	}
	hM = 2
dc:
	c = hM
	goto a
x:
	eq = int64(uint64(K) >> 12)
	ca = eq & 16383
	mw = int32(*(*uint8)(unsafe.Add(a, uint64(f)+138)))
	if mw&4 == 0 {
		goto S
	}
	if K&7 == 0 {
		goto S
	}
	aM = x + 1800
	if guarded && uint64(aM+ca<<4) >= m.MaxMem || !guarded && uint64(aM+ca<<4)|(m.MemSize.Load()-uint64(aM+ca<<4+8)) >= 1<<48 {
		panic(oob{})
	}
	kf = *(*int64)(unsafe.Add(a, uint64(aM+ca<<4)))
	if eq != kf {
		goto dd
	}
	hh = bq
de:
	er = K + 7
	if hh != 0 {
		goto df
	}
	be = er
dg:
	if guarded && uint64(aM+int64(uint64(be)>>8)&262128) >= m.MaxMem || !guarded && uint64(aM+int64(uint64(be)>>8)&262128)|(m.MemSize.Load()-uint64(aM+int64(uint64(be)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	kg = *(*int64)(unsafe.Add(a, uint64(aM+int64(uint64(be)>>8)&262128)))
	if kg != int64(uint64(be)>>12) {
		goto dh
	}
di:
	c = 4
	goto a
h:
	en = (ar - c0) & 4294967295
	eo = en + 7
	if guarded && uint64(f+W<<2) >= m.MaxMem || !guarded && uint64(f+W<<2)|(m.MemSize.Load()-uint64(f+W<<2+240)) >= 1<<48 {
		panic(oob{})
	}
	hd = *(*int32)(unsafe.Add(a, uint64(f+W<<2)+236))
	if dc&3072 == 1024 {
		goto dj
	}
	if uint64(base.I64_extend_i32_u(hd)) < uint64(eo) {
		goto c2
	}
dk:
	K = ar & 4294967295
	goto x
dl:
	hb = 3
	if s&255 == hb {
		goto dm
	}
	hc = 2
dn:
	c = hc
	goto a
y:
	d8 = int64(uint64(I) >> 12)
	bT = d8 & 16383
	me = int32(*(*uint8)(unsafe.Add(a, uint64(f)+138)))
	if me&4 == 0 {
		goto T
	}
	if I&3 == 0 {
		goto T
	}
	aK = x + 1800
	if guarded && uint64(aK+bT<<4) >= m.MaxMem || !guarded && uint64(aK+bT<<4)|(m.MemSize.Load()-uint64(aK+bT<<4+8)) >= 1<<48 {
		panic(oob{})
	}
	jM = *(*int64)(unsafe.Add(a, uint64(aK+bT<<4)))
	if d8 != jM {
		goto do
	}
	gH = bq
dp:
	d9 = I + 3
	if gH != 0 {
		goto dq
	}
	a8 = d9
dr:
	if guarded && uint64(aK+int64(uint64(a8)>>8)&262128) >= m.MaxMem || !guarded && uint64(aK+int64(uint64(a8)>>8)&262128)|(m.MemSize.Load()-uint64(aK+int64(uint64(a8)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	jN = *(*int64)(unsafe.Add(a, uint64(aK+int64(uint64(a8)>>8)&262128)))
	if jN != int64(uint64(a8)>>12) {
		goto ds
	}
dt:
	c = 4
	goto a
i:
	d5 = (ar - cU) & 4294967295
	d6 = d5 + 3
	if guarded && uint64(f+X<<2) >= m.MaxMem || !guarded && uint64(f+X<<2)|(m.MemSize.Load()-uint64(f+X<<2+240)) >= 1<<48 {
		panic(oob{})
	}
	gD = *(*int32)(unsafe.Add(a, uint64(f+X<<2)+236))
	if dd&3072 == 1024 {
		goto du
	}
	if uint64(base.I64_extend_i32_u(gD)) < uint64(d6) {
		goto dl
	}
dv:
	I = ar & 4294967295
	goto y
cU:
	if bq != 0 {
		goto U
	}
	if 18446462598732840959 < uint64(l1-140737488355320) {
		goto U
	}
	gx = 3
	if s&255 == gx {
		goto dw
	}
	gy = 2
dx:
	c = gy
	goto a
dy:
	if bq != 0 {
		goto V
	}
	if 18446462598732840959 < uint64(l1-140737488355320) {
		goto V
	}
	gr = 3
	if s&255 == gr {
		goto dz
	}
	gs = 2
dA:
	c = gs
	goto a
cT:
	if gh != 0 {
		goto dy
	}
	W = base.I64_extend_i32_u(s-1) & 255
	if guarded && uint64(f+W<<2) >= m.MaxMem || !guarded && uint64(f+W<<2)|(m.MemSize.Load()-uint64(f+W<<2+264)) >= 1<<48 {
		panic(oob{})
	}
	dc = *(*int32)(unsafe.Add(a, uint64(f+W<<2)+260))
	if dc&32768 == 0 {
		goto dB
	}
	if dc&2560 != 2048 {
		goto dC
	}
	gk = 3
	if s&255 == gk {
		goto dD
	}
	gl = 2
dE:
	c = gl
	goto a
dB:
	gi = 3
	if s&255 == gi {
		goto dF
	}
	gj = 2
dG:
	c = gj
	goto a
dF:
	gj = gi
	goto dG
dH:
	if 4 < uint32(s&255) {
		c0 = 0
		goto h
	}
	if guarded && uint64(f+W<<2) >= m.MaxMem || !guarded && uint64(f+W<<2)|(m.MemSize.Load()-uint64(f+W<<2+224)) >= 1<<48 {
		panic(oob{})
	}
	jI = int64(*(*uint32)(unsafe.Add(a, uint64(f+W<<2)+220)))
	c0 = jI
	goto h
dI:
	jH = *(*int64)(unsafe.Add(a, uint64(f)+160))
	c0 = jH
	goto h
dJ:
	jG = *(*int64)(unsafe.Add(a, uint64(f)+152))
	c0 = jG
	goto h
dC:
	switch s - 5 {
	case 0:
		goto dJ
	case 1:
		goto dI
	default:
		goto dH
	}
dD:
	gl = gk
	goto dE
cV:
	gm = 3
	if s&255 == gm {
		goto dK
	}
	gn = 2
dL:
	c = gn
	goto a
dK:
	gn = gm
	goto dL
dM:
	if 4 < uint32(s&255) {
		cU = 0
		goto i
	}
	if guarded && uint64(f+X<<2) >= m.MaxMem || !guarded && uint64(f+X<<2)|(m.MemSize.Load()-uint64(f+X<<2+224)) >= 1<<48 {
		panic(oob{})
	}
	jL = int64(*(*uint32)(unsafe.Add(a, uint64(f+X<<2)+220)))
	cU = jL
	goto i
dN:
	jK = *(*int64)(unsafe.Add(a, uint64(f)+160))
	cU = jK
	goto i
dO:
	jJ = *(*int64)(unsafe.Add(a, uint64(f)+152))
	cU = jJ
	goto i
cW:
	switch s - 5 {
	case 0:
		goto dO
	case 1:
		goto dN
	default:
		goto dM
	}
cX:
	gq = gp
	goto cY
V:
	if bq != 0 {
		goto dP
	}
	if 18446744073709551609 <= uint64(ar) {
		goto dQ
	}
	if 18446462598732840959 < uint64(l1-140737488355313) {
		K = ar
		goto x
	}
	gv = 3
	if s&255 == gv {
		goto dR
	}
	gw = 2
dS:
	c = gw
	goto a
dz:
	gs = gr
	goto dA
dP:
	K = ar & 4294967295
	goto x
dQ:
	gt = 3
	if s&255 == gt {
		goto dT
	}
	gu = 2
dU:
	c = gu
	goto a
dT:
	gu = gt
	goto dU
dR:
	gw = gv
	goto dS
U:
	if bq != 0 {
		goto dV
	}
	if 18446744073709551613 <= uint64(ar) {
		goto dW
	}
	if 18446462598732840959 < uint64(l1-140737488355317) {
		I = ar
		goto y
	}
	gB = 3
	if s&255 == gB {
		goto dX
	}
	gC = 2
dY:
	c = gC
	goto a
dw:
	gy = gx
	goto dx
dV:
	I = ar & 4294967295
	goto y
dW:
	gz = 3
	if s&255 == gz {
		goto dZ
	}
	gA = 2
d0:
	c = gA
	goto a
dZ:
	gA = gz
	goto d0
dX:
	gC = gB
	goto dY
du:
	if uint64(base.I64_extend_i32_u(gD)) < uint64(d5) {
		goto d1
	}
d2:
	gE = 3
	if s&255 == gE {
		goto d3
	}
	gF = 2
d4:
	c = gF
	goto a
d1:
	if dd&4194304 != 0 {
		goto d5
	}
	d7 = 65535
d6:
	if uint64(d6) <= uint64(d7) {
		goto dv
	}
	goto d2
d5:
	d7 = 4294967295
	goto d6
d3:
	gF = gE
	goto d4
T:
	a9 = x + bT<<4
	if guarded && uint64(a9) >= m.MaxMem || !guarded && uint64(a9)|(m.MemSize.Load()-uint64(a9+1808)) >= 1<<48 {
		panic(oob{})
	}
	jO = *(*int64)(unsafe.Add(a, uint64(a9)+1800))
	if jO == int64(uint64(I+3)>>12) {
		goto d7
	}
	k = b + 40
	jQ = m.G0
	y = jQ - 48
	m.G0 = y
	ea = x + 1800
	as = ea + int64(uint64(I)>>8)&262128
	if guarded && uint64(as) >= m.MaxMem || !guarded && uint64(as)|(m.MemSize.Load()-uint64(as+8)) >= 1<<48 {
		panic(oob{})
	}
	eb = *(*int64)(unsafe.Add(a, uint64(as)))
	ec = int64(uint64(I) >> 12)
	ds = I & 4095
	if uint64(ds) <= 4092 {
		goto d8
	}
	if eb != ec {
		goto d9
	}
	if !guarded && uint64(as)|(m.MemSize.Load()-uint64(as+16)) >= 1<<48 {
		panic(oob{})
	}
	jU = *(*int64)(unsafe.Add(a, uint64(as)+8))
	bV = jU + I
ea:
	br = I | 4095 + 1
	ba = ea + int64(uint64(br)>>8)&262128
	if guarded && uint64(ba) >= m.MaxMem || !guarded && uint64(ba)|(m.MemSize.Load()-uint64(ba+8)) >= 1<<48 {
		panic(oob{})
	}
	jV = *(*int64)(unsafe.Add(a, uint64(ba)))
	if jV == int64(uint64(br)>>12) {
		goto eb
	}
	m.StepsLeft = d - 1
	Fn16485(m, y+32, x, br, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(y) >= m.MaxMem || !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+42)) >= 1<<48 {
		panic(oob{})
	}
	gM = int32(*(*uint16)(unsafe.Add(a, uint64(y)+40)))
	if gM != 0 {
		goto ec
	}
	jX = *(*int64)(unsafe.Add(a, uint64(y)+32))
	ed = jX
ed:
	mi = 0
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(k)+4)) = uint16(mi)
	cV = br - I
	cW = ed - cV
	if 3 < uint64(cV) {
		goto ee
	}
	bW = cW
ef:
	if guarded && uint64(bW+3) >= m.MaxMem || !guarded && uint64(bW+3)|(m.MemSize.Load()-uint64(bW+3+1)) >= 1<<48 {
		panic(oob{})
	}
	mj = int32(*(*uint8)(unsafe.Add(a, uint64(bW+3))))
	if 2 < uint64(cV) {
		goto eg
	}
	bX = cW
eh:
	if guarded && uint64(bX+2) >= m.MaxMem || !guarded && uint64(bX+2)|(m.MemSize.Load()-uint64(bX+2+1)) >= 1<<48 {
		panic(oob{})
	}
	mk = int32(*(*uint8)(unsafe.Add(a, uint64(bX+2))))
	if 1 < uint64(cV) {
		goto ei
	}
	bY = cW
ej:
	if guarded && uint64(bY+1) >= m.MaxMem || !guarded && uint64(bY+1)|(m.MemSize.Load()-uint64(bY+1+1)) >= 1<<48 {
		panic(oob{})
	}
	ml = int32(*(*uint8)(unsafe.Add(a, uint64(bY+1))))
	if I == br {
		goto ek
	}
	bZ = bV
el:
	if guarded && uint64(bZ) >= m.MaxMem || !guarded && uint64(bZ)|(m.MemSize.Load()-uint64(bZ+1)) >= 1<<48 {
		panic(oob{})
	}
	mm = int32(*(*uint8)(unsafe.Add(a, uint64(bZ))))
	*(*int32)(unsafe.Add(a, uint64(k))) = mj<<24 | mk<<16 | ml<<8 | mm
j:
	m.G0 = y + 48
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+46)) >= 1<<48 {
		panic(oob{})
	}
	gN = int32(*(*uint16)(unsafe.Add(a, uint64(b)+44)))
	if gN != 0 {
		c = gN
		goto a
	}
	b0 = b + 40
em:
	if guarded && uint64(b0) >= m.MaxMem || !guarded && uint64(b0)|(m.MemSize.Load()-uint64(b0+4)) >= 1<<48 {
		panic(oob{})
	}
	jY = int64(*(*uint32)(unsafe.Add(a, uint64(b0))))
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+312)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+304)) = jY
	b1 = l1 + 16
	Y = *(*int64)(unsafe.Add(a, uint64(l0)+16))
	if guarded && uint64(Y+9419456) >= m.MaxMem || !guarded && uint64(Y+9419456)|(m.MemSize.Load()-uint64(Y+9419456+1)) >= 1<<48 {
		panic(oob{})
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint64(Y+9419456))))
	z = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+184)) >= 1<<48 {
		panic(oob{})
	}
	de = *(*int32)(unsafe.Add(a, uint64(z)+180))
	if de == 0 {
		goto W
	}
	if aj == 0 {
		goto W
	}
	Z = base.I64_extend_i32_u(aj-1) & 255
	if guarded && uint64(z+Z<<2) >= m.MaxMem || !guarded && uint64(z+Z<<2)|(m.MemSize.Load()-uint64(z+Z<<2+264)) >= 1<<48 {
		panic(oob{})
	}
	df = *(*int32)(unsafe.Add(a, uint64(z+Z<<2)+260))
	if df&32768 == 0 {
		goto en
	}
	if df&2560 != 2048 {
		goto eo
	}
	gQ = 3
	if aj == gQ {
		goto ep
	}
	gR = 2
eq:
	c = gR
	goto a
do:
	m.StepsLeft = d - 1
	Fn16485(m, b+96, x, I, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+106)) >= 1<<48 {
		panic(oob{})
	}
	gG = int32(*(*uint16)(unsafe.Add(a, uint64(b)+104)))
	if gG != 0 {
		c = gG
		goto a
	}
	mf = *(*int32)(unsafe.Add(a, uint64(f)+180))
	gH = mf
	goto dp
dq:
	a8 = d9 & 4294967295
	goto dr
ds:
	m.StepsLeft = d - 1
	Fn16485(m, b+96, x, a8, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+106)) >= 1<<48 {
		panic(oob{})
	}
	gI = int32(*(*uint16)(unsafe.Add(a, uint64(b)+104)))
	if gI != 0 {
		c = gI
		goto a
	}
	goto dt
d7:
	if !guarded && uint64(a9+1800)|(m.MemSize.Load()-uint64(a9+1800+16)) >= 1<<48 {
		panic(oob{})
	}
	jP = *(*int64)(unsafe.Add(a, uint64(a9+1800)+8))
	b0 = jP + I
	goto em
ec:
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(k)+4)) = uint16(gM)
	goto j
er:
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(k)+4)) = uint16(gJ)
	goto j
d8:
	if eb == ec {
		goto es
	}
	m.StepsLeft = d - 1
	Fn16485(m, y, x, I, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(y) >= m.MaxMem || !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+10)) >= 1<<48 {
		panic(oob{})
	}
	gJ = int32(*(*uint16)(unsafe.Add(a, uint64(y)+8)))
	if gJ != 0 {
		goto er
	}
	jS = *(*int64)(unsafe.Add(a, uint64(y)))
	bU = jS + ds
et:
	mg = 0
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(k)+4)) = uint16(mg)
	if guarded && uint64(bU) >= m.MaxMem || !guarded && uint64(bU)|(m.MemSize.Load()-uint64(bU+4)) >= 1<<48 {
		panic(oob{})
	}
	mh = *(*int32)(unsafe.Add(a, uint64(bU)))
	*(*int32)(unsafe.Add(a, uint64(k))) = mh
	goto j
es:
	if !guarded && uint64(as)|(m.MemSize.Load()-uint64(as+16)) >= 1<<48 {
		panic(oob{})
	}
	jR = *(*int64)(unsafe.Add(a, uint64(as)+8))
	bU = jR + I
	goto et
d9:
	gK = 0
	m.StepsLeft = d - 1
	Fn16485(m, y+16, x, I, gK)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(y) >= m.MaxMem || !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+26)) >= 1<<48 {
		panic(oob{})
	}
	gL = int32(*(*uint16)(unsafe.Add(a, uint64(y)+24)))
	if gL != gK {
		if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+6)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint16)(unsafe.Add(a, uint64(k)+4)) = uint16(gL)
		goto j
	}
	jT = *(*int64)(unsafe.Add(a, uint64(y)+16))
	bV = jT + ds
	goto ea
eb:
	if !guarded && uint64(ba)|(m.MemSize.Load()-uint64(ba+16)) >= 1<<48 {
		panic(oob{})
	}
	jW = *(*int64)(unsafe.Add(a, uint64(ba)+8))
	ed = jW + br
	goto ed
ee:
	bW = bV
	goto ef
eg:
	bX = bV
	goto eh
ei:
	bY = bV
	goto ej
ek:
	bZ = cW
	goto el
eu:
	g9 = 3
	if aj == g9 {
		goto ev
	}
	ha = 2
ew:
	c = ha
	goto a
z:
	eh = int64(uint64(J) >> 12)
	b2 = eh & 16383
	mn = int32(*(*uint8)(unsafe.Add(a, uint64(z)+138)))
	if mn&4 == 0 {
		goto X
	}
	if J&3 == 0 {
		goto X
	}
	aL = Y + 1800
	if guarded && uint64(aL+b2<<4) >= m.MaxMem || !guarded && uint64(aL+b2<<4)|(m.MemSize.Load()-uint64(aL+b2<<4+8)) >= 1<<48 {
		panic(oob{})
	}
	j2 = *(*int64)(unsafe.Add(a, uint64(aL+b2<<4)))
	if eh != j2 {
		goto ex
	}
	g2 = de
ey:
	ei = J + 3
	if g2 != 0 {
		goto ez
	}
	bb = ei
eA:
	if guarded && uint64(aL+int64(uint64(bb)>>8)&262128) >= m.MaxMem || !guarded && uint64(aL+int64(uint64(bb)>>8)&262128)|(m.MemSize.Load()-uint64(aL+int64(uint64(bb)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	j3 = *(*int64)(unsafe.Add(a, uint64(aL+int64(uint64(bb)>>8)&262128)))
	if j3 != int64(uint64(bb)>>12) {
		goto eB
	}
eC:
	c = 4
	goto a
k:
	ee = (b1 - cX) & 4294967295
	ef = ee + 3
	if guarded && uint64(z+Z<<2) >= m.MaxMem || !guarded && uint64(z+Z<<2)|(m.MemSize.Load()-uint64(z+Z<<2+240)) >= 1<<48 {
		panic(oob{})
	}
	gY = *(*int32)(unsafe.Add(a, uint64(z+Z<<2)+236))
	if df&3072 == 1024 {
		goto eD
	}
	if uint64(base.I64_extend_i32_u(gY)) < uint64(ef) {
		goto eu
	}
eE:
	J = b1 & 4294967295
	goto z
W:
	if de != 0 {
		goto Y
	}
	if 18446462598732840959 < uint64(l1-140737488355312) {
		goto Y
	}
	gS = 3
	if aj == gS {
		goto eF
	}
	gT = 2
eG:
	c = gT
	goto a
en:
	gO = 3
	if aj == gO {
		goto eH
	}
	gP = 2
eI:
	c = gP
	goto a
eH:
	gP = gO
	goto eI
eJ:
	if 4 < uint32(aj) {
		cX = 0
		goto k
	}
	if guarded && uint64(z+Z<<2) >= m.MaxMem || !guarded && uint64(z+Z<<2)|(m.MemSize.Load()-uint64(z+Z<<2+224)) >= 1<<48 {
		panic(oob{})
	}
	j1 = int64(*(*uint32)(unsafe.Add(a, uint64(z+Z<<2)+220)))
	cX = j1
	goto k
eK:
	j0 = *(*int64)(unsafe.Add(a, uint64(z)+160))
	cX = j0
	goto k
eL:
	jZ = *(*int64)(unsafe.Add(a, uint64(z)+152))
	cX = jZ
	goto k
eo:
	switch aj - 5 {
	case 0:
		goto eL
	case 1:
		goto eK
	default:
		goto eJ
	}
ep:
	gR = gQ
	goto eq
Y:
	if de != 0 {
		goto eM
	}
	if 18446744073709551613 <= uint64(b1) {
		goto eN
	}
	if 18446462598732840959 < uint64(l1-140737488355309) {
		J = b1
		goto z
	}
	gW = 3
	if aj == gW {
		goto eO
	}
	gX = 2
eP:
	c = gX
	goto a
eF:
	gT = gS
	goto eG
eM:
	J = b1 & 4294967295
	goto z
eN:
	gU = 3
	if aj == gU {
		goto eQ
	}
	gV = 2
eR:
	c = gV
	goto a
eQ:
	gV = gU
	goto eR
eO:
	gX = gW
	goto eP
eD:
	if uint64(base.I64_extend_i32_u(gY)) < uint64(ee) {
		goto eS
	}
eT:
	gZ = 3
	if aj == gZ {
		goto eU
	}
	g0 = 2
eV:
	c = g0
	goto a
eS:
	if df&4194304 != 0 {
		goto eW
	}
	eg = 65535
eX:
	if uint64(ef) <= uint64(eg) {
		goto eE
	}
	goto eT
eW:
	eg = 4294967295
	goto eX
eU:
	g0 = gZ
	goto eV
X:
	bc = Y + b2<<4
	if guarded && uint64(bc) >= m.MaxMem || !guarded && uint64(bc)|(m.MemSize.Load()-uint64(bc+1808)) >= 1<<48 {
		panic(oob{})
	}
	j4 = *(*int64)(unsafe.Add(a, uint64(bc)+1800))
	if j4 == int64(uint64(J+3)>>12) {
		goto eY
	}
	l = b - -64
	j6 = m.G0
	A = j6 - 48
	m.G0 = A
	ej = Y + 1800
	at = ej + int64(uint64(J)>>8)&262128
	if guarded && uint64(at) >= m.MaxMem || !guarded && uint64(at)|(m.MemSize.Load()-uint64(at+8)) >= 1<<48 {
		panic(oob{})
	}
	ek = *(*int64)(unsafe.Add(a, uint64(at)))
	el = int64(uint64(J) >> 12)
	dt = J & 4095
	if uint64(dt) <= 4092 {
		goto eZ
	}
	if ek != el {
		goto e0
	}
	if !guarded && uint64(at)|(m.MemSize.Load()-uint64(at+16)) >= 1<<48 {
		panic(oob{})
	}
	ka = *(*int64)(unsafe.Add(a, uint64(at)+8))
	b4 = ka + J
e1:
	bs = J | 4095 + 1
	bd = ej + int64(uint64(bs)>>8)&262128
	if guarded && uint64(bd) >= m.MaxMem || !guarded && uint64(bd)|(m.MemSize.Load()-uint64(bd+8)) >= 1<<48 {
		panic(oob{})
	}
	kb = *(*int64)(unsafe.Add(a, uint64(bd)))
	if kb == int64(uint64(bs)>>12) {
		goto e2
	}
	m.StepsLeft = d - 1
	Fn16485(m, A+32, Y, bs, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(A) >= m.MaxMem || !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+42)) >= 1<<48 {
		panic(oob{})
	}
	g7 = int32(*(*uint16)(unsafe.Add(a, uint64(A)+40)))
	if g7 != 0 {
		goto e3
	}
	kd = *(*int64)(unsafe.Add(a, uint64(A)+32))
	em = kd
e4:
	mr = 0
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l)+4)) = uint16(mr)
	cY = bs - J
	cZ = em - cY
	if 3 < uint64(cY) {
		goto e5
	}
	b5 = cZ
e6:
	if guarded && uint64(b5+3) >= m.MaxMem || !guarded && uint64(b5+3)|(m.MemSize.Load()-uint64(b5+3+1)) >= 1<<48 {
		panic(oob{})
	}
	ms = int32(*(*uint8)(unsafe.Add(a, uint64(b5+3))))
	if 2 < uint64(cY) {
		goto e7
	}
	b6 = cZ
e8:
	if guarded && uint64(b6+2) >= m.MaxMem || !guarded && uint64(b6+2)|(m.MemSize.Load()-uint64(b6+2+1)) >= 1<<48 {
		panic(oob{})
	}
	mt = int32(*(*uint8)(unsafe.Add(a, uint64(b6+2))))
	if 1 < uint64(cY) {
		goto e9
	}
	b7 = cZ
fa:
	if guarded && uint64(b7+1) >= m.MaxMem || !guarded && uint64(b7+1)|(m.MemSize.Load()-uint64(b7+1+1)) >= 1<<48 {
		panic(oob{})
	}
	mu = int32(*(*uint8)(unsafe.Add(a, uint64(b7+1))))
	if J == bs {
		goto fb
	}
	b8 = b4
fc:
	if guarded && uint64(b8) >= m.MaxMem || !guarded && uint64(b8)|(m.MemSize.Load()-uint64(b8+1)) >= 1<<48 {
		panic(oob{})
	}
	mv = int32(*(*uint8)(unsafe.Add(a, uint64(b8))))
	*(*int32)(unsafe.Add(a, uint64(l))) = ms<<24 | mt<<16 | mu<<8 | mv
l:
	m.G0 = A + 48
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+70)) >= 1<<48 {
		panic(oob{})
	}
	g8 = int32(*(*uint16)(unsafe.Add(a, uint64(b)+68)))
	if g8 != 0 {
		c = g8
		goto a
	}
	b9 = b - -64
fd:
	if guarded && uint64(b9) >= m.MaxMem || !guarded && uint64(b9)|(m.MemSize.Load()-uint64(b9+4)) >= 1<<48 {
		panic(oob{})
	}
	ke = int64(*(*uint32)(unsafe.Add(a, uint64(b9))))
	eG = ke
	goto Q
ex:
	m.StepsLeft = d - 1
	Fn16485(m, b+96, Y, J, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+106)) >= 1<<48 {
		panic(oob{})
	}
	g1 = int32(*(*uint16)(unsafe.Add(a, uint64(b)+104)))
	if g1 != 0 {
		c = g1
		goto a
	}
	mo = *(*int32)(unsafe.Add(a, uint64(z)+180))
	g2 = mo
	goto ey
ez:
	bb = ei & 4294967295
	goto eA
eB:
	m.StepsLeft = d - 1
	Fn16485(m, b+96, Y, bb, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+106)) >= 1<<48 {
		panic(oob{})
	}
	g3 = int32(*(*uint16)(unsafe.Add(a, uint64(b)+104)))
	if g3 != 0 {
		c = g3
		goto a
	}
	goto eC
eY:
	if !guarded && uint64(bc+1800)|(m.MemSize.Load()-uint64(bc+1800+16)) >= 1<<48 {
		panic(oob{})
	}
	j5 = *(*int64)(unsafe.Add(a, uint64(bc+1800)+8))
	b9 = j5 + J
	goto fd
e3:
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l)+4)) = uint16(g7)
	goto l
fe:
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l)+4)) = uint16(g4)
	goto l
eZ:
	if ek == el {
		goto ff
	}
	m.StepsLeft = d - 1
	Fn16485(m, A, Y, J, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(A) >= m.MaxMem || !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+10)) >= 1<<48 {
		panic(oob{})
	}
	g4 = int32(*(*uint16)(unsafe.Add(a, uint64(A)+8)))
	if g4 != 0 {
		goto fe
	}
	j8 = *(*int64)(unsafe.Add(a, uint64(A)))
	b3 = j8 + dt
fg:
	mp = 0
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l)+4)) = uint16(mp)
	if guarded && uint64(b3) >= m.MaxMem || !guarded && uint64(b3)|(m.MemSize.Load()-uint64(b3+4)) >= 1<<48 {
		panic(oob{})
	}
	mq = *(*int32)(unsafe.Add(a, uint64(b3)))
	*(*int32)(unsafe.Add(a, uint64(l))) = mq
	goto l
ff:
	if !guarded && uint64(at)|(m.MemSize.Load()-uint64(at+16)) >= 1<<48 {
		panic(oob{})
	}
	j7 = *(*int64)(unsafe.Add(a, uint64(at)+8))
	b3 = j7 + J
	goto fg
e0:
	g5 = 0
	m.StepsLeft = d - 1
	Fn16485(m, A+16, Y, J, g5)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(A) >= m.MaxMem || !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+26)) >= 1<<48 {
		panic(oob{})
	}
	g6 = int32(*(*uint16)(unsafe.Add(a, uint64(A)+24)))
	if g6 != g5 {
		if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+6)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint16)(unsafe.Add(a, uint64(l)+4)) = uint16(g6)
		goto l
	}
	j9 = *(*int64)(unsafe.Add(a, uint64(A)+16))
	b4 = j9 + dt
	goto e1
e2:
	if !guarded && uint64(bd)|(m.MemSize.Load()-uint64(bd+16)) >= 1<<48 {
		panic(oob{})
	}
	kc = *(*int64)(unsafe.Add(a, uint64(bd)+8))
	em = kc + bs
	goto e4
e5:
	b5 = b4
	goto e6
e7:
	b6 = b4
	goto e8
e9:
	b7 = b4
	goto fa
fb:
	b8 = cZ
	goto fc
ev:
	ha = g9
	goto ew
dm:
	hc = hb
	goto dn
dj:
	if uint64(base.I64_extend_i32_u(hd)) < uint64(en) {
		goto fh
	}
fi:
	he = 3
	if s&255 == he {
		goto fj
	}
	hf = 2
fk:
	c = hf
	goto a
fh:
	if dc&4194304 != 0 {
		goto fl
	}
	ep = 65535
fm:
	if uint64(eo) <= uint64(ep) {
		goto dk
	}
	goto fi
fl:
	ep = 4294967295
	goto fm
fj:
	hf = he
	goto fk
S:
	bf = x + ca<<4
	if guarded && uint64(bf) >= m.MaxMem || !guarded && uint64(bf)|(m.MemSize.Load()-uint64(bf+1808)) >= 1<<48 {
		panic(oob{})
	}
	kh = *(*int64)(unsafe.Add(a, uint64(bf)+1800))
	if kh == int64(uint64(K+7)>>12) {
		goto fn
	}
	n = b + 24
	kj = m.G0
	B = kj - 48
	m.G0 = B
	es = x + 1800
	au = es + int64(uint64(K)>>8)&262128
	if guarded && uint64(au) >= m.MaxMem || !guarded && uint64(au)|(m.MemSize.Load()-uint64(au+8)) >= 1<<48 {
		panic(oob{})
	}
	et = *(*int64)(unsafe.Add(a, uint64(au)))
	eu = int64(uint64(K) >> 12)
	du = K & 4095
	if uint64(du) <= 4088 {
		goto fo
	}
	if eu != et {
		goto fp
	}
	if !guarded && uint64(au)|(m.MemSize.Load()-uint64(au+16)) >= 1<<48 {
		panic(oob{})
	}
	ko = *(*int64)(unsafe.Add(a, uint64(au)+8))
	az = ko + K
fq:
	bt = K | 4095 + 1
	bg = es + int64(uint64(bt)>>8)&262128
	if guarded && uint64(bg) >= m.MaxMem || !guarded && uint64(bg)|(m.MemSize.Load()-uint64(bg+8)) >= 1<<48 {
		panic(oob{})
	}
	kp = *(*int64)(unsafe.Add(a, uint64(bg)))
	if kp == int64(uint64(bt)>>12) {
		goto fr
	}
	m.StepsLeft = d - 1
	Fn16485(m, B+32, x, bt, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(B) >= m.MaxMem || !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+42)) >= 1<<48 {
		panic(oob{})
	}
	hm = int32(*(*uint16)(unsafe.Add(a, uint64(B)+40)))
	if hm != 0 {
		goto fs
	}
	kr = *(*int64)(unsafe.Add(a, uint64(B)+32))
	ev = kr
ft:
	mz = 0
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(n)+8)) = uint16(mz)
	aN = bt - K
	aO = ev - aN
	if 7 < uint64(aN) {
		goto fu
	}
	cc = aO
fv:
	if guarded && uint64(cc+7) >= m.MaxMem || !guarded && uint64(cc+7)|(m.MemSize.Load()-uint64(cc+7+1)) >= 1<<48 {
		panic(oob{})
	}
	ks = int64(*(*uint8)(unsafe.Add(a, uint64(cc+7))))
	if 6 < uint64(aN) {
		goto fw
	}
	cd = aO
fx:
	if guarded && uint64(cd+6) >= m.MaxMem || !guarded && uint64(cd+6)|(m.MemSize.Load()-uint64(cd+6+1)) >= 1<<48 {
		panic(oob{})
	}
	kt = int64(*(*uint8)(unsafe.Add(a, uint64(cd+6))))
	if 5 < uint64(aN) {
		goto fy
	}
	ce = aO
fz:
	if guarded && uint64(ce+5) >= m.MaxMem || !guarded && uint64(ce+5)|(m.MemSize.Load()-uint64(ce+5+1)) >= 1<<48 {
		panic(oob{})
	}
	ku = int64(*(*uint8)(unsafe.Add(a, uint64(ce+5))))
	if 4 < uint64(aN) {
		goto fA
	}
	cf = aO
fB:
	if guarded && uint64(cf+4) >= m.MaxMem || !guarded && uint64(cf+4)|(m.MemSize.Load()-uint64(cf+4+1)) >= 1<<48 {
		panic(oob{})
	}
	kv = int64(*(*uint8)(unsafe.Add(a, uint64(cf+4))))
	if 3 < uint64(aN) {
		goto fC
	}
	cg = aO
fD:
	if guarded && uint64(cg+3) >= m.MaxMem || !guarded && uint64(cg+3)|(m.MemSize.Load()-uint64(cg+3+1)) >= 1<<48 {
		panic(oob{})
	}
	kw = int64(*(*uint8)(unsafe.Add(a, uint64(cg+3))))
	if 2 < uint64(aN) {
		goto fE
	}
	ch = aO
fF:
	if guarded && uint64(ch+2) >= m.MaxMem || !guarded && uint64(ch+2)|(m.MemSize.Load()-uint64(ch+2+1)) >= 1<<48 {
		panic(oob{})
	}
	kx = int64(*(*uint8)(unsafe.Add(a, uint64(ch+2))))
	if 1 < uint64(aN) {
		goto fG
	}
	ci = aO
fH:
	if guarded && uint64(ci+1) >= m.MaxMem || !guarded && uint64(ci+1)|(m.MemSize.Load()-uint64(ci+1+1)) >= 1<<48 {
		panic(oob{})
	}
	ky = int64(*(*uint8)(unsafe.Add(a, uint64(ci+1))))
	if K == bt {
		goto fI
	}
	cj = az
fJ:
	if guarded && uint64(cj) >= m.MaxMem || !guarded && uint64(cj)|(m.MemSize.Load()-uint64(cj+1)) >= 1<<48 {
		panic(oob{})
	}
	kz = int64(*(*uint8)(unsafe.Add(a, uint64(cj))))
	*(*int64)(unsafe.Add(a, uint64(n))) = ks<<56 | kt<<48 | ku<<40 | kv<<32 | kw<<24 | kx<<16 | ky<<8 | kz
m:
	m.G0 = B + 48
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+34)) >= 1<<48 {
		panic(oob{})
	}
	hn = int32(*(*uint16)(unsafe.Add(a, uint64(b)+32)))
	if hn != 0 {
		c = hn
		goto a
	}
	ck = b + 24
fK:
	if guarded && uint64(ck) >= m.MaxMem || !guarded && uint64(ck)|(m.MemSize.Load()-uint64(ck+8)) >= 1<<48 {
		panic(oob{})
	}
	kA = *(*int64)(unsafe.Add(a, uint64(ck)))
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+312)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+304)) = kA
	cl = l1 + 16
	aa = *(*int64)(unsafe.Add(a, uint64(l0)+16))
	if guarded && uint64(aa+9419456) >= m.MaxMem || !guarded && uint64(aa+9419456)|(m.MemSize.Load()-uint64(aa+9419456+1)) >= 1<<48 {
		panic(oob{})
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint64(aa+9419456))))
	C = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(C) >= m.MaxMem || !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+184)) >= 1<<48 {
		panic(oob{})
	}
	dg = *(*int32)(unsafe.Add(a, uint64(C)+180))
	if dg == 0 {
		goto Z
	}
	if ak == 0 {
		goto Z
	}
	ab = base.I64_extend_i32_u(ak-1) & 255
	if guarded && uint64(C+ab<<2) >= m.MaxMem || !guarded && uint64(C+ab<<2)|(m.MemSize.Load()-uint64(C+ab<<2+264)) >= 1<<48 {
		panic(oob{})
	}
	dh = *(*int32)(unsafe.Add(a, uint64(C+ab<<2)+260))
	if dh&32768 == 0 {
		goto fL
	}
	if dh&2560 != 2048 {
		goto fM
	}
	hq = 3
	if ak == hq {
		goto fN
	}
	hr = 2
fO:
	c = hr
	goto a
dd:
	m.StepsLeft = d - 1
	Fn16485(m, b+96, x, K, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+106)) >= 1<<48 {
		panic(oob{})
	}
	hg = int32(*(*uint16)(unsafe.Add(a, uint64(b)+104)))
	if hg != 0 {
		c = hg
		goto a
	}
	mx = *(*int32)(unsafe.Add(a, uint64(f)+180))
	hh = mx
	goto de
df:
	be = er & 4294967295
	goto dg
dh:
	m.StepsLeft = d - 1
	Fn16485(m, b+96, x, be, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+106)) >= 1<<48 {
		panic(oob{})
	}
	hi = int32(*(*uint16)(unsafe.Add(a, uint64(b)+104)))
	if hi != 0 {
		c = hi
		goto a
	}
	goto di
fn:
	if !guarded && uint64(bf+1800)|(m.MemSize.Load()-uint64(bf+1800+16)) >= 1<<48 {
		panic(oob{})
	}
	ki = *(*int64)(unsafe.Add(a, uint64(bf+1800)+8))
	ck = ki + K
	goto fK
fs:
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(n)+8)) = uint16(hm)
	goto m
fP:
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(n)+8)) = uint16(hj)
	goto m
fo:
	if eu == et {
		goto fQ
	}
	m.StepsLeft = d - 1
	Fn16485(m, B, x, K, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(B) >= m.MaxMem || !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+10)) >= 1<<48 {
		panic(oob{})
	}
	hj = int32(*(*uint16)(unsafe.Add(a, uint64(B)+8)))
	if hj != 0 {
		goto fP
	}
	kl = *(*int64)(unsafe.Add(a, uint64(B)))
	cb = kl + du
fR:
	my = 0
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(n)+8)) = uint16(my)
	if guarded && uint64(cb) >= m.MaxMem || !guarded && uint64(cb)|(m.MemSize.Load()-uint64(cb+8)) >= 1<<48 {
		panic(oob{})
	}
	km = *(*int64)(unsafe.Add(a, uint64(cb)))
	*(*int64)(unsafe.Add(a, uint64(n))) = km
	goto m
fQ:
	if !guarded && uint64(au)|(m.MemSize.Load()-uint64(au+16)) >= 1<<48 {
		panic(oob{})
	}
	kk = *(*int64)(unsafe.Add(a, uint64(au)+8))
	cb = kk + K
	goto fR
fp:
	hk = 0
	m.StepsLeft = d - 1
	Fn16485(m, B+16, x, K, hk)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(B) >= m.MaxMem || !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+26)) >= 1<<48 {
		panic(oob{})
	}
	hl = int32(*(*uint16)(unsafe.Add(a, uint64(B)+24)))
	if hl != hk {
		if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+10)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint16)(unsafe.Add(a, uint64(n)+8)) = uint16(hl)
		goto m
	}
	kn = *(*int64)(unsafe.Add(a, uint64(B)+16))
	az = kn + du
	goto fq
fr:
	if !guarded && uint64(bg)|(m.MemSize.Load()-uint64(bg+16)) >= 1<<48 {
		panic(oob{})
	}
	kq = *(*int64)(unsafe.Add(a, uint64(bg)+8))
	ev = kq + bt
	goto ft
fu:
	cc = az
	goto fv
fw:
	cd = az
	goto fx
fy:
	ce = az
	goto fz
fA:
	cf = az
	goto fB
fC:
	cg = az
	goto fD
fE:
	ch = az
	goto fF
fG:
	ci = az
	goto fH
fI:
	cj = aO
	goto fJ
A:
	ez = int64(uint64(L) >> 12)
	cm = ez & 16383
	mA = int32(*(*uint8)(unsafe.Add(a, uint64(C)+138)))
	if mA&4 == 0 {
		goto aa
	}
	if L&7 == 0 {
		goto aa
	}
	aP = aa + 1800
	if guarded && uint64(aP+cm<<4) >= m.MaxMem || !guarded && uint64(aP+cm<<4)|(m.MemSize.Load()-uint64(aP+cm<<4+8)) >= 1<<48 {
		panic(oob{})
	}
	kE = *(*int64)(unsafe.Add(a, uint64(aP+cm<<4)))
	if ez != kE {
		goto fS
	}
	hC = dg
fT:
	eA = L + 7
	if hC != 0 {
		goto fU
	}
	bh = eA
fV:
	if guarded && uint64(aP+int64(uint64(bh)>>8)&262128) >= m.MaxMem || !guarded && uint64(aP+int64(uint64(bh)>>8)&262128)|(m.MemSize.Load()-uint64(aP+int64(uint64(bh)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	kF = *(*int64)(unsafe.Add(a, uint64(aP+int64(uint64(bh)>>8)&262128)))
	if kF != int64(uint64(bh)>>12) {
		goto fW
	}
fX:
	c = 4
	goto a
n:
	ew = (cl - c1) & 4294967295
	ex = ew + 7
	if guarded && uint64(C+ab<<2) >= m.MaxMem || !guarded && uint64(C+ab<<2)|(m.MemSize.Load()-uint64(C+ab<<2+240)) >= 1<<48 {
		panic(oob{})
	}
	hy = *(*int32)(unsafe.Add(a, uint64(C+ab<<2)+236))
	if dh&3072 == 1024 {
		goto fY
	}
	if uint64(base.I64_extend_i32_u(hy)) < uint64(ex) {
		goto c5
	}
fZ:
	L = cl & 4294967295
	goto A
Z:
	if dg != 0 {
		goto ab
	}
	if 18446462598732840959 < uint64(l1-140737488355312) {
		goto ab
	}
	hs = 3
	if ak == hs {
		goto f0
	}
	ht = 2
f1:
	c = ht
	goto a
fL:
	ho = 3
	if ak == ho {
		goto f2
	}
	hp = 2
f3:
	c = hp
	goto a
f2:
	hp = ho
	goto f3
f4:
	if 4 < uint32(ak) {
		c1 = 0
		goto n
	}
	if guarded && uint64(C+ab<<2) >= m.MaxMem || !guarded && uint64(C+ab<<2)|(m.MemSize.Load()-uint64(C+ab<<2+224)) >= 1<<48 {
		panic(oob{})
	}
	kD = int64(*(*uint32)(unsafe.Add(a, uint64(C+ab<<2)+220)))
	c1 = kD
	goto n
f5:
	kC = *(*int64)(unsafe.Add(a, uint64(C)+160))
	c1 = kC
	goto n
f6:
	kB = *(*int64)(unsafe.Add(a, uint64(C)+152))
	c1 = kB
	goto n
fM:
	switch ak - 5 {
	case 0:
		goto f6
	case 1:
		goto f5
	default:
		goto f4
	}
fN:
	hr = hq
	goto fO
ab:
	if dg != 0 {
		goto f7
	}
	if 18446744073709551609 <= uint64(cl) {
		goto f8
	}
	if 18446462598732840959 < uint64(l1-140737488355305) {
		L = cl
		goto A
	}
	hw = 3
	if ak == hw {
		goto f9
	}
	hx = 2
ga:
	c = hx
	goto a
f0:
	ht = hs
	goto f1
f7:
	L = cl & 4294967295
	goto A
f8:
	hu = 3
	if ak == hu {
		goto gb
	}
	hv = 2
gc:
	c = hv
	goto a
gb:
	hv = hu
	goto gc
f9:
	hx = hw
	goto ga
fY:
	if uint64(base.I64_extend_i32_u(hy)) < uint64(ew) {
		goto gd
	}
ge:
	hz = 3
	if ak == hz {
		goto gf
	}
	hA = 2
gg:
	c = hA
	goto a
gd:
	if dh&4194304 != 0 {
		goto gh
	}
	ey = 65535
gi:
	if uint64(ex) <= uint64(ey) {
		goto fZ
	}
	goto ge
gh:
	ey = 4294967295
	goto gi
gf:
	hA = hz
	goto gg
aa:
	bi = aa + cm<<4
	if guarded && uint64(bi) >= m.MaxMem || !guarded && uint64(bi)|(m.MemSize.Load()-uint64(bi+1808)) >= 1<<48 {
		panic(oob{})
	}
	kG = *(*int64)(unsafe.Add(a, uint64(bi)+1800))
	if kG == int64(uint64(L+7)>>12) {
		goto gj
	}
	eB = 48
	o = b + eB
	kI = m.G0
	D = kI - eB
	m.G0 = D
	eC = aa + 1800
	av = eC + int64(uint64(L)>>8)&262128
	if guarded && uint64(av) >= m.MaxMem || !guarded && uint64(av)|(m.MemSize.Load()-uint64(av+8)) >= 1<<48 {
		panic(oob{})
	}
	eD = *(*int64)(unsafe.Add(a, uint64(av)))
	eE = int64(uint64(L) >> 12)
	dv = L & 4095
	if uint64(dv) <= 4088 {
		goto gk
	}
	if eE != eD {
		goto gl
	}
	if !guarded && uint64(av)|(m.MemSize.Load()-uint64(av+16)) >= 1<<48 {
		panic(oob{})
	}
	kN = *(*int64)(unsafe.Add(a, uint64(av)+8))
	aA = kN + L
gm:
	bu = L | 4095 + 1
	bj = eC + int64(uint64(bu)>>8)&262128
	if guarded && uint64(bj) >= m.MaxMem || !guarded && uint64(bj)|(m.MemSize.Load()-uint64(bj+8)) >= 1<<48 {
		panic(oob{})
	}
	kO = *(*int64)(unsafe.Add(a, uint64(bj)))
	if kO == int64(uint64(bu)>>12) {
		goto gn
	}
	m.StepsLeft = d - 1
	Fn16485(m, D+32, aa, bu, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+42)) >= 1<<48 {
		panic(oob{})
	}
	hH = int32(*(*uint16)(unsafe.Add(a, uint64(D)+40)))
	if hH != 0 {
		goto gp
	}
	kQ = *(*int64)(unsafe.Add(a, uint64(D)+32))
	eF = kQ
gq:
	mD = 0
	if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(o)+8)) = uint16(mD)
	aQ = bu - L
	aR = eF - aQ
	if 7 < uint64(aQ) {
		goto gr
	}
	co = aR
gs:
	if guarded && uint64(co+7) >= m.MaxMem || !guarded && uint64(co+7)|(m.MemSize.Load()-uint64(co+7+1)) >= 1<<48 {
		panic(oob{})
	}
	kR = int64(*(*uint8)(unsafe.Add(a, uint64(co+7))))
	if 6 < uint64(aQ) {
		goto gt
	}
	cp = aR
gu:
	if guarded && uint64(cp+6) >= m.MaxMem || !guarded && uint64(cp+6)|(m.MemSize.Load()-uint64(cp+6+1)) >= 1<<48 {
		panic(oob{})
	}
	kS = int64(*(*uint8)(unsafe.Add(a, uint64(cp+6))))
	if 5 < uint64(aQ) {
		goto gv
	}
	cq = aR
gw:
	if guarded && uint64(cq+5) >= m.MaxMem || !guarded && uint64(cq+5)|(m.MemSize.Load()-uint64(cq+5+1)) >= 1<<48 {
		panic(oob{})
	}
	kT = int64(*(*uint8)(unsafe.Add(a, uint64(cq+5))))
	if 4 < uint64(aQ) {
		goto gx
	}
	cr = aR
gy:
	if guarded && uint64(cr+4) >= m.MaxMem || !guarded && uint64(cr+4)|(m.MemSize.Load()-uint64(cr+4+1)) >= 1<<48 {
		panic(oob{})
	}
	kU = int64(*(*uint8)(unsafe.Add(a, uint64(cr+4))))
	if 3 < uint64(aQ) {
		goto gz
	}
	cs = aR
gA:
	if guarded && uint64(cs+3) >= m.MaxMem || !guarded && uint64(cs+3)|(m.MemSize.Load()-uint64(cs+3+1)) >= 1<<48 {
		panic(oob{})
	}
	kV = int64(*(*uint8)(unsafe.Add(a, uint64(cs+3))))
	if 2 < uint64(aQ) {
		goto gB
	}
	ct = aR
gC:
	if guarded && uint64(ct+2) >= m.MaxMem || !guarded && uint64(ct+2)|(m.MemSize.Load()-uint64(ct+2+1)) >= 1<<48 {
		panic(oob{})
	}
	kW = int64(*(*uint8)(unsafe.Add(a, uint64(ct+2))))
	if 1 < uint64(aQ) {
		goto gD
	}
	cu = aR
gE:
	if guarded && uint64(cu+1) >= m.MaxMem || !guarded && uint64(cu+1)|(m.MemSize.Load()-uint64(cu+1+1)) >= 1<<48 {
		panic(oob{})
	}
	kX = int64(*(*uint8)(unsafe.Add(a, uint64(cu+1))))
	if L == bu {
		goto gF
	}
	cv = aA
gG:
	if guarded && uint64(cv) >= m.MaxMem || !guarded && uint64(cv)|(m.MemSize.Load()-uint64(cv+1)) >= 1<<48 {
		panic(oob{})
	}
	kY = int64(*(*uint8)(unsafe.Add(a, uint64(cv))))
	*(*int64)(unsafe.Add(a, uint64(o))) = kR<<56 | kS<<48 | kT<<40 | kU<<32 | kV<<24 | kW<<16 | kX<<8 | kY
o:
	m.G0 = D + 48
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+58)) >= 1<<48 {
		panic(oob{})
	}
	hI = int32(*(*uint16)(unsafe.Add(a, uint64(b)+56)))
	if hI != 0 {
		c = hI
		goto a
	}
	cw = b + 48
gH:
	if guarded && uint64(cw) >= m.MaxMem || !guarded && uint64(cw)|(m.MemSize.Load()-uint64(cw+8)) >= 1<<48 {
		panic(oob{})
	}
	kZ = *(*int64)(unsafe.Add(a, uint64(cw)))
	eG = kZ
	goto Q
fS:
	m.StepsLeft = d - 1
	Fn16485(m, b+96, aa, L, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+106)) >= 1<<48 {
		panic(oob{})
	}
	hB = int32(*(*uint16)(unsafe.Add(a, uint64(b)+104)))
	if hB != 0 {
		c = hB
		goto a
	}
	mB = *(*int32)(unsafe.Add(a, uint64(C)+180))
	hC = mB
	goto fT
fU:
	bh = eA & 4294967295
	goto fV
fW:
	m.StepsLeft = d - 1
	Fn16485(m, b+96, aa, bh, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+106)) >= 1<<48 {
		panic(oob{})
	}
	hD = int32(*(*uint16)(unsafe.Add(a, uint64(b)+104)))
	if hD != 0 {
		c = hD
		goto a
	}
	goto fX
gj:
	if !guarded && uint64(bi+1800)|(m.MemSize.Load()-uint64(bi+1800+16)) >= 1<<48 {
		panic(oob{})
	}
	kH = *(*int64)(unsafe.Add(a, uint64(bi+1800)+8))
	cw = kH + L
	goto gH
gp:
	if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(o)+8)) = uint16(hH)
	goto o
gI:
	if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(o)+8)) = uint16(hE)
	goto o
gk:
	if eE == eD {
		goto gJ
	}
	m.StepsLeft = d - 1
	Fn16485(m, D, aa, L, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+10)) >= 1<<48 {
		panic(oob{})
	}
	hE = int32(*(*uint16)(unsafe.Add(a, uint64(D)+8)))
	if hE != 0 {
		goto gI
	}
	kK = *(*int64)(unsafe.Add(a, uint64(D)))
	cn = kK + dv
gK:
	mC = 0
	if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(o)+8)) = uint16(mC)
	if guarded && uint64(cn) >= m.MaxMem || !guarded && uint64(cn)|(m.MemSize.Load()-uint64(cn+8)) >= 1<<48 {
		panic(oob{})
	}
	kL = *(*int64)(unsafe.Add(a, uint64(cn)))
	*(*int64)(unsafe.Add(a, uint64(o))) = kL
	goto o
gJ:
	if !guarded && uint64(av)|(m.MemSize.Load()-uint64(av+16)) >= 1<<48 {
		panic(oob{})
	}
	kJ = *(*int64)(unsafe.Add(a, uint64(av)+8))
	cn = kJ + L
	goto gK
gl:
	hF = 0
	m.StepsLeft = d - 1
	Fn16485(m, D+16, aa, L, hF)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+26)) >= 1<<48 {
		panic(oob{})
	}
	hG = int32(*(*uint16)(unsafe.Add(a, uint64(D)+24)))
	if hG != hF {
		if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+10)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint16)(unsafe.Add(a, uint64(o)+8)) = uint16(hG)
		goto o
	}
	kM = *(*int64)(unsafe.Add(a, uint64(D)+16))
	aA = kM + dv
	goto gm
gn:
	if !guarded && uint64(bj)|(m.MemSize.Load()-uint64(bj+16)) >= 1<<48 {
		panic(oob{})
	}
	kP = *(*int64)(unsafe.Add(a, uint64(bj)+8))
	eF = kP + bu
	goto gq
gr:
	co = aA
	goto gs
gt:
	cp = aA
	goto gu
gv:
	cq = aA
	goto gw
gx:
	cr = aA
	goto gy
gz:
	cs = aA
	goto gA
gB:
	ct = aA
	goto gC
gD:
	cu = aA
	goto gE
gF:
	cv = aR
	goto gG
gL:
	iz = 3
	if al == iz {
		goto gM
	}
	iA = 2
gN:
	c = iA
	goto a
gO:
	ix = 3
	if am == ix {
		goto gP
	}
	iy = 2
gQ:
	c = iy
	goto a
ac:
	mF = int32(*(*uint8)(unsafe.Add(a, uint64(aC)+138)))
	if mF&4 == 0 {
		goto ad
	}
	if p&7 == 0 {
		goto ad
	}
	aS = ac + 1800
	if guarded && uint64(aS+int64(uint64(p)>>8)&262128) >= m.MaxMem || !guarded && uint64(aS+int64(uint64(p)>>8)&262128)|(m.MemSize.Load()-uint64(aS+int64(uint64(p)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	k3 = *(*int64)(unsafe.Add(a, uint64(aS+int64(uint64(p)>>8)&262128)))
	if k3 != int64(uint64(p)>>12) {
		goto gR
	}
	hX = di
gS:
	eL = p + 7
	if hX != 0 {
		goto gT
	}
	bk = eL
gU:
	if guarded && uint64(aS+int64(uint64(bk)>>8)&262128) >= m.MaxMem || !guarded && uint64(aS+int64(uint64(bk)>>8)&262128)|(m.MemSize.Load()-uint64(aS+int64(uint64(bk)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	k4 = *(*int64)(unsafe.Add(a, uint64(aS+int64(uint64(bk)>>8)&262128)))
	if k4 != int64(uint64(bk)>>12) {
		goto gV
	}
gW:
	c = 4
	goto a
B:
	p = dy & 4294967295
	goto ac
p:
	eI = (aB - c2 + 32) & 4294967295
	eJ = eI + 7
	hT = *(*int32)(unsafe.Add(a, uint64(bv)+236))
	if dj&3072 == 1024 {
		goto gX
	}
	if uint64(base.I64_extend_i32_u(hT)) < uint64(eJ) {
		goto gL
	}
	goto B
R:
	if di != 0 {
		goto ae
	}
	if 18446462598732840959 < uint64(aB-140737488355296) {
		goto ae
	}
	hN = 3
	if al == hN {
		goto gY
	}
	hO = 2
gZ:
	c = hO
	goto a
c9:
	hJ = 3
	if al == hJ {
		goto g0
	}
	hK = 2
g1:
	c = hK
	goto a
g0:
	hK = hJ
	goto g1
g2:
	if 4 < uint32(al) {
		c2 = 0
		goto p
	}
	k2 = int64(*(*uint32)(unsafe.Add(a, uint64(bv)+220)))
	c2 = k2
	goto p
g3:
	k1 = *(*int64)(unsafe.Add(a, uint64(aC)+160))
	c2 = k1
	goto p
g4:
	k0 = *(*int64)(unsafe.Add(a, uint64(aC)+152))
	c2 = k0
	goto p
da:
	switch al - 5 {
	case 0:
		goto g4
	case 1:
		goto g3
	default:
		goto g2
	}
db:
	hM = hL
	goto dc
ae:
	if di != 0 {
		goto B
	}
	if 18446744073709551609 <= uint64(dy) {
		goto g5
	}
	if 18446462598732840959 < uint64(aB-140737488355289) {
		p = dy
		goto ac
	}
	hR = 3
	if al == hR {
		goto g6
	}
	hS = 2
g7:
	c = hS
	goto a
gY:
	hO = hN
	goto gZ
g5:
	hP = 3
	if al == hP {
		goto g8
	}
	hQ = 2
g9:
	c = hQ
	goto a
g8:
	hQ = hP
	goto g9
g6:
	hS = hR
	goto g7
gX:
	if uint64(base.I64_extend_i32_u(hT)) < uint64(eI) {
		goto ha
	}
hb:
	hU = 3
	if al == hU {
		goto hc
	}
	hV = 2
hd:
	c = hV
	goto a
ha:
	if dj&4194304 != 0 {
		goto he
	}
	eK = 65535
hf:
	if uint64(eJ) <= uint64(eK) {
		goto B
	}
	goto hb
he:
	eK = 4294967295
	goto hf
hc:
	hV = hU
	goto hd
ad:
	bl = ac + int64(uint64(p)>>8)&262128
	if guarded && uint64(bl) >= m.MaxMem || !guarded && uint64(bl)|(m.MemSize.Load()-uint64(bl+1808)) >= 1<<48 {
		panic(oob{})
	}
	k5 = *(*int64)(unsafe.Add(a, uint64(bl)+1800))
	if k5 == int64(uint64(p+7)>>12) {
		goto hg
	}
	q = b + 72
	k7 = m.G0
	E = k7 - 48
	m.G0 = E
	eM = ac + 1800
	aw = eM + int64(uint64(p)>>8)&262128
	if guarded && uint64(aw) >= m.MaxMem || !guarded && uint64(aw)|(m.MemSize.Load()-uint64(aw+8)) >= 1<<48 {
		panic(oob{})
	}
	eN = *(*int64)(unsafe.Add(a, uint64(aw)))
	eO = int64(uint64(p) >> 12)
	dz = p & 4095
	if uint64(dz) <= 4088 {
		goto hh
	}
	if eO != eN {
		goto hi
	}
	if !guarded && uint64(aw)|(m.MemSize.Load()-uint64(aw+16)) >= 1<<48 {
		panic(oob{})
	}
	lc = *(*int64)(unsafe.Add(a, uint64(aw)+8))
	aD = lc + p
hj:
	bw = p | 4095 + 1
	bm = eM + int64(uint64(bw)>>8)&262128
	if guarded && uint64(bm) >= m.MaxMem || !guarded && uint64(bm)|(m.MemSize.Load()-uint64(bm+8)) >= 1<<48 {
		panic(oob{})
	}
	ld = *(*int64)(unsafe.Add(a, uint64(bm)))
	if ld == int64(uint64(bw)>>12) {
		goto hk
	}
	m.StepsLeft = d - 1
	Fn16485(m, E+32, ac, bw, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(E) >= m.MaxMem || !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+42)) >= 1<<48 {
		panic(oob{})
	}
	h2 = int32(*(*uint16)(unsafe.Add(a, uint64(E)+40)))
	if h2 != 0 {
		goto hl
	}
	lf = *(*int64)(unsafe.Add(a, uint64(E)+32))
	eP = lf
hm:
	mI = 0
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(q)+8)) = uint16(mI)
	aT = bw - p
	aU = eP - aT
	if 7 < uint64(aT) {
		goto hn
	}
	cy = aU
ho:
	if guarded && uint64(cy+7) >= m.MaxMem || !guarded && uint64(cy+7)|(m.MemSize.Load()-uint64(cy+7+1)) >= 1<<48 {
		panic(oob{})
	}
	lg = int64(*(*uint8)(unsafe.Add(a, uint64(cy+7))))
	if 6 < uint64(aT) {
		goto hp
	}
	cz = aU
hq:
	if guarded && uint64(cz+6) >= m.MaxMem || !guarded && uint64(cz+6)|(m.MemSize.Load()-uint64(cz+6+1)) >= 1<<48 {
		panic(oob{})
	}
	lh = int64(*(*uint8)(unsafe.Add(a, uint64(cz+6))))
	if 5 < uint64(aT) {
		goto hr
	}
	cA = aU
hs:
	if guarded && uint64(cA+5) >= m.MaxMem || !guarded && uint64(cA+5)|(m.MemSize.Load()-uint64(cA+5+1)) >= 1<<48 {
		panic(oob{})
	}
	li = int64(*(*uint8)(unsafe.Add(a, uint64(cA+5))))
	if 4 < uint64(aT) {
		goto ht
	}
	cB = aU
hu:
	if guarded && uint64(cB+4) >= m.MaxMem || !guarded && uint64(cB+4)|(m.MemSize.Load()-uint64(cB+4+1)) >= 1<<48 {
		panic(oob{})
	}
	lj = int64(*(*uint8)(unsafe.Add(a, uint64(cB+4))))
	if 3 < uint64(aT) {
		goto hv
	}
	cC = aU
hw:
	if guarded && uint64(cC+3) >= m.MaxMem || !guarded && uint64(cC+3)|(m.MemSize.Load()-uint64(cC+3+1)) >= 1<<48 {
		panic(oob{})
	}
	lk = int64(*(*uint8)(unsafe.Add(a, uint64(cC+3))))
	if 2 < uint64(aT) {
		goto hx
	}
	cD = aU
hy:
	if guarded && uint64(cD+2) >= m.MaxMem || !guarded && uint64(cD+2)|(m.MemSize.Load()-uint64(cD+2+1)) >= 1<<48 {
		panic(oob{})
	}
	ll = int64(*(*uint8)(unsafe.Add(a, uint64(cD+2))))
	if 1 < uint64(aT) {
		goto hz
	}
	cE = aU
hA:
	if guarded && uint64(cE+1) >= m.MaxMem || !guarded && uint64(cE+1)|(m.MemSize.Load()-uint64(cE+1+1)) >= 1<<48 {
		panic(oob{})
	}
	lm = int64(*(*uint8)(unsafe.Add(a, uint64(cE+1))))
	if p == bw {
		goto hB
	}
	cF = aD
hC:
	if guarded && uint64(cF) >= m.MaxMem || !guarded && uint64(cF)|(m.MemSize.Load()-uint64(cF+1)) >= 1<<48 {
		panic(oob{})
	}
	ln = int64(*(*uint8)(unsafe.Add(a, uint64(cF))))
	*(*int64)(unsafe.Add(a, uint64(q))) = lg<<56 | lh<<48 | li<<40 | lj<<32 | lk<<24 | ll<<16 | lm<<8 | ln
q:
	m.G0 = E + 48
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+82)) >= 1<<48 {
		panic(oob{})
	}
	h3 = int32(*(*uint16)(unsafe.Add(a, uint64(b)+80)))
	if h3 != 0 {
		c = h3
		goto a
	}
	cG = b + 72
hD:
	dB = base.I32_wrap_i64(dw) + int32(uint32(mE)>>11)
	aV = e + 320 + base.I64_extend_i32_u(dB)&7<<4
	if guarded && uint64(cG) >= m.MaxMem || !guarded && uint64(cG)|(m.MemSize.Load()-uint64(cG+8)) >= 1<<48 {
		panic(oob{})
	}
	lo = *(*int64)(unsafe.Add(a, uint64(cG)))
	if guarded && uint64(aV) >= m.MaxMem || !guarded && uint64(aV)|(m.MemSize.Load()-uint64(aV+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aV))) = lo
	eQ = aB + 40
	ad = *(*int64)(unsafe.Add(a, uint64(l0)+16))
	if guarded && uint64(ad+9419456) >= m.MaxMem || !guarded && uint64(ad+9419456)|(m.MemSize.Load()-uint64(ad+9419456+1)) >= 1<<48 {
		panic(oob{})
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint64(ad+9419456))))
	aE = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(aE) >= m.MaxMem || !guarded && uint64(aE)|(m.MemSize.Load()-uint64(aE+184)) >= 1<<48 {
		panic(oob{})
	}
	dk = *(*int32)(unsafe.Add(a, uint64(aE)+180))
	if dk == 0 {
		goto af
	}
	if am == 0 {
		goto af
	}
	bx = aE + base.I64_extend_i32_u(am-1)&255<<2
	if guarded && uint64(bx) >= m.MaxMem || !guarded && uint64(bx)|(m.MemSize.Load()-uint64(bx+264)) >= 1<<48 {
		panic(oob{})
	}
	dl = *(*int32)(unsafe.Add(a, uint64(bx)+260))
	if dl&32768 == 0 {
		goto hE
	}
	if dl&2560 != 2048 {
		goto hF
	}
	h6 = 3
	if am == h6 {
		goto hG
	}
	h7 = 2
hH:
	c = h7
	goto a
gR:
	m.StepsLeft = d - 1
	Fn16485(m, b+96, ac, p, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+106)) >= 1<<48 {
		panic(oob{})
	}
	hW = int32(*(*uint16)(unsafe.Add(a, uint64(b)+104)))
	if hW != 0 {
		c = hW
		goto a
	}
	mG = *(*int32)(unsafe.Add(a, uint64(aC)+180))
	hX = mG
	goto gS
gT:
	bk = eL & 4294967295
	goto gU
gV:
	m.StepsLeft = d - 1
	Fn16485(m, b+96, ac, bk, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+106)) >= 1<<48 {
		panic(oob{})
	}
	hY = int32(*(*uint16)(unsafe.Add(a, uint64(b)+104)))
	if hY != 0 {
		c = hY
		goto a
	}
	goto gW
hg:
	if !guarded && uint64(bl+1800)|(m.MemSize.Load()-uint64(bl+1800+16)) >= 1<<48 {
		panic(oob{})
	}
	k6 = *(*int64)(unsafe.Add(a, uint64(bl+1800)+8))
	cG = k6 + p
	goto hD
hl:
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(q)+8)) = uint16(h2)
	goto q
hI:
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(q)+8)) = uint16(hZ)
	goto q
hh:
	if eO == eN {
		goto hJ
	}
	m.StepsLeft = d - 1
	Fn16485(m, E, ac, p, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(E) >= m.MaxMem || !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+10)) >= 1<<48 {
		panic(oob{})
	}
	hZ = int32(*(*uint16)(unsafe.Add(a, uint64(E)+8)))
	if hZ != 0 {
		goto hI
	}
	k9 = *(*int64)(unsafe.Add(a, uint64(E)))
	cx = k9 + dz
hK:
	mH = 0
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(q)+8)) = uint16(mH)
	if guarded && uint64(cx) >= m.MaxMem || !guarded && uint64(cx)|(m.MemSize.Load()-uint64(cx+8)) >= 1<<48 {
		panic(oob{})
	}
	la = *(*int64)(unsafe.Add(a, uint64(cx)))
	*(*int64)(unsafe.Add(a, uint64(q))) = la
	goto q
hJ:
	if !guarded && uint64(aw)|(m.MemSize.Load()-uint64(aw+16)) >= 1<<48 {
		panic(oob{})
	}
	k8 = *(*int64)(unsafe.Add(a, uint64(aw)+8))
	cx = k8 + p
	goto hK
hi:
	h0 = 0
	m.StepsLeft = d - 1
	Fn16485(m, E+16, ac, p, h0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(E) >= m.MaxMem || !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+26)) >= 1<<48 {
		panic(oob{})
	}
	h1 = int32(*(*uint16)(unsafe.Add(a, uint64(E)+24)))
	if h1 != h0 {
		if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+10)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint16)(unsafe.Add(a, uint64(q)+8)) = uint16(h1)
		goto q
	}
	lb = *(*int64)(unsafe.Add(a, uint64(E)+16))
	aD = lb + dz
	goto hj
hk:
	if !guarded && uint64(bm)|(m.MemSize.Load()-uint64(bm+16)) >= 1<<48 {
		panic(oob{})
	}
	le = *(*int64)(unsafe.Add(a, uint64(bm)+8))
	eP = le + bw
	goto hm
hn:
	cy = aD
	goto ho
hp:
	cz = aD
	goto hq
hr:
	cA = aD
	goto hs
ht:
	cB = aD
	goto hu
hv:
	cC = aD
	goto hw
hx:
	cD = aD
	goto hy
hz:
	cE = aD
	goto hA
hB:
	cF = aU
	goto hC
ag:
	mJ = int32(*(*uint8)(unsafe.Add(a, uint64(aE)+138)))
	if mJ&4 == 0 {
		goto ah
	}
	if F&1 == 0 {
		goto ah
	}
	aW = ad + 1800
	if guarded && uint64(aW+int64(uint64(F)>>8)&262128) >= m.MaxMem || !guarded && uint64(aW+int64(uint64(F)>>8)&262128)|(m.MemSize.Load()-uint64(aW+int64(uint64(F)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	ls = *(*int64)(unsafe.Add(a, uint64(aW+int64(uint64(F)>>8)&262128)))
	if ls != int64(uint64(F)>>12) {
		goto hL
	}
	ij = dk
hM:
	eS = F + 1
	if ij != 0 {
		goto hN
	}
	bn = eS
hO:
	if guarded && uint64(aW+int64(uint64(bn)>>8)&262128) >= m.MaxMem || !guarded && uint64(aW+int64(uint64(bn)>>8)&262128)|(m.MemSize.Load()-uint64(aW+int64(uint64(bn)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	lt = *(*int64)(unsafe.Add(a, uint64(aW+int64(uint64(bn)>>8)&262128)))
	if lt != int64(uint64(bn)>>12) {
		goto hP
	}
hQ:
	c = 4
	goto a
C:
	F = eQ & 4294967295
	goto ag
r:
	dA = (aB - c3 + 40) & 4294967295
	ie = *(*int32)(unsafe.Add(a, uint64(bx)+236))
	if dl&3072 == 1024 {
		goto hR
	}
	if uint64(base.I64_extend_i32_u(ie)) <= uint64(dA) {
		goto gO
	}
	goto C
af:
	if dk != 0 {
		goto ai
	}
	if 18446462598732840959 < uint64(aB-140737488355288) {
		goto ai
	}
	h8 = 3
	if am == h8 {
		goto hS
	}
	h9 = 2
hT:
	c = h9
	goto a
hE:
	h4 = 3
	if am == h4 {
		goto hU
	}
	h5 = 2
hV:
	c = h5
	goto a
hU:
	h5 = h4
	goto hV
hW:
	if 4 < uint32(am) {
		c3 = 0
		goto r
	}
	lr = int64(*(*uint32)(unsafe.Add(a, uint64(bx)+220)))
	c3 = lr
	goto r
hX:
	lq = *(*int64)(unsafe.Add(a, uint64(aE)+160))
	c3 = lq
	goto r
hY:
	lp = *(*int64)(unsafe.Add(a, uint64(aE)+152))
	c3 = lp
	goto r
hF:
	switch am - 5 {
	case 0:
		goto hY
	case 1:
		goto hX
	default:
		goto hW
	}
hG:
	h7 = h6
	goto hH
ai:
	if dk != 0 {
		goto C
	}
	if aB == -41 {
		goto hZ
	}
	if 18446462598732840959 < uint64(aB-140737488355287) {
		F = eQ
		goto ag
	}
	ic = 3
	if am == ic {
		goto h0
	}
	id = 2
h1:
	c = id
	goto a
hS:
	h9 = h8
	goto hT
hZ:
	ia = 3
	if am == ia {
		goto h2
	}
	ib = 2
h3:
	c = ib
	goto a
h2:
	ib = ia
	goto h3
h0:
	id = ic
	goto h1
hR:
	if uint64(base.I64_extend_i32_u(ie)) < uint64(dA) {
		goto h4
	}
h5:
	ig = 3
	if am == ig {
		goto h6
	}
	ih = 2
h7:
	c = ih
	goto a
h4:
	if dl&4194304 != 0 {
		goto h8
	}
	eR = 65535
h9:
	if uint64(dA) < uint64(eR) {
		goto C
	}
	goto h5
h8:
	eR = 4294967295
	goto h9
h6:
	ih = ig
	goto h7
ah:
	bo = ad + int64(uint64(F)>>8)&262128
	if guarded && uint64(bo) >= m.MaxMem || !guarded && uint64(bo)|(m.MemSize.Load()-uint64(bo+1808)) >= 1<<48 {
		panic(oob{})
	}
	lu = *(*int64)(unsafe.Add(a, uint64(bo)+1800))
	if lu == int64(uint64(F+1)>>12) {
		goto ia
	}
	r = b + 92
	lw = m.G0
	G = lw - 48
	m.G0 = G
	eT = ad + 1800
	ax = eT + int64(uint64(F)>>8)&262128
	if guarded && uint64(ax) >= m.MaxMem || !guarded && uint64(ax)|(m.MemSize.Load()-uint64(ax+8)) >= 1<<48 {
		panic(oob{})
	}
	eU = *(*int64)(unsafe.Add(a, uint64(ax)))
	eV = int64(uint64(F) >> 12)
	eW = 4095
	eX = F & eW
	if eX != eW {
		goto ib
	}
	if eU != eV {
		goto ic
	}
	if !guarded && uint64(ax)|(m.MemSize.Load()-uint64(ax+16)) >= 1<<48 {
		panic(oob{})
	}
	lA = *(*int64)(unsafe.Add(a, uint64(ax)+8))
	cI = lA + F
id:
	c4 = F + 1
	bp = eT + int64(uint64(c4)>>8)&262128
	if guarded && uint64(bp) >= m.MaxMem || !guarded && uint64(bp)|(m.MemSize.Load()-uint64(bp+8)) >= 1<<48 {
		panic(oob{})
	}
	lB = *(*int64)(unsafe.Add(a, uint64(bp)))
	if lB == int64(uint64(c4)>>12) {
		goto ie
	}
	m.StepsLeft = d - 1
	Fn16485(m, G+32, ad, c4, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(G) >= m.MaxMem || !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+42)) >= 1<<48 {
		panic(oob{})
	}
	io = int32(*(*uint16)(unsafe.Add(a, uint64(G)+40)))
	if io != 0 {
		goto ig
	}
	lD = *(*int64)(unsafe.Add(a, uint64(G)+32))
	cJ = lD
ih:
	mN = 0
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(r)+2)) = uint16(mN)
	if guarded && uint64(cI) >= m.MaxMem || !guarded && uint64(cI)|(m.MemSize.Load()-uint64(cI+1)) >= 1<<48 {
		panic(oob{})
	}
	mO = int32(*(*uint8)(unsafe.Add(a, uint64(cI))))
	if guarded && uint64(cJ) >= m.MaxMem || !guarded && uint64(cJ)|(m.MemSize.Load()-uint64(cJ+1)) >= 1<<48 {
		panic(oob{})
	}
	mP = int32(*(*uint8)(unsafe.Add(a, uint64(cJ))))
	mQ = mO | mP<<8
	*(*uint16)(unsafe.Add(a, uint64(r))) = uint16(mQ)
s:
	m.G0 = G + 48
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+96)) >= 1<<48 {
		panic(oob{})
	}
	ip = int32(*(*uint16)(unsafe.Add(a, uint64(b)+94)))
	if ip != 0 {
		c = ip
		goto a
	}
	cK = b + 92
ii:
	if guarded && uint64(cK) >= m.MaxMem || !guarded && uint64(cK)|(m.MemSize.Load()-uint64(cK+2)) >= 1<<48 {
		panic(oob{})
	}
	iq = int32(*(*uint16)(unsafe.Add(a, uint64(cK))))
	if !guarded && uint64(aV)|(m.MemSize.Load()-uint64(aV+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(aV)+8)) = uint16(iq)
	if int32(uint32(l3&255)>>(uint(dB&7)%32))&1 == 0 {
		dm = 3
		goto D
	}
	ir = 32767
	is = iq & ir
	if is == ir {
		dm = 2
		goto D
	}
	eY = *(*int64)(unsafe.Add(a, uint64(aV)))
	if eY == 0 {
		goto ij
	}
	it = -2
ik:
	if is == 0 {
		dm = it
		goto D
	}
	if 0 <= eY {
		goto il
	}
	iu = 0
im:
	dm = iu
D:
	mR = int32(*(*uint16)(unsafe.Add(a, uint64(e)+300)))
	iv = 3
	iw = dB << 1 & 14
	mS = int32(int64(mR&int32(int64(iv<<(uint(iw)%32))^int64(int32(-1)))) | int64(dm&iv<<(uint(iw)%32)))
	*(*uint16)(unsafe.Add(a, uint64(e)+300)) = uint16(mS)
	eZ = dx + 16
	if eZ == 128 {
		c = 0
		goto a
	}
	dw = dw + 1
	dx = eZ
	goto c8
hL:
	m.StepsLeft = d - 1
	Fn16485(m, b+96, ad, F, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+106)) >= 1<<48 {
		panic(oob{})
	}
	ii = int32(*(*uint16)(unsafe.Add(a, uint64(b)+104)))
	if ii != 0 {
		c = ii
		goto a
	}
	mK = *(*int32)(unsafe.Add(a, uint64(aE)+180))
	ij = mK
	goto hM
hN:
	bn = eS & 4294967294
	goto hO
hP:
	m.StepsLeft = d - 1
	Fn16485(m, b+96, ad, bn, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+106)) >= 1<<48 {
		panic(oob{})
	}
	ik = int32(*(*uint16)(unsafe.Add(a, uint64(b)+104)))
	if ik != 0 {
		c = ik
		goto a
	}
	goto hQ
ia:
	if !guarded && uint64(bo+1800)|(m.MemSize.Load()-uint64(bo+1800+16)) >= 1<<48 {
		panic(oob{})
	}
	lv = *(*int64)(unsafe.Add(a, uint64(bo+1800)+8))
	cK = lv + F
	goto ii
ib:
	if eU == eV {
		goto in
	}
	m.StepsLeft = d - 1
	Fn16485(m, G, ad, F, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(G) >= m.MaxMem || !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+10)) >= 1<<48 {
		panic(oob{})
	}
	il = int32(*(*uint16)(unsafe.Add(a, uint64(G)+8)))
	if il != 0 {
		goto io
	}
	ly = *(*int64)(unsafe.Add(a, uint64(G)))
	cH = ly + eX
ip:
	mL = 0
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(r)+2)) = uint16(mL)
	if guarded && uint64(cH) >= m.MaxMem || !guarded && uint64(cH)|(m.MemSize.Load()-uint64(cH+2)) >= 1<<48 {
		panic(oob{})
	}
	mM = int32(*(*uint16)(unsafe.Add(a, uint64(cH))))
	*(*uint16)(unsafe.Add(a, uint64(r))) = uint16(mM)
	goto s
io:
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(r)+2)) = uint16(il)
	goto s
in:
	if !guarded && uint64(ax)|(m.MemSize.Load()-uint64(ax+16)) >= 1<<48 {
		panic(oob{})
	}
	lx = *(*int64)(unsafe.Add(a, uint64(ax)+8))
	cH = lx + F
	goto ip
ic:
	im = 0
	m.StepsLeft = d - 1
	Fn16485(m, G+16, ad, F, im)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(G) >= m.MaxMem || !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+26)) >= 1<<48 {
		panic(oob{})
	}
	in = int32(*(*uint16)(unsafe.Add(a, uint64(G)+24)))
	if in != im {
		if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+4)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint16)(unsafe.Add(a, uint64(r)+2)) = uint16(in)
		goto s
	}
	lz = *(*int64)(unsafe.Add(a, uint64(G)+16))
	cI = lz + 4095
	goto id
ig:
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(r)+2)) = uint16(io)
	goto s
ie:
	if !guarded && uint64(bp)|(m.MemSize.Load()-uint64(bp+16)) >= 1<<48 {
		panic(oob{})
	}
	lC = *(*int64)(unsafe.Add(a, uint64(bp)+8))
	cJ = lC + c4
	goto ih
ij:
	it = 1
	goto ik
il:
	iu = -2
	goto im
gP:
	iy = ix
	goto gQ
gM:
	iA = iz
	goto gN
c6:
	iC = iB
	goto c7
c3:
	iE = iD
	goto c4
ci:
	iG = iF
	goto cj
bP:
	iI = iH
	goto bQ
a6:
	iK = iJ
	goto a7
aw:
	iM = iL
	goto ax
}
func Fn17849(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var iv, fm, eZ, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI int32
	var iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY int32
	var iZ, i0, i1, i2, i3, i4, i5, i6, i7, fn, i8, i9, ja, jb, jc, jd int32
	var je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt int32
	var ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ int32
	var jK, e0, jL, jM, cd, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX int32
	var jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, e1, kb, kc int32
	var ce, kd, ke, kf, kg, kh, ki, kj, kk, e2, kl, km, cf, kn, ko, kp int32
	var kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, fo, fp, kD int32
	var kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT int32
	var kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9 int32
	var la, lb, e3, fq, e4, cg, fr, lc, ld, ch, e5, e6, le, lf, lg, lh int32
	var li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx int32
	var e7, ly, lz, ci, lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL int32
	var lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l5, l6 int32
	var l7, l8, l9, ma, mb, mc, md, me, mf, mg, mh, cj, fs, mi, mj, ft int32
	var fu, mk, ml, mm int32
	var mn, mo, K, ck, fv, L, cl, mp, fw, fx, p, cm, mq, fy, N, cn int64
	var fz, bz, co, fA, bA, cp, fB, bB, cq, mr, O, cr, fC, P, cs, ms int64
	var fD, fE, q, ct, fF, Q, cu, mt, fG, fH, r, R, cv, fI, S, cw int64
	var mu, fJ, fK, s, cx, mv, fL, T, cy, fM, bC, cz, fN, bD, cA, fO int64
	var bE, cB, mw, mx, cC, fP, U, cD, my, fQ, fR, i, cE, mz, fS, t int64
	var cF, fT, V, e8, cG, fU, W, cH, fV, X, cI, mA, fW, u, cJ, cK int64
	var fX, Y, fY, cL, fZ, Z, v, f0, aa, cM, f1, ab, f2, ac, cN, f3 int64
	var ad, f4, ae, cO, f5, af, f6, ag, cP, f7, ah, cQ, f8, ai, cR, mB int64
	var f9, ga, aj, gb, ak, al, b, cS, gc, bF, cT, mC, am, cU, gd, an int64
	var cV, mD, ge, gf, w, cW, mE, gg, ao, cX, gh, bG, cY, gi, bH, cZ int64
	var gj, gk, bI, c0, mF, mG, ap, c1, gl, aq, c2, mH, gm, gn, x, c3 int64
	var gp, ar, c4, gq, as, c5, mI, gr, e9, gs, j, c6, c7, mJ, gt, d int64
	var fa, c8, gu, at, c9, mK, gv, gw, y, da, gx, au, db, gy, av, dc int64
	var gz, aw, dd, gA, ax, de, gB, ay, az, df, gC, aA, dg, gD, aB, dh int64
	var gE, aC, di, gF, aD, dj, gG, aE, dk, gH, aF, dl, mL, gI, z, A int64
	var dm, gJ, aG, gK, dn, gL, aH, gM, do, mM, gN, gO, gP, gQ, fb, k int64
	var dp, dq, mN, gR, e, fc, dr, gS, aI, ds, gT, aJ, dt, mO, gU, fd int64
	var B, du, gV, aK, dv, gW, aL, dw, mP, gX, fe, gY, l, dx, dy, mQ int64
	var gZ, f, ff, dz, g0, aM, dA, g1, aN, dB, g2, aO, dC, g3, aP, dD int64
	var mR, g4, bJ, C, dE, g5, aQ, dF, g6, aR, dG, g7, aS, dH, g8, aT int64
	var dI, g9, aU, aV, dJ, ha, aW, dK, hb, aX, dL, hc, aY, dM, hd, aZ int64
	var dN, he, a0, dO, mS, hf, a1, D, dP, hg, a2, dQ, mT, hh, hi, E int64
	var dR, hj, a3, dS, hk, a4, dT, hl, a5, dU, hm, a6, dV, mU, hn, bK int64
	var a7, dW, ho, bL, dX, hp, bM, dY, hq, bN, dZ, hr, bO, d0, hs, bP int64
	var d1, ht, bQ, d2, hu, bR, d3, hv, bS, d4, hw, bT, d5, hx, bU, d6 int64
	var mV, hy, mW, F, d7, mX, hz, G, d8, hA, a8, hB, d9, hC, hD, a9 int64
	var hE, ea, mY, hF, hG, hH, eb, fg, fh, g, bV, ec, mZ, hI, ed, n int64
	var ee, hJ, ba, hK, ef, hL, bb, eg, hM, bc, eh, hN, bd, ei, hO, be int64
	var ej, hP, bf, bg, ek, hQ, bh, el, hR, bi, em, hS, bj, en, hT, bk int64
	var eo, hU, bl, ep, m0, hV, bm, H, eq, hW, bn, er, hX, bo, es, m1 int64
	var hY, fi, hZ, et, o, eu, m2, h0, h, fj, ev, h1, bp, ew, h2, bq int64
	var ex, h3, br, ey, h4, bs, ez, h5, bt, eA, m3, h6, bu, I, eB, h7 int64
	var bv, eC, m4, h8, h9, bw, eD, ia, bW, eE, ib, bX, eF, ic, bY, eG int64
	var id, bZ, eH, ie, b0, eI, ig, b1, eJ, ih, b2, eK, ii, b3, eL, ij int64
	var b4, eM, ik, b5, eN, il, b6, eO, im, b7, eP, in, b8, eQ, io, b9 int64
	var eR, ip, ca, eS, iq, cb, eT, m5, bx, eU, m6, ir, eV, fk, J, eW int64
	var m7, is, fl, it, by, eX, iu, cc, eY, m8 int64
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[160]))) >= 1<<48 {
		panic(oob{})
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[161]))))
	if iv == 0 {
		goto y
	}
	if l2&255 == 0 {
		goto y
	}
	if uint32((l2-3)&255) <= 1 {
		goto S
	}
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+16)) >= 1<<48 {
		panic(oob{})
	}
	mn = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	mo = *(*int64)(unsafe.Add(a, uint64(l1)))
	eZ = l2 - 1
	K = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if 32767 < uint64(K) {
		fx = K
		goto z
	}
	ck = *(*int64)(unsafe.Add(a, uint64(l0)))
	iw = 32
	if guarded && uint64(ck+K) >= m.MaxMem || !guarded && uint64(ck+K)|(m.MemSize.Load()-uint64(ck+K+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ck+K))) = uint8(iw)
	fv = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	L = fv + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = L
	if 32766 < uint64(fv) {
		fx = L
		goto z
	}
	cl = *(*int64)(unsafe.Add(a, uint64(l0)))
	ix = 0
	if guarded && uint64(cl+L) >= m.MaxMem || !guarded && uint64(cl+L)|(m.MemSize.Load()-uint64(cl+L+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cl+L))) = uint8(ix)
	mp = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	fw = mp + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = fw
	p = fw
T:
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[162]))) >= 1<<48 {
		panic(oob{})
	}
	iz = int32(*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[163]))))
	if iz != 0 {
		goto U
	}
	N = p
V:
	if 32767 < uint64(N) {
		goto c
	}
	cn = *(*int64)(unsafe.Add(a, uint64(l0)))
	iB = 53
	if guarded && uint64(cn+N) >= m.MaxMem || !guarded && uint64(cn+N)|(m.MemSize.Load()-uint64(cn+N+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cn+N))) = uint8(iB)
	fz = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bz = fz + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bz
	if 32766 < uint64(fz) {
		goto c
	}
	co = *(*int64)(unsafe.Add(a, uint64(l0)))
	iC = 2
	if guarded && uint64(co+bz) >= m.MaxMem || !guarded && uint64(co+bz)|(m.MemSize.Load()-uint64(co+bz+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(co+bz))) = uint8(iC)
	fA = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bA = fA + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bA
	if 32767 <= uint64(fA) {
		goto c
	}
	cp = *(*int64)(unsafe.Add(a, uint64(l0)))
	iD = eZ<<2 - 124
	if guarded && uint64(cp+bA) >= m.MaxMem || !guarded && uint64(cp+bA)|(m.MemSize.Load()-uint64(cp+bA+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cp+bA))) = uint8(iD)
	fB = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bB = fB + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bB
	if 32767 <= uint64(fB) {
		goto c
	}
	cq = *(*int64)(unsafe.Add(a, uint64(l0)))
	iE = 2
	if guarded && uint64(cq+bB) >= m.MaxMem || !guarded && uint64(cq+bB)|(m.MemSize.Load()-uint64(cq+bB+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cq+bB))) = uint8(iE)
	mr = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = mr + 1
W:
	iH = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[164])))
	if uint32(iH) < 31 {
		goto X
	}
Y:
	O = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if 32767 < uint64(O) {
		fE = O
		goto A
	}
	cr = *(*int64)(unsafe.Add(a, uint64(l0)))
	iI = 33
	if guarded && uint64(cr+O) >= m.MaxMem || !guarded && uint64(cr+O)|(m.MemSize.Load()-uint64(cr+O+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cr+O))) = uint8(iI)
	fC = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	P = fC + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = P
	if 32766 < uint64(fC) {
		fE = P
		goto A
	}
	cs = *(*int64)(unsafe.Add(a, uint64(l0)))
	iJ = 31
	if guarded && uint64(cs+P) >= m.MaxMem || !guarded && uint64(cs+P)|(m.MemSize.Load()-uint64(cs+P+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cs+P))) = uint8(iJ)
	ms = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	fD = ms + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = fD
	q = fD
Z:
	iL = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[164])))
	if uint32(iL) < 6 {
		goto aa
	}
ab:
	if 32767 < uint64(q) {
		fH = q
		goto B
	}
	ct = *(*int64)(unsafe.Add(a, uint64(l0)))
	iM = 32
	if guarded && uint64(ct+q) >= m.MaxMem || !guarded && uint64(ct+q)|(m.MemSize.Load()-uint64(ct+q+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ct+q))) = uint8(iM)
	fF = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	Q = fF + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = Q
	if 32766 < uint64(fF) {
		fH = Q
		goto B
	}
	cu = *(*int64)(unsafe.Add(a, uint64(l0)))
	iN = 6
	if guarded && uint64(cu+Q) >= m.MaxMem || !guarded && uint64(cu+Q)|(m.MemSize.Load()-uint64(cu+Q+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cu+Q))) = uint8(iN)
	mt = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	fG = mt + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = fG
	r = fG
ac:
	if uint32(l2&255) < 5 {
		goto ad
	}
	if 32767 < uint64(r) {
		fR = r
		goto C
	}
	cC = *(*int64)(unsafe.Add(a, uint64(l0)))
	i0 = 32
	if guarded && uint64(cC+r) >= m.MaxMem || !guarded && uint64(cC+r)|(m.MemSize.Load()-uint64(cC+r+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cC+r))) = uint8(i0)
	fP = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	U = fP + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = U
	if 32766 < uint64(fP) {
		fR = U
		goto C
	}
	cD = *(*int64)(unsafe.Add(a, uint64(l0)))
	i1 = 0
	if guarded && uint64(cD+U) >= m.MaxMem || !guarded && uint64(cD+U)|(m.MemSize.Load()-uint64(cD+U+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cD+U))) = uint8(i1)
	my = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	fQ = my + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = fQ
	i = fQ
ae:
	i3 = int32(*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[163]))))
	if i3 != 0 {
		goto af
	}
	t = i
ag:
	if 32767 < uint64(t) {
		e8 = t
		goto D
	}
	cF = *(*int64)(unsafe.Add(a, uint64(l0)))
	i5 = 41
	if guarded && uint64(cF+t) >= m.MaxMem || !guarded && uint64(cF+t)|(m.MemSize.Load()-uint64(cF+t+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cF+t))) = uint8(i5)
	fT = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	V = fT + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = V
	if uint64(fT) < 32767 {
		goto ah
	}
	e8 = V
D:
	i6 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[165]))) = uint8(i6)
	cJ = e8
q:
	i9 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[165]))) = uint8(i9)
	fY = cJ
ai:
	f0 = fY
	aa = l0 + 4660
aj:
	jc = 0
	if guarded && uint64(aa) >= m.MaxMem || !guarded && uint64(aa)|(m.MemSize.Load()-uint64(aa+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aa))) = uint8(jc)
	f2 = f0
	ac = aa
ak:
	je = 0
	if guarded && uint64(ac) >= m.MaxMem || !guarded && uint64(ac)|(m.MemSize.Load()-uint64(ac+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ac))) = uint8(je)
	f4 = f2
	ae = ac
al:
	jg = 0
	if guarded && uint64(ae) >= m.MaxMem || !guarded && uint64(ae)|(m.MemSize.Load()-uint64(ae+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ae))) = uint8(jg)
	f6 = f4
	ag = ae
am:
	ji = 0
	if guarded && uint64(ag) >= m.MaxMem || !guarded && uint64(ag)|(m.MemSize.Load()-uint64(ag+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ag))) = uint8(ji)
	ga = f6
	aj = ag
an:
	jm = 0
	if guarded && uint64(aj) >= m.MaxMem || !guarded && uint64(aj)|(m.MemSize.Load()-uint64(aj+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aj))) = uint8(jm)
	gb = ga
	ak = aj
ao:
	jn = 0
	if guarded && uint64(ak) >= m.MaxMem || !guarded && uint64(ak)|(m.MemSize.Load()-uint64(ak+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ak))) = uint8(jn)
	al = gb
	b = ak
ap:
	jo = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[164])))
	if uint32(jo) < 32 {
		goto aq
	}
ar:
	if 32767 < uint64(al) {
		goto E
	}
	cS = *(*int64)(unsafe.Add(a, uint64(l0)))
	jp = 33
	if guarded && uint64(cS+al) >= m.MaxMem || !guarded && uint64(cS+al)|(m.MemSize.Load()-uint64(cS+al+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cS+al))) = uint8(jp)
	gc = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bF = gc + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bF
	if 32766 < uint64(gc) {
		goto E
	}
	cT = *(*int64)(unsafe.Add(a, uint64(l0)))
	jq = 32
	if guarded && uint64(cT+bF) >= m.MaxMem || !guarded && uint64(cT+bF)|(m.MemSize.Load()-uint64(cT+bF+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cT+bF))) = uint8(jq)
	mC = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = mC + 1
as:
	am = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if 32767 < uint64(am) {
		gf = am
		goto F
	}
	cU = *(*int64)(unsafe.Add(a, uint64(l0)))
	js = 32
	if guarded && uint64(cU+am) >= m.MaxMem || !guarded && uint64(cU+am)|(m.MemSize.Load()-uint64(cU+am+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cU+am))) = uint8(js)
	gd = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	an = gd + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = an
	if 32766 < uint64(gd) {
		gf = an
		goto F
	}
	cV = *(*int64)(unsafe.Add(a, uint64(l0)))
	jt = 0
	if guarded && uint64(cV+an) >= m.MaxMem || !guarded && uint64(cV+an)|(m.MemSize.Load()-uint64(cV+an+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cV+an))) = uint8(jt)
	mD = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ge = mD + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ge
	w = ge
at:
	jv = int32(*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[163]))))
	if jv != 0 {
		goto au
	}
	ao = w
av:
	if 32767 < uint64(ao) {
		goto d
	}
	cX = *(*int64)(unsafe.Add(a, uint64(l0)))
	jx = 53
	if guarded && uint64(cX+ao) >= m.MaxMem || !guarded && uint64(cX+ao)|(m.MemSize.Load()-uint64(cX+ao+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cX+ao))) = uint8(jx)
	gh = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bG = gh + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bG
	if 32766 < uint64(gh) {
		goto d
	}
	cY = *(*int64)(unsafe.Add(a, uint64(l0)))
	jy = 2
	if guarded && uint64(cY+bG) >= m.MaxMem || !guarded && uint64(cY+bG)|(m.MemSize.Load()-uint64(cY+bG+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cY+bG))) = uint8(jy)
	gi = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bH = gi + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bH
	if 32767 <= uint64(gi) {
		goto d
	}
	cZ = *(*int64)(unsafe.Add(a, uint64(l0)))
	gj = base.I64_extend_i32_u(eZ<<2)&252 + 236
	jz = base.I32_wrap_i64(gj) | 128
	if guarded && uint64(cZ+bH) >= m.MaxMem || !guarded && uint64(cZ+bH)|(m.MemSize.Load()-uint64(cZ+bH+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cZ+bH))) = uint8(jz)
	gk = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bI = gk + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bI
	if 32767 <= uint64(gk) {
		goto d
	}
	c0 = *(*int64)(unsafe.Add(a, uint64(l0)))
	mF = int64(uint64(gj) >> 7)
	if guarded && uint64(c0+bI) >= m.MaxMem || !guarded && uint64(c0+bI)|(m.MemSize.Load()-uint64(c0+bI+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c0+bI))) = uint8(mF)
	mG = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = mG + 1
aw:
	jC = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[164])))
	if uint32(jC) < 33 {
		goto ax
	}
ay:
	ap = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if 32767 < uint64(ap) {
		gn = ap
		goto G
	}
	c1 = *(*int64)(unsafe.Add(a, uint64(l0)))
	jD = 33
	if guarded && uint64(c1+ap) >= m.MaxMem || !guarded && uint64(c1+ap)|(m.MemSize.Load()-uint64(c1+ap+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c1+ap))) = uint8(jD)
	gl = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aq = gl + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aq
	if 32766 < uint64(gl) {
		gn = aq
		goto G
	}
	c2 = *(*int64)(unsafe.Add(a, uint64(l0)))
	jE = 33
	if guarded && uint64(c2+aq) >= m.MaxMem || !guarded && uint64(c2+aq)|(m.MemSize.Load()-uint64(c2+aq+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c2+aq))) = uint8(jE)
	mH = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	gm = mH + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = gm
	x = gm
az:
	jG = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[164])))
	if uint32(jG) < 31 {
		goto aA
	}
aB:
	if 32767 < uint64(x) {
		e9 = x
		goto r
	}
	c3 = *(*int64)(unsafe.Add(a, uint64(l0)))
	jH = 32
	if guarded && uint64(c3+x) >= m.MaxMem || !guarded && uint64(c3+x)|(m.MemSize.Load()-uint64(c3+x+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c3+x))) = uint8(jH)
	gp = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ar = gp + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ar
	if 32767 <= uint64(gp) {
		e9 = ar
		goto r
	}
	c4 = *(*int64)(unsafe.Add(a, uint64(l0)))
	jI = 31
	if guarded && uint64(c4+ar) >= m.MaxMem || !guarded && uint64(c4+ar)|(m.MemSize.Load()-uint64(c4+ar+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c4+ar))) = uint8(jI)
	gq = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	as = gq + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = as
	if 32766 < uint64(gq) {
		e9 = as
		goto r
	}
	c5 = *(*int64)(unsafe.Add(a, uint64(l0)))
	jJ = 66
	if guarded && uint64(c5+as) >= m.MaxMem || !guarded && uint64(c5+as)|(m.MemSize.Load()-uint64(c5+as+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c5+as))) = uint8(jJ)
	mI = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	gr = mI + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = gr
	gs = gr
aC:
	j = gs
	c6 = 13628160
	e0 = 0
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(j) < 32768 {
		goto aD
	}
	jM = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(jM)
	d = j
aE:
	fa = int64(uint64(c6) >> 7)
	cd = base.I32_wrap_i64(fa)
	if 16383 < uint64(c6) {
		j = d
		c6 = fa
		e0 = cd
		goto H
	}
	if cd&64 != 0 {
		j = d
		c6 = fa
		e0 = cd
		goto H
	}
	if 32768 <= uint64(d) {
		gw = d
		goto I
	}
	c8 = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(c8+d) >= m.MaxMem || !guarded && uint64(c8+d)|(m.MemSize.Load()-uint64(c8+d+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c8+d))) = uint8(cd)
	gu = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	at = gu + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = at
	if 32766 < uint64(gu) {
		gw = at
		goto I
	}
	c9 = *(*int64)(unsafe.Add(a, uint64(l0)))
	jN = 81
	if guarded && uint64(c9+at) >= m.MaxMem || !guarded && uint64(c9+at)|(m.MemSize.Load()-uint64(c9+at+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c9+at))) = uint8(jN)
	mK = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	gv = mK + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = gv
	y = gv
aF:
	jP = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[164])))
	if uint32(jP) < 33 {
		goto aG
	}
aH:
	if 32768 <= uint64(y) {
		goto aI
	}
	da = *(*int64)(unsafe.Add(a, uint64(l0)))
	jR = 32
	if guarded && uint64(da+y) >= m.MaxMem || !guarded && uint64(da+y)|(m.MemSize.Load()-uint64(da+y+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(da+y))) = uint8(jR)
	gx = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	au = gx + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = au
	if 32767 <= uint64(gx) {
		az = au
		goto e
	}
	db = *(*int64)(unsafe.Add(a, uint64(l0)))
	jS = 33
	if guarded && uint64(db+au) >= m.MaxMem || !guarded && uint64(db+au)|(m.MemSize.Load()-uint64(db+au+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(db+au))) = uint8(jS)
	gy = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	av = gy + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = av
	if 32766 < uint64(gy) {
		az = av
		goto e
	}
	dc = *(*int64)(unsafe.Add(a, uint64(l0)))
	jT = 66
	if guarded && uint64(dc+av) >= m.MaxMem || !guarded && uint64(dc+av)|(m.MemSize.Load()-uint64(dc+av+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dc+av))) = uint8(jT)
	gz = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aw = gz + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aw
	if 32766 < uint64(gz) {
		az = aw
		goto e
	}
	dd = *(*int64)(unsafe.Add(a, uint64(l0)))
	jU = 255
	if guarded && uint64(dd+aw) >= m.MaxMem || !guarded && uint64(dd+aw)|(m.MemSize.Load()-uint64(dd+aw+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dd+aw))) = uint8(jU)
	gA = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ax = gA + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ax
	if 32766 < uint64(gA) {
		az = ax
		goto e
	}
	de = *(*int64)(unsafe.Add(a, uint64(l0)))
	jV = 255
	if guarded && uint64(de+ax) >= m.MaxMem || !guarded && uint64(de+ax)|(m.MemSize.Load()-uint64(de+ax+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(de+ax))) = uint8(jV)
	gB = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ay = gB + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ay
	if uint64(gB) < 32767 {
		goto aJ
	}
	az = ay
e:
	jW = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(jW)
	z = az
a:
	j4 = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(j4)
	A = z
aK:
	j5 = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[166])))
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[166]))) = j5 + 1
	j6 = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[164])))
	if uint32(j6) < 32 {
		goto aL
	}
aM:
	if uint64(A) <= 32767 {
		goto aN
	}
	gK = A
aO:
	gO = gK
	gP = 4294967296 - l3
aP:
	ka = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(ka)
	gQ = gO
	fb = gP
aQ:
	k = gQ
	dp = fb
	e1 = base.I32_wrap_i64(fb)
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(k) < 32768 {
		goto aR
	}
	kc = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(kc)
	e = k
aS:
	fc = int64(uint64(dp) >> 7)
	ce = base.I32_wrap_i64(fc)
	if 16383 < uint64(dp) {
		k = e
		dp = fc
		e1 = ce
		goto J
	}
	if ce&64 != 0 {
		k = e
		dp = fc
		e1 = ce
		goto J
	}
	if 32768 <= uint64(e) {
		fd = e
		goto s
	}
	dr = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(dr+e) >= m.MaxMem || !guarded && uint64(dr+e)|(m.MemSize.Load()-uint64(dr+e+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dr+e))) = uint8(ce)
	gS = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aI = gS + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aI
	if 32766 < uint64(gS) {
		fd = aI
		goto s
	}
	ds = *(*int64)(unsafe.Add(a, uint64(l0)))
	kd = 88
	if guarded && uint64(ds+aI) >= m.MaxMem || !guarded && uint64(ds+aI)|(m.MemSize.Load()-uint64(ds+aI+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ds+aI))) = uint8(kd)
	gT = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aJ = gT + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aJ
	if 32766 < uint64(gT) {
		fd = aJ
		goto s
	}
	dt = *(*int64)(unsafe.Add(a, uint64(l0)))
	ke = 5
	if guarded && uint64(dt+aJ) >= m.MaxMem || !guarded && uint64(dt+aJ)|(m.MemSize.Load()-uint64(dt+aJ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dt+aJ))) = uint8(ke)
	mO = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	gU = mO + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = gU
	B = gU
aT:
	kg = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[164])))
	if uint32(kg) < 31 {
		goto aU
	}
aV:
	if 32767 < uint64(B) {
		fe = B
		goto t
	}
	du = *(*int64)(unsafe.Add(a, uint64(l0)))
	kh = 32
	if guarded && uint64(du+B) >= m.MaxMem || !guarded && uint64(du+B)|(m.MemSize.Load()-uint64(du+B+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(du+B))) = uint8(kh)
	gV = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aK = gV + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aK
	if 32767 <= uint64(gV) {
		fe = aK
		goto t
	}
	dv = *(*int64)(unsafe.Add(a, uint64(l0)))
	ki = 31
	if guarded && uint64(dv+aK) >= m.MaxMem || !guarded && uint64(dv+aK)|(m.MemSize.Load()-uint64(dv+aK+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dv+aK))) = uint8(ki)
	gW = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aL = gW + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aL
	if 32766 < uint64(gW) {
		fe = aL
		goto t
	}
	dw = *(*int64)(unsafe.Add(a, uint64(l0)))
	kj = 66
	if guarded && uint64(dw+aL) >= m.MaxMem || !guarded && uint64(dw+aL)|(m.MemSize.Load()-uint64(dw+aL+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dw+aL))) = uint8(kj)
	mP = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	gX = mP + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = gX
	gY = gX
aW:
	l = gY
	dx = 32768
	e2 = 0
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(l) < 32768 {
		goto aX
	}
	km = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(km)
	f = l
aY:
	ff = int64(uint64(dx) >> 7)
	cf = base.I32_wrap_i64(ff)
	if 16383 < uint64(dx) {
		l = f
		dx = ff
		e2 = cf
		goto K
	}
	if cf&64 != 0 {
		l = f
		dx = ff
		e2 = cf
		goto K
	}
	if 32768 <= uint64(f) {
		bJ = f
		goto f
	}
	dz = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(dz+f) >= m.MaxMem || !guarded && uint64(dz+f)|(m.MemSize.Load()-uint64(dz+f+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dz+f))) = uint8(cf)
	g0 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aM = g0 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aM
	if 32766 < uint64(g0) {
		bJ = aM
		goto f
	}
	dA = *(*int64)(unsafe.Add(a, uint64(l0)))
	kn = 131
	if guarded && uint64(dA+aM) >= m.MaxMem || !guarded && uint64(dA+aM)|(m.MemSize.Load()-uint64(dA+aM+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dA+aM))) = uint8(kn)
	g1 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aN = g1 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aN
	if 32766 < uint64(g1) {
		bJ = aN
		goto f
	}
	dB = *(*int64)(unsafe.Add(a, uint64(l0)))
	ko = 66
	if guarded && uint64(dB+aN) >= m.MaxMem || !guarded && uint64(dB+aN)|(m.MemSize.Load()-uint64(dB+aN+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dB+aN))) = uint8(ko)
	g2 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aO = g2 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aO
	if 32766 < uint64(g2) {
		bJ = aO
		goto f
	}
	dC = *(*int64)(unsafe.Add(a, uint64(l0)))
	kp = 0
	if guarded && uint64(dC+aO) >= m.MaxMem || !guarded && uint64(dC+aO)|(m.MemSize.Load()-uint64(dC+aO+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dC+aO))) = uint8(kp)
	g3 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aP = g3 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aP
	if 32766 < uint64(g3) {
		bJ = aP
		goto f
	}
	dD = *(*int64)(unsafe.Add(a, uint64(l0)))
	kq = 82
	if guarded && uint64(dD+aP) >= m.MaxMem || !guarded && uint64(dD+aP)|(m.MemSize.Load()-uint64(dD+aP+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dD+aP))) = uint8(kq)
	mR = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	g4 = mR + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = g4
	C = g4
aZ:
	ks = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[164])))
	if uint32(ks) < 31 {
		goto a0
	}
a1:
	if 32768 <= uint64(C) {
		goto a2
	}
	dE = *(*int64)(unsafe.Add(a, uint64(l0)))
	ku = 32
	if guarded && uint64(dE+C) >= m.MaxMem || !guarded && uint64(dE+C)|(m.MemSize.Load()-uint64(dE+C+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dE+C))) = uint8(ku)
	g5 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aQ = g5 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aQ
	if 32767 <= uint64(g5) {
		aV = aQ
		goto g
	}
	dF = *(*int64)(unsafe.Add(a, uint64(l0)))
	kv = 31
	if guarded && uint64(dF+aQ) >= m.MaxMem || !guarded && uint64(dF+aQ)|(m.MemSize.Load()-uint64(dF+aQ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dF+aQ))) = uint8(kv)
	g6 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aR = g6 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aR
	if 32766 < uint64(g6) {
		aV = aR
		goto g
	}
	dG = *(*int64)(unsafe.Add(a, uint64(l0)))
	kw = 66
	if guarded && uint64(dG+aR) >= m.MaxMem || !guarded && uint64(dG+aR)|(m.MemSize.Load()-uint64(dG+aR+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dG+aR))) = uint8(kw)
	g7 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aS = g7 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aS
	if 32766 < uint64(g7) {
		aV = aS
		goto g
	}
	dH = *(*int64)(unsafe.Add(a, uint64(l0)))
	kx = 128
	if guarded && uint64(dH+aS) >= m.MaxMem || !guarded && uint64(dH+aS)|(m.MemSize.Load()-uint64(dH+aS+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dH+aS))) = uint8(kx)
	g8 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aT = g8 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aT
	if 32766 < uint64(g8) {
		aV = aT
		goto g
	}
	dI = *(*int64)(unsafe.Add(a, uint64(l0)))
	ky = 20
	if guarded && uint64(dI+aT) >= m.MaxMem || !guarded && uint64(dI+aT)|(m.MemSize.Load()-uint64(dI+aT+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dI+aT))) = uint8(ky)
	g9 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aU = g9 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aU
	if uint64(g9) < 32767 {
		goto a3
	}
	aV = aU
g:
	kz = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(kz)
	a1 = aV
h:
	kE = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(kE)
	D = a1
a4:
	kF = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[164])))
	if uint32(kF) < 32 {
		goto a5
	}
a6:
	if 32767 < uint64(D) {
		hi = D
		goto L
	}
	dP = *(*int64)(unsafe.Add(a, uint64(l0)))
	kG = 32
	if guarded && uint64(dP+D) >= m.MaxMem || !guarded && uint64(dP+D)|(m.MemSize.Load()-uint64(dP+D+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dP+D))) = uint8(kG)
	hg = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a2 = hg + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a2
	if 32766 < uint64(hg) {
		hi = a2
		goto L
	}
	dQ = *(*int64)(unsafe.Add(a, uint64(l0)))
	kH = 32
	if guarded && uint64(dQ+a2) >= m.MaxMem || !guarded && uint64(dQ+a2)|(m.MemSize.Load()-uint64(dQ+a2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dQ+a2))) = uint8(kH)
	mT = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hh = mT + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hh
	E = hh
a7:
	kJ = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[164])))
	if uint32(kJ) < 33 {
		goto a8
	}
a9:
	if 32767 < uint64(E) {
		bK = E
		goto i
	}
	dR = *(*int64)(unsafe.Add(a, uint64(l0)))
	kK = 32
	if guarded && uint64(dR+E) >= m.MaxMem || !guarded && uint64(dR+E)|(m.MemSize.Load()-uint64(dR+E+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dR+E))) = uint8(kK)
	hj = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a3 = hj + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a3
	if 32767 <= uint64(hj) {
		bK = a3
		goto i
	}
	dS = *(*int64)(unsafe.Add(a, uint64(l0)))
	kL = 33
	if guarded && uint64(dS+a3) >= m.MaxMem || !guarded && uint64(dS+a3)|(m.MemSize.Load()-uint64(dS+a3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dS+a3))) = uint8(kL)
	hk = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a4 = hk + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a4
	if 32766 < uint64(hk) {
		bK = a4
		goto i
	}
	dT = *(*int64)(unsafe.Add(a, uint64(l0)))
	kM = 86
	if guarded && uint64(dT+a4) >= m.MaxMem || !guarded && uint64(dT+a4)|(m.MemSize.Load()-uint64(dT+a4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dT+a4))) = uint8(kM)
	hl = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a5 = hl + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a5
	if 32766 < uint64(hl) {
		bK = a5
		goto i
	}
	dU = *(*int64)(unsafe.Add(a, uint64(l0)))
	kN = 65
	if guarded && uint64(dU+a5) >= m.MaxMem || !guarded && uint64(dU+a5)|(m.MemSize.Load()-uint64(dU+a5+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dU+a5))) = uint8(kN)
	hm = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a6 = hm + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a6
	if 32766 < uint64(hm) {
		bK = a6
		goto i
	}
	dV = *(*int64)(unsafe.Add(a, uint64(l0)))
	kO = 1
	if guarded && uint64(dV+a6) >= m.MaxMem || !guarded && uint64(dV+a6)|(m.MemSize.Load()-uint64(dV+a6+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dV+a6))) = uint8(kO)
	mU = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hn = mU + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hn
	a7 = hn
ba:
	kQ = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[164])))
	if uint32(kQ) < 31 {
		goto bb
	}
bc:
	if 32768 <= uint64(a7) {
		goto bd
	}
	dW = *(*int64)(unsafe.Add(a, uint64(l0)))
	kS = 32
	if guarded && uint64(dW+a7) >= m.MaxMem || !guarded && uint64(dW+a7)|(m.MemSize.Load()-uint64(dW+a7+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dW+a7))) = uint8(kS)
	ho = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bL = ho + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bL
	if 32767 <= uint64(ho) {
		goto j
	}
	dX = *(*int64)(unsafe.Add(a, uint64(l0)))
	kT = 31
	if guarded && uint64(dX+bL) >= m.MaxMem || !guarded && uint64(dX+bL)|(m.MemSize.Load()-uint64(dX+bL+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dX+bL))) = uint8(kT)
	hp = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bM = hp + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bM
	if 32766 < uint64(hp) {
		goto j
	}
	dY = *(*int64)(unsafe.Add(a, uint64(l0)))
	kU = 66
	if guarded && uint64(dY+bM) >= m.MaxMem || !guarded && uint64(dY+bM)|(m.MemSize.Load()-uint64(dY+bM+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dY+bM))) = uint8(kU)
	hq = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bN = hq + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bN
	if 32766 < uint64(hq) {
		goto j
	}
	dZ = *(*int64)(unsafe.Add(a, uint64(l0)))
	kV = 128
	if guarded && uint64(dZ+bN) >= m.MaxMem || !guarded && uint64(dZ+bN)|(m.MemSize.Load()-uint64(dZ+bN+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dZ+bN))) = uint8(kV)
	hr = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bO = hr + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bO
	if 32766 < uint64(hr) {
		goto j
	}
	d0 = *(*int64)(unsafe.Add(a, uint64(l0)))
	kW = 24
	if guarded && uint64(d0+bO) >= m.MaxMem || !guarded && uint64(d0+bO)|(m.MemSize.Load()-uint64(d0+bO+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d0+bO))) = uint8(kW)
	hs = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bP = hs + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bP
	if uint64(hs) < 32767 {
		goto be
	}
j:
	kX = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(kX)
k:
	k4 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[165]))) = uint8(k4)
	mW = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	F = mW
bf:
	if uint64(F) <= 32767 {
		goto bg
	}
	k6 = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(k6)
	G = F
bh:
	k7 = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[164])))
	if uint32(k7) < 32 {
		goto bi
	}
bj:
	if uint64(G) <= 32767 {
		goto bk
	}
	hB = G
bl:
	hG = l3 - 1
	hH = hB
bm:
	lb = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(lb)
	eb = hG
	fg = hH
bn:
	e3 = base.I32_wrap_i64(eb)
	fq = e3 & 64
	if base.B2i32(fq == 0)&base.B2i32(uint64(eb) <= 127) != 0 {
		n = fg
		e6 = e3
		goto M
	}
	fh = eb
	e4 = fq
	g = fg
	cg = e3
N:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bV = fh >> 7
	if bV == -1 {
		goto bo
	}
	fr = 0
bp:
	if fr != 0 {
		n = g
		e6 = cg
		goto M
	}
	if uint64(g) <= 32767 {
		goto bq
	}
	ld = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(ld)
	ed = g
br:
	ch = base.I32_wrap_i64(bV)
	e5 = ch & 64
	if 127 < uint64(bV) {
		fh = bV
		e4 = e5
		g = ed
		cg = ch
		goto N
	}
	if e5 != 0 {
		fh = bV
		e4 = e5
		g = ed
		cg = ch
		goto N
	}
	n = ed
	e6 = ch
M:
	if uint64(n) < 32768 {
		goto bs
	}
	hK = n
bt:
	lf = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(lf)
	bg = hK
l:
	ll = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(ll)
	bm = bg
m:
	ls = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(ls)
	H = bm
bu:
	lt = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[164])))
	if uint32(lt) < 31 {
		goto bv
	}
bw:
	if 32767 < uint64(H) {
		fi = H
		goto u
	}
	eq = *(*int64)(unsafe.Add(a, uint64(l0)))
	lu = 32
	if guarded && uint64(eq+H) >= m.MaxMem || !guarded && uint64(eq+H)|(m.MemSize.Load()-uint64(eq+H+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eq+H))) = uint8(lu)
	hW = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bn = hW + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bn
	if 32767 <= uint64(hW) {
		fi = bn
		goto u
	}
	er = *(*int64)(unsafe.Add(a, uint64(l0)))
	lv = 31
	if guarded && uint64(er+bn) >= m.MaxMem || !guarded && uint64(er+bn)|(m.MemSize.Load()-uint64(er+bn+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(er+bn))) = uint8(lv)
	hX = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bo = hX + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bo
	if 32766 < uint64(hX) {
		fi = bo
		goto u
	}
	es = *(*int64)(unsafe.Add(a, uint64(l0)))
	lw = 66
	if guarded && uint64(es+bo) >= m.MaxMem || !guarded && uint64(es+bo)|(m.MemSize.Load()-uint64(es+bo+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(es+bo))) = uint8(lw)
	m1 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hY = m1 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hY
	hZ = hY
bx:
	et = 4194304
	o = hZ
	e7 = 0
O:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(o) < 32768 {
		goto by
	}
	lz = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(lz)
	h = o
bz:
	fj = int64(uint64(et) >> 7)
	ci = base.I32_wrap_i64(fj)
	if 16383 < uint64(et) {
		et = fj
		o = h
		e7 = ci
		goto O
	}
	if ci&64 != 0 {
		et = fj
		o = h
		e7 = ci
		goto O
	}
	if 32768 <= uint64(h) {
		goto bA
	}
	ev = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(ev+h) >= m.MaxMem || !guarded && uint64(ev+h)|(m.MemSize.Load()-uint64(ev+h+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ev+h))) = uint8(ci)
	h1 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bp = h1 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bp
	if 32766 < uint64(h1) {
		bu = bp
		goto b
	}
	ew = *(*int64)(unsafe.Add(a, uint64(l0)))
	lB = 131
	if guarded && uint64(ew+bp) >= m.MaxMem || !guarded && uint64(ew+bp)|(m.MemSize.Load()-uint64(ew+bp+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ew+bp))) = uint8(lB)
	h2 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bq = h2 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bq
	if 32766 < uint64(h2) {
		bu = bq
		goto b
	}
	ex = *(*int64)(unsafe.Add(a, uint64(l0)))
	lC = 66
	if guarded && uint64(ex+bq) >= m.MaxMem || !guarded && uint64(ex+bq)|(m.MemSize.Load()-uint64(ex+bq+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ex+bq))) = uint8(lC)
	h3 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	br = h3 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = br
	if 32766 < uint64(h3) {
		bu = br
		goto b
	}
	ey = *(*int64)(unsafe.Add(a, uint64(l0)))
	lD = 0
	if guarded && uint64(ey+br) >= m.MaxMem || !guarded && uint64(ey+br)|(m.MemSize.Load()-uint64(ey+br+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ey+br))) = uint8(lD)
	h4 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bs = h4 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bs
	if 32766 < uint64(h4) {
		bu = bs
		goto b
	}
	ez = *(*int64)(unsafe.Add(a, uint64(l0)))
	lE = 82
	if guarded && uint64(ez+bs) >= m.MaxMem || !guarded && uint64(ez+bs)|(m.MemSize.Load()-uint64(ez+bs+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ez+bs))) = uint8(lE)
	h5 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bt = h5 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bt
	if 32766 < uint64(h5) {
		bu = bt
		goto b
	}
	eA = *(*int64)(unsafe.Add(a, uint64(l0)))
	lF = 27
	if guarded && uint64(eA+bt) >= m.MaxMem || !guarded && uint64(eA+bt)|(m.MemSize.Load()-uint64(eA+bt+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eA+bt))) = uint8(lF)
	m3 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	h6 = m3 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = h6
	I = h6
bB:
	lH = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[164])))
	if uint32(lH) < 33 {
		goto bC
	}
bD:
	if 32767 < uint64(I) {
		h9 = I
		goto P
	}
	eB = *(*int64)(unsafe.Add(a, uint64(l0)))
	lI = 32
	if guarded && uint64(eB+I) >= m.MaxMem || !guarded && uint64(eB+I)|(m.MemSize.Load()-uint64(eB+I+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eB+I))) = uint8(lI)
	h7 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bv = h7 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bv
	if 32766 < uint64(h7) {
		h9 = bv
		goto P
	}
	eC = *(*int64)(unsafe.Add(a, uint64(l0)))
	lJ = 33
	if guarded && uint64(eC+bv) >= m.MaxMem || !guarded && uint64(eC+bv)|(m.MemSize.Load()-uint64(eC+bv+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eC+bv))) = uint8(lJ)
	m4 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	h8 = m4 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = h8
	bw = h8
bE:
	lL = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[164])))
	if uint32(lL) < 31 {
		goto bF
	}
bG:
	if 32767 < uint64(bw) {
		goto v
	}
	eD = *(*int64)(unsafe.Add(a, uint64(l0)))
	lM = 32
	if guarded && uint64(eD+bw) >= m.MaxMem || !guarded && uint64(eD+bw)|(m.MemSize.Load()-uint64(eD+bw+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eD+bw))) = uint8(lM)
	ia = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bW = ia + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bW
	if 32767 <= uint64(ia) {
		goto v
	}
	eE = *(*int64)(unsafe.Add(a, uint64(l0)))
	lN = 31
	if guarded && uint64(eE+bW) >= m.MaxMem || !guarded && uint64(eE+bW)|(m.MemSize.Load()-uint64(eE+bW+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eE+bW))) = uint8(lN)
	ib = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bX = ib + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bX
	if 32766 < uint64(ib) {
		goto v
	}
	eF = *(*int64)(unsafe.Add(a, uint64(l0)))
	lO = 66
	if guarded && uint64(eF+bX) >= m.MaxMem || !guarded && uint64(eF+bX)|(m.MemSize.Load()-uint64(eF+bX+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eF+bX))) = uint8(lO)
	ic = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bY = ic + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bY
	if uint64(ic) < 32767 {
		goto bH
	}
v:
	lP = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(lP)
n:
	ma = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(ma)
o:
	mb = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[165]))) = uint8(mb)
	mc = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[166])))
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[166]))) = mc - 1
w:
	md = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(md)
bI:
	me = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[166])))
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[166]))) = me + 1
	m.StepsLeft = c - 1
	Fn17782(m, l0, mn, mo)
	a = m.M
	c = m.StepsLeft
	bx = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if uint64(bx) <= 32767 {
		goto bJ
	}
	mg = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(mg)
	eV = bx
bK:
	mh = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[166])))
	cj = mh - 1
	if 128 <= uint32(cj) {
		goto bL
	}
	by = eV
	fu = cj
bM:
	if 32768 <= uint64(by) {
		goto x
	}
	eX = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(eX+by) >= m.MaxMem || !guarded && uint64(eX+by)|(m.MemSize.Load()-uint64(eX+by+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eX+by))) = uint8(fu)
	iu = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cc = iu + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cc
	if 32766 < uint64(iu) {
		goto x
	}
	eY = *(*int64)(unsafe.Add(a, uint64(l0)))
	mk = 11
	if guarded && uint64(eY+cc) >= m.MaxMem || !guarded && uint64(eY+cc)|(m.MemSize.Load()-uint64(eY+cc+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eY+cc))) = uint8(mk)
	m8 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = m8 + 1
bN:
	mm = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[166])))
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[166]))) = mm - 1
y:
	m.StepsLeft = c
	return
S:
	if l2&255 == 3 {
		goto bO
	}
	fm = 2
bP:
	m.StepsLeft = c - 1
	Fn17819(m, l0, l1, fm)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c
	return
bO:
	fm = 4
	goto bP
z:
	iy = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[163]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[165]))) = uint8(iy)
	p = fx
	goto T
c:
	iG = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[165]))) = uint8(iG)
	goto W
bQ:
	iF = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[165]))) = uint8(iF)
	goto c
U:
	if 32767 < uint64(p) {
		goto bQ
	}
	cm = *(*int64)(unsafe.Add(a, uint64(l0)))
	iA = 167
	if guarded && uint64(cm+p) >= m.MaxMem || !guarded && uint64(cm+p)|(m.MemSize.Load()-uint64(cm+p+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cm+p))) = uint8(iA)
	mq = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	fy = mq + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = fy
	N = fy
	goto V
X:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[164]))) = 31
	goto Y
A:
	iK = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[165]))) = uint8(iK)
	q = fE
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[164]))) = 6
	goto ab
B:
	iO = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[165]))) = uint8(iO)
	r = fH
	goto ac
bR:
	cP = *(*int64)(unsafe.Add(a, uint64(l0)))
	jj = 255
	if guarded && uint64(cP+af) >= m.MaxMem || !guarded && uint64(cP+af)|(m.MemSize.Load()-uint64(cP+af+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cP+af))) = uint8(jj)
	f7 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ah = f7 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ah
	if 32766 < uint64(f7) {
		ga = ah
		aj = v
		goto an
	}
	cQ = *(*int64)(unsafe.Add(a, uint64(l0)))
	jk = 15
	if guarded && uint64(cQ+ah) >= m.MaxMem || !guarded && uint64(cQ+ah)|(m.MemSize.Load()-uint64(cQ+ah+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cQ+ah))) = uint8(jk)
	f8 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ai = f8 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ai
	if 32766 < uint64(f8) {
		gb = ai
		ak = v
		goto ao
	}
	cR = *(*int64)(unsafe.Add(a, uint64(l0)))
	jl = 131
	if guarded && uint64(cR+ai) >= m.MaxMem || !guarded && uint64(cR+ai)|(m.MemSize.Load()-uint64(cR+ai+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cR+ai))) = uint8(jl)
	mB = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	f9 = mB + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = f9
	al = f9
	b = v
	goto ap
bS:
	cO = *(*int64)(unsafe.Add(a, uint64(l0)))
	jh = 255
	if guarded && uint64(cO+ad) >= m.MaxMem || !guarded && uint64(cO+ad)|(m.MemSize.Load()-uint64(cO+ad+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cO+ad))) = uint8(jh)
	f5 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	af = f5 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = af
	if uint64(f5) < 32767 {
		goto bR
	}
	f6 = af
	ag = v
	goto am
bT:
	cN = *(*int64)(unsafe.Add(a, uint64(l0)))
	jf = 255
	if guarded && uint64(cN+ab) >= m.MaxMem || !guarded && uint64(cN+ab)|(m.MemSize.Load()-uint64(cN+ab+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cN+ab))) = uint8(jf)
	f3 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ad = f3 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ad
	if uint64(f3) < 32767 {
		goto bS
	}
	f4 = ad
	ae = v
	goto al
bU:
	cM = *(*int64)(unsafe.Add(a, uint64(l0)))
	jd = 255
	if guarded && uint64(cM+Z) >= m.MaxMem || !guarded && uint64(cM+Z)|(m.MemSize.Load()-uint64(cM+Z+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cM+Z))) = uint8(jd)
	f1 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ab = f1 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ab
	if uint64(f1) < 32767 {
		goto bT
	}
	f2 = ab
	ac = v
	goto ak
bV:
	cL = *(*int64)(unsafe.Add(a, uint64(l0)))
	jb = 66
	if guarded && uint64(cL+Y) >= m.MaxMem || !guarded && uint64(cL+Y)|(m.MemSize.Load()-uint64(cL+Y+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cL+Y))) = uint8(jb)
	fZ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	Z = fZ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = Z
	v = l0 + 4660
	if uint64(fZ) < 32767 {
		goto bU
	}
	f0 = Z
	aa = v
	goto aj
bW:
	cK = *(*int64)(unsafe.Add(a, uint64(l0)))
	ja = 125
	if guarded && uint64(cK+u) >= m.MaxMem || !guarded && uint64(cK+u)|(m.MemSize.Load()-uint64(cK+u+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cK+u))) = uint8(ja)
	fX = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	Y = fX + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = Y
	if uint64(fX) < 32767 {
		goto bV
	}
	fY = Y
	goto ai
Q:
	if uint64(u) < 32768 {
		goto bW
	}
	cJ = u
	goto q
ad:
	R = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if 32767 < uint64(R) {
		fK = R
		goto R
	}
	cv = *(*int64)(unsafe.Add(a, uint64(l0)))
	iP = 32
	if guarded && uint64(cv+R) >= m.MaxMem || !guarded && uint64(cv+R)|(m.MemSize.Load()-uint64(cv+R+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cv+R))) = uint8(iP)
	fI = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	S = fI + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = S
	if 32766 < uint64(fI) {
		fK = S
		goto R
	}
	cw = *(*int64)(unsafe.Add(a, uint64(l0)))
	iQ = 0
	if guarded && uint64(cw+S) >= m.MaxMem || !guarded && uint64(cw+S)|(m.MemSize.Load()-uint64(cw+S+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cw+S))) = uint8(iQ)
	mu = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	fJ = mu + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = fJ
	s = fJ
bX:
	iS = int32(*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[163]))))
	if iS != 0 {
		goto bY
	}
	T = s
bZ:
	if 32767 < uint64(T) {
		goto p
	}
	cy = *(*int64)(unsafe.Add(a, uint64(l0)))
	iU = 53
	if guarded && uint64(cy+T) >= m.MaxMem || !guarded && uint64(cy+T)|(m.MemSize.Load()-uint64(cy+T+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cy+T))) = uint8(iU)
	fM = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bC = fM + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bC
	if 32766 < uint64(fM) {
		goto p
	}
	cz = *(*int64)(unsafe.Add(a, uint64(l0)))
	iV = 2
	if guarded && uint64(cz+bC) >= m.MaxMem || !guarded && uint64(cz+bC)|(m.MemSize.Load()-uint64(cz+bC+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cz+bC))) = uint8(iV)
	fN = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bD = fN + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bD
	if 32767 <= uint64(fN) {
		goto p
	}
	cA = *(*int64)(unsafe.Add(a, uint64(l0)))
	iW = eZ<<2 - 36
	if guarded && uint64(cA+bD) >= m.MaxMem || !guarded && uint64(cA+bD)|(m.MemSize.Load()-uint64(cA+bD+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cA+bD))) = uint8(iW)
	fO = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bE = fO + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bE
	if 32767 <= uint64(fO) {
		goto p
	}
	cB = *(*int64)(unsafe.Add(a, uint64(l0)))
	iX = 1
	if guarded && uint64(cB+bE) >= m.MaxMem || !guarded && uint64(cB+bE)|(m.MemSize.Load()-uint64(cB+bE+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cB+bE))) = uint8(iX)
	mw = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = mw + 1
b0:
	mx = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	u = mx
	goto Q
R:
	iR = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[165]))) = uint8(iR)
	s = fK
	goto bX
p:
	iZ = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[165]))) = uint8(iZ)
	goto b0
b1:
	iY = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[165]))) = uint8(iY)
	goto p
bY:
	if 32767 < uint64(s) {
		goto b1
	}
	cx = *(*int64)(unsafe.Add(a, uint64(l0)))
	iT = 167
	if guarded && uint64(cx+s) >= m.MaxMem || !guarded && uint64(cx+s)|(m.MemSize.Load()-uint64(cx+s+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cx+s))) = uint8(iT)
	mv = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	fL = mv + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = fL
	T = fL
	goto bZ
C:
	i2 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[165]))) = uint8(i2)
	i = fR
	goto ae
ah:
	cG = *(*int64)(unsafe.Add(a, uint64(l0)))
	i7 = 3
	if guarded && uint64(cG+V) >= m.MaxMem || !guarded && uint64(cG+V)|(m.MemSize.Load()-uint64(cG+V+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cG+V))) = uint8(i7)
	fU = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	W = fU + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = W
	if 32767 <= uint64(fU) {
		cJ = W
		goto q
	}
	cH = *(*int64)(unsafe.Add(a, uint64(l0)))
	if l2&255 == 5 {
		goto b2
	}
	fn = -96
b3:
	if guarded && uint64(cH+W) >= m.MaxMem || !guarded && uint64(cH+W)|(m.MemSize.Load()-uint64(cH+W+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cH+W))) = uint8(fn)
	fV = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	X = fV + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = X
	if 32767 <= uint64(fV) {
		cJ = X
		goto q
	}
	cI = *(*int64)(unsafe.Add(a, uint64(l0)))
	i8 = 1
	if guarded && uint64(cI+X) >= m.MaxMem || !guarded && uint64(cI+X)|(m.MemSize.Load()-uint64(cI+X+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cI+X))) = uint8(i8)
	mA = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	fW = mA + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = fW
	u = fW
	goto Q
af:
	if 32767 < uint64(i) {
		e8 = i
		goto D
	}
	cE = *(*int64)(unsafe.Add(a, uint64(l0)))
	i4 = 167
	if guarded && uint64(cE+i) >= m.MaxMem || !guarded && uint64(cE+i)|(m.MemSize.Load()-uint64(cE+i+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cE+i))) = uint8(i4)
	mz = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	fS = mz + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = fS
	t = fS
	goto ag
b2:
	fn = -104
	goto b3
aq:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[164]))) = 32
	goto ar
E:
	jr = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(jr)
	goto as
F:
	ju = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[165]))) = uint8(ju)
	w = gf
	goto at
d:
	jB = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[165]))) = uint8(jB)
	goto aw
b4:
	jA = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[165]))) = uint8(jA)
	goto d
au:
	if 32767 < uint64(w) {
		goto b4
	}
	cW = *(*int64)(unsafe.Add(a, uint64(l0)))
	jw = 167
	if guarded && uint64(cW+w) >= m.MaxMem || !guarded && uint64(cW+w)|(m.MemSize.Load()-uint64(cW+w+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cW+w))) = uint8(jw)
	mE = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	gg = mE + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = gg
	ao = gg
	goto av
ax:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[164]))) = 33
	goto ay
G:
	jF = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(jF)
	x = gn
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[164]))) = 31
	goto aB
r:
	jK = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(jK)
	gs = e9
	goto aC
aD:
	c7 = *(*int64)(unsafe.Add(a, uint64(l0)))
	jL = e0 | 128
	if guarded && uint64(c7+j) >= m.MaxMem || !guarded && uint64(c7+j)|(m.MemSize.Load()-uint64(c7+j+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c7+j))) = uint8(jL)
	mJ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	gt = mJ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = gt
	d = gt
	goto aE
I:
	jO = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(jO)
	y = gw
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[164]))) = 33
	goto aH
aJ:
	df = *(*int64)(unsafe.Add(a, uint64(l0)))
	jX = 255
	if guarded && uint64(df+ay) >= m.MaxMem || !guarded && uint64(df+ay)|(m.MemSize.Load()-uint64(df+ay+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(df+ay))) = uint8(jX)
	gC = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aA = gC + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aA
	if 32766 < uint64(gC) {
		z = aA
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint64(l0)))
	jY = 255
	if guarded && uint64(dg+aA) >= m.MaxMem || !guarded && uint64(dg+aA)|(m.MemSize.Load()-uint64(dg+aA+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dg+aA))) = uint8(jY)
	gD = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aB = gD + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aB
	if 32766 < uint64(gD) {
		z = aB
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint64(l0)))
	jZ = 15
	if guarded && uint64(dh+aB) >= m.MaxMem || !guarded && uint64(dh+aB)|(m.MemSize.Load()-uint64(dh+aB+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dh+aB))) = uint8(jZ)
	gE = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aC = gE + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aC
	if 32766 < uint64(gE) {
		z = aC
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint64(l0)))
	j0 = 81
	if guarded && uint64(di+aC) >= m.MaxMem || !guarded && uint64(di+aC)|(m.MemSize.Load()-uint64(di+aC+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(di+aC))) = uint8(j0)
	gF = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aD = gF + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aD
	if 32766 < uint64(gF) {
		z = aD
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint64(l0)))
	j1 = 113
	if guarded && uint64(dj+aD) >= m.MaxMem || !guarded && uint64(dj+aD)|(m.MemSize.Load()-uint64(dj+aD+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dj+aD))) = uint8(j1)
	gG = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aE = gG + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aE
	if 32766 < uint64(gG) {
		z = aE
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint64(l0)))
	j2 = 4
	if guarded && uint64(dk+aE) >= m.MaxMem || !guarded && uint64(dk+aE)|(m.MemSize.Load()-uint64(dk+aE+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dk+aE))) = uint8(j2)
	gH = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aF = gH + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aF
	if 32766 < uint64(gH) {
		z = aF
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint64(l0)))
	j3 = 127
	if guarded && uint64(dl+aF) >= m.MaxMem || !guarded && uint64(dl+aF)|(m.MemSize.Load()-uint64(dl+aF+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dl+aF))) = uint8(j3)
	mL = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	gI = mL + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = gI
	A = gI
	goto aK
aI:
	jQ = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(jQ)
	az = y
	goto e
aL:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[164]))) = 32
	goto aM
b5:
	dn = *(*int64)(unsafe.Add(a, uint64(l0)))
	j8 = 32
	if guarded && uint64(dn+aG) >= m.MaxMem || !guarded && uint64(dn+aG)|(m.MemSize.Load()-uint64(dn+aG+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dn+aG))) = uint8(j8)
	gL = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aH = gL + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aH
	gM = 4294967296 - l3
	if 32766 < uint64(gL) {
		gO = aH
		gP = gM
		goto aP
	}
	do = *(*int64)(unsafe.Add(a, uint64(l0)))
	j9 = 66
	if guarded && uint64(do+aH) >= m.MaxMem || !guarded && uint64(do+aH)|(m.MemSize.Load()-uint64(do+aH+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(do+aH))) = uint8(j9)
	mM = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	gN = mM + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = gN
	gQ = gN
	fb = gM
	goto aQ
aN:
	dm = *(*int64)(unsafe.Add(a, uint64(l0)))
	j7 = 32
	if guarded && uint64(dm+A) >= m.MaxMem || !guarded && uint64(dm+A)|(m.MemSize.Load()-uint64(dm+A+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dm+A))) = uint8(j7)
	gJ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aG = gJ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aG
	if uint64(gJ) < 32767 {
		goto b5
	}
	gK = aG
	goto aO
aR:
	dq = *(*int64)(unsafe.Add(a, uint64(l0)))
	kb = e1 | 128
	if guarded && uint64(dq+k) >= m.MaxMem || !guarded && uint64(dq+k)|(m.MemSize.Load()-uint64(dq+k+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dq+k))) = uint8(kb)
	mN = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	gR = mN + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = gR
	e = gR
	goto aS
s:
	kf = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(kf)
	B = fd
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[164]))) = 31
	goto aV
t:
	kk = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(kk)
	gY = fe
	goto aW
aX:
	dy = *(*int64)(unsafe.Add(a, uint64(l0)))
	kl = e2 | 128
	if guarded && uint64(dy+l) >= m.MaxMem || !guarded && uint64(dy+l)|(m.MemSize.Load()-uint64(dy+l+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dy+l))) = uint8(kl)
	mQ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	gZ = mQ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = gZ
	f = gZ
	goto aY
f:
	kr = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(kr)
	C = bJ
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[164]))) = 31
	goto a1
a3:
	dJ = *(*int64)(unsafe.Add(a, uint64(l0)))
	kA = 131
	if guarded && uint64(dJ+aU) >= m.MaxMem || !guarded && uint64(dJ+aU)|(m.MemSize.Load()-uint64(dJ+aU+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dJ+aU))) = uint8(kA)
	ha = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aW = ha + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aW
	if 32766 < uint64(ha) {
		a1 = aW
		goto h
	}
	dK = *(*int64)(unsafe.Add(a, uint64(l0)))
	kB = 66
	if guarded && uint64(dK+aW) >= m.MaxMem || !guarded && uint64(dK+aW)|(m.MemSize.Load()-uint64(dK+aW+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dK+aW))) = uint8(kB)
	hb = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aX = hb + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aX
	if 32766 < uint64(hb) {
		a1 = aX
		goto h
	}
	dL = *(*int64)(unsafe.Add(a, uint64(l0)))
	kC = 128
	if guarded && uint64(dL+aX) >= m.MaxMem || !guarded && uint64(dL+aX)|(m.MemSize.Load()-uint64(dL+aX+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dL+aX))) = uint8(kC)
	hc = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aY = hc + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aY
	if 32766 < uint64(hc) {
		a1 = aY
		goto h
	}
	dM = *(*int64)(unsafe.Add(a, uint64(l0)))
	if l4&1 != 0 {
		goto b6
	}
	fo = 16
b7:
	if guarded && uint64(dM+aY) >= m.MaxMem || !guarded && uint64(dM+aY)|(m.MemSize.Load()-uint64(dM+aY+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dM+aY))) = uint8(fo)
	hd = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aZ = hd + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aZ
	if 32766 < uint64(hd) {
		a1 = aZ
		goto h
	}
	dN = *(*int64)(unsafe.Add(a, uint64(l0)))
	if l4&1 != 0 {
		goto b8
	}
	fp = 82
b9:
	if guarded && uint64(dN+aZ) >= m.MaxMem || !guarded && uint64(dN+aZ)|(m.MemSize.Load()-uint64(dN+aZ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dN+aZ))) = uint8(fp)
	he = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a0 = he + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a0
	if 32766 < uint64(he) {
		a1 = a0
		goto h
	}
	dO = *(*int64)(unsafe.Add(a, uint64(l0)))
	kD = 113
	if guarded && uint64(dO+a0) >= m.MaxMem || !guarded && uint64(dO+a0)|(m.MemSize.Load()-uint64(dO+a0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dO+a0))) = uint8(kD)
	mS = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hf = mS + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hf
	D = hf
	goto a4
a2:
	kt = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(kt)
	aV = C
	goto g
b6:
	fo = 4
	goto b7
b8:
	fp = 81
	goto b9
a5:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[164]))) = 32
	goto a6
L:
	kI = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(kI)
	E = hi
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[164]))) = 33
	goto a9
i:
	kP = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(kP)
	a7 = bK
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[164]))) = 31
	goto bc
be:
	d1 = *(*int64)(unsafe.Add(a, uint64(l0)))
	kY = 131
	if guarded && uint64(d1+bP) >= m.MaxMem || !guarded && uint64(d1+bP)|(m.MemSize.Load()-uint64(d1+bP+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d1+bP))) = uint8(kY)
	ht = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bQ = ht + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bQ
	if 32766 < uint64(ht) {
		goto k
	}
	d2 = *(*int64)(unsafe.Add(a, uint64(l0)))
	kZ = 66
	if guarded && uint64(d2+bQ) >= m.MaxMem || !guarded && uint64(d2+bQ)|(m.MemSize.Load()-uint64(d2+bQ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d2+bQ))) = uint8(kZ)
	hu = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bR = hu + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bR
	if 32766 < uint64(hu) {
		goto k
	}
	d3 = *(*int64)(unsafe.Add(a, uint64(l0)))
	k0 = 128
	if guarded && uint64(d3+bR) >= m.MaxMem || !guarded && uint64(d3+bR)|(m.MemSize.Load()-uint64(d3+bR+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d3+bR))) = uint8(k0)
	hv = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bS = hv + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bS
	if 32766 < uint64(hv) {
		goto k
	}
	d4 = *(*int64)(unsafe.Add(a, uint64(l0)))
	k1 = 8
	if guarded && uint64(d4+bS) >= m.MaxMem || !guarded && uint64(d4+bS)|(m.MemSize.Load()-uint64(d4+bS+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d4+bS))) = uint8(k1)
	hw = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bT = hw + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bT
	if 32766 < uint64(hw) {
		goto k
	}
	d5 = *(*int64)(unsafe.Add(a, uint64(l0)))
	k2 = 81
	if guarded && uint64(d5+bT) >= m.MaxMem || !guarded && uint64(d5+bT)|(m.MemSize.Load()-uint64(d5+bT+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d5+bT))) = uint8(k2)
	hx = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bU = hx + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bU
	if 32766 < uint64(hx) {
		goto k
	}
	d6 = *(*int64)(unsafe.Add(a, uint64(l0)))
	k3 = 27
	if guarded && uint64(d6+bU) >= m.MaxMem || !guarded && uint64(d6+bU)|(m.MemSize.Load()-uint64(d6+bU+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d6+bU))) = uint8(k3)
	mV = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hy = mV + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hy
	F = hy
	goto bf
bd:
	kR = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(kR)
	goto j
bg:
	d7 = *(*int64)(unsafe.Add(a, uint64(l0)))
	k5 = 113
	if guarded && uint64(d7+F) >= m.MaxMem || !guarded && uint64(d7+F)|(m.MemSize.Load()-uint64(d7+F+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d7+F))) = uint8(k5)
	mX = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hz = mX + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hz
	G = hz
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[164]))) = 32
	goto bj
ca:
	d9 = *(*int64)(unsafe.Add(a, uint64(l0)))
	k9 = 32
	if guarded && uint64(d9+a8) >= m.MaxMem || !guarded && uint64(d9+a8)|(m.MemSize.Load()-uint64(d9+a8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d9+a8))) = uint8(k9)
	hC = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hD = 1
	a9 = hC + hD
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a9
	hE = l3 - hD
	if 32766 < uint64(hC) {
		hG = hE
		hH = a9
		goto bm
	}
	ea = *(*int64)(unsafe.Add(a, uint64(l0)))
	la = 66
	if guarded && uint64(ea+a9) >= m.MaxMem || !guarded && uint64(ea+a9)|(m.MemSize.Load()-uint64(ea+a9+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ea+a9))) = uint8(la)
	mY = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hF = mY + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hF
	eb = hE
	fg = hF
	goto bn
bk:
	d8 = *(*int64)(unsafe.Add(a, uint64(l0)))
	k8 = 32
	if guarded && uint64(d8+G) >= m.MaxMem || !guarded && uint64(d8+G)|(m.MemSize.Load()-uint64(d8+G+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d8+G))) = uint8(k8)
	hA = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a8 = hA + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a8
	if uint64(hA) < 32767 {
		goto ca
	}
	hB = a8
	goto bl
bo:
	fr = e4 & 255
	goto bp
bq:
	ec = *(*int64)(unsafe.Add(a, uint64(l0)))
	lc = cg | 128
	if guarded && uint64(ec+g) >= m.MaxMem || !guarded && uint64(ec+g)|(m.MemSize.Load()-uint64(ec+g+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ec+g))) = uint8(lc)
	mZ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hI = mZ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hI
	ed = hI
	goto br
cb:
	ek = *(*int64)(unsafe.Add(a, uint64(l0)))
	lm = 255
	if guarded && uint64(ek+bf) >= m.MaxMem || !guarded && uint64(ek+bf)|(m.MemSize.Load()-uint64(ek+bf+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ek+bf))) = uint8(lm)
	hQ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bh = hQ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bh
	if 32766 < uint64(hQ) {
		bm = bh
		goto m
	}
	el = *(*int64)(unsafe.Add(a, uint64(l0)))
	ln = 15
	if guarded && uint64(el+bh) >= m.MaxMem || !guarded && uint64(el+bh)|(m.MemSize.Load()-uint64(el+bh+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(el+bh))) = uint8(ln)
	hR = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bi = hR + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bi
	if 32766 < uint64(hR) {
		bm = bi
		goto m
	}
	em = *(*int64)(unsafe.Add(a, uint64(l0)))
	lo = 66
	if guarded && uint64(em+bi) >= m.MaxMem || !guarded && uint64(em+bi)|(m.MemSize.Load()-uint64(em+bi+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(em+bi))) = uint8(lo)
	hS = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bj = hS + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bj
	if 32767 <= uint64(hS) {
		bm = bj
		goto m
	}
	en = *(*int64)(unsafe.Add(a, uint64(l0)))
	lp = 255
	if guarded && uint64(en+bj) >= m.MaxMem || !guarded && uint64(en+bj)|(m.MemSize.Load()-uint64(en+bj+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(en+bj))) = uint8(lp)
	hT = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bk = hT + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bk
	if 32766 < uint64(hT) {
		bm = bk
		goto m
	}
	eo = *(*int64)(unsafe.Add(a, uint64(l0)))
	lq = 255
	if guarded && uint64(eo+bk) >= m.MaxMem || !guarded && uint64(eo+bk)|(m.MemSize.Load()-uint64(eo+bk+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eo+bk))) = uint8(lq)
	hU = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bl = hU + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bl
	if 32767 <= uint64(hU) {
		bm = bl
		goto m
	}
	ep = *(*int64)(unsafe.Add(a, uint64(l0)))
	lr = 3
	if guarded && uint64(ep+bl) >= m.MaxMem || !guarded && uint64(ep+bl)|(m.MemSize.Load()-uint64(ep+bl+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ep+bl))) = uint8(lr)
	m0 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hV = m0 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hV
	H = hV
	goto bu
cc:
	ef = *(*int64)(unsafe.Add(a, uint64(l0)))
	lg = 124
	if guarded && uint64(ef+ba) >= m.MaxMem || !guarded && uint64(ef+ba)|(m.MemSize.Load()-uint64(ef+ba+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ef+ba))) = uint8(lg)
	hL = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bb = hL + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bb
	if 32766 < uint64(hL) {
		bg = bb
		goto l
	}
	eg = *(*int64)(unsafe.Add(a, uint64(l0)))
	lh = 66
	if guarded && uint64(eg+bb) >= m.MaxMem || !guarded && uint64(eg+bb)|(m.MemSize.Load()-uint64(eg+bb+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eg+bb))) = uint8(lh)
	hM = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bc = hM + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bc
	if 32766 < uint64(hM) {
		bg = bc
		goto l
	}
	eh = *(*int64)(unsafe.Add(a, uint64(l0)))
	li = 255
	if guarded && uint64(eh+bc) >= m.MaxMem || !guarded && uint64(eh+bc)|(m.MemSize.Load()-uint64(eh+bc+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eh+bc))) = uint8(li)
	hN = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bd = hN + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bd
	if 32766 < uint64(hN) {
		bg = bd
		goto l
	}
	ei = *(*int64)(unsafe.Add(a, uint64(l0)))
	lj = 255
	if guarded && uint64(ei+bd) >= m.MaxMem || !guarded && uint64(ei+bd)|(m.MemSize.Load()-uint64(ei+bd+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ei+bd))) = uint8(lj)
	hO = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	be = hO + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = be
	if 32766 < uint64(hO) {
		bg = be
		goto l
	}
	ej = *(*int64)(unsafe.Add(a, uint64(l0)))
	lk = 255
	if guarded && uint64(ej+be) >= m.MaxMem || !guarded && uint64(ej+be)|(m.MemSize.Load()-uint64(ej+be+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ej+be))) = uint8(lk)
	hP = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bf = hP + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bf
	if uint64(hP) < 32767 {
		goto cb
	}
	bg = bf
	goto l
bs:
	ee = *(*int64)(unsafe.Add(a, uint64(l0)))
	le = e6 & 127
	if guarded && uint64(ee+n) >= m.MaxMem || !guarded && uint64(ee+n)|(m.MemSize.Load()-uint64(ee+n+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ee+n))) = uint8(le)
	hJ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ba = hJ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ba
	if uint64(hJ) < 32767 {
		goto cc
	}
	hK = ba
	goto bt
bv:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[164]))) = 31
	goto bw
u:
	lx = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(lx)
	hZ = fi
	goto bx
by:
	eu = *(*int64)(unsafe.Add(a, uint64(l0)))
	ly = e7 | 128
	if guarded && uint64(eu+o) >= m.MaxMem || !guarded && uint64(eu+o)|(m.MemSize.Load()-uint64(eu+o+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eu+o))) = uint8(ly)
	m2 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	h0 = m2 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = h0
	h = h0
	goto bz
b:
	lG = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(lG)
	I = bu
	goto bB
bA:
	lA = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(lA)
	bu = h
	goto b
bC:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[164]))) = 33
	goto bD
P:
	lK = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(lK)
	bw = h9
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[164]))) = 31
	goto bG
bH:
	eG = *(*int64)(unsafe.Add(a, uint64(l0)))
	lQ = 128
	if guarded && uint64(eG+bY) >= m.MaxMem || !guarded && uint64(eG+bY)|(m.MemSize.Load()-uint64(eG+bY+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eG+bY))) = uint8(lQ)
	id = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bZ = id + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bZ
	if 32766 < uint64(id) {
		goto n
	}
	eH = *(*int64)(unsafe.Add(a, uint64(l0)))
	lR = 24
	if guarded && uint64(eH+bZ) >= m.MaxMem || !guarded && uint64(eH+bZ)|(m.MemSize.Load()-uint64(eH+bZ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eH+bZ))) = uint8(lR)
	ie = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	b0 = ie + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = b0
	if 32766 < uint64(ie) {
		goto n
	}
	eI = *(*int64)(unsafe.Add(a, uint64(l0)))
	lS = 131
	if guarded && uint64(eI+b0) >= m.MaxMem || !guarded && uint64(eI+b0)|(m.MemSize.Load()-uint64(eI+b0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eI+b0))) = uint8(lS)
	ig = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	b1 = ig + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = b1
	if 32766 < uint64(ig) {
		goto n
	}
	eJ = *(*int64)(unsafe.Add(a, uint64(l0)))
	lT = 66
	if guarded && uint64(eJ+b1) >= m.MaxMem || !guarded && uint64(eJ+b1)|(m.MemSize.Load()-uint64(eJ+b1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eJ+b1))) = uint8(lT)
	ih = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	b2 = ih + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = b2
	if 32767 <= uint64(ih) {
		goto n
	}
	eK = *(*int64)(unsafe.Add(a, uint64(l0)))
	lU = 128
	if guarded && uint64(eK+b2) >= m.MaxMem || !guarded && uint64(eK+b2)|(m.MemSize.Load()-uint64(eK+b2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eK+b2))) = uint8(lU)
	ii = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	b3 = ii + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = b3
	if 32766 < uint64(ii) {
		goto n
	}
	eL = *(*int64)(unsafe.Add(a, uint64(l0)))
	lV = 8
	if guarded && uint64(eL+b3) >= m.MaxMem || !guarded && uint64(eL+b3)|(m.MemSize.Load()-uint64(eL+b3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eL+b3))) = uint8(lV)
	ij = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	b4 = ij + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = b4
	if 32766 < uint64(ij) {
		goto o
	}
	eM = *(*int64)(unsafe.Add(a, uint64(l0)))
	lW = 81
	if guarded && uint64(eM+b4) >= m.MaxMem || !guarded && uint64(eM+b4)|(m.MemSize.Load()-uint64(eM+b4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eM+b4))) = uint8(lW)
	ik = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	b5 = ik + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = b5
	if 32766 < uint64(ik) {
		goto o
	}
	eN = *(*int64)(unsafe.Add(a, uint64(l0)))
	lX = 27
	if guarded && uint64(eN+b5) >= m.MaxMem || !guarded && uint64(eN+b5)|(m.MemSize.Load()-uint64(eN+b5+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eN+b5))) = uint8(lX)
	il = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	b6 = il + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = b6
	if 32766 < uint64(il) {
		goto o
	}
	eO = *(*int64)(unsafe.Add(a, uint64(l0)))
	lY = 88
	if guarded && uint64(eO+b6) >= m.MaxMem || !guarded && uint64(eO+b6)|(m.MemSize.Load()-uint64(eO+b6+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eO+b6))) = uint8(lY)
	im = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	b7 = im + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = b7
	if 32766 < uint64(im) {
		goto o
	}
	eP = *(*int64)(unsafe.Add(a, uint64(l0)))
	lZ = 113
	if guarded && uint64(eP+b7) >= m.MaxMem || !guarded && uint64(eP+b7)|(m.MemSize.Load()-uint64(eP+b7+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eP+b7))) = uint8(lZ)
	in = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	b8 = in + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = b8
	if 32767 <= uint64(in) {
		goto o
	}
	eQ = *(*int64)(unsafe.Add(a, uint64(l0)))
	l5 = 11
	if guarded && uint64(eQ+b8) >= m.MaxMem || !guarded && uint64(eQ+b8)|(m.MemSize.Load()-uint64(eQ+b8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eQ+b8))) = uint8(l5)
	io = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	b9 = io + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = b9
	l6 = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[166])))
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[166]))) = l6 - 1
	if 32766 < uint64(io) {
		goto w
	}
	eR = *(*int64)(unsafe.Add(a, uint64(l0)))
	l7 = 69
	if guarded && uint64(eR+b9) >= m.MaxMem || !guarded && uint64(eR+b9)|(m.MemSize.Load()-uint64(eR+b9+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eR+b9))) = uint8(l7)
	ip = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ca = ip + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ca
	if 32766 < uint64(ip) {
		goto w
	}
	eS = *(*int64)(unsafe.Add(a, uint64(l0)))
	l8 = 4
	if guarded && uint64(eS+ca) >= m.MaxMem || !guarded && uint64(eS+ca)|(m.MemSize.Load()-uint64(eS+ca+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eS+ca))) = uint8(l8)
	iq = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cb = iq + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cb
	if 32766 < uint64(iq) {
		goto w
	}
	eT = *(*int64)(unsafe.Add(a, uint64(l0)))
	l9 = 64
	if guarded && uint64(eT+cb) >= m.MaxMem || !guarded && uint64(eT+cb)|(m.MemSize.Load()-uint64(eT+cb+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eT+cb))) = uint8(l9)
	m5 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = m5 + 1
	goto bI
bJ:
	eU = *(*int64)(unsafe.Add(a, uint64(l0)))
	mf = 12
	if guarded && uint64(eU+bx) >= m.MaxMem || !guarded && uint64(eU+bx)|(m.MemSize.Load()-uint64(eU+bx+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eU+bx))) = uint8(mf)
	m6 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ir = m6 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ir
	eV = ir
	goto bK
x:
	ml = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(ml)
	goto bN
bL:
	if 32767 < uint64(eV) {
		goto x
	}
	fk = base.I64_extend_i32_u(cj)
	J = eV
	fs = cj
cd:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(J) <= 32767 {
		goto ce
	}
	mj = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(mj)
	fl = J
cf:
	it = int64(uint64(fk) >> 7)
	ft = base.I32_wrap_i64(it)
	if base.B2i32(uint64(fk) < 16384) == 0 {
		fk = it
		J = fl
		fs = ft
		goto cd
	}
	by = fl
	fu = ft
	goto bM
ce:
	eW = *(*int64)(unsafe.Add(a, uint64(l0)))
	mi = fs | 128
	if guarded && uint64(eW+J) >= m.MaxMem || !guarded && uint64(eW+J)|(m.MemSize.Load()-uint64(eW+J+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eW+J))) = uint8(mi)
	m7 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	is = m7 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = is
	fl = is
	goto cf
}
