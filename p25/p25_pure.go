//go:build !(linux || darwin) || !arm64 && !amd64

package p25

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "github.com/goccy/linuxwasm2go/p24"
	"sync/atomic"
	"unsafe"
)

func Fn2873(m *base.Module, l0 int64, l1 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f9, lY, ga, gb, lZ, l2, l3, af, l4, l5, l6, ag, l7, l8, l9, ah int32
	var ma, mb, mc, ai, md, me, mf, aj, mg, mh, mi, B, mj, mk, ml, ak int32
	var mm, mn, mo, al, mp, mq, mr, am, ms, mt, mu, mv, mw, gc, an, mx int32
	var my, mz, C, mA, mB, mC, ao, mD, mE, mF, mG, eN, mH, eO, mI, eP int32
	var mJ, eQ, mK, gd, mL, mM, mN, ge, ap, mO, mP, mQ, aq, mR, mS, mT int32
	var ar, mU, mV, mW, mX, eR, mY, eS, mZ, eT, m0, eU, m1, gf, m2, m3 int32
	var m4, eV, as, m5, m6, m7, df, gg, gh, m8, gi, eW, m9, na, nb, gj int32
	var nc, nd, ne, nf, ng, gk, nh, ni, gl, nj, nk, nl, gm, nm, gn, gp int32
	var gq, gr, bd, bO, dg, nn, gs, no, gt, np, nq, gu, nr, ns, nt, aM int32
	var aN, gv, nu, nv, gw, nw, nx, ny, nz, nA, gx, nB, nC, eX, nD, eY int32
	var gy, nE, nF, nG, nH, gz, nI, nJ, nK, gA, nL, nM, gB, nN, gC, gD int32
	var bP, nO, nP, bQ, nQ, nR, gE, dh, gF, nS, nT, nU, di, nV, nW, nX int32
	var nY, nZ, n0, gG, n1, dj, n2, n3, n4, gH, dk, n5, n6, n7, n8, gI int32
	var n9, oa, ob, gJ, dl, oc, od, oe, dm, of, og, oh, dn, oi, oj, ok int32
	var gK, ol, om, on, oo, op, oq, or, os, ot, ou, ov, ow, ox, oy, oz int32
	var oA, oB, oC, eZ, D, oD, oE, oF, at, oG, oH, oI, oJ, e0, oK, e1 int32
	var oL, e2, oM, e3, oN, gL, oO, oP, oQ, oR, oS, oT, oU, gM, oV, oW int32
	var oX, oY, oZ, o0, o1, o2, o3, o4, gN, o5, o6, gO, o7, o8, o9, pa int32
	var pb, pc, pd, gP, pe, pf, pg, ph, gQ, pi, e4, pj, e5, gR, gS, gT int32
	var pk, pl, e6, gU, pm, gV, pn, gW, po, gX, pp, e7, gY, gZ, pq, g0 int32
	var g1, e8, g2, g3, g4, pr, ps, pt, pu, e9, fa, g5, g6, g7, pv, g8 int32
	var fb, pw, g9, px int32
	var py, h, ha, do, pz, bR, pA, fc, bS, pB, dp, hb, be, hc, hd, a6 int64
	var bT, dq, y, fd, he, x, fe, ff, bU, au, fg, bV, hf, fh, fi, dr int64
	var pC, bW, pD, d, bX, pE, pF, fj, pG, pH, hg, a7, ds, pI, pJ, fk int64
	var pK, E, pL, bY, dt, pM, bZ, pN, F, pO, b0, du, pP, dv, pQ, G int64
	var pR, b1, dw, pS, dx, b2, pT, hh, b3, pU, a8, pV, pW, H, pX, b4 int64
	var dy, pY, b5, pZ, I, p0, b6, dz, p1, b7, hi, p2, hj, p3, b8, p4 int64
	var p5, J, hk, hl, hm, b9, dA, hn, ho, hp, dB, p6, K, hq, hr, hs int64
	var ca, dC, ht, hu, hv, dD, p7, L, hw, hx, hy, cb, dE, hz, hA, hB int64
	var dF, p8, N, hC, hD, hE, cc, dG, hF, hG, hH, dH, hI, hJ, fl, hK int64
	var hL, hM, fm, dI, hN, p9, qa, qb, O, hO, hP, hQ, cd, dJ, hR, hS int64
	var hT, dK, qc, qd, P, hU, hV, hW, ce, dL, hX, hY, hZ, bf, qe, Q int64
	var h0, h1, h2, cf, dM, h3, h4, h5, cg, h6, aO, bg, bh, bi, bj, h7 int64
	var ch, dN, fn, dO, h8, h9, ia, ib, ic, id, qf, R, ie, ig, ih, ci int64
	var dP, ii, ij, ik, dQ, qg, qh, S, il, im, in, cj, dR, io, ip, iq int64
	var bk, qi, T, ir, is, it, ck, dS, iu, iv, iw, cl, ix, aP, bl, bm int64
	var bn, bo, iy, cm, dT, fo, dU, iz, iA, iB, iC, iD, iE, qj, U, iF int64
	var iG, iH, cn, dV, iI, iJ, iK, dW, qk, iL, aQ, iM, iN, iO, iP, ql int64
	var qm, qn, fp, iQ, qo, qp, qq, iR, iS, iT, iU, iV, iW, iX, iY, iZ int64
	var fq, dX, co, fr, qr, f, dY, qs, cp, qt, e, cq, qu, av, qv, qw int64
	var qx, i0, i1, i2, t, n, aw, qy, qz, dZ, fs, aR, d0, bp, qA, i3 int64
	var ft, i4, qB, bq, fu, aS, d1, br, qC, i5, fv, i6, qD, bs, qE, qF int64
	var qG, qH, qI, qJ, aT, qK, V, qL, fw, qM, qN, qO, g, qP, c, qQ int64
	var qR, k, o, cr, qS, fx, i7, u, fy, qT, qU, i8, fz, i9, fA, qV int64
	var ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, qW, fB, jn int64
	var v, fC, qX, qY, jo, fD, jp, fE, cs, qZ, W, ax, ay, q0, jq, jr int64
	var aU, fF, bt, az, js, jt, aA, bu, d2, ju, q1, q2, jv, jw, jx, d3 int64
	var jy, bv, jz, jA, jB, q3, q4, bw, d4, ct, cu, jC, q5, jD, jE, jF int64
	var jG, jH, jI, bx, jJ, q6, jK, q7, jL, d5, jM, jN, jO, q8, q9, ra int64
	var rb, rc, fG, d6, rd, cv, re, cw, fH, rf, rg, rh, p, jP, fI, fJ int64
	var jQ, jR, jS, jT, jU, q, by, cx, d7, jV, d8, jW, bz, j, w, aV int64
	var ri, bA, jX, bB, rj, jY, fK, jZ, j0, rk, rl, fL, rm, j1, fM, j2 int64
	var cy, rn, d9, bC, ro, j3, cz, ea, cA, cB, j4, j5, cC, rp, j6, cD int64
	var j7, rq, cE, aW, rr, rs, rt, eb, ru, j8, cF, j9, rv, fN, aX, X int64
	var aB, ka, cG, ec, rw, ed, rx, kb, ry, fO, aY, Y, aC, kc, cH, ee int64
	var rz, ef, rA, rB, eg, rC, kd, ke, rD, fP, aZ, Z, aD, kf, cI, eh int64
	var rE, ei, rF, kg, rG, kh, cJ, ej, cK, cL, ki, kj, cM, rH, kk, cN int64
	var kl, rI, cO, a0, rJ, rK, rL, ek, rM, km, cP, el, kn, rN, fQ, a1 int64
	var aa, aE, ko, cQ, em, rO, en, rP, kp, rQ, fR, a2, ab, aF, kq, cR int64
	var eo, rR, ep, rS, kr, ks, kt, rT, fS, a3, ac, aG, ku, cS, eq, rU int64
	var er, rV, rW, es, kv, rX, kw, bD, kx, rY, aH, rZ, r0, et, cT, ky int64
	var kz, kA, kB, r1, eu, r2, kC, a9, z, ev, kD, r, cU, r3, r4, fT int64
	var ew, ba, r5, r6, r7, cV, kE, cW, kF, bE, aI, kG, aJ, r8, r9, kH int64
	var kI, kJ, fU, sa, fV, sb, sc, sd, se, kK, kL, kM, a4, fW, cX, cY int64
	var kN, fX, sf, kO, kP, sg, kQ, kR, cZ, c0, kS, kT, sh, kU, kV, si int64
	var sj, sk, kW, kX, kY, ex, ey, sl, c1, sm, kZ, sn, so, sp, ad, k0 int64
	var k1, k2, c2, ez, k3, k4, k5, bF, sq, ae, k6, k7, k8, c3, eA, k9 int64
	var la, lb, c4, lc, a5, bG, bH, bI, bJ, ld, c5, eB, fY, eC, le, lf int64
	var lg, lh, li, lj, sr, ss, lk, st, su, eD, bK, sv, aK, sw, c6, c7 int64
	var sx, eE, sy, ll, fZ, sz, sA, sB, sC, sD, lm, eF, c8, ln, sE, sF int64
	var sG, eG, f0, f1, sH, aL, sI, sJ, lo, lp, lq, lr, sK, eH, sL, ls int64
	var bb, A, eI, lt, s, c9, sM, sN, f2, eJ, bc, sO, sP, sQ, da, lu int64
	var db, sR, sS, sT, i, sU, sV, sW, lv, lw, lx, ly, lz, lA, f3, lB int64
	var lC, lD, lE, sX, sY, lF, lG, lH, lI, f4, sZ, lJ, lK, lL, lM, l int64
	var lN, s0, dc, dd, lO, lP, eK, s1, s2, lQ, lR, s3, s4, lS, f5, bL int64
	var bM, bN, lT, de, eL, eM, s5, lU, f6, lV, lW, f7, f8, lX int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mv, mG, mH, mI, mJ, mK, mL, mX, mY, mZ, m0, m1, m2, nG, nL, nP
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nY, n2, oq, or, oJ, oK, oL, oM, oN, oO, oX, oZ, pc, pd, ps, pt
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = pu, pw, qa, qK, qL, rs, rt, rB, rK, rL, sr, sy, sH, sR
	f9 = 0
	py = m.G0
	h = py - 48
	m.G0 = h
	if guarded && uint64(l1+16) >= m.MaxMem || !guarded && uint64(l1+16)|(m.MemSize.Load()-uint64(l1+16+8)) >= 1<<48 {
		panic(oob{})
	}
	ha = *(*int64)(unsafe.Add(a, uint64(l1+16)))
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	lY = *(*int32)(unsafe.Add(a, _consts[1]))
	if lY <= f9 {
		goto aB
	}
	if guarded && uint64(l0+2904) >= m.MaxMem || !guarded && uint64(l0+2904)|(m.MemSize.Load()-uint64(l0+2904+4)) >= 1<<48 {
		panic(oob{})
	}
	do = int64(*(*int32)(unsafe.Add(a, uint64(l0+2904))))
	if !guarded && m.MemSize.Load() < uint64(_consts[2]) {
		panic(oob{})
	}
	pz = *(*int64)(unsafe.Add(a, _consts[3]))
	if ha == 0 {
		goto aC
	}
	bR = ha
aD:
	if guarded && uint64(do<<3+bR+1160) >= m.MaxMem || !guarded && uint64(do<<3+bR+1160)|(m.MemSize.Load()-uint64(do<<3+bR+1160+8)) >= 1<<48 {
		panic(oob{})
	}
	pA = *(*int64)(unsafe.Add(a, uint64(do<<3+bR+1160)))
	fc = pA - -64
aE:
	bS = fc + 176
	if guarded && uint64(bS) >= m.MaxMem || !guarded && uint64(bS)|(m.MemSize.Load()-uint64(bS+8)) >= 1<<48 {
		panic(oob{})
	}
	pB = *(*int64)(unsafe.Add(a, uint64(bS)))
	if l0 != pB {
		goto aF
	}
aG:
	dp = l0 + 2960
	hb = l0 + 3200
	be = l1 + 80
	hc = 32
	hd = h + hc
	a6 = l1 + 72
	bT = l1 - -64
	dq = l1 + 16
	y = l1 + 48
	fd = l1 + 52
	he = l1 + 50
	x = l0 + 2904
	fe = l1 + 56
	ff = l1 + 49
	bU = l1 + 51
	au = fc + 168
	fg = l1 + 53
	bV = l0 + 3056
	ga = f9
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gb = 0
	if !guarded && uint64(be)|(m.MemSize.Load()-uint64(be+20)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(be)+16)) = gb
	hf = 0
	*(*int64)(unsafe.Add(a, uint64(be)+8)) = hf
	*(*int64)(unsafe.Add(a, uint64(be))) = hf
	fh = *(*int64)(unsafe.Add(a, uint64(a6)))
	fi = *(*int64)(unsafe.Add(a, uint64(dq)))
	lZ = *(*int32)(unsafe.Add(a, _consts[1]))
	if gb < lZ {
		goto aI
	}
	d = hb
aJ:
	bX = d + 176
	if guarded && uint64(bX) >= m.MaxMem || !guarded && uint64(bX)|(m.MemSize.Load()-uint64(bX+8)) >= 1<<48 {
		panic(oob{})
	}
	pE = *(*int64)(unsafe.Add(a, uint64(bX)))
	if l0 != pE {
		goto aK
	}
	fj = fi
aL:
	if !guarded && m.MemSize.Load() < uint64(_consts[4]) {
		panic(oob{})
	}
	pG = *(*int64)(unsafe.Add(a, _consts[5]))
	pH = *(*int64)(unsafe.Add(a, _consts[6]))
	if 0 <= pG-pH+400 {
		goto n
	}
	l2 = *(*int32)(unsafe.Add(a, _consts[1]))
	if l2 <= 0 {
		goto n
	}
	hg = *(*int64)(unsafe.Add(a, _consts[3]))
	if fj == 0 {
		goto aM
	}
	a7 = fj
aN:
	if guarded && uint64(a7+952) >= m.MaxMem || !guarded && uint64(a7+952)|(m.MemSize.Load()-uint64(a7+952+8)) >= 1<<48 {
		panic(oob{})
	}
	ds = *(*int64)(unsafe.Add(a, uint64(a7+952)))
	if guarded && uint64(ds+1632) >= m.MaxMem || !guarded && uint64(ds+1632)|(m.MemSize.Load()-uint64(ds+1632+8)) >= 1<<48 {
		panic(oob{})
	}
	pI = *(*int64)(unsafe.Add(a, uint64(ds+1632)))
	l3 = *(*int32)(unsafe.Add(a, _consts[7]))
	if pI <= base.I64_extend_i32_u(l3<<6) {
		goto n
	}
	if a7 == hg {
		goto aO
	}
aP:
	m.StepsLeft = b - 1
	Fn2442(m, a7)
	a = m.M
	b = m.StepsLeft
n:
	fk = d + 136
	m.StepsLeft = b - 1
	Fn1532(m, fk)
	a = m.M
	b = m.StepsLeft
	af = 58
	pK = m.G0
	E = pK - 16
	m.G0 = E
	l4 = *(*int32)(unsafe.Add(a, _consts[1]))
	if l4 <= 0 {
		goto aQ
	}
	if guarded && uint64(base.I64_extend_i32_s(af)+12029280) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(af)+12029280)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(af)+12029280+1)) >= 1<<48 {
		panic(oob{})
	}
	bY = int64(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_s(af)+12029280))))
	if bY == 255 {
		goto aR
	}
	if guarded && uint64(d-48) >= m.MaxMem || !guarded && uint64(d-48)|(m.MemSize.Load()-uint64(d-48+8)) >= 1<<48 {
		panic(oob{})
	}
	dt = *(*int64)(unsafe.Add(a, uint64(d-48)))
	if guarded && uint64(dt+bY<<3) >= m.MaxMem || !guarded && uint64(dt+bY<<3)|(m.MemSize.Load()-uint64(dt+bY<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	pM = *(*int64)(unsafe.Add(a, uint64(dt+bY<<3)))
	bZ = pM
o:
	m.G0 = E + 16
	ag = 14
	pN = m.G0
	F = pN - 16
	m.G0 = F
	l7 = *(*int32)(unsafe.Add(a, _consts[1]))
	if l7 <= 0 {
		goto aS
	}
	if guarded && uint64(base.I64_extend_i32_s(ag)+12029280) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(ag)+12029280)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(ag)+12029280+1)) >= 1<<48 {
		panic(oob{})
	}
	b0 = int64(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_s(ag)+12029280))))
	if b0 == 255 {
		goto aT
	}
	if guarded && uint64(d-48) >= m.MaxMem || !guarded && uint64(d-48)|(m.MemSize.Load()-uint64(d-48+8)) >= 1<<48 {
		panic(oob{})
	}
	du = *(*int64)(unsafe.Add(a, uint64(d-48)))
	if guarded && uint64(du+b0<<3) >= m.MaxMem || !guarded && uint64(du+b0<<3)|(m.MemSize.Load()-uint64(du+b0<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	pP = *(*int64)(unsafe.Add(a, uint64(du+b0<<3)))
	dv = pP
p:
	m.G0 = F + 16
	ah = 28
	pQ = m.G0
	G = pQ - 16
	m.G0 = G
	ma = *(*int32)(unsafe.Add(a, _consts[1]))
	if ma <= 0 {
		goto aU
	}
	if guarded && uint64(base.I64_extend_i32_s(ah)+12029280) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(ah)+12029280)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(ah)+12029280+1)) >= 1<<48 {
		panic(oob{})
	}
	b1 = int64(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_s(ah)+12029280))))
	if b1 == 255 {
		goto aV
	}
	if guarded && uint64(d-48) >= m.MaxMem || !guarded && uint64(d-48)|(m.MemSize.Load()-uint64(d-48+8)) >= 1<<48 {
		panic(oob{})
	}
	dw = *(*int64)(unsafe.Add(a, uint64(d-48)))
	if guarded && uint64(dw+b1<<3) >= m.MaxMem || !guarded && uint64(dw+b1<<3)|(m.MemSize.Load()-uint64(dw+b1<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	pS = *(*int64)(unsafe.Add(a, uint64(dw+b1<<3)))
	dx = pS
q:
	m.G0 = G + 16
	b2 = d + 104
	if guarded && uint64(b2) >= m.MaxMem || !guarded && uint64(b2)|(m.MemSize.Load()-uint64(b2+8)) >= 1<<48 {
		panic(oob{})
	}
	pT = *(*int64)(unsafe.Add(a, uint64(b2)))
	hh = dv + dx
	*(*int64)(unsafe.Add(a, uint64(b2))) = hh
	b3 = d + 96
	if guarded && uint64(b3) >= m.MaxMem || !guarded && uint64(b3)|(m.MemSize.Load()-uint64(b3+8)) >= 1<<48 {
		panic(oob{})
	}
	pU = *(*int64)(unsafe.Add(a, uint64(b3)))
	*(*int64)(unsafe.Add(a, uint64(b3))) = bZ
	a8 = d + 88
	if guarded && uint64(a8) >= m.MaxMem || !guarded && uint64(a8)|(m.MemSize.Load()-uint64(a8+8)) >= 1<<48 {
		panic(oob{})
	}
	pV = *(*int64)(unsafe.Add(a, uint64(a8)))
	*(*int64)(unsafe.Add(a, uint64(a8))) = pV + (bZ - pU) + (hh-pT)<<5
	ai = 59
	pW = m.G0
	H = pW - 16
	m.G0 = H
	md = *(*int32)(unsafe.Add(a, _consts[1]))
	if md <= 0 {
		goto aW
	}
	if guarded && uint64(base.I64_extend_i32_s(ai)+12029280) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(ai)+12029280)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(ai)+12029280+1)) >= 1<<48 {
		panic(oob{})
	}
	b4 = int64(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_s(ai)+12029280))))
	if b4 == 255 {
		goto aX
	}
	if guarded && uint64(d-48) >= m.MaxMem || !guarded && uint64(d-48)|(m.MemSize.Load()-uint64(d-48+8)) >= 1<<48 {
		panic(oob{})
	}
	dy = *(*int64)(unsafe.Add(a, uint64(d-48)))
	if guarded && uint64(dy+b4<<3) >= m.MaxMem || !guarded && uint64(dy+b4<<3)|(m.MemSize.Load()-uint64(dy+b4<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	pY = *(*int64)(unsafe.Add(a, uint64(dy+b4<<3)))
	b5 = pY
r:
	m.G0 = H + 16
	aj = 15
	pZ = m.G0
	I = pZ - 16
	m.G0 = I
	mg = *(*int32)(unsafe.Add(a, _consts[1]))
	if mg <= 0 {
		goto aY
	}
	if guarded && uint64(base.I64_extend_i32_s(aj)+12029280) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(aj)+12029280)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(aj)+12029280+1)) >= 1<<48 {
		panic(oob{})
	}
	b6 = int64(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_s(aj)+12029280))))
	if b6 == 255 {
		goto aZ
	}
	if guarded && uint64(d-48) >= m.MaxMem || !guarded && uint64(d-48)|(m.MemSize.Load()-uint64(d-48+8)) >= 1<<48 {
		panic(oob{})
	}
	dz = *(*int64)(unsafe.Add(a, uint64(d-48)))
	if guarded && uint64(dz+b6<<3) >= m.MaxMem || !guarded && uint64(dz+b6<<3)|(m.MemSize.Load()-uint64(dz+b6<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	p1 = *(*int64)(unsafe.Add(a, uint64(dz+b6<<3)))
	b7 = p1
s:
	m.G0 = I + 16
	hi = d + 128
	p2 = *(*int64)(unsafe.Add(a, uint64(hi)))
	*(*int64)(unsafe.Add(a, uint64(hi))) = b7
	hj = d + 120
	p3 = *(*int64)(unsafe.Add(a, uint64(hj)))
	*(*int64)(unsafe.Add(a, uint64(hj))) = b5
	b8 = d + 112
	p4 = *(*int64)(unsafe.Add(a, uint64(b8)))
	*(*int64)(unsafe.Add(a, uint64(b8))) = b5 + p4 - p3 + (b7-p2)<<5
	B = 0
	p5 = m.G0
	J = p5 - 16
	m.G0 = J
	mj = *(*int32)(unsafe.Add(a, _consts[1]))
	if mj <= B {
		goto a0
	}
	if guarded && uint64(base.I64_extend_i32_s(B)+12029280) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(B)+12029280)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(B)+12029280+1)) >= 1<<48 {
		panic(oob{})
	}
	b9 = int64(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_s(B)+12029280))))
	if b9 == 255 {
		goto a1
	}
	if guarded && uint64(d-48) >= m.MaxMem || !guarded && uint64(d-48)|(m.MemSize.Load()-uint64(d-48+8)) >= 1<<48 {
		panic(oob{})
	}
	dA = *(*int64)(unsafe.Add(a, uint64(d-48)))
	if guarded && uint64(dA+b9<<3) >= m.MaxMem || !guarded && uint64(dA+b9<<3)|(m.MemSize.Load()-uint64(dA+b9<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	hn = *(*int64)(unsafe.Add(a, uint64(dA+b9<<3)))
	ho = 0
	if ho < hn {
		goto a2
	}
	hp = ho
a3:
	dB = hp
t:
	m.G0 = J + 16
	ak = 1
	p6 = m.G0
	K = p6 - 16
	m.G0 = K
	mm = *(*int32)(unsafe.Add(a, _consts[1]))
	if mm <= 0 {
		goto a4
	}
	if guarded && uint64(base.I64_extend_i32_s(ak)+12029280) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(ak)+12029280)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(ak)+12029280+1)) >= 1<<48 {
		panic(oob{})
	}
	ca = int64(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_s(ak)+12029280))))
	if ca == 255 {
		goto a5
	}
	if guarded && uint64(d-48) >= m.MaxMem || !guarded && uint64(d-48)|(m.MemSize.Load()-uint64(d-48+8)) >= 1<<48 {
		panic(oob{})
	}
	dC = *(*int64)(unsafe.Add(a, uint64(d-48)))
	if guarded && uint64(dC+ca<<3) >= m.MaxMem || !guarded && uint64(dC+ca<<3)|(m.MemSize.Load()-uint64(dC+ca<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	ht = *(*int64)(unsafe.Add(a, uint64(dC+ca<<3)))
	hu = 0
	if hu < ht {
		goto a6
	}
	hv = hu
a7:
	dD = hv
u:
	m.G0 = K + 16
	al = 2
	p7 = m.G0
	L = p7 - 16
	m.G0 = L
	mp = *(*int32)(unsafe.Add(a, _consts[1]))
	if mp <= 0 {
		goto a8
	}
	if guarded && uint64(base.I64_extend_i32_s(al)+12029280) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(al)+12029280)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(al)+12029280+1)) >= 1<<48 {
		panic(oob{})
	}
	cb = int64(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_s(al)+12029280))))
	if cb == 255 {
		goto a9
	}
	if guarded && uint64(d-48) >= m.MaxMem || !guarded && uint64(d-48)|(m.MemSize.Load()-uint64(d-48+8)) >= 1<<48 {
		panic(oob{})
	}
	dE = *(*int64)(unsafe.Add(a, uint64(d-48)))
	if guarded && uint64(dE+cb<<3) >= m.MaxMem || !guarded && uint64(dE+cb<<3)|(m.MemSize.Load()-uint64(dE+cb<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	hz = *(*int64)(unsafe.Add(a, uint64(dE+cb<<3)))
	hA = 0
	if hA < hz {
		goto ba
	}
	hB = hA
bb:
	dF = hB
v:
	m.G0 = L + 16
	am = 3
	p8 = m.G0
	N = p8 - 16
	m.G0 = N
	ms = *(*int32)(unsafe.Add(a, _consts[1]))
	if ms <= 0 {
		goto bc
	}
	if guarded && uint64(base.I64_extend_i32_s(am)+12029280) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(am)+12029280)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(am)+12029280+1)) >= 1<<48 {
		panic(oob{})
	}
	cc = int64(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_s(am)+12029280))))
	if cc == 255 {
		goto bd
	}
	if guarded && uint64(d-48) >= m.MaxMem || !guarded && uint64(d-48)|(m.MemSize.Load()-uint64(d-48+8)) >= 1<<48 {
		panic(oob{})
	}
	dG = *(*int64)(unsafe.Add(a, uint64(d-48)))
	if guarded && uint64(dG+cc<<3) >= m.MaxMem || !guarded && uint64(dG+cc<<3)|(m.MemSize.Load()-uint64(dG+cc<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	hF = *(*int64)(unsafe.Add(a, uint64(dG+cc<<3)))
	hG = 0
	if hG < hF {
		goto be
	}
	hH = hG
bf:
	dH = hH
w:
	m.G0 = N + 16
	hI = int64(uint64(dB+dD+dF+dH) >> 2)
	hJ = *(*int64)(unsafe.Add(a, uint64(b8)))
	fl = *(*int64)(unsafe.Add(a, uint64(a8)))
	if uint64(hI) < uint64(hJ+fl) {
		goto bg
	}
	hN = fl
bh:
	*(*int64)(unsafe.Add(a, uint64(l1+24))) = hN
	p9 = *(*int64)(unsafe.Add(a, uint64(b8)))
	*(*int64)(unsafe.Add(a, uint64(l1+hc))) = p9
	qa = 0
	mv = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(fk)), 65535, base.Ui32(int32(1))))
	mw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[8]))))
	if mw != 0 {
		goto bi
	}
bj:
	gc = int32(*(*uint16)(unsafe.Add(a, uint64(y))))
	if gc&4 == 0 {
		goto bk
	}
	eV = gc | 3
S:
	*(*uint16)(unsafe.Add(a, uint64(y))) = uint16(eV)
	as = 2
	qj = m.G0
	U = qj - 16
	m.G0 = U
	m5 = *(*int32)(unsafe.Add(a, _consts[1]))
	if m5 <= 0 {
		goto bl
	}
	if guarded && uint64(base.I64_extend_i32_s(as)+12029280) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(as)+12029280)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(as)+12029280+1)) >= 1<<48 {
		panic(oob{})
	}
	cn = int64(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_s(as)+12029280))))
	if cn == 255 {
		goto bm
	}
	if guarded && uint64(d-48) >= m.MaxMem || !guarded && uint64(d-48)|(m.MemSize.Load()-uint64(d-48+8)) >= 1<<48 {
		panic(oob{})
	}
	dV = *(*int64)(unsafe.Add(a, uint64(d-48)))
	if guarded && uint64(dV+cn<<3) >= m.MaxMem || !guarded && uint64(dV+cn<<3)|(m.MemSize.Load()-uint64(dV+cn<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	iI = *(*int64)(unsafe.Add(a, uint64(dV+cn<<3)))
	iJ = 0
	if iJ < iI {
		goto bn
	}
	iK = iJ
bo:
	dW = iK
x:
	m.G0 = U + 16
	df = int32(*(*uint16)(unsafe.Add(a, uint64(y))))
	if df&130 != 0 {
		goto bp
	}
	gg = -32768
bq:
	qk = int64(*(*int8)(unsafe.Add(a, uint64(fd))))
	iL = qk & 4294967295
	if int64(uint64(dW)>>(uint(iL)%64)) != 0 {
		goto br
	}
	gh = 0
bs:
	m8 = gh | df&32767
	*(*uint16)(unsafe.Add(a, uint64(y))) = uint16(m8)
	aQ = *(*int64)(unsafe.Add(a, uint64(dq)))
	if aQ == 0 {
		goto bt
	}
bu:
	fq = 0
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h)+16)) = fq
	*(*int64)(unsafe.Add(a, uint64(h)+8)) = l0
	dX = m.G1
	co = dX + 44
	if guarded && uint64(co) >= m.MaxMem || !guarded && uint64(co)|(m.MemSize.Load()-uint64(co+4)) >= 1<<48 {
		panic(oob{})
	}
	nb = *(*int32)(unsafe.Add(a, uint64(co)))
	gj = nb&131072 | df&4096
	if gj != 0 {
		goto bv
	}
	fr = h + 8
bw:
	m.StepsLeft = b - 1
	qr = Fn3731(m, aQ, fq, fr)
	a = m.M
	b = m.StepsLeft
	f = qr
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nc = *(*int32)(unsafe.Add(a, _consts[1]))
	if 0 < nc {
		goto by
	}
	e = hb
bz:
	cq = e + 176
	if guarded && uint64(cq) >= m.MaxMem || !guarded && uint64(cq)|(m.MemSize.Load()-uint64(cq+8)) >= 1<<48 {
		panic(oob{})
	}
	qu = *(*int64)(unsafe.Add(a, uint64(cq)))
	if l0 != qu {
		goto bA
	}
bB:
	m.StepsLeft = b - 1
	Fn164(m)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if guarded && uint64(av+8) >= m.MaxMem || !guarded && uint64(av+8)|(m.MemSize.Load()-uint64(av+8+4)) >= 1<<48 {
		panic(oob{})
	}
	nd = *(*int32)(unsafe.Add(a, uint64(av+8)))
	if nd != 0 {
		goto y
	}
	if guarded && uint64(av) >= m.MaxMem || !guarded && uint64(av)|(m.MemSize.Load()-uint64(av+8)) >= 1<<48 {
		panic(oob{})
	}
	qv = *(*int64)(unsafe.Add(a, uint64(av)))
	if qv&16 == 0 {
		goto y
	}
	ne = m.G2
	if ne == 0 {
		goto y
	}
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1106(m, 1)
	a = m.M
	b = m.StepsLeft
	qw = *(*int64)(unsafe.Add(a, uint64(av)))
	if qw&16 != 0 {
		goto bC
	}
bD:
	nf = *(*int32)(unsafe.Add(a, _consts[1]))
	if 0 < nf {
		goto bE
	}
bF:
	nh = *(*int32)(unsafe.Add(a, _consts[1]))
	if nh <= 0 {
		goto z
	}
	if f == aQ {
		goto z
	}
	qE = *(*int64)(unsafe.Add(a, _consts[3]))
	if f == qE {
		goto z
	}
	if guarded && uint64(f+320) >= m.MaxMem || !guarded && uint64(f+320)|(m.MemSize.Load()-uint64(f+320+8)) >= 1<<48 {
		panic(oob{})
	}
	qF = *(*int64)(unsafe.Add(a, uint64(f+320)))
	if guarded && uint64(f+256) >= m.MaxMem || !guarded && uint64(f+256)|(m.MemSize.Load()-uint64(f+256+8)) >= 1<<48 {
		panic(oob{})
	}
	qG = *(*int64)(unsafe.Add(a, uint64(f+256)))
	if uint64(qG) <= uint64(qF) {
		goto i
	}
z:
	ni = *(*int32)(unsafe.Add(a, _consts[1]))
	if ni <= 0 {
		goto b
	}
	if f == aQ {
		goto b
	}
	qH = *(*int64)(unsafe.Add(a, _consts[3]))
	if f == qH {
		goto b
	}
	if guarded && uint64(f+344) >= m.MaxMem || !guarded && uint64(f+344)|(m.MemSize.Load()-uint64(f+344+8)) >= 1<<48 {
		panic(oob{})
	}
	qI = *(*int64)(unsafe.Add(a, uint64(f+344)))
	if guarded && uint64(f+256) >= m.MaxMem || !guarded && uint64(f+256)|(m.MemSize.Load()-uint64(f+256+8)) >= 1<<48 {
		panic(oob{})
	}
	qJ = *(*int64)(unsafe.Add(a, uint64(f+256)))
	if uint64(qI) < uint64(qJ) {
		goto b
	}
	gl = int32(*(*uint16)(unsafe.Add(a, uint64(y))))
	if gl&1024 == 0 {
		goto bG
	}
	aT = base.I64_extend_i32_u(int32(0)) << 3
	if guarded && uint64(f+aT+1040) >= m.MaxMem || !guarded && uint64(f+aT+1040)|(m.MemSize.Load()-uint64(f+aT+1040+8)) >= 1<<48 {
		panic(oob{})
	}
	qK = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(f+aT+1040))), base.Ui64(int64(1))))
	m.StepsLeft = b - 1
	Fn2344(m, f+824)
	a = m.M
	b = m.StepsLeft
	V = f
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(V+aT+960) >= m.MaxMem || !guarded && uint64(V+aT+960)|(m.MemSize.Load()-uint64(V+aT+960+8)) >= 1<<48 {
		panic(oob{})
	}
	qL = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(V+aT+960))), base.Ui64(int64(1))))
	m.StepsLeft = b - 1
	Fn2344(m, V+760)
	a = m.M
	b = m.StepsLeft
	nk = *(*int32)(unsafe.Add(a, _consts[0]))
	if nk <= 0 {
		goto b
	}
	nl = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if nl&2 != 0 {
		goto b
	}
	if guarded && uint64(V+184) >= m.MaxMem || !guarded && uint64(V+184)|(m.MemSize.Load()-uint64(V+184+8)) >= 1<<48 {
		panic(oob{})
	}
	fw = *(*int64)(unsafe.Add(a, uint64(V+184)))
	if fw == 0 {
		goto b
	}
	qM = *(*int64)(unsafe.Add(a, _consts[3]))
	if fw != qM {
		V = fw
		goto bH
	}
b:
	if guarded && uint64(bT) >= m.MaxMem || !guarded && uint64(bT)|(m.MemSize.Load()-uint64(bT+8)) >= 1<<48 {
		panic(oob{})
	}
	qN = *(*int64)(unsafe.Add(a, uint64(bT)))
	qO = *(*int64)(unsafe.Add(a, uint64(a6)))
	g = 0
	gm = 0
	qP = m.G0
	c = qP - 272
	m.G0 = c
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	qQ = *(*int64)(unsafe.Add(a, uint64(l1)))
	nm = *(*int32)(unsafe.Add(a, _consts[1]))
	if gm < nm {
		goto bI
	}
	k = g
bJ:
	o = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+152)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+144)) = o
	*(*int64)(unsafe.Add(a, uint64(c)+136)) = o
	*(*int64)(unsafe.Add(a, uint64(c)+128)) = o
	*(*int64)(unsafe.Add(a, uint64(c)+120)) = o
	*(*int64)(unsafe.Add(a, uint64(c)+112)) = o
	*(*int64)(unsafe.Add(a, uint64(c)+64)) = o
	*(*int64)(unsafe.Add(a, uint64(c)+72)) = o
	*(*int64)(unsafe.Add(a, uint64(c)+80)) = o
	*(*int64)(unsafe.Add(a, uint64(c)+88)) = o
	*(*int64)(unsafe.Add(a, uint64(c)+96)) = o
	*(*int64)(unsafe.Add(a, uint64(c))) = o
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = o
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = o
	*(*int64)(unsafe.Add(a, uint64(c)+24)) = o
	*(*int64)(unsafe.Add(a, uint64(c)+32)) = o
	*(*int64)(unsafe.Add(a, uint64(c)+40)) = o
	*(*int64)(unsafe.Add(a, uint64(c)+48)) = o
	*(*int64)(unsafe.Add(a, uint64(c)+56)) = o
	gn = int32(*(*uint16)(unsafe.Add(a, uint64(l1+48))))
	if gn&512 != 0 {
		goto bK
	}
	gr = *(*int32)(unsafe.Add(a, _consts[10]))
	if gr == 201 {
		goto bL
	}
	bd = gr
T:
	bO = 3
	dg = 1
	if gn&64 == 0 {
		W = g
		ax = g
		ay = g
		aM = bO
		aN = dg
		goto c
	}
	if k == 0 {
		goto bM
	}
	fx = *(*int64)(unsafe.Add(a, _consts[11]))
	nn = *(*int32)(unsafe.Add(a, _consts[1]))
	if nn <= 0 {
		fA = fx
		goto U
	}
	i7 = *(*int64)(unsafe.Add(a, _consts[3]))
	if k == i7 {
		fA = fx
		goto U
	}
	u = k
	fy = fx
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(u+608) >= m.MaxMem || !guarded && uint64(u+608)|(m.MemSize.Load()-uint64(u+608+8)) >= 1<<48 {
		panic(oob{})
	}
	qT = *(*int64)(unsafe.Add(a, uint64(u+608)))
	if guarded && uint64(u+448) >= m.MaxMem || !guarded && uint64(u+448)|(m.MemSize.Load()-uint64(u+448+8)) >= 1<<48 {
		panic(oob{})
	}
	qU = *(*int64)(unsafe.Add(a, uint64(u+448)))
	i8 = qT - qU
	if fy < i8 {
		goto bO
	}
	fz = i8
bP:
	if guarded && uint64(u+184) >= m.MaxMem || !guarded && uint64(u+184)|(m.MemSize.Load()-uint64(u+184+8)) >= 1<<48 {
		panic(oob{})
	}
	i9 = *(*int64)(unsafe.Add(a, uint64(u+184)))
	if i9 != i7 {
		u = i9
		fy = fz
		goto bN
	}
	fA = fz
U:
	if fA <= 0 {
		W = g
		ax = g
		ay = g
		aM = bO
		aN = dg
		goto c
	}
bQ:
	if bd == 0 {
		goto bR
	}
bS:
	gs = 0
	if bd == gs {
		goto V
	}
	no = int32(*(*uint8)(unsafe.Add(a, uint64(l1+52))))
	if no != 0 {
		goto V
	}
	W = g
	ax = g
	ay = g
	aM = 0
	aN = gs
c:
	q0 = int64(*(*int8)(unsafe.Add(a, uint64(l1+52))))
	gv = int32(*(*int8)(unsafe.Add(a, uint64(l1+53))))
	jq = *(*int64)(unsafe.Add(a, uint64(l1+16)))
	jr = l1 + 48
	aU = k + 76
	fF = e + 192
	bt = 1296
	az = g
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	js = 0
	if base.B2i32(gv < 0) == 0 {
		goto bU
	}
	bv = js
bV:
	jz = 0
	nv = *(*int32)(unsafe.Add(a, _consts[1]))
	if nv <= 0 {
		goto bW
	}
	if guarded && uint64(k+256) >= m.MaxMem || !guarded && uint64(k+256)|(m.MemSize.Load()-uint64(k+256+8)) >= 1<<48 {
		panic(oob{})
	}
	jB = *(*int64)(unsafe.Add(a, uint64(k+256)))
	if k == jq {
		bw = jz
		d4 = jB
		ct = 0
		goto W
	}
	if !guarded && uint64(k+320)|(m.MemSize.Load()-uint64(k+320+8)) >= 1<<48 {
		panic(oob{})
	}
	q3 = *(*int64)(unsafe.Add(a, uint64(k+320)))
	if !guarded && uint64(k+344)|(m.MemSize.Load()-uint64(k+344+8)) >= 1<<48 {
		panic(oob{})
	}
	q4 = *(*int64)(unsafe.Add(a, uint64(k+344)))
	bw = q3
	d4 = jB
	ct = q4
W:
	if bw|ct != 0 {
		goto bX
	}
	jF = bv
bY:
	jG = int64(uint64(jF) >> (uint(q0&4294967295) % 64))
	if jG != 0 {
		bx = jG
		goto X
	}
	nx = *(*int32)(unsafe.Add(a, _consts[1]))
	if nx <= 0 {
		goto Y
	}
	if guarded && uint64(aU) >= m.MaxMem || !guarded && uint64(aU)|(m.MemSize.Load()-uint64(aU+4)) >= 1<<48 {
		panic(oob{})
	}
	ny = *(*int32)(unsafe.Add(a, uint64(aU)))
	if ny&2 != 0 {
		goto Y
	}
	jH = 32
	if uint64(jH) <= uint64(bv) {
		goto bZ
	}
	jI = bv
b0:
	bx = jI
X:
	switch aM - 1 {
	case 0:
		goto b1
	case 1, 2:
		goto b2
	default:
		d5 = bx
	}
A:
	if guarded && uint64(c+112+az<<3) >= m.MaxMem || !guarded && uint64(c+112+az<<3)|(m.MemSize.Load()-uint64(c+112+az<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+112+az<<3))) = d5
	jM = 8
	jN = az + 1
	if jN != 4 {
		fF = fF + jM
		bt = bt + jM
		az = jN
		goto bT
	}
	jO = jq
b3:
	q8 = *(*int64)(unsafe.Add(a, uint64(c)+144))
	*(*int64)(unsafe.Add(a, uint64(c)+96)) = q8
	q9 = *(*int64)(unsafe.Add(a, uint64(c)+136))
	*(*int64)(unsafe.Add(a, uint64(c)+88)) = q9
	ra = *(*int64)(unsafe.Add(a, uint64(c)+128))
	*(*int64)(unsafe.Add(a, uint64(c)+80)) = ra
	rb = *(*int64)(unsafe.Add(a, uint64(c)+120))
	*(*int64)(unsafe.Add(a, uint64(c)+72)) = rb
	rc = *(*int64)(unsafe.Add(a, uint64(c)+112))
	*(*int64)(unsafe.Add(a, uint64(c)+64)) = rc
	fG = 0
	gx = 0
	if jO != fG {
		eX = gx
		goto Z
	}
	d6 = m.G1
	if guarded && uint64(d6+46) >= m.MaxMem || !guarded && uint64(d6+46)|(m.MemSize.Load()-uint64(d6+46+1)) >= 1<<48 {
		panic(oob{})
	}
	nB = int32(*(*uint8)(unsafe.Add(a, uint64(d6+46))))
	if nB&2 != 0 {
		eX = gx
		goto Z
	}
	nC = int32(*(*uint8)(unsafe.Add(a, uint64(l1+52))))
	eX = base.B2i32(nC == 12)
Z:
	rd = m.G1
	cv = rd + 1824
	if guarded && uint64(cv) >= m.MaxMem || !guarded && uint64(cv)|(m.MemSize.Load()-uint64(cv+8)) >= 1<<48 {
		panic(oob{})
	}
	re = *(*int64)(unsafe.Add(a, uint64(cv)))
	if re == 0 {
		goto b4
	}
b5:
	rf = *(*int64)(unsafe.Add(a, uint64(c)+112))
	if rf != 0 {
		goto aa
	}
	rg = *(*int64)(unsafe.Add(a, uint64(c)+136))
	if rg != 0 {
		goto aa
	}
	rh = *(*int64)(unsafe.Add(a, uint64(c)+128))
	if rh == 0 {
		ey = fG
		goto B
	}
aa:
	p = e + 80
	jP = c + 256
	fI = l1 + 16
	fJ = l1 + 49
	jQ = l1 + 84
	jR = l1 + 88
	jS = l1 + 92
	jT = l1 + 96
	jU = l1 + 48
	q = 0
	by = fG
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = c + 112 + q<<3
	if guarded && uint64(cx) >= m.MaxMem || !guarded && uint64(cx)|(m.MemSize.Load()-uint64(cx+8)) >= 1<<48 {
		panic(oob{})
	}
	d7 = *(*int64)(unsafe.Add(a, uint64(cx)))
	if d7 != 0 {
		goto b6
	}
	aI = by
b7:
	kG = q + 1
	if kG != 4 {
		q = kG
		by = aI
		goto j
	}
	m.StepsLeft = b - 1
	Fn164(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if guarded && uint64(aJ+8) >= m.MaxMem || !guarded && uint64(aJ+8)|(m.MemSize.Load()-uint64(aJ+8+4)) >= 1<<48 {
		panic(oob{})
	}
	oB = *(*int32)(unsafe.Add(a, uint64(aJ+8)))
	if oB != 0 {
		goto C
	}
	if guarded && uint64(aJ) >= m.MaxMem || !guarded && uint64(aJ)|(m.MemSize.Load()-uint64(aJ+8)) >= 1<<48 {
		panic(oob{})
	}
	r8 = *(*int64)(unsafe.Add(a, uint64(aJ)))
	if r8&16 == 0 {
		goto C
	}
	oC = m.G2
	if oC == 0 {
		goto C
	}
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1106(m, 1)
	a = m.M
	b = m.StepsLeft
	r9 = *(*int64)(unsafe.Add(a, uint64(aJ)))
	if r9&16 != 0 {
		goto b8
	}
b9:
	kH = *(*int64)(unsafe.Add(a, uint64(c)+128))
	kI = *(*int64)(unsafe.Add(a, uint64(c)+136))
	kJ = *(*int64)(unsafe.Add(a, uint64(c)+112))
	if eX|base.B2i32(uint64(aI) < uint64(qQ)) == 0 {
		goto ca
	}
	kW = kJ
	kX = kI
	kY = kH
cb:
	ex = 0
	if kW != ex {
		q = ex
		by = aI
		goto j
	}
	if kX != 0 {
		q = ex
		by = aI
		goto j
	}
	if kY != 0 {
		q = ex
		by = aI
		goto j
	}
	ey = aI
B:
	sl = m.G1
	c1 = sl + 1824
	if guarded && uint64(c1) >= m.MaxMem || !guarded && uint64(c1)|(m.MemSize.Load()-uint64(c1+8)) >= 1<<48 {
		panic(oob{})
	}
	sm = *(*int64)(unsafe.Add(a, uint64(c1)))
	if sm == c {
		goto cc
	}
cd:
	kZ = l1 + 72
	sn = *(*int64)(unsafe.Add(a, uint64(kZ)))
	*(*int64)(unsafe.Add(a, uint64(kZ))) = sn + ey
	so = *(*int64)(unsafe.Add(a, _consts[12]))
	if so <= 0 {
		goto ab
	}
	D = 0
	sp = m.G0
	ad = sp - 16
	m.G0 = ad
	oD = *(*int32)(unsafe.Add(a, _consts[1]))
	if oD <= D {
		goto ce
	}
	if guarded && uint64(base.I64_extend_i32_s(D)+12029280) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(D)+12029280)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(D)+12029280+1)) >= 1<<48 {
		panic(oob{})
	}
	c2 = int64(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_s(D)+12029280))))
	if c2 == 255 {
		goto cf
	}
	if guarded && uint64(e-48) >= m.MaxMem || !guarded && uint64(e-48)|(m.MemSize.Load()-uint64(e-48+8)) >= 1<<48 {
		panic(oob{})
	}
	ez = *(*int64)(unsafe.Add(a, uint64(e-48)))
	if guarded && uint64(ez+c2<<3) >= m.MaxMem || !guarded && uint64(ez+c2<<3)|(m.MemSize.Load()-uint64(ez+c2<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	k3 = *(*int64)(unsafe.Add(a, uint64(ez+c2<<3)))
	k4 = 0
	if k4 < k3 {
		goto cg
	}
	k5 = k4
ch:
	bF = k5
D:
	m.G0 = ad + 16
	at = 1
	sq = m.G0
	ae = sq - 16
	m.G0 = ae
	oG = *(*int32)(unsafe.Add(a, _consts[1]))
	if oG <= 0 {
		goto ci
	}
	if guarded && uint64(base.I64_extend_i32_s(at)+12029280) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(at)+12029280)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(at)+12029280+1)) >= 1<<48 {
		panic(oob{})
	}
	c3 = int64(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_s(at)+12029280))))
	if c3 == 255 {
		goto cj
	}
	if guarded && uint64(e-48) >= m.MaxMem || !guarded && uint64(e-48)|(m.MemSize.Load()-uint64(e-48+8)) >= 1<<48 {
		panic(oob{})
	}
	eA = *(*int64)(unsafe.Add(a, uint64(e-48)))
	if guarded && uint64(eA+c3<<3) >= m.MaxMem || !guarded && uint64(eA+c3<<3)|(m.MemSize.Load()-uint64(eA+c3<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	k9 = *(*int64)(unsafe.Add(a, uint64(eA+c3<<3)))
	la = 0
	if la < k9 {
		goto ck
	}
	lb = la
cl:
	c4 = lb
E:
	m.G0 = ae + 16
	lc = int64(uint64(bF+c4) >> 18)
	if lc != 0 {
		goto cm
	}
	lj = bF
cn:
	if uint64(c4) <= uint64(lj) {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn2874(m, 32, e, l1, 1)
	a = m.M
	b = m.StepsLeft
ab:
	m.G0 = c + 272
	oP = *(*int32)(unsafe.Add(a, uint64(fe)))
	if guarded && uint64(x) >= m.MaxMem || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+4)) >= 1<<48 {
		panic(oob{})
	}
	oQ = *(*int32)(unsafe.Add(a, uint64(x)))
	oR = int32(*(*int8)(unsafe.Add(a, uint64(fd))))
	m.StepsLeft = b - 1
	sr = Fn2887(m, oP, oQ, f, oR)
	a = m.M
	b = m.StepsLeft
	oS = int32(*(*uint8)(unsafe.Add(a, uint64(ff))))
	if oS&2 == 0 {
		goto co
	}
cp:
	if gj != 0 {
		goto i
	}
	sC = *(*int64)(unsafe.Add(a, uint64(a6)))
	sD = *(*int64)(unsafe.Add(a, uint64(l1)))
	if uint64(sC) < uint64(sD) {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3732(m, aQ, f)
	a = m.M
	b = m.StepsLeft
cq:
	eF = dX + 1832
	if !guarded && uint64(eF)|(m.MemSize.Load()-uint64(eF+8)) >= 1<<48 {
		panic(oob{})
	}
	c8 = *(*int64)(unsafe.Add(a, uint64(eF)))
	if c8 == 0 {
		goto ac
	}
	ln = *(*int64)(unsafe.Add(a, uint64(dq)))
	if ln != 0 {
		goto cr
	}
cs:
	sF = *(*int64)(unsafe.Add(a, uint64(a6)))
	if guarded && uint64(c8) >= m.MaxMem || !guarded && uint64(c8)|(m.MemSize.Load()-uint64(c8+8)) >= 1<<48 {
		panic(oob{})
	}
	sG = *(*int64)(unsafe.Add(a, uint64(c8)))
	*(*int64)(unsafe.Add(a, uint64(a6))) = sF + sG
	eG = *(*int64)(unsafe.Add(a, uint64(eF)))
	if guarded && uint64(eG) >= m.MaxMem || !guarded && uint64(eG)|(m.MemSize.Load()-uint64(eG+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(eG))) = 0
ac:
	f0 = *(*int64)(unsafe.Add(a, uint64(a6)))
	o1 = int32(*(*uint8)(unsafe.Add(a, uint64(ff))))
	if o1&2 == 0 {
		goto ct
	}
cu:
	f1 = dX + 46
	o4 = int32(*(*uint8)(unsafe.Add(a, uint64(f1))))
	if o4&2 == 0 {
		goto k
	}
	gN = *(*int32)(unsafe.Add(a, uint64(l1+88)))
	if gN == 0 {
		goto ad
	}
	o5 = *(*int32)(unsafe.Add(a, uint64(l1+96)))
	if gN != o5 {
		goto ad
	}
	if guarded && uint64(l0+3392) >= m.MaxMem || !guarded && uint64(l0+3392)|(m.MemSize.Load()-uint64(l0+3392+8)) >= 1<<48 {
		panic(oob{})
	}
	sH = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(l0+3392))), base.Ui64(int64(1))))
ad:
	o6 = *(*int32)(unsafe.Add(a, uint64(l1+92)))
	if o6 == 0 {
		goto k
	}
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h)+40)) = hd
	*(*int64)(unsafe.Add(a, uint64(h)+24)) = 751
	*(*int64)(unsafe.Add(a, uint64(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint64(h)+32)) = hd
	*(*int64)(unsafe.Add(a, uint64(h)+16)) = dX
	gO = *(*int32)(unsafe.Add(a, uint64(co)))
	if gO&131072 != 0 {
		goto ae
	}
	if gO&2113536 == 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn164(m)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if guarded && uint64(aL+8) >= m.MaxMem || !guarded && uint64(aL+8)|(m.MemSize.Load()-uint64(aL+8+4)) >= 1<<48 {
		panic(oob{})
	}
	o7 = *(*int32)(unsafe.Add(a, uint64(aL+8)))
	if o7 != 0 {
		goto F
	}
	if guarded && uint64(aL) >= m.MaxMem || !guarded && uint64(aL)|(m.MemSize.Load()-uint64(aL+8)) >= 1<<48 {
		panic(oob{})
	}
	sI = *(*int64)(unsafe.Add(a, uint64(aL)))
	if sI&16 == 0 {
		goto F
	}
	o8 = m.G2
	if o8 == 0 {
		goto F
	}
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1106(m, 1)
	a = m.M
	b = m.StepsLeft
	sJ = *(*int64)(unsafe.Add(a, uint64(aL)))
	if sJ&16 != 0 {
		goto cv
	}
k:
	gP = *(*int32)(unsafe.Add(a, uint64(be)))
	if gP == 0 {
		goto G
	}
	pe = *(*int32)(unsafe.Add(a, uint64(l1+84)))
	if gP != pe {
		goto G
	}
	pf = int32(*(*uint8)(unsafe.Add(a, uint64(f1))))
	if pf&2 == 0 {
		goto G
	}
	if guarded && uint64(au) >= m.MaxMem || !guarded && uint64(au)|(m.MemSize.Load()-uint64(au+8)) >= 1<<48 {
		panic(oob{})
	}
	sR = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(au))), base.Ui64(int64(2))))
G:
	pg = int32(*(*uint8)(unsafe.Add(a, uint64(f1))))
	if pg&18 != 0 {
		goto H
	}
	ph = int32(*(*uint8)(unsafe.Add(a, uint64(ff))))
	if ph&32 != 0 {
		goto H
	}
	if guarded && uint64(au) >= m.MaxMem || !guarded && uint64(au)|(m.MemSize.Load()-uint64(au+8)) >= 1<<48 {
		panic(oob{})
	}
	sS = *(*int64)(unsafe.Add(a, uint64(au)))
	if base.I32_wrap_i64(sS)&1 == 0 {
		goto cw
	}
cx:
	m.StepsLeft = b - 1
	Fn2864(m, l0, 3)
	a = m.M
	b = m.StepsLeft
H:
	gQ = base.B2i32(f0 != fh) | ga
	pi = int32(*(*uint8)(unsafe.Add(a, uint64(fe))))
	if pi&64 == 0 {
		goto d
	}
	e4 = int32(*(*int8)(unsafe.Add(a, uint64(bU))))
	if e4 == 0 {
		goto d
	}
	if e4 <= 3 {
		goto cy
	}
	if f0 == fh {
		goto d
	}
cz:
	e5 = int32(*(*int8)(unsafe.Add(a, uint64(fg))))
	if 0 <= e5 {
		goto cA
	}
	g0 = e4
cB:
	lF = int64(2) << (uint(base.I64_extend8_s(base.I64_extend_i32_u(g0))) % 64)
	if 32 <= uint64(lF) {
		goto cC
	}
	lG = lF
cD:
	lH = *(*int64)(unsafe.Add(a, _consts[13]))
	lI = 0
	if lI < lH {
		goto cE
	}
	f4 = lI
cF:
	sZ = *(*int64)(unsafe.Add(a, _consts[11]))
	if 0 < sZ {
		goto cG
	}
	lM = f4
cH:
	if uint64(lG) < uint64(lM) {
		ga = gQ
		goto aH
	}
d:
	if gQ&1 != 0 {
		goto cI
	}
	lX = l1 + 48
	g9 = int32(*(*int16)(unsafe.Add(a, uint64(lX))))
	if 0 <= g9 {
		goto I
	}
	px = g9 | 256
	*(*uint16)(unsafe.Add(a, uint64(lX))) = uint16(px)
I:
	m.G0 = h + 48
	m.StepsLeft = b
	return
aB:
	fc = l0 + 3200
	goto aE
aC:
	bR = pz
	goto aD
aF:
	*(*int64)(unsafe.Add(a, uint64(bS))) = l0
	goto aG
aI:
	if guarded && uint64(x) >= m.MaxMem || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+4)) >= 1<<48 {
		panic(oob{})
	}
	dr = int64(*(*int32)(unsafe.Add(a, uint64(x))))
	if !guarded && m.MemSize.Load() < uint64(_consts[2]) {
		panic(oob{})
	}
	pC = *(*int64)(unsafe.Add(a, _consts[3]))
	if fi == 0 {
		goto cJ
	}
	bW = fi
cK:
	if guarded && uint64(dr<<3+bW+1160) >= m.MaxMem || !guarded && uint64(dr<<3+bW+1160)|(m.MemSize.Load()-uint64(dr<<3+bW+1160+8)) >= 1<<48 {
		panic(oob{})
	}
	pD = *(*int64)(unsafe.Add(a, uint64(dr<<3+bW+1160)))
	d = pD - -64
	goto aJ
cJ:
	bW = pC
	goto cK
aK:
	*(*int64)(unsafe.Add(a, uint64(bX))) = l0
	pF = *(*int64)(unsafe.Add(a, uint64(dq)))
	fj = pF
	goto aL
aM:
	a7 = hg
	goto aN
aO:
	pJ = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, _consts[5])) = pJ
	goto aP
aQ:
	if guarded && uint64(base.I64_extend_i32_u(af)<<3+1172224) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(af)<<3+1172224)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(af)<<3+1172224+8)) >= 1<<48 {
		panic(oob{})
	}
	pL = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(af)<<3+1172224)))
	bZ = pL
	goto o
aR:
	l5 = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if l5 != 0 {
		bZ = 0
		goto o
	}
	l6 = 1
	*(*uint8)(unsafe.Add(a, _consts[14])) = uint8(l6)
	if guarded && uint64(E) >= m.MaxMem || !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(E))) = 266706
	if !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(E)+8)) = af
	m.StepsLeft = b - 1
	Fn427(m, 266646, 559, 266662, E)
	a = m.M
	b = m.StepsLeft
	bZ = 0
	goto o
aS:
	if guarded && uint64(base.I64_extend_i32_u(ag)<<3+1172224) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(ag)<<3+1172224)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(ag)<<3+1172224+8)) >= 1<<48 {
		panic(oob{})
	}
	pO = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(ag)<<3+1172224)))
	dv = pO
	goto p
aT:
	l8 = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if l8 != 0 {
		dv = 0
		goto p
	}
	l9 = 1
	*(*uint8)(unsafe.Add(a, _consts[14])) = uint8(l9)
	if guarded && uint64(F) >= m.MaxMem || !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(F))) = 266706
	if !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(F)+8)) = ag
	m.StepsLeft = b - 1
	Fn427(m, 266646, 559, 266662, F)
	a = m.M
	b = m.StepsLeft
	dv = 0
	goto p
aU:
	if guarded && uint64(base.I64_extend_i32_u(ah)<<3+1172224) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(ah)<<3+1172224)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(ah)<<3+1172224+8)) >= 1<<48 {
		panic(oob{})
	}
	pR = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(ah)<<3+1172224)))
	dx = pR
	goto q
aV:
	mb = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if mb != 0 {
		dx = 0
		goto q
	}
	mc = 1
	*(*uint8)(unsafe.Add(a, _consts[14])) = uint8(mc)
	if guarded && uint64(G) >= m.MaxMem || !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(G))) = 266706
	if !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(G)+8)) = ah
	m.StepsLeft = b - 1
	Fn427(m, 266646, 559, 266662, G)
	a = m.M
	b = m.StepsLeft
	dx = 0
	goto q
aW:
	if guarded && uint64(base.I64_extend_i32_u(ai)<<3+1172224) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(ai)<<3+1172224)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(ai)<<3+1172224+8)) >= 1<<48 {
		panic(oob{})
	}
	pX = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(ai)<<3+1172224)))
	b5 = pX
	goto r
aX:
	me = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if me != 0 {
		b5 = 0
		goto r
	}
	mf = 1
	*(*uint8)(unsafe.Add(a, _consts[14])) = uint8(mf)
	if guarded && uint64(H) >= m.MaxMem || !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(H))) = 266706
	if !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(H)+8)) = ai
	m.StepsLeft = b - 1
	Fn427(m, 266646, 559, 266662, H)
	a = m.M
	b = m.StepsLeft
	b5 = 0
	goto r
aY:
	if guarded && uint64(base.I64_extend_i32_u(aj)<<3+1172224) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(aj)<<3+1172224)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(aj)<<3+1172224+8)) >= 1<<48 {
		panic(oob{})
	}
	p0 = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(aj)<<3+1172224)))
	b7 = p0
	goto s
aZ:
	mh = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if mh != 0 {
		b7 = 0
		goto s
	}
	mi = 1
	*(*uint8)(unsafe.Add(a, _consts[14])) = uint8(mi)
	if guarded && uint64(I) >= m.MaxMem || !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(I))) = 266706
	if !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(I)+8)) = aj
	m.StepsLeft = b - 1
	Fn427(m, 266646, 559, 266662, I)
	a = m.M
	b = m.StepsLeft
	b7 = 0
	goto s
a0:
	if guarded && uint64(base.I64_extend_i32_u(B)<<3+1172224) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(B)<<3+1172224)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(B)<<3+1172224+8)) >= 1<<48 {
		panic(oob{})
	}
	hk = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(B)<<3+1172224)))
	hl = 0
	if hl < hk {
		goto cL
	}
	hm = hl
cM:
	dB = hm
	goto t
cL:
	hm = hk
	goto cM
a1:
	mk = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if mk != 0 {
		dB = 0
		goto t
	}
	ml = 1
	*(*uint8)(unsafe.Add(a, _consts[15])) = uint8(ml)
	if guarded && uint64(J) >= m.MaxMem || !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(J))) = 266688
	if !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(J)+8)) = B
	m.StepsLeft = b - 1
	Fn427(m, 266646, 518, 266662, J)
	a = m.M
	b = m.StepsLeft
	dB = 0
	goto t
a2:
	hp = hn
	goto a3
a4:
	if guarded && uint64(base.I64_extend_i32_u(ak)<<3+1172224) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(ak)<<3+1172224)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(ak)<<3+1172224+8)) >= 1<<48 {
		panic(oob{})
	}
	hq = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(ak)<<3+1172224)))
	hr = 0
	if hr < hq {
		goto cN
	}
	hs = hr
cO:
	dD = hs
	goto u
cN:
	hs = hq
	goto cO
a5:
	mn = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if mn != 0 {
		dD = 0
		goto u
	}
	mo = 1
	*(*uint8)(unsafe.Add(a, _consts[15])) = uint8(mo)
	if guarded && uint64(K) >= m.MaxMem || !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(K))) = 266688
	if !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(K)+8)) = ak
	m.StepsLeft = b - 1
	Fn427(m, 266646, 518, 266662, K)
	a = m.M
	b = m.StepsLeft
	dD = 0
	goto u
a6:
	hv = ht
	goto a7
a8:
	if guarded && uint64(base.I64_extend_i32_u(al)<<3+1172224) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(al)<<3+1172224)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(al)<<3+1172224+8)) >= 1<<48 {
		panic(oob{})
	}
	hw = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(al)<<3+1172224)))
	hx = 0
	if hx < hw {
		goto cP
	}
	hy = hx
cQ:
	dF = hy
	goto v
cP:
	hy = hw
	goto cQ
a9:
	mq = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if mq != 0 {
		dF = 0
		goto v
	}
	mr = 1
	*(*uint8)(unsafe.Add(a, _consts[15])) = uint8(mr)
	if guarded && uint64(L) >= m.MaxMem || !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(L))) = 266688
	if !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(L)+8)) = al
	m.StepsLeft = b - 1
	Fn427(m, 266646, 518, 266662, L)
	a = m.M
	b = m.StepsLeft
	dF = 0
	goto v
ba:
	hB = hz
	goto bb
bc:
	if guarded && uint64(base.I64_extend_i32_u(am)<<3+1172224) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(am)<<3+1172224)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(am)<<3+1172224+8)) >= 1<<48 {
		panic(oob{})
	}
	hC = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(am)<<3+1172224)))
	hD = 0
	if hD < hC {
		goto cR
	}
	hE = hD
cS:
	dH = hE
	goto w
cR:
	hE = hC
	goto cS
bd:
	mt = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if mt != 0 {
		dH = 0
		goto w
	}
	mu = 1
	*(*uint8)(unsafe.Add(a, _consts[15])) = uint8(mu)
	if guarded && uint64(N) >= m.MaxMem || !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(N))) = 266688
	if !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(N)+8)) = am
	m.StepsLeft = b - 1
	Fn427(m, 266646, 518, 266662, N)
	a = m.M
	b = m.StepsLeft
	dH = 0
	goto w
be:
	hH = hF
	goto bf
bg:
	hK = hJ
	hL = fl
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hM = 1
	fm = int64(uint64(hK) >> (uint(hM) % 64))
	dI = int64(uint64(hL) >> (uint(hM) % 64))
	if uint64(hI) < uint64(fm+dI) {
		hK = fm
		hL = dI
		goto cT
	}
	*(*int64)(unsafe.Add(a, uint64(b8))) = fm
	*(*int64)(unsafe.Add(a, uint64(a8))) = dI
	hN = dI
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn227(m, fk)
	a = m.M
	b = m.StepsLeft
	goto bj
bk:
	an = 12
	qb = m.G0
	O = qb - 16
	m.G0 = O
	mx = *(*int32)(unsafe.Add(a, _consts[1]))
	if mx <= 0 {
		goto cU
	}
	if guarded && uint64(base.I64_extend_i32_s(an)+12029280) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(an)+12029280)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(an)+12029280+1)) >= 1<<48 {
		panic(oob{})
	}
	cd = int64(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_s(an)+12029280))))
	if cd == 255 {
		goto cV
	}
	if guarded && uint64(d-48) >= m.MaxMem || !guarded && uint64(d-48)|(m.MemSize.Load()-uint64(d-48+8)) >= 1<<48 {
		panic(oob{})
	}
	dJ = *(*int64)(unsafe.Add(a, uint64(d-48)))
	if guarded && uint64(dJ+cd<<3) >= m.MaxMem || !guarded && uint64(dJ+cd<<3)|(m.MemSize.Load()-uint64(dJ+cd<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	hR = *(*int64)(unsafe.Add(a, uint64(dJ+cd<<3)))
	hS = 0
	if hS < hR {
		goto cW
	}
	hT = hS
cX:
	dK = hT
J:
	m.G0 = O + 16
	qc = *(*int64)(unsafe.Add(a, uint64(d+152)))
	if dK == qc {
		goto cY
	}
cZ:
	mM = int32(*(*uint16)(unsafe.Add(a, uint64(y))))
	ge = mM | 1
c0:
	*(*uint16)(unsafe.Add(a, uint64(y))) = uint16(ge)
	ap = 13
	qf = m.G0
	R = qf - 16
	m.G0 = R
	mO = *(*int32)(unsafe.Add(a, _consts[1]))
	if mO <= 0 {
		goto c1
	}
	if guarded && uint64(base.I64_extend_i32_s(ap)+12029280) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(ap)+12029280)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(ap)+12029280+1)) >= 1<<48 {
		panic(oob{})
	}
	ci = int64(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_s(ap)+12029280))))
	if ci == 255 {
		goto c2
	}
	if guarded && uint64(d-48) >= m.MaxMem || !guarded && uint64(d-48)|(m.MemSize.Load()-uint64(d-48+8)) >= 1<<48 {
		panic(oob{})
	}
	dP = *(*int64)(unsafe.Add(a, uint64(d-48)))
	if guarded && uint64(dP+ci<<3) >= m.MaxMem || !guarded && uint64(dP+ci<<3)|(m.MemSize.Load()-uint64(dP+ci<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	ii = *(*int64)(unsafe.Add(a, uint64(dP+ci<<3)))
	ij = 0
	if ij < ii {
		goto c3
	}
	ik = ij
c4:
	dQ = ik
K:
	m.G0 = R + 16
	qg = *(*int64)(unsafe.Add(a, uint64(d+160)))
	if dQ == qg {
		goto c5
	}
c6:
	m3 = int32(*(*uint16)(unsafe.Add(a, uint64(y))))
	eV = m3 | 2
	goto S
c7:
	mN = int32(*(*uint16)(unsafe.Add(a, uint64(y))))
	ge = mN & -2
	goto c0
cU:
	if guarded && uint64(base.I64_extend_i32_u(an)<<3+1172224) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(an)<<3+1172224)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(an)<<3+1172224+8)) >= 1<<48 {
		panic(oob{})
	}
	hO = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(an)<<3+1172224)))
	hP = 0
	if hP < hO {
		goto c8
	}
	hQ = hP
c9:
	dK = hQ
	goto J
c8:
	hQ = hO
	goto c9
cV:
	my = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if my != 0 {
		dK = 0
		goto J
	}
	mz = 1
	*(*uint8)(unsafe.Add(a, _consts[15])) = uint8(mz)
	if guarded && uint64(O) >= m.MaxMem || !guarded && uint64(O)|(m.MemSize.Load()-uint64(O+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(O))) = 266688
	if !guarded && uint64(O)|(m.MemSize.Load()-uint64(O+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(O)+8)) = an
	m.StepsLeft = b - 1
	Fn427(m, 266646, 518, 266662, O)
	a = m.M
	b = m.StepsLeft
	dK = 0
	goto J
cW:
	hT = hR
	goto cX
cY:
	C = 0
	qd = m.G0
	P = qd - 16
	m.G0 = P
	mA = *(*int32)(unsafe.Add(a, _consts[1]))
	if mA <= C {
		goto da
	}
	if guarded && uint64(base.I64_extend_i32_s(C)+12029280) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(C)+12029280)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(C)+12029280+1)) >= 1<<48 {
		panic(oob{})
	}
	ce = int64(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_s(C)+12029280))))
	if ce == 255 {
		goto db
	}
	if guarded && uint64(d-48) >= m.MaxMem || !guarded && uint64(d-48)|(m.MemSize.Load()-uint64(d-48+8)) >= 1<<48 {
		panic(oob{})
	}
	dL = *(*int64)(unsafe.Add(a, uint64(d-48)))
	if guarded && uint64(dL+ce<<3) >= m.MaxMem || !guarded && uint64(dL+ce<<3)|(m.MemSize.Load()-uint64(dL+ce<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	hX = *(*int64)(unsafe.Add(a, uint64(dL+ce<<3)))
	hY = 0
	if hY < hX {
		goto dc
	}
	hZ = hY
dd:
	bf = hZ
L:
	m.G0 = P + 16
	ao = 1
	qe = m.G0
	Q = qe - 16
	m.G0 = Q
	mD = *(*int32)(unsafe.Add(a, _consts[1]))
	if mD <= 0 {
		goto de
	}
	if guarded && uint64(base.I64_extend_i32_s(ao)+12029280) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(ao)+12029280)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(ao)+12029280+1)) >= 1<<48 {
		panic(oob{})
	}
	cf = int64(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_s(ao)+12029280))))
	if cf == 255 {
		goto df
	}
	if guarded && uint64(d-48) >= m.MaxMem || !guarded && uint64(d-48)|(m.MemSize.Load()-uint64(d-48+8)) >= 1<<48 {
		panic(oob{})
	}
	dM = *(*int64)(unsafe.Add(a, uint64(d-48)))
	if guarded && uint64(dM+cf<<3) >= m.MaxMem || !guarded && uint64(dM+cf<<3)|(m.MemSize.Load()-uint64(dM+cf<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	h3 = *(*int64)(unsafe.Add(a, uint64(dM+cf<<3)))
	h4 = 0
	if h4 < h3 {
		goto dg
	}
	h5 = h4
dh:
	cg = h5
M:
	m.G0 = Q + 16
	h6 = int64(uint64(bf+cg) >> 18)
	if h6 != 0 {
		goto di
	}
	id = bf
dj:
	if uint64(cg) <= uint64(id) {
		goto c7
	}
	goto cZ
da:
	if guarded && uint64(base.I64_extend_i32_u(C)<<3+1172224) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(C)<<3+1172224)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(C)<<3+1172224+8)) >= 1<<48 {
		panic(oob{})
	}
	hU = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(C)<<3+1172224)))
	hV = 0
	if hV < hU {
		goto dk
	}
	hW = hV
dl:
	bf = hW
	goto L
dk:
	hW = hU
	goto dl
db:
	mB = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if mB != 0 {
		bf = 0
		goto L
	}
	mC = 1
	*(*uint8)(unsafe.Add(a, _consts[15])) = uint8(mC)
	if guarded && uint64(P) >= m.MaxMem || !guarded && uint64(P)|(m.MemSize.Load()-uint64(P+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(P))) = 266688
	if !guarded && uint64(P)|(m.MemSize.Load()-uint64(P+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(P)+8)) = C
	m.StepsLeft = b - 1
	Fn427(m, 266646, 518, 266662, P)
	a = m.M
	b = m.StepsLeft
	bf = 0
	goto L
dc:
	hZ = hX
	goto dd
de:
	if guarded && uint64(base.I64_extend_i32_u(ao)<<3+1172224) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(ao)<<3+1172224)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(ao)<<3+1172224+8)) >= 1<<48 {
		panic(oob{})
	}
	h0 = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(ao)<<3+1172224)))
	h1 = 0
	if h1 < h0 {
		goto dm
	}
	h2 = h1
dn:
	cg = h2
	goto M
dm:
	h2 = h0
	goto dn
df:
	mE = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if mE != 0 {
		cg = 0
		goto M
	}
	mF = 1
	*(*uint8)(unsafe.Add(a, _consts[15])) = uint8(mF)
	if guarded && uint64(Q) >= m.MaxMem || !guarded && uint64(Q)|(m.MemSize.Load()-uint64(Q+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(Q))) = 266688
	if !guarded && uint64(Q)|(m.MemSize.Load()-uint64(Q+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(Q)+8)) = ao
	m.StepsLeft = b - 1
	Fn427(m, 266646, 518, 266662, Q)
	a = m.M
	b = m.StepsLeft
	cg = 0
	goto M
dg:
	h5 = h3
	goto dh
di:
	aO = h6 * 10
	if uint64(aO) < 2 {
		goto do
	}
	mG = base.B2i32(4294967295 < uint64(aO))
	if 4294967295 < uint64(aO) {
		goto dp
	}
	eN = 31
dq:
	if 4294967295 < uint64(aO) {
		goto dr
	}
	bg = aO << 32
ds:
	mH = base.B2i32(uint64(bg) < 281474976710656)
	if uint64(bg) < 281474976710656 {
		goto dt
	}
	eO = eN
du:
	if uint64(bg) < 281474976710656 {
		goto dv
	}
	bh = bg
dw:
	mI = base.B2i32(uint64(bh) < 72057594037927936)
	if uint64(bh) < 72057594037927936 {
		goto dx
	}
	eP = eO
dy:
	if uint64(bh) < 72057594037927936 {
		goto dz
	}
	bi = bh
dA:
	mJ = base.B2i32(uint64(bi) < 1152921504606846976)
	if uint64(bi) < 1152921504606846976 {
		goto dB
	}
	eQ = eP
dC:
	if uint64(bi) < 1152921504606846976 {
		goto dD
	}
	bj = bi
dE:
	mK = base.B2i32(uint64(bj) < 4611686018427387904)
	if uint64(bj) < 4611686018427387904 {
		goto dF
	}
	gd = eQ
dG:
	if uint64(bj) < 4611686018427387904 {
		goto dH
	}
	h7 = bj
dI:
	ch = aO
	dN = int64(1) << (uint(base.I64_extend_i32_u((gd-base.B2i32(0 <= h7))&62)) % 64)
	fn = 0
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = dN + fn
	mL = base.B2i32(uint64(ch) < uint64(dO))
	if uint64(ch) < uint64(dO) {
		goto dK
	}
	h8 = dN
dL:
	h9 = int64(uint64(fn)>>1) + h8
	if uint64(ch) < uint64(dO) {
		goto dM
	}
	ia = dO
dN:
	ib = int64(uint64(dN) >> 2)
	if ib != 0 {
		ch = ch - ia
		dN = ib
		fn = h9
		goto dJ
	}
	ic = h9
dO:
	id = ic * bf
	goto dj
do:
	ic = aO
	goto dO
dp:
	eN = 63
	goto dq
dr:
	bg = aO
	goto ds
dt:
	eO = eN - 16
	goto du
dv:
	bh = bg << 16
	goto dw
dx:
	eP = eO - 8
	goto dy
dz:
	bi = bh << 8
	goto dA
dB:
	eQ = eP - 4
	goto dC
dD:
	bj = bi << 4
	goto dE
dF:
	gd = eQ + 62
	goto dG
dH:
	h7 = bj << 2
	goto dI
dK:
	h8 = 0
	goto dL
dM:
	ia = 0
	goto dN
dP:
	m4 = int32(*(*uint16)(unsafe.Add(a, uint64(y))))
	eV = m4 & -3
	goto S
c1:
	if guarded && uint64(base.I64_extend_i32_u(ap)<<3+1172224) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(ap)<<3+1172224)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(ap)<<3+1172224+8)) >= 1<<48 {
		panic(oob{})
	}
	ie = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(ap)<<3+1172224)))
	ig = 0
	if ig < ie {
		goto dQ
	}
	ih = ig
dR:
	dQ = ih
	goto K
dQ:
	ih = ie
	goto dR
c2:
	mP = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if mP != 0 {
		dQ = 0
		goto K
	}
	mQ = 1
	*(*uint8)(unsafe.Add(a, _consts[15])) = uint8(mQ)
	if guarded && uint64(R) >= m.MaxMem || !guarded && uint64(R)|(m.MemSize.Load()-uint64(R+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(R))) = 266688
	if !guarded && uint64(R)|(m.MemSize.Load()-uint64(R+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(R)+8)) = ap
	m.StepsLeft = b - 1
	Fn427(m, 266646, 518, 266662, R)
	a = m.M
	b = m.StepsLeft
	dQ = 0
	goto K
c3:
	ik = ii
	goto c4
c5:
	aq = 2
	qh = m.G0
	S = qh - 16
	m.G0 = S
	mR = *(*int32)(unsafe.Add(a, _consts[1]))
	if mR <= 0 {
		goto dS
	}
	if guarded && uint64(base.I64_extend_i32_s(aq)+12029280) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(aq)+12029280)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(aq)+12029280+1)) >= 1<<48 {
		panic(oob{})
	}
	cj = int64(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_s(aq)+12029280))))
	if cj == 255 {
		goto dT
	}
	if guarded && uint64(d-48) >= m.MaxMem || !guarded && uint64(d-48)|(m.MemSize.Load()-uint64(d-48+8)) >= 1<<48 {
		panic(oob{})
	}
	dR = *(*int64)(unsafe.Add(a, uint64(d-48)))
	if guarded && uint64(dR+cj<<3) >= m.MaxMem || !guarded && uint64(dR+cj<<3)|(m.MemSize.Load()-uint64(dR+cj<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	io = *(*int64)(unsafe.Add(a, uint64(dR+cj<<3)))
	ip = 0
	if ip < io {
		goto dU
	}
	iq = ip
dV:
	bk = iq
N:
	m.G0 = S + 16
	ar = 3
	qi = m.G0
	T = qi - 16
	m.G0 = T
	mU = *(*int32)(unsafe.Add(a, _consts[1]))
	if mU <= 0 {
		goto dW
	}
	if guarded && uint64(base.I64_extend_i32_s(ar)+12029280) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(ar)+12029280)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(ar)+12029280+1)) >= 1<<48 {
		panic(oob{})
	}
	ck = int64(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_s(ar)+12029280))))
	if ck == 255 {
		goto dX
	}
	if guarded && uint64(d-48) >= m.MaxMem || !guarded && uint64(d-48)|(m.MemSize.Load()-uint64(d-48+8)) >= 1<<48 {
		panic(oob{})
	}
	dS = *(*int64)(unsafe.Add(a, uint64(d-48)))
	if guarded && uint64(dS+ck<<3) >= m.MaxMem || !guarded && uint64(dS+ck<<3)|(m.MemSize.Load()-uint64(dS+ck<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	iu = *(*int64)(unsafe.Add(a, uint64(dS+ck<<3)))
	iv = 0
	if iv < iu {
		goto dY
	}
	iw = iv
dZ:
	cl = iw
O:
	m.G0 = T + 16
	ix = int64(uint64(bk+cl) >> 18)
	if ix != 0 {
		goto d0
	}
	iE = bk
d1:
	if uint64(cl) <= uint64(iE) {
		goto dP
	}
	goto c6
dS:
	if guarded && uint64(base.I64_extend_i32_u(aq)<<3+1172224) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(aq)<<3+1172224)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(aq)<<3+1172224+8)) >= 1<<48 {
		panic(oob{})
	}
	il = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(aq)<<3+1172224)))
	im = 0
	if im < il {
		goto d2
	}
	in = im
d3:
	bk = in
	goto N
d2:
	in = il
	goto d3
dT:
	mS = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if mS != 0 {
		bk = 0
		goto N
	}
	mT = 1
	*(*uint8)(unsafe.Add(a, _consts[15])) = uint8(mT)
	if guarded && uint64(S) >= m.MaxMem || !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(S))) = 266688
	if !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(S)+8)) = aq
	m.StepsLeft = b - 1
	Fn427(m, 266646, 518, 266662, S)
	a = m.M
	b = m.StepsLeft
	bk = 0
	goto N
dU:
	iq = io
	goto dV
dW:
	if guarded && uint64(base.I64_extend_i32_u(ar)<<3+1172224) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(ar)<<3+1172224)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(ar)<<3+1172224+8)) >= 1<<48 {
		panic(oob{})
	}
	ir = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(ar)<<3+1172224)))
	is = 0
	if is < ir {
		goto d4
	}
	it = is
d5:
	cl = it
	goto O
d4:
	it = ir
	goto d5
dX:
	mV = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if mV != 0 {
		cl = 0
		goto O
	}
	mW = 1
	*(*uint8)(unsafe.Add(a, _consts[15])) = uint8(mW)
	if guarded && uint64(T) >= m.MaxMem || !guarded && uint64(T)|(m.MemSize.Load()-uint64(T+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(T))) = 266688
	if !guarded && uint64(T)|(m.MemSize.Load()-uint64(T+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(T)+8)) = ar
	m.StepsLeft = b - 1
	Fn427(m, 266646, 518, 266662, T)
	a = m.M
	b = m.StepsLeft
	cl = 0
	goto O
dY:
	iw = iu
	goto dZ
d0:
	aP = ix * 10
	if uint64(aP) < 2 {
		goto d6
	}
	mX = base.B2i32(4294967295 < uint64(aP))
	if 4294967295 < uint64(aP) {
		goto d7
	}
	eR = 31
d8:
	if 4294967295 < uint64(aP) {
		goto d9
	}
	bl = aP << 32
ea:
	mY = base.B2i32(uint64(bl) < 281474976710656)
	if uint64(bl) < 281474976710656 {
		goto eb
	}
	eS = eR
ec:
	if uint64(bl) < 281474976710656 {
		goto ed
	}
	bm = bl
ee:
	mZ = base.B2i32(uint64(bm) < 72057594037927936)
	if uint64(bm) < 72057594037927936 {
		goto ef
	}
	eT = eS
eg:
	if uint64(bm) < 72057594037927936 {
		goto eh
	}
	bn = bm
ei:
	m0 = base.B2i32(uint64(bn) < 1152921504606846976)
	if uint64(bn) < 1152921504606846976 {
		goto ej
	}
	eU = eT
ek:
	if uint64(bn) < 1152921504606846976 {
		goto el
	}
	bo = bn
em:
	m1 = base.B2i32(uint64(bo) < 4611686018427387904)
	if uint64(bo) < 4611686018427387904 {
		goto en
	}
	gf = eU
eo:
	if uint64(bo) < 4611686018427387904 {
		goto ep
	}
	iy = bo
eq:
	cm = aP
	dT = int64(1) << (uint(base.I64_extend_i32_u((gf-base.B2i32(0 <= iy))&62)) % 64)
	fo = 0
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = dT + fo
	m2 = base.B2i32(uint64(cm) < uint64(dU))
	if uint64(cm) < uint64(dU) {
		goto es
	}
	iz = dT
et:
	iA = int64(uint64(fo)>>1) + iz
	if uint64(cm) < uint64(dU) {
		goto eu
	}
	iB = dU
ev:
	iC = int64(uint64(dT) >> 2)
	if iC != 0 {
		cm = cm - iB
		dT = iC
		fo = iA
		goto er
	}
	iD = iA
ew:
	iE = iD * bk
	goto d1
d6:
	iD = aP
	goto ew
d7:
	eR = 63
	goto d8
d9:
	bl = aP
	goto ea
eb:
	eS = eR - 16
	goto ec
ed:
	bm = bl << 16
	goto ee
ef:
	eT = eS - 8
	goto eg
eh:
	bn = bm << 8
	goto ei
ej:
	eU = eT - 4
	goto ek
el:
	bo = bn << 4
	goto em
en:
	gf = eU + 62
	goto eo
ep:
	iy = bo << 2
	goto eq
es:
	iz = 0
	goto et
eu:
	iB = 0
	goto ev
bl:
	if guarded && uint64(base.I64_extend_i32_u(as)<<3+1172224) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(as)<<3+1172224)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(as)<<3+1172224+8)) >= 1<<48 {
		panic(oob{})
	}
	iF = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(as)<<3+1172224)))
	iG = 0
	if iG < iF {
		goto ex
	}
	iH = iG
ey:
	dW = iH
	goto x
ex:
	iH = iF
	goto ey
bm:
	m6 = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if m6 != 0 {
		dW = 0
		goto x
	}
	m7 = 1
	*(*uint8)(unsafe.Add(a, _consts[15])) = uint8(m7)
	if guarded && uint64(U) >= m.MaxMem || !guarded && uint64(U)|(m.MemSize.Load()-uint64(U+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(U))) = 266688
	if !guarded && uint64(U)|(m.MemSize.Load()-uint64(U+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(U)+8)) = as
	m.StepsLeft = b - 1
	Fn427(m, 266646, 518, 266662, U)
	a = m.M
	b = m.StepsLeft
	dW = 0
	goto x
bn:
	iK = iI
	goto bo
bp:
	gg = 0
	goto bq
br:
	gh = gg
	goto bs
bt:
	iM = 0
	iN = *(*int64)(unsafe.Add(a, _consts[16]))
	iO = *(*int64)(unsafe.Add(a, _consts[17]))
	iP = *(*int64)(unsafe.Add(a, _consts[13]))
	if guarded && uint64(l0+128) >= m.MaxMem || !guarded && uint64(l0+128)|(m.MemSize.Load()-uint64(l0+128+8)) >= 1<<48 {
		panic(oob{})
	}
	ql = *(*int64)(unsafe.Add(a, uint64(l0+128)))
	if ql != iM {
		goto ez
	}
	fp = iM
eA:
	iQ = *(*int64)(unsafe.Add(a, _consts[18]))
	gi = 0
	if !guarded && uint64(l0+1536)|(m.MemSize.Load()-uint64(l0+1536+8)) >= 1<<48 {
		panic(oob{})
	}
	qo = *(*int64)(unsafe.Add(a, uint64(l0+1536)))
	if qo != 0 {
		goto eB
	}
	iR = fp
eC:
	iS = 0
	if iS < iO {
		goto eD
	}
	iT = iS
eE:
	iU = 0
	if iU < iN {
		goto eF
	}
	iV = iU
eG:
	iW = 0
	if iW < iP {
		goto eH
	}
	iX = iW
eI:
	if uint64(iR) < uint64(iT+iV+iX) {
		eW = gi
		goto af
	}
	if df&1 != 0 {
		eW = gi
		goto af
	}
	iY = 0
	if iY < iQ {
		goto eJ
	}
	iZ = iY
eK:
	eW = base.B2i32(int64(uint64(iZ)>>(uint(iL)%64)) != 0)
af:
	m9 = int32(*(*uint8)(unsafe.Add(a, uint64(he))))
	na = m9&254 | eW
	*(*uint8)(unsafe.Add(a, uint64(he))) = uint8(na)
	goto bu
ez:
	if guarded && uint64(l0+32) >= m.MaxMem || !guarded && uint64(l0+32)|(m.MemSize.Load()-uint64(l0+32+8)) >= 1<<48 {
		panic(oob{})
	}
	qm = *(*int64)(unsafe.Add(a, uint64(l0+32)))
	if guarded && uint64(l0+16) >= m.MaxMem || !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	qn = *(*int64)(unsafe.Add(a, uint64(l0+16)))
	fp = qm + qn
	goto eA
eB:
	qp = *(*int64)(unsafe.Add(a, uint64(l0+1440)))
	qq = *(*int64)(unsafe.Add(a, uint64(l0+1424)))
	iR = qp + (qq + fp)
	goto eC
eD:
	iT = iO
	goto eE
eF:
	iV = iN
	goto eG
eH:
	iX = iP
	goto eI
eJ:
	iZ = iQ
	goto eK
bv:
	fr = fq
	goto bw
by:
	if guarded && uint64(x) >= m.MaxMem || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+4)) >= 1<<48 {
		panic(oob{})
	}
	dY = int64(*(*int32)(unsafe.Add(a, uint64(x))))
	qs = *(*int64)(unsafe.Add(a, _consts[3]))
	if f == 0 {
		goto eL
	}
	cp = f
eM:
	if guarded && uint64(dY<<3+cp+1160) >= m.MaxMem || !guarded && uint64(dY<<3+cp+1160)|(m.MemSize.Load()-uint64(dY<<3+cp+1160+8)) >= 1<<48 {
		panic(oob{})
	}
	qt = *(*int64)(unsafe.Add(a, uint64(dY<<3+cp+1160)))
	e = qt - -64
	goto bz
eL:
	cp = qs
	goto eM
bA:
	*(*int64)(unsafe.Add(a, uint64(cq))) = l0
	goto bB
y:
	m.StepsLeft = b - 1
	Fn1797(m)
	a = m.M
	b = m.StepsLeft
	goto bD
bE:
	ng = *(*int32)(unsafe.Add(a, _consts[19]))
	gk = int32(uint32(ng&262144) >> 18)
	qx = *(*int64)(unsafe.Add(a, _consts[3]))
	if aQ == 0 {
		goto eN
	}
	i0 = aQ
eO:
	i1 = 256
	i2 = i0 + i1
	t = f + i1
	if i2 == t {
		goto P
	}
	if guarded && uint64(f+424) >= m.MaxMem || !guarded && uint64(f+424)|(m.MemSize.Load()-uint64(f+424+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, uint64(f+424)))
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+8)) >= 1<<48 {
		panic(oob{})
	}
	aw = *(*int64)(unsafe.Add(a, uint64(t)))
	if aw == 0 {
		goto P
	}
	if n == i2 {
		goto eP
	}
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+8)) >= 1<<48 {
		panic(oob{})
	}
	dZ = *(*int64)(unsafe.Add(a, uint64(n)))
	fs = *(*int64)(unsafe.Add(a, uint64(f+392)))
	if uint64(aw) < uint64(fs) {
		goto eQ
	}
	aR = fs
eR:
	if guarded && uint64(n - -64) >= m.MaxMem || !guarded && uint64(n - -64)|(m.MemSize.Load()-uint64(n - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	d0 = *(*int64)(unsafe.Add(a, uint64(n - -64)))
	if !guarded && uint64(n+80)|(m.MemSize.Load()-uint64(n+80+8)) >= 1<<48 {
		panic(oob{})
	}
	bp = *(*int64)(unsafe.Add(a, uint64(n+80)))
	if uint64(d0) < uint64(bp) {
		goto eS
	}
	if gk == 0 {
		bq = aR
		goto e
	}
	if uint64(aw) <= uint64(fs) {
		bq = aR
		goto e
	}
	if uint64(d0) <= uint64(bp) {
		bq = aR
		goto e
	}
	if uint64(dZ) <= uint64(bp) {
		bq = aR
		goto e
	}
	i3 = aw - aR
	ft = dZ - bp
	if uint64(i3) < uint64(ft) {
		goto eT
	}
	i4 = ft
eU:
	m.StepsLeft = b - 1
	qB = Fn8801(m, d0-bp, i4, ft)
	a = m.M
	b = m.StepsLeft
	bq = qB + aR
e:
	if guarded && uint64(t - -64) >= m.MaxMem || !guarded && uint64(t - -64)|(m.MemSize.Load()-uint64(t - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(t - -64))) = bq
	fu = *(*int64)(unsafe.Add(a, uint64(f+400)))
	if uint64(aw) < uint64(fu) {
		goto eV
	}
	aS = fu
eW:
	if !guarded && uint64(n+88)|(m.MemSize.Load()-uint64(n+88+8)) >= 1<<48 {
		panic(oob{})
	}
	d1 = *(*int64)(unsafe.Add(a, uint64(n+88)))
	if !guarded && uint64(n+104)|(m.MemSize.Load()-uint64(n+104+8)) >= 1<<48 {
		panic(oob{})
	}
	br = *(*int64)(unsafe.Add(a, uint64(n+104)))
	if uint64(d1) < uint64(br) {
		goto eX
	}
	if gk == 0 {
		bs = aS
		goto f
	}
	if uint64(aw) <= uint64(fu) {
		bs = aS
		goto f
	}
	if uint64(d1) <= uint64(br) {
		bs = aS
		goto f
	}
	if uint64(dZ) <= uint64(br) {
		bs = aS
		goto f
	}
	i5 = aw - aS
	fv = dZ - br
	if uint64(i5) < uint64(fv) {
		goto eY
	}
	i6 = fv
eZ:
	m.StepsLeft = b - 1
	qD = Fn8801(m, d1-br, i6, fv)
	a = m.M
	b = m.StepsLeft
	bs = qD + aS
f:
	*(*int64)(unsafe.Add(a, uint64(f+344))) = bs
P:
	goto bF
eN:
	i0 = qx
	goto eO
eP:
	qy = *(*int64)(unsafe.Add(a, uint64(f+392)))
	if guarded && uint64(t - -64) >= m.MaxMem || !guarded && uint64(t - -64)|(m.MemSize.Load()-uint64(t - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(t - -64))) = qy
	qz = *(*int64)(unsafe.Add(a, uint64(f+400)))
	*(*int64)(unsafe.Add(a, uint64(f+344))) = qz
	goto P
eQ:
	aR = aw
	goto eR
eS:
	m.StepsLeft = b - 1
	qA = Fn8801(m, aR, d0, bp)
	a = m.M
	b = m.StepsLeft
	bq = qA
	goto e
eT:
	i4 = i3
	goto eU
eV:
	aS = aw
	goto eW
eX:
	m.StepsLeft = b - 1
	qC = Fn8801(m, aS, d1, br)
	a = m.M
	b = m.StepsLeft
	bs = qC
	goto f
eY:
	i6 = i5
	goto eZ
i:
	m.StepsLeft = b - 1
	lm = Fn3731(m, aQ, f, fr)
	a = m.M
	b = m.StepsLeft
	if lm != 0 {
		f = lm
		goto bx
	}
	goto cq
bG:
	nj = gl | 2048
	*(*uint16)(unsafe.Add(a, uint64(y))) = uint16(nj)
	goto i
bI:
	if guarded && uint64(e+-64) >= m.MaxMem || !guarded && uint64(e+-64)|(m.MemSize.Load()-uint64(e+-64+8)) >= 1<<48 {
		panic(oob{})
	}
	qR = *(*int64)(unsafe.Add(a, uint64(e+-64)))
	k = qR
	goto bJ
l:
	if k == 0 {
		goto e0
	}
	fB = *(*int64)(unsafe.Add(a, _consts[11]))
	nt = *(*int32)(unsafe.Add(a, _consts[1]))
	if nt <= 0 {
		fE = fB
		goto ag
	}
	jn = *(*int64)(unsafe.Add(a, _consts[3]))
	if k == jn {
		fE = fB
		goto ag
	}
	v = k
	fC = fB
e1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(v+608) >= m.MaxMem || !guarded && uint64(v+608)|(m.MemSize.Load()-uint64(v+608+8)) >= 1<<48 {
		panic(oob{})
	}
	qX = *(*int64)(unsafe.Add(a, uint64(v+608)))
	if guarded && uint64(v+448) >= m.MaxMem || !guarded && uint64(v+448)|(m.MemSize.Load()-uint64(v+448+8)) >= 1<<48 {
		panic(oob{})
	}
	qY = *(*int64)(unsafe.Add(a, uint64(v+448)))
	jo = qX - qY
	if fC < jo {
		goto e2
	}
	fD = jo
e3:
	if guarded && uint64(v+184) >= m.MaxMem || !guarded && uint64(v+184)|(m.MemSize.Load()-uint64(v+184+8)) >= 1<<48 {
		panic(oob{})
	}
	jp = *(*int64)(unsafe.Add(a, uint64(v+184)))
	if jp != jn {
		v = jp
		fC = fD
		goto e1
	}
	fE = fD
ag:
	if 0 < fE {
		goto ah
	}
e4:
	cs = 0
	*(*int64)(unsafe.Add(a, uint64(c)+144)) = cs
	*(*int64)(unsafe.Add(a, uint64(c)+136)) = cs
	*(*int64)(unsafe.Add(a, uint64(c)+128)) = cs
	*(*int64)(unsafe.Add(a, uint64(c)+120)) = cs
	*(*int64)(unsafe.Add(a, uint64(c)+112)) = cs
	qZ = *(*int64)(unsafe.Add(a, uint64(l1+16)))
	jO = qZ
	goto b3
bL:
	nr = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if nr != 0 {
		goto l
	}
	ns = 1
	*(*uint8)(unsafe.Add(a, _consts[20])) = uint8(ns)
	jm = 0
	m.StepsLeft = b - 1
	Fn427(m, 222380, 2569, jm, jm)
	a = m.M
	b = m.StepsLeft
	goto l
bK:
	cr = *(*int64)(unsafe.Add(a, uint64(l1+40)))
	if cr == 0 {
		goto e5
	}
	if guarded && uint64(cr) >= m.MaxMem || !guarded && uint64(cr)|(m.MemSize.Load()-uint64(cr+4)) >= 1<<48 {
		panic(oob{})
	}
	gq = *(*int32)(unsafe.Add(a, uint64(cr)))
	if gq == 201 {
		goto l
	}
	bd = gq
	goto T
e5:
	gp = *(*int32)(unsafe.Add(a, _consts[10]))
	if gp == 201 {
		goto l
	}
	bd = gp
	goto T
bM:
	qS = *(*int64)(unsafe.Add(a, _consts[11]))
	if 0 < qS {
		goto bQ
	}
	W = g
	ax = g
	ay = g
	aM = bO
	aN = dg
	goto c
bO:
	fz = fy
	goto bP
bR:
	qV = *(*int64)(unsafe.Add(a, uint64(l1+16)))
	if qV != 0 {
		W = g
		ax = g
		ay = g
		aM = bO
		aN = dg
		goto c
	}
	goto bS
V:
	gt = 1
	np = int32(*(*uint8)(unsafe.Add(a, uint64(l1+50))))
	if np&gt != 0 {
		goto e6
	}
	nq = int32(*(*int16)(unsafe.Add(a, uint64(l1+48))))
	if nq < 0 {
		W = g
		ax = g
		ay = g
		aM = bO
		aN = gt
		goto c
	}
	ja = *(*int64)(unsafe.Add(a, uint64(l1+32)))
	jb = *(*int64)(unsafe.Add(a, uint64(l1+24)))
	jc = ja + jb
	jd = 1
	je = ja + jc + jd
	jf = jc + jb
	jg = je + jf
	jh = base.I64_div_u_s(jg*base.I64_extend_i32_s(200-bd), je)
	ji = base.I64_div_u_s(jg*base.I64_extend_i32_s(bd), jf+jd)
	jj = jh + ji
	jk = jh
	jl = ji
	gu = 1
e7:
	W = jj
	ax = jk
	ay = jl
	aM = gu
	aN = 0
	goto c
e6:
	jj = g
	jk = g
	jl = g
	gu = 2
	goto e7
ah:
	W = g
	ax = g
	ay = g
	aM = 2
	aN = gm
	goto c
e0:
	qW = *(*int64)(unsafe.Add(a, _consts[11]))
	if qW <= 0 {
		goto e4
	}
	goto ah
e2:
	fD = fC
	goto e3
bU:
	jt = *(*int64)(unsafe.Add(a, uint64(e+176)))
	if guarded {
		if uint64(jt)+128 >= m.MaxMem {
			panic(oob{})
		}
	}
	aA = jt
	bu = fF
	d2 = js
	ju = base.I64_extend_i32_u(gv+1) & 255
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(aA+128)|(m.MemSize.Load()-uint64(aA+128+8)) >= 1<<48 {
		panic(oob{})
	}
	q1 = *(*int64)(unsafe.Add(a, uint64(aA+128)))
	if q1 == 0 {
		d3 = d2
		goto ai
	}
	nu = *(*int32)(unsafe.Add(a, _consts[1]))
	if 0 < nu {
		goto e9
	}
	if guarded && uint64(aA+bt) >= m.MaxMem || !guarded && uint64(aA+bt)|(m.MemSize.Load()-uint64(aA+bt+8)) >= 1<<48 {
		panic(oob{})
	}
	jv = *(*int64)(unsafe.Add(a, uint64(aA+bt)))
	jw = 0
	if jw < jv {
		goto fa
	}
	jx = jw
fb:
	d3 = jx + d2
ai:
	jy = ju - 1
	if jy != 0 {
		aA = aA + 1408
		bu = bu + 40
		d2 = d3
		ju = jy
		goto e8
	}
	bv = d3
	goto bV
e9:
	if guarded && uint64(bu) >= m.MaxMem || !guarded && uint64(bu)|(m.MemSize.Load()-uint64(bu+8)) >= 1<<48 {
		panic(oob{})
	}
	q2 = *(*int64)(unsafe.Add(a, uint64(bu)))
	d3 = q2 + d2
	goto ai
fa:
	jx = jv
	goto fb
bW:
	jA = 0
	bw = jz
	d4 = jA
	ct = jA
	goto W
bX:
	gw = int32(*(*uint16)(unsafe.Add(a, uint64(jr))))
	if gw&1024 != 0 {
		cu = bw
		goto aj
	}
	if uint64(ct) <= uint64(bw) {
		cu = bw
		goto aj
	}
	nw = gw | 2048
	*(*uint16)(unsafe.Add(a, uint64(jr))) = uint16(nw)
	cu = ct
aj:
	if uint64(cu) < uint64(d4) {
		goto fc
	}
	jC = cu
fd:
	q5 = base.I64_div_u_s(cu*bv, jC+1)
	jD = bv - q5
	if uint64(jD) <= 32 {
		goto fe
	}
	jE = jD
ff:
	jF = jE
	goto bY
fc:
	jC = d4
	goto fd
fe:
	jE = 32
	goto ff
Y:
	bx = 0
	goto X
bZ:
	jI = jH
	goto b0
b2:
	if aN == base.B2i32(1 < uint64(az)) {
		goto fg
	}
	jL = 0
fh:
	d5 = jL
	goto A
b1:
	nz = *(*int32)(unsafe.Add(a, _consts[1]))
	if 0 < nz {
		goto fi
	}
fj:
	if 1 < uint64(az) {
		goto fk
	}
	jJ = ay
fl:
	q6 = base.I64_div_u_s(bx*jJ, W)
	d5 = q6
	goto A
fm:
	if 1 < uint64(az) {
		goto fn
	}
	jK = ay
fo:
	q7 = base.I64_div_u_s(W-1+bx*jK, W)
	d5 = q7
	goto A
fi:
	if guarded && uint64(aU) >= m.MaxMem || !guarded && uint64(aU)|(m.MemSize.Load()-uint64(aU+1)) >= 1<<48 {
		panic(oob{})
	}
	nA = int32(*(*uint8)(unsafe.Add(a, uint64(aU))))
	if nA&2 == 0 {
		goto fm
	}
	goto fj
fk:
	jJ = ax
	goto fl
fn:
	jK = ax
	goto fo
fg:
	jL = bx
	goto fh
b4:
	cw = 0
	*(*int64)(unsafe.Add(a, uint64(c))) = cw
	nD = 0
	*(*uint16)(unsafe.Add(a, uint64(c+44))) = uint16(nD)
	*(*int32)(unsafe.Add(a, uint64(c+40))) = 1
	*(*int64)(unsafe.Add(a, uint64(c+24))) = cw
	*(*int64)(unsafe.Add(a, uint64(c+16))) = cw
	*(*int64)(unsafe.Add(a, uint64(c+8))) = cw
	*(*int64)(unsafe.Add(a, uint64(c+32))) = cw
	fH = c + 48
	*(*int64)(unsafe.Add(a, uint64(fH))) = fH
	*(*int64)(unsafe.Add(a, uint64(c+56))) = fH
	*(*int64)(unsafe.Add(a, uint64(cv))) = c
	goto b5
b6:
	jV = 32
	if uint64(jV) <= uint64(d7) {
		goto fp
	}
	d8 = d7
fq:
	*(*int64)(unsafe.Add(a, uint64(cx))) = d7 - d8
	eY = base.I32_wrap_i64(q)
	if eY&1 != 0 {
		goto fr
	}
	jW = c + 216
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+232)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+224)) = jW
	*(*int64)(unsafe.Add(a, uint64(c)+216)) = jW
	bz = 0
	*(*int64)(unsafe.Add(a, uint64(c)+208)) = bz
	*(*int32)(unsafe.Add(a, uint64(c)+200)) = 0
	*(*int64)(unsafe.Add(a, uint64(c)+192)) = bz
	*(*int64)(unsafe.Add(a, uint64(c)+184)) = bz
	*(*int64)(unsafe.Add(a, uint64(c)+176)) = bz
	*(*int64)(unsafe.Add(a, uint64(c)+168)) = bz
	*(*int64)(unsafe.Add(a, uint64(c)+160)) = bz
	j = *(*int64)(unsafe.Add(a, uint64(e+176)))
	w = m.G1
	aV = w + 46
	if guarded && uint64(aV) >= m.MaxMem || !guarded && uint64(aV)|(m.MemSize.Load()-uint64(aV+1)) >= 1<<48 {
		panic(oob{})
	}
	nF = int32(*(*uint8)(unsafe.Add(a, uint64(aV))))
	if nF&2 != 0 {
		goto g
	}
	ri = *(*int64)(unsafe.Add(a, uint64(fI)))
	if ri != 0 {
		goto g
	}
	nG = base.B2i32(uint64(q) < 2)
	if uint64(q) < 2 {
		goto fs
	}
	bA = 1172240
ft:
	if guarded && uint64(bA) >= m.MaxMem || !guarded && uint64(bA)|(m.MemSize.Load()-uint64(bA+8)) >= 1<<48 {
		panic(oob{})
	}
	jX = *(*int64)(unsafe.Add(a, uint64(bA)))
	if uint64(q) < 2 {
		goto fu
	}
	bB = 1172288
fv:
	if guarded && uint64(bB) >= m.MaxMem || !guarded && uint64(bB)|(m.MemSize.Load()-uint64(bB+8)) >= 1<<48 {
		panic(oob{})
	}
	rj = *(*int64)(unsafe.Add(a, uint64(bB)))
	jY = 0
	if jY < jX {
		goto fw
	}
	fK = jY
fx:
	jZ = l1 + 56
	nH = *(*int32)(unsafe.Add(a, uint64(jZ)))
	gz = 192
	if nH&gz == gz {
		goto fy
	}
	j0 = fK
fz:
	if j0 < rj {
		goto fA
	}
fB:
	cy = j + 2992
	if guarded && uint64(cy) >= m.MaxMem || !guarded && uint64(cy)|(m.MemSize.Load()-uint64(cy+8)) >= 1<<48 {
		panic(oob{})
	}
	rn = *(*int64)(unsafe.Add(a, uint64(cy)))
	if rn == cy {
		goto g
	}
	m.StepsLeft = b - 1
	nL = Fn1394(m, j+2984, 3, 1, 0)
	a = m.M
	b = m.StepsLeft
g:
	d9 = m.G1
	if guarded && uint64(d9+12) >= m.MaxMem || !guarded && uint64(d9+12)|(m.MemSize.Load()-uint64(d9+12+4)) >= 1<<48 {
		panic(oob{})
	}
	nM = *(*int32)(unsafe.Add(a, uint64(d9+12)))
	m.StepsLeft = b - 1
	Fn2834(m, nM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3240(m)
	a = m.M
	b = m.StepsLeft
	gB = 0
	m.G2 = gB
	nN = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if nN == gB {
		goto fC
	}
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+4)) >= 1<<48 {
		panic(oob{})
	}
	bP = *(*int32)(unsafe.Add(a, uint64(p)))
	if int32(uint32(bP)>>16) == bP&65535 {
		goto fD
	}
fE:
	m.StepsLeft = b - 1
	Fn228(m, p)
	a = m.M
	b = m.StepsLeft
Q:
	nP = base.B2i32(uint64(q) < 2)
	if uint64(q) < 2 {
		goto fF
	}
	bQ = 8
fG:
	m.StepsLeft = b - 1
	bC = Fn2875(m, d8, e, c+216, c+208, l1, eY)
	a = m.M
	b = m.StepsLeft
	ro = m.G1
	j3 = 12
	cz = ro + j3
	if guarded && uint64(cz) >= m.MaxMem || !guarded && uint64(cz)|(m.MemSize.Load()-uint64(cz+4)) >= 1<<48 {
		panic(oob{})
	}
	ea = int64(*(*uint32)(unsafe.Add(a, uint64(cz))))
	if guarded && uint64(ea<<3+12018992) >= m.MaxMem || !guarded && uint64(ea<<3+12018992)|(m.MemSize.Load()-uint64(ea<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	cA = *(*int64)(unsafe.Add(a, uint64(ea<<3+12018992)))
	if guarded && uint64(j+3456) >= m.MaxMem || !guarded && uint64(j+3456)|(m.MemSize.Load()-uint64(j+3456+8)) >= 1<<48 {
		panic(oob{})
	}
	cB = *(*int64)(unsafe.Add(a, uint64(j+3456)))
	j4 = base.I64_extend_i32_u(bQ)
	j5 = cB + j4 + 1
	cC = cA + j5
	if guarded && uint64(cC) >= m.MaxMem || !guarded && uint64(cC)|(m.MemSize.Load()-uint64(cC+1)) >= 1<<48 {
		panic(oob{})
	}
	rp = int64(*(*int8)(unsafe.Add(a, uint64(cC))))
	if uint32(bQ-5) < 2 {
		goto fH
	}
	j6 = bC
fI:
	cD = rp + j6
	j7 = cD >> 63
	if guarded && uint64(cA+cB) >= m.MaxMem || !guarded && uint64(cA+cB)|(m.MemSize.Load()-uint64(cA+cB+1)) >= 1<<48 {
		panic(oob{})
	}
	rq = int64(*(*int8)(unsafe.Add(a, uint64(cA+cB))))
	if rq < cD^j7-j7 {
		goto fJ
	}
	j8 = cD
	cF = cC
fK:
	if guarded && uint64(cF) >= m.MaxMem || !guarded && uint64(cF)|(m.MemSize.Load()-uint64(cF+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cF))) = uint8(j8)
	nQ = int32(*(*uint8)(unsafe.Add(a, uint64(aV))))
	if nQ&2 != 0 {
		goto fL
	}
	nR = int32(*(*uint8)(unsafe.Add(a, uint64(fJ))))
	if nR&2 != 0 {
		goto fM
	}
	gE = 53
fN:
	dh = gE
fO:
	gF = *(*int32)(unsafe.Add(a, uint64(c)+208))
	j9 = e + 176
	rv = *(*int64)(unsafe.Add(a, uint64(j9)))
	fN = base.I64_extend_i32_s(gF)
	m.StepsLeft = b - 1
	Fn3014(m, rv, dh, fN)
	a = m.M
	b = m.StepsLeft
	nS = *(*int32)(unsafe.Add(a, _consts[1]))
	if 0 < nS {
		goto fP
	}
ak:
	if uint64(q) < 2 {
		goto fQ
	}
	di = 57
fR:
	kb = e + 176
	ry = *(*int64)(unsafe.Add(a, uint64(kb)))
	fO = base.I64_extend_i32_s(gF)
	m.StepsLeft = b - 1
	Fn3014(m, ry, di, fO)
	a = m.M
	b = m.StepsLeft
	nV = *(*int32)(unsafe.Add(a, _consts[1]))
	if 0 < nV {
		goto fS
	}
al:
	rB = 0
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+2)) >= 1<<48 {
		panic(oob{})
	}
	nY = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(p)), 65535, base.Ui32(int32(1))))
	nZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[8]))))
	if nZ != 0 {
		goto fT
	}
fU:
	eg = m.G3
	if guarded && uint64(eg) >= m.MaxMem || !guarded && uint64(eg)|(m.MemSize.Load()-uint64(eg+4)) >= 1<<48 {
		panic(oob{})
	}
	n0 = *(*int32)(unsafe.Add(a, uint64(eg)))
	if n0 != 0 {
		goto fV
	}
	m.G2 = 1
fW:
	if bC == 0 {
		goto fX
	}
	gG = 0
	n1 = *(*int32)(unsafe.Add(a, _consts[1]))
	if gG < n1 {
		goto fY
	}
	kd = 0
fZ:
	m.StepsLeft = b - 1
	dj = Fn2868(m, c+216, j, l1, c+160, gG, kd)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	n2 = Fn2876(m, c+216)
	a = m.M
	b = m.StepsLeft
	n3 = int32(*(*uint8)(unsafe.Add(a, uint64(aV))))
	if n3&2 != 0 {
		goto f0
	}
	n4 = int32(*(*uint8)(unsafe.Add(a, uint64(fJ))))
	if n4&2 != 0 {
		goto f1
	}
	gH = 43
f2:
	dk = gH
f3:
	n5 = *(*int32)(unsafe.Add(a, uint64(c)+200))
	ke = e + 176
	rD = *(*int64)(unsafe.Add(a, uint64(ke)))
	fP = base.I64_extend_i32_s(n5)
	m.StepsLeft = b - 1
	Fn3014(m, rD, dk, fP)
	a = m.M
	b = m.StepsLeft
	n6 = *(*int32)(unsafe.Add(a, _consts[1]))
	if 0 < n6 {
		goto f4
	}
am:
	kg = 0 - bC
	gI = m.G2
	m.G2 = 0
	rG = m.G1
	kh = 12
	cJ = rG + kh
	if guarded && uint64(cJ) >= m.MaxMem || !guarded && uint64(cJ)|(m.MemSize.Load()-uint64(cJ+4)) >= 1<<48 {
		panic(oob{})
	}
	ej = int64(*(*uint32)(unsafe.Add(a, uint64(cJ))))
	if guarded && uint64(ej<<3+12018992) >= m.MaxMem || !guarded && uint64(ej<<3+12018992)|(m.MemSize.Load()-uint64(ej<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	cK = *(*int64)(unsafe.Add(a, uint64(ej<<3+12018992)))
	cL = *(*int64)(unsafe.Add(a, uint64(j+3456)))
	ki = base.I64_extend_i32_u(bQ)
	kj = cL + ki + 1
	cM = cK + kj
	if guarded && uint64(cM) >= m.MaxMem || !guarded && uint64(cM)|(m.MemSize.Load()-uint64(cM+1)) >= 1<<48 {
		panic(oob{})
	}
	rH = int64(*(*int8)(unsafe.Add(a, uint64(cM))))
	if uint32(bQ-5) < 2 {
		goto f5
	}
	kk = kg
f6:
	cN = rH + kk
	kl = cN >> 63
	if guarded && uint64(cK+cL) >= m.MaxMem || !guarded && uint64(cK+cL)|(m.MemSize.Load()-uint64(cK+cL+1)) >= 1<<48 {
		panic(oob{})
	}
	rI = int64(*(*int8)(unsafe.Add(a, uint64(cK+cL))))
	if rI < cN^kl-kl {
		goto f7
	}
	km = cN
	cP = cM
f8:
	if guarded && uint64(cP) >= m.MaxMem || !guarded && uint64(cP)|(m.MemSize.Load()-uint64(cP+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cP))) = uint8(km)
	if gI != 1 {
		goto an
	}
	el = m.G3
	if guarded && uint64(el) >= m.MaxMem || !guarded && uint64(el)|(m.MemSize.Load()-uint64(el+4)) >= 1<<48 {
		panic(oob{})
	}
	n9 = *(*int32)(unsafe.Add(a, uint64(el)))
	if n9 == 0 {
		goto an
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
f9:
	oa = int32(*(*uint8)(unsafe.Add(a, uint64(aV))))
	if oa&2 != 0 {
		goto ga
	}
	ob = int32(*(*uint8)(unsafe.Add(a, uint64(fJ))))
	if ob&2 != 0 {
		goto gb
	}
	gJ = 47
gc:
	dl = gJ
gd:
	kn = e + 176
	rN = *(*int64)(unsafe.Add(a, uint64(kn)))
	fQ = base.I64_extend_i32_s(dj)
	m.StepsLeft = b - 1
	Fn3014(m, rN, dl, fQ)
	a = m.M
	b = m.StepsLeft
	oc = *(*int32)(unsafe.Add(a, _consts[1]))
	if 0 < oc {
		goto ge
	}
ao:
	if uint64(q) < 2 {
		goto gf
	}
	dm = 51
gg:
	kp = e + 176
	rQ = *(*int64)(unsafe.Add(a, uint64(kp)))
	fR = base.I64_extend_i32_s(dj)
	m.StepsLeft = b - 1
	Fn3014(m, rQ, dm, fR)
	a = m.M
	b = m.StepsLeft
	of = *(*int32)(unsafe.Add(a, _consts[1]))
	if 0 < of {
		goto gh
	}
ap:
	kr = *(*int64)(unsafe.Add(a, uint64(c)+208))
	ks = base.I64_extend_i32_u(dj)
	if uint64(ks) < uint64(kr) {
		goto gi
	}
gj:
	rW = int64(*(*uint32)(unsafe.Add(a, uint64(c)+164)))
	if bC != rW {
		goto m
	}
	es = m.G1
	if guarded && uint64(es+1824) >= m.MaxMem || !guarded && uint64(es+1824)|(m.MemSize.Load()-uint64(es+1824+8)) >= 1<<48 {
		panic(oob{})
	}
	kv = *(*int64)(unsafe.Add(a, uint64(es+1824)))
	if kv != 0 {
		goto gk
	}
gl:
	rX = 2222984
	kw = *(*int64)(unsafe.Add(a, _consts[22]))
	if kw != rX {
		goto gm
	}
gn:
	rY = *(*int64)(unsafe.Add(a, uint64(fI)))
	if rY == 0 {
		goto m
	}
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+272)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+264)) = jP
	*(*int64)(unsafe.Add(a, uint64(c)+248)) = 751
	*(*int64)(unsafe.Add(a, uint64(c)+232)) = 0
	*(*int64)(unsafe.Add(a, uint64(c)+256)) = jP
	*(*int64)(unsafe.Add(a, uint64(c)+240)) = w
	if guarded && uint64(w+44) >= m.MaxMem || !guarded && uint64(w+44)|(m.MemSize.Load()-uint64(w+44+4)) >= 1<<48 {
		panic(oob{})
	}
	gK = *(*int32)(unsafe.Add(a, uint64(w+44)))
	if gK&131072 != 0 {
		goto aq
	}
	if gK&2113536 == 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn164(m)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if guarded && uint64(aH+8) >= m.MaxMem || !guarded && uint64(aH+8)|(m.MemSize.Load()-uint64(aH+8+4)) >= 1<<48 {
		panic(oob{})
	}
	ol = *(*int32)(unsafe.Add(a, uint64(aH+8)))
	if ol != 0 {
		goto R
	}
	if guarded && uint64(aH) >= m.MaxMem || !guarded && uint64(aH)|(m.MemSize.Load()-uint64(aH+8)) >= 1<<48 {
		panic(oob{})
	}
	rZ = *(*int64)(unsafe.Add(a, uint64(aH)))
	if rZ&16 == 0 {
		goto R
	}
	om = m.G2
	if om == 0 {
		goto R
	}
gp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1106(m, 1)
	a = m.M
	b = m.StepsLeft
	r0 = *(*int64)(unsafe.Add(a, uint64(aH)))
	if r0&16 != 0 {
		goto gp
	}
m:
	kF = l1 + 80
	os = *(*int32)(unsafe.Add(a, uint64(kF)))
	ot = *(*int32)(unsafe.Add(a, uint64(c)+160))
	*(*int32)(unsafe.Add(a, uint64(kF))) = os + ot
	ou = *(*int32)(unsafe.Add(a, uint64(jQ)))
	ov = *(*int32)(unsafe.Add(a, uint64(c)+168))
	*(*int32)(unsafe.Add(a, uint64(jQ))) = ou + ov
	ow = *(*int32)(unsafe.Add(a, uint64(jR)))
	ox = *(*int32)(unsafe.Add(a, uint64(c)+172))
	*(*int32)(unsafe.Add(a, uint64(jR))) = ow + ox
	oy = *(*int32)(unsafe.Add(a, uint64(jS)))
	oz = *(*int32)(unsafe.Add(a, uint64(c)+176))
	*(*int32)(unsafe.Add(a, uint64(jS))) = oy + oz
	oA = *(*int32)(unsafe.Add(a, uint64(jT)))
	*(*int32)(unsafe.Add(a, uint64(jT))) = oA + base.I32_wrap_i64(bC)
	bE = ks
h:
	aI = bE + by
	goto b7
fp:
	d8 = jV
	goto fq
fr:
	gy = int32(*(*uint16)(unsafe.Add(a, uint64(jU))))
	if int32(uint32(gy&3)>>(uint(base.B2i32(1 < uint64(q)))%32))&1 == 0 {
		nE = gy | 8
		*(*uint16)(unsafe.Add(a, uint64(jU))) = uint16(nE)
		bE = 0
		goto h
	}
	m.StepsLeft = b - 1
	Fn2874(m, d8, e, l1, eY)
	a = m.M
	b = m.StepsLeft
	bE = 0
	goto h
fs:
	bA = 1172224
	goto ft
fu:
	bB = 1172280
	goto fv
fw:
	fK = jX
	goto fx
fy:
	j0 = int64(uint64(fK) >> 3)
	goto fz
fA:
	m.StepsLeft = b - 1
	Fn2864(m, j, 1)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+8)) >= 1<<48 {
		panic(oob{})
	}
	rk = *(*int64)(unsafe.Add(a, uint64(w)))
	if rk&2 == 0 {
		goto gq
	}
	if !guarded && uint64(w+1665)|(m.MemSize.Load()-uint64(w+1665+1)) >= 1<<48 {
		panic(oob{})
	}
	nI = int32(*(*uint8)(unsafe.Add(a, uint64(w+1665))))
	if nI&1 != 0 {
		bE = 32
		goto h
	}
gq:
	nJ = int32(*(*uint8)(unsafe.Add(a, uint64(aV))))
	if nJ&2 != 0 {
		goto g
	}
	rl = *(*int64)(unsafe.Add(a, uint64(fI)))
	if rl != 0 {
		goto g
	}
	fL = 0
	rm = *(*int64)(unsafe.Add(a, uint64(bB)))
	j1 = *(*int64)(unsafe.Add(a, uint64(bA)))
	if fL < j1 {
		goto gr
	}
	fM = fL
gs:
	nK = *(*int32)(unsafe.Add(a, uint64(jZ)))
	gA = 192
	if nK&gA == gA {
		goto gt
	}
	j2 = fM
gu:
	if j2 < rm {
		bE = fL
		goto h
	}
	goto fB
gr:
	fM = j1
	goto gs
gt:
	j2 = int64(uint64(fM) >> 3)
	goto gu
fC:
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+4)) >= 1<<48 {
		panic(oob{})
	}
	gC = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(p))), base.Ui32(int32(65536))))
	gD = int32(uint32(gC) >> 16)
	if gD == gC&65535 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn226(m, p, gD)
	a = m.M
	b = m.StepsLeft
	goto Q
fD:
	nO = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint64(p))), base.Ui32(bP), base.Ui32(bP+65536)))
	if nO == bP {
		goto Q
	}
	goto fE
fF:
	bQ = 7
	goto fG
fH:
	j6 = bC >> (uint(j3) % 64)
	goto fI
fJ:
	cE = 3
	aW = j4 << (uint(cE) % 64)
	rr = 0
	if guarded && uint64(j+aW+3464) >= m.MaxMem || !guarded && uint64(j+aW+3464)|(m.MemSize.Load()-uint64(j+aW+3464+8)) >= 1<<48 {
		panic(oob{})
	}
	rs = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(j+aW+3464))), base.Ui64(cD)))
	if guarded && uint64(aW+1172224) >= m.MaxMem || !guarded && uint64(aW+1172224)|(m.MemSize.Load()-uint64(aW+1172224+8)) >= 1<<48 {
		panic(oob{})
	}
	rt = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(aW+1172224))), base.Ui64(cD)))
	eb = int64(*(*uint32)(unsafe.Add(a, uint64(cz))))
	if guarded && uint64(eb<<(uint(cE)%64)+12018992) >= m.MaxMem || !guarded && uint64(eb<<(uint(cE)%64)+12018992)|(m.MemSize.Load()-uint64(eb<<(uint(cE)%64)+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	ru = *(*int64)(unsafe.Add(a, uint64(eb<<(uint(cE)%64)+12018992)))
	j8 = rr
	cF = ru + j5
	goto fK
fL:
	dh = 52
	goto fO
fM:
	gE = 55
	goto fN
ar:
	if guarded && uint64(aX+2904) >= m.MaxMem || !guarded && uint64(aX+2904)|(m.MemSize.Load()-uint64(aX+2904+4)) >= 1<<48 {
		panic(oob{})
	}
	ed = int64(*(*int32)(unsafe.Add(a, uint64(aX+2904))))
	if guarded && uint64(X+ed<<3+1160) >= m.MaxMem || !guarded && uint64(X+ed<<3+1160)|(m.MemSize.Load()-uint64(X+ed<<3+1160+8)) >= 1<<48 {
		panic(oob{})
	}
	rx = *(*int64)(unsafe.Add(a, uint64(X+ed<<3+1160)))
	m.StepsLeft = b - 1
	Fn3719(m, rx, dh, fN)
	a = m.M
	b = m.StepsLeft
	goto ak
fP:
	aX = *(*int64)(unsafe.Add(a, uint64(j9)))
	if guarded && uint64(e+-64) >= m.MaxMem || !guarded && uint64(e+-64)|(m.MemSize.Load()-uint64(e+-64+8)) >= 1<<48 {
		panic(oob{})
	}
	X = *(*int64)(unsafe.Add(a, uint64(e+-64)))
	if X == 0 {
		goto ar
	}
	if guarded && uint64(X+76) >= m.MaxMem || !guarded && uint64(X+76)|(m.MemSize.Load()-uint64(X+76+1)) >= 1<<48 {
		panic(oob{})
	}
	nT = int32(*(*uint8)(unsafe.Add(a, uint64(X+76))))
	if nT&16 == 0 {
		goto ar
	}
	aB = X
gv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(aB+76) >= m.MaxMem || !guarded && uint64(aB+76)|(m.MemSize.Load()-uint64(aB+76+1)) >= 1<<48 {
		panic(oob{})
	}
	nU = int32(*(*uint8)(unsafe.Add(a, uint64(aB+76))))
	if nU&16 == 0 {
		cG = aB
		goto gw
	}
	if !guarded && uint64(aB+184)|(m.MemSize.Load()-uint64(aB+184+8)) >= 1<<48 {
		panic(oob{})
	}
	ka = *(*int64)(unsafe.Add(a, uint64(aB+184)))
	if ka != 0 {
		aB = ka
		goto gv
	}
	cG = 0
gw:
	if guarded && uint64(aX+2904) >= m.MaxMem || !guarded && uint64(aX+2904)|(m.MemSize.Load()-uint64(aX+2904+4)) >= 1<<48 {
		panic(oob{})
	}
	ec = int64(*(*int32)(unsafe.Add(a, uint64(aX+2904))))
	if guarded && uint64(cG+ec<<3+1160) >= m.MaxMem || !guarded && uint64(cG+ec<<3+1160)|(m.MemSize.Load()-uint64(cG+ec<<3+1160+8)) >= 1<<48 {
		panic(oob{})
	}
	rw = *(*int64)(unsafe.Add(a, uint64(cG+ec<<3+1160)))
	m.StepsLeft = b - 1
	Fn3719(m, rw, dh, fN)
	a = m.M
	b = m.StepsLeft
	goto ak
fQ:
	di = 56
	goto fR
as:
	if guarded && uint64(aY+2904) >= m.MaxMem || !guarded && uint64(aY+2904)|(m.MemSize.Load()-uint64(aY+2904+4)) >= 1<<48 {
		panic(oob{})
	}
	ef = int64(*(*int32)(unsafe.Add(a, uint64(aY+2904))))
	if guarded && uint64(Y+ef<<3+1160) >= m.MaxMem || !guarded && uint64(Y+ef<<3+1160)|(m.MemSize.Load()-uint64(Y+ef<<3+1160+8)) >= 1<<48 {
		panic(oob{})
	}
	rA = *(*int64)(unsafe.Add(a, uint64(Y+ef<<3+1160)))
	m.StepsLeft = b - 1
	Fn3719(m, rA, di, fO)
	a = m.M
	b = m.StepsLeft
	goto al
fS:
	aY = *(*int64)(unsafe.Add(a, uint64(kb)))
	if guarded && uint64(e+-64) >= m.MaxMem || !guarded && uint64(e+-64)|(m.MemSize.Load()-uint64(e+-64+8)) >= 1<<48 {
		panic(oob{})
	}
	Y = *(*int64)(unsafe.Add(a, uint64(e+-64)))
	if Y == 0 {
		goto as
	}
	if guarded && uint64(Y+76) >= m.MaxMem || !guarded && uint64(Y+76)|(m.MemSize.Load()-uint64(Y+76+1)) >= 1<<48 {
		panic(oob{})
	}
	nW = int32(*(*uint8)(unsafe.Add(a, uint64(Y+76))))
	if nW&16 == 0 {
		goto as
	}
	aC = Y
gx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(aC+76) >= m.MaxMem || !guarded && uint64(aC+76)|(m.MemSize.Load()-uint64(aC+76+1)) >= 1<<48 {
		panic(oob{})
	}
	nX = int32(*(*uint8)(unsafe.Add(a, uint64(aC+76))))
	if nX&16 == 0 {
		cH = aC
		goto gy
	}
	if !guarded && uint64(aC+184)|(m.MemSize.Load()-uint64(aC+184+8)) >= 1<<48 {
		panic(oob{})
	}
	kc = *(*int64)(unsafe.Add(a, uint64(aC+184)))
	if kc != 0 {
		aC = kc
		goto gx
	}
	cH = 0
gy:
	if guarded && uint64(aY+2904) >= m.MaxMem || !guarded && uint64(aY+2904)|(m.MemSize.Load()-uint64(aY+2904+4)) >= 1<<48 {
		panic(oob{})
	}
	ee = int64(*(*int32)(unsafe.Add(a, uint64(aY+2904))))
	if guarded && uint64(cH+ee<<3+1160) >= m.MaxMem || !guarded && uint64(cH+ee<<3+1160)|(m.MemSize.Load()-uint64(cH+ee<<3+1160+8)) >= 1<<48 {
		panic(oob{})
	}
	rz = *(*int64)(unsafe.Add(a, uint64(cH+ee<<3+1160)))
	m.StepsLeft = b - 1
	Fn3719(m, rz, di, fO)
	a = m.M
	b = m.StepsLeft
	goto al
fT:
	m.StepsLeft = b - 1
	Fn227(m, p)
	a = m.M
	b = m.StepsLeft
	goto fU
fV:
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
	goto fW
fX:
	bE = 0
	goto h
fY:
	if guarded && uint64(e+-64) >= m.MaxMem || !guarded && uint64(e+-64)|(m.MemSize.Load()-uint64(e+-64+8)) >= 1<<48 {
		panic(oob{})
	}
	rC = *(*int64)(unsafe.Add(a, uint64(e+-64)))
	kd = rC
	goto fZ
f0:
	dk = 42
	goto f3
f1:
	gH = 45
	goto f2
at:
	if guarded && uint64(aZ+2904) >= m.MaxMem || !guarded && uint64(aZ+2904)|(m.MemSize.Load()-uint64(aZ+2904+4)) >= 1<<48 {
		panic(oob{})
	}
	ei = int64(*(*int32)(unsafe.Add(a, uint64(aZ+2904))))
	if guarded && uint64(Z+ei<<3+1160) >= m.MaxMem || !guarded && uint64(Z+ei<<3+1160)|(m.MemSize.Load()-uint64(Z+ei<<3+1160+8)) >= 1<<48 {
		panic(oob{})
	}
	rF = *(*int64)(unsafe.Add(a, uint64(Z+ei<<3+1160)))
	m.StepsLeft = b - 1
	Fn3719(m, rF, dk, fP)
	a = m.M
	b = m.StepsLeft
	goto am
f4:
	aZ = *(*int64)(unsafe.Add(a, uint64(ke)))
	if guarded && uint64(e+-64) >= m.MaxMem || !guarded && uint64(e+-64)|(m.MemSize.Load()-uint64(e+-64+8)) >= 1<<48 {
		panic(oob{})
	}
	Z = *(*int64)(unsafe.Add(a, uint64(e+-64)))
	if Z == 0 {
		goto at
	}
	if guarded && uint64(Z+76) >= m.MaxMem || !guarded && uint64(Z+76)|(m.MemSize.Load()-uint64(Z+76+1)) >= 1<<48 {
		panic(oob{})
	}
	n7 = int32(*(*uint8)(unsafe.Add(a, uint64(Z+76))))
	if n7&16 == 0 {
		goto at
	}
	aD = Z
gz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(aD+76) >= m.MaxMem || !guarded && uint64(aD+76)|(m.MemSize.Load()-uint64(aD+76+1)) >= 1<<48 {
		panic(oob{})
	}
	n8 = int32(*(*uint8)(unsafe.Add(a, uint64(aD+76))))
	if n8&16 == 0 {
		cI = aD
		goto gA
	}
	if !guarded && uint64(aD+184)|(m.MemSize.Load()-uint64(aD+184+8)) >= 1<<48 {
		panic(oob{})
	}
	kf = *(*int64)(unsafe.Add(a, uint64(aD+184)))
	if kf != 0 {
		aD = kf
		goto gz
	}
	cI = 0
gA:
	if guarded && uint64(aZ+2904) >= m.MaxMem || !guarded && uint64(aZ+2904)|(m.MemSize.Load()-uint64(aZ+2904+4)) >= 1<<48 {
		panic(oob{})
	}
	eh = int64(*(*int32)(unsafe.Add(a, uint64(aZ+2904))))
	if guarded && uint64(cI+eh<<3+1160) >= m.MaxMem || !guarded && uint64(cI+eh<<3+1160)|(m.MemSize.Load()-uint64(cI+eh<<3+1160+8)) >= 1<<48 {
		panic(oob{})
	}
	rE = *(*int64)(unsafe.Add(a, uint64(cI+eh<<3+1160)))
	m.StepsLeft = b - 1
	Fn3719(m, rE, dk, fP)
	a = m.M
	b = m.StepsLeft
	goto am
f5:
	kk = kg >> (uint(kh) % 64)
	goto f6
f7:
	cO = 3
	a0 = ki << (uint(cO) % 64)
	rJ = 0
	if guarded && uint64(j+a0+3464) >= m.MaxMem || !guarded && uint64(j+a0+3464)|(m.MemSize.Load()-uint64(j+a0+3464+8)) >= 1<<48 {
		panic(oob{})
	}
	rK = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(j+a0+3464))), base.Ui64(cN)))
	if guarded && uint64(a0+1172224) >= m.MaxMem || !guarded && uint64(a0+1172224)|(m.MemSize.Load()-uint64(a0+1172224+8)) >= 1<<48 {
		panic(oob{})
	}
	rL = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(a0+1172224))), base.Ui64(cN)))
	ek = int64(*(*uint32)(unsafe.Add(a, uint64(cJ))))
	if guarded && uint64(ek<<(uint(cO)%64)+12018992) >= m.MaxMem || !guarded && uint64(ek<<(uint(cO)%64)+12018992)|(m.MemSize.Load()-uint64(ek<<(uint(cO)%64)+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	rM = *(*int64)(unsafe.Add(a, uint64(ek<<(uint(cO)%64)+12018992)))
	km = rJ
	cP = rM + kj
	goto f8
an:
	m.G2 = gI
	goto f9
ga:
	dl = 46
	goto gd
gb:
	gJ = 49
	goto gc
au:
	if guarded && uint64(a1+2904) >= m.MaxMem || !guarded && uint64(a1+2904)|(m.MemSize.Load()-uint64(a1+2904+4)) >= 1<<48 {
		panic(oob{})
	}
	en = int64(*(*int32)(unsafe.Add(a, uint64(a1+2904))))
	if guarded && uint64(aa+en<<3+1160) >= m.MaxMem || !guarded && uint64(aa+en<<3+1160)|(m.MemSize.Load()-uint64(aa+en<<3+1160+8)) >= 1<<48 {
		panic(oob{})
	}
	rP = *(*int64)(unsafe.Add(a, uint64(aa+en<<3+1160)))
	m.StepsLeft = b - 1
	Fn3719(m, rP, dl, fQ)
	a = m.M
	b = m.StepsLeft
	goto ao
ge:
	a1 = *(*int64)(unsafe.Add(a, uint64(kn)))
	if guarded && uint64(e+-64) >= m.MaxMem || !guarded && uint64(e+-64)|(m.MemSize.Load()-uint64(e+-64+8)) >= 1<<48 {
		panic(oob{})
	}
	aa = *(*int64)(unsafe.Add(a, uint64(e+-64)))
	if aa == 0 {
		goto au
	}
	if guarded && uint64(aa+76) >= m.MaxMem || !guarded && uint64(aa+76)|(m.MemSize.Load()-uint64(aa+76+1)) >= 1<<48 {
		panic(oob{})
	}
	od = int32(*(*uint8)(unsafe.Add(a, uint64(aa+76))))
	if od&16 == 0 {
		goto au
	}
	aE = aa
gB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(aE+76) >= m.MaxMem || !guarded && uint64(aE+76)|(m.MemSize.Load()-uint64(aE+76+1)) >= 1<<48 {
		panic(oob{})
	}
	oe = int32(*(*uint8)(unsafe.Add(a, uint64(aE+76))))
	if oe&16 == 0 {
		cQ = aE
		goto gC
	}
	if !guarded && uint64(aE+184)|(m.MemSize.Load()-uint64(aE+184+8)) >= 1<<48 {
		panic(oob{})
	}
	ko = *(*int64)(unsafe.Add(a, uint64(aE+184)))
	if ko != 0 {
		aE = ko
		goto gB
	}
	cQ = 0
gC:
	if guarded && uint64(a1+2904) >= m.MaxMem || !guarded && uint64(a1+2904)|(m.MemSize.Load()-uint64(a1+2904+4)) >= 1<<48 {
		panic(oob{})
	}
	em = int64(*(*int32)(unsafe.Add(a, uint64(a1+2904))))
	if guarded && uint64(cQ+em<<3+1160) >= m.MaxMem || !guarded && uint64(cQ+em<<3+1160)|(m.MemSize.Load()-uint64(cQ+em<<3+1160+8)) >= 1<<48 {
		panic(oob{})
	}
	rO = *(*int64)(unsafe.Add(a, uint64(cQ+em<<3+1160)))
	m.StepsLeft = b - 1
	Fn3719(m, rO, dl, fQ)
	a = m.M
	b = m.StepsLeft
	goto ao
gf:
	dm = 50
	goto gg
av:
	if guarded && uint64(a2+2904) >= m.MaxMem || !guarded && uint64(a2+2904)|(m.MemSize.Load()-uint64(a2+2904+4)) >= 1<<48 {
		panic(oob{})
	}
	ep = int64(*(*int32)(unsafe.Add(a, uint64(a2+2904))))
	if guarded && uint64(ab+ep<<3+1160) >= m.MaxMem || !guarded && uint64(ab+ep<<3+1160)|(m.MemSize.Load()-uint64(ab+ep<<3+1160+8)) >= 1<<48 {
		panic(oob{})
	}
	rS = *(*int64)(unsafe.Add(a, uint64(ab+ep<<3+1160)))
	m.StepsLeft = b - 1
	Fn3719(m, rS, dm, fR)
	a = m.M
	b = m.StepsLeft
	goto ap
gh:
	a2 = *(*int64)(unsafe.Add(a, uint64(kp)))
	if guarded && uint64(e+-64) >= m.MaxMem || !guarded && uint64(e+-64)|(m.MemSize.Load()-uint64(e+-64+8)) >= 1<<48 {
		panic(oob{})
	}
	ab = *(*int64)(unsafe.Add(a, uint64(e+-64)))
	if ab == 0 {
		goto av
	}
	if guarded && uint64(ab+76) >= m.MaxMem || !guarded && uint64(ab+76)|(m.MemSize.Load()-uint64(ab+76+1)) >= 1<<48 {
		panic(oob{})
	}
	og = int32(*(*uint8)(unsafe.Add(a, uint64(ab+76))))
	if og&16 == 0 {
		goto av
	}
	aF = ab
gD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(aF+76) >= m.MaxMem || !guarded && uint64(aF+76)|(m.MemSize.Load()-uint64(aF+76+1)) >= 1<<48 {
		panic(oob{})
	}
	oh = int32(*(*uint8)(unsafe.Add(a, uint64(aF+76))))
	if oh&16 == 0 {
		cR = aF
		goto gE
	}
	if !guarded && uint64(aF+184)|(m.MemSize.Load()-uint64(aF+184+8)) >= 1<<48 {
		panic(oob{})
	}
	kq = *(*int64)(unsafe.Add(a, uint64(aF+184)))
	if kq != 0 {
		aF = kq
		goto gD
	}
	cR = 0
gE:
	if guarded && uint64(a2+2904) >= m.MaxMem || !guarded && uint64(a2+2904)|(m.MemSize.Load()-uint64(a2+2904+4)) >= 1<<48 {
		panic(oob{})
	}
	eo = int64(*(*int32)(unsafe.Add(a, uint64(a2+2904))))
	if guarded && uint64(cR+eo<<3+1160) >= m.MaxMem || !guarded && uint64(cR+eo<<3+1160)|(m.MemSize.Load()-uint64(cR+eo<<3+1160+8)) >= 1<<48 {
		panic(oob{})
	}
	rR = *(*int64)(unsafe.Add(a, uint64(cR+eo<<3+1160)))
	m.StepsLeft = b - 1
	Fn3719(m, rR, dm, fR)
	a = m.M
	b = m.StepsLeft
	goto ap
gi:
	if uint64(q) < 2 {
		goto gF
	}
	dn = 59
gG:
	kt = e + 176
	rT = *(*int64)(unsafe.Add(a, uint64(kt)))
	fS = base.I64_extend_i32_s(base.I32_wrap_i64(kr) - dj)
	m.StepsLeft = b - 1
	Fn3014(m, rT, dn, fS)
	a = m.M
	b = m.StepsLeft
	oi = *(*int32)(unsafe.Add(a, _consts[1]))
	if 0 < oi {
		goto gH
	}
aw:
	goto gj
gF:
	dn = 58
	goto gG
ax:
	if guarded && uint64(a3+2904) >= m.MaxMem || !guarded && uint64(a3+2904)|(m.MemSize.Load()-uint64(a3+2904+4)) >= 1<<48 {
		panic(oob{})
	}
	er = int64(*(*int32)(unsafe.Add(a, uint64(a3+2904))))
	if guarded && uint64(ac+er<<3+1160) >= m.MaxMem || !guarded && uint64(ac+er<<3+1160)|(m.MemSize.Load()-uint64(ac+er<<3+1160+8)) >= 1<<48 {
		panic(oob{})
	}
	rV = *(*int64)(unsafe.Add(a, uint64(ac+er<<3+1160)))
	m.StepsLeft = b - 1
	Fn3719(m, rV, dn, fS)
	a = m.M
	b = m.StepsLeft
	goto aw
gH:
	a3 = *(*int64)(unsafe.Add(a, uint64(kt)))
	if guarded && uint64(e+-64) >= m.MaxMem || !guarded && uint64(e+-64)|(m.MemSize.Load()-uint64(e+-64+8)) >= 1<<48 {
		panic(oob{})
	}
	ac = *(*int64)(unsafe.Add(a, uint64(e+-64)))
	if ac == 0 {
		goto ax
	}
	if guarded && uint64(ac+76) >= m.MaxMem || !guarded && uint64(ac+76)|(m.MemSize.Load()-uint64(ac+76+1)) >= 1<<48 {
		panic(oob{})
	}
	oj = int32(*(*uint8)(unsafe.Add(a, uint64(ac+76))))
	if oj&16 == 0 {
		goto ax
	}
	aG = ac
gI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(aG+76) >= m.MaxMem || !guarded && uint64(aG+76)|(m.MemSize.Load()-uint64(aG+76+1)) >= 1<<48 {
		panic(oob{})
	}
	ok = int32(*(*uint8)(unsafe.Add(a, uint64(aG+76))))
	if ok&16 == 0 {
		cS = aG
		goto gJ
	}
	if !guarded && uint64(aG+184)|(m.MemSize.Load()-uint64(aG+184+8)) >= 1<<48 {
		panic(oob{})
	}
	ku = *(*int64)(unsafe.Add(a, uint64(aG+184)))
	if ku != 0 {
		aG = ku
		goto gI
	}
	cS = 0
gJ:
	if guarded && uint64(a3+2904) >= m.MaxMem || !guarded && uint64(a3+2904)|(m.MemSize.Load()-uint64(a3+2904+4)) >= 1<<48 {
		panic(oob{})
	}
	eq = int64(*(*int32)(unsafe.Add(a, uint64(a3+2904))))
	if guarded && uint64(cS+eq<<3+1160) >= m.MaxMem || !guarded && uint64(cS+eq<<3+1160)|(m.MemSize.Load()-uint64(cS+eq<<3+1160+8)) >= 1<<48 {
		panic(oob{})
	}
	rU = *(*int64)(unsafe.Add(a, uint64(cS+eq<<3+1160)))
	m.StepsLeft = b - 1
	Fn3719(m, rU, dn, fS)
	a = m.M
	b = m.StepsLeft
	goto aw
gk:
	m.StepsLeft = b - 1
	Fn8314(m, kv, 1)
	a = m.M
	b = m.StepsLeft
	goto gl
gm:
	bD = kw
gK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn4765(m, bD-32, 1)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(bD) >= m.MaxMem || !guarded && uint64(bD)|(m.MemSize.Load()-uint64(bD+8)) >= 1<<48 {
		panic(oob{})
	}
	kx = *(*int64)(unsafe.Add(a, uint64(bD)))
	if kx != 2222984 {
		bD = kx
		goto gK
	}
	goto gn
aq:
	et = j + 2960
	cT = j + 3056
	if guarded && uint64(cT) >= m.MaxMem || !guarded && uint64(cT)|(m.MemSize.Load()-uint64(cT+4)) >= 1<<48 {
		panic(oob{})
	}
	on = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(cT))), base.Ui32(int32(1))))
	if on == 0 {
		goto gL
	}
gM:
	kB = c + 232
	oo = *(*int32)(unsafe.Add(a, uint64(kB)))
	*(*int32)(unsafe.Add(a, uint64(kB))) = oo & -2
	m.StepsLeft = b - 1
	r1 = Fn1533(m, et)
	a = m.M
	b = m.StepsLeft
	eu = c + 256
	r2 = *(*int64)(unsafe.Add(a, uint64(eu)))
	if r2 == eu {
		goto gN
	}
gO:
	ev = m.G1
	if guarded && uint64(ev+24) >= m.MaxMem || !guarded && uint64(ev+24)|(m.MemSize.Load()-uint64(ev+24+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(ev+24))) = 2
	m.StepsLeft = b - 1
	Fn1536(m, et, r1)
	a = m.M
	b = m.StepsLeft
	kD = m.G0
	r = kD + -64
	m.G0 = r
	cU = 0
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+56)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(r)+48)) = cU
	*(*int64)(unsafe.Add(a, uint64(r)+40)) = cU
	*(*int64)(unsafe.Add(a, uint64(r)+32)) = cU
	*(*int64)(unsafe.Add(a, uint64(r)+24)) = cU
	*(*int64)(unsafe.Add(a, uint64(r)+16)) = cU
	r3 = *(*int64)(unsafe.Add(a, _consts[6]))
	r4 = m.G1
	if !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+64)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(r)+56)) = r4
	fT = kD + -48
	m.StepsLeft = b - 1
	Fn1894(m, fT, 1213, 0)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(r)+32)) = 10 + r3
	m.StepsLeft = b - 1
	Fn1901(m, fT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1085(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	oq = Fn1905(m, fT)
	a = m.M
	b = m.StepsLeft
	m.G0 = r - -64
	ew = m.G1
	if guarded && uint64(ew+24) >= m.MaxMem || !guarded && uint64(ew+24)|(m.MemSize.Load()-uint64(ew+24+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(ew+24))) = 0
	ba = c + 256
	r5 = *(*int64)(unsafe.Add(a, uint64(ba)))
	if ba == r5 {
		goto gP
	}
gQ:
	m.StepsLeft = b - 1
	r7 = Fn1533(m, et)
	a = m.M
	b = m.StepsLeft
	cV = *(*int64)(unsafe.Add(a, uint64(ba)))
	kE = c + 264
	cW = *(*int64)(unsafe.Add(a, uint64(kE)))
	if guarded && uint64(cV+8) >= m.MaxMem || !guarded && uint64(cV+8)|(m.MemSize.Load()-uint64(cV+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cV+8))) = cW
	if guarded && uint64(cW) >= m.MaxMem || !guarded && uint64(cW)|(m.MemSize.Load()-uint64(cW+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cW))) = cV
	*(*int64)(unsafe.Add(a, uint64(ba))) = ba
	*(*int64)(unsafe.Add(a, uint64(kE))) = ba
	m.StepsLeft = b - 1
	Fn1536(m, et, r7)
	a = m.M
	b = m.StepsLeft
gR:
	or = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(cT))), base.Ui32(int32(1))))
	goto m
R:
	m.StepsLeft = b - 1
	Fn1797(m)
	a = m.M
	b = m.StepsLeft
	goto m
gL:
	ky = *(*int64)(unsafe.Add(a, _consts[23]))
	kz = 0
	if kz < ky {
		goto gS
	}
	kA = kz
gT:
	*(*int64)(unsafe.Add(a, uint64(j+3064))) = kA
	goto gM
gS:
	kA = ky
	goto gT
gN:
	kC = j + 2968
	a9 = kC
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(a9) >= m.MaxMem || !guarded && uint64(a9)|(m.MemSize.Load()-uint64(a9+8)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int64)(unsafe.Add(a, uint64(a9)))
	if kC != z {
		goto gV
	}
gW:
	if guarded && uint64(z+8) >= m.MaxMem || !guarded && uint64(z+8)|(m.MemSize.Load()-uint64(z+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(z+8))) = eu
	*(*int64)(unsafe.Add(a, uint64(c+264))) = a9
	*(*int64)(unsafe.Add(a, uint64(c+256))) = z
	*(*int64)(unsafe.Add(a, uint64(a9))) = eu
	goto gO
gV:
	if guarded && uint64(z-24) >= m.MaxMem || !guarded && uint64(z-24)|(m.MemSize.Load()-uint64(z-24+1)) >= 1<<48 {
		panic(oob{})
	}
	op = int32(*(*uint8)(unsafe.Add(a, uint64(z-24))))
	if op&16 != 0 {
		a9 = z
		goto gU
	}
	goto gW
gP:
	r6 = *(*int64)(unsafe.Add(a, uint64(c+264)))
	if ba == r6 {
		goto gR
	}
	goto gQ
C:
	m.StepsLeft = b - 1
	Fn1797(m)
	a = m.M
	b = m.StepsLeft
	goto b9
ca:
	fU = kI + kH
	if fU == 0 {
		ey = aI
		goto B
	}
	sa = *(*int64)(unsafe.Add(a, uint64(c)+120))
	fV = sa + kJ
	if fV == 0 {
		ey = aI
		goto B
	}
	if uint64(fV) < uint64(fU) {
		goto gX
	}
	sd = *(*int64)(unsafe.Add(a, uint64(c)+88))
	se = *(*int64)(unsafe.Add(a, uint64(c)+80))
	kK = fU
	kL = sd
	kM = se
	eZ = 0
	a4 = c + 128
gY:
	fW = 0
	if guarded && uint64(a4) >= m.MaxMem || !guarded && uint64(a4)|(m.MemSize.Load()-uint64(a4+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a4))) = fW
	if !guarded && uint64(a4+8)|(m.MemSize.Load()-uint64(a4+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a4+8))) = fW
	cX = base.I64_extend_i32_u(eZ) << 3
	cY = cX + (c + 112)
	if guarded && uint64(c - -64 + cX) >= m.MaxMem || !guarded && uint64(c - -64 + cX)|(m.MemSize.Load()-uint64(c - -64 + cX + 8)) >= 1<<48 {
		panic(oob{})
	}
	kN = *(*int64)(unsafe.Add(a, uint64(c - -64 + cX)))
	fX = 100
	sf = base.I64_div_u_s(kK*fX, kL+kM+1)
	kO = fX - sf
	kP = base.I64_div_u_s(kN*kO, fX)
	if guarded && uint64(cY) >= m.MaxMem || !guarded && uint64(cY)|(m.MemSize.Load()-uint64(cY+8)) >= 1<<48 {
		panic(oob{})
	}
	sg = *(*int64)(unsafe.Add(a, uint64(cY)))
	kQ = kP + (sg - kN)
	if uint64(kQ) <= uint64(kP) {
		goto gZ
	}
	kR = fW
g0:
	*(*int64)(unsafe.Add(a, uint64(cY))) = kR
	cZ = base.I64_extend_i32_u(eZ|1) << 3
	c0 = cZ + (c + 112)
	if guarded && uint64(c - -64 + cZ) >= m.MaxMem || !guarded && uint64(c - -64 + cZ)|(m.MemSize.Load()-uint64(c - -64 + cZ + 8)) >= 1<<48 {
		panic(oob{})
	}
	kS = *(*int64)(unsafe.Add(a, uint64(c - -64 + cZ)))
	kT = base.I64_div_u_s(kS*kO, int64(100))
	if guarded && uint64(c0) >= m.MaxMem || !guarded && uint64(c0)|(m.MemSize.Load()-uint64(c0+8)) >= 1<<48 {
		panic(oob{})
	}
	sh = *(*int64)(unsafe.Add(a, uint64(c0)))
	kU = kT + (sh - kS)
	if uint64(kU) <= uint64(kT) {
		goto g1
	}
	kV = 0
g2:
	*(*int64)(unsafe.Add(a, uint64(c0))) = kV
	si = *(*int64)(unsafe.Add(a, uint64(c)+128))
	sj = *(*int64)(unsafe.Add(a, uint64(c)+136))
	sk = *(*int64)(unsafe.Add(a, uint64(c)+112))
	kW = sk
	kX = sj
	kY = si
	goto cb
gX:
	sb = *(*int64)(unsafe.Add(a, uint64(c)+72))
	sc = *(*int64)(unsafe.Add(a, uint64(c)+64))
	kK = fV
	kL = sb
	kM = sc
	eZ = 2
	a4 = c + 112
	goto gY
gZ:
	kR = kQ
	goto g0
g1:
	kV = kU
	goto g2
cc:
	m.StepsLeft = b - 1
	Fn8314(m, c, 0)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(c1))) = 0
	goto cd
ce:
	if guarded && uint64(base.I64_extend_i32_u(D)<<3+1172224) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(D)<<3+1172224)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(D)<<3+1172224+8)) >= 1<<48 {
		panic(oob{})
	}
	k0 = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(D)<<3+1172224)))
	k1 = 0
	if k1 < k0 {
		goto g3
	}
	k2 = k1
g4:
	bF = k2
	goto D
g3:
	k2 = k0
	goto g4
cf:
	oE = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if oE != 0 {
		bF = 0
		goto D
	}
	oF = 1
	*(*uint8)(unsafe.Add(a, _consts[15])) = uint8(oF)
	if guarded && uint64(ad) >= m.MaxMem || !guarded && uint64(ad)|(m.MemSize.Load()-uint64(ad+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ad))) = 266688
	if !guarded && uint64(ad)|(m.MemSize.Load()-uint64(ad+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(ad)+8)) = D
	m.StepsLeft = b - 1
	Fn427(m, 266646, 518, 266662, ad)
	a = m.M
	b = m.StepsLeft
	bF = 0
	goto D
cg:
	k5 = k3
	goto ch
ci:
	if guarded && uint64(base.I64_extend_i32_u(at)<<3+1172224) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(at)<<3+1172224)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(at)<<3+1172224+8)) >= 1<<48 {
		panic(oob{})
	}
	k6 = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(at)<<3+1172224)))
	k7 = 0
	if k7 < k6 {
		goto g5
	}
	k8 = k7
g6:
	c4 = k8
	goto E
g5:
	k8 = k6
	goto g6
cj:
	oH = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if oH != 0 {
		c4 = 0
		goto E
	}
	oI = 1
	*(*uint8)(unsafe.Add(a, _consts[15])) = uint8(oI)
	if guarded && uint64(ae) >= m.MaxMem || !guarded && uint64(ae)|(m.MemSize.Load()-uint64(ae+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ae))) = 266688
	if !guarded && uint64(ae)|(m.MemSize.Load()-uint64(ae+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(ae)+8)) = at
	m.StepsLeft = b - 1
	Fn427(m, 266646, 518, 266662, ae)
	a = m.M
	b = m.StepsLeft
	c4 = 0
	goto E
ck:
	lb = k9
	goto cl
cm:
	a5 = lc * 10
	if uint64(a5) < 2 {
		goto g7
	}
	oJ = base.B2i32(4294967295 < uint64(a5))
	if 4294967295 < uint64(a5) {
		goto g8
	}
	e0 = 31
g9:
	if 4294967295 < uint64(a5) {
		goto ha
	}
	bG = a5 << 32
hb:
	oK = base.B2i32(uint64(bG) < 281474976710656)
	if uint64(bG) < 281474976710656 {
		goto hc
	}
	e1 = e0
hd:
	if uint64(bG) < 281474976710656 {
		goto he
	}
	bH = bG
hf:
	oL = base.B2i32(uint64(bH) < 72057594037927936)
	if uint64(bH) < 72057594037927936 {
		goto hg
	}
	e2 = e1
hh:
	if uint64(bH) < 72057594037927936 {
		goto hi
	}
	bI = bH
hj:
	oM = base.B2i32(uint64(bI) < 1152921504606846976)
	if uint64(bI) < 1152921504606846976 {
		goto hk
	}
	e3 = e2
hl:
	if uint64(bI) < 1152921504606846976 {
		goto hm
	}
	bJ = bI
hn:
	oN = base.B2i32(uint64(bJ) < 4611686018427387904)
	if uint64(bJ) < 4611686018427387904 {
		goto ho
	}
	gL = e3
hp:
	if uint64(bJ) < 4611686018427387904 {
		goto hq
	}
	ld = bJ
hr:
	c5 = a5
	eB = int64(1) << (uint(base.I64_extend_i32_u((gL-base.B2i32(0 <= ld))&62)) % 64)
	fY = 0
hs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eC = eB + fY
	oO = base.B2i32(uint64(c5) < uint64(eC))
	if uint64(c5) < uint64(eC) {
		goto ht
	}
	le = eB
hu:
	lf = int64(uint64(fY)>>1) + le
	if uint64(c5) < uint64(eC) {
		goto hv
	}
	lg = eC
hw:
	lh = int64(uint64(eB) >> 2)
	if lh != 0 {
		c5 = c5 - lg
		eB = lh
		fY = lf
		goto hs
	}
	li = lf
hx:
	lj = li * bF
	goto cn
g7:
	li = a5
	goto hx
g8:
	e0 = 63
	goto g9
ha:
	bG = a5
	goto hb
hc:
	e1 = e0 - 16
	goto hd
he:
	bH = bG << 16
	goto hf
hg:
	e2 = e1 - 8
	goto hh
hi:
	bI = bH << 8
	goto hj
hk:
	e3 = e2 - 4
	goto hl
hm:
	bJ = bI << 4
	goto hn
ho:
	gL = e3 + 62
	goto hp
hq:
	ld = bJ << 2
	goto hr
ht:
	le = 0
	goto hu
hv:
	lg = 0
	goto hw
co:
	oT = *(*int32)(unsafe.Add(a, uint64(fe)))
	oU = int32(*(*int8)(unsafe.Add(a, uint64(bU))))
	gM = 0
	ss = *(*int64)(unsafe.Add(a, uint64(bT)))
	lk = ss - qN
	st = *(*int64)(unsafe.Add(a, uint64(a6)))
	oV = *(*int32)(unsafe.Add(a, _consts[1]))
	if oV <= gM {
		goto a
	}
	oW = *(*int32)(unsafe.Add(a, _consts[0]))
	if gM^base.B2i32(oW <= 0) != 0 {
		goto a
	}
	su = *(*int64)(unsafe.Add(a, _consts[3]))
	if f == 0 {
		goto hy
	}
	eD = f
hz:
	bK = eD + 728
	if f == 0 {
		goto a
	}
	if oT&202 == 0 {
		goto a
	}
	if lk == 0 {
		goto a
	}
	sv = *(*int64)(unsafe.Add(a, _consts[3]))
	if f == sv {
		goto a
	}
	aK = eD + 744
	m.StepsLeft = b - 1
	Fn1532(m, aK)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(bK) >= m.MaxMem || !guarded && uint64(bK)|(m.MemSize.Load()-uint64(bK+8)) >= 1<<48 {
		panic(oob{})
	}
	sw = *(*int64)(unsafe.Add(a, uint64(bK)))
	c6 = sw + lk
	*(*int64)(unsafe.Add(a, uint64(bK))) = c6
	c7 = eD + 736
	if !guarded && uint64(c7)|(m.MemSize.Load()-uint64(c7+8)) >= 1<<48 {
		panic(oob{})
	}
	sx = *(*int64)(unsafe.Add(a, uint64(c7)))
	eE = sx + (st - qO)
	*(*int64)(unsafe.Add(a, uint64(c7))) = eE
	if uint64(c6) <= 511 {
		goto hA
	}
	ll = 0
	*(*int64)(unsafe.Add(a, uint64(bK))) = ll
	*(*int64)(unsafe.Add(a, uint64(c7))) = ll
	if !guarded && uint64(aK)|(m.MemSize.Load()-uint64(aK+2)) >= 1<<48 {
		panic(oob{})
	}
	oZ = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(aK)), 65535, base.Ui32(int32(1))))
	o0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[8]))))
	if o0 != 0 {
		goto hB
	}
hC:
	if uint64(c6) <= uint64(eE) {
		goto a
	}
	fZ = c6 + eE
	sz = base.I64_div_u_s(eE*fZ, c6)
	sA = base.I64_div_u_s((fZ-sz)*100, fZ)
	if 3 < oU {
		goto a
	}
	if uint64(sA) < 60 {
		goto a
	}
	sB = *(*int64)(unsafe.Add(a, _consts[6]))
	if guarded && uint64(f+1120) >= m.MaxMem || !guarded && uint64(f+1120)|(m.MemSize.Load()-uint64(f+1120+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f+1120))) = sB + 100
a:
	goto cp
hy:
	eD = su
	goto hz
hA:
	sy = 0
	if !guarded && uint64(aK)|(m.MemSize.Load()-uint64(aK+2)) >= 1<<48 {
		panic(oob{})
	}
	oX = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(aK)), 65535, base.Ui32(int32(1))))
	oY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[8]))))
	if oY != 0 {
		goto hD
	}
hE:
	goto a
hD:
	m.StepsLeft = b - 1
	Fn227(m, aK)
	a = m.M
	b = m.StepsLeft
	goto hE
hB:
	m.StepsLeft = b - 1
	Fn227(m, aK)
	a = m.M
	b = m.StepsLeft
	goto hC
cr:
	sE = *(*int64)(unsafe.Add(a, _consts[3]))
	if ln != sE {
		goto ac
	}
	goto cs
ct:
	o2 = *(*int32)(unsafe.Add(a, _consts[1]))
	if o2 <= 0 {
		goto hF
	}
	o3 = *(*int32)(unsafe.Add(a, _consts[0]))
	if 1^base.B2i32(o3 <= 0) == 0 {
	}
hF:
	goto cu
ae:
	if guarded && uint64(bV) >= m.MaxMem || !guarded && uint64(bV)|(m.MemSize.Load()-uint64(bV+4)) >= 1<<48 {
		panic(oob{})
	}
	o9 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(bV))), base.Ui32(int32(1))))
	if o9 == 0 {
		goto hG
	}
hH:
	lr = h + 8
	pa = *(*int32)(unsafe.Add(a, uint64(lr)))
	*(*int32)(unsafe.Add(a, uint64(lr))) = pa & -2
	m.StepsLeft = b - 1
	sK = Fn1533(m, dp)
	a = m.M
	b = m.StepsLeft
	eH = h + 32
	sL = *(*int64)(unsafe.Add(a, uint64(eH)))
	if sL == eH {
		goto hI
	}
hJ:
	eI = m.G1
	if guarded && uint64(eI+24) >= m.MaxMem || !guarded && uint64(eI+24)|(m.MemSize.Load()-uint64(eI+24+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(eI+24))) = 2
	m.StepsLeft = b - 1
	Fn1536(m, dp, sK)
	a = m.M
	b = m.StepsLeft
	lt = m.G0
	s = lt + -64
	m.G0 = s
	c9 = 0
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+56)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(s)+48)) = c9
	*(*int64)(unsafe.Add(a, uint64(s)+40)) = c9
	*(*int64)(unsafe.Add(a, uint64(s)+32)) = c9
	*(*int64)(unsafe.Add(a, uint64(s)+24)) = c9
	*(*int64)(unsafe.Add(a, uint64(s)+16)) = c9
	sM = *(*int64)(unsafe.Add(a, _consts[6]))
	sN = m.G1
	if !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+64)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(s)+56)) = sN
	f2 = lt + -48
	m.StepsLeft = b - 1
	Fn1894(m, f2, 1213, 0)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(s)+32)) = 10 + sM
	m.StepsLeft = b - 1
	Fn1901(m, f2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1085(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	pc = Fn1905(m, f2)
	a = m.M
	b = m.StepsLeft
	m.G0 = s - -64
	eJ = m.G1
	if guarded && uint64(eJ+24) >= m.MaxMem || !guarded && uint64(eJ+24)|(m.MemSize.Load()-uint64(eJ+24+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(eJ+24))) = 0
	bc = h + 32
	sO = *(*int64)(unsafe.Add(a, uint64(bc)))
	if bc == sO {
		goto hK
	}
hL:
	m.StepsLeft = b - 1
	sQ = Fn1533(m, dp)
	a = m.M
	b = m.StepsLeft
	da = *(*int64)(unsafe.Add(a, uint64(bc)))
	lu = h + 40
	db = *(*int64)(unsafe.Add(a, uint64(lu)))
	if guarded && uint64(da+8) >= m.MaxMem || !guarded && uint64(da+8)|(m.MemSize.Load()-uint64(da+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(da+8))) = db
	if guarded && uint64(db) >= m.MaxMem || !guarded && uint64(db)|(m.MemSize.Load()-uint64(db+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(db))) = da
	*(*int64)(unsafe.Add(a, uint64(bc))) = bc
	*(*int64)(unsafe.Add(a, uint64(lu))) = bc
	m.StepsLeft = b - 1
	Fn1536(m, dp, sQ)
	a = m.M
	b = m.StepsLeft
hM:
	pd = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(bV))), base.Ui32(int32(1))))
	goto k
F:
	m.StepsLeft = b - 1
	Fn1797(m)
	a = m.M
	b = m.StepsLeft
	goto k
hG:
	lo = *(*int64)(unsafe.Add(a, _consts[23]))
	lp = 0
	if lp < lo {
		goto hN
	}
	lq = lp
hO:
	if !guarded && uint64(l0+3064)|(m.MemSize.Load()-uint64(l0+3064+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+3064))) = lq
	goto hH
hN:
	lq = lo
	goto hO
hI:
	ls = l0 + 2968
	bb = ls
hP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(bb) >= m.MaxMem || !guarded && uint64(bb)|(m.MemSize.Load()-uint64(bb+8)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int64)(unsafe.Add(a, uint64(bb)))
	if ls != A {
		goto hQ
	}
hR:
	if guarded && uint64(A+8) >= m.MaxMem || !guarded && uint64(A+8)|(m.MemSize.Load()-uint64(A+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(A+8))) = eH
	*(*int64)(unsafe.Add(a, uint64(h+40))) = bb
	*(*int64)(unsafe.Add(a, uint64(h+32))) = A
	*(*int64)(unsafe.Add(a, uint64(bb))) = eH
	goto hJ
hQ:
	if guarded && uint64(A-24) >= m.MaxMem || !guarded && uint64(A-24)|(m.MemSize.Load()-uint64(A-24+1)) >= 1<<48 {
		panic(oob{})
	}
	pb = int32(*(*uint8)(unsafe.Add(a, uint64(A-24))))
	if pb&16 != 0 {
		bb = A
		goto hP
	}
	goto hR
hK:
	sP = *(*int64)(unsafe.Add(a, uint64(h+40)))
	if bc == sP {
		goto hM
	}
	goto hL
cw:
	sT = *(*int64)(unsafe.Add(a, uint64(au)))
	if sT&2 == 0 {
		goto H
	}
	goto cx
cy:
	if f0 == fh {
		goto d
	}
	pj = int32(*(*int8)(unsafe.Add(a, uint64(fd))))
	if pj <= 9 {
		goto cz
	}
	goto d
cA:
	if guarded {
		if uint64(l0)+128 >= m.MaxMem {
			panic(oob{})
		}
	}
	i = l0
	gR = e5
	gS = -1
	gT = e5
hS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(i+128)|(m.MemSize.Load()-uint64(i+128+8)) >= 1<<48 {
		panic(oob{})
	}
	sU = *(*int64)(unsafe.Add(a, uint64(i+128)))
	if sU != 0 {
		goto hT
	}
	e7 = gT
hU:
	gY = gS + 1
	gZ = base.I32_extend8_s(e7)
	if gY < gZ {
		i = i + 1408
		gR = gZ
		gS = gY
		gT = e7
		goto hS
	}
	pq = int32(*(*uint8)(unsafe.Add(a, uint64(bU))))
	g0 = pq
	goto cB
hT:
	pk = int32(*(*int8)(unsafe.Add(a, uint64(bU))))
	if guarded && uint64(i+32) >= m.MaxMem || !guarded && uint64(i+32)|(m.MemSize.Load()-uint64(i+32+8)) >= 1<<48 {
		panic(oob{})
	}
	sV = *(*int64)(unsafe.Add(a, uint64(i+32)))
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
		panic(oob{})
	}
	sW = *(*int64)(unsafe.Add(a, uint64(i)))
	lv = sV + sW
	if !guarded && uint64(i+1280)|(m.MemSize.Load()-uint64(i+1280+8)) >= 1<<48 {
		panic(oob{})
	}
	lw = *(*int64)(unsafe.Add(a, uint64(i+1280)))
	lx = 0
	if lx < lw {
		goto hV
	}
	ly = lx
hW:
	m.StepsLeft = b - 1
	pl = Fn3410(m, i, pk, lv, gR, 0, ly)
	a = m.M
	b = m.StepsLeft
	if pl != 0 {
		goto d
	}
	e6 = int32(*(*int8)(unsafe.Add(a, uint64(bU))))
	gU = int32(*(*int8)(unsafe.Add(a, uint64(fg))))
	lz = 0
	lA = *(*int64)(unsafe.Add(a, uint64(i+1280)))
	if lz < lA {
		goto hX
	}
	f3 = lz
hY:
	lB = 32
	lC = int64(2) << (uint(base.I64_extend_i32_u(e6)) % 64)
	if uint64(lB) <= uint64(lC) {
		goto hZ
	}
	lD = lC
h0:
	lE = lv + lD
	if 4 <= e6 {
		goto h1
	}
	m.StepsLeft = b - 1
	po = Fn3410(m, i, 0, lE, gU, 128, f3)
	a = m.M
	b = m.StepsLeft
	gX = po
h2:
	if gX != 0 {
		goto d
	}
	pp = int32(*(*int8)(unsafe.Add(a, uint64(fg))))
	e7 = pp
	goto hU
hV:
	ly = lw
	goto hW
hX:
	f3 = lA
	goto hY
hZ:
	lD = lB
	goto h0
h1:
	sX = *(*int64)(unsafe.Add(a, uint64(i+8)))
	sY = *(*int64)(unsafe.Add(a, uint64(i)))
	m.StepsLeft = b - 1
	pm = Fn3410(m, i, 0, sX+lE-sY, gU, 128, f3)
	a = m.M
	b = m.StepsLeft
	if pm != 0 {
		goto h3
	}
	gW = 0
h4:
	gX = gW
	goto h2
h3:
	m.StepsLeft = b - 1
	gV = Fn3016(m, i, e6)
	a = m.M
	b = m.StepsLeft
	pn = *(*int32)(unsafe.Add(a, _consts[24]))
	gW = base.B2i32(gV < 0) | base.B2i32(pn < gV)
	goto h4
cC:
	lG = 32
	goto cD
cE:
	f4 = lH
	goto cF
cG:
	lJ = *(*int64)(unsafe.Add(a, _consts[18]))
	lK = 0
	if lK < lJ {
		goto h5
	}
	lL = lK
h6:
	lM = lL + f4
	goto cH
h5:
	lL = lJ
	goto h6
cI:
	g1 = int32(*(*int8)(unsafe.Add(a, uint64(l1+51))))
	e8 = int32(*(*int8)(unsafe.Add(a, uint64(l1+53))))
	g2 = 0
	if e8 < g2 {
		goto h7
	}
	if guarded {
		if uint64(l0)+128 >= m.MaxMem {
			panic(oob{})
		}
	}
	l = l0
	lN = -1
	g3 = g2
h8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(l+128)|(m.MemSize.Load()-uint64(l+128+8)) >= 1<<48 {
		panic(oob{})
	}
	s0 = *(*int64)(unsafe.Add(a, uint64(l+128)))
	if s0 == 0 {
		f8 = lN
		goto ay
	}
	g4 = 0
	pr = *(*int32)(unsafe.Add(a, _consts[25]))
	dc = base.I64_extend_i32_u(base.B2i32(g1 != g4) & base.B2i32(pr != g4))
	dd = l + dc<<3 + 1280
	if guarded && uint64(dd) >= m.MaxMem || !guarded && uint64(dd)|(m.MemSize.Load()-uint64(dd+8)) >= 1<<48 {
		panic(oob{})
	}
	lO = *(*int64)(unsafe.Add(a, uint64(dd)))
	lP = 0
	if lP < lO {
		goto h9
	}
	eK = lP
ia:
	if guarded && uint64(l+32) >= m.MaxMem || !guarded && uint64(l+32)|(m.MemSize.Load()-uint64(l+32+8)) >= 1<<48 {
		panic(oob{})
	}
	s1 = *(*int64)(unsafe.Add(a, uint64(l+32)))
	if guarded && uint64(l+16) >= m.MaxMem || !guarded && uint64(l+16)|(m.MemSize.Load()-uint64(l+16+8)) >= 1<<48 {
		panic(oob{})
	}
	s2 = *(*int64)(unsafe.Add(a, uint64(l+16)))
	lQ = s1 + s2
	if !guarded && uint64(l+1216)|(m.MemSize.Load()-uint64(l+1216+8)) >= 1<<48 {
		panic(oob{})
	}
	lR = *(*int64)(unsafe.Add(a, uint64(l+1216)))
	if lR == 0 {
		f7 = eK
		goto az
	}
	if uint64(lR) <= uint64(eK) {
		f7 = eK
		goto az
	}
	s3 = *(*int64)(unsafe.Add(a, uint64(dd)))
	s4 = int64(*(*uint16)(unsafe.Add(a, _consts[26])))
	lS = 0
	f5 = s3
ib:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = s4 & (int64(-1) << (uint(lS) % 64))
	if bL != 0 {
		goto ic
	}
	f6 = f5
id:
	lV = 0
	if lV < f6 {
		goto ie
	}
	lW = lV
ig:
	f7 = lW
az:
	g7 = 0
	m.StepsLeft = b - 1
	pv = Fn3410(m, l, g1, lQ, e8, g7, f7)
	a = m.M
	b = m.StepsLeft
	if pv == g7 {
		f8 = lQ
		goto ay
	}
	fb = 1
aA:
	if fb == 0 {
		goto I
	}
	if guarded && uint64(l0+3088) >= m.MaxMem || !guarded && uint64(l0+3088)|(m.MemSize.Load()-uint64(l0+3088+4)) >= 1<<48 {
		panic(oob{})
	}
	pw = int32(base.AtomicRmwXchgU32((*uint32)(unsafe.Add(a, uint64(l0+3088))), base.Ui32(int32(0))))
	goto I
h7:
	fb = 1
	goto aA
ih:
	fb = base.B2i32(f8 == -1)
	goto aA
ay:
	g8 = g3 + 1
	if g8 <= e8 {
		l = l + 1408
		lN = f8
		g3 = g8
		goto h8
	}
	goto ih
h9:
	eK = lO
	goto ia
ic:
	ps = base.B2i32(bL&255 == 0)
	if bL&255 == 0 {
		goto ii
	}
	bM = bL
ij:
	pt = base.B2i32(bM&15 == 0)
	if bM&15 == 0 {
		goto ik
	}
	bN = bM
il:
	pu = base.B2i32(bN&3 == 0)
	if bN&3 == 0 {
		goto im
	}
	lT = bN
in:
	if bL&255 == 0 {
		goto io
	}
	e9 = 0
ip:
	if bM&15 == 0 {
		goto iq
	}
	fa = e9
ir:
	if bN&3 == 0 {
		goto is
	}
	g5 = fa
it:
	g6 = base.I32_wrap_i64(lT)&1 | g5 ^ 1
	de = base.I64_extend_i32_u(g6)
	if guarded && uint64(de<<3+12018992) >= m.MaxMem || !guarded && uint64(de<<3+12018992)|(m.MemSize.Load()-uint64(de<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	eL = *(*int64)(unsafe.Add(a, uint64(de<<3+12018992)))
	eM = *(*int64)(unsafe.Add(a, uint64(l+88)))
	if guarded && uint64(eL+eM+dc) >= m.MaxMem || !guarded && uint64(eL+eM+dc)|(m.MemSize.Load()-uint64(eL+eM+dc+1)) >= 1<<48 {
		panic(oob{})
	}
	s5 = int64(*(*int8)(unsafe.Add(a, uint64(eL+eM+dc))))
	lU = f5 + s5
	if uint32(g6) < 15 {
		lS = de + 1
		f5 = lU
		goto ib
	}
	f6 = lU
	goto id
ii:
	bM = int64(uint64(bL) >> 8)
	goto ij
ik:
	bN = int64(uint64(bM) >> 4)
	goto il
im:
	lT = int64(uint64(bN) >> 2)
	goto in
io:
	e9 = 8
	goto ip
iq:
	fa = e9 | 4
	goto ir
is:
	g5 = fa | 2
	goto it
ie:
	lW = f6
	goto ig
}
func Fn6494(m *base.Module, l0 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var hk, qe, c, bo, bp, hl, iU, e6, ac, iV, bq, iW, e7, e8, du, iX int64
	var iY, qf, qg, qh, dv, qi, qj, L, br, e9, qk, ca, ql, iZ, qm, qn int64
	var i0, qo, qp, i1, qq, qr, qs, n, i2, fa, i3, qt, i4, qu, fb, qv int64
	var i5, bs, T, fc, s, qw, bt, D, G, dw, qx, fd, dx, i6, qy, dy int64
	var qz, qA, fe, i7, i8, qB, E, qC, dz, ff, qD, fg, bu, qE, qF, qG int64
	var dA, i9, dB, d, cb, qH, cc, hm, ja, jb, jc, qI, x, jd, qJ, je int64
	var jf, jg, hn, dC, jh, ji, jj, cd, ce, qK, cf, qL, qM, qN, cg, ho int64
	var qO, jk, jl, h, ch, qP, ad, qQ, ci, qR, o, qS, qT, aI, qU, jm int64
	var qV, qW, qX, qY, ae, jn, dD, jo, fh, bv, dE, hp, dF, qZ, jp, jq int64
	var q0, fi, hq, jr, js, jt, fj, q1, fk, q2, q3, aJ, hr, q4, cj, ju int64
	var ar, q5, q6, ck, q7, fl, jv, jw, jx, jy, q8, q9, bw, jz, jA, dG int64
	var hs, bx, ra, as, jB, dH, rb, jC, fm, rc, rd, U, jD, by, aK, jE int64
	var re, dI, jF, rf, rg, jG, rh, ri, jH, bz, jI, jJ, ht, bA, rj, jK int64
	var rk, rl, rm, aL, jL, rn, hu, bB, ro, jM, rp, rq, fn, fo, cl, jN int64
	var rr, dJ, rs, dK, hv, u, rt, jO, ru, at, hw, hx, rv, bC, jP, k int64
	var y, H, fp, aM, fq, bD, jQ, rw, jR, rx, dL, ry, rz, rA, rB, rC int64
	var rD, rE, jS, rF, rG, jT, rH, rI, rJ, rK, rL, hy, rM, aN, au, dM int64
	var rN, aO, fr, N, rO, rP, jU, rQ, rR, cm, jV, rS, af, fs, rT, rU int64
	var av, jW, dN, cn, dO, ag, dP, co, ft, cp, aP, jX, jY, jZ, j0, j1 int64
	var fu, fv, dQ, dR, fw, dS, rV, j2, p, j3, fx, bE, j4, rW, j5, rX int64
	var dT, rY, rZ, r0, r1, r2, r3, r4, j6, r5, r6, j7, r7, r8, r9, sa int64
	var sb, fy, fz, j8, j9, sc, ka, cq, kb, fA, g, cr, cs, fB, sd, se int64
	var sf, dU, ct, kc, sg, sh, hz, hA, si, kd, hB, sj, aQ, aw, dV, sk int64
	var aR, fC, O, sl, sm, ke, sn, so, cu, kf, sp, ah, fD, sq, sr, q int64
	var ss, kg, bF, kh, ki, st, aS, kj, su, fE, cv, sv, kk, sw, sx, sy int64
	var sz, sA, sB, sC, dW, cw, fF, B, sD, kl, bG, km, kn, hC, bH, sE int64
	var ko, sF, sG, sH, aT, kp, sI, hD, bI, sJ, kq, sK, sL, fG, fH, cx int64
	var sM, fI, fJ, sN, cy, sO, sP, I, dX, C, sQ, sR, j, cz, fK, dY int64
	var fL, aU, aV, sS, dZ, sT, d0, fM, sU, d1, fN, fO, sV, kr, cA, cB int64
	var cC, ks, d2, fP, sW, cD, aW, sX, d3, kt, ku, V, sY, sZ, kv, kw int64
	var s0, W, s1, s2, kx, ky, kz, kA, s3, d4, cE, kB, d5, s4, s5, kC int64
	var s6, fQ, hE, s7, s8, kD, s9, ta, fR, tb, d6, kE, kF, ai, tc, td int64
	var kG, d7, kH, kI, P, hF, kJ, kK, te, Q, tf, tg, kL, th, fS, ti int64
	var tj, tk, tl, tm, tn, d8, to, tp, tq, tr, cF, ts, cG, d9, ea, cH int64
	var fT, kM, bJ, eb, bK, ax, tt, kN, ay, tu, tv, kO, tw, aX, kP, aj int64
	var aY, kQ, aZ, bL, az, kR, i, kS, fU, fV, ec, kT, kU, fW, kV, a0 int64
	var kW, ak, a1, kX, bM, bN, tx, ty, hG, kY, kZ, k0, bO, ed, tz, k1 int64
	var tA, ee, tB, tC, k2, ef, k3, t, bP, tD, aA, tE, tF, k4, tG, cI int64
	var eg, k5, fX, k6, a2, k7, al, a3, k8, tH, k9, tI, tJ, la, tK, tL int64
	var tM, tN, tO, lb, aB, tP, tQ, lc, tR, ld, cJ, le, lf, lg, tS, fY int64
	var hH, hI, hJ, bQ, a4, lh, tT, li, aC, tU, tV, tW, lj, tX, hK, w int64
	var bR, cK, eh, ei, a5, ej, hL, cL, ek, hM, tY, lk, tZ, ll, cM, el int64
	var lm, ln, cN, cO, lo, em, bS, t0, t1, lp, lq, lr, t2, t3, ls, t4 int64
	var lt, lu, t5, t6, hN, en, bT, t7, lv, bU, lw, lx, t8, a6, ly, t9 int64
	var fZ, cP, ua, lz, ub, uc, lA, ud, eo, ue, uf, X, aD, ug, uh, aE int64
	var ui, uj, uk, ep, eq, f0, er, f1, ul, J, es, um, cQ, un, cR, uo int64
	var f2, et, f3, a7, a8, up, eu, uq, ev, f4, ur, ew, f5, f6, us, lB int64
	var cS, cT, cU, lC, ex, f7, ut, a9, f8, cV, bV, uu, uv, uw, ux, ey int64
	var uy, lD, uz, ez, uA, uB, f9, uC, uD, uE, am, ba, uF, uG, aF, uH int64
	var uI, uJ, uK, eA, eB, ga, eC, gb, uL, uM, lE, bW, lF, lG, hO, bX int64
	var uN, lH, uO, uP, uQ, bb, lI, uR, hP, bY, uS, lJ, uT, uU, gc, gd int64
	var cW, lK, bZ, uV, lL, b0, lM, lN, uW, bc, lO, uX, ge, cX, uY, lP int64
	var uZ, u0, R, u1, u2, u3, u4, u5, b1, u6, u7, hQ, eD, u8, lQ, b2 int64
	var lR, lS, hR, b3, u9, lT, va, vb, vc, bd, lU, vd, hS, b4, ve, lV int64
	var vf, vg, gf, gg, cY, lW, gh, gi, gj, eE, lX, lY, vh, vi, vj, eF int64
	var vk, S, lZ, l1, l2, l3, vl, vm, l4, l5, vn, vo, l6, vp, vq, vr int64
	var vs, vt, l7, l8, l9, ma, mb, mc, md, me, mf, hT, mg, e, vu, v int64
	var eG, hU, vv, hV, mh, mi, mj, mk, ml, mm, mn, eH, an, mo, eI, gk int64
	var gl, b5, eJ, hW, eK, vw, mp, mq, vx, gm, hX, mr, ms, mt, vy, vz int64
	var vA, vB, vC, gn, eL, gp, vD, vE, vF, vG, vH, vI, vJ, ao, F, K int64
	var vK, vL, mu, vM, vN, mv, vO, vP, vQ, vR, vS, eM, vT, mw, mx, eN int64
	var gq, Y, gr, eO, gs, hY, cZ, my, vU, c0, gt, gu, c1, gv, hZ, mz int64
	var eP, vV, gw, vW, vX, eQ, vY, gx, vZ, v0, eR, gy, gz, mA, v1, c2 int64
	var mB, v2, mC, c3, v3, v4, v5, v6, f, b6, eS, gA, v7, v8, v9, wa int64
	var mD, wb, mE, mF, mG, wc, gB, wd, we, wf, wg, r, wh, wi, wj, gC int64
	var mH, wk, wl, aG, wm, mI, h0, wn, eT, wo, wp, h1, wq, Z, mJ, wr int64
	var ws, mK, aa, wt, wu, ab, gD, wv, eU, mL, mM, gE, gF, ww, gG, gH int64
	var gI, mN, wx, gJ, gK, gL, mO, wy, wz, mP, eV, gM, gN, gO, gP, mQ int64
	var gQ, be, bf, gR, gS, gT, gU, gV, mR, wA, wB, wC, mS, h2, eW, mT int64
	var mU, eX, wD, gW, wE, mV, h3, mW, wF, wG, mX, gX, wH, mY, mZ, m0 int64
	var m1, m2, m3, wI, wJ, wK, wL, m4, wM, m5, h4, m6, wN, m7, wO, m8 int64
	var wP, m9, wQ, na, wR, nb, wS, nc, wT, nd, wU, ne, nf, ng, nh, wV int64
	var ni, c4, nj, wW, nk, c5, nl, wX, nm, c6, nn, wY, no, c7, np, wZ int64
	var nq, c8, nr, w0, ns, c9, nt, w1, nu, da, nv, w2, nw, db, nx, w3 int64
	var ny, dc, nz, w4, nA, dd, nB, w5, nC, de, nD, w6, nE, df, nF, w7 int64
	var nG, dg, nH, w8, nI, dh, nJ, w9, nK, di, nL, xa, nM, dj, nN, xb int64
	var nO, dk, nP, xc, nQ, dl, h5, xd, dm int64
	var gY, xe, h6, xf, xg, nR, xh, nS, xi, xj, xk, nT, xl, xm, nU, xn int32
	var nV, gZ, nW, nX, xo, xp, xq, xr, xs, nY, nZ, xt, xu, xv, xw, xx int32
	var xy, xz, xA, xB, xC, xD, xE, xF, n0, xG, xH, xI, xJ, xK, xL, xM int32
	var xN, n1, xO, xP, xQ, xR, xS, xT, xU, xV, xW, xX, xY, xZ, x0, x1 int32
	var b7, h7, x2, x3, g0, bg, x4, x5, n2, n3, x6, x7, x8, x9, h8, ya int32
	var yb, yc, yd, n4, n5, ye, eY, yf, yg, yh, n6, n7, h9, g1, yi, yj int32
	var yk, yl, ym, n8, yn, yo, yp, ia, n9, oa, yq, yr, ob, ib, oc, b8 int32
	var ys, od, oe, of, og, ic, oh, yt, oi, yu, yv, yw, oj, ok, ol, yx int32
	var yy, yz, yA, yB, om, id, on, oo, yC, ap, op, yD, oq, or, g2, yE int32
	var g3, ie, yF, os, yG, yH, yI, ot, ou, ov, yJ, yK, yL, ow, yM, ox int32
	var dn, do, b9, dp, yN, yO, yP, yQ, yR, yS, yT, yU, yV, yW, oy, ig int32
	var oz, oA, oB, yX, yY, oC, yZ, y0, y1, ih, oD, oE, y2, y3, oF, g4 int32
	var ii, g5, ij, y4, y5, y6, oG, y7, y8, y9, ik, oH, oI, za, oJ, zb int32
	var zc, zd, oK, oL, oM, il, ze, zf, zg, im, in, oN, oO, zh, oP, oQ int32
	var zi, zj, zk, zl, io, zm, zn, zo, zp, oR, oS, zq, zr, oT, oU, ip int32
	var oV, zs, zt, oW, oX, zu, dq, g6, g7, bh, zv, oY, eZ, zw, aH, zx int32
	var oZ, zy, z, bi, l, zz, zA, bj, zB, bk, zC, A, zD, zE, zF, zG int32
	var iq, dr, g8, zH, o0, g9, zI, ir, ds, ha, hb, bl, zJ, o1, e0, zK int32
	var o2, bm, zL, zM, o3, o4, zN, is, o5, hc, zO, zP, zQ, o6, o7, o8 int32
	var zR, zS, zT, o9, pa, it, pb, pc, aq, zU, zV, hd, zW, iu, dt, he int32
	var hf, bn, zX, pd, e1, zY, pe, iv, hg, pf, zZ, pg, z0, z1, ph, pi int32
	var pj, pk, pl, pm, pn, iw, ix, hh, iy, iz, e2, z2, z3, z4, po, pp int32
	var z5, z6, iA, iB, z7, z8, z9, Aa, Ab, Ac, Ad, Ae, Af, Ag, Ah, Ai int32
	var iC, Aj, e3, Ak, Al, pq, Am, An, Ao, Ap, pr, Aq, Ar, ps, As, At int32
	var Au, iD, pt, pu, Av, e4, pv, pw, px, py, Aw, Ax, Ay, iE, Az, AA int32
	var AB, AC, pz, pA, pB, iF, AD, AE, AF, iG, iH, pC, pD, AG, pE, pF int32
	var AH, AI, AJ, AK, AL, AM, pG, iI, iJ, pH, pI, pJ, AN, AO, AP, iK int32
	var AQ, AR, pK, pL, e5, AS, AT, AU, pM, AV, AW, AX, iL, pN, pO, AY int32
	var AZ, A0, A1, A2, A3, pP, A4, pQ, A5, A6, pR, A7, A8, A9, iM, pS int32
	var pT, Ba, iN, pU, Bb, pV, Bc, hi, Bd, Be, Bf, pW, Bg, Bh, Bi, Bj int32
	var pX, Bk, Bl, Bm, iO, pY, pZ, Bn, Bo, Bp, Bq, iP, p0, Br, Bs, Bt int32
	var Bu, Bv, Bw, Bx, By, Bz, BA, BB, BC, BD, BE, BF, p1, p2, p3, BG int32
	var BH, BI, p4, BJ, BK, BL, p5, BM, iQ, iR, BN, p6, p7, BO, iS, hj int32
	var BP, BQ, BR, BS, BT, BU, BV, BW, p8, BX, BY, BZ, p9, B0, B1, B2 int32
	var B3, B4, B5, qa, B6, B7, B8, B9, Ca, Cb, Cc, Cd, Ce, Cf, Cg, qb int32
	var Ch, qc, Ci, Cj, Ck, Cl, Cm, Cn, Co, Cp, Cq, Cr, Cs, Ct, Cu, Cv int32
	var Cw, Cx, Cy, Cz, qd, iT, CA, CB, CC, CD, CE, CF, CG int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = qx, qA, qN, qO, qY, q3, q7, re, rh, rB, rD, rL, rU, r1, r3, sb
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = se, sh, si, sr, sA, sC, sN, s5, tl, tn, to, tq, tr, tM, tO, tT
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = tY, t1, uv, uA, uB, uK, u2, vu, vB, vC, vG, vH, vI, vT, vY, v3
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = we, wf, wp, wu, wA, wC, wE, wM, xx, xC, xU, xX, xZ, x4, x8, yd
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ye, yf, yi, yo, yq, yx, yB, yJ, yP, yR, yW, y0, y2, y8, za, zb
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = zc, ze, zf, zg, zk, zm, zo, zZ, z2, z7, Af, Ah, Am, At, Av, Aw
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = AA, AD, AE, AF, AH, AJ, AM, AN, AR, AW, AY, A8, Ba, Bb, Bc, Bg
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Bl, Bn, By, BA, BH, BP, BS, BU, BV, B1, B3, Cj, Cm, Cp, Cx, CA
	_, _ = CB, CF
	hk = 0
	gY = 0
	qe = m.G0
	c = qe - 848
	m.G0 = c
	if guarded && uint64(l0+1152) >= m.MaxMem || !guarded && uint64(l0+1152)|(m.MemSize.Load()-uint64(l0+1152+8)) >= 1<<48 {
		panic(oob{})
	}
	bo = *(*int64)(unsafe.Add(a, uint64(l0+1152)))
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+848)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+840)) = hk
	if guarded && uint64(l0+48) >= m.MaxMem || !guarded && uint64(l0+48)|(m.MemSize.Load()-uint64(l0+48+8)) >= 1<<48 {
		panic(oob{})
	}
	bp = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if guarded && uint64(bp+4) >= m.MaxMem || !guarded && uint64(bp+4)|(m.MemSize.Load()-uint64(bp+4+4)) >= 1<<48 {
		panic(oob{})
	}
	xe = *(*int32)(unsafe.Add(a, uint64(bp+4)))
	if xe == 50331648 {
		goto aH
	}
	if !guarded && uint64(bp+40)|(m.MemSize.Load()-uint64(bp+40+4)) >= 1<<48 {
		panic(oob{})
	}
	h6 = *(*int32)(unsafe.Add(a, uint64(bp+40)))
	if h6&268435456 != 0 {
		goto aI
	}
	if h6&134217728 != 0 {
		goto aJ
	}
	hl = 12
aK:
	if h6&33554432 != 0 {
		goto aL
	}
	iU = hl - 4
aM:
	e6 = iU
B:
	ac = 0
	*(*int64)(unsafe.Add(a, uint64(c)+832)) = ac
	*(*int64)(unsafe.Add(a, uint64(c)+824)) = ac
	*(*int64)(unsafe.Add(a, uint64(c)+816)) = ac
	*(*int64)(unsafe.Add(a, uint64(c)+808)) = ac
	*(*int64)(unsafe.Add(a, uint64(c)+800)) = ac
	*(*int64)(unsafe.Add(a, uint64(c)+792)) = ac
	*(*int64)(unsafe.Add(a, uint64(c)+784)) = ac
	*(*int64)(unsafe.Add(a, uint64(c)+776)) = ac
	*(*int64)(unsafe.Add(a, uint64(c)+768)) = ac
	*(*int64)(unsafe.Add(a, uint64(c)+760)) = ac
	*(*int32)(unsafe.Add(a, uint64(c)+756)) = 0
	iV = c + 736
	*(*int64)(unsafe.Add(a, uint64(c)+744)) = iV
	*(*int64)(unsafe.Add(a, uint64(c)+736)) = iV
	bq = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	iW = c + 720
	*(*int64)(unsafe.Add(a, uint64(c)+728)) = iW
	*(*int64)(unsafe.Add(a, uint64(c)+720)) = iW
	if guarded && uint64(bq+4) >= m.MaxMem || !guarded && uint64(bq+4)|(m.MemSize.Load()-uint64(bq+4+4)) >= 1<<48 {
		panic(oob{})
	}
	xf = *(*int32)(unsafe.Add(a, uint64(bq+4)))
	if xf != 50331648 {
		goto aN
	}
aO:
	nR = 0
aP:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	xh = int32(*(*uint8)(unsafe.Add(a, uint64(l0))))
	if xh&8 != 0 {
		goto aQ
	}
aR:
	qr = *(*int64)(unsafe.Add(a, uint64(l0+96)))
	if qr != 0 {
		goto aS
	}
	h5 = 16
	*(*int64)(unsafe.Add(a, uint64(c+h5))) = 397731
	*(*int32)(unsafe.Add(a, uint64(c)+8)) = 433
	*(*int64)(unsafe.Add(a, uint64(c))) = 397714
	xd = m.G0
	dm = xd - h5
	m.G0 = dm
	if guarded && uint64(dm) >= m.MaxMem || !guarded && uint64(dm)|(m.MemSize.Load()-uint64(dm+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dm)+8)) = c
	m.StepsLeft = b - 1
	Fn1592(m, 397685, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = dm + h5
	m.StepsLeft = b - 1
	Fn424(m, 397763, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	e6 = 8
	goto B
aI:
	e6 = 16
	goto B
aJ:
	hl = 14
	goto aK
aL:
	iU = hl
	goto aM
aN:
	if !guarded && uint64(bq+40)|(m.MemSize.Load()-uint64(bq+40+4)) >= 1<<48 {
		panic(oob{})
	}
	xg = *(*int32)(unsafe.Add(a, uint64(bq+40)))
	if xg&402653184 != 0 {
		nR = 4
		goto aP
	}
	goto aO
aQ:
	e7 = l0 + 264
	e8 = m.G1
	du = e8 + 1032
	if guarded && uint64(du) >= m.MaxMem || !guarded && uint64(du)|(m.MemSize.Load()-uint64(du+2)) >= 1<<48 {
		panic(oob{})
	}
	nS = int32(*(*uint16)(unsafe.Add(a, uint64(du))))
	xi = nS | 8
	*(*uint16)(unsafe.Add(a, uint64(du))) = uint16(xi)
	if !guarded && uint64(e8+1824)|(m.MemSize.Load()-uint64(e8+1824+8)) >= 1<<48 {
		panic(oob{})
	}
	iX = *(*int64)(unsafe.Add(a, uint64(e8+1824)))
	if iX != 0 {
		goto aT
	}
aU:
	iY = 0
	qf = m.G1
	qg = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(e7))), base.Ui64(iY), base.Ui64(qf)))
	if qg != iY {
		goto aV
	}
aW:
	qh = m.G1
	dv = qh + 1032
	if guarded && uint64(dv) >= m.MaxMem || !guarded && uint64(dv)|(m.MemSize.Load()-uint64(dv+2)) >= 1<<48 {
		panic(oob{})
	}
	xj = int32(*(*uint16)(unsafe.Add(a, uint64(dv))))
	xk = xj&65527 | int32(uint32(nS)>>3)&1<<3&8
	*(*uint16)(unsafe.Add(a, uint64(dv))) = uint16(xk)
	nT = *(*int32)(unsafe.Add(a, uint64(l0+1016)))
	qi = *(*int64)(unsafe.Add(a, uint64(l0+848)))
	qj = m.G0
	L = qj - 32
	m.G0 = L
	xl = int32(*(*uint8)(unsafe.Add(a, uint64(l0))))
	if xl&2 != 0 {
		goto h
	}
	br = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	e9 = *(*int64)(unsafe.Add(a, uint64(l0+984)))
	if guarded && uint64(e9+56) >= m.MaxMem || !guarded && uint64(e9+56)|(m.MemSize.Load()-uint64(e9+56+8)) >= 1<<48 {
		panic(oob{})
	}
	qk = *(*int64)(unsafe.Add(a, uint64(e9+56)))
	xm = *(*int32)(unsafe.Add(a, uint64(l0+992)))
	m.StepsLeft = b - 1
	nU = Fn8771(m, qk+112, xm)
	a = m.M
	b = m.StepsLeft
	if nU != 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	xn = Fn1486(m, l0+264)
	a = m.M
	b = m.StepsLeft
	if xn == 0 {
		goto aY
	}
	ca = *(*int64)(unsafe.Add(a, uint64(l0+40)))
	if guarded && uint64(ca) >= m.MaxMem || !guarded && uint64(ca)|(m.MemSize.Load()-uint64(ca+8)) >= 1<<48 {
		panic(oob{})
	}
	ql = *(*int64)(unsafe.Add(a, uint64(ca)))
	if ql&4 == 0 {
		goto aZ
	}
a0:
	m.StepsLeft = b - 1
	Fn4985(m, ca)
	a = m.M
	b = m.StepsLeft
a1:
	nV = 24
	gZ = 16711935
	nW = 8
	if guarded && uint64(br+24) >= m.MaxMem || !guarded && uint64(br+24)|(m.MemSize.Load()-uint64(br+24+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(br+24))) = base.I32_rotr(nT, nV)&gZ | base.I32_rotr(nT&gZ, nW)
	nX = base.I32_wrap_i64(qi)
	if !guarded && uint64(br+28)|(m.MemSize.Load()-uint64(br+28+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(br+28))) = base.I32_rotr(nX&gZ, nW) | base.I32_rotr(nX, nV)&gZ
	m.StepsLeft = b - 1
	xo = Fn6519(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	if xo != 0 {
		goto h
	}
	i0 = l0 + 56
	m.StepsLeft = b - 1
	Fn1544(m, i0)
	a = m.M
	b = m.StepsLeft
	qo = *(*int64)(unsafe.Add(a, uint64(l0)))
	*(*int64)(unsafe.Add(a, uint64(l0))) = qo & -9
	xp = 0
	*(*uint8)(unsafe.Add(a, uint64(i0))) = uint8(xp)
h:
	m.G0 = L + 32
	qp = 0
	i1 = m.G1
	qq = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(e7))), base.Ui64(i1), base.Ui64(qp)))
	if qq != i1 {
		goto a2
	}
a3:
	goto aR
aT:
	m.StepsLeft = b - 1
	Fn8314(m, iX, 1)
	a = m.M
	b = m.StepsLeft
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn1489(m, e7)
	a = m.M
	b = m.StepsLeft
	goto aW
aY:
	if guarded && uint64(L+16) >= m.MaxMem || !guarded && uint64(L+16)|(m.MemSize.Load()-uint64(L+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(L+16))) = 399590
	if guarded && uint64(L) >= m.MaxMem || !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(L)+8)) = 1881
	*(*int64)(unsafe.Add(a, uint64(L))) = 399309
	m.StepsLeft = b - 1
	Fn1568(m, 399280, L)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn424(m, 399362, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	m.StepsLeft = b - 1
	Fn6516(m, l0, nU)
	a = m.M
	b = m.StepsLeft
	goto h
aZ:
	iZ = 4
	qm = 0
	qn = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(ca))), base.Ui64(iZ)))
	if qn&iZ == qm {
		goto a1
	}
	goto a0
a2:
	m.StepsLeft = b - 1
	Fn1492(m, e7)
	a = m.M
	b = m.StepsLeft
	goto a3
aS:
	qs = *(*int64)(unsafe.Add(a, uint64(l0+104)))
	if qs == 0 {
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint64(c+672))) = 397731
	*(*int32)(unsafe.Add(a, uint64(c)+664)) = 434
	*(*int64)(unsafe.Add(a, uint64(c)+656)) = 397714
	nP = c + 656
	xc = m.G0
	nQ = 16
	dl = xc - nQ
	m.G0 = dl
	if guarded && uint64(dl) >= m.MaxMem || !guarded && uint64(dl)|(m.MemSize.Load()-uint64(dl+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dl)+8)) = nP
	m.StepsLeft = b - 1
	Fn1592(m, 397685, nP)
	a = m.M
	b = m.StepsLeft
	m.G0 = dl + nQ
	m.StepsLeft = b - 1
	Fn424(m, 397763, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	n = l0 + 56
	xq = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint64(n))), base.Ui32(int32(0)), base.Ui32(int32(255))))
	if xq != 0 {
		goto a5
	}
a6:
	i2 = *(*int64)(unsafe.Add(a, uint64(l0)))
	*(*int64)(unsafe.Add(a, uint64(l0))) = i2 | 512
	if i2&256 != 0 {
		goto a7
	}
a8:
	n1 = 0
	*(*uint8)(unsafe.Add(a, uint64(n))) = uint8(n1)
	d = *(*int64)(unsafe.Add(a, uint64(l0+96)))
	xO = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint64(n))), base.Ui32(n1), base.Ui32(int32(255))))
	if xO != 0 {
		goto a9
	}
ba:
	*(*int64)(unsafe.Add(a, uint64(l0+888))) = 0
	cb = d + 12
	if guarded && uint64(cb) >= m.MaxMem || !guarded && uint64(cb)|(m.MemSize.Load()-uint64(cb+4)) >= 1<<48 {
		panic(oob{})
	}
	xP = *(*int32)(unsafe.Add(a, uint64(cb)))
	if xP == 0 {
		goto bb
	}
	*(*int64)(unsafe.Add(a, uint64(c+640))) = 397731
	*(*int32)(unsafe.Add(a, uint64(c)+632)) = 467
	*(*int64)(unsafe.Add(a, uint64(c)+624)) = 397714
	nN = c + 624
	xb = m.G0
	nO = 16
	dk = xb - nO
	m.G0 = dk
	if guarded && uint64(dk) >= m.MaxMem || !guarded && uint64(dk)|(m.MemSize.Load()-uint64(dk+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dk)+8)) = nN
	m.StepsLeft = b - 1
	Fn1592(m, 397685, nN)
	a = m.M
	b = m.StepsLeft
	m.G0 = dk + nO
	m.StepsLeft = b - 1
	Fn424(m, 397763, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	m.StepsLeft = b - 1
	Fn1562(m, n)
	a = m.M
	b = m.StepsLeft
	goto a6
a7:
	fa = l0 + 240
	i3 = c + 704
	qt = m.G1
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint64(c)+712)) = i3
	*(*int64)(unsafe.Add(a, uint64(c)+696)) = 751
	*(*int64)(unsafe.Add(a, uint64(c)+688)) = qt
	*(*int64)(unsafe.Add(a, uint64(c)+680)) = 0
	*(*int64)(unsafe.Add(a, uint64(c)+704)) = i3
	i4 = c + 680
	xr = *(*int32)(unsafe.Add(a, uint64(i4)))
	*(*int32)(unsafe.Add(a, uint64(i4))) = xr & -2
	m.StepsLeft = b - 1
	qu = Fn1533(m, fa)
	a = m.M
	b = m.StepsLeft
	fb = c + 704
	qv = *(*int64)(unsafe.Add(a, uint64(fb)))
	if qv == fb {
		goto bd
	}
be:
	fc = m.G1
	if guarded && uint64(fc+24) >= m.MaxMem || !guarded && uint64(fc+24)|(m.MemSize.Load()-uint64(fc+24+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(fc+24))) = 2
	m.StepsLeft = b - 1
	Fn1536(m, fa, qu)
	a = m.M
	b = m.StepsLeft
	nY = 0
	*(*uint8)(unsafe.Add(a, uint64(n))) = uint8(nY)
	s = m.G1
	if guarded && uint64(s+24) >= m.MaxMem || !guarded && uint64(s+24)|(m.MemSize.Load()-uint64(s+24+4)) >= 1<<48 {
		panic(oob{})
	}
	nZ = *(*int32)(unsafe.Add(a, uint64(s+24)))
	if nZ == nY {
		goto i
	}
	if !guarded && uint64(s+44)|(m.MemSize.Load()-uint64(s+44+1)) >= 1<<48 {
		panic(oob{})
	}
	xt = int32(*(*uint8)(unsafe.Add(a, uint64(s+44))))
	if xt&32 != 0 {
		goto bf
	}
	n0 = nZ
bg:
	if n0&4096 == 0 {
		goto C
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[27]) {
		panic(oob{})
	}
	xG = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if xG != 0 {
		goto C
	}
	xH = 1
	*(*uint8)(unsafe.Add(a, _consts[28])) = uint8(xH)
	i7 = 0
	m.StepsLeft = b - 1
	Fn427(m, 165685, 7596, i7, i7)
	a = m.M
	b = m.StepsLeft
C:
	if !guarded && uint64(s+1824)|(m.MemSize.Load()-uint64(s+1824+8)) >= 1<<48 {
		panic(oob{})
	}
	i8 = *(*int64)(unsafe.Add(a, uint64(s+1824)))
	if i8 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn8314(m, i8, 1)
	a = m.M
	b = m.StepsLeft
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1106(m, 0)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+8)) >= 1<<48 {
		panic(oob{})
	}
	qB = *(*int64)(unsafe.Add(a, uint64(s)))
	if qB&16 != 0 {
		goto i
	}
	if !guarded && uint64(s+44)|(m.MemSize.Load()-uint64(s+44+1)) >= 1<<48 {
		panic(oob{})
	}
	xI = int32(*(*uint8)(unsafe.Add(a, uint64(s+44))))
	if xI&32 != 0 {
		goto bh
	}
bi:
	xM = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint64(n))), base.Ui32(int32(0)), base.Ui32(int32(255))))
	if xM != 0 {
		goto bj
	}
bk:
	fg = m.G1
	if guarded && uint64(fg+24) >= m.MaxMem || !guarded && uint64(fg+24)|(m.MemSize.Load()-uint64(fg+24+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(fg+24))) = 0
	bu = c + 704
	qE = *(*int64)(unsafe.Add(a, uint64(bu)))
	if bu == qE {
		goto bl
	}
bm:
	m.StepsLeft = b - 1
	qG = Fn1533(m, fa)
	a = m.M
	b = m.StepsLeft
	dA = *(*int64)(unsafe.Add(a, uint64(bu)))
	i9 = c + 712
	dB = *(*int64)(unsafe.Add(a, uint64(i9)))
	if guarded && uint64(dA+8) >= m.MaxMem || !guarded && uint64(dA+8)|(m.MemSize.Load()-uint64(dA+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dA+8))) = dB
	if guarded && uint64(dB) >= m.MaxMem || !guarded && uint64(dB)|(m.MemSize.Load()-uint64(dB+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dB))) = dA
	*(*int64)(unsafe.Add(a, uint64(bu))) = bu
	*(*int64)(unsafe.Add(a, uint64(i9))) = bu
	m.StepsLeft = b - 1
	Fn1536(m, fa, qG)
	a = m.M
	b = m.StepsLeft
bn:
	xN = int32(*(*uint8)(unsafe.Add(a, uint64(l0)+1)))
	if xN&1 != 0 {
		goto bc
	}
	goto a8
bd:
	i5 = l0 + 248
	bs = i5
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(bs) >= m.MaxMem || !guarded && uint64(bs)|(m.MemSize.Load()-uint64(bs+8)) >= 1<<48 {
		panic(oob{})
	}
	T = *(*int64)(unsafe.Add(a, uint64(bs)))
	if i5 != T {
		goto bp
	}
bq:
	if guarded && uint64(T+8) >= m.MaxMem || !guarded && uint64(T+8)|(m.MemSize.Load()-uint64(T+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(T+8))) = fb
	*(*int64)(unsafe.Add(a, uint64(c+712))) = bs
	*(*int64)(unsafe.Add(a, uint64(c+704))) = T
	*(*int64)(unsafe.Add(a, uint64(bs))) = fb
	goto be
bp:
	if guarded && uint64(T-24) >= m.MaxMem || !guarded && uint64(T-24)|(m.MemSize.Load()-uint64(T-24+1)) >= 1<<48 {
		panic(oob{})
	}
	xs = int32(*(*uint8)(unsafe.Add(a, uint64(T-24))))
	if xs&16 != 0 {
		bs = T
		goto bo
	}
	goto bq
bf:
	qw = m.G0
	bt = qw - 16
	m.G0 = bt
	m.StepsLeft = b - 1
	D = Fn916(m, s)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(D+128) >= m.MaxMem || !guarded && uint64(D+128)|(m.MemSize.Load()-uint64(D+128+2)) >= 1<<48 {
		panic(oob{})
	}
	xu = int32(*(*uint16)(unsafe.Add(a, uint64(D+128))))
	if xu&456 != 0 {
		goto d
	}
	if guarded && uint64(D+96) >= m.MaxMem || !guarded && uint64(D+96)|(m.MemSize.Load()-uint64(D+96+8)) >= 1<<48 {
		panic(oob{})
	}
	G = *(*int64)(unsafe.Add(a, uint64(D+96)))
	dw = D + 60
	if guarded && uint64(dw) >= m.MaxMem || !guarded && uint64(dw)|(m.MemSize.Load()-uint64(dw+4)) >= 1<<48 {
		panic(oob{})
	}
	xv = *(*int32)(unsafe.Add(a, uint64(dw)))
	if xv != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint64(dw))) = 1
	m.StepsLeft = b - 1
	Fn1534(m, G)
	a = m.M
	b = m.StepsLeft
	xw = int32(*(*uint16)(unsafe.Add(a, uint64(D+128))))
	if xw&456 != 0 {
		goto br
	}
	dx = G + 36
	if guarded && uint64(dx) >= m.MaxMem || !guarded && uint64(dx)|(m.MemSize.Load()-uint64(dx+4)) >= 1<<48 {
		panic(oob{})
	}
	xA = *(*int32)(unsafe.Add(a, uint64(dx)))
	*(*int32)(unsafe.Add(a, uint64(dx))) = xA - 1
	m.StepsLeft = b - 1
	xB = Fn723(m, G, bt+8)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(bt) >= m.MaxMem || !guarded && uint64(bt)|(m.MemSize.Load()-uint64(bt+16)) >= 1<<48 {
		panic(oob{})
	}
	i6 = *(*int64)(unsafe.Add(a, uint64(bt)+8))
	if i6 != 0 {
		goto bs
	}
bt:
	if xB != 0 {
		goto bu
	}
bv:
	qA = 0
	if guarded && uint64(G) >= m.MaxMem || !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+2)) >= 1<<48 {
		panic(oob{})
	}
	xC = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(G)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[29]) {
		panic(oob{})
	}
	xD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[8]))))
	if xD != 0 {
		goto bw
	}
bx:
	fe = m.G3
	if guarded && uint64(fe) >= m.MaxMem || !guarded && uint64(fe)|(m.MemSize.Load()-uint64(fe+4)) >= 1<<48 {
		panic(oob{})
	}
	xE = *(*int32)(unsafe.Add(a, uint64(fe)))
	if xE != 0 {
		goto by
	}
	m.G2 = 1
d:
	m.G0 = bt + 16
	xF = *(*int32)(unsafe.Add(a, uint64(s+24)))
	n0 = xF
	goto bg
br:
	qx = 0
	if guarded && uint64(G) >= m.MaxMem || !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+2)) >= 1<<48 {
		panic(oob{})
	}
	xx = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(G)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[29]) {
		panic(oob{})
	}
	xy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[8]))))
	if xy != 0 {
		goto bz
	}
bA:
	fd = m.G3
	if guarded && uint64(fd) >= m.MaxMem || !guarded && uint64(fd)|(m.MemSize.Load()-uint64(fd+4)) >= 1<<48 {
		panic(oob{})
	}
	xz = *(*int32)(unsafe.Add(a, uint64(fd)))
	if xz != 0 {
		goto bB
	}
	m.G2 = 1
	goto d
bz:
	m.StepsLeft = b - 1
	Fn227(m, G)
	a = m.M
	b = m.StepsLeft
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
	goto d
bs:
	m.StepsLeft = b - 1
	Fn1059(m, i6)
	a = m.M
	b = m.StepsLeft
	goto bt
bu:
	if guarded && uint64(D+32) >= m.MaxMem || !guarded && uint64(D+32)|(m.MemSize.Load()-uint64(D+32+8)) >= 1<<48 {
		panic(oob{})
	}
	qy = *(*int64)(unsafe.Add(a, uint64(D+32)))
	dy = qy + 232
	if guarded && uint64(dy) >= m.MaxMem || !guarded && uint64(dy)|(m.MemSize.Load()-uint64(dy+8)) >= 1<<48 {
		panic(oob{})
	}
	qz = *(*int64)(unsafe.Add(a, uint64(dy)))
	*(*int64)(unsafe.Add(a, uint64(dy))) = qz + 1
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn227(m, G)
	a = m.M
	b = m.StepsLeft
	goto bx
by:
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
	goto d
bh:
	m.StepsLeft = b - 1
	E = Fn916(m, s)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(E+60) >= m.MaxMem || !guarded && uint64(E+60)|(m.MemSize.Load()-uint64(E+60+4)) >= 1<<48 {
		panic(oob{})
	}
	xJ = *(*int32)(unsafe.Add(a, uint64(E+60)))
	if xJ != 0 {
		goto bC
	}
bD:
	goto bi
bC:
	if !guarded && uint64(E+128)|(m.MemSize.Load()-uint64(E+128+2)) >= 1<<48 {
		panic(oob{})
	}
	xK = int32(*(*uint16)(unsafe.Add(a, uint64(E+128))))
	if xK&456 == 0 {
		goto bE
	}
bF:
	ff = *(*int64)(unsafe.Add(a, uint64(E+88)))
	if guarded && uint64(ff+248) >= m.MaxMem || !guarded && uint64(ff+248)|(m.MemSize.Load()-uint64(ff+248+8)) >= 1<<48 {
		panic(oob{})
	}
	qD = *(*int64)(unsafe.Add(a, uint64(ff+248)))
	*(*int32)(unsafe.Add(a, uint64(E+60))) = 0
	if guarded && uint64(E+40) >= m.MaxMem || !guarded && uint64(E+40)|(m.MemSize.Load()-uint64(E+40+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(E+40))) = qD
	goto bD
bE:
	qC = *(*int64)(unsafe.Add(a, uint64(E+96)))
	dz = qC + 36
	if guarded && uint64(dz) >= m.MaxMem || !guarded && uint64(dz)|(m.MemSize.Load()-uint64(dz+4)) >= 1<<48 {
		panic(oob{})
	}
	xL = *(*int32)(unsafe.Add(a, uint64(dz)))
	*(*int32)(unsafe.Add(a, uint64(dz))) = xL + 1
	goto bF
bj:
	m.StepsLeft = b - 1
	Fn1562(m, n)
	a = m.M
	b = m.StepsLeft
	goto bk
bl:
	qF = *(*int64)(unsafe.Add(a, uint64(c+712)))
	if bu == qF {
		goto bn
	}
	goto bm
a9:
	m.StepsLeft = b - 1
	Fn1562(m, n)
	a = m.M
	b = m.StepsLeft
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint64(cb))) = 1
	if !guarded && uint64(d+88)|(m.MemSize.Load()-uint64(d+88+8)) >= 1<<48 {
		panic(oob{})
	}
	qH = *(*int64)(unsafe.Add(a, uint64(d+88)))
	if !guarded && m.MemSize.Load() < uint64(_consts[30]) {
		panic(oob{})
	}
	cc = *(*int64)(unsafe.Add(a, _consts[6]))
	if !guarded && uint64(d+104)|(m.MemSize.Load()-uint64(d+104+8)) >= 1<<48 {
		panic(oob{})
	}
	hm = *(*int64)(unsafe.Add(a, uint64(d+104)))
	ja = 96
	jb = *(*int64)(unsafe.Add(a, uint64(d+ja)))
	jc = 0
	qI = m.G0
	x = qI - 48
	m.G0 = x
	if guarded && uint64(x) >= m.MaxMem || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(x)+24)) = 751
	*(*int64)(unsafe.Add(a, uint64(x)+8)) = jc
	jd = x + 32
	if !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(x)+40)) = jd
	*(*int64)(unsafe.Add(a, uint64(x)+32)) = jd
	qJ = m.G1
	*(*int64)(unsafe.Add(a, uint64(x)+16)) = qJ
	je = l0 + ja
	jf = *(*int64)(unsafe.Add(a, uint64(je)))
	if jf == jc {
		goto D
	}
	jg = l0 + 56
	hn = l0 + 192
	dC = jf
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1389(m, hn, x+8, 2)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(dC+136) >= m.MaxMem || !guarded && uint64(dC+136)|(m.MemSize.Load()-uint64(dC+136+4)) >= 1<<48 {
		panic(oob{})
	}
	xQ = *(*int32)(unsafe.Add(a, uint64(dC+136)))
	if xQ == 0 {
		goto bH
	}
	xR = 0
	*(*uint8)(unsafe.Add(a, uint64(jg))) = uint8(xR)
	m.StepsLeft = b - 1
	Fn1085(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1390(m, hn, x+8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1544(m, jg)
	a = m.M
	b = m.StepsLeft
	jh = *(*int64)(unsafe.Add(a, uint64(je)))
	if jh != 0 {
		dC = jh
		goto bG
	}
D:
	m.G0 = x + 48
	*(*int32)(unsafe.Add(a, uint64(cb))) = 2
	if !guarded && uint64(d+140)|(m.MemSize.Load()-uint64(d+140+4)) >= 1<<48 {
		panic(oob{})
	}
	xS = *(*int32)(unsafe.Add(a, uint64(d+140)))
	xT = *(*int32)(unsafe.Add(a, uint64(l0+1056)))
	if xS <= xT {
		goto bI
	}
	*(*int64)(unsafe.Add(a, uint64(c+48))) = 397731
	*(*int32)(unsafe.Add(a, uint64(c)+40)) = 487
	*(*int64)(unsafe.Add(a, uint64(c)+32)) = 397714
	nL = c + 32
	xa = m.G0
	nM = 16
	dj = xa - nM
	m.G0 = dj
	if guarded && uint64(dj) >= m.MaxMem || !guarded && uint64(dj)|(m.MemSize.Load()-uint64(dj+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dj)+8)) = nL
	m.StepsLeft = b - 1
	Fn1592(m, 397685, nL)
	a = m.M
	b = m.StepsLeft
	m.G0 = dj + nM
	m.StepsLeft = b - 1
	Fn424(m, 397763, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	m.StepsLeft = b - 1
	Fn1390(m, hn, x+8)
	a = m.M
	b = m.StepsLeft
	goto D
bI:
	ji = d + 32
	jj = *(*int64)(unsafe.Add(a, uint64(ji)))
	if jj != 0 {
		goto bJ
	}
bK:
	jl = l0 + 56
	x1 = 0
	*(*uint8)(unsafe.Add(a, uint64(jl))) = uint8(x1)
	h = l0 + 1004
	m.StepsLeft = b - 1
	Fn1532(m, h)
	a = m.M
	b = m.StepsLeft
	ch = *(*int64)(unsafe.Add(a, uint64(l0+112)))
	if ch == 0 {
		goto j
	}
	if guarded && uint64(ch+160) >= m.MaxMem || !guarded && uint64(ch+160)|(m.MemSize.Load()-uint64(ch+160+8)) >= 1<<48 {
		panic(oob{})
	}
	qP = *(*int64)(unsafe.Add(a, uint64(ch+160)))
	ad = ch
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(ad+152) >= m.MaxMem || !guarded && uint64(ad+152)|(m.MemSize.Load()-uint64(ad+152+8)) >= 1<<48 {
		panic(oob{})
	}
	qQ = *(*int64)(unsafe.Add(a, uint64(ad+152)))
	b7 = 1
	if guarded && uint64(ad+56) >= m.MaxMem || !guarded && uint64(ad+56)|(m.MemSize.Load()-uint64(ad+56+8)) >= 1<<48 {
		panic(oob{})
	}
	ci = *(*int64)(unsafe.Add(a, uint64(ad+56)))
	if ci == 0 {
		bg = b7
		goto a
	}
	if guarded && uint64(ci+88) >= m.MaxMem || !guarded && uint64(ci+88)|(m.MemSize.Load()-uint64(ci+88+8)) >= 1<<48 {
		panic(oob{})
	}
	qR = *(*int64)(unsafe.Add(a, uint64(ci+88)))
	o = ci
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(o+80) >= m.MaxMem || !guarded && uint64(o+80)|(m.MemSize.Load()-uint64(o+80+8)) >= 1<<48 {
		panic(oob{})
	}
	qS = *(*int64)(unsafe.Add(a, uint64(o+80)))
	if guarded && uint64(o+40) >= m.MaxMem || !guarded && uint64(o+40)|(m.MemSize.Load()-uint64(o+40+8)) >= 1<<48 {
		panic(oob{})
	}
	qT = *(*int64)(unsafe.Add(a, uint64(o+40)))
	if qT != 0 {
		bg = b7
		goto a
	}
	if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+8)) >= 1<<48 {
		panic(oob{})
	}
	aI = *(*int64)(unsafe.Add(a, uint64(o)))
	if guarded && uint64(aI) >= m.MaxMem || !guarded && uint64(aI)|(m.MemSize.Load()-uint64(aI+8)) >= 1<<48 {
		panic(oob{})
	}
	qU = *(*int64)(unsafe.Add(a, uint64(aI)))
	if qU&4 != 0 {
		bg = b7
		goto a
	}
	jm = 4
	qV = 0
	qW = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(aI))), base.Ui64(jm)))
	if qW&jm != qV {
		bg = b7
		goto a
	}
	qX = *(*int64)(unsafe.Add(a, uint64(aI)))
	qY = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(aI))), base.Ui64(int64(-5))))
	m.StepsLeft = b - 1
	Fn1395(m, aI, 2)
	a = m.M
	b = m.StepsLeft
	if qX&2 != 0 {
		bg = b7
		goto a
	}
	h7 = 0
	ae = *(*int64)(unsafe.Add(a, uint64(o+72)))
	if ae == 0 {
		g0 = h7
		goto k
	}
	if guarded && uint64(ae) >= m.MaxMem || !guarded && uint64(ae)|(m.MemSize.Load()-uint64(ae+8)) >= 1<<48 {
		panic(oob{})
	}
	jn = *(*int64)(unsafe.Add(a, uint64(ae)))
	dD = 80
	jo = o + dD
	fh = *(*int64)(unsafe.Add(a, uint64(jo)))
	bv = 88
	if !guarded && uint64(o+bv)|(m.MemSize.Load()-uint64(o+bv+8)) >= 1<<48 {
		panic(oob{})
	}
	dE = *(*int64)(unsafe.Add(a, uint64(o+bv)))
	if guarded && uint64(fh+bv) >= m.MaxMem || !guarded && uint64(fh+bv)|(m.MemSize.Load()-uint64(fh+bv+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(fh+bv))) = dE
	hp = *(*int64)(unsafe.Add(a, uint64(jo)))
	if guarded && uint64(dE+dD) >= m.MaxMem || !guarded && uint64(dE+dD)|(m.MemSize.Load()-uint64(dE+dD+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dE+dD))) = hp
	dF = ae + 56
	if !guarded && uint64(dF)|(m.MemSize.Load()-uint64(dF+8)) >= 1<<48 {
		panic(oob{})
	}
	qZ = *(*int64)(unsafe.Add(a, uint64(dF)))
	if o == qZ {
		goto bN
	}
bO:
	jq = 0
	*(*int64)(unsafe.Add(a, uint64(o+72))) = jq
	if !guarded && m.MemSize.Load() < uint64(_consts[31]) {
		panic(oob{})
	}
	x2 = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	Fn8896(m, jn+808, -1, x2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6540(m, o)
	a = m.M
	b = m.StepsLeft
	q0 = *(*int64)(unsafe.Add(a, uint64(dF)))
	if q0 != jq {
		g0 = h7
		goto k
	}
	x3 = *(*int32)(unsafe.Add(a, uint64(ae+12)))
	if x3 != 8 {
		g0 = h7
		goto k
	}
	fi = ae + 112
	if !guarded && uint64(fi)|(m.MemSize.Load()-uint64(fi+8)) >= 1<<48 {
		panic(oob{})
	}
	hq = *(*int64)(unsafe.Add(a, uint64(fi)))
	if hq != 0 {
		goto bP
	}
bQ:
	m.StepsLeft = b - 1
	Fn6502(m, jn, ae)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6471(m, ae)
	a = m.M
	b = m.StepsLeft
	g0 = 1
k:
	if g0 != 0 {
		goto bR
	}
	fj = m.G1
	if guarded && uint64(fj) >= m.MaxMem || !guarded && uint64(fj)|(m.MemSize.Load()-uint64(fj+8)) >= 1<<48 {
		panic(oob{})
	}
	q1 = *(*int64)(unsafe.Add(a, uint64(fj)))
	if q1&16 != 0 {
		bg = b7
		goto a
	}
	if o != qR {
		o = qS
		goto bM
	}
	bg = b7
a:
	fk = m.G1
	if guarded && uint64(fk) >= m.MaxMem || !guarded && uint64(fk)|(m.MemSize.Load()-uint64(fk+8)) >= 1<<48 {
		panic(oob{})
	}
	q2 = *(*int64)(unsafe.Add(a, uint64(fk)))
	if bg != 0 {
		goto j
	}
	if q2&16 != 0 {
		goto j
	}
	if ad != qP {
		ad = qQ
		goto bL
	}
j:
	q3 = 0
	x4 = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(h)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[29]) {
		panic(oob{})
	}
	x5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[8]))))
	if x5 != 0 {
		goto bS
	}
bT:
	aJ = *(*int64)(unsafe.Add(a, uint64(l0+1128)))
	if guarded && uint64(aJ) >= m.MaxMem || !guarded && uint64(aJ)|(m.MemSize.Load()-uint64(aJ+4)) >= 1<<48 {
		panic(oob{})
	}
	n2 = *(*int32)(unsafe.Add(a, uint64(aJ)))
	if 0 < n2 {
		goto bU
	}
bV:
	jx = *(*int64)(unsafe.Add(a, uint64(l0+1136)))
	jy = l0 + 1128
	q8 = *(*int64)(unsafe.Add(a, uint64(jy)))
	if jx == q8 {
		goto bW
	}
	bw = jx
bX:
	*(*int64)(unsafe.Add(a, uint64(jy))) = bw
	if guarded && uint64(bw) >= m.MaxMem || !guarded && uint64(bw)|(m.MemSize.Load()-uint64(bw+4)) >= 1<<48 {
		panic(oob{})
	}
	ya = *(*int32)(unsafe.Add(a, uint64(bw)))
	if 0 < ya {
		goto bY
	}
bZ:
	yb = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint64(n))), base.Ui32(int32(0)), base.Ui32(int32(255))))
	if yb != 0 {
		goto b0
	}
b1:
	yc = *(*int32)(unsafe.Add(a, uint64(l0+1000)))
	jC = 0
	yd = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(d+140))), base.Ui32(yc)))
	fm = *(*int64)(unsafe.Add(a, _consts[6]))
	n4 = 3
	*(*int32)(unsafe.Add(a, uint64(d+12))) = n4
	*(*int64)(unsafe.Add(a, uint64(l0+96))) = jC
	*(*int64)(unsafe.Add(a, uint64(l0+104))) = d
	m.StepsLeft = b - 1
	rc = Fn1964(m)
	a = m.M
	b = m.StepsLeft
	rd = *(*int64)(unsafe.Add(a, uint64(l0+840)))
	*(*int64)(unsafe.Add(a, uint64(d+16))) = rd
	n5 = 0
	m.StepsLeft = b - 1
	ye = Fn1394(m, l0+120, n4, n5, jC)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint64(jl))) = uint8(n5)
	m.StepsLeft = b - 1
	Fn1532(m, h)
	a = m.M
	b = m.StepsLeft
	U = d + 72
	jD = *(*int64)(unsafe.Add(a, uint64(U)))
	if jD != U {
		goto b2
	}
	g1 = gY
b3:
	rh = 0
	yi = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(h)), 65535, base.Ui32(int32(1))))
	yj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[8]))))
	if yj != 0 {
		goto b4
	}
b5:
	if g1 != 0 {
		goto b6
	}
b7:
	jN = c + 768
	rr = m.G1
	dJ = rr + 1824
	if guarded && uint64(dJ) >= m.MaxMem || !guarded && uint64(dJ)|(m.MemSize.Load()-uint64(dJ+8)) >= 1<<48 {
		panic(oob{})
	}
	rs = *(*int64)(unsafe.Add(a, uint64(dJ)))
	if rs == 0 {
		goto b8
	}
b9:
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(a, uint64(d)))
	if guarded && uint64(u+1128) >= m.MaxMem || !guarded && uint64(u+1128)|(m.MemSize.Load()-uint64(u+1128+8)) >= 1<<48 {
		panic(oob{})
	}
	rt = *(*int64)(unsafe.Add(a, uint64(u+1128)))
	if !guarded && uint64(u+1136)|(m.MemSize.Load()-uint64(u+1136+8)) >= 1<<48 {
		panic(oob{})
	}
	jO = *(*int64)(unsafe.Add(a, uint64(u+1136)))
	if rt == jO {
		goto ca
	}
	at = jO
cb:
	if guarded && uint64(at) >= m.MaxMem || !guarded && uint64(at)|(m.MemSize.Load()-uint64(at+4)) >= 1<<48 {
		panic(oob{})
	}
	ob = *(*int32)(unsafe.Add(a, uint64(at)))
	if ob <= 0 {
		goto e
	}
	hw = 0
	hx = hk
	ib = 0
	oc = ob
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(at+8)|(m.MemSize.Load()-uint64(at+8+8)) >= 1<<48 {
		panic(oob{})
	}
	rv = *(*int64)(unsafe.Add(a, uint64(at+8)))
	bC = rv + hx<<4
	if guarded && uint64(bC) >= m.MaxMem || !guarded && uint64(bC)|(m.MemSize.Load()-uint64(bC+8)) >= 1<<48 {
		panic(oob{})
	}
	jP = *(*int64)(unsafe.Add(a, uint64(bC)))
	if jP != bC {
		goto cd
	}
	p = hw
	g3 = ib
	ie = oc
ce:
	j3 = hx + 1
	if j3 < base.I64_extend_i32_s(ie) {
		hw = p
		hx = j3
		ib = g3
		oc = ie
		goto cc
	}
	if p == 0 {
		goto e
	}
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+1)) >= 1<<48 {
		panic(oob{})
	}
	yF = int32(*(*uint8)(unsafe.Add(a, uint64(u))))
	if yF&2 != 0 {
		goto e
	}
	if guarded && uint64(p+40) >= m.MaxMem || !guarded && uint64(p+40)|(m.MemSize.Load()-uint64(p+40+8)) >= 1<<48 {
		panic(oob{})
	}
	fx = *(*int64)(unsafe.Add(a, uint64(p+40)))
	os = 16711935
	if guarded && uint64(fx+12) >= m.MaxMem || !guarded && uint64(fx+12)|(m.MemSize.Load()-uint64(fx+12+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(fx+12))) = base.I32_rotr(g3, int32(24))&os | base.I32_rotr(g3&os, int32(8))
	bE = *(*int64)(unsafe.Add(a, uint64(u+48)))
	if guarded && uint64(bE+4) >= m.MaxMem || !guarded && uint64(bE+4)|(m.MemSize.Load()-uint64(bE+4+4)) >= 1<<48 {
		panic(oob{})
	}
	yG = *(*int32)(unsafe.Add(a, uint64(bE+4)))
	if yG == 50331648 {
		goto E
	}
	if !guarded && uint64(bE+43)|(m.MemSize.Load()-uint64(bE+43+1)) >= 1<<48 {
		panic(oob{})
	}
	yH = int32(*(*uint8)(unsafe.Add(a, uint64(bE+43))))
	if yH&24 == 0 {
		goto E
	}
	j4 = p + 40
	rW = *(*int64)(unsafe.Add(a, uint64(j4)))
	j5 = u + 912
	rX = int64(*(*int32)(unsafe.Add(a, uint64(j5))))
	dT = rW + rX - 4
	if guarded && uint64(dT) >= m.MaxMem || !guarded && uint64(dT)|(m.MemSize.Load()-uint64(dT+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(dT))) = 0
	if !guarded && uint64(u+1336)|(m.MemSize.Load()-uint64(u+1336+4)) >= 1<<48 {
		panic(oob{})
	}
	yI = *(*int32)(unsafe.Add(a, uint64(u+1336)))
	rY = *(*int64)(unsafe.Add(a, uint64(j4)))
	rZ = int64(*(*uint32)(unsafe.Add(a, uint64(j5))))
	m.StepsLeft = b - 1
	ot = Fn8809(m, yI, rY, rZ)
	a = m.M
	b = m.StepsLeft
	ou = 16711935
	*(*int32)(unsafe.Add(a, uint64(dT))) = base.I32_rotr(ot&ou, int32(8)) | base.I32_rotr(ot, int32(24))&ou
E:
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+8)) >= 1<<48 {
		panic(oob{})
	}
	r0 = *(*int64)(unsafe.Add(a, uint64(p)))
	if r0&262144 == 0 {
		goto cf
	}
cg:
	r2 = *(*int64)(unsafe.Add(a, uint64(p)))
	if r2&2 == 0 {
		goto ch
	}
ci:
	r4 = *(*int64)(unsafe.Add(a, uint64(p)))
	if r4&4 == 0 {
		goto cj
	}
ck:
	j7 = 4
	r7 = 0
	r8 = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(p))), base.Ui64(j7)))
	if r8&j7 == r7 {
		goto F
	}
	ov = 2
	m.StepsLeft = b - 1
	yJ = Fn1393(m, p, ov, 2228, ov)
	a = m.M
	b = m.StepsLeft
F:
	r9 = 0
	sa = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(p))), base.Ui64(int64(-3))))
	if sa&2 == r9 {
		goto cl
	}
	m.StepsLeft = b - 1
	Fn4996(m, p, 38913, 0, 2229)
	a = m.M
	b = m.StepsLeft
e:
	yK = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint64(n))), base.Ui32(int32(0)), base.Ui32(int32(255))))
	if yK != 0 {
		goto cm
	}
cn:
	*(*int32)(unsafe.Add(a, uint64(d+12))) = 4
	yL = 0
	*(*uint8)(unsafe.Add(a, uint64(n))) = uint8(yL)
	fy = *(*int64)(unsafe.Add(a, _consts[6]))
	ow = *(*int32)(unsafe.Add(a, uint64(d+24)))
	yM = *(*int32)(unsafe.Add(a, uint64(d+140)))
	if ow <= yM {
		goto co
	}
	*(*int64)(unsafe.Add(a, uint64(c+80))) = 397731
	*(*int32)(unsafe.Add(a, uint64(c)+72)) = 598
	*(*int64)(unsafe.Add(a, uint64(c)+64)) = 397714
	j9 = c - -64
	sc = m.G0
	ka = 16
	cq = sc - ka
	m.G0 = cq
	if guarded && uint64(cq) >= m.MaxMem || !guarded && uint64(cq)|(m.MemSize.Load()-uint64(cq+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cq)+8)) = j9
	m.StepsLeft = b - 1
	Fn1592(m, 397685, j9)
	a = m.M
	b = m.StepsLeft
	m.G0 = cq + ka
	m.StepsLeft = b - 1
	Fn424(m, 397763, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	cd = jj
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = cd + 32
	if guarded && uint64(ce) >= m.MaxMem || !guarded && uint64(ce)|(m.MemSize.Load()-uint64(ce+8)) >= 1<<48 {
		panic(oob{})
	}
	qK = *(*int64)(unsafe.Add(a, uint64(ce)))
	if qK != 0 {
		goto cq
	}
cr:
	qN = 0
	cg = cd + 8
	m.StepsLeft = b - 1
	Fn1532(m, cg)
	a = m.M
	b = m.StepsLeft
	ho = l0 + 1004
	m.StepsLeft = b - 1
	Fn1532(m, ho)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	xW = Fn6489(m, cd)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(cg) >= m.MaxMem || !guarded && uint64(cg)|(m.MemSize.Load()-uint64(cg+2)) >= 1<<48 {
		panic(oob{})
	}
	xX = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(cg)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[29]) {
		panic(oob{})
	}
	xY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[8]))))
	if xY != 0 {
		goto cs
	}
ct:
	qO = 0
	xZ = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(ho)), 65535, base.Ui32(int32(1))))
	x0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[8]))))
	if x0 != 0 {
		goto cu
	}
cv:
	if xW != 0 {
		goto cw
	}
cx:
	jk = *(*int64)(unsafe.Add(a, uint64(ji)))
	if jk != 0 {
		cd = jk
		goto cp
	}
	goto bK
cq:
	cf = cd + 8
	m.StepsLeft = b - 1
	Fn1532(m, cf)
	a = m.M
	b = m.StepsLeft
	qL = *(*int64)(unsafe.Add(a, uint64(ce)))
	m.StepsLeft = b - 1
	Fn3483(m, qL)
	a = m.M
	b = m.StepsLeft
	qM = 0
	*(*int64)(unsafe.Add(a, uint64(ce))) = qM
	if guarded && uint64(cf) >= m.MaxMem || !guarded && uint64(cf)|(m.MemSize.Load()-uint64(cf+2)) >= 1<<48 {
		panic(oob{})
	}
	xU = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(cf)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[29]) {
		panic(oob{})
	}
	xV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[8]))))
	if xV != 0 {
		goto cy
	}
cz:
	goto cr
cy:
	m.StepsLeft = b - 1
	Fn227(m, cf)
	a = m.M
	b = m.StepsLeft
	goto cz
cs:
	m.StepsLeft = b - 1
	Fn227(m, cg)
	a = m.M
	b = m.StepsLeft
	goto ct
cu:
	m.StepsLeft = b - 1
	Fn227(m, ho)
	a = m.M
	b = m.StepsLeft
	goto cv
cw:
	m.StepsLeft = b - 1
	Fn6540(m, cd)
	a = m.M
	b = m.StepsLeft
	goto cx
bN:
	if o != hp {
		goto cA
	}
	jp = 0
cB:
	*(*int64)(unsafe.Add(a, uint64(dF))) = jp
	goto bO
cA:
	jp = hp
	goto cB
bP:
	jr = *(*int64)(unsafe.Add(a, _consts[6]))
	js = jr - hq
	if uint64(jr) < uint64(hq) {
		goto cC
	}
	jt = js
cD:
	*(*int64)(unsafe.Add(a, uint64(fi))) = jt
	goto bQ
cC:
	jt = js + 4611686018427387902
	goto cD
bR:
	bg = 0
	goto a
bS:
	m.StepsLeft = b - 1
	Fn227(m, h)
	a = m.M
	b = m.StepsLeft
	goto bT
bU:
	hr = 0
	n3 = n2
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(aJ+8)|(m.MemSize.Load()-uint64(aJ+8+8)) >= 1<<48 {
		panic(oob{})
	}
	q4 = *(*int64)(unsafe.Add(a, uint64(aJ+8)))
	cj = q4 + hr<<4
	if guarded && uint64(cj) >= m.MaxMem || !guarded && uint64(cj)|(m.MemSize.Load()-uint64(cj+8)) >= 1<<48 {
		panic(oob{})
	}
	ju = *(*int64)(unsafe.Add(a, uint64(cj)))
	if ju != cj {
		goto cF
	}
	h8 = n3
cG:
	jw = hr + 1
	if jw < base.I64_extend_i32_s(h8) {
		hr = jw
		n3 = h8
		goto cE
	}
	goto bV
cF:
	ar = ju
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q5 = *(*int64)(unsafe.Add(a, uint64(l0+984)))
	if guarded && uint64(ar+24) >= m.MaxMem || !guarded && uint64(ar+24)|(m.MemSize.Load()-uint64(ar+24+8)) >= 1<<48 {
		panic(oob{})
	}
	q6 = *(*int64)(unsafe.Add(a, uint64(ar+24)))
	x6 = *(*int32)(unsafe.Add(a, uint64(l0+912)))
	m.StepsLeft = b - 1
	ck = Fn4998(m, q5, q6, x6, 0)
	a = m.M
	b = m.StepsLeft
	if ck != 0 {
		goto cI
	}
cJ:
	if guarded && uint64(ar) >= m.MaxMem || !guarded && uint64(ar)|(m.MemSize.Load()-uint64(ar+8)) >= 1<<48 {
		panic(oob{})
	}
	jv = *(*int64)(unsafe.Add(a, uint64(ar)))
	if jv != cj {
		ar = jv
		goto cH
	}
	x9 = *(*int32)(unsafe.Add(a, uint64(aJ)))
	h8 = x9
	goto cG
cI:
	if guarded && uint64(ck) >= m.MaxMem || !guarded && uint64(ck)|(m.MemSize.Load()-uint64(ck+8)) >= 1<<48 {
		panic(oob{})
	}
	q7 = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(ck))), base.Ui64(int64(-1048577))))
	fl = ck + 88
	if !guarded && uint64(fl)|(m.MemSize.Load()-uint64(fl+4)) >= 1<<48 {
		panic(oob{})
	}
	x7 = *(*int32)(unsafe.Add(a, uint64(fl)))
	if x7 != 0 {
		goto cK
	}
	m.StepsLeft = b - 1
	Fn427(m, 290358, 1071, 290470, 0)
	a = m.M
	b = m.StepsLeft
cL:
	goto cJ
cK:
	x8 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(fl))), base.Ui32(int32(1))))
	goto cL
bW:
	q9 = *(*int64)(unsafe.Add(a, uint64(l0+1144)))
	bw = q9
	goto bX
bY:
	jz = 0
	jA = jz
	dG = bw
	hs = jz
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = 8
	if guarded && uint64(dG+bx) >= m.MaxMem || !guarded && uint64(dG+bx)|(m.MemSize.Load()-uint64(dG+bx+8)) >= 1<<48 {
		panic(oob{})
	}
	ra = *(*int64)(unsafe.Add(a, uint64(dG+bx)))
	as = ra + hs
	if guarded && uint64(as) >= m.MaxMem || !guarded && uint64(as)|(m.MemSize.Load()-uint64(as+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(as))) = as
	if !guarded && uint64(as+bx)|(m.MemSize.Load()-uint64(as+bx+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(as+bx))) = as
	jB = jA + 1
	dH = *(*int64)(unsafe.Add(a, uint64(l0+1128)))
	if guarded && uint64(dH) >= m.MaxMem || !guarded && uint64(dH)|(m.MemSize.Load()-uint64(dH+4)) >= 1<<48 {
		panic(oob{})
	}
	rb = int64(*(*int32)(unsafe.Add(a, uint64(dH))))
	if jB < rb {
		jA = jB
		dG = dH
		hs = hs + 16
		goto cM
	}
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn1562(m, n)
	a = m.M
	b = m.StepsLeft
	goto b1
cN:
	*(*int64)(unsafe.Add(a, uint64(c+608))) = 397830
	*(*int32)(unsafe.Add(a, uint64(c)+600)) = 255
	*(*int64)(unsafe.Add(a, uint64(c)+592)) = 397714
	nJ = c + 592
	w9 = m.G0
	nK = 16
	di = w9 - nK
	m.G0 = di
	if guarded && uint64(di) >= m.MaxMem || !guarded && uint64(di)|(m.MemSize.Load()-uint64(di+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(di)+8)) = nJ
	m.StepsLeft = b - 1
	Fn1592(m, 397685, nJ)
	a = m.M
	b = m.StepsLeft
	m.G0 = di + nK
	m.StepsLeft = b - 1
	Fn424(m, 397763, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	by = jD
	eY = gY
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = by + 24
	if guarded && uint64(aK) >= m.MaxMem || !guarded && uint64(aK)|(m.MemSize.Load()-uint64(aK+8)) >= 1<<48 {
		panic(oob{})
	}
	jE = *(*int64)(unsafe.Add(a, uint64(aK)))
	if jE&2 != 0 {
		goto cP
	}
	h9 = eY
cQ:
	if guarded && uint64(by) >= m.MaxMem || !guarded && uint64(by)|(m.MemSize.Load()-uint64(by+8)) >= 1<<48 {
		panic(oob{})
	}
	jG = *(*int64)(unsafe.Add(a, uint64(by)))
	if jG != U {
		by = jG
		eY = h9
		goto cO
	}
	g1 = h9
	goto b3
cP:
	*(*int64)(unsafe.Add(a, uint64(aK))) = jE | 1
	re = 0
	yf = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(h)), 65535, base.Ui32(int32(1))))
	yg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[8]))))
	if yg != 0 {
		goto cR
	}
cS:
	dI = by - 16
	if !guarded && uint64(l0+1208)|(m.MemSize.Load()-uint64(l0+1208+8)) >= 1<<48 {
		panic(oob{})
	}
	jF = *(*int64)(unsafe.Add(a, uint64(l0+1208)))
	if jF != 0 {
		goto cT
	}
	n7 = eY
cU:
	m.StepsLeft = b - 1
	Fn1532(m, h)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(dI) >= m.MaxMem || !guarded && uint64(dI)|(m.MemSize.Load()-uint64(dI+8)) >= 1<<48 {
		panic(oob{})
	}
	rf = *(*int64)(unsafe.Add(a, uint64(dI)))
	if rf != d {
		goto cN
	}
	rg = *(*int64)(unsafe.Add(a, uint64(aK)))
	*(*int64)(unsafe.Add(a, uint64(aK))) = rg & -2
	m.StepsLeft = b - 1
	Fn1395(m, aK, 0)
	a = m.M
	b = m.StepsLeft
	h9 = n7
	goto cQ
cR:
	m.StepsLeft = b - 1
	Fn227(m, h)
	a = m.M
	b = m.StepsLeft
	goto cS
cT:
	m.StepsLeft = b - 1
	yh = m.T0[jF].(func(*base.Module, int64) int32)(m, dI)
	a = m.M
	b = m.StepsLeft
	if eY != 0 {
		goto cV
	}
	n6 = yh
cW:
	n7 = n6
	goto cU
cV:
	n6 = eY
	goto cW
b4:
	m.StepsLeft = b - 1
	Fn227(m, h)
	a = m.M
	b = m.StepsLeft
	goto b5
b6:
	ri = m.G0
	jH = 16
	bz = ri - jH
	m.G0 = bz
	jI = l0 + jH
	m.StepsLeft = b - 1
	Fn1488(m, jI)
	a = m.M
	b = m.StepsLeft
	jJ = l0 + 56
	m.StepsLeft = b - 1
	Fn1544(m, jJ)
	a = m.M
	b = m.StepsLeft
	yk = int32(*(*uint8)(unsafe.Add(a, uint64(l0))))
	if yk&2 != 0 {
		goto cX
	}
	if guarded && uint64(bz) >= m.MaxMem || !guarded && uint64(bz)|(m.MemSize.Load()-uint64(bz+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bz))) = l0 + 928
	m.StepsLeft = b - 1
	Fn1568(m, 399892, bz)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint64(l0+8))) = g1
	rm = *(*int64)(unsafe.Add(a, uint64(l0)))
	*(*int64)(unsafe.Add(a, uint64(l0))) = rm | 2
	aL = *(*int64)(unsafe.Add(a, uint64(l0+96)))
	if aL == 0 {
		goto G
	}
	if guarded && uint64(aL+8) >= m.MaxMem || !guarded && uint64(aL+8)|(m.MemSize.Load()-uint64(aL+8+4)) >= 1<<48 {
		panic(oob{})
	}
	n8 = *(*int32)(unsafe.Add(a, uint64(aL+8)))
	jL = l0 + 1028
	yn = *(*int32)(unsafe.Add(a, uint64(jL)))
	if n8 == yn {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint64(jL))) = n8
	rn = *(*int64)(unsafe.Add(a, _consts[6]))
	if !guarded && uint64(aL+104)|(m.MemSize.Load()-uint64(aL+104+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aL+104))) = rn
	m.StepsLeft = b - 1
	yo = Fn1394(m, l0+168, 3, 1, 0)
	a = m.M
	b = m.StepsLeft
G:
	yp = 0
	*(*uint8)(unsafe.Add(a, uint64(l0+56))) = uint8(yp)
	hu = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	bB = *(*int64)(unsafe.Add(a, uint64(l0+40)))
	if guarded && uint64(bB) >= m.MaxMem || !guarded && uint64(bB)|(m.MemSize.Load()-uint64(bB+8)) >= 1<<48 {
		panic(oob{})
	}
	ro = *(*int64)(unsafe.Add(a, uint64(bB)))
	if ro&4 != 0 {
		fn = bB
		fo = hu
		goto l
	}
	jM = 4
	rp = 0
	rq = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(bB))), base.Ui64(jM)))
	if rq&jM == rp {
		cl = hu
		goto H
	}
	fn = bB
	fo = hu
l:
	m.StepsLeft = b - 1
	Fn4985(m, fn)
	a = m.M
	b = m.StepsLeft
	cl = fo
H:
	ia = *(*int32)(unsafe.Add(a, uint64(l0+8)))
	n9 = 16711935
	if ia != -108 {
		goto cY
	}
	oa = 0
cZ:
	if guarded && uint64(cl+32) >= m.MaxMem || !guarded && uint64(cl+32)|(m.MemSize.Load()-uint64(cl+32+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(cl+32))) = oa
	m.StepsLeft = b - 1
	yq = Fn6519(m, l0, 131072)
	a = m.M
	b = m.StepsLeft
I:
	m.StepsLeft = b - 1
	Fn1491(m, jI)
	a = m.M
	b = m.StepsLeft
	m.G0 = bz + 16
	goto b7
cX:
	yl = *(*int32)(unsafe.Add(a, uint64(l0+8)))
	ym = 0
	*(*uint8)(unsafe.Add(a, uint64(jJ))) = uint8(ym)
	if g1 != -108 {
		goto I
	}
	if yl == -108 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint64(l0+8))) = -108
	ht = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	bA = *(*int64)(unsafe.Add(a, uint64(l0+40)))
	if guarded && uint64(bA) >= m.MaxMem || !guarded && uint64(bA)|(m.MemSize.Load()-uint64(bA+8)) >= 1<<48 {
		panic(oob{})
	}
	rj = *(*int64)(unsafe.Add(a, uint64(bA)))
	if rj&4 != 0 {
		fn = bA
		fo = ht
		goto l
	}
	jK = 4
	rk = 0
	rl = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(bA))), base.Ui64(jK)))
	if rl&jK != rk {
		fn = bA
		fo = ht
		goto l
	}
	cl = ht
	goto H
cY:
	oa = base.I32_rotr(ia&n9, int32(8)) | base.I32_rotr(ia, int32(24))&n9
	goto cZ
b8:
	dK = 0
	*(*int64)(unsafe.Add(a, uint64(jN))) = dK
	yr = 0
	*(*uint16)(unsafe.Add(a, uint64(c+812))) = uint16(yr)
	*(*int32)(unsafe.Add(a, uint64(c+808))) = 1
	*(*int64)(unsafe.Add(a, uint64(c+792))) = dK
	*(*int64)(unsafe.Add(a, uint64(c+784))) = dK
	*(*int64)(unsafe.Add(a, uint64(c+776))) = dK
	*(*int64)(unsafe.Add(a, uint64(c+800))) = dK
	hv = c + 816
	*(*int64)(unsafe.Add(a, uint64(hv))) = hv
	*(*int64)(unsafe.Add(a, uint64(c+824))) = hv
	*(*int64)(unsafe.Add(a, uint64(dJ))) = jN
	goto b9
ca:
	if !guarded && uint64(u+1144)|(m.MemSize.Load()-uint64(u+1144+8)) >= 1<<48 {
		panic(oob{})
	}
	ru = *(*int64)(unsafe.Add(a, uint64(u+1144)))
	at = ru
	goto cb
cd:
	k = hw
	y = jP
	b8 = ib
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int64)(unsafe.Add(a, uint64(d)))
	if guarded && uint64(H) >= m.MaxMem || !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+1)) >= 1<<48 {
		panic(oob{})
	}
	ys = int32(*(*uint8)(unsafe.Add(a, uint64(H))))
	if ys&2 != 0 {
		fv = k
		g2 = b8
		goto J
	}
	fp = H + 48
	if !guarded && uint64(fp)|(m.MemSize.Load()-uint64(fp+8)) >= 1<<48 {
		panic(oob{})
	}
	aM = *(*int64)(unsafe.Add(a, uint64(fp)))
	if guarded && uint64(aM+4) >= m.MaxMem || !guarded && uint64(aM+4)|(m.MemSize.Load()-uint64(aM+4+4)) >= 1<<48 {
		panic(oob{})
	}
	od = *(*int32)(unsafe.Add(a, uint64(aM+4)))
	if od == 50331648 {
		goto c1
	}
	if !guarded && uint64(aM+40)|(m.MemSize.Load()-uint64(aM+40+4)) >= 1<<48 {
		panic(oob{})
	}
	oe = *(*int32)(unsafe.Add(a, uint64(aM+40)))
	if oe&33554432 != 0 {
		goto c2
	}
	of = 4
c3:
	if oe&402653184 != 0 {
		goto c4
	}
	og = 0
c5:
	ic = of
	oh = og
c6:
	if k != 0 {
		goto c7
	}
c8:
	hy = 0
	rM = m.G0
	aN = rM - 16
	m.G0 = aN
	au = *(*int64)(unsafe.Add(a, uint64(d)))
	if guarded && uint64(aN) >= m.MaxMem || !guarded && uint64(aN)|(m.MemSize.Load()-uint64(aN+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aN)+8)) = hy
	m.StepsLeft = b - 1
	yy = Fn6515(m, au, aN+8)
	a = m.M
	b = m.StepsLeft
	if yy != 0 {
		av = hy
		goto K
	}
	if guarded && uint64(au+904) >= m.MaxMem || !guarded && uint64(au+904)|(m.MemSize.Load()-uint64(au+904+8)) >= 1<<48 {
		panic(oob{})
	}
	dM = *(*int64)(unsafe.Add(a, uint64(au+904)))
	rN = *(*int64)(unsafe.Add(a, uint64(aN)+8))
	if !guarded && uint64(au+912)|(m.MemSize.Load()-uint64(au+912+4)) >= 1<<48 {
		panic(oob{})
	}
	yz = *(*int32)(unsafe.Add(a, uint64(au+912)))
	aO = 56
	if guarded && uint64(dM+aO) >= m.MaxMem || !guarded && uint64(dM+aO)|(m.MemSize.Load()-uint64(dM+aO+8)) >= 1<<48 {
		panic(oob{})
	}
	fr = *(*int64)(unsafe.Add(a, uint64(dM+aO)))
	if guarded && uint64(fr+aO) >= m.MaxMem || !guarded && uint64(fr+aO)|(m.MemSize.Load()-uint64(fr+aO+4)) >= 1<<48 {
		panic(oob{})
	}
	yA = *(*int32)(unsafe.Add(a, uint64(fr+aO)))
	m.StepsLeft = b - 1
	N = Fn5012(m, dM, rN, yz, yA&-32905|32776)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		av = hy
		goto K
	}
	rO = 0
	yB = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(d+140))), base.Ui32(int32(1))))
	if guarded && uint64(N) >= m.MaxMem || !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+8)) >= 1<<48 {
		panic(oob{})
	}
	rP = *(*int64)(unsafe.Add(a, uint64(N)))
	if rP&4 == rO {
		goto c9
	}
da:
	m.StepsLeft = b - 1
	Fn4985(m, N)
	a = m.M
	b = m.StepsLeft
db:
	cm = N + 40
	jV = int64(*(*int32)(unsafe.Add(a, uint64(au+912))))
	if jV != 0 {
		goto dc
	}
dd:
	if !guarded && uint64(cm)|(m.MemSize.Load()-uint64(cm+8)) >= 1<<48 {
		panic(oob{})
	}
	af = *(*int64)(unsafe.Add(a, uint64(cm)))
	if guarded && uint64(af) >= m.MaxMem || !guarded && uint64(af)|(m.MemSize.Load()-uint64(af+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(af))) = -1741079616
	om = 24
	id = 16711935
	on = 8
	if !guarded && uint64(af+4)|(m.MemSize.Load()-uint64(af+4+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(af+4))) = base.I32_rotr(int32(5), om)&id | base.I32_rotr(int32(5), on)
	fs = 8
	oo = *(*int32)(unsafe.Add(a, uint64(d+fs)))
	if !guarded && uint64(af+fs)|(m.MemSize.Load()-uint64(af+fs+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(af+fs))) = base.I32_rotr(oo&id, on) | base.I32_rotr(oo, om)&id
	rT = *(*int64)(unsafe.Add(a, uint64(N)))
	if base.I32_wrap_i64(rT)&1 == 0 {
		goto de
	}
df:
	m.StepsLeft = b - 1
	Fn4986(m, N)
	a = m.M
	b = m.StepsLeft
	av = N
K:
	m.G0 = aN + 16
	if av == 0 {
		fv = k
		g2 = b8
		goto J
	}
	jW = c + 728
	dN = *(*int64)(unsafe.Add(a, uint64(jW)))
	cn = av - -64
	*(*int64)(unsafe.Add(a, uint64(jW))) = cn
	if guarded && uint64(av+72) >= m.MaxMem || !guarded && uint64(av+72)|(m.MemSize.Load()-uint64(av+72+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(av+72))) = dN
	if guarded && uint64(cn) >= m.MaxMem || !guarded && uint64(cn)|(m.MemSize.Load()-uint64(cn+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cn))) = c + 720
	if guarded && uint64(dN) >= m.MaxMem || !guarded && uint64(dN)|(m.MemSize.Load()-uint64(dN+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dN))) = cn
	dO = *(*int64)(unsafe.Add(a, uint64(fp)))
	if guarded && uint64(dO+4) >= m.MaxMem || !guarded && uint64(dO+4)|(m.MemSize.Load()-uint64(dO+4+4)) >= 1<<48 {
		panic(oob{})
	}
	yC = *(*int32)(unsafe.Add(a, uint64(dO+4)))
	ag = av
	dP = dO
	ap = 16
	op = yC
dg:
	if op == 50331648 {
		goto L
	}
	if guarded && uint64(dP+43) >= m.MaxMem || !guarded && uint64(dP+43)|(m.MemSize.Load()-uint64(dP+43+1)) >= 1<<48 {
		panic(oob{})
	}
	yD = int32(*(*uint8)(unsafe.Add(a, uint64(dP+43))))
	if yD&2 == 0 {
		goto L
	}
	co = 40
	if guarded && uint64(ag+co) >= m.MaxMem || !guarded && uint64(ag+co)|(m.MemSize.Load()-uint64(ag+co+8)) >= 1<<48 {
		panic(oob{})
	}
	ft = *(*int64)(unsafe.Add(a, uint64(ag+co)))
	cp = 24
	if guarded && uint64(y+cp) >= m.MaxMem || !guarded && uint64(y+cp)|(m.MemSize.Load()-uint64(y+cp+8)) >= 1<<48 {
		panic(oob{})
	}
	aP = *(*int64)(unsafe.Add(a, uint64(y+cp)))
	jX = 56
	jY = 65280
	jZ = 16711680
	j0 = 4278190080
	j1 = 8
	if guarded && uint64(ft+base.I64_extend_i32_s(ap)) >= m.MaxMem || !guarded && uint64(ft+base.I64_extend_i32_s(ap))|(m.MemSize.Load()-uint64(ft+base.I64_extend_i32_s(ap)+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ft+base.I64_extend_i32_s(ap)))) = aP<<(uint(jX)%64) | aP&jY<<(uint(co)%64) | (aP&jZ<<(uint(cp)%64) | aP&j0<<(uint(j1)%64)) | (int64(uint64(aP)>>(uint(j1)%64))&j0 | int64(uint64(aP)>>(uint(cp)%64))&jZ | (int64(uint64(aP)>>(uint(co)%64))&jY | int64(uint64(aP)>>(uint(jX)%64))))
dh:
	fv = ag
	g2 = ap + ic
J:
	if guarded && uint64(y) >= m.MaxMem || !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+8)) >= 1<<48 {
		panic(oob{})
	}
	dQ = *(*int64)(unsafe.Add(a, uint64(y)))
	dR = 8
	fw = y + dR
	if !guarded && uint64(fw)|(m.MemSize.Load()-uint64(fw+8)) >= 1<<48 {
		panic(oob{})
	}
	dS = *(*int64)(unsafe.Add(a, uint64(fw)))
	if guarded && uint64(dQ+dR) >= m.MaxMem || !guarded && uint64(dQ+dR)|(m.MemSize.Load()-uint64(dQ+dR+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dQ+dR))) = dS
	if guarded && uint64(dS) >= m.MaxMem || !guarded && uint64(dS)|(m.MemSize.Load()-uint64(dS+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dS))) = dQ
	*(*int64)(unsafe.Add(a, uint64(fw))) = 290
	*(*int64)(unsafe.Add(a, uint64(y))) = 256
	if !guarded && m.MemSize.Load() < uint64(_consts[33]) {
		panic(oob{})
	}
	rV = *(*int64)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	Fn3513(m, rV, y)
	a = m.M
	b = m.StepsLeft
	j2 = *(*int64)(unsafe.Add(a, uint64(bC)))
	if j2 != bC {
		k = fv
		y = j2
		b8 = g2
		goto c0
	}
	yE = *(*int32)(unsafe.Add(a, uint64(at)))
	p = fv
	g3 = g2
	ie = yE
	goto ce
c1:
	ic = 4
	oh = 0
	goto c6
c2:
	of = 8
	goto c3
c4:
	og = -4
	goto c5
c7:
	if !guarded && uint64(H+912)|(m.MemSize.Load()-uint64(H+912+4)) >= 1<<48 {
		panic(oob{})
	}
	yt = *(*int32)(unsafe.Add(a, uint64(H+912)))
	if b8+ic <= yt+oh {
		ag = k
		dP = aM
		ap = b8
		op = od
		goto dg
	}
	if guarded && uint64(k+40) >= m.MaxMem || !guarded && uint64(k+40)|(m.MemSize.Load()-uint64(k+40+8)) >= 1<<48 {
		panic(oob{})
	}
	fq = *(*int64)(unsafe.Add(a, uint64(k+40)))
	oi = 16711935
	if guarded && uint64(fq+12) >= m.MaxMem || !guarded && uint64(fq+12)|(m.MemSize.Load()-uint64(fq+12+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(fq+12))) = base.I32_rotr(b8, int32(24))&oi | base.I32_rotr(b8&oi, int32(8))
	bD = *(*int64)(unsafe.Add(a, uint64(H+48)))
	if guarded && uint64(bD+4) >= m.MaxMem || !guarded && uint64(bD+4)|(m.MemSize.Load()-uint64(bD+4+4)) >= 1<<48 {
		panic(oob{})
	}
	yu = *(*int32)(unsafe.Add(a, uint64(bD+4)))
	if yu == 50331648 {
		goto M
	}
	if !guarded && uint64(bD+43)|(m.MemSize.Load()-uint64(bD+43+1)) >= 1<<48 {
		panic(oob{})
	}
	yv = int32(*(*uint8)(unsafe.Add(a, uint64(bD+43))))
	if yv&24 == 0 {
		goto M
	}
	jQ = k + 40
	rw = *(*int64)(unsafe.Add(a, uint64(jQ)))
	jR = H + 912
	rx = int64(*(*int32)(unsafe.Add(a, uint64(jR))))
	dL = rw + rx - 4
	if guarded && uint64(dL) >= m.MaxMem || !guarded && uint64(dL)|(m.MemSize.Load()-uint64(dL+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(dL))) = 0
	if !guarded && uint64(H+1336)|(m.MemSize.Load()-uint64(H+1336+4)) >= 1<<48 {
		panic(oob{})
	}
	yw = *(*int32)(unsafe.Add(a, uint64(H+1336)))
	ry = *(*int64)(unsafe.Add(a, uint64(jQ)))
	rz = int64(*(*uint32)(unsafe.Add(a, uint64(jR))))
	m.StepsLeft = b - 1
	oj = Fn8809(m, yw, ry, rz)
	a = m.M
	b = m.StepsLeft
	ok = 16711935
	*(*int32)(unsafe.Add(a, uint64(dL))) = base.I32_rotr(oj&ok, int32(8)) | base.I32_rotr(oj, int32(24))&ok
M:
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+8)) >= 1<<48 {
		panic(oob{})
	}
	rA = *(*int64)(unsafe.Add(a, uint64(k)))
	if rA&262144 == 0 {
		goto di
	}
dj:
	rC = *(*int64)(unsafe.Add(a, uint64(k)))
	if rC&2 == 0 {
		goto dk
	}
dl:
	rE = *(*int64)(unsafe.Add(a, uint64(k)))
	if rE&4 == 0 {
		goto dm
	}
dn:
	jT = 4
	rH = 0
	rI = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(k))), base.Ui64(jT)))
	if rI&jT == rH {
		goto N
	}
	ol = 2
	m.StepsLeft = b - 1
	yx = Fn1393(m, k, ol, 2228, ol)
	a = m.M
	b = m.StepsLeft
N:
	rJ = 0
	rK = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(k))), base.Ui64(int64(-3))))
	if rK&2 == rJ {
		goto do
	}
	m.StepsLeft = b - 1
	Fn4996(m, k, 38913, 0, 2229)
	a = m.M
	b = m.StepsLeft
dp:
	goto c8
di:
	rB = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(k))), base.Ui64(int64(262144))))
	goto dj
dk:
	rD = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(k))), base.Ui64(int64(2))))
	goto dl
dm:
	jS = 4
	rF = 0
	rG = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(k))), base.Ui64(jS)))
	if rG&jS == rF {
		goto N
	}
	goto dn
do:
	rL = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(k))), base.Ui64(int64(-5))))
	m.StepsLeft = b - 1
	Fn1395(m, k, 2)
	a = m.M
	b = m.StepsLeft
	goto dp
c9:
	jU = 4
	rQ = 0
	rR = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(N))), base.Ui64(jU)))
	if rR&jU == rQ {
		goto db
	}
	goto da
dc:
	if !guarded && uint64(cm)|(m.MemSize.Load()-uint64(cm+8)) >= 1<<48 {
		panic(oob{})
	}
	rS = *(*int64)(unsafe.Add(a, uint64(cm)))
	base.MemoryFill64(m, rS, int32(0), jV)
	goto dd
de:
	rU = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(N))), base.Ui64(int64(1))))
	goto df
L:
	if guarded && uint64(ag+40) >= m.MaxMem || !guarded && uint64(ag+40)|(m.MemSize.Load()-uint64(ag+40+8)) >= 1<<48 {
		panic(oob{})
	}
	fu = *(*int64)(unsafe.Add(a, uint64(ag+40)))
	if guarded && uint64(y+24) >= m.MaxMem || !guarded && uint64(y+24)|(m.MemSize.Load()-uint64(y+24+4)) >= 1<<48 {
		panic(oob{})
	}
	oq = *(*int32)(unsafe.Add(a, uint64(y+24)))
	or = 16711935
	if guarded && uint64(fu+base.I64_extend_i32_s(ap)) >= m.MaxMem || !guarded && uint64(fu+base.I64_extend_i32_s(ap))|(m.MemSize.Load()-uint64(fu+base.I64_extend_i32_s(ap)+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(fu+base.I64_extend_i32_s(ap)))) = base.I32_rotr(oq&or, int32(8)) | base.I32_rotr(oq, int32(24))&or
	goto dh
cf:
	r1 = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(p))), base.Ui64(int64(262144))))
	goto cg
ch:
	r3 = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(p))), base.Ui64(int64(2))))
	goto ci
cj:
	j6 = 4
	r5 = 0
	r6 = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(p))), base.Ui64(j6)))
	if r6&j6 == r5 {
		goto F
	}
	goto ck
cl:
	sb = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(p))), base.Ui64(int64(-5))))
	m.StepsLeft = b - 1
	Fn1395(m, p, 2)
	a = m.M
	b = m.StepsLeft
	goto e
cm:
	m.StepsLeft = b - 1
	Fn1562(m, n)
	a = m.M
	b = m.StepsLeft
	goto cn
O:
	m.StepsLeft = b - 1
	Fn1532(m, h)
	a = m.M
	b = m.StepsLeft
	hJ = *(*int64)(unsafe.Add(a, uint64(U)))
	if U == hJ {
		goto dq
	}
	bQ = hJ
	e2 = 0
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = bQ + 24
	if guarded && uint64(a4) >= m.MaxMem || !guarded && uint64(a4)|(m.MemSize.Load()-uint64(a4+8)) >= 1<<48 {
		panic(oob{})
	}
	lh = *(*int64)(unsafe.Add(a, uint64(a4)))
	if lh&4 != 0 {
		goto ds
	}
	iA = e2
dt:
	if guarded && uint64(bQ) >= m.MaxMem || !guarded && uint64(bQ)|(m.MemSize.Load()-uint64(bQ+8)) >= 1<<48 {
		panic(oob{})
	}
	lj = *(*int64)(unsafe.Add(a, uint64(bQ)))
	if lj != U {
		bQ = lj
		e2 = iA
		goto dr
	}
	tX = *(*int64)(unsafe.Add(a, uint64(U)))
	hK = tX
	iB = iA
du:
	if hK != U {
		goto dv
	}
dw:
	tY = 0
	z7 = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(h)), 65535, base.Ui32(int32(1))))
	z8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[8]))))
	if z8 != 0 {
		goto dx
	}
dy:
	if iB != 0 {
		goto dz
	}
dA:
	el = c + 756
	lm = l0 + 56
	m.StepsLeft = b - 1
	Fn1538(m, lm)
	a = m.M
	b = m.StepsLeft
	ln = l0 + 1004
	m.StepsLeft = b - 1
	Fn1532(m, ln)
	a = m.M
	b = m.StepsLeft
	cN = *(*int64)(unsafe.Add(a, uint64(l0+112)))
	if cN != 0 {
		goto dB
	}
	cO = *(*int64)(unsafe.Add(a, uint64(l0+104)))
	if cO != 0 {
		goto dC
	}
	lo = l0 + 840
	em = *(*int64)(unsafe.Add(a, uint64(l0+96)))
	if em != 0 {
		goto dD
	}
	Ac = *(*int32)(unsafe.Add(a, uint64(l0+1020)))
	*(*int32)(unsafe.Add(a, uint64(el))) = Ac
	bS = lo
m:
	if guarded && uint64(bS) >= m.MaxMem || !guarded && uint64(bS)|(m.MemSize.Load()-uint64(bS+8)) >= 1<<48 {
		panic(oob{})
	}
	t0 = *(*int64)(unsafe.Add(a, uint64(bS)))
	*(*int64)(unsafe.Add(a, uint64(c+760))) = t0
	Ad = *(*int32)(unsafe.Add(a, uint64(l0+1016)))
	Ae = *(*int32)(unsafe.Add(a, uint64(el)))
	t1 = 0
	Af = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(l0+1004)), 65535, base.Ui32(int32(1))))
	Ag = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[8]))))
	if Ag != 0 {
		goto dE
	}
dF:
	Ah = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(lm))), base.Ui32(int32(512))))
	Ai = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint64(n))), base.Ui32(int32(0)), base.Ui32(int32(255))))
	if Ai != 0 {
		goto dG
	}
dH:
	if 0 < Ae-Ad {
		goto dI
	}
	iC = 0
dJ:
	lt = d + 12
	Aj = *(*int32)(unsafe.Add(a, uint64(lt)))
	if Aj == 4 {
		goto dK
	}
	*(*int64)(unsafe.Add(a, uint64(c+528))) = 397731
	*(*int32)(unsafe.Add(a, uint64(c)+520)) = 792
	*(*int64)(unsafe.Add(a, uint64(c)+512)) = 397714
	nh = c + 512
	wV = m.G0
	ni = 16
	c4 = wV - ni
	m.G0 = c4
	if guarded && uint64(c4) >= m.MaxMem || !guarded && uint64(c4)|(m.MemSize.Load()-uint64(c4+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c4)+8)) = nh
	m.StepsLeft = b - 1
	Fn1592(m, 397685, nh)
	a = m.M
	b = m.StepsLeft
	m.G0 = c4 + ni
	m.StepsLeft = b - 1
	Fn424(m, 397763, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	kb = l0 + 1032
	ox = base.I32_wrap_i64(e6)
	fA = l0 + 48
	g = j8
	cr = 0
	cs = hk
	dn = 0
	do = gY
	b9 = -1
	dp = gY
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yN = int32(*(*uint8)(unsafe.Add(a, uint64(l0))))
	if yN&2 != 0 {
		goto dN
	}
	if cr == 0 {
		goto dO
	}
	fF = cr
	B = cs
	g4 = dn
	ii = do
	g5 = dp
dP:
	m.StepsLeft = b - 1
	ij = Fn6515(m, l0, c+840)
	a = m.M
	b = m.StepsLeft
	if ij != 0 {
		goto dQ
	}
	oJ = 1
	sM = 0
	zb = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(d+140))), base.Ui32(oJ)))
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	fI = *(*int64)(unsafe.Add(a, uint64(g)))
	if guarded && uint64(fI+88) >= m.MaxMem || !guarded && uint64(fI+88)|(m.MemSize.Load()-uint64(fI+88+4)) >= 1<<48 {
		panic(oob{})
	}
	zc = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(fI+88))), base.Ui32(oJ)))
	fJ = *(*int64)(unsafe.Add(a, uint64(g)))
	if guarded && uint64(fJ) >= m.MaxMem || !guarded && uint64(fJ)|(m.MemSize.Load()-uint64(fJ+8)) >= 1<<48 {
		panic(oob{})
	}
	sN = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(fJ))), base.Ui64(int64(262144))))
	cy = bo + base.I64_extend_i32_s(g4)<<3
	sO = *(*int64)(unsafe.Add(a, uint64(c)+840))
	sP = m.G0
	I = sP - 32
	m.G0 = I
	dX = *(*int64)(unsafe.Add(a, uint64(d)))
	C = *(*int64)(unsafe.Add(a, uint64(g)))
	if guarded && uint64(C) >= m.MaxMem || !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+8)) >= 1<<48 {
		panic(oob{})
	}
	sQ = *(*int64)(unsafe.Add(a, uint64(C)))
	if sQ&4194304 != sM {
		goto dR
	}
	cF = 16
	if guarded && uint64(I+cF) >= m.MaxMem || !guarded && uint64(I+cF)|(m.MemSize.Load()-uint64(I+cF+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(I+cF))) = 399327
	if guarded && uint64(I) >= m.MaxMem || !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(I)+8)) = 362
	*(*int64)(unsafe.Add(a, uint64(I))) = 399309
	ts = m.G0
	cG = ts - cF
	m.G0 = cG
	if guarded && uint64(cG) >= m.MaxMem || !guarded && uint64(cG)|(m.MemSize.Load()-uint64(cG+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cG)+8)) = I
	m.StepsLeft = b - 1
	Fn1592(m, 399280, I)
	a = m.M
	b = m.StepsLeft
	m.G0 = cG + cF
	m.StepsLeft = b - 1
	Fn424(m, 399362, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
co:
	fz = d + 40
	j8 = *(*int64)(unsafe.Add(a, uint64(fz)))
	if j8 != 0 {
		goto dL
	}
	iz = -1
	goto O
dS:
	iz = hh
	goto O
n:
	if fY != 0 {
		g = fY
		cr = hH
		cs = hI
		dn = iw
		do = ix
		b9 = hh
		dp = iy
		goto dM
	}
	goto dS
P:
	tS = *(*int64)(unsafe.Add(a, uint64(fz)))
	fY = tS
	hH = lf
	hI = lg
	iw = pk
	ix = pl
	hh = pm
	iy = pn
	goto n
Q:
	lf = 0
	lg = le
	pk = 0
	pl = ph
	pm = pi
	pn = pj
	goto P
dT:
	*(*int64)(unsafe.Add(a, uint64(c+576))) = 397731
	*(*int32)(unsafe.Add(a, uint64(c)+568)) = 632
	*(*int64)(unsafe.Add(a, uint64(c)+560)) = 397714
	lc = c + 560
	tR = m.G0
	ld = 16
	cJ = tR - ld
	m.G0 = cJ
	if guarded && uint64(cJ) >= m.MaxMem || !guarded && uint64(cJ)|(m.MemSize.Load()-uint64(cJ+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cJ)+8)) = lc
	m.StepsLeft = b - 1
	Fn1592(m, 397685, lc)
	a = m.M
	b = m.StepsLeft
	m.G0 = cJ + ld
	m.StepsLeft = b - 1
	Fn424(m, 397763, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if 0 < it {
		goto dU
	}
	pg = b9
dV:
	m.StepsLeft = b - 1
	Fn164(m)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if guarded && uint64(aB+8) >= m.MaxMem || !guarded && uint64(aB+8)|(m.MemSize.Load()-uint64(aB+8+4)) >= 1<<48 {
		panic(oob{})
	}
	z0 = *(*int32)(unsafe.Add(a, uint64(aB+8)))
	if z0 != 0 {
		goto o
	}
	if guarded && uint64(aB) >= m.MaxMem || !guarded && uint64(aB)|(m.MemSize.Load()-uint64(aB+8)) >= 1<<48 {
		panic(oob{})
	}
	tP = *(*int64)(unsafe.Add(a, uint64(aB)))
	if tP&16 == 0 {
		goto o
	}
	z1 = m.G2
	if z1 == 0 {
		goto o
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
	tQ = *(*int64)(unsafe.Add(a, uint64(aB)))
	if tQ&16 != 0 {
		goto dW
	}
dX:
	le = k2
	ph = pb
	pi = pg
	pj = pc
	goto Q
S:
	bO = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if guarded && uint64(bO+4) >= m.MaxMem || !guarded && uint64(bO+4)|(m.MemSize.Load()-uint64(bO+4+4)) >= 1<<48 {
		panic(oob{})
	}
	zR = *(*int32)(unsafe.Add(a, uint64(bO+4)))
	if zR == 50331648 {
		goto T
	}
	if !guarded && uint64(bO+43)|(m.MemSize.Load()-uint64(bO+43+1)) >= 1<<48 {
		panic(oob{})
	}
	zS = int32(*(*uint8)(unsafe.Add(a, uint64(bO+43))))
	if zS&24 == 0 {
		goto T
	}
	ed = kZ + 40
	if guarded && uint64(ed) >= m.MaxMem || !guarded && uint64(ed)|(m.MemSize.Load()-uint64(ed+8)) >= 1<<48 {
		panic(oob{})
	}
	tz = *(*int64)(unsafe.Add(a, uint64(ed)))
	k1 = l0 + 912
	tA = int64(*(*int32)(unsafe.Add(a, uint64(k1))))
	ee = tz + tA - 4
	if guarded && uint64(ee) >= m.MaxMem || !guarded && uint64(ee)|(m.MemSize.Load()-uint64(ee+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(ee))) = 0
	if !guarded && uint64(l0+1336)|(m.MemSize.Load()-uint64(l0+1336+4)) >= 1<<48 {
		panic(oob{})
	}
	zT = *(*int32)(unsafe.Add(a, uint64(l0+1336)))
	tB = *(*int64)(unsafe.Add(a, uint64(ed)))
	tC = int64(*(*uint32)(unsafe.Add(a, uint64(k1))))
	m.StepsLeft = b - 1
	o9 = Fn8809(m, zT, tB, tC)
	a = m.M
	b = m.StepsLeft
	pa = 16711935
	*(*int32)(unsafe.Add(a, uint64(ee))) = base.I32_rotr(o9&pa, int32(8)) | base.I32_rotr(o9, int32(24))&pa
T:
	k2 = k0
	it = o6
	pb = o7
	pc = o8
	goto R
dN:
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	fB = *(*int64)(unsafe.Add(a, uint64(g)))
	sd = 0
	if guarded && uint64(fB) >= m.MaxMem || !guarded && uint64(fB)|(m.MemSize.Load()-uint64(fB+8)) >= 1<<48 {
		panic(oob{})
	}
	se = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(fB))), base.Ui64(int64(-4194305))))
	if !guarded && uint64(g+24)|(m.MemSize.Load()-uint64(g+24+8)) >= 1<<48 {
		panic(oob{})
	}
	sf = *(*int64)(unsafe.Add(a, uint64(g+24)))
	if sf == sd {
		goto dY
	}
	dU = 104
dZ:
	if guarded && uint64(g+dU) >= m.MaxMem || !guarded && uint64(g+dU)|(m.MemSize.Load()-uint64(g+dU+8)) >= 1<<48 {
		panic(oob{})
	}
	ct = *(*int64)(unsafe.Add(a, uint64(g+dU)))
	if ct == 0 {
		goto U
	}
	if guarded && uint64(ct+8) >= m.MaxMem || !guarded && uint64(ct+8)|(m.MemSize.Load()-uint64(ct+8+8)) >= 1<<48 {
		panic(oob{})
	}
	kc = *(*int64)(unsafe.Add(a, uint64(ct+8)))
	if kc == 0 {
		goto U
	}
	sg = *(*int64)(unsafe.Add(a, uint64(g)))
	m.StepsLeft = b - 1
	m.T0[kc].(func(*base.Module, int64, int64))(m, ct, sg)
	a = m.M
	b = m.StepsLeft
U:
	sh = 0
	hz = g + 8
	m.StepsLeft = b - 1
	Fn1532(m, hz)
	a = m.M
	b = m.StepsLeft
	hA = l0 + 1004
	m.StepsLeft = b - 1
	Fn1532(m, hA)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	yO = Fn6489(m, g)
	a = m.M
	b = m.StepsLeft
	yP = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(hz)), 65535, base.Ui32(int32(1))))
	yQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[8]))))
	if yQ != 0 {
		goto d0
	}
d1:
	si = 0
	yR = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(hA)), 65535, base.Ui32(int32(1))))
	yS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[8]))))
	if yS != 0 {
		goto d2
	}
d3:
	if yO != 0 {
		goto d4
	}
d5:
	kd = *(*int64)(unsafe.Add(a, uint64(fz)))
	if kd != 0 {
		fY = kd
		hH = cr
		hI = cs
		iw = dn
		ix = do
		hh = b9
		iy = dp
		goto n
	}
	if cr != 0 {
		kZ = cr
		k0 = cs
		o6 = dn
		o7 = do
		o8 = dp
		goto S
	}
	k2 = cs
	it = dn
	pb = do
	pc = dp
	goto R
dY:
	dU = 96
	goto dZ
d0:
	m.StepsLeft = b - 1
	Fn227(m, hz)
	a = m.M
	b = m.StepsLeft
	goto d1
d2:
	m.StepsLeft = b - 1
	Fn227(m, hA)
	a = m.M
	b = m.StepsLeft
	goto d3
d4:
	m.StepsLeft = b - 1
	Fn6540(m, g)
	a = m.M
	b = m.StepsLeft
	goto d5
dO:
	if dn != 0 {
		goto dT
	}
	hB = 0
	sj = m.G0
	aQ = sj - 16
	m.G0 = aQ
	aw = *(*int64)(unsafe.Add(a, uint64(d)))
	if guarded && uint64(aQ) >= m.MaxMem || !guarded && uint64(aQ)|(m.MemSize.Load()-uint64(aQ+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aQ)+8)) = hB
	m.StepsLeft = b - 1
	yT = Fn6515(m, aw, aQ+8)
	a = m.M
	b = m.StepsLeft
	if yT != 0 {
		q = hB
		goto V
	}
	if guarded && uint64(aw+904) >= m.MaxMem || !guarded && uint64(aw+904)|(m.MemSize.Load()-uint64(aw+904+8)) >= 1<<48 {
		panic(oob{})
	}
	dV = *(*int64)(unsafe.Add(a, uint64(aw+904)))
	sk = *(*int64)(unsafe.Add(a, uint64(aQ)+8))
	if !guarded && uint64(aw+912)|(m.MemSize.Load()-uint64(aw+912+4)) >= 1<<48 {
		panic(oob{})
	}
	yU = *(*int32)(unsafe.Add(a, uint64(aw+912)))
	aR = 56
	if guarded && uint64(dV+aR) >= m.MaxMem || !guarded && uint64(dV+aR)|(m.MemSize.Load()-uint64(dV+aR+8)) >= 1<<48 {
		panic(oob{})
	}
	fC = *(*int64)(unsafe.Add(a, uint64(dV+aR)))
	if guarded && uint64(fC+aR) >= m.MaxMem || !guarded && uint64(fC+aR)|(m.MemSize.Load()-uint64(fC+aR+4)) >= 1<<48 {
		panic(oob{})
	}
	yV = *(*int32)(unsafe.Add(a, uint64(fC+aR)))
	m.StepsLeft = b - 1
	O = Fn5012(m, dV, sk, yU, yV&-32905|32776)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		q = hB
		goto V
	}
	sl = 0
	yW = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(d+140))), base.Ui32(int32(1))))
	if guarded && uint64(O) >= m.MaxMem || !guarded && uint64(O)|(m.MemSize.Load()-uint64(O+8)) >= 1<<48 {
		panic(oob{})
	}
	sm = *(*int64)(unsafe.Add(a, uint64(O)))
	if sm&4 == sl {
		goto d6
	}
d7:
	m.StepsLeft = b - 1
	Fn4985(m, O)
	a = m.M
	b = m.StepsLeft
d8:
	cu = O + 40
	kf = int64(*(*int32)(unsafe.Add(a, uint64(aw+912))))
	if kf != 0 {
		goto d9
	}
ea:
	if !guarded && uint64(cu)|(m.MemSize.Load()-uint64(cu+8)) >= 1<<48 {
		panic(oob{})
	}
	ah = *(*int64)(unsafe.Add(a, uint64(cu)))
	if guarded && uint64(ah) >= m.MaxMem || !guarded && uint64(ah)|(m.MemSize.Load()-uint64(ah+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(ah))) = -1741079616
	oy = 24
	ig = 16711935
	oz = 1
	oA = 8
	if !guarded && uint64(ah+4)|(m.MemSize.Load()-uint64(ah+4+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(ah+4))) = base.I32_rotr(int32(1), oy)&ig | base.I32_rotr(oz, oA)
	fD = 8
	oB = *(*int32)(unsafe.Add(a, uint64(d+fD)))
	if !guarded && uint64(ah+fD)|(m.MemSize.Load()-uint64(ah+fD+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(ah+fD))) = base.I32_rotr(oB&ig, oA) | base.I32_rotr(oB, oy)&ig
	sq = *(*int64)(unsafe.Add(a, uint64(O)))
	if base.I32_wrap_i64(sq)&oz == 0 {
		goto eb
	}
ec:
	m.StepsLeft = b - 1
	Fn4986(m, O)
	a = m.M
	b = m.StepsLeft
	q = O
V:
	m.G0 = aQ + 16
	if q == 0 {
		goto ed
	}
	if guarded && uint64(q+32) >= m.MaxMem || !guarded && uint64(q+32)|(m.MemSize.Load()-uint64(q+32+4)) >= 1<<48 {
		panic(oob{})
	}
	y3 = *(*int32)(unsafe.Add(a, uint64(q+32)))
	if !guarded && uint64(q+40)|(m.MemSize.Load()-uint64(q+40+8)) >= 1<<48 {
		panic(oob{})
	}
	sy = *(*int64)(unsafe.Add(a, uint64(q+40)))
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+8)) >= 1<<48 {
		panic(oob{})
	}
	sz = *(*int64)(unsafe.Add(a, uint64(q)))
	if sz&262144 == 0 {
		goto ee
	}
ef:
	sB = *(*int64)(unsafe.Add(a, uint64(q)))
	if sB&2 == 0 {
		goto eg
	}
eh:
	if guarded && uint64(bo) >= m.MaxMem || !guarded && uint64(bo)|(m.MemSize.Load()-uint64(bo+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bo))) = q
	dW = *(*int64)(unsafe.Add(a, uint64(c)+728))
	cw = q - -64
	*(*int64)(unsafe.Add(a, uint64(c)+728)) = cw
	if !guarded && uint64(q+72)|(m.MemSize.Load()-uint64(q+72+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(q+72))) = dW
	if guarded && uint64(cw) >= m.MaxMem || !guarded && uint64(cw)|(m.MemSize.Load()-uint64(cw+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cw))) = c + 720
	if guarded && uint64(dW) >= m.MaxMem || !guarded && uint64(dW)|(m.MemSize.Load()-uint64(dW+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dW))) = cw
	oF = 1
	fF = q
	B = sy + 12
	g4 = oF
	ii = y3 - 12
	g5 = oF
	goto dP
d6:
	ke = 4
	sn = 0
	so = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(O))), base.Ui64(ke)))
	if so&ke == sn {
		goto d8
	}
	goto d7
d9:
	if !guarded && uint64(cu)|(m.MemSize.Load()-uint64(cu+8)) >= 1<<48 {
		panic(oob{})
	}
	sp = *(*int64)(unsafe.Add(a, uint64(cu)))
	base.MemoryFill64(m, sp, int32(0), kf)
	goto ea
eb:
	sr = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(O))), base.Ui64(int64(1))))
	goto ec
ed:
	ss = m.G0
	kg = 16
	bF = ss - kg
	m.G0 = bF
	kh = l0 + kg
	m.StepsLeft = b - 1
	Fn1488(m, kh)
	a = m.M
	b = m.StepsLeft
	ki = l0 + 56
	m.StepsLeft = b - 1
	Fn1544(m, ki)
	a = m.M
	b = m.StepsLeft
	yX = int32(*(*uint8)(unsafe.Add(a, uint64(l0))))
	if yX&2 != 0 {
		goto ei
	}
	if guarded && uint64(bF) >= m.MaxMem || !guarded && uint64(bF)|(m.MemSize.Load()-uint64(bF+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bF))) = l0 + 928
	m.StepsLeft = b - 1
	Fn1568(m, 399892, bF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint64(l0+8))) = -5
	st = *(*int64)(unsafe.Add(a, uint64(l0)))
	*(*int64)(unsafe.Add(a, uint64(l0))) = st | 2
	aS = *(*int64)(unsafe.Add(a, uint64(l0+96)))
	if aS == 0 {
		goto W
	}
	if guarded && uint64(aS+8) >= m.MaxMem || !guarded && uint64(aS+8)|(m.MemSize.Load()-uint64(aS+8+4)) >= 1<<48 {
		panic(oob{})
	}
	oC = *(*int32)(unsafe.Add(a, uint64(aS+8)))
	kj = l0 + 1028
	yZ = *(*int32)(unsafe.Add(a, uint64(kj)))
	if oC == yZ {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint64(kj))) = oC
	su = *(*int64)(unsafe.Add(a, _consts[6]))
	if !guarded && uint64(aS+104)|(m.MemSize.Load()-uint64(aS+104+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aS+104))) = su
	m.StepsLeft = b - 1
	y0 = Fn1394(m, l0+168, 3, 1, 0)
	a = m.M
	b = m.StepsLeft
W:
	y1 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0+56))) = uint8(y1)
	fE = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	cv = *(*int64)(unsafe.Add(a, uint64(l0+40)))
	if guarded && uint64(cv) >= m.MaxMem || !guarded && uint64(cv)|(m.MemSize.Load()-uint64(cv+8)) >= 1<<48 {
		panic(oob{})
	}
	sv = *(*int64)(unsafe.Add(a, uint64(cv)))
	if sv&4 != 0 {
		goto ej
	}
	kk = 4
	sw = 0
	sx = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(cv))), base.Ui64(kk)))
	if sx&kk == sw {
		goto ek
	}
ej:
	m.StepsLeft = b - 1
	Fn4985(m, cv)
	a = m.M
	b = m.StepsLeft
ek:
	ih = *(*int32)(unsafe.Add(a, uint64(l0+8)))
	oD = 16711935
	if ih != -108 {
		goto el
	}
	oE = 0
em:
	if guarded && uint64(fE+32) >= m.MaxMem || !guarded && uint64(fE+32)|(m.MemSize.Load()-uint64(fE+32+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(fE+32))) = oE
	m.StepsLeft = b - 1
	y2 = Fn6519(m, l0, 131072)
	a = m.M
	b = m.StepsLeft
en:
	m.StepsLeft = b - 1
	Fn1491(m, kh)
	a = m.M
	b = m.StepsLeft
	m.G0 = bF + 16
	le = cs
	ph = do
	pi = b9
	pj = dp
	goto Q
ei:
	yY = 0
	*(*uint8)(unsafe.Add(a, uint64(ki))) = uint8(yY)
	goto en
el:
	oE = base.I32_rotr(ih&oD, int32(8)) | base.I32_rotr(ih, int32(24))&oD
	goto em
ee:
	sA = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(q))), base.Ui64(int64(262144))))
	goto ef
eg:
	sC = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(q))), base.Ui64(int64(2))))
	goto eh
dQ:
	sD = m.G0
	kl = 16
	bG = sD - kl
	m.G0 = bG
	km = l0 + kl
	m.StepsLeft = b - 1
	Fn1488(m, km)
	a = m.M
	b = m.StepsLeft
	kn = l0 + 56
	m.StepsLeft = b - 1
	Fn1544(m, kn)
	a = m.M
	b = m.StepsLeft
	y4 = int32(*(*uint8)(unsafe.Add(a, uint64(l0))))
	if y4&2 != 0 {
		goto eo
	}
	if guarded && uint64(bG) >= m.MaxMem || !guarded && uint64(bG)|(m.MemSize.Load()-uint64(bG+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bG))) = l0 + 928
	m.StepsLeft = b - 1
	Fn1568(m, 399892, bG)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint64(l0+8))) = ij
	sH = *(*int64)(unsafe.Add(a, uint64(l0)))
	*(*int64)(unsafe.Add(a, uint64(l0))) = sH | 2
	aT = *(*int64)(unsafe.Add(a, uint64(l0+96)))
	if aT == 0 {
		goto X
	}
	if guarded && uint64(aT+8) >= m.MaxMem || !guarded && uint64(aT+8)|(m.MemSize.Load()-uint64(aT+8+4)) >= 1<<48 {
		panic(oob{})
	}
	oG = *(*int32)(unsafe.Add(a, uint64(aT+8)))
	kp = l0 + 1028
	y7 = *(*int32)(unsafe.Add(a, uint64(kp)))
	if oG == y7 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint64(kp))) = oG
	sI = *(*int64)(unsafe.Add(a, _consts[6]))
	if !guarded && uint64(aT+104)|(m.MemSize.Load()-uint64(aT+104+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aT+104))) = sI
	m.StepsLeft = b - 1
	y8 = Fn1394(m, l0+168, 3, 1, 0)
	a = m.M
	b = m.StepsLeft
X:
	y9 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0+56))) = uint8(y9)
	hD = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	bI = *(*int64)(unsafe.Add(a, uint64(l0+40)))
	if guarded && uint64(bI) >= m.MaxMem || !guarded && uint64(bI)|(m.MemSize.Load()-uint64(bI+8)) >= 1<<48 {
		panic(oob{})
	}
	sJ = *(*int64)(unsafe.Add(a, uint64(bI)))
	if sJ&4 != 0 {
		fG = bI
		fH = hD
		goto p
	}
	kq = 4
	sK = 0
	sL = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(bI))), base.Ui64(kq)))
	if sL&kq == sK {
		cx = hD
		goto Y
	}
	fG = bI
	fH = hD
p:
	m.StepsLeft = b - 1
	Fn4985(m, fG)
	a = m.M
	b = m.StepsLeft
	cx = fH
Y:
	ik = *(*int32)(unsafe.Add(a, uint64(l0+8)))
	oH = 16711935
	if ik != -108 {
		goto ep
	}
	oI = 0
eq:
	if guarded && uint64(cx+32) >= m.MaxMem || !guarded && uint64(cx+32)|(m.MemSize.Load()-uint64(cx+32+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(cx+32))) = oI
	m.StepsLeft = b - 1
	za = Fn6519(m, l0, 131072)
	a = m.M
	b = m.StepsLeft
Z:
	m.StepsLeft = b - 1
	Fn1491(m, km)
	a = m.M
	b = m.StepsLeft
	m.G0 = bG + 16
	lf = fF
	lg = B
	pk = g4
	pl = ii
	pm = b9
	pn = g5
	goto P
eo:
	y5 = *(*int32)(unsafe.Add(a, uint64(l0+8)))
	y6 = 0
	*(*uint8)(unsafe.Add(a, uint64(kn))) = uint8(y6)
	if ij != -108 {
		goto Z
	}
	if y5 == -108 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint64(l0+8))) = -108
	hC = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	bH = *(*int64)(unsafe.Add(a, uint64(l0+40)))
	if guarded && uint64(bH) >= m.MaxMem || !guarded && uint64(bH)|(m.MemSize.Load()-uint64(bH+8)) >= 1<<48 {
		panic(oob{})
	}
	sE = *(*int64)(unsafe.Add(a, uint64(bH)))
	if sE&4 != 0 {
		fG = bH
		fH = hC
		goto p
	}
	ko = 4
	sF = 0
	sG = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(bH))), base.Ui64(ko)))
	if sG&ko != sF {
		fG = bH
		fH = hC
		goto p
	}
	cx = hC
	goto Y
ep:
	oI = base.I32_rotr(ik&oH, int32(8)) | base.I32_rotr(ik, int32(24))&oH
	goto eq
er:
	d9 = *(*int64)(unsafe.Add(a, uint64(c)+744))
	ea = *(*int64)(unsafe.Add(a, uint64(cy)))
	cH = ea - -64
	*(*int64)(unsafe.Add(a, uint64(c)+744)) = cH
	if guarded && uint64(ea+72) >= m.MaxMem || !guarded && uint64(ea+72)|(m.MemSize.Load()-uint64(ea+72+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ea+72))) = d9
	if guarded && uint64(cH) >= m.MaxMem || !guarded && uint64(cH)|(m.MemSize.Load()-uint64(cH+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cH))) = c + 736
	if guarded && uint64(d9) >= m.MaxMem || !guarded && uint64(d9)|(m.MemSize.Load()-uint64(d9+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d9))) = cH
	fT = *(*int64)(unsafe.Add(a, uint64(g)))
	if guarded && uint64(fT+24) >= m.MaxMem || !guarded && uint64(fT+24)|(m.MemSize.Load()-uint64(fT+24+8)) >= 1<<48 {
		panic(oob{})
	}
	kM = *(*int64)(unsafe.Add(a, uint64(fT+24)))
	oR = base.I32_wrap_i64(kM)
	oS = 16711935
	if guarded && uint64(B) >= m.MaxMem || !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(B))) = base.I32_rotr(oR&oS, int32(8)) | base.I32_rotr(oR, int32(24))&oS
	bJ = *(*int64)(unsafe.Add(a, uint64(fA)))
	if guarded && uint64(bJ+4) >= m.MaxMem || !guarded && uint64(bJ+4)|(m.MemSize.Load()-uint64(bJ+4+4)) >= 1<<48 {
		panic(oob{})
	}
	zq = *(*int32)(unsafe.Add(a, uint64(bJ+4)))
	if zq == 50331648 {
		goto aa
	}
	if !guarded && uint64(bJ+43)|(m.MemSize.Load()-uint64(bJ+43+1)) >= 1<<48 {
		panic(oob{})
	}
	zr = int32(*(*uint8)(unsafe.Add(a, uint64(bJ+43))))
	if zr&2 == 0 {
		goto aa
	}
	oT = base.I32_wrap_i64(int64(uint64(kM) >> 32))
	oU = 16711935
	if !guarded && uint64(B+8)|(m.MemSize.Load()-uint64(B+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(B+8))) = base.I32_rotr(oT&oU, int32(8)) | base.I32_rotr(oT, int32(24))&oU
aa:
	eb = B + 6
	if io != 0 {
		goto es
	}
	ip = 0
et:
	if g5 != 0 {
		goto eu
	}
	oV = ip | 512
ev:
	if !guarded && uint64(eb)|(m.MemSize.Load()-uint64(eb+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(eb))) = uint16(oV)
	bK = *(*int64)(unsafe.Add(a, uint64(fA)))
	if guarded && uint64(bK+4) >= m.MaxMem || !guarded && uint64(bK+4)|(m.MemSize.Load()-uint64(bK+4+4)) >= 1<<48 {
		panic(oob{})
	}
	zs = *(*int32)(unsafe.Add(a, uint64(bK+4)))
	if zs == 50331648 {
		goto q
	}
	if !guarded && uint64(bK+43)|(m.MemSize.Load()-uint64(bK+43+1)) >= 1<<48 {
		panic(oob{})
	}
	zt = int32(*(*uint8)(unsafe.Add(a, uint64(bK+43))))
	if zt&24 == 0 {
		goto q
	}
	ax = *(*int64)(unsafe.Add(a, uint64(cy)))
	oW = *(*int32)(unsafe.Add(a, uint64(d+8)))
	oX = 16711935
	*(*int32)(unsafe.Add(a, uint64(c)+680)) = base.I32_rotr(oW&oX, int32(8)) | base.I32_rotr(oW, int32(24))&oX
	if guarded && uint64(ax+40) >= m.MaxMem || !guarded && uint64(ax+40)|(m.MemSize.Load()-uint64(ax+40+8)) >= 1<<48 {
		panic(oob{})
	}
	tt = *(*int64)(unsafe.Add(a, uint64(ax+40)))
	kN = 0
	if guarded && uint64(ax+16) >= m.MaxMem || !guarded && uint64(ax+16)|(m.MemSize.Load()-uint64(ax+16+8)) >= 1<<48 {
		panic(oob{})
	}
	ay = *(*int64)(unsafe.Add(a, uint64(ax+16)))
	if guarded && uint64(ay) >= m.MaxMem || !guarded && uint64(ay)|(m.MemSize.Load()-uint64(ay+8)) >= 1<<48 {
		panic(oob{})
	}
	tu = *(*int64)(unsafe.Add(a, uint64(ay)))
	if tu&64 != kN {
		goto ew
	}
	kO = kN
ex:
	tw = *(*int64)(unsafe.Add(a, _consts[35]))
	if !guarded && uint64(l0+1336)|(m.MemSize.Load()-uint64(l0+1336+4)) >= 1<<48 {
		panic(oob{})
	}
	zu = *(*int32)(unsafe.Add(a, uint64(l0+1336)))
	if guarded {
		if uint64(c+680)+1 >= m.MaxMem {
			panic(oob{})
		}
		if uint64(c+680) >= m.MaxMem {
			panic(oob{})
		}
	}
	dq = zu
	aX = c + 680
	kP = 4
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(aX+1)|(m.MemSize.Load()-uint64(aX+1+1)) >= 1<<48 {
		panic(oob{})
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint64(aX+1))))
	if !guarded && uint64(aX)|(m.MemSize.Load()-uint64(aX+1)) >= 1<<48 {
		panic(oob{})
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint64(aX))))
	bh = 255
	aj = 2
	aY = 516864
	if guarded && uint64(base.I64_extend_i32_u(g7^dq&bh)<<(uint(aj)%64)+aY) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(g7^dq&bh)<<(uint(aj)%64)+aY)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(g7^dq&bh)<<(uint(aj)%64)+aY+4)) >= 1<<48 {
		panic(oob{})
	}
	zv = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(g7^dq&bh)<<(uint(aj)%64)+aY)))
	oY = 8
	eZ = zv ^ int32(uint32(dq)>>(uint(oY)%32))
	if guarded && uint64(base.I64_extend_i32_u(g6^eZ&bh)<<(uint(aj)%64)+aY) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(g6^eZ&bh)<<(uint(aj)%64)+aY)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(g6^eZ&bh)<<(uint(aj)%64)+aY+4)) >= 1<<48 {
		panic(oob{})
	}
	zw = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(g6^eZ&bh)<<(uint(aj)%64)+aY)))
	aH = zw ^ int32(uint32(eZ)>>(uint(oY)%32))
	kQ = kP - aj
	if kQ != 0 {
		dq = aH
		aX = aX + aj
		kP = kQ
		goto ey
	}
	aZ = (int64(4096)<<(uint(kO)%64)-1)&tt + (ay-tw)<<6
	bL = int64(*(*uint32)(unsafe.Add(a, uint64(ax+32))))
	if uint64(bL) < 16 {
		goto ab
	}
	zx = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if zx&1 == 0 {
		goto ab
	}
	if guarded {
		if uint64(aZ) >= m.MaxMem {
			panic(oob{})
		}
	}
	oZ = aH
	az = aZ
	kR = bL
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(az)|(m.MemSize.Load()-uint64(az+4)) >= 1<<48 {
		panic(oob{})
	}
	zy = *(*int32)(unsafe.Add(a, uint64(az)))
	z = zy ^ oZ
	bi = 8
	l = 255
	i = 2
	if guarded && uint64(base.I64_extend_i32_u(int32(uint32(z)>>(uint(bi)%32))&l)<<(uint(i)%64)+1113104) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(int32(uint32(z)>>(uint(bi)%32))&l)<<(uint(i)%64)+1113104)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(int32(uint32(z)>>(uint(bi)%32))&l)<<(uint(i)%64)+1113104+4)) >= 1<<48 {
		panic(oob{})
	}
	zz = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(int32(uint32(z)>>(uint(bi)%32))&l)<<(uint(i)%64)+1113104)))
	if guarded && uint64(base.I64_extend_i32_u(z&l)<<(uint(i)%64)+1114128) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(z&l)<<(uint(i)%64)+1114128)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(z&l)<<(uint(i)%64)+1114128+4)) >= 1<<48 {
		panic(oob{})
	}
	zA = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(z&l)<<(uint(i)%64)+1114128)))
	bj = 16
	if guarded && uint64(base.I64_extend_i32_u(int32(uint32(z)>>(uint(bj)%32))&l)<<(uint(i)%64)+1112080) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(int32(uint32(z)>>(uint(bj)%32))&l)<<(uint(i)%64)+1112080)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(int32(uint32(z)>>(uint(bj)%32))&l)<<(uint(i)%64)+1112080+4)) >= 1<<48 {
		panic(oob{})
	}
	zB = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(int32(uint32(z)>>(uint(bj)%32))&l)<<(uint(i)%64)+1112080)))
	bk = 24
	if guarded && uint64(base.I64_extend_i32_u(int32(uint32(z)>>(uint(bk)%32)))<<(uint(i)%64)+1111056) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(int32(uint32(z)>>(uint(bk)%32)))<<(uint(i)%64)+1111056)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(int32(uint32(z)>>(uint(bk)%32)))<<(uint(i)%64)+1111056+4)) >= 1<<48 {
		panic(oob{})
	}
	zC = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(int32(uint32(z)>>(uint(bk)%32)))<<(uint(i)%64)+1111056)))
	if !guarded && uint64(az+4)|(m.MemSize.Load()-uint64(az+4+4)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int32)(unsafe.Add(a, uint64(az+4)))
	if guarded && uint64(base.I64_extend_i32_u(A&l)<<(uint(i)%64)+1110032) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(A&l)<<(uint(i)%64)+1110032)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(A&l)<<(uint(i)%64)+1110032+4)) >= 1<<48 {
		panic(oob{})
	}
	zD = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(A&l)<<(uint(i)%64)+1110032)))
	if guarded && uint64(base.I64_extend_i32_u(int32(uint32(A)>>(uint(bi)%32))&l)<<(uint(i)%64)+1109008) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(int32(uint32(A)>>(uint(bi)%32))&l)<<(uint(i)%64)+1109008)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(int32(uint32(A)>>(uint(bi)%32))&l)<<(uint(i)%64)+1109008+4)) >= 1<<48 {
		panic(oob{})
	}
	zE = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(int32(uint32(A)>>(uint(bi)%32))&l)<<(uint(i)%64)+1109008)))
	if guarded && uint64(base.I64_extend_i32_u(int32(uint32(A)>>(uint(bj)%32))&l)<<(uint(i)%64)+1107984) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(int32(uint32(A)>>(uint(bj)%32))&l)<<(uint(i)%64)+1107984)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(int32(uint32(A)>>(uint(bj)%32))&l)<<(uint(i)%64)+1107984+4)) >= 1<<48 {
		panic(oob{})
	}
	zF = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(int32(uint32(A)>>(uint(bj)%32))&l)<<(uint(i)%64)+1107984)))
	if guarded && uint64(base.I64_extend_i32_u(int32(uint32(A)>>(uint(bk)%32)))<<(uint(i)%64)+1106960) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(int32(uint32(A)>>(uint(bk)%32)))<<(uint(i)%64)+1106960)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(int32(uint32(A)>>(uint(bk)%32)))<<(uint(i)%64)+1106960+4)) >= 1<<48 {
		panic(oob{})
	}
	zG = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(int32(uint32(A)>>(uint(bk)%32)))<<(uint(i)%64)+1106960)))
	iq = zz ^ zA ^ zB ^ zC ^ zD ^ zE ^ zF ^ zG
	kS = 8
	fU = az + kS
	fV = kR - kS
	if 7 < uint64(fV) {
		oZ = iq
		az = fU
		kR = fV
		goto ez
	}
	if fV == 0 {
		bm = iq
		goto f
	}
	if guarded {
		if uint64(az)+8 >= m.MaxMem {
			panic(oob{})
		}
	}
	dr = iq
	ec = 0
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(fU+ec)|(m.MemSize.Load()-uint64(fU+ec+1)) >= 1<<48 {
		panic(oob{})
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint64(fU+ec))))
	if guarded && uint64(base.I64_extend_i32_u(g8^dr&255)<<2+1106960) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(g8^dr&255)<<2+1106960)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(g8^dr&255)<<2+1106960+4)) >= 1<<48 {
		panic(oob{})
	}
	zH = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(g8^dr&255)<<2+1106960)))
	o0 = zH ^ int32(uint32(dr)>>8)
	kT = ec + 1
	if fV != kT {
		dr = o0
		ec = kT
		goto eA
	}
	bm = o0
f:
	bM = *(*int64)(unsafe.Add(a, uint64(fA)))
	if guarded && uint64(bM+4) >= m.MaxMem || !guarded && uint64(bM+4)|(m.MemSize.Load()-uint64(bM+4+4)) >= 1<<48 {
		panic(oob{})
	}
	zL = *(*int32)(unsafe.Add(a, uint64(bM+4)))
	if zL == 50331648 {
		goto ac
	}
	if !guarded && uint64(bM+43)|(m.MemSize.Load()-uint64(bM+43+1)) >= 1<<48 {
		panic(oob{})
	}
	zM = int32(*(*uint8)(unsafe.Add(a, uint64(bM+43))))
	if zM&16 == 0 {
		goto ac
	}
	o3 = 16711935
	if !guarded && uint64(B+12)|(m.MemSize.Load()-uint64(B+12+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(B+12))) = base.I32_rotr(bm, int32(24))&o3 | base.I32_rotr(bm&o3, int32(8))
q:
	is = g4 + 1
	o5 = ii - ox
	bN = B + base.I64_extend32_s(e6)
	if g5 != 0 {
		goto eB
	}
	hG = bN
	hc = o5
eC:
	if !guarded && uint64(l0+1168)|(m.MemSize.Load()-uint64(l0+1168+4)) >= 1<<48 {
		panic(oob{})
	}
	zO = *(*int32)(unsafe.Add(a, uint64(l0+1168)))
	if is == zO {
		goto ad
	}
	kY = *(*int64)(unsafe.Add(a, uint64(fz)))
	if kY == 0 {
		goto ad
	}
	if ox+nR+16 <= hc {
		fY = kY
		hH = fF
		hI = hG
		iw = is
		ix = hc
		hh = b9
		iy = 0
		goto n
	}
ad:
	zP = int32(*(*uint16)(unsafe.Add(a, uint64(eb))))
	zQ = zP | 2048
	*(*uint16)(unsafe.Add(a, uint64(eb))) = uint16(zQ)
	kZ = fF
	k0 = hG
	o6 = is
	o7 = hc
	o8 = 0
	goto S
dR:
	sR = *(*int64)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	j = Fn3490(m, sR, 36160)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto eD
	}
eE:
	if guarded && uint64(j+88) >= m.MaxMem || !guarded && uint64(j+88)|(m.MemSize.Load()-uint64(j+88+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(j+88))) = 1
	cD = g + 8
	m.StepsLeft = b - 1
	Fn1532(m, cD)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(g+24)|(m.MemSize.Load()-uint64(g+24+8)) >= 1<<48 {
		panic(oob{})
	}
	aW = *(*int64)(unsafe.Add(a, uint64(g+24)))
	if aW != 0 {
		goto eF
	}
	if !guarded && uint64(C+40)|(m.MemSize.Load()-uint64(C+40+8)) >= 1<<48 {
		panic(oob{})
	}
	s0 = *(*int64)(unsafe.Add(a, uint64(C+40)))
	W = *(*int64)(unsafe.Add(a, uint64(C+16)))
	if guarded && uint64(W) >= m.MaxMem || !guarded && uint64(W)|(m.MemSize.Load()-uint64(W+8)) >= 1<<48 {
		panic(oob{})
	}
	s1 = *(*int64)(unsafe.Add(a, uint64(W)))
	if s1&64 != 0 {
		goto eG
	}
	kx = 0
eH:
	ky = 4294967295
	kz = s0 & (int64(4096)<<(uint(kx)%64) + ky)
	kA = kz & ky
	if !guarded && m.MemSize.Load() < uint64(_consts[38]) {
		panic(oob{})
	}
	s3 = *(*int64)(unsafe.Add(a, _consts[35]))
	d4 = kA + (W-s3)<<6
	if !guarded && uint64(g+96)|(m.MemSize.Load()-uint64(g+96+8)) >= 1<<48 {
		panic(oob{})
	}
	cE = *(*int64)(unsafe.Add(a, uint64(g+96)))
	if cE == 0 {
		goto ae
	}
	if guarded && uint64(cE) >= m.MaxMem || !guarded && uint64(cE)|(m.MemSize.Load()-uint64(cE+8)) >= 1<<48 {
		panic(oob{})
	}
	kB = *(*int64)(unsafe.Add(a, uint64(cE)))
	if kB == 0 {
		goto ae
	}
	d5 = *(*int64)(unsafe.Add(a, uint64(g)))
	if guarded && uint64(d5+32) >= m.MaxMem || !guarded && uint64(d5+32)|(m.MemSize.Load()-uint64(d5+32+8)) >= 1<<48 {
		panic(oob{})
	}
	s4 = *(*int64)(unsafe.Add(a, uint64(d5+32)))
	m.StepsLeft = b - 1
	m.T0[kB].(func(*base.Module, int64, int64, int64, int64))(m, cE, d5, d4, s4)
	a = m.M
	b = m.StepsLeft
ae:
	if guarded && uint64(d4) >= m.MaxMem || !guarded && uint64(d4)|(m.MemSize.Load()-uint64(d4+4)) >= 1<<48 {
		panic(oob{})
	}
	zj = *(*int32)(unsafe.Add(a, uint64(d4)))
	if zj != -1741079616 {
		P = W
		hF = kz
		io = 0
		goto af
	}
	s5 = 0
	zk = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(cD)), 65535, base.Ui32(int32(1))))
	zl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[8]))))
	if zl != 0 {
		goto eI
	}
eJ:
	kC = C + 32
	s6 = *(*int64)(unsafe.Add(a, uint64(kC)))
	m.StepsLeft = b - 1
	fQ = Fn3506(m, s6, 35904)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1532(m, cD)
	a = m.M
	b = m.StepsLeft
	hE = g + 24
	s7 = *(*int64)(unsafe.Add(a, uint64(hE)))
	if s7 != 0 {
		goto eK
	}
	*(*int64)(unsafe.Add(a, uint64(hE))) = fQ
	kD = *(*int64)(unsafe.Add(a, uint64(kC)))
	if kD != 0 {
		goto eL
	}
eM:
	ta = *(*int64)(unsafe.Add(a, uint64(g+96)))
	if !guarded && uint64(g+104)|(m.MemSize.Load()-uint64(g+104+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+104))) = ta
	fR = fQ
eN:
	tb = *(*int64)(unsafe.Add(a, _consts[35]))
	d6 = tb + int64(uint64(fR)>>6)&288230376151711680
	if guarded && uint64(d6+8) >= m.MaxMem || !guarded && uint64(d6+8)|(m.MemSize.Load()-uint64(d6+8+8)) >= 1<<48 {
		panic(oob{})
	}
	kE = *(*int64)(unsafe.Add(a, uint64(d6+8)))
	kF = 1
	if kE&kF == 0 {
		goto eO
	}
	ai = kE - kF
eP:
	if guarded && uint64(ai) >= m.MaxMem || !guarded && uint64(ai)|(m.MemSize.Load()-uint64(ai+8)) >= 1<<48 {
		panic(oob{})
	}
	tc = *(*int64)(unsafe.Add(a, uint64(ai)))
	if tc&64 != 0 {
		goto eQ
	}
	kG = 0
eR:
	d7 = fR
	kH = ai
	kI = (int64(4096)<<(uint(kG)%64) + 4294967295) & fR
eS:
	if guarded && uint64(d7) >= m.MaxMem || !guarded && uint64(d7)|(m.MemSize.Load()-uint64(d7+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d7))) = 0
	P = kH
	hF = kI
	io = 1
af:
	kJ = hF & 4294967295
	kK = 0
	te = m.G0
	Q = te - 32
	m.G0 = Q
	if guarded && uint64(j+16) >= m.MaxMem || !guarded && uint64(j+16)|(m.MemSize.Load()-uint64(j+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(j+16))) = P
	if guarded && uint64(P) >= m.MaxMem || !guarded && uint64(P)|(m.MemSize.Load()-uint64(P+8)) >= 1<<48 {
		panic(oob{})
	}
	tf = *(*int64)(unsafe.Add(a, uint64(P)))
	if tf&64 != kK {
		goto eT
	}
	kL = kK
eU:
	if uint64(int64(4096)<<(uint(kL)%64)) <= uint64(kJ) {
		goto eV
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[38]) {
		panic(oob{})
	}
	th = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint64(j+40))) = (P-th)<<6 + kJ
	m.G0 = Q + 32
	fS = 32
	if !guarded && uint64(C+fS)|(m.MemSize.Load()-uint64(C+fS+8)) >= 1<<48 {
		panic(oob{})
	}
	ti = *(*int64)(unsafe.Add(a, uint64(C+fS)))
	*(*int64)(unsafe.Add(a, uint64(j+fS))) = ti
	if guarded && uint64(dX+904) >= m.MaxMem || !guarded && uint64(dX+904)|(m.MemSize.Load()-uint64(dX+904+8)) >= 1<<48 {
		panic(oob{})
	}
	tj = *(*int64)(unsafe.Add(a, uint64(dX+904)))
	*(*int64)(unsafe.Add(a, uint64(j+56))) = C
	*(*int64)(unsafe.Add(a, uint64(j+24))) = sO
	*(*int64)(unsafe.Add(a, uint64(j+48))) = tj
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	tk = *(*int64)(unsafe.Add(a, uint64(j)))
	if tk&16 == 0 {
		goto eW
	}
eX:
	tm = *(*int64)(unsafe.Add(a, uint64(j)))
	if tm&2 == 0 {
		goto eY
	}
eZ:
	if guarded && uint64(cy) >= m.MaxMem || !guarded && uint64(cy)|(m.MemSize.Load()-uint64(cy+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cy))) = j
	d8 = dX + 1004
	m.StepsLeft = b - 1
	Fn1532(m, d8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6483(m, g, d, 3)
	a = m.M
	b = m.StepsLeft
	to = 0
	if !guarded && uint64(d8)|(m.MemSize.Load()-uint64(d8+2)) >= 1<<48 {
		panic(oob{})
	}
	zm = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(d8)), 65535, base.Ui32(int32(1))))
	zn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[8]))))
	if zn != 0 {
		goto e0
	}
e1:
	tp = *(*int64)(unsafe.Add(a, uint64(C)))
	if tp&16777216 == 0 {
		goto e2
	}
e3:
	tr = 0
	zo = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(cD)), 65535, base.Ui32(int32(1))))
	zp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[8]))))
	if zp != 0 {
		goto e4
	}
e5:
	m.G0 = I + 32
	goto er
eD:
	if guarded && uint64(j+92) >= m.MaxMem || !guarded && uint64(j+92)|(m.MemSize.Load()-uint64(j+92+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(j+92))) = 0
	cz = j - -64
	if guarded && uint64(cz) >= m.MaxMem || !guarded && uint64(cz)|(m.MemSize.Load()-uint64(cz+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cz))) = cz
	if guarded && uint64(j+72) >= m.MaxMem || !guarded && uint64(j+72)|(m.MemSize.Load()-uint64(j+72+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(j+72))) = cz
	fK = m.G1
	dY = 12
	if guarded && uint64(fK+dY) >= m.MaxMem || !guarded && uint64(fK+dY)|(m.MemSize.Load()-uint64(fK+dY+4)) >= 1<<48 {
		panic(oob{})
	}
	fL = int64(*(*uint32)(unsafe.Add(a, uint64(fK+dY))))
	aU = 3
	aV = 12018992
	if guarded && uint64(fL<<(uint(aU)%64)+aV) >= m.MaxMem || !guarded && uint64(fL<<(uint(aU)%64)+aV)|(m.MemSize.Load()-uint64(fL<<(uint(aU)%64)+aV+8)) >= 1<<48 {
		panic(oob{})
	}
	sS = *(*int64)(unsafe.Add(a, uint64(fL<<(uint(aU)%64)+aV)))
	dZ = sS + 110672
	if guarded && uint64(dZ) >= m.MaxMem || !guarded && uint64(dZ)|(m.MemSize.Load()-uint64(dZ+4)) >= 1<<48 {
		panic(oob{})
	}
	zd = *(*int32)(unsafe.Add(a, uint64(dZ)))
	oK = 1
	*(*int32)(unsafe.Add(a, uint64(dZ))) = zd + oK
	sT = m.G1
	d0 = sT + dY
	if guarded && uint64(d0) >= m.MaxMem || !guarded && uint64(d0)|(m.MemSize.Load()-uint64(d0+4)) >= 1<<48 {
		panic(oob{})
	}
	fM = int64(*(*uint32)(unsafe.Add(a, uint64(d0))))
	if guarded && uint64(fM<<(uint(aU)%64)+aV) >= m.MaxMem || !guarded && uint64(fM<<(uint(aU)%64)+aV)|(m.MemSize.Load()-uint64(fM<<(uint(aU)%64)+aV+8)) >= 1<<48 {
		panic(oob{})
	}
	sU = *(*int64)(unsafe.Add(a, uint64(fM<<(uint(aU)%64)+aV)))
	d1 = sU + 110676
	if guarded && uint64(d1) >= m.MaxMem || !guarded && uint64(d1)|(m.MemSize.Load()-uint64(d1+4)) >= 1<<48 {
		panic(oob{})
	}
	oL = *(*int32)(unsafe.Add(a, uint64(d1)))
	*(*int32)(unsafe.Add(a, uint64(d1))) = oL + oK
	if 4096 <= oL {
		goto e6
	}
e7:
	goto eE
e6:
	fN = int64(*(*uint32)(unsafe.Add(a, uint64(d0))))
	if guarded && uint64(fN<<3+12018992) >= m.MaxMem || !guarded && uint64(fN<<3+12018992)|(m.MemSize.Load()-uint64(fN<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	fO = *(*int64)(unsafe.Add(a, uint64(fN<<3+12018992)))
	oM = 0
	if guarded && uint64(fO+110676) >= m.MaxMem || !guarded && uint64(fO+110676)|(m.MemSize.Load()-uint64(fO+110676+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(fO+110676))) = oM
	if !guarded && m.MemSize.Load() < uint64(_consts[39]) {
		panic(oob{})
	}
	sV = int64(*(*uint16)(unsafe.Add(a, _consts[26])))
	kr = 0
	il = oM
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = int64(-1) << (uint(kr) % 64) & sV
	if cA != 0 {
		goto e9
	}
	oQ = il
fa:
	sW = *(*int64)(unsafe.Add(a, _consts[40]))
	if !guarded && m.MemSize.Load() < uint64(_consts[41]) {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = base.B2i32(uint64(sW) < uint64(base.I64_extend_i32_s(oQ)))
	goto e7
e9:
	ze = base.B2i32(cA&255 == 0)
	if cA&255 == 0 {
		goto fb
	}
	cB = cA
fc:
	zf = base.B2i32(cB&15 == 0)
	if cB&15 == 0 {
		goto fd
	}
	cC = cB
fe:
	zg = base.B2i32(cC&3 == 0)
	if cC&3 == 0 {
		goto ff
	}
	ks = cC
fg:
	if cA&255 == 0 {
		goto fh
	}
	im = 0
fi:
	if cB&15 == 0 {
		goto fj
	}
	in = im
fk:
	if cC&3 == 0 {
		goto fl
	}
	oN = in
fm:
	oO = base.I32_wrap_i64(ks)&1 | oN ^ 1
	d2 = base.I64_extend_i32_u(oO)
	if guarded && uint64(d2<<3+12018992) >= m.MaxMem || !guarded && uint64(d2<<3+12018992)|(m.MemSize.Load()-uint64(d2<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	fP = *(*int64)(unsafe.Add(a, uint64(d2<<3+12018992)))
	if guarded && uint64(fP+110672) >= m.MaxMem || !guarded && uint64(fP+110672)|(m.MemSize.Load()-uint64(fP+110672+4)) >= 1<<48 {
		panic(oob{})
	}
	zh = *(*int32)(unsafe.Add(a, uint64(fP+110672)))
	oP = zh + il
	if uint32(oO) < 15 {
		kr = d2 + 1
		il = oP
		goto e8
	}
	oQ = oP
	goto fa
fb:
	cB = int64(uint64(cA) >> 8)
	goto fc
fd:
	cC = int64(uint64(cB) >> 4)
	goto fe
ff:
	ks = int64(uint64(cC) >> 2)
	goto fg
fh:
	im = 8
	goto fi
fj:
	in = im | 4
	goto fk
fl:
	oN = in | 2
	goto fm
eF:
	if !guarded && m.MemSize.Load() < uint64(_consts[38]) {
		panic(oob{})
	}
	sX = *(*int64)(unsafe.Add(a, _consts[35]))
	d3 = sX + int64(uint64(aW)>>6)&288230376151711680
	if guarded && uint64(d3+8) >= m.MaxMem || !guarded && uint64(d3+8)|(m.MemSize.Load()-uint64(d3+8+8)) >= 1<<48 {
		panic(oob{})
	}
	kt = *(*int64)(unsafe.Add(a, uint64(d3+8)))
	ku = 1
	if kt&ku == 0 {
		goto fn
	}
	V = kt - ku
fo:
	if guarded && uint64(V) >= m.MaxMem || !guarded && uint64(V)|(m.MemSize.Load()-uint64(V+8)) >= 1<<48 {
		panic(oob{})
	}
	sY = *(*int64)(unsafe.Add(a, uint64(V)))
	if sY&64 != 0 {
		goto fp
	}
	kv = 0
fq:
	kw = (int64(4096)<<(uint(kv)%64) + 4294967295) & aW
	if guarded && uint64(aW) >= m.MaxMem || !guarded && uint64(aW)|(m.MemSize.Load()-uint64(aW+4)) >= 1<<48 {
		panic(oob{})
	}
	zi = *(*int32)(unsafe.Add(a, uint64(aW)))
	if zi == -1741079616 {
		d7 = aW
		kH = V
		kI = kw
		goto eS
	}
	P = V
	hF = kw
	io = 0
	goto af
fn:
	V = d3
	goto fo
fp:
	if guarded && uint64(V - -64) >= m.MaxMem || !guarded && uint64(V - -64)|(m.MemSize.Load()-uint64(V - -64 + 1)) >= 1<<48 {
		panic(oob{})
	}
	sZ = int64(*(*uint8)(unsafe.Add(a, uint64(V - -64))))
	kv = sZ
	goto fq
eG:
	if guarded && uint64(W - -64) >= m.MaxMem || !guarded && uint64(W - -64)|(m.MemSize.Load()-uint64(W - -64 + 1)) >= 1<<48 {
		panic(oob{})
	}
	s2 = int64(*(*uint8)(unsafe.Add(a, uint64(W - -64))))
	kx = s2
	goto eH
eI:
	m.StepsLeft = b - 1
	Fn227(m, cD)
	a = m.M
	b = m.StepsLeft
	goto eJ
eK:
	m.StepsLeft = b - 1
	Fn3483(m, fQ)
	a = m.M
	b = m.StepsLeft
	s8 = *(*int64)(unsafe.Add(a, uint64(hE)))
	fR = s8
	goto eN
eL:
	s9 = *(*int64)(unsafe.Add(a, _consts[35]))
	base.MemoryCopy64(m, fQ, (W-s9)<<6+kA, kD)
	goto eM
eO:
	ai = d6
	goto eP
eQ:
	if guarded && uint64(ai - -64) >= m.MaxMem || !guarded && uint64(ai - -64)|(m.MemSize.Load()-uint64(ai - -64 + 1)) >= 1<<48 {
		panic(oob{})
	}
	td = int64(*(*uint8)(unsafe.Add(a, uint64(ai - -64))))
	kG = td
	goto eR
eT:
	if guarded && uint64(P - -64) >= m.MaxMem || !guarded && uint64(P - -64)|(m.MemSize.Load()-uint64(P - -64 + 1)) >= 1<<48 {
		panic(oob{})
	}
	tg = int64(*(*uint8)(unsafe.Add(a, uint64(P - -64))))
	kL = tg
	goto eU
eV:
	if guarded && uint64(Q+16) >= m.MaxMem || !guarded && uint64(Q+16)|(m.MemSize.Load()-uint64(Q+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(Q+16))) = 290513
	if guarded && uint64(Q) >= m.MaxMem || !guarded && uint64(Q)|(m.MemSize.Load()-uint64(Q+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(Q)+8)) = 1487
	*(*int64)(unsafe.Add(a, uint64(Q))) = 290358
	m.StepsLeft = b - 1
	Fn1568(m, 290329, Q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn424(m, 290399, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eW:
	tl = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(j))), base.Ui64(int64(16))))
	goto eX
eY:
	tn = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(j))), base.Ui64(int64(2))))
	goto eZ
e0:
	m.StepsLeft = b - 1
	Fn227(m, d8)
	a = m.M
	b = m.StepsLeft
	goto e1
e2:
	tq = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(C))), base.Ui64(int64(16777216))))
	goto e3
e4:
	m.StepsLeft = b - 1
	Fn227(m, cD)
	a = m.M
	b = m.StepsLeft
	goto e5
es:
	ip = 256
	goto et
eu:
	oV = ip
	goto ev
ew:
	if guarded && uint64(ay - -64) >= m.MaxMem || !guarded && uint64(ay - -64)|(m.MemSize.Load()-uint64(ay - -64 + 1)) >= 1<<48 {
		panic(oob{})
	}
	tv = int64(*(*uint8)(unsafe.Add(a, uint64(ay - -64))))
	kO = tv
	goto ex
ab:
	if bL == 0 {
		bm = aH
		goto f
	}
	if bL&1 == 0 {
		goto fr
	}
	if guarded && uint64(aZ) >= m.MaxMem || !guarded && uint64(aZ)|(m.MemSize.Load()-uint64(aZ+1)) >= 1<<48 {
		panic(oob{})
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint64(aZ))))
	if guarded && uint64(base.I64_extend_i32_u(g9^aH&255)<<2+516864) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(g9^aH&255)<<2+516864)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(g9^aH&255)<<2+516864+4)) >= 1<<48 {
		panic(oob{})
	}
	zI = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(g9^aH&255)<<2+516864)))
	kU = 1
	ir = zI ^ int32(uint32(aH)>>8)
	fW = aZ + kU
	kV = bL - kU
fs:
	if bL == 1 {
		bm = ir
		goto f
	}
	if guarded {
		if uint64(fW)+1 >= m.MaxMem {
			panic(oob{})
		}
		if uint64(fW) >= m.MaxMem {
			panic(oob{})
		}
	}
	ds = ir
	a0 = fW
	kW = kV
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(a0+1)|(m.MemSize.Load()-uint64(a0+1+1)) >= 1<<48 {
		panic(oob{})
	}
	ha = int32(*(*uint8)(unsafe.Add(a, uint64(a0+1))))
	if !guarded && uint64(a0)|(m.MemSize.Load()-uint64(a0+1)) >= 1<<48 {
		panic(oob{})
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint64(a0))))
	bl = 255
	ak = 2
	a1 = 516864
	if guarded && uint64(base.I64_extend_i32_u(hb^ds&bl)<<(uint(ak)%64)+a1) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(hb^ds&bl)<<(uint(ak)%64)+a1)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(hb^ds&bl)<<(uint(ak)%64)+a1+4)) >= 1<<48 {
		panic(oob{})
	}
	zJ = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(hb^ds&bl)<<(uint(ak)%64)+a1)))
	o1 = 8
	e0 = zJ ^ int32(uint32(ds)>>(uint(o1)%32))
	if guarded && uint64(base.I64_extend_i32_u(ha^e0&bl)<<(uint(ak)%64)+a1) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(ha^e0&bl)<<(uint(ak)%64)+a1)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(ha^e0&bl)<<(uint(ak)%64)+a1+4)) >= 1<<48 {
		panic(oob{})
	}
	zK = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(ha^e0&bl)<<(uint(ak)%64)+a1)))
	o2 = zK ^ int32(uint32(e0)>>(uint(o1)%32))
	kX = kW - ak
	if kX != 0 {
		ds = o2
		a0 = a0 + ak
		kW = kX
		goto ft
	}
	bm = o2
	goto f
fr:
	ir = aH
	fW = aZ
	kV = bL
	goto fs
ac:
	o4 = 8
	zN = bm<<(uint(o4)%32) | int32(uint32(bm&65280)>>(uint(o4)%32))
	*(*uint16)(unsafe.Add(a, uint64(B+4))) = uint16(zN)
	goto q
eB:
	tx = *(*int64)(unsafe.Add(a, uint64(kb)+8))
	if guarded && uint64(bN) >= m.MaxMem || !guarded && uint64(bN)|(m.MemSize.Load()-uint64(bN+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bN)+8)) = tx
	ty = *(*int64)(unsafe.Add(a, uint64(kb)))
	*(*int64)(unsafe.Add(a, uint64(bN))) = ty
	hG = bN + 16
	hc = o5 - 16
	goto eC
dU:
	if guarded {
		if uint64(bo) >= m.MaxMem {
			panic(oob{})
		}
	}
	ef = bo
	k3 = base.I64_extend_i32_u(it)
	aq = b9
fu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(ef)|(m.MemSize.Load()-uint64(ef+8)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(a, uint64(ef)))
	bP = *(*int64)(unsafe.Add(a, uint64(fA)))
	if guarded && uint64(bP+4) >= m.MaxMem || !guarded && uint64(bP+4)|(m.MemSize.Load()-uint64(bP+4+4)) >= 1<<48 {
		panic(oob{})
	}
	zU = *(*int32)(unsafe.Add(a, uint64(bP+4)))
	if zU == 50331648 {
		hg = aq
		goto ag
	}
	if !guarded && uint64(bP+39)|(m.MemSize.Load()-uint64(bP+39+1)) >= 1<<48 {
		panic(oob{})
	}
	zV = int32(*(*uint8)(unsafe.Add(a, uint64(bP+39))))
	if zV&1 == 0 {
		hg = aq
		goto ag
	}
	if guarded && uint64(t+40) >= m.MaxMem || !guarded && uint64(t+40)|(m.MemSize.Load()-uint64(t+40+8)) >= 1<<48 {
		panic(oob{})
	}
	tD = *(*int64)(unsafe.Add(a, uint64(t+40)))
	if guarded && uint64(t+16) >= m.MaxMem || !guarded && uint64(t+16)|(m.MemSize.Load()-uint64(t+16+8)) >= 1<<48 {
		panic(oob{})
	}
	aA = *(*int64)(unsafe.Add(a, uint64(t+16)))
	if guarded && uint64(aA) >= m.MaxMem || !guarded && uint64(aA)|(m.MemSize.Load()-uint64(aA+8)) >= 1<<48 {
		panic(oob{})
	}
	tE = *(*int64)(unsafe.Add(a, uint64(aA)))
	if tE&64 != 0 {
		goto fv
	}
	k4 = 0
fw:
	if !guarded && m.MemSize.Load() < uint64(_consts[38]) {
		panic(oob{})
	}
	tG = *(*int64)(unsafe.Add(a, _consts[35]))
	cI = tD&(int64(4096)<<(uint(k4)%64)-1) + (aA-tG)<<6
	eg = *(*int64)(unsafe.Add(a, uint64(t+32)))
	if eg == 0 {
		iv = aq
		goto ah
	}
	if eg&1 == 0 {
		goto fx
	}
	if guarded && uint64(cI) >= m.MaxMem || !guarded && uint64(cI)|(m.MemSize.Load()-uint64(cI+1)) >= 1<<48 {
		panic(oob{})
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint64(cI))))
	if guarded && uint64(base.I64_extend_i32_u(hd^int32(uint32(aq)>>24))<<2+517888) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(hd^int32(uint32(aq)>>24))<<2+517888)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(hd^int32(uint32(aq)>>24))<<2+517888+4)) >= 1<<48 {
		panic(oob{})
	}
	zW = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(hd^int32(uint32(aq)>>24))<<2+517888)))
	k5 = 1
	iu = zW ^ aq<<8
	fX = cI + k5
	k6 = eg - k5
fy:
	if eg == 1 {
		iv = iu
		goto ah
	}
	if guarded {
		if uint64(fX)+1 >= m.MaxMem {
			panic(oob{})
		}
		if uint64(fX) >= m.MaxMem {
			panic(oob{})
		}
	}
	dt = iu
	a2 = fX
	k7 = k6
fz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(a2+1)|(m.MemSize.Load()-uint64(a2+1+1)) >= 1<<48 {
		panic(oob{})
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint64(a2+1))))
	if !guarded && uint64(a2)|(m.MemSize.Load()-uint64(a2+1)) >= 1<<48 {
		panic(oob{})
	}
	hf = int32(*(*uint8)(unsafe.Add(a, uint64(a2))))
	bn = 24
	al = 2
	a3 = 517888
	if guarded && uint64(base.I64_extend_i32_u(hf^int32(uint32(dt)>>(uint(bn)%32)))<<(uint(al)%64)+a3) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(hf^int32(uint32(dt)>>(uint(bn)%32)))<<(uint(al)%64)+a3)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(hf^int32(uint32(dt)>>(uint(bn)%32)))<<(uint(al)%64)+a3+4)) >= 1<<48 {
		panic(oob{})
	}
	zX = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(hf^int32(uint32(dt)>>(uint(bn)%32)))<<(uint(al)%64)+a3)))
	pd = 8
	e1 = zX ^ dt<<(uint(pd)%32)
	if guarded && uint64(base.I64_extend_i32_u(he^int32(uint32(e1)>>(uint(bn)%32)))<<(uint(al)%64)+a3) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(he^int32(uint32(e1)>>(uint(bn)%32)))<<(uint(al)%64)+a3)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(he^int32(uint32(e1)>>(uint(bn)%32)))<<(uint(al)%64)+a3+4)) >= 1<<48 {
		panic(oob{})
	}
	zY = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(he^int32(uint32(e1)>>(uint(bn)%32)))<<(uint(al)%64)+a3)))
	pe = zY ^ e1<<(uint(pd)%32)
	k8 = k7 - al
	if k8 != 0 {
		dt = pe
		a2 = a2 + al
		k7 = k8
		goto fz
	}
	iv = pe
ah:
	hg = iv
ag:
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+8)) >= 1<<48 {
		panic(oob{})
	}
	tH = *(*int64)(unsafe.Add(a, uint64(t)))
	if tH&4 == 0 {
		goto fA
	}
fB:
	la = 4
	tK = 0
	tL = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(t))), base.Ui64(la)))
	if tL&la != tK {
		goto fC
	}
ai:
	tM = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(t))), base.Ui64(int64(-3))))
	tN = *(*int64)(unsafe.Add(a, uint64(t)))
	if base.I32_wrap_i64(tN)&1 == 0 {
		goto fD
	}
fE:
	m.StepsLeft = b - 1
	Fn4996(m, t, 38913, 0, 2911)
	a = m.M
	b = m.StepsLeft
	lb = k3 - 1
	if lb != 0 {
		ef = ef + 8
		k3 = lb
		aq = hg
		goto fu
	}
	pg = hg
	goto dV
fv:
	if guarded && uint64(aA - -64) >= m.MaxMem || !guarded && uint64(aA - -64)|(m.MemSize.Load()-uint64(aA - -64 + 1)) >= 1<<48 {
		panic(oob{})
	}
	tF = int64(*(*uint8)(unsafe.Add(a, uint64(aA - -64))))
	k4 = tF
	goto fw
fx:
	iu = aq
	fX = cI
	k6 = eg
	goto fy
fA:
	k9 = 4
	tI = 0
	tJ = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(t))), base.Ui64(k9)))
	if tJ&k9 == tI {
		goto ai
	}
	goto fB
fC:
	pf = 2
	m.StepsLeft = b - 1
	zZ = Fn1393(m, t, pf, 2228, pf)
	a = m.M
	b = m.StepsLeft
	goto ai
fD:
	tO = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(t))), base.Ui64(int64(1))))
	goto fE
o:
	m.StepsLeft = b - 1
	Fn1797(m)
	a = m.M
	b = m.StepsLeft
	goto dX
dq:
	hK = hJ
	iB = 0
	goto du
ds:
	*(*int64)(unsafe.Add(a, uint64(a4))) = lh | 1
	tT = 0
	z2 = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(h)), 65535, base.Ui32(int32(1))))
	z3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[8]))))
	if z3 != 0 {
		goto fF
	}
fG:
	if !guarded && uint64(l0+1216)|(m.MemSize.Load()-uint64(l0+1216+8)) >= 1<<48 {
		panic(oob{})
	}
	li = *(*int64)(unsafe.Add(a, uint64(l0+1216)))
	if li != 0 {
		goto fH
	}
	pp = e2
fI:
	m.StepsLeft = b - 1
	Fn164(m)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if guarded && uint64(aC+8) >= m.MaxMem || !guarded && uint64(aC+8)|(m.MemSize.Load()-uint64(aC+8+4)) >= 1<<48 {
		panic(oob{})
	}
	z5 = *(*int32)(unsafe.Add(a, uint64(aC+8)))
	if z5 != 0 {
		goto r
	}
	if guarded && uint64(aC) >= m.MaxMem || !guarded && uint64(aC)|(m.MemSize.Load()-uint64(aC+8)) >= 1<<48 {
		panic(oob{})
	}
	tU = *(*int64)(unsafe.Add(a, uint64(aC)))
	if tU&16 == 0 {
		goto r
	}
	z6 = m.G2
	if z6 == 0 {
		goto r
	}
fJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1106(m, 1)
	a = m.M
	b = m.StepsLeft
	tV = *(*int64)(unsafe.Add(a, uint64(aC)))
	if tV&16 != 0 {
		goto fJ
	}
fK:
	m.StepsLeft = b - 1
	Fn1532(m, h)
	a = m.M
	b = m.StepsLeft
	tW = *(*int64)(unsafe.Add(a, uint64(a4)))
	*(*int64)(unsafe.Add(a, uint64(a4))) = tW & -2
	m.StepsLeft = b - 1
	Fn1395(m, a4, 0)
	a = m.M
	b = m.StepsLeft
	iA = pp
	goto dt
fF:
	m.StepsLeft = b - 1
	Fn227(m, h)
	a = m.M
	b = m.StepsLeft
	goto fG
fH:
	m.StepsLeft = b - 1
	z4 = m.T0[li].(func(*base.Module, int64) int32)(m, bQ-16)
	a = m.M
	b = m.StepsLeft
	if e2 != 0 {
		goto fL
	}
	po = z4
fM:
	pp = po
	goto fI
fL:
	po = e2
	goto fM
r:
	m.StepsLeft = b - 1
	Fn1797(m)
	a = m.M
	b = m.StepsLeft
	goto fK
dv:
	w = hK
fN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+8)) >= 1<<48 {
		panic(oob{})
	}
	bR = *(*int64)(unsafe.Add(a, uint64(w)))
	cK = 8
	eh = w + cK
	if !guarded && uint64(eh)|(m.MemSize.Load()-uint64(eh+8)) >= 1<<48 {
		panic(oob{})
	}
	ei = *(*int64)(unsafe.Add(a, uint64(eh)))
	if guarded && uint64(bR+cK) >= m.MaxMem || !guarded && uint64(bR+cK)|(m.MemSize.Load()-uint64(bR+cK+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bR+cK))) = ei
	if guarded && uint64(ei) >= m.MaxMem || !guarded && uint64(ei)|(m.MemSize.Load()-uint64(ei+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ei))) = bR
	*(*int64)(unsafe.Add(a, uint64(eh))) = 290
	*(*int64)(unsafe.Add(a, uint64(w))) = 256
	a5 = w - 16
	ej = w - cK
	if guarded && uint64(ej) >= m.MaxMem || !guarded && uint64(ej)|(m.MemSize.Load()-uint64(ej+8)) >= 1<<48 {
		panic(oob{})
	}
	hL = *(*int64)(unsafe.Add(a, uint64(ej)))
	if hL != 0 {
		goto fO
	}
	hM = 0
	if !guarded && uint64(w+32)|(m.MemSize.Load()-uint64(w+32+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(w+32))) = hM
	if guarded && uint64(a5) >= m.MaxMem || !guarded && uint64(a5)|(m.MemSize.Load()-uint64(a5+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a5))) = hM
	if !guarded && uint64(w+40)|(m.MemSize.Load()-uint64(w+40+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(w+40))) = hM
fP:
	if U != bR {
		w = bR
		goto fN
	}
	goto dw
fO:
	*(*int64)(unsafe.Add(a, uint64(ej))) = 0
	if guarded && uint64(a5) >= m.MaxMem || !guarded && uint64(a5)|(m.MemSize.Load()-uint64(a5+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a5))) = hL
	cL = hL + 72
	if guarded && uint64(cL) >= m.MaxMem || !guarded && uint64(cL)|(m.MemSize.Load()-uint64(cL+8)) >= 1<<48 {
		panic(oob{})
	}
	ek = *(*int64)(unsafe.Add(a, uint64(cL)))
	if guarded && uint64(ek+8) >= m.MaxMem || !guarded && uint64(ek+8)|(m.MemSize.Load()-uint64(ek+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ek+8))) = w
	*(*int64)(unsafe.Add(a, uint64(eh))) = cL
	*(*int64)(unsafe.Add(a, uint64(w))) = ek
	*(*int64)(unsafe.Add(a, uint64(cL))) = w
	goto fP
dx:
	m.StepsLeft = b - 1
	Fn227(m, h)
	a = m.M
	b = m.StepsLeft
	goto dy
dz:
	*(*int32)(unsafe.Add(a, uint64(c)+544)) = iB
	*(*int64)(unsafe.Add(a, uint64(c)+552)) = l0 + 928
	lk = c + 544
	tZ = m.G0
	ll = 16
	cM = tZ - ll
	m.G0 = cM
	if guarded && uint64(cM) >= m.MaxMem || !guarded && uint64(cM)|(m.MemSize.Load()-uint64(cM+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cM)+8)) = lk
	m.StepsLeft = b - 1
	Fn1592(m, 397768, lk)
	a = m.M
	b = m.StepsLeft
	m.G0 = cM + ll
	goto dA
dB:
	if guarded && uint64(cN+8) >= m.MaxMem || !guarded && uint64(cN+8)|(m.MemSize.Load()-uint64(cN+8+4)) >= 1<<48 {
		panic(oob{})
	}
	z9 = *(*int32)(unsafe.Add(a, uint64(cN+8)))
	*(*int32)(unsafe.Add(a, uint64(el))) = z9
	bS = cN + 16
	goto m
dC:
	if guarded && uint64(cO+8) >= m.MaxMem || !guarded && uint64(cO+8)|(m.MemSize.Load()-uint64(cO+8+4)) >= 1<<48 {
		panic(oob{})
	}
	Aa = *(*int32)(unsafe.Add(a, uint64(cO+8)))
	*(*int32)(unsafe.Add(a, uint64(el))) = Aa
	bS = cO + 16
	goto m
dD:
	if guarded && uint64(em+8) >= m.MaxMem || !guarded && uint64(em+8)|(m.MemSize.Load()-uint64(em+8+4)) >= 1<<48 {
		panic(oob{})
	}
	Ab = *(*int32)(unsafe.Add(a, uint64(em+8)))
	*(*int32)(unsafe.Add(a, uint64(el))) = Ab
	bS = lo
	goto m
dE:
	m.StepsLeft = b - 1
	Fn227(m, ln)
	a = m.M
	b = m.StepsLeft
	goto dF
dG:
	m.StepsLeft = b - 1
	Fn1562(m, n)
	a = m.M
	b = m.StepsLeft
	goto dH
dI:
	lp = *(*int64)(unsafe.Add(a, uint64(c)+760))
	lq = *(*int64)(unsafe.Add(a, uint64(l0+848)))
	lr = lp - lq
	if uint64(lp) < uint64(lq) {
		goto fQ
	}
	ls = lr
fR:
	t4 = int64(*(*int32)(unsafe.Add(a, uint64(l0+1056))))
	iC = base.B2i32(t4 <= ls)
	goto dJ
fQ:
	t2 = *(*int64)(unsafe.Add(a, uint64(l0+872)))
	t3 = *(*int64)(unsafe.Add(a, uint64(l0+864)))
	ls = t2 + lr - t3
	goto fR
fS:
	*(*int64)(unsafe.Add(a, uint64(c+112))) = 397731
	*(*int32)(unsafe.Add(a, uint64(c)+104)) = 1129
	*(*int64)(unsafe.Add(a, uint64(c)+96)) = 397714
	nH = c + 96
	w8 = m.G0
	nI = 16
	dh = w8 - nI
	m.G0 = dh
	if guarded && uint64(dh) >= m.MaxMem || !guarded && uint64(dh)|(m.MemSize.Load()-uint64(dh+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dh)+8)) = nH
	m.StepsLeft = b - 1
	Fn1592(m, 397685, nH)
	a = m.M
	b = m.StepsLeft
	m.G0 = dh + nI
	m.StepsLeft = b - 1
	Fn424(m, 397763, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fT:
	*(*int64)(unsafe.Add(a, uint64(c+144))) = 397731
	*(*int32)(unsafe.Add(a, uint64(c)+136)) = 1112
	*(*int64)(unsafe.Add(a, uint64(c)+128)) = 397714
	nF = c + 128
	w7 = m.G0
	nG = 16
	dg = w7 - nG
	m.G0 = dg
	if guarded && uint64(dg) >= m.MaxMem || !guarded && uint64(dg)|(m.MemSize.Load()-uint64(dg+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dg)+8)) = nF
	m.StepsLeft = b - 1
	Fn1592(m, 397685, nF)
	a = m.M
	b = m.StepsLeft
	m.G0 = dg + nG
	m.StepsLeft = b - 1
	Fn424(m, 397763, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fU:
	*(*int64)(unsafe.Add(a, uint64(c+176))) = 397731
	*(*int32)(unsafe.Add(a, uint64(c)+168)) = 1046
	*(*int64)(unsafe.Add(a, uint64(c)+160)) = 397714
	nD = c + 160
	w6 = m.G0
	nE = 16
	df = w6 - nE
	m.G0 = df
	if guarded && uint64(df) >= m.MaxMem || !guarded && uint64(df)|(m.MemSize.Load()-uint64(df+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(df)+8)) = nD
	m.StepsLeft = b - 1
	Fn1592(m, 397685, nD)
	a = m.M
	b = m.StepsLeft
	m.G0 = df + nE
	m.StepsLeft = b - 1
	Fn424(m, 397763, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fV:
	*(*int64)(unsafe.Add(a, uint64(c+208))) = 397731
	*(*int32)(unsafe.Add(a, uint64(c)+200)) = 961
	*(*int64)(unsafe.Add(a, uint64(c)+192)) = 397714
	nB = c + 192
	w5 = m.G0
	nC = 16
	de = w5 - nC
	m.G0 = de
	if guarded && uint64(de) >= m.MaxMem || !guarded && uint64(de)|(m.MemSize.Load()-uint64(de+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(de)+8)) = nB
	m.StepsLeft = b - 1
	Fn1592(m, 397685, nB)
	a = m.M
	b = m.StepsLeft
	m.G0 = de + nC
	m.StepsLeft = b - 1
	Fn424(m, 397763, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fW:
	*(*int64)(unsafe.Add(a, uint64(c+240))) = 397731
	*(*int32)(unsafe.Add(a, uint64(c)+232)) = 938
	*(*int64)(unsafe.Add(a, uint64(c)+224)) = 397714
	nz = c + 224
	w4 = m.G0
	nA = 16
	dd = w4 - nA
	m.G0 = dd
	if guarded && uint64(dd) >= m.MaxMem || !guarded && uint64(dd)|(m.MemSize.Load()-uint64(dd+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dd)+8)) = nz
	m.StepsLeft = b - 1
	Fn1592(m, 397685, nz)
	a = m.M
	b = m.StepsLeft
	m.G0 = dd + nA
	m.StepsLeft = b - 1
	Fn424(m, 397763, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fX:
	*(*int64)(unsafe.Add(a, uint64(c+272))) = 397731
	*(*int32)(unsafe.Add(a, uint64(c)+264)) = 937
	*(*int64)(unsafe.Add(a, uint64(c)+256)) = 397714
	nx = c + 256
	w3 = m.G0
	ny = 16
	dc = w3 - ny
	m.G0 = dc
	if guarded && uint64(dc) >= m.MaxMem || !guarded && uint64(dc)|(m.MemSize.Load()-uint64(dc+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dc)+8)) = nx
	m.StepsLeft = b - 1
	Fn1592(m, 397685, nx)
	a = m.M
	b = m.StepsLeft
	m.G0 = dc + ny
	m.StepsLeft = b - 1
	Fn424(m, 397763, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fY:
	*(*int64)(unsafe.Add(a, uint64(c+304))) = 397731
	*(*int32)(unsafe.Add(a, uint64(c)+296)) = 936
	*(*int64)(unsafe.Add(a, uint64(c)+288)) = 397714
	nv = c + 288
	w2 = m.G0
	nw = 16
	db = w2 - nw
	m.G0 = db
	if guarded && uint64(db) >= m.MaxMem || !guarded && uint64(db)|(m.MemSize.Load()-uint64(db+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(db)+8)) = nv
	m.StepsLeft = b - 1
	Fn1592(m, 397685, nv)
	a = m.M
	b = m.StepsLeft
	m.G0 = db + nw
	m.StepsLeft = b - 1
	Fn424(m, 397763, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fZ:
	*(*int64)(unsafe.Add(a, uint64(c+336))) = 397731
	*(*int32)(unsafe.Add(a, uint64(c)+328)) = 935
	*(*int64)(unsafe.Add(a, uint64(c)+320)) = 397714
	nt = c + 320
	w1 = m.G0
	nu = 16
	da = w1 - nu
	m.G0 = da
	if guarded && uint64(da) >= m.MaxMem || !guarded && uint64(da)|(m.MemSize.Load()-uint64(da+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(da)+8)) = nt
	m.StepsLeft = b - 1
	Fn1592(m, 397685, nt)
	a = m.M
	b = m.StepsLeft
	m.G0 = da + nu
	m.StepsLeft = b - 1
	Fn424(m, 397763, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f0:
	*(*int64)(unsafe.Add(a, uint64(c+368))) = 397731
	*(*int32)(unsafe.Add(a, uint64(c)+360)) = 896
	*(*int64)(unsafe.Add(a, uint64(c)+352)) = 397714
	nr = c + 352
	w0 = m.G0
	ns = 16
	c9 = w0 - ns
	m.G0 = c9
	if guarded && uint64(c9) >= m.MaxMem || !guarded && uint64(c9)|(m.MemSize.Load()-uint64(c9+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c9)+8)) = nr
	m.StepsLeft = b - 1
	Fn1592(m, 397685, nr)
	a = m.M
	b = m.StepsLeft
	m.G0 = c9 + ns
	m.StepsLeft = b - 1
	Fn424(m, 397763, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f1:
	*(*int64)(unsafe.Add(a, uint64(c+400))) = 397731
	*(*int32)(unsafe.Add(a, uint64(c)+392)) = 868
	*(*int64)(unsafe.Add(a, uint64(c)+384)) = 397714
	np = c + 384
	wZ = m.G0
	nq = 16
	c8 = wZ - nq
	m.G0 = c8
	if guarded && uint64(c8) >= m.MaxMem || !guarded && uint64(c8)|(m.MemSize.Load()-uint64(c8+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c8)+8)) = np
	m.StepsLeft = b - 1
	Fn1592(m, 397685, np)
	a = m.M
	b = m.StepsLeft
	m.G0 = c8 + nq
	m.StepsLeft = b - 1
	Fn424(m, 397763, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f2:
	*(*int64)(unsafe.Add(a, uint64(c+464))) = 397731
	*(*int32)(unsafe.Add(a, uint64(c)+456)) = 856
	*(*int64)(unsafe.Add(a, uint64(c)+448)) = 397714
	nn = c + 448
	wY = m.G0
	no = 16
	c7 = wY - no
	m.G0 = c7
	if guarded && uint64(c7) >= m.MaxMem || !guarded && uint64(c7)|(m.MemSize.Load()-uint64(c7+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c7)+8)) = nn
	m.StepsLeft = b - 1
	Fn1592(m, 397685, nn)
	a = m.M
	b = m.StepsLeft
	m.G0 = c7 + no
	m.StepsLeft = b - 1
	Fn424(m, 397763, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f3:
	*(*int64)(unsafe.Add(a, uint64(c+432))) = 397731
	*(*int32)(unsafe.Add(a, uint64(c)+424)) = 855
	*(*int64)(unsafe.Add(a, uint64(c)+416)) = 397714
	nl = c + 416
	wX = m.G0
	nm = 16
	c6 = wX - nm
	m.G0 = c6
	if guarded && uint64(c6) >= m.MaxMem || !guarded && uint64(c6)|(m.MemSize.Load()-uint64(c6+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c6)+8)) = nl
	m.StepsLeft = b - 1
	Fn1592(m, 397685, nl)
	a = m.M
	b = m.StepsLeft
	m.G0 = c6 + nm
	m.StepsLeft = b - 1
	Fn424(m, 397763, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f4:
	*(*int64)(unsafe.Add(a, uint64(c+496))) = 397731
	*(*int32)(unsafe.Add(a, uint64(c)+488)) = 848
	*(*int64)(unsafe.Add(a, uint64(c)+480)) = 397714
	nj = c + 480
	wW = m.G0
	nk = 16
	c5 = wW - nk
	m.G0 = c5
	if guarded && uint64(c5) >= m.MaxMem || !guarded && uint64(c5)|(m.MemSize.Load()-uint64(c5+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c5)+8)) = nj
	m.StepsLeft = b - 1
	Fn1592(m, 397685, nj)
	a = m.M
	b = m.StepsLeft
	m.G0 = c5 + nk
	m.StepsLeft = b - 1
	Fn424(m, 397763, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dK:
	*(*int32)(unsafe.Add(a, uint64(lt))) = 5
	e3 = 0
	*(*uint8)(unsafe.Add(a, uint64(n))) = uint8(e3)
	if !guarded && uint64(d+188)|(m.MemSize.Load()-uint64(d+188+4)) >= 1<<48 {
		panic(oob{})
	}
	Ak = *(*int32)(unsafe.Add(a, uint64(d+188)))
	if base.B2i32(Ak == e3)&(iC^-1) != 0 {
		goto aj
	}
	lu = *(*int64)(unsafe.Add(a, uint64(l0+984)))
	t5 = *(*int64)(unsafe.Add(a, uint64(l0+904)))
	if lu == t5 {
		goto aj
	}
	Al = int32(*(*uint8)(unsafe.Add(a, uint64(l0))))
	if Al&32 != 0 {
		pq = 0
		t6 = m.G0
		hN = 96
		en = t6 - hN
		m.G0 = en
		base.MemoryFill64(m, en, pq, hN)
		m.StepsLeft = b - 1
		Fn8244(m, en, lu, 0, pq, 262145)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Am = Fn8263(m, en)
		a = m.M
		b = m.StepsLeft
		m.G0 = en + hN
	}
aj:
	bT = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if guarded && uint64(bT+4) >= m.MaxMem || !guarded && uint64(bT+4)|(m.MemSize.Load()-uint64(bT+4+4)) >= 1<<48 {
		panic(oob{})
	}
	An = *(*int32)(unsafe.Add(a, uint64(bT+4)))
	if An == 50331648 {
		e4 = e3
		goto s
	}
	if !guarded && uint64(bT+43)|(m.MemSize.Load()-uint64(bT+43+1)) >= 1<<48 {
		panic(oob{})
	}
	Ao = int32(*(*uint8)(unsafe.Add(a, uint64(bT+43))))
	if Ao&4 == 0 {
		e4 = e3
		goto s
	}
	m.StepsLeft = b - 1
	Ap = Fn6496(m, l0, d, c+832, iz)
	a = m.M
	b = m.StepsLeft
	if Ap == 0 {
		e4 = e3
		goto s
	}
	pr = 1
	t7 = m.G0
	lv = 16
	bU = t7 - lv
	m.G0 = bU
	lw = l0 + lv
	m.StepsLeft = b - 1
	Fn1488(m, lw)
	a = m.M
	b = m.StepsLeft
	lx = l0 + 56
	m.StepsLeft = b - 1
	Fn1544(m, lx)
	a = m.M
	b = m.StepsLeft
	Aq = int32(*(*uint8)(unsafe.Add(a, uint64(l0))))
	if Aq&2 != 0 {
		goto f5
	}
	if guarded && uint64(bU) >= m.MaxMem || !guarded && uint64(bU)|(m.MemSize.Load()-uint64(bU+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bU))) = l0 + 928
	m.StepsLeft = b - 1
	Fn1568(m, 399892, bU)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint64(l0+8))) = pr
	t8 = *(*int64)(unsafe.Add(a, uint64(l0)))
	*(*int64)(unsafe.Add(a, uint64(l0))) = t8 | 2
	a6 = *(*int64)(unsafe.Add(a, uint64(l0+96)))
	if a6 == 0 {
		goto ak
	}
	if guarded && uint64(a6+8) >= m.MaxMem || !guarded && uint64(a6+8)|(m.MemSize.Load()-uint64(a6+8+4)) >= 1<<48 {
		panic(oob{})
	}
	ps = *(*int32)(unsafe.Add(a, uint64(a6+8)))
	ly = l0 + 1028
	As = *(*int32)(unsafe.Add(a, uint64(ly)))
	if ps == As {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint64(ly))) = ps
	t9 = *(*int64)(unsafe.Add(a, _consts[6]))
	if !guarded && uint64(a6+104)|(m.MemSize.Load()-uint64(a6+104+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a6+104))) = t9
	m.StepsLeft = b - 1
	At = Fn1394(m, l0+168, 3, 1, 0)
	a = m.M
	b = m.StepsLeft
ak:
	Au = 0
	*(*uint8)(unsafe.Add(a, uint64(l0+56))) = uint8(Au)
	fZ = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	cP = *(*int64)(unsafe.Add(a, uint64(l0+40)))
	if guarded && uint64(cP) >= m.MaxMem || !guarded && uint64(cP)|(m.MemSize.Load()-uint64(cP+8)) >= 1<<48 {
		panic(oob{})
	}
	ua = *(*int64)(unsafe.Add(a, uint64(cP)))
	if ua&4 != 0 {
		goto f6
	}
	lz = 4
	ub = 0
	uc = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(cP))), base.Ui64(lz)))
	if uc&lz == ub {
		goto f7
	}
f6:
	m.StepsLeft = b - 1
	Fn4985(m, cP)
	a = m.M
	b = m.StepsLeft
f7:
	iD = *(*int32)(unsafe.Add(a, uint64(l0+8)))
	pt = 16711935
	if iD != -108 {
		goto f8
	}
	pu = 0
f9:
	if guarded && uint64(fZ+32) >= m.MaxMem || !guarded && uint64(fZ+32)|(m.MemSize.Load()-uint64(fZ+32+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(fZ+32))) = pu
	m.StepsLeft = b - 1
	Av = Fn6519(m, l0, 131072)
	a = m.M
	b = m.StepsLeft
ga:
	m.StepsLeft = b - 1
	Fn1491(m, lw)
	a = m.M
	b = m.StepsLeft
	m.G0 = bU + 16
	e4 = pr
s:
	lA = c + 768
	ud = m.G1
	eo = ud + 1824
	if guarded && uint64(eo) >= m.MaxMem || !guarded && uint64(eo)|(m.MemSize.Load()-uint64(eo+8)) >= 1<<48 {
		panic(oob{})
	}
	ue = *(*int64)(unsafe.Add(a, uint64(eo)))
	if ue == lA {
		goto gb
	}
gc:
	pv = 0
	uf = *(*int64)(unsafe.Add(a, uint64(c)+736))
	if uf != c+736 {
		goto gd
	}
	iI = pv
	iJ = e4
ge:
	if guarded && uint64(d - -64) >= m.MaxMem || !guarded && uint64(d - -64)|(m.MemSize.Load()-uint64(d - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	uD = *(*int64)(unsafe.Add(a, uint64(d - -64)))
	if uD != 0 {
		goto f1
	}
	uE = *(*int64)(unsafe.Add(a, uint64(c)+720))
	if uE != c+720 {
		goto gf
	}
	pL = iI
	e5 = iJ
gg:
	if e5 != 0 {
		goto gh
	}
gi:
	AZ = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint64(n))), base.Ui32(int32(0)), base.Ui32(int32(255))))
	if AZ != 0 {
		goto gj
	}
gk:
	lK = d + 12
	A0 = *(*int32)(unsafe.Add(a, uint64(lK)))
	if A0 != 5 {
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint64(lK))) = 6
	A1 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0+56))) = uint8(A1)
	bZ = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if guarded && uint64(bZ+4) >= m.MaxMem || !guarded && uint64(bZ+4)|(m.MemSize.Load()-uint64(bZ+4+4)) >= 1<<48 {
		panic(oob{})
	}
	A2 = *(*int32)(unsafe.Add(a, uint64(bZ+4)))
	if A2 != 50331648 {
		goto gl
	}
gm:
	pP = 0
	m.StepsLeft = b - 1
	A4 = Fn6496(m, l0, d, c+832, iz)
	a = m.M
	b = m.StepsLeft
	if A4 == pP {
		iN = pP
		goto al
	}
	pQ = 1
	uV = m.G0
	lL = 16
	b0 = uV - lL
	m.G0 = b0
	lM = l0 + lL
	m.StepsLeft = b - 1
	Fn1488(m, lM)
	a = m.M
	b = m.StepsLeft
	lN = l0 + 56
	m.StepsLeft = b - 1
	Fn1544(m, lN)
	a = m.M
	b = m.StepsLeft
	A5 = int32(*(*uint8)(unsafe.Add(a, uint64(l0))))
	if A5&2 != 0 {
		goto gn
	}
	if guarded && uint64(b0) >= m.MaxMem || !guarded && uint64(b0)|(m.MemSize.Load()-uint64(b0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b0))) = l0 + 928
	m.StepsLeft = b - 1
	Fn1568(m, 399892, b0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint64(l0+8))) = pQ
	uW = *(*int64)(unsafe.Add(a, uint64(l0)))
	*(*int64)(unsafe.Add(a, uint64(l0))) = uW | 2
	bc = *(*int64)(unsafe.Add(a, uint64(l0+96)))
	if bc == 0 {
		goto am
	}
	if guarded && uint64(bc+8) >= m.MaxMem || !guarded && uint64(bc+8)|(m.MemSize.Load()-uint64(bc+8+4)) >= 1<<48 {
		panic(oob{})
	}
	pR = *(*int32)(unsafe.Add(a, uint64(bc+8)))
	lO = l0 + 1028
	A7 = *(*int32)(unsafe.Add(a, uint64(lO)))
	if pR == A7 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint64(lO))) = pR
	uX = *(*int64)(unsafe.Add(a, _consts[6]))
	if !guarded && uint64(bc+104)|(m.MemSize.Load()-uint64(bc+104+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bc+104))) = uX
	m.StepsLeft = b - 1
	A8 = Fn1394(m, l0+168, 3, 1, 0)
	a = m.M
	b = m.StepsLeft
am:
	A9 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0+56))) = uint8(A9)
	ge = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	cX = *(*int64)(unsafe.Add(a, uint64(l0+40)))
	if guarded && uint64(cX) >= m.MaxMem || !guarded && uint64(cX)|(m.MemSize.Load()-uint64(cX+8)) >= 1<<48 {
		panic(oob{})
	}
	uY = *(*int64)(unsafe.Add(a, uint64(cX)))
	if uY&4 != 0 {
		goto gp
	}
	lP = 4
	uZ = 0
	u0 = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(cX))), base.Ui64(lP)))
	if u0&lP == uZ {
		goto gq
	}
gp:
	m.StepsLeft = b - 1
	Fn4985(m, cX)
	a = m.M
	b = m.StepsLeft
gq:
	iM = *(*int32)(unsafe.Add(a, uint64(l0+8)))
	pS = 16711935
	if iM != -108 {
		goto gr
	}
	pT = 0
gs:
	if guarded && uint64(ge+32) >= m.MaxMem || !guarded && uint64(ge+32)|(m.MemSize.Load()-uint64(ge+32+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(ge+32))) = pT
	m.StepsLeft = b - 1
	Ba = Fn6519(m, l0, 131072)
	a = m.M
	b = m.StepsLeft
gt:
	m.StepsLeft = b - 1
	Fn1491(m, lM)
	a = m.M
	b = m.StepsLeft
	m.G0 = b0 + 16
	iN = pQ
al:
	R = *(*int64)(unsafe.Add(a, uint64(c)+832))
	if R != 0 {
		goto gu
	}
	hi = iN
gv:
	b1 = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	if guarded && uint64(b1+4) >= m.MaxMem || !guarded && uint64(b1+4)|(m.MemSize.Load()-uint64(b1+4+4)) >= 1<<48 {
		panic(oob{})
	}
	Bd = *(*int32)(unsafe.Add(a, uint64(b1+4)))
	if Bd == 50331648 {
		goto an
	}
	if !guarded && uint64(b1+43)|(m.MemSize.Load()-uint64(b1+43+1)) >= 1<<48 {
		panic(oob{})
	}
	Be = int32(*(*uint8)(unsafe.Add(a, uint64(b1+43))))
	if Be&4 == 0 {
		goto an
	}
	Bf = int32(*(*uint8)(unsafe.Add(a, uint64(l0))))
	if Bf&32 != 0 {
		u6 = *(*int64)(unsafe.Add(a, uint64(l0+904)))
		pW = 0
		u7 = m.G0
		hQ = 96
		eD = u7 - hQ
		m.G0 = eD
		base.MemoryFill64(m, eD, pW, hQ)
		m.StepsLeft = b - 1
		Fn8244(m, eD, u6, 0, pW, 262145)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Bg = Fn8263(m, eD)
		a = m.M
		b = m.StepsLeft
		m.G0 = eD + hQ
	}
an:
	if hi != 0 {
		goto gw
	}
gx:
	Bo = *(*int32)(unsafe.Add(a, uint64(d+140)))
	if 0 <= Bo {
		goto ao
	}
	Bp = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if Bp != 0 {
		goto ao
	}
	Bq = 1
	*(*uint8)(unsafe.Add(a, _consts[43])) = uint8(Bq)
	lW = 0
	m.StepsLeft = b - 1
	Fn427(m, 397714, 918, lW, lW)
	a = m.M
	b = m.StepsLeft
ao:
	if iC != 0 {
		goto gy
	}
gz:
	vq = *(*int64)(unsafe.Add(a, uint64(U)))
	if vq != U {
		goto fZ
	}
	vr = *(*int64)(unsafe.Add(a, uint64(d+40)))
	if vr != 0 {
		goto fY
	}
	vs = *(*int64)(unsafe.Add(a, uint64(d+56)))
	if vs != 0 {
		goto fX
	}
	if guarded && uint64(d - -64) >= m.MaxMem || !guarded && uint64(d - -64)|(m.MemSize.Load()-uint64(d - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	vt = *(*int64)(unsafe.Add(a, uint64(d - -64)))
	if vt != 0 {
		goto fW
	}
	l7 = cc - jb
	if uint64(cc) < uint64(jb) {
		goto gA
	}
	l8 = l7
gB:
	l9 = cc - hm
	if uint64(cc) < uint64(hm) {
		goto gC
	}
	ma = l9
gD:
	if hm == 0 {
		goto gE
	}
	mb = ma
gF:
	mc = fm - cc
	if uint64(fm) < uint64(cc) {
		goto gG
	}
	md = mc
gH:
	me = fy - fm
	if uint64(fy) < uint64(fm) {
		goto gI
	}
	mf = me
gJ:
	hT = d + 48
gK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1532(m, h)
	a = m.M
	b = m.StepsLeft
	mg = *(*int64)(unsafe.Add(a, uint64(hT)))
	if mg != 0 {
		goto gL
	}
gM:
	wA = 0
	Cj = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(h)), 65535, base.Ui32(int32(1))))
	Ck = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[8]))))
	if Ck != 0 {
		goto gN
	}
gO:
	Cl = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint64(n))), base.Ui32(int32(0)), base.Ui32(int32(255))))
	if Cl != 0 {
		goto gP
	}
gQ:
	m.StepsLeft = b - 1
	Fn1532(m, h)
	a = m.M
	b = m.StepsLeft
	wB = *(*int64)(unsafe.Add(a, uint64(hT)))
	if wB != 0 {
		goto gR
	}
	mS = l0 + 112
	h2 = *(*int64)(unsafe.Add(a, uint64(mS)))
	if h2 == 0 {
		goto gS
	}
	eW = 152
	*(*int64)(unsafe.Add(a, uint64(d+eW))) = h2
	mT = 160
	mU = d + mT
	eX = h2 + mT
	if guarded && uint64(eX) >= m.MaxMem || !guarded && uint64(eX)|(m.MemSize.Load()-uint64(eX+8)) >= 1<<48 {
		panic(oob{})
	}
	wD = *(*int64)(unsafe.Add(a, uint64(eX)))
	*(*int64)(unsafe.Add(a, uint64(mU))) = wD
	*(*int64)(unsafe.Add(a, uint64(eX))) = d
	gW = *(*int64)(unsafe.Add(a, uint64(mU)))
	if guarded && uint64(gW+eW) >= m.MaxMem || !guarded && uint64(gW+eW)|(m.MemSize.Load()-uint64(gW+eW+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(gW+eW))) = d
gT:
	wE = 0
	Cp = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(h)), 65535, base.Ui32(int32(1))))
	Cq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[8]))))
	if Cq != 0 {
		goto gU
	}
gV:
	mV = d + 12
	Cr = *(*int32)(unsafe.Add(a, uint64(mV)))
	if Cr != 6 {
		goto fT
	}
	h3 = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint64(d+96))) = h3
	*(*int32)(unsafe.Add(a, uint64(mV))) = 7
	Cs = *(*int32)(unsafe.Add(a, uint64(d+148)))
	mW = l0 + 104
	wF = *(*int64)(unsafe.Add(a, uint64(mW)))
	if d != wF {
		goto fS
	}
	Ct = *(*int32)(unsafe.Add(a, uint64(d+8)))
	wG = *(*int64)(unsafe.Add(a, uint64(d+104)))
	mX = 0
	*(*int64)(unsafe.Add(a, uint64(mW))) = mX
	*(*int32)(unsafe.Add(a, uint64(l0+1024))) = Ct
	gX = l0 + 1184
	m.StepsLeft = b - 1
	wH = Fn1964(m)
	a = m.M
	b = m.StepsLeft
	mY = wH - rc
	if !guarded && uint64(gX)|(m.MemSize.Load()-uint64(gX+8)) >= 1<<48 {
		panic(oob{})
	}
	mZ = *(*int64)(unsafe.Add(a, uint64(gX)))
	if mZ == mX {
		goto gW
	}
	m0 = int64(uint64(mY+mZ*3) >> 2)
gX:
	*(*int64)(unsafe.Add(a, uint64(gX))) = m0
	Cu = 0
	*(*uint8)(unsafe.Add(a, uint64(l0+56))) = uint8(Cu)
	if !guarded && uint64(l0+1200)|(m.MemSize.Load()-uint64(l0+1200+8)) >= 1<<48 {
		panic(oob{})
	}
	m1 = *(*int64)(unsafe.Add(a, uint64(l0+1200)))
	if m1 != 0 {
		goto gY
	}
gZ:
	m2 = h3 - fy
	if !guarded && uint64(l0+1344)|(m.MemSize.Load()-uint64(l0+1344+8)) >= 1<<48 {
		panic(oob{})
	}
	m3 = *(*int64)(unsafe.Add(a, uint64(l0+1344)))
	if m3 != 0 {
		goto g0
	}
g1:
	wI = 0
	Cw = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint64(n))), base.Ui32(int32(0)), base.Ui32(int32(255))))
	if Cw != 0 {
		goto g2
	}
g3:
	wJ = *(*int64)(unsafe.Add(a, uint64(l0)))
	*(*int64)(unsafe.Add(a, uint64(l0))) = wJ & -769
	m.StepsLeft = b - 1
	Fn1532(m, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint64(d+12))) = 8
	wK = *(*int64)(unsafe.Add(a, uint64(d+56)))
	if wK == 0 {
		goto g4
	}
g5:
	if uint64(h3) < uint64(fy) {
		goto g6
	}
	m4 = m2
g7:
	wM = 0
	Cx = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(h)), 65535, base.Ui32(int32(1))))
	Cy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[8]))))
	if Cy != 0 {
		goto g8
	}
g9:
	Cz = 0
	*(*uint8)(unsafe.Add(a, uint64(l0+56))) = uint8(Cz)
	qd = 3
	iT = 1
	m5 = 0
	m.StepsLeft = b - 1
	CA = Fn1394(m, l0+144, qd, iT, m5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	CB = Fn1394(m, l0+240, qd, iT, m5)
	a = m.M
	b = m.StepsLeft
	h4 = l0 + 1224
	m.StepsLeft = b - 1
	Fn1532(m, h4)
	a = m.M
	b = m.StepsLeft
	m6 = l0 + 1240
	wN = *(*int64)(unsafe.Add(a, uint64(m6)))
	*(*int64)(unsafe.Add(a, uint64(m6))) = wN + 1
	m7 = l0 + 1248
	wO = *(*int64)(unsafe.Add(a, uint64(m7)))
	*(*int64)(unsafe.Add(a, uint64(m7))) = wO + base.I64_extend_i32_u(base.B2i32(wG != wI))
	m8 = l0 + 1256
	wP = *(*int64)(unsafe.Add(a, uint64(m8)))
	*(*int64)(unsafe.Add(a, uint64(m8))) = wP + qH
	m9 = l0 + 1264
	wQ = *(*int64)(unsafe.Add(a, uint64(m9)))
	*(*int64)(unsafe.Add(a, uint64(m9))) = wQ + mb
	na = l0 + 1272
	wR = *(*int64)(unsafe.Add(a, uint64(na)))
	*(*int64)(unsafe.Add(a, uint64(na))) = wR + l8
	nb = l0 + 1280
	wS = *(*int64)(unsafe.Add(a, uint64(nb)))
	*(*int64)(unsafe.Add(a, uint64(nb))) = wS + md
	nc = l0 + 1288
	wT = *(*int64)(unsafe.Add(a, uint64(nc)))
	*(*int64)(unsafe.Add(a, uint64(nc))) = wT + mf
	nd = l0 + 1296
	wU = *(*int64)(unsafe.Add(a, uint64(nd)))
	*(*int64)(unsafe.Add(a, uint64(nd))) = wU + m4
	ne = l0 + 1304
	CC = *(*int32)(unsafe.Add(a, uint64(ne)))
	*(*int32)(unsafe.Add(a, uint64(ne))) = CC + Cs
	nf = l0 + 1308
	CD = *(*int32)(unsafe.Add(a, uint64(nf)))
	*(*int32)(unsafe.Add(a, uint64(nf))) = CD + ow
	ng = l0 + 1312
	CE = *(*int32)(unsafe.Add(a, uint64(ng)))
	*(*int32)(unsafe.Add(a, uint64(ng))) = pL + 1 + CE
	CF = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(h4)), 65535, base.Ui32(iT)))
	CG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[8]))))
	if CG != 0 {
		goto ha
	}
hb:
	m.G0 = c + 848
	m.StepsLeft = b
	return
f5:
	Ar = 0
	*(*uint8)(unsafe.Add(a, uint64(lx))) = uint8(Ar)
	goto ga
f8:
	pu = base.I32_rotr(iD&pt, int32(8)) | base.I32_rotr(iD, int32(24))&pt
	goto f9
gb:
	m.StepsLeft = b - 1
	Fn8314(m, lA, 0)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(eo))) = 0
	goto gc
gd:
	pw = pv
	px = e4
hc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int64)(unsafe.Add(a, uint64(c)+744))
	aD = X + -64
	if guarded && uint64(aD) >= m.MaxMem || !guarded && uint64(aD)|(m.MemSize.Load()-uint64(aD+8)) >= 1<<48 {
		panic(oob{})
	}
	ug = *(*int64)(unsafe.Add(a, uint64(aD)))
	if ug&4 != 0 {
		goto hd
	}
he:
	m.StepsLeft = b - 1
	Fn164(m)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if guarded && uint64(aE+8) >= m.MaxMem || !guarded && uint64(aE+8)|(m.MemSize.Load()-uint64(aE+8+4)) >= 1<<48 {
		panic(oob{})
	}
	Ax = *(*int32)(unsafe.Add(a, uint64(aE+8)))
	if Ax != 0 {
		goto t
	}
	if guarded && uint64(aE) >= m.MaxMem || !guarded && uint64(aE)|(m.MemSize.Load()-uint64(aE+8)) >= 1<<48 {
		panic(oob{})
	}
	ui = *(*int64)(unsafe.Add(a, uint64(aE)))
	if ui&16 == 0 {
		goto t
	}
	Ay = m.G2
	if Ay == 0 {
		goto t
	}
hf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1106(m, 1)
	a = m.M
	b = m.StepsLeft
	uj = *(*int64)(unsafe.Add(a, uint64(aE)))
	if uj&16 != 0 {
		goto hf
	}
hg:
	uk = *(*int64)(unsafe.Add(a, uint64(aD)))
	if base.I32_wrap_i64(uk)&1 != 0 {
		goto hh
	}
	iE = -5
hi:
	if guarded && uint64(X) >= m.MaxMem || !guarded && uint64(X)|(m.MemSize.Load()-uint64(X+8)) >= 1<<48 {
		panic(oob{})
	}
	ep = *(*int64)(unsafe.Add(a, uint64(X)))
	eq = 8
	f0 = X + eq
	if !guarded && uint64(f0)|(m.MemSize.Load()-uint64(f0+8)) >= 1<<48 {
		panic(oob{})
	}
	er = *(*int64)(unsafe.Add(a, uint64(f0)))
	if guarded && uint64(ep+eq) >= m.MaxMem || !guarded && uint64(ep+eq)|(m.MemSize.Load()-uint64(ep+eq+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ep+eq))) = er
	if guarded && uint64(er) >= m.MaxMem || !guarded && uint64(er)|(m.MemSize.Load()-uint64(er+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(er))) = ep
	*(*int64)(unsafe.Add(a, uint64(X))) = X
	*(*int64)(unsafe.Add(a, uint64(f0))) = X
	f1 = X + 24
	if !guarded && uint64(f1)|(m.MemSize.Load()-uint64(f1+4)) >= 1<<48 {
		panic(oob{})
	}
	Az = *(*int32)(unsafe.Add(a, uint64(f1)))
	if Az != 0 {
		goto hj
	}
	m.StepsLeft = b - 1
	Fn427(m, 290358, 1071, 290470, 0)
	a = m.M
	b = m.StepsLeft
hk:
	AB = *(*int32)(unsafe.Add(a, uint64(X+24)))
	if AB != 0 {
		goto f4
	}
	ul = m.G0
	J = ul - 32
	m.G0 = J
	es = aD - -64
	if guarded && uint64(es) >= m.MaxMem || !guarded && uint64(es)|(m.MemSize.Load()-uint64(es+8)) >= 1<<48 {
		panic(oob{})
	}
	um = *(*int64)(unsafe.Add(a, uint64(es)))
	if um != es {
		goto hl
	}
	uo = *(*int64)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	Fn3513(m, uo, aD)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	et = 12
	if guarded && uint64(f2+et) >= m.MaxMem || !guarded && uint64(f2+et)|(m.MemSize.Load()-uint64(f2+et+4)) >= 1<<48 {
		panic(oob{})
	}
	f3 = int64(*(*uint32)(unsafe.Add(a, uint64(f2+et))))
	a7 = 3
	a8 = 12018992
	if guarded && uint64(f3<<(uint(a7)%64)+a8) >= m.MaxMem || !guarded && uint64(f3<<(uint(a7)%64)+a8)|(m.MemSize.Load()-uint64(f3<<(uint(a7)%64)+a8+8)) >= 1<<48 {
		panic(oob{})
	}
	up = *(*int64)(unsafe.Add(a, uint64(f3<<(uint(a7)%64)+a8)))
	eu = up + 110672
	if guarded && uint64(eu) >= m.MaxMem || !guarded && uint64(eu)|(m.MemSize.Load()-uint64(eu+4)) >= 1<<48 {
		panic(oob{})
	}
	AC = *(*int32)(unsafe.Add(a, uint64(eu)))
	pz = 1
	*(*int32)(unsafe.Add(a, uint64(eu))) = AC - pz
	uq = m.G1
	ev = uq + et
	if guarded && uint64(ev) >= m.MaxMem || !guarded && uint64(ev)|(m.MemSize.Load()-uint64(ev+4)) >= 1<<48 {
		panic(oob{})
	}
	f4 = int64(*(*uint32)(unsafe.Add(a, uint64(ev))))
	if guarded && uint64(f4<<(uint(a7)%64)+a8) >= m.MaxMem || !guarded && uint64(f4<<(uint(a7)%64)+a8)|(m.MemSize.Load()-uint64(f4<<(uint(a7)%64)+a8+8)) >= 1<<48 {
		panic(oob{})
	}
	ur = *(*int64)(unsafe.Add(a, uint64(f4<<(uint(a7)%64)+a8)))
	ew = ur + 110676
	if guarded && uint64(ew) >= m.MaxMem || !guarded && uint64(ew)|(m.MemSize.Load()-uint64(ew+4)) >= 1<<48 {
		panic(oob{})
	}
	pA = *(*int32)(unsafe.Add(a, uint64(ew)))
	*(*int32)(unsafe.Add(a, uint64(ew))) = pA + pz
	if 4096 <= pA {
		goto hm
	}
hn:
	m.G0 = J + 32
	a9 = -64
	if guarded && uint64(d-a9) >= m.MaxMem || !guarded && uint64(d-a9)|(m.MemSize.Load()-uint64(d-a9+8)) >= 1<<48 {
		panic(oob{})
	}
	f8 = *(*int64)(unsafe.Add(a, uint64(d-a9)))
	if guarded && uint64(f8-a9) >= m.MaxMem || !guarded && uint64(f8-a9)|(m.MemSize.Load()-uint64(f8-a9+8)) >= 1<<48 {
		panic(oob{})
	}
	cV = *(*int64)(unsafe.Add(a, uint64(f8-a9)))
	if guarded && uint64(cV) >= m.MaxMem || !guarded && uint64(cV)|(m.MemSize.Load()-uint64(cV+8)) >= 1<<48 {
		panic(oob{})
	}
	bV = *(*int64)(unsafe.Add(a, uint64(cV)))
	uu = 0
	if guarded && uint64(bV) >= m.MaxMem || !guarded && uint64(bV)|(m.MemSize.Load()-uint64(bV+8)) >= 1<<48 {
		panic(oob{})
	}
	uv = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(bV))), base.Ui64(int64(-262145))))
	uw = *(*int64)(unsafe.Add(a, uint64(bV)))
	if uw&4194304 == uu {
		goto f3
	}
	ux = *(*int64)(unsafe.Add(a, uint64(bV)))
	if ux&16777216 != 0 {
		goto f2
	}
	ey = cV + 8
	m.StepsLeft = b - 1
	Fn1532(m, ey)
	a = m.M
	b = m.StepsLeft
	uy = *(*int64)(unsafe.Add(a, uint64(d)))
	lD = 1004
	m.StepsLeft = b - 1
	Fn1532(m, uy+lD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6483(m, cV, d, 2)
	a = m.M
	b = m.StepsLeft
	uz = *(*int64)(unsafe.Add(a, uint64(d)))
	ez = uz + lD
	uA = 0
	if guarded && uint64(ez) >= m.MaxMem || !guarded && uint64(ez)|(m.MemSize.Load()-uint64(ez+2)) >= 1<<48 {
		panic(oob{})
	}
	AH = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(ez)), 65535, base.Ui32(int32(1))))
	AI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[8]))))
	if AI != 0 {
		goto ho
	}
hp:
	uB = 0
	if !guarded && uint64(ey)|(m.MemSize.Load()-uint64(ey+2)) >= 1<<48 {
		panic(oob{})
	}
	AJ = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(ey)), 65535, base.Ui32(int32(1))))
	AK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[8]))))
	if AK != 0 {
		goto hq
	}
hr:
	f9 = bV + 88
	if !guarded && uint64(f9)|(m.MemSize.Load()-uint64(f9+4)) >= 1<<48 {
		panic(oob{})
	}
	AL = *(*int32)(unsafe.Add(a, uint64(f9)))
	if AL != 0 {
		goto hs
	}
	m.StepsLeft = b - 1
	Fn427(m, 290358, 1071, 290470, 0)
	a = m.M
	b = m.StepsLeft
ht:
	pG = pw + 1
	uC = *(*int64)(unsafe.Add(a, uint64(c)+736))
	if uC != c+736 {
		pw = pG
		px = iE
		goto hc
	}
	iI = pG
	iJ = iE
	goto ge
hd:
	uh = *(*int64)(unsafe.Add(a, uint64(aD)))
	if uh&4 != 0 {
		goto hu
	}
hv:
	goto he
hu:
	py = 2
	m.StepsLeft = b - 1
	Aw = Fn1391(m, aD, py, 2228, py)
	a = m.M
	b = m.StepsLeft
	goto hv
t:
	m.StepsLeft = b - 1
	Fn1797(m)
	a = m.M
	b = m.StepsLeft
	goto hg
hh:
	iE = px
	goto hi
hj:
	AA = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(f1))), base.Ui32(int32(1))))
	goto hk
hl:
	cQ = 16
	if guarded && uint64(J+cQ) >= m.MaxMem || !guarded && uint64(J+cQ)|(m.MemSize.Load()-uint64(J+cQ+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(J+cQ))) = 290668
	if guarded && uint64(J) >= m.MaxMem || !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(J)+8)) = 2907
	*(*int64)(unsafe.Add(a, uint64(J))) = 290358
	un = m.G0
	cR = un - cQ
	m.G0 = cR
	if guarded && uint64(cR) >= m.MaxMem || !guarded && uint64(cR)|(m.MemSize.Load()-uint64(cR+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cR)+8)) = J
	m.StepsLeft = b - 1
	Fn1592(m, 290329, J)
	a = m.M
	b = m.StepsLeft
	m.G0 = cR + cQ
	m.StepsLeft = b - 1
	Fn424(m, 290399, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hm:
	f5 = int64(*(*uint32)(unsafe.Add(a, uint64(ev))))
	if guarded && uint64(f5<<3+12018992) >= m.MaxMem || !guarded && uint64(f5<<3+12018992)|(m.MemSize.Load()-uint64(f5<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	f6 = *(*int64)(unsafe.Add(a, uint64(f5<<3+12018992)))
	pB = 0
	if guarded && uint64(f6+110676) >= m.MaxMem || !guarded && uint64(f6+110676)|(m.MemSize.Load()-uint64(f6+110676+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(f6+110676))) = pB
	if !guarded && m.MemSize.Load() < uint64(_consts[39]) {
		panic(oob{})
	}
	us = int64(*(*uint16)(unsafe.Add(a, _consts[26])))
	lB = 0
	iF = pB
hw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = int64(-1) << (uint(lB) % 64) & us
	if cS != 0 {
		goto hx
	}
	pF = iF
hy:
	ut = *(*int64)(unsafe.Add(a, _consts[40]))
	if !guarded && m.MemSize.Load() < uint64(_consts[41]) {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = base.B2i32(uint64(ut) < uint64(base.I64_extend_i32_s(pF)))
	goto hn
hx:
	AD = base.B2i32(cS&255 == 0)
	if cS&255 == 0 {
		goto hz
	}
	cT = cS
hA:
	AE = base.B2i32(cT&15 == 0)
	if cT&15 == 0 {
		goto hB
	}
	cU = cT
hC:
	AF = base.B2i32(cU&3 == 0)
	if cU&3 == 0 {
		goto hD
	}
	lC = cU
hE:
	if cS&255 == 0 {
		goto hF
	}
	iG = 0
hG:
	if cT&15 == 0 {
		goto hH
	}
	iH = iG
hI:
	if cU&3 == 0 {
		goto hJ
	}
	pC = iH
hK:
	pD = base.I32_wrap_i64(lC)&1 | pC ^ 1
	ex = base.I64_extend_i32_u(pD)
	if guarded && uint64(ex<<3+12018992) >= m.MaxMem || !guarded && uint64(ex<<3+12018992)|(m.MemSize.Load()-uint64(ex<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	f7 = *(*int64)(unsafe.Add(a, uint64(ex<<3+12018992)))
	if guarded && uint64(f7+110672) >= m.MaxMem || !guarded && uint64(f7+110672)|(m.MemSize.Load()-uint64(f7+110672+4)) >= 1<<48 {
		panic(oob{})
	}
	AG = *(*int32)(unsafe.Add(a, uint64(f7+110672)))
	pE = AG + iF
	if uint32(pD) < 15 {
		lB = ex + 1
		iF = pE
		goto hw
	}
	pF = pE
	goto hy
hz:
	cT = int64(uint64(cS) >> 8)
	goto hA
hB:
	cU = int64(uint64(cT) >> 4)
	goto hC
hD:
	lC = int64(uint64(cU) >> 2)
	goto hE
hF:
	iG = 8
	goto hG
hH:
	iH = iG | 4
	goto hI
hJ:
	pC = iH | 2
	goto hK
ho:
	m.StepsLeft = b - 1
	Fn227(m, ez)
	a = m.M
	b = m.StepsLeft
	goto hp
hq:
	m.StepsLeft = b - 1
	Fn227(m, ey)
	a = m.M
	b = m.StepsLeft
	goto hr
hs:
	AM = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(f9))), base.Ui32(int32(1))))
	goto ht
gf:
	pH = iI
	pI = iJ
hL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int64)(unsafe.Add(a, uint64(c)+728))
	ba = am + -64
	if guarded && uint64(ba) >= m.MaxMem || !guarded && uint64(ba)|(m.MemSize.Load()-uint64(ba+8)) >= 1<<48 {
		panic(oob{})
	}
	uF = *(*int64)(unsafe.Add(a, uint64(ba)))
	if uF&4 != 0 {
		goto hM
	}
hN:
	m.StepsLeft = b - 1
	Fn164(m)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if guarded && uint64(aF+8) >= m.MaxMem || !guarded && uint64(aF+8)|(m.MemSize.Load()-uint64(aF+8+4)) >= 1<<48 {
		panic(oob{})
	}
	AO = *(*int32)(unsafe.Add(a, uint64(aF+8)))
	if AO != 0 {
		goto u
	}
	if guarded && uint64(aF) >= m.MaxMem || !guarded && uint64(aF)|(m.MemSize.Load()-uint64(aF+8)) >= 1<<48 {
		panic(oob{})
	}
	uH = *(*int64)(unsafe.Add(a, uint64(aF)))
	if uH&16 == 0 {
		goto u
	}
	AP = m.G2
	if AP == 0 {
		goto u
	}
hO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1106(m, 1)
	a = m.M
	b = m.StepsLeft
	uI = *(*int64)(unsafe.Add(a, uint64(aF)))
	if uI&16 != 0 {
		goto hO
	}
hP:
	uJ = *(*int64)(unsafe.Add(a, uint64(ba)))
	if base.I32_wrap_i64(uJ)&1 != 0 {
		goto hQ
	}
	iK = -5
hR:
	uK = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(ba))), base.Ui64(int64(-262145))))
	if guarded && uint64(am) >= m.MaxMem || !guarded && uint64(am)|(m.MemSize.Load()-uint64(am+8)) >= 1<<48 {
		panic(oob{})
	}
	eA = *(*int64)(unsafe.Add(a, uint64(am)))
	eB = 8
	ga = am + eB
	if !guarded && uint64(ga)|(m.MemSize.Load()-uint64(ga+8)) >= 1<<48 {
		panic(oob{})
	}
	eC = *(*int64)(unsafe.Add(a, uint64(ga)))
	if guarded && uint64(eA+eB) >= m.MaxMem || !guarded && uint64(eA+eB)|(m.MemSize.Load()-uint64(eA+eB+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(eA+eB))) = eC
	if guarded && uint64(eC) >= m.MaxMem || !guarded && uint64(eC)|(m.MemSize.Load()-uint64(eC+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(eC))) = eA
	*(*int64)(unsafe.Add(a, uint64(am))) = am
	*(*int64)(unsafe.Add(a, uint64(ga))) = am
	gb = am + 24
	if !guarded && uint64(gb)|(m.MemSize.Load()-uint64(gb+4)) >= 1<<48 {
		panic(oob{})
	}
	AQ = *(*int32)(unsafe.Add(a, uint64(gb)))
	if AQ != 0 {
		goto hS
	}
	m.StepsLeft = b - 1
	Fn427(m, 290358, 1071, 290470, 0)
	a = m.M
	b = m.StepsLeft
hT:
	pK = pH + 1
	uL = *(*int64)(unsafe.Add(a, uint64(c)+720))
	if uL != c+720 {
		pH = pK
		pI = iK
		goto hL
	}
	pL = pK
	e5 = iK
	goto gg
hM:
	uG = *(*int64)(unsafe.Add(a, uint64(ba)))
	if uG&4 != 0 {
		goto hU
	}
hV:
	goto hN
hU:
	pJ = 2
	m.StepsLeft = b - 1
	AN = Fn1391(m, ba, pJ, 2228, pJ)
	a = m.M
	b = m.StepsLeft
	goto hV
u:
	m.StepsLeft = b - 1
	Fn1797(m)
	a = m.M
	b = m.StepsLeft
	goto hP
hQ:
	iK = pI
	goto hR
hS:
	AR = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(gb))), base.Ui32(int32(1))))
	goto hT
gh:
	uM = m.G0
	lE = 16
	bW = uM - lE
	m.G0 = bW
	lF = l0 + lE
	m.StepsLeft = b - 1
	Fn1488(m, lF)
	a = m.M
	b = m.StepsLeft
	lG = l0 + 56
	m.StepsLeft = b - 1
	Fn1544(m, lG)
	a = m.M
	b = m.StepsLeft
	AS = int32(*(*uint8)(unsafe.Add(a, uint64(l0))))
	if AS&2 != 0 {
		goto hW
	}
	if guarded && uint64(bW) >= m.MaxMem || !guarded && uint64(bW)|(m.MemSize.Load()-uint64(bW+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bW))) = l0 + 928
	m.StepsLeft = b - 1
	Fn1568(m, 399892, bW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint64(l0+8))) = e5
	uQ = *(*int64)(unsafe.Add(a, uint64(l0)))
	*(*int64)(unsafe.Add(a, uint64(l0))) = uQ | 2
	bb = *(*int64)(unsafe.Add(a, uint64(l0+96)))
	if bb == 0 {
		goto ap
	}
	if guarded && uint64(bb+8) >= m.MaxMem || !guarded && uint64(bb+8)|(m.MemSize.Load()-uint64(bb+8+4)) >= 1<<48 {
		panic(oob{})
	}
	pM = *(*int32)(unsafe.Add(a, uint64(bb+8)))
	lI = l0 + 1028
	AV = *(*int32)(unsafe.Add(a, uint64(lI)))
	if pM == AV {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint64(lI))) = pM
	uR = *(*int64)(unsafe.Add(a, _consts[6]))
	if !guarded && uint64(bb+104)|(m.MemSize.Load()-uint64(bb+104+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bb+104))) = uR
	m.StepsLeft = b - 1
	AW = Fn1394(m, l0+168, 3, 1, 0)
	a = m.M
	b = m.StepsLeft
ap:
	AX = 0
	*(*uint8)(unsafe.Add(a, uint64(l0+56))) = uint8(AX)
	hP = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	bY = *(*int64)(unsafe.Add(a, uint64(l0+40)))
	if guarded && uint64(bY) >= m.MaxMem || !guarded && uint64(bY)|(m.MemSize.Load()-uint64(bY+8)) >= 1<<48 {
		panic(oob{})
	}
	uS = *(*int64)(unsafe.Add(a, uint64(bY)))
	if uS&4 != 0 {
		gc = bY
		gd = hP
		goto v
	}
	lJ = 4
	uT = 0
	uU = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(bY))), base.Ui64(lJ)))
	if uU&lJ == uT {
		cW = hP
		goto aq
	}
	gc = bY
	gd = hP
v:
	m.StepsLeft = b - 1
	Fn4985(m, gc)
	a = m.M
	b = m.StepsLeft
	cW = gd
aq:
	iL = *(*int32)(unsafe.Add(a, uint64(l0+8)))
	pN = 16711935
	if iL != -108 {
		goto hX
	}
	pO = 0
hY:
	if guarded && uint64(cW+32) >= m.MaxMem || !guarded && uint64(cW+32)|(m.MemSize.Load()-uint64(cW+32+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(cW+32))) = pO
	m.StepsLeft = b - 1
	AY = Fn6519(m, l0, 131072)
	a = m.M
	b = m.StepsLeft
ar:
	m.StepsLeft = b - 1
	Fn1491(m, lF)
	a = m.M
	b = m.StepsLeft
	m.G0 = bW + 16
	goto gi
hW:
	AT = *(*int32)(unsafe.Add(a, uint64(l0+8)))
	AU = 0
	*(*uint8)(unsafe.Add(a, uint64(lG))) = uint8(AU)
	if e5 != -108 {
		goto ar
	}
	if AT == -108 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint64(l0+8))) = -108
	hO = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	bX = *(*int64)(unsafe.Add(a, uint64(l0+40)))
	if guarded && uint64(bX) >= m.MaxMem || !guarded && uint64(bX)|(m.MemSize.Load()-uint64(bX+8)) >= 1<<48 {
		panic(oob{})
	}
	uN = *(*int64)(unsafe.Add(a, uint64(bX)))
	if uN&4 != 0 {
		gc = bX
		gd = hO
		goto v
	}
	lH = 4
	uO = 0
	uP = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(bX))), base.Ui64(lH)))
	if uP&lH != uO {
		gc = bX
		gd = hO
		goto v
	}
	cW = hO
	goto aq
hX:
	pO = base.I32_rotr(iL&pN, int32(8)) | base.I32_rotr(iL, int32(24))&pN
	goto hY
gj:
	m.StepsLeft = b - 1
	Fn1562(m, n)
	a = m.M
	b = m.StepsLeft
	goto gk
gl:
	if !guarded && uint64(bZ+43)|(m.MemSize.Load()-uint64(bZ+43+1)) >= 1<<48 {
		panic(oob{})
	}
	A3 = int32(*(*uint8)(unsafe.Add(a, uint64(bZ+43))))
	if A3&4 != 0 {
		iN = e5
		goto al
	}
	goto gm
gn:
	A6 = 0
	*(*uint8)(unsafe.Add(a, uint64(lN))) = uint8(A6)
	goto gt
gr:
	pT = base.I32_rotr(iM&pS, int32(8)) | base.I32_rotr(iM, int32(24))&pS
	goto gs
gu:
	u1 = 0
	if guarded && uint64(R) >= m.MaxMem || !guarded && uint64(R)|(m.MemSize.Load()-uint64(R+8)) >= 1<<48 {
		panic(oob{})
	}
	u2 = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(R))), base.Ui64(int64(-3))))
	u3 = *(*int64)(unsafe.Add(a, uint64(R)))
	if u3&4 != u1 {
		goto hZ
	}
h0:
	u5 = *(*int64)(unsafe.Add(a, uint64(R)))
	if base.I32_wrap_i64(u5)&1 != 0 {
		goto h1
	}
	pV = -5
h2:
	if !guarded && uint64(R+88)|(m.MemSize.Load()-uint64(R+88+4)) >= 1<<48 {
		panic(oob{})
	}
	Bc = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(R+88))), base.Ui32(int32(1))))
	hi = pV
	goto gv
hZ:
	u4 = *(*int64)(unsafe.Add(a, uint64(R)))
	if u4&4 != 0 {
		goto h3
	}
h4:
	goto h0
h3:
	pU = 2
	m.StepsLeft = b - 1
	Bb = Fn1391(m, R, pU, 2228, pU)
	a = m.M
	b = m.StepsLeft
	goto h4
h1:
	pV = 0
	goto h2
gw:
	u8 = m.G0
	lQ = 16
	b2 = u8 - lQ
	m.G0 = b2
	lR = l0 + lQ
	m.StepsLeft = b - 1
	Fn1488(m, lR)
	a = m.M
	b = m.StepsLeft
	lS = l0 + 56
	m.StepsLeft = b - 1
	Fn1544(m, lS)
	a = m.M
	b = m.StepsLeft
	Bh = int32(*(*uint8)(unsafe.Add(a, uint64(l0))))
	if Bh&2 != 0 {
		goto h5
	}
	if guarded && uint64(b2) >= m.MaxMem || !guarded && uint64(b2)|(m.MemSize.Load()-uint64(b2+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b2))) = l0 + 928
	m.StepsLeft = b - 1
	Fn1568(m, 399892, b2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint64(l0+8))) = hi
	vc = *(*int64)(unsafe.Add(a, uint64(l0)))
	*(*int64)(unsafe.Add(a, uint64(l0))) = vc | 2
	bd = *(*int64)(unsafe.Add(a, uint64(l0+96)))
	if bd == 0 {
		goto as
	}
	if guarded && uint64(bd+8) >= m.MaxMem || !guarded && uint64(bd+8)|(m.MemSize.Load()-uint64(bd+8+4)) >= 1<<48 {
		panic(oob{})
	}
	pX = *(*int32)(unsafe.Add(a, uint64(bd+8)))
	lU = l0 + 1028
	Bk = *(*int32)(unsafe.Add(a, uint64(lU)))
	if pX == Bk {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint64(lU))) = pX
	vd = *(*int64)(unsafe.Add(a, _consts[6]))
	if !guarded && uint64(bd+104)|(m.MemSize.Load()-uint64(bd+104+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bd+104))) = vd
	m.StepsLeft = b - 1
	Bl = Fn1394(m, l0+168, 3, 1, 0)
	a = m.M
	b = m.StepsLeft
as:
	Bm = 0
	*(*uint8)(unsafe.Add(a, uint64(l0+56))) = uint8(Bm)
	hS = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	b4 = *(*int64)(unsafe.Add(a, uint64(l0+40)))
	if guarded && uint64(b4) >= m.MaxMem || !guarded && uint64(b4)|(m.MemSize.Load()-uint64(b4+8)) >= 1<<48 {
		panic(oob{})
	}
	ve = *(*int64)(unsafe.Add(a, uint64(b4)))
	if ve&4 != 0 {
		gf = b4
		gg = hS
		goto w
	}
	lV = 4
	vf = 0
	vg = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(b4))), base.Ui64(lV)))
	if vg&lV == vf {
		cY = hS
		goto at
	}
	gf = b4
	gg = hS
w:
	m.StepsLeft = b - 1
	Fn4985(m, gf)
	a = m.M
	b = m.StepsLeft
	cY = gg
at:
	iO = *(*int32)(unsafe.Add(a, uint64(l0+8)))
	pY = 16711935
	if iO != -108 {
		goto h6
	}
	pZ = 0
h7:
	if guarded && uint64(cY+32) >= m.MaxMem || !guarded && uint64(cY+32)|(m.MemSize.Load()-uint64(cY+32+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(cY+32))) = pZ
	m.StepsLeft = b - 1
	Bn = Fn6519(m, l0, 131072)
	a = m.M
	b = m.StepsLeft
au:
	m.StepsLeft = b - 1
	Fn1491(m, lR)
	a = m.M
	b = m.StepsLeft
	m.G0 = b2 + 16
	goto gx
h5:
	Bi = *(*int32)(unsafe.Add(a, uint64(l0+8)))
	Bj = 0
	*(*uint8)(unsafe.Add(a, uint64(lS))) = uint8(Bj)
	if hi != -108 {
		goto au
	}
	if Bi == -108 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint64(l0+8))) = -108
	hR = *(*int64)(unsafe.Add(a, uint64(l0+48)))
	b3 = *(*int64)(unsafe.Add(a, uint64(l0+40)))
	if guarded && uint64(b3) >= m.MaxMem || !guarded && uint64(b3)|(m.MemSize.Load()-uint64(b3+8)) >= 1<<48 {
		panic(oob{})
	}
	u9 = *(*int64)(unsafe.Add(a, uint64(b3)))
	if u9&4 != 0 {
		gf = b3
		gg = hR
		goto w
	}
	lT = 4
	va = 0
	vb = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(b3))), base.Ui64(lT)))
	if vb&lT != va {
		gf = b3
		gg = hR
		goto w
	}
	cY = hR
	goto at
h6:
	pZ = base.I32_rotr(iO&pY, int32(8)) | base.I32_rotr(iO, int32(24))&pY
	goto h7
gy:
	iP = *(*int32)(unsafe.Add(a, uint64(c)+756))
	gh = *(*int64)(unsafe.Add(a, uint64(c)+760))
	gi = l0 + 264
	gj = m.G1
	eE = gj + 1032
	if guarded && uint64(eE) >= m.MaxMem || !guarded && uint64(eE)|(m.MemSize.Load()-uint64(eE+2)) >= 1<<48 {
		panic(oob{})
	}
	p0 = int32(*(*uint16)(unsafe.Add(a, uint64(eE))))
	Br = p0 | 8
	*(*uint16)(unsafe.Add(a, uint64(eE))) = uint16(Br)
	if !guarded && uint64(gj+1824)|(m.MemSize.Load()-uint64(gj+1824+8)) >= 1<<48 {
		panic(oob{})
	}
	lX = *(*int64)(unsafe.Add(a, uint64(gj+1824)))
	if lX != 0 {
		goto h8
	}
h9:
	lY = 0
	vh = m.G1
	vi = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(gi))), base.Ui64(lY), base.Ui64(vh)))
	if vi != lY {
		goto ia
	}
ib:
	vj = m.G1
	eF = vj + 1032
	if guarded && uint64(eF) >= m.MaxMem || !guarded && uint64(eF)|(m.MemSize.Load()-uint64(eF+2)) >= 1<<48 {
		panic(oob{})
	}
	Bs = int32(*(*uint16)(unsafe.Add(a, uint64(eF))))
	Bt = Bs&65527 | int32(uint32(p0)>>3)&1<<3&8
	*(*uint16)(unsafe.Add(a, uint64(eF))) = uint16(Bt)
	Bu = *(*int32)(unsafe.Add(a, uint64(l0+1016)))
	if 0 < iP-Bu {
		goto ic
	}
id:
	vo = 0
	l6 = m.G1
	vp = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(gi))), base.Ui64(l6), base.Ui64(vo)))
	if vp != l6 {
		goto ie
	}
ig:
	goto gz
h8:
	m.StepsLeft = b - 1
	Fn8314(m, lX, 1)
	a = m.M
	b = m.StepsLeft
	goto h9
ia:
	m.StepsLeft = b - 1
	Fn1489(m, gi)
	a = m.M
	b = m.StepsLeft
	goto ib
ic:
	vk = m.G0
	S = vk - 32
	m.G0 = S
	m.StepsLeft = b - 1
	Bv = Fn1486(m, l0+264)
	a = m.M
	b = m.StepsLeft
	if Bv != 0 {
		goto ih
	}
	if guarded && uint64(S+16) >= m.MaxMem || !guarded && uint64(S+16)|(m.MemSize.Load()-uint64(S+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(S+16))) = 399490
	if guarded && uint64(S) >= m.MaxMem || !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(S)+8)) = 1077
	*(*int64)(unsafe.Add(a, uint64(S))) = 399309
	m.StepsLeft = b - 1
	Fn1568(m, 399280, S)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn424(m, 399362, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ii:
	goto id
ih:
	m.StepsLeft = b - 1
	Bw = Fn6524(m, l0, iP, gh, 131072)
	a = m.M
	b = m.StepsLeft
	if Bw == 0 {
		goto ij
	}
ik:
	m.G0 = S + 32
	goto ii
ij:
	lZ = l0 + 56
	m.StepsLeft = b - 1
	Fn1544(m, lZ)
	a = m.M
	b = m.StepsLeft
	l1 = l0 + 848
	l2 = *(*int64)(unsafe.Add(a, uint64(l1)))
	l3 = gh - l2
	if uint64(gh) < uint64(l2) {
		goto il
	}
	l4 = l3
im:
	*(*int32)(unsafe.Add(a, uint64(l0+1016))) = iP
	*(*int64)(unsafe.Add(a, uint64(l1))) = gh
	l5 = l0 + 856
	vn = *(*int64)(unsafe.Add(a, uint64(l5)))
	*(*int64)(unsafe.Add(a, uint64(l5))) = vn + l4
	Bx = 0
	*(*uint8)(unsafe.Add(a, uint64(lZ))) = uint8(Bx)
	goto ik
il:
	vl = *(*int64)(unsafe.Add(a, uint64(l0+872)))
	vm = *(*int64)(unsafe.Add(a, uint64(l0+864)))
	l4 = vl + l3 - vm
	goto im
ie:
	m.StepsLeft = b - 1
	Fn1492(m, gi)
	a = m.M
	b = m.StepsLeft
	goto ig
gA:
	l8 = l7 + 4611686018427387902
	goto gB
gC:
	ma = l9 + 4611686018427387902
	goto gD
gE:
	mb = 0
	goto gF
gG:
	md = mc + 4611686018427387902
	goto gH
gI:
	mf = me + 4611686018427387902
	goto gJ
gL:
	e = mg
in:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vu = 0
	By = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(h)), 65535, base.Ui32(int32(1))))
	Bz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[8]))))
	if Bz != 0 {
		goto io
	}
ip:
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, uint64(e)))
	eG = v + 88
	if guarded && uint64(eG) >= m.MaxMem || !guarded && uint64(eG)|(m.MemSize.Load()-uint64(eG+4)) >= 1<<48 {
		panic(oob{})
	}
	BA = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(eG))), base.Ui32(int32(1))))
	hU = e + 8
	m.StepsLeft = b - 1
	Fn1532(m, hU)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(e+40)|(m.MemSize.Load()-uint64(e+40+8)) >= 1<<48 {
		panic(oob{})
	}
	vv = *(*int64)(unsafe.Add(a, uint64(e+40)))
	if vv != d {
		goto fV
	}
	hV = e + 32
	mh = *(*int64)(unsafe.Add(a, uint64(hV)))
	if mh != 0 {
		goto iq
	}
	ml = e + 24
	mm = *(*int64)(unsafe.Add(a, uint64(ml)))
	if mm == 0 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn3483(m, mm)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(ml))) = 0
ir:
	if !guarded && uint64(e+104)|(m.MemSize.Load()-uint64(e+104+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e+104))) = 0
av:
	m.StepsLeft = b - 1
	Fn1532(m, h)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(e+72)|(m.MemSize.Load()-uint64(e+72+8)) >= 1<<48 {
		panic(oob{})
	}
	mn = *(*int64)(unsafe.Add(a, uint64(e+72)))
	if mn != 0 {
		goto is
	}
it:
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+8)) >= 1<<48 {
		panic(oob{})
	}
	vy = *(*int64)(unsafe.Add(a, uint64(v)))
	if vy&524288 == 0 {
		goto g
	}
	vz = *(*int64)(unsafe.Add(a, uint64(e+48)))
	if vz != 0 {
		goto g
	}
	vA = 0
	vB = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(v))), base.Ui64(int64(-524289))))
	vC = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(v))), base.Ui64(int64(-4194305))))
	gn = *(*int64)(unsafe.Add(a, uint64(v+16)))
	if guarded && uint64(gn+24) >= m.MaxMem || !guarded && uint64(gn+24)|(m.MemSize.Load()-uint64(gn+24+8)) >= 1<<48 {
		panic(oob{})
	}
	eL = *(*int64)(unsafe.Add(a, uint64(gn+24)))
	if eL == vA {
		goto g
	}
	if guarded && uint64(eL) >= m.MaxMem || !guarded && uint64(eL)|(m.MemSize.Load()-uint64(eL+8)) >= 1<<48 {
		panic(oob{})
	}
	gp = *(*int64)(unsafe.Add(a, uint64(eL)))
	if guarded && uint64(gp+40) >= m.MaxMem || !guarded && uint64(gp+40)|(m.MemSize.Load()-uint64(gp+40+8)) >= 1<<48 {
		panic(oob{})
	}
	vD = *(*int64)(unsafe.Add(a, uint64(gp+40)))
	vE = *(*int64)(unsafe.Add(a, _consts[44]))
	if vD == vE {
		goto g
	}
	vF = 0
	vG = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(v))), base.Ui64(int64(-17))))
	vH = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(v))), base.Ui64(int64(-33))))
	vI = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(v))), base.Ui64(int64(-9))))
	*(*int64)(unsafe.Add(a, uint64(v+48))) = vF
g:
	vJ = *(*int64)(unsafe.Add(a, uint64(v)))
	if vJ&4194304 != 0 {
		goto iu
	}
	v4 = *(*int64)(unsafe.Add(a, uint64(v)))
	if v4&2 != 0 {
		goto fU
	}
	v5 = *(*int64)(unsafe.Add(a, uint64(e+48)))
	iQ = base.B2i32(v5 != 0)
aw:
	v6 = m.G0
	f = v6 - 128
	m.G0 = f
	b6 = *(*int64)(unsafe.Add(a, uint64(e)))
	eS = *(*int64)(unsafe.Add(a, uint64(e+40)))
	if eS != 0 {
		goto iv
	}
	v8 = *(*int64)(unsafe.Add(a, uint64(e+48)))
	if v8 == 0 {
		goto iw
	}
ix:
	v9 = 0
	if guarded && uint64(b6) >= m.MaxMem || !guarded && uint64(b6)|(m.MemSize.Load()-uint64(b6+8)) >= 1<<48 {
		panic(oob{})
	}
	wa = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(b6))), base.Ui64(int64(-4194305))))
	m.StepsLeft = b - 1
	Fn6484(m, e)
	a = m.M
	b = m.StepsLeft
	mD = e + 40
	wb = *(*int64)(unsafe.Add(a, uint64(mD)))
	if wb == v9 {
		goto iy
	}
	mE = e + 48
	mF = *(*int64)(unsafe.Add(a, uint64(mE)))
	*(*int64)(unsafe.Add(a, uint64(mD))) = mF
	mG = 0
	*(*int64)(unsafe.Add(a, uint64(mE))) = mG
	wc = *(*int64)(unsafe.Add(a, uint64(b6)))
	if wc&524288 == mG {
		goto iz
	}
	p7 = 2
iA:
	m.StepsLeft = b - 1
	Fn6483(m, e, mF, p7)
	a = m.M
	b = m.StepsLeft
	gB = *(*int64)(unsafe.Add(a, uint64(e+40)))
	if guarded && uint64(gB+12) >= m.MaxMem || !guarded && uint64(gB+12)|(m.MemSize.Load()-uint64(gB+12+4)) >= 1<<48 {
		panic(oob{})
	}
	BO = *(*int32)(unsafe.Add(a, uint64(gB+12)))
	if BO != 0 {
		goto iB
	}
	iS = 0
	if wa&4194304 == 0 {
		hj = iS
		goto x
	}
	wd = *(*int64)(unsafe.Add(a, uint64(b6)))
	if wd&4194304 != 0 {
		hj = iS
		goto x
	}
	we = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(b6))), base.Ui64(int64(4194304))))
	hj = iS
x:
	m.G0 = f + 128
	wf = 0
	BP = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(hU)), 65535, base.Ui32(int32(1))))
	BQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[8]))))
	if BQ != 0 {
		goto iC
	}
iD:
	if hj != 0 {
		goto iE
	}
iF:
	if iQ != 0 {
		goto c
	}
	wg = *(*int64)(unsafe.Add(a, uint64(v)))
	if wg&2 != 0 {
		goto c
	}
	BR = *(*int32)(unsafe.Add(a, uint64(eG)))
	if BR != 1 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint64(v+16)))
	if guarded && uint64(r+24) >= m.MaxMem || !guarded && uint64(r+24)|(m.MemSize.Load()-uint64(r+24+8)) >= 1<<48 {
		panic(oob{})
	}
	wh = *(*int64)(unsafe.Add(a, uint64(r+24)))
	if wh != 0 {
		goto c
	}
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+8)) >= 1<<48 {
		panic(oob{})
	}
	wi = *(*int64)(unsafe.Add(a, uint64(r)))
	if base.I32_wrap_i64(wi)&1 != 0 {
		goto c
	}
	wj = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(r))), base.Ui64(int64(1))))
	if base.I32_wrap_i64(wj)&1 != 0 {
		goto c
	}
	gC = r + 52
	if !guarded && uint64(gC)|(m.MemSize.Load()-uint64(gC+4)) >= 1<<48 {
		panic(oob{})
	}
	BS = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(gC))), base.Ui32(int32(1))))
	mH = v + 88
	BT = *(*int32)(unsafe.Add(a, uint64(mH)))
	if BT != 0 {
		goto iG
	}
	m.StepsLeft = b - 1
	Fn427(m, 290358, 1071, 290470, 0)
	a = m.M
	b = m.StepsLeft
iH:
	m.StepsLeft = b - 1
	BV = Fn5014(m, r)
	a = m.M
	b = m.StepsLeft
	wk = 0
	wl = m.G0
	aG = wl - 16
	m.G0 = aG
	wm = int64(base.AtomicRmwXorU64((*uint64)(unsafe.Add(a, uint64(r))), base.Ui64(int64(1))))
	if wm&128 != wk {
		goto iI
	}
iJ:
	m.G0 = aG + 16
	p8 = 1
	BX = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(gC))), base.Ui32(p8)))
	if BX != p8 {
		goto ax
	}
	h1 = 0
	wq = m.G0
	Z = wq - 16
	m.G0 = Z
	if guarded && uint64(Z) >= m.MaxMem || !guarded && uint64(Z)|(m.MemSize.Load()-uint64(Z+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(Z)+8)) = h1
	*(*int64)(unsafe.Add(a, uint64(Z))) = h1
	m.StepsLeft = b - 1
	Fn2825(m, r, Z+8, Z)
	a = m.M
	b = m.StepsLeft
	mJ = *(*int64)(unsafe.Add(a, uint64(Z)+8))
	if mJ != h1 {
		goto iK
	}
iL:
	BY = *(*int32)(unsafe.Add(a, _consts[1]))
	if 0 < BY {
		goto iM
	}
iN:
	ws = *(*int64)(unsafe.Add(a, uint64(r)))
	if ws&64 != 0 {
		goto iO
	}
	p9 = 0
iP:
	m.StepsLeft = b - 1
	Fn3404(m, r, p9)
	a = m.M
	b = m.StepsLeft
	m.G0 = Z + 16
ax:
	aa = m.G1
	if guarded && uint64(aa+8) >= m.MaxMem || !guarded && uint64(aa+8)|(m.MemSize.Load()-uint64(aa+8+4)) >= 1<<48 {
		panic(oob{})
	}
	B2 = *(*int32)(unsafe.Add(a, uint64(aa+8)))
	if B2 != 0 {
		goto ay
	}
	if guarded && uint64(aa) >= m.MaxMem || !guarded && uint64(aa)|(m.MemSize.Load()-uint64(aa+8)) >= 1<<48 {
		panic(oob{})
	}
	wt = *(*int64)(unsafe.Add(a, uint64(aa)))
	if wt&16 == 0 {
		goto ay
	}
	wu = 0
	B3 = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(h)), 65535, base.Ui32(int32(1))))
	B4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[8]))))
	if B4 != 0 {
		goto iQ
	}
iR:
	ab = m.G1
	if guarded && uint64(ab+12) >= m.MaxMem || !guarded && uint64(ab+12)|(m.MemSize.Load()-uint64(ab+12+4)) >= 1<<48 {
		panic(oob{})
	}
	gD = int64(*(*uint32)(unsafe.Add(a, uint64(ab+12))))
	if guarded && uint64(gD<<3+12018992) >= m.MaxMem || !guarded && uint64(gD<<3+12018992)|(m.MemSize.Load()-uint64(gD<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	wv = *(*int64)(unsafe.Add(a, uint64(gD<<3+12018992)))
	eU = wv + 90184
	if guarded && uint64(eU) >= m.MaxMem || !guarded && uint64(eU)|(m.MemSize.Load()-uint64(eU+4)) >= 1<<48 {
		panic(oob{})
	}
	B5 = *(*int32)(unsafe.Add(a, uint64(eU)))
	qa = B5 + 1
	*(*int32)(unsafe.Add(a, uint64(eU))) = qa
	if qa&127 != 0 {
		goto b
	}
	B6 = m.G2
	if B6 == 0 {
		goto b
	}
	if guarded && uint64(ab+8) >= m.MaxMem || !guarded && uint64(ab+8)|(m.MemSize.Load()-uint64(ab+8+4)) >= 1<<48 {
		panic(oob{})
	}
	B7 = *(*int32)(unsafe.Add(a, uint64(ab+8)))
	if B7&520158976 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	mL = Fn256(m)
	a = m.M
	b = m.StepsLeft
	mM = ab + 12
	gE = int64(*(*uint32)(unsafe.Add(a, uint64(mM))))
	if guarded && uint64(gE<<3+12018992) >= m.MaxMem || !guarded && uint64(gE<<3+12018992)|(m.MemSize.Load()-uint64(gE<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	gF = *(*int64)(unsafe.Add(a, uint64(gE<<3+12018992)))
	if guarded && uint64(gF+90176) >= m.MaxMem || !guarded && uint64(gF+90176)|(m.MemSize.Load()-uint64(gF+90176+8)) >= 1<<48 {
		panic(oob{})
	}
	ww = *(*int64)(unsafe.Add(a, uint64(gF+90176)))
	gG = m.G3
	if guarded && uint64(gG) >= m.MaxMem || !guarded && uint64(gG)|(m.MemSize.Load()-uint64(gG+4)) >= 1<<48 {
		panic(oob{})
	}
	B8 = *(*int32)(unsafe.Add(a, uint64(gG)))
	if B8 == 0 {
		goto iS
	}
iT:
	m.StepsLeft = b - 1
	Fn165(m)
	a = m.M
	b = m.StepsLeft
az:
	if uint64(mL-ww) < 20000000 {
		goto b
	}
	B9 = *(*int32)(unsafe.Add(a, uint64(ab+12)))
	if B9 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	wx = Fn163(m)
	a = m.M
	b = m.StepsLeft
	gJ = m.G3
	if guarded && uint64(gJ) >= m.MaxMem || !guarded && uint64(gJ)|(m.MemSize.Load()-uint64(gJ+4)) >= 1<<48 {
		panic(oob{})
	}
	Ca = *(*int32)(unsafe.Add(a, uint64(gJ)))
	if Ca == 0 {
		goto iU
	}
iV:
	m.StepsLeft = b - 1
	Fn165(m)
	a = m.M
	b = m.StepsLeft
b:
	Cb = *(*int32)(unsafe.Add(a, uint64(aa+8)))
	if Cb != 0 {
		goto y
	}
	wy = *(*int64)(unsafe.Add(a, uint64(aa)))
	if wy&16 == 0 {
		goto y
	}
	Cc = m.G2
	if Cc == 0 {
		goto y
	}
iW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1106(m, 1)
	a = m.M
	b = m.StepsLeft
	wz = *(*int64)(unsafe.Add(a, uint64(aa)))
	if wz&16 != 0 {
		goto iW
	}
iX:
	m.StepsLeft = b - 1
	Fn1532(m, h)
	a = m.M
	b = m.StepsLeft
ay:
	mR = *(*int64)(unsafe.Add(a, uint64(hT)))
	if mR != 0 {
		e = mR
		goto in
	}
	goto gM
io:
	m.StepsLeft = b - 1
	Fn227(m, h)
	a = m.M
	b = m.StepsLeft
	goto ip
iq:
	m.StepsLeft = b - 1
	Fn3483(m, mh)
	a = m.M
	b = m.StepsLeft
	mi = 0
	*(*int64)(unsafe.Add(a, uint64(hV))) = mi
	mj = e + 24
	mk = *(*int64)(unsafe.Add(a, uint64(mj)))
	if mk == mi {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint64(mj))) = 0
	*(*int64)(unsafe.Add(a, uint64(hV))) = mk
	goto ir
is:
	eH = mn + 128
	if guarded && uint64(eH) >= m.MaxMem || !guarded && uint64(eH)|(m.MemSize.Load()-uint64(eH+4)) >= 1<<48 {
		panic(oob{})
	}
	BB = *(*int32)(unsafe.Add(a, uint64(eH)))
	*(*int32)(unsafe.Add(a, uint64(eH))) = BB + 1
	an = *(*int64)(unsafe.Add(a, uint64(e+72)))
	if an == 0 {
		goto z
	}
	if guarded && uint64(an) >= m.MaxMem || !guarded && uint64(an)|(m.MemSize.Load()-uint64(an+8)) >= 1<<48 {
		panic(oob{})
	}
	mo = *(*int64)(unsafe.Add(a, uint64(an)))
	eI = 80
	gk = e + eI
	if !guarded && uint64(gk)|(m.MemSize.Load()-uint64(gk+8)) >= 1<<48 {
		panic(oob{})
	}
	gl = *(*int64)(unsafe.Add(a, uint64(gk)))
	b5 = 88
	if !guarded && uint64(e+b5)|(m.MemSize.Load()-uint64(e+b5+8)) >= 1<<48 {
		panic(oob{})
	}
	eJ = *(*int64)(unsafe.Add(a, uint64(e+b5)))
	if guarded && uint64(gl+b5) >= m.MaxMem || !guarded && uint64(gl+b5)|(m.MemSize.Load()-uint64(gl+b5+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(gl+b5))) = eJ
	hW = *(*int64)(unsafe.Add(a, uint64(gk)))
	if guarded && uint64(eJ+eI) >= m.MaxMem || !guarded && uint64(eJ+eI)|(m.MemSize.Load()-uint64(eJ+eI+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(eJ+eI))) = hW
	eK = an + 56
	if !guarded && uint64(eK)|(m.MemSize.Load()-uint64(eK+8)) >= 1<<48 {
		panic(oob{})
	}
	vw = *(*int64)(unsafe.Add(a, uint64(eK)))
	if e == vw {
		goto iY
	}
iZ:
	mq = 0
	*(*int64)(unsafe.Add(a, uint64(e+72))) = mq
	BC = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	Fn8896(m, mo+808, -1, BC)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6540(m, e)
	a = m.M
	b = m.StepsLeft
	vx = *(*int64)(unsafe.Add(a, uint64(eK)))
	if vx != mq {
		goto z
	}
	BD = *(*int32)(unsafe.Add(a, uint64(an+12)))
	if BD != 8 {
		goto z
	}
	gm = an + 112
	if !guarded && uint64(gm)|(m.MemSize.Load()-uint64(gm+8)) >= 1<<48 {
		panic(oob{})
	}
	hX = *(*int64)(unsafe.Add(a, uint64(gm)))
	if hX != 0 {
		goto i0
	}
i1:
	m.StepsLeft = b - 1
	Fn6502(m, mo, an)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6471(m, an)
	a = m.M
	b = m.StepsLeft
z:
	goto it
iY:
	if e != hW {
		goto i2
	}
	mp = 0
i3:
	*(*int64)(unsafe.Add(a, uint64(eK))) = mp
	goto iZ
i2:
	mp = hW
	goto i3
i0:
	mr = *(*int64)(unsafe.Add(a, _consts[6]))
	ms = mr - hX
	if uint64(mr) < uint64(hX) {
		goto i4
	}
	mt = ms
i5:
	*(*int64)(unsafe.Add(a, uint64(gm))) = mt
	goto i1
i4:
	mt = ms + 4611686018427387902
	goto i5
iu:
	ao = m.G0
	F = ao + -64
	m.G0 = F
	K = *(*int64)(unsafe.Add(a, uint64(e)))
	if guarded && uint64(K) >= m.MaxMem || !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+8)) >= 1<<48 {
		panic(oob{})
	}
	vK = *(*int64)(unsafe.Add(a, uint64(K)))
	if vK&2 == 0 {
		goto i6
	}
i7:
	mu = e + 72
	vM = *(*int64)(unsafe.Add(a, uint64(mu)))
	if vM != 0 {
		goto i8
	}
i9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vN = *(*int64)(unsafe.Add(a, uint64(K)))
	if vN&8388608 == 0 {
		goto ja
	}
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn167(m)
	a = m.M
	b = m.StepsLeft
	vQ = *(*int64)(unsafe.Add(a, uint64(K)))
	if vQ&8388608 != 0 {
		goto aA
	}
	goto i9
jb:
	p5 = 1
	BM = int32(*(*uint8)(unsafe.Add(a, uint64(l0))))
	if BM&2 == 0 {
		iQ = p5
		goto aw
	}
	v3 = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(v))), base.Ui64(int64(-4194305))))
	iQ = p5
	goto aw
i8:
	if guarded && uint64(ao+-16) >= m.MaxMem || !guarded && uint64(ao+-16)|(m.MemSize.Load()-uint64(ao+-16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ao+-16))) = 398788
	if guarded && uint64(F) >= m.MaxMem || !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+44)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(F)+40)) = 676
	*(*int64)(unsafe.Add(a, uint64(F)+32)) = 398695
	mB = ao + -32
	v2 = m.G0
	mC = 16
	c3 = v2 - mC
	m.G0 = c3
	if guarded && uint64(c3) >= m.MaxMem || !guarded && uint64(c3)|(m.MemSize.Load()-uint64(c3+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c3)+8)) = mB
	m.StepsLeft = b - 1
	Fn1592(m, 398759, mB)
	a = m.M
	b = m.StepsLeft
	m.G0 = c3 + mC
	m.StepsLeft = b - 1
	Fn424(m, 398821, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jc:
	mA = 16
	if guarded && uint64(ao+-48) >= m.MaxMem || !guarded && uint64(ao+-48)|(m.MemSize.Load()-uint64(ao+-48+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ao+-48))) = 398788
	if guarded && uint64(F) >= m.MaxMem || !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(F)+8)) = 675
	*(*int64)(unsafe.Add(a, uint64(F))) = 398695
	v1 = m.G0
	c2 = v1 - mA
	m.G0 = c2
	if guarded && uint64(c2) >= m.MaxMem || !guarded && uint64(c2)|(m.MemSize.Load()-uint64(c2+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c2)+8)) = F
	m.StepsLeft = b - 1
	Fn1592(m, 398759, F)
	a = m.M
	b = m.StepsLeft
	m.G0 = c2 + mA
	m.StepsLeft = b - 1
	Fn424(m, 398821, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i6:
	vL = *(*int64)(unsafe.Add(a, uint64(K)))
	if vL&4194304 == 0 {
		goto jc
	}
	goto i7
jd:
	*(*int64)(unsafe.Add(a, uint64(mu))) = d
	mw = d + 56
	mx = *(*int64)(unsafe.Add(a, uint64(mw)))
	if mx == 0 {
		goto je
	}
	eN = 80
	gq = e + eN
	if !guarded && uint64(gq)|(m.MemSize.Load()-uint64(gq+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(gq))) = mx
	Y = 88
	gr = *(*int64)(unsafe.Add(a, uint64(mw)))
	if guarded && uint64(gr+Y) >= m.MaxMem || !guarded && uint64(gr+Y)|(m.MemSize.Load()-uint64(gr+Y+8)) >= 1<<48 {
		panic(oob{})
	}
	eO = *(*int64)(unsafe.Add(a, uint64(gr+Y)))
	if !guarded && uint64(e+Y)|(m.MemSize.Load()-uint64(e+Y+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e+Y))) = eO
	if guarded && uint64(eO+eN) >= m.MaxMem || !guarded && uint64(eO+eN)|(m.MemSize.Load()-uint64(eO+eN+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(eO+eN))) = e
	gs = *(*int64)(unsafe.Add(a, uint64(gq)))
	if guarded && uint64(gs+Y) >= m.MaxMem || !guarded && uint64(gs+Y)|(m.MemSize.Load()-uint64(gs+Y+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(gs+Y))) = e
jf:
	*(*int64)(unsafe.Add(a, uint64(d+56))) = e
	hY = *(*int64)(unsafe.Add(a, uint64(d)))
	cZ = hY + 808
	my = 1
	BF = *(*int32)(unsafe.Add(a, _consts[32]))
	p1 = 0
	p2 = m.G2
	m.G2 = p1
	vU = m.G1
	c0 = vU + 12
	if guarded && uint64(c0) >= m.MaxMem || !guarded && uint64(c0)|(m.MemSize.Load()-uint64(c0+4)) >= 1<<48 {
		panic(oob{})
	}
	gt = int64(*(*uint32)(unsafe.Add(a, uint64(c0))))
	if guarded && uint64(gt<<3+12018992) >= m.MaxMem || !guarded && uint64(gt<<3+12018992)|(m.MemSize.Load()-uint64(gt<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	gu = *(*int64)(unsafe.Add(a, uint64(gt<<3+12018992)))
	c1 = hY + 824
	if guarded && uint64(c1) >= m.MaxMem || !guarded && uint64(c1)|(m.MemSize.Load()-uint64(c1+8)) >= 1<<48 {
		panic(oob{})
	}
	gv = *(*int64)(unsafe.Add(a, uint64(c1)))
	if guarded && uint64(gu+gv) >= m.MaxMem || !guarded && uint64(gu+gv)|(m.MemSize.Load()-uint64(gu+gv+4)) >= 1<<48 {
		panic(oob{})
	}
	p3 = *(*int32)(unsafe.Add(a, uint64(gu+gv)))
	hZ = my + base.I64_extend_i32_s(p3)
	mz = hZ >> 63
	if base.I64_extend_i32_s(BF) <= hZ^mz-mz {
		goto jg
	}
	p4 = m.G2
	m.G2 = p1
	gx = int64(*(*uint32)(unsafe.Add(a, uint64(c0))))
	if guarded && uint64(gx<<3+12018992) >= m.MaxMem || !guarded && uint64(gx<<3+12018992)|(m.MemSize.Load()-uint64(gx<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	vZ = *(*int64)(unsafe.Add(a, uint64(gx<<3+12018992)))
	v0 = *(*int64)(unsafe.Add(a, uint64(c1)))
	eR = vZ + v0
	if guarded && uint64(eR) >= m.MaxMem || !guarded && uint64(eR)|(m.MemSize.Load()-uint64(eR+4)) >= 1<<48 {
		panic(oob{})
	}
	BJ = *(*int32)(unsafe.Add(a, uint64(eR)))
	*(*int32)(unsafe.Add(a, uint64(eR))) = BJ + base.I32_wrap_i64(my)
	if p4 != 1 {
		goto aB
	}
	gy = m.G3
	if guarded && uint64(gy) >= m.MaxMem || !guarded && uint64(gy)|(m.MemSize.Load()-uint64(gy+4)) >= 1<<48 {
		panic(oob{})
	}
	BK = *(*int32)(unsafe.Add(a, uint64(gy)))
	if BK == 0 {
		goto aB
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
aC:
	if p2 != 1 {
		goto aD
	}
	gz = m.G3
	if guarded && uint64(gz) >= m.MaxMem || !guarded && uint64(gz)|(m.MemSize.Load()-uint64(gz+4)) >= 1<<48 {
		panic(oob{})
	}
	BL = *(*int32)(unsafe.Add(a, uint64(gz)))
	if BL == 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
jh:
	m.G0 = F - -64
	goto jb
ji:
	vR = *(*int64)(unsafe.Add(a, uint64(K)))
	if vR&131072 != 0 {
		goto jj
	}
jk:
	vT = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(K))), base.Ui64(int64(-8388609))))
	goto jd
ja:
	mv = 8388608
	vO = 0
	vP = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(K))), base.Ui64(mv)))
	if vP&mv == vO {
		goto ji
	}
	goto aA
jj:
	if !guarded && uint64(K+56)|(m.MemSize.Load()-uint64(K+56+8)) >= 1<<48 {
		panic(oob{})
	}
	vS = *(*int64)(unsafe.Add(a, uint64(K+56)))
	eM = vS + 12
	if guarded && uint64(eM) >= m.MaxMem || !guarded && uint64(eM)|(m.MemSize.Load()-uint64(eM+4)) >= 1<<48 {
		panic(oob{})
	}
	BE = *(*int32)(unsafe.Add(a, uint64(eM)))
	*(*int32)(unsafe.Add(a, uint64(eM))) = BE + 1
	goto jk
je:
	if !guarded && uint64(e+80)|(m.MemSize.Load()-uint64(e+80+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e+80))) = e
	if !guarded && uint64(e+88)|(m.MemSize.Load()-uint64(e+88+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e+88))) = e
	goto jf
jg:
	m.StepsLeft = b - 1
	Fn1532(m, cZ)
	a = m.M
	b = m.StepsLeft
	eP = hY + 816
	if guarded && uint64(eP) >= m.MaxMem || !guarded && uint64(eP)|(m.MemSize.Load()-uint64(eP+8)) >= 1<<48 {
		panic(oob{})
	}
	vV = *(*int64)(unsafe.Add(a, uint64(eP)))
	*(*int64)(unsafe.Add(a, uint64(eP))) = vV + hZ
	gw = int64(*(*uint32)(unsafe.Add(a, uint64(c0))))
	if guarded && uint64(gw<<3+12018992) >= m.MaxMem || !guarded && uint64(gw<<3+12018992)|(m.MemSize.Load()-uint64(gw<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	vW = *(*int64)(unsafe.Add(a, uint64(gw<<3+12018992)))
	vX = *(*int64)(unsafe.Add(a, uint64(c1)))
	eQ = vW + vX
	if guarded && uint64(eQ) >= m.MaxMem || !guarded && uint64(eQ)|(m.MemSize.Load()-uint64(eQ+4)) >= 1<<48 {
		panic(oob{})
	}
	BG = *(*int32)(unsafe.Add(a, uint64(eQ)))
	*(*int32)(unsafe.Add(a, uint64(eQ))) = BG - p3
	vY = 0
	if guarded && uint64(cZ) >= m.MaxMem || !guarded && uint64(cZ)|(m.MemSize.Load()-uint64(cZ+2)) >= 1<<48 {
		panic(oob{})
	}
	BH = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(cZ)), 65535, base.Ui32(int32(1))))
	BI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[8]))))
	if BI != 0 {
		goto jl
	}
jm:
	goto aC
jl:
	m.StepsLeft = b - 1
	Fn227(m, cZ)
	a = m.M
	b = m.StepsLeft
	goto jm
aB:
	m.G2 = p4
	goto aC
aD:
	m.G2 = p2
	goto jh
iw:
	if guarded && uint64(f+16) >= m.MaxMem || !guarded && uint64(f+16)|(m.MemSize.Load()-uint64(f+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f+16))) = 397403
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(f)+8)) = 2139
	*(*int64)(unsafe.Add(a, uint64(f))) = 396334
	m.StepsLeft = b - 1
	Fn1568(m, 396305, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn424(m, 396392, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
iB:
	if guarded && uint64(f+80) >= m.MaxMem || !guarded && uint64(f+80)|(m.MemSize.Load()-uint64(f+80+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f+80))) = 397052
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+76)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(f)+72)) = 2668
	*(*int64)(unsafe.Add(a, uint64(f)+64)) = 396334
	m.StepsLeft = b - 1
	Fn1568(m, 396305, f - -64)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn424(m, 396392, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
iy:
	if guarded && uint64(f+48) >= m.MaxMem || !guarded && uint64(f+48)|(m.MemSize.Load()-uint64(f+48+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f+48))) = 397052
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+44)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(f)+40)) = 2652
	*(*int64)(unsafe.Add(a, uint64(f)+32)) = 396334
	m.StepsLeft = b - 1
	Fn1568(m, 396305, f+32)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn424(m, 396392, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
iv:
	if guarded && uint64(eS) >= m.MaxMem || !guarded && uint64(eS)|(m.MemSize.Load()-uint64(eS+8)) >= 1<<48 {
		panic(oob{})
	}
	gA = *(*int64)(unsafe.Add(a, uint64(eS)))
	if guarded && uint64(gA+1004) >= m.MaxMem || !guarded && uint64(gA+1004)|(m.MemSize.Load()-uint64(gA+1004+4)) >= 1<<48 {
		panic(oob{})
	}
	iR = *(*int32)(unsafe.Add(a, uint64(gA+1004)))
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+128)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(f)+124)) = iR
	if iR&65535 == int32(uint32(iR)>>16) {
		goto jn
	}
	v7 = *(*int64)(unsafe.Add(a, uint64(e+48)))
	if v7 != 0 {
		goto ix
	}
	m.StepsLeft = b - 1
	Fn6484(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(e+40))) = 0
	hj = 1
	goto x
jn:
	*(*int64)(unsafe.Add(a, uint64(f+112))) = 397052
	*(*int32)(unsafe.Add(a, uint64(f)+104)) = 2632
	*(*int64)(unsafe.Add(a, uint64(f)+96)) = 396334
	m.StepsLeft = b - 1
	Fn1568(m, 396305, f+96)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn424(m, 396392, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
iz:
	BN = *(*int32)(unsafe.Add(a, uint64(e+20)))
	if BN != 0 {
		goto jo
	}
	p6 = 4
jp:
	p7 = p6
	goto iA
jo:
	p6 = 1
	goto jp
iC:
	m.StepsLeft = b - 1
	Fn227(m, hU)
	a = m.M
	b = m.StepsLeft
	goto iD
iE:
	m.StepsLeft = b - 1
	Fn6540(m, e)
	a = m.M
	b = m.StepsLeft
	goto iF
c:
	mK = v + 88
	B0 = *(*int32)(unsafe.Add(a, uint64(mK)))
	if B0 != 0 {
		goto jq
	}
	m.StepsLeft = b - 1
	Fn427(m, 290358, 1071, 290470, 0)
	a = m.M
	b = m.StepsLeft
jr:
	goto ax
iG:
	BU = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(mH))), base.Ui32(int32(1))))
	goto iH
iI:
	if guarded && uint64(aG) >= m.MaxMem || !guarded && uint64(aG)|(m.MemSize.Load()-uint64(aG+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aG)+8)) = 0
	*(*int64)(unsafe.Add(a, uint64(aG))) = r
	mI = int64(uint64(r*7046029254386353131)>>56) * 24
	h0 = mI + 1165952
	m.StepsLeft = b - 1
	wn = Fn1533(m, h0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1406(m, h0, aG)
	a = m.M
	b = m.StepsLeft
	eT = mI + 1165960
	if guarded && uint64(eT) >= m.MaxMem || !guarded && uint64(eT)|(m.MemSize.Load()-uint64(eT+8)) >= 1<<48 {
		panic(oob{})
	}
	wo = *(*int64)(unsafe.Add(a, uint64(eT)))
	if wo != eT {
		goto js
	}
jt:
	wp = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(r))), base.Ui64(int64(-129))))
ju:
	m.StepsLeft = b - 1
	Fn1536(m, h0, wn)
	a = m.M
	b = m.StepsLeft
	goto iJ
js:
	BW = *(*int32)(unsafe.Add(a, uint64(aG)+12))
	if BW != 0 {
		goto ju
	}
	goto jt
iK:
	wr = *(*int64)(unsafe.Add(a, uint64(Z)))
	m.StepsLeft = b - 1
	Fn1536(m, mJ+80, wr)
	a = m.M
	b = m.StepsLeft
	goto iL
iM:
	m.StepsLeft = b - 1
	Fn3780(m, r)
	a = m.M
	b = m.StepsLeft
	goto iN
iO:
	if guarded && uint64(r - -64) >= m.MaxMem || !guarded && uint64(r - -64)|(m.MemSize.Load()-uint64(r - -64 + 1)) >= 1<<48 {
		panic(oob{})
	}
	BZ = int32(*(*uint8)(unsafe.Add(a, uint64(r - -64))))
	p9 = BZ
	goto iP
jq:
	B1 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(mK))), base.Ui32(int32(1))))
	goto jr
iQ:
	m.StepsLeft = b - 1
	Fn227(m, h)
	a = m.M
	b = m.StepsLeft
	goto iR
iS:
	gH = int64(*(*uint32)(unsafe.Add(a, uint64(mM))))
	if guarded && uint64(gH<<3+12018992) >= m.MaxMem || !guarded && uint64(gH<<3+12018992)|(m.MemSize.Load()-uint64(gH<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	gI = *(*int64)(unsafe.Add(a, uint64(gH<<3+12018992)))
	if guarded && uint64(gI+90624) >= m.MaxMem || !guarded && uint64(gI+90624)|(m.MemSize.Load()-uint64(gI+90624+8)) >= 1<<48 {
		panic(oob{})
	}
	mN = *(*int64)(unsafe.Add(a, uint64(gI+90624)))
	if mN < 0 {
		goto az
	}
	if mL < mN {
		goto az
	}
	goto iT
iU:
	gK = int64(*(*uint32)(unsafe.Add(a, uint64(ab+12))))
	if guarded && uint64(gK<<3+12018992) >= m.MaxMem || !guarded && uint64(gK<<3+12018992)|(m.MemSize.Load()-uint64(gK<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	gL = *(*int64)(unsafe.Add(a, uint64(gK<<3+12018992)))
	if guarded && uint64(gL+90624) >= m.MaxMem || !guarded && uint64(gL+90624)|(m.MemSize.Load()-uint64(gL+90624+8)) >= 1<<48 {
		panic(oob{})
	}
	mO = *(*int64)(unsafe.Add(a, uint64(gL+90624)))
	if mO < 0 {
		goto b
	}
	if wx < mO {
		goto b
	}
	goto iV
y:
	mP = m.G1
	eV = mP + 12
	if guarded && uint64(eV) >= m.MaxMem || !guarded && uint64(eV)|(m.MemSize.Load()-uint64(eV+4)) >= 1<<48 {
		panic(oob{})
	}
	gM = int64(*(*uint32)(unsafe.Add(a, uint64(eV))))
	if guarded && uint64(gM<<3+12018992) >= m.MaxMem || !guarded && uint64(gM<<3+12018992)|(m.MemSize.Load()-uint64(gM<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	gN = *(*int64)(unsafe.Add(a, uint64(gM<<3+12018992)))
	if guarded && uint64(gN+122621) >= m.MaxMem || !guarded && uint64(gN+122621)|(m.MemSize.Load()-uint64(gN+122621+1)) >= 1<<48 {
		panic(oob{})
	}
	Cd = int32(*(*uint8)(unsafe.Add(a, uint64(gN+122621))))
	if Cd == 1 {
		goto jv
	}
aE:
	gV = m.G3
	if guarded && uint64(gV) >= m.MaxMem || !guarded && uint64(gV)|(m.MemSize.Load()-uint64(gV+4)) >= 1<<48 {
		panic(oob{})
	}
	qc = *(*int32)(unsafe.Add(a, uint64(gV)))
	if qc == 0 {
		goto A
	}
	Ci = m.G2
	if Ci == 1 {
		goto jw
	}
	if qc&67108864 == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn222(m, 67108864)
	a = m.M
	b = m.StepsLeft
A:
	goto iX
jv:
	gO = int64(*(*uint32)(unsafe.Add(a, uint64(eV))))
	if guarded && uint64(gO<<3+12018992) >= m.MaxMem || !guarded && uint64(gO<<3+12018992)|(m.MemSize.Load()-uint64(gO<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	gP = *(*int64)(unsafe.Add(a, uint64(gO<<3+12018992)))
	if guarded && uint64(gP+122621) >= m.MaxMem || !guarded && uint64(gP+122621)|(m.MemSize.Load()-uint64(gP+122621+1)) >= 1<<48 {
		panic(oob{})
	}
	Ce = int32(*(*uint8)(unsafe.Add(a, uint64(gP+122621))))
	if Ce == 0 {
		goto aE
	}
	mQ = mP + 12
	gQ = int64(*(*uint32)(unsafe.Add(a, uint64(mQ))))
	be = 3
	bf = 12018992
	if guarded && uint64(gQ<<(uint(be)%64)+bf) >= m.MaxMem || !guarded && uint64(gQ<<(uint(be)%64)+bf)|(m.MemSize.Load()-uint64(gQ<<(uint(be)%64)+bf+8)) >= 1<<48 {
		panic(oob{})
	}
	gR = *(*int64)(unsafe.Add(a, uint64(gQ<<(uint(be)%64)+bf)))
	Cf = 0
	if guarded && uint64(gR+122621) >= m.MaxMem || !guarded && uint64(gR+122621)|(m.MemSize.Load()-uint64(gR+122621+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(gR+122621))) = uint8(Cf)
	gS = int64(*(*uint32)(unsafe.Add(a, uint64(mQ))))
	if guarded && uint64(gS<<(uint(be)%64)+bf) >= m.MaxMem || !guarded && uint64(gS<<(uint(be)%64)+bf)|(m.MemSize.Load()-uint64(gS<<(uint(be)%64)+bf+8)) >= 1<<48 {
		panic(oob{})
	}
	gT = *(*int64)(unsafe.Add(a, uint64(gS<<(uint(be)%64)+bf)))
	if guarded && uint64(gT+122620) >= m.MaxMem || !guarded && uint64(gT+122620)|(m.MemSize.Load()-uint64(gT+122620+1)) >= 1<<48 {
		panic(oob{})
	}
	Cg = int32(*(*uint8)(unsafe.Add(a, uint64(gT+122620))))
	if Cg != 1 {
		goto aF
	}
	qb = m.G2
	m.G2 = 0
	m.StepsLeft = b - 1
	Fn1755(m)
	a = m.M
	b = m.StepsLeft
	if qb != 1 {
		goto aG
	}
	gU = m.G3
	if guarded && uint64(gU) >= m.MaxMem || !guarded && uint64(gU)|(m.MemSize.Load()-uint64(gU+4)) >= 1<<48 {
		panic(oob{})
	}
	Ch = *(*int32)(unsafe.Add(a, uint64(gU)))
	if Ch == 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
aF:
	m.StepsLeft = b - 1
	Fn1753(m)
	a = m.M
	b = m.StepsLeft
	goto aE
aG:
	m.G2 = qb
	goto aF
jw:
	m.G2 = 0
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
	goto A
gN:
	m.StepsLeft = b - 1
	Fn227(m, h)
	a = m.M
	b = m.StepsLeft
	goto gO
gP:
	m.StepsLeft = b - 1
	Fn1562(m, n)
	a = m.M
	b = m.StepsLeft
	goto gQ
gR:
	wC = 0
	Cm = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(h)), 65535, base.Ui32(int32(1))))
	Cn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[8]))))
	if Cn != 0 {
		goto jx
	}
jy:
	Co = 0
	*(*uint8)(unsafe.Add(a, uint64(n))) = uint8(Co)
	goto gK
jx:
	m.StepsLeft = b - 1
	Fn227(m, h)
	a = m.M
	b = m.StepsLeft
	goto jy
gS:
	*(*int64)(unsafe.Add(a, uint64(mS))) = d
	*(*int64)(unsafe.Add(a, uint64(d+160))) = d
	*(*int64)(unsafe.Add(a, uint64(d+152))) = d
	goto gT
gU:
	m.StepsLeft = b - 1
	Fn227(m, h)
	a = m.M
	b = m.StepsLeft
	goto gV
gW:
	m0 = mY
	goto gX
gY:
	m.StepsLeft = b - 1
	m.T0[m1].(func(*base.Module, int64, int64))(m, l0, d)
	a = m.M
	b = m.StepsLeft
	goto gZ
g0:
	Cv = *(*int32)(unsafe.Add(a, uint64(d+8)))
	m.StepsLeft = b - 1
	m.T0[m3].(func(*base.Module, int64, int32, int32))(m, l0, 1, Cv)
	a = m.M
	b = m.StepsLeft
	goto g1
g2:
	m.StepsLeft = b - 1
	Fn1562(m, n)
	a = m.M
	b = m.StepsLeft
	goto g3
g4:
	m.StepsLeft = b - 1
	Fn6502(m, l0, d)
	a = m.M
	b = m.StepsLeft
	if 17 <= uint64(d) {
		goto jz
	}
jA:
	goto g5
jz:
	if !guarded && m.MemSize.Load() < uint64(_consts[34]) {
		panic(oob{})
	}
	wL = *(*int64)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = b - 1
	Fn3513(m, wL, d)
	a = m.M
	b = m.StepsLeft
	goto jA
g6:
	m4 = m2 + 4611686018427387902
	goto g7
g8:
	m.StepsLeft = b - 1
	Fn227(m, h)
	a = m.M
	b = m.StepsLeft
	goto g9
ha:
	m.StepsLeft = b - 1
	Fn227(m, h4)
	a = m.M
	b = m.StepsLeft
	goto hb
}
func Fn8861(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64 {
	c := m.StepsLeft
	a := m.M
	var iE, b, aP, iF, iG, gV, b0, iH, iI, b1, iJ, ct, iK, fP, dR, dS int64
	var dT, dU, dV, gW, iL, iM, iN, gX, iO, iP, cu, nv, iQ, nw, dW, iR int64
	var nx, dX, iS, dY, ny, iT, fQ, a7, aa, iU, iV, iW, nz, nA, nB, nC int64
	var nD, nE, nF, nG, nH, nI, nJ, k, iX, iY, iZ, gY, fR, dZ, fS, gZ int64
	var fT, g0, d0, g1, d1, d2, fU, i0, i1, g2, i2, g3, i3, g4, i4, g5 int64
	var g6, cv, cw, cx, g7, cy, g8, i5, g9, i6, i7, i8, l, n, cz, nK int64
	var nL, cA, nM, nN, cB, nO, nP, i9, cC, nQ, nR, d3, ja, cD, nS, nT int64
	var d4, jb, cE, nU, nV, d5, jc, cF, nW, nX, d6, jd, cG, nY, nZ, d7 int64
	var je, cH, n0, n1, d8, jf, cI, n2, n3, d9, jg, cJ, n4, n5, ea, jh int64
	var cK, n6, n7, eb, ji, cL, n8, n9, ec, jj, cM, oa, ob, ed, jk, cN int64
	var oc, od, ee, cO, oe, of, jl, cP, og, oh, ef, jm, fV, cQ, oi, jn int64
	var cR, oj, ok, eg, jo, cS, ol, jp, cT, om, on, eh, jq, cU, oo, jr int64
	var cV, op, oq, ei, fW, fX, js, jt, ju, jv, cW, or, jw, jx, jy, jz int64
	var ha, jA, hb, hc, K, ej, cX, aQ, ek, L, os, R, jB, hd, ot, jC int64
	var jD, he, ae, jE, a8, b2, aR, el, em, a9, r, ou, en, eo, ba, ov int64
	var ep, bb, ow, eq, bc, ox, er, bd, oy, jF, es, fY, fZ, cY, oz, et int64
	var eu, hf, hg, hh, aS, jG, b3, ev, f0, be, oA, jH, cZ, c0, c1, af int64
	var oB, hi, aT, c2, jI, oC, jJ, jK, hj, hk, f1, f2, ag, ah, ab, b4 int64
	var jL, jM, jN, jO, j, f, ew, oD, b5, oE, jP, oF, jQ, oG, jR, oH int64
	var jS, oI, jT, oJ, jU, hl, hm, g, ex, oK, b6, oL, jV, oM, jW, oN int64
	var jX, oO, jY, oP, jZ, oQ, j0, hn, ho, i, ey, oR, b7, oS, j1, oT int64
	var j2, oU, j3, oV, j4, oW, j5, oX, j6, hp, hq, N, ac, ez, j7, eA int64
	var eB, oY, b8, j8, oZ, j9, ka, o0, kb, kc, o1, kd, ke, o2, kf, kg int64
	var o3, kh, ki, o4, c3, d, hr, eC, hs, eD, eE, q, o5, o6, o7, c4 int64
	var c5, c6, c7, f3, c8, c9, da, db, f4, f5, f6, e, ai, h, o8, aj int64
	var o9, ak, pa, al, pb, eF, am, pc, eG, an, pd, eH, ao, pe, eI, ap int64
	var pf, eJ, aq, pg, eK, ar, ph, eL, as, pi, eM, at, pj, eN, au, pk int64
	var eO, av, pl, eP, aw, pm, eQ, ax, eR, pn, f7, f8, po, eS, pp, f9 int64
	var ga, eT, pq, gb, gc, gd, dc, kj, kk, kl, ht, hu, hv, S, T, bf int64
	var ad, ay, bg, bh, U, az, aA, km, ge, aU, kn, b9, dd, ca, bi, bj int64
	var V, pr, eU, bk, ps, eV, bl, pt, eW, bm, pu, ko, eX, pv, eY, pw int64
	var kp, eZ, aV, kq, cb, de, bn, aB, bo, s, px, e0, bp, py, e1, bq int64
	var pz, e2, br, pA, e3, bs, pB, kr, t, O, H, hw, ks, kt, aW, cc int64
	var ku, df, gf, kv, bt, pC, kw, dg, e4, gg, dh, gh, aC, pD, hx, kx int64
	var di, ky, kz, aX, kA, gi, aY, kB, cd, dj, ce, bu, bv, W, pE, e5 int64
	var bw, pF, e6, bx, pG, e7, by, pH, kC, e8, pI, e9, pJ, kD, fa, aZ int64
	var kE, cf, dk, bz, aD, bA, u, pK, fb, bB, pL, fc, bC, pM, fd, bD int64
	var pN, fe, bE, pO, kF, v, P, I, hy, kG, kH, a0, cg, kI, dl, gj int64
	var kJ, bF, pP, kK, dm, ff, gk, dn, gl, aE, pQ, hz, kL, do, kM, kN int64
	var a1, kO, gm, kP, a2, ch, dp, ci, bG, bH, X, pR, fg, bI, pS, fh int64
	var bJ, pT, fi, bK, pU, kQ, fj, pV, fk, pW, kR, fl, kS, a3, cj, dq int64
	var bL, aF, bM, w, pX, fm, bN, pY, fn, bO, pZ, fo, bP, p0, fp, bQ int64
	var p1, kT, J, Q, x, hA, kU, kV, kW, ck, a4, dr, gn, kX, bR, p2 int64
	var kY, fq, ds, gp, dt, gq, aG, p3, hB, kZ, k0, k1, du, a5, gr, aH int64
	var cl, p4, k2, gs, k3, fr, k4, aI, bS, Y, p5, fs, p6, bT, p7, ft int64
	var p8, bU, p9, fu, qa, aJ, qb, k5, k6, dv, qc, fv, qd, hC, fw, qe int64
	var fx, aK, cm, qf, k7, gt, k8, fy, k9, Z, bV, y, qg, fz, qh, bW int64
	var qi, fA, qj, bX, qk, fB, ql, bY, qm, fC, qn, aL, qo, la, lb, z int64
	var hD, lc, aM, cn, qp, ld, gu, le, fD, lf, gv, aN, qq, lg, lh, dw int64
	var dx, qr, gw, aO, qs, hE, co, qt, a6, bZ, li, qu, qv, lj, lk, ll int64
	var lm, ln, lo, lp, o int64
	var qw, lq, lr, ls, lt, lu, lv, qx, qy, qz, qA, qB, qC, qD, qE, qF int32
	var qG, qH, qI, qJ, qK, qL, qM, qN, qO, qP, qQ, fE, dy, hF, qR, hG int32
	var lw, lx, fF, qS, qT, ly, qU, qV, lz, qW, qX, lA, qY, qZ, lB, q0 int32
	var q1, hH, gx, lC, hI, lD, dz, dA, hJ, q2, hK, lE, lF, gy, q3, q4 int32
	var hL, fG, hM, q5, q6, lG, dB, q7, fH, fI, fJ, q8, lH, lI, hN, lJ int32
	var lK, hO, lL, lM, hP, lN, lO, p, q9, hQ, hR, hS, hT, ra, rb, rc int32
	var rd, re, rf, rg, rh, lP, ri, rj, lQ, rk, rl, lR, rm, rn, lS, ro int32
	var rp, lT, rq, rr, lU, rs, rt, lV, ru, rv, lW, rw, rx, lX, ry, rz int32
	var lY, rA, rB, lZ, rC, rD, l6, rE, rF, gz, hU, l7, gA, hV, l8, gB int32
	var hW, l9, gC, ma, mb, mc, A, B, C, gD, dC, hX, rG, hY, md, me int32
	var gE, rH, rI, mf, rJ, rK, mg, rL, rM, mh, rN, rO, hZ, mi, h0, dD int32
	var h1, rP, h2, mj, mk, gF, rQ, rR, ml, rS, rT, mm, rU, rV, mn, rW int32
	var rX, mo, rY, rZ, h3, D, dE, h4, r0, h5, mp, mq, gG, mr, r1, r2 int32
	var h6, fK, h7, r3, r4, ms, mt, cp, r5, r6, r7, mu, r8, mv, mw, gH int32
	var dF, h8, r9, h9, mx, my, gI, sa, sb, mz, sc, sd, mA, se, sf, mB int32
	var sg, sh, ia, mC, ib, dG, ic, si, id, mD, mE, gJ, sj, sk, mF, sl int32
	var sm, mG, sn, so, mH, sp, sq, mI, sr, ss, ie, E, dH, ig, st, ih int32
	var mJ, mK, gK, mL, su, sv, ii, fL, ij, sw, sx, mM, mN, cq, sy, sz int32
	var sA, mO, sB, mP, mQ, gL, dI, ik, sC, il, mR, mS, gM, sD, sE, mT int32
	var sF, sG, mU, sH, sI, mV, sJ, sK, im, mW, in, dJ, io, sL, ip, mX int32
	var mY, gN, sM, sN, mZ, sO, sP, m0, sQ, sR, m1, sS, sT, m2, sU, sV int32
	var iq, F, dK, ir, sW, is, m3, m4, gO, m5, sX, sY, it, fM, iu, sZ int32
	var s0, m6, m7, cr, s1, s2, s3, m8, s4, m9, na, gP, dL, dM, iv, s5 int32
	var iw, nb, dN, s6, s7, nc, s8, s9, ta, nd, tb, tc, td, ne, te, tf int32
	var tg, gQ, nf, cs, ng, nh, ix, ni, dO, iy, th, iz, nj, dP, ti, tj int32
	var nk, tk, tl, tm, nl, tn, to, tp, nm, tq, tr, ts, nn, tt, tu, tv int32
	var gR, no, G, dQ, iA, tw, iB, np, fN, tx, ty, tz, gS, nq, fO, nr int32
	var tA, tB, tC, iC, gT, tD, tE, tF, tG, iD, ns, tH, nt, nu, gU int32
	iE = m.G0
	b = iE - 160
	m.G0 = b
	if l5&32 == 0 {
		goto Z
	}
aa:
	hk = -20
	if uint64(l1) < 6 {
		o = hk
		goto a
	}
	if uint64(l3) < 10 {
		o = hk
		goto a
	}
	f1 = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+40)) = f1
	*(*int64)(unsafe.Add(a, uint64(b)+32)) = f1
	*(*int64)(unsafe.Add(a, uint64(b)+24)) = f1
	*(*int64)(unsafe.Add(a, uint64(b)+16)) = f1
	f2 = int64(uint64(l1+3) >> 2)
	ag = l0 + f2
	ah = ag + f2
	ab = ah + f2
	b4 = l0 + l1
	if uint64(ab) <= uint64(b4) {
		goto ab
	}
	o = hk
a:
	m.G0 = b + 160
	m.StepsLeft = c
	return o
ab:
	if guarded && uint64(l2+4) >= m.MaxMem || !guarded && uint64(l2+4)|(m.MemSize.Load()-uint64(l2+4+2)) >= 1<<48 {
		panic(oob{})
	}
	fH = int32(*(*uint16)(unsafe.Add(a, uint64(l2+4))))
	jL = base.I64_extend_i32_u(fH)
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+2)) >= 1<<48 {
		panic(oob{})
	}
	fI = int32(*(*uint16)(unsafe.Add(a, uint64(l2))))
	jM = base.I64_extend_i32_u(fI)
	fJ = int32(*(*uint16)(unsafe.Add(a, uint64(l2+2))))
	jN = base.I64_extend_i32_u(fJ)
	jO = jL + (jM + jN) + 6
	if uint64(l3) < uint64(jO) {
		goto ac
	}
	if fI == 0 {
		goto ad
	}
	j = l2 + 6
	f = j + jM
	if guarded && uint64(l4) >= m.MaxMem || !guarded && uint64(l4)|(m.MemSize.Load()-uint64(l4+4)) >= 1<<48 {
		panic(oob{})
	}
	q8 = *(*int32)(unsafe.Add(a, uint64(l4)))
	if 8 <= uint32(fI) {
		goto ae
	}
	if !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+1)) >= 1<<48 {
		panic(oob{})
	}
	b5 = int64(*(*uint8)(unsafe.Add(a, uint64(j))))
	switch fI - 2 {
	case 0:
		jT = b5
		goto v
	case 1:
		jS = b5
		goto w
	case 2:
		jR = b5
		goto x
	case 3:
		jQ = b5
		goto y
	case 4:
		jP = b5
		goto z
	case 5:
		goto af
	default:
		jU = b5
	}
ag:
	if guarded && uint64(f-1) >= m.MaxMem || !guarded && uint64(f-1)|(m.MemSize.Load()-uint64(f-1+1)) >= 1<<48 {
		panic(oob{})
	}
	lI = int32(*(*uint8)(unsafe.Add(a, uint64(f-1))))
	if lI == 0 {
		goto ah
	}
	hl = jU
	hm = j
	hN = base.I32_clz(lI) - fI<<3&65528 + 41
ai:
	if fJ == 0 {
		goto aj
	}
	g = jN + f
	if 8 <= uint32(fJ) {
		goto ak
	}
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+1)) >= 1<<48 {
		panic(oob{})
	}
	b6 = int64(*(*uint8)(unsafe.Add(a, uint64(f))))
	switch fJ - 2 {
	case 0:
		jZ = b6
		goto A
	case 1:
		jY = b6
		goto B
	case 2:
		jX = b6
		goto C
	case 3:
		jW = b6
		goto D
	case 4:
		jV = b6
		goto E
	case 5:
		goto al
	default:
		j0 = b6
	}
am:
	if guarded && uint64(g-1) >= m.MaxMem || !guarded && uint64(g-1)|(m.MemSize.Load()-uint64(g-1+1)) >= 1<<48 {
		panic(oob{})
	}
	lK = int32(*(*uint8)(unsafe.Add(a, uint64(g-1))))
	if lK == 0 {
		goto an
	}
	hn = j0
	ho = f
	hO = base.I32_clz(lK) - fJ<<3&65528 + 41
ao:
	if fH == 0 {
		o = -72
		goto a
	}
	i = jL + g
	if 8 <= uint32(fH) {
		goto ap
	}
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+1)) >= 1<<48 {
		panic(oob{})
	}
	b7 = int64(*(*uint8)(unsafe.Add(a, uint64(g))))
	switch fH - 2 {
	case 0:
		j5 = b7
		goto F
	case 1:
		j4 = b7
		goto G
	case 2:
		j3 = b7
		goto H
	case 3:
		j2 = b7
		goto I
	case 4:
		j1 = b7
		goto J
	case 5:
		goto aq
	default:
		j6 = b7
	}
ar:
	if guarded && uint64(i-1) >= m.MaxMem || !guarded && uint64(i-1)|(m.MemSize.Load()-uint64(i-1+1)) >= 1<<48 {
		panic(oob{})
	}
	lM = int32(*(*uint8)(unsafe.Add(a, uint64(i-1))))
	if lM == 0 {
		goto as
	}
	hp = j6
	hq = g
	hP = base.I32_clz(lM) - fH<<3&65528 + 41
at:
	N = b + 8
	ac = l3 - jO
	if ac == 0 {
		goto au
	}
	j7 = 8
	*(*int64)(unsafe.Add(a, uint64(b+40))) = i + j7
	*(*int64)(unsafe.Add(a, uint64(b+32))) = i
	if uint64(j7) <= uint64(ac) {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint64(b+24))) = i
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+1)) >= 1<<48 {
		panic(oob{})
	}
	b8 = int64(*(*uint8)(unsafe.Add(a, uint64(i))))
	*(*int64)(unsafe.Add(a, uint64(N))) = b8
	j8 = ac - 2
	if uint64(j8) <= 5 {
		goto aw
	}
ax:
	if guarded && uint64(i+ac-1) >= m.MaxMem || !guarded && uint64(i+ac-1)|(m.MemSize.Load()-uint64(i+ac-1+1)) >= 1<<48 {
		panic(oob{})
	}
	lO = int32(*(*uint8)(unsafe.Add(a, uint64(i+ac-1))))
	if lO == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint64(b+16))) = base.I32_clz(lO) - base.I32_wrap_i64(ac)<<3 + 41
	c3 = ac
g:
	if 18446744073709551496 < uint64(c3) {
		o = c3
		goto a
	}
	d = l4 + 4
	hr = b4 - 7
	p = int32(uint32(q8) >> 16)
	eC = l2 + 14
	hs = 8
	eD = f + hs
	eE = g + hs
	if uint64(f2*-3+l1) < uint64(hs) {
		goto K
	}
	if uint64(hr) <= uint64(ab) {
		goto K
	}
	q = base.I64_extend_i32_u((0 - p) & 63)
	o5 = *(*int64)(unsafe.Add(a, uint64(b)+24))
	q9 = *(*int32)(unsafe.Add(a, uint64(b)+16))
	o6 = *(*int64)(unsafe.Add(a, uint64(b)+40))
	o7 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	c4 = l0
	hQ = hN
	hR = q9
	hS = hO
	hT = hP
	c5 = ag
	c6 = hl
	c7 = ab
	f3 = hm
	c8 = hp
	c9 = hn
	da = ah
	db = o7
	f4 = o5
	f5 = ho
	f6 = hq
az:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	e = 2
	ai = d + int64(uint64(c6<<(uint(base.I64_extend_i32_u(hQ))%64))>>(uint(q)%64))<<(uint(e)%64)
	if guarded && uint64(ai) >= m.MaxMem || !guarded && uint64(ai)|(m.MemSize.Load()-uint64(ai+2)) >= 1<<48 {
		panic(oob{})
	}
	ra = int32(*(*uint16)(unsafe.Add(a, uint64(ai))))
	if guarded && uint64(c4) >= m.MaxMem || !guarded && uint64(c4)|(m.MemSize.Load()-uint64(c4+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(c4))) = uint16(ra)
	if !guarded && uint64(ai+e)|(m.MemSize.Load()-uint64(ai+e+1)) >= 1<<48 {
		panic(oob{})
	}
	rb = int32(*(*uint8)(unsafe.Add(a, uint64(ai+e))))
	h = 3
	if !guarded && uint64(ai+h)|(m.MemSize.Load()-uint64(ai+h+1)) >= 1<<48 {
		panic(oob{})
	}
	o8 = int64(*(*uint8)(unsafe.Add(a, uint64(ai+h))))
	aj = d + int64(uint64(c9<<(uint(base.I64_extend_i32_u(hS))%64))>>(uint(q)%64))<<(uint(e)%64)
	if guarded && uint64(aj) >= m.MaxMem || !guarded && uint64(aj)|(m.MemSize.Load()-uint64(aj+2)) >= 1<<48 {
		panic(oob{})
	}
	rc = int32(*(*uint16)(unsafe.Add(a, uint64(aj))))
	if guarded && uint64(c5) >= m.MaxMem || !guarded && uint64(c5)|(m.MemSize.Load()-uint64(c5+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(c5))) = uint16(rc)
	if !guarded && uint64(aj+e)|(m.MemSize.Load()-uint64(aj+e+1)) >= 1<<48 {
		panic(oob{})
	}
	rd = int32(*(*uint8)(unsafe.Add(a, uint64(aj+e))))
	if !guarded && uint64(aj+h)|(m.MemSize.Load()-uint64(aj+h+1)) >= 1<<48 {
		panic(oob{})
	}
	o9 = int64(*(*uint8)(unsafe.Add(a, uint64(aj+h))))
	ak = d + int64(uint64(c8<<(uint(base.I64_extend_i32_u(hT))%64))>>(uint(q)%64))<<(uint(e)%64)
	if guarded && uint64(ak) >= m.MaxMem || !guarded && uint64(ak)|(m.MemSize.Load()-uint64(ak+2)) >= 1<<48 {
		panic(oob{})
	}
	re = int32(*(*uint16)(unsafe.Add(a, uint64(ak))))
	if guarded && uint64(da) >= m.MaxMem || !guarded && uint64(da)|(m.MemSize.Load()-uint64(da+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(da))) = uint16(re)
	if !guarded && uint64(ak+e)|(m.MemSize.Load()-uint64(ak+e+1)) >= 1<<48 {
		panic(oob{})
	}
	rf = int32(*(*uint8)(unsafe.Add(a, uint64(ak+e))))
	if !guarded && uint64(ak+h)|(m.MemSize.Load()-uint64(ak+h+1)) >= 1<<48 {
		panic(oob{})
	}
	pa = int64(*(*uint8)(unsafe.Add(a, uint64(ak+h))))
	al = d + int64(uint64(db<<(uint(base.I64_extend_i32_u(hR))%64))>>(uint(q)%64))<<(uint(e)%64)
	if guarded && uint64(al) >= m.MaxMem || !guarded && uint64(al)|(m.MemSize.Load()-uint64(al+2)) >= 1<<48 {
		panic(oob{})
	}
	rg = int32(*(*uint16)(unsafe.Add(a, uint64(al))))
	if guarded && uint64(c7) >= m.MaxMem || !guarded && uint64(c7)|(m.MemSize.Load()-uint64(c7+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(c7))) = uint16(rg)
	if !guarded && uint64(al+e)|(m.MemSize.Load()-uint64(al+e+1)) >= 1<<48 {
		panic(oob{})
	}
	rh = int32(*(*uint8)(unsafe.Add(a, uint64(al+e))))
	if !guarded && uint64(al+h)|(m.MemSize.Load()-uint64(al+h+1)) >= 1<<48 {
		panic(oob{})
	}
	pb = int64(*(*uint8)(unsafe.Add(a, uint64(al+h))))
	eF = c4 + o8
	lP = hQ + rb
	am = d + int64(uint64(c6<<(uint(base.I64_extend_i32_u(lP))%64))>>(uint(q)%64))<<(uint(e)%64)
	if guarded && uint64(am) >= m.MaxMem || !guarded && uint64(am)|(m.MemSize.Load()-uint64(am+2)) >= 1<<48 {
		panic(oob{})
	}
	ri = int32(*(*uint16)(unsafe.Add(a, uint64(am))))
	if guarded && uint64(eF) >= m.MaxMem || !guarded && uint64(eF)|(m.MemSize.Load()-uint64(eF+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(eF))) = uint16(ri)
	if !guarded && uint64(am+e)|(m.MemSize.Load()-uint64(am+e+1)) >= 1<<48 {
		panic(oob{})
	}
	rj = int32(*(*uint8)(unsafe.Add(a, uint64(am+e))))
	if !guarded && uint64(am+h)|(m.MemSize.Load()-uint64(am+h+1)) >= 1<<48 {
		panic(oob{})
	}
	pc = int64(*(*uint8)(unsafe.Add(a, uint64(am+h))))
	eG = c5 + o9
	lQ = hS + rd
	an = d + int64(uint64(c9<<(uint(base.I64_extend_i32_u(lQ))%64))>>(uint(q)%64))<<(uint(e)%64)
	if guarded && uint64(an) >= m.MaxMem || !guarded && uint64(an)|(m.MemSize.Load()-uint64(an+2)) >= 1<<48 {
		panic(oob{})
	}
	rk = int32(*(*uint16)(unsafe.Add(a, uint64(an))))
	if guarded && uint64(eG) >= m.MaxMem || !guarded && uint64(eG)|(m.MemSize.Load()-uint64(eG+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(eG))) = uint16(rk)
	if !guarded && uint64(an+e)|(m.MemSize.Load()-uint64(an+e+1)) >= 1<<48 {
		panic(oob{})
	}
	rl = int32(*(*uint8)(unsafe.Add(a, uint64(an+e))))
	if !guarded && uint64(an+h)|(m.MemSize.Load()-uint64(an+h+1)) >= 1<<48 {
		panic(oob{})
	}
	pd = int64(*(*uint8)(unsafe.Add(a, uint64(an+h))))
	eH = da + pa
	lR = hT + rf
	ao = d + int64(uint64(c8<<(uint(base.I64_extend_i32_u(lR))%64))>>(uint(q)%64))<<(uint(e)%64)
	if guarded && uint64(ao) >= m.MaxMem || !guarded && uint64(ao)|(m.MemSize.Load()-uint64(ao+2)) >= 1<<48 {
		panic(oob{})
	}
	rm = int32(*(*uint16)(unsafe.Add(a, uint64(ao))))
	if guarded && uint64(eH) >= m.MaxMem || !guarded && uint64(eH)|(m.MemSize.Load()-uint64(eH+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(eH))) = uint16(rm)
	if !guarded && uint64(ao+e)|(m.MemSize.Load()-uint64(ao+e+1)) >= 1<<48 {
		panic(oob{})
	}
	rn = int32(*(*uint8)(unsafe.Add(a, uint64(ao+e))))
	if !guarded && uint64(ao+h)|(m.MemSize.Load()-uint64(ao+h+1)) >= 1<<48 {
		panic(oob{})
	}
	pe = int64(*(*uint8)(unsafe.Add(a, uint64(ao+h))))
	eI = c7 + pb
	lS = hR + rh
	ap = d + int64(uint64(db<<(uint(base.I64_extend_i32_u(lS))%64))>>(uint(q)%64))<<(uint(e)%64)
	if guarded && uint64(ap) >= m.MaxMem || !guarded && uint64(ap)|(m.MemSize.Load()-uint64(ap+2)) >= 1<<48 {
		panic(oob{})
	}
	ro = int32(*(*uint16)(unsafe.Add(a, uint64(ap))))
	if guarded && uint64(eI) >= m.MaxMem || !guarded && uint64(eI)|(m.MemSize.Load()-uint64(eI+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(eI))) = uint16(ro)
	if !guarded && uint64(ap+e)|(m.MemSize.Load()-uint64(ap+e+1)) >= 1<<48 {
		panic(oob{})
	}
	rp = int32(*(*uint8)(unsafe.Add(a, uint64(ap+e))))
	if !guarded && uint64(ap+h)|(m.MemSize.Load()-uint64(ap+h+1)) >= 1<<48 {
		panic(oob{})
	}
	pf = int64(*(*uint8)(unsafe.Add(a, uint64(ap+h))))
	eJ = pc + eF
	lT = lP + rj
	aq = d + int64(uint64(c6<<(uint(base.I64_extend_i32_u(lT))%64))>>(uint(q)%64))<<(uint(e)%64)
	if guarded && uint64(aq) >= m.MaxMem || !guarded && uint64(aq)|(m.MemSize.Load()-uint64(aq+2)) >= 1<<48 {
		panic(oob{})
	}
	rq = int32(*(*uint16)(unsafe.Add(a, uint64(aq))))
	if guarded && uint64(eJ) >= m.MaxMem || !guarded && uint64(eJ)|(m.MemSize.Load()-uint64(eJ+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(eJ))) = uint16(rq)
	if !guarded && uint64(aq+e)|(m.MemSize.Load()-uint64(aq+e+1)) >= 1<<48 {
		panic(oob{})
	}
	rr = int32(*(*uint8)(unsafe.Add(a, uint64(aq+e))))
	if !guarded && uint64(aq+h)|(m.MemSize.Load()-uint64(aq+h+1)) >= 1<<48 {
		panic(oob{})
	}
	pg = int64(*(*uint8)(unsafe.Add(a, uint64(aq+h))))
	eK = eG + pd
	lU = lQ + rl
	ar = d + int64(uint64(c9<<(uint(base.I64_extend_i32_u(lU))%64))>>(uint(q)%64))<<(uint(e)%64)
	if guarded && uint64(ar) >= m.MaxMem || !guarded && uint64(ar)|(m.MemSize.Load()-uint64(ar+2)) >= 1<<48 {
		panic(oob{})
	}
	rs = int32(*(*uint16)(unsafe.Add(a, uint64(ar))))
	if guarded && uint64(eK) >= m.MaxMem || !guarded && uint64(eK)|(m.MemSize.Load()-uint64(eK+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(eK))) = uint16(rs)
	if !guarded && uint64(ar+e)|(m.MemSize.Load()-uint64(ar+e+1)) >= 1<<48 {
		panic(oob{})
	}
	rt = int32(*(*uint8)(unsafe.Add(a, uint64(ar+e))))
	if !guarded && uint64(ar+h)|(m.MemSize.Load()-uint64(ar+h+1)) >= 1<<48 {
		panic(oob{})
	}
	ph = int64(*(*uint8)(unsafe.Add(a, uint64(ar+h))))
	eL = pe + eH
	lV = lR + rn
	as = d + int64(uint64(c8<<(uint(base.I64_extend_i32_u(lV))%64))>>(uint(q)%64))<<(uint(e)%64)
	if guarded && uint64(as) >= m.MaxMem || !guarded && uint64(as)|(m.MemSize.Load()-uint64(as+2)) >= 1<<48 {
		panic(oob{})
	}
	ru = int32(*(*uint16)(unsafe.Add(a, uint64(as))))
	if guarded && uint64(eL) >= m.MaxMem || !guarded && uint64(eL)|(m.MemSize.Load()-uint64(eL+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(eL))) = uint16(ru)
	if !guarded && uint64(as+e)|(m.MemSize.Load()-uint64(as+e+1)) >= 1<<48 {
		panic(oob{})
	}
	rv = int32(*(*uint8)(unsafe.Add(a, uint64(as+e))))
	if !guarded && uint64(as+h)|(m.MemSize.Load()-uint64(as+h+1)) >= 1<<48 {
		panic(oob{})
	}
	pi = int64(*(*uint8)(unsafe.Add(a, uint64(as+h))))
	eM = pf + eI
	lW = lS + rp
	at = d + int64(uint64(db<<(uint(base.I64_extend_i32_u(lW))%64))>>(uint(q)%64))<<(uint(e)%64)
	if guarded && uint64(at) >= m.MaxMem || !guarded && uint64(at)|(m.MemSize.Load()-uint64(at+2)) >= 1<<48 {
		panic(oob{})
	}
	rw = int32(*(*uint16)(unsafe.Add(a, uint64(at))))
	if guarded && uint64(eM) >= m.MaxMem || !guarded && uint64(eM)|(m.MemSize.Load()-uint64(eM+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(eM))) = uint16(rw)
	if !guarded && uint64(at+e)|(m.MemSize.Load()-uint64(at+e+1)) >= 1<<48 {
		panic(oob{})
	}
	rx = int32(*(*uint8)(unsafe.Add(a, uint64(at+e))))
	if !guarded && uint64(at+h)|(m.MemSize.Load()-uint64(at+h+1)) >= 1<<48 {
		panic(oob{})
	}
	pj = int64(*(*uint8)(unsafe.Add(a, uint64(at+h))))
	eN = eJ + pg
	lX = lT + rr
	au = d + int64(uint64(c6<<(uint(base.I64_extend_i32_u(lX))%64))>>(uint(q)%64))<<(uint(e)%64)
	if guarded && uint64(au) >= m.MaxMem || !guarded && uint64(au)|(m.MemSize.Load()-uint64(au+2)) >= 1<<48 {
		panic(oob{})
	}
	ry = int32(*(*uint16)(unsafe.Add(a, uint64(au))))
	if guarded && uint64(eN) >= m.MaxMem || !guarded && uint64(eN)|(m.MemSize.Load()-uint64(eN+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(eN))) = uint16(ry)
	if !guarded && uint64(au+e)|(m.MemSize.Load()-uint64(au+e+1)) >= 1<<48 {
		panic(oob{})
	}
	rz = int32(*(*uint8)(unsafe.Add(a, uint64(au+e))))
	if !guarded && uint64(au+h)|(m.MemSize.Load()-uint64(au+h+1)) >= 1<<48 {
		panic(oob{})
	}
	pk = int64(*(*uint8)(unsafe.Add(a, uint64(au+h))))
	eO = eK + ph
	lY = lU + rt
	av = d + int64(uint64(c9<<(uint(base.I64_extend_i32_u(lY))%64))>>(uint(q)%64))<<(uint(e)%64)
	if guarded && uint64(av) >= m.MaxMem || !guarded && uint64(av)|(m.MemSize.Load()-uint64(av+2)) >= 1<<48 {
		panic(oob{})
	}
	rA = int32(*(*uint16)(unsafe.Add(a, uint64(av))))
	if guarded && uint64(eO) >= m.MaxMem || !guarded && uint64(eO)|(m.MemSize.Load()-uint64(eO+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(eO))) = uint16(rA)
	if !guarded && uint64(av+e)|(m.MemSize.Load()-uint64(av+e+1)) >= 1<<48 {
		panic(oob{})
	}
	rB = int32(*(*uint8)(unsafe.Add(a, uint64(av+e))))
	if !guarded && uint64(av+h)|(m.MemSize.Load()-uint64(av+h+1)) >= 1<<48 {
		panic(oob{})
	}
	pl = int64(*(*uint8)(unsafe.Add(a, uint64(av+h))))
	eP = eL + pi
	lZ = lV + rv
	aw = d + int64(uint64(c8<<(uint(base.I64_extend_i32_u(lZ))%64))>>(uint(q)%64))<<(uint(e)%64)
	if guarded && uint64(aw) >= m.MaxMem || !guarded && uint64(aw)|(m.MemSize.Load()-uint64(aw+2)) >= 1<<48 {
		panic(oob{})
	}
	rC = int32(*(*uint16)(unsafe.Add(a, uint64(aw))))
	if guarded && uint64(eP) >= m.MaxMem || !guarded && uint64(eP)|(m.MemSize.Load()-uint64(eP+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(eP))) = uint16(rC)
	if !guarded && uint64(aw+e)|(m.MemSize.Load()-uint64(aw+e+1)) >= 1<<48 {
		panic(oob{})
	}
	rD = int32(*(*uint8)(unsafe.Add(a, uint64(aw+e))))
	if !guarded && uint64(aw+h)|(m.MemSize.Load()-uint64(aw+h+1)) >= 1<<48 {
		panic(oob{})
	}
	pm = int64(*(*uint8)(unsafe.Add(a, uint64(aw+h))))
	eQ = pj + eM
	l6 = lW + rx
	ax = d + int64(uint64(db<<(uint(base.I64_extend_i32_u(l6))%64))>>(uint(q)%64))<<(uint(e)%64)
	if guarded && uint64(ax) >= m.MaxMem || !guarded && uint64(ax)|(m.MemSize.Load()-uint64(ax+2)) >= 1<<48 {
		panic(oob{})
	}
	rE = int32(*(*uint16)(unsafe.Add(a, uint64(ax))))
	if guarded && uint64(eQ) >= m.MaxMem || !guarded && uint64(eQ)|(m.MemSize.Load()-uint64(eQ+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(eQ))) = uint16(rE)
	if !guarded && uint64(ax+e)|(m.MemSize.Load()-uint64(ax+e+1)) >= 1<<48 {
		panic(oob{})
	}
	rF = int32(*(*uint8)(unsafe.Add(a, uint64(ax+e))))
	gz = l6 + rF
	*(*int32)(unsafe.Add(a, uint64(b)+16)) = gz
	hU = lX + rz
	if uint64(f3) < uint64(eC) {
		goto aA
	}
	eR = f3 - base.I64_extend_i32_u(int32(uint32(hU)>>3))
	if guarded && uint64(eR) >= m.MaxMem || !guarded && uint64(eR)|(m.MemSize.Load()-uint64(eR+8)) >= 1<<48 {
		panic(oob{})
	}
	pn = *(*int64)(unsafe.Add(a, uint64(eR)))
	l7 = 0
	f7 = pn
	f8 = eR
	gA = hU & 7
aB:
	if !guarded && uint64(ax+h)|(m.MemSize.Load()-uint64(ax+h+1)) >= 1<<48 {
		panic(oob{})
	}
	po = int64(*(*uint8)(unsafe.Add(a, uint64(ax+h))))
	hV = lY + rB
	if uint64(f5) < uint64(eD) {
		goto aC
	}
	eS = f5 - base.I64_extend_i32_u(int32(uint32(hV)>>3))
	if guarded && uint64(eS) >= m.MaxMem || !guarded && uint64(eS)|(m.MemSize.Load()-uint64(eS+8)) >= 1<<48 {
		panic(oob{})
	}
	pp = *(*int64)(unsafe.Add(a, uint64(eS)))
	l8 = l7
	f9 = pp
	ga = eS
	gB = hV & 7
aD:
	hW = lZ + rD
	if uint64(f6) < uint64(eE) {
		goto aE
	}
	eT = f6 - base.I64_extend_i32_u(int32(uint32(hW)>>3))
	if guarded && uint64(eT) >= m.MaxMem || !guarded && uint64(eT)|(m.MemSize.Load()-uint64(eT+8)) >= 1<<48 {
		panic(oob{})
	}
	pq = *(*int64)(unsafe.Add(a, uint64(eT)))
	l9 = l8
	gb = pq
	gc = eT
	gC = hW & 7
aF:
	gd = eQ + po
	if uint64(f4) < uint64(o6) {
		goto aG
	}
	ma = gz & 7
	*(*int32)(unsafe.Add(a, uint64(b)+16)) = ma
	dc = f4 - base.I64_extend_i32_u(int32(uint32(gz)>>3))
	*(*int64)(unsafe.Add(a, uint64(b)+24)) = dc
	if guarded && uint64(dc) >= m.MaxMem || !guarded && uint64(dc)|(m.MemSize.Load()-uint64(dc+8)) >= 1<<48 {
		panic(oob{})
	}
	kj = *(*int64)(unsafe.Add(a, uint64(dc)))
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = kj
	mb = ma
	kk = kj
	kl = dc
	mc = 0
aH:
	ht = eN + pk
	hu = eO + pl
	hv = eP + pm
	if uint64(hr) <= uint64(gd) {
		S = ht
		A = gA
		B = gB
		C = gC
		T = hu
		bf = f7
		ad = gd
		ay = f8
		bg = gb
		bh = f9
		U = hv
		az = ga
		aA = gc
		goto L
	}
	if mc|l9 == 0 {
		c4 = ht
		hQ = gA
		hR = mb
		hS = gB
		hT = gC
		c5 = hu
		c6 = f7
		c7 = gd
		f3 = f8
		c8 = gb
		c9 = f9
		da = hv
		db = kk
		f4 = kl
		f5 = ga
		f6 = gc
		goto az
	}
	S = ht
	A = gA
	B = gB
	C = gC
	T = hu
	bf = f7
	ad = gd
	ay = f8
	bg = gb
	bh = f9
	U = hv
	az = ga
	aA = gc
L:
	if uint64(ag) < uint64(S) {
		goto aI
	}
	if uint64(ah) < uint64(T) {
		goto aJ
	}
	if uint64(ab) < uint64(U) {
		o = -20
		goto a
	}
	gD = p & 255
	if 8 <= uint64(ag-S) {
		goto aK
	}
	if 64 < uint32(A) {
		goto aL
	}
	if uint64(eC) <= uint64(ay) {
		goto aM
	}
	if ay == j {
		goto aN
	}
	mi = int32(uint32(A) >> 3)
	if uint64(ay-base.I64_extend_i32_u(mi)) < uint64(j) {
		goto aO
	}
	h0 = mi
aP:
	eY = ay - base.I64_extend_i32_u(h0)
	if guarded && uint64(eY) >= m.MaxMem || !guarded && uint64(eY)|(m.MemSize.Load()-uint64(eY+8)) >= 1<<48 {
		panic(oob{})
	}
	pw = *(*int64)(unsafe.Add(a, uint64(eY)))
	t = S
	D = A - h0<<3
	O = eY
	H = pw
b:
	if 2 <= uint64(ag-t) {
		goto aQ
	}
	di = t
	cp = D
	ky = O
	kz = H
aR:
	if uint64(ag) <= uint64(di) {
		gH = cp
		goto j
	}
	aX = d + int64(uint64(kz<<(uint(base.I64_extend_i32_u(cp))%64))>>(uint(base.I64_extend_i32_u(0-p))%64))<<2
	if guarded && uint64(aX) >= m.MaxMem || !guarded && uint64(aX)|(m.MemSize.Load()-uint64(aX+1)) >= 1<<48 {
		panic(oob{})
	}
	r5 = int32(*(*uint8)(unsafe.Add(a, uint64(aX))))
	if guarded && uint64(di) >= m.MaxMem || !guarded && uint64(di)|(m.MemSize.Load()-uint64(di+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(di))) = uint8(r5)
	if !guarded && uint64(aX+3)|(m.MemSize.Load()-uint64(aX+3+1)) >= 1<<48 {
		panic(oob{})
	}
	r6 = int32(*(*uint8)(unsafe.Add(a, uint64(aX+3))))
	if r6 == 1 {
		goto aS
	}
	if 63 < uint32(cp) {
		gH = cp
		goto j
	}
	mu = 64
	r8 = int32(*(*uint8)(unsafe.Add(a, uint64(aX+2))))
	mv = cp + r8
	if uint32(mu) <= uint32(mv) {
		goto aT
	}
	mw = mv
aU:
	gH = mw
j:
	if 8 <= uint64(ah-T) {
		goto aV
	}
	if 64 < uint32(B) {
		goto aW
	}
	if uint64(eD) <= uint64(az) {
		goto aX
	}
	if f == az {
		goto aY
	}
	mC = int32(uint32(B) >> 3)
	if uint64(az-base.I64_extend_i32_u(mC)) < uint64(f) {
		goto aZ
	}
	ib = mC
a0:
	e9 = az - base.I64_extend_i32_u(ib)
	if guarded && uint64(e9) >= m.MaxMem || !guarded && uint64(e9)|(m.MemSize.Load()-uint64(e9+8)) >= 1<<48 {
		panic(oob{})
	}
	pJ = *(*int64)(unsafe.Add(a, uint64(e9)))
	E = B - ib<<3
	v = T
	P = e9
	I = pJ
c:
	if 2 <= uint64(ah-v) {
		goto a1
	}
	cq = E
	do = v
	kM = P
	kN = I
a2:
	if uint64(ah) <= uint64(do) {
		gL = cq
		goto k
	}
	a1 = d + int64(uint64(kN<<(uint(base.I64_extend_i32_u(cq))%64))>>(uint(base.I64_extend_i32_u(0-p))%64))<<2
	if guarded && uint64(a1) >= m.MaxMem || !guarded && uint64(a1)|(m.MemSize.Load()-uint64(a1+1)) >= 1<<48 {
		panic(oob{})
	}
	sy = int32(*(*uint8)(unsafe.Add(a, uint64(a1))))
	if guarded && uint64(do) >= m.MaxMem || !guarded && uint64(do)|(m.MemSize.Load()-uint64(do+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(do))) = uint8(sy)
	if !guarded && uint64(a1+3)|(m.MemSize.Load()-uint64(a1+3+1)) >= 1<<48 {
		panic(oob{})
	}
	sz = int32(*(*uint8)(unsafe.Add(a, uint64(a1+3))))
	if sz == 1 {
		goto a3
	}
	if 63 < uint32(cq) {
		gL = cq
		goto k
	}
	mO = 64
	sB = int32(*(*uint8)(unsafe.Add(a, uint64(a1+2))))
	mP = cq + sB
	if uint32(mO) <= uint32(mP) {
		goto a4
	}
	mQ = mP
a5:
	gL = mQ
k:
	if 8 <= uint64(ab-U) {
		goto a6
	}
	if 64 < uint32(C) {
		goto a7
	}
	if uint64(eE) <= uint64(aA) {
		goto a8
	}
	if g == aA {
		goto a9
	}
	mW = int32(uint32(C) >> 3)
	if uint64(aA-base.I64_extend_i32_u(mW)) < uint64(g) {
		goto ba
	}
	in = mW
bb:
	fk = aA - base.I64_extend_i32_u(in)
	if guarded && uint64(fk) >= m.MaxMem || !guarded && uint64(fk)|(m.MemSize.Load()-uint64(fk+8)) >= 1<<48 {
		panic(oob{})
	}
	pW = *(*int64)(unsafe.Add(a, uint64(fk)))
	F = C - in<<3
	J = pW
	Q = fk
	x = U
d:
	if 2 <= uint64(ab-x) {
		goto bc
	}
	cr = F
	k0 = J
	k1 = Q
	du = x
bd:
	if uint64(ab) <= uint64(du) {
		gP = cr
		goto l
	}
	a5 = d + int64(uint64(k0<<(uint(base.I64_extend_i32_u(cr))%64))>>(uint(base.I64_extend_i32_u(0-p))%64))<<2
	if guarded && uint64(a5) >= m.MaxMem || !guarded && uint64(a5)|(m.MemSize.Load()-uint64(a5+1)) >= 1<<48 {
		panic(oob{})
	}
	s1 = int32(*(*uint8)(unsafe.Add(a, uint64(a5))))
	if guarded && uint64(du) >= m.MaxMem || !guarded && uint64(du)|(m.MemSize.Load()-uint64(du+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(du))) = uint8(s1)
	if !guarded && uint64(a5+3)|(m.MemSize.Load()-uint64(a5+3+1)) >= 1<<48 {
		panic(oob{})
	}
	s2 = int32(*(*uint8)(unsafe.Add(a, uint64(a5+3))))
	if s2 == 1 {
		goto be
	}
	if 63 < uint32(cr) {
		gP = cr
		goto l
	}
	m8 = 64
	s4 = int32(*(*uint8)(unsafe.Add(a, uint64(a5+2))))
	m9 = cr + s4
	if uint32(m8) <= uint32(m9) {
		goto bf
	}
	na = m9
bg:
	gP = na
l:
	if 8 <= uint64(b4-ad) {
		goto bh
	}
	cs = *(*int32)(unsafe.Add(a, uint64(b)+16))
	if 65 <= uint32(cs) {
		goto bi
	}
	dv = *(*int64)(unsafe.Add(a, uint64(b)+24))
	qc = *(*int64)(unsafe.Add(a, uint64(b)+40))
	if uint64(qc) <= uint64(dv) {
		goto bj
	}
	hC = *(*int64)(unsafe.Add(a, uint64(b)+32))
	if dv == hC {
		G = cs
		z = ad
		goto e
	}
	nh = int32(uint32(cs) >> 3)
	if uint64(dv-base.I64_extend_i32_u(nh)) < uint64(hC) {
		goto bk
	}
	ix = nh
bl:
	ni = cs - ix<<3
	*(*int32)(unsafe.Add(a, uint64(b)+16)) = ni
	fw = dv - base.I64_extend_i32_u(ix)
	*(*int64)(unsafe.Add(a, uint64(b)+24)) = fw
	if guarded && uint64(fw) >= m.MaxMem || !guarded && uint64(fw)|(m.MemSize.Load()-uint64(fw+8)) >= 1<<48 {
		panic(oob{})
	}
	qe = *(*int64)(unsafe.Add(a, uint64(fw)))
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = qe
	G = ni
	z = ad
e:
	if uint64(b4-z) < 2 {
		gT = G
		co = z
		goto M
	}
	hD = b4 - 2
	lc = base.I64_extend_i32_u((0 - p) & 63)
	if uint32(G) <= 64 {
		goto bm
	}
	nq = G
	lh = z
bn:
	*(*int64)(unsafe.Add(a, uint64(b)+24)) = 527552
	fO = nq
	dw = lh
m:
	if uint64(hD) < uint64(dw) {
		gT = fO
		co = dw
		goto M
	}
	nr = fO
	dx = dw
bo:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	qr = *(*int64)(unsafe.Add(a, uint64(b)+8))
	gw = 2
	aO = d + int64(uint64(qr<<(uint(base.I64_extend_i32_u(nr))%64))>>(uint(lc)%64))<<(uint(gw)%64)
	if guarded && uint64(aO) >= m.MaxMem || !guarded && uint64(aO)|(m.MemSize.Load()-uint64(aO+2)) >= 1<<48 {
		panic(oob{})
	}
	tA = int32(*(*uint16)(unsafe.Add(a, uint64(aO))))
	if guarded && uint64(dx) >= m.MaxMem || !guarded && uint64(dx)|(m.MemSize.Load()-uint64(dx+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(dx))) = uint16(tA)
	tB = *(*int32)(unsafe.Add(a, uint64(b)+16))
	if !guarded && uint64(aO+gw)|(m.MemSize.Load()-uint64(aO+gw+1)) >= 1<<48 {
		panic(oob{})
	}
	tC = int32(*(*uint8)(unsafe.Add(a, uint64(aO+gw))))
	iC = tB + tC
	*(*int32)(unsafe.Add(a, uint64(b)+16)) = iC
	if !guarded && uint64(aO+3)|(m.MemSize.Load()-uint64(aO+3+1)) >= 1<<48 {
		panic(oob{})
	}
	qs = int64(*(*uint8)(unsafe.Add(a, uint64(aO+3))))
	hE = dx + qs
	if uint64(hE) <= uint64(hD) {
		nr = iC
		dx = hE
		goto bo
	}
	gT = iC
	co = hE
M:
	if uint64(b4) <= uint64(co) {
		gU = gT
		goto n
	}
	qt = *(*int64)(unsafe.Add(a, uint64(b)+8))
	a6 = d + int64(uint64(qt<<(uint(base.I64_extend_i32_u(gT))%64))>>(uint(base.I64_extend_i32_u(0-p))%64))<<2
	if guarded && uint64(a6) >= m.MaxMem || !guarded && uint64(a6)|(m.MemSize.Load()-uint64(a6+1)) >= 1<<48 {
		panic(oob{})
	}
	tD = int32(*(*uint8)(unsafe.Add(a, uint64(a6))))
	if guarded && uint64(co) >= m.MaxMem || !guarded && uint64(co)|(m.MemSize.Load()-uint64(co+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(co))) = uint8(tD)
	if !guarded && uint64(a6+3)|(m.MemSize.Load()-uint64(a6+3+1)) >= 1<<48 {
		panic(oob{})
	}
	tE = int32(*(*uint8)(unsafe.Add(a, uint64(a6+3))))
	if tE == 1 {
		goto bp
	}
	iD = *(*int32)(unsafe.Add(a, uint64(b)+16))
	if 63 < uint32(iD) {
		gU = iD
		goto n
	}
	ns = 64
	tH = int32(*(*uint8)(unsafe.Add(a, uint64(a6+2))))
	nt = iD + tH
	if uint32(ns) <= uint32(nt) {
		goto bq
	}
	nu = nt
br:
	gU = nu
n:
	bZ = -20
	if gU != 64 {
		goto bs
	}
	li = l1
bt:
	qu = *(*int64)(unsafe.Add(a, uint64(b)+24))
	qv = *(*int64)(unsafe.Add(a, uint64(b)+32))
	if qu != qv {
		goto bu
	}
	lj = li
bv:
	if gP != 64 {
		goto bw
	}
	lk = lj
bx:
	if k1 != g {
		goto by
	}
	ll = lk
bz:
	if gL != 64 {
		goto bA
	}
	lm = ll
bB:
	if kM != f {
		goto bC
	}
	ln = lm
bD:
	if gH != 64 {
		goto bE
	}
	lo = ln
bF:
	if ky != j {
		goto bG
	}
	lp = lo
bH:
	o = lp
	goto a
o:
	o = -20
	goto a
Z:
	aP = b + 8
	base.MemoryFill64(m, aP, int32(0), int64(152))
	if l1 == 0 {
		goto bI
	}
	iF = -20
	if uint64(l3) < 10 {
		fQ = iF
		goto p
	}
	if guarded && uint64(l4) >= m.MaxMem || !guarded && uint64(l4)|(m.MemSize.Load()-uint64(l4+4)) >= 1<<48 {
		panic(oob{})
	}
	qw = *(*int32)(unsafe.Add(a, uint64(l4)))
	if qw&16711680 != 720896 {
		goto bJ
	}
	if guarded && uint64(l2+4) >= m.MaxMem || !guarded && uint64(l2+4)|(m.MemSize.Load()-uint64(l2+4+2)) >= 1<<48 {
		panic(oob{})
	}
	lq = int32(*(*uint16)(unsafe.Add(a, uint64(l2+4))))
	if guarded && uint64(l2+2) >= m.MaxMem || !guarded && uint64(l2+2)|(m.MemSize.Load()-uint64(l2+2+2)) >= 1<<48 {
		panic(oob{})
	}
	lr = int32(*(*uint16)(unsafe.Add(a, uint64(l2+2))))
	iG = l2 + 6
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+2)) >= 1<<48 {
		panic(oob{})
	}
	gV = int64(*(*uint16)(unsafe.Add(a, uint64(l2))))
	b0 = iG + gV
	if guarded && uint64(b+136) >= m.MaxMem || !guarded && uint64(b+136)|(m.MemSize.Load()-uint64(b+136+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+136))) = b0
	if guarded && uint64(b+128) >= m.MaxMem || !guarded && uint64(b+128)|(m.MemSize.Load()-uint64(b+128+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+128))) = iG
	iH = 65535
	iI = base.I64_extend_i32_u(lr) & iH
	b1 = b0 + iI
	if !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144))) = b1
	iJ = base.I64_extend_i32_u(lq) & iH
	ct = b1 + iJ
	if !guarded && uint64(b+152)|(m.MemSize.Load()-uint64(b+152+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+152))) = ct
	if uint64(gV) < 8 {
		goto bK
	}
	if uint32(lr) < 8 {
		goto bL
	}
	if uint32(lq) < 8 {
		goto bM
	}
	iK = gV + iI + iJ + 6
	if uint64(l3-iK) < 8 {
		goto bN
	}
	if uint64(l3) < uint64(iK) {
		fQ = iF
		goto p
	}
	if guarded && uint64(b+40) >= m.MaxMem || !guarded && uint64(b+40)|(m.MemSize.Load()-uint64(b+40+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+40))) = l0
	fP = 8
	dR = ct - fP
	if guarded && uint64(b+24) >= m.MaxMem || !guarded && uint64(b+24)|(m.MemSize.Load()-uint64(b+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+24))) = dR
	dS = b1 - fP
	if guarded && uint64(b+16) >= m.MaxMem || !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+16))) = dS
	dT = b0 - fP
	if guarded && uint64(aP) >= m.MaxMem || !guarded && uint64(aP)|(m.MemSize.Load()-uint64(aP+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aP))) = dT
	dU = l2 + l3
	dV = dU - fP
	*(*int64)(unsafe.Add(a, uint64(b+32))) = dV
	gW = int64(uint64(l1+3) >> 2)
	iL = l0 + gW
	*(*int64)(unsafe.Add(a, uint64(b+48))) = iL
	iM = gW + iL
	*(*int64)(unsafe.Add(a, uint64(b+56))) = iM
	iN = gW + iM
	*(*int64)(unsafe.Add(a, uint64(b+64))) = iN
	gX = 0
	if gX < l1 {
		goto bO
	}
	iO = gX
bP:
	iP = l0 + iO
	if uint64(iP) <= uint64(iN) {
		fQ = gX
		goto p
	}
	cu = 1
	if guarded && uint64(dT) >= m.MaxMem || !guarded && uint64(dT)|(m.MemSize.Load()-uint64(dT+8)) >= 1<<48 {
		panic(oob{})
	}
	nv = *(*int64)(unsafe.Add(a, uint64(dT)))
	if guarded && uint64(b0-cu) >= m.MaxMem || !guarded && uint64(b0-cu)|(m.MemSize.Load()-uint64(b0-cu+1)) >= 1<<48 {
		panic(oob{})
	}
	ls = int32(*(*uint8)(unsafe.Add(a, uint64(b0-cu))))
	if ls != 0 {
		goto bQ
	}
	iQ = 0
bR:
	if guarded && uint64(aP - -64) >= m.MaxMem || !guarded && uint64(aP - -64)|(m.MemSize.Load()-uint64(aP - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aP - -64))) = (nv | cu) << (uint(iQ) % 64)
	if guarded && uint64(dS) >= m.MaxMem || !guarded && uint64(dS)|(m.MemSize.Load()-uint64(dS+8)) >= 1<<48 {
		panic(oob{})
	}
	nw = *(*int64)(unsafe.Add(a, uint64(dS)))
	dW = 1
	if guarded && uint64(b1-dW) >= m.MaxMem || !guarded && uint64(b1-dW)|(m.MemSize.Load()-uint64(b1-dW+1)) >= 1<<48 {
		panic(oob{})
	}
	lt = int32(*(*uint8)(unsafe.Add(a, uint64(b1-dW))))
	if lt != 0 {
		goto bS
	}
	iR = 0
bT:
	*(*int64)(unsafe.Add(a, uint64(b+80))) = (nw | dW) << (uint(iR) % 64)
	if guarded && uint64(dR) >= m.MaxMem || !guarded && uint64(dR)|(m.MemSize.Load()-uint64(dR+8)) >= 1<<48 {
		panic(oob{})
	}
	nx = *(*int64)(unsafe.Add(a, uint64(dR)))
	dX = 1
	if guarded && uint64(ct-dX) >= m.MaxMem || !guarded && uint64(ct-dX)|(m.MemSize.Load()-uint64(ct-dX+1)) >= 1<<48 {
		panic(oob{})
	}
	lu = int32(*(*uint8)(unsafe.Add(a, uint64(ct-dX))))
	if lu != 0 {
		goto bU
	}
	iS = 0
bV:
	*(*int64)(unsafe.Add(a, uint64(b+88))) = (nx | dX) << (uint(iS) % 64)
	dY = 1
	if guarded && uint64(dU-dY) >= m.MaxMem || !guarded && uint64(dU-dY)|(m.MemSize.Load()-uint64(dU-dY+1)) >= 1<<48 {
		panic(oob{})
	}
	lv = int32(*(*uint8)(unsafe.Add(a, uint64(dU-dY))))
	if guarded && uint64(dV) >= m.MaxMem || !guarded && uint64(dV)|(m.MemSize.Load()-uint64(dV+8)) >= 1<<48 {
		panic(oob{})
	}
	ny = *(*int64)(unsafe.Add(a, uint64(dV)))
	*(*int64)(unsafe.Add(a, uint64(b+120))) = iP
	*(*int64)(unsafe.Add(a, uint64(b+112))) = l2
	*(*int64)(unsafe.Add(a, uint64(b+104))) = l4 + 4
	if lv != 0 {
		goto bW
	}
	iT = 0
bX:
	*(*int64)(unsafe.Add(a, uint64(b+96))) = (ny | dY) << (uint(iT) % 64)
	fQ = cu
p:
	a7 = fQ
f:
	if a7 == 1 {
		goto bY
	}
	hj = a7
bZ:
	if hj != 0 {
		o = hj
		goto a
	}
	goto aa
bI:
	a7 = 0
	goto f
bJ:
	a7 = 0
	goto f
bK:
	a7 = 0
	goto f
bL:
	a7 = 0
	goto f
bM:
	a7 = 0
	goto f
bN:
	a7 = 0
	goto f
bO:
	iO = l1
	goto bP
bQ:
	iQ = base.I64_extend_i32_u(8 - (base.I32_clz(ls) ^ 31))
	goto bR
bS:
	iR = base.I64_extend_i32_u(8 - (base.I32_clz(lt) ^ 31))
	goto bT
bU:
	iS = base.I64_extend_i32_u(8 - (base.I32_clz(lu) ^ 31))
	goto bV
bW:
	iT = base.I64_extend_i32_u(8 - (base.I32_clz(lv) ^ 31))
	goto bX
bY:
	aa = l4 + 4
	iU = 0
	if iU < l1 {
		goto b0
	}
	iV = iU
b1:
	iW = l0 + iV
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+128)) >= 1<<48 {
		panic(oob{})
	}
	nz = *(*int64)(unsafe.Add(a, uint64(b)+120))
	nA = *(*int64)(unsafe.Add(a, uint64(b)+40))
	nB = *(*int64)(unsafe.Add(a, uint64(b)+32))
	nC = *(*int64)(unsafe.Add(a, uint64(b)+24))
	nD = *(*int64)(unsafe.Add(a, uint64(b)+16))
	nE = *(*int64)(unsafe.Add(a, uint64(b)+8))
	nF = *(*int64)(unsafe.Add(a, uint64(b)+96))
	nG = *(*int64)(unsafe.Add(a, uint64(b)+88))
	nH = *(*int64)(unsafe.Add(a, uint64(b)+80))
	nI = *(*int64)(unsafe.Add(a, uint64(b)+72))
	nJ = *(*int64)(unsafe.Add(a, uint64(b)+112))
	k = *(*int64)(unsafe.Add(a, uint64(b)+104))
	iX = *(*int64)(unsafe.Add(a, uint64(b)+48))
	iY = *(*int64)(unsafe.Add(a, uint64(b)+56))
	iZ = *(*int64)(unsafe.Add(a, uint64(b)+64))
	gY = nG
	fR = nA
	dZ = iZ
	fS = iX
	gZ = nF
	fT = iY
	g0 = nH
	d0 = nE
	g1 = nI
	d1 = nD
	d2 = nC
	fU = nB
b2:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	i0 = base.I64_div_u_s(d0-nJ, int64(7))
	i1 = base.I64_div_u_s(iX-fR, int64(10))
	if uint64(i0) < uint64(i1) {
		goto b3
	}
	g2 = i1
b4:
	i2 = base.I64_div_u_s(iY-fS, int64(10))
	if uint64(g2) < uint64(i2) {
		goto b5
	}
	g3 = i2
b6:
	i3 = base.I64_div_u_s(iZ-fT, int64(10))
	if uint64(g3) < uint64(i3) {
		goto b7
	}
	g4 = i3
b8:
	i4 = base.I64_div_u_s(nz-dZ, int64(10))
	if uint64(g4) < uint64(i4) {
		goto b9
	}
	g5 = i4
ca:
	if g5 == 0 {
		goto h
	}
	if uint64(d1) < uint64(d0) {
		goto h
	}
	if uint64(d2) < uint64(d1) {
		goto h
	}
	if uint64(fU) < uint64(d2) {
		goto h
	}
	g6 = gY
	cv = fR
	cw = dZ
	cx = fS
	g7 = gZ
	cy = fT
	g8 = g0
	i5 = d0
	g9 = g1
	i6 = d1
	i7 = d2
	i8 = fU
cb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l = 51
	n = 8188
	cz = k + int64(uint64(g9)>>(uint(l)%64))&n
	if guarded && uint64(cz) >= m.MaxMem || !guarded && uint64(cz)|(m.MemSize.Load()-uint64(cz+4)) >= 1<<48 {
		panic(oob{})
	}
	nK = int64(*(*uint8)(unsafe.Add(a, uint64(cz)+3)))
	nL = int64(*(*uint8)(unsafe.Add(a, uint64(cz)+2)))
	qx = int32(*(*uint16)(unsafe.Add(a, uint64(cz))))
	if guarded && uint64(cv) >= m.MaxMem || !guarded && uint64(cv)|(m.MemSize.Load()-uint64(cv+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(cv))) = uint16(qx)
	cA = k + int64(uint64(g8)>>(uint(l)%64))&n
	if guarded && uint64(cA) >= m.MaxMem || !guarded && uint64(cA)|(m.MemSize.Load()-uint64(cA+4)) >= 1<<48 {
		panic(oob{})
	}
	nM = int64(*(*uint8)(unsafe.Add(a, uint64(cA)+3)))
	nN = int64(*(*uint8)(unsafe.Add(a, uint64(cA)+2)))
	qy = int32(*(*uint16)(unsafe.Add(a, uint64(cA))))
	if guarded && uint64(cx) >= m.MaxMem || !guarded && uint64(cx)|(m.MemSize.Load()-uint64(cx+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(cx))) = uint16(qy)
	cB = k + int64(uint64(g6)>>(uint(l)%64))&n
	if guarded && uint64(cB) >= m.MaxMem || !guarded && uint64(cB)|(m.MemSize.Load()-uint64(cB+4)) >= 1<<48 {
		panic(oob{})
	}
	nO = int64(*(*uint8)(unsafe.Add(a, uint64(cB)+3)))
	nP = int64(*(*uint8)(unsafe.Add(a, uint64(cB)+2)))
	qz = int32(*(*uint16)(unsafe.Add(a, uint64(cB))))
	if guarded && uint64(cy) >= m.MaxMem || !guarded && uint64(cy)|(m.MemSize.Load()-uint64(cy+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(cy))) = uint16(qz)
	i9 = g9 << (uint(nL) % 64)
	cC = k + int64(uint64(i9)>>(uint(l)%64))&n
	if guarded && uint64(cC) >= m.MaxMem || !guarded && uint64(cC)|(m.MemSize.Load()-uint64(cC+4)) >= 1<<48 {
		panic(oob{})
	}
	nQ = int64(*(*uint8)(unsafe.Add(a, uint64(cC)+3)))
	nR = int64(*(*uint8)(unsafe.Add(a, uint64(cC)+2)))
	d3 = cv + nK
	qA = int32(*(*uint16)(unsafe.Add(a, uint64(cC))))
	if guarded && uint64(d3) >= m.MaxMem || !guarded && uint64(d3)|(m.MemSize.Load()-uint64(d3+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(d3))) = uint16(qA)
	ja = g8 << (uint(nN) % 64)
	cD = k + int64(uint64(ja)>>(uint(l)%64))&n
	if guarded && uint64(cD) >= m.MaxMem || !guarded && uint64(cD)|(m.MemSize.Load()-uint64(cD+4)) >= 1<<48 {
		panic(oob{})
	}
	nS = int64(*(*uint8)(unsafe.Add(a, uint64(cD)+3)))
	nT = int64(*(*uint8)(unsafe.Add(a, uint64(cD)+2)))
	d4 = cx + nM
	qB = int32(*(*uint16)(unsafe.Add(a, uint64(cD))))
	if guarded && uint64(d4) >= m.MaxMem || !guarded && uint64(d4)|(m.MemSize.Load()-uint64(d4+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(d4))) = uint16(qB)
	jb = g6 << (uint(nP) % 64)
	cE = k + int64(uint64(jb)>>(uint(l)%64))&n
	if guarded && uint64(cE) >= m.MaxMem || !guarded && uint64(cE)|(m.MemSize.Load()-uint64(cE+4)) >= 1<<48 {
		panic(oob{})
	}
	nU = int64(*(*uint8)(unsafe.Add(a, uint64(cE)+3)))
	nV = int64(*(*uint8)(unsafe.Add(a, uint64(cE)+2)))
	d5 = cy + nO
	qC = int32(*(*uint16)(unsafe.Add(a, uint64(cE))))
	if guarded && uint64(d5) >= m.MaxMem || !guarded && uint64(d5)|(m.MemSize.Load()-uint64(d5+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(d5))) = uint16(qC)
	jc = i9 << (uint(nR) % 64)
	cF = k + int64(uint64(jc)>>(uint(l)%64))&n
	if guarded && uint64(cF) >= m.MaxMem || !guarded && uint64(cF)|(m.MemSize.Load()-uint64(cF+4)) >= 1<<48 {
		panic(oob{})
	}
	nW = int64(*(*uint8)(unsafe.Add(a, uint64(cF)+3)))
	nX = int64(*(*uint8)(unsafe.Add(a, uint64(cF)+2)))
	d6 = d3 + nQ
	qD = int32(*(*uint16)(unsafe.Add(a, uint64(cF))))
	if guarded && uint64(d6) >= m.MaxMem || !guarded && uint64(d6)|(m.MemSize.Load()-uint64(d6+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(d6))) = uint16(qD)
	jd = ja << (uint(nT) % 64)
	cG = k + int64(uint64(jd)>>(uint(l)%64))&n
	if guarded && uint64(cG) >= m.MaxMem || !guarded && uint64(cG)|(m.MemSize.Load()-uint64(cG+4)) >= 1<<48 {
		panic(oob{})
	}
	nY = int64(*(*uint8)(unsafe.Add(a, uint64(cG)+3)))
	nZ = int64(*(*uint8)(unsafe.Add(a, uint64(cG)+2)))
	d7 = d4 + nS
	qE = int32(*(*uint16)(unsafe.Add(a, uint64(cG))))
	if guarded && uint64(d7) >= m.MaxMem || !guarded && uint64(d7)|(m.MemSize.Load()-uint64(d7+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(d7))) = uint16(qE)
	je = jb << (uint(nV) % 64)
	cH = k + int64(uint64(je)>>(uint(l)%64))&n
	if guarded && uint64(cH) >= m.MaxMem || !guarded && uint64(cH)|(m.MemSize.Load()-uint64(cH+4)) >= 1<<48 {
		panic(oob{})
	}
	n0 = int64(*(*uint8)(unsafe.Add(a, uint64(cH)+3)))
	n1 = int64(*(*uint8)(unsafe.Add(a, uint64(cH)+2)))
	d8 = d5 + nU
	qF = int32(*(*uint16)(unsafe.Add(a, uint64(cH))))
	if guarded && uint64(d8) >= m.MaxMem || !guarded && uint64(d8)|(m.MemSize.Load()-uint64(d8+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(d8))) = uint16(qF)
	jf = jc << (uint(nX) % 64)
	cI = k + int64(uint64(jf)>>(uint(l)%64))&n
	if guarded && uint64(cI) >= m.MaxMem || !guarded && uint64(cI)|(m.MemSize.Load()-uint64(cI+4)) >= 1<<48 {
		panic(oob{})
	}
	n2 = int64(*(*uint8)(unsafe.Add(a, uint64(cI)+3)))
	n3 = int64(*(*uint8)(unsafe.Add(a, uint64(cI)+2)))
	d9 = d6 + nW
	qG = int32(*(*uint16)(unsafe.Add(a, uint64(cI))))
	if guarded && uint64(d9) >= m.MaxMem || !guarded && uint64(d9)|(m.MemSize.Load()-uint64(d9+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(d9))) = uint16(qG)
	jg = jd << (uint(nZ) % 64)
	cJ = k + int64(uint64(jg)>>(uint(l)%64))&n
	if guarded && uint64(cJ) >= m.MaxMem || !guarded && uint64(cJ)|(m.MemSize.Load()-uint64(cJ+4)) >= 1<<48 {
		panic(oob{})
	}
	n4 = int64(*(*uint8)(unsafe.Add(a, uint64(cJ)+3)))
	n5 = int64(*(*uint8)(unsafe.Add(a, uint64(cJ)+2)))
	ea = d7 + nY
	qH = int32(*(*uint16)(unsafe.Add(a, uint64(cJ))))
	if guarded && uint64(ea) >= m.MaxMem || !guarded && uint64(ea)|(m.MemSize.Load()-uint64(ea+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(ea))) = uint16(qH)
	jh = je << (uint(n1) % 64)
	cK = k + int64(uint64(jh)>>(uint(l)%64))&n
	if guarded && uint64(cK) >= m.MaxMem || !guarded && uint64(cK)|(m.MemSize.Load()-uint64(cK+4)) >= 1<<48 {
		panic(oob{})
	}
	n6 = int64(*(*uint8)(unsafe.Add(a, uint64(cK)+3)))
	n7 = int64(*(*uint8)(unsafe.Add(a, uint64(cK)+2)))
	eb = d8 + n0
	qI = int32(*(*uint16)(unsafe.Add(a, uint64(cK))))
	if guarded && uint64(eb) >= m.MaxMem || !guarded && uint64(eb)|(m.MemSize.Load()-uint64(eb+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(eb))) = uint16(qI)
	ji = jf << (uint(n3) % 64)
	cL = k + int64(uint64(ji)>>(uint(l)%64))&n
	if guarded && uint64(cL) >= m.MaxMem || !guarded && uint64(cL)|(m.MemSize.Load()-uint64(cL+4)) >= 1<<48 {
		panic(oob{})
	}
	n8 = int64(*(*uint8)(unsafe.Add(a, uint64(cL)+3)))
	n9 = int64(*(*uint8)(unsafe.Add(a, uint64(cL)+2)))
	ec = d9 + n2
	qJ = int32(*(*uint16)(unsafe.Add(a, uint64(cL))))
	if guarded && uint64(ec) >= m.MaxMem || !guarded && uint64(ec)|(m.MemSize.Load()-uint64(ec+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(ec))) = uint16(qJ)
	jj = jg << (uint(n5) % 64)
	cM = k + int64(uint64(jj)>>(uint(l)%64))&n
	if guarded && uint64(cM) >= m.MaxMem || !guarded && uint64(cM)|(m.MemSize.Load()-uint64(cM+4)) >= 1<<48 {
		panic(oob{})
	}
	oa = int64(*(*uint8)(unsafe.Add(a, uint64(cM)+3)))
	ob = int64(*(*uint8)(unsafe.Add(a, uint64(cM)+2)))
	ed = ea + n4
	qK = int32(*(*uint16)(unsafe.Add(a, uint64(cM))))
	if guarded && uint64(ed) >= m.MaxMem || !guarded && uint64(ed)|(m.MemSize.Load()-uint64(ed+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(ed))) = uint16(qK)
	jk = jh << (uint(n7) % 64)
	cN = k + int64(uint64(jk)>>(uint(l)%64))&n
	if guarded && uint64(cN) >= m.MaxMem || !guarded && uint64(cN)|(m.MemSize.Load()-uint64(cN+4)) >= 1<<48 {
		panic(oob{})
	}
	oc = int64(*(*uint8)(unsafe.Add(a, uint64(cN)+3)))
	od = int64(*(*uint8)(unsafe.Add(a, uint64(cN)+2)))
	ee = eb + n6
	qL = int32(*(*uint16)(unsafe.Add(a, uint64(cN))))
	if guarded && uint64(ee) >= m.MaxMem || !guarded && uint64(ee)|(m.MemSize.Load()-uint64(ee+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(ee))) = uint16(qL)
	cO = k + int64(uint64(g7)>>(uint(l)%64))&n
	if guarded && uint64(cO) >= m.MaxMem || !guarded && uint64(cO)|(m.MemSize.Load()-uint64(cO+4)) >= 1<<48 {
		panic(oob{})
	}
	oe = int64(*(*uint8)(unsafe.Add(a, uint64(cO)+3)))
	of = int64(*(*uint8)(unsafe.Add(a, uint64(cO)+2)))
	qM = int32(*(*uint16)(unsafe.Add(a, uint64(cO))))
	if guarded && uint64(cw) >= m.MaxMem || !guarded && uint64(cw)|(m.MemSize.Load()-uint64(cw+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(cw))) = uint16(qM)
	jl = g7 << (uint(of) % 64)
	cP = k + int64(uint64(jl)>>(uint(l)%64))&n
	if guarded && uint64(cP) >= m.MaxMem || !guarded && uint64(cP)|(m.MemSize.Load()-uint64(cP+4)) >= 1<<48 {
		panic(oob{})
	}
	og = int64(*(*uint8)(unsafe.Add(a, uint64(cP)+3)))
	oh = int64(*(*uint8)(unsafe.Add(a, uint64(cP)+2)))
	ef = cw + oe
	qN = int32(*(*uint16)(unsafe.Add(a, uint64(cP))))
	if guarded && uint64(ef) >= m.MaxMem || !guarded && uint64(ef)|(m.MemSize.Load()-uint64(ef+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(ef))) = uint16(qN)
	jm = base.I64_ctz(ji << (uint(n9) % 64))
	fV = 3
	cQ = i5 - int64(uint64(jm)>>(uint(fV)%64))
	if guarded && uint64(cQ) >= m.MaxMem || !guarded && uint64(cQ)|(m.MemSize.Load()-uint64(cQ+8)) >= 1<<48 {
		panic(oob{})
	}
	oi = *(*int64)(unsafe.Add(a, uint64(cQ)))
	jn = jl << (uint(oh) % 64)
	cR = k + int64(uint64(jn)>>(uint(l)%64))&n
	if guarded && uint64(cR) >= m.MaxMem || !guarded && uint64(cR)|(m.MemSize.Load()-uint64(cR+4)) >= 1<<48 {
		panic(oob{})
	}
	oj = int64(*(*uint8)(unsafe.Add(a, uint64(cR)+3)))
	ok = int64(*(*uint8)(unsafe.Add(a, uint64(cR)+2)))
	eg = ef + og
	qO = int32(*(*uint16)(unsafe.Add(a, uint64(cR))))
	if guarded && uint64(eg) >= m.MaxMem || !guarded && uint64(eg)|(m.MemSize.Load()-uint64(eg+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(eg))) = uint16(qO)
	jo = base.I64_ctz(jj << (uint(ob) % 64))
	cS = i6 - int64(uint64(jo)>>(uint(fV)%64))
	if guarded && uint64(cS) >= m.MaxMem || !guarded && uint64(cS)|(m.MemSize.Load()-uint64(cS+8)) >= 1<<48 {
		panic(oob{})
	}
	ol = *(*int64)(unsafe.Add(a, uint64(cS)))
	jp = jn << (uint(ok) % 64)
	cT = k + int64(uint64(jp)>>(uint(l)%64))&n
	if guarded && uint64(cT) >= m.MaxMem || !guarded && uint64(cT)|(m.MemSize.Load()-uint64(cT+4)) >= 1<<48 {
		panic(oob{})
	}
	om = int64(*(*uint8)(unsafe.Add(a, uint64(cT)+3)))
	on = int64(*(*uint8)(unsafe.Add(a, uint64(cT)+2)))
	eh = oj + eg
	qP = int32(*(*uint16)(unsafe.Add(a, uint64(cT))))
	if guarded && uint64(eh) >= m.MaxMem || !guarded && uint64(eh)|(m.MemSize.Load()-uint64(eh+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(eh))) = uint16(qP)
	jq = base.I64_ctz(jk << (uint(od) % 64))
	cU = i7 - int64(uint64(jq)>>(uint(fV)%64))
	if guarded && uint64(cU) >= m.MaxMem || !guarded && uint64(cU)|(m.MemSize.Load()-uint64(cU+8)) >= 1<<48 {
		panic(oob{})
	}
	oo = *(*int64)(unsafe.Add(a, uint64(cU)))
	jr = jp << (uint(on) % 64)
	cV = k + int64(uint64(jr)>>(uint(l)%64))&n
	if guarded && uint64(cV) >= m.MaxMem || !guarded && uint64(cV)|(m.MemSize.Load()-uint64(cV+4)) >= 1<<48 {
		panic(oob{})
	}
	op = int64(*(*uint8)(unsafe.Add(a, uint64(cV)+3)))
	oq = int64(*(*uint8)(unsafe.Add(a, uint64(cV)+2)))
	ei = eh + om
	qQ = int32(*(*uint16)(unsafe.Add(a, uint64(cV))))
	if guarded && uint64(ei) >= m.MaxMem || !guarded && uint64(ei)|(m.MemSize.Load()-uint64(ei+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(ei))) = uint16(qQ)
	fW = 1
	fX = 7
	js = (oi | fW) << (uint(jm&fX) % 64)
	jt = (ol | fW) << (uint(jo&fX) % 64)
	ju = (oo | fW) << (uint(jq&fX) % 64)
	jv = base.I64_ctz(jr << (uint(oq) % 64))
	cW = i8 - int64(uint64(jv)>>(uint(fV)%64))
	if guarded && uint64(cW) >= m.MaxMem || !guarded && uint64(cW)|(m.MemSize.Load()-uint64(cW+8)) >= 1<<48 {
		panic(oob{})
	}
	or = *(*int64)(unsafe.Add(a, uint64(cW)))
	jw = (or | fW) << (uint(jv&fX) % 64)
	jx = n8 + ec
	jy = ed + oa
	jz = ee + oc
	ha = op + ei
	if uint64(ha) < uint64(dZ+g5*5) {
		g6 = ju
		cv = jx
		cw = ha
		cx = jy
		g7 = jw
		cy = jz
		g8 = jt
		i5 = cQ
		g9 = js
		i6 = cS
		i7 = cU
		i8 = cW
		goto cb
	}
	gY = ju
	fR = jx
	dZ = ha
	fS = jy
	gZ = jw
	fT = jz
	g0 = jt
	d0 = cQ
	g1 = js
	d1 = cS
	d2 = cU
	fU = cW
	goto b2
b0:
	iV = l1
	goto b1
cc:
	*(*int64)(unsafe.Add(a, uint64(b)+96)) = gZ
	*(*int64)(unsafe.Add(a, uint64(b)+88)) = gY
	*(*int64)(unsafe.Add(a, uint64(b)+80)) = g0
	*(*int64)(unsafe.Add(a, uint64(b)+72)) = g1
	*(*int64)(unsafe.Add(a, uint64(b)+64)) = dZ
	*(*int64)(unsafe.Add(a, uint64(b)+56)) = fT
	*(*int64)(unsafe.Add(a, uint64(b)+48)) = fS
	*(*int64)(unsafe.Add(a, uint64(b)+40)) = fR
	*(*int64)(unsafe.Add(a, uint64(b)+32)) = fU
	*(*int64)(unsafe.Add(a, uint64(b)+24)) = d2
	*(*int64)(unsafe.Add(a, uint64(b)+16)) = d1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = d0
	jA = int64(uint64(l1+3) >> 2)
	if guarded {
		if uint64(iE)+uint64(_consts[46]) >= m.MaxMem {
			panic(oob{})
		}
	}
	hb = 0
	hc = l0
cd:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	K = hb << 3
	ej = b + 40 + K
	if !guarded && uint64(ej)|(m.MemSize.Load()-uint64(ej+8)) >= 1<<48 {
		panic(oob{})
	}
	cX = *(*int64)(unsafe.Add(a, uint64(ej)))
	if uint64(iW-hc) < uint64(jA) {
		goto ce
	}
	aQ = hc + jA
cf:
	if uint64(aQ) < uint64(cX) {
		goto o
	}
	ek = 8
	if guarded && uint64(b+ek+K) >= m.MaxMem || !guarded && uint64(b+ek+K)|(m.MemSize.Load()-uint64(b+ek+K+8)) >= 1<<48 {
		panic(oob{})
	}
	L = *(*int64)(unsafe.Add(a, uint64(b+ek+K)))
	if guarded && uint64(K+(b+128)) >= m.MaxMem || !guarded && uint64(K+(b+128))|(m.MemSize.Load()-uint64(K+(b+128)+8)) >= 1<<48 {
		panic(oob{})
	}
	os = *(*int64)(unsafe.Add(a, uint64(K+(b+128))))
	if uint64(L) < uint64(os-ek) {
		goto o
	}
	R = *(*int64)(unsafe.Add(a, uint64(b)+112))
	jB = 8
	hd = R + jB
	if guarded && uint64(K+(b+72)) >= m.MaxMem || !guarded && uint64(K+(b+72))|(m.MemSize.Load()-uint64(K+(b+72)+8)) >= 1<<48 {
		panic(oob{})
	}
	ot = *(*int64)(unsafe.Add(a, uint64(K+(b+72))))
	jC = base.I64_ctz(ot)
	fE = base.I32_wrap_i64(jC)
	if guarded && uint64(L) >= m.MaxMem || !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+8)) >= 1<<48 {
		panic(oob{})
	}
	jD = *(*int64)(unsafe.Add(a, uint64(L)))
	he = aQ - cX
	if uint64(jB) <= uint64(he) {
		goto cg
	}
	if uint64(hd) <= uint64(L) {
		goto ch
	}
	if L == R {
		goto ci
	}
	lC = int32(uint32(fE) >> 3)
	if uint64(L-base.I64_extend_i32_u(lC)) < uint64(R) {
		goto cj
	}
	hI = lC
ck:
	lD = fE - hI<<3
	cY = L - base.I64_extend_i32_u(hI)
cl:
	if guarded && uint64(cY) >= m.MaxMem || !guarded && uint64(cY)|(m.MemSize.Load()-uint64(cY+8)) >= 1<<48 {
		panic(oob{})
	}
	oz = *(*int64)(unsafe.Add(a, uint64(cY)))
	dz = lD
	et = cX
	eu = oz
	hf = cY
	hg = he
N:
	if uint64(hg) < 2 {
		dB = dz
		aT = et
		c2 = eu
		goto q
	}
	hh = aQ - 2
	if 64 < uint32(dz) {
		fG = dz
		cZ = et
		c0 = eu
		goto i
	}
	dA = dz
	aS = et
	jG = eu
	b3 = hf
cm:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(hd) <= uint64(b3) {
		goto cn
	}
	if b3 == R {
		fG = dA
		cZ = aS
		c0 = jG
		goto i
	}
	hJ = int32(uint32(dA) >> 3)
	q2 = base.B2i32(uint64(R) <= uint64(b3-base.I64_extend_i32_u(hJ)))
	if uint64(R) <= uint64(b3-base.I64_extend_i32_u(hJ)) {
		goto co
	}
	hK = base.I32_wrap_i64(b3 - R)
cp:
	lE = hK
	lF = q2
	gy = dA - hK<<3
cq:
	ev = b3 - base.I64_extend_i32_u(lE)
	if guarded && uint64(ev) >= m.MaxMem || !guarded && uint64(ev)|(m.MemSize.Load()-uint64(ev+8)) >= 1<<48 {
		panic(oob{})
	}
	f0 = *(*int64)(unsafe.Add(a, uint64(ev)))
	if uint64(hh) < uint64(aS) {
		goto O
	}
	if lF == 0 {
		goto O
	}
	be = aa + int64(uint64(f0<<(uint(base.I64_extend_i32_u(gy))%64))>>51)&8188
	if guarded && uint64(be) >= m.MaxMem || !guarded && uint64(be)|(m.MemSize.Load()-uint64(be+2)) >= 1<<48 {
		panic(oob{})
	}
	q3 = int32(*(*uint16)(unsafe.Add(a, uint64(be))))
	if guarded && uint64(aS) >= m.MaxMem || !guarded && uint64(aS)|(m.MemSize.Load()-uint64(aS+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(aS))) = uint16(q3)
	if !guarded && uint64(be+3)|(m.MemSize.Load()-uint64(be+3+1)) >= 1<<48 {
		panic(oob{})
	}
	oA = int64(*(*uint8)(unsafe.Add(a, uint64(be+3))))
	jH = aS + oA
	q4 = int32(*(*uint8)(unsafe.Add(a, uint64(be+2))))
	hL = gy + q4
	if 64 < uint32(hL) {
		fG = hL
		cZ = jH
		c0 = f0
		goto i
	}
	dA = hL
	aS = jH
	jG = f0
	b3 = ev
	goto cm
h:
	goto cc
b3:
	g2 = i0
	goto b4
b5:
	g3 = g2
	goto b6
b7:
	g4 = g3
	goto b8
b9:
	g5 = g4
	goto ca
cr:
	hj = l1
	goto bZ
ce:
	aQ = iW
	goto cf
cg:
	dy = fE
	ae = cX
	jE = jD
	a8 = L
cs:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(hd) <= uint64(a8) {
		goto ct
	}
	if a8 == R {
		gx = dy
		es = ae
		fY = jE
		fZ = a8
		goto r
	}
	hF = int32(uint32(dy) >> 3)
	qR = base.B2i32(uint64(R) <= uint64(a8-base.I64_extend_i32_u(hF)))
	if uint64(R) <= uint64(a8-base.I64_extend_i32_u(hF)) {
		goto cu
	}
	hG = base.I32_wrap_i64(a8 - R)
cv:
	lw = hG
	lx = qR
	fF = dy - hG<<3
cw:
	b2 = a8 - base.I64_extend_i32_u(lw)
	if guarded && uint64(b2) >= m.MaxMem || !guarded && uint64(b2)|(m.MemSize.Load()-uint64(b2+8)) >= 1<<48 {
		panic(oob{})
	}
	aR = *(*int64)(unsafe.Add(a, uint64(b2)))
	if uint64(aQ-9) <= uint64(ae) {
		goto cx
	}
	if lx == 0 {
		goto cy
	}
	el = 51
	em = 8188
	a9 = aa + int64(uint64(aR<<(uint(base.I64_extend_i32_u(fF))%64))>>(uint(el)%64))&em
	if guarded && uint64(a9) >= m.MaxMem || !guarded && uint64(a9)|(m.MemSize.Load()-uint64(a9+2)) >= 1<<48 {
		panic(oob{})
	}
	qS = int32(*(*uint16)(unsafe.Add(a, uint64(a9))))
	if guarded && uint64(ae) >= m.MaxMem || !guarded && uint64(ae)|(m.MemSize.Load()-uint64(ae+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(ae))) = uint16(qS)
	r = 3
	if !guarded && uint64(a9+r)|(m.MemSize.Load()-uint64(a9+r+1)) >= 1<<48 {
		panic(oob{})
	}
	ou = int64(*(*uint8)(unsafe.Add(a, uint64(a9+r))))
	en = ae + ou
	eo = 2
	qT = int32(*(*uint8)(unsafe.Add(a, uint64(a9+eo))))
	ly = fF + qT
	ba = aa + int64(uint64(aR<<(uint(base.I64_extend_i32_u(ly))%64))>>(uint(el)%64))&em
	if guarded && uint64(ba) >= m.MaxMem || !guarded && uint64(ba)|(m.MemSize.Load()-uint64(ba+2)) >= 1<<48 {
		panic(oob{})
	}
	qU = int32(*(*uint16)(unsafe.Add(a, uint64(ba))))
	if guarded && uint64(en) >= m.MaxMem || !guarded && uint64(en)|(m.MemSize.Load()-uint64(en+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(en))) = uint16(qU)
	if !guarded && uint64(ba+r)|(m.MemSize.Load()-uint64(ba+r+1)) >= 1<<48 {
		panic(oob{})
	}
	ov = int64(*(*uint8)(unsafe.Add(a, uint64(ba+r))))
	ep = en + ov
	qV = int32(*(*uint8)(unsafe.Add(a, uint64(ba+eo))))
	lz = ly + qV
	bb = aa + int64(uint64(aR<<(uint(base.I64_extend_i32_u(lz))%64))>>(uint(el)%64))&em
	if guarded && uint64(bb) >= m.MaxMem || !guarded && uint64(bb)|(m.MemSize.Load()-uint64(bb+2)) >= 1<<48 {
		panic(oob{})
	}
	qW = int32(*(*uint16)(unsafe.Add(a, uint64(bb))))
	if guarded && uint64(ep) >= m.MaxMem || !guarded && uint64(ep)|(m.MemSize.Load()-uint64(ep+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(ep))) = uint16(qW)
	if !guarded && uint64(bb+r)|(m.MemSize.Load()-uint64(bb+r+1)) >= 1<<48 {
		panic(oob{})
	}
	ow = int64(*(*uint8)(unsafe.Add(a, uint64(bb+r))))
	eq = ep + ow
	qX = int32(*(*uint8)(unsafe.Add(a, uint64(bb+eo))))
	lA = lz + qX
	bc = aa + int64(uint64(aR<<(uint(base.I64_extend_i32_u(lA))%64))>>(uint(el)%64))&em
	if guarded && uint64(bc) >= m.MaxMem || !guarded && uint64(bc)|(m.MemSize.Load()-uint64(bc+2)) >= 1<<48 {
		panic(oob{})
	}
	qY = int32(*(*uint16)(unsafe.Add(a, uint64(bc))))
	if guarded && uint64(eq) >= m.MaxMem || !guarded && uint64(eq)|(m.MemSize.Load()-uint64(eq+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(eq))) = uint16(qY)
	if !guarded && uint64(bc+r)|(m.MemSize.Load()-uint64(bc+r+1)) >= 1<<48 {
		panic(oob{})
	}
	ox = int64(*(*uint8)(unsafe.Add(a, uint64(bc+r))))
	er = eq + ox
	qZ = int32(*(*uint8)(unsafe.Add(a, uint64(bc+eo))))
	lB = lA + qZ
	bd = aa + int64(uint64(aR<<(uint(base.I64_extend_i32_u(lB))%64))>>(uint(el)%64))&em
	if guarded && uint64(bd) >= m.MaxMem || !guarded && uint64(bd)|(m.MemSize.Load()-uint64(bd+2)) >= 1<<48 {
		panic(oob{})
	}
	q0 = int32(*(*uint16)(unsafe.Add(a, uint64(bd))))
	if guarded && uint64(er) >= m.MaxMem || !guarded && uint64(er)|(m.MemSize.Load()-uint64(er+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(er))) = uint16(q0)
	if !guarded && uint64(bd+r)|(m.MemSize.Load()-uint64(bd+r+1)) >= 1<<48 {
		panic(oob{})
	}
	oy = int64(*(*uint8)(unsafe.Add(a, uint64(bd+r))))
	jF = er + oy
	q1 = int32(*(*uint8)(unsafe.Add(a, uint64(bd+eo))))
	hH = lB + q1
	if uint32(hH) <= 64 {
		dy = hH
		ae = jF
		jE = aR
		a8 = b2
		goto cs
	}
	gx = hH
	es = jF
	fY = aR
	fZ = 527552
r:
	dz = gx
	et = es
	eu = fY
	hf = fZ
	hg = aQ - es
	goto N
ct:
	lw = int32(uint32(dy) >> 3)
	lx = 1
	fF = dy & 7
	goto cw
cu:
	hG = hF
	goto cv
cx:
	gx = fF
	es = ae
	fY = aR
	fZ = b2
	goto r
cy:
	gx = fF
	es = ae
	fY = aR
	fZ = b2
	goto r
ch:
	lD = fE & 7
	cY = L - int64(uint64(jC)>>3)
	goto cl
ci:
	dz = fE
	et = cX
	eu = jD
	hf = L
	hg = he
	goto N
cj:
	hI = base.I32_wrap_i64(L - R)
	goto ck
q:
	if uint64(aT) < uint64(aQ) {
		goto cz
	}
	jI = aT
cA:
	oC = *(*int64)(unsafe.Add(a, uint64(ej)))
	jJ = oC + (jI - cX)
	*(*int64)(unsafe.Add(a, uint64(ej))) = jJ
	if jJ != aQ {
		goto o
	}
	jK = hb + 1
	if jK != 4 {
		hb = jK
		hc = aQ
		goto cd
	}
	goto cr
i:
	if uint64(hh) < uint64(cZ) {
		dB = fG
		aT = cZ
		c2 = c0
		goto q
	}
	hM = fG
	c1 = cZ
cB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	af = aa + int64(uint64(c0<<(uint(base.I64_extend_i32_u(hM))%64))>>51)&8188
	if guarded && uint64(af) >= m.MaxMem || !guarded && uint64(af)|(m.MemSize.Load()-uint64(af+2)) >= 1<<48 {
		panic(oob{})
	}
	q5 = int32(*(*uint16)(unsafe.Add(a, uint64(af))))
	if guarded && uint64(c1) >= m.MaxMem || !guarded && uint64(c1)|(m.MemSize.Load()-uint64(c1+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(c1))) = uint16(q5)
	if !guarded && uint64(af+2)|(m.MemSize.Load()-uint64(af+2+1)) >= 1<<48 {
		panic(oob{})
	}
	q6 = int32(*(*uint8)(unsafe.Add(a, uint64(af+2))))
	lG = hM + q6
	if !guarded && uint64(af+3)|(m.MemSize.Load()-uint64(af+3+1)) >= 1<<48 {
		panic(oob{})
	}
	oB = int64(*(*uint8)(unsafe.Add(a, uint64(af+3))))
	hi = c1 + oB
	if uint64(hi) <= uint64(hh) {
		hM = lG
		c1 = hi
		goto cB
	}
	dB = lG
	aT = hi
	c2 = c0
	goto q
cC:
	fG = gy
	cZ = aS
	c0 = f0
	goto i
cn:
	lE = int32(uint32(dA) >> 3)
	lF = 1
	gy = dA & 7
	goto cq
co:
	hK = hJ
	goto cp
O:
	goto cC
cz:
	if guarded && uint64(aa+int64(uint64(c2<<(uint(base.I64_extend_i32_u(dB))%64))>>51)&8188) >= m.MaxMem || !guarded && uint64(aa+int64(uint64(c2<<(uint(base.I64_extend_i32_u(dB))%64))>>51)&8188)|(m.MemSize.Load()-uint64(aa+int64(uint64(c2<<(uint(base.I64_extend_i32_u(dB))%64))>>51)&8188+1)) >= 1<<48 {
		panic(oob{})
	}
	q7 = int32(*(*uint8)(unsafe.Add(a, uint64(aa+int64(uint64(c2<<(uint(base.I64_extend_i32_u(dB))%64))>>51)&8188))))
	if guarded && uint64(aT) >= m.MaxMem || !guarded && uint64(aT)|(m.MemSize.Load()-uint64(aT+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aT))) = uint8(q7)
	jI = aT + 1
	goto cA
ac:
	o = -20
	goto a
ad:
	o = -72
	goto a
ae:
	if guarded && uint64(f-1) >= m.MaxMem || !guarded && uint64(f-1)|(m.MemSize.Load()-uint64(f-1+1)) >= 1<<48 {
		panic(oob{})
	}
	lH = int32(*(*uint8)(unsafe.Add(a, uint64(f-1))))
	if lH == 0 {
		o = -1
		goto a
	}
	ew = f - 8
	if guarded && uint64(ew) >= m.MaxMem || !guarded && uint64(ew)|(m.MemSize.Load()-uint64(ew+8)) >= 1<<48 {
		panic(oob{})
	}
	oD = *(*int64)(unsafe.Add(a, uint64(ew)))
	hl = oD
	hm = ew
	hN = 8 - (base.I32_clz(lH) ^ 31)
	goto ai
v:
	if !guarded && uint64(l2+7)|(m.MemSize.Load()-uint64(l2+7+1)) >= 1<<48 {
		panic(oob{})
	}
	oJ = int64(*(*uint8)(unsafe.Add(a, uint64(l2+7))))
	jU = oJ<<8 + jT
	goto ag
w:
	if !guarded && uint64(l2+8)|(m.MemSize.Load()-uint64(l2+8+1)) >= 1<<48 {
		panic(oob{})
	}
	oI = int64(*(*uint8)(unsafe.Add(a, uint64(l2+8))))
	jT = oI<<16 + jS
	goto v
x:
	if !guarded && uint64(l2+9)|(m.MemSize.Load()-uint64(l2+9+1)) >= 1<<48 {
		panic(oob{})
	}
	oH = int64(*(*uint8)(unsafe.Add(a, uint64(l2+9))))
	jS = oH<<24 + jR
	goto w
y:
	if !guarded && uint64(l2+10)|(m.MemSize.Load()-uint64(l2+10+1)) >= 1<<48 {
		panic(oob{})
	}
	oG = int64(*(*uint8)(unsafe.Add(a, uint64(l2+10))))
	jR = oG<<32 + jQ
	goto x
z:
	if !guarded && uint64(l2+11)|(m.MemSize.Load()-uint64(l2+11+1)) >= 1<<48 {
		panic(oob{})
	}
	oF = int64(*(*uint8)(unsafe.Add(a, uint64(l2+11))))
	jQ = oF<<40 + jP
	goto y
af:
	if !guarded && uint64(l2+12)|(m.MemSize.Load()-uint64(l2+12+1)) >= 1<<48 {
		panic(oob{})
	}
	oE = int64(*(*uint8)(unsafe.Add(a, uint64(l2+12))))
	jP = oE<<48 | b5
	goto z
ah:
	o = -20
	goto a
aj:
	o = -72
	goto a
ak:
	if guarded && uint64(g-1) >= m.MaxMem || !guarded && uint64(g-1)|(m.MemSize.Load()-uint64(g-1+1)) >= 1<<48 {
		panic(oob{})
	}
	lJ = int32(*(*uint8)(unsafe.Add(a, uint64(g-1))))
	if lJ == 0 {
		o = -1
		goto a
	}
	ex = g - 8
	if guarded && uint64(ex) >= m.MaxMem || !guarded && uint64(ex)|(m.MemSize.Load()-uint64(ex+8)) >= 1<<48 {
		panic(oob{})
	}
	oK = *(*int64)(unsafe.Add(a, uint64(ex)))
	hn = oK
	ho = ex
	hO = 8 - (base.I32_clz(lJ) ^ 31)
	goto ao
A:
	if !guarded && uint64(f+1)|(m.MemSize.Load()-uint64(f+1+1)) >= 1<<48 {
		panic(oob{})
	}
	oQ = int64(*(*uint8)(unsafe.Add(a, uint64(f+1))))
	j0 = oQ<<8 + jZ
	goto am
B:
	if !guarded && uint64(f+2)|(m.MemSize.Load()-uint64(f+2+1)) >= 1<<48 {
		panic(oob{})
	}
	oP = int64(*(*uint8)(unsafe.Add(a, uint64(f+2))))
	jZ = oP<<16 + jY
	goto A
C:
	if !guarded && uint64(f+3)|(m.MemSize.Load()-uint64(f+3+1)) >= 1<<48 {
		panic(oob{})
	}
	oO = int64(*(*uint8)(unsafe.Add(a, uint64(f+3))))
	jY = oO<<24 + jX
	goto B
D:
	if !guarded && uint64(f+4)|(m.MemSize.Load()-uint64(f+4+1)) >= 1<<48 {
		panic(oob{})
	}
	oN = int64(*(*uint8)(unsafe.Add(a, uint64(f+4))))
	jX = oN<<32 + jW
	goto C
E:
	if !guarded && uint64(f+5)|(m.MemSize.Load()-uint64(f+5+1)) >= 1<<48 {
		panic(oob{})
	}
	oM = int64(*(*uint8)(unsafe.Add(a, uint64(f+5))))
	jW = oM<<40 + jV
	goto D
al:
	if !guarded && uint64(f+6)|(m.MemSize.Load()-uint64(f+6+1)) >= 1<<48 {
		panic(oob{})
	}
	oL = int64(*(*uint8)(unsafe.Add(a, uint64(f+6))))
	jV = oL<<48 | b6
	goto E
an:
	o = -20
	goto a
ap:
	if guarded && uint64(i-1) >= m.MaxMem || !guarded && uint64(i-1)|(m.MemSize.Load()-uint64(i-1+1)) >= 1<<48 {
		panic(oob{})
	}
	lL = int32(*(*uint8)(unsafe.Add(a, uint64(i-1))))
	if lL == 0 {
		o = -1
		goto a
	}
	ey = i - 8
	if guarded && uint64(ey) >= m.MaxMem || !guarded && uint64(ey)|(m.MemSize.Load()-uint64(ey+8)) >= 1<<48 {
		panic(oob{})
	}
	oR = *(*int64)(unsafe.Add(a, uint64(ey)))
	hp = oR
	hq = ey
	hP = 8 - (base.I32_clz(lL) ^ 31)
	goto at
F:
	if !guarded && uint64(g+1)|(m.MemSize.Load()-uint64(g+1+1)) >= 1<<48 {
		panic(oob{})
	}
	oX = int64(*(*uint8)(unsafe.Add(a, uint64(g+1))))
	j6 = oX<<8 + j5
	goto ar
G:
	if !guarded && uint64(g+2)|(m.MemSize.Load()-uint64(g+2+1)) >= 1<<48 {
		panic(oob{})
	}
	oW = int64(*(*uint8)(unsafe.Add(a, uint64(g+2))))
	j5 = oW<<16 + j4
	goto F
H:
	if !guarded && uint64(g+3)|(m.MemSize.Load()-uint64(g+3+1)) >= 1<<48 {
		panic(oob{})
	}
	oV = int64(*(*uint8)(unsafe.Add(a, uint64(g+3))))
	j4 = oV<<24 + j3
	goto G
I:
	if !guarded && uint64(g+4)|(m.MemSize.Load()-uint64(g+4+1)) >= 1<<48 {
		panic(oob{})
	}
	oU = int64(*(*uint8)(unsafe.Add(a, uint64(g+4))))
	j3 = oU<<32 + j2
	goto H
J:
	if !guarded && uint64(g+5)|(m.MemSize.Load()-uint64(g+5+1)) >= 1<<48 {
		panic(oob{})
	}
	oT = int64(*(*uint8)(unsafe.Add(a, uint64(g+5))))
	j2 = oT<<40 + j1
	goto I
aq:
	if !guarded && uint64(g+6)|(m.MemSize.Load()-uint64(g+6+1)) >= 1<<48 {
		panic(oob{})
	}
	oS = int64(*(*uint8)(unsafe.Add(a, uint64(g+6))))
	j1 = oS<<48 | b7
	goto J
as:
	o = -20
	goto a
au:
	ez = 0
	*(*int64)(unsafe.Add(a, uint64(N)+32)) = ez
	*(*int64)(unsafe.Add(a, uint64(N)+24)) = ez
	*(*int64)(unsafe.Add(a, uint64(N)+16)) = ez
	*(*int64)(unsafe.Add(a, uint64(N)+8)) = ez
	*(*int64)(unsafe.Add(a, uint64(N))) = ez
	c3 = -72
	goto g
av:
	eA = i + ac
	eB = eA - 8
	*(*int64)(unsafe.Add(a, uint64(b+24))) = eB
	if guarded && uint64(eB) >= m.MaxMem || !guarded && uint64(eB)|(m.MemSize.Load()-uint64(eB+8)) >= 1<<48 {
		panic(oob{})
	}
	oY = *(*int64)(unsafe.Add(a, uint64(eB)))
	*(*int64)(unsafe.Add(a, uint64(N))) = oY
	if guarded && uint64(eA-1) >= m.MaxMem || !guarded && uint64(eA-1)|(m.MemSize.Load()-uint64(eA-1+1)) >= 1<<48 {
		panic(oob{})
	}
	lN = int32(*(*uint8)(unsafe.Add(a, uint64(eA-1))))
	if lN == 0 {
		*(*int32)(unsafe.Add(a, uint64(b+16))) = 0
		c3 = -1
		goto g
	}
	*(*int32)(unsafe.Add(a, uint64(b+16))) = 8 - (base.I32_clz(lN) ^ 31)
	c3 = ac
	goto g
aw:
	switch base.I32_wrap_i64(j8) - 1 {
	case 0:
		kg = b8
		goto P
	case 1:
		ke = b8
		goto Q
	case 2:
		kc = b8
		goto R
	case 3:
		ka = b8
		goto S
	case 4:
		goto cD
	default:
		ki = b8
	}
cE:
	if !guarded && uint64(i+1)|(m.MemSize.Load()-uint64(i+1+1)) >= 1<<48 {
		panic(oob{})
	}
	o4 = int64(*(*uint8)(unsafe.Add(a, uint64(i+1))))
	*(*int64)(unsafe.Add(a, uint64(N))) = o4<<8 + ki
	goto ax
P:
	if !guarded && uint64(i+2)|(m.MemSize.Load()-uint64(i+2+1)) >= 1<<48 {
		panic(oob{})
	}
	o3 = int64(*(*uint8)(unsafe.Add(a, uint64(i+2))))
	kh = o3<<16 + kg
	*(*int64)(unsafe.Add(a, uint64(N))) = kh
	ki = kh
	goto cE
Q:
	if !guarded && uint64(i+3)|(m.MemSize.Load()-uint64(i+3+1)) >= 1<<48 {
		panic(oob{})
	}
	o2 = int64(*(*uint8)(unsafe.Add(a, uint64(i+3))))
	kf = o2<<24 + ke
	*(*int64)(unsafe.Add(a, uint64(N))) = kf
	kg = kf
	goto P
R:
	if !guarded && uint64(i+4)|(m.MemSize.Load()-uint64(i+4+1)) >= 1<<48 {
		panic(oob{})
	}
	o1 = int64(*(*uint8)(unsafe.Add(a, uint64(i+4))))
	kd = o1<<32 + kc
	*(*int64)(unsafe.Add(a, uint64(N))) = kd
	ke = kd
	goto Q
S:
	if !guarded && uint64(i+5)|(m.MemSize.Load()-uint64(i+5+1)) >= 1<<48 {
		panic(oob{})
	}
	o0 = int64(*(*uint8)(unsafe.Add(a, uint64(i+5))))
	kb = o0<<40 + ka
	*(*int64)(unsafe.Add(a, uint64(N))) = kb
	kc = kb
	goto R
cD:
	if !guarded && uint64(i+6)|(m.MemSize.Load()-uint64(i+6+1)) >= 1<<48 {
		panic(oob{})
	}
	oZ = int64(*(*uint8)(unsafe.Add(a, uint64(i+6))))
	j9 = oZ<<48 | b8
	*(*int64)(unsafe.Add(a, uint64(N))) = j9
	ka = j9
	goto S
ay:
	*(*int32)(unsafe.Add(a, uint64(b+16))) = 0
	c3 = -20
	goto g
K:
	S = l0
	A = hN
	B = hO
	C = hP
	T = ag
	bf = hl
	ad = ab
	ay = hm
	bg = hp
	bh = hn
	U = ah
	az = ho
	aA = hq
	goto L
aA:
	l7 = 3
	f7 = c6
	f8 = f3
	gA = hU
	goto aB
aC:
	l8 = 3
	f9 = c9
	ga = f5
	gB = hV
	goto aD
aE:
	l9 = 3
	gb = c8
	gc = f6
	gC = hW
	goto aF
aG:
	mb = gz
	kk = db
	kl = f4
	mc = 3
	goto aH
aI:
	o = -20
	goto a
aJ:
	o = -20
	goto a
cF:
	kp = 527552
	if 64 < uint32(A) {
		t = S
		D = A
		O = kp
		H = bf
		goto b
	}
	eZ = base.I64_extend_i32_u((0 - p) & 63)
	aV = S
	dD = A
	kq = bf
	cb = ay
cG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(eC) <= uint64(cb) {
		goto cH
	}
	if cb == j {
		goto cI
	}
	h1 = int32(uint32(dD) >> 3)
	rP = base.B2i32(uint64(j) <= uint64(cb-base.I64_extend_i32_u(h1)))
	if uint64(j) <= uint64(cb-base.I64_extend_i32_u(h1)) {
		goto cJ
	}
	h2 = base.I32_wrap_i64(cb - j)
cK:
	mj = h2
	mk = rP
	gF = dD - h2<<3
cL:
	de = cb - base.I64_extend_i32_u(mj)
	if guarded && uint64(de) >= m.MaxMem || !guarded && uint64(de)|(m.MemSize.Load()-uint64(de+8)) >= 1<<48 {
		panic(oob{})
	}
	bn = *(*int64)(unsafe.Add(a, uint64(de)))
	if uint64(ag-9) <= uint64(aV) {
		goto T
	}
	if mk == 0 {
		goto T
	}
	aB = 2
	bo = d + int64(uint64(bn<<(uint(base.I64_extend_i32_u(gF))%64))>>(uint(eZ)%64))<<(uint(aB)%64)
	if guarded && uint64(bo) >= m.MaxMem || !guarded && uint64(bo)|(m.MemSize.Load()-uint64(bo+2)) >= 1<<48 {
		panic(oob{})
	}
	rQ = int32(*(*uint16)(unsafe.Add(a, uint64(bo))))
	if guarded && uint64(aV) >= m.MaxMem || !guarded && uint64(aV)|(m.MemSize.Load()-uint64(aV+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(aV))) = uint16(rQ)
	s = 3
	if !guarded && uint64(bo+s)|(m.MemSize.Load()-uint64(bo+s+1)) >= 1<<48 {
		panic(oob{})
	}
	px = int64(*(*uint8)(unsafe.Add(a, uint64(bo+s))))
	e0 = aV + px
	rR = int32(*(*uint8)(unsafe.Add(a, uint64(bo+aB))))
	ml = gF + rR
	bp = d + int64(uint64(bn<<(uint(base.I64_extend_i32_u(ml))%64))>>(uint(eZ)%64))<<(uint(aB)%64)
	if guarded && uint64(bp) >= m.MaxMem || !guarded && uint64(bp)|(m.MemSize.Load()-uint64(bp+2)) >= 1<<48 {
		panic(oob{})
	}
	rS = int32(*(*uint16)(unsafe.Add(a, uint64(bp))))
	if guarded && uint64(e0) >= m.MaxMem || !guarded && uint64(e0)|(m.MemSize.Load()-uint64(e0+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e0))) = uint16(rS)
	if !guarded && uint64(bp+s)|(m.MemSize.Load()-uint64(bp+s+1)) >= 1<<48 {
		panic(oob{})
	}
	py = int64(*(*uint8)(unsafe.Add(a, uint64(bp+s))))
	e1 = e0 + py
	rT = int32(*(*uint8)(unsafe.Add(a, uint64(bp+aB))))
	mm = ml + rT
	bq = d + int64(uint64(bn<<(uint(base.I64_extend_i32_u(mm))%64))>>(uint(eZ)%64))<<(uint(aB)%64)
	if guarded && uint64(bq) >= m.MaxMem || !guarded && uint64(bq)|(m.MemSize.Load()-uint64(bq+2)) >= 1<<48 {
		panic(oob{})
	}
	rU = int32(*(*uint16)(unsafe.Add(a, uint64(bq))))
	if guarded && uint64(e1) >= m.MaxMem || !guarded && uint64(e1)|(m.MemSize.Load()-uint64(e1+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e1))) = uint16(rU)
	if !guarded && uint64(bq+s)|(m.MemSize.Load()-uint64(bq+s+1)) >= 1<<48 {
		panic(oob{})
	}
	pz = int64(*(*uint8)(unsafe.Add(a, uint64(bq+s))))
	e2 = e1 + pz
	rV = int32(*(*uint8)(unsafe.Add(a, uint64(bq+aB))))
	mn = mm + rV
	br = d + int64(uint64(bn<<(uint(base.I64_extend_i32_u(mn))%64))>>(uint(eZ)%64))<<(uint(aB)%64)
	if guarded && uint64(br) >= m.MaxMem || !guarded && uint64(br)|(m.MemSize.Load()-uint64(br+2)) >= 1<<48 {
		panic(oob{})
	}
	rW = int32(*(*uint16)(unsafe.Add(a, uint64(br))))
	if guarded && uint64(e2) >= m.MaxMem || !guarded && uint64(e2)|(m.MemSize.Load()-uint64(e2+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e2))) = uint16(rW)
	if !guarded && uint64(br+s)|(m.MemSize.Load()-uint64(br+s+1)) >= 1<<48 {
		panic(oob{})
	}
	pA = int64(*(*uint8)(unsafe.Add(a, uint64(br+s))))
	e3 = e2 + pA
	rX = int32(*(*uint8)(unsafe.Add(a, uint64(br+aB))))
	mo = mn + rX
	bs = d + int64(uint64(bn<<(uint(base.I64_extend_i32_u(mo))%64))>>(uint(eZ)%64))<<(uint(aB)%64)
	if guarded && uint64(bs) >= m.MaxMem || !guarded && uint64(bs)|(m.MemSize.Load()-uint64(bs+2)) >= 1<<48 {
		panic(oob{})
	}
	rY = int32(*(*uint16)(unsafe.Add(a, uint64(bs))))
	if guarded && uint64(e3) >= m.MaxMem || !guarded && uint64(e3)|(m.MemSize.Load()-uint64(e3+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e3))) = uint16(rY)
	if !guarded && uint64(bs+s)|(m.MemSize.Load()-uint64(bs+s+1)) >= 1<<48 {
		panic(oob{})
	}
	pB = int64(*(*uint8)(unsafe.Add(a, uint64(bs+s))))
	kr = e3 + pB
	rZ = int32(*(*uint8)(unsafe.Add(a, uint64(bs+aB))))
	h3 = mo + rZ
	if uint32(h3) <= 64 {
		aV = kr
		dD = h3
		kq = bn
		cb = de
		goto cG
	}
	t = kr
	D = h3
	O = kp
	H = bn
	goto b
U:
	t = aU
	D = gE
	O = dd
	H = ca
	goto b
aK:
	if uint32(gD) < 12 {
		goto cF
	}
	km = 527552
	if 64 < uint32(A) {
		t = S
		D = A
		O = km
		H = bf
		goto b
	}
	ge = base.I64_extend_i32_u((0 - p) & 63)
	aU = S
	dC = A
	kn = bf
	b9 = ay
cM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(eC) <= uint64(b9) {
		goto cN
	}
	if b9 == j {
		goto cO
	}
	hX = int32(uint32(dC) >> 3)
	rG = base.B2i32(uint64(j) <= uint64(b9-base.I64_extend_i32_u(hX)))
	if uint64(j) <= uint64(b9-base.I64_extend_i32_u(hX)) {
		goto cP
	}
	hY = base.I32_wrap_i64(b9 - j)
cQ:
	md = hY
	me = rG
	gE = dC - hY<<3
cR:
	dd = b9 - base.I64_extend_i32_u(md)
	if guarded && uint64(dd) >= m.MaxMem || !guarded && uint64(dd)|(m.MemSize.Load()-uint64(dd+8)) >= 1<<48 {
		panic(oob{})
	}
	ca = *(*int64)(unsafe.Add(a, uint64(dd)))
	if uint64(ag-7) <= uint64(aU) {
		goto U
	}
	if me == 0 {
		goto U
	}
	bi = 2
	bj = d + int64(uint64(ca<<(uint(base.I64_extend_i32_u(gE))%64))>>(uint(ge)%64))<<(uint(bi)%64)
	if guarded && uint64(bj) >= m.MaxMem || !guarded && uint64(bj)|(m.MemSize.Load()-uint64(bj+2)) >= 1<<48 {
		panic(oob{})
	}
	rH = int32(*(*uint16)(unsafe.Add(a, uint64(bj))))
	if guarded && uint64(aU) >= m.MaxMem || !guarded && uint64(aU)|(m.MemSize.Load()-uint64(aU+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(aU))) = uint16(rH)
	V = 3
	if !guarded && uint64(bj+V)|(m.MemSize.Load()-uint64(bj+V+1)) >= 1<<48 {
		panic(oob{})
	}
	pr = int64(*(*uint8)(unsafe.Add(a, uint64(bj+V))))
	eU = aU + pr
	rI = int32(*(*uint8)(unsafe.Add(a, uint64(bj+bi))))
	mf = gE + rI
	bk = d + int64(uint64(ca<<(uint(base.I64_extend_i32_u(mf))%64))>>(uint(ge)%64))<<(uint(bi)%64)
	if guarded && uint64(bk) >= m.MaxMem || !guarded && uint64(bk)|(m.MemSize.Load()-uint64(bk+2)) >= 1<<48 {
		panic(oob{})
	}
	rJ = int32(*(*uint16)(unsafe.Add(a, uint64(bk))))
	if guarded && uint64(eU) >= m.MaxMem || !guarded && uint64(eU)|(m.MemSize.Load()-uint64(eU+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(eU))) = uint16(rJ)
	if !guarded && uint64(bk+V)|(m.MemSize.Load()-uint64(bk+V+1)) >= 1<<48 {
		panic(oob{})
	}
	ps = int64(*(*uint8)(unsafe.Add(a, uint64(bk+V))))
	eV = eU + ps
	rK = int32(*(*uint8)(unsafe.Add(a, uint64(bk+bi))))
	mg = mf + rK
	bl = d + int64(uint64(ca<<(uint(base.I64_extend_i32_u(mg))%64))>>(uint(ge)%64))<<(uint(bi)%64)
	if guarded && uint64(bl) >= m.MaxMem || !guarded && uint64(bl)|(m.MemSize.Load()-uint64(bl+2)) >= 1<<48 {
		panic(oob{})
	}
	rL = int32(*(*uint16)(unsafe.Add(a, uint64(bl))))
	if guarded && uint64(eV) >= m.MaxMem || !guarded && uint64(eV)|(m.MemSize.Load()-uint64(eV+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(eV))) = uint16(rL)
	if !guarded && uint64(bl+V)|(m.MemSize.Load()-uint64(bl+V+1)) >= 1<<48 {
		panic(oob{})
	}
	pt = int64(*(*uint8)(unsafe.Add(a, uint64(bl+V))))
	eW = eV + pt
	rM = int32(*(*uint8)(unsafe.Add(a, uint64(bl+bi))))
	mh = mg + rM
	bm = d + int64(uint64(ca<<(uint(base.I64_extend_i32_u(mh))%64))>>(uint(ge)%64))<<(uint(bi)%64)
	if guarded && uint64(bm) >= m.MaxMem || !guarded && uint64(bm)|(m.MemSize.Load()-uint64(bm+2)) >= 1<<48 {
		panic(oob{})
	}
	rN = int32(*(*uint16)(unsafe.Add(a, uint64(bm))))
	if guarded && uint64(eW) >= m.MaxMem || !guarded && uint64(eW)|(m.MemSize.Load()-uint64(eW+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(eW))) = uint16(rN)
	if !guarded && uint64(bm+V)|(m.MemSize.Load()-uint64(bm+V+1)) >= 1<<48 {
		panic(oob{})
	}
	pu = int64(*(*uint8)(unsafe.Add(a, uint64(bm+V))))
	ko = eW + pu
	rO = int32(*(*uint8)(unsafe.Add(a, uint64(bm+bi))))
	hZ = mh + rO
	if uint32(hZ) <= 64 {
		aU = ko
		dC = hZ
		kn = ca
		b9 = dd
		goto cM
	}
	t = ko
	D = hZ
	O = km
	H = ca
	goto b
cN:
	md = int32(uint32(dC) >> 3)
	me = 1
	gE = dC & 7
	goto cR
cO:
	t = aU
	D = dC
	O = j
	H = kn
	goto b
cP:
	hY = hX
	goto cQ
aL:
	t = S
	D = A
	O = 527552
	H = bf
	goto b
aM:
	eX = ay - base.I64_extend_i32_u(int32(uint32(A)>>3))
	if guarded && uint64(eX) >= m.MaxMem || !guarded && uint64(eX)|(m.MemSize.Load()-uint64(eX+8)) >= 1<<48 {
		panic(oob{})
	}
	pv = *(*int64)(unsafe.Add(a, uint64(eX)))
	t = S
	D = A & 7
	O = eX
	H = pv
	goto b
aN:
	t = S
	D = A
	O = j
	H = bf
	goto b
aO:
	h0 = base.I32_wrap_i64(ay - j)
	goto aP
cS:
	t = aV
	D = gF
	O = de
	H = bn
	goto b
cH:
	mj = int32(uint32(dD) >> 3)
	mk = 1
	gF = dD & 7
	goto cL
cI:
	t = aV
	D = dD
	O = j
	H = kq
	goto b
cJ:
	h2 = h1
	goto cK
T:
	goto cS
aQ:
	hw = ag - 2
	ks = base.I64_extend_i32_u((0 - p) & 63)
	kt = 527552
	if 64 < uint32(D) {
		dg = t
		fK = D
		e4 = H
		gg = kt
		goto s
	}
	aW = t
	dE = D
	cc = O
	ku = H
cT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(eC) <= uint64(cc) {
		goto cU
	}
	if cc == j {
		goto cV
	}
	h4 = int32(uint32(dE) >> 3)
	r0 = base.B2i32(uint64(j) <= uint64(cc-base.I64_extend_i32_u(h4)))
	if uint64(j) <= uint64(cc-base.I64_extend_i32_u(h4)) {
		goto cW
	}
	h5 = base.I32_wrap_i64(cc - j)
cX:
	mp = h5
	mq = r0
	gG = dE - h5<<3
cY:
	df = cc - base.I64_extend_i32_u(mp)
	if guarded && uint64(df) >= m.MaxMem || !guarded && uint64(df)|(m.MemSize.Load()-uint64(df+8)) >= 1<<48 {
		panic(oob{})
	}
	gf = *(*int64)(unsafe.Add(a, uint64(df)))
	if mq != 0 {
		goto cZ
	}
	mr = 0
c0:
	if mr == 0 {
		goto c1
	}
	kv = 2
	bt = d + int64(uint64(gf<<(uint(base.I64_extend_i32_u(gG))%64))>>(uint(ks)%64))<<(uint(kv)%64)
	if guarded && uint64(bt) >= m.MaxMem || !guarded && uint64(bt)|(m.MemSize.Load()-uint64(bt+2)) >= 1<<48 {
		panic(oob{})
	}
	r1 = int32(*(*uint16)(unsafe.Add(a, uint64(bt))))
	if guarded && uint64(aW) >= m.MaxMem || !guarded && uint64(aW)|(m.MemSize.Load()-uint64(aW+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(aW))) = uint16(r1)
	if !guarded && uint64(bt+3)|(m.MemSize.Load()-uint64(bt+3+1)) >= 1<<48 {
		panic(oob{})
	}
	pC = int64(*(*uint8)(unsafe.Add(a, uint64(bt+3))))
	kw = aW + pC
	r2 = int32(*(*uint8)(unsafe.Add(a, uint64(bt+kv))))
	h6 = gG + r2
	if uint32(h6) <= 64 {
		aW = kw
		dE = h6
		cc = df
		ku = gf
		goto cT
	}
	dg = kw
	fK = h6
	e4 = gf
	gg = kt
s:
	if uint64(dg) <= uint64(hw) {
		goto c2
	}
	kx = dg
	mt = fK
c3:
	di = kx
	cp = mt
	ky = gg
	kz = e4
	goto aR
cU:
	mp = int32(uint32(dE) >> 3)
	mq = 1
	gG = dE & 7
	goto cY
cV:
	dg = aW
	fK = dE
	e4 = ku
	gg = j
	goto s
cW:
	h5 = h4
	goto cX
cZ:
	mr = base.B2i32(uint64(aW) <= uint64(hw))
	goto c0
c1:
	dg = aW
	fK = gG
	e4 = gf
	gg = df
	goto s
c2:
	dh = dg
	h7 = fK
c4:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gh = 2
	aC = d + int64(uint64(e4<<(uint(base.I64_extend_i32_u(h7))%64))>>(uint(ks)%64))<<(uint(gh)%64)
	if guarded && uint64(aC) >= m.MaxMem || !guarded && uint64(aC)|(m.MemSize.Load()-uint64(aC+2)) >= 1<<48 {
		panic(oob{})
	}
	r3 = int32(*(*uint16)(unsafe.Add(a, uint64(aC))))
	if guarded && uint64(dh) >= m.MaxMem || !guarded && uint64(dh)|(m.MemSize.Load()-uint64(dh+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(dh))) = uint16(r3)
	if !guarded && uint64(aC+gh)|(m.MemSize.Load()-uint64(aC+gh+1)) >= 1<<48 {
		panic(oob{})
	}
	r4 = int32(*(*uint8)(unsafe.Add(a, uint64(aC+gh))))
	ms = h7 + r4
	if !guarded && uint64(aC+3)|(m.MemSize.Load()-uint64(aC+3+1)) >= 1<<48 {
		panic(oob{})
	}
	pD = int64(*(*uint8)(unsafe.Add(a, uint64(aC+3))))
	hx = dh + pD
	if uint64(hx) <= uint64(hw) {
		dh = hx
		h7 = ms
		goto c4
	}
	kx = hx
	mt = ms
	goto c3
aS:
	r7 = int32(*(*uint8)(unsafe.Add(a, uint64(aX+2))))
	gH = cp + r7
	goto j
aT:
	mw = mu
	goto aU
c5:
	kD = 527552
	if 64 < uint32(B) {
		E = B
		v = T
		P = kD
		I = bh
		goto c
	}
	fa = base.I64_extend_i32_u((0 - p) & 63)
	dG = B
	aZ = T
	kE = bh
	cf = az
c6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(eD) <= uint64(cf) {
		goto c7
	}
	if f == cf {
		goto c8
	}
	ic = int32(uint32(dG) >> 3)
	si = base.B2i32(uint64(f) <= uint64(cf-base.I64_extend_i32_u(ic)))
	if uint64(f) <= uint64(cf-base.I64_extend_i32_u(ic)) {
		goto c9
	}
	id = base.I32_wrap_i64(cf - f)
da:
	mD = id
	mE = si
	gJ = dG - id<<3
db:
	dk = cf - base.I64_extend_i32_u(mD)
	if guarded && uint64(dk) >= m.MaxMem || !guarded && uint64(dk)|(m.MemSize.Load()-uint64(dk+8)) >= 1<<48 {
		panic(oob{})
	}
	bz = *(*int64)(unsafe.Add(a, uint64(dk)))
	if uint64(ah-9) <= uint64(aZ) {
		goto V
	}
	if mE == 0 {
		goto V
	}
	aD = 2
	bA = d + int64(uint64(bz<<(uint(base.I64_extend_i32_u(gJ))%64))>>(uint(fa)%64))<<(uint(aD)%64)
	if guarded && uint64(bA) >= m.MaxMem || !guarded && uint64(bA)|(m.MemSize.Load()-uint64(bA+2)) >= 1<<48 {
		panic(oob{})
	}
	sj = int32(*(*uint16)(unsafe.Add(a, uint64(bA))))
	if guarded && uint64(aZ) >= m.MaxMem || !guarded && uint64(aZ)|(m.MemSize.Load()-uint64(aZ+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(aZ))) = uint16(sj)
	u = 3
	if !guarded && uint64(bA+u)|(m.MemSize.Load()-uint64(bA+u+1)) >= 1<<48 {
		panic(oob{})
	}
	pK = int64(*(*uint8)(unsafe.Add(a, uint64(bA+u))))
	fb = aZ + pK
	sk = int32(*(*uint8)(unsafe.Add(a, uint64(bA+aD))))
	mF = gJ + sk
	bB = d + int64(uint64(bz<<(uint(base.I64_extend_i32_u(mF))%64))>>(uint(fa)%64))<<(uint(aD)%64)
	if guarded && uint64(bB) >= m.MaxMem || !guarded && uint64(bB)|(m.MemSize.Load()-uint64(bB+2)) >= 1<<48 {
		panic(oob{})
	}
	sl = int32(*(*uint16)(unsafe.Add(a, uint64(bB))))
	if guarded && uint64(fb) >= m.MaxMem || !guarded && uint64(fb)|(m.MemSize.Load()-uint64(fb+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(fb))) = uint16(sl)
	if !guarded && uint64(bB+u)|(m.MemSize.Load()-uint64(bB+u+1)) >= 1<<48 {
		panic(oob{})
	}
	pL = int64(*(*uint8)(unsafe.Add(a, uint64(bB+u))))
	fc = fb + pL
	sm = int32(*(*uint8)(unsafe.Add(a, uint64(bB+aD))))
	mG = mF + sm
	bC = d + int64(uint64(bz<<(uint(base.I64_extend_i32_u(mG))%64))>>(uint(fa)%64))<<(uint(aD)%64)
	if guarded && uint64(bC) >= m.MaxMem || !guarded && uint64(bC)|(m.MemSize.Load()-uint64(bC+2)) >= 1<<48 {
		panic(oob{})
	}
	sn = int32(*(*uint16)(unsafe.Add(a, uint64(bC))))
	if guarded && uint64(fc) >= m.MaxMem || !guarded && uint64(fc)|(m.MemSize.Load()-uint64(fc+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(fc))) = uint16(sn)
	if !guarded && uint64(bC+u)|(m.MemSize.Load()-uint64(bC+u+1)) >= 1<<48 {
		panic(oob{})
	}
	pM = int64(*(*uint8)(unsafe.Add(a, uint64(bC+u))))
	fd = fc + pM
	so = int32(*(*uint8)(unsafe.Add(a, uint64(bC+aD))))
	mH = mG + so
	bD = d + int64(uint64(bz<<(uint(base.I64_extend_i32_u(mH))%64))>>(uint(fa)%64))<<(uint(aD)%64)
	if guarded && uint64(bD) >= m.MaxMem || !guarded && uint64(bD)|(m.MemSize.Load()-uint64(bD+2)) >= 1<<48 {
		panic(oob{})
	}
	sp = int32(*(*uint16)(unsafe.Add(a, uint64(bD))))
	if guarded && uint64(fd) >= m.MaxMem || !guarded && uint64(fd)|(m.MemSize.Load()-uint64(fd+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(fd))) = uint16(sp)
	if !guarded && uint64(bD+u)|(m.MemSize.Load()-uint64(bD+u+1)) >= 1<<48 {
		panic(oob{})
	}
	pN = int64(*(*uint8)(unsafe.Add(a, uint64(bD+u))))
	fe = fd + pN
	sq = int32(*(*uint8)(unsafe.Add(a, uint64(bD+aD))))
	mI = mH + sq
	bE = d + int64(uint64(bz<<(uint(base.I64_extend_i32_u(mI))%64))>>(uint(fa)%64))<<(uint(aD)%64)
	if guarded && uint64(bE) >= m.MaxMem || !guarded && uint64(bE)|(m.MemSize.Load()-uint64(bE+2)) >= 1<<48 {
		panic(oob{})
	}
	sr = int32(*(*uint16)(unsafe.Add(a, uint64(bE))))
	if guarded && uint64(fe) >= m.MaxMem || !guarded && uint64(fe)|(m.MemSize.Load()-uint64(fe+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(fe))) = uint16(sr)
	if !guarded && uint64(bE+u)|(m.MemSize.Load()-uint64(bE+u+1)) >= 1<<48 {
		panic(oob{})
	}
	pO = int64(*(*uint8)(unsafe.Add(a, uint64(bE+u))))
	kF = fe + pO
	ss = int32(*(*uint8)(unsafe.Add(a, uint64(bE+aD))))
	ie = mI + ss
	if uint32(ie) <= 64 {
		dG = ie
		aZ = kF
		kE = bz
		cf = dk
		goto c6
	}
	E = ie
	v = kF
	P = kD
	I = bz
	goto c
W:
	E = gI
	v = aY
	P = dj
	I = ce
	goto c
aV:
	if uint32(gD) < 12 {
		goto c5
	}
	kA = 527552
	if 64 < uint32(B) {
		E = B
		v = T
		P = kA
		I = bh
		goto c
	}
	gi = base.I64_extend_i32_u((0 - p) & 63)
	dF = B
	aY = T
	kB = bh
	cd = az
dc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(eD) <= uint64(cd) {
		goto dd
	}
	if f == cd {
		goto de
	}
	h8 = int32(uint32(dF) >> 3)
	r9 = base.B2i32(uint64(f) <= uint64(cd-base.I64_extend_i32_u(h8)))
	if uint64(f) <= uint64(cd-base.I64_extend_i32_u(h8)) {
		goto df
	}
	h9 = base.I32_wrap_i64(cd - f)
dg:
	mx = h9
	my = r9
	gI = dF - h9<<3
dh:
	dj = cd - base.I64_extend_i32_u(mx)
	if guarded && uint64(dj) >= m.MaxMem || !guarded && uint64(dj)|(m.MemSize.Load()-uint64(dj+8)) >= 1<<48 {
		panic(oob{})
	}
	ce = *(*int64)(unsafe.Add(a, uint64(dj)))
	if uint64(ah-7) <= uint64(aY) {
		goto W
	}
	if my == 0 {
		goto W
	}
	bu = 2
	bv = d + int64(uint64(ce<<(uint(base.I64_extend_i32_u(gI))%64))>>(uint(gi)%64))<<(uint(bu)%64)
	if guarded && uint64(bv) >= m.MaxMem || !guarded && uint64(bv)|(m.MemSize.Load()-uint64(bv+2)) >= 1<<48 {
		panic(oob{})
	}
	sa = int32(*(*uint16)(unsafe.Add(a, uint64(bv))))
	if guarded && uint64(aY) >= m.MaxMem || !guarded && uint64(aY)|(m.MemSize.Load()-uint64(aY+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(aY))) = uint16(sa)
	W = 3
	if !guarded && uint64(bv+W)|(m.MemSize.Load()-uint64(bv+W+1)) >= 1<<48 {
		panic(oob{})
	}
	pE = int64(*(*uint8)(unsafe.Add(a, uint64(bv+W))))
	e5 = aY + pE
	sb = int32(*(*uint8)(unsafe.Add(a, uint64(bv+bu))))
	mz = gI + sb
	bw = d + int64(uint64(ce<<(uint(base.I64_extend_i32_u(mz))%64))>>(uint(gi)%64))<<(uint(bu)%64)
	if guarded && uint64(bw) >= m.MaxMem || !guarded && uint64(bw)|(m.MemSize.Load()-uint64(bw+2)) >= 1<<48 {
		panic(oob{})
	}
	sc = int32(*(*uint16)(unsafe.Add(a, uint64(bw))))
	if guarded && uint64(e5) >= m.MaxMem || !guarded && uint64(e5)|(m.MemSize.Load()-uint64(e5+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e5))) = uint16(sc)
	if !guarded && uint64(bw+W)|(m.MemSize.Load()-uint64(bw+W+1)) >= 1<<48 {
		panic(oob{})
	}
	pF = int64(*(*uint8)(unsafe.Add(a, uint64(bw+W))))
	e6 = e5 + pF
	sd = int32(*(*uint8)(unsafe.Add(a, uint64(bw+bu))))
	mA = mz + sd
	bx = d + int64(uint64(ce<<(uint(base.I64_extend_i32_u(mA))%64))>>(uint(gi)%64))<<(uint(bu)%64)
	if guarded && uint64(bx) >= m.MaxMem || !guarded && uint64(bx)|(m.MemSize.Load()-uint64(bx+2)) >= 1<<48 {
		panic(oob{})
	}
	se = int32(*(*uint16)(unsafe.Add(a, uint64(bx))))
	if guarded && uint64(e6) >= m.MaxMem || !guarded && uint64(e6)|(m.MemSize.Load()-uint64(e6+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e6))) = uint16(se)
	if !guarded && uint64(bx+W)|(m.MemSize.Load()-uint64(bx+W+1)) >= 1<<48 {
		panic(oob{})
	}
	pG = int64(*(*uint8)(unsafe.Add(a, uint64(bx+W))))
	e7 = e6 + pG
	sf = int32(*(*uint8)(unsafe.Add(a, uint64(bx+bu))))
	mB = mA + sf
	by = d + int64(uint64(ce<<(uint(base.I64_extend_i32_u(mB))%64))>>(uint(gi)%64))<<(uint(bu)%64)
	if guarded && uint64(by) >= m.MaxMem || !guarded && uint64(by)|(m.MemSize.Load()-uint64(by+2)) >= 1<<48 {
		panic(oob{})
	}
	sg = int32(*(*uint16)(unsafe.Add(a, uint64(by))))
	if guarded && uint64(e7) >= m.MaxMem || !guarded && uint64(e7)|(m.MemSize.Load()-uint64(e7+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e7))) = uint16(sg)
	if !guarded && uint64(by+W)|(m.MemSize.Load()-uint64(by+W+1)) >= 1<<48 {
		panic(oob{})
	}
	pH = int64(*(*uint8)(unsafe.Add(a, uint64(by+W))))
	kC = e7 + pH
	sh = int32(*(*uint8)(unsafe.Add(a, uint64(by+bu))))
	ia = mB + sh
	if uint32(ia) <= 64 {
		dF = ia
		aY = kC
		kB = ce
		cd = dj
		goto dc
	}
	E = ia
	v = kC
	P = kA
	I = ce
	goto c
dd:
	mx = int32(uint32(dF) >> 3)
	my = 1
	gI = dF & 7
	goto dh
de:
	E = dF
	v = aY
	P = f
	I = kB
	goto c
df:
	h9 = h8
	goto dg
aW:
	E = B
	v = T
	P = 527552
	I = bh
	goto c
aX:
	e8 = az - base.I64_extend_i32_u(int32(uint32(B)>>3))
	if guarded && uint64(e8) >= m.MaxMem || !guarded && uint64(e8)|(m.MemSize.Load()-uint64(e8+8)) >= 1<<48 {
		panic(oob{})
	}
	pI = *(*int64)(unsafe.Add(a, uint64(e8)))
	E = B & 7
	v = T
	P = e8
	I = pI
	goto c
aY:
	E = B
	v = T
	P = f
	I = bh
	goto c
aZ:
	ib = base.I32_wrap_i64(az - f)
	goto a0
di:
	E = gJ
	v = aZ
	P = dk
	I = bz
	goto c
c7:
	mD = int32(uint32(dG) >> 3)
	mE = 1
	gJ = dG & 7
	goto db
c8:
	E = dG
	v = aZ
	P = f
	I = kE
	goto c
c9:
	id = ic
	goto da
V:
	goto di
a1:
	hy = ah - 2
	kG = base.I64_extend_i32_u((0 - p) & 63)
	kH = 527552
	if 64 < uint32(E) {
		fL = E
		dm = v
		ff = I
		gk = kH
		goto t
	}
	dH = E
	a0 = v
	cg = P
	kI = I
dj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(eD) <= uint64(cg) {
		goto dk
	}
	if cg == f {
		goto dl
	}
	ig = int32(uint32(dH) >> 3)
	st = base.B2i32(uint64(f) <= uint64(cg-base.I64_extend_i32_u(ig)))
	if uint64(f) <= uint64(cg-base.I64_extend_i32_u(ig)) {
		goto dm
	}
	ih = base.I32_wrap_i64(cg - f)
dn:
	mJ = ih
	mK = st
	gK = dH - ih<<3
do:
	dl = cg - base.I64_extend_i32_u(mJ)
	if guarded && uint64(dl) >= m.MaxMem || !guarded && uint64(dl)|(m.MemSize.Load()-uint64(dl+8)) >= 1<<48 {
		panic(oob{})
	}
	gj = *(*int64)(unsafe.Add(a, uint64(dl)))
	if mK != 0 {
		goto dp
	}
	mL = 0
dq:
	if mL == 0 {
		goto dr
	}
	kJ = 2
	bF = d + int64(uint64(gj<<(uint(base.I64_extend_i32_u(gK))%64))>>(uint(kG)%64))<<(uint(kJ)%64)
	if guarded && uint64(bF) >= m.MaxMem || !guarded && uint64(bF)|(m.MemSize.Load()-uint64(bF+2)) >= 1<<48 {
		panic(oob{})
	}
	su = int32(*(*uint16)(unsafe.Add(a, uint64(bF))))
	if guarded && uint64(a0) >= m.MaxMem || !guarded && uint64(a0)|(m.MemSize.Load()-uint64(a0+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(a0))) = uint16(su)
	if !guarded && uint64(bF+3)|(m.MemSize.Load()-uint64(bF+3+1)) >= 1<<48 {
		panic(oob{})
	}
	pP = int64(*(*uint8)(unsafe.Add(a, uint64(bF+3))))
	kK = a0 + pP
	sv = int32(*(*uint8)(unsafe.Add(a, uint64(bF+kJ))))
	ii = gK + sv
	if uint32(ii) <= 64 {
		dH = ii
		a0 = kK
		cg = dl
		kI = gj
		goto dj
	}
	fL = ii
	dm = kK
	ff = gj
	gk = kH
t:
	if uint64(dm) <= uint64(hy) {
		goto ds
	}
	mN = fL
	kL = dm
dt:
	cq = mN
	do = kL
	kM = gk
	kN = ff
	goto a2
dk:
	mJ = int32(uint32(dH) >> 3)
	mK = 1
	gK = dH & 7
	goto do
dl:
	fL = dH
	dm = a0
	ff = kI
	gk = f
	goto t
dm:
	ih = ig
	goto dn
dp:
	mL = base.B2i32(uint64(a0) <= uint64(hy))
	goto dq
dr:
	fL = gK
	dm = a0
	ff = gj
	gk = dl
	goto t
ds:
	ij = fL
	dn = dm
du:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gl = 2
	aE = d + int64(uint64(ff<<(uint(base.I64_extend_i32_u(ij))%64))>>(uint(kG)%64))<<(uint(gl)%64)
	if guarded && uint64(aE) >= m.MaxMem || !guarded && uint64(aE)|(m.MemSize.Load()-uint64(aE+2)) >= 1<<48 {
		panic(oob{})
	}
	sw = int32(*(*uint16)(unsafe.Add(a, uint64(aE))))
	if guarded && uint64(dn) >= m.MaxMem || !guarded && uint64(dn)|(m.MemSize.Load()-uint64(dn+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(dn))) = uint16(sw)
	if !guarded && uint64(aE+gl)|(m.MemSize.Load()-uint64(aE+gl+1)) >= 1<<48 {
		panic(oob{})
	}
	sx = int32(*(*uint8)(unsafe.Add(a, uint64(aE+gl))))
	mM = ij + sx
	if !guarded && uint64(aE+3)|(m.MemSize.Load()-uint64(aE+3+1)) >= 1<<48 {
		panic(oob{})
	}
	pQ = int64(*(*uint8)(unsafe.Add(a, uint64(aE+3))))
	hz = dn + pQ
	if uint64(hz) <= uint64(hy) {
		ij = mM
		dn = hz
		goto du
	}
	mN = mM
	kL = hz
	goto dt
a3:
	sA = int32(*(*uint8)(unsafe.Add(a, uint64(a1+2))))
	gL = cq + sA
	goto k
a4:
	mQ = mO
	goto a5
dv:
	kR = 527552
	if 64 < uint32(C) {
		F = C
		J = bg
		Q = kR
		x = U
		goto d
	}
	fl = base.I64_extend_i32_u((0 - p) & 63)
	dJ = C
	kS = bg
	a3 = U
	cj = aA
dw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(eE) <= uint64(cj) {
		goto dx
	}
	if g == cj {
		goto dy
	}
	io = int32(uint32(dJ) >> 3)
	sL = base.B2i32(uint64(g) <= uint64(cj-base.I64_extend_i32_u(io)))
	if uint64(g) <= uint64(cj-base.I64_extend_i32_u(io)) {
		goto dz
	}
	ip = base.I32_wrap_i64(cj - g)
dA:
	mX = ip
	mY = sL
	gN = dJ - ip<<3
dB:
	dq = cj - base.I64_extend_i32_u(mX)
	if guarded && uint64(dq) >= m.MaxMem || !guarded && uint64(dq)|(m.MemSize.Load()-uint64(dq+8)) >= 1<<48 {
		panic(oob{})
	}
	bL = *(*int64)(unsafe.Add(a, uint64(dq)))
	if uint64(ab-9) <= uint64(a3) {
		goto X
	}
	if mY == 0 {
		goto X
	}
	aF = 2
	bM = d + int64(uint64(bL<<(uint(base.I64_extend_i32_u(gN))%64))>>(uint(fl)%64))<<(uint(aF)%64)
	if guarded && uint64(bM) >= m.MaxMem || !guarded && uint64(bM)|(m.MemSize.Load()-uint64(bM+2)) >= 1<<48 {
		panic(oob{})
	}
	sM = int32(*(*uint16)(unsafe.Add(a, uint64(bM))))
	if guarded && uint64(a3) >= m.MaxMem || !guarded && uint64(a3)|(m.MemSize.Load()-uint64(a3+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(a3))) = uint16(sM)
	w = 3
	if !guarded && uint64(bM+w)|(m.MemSize.Load()-uint64(bM+w+1)) >= 1<<48 {
		panic(oob{})
	}
	pX = int64(*(*uint8)(unsafe.Add(a, uint64(bM+w))))
	fm = a3 + pX
	sN = int32(*(*uint8)(unsafe.Add(a, uint64(bM+aF))))
	mZ = gN + sN
	bN = d + int64(uint64(bL<<(uint(base.I64_extend_i32_u(mZ))%64))>>(uint(fl)%64))<<(uint(aF)%64)
	if guarded && uint64(bN) >= m.MaxMem || !guarded && uint64(bN)|(m.MemSize.Load()-uint64(bN+2)) >= 1<<48 {
		panic(oob{})
	}
	sO = int32(*(*uint16)(unsafe.Add(a, uint64(bN))))
	if guarded && uint64(fm) >= m.MaxMem || !guarded && uint64(fm)|(m.MemSize.Load()-uint64(fm+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(fm))) = uint16(sO)
	if !guarded && uint64(bN+w)|(m.MemSize.Load()-uint64(bN+w+1)) >= 1<<48 {
		panic(oob{})
	}
	pY = int64(*(*uint8)(unsafe.Add(a, uint64(bN+w))))
	fn = fm + pY
	sP = int32(*(*uint8)(unsafe.Add(a, uint64(bN+aF))))
	m0 = mZ + sP
	bO = d + int64(uint64(bL<<(uint(base.I64_extend_i32_u(m0))%64))>>(uint(fl)%64))<<(uint(aF)%64)
	if guarded && uint64(bO) >= m.MaxMem || !guarded && uint64(bO)|(m.MemSize.Load()-uint64(bO+2)) >= 1<<48 {
		panic(oob{})
	}
	sQ = int32(*(*uint16)(unsafe.Add(a, uint64(bO))))
	if guarded && uint64(fn) >= m.MaxMem || !guarded && uint64(fn)|(m.MemSize.Load()-uint64(fn+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(fn))) = uint16(sQ)
	if !guarded && uint64(bO+w)|(m.MemSize.Load()-uint64(bO+w+1)) >= 1<<48 {
		panic(oob{})
	}
	pZ = int64(*(*uint8)(unsafe.Add(a, uint64(bO+w))))
	fo = fn + pZ
	sR = int32(*(*uint8)(unsafe.Add(a, uint64(bO+aF))))
	m1 = m0 + sR
	bP = d + int64(uint64(bL<<(uint(base.I64_extend_i32_u(m1))%64))>>(uint(fl)%64))<<(uint(aF)%64)
	if guarded && uint64(bP) >= m.MaxMem || !guarded && uint64(bP)|(m.MemSize.Load()-uint64(bP+2)) >= 1<<48 {
		panic(oob{})
	}
	sS = int32(*(*uint16)(unsafe.Add(a, uint64(bP))))
	if guarded && uint64(fo) >= m.MaxMem || !guarded && uint64(fo)|(m.MemSize.Load()-uint64(fo+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(fo))) = uint16(sS)
	if !guarded && uint64(bP+w)|(m.MemSize.Load()-uint64(bP+w+1)) >= 1<<48 {
		panic(oob{})
	}
	p0 = int64(*(*uint8)(unsafe.Add(a, uint64(bP+w))))
	fp = fo + p0
	sT = int32(*(*uint8)(unsafe.Add(a, uint64(bP+aF))))
	m2 = m1 + sT
	bQ = d + int64(uint64(bL<<(uint(base.I64_extend_i32_u(m2))%64))>>(uint(fl)%64))<<(uint(aF)%64)
	if guarded && uint64(bQ) >= m.MaxMem || !guarded && uint64(bQ)|(m.MemSize.Load()-uint64(bQ+2)) >= 1<<48 {
		panic(oob{})
	}
	sU = int32(*(*uint16)(unsafe.Add(a, uint64(bQ))))
	if guarded && uint64(fp) >= m.MaxMem || !guarded && uint64(fp)|(m.MemSize.Load()-uint64(fp+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(fp))) = uint16(sU)
	if !guarded && uint64(bQ+w)|(m.MemSize.Load()-uint64(bQ+w+1)) >= 1<<48 {
		panic(oob{})
	}
	p1 = int64(*(*uint8)(unsafe.Add(a, uint64(bQ+w))))
	kT = fp + p1
	sV = int32(*(*uint8)(unsafe.Add(a, uint64(bQ+aF))))
	iq = m2 + sV
	if uint32(iq) <= 64 {
		dJ = iq
		kS = bL
		a3 = kT
		cj = dq
		goto dw
	}
	F = iq
	J = bL
	Q = kR
	x = kT
	goto d
Y:
	F = gM
	J = ci
	Q = dp
	x = a2
	goto d
a6:
	if uint32(gD) < 12 {
		goto dv
	}
	kO = 527552
	if 64 < uint32(C) {
		F = C
		J = bg
		Q = kO
		x = U
		goto d
	}
	gm = base.I64_extend_i32_u((0 - p) & 63)
	dI = C
	kP = bg
	a2 = U
	ch = aA
dC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(eE) <= uint64(ch) {
		goto dD
	}
	if g == ch {
		goto dE
	}
	ik = int32(uint32(dI) >> 3)
	sC = base.B2i32(uint64(g) <= uint64(ch-base.I64_extend_i32_u(ik)))
	if uint64(g) <= uint64(ch-base.I64_extend_i32_u(ik)) {
		goto dF
	}
	il = base.I32_wrap_i64(ch - g)
dG:
	mR = il
	mS = sC
	gM = dI - il<<3
dH:
	dp = ch - base.I64_extend_i32_u(mR)
	if guarded && uint64(dp) >= m.MaxMem || !guarded && uint64(dp)|(m.MemSize.Load()-uint64(dp+8)) >= 1<<48 {
		panic(oob{})
	}
	ci = *(*int64)(unsafe.Add(a, uint64(dp)))
	if uint64(ab-7) <= uint64(a2) {
		goto Y
	}
	if mS == 0 {
		goto Y
	}
	bG = 2
	bH = d + int64(uint64(ci<<(uint(base.I64_extend_i32_u(gM))%64))>>(uint(gm)%64))<<(uint(bG)%64)
	if guarded && uint64(bH) >= m.MaxMem || !guarded && uint64(bH)|(m.MemSize.Load()-uint64(bH+2)) >= 1<<48 {
		panic(oob{})
	}
	sD = int32(*(*uint16)(unsafe.Add(a, uint64(bH))))
	if guarded && uint64(a2) >= m.MaxMem || !guarded && uint64(a2)|(m.MemSize.Load()-uint64(a2+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(a2))) = uint16(sD)
	X = 3
	if !guarded && uint64(bH+X)|(m.MemSize.Load()-uint64(bH+X+1)) >= 1<<48 {
		panic(oob{})
	}
	pR = int64(*(*uint8)(unsafe.Add(a, uint64(bH+X))))
	fg = a2 + pR
	sE = int32(*(*uint8)(unsafe.Add(a, uint64(bH+bG))))
	mT = gM + sE
	bI = d + int64(uint64(ci<<(uint(base.I64_extend_i32_u(mT))%64))>>(uint(gm)%64))<<(uint(bG)%64)
	if guarded && uint64(bI) >= m.MaxMem || !guarded && uint64(bI)|(m.MemSize.Load()-uint64(bI+2)) >= 1<<48 {
		panic(oob{})
	}
	sF = int32(*(*uint16)(unsafe.Add(a, uint64(bI))))
	if guarded && uint64(fg) >= m.MaxMem || !guarded && uint64(fg)|(m.MemSize.Load()-uint64(fg+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(fg))) = uint16(sF)
	if !guarded && uint64(bI+X)|(m.MemSize.Load()-uint64(bI+X+1)) >= 1<<48 {
		panic(oob{})
	}
	pS = int64(*(*uint8)(unsafe.Add(a, uint64(bI+X))))
	fh = fg + pS
	sG = int32(*(*uint8)(unsafe.Add(a, uint64(bI+bG))))
	mU = mT + sG
	bJ = d + int64(uint64(ci<<(uint(base.I64_extend_i32_u(mU))%64))>>(uint(gm)%64))<<(uint(bG)%64)
	if guarded && uint64(bJ) >= m.MaxMem || !guarded && uint64(bJ)|(m.MemSize.Load()-uint64(bJ+2)) >= 1<<48 {
		panic(oob{})
	}
	sH = int32(*(*uint16)(unsafe.Add(a, uint64(bJ))))
	if guarded && uint64(fh) >= m.MaxMem || !guarded && uint64(fh)|(m.MemSize.Load()-uint64(fh+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(fh))) = uint16(sH)
	if !guarded && uint64(bJ+X)|(m.MemSize.Load()-uint64(bJ+X+1)) >= 1<<48 {
		panic(oob{})
	}
	pT = int64(*(*uint8)(unsafe.Add(a, uint64(bJ+X))))
	fi = fh + pT
	sI = int32(*(*uint8)(unsafe.Add(a, uint64(bJ+bG))))
	mV = mU + sI
	bK = d + int64(uint64(ci<<(uint(base.I64_extend_i32_u(mV))%64))>>(uint(gm)%64))<<(uint(bG)%64)
	if guarded && uint64(bK) >= m.MaxMem || !guarded && uint64(bK)|(m.MemSize.Load()-uint64(bK+2)) >= 1<<48 {
		panic(oob{})
	}
	sJ = int32(*(*uint16)(unsafe.Add(a, uint64(bK))))
	if guarded && uint64(fi) >= m.MaxMem || !guarded && uint64(fi)|(m.MemSize.Load()-uint64(fi+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(fi))) = uint16(sJ)
	if !guarded && uint64(bK+X)|(m.MemSize.Load()-uint64(bK+X+1)) >= 1<<48 {
		panic(oob{})
	}
	pU = int64(*(*uint8)(unsafe.Add(a, uint64(bK+X))))
	kQ = fi + pU
	sK = int32(*(*uint8)(unsafe.Add(a, uint64(bK+bG))))
	im = mV + sK
	if uint32(im) <= 64 {
		dI = im
		kP = ci
		a2 = kQ
		ch = dp
		goto dC
	}
	F = im
	J = ci
	Q = kO
	x = kQ
	goto d
dD:
	mR = int32(uint32(dI) >> 3)
	mS = 1
	gM = dI & 7
	goto dH
dE:
	F = dI
	J = kP
	Q = g
	x = a2
	goto d
dF:
	il = ik
	goto dG
a7:
	F = C
	J = bg
	Q = 527552
	x = U
	goto d
a8:
	fj = aA - base.I64_extend_i32_u(int32(uint32(C)>>3))
	if guarded && uint64(fj) >= m.MaxMem || !guarded && uint64(fj)|(m.MemSize.Load()-uint64(fj+8)) >= 1<<48 {
		panic(oob{})
	}
	pV = *(*int64)(unsafe.Add(a, uint64(fj)))
	F = C & 7
	J = pV
	Q = fj
	x = U
	goto d
a9:
	F = C
	J = bg
	Q = g
	x = U
	goto d
ba:
	in = base.I32_wrap_i64(aA - g)
	goto bb
dI:
	F = gN
	J = bL
	Q = dq
	x = a3
	goto d
dx:
	mX = int32(uint32(dJ) >> 3)
	mY = 1
	gN = dJ & 7
	goto dB
dy:
	F = dJ
	J = kS
	Q = g
	x = a3
	goto d
dz:
	ip = io
	goto dA
X:
	goto dI
bc:
	hA = ab - 2
	kU = base.I64_extend_i32_u((0 - p) & 63)
	kV = 527552
	if 64 < uint32(F) {
		fM = F
		fq = J
		ds = x
		gp = kV
		goto u
	}
	dK = F
	kW = J
	ck = Q
	a4 = x
dJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(eE) <= uint64(ck) {
		goto dK
	}
	if ck == g {
		goto dL
	}
	ir = int32(uint32(dK) >> 3)
	sW = base.B2i32(uint64(g) <= uint64(ck-base.I64_extend_i32_u(ir)))
	if uint64(g) <= uint64(ck-base.I64_extend_i32_u(ir)) {
		goto dM
	}
	is = base.I32_wrap_i64(ck - g)
dN:
	m3 = is
	m4 = sW
	gO = dK - is<<3
dO:
	dr = ck - base.I64_extend_i32_u(m3)
	if guarded && uint64(dr) >= m.MaxMem || !guarded && uint64(dr)|(m.MemSize.Load()-uint64(dr+8)) >= 1<<48 {
		panic(oob{})
	}
	gn = *(*int64)(unsafe.Add(a, uint64(dr)))
	if m4 != 0 {
		goto dP
	}
	m5 = 0
dQ:
	if m5 == 0 {
		goto dR
	}
	kX = 2
	bR = d + int64(uint64(gn<<(uint(base.I64_extend_i32_u(gO))%64))>>(uint(kU)%64))<<(uint(kX)%64)
	if guarded && uint64(bR) >= m.MaxMem || !guarded && uint64(bR)|(m.MemSize.Load()-uint64(bR+2)) >= 1<<48 {
		panic(oob{})
	}
	sX = int32(*(*uint16)(unsafe.Add(a, uint64(bR))))
	if guarded && uint64(a4) >= m.MaxMem || !guarded && uint64(a4)|(m.MemSize.Load()-uint64(a4+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(a4))) = uint16(sX)
	if !guarded && uint64(bR+3)|(m.MemSize.Load()-uint64(bR+3+1)) >= 1<<48 {
		panic(oob{})
	}
	p2 = int64(*(*uint8)(unsafe.Add(a, uint64(bR+3))))
	kY = a4 + p2
	sY = int32(*(*uint8)(unsafe.Add(a, uint64(bR+kX))))
	it = gO + sY
	if uint32(it) <= 64 {
		dK = it
		kW = gn
		ck = dr
		a4 = kY
		goto dJ
	}
	fM = it
	fq = gn
	ds = kY
	gp = kV
u:
	if uint64(ds) <= uint64(hA) {
		goto dS
	}
	m7 = fM
	kZ = ds
dT:
	cr = m7
	k0 = fq
	k1 = gp
	du = kZ
	goto bd
dK:
	m3 = int32(uint32(dK) >> 3)
	m4 = 1
	gO = dK & 7
	goto dO
dL:
	fM = dK
	fq = kW
	ds = a4
	gp = g
	goto u
dM:
	is = ir
	goto dN
dP:
	m5 = base.B2i32(uint64(a4) <= uint64(hA))
	goto dQ
dR:
	fM = gO
	fq = gn
	ds = a4
	gp = dr
	goto u
dS:
	iu = fM
	dt = ds
dU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gq = 2
	aG = d + int64(uint64(fq<<(uint(base.I64_extend_i32_u(iu))%64))>>(uint(kU)%64))<<(uint(gq)%64)
	if guarded && uint64(aG) >= m.MaxMem || !guarded && uint64(aG)|(m.MemSize.Load()-uint64(aG+2)) >= 1<<48 {
		panic(oob{})
	}
	sZ = int32(*(*uint16)(unsafe.Add(a, uint64(aG))))
	if guarded && uint64(dt) >= m.MaxMem || !guarded && uint64(dt)|(m.MemSize.Load()-uint64(dt+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(dt))) = uint16(sZ)
	if !guarded && uint64(aG+gq)|(m.MemSize.Load()-uint64(aG+gq+1)) >= 1<<48 {
		panic(oob{})
	}
	s0 = int32(*(*uint8)(unsafe.Add(a, uint64(aG+gq))))
	m6 = iu + s0
	if !guarded && uint64(aG+3)|(m.MemSize.Load()-uint64(aG+3+1)) >= 1<<48 {
		panic(oob{})
	}
	p3 = int64(*(*uint8)(unsafe.Add(a, uint64(aG+3))))
	hB = dt + p3
	if uint64(hB) <= uint64(hA) {
		iu = m6
		dt = hB
		goto dU
	}
	m7 = m6
	kZ = hB
	goto dT
be:
	s3 = int32(*(*uint8)(unsafe.Add(a, uint64(a5+2))))
	gP = cr + s3
	goto l
bf:
	na = m8
	goto bg
dV:
	if uint32(dL) <= 64 {
		goto dW
	}
	no = dL
	lb = ad
dX:
	*(*int64)(unsafe.Add(a, uint64(b)+24)) = 527552
	G = no
	z = lb
	goto e
bh:
	dL = *(*int32)(unsafe.Add(a, uint64(b)+16))
	if uint32(gD) < 12 {
		goto dV
	}
	if uint32(dL) <= 64 {
		goto dY
	}
	nf = dL
	k6 = ad
dZ:
	*(*int64)(unsafe.Add(a, uint64(b)+24)) = 527552
	G = nf
	z = k6
	goto e
dY:
	gr = base.I64_extend_i32_u((0 - p) & 63)
	dM = dL
	aH = ad
d0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cl = *(*int64)(unsafe.Add(a, uint64(b)+24))
	p4 = *(*int64)(unsafe.Add(a, uint64(b)+40))
	if uint64(p4) <= uint64(cl) {
		goto d1
	}
	gs = *(*int64)(unsafe.Add(a, uint64(b)+32))
	if cl == gs {
		G = dM
		z = aH
		goto e
	}
	iv = int32(uint32(dM) >> 3)
	s5 = base.B2i32(uint64(gs) <= uint64(cl-base.I64_extend_i32_u(iv)))
	if uint64(gs) <= uint64(cl-base.I64_extend_i32_u(iv)) {
		goto d2
	}
	iw = base.I32_wrap_i64(cl - gs)
d3:
	k3 = cl - base.I64_extend_i32_u(iw)
	*(*int64)(unsafe.Add(a, uint64(b)+24)) = k3
	nb = s5
	fr = k3
	dN = dM - iw<<3
d4:
	*(*int32)(unsafe.Add(a, uint64(b)+16)) = dN
	if guarded && uint64(fr) >= m.MaxMem || !guarded && uint64(fr)|(m.MemSize.Load()-uint64(fr+8)) >= 1<<48 {
		panic(oob{})
	}
	k4 = *(*int64)(unsafe.Add(a, uint64(fr)))
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = k4
	if uint64(hr) <= uint64(aH) {
		G = dN
		z = aH
		goto e
	}
	if nb == 0 {
		G = dN
		z = aH
		goto e
	}
	aI = 2
	bS = d + int64(uint64(k4<<(uint(base.I64_extend_i32_u(dN))%64))>>(uint(gr)%64))<<(uint(aI)%64)
	if guarded && uint64(bS) >= m.MaxMem || !guarded && uint64(bS)|(m.MemSize.Load()-uint64(bS+2)) >= 1<<48 {
		panic(oob{})
	}
	s6 = int32(*(*uint16)(unsafe.Add(a, uint64(bS))))
	if guarded && uint64(aH) >= m.MaxMem || !guarded && uint64(aH)|(m.MemSize.Load()-uint64(aH+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(aH))) = uint16(s6)
	Y = 3
	if !guarded && uint64(bS+Y)|(m.MemSize.Load()-uint64(bS+Y+1)) >= 1<<48 {
		panic(oob{})
	}
	p5 = int64(*(*uint8)(unsafe.Add(a, uint64(bS+Y))))
	s7 = int32(*(*uint8)(unsafe.Add(a, uint64(bS+aI))))
	nc = dN + s7
	*(*int32)(unsafe.Add(a, uint64(b)+16)) = nc
	fs = aH + p5
	p6 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bT = d + int64(uint64(p6<<(uint(base.I64_extend_i32_u(nc))%64))>>(uint(gr)%64))<<(uint(aI)%64)
	if guarded && uint64(bT) >= m.MaxMem || !guarded && uint64(bT)|(m.MemSize.Load()-uint64(bT+2)) >= 1<<48 {
		panic(oob{})
	}
	s8 = int32(*(*uint16)(unsafe.Add(a, uint64(bT))))
	if guarded && uint64(fs) >= m.MaxMem || !guarded && uint64(fs)|(m.MemSize.Load()-uint64(fs+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(fs))) = uint16(s8)
	if !guarded && uint64(bT+Y)|(m.MemSize.Load()-uint64(bT+Y+1)) >= 1<<48 {
		panic(oob{})
	}
	p7 = int64(*(*uint8)(unsafe.Add(a, uint64(bT+Y))))
	s9 = *(*int32)(unsafe.Add(a, uint64(b)+16))
	ta = int32(*(*uint8)(unsafe.Add(a, uint64(bT+aI))))
	nd = s9 + ta
	*(*int32)(unsafe.Add(a, uint64(b)+16)) = nd
	ft = fs + p7
	p8 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bU = d + int64(uint64(p8<<(uint(base.I64_extend_i32_u(nd))%64))>>(uint(gr)%64))<<(uint(aI)%64)
	if guarded && uint64(bU) >= m.MaxMem || !guarded && uint64(bU)|(m.MemSize.Load()-uint64(bU+2)) >= 1<<48 {
		panic(oob{})
	}
	tb = int32(*(*uint16)(unsafe.Add(a, uint64(bU))))
	if guarded && uint64(ft) >= m.MaxMem || !guarded && uint64(ft)|(m.MemSize.Load()-uint64(ft+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(ft))) = uint16(tb)
	if !guarded && uint64(bU+Y)|(m.MemSize.Load()-uint64(bU+Y+1)) >= 1<<48 {
		panic(oob{})
	}
	p9 = int64(*(*uint8)(unsafe.Add(a, uint64(bU+Y))))
	tc = *(*int32)(unsafe.Add(a, uint64(b)+16))
	td = int32(*(*uint8)(unsafe.Add(a, uint64(bU+aI))))
	ne = tc + td
	*(*int32)(unsafe.Add(a, uint64(b)+16)) = ne
	fu = ft + p9
	qa = *(*int64)(unsafe.Add(a, uint64(b)+8))
	aJ = d + int64(uint64(qa<<(uint(base.I64_extend_i32_u(ne))%64))>>(uint(gr)%64))<<(uint(aI)%64)
	if guarded && uint64(aJ) >= m.MaxMem || !guarded && uint64(aJ)|(m.MemSize.Load()-uint64(aJ+2)) >= 1<<48 {
		panic(oob{})
	}
	te = int32(*(*uint16)(unsafe.Add(a, uint64(aJ))))
	if guarded && uint64(fu) >= m.MaxMem || !guarded && uint64(fu)|(m.MemSize.Load()-uint64(fu+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(fu))) = uint16(te)
	tf = *(*int32)(unsafe.Add(a, uint64(b)+16))
	if !guarded && uint64(aJ+aI)|(m.MemSize.Load()-uint64(aJ+aI+1)) >= 1<<48 {
		panic(oob{})
	}
	tg = int32(*(*uint8)(unsafe.Add(a, uint64(aJ+aI))))
	gQ = tf + tg
	*(*int32)(unsafe.Add(a, uint64(b)+16)) = gQ
	if !guarded && uint64(aJ+Y)|(m.MemSize.Load()-uint64(aJ+Y+1)) >= 1<<48 {
		panic(oob{})
	}
	qb = int64(*(*uint8)(unsafe.Add(a, uint64(aJ+Y))))
	k5 = fu + qb
	if uint32(gQ) <= 64 {
		dM = gQ
		aH = k5
		goto d0
	}
	nf = gQ
	k6 = k5
	goto dZ
d1:
	k2 = cl - base.I64_extend_i32_u(int32(uint32(dM)>>3))
	*(*int64)(unsafe.Add(a, uint64(b)+24)) = k2
	nb = 1
	fr = k2
	dN = dM & 7
	goto d4
d2:
	iw = iv
	goto d3
bi:
	*(*int64)(unsafe.Add(a, uint64(b)+24)) = 527552
	G = cs
	z = ad
	goto e
bj:
	ng = cs & 7
	*(*int32)(unsafe.Add(a, uint64(b)+16)) = ng
	fv = dv - base.I64_extend_i32_u(int32(uint32(cs)>>3))
	*(*int64)(unsafe.Add(a, uint64(b)+24)) = fv
	if guarded && uint64(fv) >= m.MaxMem || !guarded && uint64(fv)|(m.MemSize.Load()-uint64(fv+8)) >= 1<<48 {
		panic(oob{})
	}
	qd = *(*int64)(unsafe.Add(a, uint64(fv)))
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = qd
	G = ng
	z = ad
	goto e
bk:
	ix = base.I32_wrap_i64(dv - hC)
	goto bl
dW:
	fx = base.I64_extend_i32_u((0 - p) & 63)
	dO = dL
	aK = ad
d5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cm = *(*int64)(unsafe.Add(a, uint64(b)+24))
	qf = *(*int64)(unsafe.Add(a, uint64(b)+40))
	if uint64(qf) <= uint64(cm) {
		goto d6
	}
	gt = *(*int64)(unsafe.Add(a, uint64(b)+32))
	if cm == gt {
		G = dO
		z = aK
		goto e
	}
	iy = int32(uint32(dO) >> 3)
	th = base.B2i32(uint64(gt) <= uint64(cm-base.I64_extend_i32_u(iy)))
	if uint64(gt) <= uint64(cm-base.I64_extend_i32_u(iy)) {
		goto d7
	}
	iz = base.I32_wrap_i64(cm - gt)
d8:
	k8 = cm - base.I64_extend_i32_u(iz)
	*(*int64)(unsafe.Add(a, uint64(b)+24)) = k8
	nj = th
	fy = k8
	dP = dO - iz<<3
d9:
	*(*int32)(unsafe.Add(a, uint64(b)+16)) = dP
	if guarded && uint64(fy) >= m.MaxMem || !guarded && uint64(fy)|(m.MemSize.Load()-uint64(fy+8)) >= 1<<48 {
		panic(oob{})
	}
	k9 = *(*int64)(unsafe.Add(a, uint64(fy)))
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = k9
	if uint64(b4-9) <= uint64(aK) {
		G = dP
		z = aK
		goto e
	}
	if nj == 0 {
		G = dP
		z = aK
		goto e
	}
	Z = 2
	bV = d + int64(uint64(k9<<(uint(base.I64_extend_i32_u(dP))%64))>>(uint(fx)%64))<<(uint(Z)%64)
	if guarded && uint64(bV) >= m.MaxMem || !guarded && uint64(bV)|(m.MemSize.Load()-uint64(bV+2)) >= 1<<48 {
		panic(oob{})
	}
	ti = int32(*(*uint16)(unsafe.Add(a, uint64(bV))))
	if guarded && uint64(aK) >= m.MaxMem || !guarded && uint64(aK)|(m.MemSize.Load()-uint64(aK+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(aK))) = uint16(ti)
	y = 3
	if !guarded && uint64(bV+y)|(m.MemSize.Load()-uint64(bV+y+1)) >= 1<<48 {
		panic(oob{})
	}
	qg = int64(*(*uint8)(unsafe.Add(a, uint64(bV+y))))
	tj = int32(*(*uint8)(unsafe.Add(a, uint64(bV+Z))))
	nk = dP + tj
	*(*int32)(unsafe.Add(a, uint64(b)+16)) = nk
	fz = aK + qg
	qh = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bW = d + int64(uint64(qh<<(uint(base.I64_extend_i32_u(nk))%64))>>(uint(fx)%64))<<(uint(Z)%64)
	if guarded && uint64(bW) >= m.MaxMem || !guarded && uint64(bW)|(m.MemSize.Load()-uint64(bW+2)) >= 1<<48 {
		panic(oob{})
	}
	tk = int32(*(*uint16)(unsafe.Add(a, uint64(bW))))
	if guarded && uint64(fz) >= m.MaxMem || !guarded && uint64(fz)|(m.MemSize.Load()-uint64(fz+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(fz))) = uint16(tk)
	if !guarded && uint64(bW+y)|(m.MemSize.Load()-uint64(bW+y+1)) >= 1<<48 {
		panic(oob{})
	}
	qi = int64(*(*uint8)(unsafe.Add(a, uint64(bW+y))))
	tl = *(*int32)(unsafe.Add(a, uint64(b)+16))
	tm = int32(*(*uint8)(unsafe.Add(a, uint64(bW+Z))))
	nl = tl + tm
	*(*int32)(unsafe.Add(a, uint64(b)+16)) = nl
	fA = fz + qi
	qj = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bX = d + int64(uint64(qj<<(uint(base.I64_extend_i32_u(nl))%64))>>(uint(fx)%64))<<(uint(Z)%64)
	if guarded && uint64(bX) >= m.MaxMem || !guarded && uint64(bX)|(m.MemSize.Load()-uint64(bX+2)) >= 1<<48 {
		panic(oob{})
	}
	tn = int32(*(*uint16)(unsafe.Add(a, uint64(bX))))
	if guarded && uint64(fA) >= m.MaxMem || !guarded && uint64(fA)|(m.MemSize.Load()-uint64(fA+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(fA))) = uint16(tn)
	if !guarded && uint64(bX+y)|(m.MemSize.Load()-uint64(bX+y+1)) >= 1<<48 {
		panic(oob{})
	}
	qk = int64(*(*uint8)(unsafe.Add(a, uint64(bX+y))))
	to = *(*int32)(unsafe.Add(a, uint64(b)+16))
	tp = int32(*(*uint8)(unsafe.Add(a, uint64(bX+Z))))
	nm = to + tp
	*(*int32)(unsafe.Add(a, uint64(b)+16)) = nm
	fB = fA + qk
	ql = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bY = d + int64(uint64(ql<<(uint(base.I64_extend_i32_u(nm))%64))>>(uint(fx)%64))<<(uint(Z)%64)
	if guarded && uint64(bY) >= m.MaxMem || !guarded && uint64(bY)|(m.MemSize.Load()-uint64(bY+2)) >= 1<<48 {
		panic(oob{})
	}
	tq = int32(*(*uint16)(unsafe.Add(a, uint64(bY))))
	if guarded && uint64(fB) >= m.MaxMem || !guarded && uint64(fB)|(m.MemSize.Load()-uint64(fB+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(fB))) = uint16(tq)
	if !guarded && uint64(bY+y)|(m.MemSize.Load()-uint64(bY+y+1)) >= 1<<48 {
		panic(oob{})
	}
	qm = int64(*(*uint8)(unsafe.Add(a, uint64(bY+y))))
	tr = *(*int32)(unsafe.Add(a, uint64(b)+16))
	ts = int32(*(*uint8)(unsafe.Add(a, uint64(bY+Z))))
	nn = tr + ts
	*(*int32)(unsafe.Add(a, uint64(b)+16)) = nn
	fC = fB + qm
	qn = *(*int64)(unsafe.Add(a, uint64(b)+8))
	aL = d + int64(uint64(qn<<(uint(base.I64_extend_i32_u(nn))%64))>>(uint(fx)%64))<<(uint(Z)%64)
	if guarded && uint64(aL) >= m.MaxMem || !guarded && uint64(aL)|(m.MemSize.Load()-uint64(aL+2)) >= 1<<48 {
		panic(oob{})
	}
	tt = int32(*(*uint16)(unsafe.Add(a, uint64(aL))))
	if guarded && uint64(fC) >= m.MaxMem || !guarded && uint64(fC)|(m.MemSize.Load()-uint64(fC+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(fC))) = uint16(tt)
	tu = *(*int32)(unsafe.Add(a, uint64(b)+16))
	if !guarded && uint64(aL+Z)|(m.MemSize.Load()-uint64(aL+Z+1)) >= 1<<48 {
		panic(oob{})
	}
	tv = int32(*(*uint8)(unsafe.Add(a, uint64(aL+Z))))
	gR = tu + tv
	*(*int32)(unsafe.Add(a, uint64(b)+16)) = gR
	if !guarded && uint64(aL+y)|(m.MemSize.Load()-uint64(aL+y+1)) >= 1<<48 {
		panic(oob{})
	}
	qo = int64(*(*uint8)(unsafe.Add(a, uint64(aL+y))))
	la = fC + qo
	if uint32(gR) <= 64 {
		dO = gR
		aK = la
		goto d5
	}
	no = gR
	lb = la
	goto dX
d6:
	k7 = cm - base.I64_extend_i32_u(int32(uint32(dO)>>3))
	*(*int64)(unsafe.Add(a, uint64(b)+24)) = k7
	nj = 1
	fy = k7
	dP = dO & 7
	goto d9
d7:
	iz = iy
	goto d8
bm:
	dQ = G
	aM = z
ea:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cn = *(*int64)(unsafe.Add(a, uint64(b)+24))
	qp = *(*int64)(unsafe.Add(a, uint64(b)+40))
	if uint64(qp) <= uint64(cn) {
		goto eb
	}
	gu = *(*int64)(unsafe.Add(a, uint64(b)+32))
	if cn == gu {
		fO = dQ
		dw = aM
		goto m
	}
	iA = int32(uint32(dQ) >> 3)
	tw = base.B2i32(uint64(gu) <= uint64(cn-base.I64_extend_i32_u(iA)))
	if uint64(gu) <= uint64(cn-base.I64_extend_i32_u(iA)) {
		goto ec
	}
	iB = base.I32_wrap_i64(cn - gu)
ed:
	le = cn - base.I64_extend_i32_u(iB)
	*(*int64)(unsafe.Add(a, uint64(b)+24)) = le
	np = tw
	fD = le
	fN = dQ - iB<<3
ee:
	*(*int32)(unsafe.Add(a, uint64(b)+16)) = fN
	if guarded && uint64(fD) >= m.MaxMem || !guarded && uint64(fD)|(m.MemSize.Load()-uint64(fD+8)) >= 1<<48 {
		panic(oob{})
	}
	lf = *(*int64)(unsafe.Add(a, uint64(fD)))
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = lf
	if uint64(hD) < uint64(aM) {
		fO = fN
		dw = aM
		goto m
	}
	if np == 0 {
		fO = fN
		dw = aM
		goto m
	}
	gv = 2
	aN = d + int64(uint64(lf<<(uint(base.I64_extend_i32_u(fN))%64))>>(uint(lc)%64))<<(uint(gv)%64)
	if guarded && uint64(aN) >= m.MaxMem || !guarded && uint64(aN)|(m.MemSize.Load()-uint64(aN+2)) >= 1<<48 {
		panic(oob{})
	}
	tx = int32(*(*uint16)(unsafe.Add(a, uint64(aN))))
	if guarded && uint64(aM) >= m.MaxMem || !guarded && uint64(aM)|(m.MemSize.Load()-uint64(aM+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(aM))) = uint16(tx)
	ty = *(*int32)(unsafe.Add(a, uint64(b)+16))
	if !guarded && uint64(aN+gv)|(m.MemSize.Load()-uint64(aN+gv+1)) >= 1<<48 {
		panic(oob{})
	}
	tz = int32(*(*uint8)(unsafe.Add(a, uint64(aN+gv))))
	gS = ty + tz
	*(*int32)(unsafe.Add(a, uint64(b)+16)) = gS
	if !guarded && uint64(aN+3)|(m.MemSize.Load()-uint64(aN+3+1)) >= 1<<48 {
		panic(oob{})
	}
	qq = int64(*(*uint8)(unsafe.Add(a, uint64(aN+3))))
	lg = aM + qq
	if uint32(gS) <= 64 {
		dQ = gS
		aM = lg
		goto ea
	}
	nq = gS
	lh = lg
	goto bn
eb:
	ld = cn - base.I64_extend_i32_u(int32(uint32(dQ)>>3))
	*(*int64)(unsafe.Add(a, uint64(b)+24)) = ld
	np = 1
	fD = ld
	fN = dQ & 7
	goto ee
ec:
	iB = iA
	goto ed
bp:
	tF = *(*int32)(unsafe.Add(a, uint64(b)+16))
	tG = int32(*(*uint8)(unsafe.Add(a, uint64(a6+2))))
	gU = tF + tG
	goto n
bq:
	nu = ns
	goto br
bs:
	li = bZ
	goto bt
bu:
	lj = bZ
	goto bv
bw:
	lk = bZ
	goto bx
by:
	ll = bZ
	goto bz
bA:
	lm = bZ
	goto bB
bC:
	ln = bZ
	goto bD
bE:
	lo = bZ
	goto bF
bG:
	lp = bZ
	goto bH
}
func Fn11532(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dl, a9, ki, ap, fk, ba, fl, cf, fm, dm, dn, do, fn, cg, fo, kj int32
	var aq, fp, kk, kl, fq, km, fr, kn, fs, ko, kp, kq, kr, ks, ft, kt int32
	var ku, kv, kw, kx, ky, fu, fv, dp, kz, kA, fw, fx, kB, kC, kD, kE int32
	var dq, fy, kF, kG, fz, kH, kI, fA, fB, fC, bb, kJ, fD, kK, kL, kM int32
	var fE, kN, kO, fF, ch, ci, kP, kQ, cj, fG, fH, fI, fJ, ck, fK, kR int32
	var kS, kT, fL, fM, kU, kV, kW, o, cl, fN, kX, fO, kY, fP, fQ, kZ int32
	var k0, k1, k2, dr, ds, dt, du, fR, fS, fT, k3, k4, k5, k6, dv, dw int32
	var dx, dy, fU, fV, D, k7, k8, k9, la, lb, dz, dA, dB, dC, fW, bc int32
	var lc, dD, fX, dE, dF, cm, cn, dG, co, f, fY, fZ, f0, ld, dH, f1 int32
	var f2, f3, dI, le, lf, lg, dJ, f4, lh, f5, dK, li, lj, f6, dL, f7 int32
	var E, lk, dM, ll, lm, ln, lo, f8, f9, lp, ga, gb, bd, lq, lr, ls int32
	var lt, lu, lv, gc, lw, lx, gd, ge, ly, dN, gf, cp int32
	var lz, k, gg, gh, lA, gi, ar, lB, c, be, z, lC, gj, dO, bf, gk int64
	var bg, bh, lD, ad, cq, cr, lE, gl, gm, gn, F, gp, R, lF, K, L int64
	var dP, gq, dQ, lG, gr, gs, cs, lH, gt, lI, gu, lJ, gv, as, bi, lK int64
	var bj, gw, p, gx, bk, dR, gy, bl, at, dS, ct, dT, dU, lL, cu, lM int64
	var lN, lO, lP, lQ, dV, A, gz, gA, bm, cv, lR, gB, gC, cw, lS, gD int64
	var bn, cx, S, lT, cy, lU, dW, cz, T, cA, U, lV, lW, gE, lX, cB int64
	var cC, lY, cD, gF, bo, gG, lZ, l0, au, dX, av, bp, gH, l1, dY, j int64
	var cE, ae, bq, u, br, cF, g, gI, l2, l3, cG, l4, gJ, bs, cH, l5 int64
	var bt, bu, gK, gL, bv, l6, gM, l7, B, l8, gN, gO, gP, gQ, gR, gS int64
	var gT, l9, N, gU, gV, V, gW, ma, gX, gY, gZ, mb, g0, mc, g1, g2 int64
	var g3, g4, g5, g6, g7, md, g8, dZ, d0, g9, d1, ha, hb, hc, me, hd int64
	var aw, i, W, he, d2, d3, n, bw, d4, hf, hg, d5, hh, ax, bx, d6 int64
	var G, hi, hj, d7, hk, mf, d, mg, hl, H, hm, hn, O, mh, mi, ho int64
	var d8, hp, hq, hr, mj, mk, hs, ml, mm, ht, mn, mo, hu, mp, mq, hv int64
	var mr, by, cI, ms, hw, hx, hy, ay, d9, hz, hA, cJ, az, aA, aB, aC int64
	var hB, hC, hD, hE, mt, bz, cK, mu, hF, hG, hH, aD, ea, hI, hJ, cL int64
	var aE, aF, aG, aH, hK, hL, hM, hN, q, aI, mv, mw, mx, my, hO, mz int64
	var mA, hP, mB, hQ, mC, hR, aJ, X, mD, eb, mE, hS, mF, hT, mG, hU int64
	var aK, cM, cN, mH, bA, Y, mI, mJ, hV, bB, mK, hW, cO, hX, hY, aL int64
	var hZ, ec, h0, h1, bC, h2, aM, aN, aO, aP, h3, h4, h5, h6, cP, mL int64
	var mM, h7, mN, e, bD, mO, h8, cQ, ed, mP, cR, mQ, ee, mR, h9, cS int64
	var cT, mS, ia, ef, mT, ib, eg, mU, ic, eh, mV, id, ei, mW, ie, ej int64
	var mX, ig, mY, ih, aQ, mZ, m0, ii, m1, ij, ik, il, im, cU, ek, m2 int64
	var in, el, m3, io, aR, m4, ip, cV, cW, m5, iq, m6, ir, cX, m7, is int64
	var em, m8, m9, na, it, bE, nb, nc, nd, iu, en, aS, ne, nf, ng, bF int64
	var nh, ni, nj, aT, iv, eo, aU, nk, nl, nm, bG, nn, no, np, aV, iw int64
	var ep, aW, nq, nr, ns, bH, nt, nu, nv, aX, ix, cY, cZ, nw, iy, eq int64
	var nx, iz, er, ny, iA, es, nz, iB, et, nA, iC, c0, nB, iD, eu, nC int64
	var iE, ev, nD, iF, ew, nE, iG, ex, nF, iH, ey, nG, iI, ez, nH, iJ int64
	var eA, nI, nJ, iK, bI, nK, nL, iL, c1, nM, iM, eB, nN, iN, af, aY int64
	var nO, iO, eC, nP, iP, eD, nQ, iQ, eE, nR, nS, iR, eF, nT, iS, eG int64
	var nU, iT, eH, nV, iU, iV, t, I, nW, nX, nY, nZ, iW, eI, bJ, n0 int64
	var n1, c2, n2, n3, c3, iX, eJ, bK, n4, n5, c4, n6, n7, c5, iY, c6 int64
	var eK, n8, n9, iZ, eL, oa, i0, eM, ob, i1, eN, oc, i2, eO, od, i3 int64
	var i4, oe, of, i5, eP, og, i6, eQ, oh, i7, eR, oi, i8, eS, oj, i9 int64
	var ok, ja, eT, ol, jb, eU, om, jc, eV, on, oo, jd, eW, op, je, eX int64
	var oq, jf, eY, or, J, os, jg, eZ, ot, jh, e0, ou, ji, e1, ov, jj int64
	var jk, ow, ox, oy, oz, oA, oB, oC, oD, oE, oF, oG, oH, jl, oI, jm int64
	var oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS, jn, oT, oU, oV, oW, oX int64
	var oY, oZ, o0, o1, o2, o3, o4, o5, o6, o7, o8, jo, o9, pa, pb, pc int64
	var pd, pe, pf, pg, ph, pi, pj, pk, pl, pm, pn, po, pp, pq, pr, ps int64
	var pt, pu, pv, pw, px, py, pz, pA, pB, pC, pD, pE, pF, pG, pH, pI int64
	var pJ, pK, pL, pM, pN, pO, pP, pQ, pR, pS, pT, pU, bL, aZ, Z, aa int64
	var ab, jp, pV, pW, jq, P, pX, pY, e2, jr, e3, bM, bN, pZ, p0, c7 int64
	var p1, v, a0, c8, l, js, jt, p2, p3, p4, p5, p6, ju, a1, jv, p7 int64
	var p8, jw, c9, jx, p9, a2, qa, jy, qb, qc, qd, e4, e5, jz, e6, e7 int64
	var e8, qe, qf, qg, jA, qh, e9, jB, qi, a3, qj, jC, qk, ql, Q, qm int64
	var qn, jD, da, ac, jE, db, bO, qo, qp, jF, qq, jG, qr, jH, jI, qs int64
	var jJ, a4, qt, bP, qu, qv, qw, jK, qx, qy, jL, qz, jM, jN, qA, jO int64
	var a5, qB, qC, qD, fa, jP, r, ag, bQ, dc, bR, qE, fb, jQ, w, ah int64
	var bS, dd, bT, bU, jR, ai, aj, bV, de, bW, qF, jS, qG, jT, qH, jU int64
	var qI, bX, qJ, qK, qL, fc, jV, s, ak, bY, df, bZ, qM, fd, jW, x int64
	var al, b0, dg, b1, b2, jX, am, an, b3, dh, b4, qN, jY, qO, jZ, qP int64
	var fe, b5, qQ, qR, ff, fg, j0, h, j1, j2, a6, b6, b7, j3, b8, qS int64
	var b9, j4, j5, ao, ca, qT, qU, j6, qV, qW, qX, qY, qZ, j7, q0, C int64
	var fh, cb, j8, a7, j9, q1, di, fi, cc, ka, a8, kb, y, kc, cd, dj int64
	var kd, ke, fj, q2, ce, q3, kf, kg, kh, dk int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kj, kW, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9, la, lb, lg
	_, _, _, _, _, _, _, _, _, _, _, _, _ = ln, lr, ls, lG, lN, mH, p4, qe, qo, qv, qS, qY, q1
	dl = 0
	lz = m.G0
	k = lz - 112
	m.G0 = k
	base.MemoryCopy64(m, k+16, int64(821592), int64(96))
	m.StepsLeft = b - 1
	gg = m.Unkernel.Wasm_driver_camera_init(m)
	a = m.M
	b = m.StepsLeft
	if gg < 0 {
		goto ae
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[47]) {
		panic(oob{})
	}
	lB = *(*int64)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	c = Fn3508(m, lB, 3520, 1696)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto af
	}
	be = c + 1292
	z = -32
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == -8 {
		goto ah
	}
ai:
	if guarded && uint64(be) >= m.MaxMem || !guarded && uint64(be)|(m.MemSize.Load()-uint64(be+4)) >= 1<<48 {
		panic(oob{})
	}
	a9 = *(*int32)(unsafe.Add(a, uint64(be)))
	*(*int32)(unsafe.Add(a, uint64(be))) = a9 + 1
	if guarded && uint64(z+821760) >= m.MaxMem || !guarded && uint64(z+821760)|(m.MemSize.Load()-uint64(z+821760+4)) >= 1<<48 {
		panic(oob{})
	}
	ki = *(*int32)(unsafe.Add(a, uint64(z+821760)))
	if guarded && uint64(c+1276+base.I64_extend_i32_u(a9)<<2) >= m.MaxMem || !guarded && uint64(c+1276+base.I64_extend_i32_u(a9)<<2)|(m.MemSize.Load()-uint64(c+1276+base.I64_extend_i32_u(a9)<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c+1276+base.I64_extend_i32_u(a9)<<2))) = ki
	gj = z + 8
	if gj != 0 {
		z = gj
		goto ag
	}
aj:
	m.StepsLeft = b - 1
	dO = Fn10189(m, k+16)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c))) = dO
	if 18446744073709547521 <= uint64(dO) {
		goto ak
	}
	bf = c + 1176
	gk = 0
	if !guarded && uint64(bf)|(m.MemSize.Load()-uint64(bf+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bf))) = gk
	if !guarded && uint64(c+1192)|(m.MemSize.Load()-uint64(c+1192+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+1192))) = gk
	*(*int32)(unsafe.Add(a, uint64(c+1184))) = 0
	ap = 0
	if !guarded && uint64(c+1200)|(m.MemSize.Load()-uint64(c+1200+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c+1200))) = ap
	bg = c + 1208
	if !guarded && uint64(bg)|(m.MemSize.Load()-uint64(bg+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bg))) = bg
	if !guarded && uint64(c+1216)|(m.MemSize.Load()-uint64(c+1216+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+1216))) = bg
	bh = c + 1296
	fk = 1
	lD = m.G0
	ad = lD - 16
	m.G0 = ad
	base.MemoryFill64(m, bh, ap, int64(80))
	cq = m.G1
	if guarded && uint64(cq+12) >= m.MaxMem || !guarded && uint64(cq+12)|(m.MemSize.Load()-uint64(cq+12+4)) >= 1<<48 {
		panic(oob{})
	}
	cr = int64(*(*uint32)(unsafe.Add(a, uint64(cq+12))))
	if guarded && uint64(cr<<3+12018992) >= m.MaxMem || !guarded && uint64(cr<<3+12018992)|(m.MemSize.Load()-uint64(cr<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	lE = *(*int64)(unsafe.Add(a, uint64(cr<<3+12018992)))
	switch fk {
	case 0:
		goto al
	case 1:
		ba = ap
		goto i
	default:
	case 7:
		goto am
	case 11:
		goto an
	}
	if guarded && uint64(ad) >= m.MaxMem || !guarded && uint64(ad)|(m.MemSize.Load()-uint64(ad+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(ad))) = fk
	m.StepsLeft = b - 1
	Fn427(m, 193836, 1880, 193928, ad)
	a = m.M
	b = m.StepsLeft
	ba = ap
i:
	if !guarded && uint64(bh)|(m.MemSize.Load()-uint64(bh+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bh))) = bh
	fl = 0
	if !guarded && uint64(c+1356)|(m.MemSize.Load()-uint64(c+1356+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c+1356))) = uint8(fl)
	*(*uint8)(unsafe.Add(a, uint64(c+1355))) = uint8(fl)
	*(*uint8)(unsafe.Add(a, uint64(c+1354))) = uint8(ap)
	gl = 0
	*(*int64)(unsafe.Add(a, uint64(c+1328))) = gl
	*(*int64)(unsafe.Add(a, uint64(c+1320))) = gl
	*(*int64)(unsafe.Add(a, uint64(c+1344))) = lE + 105152 + base.I64_extend_i32_u(ba|ap)<<6 + 128
	if !guarded && uint64(c+1368)|(m.MemSize.Load()-uint64(c+1368+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+1368))) = 5845
	m.G0 = ad + 16
	gm = c + 1240
	gn = 0
	*(*int64)(unsafe.Add(a, uint64(gm))) = gn
	*(*int64)(unsafe.Add(a, uint64(c+1248))) = gn
	*(*int32)(unsafe.Add(a, uint64(c+1256))) = 0
	*(*int32)(unsafe.Add(a, uint64(c+1236))) = 1
	*(*int64)(unsafe.Add(a, uint64(c+1224))) = 2061584302720
	cf = *(*int32)(unsafe.Add(a, uint64(c+1276)))
	*(*int32)(unsafe.Add(a, uint64(c+1232))) = cf
	fm = 640
	dm = 460800
	if cf == 842093913 {
		dn = fm
		do = dm
		goto w
	}
	if cf == 842094158 {
		dn = fm
		do = dm
		goto w
	}
	if cf == 875967048 {
		fn = dm
		goto ao
	}
	dn = 1280
	do = 614400
w:
	*(*int32)(unsafe.Add(a, uint64(gm))) = dn
	fn = do
ao:
	*(*int64)(unsafe.Add(a, uint64(c+1268))) = 128849018882
	*(*int64)(unsafe.Add(a, uint64(c+1260))) = 8589934593
	*(*int32)(unsafe.Add(a, uint64(c+1248))) = 8
	*(*int32)(unsafe.Add(a, uint64(c+1244))) = fn
	F = *(*int64)(unsafe.Add(a, uint64(c)))
	gp = 16
	R = F + gp
	lF = m.G0
	K = lF - gp
	m.G0 = K
	L = c + 8
	if L == 0 {
		aq = -22
		goto j
	}
	cg = 0
	*(*int32)(unsafe.Add(a, uint64(c+40))) = cg
	dP = c + 24
	*(*int64)(unsafe.Add(a, uint64(dP))) = dP
	*(*int64)(unsafe.Add(a, uint64(c+32))) = dP
	gq = c + 96
	dQ = 0
	*(*int64)(unsafe.Add(a, uint64(gq)+8)) = dQ
	*(*int64)(unsafe.Add(a, uint64(gq))) = dQ
	*(*int32)(unsafe.Add(a, uint64(c+112))) = 1
	if R == dQ {
		goto ap
	}
	m.StepsLeft = b - 1
	lG = Fn16291(m, R)
	a = m.M
	b = m.StepsLeft
ap:
	*(*int64)(unsafe.Add(a, uint64(L))) = R
	gr = c + 44
	fo = int32(*(*uint8)(unsafe.Add(a, uint64(gr))))
	if R == 0 {
		goto aq
	}
	if fo == 0 {
		goto ar
	}
as:
	bi = F + 136
	if guarded && uint64(bi) >= m.MaxMem || !guarded && uint64(bi)|(m.MemSize.Load()-uint64(bi+8)) >= 1<<48 {
		panic(oob{})
	}
	lK = *(*int64)(unsafe.Add(a, uint64(bi)))
	if lK != 0 {
		aq = cg
		goto j
	}
	*(*int64)(unsafe.Add(a, uint64(bi))) = L
	aq = cg
j:
	m.G0 = K + 16
	if aq == 0 {
		goto at
	}
	a8 = c
	kb = k
	gc = aq
au:
	if guarded && uint64(a8) >= m.MaxMem || !guarded && uint64(a8)|(m.MemSize.Load()-uint64(a8+8)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(a, uint64(a8)))
	if y == 0 {
		goto x
	}
	if 18446744073709547520 < uint64(y) {
		goto x
	}
	kc = y + 16
	m.StepsLeft = b - 1
	Fn10035(m, kc)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(y+12) >= m.MaxMem || !guarded && uint64(y+12)|(m.MemSize.Load()-uint64(y+12+1)) >= 1<<48 {
		panic(oob{})
	}
	lw = int32(*(*uint8)(unsafe.Add(a, uint64(y+12))))
	if lw == 1 {
		goto av
	}
aw:
	dj = y + 496
	if !guarded && uint64(dj)|(m.MemSize.Load()-uint64(dj+4)) >= 1<<48 {
		panic(oob{})
	}
	gd = *(*int32)(unsafe.Add(a, uint64(dj)))
	if gd != 0 {
		goto ax
	}
ay:
	m.StepsLeft = b - 1
	Fn4065(m, kc)
	a = m.M
	b = m.StepsLeft
x:
	kg = a8
	kh = kb
	gf = gc
az:
	m.StepsLeft = b - 1
	Fn3483(m, kg)
	a = m.M
	b = m.StepsLeft
	dk = kh
	cp = gf
l:
	m.G0 = dk + 112
	m.StepsLeft = b
	return cp
ae:
	gh = 0
	lA = m.G0
	gi = 16
	ar = lA - gi
	m.G0 = ar
	if guarded && uint64(ar) >= m.MaxMem || !guarded && uint64(ar)|(m.MemSize.Load()-uint64(ar+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ar)+8)) = gh
	m.StepsLeft = b - 1
	Fn1592(m, 821688, gh)
	a = m.M
	b = m.StepsLeft
	m.G0 = ar + gi
	dk = k
	cp = dl
	goto l
af:
	dk = k
	cp = -12
	goto l
ah:
	if guarded && uint64(z+821764) >= m.MaxMem || !guarded && uint64(z+821764)|(m.MemSize.Load()-uint64(z+821764+4)) >= 1<<48 {
		panic(oob{})
	}
	lC = int64(*(*uint32)(unsafe.Add(a, uint64(z+821764))))
	if gg&lC == 0 {
		goto aj
	}
	goto ai
ak:
	kg = c
	kh = k
	gf = base.I32_wrap_i64(dO)
	goto az
an:
	ba = 3
	goto i
am:
	ba = 2
	goto i
al:
	ba = 1
	goto i
aq:
	if fo != 0 {
		aq = cg
		goto j
	}
	gs = 0
	m.StepsLeft = b - 1
	Fn427(m, 791136, 30, gs, gs)
	a = m.M
	b = m.StepsLeft
	aq = -22
	goto j
ar:
	if guarded && uint64(F+120) >= m.MaxMem || !guarded && uint64(F+120)|(m.MemSize.Load()-uint64(F+120+8)) >= 1<<48 {
		panic(oob{})
	}
	cs = *(*int64)(unsafe.Add(a, uint64(F+120)))
	if guarded && uint64(cs) >= m.MaxMem || !guarded && uint64(cs)|(m.MemSize.Load()-uint64(cs+8)) >= 1<<48 {
		panic(oob{})
	}
	lH = *(*int64)(unsafe.Add(a, uint64(cs)))
	if guarded && uint64(F+96) >= m.MaxMem || !guarded && uint64(F+96)|(m.MemSize.Load()-uint64(F+96+8)) >= 1<<48 {
		panic(oob{})
	}
	gt = *(*int64)(unsafe.Add(a, uint64(F+96)))
	if gt == 0 {
		goto aA
	}
	gu = gt
aB:
	if guarded && uint64(K) >= m.MaxMem || !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(K)+8)) = gu
	*(*int64)(unsafe.Add(a, uint64(K))) = lH
	lJ = m.G0
	gv = 16
	as = lJ - gv
	m.G0 = as
	if guarded && uint64(as) >= m.MaxMem || !guarded && uint64(as)|(m.MemSize.Load()-uint64(as+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(as)+8)) = K
	m.StepsLeft = b - 1
	kj = Fn16426(m, gr, 36, 791174, K)
	a = m.M
	b = m.StepsLeft
	m.G0 = as + gv
	goto as
aA:
	if guarded && uint64(R) >= m.MaxMem || !guarded && uint64(R)|(m.MemSize.Load()-uint64(R+8)) >= 1<<48 {
		panic(oob{})
	}
	lI = *(*int64)(unsafe.Add(a, uint64(R)))
	gu = lI
	goto aB
at:
	fp = *(*int32)(unsafe.Add(a, uint64(c+1292)))
	if fp == 0 {
		goto y
	}
	if guarded {
		if uint64(c)+1276 >= m.MaxMem {
			panic(oob{})
		}
	}
	bj = 0
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(bj+c+1276)|(m.MemSize.Load()-uint64(bj+c+1276+4)) >= 1<<48 {
		panic(oob{})
	}
	kk = *(*int32)(unsafe.Add(a, uint64(bj+c+1276)))
	if kk != 875967048 {
		goto aD
	}
	p = c + 1424
	gx = 0
	if !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(p))) = gx
	if !guarded && uint64(c+1440)|(m.MemSize.Load()-uint64(c+1440+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+1440))) = gx
	*(*int32)(unsafe.Add(a, uint64(c+1432))) = 0
	bk = c + 1456
	if !guarded && uint64(bk)|(m.MemSize.Load()-uint64(bk+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bk))) = bk
	if !guarded && uint64(c+1464)|(m.MemSize.Load()-uint64(c+1464+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+1464))) = bk
	*(*int64)(unsafe.Add(a, uint64(c+1448))) = p
	kl = 1
	if !guarded && uint64(c+1520)|(m.MemSize.Load()-uint64(c+1520+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(c+1520))) = uint16(kl)
	dR = c + 1472
	*(*int64)(unsafe.Add(a, uint64(dR))) = dR
	*(*int64)(unsafe.Add(a, uint64(c+1480))) = dR
	m.StepsLeft = b - 1
	gy = Fn3516(m, 8, 3520, -1)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(c+1496))) = gy
	if gy == 0 {
		goto aE
	}
	fq = 0
aF:
	if !guarded && uint64(c+1524)|(m.MemSize.Load()-uint64(c+1524+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c+1524))) = fq
	bl = c + 1536
	if !guarded && uint64(bl)|(m.MemSize.Load()-uint64(bl+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bl))) = bl
	if !guarded && uint64(c+1544)|(m.MemSize.Load()-uint64(c+1544+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+1544))) = bl
	at = 0
	if !guarded && uint64(c+1592)|(m.MemSize.Load()-uint64(c+1592+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+1592))) = at
	*(*int64)(unsafe.Add(a, uint64(c+1576))) = at
	km = 0
	*(*uint8)(unsafe.Add(a, uint64(c+1528))) = uint8(km)
	dS = c + 1552
	*(*int64)(unsafe.Add(a, uint64(dS))) = dS
	*(*int64)(unsafe.Add(a, uint64(c+1560))) = dS
	ct = c + 1624
	dT = 821784
	dU = 1
	m.StepsLeft = b - 1
	lL = Fn11440(m, p, dT, 10029519, 50000, 20000000, dU, 1000000)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(ct)|(m.MemSize.Load()-uint64(ct+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ct))) = lL
	cu = c + 1632
	m.StepsLeft = b - 1
	lM = Fn11440(m, p, dT, 10029515, dU, 1000, dU, 30)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(cu)|(m.MemSize.Load()-uint64(cu+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cu))) = lM
	m.StepsLeft = b - 1
	lN = Fn11440(m, p, dT, 10029541, at, at, at, at)
	a = m.M
	b = m.StepsLeft
	fr = *(*int32)(unsafe.Add(a, uint64(c+1524)))
	if fr != 0 {
		goto aG
	}
	kn = 257
	if !guarded && uint64(c+1640)|(m.MemSize.Load()-uint64(c+1640+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(c+1640))) = uint16(kn)
	lO = int64(*(*uint32)(unsafe.Add(a, uint64(c+1272))))
	lP = int64(*(*uint32)(unsafe.Add(a, uint64(c+1228))))
	lQ = int64(*(*uint32)(unsafe.Add(a, uint64(c+1224))))
	dV = base.I64_div_u_s(lO*(lP*lQ), int64(10))
	A = *(*int64)(unsafe.Add(a, uint64(c+1624)))
	if A != 0 {
		goto aH
	}
aI:
	cD = c + 1642
	ku = 1
	if !guarded && uint64(cD)|(m.MemSize.Load()-uint64(cD+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cD))) = uint8(ku)
	if p != 0 {
		goto aJ
	}
aK:
	*(*int64)(unsafe.Add(a, uint64(c+624))) = p
	kG = 0
	*(*uint8)(unsafe.Add(a, uint64(cD))) = uint8(kG)
	if !guarded && m.MemSize.Load() < uint64(_consts[49]) {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, _consts[50])) = 5846
	*(*int64)(unsafe.Add(a, _consts[51])) = 5847
y:
	B = c + 824
	*(*int64)(unsafe.Add(a, uint64(B))) = 90194313217
	*(*int32)(unsafe.Add(a, uint64(c+908))) = 1112
	*(*int64)(unsafe.Add(a, uint64(c+896))) = c
	*(*int64)(unsafe.Add(a, uint64(c+872))) = 821808
	l8 = *(*int64)(unsafe.Add(a, uint64(c)))
	*(*int64)(unsafe.Add(a, uint64(c+832))) = l8 + 16
	gN = 12079328
	base.MemoryCopy64(m, gN, int64(819144), int64(112))
	if !guarded && m.MemSize.Load() < uint64(_consts[52]) {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, _consts[53])) = 5848
	*(*int64)(unsafe.Add(a, _consts[54])) = 5849
	*(*int64)(unsafe.Add(a, _consts[55])) = 5850
	*(*int64)(unsafe.Add(a, _consts[56])) = 5851
	*(*int32)(unsafe.Add(a, uint64(c+912))) = 8192
	*(*int64)(unsafe.Add(a, uint64(c+880))) = gN
	*(*int32)(unsafe.Add(a, uint64(c+924))) = 2
	*(*int64)(unsafe.Add(a, uint64(c+856))) = bf
	if B == 0 {
		goto aL
	}
	fz = *(*int32)(unsafe.Add(a, uint64(c+912)))
	if fz&-516097 != 0 {
		goto aM
	}
	if fz&57344 == 0 {
		goto aN
	}
aO:
	gR = c + 908
	kH = *(*int32)(unsafe.Add(a, uint64(gR)))
	if kH == 0 {
		goto aP
	}
aQ:
	if guarded && uint64(B - -64) >= m.MaxMem || !guarded && uint64(B - -64)|(m.MemSize.Load()-uint64(B - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(B - -64))) = 820544
	gS = c + 1120
	kI = int32(*(*uint16)(unsafe.Add(a, uint64(gS))))
	fA = *(*int32)(unsafe.Add(a, uint64(B)))
	if uint32(fA-9) < 2 {
		goto aR
	}
	fB = 0
aS:
	fC = kI&-353 | fB
	bb = fA - 2
	if uint32(bb) <= 12 {
		goto aT
	}
	fD = fC
aU:
	gT = c + 848
	kK = int32(*(*uint16)(unsafe.Add(a, uint64(gT))))
	kL = kK | 16
	*(*uint16)(unsafe.Add(a, uint64(gT))) = uint16(kL)
	kM = *(*int32)(unsafe.Add(a, uint64(c+912)))
	if kM&57344 == 16384 {
		goto aV
	}
	fE = 0
aW:
	kN = fE | fD
	*(*uint16)(unsafe.Add(a, uint64(gS))) = uint16(kN)
	kO = 0
	*(*uint8)(unsafe.Add(a, uint64(c+1144))) = uint8(kO)
	l9 = m.G0
	N = l9 - 16
	m.G0 = N
	gU = c + 1040
	fF = *(*int32)(unsafe.Add(a, uint64(gU)))
	if fF != 0 {
		goto aX
	}
	ch = 32
aY:
	if 32768 <= uint32(ch) {
		goto aZ
	}
	ci = ch
a0:
	*(*int32)(unsafe.Add(a, uint64(gU))) = ci
	if B == 0 {
		goto a1
	}
	V = *(*int64)(unsafe.Add(a, uint64(c+872)))
	if V == 0 {
		goto a2
	}
	ma = *(*int64)(unsafe.Add(a, uint64(c+880)))
	if ma == 0 {
		goto a3
	}
	kP = *(*int32)(unsafe.Add(a, uint64(B)))
	if kP == 0 {
		goto a4
	}
	kQ = *(*int32)(unsafe.Add(a, uint64(c+828)))
	if kQ == 0 {
		goto a5
	}
	if guarded && uint64(V) >= m.MaxMem || !guarded && uint64(V)|(m.MemSize.Load()-uint64(V+8)) >= 1<<48 {
		panic(oob{})
	}
	mb = *(*int64)(unsafe.Add(a, uint64(V)))
	if mb == 0 {
		goto a6
	}
	if !guarded && uint64(V+80)|(m.MemSize.Load()-uint64(V+80+8)) >= 1<<48 {
		panic(oob{})
	}
	mc = *(*int64)(unsafe.Add(a, uint64(V+80)))
	if mc == 0 {
		goto a7
	}
	if uint32(ch) <= 31 {
		goto a8
	}
	cj = *(*int32)(unsafe.Add(a, uint64(c+920)))
	if uint32(ci) < uint32(cj) {
		goto a9
	}
	fG = int32(*(*uint16)(unsafe.Add(a, uint64(c+848))))
	if fG&96 == 64 {
		goto ba
	}
	if cj == 0 {
		goto z
	}
	if fG&32 == 0 {
		goto z
	}
	g5 = 0
	m.StepsLeft = b - 1
	Fn427(m, 813329, 2629, g5, g5)
	a = m.M
	b = m.StepsLeft
	o = -22
a:
	m.G0 = N + 16
	cl = o
A:
	if cl != 0 {
		dM = cl
		goto m
	}
	i = c + 648
	W = 821584
	he = 64
	d2 = 0
	if (i|W)&7 != d2 {
		hh = he
		ax = d2
		goto bb
	}
	if guarded {
		if uint64(_consts[57]) >= m.MaxMem {
			panic(oob{})
		}
	}
	d3 = he
	n = d2
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(W+n)|(m.MemSize.Load()-uint64(W+n+8)) >= 1<<48 {
		panic(oob{})
	}
	bw = *(*int64)(unsafe.Add(a, uint64(W+n)))
	d4 = (bw ^ -1) & (bw - 72340172838076673) & -9187201950435737472
	if d4 != 0 {
		goto bd
	}
	if d3 == 8 {
		goto be
	}
	if guarded && uint64(i+n) >= m.MaxMem || !guarded && uint64(i+n)|(m.MemSize.Load()-uint64(i+n+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(i+n))) = bw
	hf = 8
	hg = n + hf
	d5 = d3 - hf
	if 7 < uint64(d5) {
		d3 = d5
		n = hg
		goto bc
	}
	hh = d5
	ax = hg
bb:
	bx = hh - 1
	d6 = bx
	G = ax
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d6 == 0 {
		goto bg
	}
	if guarded && uint64(W+G) >= m.MaxMem || !guarded && uint64(W+G)|(m.MemSize.Load()-uint64(W+G+1)) >= 1<<48 {
		panic(oob{})
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint64(W+G))))
	if guarded && uint64(i+G) >= m.MaxMem || !guarded && uint64(i+G)|(m.MemSize.Load()-uint64(i+G+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(i+G))) = uint8(fN)
	hi = 1
	if fN != 0 {
		d6 = d6 - hi
		G = G + hi
		goto bf
	}
n:
	*(*int64)(unsafe.Add(a, uint64(c+784))) = 2278904
	hj = 128
	d7 = c + hj
	*(*int64)(unsafe.Add(a, uint64(d7))) = 821904
	hk = c + 776
	*(*int64)(unsafe.Add(a, uint64(hk))) = 5852
	*(*int64)(unsafe.Add(a, uint64(c+816))) = bf
	*(*int32)(unsafe.Add(a, uint64(c+136))) = 83886081
	*(*int64)(unsafe.Add(a, uint64(c+632))) = B
	*(*int64)(unsafe.Add(a, uint64(c+608))) = L
	*(*int64)(unsafe.Add(a, uint64(c+264))) = c
	fO = 0
	mf = m.G0
	d = mf - hj
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint64(c+720))) = -1
	mg = *(*int64)(unsafe.Add(a, uint64(hk)))
	if mg == 0 {
		goto bh
	}
	H = *(*int64)(unsafe.Add(a, uint64(c+608)))
	if H == 0 {
		goto bi
	}
	kY = *(*int32)(unsafe.Add(a, uint64(c+136)))
	if kY == 0 {
		goto bj
	}
	O = *(*int64)(unsafe.Add(a, uint64(d7)))
	if O == 0 {
		goto B
	}
	if guarded && uint64(O - -64) >= m.MaxMem || !guarded && uint64(O - -64)|(m.MemSize.Load()-uint64(O - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	mh = *(*int64)(unsafe.Add(a, uint64(O - -64)))
	if mh == 0 {
		goto B
	}
	if guarded && uint64(O+72) >= m.MaxMem || !guarded && uint64(O+72)|(m.MemSize.Load()-uint64(O+72+8)) >= 1<<48 {
		panic(oob{})
	}
	mi = *(*int64)(unsafe.Add(a, uint64(O+72)))
	if mi != 0 {
		goto bk
	}
B:
	ho = 0
	m.StepsLeft = b - 1
	Fn427(m, 773014, 935, ho, ho)
	a = m.M
	b = m.StepsLeft
	E = -22
b:
	m.G0 = d + 128
	if E != 0 {
		dM = E
		goto m
	}
	if !guarded && uint64(c+1624)|(m.MemSize.Load()-uint64(c+1624+8)) >= 1<<48 {
		panic(oob{})
	}
	qy = *(*int64)(unsafe.Add(a, uint64(c+1624)))
	jL = *(*int64)(unsafe.Add(a, uint64(c+224)))
	if jL == 0 {
		goto bl
	}
	jM = jL
bm:
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(k))) = jM
	if qy == 0 {
		goto bn
	}
	jN = 822044
bo:
	if !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(k)+8)) = jN
	qA = m.G0
	jO = 16
	a5 = qA - jO
	m.G0 = a5
	if guarded && uint64(a5) >= m.MaxMem || !guarded && uint64(a5)|(m.MemSize.Load()-uint64(a5+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a5)+8)) = k
	m.StepsLeft = b - 1
	Fn1592(m, 821984, k)
	a = m.M
	b = m.StepsLeft
	m.G0 = a5 + jO
	dk = k
	cp = 0
	goto l
m:
	if !guarded && uint64(c+1624)|(m.MemSize.Load()-uint64(c+1624+8)) >= 1<<48 {
		panic(oob{})
	}
	qI = *(*int64)(unsafe.Add(a, uint64(c+1624)))
	if qI != 0 {
		goto bp
	}
bq:
	if L == 0 {
		goto C
	}
	lm = int32(*(*uint8)(unsafe.Add(a, uint64(c+44))))
	if lm == 0 {
		goto C
	}
	fe = *(*int64)(unsafe.Add(a, uint64(L)))
	if fe != 0 {
		goto br
	}
bs:
	fg = c + 24
	j0 = *(*int64)(unsafe.Add(a, uint64(fg)))
	if j0 != fg {
		goto bt
	}
bu:
	lv = 0
	*(*uint8)(unsafe.Add(a, uint64(c+44))) = uint8(lv)
C:
	a8 = c
	kb = k
	gc = dM
	goto au
aG:
	if p == 0 {
		goto D
	}
	qB = *(*int64)(unsafe.Add(a, uint64(c+1496)))
	if qB != 0 {
		goto bv
	}
D:
	jU = 0
	*(*int64)(unsafe.Add(a, uint64(ct))) = jU
	*(*int64)(unsafe.Add(a, uint64(cu))) = jU
	dM = fr
	goto m
aD:
	gw = bj + 4
	if gw != base.I64_extend_i32_u(fp)<<2 {
		bj = gw
		goto aC
	}
	goto y
aE:
	fq = -12
	goto aF
aH:
	fs = 1
	if !guarded && uint64(c+1642)|(m.MemSize.Load()-uint64(c+1642+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c+1642))) = uint8(fs)
	ko = int32(*(*uint8)(unsafe.Add(a, uint64(c+1640))))
	if ko == fs {
		goto bw
	}
bx:
	kp = int32(*(*uint8)(unsafe.Add(a, uint64(c+1641))))
	if kp == 1 {
		goto by
	}
bz:
	kr = 0
	*(*uint8)(unsafe.Add(a, uint64(c+1642))) = uint8(kr)
	dW = c + 1624
	cz = *(*int64)(unsafe.Add(a, uint64(dW)))
	T = 32
	if guarded && uint64(cz+T) >= m.MaxMem || !guarded && uint64(cz+T)|(m.MemSize.Load()-uint64(cz+T+8)) >= 1<<48 {
		panic(oob{})
	}
	cA = *(*int64)(unsafe.Add(a, uint64(cz+T)))
	U = 24
	if guarded && uint64(cA+U) >= m.MaxMem || !guarded && uint64(cA+U)|(m.MemSize.Load()-uint64(cA+U+8)) >= 1<<48 {
		panic(oob{})
	}
	lV = *(*int64)(unsafe.Add(a, uint64(cA+U)))
	m.StepsLeft = b - 1
	Fn1488(m, lV)
	a = m.M
	b = m.StepsLeft
	lW = *(*int64)(unsafe.Add(a, uint64(dW)))
	gE = c + 1232
	ks = *(*int32)(unsafe.Add(a, uint64(gE)))
	ft = 875967048
	m.StepsLeft = b - 1
	Fn11443(m, lW, base.B2i32(ks == ft))
	a = m.M
	b = m.StepsLeft
	lX = *(*int64)(unsafe.Add(a, uint64(c+1632)))
	kt = *(*int32)(unsafe.Add(a, uint64(gE)))
	m.StepsLeft = b - 1
	Fn11443(m, lX, base.B2i32(kt == ft))
	a = m.M
	b = m.StepsLeft
	cB = *(*int64)(unsafe.Add(a, uint64(dW)))
	if guarded && uint64(cB+T) >= m.MaxMem || !guarded && uint64(cB+T)|(m.MemSize.Load()-uint64(cB+T+8)) >= 1<<48 {
		panic(oob{})
	}
	cC = *(*int64)(unsafe.Add(a, uint64(cB+T)))
	if guarded && uint64(cC+U) >= m.MaxMem || !guarded && uint64(cC+U)|(m.MemSize.Load()-uint64(cC+U+8)) >= 1<<48 {
		panic(oob{})
	}
	lY = *(*int64)(unsafe.Add(a, uint64(cC+U)))
	m.StepsLeft = b - 1
	Fn1491(m, lY)
	a = m.M
	b = m.StepsLeft
	goto aI
bw:
	if guarded && uint64(A+104) >= m.MaxMem || !guarded && uint64(A+104)|(m.MemSize.Load()-uint64(A+104+8)) >= 1<<48 {
		panic(oob{})
	}
	gz = *(*int64)(unsafe.Add(a, uint64(A+104)))
	if guarded && uint64(A+96) >= m.MaxMem || !guarded && uint64(A+96)|(m.MemSize.Load()-uint64(A+96+8)) >= 1<<48 {
		panic(oob{})
	}
	gA = *(*int64)(unsafe.Add(a, uint64(A+96)))
	bm = A + 32
	if guarded && uint64(bm) >= m.MaxMem || !guarded && uint64(bm)|(m.MemSize.Load()-uint64(bm+8)) >= 1<<48 {
		panic(oob{})
	}
	cv = *(*int64)(unsafe.Add(a, uint64(bm)))
	if guarded && uint64(cv+24) >= m.MaxMem || !guarded && uint64(cv+24)|(m.MemSize.Load()-uint64(cv+24+8)) >= 1<<48 {
		panic(oob{})
	}
	lR = *(*int64)(unsafe.Add(a, uint64(cv+24)))
	m.StepsLeft = b - 1
	Fn1488(m, lR)
	a = m.M
	b = m.StepsLeft
	if uint64(gA) < uint64(dV) {
		goto bA
	}
	gB = gA
bB:
	if uint64(dV) < uint64(gz) {
		goto bC
	}
	gC = gz
bD:
	m.StepsLeft = b - 1
	Fn11456(m, A, base.I32_wrap_i64(gC))
	a = m.M
	b = m.StepsLeft
	cw = *(*int64)(unsafe.Add(a, uint64(bm)))
	if guarded && uint64(cw+24) >= m.MaxMem || !guarded && uint64(cw+24)|(m.MemSize.Load()-uint64(cw+24+8)) >= 1<<48 {
		panic(oob{})
	}
	lS = *(*int64)(unsafe.Add(a, uint64(cw+24)))
	m.StepsLeft = b - 1
	Fn1491(m, lS)
	a = m.M
	b = m.StepsLeft
	goto bx
bA:
	gB = dV
	goto bB
bC:
	gC = gB
	goto bD
by:
	kq = *(*int32)(unsafe.Add(a, uint64(c+1272)))
	gD = *(*int64)(unsafe.Add(a, uint64(c+1632)))
	bn = gD + 32
	if guarded && uint64(bn) >= m.MaxMem || !guarded && uint64(bn)|(m.MemSize.Load()-uint64(bn+8)) >= 1<<48 {
		panic(oob{})
	}
	cx = *(*int64)(unsafe.Add(a, uint64(bn)))
	S = 24
	if guarded && uint64(cx+S) >= m.MaxMem || !guarded && uint64(cx+S)|(m.MemSize.Load()-uint64(cx+S+8)) >= 1<<48 {
		panic(oob{})
	}
	lT = *(*int64)(unsafe.Add(a, uint64(cx+S)))
	m.StepsLeft = b - 1
	Fn1488(m, lT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn11456(m, gD, kq)
	a = m.M
	b = m.StepsLeft
	cy = *(*int64)(unsafe.Add(a, uint64(bn)))
	if guarded && uint64(cy+S) >= m.MaxMem || !guarded && uint64(cy+S)|(m.MemSize.Load()-uint64(cy+S+8)) >= 1<<48 {
		panic(oob{})
	}
	lU = *(*int64)(unsafe.Add(a, uint64(cy+S)))
	m.StepsLeft = b - 1
	Fn1491(m, lU)
	a = m.M
	b = m.StepsLeft
	goto bz
aJ:
	gF = c + 1448
	bo = *(*int64)(unsafe.Add(a, uint64(gF)))
	gG = 0
	lZ = m.G1
	if guarded && uint64(bo) >= m.MaxMem || !guarded && uint64(bo)|(m.MemSize.Load()-uint64(bo+8)) >= 1<<48 {
		panic(oob{})
	}
	l0 = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(bo))), base.Ui64(gG), base.Ui64(lZ)))
	if l0 != gG {
		goto bE
	}
bF:
	if p == 0 {
		goto o
	}
	au = c + 1456
	dX = *(*int64)(unsafe.Add(a, uint64(au)))
	if dX != au {
		goto bG
	}
	dY = dX
bH:
	if dY == au {
		goto o
	}
	j = dY
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(j+52) >= m.MaxMem || !guarded && uint64(j+52)|(m.MemSize.Load()-uint64(j+52+1)) >= 1<<48 {
		panic(oob{})
	}
	kw = int32(*(*uint8)(unsafe.Add(a, uint64(j+52))))
	if kw&1 != 0 {
		goto d
	}
	if !guarded && uint64(j+88)|(m.MemSize.Load()-uint64(j+88+4)) >= 1<<48 {
		panic(oob{})
	}
	kx = *(*int32)(unsafe.Add(a, uint64(j+88)))
	if kx == 4 {
		goto d
	}
	if !guarded && uint64(j+168)|(m.MemSize.Load()-uint64(j+168+1)) >= 1<<48 {
		panic(oob{})
	}
	ky = int32(*(*uint8)(unsafe.Add(a, uint64(j+168))))
	if ky&4 != 0 {
		goto d
	}
	if guarded && uint64(j+40) >= m.MaxMem || !guarded && uint64(j+40)|(m.MemSize.Load()-uint64(j+40+8)) >= 1<<48 {
		panic(oob{})
	}
	cE = *(*int64)(unsafe.Add(a, uint64(j+40)))
	if guarded && uint64(cE) >= m.MaxMem || !guarded && uint64(cE)|(m.MemSize.Load()-uint64(cE+8)) >= 1<<48 {
		panic(oob{})
	}
	ae = *(*int64)(unsafe.Add(a, uint64(cE)))
	bq = ae + 48
	if guarded && uint64(bq) >= m.MaxMem || !guarded && uint64(bq)|(m.MemSize.Load()-uint64(bq+4)) >= 1<<48 {
		panic(oob{})
	}
	fu = *(*int32)(unsafe.Add(a, uint64(bq)))
	if fu != 0 {
		goto bJ
	}
bK:
	if !guarded && uint64(ae+56)|(m.MemSize.Load()-uint64(ae+56+8)) >= 1<<48 {
		panic(oob{})
	}
	bu = *(*int64)(unsafe.Add(a, uint64(ae+56)))
	if bu == 0 {
		goto d
	}
	if guarded && uint64(bu+16) >= m.MaxMem || !guarded && uint64(bu+16)|(m.MemSize.Load()-uint64(bu+16+8)) >= 1<<48 {
		panic(oob{})
	}
	gK = *(*int64)(unsafe.Add(a, uint64(bu+16)))
	if gK == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	kF = m.T0[gK].(func(*base.Module, int64) int32)(m, ae)
	a = m.M
	b = m.StepsLeft
	if kF != 0 {
		goto o
	}
d:
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	gL = *(*int64)(unsafe.Add(a, uint64(j)))
	if gL != au {
		j = gL
		goto bI
	}
o:
	bv = *(*int64)(unsafe.Add(a, uint64(gF)))
	l6 = 0
	gM = m.G1
	if guarded && uint64(bv) >= m.MaxMem || !guarded && uint64(bv)|(m.MemSize.Load()-uint64(bv+8)) >= 1<<48 {
		panic(oob{})
	}
	l7 = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(bv))), base.Ui64(gM), base.Ui64(l6)))
	if l7 != gM {
		goto bL
	}
bM:
	goto aK
bE:
	m.StepsLeft = b - 1
	Fn1489(m, bo)
	a = m.M
	b = m.StepsLeft
	goto bF
bG:
	av = dX
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = av + 52
	if guarded && uint64(bp) >= m.MaxMem || !guarded && uint64(bp)|(m.MemSize.Load()-uint64(bp+4)) >= 1<<48 {
		panic(oob{})
	}
	kv = *(*int32)(unsafe.Add(a, uint64(bp)))
	*(*int32)(unsafe.Add(a, uint64(bp))) = kv & -2
	if guarded && uint64(av) >= m.MaxMem || !guarded && uint64(av)|(m.MemSize.Load()-uint64(av+8)) >= 1<<48 {
		panic(oob{})
	}
	gH = *(*int64)(unsafe.Add(a, uint64(av)))
	if gH != au {
		av = gH
		goto bN
	}
	l1 = *(*int64)(unsafe.Add(a, uint64(au)))
	dY = l1
	goto bH
bJ:
	if guarded {
		if uint64(ae)+40 >= m.MaxMem {
			panic(oob{})
		}
	}
	fv = fu
	dp = 0
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = base.I64_extend_i32_s(dp) << 3
	br = ae + 40
	if !guarded && uint64(br)|(m.MemSize.Load()-uint64(br+8)) >= 1<<48 {
		panic(oob{})
	}
	cF = *(*int64)(unsafe.Add(a, uint64(br)))
	if guarded && uint64(u+cF) >= m.MaxMem || !guarded && uint64(u+cF)|(m.MemSize.Load()-uint64(u+cF+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(a, uint64(u+cF)))
	if g != 0 {
		goto bP
	}
	dq = fv
bQ:
	fy = dp + 1
	if uint32(fy) < uint32(dq) {
		fv = dq
		dp = fy
		goto bO
	}
	goto bK
bP:
	if guarded && uint64(g+53) >= m.MaxMem || !guarded && uint64(g+53)|(m.MemSize.Load()-uint64(g+53+1)) >= 1<<48 {
		panic(oob{})
	}
	kz = int32(*(*uint8)(unsafe.Add(a, uint64(g+53))))
	if kz&2 == 0 {
		goto bR
	}
	if !guarded && uint64(g+120)|(m.MemSize.Load()-uint64(g+120+4)) >= 1<<48 {
		panic(oob{})
	}
	fw = *(*int32)(unsafe.Add(a, uint64(g+120)))
	if !guarded && uint64(g+128)|(m.MemSize.Load()-uint64(g+128+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(g+128))) = fw
	fx = fw
bS:
	if !guarded && uint64(g+124)|(m.MemSize.Load()-uint64(g+124+4)) >= 1<<48 {
		panic(oob{})
	}
	kB = *(*int32)(unsafe.Add(a, uint64(g+124)))
	gI = base.I64_extend_i32_u(kB * fx)
	if gI != 0 {
		goto bT
	}
bU:
	cG = *(*int64)(unsafe.Add(a, uint64(br)))
	if guarded && uint64(cG+u) >= m.MaxMem || !guarded && uint64(cG+u)|(m.MemSize.Load()-uint64(cG+u+8)) >= 1<<48 {
		panic(oob{})
	}
	l4 = *(*int64)(unsafe.Add(a, uint64(cG+u)))
	gJ = 52
	bs = l4 + gJ
	if guarded && uint64(bs) >= m.MaxMem || !guarded && uint64(bs)|(m.MemSize.Load()-uint64(bs+4)) >= 1<<48 {
		panic(oob{})
	}
	kC = *(*int32)(unsafe.Add(a, uint64(bs)))
	*(*int32)(unsafe.Add(a, uint64(bs))) = kC | 2
	cH = *(*int64)(unsafe.Add(a, uint64(br)))
	if guarded && uint64(cH+u) >= m.MaxMem || !guarded && uint64(cH+u)|(m.MemSize.Load()-uint64(cH+u+8)) >= 1<<48 {
		panic(oob{})
	}
	l5 = *(*int64)(unsafe.Add(a, uint64(cH+u)))
	bt = l5 + gJ
	if guarded && uint64(bt) >= m.MaxMem || !guarded && uint64(bt)|(m.MemSize.Load()-uint64(bt+4)) >= 1<<48 {
		panic(oob{})
	}
	kD = *(*int32)(unsafe.Add(a, uint64(bt)))
	*(*int32)(unsafe.Add(a, uint64(bt))) = kD | 1
	kE = *(*int32)(unsafe.Add(a, uint64(bq)))
	dq = kE
	goto bQ
bR:
	if !guarded && uint64(g+128)|(m.MemSize.Load()-uint64(g+128+4)) >= 1<<48 {
		panic(oob{})
	}
	kA = *(*int32)(unsafe.Add(a, uint64(g+128)))
	fx = kA
	goto bS
bT:
	if !guarded && uint64(g+232)|(m.MemSize.Load()-uint64(g+232+8)) >= 1<<48 {
		panic(oob{})
	}
	l2 = *(*int64)(unsafe.Add(a, uint64(g+232)))
	if !guarded && uint64(g+240)|(m.MemSize.Load()-uint64(g+240+8)) >= 1<<48 {
		panic(oob{})
	}
	l3 = *(*int64)(unsafe.Add(a, uint64(g+240)))
	base.MemoryCopy64(m, l2, l3, gI)
	goto bU
bL:
	m.StepsLeft = b - 1
	Fn1492(m, bv)
	a = m.M
	b = m.StepsLeft
	goto bM
aL:
	gO = 0
	m.StepsLeft = b - 1
	Fn427(m, 820496, 901, gO, gO)
	a = m.M
	b = m.StepsLeft
	cl = -22
	goto A
aM:
	gP = 0
	m.StepsLeft = b - 1
	Fn427(m, 820496, 904, gP, gP)
	a = m.M
	b = m.StepsLeft
	cl = -22
	goto A
aN:
	gQ = 0
	m.StepsLeft = b - 1
	Fn427(m, 820496, 909, gQ, gQ)
	a = m.M
	b = m.StepsLeft
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint64(gR))) = 1072
	goto aQ
aR:
	fB = 32
	goto aS
aT:
	if guarded && uint64(base.I64_extend_i32_u(bb)<<1) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(bb)<<1)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(bb)<<1+int64(_consts[58]))) >= 1<<48 {
		panic(oob{})
	}
	kJ = int32(*(*uint16)(unsafe.Add(a, uint64(base.I64_extend_i32_u(bb)<<1)+uint64(_consts[59]))))
	fD = kJ | fC
	goto aU
aV:
	fE = 256
	goto aW
aX:
	ch = fF
	goto aY
aZ:
	ci = 32768
	goto a0
a1:
	gV = 0
	m.StepsLeft = b - 1
	Fn427(m, 813329, 2605, gV, gV)
	a = m.M
	b = m.StepsLeft
	o = -22
	goto a
a2:
	gW = 0
	m.StepsLeft = b - 1
	Fn427(m, 813329, 2606, gW, gW)
	a = m.M
	b = m.StepsLeft
	o = -22
	goto a
a3:
	gX = 0
	m.StepsLeft = b - 1
	Fn427(m, 813329, 2607, gX, gX)
	a = m.M
	b = m.StepsLeft
	o = -22
	goto a
a4:
	gY = 0
	m.StepsLeft = b - 1
	Fn427(m, 813329, 2608, gY, gY)
	a = m.M
	b = m.StepsLeft
	o = -22
	goto a
a5:
	gZ = 0
	m.StepsLeft = b - 1
	Fn427(m, 813329, 2609, gZ, gZ)
	a = m.M
	b = m.StepsLeft
	o = -22
	goto a
a6:
	g0 = 0
	m.StepsLeft = b - 1
	Fn427(m, 813329, 2610, g0, g0)
	a = m.M
	b = m.StepsLeft
	o = -22
	goto a
a7:
	g1 = 0
	m.StepsLeft = b - 1
	Fn427(m, 813329, 2611, g1, g1)
	a = m.M
	b = m.StepsLeft
	o = -22
	goto a
a8:
	g2 = 0
	m.StepsLeft = b - 1
	Fn427(m, 813329, 2614, g2, g2)
	a = m.M
	b = m.StepsLeft
	o = -22
	goto a
a9:
	g3 = 0
	m.StepsLeft = b - 1
	Fn427(m, 813329, 2615, g3, g3)
	a = m.M
	b = m.StepsLeft
	o = -22
	goto a
ba:
	g4 = 0
	m.StepsLeft = b - 1
	Fn427(m, 813329, 2618, g4, g4)
	a = m.M
	b = m.StepsLeft
	o = -22
	goto a
z:
	g6 = c + 924
	fH = *(*int32)(unsafe.Add(a, uint64(g6)))
	if uint32(fH) <= uint32(cj) {
		goto bV
	}
	fJ = fH
bW:
	if uint32(ci) < uint32(fJ) {
		goto bX
	}
	md = *(*int64)(unsafe.Add(a, uint64(c+856)))
	if md == 0 {
		goto bY
	}
	dZ = c + 1048
	*(*int64)(unsafe.Add(a, uint64(dZ))) = dZ
	*(*int64)(unsafe.Add(a, uint64(c+1056))) = dZ
	ck = 0
	*(*int32)(unsafe.Add(a, uint64(c+1088))) = ck
	d0 = c + 1072
	*(*int64)(unsafe.Add(a, uint64(d0))) = d0
	*(*int64)(unsafe.Add(a, uint64(c+1080))) = d0
	g9 = 0
	*(*int64)(unsafe.Add(a, uint64(c+992))) = g9
	*(*int64)(unsafe.Add(a, uint64(c+1008))) = g9
	*(*int32)(unsafe.Add(a, uint64(c+1000))) = ck
	*(*int32)(unsafe.Add(a, uint64(c+1096))) = 0
	d1 = c + 1104
	*(*int64)(unsafe.Add(a, uint64(d1))) = d1
	*(*int64)(unsafe.Add(a, uint64(c+1112))) = d1
	fK = 0
	*(*int32)(unsafe.Add(a, uint64(c+1016))) = fK
	ha = c + 908
	kR = *(*int32)(unsafe.Add(a, uint64(ha)))
	if kR == fK {
		goto bZ
	}
b0:
	kS = int32(*(*uint8)(unsafe.Add(a, uint64(c+848))))
	if kS&1 != 0 {
		goto b1
	}
	kT = int32(*(*uint8)(unsafe.Add(a, uint64(c+1120))))
	if kT&64 != 0 {
		goto b2
	}
	fL = 2
b3:
	fM = fL
b4:
	*(*int32)(unsafe.Add(a, uint64(c+1020))) = fM
	hb = c + 1144
	kU = int32(*(*uint8)(unsafe.Add(a, uint64(hb))))
	if kU != 0 {
		o = ck
		goto a
	}
	kV = int32(*(*uint16)(unsafe.Add(a, uint64(c+1120))))
	if guarded && uint64(N) >= m.MaxMem || !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(N)+8)) = B
	if kV&64 != 0 {
		goto b5
	}
	hc = 815990
b6:
	*(*int64)(unsafe.Add(a, uint64(N))) = hc
	me = m.G0
	hd = 16
	aw = me - hd
	m.G0 = aw
	if guarded && uint64(aw) >= m.MaxMem || !guarded && uint64(aw)|(m.MemSize.Load()-uint64(aw+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aw)+8)) = N
	m.StepsLeft = b - 1
	kW = Fn16426(m, hb, 32, 815980, N)
	a = m.M
	b = m.StepsLeft
	m.G0 = aw + hd
	o = ck
	goto a
bV:
	fI = cj + 1
	*(*int32)(unsafe.Add(a, uint64(g6))) = fI
	fJ = fI
	goto bW
bX:
	g7 = 0
	m.StepsLeft = b - 1
	Fn427(m, 813329, 2641, g7, g7)
	a = m.M
	b = m.StepsLeft
	o = -22
	goto a
bY:
	g8 = 0
	m.StepsLeft = b - 1
	Fn427(m, 813329, 2645, g8, g8)
	a = m.M
	b = m.StepsLeft
	o = -22
	goto a
bZ:
	*(*int32)(unsafe.Add(a, uint64(ha))) = 584
	goto b0
b1:
	fM = 0
	goto b4
b2:
	fL = 1
	goto b3
b5:
	hc = 815986
	goto b6
bg:
	kX = 0
	if guarded && uint64(i+(bx+ax)) >= m.MaxMem || !guarded && uint64(i+(bx+ax))|(m.MemSize.Load()-uint64(i+(bx+ax)+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(i+(bx+ax)))) = uint8(kX)
	goto n
bd:
	if guarded && uint64(i+n) >= m.MaxMem || !guarded && uint64(i+n)|(m.MemSize.Load()-uint64(i+n+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(i+n))) = int64(uint64((d4-1)&(d4^-1))>>7) & bw
	goto n
be:
	if guarded && uint64(i+n) >= m.MaxMem || !guarded && uint64(i+n)|(m.MemSize.Load()-uint64(i+n+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(i+n))) = bw & 72057594037927935
	goto n
bh:
	hl = 0
	m.StepsLeft = b - 1
	Fn427(m, 773014, 926, hl, hl)
	a = m.M
	b = m.StepsLeft
	E = -22
	goto b
bi:
	hm = 0
	m.StepsLeft = b - 1
	Fn427(m, 773014, 929, hm, hm)
	a = m.M
	b = m.StepsLeft
	E = -22
	goto b
bj:
	hn = 0
	m.StepsLeft = b - 1
	Fn427(m, 773014, 932, hn, hn)
	a = m.M
	b = m.StepsLeft
	E = -22
	goto b
bk:
	fP = 0
	*(*int32)(unsafe.Add(a, uint64(c+740))) = fP
	d8 = c + 744
	*(*int64)(unsafe.Add(a, uint64(d8))) = d8
	*(*int64)(unsafe.Add(a, uint64(c+752))) = d8
	hp = 0
	*(*int64)(unsafe.Add(a, uint64(c+600))) = hp
	*(*int32)(unsafe.Add(a, uint64(c+712))) = fP
	hq = *(*int64)(unsafe.Add(a, _consts[60]))
	hr = c + 616
	mj = *(*int64)(unsafe.Add(a, uint64(hr)))
	if mj == hp {
		goto b7
	}
b8:
	hs = c + 624
	ml = *(*int64)(unsafe.Add(a, uint64(hs)))
	if ml == 0 {
		goto b9
	}
ca:
	ht = c + 640
	mn = *(*int64)(unsafe.Add(a, uint64(ht)))
	if mn == 0 {
		goto cb
	}
cc:
	mo = 12079056
	hu = 0
	mp = m.G1
	mq = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[61])), base.Ui64(hu), base.Ui64(mp)))
	if mq != hu {
		goto cd
	}
ce:
	hv = c + 712
	mr = int64(*(*uint32)(unsafe.Add(a, uint64(hv))))
	by = mr << 5
	cI = 256
	if guarded && uint64(by+12079088) >= m.MaxMem || !guarded && uint64(by+12079088)|(m.MemSize.Load()-uint64(by+12079088+8)) >= 1<<48 {
		panic(oob{})
	}
	ms = *(*int64)(unsafe.Add(a, uint64(by+12079088)))
	hw = -1
	hx = (ms ^ hw) & hw
	if hx == 0 {
		goto cf
	}
	hA = 0
	cJ = hx
cg:
	fQ = base.I32_wrap_i64(cJ)
	if fQ != 0 {
		goto ch
	}
	az = int64(uint64(cJ) >> 32)
ci:
	kZ = base.B2i32(az&65535 == 0)
	if az&65535 == 0 {
		goto cj
	}
	aA = az
ck:
	k0 = base.B2i32(aA&255 == 0)
	if aA&255 == 0 {
		goto cl
	}
	aB = aA
cm:
	k1 = base.B2i32(aB&15 == 0)
	if aB&15 == 0 {
		goto cn
	}
	aC = aB
co:
	k2 = base.B2i32(aC&3 == 0)
	if aC&3 == 0 {
		goto cp
	}
	hB = aC
cq:
	if fQ != 0 {
		goto cr
	}
	dr = 32
cs:
	if az&65535 == 0 {
		goto ct
	}
	ds = dr
cu:
	if aA&255 == 0 {
		goto cv
	}
	dt = ds
cw:
	if aB&15 == 0 {
		goto cx
	}
	du = dt
cy:
	if aC&3 == 0 {
		goto cz
	}
	fR = du
cA:
	hC = hA + base.I64_extend_i32_u((base.I32_wrap_i64(hB)^-1)&1+fR)
	if uint64(hC) < uint64(cI) {
		goto cB
	}
	hD = cI
cC:
	hE = hD
cD:
	fS = base.I32_wrap_i64(hE)
	if fS == 256 {
		goto cE
	}
	D = fS
cF:
	if guarded {
		if uint64(_consts[62]) >= m.MaxMem {
			panic(oob{})
		}
	}
	q = 12077008
	aI = 3
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+8)) >= 1<<48 {
		panic(oob{})
	}
	mv = *(*int64)(unsafe.Add(a, uint64(q)))
	if mv == 0 {
		goto cH
	}
	if !guarded && uint64(q+8)|(m.MemSize.Load()-uint64(q+8+8)) >= 1<<48 {
		panic(oob{})
	}
	mw = *(*int64)(unsafe.Add(a, uint64(q+8)))
	if mw == 0 {
		goto cI
	}
	if !guarded && uint64(q+16)|(m.MemSize.Load()-uint64(q+16+8)) >= 1<<48 {
		panic(oob{})
	}
	mx = *(*int64)(unsafe.Add(a, uint64(q+16)))
	if mx == 0 {
		goto cJ
	}
	if !guarded && uint64(q+24)|(m.MemSize.Load()-uint64(q+24+8)) >= 1<<48 {
		panic(oob{})
	}
	my = *(*int64)(unsafe.Add(a, uint64(q+24)))
	if my == 0 {
		X = aI
		goto k
	}
	hO = aI + 4
	if hO != 259 {
		q = q + 32
		aI = hO
		goto cG
	}
	mz = 12079056
	mA = 0
	hP = m.G1
	mB = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[61])), base.Ui64(hP), base.Ui64(mA)))
	if mB != hP {
		goto cK
	}
cL:
	hQ = 0
	mC = m.G0
	hR = 16
	aJ = mC - hR
	m.G0 = aJ
	if guarded && uint64(aJ) >= m.MaxMem || !guarded && uint64(aJ)|(m.MemSize.Load()-uint64(aJ+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aJ)+8)) = hQ
	m.StepsLeft = b - 1
	Fn1592(m, 773216, hQ)
	a = m.M
	b = m.StepsLeft
	m.G0 = aJ + hR
	E = -23
	goto b
b7:
	if guarded && uint64(H) >= m.MaxMem || !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+8)) >= 1<<48 {
		panic(oob{})
	}
	mk = *(*int64)(unsafe.Add(a, uint64(H)))
	*(*int64)(unsafe.Add(a, uint64(hr))) = mk
	goto b8
b9:
	if guarded && uint64(H+80) >= m.MaxMem || !guarded && uint64(H+80)|(m.MemSize.Load()-uint64(H+80+8)) >= 1<<48 {
		panic(oob{})
	}
	mm = *(*int64)(unsafe.Add(a, uint64(H+80)))
	*(*int64)(unsafe.Add(a, uint64(hs))) = mm
	goto ca
cb:
	*(*int64)(unsafe.Add(a, uint64(ht))) = H + 88
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn1489(m, mo)
	a = m.M
	b = m.StepsLeft
	goto ce
E:
	c7 = c + 600
	p1 = *(*int64)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	v = Fn3508(m, p1, 3520, 104)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		goto cM
	}
cN:
	*(*int64)(unsafe.Add(a, uint64(c7))) = v
	if v == 0 {
		goto cO
	}
	if guarded && uint64(v+72) >= m.MaxMem || !guarded && uint64(v+72)|(m.MemSize.Load()-uint64(v+72+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(v+72))) = 773512
	c8 = *(*int64)(unsafe.Add(a, uint64(c7)))
	if guarded && uint64(c8 - -64) >= m.MaxMem || !guarded && uint64(c8 - -64)|(m.MemSize.Load()-uint64(c8 - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c8 - -64))) = 0
	l = *(*int64)(unsafe.Add(a, uint64(c7)))
	js = c + 720
	ld = *(*int32)(unsafe.Add(a, uint64(js)))
	dH = ld | 84934656
	f1 = 1
	if guarded && uint64(l+100) >= m.MaxMem || !guarded && uint64(l+100)|(m.MemSize.Load()-uint64(l+100+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l+100))) = f1
	if guarded && uint64(l+96) >= m.MaxMem || !guarded && uint64(l+96)|(m.MemSize.Load()-uint64(l+96+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l+96))) = dH
	if dH == 0 {
		goto cP
	}
	p2 = *(*int64)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	f2 = Fn10211(m, p2, dH, base.I64_extend_i32_u(f1), l)
	a = m.M
	b = m.StepsLeft
	if f2 != 0 {
		f3 = f2
		goto F
	}
	if guarded && uint64(l+24) >= m.MaxMem || !guarded && uint64(l+24)|(m.MemSize.Load()-uint64(l+24+8)) >= 1<<48 {
		panic(oob{})
	}
	p3 = *(*int64)(unsafe.Add(a, uint64(l+24)))
	m.StepsLeft = b - 1
	p4 = Fn16291(m, p3)
	a = m.M
	b = m.StepsLeft
	dI = 0
cQ:
	if dI < 0 {
		goto cR
	}
	*(*int64)(unsafe.Add(a, uint64(c+536))) = 773328
	p8 = *(*int64)(unsafe.Add(a, uint64(c+616)))
	*(*int64)(unsafe.Add(a, uint64(c+208))) = p8
	le = *(*int32)(unsafe.Add(a, uint64(js)))
	*(*int32)(unsafe.Add(a, uint64(c+504))) = le | 84934656
	lf = int32(*(*uint16)(unsafe.Add(a, uint64(c+724))))
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+76)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d)+72)) = lf
	*(*int64)(unsafe.Add(a, uint64(d)+64)) = hq
	jw = 16
	c9 = c + 144
	jx = d - -64
	p9 = m.G0
	a2 = p9 - jw
	m.G0 = a2
	if guarded && uint64(a2) >= m.MaxMem || !guarded && uint64(a2)|(m.MemSize.Load()-uint64(a2+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a2)+8)) = jx
	m.StepsLeft = b - 1
	lg = Fn16284(m, c9, 773424, jx)
	a = m.M
	b = m.StepsLeft
	m.G0 = a2 + jw
	qa = 12079056
	jy = 0
	qb = m.G1
	qc = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[61])), base.Ui64(jy), base.Ui64(qb)))
	if qc != jy {
		goto cS
	}
cT:
	dJ = 0
	qd = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint64(c+176))) = qd
	m.StepsLeft = b - 1
	Fn16285(m, c9, 653056)
	a = m.M
	b = m.StepsLeft
	e4 = c + 472
	*(*int64)(unsafe.Add(a, uint64(e4))) = e4
	*(*int64)(unsafe.Add(a, uint64(c+480))) = e4
	m.StepsLeft = b - 1
	Fn1487(m, c+288)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint64(c+512))) = dJ
	*(*int32)(unsafe.Add(a, uint64(c+280))) = dJ
	e5 = c + 520
	*(*int64)(unsafe.Add(a, uint64(e5))) = e5
	*(*int64)(unsafe.Add(a, uint64(c+528))) = e5
	jz = c + 372
	f4 = int32(*(*uint16)(unsafe.Add(a, uint64(jz))))
	if f4&256 == dJ {
		goto cU
	}
cV:
	e6 = c + 328
	*(*int64)(unsafe.Add(a, uint64(e6))) = e6
	*(*int64)(unsafe.Add(a, uint64(c+336))) = e6
	e7 = c + 312
	*(*int64)(unsafe.Add(a, uint64(e7))) = e7
	*(*int64)(unsafe.Add(a, uint64(c+320))) = e7
	*(*int32)(unsafe.Add(a, uint64(c+360))) = 0
	e8 = c + 344
	*(*int64)(unsafe.Add(a, uint64(e8))) = e8
	*(*int64)(unsafe.Add(a, uint64(c+352))) = e8
	qe = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(c+592))), base.Ui64(int64(64))))
	m.StepsLeft = b - 1
	f5 = Fn10032(m, c9)
	a = m.M
	b = m.StepsLeft
	if 0 <= f5 {
		goto cW
	}
	qf = 12079056
	qg = 0
	jA = m.G1
	qh = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[61])), base.Ui64(jA), base.Ui64(qg)))
	if qh != jA {
		goto cX
	}
cY:
	*(*int64)(unsafe.Add(a, uint64(d)+16)) = 773139
	e9 = 16
	jB = d + e9
	qi = m.G0
	a3 = qi - e9
	m.G0 = a3
	if guarded && uint64(a3) >= m.MaxMem || !guarded && uint64(a3)|(m.MemSize.Load()-uint64(a3+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a3)+8)) = jB
	m.StepsLeft = b - 1
	Fn1592(m, 773429, jB)
	a = m.M
	b = m.StepsLeft
	m.G0 = a3 + e9
	dK = f5
G:
	qj = 12079056
	jC = 0
	qk = m.G1
	ql = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[61])), base.Ui64(jC), base.Ui64(qk)))
	if ql != jC {
		goto cZ
	}
c0:
	Q = *(*int64)(unsafe.Add(a, uint64(c7)))
	if Q != 0 {
		goto c1
	}
c2:
	jD = c + 720
	da = int64(*(*int32)(unsafe.Add(a, uint64(jD))))
	ac = 3
	jE = 0
	if guarded && uint64(da<<(uint(ac)%64)+12077008) >= m.MaxMem || !guarded && uint64(da<<(uint(ac)%64)+12077008)|(m.MemSize.Load()-uint64(da<<(uint(ac)%64)+12077008+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(da<<(uint(ac)%64)+12077008))) = jE
	db = int64(*(*uint32)(unsafe.Add(a, uint64(c+712))))
	bO = int64(*(*uint16)(unsafe.Add(a, uint64(c+724))))
	if guarded && uint64(db<<5+int64(uint64(bO)>>(uint(ac)%64))&8184+12079088) >= m.MaxMem || !guarded && uint64(db<<5+int64(uint64(bO)>>(uint(ac)%64))&8184+12079088)|(m.MemSize.Load()-uint64(db<<5+int64(uint64(bO)>>(uint(ac)%64))&8184+12079088+8)) >= 1<<48 {
		panic(oob{})
	}
	qo = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(db<<5+int64(uint64(bO)>>(uint(ac)%64))&8184+12079088))), base.Ui64(base.I64_rotl(int64(-2), bO))))
	qp = 12079056
	jF = m.G1
	qq = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[61])), base.Ui64(jF), base.Ui64(jE)))
	if qq != jF {
		goto c3
	}
c4:
	*(*int32)(unsafe.Add(a, uint64(jD))) = -1
	E = dK
	goto b
H:
	if co == 0 {
		aR = cU
		goto I
	}
	if !guarded && uint64(e+792)|(m.MemSize.Load()-uint64(e+792+8)) >= 1<<48 {
		panic(oob{})
	}
	m2 = *(*int64)(unsafe.Add(a, uint64(e+792)))
	if m2 != 0 {
		goto c5
	}
	el = cU
c6:
	if !guarded && uint64(e+800)|(m.MemSize.Load()-uint64(e+800+8)) >= 1<<48 {
		panic(oob{})
	}
	m3 = *(*int64)(unsafe.Add(a, uint64(e+800)))
	if m3 == 0 {
		aR = el
		goto I
	}
	io = el | 144115188075855872
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = io
	aR = io
I:
	if !guarded && uint64(e+824)|(m.MemSize.Load()-uint64(e+824+8)) >= 1<<48 {
		panic(oob{})
	}
	m4 = *(*int64)(unsafe.Add(a, uint64(e+824)))
	if m4 != 0 {
		goto c7
	}
	cV = ek
c8:
	cW = e + 912
	if !guarded && uint64(cW)|(m.MemSize.Load()-uint64(cW+8)) >= 1<<48 {
		panic(oob{})
	}
	m5 = *(*int64)(unsafe.Add(a, uint64(cW)))
	if m5 == 0 {
		goto c9
	}
	iq = cV | 33554432
	*(*int64)(unsafe.Add(a, uint64(d)+104)) = iq
	m6 = *(*int64)(unsafe.Add(a, uint64(cW)))
	if m6 == 0 {
		cX = iq
		goto J
	}
	ir = cV | 100663296
	*(*int64)(unsafe.Add(a, uint64(d)+104)) = ir
	cX = ir
J:
	if !guarded && uint64(e+920)|(m.MemSize.Load()-uint64(e+920+8)) >= 1<<48 {
		panic(oob{})
	}
	m7 = *(*int64)(unsafe.Add(a, uint64(e+920)))
	if m7 != 0 {
		goto da
	}
	em = cX
db:
	m8 = *(*int64)(unsafe.Add(a, uint64(e+808)))
	if m8 != 0 {
		goto K
	}
	m9 = *(*int64)(unsafe.Add(a, uint64(e+776)))
	if m9 != 0 {
		goto K
	}
	na = *(*int64)(unsafe.Add(a, uint64(e+664)))
	if na == 0 {
		bE = em
		goto dc
	}
K:
	it = em | 137438953472
	*(*int64)(unsafe.Add(a, uint64(d)+104)) = it
	bE = it
dc:
	if dF == 0 {
		af = aR
		aY = bE
		goto L
	}
	if f != 1 {
		goto dd
	}
de:
	nd = *(*int64)(unsafe.Add(a, uint64(e+24)))
	if nd == 0 {
		en = aR
		goto df
	}
M:
	iu = aR | 4
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = iu
	en = iu
df:
	if f == 1 {
		bF = en
		goto dg
	}
	aS = en
dh:
	if guarded && uint64(e - -64) >= m.MaxMem || !guarded && uint64(e - -64)|(m.MemSize.Load()-uint64(e - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	ne = *(*int64)(unsafe.Add(a, uint64(e - -64)))
	if ne != 0 {
		aT = aS
		goto e
	}
	nf = *(*int64)(unsafe.Add(a, uint64(e+128)))
	if nf != 0 {
		aT = aS
		goto e
	}
	ng = *(*int64)(unsafe.Add(a, uint64(e+72)))
	if ng != 0 {
		aT = aS
		goto e
	}
	if f == 0 {
		aU = aS
		goto di
	}
	bF = aS
dg:
	nh = *(*int64)(unsafe.Add(a, uint64(e+80)))
	if nh != 0 {
		aT = bF
		goto e
	}
	ni = *(*int64)(unsafe.Add(a, uint64(e+136)))
	if ni != 0 {
		aT = bF
		goto e
	}
	nj = *(*int64)(unsafe.Add(a, uint64(e+88)))
	if nj == 0 {
		eo = bF
		goto dj
	}
	aT = bF
e:
	iv = aT | 16
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = iv
	eo = iv
dj:
	if f == 1 {
		bG = eo
		goto dk
	}
	aU = eo
di:
	nk = *(*int64)(unsafe.Add(a, uint64(e+176)))
	if nk != 0 {
		aV = aU
		goto f
	}
	nl = *(*int64)(unsafe.Add(a, uint64(e+240)))
	if nl != 0 {
		aV = aU
		goto f
	}
	nm = *(*int64)(unsafe.Add(a, uint64(e+184)))
	if nm != 0 {
		aV = aU
		goto f
	}
	if f == 0 {
		aW = aU
		goto dl
	}
	bG = aU
dk:
	nn = *(*int64)(unsafe.Add(a, uint64(e+192)))
	if nn != 0 {
		aV = bG
		goto f
	}
	no = *(*int64)(unsafe.Add(a, uint64(e+248)))
	if no != 0 {
		aV = bG
		goto f
	}
	np = *(*int64)(unsafe.Add(a, uint64(e+200)))
	if np == 0 {
		ep = bG
		goto dm
	}
	aV = bG
f:
	iw = aV | 32
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = iw
	ep = iw
dm:
	if f == 1 {
		bH = ep
		goto dn
	}
	aW = ep
dl:
	nq = *(*int64)(unsafe.Add(a, uint64(e+288)))
	if nq != 0 {
		aX = aW
		goto g
	}
	nr = *(*int64)(unsafe.Add(a, uint64(e+352)))
	if nr != 0 {
		aX = aW
		goto g
	}
	ns = *(*int64)(unsafe.Add(a, uint64(e+296)))
	if ns != 0 {
		aX = aW
		goto g
	}
	if f == 0 {
		cY = aW
		cZ = bE
		goto N
	}
	bH = aW
dn:
	nt = *(*int64)(unsafe.Add(a, uint64(e+304)))
	if nt != 0 {
		aX = bH
		goto g
	}
	nu = *(*int64)(unsafe.Add(a, uint64(e+360)))
	if nu != 0 {
		aX = bH
		goto g
	}
	nv = *(*int64)(unsafe.Add(a, uint64(e+312)))
	if nv == 0 {
		cY = bH
		cZ = bE
		goto N
	}
	aX = bH
g:
	ix = bE | 1
	*(*int64)(unsafe.Add(a, uint64(d)+104)) = ix
	cY = aX
	cZ = ix
N:
	nw = *(*int64)(unsafe.Add(a, uint64(e+464)))
	if nw != 0 {
		goto do
	}
	eq = cY
dp:
	nx = *(*int64)(unsafe.Add(a, uint64(e+472)))
	if nx != 0 {
		goto dq
	}
	er = eq
dr:
	ny = *(*int64)(unsafe.Add(a, uint64(e+480)))
	if ny != 0 {
		goto ds
	}
	es = er
dt:
	nz = *(*int64)(unsafe.Add(a, uint64(e+704)))
	if nz != 0 {
		goto du
	}
	et = es
dv:
	nA = *(*int64)(unsafe.Add(a, uint64(e+712)))
	if nA != 0 {
		goto dw
	}
	c0 = et
dx:
	nB = *(*int64)(unsafe.Add(a, uint64(e+720)))
	if nB != 0 {
		goto dy
	}
	eu = cZ
dz:
	nC = *(*int64)(unsafe.Add(a, uint64(e+728)))
	if nC != 0 {
		goto dA
	}
	ev = eu
dB:
	nD = *(*int64)(unsafe.Add(a, uint64(e+736)))
	if nD != 0 {
		goto dC
	}
	ew = ev
dD:
	nE = *(*int64)(unsafe.Add(a, uint64(e+744)))
	if nE != 0 {
		goto dE
	}
	ex = ew
dF:
	nF = *(*int64)(unsafe.Add(a, uint64(e+752)))
	if nF != 0 {
		goto dG
	}
	ey = ex
dH:
	nG = *(*int64)(unsafe.Add(a, uint64(e+840)))
	if nG != 0 {
		goto dI
	}
	ez = ey
dJ:
	nH = *(*int64)(unsafe.Add(a, uint64(e+848)))
	if nH != 0 {
		goto dK
	}
	eA = ez
dL:
	nI = *(*int64)(unsafe.Add(a, uint64(e+688)))
	if nI == 0 {
		bI = c0
		goto O
	}
	nJ = *(*int64)(unsafe.Add(a, uint64(c+800)))
	if nJ&1073741824 != 0 {
		bI = c0
		goto O
	}
	iK = c0 | 864691128455135232
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = iK
	bI = iK
O:
	nK = *(*int64)(unsafe.Add(a, uint64(e+696)))
	if nK == 0 {
		c1 = bI
		goto P
	}
	nL = *(*int64)(unsafe.Add(a, uint64(c+800)))
	if nL&2147483648 != 0 {
		c1 = bI
		goto P
	}
	iL = bI | 1152921504606846976
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = iL
	c1 = iL
P:
	nM = *(*int64)(unsafe.Add(a, uint64(e+688)))
	if nM != 0 {
		goto dM
	}
	eB = eA
dN:
	nN = *(*int64)(unsafe.Add(a, uint64(e+696)))
	if nN == 0 {
		af = c1
		aY = eB
		goto L
	}
	iN = eB | 2147483648
	*(*int64)(unsafe.Add(a, uint64(d)+104)) = iN
	af = c1
	aY = iN
L:
	if base.B2i32(f != 1)&cn != 0 {
		goto dO
	}
	fY = 0
	if cn&base.B2i32(f != fY) == fY {
		t = af
		I = aY
		goto p
	}
	nS = *(*int64)(unsafe.Add(a, uint64(e+56)))
	if nS != 0 {
		goto dP
	}
	eF = af
dQ:
	nT = *(*int64)(unsafe.Add(a, uint64(e+168)))
	if nT != 0 {
		goto dR
	}
	eG = eF
dS:
	nU = *(*int64)(unsafe.Add(a, uint64(e+280)))
	if nU != 0 {
		goto dT
	}
	eH = eG
dU:
	nV = *(*int64)(unsafe.Add(a, uint64(e+392)))
	if nV == 0 {
		t = eH
		I = aY
		goto p
	}
	iU = eH
dV:
	iV = aY | 1
	*(*int64)(unsafe.Add(a, uint64(d)+104)) = iV
	t = iU
	I = iV
p:
	if dE != 0 {
		goto dW
	}
	if co == 0 {
		goto dX
	}
	if base.B2i32(f != 1)&dG != 0 {
		goto dY
	}
	fZ = 0
	if dG&base.B2i32(f != fZ) == fZ {
		J = t
		goto c
	}
	oo = *(*int64)(unsafe.Add(a, uint64(e+40)))
	if oo != 0 {
		goto dZ
	}
	eW = t
d0:
	op = *(*int64)(unsafe.Add(a, uint64(e+152)))
	if op != 0 {
		goto d1
	}
	eX = eW
d2:
	oq = *(*int64)(unsafe.Add(a, uint64(e+264)))
	if oq != 0 {
		goto d3
	}
	eY = eX
d4:
	or = *(*int64)(unsafe.Add(a, uint64(e+376)))
	if or == 0 {
		J = eY
		goto c
	}
	*(*int64)(unsafe.Add(a, uint64(d)+104)) = I | 1
	J = eY
c:
	if cm&67108864 == 0 {
		goto q
	}
	os = *(*int64)(unsafe.Add(a, uint64(e+400)))
	if os != 0 {
		goto d5
	}
	eZ = J
d6:
	ot = *(*int64)(unsafe.Add(a, uint64(e+408)))
	if ot != 0 {
		goto d7
	}
	e0 = eZ
d8:
	ou = *(*int64)(unsafe.Add(a, uint64(e+416)))
	if ou != 0 {
		goto d9
	}
	e1 = e0
ea:
	ov = *(*int64)(unsafe.Add(a, uint64(e+424)))
	if ov != 0 {
		goto eb
	}
	jk = e1
ec:
	ow = *(*int64)(unsafe.Add(a, uint64(e+432)))
	if ow != 0 {
		goto ed
	}
ee:
	ox = *(*int64)(unsafe.Add(a, uint64(e+440)))
	if ox != 0 {
		goto ef
	}
eg:
	oz = *(*int64)(unsafe.Add(a, uint64(e+448)))
	if oz != 0 {
		goto eh
	}
ei:
	oB = *(*int64)(unsafe.Add(a, uint64(e+488)))
	if oB != 0 {
		goto ej
	}
ek:
	oD = *(*int64)(unsafe.Add(a, uint64(e+496)))
	if oD != 0 {
		goto el
	}
em:
	oF = *(*int64)(unsafe.Add(a, uint64(e+440)))
	if oF == 0 {
		goto q
	}
	oG = *(*int64)(unsafe.Add(a, uint64(e+456)))
	if oG == 0 {
		goto q
	}
	oH = *(*int64)(unsafe.Add(a, uint64(d)+104))
	*(*int64)(unsafe.Add(a, uint64(d)+104)) = oH | 1099511627776
q:
	if (dE|dF|cn)&1 == 0 {
		goto Q
	}
	jl = e + 512
	oI = *(*int64)(unsafe.Add(a, uint64(jl)))
	if oI == 0 {
		goto R
	}
	jm = *(*int64)(unsafe.Add(a, uint64(d)+96))
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = jm | 33554432
	oJ = *(*int64)(unsafe.Add(a, uint64(jl)))
	if oJ == 0 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = jm | 50331648
R:
	oK = *(*int64)(unsafe.Add(a, uint64(e+504)))
	if oK != 0 {
		goto en
	}
eo:
	f0 = cm & 536870912
	if f != 1 {
		goto ep
	}
eq:
	if f0 != 0 {
		goto er
	}
	o4 = *(*int64)(unsafe.Add(a, uint64(e+552)))
	if o4 != 0 {
		goto es
	}
et:
	o6 = *(*int64)(unsafe.Add(a, uint64(e+560)))
	if o6 != 0 {
		goto eu
	}
ev:
	o8 = *(*int64)(unsafe.Add(a, uint64(e+568)))
	if o8 == 0 {
		goto ew
	}
	jo = 140737488355328
ex:
	o9 = *(*int64)(unsafe.Add(a, uint64(d)+96))
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = jo | o9
ew:
	pa = *(*int64)(unsafe.Add(a, uint64(e+640)))
	if pa != 0 {
		goto ey
	}
ez:
	pc = *(*int64)(unsafe.Add(a, uint64(e+648)))
	if pc != 0 {
		goto eA
	}
eB:
	pe = *(*int64)(unsafe.Add(a, uint64(e+656)))
	if pe == 0 {
		goto S
	}
	pf = *(*int64)(unsafe.Add(a, uint64(d)+96))
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = pf | 1125899906842624
S:
	pg = *(*int64)(unsafe.Add(a, uint64(e+760)))
	if pg == 0 {
		goto eC
	}
eD:
	pi = *(*int64)(unsafe.Add(a, uint64(d)+96))
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = pi | 2097152
eE:
	pj = *(*int64)(unsafe.Add(a, uint64(e+768)))
	if pj != 0 {
		goto eF
	}
eG:
	pl = *(*int64)(unsafe.Add(a, uint64(e+856)))
	if pl != 0 {
		goto eH
	}
eI:
	pn = *(*int64)(unsafe.Add(a, uint64(e+864)))
	if pn != 0 {
		goto eJ
	}
eK:
	pp = *(*int64)(unsafe.Add(a, uint64(e+880)))
	if pp != 0 {
		goto eL
	}
eM:
	pr = *(*int64)(unsafe.Add(a, uint64(e+888)))
	if pr != 0 {
		goto eN
	}
eO:
	pt = *(*int64)(unsafe.Add(a, uint64(e+896)))
	if pt == 0 {
		goto Q
	}
	pu = *(*int64)(unsafe.Add(a, uint64(d)+96))
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = pu | 1099511627776
Q:
	if f == 0 {
		goto r
	}
	switch bc - 2 {
	case 0, 2:
		goto eP
	default:
	}
r:
	if base.B2i32(co == 0)|base.B2i32(f == 1) != 0 {
		goto T
	}
	pz = *(*int64)(unsafe.Add(a, uint64(e+776)))
	if pz != 0 {
		goto eQ
	}
eR:
	pB = *(*int64)(unsafe.Add(a, uint64(e+784)))
	if pB != 0 {
		goto eS
	}
eT:
	pD = *(*int64)(unsafe.Add(a, uint64(e+832)))
	if pD == 0 {
		goto T
	}
	pE = *(*int64)(unsafe.Add(a, uint64(d)+104))
	*(*int64)(unsafe.Add(a, uint64(d)+104)) = pE | 262144
T:
	if cm&33554432 == 0 {
		goto s
	}
	pF = *(*int64)(unsafe.Add(a, uint64(e+896)))
	if pF != 0 {
		goto eU
	}
eV:
	if f != 0 {
		goto eW
	}
eX:
	pN = *(*int64)(unsafe.Add(a, uint64(e+528)))
	if pN != 0 {
		goto eY
	}
eZ:
	pP = *(*int64)(unsafe.Add(a, uint64(e+536)))
	if pP != 0 {
		goto e0
	}
e1:
	pR = *(*int64)(unsafe.Add(a, uint64(e+544)))
	if pR != 0 {
		goto e2
	}
e3:
	pT = *(*int64)(unsafe.Add(a, uint64(e+904)))
	if pT == 0 {
		goto s
	}
	pU = *(*int64)(unsafe.Add(a, uint64(d)+96))
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = pU | 2199023255552
s:
	bL = c + 792
	aZ = d + 96
	if guarded {
		if uint64(aZ) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(bL) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(bL) >= m.MaxMem {
			panic(oob{})
		}
	}
	Z = aZ
	aa = bL
	ab = bL
	jp = 0
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(Z)|(m.MemSize.Load()-uint64(Z+8)) >= 1<<48 {
		panic(oob{})
	}
	pV = *(*int64)(unsafe.Add(a, uint64(Z)))
	if !guarded && uint64(aa)|(m.MemSize.Load()-uint64(aa+8)) >= 1<<48 {
		panic(oob{})
	}
	pW = *(*int64)(unsafe.Add(a, uint64(aa)))
	jq = -1
	if !guarded && uint64(ab)|(m.MemSize.Load()-uint64(ab+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ab))) = pV & (pW ^ jq)
	P = 8
	if !guarded && uint64(Z+P)|(m.MemSize.Load()-uint64(Z+P+8)) >= 1<<48 {
		panic(oob{})
	}
	pX = *(*int64)(unsafe.Add(a, uint64(Z+P)))
	if !guarded && uint64(aa+P)|(m.MemSize.Load()-uint64(aa+P+8)) >= 1<<48 {
		panic(oob{})
	}
	pY = *(*int64)(unsafe.Add(a, uint64(aa+P)))
	if !guarded && uint64(ab+P)|(m.MemSize.Load()-uint64(ab+P+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ab+P))) = pX & (pY ^ jq)
	e2 = 16
	jr = 2
	e3 = jp + jr
	if e3 != jr {
		Z = Z + e2
		aa = aa + e2
		ab = ab + e2
		jp = e3
		goto e4
	}
	bM = e3 << 3
	bN = bL + bM
	if guarded && uint64(bM+aZ) >= m.MaxMem || !guarded && uint64(bM+aZ)|(m.MemSize.Load()-uint64(bM+aZ+8)) >= 1<<48 {
		panic(oob{})
	}
	pZ = *(*int64)(unsafe.Add(a, uint64(bM+aZ)))
	if guarded && uint64(bN) >= m.MaxMem || !guarded && uint64(bN)|(m.MemSize.Load()-uint64(bN+8)) >= 1<<48 {
		panic(oob{})
	}
	p0 = *(*int64)(unsafe.Add(a, uint64(bN)))
	*(*int64)(unsafe.Add(a, uint64(bN))) = pZ & (p0 ^ -1)
	goto E
U:
	im = ik | 137438953472
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = im
	cU = im
	ek = il
	goto H
e5:
	ij = 549755814808
	*(*int64)(unsafe.Add(a, uint64(d)+104)) = ij
	ik = cQ | 69122129920
	il = ij
	goto U
e6:
	ig = 0
	mY = m.G0
	ih = 16
	aQ = mY - ih
	m.G0 = aQ
	if guarded && uint64(aQ) >= m.MaxMem || !guarded && uint64(aQ)|(m.MemSize.Load()-uint64(aQ+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aQ)+8)) = ig
	m.StepsLeft = b - 1
	Fn1592(m, 773163, ig)
	a = m.M
	b = m.StepsLeft
	m.G0 = aQ + ih
	mZ = 12079056
	m0 = 0
	ii = m.G1
	m1 = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[61])), base.Ui64(ii), base.Ui64(m0)))
	if m1 != ii {
		goto e7
	}
e8:
	E = -23
	goto b
cf:
	hy = 0
	ay = by + 12079096
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = hy - -64
	if uint64(cI) <= uint64(d9) {
		hE = cI
		goto cD
	}
	if guarded && uint64(ay) >= m.MaxMem || !guarded && uint64(ay)|(m.MemSize.Load()-uint64(ay+8)) >= 1<<48 {
		panic(oob{})
	}
	hz = *(*int64)(unsafe.Add(a, uint64(ay)))
	if hz == -1 {
		hy = d9
		ay = ay + 8
		goto e9
	}
	hA = d9
	cJ = hz ^ -1
	goto cg
ch:
	az = cJ
	goto ci
cj:
	aA = int64(uint64(az) >> 16)
	goto ck
cl:
	aB = int64(uint64(aA) >> 8)
	goto cm
cn:
	aC = int64(uint64(aB) >> 4)
	goto co
cp:
	hB = int64(uint64(aC) >> 2)
	goto cq
cr:
	dr = 0
	goto cs
ct:
	ds = dr | 16
	goto cu
cv:
	dt = ds | 8
	goto cw
cx:
	du = dt | 4
	goto cy
cz:
	fR = du + 2
	goto cA
cB:
	hD = hC
	goto cC
cE:
	mt = int64(*(*uint32)(unsafe.Add(a, uint64(hv))))
	bz = mt << 5
	cK = 256
	if guarded && uint64(bz+12079088) >= m.MaxMem || !guarded && uint64(bz+12079088)|(m.MemSize.Load()-uint64(bz+12079088+8)) >= 1<<48 {
		panic(oob{})
	}
	mu = *(*int64)(unsafe.Add(a, uint64(bz+12079088)))
	hF = -1
	hG = (mu ^ hF) & hF
	if hG == 0 {
		goto fa
	}
	hJ = 0
	cL = hG
fb:
	fT = base.I32_wrap_i64(cL)
	if fT != 0 {
		goto fc
	}
	aE = int64(uint64(cL) >> 32)
fd:
	k3 = base.B2i32(aE&65535 == 0)
	if aE&65535 == 0 {
		goto fe
	}
	aF = aE
ff:
	k4 = base.B2i32(aF&255 == 0)
	if aF&255 == 0 {
		goto fg
	}
	aG = aF
fh:
	k5 = base.B2i32(aG&15 == 0)
	if aG&15 == 0 {
		goto fi
	}
	aH = aG
fj:
	k6 = base.B2i32(aH&3 == 0)
	if aH&3 == 0 {
		goto fk
	}
	hK = aH
fl:
	if fT != 0 {
		goto fm
	}
	dv = 32
fn:
	if aE&65535 == 0 {
		goto fo
	}
	dw = dv
fp:
	if aF&255 == 0 {
		goto fq
	}
	dx = dw
fr:
	if aG&15 == 0 {
		goto fs
	}
	dy = dx
ft:
	if aH&3 == 0 {
		goto fu
	}
	fU = dy
fv:
	hL = hJ + base.I64_extend_i32_u((base.I32_wrap_i64(hK)^-1)&1+fU)
	if uint64(hL) < uint64(cK) {
		goto fw
	}
	hM = cK
fx:
	hN = hM
fy:
	fV = base.I32_wrap_i64(hN)
	if fV == 256 {
		goto e6
	}
	D = fV
	goto cF
fa:
	hH = 0
	aD = bz + 12079096
fz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = hH - -64
	if uint64(cK) <= uint64(ea) {
		hN = cK
		goto fy
	}
	if guarded && uint64(aD) >= m.MaxMem || !guarded && uint64(aD)|(m.MemSize.Load()-uint64(aD+8)) >= 1<<48 {
		panic(oob{})
	}
	hI = *(*int64)(unsafe.Add(a, uint64(aD)))
	if hI == -1 {
		hH = ea
		aD = aD + 8
		goto fz
	}
	hJ = ea
	cL = hI ^ -1
	goto fb
fc:
	aE = cL
	goto fd
fe:
	aF = int64(uint64(aE) >> 16)
	goto ff
fg:
	aG = int64(uint64(aF) >> 8)
	goto fh
fi:
	aH = int64(uint64(aG) >> 4)
	goto fj
fk:
	hK = int64(uint64(aH) >> 2)
	goto fl
fm:
	dv = 0
	goto fn
fo:
	dw = dv | 16
	goto fp
fq:
	dx = dw | 8
	goto fr
fs:
	dy = dx | 4
	goto ft
fu:
	fU = dy + 2
	goto fv
fw:
	hM = hL
	goto fx
k:
	*(*uint16)(unsafe.Add(a, uint64(c+724))) = uint16(D)
	*(*uint32)(unsafe.Add(a, uint64(c+720))) = uint32(X)
	if guarded && uint64(X&4294967295<<3+12077008) >= m.MaxMem || !guarded && uint64(X&4294967295<<3+12077008)|(m.MemSize.Load()-uint64(X&4294967295<<3+12077008+8)) >= 1<<48 {
		panic(oob{})
	}
	mD = *(*int64)(unsafe.Add(a, uint64(X&4294967295<<3+12077008)))
	if mD != 0 {
		goto fA
	}
	cM = int64(*(*uint32)(unsafe.Add(a, uint64(c+712))))
	cN = 0
	if guarded && uint64(cM<<5+base.I64_extend_i32_u(int32(uint32(D)>>6)&1023)<<3+12079088) >= m.MaxMem || !guarded && uint64(cM<<5+base.I64_extend_i32_u(int32(uint32(D)>>6)&1023)<<3+12079088)|(m.MemSize.Load()-uint64(cM<<5+base.I64_extend_i32_u(int32(uint32(D)>>6)&1023)<<3+12079088+8)) >= 1<<48 {
		panic(oob{})
	}
	mH = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(cM<<5+base.I64_extend_i32_u(int32(uint32(D)>>6)&1023)<<3+12079088))), base.Ui64(int64(1)<<(uint(base.I64_extend_i32_u(D))%64))))
	*(*int64)(unsafe.Add(a, _consts[66])) = cN
	*(*int64)(unsafe.Add(a, _consts[67])) = cN
	*(*int64)(unsafe.Add(a, _consts[68])) = cN
	*(*int64)(unsafe.Add(a, _consts[69])) = cN
	if guarded {
		if uint64(_consts[62]) >= m.MaxMem {
			panic(oob{})
		}
	}
	bA = -2048
fB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(bA+12079056)|(m.MemSize.Load()-uint64(bA+12079056+8)) >= 1<<48 {
		panic(oob{})
	}
	Y = *(*int64)(unsafe.Add(a, uint64(bA+12079056)))
	if Y == 0 {
		goto V
	}
	if guarded && uint64(Y+480) >= m.MaxMem || !guarded && uint64(Y+480)|(m.MemSize.Load()-uint64(Y+480+8)) >= 1<<48 {
		panic(oob{})
	}
	mI = *(*int64)(unsafe.Add(a, uint64(Y+480)))
	mJ = *(*int64)(unsafe.Add(a, uint64(c+608)))
	if mI != mJ {
		goto V
	}
	if !guarded && uint64(Y+608)|(m.MemSize.Load()-uint64(Y+608+4)) >= 1<<48 {
		panic(oob{})
	}
	hV = int64(*(*int32)(unsafe.Add(a, uint64(Y+608))))
	bB = int64(uint64(hV)>>3)&2305843009213693944 + 12079280
	if guarded && uint64(bB) >= m.MaxMem || !guarded && uint64(bB)|(m.MemSize.Load()-uint64(bB+8)) >= 1<<48 {
		panic(oob{})
	}
	mK = *(*int64)(unsafe.Add(a, uint64(bB)))
	*(*int64)(unsafe.Add(a, uint64(bB))) = mK | int64(1)<<(uint(hV)%64)
V:
	hW = bA + 8
	if hW != 0 {
		bA = hW
		goto fB
	}
	cO = 256
	hX = 0
	hY = *(*int64)(unsafe.Add(a, _consts[69]))
	if hY == -1 {
		goto fC
	}
	h1 = hX
	bC = hY
fD:
	h2 = bC ^ -1
	k7 = base.B2i32(base.I32_wrap_i64(bC) == -1)
	if base.I32_wrap_i64(bC) == -1 {
		goto fE
	}
	aM = h2
fF:
	k8 = base.B2i32(aM&65535 == 0)
	if aM&65535 == 0 {
		goto fG
	}
	aN = aM
fH:
	k9 = base.B2i32(aN&255 == 0)
	if aN&255 == 0 {
		goto fI
	}
	aO = aN
fJ:
	la = base.B2i32(aO&15 == 0)
	if aO&15 == 0 {
		goto fK
	}
	aP = aO
fL:
	lb = base.B2i32(aP&3 == 0)
	if aP&3 == 0 {
		goto fM
	}
	h3 = aP
fN:
	if base.I32_wrap_i64(bC) == -1 {
		goto fO
	}
	dz = 0
fP:
	if aM&65535 == 0 {
		goto fQ
	}
	dA = dz
fR:
	if aN&255 == 0 {
		goto fS
	}
	dB = dA
fT:
	if aO&15 == 0 {
		goto fU
	}
	dC = dB
fV:
	if aP&3 == 0 {
		goto fW
	}
	fW = dC
fX:
	h4 = h1 | base.I64_extend_i32_u((base.I32_wrap_i64(h3)^-1)&1+fW)
	if uint64(h4) < uint64(cO) {
		goto fY
	}
	h5 = cO
fZ:
	h6 = h5
f0:
	*(*uint32)(unsafe.Add(a, uint64(c+736))) = uint32(h6)
	cP = int64(*(*int32)(unsafe.Add(a, uint64(c+720))))
	if guarded && uint64(cP<<3+12077008) >= m.MaxMem || !guarded && uint64(cP<<3+12077008)|(m.MemSize.Load()-uint64(cP<<3+12077008+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cP<<3+12077008))) = d7
	mL = 12079056
	mM = 0
	h7 = m.G1
	mN = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[61])), base.Ui64(h7), base.Ui64(mM)))
	if mN != h7 {
		goto f1
	}
f2:
	e = *(*int64)(unsafe.Add(a, uint64(c+784)))
	if e == 0 {
		goto E
	}
	bc = *(*int32)(unsafe.Add(a, uint64(c+712)))
	if bc != 0 {
		goto f3
	}
	dD = *(*int32)(unsafe.Add(a, uint64(c+136)))
	fX = 0
	dE = fO
	dF = base.B2i32(dD&61443 != fX)
	cm = dD
	cn = base.B2i32(dD&142606336 != fX)
	dG = dl
	co = 1
f4:
	bD = 0
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+104)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = bD
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+112)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+104)) = bD
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+120)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+112)) = bD
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	mO = *(*int64)(unsafe.Add(a, uint64(e)))
	if mO != bD {
		goto f5
	}
	cQ = bD
f6:
	f = *(*int32)(unsafe.Add(a, uint64(c+716)))
	ed = 24
	*(*int64)(unsafe.Add(a, uint64(d)+104)) = ed
	mP = *(*int64)(unsafe.Add(a, uint64(c+624)))
	if mP != 0 {
		goto e5
	}
	cR = e + 576
	if !guarded && uint64(cR)|(m.MemSize.Load()-uint64(cR+8)) >= 1<<48 {
		panic(oob{})
	}
	mQ = *(*int64)(unsafe.Add(a, uint64(cR)))
	if mQ == 0 {
		cS = cQ
		cT = ed
		goto W
	}
	ee = cQ | 68719476736
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = ee
	mR = *(*int64)(unsafe.Add(a, uint64(cR)))
	if mR == 0 {
		cS = ee
		cT = ed
		goto W
	}
	h9 = 549755813912
	*(*int64)(unsafe.Add(a, uint64(d)+104)) = h9
	cS = ee
	cT = h9
W:
	if !guarded && uint64(e+584)|(m.MemSize.Load()-uint64(e+584+8)) >= 1<<48 {
		panic(oob{})
	}
	mS = *(*int64)(unsafe.Add(a, uint64(e+584)))
	if mS != 0 {
		goto f7
	}
	ef = cS
f8:
	if !guarded && uint64(e+592)|(m.MemSize.Load()-uint64(e+592+8)) >= 1<<48 {
		panic(oob{})
	}
	mT = *(*int64)(unsafe.Add(a, uint64(e+592)))
	if mT != 0 {
		goto f9
	}
	eg = ef
ga:
	mU = *(*int64)(unsafe.Add(a, uint64(e+584)))
	if mU != 0 {
		goto gb
	}
	eh = cT
gc:
	mV = *(*int64)(unsafe.Add(a, uint64(e+592)))
	if mV != 0 {
		goto gd
	}
	ei = eh
ge:
	if !guarded && uint64(e+600)|(m.MemSize.Load()-uint64(e+600+8)) >= 1<<48 {
		panic(oob{})
	}
	mW = *(*int64)(unsafe.Add(a, uint64(e+600)))
	if mW != 0 {
		goto gf
	}
	ej = ei
gg:
	if !guarded && uint64(e+608)|(m.MemSize.Load()-uint64(e+608+8)) >= 1<<48 {
		panic(oob{})
	}
	mX = *(*int64)(unsafe.Add(a, uint64(e+608)))
	if mX == 0 {
		cU = eg
		ek = ej
		goto H
	}
	ik = eg
	il = ej
	goto U
cJ:
	X = aI - 1
	goto k
cI:
	X = aI - 2
	goto k
cH:
	X = aI - 3
	goto k
cK:
	m.StepsLeft = b - 1
	Fn1492(m, mz)
	a = m.M
	b = m.StepsLeft
	goto cL
fA:
	eb = 0
	m.StepsLeft = b - 1
	Fn427(m, 773014, 1041, eb, eb)
	a = m.M
	b = m.StepsLeft
	mE = 12079056
	hS = m.G1
	mF = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[61])), base.Ui64(hS), base.Ui64(eb)))
	if mF != hS {
		goto gh
	}
gi:
	hT = 0
	mG = m.G0
	hU = 16
	aK = mG - hU
	m.G0 = aK
	if guarded && uint64(aK) >= m.MaxMem || !guarded && uint64(aK)|(m.MemSize.Load()-uint64(aK+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aK)+8)) = hT
	m.StepsLeft = b - 1
	Fn1592(m, 773256, hT)
	a = m.M
	b = m.StepsLeft
	m.G0 = aK + hU
	E = -23
	goto b
gh:
	m.StepsLeft = b - 1
	Fn1492(m, mE)
	a = m.M
	b = m.StepsLeft
	goto gi
fC:
	aL = 12079288
	hZ = hX
gj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = hZ - -64
	if uint64(cO) <= uint64(ec) {
		h6 = cO
		goto f0
	}
	if guarded && uint64(aL) >= m.MaxMem || !guarded && uint64(aL)|(m.MemSize.Load()-uint64(aL+8)) >= 1<<48 {
		panic(oob{})
	}
	h0 = *(*int64)(unsafe.Add(a, uint64(aL)))
	if h0 == -1 {
		aL = aL + 8
		hZ = ec
		goto gj
	}
	h1 = ec
	bC = h0
	goto fD
fE:
	aM = int64(uint64(h2) >> 32)
	goto fF
fG:
	aN = int64(uint64(aM) >> 16)
	goto fH
fI:
	aO = int64(uint64(aN) >> 8)
	goto fJ
fK:
	aP = int64(uint64(aO) >> 4)
	goto fL
fM:
	h3 = int64(uint64(aP) >> 2)
	goto fN
fO:
	dz = 32
	goto fP
fQ:
	dA = dz | 16
	goto fR
fS:
	dB = dA | 8
	goto fT
fU:
	dC = dB | 4
	goto fV
fW:
	fW = dC + 2
	goto fX
fY:
	h5 = h4
	goto fZ
f1:
	m.StepsLeft = b - 1
	Fn1492(m, mL)
	a = m.M
	b = m.StepsLeft
	goto f2
f3:
	lc = *(*int32)(unsafe.Add(a, uint64(c+136)))
	dE = base.B2i32(bc == 1)
	dF = fO
	cm = lc
	cn = dl
	dG = base.B2i32(bc == 4)
	co = base.B2i32(bc != 5)
	goto f4
f5:
	h8 = 1
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = h8
	cQ = h8
	goto f6
f7:
	ia = cS | 134217728
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = ia
	ef = ia
	goto f8
f9:
	ib = ef | 268435456
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = ib
	eg = ib
	goto ga
gb:
	ic = cT | 128
	*(*int64)(unsafe.Add(a, uint64(d)+104)) = ic
	eh = ic
	goto gc
gd:
	id = eh | 256
	*(*int64)(unsafe.Add(a, uint64(d)+104)) = id
	ei = id
	goto ge
gf:
	ie = ei | 512
	*(*int64)(unsafe.Add(a, uint64(d)+104)) = ie
	ej = ie
	goto gg
e7:
	m.StepsLeft = b - 1
	Fn1492(m, mZ)
	a = m.M
	b = m.StepsLeft
	goto e8
c5:
	in = cU | 72057594037927936
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = in
	el = in
	goto c6
c7:
	ip = ek | 64
	*(*int64)(unsafe.Add(a, uint64(d)+104)) = ip
	cV = ip
	goto c8
c9:
	cX = cV
	goto J
da:
	is = cX | 134217728
	*(*int64)(unsafe.Add(a, uint64(d)+104)) = is
	em = is
	goto db
dd:
	nb = *(*int64)(unsafe.Add(a, uint64(e+8)))
	if nb != 0 {
		goto M
	}
	nc = *(*int64)(unsafe.Add(a, uint64(e+16)))
	if nc != 0 {
		goto M
	}
	if f == 0 {
		aS = aR
		goto dh
	}
	goto de
do:
	iy = cY | 16384
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = iy
	eq = iy
	goto dp
dq:
	iz = eq | 1024
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = iz
	er = iz
	goto dr
ds:
	iA = er | 2048
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = iA
	es = iA
	goto dt
du:
	iB = es | 2305843009213693952
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = iB
	et = iB
	goto dv
dw:
	iC = et | 4611686018427387904
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = iC
	c0 = iC
	goto dx
dy:
	iD = cZ | 4096
	*(*int64)(unsafe.Add(a, uint64(d)+104)) = iD
	eu = iD
	goto dz
dA:
	iE = eu | 8192
	*(*int64)(unsafe.Add(a, uint64(d)+104)) = iE
	ev = iE
	goto dB
dC:
	iF = ev | 16384
	*(*int64)(unsafe.Add(a, uint64(d)+104)) = iF
	ew = iF
	goto dD
dE:
	iG = ew | 4294967296
	*(*int64)(unsafe.Add(a, uint64(d)+104)) = iG
	ex = iG
	goto dF
dG:
	iH = ex | 8589934592
	*(*int64)(unsafe.Add(a, uint64(d)+104)) = iH
	ey = iH
	goto dH
dI:
	iI = ey | 1024
	*(*int64)(unsafe.Add(a, uint64(d)+104)) = iI
	ez = iI
	goto dJ
dK:
	iJ = ez | 2048
	*(*int64)(unsafe.Add(a, uint64(d)+104)) = iJ
	eA = iJ
	goto dL
dM:
	iM = eA | 1073741824
	*(*int64)(unsafe.Add(a, uint64(d)+104)) = iM
	eB = iM
	goto dN
dO:
	nO = *(*int64)(unsafe.Add(a, uint64(e+48)))
	if nO != 0 {
		goto gk
	}
	eC = af
gl:
	nP = *(*int64)(unsafe.Add(a, uint64(e+160)))
	if nP != 0 {
		goto gm
	}
	eD = eC
gn:
	nQ = *(*int64)(unsafe.Add(a, uint64(e+272)))
	if nQ != 0 {
		goto gp
	}
	eE = eD
gq:
	nR = *(*int64)(unsafe.Add(a, uint64(e+384)))
	if nR != 0 {
		iU = eE
		goto dV
	}
	t = eE
	I = aY
	goto p
gk:
	iO = af | 4
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = iO
	eC = iO
	goto gl
gm:
	iP = eC | 16
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = iP
	eD = iP
	goto gn
gp:
	iQ = eD | 32
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = iQ
	eE = iQ
	goto gq
dP:
	iR = af | 4
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = iR
	eF = iR
	goto dQ
dR:
	iS = eF | 16
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = iS
	eG = iS
	goto dS
dT:
	iT = eG | 32
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = iT
	eH = iT
	goto dU
dW:
	if f != 1 {
		goto gr
	}
gs:
	nY = *(*int64)(unsafe.Add(a, uint64(e+104)))
	if nY != 0 {
		goto t
	}
	nZ = *(*int64)(unsafe.Add(a, uint64(e+120)))
	if nZ == 0 {
		eI = t
		goto gt
	}
t:
	iW = t | 16
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = iW
	eI = iW
gt:
	if f == 1 {
		c2 = eI
		goto gu
	}
	bJ = eI
gv:
	n0 = *(*int64)(unsafe.Add(a, uint64(e+208)))
	if n0 != 0 {
		c3 = bJ
		goto u
	}
	n1 = *(*int64)(unsafe.Add(a, uint64(e+224)))
	if n1 != 0 {
		c3 = bJ
		goto u
	}
	if f == 0 {
		bK = bJ
		goto gw
	}
	c2 = bJ
gu:
	n2 = *(*int64)(unsafe.Add(a, uint64(e+216)))
	if n2 != 0 {
		c3 = c2
		goto u
	}
	n3 = *(*int64)(unsafe.Add(a, uint64(e+232)))
	if n3 == 0 {
		eJ = c2
		goto gx
	}
	c3 = c2
u:
	iX = c3 | 32
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = iX
	eJ = iX
gx:
	if f == 1 {
		c4 = eJ
		goto gy
	}
	bK = eJ
gw:
	n4 = *(*int64)(unsafe.Add(a, uint64(e+320)))
	if n4 != 0 {
		c5 = bK
		goto v
	}
	n5 = *(*int64)(unsafe.Add(a, uint64(e+336)))
	if n5 != 0 {
		c5 = bK
		goto v
	}
	if f == 0 {
		c6 = bK
		eK = I
		goto X
	}
	c4 = bK
gy:
	n6 = *(*int64)(unsafe.Add(a, uint64(e+328)))
	if n6 != 0 {
		c5 = c4
		goto v
	}
	n7 = *(*int64)(unsafe.Add(a, uint64(e+344)))
	if n7 == 0 {
		c6 = c4
		eK = I
		goto X
	}
	c5 = c4
v:
	iY = I | 1
	*(*int64)(unsafe.Add(a, uint64(d)+104)) = iY
	c6 = c5
	eK = iY
X:
	n8 = *(*int64)(unsafe.Add(a, uint64(e+816)))
	if n8 == 0 {
		J = c6
		goto c
	}
	*(*int64)(unsafe.Add(a, uint64(d)+104)) = eK | 32
	J = c6
	goto c
gr:
	nW = *(*int64)(unsafe.Add(a, uint64(e+96)))
	if nW != 0 {
		goto t
	}
	nX = *(*int64)(unsafe.Add(a, uint64(e+112)))
	if nX != 0 {
		goto t
	}
	if f == 0 {
		bJ = t
		goto gv
	}
	goto gs
dX:
	n9 = *(*int64)(unsafe.Add(a, uint64(e+8)))
	if n9 != 0 {
		goto gz
	}
	eL = t
gA:
	if guarded && uint64(e - -64) >= m.MaxMem || !guarded && uint64(e - -64)|(m.MemSize.Load()-uint64(e - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	oa = *(*int64)(unsafe.Add(a, uint64(e - -64)))
	if oa != 0 {
		goto gB
	}
	eM = eL
gC:
	ob = *(*int64)(unsafe.Add(a, uint64(e+176)))
	if ob != 0 {
		goto gD
	}
	eN = eM
gE:
	oc = *(*int64)(unsafe.Add(a, uint64(e+288)))
	if oc != 0 {
		goto gF
	}
	eO = I
gG:
	od = *(*int64)(unsafe.Add(a, uint64(e+840)))
	if od != 0 {
		goto gH
	}
	i4 = eO
gI:
	oe = *(*int64)(unsafe.Add(a, uint64(e+848)))
	if oe != 0 {
		goto gJ
	}
gK:
	of = *(*int64)(unsafe.Add(a, uint64(e+528)))
	if of != 0 {
		goto gL
	}
	eP = eN
gM:
	og = *(*int64)(unsafe.Add(a, uint64(e+536)))
	if og != 0 {
		goto gN
	}
	eQ = eP
gO:
	oh = *(*int64)(unsafe.Add(a, uint64(e+544)))
	if oh != 0 {
		goto gP
	}
	eR = eQ
gQ:
	oi = *(*int64)(unsafe.Add(a, uint64(e+760)))
	if oi != 0 {
		goto gR
	}
	eS = eR
gS:
	oj = *(*int64)(unsafe.Add(a, uint64(e+768)))
	if oj == 0 {
		J = eS
		goto c
	}
	i9 = eS | 4194304
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = i9
	J = i9
	goto c
gz:
	iZ = t | 4
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = iZ
	eL = iZ
	goto gA
gB:
	i0 = eL | 16
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = i0
	eM = i0
	goto gC
gD:
	i1 = eM | 32
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = i1
	eN = i1
	goto gE
gF:
	i2 = I | 1
	*(*int64)(unsafe.Add(a, uint64(d)+104)) = i2
	eO = i2
	goto gG
gH:
	i3 = eO | 1024
	*(*int64)(unsafe.Add(a, uint64(d)+104)) = i3
	i4 = i3
	goto gI
gJ:
	*(*int64)(unsafe.Add(a, uint64(d)+104)) = i4 | 2048
	goto gK
gL:
	i5 = eN | 67108864
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = i5
	eP = i5
	goto gM
gN:
	i6 = eP | 274877906944
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = i6
	eQ = i6
	goto gO
gP:
	i7 = eQ | 549755813888
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = i7
	eR = i7
	goto gQ
gR:
	i8 = eR | 2097152
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = i8
	eS = i8
	goto gS
dY:
	ok = *(*int64)(unsafe.Add(a, uint64(e+32)))
	if ok != 0 {
		goto gT
	}
	eT = t
gU:
	ol = *(*int64)(unsafe.Add(a, uint64(e+144)))
	if ol != 0 {
		goto gV
	}
	eU = eT
gW:
	om = *(*int64)(unsafe.Add(a, uint64(e+256)))
	if om != 0 {
		goto gX
	}
	eV = eU
gY:
	on = *(*int64)(unsafe.Add(a, uint64(e+368)))
	if on == 0 {
		J = eV
		goto c
	}
	*(*int64)(unsafe.Add(a, uint64(d)+104)) = I | 1
	J = eV
	goto c
gT:
	ja = t | 4
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = ja
	eT = ja
	goto gU
gV:
	jb = eT | 16
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = jb
	eU = jb
	goto gW
gX:
	jc = eU | 32
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = jc
	eV = jc
	goto gY
dZ:
	jd = t | 4
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = jd
	eW = jd
	goto d0
d1:
	je = eW | 16
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = je
	eX = je
	goto d2
d3:
	jf = eX | 32
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = jf
	eY = jf
	goto d4
d5:
	jg = J | 256
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = jg
	eZ = jg
	goto d6
d7:
	jh = eZ | 512
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = jh
	e0 = jh
	goto d8
d9:
	ji = e0 | 32768
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = ji
	e1 = ji
	goto ea
eb:
	jj = e1 | 65536
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = jj
	jk = jj
	goto ec
ed:
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = jk | 131072
	goto ee
ef:
	oy = *(*int64)(unsafe.Add(a, uint64(d)+104))
	*(*int64)(unsafe.Add(a, uint64(d)+104)) = oy | 268435456
	goto eg
eh:
	oA = *(*int64)(unsafe.Add(a, uint64(d)+104))
	*(*int64)(unsafe.Add(a, uint64(d)+104)) = oA | 536870912
	goto ei
ej:
	oC = *(*int64)(unsafe.Add(a, uint64(d)+96))
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = oC | 262144
	goto ek
el:
	oE = *(*int64)(unsafe.Add(a, uint64(d)+96))
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = oE | 524288
	goto em
en:
	oL = *(*int64)(unsafe.Add(a, uint64(d)+96))
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = oL | 8388608
	goto eo
ep:
	oM = *(*int64)(unsafe.Add(a, uint64(e+520)))
	if oM != 0 {
		goto gZ
	}
g0:
	if f0 != 0 {
		goto g1
	}
	oO = *(*int64)(unsafe.Add(a, uint64(e+528)))
	if oO != 0 {
		goto g2
	}
g3:
	oQ = *(*int64)(unsafe.Add(a, uint64(e+536)))
	if oQ != 0 {
		goto g4
	}
g5:
	oS = *(*int64)(unsafe.Add(a, uint64(e+544)))
	if oS == 0 {
		goto g6
	}
	jn = 549755813888
g7:
	oT = *(*int64)(unsafe.Add(a, uint64(d)+96))
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = jn | oT
g6:
	oU = *(*int64)(unsafe.Add(a, uint64(e+616)))
	if oU != 0 {
		goto g8
	}
g9:
	oW = *(*int64)(unsafe.Add(a, uint64(e+624)))
	if oW != 0 {
		goto ha
	}
hb:
	oY = *(*int64)(unsafe.Add(a, uint64(e+632)))
	if oY != 0 {
		goto hc
	}
hd:
	o0 = *(*int64)(unsafe.Add(a, uint64(e+872)))
	if o0 != 0 {
		goto he
	}
hf:
	o2 = *(*int64)(unsafe.Add(a, uint64(e+904)))
	if o2 != 0 {
		goto hg
	}
hh:
	if f == 0 {
		goto S
	}
	goto eq
gZ:
	oN = *(*int64)(unsafe.Add(a, uint64(d)+96))
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = oN | int64(-9223372036854775807-1)
	goto g0
g1:
	jn = 824700829696
	goto g7
g2:
	oP = *(*int64)(unsafe.Add(a, uint64(d)+96))
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = oP | 67108864
	goto g3
g4:
	oR = *(*int64)(unsafe.Add(a, uint64(d)+96))
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = oR | 274877906944
	goto g5
g8:
	oV = *(*int64)(unsafe.Add(a, uint64(d)+104))
	*(*int64)(unsafe.Add(a, uint64(d)+104)) = oV | 2
	goto g9
ha:
	oX = *(*int64)(unsafe.Add(a, uint64(d)+96))
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = oX | 8589934592
	goto hb
hc:
	oZ = *(*int64)(unsafe.Add(a, uint64(d)+96))
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = oZ | 17179869184
	goto hd
he:
	o1 = *(*int64)(unsafe.Add(a, uint64(d)+104))
	*(*int64)(unsafe.Add(a, uint64(d)+104)) = o1 | 34359738368
	goto hf
hg:
	o3 = *(*int64)(unsafe.Add(a, uint64(d)+96))
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = o3 | 2199023255552
	goto hh
er:
	jo = 492581209243648
	goto ex
es:
	o5 = *(*int64)(unsafe.Add(a, uint64(d)+96))
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = o5 | 281474976710656
	goto et
eu:
	o7 = *(*int64)(unsafe.Add(a, uint64(d)+96))
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = o7 | 70368744177664
	goto ev
ey:
	pb = *(*int64)(unsafe.Add(a, uint64(d)+104))
	*(*int64)(unsafe.Add(a, uint64(d)+104)) = pb | 4
	goto ez
eA:
	pd = *(*int64)(unsafe.Add(a, uint64(d)+96))
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = pd | 562949953421312
	goto eB
eC:
	ph = *(*int64)(unsafe.Add(a, uint64(e+504)))
	if ph == 0 {
		goto eE
	}
	goto eD
eF:
	pk = *(*int64)(unsafe.Add(a, uint64(d)+96))
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = pk | 4194304
	goto eG
eH:
	pm = *(*int64)(unsafe.Add(a, uint64(d)+104))
	*(*int64)(unsafe.Add(a, uint64(d)+104)) = pm | 8388608
	goto eI
eJ:
	po = *(*int64)(unsafe.Add(a, uint64(d)+104))
	*(*int64)(unsafe.Add(a, uint64(d)+104)) = po | 16777216
	goto eK
eL:
	pq = *(*int64)(unsafe.Add(a, uint64(d)+104))
	*(*int64)(unsafe.Add(a, uint64(d)+104)) = pq | 17179869184
	goto eM
eN:
	ps = *(*int64)(unsafe.Add(a, uint64(d)+104))
	*(*int64)(unsafe.Add(a, uint64(d)+104)) = ps | 68719476736
	goto eO
eP:
	pv = *(*int64)(unsafe.Add(a, uint64(e+664)))
	if pv != 0 {
		goto hi
	}
hj:
	px = *(*int64)(unsafe.Add(a, uint64(e+672)))
	if px == 0 {
		goto r
	}
	py = *(*int64)(unsafe.Add(a, uint64(d)+96))
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = py | 36028797018963968
	goto r
hi:
	pw = *(*int64)(unsafe.Add(a, uint64(d)+96))
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = pw | 18014398509481984
	goto hj
eQ:
	pA = *(*int64)(unsafe.Add(a, uint64(d)+96))
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = pA | 536870912
	goto eR
eS:
	pC = *(*int64)(unsafe.Add(a, uint64(d)+96))
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = pC | 1073741824
	goto eT
eU:
	pG = *(*int64)(unsafe.Add(a, uint64(d)+96))
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = pG | 1099511627776
	goto eV
eW:
	pH = *(*int64)(unsafe.Add(a, uint64(e+560)))
	if pH != 0 {
		goto hk
	}
hl:
	pJ = *(*int64)(unsafe.Add(a, uint64(e+568)))
	if pJ != 0 {
		goto hm
	}
hn:
	pL = *(*int64)(unsafe.Add(a, uint64(e+552)))
	if pL != 0 {
		goto ho
	}
hp:
	if f == 1 {
		goto s
	}
	goto eX
hk:
	pI = *(*int64)(unsafe.Add(a, uint64(d)+96))
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = pI | 70368744177664
	goto hl
hm:
	pK = *(*int64)(unsafe.Add(a, uint64(d)+96))
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = pK | 140737488355328
	goto hn
ho:
	pM = *(*int64)(unsafe.Add(a, uint64(d)+96))
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = pM | 281474976710656
	goto hp
eY:
	pO = *(*int64)(unsafe.Add(a, uint64(d)+96))
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = pO | 67108864
	goto eZ
e0:
	pQ = *(*int64)(unsafe.Add(a, uint64(d)+96))
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = pQ | 274877906944
	goto e1
e2:
	pS = *(*int64)(unsafe.Add(a, uint64(d)+96))
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = pS | 549755813888
	goto e3
cM:
	a0 = v + 80
	if guarded && uint64(a0) >= m.MaxMem || !guarded && uint64(a0)|(m.MemSize.Load()-uint64(a0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a0))) = a0
	if !guarded && uint64(v+88)|(m.MemSize.Load()-uint64(v+88+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(v+88))) = a0
	m.StepsLeft = b - 1
	Fn16285(m, v, 2231152)
	a = m.M
	b = m.StepsLeft
	goto cN
cW:
	*(*int64)(unsafe.Add(a, uint64(c+552))) = 5625
	if D == -1 {
		goto Y
	}
	lj = int32(*(*uint16)(unsafe.Add(a, uint64(c+724))))
	if D == lj {
		goto Y
	}
	jG = *(*int64)(unsafe.Add(a, uint64(c+224)))
	if jG == 0 {
		goto hq
	}
	jH = jG
hr:
	*(*int64)(unsafe.Add(a, uint64(d+56))) = jH
	*(*int32)(unsafe.Add(a, uint64(d+48))) = D
	*(*int64)(unsafe.Add(a, uint64(d)+40)) = hq
	*(*int64)(unsafe.Add(a, uint64(d)+32)) = 773139
	jI = d + 32
	qs = m.G0
	jJ = 16
	a4 = qs - jJ
	m.G0 = a4
	if guarded && uint64(a4) >= m.MaxMem || !guarded && uint64(a4)|(m.MemSize.Load()-uint64(a4+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a4)+8)) = jI
	m.StepsLeft = b - 1
	Fn1592(m, 773469, jI)
	a = m.M
	b = m.StepsLeft
	m.G0 = a4 + jJ
Y:
	f6 = 1
	qt = *(*int64)(unsafe.Add(a, uint64(c+608)))
	bP = qt + 104
	if guarded && uint64(bP) >= m.MaxMem || !guarded && uint64(bP)|(m.MemSize.Load()-uint64(bP+4)) >= 1<<48 {
		panic(oob{})
	}
	dL = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(bP))), base.Ui32(f6)))
	if dL == 0 {
		goto hs
	}
	if 0 <= dL+1|dL {
		goto ht
	}
	f7 = f6
hu:
	m.StepsLeft = b - 1
	Fn8760(m, bP, f7)
	a = m.M
	b = m.StepsLeft
ht:
	qu = 0
	qv = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(c+728))), base.Ui64(int64(1))))
	qw = 12079056
	jK = m.G1
	qx = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[61])), base.Ui64(jK), base.Ui64(qu)))
	if qx != jK {
		goto hv
	}
hw:
	E = 0
	goto b
cO:
	dK = -12
	goto G
F:
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+8)) >= 1<<48 {
		panic(oob{})
	}
	p5 = *(*int64)(unsafe.Add(a, uint64(l)))
	m.StepsLeft = b - 1
	Fn2969(m, p5)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(l))) = 0
	dI = f3
	goto cQ
cP:
	jt = 0
	m.StepsLeft = b - 1
	Fn427(m, 273672, 483, jt, jt)
	a = m.M
	b = m.StepsLeft
	f3 = -16
	goto F
cR:
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d))) = 773139
	p6 = m.G0
	ju = 16
	a1 = p6 - ju
	m.G0 = a1
	if guarded && uint64(a1) >= m.MaxMem || !guarded && uint64(a1)|(m.MemSize.Load()-uint64(a1+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a1)+8)) = d
	m.StepsLeft = b - 1
	Fn1592(m, 773293, d)
	a = m.M
	b = m.StepsLeft
	m.G0 = a1 + ju
	jv = c + 600
	p7 = *(*int64)(unsafe.Add(a, uint64(jv)))
	m.StepsLeft = b - 1
	Fn3483(m, p7)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(jv))) = 0
	dK = dI
	goto G
cS:
	m.StepsLeft = b - 1
	Fn1489(m, qa)
	a = m.M
	b = m.StepsLeft
	goto cT
cU:
	*(*int64)(unsafe.Add(a, uint64(c+408))) = 0
	*(*int32)(unsafe.Add(a, uint64(c+380))) = 0
	lh = f4 | 256
	*(*uint16)(unsafe.Add(a, uint64(jz))) = uint16(lh)
	goto cV
cX:
	m.StepsLeft = b - 1
	Fn1492(m, qf)
	a = m.M
	b = m.StepsLeft
	goto cY
cZ:
	m.StepsLeft = b - 1
	Fn1489(m, qj)
	a = m.M
	b = m.StepsLeft
	goto c0
c1:
	qm = *(*int64)(unsafe.Add(a, _consts[64]))
	if guarded && uint64(Q+96) >= m.MaxMem || !guarded && uint64(Q+96)|(m.MemSize.Load()-uint64(Q+96+4)) >= 1<<48 {
		panic(oob{})
	}
	li = *(*int32)(unsafe.Add(a, uint64(Q+96)))
	if !guarded && uint64(Q+100)|(m.MemSize.Load()-uint64(Q+100+4)) >= 1<<48 {
		panic(oob{})
	}
	qn = int64(*(*uint32)(unsafe.Add(a, uint64(Q+100))))
	m.StepsLeft = b - 1
	Fn10212(m, qm, li, qn)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn16290(m, Q)
	a = m.M
	b = m.StepsLeft
	goto c2
c3:
	m.StepsLeft = b - 1
	Fn1492(m, qp)
	a = m.M
	b = m.StepsLeft
	goto c4
hq:
	qr = *(*int64)(unsafe.Add(a, uint64(c9)))
	jH = qr
	goto hr
hs:
	f7 = 2
	goto hu
hv:
	m.StepsLeft = b - 1
	Fn1492(m, qw)
	a = m.M
	b = m.StepsLeft
	goto hw
bl:
	qz = *(*int64)(unsafe.Add(a, uint64(c+144)))
	jM = qz
	goto bm
bn:
	jN = 822076
	goto bo
bv:
	qC = *(*int64)(unsafe.Add(a, uint64(c+1576)))
	if qC != 0 {
	}
	qD = *(*int64)(unsafe.Add(a, uint64(c+1448)))
	m.StepsLeft = b - 1
	Fn1488(m, qD)
	a = m.M
	b = m.StepsLeft
	fa = c + 1472
	jP = *(*int64)(unsafe.Add(a, uint64(fa)))
	if jP != fa {
		goto hx
	}
hy:
	fb = c + 1456
	jQ = *(*int64)(unsafe.Add(a, uint64(fb)))
	if jQ != fb {
		goto hz
	}
hA:
	jS = c + 1496
	qG = *(*int64)(unsafe.Add(a, uint64(jS)))
	m.StepsLeft = b - 1
	Fn3483(m, qG)
	a = m.M
	b = m.StepsLeft
	jT = 0
	if guarded && uint64(p - -64) >= m.MaxMem || !guarded && uint64(p - -64)|(m.MemSize.Load()-uint64(p - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(p - -64))) = jT
	*(*int64)(unsafe.Add(a, uint64(jS))) = jT
	qH = *(*int64)(unsafe.Add(a, uint64(c+1448)))
	m.StepsLeft = b - 1
	Fn1491(m, qH)
	a = m.M
	b = m.StepsLeft
	goto D
hx:
	r = jP
hB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+8)) >= 1<<48 {
		panic(oob{})
	}
	ag = *(*int64)(unsafe.Add(a, uint64(r)))
	bQ = 8
	dc = r + bQ
	if !guarded && uint64(dc)|(m.MemSize.Load()-uint64(dc+8)) >= 1<<48 {
		panic(oob{})
	}
	bR = *(*int64)(unsafe.Add(a, uint64(dc)))
	if guarded && uint64(ag+bQ) >= m.MaxMem || !guarded && uint64(ag+bQ)|(m.MemSize.Load()-uint64(ag+bQ+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ag+bQ))) = bR
	if guarded && uint64(bR) >= m.MaxMem || !guarded && uint64(bR)|(m.MemSize.Load()-uint64(bR+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bR))) = ag
	*(*int64)(unsafe.Add(a, uint64(dc))) = 290
	*(*int64)(unsafe.Add(a, uint64(r))) = 256
	if !guarded && uint64(r+44)|(m.MemSize.Load()-uint64(r+44+4)) >= 1<<48 {
		panic(oob{})
	}
	lk = *(*int32)(unsafe.Add(a, uint64(r+44)))
	if lk != 0 {
		goto hC
	}
hD:
	m.StepsLeft = b - 1
	Fn3483(m, r)
	a = m.M
	b = m.StepsLeft
	if ag != fa {
		r = ag
		goto hB
	}
	goto hy
hC:
	if !guarded && uint64(r+56)|(m.MemSize.Load()-uint64(r+56+8)) >= 1<<48 {
		panic(oob{})
	}
	qE = *(*int64)(unsafe.Add(a, uint64(r+56)))
	m.StepsLeft = b - 1
	Fn3483(m, qE)
	a = m.M
	b = m.StepsLeft
	goto hD
hz:
	w = jQ
hE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+8)) >= 1<<48 {
		panic(oob{})
	}
	ah = *(*int64)(unsafe.Add(a, uint64(w)))
	bS = 8
	dd = w + bS
	if !guarded && uint64(dd)|(m.MemSize.Load()-uint64(dd+8)) >= 1<<48 {
		panic(oob{})
	}
	bT = *(*int64)(unsafe.Add(a, uint64(dd)))
	if guarded && uint64(ah+bS) >= m.MaxMem || !guarded && uint64(ah+bS)|(m.MemSize.Load()-uint64(ah+bS+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ah+bS))) = bT
	if guarded && uint64(bT) >= m.MaxMem || !guarded && uint64(bT)|(m.MemSize.Load()-uint64(bT+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bT))) = ah
	*(*int64)(unsafe.Add(a, uint64(dd))) = 290
	*(*int64)(unsafe.Add(a, uint64(w))) = 256
	bU = w + 16
	if !guarded && uint64(bU)|(m.MemSize.Load()-uint64(bU+8)) >= 1<<48 {
		panic(oob{})
	}
	jR = *(*int64)(unsafe.Add(a, uint64(bU)))
	if jR != bU {
		goto hF
	}
hG:
	if !guarded && uint64(w+184)|(m.MemSize.Load()-uint64(w+184+8)) >= 1<<48 {
		panic(oob{})
	}
	qF = *(*int64)(unsafe.Add(a, uint64(w+184)))
	m.StepsLeft = b - 1
	Fn3483(m, qF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3483(m, w)
	a = m.M
	b = m.StepsLeft
	if ah != fb {
		w = ah
		goto hE
	}
	goto hA
hF:
	ai = jR
hH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(ai) >= m.MaxMem || !guarded && uint64(ai)|(m.MemSize.Load()-uint64(ai+8)) >= 1<<48 {
		panic(oob{})
	}
	aj = *(*int64)(unsafe.Add(a, uint64(ai)))
	bV = 8
	de = ai + bV
	if !guarded && uint64(de)|(m.MemSize.Load()-uint64(de+8)) >= 1<<48 {
		panic(oob{})
	}
	bW = *(*int64)(unsafe.Add(a, uint64(de)))
	if guarded && uint64(aj+bV) >= m.MaxMem || !guarded && uint64(aj+bV)|(m.MemSize.Load()-uint64(aj+bV+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aj+bV))) = bW
	if guarded && uint64(bW) >= m.MaxMem || !guarded && uint64(bW)|(m.MemSize.Load()-uint64(bW+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bW))) = aj
	*(*int64)(unsafe.Add(a, uint64(de))) = 290
	*(*int64)(unsafe.Add(a, uint64(ai))) = 256
	if aj != bU {
		ai = aj
		goto hH
	}
	goto hG
bp:
	bX = c + 1424
	if bX == 0 {
		goto Z
	}
	qJ = *(*int64)(unsafe.Add(a, uint64(c+1496)))
	if qJ != 0 {
		goto hI
	}
Z:
	goto bq
hI:
	qK = *(*int64)(unsafe.Add(a, uint64(c+1576)))
	if qK != 0 {
	}
	qL = *(*int64)(unsafe.Add(a, uint64(c+1448)))
	m.StepsLeft = b - 1
	Fn1488(m, qL)
	a = m.M
	b = m.StepsLeft
	fc = c + 1472
	jV = *(*int64)(unsafe.Add(a, uint64(fc)))
	if jV != fc {
		goto hJ
	}
hK:
	fd = c + 1456
	jW = *(*int64)(unsafe.Add(a, uint64(fd)))
	if jW != fd {
		goto hL
	}
hM:
	jY = c + 1496
	qO = *(*int64)(unsafe.Add(a, uint64(jY)))
	m.StepsLeft = b - 1
	Fn3483(m, qO)
	a = m.M
	b = m.StepsLeft
	jZ = 0
	if guarded && uint64(bX - -64) >= m.MaxMem || !guarded && uint64(bX - -64)|(m.MemSize.Load()-uint64(bX - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bX - -64))) = jZ
	*(*int64)(unsafe.Add(a, uint64(jY))) = jZ
	qP = *(*int64)(unsafe.Add(a, uint64(c+1448)))
	m.StepsLeft = b - 1
	Fn1491(m, qP)
	a = m.M
	b = m.StepsLeft
	goto Z
hJ:
	s = jV
hN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+8)) >= 1<<48 {
		panic(oob{})
	}
	ak = *(*int64)(unsafe.Add(a, uint64(s)))
	bY = 8
	df = s + bY
	if !guarded && uint64(df)|(m.MemSize.Load()-uint64(df+8)) >= 1<<48 {
		panic(oob{})
	}
	bZ = *(*int64)(unsafe.Add(a, uint64(df)))
	if guarded && uint64(ak+bY) >= m.MaxMem || !guarded && uint64(ak+bY)|(m.MemSize.Load()-uint64(ak+bY+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ak+bY))) = bZ
	if guarded && uint64(bZ) >= m.MaxMem || !guarded && uint64(bZ)|(m.MemSize.Load()-uint64(bZ+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bZ))) = ak
	*(*int64)(unsafe.Add(a, uint64(df))) = 290
	*(*int64)(unsafe.Add(a, uint64(s))) = 256
	if !guarded && uint64(s+44)|(m.MemSize.Load()-uint64(s+44+4)) >= 1<<48 {
		panic(oob{})
	}
	ll = *(*int32)(unsafe.Add(a, uint64(s+44)))
	if ll != 0 {
		goto hO
	}
hP:
	m.StepsLeft = b - 1
	Fn3483(m, s)
	a = m.M
	b = m.StepsLeft
	if ak != fc {
		s = ak
		goto hN
	}
	goto hK
hO:
	if !guarded && uint64(s+56)|(m.MemSize.Load()-uint64(s+56+8)) >= 1<<48 {
		panic(oob{})
	}
	qM = *(*int64)(unsafe.Add(a, uint64(s+56)))
	m.StepsLeft = b - 1
	Fn3483(m, qM)
	a = m.M
	b = m.StepsLeft
	goto hP
hL:
	x = jW
hQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(x) >= m.MaxMem || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+8)) >= 1<<48 {
		panic(oob{})
	}
	al = *(*int64)(unsafe.Add(a, uint64(x)))
	b0 = 8
	dg = x + b0
	if !guarded && uint64(dg)|(m.MemSize.Load()-uint64(dg+8)) >= 1<<48 {
		panic(oob{})
	}
	b1 = *(*int64)(unsafe.Add(a, uint64(dg)))
	if guarded && uint64(al+b0) >= m.MaxMem || !guarded && uint64(al+b0)|(m.MemSize.Load()-uint64(al+b0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(al+b0))) = b1
	if guarded && uint64(b1) >= m.MaxMem || !guarded && uint64(b1)|(m.MemSize.Load()-uint64(b1+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b1))) = al
	*(*int64)(unsafe.Add(a, uint64(dg))) = 290
	*(*int64)(unsafe.Add(a, uint64(x))) = 256
	b2 = x + 16
	if !guarded && uint64(b2)|(m.MemSize.Load()-uint64(b2+8)) >= 1<<48 {
		panic(oob{})
	}
	jX = *(*int64)(unsafe.Add(a, uint64(b2)))
	if jX != b2 {
		goto hR
	}
hS:
	if !guarded && uint64(x+184)|(m.MemSize.Load()-uint64(x+184+8)) >= 1<<48 {
		panic(oob{})
	}
	qN = *(*int64)(unsafe.Add(a, uint64(x+184)))
	m.StepsLeft = b - 1
	Fn3483(m, qN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3483(m, x)
	a = m.M
	b = m.StepsLeft
	if al != fd {
		x = al
		goto hQ
	}
	goto hM
hR:
	am = jX
hT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(am) >= m.MaxMem || !guarded && uint64(am)|(m.MemSize.Load()-uint64(am+8)) >= 1<<48 {
		panic(oob{})
	}
	an = *(*int64)(unsafe.Add(a, uint64(am)))
	b3 = 8
	dh = am + b3
	if !guarded && uint64(dh)|(m.MemSize.Load()-uint64(dh+8)) >= 1<<48 {
		panic(oob{})
	}
	b4 = *(*int64)(unsafe.Add(a, uint64(dh)))
	if guarded && uint64(an+b3) >= m.MaxMem || !guarded && uint64(an+b3)|(m.MemSize.Load()-uint64(an+b3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(an+b3))) = b4
	if guarded && uint64(b4) >= m.MaxMem || !guarded && uint64(b4)|(m.MemSize.Load()-uint64(b4+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b4))) = an
	*(*int64)(unsafe.Add(a, uint64(dh))) = 290
	*(*int64)(unsafe.Add(a, uint64(am))) = 256
	if an != b2 {
		am = an
		goto hT
	}
	goto hS
br:
	b5 = fe + 120
	if guarded && uint64(b5) >= m.MaxMem || !guarded && uint64(b5)|(m.MemSize.Load()-uint64(b5+8)) >= 1<<48 {
		panic(oob{})
	}
	qQ = *(*int64)(unsafe.Add(a, uint64(b5)))
	if L == qQ {
		goto hU
	}
	ff = fe
hV:
	if ff != 0 {
		goto hW
	}
hX:
	*(*int64)(unsafe.Add(a, uint64(L))) = 0
	goto bs
hU:
	*(*int64)(unsafe.Add(a, uint64(b5))) = 0
	qR = *(*int64)(unsafe.Add(a, uint64(L)))
	ff = qR
	goto hV
hW:
	m.StepsLeft = b - 1
	Fn16290(m, ff)
	a = m.M
	b = m.StepsLeft
	goto hX
bt:
	h = j0
hY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	j1 = *(*int64)(unsafe.Add(a, uint64(h)))
	if h == 0 {
		goto h
	}
	if !guarded && uint64(h+32)|(m.MemSize.Load()-uint64(h+32+8)) >= 1<<48 {
		panic(oob{})
	}
	j2 = *(*int64)(unsafe.Add(a, uint64(h+32)))
	if j2 == 0 {
		goto h
	}
	a6 = j2 + 32
	m.StepsLeft = b - 1
	Fn1532(m, a6)
	a = m.M
	b = m.StepsLeft
	b6 = *(*int64)(unsafe.Add(a, uint64(h)))
	b7 = 8
	j3 = h + b7
	b8 = *(*int64)(unsafe.Add(a, uint64(j3)))
	if guarded && uint64(b6+b7) >= m.MaxMem || !guarded && uint64(b6+b7)|(m.MemSize.Load()-uint64(b6+b7+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b6+b7))) = b8
	if guarded && uint64(b8) >= m.MaxMem || !guarded && uint64(b8)|(m.MemSize.Load()-uint64(b8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b8))) = b6
	*(*int64)(unsafe.Add(a, uint64(j3))) = 290
	*(*int64)(unsafe.Add(a, uint64(h))) = 256
	qS = 0
	if guarded && uint64(a6) >= m.MaxMem || !guarded && uint64(a6)|(m.MemSize.Load()-uint64(a6+2)) >= 1<<48 {
		panic(oob{})
	}
	ln = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(a6)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[29]) {
		panic(oob{})
	}
	lo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[8]))))
	if lo != 0 {
		goto hZ
	}
h0:
	if !guarded && uint64(h+48)|(m.MemSize.Load()-uint64(h+48+8)) >= 1<<48 {
		panic(oob{})
	}
	b9 = *(*int64)(unsafe.Add(a, uint64(h+48)))
	if b9 == 0 {
		goto aa
	}
	if guarded && uint64(b9+16) >= m.MaxMem || !guarded && uint64(b9+16)|(m.MemSize.Load()-uint64(b9+16+8)) >= 1<<48 {
		panic(oob{})
	}
	j4 = *(*int64)(unsafe.Add(a, uint64(b9+16)))
	if j4 == 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	m.T0[j4].(func(*base.Module, int64))(m, h)
	a = m.M
	b = m.StepsLeft
aa:
	j5 = 0
	*(*int64)(unsafe.Add(a, uint64(h+32))) = j5
	if !guarded && uint64(h+136)|(m.MemSize.Load()-uint64(h+136+8)) >= 1<<48 {
		panic(oob{})
	}
	ao = *(*int64)(unsafe.Add(a, uint64(h+136)))
	if ao != j5 {
		goto h1
	}
	cc = *(*int64)(unsafe.Add(a, uint64(h+48)))
	if cc == 0 {
		goto ab
	}
	if guarded && uint64(cc+40) >= m.MaxMem || !guarded && uint64(cc+40)|(m.MemSize.Load()-uint64(cc+40+8)) >= 1<<48 {
		panic(oob{})
	}
	ka = *(*int64)(unsafe.Add(a, uint64(cc+40)))
	if ka == 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	m.T0[ka].(func(*base.Module, int64))(m, h)
	a = m.M
	b = m.StepsLeft
ab:
	*(*int64)(unsafe.Add(a, uint64(h+136))) = 0
h:
	if fg != j1 {
		h = j1
		goto hY
	}
	goto bu
hZ:
	m.StepsLeft = b - 1
	Fn227(m, a6)
	a = m.M
	b = m.StepsLeft
	goto h0
h1:
	if ao == 0 {
		goto h
	}
	ca = ao + 600
	if guarded && uint64(ca) >= m.MaxMem || !guarded && uint64(ca)|(m.MemSize.Load()-uint64(ca+8)) >= 1<<48 {
		panic(oob{})
	}
	qT = *(*int64)(unsafe.Add(a, uint64(ca)))
	if qT&1 == 0 {
		goto h
	}
	qU = 12079056
	j6 = 0
	qV = m.G1
	if !guarded && m.MemSize.Load() < uint64(_consts[70]) {
		panic(oob{})
	}
	qW = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[61])), base.Ui64(j6), base.Ui64(qV)))
	if qW != j6 {
		goto h2
	}
h3:
	qX = 0
	qY = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(ca))), base.Ui64(int64(-2))))
	qZ = 12079056
	j7 = m.G1
	q0 = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, _consts[61])), base.Ui64(j7), base.Ui64(qX)))
	if q0 != j7 {
		goto h4
	}
h5:
	if ao != 0 {
		goto h6
	}
h7:
	fi = ao + 16
	m.StepsLeft = b - 1
	Fn10035(m, fi)
	a = m.M
	b = m.StepsLeft
	if fi != 0 {
		goto h8
	}
h9:
	goto h
h2:
	m.StepsLeft = b - 1
	Fn1489(m, qU)
	a = m.M
	b = m.StepsLeft
	goto h3
h4:
	m.StepsLeft = b - 1
	Fn1492(m, qZ)
	a = m.M
	b = m.StepsLeft
	goto h5
h6:
	C = ao + 612
	f8 = 0
	f9 = m.G2
	m.G2 = f8
	lp = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if lp == f8 {
		goto ia
	}
	if !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+4)) >= 1<<48 {
		panic(oob{})
	}
	bd = *(*int32)(unsafe.Add(a, uint64(C)))
	if int32(uint32(bd)>>16) == bd&65535 {
		goto ib
	}
ic:
	m.StepsLeft = b - 1
	Fn228(m, C)
	a = m.M
	b = m.StepsLeft
ac:
	fh = base.I64_extend_i32_u(f9)
id:
	cb = ao + 616
	if !guarded && uint64(cb)|(m.MemSize.Load()-uint64(cb+8)) >= 1<<48 {
		panic(oob{})
	}
	j8 = *(*int64)(unsafe.Add(a, uint64(cb)))
	if j8 != cb {
		goto ie
	}
ig:
	q1 = 0
	ls = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(C)), 65535, base.Ui32(int32(1))))
	lt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[8]))))
	if lt != 0 {
		goto ih
	}
ii:
	if fh != 1 {
		goto ad
	}
	di = m.G3
	if guarded && uint64(di) >= m.MaxMem || !guarded && uint64(di)|(m.MemSize.Load()-uint64(di+4)) >= 1<<48 {
		panic(oob{})
	}
	lu = *(*int32)(unsafe.Add(a, uint64(di)))
	if lu == 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn166(m)
	a = m.M
	b = m.StepsLeft
ij:
	goto h7
ia:
	if !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+4)) >= 1<<48 {
		panic(oob{})
	}
	ga = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(C))), base.Ui32(int32(65536))))
	gb = int32(uint32(ga) >> 16)
	if gb == ga&65535 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn226(m, C, gb)
	a = m.M
	b = m.StepsLeft
	fh = base.I64_extend_i32_u(f9)
	goto id
ib:
	lq = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint64(C))), base.Ui32(bd), base.Ui32(bd+65536)))
	if lq == bd {
		goto ac
	}
	goto ic
ie:
	a7 = j8
ik:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	lr = Fn1394(m, a7+40, 3, 0, 0)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(a7) >= m.MaxMem || !guarded && uint64(a7)|(m.MemSize.Load()-uint64(a7+8)) >= 1<<48 {
		panic(oob{})
	}
	j9 = *(*int64)(unsafe.Add(a, uint64(a7)))
	if j9 != cb {
		a7 = j9
		goto ik
	}
	goto ig
ih:
	m.StepsLeft = b - 1
	Fn227(m, C)
	a = m.M
	b = m.StepsLeft
	goto ii
ad:
	m.G2 = base.I32_wrap_i64(fh)
	goto ij
h8:
	m.StepsLeft = b - 1
	Fn16290(m, fi)
	a = m.M
	b = m.StepsLeft
	goto h9
av:
	cd = y + 8
	if guarded && uint64(cd) >= m.MaxMem || !guarded && uint64(cd)|(m.MemSize.Load()-uint64(cd+4)) >= 1<<48 {
		panic(oob{})
	}
	lx = *(*int32)(unsafe.Add(a, uint64(cd)))
	m.StepsLeft = b - 1
	Fn16270(m, 2265736, lx)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint64(cd))) = -2
	goto aw
ax:
	kd = 0
	ke = kd
	fj = kd
	ge = gd
il:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(y+504)|(m.MemSize.Load()-uint64(y+504+8)) >= 1<<48 {
		panic(oob{})
	}
	q2 = *(*int64)(unsafe.Add(a, uint64(y+504)))
	ce = q2 + fj
	if guarded && uint64(ce+40) >= m.MaxMem || !guarded && uint64(ce+40)|(m.MemSize.Load()-uint64(ce+40+8)) >= 1<<48 {
		panic(oob{})
	}
	q3 = *(*int64)(unsafe.Add(a, uint64(ce+40)))
	if q3 != 0 {
		goto im
	}
	dN = ge
in:
	kf = ke + 1
	if uint64(kf) < uint64(base.I64_extend_i32_u(dN)) {
		ke = kf
		fj = fj - -64
		ge = dN
		goto il
	}
	goto ay
im:
	m.StepsLeft = b - 1
	Fn491(m, ce)
	a = m.M
	b = m.StepsLeft
	ly = *(*int32)(unsafe.Add(a, uint64(dj)))
	dN = ly
	goto in
}
func Fn17786(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ot, dA, co, dB, iB, cp, dC, ou, x, iC, iD, iE, ai, iF, dD, iG int64
	var bb, dE, ov, iH, iI, iJ, iK, iL, iM, bc, dF, iN, bd, iO, dG, iP int64
	var be, dH, iQ, bf, dI, ow, iR, ha, cq, aj, hb, dJ, ox, iS, hc, iT int64
	var ak, dK, oy, iU, iV, hd, iW, iX, cr, cs, al, he, dL, oz, iY, hf int64
	var iZ, am, dM, oA, i0, i1, dN, i2, hg, dO, i3, an, hh, dP, oB, i4 int64
	var hi, i5, ao, dQ, oC, i6, i7, hj, b, u, f, ap, hk, bg, d, g int64
	var q, bh, ct, s, cu, dR, aq, ar, y, dS, oD, i8, oE, as, oF, hl int64
	var oG, oH, hm, hn, bi, dT, i9, bj, dU, oI, ja, jb, P, dV, oJ, jc int64
	var l, dW, jd, bk, dX, je, bl, dY, jf, bm, dZ, oK, jg, d0, d1, jh int64
	var bn, d2, ji, bo, d3, oL, jj, ho, z, d4, jk, bp, d5, oM, jl, jm int64
	var Q, d6, oN, jn, at, d7, jo, bq, hp, d8, jp, br, bs, d9, jq, bt int64
	var ea, jr, bu, eb, js, bv, ec, oO, jt, cv, A, au, h, ed, oP, ju int64
	var oQ, av, ee, jv, cw, ef, jw, cx, eg, oR, cy, eh, jx, cz, ei, oS int64
	var jy, oT, aw, ej, oU, jz, oV, ax, ek, jA, cA, el, jB, cB, em, jC int64
	var cC, en, jD, cD, eo, jE, cE, ep, oW, jF, oX, bw, eq, oY, jG, oZ int64
	var bx, er, o0, jH, o1, ay, es, o2, jI, jJ, hq, B, cF, et, o3, jK int64
	var eu, by, ev, o4, jL, o5, az, ew, o6, jM, o7, aA, ex, jN, cG, ey int64
	var jO, cH, ez, o8, cI, eA, jP, cJ, eB, o9, jQ, pa, aB, eC, pb, jR int64
	var pc, aC, eD, jS, cK, eE, jT, cL, eF, jU, cM, eG, jV, cN, eH, jW int64
	var cO, eI, pd, jX, pe, bz, eJ, pf, jY, pg, bA, eK, ph, k, bB, eL int64
	var jZ, bC, j0, eM, j1, bD, j2, j3, eN, pi, j4, j5, j6, j7, j8, hr int64
	var C, eO, R, eP, pj, j9, eQ, hs, bE, eR, ka, cP, eS, kb, cQ, eT int64
	var kc, cR, eU, kd, cS, eV, pk, pl, bF, eW, pm, ke, cT, aD, ht, eX int64
	var pn, kf, hu, kg, aE, eY, kh, bG, eZ, po, ki, hv, aF, hw, e0, kj int64
	var bH, e1, kk, bI, e2, pp, kl, hx, hy, D, hz, cU, e3, pq, km, e4 int64
	var S, e5, kn, bJ, ko, e6, kp, bK, e7, kq, bL, e8, kr, bM, e9, pr int64
	var ks, fa, aG, fb, kt, bN, fc, ps, ku, kv, T, fd, pt, kw, aH, fe int64
	var kx, bO, ff, ky, hA, kz, aI, hB, fg, pu, kA, U, kB, cV, fh, kC int64
	var bP, kD, fi, kE, V, hC, fj, kF, cW, fk, kG, cX, fl, kH, cY, fm int64
	var kI, cZ, fn, pv, c0, aJ, pw, v, bQ, fo, px, kJ, aK, py, fp, kK int64
	var bR, fq, pz, kL, kM, W, fr, pA, kN, aL, fs, kO, bS, ft, kP, hD int64
	var kQ, aM, hE, fu, pB, kR, X, kS, fv, pC, kT, c1, aN, fw, kU, bT int64
	var fx, pD, kV, kW, aO, fy, kX, bU, fz, pE, kY, kZ, Y, k0, fA, pF int64
	var k1, aP, fB, k2, bV, fC, k3, hF, k4, aQ, hG, fD, pG, k5, Z, k6 int64
	var fE, k7, bW, fF, pH, k8, bX, aR, fG, k9, bY, fH, pI, la, lb, aS int64
	var fI, lc, bZ, fJ, pJ, ld, le, aT, fK, pK, lf, b0, fL, lg, c2, fM int64
	var lh, li, lj, hH, aU, fN, pL, lk, aV, ll, fO, lm, c3, fP, ln, c4 int64
	var fQ, lo, c5, fR, lp, c6, fS, lq, c7, fT, pM, pN, b1, fU, pO, lr int64
	var c8, aW, hI, fV, pP, ls, hJ, lt, aX, fW, lu, b2, fX, pQ, lv, hK int64
	var aY, fY, lw, b3, fZ, lx, b4, f0, pR, ly, hL, hM, E, hN, c9, f1 int64
	var pS, lz, f2, aa, f3, lA, b5, f4, pT, lB, lC, aZ, f5, lD, b6, f6 int64
	var lE, b7, f7, pU, lF, hO, a0, f8, lG, b8, lH, f9, lI, b9, lJ, ga int64
	var pV, lK, lL, lM, hP, lN, ab, gb, gc, pW, lO, gd, hQ, a1, ge, lP int64
	var ca, gf, pX, lQ, lR, cb, gg, lS, da, gh, lT, db, gi, pY, pZ, p0 int64
	var dc, w, hR, hS, p1, lU, n, hT, a2, dd, hU, cc, p2, lV, F, lW int64
	var p3, r, t, gj, p4, cd, gk, lX, ce, lY, p5, gl, lZ, cf, p6, l5 int64
	var gm, p7, l6, l7, l8, hV, l9, gn, ac, gp, p8, ma, G, hW, gq, mb int64
	var cg, gr, p9, mc, md, a3, gs, me, ch, gt, qa, mf, mg, de, ad, mh int64
	var mi, mj, mk, qb, H, gu, ml, df, gv, qc, mm, gw, hX, I, gx, qd int64
	var qe, qf, mn, hY, mo, mp, ae, mq, mr, gy, hZ, h0, ms, h1, mt, mu int64
	var mv, dg, dh, h2, gz, qg, mw, ci, gA, qh, mx, di, a4, h3, gB, qi int64
	var my, h4, mz, mA, qj, mB, gC, dj, h5, gD, qk, mC, gE, J, h6, mD int64
	var ql, af, gF, qm, K, h7, dk, gG, qn, gH, mE, mF, cj, mG, mH, qo int64
	var mI, dl, dm, h8, gI, qp, mJ, qq, dn, mK, a5, ck, qr, a6, mL, e int64
	var L, h9, do, gJ, qs, gK, mM, mN, cl, dp, mO, mP, o, N, dq, dr int64
	var qt, i, p, cm, gL, qu, mQ, ds, a7, ia, gM, qv, mR, ib, mS, a8 int64
	var gN, qw, mT, a9, gO, qx, mU, qy, ag, gP, qz, mV, dt, ah, mW, mX int64
	var mY, ic, id, ie, mZ, m0, m1, m2, m3, m4, m5, m6, m7, j, cn, m8 int64
	var gQ, qA int64
	var qB, qC, qD, qE, m9, qF, qG, qH, qI, qJ, qK, qL, qM, qN, qO, qP int32
	var qQ, qR, qS, na, nb, qT, qU, nc, nd, qV, ne, nf, qW, qX, ng, nh int32
	var qY, ni, nj, nk, qZ, q0, nl, nm, q1, q2, q3, du, q4, q5, q6, q7 int32
	var q8, q9, ra, rb, rc, rd, re, rf, rg, rh, ri, rj, rk, rl, rm, rn int32
	var ro, rp, rq, rr, rs, rt, ru, rv, rw, rx, ry, rz, rA, rB, rC, rD int32
	var rE, rF, rG, rH, rI, rJ, rK, rL, rM, rN, rO, rP, rQ, rR, rS, rT int32
	var rU, rV, rW, rX, rY, rZ, r0, r1, r2, r3, r4, gR, ig, nn, r5, r6 int32
	var gS, ih, no, r7, r8, r9, sa, sb, sc, sd, se, sf, sg, sh, si, sj int32
	var sk, sl, sm, sn, so, sp, sq, sr, ss, st, su, sv, sw, sx, sy, sz int32
	var sA, np, sB, ii, sC, nq, sD, dv, nr, ij, sE, sF, gT, ns, sG, sH int32
	var sI, sJ, sK, sL, sM, sN, sO, sP, sQ, gU, nt, sR, sS, nu, nv, sT int32
	var sU, sV, sW, sX, sY, sZ, s0, dw, ik, nw, il, gV, nx, s1, s2, gW int32
	var im, in, s3, s4, s5, s6, s7, s8, s9, ta, tb, tc, td, te, tf, tg int32
	var th, ti, ny, tj, tk, nz, tl, tm, tn, to, tp, tq, tr, ts, tt, tu int32
	var tv, dx, gX, tw, tx, ty, tz, tA, tB, tC, tD, tE, tF, tG, tH, tI int32
	var tJ, tK, nA, tL, tM, nB, tN, tO, tP, tQ, tR, tS, tT, tU, tV, tW int32
	var tX, tY, tZ, nC, t0, t1, nD, t2, t3, t4, t5, t6, t7, t8, t9, ua int32
	var ub, uc, ud, ue, uf, nE, ug, uh, nF, ui, uj, uk, ul, um, un, uo int32
	var up, uq, ur, us, ut, gY, nG, uu, uv, nH, nI, uw, ux, uy, uz, uA int32
	var uB, uC, uD, io, gZ, nJ, uE, uF, g0, ip, iq, uG, uH, uI, uJ, uK int32
	var uL, uM, uN, uO, uP, uQ, uR, nK, uS, ir, uT, nL, uU, dy, nM, is int32
	var uV, uW, g1, nN, uX, uY, uZ, u0, u1, u2, u3, u4, u5, nO, u6, O int32
	var nP, nQ, it, nR, u7, u8, u9, ba, iu, va, vb, vc, vd, ve, g2, vf int32
	var vg, vh, vi, vj, vk, vl, vm, iv, vn, vo, g3, vp, vq, vr, vs, vt int32
	var vu, g4, dz, vv, vw, vx, vy, nS, iw, vz, vA, vB, vC, g5, nT, vD int32
	var vE, nU, nV, ix, nW, iy, nX, nY, nZ, n0, iz, n1, vF, g6, vG, iA int32
	var vH, n2, n3, vI, n4, n5, n6, n7, n8, g7, n9, vJ, oa, vK, vL, vM int32
	var vN, vO, vP, ob, vQ, vR, oc, vS, vT, od, vU, oe, vV, vW, of, vX int32
	var vY, vZ, v0, v1, og, oh, oi, oj, g8, ok, v2, ol, v3, v4, v5, v6 int32
	var v7, v8, om, v9, wa, on, oo, wb, wc, wd, we, g9, op, wf, wg, oq int32
	var or, os, wh, wi, wj, wk, wl, wm int32
	_ = vz
	ot = m.G0
	dA = ot - 176
	m.G0 = dA
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l2)+24)) = l4
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	co = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if 32767 < uint64(co) {
		goto I
	}
	dB = *(*int64)(unsafe.Add(a, uint64(l0)))
	qB = 3
	if guarded && uint64(dB+co) >= m.MaxMem || !guarded && uint64(dB+co)|(m.MemSize.Load()-uint64(dB+co+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dB+co))) = uint8(qB)
	iB = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cp = iB + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cp
	if 32766 < uint64(iB) {
		goto I
	}
	dC = *(*int64)(unsafe.Add(a, uint64(l0)))
	qC = 64
	if guarded && uint64(dC+cp) >= m.MaxMem || !guarded && uint64(dC+cp)|(m.MemSize.Load()-uint64(dC+cp+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dC+cp))) = uint8(qC)
	ou = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ou + 1
aG:
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[71]))) >= 1<<48 {
		panic(oob{})
	}
	qE = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[72])))
	m9 = qE + 1
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[72]))) = m9
	if !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+228)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l2)+224)) = m9
	x = l4 << 1
	qF = base.B2i32(l4 == 0)
	if l4 == 0 {
		goto J
	}
	iC = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if uint64(iC) <= 32767 {
		goto aH
	}
	qK = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(qK)
	qL = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[72])))
	iL = 1
	if uint64(x) <= uint64(iL) {
		goto aI
	}
	iM = x
aJ:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[72]))) = qL + base.I32_wrap_i64(iM)
J:
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[75]))) >= 1<<48 {
		panic(oob{})
	}
	qM = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if uint32(qM) < 8 {
		goto aK
	}
aL:
	bc = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if uint64(bc) <= 32767 {
		goto aM
	}
	iO = bc
aN:
	qO = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(qO)
	ha = iO
K:
	qS = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(qS)
	cq = ha
aO:
	na = base.I32_wrap_i64(x)
	if 64 <= uint64(l4) {
		goto aP
	}
	ak = cq
	nd = na
aQ:
	if 32767 < uint64(ak) {
		iV = ak
		goto L
	}
	dK = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(dK+ak) >= m.MaxMem || !guarded && uint64(dK+ak)|(m.MemSize.Load()-uint64(dK+ak+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dK+ak))) = uint8(nd)
	oy = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	iU = oy + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = iU
	hd = iU
aR:
	if l4 == 0 {
		goto aS
	}
	iW = 1
	if uint64(x) <= uint64(iW) {
		goto aT
	}
	iX = x
aU:
	cr = hd
	cs = 0
aV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ne = base.I32_wrap_i64(cs)
	if 128 <= uint64(cs) {
		goto aW
	}
	am = cr
	nh = ne
aX:
	if 32767 < uint64(am) {
		i1 = am
		goto M
	}
	dM = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(dM+am) >= m.MaxMem || !guarded && uint64(dM+am)|(m.MemSize.Load()-uint64(dM+am+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dM+am))) = uint8(nh)
	oA = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	i0 = oA + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = i0
	dN = i0
aY:
	i2 = cs + 1
	if i2 != iX {
		cr = dN
		cs = i2
		goto aV
	}
	hg = x - 1
	ni = base.I32_wrap_i64(hg)
	if uint64(hg) < 128 {
		ao = dN
		nm = ni
		goto aZ
	}
	dO = dN
	i3 = hg
	nj = ni
a0:
	if 32767 < uint64(dO) {
		i7 = dO
		goto N
	}
	an = dO
	hh = i3
	nk = nj
a1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(an) <= 32767 {
		goto a2
	}
	q0 = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(q0)
	hi = an
a3:
	i5 = int64(uint64(hh) >> 7)
	nl = base.I32_wrap_i64(i5)
	if base.B2i32(uint64(hh) < 16384) == 0 {
		an = hi
		hh = i5
		nk = nl
		goto a1
	}
	ao = hi
	nm = nl
aZ:
	if 32767 < uint64(ao) {
		i7 = ao
		goto N
	}
	dQ = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(dQ+ao) >= m.MaxMem || !guarded && uint64(dQ+ao)|(m.MemSize.Load()-uint64(dQ+ao+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dQ+ao))) = uint8(nm)
	oC = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	i6 = oC + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = i6
	hj = i6
a4:
	if qF == 0 {
		goto a5
	}
	j = l0
	cn = hj
	m8 = dA
a6:
	if uint64(cn) <= 32767 {
		goto a7
	}
	wl = 0
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(j)+uint64(_consts[74]))) = uint8(wl)
a8:
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+int64(_consts[71]))) >= 1<<48 {
		panic(oob{})
	}
	wm = *(*int32)(unsafe.Add(a, uint64(j)+uint64(_consts[72])))
	*(*int32)(unsafe.Add(a, uint64(j)+uint64(_consts[72]))) = wm - 1
	m.G0 = m8 + 176
	m.StepsLeft = c
	return
I:
	qD = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(qD)
	goto aG
aH:
	iD = 1
	if uint64(x) <= uint64(iD) {
		goto a9
	}
	iE = x
ba:
	ai = iC
	iF = iE
bb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 32767 < uint64(ai) {
		iI = ai
		goto O
	}
	dD = *(*int64)(unsafe.Add(a, uint64(l0)))
	qG = 2
	if guarded && uint64(dD+ai) >= m.MaxMem || !guarded && uint64(dD+ai)|(m.MemSize.Load()-uint64(dD+ai+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dD+ai))) = uint8(qG)
	iG = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bb = iG + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bb
	if 32766 < uint64(iG) {
		iI = bb
		goto O
	}
	dE = *(*int64)(unsafe.Add(a, uint64(l0)))
	qH = 64
	if guarded && uint64(dE+bb) >= m.MaxMem || !guarded && uint64(dE+bb)|(m.MemSize.Load()-uint64(dE+bb+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dE+bb))) = uint8(qH)
	ov = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	iH = ov + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = iH
	iJ = iH
bc:
	qJ = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[72])))
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[72]))) = qJ + 1
	iK = iF - 1
	if iK != 0 {
		ai = iJ
		iF = iK
		goto bb
	}
	goto J
a9:
	iE = iD
	goto ba
O:
	qI = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(qI)
	iJ = iI
	goto bc
aI:
	iM = iL
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 8
	goto aL
bd:
	dG = *(*int64)(unsafe.Add(a, uint64(l0)))
	qP = 8
	if guarded && uint64(dG+bd) >= m.MaxMem || !guarded && uint64(dG+bd)|(m.MemSize.Load()-uint64(dG+bd+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dG+bd))) = uint8(qP)
	iP = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	be = iP + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = be
	if 32766 < uint64(iP) {
		ha = be
		goto K
	}
	dH = *(*int64)(unsafe.Add(a, uint64(l0)))
	qQ = 167
	if guarded && uint64(dH+be) >= m.MaxMem || !guarded && uint64(dH+be)|(m.MemSize.Load()-uint64(dH+be+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dH+be))) = uint8(qQ)
	iQ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bf = iQ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bf
	if 32766 < uint64(iQ) {
		ha = bf
		goto K
	}
	dI = *(*int64)(unsafe.Add(a, uint64(l0)))
	qR = 14
	if guarded && uint64(dI+bf) >= m.MaxMem || !guarded && uint64(dI+bf)|(m.MemSize.Load()-uint64(dI+bf+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dI+bf))) = uint8(qR)
	ow = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	iR = ow + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = iR
	cq = iR
	goto aO
aM:
	dF = *(*int64)(unsafe.Add(a, uint64(l0)))
	qN = 32
	if guarded && uint64(dF+bc) >= m.MaxMem || !guarded && uint64(dF+bc)|(m.MemSize.Load()-uint64(dF+bc+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dF+bc))) = uint8(qN)
	iN = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bd = iN + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bd
	if uint64(iN) < 32767 {
		goto bd
	}
	iO = bd
	goto aN
L:
	qV = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(qV)
	hd = iV
	goto aR
aP:
	if 32767 < uint64(cq) {
		iV = cq
		goto L
	}
	aj = cq
	hb = x
	nb = na
be:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(aj) <= 32767 {
		goto bf
	}
	qU = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(qU)
	hc = aj
bg:
	iT = int64(uint64(hb) >> 7)
	nc = base.I32_wrap_i64(iT)
	if base.B2i32(uint64(hb) < 16384) == 0 {
		aj = hc
		hb = iT
		nb = nc
		goto be
	}
	ak = hc
	nd = nc
	goto aQ
bf:
	dJ = *(*int64)(unsafe.Add(a, uint64(l0)))
	qT = nb | 128
	if guarded && uint64(dJ+aj) >= m.MaxMem || !guarded && uint64(dJ+aj)|(m.MemSize.Load()-uint64(dJ+aj+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dJ+aj))) = uint8(qT)
	ox = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	iS = ox + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = iS
	hc = iS
	goto bg
N:
	q1 = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(q1)
	hj = i7
	goto a4
aS:
	dO = hd
	i3 = -1
	nj = 255
	goto a0
aT:
	iX = iW
	goto aU
M:
	qY = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(qY)
	dN = i1
	goto aY
aW:
	if 32767 < uint64(cr) {
		i1 = cr
		goto M
	}
	al = cr
	he = cs
	nf = ne
bh:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(al) <= 32767 {
		goto bi
	}
	qX = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(qX)
	hf = al
bj:
	iZ = int64(uint64(he) >> 7)
	ng = base.I32_wrap_i64(iZ)
	if base.B2i32(uint64(he) < 16384) == 0 {
		al = hf
		he = iZ
		nf = ng
		goto bh
	}
	am = hf
	nh = ng
	goto aX
bi:
	dL = *(*int64)(unsafe.Add(a, uint64(l0)))
	qW = nf | 128
	if guarded && uint64(dL+al) >= m.MaxMem || !guarded && uint64(dL+al)|(m.MemSize.Load()-uint64(dL+al+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dL+al))) = uint8(qW)
	oz = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	iY = oz + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = iY
	hf = iY
	goto bj
a2:
	dP = *(*int64)(unsafe.Add(a, uint64(l0)))
	qZ = nk | 128
	if guarded && uint64(dP+an) >= m.MaxMem || !guarded && uint64(dP+an)|(m.MemSize.Load()-uint64(dP+an+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dP+an))) = uint8(qZ)
	oB = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	i4 = oB + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = i4
	hi = i4
	goto a3
a5:
	b = l0
	u = l1
	f = l2
	ap = l3
	hk = l4
	bg = hj
	d = dA
	g = l2 + 160
	q = l0 + 4643
	bh = 0
	ct = l2 + 32
	s = l0 + 4632
	cu = dA + 16
	dR = l1 + 2517264
	aq = l2 + 248
	ar = l0 + 4647
bk:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if guarded && uint64(ap+bh) >= m.MaxMem || !guarded && uint64(ap+bh)|(m.MemSize.Load()-uint64(ap+bh+1)) >= 1<<48 {
		panic(oob{})
	}
	y = int64(*(*uint8)(unsafe.Add(a, uint64(ap+bh))))
	if uint64(bg) <= 32767 {
		goto bl
	}
	q3 = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(q3)
bm:
	du = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[76]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(b)+uint64(_consts[77]))) = uint16(du)
	i8 = 0
	*(*int64)(unsafe.Add(a, uint64(b)+uint64(_consts[78]))) = i8
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[79]))) = uint8(du)
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[80]))) = uint8(du)
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(q))) = du
	if guarded && uint64(ar) >= m.MaxMem || !guarded && uint64(ar)|(m.MemSize.Load()-uint64(ar+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ar))) = uint8(du)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[71]))) >= 1<<48 {
		panic(oob{})
	}
	q4 = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[72])))
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[72]))) = q4 - 1
	oE = *(*int64)(unsafe.Add(a, uint64(b)+24))
	if oE == i8 {
		goto P
	}
	q5 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[81]))))
	if q5 == 0 {
		goto P
	}
	q6 = 15
	*(*uint8)(unsafe.Add(a, uint64(q))) = uint8(q6)
P:
	as = g + y<<2
	if guarded && uint64(as) >= m.MaxMem || !guarded && uint64(as)|(m.MemSize.Load()-uint64(as+4)) >= 1<<48 {
		panic(oob{})
	}
	oF = int64(*(*uint32)(unsafe.Add(a, uint64(as))))
	hl = oF * 56
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	oG = *(*int64)(unsafe.Add(a, uint64(f)))
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+int64(_consts[82]))) >= 1<<48 {
		panic(oob{})
	}
	q7 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[83]))))
	if q7 != 0 {
		goto bn
	}
	hm = y
bo:
	hn = oG + hl
	q8 = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[71])))
	if uint32(q8) < 2 {
		goto bp
	}
bq:
	bi = *(*int64)(unsafe.Add(a, uint64(b)+8))
	if 32767 < uint64(bi) {
		jb = bi
		goto Q
	}
	dT = *(*int64)(unsafe.Add(a, uint64(b)))
	q9 = 32
	if guarded && uint64(dT+bi) >= m.MaxMem || !guarded && uint64(dT+bi)|(m.MemSize.Load()-uint64(dT+bi+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dT+bi))) = uint8(q9)
	i9 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bj = i9 + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = bj
	if 32766 < uint64(i9) {
		jb = bj
		goto Q
	}
	dU = *(*int64)(unsafe.Add(a, uint64(b)))
	ra = 2
	if guarded && uint64(dU+bj) >= m.MaxMem || !guarded && uint64(dU+bj)|(m.MemSize.Load()-uint64(dU+bj+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dU+bj))) = uint8(ra)
	oI = *(*int64)(unsafe.Add(a, uint64(b)+8))
	ja = oI + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = ja
	P = ja
br:
	rc = int32(*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[73]))))
	if rc == 0 {
		l = P
		goto R
	}
	if uint64(P) <= 32767 {
		goto bs
	}
	re = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(re)
	l = P
R:
	rf = int32(*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[84]))))
	if rf != 0 {
		goto bt
	}
	if 32767 < uint64(l) {
		ho = l
		goto p
	}
	d1 = *(*int64)(unsafe.Add(a, uint64(b)))
	rl = 40
	if guarded && uint64(d1+l) >= m.MaxMem || !guarded && uint64(d1+l)|(m.MemSize.Load()-uint64(d1+l+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d1+l))) = uint8(rl)
	jh = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bn = jh + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = bn
	if 32766 < uint64(jh) {
		ho = bn
		goto p
	}
	d2 = *(*int64)(unsafe.Add(a, uint64(b)))
	rm = 2
	if guarded && uint64(d2+bn) >= m.MaxMem || !guarded && uint64(d2+bn)|(m.MemSize.Load()-uint64(d2+bn+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d2+bn))) = uint8(rm)
	ji = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bo = ji + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = bo
	if 32766 < uint64(ji) {
		ho = bo
		goto p
	}
	d3 = *(*int64)(unsafe.Add(a, uint64(b)))
	rn = 0
	if guarded && uint64(d3+bo) >= m.MaxMem || !guarded && uint64(d3+bo)|(m.MemSize.Load()-uint64(d3+bo+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d3+bo))) = uint8(rn)
	oL = *(*int64)(unsafe.Add(a, uint64(b)+8))
	jj = oL + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = jj
	z = jj
q:
	rp = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[71])))
	if rp == 0 {
		goto bu
	}
bv:
	if 32767 < uint64(z) {
		jm = z
		goto S
	}
	d4 = *(*int64)(unsafe.Add(a, uint64(b)))
	rq = 32
	if guarded && uint64(d4+z) >= m.MaxMem || !guarded && uint64(d4+z)|(m.MemSize.Load()-uint64(d4+z+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d4+z))) = uint8(rq)
	jk = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bp = jk + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = bp
	if 32766 < uint64(jk) {
		jm = bp
		goto S
	}
	d5 = *(*int64)(unsafe.Add(a, uint64(b)))
	rr = 1
	if guarded && uint64(d5+bp) >= m.MaxMem || !guarded && uint64(d5+bp)|(m.MemSize.Load()-uint64(d5+bp+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d5+bp))) = uint8(rr)
	oM = *(*int64)(unsafe.Add(a, uint64(b)+8))
	jl = oM + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = jl
	Q = jl
bw:
	rt = int32(*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[73]))))
	if rt != 0 {
		goto bx
	}
	at = Q
by:
	if 32767 < uint64(at) {
		hp = at
		goto T
	}
	d7 = *(*int64)(unsafe.Add(a, uint64(b)))
	rv = 41
	if guarded && uint64(d7+at) >= m.MaxMem || !guarded && uint64(d7+at)|(m.MemSize.Load()-uint64(d7+at+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d7+at))) = uint8(rv)
	jo = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bq = jo + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = bq
	if uint64(jo) < 32767 {
		goto bz
	}
	hp = bq
T:
	rw = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(rw)
	cv = hp
	A = b + 4660
l:
	rD = 0
	if guarded && uint64(A) >= m.MaxMem || !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(A))) = uint8(rD)
	au = cv
	h = A
bA:
	rE = int32(*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[73]))))
	if rE == 0 {
		av = au
		goto U
	}
	if uint64(au) <= 32767 {
		goto bB
	}
	rG = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(rG)
	oQ = *(*int64)(unsafe.Add(a, uint64(b)+8))
	av = oQ
U:
	if 32767 < uint64(av) {
		goto r
	}
	ee = *(*int64)(unsafe.Add(a, uint64(b)))
	rH = 41
	if guarded && uint64(ee+av) >= m.MaxMem || !guarded && uint64(ee+av)|(m.MemSize.Load()-uint64(ee+av+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ee+av))) = uint8(rH)
	jv = *(*int64)(unsafe.Add(a, uint64(b)+8))
	cw = jv + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = cw
	if 32766 < uint64(jv) {
		goto r
	}
	ef = *(*int64)(unsafe.Add(a, uint64(b)))
	rI = 3
	if guarded && uint64(ef+cw) >= m.MaxMem || !guarded && uint64(ef+cw)|(m.MemSize.Load()-uint64(ef+cw+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ef+cw))) = uint8(rI)
	jw = *(*int64)(unsafe.Add(a, uint64(b)+8))
	cx = jw + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = cx
	if 32766 < uint64(jw) {
		goto r
	}
	eg = *(*int64)(unsafe.Add(a, uint64(b)))
	rJ = 0
	if guarded && uint64(eg+cx) >= m.MaxMem || !guarded && uint64(eg+cx)|(m.MemSize.Load()-uint64(eg+cx+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eg+cx))) = uint8(rJ)
	oR = *(*int64)(unsafe.Add(a, uint64(b)+8))
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = oR + 1
bC:
	rL = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[71])))
	if rL == 0 {
		goto bD
	}
bE:
	cy = *(*int64)(unsafe.Add(a, uint64(b)+8))
	if 32767 < uint64(cy) {
		goto V
	}
	eh = *(*int64)(unsafe.Add(a, uint64(b)))
	rM = 32
	if guarded && uint64(eh+cy) >= m.MaxMem || !guarded && uint64(eh+cy)|(m.MemSize.Load()-uint64(eh+cy+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eh+cy))) = uint8(rM)
	jx = *(*int64)(unsafe.Add(a, uint64(b)+8))
	cz = jx + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = cz
	if 32766 < uint64(jx) {
		goto V
	}
	ei = *(*int64)(unsafe.Add(a, uint64(b)))
	rN = 1
	if guarded && uint64(ei+cz) >= m.MaxMem || !guarded && uint64(ei+cz)|(m.MemSize.Load()-uint64(ei+cz+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ei+cz))) = uint8(rN)
	oS = *(*int64)(unsafe.Add(a, uint64(b)+8))
	jy = oS + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = jy
	aw = jy
bF:
	rP = int32(*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[73]))))
	if rP == 0 {
		ax = aw
		goto W
	}
	if uint64(aw) <= 32767 {
		goto bG
	}
	rR = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(rR)
	oV = *(*int64)(unsafe.Add(a, uint64(b)+8))
	ax = oV
W:
	if 32767 < uint64(ax) {
		goto f
	}
	ek = *(*int64)(unsafe.Add(a, uint64(b)))
	rS = 41
	if guarded && uint64(ek+ax) >= m.MaxMem || !guarded && uint64(ek+ax)|(m.MemSize.Load()-uint64(ek+ax+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ek+ax))) = uint8(rS)
	jA = *(*int64)(unsafe.Add(a, uint64(b)+8))
	cA = jA + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = cA
	if 32766 < uint64(jA) {
		goto f
	}
	el = *(*int64)(unsafe.Add(a, uint64(b)))
	rT = 3
	if guarded && uint64(el+cA) >= m.MaxMem || !guarded && uint64(el+cA)|(m.MemSize.Load()-uint64(el+cA+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(el+cA))) = uint8(rT)
	jB = *(*int64)(unsafe.Add(a, uint64(b)+8))
	cB = jB + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = cB
	if 32767 <= uint64(jB) {
		goto f
	}
	em = *(*int64)(unsafe.Add(a, uint64(b)))
	rU = 160
	if guarded && uint64(em+cB) >= m.MaxMem || !guarded && uint64(em+cB)|(m.MemSize.Load()-uint64(em+cB+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(em+cB))) = uint8(rU)
	jC = *(*int64)(unsafe.Add(a, uint64(b)+8))
	cC = jC + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = cC
	if 32766 < uint64(jC) {
		goto f
	}
	en = *(*int64)(unsafe.Add(a, uint64(b)))
	rV = 245
	if guarded && uint64(en+cC) >= m.MaxMem || !guarded && uint64(en+cC)|(m.MemSize.Load()-uint64(en+cC+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(en+cC))) = uint8(rV)
	jD = *(*int64)(unsafe.Add(a, uint64(b)+8))
	cD = jD + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = cD
	if 32766 < uint64(jD) {
		goto f
	}
	eo = *(*int64)(unsafe.Add(a, uint64(b)))
	rW = 190
	if guarded && uint64(eo+cD) >= m.MaxMem || !guarded && uint64(eo+cD)|(m.MemSize.Load()-uint64(eo+cD+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eo+cD))) = uint8(rW)
	jE = *(*int64)(unsafe.Add(a, uint64(b)+8))
	cE = jE + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = cE
	if 32767 <= uint64(jE) {
		goto f
	}
	ep = *(*int64)(unsafe.Add(a, uint64(b)))
	rX = 4
	if guarded && uint64(ep+cE) >= m.MaxMem || !guarded && uint64(ep+cE)|(m.MemSize.Load()-uint64(ep+cE+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ep+cE))) = uint8(rX)
	oW = *(*int64)(unsafe.Add(a, uint64(b)+8))
	jF = oW + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = jF
	bw = jF
bH:
	if uint64(bw) <= 32767 {
		goto bI
	}
	r0 = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(r0)
	oZ = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bx = oZ
bJ:
	if uint64(bx) <= 32767 {
		goto bK
	}
	r2 = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(r2)
	o1 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	ay = o1
bL:
	if uint64(ay) <= 32767 {
		goto bM
	}
	r4 = 0
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(r4)
	jJ = ay
bN:
	hq = 12124928
	B = jJ
	gR = 12124928
	ig = 0
X:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cF = hq >> 7
	if cF == -1 {
		goto bO
	}
	nn = 0
bP:
	if nn == 0 {
		goto bQ
	}
	by = B
	no = gR
bR:
	if uint64(by) <= 32767 {
		goto bS
	}
	r8 = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(r8)
	o5 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	az = o5
bT:
	r9 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[73]))))
	if r9 == 0 {
		aA = az
		goto Y
	}
	if uint64(az) <= 32767 {
		goto bU
	}
	sb = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(sb)
	o7 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	aA = o7
Y:
	if 32767 < uint64(aA) {
		goto s
	}
	ex = *(*int64)(unsafe.Add(a, uint64(b)))
	sc = 41
	if guarded && uint64(ex+aA) >= m.MaxMem || !guarded && uint64(ex+aA)|(m.MemSize.Load()-uint64(ex+aA+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ex+aA))) = uint8(sc)
	jN = *(*int64)(unsafe.Add(a, uint64(b)+8))
	cG = jN + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = cG
	if 32766 < uint64(jN) {
		goto s
	}
	ey = *(*int64)(unsafe.Add(a, uint64(b)))
	sd = 3
	if guarded && uint64(ey+cG) >= m.MaxMem || !guarded && uint64(ey+cG)|(m.MemSize.Load()-uint64(ey+cG+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ey+cG))) = uint8(sd)
	jO = *(*int64)(unsafe.Add(a, uint64(b)+8))
	cH = jO + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = cH
	if 32766 < uint64(jO) {
		goto s
	}
	ez = *(*int64)(unsafe.Add(a, uint64(b)))
	se = 0
	if guarded && uint64(ez+cH) >= m.MaxMem || !guarded && uint64(ez+cH)|(m.MemSize.Load()-uint64(ez+cH+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ez+cH))) = uint8(se)
	o8 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = o8 + 1
bV:
	sg = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[71])))
	if sg == 0 {
		goto bW
	}
bX:
	cI = *(*int64)(unsafe.Add(a, uint64(b)+8))
	if 32767 < uint64(cI) {
		goto Z
	}
	eA = *(*int64)(unsafe.Add(a, uint64(b)))
	sh = 32
	if guarded && uint64(eA+cI) >= m.MaxMem || !guarded && uint64(eA+cI)|(m.MemSize.Load()-uint64(eA+cI+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eA+cI))) = uint8(sh)
	jP = *(*int64)(unsafe.Add(a, uint64(b)+8))
	cJ = jP + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = cJ
	if 32766 < uint64(jP) {
		goto Z
	}
	eB = *(*int64)(unsafe.Add(a, uint64(b)))
	si = 1
	if guarded && uint64(eB+cJ) >= m.MaxMem || !guarded && uint64(eB+cJ)|(m.MemSize.Load()-uint64(eB+cJ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eB+cJ))) = uint8(si)
	o9 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	jQ = o9 + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = jQ
	aB = jQ
bY:
	sk = int32(*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[73]))))
	if sk == 0 {
		aC = aB
		goto aa
	}
	if uint64(aB) <= 32767 {
		goto bZ
	}
	sm = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(sm)
	pc = *(*int64)(unsafe.Add(a, uint64(b)+8))
	aC = pc
aa:
	if 32767 < uint64(aC) {
		goto g
	}
	eD = *(*int64)(unsafe.Add(a, uint64(b)))
	sn = 41
	if guarded && uint64(eD+aC) >= m.MaxMem || !guarded && uint64(eD+aC)|(m.MemSize.Load()-uint64(eD+aC+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eD+aC))) = uint8(sn)
	jS = *(*int64)(unsafe.Add(a, uint64(b)+8))
	cK = jS + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = cK
	if 32766 < uint64(jS) {
		goto g
	}
	eE = *(*int64)(unsafe.Add(a, uint64(b)))
	so = 3
	if guarded && uint64(eE+cK) >= m.MaxMem || !guarded && uint64(eE+cK)|(m.MemSize.Load()-uint64(eE+cK+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eE+cK))) = uint8(so)
	jT = *(*int64)(unsafe.Add(a, uint64(b)+8))
	cL = jT + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = cL
	if 32767 <= uint64(jT) {
		goto g
	}
	eF = *(*int64)(unsafe.Add(a, uint64(b)))
	sp = 176
	if guarded && uint64(eF+cL) >= m.MaxMem || !guarded && uint64(eF+cL)|(m.MemSize.Load()-uint64(eF+cL+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eF+cL))) = uint8(sp)
	jU = *(*int64)(unsafe.Add(a, uint64(b)+8))
	cM = jU + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = cM
	if 32766 < uint64(jU) {
		goto g
	}
	eG = *(*int64)(unsafe.Add(a, uint64(b)))
	sq = 245
	if guarded && uint64(eG+cM) >= m.MaxMem || !guarded && uint64(eG+cM)|(m.MemSize.Load()-uint64(eG+cM+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eG+cM))) = uint8(sq)
	jV = *(*int64)(unsafe.Add(a, uint64(b)+8))
	cN = jV + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = cN
	if 32766 < uint64(jV) {
		goto g
	}
	eH = *(*int64)(unsafe.Add(a, uint64(b)))
	sr = 190
	if guarded && uint64(eH+cN) >= m.MaxMem || !guarded && uint64(eH+cN)|(m.MemSize.Load()-uint64(eH+cN+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eH+cN))) = uint8(sr)
	jW = *(*int64)(unsafe.Add(a, uint64(b)+8))
	cO = jW + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = cO
	if 32767 <= uint64(jW) {
		goto g
	}
	eI = *(*int64)(unsafe.Add(a, uint64(b)))
	ss = 4
	if guarded && uint64(eI+cO) >= m.MaxMem || !guarded && uint64(eI+cO)|(m.MemSize.Load()-uint64(eI+cO+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eI+cO))) = uint8(ss)
	pd = *(*int64)(unsafe.Add(a, uint64(b)+8))
	jX = pd + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = jX
	bz = jX
b0:
	if uint64(bz) <= 32767 {
		goto b1
	}
	sv = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(sv)
	pg = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bA = pg
b2:
	if uint64(bA) <= 32767 {
		goto b3
	}
	sx = 0
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(sx)
b4:
	sy = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[71])))
	if uint32(sy) < 3 {
		goto b5
	}
b6:
	k = hn + 674064
	bB = *(*int64)(unsafe.Add(a, uint64(b)+8))
	if uint64(bB) <= 32767 {
		goto b7
	}
	j0 = bB
b8:
	sA = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(sA)
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+40)) >= 1<<48 {
		panic(oob{})
	}
	np = int32(*(*uint16)(unsafe.Add(a, uint64(k)+38)))
	j5 = base.I64_extend_i32_u(np) & 65535
	j6 = j0
	j7 = hn + 674102
	nq = np
b9:
	sD = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(sD)
	j8 = j5
	hr = j6
	C = j7
	dv = nq
ca:
	nr = 0
	if base.B2i32(dv&64 == nr)&base.B2i32(uint32(dv&65535) <= 127) == nr {
		goto cb
	}
	bE = hr
	ns = dv
cc:
	if uint64(bE) < 32768 {
		goto cd
	}
ce:
	sH = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(sH)
t:
	sM = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(sM)
cf:
	sN = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[72])))
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[72]))) = sN + 1
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+8)) >= 1<<48 {
		panic(oob{})
	}
	pl = *(*int64)(unsafe.Add(a, uint64(k)))
	m.StepsLeft = c - 1
	Fn17782(m, b, pl, 66)
	a = m.M
	c = m.StepsLeft
	bF = *(*int64)(unsafe.Add(a, uint64(b)+8))
	if uint64(bF) <= 32767 {
		goto cg
	}
	sP = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(sP)
	cT = bF
ch:
	sQ = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[72])))
	gU = sQ - 1
	if 128 <= uint32(gU) {
		goto ci
	}
	aE = cT
	nv = gU
cj:
	if 32768 <= uint64(aE) {
		hv = aE
		goto u
	}
	eY = *(*int64)(unsafe.Add(a, uint64(b)))
	if guarded && uint64(eY+aE) >= m.MaxMem || !guarded && uint64(eY+aE)|(m.MemSize.Load()-uint64(eY+aE+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eY+aE))) = uint8(nv)
	kh = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bG = kh + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = bG
	if 32766 < uint64(kh) {
		hv = bG
		goto u
	}
	eZ = *(*int64)(unsafe.Add(a, uint64(b)))
	sT = 11
	if guarded && uint64(eZ+bG) >= m.MaxMem || !guarded && uint64(eZ+bG)|(m.MemSize.Load()-uint64(eZ+bG+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eZ+bG))) = uint8(sT)
	po = *(*int64)(unsafe.Add(a, uint64(b)+8))
	ki = po + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = ki
	aF = ki
ck:
	sV = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[72])))
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[72]))) = sV - 1
	sW = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[71])))
	if uint32(sW) < 11 {
		goto cl
	}
cm:
	hw = int64(1) << (uint(hm) % 64)
	if 32767 < uint64(aF) {
		hx = aF
		goto v
	}
	e0 = *(*int64)(unsafe.Add(a, uint64(b)))
	sX = 32
	if guarded && uint64(e0+aF) >= m.MaxMem || !guarded && uint64(e0+aF)|(m.MemSize.Load()-uint64(e0+aF+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e0+aF))) = uint8(sX)
	kj = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bH = kj + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = bH
	if 32767 <= uint64(kj) {
		hx = bH
		goto v
	}
	e1 = *(*int64)(unsafe.Add(a, uint64(b)))
	sY = 11
	if guarded && uint64(e1+bH) >= m.MaxMem || !guarded && uint64(e1+bH)|(m.MemSize.Load()-uint64(e1+bH+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e1+bH))) = uint8(sY)
	kk = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bI = kk + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = bI
	if 32766 < uint64(kk) {
		hx = bI
		goto v
	}
	e2 = *(*int64)(unsafe.Add(a, uint64(b)))
	sZ = 66
	if guarded && uint64(e2+bI) >= m.MaxMem || !guarded && uint64(e2+bI)|(m.MemSize.Load()-uint64(e2+bI+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e2+bI))) = uint8(sZ)
	pp = *(*int64)(unsafe.Add(a, uint64(b)+8))
	kl = pp + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = kl
	hy = kl
cn:
	dw = base.I32_wrap_i64(hw)
	ik = dw & 64
	nw = base.B2i32(ik == 0) & base.B2i32(uint64(hm) < 7)
	if nw != 0 {
		goto co
	}
	D = hy
	hz = hw
	il = ik
	gV = dw
ab:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cU = hz >> 7
	if cU == -1 {
		goto cp
	}
	nx = 0
cq:
	if nx != 0 {
		S = D
		in = gV
		goto ac
	}
	if uint64(D) <= 32767 {
		goto cr
	}
	s2 = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(s2)
	e4 = D
cs:
	gW = base.I32_wrap_i64(cU)
	im = gW & 64
	if 127 < uint64(cU) {
		D = e4
		hz = cU
		il = im
		gV = gW
		goto ab
	}
	if im != 0 {
		D = e4
		hz = cU
		il = im
		gV = gW
		goto ab
	}
	S = e4
	in = gW
ac:
	if uint64(S) < 32768 {
		goto ct
	}
	ko = S
cu:
	s4 = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(s4)
	fa = ko
w:
	s9 = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(s9)
	aG = fa
cv:
	ta = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[72])))
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[72]))) = ta + 1
	tb = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[71])))
	if tb == 0 {
		goto cw
	}
cx:
	if 32767 < uint64(aG) {
		kv = aG
		goto ad
	}
	fb = *(*int64)(unsafe.Add(a, uint64(b)))
	tc = 32
	if guarded && uint64(fb+aG) >= m.MaxMem || !guarded && uint64(fb+aG)|(m.MemSize.Load()-uint64(fb+aG+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fb+aG))) = uint8(tc)
	kt = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bN = kt + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = bN
	if 32766 < uint64(kt) {
		kv = bN
		goto ad
	}
	fc = *(*int64)(unsafe.Add(a, uint64(b)))
	td = 1
	if guarded && uint64(fc+bN) >= m.MaxMem || !guarded && uint64(fc+bN)|(m.MemSize.Load()-uint64(fc+bN+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fc+bN))) = uint8(td)
	ps = *(*int64)(unsafe.Add(a, uint64(b)+8))
	ku = ps + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = ku
	T = ku
cy:
	tf = int32(*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[73]))))
	if tf != 0 {
		goto cz
	}
	aH = T
cA:
	if 32767 < uint64(aH) {
		cV = aH
		goto m
	}
	fe = *(*int64)(unsafe.Add(a, uint64(b)))
	th = 40
	if guarded && uint64(fe+aH) >= m.MaxMem || !guarded && uint64(fe+aH)|(m.MemSize.Load()-uint64(fe+aH+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fe+aH))) = uint8(th)
	kx = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bO = kx + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = bO
	if 32766 < uint64(kx) {
		cV = bO
		goto m
	}
	ff = *(*int64)(unsafe.Add(a, uint64(b)))
	ti = 2
	if guarded && uint64(ff+bO) >= m.MaxMem || !guarded && uint64(ff+bO)|(m.MemSize.Load()-uint64(ff+bO+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ff+bO))) = uint8(ti)
	ky = *(*int64)(unsafe.Add(a, uint64(b)+8))
	hA = ky + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = hA
	if 32766 < uint64(ky) {
		cV = hA
		goto m
	}
	kz = hl + 674096
	aI = hA
	hB = kz
	ny = base.I32_wrap_i64(kz)
cB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(aI) <= 32767 {
		goto cC
	}
	tk = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(tk)
	U = aI
cD:
	kB = int64(uint64(hB) >> 7)
	nz = base.I32_wrap_i64(kB)
	if base.B2i32(uint64(hB) < 16384) == 0 {
		aI = U
		hB = kB
		ny = nz
		goto cB
	}
	if uint64(U) < 32768 {
		goto cE
	}
	cV = U
m:
	tl = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(tl)
	kD = cV
cF:
	tm = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(tm)
	c0 = kD
	aJ = ct + y<<3
x:
	if guarded && uint64(aJ) >= m.MaxMem || !guarded && uint64(aJ)|(m.MemSize.Load()-uint64(aJ+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aJ))) = c0
	tv = int32(*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))))
	if tv != 0 {
		goto cG
	}
cH:
	bQ = *(*int64)(unsafe.Add(a, uint64(b)+8))
	if uint64(bQ) <= 32767 {
		goto cI
	}
	tC = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(tC)
	aK = bQ
cJ:
	py = *(*int64)(unsafe.Add(a, uint64(k)))
	tD = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[71])))
	if tD == 0 {
		goto cK
	}
cL:
	if 32767 < uint64(aK) {
		kM = aK
		goto ae
	}
	fp = *(*int64)(unsafe.Add(a, uint64(b)))
	tE = 32
	if guarded && uint64(fp+aK) >= m.MaxMem || !guarded && uint64(fp+aK)|(m.MemSize.Load()-uint64(fp+aK+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fp+aK))) = uint8(tE)
	kK = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bR = kK + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = bR
	if 32766 < uint64(kK) {
		kM = bR
		goto ae
	}
	fq = *(*int64)(unsafe.Add(a, uint64(b)))
	tF = 1
	if guarded && uint64(fq+bR) >= m.MaxMem || !guarded && uint64(fq+bR)|(m.MemSize.Load()-uint64(fq+bR+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fq+bR))) = uint8(tF)
	pz = *(*int64)(unsafe.Add(a, uint64(b)+8))
	kL = pz + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = kL
	W = kL
cM:
	tH = int32(*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[73]))))
	if tH != 0 {
		goto cN
	}
	aL = W
cO:
	if 32767 < uint64(aL) {
		c1 = aL
		goto i
	}
	fs = *(*int64)(unsafe.Add(a, uint64(b)))
	tJ = 41
	if guarded && uint64(fs+aL) >= m.MaxMem || !guarded && uint64(fs+aL)|(m.MemSize.Load()-uint64(fs+aL+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fs+aL))) = uint8(tJ)
	kO = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bS = kO + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = bS
	if 32766 < uint64(kO) {
		c1 = bS
		goto i
	}
	ft = *(*int64)(unsafe.Add(a, uint64(b)))
	tK = 3
	if guarded && uint64(ft+bS) >= m.MaxMem || !guarded && uint64(ft+bS)|(m.MemSize.Load()-uint64(ft+bS+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ft+bS))) = uint8(tK)
	kP = *(*int64)(unsafe.Add(a, uint64(b)+8))
	hD = kP + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = hD
	if 32766 < uint64(kP) {
		c1 = hD
		goto i
	}
	kQ = hl + 674072
	aM = hD
	hE = kQ
	nA = base.I32_wrap_i64(kQ)
cP:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(aM) <= 32767 {
		goto cQ
	}
	tM = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(tM)
	X = aM
cR:
	kS = int64(uint64(hE) >> 7)
	nB = base.I32_wrap_i64(kS)
	if base.B2i32(uint64(hE) < 16384) == 0 {
		aM = X
		hE = kS
		nA = nB
		goto cP
	}
	if 32767 < uint64(X) {
		c1 = X
		goto i
	}
	fv = *(*int64)(unsafe.Add(a, uint64(b)))
	if guarded && uint64(fv+X) >= m.MaxMem || !guarded && uint64(fv+X)|(m.MemSize.Load()-uint64(fv+X+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fv+X))) = uint8(nB)
	pC = *(*int64)(unsafe.Add(a, uint64(b)+8))
	kT = pC + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = kT
	aN = kT
cS:
	tO = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[71])))
	if uint32(tO) < 10 {
		goto cT
	}
cU:
	if 32767 < uint64(aN) {
		kW = aN
		goto af
	}
	fw = *(*int64)(unsafe.Add(a, uint64(b)))
	tP = 34
	if guarded && uint64(fw+aN) >= m.MaxMem || !guarded && uint64(fw+aN)|(m.MemSize.Load()-uint64(fw+aN+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fw+aN))) = uint8(tP)
	kU = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bT = kU + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = bT
	if 32766 < uint64(kU) {
		kW = bT
		goto af
	}
	fx = *(*int64)(unsafe.Add(a, uint64(b)))
	tQ = 10
	if guarded && uint64(fx+bT) >= m.MaxMem || !guarded && uint64(fx+bT)|(m.MemSize.Load()-uint64(fx+bT+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fx+bT))) = uint8(tQ)
	pD = *(*int64)(unsafe.Add(a, uint64(b)+8))
	kV = pD + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = kV
	aO = kV
cV:
	tS = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[71])))
	if tS == 0 {
		goto cW
	}
cX:
	if 32767 < uint64(aO) {
		kZ = aO
		goto ag
	}
	fy = *(*int64)(unsafe.Add(a, uint64(b)))
	tT = 32
	if guarded && uint64(fy+aO) >= m.MaxMem || !guarded && uint64(fy+aO)|(m.MemSize.Load()-uint64(fy+aO+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fy+aO))) = uint8(tT)
	kX = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bU = kX + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = bU
	if 32766 < uint64(kX) {
		kZ = bU
		goto ag
	}
	fz = *(*int64)(unsafe.Add(a, uint64(b)))
	tU = 1
	if guarded && uint64(fz+bU) >= m.MaxMem || !guarded && uint64(fz+bU)|(m.MemSize.Load()-uint64(fz+bU+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fz+bU))) = uint8(tU)
	pE = *(*int64)(unsafe.Add(a, uint64(b)+8))
	kY = pE + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = kY
	Y = kY
cY:
	k0 = int64(uint64(py)>>6) & 16320
	tW = int32(*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[73]))))
	if tW != 0 {
		goto cZ
	}
	aP = Y
c0:
	if 32767 < uint64(aP) {
		bX = aP
		goto h
	}
	fB = *(*int64)(unsafe.Add(a, uint64(b)))
	tY = 41
	if guarded && uint64(fB+aP) >= m.MaxMem || !guarded && uint64(fB+aP)|(m.MemSize.Load()-uint64(fB+aP+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fB+aP))) = uint8(tY)
	k2 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bV = k2 + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = bV
	if 32766 < uint64(k2) {
		bX = bV
		goto h
	}
	fC = *(*int64)(unsafe.Add(a, uint64(b)))
	tZ = 3
	if guarded && uint64(fC+bV) >= m.MaxMem || !guarded && uint64(fC+bV)|(m.MemSize.Load()-uint64(fC+bV+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fC+bV))) = uint8(tZ)
	k3 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	hF = k3 + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = hF
	if 32766 < uint64(k3) {
		bX = hF
		goto h
	}
	k4 = k0 + 592160
	aQ = hF
	hG = k4
	nC = base.I32_wrap_i64(k4)
c1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(aQ) <= 32767 {
		goto c2
	}
	t1 = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(t1)
	Z = aQ
c3:
	k6 = int64(uint64(hG) >> 7)
	nD = base.I32_wrap_i64(k6)
	if base.B2i32(uint64(hG) < 16384) == 0 {
		aQ = Z
		hG = k6
		nC = nD
		goto c1
	}
	if 32768 <= uint64(Z) {
		bX = Z
		goto h
	}
	fE = *(*int64)(unsafe.Add(a, uint64(b)))
	if guarded && uint64(fE+Z) >= m.MaxMem || !guarded && uint64(fE+Z)|(m.MemSize.Load()-uint64(fE+Z+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fE+Z))) = uint8(nD)
	k7 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bW = k7 + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = bW
	if 32766 < uint64(k7) {
		bX = bW
		goto h
	}
	fF = *(*int64)(unsafe.Add(a, uint64(b)))
	t2 = 82
	if guarded && uint64(fF+bW) >= m.MaxMem || !guarded && uint64(fF+bW)|(m.MemSize.Load()-uint64(fF+bW+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fF+bW))) = uint8(t2)
	pH = *(*int64)(unsafe.Add(a, uint64(b)+8))
	k8 = pH + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = k8
	aR = k8
c4:
	t4 = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[71])))
	if uint32(t4) < 10 {
		goto c5
	}
c6:
	if 32767 < uint64(aR) {
		lb = aR
		goto ah
	}
	fG = *(*int64)(unsafe.Add(a, uint64(b)))
	t5 = 32
	if guarded && uint64(fG+aR) >= m.MaxMem || !guarded && uint64(fG+aR)|(m.MemSize.Load()-uint64(fG+aR+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fG+aR))) = uint8(t5)
	k9 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bY = k9 + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = bY
	if 32766 < uint64(k9) {
		lb = bY
		goto ah
	}
	fH = *(*int64)(unsafe.Add(a, uint64(b)))
	t6 = 10
	if guarded && uint64(fH+bY) >= m.MaxMem || !guarded && uint64(fH+bY)|(m.MemSize.Load()-uint64(fH+bY+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fH+bY))) = uint8(t6)
	pI = *(*int64)(unsafe.Add(a, uint64(b)+8))
	la = pI + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = la
	aS = la
c7:
	t8 = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[71])))
	if t8 == 0 {
		goto c8
	}
c9:
	if 32767 < uint64(aS) {
		le = aS
		goto ai
	}
	fI = *(*int64)(unsafe.Add(a, uint64(b)))
	t9 = 32
	if guarded && uint64(fI+aS) >= m.MaxMem || !guarded && uint64(fI+aS)|(m.MemSize.Load()-uint64(fI+aS+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fI+aS))) = uint8(t9)
	lc = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bZ = lc + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = bZ
	if 32766 < uint64(lc) {
		le = bZ
		goto ai
	}
	fJ = *(*int64)(unsafe.Add(a, uint64(b)))
	ua = 1
	if guarded && uint64(fJ+bZ) >= m.MaxMem || !guarded && uint64(fJ+bZ)|(m.MemSize.Load()-uint64(fJ+bZ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fJ+bZ))) = uint8(ua)
	pJ = *(*int64)(unsafe.Add(a, uint64(b)+8))
	ld = pJ + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = ld
	aT = ld
da:
	uc = int32(*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[73]))))
	if uc != 0 {
		goto db
	}
	b0 = aT
dc:
	if 32767 < uint64(b0) {
		goto j
	}
	fL = *(*int64)(unsafe.Add(a, uint64(b)))
	ue = 41
	if guarded && uint64(fL+b0) >= m.MaxMem || !guarded && uint64(fL+b0)|(m.MemSize.Load()-uint64(fL+b0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fL+b0))) = uint8(ue)
	lg = *(*int64)(unsafe.Add(a, uint64(b)+8))
	c2 = lg + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = c2
	if 32766 < uint64(lg) {
		goto j
	}
	fM = *(*int64)(unsafe.Add(a, uint64(b)))
	uf = 3
	if guarded && uint64(fM+c2) >= m.MaxMem || !guarded && uint64(fM+c2)|(m.MemSize.Load()-uint64(fM+c2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fM+c2))) = uint8(uf)
	lh = *(*int64)(unsafe.Add(a, uint64(b)+8))
	li = lh + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = li
	if 32766 < uint64(lh) {
		goto j
	}
	lj = k0 + 592192
	hH = lj
	aU = li
	nE = base.I32_wrap_i64(lj)
dd:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(aU) <= 32767 {
		goto de
	}
	uh = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(uh)
	aV = aU
df:
	ll = int64(uint64(hH) >> 7)
	nF = base.I32_wrap_i64(ll)
	if base.B2i32(uint64(hH) < 16384) == 0 {
		hH = ll
		aU = aV
		nE = nF
		goto dd
	}
	if 32768 <= uint64(aV) {
		goto j
	}
	fO = *(*int64)(unsafe.Add(a, uint64(b)))
	if guarded && uint64(fO+aV) >= m.MaxMem || !guarded && uint64(fO+aV)|(m.MemSize.Load()-uint64(fO+aV+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fO+aV))) = uint8(nF)
	lm = *(*int64)(unsafe.Add(a, uint64(b)+8))
	c3 = lm + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = c3
	if uint64(lm) < 32767 {
		goto dg
	}
j:
	ui = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(ui)
aj:
	ul = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(ul)
ak:
	up = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(up)
dh:
	uq = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[72])))
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[72]))) = uq + 1
	pN = *(*int64)(unsafe.Add(a, uint64(k)))
	m.StepsLeft = c - 1
	Fn17782(m, b, pN, 66)
	a = m.M
	c = m.StepsLeft
	b1 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	if uint64(b1) <= 32767 {
		goto di
	}
	us = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(us)
	c8 = b1
dj:
	ut = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[72])))
	gY = ut - 1
	if 128 <= uint32(gY) {
		goto dk
	}
	aX = c8
	nI = gY
dl:
	if 32768 <= uint64(aX) {
		hK = aX
		goto y
	}
	fW = *(*int64)(unsafe.Add(a, uint64(b)))
	if guarded && uint64(fW+aX) >= m.MaxMem || !guarded && uint64(fW+aX)|(m.MemSize.Load()-uint64(fW+aX+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fW+aX))) = uint8(nI)
	lu = *(*int64)(unsafe.Add(a, uint64(b)+8))
	b2 = lu + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = b2
	if 32766 < uint64(lu) {
		hK = b2
		goto y
	}
	fX = *(*int64)(unsafe.Add(a, uint64(b)))
	uw = 11
	if guarded && uint64(fX+b2) >= m.MaxMem || !guarded && uint64(fX+b2)|(m.MemSize.Load()-uint64(fX+b2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fX+b2))) = uint8(uw)
	pQ = *(*int64)(unsafe.Add(a, uint64(b)+8))
	lv = pQ + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = lv
	aY = lv
dm:
	uy = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[72])))
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[72]))) = uy - 1
	uz = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[71])))
	if uint32(uz) < 11 {
		goto dn
	}
do:
	if 32767 < uint64(aY) {
		hL = aY
		goto z
	}
	fY = *(*int64)(unsafe.Add(a, uint64(b)))
	uA = 32
	if guarded && uint64(fY+aY) >= m.MaxMem || !guarded && uint64(fY+aY)|(m.MemSize.Load()-uint64(fY+aY+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fY+aY))) = uint8(uA)
	lw = *(*int64)(unsafe.Add(a, uint64(b)+8))
	b3 = lw + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = b3
	if 32767 <= uint64(lw) {
		hL = b3
		goto z
	}
	fZ = *(*int64)(unsafe.Add(a, uint64(b)))
	uB = 11
	if guarded && uint64(fZ+b3) >= m.MaxMem || !guarded && uint64(fZ+b3)|(m.MemSize.Load()-uint64(fZ+b3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fZ+b3))) = uint8(uB)
	lx = *(*int64)(unsafe.Add(a, uint64(b)+8))
	b4 = lx + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = b4
	if 32766 < uint64(lx) {
		hL = b4
		goto z
	}
	f0 = *(*int64)(unsafe.Add(a, uint64(b)))
	uC = 66
	if guarded && uint64(f0+b4) >= m.MaxMem || !guarded && uint64(f0+b4)|(m.MemSize.Load()-uint64(f0+b4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(f0+b4))) = uint8(uC)
	pR = *(*int64)(unsafe.Add(a, uint64(b)+8))
	ly = pR + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = ly
	hM = ly
dp:
	if nw != 0 {
		aa = hM
		iq = dw
		goto al
	}
	E = hM
	hN = hw
	io = ik
	gZ = dw
am:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c9 = hN >> 7
	if c9 == -1 {
		goto dq
	}
	nJ = 0
dr:
	if nJ != 0 {
		aa = E
		iq = gZ
		goto al
	}
	if uint64(E) <= 32767 {
		goto ds
	}
	uF = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(uF)
	f2 = E
dt:
	g0 = base.I32_wrap_i64(c9)
	ip = g0 & 64
	if 127 < uint64(c9) {
		E = f2
		hN = c9
		io = ip
		gZ = g0
		goto am
	}
	if ip != 0 {
		E = f2
		hN = c9
		io = ip
		gZ = g0
		goto am
	}
	aa = f2
	iq = g0
al:
	if 32768 <= uint64(aa) {
		lC = aa
		goto an
	}
	f3 = *(*int64)(unsafe.Add(a, uint64(b)))
	uG = iq & 127
	if guarded && uint64(f3+aa) >= m.MaxMem || !guarded && uint64(f3+aa)|(m.MemSize.Load()-uint64(f3+aa+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(f3+aa))) = uint8(uG)
	lA = *(*int64)(unsafe.Add(a, uint64(b)+8))
	b5 = lA + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = b5
	if 32766 < uint64(lA) {
		lC = b5
		goto an
	}
	f4 = *(*int64)(unsafe.Add(a, uint64(b)))
	uH = 132
	if guarded && uint64(f4+b5) >= m.MaxMem || !guarded && uint64(f4+b5)|(m.MemSize.Load()-uint64(f4+b5+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(f4+b5))) = uint8(uH)
	pT = *(*int64)(unsafe.Add(a, uint64(b)+8))
	lB = pT + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = lB
	aZ = lB
du:
	uJ = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[71])))
	if uint32(uJ) < 11 {
		goto dv
	}
dw:
	if 32767 < uint64(aZ) {
		hO = aZ
		goto A
	}
	f5 = *(*int64)(unsafe.Add(a, uint64(b)))
	uK = 33
	if guarded && uint64(f5+aZ) >= m.MaxMem || !guarded && uint64(f5+aZ)|(m.MemSize.Load()-uint64(f5+aZ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(f5+aZ))) = uint8(uK)
	lD = *(*int64)(unsafe.Add(a, uint64(b)+8))
	b6 = lD + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = b6
	if 32767 <= uint64(lD) {
		hO = b6
		goto A
	}
	f6 = *(*int64)(unsafe.Add(a, uint64(b)))
	uL = 11
	if guarded && uint64(f6+b6) >= m.MaxMem || !guarded && uint64(f6+b6)|(m.MemSize.Load()-uint64(f6+b6+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(f6+b6))) = uint8(uL)
	lE = *(*int64)(unsafe.Add(a, uint64(b)+8))
	b7 = lE + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = b7
	if 32766 < uint64(lE) {
		hO = b7
		goto A
	}
	f7 = *(*int64)(unsafe.Add(a, uint64(b)))
	uM = 11
	if guarded && uint64(f7+b7) >= m.MaxMem || !guarded && uint64(f7+b7)|(m.MemSize.Load()-uint64(f7+b7+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(f7+b7))) = uint8(uM)
	pU = *(*int64)(unsafe.Add(a, uint64(b)+8))
	lF = pU + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = lF
	a0 = lF
dx:
	uO = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[72])))
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[72]))) = uO - 1
	uP = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[71])))
	if uint32(uP) < 3 {
		goto dy
	}
dz:
	if uint64(a0) <= 32767 {
		goto dA
	}
	lH = a0
dB:
	uR = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(uR)
	if guarded && uint64(C) >= m.MaxMem || !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+2)) >= 1<<48 {
		panic(oob{})
	}
	nK = int32(*(*uint16)(unsafe.Add(a, uint64(C))))
	lL = lH
	lM = base.I64_extend_i32_u(nK) & 65535
	nL = nK
dC:
	uU = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(uU)
	hP = lL
	lN = lM
	dy = nL
dD:
	nM = 0
	if base.B2i32(dy&64 == nM)&base.B2i32(uint32(dy&65535) <= 127) == nM {
		goto dE
	}
	a1 = hP
	nN = dy
dF:
	if 32768 <= uint64(a1) {
		lR = a1
		goto ao
	}
	ge = *(*int64)(unsafe.Add(a, uint64(b)))
	uX = nN & 127
	if guarded && uint64(ge+a1) >= m.MaxMem || !guarded && uint64(ge+a1)|(m.MemSize.Load()-uint64(ge+a1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ge+a1))) = uint8(uX)
	lP = *(*int64)(unsafe.Add(a, uint64(b)+8))
	ca = lP + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = ca
	if 32766 < uint64(lP) {
		lR = ca
		goto ao
	}
	gf = *(*int64)(unsafe.Add(a, uint64(b)))
	uY = 125
	if guarded && uint64(gf+ca) >= m.MaxMem || !guarded && uint64(gf+ca)|(m.MemSize.Load()-uint64(gf+ca+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(gf+ca))) = uint8(uY)
	pX = *(*int64)(unsafe.Add(a, uint64(b)+8))
	lQ = pX + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = lQ
	cb = lQ
dG:
	u0 = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[71])))
	if uint32(u0) < 3 {
		goto dH
	}
dI:
	if 32767 < uint64(cb) {
		goto B
	}
	gg = *(*int64)(unsafe.Add(a, uint64(b)))
	u1 = 33
	if guarded && uint64(gg+cb) >= m.MaxMem || !guarded && uint64(gg+cb)|(m.MemSize.Load()-uint64(gg+cb+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(gg+cb))) = uint8(u1)
	lS = *(*int64)(unsafe.Add(a, uint64(b)+8))
	da = lS + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = da
	if 32767 <= uint64(lS) {
		goto B
	}
	gh = *(*int64)(unsafe.Add(a, uint64(b)))
	u2 = 3
	if guarded && uint64(gh+da) >= m.MaxMem || !guarded && uint64(gh+da)|(m.MemSize.Load()-uint64(gh+da+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(gh+da))) = uint8(u2)
	lT = *(*int64)(unsafe.Add(a, uint64(b)+8))
	db = lT + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = db
	if 32766 < uint64(lT) {
		goto B
	}
	gi = *(*int64)(unsafe.Add(a, uint64(b)))
	u3 = 11
	if guarded && uint64(gi+db) >= m.MaxMem || !guarded && uint64(gi+db)|(m.MemSize.Load()-uint64(gi+db+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(gi+db))) = uint8(u3)
	pY = *(*int64)(unsafe.Add(a, uint64(b)+8))
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = pY + 1
dJ:
	u5 = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[72])))
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[72]))) = u5 - 1
	pZ = *(*int64)(unsafe.Add(a, uint64(f)))
	p0 = int64(*(*uint32)(unsafe.Add(a, uint64(as))))
	dc = pZ + p0*56
	w = dc + 674064
	if guarded && uint64(dc) >= m.MaxMem || !guarded && uint64(dc)|(m.MemSize.Load()-uint64(dc+int64(_consts[85]))) >= 1<<48 {
		panic(oob{})
	}
	hR = int64(*(*uint32)(unsafe.Add(a, uint64(dc)+uint64(_consts[86]))))
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+152)) >= 1<<48 {
		panic(oob{})
	}
	hS = *(*int64)(unsafe.Add(a, uint64(u)+144))
	if uint64(hS) <= uint64(hR) {
		goto dK
	}
	lU = hR
dL:
	n = dR + lU<<4
	nO = 0
	hT = 0
	if !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+38)) >= 1<<48 {
		panic(oob{})
	}
	a2 = int64(*(*uint16)(unsafe.Add(a, uint64(w)+36)))
	if a2 == hT {
		F = hT
		it = nO
		goto ap
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[87]) {
		panic(oob{})
	}
	u6 = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if guarded {
		if uint64(n) >= m.MaxMem {
			panic(oob{})
		}
	}
	dd = n
	hU = hT
dM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !guarded && uint64(dd)|(m.MemSize.Load()-uint64(dd+1)) >= 1<<48 {
		panic(oob{})
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint64(dd))))
	cc = base.I64_extend_i32_u(O)
	if guarded && uint64(cc) >= m.MaxMem || !guarded && uint64(cc)|(m.MemSize.Load()-uint64(cc+int64(_consts[89]))) >= 1<<48 {
		panic(oob{})
	}
	p2 = int64(*(*uint8)(unsafe.Add(a, uint64(cc)+uint64(_consts[90]))))
	switch base.I32_wrap_i64(p2&7) - 1 {
	case 0:
		goto dN
	case 1:
		goto dO
	case 2:
		goto dP
	case 3:
		goto e
	case 4:
		goto dQ
	default:
	}
	if uint32(O) < 18 {
		goto e
	}
	if 54 < uint32(O) {
		goto c
	}
	if int64(1)<<(uint(cc)%64)&22588366881030144 == 0 {
		goto c
	}
e:
	lV = hU + 1
	if a2 != lV {
		dd = dd + 16
		hU = lV
		goto dM
	}
	F = a2
	it = nO
ap:
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f)+16)) = y
	nR = 0
	lW = 0
	p3 = m.G0
	r = p3 - 16
	m.G0 = r
	*(*int64)(unsafe.Add(a, uint64(b)+uint64(_consts[78]))) = lW
	*(*uint8)(unsafe.Add(a, uint64(b+4645))) = uint8(nR)
	*(*uint16)(unsafe.Add(a, uint64(b)+uint64(_consts[91]))) = uint16(nR)
	if F == lW {
		goto a
	}
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+6)) >= 1<<48 {
		panic(oob{})
	}
	u7 = int32(*(*uint8)(unsafe.Add(a, uint64(n)+5)))
	u8 = int32(*(*uint8)(unsafe.Add(a, uint64(n))))
	m.StepsLeft = c - 1
	Fn17775(m, r+4, n)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+14)) >= 1<<48 {
		panic(oob{})
	}
	u9 = int32(*(*uint8)(unsafe.Add(a, uint64(r)+13)))
	if u9&1 != 0 {
		goto a
	}
	t = n + 16
	ba = u7
	iu = u8
	gj = 1
dR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+15)) >= 1<<48 {
		panic(oob{})
	}
	va = int32(*(*uint8)(unsafe.Add(a, uint64(r)+14)))
	if va&1 != 0 {
		goto dS
	}
	switch base.I32_wrap_i64(base.I64_extend_i32_u(iu) & 255) {
	case 0, 1, 2, 3, 4, 18:
		goto C
	default:
	case 13:
		goto dT
	case 17:
		goto dU
	}
a:
	g2 = 0
	*(*uint16)(unsafe.Add(a, uint64(b)+uint64(_consts[77]))) = uint16(g2)
	*(*uint16)(unsafe.Add(a, uint64(b)+uint64(_consts[92]))) = uint16(g2)
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[79]))) = uint8(g2)
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[80]))) = uint8(g2)
	p4 = *(*int64)(unsafe.Add(a, uint64(b)+24))
	if p4 == 0 {
		goto aq
	}
	vf = int32(*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[81]))))
	if vf == 0 {
		goto aq
	}
	vg = 15
	*(*uint8)(unsafe.Add(a, uint64(b+4643))) = uint8(vg)
aq:
	m.G0 = r + 16
	vh = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[71])))
	if vh == 0 {
		goto dV
	}
dW:
	cd = *(*int64)(unsafe.Add(a, uint64(b)+8))
	if uint64(cd) <= 32767 {
		goto dX
	}
	lY = cd
dY:
	vj = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(vj)
	p5 = int64(*(*uint32)(unsafe.Add(a, uint64(as))))
	l7 = p5*56 + 674064
	l8 = lY
dZ:
	vm = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(vm)
	hV = l7
	l9 = l8
d0:
	gn = hV
	ac = l9
	iv = base.I32_wrap_i64(hV)
ar:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(ac) < 32768 {
		goto d1
	}
	vo = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(vo)
	G = ac
d2:
	hW = int64(uint64(gn) >> 7)
	g3 = base.I32_wrap_i64(hW)
	if 16383 < uint64(gn) {
		gn = hW
		ac = G
		iv = g3
		goto ar
	}
	if g3&64 != 0 {
		gn = hW
		ac = G
		iv = g3
		goto ar
	}
	if 32768 <= uint64(G) {
		md = G
		goto as
	}
	gq = *(*int64)(unsafe.Add(a, uint64(b)))
	if guarded && uint64(gq+G) >= m.MaxMem || !guarded && uint64(gq+G)|(m.MemSize.Load()-uint64(gq+G+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(gq+G))) = uint8(g3)
	mb = *(*int64)(unsafe.Add(a, uint64(b)+8))
	cg = mb + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = cg
	if 32766 < uint64(mb) {
		md = cg
		goto as
	}
	gr = *(*int64)(unsafe.Add(a, uint64(b)))
	vp = 124
	if guarded && uint64(gr+cg) >= m.MaxMem || !guarded && uint64(gr+cg)|(m.MemSize.Load()-uint64(gr+cg+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(gr+cg))) = uint8(vp)
	p9 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	mc = p9 + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = mc
	a3 = mc
d3:
	vr = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[71])))
	if uint32(vr) < 9 {
		goto d4
	}
d5:
	if 32767 < uint64(a3) {
		mg = a3
		goto at
	}
	gs = *(*int64)(unsafe.Add(a, uint64(b)))
	vs = 33
	if guarded && uint64(gs+a3) >= m.MaxMem || !guarded && uint64(gs+a3)|(m.MemSize.Load()-uint64(gs+a3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(gs+a3))) = uint8(vs)
	me = *(*int64)(unsafe.Add(a, uint64(b)+8))
	ch = me + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = ch
	if 32766 < uint64(me) {
		mg = ch
		goto at
	}
	gt = *(*int64)(unsafe.Add(a, uint64(b)))
	vt = 9
	if guarded && uint64(gt+ch) >= m.MaxMem || !guarded && uint64(gt+ch)|(m.MemSize.Load()-uint64(gt+ch+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(gt+ch))) = uint8(vt)
	qa = *(*int64)(unsafe.Add(a, uint64(b)+8))
	mf = qa + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = mf
	de = mf
d6:
	g4 = 0
	if F != a2 {
		H = de
		dz = g4
		goto n
	}
	ad = n + a2<<4
	if guarded && uint64(ad-16) >= m.MaxMem || !guarded && uint64(ad-16)|(m.MemSize.Load()-uint64(ad-16+1)) >= 1<<48 {
		panic(oob{})
	}
	mh = int64(*(*uint8)(unsafe.Add(a, uint64(ad-16))))
	if 38 < uint64(mh) {
		H = de
		dz = g4
		goto n
	}
	if int64(1)<<(uint(mh)%64)&278367567872 == 0 {
		H = de
		dz = g4
		goto n
	}
	if guarded && uint64(ad-8) >= m.MaxMem || !guarded && uint64(ad-8)|(m.MemSize.Load()-uint64(ad-8+8)) >= 1<<48 {
		panic(oob{})
	}
	mi = *(*int64)(unsafe.Add(a, uint64(ad-8)))
	mj = *(*int64)(unsafe.Add(a, uint64(w)))
	if mj < -9223372032559808512 {
		goto d7
	}
	mk = mi
d8:
	if mk != mj {
		H = de
		dz = g4
		goto n
	}
	m.StepsLeft = c - 1
	Fn17780(m, b, w, n, a2)
	a = m.M
	c = m.StepsLeft
	qb = *(*int64)(unsafe.Add(a, uint64(b)+8))
	H = qb
	dz = 1
n:
	if 32767 < uint64(H) {
		goto au
	}
	gu = *(*int64)(unsafe.Add(a, uint64(b)))
	vv = 3
	if guarded && uint64(gu+H) >= m.MaxMem || !guarded && uint64(gu+H)|(m.MemSize.Load()-uint64(gu+H+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(gu+H))) = uint8(vv)
	ml = *(*int64)(unsafe.Add(a, uint64(b)+8))
	df = ml + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = df
	if 32766 < uint64(ml) {
		goto au
	}
	gv = *(*int64)(unsafe.Add(a, uint64(b)))
	vw = 64
	if guarded && uint64(gv+df) >= m.MaxMem || !guarded && uint64(gv+df)|(m.MemSize.Load()-uint64(gv+df+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(gv+df))) = uint8(vw)
	qc = *(*int64)(unsafe.Add(a, uint64(b)+8))
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = qc + 1
d9:
	vy = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[72])))
	nS = vy + 1
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[72]))) = nS
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+232)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(f)+228)) = nS
	mm = *(*int64)(unsafe.Add(a, uint64(w)))
	if F != 0 {
		goto ea
	}
	mp = mm
eb:
	if it == 0 {
		goto ec
	}
	m.StepsLeft = c - 1
	Fn17782(m, b, mp, F)
	a = m.M
	c = m.StepsLeft
	ci = *(*int64)(unsafe.Add(a, uint64(b)+8))
	if uint64(ci) <= 32767 {
		goto ed
	}
	vB = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(vB)
	di = ci
ee:
	vC = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[72])))
	g5 = vC - 1
	if uint32(g5) < 128 {
		a9 = di
		os = g5
		goto ef
	}
	if 32767 < uint64(di) {
		dt = di
		goto k
	}
	a4 = di
	h3 = base.I64_extend_i32_u(g5)
	nT = g5
eg:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(a4) <= 32767 {
		goto eh
	}
	vE = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(vE)
	h4 = a4
ei:
	mz = int64(uint64(h3) >> 7)
	nU = base.I32_wrap_i64(mz)
	if base.B2i32(uint64(h3) < 16384) == 0 {
		a4 = h4
		h3 = mz
		nT = nU
		goto eg
	}
	a9 = h4
	os = nU
ef:
	if 32767 < uint64(a9) {
		dt = a9
		goto k
	}
	gO = *(*int64)(unsafe.Add(a, uint64(b)))
	if guarded && uint64(gO+a9) >= m.MaxMem || !guarded && uint64(gO+a9)|(m.MemSize.Load()-uint64(gO+a9+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(gO+a9))) = uint8(os)
	qx = *(*int64)(unsafe.Add(a, uint64(b)+8))
	mU = qx + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = mU
	ag = mU
av:
	if 32767 < uint64(ag) {
		dt = ag
		goto k
	}
	gP = *(*int64)(unsafe.Add(a, uint64(b)))
	wh = 11
	if guarded && uint64(gP+ag) >= m.MaxMem || !guarded && uint64(gP+ag)|(m.MemSize.Load()-uint64(gP+ag+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(gP+ag))) = uint8(wh)
	qz = *(*int64)(unsafe.Add(a, uint64(b)+8))
	mV = qz + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = mV
	ah = b
	mW = u
	mX = f
	mY = ap
	ic = hk
	id = mV
	ie = d
	mZ = g
	m0 = q
	m1 = ct
	m2 = s
	m3 = cu
	m4 = dR
	m5 = aq
	m6 = ar
ej:
	if guarded && uint64(ah) >= m.MaxMem || !guarded && uint64(ah)|(m.MemSize.Load()-uint64(ah+int64(_consts[71]))) >= 1<<48 {
		panic(oob{})
	}
	wj = *(*int32)(unsafe.Add(a, uint64(ah)+uint64(_consts[72])))
	*(*int32)(unsafe.Add(a, uint64(ah)+uint64(_consts[72]))) = wj - 1
	m7 = bh + 1
	if m7 != ic {
		b = ah
		u = mW
		f = mX
		ap = mY
		hk = ic
		bg = id
		d = ie
		g = mZ
		q = m0
		bh = m7
		ct = m1
		s = m2
		cu = m3
		dR = m4
		aq = m5
		ar = m6
		goto bk
	}
	j = ah
	cn = id
	m8 = ie
	goto a6
bl:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	dS = *(*int64)(unsafe.Add(a, uint64(b)))
	q2 = 11
	if guarded && uint64(dS+bg) >= m.MaxMem || !guarded && uint64(dS+bg)|(m.MemSize.Load()-uint64(dS+bg+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dS+bg))) = uint8(q2)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+16)) >= 1<<48 {
		panic(oob{})
	}
	oD = *(*int64)(unsafe.Add(a, uint64(b)+8))
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = oD + 1
	goto bm
bn:
	if guarded && uint64(y+aq) >= m.MaxMem || !guarded && uint64(y+aq)|(m.MemSize.Load()-uint64(y+aq+1)) >= 1<<48 {
		panic(oob{})
	}
	oH = int64(*(*uint8)(unsafe.Add(a, uint64(y+aq))))
	hm = oH
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[71]))) = 2
	goto bq
Q:
	rb = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(rb)
	P = jb
	goto br
bs:
	dV = *(*int64)(unsafe.Add(a, uint64(b)))
	rd = 167
	if guarded && uint64(dV+P) >= m.MaxMem || !guarded && uint64(dV+P)|(m.MemSize.Load()-uint64(dV+P+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dV+P))) = uint8(rd)
	oJ = *(*int64)(unsafe.Add(a, uint64(b)+8))
	jc = oJ + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = jc
	l = jc
	goto R
bt:
	if 32767 < uint64(l) {
		d0 = l
		goto o
	}
	dW = *(*int64)(unsafe.Add(a, uint64(b)))
	rg = 254
	if guarded && uint64(dW+l) >= m.MaxMem || !guarded && uint64(dW+l)|(m.MemSize.Load()-uint64(dW+l+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dW+l))) = uint8(rg)
	jd = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bk = jd + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = bk
	if 32766 < uint64(jd) {
		d0 = bk
		goto o
	}
	dX = *(*int64)(unsafe.Add(a, uint64(b)))
	rh = 16
	if guarded && uint64(dX+bk) >= m.MaxMem || !guarded && uint64(dX+bk)|(m.MemSize.Load()-uint64(dX+bk+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dX+bk))) = uint8(rh)
	je = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bl = je + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = bl
	if 32766 < uint64(je) {
		d0 = bl
		goto o
	}
	dY = *(*int64)(unsafe.Add(a, uint64(b)))
	ri = 2
	if guarded && uint64(dY+bl) >= m.MaxMem || !guarded && uint64(dY+bl)|(m.MemSize.Load()-uint64(dY+bl+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dY+bl))) = uint8(ri)
	jf = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bm = jf + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = bm
	if 32766 < uint64(jf) {
		d0 = bm
		goto o
	}
	dZ = *(*int64)(unsafe.Add(a, uint64(b)))
	rj = 0
	if guarded && uint64(dZ+bm) >= m.MaxMem || !guarded && uint64(dZ+bm)|(m.MemSize.Load()-uint64(dZ+bm+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dZ+bm))) = uint8(rj)
	oK = *(*int64)(unsafe.Add(a, uint64(b)+8))
	jg = oK + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = jg
	z = jg
	goto q
o:
	rk = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(rk)
	z = d0
	goto q
p:
	ro = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(ro)
	z = ho
	goto q
bu:
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[71]))) = 1
	goto bv
S:
	rs = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(rs)
	Q = jm
	goto bw
bz:
	d8 = *(*int64)(unsafe.Add(a, uint64(b)))
	rx = 3
	if guarded && uint64(d8+bq) >= m.MaxMem || !guarded && uint64(d8+bq)|(m.MemSize.Load()-uint64(d8+bq+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d8+bq))) = uint8(rx)
	jp = *(*int64)(unsafe.Add(a, uint64(b)+8))
	br = jp + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = br
	bs = b + 4660
	if 32767 <= uint64(jp) {
		cv = br
		A = bs
		goto l
	}
	d9 = *(*int64)(unsafe.Add(a, uint64(b)))
	ry = 168
	if guarded && uint64(d9+br) >= m.MaxMem || !guarded && uint64(d9+br)|(m.MemSize.Load()-uint64(d9+br+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d9+br))) = uint8(ry)
	jq = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bt = jq + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = bt
	if 32767 <= uint64(jq) {
		goto ek
	}
	ea = *(*int64)(unsafe.Add(a, uint64(b)))
	rA = 245
	if guarded && uint64(ea+bt) >= m.MaxMem || !guarded && uint64(ea+bt)|(m.MemSize.Load()-uint64(ea+bt+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ea+bt))) = uint8(rA)
	jr = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bu = jr + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = bu
	if 32766 < uint64(jr) {
		cv = bu
		A = bs
		goto l
	}
	eb = *(*int64)(unsafe.Add(a, uint64(b)))
	rB = 190
	if guarded && uint64(eb+bu) >= m.MaxMem || !guarded && uint64(eb+bu)|(m.MemSize.Load()-uint64(eb+bu+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eb+bu))) = uint8(rB)
	js = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bv = js + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = bv
	if 32767 <= uint64(js) {
		cv = bv
		A = bs
		goto l
	}
	ec = *(*int64)(unsafe.Add(a, uint64(b)))
	rC = 4
	if guarded && uint64(ec+bv) >= m.MaxMem || !guarded && uint64(ec+bv)|(m.MemSize.Load()-uint64(ec+bv+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ec+bv))) = uint8(rC)
	oO = *(*int64)(unsafe.Add(a, uint64(b)+8))
	jt = oO + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = jt
	au = jt
	h = bs
	goto bA
bx:
	if 32767 < uint64(Q) {
		hp = Q
		goto T
	}
	d6 = *(*int64)(unsafe.Add(a, uint64(b)))
	ru = 167
	if guarded && uint64(d6+Q) >= m.MaxMem || !guarded && uint64(d6+Q)|(m.MemSize.Load()-uint64(d6+Q+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d6+Q))) = uint8(ru)
	oN = *(*int64)(unsafe.Add(a, uint64(b)+8))
	jn = oN + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = jn
	at = jn
	goto by
ek:
	rz = 0
	*(*uint8)(unsafe.Add(a, uint64(bs))) = uint8(rz)
	cv = bt
	A = bs
	goto l
bB:
	ed = *(*int64)(unsafe.Add(a, uint64(b)))
	rF = 167
	if guarded && uint64(ed+au) >= m.MaxMem || !guarded && uint64(ed+au)|(m.MemSize.Load()-uint64(ed+au+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ed+au))) = uint8(rF)
	oP = *(*int64)(unsafe.Add(a, uint64(b)+8))
	ju = oP + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = ju
	av = ju
	goto U
r:
	rK = 0
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(rK)
	goto bC
bD:
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[71]))) = 1
	goto bE
V:
	rO = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(rO)
	oT = *(*int64)(unsafe.Add(a, uint64(b)+8))
	aw = oT
	goto bF
bG:
	ej = *(*int64)(unsafe.Add(a, uint64(b)))
	rQ = 167
	if guarded && uint64(ej+aw) >= m.MaxMem || !guarded && uint64(ej+aw)|(m.MemSize.Load()-uint64(ej+aw+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ej+aw))) = uint8(rQ)
	oU = *(*int64)(unsafe.Add(a, uint64(b)+8))
	jz = oU + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = jz
	ax = jz
	goto W
f:
	rY = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(rY)
	oX = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bw = oX
	goto bH
bI:
	eq = *(*int64)(unsafe.Add(a, uint64(b)))
	rZ = 82
	if guarded && uint64(eq+bw) >= m.MaxMem || !guarded && uint64(eq+bw)|(m.MemSize.Load()-uint64(eq+bw+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eq+bw))) = uint8(rZ)
	oY = *(*int64)(unsafe.Add(a, uint64(b)+8))
	jG = oY + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = jG
	bx = jG
	goto bJ
bK:
	er = *(*int64)(unsafe.Add(a, uint64(b)))
	r1 = 114
	if guarded && uint64(er+bx) >= m.MaxMem || !guarded && uint64(er+bx)|(m.MemSize.Load()-uint64(er+bx+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(er+bx))) = uint8(r1)
	o0 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	jH = o0 + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = jH
	ay = jH
	goto bL
bM:
	es = *(*int64)(unsafe.Add(a, uint64(b)))
	r3 = 66
	if guarded && uint64(es+ay) >= m.MaxMem || !guarded && uint64(es+ay)|(m.MemSize.Load()-uint64(es+ay+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(es+ay))) = uint8(r3)
	o2 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	jI = o2 + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = jI
	jJ = jI
	goto bN
bO:
	nn = ig
	goto bP
bQ:
	if uint64(B) <= 32767 {
		goto el
	}
	r6 = 0
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(r6)
	eu = B
em:
	gS = base.I32_wrap_i64(cF)
	ih = gS & 64
	if 127 < uint64(cF) {
		hq = cF
		B = eu
		gR = gS
		ig = ih
		goto X
	}
	if ih != 0 {
		hq = cF
		B = eu
		gR = gS
		ig = ih
		goto X
	}
	by = eu
	no = gS
	goto bR
el:
	et = *(*int64)(unsafe.Add(a, uint64(b)))
	r5 = gR | 128
	if guarded && uint64(et+B) >= m.MaxMem || !guarded && uint64(et+B)|(m.MemSize.Load()-uint64(et+B+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(et+B))) = uint8(r5)
	o3 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	jK = o3 + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = jK
	eu = jK
	goto em
bS:
	ev = *(*int64)(unsafe.Add(a, uint64(b)))
	r7 = no & 127
	if guarded && uint64(ev+by) >= m.MaxMem || !guarded && uint64(ev+by)|(m.MemSize.Load()-uint64(ev+by+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ev+by))) = uint8(r7)
	o4 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	jL = o4 + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = jL
	az = jL
	goto bT
bU:
	ew = *(*int64)(unsafe.Add(a, uint64(b)))
	sa = 167
	if guarded && uint64(ew+az) >= m.MaxMem || !guarded && uint64(ew+az)|(m.MemSize.Load()-uint64(ew+az+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ew+az))) = uint8(sa)
	o6 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	jM = o6 + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = jM
	aA = jM
	goto Y
s:
	sf = 0
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(sf)
	goto bV
bW:
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[71]))) = 1
	goto bX
Z:
	sj = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(sj)
	pa = *(*int64)(unsafe.Add(a, uint64(b)+8))
	aB = pa
	goto bY
bZ:
	eC = *(*int64)(unsafe.Add(a, uint64(b)))
	sl = 167
	if guarded && uint64(eC+aB) >= m.MaxMem || !guarded && uint64(eC+aB)|(m.MemSize.Load()-uint64(eC+aB+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eC+aB))) = uint8(sl)
	pb = *(*int64)(unsafe.Add(a, uint64(b)+8))
	jR = pb + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = jR
	aC = jR
	goto aa
g:
	st = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(st)
	pe = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bz = pe
	goto b0
b1:
	eJ = *(*int64)(unsafe.Add(a, uint64(b)))
	su = 82
	if guarded && uint64(eJ+bz) >= m.MaxMem || !guarded && uint64(eJ+bz)|(m.MemSize.Load()-uint64(eJ+bz+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eJ+bz))) = uint8(su)
	pf = *(*int64)(unsafe.Add(a, uint64(b)+8))
	jY = pf + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = jY
	bA = jY
	goto b2
b3:
	eK = *(*int64)(unsafe.Add(a, uint64(b)))
	sw = 114
	if guarded && uint64(eK+bA) >= m.MaxMem || !guarded && uint64(eK+bA)|(m.MemSize.Load()-uint64(eK+bA+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eK+bA))) = uint8(sw)
	ph = *(*int64)(unsafe.Add(a, uint64(b)+8))
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = ph + 1
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[71]))) = 3
	goto b6
en:
	eM = *(*int64)(unsafe.Add(a, uint64(b)))
	sB = 3
	if guarded && uint64(eM+bC) >= m.MaxMem || !guarded && uint64(eM+bC)|(m.MemSize.Load()-uint64(eM+bC+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eM+bC))) = uint8(sB)
	j1 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bD = j1 + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = bD
	j2 = hn + 674102
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+40)) >= 1<<48 {
		panic(oob{})
	}
	ii = int32(*(*uint16)(unsafe.Add(a, uint64(k)+38)))
	j3 = base.I64_extend_i32_u(ii) & 65535
	if 32766 < uint64(j1) {
		j5 = j3
		j6 = bD
		j7 = j2
		nq = ii
		goto b9
	}
	eN = *(*int64)(unsafe.Add(a, uint64(b)))
	sC = 66
	if guarded && uint64(eN+bD) >= m.MaxMem || !guarded && uint64(eN+bD)|(m.MemSize.Load()-uint64(eN+bD+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eN+bD))) = uint8(sC)
	pi = *(*int64)(unsafe.Add(a, uint64(b)+8))
	j4 = pi + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = j4
	j8 = j3
	hr = j4
	C = j2
	dv = ii
	goto ca
b7:
	eL = *(*int64)(unsafe.Add(a, uint64(b)))
	sz = 32
	if guarded && uint64(eL+bB) >= m.MaxMem || !guarded && uint64(eL+bB)|(m.MemSize.Load()-uint64(eL+bB+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eL+bB))) = uint8(sz)
	jZ = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bC = jZ + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = bC
	if uint64(jZ) < 32767 {
		goto en
	}
	j0 = bC
	goto b8
cb:
	eO = j8
	R = hr
	ij = dv
aw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(R) < 32768 {
		goto eo
	}
	sF = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(sF)
	eQ = R
ep:
	hs = int64(uint64(eO) >> 7)
	gT = base.I32_wrap_i64(hs)
	if 16383 < uint64(eO) {
		eO = hs
		R = eQ
		ij = gT
		goto aw
	}
	if gT&64 != 0 {
		eO = hs
		R = eQ
		ij = gT
		goto aw
	}
	bE = eQ
	ns = gT
	goto cc
eo:
	eP = *(*int64)(unsafe.Add(a, uint64(b)))
	sE = ij | 128
	if guarded && uint64(eP+R) >= m.MaxMem || !guarded && uint64(eP+R)|(m.MemSize.Load()-uint64(eP+R+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eP+R))) = uint8(sE)
	pj = *(*int64)(unsafe.Add(a, uint64(b)+8))
	j9 = pj + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = j9
	eQ = j9
	goto ep
eq:
	eS = *(*int64)(unsafe.Add(a, uint64(b)))
	sI = 84
	if guarded && uint64(eS+cP) >= m.MaxMem || !guarded && uint64(eS+cP)|(m.MemSize.Load()-uint64(eS+cP+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eS+cP))) = uint8(sI)
	kb = *(*int64)(unsafe.Add(a, uint64(b)+8))
	cQ = kb + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = cQ
	if 32766 < uint64(kb) {
		goto t
	}
	eT = *(*int64)(unsafe.Add(a, uint64(b)))
	sJ = 114
	if guarded && uint64(eT+cQ) >= m.MaxMem || !guarded && uint64(eT+cQ)|(m.MemSize.Load()-uint64(eT+cQ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eT+cQ))) = uint8(sJ)
	kc = *(*int64)(unsafe.Add(a, uint64(b)+8))
	cR = kc + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = cR
	if 32766 < uint64(kc) {
		goto t
	}
	eU = *(*int64)(unsafe.Add(a, uint64(b)))
	sK = 4
	if guarded && uint64(eU+cR) >= m.MaxMem || !guarded && uint64(eU+cR)|(m.MemSize.Load()-uint64(eU+cR+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eU+cR))) = uint8(sK)
	kd = *(*int64)(unsafe.Add(a, uint64(b)+8))
	cS = kd + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = cS
	if 32766 < uint64(kd) {
		goto t
	}
	eV = *(*int64)(unsafe.Add(a, uint64(b)))
	sL = 64
	if guarded && uint64(eV+cS) >= m.MaxMem || !guarded && uint64(eV+cS)|(m.MemSize.Load()-uint64(eV+cS+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eV+cS))) = uint8(sL)
	pk = *(*int64)(unsafe.Add(a, uint64(b)+8))
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = pk + 1
	goto cf
cd:
	eR = *(*int64)(unsafe.Add(a, uint64(b)))
	sG = ns & 127
	if guarded && uint64(eR+bE) >= m.MaxMem || !guarded && uint64(eR+bE)|(m.MemSize.Load()-uint64(eR+bE+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eR+bE))) = uint8(sG)
	ka = *(*int64)(unsafe.Add(a, uint64(b)+8))
	cP = ka + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = cP
	if uint64(ka) < 32767 {
		goto eq
	}
	goto ce
cg:
	eW = *(*int64)(unsafe.Add(a, uint64(b)))
	sO = 12
	if guarded && uint64(eW+bF) >= m.MaxMem || !guarded && uint64(eW+bF)|(m.MemSize.Load()-uint64(eW+bF+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eW+bF))) = uint8(sO)
	pm = *(*int64)(unsafe.Add(a, uint64(b)+8))
	ke = pm + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = ke
	cT = ke
	goto ch
u:
	sU = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(sU)
	aF = hv
	goto ck
ci:
	if 32767 < uint64(cT) {
		hv = cT
		goto u
	}
	aD = cT
	ht = base.I64_extend_i32_u(gU)
	nt = gU
er:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(aD) <= 32767 {
		goto es
	}
	sS = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(sS)
	hu = aD
et:
	kg = int64(uint64(ht) >> 7)
	nu = base.I32_wrap_i64(kg)
	if base.B2i32(uint64(ht) < 16384) == 0 {
		aD = hu
		ht = kg
		nt = nu
		goto er
	}
	aE = hu
	nv = nu
	goto cj
es:
	eX = *(*int64)(unsafe.Add(a, uint64(b)))
	sR = nt | 128
	if guarded && uint64(eX+aD) >= m.MaxMem || !guarded && uint64(eX+aD)|(m.MemSize.Load()-uint64(eX+aD+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eX+aD))) = uint8(sR)
	pn = *(*int64)(unsafe.Add(a, uint64(b)+8))
	kf = pn + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = kf
	hu = kf
	goto et
cl:
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[71]))) = 11
	goto cm
v:
	s0 = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(s0)
	hy = hx
	goto cn
co:
	S = hy
	in = dw
	goto ac
cp:
	nx = il & 255
	goto cq
cr:
	e3 = *(*int64)(unsafe.Add(a, uint64(b)))
	s1 = gV | 128
	if guarded && uint64(e3+D) >= m.MaxMem || !guarded && uint64(e3+D)|(m.MemSize.Load()-uint64(e3+D+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e3+D))) = uint8(s1)
	pq = *(*int64)(unsafe.Add(a, uint64(b)+8))
	km = pq + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = km
	e4 = km
	goto cs
eu:
	e6 = *(*int64)(unsafe.Add(a, uint64(b)))
	s5 = 131
	if guarded && uint64(e6+bJ) >= m.MaxMem || !guarded && uint64(e6+bJ)|(m.MemSize.Load()-uint64(e6+bJ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e6+bJ))) = uint8(s5)
	kp = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bK = kp + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = bK
	if 32766 < uint64(kp) {
		fa = bK
		goto w
	}
	e7 = *(*int64)(unsafe.Add(a, uint64(b)))
	s6 = 80
	if guarded && uint64(e7+bK) >= m.MaxMem || !guarded && uint64(e7+bK)|(m.MemSize.Load()-uint64(e7+bK+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e7+bK))) = uint8(s6)
	kq = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bL = kq + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = bL
	if 32766 < uint64(kq) {
		fa = bL
		goto w
	}
	e8 = *(*int64)(unsafe.Add(a, uint64(b)))
	s7 = 4
	if guarded && uint64(e8+bL) >= m.MaxMem || !guarded && uint64(e8+bL)|(m.MemSize.Load()-uint64(e8+bL+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e8+bL))) = uint8(s7)
	kr = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bM = kr + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = bM
	if 32766 < uint64(kr) {
		fa = bM
		goto w
	}
	e9 = *(*int64)(unsafe.Add(a, uint64(b)))
	s8 = 64
	if guarded && uint64(e9+bM) >= m.MaxMem || !guarded && uint64(e9+bM)|(m.MemSize.Load()-uint64(e9+bM+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e9+bM))) = uint8(s8)
	pr = *(*int64)(unsafe.Add(a, uint64(b)+8))
	ks = pr + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = ks
	aG = ks
	goto cv
ct:
	e5 = *(*int64)(unsafe.Add(a, uint64(b)))
	s3 = in & 127
	if guarded && uint64(e5+S) >= m.MaxMem || !guarded && uint64(e5+S)|(m.MemSize.Load()-uint64(e5+S+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e5+S))) = uint8(s3)
	kn = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bJ = kn + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = bJ
	if uint64(kn) < 32767 {
		goto eu
	}
	ko = bJ
	goto cu
cw:
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[71]))) = 1
	goto cx
ad:
	te = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(te)
	T = kv
	goto cy
ev:
	fi = *(*int64)(unsafe.Add(a, uint64(b)))
	tn = 65
	if guarded && uint64(fi+bP) >= m.MaxMem || !guarded && uint64(fi+bP)|(m.MemSize.Load()-uint64(fi+bP+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fi+bP))) = uint8(tn)
	kE = *(*int64)(unsafe.Add(a, uint64(b)+8))
	V = kE + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = V
	hC = ct + y<<3
	if 32767 <= uint64(kE) {
		goto ew
	}
	fj = *(*int64)(unsafe.Add(a, uint64(b)))
	tp = 128
	if guarded && uint64(fj+V) >= m.MaxMem || !guarded && uint64(fj+V)|(m.MemSize.Load()-uint64(fj+V+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fj+V))) = uint8(tp)
	kF = *(*int64)(unsafe.Add(a, uint64(b)+8))
	cW = kF + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = cW
	if 32766 < uint64(kF) {
		goto D
	}
	fk = *(*int64)(unsafe.Add(a, uint64(b)))
	tq = 128
	if guarded && uint64(fk+cW) >= m.MaxMem || !guarded && uint64(fk+cW)|(m.MemSize.Load()-uint64(fk+cW+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fk+cW))) = uint8(tq)
	kG = *(*int64)(unsafe.Add(a, uint64(b)+8))
	cX = kG + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = cX
	if 32766 < uint64(kG) {
		goto D
	}
	fl = *(*int64)(unsafe.Add(a, uint64(b)))
	tr = 128
	if guarded && uint64(fl+cX) >= m.MaxMem || !guarded && uint64(fl+cX)|(m.MemSize.Load()-uint64(fl+cX+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fl+cX))) = uint8(tr)
	kH = *(*int64)(unsafe.Add(a, uint64(b)+8))
	cY = kH + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = cY
	if 32766 < uint64(kH) {
		goto D
	}
	fm = *(*int64)(unsafe.Add(a, uint64(b)))
	ts = 128
	if guarded && uint64(fm+cY) >= m.MaxMem || !guarded && uint64(fm+cY)|(m.MemSize.Load()-uint64(fm+cY+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fm+cY))) = uint8(ts)
	kI = *(*int64)(unsafe.Add(a, uint64(b)+8))
	cZ = kI + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = cZ
	if uint64(kI) < 32767 {
		goto ex
	}
D:
	tt = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(tt)
	c0 = V
	aJ = hC
	goto x
cE:
	fh = *(*int64)(unsafe.Add(a, uint64(b)))
	if guarded && uint64(fh+U) >= m.MaxMem || !guarded && uint64(fh+U)|(m.MemSize.Load()-uint64(fh+U+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fh+U))) = uint8(nz)
	kC = *(*int64)(unsafe.Add(a, uint64(b)+8))
	bP = kC + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = bP
	if uint64(kC) < 32767 {
		goto ev
	}
	kD = bP
	goto cF
cz:
	if 32767 < uint64(T) {
		cV = T
		goto m
	}
	fd = *(*int64)(unsafe.Add(a, uint64(b)))
	tg = 167
	if guarded && uint64(fd+T) >= m.MaxMem || !guarded && uint64(fd+T)|(m.MemSize.Load()-uint64(fd+T+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fd+T))) = uint8(tg)
	pt = *(*int64)(unsafe.Add(a, uint64(b)+8))
	kw = pt + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = kw
	aH = kw
	goto cA
cC:
	fg = *(*int64)(unsafe.Add(a, uint64(b)))
	tj = ny | 128
	if guarded && uint64(fg+aI) >= m.MaxMem || !guarded && uint64(fg+aI)|(m.MemSize.Load()-uint64(fg+aI+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fg+aI))) = uint8(tj)
	pu = *(*int64)(unsafe.Add(a, uint64(b)+8))
	kA = pu + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = kA
	U = kA
	goto cD
ew:
	to = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(to)
	c0 = V
	aJ = hC
	goto x
ex:
	fn = *(*int64)(unsafe.Add(a, uint64(b)))
	tu = 0
	if guarded && uint64(fn+cZ) >= m.MaxMem || !guarded && uint64(fn+cZ)|(m.MemSize.Load()-uint64(fn+cZ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fn+cZ))) = uint8(tu)
	pv = *(*int64)(unsafe.Add(a, uint64(b)+8))
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = pv + 1
	c0 = V
	aJ = hC
	goto x
cG:
	pw = *(*int64)(unsafe.Add(a, uint64(b)))
	v = pw + c0
	if !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+36)) >= 1<<48 {
		panic(oob{})
	}
	dx = *(*int32)(unsafe.Add(a, uint64(k)+32))
	gX = 128
	tw = dx | gX
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(v))) = uint8(tw)
	tx = dx >> 28 & 127
	if !guarded && uint64(v+4)|(m.MemSize.Load()-uint64(v+4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(v+4))) = uint8(tx)
	ty = int32(uint32(dx)>>21) | gX
	*(*uint8)(unsafe.Add(a, uint64(v+3))) = uint8(ty)
	tz = int32(uint32(dx)>>14) | gX
	*(*uint8)(unsafe.Add(a, uint64(v+2))) = uint8(tz)
	tA = int32(uint32(dx)>>7) | gX
	*(*uint8)(unsafe.Add(a, uint64(v+1))) = uint8(tA)
	goto cH
cI:
	fo = *(*int64)(unsafe.Add(a, uint64(b)))
	tB = 71
	if guarded && uint64(fo+bQ) >= m.MaxMem || !guarded && uint64(fo+bQ)|(m.MemSize.Load()-uint64(fo+bQ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fo+bQ))) = uint8(tB)
	px = *(*int64)(unsafe.Add(a, uint64(b)+8))
	kJ = px + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = kJ
	aK = kJ
	goto cJ
cK:
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[71]))) = 1
	goto cL
ae:
	tG = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(tG)
	W = kM
	goto cM
i:
	tN = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(tN)
	aN = c1
	goto cS
cN:
	if 32767 < uint64(W) {
		c1 = W
		goto i
	}
	fr = *(*int64)(unsafe.Add(a, uint64(b)))
	tI = 167
	if guarded && uint64(fr+W) >= m.MaxMem || !guarded && uint64(fr+W)|(m.MemSize.Load()-uint64(fr+W+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fr+W))) = uint8(tI)
	pA = *(*int64)(unsafe.Add(a, uint64(b)+8))
	kN = pA + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = kN
	aL = kN
	goto cO
cQ:
	fu = *(*int64)(unsafe.Add(a, uint64(b)))
	tL = nA | 128
	if guarded && uint64(fu+aM) >= m.MaxMem || !guarded && uint64(fu+aM)|(m.MemSize.Load()-uint64(fu+aM+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fu+aM))) = uint8(tL)
	pB = *(*int64)(unsafe.Add(a, uint64(b)+8))
	kR = pB + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = kR
	X = kR
	goto cR
cT:
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[71]))) = 10
	goto cU
af:
	tR = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(tR)
	aO = kW
	goto cV
cW:
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[71]))) = 1
	goto cX
ag:
	tV = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(tV)
	Y = kZ
	goto cY
h:
	t3 = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(t3)
	aR = bX
	goto c4
cZ:
	if 32767 < uint64(Y) {
		bX = Y
		goto h
	}
	fA = *(*int64)(unsafe.Add(a, uint64(b)))
	tX = 167
	if guarded && uint64(fA+Y) >= m.MaxMem || !guarded && uint64(fA+Y)|(m.MemSize.Load()-uint64(fA+Y+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fA+Y))) = uint8(tX)
	pF = *(*int64)(unsafe.Add(a, uint64(b)+8))
	k1 = pF + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = k1
	aP = k1
	goto c0
c2:
	fD = *(*int64)(unsafe.Add(a, uint64(b)))
	t0 = nC | 128
	if guarded && uint64(fD+aQ) >= m.MaxMem || !guarded && uint64(fD+aQ)|(m.MemSize.Load()-uint64(fD+aQ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fD+aQ))) = uint8(t0)
	pG = *(*int64)(unsafe.Add(a, uint64(b)+8))
	k5 = pG + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = k5
	Z = k5
	goto c3
c5:
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[71]))) = 10
	goto c6
ah:
	t7 = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(t7)
	aS = lb
	goto c7
c8:
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[71]))) = 1
	goto c9
ai:
	ub = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(ub)
	aT = le
	goto da
ey:
	fR = *(*int64)(unsafe.Add(a, uint64(b)))
	um = 114
	if guarded && uint64(fR+c5) >= m.MaxMem || !guarded && uint64(fR+c5)|(m.MemSize.Load()-uint64(fR+c5+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fR+c5))) = uint8(um)
	lp = *(*int64)(unsafe.Add(a, uint64(b)+8))
	c6 = lp + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = c6
	if 32766 < uint64(lp) {
		goto ak
	}
	fS = *(*int64)(unsafe.Add(a, uint64(b)))
	un = 4
	if guarded && uint64(fS+c6) >= m.MaxMem || !guarded && uint64(fS+c6)|(m.MemSize.Load()-uint64(fS+c6+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fS+c6))) = uint8(un)
	lq = *(*int64)(unsafe.Add(a, uint64(b)+8))
	c7 = lq + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = c7
	if 32766 < uint64(lq) {
		goto ak
	}
	fT = *(*int64)(unsafe.Add(a, uint64(b)))
	uo = 64
	if guarded && uint64(fT+c7) >= m.MaxMem || !guarded && uint64(fT+c7)|(m.MemSize.Load()-uint64(fT+c7+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fT+c7))) = uint8(uo)
	pM = *(*int64)(unsafe.Add(a, uint64(b)+8))
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = pM + 1
	goto dh
dg:
	fP = *(*int64)(unsafe.Add(a, uint64(b)))
	uj = 82
	if guarded && uint64(fP+c3) >= m.MaxMem || !guarded && uint64(fP+c3)|(m.MemSize.Load()-uint64(fP+c3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fP+c3))) = uint8(uj)
	ln = *(*int64)(unsafe.Add(a, uint64(b)+8))
	c4 = ln + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = c4
	if 32766 < uint64(ln) {
		goto aj
	}
	fQ = *(*int64)(unsafe.Add(a, uint64(b)))
	uk = 113
	if guarded && uint64(fQ+c4) >= m.MaxMem || !guarded && uint64(fQ+c4)|(m.MemSize.Load()-uint64(fQ+c4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fQ+c4))) = uint8(uk)
	lo = *(*int64)(unsafe.Add(a, uint64(b)+8))
	c5 = lo + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = c5
	if uint64(lo) < 32767 {
		goto ey
	}
	goto aj
db:
	if 32767 < uint64(aT) {
		goto j
	}
	fK = *(*int64)(unsafe.Add(a, uint64(b)))
	ud = 167
	if guarded && uint64(fK+aT) >= m.MaxMem || !guarded && uint64(fK+aT)|(m.MemSize.Load()-uint64(fK+aT+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fK+aT))) = uint8(ud)
	pK = *(*int64)(unsafe.Add(a, uint64(b)+8))
	lf = pK + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = lf
	b0 = lf
	goto dc
de:
	fN = *(*int64)(unsafe.Add(a, uint64(b)))
	ug = nE | 128
	if guarded && uint64(fN+aU) >= m.MaxMem || !guarded && uint64(fN+aU)|(m.MemSize.Load()-uint64(fN+aU+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fN+aU))) = uint8(ug)
	pL = *(*int64)(unsafe.Add(a, uint64(b)+8))
	lk = pL + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = lk
	aV = lk
	goto df
di:
	fU = *(*int64)(unsafe.Add(a, uint64(b)))
	ur = 12
	if guarded && uint64(fU+b1) >= m.MaxMem || !guarded && uint64(fU+b1)|(m.MemSize.Load()-uint64(fU+b1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fU+b1))) = uint8(ur)
	pO = *(*int64)(unsafe.Add(a, uint64(b)+8))
	lr = pO + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = lr
	c8 = lr
	goto dj
y:
	ux = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(ux)
	aY = hK
	goto dm
dk:
	if 32767 < uint64(c8) {
		hK = c8
		goto y
	}
	aW = c8
	hI = base.I64_extend_i32_u(gY)
	nG = gY
ez:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(aW) <= 32767 {
		goto eA
	}
	uv = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(uv)
	hJ = aW
eB:
	lt = int64(uint64(hI) >> 7)
	nH = base.I32_wrap_i64(lt)
	if base.B2i32(uint64(hI) < 16384) == 0 {
		aW = hJ
		hI = lt
		nG = nH
		goto ez
	}
	aX = hJ
	nI = nH
	goto dl
eA:
	fV = *(*int64)(unsafe.Add(a, uint64(b)))
	uu = nG | 128
	if guarded && uint64(fV+aW) >= m.MaxMem || !guarded && uint64(fV+aW)|(m.MemSize.Load()-uint64(fV+aW+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fV+aW))) = uint8(uu)
	pP = *(*int64)(unsafe.Add(a, uint64(b)+8))
	ls = pP + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = ls
	hJ = ls
	goto eB
dn:
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[71]))) = 11
	goto do
z:
	uD = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(uD)
	hM = hL
	goto dp
dq:
	nJ = io & 255
	goto dr
ds:
	f1 = *(*int64)(unsafe.Add(a, uint64(b)))
	uE = gZ | 128
	if guarded && uint64(f1+E) >= m.MaxMem || !guarded && uint64(f1+E)|(m.MemSize.Load()-uint64(f1+E+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(f1+E))) = uint8(uE)
	pS = *(*int64)(unsafe.Add(a, uint64(b)+8))
	lz = pS + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = lz
	f2 = lz
	goto dt
an:
	uI = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(uI)
	aZ = lC
	goto du
dv:
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[71]))) = 11
	goto dw
A:
	uN = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(uN)
	a0 = hO
	goto dx
dy:
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[71]))) = 3
	goto dz
eC:
	f9 = *(*int64)(unsafe.Add(a, uint64(b)))
	uS = 3
	if guarded && uint64(f9+b8) >= m.MaxMem || !guarded && uint64(f9+b8)|(m.MemSize.Load()-uint64(f9+b8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(f9+b8))) = uint8(uS)
	lI = *(*int64)(unsafe.Add(a, uint64(b)+8))
	b9 = lI + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = b9
	if guarded && uint64(C) >= m.MaxMem || !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+2)) >= 1<<48 {
		panic(oob{})
	}
	ir = int32(*(*uint16)(unsafe.Add(a, uint64(C))))
	lJ = base.I64_extend_i32_u(ir) & 65535
	if 32766 < uint64(lI) {
		lL = b9
		lM = lJ
		nL = ir
		goto dC
	}
	ga = *(*int64)(unsafe.Add(a, uint64(b)))
	uT = 66
	if guarded && uint64(ga+b9) >= m.MaxMem || !guarded && uint64(ga+b9)|(m.MemSize.Load()-uint64(ga+b9+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ga+b9))) = uint8(uT)
	pV = *(*int64)(unsafe.Add(a, uint64(b)+8))
	lK = pV + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = lK
	hP = lK
	lN = lJ
	dy = ir
	goto dD
dA:
	f8 = *(*int64)(unsafe.Add(a, uint64(b)))
	uQ = 32
	if guarded && uint64(f8+a0) >= m.MaxMem || !guarded && uint64(f8+a0)|(m.MemSize.Load()-uint64(f8+a0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(f8+a0))) = uint8(uQ)
	lG = *(*int64)(unsafe.Add(a, uint64(b)+8))
	b8 = lG + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = b8
	if uint64(lG) < 32767 {
		goto eC
	}
	lH = b8
	goto dB
dE:
	ab = hP
	gb = lN
	is = dy
ax:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(ab) < 32768 {
		goto eD
	}
	uW = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(uW)
	gd = ab
eE:
	hQ = int64(uint64(gb) >> 7)
	g1 = base.I32_wrap_i64(hQ)
	if 16383 < uint64(gb) {
		ab = gd
		gb = hQ
		is = g1
		goto ax
	}
	if g1&64 != 0 {
		ab = gd
		gb = hQ
		is = g1
		goto ax
	}
	a1 = gd
	nN = g1
	goto dF
eD:
	gc = *(*int64)(unsafe.Add(a, uint64(b)))
	uV = is | 128
	if guarded && uint64(gc+ab) >= m.MaxMem || !guarded && uint64(gc+ab)|(m.MemSize.Load()-uint64(gc+ab+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(gc+ab))) = uint8(uV)
	pW = *(*int64)(unsafe.Add(a, uint64(b)+8))
	lO = pW + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = lO
	gd = lO
	goto eE
ao:
	uZ = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(uZ)
	cb = lR
	goto dG
dH:
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[71]))) = 3
	goto dI
B:
	u4 = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(u4)
	goto dJ
dK:
	if !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+176)) >= 1<<48 {
		panic(oob{})
	}
	p1 = *(*int64)(unsafe.Add(a, uint64(u)+168))
	lU = p1&(hR-hS) + hS
	goto dL
c:
	F = hU
	it = 1
	goto ap
dQ:
	if O == 49 {
		goto e
	}
	if base.B2i32(O == 35)&u6 == 0 {
		goto c
	}
	goto e
dP:
	nQ = O - 27
	if 47 < uint32(nQ) {
		goto c
	}
	if int64(1)<<(uint(base.I64_extend_i32_u(nQ))%64)&175929913507841 != 0 {
		goto e
	}
	goto c
dO:
	if uint32(O-28) < 7 {
		goto e
	}
	if 41 < uint32(O) {
		goto c
	}
	if int64(1)<<(uint(cc)%64)&3573412790272 == 0 {
		goto c
	}
	goto e
dN:
	nP = O - 18
	if 55 < uint32(nP) {
		goto c
	}
	if int64(1)<<(uint(base.I64_extend_i32_u(nP))%64)&36028983566926335 == 0 {
		goto c
	}
	goto e
dS:
	switch iu - 5 {
	case 0, 1:
		goto eF
	case 2, 3:
	case 4:
		goto eG
	default:
		goto a
	case 8:
		goto eH
	}
E:
	vb = 1
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[93]))) = uint8(vb)
	goto a
eF:
	if 253 < uint32((ba-4)&255) {
		goto a
	}
	goto E
eH:
	if ba != 0 {
		goto E
	}
	goto a
eG:
	if uint32(ba) < 3 {
		goto E
	}
	goto a
ay:
	if guarded && uint64(t+5) >= m.MaxMem || !guarded && uint64(t+5)|(m.MemSize.Load()-uint64(t+5+1)) >= 1<<48 {
		panic(oob{})
	}
	vc = int32(*(*uint8)(unsafe.Add(a, uint64(t+5))))
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+1)) >= 1<<48 {
		panic(oob{})
	}
	vd = int32(*(*uint8)(unsafe.Add(a, uint64(t))))
	m.StepsLeft = c - 1
	Fn17775(m, r+4, t)
	a = m.M
	c = m.StepsLeft
	ve = int32(*(*uint8)(unsafe.Add(a, uint64(r)+13)))
	if ve&1 == 0 {
		t = t + 16
		ba = vc
		iu = vd
		gj = gj + 1
		goto dR
	}
	goto a
C:
	if uint64(F) <= uint64(gj) {
		goto a
	}
	goto ay
dU:
	if uint32(ba-5) < 4 {
		goto C
	}
	if ba != 0 {
		goto a
	}
	goto C
dT:
	if ba != 0 {
		goto a
	}
	if uint64(gj) < uint64(F) {
		goto ay
	}
	goto a
dV:
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[71]))) = 1
	goto dW
eI:
	gl = *(*int64)(unsafe.Add(a, uint64(b)))
	vk = 1
	if guarded && uint64(gl+ce) >= m.MaxMem || !guarded && uint64(gl+ce)|(m.MemSize.Load()-uint64(gl+ce+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(gl+ce))) = uint8(vk)
	lZ = *(*int64)(unsafe.Add(a, uint64(b)+8))
	cf = lZ + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = cf
	p6 = int64(*(*uint32)(unsafe.Add(a, uint64(as))))
	l5 = p6*56 + 674064
	if 32766 < uint64(lZ) {
		l7 = l5
		l8 = cf
		goto dZ
	}
	gm = *(*int64)(unsafe.Add(a, uint64(b)))
	vl = 66
	if guarded && uint64(gm+cf) >= m.MaxMem || !guarded && uint64(gm+cf)|(m.MemSize.Load()-uint64(gm+cf+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(gm+cf))) = uint8(vl)
	p7 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	l6 = p7 + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = l6
	hV = l5
	l9 = l6
	goto d0
dX:
	gk = *(*int64)(unsafe.Add(a, uint64(b)))
	vi = 32
	if guarded && uint64(gk+cd) >= m.MaxMem || !guarded && uint64(gk+cd)|(m.MemSize.Load()-uint64(gk+cd+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(gk+cd))) = uint8(vi)
	lX = *(*int64)(unsafe.Add(a, uint64(b)+8))
	ce = lX + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = ce
	if uint64(lX) < 32767 {
		goto eI
	}
	lY = ce
	goto dY
d1:
	gp = *(*int64)(unsafe.Add(a, uint64(b)))
	vn = iv | 128
	if guarded && uint64(gp+ac) >= m.MaxMem || !guarded && uint64(gp+ac)|(m.MemSize.Load()-uint64(gp+ac+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(gp+ac))) = uint8(vn)
	p8 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	ma = p8 + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = ma
	G = ma
	goto d2
as:
	vq = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(vq)
	a3 = md
	goto d3
d4:
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[71]))) = 9
	goto d5
at:
	vu = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(vu)
	de = mg
	goto d6
d7:
	mk = mi&4294967295 | int64(-9223372036854775807-1)
	goto d8
au:
	vx = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(vx)
	goto d9
ea:
	if guarded {
		if uint64(n)+8 >= m.MaxMem {
			panic(oob{})
		}
		if uint64(d)+16 >= m.MaxMem {
			panic(oob{})
		}
	}
	gw = mm
	hX = 0
	I = n
eJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gx = 8
	if !guarded && uint64(I+gx)|(m.MemSize.Load()-uint64(I+gx+8)) >= 1<<48 {
		panic(oob{})
	}
	qd = *(*int64)(unsafe.Add(a, uint64(I+gx)))
	if !guarded && uint64(d+16)|(m.MemSize.Load()-uint64(d+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+16))) = qd
	if guarded && uint64(I) >= m.MaxMem || !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+8)) >= 1<<48 {
		panic(oob{})
	}
	qe = *(*int64)(unsafe.Add(a, uint64(I)))
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = qe
	m.StepsLeft = c - 1
	Fn17781(m, b, d+gx, hX, gw, w, dz)
	a = m.M
	c = m.StepsLeft
	qf = int64(*(*uint8)(unsafe.Add(a, uint64(d)+12)))
	mn = gw + qf
	if gw < -9223372032559808512 {
		goto eK
	}
	hY = mn
eL:
	mo = hX + 1
	if F != mo {
		gw = hY
		hX = mo
		I = I + 16
		goto eJ
	}
	mp = hY
	goto eb
eK:
	hY = mn & -9223372032559808513
	goto eL
k:
	wi = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(wi)
	ah = b
	mW = u
	mX = f
	mY = ap
	ic = hk
	id = dt
	ie = d
	mZ = g
	m0 = q
	m1 = ct
	m2 = s
	m3 = cu
	m4 = dR
	m5 = aq
	m6 = ar
	goto ej
eM:
	m.StepsLeft = c - 1
	Fn17832(m, b, f, h5)
	a = m.M
	c = m.StepsLeft
	qy = *(*int64)(unsafe.Add(a, uint64(b)+8))
	ag = qy
	goto av
b:
	v1 = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[94]))) = uint8(v1)
	qt = m.G0
	i = qt - 16
	m.G0 = i
	og = int32(*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[95]))))
	oh = int32(*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[96]))))
	oi = int32(*(*uint16)(unsafe.Add(a, uint64(b)+uint64(_consts[97]))))
	oj = int32(*(*uint16)(unsafe.Add(a, uint64(b)+uint64(_consts[78]))))
	if oj != 0 {
		goto F
	}
	if oi != 0 {
		goto F
	}
	if oh&1 != 0 {
		goto F
	}
	if og&1 == 0 {
		goto az
	}
F:
	g8 = 0
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(i)+10)) = uint16(g8)
	*(*uint16)(unsafe.Add(a, uint64(i)+6)) = uint16(g8)
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(g8)
	ok = og & 1
	p = *(*int64)(unsafe.Add(a, uint64(b)+16))
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+9)) >= 1<<48 {
		panic(oob{})
	}
	v2 = int32(*(*uint8)(unsafe.Add(a, uint64(p)+8)))
	ol = ok & v2
	*(*uint8)(unsafe.Add(a, uint64(i)+2)) = uint8(ol)
	v3 = int32(*(*uint16)(unsafe.Add(a, uint64(p)+2)))
	v4 = int32(*(*uint16)(unsafe.Add(a, uint64(p))))
	v5 = (v3 | v4) & oj
	*(*uint16)(unsafe.Add(a, uint64(i)+4)) = uint16(v5)
	v6 = int32(*(*uint16)(unsafe.Add(a, uint64(p)+6)))
	v7 = int32(*(*uint16)(unsafe.Add(a, uint64(p)+4)))
	v8 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[98]))))
	if v8 != 0 {
		goto eN
	}
	om = g8
eO:
	*(*uint16)(unsafe.Add(a, uint64(i)+8)) = uint16(om)
	if !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+10)) >= 1<<48 {
		panic(oob{})
	}
	v9 = int32(*(*uint8)(unsafe.Add(a, uint64(p)+9)))
	if !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+11)) >= 1<<48 {
		panic(oob{})
	}
	wa = int32(*(*uint8)(unsafe.Add(a, uint64(p)+10)))
	on = (v9 | wa) & oh & 1
	*(*uint8)(unsafe.Add(a, uint64(i)+1)) = uint8(on)
	if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+14)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(i)+13)) = uint8(on)
	*(*uint8)(unsafe.Add(a, uint64(i)+12)) = uint8(ol)
	oo = 0
	if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+15)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(i)+14)) = uint8(oo)
	m.StepsLeft = c - 1
	Fn17804(m, b, i+4)
	a = m.M
	c = m.StepsLeft
	if ok == oo {
		goto az
	}
	wb = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[92]))) = uint8(wb)
az:
	m.StepsLeft = c - 1
	Fn17814(m, b)
	a = m.M
	c = m.StepsLeft
	m.G0 = i + 16
	cm = *(*int64)(unsafe.Add(a, uint64(b)+8))
	if uint64(cm) <= 32767 {
		goto eP
	}
	wd = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(wd)
	ds = cm
eQ:
	we = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[72])))
	g9 = we - 1
	if 128 <= uint32(g9) {
		goto eR
	}
	a8 = ds
	or = g9
eS:
	if 32767 < uint64(a8) {
		dt = a8
		goto k
	}
	gN = *(*int64)(unsafe.Add(a, uint64(b)))
	if guarded && uint64(gN+a8) >= m.MaxMem || !guarded && uint64(gN+a8)|(m.MemSize.Load()-uint64(gN+a8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(gN+a8))) = uint8(or)
	qw = *(*int64)(unsafe.Add(a, uint64(b)+8))
	mT = qw + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = mT
	ag = mT
	goto av
aA:
	n5 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[95]))))
	n6 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[96]))))
	n7 = int32(*(*uint16)(unsafe.Add(a, uint64(b)+uint64(_consts[97]))))
	n8 = int32(*(*uint16)(unsafe.Add(a, uint64(b)+uint64(_consts[78]))))
	if n8 != 0 {
		goto G
	}
	if n7&65535 != 0 {
		goto G
	}
	if n6&1 != 0 {
		goto G
	}
	if n5&1 == 0 {
		goto eT
	}
G:
	g7 = 0
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+172)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(d)+170)) = uint16(g7)
	*(*uint16)(unsafe.Add(a, uint64(d)+166)) = uint16(g7)
	*(*uint8)(unsafe.Add(a, uint64(d)+162)) = uint8(g7)
	n9 = n5 & 1
	o = *(*int64)(unsafe.Add(a, uint64(b)+16))
	if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+9)) >= 1<<48 {
		panic(oob{})
	}
	vJ = int32(*(*uint8)(unsafe.Add(a, uint64(o)+8)))
	oa = n9 & vJ
	*(*uint8)(unsafe.Add(a, uint64(d)+158)) = uint8(oa)
	vK = int32(*(*uint16)(unsafe.Add(a, uint64(o)+2)))
	vL = int32(*(*uint16)(unsafe.Add(a, uint64(o))))
	vM = (vK | vL) & n8
	*(*uint16)(unsafe.Add(a, uint64(d)+164)) = uint16(vM)
	vN = int32(*(*uint16)(unsafe.Add(a, uint64(o)+6)))
	vO = int32(*(*uint16)(unsafe.Add(a, uint64(o)+4)))
	vP = int32(*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[98]))))
	if vP != 0 {
		goto eU
	}
	ob = g7
eV:
	*(*uint16)(unsafe.Add(a, uint64(d)+168)) = uint16(ob)
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+10)) >= 1<<48 {
		panic(oob{})
	}
	vQ = int32(*(*uint8)(unsafe.Add(a, uint64(o)+9)))
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+11)) >= 1<<48 {
		panic(oob{})
	}
	vR = int32(*(*uint8)(unsafe.Add(a, uint64(o)+10)))
	oc = (vQ | vR) & n6 & 1
	*(*uint8)(unsafe.Add(a, uint64(d)+163)) = uint8(oc)
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+174)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d)+173)) = uint8(oc)
	*(*uint8)(unsafe.Add(a, uint64(d)+172)) = uint8(oa)
	vS = 0
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+175)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d)+174)) = uint8(vS)
	m.StepsLeft = c - 1
	Fn17804(m, b, d+164)
	a = m.M
	c = m.StepsLeft
	if n9 != 0 {
		goto eW
	}
eX:
	od = 0
	if guarded && uint64(s+4) >= m.MaxMem || !guarded && uint64(s+4)|(m.MemSize.Load()-uint64(s+4+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(s+4))) = uint16(od)
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(s))) = od
eT:
	vU = int32(*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[81]))))
	if vU == 0 {
		goto eY
	}
	vV = int32(*(*uint8)(unsafe.Add(a, uint64(q+2))))
	if guarded && uint64(d+166) >= m.MaxMem || !guarded && uint64(d+166)|(m.MemSize.Load()-uint64(d+166+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+166))) = uint8(vV)
	vW = int32(*(*uint16)(unsafe.Add(a, uint64(q))))
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+166)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(d)+164)) = uint16(vW)
	m.StepsLeft = c - 1
	Fn17929(m, b)
	a = m.M
	c = m.StepsLeft
	of = 15
	N = d + 164
eZ:
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[91]))) = uint8(of)
	dq = d + 160
	dr = 2
	if guarded && uint64(N+dr) >= m.MaxMem || !guarded && uint64(N+dr)|(m.MemSize.Load()-uint64(N+dr+1)) >= 1<<48 {
		panic(oob{})
	}
	vX = int32(*(*uint8)(unsafe.Add(a, uint64(N+dr))))
	if guarded && uint64(dq) >= m.MaxMem || !guarded && uint64(dq)|(m.MemSize.Load()-uint64(dq+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dq))) = uint8(vX)
	if guarded && uint64(N) >= m.MaxMem || !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+2)) >= 1<<48 {
		panic(oob{})
	}
	vY = int32(*(*uint16)(unsafe.Add(a, uint64(N))))
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+160)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(d)+158)) = uint16(vY)
	m.StepsLeft = c - 1
	Fn17953(m, b, f, d+24, mP)
	a = m.M
	c = m.StepsLeft
	vZ = int32(*(*uint8)(unsafe.Add(a, uint64(dq))))
	*(*uint8)(unsafe.Add(a, uint64(q+dr))) = uint8(vZ)
	v0 = int32(*(*uint16)(unsafe.Add(a, uint64(d)+158)))
	*(*uint16)(unsafe.Add(a, uint64(q))) = uint16(v0)
	goto b
e0:
	qq = *(*int64)(unsafe.Add(a, uint64(f)))
	dn = qq + 674064
	mK = 0
	if guarded {
		if uint64(g) >= m.MaxMem {
			panic(oob{})
		}
	}
	a5 = mK
	ck = mK
e1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !guarded && uint64(g+ck<<2)|(m.MemSize.Load()-uint64(g+ck<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	qr = int64(*(*uint32)(unsafe.Add(a, uint64(g+ck<<2))))
	a6 = dn + qr*56
	if guarded && uint64(a6) >= m.MaxMem || !guarded && uint64(a6)|(m.MemSize.Load()-uint64(a6+8)) >= 1<<48 {
		panic(oob{})
	}
	mL = *(*int64)(unsafe.Add(a, uint64(a6)))
	if uint64(mL&4095) < 7 {
		goto d
	}
	if !guarded && uint64(a6)|(m.MemSize.Load()-uint64(a6+24)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, uint64(a6)+16))
	if guarded && uint64(e-5) >= m.MaxMem || !guarded && uint64(e-5)|(m.MemSize.Load()-uint64(e-5+1)) >= 1<<48 {
		panic(oob{})
	}
	nV = int32(*(*uint8)(unsafe.Add(a, uint64(e-5))))
	ix = nV & 255
	if ix == 232 {
		goto d
	}
	if guarded && uint64(e-1) >= m.MaxMem || !guarded && uint64(e-1)|(m.MemSize.Load()-uint64(e-1+1)) >= 1<<48 {
		panic(oob{})
	}
	nW = int32(*(*uint8)(unsafe.Add(a, uint64(e-1))))
	if guarded && uint64(e-2) >= m.MaxMem || !guarded && uint64(e-2)|(m.MemSize.Load()-uint64(e-2+1)) >= 1<<48 {
		panic(oob{})
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint64(e-2))))
	nX = 255
	nY = iy & nX
	if nY != nX {
		goto e2
	}
	n1 = nW & 248
	if n1 == 208 {
		goto d
	}
	if base.B2i32(n1 == 16)&base.B2i32(nW&254 != 20) != 0 {
		goto d
	}
	if guarded && uint64(e-3) >= m.MaxMem || !guarded && uint64(e-3)|(m.MemSize.Load()-uint64(e-3+1)) >= 1<<48 {
		panic(oob{})
	}
	vF = int32(*(*uint8)(unsafe.Add(a, uint64(e-3))))
	g6 = vF
H:
	if guarded && uint64(e-4) >= m.MaxMem || !guarded && uint64(e-4)|(m.MemSize.Load()-uint64(e-4+1)) >= 1<<48 {
		panic(oob{})
	}
	vG = int32(*(*uint8)(unsafe.Add(a, uint64(e-4))))
	iA = 255
	if base.B2i32(vG&iA == iA)&base.B2i32(g6&iA == 84) != 0 {
		goto d
	}
	if guarded && uint64(e-6) >= m.MaxMem || !guarded && uint64(e-6)|(m.MemSize.Load()-uint64(e-6+1)) >= 1<<48 {
		panic(oob{})
	}
	vH = int32(*(*uint8)(unsafe.Add(a, uint64(e-6))))
	n2 = 255
	n3 = vH & n2
	if n3 != n2 {
		goto aB
	}
	if ix == 21 {
		goto d
	}
	if ix == 148 {
		goto aB
	}
	if nV&248 == 144 {
		goto d
	}
aB:
	if guarded && uint64(e-7) >= m.MaxMem || !guarded && uint64(e-7)|(m.MemSize.Load()-uint64(e-7+1)) >= 1<<48 {
		panic(oob{})
	}
	vI = int32(*(*uint8)(unsafe.Add(a, uint64(e-7))))
	if n3 != 148 {
		dp = a5
		goto aC
	}
	n4 = 255
	if vI&n4 != n4 {
		dp = a5
		goto aC
	}
d:
	if a5 == 0 {
		goto e3
	}
	L = cu + a5<<3
	h9 = a5
e4:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if guarded && uint64(L) >= m.MaxMem || !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+8)) >= 1<<48 {
		panic(oob{})
	}
	do = *(*int64)(unsafe.Add(a, uint64(L)))
	if guarded && uint64(g+do<<2) >= m.MaxMem || !guarded && uint64(g+do<<2)|(m.MemSize.Load()-uint64(g+do<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	gJ = int64(*(*uint32)(unsafe.Add(a, uint64(g+do<<2))))
	if guarded && uint64(dn+gJ*56) >= m.MaxMem || !guarded && uint64(dn+gJ*56)|(m.MemSize.Load()-uint64(dn+gJ*56+8)) >= 1<<48 {
		panic(oob{})
	}
	qs = *(*int64)(unsafe.Add(a, uint64(dn+gJ*56)))
	if uint64(qs) <= uint64(mL) {
		goto e5
	}
	gK = 8
	if !guarded && uint64(L+gK)|(m.MemSize.Load()-uint64(L+gK+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(L+gK))) = do
	mM = 0
	mN = h9 - 1
	if mN != mM {
		L = L - gK
		h9 = mN
		goto e4
	}
	cl = mM
aD:
	if guarded && uint64(d+24+cl<<3) >= m.MaxMem || !guarded && uint64(d+24+cl<<3)|(m.MemSize.Load()-uint64(d+24+cl<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+24+cl<<3))) = ck
	dp = a5 + 1
aC:
	mO = ck + 1
	if mO != gE {
		a5 = dp
		ck = mO
		goto e1
	}
	if dp == 0 {
		goto b
	}
	mP = dp
	goto aA
aE:
	if guarded {
		if uint64(g) >= m.MaxMem {
			panic(oob{})
		}
	}
	dm = g
	h8 = 0
e6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !guarded && uint64(dm)|(m.MemSize.Load()-uint64(dm+4)) >= 1<<48 {
		panic(oob{})
	}
	gI = int64(*(*uint32)(unsafe.Add(a, uint64(dm))))
	if guarded && uint64(dl+674064+gI*56) >= m.MaxMem || !guarded && uint64(dl+674064+gI*56)|(m.MemSize.Load()-uint64(dl+674064+gI*56+8)) >= 1<<48 {
		panic(oob{})
	}
	qp = *(*int64)(unsafe.Add(a, uint64(dl+674064+gI*56)))
	if mv != qp {
		goto e7
	}
	m.StepsLeft = c - 1
	Fn17951(m, b, f, h8)
	a = m.M
	c = m.StepsLeft
	goto b
e8:
	m.StepsLeft = c - 1
	Fn17951(m, b, f, h2)
	a = m.M
	c = m.StepsLeft
	mH = *(*int64)(unsafe.Add(a, uint64(f)+8))
	if mH == 0 {
		goto b
	}
	qo = *(*int64)(unsafe.Add(a, uint64(f)))
	mI = mH
	dl = qo
	goto aE
e9:
	gE = *(*int64)(unsafe.Add(a, uint64(f)+8))
	if gE == 0 {
		goto b
	}
	if iw == 32 {
		goto e0
	}
	J = 0
	h6 = cu
fa:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	mD = 0
	if J == mD {
		cj = mD
		goto aF
	}
	ql = *(*int64)(unsafe.Add(a, uint64(f)))
	af = ql + 674064
	if guarded && uint64(g+J<<2) >= m.MaxMem || !guarded && uint64(g+J<<2)|(m.MemSize.Load()-uint64(g+J<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	gF = int64(*(*uint32)(unsafe.Add(a, uint64(g+J<<2))))
	if guarded && uint64(af+gF*56) >= m.MaxMem || !guarded && uint64(af+gF*56)|(m.MemSize.Load()-uint64(af+gF*56+8)) >= 1<<48 {
		panic(oob{})
	}
	qm = *(*int64)(unsafe.Add(a, uint64(af+gF*56)))
	K = h6
	h7 = J
fb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if guarded && uint64(K) >= m.MaxMem || !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+8)) >= 1<<48 {
		panic(oob{})
	}
	dk = *(*int64)(unsafe.Add(a, uint64(K)))
	if guarded && uint64(g+dk<<2) >= m.MaxMem || !guarded && uint64(g+dk<<2)|(m.MemSize.Load()-uint64(g+dk<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	gG = int64(*(*uint32)(unsafe.Add(a, uint64(g+dk<<2))))
	if guarded && uint64(af+gG*56) >= m.MaxMem || !guarded && uint64(af+gG*56)|(m.MemSize.Load()-uint64(af+gG*56+8)) >= 1<<48 {
		panic(oob{})
	}
	qn = *(*int64)(unsafe.Add(a, uint64(af+gG*56)))
	if uint64(qn) <= uint64(qm) {
		goto fc
	}
	gH = 8
	if !guarded && uint64(K+gH)|(m.MemSize.Load()-uint64(K+gH+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(K+gH))) = dk
	mE = 0
	mF = h7 - 1
	if mF != mE {
		K = K - gH
		h7 = mF
		goto fb
	}
	cj = mE
aF:
	if guarded && uint64(d+24+cj<<3) >= m.MaxMem || !guarded && uint64(d+24+cj<<3)|(m.MemSize.Load()-uint64(d+24+cj<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+24+cj<<3))) = J
	mG = J + 1
	if mG != gE {
		J = mG
		h6 = h6 + 8
		goto fa
	}
	mP = gE
	goto aA
fd:
	mA = *(*int64)(unsafe.Add(a, uint64(f)+8))
	if mA == 0 {
		goto b
	}
	qj = *(*int64)(unsafe.Add(a, uint64(w)))
	if qj < -9223372032559808512 {
		goto fe
	}
	mB = gy
ff:
	gC = *(*int64)(unsafe.Add(a, uint64(f)))
	if guarded {
		if uint64(g) >= m.MaxMem {
			panic(oob{})
		}
	}
	dj = g
	h5 = 0
fg:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !guarded && uint64(dj)|(m.MemSize.Load()-uint64(dj+4)) >= 1<<48 {
		panic(oob{})
	}
	gD = int64(*(*uint32)(unsafe.Add(a, uint64(dj))))
	if guarded && uint64(gC+674064+gD*56) >= m.MaxMem || !guarded && uint64(gC+674064+gD*56)|(m.MemSize.Load()-uint64(gC+674064+gD*56+8)) >= 1<<48 {
		panic(oob{})
	}
	qk = *(*int64)(unsafe.Add(a, uint64(gC+674064+gD*56)))
	if qk == mB {
		goto eM
	}
	mC = h5 + 1
	if mA != mC {
		dj = dj + 4
		h5 = mC
		goto fg
	}
	goto b
ec:
	ae = n + a2<<4
	if guarded && uint64(ae-16) >= m.MaxMem || !guarded && uint64(ae-16)|(m.MemSize.Load()-uint64(ae-16+1)) >= 1<<48 {
		panic(oob{})
	}
	iw = int32(*(*uint8)(unsafe.Add(a, uint64(ae-16))))
	if 41 < uint32(iw) {
		goto b
	}
	mq = base.I64_extend_i32_u(iw)
	mr = int64(1) << (uint(mq) % 64)
	if mr&3328599654400 != 0 {
		goto e9
	}
	if guarded && uint64(ae-8) >= m.MaxMem || !guarded && uint64(ae-8)|(m.MemSize.Load()-uint64(ae-8+8)) >= 1<<48 {
		panic(oob{})
	}
	gy = *(*int64)(unsafe.Add(a, uint64(ae-8)))
	if mr&278099132416 != 0 {
		goto fd
	}
	if mq != 28 {
		goto b
	}
	hZ = *(*int64)(unsafe.Add(a, uint64(f)+8))
	if hZ == 0 {
		goto b
	}
	h0 = *(*int64)(unsafe.Add(a, uint64(w)))
	vz = base.B2i32(h0 < -9223372032559808512)
	if h0 < -9223372032559808512 {
		goto fh
	}
	ms = gy
fi:
	h1 = *(*int64)(unsafe.Add(a, uint64(w)+24))
	mt = h1 & 4294967295
	if h1 < -9223372032559808512 {
		goto fj
	}
	mu = h1
fk:
	if h0 < -9223372032559808512 {
		goto fl
	}
	mv = mu
fm:
	dg = *(*int64)(unsafe.Add(a, uint64(f)))
	if guarded {
		if uint64(g) >= m.MaxMem {
			panic(oob{})
		}
	}
	dh = g
	h2 = 0
fn:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !guarded && uint64(dh)|(m.MemSize.Load()-uint64(dh+4)) >= 1<<48 {
		panic(oob{})
	}
	gz = int64(*(*uint32)(unsafe.Add(a, uint64(dh))))
	if guarded && uint64(dg+674064+gz*56) >= m.MaxMem || !guarded && uint64(dg+674064+gz*56)|(m.MemSize.Load()-uint64(dg+674064+gz*56+8)) >= 1<<48 {
		panic(oob{})
	}
	qg = *(*int64)(unsafe.Add(a, uint64(dg+674064+gz*56)))
	if qg == ms {
		goto e8
	}
	mw = h2 + 1
	if hZ != mw {
		dh = dh + 4
		h2 = mw
		goto fn
	}
	mI = hZ
	dl = dg
	goto aE
fh:
	ms = gy&4294967295 | int64(-9223372036854775807-1)
	goto fi
fj:
	mu = mt
	goto fk
fl:
	mv = mt | int64(-9223372036854775807-1)
	goto fm
ed:
	gA = *(*int64)(unsafe.Add(a, uint64(b)))
	vA = 12
	if guarded && uint64(gA+ci) >= m.MaxMem || !guarded && uint64(gA+ci)|(m.MemSize.Load()-uint64(gA+ci+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(gA+ci))) = uint8(vA)
	qh = *(*int64)(unsafe.Add(a, uint64(b)+8))
	mx = qh + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = mx
	di = mx
	goto ee
eh:
	gB = *(*int64)(unsafe.Add(a, uint64(b)))
	vD = nT | 128
	if guarded && uint64(gB+a4) >= m.MaxMem || !guarded && uint64(gB+a4)|(m.MemSize.Load()-uint64(gB+a4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(gB+a4))) = uint8(vD)
	qi = *(*int64)(unsafe.Add(a, uint64(b)+8))
	my = qi + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = my
	h4 = my
	goto ei
fe:
	mB = gy&4294967295 | int64(-9223372036854775807-1)
	goto ff
fc:
	cj = h7
	goto aF
e7:
	mJ = h8 + 1
	if mI != mJ {
		dm = dm + 4
		h8 = mJ
		goto e6
	}
	goto b
e2:
	if guarded && uint64(e-3) >= m.MaxMem || !guarded && uint64(e-3)|(m.MemSize.Load()-uint64(e-3+1)) >= 1<<48 {
		panic(oob{})
	}
	nZ = int32(*(*uint8)(unsafe.Add(a, uint64(e-3))))
	n0 = 255
	if nZ&n0 != n0 {
		g6 = nZ
		goto H
	}
	if nY == 20 {
		goto d
	}
	iz = 255
	if iy&iz == 84 {
		g6 = iz
		goto H
	}
	if iy&248 != 80 {
		g6 = iz
		goto H
	}
	goto d
e3:
	cl = 0
	goto aD
e5:
	cl = h9
	goto aD
eU:
	ob = (vN | vO) & n7
	goto eV
eW:
	vT = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[92]))) = uint8(vT)
	goto eX
eY:
	m.StepsLeft = c - 1
	Fn17814(m, b)
	a = m.M
	c = m.StepsLeft
	oe = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[99]))) = uint8(oe)
	of = oe
	N = q
	goto eZ
eN:
	om = oi & (v6 | v7)
	goto eO
eP:
	gL = *(*int64)(unsafe.Add(a, uint64(b)))
	wc = 12
	if guarded && uint64(gL+cm) >= m.MaxMem || !guarded && uint64(gL+cm)|(m.MemSize.Load()-uint64(gL+cm+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(gL+cm))) = uint8(wc)
	qu = *(*int64)(unsafe.Add(a, uint64(b)+8))
	mQ = qu + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = mQ
	ds = mQ
	goto eQ
eR:
	if 32767 < uint64(ds) {
		dt = ds
		goto k
	}
	a7 = ds
	ia = base.I64_extend_i32_u(g9)
	op = g9
fo:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(a7) <= 32767 {
		goto fp
	}
	wg = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[74]))) = uint8(wg)
	ib = a7
fq:
	mS = int64(uint64(ia) >> 7)
	oq = base.I32_wrap_i64(mS)
	if base.B2i32(uint64(ia) < 16384) == 0 {
		a7 = ib
		ia = mS
		op = oq
		goto fo
	}
	a8 = ib
	or = oq
	goto eS
fp:
	gM = *(*int64)(unsafe.Add(a, uint64(b)))
	wf = op | 128
	if guarded && uint64(gM+a7) >= m.MaxMem || !guarded && uint64(gM+a7)|(m.MemSize.Load()-uint64(gM+a7+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(gM+a7))) = uint8(wf)
	qv = *(*int64)(unsafe.Add(a, uint64(b)+8))
	mR = qv + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = mR
	ib = mR
	goto fq
a7:
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	gQ = *(*int64)(unsafe.Add(a, uint64(j)))
	wk = 11
	if guarded && uint64(gQ+cn) >= m.MaxMem || !guarded && uint64(gQ+cn)|(m.MemSize.Load()-uint64(gQ+cn+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(gQ+cn))) = uint8(wk)
	if !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+16)) >= 1<<48 {
		panic(oob{})
	}
	qA = *(*int64)(unsafe.Add(a, uint64(j)+8))
	*(*int64)(unsafe.Add(a, uint64(j)+8)) = qA + 1
	goto a8
}
func Fn17852(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var d, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9, la, lb int32
	var lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr int32
	var ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH int32
	var lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, gM, lU, gN, lV int32
	var cq, gO, lW, gP, lX, lY, lZ, l4, l5, l6, l7, l8, l9, ma, mb, mc int32
	var md, me, mf, mg, mh, gQ, mi, mj, mk, ml, mm, mn, mo, gR, mp, mq int32
	var mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB, mC, mD, mE, mF, mG int32
	var mH, mI, mJ, mK, cK, mL, mM, mN, cL, mO, gS, mP, mQ, mR, mS, mT int32
	var mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, m8, m9 int32
	var na, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np int32
	var nq, nr, ns, nt, nu, nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF int32
	var nG, nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU, nV int32
	var nW, nX, nY, nZ, n0, n1, n2, n3, n4, n5, n6, n7, n8, n9, oa, ob int32
	var oc, od, oe, of, og, oh, oi, oj, ok, gT, ol, om, on, oo, op, oq int32
	var or, os, ot, ou, ov, ow, ox, oy, gU, oz, oA, oB, f3, gV, f4, oC int32
	var oD, cM, gW, oE, oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ int32
	var oR, oS, oT, oU, oV, oW, oX, oY, f5, gX, f6, cN, gY, oZ, o0, cO int32
	var f7, f8, o1, o2, o3, o4, o5, o6, o7, o8, o9, pa, pb, gZ, pc, g0 int32
	var pd, cr, g1, pe, g2, pf, pg, ph, pi, pj, pk, pl, pm, pn, po, pp int32
	var pq, pr, ps, pt, pu, pv, pw, px, py, pz, pA, pB, pC, pD, pE, pF int32
	var pG, pH, pI, pJ, pK, pL, pM, pN, pO, pP, pQ, pR, pS, pT, pU, pV int32
	var pW, pX, pY, pZ, p0, p1, p2, p3, p4, p5, p6, p7, p8, p9, qa, qb int32
	var qc, qd, qe, qf, qg, qh, qi, qj, qk, ql, qm, qn int32
	var cP, qo, f9, g3, ab, cQ, g4, ac, cR, qp, g5, g6, t, cS, g7, ad int64
	var cT, qq, g8, ae, cU, g9, af, cV, ha, ag, ga, cW, hb, ah, cX, hc int64
	var ai, cY, qr, hd, gb, u, cZ, he, aj, c0, qs, hf, hg, k, c1, hh int64
	var ak, c2, hi, al, c3, qt, hj, gc, l, c4, hk, am, c5, qu, hl, hm int64
	var v, c6, hn, an, ho, c7, hp, ao, c8, hq, ap, gd, c9, hr, aq, da int64
	var hs, ar, db, qv, ht, ge, hu, hv, n, dc, hw, as, dd, hx, at, gf int64
	var de, hy, au, df, hz, av, dg, qw, hA, gg, w, dh, hB, aw, di, qx int64
	var hC, hD, o, dj, hE, ax, hF, dk, hG, ay, dl, qy, hH, hI, p, dm int64
	var qz, hJ, x, dn, hK, az, do, qA, hL, gh, y, dp, hM, aA, hN, dq int64
	var hO, aB, dr, hP, aC, gi, ds, hQ, aD, dt, hR, aE, du, qB, hS, gj int64
	var z, dv, hT, aF, dw, qC, hU, hV, f, dx, hW, aG, dy, qD, hX, hY int64
	var A, dz, hZ, aH, dA, h0, aI, dB, qE, h1, gk, B, dC, h2, aJ, dD int64
	var qF, h3, h4, g, dE, h5, aK, gl, h6, aL, dF, h7, aM, dG, qG, h8 int64
	var dH, h9, aN, dI, ia, aO, gm, dJ, ib, aP, dK, ic, gn, gp, id, aQ int64
	var C, cs, dL, ie, aR, dM, ig, gq, gr, ct, dN, ih, aS, dO, ii, aT int64
	var dP, qH, ij, dQ, D, dR, ik, aU, il, dS, im, aV, in, dT, io, aW int64
	var gs, ip, aX, dU, iq, aY, dV, qI, ir, is, aZ, E, b, dW, it, a0 int64
	var dX, iu, a1, dY, iv, a2, dZ, iw, a3, d0, ix, a4, d1, qJ, iy, a5 int64
	var F, d2, iz, a6, iA, d3, iB, a7, d4, iC, a8, d5, iD, a9, d6, iE int64
	var ba, d7, iF, bb, d8, qK, iG, bc, G, d9, iH, bd, ea, qL, iI, iJ int64
	var be, eb, iK, cu, ec, qM, bf, ed, iL, bg, ee, iM, bh, ef, qN, iN int64
	var gt, H, eg, iO, bi, eh, iP, gu, bj, ei, iQ, bk, iR, ej, iS, bl int64
	var ek, iT, bm, el, iU, gv, I, cv, em, iV, bn, iW, en, iX, bo, iY int64
	var eo, iZ, bp, i0, ep, i1, bq, eq, qO, i2, i3, J, er, i4, br, es int64
	var qP, i5, i6, K, et, i7, bs, eu, qQ, i8, i9, L, ev, ja, bt, ew int64
	var qR, jb, jc, ex, jd, bu, ey, qS, je, jf, N, ez, jg, bv, jh, eA int64
	var ji, bw, eB, jj, bx, gw, eC, jk, by, eD, jl, bz, eE, qT, jm, gx int64
	var O, eF, jn, bA, eG, qU, jo, jp, P, eH, jq, bB, eI, qV, jr, js int64
	var Q, eJ, jt, bC, eK, ju, bD, eL, qW, jv, gy, R, eM, jw, bE, jx int64
	var eN, jy, bF, eO, jz, bG, eP, qX, jA, gz, S, eQ, jB, bH, jC, eR int64
	var jD, bI, eS, jE, bJ, gA, eT, jF, bK, jG, eU, jH, bL, jI, eV, qY int64
	var jJ, jK, jL, gB, eW, q, eX, eY, qZ, jM, eZ, gC, T, e0, jN, bM int64
	var e1, q0, jO, jP, U, e2, jQ, bN, e3, jR, bO, gD, e4, jS, bP, e5 int64
	var jT, bQ, e6, q1, jU, gE, V, e7, jV, bR, e8, q2, jW, jX, bS, e9 int64
	var jY, cw, fa, q3, gF, bT, fb, q4, jZ, gG, j, gH, cx, fc, q5, j0 int64
	var fd, W, fe, j1, cy, ff, q6, bU, fg, j2, bV, fh, q7, j3, j4, i int64
	var fi, j5, bW, j6, fj, j7, bX, fk, q8, j8, j9, r, fl, q9, ka, X int64
	var fm, kb, bY, fn, ra, kc, gI, Y, fo, kd, bZ, ke, fp, kf, b0, fq int64
	var kg, b1, gJ, fr, kh, b2, fs, ki, b3, ft, rb, kj, gK, Z, fu, kk int64
	var b4, fv, rc, kl, km, s, fw, kn, b5, ko, fx, kp, b6, kq, fy, kr int64
	var b7, fz, ks, b8, fA, kt, b9, fB, ku, ca, fC, rd, kv, kw, cb, kx int64
	var cc, aa, c, fD, ky, cd, fE, kz, ce, fF, re, kA, gL, h, rf, fG int64
	var kB, cz, fH, kC, cA, fI, kD, cB, fJ, kE, cC, fK, kF, cD, fL, rg int64
	var fM, kG, cf, kH, fN, kI, cg, fO, kJ, ch, fP, kK, ci, fQ, kL, cj int64
	var fR, kM, ck, fS, rh, kN, cl, cm, fT, kO, cE, fU, kP, cF, fV, kQ int64
	var cG, fW, kR, cH, fX, kS, cI, fY, kT, cJ, fZ, ri, cn, f0, kU, co int64
	var f1, rj, kV, kW, cp, f2, rk int64
	d = l2
	if d&255 == 64 {
		goto at
	}
	cP = 31
au:
	if guarded && uint64(l3) >= m.MaxMem || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+9)) >= 1<<48 {
		panic(oob{})
	}
	kX = int32(*(*uint8)(unsafe.Add(a, uint64(l3)+8)))
	if kX != 0 {
		goto av
	}
	m.StepsLeft = e - 1
	Fn17814(m, l0)
	a = m.M
	e = m.StepsLeft
	kY = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[93]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+uint64(_consts[91]))) = uint16(kY)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[75]))) >= 1<<48 {
		panic(oob{})
	}
	kZ = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if uint32(kZ) < 35 {
		goto aw
	}
ax:
	ae = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if 32768 <= uint64(ae) {
		goto ay
	}
	cU = *(*int64)(unsafe.Add(a, uint64(l0)))
	k8 = 32
	if guarded && uint64(cU+ae) >= m.MaxMem || !guarded && uint64(cU+ae)|(m.MemSize.Load()-uint64(cU+ae+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cU+ae))) = uint8(k8)
	g9 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	af = g9 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = af
	if 32767 <= uint64(g9) {
		ga = af
		goto t
	}
	cV = *(*int64)(unsafe.Add(a, uint64(l0)))
	k9 = 35
	if guarded && uint64(cV+af) >= m.MaxMem || !guarded && uint64(cV+af)|(m.MemSize.Load()-uint64(cV+af+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cV+af))) = uint8(k9)
	ha = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ag = ha + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ag
	if uint64(ha) < 32767 {
		goto az
	}
	ga = ag
t:
	la = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(la)
	gb = ga
u:
	ld = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(ld)
	u = gb
aA:
	le = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if uint32(le) < 15 {
		goto aB
	}
aC:
	if 32767 < uint64(u) {
		hg = u
		goto v
	}
	cZ = *(*int64)(unsafe.Add(a, uint64(l0)))
	lf = 34
	if guarded && uint64(cZ+u) >= m.MaxMem || !guarded && uint64(cZ+u)|(m.MemSize.Load()-uint64(cZ+u+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cZ+u))) = uint8(lf)
	he = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aj = he + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aj
	if 32766 < uint64(he) {
		hg = aj
		goto v
	}
	c0 = *(*int64)(unsafe.Add(a, uint64(l0)))
	lg = 15
	if guarded && uint64(c0+aj) >= m.MaxMem || !guarded && uint64(c0+aj)|(m.MemSize.Load()-uint64(c0+aj+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c0+aj))) = uint8(lg)
	qs = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hf = qs + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hf
	k = hf
aD:
	if 32 <= uint32(d&255) {
		l = k
		goto w
	}
	if 32768 <= uint64(k) {
		goto aE
	}
	c1 = *(*int64)(unsafe.Add(a, uint64(l0)))
	lj = 66
	if guarded && uint64(c1+k) >= m.MaxMem || !guarded && uint64(c1+k)|(m.MemSize.Load()-uint64(c1+k+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c1+k))) = uint8(lj)
	hh = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ak = hh + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ak
	if 32766 < uint64(hh) {
		gc = ak
		goto i
	}
	c2 = *(*int64)(unsafe.Add(a, uint64(l0)))
	lk = d + 1
	if guarded && uint64(c2+ak) >= m.MaxMem || !guarded && uint64(c2+ak)|(m.MemSize.Load()-uint64(c2+ak+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c2+ak))) = uint8(lk)
	hi = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	al = hi + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = al
	if 32766 < uint64(hi) {
		gc = al
		goto i
	}
	c3 = *(*int64)(unsafe.Add(a, uint64(l0)))
	ll = 130
	if guarded && uint64(c3+al) >= m.MaxMem || !guarded && uint64(c3+al)|(m.MemSize.Load()-uint64(c3+al+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c3+al))) = uint8(ll)
	qt = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hj = qt + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hj
	l = hj
w:
	ln = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if uint32(ln) < 14 {
		goto aF
	}
aG:
	if 32767 < uint64(l) {
		hm = l
		goto x
	}
	c4 = *(*int64)(unsafe.Add(a, uint64(l0)))
	lo = 33
	if guarded && uint64(c4+l) >= m.MaxMem || !guarded && uint64(c4+l)|(m.MemSize.Load()-uint64(c4+l+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c4+l))) = uint8(lo)
	hk = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	am = hk + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = am
	if 32766 < uint64(hk) {
		hm = am
		goto x
	}
	c5 = *(*int64)(unsafe.Add(a, uint64(l0)))
	lp = 14
	if guarded && uint64(c5+am) >= m.MaxMem || !guarded && uint64(c5+am)|(m.MemSize.Load()-uint64(c5+am+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c5+am))) = uint8(lp)
	qu = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hl = qu + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hl
	v = hl
aH:
	lr = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if uint32(lr) < 15 {
		goto aI
	}
aJ:
	if uint64(v) <= 32767 {
		goto aK
	}
	ho = v
aL:
	lt = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(lt)
	gd = ho
y:
	lw = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(lw)
	ge = gd
z:
	lA = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(lA)
	hu = ge
aM:
	lB = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[72])))
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[72]))) = lB + 1
	n = hu
A:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[75]))) >= 1<<48 {
		panic(oob{})
	}
	lD = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if uint32(lD) < 12 {
		goto aN
	}
aO:
	if 32768 <= uint64(n) {
		goto aP
	}
	dc = *(*int64)(unsafe.Add(a, uint64(l0)))
	lF = 32
	if guarded && uint64(dc+n) >= m.MaxMem || !guarded && uint64(dc+n)|(m.MemSize.Load()-uint64(dc+n+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dc+n))) = uint8(lF)
	hw = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	as = hw + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = as
	if 32767 <= uint64(hw) {
		gf = as
		goto B
	}
	dd = *(*int64)(unsafe.Add(a, uint64(l0)))
	lG = 12
	if guarded && uint64(dd+as) >= m.MaxMem || !guarded && uint64(dd+as)|(m.MemSize.Load()-uint64(dd+as+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dd+as))) = uint8(lG)
	hx = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	at = hx + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = at
	if uint64(hx) < 32767 {
		goto aQ
	}
	gf = at
B:
	lH = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(lH)
	gg = gf
C:
	lL = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(lL)
	w = gg
aR:
	lM = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if uint32(lM) < 13 {
		goto aS
	}
aT:
	if 32767 < uint64(w) {
		hD = w
		goto D
	}
	dh = *(*int64)(unsafe.Add(a, uint64(l0)))
	lN = 33
	if guarded && uint64(dh+w) >= m.MaxMem || !guarded && uint64(dh+w)|(m.MemSize.Load()-uint64(dh+w+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dh+w))) = uint8(lN)
	hB = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aw = hB + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aw
	if 32766 < uint64(hB) {
		hD = aw
		goto D
	}
	di = *(*int64)(unsafe.Add(a, uint64(l0)))
	lO = 13
	if guarded && uint64(di+aw) >= m.MaxMem || !guarded && uint64(di+aw)|(m.MemSize.Load()-uint64(di+aw+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(di+aw))) = uint8(lO)
	qx = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hC = qx + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hC
	o = hC
aU:
	if l1&1 == 0 {
		f = o
		goto E
	}
	lQ = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if uint32(lQ) < 51 {
		goto aV
	}
aW:
	if 32768 <= uint64(o) {
		goto aX
	}
	dj = *(*int64)(unsafe.Add(a, uint64(l0)))
	lS = 32
	if guarded && uint64(dj+o) >= m.MaxMem || !guarded && uint64(dj+o)|(m.MemSize.Load()-uint64(dj+o+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dj+o))) = uint8(lS)
	hE = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ax = hE + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ax
	if uint64(hE) < 32767 {
		goto aY
	}
	hF = ax
aZ:
	hI = hF
	gN = d - 1
a0:
	lV = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(lV)
	p = hI
	cq = gN
a1:
	if 64 <= uint32(cq&255) {
		goto a2
	}
	x = p
	gP = cq
a3:
	if 32768 <= uint64(x) {
		gh = x
		goto j
	}
	dn = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(dn+x) >= m.MaxMem || !guarded && uint64(dn+x)|(m.MemSize.Load()-uint64(dn+x+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dn+x))) = uint8(gP)
	hK = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	az = hK + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = az
	if 32766 < uint64(hK) {
		gh = az
		goto j
	}
	do = *(*int64)(unsafe.Add(a, uint64(l0)))
	lX = 136
	if guarded && uint64(do+az) >= m.MaxMem || !guarded && uint64(do+az)|(m.MemSize.Load()-uint64(do+az+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(do+az))) = uint8(lX)
	qA = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hL = qA + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hL
	y = hL
a4:
	l4 = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if uint32(l4) < 13 {
		goto a5
	}
a6:
	if uint64(y) <= 32767 {
		goto a7
	}
	hN = y
a8:
	l6 = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(l6)
	gi = hN
F:
	l9 = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(l9)
	gj = gi
G:
	md = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(md)
	z = gj
a9:
	me = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if uint32(me) < 18 {
		goto ba
	}
bb:
	if 32767 < uint64(z) {
		hV = z
		goto H
	}
	dv = *(*int64)(unsafe.Add(a, uint64(l0)))
	mf = 33
	if guarded && uint64(dv+z) >= m.MaxMem || !guarded && uint64(dv+z)|(m.MemSize.Load()-uint64(dv+z+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dv+z))) = uint8(mf)
	hT = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aF = hT + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aF
	if 32766 < uint64(hT) {
		hV = aF
		goto H
	}
	dw = *(*int64)(unsafe.Add(a, uint64(l0)))
	mg = 18
	if guarded && uint64(dw+aF) >= m.MaxMem || !guarded && uint64(dw+aF)|(m.MemSize.Load()-uint64(dw+aF+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dw+aF))) = uint8(mg)
	qC = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hU = qC + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hU
	f = hU
E:
	gQ = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if uint32(d&255) < 33 {
		goto bc
	}
	if uint32(gQ) < 51 {
		goto bd
	}
be:
	if 32767 < uint64(f) {
		hY = f
		goto I
	}
	dx = *(*int64)(unsafe.Add(a, uint64(l0)))
	mi = 32
	if guarded && uint64(dx+f) >= m.MaxMem || !guarded && uint64(dx+f)|(m.MemSize.Load()-uint64(dx+f+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dx+f))) = uint8(mi)
	hW = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aG = hW + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aG
	if 32766 < uint64(hW) {
		hY = aG
		goto I
	}
	dy = *(*int64)(unsafe.Add(a, uint64(l0)))
	mj = 51
	if guarded && uint64(dy+aG) >= m.MaxMem || !guarded && uint64(dy+aG)|(m.MemSize.Load()-uint64(dy+aG+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dy+aG))) = uint8(mj)
	qD = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hX = qD + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hX
	A = hX
bf:
	ml = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if uint32(ml) < 14 {
		goto bg
	}
bh:
	if 32768 <= uint64(A) {
		goto bi
	}
	dz = *(*int64)(unsafe.Add(a, uint64(l0)))
	mn = 32
	if guarded && uint64(dz+A) >= m.MaxMem || !guarded && uint64(dz+A)|(m.MemSize.Load()-uint64(dz+A+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dz+A))) = uint8(mn)
	hZ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aH = hZ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aH
	if 32767 <= uint64(hZ) {
		gk = aH
		goto k
	}
	dA = *(*int64)(unsafe.Add(a, uint64(l0)))
	mo = 14
	if guarded && uint64(dA+aH) >= m.MaxMem || !guarded && uint64(dA+aH)|(m.MemSize.Load()-uint64(dA+aH+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dA+aH))) = uint8(mo)
	h0 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aI = h0 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aI
	if 32766 < uint64(h0) {
		gk = aI
		goto k
	}
	dB = *(*int64)(unsafe.Add(a, uint64(l0)))
	if l1&1 != 0 {
		goto bj
	}
	gR = -122
bk:
	if guarded && uint64(dB+aI) >= m.MaxMem || !guarded && uint64(dB+aI)|(m.MemSize.Load()-uint64(dB+aI+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dB+aI))) = uint8(gR)
	qE = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	h1 = qE + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = h1
	B = h1
bl:
	mq = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if uint32(mq) < 13 {
		goto bm
	}
bn:
	if 32767 < uint64(B) {
		h4 = B
		goto J
	}
	dC = *(*int64)(unsafe.Add(a, uint64(l0)))
	mr = 32
	if guarded && uint64(dC+B) >= m.MaxMem || !guarded && uint64(dC+B)|(m.MemSize.Load()-uint64(dC+B+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dC+B))) = uint8(mr)
	h2 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aJ = h2 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aJ
	if 32766 < uint64(h2) {
		h4 = aJ
		goto J
	}
	dD = *(*int64)(unsafe.Add(a, uint64(l0)))
	ms = 13
	if guarded && uint64(dD+aJ) >= m.MaxMem || !guarded && uint64(dD+aJ)|(m.MemSize.Load()-uint64(dD+aJ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dD+aJ))) = uint8(ms)
	qF = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	h3 = qF + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = h3
	g = h3
bo:
	if l1&1 == 0 {
		goto bp
	}
	if 32768 <= uint64(g) {
		goto bq
	}
	dE = *(*int64)(unsafe.Add(a, uint64(l0)))
	mw = 66
	if guarded && uint64(dE+g) >= m.MaxMem || !guarded && uint64(dE+g)|(m.MemSize.Load()-uint64(dE+g+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dE+g))) = uint8(mw)
	h5 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aK = h5 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aK
	gl = l0 + 4660
	if uint64(h5) < 32767 {
		goto br
	}
	h6 = aK
	aL = gl
bs:
	mx = 0
	if guarded && uint64(aL) >= m.MaxMem || !guarded && uint64(aL)|(m.MemSize.Load()-uint64(aL+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aL))) = uint8(mx)
	id = h6
	aQ = aL
bt:
	mG = 0
	if guarded && uint64(aQ) >= m.MaxMem || !guarded && uint64(aQ)|(m.MemSize.Load()-uint64(aQ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aQ))) = uint8(mG)
	C = id
	cs = aQ
bu:
	mH = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if uint32(mH) < 14 {
		goto bv
	}
bw:
	if 32767 < uint64(C) {
		gr = C
		goto l
	}
	dL = *(*int64)(unsafe.Add(a, uint64(l0)))
	mI = 32
	if guarded && uint64(dL+C) >= m.MaxMem || !guarded && uint64(dL+C)|(m.MemSize.Load()-uint64(dL+C+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dL+C))) = uint8(mI)
	ie = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aR = ie + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aR
	if 32767 <= uint64(ie) {
		gr = aR
		goto l
	}
	dM = *(*int64)(unsafe.Add(a, uint64(l0)))
	mJ = 14
	if guarded && uint64(dM+aR) >= m.MaxMem || !guarded && uint64(dM+aR)|(m.MemSize.Load()-uint64(dM+aR+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dM+aR))) = uint8(mJ)
	ig = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	gq = ig + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = gq
	if 32767 <= uint64(ig) {
		gr = gq
		goto l
	}
	ct = gq
	cK = 134
bx:
	dN = *(*int64)(unsafe.Add(a, uint64(l0)))
	mL = 125
	if guarded && uint64(dN+ct) >= m.MaxMem || !guarded && uint64(dN+ct)|(m.MemSize.Load()-uint64(dN+ct+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dN+ct))) = uint8(mL)
	ih = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aS = ih + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aS
	if 32766 < uint64(ih) {
		dQ = aS
		cL = cK
		goto g
	}
	dO = *(*int64)(unsafe.Add(a, uint64(l0)))
	mM = 134
	if guarded && uint64(dO+aS) >= m.MaxMem || !guarded && uint64(dO+aS)|(m.MemSize.Load()-uint64(dO+aS+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dO+aS))) = uint8(mM)
	ii = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aT = ii + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aT
	if 32766 < uint64(ii) {
		dQ = aT
		cL = cK
		goto g
	}
	dP = *(*int64)(unsafe.Add(a, uint64(l0)))
	mN = 132
	if guarded && uint64(dP+aT) >= m.MaxMem || !guarded && uint64(dP+aT)|(m.MemSize.Load()-uint64(dP+aT+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dP+aT))) = uint8(mN)
	qH = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ij = qH + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ij
	D = ij
	gS = cK
by:
	mP = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if uint32(mP) < 51 {
		goto bz
	}
bA:
	if uint64(D) <= 32767 {
		goto bB
	}
	il = D
bC:
	mR = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(mR)
	in = il
bD:
	ip = in
	aX = l0 + 4660
bE:
	mU = 0
	if guarded && uint64(aX) >= m.MaxMem || !guarded && uint64(aX)|(m.MemSize.Load()-uint64(aX+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aX))) = uint8(mU)
	is = ip
	aZ = aX
bF:
	mX = 0
	if guarded && uint64(aZ) >= m.MaxMem || !guarded && uint64(aZ)|(m.MemSize.Load()-uint64(aZ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aZ))) = uint8(mX)
	E = is
	b = aZ
bG:
	mY = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if uint32(mY) < 14 {
		goto bH
	}
bI:
	if 32768 <= uint64(E) {
		goto bJ
	}
	dW = *(*int64)(unsafe.Add(a, uint64(l0)))
	m0 = 32
	if guarded && uint64(dW+E) >= m.MaxMem || !guarded && uint64(dW+E)|(m.MemSize.Load()-uint64(dW+E+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dW+E))) = uint8(m0)
	it = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a0 = it + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a0
	if 32767 <= uint64(it) {
		a5 = a0
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint64(l0)))
	m1 = 14
	if guarded && uint64(dX+a0) >= m.MaxMem || !guarded && uint64(dX+a0)|(m.MemSize.Load()-uint64(dX+a0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dX+a0))) = uint8(m1)
	iu = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a1 = iu + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a1
	if 32766 < uint64(iu) {
		a5 = a1
		goto a
	}
	dY = *(*int64)(unsafe.Add(a, uint64(l0)))
	m2 = 125
	if guarded && uint64(dY+a1) >= m.MaxMem || !guarded && uint64(dY+a1)|(m.MemSize.Load()-uint64(dY+a1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dY+a1))) = uint8(m2)
	iv = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a2 = iv + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a2
	if 32766 < uint64(iv) {
		a5 = a2
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(dZ+a2) >= m.MaxMem || !guarded && uint64(dZ+a2)|(m.MemSize.Load()-uint64(dZ+a2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dZ+a2))) = uint8(gS)
	iw = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a3 = iw + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a3
	if 32766 < uint64(iw) {
		a5 = a3
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint64(l0)))
	m3 = 66
	if guarded && uint64(d0+a3) >= m.MaxMem || !guarded && uint64(d0+a3)|(m.MemSize.Load()-uint64(d0+a3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d0+a3))) = uint8(m3)
	ix = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a4 = ix + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a4
	if 32766 < uint64(ix) {
		a5 = a4
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint64(l0)))
	m4 = 0
	if guarded && uint64(d1+a4) >= m.MaxMem || !guarded && uint64(d1+a4)|(m.MemSize.Load()-uint64(d1+a4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d1+a4))) = uint8(m4)
	qJ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	iy = qJ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = iy
	F = iy
bK:
	m6 = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if uint32(m6) < 14 {
		goto bL
	}
bM:
	if uint64(F) <= 32767 {
		goto bN
	}
	iA = F
bO:
	m8 = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(m8)
	bc = iA
d:
	nf = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(nf)
	G = bc
bP:
	ng = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if uint32(ng) < 17 {
		goto bQ
	}
bR:
	if 32767 < uint64(G) {
		iJ = G
		goto K
	}
	d9 = *(*int64)(unsafe.Add(a, uint64(l0)))
	nh = 33
	if guarded && uint64(d9+G) >= m.MaxMem || !guarded && uint64(d9+G)|(m.MemSize.Load()-uint64(d9+G+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d9+G))) = uint8(nh)
	iH = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bd = iH + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bd
	if 32766 < uint64(iH) {
		iJ = bd
		goto K
	}
	ea = *(*int64)(unsafe.Add(a, uint64(l0)))
	ni = 17
	if guarded && uint64(ea+bd) >= m.MaxMem || !guarded && uint64(ea+bd)|(m.MemSize.Load()-uint64(ea+bd+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ea+bd))) = uint8(ni)
	qL = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	iI = qL + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = iI
	be = iI
bS:
	nk = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if uint32(nk) < 51 {
		goto bT
	}
bU:
	if 32767 < uint64(be) {
		goto L
	}
	eb = *(*int64)(unsafe.Add(a, uint64(l0)))
	nl = 32
	if guarded && uint64(eb+be) >= m.MaxMem || !guarded && uint64(eb+be)|(m.MemSize.Load()-uint64(eb+be+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eb+be))) = uint8(nl)
	iK = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cu = iK + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cu
	if 32766 < uint64(iK) {
		goto L
	}
	ec = *(*int64)(unsafe.Add(a, uint64(l0)))
	nm = 51
	if guarded && uint64(ec+cu) >= m.MaxMem || !guarded && uint64(ec+cu)|(m.MemSize.Load()-uint64(ec+cu+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ec+cu))) = uint8(nm)
	qM = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = qM + 1
bV:
	if l1&1 != 0 {
		goto bW
	}
	bf = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if 32767 < uint64(bf) {
		gt = bf
		goto m
	}
	ed = *(*int64)(unsafe.Add(a, uint64(l0)))
	np = 66
	if guarded && uint64(ed+bf) >= m.MaxMem || !guarded && uint64(ed+bf)|(m.MemSize.Load()-uint64(ed+bf+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ed+bf))) = uint8(np)
	iL = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bg = iL + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bg
	if 32767 <= uint64(iL) {
		gt = bg
		goto m
	}
	ee = *(*int64)(unsafe.Add(a, uint64(l0)))
	nq = 192
	if guarded && uint64(ee+bg) >= m.MaxMem || !guarded && uint64(ee+bg)|(m.MemSize.Load()-uint64(ee+bg+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ee+bg))) = uint8(nq)
	iM = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bh = iM + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bh
	if 32767 <= uint64(iM) {
		gt = bh
		goto m
	}
	ef = *(*int64)(unsafe.Add(a, uint64(l0)))
	nr = 0
	if guarded && uint64(ef+bh) >= m.MaxMem || !guarded && uint64(ef+bh)|(m.MemSize.Load()-uint64(ef+bh+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ef+bh))) = uint8(nr)
	qN = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	iN = qN + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = iN
	H = iN
bX:
	nt = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if uint32(nt) < 14 {
		goto bY
	}
bZ:
	if 32767 < uint64(H) {
		I = H
		goto b
	}
	eg = *(*int64)(unsafe.Add(a, uint64(l0)))
	nu = 32
	if guarded && uint64(eg+H) >= m.MaxMem || !guarded && uint64(eg+H)|(m.MemSize.Load()-uint64(eg+H+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eg+H))) = uint8(nu)
	iO = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bi = iO + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bi
	if 32767 <= uint64(iO) {
		I = bi
		goto b
	}
	eh = *(*int64)(unsafe.Add(a, uint64(l0)))
	nv = 14
	if guarded && uint64(eh+bi) >= m.MaxMem || !guarded && uint64(eh+bi)|(m.MemSize.Load()-uint64(eh+bi+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eh+bi))) = uint8(nv)
	iP = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	gu = iP + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = gu
	if uint64(iP) < 32767 {
		cv = gu
		goto M
	}
	I = gu
b:
	nB = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(nB)
	iW = I
b0:
	nD = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(nD)
	iY = iW
b1:
	nF = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(nF)
	i0 = iY
b2:
	nH = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(nH)
	i3 = i0
b3:
	nK = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(nK)
	J = i3
b4:
	nL = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if uint32(nL) < 57 {
		goto b5
	}
b6:
	if 32767 < uint64(J) {
		i6 = J
		goto N
	}
	er = *(*int64)(unsafe.Add(a, uint64(l0)))
	nM = 33
	if guarded && uint64(er+J) >= m.MaxMem || !guarded && uint64(er+J)|(m.MemSize.Load()-uint64(er+J+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(er+J))) = uint8(nM)
	i4 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	br = i4 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = br
	if 32766 < uint64(i4) {
		i6 = br
		goto N
	}
	es = *(*int64)(unsafe.Add(a, uint64(l0)))
	nN = 57
	if guarded && uint64(es+br) >= m.MaxMem || !guarded && uint64(es+br)|(m.MemSize.Load()-uint64(es+br+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(es+br))) = uint8(nN)
	qP = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	i5 = qP + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = i5
	K = i5
b7:
	nP = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if uint32(nP) < 17 {
		goto b8
	}
b9:
	if 32767 < uint64(K) {
		i9 = K
		goto O
	}
	et = *(*int64)(unsafe.Add(a, uint64(l0)))
	nQ = 32
	if guarded && uint64(et+K) >= m.MaxMem || !guarded && uint64(et+K)|(m.MemSize.Load()-uint64(et+K+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(et+K))) = uint8(nQ)
	i7 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bs = i7 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bs
	if 32766 < uint64(i7) {
		i9 = bs
		goto O
	}
	eu = *(*int64)(unsafe.Add(a, uint64(l0)))
	nR = 17
	if guarded && uint64(eu+bs) >= m.MaxMem || !guarded && uint64(eu+bs)|(m.MemSize.Load()-uint64(eu+bs+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eu+bs))) = uint8(nR)
	qQ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	i8 = qQ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = i8
	L = i8
ca:
	nT = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if uint32(nT) < 51 {
		goto cb
	}
cc:
	if 32767 < uint64(L) {
		jc = L
		goto P
	}
	ev = *(*int64)(unsafe.Add(a, uint64(l0)))
	nU = 33
	if guarded && uint64(ev+L) >= m.MaxMem || !guarded && uint64(ev+L)|(m.MemSize.Load()-uint64(ev+L+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ev+L))) = uint8(nU)
	ja = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bt = ja + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bt
	if 32766 < uint64(ja) {
		jc = bt
		goto P
	}
	ew = *(*int64)(unsafe.Add(a, uint64(l0)))
	nV = 51
	if guarded && uint64(ew+bt) >= m.MaxMem || !guarded && uint64(ew+bt)|(m.MemSize.Load()-uint64(ew+bt+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ew+bt))) = uint8(nV)
	qR = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jb = qR + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jb
	i = jb
n:
	if l1&1 != 0 {
		s = i
		goto Q
	}
	o8 = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if uint32(o8) < 51 {
		goto cd
	}
ce:
	if 32768 <= uint64(i) {
		goto cf
	}
	fi = *(*int64)(unsafe.Add(a, uint64(l0)))
	pa = 32
	if guarded && uint64(fi+i) >= m.MaxMem || !guarded && uint64(fi+i)|(m.MemSize.Load()-uint64(fi+i+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fi+i))) = uint8(pa)
	j5 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bW = j5 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bW
	if uint64(j5) < 32767 {
		goto cg
	}
	j6 = bW
ch:
	j9 = j6
	g0 = d - 1
ci:
	pd = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(pd)
	r = j9
	cr = g0
cj:
	if 64 <= uint32(cr&255) {
		goto ck
	}
	X = r
	g2 = cr
cl:
	if 32768 <= uint64(X) {
		gI = X
		goto o
	}
	fm = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(fm+X) >= m.MaxMem || !guarded && uint64(fm+X)|(m.MemSize.Load()-uint64(fm+X+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fm+X))) = uint8(g2)
	kb = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bY = kb + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bY
	if 32766 < uint64(kb) {
		gI = bY
		goto o
	}
	fn = *(*int64)(unsafe.Add(a, uint64(l0)))
	pf = 136
	if guarded && uint64(fn+bY) >= m.MaxMem || !guarded && uint64(fn+bY)|(m.MemSize.Load()-uint64(fn+bY+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fn+bY))) = uint8(pf)
	ra = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	kc = ra + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = kc
	Y = kc
cm:
	pi = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if uint32(pi) < 57 {
		goto cn
	}
co:
	if uint64(Y) <= 32767 {
		goto cp
	}
	ke = Y
cq:
	pk = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(pk)
	gJ = ke
R:
	pn = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(pn)
	gK = gJ
S:
	pr = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(pr)
	Z = gK
cr:
	ps = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if uint32(ps) < 18 {
		goto cs
	}
ct:
	if 32767 < uint64(Z) {
		km = Z
		goto T
	}
	fu = *(*int64)(unsafe.Add(a, uint64(l0)))
	pt = 33
	if guarded && uint64(fu+Z) >= m.MaxMem || !guarded && uint64(fu+Z)|(m.MemSize.Load()-uint64(fu+Z+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fu+Z))) = uint8(pt)
	kk = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	b4 = kk + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = b4
	if 32766 < uint64(kk) {
		km = b4
		goto T
	}
	fv = *(*int64)(unsafe.Add(a, uint64(l0)))
	pu = 18
	if guarded && uint64(fv+b4) >= m.MaxMem || !guarded && uint64(fv+b4)|(m.MemSize.Load()-uint64(fv+b4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fv+b4))) = uint8(pu)
	rc = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	kl = rc + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = kl
	s = kl
Q:
	pw = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if uint32(pw) < 12 {
		goto cu
	}
cv:
	if uint64(s) <= 32767 {
		goto cw
	}
	ko = s
cx:
	py = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(py)
	kq = ko
cy:
	ks = kq
	b8 = l0 + 4660
cz:
	pB = 0
	if guarded && uint64(b8) >= m.MaxMem || !guarded && uint64(b8)|(m.MemSize.Load()-uint64(b8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b8))) = uint8(pB)
	kw = ks
	cb = b8
cA:
	pF = 0
	if guarded && uint64(cb) >= m.MaxMem || !guarded && uint64(cb)|(m.MemSize.Load()-uint64(cb+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cb))) = uint8(pF)
	kx = kw
	cc = cb
cB:
	pG = 0
	if guarded && uint64(cc) >= m.MaxMem || !guarded && uint64(cc)|(m.MemSize.Load()-uint64(cc+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cc))) = uint8(pG)
	aa = kx
	c = cc
cC:
	pH = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if uint32(pH) < 57 {
		goto cD
	}
cE:
	if 32767 < uint64(aa) {
		gL = aa
		goto p
	}
	fD = *(*int64)(unsafe.Add(a, uint64(l0)))
	pI = 32
	if guarded && uint64(fD+aa) >= m.MaxMem || !guarded && uint64(fD+aa)|(m.MemSize.Load()-uint64(fD+aa+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fD+aa))) = uint8(pI)
	ky = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cd = ky + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cd
	if 32767 <= uint64(ky) {
		gL = cd
		goto p
	}
	fE = *(*int64)(unsafe.Add(a, uint64(l0)))
	pJ = 57
	if guarded && uint64(fE+cd) >= m.MaxMem || !guarded && uint64(fE+cd)|(m.MemSize.Load()-uint64(fE+cd+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fE+cd))) = uint8(pJ)
	kz = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ce = kz + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ce
	if 32766 < uint64(kz) {
		gL = ce
		goto p
	}
	fF = *(*int64)(unsafe.Add(a, uint64(l0)))
	pK = 132
	if guarded && uint64(fF+ce) >= m.MaxMem || !guarded && uint64(fF+ce)|(m.MemSize.Load()-uint64(fF+ce+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fF+ce))) = uint8(pK)
	re = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	kA = re + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = kA
	h = kA
cF:
	pM = int32(*(*uint8)(unsafe.Add(a, uint64(l3)+8)))
	if pM != 0 {
		goto cG
	}
	pP = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if 18 <= uint32(pP) {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 18
cH:
	if uint64(h) <= 32767 {
		goto cI
	}
	kH = h
cJ:
	pY = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(pY)
	cl = kH
e:
	p5 = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(p5)
	cm = cl
cK:
	p6 = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if uint32(p6) < 15 {
		goto cL
	}
cM:
	if uint64(cm) <= 32767 {
		goto cN
	}
cO:
	p8 = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(p8)
f:
	qf = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(qf)
h:
	qg = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if uint32(qg) < 12 {
		goto cP
	}
cQ:
	cn = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if 32767 < uint64(cn) {
		kW = cn
		goto U
	}
	f0 = *(*int64)(unsafe.Add(a, uint64(l0)))
	qh = 33
	if guarded && uint64(f0+cn) >= m.MaxMem || !guarded && uint64(f0+cn)|(m.MemSize.Load()-uint64(f0+cn+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(f0+cn))) = uint8(qh)
	kU = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	co = kU + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = co
	if 32766 < uint64(kU) {
		kW = co
		goto U
	}
	f1 = *(*int64)(unsafe.Add(a, uint64(l0)))
	qi = 12
	if guarded && uint64(f1+co) >= m.MaxMem || !guarded && uint64(f1+co)|(m.MemSize.Load()-uint64(f1+co+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(f1+co))) = uint8(qi)
	rj = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	kV = rj + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = kV
	cp = kV
cR:
	qk = int32(*(*uint8)(unsafe.Add(a, uint64(l3)+8)))
	if qk != 0 {
		goto V
	}
	if uint64(cp) <= 32767 {
		goto cS
	}
	qm = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(qm)
cT:
	qn = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[72])))
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[72]))) = qn - 1
V:
	m.StepsLeft = e
	return
at:
	cP = 63
	goto au
W:
	lC = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(lC)
	n = hv
	goto A
X:
	ab = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if 32767 < uint64(ab) {
		g6 = ab
		goto Y
	}
	cQ = *(*int64)(unsafe.Add(a, uint64(l0)))
	k2 = 66
	if guarded && uint64(cQ+ab) >= m.MaxMem || !guarded && uint64(cQ+ab)|(m.MemSize.Load()-uint64(cQ+ab+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cQ+ab))) = uint8(k2)
	g4 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ac = g4 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ac
	if 32766 < uint64(g4) {
		g6 = ac
		goto Y
	}
	cR = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(cR+ac) >= m.MaxMem || !guarded && uint64(cR+ac)|(m.MemSize.Load()-uint64(cR+ac+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cR+ac))) = uint8(g3)
	qp = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	g5 = qp + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = g5
	t = g5
cU:
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[75]))) >= 1<<48 {
		panic(oob{})
	}
	k4 = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if uint32(k4) < 14 {
		goto cV
	}
cW:
	if 32767 < uint64(t) {
		hv = t
		goto W
	}
	cS = *(*int64)(unsafe.Add(a, uint64(l0)))
	k5 = 33
	if guarded && uint64(cS+t) >= m.MaxMem || !guarded && uint64(cS+t)|(m.MemSize.Load()-uint64(cS+t+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cS+t))) = uint8(k5)
	g7 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ad = g7 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ad
	if 32766 < uint64(g7) {
		hv = ad
		goto W
	}
	cT = *(*int64)(unsafe.Add(a, uint64(l0)))
	k6 = 14
	if guarded && uint64(cT+ad) >= m.MaxMem || !guarded && uint64(cT+ad)|(m.MemSize.Load()-uint64(cT+ad+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cT+ad))) = uint8(k6)
	qq = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	g8 = qq + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = g8
	n = g8
	goto A
aw:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 35
	goto ax
cX:
	m.StepsLeft = e - 1
	Fn17814(m, l0)
	a = m.M
	e = m.StepsLeft
	k0 = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[93]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+uint64(_consts[91]))) = uint16(k0)
	if 32 <= uint32(d&255) {
		g3 = f9
		goto X
	}
	k1 = base.I32_rem_u_s(base.I32_wrap_i64(f9), (d+1)&255)
	g3 = base.I64_extend_i32_u(k1)
	goto X
av:
	qo = *(*int64)(unsafe.Add(a, uint64(l3)))
	f9 = qo & cP
	if f9 != 0 {
		goto cX
	}
	goto V
Y:
	k3 = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(k3)
	t = g6
	goto cU
cV:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 14
	goto cW
az:
	cW = *(*int64)(unsafe.Add(a, uint64(l0)))
	lb = 66
	if guarded && uint64(cW+ag) >= m.MaxMem || !guarded && uint64(cW+ag)|(m.MemSize.Load()-uint64(cW+ag+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cW+ag))) = uint8(lb)
	hb = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ah = hb + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ah
	if 32766 < uint64(hb) {
		gb = ah
		goto u
	}
	cX = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(cX+ah) >= m.MaxMem || !guarded && uint64(cX+ah)|(m.MemSize.Load()-uint64(cX+ah+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cX+ah))) = uint8(cP)
	hc = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ai = hc + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ai
	if 32766 < uint64(hc) {
		gb = ai
		goto u
	}
	cY = *(*int64)(unsafe.Add(a, uint64(l0)))
	lc = 131
	if guarded && uint64(cY+ai) >= m.MaxMem || !guarded && uint64(cY+ai)|(m.MemSize.Load()-uint64(cY+ai+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cY+ai))) = uint8(lc)
	qr = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hd = qr + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hd
	u = hd
	goto aA
ay:
	k7 = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(k7)
	ga = ae
	goto t
aB:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 15
	goto aC
v:
	lh = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(lh)
	k = hg
	goto aD
i:
	lm = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(lm)
	l = gc
	goto w
aE:
	li = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(li)
	gc = k
	goto i
aF:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 14
	goto aG
x:
	lq = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(lq)
	v = hm
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 15
	goto aJ
cY:
	c9 = *(*int64)(unsafe.Add(a, uint64(l0)))
	lx = 69
	if guarded && uint64(c9+ap) >= m.MaxMem || !guarded && uint64(c9+ap)|(m.MemSize.Load()-uint64(c9+ap+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c9+ap))) = uint8(lx)
	hr = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aq = hr + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aq
	if 32766 < uint64(hr) {
		ge = aq
		goto z
	}
	da = *(*int64)(unsafe.Add(a, uint64(l0)))
	ly = 4
	if guarded && uint64(da+aq) >= m.MaxMem || !guarded && uint64(da+aq)|(m.MemSize.Load()-uint64(da+aq+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(da+aq))) = uint8(ly)
	hs = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ar = hs + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ar
	if 32766 < uint64(hs) {
		ge = ar
		goto z
	}
	db = *(*int64)(unsafe.Add(a, uint64(l0)))
	lz = 64
	if guarded && uint64(db+ar) >= m.MaxMem || !guarded && uint64(db+ar)|(m.MemSize.Load()-uint64(db+ar+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(db+ar))) = uint8(lz)
	qv = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ht = qv + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ht
	hu = ht
	goto aM
cZ:
	c7 = *(*int64)(unsafe.Add(a, uint64(l0)))
	lu = 15
	if guarded && uint64(c7+an) >= m.MaxMem || !guarded && uint64(c7+an)|(m.MemSize.Load()-uint64(c7+an+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c7+an))) = uint8(lu)
	hp = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ao = hp + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ao
	if 32766 < uint64(hp) {
		gd = ao
		goto y
	}
	c8 = *(*int64)(unsafe.Add(a, uint64(l0)))
	lv = 80
	if guarded && uint64(c8+ao) >= m.MaxMem || !guarded && uint64(c8+ao)|(m.MemSize.Load()-uint64(c8+ao+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c8+ao))) = uint8(lv)
	hq = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ap = hq + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ap
	if uint64(hq) < 32767 {
		goto cY
	}
	gd = ap
	goto y
aK:
	c6 = *(*int64)(unsafe.Add(a, uint64(l0)))
	ls = 32
	if guarded && uint64(c6+v) >= m.MaxMem || !guarded && uint64(c6+v)|(m.MemSize.Load()-uint64(c6+v+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c6+v))) = uint8(ls)
	hn = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	an = hn + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = an
	if uint64(hn) < 32767 {
		goto cZ
	}
	ho = an
	goto aL
aN:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 12
	goto aO
aQ:
	de = *(*int64)(unsafe.Add(a, uint64(l0)))
	lI = 66
	if guarded && uint64(de+at) >= m.MaxMem || !guarded && uint64(de+at)|(m.MemSize.Load()-uint64(de+at+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(de+at))) = uint8(lI)
	hy = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	au = hy + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = au
	if 32766 < uint64(hy) {
		gg = au
		goto C
	}
	df = *(*int64)(unsafe.Add(a, uint64(l0)))
	lJ = 1
	if guarded && uint64(df+au) >= m.MaxMem || !guarded && uint64(df+au)|(m.MemSize.Load()-uint64(df+au+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(df+au))) = uint8(lJ)
	hz = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	av = hz + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = av
	if 32766 < uint64(hz) {
		gg = av
		goto C
	}
	dg = *(*int64)(unsafe.Add(a, uint64(l0)))
	lK = 131
	if guarded && uint64(dg+av) >= m.MaxMem || !guarded && uint64(dg+av)|(m.MemSize.Load()-uint64(dg+av+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dg+av))) = uint8(lK)
	qw = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hA = qw + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hA
	w = hA
	goto aR
aP:
	lE = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(lE)
	gf = n
	goto B
aS:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 13
	goto aT
D:
	lP = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(lP)
	o = hD
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 51
	goto aW
aY:
	dk = *(*int64)(unsafe.Add(a, uint64(l0)))
	lT = 51
	if guarded && uint64(dk+ax) >= m.MaxMem || !guarded && uint64(dk+ax)|(m.MemSize.Load()-uint64(dk+ax+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dk+ax))) = uint8(lT)
	hG = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ay = hG + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ay
	gM = d - 1
	if 32766 < uint64(hG) {
		hI = ay
		gN = gM
		goto a0
	}
	dl = *(*int64)(unsafe.Add(a, uint64(l0)))
	lU = 66
	if guarded && uint64(dl+ay) >= m.MaxMem || !guarded && uint64(dl+ay)|(m.MemSize.Load()-uint64(dl+ay+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dl+ay))) = uint8(lU)
	qy = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hH = qy + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hH
	p = hH
	cq = gM
	goto a1
aX:
	lR = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(lR)
	hF = o
	goto aZ
j:
	lZ = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(lZ)
	y = gh
	goto a4
c0:
	lY = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(lY)
	gh = p
	goto j
a2:
	if 32768 <= uint64(p) {
		goto c0
	}
	dm = *(*int64)(unsafe.Add(a, uint64(l0)))
	gO = 128
	lW = cq | gO
	if guarded && uint64(dm+p) >= m.MaxMem || !guarded && uint64(dm+p)|(m.MemSize.Load()-uint64(dm+p+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dm+p))) = uint8(lW)
	qz = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hJ = qz + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hJ
	x = hJ
	gP = int32(uint32(cq&gO) >> 7)
	goto a3
a5:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 13
	goto a6
c1:
	ds = *(*int64)(unsafe.Add(a, uint64(l0)))
	ma = 66
	if guarded && uint64(ds+aC) >= m.MaxMem || !guarded && uint64(ds+aC)|(m.MemSize.Load()-uint64(ds+aC+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ds+aC))) = uint8(ma)
	hQ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aD = hQ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aD
	if 32766 < uint64(hQ) {
		gj = aD
		goto G
	}
	dt = *(*int64)(unsafe.Add(a, uint64(l0)))
	mb = 1
	if guarded && uint64(dt+aD) >= m.MaxMem || !guarded && uint64(dt+aD)|(m.MemSize.Load()-uint64(dt+aD+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dt+aD))) = uint8(mb)
	hR = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aE = hR + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aE
	if 32766 < uint64(hR) {
		gj = aE
		goto G
	}
	du = *(*int64)(unsafe.Add(a, uint64(l0)))
	mc = 131
	if guarded && uint64(du+aE) >= m.MaxMem || !guarded && uint64(du+aE)|(m.MemSize.Load()-uint64(du+aE+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(du+aE))) = uint8(mc)
	qB = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hS = qB + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hS
	z = hS
	goto a9
c2:
	dq = *(*int64)(unsafe.Add(a, uint64(l0)))
	l7 = 13
	if guarded && uint64(dq+aA) >= m.MaxMem || !guarded && uint64(dq+aA)|(m.MemSize.Load()-uint64(dq+aA+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dq+aA))) = uint8(l7)
	hO = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aB = hO + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aB
	if 32766 < uint64(hO) {
		gi = aB
		goto F
	}
	dr = *(*int64)(unsafe.Add(a, uint64(l0)))
	l8 = 133
	if guarded && uint64(dr+aB) >= m.MaxMem || !guarded && uint64(dr+aB)|(m.MemSize.Load()-uint64(dr+aB+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dr+aB))) = uint8(l8)
	hP = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aC = hP + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aC
	if uint64(hP) < 32767 {
		goto c1
	}
	gi = aC
	goto F
a7:
	dp = *(*int64)(unsafe.Add(a, uint64(l0)))
	l5 = 32
	if guarded && uint64(dp+y) >= m.MaxMem || !guarded && uint64(dp+y)|(m.MemSize.Load()-uint64(dp+y+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dp+y))) = uint8(l5)
	hM = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aA = hM + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aA
	if uint64(hM) < 32767 {
		goto c2
	}
	hN = aA
	goto a8
ba:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 18
	goto bb
H:
	mh = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(mh)
	f = hV
	goto E
Z:
	if 32767 < uint64(f) {
		jf = f
		goto aa
	}
	ex = *(*int64)(unsafe.Add(a, uint64(l0)))
	nX = 32
	if guarded && uint64(ex+f) >= m.MaxMem || !guarded && uint64(ex+f)|(m.MemSize.Load()-uint64(ex+f+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ex+f))) = uint8(nX)
	jd = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bu = jd + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bu
	if 32766 < uint64(jd) {
		jf = bu
		goto aa
	}
	ey = *(*int64)(unsafe.Add(a, uint64(l0)))
	nY = 51
	if guarded && uint64(ey+bu) >= m.MaxMem || !guarded && uint64(ey+bu)|(m.MemSize.Load()-uint64(ey+bu+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ey+bu))) = uint8(nY)
	qS = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	je = qS + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = je
	N = je
c3:
	n0 = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if uint32(n0) < 13 {
		goto c4
	}
c5:
	if uint64(N) <= 32767 {
		goto c6
	}
	jh = N
c7:
	n2 = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(n2)
	gw = jh
ab:
	n5 = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(n5)
	gx = gw
ac:
	n8 = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(n8)
	O = gx
c8:
	n9 = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if uint32(n9) < 16 {
		goto c9
	}
da:
	if 32767 < uint64(O) {
		jp = O
		goto ad
	}
	eF = *(*int64)(unsafe.Add(a, uint64(l0)))
	oa = 33
	if guarded && uint64(eF+O) >= m.MaxMem || !guarded && uint64(eF+O)|(m.MemSize.Load()-uint64(eF+O+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eF+O))) = uint8(oa)
	jn = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bA = jn + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bA
	if 32766 < uint64(jn) {
		jp = bA
		goto ad
	}
	eG = *(*int64)(unsafe.Add(a, uint64(l0)))
	ob = 16
	if guarded && uint64(eG+bA) >= m.MaxMem || !guarded && uint64(eG+bA)|(m.MemSize.Load()-uint64(eG+bA+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eG+bA))) = uint8(ob)
	qU = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jo = qU + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jo
	P = jo
db:
	od = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if uint32(od) < 16 {
		goto dc
	}
dd:
	if 32767 < uint64(P) {
		js = P
		goto ae
	}
	eH = *(*int64)(unsafe.Add(a, uint64(l0)))
	oe = 32
	if guarded && uint64(eH+P) >= m.MaxMem || !guarded && uint64(eH+P)|(m.MemSize.Load()-uint64(eH+P+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eH+P))) = uint8(oe)
	jq = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bB = jq + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bB
	if 32766 < uint64(jq) {
		js = bB
		goto ae
	}
	eI = *(*int64)(unsafe.Add(a, uint64(l0)))
	of = 16
	if guarded && uint64(eI+bB) >= m.MaxMem || !guarded && uint64(eI+bB)|(m.MemSize.Load()-uint64(eI+bB+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eI+bB))) = uint8(of)
	qV = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jr = qV + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jr
	Q = jr
de:
	oh = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if uint32(oh) < 14 {
		goto df
	}
dg:
	if 32768 <= uint64(Q) {
		goto dh
	}
	eJ = *(*int64)(unsafe.Add(a, uint64(l0)))
	oj = 32
	if guarded && uint64(eJ+Q) >= m.MaxMem || !guarded && uint64(eJ+Q)|(m.MemSize.Load()-uint64(eJ+Q+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eJ+Q))) = uint8(oj)
	jt = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bC = jt + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bC
	if 32767 <= uint64(jt) {
		gy = bC
		goto q
	}
	eK = *(*int64)(unsafe.Add(a, uint64(l0)))
	ok = 14
	if guarded && uint64(eK+bC) >= m.MaxMem || !guarded && uint64(eK+bC)|(m.MemSize.Load()-uint64(eK+bC+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eK+bC))) = uint8(ok)
	ju = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bD = ju + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bD
	if 32766 < uint64(ju) {
		gy = bD
		goto q
	}
	eL = *(*int64)(unsafe.Add(a, uint64(l0)))
	if l1&1 != 0 {
		goto di
	}
	gT = -122
dj:
	if guarded && uint64(eL+bD) >= m.MaxMem || !guarded && uint64(eL+bD)|(m.MemSize.Load()-uint64(eL+bD+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eL+bD))) = uint8(gT)
	qW = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jv = qW + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jv
	R = jv
dk:
	om = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if uint32(om) < 16 {
		goto dl
	}
dm:
	if uint64(R) <= 32767 {
		goto dn
	}
	jx = R
do:
	oo = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(oo)
	gz = jx
af:
	os = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(os)
	S = gz
dp:
	ot = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if uint32(ot) < 14 {
		goto dq
	}
dr:
	if uint64(S) <= 32767 {
		goto ds
	}
	jC = S
dt:
	ov = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(ov)
	gA = jC
ag:
	oy = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(oy)
	jG = gA
du:
	jK = jG
	jL = int64(base.Ui64(int64(-1)) >> (uint(base.I64_extend_i32_u(d^63)) % 64))
dv:
	oB = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(oB)
	gB = jK
	eW = jL
dw:
	f3 = base.I32_wrap_i64(eW)
	gV = 0
	if base.B2i32(f3&64 == gV)&base.B2i32(uint64(eW) <= 127) == gV {
		goto dx
	}
	T = gB
	gW = f3
dy:
	if 32768 <= uint64(T) {
		jP = T
		goto ah
	}
	e0 = *(*int64)(unsafe.Add(a, uint64(l0)))
	oE = gW & 127
	if guarded && uint64(e0+T) >= m.MaxMem || !guarded && uint64(e0+T)|(m.MemSize.Load()-uint64(e0+T+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e0+T))) = uint8(oE)
	jN = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bM = jN + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bM
	if 32766 < uint64(jN) {
		jP = bM
		goto ah
	}
	e1 = *(*int64)(unsafe.Add(a, uint64(l0)))
	oF = 131
	if guarded && uint64(e1+bM) >= m.MaxMem || !guarded && uint64(e1+bM)|(m.MemSize.Load()-uint64(e1+bM+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e1+bM))) = uint8(oF)
	q0 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jO = q0 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jO
	U = jO
dz:
	oH = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if uint32(oH) < 17 {
		goto dA
	}
dB:
	if 32768 <= uint64(U) {
		goto dC
	}
	e2 = *(*int64)(unsafe.Add(a, uint64(l0)))
	oJ = 34
	if guarded && uint64(e2+U) >= m.MaxMem || !guarded && uint64(e2+U)|(m.MemSize.Load()-uint64(e2+U+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e2+U))) = uint8(oJ)
	jQ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bN = jQ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bN
	if 32767 <= uint64(jQ) {
		gD = bN
		goto ai
	}
	e3 = *(*int64)(unsafe.Add(a, uint64(l0)))
	oK = 17
	if guarded && uint64(e3+bN) >= m.MaxMem || !guarded && uint64(e3+bN)|(m.MemSize.Load()-uint64(e3+bN+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e3+bN))) = uint8(oK)
	jR = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bO = jR + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bO
	if uint64(jR) < 32767 {
		goto dD
	}
	gD = bO
ai:
	oL = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(oL)
	gE = gD
aj:
	oO = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(oO)
	V = gE
dE:
	oP = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if uint32(oP) < 57 {
		goto dF
	}
dG:
	if 32767 < uint64(V) {
		jX = V
		goto ak
	}
	e7 = *(*int64)(unsafe.Add(a, uint64(l0)))
	oQ = 33
	if guarded && uint64(e7+V) >= m.MaxMem || !guarded && uint64(e7+V)|(m.MemSize.Load()-uint64(e7+V+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e7+V))) = uint8(oQ)
	jV = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bR = jV + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bR
	if 32766 < uint64(jV) {
		jX = bR
		goto ak
	}
	e8 = *(*int64)(unsafe.Add(a, uint64(l0)))
	oR = 57
	if guarded && uint64(e8+bR) >= m.MaxMem || !guarded && uint64(e8+bR)|(m.MemSize.Load()-uint64(e8+bR+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e8+bR))) = uint8(oR)
	q2 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jW = q2 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jW
	bS = jW
dH:
	oT = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if uint32(oT) < 17 {
		goto dI
	}
dJ:
	if 32767 < uint64(bS) {
		goto al
	}
	e9 = *(*int64)(unsafe.Add(a, uint64(l0)))
	oU = 32
	if guarded && uint64(e9+bS) >= m.MaxMem || !guarded && uint64(e9+bS)|(m.MemSize.Load()-uint64(e9+bS+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e9+bS))) = uint8(oU)
	jY = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cw = jY + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cw
	if 32766 < uint64(jY) {
		goto al
	}
	fa = *(*int64)(unsafe.Add(a, uint64(l0)))
	oV = 17
	if guarded && uint64(fa+cw) >= m.MaxMem || !guarded && uint64(fa+cw)|(m.MemSize.Load()-uint64(fa+cw+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fa+cw))) = uint8(oV)
	q3 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = q3 + 1
dK:
	if d&255 != 64 {
		goto dL
	}
am:
	o4 = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if uint32(o4) < 51 {
		goto dM
	}
dN:
	bU = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if 32767 < uint64(bU) {
		j4 = bU
		goto an
	}
	fg = *(*int64)(unsafe.Add(a, uint64(l0)))
	o5 = 33
	if guarded && uint64(fg+bU) >= m.MaxMem || !guarded && uint64(fg+bU)|(m.MemSize.Load()-uint64(fg+bU+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fg+bU))) = uint8(o5)
	j2 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bV = j2 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bV
	if 32766 < uint64(j2) {
		j4 = bV
		goto an
	}
	fh = *(*int64)(unsafe.Add(a, uint64(l0)))
	o6 = 51
	if guarded && uint64(fh+bV) >= m.MaxMem || !guarded && uint64(fh+bV)|(m.MemSize.Load()-uint64(fh+bV+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fh+bV))) = uint8(o6)
	q7 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	j3 = q7 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = j3
	i = j3
	goto n
bc:
	if 51 <= uint32(gQ) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 51
	goto Z
bd:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 51
	goto be
I:
	mk = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(mk)
	A = hY
	goto bf
bg:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 14
	goto bh
k:
	mp = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(mp)
	B = gk
	goto bl
bi:
	mm = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(mm)
	gk = A
	goto k
bj:
	gR = -120
	goto bk
bm:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 13
	goto bn
J:
	mt = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(mt)
	g = h4
	goto bo
g:
	mO = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(mO)
	D = dQ
	gS = cL
	goto by
r:
	mF = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(mF)
	dQ = gp
	cL = 136
	goto g
dO:
	dJ = *(*int64)(unsafe.Add(a, uint64(l0)))
	mD = 66
	if guarded && uint64(dJ+aO) >= m.MaxMem || !guarded && uint64(dJ+aO)|(m.MemSize.Load()-uint64(dJ+aO+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dJ+aO))) = uint8(mD)
	ib = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aP = ib + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aP
	if 32766 < uint64(ib) {
		gp = aP
		goto r
	}
	dK = *(*int64)(unsafe.Add(a, uint64(l0)))
	mE = 1
	if guarded && uint64(dK+aP) >= m.MaxMem || !guarded && uint64(dK+aP)|(m.MemSize.Load()-uint64(dK+aP+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dK+aP))) = uint8(mE)
	ic = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	gn = ic + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = gn
	if 32767 <= uint64(ic) {
		gp = gn
		goto r
	}
	ct = gn
	cK = 136
	goto bx
s:
	mC = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(mC)
	gp = gm
	goto r
dP:
	dH = *(*int64)(unsafe.Add(a, uint64(l0)))
	mA = 32
	if guarded && uint64(dH+g) >= m.MaxMem || !guarded && uint64(dH+g)|(m.MemSize.Load()-uint64(dH+g+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dH+g))) = uint8(mA)
	h9 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aN = h9 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aN
	if 32767 <= uint64(h9) {
		gm = aN
		goto s
	}
	dI = *(*int64)(unsafe.Add(a, uint64(l0)))
	mB = 14
	if guarded && uint64(dI+aN) >= m.MaxMem || !guarded && uint64(dI+aN)|(m.MemSize.Load()-uint64(dI+aN+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dI+aN))) = uint8(mB)
	ia = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aO = ia + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aO
	if uint64(ia) < 32767 {
		goto dO
	}
	gm = aO
	goto s
bp:
	mu = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if uint32(mu) < 14 {
		goto dQ
	}
dR:
	if uint64(g) < 32768 {
		goto dP
	}
	mv = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(mv)
	gm = g
	goto s
dQ:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 14
	goto dR
br:
	dF = *(*int64)(unsafe.Add(a, uint64(l0)))
	my = 192
	if guarded && uint64(dF+aK) >= m.MaxMem || !guarded && uint64(dF+aK)|(m.MemSize.Load()-uint64(dF+aK+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dF+aK))) = uint8(my)
	h7 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aM = h7 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aM
	if 32767 <= uint64(h7) {
		id = aM
		aQ = gl
		goto bt
	}
	dG = *(*int64)(unsafe.Add(a, uint64(l0)))
	mz = 0
	if guarded && uint64(dG+aM) >= m.MaxMem || !guarded && uint64(dG+aM)|(m.MemSize.Load()-uint64(dG+aM+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dG+aM))) = uint8(mz)
	qG = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	h8 = qG + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = h8
	C = h8
	cs = gl
	goto bu
bq:
	h6 = g
	aL = l0 + 4660
	goto bs
bv:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 14
	goto bw
l:
	mK = 0
	if guarded && uint64(cs) >= m.MaxMem || !guarded && uint64(cs)|(m.MemSize.Load()-uint64(cs+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cs))) = uint8(mK)
	dQ = gr
	cL = 134
	goto g
bz:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 51
	goto bA
dS:
	dU = *(*int64)(unsafe.Add(a, uint64(l0)))
	mV = 193
	if guarded && uint64(dU+aW) >= m.MaxMem || !guarded && uint64(dU+aW)|(m.MemSize.Load()-uint64(dU+aW+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dU+aW))) = uint8(mV)
	iq = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aY = iq + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aY
	if 32767 <= uint64(iq) {
		is = aY
		aZ = gs
		goto bF
	}
	dV = *(*int64)(unsafe.Add(a, uint64(l0)))
	mW = 0
	if guarded && uint64(dV+aY) >= m.MaxMem || !guarded && uint64(dV+aY)|(m.MemSize.Load()-uint64(dV+aY+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dV+aY))) = uint8(mW)
	qI = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ir = qI + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ir
	E = ir
	b = gs
	goto bG
dT:
	dT = *(*int64)(unsafe.Add(a, uint64(l0)))
	mT = 66
	if guarded && uint64(dT+aV) >= m.MaxMem || !guarded && uint64(dT+aV)|(m.MemSize.Load()-uint64(dT+aV+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dT+aV))) = uint8(mT)
	io = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aW = io + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aW
	gs = l0 + 4660
	if uint64(io) < 32767 {
		goto dS
	}
	ip = aW
	aX = gs
	goto bE
dU:
	dS = *(*int64)(unsafe.Add(a, uint64(l0)))
	mS = 51
	if guarded && uint64(dS+aU) >= m.MaxMem || !guarded && uint64(dS+aU)|(m.MemSize.Load()-uint64(dS+aU+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dS+aU))) = uint8(mS)
	im = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aV = im + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aV
	if uint64(im) < 32767 {
		goto dT
	}
	in = aV
	goto bD
bB:
	dR = *(*int64)(unsafe.Add(a, uint64(l0)))
	mQ = 32
	if guarded && uint64(dR+D) >= m.MaxMem || !guarded && uint64(dR+D)|(m.MemSize.Load()-uint64(dR+D+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dR+D))) = uint8(mQ)
	ik = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aU = ik + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aU
	if uint64(ik) < 32767 {
		goto dU
	}
	il = aU
	goto bC
bH:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 14
	goto bI
a:
	m5 = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(m5)
	F = a5
	goto bK
bJ:
	mZ = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(mZ)
	a5 = E
	goto a
bL:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 14
	goto bM
dV:
	d3 = *(*int64)(unsafe.Add(a, uint64(l0)))
	m9 = 14
	if guarded && uint64(d3+a6) >= m.MaxMem || !guarded && uint64(d3+a6)|(m.MemSize.Load()-uint64(d3+a6+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d3+a6))) = uint8(m9)
	iB = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a7 = iB + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a7
	if 32766 < uint64(iB) {
		bc = a7
		goto d
	}
	d4 = *(*int64)(unsafe.Add(a, uint64(l0)))
	na = 66
	if guarded && uint64(d4+a7) >= m.MaxMem || !guarded && uint64(d4+a7)|(m.MemSize.Load()-uint64(d4+a7+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d4+a7))) = uint8(na)
	iC = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a8 = iC + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a8
	if 32766 < uint64(iC) {
		bc = a8
		goto d
	}
	d5 = *(*int64)(unsafe.Add(a, uint64(l0)))
	nb = 1
	if guarded && uint64(d5+a8) >= m.MaxMem || !guarded && uint64(d5+a8)|(m.MemSize.Load()-uint64(d5+a8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d5+a8))) = uint8(nb)
	iD = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a9 = iD + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a9
	if 32766 < uint64(iD) {
		bc = a9
		goto d
	}
	d6 = *(*int64)(unsafe.Add(a, uint64(l0)))
	nc = 82
	if guarded && uint64(d6+a9) >= m.MaxMem || !guarded && uint64(d6+a9)|(m.MemSize.Load()-uint64(d6+a9+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d6+a9))) = uint8(nc)
	iE = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ba = iE + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ba
	if 32766 < uint64(iE) {
		bc = ba
		goto d
	}
	d7 = *(*int64)(unsafe.Add(a, uint64(l0)))
	nd = 27
	if guarded && uint64(d7+ba) >= m.MaxMem || !guarded && uint64(d7+ba)|(m.MemSize.Load()-uint64(d7+ba+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d7+ba))) = uint8(nd)
	iF = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bb = iF + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bb
	if 32766 < uint64(iF) {
		bc = bb
		goto d
	}
	d8 = *(*int64)(unsafe.Add(a, uint64(l0)))
	ne = 132
	if guarded && uint64(d8+bb) >= m.MaxMem || !guarded && uint64(d8+bb)|(m.MemSize.Load()-uint64(d8+bb+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d8+bb))) = uint8(ne)
	qK = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	iG = qK + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = iG
	G = iG
	goto bP
bN:
	d2 = *(*int64)(unsafe.Add(a, uint64(l0)))
	m7 = 32
	if guarded && uint64(d2+F) >= m.MaxMem || !guarded && uint64(d2+F)|(m.MemSize.Load()-uint64(d2+F+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d2+F))) = uint8(m7)
	iz = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a6 = iz + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a6
	if uint64(iz) < 32767 {
		goto dV
	}
	iA = a6
	goto bO
bQ:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 17
	goto bR
K:
	nj = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(nj)
	be = iJ
	goto bS
bT:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 51
	goto bU
L:
	nn = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(nn)
	goto bV
dW:
	ep = *(*int64)(unsafe.Add(a, uint64(l0)))
	nI = 1
	if guarded && uint64(ep+bp) >= m.MaxMem || !guarded && uint64(ep+bp)|(m.MemSize.Load()-uint64(ep+bp+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ep+bp))) = uint8(nI)
	i1 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bq = i1 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bq
	if 32766 < uint64(i1) {
		i3 = bq
		goto b3
	}
	eq = *(*int64)(unsafe.Add(a, uint64(l0)))
	nJ = 131
	if guarded && uint64(eq+bq) >= m.MaxMem || !guarded && uint64(eq+bq)|(m.MemSize.Load()-uint64(eq+bq+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eq+bq))) = uint8(nJ)
	qO = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	i2 = qO + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = i2
	J = i2
	goto b4
dX:
	eo = *(*int64)(unsafe.Add(a, uint64(l0)))
	nG = 66
	if guarded && uint64(eo+bo) >= m.MaxMem || !guarded && uint64(eo+bo)|(m.MemSize.Load()-uint64(eo+bo+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eo+bo))) = uint8(nG)
	iZ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bp = iZ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bp
	if uint64(iZ) < 32767 {
		goto dW
	}
	i0 = bp
	goto b2
dY:
	en = *(*int64)(unsafe.Add(a, uint64(l0)))
	nE = 136
	if guarded && uint64(en+bn) >= m.MaxMem || !guarded && uint64(en+bn)|(m.MemSize.Load()-uint64(en+bn+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(en+bn))) = uint8(nE)
	iX = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bo = iX + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bo
	if uint64(iX) < 32767 {
		goto dX
	}
	iY = bo
	goto b1
M:
	em = *(*int64)(unsafe.Add(a, uint64(l0)))
	nC = 125
	if guarded && uint64(em+cv) >= m.MaxMem || !guarded && uint64(em+cv)|(m.MemSize.Load()-uint64(em+cv+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(em+cv))) = uint8(nC)
	iV = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bn = iV + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bn
	if uint64(iV) < 32767 {
		goto dY
	}
	iW = bn
	goto b0
ao:
	bj = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if uint64(bj) <= 32767 {
		goto dZ
	}
	iR = bj
d0:
	nx = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(nx)
	I = iR
	goto b
bW:
	no = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if 14 <= uint32(no) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 14
	goto ao
m:
	ns = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(ns)
	H = gt
	goto bX
bY:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 14
	goto bZ
d1:
	ej = *(*int64)(unsafe.Add(a, uint64(l0)))
	ny = 14
	if guarded && uint64(ej+bk) >= m.MaxMem || !guarded && uint64(ej+bk)|(m.MemSize.Load()-uint64(ej+bk+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ej+bk))) = uint8(ny)
	iS = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bl = iS + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bl
	if 32766 < uint64(iS) {
		I = bl
		goto b
	}
	ek = *(*int64)(unsafe.Add(a, uint64(l0)))
	nz = 66
	if guarded && uint64(ek+bl) >= m.MaxMem || !guarded && uint64(ek+bl)|(m.MemSize.Load()-uint64(ek+bl+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ek+bl))) = uint8(nz)
	iT = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bm = iT + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bm
	if 32766 < uint64(iT) {
		I = bm
		goto b
	}
	el = *(*int64)(unsafe.Add(a, uint64(l0)))
	nA = 1
	if guarded && uint64(el+bm) >= m.MaxMem || !guarded && uint64(el+bm)|(m.MemSize.Load()-uint64(el+bm+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(el+bm))) = uint8(nA)
	iU = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	gv = iU + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = gv
	if uint64(iU) < 32767 {
		cv = gv
		goto M
	}
	I = gv
	goto b
dZ:
	ei = *(*int64)(unsafe.Add(a, uint64(l0)))
	nw = 32
	if guarded && uint64(ei+bj) >= m.MaxMem || !guarded && uint64(ei+bj)|(m.MemSize.Load()-uint64(ei+bj+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ei+bj))) = uint8(nw)
	iQ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bk = iQ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bk
	if uint64(iQ) < 32767 {
		goto d1
	}
	iR = bk
	goto d0
b5:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 57
	goto b6
N:
	nO = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(nO)
	K = i6
	goto b7
b8:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 17
	goto b9
O:
	nS = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(nS)
	L = i9
	goto ca
cb:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 51
	goto cc
P:
	nW = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(nW)
	i = jc
	goto n
aa:
	nZ = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(nZ)
	N = jf
	goto c3
c4:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 13
	goto c5
d2:
	eC = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(eC+bx) >= m.MaxMem || !guarded && uint64(eC+bx)|(m.MemSize.Load()-uint64(eC+bx+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eC+bx))) = uint8(d)
	jk = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	by = jk + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = by
	if 32766 < uint64(jk) {
		gx = by
		goto ac
	}
	eD = *(*int64)(unsafe.Add(a, uint64(l0)))
	n6 = 134
	if guarded && uint64(eD+by) >= m.MaxMem || !guarded && uint64(eD+by)|(m.MemSize.Load()-uint64(eD+by+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eD+by))) = uint8(n6)
	jl = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bz = jl + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bz
	if 32766 < uint64(jl) {
		gx = bz
		goto ac
	}
	eE = *(*int64)(unsafe.Add(a, uint64(l0)))
	n7 = 132
	if guarded && uint64(eE+bz) >= m.MaxMem || !guarded && uint64(eE+bz)|(m.MemSize.Load()-uint64(eE+bz+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eE+bz))) = uint8(n7)
	qT = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jm = qT + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jm
	O = jm
	goto c8
d3:
	eA = *(*int64)(unsafe.Add(a, uint64(l0)))
	n3 = 13
	if guarded && uint64(eA+bv) >= m.MaxMem || !guarded && uint64(eA+bv)|(m.MemSize.Load()-uint64(eA+bv+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eA+bv))) = uint8(n3)
	ji = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bw = ji + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bw
	if 32766 < uint64(ji) {
		gw = bw
		goto ab
	}
	eB = *(*int64)(unsafe.Add(a, uint64(l0)))
	n4 = 66
	if guarded && uint64(eB+bw) >= m.MaxMem || !guarded && uint64(eB+bw)|(m.MemSize.Load()-uint64(eB+bw+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eB+bw))) = uint8(n4)
	jj = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bx = jj + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bx
	if uint64(jj) < 32767 {
		goto d2
	}
	gw = bx
	goto ab
c6:
	ez = *(*int64)(unsafe.Add(a, uint64(l0)))
	n1 = 32
	if guarded && uint64(ez+N) >= m.MaxMem || !guarded && uint64(ez+N)|(m.MemSize.Load()-uint64(ez+N+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ez+N))) = uint8(n1)
	jg = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bv = jg + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bv
	if uint64(jg) < 32767 {
		goto d3
	}
	jh = bv
	goto c7
c9:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 16
	goto da
ad:
	oc = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(oc)
	P = jp
	goto db
dc:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 16
	goto dd
ae:
	og = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(og)
	Q = js
	goto de
df:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 14
	goto dg
q:
	ol = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(ol)
	R = gy
	goto dk
dh:
	oi = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(oi)
	gy = Q
	goto q
di:
	gT = -120
	goto dj
dl:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 16
	goto dm
d4:
	eN = *(*int64)(unsafe.Add(a, uint64(l0)))
	op = 16
	if guarded && uint64(eN+bE) >= m.MaxMem || !guarded && uint64(eN+bE)|(m.MemSize.Load()-uint64(eN+bE+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eN+bE))) = uint8(op)
	jy = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bF = jy + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bF
	if 32766 < uint64(jy) {
		gz = bF
		goto af
	}
	eO = *(*int64)(unsafe.Add(a, uint64(l0)))
	oq = 66
	if guarded && uint64(eO+bF) >= m.MaxMem || !guarded && uint64(eO+bF)|(m.MemSize.Load()-uint64(eO+bF+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eO+bF))) = uint8(oq)
	jz = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bG = jz + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bG
	if 32766 < uint64(jz) {
		gz = bG
		goto af
	}
	eP = *(*int64)(unsafe.Add(a, uint64(l0)))
	or = d + 1
	if guarded && uint64(eP+bG) >= m.MaxMem || !guarded && uint64(eP+bG)|(m.MemSize.Load()-uint64(eP+bG+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eP+bG))) = uint8(or)
	qX = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jA = qX + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jA
	S = jA
	goto dp
dn:
	eM = *(*int64)(unsafe.Add(a, uint64(l0)))
	on = 32
	if guarded && uint64(eM+R) >= m.MaxMem || !guarded && uint64(eM+R)|(m.MemSize.Load()-uint64(eM+R+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eM+R))) = uint8(on)
	jw = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bE = jw + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bE
	if uint64(jw) < 32767 {
		goto d4
	}
	jx = bE
	goto do
dq:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 14
	goto dr
d5:
	eU = *(*int64)(unsafe.Add(a, uint64(l0)))
	oz = 132
	if guarded && uint64(eU+bK) >= m.MaxMem || !guarded && uint64(eU+bK)|(m.MemSize.Load()-uint64(eU+bK+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eU+bK))) = uint8(oz)
	jH = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bL = jH + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bL
	jI = int64(base.Ui64(int64(-1)) >> (uint(base.I64_extend_i32_u(d^63)) % 64))
	if 32766 < uint64(jH) {
		jK = bL
		jL = jI
		goto dv
	}
	eV = *(*int64)(unsafe.Add(a, uint64(l0)))
	oA = 66
	if guarded && uint64(eV+bL) >= m.MaxMem || !guarded && uint64(eV+bL)|(m.MemSize.Load()-uint64(eV+bL+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eV+bL))) = uint8(oA)
	qY = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jJ = qY + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jJ
	gB = jJ
	eW = jI
	goto dw
d6:
	eT = *(*int64)(unsafe.Add(a, uint64(l0)))
	if l1&1 != 0 {
		goto d7
	}
	gU = -120
d8:
	if guarded && uint64(eT+bJ) >= m.MaxMem || !guarded && uint64(eT+bJ)|(m.MemSize.Load()-uint64(eT+bJ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eT+bJ))) = uint8(gU)
	jF = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bK = jF + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bK
	if uint64(jF) < 32767 {
		goto d5
	}
	jG = bK
	goto du
d9:
	eR = *(*int64)(unsafe.Add(a, uint64(l0)))
	ow = 14
	if guarded && uint64(eR+bH) >= m.MaxMem || !guarded && uint64(eR+bH)|(m.MemSize.Load()-uint64(eR+bH+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eR+bH))) = uint8(ow)
	jD = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bI = jD + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bI
	if 32766 < uint64(jD) {
		gA = bI
		goto ag
	}
	eS = *(*int64)(unsafe.Add(a, uint64(l0)))
	ox = 125
	if guarded && uint64(eS+bI) >= m.MaxMem || !guarded && uint64(eS+bI)|(m.MemSize.Load()-uint64(eS+bI+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eS+bI))) = uint8(ox)
	jE = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bJ = jE + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bJ
	if uint64(jE) < 32767 {
		goto d6
	}
	gA = bJ
	goto ag
ds:
	eQ = *(*int64)(unsafe.Add(a, uint64(l0)))
	ou = 32
	if guarded && uint64(eQ+S) >= m.MaxMem || !guarded && uint64(eQ+S)|(m.MemSize.Load()-uint64(eQ+S+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eQ+S))) = uint8(ou)
	jB = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bH = jB + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bH
	if uint64(jB) < 32767 {
		goto d9
	}
	jC = bH
	goto dt
d7:
	gU = -122
	goto d8
dx:
	q = gB
	eX = eW
	f4 = f3
ap:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if uint64(q) < 32768 {
		goto ea
	}
	oD = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(oD)
	eZ = q
eb:
	gC = int64(uint64(eX) >> 7)
	cM = base.I32_wrap_i64(gC)
	if 16383 < uint64(eX) {
		q = eZ
		eX = gC
		f4 = cM
		goto ap
	}
	if cM&64 != 0 {
		q = eZ
		eX = gC
		f4 = cM
		goto ap
	}
	T = eZ
	gW = cM
	goto dy
ea:
	eY = *(*int64)(unsafe.Add(a, uint64(l0)))
	oC = f4 | 128
	if guarded && uint64(eY+q) >= m.MaxMem || !guarded && uint64(eY+q)|(m.MemSize.Load()-uint64(eY+q+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eY+q))) = uint8(oC)
	qZ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jM = qZ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jM
	eZ = jM
	goto eb
ah:
	oG = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(oG)
	U = jP
	goto dz
dA:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 17
	goto dB
dD:
	e4 = *(*int64)(unsafe.Add(a, uint64(l0)))
	oM = 66
	if guarded && uint64(e4+bO) >= m.MaxMem || !guarded && uint64(e4+bO)|(m.MemSize.Load()-uint64(e4+bO+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e4+bO))) = uint8(oM)
	jS = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bP = jS + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bP
	if 32766 < uint64(jS) {
		gE = bP
		goto aj
	}
	e5 = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(e5+bP) >= m.MaxMem || !guarded && uint64(e5+bP)|(m.MemSize.Load()-uint64(e5+bP+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e5+bP))) = uint8(d)
	jT = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bQ = jT + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bQ
	if 32766 < uint64(jT) {
		gE = bQ
		goto aj
	}
	e6 = *(*int64)(unsafe.Add(a, uint64(l0)))
	oN = 136
	if guarded && uint64(e6+bQ) >= m.MaxMem || !guarded && uint64(e6+bQ)|(m.MemSize.Load()-uint64(e6+bQ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e6+bQ))) = uint8(oN)
	q1 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jU = q1 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jU
	V = jU
	goto dE
dC:
	oI = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(oI)
	gD = U
	goto ai
dF:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 57
	goto dG
ak:
	oS = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(oS)
	bS = jX
	goto dH
dI:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 17
	goto dJ
al:
	oW = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(oW)
	goto dK
dL:
	gF = int64(base.Ui64(int64(-1)) >> (uint(base.I64_extend_i32_u((0-d)&63)) % 64))
	bT = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if uint64(bT) <= 32767 {
		goto ec
	}
	oY = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(oY)
	gG = bT
ed:
	f5 = base.I32_wrap_i64(gF)
	gX = f5 & 64
	if base.B2i32(gX == 0)&base.B2i32(uint64(gF) <= 127) != 0 {
		W = gG
		f8 = f5
		goto aq
	}
	f6 = gX
	j = gG
	gH = gF
	cN = f5
ar:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	cx = gH >> 7
	if cx == -1 {
		goto ee
	}
	gY = 0
ef:
	if gY != 0 {
		W = j
		f8 = cN
		goto aq
	}
	if uint64(j) <= 32767 {
		goto eg
	}
	o0 = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(o0)
	fd = j
eh:
	cO = base.I32_wrap_i64(cx)
	f7 = cO & 64
	if 127 < uint64(cx) {
		f6 = f7
		j = fd
		gH = cx
		cN = cO
		goto ar
	}
	if f7 != 0 {
		f6 = f7
		j = fd
		gH = cx
		cN = cO
		goto ar
	}
	W = fd
	f8 = cO
aq:
	if 32768 <= uint64(W) {
		goto as
	}
	fe = *(*int64)(unsafe.Add(a, uint64(l0)))
	o1 = f8 & 127
	if guarded && uint64(fe+W) >= m.MaxMem || !guarded && uint64(fe+W)|(m.MemSize.Load()-uint64(fe+W+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fe+W))) = uint8(o1)
	j1 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cy = j1 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cy
	if 32766 < uint64(j1) {
		goto as
	}
	ff = *(*int64)(unsafe.Add(a, uint64(l0)))
	o2 = 131
	if guarded && uint64(ff+cy) >= m.MaxMem || !guarded && uint64(ff+cy)|(m.MemSize.Load()-uint64(ff+cy+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ff+cy))) = uint8(o2)
	q6 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = q6 + 1
	goto am
ec:
	fb = *(*int64)(unsafe.Add(a, uint64(l0)))
	oX = 66
	if guarded && uint64(fb+bT) >= m.MaxMem || !guarded && uint64(fb+bT)|(m.MemSize.Load()-uint64(fb+bT+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fb+bT))) = uint8(oX)
	q4 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jZ = q4 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jZ
	gG = jZ
	goto ed
ee:
	gY = f6 & 255
	goto ef
eg:
	fc = *(*int64)(unsafe.Add(a, uint64(l0)))
	oZ = cN | 128
	if guarded && uint64(fc+j) >= m.MaxMem || !guarded && uint64(fc+j)|(m.MemSize.Load()-uint64(fc+j+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fc+j))) = uint8(oZ)
	q5 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	j0 = q5 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = j0
	fd = j0
	goto eh
as:
	o3 = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(o3)
	goto am
dM:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 51
	goto dN
an:
	o7 = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(o7)
	i = j4
	goto n
cd:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 51
	goto ce
cg:
	fj = *(*int64)(unsafe.Add(a, uint64(l0)))
	pb = 51
	if guarded && uint64(fj+bW) >= m.MaxMem || !guarded && uint64(fj+bW)|(m.MemSize.Load()-uint64(fj+bW+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fj+bW))) = uint8(pb)
	j7 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bX = j7 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bX
	gZ = d - 1
	if 32766 < uint64(j7) {
		j9 = bX
		g0 = gZ
		goto ci
	}
	fk = *(*int64)(unsafe.Add(a, uint64(l0)))
	pc = 66
	if guarded && uint64(fk+bX) >= m.MaxMem || !guarded && uint64(fk+bX)|(m.MemSize.Load()-uint64(fk+bX+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fk+bX))) = uint8(pc)
	q8 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	j8 = q8 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = j8
	r = j8
	cr = gZ
	goto cj
cf:
	o9 = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(o9)
	j6 = i
	goto ch
o:
	ph = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(ph)
	Y = gI
	goto cm
ei:
	pg = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(pg)
	gI = r
	goto o
ck:
	if 32768 <= uint64(r) {
		goto ei
	}
	fl = *(*int64)(unsafe.Add(a, uint64(l0)))
	g1 = 128
	pe = cr | g1
	if guarded && uint64(fl+r) >= m.MaxMem || !guarded && uint64(fl+r)|(m.MemSize.Load()-uint64(fl+r+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fl+r))) = uint8(pe)
	q9 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ka = q9 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ka
	X = ka
	g2 = int32(uint32(cr&g1) >> 7)
	goto cl
cn:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 57
	goto co
ej:
	fr = *(*int64)(unsafe.Add(a, uint64(l0)))
	po = 66
	if guarded && uint64(fr+b1) >= m.MaxMem || !guarded && uint64(fr+b1)|(m.MemSize.Load()-uint64(fr+b1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fr+b1))) = uint8(po)
	kh = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	b2 = kh + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = b2
	if 32766 < uint64(kh) {
		gK = b2
		goto S
	}
	fs = *(*int64)(unsafe.Add(a, uint64(l0)))
	pp = 1
	if guarded && uint64(fs+b2) >= m.MaxMem || !guarded && uint64(fs+b2)|(m.MemSize.Load()-uint64(fs+b2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fs+b2))) = uint8(pp)
	ki = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	b3 = ki + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = b3
	if 32766 < uint64(ki) {
		gK = b3
		goto S
	}
	ft = *(*int64)(unsafe.Add(a, uint64(l0)))
	pq = 131
	if guarded && uint64(ft+b3) >= m.MaxMem || !guarded && uint64(ft+b3)|(m.MemSize.Load()-uint64(ft+b3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ft+b3))) = uint8(pq)
	rb = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	kj = rb + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = kj
	Z = kj
	goto cr
ek:
	fp = *(*int64)(unsafe.Add(a, uint64(l0)))
	pl = 57
	if guarded && uint64(fp+bZ) >= m.MaxMem || !guarded && uint64(fp+bZ)|(m.MemSize.Load()-uint64(fp+bZ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fp+bZ))) = uint8(pl)
	kf = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	b0 = kf + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = b0
	if 32766 < uint64(kf) {
		gJ = b0
		goto R
	}
	fq = *(*int64)(unsafe.Add(a, uint64(l0)))
	pm = 133
	if guarded && uint64(fq+b0) >= m.MaxMem || !guarded && uint64(fq+b0)|(m.MemSize.Load()-uint64(fq+b0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fq+b0))) = uint8(pm)
	kg = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	b1 = kg + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = b1
	if uint64(kg) < 32767 {
		goto ej
	}
	gJ = b1
	goto R
cp:
	fo = *(*int64)(unsafe.Add(a, uint64(l0)))
	pj = 32
	if guarded && uint64(fo+Y) >= m.MaxMem || !guarded && uint64(fo+Y)|(m.MemSize.Load()-uint64(fo+Y+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fo+Y))) = uint8(pj)
	kd = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bZ = kd + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bZ
	if uint64(kd) < 32767 {
		goto ek
	}
	ke = bZ
	goto cq
cs:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 18
	goto ct
T:
	pv = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[73]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[74]))) = uint8(pv)
	s = km
	goto Q
cu:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 12
	goto cv
el:
	fA = *(*int64)(unsafe.Add(a, uint64(l0)))
	pC = 254
	if guarded && uint64(fA+b7) >= m.MaxMem || !guarded && uint64(fA+b7)|(m.MemSize.Load()-uint64(fA+b7+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fA+b7))) = uint8(pC)
	kt = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	b9 = kt + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = b9
	if 32766 < uint64(kt) {
		kw = b9
		cb = fz
		goto cA
	}
	fB = *(*int64)(unsafe.Add(a, uint64(l0)))
	pD = 111
	if guarded && uint64(fB+b9) >= m.MaxMem || !guarded && uint64(fB+b9)|(m.MemSize.Load()-uint64(fB+b9+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fB+b9))) = uint8(pD)
	ku = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ca = ku + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ca
	if 32766 < uint64(ku) {
		kx = ca
		cc = fz
		goto cB
	}
	fC = *(*int64)(unsafe.Add(a, uint64(l0)))
	pE = 131
	if guarded && uint64(fC+ca) >= m.MaxMem || !guarded && uint64(fC+ca)|(m.MemSize.Load()-uint64(fC+ca+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fC+ca))) = uint8(pE)
	rd = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	kv = rd + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = kv
	aa = kv
	c = fz
	goto cC
em:
	fy = *(*int64)(unsafe.Add(a, uint64(l0)))
	pA = 66
	if guarded && uint64(fy+b6) >= m.MaxMem || !guarded && uint64(fy+b6)|(m.MemSize.Load()-uint64(fy+b6+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fy+b6))) = uint8(pA)
	kr = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	b7 = kr + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = b7
	fz = l0 + 4660
	if uint64(kr) < 32767 {
		goto el
	}
	ks = b7
	b8 = fz
	goto cz
en:
	fx = *(*int64)(unsafe.Add(a, uint64(l0)))
	pz = 12
	if guarded && uint64(fx+b5) >= m.MaxMem || !guarded && uint64(fx+b5)|(m.MemSize.Load()-uint64(fx+b5+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fx+b5))) = uint8(pz)
	kp = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	b6 = kp + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = b6
	if uint64(kp) < 32767 {
		goto em
	}
	kq = b6
	goto cy
cw:
	fw = *(*int64)(unsafe.Add(a, uint64(l0)))
	px = 32
	if guarded && uint64(fw+s) >= m.MaxMem || !guarded && uint64(fw+s)|(m.MemSize.Load()-uint64(fw+s+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fw+s))) = uint8(px)
	kn = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	b5 = kn + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = b5
	if uint64(kn) < 32767 {
		goto en
	}
	ko = b5
	goto cx
cD:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 57
	goto cE
p:
	pL = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(pL)
	h = gL
	goto cF
c:
	pW = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(pW)
	goto h
eo:
	fG = *(*int64)(unsafe.Add(a, uint64(l0)))
	pQ = 32
	if guarded && uint64(fG+h) >= m.MaxMem || !guarded && uint64(fG+h)|(m.MemSize.Load()-uint64(fG+h+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fG+h))) = uint8(pQ)
	kB = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cz = kB + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cz
	if 32767 <= uint64(kB) {
		goto c
	}
	fH = *(*int64)(unsafe.Add(a, uint64(l0)))
	pR = 18
	if guarded && uint64(fH+cz) >= m.MaxMem || !guarded && uint64(fH+cz)|(m.MemSize.Load()-uint64(fH+cz+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fH+cz))) = uint8(pR)
	kC = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cA = kC + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cA
	if 32766 < uint64(kC) {
		goto c
	}
	fI = *(*int64)(unsafe.Add(a, uint64(l0)))
	pS = 66
	if guarded && uint64(fI+cA) >= m.MaxMem || !guarded && uint64(fI+cA)|(m.MemSize.Load()-uint64(fI+cA+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fI+cA))) = uint8(pS)
	kD = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cB = kD + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cB
	if 32766 < uint64(kD) {
		goto c
	}
	fJ = *(*int64)(unsafe.Add(a, uint64(l0)))
	pT = 11
	if guarded && uint64(fJ+cB) >= m.MaxMem || !guarded && uint64(fJ+cB)|(m.MemSize.Load()-uint64(fJ+cB+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fJ+cB))) = uint8(pT)
	kE = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cC = kE + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cC
	if 32766 < uint64(kE) {
		goto c
	}
	fK = *(*int64)(unsafe.Add(a, uint64(l0)))
	pU = 134
	if guarded && uint64(fK+cC) >= m.MaxMem || !guarded && uint64(fK+cC)|(m.MemSize.Load()-uint64(fK+cC+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fK+cC))) = uint8(pU)
	kF = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cD = kF + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cD
	if 32766 < uint64(kF) {
		goto c
	}
	fL = *(*int64)(unsafe.Add(a, uint64(l0)))
	pV = 132
	if guarded && uint64(fL+cD) >= m.MaxMem || !guarded && uint64(fL+cD)|(m.MemSize.Load()-uint64(fL+cD+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fL+cD))) = uint8(pV)
	rg = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = rg + 1
	goto h
cG:
	rf = *(*int64)(unsafe.Add(a, uint64(l3)))
	if rf&cP != 1 {
		goto h
	}
	pN = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71])))
	if uint32(pN) < 18 {
		goto ep
	}
eq:
	if uint64(h) < 32768 {
		goto eo
	}
	pO = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(pO)
	goto c
ep:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 18
	goto eq
er:
	fN = *(*int64)(unsafe.Add(a, uint64(l0)))
	pZ = 18
	if guarded && uint64(fN+cf) >= m.MaxMem || !guarded && uint64(fN+cf)|(m.MemSize.Load()-uint64(fN+cf+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fN+cf))) = uint8(pZ)
	kI = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cg = kI + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cg
	if 32766 < uint64(kI) {
		cl = cg
		goto e
	}
	fO = *(*int64)(unsafe.Add(a, uint64(l0)))
	p0 = 66
	if guarded && uint64(fO+cg) >= m.MaxMem || !guarded && uint64(fO+cg)|(m.MemSize.Load()-uint64(fO+cg+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fO+cg))) = uint8(p0)
	kJ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ch = kJ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ch
	if 32766 < uint64(kJ) {
		cl = ch
		goto e
	}
	fP = *(*int64)(unsafe.Add(a, uint64(l0)))
	p1 = 11
	if guarded && uint64(fP+ch) >= m.MaxMem || !guarded && uint64(fP+ch)|(m.MemSize.Load()-uint64(fP+ch+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fP+ch))) = uint8(p1)
	kK = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ci = kK + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ci
	if 32766 < uint64(kK) {
		cl = ci
		goto e
	}
	fQ = *(*int64)(unsafe.Add(a, uint64(l0)))
	p2 = 134
	if guarded && uint64(fQ+ci) >= m.MaxMem || !guarded && uint64(fQ+ci)|(m.MemSize.Load()-uint64(fQ+ci+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fQ+ci))) = uint8(p2)
	kL = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cj = kL + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cj
	if 32766 < uint64(kL) {
		cl = cj
		goto e
	}
	fR = *(*int64)(unsafe.Add(a, uint64(l0)))
	p3 = 66
	if guarded && uint64(fR+cj) >= m.MaxMem || !guarded && uint64(fR+cj)|(m.MemSize.Load()-uint64(fR+cj+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fR+cj))) = uint8(p3)
	kM = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ck = kM + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ck
	if 32766 < uint64(kM) {
		cl = ck
		goto e
	}
	fS = *(*int64)(unsafe.Add(a, uint64(l0)))
	p4 = 0
	if guarded && uint64(fS+ck) >= m.MaxMem || !guarded && uint64(fS+ck)|(m.MemSize.Load()-uint64(fS+ck+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fS+ck))) = uint8(p4)
	rh = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	kN = rh + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = kN
	cm = kN
	goto cK
cI:
	fM = *(*int64)(unsafe.Add(a, uint64(l0)))
	pX = 32
	if guarded && uint64(fM+h) >= m.MaxMem || !guarded && uint64(fM+h)|(m.MemSize.Load()-uint64(fM+h+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fM+h))) = uint8(pX)
	kG = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cf = kG + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cf
	if uint64(kG) < 32767 {
		goto er
	}
	kH = cf
	goto cJ
cL:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 15
	goto cM
es:
	fU = *(*int64)(unsafe.Add(a, uint64(l0)))
	p9 = 15
	if guarded && uint64(fU+cE) >= m.MaxMem || !guarded && uint64(fU+cE)|(m.MemSize.Load()-uint64(fU+cE+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fU+cE))) = uint8(p9)
	kP = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cF = kP + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cF
	if 32766 < uint64(kP) {
		goto f
	}
	fV = *(*int64)(unsafe.Add(a, uint64(l0)))
	qa = 66
	if guarded && uint64(fV+cF) >= m.MaxMem || !guarded && uint64(fV+cF)|(m.MemSize.Load()-uint64(fV+cF+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fV+cF))) = uint8(qa)
	kQ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cG = kQ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cG
	if 32766 < uint64(kQ) {
		goto f
	}
	fW = *(*int64)(unsafe.Add(a, uint64(l0)))
	qb = 1
	if guarded && uint64(fW+cG) >= m.MaxMem || !guarded && uint64(fW+cG)|(m.MemSize.Load()-uint64(fW+cG+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fW+cG))) = uint8(qb)
	kR = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cH = kR + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cH
	if 32766 < uint64(kR) {
		goto f
	}
	fX = *(*int64)(unsafe.Add(a, uint64(l0)))
	qc = 81
	if guarded && uint64(fX+cH) >= m.MaxMem || !guarded && uint64(fX+cH)|(m.MemSize.Load()-uint64(fX+cH+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fX+cH))) = uint8(qc)
	kS = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cI = kS + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cI
	if 32766 < uint64(kS) {
		goto f
	}
	fY = *(*int64)(unsafe.Add(a, uint64(l0)))
	qd = 27
	if guarded && uint64(fY+cI) >= m.MaxMem || !guarded && uint64(fY+cI)|(m.MemSize.Load()-uint64(fY+cI+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fY+cI))) = uint8(qd)
	kT = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cJ = kT + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cJ
	if 32766 < uint64(kT) {
		goto f
	}
	fZ = *(*int64)(unsafe.Add(a, uint64(l0)))
	qe = 132
	if guarded && uint64(fZ+cJ) >= m.MaxMem || !guarded && uint64(fZ+cJ)|(m.MemSize.Load()-uint64(fZ+cJ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fZ+cJ))) = uint8(qe)
	ri = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ri + 1
	goto h
cN:
	fT = *(*int64)(unsafe.Add(a, uint64(l0)))
	p7 = 32
	if guarded && uint64(fT+cm) >= m.MaxMem || !guarded && uint64(fT+cm)|(m.MemSize.Load()-uint64(fT+cm+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fT+cm))) = uint8(p7)
	kO = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cE = kO + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cE
	if uint64(kO) < 32767 {
		goto es
	}
	goto cO
cP:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[71]))) = 12
	goto cQ
U:
	qj = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(qj)
	cp = kW
	goto cR
cS:
	f2 = *(*int64)(unsafe.Add(a, uint64(l0)))
	ql = 11
	if guarded && uint64(f2+cp) >= m.MaxMem || !guarded && uint64(f2+cp)|(m.MemSize.Load()-uint64(f2+cp+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(f2+cp))) = uint8(ql)
	rk = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = rk + 1
	goto cT
}
func Fn18013(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ha, d, bY, cN, hb, bZ, cO, mc, q, hc, hd, he, S, hf, cP, hg int64
	var aM, cQ, md, hh, hi, hj, hk, hl, hm, aN, cR, hn, aO, ho, cS, hp int64
	var aP, cT, hq, aQ, cU, me, hr, fX, b0, T, fY, cV, mf, hs, fZ, ht int64
	var U, cW, mg, hu, hv, f0, hw, hx, b1, b2, V, f1, cX, mh, hy, f2 int64
	var hz, W, cY, mi, hA, hB, cZ, hC, f3, c0, hD, X, f4, c1, mj, hE int64
	var f5, hF, Y, c2, mk, hG, hH, f6, hI, l, g, ml, mm, aR, b3, c3 int64
	var mn, o, i, mo, c4, mp, hJ, Z, mq, f7, mr, ms, f8, f9, aS, c5 int64
	var hK, aT, c6, mt, hL, hM, z, c7, mu, hN, h, c8, hO, aU, c9, hP int64
	var aV, da, hQ, aW, db, mv, hR, dc, dd, hS, aX, de, hT, aY, df, mw int64
	var hU, ga, r, dg, hV, aZ, dh, mx, hW, hX, A, di, my, hY, aa, dj int64
	var hZ, a0, gb, dk, h0, a1, a2, dl, h1, a3, dm, h2, a4, dn, h3, a5 int64
	var do, mz, h4, b4, s, ab, t, dp, mA, h5, mB, ac, dq, h6, b5, dr int64
	var h7, b6, ds, mC, b7, dt, h8, b8, du, mD, h9, mE, ad, dv, mF, ia int64
	var mG, ae, dw, ib, b9, dx, ic, ca, dy, id, cb, dz, ie, cc, dA, ig int64
	var cd, dB, mH, ih, mI, a6, dC, mJ, ii, mK, a7, dD, mL, f, a8, dE int64
	var ij, a9, ik, dF, il, ba, im, in, dG, mM, io, ip, iq, ir, is, gc int64
	var u, dH, B, dI, mN, it, dJ, gd, bb, dK, iu, ce, dL, iv, cf, dM int64
	var iw, cg, dN, ix, ch, dO, mO, mP, bc, dP, mQ, iy, ci, af, ge, dQ int64
	var mR, iz, gf, iA, ag, dR, iB, bd, dS, mS, iC, gg, ah, gh, dT, iD int64
	var be, dU, iE, bf, dV, mT, iF, gi, gj, v, gk, cj, dW, mU, iG, dX int64
	var C, dY, iH, bg, iI, dZ, iJ, bh, d0, iK, bi, d1, iL, bj, d2, mV int64
	var iM, d3, ai, d4, iN, bk, d5, mW, iO, iP, D, d6, mX, iQ, aj, d7 int64
	var iR, bl, d8, iS, gl, iT, ak, gm, d9, mY, iU, E, iV, ck, ea, iW int64
	var bm, iX, eb, iY, F, gn, ec, iZ, cl, ed, i0, cm, ee, i1, cn, ef int64
	var i2, co, eg, mZ, cp, al, m0, p, bn, eh, m1, i3, am, m2, ei, i4 int64
	var bo, ej, m3, i5, i6, G, ek, m4, i7, an, el, i8, bp, em, i9, gp int64
	var ja, ao, gq, en, m5, jb, H, jc, eo, m6, jd, cq, ap, ep, je, bq int64
	var eq, m7, jf, jg, aq, er, jh, br, es, m8, ji, jj, I, jk, et, m9 int64
	var jl, ar, eu, jm, bs, ev, jn, gr, jo, as, gs, ew, na, jp, J, jq int64
	var ex, jr, bt, ey, nb, js, bu, at, ez, jt, bv, eA, nc, ju, jv, au int64
	var eB, jw, bw, eC, nd, jx, jy, av, eD, ne, jz, bx, eE, jA, cr, eF int64
	var jB, jC, jD, gt, aw, eG, nf, jE, ax, jF, eH, jG, cs, eI, jH, ct int64
	var eJ, jI, cu, eK, jJ, cv, eL, jK, cw, eM, ng, nh, by, eN, ni, jL int64
	var cx, ay, gu, eO, nj, jM, gv, jN, az, eP, jO, bz, eQ, nk, jP, gw int64
	var aA, eR, jQ, bA, eS, jR, bB, eT, nl, jS, gx, gy, w, gz, cy, eU int64
	var nm, jT, eV, K, eW, jU, bC, eX, nn, jV, jW, aB, eY, jX, bD, eZ int64
	var jY, bE, e0, no, jZ, gA, aC, e1, j0, bF, j1, e2, j2, bG, j3, e3 int64
	var np, j4, j5, j6, gB, j7, L, e4, e5, nq, j8, e6, gC, aD, e7, j9 int64
	var bH, e8, nr, ka, kb, bI, e9, kc, cz, fa, kd, cA, fb, ns, nt, nu int64
	var cB, n, gD, gE, nv, ke, fc, bJ, aE, j, gF, nw, nx, c, ny, kf int64
	var nz, kg, kh, aF, bK, fd, ki, bL, kj, nA, fe, kk, bM, nB, kl, ff int64
	var nC, km, kn, ko, gG, kp, fg, N, fh, nD, kq, x, gH, fi, kr, bN int64
	var fj, nE, ks, kt, aG, fk, ku, bO, fl, nF, kv, kw, fm, O, nG, nH int64
	var nI, P, fn, kx, cC, fo, nJ, ky, y, gI, gJ, fp, nK, nL, nM, gK int64
	var kz, kA, k, fq, bP, fr, nN, kB, fs, gL, aH, ft, nO, kC, gM, kD int64
	var kE, gN, kF, fu, cD, gO, nP, nQ, aI, fv, kG, nR, gP, nS, Q, cE int64
	var kH, fw, nT, kI, nU, cF, kJ, fx, nV, kK, kL, nW, fy, cG, kM, fz int64
	var nX, kN, nY, kO, fA, cH, kP, fB, nZ, kQ, gQ, kR, bQ, fC, n0, kS int64
	var fD, gR, aJ, fE, n1, kT, gS, kU, bR, fF, n2, kV, bS, fG, n3, kW int64
	var n4, R, fH, n5, kX, gT, kY, bT, fI, n6 int64
	var n7, n8, n9, oa, kZ, ob, oc, od, oe, of, og, oh, oi, oj, ok, ol int32
	var om, on, oo, k0, k1, op, oq, k2, k3, or, k4, k5, os, ot, k6, k7 int32
	var ou, k8, k9, la, ov, ow, lb, lc, ox, ld, oy, oz, oA, oB, le, lf int32
	var oC, oD, oE, oF, oG, oH, oI, oJ, lg, oK, oL, oM, oN, oO, oP, oQ int32
	var oR, oS, oT, oU, oV, oW, oX, oY, oZ, o0, o1, o2, o3, o4, o5, o6 int32
	var o7, o8, o9, pa, pb, pc, pd, pe, pf, pg, ph, pi, pj, pk, pl, pm int32
	var pn, po, pp, pq, pr, ps, pt, pu, pv, pw, px, py, pz, pA, pB, pC int32
	var pD, pE, pF, pG, pH, pI, lh, pJ, gU, pK, li, pL, cI, lj, gV, pM int32
	var pN, fJ, lk, pO, pP, pQ, pR, pS, pT, pU, pV, pW, pX, pY, fK, ll int32
	var pZ, p0, lm, ln, p1, p2, p3, p4, p5, p6, p7, p8, cJ, gW, lo, gX int32
	var fL, lp, p9, qa, fM, gY, gZ, qb, qc, qd, qe, qf, qg, qh, qi, qj int32
	var qk, ql, qm, qn, qo, qp, qq, lq, qr, qs, lr, qt, qu, qv, qw, qx int32
	var qy, qz, qA, qB, qC, qD, cK, fN, qE, qF, qG, qH, qI, qJ, qK, qL int32
	var qM, qN, qO, qP, qQ, qR, qS, ls, qT, qU, lt, qV, qW, qX, qY, qZ int32
	var q0, q1, q2, q3, q4, q5, q6, q7, lu, q8, q9, lv, ra, rb, rc, rd int32
	var re, rf, rg, rh, ri, rj, rk, rl, rm, rn, lw, ro, rp, lx, rq, rr int32
	var rs, rt, ru, rv, rw, rx, ry, rz, rA, rB, fO, ly, rC, rD, lz, lA int32
	var rE, rF, rG, rH, rI, rJ, rK, rL, g0, fP, lB, rM, rN, fQ, g1, g2 int32
	var rO, rP, rQ, rR, rS, rT, rU, rV, rW, rX, rY, rZ, lC, r0, g3, r1 int32
	var lD, r2, cL, lE, g4, r3, r4, fR, lF, r5, r6, r7, r8, r9, sa, sb int32
	var sc, sd, lG, e, aK, bU, se, sf, g5, aL, bV, bW, cM, g6, lH, lI int32
	var sg, sh, lJ, lK, si, sj, sk, sl, sm, lL, lM, sn, so, sp, sq, sr int32
	var ss, st, su, lN, lO, sv, sw, lP, lQ, lR, sx, sy, sz, sA, sB, sC int32
	var fS, lS, bX, sD, lT, sE, lU, lV, lW, g7, sF, sG, sH, sI, sJ, sK int32
	var g8, sL, sM, fT, sN, sO, sP, sQ, sR, sS, g9, lX, fU, sT, sU, sV int32
	var sW, lY, sX, sY, sZ, s0, s1, fV, lZ, s2, s3, l5, s4, s5, l6, l7 int32
	var s6, s7, s8, fW, l8, s9, ta, l9, ma, mb, tb, tc, td, te, tf, tg int32
	var th int32
	ha = m.G0
	d = ha - 144
	m.G0 = d
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l2)+24)) = l4
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	bY = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if 32767 < uint64(bY) {
		goto D
	}
	cN = *(*int64)(unsafe.Add(a, uint64(l0)))
	n7 = 3
	if guarded && uint64(cN+bY) >= m.MaxMem || !guarded && uint64(cN+bY)|(m.MemSize.Load()-uint64(cN+bY+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cN+bY))) = uint8(n7)
	hb = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bZ = hb + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bZ
	if 32766 < uint64(hb) {
		goto D
	}
	cO = *(*int64)(unsafe.Add(a, uint64(l0)))
	n8 = 64
	if guarded && uint64(cO+bZ) >= m.MaxMem || !guarded && uint64(cO+bZ)|(m.MemSize.Load()-uint64(cO+bZ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cO+bZ))) = uint8(n8)
	mc = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = mc + 1
ao:
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[100]))) >= 1<<48 {
		panic(oob{})
	}
	oa = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[101])))
	kZ = oa + 1
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[101]))) = kZ
	if !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+228)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l2)+224)) = kZ
	q = l4 << 1
	ob = base.B2i32(l4 == 0)
	if l4 == 0 {
		goto E
	}
	hc = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if uint64(hc) <= 32767 {
		goto ap
	}
	og = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[102]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(og)
	oh = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[101])))
	hl = 1
	if uint64(q) <= uint64(hl) {
		goto aq
	}
	hm = q
ar:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[101]))) = oh + base.I32_wrap_i64(hm)
E:
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[104]))) >= 1<<48 {
		panic(oob{})
	}
	oi = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[100])))
	if uint32(oi) < 8 {
		goto as
	}
at:
	aN = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if uint64(aN) <= 32767 {
		goto au
	}
	ho = aN
av:
	ok = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[102]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(ok)
	fX = ho
F:
	oo = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[102]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(oo)
	b0 = fX
aw:
	k0 = base.I32_wrap_i64(q)
	if 64 <= uint64(l4) {
		goto ax
	}
	U = b0
	k3 = k0
ay:
	if 32767 < uint64(U) {
		hv = U
		goto G
	}
	cW = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(cW+U) >= m.MaxMem || !guarded && uint64(cW+U)|(m.MemSize.Load()-uint64(cW+U+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cW+U))) = uint8(k3)
	mg = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hu = mg + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hu
	f0 = hu
az:
	if l4 == 0 {
		goto aA
	}
	hw = 1
	if uint64(q) <= uint64(hw) {
		goto aB
	}
	hx = q
aC:
	b1 = f0
	b2 = 0
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k4 = base.I32_wrap_i64(b2)
	if 128 <= uint64(b2) {
		goto aE
	}
	W = b1
	k7 = k4
aF:
	if 32767 < uint64(W) {
		hB = W
		goto H
	}
	cY = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(cY+W) >= m.MaxMem || !guarded && uint64(cY+W)|(m.MemSize.Load()-uint64(cY+W+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cY+W))) = uint8(k7)
	mi = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hA = mi + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hA
	cZ = hA
aG:
	hC = b2 + 1
	if hC != hx {
		b1 = cZ
		b2 = hC
		goto aD
	}
	f3 = q - 1
	k8 = base.I32_wrap_i64(f3)
	if uint64(f3) < 128 {
		Y = cZ
		lc = k8
		goto aH
	}
	c0 = cZ
	hD = f3
	k9 = k8
aI:
	if 32767 < uint64(c0) {
		hH = c0
		goto I
	}
	X = c0
	f4 = hD
	la = k9
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(X) <= 32767 {
		goto aK
	}
	ow = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[102]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(ow)
	f5 = X
aL:
	hF = int64(uint64(f4) >> 7)
	lb = base.I32_wrap_i64(hF)
	if base.B2i32(uint64(f4) < 16384) == 0 {
		X = f5
		f4 = hF
		la = lb
		goto aJ
	}
	Y = f5
	lc = lb
aH:
	if 32767 < uint64(Y) {
		hH = Y
		goto I
	}
	c2 = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(c2+Y) >= m.MaxMem || !guarded && uint64(c2+Y)|(m.MemSize.Load()-uint64(c2+Y+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c2+Y))) = uint8(lc)
	mk = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hG = mk + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hG
	f6 = hG
aM:
	if ob == 0 {
		goto aN
	}
	bT = f6
aO:
	if uint64(bT) <= 32767 {
		goto aP
	}
	tg = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[102]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(tg)
aQ:
	th = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[101])))
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[101]))) = th - 1
	m.G0 = d + 144
	m.StepsLeft = b
	return
D:
	n9 = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[102]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(n9)
	goto ao
ap:
	hd = 1
	if uint64(q) <= uint64(hd) {
		goto aR
	}
	he = q
aS:
	S = hc
	hf = he
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 32767 < uint64(S) {
		hi = S
		goto J
	}
	cP = *(*int64)(unsafe.Add(a, uint64(l0)))
	oc = 2
	if guarded && uint64(cP+S) >= m.MaxMem || !guarded && uint64(cP+S)|(m.MemSize.Load()-uint64(cP+S+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cP+S))) = uint8(oc)
	hg = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aM = hg + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aM
	if 32766 < uint64(hg) {
		hi = aM
		goto J
	}
	cQ = *(*int64)(unsafe.Add(a, uint64(l0)))
	od = 64
	if guarded && uint64(cQ+aM) >= m.MaxMem || !guarded && uint64(cQ+aM)|(m.MemSize.Load()-uint64(cQ+aM+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cQ+aM))) = uint8(od)
	md = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hh = md + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hh
	hj = hh
aU:
	of = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[101])))
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[101]))) = of + 1
	hk = hf - 1
	if hk != 0 {
		S = hj
		hf = hk
		goto aT
	}
	goto E
aR:
	he = hd
	goto aS
J:
	oe = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[102]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(oe)
	hj = hi
	goto aU
aq:
	hm = hl
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[100]))) = 8
	goto at
aV:
	cS = *(*int64)(unsafe.Add(a, uint64(l0)))
	ol = 8
	if guarded && uint64(cS+aO) >= m.MaxMem || !guarded && uint64(cS+aO)|(m.MemSize.Load()-uint64(cS+aO+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cS+aO))) = uint8(ol)
	hp = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aP = hp + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aP
	if 32766 < uint64(hp) {
		fX = aP
		goto F
	}
	cT = *(*int64)(unsafe.Add(a, uint64(l0)))
	om = 167
	if guarded && uint64(cT+aP) >= m.MaxMem || !guarded && uint64(cT+aP)|(m.MemSize.Load()-uint64(cT+aP+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cT+aP))) = uint8(om)
	hq = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aQ = hq + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aQ
	if 32766 < uint64(hq) {
		fX = aQ
		goto F
	}
	cU = *(*int64)(unsafe.Add(a, uint64(l0)))
	on = 14
	if guarded && uint64(cU+aQ) >= m.MaxMem || !guarded && uint64(cU+aQ)|(m.MemSize.Load()-uint64(cU+aQ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cU+aQ))) = uint8(on)
	me = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hr = me + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hr
	b0 = hr
	goto aw
au:
	cR = *(*int64)(unsafe.Add(a, uint64(l0)))
	oj = 32
	if guarded && uint64(cR+aN) >= m.MaxMem || !guarded && uint64(cR+aN)|(m.MemSize.Load()-uint64(cR+aN+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cR+aN))) = uint8(oj)
	hn = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aO = hn + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aO
	if uint64(hn) < 32767 {
		goto aV
	}
	ho = aO
	goto av
G:
	or = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[102]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(or)
	f0 = hv
	goto az
ax:
	if 32767 < uint64(b0) {
		hv = b0
		goto G
	}
	T = b0
	fY = q
	k1 = k0
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(T) <= 32767 {
		goto aX
	}
	oq = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[102]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(oq)
	fZ = T
aY:
	ht = int64(uint64(fY) >> 7)
	k2 = base.I32_wrap_i64(ht)
	if base.B2i32(uint64(fY) < 16384) == 0 {
		T = fZ
		fY = ht
		k1 = k2
		goto aW
	}
	U = fZ
	k3 = k2
	goto ay
aX:
	cV = *(*int64)(unsafe.Add(a, uint64(l0)))
	op = k1 | 128
	if guarded && uint64(cV+T) >= m.MaxMem || !guarded && uint64(cV+T)|(m.MemSize.Load()-uint64(cV+T+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cV+T))) = uint8(op)
	mf = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hs = mf + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hs
	fZ = hs
	goto aY
I:
	ox = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[102]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(ox)
	f6 = hH
	goto aM
aA:
	c0 = f0
	hD = -1
	k9 = 255
	goto aI
aB:
	hx = hw
	goto aC
H:
	ou = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[102]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(ou)
	cZ = hB
	goto aG
aE:
	if 32767 < uint64(b1) {
		hB = b1
		goto H
	}
	V = b1
	f1 = b2
	k5 = k4
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(V) <= 32767 {
		goto a0
	}
	ot = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[102]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(ot)
	f2 = V
a1:
	hz = int64(uint64(f1) >> 7)
	k6 = base.I32_wrap_i64(hz)
	if base.B2i32(uint64(f1) < 16384) == 0 {
		V = f2
		f1 = hz
		k5 = k6
		goto aZ
	}
	W = f2
	k7 = k6
	goto aF
a0:
	cX = *(*int64)(unsafe.Add(a, uint64(l0)))
	os = k5 | 128
	if guarded && uint64(cX+V) >= m.MaxMem || !guarded && uint64(cX+V)|(m.MemSize.Load()-uint64(cX+V+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cX+V))) = uint8(os)
	mh = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hy = mh + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hy
	f2 = hy
	goto a1
aK:
	c1 = *(*int64)(unsafe.Add(a, uint64(l0)))
	ov = la | 128
	if guarded && uint64(c1+X) >= m.MaxMem || !guarded && uint64(c1+X)|(m.MemSize.Load()-uint64(c1+X+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c1+X))) = uint8(ov)
	mj = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hE = mj + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hE
	f5 = hE
	goto aL
aN:
	hI = l2 + 32
	l = l2 + 160
	g = l0 - -64
	if !guarded && m.MemSize.Load() < uint64(_consts[105]) {
		panic(oob{})
	}
	ml = *(*int64)(unsafe.Add(a, _consts[106]))
	if !guarded && m.MemSize.Load() < uint64(_consts[107]) {
		panic(oob{})
	}
	mm = *(*int64)(unsafe.Add(a, _consts[105]))
	if guarded {
		if uint64(l3) >= m.MaxMem {
			panic(oob{})
		}
	}
	aR = f6
	b3 = 0
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(l3+b3)|(m.MemSize.Load()-uint64(l3+b3+1)) >= 1<<48 {
		panic(oob{})
	}
	ld = int32(*(*uint8)(unsafe.Add(a, uint64(l3+b3))))
	if uint64(aR) <= 32767 {
		goto a3
	}
	oz = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[102]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(oz)
a4:
	o = base.I64_extend_i32_u(ld) & 255
	oA = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[108]))) = uint8(oA)
	*(*int64)(unsafe.Add(a, uint64(l0+7832))) = ml
	*(*int64)(unsafe.Add(a, uint64(l0+7840))) = mm
	oB = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[101])))
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[101]))) = oB - 1
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+int64(_consts[109]))) >= 1<<48 {
		panic(oob{})
	}
	le = int32(*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[110]))))
	if le != 0 {
		goto o
	}
	lf = ld & 255
	if 15 < uint32(lf) {
		goto o
	}
	oC = int32(*(*uint16)(unsafe.Add(a, uint64(l0)+488)))
	if int32(uint32(oC)>>(uint(lf)%32))&1 == 0 {
		goto o
	}
	i = l0 + 104 + o*24
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+17)) >= 1<<48 {
		panic(oob{})
	}
	oD = int32(*(*uint8)(unsafe.Add(a, uint64(i)+16)))
	*(*uint8)(unsafe.Add(a, uint64(l0)+96)) = uint8(oD)
	mo = *(*int64)(unsafe.Add(a, uint64(i)))
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g))) = mo
	c4 = 8
	mp = *(*int64)(unsafe.Add(a, uint64(i+c4)))
	if !guarded && uint64(g+c4)|(m.MemSize.Load()-uint64(g+c4+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+c4))) = mp
	if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+19)) >= 1<<48 {
		panic(oob{})
	}
	oE = int32(*(*uint8)(unsafe.Add(a, uint64(i)+18)))
	oF = oE & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+98)) = uint8(oF)
	oG = int32(*(*uint8)(unsafe.Add(a, uint64(i)+17)))
	oH = oG & 1
	*(*uint8)(unsafe.Add(a, uint64(l0)+97)) = uint8(oH)
	if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+20)) >= 1<<48 {
		panic(oob{})
	}
	oI = int32(*(*uint8)(unsafe.Add(a, uint64(i)+19)))
	lg = oI
a5:
	oK = lg & 1
	*(*uint8)(unsafe.Add(a, uint64(l0)+99)) = uint8(oK)
	Z = l + o<<2
	if guarded && uint64(Z) >= m.MaxMem || !guarded && uint64(Z)|(m.MemSize.Load()-uint64(Z+4)) >= 1<<48 {
		panic(oob{})
	}
	mq = int64(*(*uint32)(unsafe.Add(a, uint64(Z))))
	f7 = mq * 56
	mr = *(*int64)(unsafe.Add(a, uint64(l2)))
	if le != 0 {
		goto a6
	}
	f8 = o
a7:
	f9 = mr + f7
	oL = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[100])))
	if uint32(oL) < 2 {
		goto a8
	}
a9:
	aS = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if 32767 < uint64(aS) {
		hM = aS
		goto K
	}
	c5 = *(*int64)(unsafe.Add(a, uint64(l0)))
	oM = 32
	if guarded && uint64(c5+aS) >= m.MaxMem || !guarded && uint64(c5+aS)|(m.MemSize.Load()-uint64(c5+aS+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c5+aS))) = uint8(oM)
	hK = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aT = hK + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aT
	if 32766 < uint64(hK) {
		hM = aT
		goto K
	}
	c6 = *(*int64)(unsafe.Add(a, uint64(l0)))
	oN = 2
	if guarded && uint64(c6+aT) >= m.MaxMem || !guarded && uint64(c6+aT)|(m.MemSize.Load()-uint64(c6+aT+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c6+aT))) = uint8(oN)
	mt = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hL = mt + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hL
	z = hL
ba:
	oP = int32(*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[102]))))
	if oP == 0 {
		h = z
		goto L
	}
	if uint64(z) <= 32767 {
		goto bb
	}
	oR = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(oR)
	h = z
L:
	oS = int32(*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[111]))))
	if oS != 0 {
		goto bc
	}
	if 32767 < uint64(h) {
		ga = h
		goto p
	}
	dd = *(*int64)(unsafe.Add(a, uint64(l0)))
	oY = 40
	if guarded && uint64(dd+h) >= m.MaxMem || !guarded && uint64(dd+h)|(m.MemSize.Load()-uint64(dd+h+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dd+h))) = uint8(oY)
	hS = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aX = hS + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aX
	if 32766 < uint64(hS) {
		ga = aX
		goto p
	}
	de = *(*int64)(unsafe.Add(a, uint64(l0)))
	oZ = 2
	if guarded && uint64(de+aX) >= m.MaxMem || !guarded && uint64(de+aX)|(m.MemSize.Load()-uint64(de+aX+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(de+aX))) = uint8(oZ)
	hT = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aY = hT + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aY
	if 32766 < uint64(hT) {
		ga = aY
		goto p
	}
	df = *(*int64)(unsafe.Add(a, uint64(l0)))
	o0 = 0
	if guarded && uint64(df+aY) >= m.MaxMem || !guarded && uint64(df+aY)|(m.MemSize.Load()-uint64(df+aY+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(df+aY))) = uint8(o0)
	mw = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hU = mw + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hU
	r = hU
q:
	o2 = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[100])))
	if o2 == 0 {
		goto bd
	}
be:
	if 32767 < uint64(r) {
		hX = r
		goto M
	}
	dg = *(*int64)(unsafe.Add(a, uint64(l0)))
	o3 = 32
	if guarded && uint64(dg+r) >= m.MaxMem || !guarded && uint64(dg+r)|(m.MemSize.Load()-uint64(dg+r+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dg+r))) = uint8(o3)
	hV = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aZ = hV + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aZ
	if 32766 < uint64(hV) {
		hX = aZ
		goto M
	}
	dh = *(*int64)(unsafe.Add(a, uint64(l0)))
	o4 = 1
	if guarded && uint64(dh+aZ) >= m.MaxMem || !guarded && uint64(dh+aZ)|(m.MemSize.Load()-uint64(dh+aZ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dh+aZ))) = uint8(o4)
	mx = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hW = mx + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hW
	A = hW
bf:
	o6 = int32(*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[102]))))
	if o6 != 0 {
		goto bg
	}
	aa = A
bh:
	if 32767 < uint64(aa) {
		gb = aa
		goto N
	}
	dj = *(*int64)(unsafe.Add(a, uint64(l0)))
	o8 = 41
	if guarded && uint64(dj+aa) >= m.MaxMem || !guarded && uint64(dj+aa)|(m.MemSize.Load()-uint64(dj+aa+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dj+aa))) = uint8(o8)
	hZ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a0 = hZ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a0
	if uint64(hZ) < 32767 {
		goto bi
	}
	gb = a0
N:
	o9 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(o9)
	b4 = gb
	s = l0 + 7868
k:
	pg = 0
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(s))) = uint8(pg)
	ab = b4
	t = s
bj:
	ph = int32(*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[102]))))
	if ph == 0 {
		ac = ab
		goto O
	}
	if uint64(ab) <= 32767 {
		goto bk
	}
	pj = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(pj)
	mB = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ac = mB
O:
	if 32767 < uint64(ac) {
		goto r
	}
	dq = *(*int64)(unsafe.Add(a, uint64(l0)))
	pk = 41
	if guarded && uint64(dq+ac) >= m.MaxMem || !guarded && uint64(dq+ac)|(m.MemSize.Load()-uint64(dq+ac+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dq+ac))) = uint8(pk)
	h6 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	b5 = h6 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = b5
	if 32766 < uint64(h6) {
		goto r
	}
	dr = *(*int64)(unsafe.Add(a, uint64(l0)))
	pl = 3
	if guarded && uint64(dr+b5) >= m.MaxMem || !guarded && uint64(dr+b5)|(m.MemSize.Load()-uint64(dr+b5+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dr+b5))) = uint8(pl)
	h7 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	b6 = h7 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = b6
	if 32766 < uint64(h7) {
		goto r
	}
	ds = *(*int64)(unsafe.Add(a, uint64(l0)))
	pm = 0
	if guarded && uint64(ds+b6) >= m.MaxMem || !guarded && uint64(ds+b6)|(m.MemSize.Load()-uint64(ds+b6+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ds+b6))) = uint8(pm)
	mC = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = mC + 1
bl:
	po = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[100])))
	if po == 0 {
		goto bm
	}
bn:
	b7 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if 32767 < uint64(b7) {
		goto P
	}
	dt = *(*int64)(unsafe.Add(a, uint64(l0)))
	pp = 32
	if guarded && uint64(dt+b7) >= m.MaxMem || !guarded && uint64(dt+b7)|(m.MemSize.Load()-uint64(dt+b7+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dt+b7))) = uint8(pp)
	h8 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	b8 = h8 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = b8
	if 32766 < uint64(h8) {
		goto P
	}
	du = *(*int64)(unsafe.Add(a, uint64(l0)))
	pq = 1
	if guarded && uint64(du+b8) >= m.MaxMem || !guarded && uint64(du+b8)|(m.MemSize.Load()-uint64(du+b8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(du+b8))) = uint8(pq)
	mD = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	h9 = mD + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = h9
	ad = h9
bo:
	ps = int32(*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[102]))))
	if ps == 0 {
		ae = ad
		goto Q
	}
	if uint64(ad) <= 32767 {
		goto bp
	}
	pu = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(pu)
	mG = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ae = mG
Q:
	if 32767 < uint64(ae) {
		goto f
	}
	dw = *(*int64)(unsafe.Add(a, uint64(l0)))
	pv = 41
	if guarded && uint64(dw+ae) >= m.MaxMem || !guarded && uint64(dw+ae)|(m.MemSize.Load()-uint64(dw+ae+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dw+ae))) = uint8(pv)
	ib = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	b9 = ib + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = b9
	if 32766 < uint64(ib) {
		goto f
	}
	dx = *(*int64)(unsafe.Add(a, uint64(l0)))
	pw = 3
	if guarded && uint64(dx+b9) >= m.MaxMem || !guarded && uint64(dx+b9)|(m.MemSize.Load()-uint64(dx+b9+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dx+b9))) = uint8(pw)
	ic = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ca = ic + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ca
	if 32767 <= uint64(ic) {
		goto f
	}
	dy = *(*int64)(unsafe.Add(a, uint64(l0)))
	px = 248
	if guarded && uint64(dy+ca) >= m.MaxMem || !guarded && uint64(dy+ca)|(m.MemSize.Load()-uint64(dy+ca+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dy+ca))) = uint8(px)
	id = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cb = id + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cb
	if 32766 < uint64(id) {
		goto f
	}
	dz = *(*int64)(unsafe.Add(a, uint64(l0)))
	py = 244
	if guarded && uint64(dz+cb) >= m.MaxMem || !guarded && uint64(dz+cb)|(m.MemSize.Load()-uint64(dz+cb+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dz+cb))) = uint8(py)
	ie = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cc = ie + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cc
	if 32766 < uint64(ie) {
		goto f
	}
	dA = *(*int64)(unsafe.Add(a, uint64(l0)))
	pz = 190
	if guarded && uint64(dA+cc) >= m.MaxMem || !guarded && uint64(dA+cc)|(m.MemSize.Load()-uint64(dA+cc+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dA+cc))) = uint8(pz)
	ig = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cd = ig + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cd
	if 32767 <= uint64(ig) {
		goto f
	}
	dB = *(*int64)(unsafe.Add(a, uint64(l0)))
	pA = 4
	if guarded && uint64(dB+cd) >= m.MaxMem || !guarded && uint64(dB+cd)|(m.MemSize.Load()-uint64(dB+cd+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dB+cd))) = uint8(pA)
	mH = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ih = mH + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ih
	a6 = ih
bq:
	if uint64(a6) <= 32767 {
		goto br
	}
	pD = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(pD)
	mK = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a7 = mK
bs:
	if uint64(a7) <= 32767 {
		goto bt
	}
	pF = 0
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(t))) = uint8(pF)
bu:
	pG = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[100])))
	if uint32(pG) < 3 {
		goto bv
	}
bw:
	f = f9 + 674064
	a8 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if uint64(a8) <= 32767 {
		goto bx
	}
	ik = a8
by:
	pI = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(pI)
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+40)) >= 1<<48 {
		panic(oob{})
	}
	lh = int32(*(*uint16)(unsafe.Add(a, uint64(f)+38)))
	ip = base.I64_extend_i32_u(lh) & 65535
	iq = ik
	ir = f9 + 674102
	li = lh
bz:
	pL = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(pL)
	is = ip
	gc = iq
	u = ir
	cI = li
bA:
	lj = 0
	if base.B2i32(cI&64 == lj)&base.B2i32(uint32(cI&65535) <= 127) == lj {
		goto bB
	}
	bb = gc
	lk = cI
bC:
	if uint64(bb) < 32768 {
		goto bD
	}
bE:
	pP = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(pP)
s:
	pU = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(pU)
bF:
	pV = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[101])))
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[101]))) = pV + 1
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	mP = *(*int64)(unsafe.Add(a, uint64(f)))
	m.StepsLeft = b - 1
	Fn18011(m, l0, mP, 66)
	a = m.M
	b = m.StepsLeft
	bc = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if uint64(bc) <= 32767 {
		goto bG
	}
	pX = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(pX)
	ci = bc
bH:
	pY = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[101])))
	fK = pY - 1
	if 128 <= uint32(fK) {
		goto bI
	}
	ag = ci
	ln = fK
bJ:
	if 32768 <= uint64(ag) {
		gg = ag
		goto t
	}
	dR = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(dR+ag) >= m.MaxMem || !guarded && uint64(dR+ag)|(m.MemSize.Load()-uint64(dR+ag+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dR+ag))) = uint8(ln)
	iB = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bd = iB + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bd
	if 32766 < uint64(iB) {
		gg = bd
		goto t
	}
	dS = *(*int64)(unsafe.Add(a, uint64(l0)))
	p1 = 11
	if guarded && uint64(dS+bd) >= m.MaxMem || !guarded && uint64(dS+bd)|(m.MemSize.Load()-uint64(dS+bd+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dS+bd))) = uint8(p1)
	mS = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	iC = mS + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = iC
	ah = iC
bK:
	p3 = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[101])))
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[101]))) = p3 - 1
	p4 = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[100])))
	if uint32(p4) < 11 {
		goto bL
	}
bM:
	gh = int64(1) << (uint(f8) % 64)
	if 32767 < uint64(ah) {
		gi = ah
		goto u
	}
	dT = *(*int64)(unsafe.Add(a, uint64(l0)))
	p5 = 32
	if guarded && uint64(dT+ah) >= m.MaxMem || !guarded && uint64(dT+ah)|(m.MemSize.Load()-uint64(dT+ah+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dT+ah))) = uint8(p5)
	iD = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	be = iD + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = be
	if 32767 <= uint64(iD) {
		gi = be
		goto u
	}
	dU = *(*int64)(unsafe.Add(a, uint64(l0)))
	p6 = 11
	if guarded && uint64(dU+be) >= m.MaxMem || !guarded && uint64(dU+be)|(m.MemSize.Load()-uint64(dU+be+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dU+be))) = uint8(p6)
	iE = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bf = iE + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bf
	if 32766 < uint64(iE) {
		gi = bf
		goto u
	}
	dV = *(*int64)(unsafe.Add(a, uint64(l0)))
	p7 = 66
	if guarded && uint64(dV+bf) >= m.MaxMem || !guarded && uint64(dV+bf)|(m.MemSize.Load()-uint64(dV+bf+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dV+bf))) = uint8(p7)
	mT = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	iF = mT + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = iF
	gj = iF
bN:
	cJ = base.I32_wrap_i64(gh)
	gW = cJ & 64
	lo = base.B2i32(gW == 0) & base.B2i32(uint64(f8) < 7)
	if lo != 0 {
		goto bO
	}
	v = gj
	gk = gh
	gX = gW
	fL = cJ
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = gk >> 7
	if cj == -1 {
		goto bP
	}
	lp = 0
bQ:
	if lp != 0 {
		C = v
		gZ = fL
		goto S
	}
	if uint64(v) <= 32767 {
		goto bR
	}
	qa = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(qa)
	dX = v
bS:
	fM = base.I32_wrap_i64(cj)
	gY = fM & 64
	if 127 < uint64(cj) {
		v = dX
		gk = cj
		gX = gY
		fL = fM
		goto R
	}
	if gY != 0 {
		v = dX
		gk = cj
		gX = gY
		fL = fM
		goto R
	}
	C = dX
	gZ = fM
S:
	if uint64(C) < 32768 {
		goto bT
	}
	iI = C
bU:
	qc = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(qc)
	d3 = iI
v:
	qh = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(qh)
	ai = d3
bV:
	qi = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[101])))
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[101]))) = qi + 1
	qj = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[100])))
	if qj == 0 {
		goto bW
	}
bX:
	if 32767 < uint64(ai) {
		iP = ai
		goto T
	}
	d4 = *(*int64)(unsafe.Add(a, uint64(l0)))
	qk = 32
	if guarded && uint64(d4+ai) >= m.MaxMem || !guarded && uint64(d4+ai)|(m.MemSize.Load()-uint64(d4+ai+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d4+ai))) = uint8(qk)
	iN = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bk = iN + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bk
	if 32766 < uint64(iN) {
		iP = bk
		goto T
	}
	d5 = *(*int64)(unsafe.Add(a, uint64(l0)))
	ql = 1
	if guarded && uint64(d5+bk) >= m.MaxMem || !guarded && uint64(d5+bk)|(m.MemSize.Load()-uint64(d5+bk+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d5+bk))) = uint8(ql)
	mW = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	iO = mW + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = iO
	D = iO
bY:
	qn = int32(*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[102]))))
	if qn != 0 {
		goto bZ
	}
	aj = D
b0:
	if 32767 < uint64(aj) {
		ck = aj
		goto l
	}
	d7 = *(*int64)(unsafe.Add(a, uint64(l0)))
	qp = 40
	if guarded && uint64(d7+aj) >= m.MaxMem || !guarded && uint64(d7+aj)|(m.MemSize.Load()-uint64(d7+aj+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d7+aj))) = uint8(qp)
	iR = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bl = iR + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bl
	if 32766 < uint64(iR) {
		ck = bl
		goto l
	}
	d8 = *(*int64)(unsafe.Add(a, uint64(l0)))
	qq = 2
	if guarded && uint64(d8+bl) >= m.MaxMem || !guarded && uint64(d8+bl)|(m.MemSize.Load()-uint64(d8+bl+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d8+bl))) = uint8(qq)
	iS = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	gl = iS + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = gl
	if 32766 < uint64(iS) {
		ck = gl
		goto l
	}
	iT = f7 + 674096
	ak = gl
	gm = iT
	lq = base.I32_wrap_i64(iT)
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(ak) <= 32767 {
		goto b2
	}
	qs = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(qs)
	E = ak
b3:
	iV = int64(uint64(gm) >> 7)
	lr = base.I32_wrap_i64(iV)
	if base.B2i32(uint64(gm) < 16384) == 0 {
		ak = E
		gm = iV
		lq = lr
		goto b1
	}
	if uint64(E) < 32768 {
		goto b4
	}
	ck = E
l:
	qt = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(qt)
	iX = ck
b5:
	qu = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(qu)
	cp = iX
	al = hI + o<<3
w:
	if guarded && uint64(al) >= m.MaxMem || !guarded && uint64(al)|(m.MemSize.Load()-uint64(al+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(al))) = cp
	qD = int32(*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))))
	if qD != 0 {
		goto b6
	}
b7:
	bn = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if uint64(bn) <= 32767 {
		goto b8
	}
	qK = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(qK)
	am = bn
b9:
	m2 = *(*int64)(unsafe.Add(a, uint64(f)))
	qL = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[100])))
	if qL == 0 {
		goto ca
	}
cb:
	if 32767 < uint64(am) {
		i6 = am
		goto U
	}
	ei = *(*int64)(unsafe.Add(a, uint64(l0)))
	qM = 32
	if guarded && uint64(ei+am) >= m.MaxMem || !guarded && uint64(ei+am)|(m.MemSize.Load()-uint64(ei+am+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ei+am))) = uint8(qM)
	i4 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bo = i4 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bo
	if 32766 < uint64(i4) {
		i6 = bo
		goto U
	}
	ej = *(*int64)(unsafe.Add(a, uint64(l0)))
	qN = 1
	if guarded && uint64(ej+bo) >= m.MaxMem || !guarded && uint64(ej+bo)|(m.MemSize.Load()-uint64(ej+bo+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ej+bo))) = uint8(qN)
	m3 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	i5 = m3 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = i5
	G = i5
cc:
	qP = int32(*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[102]))))
	if qP != 0 {
		goto cd
	}
	an = G
ce:
	if 32767 < uint64(an) {
		cq = an
		goto h
	}
	el = *(*int64)(unsafe.Add(a, uint64(l0)))
	qR = 41
	if guarded && uint64(el+an) >= m.MaxMem || !guarded && uint64(el+an)|(m.MemSize.Load()-uint64(el+an+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(el+an))) = uint8(qR)
	i8 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bp = i8 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bp
	if 32766 < uint64(i8) {
		cq = bp
		goto h
	}
	em = *(*int64)(unsafe.Add(a, uint64(l0)))
	qS = 3
	if guarded && uint64(em+bp) >= m.MaxMem || !guarded && uint64(em+bp)|(m.MemSize.Load()-uint64(em+bp+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(em+bp))) = uint8(qS)
	i9 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	gp = i9 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = gp
	if 32766 < uint64(i9) {
		cq = gp
		goto h
	}
	ja = f7 + 674072
	ao = gp
	gq = ja
	ls = base.I32_wrap_i64(ja)
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(ao) <= 32767 {
		goto cg
	}
	qU = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(qU)
	H = ao
ch:
	jc = int64(uint64(gq) >> 7)
	lt = base.I32_wrap_i64(jc)
	if base.B2i32(uint64(gq) < 16384) == 0 {
		ao = H
		gq = jc
		ls = lt
		goto cf
	}
	if 32767 < uint64(H) {
		cq = H
		goto h
	}
	eo = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(eo+H) >= m.MaxMem || !guarded && uint64(eo+H)|(m.MemSize.Load()-uint64(eo+H+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eo+H))) = uint8(lt)
	m6 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jd = m6 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jd
	ap = jd
ci:
	qW = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[100])))
	if uint32(qW) < 10 {
		goto cj
	}
ck:
	if 32767 < uint64(ap) {
		jg = ap
		goto V
	}
	ep = *(*int64)(unsafe.Add(a, uint64(l0)))
	qX = 34
	if guarded && uint64(ep+ap) >= m.MaxMem || !guarded && uint64(ep+ap)|(m.MemSize.Load()-uint64(ep+ap+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ep+ap))) = uint8(qX)
	je = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bq = je + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bq
	if 32766 < uint64(je) {
		jg = bq
		goto V
	}
	eq = *(*int64)(unsafe.Add(a, uint64(l0)))
	qY = 10
	if guarded && uint64(eq+bq) >= m.MaxMem || !guarded && uint64(eq+bq)|(m.MemSize.Load()-uint64(eq+bq+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eq+bq))) = uint8(qY)
	m7 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jf = m7 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jf
	aq = jf
cl:
	q0 = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[100])))
	if q0 == 0 {
		goto cm
	}
cn:
	if 32767 < uint64(aq) {
		jj = aq
		goto W
	}
	er = *(*int64)(unsafe.Add(a, uint64(l0)))
	q1 = 32
	if guarded && uint64(er+aq) >= m.MaxMem || !guarded && uint64(er+aq)|(m.MemSize.Load()-uint64(er+aq+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(er+aq))) = uint8(q1)
	jh = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	br = jh + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = br
	if 32766 < uint64(jh) {
		jj = br
		goto W
	}
	es = *(*int64)(unsafe.Add(a, uint64(l0)))
	q2 = 1
	if guarded && uint64(es+br) >= m.MaxMem || !guarded && uint64(es+br)|(m.MemSize.Load()-uint64(es+br+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(es+br))) = uint8(q2)
	m8 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ji = m8 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ji
	I = ji
co:
	jk = int64(uint64(m2)>>6) & 16320
	q4 = int32(*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[102]))))
	if q4 != 0 {
		goto cp
	}
	ar = I
cq:
	if 32767 < uint64(ar) {
		bu = ar
		goto g
	}
	eu = *(*int64)(unsafe.Add(a, uint64(l0)))
	q6 = 41
	if guarded && uint64(eu+ar) >= m.MaxMem || !guarded && uint64(eu+ar)|(m.MemSize.Load()-uint64(eu+ar+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eu+ar))) = uint8(q6)
	jm = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bs = jm + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bs
	if 32766 < uint64(jm) {
		bu = bs
		goto g
	}
	ev = *(*int64)(unsafe.Add(a, uint64(l0)))
	q7 = 3
	if guarded && uint64(ev+bs) >= m.MaxMem || !guarded && uint64(ev+bs)|(m.MemSize.Load()-uint64(ev+bs+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ev+bs))) = uint8(q7)
	jn = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	gr = jn + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = gr
	if 32766 < uint64(jn) {
		bu = gr
		goto g
	}
	jo = jk + 592160
	as = gr
	gs = jo
	lu = base.I32_wrap_i64(jo)
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(as) <= 32767 {
		goto cs
	}
	q9 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(q9)
	J = as
ct:
	jq = int64(uint64(gs) >> 7)
	lv = base.I32_wrap_i64(jq)
	if base.B2i32(uint64(gs) < 16384) == 0 {
		as = J
		gs = jq
		lu = lv
		goto cr
	}
	if 32768 <= uint64(J) {
		bu = J
		goto g
	}
	ex = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(ex+J) >= m.MaxMem || !guarded && uint64(ex+J)|(m.MemSize.Load()-uint64(ex+J+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ex+J))) = uint8(lv)
	jr = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bt = jr + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bt
	if 32766 < uint64(jr) {
		bu = bt
		goto g
	}
	ey = *(*int64)(unsafe.Add(a, uint64(l0)))
	ra = 82
	if guarded && uint64(ey+bt) >= m.MaxMem || !guarded && uint64(ey+bt)|(m.MemSize.Load()-uint64(ey+bt+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ey+bt))) = uint8(ra)
	nb = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	js = nb + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = js
	at = js
cu:
	rc = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[100])))
	if uint32(rc) < 10 {
		goto cv
	}
cw:
	if 32767 < uint64(at) {
		jv = at
		goto X
	}
	ez = *(*int64)(unsafe.Add(a, uint64(l0)))
	rd = 32
	if guarded && uint64(ez+at) >= m.MaxMem || !guarded && uint64(ez+at)|(m.MemSize.Load()-uint64(ez+at+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ez+at))) = uint8(rd)
	jt = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bv = jt + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bv
	if 32766 < uint64(jt) {
		jv = bv
		goto X
	}
	eA = *(*int64)(unsafe.Add(a, uint64(l0)))
	re = 10
	if guarded && uint64(eA+bv) >= m.MaxMem || !guarded && uint64(eA+bv)|(m.MemSize.Load()-uint64(eA+bv+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eA+bv))) = uint8(re)
	nc = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ju = nc + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ju
	au = ju
cx:
	rg = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[100])))
	if rg == 0 {
		goto cy
	}
cz:
	if 32767 < uint64(au) {
		jy = au
		goto Y
	}
	eB = *(*int64)(unsafe.Add(a, uint64(l0)))
	rh = 32
	if guarded && uint64(eB+au) >= m.MaxMem || !guarded && uint64(eB+au)|(m.MemSize.Load()-uint64(eB+au+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eB+au))) = uint8(rh)
	jw = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bw = jw + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bw
	if 32766 < uint64(jw) {
		jy = bw
		goto Y
	}
	eC = *(*int64)(unsafe.Add(a, uint64(l0)))
	ri = 1
	if guarded && uint64(eC+bw) >= m.MaxMem || !guarded && uint64(eC+bw)|(m.MemSize.Load()-uint64(eC+bw+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eC+bw))) = uint8(ri)
	nd = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jx = nd + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jx
	av = jx
cA:
	rk = int32(*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[102]))))
	if rk != 0 {
		goto cB
	}
	bx = av
cC:
	if 32767 < uint64(bx) {
		goto i
	}
	eE = *(*int64)(unsafe.Add(a, uint64(l0)))
	rm = 41
	if guarded && uint64(eE+bx) >= m.MaxMem || !guarded && uint64(eE+bx)|(m.MemSize.Load()-uint64(eE+bx+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eE+bx))) = uint8(rm)
	jA = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cr = jA + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cr
	if 32766 < uint64(jA) {
		goto i
	}
	eF = *(*int64)(unsafe.Add(a, uint64(l0)))
	rn = 3
	if guarded && uint64(eF+cr) >= m.MaxMem || !guarded && uint64(eF+cr)|(m.MemSize.Load()-uint64(eF+cr+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eF+cr))) = uint8(rn)
	jB = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jC = jB + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jC
	if 32766 < uint64(jB) {
		goto i
	}
	jD = jk + 592192
	gt = jD
	aw = jC
	lw = base.I32_wrap_i64(jD)
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(aw) <= 32767 {
		goto cE
	}
	rp = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(rp)
	ax = aw
cF:
	jF = int64(uint64(gt) >> 7)
	lx = base.I32_wrap_i64(jF)
	if base.B2i32(uint64(gt) < 16384) == 0 {
		gt = jF
		aw = ax
		lw = lx
		goto cD
	}
	if 32768 <= uint64(ax) {
		goto i
	}
	eH = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(eH+ax) >= m.MaxMem || !guarded && uint64(eH+ax)|(m.MemSize.Load()-uint64(eH+ax+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eH+ax))) = uint8(lx)
	jG = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cs = jG + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cs
	if uint64(jG) < 32767 {
		goto cG
	}
i:
	rq = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(rq)
Z:
	rt = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(rt)
aa:
	rx = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(rx)
cH:
	ry = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[101])))
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[101]))) = ry + 1
	nh = *(*int64)(unsafe.Add(a, uint64(f)))
	m.StepsLeft = b - 1
	Fn18011(m, l0, nh, 66)
	a = m.M
	b = m.StepsLeft
	by = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if uint64(by) <= 32767 {
		goto cI
	}
	rA = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(rA)
	cx = by
cJ:
	rB = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[101])))
	fO = rB - 1
	if 128 <= uint32(fO) {
		goto cK
	}
	az = cx
	lA = fO
cL:
	if 32768 <= uint64(az) {
		gw = az
		goto x
	}
	eP = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(eP+az) >= m.MaxMem || !guarded && uint64(eP+az)|(m.MemSize.Load()-uint64(eP+az+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eP+az))) = uint8(lA)
	jO = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bz = jO + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bz
	if 32766 < uint64(jO) {
		gw = bz
		goto x
	}
	eQ = *(*int64)(unsafe.Add(a, uint64(l0)))
	rE = 11
	if guarded && uint64(eQ+bz) >= m.MaxMem || !guarded && uint64(eQ+bz)|(m.MemSize.Load()-uint64(eQ+bz+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eQ+bz))) = uint8(rE)
	nk = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jP = nk + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jP
	aA = jP
cM:
	rG = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[101])))
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[101]))) = rG - 1
	rH = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[100])))
	if uint32(rH) < 11 {
		goto cN
	}
cO:
	if 32767 < uint64(aA) {
		gx = aA
		goto y
	}
	eR = *(*int64)(unsafe.Add(a, uint64(l0)))
	rI = 32
	if guarded && uint64(eR+aA) >= m.MaxMem || !guarded && uint64(eR+aA)|(m.MemSize.Load()-uint64(eR+aA+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eR+aA))) = uint8(rI)
	jQ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bA = jQ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bA
	if 32767 <= uint64(jQ) {
		gx = bA
		goto y
	}
	eS = *(*int64)(unsafe.Add(a, uint64(l0)))
	rJ = 11
	if guarded && uint64(eS+bA) >= m.MaxMem || !guarded && uint64(eS+bA)|(m.MemSize.Load()-uint64(eS+bA+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eS+bA))) = uint8(rJ)
	jR = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bB = jR + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bB
	if 32766 < uint64(jR) {
		gx = bB
		goto y
	}
	eT = *(*int64)(unsafe.Add(a, uint64(l0)))
	rK = 66
	if guarded && uint64(eT+bB) >= m.MaxMem || !guarded && uint64(eT+bB)|(m.MemSize.Load()-uint64(eT+bB+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eT+bB))) = uint8(rK)
	nl = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jS = nl + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jS
	gy = jS
cP:
	if lo != 0 {
		K = gy
		g2 = cJ
		goto ab
	}
	w = gy
	gz = gh
	g0 = gW
	fP = cJ
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = gz >> 7
	if cy == -1 {
		goto cQ
	}
	lB = 0
cR:
	if lB != 0 {
		K = w
		g2 = fP
		goto ab
	}
	if uint64(w) <= 32767 {
		goto cS
	}
	rN = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(rN)
	eV = w
cT:
	fQ = base.I32_wrap_i64(cy)
	g1 = fQ & 64
	if 127 < uint64(cy) {
		w = eV
		gz = cy
		g0 = g1
		fP = fQ
		goto ac
	}
	if g1 != 0 {
		w = eV
		gz = cy
		g0 = g1
		fP = fQ
		goto ac
	}
	K = eV
	g2 = fQ
ab:
	if 32768 <= uint64(K) {
		jW = K
		goto ad
	}
	eW = *(*int64)(unsafe.Add(a, uint64(l0)))
	rO = g2 & 127
	if guarded && uint64(eW+K) >= m.MaxMem || !guarded && uint64(eW+K)|(m.MemSize.Load()-uint64(eW+K+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eW+K))) = uint8(rO)
	jU = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bC = jU + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bC
	if 32766 < uint64(jU) {
		jW = bC
		goto ad
	}
	eX = *(*int64)(unsafe.Add(a, uint64(l0)))
	rP = 132
	if guarded && uint64(eX+bC) >= m.MaxMem || !guarded && uint64(eX+bC)|(m.MemSize.Load()-uint64(eX+bC+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eX+bC))) = uint8(rP)
	nn = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jV = nn + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jV
	aB = jV
cU:
	rR = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[100])))
	if uint32(rR) < 11 {
		goto cV
	}
cW:
	if 32767 < uint64(aB) {
		gA = aB
		goto z
	}
	eY = *(*int64)(unsafe.Add(a, uint64(l0)))
	rS = 33
	if guarded && uint64(eY+aB) >= m.MaxMem || !guarded && uint64(eY+aB)|(m.MemSize.Load()-uint64(eY+aB+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eY+aB))) = uint8(rS)
	jX = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bD = jX + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bD
	if 32767 <= uint64(jX) {
		gA = bD
		goto z
	}
	eZ = *(*int64)(unsafe.Add(a, uint64(l0)))
	rT = 11
	if guarded && uint64(eZ+bD) >= m.MaxMem || !guarded && uint64(eZ+bD)|(m.MemSize.Load()-uint64(eZ+bD+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eZ+bD))) = uint8(rT)
	jY = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bE = jY + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bE
	if 32766 < uint64(jY) {
		gA = bE
		goto z
	}
	e0 = *(*int64)(unsafe.Add(a, uint64(l0)))
	rU = 11
	if guarded && uint64(e0+bE) >= m.MaxMem || !guarded && uint64(e0+bE)|(m.MemSize.Load()-uint64(e0+bE+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e0+bE))) = uint8(rU)
	no = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jZ = no + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jZ
	aC = jZ
cX:
	rW = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[101])))
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[101]))) = rW - 1
	rX = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[100])))
	if uint32(rX) < 3 {
		goto cY
	}
cZ:
	if uint64(aC) <= 32767 {
		goto c0
	}
	j1 = aC
c1:
	rZ = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(rZ)
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+2)) >= 1<<48 {
		panic(oob{})
	}
	lC = int32(*(*uint16)(unsafe.Add(a, uint64(u))))
	j5 = j1
	j6 = base.I64_extend_i32_u(lC) & 65535
	lD = lC
c2:
	r2 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(r2)
	gB = j5
	j7 = j6
	cL = lD
c3:
	lE = 0
	if base.B2i32(cL&64 == lE)&base.B2i32(uint32(cL&65535) <= 127) == lE {
		goto c4
	}
	aD = gB
	lF = cL
c5:
	if 32768 <= uint64(aD) {
		kb = aD
		goto ae
	}
	e7 = *(*int64)(unsafe.Add(a, uint64(l0)))
	r5 = lF & 127
	if guarded && uint64(e7+aD) >= m.MaxMem || !guarded && uint64(e7+aD)|(m.MemSize.Load()-uint64(e7+aD+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e7+aD))) = uint8(r5)
	j9 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bH = j9 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bH
	if 32766 < uint64(j9) {
		kb = bH
		goto ae
	}
	e8 = *(*int64)(unsafe.Add(a, uint64(l0)))
	r6 = 125
	if guarded && uint64(e8+bH) >= m.MaxMem || !guarded && uint64(e8+bH)|(m.MemSize.Load()-uint64(e8+bH+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e8+bH))) = uint8(r6)
	nr = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ka = nr + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ka
	bI = ka
c6:
	r8 = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[100])))
	if uint32(r8) < 3 {
		goto c7
	}
c8:
	if 32767 < uint64(bI) {
		goto A
	}
	e9 = *(*int64)(unsafe.Add(a, uint64(l0)))
	r9 = 33
	if guarded && uint64(e9+bI) >= m.MaxMem || !guarded && uint64(e9+bI)|(m.MemSize.Load()-uint64(e9+bI+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e9+bI))) = uint8(r9)
	kc = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cz = kc + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cz
	if 32767 <= uint64(kc) {
		goto A
	}
	fa = *(*int64)(unsafe.Add(a, uint64(l0)))
	sa = 3
	if guarded && uint64(fa+cz) >= m.MaxMem || !guarded && uint64(fa+cz)|(m.MemSize.Load()-uint64(fa+cz+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fa+cz))) = uint8(sa)
	kd = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cA = kd + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cA
	if 32766 < uint64(kd) {
		goto A
	}
	fb = *(*int64)(unsafe.Add(a, uint64(l0)))
	sb = 11
	if guarded && uint64(fb+cA) >= m.MaxMem || !guarded && uint64(fb+cA)|(m.MemSize.Load()-uint64(fb+cA+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fb+cA))) = uint8(sb)
	ns = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ns + 1
c9:
	sd = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[101])))
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[101]))) = sd - 1
	nt = *(*int64)(unsafe.Add(a, uint64(l2)))
	nu = int64(*(*uint32)(unsafe.Add(a, uint64(Z))))
	cB = nt + nu*56
	n = cB + 674064
	if guarded && uint64(cB) >= m.MaxMem || !guarded && uint64(cB)|(m.MemSize.Load()-uint64(cB+int64(_consts[85]))) >= 1<<48 {
		panic(oob{})
	}
	gD = int64(*(*uint32)(unsafe.Add(a, uint64(cB)+uint64(_consts[86]))))
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+152)) >= 1<<48 {
		panic(oob{})
	}
	gE = *(*int64)(unsafe.Add(a, uint64(l1)+144))
	if uint64(gE) <= uint64(gD) {
		goto da
	}
	ke = gD
db:
	fc = ke << 4
	bJ = l1 + 2517264 + fc
	lG = 0
	if !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+38)) >= 1<<48 {
		panic(oob{})
	}
	aE = int64(*(*uint16)(unsafe.Add(a, uint64(n)+36)))
	if aE == 0 {
		goto dc
	}
	if guarded {
		if uint64(fc+(l1+2517272))+uint64(_consts[112]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(fc+(l1+2517272))+uint64(_consts[113]) >= m.MaxMem {
			panic(oob{})
		}
	}
	j = fc + (l1 + 2517272)
	gF = 0
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(j-4)|(m.MemSize.Load()-uint64(j-4+4)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int32)(unsafe.Add(a, uint64(j-4)))
	if !guarded && uint64(j-8)|(m.MemSize.Load()-uint64(j-8+1)) >= 1<<48 {
		panic(oob{})
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint64(j-8))))
	if guarded && uint64(base.I64_extend_i32_u(aK)) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(aK))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(aK)+int64(_consts[114]))) >= 1<<48 {
		panic(oob{})
	}
	nw = int64(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(aK))+uint64(_consts[115]))))
	switch base.I32_wrap_i64(nw&7) - 2 {
	case 0:
		goto de
	case 1:
		goto df
	case 2:
		goto dg
	default:
	}
a:
	kh = gF + 1
	if aE != kh {
		j = j + 16
		gF = kh
		goto dd
	}
	aF = aE
	g7 = lG
af:
	*(*int64)(unsafe.Add(a, uint64(l2)+16)) = o
	m.StepsLeft = b - 1
	Fn18001(m, l0, bJ, aF)
	a = m.M
	b = m.StepsLeft
	sF = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[100])))
	if sF == 0 {
		goto dh
	}
di:
	bK = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if uint64(bK) <= 32767 {
		goto dj
	}
	kj = bK
dk:
	sH = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(sH)
	nA = int64(*(*uint32)(unsafe.Add(a, uint64(Z))))
	kn = nA*56 + 674064
	ko = kj
dl:
	sK = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(sK)
	gG = kn
	kp = ko
dm:
	fg = gG
	N = kp
	g8 = base.I32_wrap_i64(gG)
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(N) < 32768 {
		goto dn
	}
	sM = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(sM)
	x = N
do:
	gH = int64(uint64(fg) >> 7)
	fT = base.I32_wrap_i64(gH)
	if 16383 < uint64(fg) {
		fg = gH
		N = x
		g8 = fT
		goto ag
	}
	if fT&64 != 0 {
		fg = gH
		N = x
		g8 = fT
		goto ag
	}
	if 32768 <= uint64(x) {
		kt = x
		goto ah
	}
	fi = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(fi+x) >= m.MaxMem || !guarded && uint64(fi+x)|(m.MemSize.Load()-uint64(fi+x+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fi+x))) = uint8(fT)
	kr = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bN = kr + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bN
	if 32766 < uint64(kr) {
		kt = bN
		goto ah
	}
	fj = *(*int64)(unsafe.Add(a, uint64(l0)))
	sN = 124
	if guarded && uint64(fj+bN) >= m.MaxMem || !guarded && uint64(fj+bN)|(m.MemSize.Load()-uint64(fj+bN+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fj+bN))) = uint8(sN)
	nE = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ks = nE + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ks
	aG = ks
dp:
	sP = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[100])))
	if uint32(sP) < 9 {
		goto dq
	}
dr:
	if 32767 < uint64(aG) {
		kw = aG
		goto ai
	}
	fk = *(*int64)(unsafe.Add(a, uint64(l0)))
	sQ = 33
	if guarded && uint64(fk+aG) >= m.MaxMem || !guarded && uint64(fk+aG)|(m.MemSize.Load()-uint64(fk+aG+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fk+aG))) = uint8(sQ)
	ku = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bO = ku + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bO
	if 32766 < uint64(ku) {
		kw = bO
		goto ai
	}
	fl = *(*int64)(unsafe.Add(a, uint64(l0)))
	sR = 9
	if guarded && uint64(fl+bO) >= m.MaxMem || !guarded && uint64(fl+bO)|(m.MemSize.Load()-uint64(fl+bO+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fl+bO))) = uint8(sR)
	nF = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	kv = nF + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = kv
	fm = kv
ds:
	g9 = 0
	if aF != aE {
		P = fm
		fU = g9
		goto B
	}
	O = bJ + aE<<4
	if guarded && uint64(O-16) >= m.MaxMem || !guarded && uint64(O-16)|(m.MemSize.Load()-uint64(O-16+1)) >= 1<<48 {
		panic(oob{})
	}
	lX = int32(*(*uint8)(unsafe.Add(a, uint64(O-16))))
	if base.B2i32(5 <= uint32(lX-81))&base.B2i32(lX != 88) != 0 {
		P = fm
		fU = g9
		goto B
	}
	if guarded && uint64(O-8) >= m.MaxMem || !guarded && uint64(O-8)|(m.MemSize.Load()-uint64(O-8+8)) >= 1<<48 {
		panic(oob{})
	}
	nG = *(*int64)(unsafe.Add(a, uint64(O-8)))
	nH = *(*int64)(unsafe.Add(a, uint64(n)))
	if nG != nH {
		P = fm
		fU = g9
		goto B
	}
	m.StepsLeft = b - 1
	Fn18009(m, l0, n, bJ, aE)
	a = m.M
	b = m.StepsLeft
	nI = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	P = nI
	fU = 1
B:
	if 32767 < uint64(P) {
		goto aj
	}
	fn = *(*int64)(unsafe.Add(a, uint64(l0)))
	sT = 3
	if guarded && uint64(fn+P) >= m.MaxMem || !guarded && uint64(fn+P)|(m.MemSize.Load()-uint64(fn+P+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fn+P))) = uint8(sT)
	kx = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cC = kx + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cC
	if 32766 < uint64(kx) {
		goto aj
	}
	fo = *(*int64)(unsafe.Add(a, uint64(l0)))
	sU = 64
	if guarded && uint64(fo+cC) >= m.MaxMem || !guarded && uint64(fo+cC)|(m.MemSize.Load()-uint64(fo+cC+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fo+cC))) = uint8(sU)
	nJ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = nJ + 1
dt:
	sW = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[101])))
	lY = sW + 1
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[101]))) = lY
	if !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+232)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l2)+228)) = lY
	ky = *(*int64)(unsafe.Add(a, uint64(n)))
	if aF != 0 {
		goto du
	}
	kA = ky
dv:
	if g7 == 0 {
		goto dw
	}
	m.StepsLeft = b - 1
	Fn18011(m, l0, kA, aF)
	a = m.M
	b = m.StepsLeft
	bP = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if uint64(bP) <= 32767 {
		goto dx
	}
	s0 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(s0)
	fs = bP
dy:
	s1 = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[101])))
	fV = s1 - 1
	if uint32(fV) < 128 {
		bS = fs
		mb = fV
		goto dz
	}
	if 32767 < uint64(fs) {
		goto m
	}
	gL = base.I64_extend_i32_u(fV)
	aH = fs
	lZ = fV
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(aH) <= 32767 {
		goto dB
	}
	s3 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(s3)
	gM = aH
dC:
	kD = int64(uint64(gL) >> 7)
	l5 = base.I32_wrap_i64(kD)
	if base.B2i32(uint64(gL) < 16384) == 0 {
		gL = kD
		aH = gM
		lZ = l5
		goto dA
	}
	bS = gM
	mb = l5
dz:
	if 32767 < uint64(bS) {
		goto m
	}
	fG = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(fG+bS) >= m.MaxMem || !guarded && uint64(fG+bS)|(m.MemSize.Load()-uint64(fG+bS+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fG+bS))) = uint8(mb)
	n3 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	kW = n3 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = kW
	R = kW
ak:
	if uint64(R) <= 32767 {
		goto dD
	}
	td = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(td)
	gT = R
dE:
	te = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[101])))
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[101]))) = te - 1
	kY = b3 + 1
	if kY != l4 {
		aR = gT
		b3 = kY
		goto a2
	}
	bT = gT
	goto aO
a3:
	c3 = *(*int64)(unsafe.Add(a, uint64(l0)))
	oy = 11
	if guarded && uint64(c3+aR) >= m.MaxMem || !guarded && uint64(c3+aR)|(m.MemSize.Load()-uint64(c3+aR+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c3+aR))) = uint8(oy)
	mn = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = mn + 1
	goto a4
o:
	hJ = 0
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g))) = hJ
	oJ = 0
	*(*uint16)(unsafe.Add(a, uint64(l0)+96)) = uint16(oJ)
	if !guarded && uint64(g+8)|(m.MemSize.Load()-uint64(g+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+8))) = hJ
	lg = 1
	goto a5
a6:
	if guarded && uint64(o+(l2+248)) >= m.MaxMem || !guarded && uint64(o+(l2+248))|(m.MemSize.Load()-uint64(o+(l2+248)+1)) >= 1<<48 {
		panic(oob{})
	}
	ms = int64(*(*uint8)(unsafe.Add(a, uint64(o+(l2+248)))))
	f8 = ms
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[100]))) = 2
	goto a9
K:
	oO = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(oO)
	z = hM
	goto ba
bb:
	c7 = *(*int64)(unsafe.Add(a, uint64(l0)))
	oQ = 167
	if guarded && uint64(c7+z) >= m.MaxMem || !guarded && uint64(c7+z)|(m.MemSize.Load()-uint64(c7+z+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c7+z))) = uint8(oQ)
	mu = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hN = mu + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hN
	h = hN
	goto L
bc:
	if 32767 < uint64(h) {
		dc = h
		goto n
	}
	c8 = *(*int64)(unsafe.Add(a, uint64(l0)))
	oT = 254
	if guarded && uint64(c8+h) >= m.MaxMem || !guarded && uint64(c8+h)|(m.MemSize.Load()-uint64(c8+h+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c8+h))) = uint8(oT)
	hO = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aU = hO + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aU
	if 32766 < uint64(hO) {
		dc = aU
		goto n
	}
	c9 = *(*int64)(unsafe.Add(a, uint64(l0)))
	oU = 16
	if guarded && uint64(c9+aU) >= m.MaxMem || !guarded && uint64(c9+aU)|(m.MemSize.Load()-uint64(c9+aU+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c9+aU))) = uint8(oU)
	hP = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aV = hP + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aV
	if 32766 < uint64(hP) {
		dc = aV
		goto n
	}
	da = *(*int64)(unsafe.Add(a, uint64(l0)))
	oV = 2
	if guarded && uint64(da+aV) >= m.MaxMem || !guarded && uint64(da+aV)|(m.MemSize.Load()-uint64(da+aV+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(da+aV))) = uint8(oV)
	hQ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aW = hQ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aW
	if 32766 < uint64(hQ) {
		dc = aW
		goto n
	}
	db = *(*int64)(unsafe.Add(a, uint64(l0)))
	oW = 0
	if guarded && uint64(db+aW) >= m.MaxMem || !guarded && uint64(db+aW)|(m.MemSize.Load()-uint64(db+aW+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(db+aW))) = uint8(oW)
	mv = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hR = mv + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hR
	r = hR
	goto q
n:
	oX = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(oX)
	r = dc
	goto q
p:
	o1 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(o1)
	r = ga
	goto q
bd:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[100]))) = 1
	goto be
M:
	o5 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(o5)
	A = hX
	goto bf
bi:
	dk = *(*int64)(unsafe.Add(a, uint64(l0)))
	pa = 3
	if guarded && uint64(dk+a0) >= m.MaxMem || !guarded && uint64(dk+a0)|(m.MemSize.Load()-uint64(dk+a0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dk+a0))) = uint8(pa)
	h0 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a1 = h0 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a1
	a2 = l0 + 7868
	if 32767 <= uint64(h0) {
		b4 = a1
		s = a2
		goto k
	}
	dl = *(*int64)(unsafe.Add(a, uint64(l0)))
	pb = 128
	if guarded && uint64(dl+a1) >= m.MaxMem || !guarded && uint64(dl+a1)|(m.MemSize.Load()-uint64(dl+a1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dl+a1))) = uint8(pb)
	h1 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a3 = h1 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a3
	if 32767 <= uint64(h1) {
		goto dF
	}
	dm = *(*int64)(unsafe.Add(a, uint64(l0)))
	pd = 245
	if guarded && uint64(dm+a3) >= m.MaxMem || !guarded && uint64(dm+a3)|(m.MemSize.Load()-uint64(dm+a3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dm+a3))) = uint8(pd)
	h2 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a4 = h2 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a4
	if 32766 < uint64(h2) {
		b4 = a4
		s = a2
		goto k
	}
	dn = *(*int64)(unsafe.Add(a, uint64(l0)))
	pe = 190
	if guarded && uint64(dn+a4) >= m.MaxMem || !guarded && uint64(dn+a4)|(m.MemSize.Load()-uint64(dn+a4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dn+a4))) = uint8(pe)
	h3 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a5 = h3 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a5
	if 32767 <= uint64(h3) {
		b4 = a5
		s = a2
		goto k
	}
	do = *(*int64)(unsafe.Add(a, uint64(l0)))
	pf = 4
	if guarded && uint64(do+a5) >= m.MaxMem || !guarded && uint64(do+a5)|(m.MemSize.Load()-uint64(do+a5+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(do+a5))) = uint8(pf)
	mz = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	h4 = mz + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = h4
	ab = h4
	t = a2
	goto bj
bg:
	if 32767 < uint64(A) {
		gb = A
		goto N
	}
	di = *(*int64)(unsafe.Add(a, uint64(l0)))
	o7 = 167
	if guarded && uint64(di+A) >= m.MaxMem || !guarded && uint64(di+A)|(m.MemSize.Load()-uint64(di+A+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(di+A))) = uint8(o7)
	my = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hY = my + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hY
	aa = hY
	goto bh
dF:
	pc = 0
	*(*uint8)(unsafe.Add(a, uint64(a2))) = uint8(pc)
	b4 = a3
	s = a2
	goto k
bk:
	dp = *(*int64)(unsafe.Add(a, uint64(l0)))
	pi = 167
	if guarded && uint64(dp+ab) >= m.MaxMem || !guarded && uint64(dp+ab)|(m.MemSize.Load()-uint64(dp+ab+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dp+ab))) = uint8(pi)
	mA = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	h5 = mA + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = h5
	ac = h5
	goto O
r:
	pn = 0
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(t))) = uint8(pn)
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[100]))) = 1
	goto bn
P:
	pr = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(pr)
	mE = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ad = mE
	goto bo
bp:
	dv = *(*int64)(unsafe.Add(a, uint64(l0)))
	pt = 167
	if guarded && uint64(dv+ad) >= m.MaxMem || !guarded && uint64(dv+ad)|(m.MemSize.Load()-uint64(dv+ad+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dv+ad))) = uint8(pt)
	mF = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ia = mF + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ia
	ae = ia
	goto Q
f:
	pB = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(pB)
	mI = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a6 = mI
	goto bq
br:
	dC = *(*int64)(unsafe.Add(a, uint64(l0)))
	pC = 82
	if guarded && uint64(dC+a6) >= m.MaxMem || !guarded && uint64(dC+a6)|(m.MemSize.Load()-uint64(dC+a6+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dC+a6))) = uint8(pC)
	mJ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ii = mJ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ii
	a7 = ii
	goto bs
bt:
	dD = *(*int64)(unsafe.Add(a, uint64(l0)))
	pE = 114
	if guarded && uint64(dD+a7) >= m.MaxMem || !guarded && uint64(dD+a7)|(m.MemSize.Load()-uint64(dD+a7+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dD+a7))) = uint8(pE)
	mL = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = mL + 1
	goto bu
bv:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[100]))) = 3
	goto bw
dG:
	dF = *(*int64)(unsafe.Add(a, uint64(l0)))
	pJ = 3
	if guarded && uint64(dF+a9) >= m.MaxMem || !guarded && uint64(dF+a9)|(m.MemSize.Load()-uint64(dF+a9+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dF+a9))) = uint8(pJ)
	il = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ba = il + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ba
	im = f9 + 674102
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+40)) >= 1<<48 {
		panic(oob{})
	}
	gU = int32(*(*uint16)(unsafe.Add(a, uint64(f)+38)))
	in = base.I64_extend_i32_u(gU) & 65535
	if 32766 < uint64(il) {
		ip = in
		iq = ba
		ir = im
		li = gU
		goto bz
	}
	dG = *(*int64)(unsafe.Add(a, uint64(l0)))
	pK = 66
	if guarded && uint64(dG+ba) >= m.MaxMem || !guarded && uint64(dG+ba)|(m.MemSize.Load()-uint64(dG+ba+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dG+ba))) = uint8(pK)
	mM = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	io = mM + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = io
	is = in
	gc = io
	u = im
	cI = gU
	goto bA
bx:
	dE = *(*int64)(unsafe.Add(a, uint64(l0)))
	pH = 32
	if guarded && uint64(dE+a8) >= m.MaxMem || !guarded && uint64(dE+a8)|(m.MemSize.Load()-uint64(dE+a8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dE+a8))) = uint8(pH)
	ij = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a9 = ij + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a9
	if uint64(ij) < 32767 {
		goto dG
	}
	ik = a9
	goto by
bB:
	dH = is
	B = gc
	gV = cI
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(B) < 32768 {
		goto dH
	}
	pN = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(pN)
	dJ = B
dI:
	gd = int64(uint64(dH) >> 7)
	fJ = base.I32_wrap_i64(gd)
	if 16383 < uint64(dH) {
		dH = gd
		B = dJ
		gV = fJ
		goto al
	}
	if fJ&64 != 0 {
		dH = gd
		B = dJ
		gV = fJ
		goto al
	}
	bb = dJ
	lk = fJ
	goto bC
dH:
	dI = *(*int64)(unsafe.Add(a, uint64(l0)))
	pM = gV | 128
	if guarded && uint64(dI+B) >= m.MaxMem || !guarded && uint64(dI+B)|(m.MemSize.Load()-uint64(dI+B+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dI+B))) = uint8(pM)
	mN = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	it = mN + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = it
	dJ = it
	goto dI
dJ:
	dL = *(*int64)(unsafe.Add(a, uint64(l0)))
	pQ = 84
	if guarded && uint64(dL+ce) >= m.MaxMem || !guarded && uint64(dL+ce)|(m.MemSize.Load()-uint64(dL+ce+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dL+ce))) = uint8(pQ)
	iv = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cf = iv + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cf
	if 32766 < uint64(iv) {
		goto s
	}
	dM = *(*int64)(unsafe.Add(a, uint64(l0)))
	pR = 114
	if guarded && uint64(dM+cf) >= m.MaxMem || !guarded && uint64(dM+cf)|(m.MemSize.Load()-uint64(dM+cf+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dM+cf))) = uint8(pR)
	iw = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cg = iw + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cg
	if 32766 < uint64(iw) {
		goto s
	}
	dN = *(*int64)(unsafe.Add(a, uint64(l0)))
	pS = 4
	if guarded && uint64(dN+cg) >= m.MaxMem || !guarded && uint64(dN+cg)|(m.MemSize.Load()-uint64(dN+cg+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dN+cg))) = uint8(pS)
	ix = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ch = ix + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ch
	if 32766 < uint64(ix) {
		goto s
	}
	dO = *(*int64)(unsafe.Add(a, uint64(l0)))
	pT = 64
	if guarded && uint64(dO+ch) >= m.MaxMem || !guarded && uint64(dO+ch)|(m.MemSize.Load()-uint64(dO+ch+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dO+ch))) = uint8(pT)
	mO = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = mO + 1
	goto bF
bD:
	dK = *(*int64)(unsafe.Add(a, uint64(l0)))
	pO = lk & 127
	if guarded && uint64(dK+bb) >= m.MaxMem || !guarded && uint64(dK+bb)|(m.MemSize.Load()-uint64(dK+bb+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dK+bb))) = uint8(pO)
	iu = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ce = iu + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ce
	if uint64(iu) < 32767 {
		goto dJ
	}
	goto bE
bG:
	dP = *(*int64)(unsafe.Add(a, uint64(l0)))
	pW = 12
	if guarded && uint64(dP+bc) >= m.MaxMem || !guarded && uint64(dP+bc)|(m.MemSize.Load()-uint64(dP+bc+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dP+bc))) = uint8(pW)
	mQ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	iy = mQ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = iy
	ci = iy
	goto bH
t:
	p2 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(p2)
	ah = gg
	goto bK
bI:
	if 32767 < uint64(ci) {
		gg = ci
		goto t
	}
	af = ci
	ge = base.I64_extend_i32_u(fK)
	ll = fK
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(af) <= 32767 {
		goto dL
	}
	p0 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(p0)
	gf = af
dM:
	iA = int64(uint64(ge) >> 7)
	lm = base.I32_wrap_i64(iA)
	if base.B2i32(uint64(ge) < 16384) == 0 {
		af = gf
		ge = iA
		ll = lm
		goto dK
	}
	ag = gf
	ln = lm
	goto bJ
dL:
	dQ = *(*int64)(unsafe.Add(a, uint64(l0)))
	pZ = ll | 128
	if guarded && uint64(dQ+af) >= m.MaxMem || !guarded && uint64(dQ+af)|(m.MemSize.Load()-uint64(dQ+af+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dQ+af))) = uint8(pZ)
	mR = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	iz = mR + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = iz
	gf = iz
	goto dM
bL:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[100]))) = 11
	goto bM
u:
	p8 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(p8)
	gj = gi
	goto bN
bO:
	C = gj
	gZ = cJ
	goto S
bP:
	lp = gX & 255
	goto bQ
bR:
	dW = *(*int64)(unsafe.Add(a, uint64(l0)))
	p9 = fL | 128
	if guarded && uint64(dW+v) >= m.MaxMem || !guarded && uint64(dW+v)|(m.MemSize.Load()-uint64(dW+v+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dW+v))) = uint8(p9)
	mU = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	iG = mU + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = iG
	dX = iG
	goto bS
dN:
	dZ = *(*int64)(unsafe.Add(a, uint64(l0)))
	qd = 131
	if guarded && uint64(dZ+bg) >= m.MaxMem || !guarded && uint64(dZ+bg)|(m.MemSize.Load()-uint64(dZ+bg+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dZ+bg))) = uint8(qd)
	iJ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bh = iJ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bh
	if 32766 < uint64(iJ) {
		d3 = bh
		goto v
	}
	d0 = *(*int64)(unsafe.Add(a, uint64(l0)))
	qe = 80
	if guarded && uint64(d0+bh) >= m.MaxMem || !guarded && uint64(d0+bh)|(m.MemSize.Load()-uint64(d0+bh+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d0+bh))) = uint8(qe)
	iK = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bi = iK + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bi
	if 32766 < uint64(iK) {
		d3 = bi
		goto v
	}
	d1 = *(*int64)(unsafe.Add(a, uint64(l0)))
	qf = 4
	if guarded && uint64(d1+bi) >= m.MaxMem || !guarded && uint64(d1+bi)|(m.MemSize.Load()-uint64(d1+bi+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d1+bi))) = uint8(qf)
	iL = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bj = iL + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bj
	if 32766 < uint64(iL) {
		d3 = bj
		goto v
	}
	d2 = *(*int64)(unsafe.Add(a, uint64(l0)))
	qg = 64
	if guarded && uint64(d2+bj) >= m.MaxMem || !guarded && uint64(d2+bj)|(m.MemSize.Load()-uint64(d2+bj+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d2+bj))) = uint8(qg)
	mV = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	iM = mV + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = iM
	ai = iM
	goto bV
bT:
	dY = *(*int64)(unsafe.Add(a, uint64(l0)))
	qb = gZ & 127
	if guarded && uint64(dY+C) >= m.MaxMem || !guarded && uint64(dY+C)|(m.MemSize.Load()-uint64(dY+C+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dY+C))) = uint8(qb)
	iH = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bg = iH + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bg
	if uint64(iH) < 32767 {
		goto dN
	}
	iI = bg
	goto bU
bW:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[100]))) = 1
	goto bX
T:
	qm = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(qm)
	D = iP
	goto bY
dO:
	eb = *(*int64)(unsafe.Add(a, uint64(l0)))
	qv = 65
	if guarded && uint64(eb+bm) >= m.MaxMem || !guarded && uint64(eb+bm)|(m.MemSize.Load()-uint64(eb+bm+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eb+bm))) = uint8(qv)
	iY = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	F = iY + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = F
	gn = hI + o<<3
	if 32767 <= uint64(iY) {
		goto dP
	}
	ec = *(*int64)(unsafe.Add(a, uint64(l0)))
	qx = 128
	if guarded && uint64(ec+F) >= m.MaxMem || !guarded && uint64(ec+F)|(m.MemSize.Load()-uint64(ec+F+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ec+F))) = uint8(qx)
	iZ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cl = iZ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cl
	if 32766 < uint64(iZ) {
		goto C
	}
	ed = *(*int64)(unsafe.Add(a, uint64(l0)))
	qy = 128
	if guarded && uint64(ed+cl) >= m.MaxMem || !guarded && uint64(ed+cl)|(m.MemSize.Load()-uint64(ed+cl+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ed+cl))) = uint8(qy)
	i0 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cm = i0 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cm
	if 32766 < uint64(i0) {
		goto C
	}
	ee = *(*int64)(unsafe.Add(a, uint64(l0)))
	qz = 128
	if guarded && uint64(ee+cm) >= m.MaxMem || !guarded && uint64(ee+cm)|(m.MemSize.Load()-uint64(ee+cm+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ee+cm))) = uint8(qz)
	i1 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cn = i1 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cn
	if 32766 < uint64(i1) {
		goto C
	}
	ef = *(*int64)(unsafe.Add(a, uint64(l0)))
	qA = 128
	if guarded && uint64(ef+cn) >= m.MaxMem || !guarded && uint64(ef+cn)|(m.MemSize.Load()-uint64(ef+cn+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ef+cn))) = uint8(qA)
	i2 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	co = i2 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = co
	if uint64(i2) < 32767 {
		goto dQ
	}
C:
	qB = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(qB)
	cp = F
	al = gn
	goto w
b4:
	ea = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(ea+E) >= m.MaxMem || !guarded && uint64(ea+E)|(m.MemSize.Load()-uint64(ea+E+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ea+E))) = uint8(lr)
	iW = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bm = iW + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bm
	if uint64(iW) < 32767 {
		goto dO
	}
	iX = bm
	goto b5
bZ:
	if 32767 < uint64(D) {
		ck = D
		goto l
	}
	d6 = *(*int64)(unsafe.Add(a, uint64(l0)))
	qo = 167
	if guarded && uint64(d6+D) >= m.MaxMem || !guarded && uint64(d6+D)|(m.MemSize.Load()-uint64(d6+D+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d6+D))) = uint8(qo)
	mX = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	iQ = mX + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = iQ
	aj = iQ
	goto b0
b2:
	d9 = *(*int64)(unsafe.Add(a, uint64(l0)))
	qr = lq | 128
	if guarded && uint64(d9+ak) >= m.MaxMem || !guarded && uint64(d9+ak)|(m.MemSize.Load()-uint64(d9+ak+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d9+ak))) = uint8(qr)
	mY = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	iU = mY + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = iU
	E = iU
	goto b3
dP:
	qw = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(qw)
	cp = F
	al = gn
	goto w
dQ:
	eg = *(*int64)(unsafe.Add(a, uint64(l0)))
	qC = 0
	if guarded && uint64(eg+co) >= m.MaxMem || !guarded && uint64(eg+co)|(m.MemSize.Load()-uint64(eg+co+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eg+co))) = uint8(qC)
	mZ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = mZ + 1
	cp = F
	al = gn
	goto w
b6:
	m0 = *(*int64)(unsafe.Add(a, uint64(l0)))
	p = m0 + cp
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+36)) >= 1<<48 {
		panic(oob{})
	}
	cK = *(*int32)(unsafe.Add(a, uint64(f)+32))
	fN = 128
	qE = cK | fN
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(p))) = uint8(qE)
	qF = cK >> 28 & 127
	if !guarded && uint64(p+4)|(m.MemSize.Load()-uint64(p+4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(p+4))) = uint8(qF)
	qG = int32(uint32(cK)>>21) | fN
	*(*uint8)(unsafe.Add(a, uint64(p+3))) = uint8(qG)
	qH = int32(uint32(cK)>>14) | fN
	*(*uint8)(unsafe.Add(a, uint64(p+2))) = uint8(qH)
	qI = int32(uint32(cK)>>7) | fN
	*(*uint8)(unsafe.Add(a, uint64(p+1))) = uint8(qI)
	goto b7
b8:
	eh = *(*int64)(unsafe.Add(a, uint64(l0)))
	qJ = 71
	if guarded && uint64(eh+bn) >= m.MaxMem || !guarded && uint64(eh+bn)|(m.MemSize.Load()-uint64(eh+bn+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eh+bn))) = uint8(qJ)
	m1 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	i3 = m1 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = i3
	am = i3
	goto b9
ca:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[100]))) = 1
	goto cb
U:
	qO = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(qO)
	G = i6
	goto cc
h:
	qV = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(qV)
	ap = cq
	goto ci
cd:
	if 32767 < uint64(G) {
		cq = G
		goto h
	}
	ek = *(*int64)(unsafe.Add(a, uint64(l0)))
	qQ = 167
	if guarded && uint64(ek+G) >= m.MaxMem || !guarded && uint64(ek+G)|(m.MemSize.Load()-uint64(ek+G+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ek+G))) = uint8(qQ)
	m4 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	i7 = m4 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = i7
	an = i7
	goto ce
cg:
	en = *(*int64)(unsafe.Add(a, uint64(l0)))
	qT = ls | 128
	if guarded && uint64(en+ao) >= m.MaxMem || !guarded && uint64(en+ao)|(m.MemSize.Load()-uint64(en+ao+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(en+ao))) = uint8(qT)
	m5 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jb = m5 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jb
	H = jb
	goto ch
cj:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[100]))) = 10
	goto ck
V:
	qZ = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(qZ)
	aq = jg
	goto cl
cm:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[100]))) = 1
	goto cn
W:
	q3 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(q3)
	I = jj
	goto co
g:
	rb = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(rb)
	at = bu
	goto cu
cp:
	if 32767 < uint64(I) {
		bu = I
		goto g
	}
	et = *(*int64)(unsafe.Add(a, uint64(l0)))
	q5 = 167
	if guarded && uint64(et+I) >= m.MaxMem || !guarded && uint64(et+I)|(m.MemSize.Load()-uint64(et+I+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(et+I))) = uint8(q5)
	m9 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jl = m9 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jl
	ar = jl
	goto cq
cs:
	ew = *(*int64)(unsafe.Add(a, uint64(l0)))
	q8 = lu | 128
	if guarded && uint64(ew+as) >= m.MaxMem || !guarded && uint64(ew+as)|(m.MemSize.Load()-uint64(ew+as+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ew+as))) = uint8(q8)
	na = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jp = na + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jp
	J = jp
	goto ct
cv:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[100]))) = 10
	goto cw
X:
	rf = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(rf)
	au = jv
	goto cx
cy:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[100]))) = 1
	goto cz
Y:
	rj = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(rj)
	av = jy
	goto cA
dR:
	eK = *(*int64)(unsafe.Add(a, uint64(l0)))
	ru = 114
	if guarded && uint64(eK+cu) >= m.MaxMem || !guarded && uint64(eK+cu)|(m.MemSize.Load()-uint64(eK+cu+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eK+cu))) = uint8(ru)
	jJ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cv = jJ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cv
	if 32766 < uint64(jJ) {
		goto aa
	}
	eL = *(*int64)(unsafe.Add(a, uint64(l0)))
	rv = 4
	if guarded && uint64(eL+cv) >= m.MaxMem || !guarded && uint64(eL+cv)|(m.MemSize.Load()-uint64(eL+cv+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eL+cv))) = uint8(rv)
	jK = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cw = jK + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cw
	if 32766 < uint64(jK) {
		goto aa
	}
	eM = *(*int64)(unsafe.Add(a, uint64(l0)))
	rw = 64
	if guarded && uint64(eM+cw) >= m.MaxMem || !guarded && uint64(eM+cw)|(m.MemSize.Load()-uint64(eM+cw+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eM+cw))) = uint8(rw)
	ng = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ng + 1
	goto cH
cG:
	eI = *(*int64)(unsafe.Add(a, uint64(l0)))
	rr = 82
	if guarded && uint64(eI+cs) >= m.MaxMem || !guarded && uint64(eI+cs)|(m.MemSize.Load()-uint64(eI+cs+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eI+cs))) = uint8(rr)
	jH = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ct = jH + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ct
	if 32766 < uint64(jH) {
		goto Z
	}
	eJ = *(*int64)(unsafe.Add(a, uint64(l0)))
	rs = 113
	if guarded && uint64(eJ+ct) >= m.MaxMem || !guarded && uint64(eJ+ct)|(m.MemSize.Load()-uint64(eJ+ct+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eJ+ct))) = uint8(rs)
	jI = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cu = jI + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cu
	if uint64(jI) < 32767 {
		goto dR
	}
	goto Z
cB:
	if 32767 < uint64(av) {
		goto i
	}
	eD = *(*int64)(unsafe.Add(a, uint64(l0)))
	rl = 167
	if guarded && uint64(eD+av) >= m.MaxMem || !guarded && uint64(eD+av)|(m.MemSize.Load()-uint64(eD+av+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eD+av))) = uint8(rl)
	ne = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jz = ne + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jz
	bx = jz
	goto cC
cE:
	eG = *(*int64)(unsafe.Add(a, uint64(l0)))
	ro = lw | 128
	if guarded && uint64(eG+aw) >= m.MaxMem || !guarded && uint64(eG+aw)|(m.MemSize.Load()-uint64(eG+aw+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eG+aw))) = uint8(ro)
	nf = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jE = nf + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jE
	ax = jE
	goto cF
cI:
	eN = *(*int64)(unsafe.Add(a, uint64(l0)))
	rz = 12
	if guarded && uint64(eN+by) >= m.MaxMem || !guarded && uint64(eN+by)|(m.MemSize.Load()-uint64(eN+by+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eN+by))) = uint8(rz)
	ni = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jL = ni + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jL
	cx = jL
	goto cJ
x:
	rF = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(rF)
	aA = gw
	goto cM
cK:
	if 32767 < uint64(cx) {
		gw = cx
		goto x
	}
	ay = cx
	gu = base.I64_extend_i32_u(fO)
	ly = fO
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(ay) <= 32767 {
		goto dT
	}
	rD = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(rD)
	gv = ay
dU:
	jN = int64(uint64(gu) >> 7)
	lz = base.I32_wrap_i64(jN)
	if base.B2i32(uint64(gu) < 16384) == 0 {
		ay = gv
		gu = jN
		ly = lz
		goto dS
	}
	az = gv
	lA = lz
	goto cL
dT:
	eO = *(*int64)(unsafe.Add(a, uint64(l0)))
	rC = ly | 128
	if guarded && uint64(eO+ay) >= m.MaxMem || !guarded && uint64(eO+ay)|(m.MemSize.Load()-uint64(eO+ay+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eO+ay))) = uint8(rC)
	nj = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jM = nj + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jM
	gv = jM
	goto dU
cN:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[100]))) = 11
	goto cO
y:
	rL = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(rL)
	gy = gx
	goto cP
cQ:
	lB = g0 & 255
	goto cR
cS:
	eU = *(*int64)(unsafe.Add(a, uint64(l0)))
	rM = fP | 128
	if guarded && uint64(eU+w) >= m.MaxMem || !guarded && uint64(eU+w)|(m.MemSize.Load()-uint64(eU+w+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eU+w))) = uint8(rM)
	nm = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jT = nm + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jT
	eV = jT
	goto cT
ad:
	rQ = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(rQ)
	aB = jW
	goto cU
cV:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[100]))) = 11
	goto cW
z:
	rV = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(rV)
	aC = gA
	goto cX
cY:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[100]))) = 3
	goto cZ
dV:
	e2 = *(*int64)(unsafe.Add(a, uint64(l0)))
	r0 = 3
	if guarded && uint64(e2+bF) >= m.MaxMem || !guarded && uint64(e2+bF)|(m.MemSize.Load()-uint64(e2+bF+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e2+bF))) = uint8(r0)
	j2 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bG = j2 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bG
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+2)) >= 1<<48 {
		panic(oob{})
	}
	g3 = int32(*(*uint16)(unsafe.Add(a, uint64(u))))
	j3 = base.I64_extend_i32_u(g3) & 65535
	if 32766 < uint64(j2) {
		j5 = bG
		j6 = j3
		lD = g3
		goto c2
	}
	e3 = *(*int64)(unsafe.Add(a, uint64(l0)))
	r1 = 66
	if guarded && uint64(e3+bG) >= m.MaxMem || !guarded && uint64(e3+bG)|(m.MemSize.Load()-uint64(e3+bG+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e3+bG))) = uint8(r1)
	np = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	j4 = np + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = j4
	gB = j4
	j7 = j3
	cL = g3
	goto c3
c0:
	e1 = *(*int64)(unsafe.Add(a, uint64(l0)))
	rY = 32
	if guarded && uint64(e1+aC) >= m.MaxMem || !guarded && uint64(e1+aC)|(m.MemSize.Load()-uint64(e1+aC+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e1+aC))) = uint8(rY)
	j0 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bF = j0 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bF
	if uint64(j0) < 32767 {
		goto dV
	}
	j1 = bF
	goto c1
c4:
	L = gB
	e4 = j7
	g4 = cL
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(L) < 32768 {
		goto dW
	}
	r4 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(r4)
	e6 = L
dX:
	gC = int64(uint64(e4) >> 7)
	fR = base.I32_wrap_i64(gC)
	if 16383 < uint64(e4) {
		L = e6
		e4 = gC
		g4 = fR
		goto am
	}
	if fR&64 != 0 {
		L = e6
		e4 = gC
		g4 = fR
		goto am
	}
	aD = e6
	lF = fR
	goto c5
dW:
	e5 = *(*int64)(unsafe.Add(a, uint64(l0)))
	r3 = g4 | 128
	if guarded && uint64(e5+L) >= m.MaxMem || !guarded && uint64(e5+L)|(m.MemSize.Load()-uint64(e5+L+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e5+L))) = uint8(r3)
	nq = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	j8 = nq + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = j8
	e6 = j8
	goto dX
ae:
	r7 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(r7)
	bI = kb
	goto c6
c7:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[100]))) = 3
	goto c8
A:
	sc = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(sc)
	goto c9
da:
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+176)) >= 1<<48 {
		panic(oob{})
	}
	nv = *(*int64)(unsafe.Add(a, uint64(l1)+168))
	ke = nv&(gD-gE) + gE
	goto db
dc:
	aF = 0
	g7 = lG
	goto af
d:
	aF = gF
	g7 = 1
	goto af
dY:
	lW = e & 255
	if lW != 0 {
		goto dZ
	}
d0:
	if 33554432 <= uint32(e) {
		goto d
	}
	goto a
dg:
	if !guarded && m.MemSize.Load() < uint64(_consts[87]) {
		panic(oob{})
	}
	se = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if se != 0 {
		goto a
	}
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	nx = *(*int64)(unsafe.Add(a, uint64(j)))
	m.StepsLeft = b - 1
	Fn17997(m, d, e)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+41)) >= 1<<48 {
		panic(oob{})
	}
	sf = int32(*(*uint8)(unsafe.Add(a, uint64(d)+40)))
	if sf != 0 {
		goto a
	}
	c = d + 49
	g5 = 31
	aL = e & g5
	bV = int32(uint32(e) >> 30)
	bW = int32(uint32(e)>>5) & g5
	cM = int32(uint32(e)>>16) & g5
	if e&1056964608 == 134217728 {
		goto d1
	}
	lM = e & -3841
	if lM == -721211297 {
		goto d2
	}
	if e&-3873 == -721211233 {
		goto d3
	}
	if lM == -721211169 {
		goto d4
	}
	if e&-32 == -720669664 {
		goto d5
	}
	if e&1073740800 == 952090624 {
		goto d6
	}
	if e&1059064832 == 941621248 {
		goto d7
	}
	lP = 0
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c))) = lP
	if !guarded && uint64(d+52)|(m.MemSize.Load()-uint64(d+52+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+52))) = lP
b:
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+56)) >= 1<<48 {
		panic(oob{})
	}
	sB = int32(*(*uint8)(unsafe.Add(a, uint64(d)+55)))
	if sB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17998(m, d+120, e, nx)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+137)) >= 1<<48 {
		panic(oob{})
	}
	sC = int32(*(*uint8)(unsafe.Add(a, uint64(d)+136)))
	if sC == 0 {
		goto e
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint64(d)+124)))
	lS = int32(*(*uint8)(unsafe.Add(a, uint64(d)+120)))
	bX = lS - 33
	if 12 <= uint32(bX) {
		goto d8
	}
	lT = int32(*(*uint8)(unsafe.Add(a, uint64(d)+127)))
	if fS&255 != 0 {
		goto d9
	}
	if 1 < uint32(lT) {
		goto e
	}
	goto a
df:
	if 13 <= uint32((aK-76)&255) {
		goto d
	}
	goto a
de:
	bU = aK - 33
	if uint32(bU) < 12 {
		goto dY
	}
	switch aK - 57 {
	case 0, 2:
	default:
		goto a
	case 8:
		goto ea
	}
	if e&223 != 0 {
		goto d
	}
	goto a
ea:
	if 3 < uint32(e&255) {
		goto d
	}
	if 3 <= uint32(int32(uint32(e)>>8)&255) {
		goto d
	}
	goto a
d2:
	sz = 31
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(c)+4)) = uint16(sz)
	*(*int32)(unsafe.Add(a, uint64(c))) = 522125318
	sA = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+7)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+6)) = uint8(sA)
	goto b
eb:
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+5)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+4)) = uint8(cM)
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(bW)
	*(*uint8)(unsafe.Add(a, uint64(c)+2)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint64(c)+1)) = uint8(bV)
	sx = 3
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(sx)
	sy = 256
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+7)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(c)+5)) = uint16(sy)
	goto b
ec:
	lR = 0
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c))) = lR
	if !guarded && uint64(d+52)|(m.MemSize.Load()-uint64(d+52+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+52))) = lR
	goto b
d1:
	g6 = int32(uint32(e)>>10) & 31
	lH = e & 2097152
	lI = e & 4194304
	if e&8388608 != 0 {
		goto ed
	}
	if base.B2i32(lH == 0)&base.B2i32(g6 == 31) == 0 {
		lJ = 0
		if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+4)) >= 1<<48 {
			panic(oob{})
		}
		*(*int32)(unsafe.Add(a, uint64(c))) = lJ
		if !guarded && uint64(d+52)|(m.MemSize.Load()-uint64(d+52+4)) >= 1<<48 {
			panic(oob{})
		}
		*(*int32)(unsafe.Add(a, uint64(d+52))) = lJ
		goto b
	}
	if lI == 0 {
		goto eb
	}
	if cM == 31 {
		goto ee
	}
	lL = 0
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c))) = lL
	if !guarded && uint64(d+52)|(m.MemSize.Load()-uint64(d+52+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+52))) = lL
	goto b
ef:
	if g6 != 31 {
		goto an
	}
	if e&32768 == 0 {
		goto an
	}
	if cM == 31 {
		goto eg
	}
an:
	lK = 0
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c))) = lK
	if !guarded && uint64(d+52)|(m.MemSize.Load()-uint64(d+52+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+52))) = lK
	goto b
ed:
	if lH == 0 {
		goto ef
	}
	if g6 != 31 {
		goto ec
	}
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+5)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+4)) = uint8(cM)
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(bW)
	*(*uint8)(unsafe.Add(a, uint64(c)+2)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint64(c)+1)) = uint8(bV)
	sg = 5
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(sg)
	sh = 256
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+7)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(c)+5)) = uint16(sh)
	goto b
eg:
	si = 31
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(c)+4)) = uint16(si)
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(bW)
	*(*uint8)(unsafe.Add(a, uint64(c)+2)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint64(c)+1)) = uint8(bV)
	sj = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+7)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+6)) = uint8(sj)
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(base.B2i32(lI == 0))
	goto b
ee:
	sk = 31
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(c)+4)) = uint16(sk)
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(bW)
	*(*uint8)(unsafe.Add(a, uint64(c)+2)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint64(c)+1)) = uint8(bV)
	sl = 2
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(sl)
	sm = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+7)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+6)) = uint8(sm)
	goto b
d3:
	sn = 31
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(c)+4)) = uint16(sn)
	*(*int32)(unsafe.Add(a, uint64(c))) = 522125320
	so = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+7)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+6)) = uint8(so)
	goto b
d4:
	sp = 31
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(c)+4)) = uint16(sp)
	*(*int32)(unsafe.Add(a, uint64(c))) = 522125321
	sq = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+7)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+6)) = uint8(sq)
	goto b
d5:
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+2)) = uint8(aL)
	sr = 775
	*(*uint16)(unsafe.Add(a, uint64(c))) = uint16(sr)
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+7)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+3)) = 16785183
	goto b
d6:
	ss = 31
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(c)+4)) = uint16(ss)
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(bW)
	*(*uint8)(unsafe.Add(a, uint64(c)+2)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint64(c)+1)) = uint8(bV)
	st = 0
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(st)
	su = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+7)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+6)) = uint8(su)
	goto b
eh:
	lQ = 0
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c))) = lQ
	if !guarded && uint64(d+52)|(m.MemSize.Load()-uint64(d+52+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+52))) = lQ
	goto b
d7:
	lN = int32(uint32(e)>>12) & 7
	if e&32768 != 0 {
		goto ei
	}
	lO = lN
ej:
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+5)) = uint8(lO)
	*(*uint8)(unsafe.Add(a, uint64(c)+4)) = uint8(cM)
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(bW)
	*(*uint8)(unsafe.Add(a, uint64(c)+2)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint64(c)+1)) = uint8(bV)
	sv = 4
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(sv)
	sw = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+7)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+6)) = uint8(sw)
	goto b
ei:
	if lN != 0 {
		goto eh
	}
	lO = 8
	goto ej
e:
	m.StepsLeft = b - 1
	Fn17999(m, d+56, e)
	a = m.M
	b = m.StepsLeft
	sE = int32(*(*uint8)(unsafe.Add(a, uint64(d)+112)))
	if sE != 0 {
		goto a
	}
	if e&2145443840 != 448806912 {
		goto d
	}
	lU = 3072
	lV = 0
	if base.B2i32(e&lU == lU)^base.B2i32(e < lV) == lV {
		goto a
	}
	goto d
ek:
	if fS&223 == 0 {
		goto a
	}
	goto e
d8:
	switch lS - 57 {
	case 0, 2:
		goto ek
	default:
		goto a
	case 8:
	}
	if 3 < uint32(fS&255) {
		goto e
	}
	sD = int32(*(*uint8)(unsafe.Add(a, uint64(d)+125)))
	if 3 <= uint32(sD) {
		goto e
	}
	goto a
d9:
	if uint32(bX&255) <= 10 {
		goto el
	}
	kf = 0
em:
	if kf != base.I64_extend_i32_u(fS)&255 {
		goto e
	}
	if 2 <= uint32(lT) {
		goto e
	}
	goto a
el:
	if guarded && uint64(base.I64_extend_i32_u(bX)&255<<3) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(bX)&255<<3)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(bX)&255<<3+int64(_consts[116]))) >= 1<<48 {
		panic(oob{})
	}
	ny = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(bX)&255<<3)+uint64(_consts[117])))
	kf = ny
	goto em
dZ:
	if uint32(bU&255) <= 10 {
		goto en
	}
	kg = 0
eo:
	if kg != base.I64_extend_i32_u(lW) {
		goto d
	}
	goto d0
en:
	if guarded && uint64(base.I64_extend_i32_u(bU)&255<<3) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(bU)&255<<3)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(bU)&255<<3+int64(_consts[116]))) >= 1<<48 {
		panic(oob{})
	}
	nz = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(bU)&255<<3)+uint64(_consts[117])))
	kg = nz
	goto eo
dh:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[100]))) = 1
	goto di
ep:
	fe = *(*int64)(unsafe.Add(a, uint64(l0)))
	sI = 1
	if guarded && uint64(fe+bL) >= m.MaxMem || !guarded && uint64(fe+bL)|(m.MemSize.Load()-uint64(fe+bL+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fe+bL))) = uint8(sI)
	kk = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bM = kk + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bM
	nB = int64(*(*uint32)(unsafe.Add(a, uint64(Z))))
	kl = nB*56 + 674064
	if 32766 < uint64(kk) {
		kn = kl
		ko = bM
		goto dl
	}
	ff = *(*int64)(unsafe.Add(a, uint64(l0)))
	sJ = 66
	if guarded && uint64(ff+bM) >= m.MaxMem || !guarded && uint64(ff+bM)|(m.MemSize.Load()-uint64(ff+bM+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ff+bM))) = uint8(sJ)
	nC = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	km = nC + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = km
	gG = kl
	kp = km
	goto dm
dj:
	fd = *(*int64)(unsafe.Add(a, uint64(l0)))
	sG = 32
	if guarded && uint64(fd+bK) >= m.MaxMem || !guarded && uint64(fd+bK)|(m.MemSize.Load()-uint64(fd+bK+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fd+bK))) = uint8(sG)
	ki = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bL = ki + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bL
	if uint64(ki) < 32767 {
		goto ep
	}
	kj = bL
	goto dk
dn:
	fh = *(*int64)(unsafe.Add(a, uint64(l0)))
	sL = g8 | 128
	if guarded && uint64(fh+N) >= m.MaxMem || !guarded && uint64(fh+N)|(m.MemSize.Load()-uint64(fh+N+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fh+N))) = uint8(sL)
	nD = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	kq = nD + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = kq
	x = kq
	goto do
ah:
	sO = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(sO)
	aG = kt
	goto dp
dq:
	*(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[100]))) = 9
	goto dr
ai:
	sS = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(sS)
	fm = kw
	goto ds
aj:
	sV = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(sV)
	goto dt
du:
	if guarded {
		if uint64(bJ)+8 >= m.MaxMem {
			panic(oob{})
		}
		if uint64(ha)+uint64(_consts[118]) >= m.MaxMem {
			panic(oob{})
		}
	}
	y = bJ
	gI = 0
	gJ = ky
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fp = d - -64
	if !guarded && uint64(y+8)|(m.MemSize.Load()-uint64(y+8+8)) >= 1<<48 {
		panic(oob{})
	}
	nK = *(*int64)(unsafe.Add(a, uint64(y+8)))
	if !guarded && uint64(fp)|(m.MemSize.Load()-uint64(fp+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(fp))) = nK
	if guarded && uint64(y) >= m.MaxMem || !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+8)) >= 1<<48 {
		panic(oob{})
	}
	nL = *(*int64)(unsafe.Add(a, uint64(y)))
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+64)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+56)) = nL
	m.StepsLeft = b - 1
	Fn18010(m, l0, d+56, gI, gJ, n, fU)
	a = m.M
	b = m.StepsLeft
	nM = *(*int64)(unsafe.Add(a, uint64(fp)))
	sX = int32(*(*uint8)(unsafe.Add(a, uint64(d)+56)))
	if uint32((sX-79)&255) < 2 {
		goto er
	}
	gK = gJ + 4
es:
	kz = gI + 1
	if aF != kz {
		y = y + 16
		gI = kz
		gJ = gK
		goto eq
	}
	kA = gK
	goto dv
er:
	gK = nM
	goto es
j:
	n4 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	R = n4
	goto ak
m:
	tb = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(tb)
	goto j
c:
	bQ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if uint64(bQ) <= 32767 {
		goto et
	}
	s7 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(s7)
	fD = bQ
eu:
	s8 = *(*int32)(unsafe.Add(a, uint64(l0)+uint64(_consts[101])))
	fW = s8 - 1
	if 128 <= uint32(fW) {
		goto ev
	}
	bR = fD
	ma = fW
ew:
	if 32767 < uint64(bR) {
		goto m
	}
	fF = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(fF+bR) >= m.MaxMem || !guarded && uint64(fF+bR)|(m.MemSize.Load()-uint64(fF+bR+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fF+bR))) = uint8(ma)
	n2 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	kV = n2 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = kV
	R = kV
	goto ak
ex:
	if fu == 0 {
		goto c
	}
	gQ = 0
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn18149(m, l0, l2, gQ)
	a = m.M
	b = m.StepsLeft
	kR = gQ + 1
	if fu != kR {
		gQ = kR
		goto ey
	}
	goto c
ez:
	nY = *(*int64)(unsafe.Add(a, uint64(n)))
	if fq == nY {
		goto j
	}
	kO = *(*int64)(unsafe.Add(a, uint64(l2)+8))
	if kO == 0 {
		goto c
	}
	fA = *(*int64)(unsafe.Add(a, uint64(l2)))
	if guarded {
		if uint64(l) >= m.MaxMem {
			panic(oob{})
		}
	}
	cH = l
	kP = kO
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(cH)|(m.MemSize.Load()-uint64(cH+4)) >= 1<<48 {
		panic(oob{})
	}
	fB = int64(*(*uint32)(unsafe.Add(a, uint64(cH))))
	if guarded && uint64(fA+674064+fB*56) >= m.MaxMem || !guarded && uint64(fA+674064+fB*56)|(m.MemSize.Load()-uint64(fA+674064+fB*56+8)) >= 1<<48 {
		panic(oob{})
	}
	nZ = *(*int64)(unsafe.Add(a, uint64(fA+674064+fB*56)))
	if nZ == fq {
		goto j
	}
	kQ = kP - 1
	if kQ != 0 {
		cH = cH + 4
		kP = kQ
		goto eA
	}
	goto c
eB:
	nR = *(*int64)(unsafe.Add(a, uint64(n)))
	if nR != fq {
		goto eC
	}
	kL = *(*int64)(unsafe.Add(a, uint64(l2)+8))
	if kL == 0 {
		goto c
	}
	nW = *(*int64)(unsafe.Add(a, uint64(n)+24))
	fy = *(*int64)(unsafe.Add(a, uint64(l2)))
	if guarded {
		if uint64(l) >= m.MaxMem {
			panic(oob{})
		}
	}
	cG = l
	kM = kL
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(cG)|(m.MemSize.Load()-uint64(cG+4)) >= 1<<48 {
		panic(oob{})
	}
	fz = int64(*(*uint32)(unsafe.Add(a, uint64(cG))))
	if guarded && uint64(fy+674064+fz*56) >= m.MaxMem || !guarded && uint64(fy+674064+fz*56)|(m.MemSize.Load()-uint64(fy+674064+fz*56+8)) >= 1<<48 {
		panic(oob{})
	}
	nX = *(*int64)(unsafe.Add(a, uint64(fy+674064+fz*56)))
	if nX == nW {
		goto j
	}
	kN = kM - 1
	if kN != 0 {
		cG = cG + 4
		kM = kN
		goto eD
	}
	goto c
eE:
	fu = *(*int64)(unsafe.Add(a, uint64(l2)+8))
	if guarded && uint64(k-12) >= m.MaxMem || !guarded && uint64(k-12)|(m.MemSize.Load()-uint64(k-12+1)) >= 1<<48 {
		panic(oob{})
	}
	s4 = int32(*(*uint8)(unsafe.Add(a, uint64(k-12))))
	if s4 == 0 {
		goto ex
	}
	if fu == 0 {
		goto c
	}
	if guarded {
		if uint64(l) >= m.MaxMem {
			panic(oob{})
		}
	}
	cD = l
	gO = 0
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nP = *(*int64)(unsafe.Add(a, uint64(l2)))
	if !guarded && uint64(cD)|(m.MemSize.Load()-uint64(cD+4)) >= 1<<48 {
		panic(oob{})
	}
	nQ = int64(*(*uint32)(unsafe.Add(a, uint64(cD))))
	aI = nP + nQ*56 + 674064
	if guarded && uint64(aI) >= m.MaxMem || !guarded && uint64(aI)|(m.MemSize.Load()-uint64(aI+2)) >= 1<<48 {
		panic(oob{})
	}
	s5 = int32(*(*uint16)(unsafe.Add(a, uint64(aI))))
	if s5&4095 != 0 {
		goto eG
	}
	l7 = 1
eH:
	if l7&1 != 0 {
		goto eI
	}
eJ:
	kG = gO + 1
	if fu != kG {
		cD = cD + 4
		gO = kG
		goto eF
	}
	goto c
eK:
	kE = *(*int64)(unsafe.Add(a, uint64(l2)+8))
	if kE == 0 {
		goto c
	}
	gN = 0
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn18149(m, l0, l2, gN)
	a = m.M
	b = m.StepsLeft
	kF = gN + 1
	if kE != kF {
		gN = kF
		goto eL
	}
	goto c
dw:
	k = bJ + aE<<4
	if guarded && uint64(k-8) >= m.MaxMem || !guarded && uint64(k-8)|(m.MemSize.Load()-uint64(k-8+8)) >= 1<<48 {
		panic(oob{})
	}
	fq = *(*int64)(unsafe.Add(a, uint64(k-8)))
	if guarded && uint64(k-16) >= m.MaxMem || !guarded && uint64(k-16)|(m.MemSize.Load()-uint64(k-16+1)) >= 1<<48 {
		panic(oob{})
	}
	sY = int32(*(*uint8)(unsafe.Add(a, uint64(k-16))))
	switch sY - 81 {
	case 0, 1, 2:
		goto eB
	case 3, 4, 7:
		goto ez
	case 5:
		goto eE
	case 6:
		goto eK
	default:
		goto c
	}
dx:
	fr = *(*int64)(unsafe.Add(a, uint64(l0)))
	sZ = 12
	if guarded && uint64(fr+bP) >= m.MaxMem || !guarded && uint64(fr+bP)|(m.MemSize.Load()-uint64(fr+bP+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fr+bP))) = uint8(sZ)
	nN = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	kB = nN + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = kB
	fs = kB
	goto dy
dB:
	ft = *(*int64)(unsafe.Add(a, uint64(l0)))
	s2 = lZ | 128
	if guarded && uint64(ft+aH) >= m.MaxMem || !guarded && uint64(ft+aH)|(m.MemSize.Load()-uint64(ft+aH+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ft+aH))) = uint8(s2)
	nO = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	kC = nO + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = kC
	gM = kC
	goto dC
eG:
	if !guarded && uint64(aI)|(m.MemSize.Load()-uint64(aI+24)) >= 1<<48 {
		panic(oob{})
	}
	fv = *(*int64)(unsafe.Add(a, uint64(aI)+16))
	if guarded && uint64(fv-4) >= m.MaxMem || !guarded && uint64(fv-4)|(m.MemSize.Load()-uint64(fv-4+4)) >= 1<<48 {
		panic(oob{})
	}
	l6 = *(*int32)(unsafe.Add(a, uint64(fv-4)))
	l7 = base.B2i32(l6&-67108864 == -1811939328) | base.B2i32(l6&-993 == -700514304)
	goto eH
eI:
	m.StepsLeft = b - 1
	Fn18149(m, l0, l2, gO)
	a = m.M
	b = m.StepsLeft
	goto eJ
eC:
	gP = *(*int64)(unsafe.Add(a, uint64(l2)+8))
	if gP == 0 {
		goto c
	}
	nS = *(*int64)(unsafe.Add(a, uint64(l2)))
	Q = nS + 674064
	if guarded {
		if uint64(l) >= m.MaxMem {
			panic(oob{})
		}
	}
	cE = l
	kH = gP
eM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(cE)|(m.MemSize.Load()-uint64(cE+4)) >= 1<<48 {
		panic(oob{})
	}
	fw = int64(*(*uint32)(unsafe.Add(a, uint64(cE))))
	if guarded && uint64(Q+fw*56) >= m.MaxMem || !guarded && uint64(Q+fw*56)|(m.MemSize.Load()-uint64(Q+fw*56+8)) >= 1<<48 {
		panic(oob{})
	}
	nT = *(*int64)(unsafe.Add(a, uint64(Q+fw*56)))
	if fq != nT {
		goto eN
	}
	nU = *(*int64)(unsafe.Add(a, uint64(n)+24))
	if guarded {
		if uint64(l) >= m.MaxMem {
			panic(oob{})
		}
	}
	cF = l
	kJ = gP
eO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(cF)|(m.MemSize.Load()-uint64(cF+4)) >= 1<<48 {
		panic(oob{})
	}
	fx = int64(*(*uint32)(unsafe.Add(a, uint64(cF))))
	if guarded && uint64(Q+fx*56) >= m.MaxMem || !guarded && uint64(Q+fx*56)|(m.MemSize.Load()-uint64(Q+fx*56+8)) >= 1<<48 {
		panic(oob{})
	}
	nV = *(*int64)(unsafe.Add(a, uint64(Q+fx*56)))
	if nV == nU {
		goto j
	}
	kK = kJ - 1
	if kK != 0 {
		cF = cF + 4
		kJ = kK
		goto eO
	}
	goto c
eN:
	kI = kH - 1
	if kI != 0 {
		cE = cE + 4
		kH = kI
		goto eM
	}
	goto c
et:
	fC = *(*int64)(unsafe.Add(a, uint64(l0)))
	s6 = 12
	if guarded && uint64(fC+bQ) >= m.MaxMem || !guarded && uint64(fC+bQ)|(m.MemSize.Load()-uint64(fC+bQ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fC+bQ))) = uint8(s6)
	n0 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	kS = n0 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = kS
	fD = kS
	goto eu
ev:
	if 32767 < uint64(fD) {
		goto m
	}
	gR = base.I64_extend_i32_u(fW)
	aJ = fD
	l8 = fW
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(aJ) <= 32767 {
		goto eQ
	}
	ta = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+uint64(_consts[103]))) = uint8(ta)
	gS = aJ
eR:
	kU = int64(uint64(gR) >> 7)
	l9 = base.I32_wrap_i64(kU)
	if base.B2i32(uint64(gR) < 16384) == 0 {
		gR = kU
		aJ = gS
		l8 = l9
		goto eP
	}
	bR = gS
	ma = l9
	goto ew
eQ:
	fE = *(*int64)(unsafe.Add(a, uint64(l0)))
	s9 = l8 | 128
	if guarded && uint64(fE+aJ) >= m.MaxMem || !guarded && uint64(fE+aJ)|(m.MemSize.Load()-uint64(fE+aJ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fE+aJ))) = uint8(s9)
	n1 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	kT = n1 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = kT
	gS = kT
	goto eR
dD:
	fH = *(*int64)(unsafe.Add(a, uint64(l0)))
	tc = 11
	if guarded && uint64(fH+R) >= m.MaxMem || !guarded && uint64(fH+R)|(m.MemSize.Load()-uint64(fH+R+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fH+R))) = uint8(tc)
	n5 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	kX = n5 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = kX
	gT = kX
	goto dE
aP:
	fI = *(*int64)(unsafe.Add(a, uint64(l0)))
	tf = 11
	if guarded && uint64(fI+bT) >= m.MaxMem || !guarded && uint64(fI+bT)|(m.MemSize.Load()-uint64(fI+bT+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fI+bT))) = uint8(tf)
	n6 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = n6 + 1
	goto aQ
}
